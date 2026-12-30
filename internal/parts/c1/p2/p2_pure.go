//go:build !arm64 && !amd64

package p2

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p1"
	"unsafe"
)

func Fn976(m *base.Module, l0 int32) int32 {
	a := m.M
	var av4, b, av5, Al, av6, av7, av8, Am, An, se, vD, Ao, Ap, Aq, Ar, As int32
	var At, vE, av9, awa, awb, awc, vF, vG, Au, awd, Av, vH, awe, Aw, awf, Ax int32
	var Ay, Az, AA, AB, AC, AD, vI, cZ, nC, AE, AF, vJ, awg, awh, kw, sf int32
	var gv, awi, awj, AG, AH, awk, AI, AJ, vK, nD, awl, awm, vL, sg, vM, vN int32
	var sh, si, vO, vP, sj, vQ, awn, AK, AL, sk, awo, sl, AM, AN, awp, AO int32
	var AP, vR, sm, AQ, awq, AR, AS, vS, vT, AT, AU, AV, AW, AX, vU, vV int32
	var awr, aws, awt, AY, fk, awu, AZ, awv, A0, nE, aww, A1, awx, A2, awy, A3 int32
	var awz, A4, awA, awB, A5, nF, A6, A7, A8, A9, awC, awD, vW, awE, awF, awG int32
	var Ba, Bb, Bc, awH, Bd, awI, nG, nH, Be, Bf, Bg, Bh, Bi, awJ, Bj, awK int32
	var awL, awM, awN, awO, vX, awP, awQ, awR, awS, vY, awT, awU, Bk, awV, awW, awX int32
	var awY, awZ, aw0, aw1, aw2, aw3, aw4, aw5, aw6, aw7, aw8, aw9, axa, axb, axc, axd int32
	var fl, axe, vZ, axf, axg, kx, Bl, axh, axi, axj, Bm, Bn, v0, axk, axl, ky int32
	var Bo, axm, axn, axo, Bp, Bq, sn, axp, axq, kz, Br, axr, axs, axt, Bs, Bt int32
	var Bu, axu, axv, gw, Bv, axw, Bw, kA, Bx, axx, axy, axz, kB, By, Bz, BA int32
	var BB, BC, axA, axB, gx, BD, axC, BE, kC, axD, axE, axF, kD, BF, BG, BH int32
	var BI, BJ, axG, axH, gy, BK, axI, axJ, kE, BL, axK, axL, axM, kF, BM, BN int32
	var BO, BP, BQ, axN, axO, gz, BR, axP, BS, kG, axQ, axR, axS, kH, BT, BU int32
	var BV, BW, BX, axT, axU, gA, BY, axV, BZ, kI, axW, axX, axY, kJ, B0, B1 int32
	var B2, B3, v1, axZ, ax0, ax1, ax2, ax3, ax4, kK, kL, B4, B5, v2, B6, ax5 int32
	var ax6, ax7, B7, B8, ax8, ax9, gB, aya, ayb, kM, kN, B9, Ca, Cb, Cc, Cd int32
	var Ce, ayc, ayd, aye, Cf, Cg, ayf, ayg, kO, v3, Ch, ayh, ayi, ayj, Ci, Cj int32
	var ayk, ayl, gC, aym, ayn, kP, kQ, Ck, Cl, Cm, Cn, v4, Co, ayo, ayp, ayq int32
	var Cp, Cq, ayr, ays, gD, ayt, ayu, kR, kS, Cr, Cs, Ct, Cu, v5, Cv, ayv int32
	var ayw, ayx, Cw, Cx, ayy, ayz, gE, ayA, ayB, kT, kU, Cy, Cz, CA, CB, v6 int32
	var CC, ayC, ayD, ayE, CD, CE, ayF, ayG, gF, ayH, ayI, kV, gG, CF, CG, CH int32
	var CI, ayJ, ayK, kW, kX, CJ, CK, CL, CM, v7, CN, ayL, ayM, ayN, CO, CP int32
	var ayO, ayP, gH, ayQ, ayR, kY, kZ, CQ, CR, CS, CT, v8, CU, ayS, ayT, ayU int32
	var CV, CW, ayV, ayW, gI, ayX, ayY, k0, k1, CX, CY, CZ, C0, v9, C1, ayZ int32
	var ay0, ay1, C2, C3, ay2, ay3, gJ, ay4, ay5, k2, k3, C4, C5, C6, C7, wa int32
	var C8, ay6, ay7, ay8, C9, Da, ay9, aza, gK, azb, azc, k4, k5, Db, Dc, Dd int32
	var De, Df, Dg, azd, aze, azf, Dh, Di, Dj, fm, azg, azh, azi, Dk, azj, azk int32
	var azl, wb, Dl, azm, azn, azo, Dm, Dn, azp, azq, gL, azr, azs, k6, k7, Do int32
	var Dp, Dq, Dr, Ds, Dt, azt, azu, azv, Du, Dv, Dw, nI, azw, azx, azy, azz int32
	var gM, azA, Dx, azB, azC, azD, Dy, Dz, DA, nJ, azE, azF, azG, azH, gN, azI int32
	var DB, azJ, azK, azL, DC, DD, DE, nK, azM, azN, azO, azP, gO, azQ, DF, azR int32
	var azS, azT, DG, DH, azU, azV, fn, azW, DI, azX, DJ, azY, azZ, eo, DK, DL int32
	var az0, az1, fo, az2, DM, az3, DN, az4, az5, e4, DO, DP, az6, az7, fp, az8 int32
	var DQ, az9, DR, aAa, aAb, gP, DS, DT, nL, DU, DV, DW, DX, aAc, aAd, k8 int32
	var DY, DZ, D0, D1, wc, D2, aAe, aAf, aAg, D3, D4, aAh, bi, D5, af, nM int32
	var D6, D7, D8, aq, D9, Ea, Eb, aAi, o, Ec, aAj, aAk, wd, Ed, Ee, we int32
	var Ef, aF, aAl, aAm, aAn, Eg, aAo, aAp, aAq, aAr, Eh, Ei, aAs, aAt, aAu, Ej int32
	var aAv, aAw, aAx, aAy, Ek, El, aAz, aAA, aAB, Em, aAC, aAD, aAE, aAF, En, Eo int32
	var nN, aAG, aAH, aAI, aAJ, e5, aAK, aAL, aAM, aAN, aAO, Ep, aAP, aAQ, Eq, wf int32
	var Er, Es, nO, aAR, aAS, aAT, aAU, fq, aAV, aAW, aAX, aAY, Et, aAZ, aA0, Eu int32
	var wg, Ev, Ew, nP, aA1, aA2, aA3, aA4, e6, aA5, aA6, aA7, aA8, aA9, Ex, aBa int32
	var aBb, Ey, wh, Ez, EA, nQ, EB, aBc, aBd, aBe, aBf, k9, aBg, aBh, aBi, gQ int32
	var EC, ED, aBj, aBk, aBl, EE, aBm, aBn, EF, wi, EG, EH, nR, EI, aBo, aBp int32
	var aBq, aBr, la, aBs, aBt, aBu, gR, EJ, EK, aBv, aBw, aBx, EL, aBy, aBz, EM int32
	var wj, EN, EO, nS, aBA, aBB, aBC, aBD, fr, aBE, aBF, aBG, aBH, EP, aBI, aBJ int32
	var EQ, wk, ER, ES, aBK, aBL, aBM, ET, aBN, aBO, aBP, aBQ, EU, EV, nT, EW int32
	var aBR, aBS, aBT, aBU, lb, aBV, aBW, aBX, gS, EX, EY, aBY, aBZ, aB0, EZ, aB1 int32
	var aB2, E0, wl, E1, E2, nU, aB3, aB4, aB5, aB6, fs, aB7, aB8, aB9, aCa, E3 int32
	var aCb, aCc, E4, wm, E5, E6, nV, aCd, aCe, aCf, aCg, ft, aCh, aCi, aCj, aCk int32
	var E7, aCl, aCm, E8, wn, E9, Fa, nW, aCn, aCo, aCp, aCq, e7, aCr, aCs, wo int32
	var Fb, aCt, aCu, aCv, Fc, aCw, aCx, Fd, wp, Fe, Ff, nX, aCy, aCz, aCA, aCB int32
	var e8, aCC, aCD, wq, Fg, aCE, aCF, aCG, Fh, aCH, aCI, Fi, wr, Fj, Fk, nY int32
	var aCJ, aCK, aCL, aCM, e9, aCN, aCO, ws, Fl, aCP, aCQ, aCR, Fm, aCS, aCT, Fn int32
	var wt, Fo, Fp, aCU, aCV, fu, aCW, Fq, Fr, Fs, aCX, aCY, aCZ, Ft, Fu, Fv int32
	var Fw, Fx, Fy, Fz, FA, FB, aC0, aC1, lc, bj, FC, FD, FE, FF, bk, FG int32
	var FH, nZ, c0, FI, FJ, aC2, FK, aM, aC3, aC4, FL, FM, wu, n0, aC5, aC6 int32
	var aC7, aC8, ld, aC9, FN, aDa, aDb, gT, FO, FP, aDc, aDd, aDe, FQ, aDf, aDg int32
	var FR, so, FS, FT, wv, n1, aDh, aDi, aDj, aDk, le, aDl, FU, aDm, aDn, gU int32
	var FV, FW, aDo, aDp, aDq, FX, aDr, aDs, FY, sp, FZ, F0, aDt, aDu, gV, aDv int32
	var F1, aDw, aDx, aDy, sq, F2, F3, F4, F5, F6, F7, F8, F9, aDz, aDA, lf int32
	var ww, Ga, bY, Gb, Gc, Gd, c1, Ge, Gf, ep, sr, Gg, Gh, aDB, Gi, dw int32
	var aDC, aDD, Gj, Gk, aDE, aDF, Gl, Gm, Gn, aDG, aDH, Go, wx, aDI, aDJ, gW int32
	var aDK, Gp, aDL, aDM, aDN, ss, Gq, Gr, Gs, Gt, Gu, Gv, Gw, Gx, aDO, aDP int32
	var lg, bZ, Gy, Gz, GA, st, c2, GB, GC, eq, GD, GE, aDQ, GF, dx, aDR int32
	var aDS, GG, GH, aDT, aDU, GI, GJ, GK, aDV, aDW, GL, wy, aDX, aDY, gX, aDZ int32
	var GM, GN, aD0, aD1, aD2, GO, GP, GQ, GR, GS, GT, GU, GV, aD3, aD4, lh int32
	var bl, GW, GX, GY, GZ, c3, G2, G4, G8, er, G9, Ha, aD5, Hb, dy, Hc int32
	var aD6, aD7, Hd, He, aD8, aD9, Hf, Hg, Hh, aEa, aEb, Hi, wz, Hj, aEc, aEd int32
	var gY, aEe, Hk, aEf, aEg, aEh, Hl, Hm, Hn, Ho, Hp, Hq, Hr, Hs, Ht, aEi int32
	var aEj, li, bm, Hu, Hv, Hw, Hx, c4, Hy, Hz, n2, es, HA, HB, aEk, HC int32
	var dz, aEl, aEm, HD, HE, aEn, aEo, HF, HG, HH, aEp, aEq, HI, wA, aEr, aEs int32
	var gZ, aEt, HJ, aEu, aEv, aEw, su, HK, HL, HM, HN, HO, HP, HQ, HR, aEx int32
	var aEy, lj, wB, HS, b0, HT, HU, HV, c5, HW, HX, et, sv, HY, HZ, aEz int32
	var H0, dA, aEA, aEB, H1, H2, aEC, aED, H3, H4, H5, aEE, aEF, H6, wC, aEG int32
	var aEH, g0, aEI, H7, aEJ, aEK, aEL, sw, H8, H9, Ia, Ib, Ic, Id, Ie, If int32
	var aEM, aEN, lk, b1, Ig, Ih, Ii, sx, cM, Ij, Ik, d3, Il, Im, aEO, In int32
	var bn, aEP, aEQ, Io, Ip, aER, aES, Iq, Ir, Is, aET, aEU, It, Iu, aEV, aEW int32
	var aEX, Iv, aEY, aEZ, aE0, aE1, Iw, wD, aE2, aE3, g1, aE4, Ix, Iy, aE5, aE6 int32
	var aE7, Iz, IA, IB, IC, ID, IE, IF, IG, aE8, aE9, ll, bo, IH, II, IJ int32
	var IK, bp, IL, IM, IN, c6, IO, IP, aFa, IQ, ah, IR, aFb, aFc, IS, IT int32
	var aFd, aFe, IU, IV, IW, aFf, aFg, IX, IY, aFh, aFi, aFj, IZ, aFk, aFl, aFm int32
	var aFn, I0, I1, aFo, aFp, aFq, I2, aFr, aFs, aFt, aFu, I3, I4, aFv, aFw, aFx int32
	var I5, aFy, aFz, aFA, aFB, I6, wE, I7, aFC, aFD, g2, aFE, I8, aFF, aFG, aFH int32
	var I9, Ja, Jb, Jc, Jd, Je, Jf, Jg, Jh, aFI, aFJ, lm, bq, Ji, Jj, Jk int32
	var Jl, aG, Jm, Jn, n3, br, Jo, Jp, aFK, Jq, ac, aFL, aFM, Jr, Js, aFN int32
	var aFO, Jt, Ju, Jv, aFP, aFQ, Jw, Jx, wF, n4, aFR, aFS, aFT, aFU, ln, aFV int32
	var Jy, aFW, aFX, g3, Jz, JA, aFY, aFZ, aF0, JB, aF1, aF2, JC, sy, JD, JE int32
	var wG, n5, aF3, aF4, aF5, aF6, lo, aF7, JF, aF8, aF9, g4, JG, JH, aGa, aGb int32
	var aGc, JI, aGd, aGe, JJ, sz, JK, JL, wH, n6, aGf, aGg, aGh, aGi, lp, aGj int32
	var JM, aGk, aGl, g5, JN, JO, aGm, aGn, aGo, JP, aGp, aGq, JQ, sA, JR, JS int32
	var aGr, aGs, g6, aGt, JT, aGu, aGv, aGw, sB, JU, JV, JW, JX, JY, JZ, J0 int32
	var J1, aGx, aGy, lq, wI, J2, b2, J3, J4, J5, a1, J6, J7, cN, sC, J8 int32
	var J9, aGz, Ka, ar, aGA, aGB, Kb, Kc, aGC, aGD, Kd, Ke, Kf, aGE, aGF, Kg int32
	var Kh, Ki, n7, aGG, aGH, aGI, aGJ, fv, aGK, aGL, aGM, aGN, Kj, aGO, aGP, Kk int32
	var sD, Kl, Km, wJ, n8, aGQ, aGR, aGS, aGT, lr, aGU, Kn, aGV, aGW, g7, Ko int32
	var Kp, aGX, aGY, aGZ, Kq, aG0, aG1, Kr, sE, Ks, Kt, aG2, aG3, g8, aG4, Ku int32
	var aG5, aG6, aG7, sF, Kv, Kw, Kx, Ky, Kz, KA, KB, KC, aG8, aG9, ls, b3 int32
	var KD, KE, KF, sG, az, KG, KH, aN, KI, KJ, aHa, KK, R, aHb, aHc, KL int32
	var KM, aHd, aHe, KN, KO, KP, aHf, aHg, KQ, KR, KS, n9, aHh, aHi, aHj, aHk int32
	var fw, aHl, aHm, aHn, aHo, KT, aHp, aHq, KU, KV, KW, KX, KY, oa, aHr, aHs int32
	var aHt, aHu, fx, aHv, aHw, aHx, aHy, KZ, aHz, aHA, K0, K1, K2, K3, ob, K4 int32
	var aHB, aHC, aHD, aHE, lt, aHF, aHG, aHH, g9, K5, K6, aHI, aHJ, aHK, K7, aHL int32
	var aHM, K8, K9, La, Lb, oc, Lc, aHN, aHO, aHP, aHQ, lu, aHR, aHS, aHT, ha int32
	var Ld, Le, aHU, aHV, aHW, Lf, aHX, aHY, Lg, Lh, Li, Lj, aHZ, aH0, hb, aH1 int32
	var Lk, Ll, aH2, aH3, aH4, Lm, Ln, Lo, Lp, Lq, Lr, Ls, Lt, aH5, aH6, lv int32
	var bs, Lu, Lv, Lw, Lx, as, Ly, Lz, LA, aH, LB, LC, aH7, LD, T, LE int32
	var aH8, aH9, LF, LG, aIa, aIb, LH, LI, LJ, aIc, aId, LK, LL, wK, od, LM int32
	var aIe, aIf, aIg, aIh, lw, aIi, aIj, aIk, hc, LN, LO, aIl, aIm, aIn, LP, aIo int32
	var aIp, LQ, LR, LS, LT, wL, oe, LU, aIq, aIr, aIs, aIt, lx, aIu, aIv, aIw int32
	var hd, LV, LW, aIx, aIy, aIz, LX, aIA, aIB, LY, LZ, L0, L3, wM, of, L5 int32
	var aIC, aID, aIE, aIF, ly, aIG, aIH, aII, he, L7, Ma, aIJ, aIK, aIL, Mb, aIM int32
	var aIN, Mc, Md, Me, Mf, Mg, aIO, aIP, hf, aIQ, Mh, aIR, aIS, aIT, Mi, Mj int32
	var Mk, Ml, Mm, Mn, Mo, Mp, Mq, aIU, aIV, lz, bt, Mr, Ms, Mt, Mu, aI int32
	var Mv, Mw, og, bu, Mx, My, aIW, Mz, ad, aIX, aIY, MA, MB, aIZ, aI0, MC int32
	var MD, ME, aI1, aI2, MF, MG, wN, oh, aI3, aI4, aI5, aI6, lA, aI7, MH, aI8 int32
	var aI9, hg, MI, MJ, aJa, aJb, aJc, MK, aJd, aJe, ML, sH, MM, MN, wO, oi int32
	var aJf, aJg, aJh, aJi, lB, aJj, MO, aJk, aJl, hh, MP, MQ, aJm, aJn, aJo, MR int32
	var aJp, aJq, MS, sI, MT, MU, wP, oj, aJr, aJs, aJt, aJu, lC, aJv, MV, aJw int32
	var aJx, hi, MW, MX, aJy, aJz, aJA, MY, aJB, aJC, MZ, sJ, M0, M1, aJD, aJE int32
	var hj, aJF, M2, aJG, aJH, aJI, sK, M3, M4, M5, M6, M7, M8, M9, Na, aJJ int32
	var aJK, lD, wQ, Nb, b4, Nc, Nd, Ne, a2, Nf, Ng, cO, sL, Nh, Ni, aJL int32
	var Nj, at, aJM, aJN, Nk, Nl, aJO, aJP, Nm, Nn, No, aJQ, aJR, Np, Nq, wR int32
	var ok, aJS, aJT, aJU, aJV, lE, aJW, Nr, aJX, aJY, hk, Ns, Nt, aJZ, aJ0, aJ1 int32
	var Nu, aJ2, aJ3, Nv, sM, Nw, Nx, wS, ol, aJ4, aJ5, aJ6, aJ7, lF, aJ8, Ny int32
	var aJ9, aKa, hl, Nz, NA, aKb, aKc, aKd, NB, aKe, aKf, NC, sN, ND, NE, aKg int32
	var aKh, hm, aKi, NF, aKj, aKk, aKl, sO, NG, NH, NI, NJ, NK, NL, NM, NN int32
	var aKm, aKn, lG, b5, NO, NP, NQ, sP, a3, NR, NS, cP, NT, NU, aKo, NV int32
	var au, aKp, aKq, NW, NX, aKr, aKs, NY, NZ, N0, aKt, aKu, N1, N2, om, N3 int32
	var aKv, aKw, aKx, aKy, lH, aKz, aKA, aKB, hn, N4, N5, aKC, aKD, aKE, N6, aKF int32
	var aKG, N7, N8, N9, Oa, on, Ob, aKH, aKI, aKJ, aKK, lI, aKL, aKM, aKN, ho int32
	var Oc, Od, aKO, aKP, aKQ, Oe, aKR, aKS, Of, Og, Oh, Oi, aKT, aKU, hp, aKV int32
	var Oj, Ok, aKW, aKX, aKY, Ol, Om, On, Oo, Op, Oq, Or, Os, aKZ, aK0, lJ int32
	var bv, Ot, Ou, Ov, Ow, av, Ox, Oy, Oz, aJ, OA, OB, aK1, OC, U, OD int32
	var aK2, aK3, OE, OF, aK4, aK5, OG, OH, OI, aK6, aK7, OJ, OK, wT, oo, OL int32
	var aK8, aK9, aLa, aLb, lK, aLc, aLd, aLe, hq, OM, ON, aLf, aLg, aLh, OO, aLi int32
	var aLj, OP, OQ, OR, OS, wU, op, OT, aLk, aLl, aLm, aLn, lL, aLo, aLp, aLq int32
	var hr, OU, OV, aLr, aLs, aLt, OW, aLu, aLv, OX, OY, OZ, O0, wV, oq, O1 int32
	var aLw, aLx, aLy, aLz, lM, aLA, aLB, aLC, hs, O2, O3, aLD, aLE, aLF, O4, aLG int32
	var aLH, O5, O6, O7, O8, O9, aLI, aLJ, ht, aLK, Pa, aLL, aLM, aLN, Pb, Pc int32
	var Pd, Pe, Pf, Pg, Ph, Pi, Pj, aLO, aLP, lN, bw, Pk, Pl, Pm, Pn, aj int32
	var Po, Pp, or, aB, Pq, Pr, aLQ, Ps, F, aLR, aLS, Pt, Pu, aLT, aLU, Pv int32
	var Pw, Px, aLV, aLW, Py, Pz, wW, os, aLX, aLY, aLZ, aL0, lO, aL1, PA, aL2 int32
	var aL3, hu, PB, PC, aL4, aL5, aL6, PD, aL7, aL8, PE, sQ, PF, PG, wX, ot int32
	var aL9, aMa, aMb, aMc, lP, aMd, PH, aMe, aMf, hv, PI, PJ, aMg, aMh, aMi, PK int32
	var aMj, aMk, PL, sR, PM, PN, wY, ou, aMl, aMm, aMn, aMo, lQ, aMp, PO, aMq int32
	var aMr, hw, PP, PQ, aMs, aMt, aMu, PR, aMv, aMw, PS, sS, PT, PU, wZ, ov int32
	var aMx, aMy, aMz, aMA, lR, aMB, PV, aMC, aMD, hx, PW, PX, aME, aMF, aMG, PY int32
	var aMH, aMI, PZ, sT, P0, P1, w0, ow, aMJ, aMK, aML, aMM, lS, aMN, P2, aMO int32
	var aMP, hy, P3, P4, aMQ, aMR, aMS, P5, aMT, aMU, P6, sU, P7, P8, aMV, aMW int32
	var hz, aMX, P9, aMY, aMZ, aM0, sV, Qa, Qb, Qc, Qd, Qe, Qf, Qg, Qh, aM1 int32
	var aM2, lT, w1, Qi, b6, Qj, Qk, Ql, aw, Qm, Qn, aK, sW, Qo, Qp, aM3 int32
	var Qq, G, aM4, aM5, Qr, Qs, aM6, aM7, Qt, Qu, Qv, aM8, aM9, Qw, Qx, aNa int32
	var aNb, aNc, Qy, aNd, aNe, aNf, aNg, Qz, QA, w2, ox, aNh, aNi, aNj, aNk, lU int32
	var aNl, QB, aNm, aNn, hA, QC, QD, aNo, aNp, aNq, QE, aNr, aNs, QF, sX, QG int32
	var QH, w3, oy, aNt, aNu, aNv, aNw, lV, aNx, QI, aNy, aNz, hB, QJ, QK, aNA int32
	var aNB, aNC, QL, aND, aNE, QM, sY, QN, QO, w4, oz, aNF, aNG, aNH, aNI, lW int32
	var aNJ, QP, aNK, aNL, hC, QQ, QR, aNM, aNN, aNO, QS, aNP, aNQ, QT, sZ, QU int32
	var QV, w5, oA, aNR, aNS, aNT, aNU, lX, aNV, QW, aNW, aNX, hD, QX, QY, aNY int32
	var aNZ, aN0, QZ, aN1, aN2, Q0, s0, Q1, Q2, aN3, aN4, hE, aN5, Q3, aN6, aN7 int32
	var aN8, s1, Q4, Q5, Q6, Q7, Q8, Q9, Ra, Rb, aN9, aOa, lY, b7, Rc, Rd int32
	var Re, s2, b8, Rf, Rg, dB, Rh, Ri, aOb, Rj, a4, aOc, aOd, Rk, Rl, aOe int32
	var aOf, Rm, Rn, Ro, aOg, aOh, Rp, Rq, oB, Rr, aOi, aOj, aOk, aOl, lZ, aOm int32
	var aOn, aOo, hF, Rs, Rt, aOp, aOq, aOr, Ru, aOs, aOt, Rv, Rw, Rx, Ry, aOu int32
	var aOv, hG, aOw, Rz, RA, aOx, aOy, aOz, RB, RC, RD, RE, RF, RG, RH, RI int32
	var aOA, aOB, l1, bx, RJ, RK, RL, RM, W, RN, RO, RP, ag, RQ, RR, aOC int32
	var RS, x, RT, aOD, aOE, RU, RV, aOF, aOG, RW, RX, RY, aOH, aOI, RZ, R0 int32
	var w6, oC, R1, aOJ, aOK, aOL, aOM, l2, aON, aOO, aOP, hH, R2, R3, aOQ, aOR int32
	var aOS, R4, aOT, aOU, R5, R6, R7, R8, w7, oD, R9, aOV, aOW, aOX, aOY, l3 int32
	var aOZ, aO0, aO1, hI, Sa, Sb, aO2, aO3, aO4, Sc, aO5, aO6, Sd, Se, Sf, Sg int32
	var w8, oE, Sh, aO7, aO8, aO9, aPa, l4, aPb, aPc, aPd, hJ, Si, Sj, aPe, aPf int32
	var aPg, Sk, aPh, aPi, Sl, Sm, Sn, So, w9, oF, Sp, aPj, aPk, aPl, aPm, l5 int32
	var aPn, aPo, aPp, hK, Sq, Sr, aPq, aPr, aPs, Ss, aPt, aPu, St, Su, Sv, Sw int32
	var xa, oG, Sx, aPv, aPw, aPx, aPy, l6, aPz, aPA, aPB, hL, Sy, Sz, aPC, aPD int32
	var aPE, SA, aPF, aPG, SB, SC, SD, SE, SF, aPH, aPI, hM, aPJ, SG, aPK, aPL int32
	var aPM, SH, SI, SJ, SK, SL, SM, SN, SO, SP, aPN, aPO, l7, by, SQ, SR int32
	var SS, ST, aO, SU, SV, oH, b9, SW, SX, aPP, SY, K, aPQ, aPR, SZ, S0 int32
	var aPS, aPT, S1, S2, S3, aPU, aPV, S4, S5, xb, oI, aPW, aPX, aPY, aPZ, l8 int32
	var aP0, S6, aP1, aP2, hN, S7, S8, aP3, aP4, aP5, S9, aP6, aP7, Ta, s3, Tb int32
	var Tc, aP8, aP9, Td, aQa, aQb, Te, Tf, c7, aQc, aQd, aQe, Tg, aQf, aQg, Th int32
	var aQh, aQi, aQj, Ti, aQk, aQl, Tj, aQm, aQn, aQo, Tk, aQp, aQq, Tl, aQr, aQs int32
	var aQt, Tm, aQu, aQv, Tn, To, Tp, aQw, aQx, hO, aQy, Tq, aQz, aQA, aQB, s4 int32
	var Tr, Ts, Tt, Tu, Tv, Tw, Tx, Ty, aQC, aQD, l9, Tz, ca, TA, TB, TC int32
	var a5, TD, TE, cQ, oJ, TF, TG, aQE, TH, ax, aQF, aQG, TI, TJ, eu, xc int32
	var aQH, aQI, TK, TL, TM, aQJ, aQK, TN, TO, aQL, aQM, aQN, TP, aQO, aQP, aQQ int32
	var aQR, TQ, TR, oK, TS, aQS, aQT, aQU, aQV, hP, aQW, aQX, aQY, aQZ, hQ, TT int32
	var TU, aQ0, aQ1, aQ2, TV, aQ3, aQ4, TW, TX, TY, aQ5, aQ6, fy, aQ7, TZ, T1 int32
	var T2, T3, aQ8, aQ9, aRa, T4, T5, T6, T7, T8, T9, Ua, Ub, aRb, aRc, ma int32
	var cb, Uc, Ud, Ue, s5, c8, Uf, Ug, ev, xd, Uh, Ui, aRd, dC, Uj, aRe int32
	var aRf, Uk, Ul, aRg, aRh, Um, Un, Uo, aRi, aRj, Up, xe, aRk, aRl, hR, aRm int32
	var Uq, Ur, aRn, aRo, aRp, Us, Ut, Uu, Uv, Uw, Ux, Uy, Uz, aRq, aRr, mb int32
	var bz, UA, UB, UC, UD, c9, UE, UF, ew, UG, UH, UI, aRs, cc, UJ, aRt int32
	var aRu, UK, UL, aRv, aRw, UM, UN, UO, aRx, aRy, UP, UQ, aRz, aRA, aRB, UR int32
	var aRC, aRD, aRE, aRF, US, xf, aRG, aRH, hS, aRI, UT, UU, aRJ, aRK, aRL, UV int32
	var UW, UX, UY, UZ, U0, U1, U2, aRM, aRN, mc, cd, xg, U3, U4, U5, cR int32
	var U6, U7, oL, d4, xh, U8, U9, Va, aRO, bA, Vb, aRP, aRQ, Vc, Vd, aRR int32
	var aRS, Ve, Vf, Vg, aRT, aRU, Vh, Vi, aRV, aRW, aRX, Vj, aRY, aRZ, aR0, aR1 int32
	var Vk, xi, aR2, aR3, hT, aR4, Vl, Vm, aR5, aR6, aR7, xj, Vn, Vo, Vp, Vq int32
	var Vr, Vs, Vt, Vu, aR8, aR9, md, Vv, bB, Vw, Vx, Vy, ay, oM, Vz, VA int32
	var aL, VB, s6, VC, VD, aSa, H, VE, VF, aSb, aSc, VG, VH, aSd, aSe, VI int32
	var VJ, VK, aSf, aSg, VL, VM, aSh, aSi, aSj, VN, aSk, aSl, aSm, aSn, VO, VP int32
	var xk, oN, aSo, aSp, aSq, aSr, me, aSs, VQ, aSt, aSu, hU, VR, VS, aSv, aSw int32
	var aSx, VT, aSy, aSz, VU, VV, VW, VX, xl, oO, aSA, aSB, aSC, aSD, mf, aSE int32
	var VY, aSF, aSG, hV, VZ, V0, aSH, aSI, aSJ, V1, aSK, aSL, V2, V3, V4, V5 int32
	var xm, oP, aSM, aSN, aSO, aSP, mg, aSQ, V6, aSR, aSS, hW, V7, V8, aST, aSU int32
	var aSV, V9, aSW, aSX, Wa, Wb, Wc, Wd, xn, oQ, aSY, aSZ, aS0, aS1, mh, aS2 int32
	var We, aS3, aS4, hX, Wf, Wg, aS5, aS6, aS7, Wh, aS8, aS9, Wi, Wj, Wk, Wl int32
	var aTa, aTb, hY, aTc, Wm, aTd, aTe, aTf, Wn, Wo, Wp, Wq, Wr, Ws, Wt, Wu int32
	var Wv, aTg, aTh, mi, ce, Ww, Wx, Wy, s7, dD, Wz, WA, eP, xo, WB, WC int32
	var aTi, cS, aTj, aTk, WD, WE, WF, aTl, aTm, WG, WH, WI, aTn, aTo, WJ, WK int32
	var aTp, aTq, aTr, WL, aTs, aTt, aTu, aTv, WM, xp, aTw, aTx, hZ, aTy, WN, WO int32
	var aTz, aTA, aTB, WP, WQ, WR, WS, WT, WU, WV, WW, aTC, aTD, mj, bC, WX int32
	var WY, WZ, W0, cf, W1, W2, dE, W3, W4, W5, aTE, ak, W6, aTF, aTG, W7 int32
	var W8, W9, xq, d5, aTH, aTI, Xa, Xb, Xc, aTJ, aTK, Xd, Xe, aTL, aTM, aTN int32
	var Xf, aTO, aTP, aTQ, aTR, Xg, Xh, xr, oR, aTS, aTT, aTU, aTV, mk, aTW, Xi int32
	var aTX, aTY, h0, Xj, Xk, aTZ, aT0, aT1, Xl, aT2, aT3, Xm, xs, Xn, Xo, xt int32
	var oS, aT4, aT5, aT6, aT7, h1, aT8, aT9, Xp, aUa, aUb, h2, Xq, Xr, aUc, aUd int32
	var aUe, Xs, aUf, aUg, Xt, xu, Xu, Xv, aUh, aUi, fz, aUj, Xw, Xx, Xy, aUk int32
	var aUl, aUm, s8, Xz, XA, XB, XC, XD, XE, XF, XG, aUn, aUo, ml, cg, xv int32
	var XH, XI, XJ, ch, XK, XL, oT, dF, XM, XN, aUp, al, XO, aUq, aUr, XP int32
	var XQ, aUs, aUt, XR, XS, XT, aUu, aUv, XU, XV, aUw, aUx, aUy, XW, aUz, aUA int32
	var aUB, aUC, XX, XY, xw, oU, aUD, aUE, aUF, aUG, mm, aUH, XZ, aUI, aUJ, h3 int32
	var X0, X1, aUK, aUL, aUM, X2, aUN, aUO, X3, s9, X4, X5, xx, oV, aUP, aUQ int32
	var aUR, aUS, mn, aUT, X6, aUU, aUV, h4, X7, X8, aUW, aUX, aUY, X9, aUZ, aU0 int32
	var Ya, ta, Yb, Yc, aU1, aU2, h5, aU3, Yd, aU4, aU5, aU6, tb, Ye, Yf, Yg int32
	var Yh, Yi, Yj, Yk, Yl, aU7, aU8, mo, Ym, bD, Yn, Yo, Yp, bE, oW, Yq int32
	var Yr, da, oX, oY, Ys, Yt, aU9, ai, aVa, aVb, Yu, Yv, Yw, Yx, eQ, aVc int32
	var aVd, Yy, Yz, YA, aVe, aVf, YB, YC, aVg, aVh, aVi, YD, aVj, aVk, aVl, aVm int32
	var YE, YF, oZ, YG, aVn, aVo, aVp, aVq, h6, aVr, aVs, aVt, aVu, h7, YH, YI int32
	var aVv, aVw, aVx, YJ, aVy, aVz, YK, YL, YM, o0, YN, aVA, aVB, aVC, aVD, mp int32
	var aVE, aVF, aVG, h8, YO, YP, aVH, aVI, aVJ, YQ, aVK, aVL, YR, YS, YT, aVM int32
	var aVN, fA, aVO, YU, YV, YW, aVP, aVQ, aVR, YX, YY, YZ, Y0, Y1, Y2, Y3 int32
	var Y4, Y5, aVS, aVT, mq, ci, Y6, Y7, Y8, tc, cj, Y9, Za, dG, Zb, Zc int32
	var aVU, Zd, aC, aVV, aVW, Ze, Zf, aVX, aVY, Zg, Zh, Zi, aVZ, aV0, Zj, Zk int32
	var aV1, aV2, aV3, Zl, aV4, aV5, aV6, aV7, Zm, Zn, aV8, aV9, aWa, Zo, aWb, aWc int32
	var aWd, aWe, Zp, xy, aWf, aWg, h9, aWh, Zq, Zr, aWi, aWj, aWk, Zs, Zt, Zu int32
	var Zv, Zw, Zx, Zy, Zz, aWl, aWm, mr, ck, ZA, ZB, ZC, xz, aD, ZD, ZE int32
	var a6, ZF, ZG, aWn, ZH, I, ZI, aWo, aWp, ZJ, ZK, aWq, aWr, ZL, ZM, ZN int32
	var aWs, aWt, ZO, ZP, aWu, aWv, aWw, ZQ, aWx, aWy, aWz, aWA, ZR, ZS, aWB, aWC int32
	var aWD, ZT, aWE, aWF, aWG, aWH, ZU, ZV, aWI, aWJ, ZW, ZX, ZY, aWK, aWL, ZZ int32
	var Z0, xA, o1, aWM, aWN, aWO, aWP, ms, aWQ, Z1, aWR, aWS, ia, Z2, Z3, aWT int32
	var aWU, aWV, Z4, aWW, aWX, Z5, td, Z6, Z7, xB, o2, aWY, aWZ, aW0, aW1, mt int32
	var aW2, Z8, aW3, aW4, ib, Z9, aaa, aW5, aW6, aW7, aab, aW8, aW9, aac, te, aad int32
	var aae, aaf, aXa, aXb, ic, aXc, aag, aXd, aXe, aXf, tf, aah, aai, aaj, aak, aal int32
	var aam, aan, aao, aXg, aXh, mu, cl, aap, aaq, aar, db, aas, aat, o3, ex, aau int32
	var aav, aXi, aaw, dH, aXj, aXk, aax, aay, aXl, aXm, aaz, aaA, aaB, aXn, aXo, aaC int32
	var xC, aXp, aXq, id, aXr, aaD, aXs, aXt, aXu, tg, aaE, aaF, aaG, aaH, aaI, aaJ int32
	var aaK, aaL, aXv, aXw, mv, aaM, cm, aaN, aaO, aaP, cn, aaQ, aaR, dI, th, aaS int32
	var aaT, aXx, aaU, a7, aXy, aXz, aaV, aaW, aXA, aXB, aaX, aaY, aaZ, aXC, aXD, aa0 int32
	var aa1, o4, aa2, aXE, aXF, aXG, aXH, mw, aXI, aXJ, aXK, ie, aa3, aa4, aXL, aXM int32
	var aXN, aa5, aXO, aXP, aa6, aa7, aa8, aa9, aXQ, aXR, ig, aXS, aba, aXT, aXU, aXV int32
	var abb, abc, abd, abe, abf, abg, abh, abi, abj, aXW, aXX, mx, co, abk, abl, abm int32
	var ti, cT, abn, abo, d6, abp, abq, aXY, abr, bF, aXZ, aX0, abs, abt, aX1, aX2 int32
	var abu, abv, abw, aX3, aX4, abx, aby, aX5, aX6, aX7, abz, aX8, aX9, aYa, aYb, abA int32
	var xD, aYc, aYd, ih, aYe, abB, abC, aYf, aYg, aYh, abD, abE, abF, abG, abH, abI int32
	var abJ, abK, aYi, aYj, my, cp, abL, abM, abN, xE, cq, abO, abP, dJ, abQ, abR int32
	var aYk, abS, a8, abT, aYl, aYm, abU, abV, aYn, aYo, abW, abX, abY, aYp, aYq, abZ int32
	var ab0, xF, o5, aYr, aYs, aYt, aYu, mz, aYv, ab1, aYw, aYx, ii, ab2, ab3, aYy int32
	var aYz, aYA, ab4, aYB, aYC, ab5, tj, ab6, ab7, ab8, aYD, aYE, ij, aYF, ab9, aYG int32
	var aYH, aYI, tk, aca, acb, acc, acd, ace, acf, acg, ach, aYJ, aYK, mA, cr, aci int32
	var acj, ack, aP, acl, acm, o6, cs, acn, aco, aYL, acp, ae, aYM, aYN, acq, acr int32
	var aYO, aYP, acs, act, acu, aYQ, aYR, acv, acw, aYS, aYT, aYU, acx, aYV, aYW, aYX int32
	var aYY, acy, acz, xG, o7, aYZ, aY0, aY1, aY2, mB, aY3, acA, aY4, aY5, ik, acB int32
	var acC, aY6, aY7, aY8, acD, aY9, aZa, acE, tl, acF, acG, acH, o8, aZb, aZc, aZd int32
	var aZe, fB, aZf, aZg, aZh, aZi, acI, aZj, aZk, acJ, tm, acK, acL, aZl, aZm, il int32
	var aZn, acM, aZo, aZp, aZq, tn, acN, acO, acP, acQ, acR, acS, acT, acU, aZr, aZs int32
	var mC, acV, ct, acW, acX, acY, cu, acZ, ac0, dK, to, ac1, ac2, aZt, ac3, a9 int32
	var aZu, aZv, ac4, ac5, aZw, aZx, aZy, ac6, aZz, aZA, aZB, aZC, ac7, ac8, o9, ac9 int32
	var aZD, aZE, aZF, aZG, mD, aZH, aZI, aZJ, im, ada, adb, aZK, aZL, aZM, adc, aZN int32
	var aZO, add, ade, adf, adg, aZP, aZQ, in, aZR, adh, aZS, aZT, aZU, adi, adj, adk int32
	var adl, adm, adn, ado, adp, adq, aZV, aZW, mE, cv, adr, ads, adt, tp, cw, adu int32
	var adv, dL, adw, adx, aZX, ady, aE, aZY, aZZ, adz, adA, aZ0, aZ1, adB, adC, adD int32
	var aZ2, aZ3, adE, adF, aZ4, aZ5, adG, adH, adI, aZ6, aZ7, adJ, adK, aZ8, aZ9, adL int32
	var adM, adN, a0a, a0b, adO, xH, a0c, a0d, io, a0e, adP, adQ, a0f, a0g, a0h, adR int32
	var adS, adT, adU, adV, adW, adX, adY, a0i, a0j, mF, cx, adZ, ad0, ad1, xI, cU int32
	var ad2, ad3, d7, ad4, ad5, a0k, ad6, bG, ad7, a0l, a0m, ad8, ad9, a0n, a0o, aea int32
	var aeb, aec, a0p, a0q, aed, aee, a0r, a0s, a0t, aef, a0u, a0v, a0w, a0x, aeg, xJ int32
	var a0y, a0z, ip, a0A, aeh, a0B, a0C, a0D, tq, aei, aej, aek, ael, aem, aen, aeo int32
	var aep, a0E, a0F, mG, cy, aeq, aer, aes, cV, aet, aeu, pa, d8, aev, aew, a0G int32
	var aex, bH, a0H, a0I, aey, aez, a0J, a0K, aeA, aeB, aeC, a0L, a0M, aeD, aeE, a0N int32
	var a0O, aeF, aeG, aeH, a0P, a0Q, aeI, xK, a0R, a0S, iq, a0T, aeJ, a0U, a0V, a0W int32
	var tr, aeK, aeL, aeM, aeN, aeO, aeP, aeQ, aeR, a0X, a0Y, mH, aeS, cz, aeT, aeU int32
	var aeV, dM, aeW, aeX, eR, aeY, aeZ, a0Z, d9, a00, a01, ae0, ae1, a02, a03, ae2 int32
	var ae3, ae4, a04, a05, ae5, xL, a06, a07, ir, a08, ae6, a09, a1a, a1b, ae7, ae8 int32
	var ae9, afa, afb, afc, afd, afe, aff, a1c, a1d, mI, cA, afg, afh, afi, ts, bI int32
	var afj, afk, dc, afl, afm, a1e, afn, aA, a1f, a1g, afo, afp, a1h, a1i, afq, afr int32
	var afs, a1j, a1k, aft, afu, a1l, a1m, a1n, afv, a1o, a1p, a1q, a1r, afw, afx, afy int32
	var pb, a1s, a1t, a1u, a1v, fC, a1w, a1x, a1y, a1z, afz, a1A, a1B, afA, afB, afC int32
	var afD, a1C, a1D, is, a1E, afE, afF, a1F, a1G, a1H, afG, afH, afI, afJ, afK, afL int32
	var afM, afN, a1I, a1J, mJ, cB, afO, afP, afQ, xM, dd, afR, afS, ey, afT, afU int32
	var a1K, afV, dN, afW, a1L, a1M, afX, afY, a1N, a1O, afZ, af0, af1, a1P, a1Q, af2 int32
	var xN, a1R, a1S, it, a1T, af3, a1U, a1V, a1W, tt, af4, af5, af6, af7, af8, af9 int32
	var aga, agb, a1X, a1Y, mK, cC, agc, agd, age, de, agf, agg, pc, ez, agh, agi int32
	var a1Z, agj, dO, a10, a11, agk, agl, a12, a13, agm, agn, ago, a14, a15, agp, xO int32
	var a16, a17, iu, a18, agq, a19, a2a, a2b, tu, agr, ags, agt, agu, agv, agw, agx int32
	var agy, a2c, a2d, mL, agz, cD, agA, agB, agC, cE, agD, agE, dP, tv, agF, agG int32
	var a2e, agH, ba, a2f, a2g, agI, agJ, a2h, a2i, agK, agL, agM, a2j, a2k, agN, agO int32
	var pd, agP, a2l, a2m, a2n, a2o, mM, a2p, a2q, a2r, iv, agQ, agR, a2s, a2t, a2u int32
	var agS, a2v, a2w, agT, agU, agV, agW, a2x, a2y, iw, a2z, agX, a2A, a2B, a2C, agY int32
	var agZ, ag0, ag1, ag2, ag3, ag4, ag5, ag6, a2D, a2E, mN, cF, ag7, ag8, ag9, tw int32
	var df, aha, ahb, eA, ahc, ahd, a2F, ahe, dQ, a2G, a2H, ahf, ahg, a2I, a2J, ahh int32
	var ahi, ahj, a2K, a2L, ahk, xP, a2M, a2N, ix, a2O, ahl, ahm, a2P, a2Q, a2R, ahn int32
	var aho, ahp, ahq, ahr, ahs, aht, ahu, a2S, bJ, ahv, J, ahw, ahx, ahy, S, ahz int32
	var ahA, ahB, a2T, p, ahC, a2U, a2V, xQ, ahD, ahE, xR, ahF, V, a2W, a2X, a2Y int32
	var ahG, a2Z, a20, a21, a22, ahH, ahI, a23, a24, a25, ahJ, a26, a27, a28, a29, ahK int32
	var ahL, a3a, a3b, a3c, ahM, a3d, a3e, a3f, a3g, ahN, xS, pe, a3h, a3i, a3j, a3k int32
	var fD, xT, a3l, a3m, a3n, a3o, a3p, xU, ahO, ahP, pf, a3q, a3r, a3s, a3t, fa int32
	var a3u, a3v, a3w, a3x, a3y, ahQ, a3z, a3A, ahR, xV, ahS, ahT, pg, a3B, a3C, a3D int32
	var a3E, fE, a3F, a3G, a3H, a3I, ahU, a3J, a3K, ahV, xW, ahW, ahX, ph, ahY, a3L int32
	var a3M, a3N, a3O, mO, a3P, a3Q, a3R, iy, ahZ, ah0, a3S, a3T, a3U, ah1, a3V, a3W int32
	var ah2, xX, ah3, ah4, pi, a3X, a3Y, a3Z, a30, eS, a31, a32, a33, xY, ah5, a34 int32
	var a35, a36, ah6, a37, a38, ah7, xZ, ah8, ah9, pj, a39, a4a, a4b, a4c, fF, a4d int32
	var a4e, a4f, a4g, aia, a4h, a4i, aib, x0, aic, aid, pk, aie, a4j, a4k, a4l, a4m int32
	var mP, a4n, a4o, a4p, iz, aif, aig, a4q, a4r, a4s, aih, a4t, a4u, aii, x1, aij int32
	var aik, pl, a4v, a4w, a4x, a4y, fG, a4z, a4A, a4B, a4C, ail, a4D, a4E, aim, x2 int32
	var ain, aio, pm, a4F, a4G, a4H, a4I, fH, a4J, a4K, a4L, a4M, aip, a4N, a4O, aiq int32
	var x3, air, ais, a4P, a4Q, fI, a4R, ait, aiu, aiv, a4S, a4T, a4U, aiw, aix, aiy int32
	var aiz, aiA, aiB, aiC, aiD, aiE, a4V, a4W, mQ, bK, aiF, aiG, aiH, bL, x4, aiI int32
	var aiJ, pn, dg, x5, aiK, aiL, a4X, aQ, a4Y, a4Z, aiM, aiN, x6, po, a40, a41 int32
	var a42, a43, mR, a44, aiO, a45, a46, iA, aiP, aiQ, a47, a48, a49, aiR, a5a, a5b int32
	var aiS, tx, aiT, aiU, aiV, pp, a5c, a5d, a5e, a5f, fJ, a5g, a5h, a5i, a5j, aiW int32
	var a5k, a5l, aiX, ty, aiY, aiZ, a5m, a5n, iB, a5o, ai0, a5p, a5q, a5r, tz, ai1 int32
	var ai2, ai3, ai4, ai5, ai6, ai7, ai8, a5s, a5t, mS, ai9, bM, aja, ajb, ajc, ajd int32
	var bN, pq, aje, ajf, dh, tA, tB, ajg, ajh, a5u, aR, aji, a5v, a5w, ajj, ajk int32
	var pr, ajl, a5x, a5y, a5z, a5A, mT, a5B, a5C, a5D, iC, ajm, ajn, a5E, a5F, a5G int32
	var ajo, a5H, a5I, ajp, ajq, ajr, ajs, ps, a5J, a5K, a5L, a5M, fK, a5N, a5O, a5P int32
	var a5Q, ajt, a5R, a5S, aju, ajv, ajw, ajx, a5T, a5U, iD, a5V, ajy, a5W, a5X, a5Y int32
	var ajz, ajA, ajB, ajC, ajD, ajE, ajF, ajG, ajH, a5Z, a50, mU, bO, ajI, ajJ, ajK int32
	var ajL, tC, bP, x7, ajM, ajN, di, ajO, ajP, a51, ajQ, aS, a52, a53, ajR, ajS int32
	var x8, pt, a54, a55, a56, a57, mV, a58, ajT, a59, a6a, iE, ajU, ajV, a6b, a6c int32
	var a6d, ajW, a6e, a6f, ajX, ajY, ajZ, aj0, aj1, pu, a6g, a6h, a6i, a6j, fL, a6k int32
	var a6l, a6m, a6n, aj2, a6o, a6p, aj3, aj4, aj5, aj6, a6q, a6r, iF, aj7, a6s, aj8 int32
	var aj9, a6t, a6u, a6v, aka, akb, akc, akd, ake, akf, akg, akh, a6w, a6x, fM, a6y int32
	var aki, a6z, akj, a6A, a6B, iG, akk, akl, bQ, akm, akn, ako, x9, dR, akp, akq int32
	var akr, ya, eT, yb, aks, a6C, a6D, fb, akt, a6E, a6F, aku, akv, akw, a6G, a6H int32
	var iH, a6I, akx, a6J, a6K, a6L, tD, aky, akz, akA, akB, akC, akD, akE, akF, a6M int32
	var a6N, mW, akG, a6O, a6P, mX, akH, akI, akJ, akK, a6Q, a6R, a6S, akL, akM, a6T int32
	var a6U, mY, akN, a6V, a6W, mZ, akO, akP, akQ, akR, a6X, a6Y, a6Z, akS, akT, a60 int32
	var a61, fN, a62, akU, a63, akV, a64, a65, a66, a67, akW, akX, akY, akZ, a68, a69 int32
	var fO, a7a, ak0, a7b, ak1, a7c, a7d, a7e, a7f, ak2, ak3, ak4, ak5, a7g, a7h, m0 int32
	var ak6, a7i, a7j, m1, ak7, ak8, ak9, ala, a7k, a7l, a7m, alb, alc, a7n, a7o, fP int32
	var a7p, ald, a7q, ale, a7r, a7s, fQ, alf, alg, a7t, pv, alh, a7u, a7v, m2, ali int32
	var a7w, a7x, pw, alj, alk, all, alm, aln, a7y, a7z, alo, fR, alp, alq, tE, alr int32
	var a7A, a7B, fS, als, alt, alu, alv, a7C, alw, a7D, alx, a7E, a7F, iI, aly, alz int32
	var alA, alB, a7G, a7H, a7I, alC, alD, a7J, a7K, fT, a7L, alE, a7M, alF, a7N, a7O int32
	var eU, alG, alH, a7P, m3, alI, alJ, a7Q, a7R, fU, alK, a7S, alL, a7T, alM, a7U int32
	var a7V, fV, alN, alO, alP, a7W, a7X, m4, alQ, alR, a7Y, a7Z, px, alS, alT, py int32
	var alU, alV, alW, alX, m5, a70, a71, alY, fW, alZ, al0, al1, a72, a73, fX, al2 int32
	var al3, al4, al5, a74, al6, a75, al7, a76, a77, iJ, al8, al9, ama, amb, a78, a79 int32
	var a8a, amc, amd, a8b, a8c, fY, a8d, ame, a8e, amf, a8f, a8g, m6, amg, amh, a8h int32
	var a8i, fZ, ami, amj, a8j, amk, a8k, aml, a8l, a8m, iK, amm, amn, amo, amp, amq int32
	var a8n, a8o, a8p, amr, ams, a8q, a8r, f0, a8s, amt, a8t, amu, a8u, a8v, eB, amv int32
	var amw, a8w, iL, amx, amy, yc, a8x, a8y, f1, a8z, amz, a8A, amA, a8B, a8C, iM int32
	var amB, amC, a8D, a8E, m7, a8F, a8G, pz, amD, amE, pA, amF, amG, amH, amI, yd int32
	var a8H, a8I, amJ, f2, amK, amL, amM, a8J, a8K, f3, amN, amO, amP, amQ, a8L, amR int32
	var a8M, amS, a8N, a8O, iN, amT, amU, amV, amW, a8P, a8Q, a8R, amX, amY, a8S, a8T int32
	var f4, a8U, amZ, a8V, am0, a8W, a8X, eV, am1, am2, a8Y, m8, am3, am4, a8Z, a80 int32
	var f5, am5, a81, am6, a82, am7, a83, a84, f6, am8, am9, ana, a85, a86, m9, anb int32
	var anc, a87, a88, pB, and, ane, pC, anf, ang, anh, ani, na, a89, a9a, anj, f7 int32
	var ank, anl, anm, a9b, a9c, ann, a9d, a9e, a9f, a9g, tF, f8, ano, anp, anq, anr int32
	var a9h, ans, a9i, ant, a9j, a9k, iO, anu, anv, anw, anx, a9l, a9m, a9n, anz, anA int32
	var a9o, a9p, f9, a9q, anB, a9r, anC, a9s, a9t, eC, anD, anE, a9u, iP, anF, ye int32
	var a9v, a9w, ga, a9x, anG, a9y, anH, a9z, a9A, gb, anI, anJ, anK, a9B, a9C, nb int32
	var yf, a9D, a9E, pD, anL, anM, anN, pE, anO, anP, anQ, anR, a9F, a9G, anS, gc int32
	var anT, anU, anV, a9H, a9I, anW, a9J, a9K, a9L, a9M, tG, gd, anX, anY, anZ, an0 int32
	var a9N, an1, a9O, an2, a9P, a9Q, iQ, an3, an4, an5, an6, an7, a9R, a9S, a9T, an8 int32
	var an9, aoa, pF, a9U, a9V, a9W, a9X, iR, a9Y, aob, a9Z, a90, a91, aoc, aod, aoe int32
	var pG, a92, a93, a94, a95, iS, a96, aof, a97, a98, a99, aog, aoh, aoi, pH, baa int32
	var bab, bac, bad, iT, bae, aoj, baf, bag, bah, aok, aol, pI, bai, baj, bak, bal int32
	var ge, bam, ban, yg, aom, aon, aoo, bao, bap, baq, aop, aoq, aor, pJ, bar, bas int32
	var bat, bau, iU, bav, aos, baw, bax, bay, aot, aou, aov, pK, baz, baA, baB, baC int32
	var iV, baD, aow, baE, baF, baG, tH, aox, aoy, aoz, pL, baH, baI, baJ, baK, iW int32
	var baL, aoA, baM, baN, baO, tI, aoB, aoC, aoD, pM, baP, baQ, baR, baS, iX, baT int32
	var aoE, baU, baV, baW, tJ, aoF, aoG, aoH, pN, baX, baY, baZ, ba0, iY, ba1, aoI int32
	var ba2, ba3, ba4, tK, aoJ, aoK, aoL, pO, ba5, ba6, ba7, ba8, iZ, ba9, aoM, bba int32
	var bbb, bbc, tL, aoN, aoO, aoP, pP, bbd, bbe, bbf, bbg, i0, bbh, aoQ, bbi, bbj int32
	var bbk, tM, aoR, aoS, aoT, pQ, bbl, bbm, bbn, bbo, i1, bbp, aoU, bbq, bbr, bbs int32
	var tN, aoV, aoW, aoX, pR, bbt, bbu, bbv, bbw, i2, bbx, aoY, bby, bbz, bbA, tO int32
	var aoZ, ao0, ao1, pS, bbB, bbC, bbD, bbE, i3, bbF, ao2, bbG, bbH, bbI, tP, ao3 int32
	var ao4, ao5, pT, bbJ, bbK, bbL, bbM, i4, bbN, ao6, bbO, bbP, bbQ, tQ, ao7, ao8 int32
	var ao9, pU, bbR, bbS, bbT, bbU, i5, bbV, apa, bbW, bbX, bbY, tR, apb, apc, apd int32
	var pV, bbZ, bb0, bb1, bb2, i6, bb3, ape, bb4, bb5, bb6, tS, apf, apg, aph, pW int32
	var bb7, bb8, bb9, bca, i7, bcb, api, bcc, bcd, bce, tT, apj, apk, apl, pX, bcf int32
	var bcg, bch, bci, i8, bcj, apm, bck, bcl, bcm, tU, apn, apo, app, pY, bcn, bco int32
	var bcp, bcq, i9, bcr, apq, bcs, bct, bcu, tV, apr, aps, apt, pZ, bcv, bcw, bcx int32
	var bcy, ja, bcz, apu, bcA, bcB, bcC, tW, apv, apw, apx, p0, bcD, bcE, bcF, bcG int32
	var jb, bcH, apy, bcI, bcJ, bcK, tX, apz, apA, apB, p1, bcL, bcM, bcN, bcO, jc int32
	var bcP, apC, bcQ, bcR, bcS, tY, apD, apE, apF, p2, bcT, bcU, bcV, bcW, jd, bcX int32
	var apG, bcY, bcZ, bc0, tZ, apH, apI, apJ, p3, bc1, bc2, bc3, bc4, je, bc5, apK int32
	var bc6, bc7, bc8, t0, apL, apM, apN, p4, bc9, bda, bdb, bdc, jf, bdd, apO, bde int32
	var bdf, bdg, t1, apP, apQ, apR, p5, bdh, bdi, bdj, bdk, jg, bdl, apS, bdm, bdn int32
	var bdo, t2, apT, apU, apV, p6, bdp, bdq, bdr, bds, jh, bdt, apW, bdu, bdv, bdw int32
	var t3, apX, apY, apZ, p7, bdx, bdy, bdz, bdA, ji, bdB, ap0, bdC, bdD, bdE, t4 int32
	var ap1, ap2, ap3, p8, bdF, bdG, bdH, bdI, jj, bdJ, ap4, bdK, bdL, bdM, t5, ap5 int32
	var ap6, ap7, p9, bdN, bdO, bdP, bdQ, jk, bdR, ap8, bdS, bdT, bdU, t6, ap9, aqa int32
	var aqb, qa, bdV, bdW, bdX, bdY, jl, bdZ, aqc, bd0, bd1, bd2, t7, aqd, aqe, aqf int32
	var qb, bd3, bd4, bd5, bd6, jm, bd7, aqg, bd8, bd9, bea, t8, aqh, aqi, aqj, qc int32
	var beb, bec, bed, bee, jn, bef, aqk, beg, beh, bei, t9, aql, aqm, aqn, qd, bej int32
	var bek, bel, bem, jo, ben, aqo, beo, bep, beq, ua, aqp, aqq, aqr, qe, ber, bes int32
	var bet, beu, jp, bev, aqs, bew, bex, bey, ub, aqt, aqu, aqv, qf, bez, beA, beB int32
	var beC, jq, beD, aqw, beE, beF, beG, uc, aqx, aqy, aqz, qg, beH, beI, beJ, beK int32
	var jr, beL, aqA, beM, beN, beO, ud, aqB, aqC, aqD, qh, beP, beQ, beR, beS, js int32
	var beT, aqE, beU, beV, beW, ue, aqF, aqG, aqH, qi, beX, beY, beZ, be0, jt, be1 int32
	var aqI, be2, be3, be4, uf, aqJ, aqK, aqL, qj, be5, be6, be7, be8, ju, be9, aqM int32
	var bfa, bfb, bfc, ug, aqN, aqO, aqP, qk, bfd, bfe, bff, bfg, jv, bfh, aqQ, bfi int32
	var bfj, bfk, uh, aqR, aqS, aqT, ql, bfl, bfm, bfn, bfo, jw, bfp, aqU, bfq, bfr int32
	var bfs, ui, aqV, aqW, aqX, qm, bft, bfu, bfv, bfw, jx, bfx, aqY, bfy, bfz, bfA int32
	var uj, aqZ, aq0, aq1, qn, bfB, bfC, bfD, bfE, jy, bfF, aq2, bfG, bfH, bfI, uk int32
	var aq3, aq4, aq5, qo, bfJ, bfK, bfL, bfM, jz, bfN, aq6, bfO, bfP, bfQ, ul, aq7 int32
	var aq8, aq9, qp, bfR, bfS, bfT, bfU, jA, bfV, ara, bfW, bfX, bfY, um, arb, arc int32
	var ard, qq, bfZ, bf0, bf1, bf2, jB, bf3, are, bf4, bf5, bf6, un, arf, arg, arh int32
	var qr, bf7, bf8, bf9, bga, jC, bgb, ari, bgc, bgd, bge, uo, arj, ark, arl, qs int32
	var bgf, bgg, bgh, bgi, jD, bgj, arm, bgk, bgl, bgm, up, arn, aro, arp, qt, bgn int32
	var bgo, bgp, bgq, jE, bgr, arq, bgs, bgt, bgu, uq, arr, ars, art, qu, bgv, bgw int32
	var bgx, bgy, jF, bgz, aru, bgA, bgB, bgC, ur, arv, arw, arx, qv, bgD, bgE, bgF int32
	var bgG, jG, bgH, ary, bgI, bgJ, bgK, us, arz, arA, arB, qw, bgL, bgM, bgN, bgO int32
	var jH, bgP, arC, bgQ, bgR, bgS, ut, arD, arE, arF, qx, bgT, bgU, bgV, bgW, jI int32
	var bgX, arG, bgY, bgZ, bg0, uu, arH, arI, arJ, qy, bg1, bg2, bg3, bg4, jJ, bg5 int32
	var arK, bg6, bg7, bg8, uv, arL, arM, arN, qz, bg9, bha, bhb, bhc, jK, bhd, arO int32
	var bhe, bhf, bhg, uw, arP, arQ, arR, qA, bhh, bhi, bhj, bhk, jL, bhl, arS, bhm int32
	var bhn, bho, ux, arT, arU, arV, qB, bhp, bhq, bhr, bhs, jM, bht, arW, bhu, bhv int32
	var bhw, uy, arX, arY, arZ, qC, bhx, bhy, bhz, bhA, jN, bhB, ar0, bhC, bhD, bhE int32
	var uz, ar1, ar2, ar3, qD, bhF, bhG, bhH, bhI, jO, bhJ, ar4, bhK, bhL, bhM, uA int32
	var ar5, ar6, nc, ar7, ar8, ar9, bhN, bhO, bhP, uB, asa, asb, asc, asd, ase, asf int32
	var asg, ash, asi, asj, ask, asl, asm, asn, aso, asp, yh, yi, yj, asq, asr, ass int32
	var yk, yl, ym, yn, ast, yo, asu, yp, yq, yr, ys, yt, asv, yu, yv, yw int32
	var asw, yx, yy, yz, yA, yB, asx, bhQ, bhR, bhS, bhT, asy, asz, asA, asB, yC int32
	var yD, yE, yF, yG, asC, asD, asE, asF, asG, asH, asI, asJ, asK, dS, dT, dU int32
	var asL, asM, asN, asO, yH, asP, yI, yJ, yK, yL, yM, yN, asQ, asR, asS, asT int32
	var asU, asV, asW, asX, asY, ea, eb, ec, ed, ee, ef, yO, asZ, as0, as1, as2 int32
	var as3, yP, nd, as4, qE, qF, qG, qH, qI, as5, as6, as7, as8, uC, as9, ata int32
	var atb, atc, atd, ate, atf, uD, qJ, uE, qK, jP, jQ, jR, jS, jT, atg, uF int32
	var uG, uH, uI, uJ, ath, uK, uL, uM, uN, uO, ati, uP, uQ, uR, uS, atj int32
	var uT, qL, qM, qN, atk, atl, atm, atn, ato, atp, atq, eg, eh, ei, ej, ek int32
	var atr, uU, qO, ats, ne, nf, ng, nh, ni, nj, yQ, bR, bS, bT, bU, bV int32
	var yR, yS, yT, att, yU, uV, nk, eW, eX, atu, atv, atw, yV, yW, yX, atx int32
	var aty, atz, atA, atB, yY, yZ, y0, y1, y2, y3, atC, atD, atE, atF, uW, uX int32
	var uY, atG, atH, atI, y4, y5, y6, atJ, atK, atL, atM, y7, y8, y9, za, zb int32
	var zc, qP, qQ, qR, qS, qT, qU, qV, atN, atO, zd, atP, ze, zf, zg, zh int32
	var zi, zj, atQ, atR, zk, zl, zm, zn, zo, zp, atS, atT, atU, zq, atV, atW int32
	var atX, atY, atZ, at0, nl, nm, nn, no, zr, jU, jV, jW, uZ, at1, X, Y int32
	var Z, aa, ab, at2, at3, at4, at5, u0, dj, dk, dl, dm, zs, qW, qX, qY int32
	var jX, jY, jZ, j0, at6, at7, at8, at9, zt, u1, aua, aub, auc, aud, aue, auf int32
	var aug, auh, aui, auj, auk, aul, u2, aum, aun, auo, zu, u3, u4, aup, auq, aur int32
	var aus, aut, auu, auv, auw, u5, zv, zw, zx, zy, aux, auy, auz, auA, zz, u6 int32
	var u7, cG, cH, cI, cJ, cK, cL, zA, gf, gg, gh, auB, qZ, np, auC, u8 int32
	var u9, va, vb, auD, j1, j2, j3, j4, j5, auE, vc, vd, ve, vf, auF, auG int32
	var auH, auI, auJ, auK, auL, vg, auM, auN, auO, zB, auP, auQ, auR, vh, q0, q1 int32
	var q2, q3, q4, q5, q6, q7, q8, q9, ra, zC, fc, fd, fe, ff, fg, fh int32
	var fi, zD, auS, auT, auU, zE, j6, j7, j8, j9, ka, kb, zF, dn, do, dp int32
	var dq, dr, eD, eE, eF, eG, eH, auV, rb, rc, rd, re, auW, zG, auX, kc int32
	var kd, zH, zI, zJ, ds, dt, du, dv, auY, vi, vj, vk, vl, vm, auZ, zK int32
	var zL, zM, zN, zO, au0, rf, rg, rh, ri, zP, zQ, zR, zS, zT, au1, eI int32
	var eJ, eK, eL, eM, eN, eO, au2, nq, ke, nr, rj, rk, rl, rm, vn, au3 int32
	var au4, L, N, O, P, Q, au5, rn, ro, rp, au6, au7, au8, au9, ava, avb int32
	var avc, avd, ave, avf, vo, bW, bX, zU, am, an, ao, ap, zV, zW, zX, zY int32
	var zZ, avg, y, z, A, B, C, D, E, avh, rq, rr, avi, avj, avk, vp int32
	var vq, vr, vs, kf, kg, kh, ki, kj, z0, avl, avm, avn, vt, avo, avp, rs int32
	var rt, ru, rv, rw, cW, cX, cY, ns, nt, nu, nv, nw, avq, gi, gj, gk int32
	var gl, gm, gn, avr, avs, avt, avu, avv, avw, avx, avy, el, em, en, rx, ry int32
	var rz, rA, nx, ny, nz, nA, nB, eY, eZ, e0, e1, e2, e3, avz, vu, vv int32
	var rB, rC, rD, avA, rE, rF, rG, rH, rI, gp, gq, gr, gs, gt, gu, bb int32
	var bc, bd, be, bf, bg, bh, avB, f, e, g, h, i, j, k, l, n int32
	var avC, avD, z1, z2, z3, z4, z5, z6, z7, z8, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, avE, avF, rJ, rK, rL, rM, rN, rO, rP, rQ, kk, kl, km, kn int32
	var fj, ko, kp, kq, kr, avG, avH, z9, Aa, Ab, Ac, Ad, Ae, Af, Ag, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, avI, avJ, rR, rS, rT, rU, rV, rW, rX int32
	var q, r, s, t, u, v, w, avK, avL, rY, rZ, r0, r1, r2, r3, vw int32
	var vx, vy, vz, vA, vB, avM, avN, r4, r5, r6, r7, r8, r9, sa, sb, sc int32
	var sd, avO, avP, ks, kt, ku, kv, avQ, avR, avS, avT, avU, avV, avW, bhU, bhV int32
	var bhW, Ah, Ai, avX, avY, c, d, bhX, avZ, bhY, bhZ, Aj, av0, vC, bh0, av1 int32
	var av2, bh1, bh2, bh3, bh4, bh5, bh6, av3, Ak int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = awd, azA, azI, azQ, aAK, aAL, aAV, aA5, aA6, aBg, aBs, aBE, aBV, aB7, aCh, aCr
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aCC, aCN, aCW, aC9, aDl, aDv, aDK, aDZ, aEe, aEt, aEI, aE4, aFE, aFV, aF7, aGj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aGt, aGK, aGU, aG4, aHl, aHv, aHF, aHR, aH1, aIi, aIu, aIG, aIQ, aI7, aJj, aJv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aJF, aJW, aJ8, aKi, aKz, aKL, aKV, aLc, aLo, aLA, aLK, aL1, aMd, aMp, aMB, aMN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aMX, aNl, aNx, aNJ, aNV, aN5, aOm, aOw, aON, aOZ, aPb, aPn, aPz, aPJ, aP0, aQy
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aQW, aQX, aQ7, aRm, aRI, aR4, aSs, aSE, aSQ, aS2, aTc, aTy, aTW, aT8, aT9, aUj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aUH, aUT, aU3, aVr, aVs, aVE, aVO, aWh, aWQ, aW2, aXc, aXr, aXI, aXS, aYe, aYv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aYF, aY3, aZf, aZn, aZH, aZR, a0e, a0A, a0T, a08, a1w, a1E, a1T, a18, a2p, a2z
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a2O, a3l, a3m, a3u, a3v, a3F, a3P, a31, a32, a4d, a4n, a4z, a4J, a4R, a44, a5g
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a5o, a5B, a5N, a5V, a58, a6k, a6s, a6I, a9g, a9M, a9Y, a96, bae, bam, bav, baD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = baL, baT, ba1, ba9, bbh, bbp, bbx, bbF, bbN, bbV, bb3, bcb, bcj, bcr, bcz, bcH
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bcP, bcX, bc5, bdd, bdl, bdt, bdB, bdJ, bdR, bdZ, bd7, bef, ben, bev, beD, beL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = beT, be1, be9, bfh, bfp, bfx, bfF, bfN, bfV, bf3, bgb, bgj, bgr, bgz, bgH, bgP
	_, _, _, _, _, _, _, _ = bgX, bg5, bhd, bhl, bht, bhB, bhJ, bhT
	av4 = m.G0
	b = av4 - 304
	m.G0 = b
	av5 = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(av5)+uint32(_consts[0])))
	if Al == 0 {
		goto of
	}
	if Al != l0 {
		goto og
	}
	Ak = 0
aW:
	m.G0 = b + 304
	return Ak
of:
	Am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Am {
		goto oh
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Am + 1
oh:
	An = m.G1
	*(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[0]))) = l0
	se = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[1]))) = se
	vD = 0
	if se != 0 {
		goto oi
	}
	c = vD
	d = 1
a:
	bhX = m.G1
	avZ = *(*int32)(unsafe.Add(a, uint32(bhX)+uint32(_consts[0])))
	if avZ == 0 {
		goto oj
	}
	bhY = m.G1
	bhZ = *(*int32)(unsafe.Add(a, uint32(bhY)+uint32(_consts[1])))
	if c^1|base.B2i32(bhZ == 0) != 0 {
		vC = avZ
		goto ok
	}
	Aj = m.G1
	Fn1009(m, Aj+37651, d, Aj+2354)
	a = m.M
	av0 = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[0])))
	if av0 == 0 {
		goto C
	}
	vC = av0
ok:
	bh0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(bh0)+uint32(_consts[0]))) = 0
	av1 = *(*int32)(unsafe.Add(a, uint32(vC)))
	if 1073741823 < av1 {
		goto C
	}
	av2 = av1 + -1
	*(*int32)(unsafe.Add(a, uint32(vC))) = av2
	if av2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, vC)
	a = m.M
C:
	bh5 = m.G1
	bh6 = *(*int32)(unsafe.Add(a, uint32(bh5)+uint32(_consts[0])))
	if bh6 != 0 {
		goto ol
	}
	av3 = -1
om:
	Ak = av3
	goto aW
og:
	av6 = m.G1
	av7 = m.G6
	av8 = *(*int32)(unsafe.Add(a, uint32(av7)))
	m.Env.PyErr_SetString(m, av8, av6+94705)
	a = m.M
	Ak = -1
	goto aW
oi:
	Ao = *(*int32)(unsafe.Add(a, uint32(se)))
	if 1073741823 < Ao {
		goto on
	}
	*(*int32)(unsafe.Add(a, uint32(se))) = Ao + 1
on:
	Ap = m.G1
	Aq = m.Env.PyImport_AddModuleRef(m, Ap+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[2]))) = Aq
	if Aq == 0 {
		c = vD
		d = 1
		goto a
	}
	Ar = m.G1
	As = m.Env.PyImport_AddModuleRef(m, Ar+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[3]))) = As
	if As == 0 {
		c = vD
		d = 1
		goto a
	}
	At = 0
	vE = m.G1
	av9 = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[0])))
	awa = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[2])))
	awb = m.Env.PyObject_SetAttrString(m, av9, vE+79331, awa)
	a = m.M
	if !(At <= awb) {
		c = At
		d = 1
		goto a
	}
	awc = m.G7
	vF = *(*int32)(unsafe.Add(a, uint32(awc)))
	if vF&-65536 == 51314688 {
		goto oo
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = int32(uint32(vF) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+84))) = int32(uint32(vF)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 64424509443
	vG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = vG + 37656
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = vG + 50919
	Au = b + 96
	awd = m.Env.PyOS_snprintf(m, Au, int32(200), vG+70480, b+64)
	a = m.M
	Av = 1
	vH = 0
	awe = m.Env.PyErr_WarnEx(m, vH, Au, Av)
	a = m.M
	if awe < vH {
		c = vH
		d = Av
		goto a
	}
oo:
	Aw = 0
	awf = m.G1
	Ax = m.Env.PyTuple_New(m, Aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(awf)+uint32(_consts[4]))) = Ax
	if Ax == 0 {
		c = Aw
		d = 1
		goto a
	}
	Ay = 0
	Az = m.G1
	AA = m.Env.PyBytes_FromStringAndSize(m, Az+99017, Ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[5]))) = AA
	if AA == 0 {
		c = Ay
		d = 1
		goto a
	}
	AB = 0
	AC = m.G1
	AD = m.Env.PyUnicode_FromStringAndSize(m, AC+99017, AB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[6]))) = AD
	if AD == 0 {
		c = AB
		d = 1
		goto a
	}
	vI = 0
	cZ = m.Env.PyBytes_FromStringAndSize(m, vI, int32(29798))
	a = m.M
	if cZ == vI {
		c = vI
		d = 1
		goto a
	}
	nC = cZ + 16
	AE = 0
	AF = AE
	vJ = AE
op:
	awg = m.G1
	awh = int32(*(*uint8)(unsafe.Add(a, uint32(awg+136560+vJ))))
	kw = AF
	sf = awh | 65280
	gv = vJ + 1
oq:
	if sf&1 == 0 {
		goto or
	}
	awi = m.G1
	awj = int32(*(*uint8)(unsafe.Add(a, uint32(awi+136560+gv))))
	*(*uint8)(unsafe.Add(a, uint32(nC+kw))) = uint8(awj)
	AG = 1
	sh = kw + AG
	si = gv + AG
os:
	if 29798 <= uint32(sh) {
		goto ot
	}
	if sf&512 == 0 {
		AF = sh
		vJ = si
		goto op
	}
	kw = sh
	sf = int32(uint32(sf) >> 1)
	gv = si
	goto oq
ot:
	if si != 15074 {
		goto ou
	}
	vO = 0
	vP = vO
	sj = vO
	vQ = vO
ov:
	awn = m.G1
	AK = int32(*(*uint8)(unsafe.Add(a, uint32(awn+132992+sj))))
	AL = 0
	sk = m.Env.PyUnicode_DecodeUTF8(m, nC+vP, AK, AL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = sk
	if sk == AL {
		sl = sk
		goto aX
	}
	if uint32(vQ) < 239 {
		sl = sk
		goto aX
	}
	m.Env.PyUnicode_InternInPlace(m, b+96)
	a = m.M
	awo = *(*int32)(unsafe.Add(a, uint32(b)+96))
	sl = awo
aX:
	if sl != 0 {
		goto ow
	}
	AM = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < AM {
		goto aY
	}
	AN = AM + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = AN
	if AN != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
aY:
	c = 0
	d = 1
	goto a
or:
	AH = gv + 2
	awk = m.G1
	AI = awk + 136560 + gv
	AJ = int32(*(*int8)(unsafe.Add(a, uint32(AI))))
	vK = AJ & 255
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(AI+1))))
	if AJ <= -1 {
		goto ox
	}
	vL = AH
	sg = nD
	vM = vK
aZ:
	vN = sg + 3
	if vN == 0 {
		goto oy
	}
	base.MemoryCopy(m, nC+kw, nC+(kw-(vM+sg))+-3, vN)
oy:
	sh = vN + kw
	si = vL
	goto os
ox:
	if !(base.I32_extend8_s(nD) < 0) {
		vL = AH
		sg = nD & 31
		vM = nD<<2&384 + vK
		goto aZ
	}
	awl = m.G1
	awm = int32(*(*uint8)(unsafe.Add(a, uint32(awl+136560+gv+2))))
	vL = gv + 3
	sg = awm
	vM = nD<<7&16256 + vK
	goto aZ
ou:
	bhU = m.G1
	bhV = m.G6
	bhW = *(*int32)(unsafe.Add(a, uint32(bhV)))
	m.Env.PyErr_SetString(m, bhW, bhU+69012)
	a = m.M
	Ah = 0
	Ai = 1
	avX = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < avX {
		c = Ah
		d = Ai
		goto a
	}
	avY = avX + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = avY
	if avY != 0 {
		c = Ah
		d = Ai
		goto a
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	c = Ah
	d = Ai
	goto a
oz:
	vR = AO
	sm = -520
oA:
	AQ = m.G1
	awq = int32(*(*uint16)(unsafe.Add(a, uint32(AQ+136032+sm+520))))
	AR = awq & 2047
	AS = m.Env.PyBytes_FromStringAndSize(m, nC+vR, AR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(AQ+883668+sm)+uint32(_consts[7]))) = AS
	if AS != 0 {
		goto oB
	}
	vS = 0
	vT = 1
	AT = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < AT {
		c = vS
		d = vT
		goto a
	}
	AU = AT + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = AU
	if AU != 0 {
		c = vS
		d = vT
		goto a
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	c = vS
	d = vT
	goto a
ow:
	awp = m.G1
	*(*int32)(unsafe.Add(a, uint32(awp+883668+sj+1080))) = sl
	AO = vP + AK
	AP = vQ + 1
	if AP != 758 {
		vP = AO
		sj = sj + 4
		vQ = AP
		goto ov
	}
	goto oz
oC:
	AW = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < AW {
		goto a0
	}
	AX = AW + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = AX
	if AX != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
a0:
	vU = 1080
oD:
	vV = 1
	awr = m.G1
	aws = *(*int32)(unsafe.Add(a, uint32(awr+883668+vU)))
	awt = m.Env.PyObject_Hash(m, aws)
	a = m.M
	if awt == -1 {
		goto oE
	}
	AY = vU + 4
	if AY != 4632 {
		vU = AY
		goto oD
	}
	fk = 0
	awu = m.G1
	AZ = m.Env.PyLong_FromLong(m, fk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(awu)+uint32(_consts[8]))) = AZ
	if AZ == fk {
		c = fk
		d = vV
		goto a
	}
	awv = m.G1
	A0 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(awv)+uint32(_consts[9]))) = A0
	if A0 == 0 {
		c = fk
		d = vV
		goto a
	}
	nE = 1
	aww = m.G1
	A1 = m.Env.PyLong_FromLong(m, nE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aww)+uint32(_consts[10]))) = A1
	if A1 == 0 {
		c = fk
		d = nE
		goto a
	}
	awx = m.G1
	A2 = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(awx)+uint32(_consts[11]))) = A2
	if A2 == 0 {
		c = fk
		d = nE
		goto a
	}
	awy = m.G1
	A3 = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(awy)+uint32(_consts[12]))) = A3
	if A3 == 0 {
		c = fk
		d = nE
		goto a
	}
	awz = m.G1
	A4 = m.Env.PyLong_FromLong(m, int32(78))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(awz)+uint32(_consts[13]))) = A4
	if A4 == 0 {
		c = fk
		d = nE
		goto a
	}
	awA = m.Env.PyErr_Occurred(m)
	a = m.M
	if awA != 0 {
		goto h
	}
	awB = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = awB
	A5 = 1
	nF = m.Env.PyTuple_Pack(m, A5, b+48)
	a = m.M
	if nF == 0 {
		goto oF
	}
	A6 = m.G1
	A7 = Fn977(m, 0, A6+704432, nF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[14]))) = A7
	A8 = *(*int32)(unsafe.Add(a, uint32(nF)))
	if 1073741823 < A8 {
		vW = A7
		goto oG
	}
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(nF))) = A9
	if A9 != 0 {
		goto oH
	}
	m.Env.X_Py_Dealloc(m, nF)
	a = m.M
oH:
	awC = m.G1
	awD = *(*int32)(unsafe.Add(a, uint32(awC)+uint32(_consts[14])))
	vW = awD
oG:
	if vW != 0 {
		Ba = vW
		goto a1
	}
oF:
	awE = m.Env.PyErr_Occurred(m)
	a = m.M
	if awE == 0 {
		goto oI
	}
	c = 1
	d = A5
	goto a
oB:
	AV = sm + 4
	if AV != 0 {
		vR = vR + AR
		sm = AV
		goto oA
	}
	goto oC
h:
	avW = 1
	c = avW
	d = avW
	goto a
a2:
	awM = m.Env.PyErr_Occurred(m)
	a = m.M
	if awM != 0 {
		goto h
	}
	awN = m.G1
	awO = *(*int32)(unsafe.Add(a, uint32(awN)+uint32(_consts[15])))
	if awO == 0 {
		goto oJ
	}
	vX = m.G1
	awP = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[0])))
	awQ = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[16])))
	awR = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[17])))
	awS = m.Env.PyObject_SetAttr(m, awP, awQ, awR)
	a = m.M
	if awS < 0 {
		goto h
	}
oJ:
	vY = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if vY == 0 {
		goto h
	}
	awT = m.G1
	awU = m.Env.PyDict_GetItemString(m, vY, awT+37656)
	a = m.M
	if awU != 0 {
		goto oK
	}
	Bk = m.G1
	awV = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[0])))
	awW = m.Env.PyDict_SetItemString(m, vY, Bk+37656, awV)
	a = m.M
	if awW < 0 {
		goto h
	}
oK:
	awX = Fn978(m)
	a = m.M
	if awX < 0 {
		goto h
	}
	awY = Fn979(m)
	a = m.M
	if awY < 0 {
		goto h
	}
	awZ = Fn980(m)
	a = m.M
	if awZ < 0 {
		goto h
	}
	aw0 = Fn981(m)
	a = m.M
	if aw0 < 0 {
		goto h
	}
	aw1 = Fn982(m)
	a = m.M
	if aw1 < 0 {
		goto h
	}
	aw2 = Fn983(m)
	a = m.M
	if aw2 < 0 {
		goto h
	}
	aw3 = Fn984(m)
	a = m.M
	if aw3 < 0 {
		goto h
	}
	aw4 = Fn985(m)
	a = m.M
	if aw4 < 0 {
		goto h
	}
	aw5 = Fn986(m)
	a = m.M
	if aw5 < 0 {
		goto h
	}
	aw6 = Fn987(m)
	a = m.M
	if aw6 < 0 {
		goto h
	}
	aw7 = Fn988(m)
	a = m.M
	if aw7 < 0 {
		goto h
	}
	aw8 = Fn989(m)
	a = m.M
	if aw8 < 0 {
		goto h
	}
	aw9 = Fn990(m)
	a = m.M
	if aw9 < 0 {
		goto h
	}
	axa = Fn991(m)
	a = m.M
	if axa < 0 {
		goto h
	}
	axb = Fn992(m)
	a = m.M
	if axb < 0 {
		goto h
	}
	axc = Fn993(m)
	a = m.M
	if axc < 0 {
		goto h
	}
	axd = Fn994(m)
	a = m.M
	if axd < 0 {
		goto h
	}
	fl = 1
	axe = Fn995(m)
	a = m.M
	if 0 <= axe {
		goto oL
	}
	c = fl
	d = 1
	goto a
oE:
	c = 0
	d = vV
	goto a
a1:
	Bb = m.G1
	Bc = Fn977(m, Ba, Bb+704520, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[18]))) = Bc
	if Bc != 0 {
		goto oM
	}
	awH = m.Env.PyErr_Occurred(m)
	a = m.M
	if awH != 0 {
		goto h
	}
oM:
	Bd = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if Bd == 0 {
		goto ae
	}
	awI = m.G1
	nG = m.Env.PyUnicode_FromStringAndSize(m, awI+86372, int32(9))
	a = m.M
	if nG == 0 {
		goto ae
	}
	nH = m.Env.PyObject_GetItem(m, Bd, nG)
	a = m.M
	Be = *(*int32)(unsafe.Add(a, uint32(nG)))
	if 1073741823 < Be {
		goto a3
	}
	Bf = Be + -1
	*(*int32)(unsafe.Add(a, uint32(nG))) = Bf
	if Bf != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, nG)
	a = m.M
a3:
	if nH == 0 {
		goto ae
	}
	Bg = m.Env.PyObject_IsTrue(m, nH)
	a = m.M
	Bh = *(*int32)(unsafe.Add(a, uint32(nH)))
	if 1073741823 < Bh {
		goto a4
	}
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(nH))) = Bi
	if Bi != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, nH)
	a = m.M
a4:
	if Bg == -1 {
		goto ae
	}
	awJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(awJ)+uint32(_consts[19]))) = Bg
	goto a2
oI:
	awF = m.G1
	awG = *(*int32)(unsafe.Add(a, uint32(awF)+uint32(_consts[14])))
	Ba = awG
	goto a1
ae:
	Bj = 1
	awK = m.G1
	*(*int32)(unsafe.Add(a, uint32(awK)+uint32(_consts[19]))) = Bj
	awL = m.Env.PyErr_Occurred(m)
	a = m.M
	if awL == 0 {
		goto a2
	}
	c = 1
	d = Bj
	goto a
oL:
	vZ = 0
	axf = m.G1
	axg = *(*int32)(unsafe.Add(a, uint32(axf)+uint32(_consts[20])))
	kx = Fn996(m, axg, vZ, vZ)
	a = m.M
	if kx == 0 {
		c = fl
		d = 70
		goto a
	}
	Bl = m.G1
	axh = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[1])))
	axi = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[20])))
	axj = m.Env.PyDict_SetItem(m, axh, axi, kx)
	a = m.M
	if 0 <= axj {
		goto oN
	}
	rB = 70
	rC = kx
	rD = vZ
af:
	avA = 0
	rE = rB
	rF = rC
	rG = avA
	rH = rD
	rI = avA
ag:
	gp = rE
	gq = rF
	gr = rG
	gs = rH
	gt = rI
	gu = 0
E:
	bb = gp
	bc = gq
	bd = gr
	be = gs
	bf = gt
	bg = gu
	bh = 0
i:
	avB = 0
	f = bb
	e = bc
	g = bd
	h = be
	i = avB
	j = avB
	k = bf
	l = bg
	n = bh
b:
	avC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < avC {
		goto a5
	}
	avD = avC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = avD
	if avD != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a5:
	z1 = f
	z2 = g
	z3 = n
	z4 = i
	z5 = j
	z6 = h
	z7 = k
	z8 = l
oO:
	if z5 == 0 {
		rJ = z1
		rK = z2
		rL = z3
		rM = z4
		rN = z6
		rO = z7
		rP = z8
		goto av
	}
	aT = z1
	aU = z2
	aV = z3
	aW = z4
	aX = z5
	aY = z6
	aZ = z7
	a0 = z8
k:
	avE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < avE {
		rJ = aT
		rK = aU
		rL = aV
		rM = aW
		rN = aY
		rO = aZ
		rP = a0
		goto av
	}
	avF = avE + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = avF
	if avF != 0 {
		rJ = aT
		rK = aU
		rL = aV
		rM = aW
		rN = aY
		rO = aZ
		rP = a0
		goto av
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	rJ = aT
	rK = aU
	rL = aV
	rM = aW
	rN = aY
	rO = aZ
	rP = a0
av:
	rQ = 0
	if rM == rQ {
		z9 = rJ
		Aa = rQ
		Ab = rK
		Ac = rQ
		Ad = rL
		Ae = rN
		Af = rO
		Ag = rP
		goto oP
	}
	kk = rJ
	kl = rQ
	km = rK
	kn = rL
	fj = rM
	ko = rQ
	kp = rN
	kq = rO
	kr = rP
M:
	avG = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < avG {
		goto a6
	}
	avH = avG + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = avH
	if avH != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
a6:
	z9 = kk
	Aa = kl
	Ab = km
	Ac = ko
	Ad = kn
	Ae = kp
	Af = kq
	Ag = kr
oP:
	if Ad == 0 {
		rR = z9
		rS = Aa
		rT = Ab
		rU = Ac
		rV = Ae
		rW = Af
		rX = Ag
		goto aw
	}
	dV = z9
	dW = Aa
	dX = Ab
	dY = Ac
	dZ = Ad
	d0 = Ae
	d1 = Af
	d2 = Ag
x:
	avI = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < avI {
		rR = dV
		rS = dW
		rT = dX
		rU = dY
		rV = d0
		rW = d1
		rX = d2
		goto aw
	}
	avJ = avI + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = avJ
	if avJ != 0 {
		rR = dV
		rS = dW
		rT = dX
		rU = dY
		rV = d0
		rW = d1
		rX = d2
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
	rR = dV
	rS = dW
	rT = dX
	rU = dY
	rV = d0
	rW = d1
	rX = d2
aw:
	if rX == 0 {
		rY = rR
		rZ = rS
		r0 = rT
		r1 = rU
		r2 = rV
		r3 = rW
		goto ax
	}
	q = rR
	r = rS
	s = rT
	t = rU
	u = rV
	v = rW
	w = rX
c:
	avK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < avK {
		rY = q
		rZ = r
		r0 = s
		r1 = t
		r2 = u
		r3 = v
		goto ax
	}
	avL = avK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = avL
	if avL != 0 {
		rY = q
		rZ = r
		r0 = s
		r1 = t
		r2 = u
		r3 = v
		goto ax
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	rY = q
	rZ = r
	r0 = s
	r1 = t
	r2 = u
	r3 = v
ax:
	if r0 == 0 {
		r4 = rY
		r5 = rZ
		r6 = r1
		r7 = r2
		r8 = r3
		goto ay
	}
	vw = rY
	vx = rZ
	vy = r0
	vz = r1
	vA = r2
	vB = r3
oQ:
	avM = *(*int32)(unsafe.Add(a, uint32(vy)))
	if 1073741823 < avM {
		r4 = vw
		r5 = vx
		r6 = vz
		r7 = vA
		r8 = vB
		goto ay
	}
	avN = avM + -1
	*(*int32)(unsafe.Add(a, uint32(vy))) = avN
	if avN != 0 {
		r4 = vw
		r5 = vx
		r6 = vz
		r7 = vA
		r8 = vB
		goto ay
	}
	m.Env.X_Py_Dealloc(m, vy)
	a = m.M
	r4 = vw
	r5 = vx
	r6 = vz
	r7 = vA
	r8 = vB
ay:
	if r8 == 0 {
		ks = r4
		kt = r5
		ku = r6
		kv = r7
		goto az
	}
	r9 = r4
	sa = r5
	sb = r6
	sc = r7
	sd = r8
a7:
	avO = *(*int32)(unsafe.Add(a, uint32(sd)))
	if 1073741823 < avO {
		ks = r9
		kt = sa
		ku = sb
		kv = sc
		goto az
	}
	avP = avO + -1
	*(*int32)(unsafe.Add(a, uint32(sd))) = avP
	if avP != 0 {
		ks = r9
		kt = sa
		ku = sb
		kv = sc
		goto az
	}
	m.Env.X_Py_Dealloc(m, sd)
	a = m.M
	ks = r9
	kt = sa
	ku = sb
	kv = sc
az:
	if ku == 0 {
		goto aA
	}
	avQ = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < avQ {
		goto aA
	}
	avR = avQ + -1
	*(*int32)(unsafe.Add(a, uint32(ku))) = avR
	if avR != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ku)
	a = m.M
aA:
	if kt == 0 {
		goto aB
	}
	avS = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < avS {
		goto aB
	}
	avT = avS + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = avT
	if avT != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
aB:
	if kv == 0 {
		c = fl
		d = ks
		goto a
	}
	avU = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < avU {
		c = fl
		d = ks
		goto a
	}
	avV = avU + -1
	*(*int32)(unsafe.Add(a, uint32(kv))) = avV
	if avV != 0 {
		c = fl
		d = ks
		goto a
	}
	m.Env.X_Py_Dealloc(m, kv)
	a = m.M
	c = fl
	d = ks
	goto a
oN:
	Bm = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < Bm {
		goto a8
	}
	Bn = Bm + -1
	*(*int32)(unsafe.Add(a, uint32(kx))) = Bn
	if Bn != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, kx)
	a = m.M
a8:
	v0 = 0
	axk = m.G1
	axl = *(*int32)(unsafe.Add(a, uint32(axk)+uint32(_consts[21])))
	ky = Fn996(m, axl, v0, v0)
	a = m.M
	if ky == 0 {
		c = fl
		d = 71
		goto a
	}
	Bo = m.G1
	axm = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[1])))
	axn = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[21])))
	axo = m.Env.PyDict_SetItem(m, axm, axn, ky)
	a = m.M
	if !(0 <= axo) {
		rB = 71
		rC = ky
		rD = v0
		goto af
	}
	Bp = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < Bp {
		goto a9
	}
	Bq = Bp + -1
	*(*int32)(unsafe.Add(a, uint32(ky))) = Bq
	if Bq != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ky)
	a = m.M
a9:
	sn = 0
	axp = m.G1
	axq = *(*int32)(unsafe.Add(a, uint32(axp)+uint32(_consts[22])))
	kz = Fn996(m, axq, sn, sn)
	a = m.M
	if kz == 0 {
		c = fl
		d = 72
		goto a
	}
	Br = m.G1
	axr = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[1])))
	axs = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[22])))
	axt = m.Env.PyDict_SetItem(m, axr, axs, kz)
	a = m.M
	if !(0 <= axt) {
		rB = 72
		rC = kz
		rD = sn
		goto af
	}
	Bs = *(*int32)(unsafe.Add(a, uint32(kz)))
	if 1073741823 < Bs {
		goto ba
	}
	Bt = Bs + -1
	*(*int32)(unsafe.Add(a, uint32(kz))) = Bt
	if Bt != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, kz)
	a = m.M
ba:
	Bu = m.G1
	axu = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = axu
	axv = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[24])))
	gw = Fn996(m, axv, b+96, 1)
	a = m.M
	if gw == 0 {
		c = 1
		d = 73
		goto a
	}
	Bv = 73
	axw = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(axw)+uint32(_consts[23])))
	kA = Fn997(m, gw, Bw)
	a = m.M
	if kA == 0 {
		Bx = 0
		rE = Bv
		rF = gw
		rG = Bx
		rH = sn
		rI = Bx
		goto ag
	}
	axx = m.G1
	axy = *(*int32)(unsafe.Add(a, uint32(axx)+uint32(_consts[1])))
	axz = m.Env.PyDict_SetItem(m, axy, Bw, kA)
	a = m.M
	if !(0 <= axz) {
		kB = 0
		f = Bv
		e = gw
		g = kB
		h = kB
		i = kB
		j = kA
		k = kB
		l = kB
		n = kB
		goto b
	}
	By = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < By {
		goto bb
	}
	Bz = By + -1
	*(*int32)(unsafe.Add(a, uint32(kA))) = Bz
	if Bz != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, kA)
	a = m.M
bb:
	BA = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < BA {
		goto bc
	}
	BB = BA + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = BB
	if BB != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
bc:
	BC = m.G1
	axA = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = axA
	axB = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[26])))
	gx = Fn996(m, axB, b+96, 1)
	a = m.M
	if gx == 0 {
		c = 1
		d = 74
		goto a
	}
	BD = 74
	axC = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(axC)+uint32(_consts[25])))
	kC = Fn997(m, gx, BE)
	a = m.M
	if kC == 0 {
		vu = BD
		vv = gx
		goto ah
	}
	axD = m.G1
	axE = *(*int32)(unsafe.Add(a, uint32(axD)+uint32(_consts[1])))
	axF = m.Env.PyDict_SetItem(m, axE, BE, kC)
	a = m.M
	if 0 <= axF {
		goto oR
	}
	kD = 0
	f = BD
	e = gx
	g = kD
	h = kD
	i = kD
	j = kC
	k = kD
	l = kD
	n = kD
	goto b
ah:
	rB = vu
	rC = vv
	rD = 0
	goto af
oR:
	BF = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < BF {
		goto bd
	}
	BG = BF + -1
	*(*int32)(unsafe.Add(a, uint32(kC))) = BG
	if BG != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, kC)
	a = m.M
bd:
	BH = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < BH {
		goto be
	}
	BI = BH + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = BI
	if BI != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
be:
	BJ = m.G1
	axG = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = axG
	axH = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[28])))
	gy = Fn996(m, axH, b+96, 1)
	a = m.M
	if gy == 0 {
		c = 1
		d = 75
		goto a
	}
	BK = 75
	axI = m.G1
	axJ = *(*int32)(unsafe.Add(a, uint32(axI)+uint32(_consts[27])))
	kE = Fn997(m, gy, axJ)
	a = m.M
	if kE == 0 {
		vu = BK
		vv = gy
		goto ah
	}
	BL = m.G1
	axK = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[1])))
	axL = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[29])))
	axM = m.Env.PyDict_SetItem(m, axK, axL, kE)
	a = m.M
	if !(0 <= axM) {
		kF = 0
		f = BK
		e = gy
		g = kF
		h = kF
		i = kF
		j = kE
		k = kF
		l = kF
		n = kF
		goto b
	}
	BM = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < BM {
		goto bf
	}
	BN = BM + -1
	*(*int32)(unsafe.Add(a, uint32(kE))) = BN
	if BN != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, kE)
	a = m.M
bf:
	BO = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < BO {
		goto bg
	}
	BP = BO + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = BP
	if BP != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
bg:
	BQ = m.G1
	axN = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = axN
	axO = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[28])))
	gz = Fn996(m, axO, b+96, 1)
	a = m.M
	if gz == 0 {
		c = 1
		d = 76
		goto a
	}
	BR = 76
	axP = m.G1
	BS = *(*int32)(unsafe.Add(a, uint32(axP)+uint32(_consts[30])))
	kG = Fn997(m, gz, BS)
	a = m.M
	if kG == 0 {
		vu = BR
		vv = gz
		goto ah
	}
	axQ = m.G1
	axR = *(*int32)(unsafe.Add(a, uint32(axQ)+uint32(_consts[1])))
	axS = m.Env.PyDict_SetItem(m, axR, BS, kG)
	a = m.M
	if !(0 <= axS) {
		kH = 0
		f = BR
		e = gz
		g = kH
		h = kH
		i = kH
		j = kG
		k = kH
		l = kH
		n = kH
		goto b
	}
	BT = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < BT {
		goto bh
	}
	BU = BT + -1
	*(*int32)(unsafe.Add(a, uint32(kG))) = BU
	if BU != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, kG)
	a = m.M
bh:
	BV = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < BV {
		goto bi
	}
	BW = BV + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = BW
	if BW != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
bi:
	BX = m.G1
	axT = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = axT
	axU = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[28])))
	gA = Fn996(m, axU, b+96, 1)
	a = m.M
	if gA == 0 {
		c = 1
		d = 77
		goto a
	}
	BY = 77
	axV = m.G1
	BZ = *(*int32)(unsafe.Add(a, uint32(axV)+uint32(_consts[31])))
	kI = Fn997(m, gA, BZ)
	a = m.M
	if kI == 0 {
		vu = BY
		vv = gA
		goto ah
	}
	axW = m.G1
	axX = *(*int32)(unsafe.Add(a, uint32(axW)+uint32(_consts[1])))
	axY = m.Env.PyDict_SetItem(m, axX, BZ, kI)
	a = m.M
	if !(0 <= axY) {
		kJ = 0
		f = BY
		e = gA
		g = kJ
		h = kJ
		i = kJ
		j = kI
		k = kJ
		l = kJ
		n = kJ
		goto b
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(kI)))
	if 1073741823 < B0 {
		goto bj
	}
	B1 = B0 + -1
	*(*int32)(unsafe.Add(a, uint32(kI))) = B1
	if B1 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, kI)
	a = m.M
bj:
	B2 = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < B2 {
		goto bk
	}
	B3 = B2 + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = B3
	if B3 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
bk:
	v1 = m.G1
	axZ = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[1])))
	ax0 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[32])))
	ax1 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[33])))
	ax2 = m.Env.PyDict_SetItem(m, axZ, ax0, ax1)
	a = m.M
	if !(0 <= ax2) {
		c = 1
		d = 83
		goto a
	}
	ax3 = m.G1
	ax4 = *(*int32)(unsafe.Add(a, uint32(ax3)+uint32(_consts[32])))
	kK = Fn998(m, ax4)
	a = m.M
	if kK == 0 {
		c = 1
		d = 84
		goto a
	}
	kL = m.Env.PySet_New(m, kK)
	a = m.M
	if kL == 0 {
		rB = 84
		rC = kK
		rD = 0
		goto af
	}
	B4 = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < B4 {
		goto bl
	}
	B5 = B4 + -1
	*(*int32)(unsafe.Add(a, uint32(kK))) = B5
	if B5 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, kK)
	a = m.M
bl:
	v2 = 0
	B6 = m.G1
	ax5 = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[1])))
	ax6 = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[34])))
	ax7 = m.Env.PyDict_SetItem(m, ax5, ax6, kL)
	a = m.M
	if v2 <= ax7 {
		goto oS
	}
	el = 84
	em = v2
	en = kL
u:
	rx = el
	ry = 0
	rz = em
	rA = en
ai:
	nx = rx
	ny = ry
	nz = rz
	nA = rA
	nB = 0
R:
	eY = nx
	eZ = 0
	e0 = ny
	e1 = nz
	e2 = nA
	e3 = nB
z:
	avz = 0
	aT = eY
	aU = eZ
	aV = e0
	aW = e1
	aX = e2
	aY = avz
	aZ = avz
	a0 = e3
	goto k
oS:
	B7 = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < B7 {
		goto bm
	}
	B8 = B7 + -1
	*(*int32)(unsafe.Add(a, uint32(kL))) = B8
	if B8 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, kL)
	a = m.M
bm:
	ax8 = m.G1
	ax9 = *(*int32)(unsafe.Add(a, uint32(ax8)+uint32(_consts[34])))
	gB = Fn998(m, ax9)
	a = m.M
	if gB == 0 {
		c = 1
		d = 85
		goto a
	}
	aya = m.G1
	ayb = *(*int32)(unsafe.Add(a, uint32(aya)+uint32(_consts[35])))
	kM = m.Env.PySet_New(m, ayb)
	a = m.M
	if kM == 0 {
		el = 85
		em = v2
		en = gB
		goto u
	}
	kN = m.Env.PyNumber_Or(m, gB, kM)
	a = m.M
	if kN != 0 {
		goto oT
	}
	nt = 85
	nu = kM
	nv = 0
	nw = gB
S:
	avq = 0
	gi = nt
	gj = nu
	gk = avq
	gl = nv
	gm = nw
	gn = avq
F:
	avr = gi
	avs = gj
	avt = gk
	avu = gl
	avv = gm
	avw = gn
	avx = 0
oU:
	avy = 0
	f = avr
	e = avs
	g = avt
	h = avu
	i = avy
	j = avv
	k = avw
	l = avx
	n = avy
	goto b
oT:
	B9 = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < B9 {
		goto bn
	}
	Ca = B9 + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = Ca
	if Ca != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
bn:
	Cb = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < Cb {
		goto bo
	}
	Cc = Cb + -1
	*(*int32)(unsafe.Add(a, uint32(kM))) = Cc
	if Cc != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, kM)
	a = m.M
bo:
	Cd = 0
	Ce = m.G1
	ayc = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[1])))
	ayd = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[36])))
	aye = m.Env.PyDict_SetItem(m, ayc, ayd, kN)
	a = m.M
	if Cd <= aye {
		goto oV
	}
	cW = 85
	cX = kN
	cY = Cd
n:
	ns = 0
	kk = cW
	kl = ns
	km = ns
	kn = ns
	fj = cX
	ko = ns
	kp = cY
	kq = ns
	kr = ns
	goto M
oV:
	Cf = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < Cf {
		goto bp
	}
	Cg = Cf + -1
	*(*int32)(unsafe.Add(a, uint32(kN))) = Cg
	if Cg != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, kN)
	a = m.M
bp:
	ayf = m.G1
	ayg = *(*int32)(unsafe.Add(a, uint32(ayf)+uint32(_consts[37])))
	kO = m.Env.PySet_New(m, ayg)
	a = m.M
	if kO == 0 {
		c = 1
		d = 86
		goto a
	}
	v3 = 0
	Ch = m.G1
	ayh = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[1])))
	ayi = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[38])))
	ayj = m.Env.PyDict_SetItem(m, ayh, ayi, kO)
	a = m.M
	if !(v3 <= ayj) {
		cW = 86
		cX = kO
		cY = v3
		goto n
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < Ci {
		goto bq
	}
	Cj = Ci + -1
	*(*int32)(unsafe.Add(a, uint32(kO))) = Cj
	if Cj != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, kO)
	a = m.M
bq:
	ayk = m.G1
	ayl = *(*int32)(unsafe.Add(a, uint32(ayk)+uint32(_consts[38])))
	gC = Fn998(m, ayl)
	a = m.M
	if gC == 0 {
		c = 1
		d = 87
		goto a
	}
	aym = m.G1
	ayn = *(*int32)(unsafe.Add(a, uint32(aym)+uint32(_consts[34])))
	kP = Fn998(m, ayn)
	a = m.M
	if kP == 0 {
		cW = 87
		cX = gC
		cY = v3
		goto n
	}
	kQ = Fn999(m, gC, kP)
	a = m.M
	if kQ != 0 {
		goto oW
	}
	rs = 87
	rt = kP
	ru = 0
	rv = gC
aj:
	rw = 0
	f = rs
	e = rt
	g = rw
	h = ru
	i = rv
	j = rw
	k = rw
	l = rw
	n = rw
	goto b
oW:
	Ck = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < Ck {
		goto br
	}
	Cl = Ck + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = Cl
	if Cl != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
br:
	Cm = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < Cm {
		goto bs
	}
	Cn = Cm + -1
	*(*int32)(unsafe.Add(a, uint32(kP))) = Cn
	if Cn != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, kP)
	a = m.M
bs:
	v4 = 0
	Co = m.G1
	ayo = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[1])))
	ayp = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[39])))
	ayq = m.Env.PyDict_SetItem(m, ayo, ayp, kQ)
	a = m.M
	if !(v4 <= ayq) {
		el = 87
		em = v4
		en = kQ
		goto u
	}
	Cp = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < Cp {
		goto bt
	}
	Cq = Cp + -1
	*(*int32)(unsafe.Add(a, uint32(kQ))) = Cq
	if Cq != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, kQ)
	a = m.M
bt:
	ayr = m.G1
	ays = *(*int32)(unsafe.Add(a, uint32(ayr)+uint32(_consts[39])))
	gD = Fn998(m, ays)
	a = m.M
	if gD == 0 {
		c = 1
		d = 88
		goto a
	}
	ayt = m.G1
	ayu = *(*int32)(unsafe.Add(a, uint32(ayt)+uint32(_consts[40])))
	kR = m.Env.PySet_New(m, ayu)
	a = m.M
	if kR == 0 {
		el = 88
		em = v4
		en = gD
		goto u
	}
	kS = m.Env.PyNumber_Subtract(m, gD, kR)
	a = m.M
	if kS == 0 {
		nt = 88
		nu = kR
		nv = 0
		nw = gD
		goto S
	}
	Cr = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < Cr {
		goto bu
	}
	Cs = Cr + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = Cs
	if Cs != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
bu:
	Ct = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < Ct {
		goto bv
	}
	Cu = Ct + -1
	*(*int32)(unsafe.Add(a, uint32(kR))) = Cu
	if Cu != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, kR)
	a = m.M
bv:
	v5 = 0
	Cv = m.G1
	ayv = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[1])))
	ayw = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[41])))
	ayx = m.Env.PyDict_SetItem(m, ayv, ayw, kS)
	a = m.M
	if !(v5 <= ayx) {
		cW = 88
		cX = kS
		cY = v5
		goto n
	}
	Cw = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < Cw {
		goto bw
	}
	Cx = Cw + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = Cx
	if Cx != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, kS)
	a = m.M
bw:
	ayy = m.G1
	ayz = *(*int32)(unsafe.Add(a, uint32(ayy)+uint32(_consts[38])))
	gE = Fn998(m, ayz)
	a = m.M
	if gE == 0 {
		c = 1
		d = 90
		goto a
	}
	ayA = m.G1
	ayB = *(*int32)(unsafe.Add(a, uint32(ayA)+uint32(_consts[42])))
	kT = m.Env.PySet_New(m, ayB)
	a = m.M
	if kT == 0 {
		cW = 90
		cX = gE
		cY = v5
		goto n
	}
	kU = m.Env.PyNumber_Subtract(m, gE, kT)
	a = m.M
	if kU == 0 {
		rs = 90
		rt = kT
		ru = 0
		rv = gE
		goto aj
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < Cy {
		goto bx
	}
	Cz = Cy + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = Cz
	if Cz != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
bx:
	CA = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < CA {
		goto by
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(kT))) = CB
	if CB != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
by:
	v6 = 0
	CC = m.G1
	ayC = *(*int32)(unsafe.Add(a, uint32(CC)+uint32(_consts[1])))
	ayD = *(*int32)(unsafe.Add(a, uint32(CC)+uint32(_consts[43])))
	ayE = m.Env.PyDict_SetItem(m, ayC, ayD, kU)
	a = m.M
	if !(v6 <= ayE) {
		el = 90
		em = v6
		en = kU
		goto u
	}
	CD = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < CD {
		goto bz
	}
	CE = CD + -1
	*(*int32)(unsafe.Add(a, uint32(kU))) = CE
	if CE != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, kU)
	a = m.M
bz:
	ayF = m.G1
	ayG = *(*int32)(unsafe.Add(a, uint32(ayF)+uint32(_consts[38])))
	gF = Fn998(m, ayG)
	a = m.M
	if gF == 0 {
		c = 1
		d = 91
		goto a
	}
	ayH = m.G1
	ayI = *(*int32)(unsafe.Add(a, uint32(ayH)+uint32(_consts[44])))
	kV = m.Env.PySet_New(m, ayI)
	a = m.M
	if kV == 0 {
		avo = v6
		avp = gF
		goto bA
	}
	gG = m.Env.PyNumber_Or(m, gF, kV)
	a = m.M
	if gG != 0 {
		goto oX
	}
	nt = 91
	nu = kV
	nv = 0
	nw = gF
	goto S
bA:
	el = 91
	em = avo
	en = avp
	goto u
oX:
	CF = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < CF {
		goto bB
	}
	CG = CF + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = CG
	if CG != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
bB:
	CH = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < CH {
		goto bC
	}
	CI = CH + -1
	*(*int32)(unsafe.Add(a, uint32(kV))) = CI
	if CI != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, kV)
	a = m.M
bC:
	ayJ = m.G1
	ayK = *(*int32)(unsafe.Add(a, uint32(ayJ)+uint32(_consts[40])))
	kW = m.Env.PySet_New(m, ayK)
	a = m.M
	if kW == 0 {
		cW = 91
		cX = gG
		cY = 0
		goto n
	}
	kX = m.Env.PyNumber_Subtract(m, gG, kW)
	a = m.M
	if kX == 0 {
		rs = 91
		rt = kW
		ru = 0
		rv = gG
		goto aj
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < CJ {
		goto bD
	}
	CK = CJ + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = CK
	if CK != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
bD:
	CL = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < CL {
		goto bE
	}
	CM = CL + -1
	*(*int32)(unsafe.Add(a, uint32(kW))) = CM
	if CM != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, kW)
	a = m.M
bE:
	v7 = 0
	CN = m.G1
	ayL = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[1])))
	ayM = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[45])))
	ayN = m.Env.PyDict_SetItem(m, ayL, ayM, kX)
	a = m.M
	if ayN < v7 {
		avo = v7
		avp = kX
		goto bA
	}
	CO = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < CO {
		goto bF
	}
	CP = CO + -1
	*(*int32)(unsafe.Add(a, uint32(kX))) = CP
	if CP != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, kX)
	a = m.M
bF:
	ayO = m.G1
	ayP = *(*int32)(unsafe.Add(a, uint32(ayO)+uint32(_consts[45])))
	gH = Fn998(m, ayP)
	a = m.M
	if gH == 0 {
		c = 1
		d = 92
		goto a
	}
	ayQ = m.G1
	ayR = *(*int32)(unsafe.Add(a, uint32(ayQ)+uint32(_consts[34])))
	kY = Fn998(m, ayR)
	a = m.M
	if kY == 0 {
		el = 92
		em = v7
		en = gH
		goto u
	}
	kZ = Fn999(m, gH, kY)
	a = m.M
	if kZ == 0 {
		nt = 92
		nu = kY
		nv = 0
		nw = gH
		goto S
	}
	CQ = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < CQ {
		goto bG
	}
	CR = CQ + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = CR
	if CR != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
bG:
	CS = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < CS {
		goto bH
	}
	CT = CS + -1
	*(*int32)(unsafe.Add(a, uint32(kY))) = CT
	if CT != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, kY)
	a = m.M
bH:
	v8 = 0
	CU = m.G1
	ayS = *(*int32)(unsafe.Add(a, uint32(CU)+uint32(_consts[1])))
	ayT = *(*int32)(unsafe.Add(a, uint32(CU)+uint32(_consts[46])))
	ayU = m.Env.PyDict_SetItem(m, ayS, ayT, kZ)
	a = m.M
	if !(v8 <= ayU) {
		cW = 92
		cX = kZ
		cY = v8
		goto n
	}
	CV = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < CV {
		goto bI
	}
	CW = CV + -1
	*(*int32)(unsafe.Add(a, uint32(kZ))) = CW
	if CW != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, kZ)
	a = m.M
bI:
	ayV = m.G1
	ayW = *(*int32)(unsafe.Add(a, uint32(ayV)+uint32(_consts[45])))
	gI = Fn998(m, ayW)
	a = m.M
	if gI == 0 {
		c = 1
		d = 93
		goto a
	}
	ayX = m.G1
	ayY = *(*int32)(unsafe.Add(a, uint32(ayX)+uint32(_consts[47])))
	k0 = m.Env.PySet_New(m, ayY)
	a = m.M
	if k0 == 0 {
		cW = 93
		cX = gI
		cY = v8
		goto n
	}
	k1 = m.Env.PyNumber_Or(m, gI, k0)
	a = m.M
	if k1 == 0 {
		rs = 93
		rt = k0
		ru = 0
		rv = gI
		goto aj
	}
	CX = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < CX {
		goto bJ
	}
	CY = CX + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = CY
	if CY != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
bJ:
	CZ = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < CZ {
		goto bK
	}
	C0 = CZ + -1
	*(*int32)(unsafe.Add(a, uint32(k0))) = C0
	if C0 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, k0)
	a = m.M
bK:
	v9 = 0
	C1 = m.G1
	ayZ = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[1])))
	ay0 = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[48])))
	ay1 = m.Env.PyDict_SetItem(m, ayZ, ay0, k1)
	a = m.M
	if !(v9 <= ay1) {
		el = 93
		em = v9
		en = k1
		goto u
	}
	C2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < C2 {
		goto bL
	}
	C3 = C2 + -1
	*(*int32)(unsafe.Add(a, uint32(k1))) = C3
	if C3 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, k1)
	a = m.M
bL:
	ay2 = m.G1
	ay3 = *(*int32)(unsafe.Add(a, uint32(ay2)+uint32(_consts[48])))
	gJ = Fn998(m, ay3)
	a = m.M
	if gJ == 0 {
		c = 1
		d = 94
		goto a
	}
	ay4 = m.G1
	ay5 = *(*int32)(unsafe.Add(a, uint32(ay4)+uint32(_consts[34])))
	k2 = Fn998(m, ay5)
	a = m.M
	if k2 == 0 {
		el = 94
		em = v9
		en = gJ
		goto u
	}
	k3 = Fn999(m, gJ, k2)
	a = m.M
	if k3 == 0 {
		nt = 94
		nu = k2
		nv = 0
		nw = gJ
		goto S
	}
	C4 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < C4 {
		goto bM
	}
	C5 = C4 + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = C5
	if C5 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
bM:
	C6 = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < C6 {
		goto bN
	}
	C7 = C6 + -1
	*(*int32)(unsafe.Add(a, uint32(k2))) = C7
	if C7 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, k2)
	a = m.M
bN:
	wa = 0
	C8 = m.G1
	ay6 = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[1])))
	ay7 = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[49])))
	ay8 = m.Env.PyDict_SetItem(m, ay6, ay7, k3)
	a = m.M
	if !(wa <= ay8) {
		cW = 94
		cX = k3
		cY = wa
		goto n
	}
	C9 = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < C9 {
		goto bO
	}
	Da = C9 + -1
	*(*int32)(unsafe.Add(a, uint32(k3))) = Da
	if Da != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
bO:
	ay9 = m.G1
	aza = *(*int32)(unsafe.Add(a, uint32(ay9)+uint32(_consts[49])))
	gK = Fn998(m, aza)
	a = m.M
	if gK == 0 {
		c = 1
		d = 95
		goto a
	}
	azb = m.G1
	azc = *(*int32)(unsafe.Add(a, uint32(azb)+uint32(_consts[50])))
	k4 = m.Env.PySet_New(m, azc)
	a = m.M
	if k4 == 0 {
		cW = 95
		cX = gK
		cY = wa
		goto n
	}
	k5 = m.Env.PyNumber_Subtract(m, gK, k4)
	a = m.M
	if k5 == 0 {
		rs = 95
		rt = k4
		ru = 0
		rv = gK
		goto aj
	}
	Db = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < Db {
		goto bP
	}
	Dc = Db + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = Dc
	if Dc != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
bP:
	Dd = *(*int32)(unsafe.Add(a, uint32(k4)))
	if 1073741823 < Dd {
		goto bQ
	}
	De = Dd + -1
	*(*int32)(unsafe.Add(a, uint32(k4))) = De
	if De != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, k4)
	a = m.M
bQ:
	Df = 0
	Dg = m.G1
	azd = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[1])))
	aze = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[51])))
	azf = m.Env.PyDict_SetItem(m, azd, aze, k5)
	a = m.M
	if !(Df <= azf) {
		el = 95
		em = Df
		en = k5
		goto u
	}
	Dh = *(*int32)(unsafe.Add(a, uint32(k5)))
	if 1073741823 < Dh {
		goto bR
	}
	Di = Dh + -1
	*(*int32)(unsafe.Add(a, uint32(k5))) = Di
	if Di != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, k5)
	a = m.M
bR:
	Dj = 0
	fm = m.Env.PySet_New(m, Dj)
	a = m.M
	if fm == 0 {
		c = 1
		d = 96
		goto a
	}
	azg = m.G1
	azh = *(*int32)(unsafe.Add(a, uint32(azg)+uint32(_consts[52])))
	azi = m.Env.PySet_Add(m, fm, azh)
	a = m.M
	if azi < 0 {
		avl = Dj
		goto bS
	}
	Dk = 0
	azj = m.G1
	azk = *(*int32)(unsafe.Add(a, uint32(azj)+uint32(_consts[53])))
	azl = m.Env.PySet_Add(m, fm, azk)
	a = m.M
	if azl < Dk {
		avl = Dk
		goto bS
	}
	wb = 0
	Dl = m.G1
	azm = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[1])))
	azn = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[54])))
	azo = m.Env.PyDict_SetItem(m, azm, azn, fm)
	a = m.M
	if wb <= azo {
		goto oY
	}
	avm = 0
	avn = wb
oZ:
	vt = 0
	aT = 96
	aU = vt
	aV = avm
	aW = avn
	aX = fm
	aY = vt
	aZ = vt
	a0 = vt
	goto k
bS:
	avm = avl
	avn = 0
	goto oZ
oY:
	Dm = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < Dm {
		goto bT
	}
	Dn = Dm + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = Dn
	if Dn != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
bT:
	azp = m.G1
	azq = *(*int32)(unsafe.Add(a, uint32(azp)+uint32(_consts[38])))
	gL = Fn998(m, azq)
	a = m.M
	if gL == 0 {
		c = 1
		d = 97
		goto a
	}
	azr = m.G1
	azs = *(*int32)(unsafe.Add(a, uint32(azr)+uint32(_consts[54])))
	k6 = Fn998(m, azs)
	a = m.M
	if k6 == 0 {
		el = 97
		em = wb
		en = gL
		goto u
	}
	k7 = Fn999(m, gL, k6)
	a = m.M
	if k7 == 0 {
		nt = 97
		nu = k6
		nv = 0
		nw = gL
		goto S
	}
	Do = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < Do {
		goto bU
	}
	Dp = Do + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = Dp
	if Dp != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
bU:
	Dq = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < Dq {
		goto bV
	}
	Dr = Dq + -1
	*(*int32)(unsafe.Add(a, uint32(k6))) = Dr
	if Dr != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, k6)
	a = m.M
bV:
	Ds = 0
	Dt = m.G1
	azt = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[1])))
	azu = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[55])))
	azv = m.Env.PyDict_SetItem(m, azt, azu, k7)
	a = m.M
	if !(Ds <= azv) {
		cW = 97
		cX = k7
		cY = Ds
		goto n
	}
	Du = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < Du {
		goto bW
	}
	Dv = Du + -1
	*(*int32)(unsafe.Add(a, uint32(k7))) = Dv
	if Dv != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, k7)
	a = m.M
bW:
	Dw = 0
	nI = m.G1
	azw = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[56])))
	azx = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[57])))
	azy = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[1])))
	azz = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[58])))
	gM = Fn1000(m, nI+702016, Dw, azw, azx, azy, azz)
	a = m.M
	if gM == 0 {
		c = 1
		d = 100
		goto a
	}
	azA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gM)
	a = m.M
	Dx = m.G1
	azB = *(*int32)(unsafe.Add(a, uint32(Dx)+uint32(_consts[1])))
	azC = *(*int32)(unsafe.Add(a, uint32(Dx)+uint32(_consts[56])))
	azD = m.Env.PyDict_SetItem(m, azB, azC, gM)
	a = m.M
	if !(0 <= azD) {
		cW = 100
		cX = gM
		cY = Dw
		goto n
	}
	Dy = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < Dy {
		goto bX
	}
	Dz = Dy + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = Dz
	if Dz != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
bX:
	DA = 0
	nJ = m.G1
	azE = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[59])))
	azF = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[57])))
	azG = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[1])))
	azH = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[60])))
	gN = Fn1000(m, nJ+702032, DA, azE, azF, azG, azH)
	a = m.M
	if gN == 0 {
		c = 1
		d = 105
		goto a
	}
	azI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gN)
	a = m.M
	DB = m.G1
	azJ = *(*int32)(unsafe.Add(a, uint32(DB)+uint32(_consts[1])))
	azK = *(*int32)(unsafe.Add(a, uint32(DB)+uint32(_consts[59])))
	azL = m.Env.PyDict_SetItem(m, azJ, azK, gN)
	a = m.M
	if !(0 <= azL) {
		cW = 105
		cX = gN
		cY = DA
		goto n
	}
	DC = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < DC {
		goto bY
	}
	DD = DC + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = DD
	if DD != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
bY:
	DE = 0
	nK = m.G1
	azM = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[61])))
	azN = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[57])))
	azO = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[1])))
	azP = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[62])))
	gO = Fn1000(m, nK+702048, DE, azM, azN, azO, azP)
	a = m.M
	if gO == 0 {
		c = 1
		d = 111
		goto a
	}
	azQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gO)
	a = m.M
	DF = m.G1
	azR = *(*int32)(unsafe.Add(a, uint32(DF)+uint32(_consts[1])))
	azS = *(*int32)(unsafe.Add(a, uint32(DF)+uint32(_consts[61])))
	azT = m.Env.PyDict_SetItem(m, azR, azS, gO)
	a = m.M
	if !(0 <= azT) {
		cW = 111
		cX = gO
		cY = DE
		goto n
	}
	DG = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < DG {
		goto bZ
	}
	DH = DG + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = DH
	if DH != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
bZ:
	azU = m.G1
	azV = *(*int32)(unsafe.Add(a, uint32(azU)+uint32(_consts[20])))
	fn = Fn998(m, azV)
	a = m.M
	if fn == 0 {
		goto b0
	}
	azW = m.G1
	DI = *(*int32)(unsafe.Add(a, uint32(azW)+uint32(_consts[63])))
	azX = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	DJ = *(*int32)(unsafe.Add(a, uint32(azX)+72))
	if DJ == 0 {
		goto o0
	}
	azY = m.T0[DJ].(func(*base.Module, int32, int32) int32)(m, fn, DI)
	a = m.M
	eo = azY
o1:
	if eo != 0 {
		goto o2
	}
	el = 117
	em = 0
	en = fn
	goto u
b0:
	c = 1
	d = 117
	goto a
o0:
	azZ = m.Env.PyObject_GetAttr(m, fn, DI)
	a = m.M
	eo = azZ
	goto o1
o2:
	DK = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < DK {
		goto b1
	}
	DL = DK + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = DL
	if DL != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
b1:
	az0 = m.G1
	az1 = *(*int32)(unsafe.Add(a, uint32(az0)+uint32(_consts[20])))
	fo = Fn998(m, az1)
	a = m.M
	if fo != 0 {
		goto o3
	}
	rq = 125
	rr = eo
ak:
	avi = rq
	avj = rr
	avk = 0
o4:
	vp = avi
	vq = 0
	vr = avj
	vs = avk
aC:
	kf = vp
	kg = vq
	kh = vr
	ki = 0
	kj = vs
N:
	z0 = 0
	dV = kf
	dW = z0
	dX = kg
	dY = z0
	dZ = kh
	d0 = z0
	d1 = ki
	d2 = kj
	goto x
o3:
	az2 = m.G1
	DM = *(*int32)(unsafe.Add(a, uint32(az2)+uint32(_consts[64])))
	az3 = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	DN = *(*int32)(unsafe.Add(a, uint32(az3)+72))
	if DN == 0 {
		goto o5
	}
	az4 = m.T0[DN].(func(*base.Module, int32, int32) int32)(m, fo, DM)
	a = m.M
	e4 = az4
o6:
	if e4 != 0 {
		goto o7
	}
	rx = 125
	ry = eo
	rz = 0
	rA = fo
	goto ai
o5:
	az5 = m.Env.PyObject_GetAttr(m, fo, DM)
	a = m.M
	e4 = az5
	goto o6
o7:
	DO = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < DO {
		goto b2
	}
	DP = DO + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = DP
	if DP != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
b2:
	az6 = m.G1
	az7 = *(*int32)(unsafe.Add(a, uint32(az6)+uint32(_consts[20])))
	fp = Fn998(m, az7)
	a = m.M
	if fp == 0 {
		avi = 125
		avj = eo
		avk = e4
		goto o4
	}
	az8 = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(az8)+uint32(_consts[65])))
	az9 = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	DR = *(*int32)(unsafe.Add(a, uint32(az9)+72))
	if DR == 0 {
		goto o8
	}
	aAa = m.T0[DR].(func(*base.Module, int32, int32) int32)(m, fp, DQ)
	a = m.M
	gP = aAa
o9:
	if gP != 0 {
		goto pa
	}
	nx = 125
	ny = eo
	nz = 0
	nA = fp
	nB = e4
	goto R
o8:
	aAb = m.Env.PyObject_GetAttr(m, fp, DQ)
	a = m.M
	gP = aAb
	goto o9
pa:
	DS = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < DS {
		goto b3
	}
	DT = DS + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = DT
	if DT != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
b3:
	nL = Fn999(m, e4, gP)
	a = m.M
	if nL == 0 {
		vp = 125
		vq = gP
		vr = eo
		vs = e4
		goto aC
	}
	DU = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < DU {
		goto b4
	}
	DV = DU + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = DV
	if DV != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
b4:
	DW = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < DW {
		goto b5
	}
	DX = DW + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = DX
	if DX != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aAc = m.G1
	aAd = *(*int32)(unsafe.Add(a, uint32(aAc)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aAd
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nL
	k8 = Fn1001(m, eo, b+100, -2147483646)
	a = m.M
	DY = *(*int32)(unsafe.Add(a, uint32(nL)))
	if 1073741823 < DY {
		goto b6
	}
	DZ = DY + -1
	*(*int32)(unsafe.Add(a, uint32(nL))) = DZ
	if DZ != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, nL)
	a = m.M
b6:
	D0 = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < D0 {
		goto b7
	}
	D1 = D0 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = D1
	if D1 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
b7:
	if k8 == 0 {
		goto b0
	}
	wc = 0
	D2 = m.G1
	aAe = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[1])))
	aAf = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[67])))
	aAg = m.Env.PyDict_SetItem(m, aAe, aAf, k8)
	a = m.M
	if !(wc <= aAg) {
		cW = 117
		cX = k8
		cY = wc
		goto n
	}
	D3 = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < D3 {
		goto b8
	}
	D4 = D3 + -1
	*(*int32)(unsafe.Add(a, uint32(k8))) = D4
	if D4 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, k8)
	a = m.M
b8:
	aAh = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aAh
	bi = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if bi == 0 {
		c = 1
		d = 132
		goto a
	}
	D5 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < D5 {
		goto pb
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = D5 + 1
pb:
	af = Fn1002(m, bi)
	a = m.M
	if af == 0 {
		nM = 0
		kk = 132
		kl = nM
		km = nM
		kn = bi
		fj = bi
		ko = nM
		kp = wc
		kq = nM
		kr = nM
		goto M
	}
	D6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < D6 {
		goto b9
	}
	D7 = D6 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = D7
	if D7 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
b9:
	D8 = 132
	aq = Fn1003(m, af)
	a = m.M
	if aq == 0 {
		D9 = 0
		nx = D8
		ny = D9
		nz = bi
		nA = af
		nB = D9
		goto R
	}
	Ea = m.G1
	Eb = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[68])))
	aAi = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[57])))
	o = Fn1004(m, aq, af, Eb, Eb, aAi, 0)
	a = m.M
	if o == 0 {
		rx = D8
		ry = aq
		rz = bi
		rA = af
		goto ai
	}
	if af == bi {
		goto pc
	}
	Ec = 0
	aAj = m.G1
	aAk = m.Env.PyDict_SetItemString(m, o, aAj+79663, bi)
	a = m.M
	if !(Ec <= aAk) {
		wd = 0
		f = 132
		e = o
		g = wd
		h = Ec
		i = bi
		j = af
		k = wd
		l = wd
		n = aq
		goto b
	}
pc:
	Ed = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < Ed {
		goto ca
	}
	Ee = Ed + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = Ee
	if Ee != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ca:
	we = 132
	Ef = 0
	aF = m.Env.PyList_New(m, Ef)
	a = m.M
	if aF == Ef {
		am = we
		an = o
		ao = af
		ap = aq
		goto g
	}
	aAl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aAm = m.G23
	aAn = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(aAn)+uint32(_consts[69])))
	if aAl != aAm {
		goto pd
	}
	aAo = m.G5
	aAp = m.Env.PyDict_SetItem(m, o, Eg, aAo)
	a = m.M
	Eh = aAp
pe:
	Ei = 0
	if Ei <= Eh {
		goto pf
	}
	bW = 134
	bX = Ei
l:
	zU = 0
	f = bW
	e = o
	g = zU
	h = bX
	i = aF
	j = af
	k = zU
	l = zU
	n = aq
	goto b
d:
	avh = 0
	f = y
	e = z
	g = A
	h = B
	i = avh
	j = C
	k = D
	l = avh
	n = E
	goto b
aD:
	avg = 0
	y = zV
	z = zW
	A = avg
	B = zX
	C = zY
	D = avg
	E = zZ
	goto d
g:
	zV = am
	zW = an
	zX = 0
	zY = ao
	zZ = ap
	goto aD
pd:
	aAq = m.G5
	aAr = m.Env.PyObject_SetItem(m, o, Eg, aAq)
	a = m.M
	Eh = aAr
	goto pe
pf:
	aAs = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aAt = m.G23
	aAu = m.G1
	Ej = *(*int32)(unsafe.Add(a, uint32(aAu)+uint32(_consts[70])))
	if aAs != aAt {
		goto pg
	}
	aAv = m.G33
	aAw = m.Env.PyDict_SetItem(m, o, Ej, aAv)
	a = m.M
	Ek = aAw
ph:
	El = 0
	if El <= Ek {
		goto pi
	}
	bW = 135
	bX = El
	goto l
pg:
	aAx = m.G33
	aAy = m.Env.PyObject_SetItem(m, o, Ej, aAx)
	a = m.M
	Ek = aAy
	goto ph
pi:
	aAz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aAA = m.G23
	aAB = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(aAB)+uint32(_consts[71])))
	if aAz != aAA {
		goto pj
	}
	aAC = m.G33
	aAD = m.Env.PyDict_SetItem(m, o, Em, aAC)
	a = m.M
	En = aAD
pk:
	Eo = 0
	if Eo <= En {
		goto pl
	}
	bW = 136
	bX = Eo
	goto l
pj:
	aAE = m.G33
	aAF = m.Env.PyObject_SetItem(m, o, Em, aAE)
	a = m.M
	En = aAF
	goto pk
pl:
	nN = m.G1
	aAG = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[72])))
	aAH = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[57])))
	aAI = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[1])))
	aAJ = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[73])))
	e5 = Fn1000(m, nN+702064, 0, aAG, aAH, aAI, aAJ)
	a = m.M
	if e5 == 0 {
		bW = 138
		bX = 0
		goto l
	}
	aAK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e5)
	a = m.M
	aAL = m.Env.PyList_Append(m, aF, e5)
	a = m.M
	aAM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aAN = m.G23
	aAO = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(aAO)+uint32(_consts[74])))
	if aAM != aAN {
		goto pm
	}
	aAP = m.Env.PyDict_SetItem(m, o, Ep, e5)
	a = m.M
	Eq = aAP
pn:
	if 0 <= Eq {
		goto po
	}
	wf = 0
	f = 138
	e = o
	g = e5
	h = wf
	i = aF
	j = af
	k = wf
	l = wf
	n = aq
	goto b
pm:
	aAQ = m.Env.PyObject_SetItem(m, o, Ep, e5)
	a = m.M
	Eq = aAQ
	goto pn
po:
	Er = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < Er {
		goto cb
	}
	Es = Er + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = Es
	if Es != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
cb:
	nO = m.G1
	aAR = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[75])))
	aAS = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[57])))
	aAT = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[1])))
	aAU = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[76])))
	fq = Fn1000(m, nO+702080, 0, aAR, aAS, aAT, aAU)
	a = m.M
	if fq == 0 {
		bW = 142
		bX = 0
		goto l
	}
	aAV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fq)
	a = m.M
	aAW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aAX = m.G23
	aAY = m.G1
	Et = *(*int32)(unsafe.Add(a, uint32(aAY)+uint32(_consts[77])))
	if aAW != aAX {
		goto pp
	}
	aAZ = m.Env.PyDict_SetItem(m, o, Et, fq)
	a = m.M
	Eu = aAZ
pq:
	if 0 <= Eu {
		goto pr
	}
	wg = 0
	f = 142
	e = o
	g = fq
	h = wg
	i = aF
	j = af
	k = wg
	l = wg
	n = aq
	goto b
pp:
	aA0 = m.Env.PyObject_SetItem(m, o, Et, fq)
	a = m.M
	Eu = aA0
	goto pq
pr:
	Ev = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < Ev {
		goto cc
	}
	Ew = Ev + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = Ew
	if Ew != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
cc:
	nP = m.G1
	aA1 = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[78])))
	aA2 = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[57])))
	aA3 = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[1])))
	aA4 = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[79])))
	e6 = Fn1000(m, nP+702096, 0, aA1, aA2, aA3, aA4)
	a = m.M
	if e6 == 0 {
		bW = 145
		bX = 0
		goto l
	}
	aA5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e6)
	a = m.M
	aA6 = m.Env.PyList_Append(m, aF, e6)
	a = m.M
	aA7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aA8 = m.G23
	aA9 = m.G1
	Ex = *(*int32)(unsafe.Add(a, uint32(aA9)+uint32(_consts[80])))
	if aA7 != aA8 {
		goto ps
	}
	aBa = m.Env.PyDict_SetItem(m, o, Ex, e6)
	a = m.M
	Ey = aBa
pt:
	if 0 <= Ey {
		goto pu
	}
	wh = 0
	f = 145
	e = o
	g = e6
	h = wh
	i = aF
	j = af
	k = wh
	l = wh
	n = aq
	goto b
ps:
	aBb = m.Env.PyObject_SetItem(m, o, Ex, e6)
	a = m.M
	Ey = aBb
	goto pt
pu:
	Ez = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < Ez {
		goto cd
	}
	EA = Ez + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = EA
	if EA != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
cd:
	nQ = m.G1
	EB = 0
	aBc = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[81])))
	aBd = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[57])))
	aBe = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[1])))
	aBf = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[82])))
	k9 = Fn1000(m, nQ+702112, EB, aBc, aBd, aBe, aBf)
	a = m.M
	if k9 == EB {
		goto ce
	}
	aBg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k9
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aBh = m.G1
	aBi = *(*int32)(unsafe.Add(a, uint32(aBh)+uint32(_consts[83])))
	gQ = Fn1001(m, aBi, b+100, -2147483647)
	a = m.M
	EC = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < EC {
		goto cf
	}
	ED = EC + -1
	*(*int32)(unsafe.Add(a, uint32(k9))) = ED
	if ED != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, k9)
	a = m.M
cf:
	if gQ == 0 {
		goto ce
	}
	aBj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aBk = m.G23
	aBl = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(aBl)+uint32(_consts[84])))
	if aBj != aBk {
		goto pv
	}
	aBm = m.Env.PyDict_SetItem(m, o, EE, gQ)
	a = m.M
	EF = aBm
pw:
	if 0 <= EF {
		goto px
	}
	wi = 0
	f = 149
	e = o
	g = gQ
	h = wi
	i = aF
	j = af
	k = wi
	l = wi
	n = aq
	goto b
ce:
	bW = 149
	bX = 0
	goto l
pv:
	aBn = m.Env.PyObject_SetItem(m, o, EE, gQ)
	a = m.M
	EF = aBn
	goto pw
px:
	EG = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < EG {
		goto cg
	}
	EH = EG + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = EH
	if EH != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
cg:
	nR = m.G1
	EI = 0
	aBo = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[85])))
	aBp = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[57])))
	aBq = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[1])))
	aBr = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[86])))
	la = Fn1000(m, nR+702128, EI, aBo, aBp, aBq, aBr)
	a = m.M
	if la == EI {
		goto ch
	}
	aBs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, la)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = la
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aBt = m.G1
	aBu = *(*int32)(unsafe.Add(a, uint32(aBt)+uint32(_consts[83])))
	gR = Fn1001(m, aBu, b+100, -2147483647)
	a = m.M
	EJ = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < EJ {
		goto ci
	}
	EK = EJ + -1
	*(*int32)(unsafe.Add(a, uint32(la))) = EK
	if EK != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, la)
	a = m.M
ci:
	if gR == 0 {
		goto ch
	}
	aBv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aBw = m.G23
	aBx = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(aBx)+uint32(_consts[87])))
	if aBv != aBw {
		goto py
	}
	aBy = m.Env.PyDict_SetItem(m, o, EL, gR)
	a = m.M
	EM = aBy
pz:
	if 0 <= EM {
		goto pA
	}
	wj = 0
	f = 153
	e = o
	g = gR
	h = wj
	i = aF
	j = af
	k = wj
	l = wj
	n = aq
	goto b
ch:
	bW = 153
	bX = 0
	goto l
py:
	aBz = m.Env.PyObject_SetItem(m, o, EL, gR)
	a = m.M
	EM = aBz
	goto pz
pA:
	EN = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < EN {
		goto cj
	}
	EO = EN + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = EO
	if EO != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
cj:
	nS = m.G1
	aBA = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[88])))
	aBB = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[57])))
	aBC = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[1])))
	aBD = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[89])))
	fr = Fn1000(m, nS+702144, 0, aBA, aBB, aBC, aBD)
	a = m.M
	if fr == 0 {
		bW = 157
		bX = 0
		goto l
	}
	aBE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fr)
	a = m.M
	aBF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aBG = m.G23
	aBH = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(aBH)+uint32(_consts[90])))
	if aBF != aBG {
		goto pB
	}
	aBI = m.Env.PyDict_SetItem(m, o, EP, fr)
	a = m.M
	EQ = aBI
pC:
	if 0 <= EQ {
		goto pD
	}
	wk = 0
	f = 157
	e = o
	g = fr
	h = wk
	i = aF
	j = af
	k = wk
	l = wk
	n = aq
	goto b
pB:
	aBJ = m.Env.PyObject_SetItem(m, o, EP, fr)
	a = m.M
	EQ = aBJ
	goto pC
pD:
	ER = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < ER {
		goto ck
	}
	ES = ER + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = ES
	if ES != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
ck:
	aBK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aBL = m.G23
	aBM = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(aBM)+uint32(_consts[91])))
	if aBK != aBL {
		goto pE
	}
	aBN = m.G33
	aBO = m.Env.PyDict_SetItem(m, o, ET, aBN)
	a = m.M
	EU = aBO
pF:
	EV = 0
	if EV <= EU {
		goto pG
	}
	bW = 160
	bX = EV
	goto l
pE:
	aBP = m.G33
	aBQ = m.Env.PyObject_SetItem(m, o, ET, aBP)
	a = m.M
	EU = aBQ
	goto pF
pG:
	nT = m.G1
	EW = 0
	aBR = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[92])))
	aBS = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[57])))
	aBT = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[1])))
	aBU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[93])))
	lb = Fn1000(m, nT+702160, EW, aBR, aBS, aBT, aBU)
	a = m.M
	if lb == EW {
		goto cl
	}
	aBV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lb
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aBW = m.G1
	aBX = *(*int32)(unsafe.Add(a, uint32(aBW)+uint32(_consts[83])))
	gS = Fn1001(m, aBX, b+100, -2147483647)
	a = m.M
	EX = *(*int32)(unsafe.Add(a, uint32(lb)))
	if 1073741823 < EX {
		goto cm
	}
	EY = EX + -1
	*(*int32)(unsafe.Add(a, uint32(lb))) = EY
	if EY != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, lb)
	a = m.M
cm:
	if gS == 0 {
		goto cl
	}
	aBY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aBZ = m.G23
	aB0 = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(aB0)+uint32(_consts[94])))
	if aBY != aBZ {
		goto pH
	}
	aB1 = m.Env.PyDict_SetItem(m, o, EZ, gS)
	a = m.M
	E0 = aB1
pI:
	if 0 <= E0 {
		goto pJ
	}
	wl = 0
	f = 162
	e = o
	g = gS
	h = wl
	i = aF
	j = af
	k = wl
	l = wl
	n = aq
	goto b
cl:
	bW = 162
	bX = 0
	goto l
pH:
	aB2 = m.Env.PyObject_SetItem(m, o, EZ, gS)
	a = m.M
	E0 = aB2
	goto pI
pJ:
	E1 = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < E1 {
		goto cn
	}
	E2 = E1 + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = E2
	if E2 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
cn:
	nU = m.G1
	aB3 = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[95])))
	aB4 = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[57])))
	aB5 = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[1])))
	aB6 = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[96])))
	fs = Fn1000(m, nU+702176, 0, aB3, aB4, aB5, aB6)
	a = m.M
	if fs == 0 {
		bW = 169
		bX = 0
		goto l
	}
	aB7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fs)
	a = m.M
	aB8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aB9 = m.G23
	aCa = m.G1
	E3 = *(*int32)(unsafe.Add(a, uint32(aCa)+uint32(_consts[97])))
	if aB8 != aB9 {
		goto pK
	}
	aCb = m.Env.PyDict_SetItem(m, o, E3, fs)
	a = m.M
	E4 = aCb
pL:
	if 0 <= E4 {
		goto pM
	}
	wm = 0
	f = 169
	e = o
	g = fs
	h = wm
	i = aF
	j = af
	k = wm
	l = wm
	n = aq
	goto b
pK:
	aCc = m.Env.PyObject_SetItem(m, o, E3, fs)
	a = m.M
	E4 = aCc
	goto pL
pM:
	E5 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < E5 {
		goto co
	}
	E6 = E5 + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = E6
	if E6 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
co:
	nV = m.G1
	aCd = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[98])))
	aCe = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[57])))
	aCf = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[1])))
	aCg = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[99])))
	ft = Fn1000(m, nV+702192, 0, aCd, aCe, aCf, aCg)
	a = m.M
	if ft == 0 {
		bW = 177
		bX = 0
		goto l
	}
	aCh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ft)
	a = m.M
	aCi = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aCj = m.G23
	aCk = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(aCk)+uint32(_consts[100])))
	if aCi != aCj {
		goto pN
	}
	aCl = m.Env.PyDict_SetItem(m, o, E7, ft)
	a = m.M
	E8 = aCl
pO:
	if 0 <= E8 {
		goto pP
	}
	wn = 0
	f = 177
	e = o
	g = ft
	h = wn
	i = aF
	j = af
	k = wn
	l = wn
	n = aq
	goto b
pN:
	aCm = m.Env.PyObject_SetItem(m, o, E7, ft)
	a = m.M
	E8 = aCm
	goto pO
pP:
	E9 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < E9 {
		goto cp
	}
	Fa = E9 + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = Fa
	if Fa != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
cp:
	nW = m.G1
	aCn = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[101])))
	aCo = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[57])))
	aCp = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[1])))
	aCq = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[102])))
	e7 = Fn1000(m, nW+702208, 0, aCn, aCo, aCp, aCq)
	a = m.M
	if e7 == 0 {
		bW = 180
		bX = 0
		goto l
	}
	aCr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e7)
	a = m.M
	aCs = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(aCs)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(e7)+64)) = wo
	Fb = *(*int32)(unsafe.Add(a, uint32(wo)))
	if 1073741823 < Fb {
		goto pQ
	}
	*(*int32)(unsafe.Add(a, uint32(wo))) = Fb + 1
pQ:
	aCt = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aCu = m.G23
	aCv = m.G1
	Fc = *(*int32)(unsafe.Add(a, uint32(aCv)+uint32(_consts[104])))
	if aCt != aCu {
		goto pR
	}
	aCw = m.Env.PyDict_SetItem(m, o, Fc, e7)
	a = m.M
	Fd = aCw
pS:
	if 0 <= Fd {
		goto pT
	}
	wp = 0
	f = 180
	e = o
	g = e7
	h = wp
	i = aF
	j = af
	k = wp
	l = wp
	n = aq
	goto b
pR:
	aCx = m.Env.PyObject_SetItem(m, o, Fc, e7)
	a = m.M
	Fd = aCx
	goto pS
pT:
	Fe = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < Fe {
		goto cq
	}
	Ff = Fe + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = Ff
	if Ff != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
cq:
	nX = m.G1
	aCy = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[105])))
	aCz = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[57])))
	aCA = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[1])))
	aCB = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[106])))
	e8 = Fn1000(m, nX+702224, 0, aCy, aCz, aCA, aCB)
	a = m.M
	if e8 == 0 {
		bW = 183
		bX = 0
		goto l
	}
	aCC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e8)
	a = m.M
	aCD = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(aCD)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(e8)+64)) = wq
	Fg = *(*int32)(unsafe.Add(a, uint32(wq)))
	if 1073741823 < Fg {
		goto pU
	}
	*(*int32)(unsafe.Add(a, uint32(wq))) = Fg + 1
pU:
	aCE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aCF = m.G23
	aCG = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(aCG)+uint32(_consts[107])))
	if aCE != aCF {
		goto pV
	}
	aCH = m.Env.PyDict_SetItem(m, o, Fh, e8)
	a = m.M
	Fi = aCH
pW:
	if 0 <= Fi {
		goto pX
	}
	wr = 0
	f = 183
	e = o
	g = e8
	h = wr
	i = aF
	j = af
	k = wr
	l = wr
	n = aq
	goto b
pV:
	aCI = m.Env.PyObject_SetItem(m, o, Fh, e8)
	a = m.M
	Fi = aCI
	goto pW
pX:
	Fj = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < Fj {
		goto cr
	}
	Fk = Fj + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = Fk
	if Fk != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
cr:
	nY = m.G1
	aCJ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[108])))
	aCK = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[57])))
	aCL = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[1])))
	aCM = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[109])))
	e9 = Fn1000(m, nY+702240, 0, aCJ, aCK, aCL, aCM)
	a = m.M
	if e9 == 0 {
		bW = 186
		bX = 0
		goto l
	}
	aCN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e9)
	a = m.M
	aCO = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(aCO)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(e9)+64)) = ws
	Fl = *(*int32)(unsafe.Add(a, uint32(ws)))
	if 1073741823 < Fl {
		goto pY
	}
	*(*int32)(unsafe.Add(a, uint32(ws))) = Fl + 1
pY:
	aCP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aCQ = m.G23
	aCR = m.G1
	Fm = *(*int32)(unsafe.Add(a, uint32(aCR)+uint32(_consts[110])))
	if aCP != aCQ {
		goto pZ
	}
	aCS = m.Env.PyDict_SetItem(m, o, Fm, e9)
	a = m.M
	Fn = aCS
p0:
	if 0 <= Fn {
		goto p1
	}
	wt = 0
	f = 186
	e = o
	g = e9
	h = wt
	i = aF
	j = af
	k = wt
	l = wt
	n = aq
	goto b
pZ:
	aCT = m.Env.PyObject_SetItem(m, o, Fm, e9)
	a = m.M
	Fn = aCT
	goto p0
p1:
	Fo = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < Fo {
		goto cs
	}
	Fp = Fo + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = Fp
	if Fp != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
cs:
	aCU = m.G1
	aCV = *(*int32)(unsafe.Add(a, uint32(aCU)+uint32(_consts[68])))
	fu = Fn1005(m, aq, aCV, af, o)
	a = m.M
	if fu == 0 {
		bW = we
		bX = 0
		goto l
	}
	aCW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fu)
	a = m.M
	Fn1006(m, aF, fu)
	a = m.M
	Fq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < Fq {
		goto ct
	}
	Fr = Fq + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = Fr
	if Fr != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ct:
	Fs = m.G1
	aCX = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[1])))
	aCY = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[68])))
	aCZ = m.Env.PyDict_SetItem(m, aCX, aCY, fu)
	a = m.M
	if !(0 <= aCZ) {
		Ft = 0
		y = we
		z = o
		A = fu
		B = Ft
		C = af
		D = Ft
		E = aq
		goto d
	}
	Fu = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < Fu {
		goto cu
	}
	Fv = Fu + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = Fv
	if Fv != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
cu:
	Fw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Fw {
		goto cv
	}
	Fx = Fw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Fx
	if Fx != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
cv:
	Fy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < Fy {
		goto cw
	}
	Fz = Fy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = Fz
	if Fz != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cw:
	FA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < FA {
		goto cx
	}
	FB = FA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = FB
	if FB != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cx:
	aC0 = m.G1
	aC1 = *(*int32)(unsafe.Add(a, uint32(aC0)+uint32(_consts[68])))
	lc = Fn998(m, aC1)
	a = m.M
	if lc == 0 {
		c = 1
		d = 204
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lc
	bj = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if bj != 0 {
		goto p2
	}
	FC = 0
	avd = FC
	ave = FC
	avf = lc
p3:
	vo = 0
	aT = 204
	aU = vo
	aV = avd
	aW = ave
	aX = avf
	aY = vo
	aZ = vo
	a0 = vo
	goto k
p2:
	FD = *(*int32)(unsafe.Add(a, uint32(lc)))
	if 1073741823 < FD {
		goto cy
	}
	FE = FD + -1
	*(*int32)(unsafe.Add(a, uint32(lc))) = FE
	if FE != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, lc)
	a = m.M
cy:
	FF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < FF {
		goto p4
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = FF + 1
p4:
	bk = Fn1002(m, bj)
	a = m.M
	if bk == 0 {
		avd = bj
		ave = 0
		avf = bj
		goto p3
	}
	FG = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < FG {
		goto cz
	}
	FH = FG + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = FH
	if FH != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cz:
	nZ = 204
	c0 = Fn1003(m, bk)
	a = m.M
	if c0 == 0 {
		rn = nZ
		ro = bk
		rp = bj
		goto T
	}
	FI = m.G1
	FJ = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[111])))
	aC2 = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[57])))
	FK = 0
	aM = Fn1004(m, c0, bk, FJ, FJ, aC2, FK)
	a = m.M
	if aM == FK {
		am = nZ
		an = bk
		ao = c0
		ap = bj
		goto g
	}
	if bk == bj {
		goto p5
	}
	aC3 = m.G1
	aC4 = m.Env.PyDict_SetItemString(m, aM, aC3+79663, bj)
	a = m.M
	if aC4 < 0 {
		L = nZ
		N = bk
		O = aM
		P = c0
		Q = bj
		goto e
	}
p5:
	FL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < FL {
		goto cA
	}
	FM = FL + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = FM
	if FM != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cA:
	wu = 0
	n0 = m.G1
	aC5 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[112])))
	aC6 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[57])))
	aC7 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[1])))
	aC8 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[113])))
	ld = Fn1000(m, n0+702256, wu, aC5, aC6, aC7, aC8)
	a = m.M
	if ld == wu {
		au4 = wu
		goto cB
	}
	aC9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ld)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ld
	FN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = FN
	aDa = m.G1
	aDb = *(*int32)(unsafe.Add(a, uint32(aDa)+uint32(_consts[83])))
	gT = Fn1001(m, aDb, b+100, -2147483647)
	a = m.M
	FO = *(*int32)(unsafe.Add(a, uint32(ld)))
	if 1073741823 < FO {
		goto cC
	}
	FP = FO + -1
	*(*int32)(unsafe.Add(a, uint32(ld))) = FP
	if FP != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, ld)
	a = m.M
cC:
	if gT == 0 {
		au4 = FN
		goto cB
	}
	aDc = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aDd = m.G23
	aDe = m.G1
	FQ = *(*int32)(unsafe.Add(a, uint32(aDe)+uint32(_consts[84])))
	if aDc != aDd {
		goto p6
	}
	aDf = m.Env.PyDict_SetItem(m, aM, FQ, gT)
	a = m.M
	FR = aDf
p7:
	if 0 <= FR {
		goto p8
	}
	so = 0
	f = 206
	e = bk
	g = aM
	h = so
	i = so
	j = c0
	k = so
	l = so
	n = gT
	goto b
cD:
	avc = 0
	bb = au7
	bc = au8
	bd = avc
	be = au9
	bf = ava
	bg = avc
	bh = avb
	goto i
T:
	au6 = 0
	au7 = rn
	au8 = ro
	au9 = au6
	ava = au6
	avb = rp
	goto cD
e:
	au5 = 0
	y = L
	z = N
	A = O
	B = au5
	C = P
	D = au5
	E = Q
	goto d
cB:
	L = 206
	N = bk
	O = aM
	P = c0
	Q = au4
	goto e
p6:
	aDg = m.Env.PyObject_SetItem(m, aM, FQ, gT)
	a = m.M
	FR = aDg
	goto p7
p8:
	FS = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < FS {
		goto cE
	}
	FT = FS + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = FT
	if FT != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
cE:
	wv = 0
	n1 = m.G1
	aDh = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[114])))
	aDi = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[57])))
	aDj = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[1])))
	aDk = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[115])))
	le = Fn1000(m, n1+702272, wv, aDh, aDi, aDj, aDk)
	a = m.M
	if le == wv {
		au3 = wv
		goto cF
	}
	aDl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = le
	FU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = FU
	aDm = m.G1
	aDn = *(*int32)(unsafe.Add(a, uint32(aDm)+uint32(_consts[83])))
	gU = Fn1001(m, aDn, b+100, -2147483647)
	a = m.M
	FV = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < FV {
		goto cG
	}
	FW = FV + -1
	*(*int32)(unsafe.Add(a, uint32(le))) = FW
	if FW != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, le)
	a = m.M
cG:
	if gU == 0 {
		au3 = FU
		goto cF
	}
	aDo = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aDp = m.G23
	aDq = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(aDq)+uint32(_consts[94])))
	if aDo != aDp {
		goto p9
	}
	aDr = m.Env.PyDict_SetItem(m, aM, FX, gU)
	a = m.M
	FY = aDr
qa:
	if 0 <= FY {
		goto qb
	}
	sp = 0
	f = 210
	e = bk
	g = aM
	h = sp
	i = sp
	j = c0
	k = sp
	l = sp
	n = gU
	goto b
cF:
	L = 210
	N = bk
	O = aM
	P = c0
	Q = au3
	goto e
p9:
	aDs = m.Env.PyObject_SetItem(m, aM, FX, gU)
	a = m.M
	FY = aDs
	goto qa
qb:
	FZ = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < FZ {
		goto cH
	}
	F0 = FZ + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = F0
	if F0 != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
cH:
	aDt = m.G1
	aDu = *(*int32)(unsafe.Add(a, uint32(aDt)+uint32(_consts[111])))
	gV = Fn1005(m, c0, aDu, bk, aM)
	a = m.M
	if gV == 0 {
		asy = nZ
		asz = bk
		asA = aM
		asB = c0
		goto cI
	}
	aDv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gV)
	a = m.M
	F1 = m.G1
	aDw = *(*int32)(unsafe.Add(a, uint32(F1)+uint32(_consts[1])))
	aDx = *(*int32)(unsafe.Add(a, uint32(F1)+uint32(_consts[111])))
	aDy = m.Env.PyDict_SetItem(m, aDw, aDx, gV)
	a = m.M
	if 0 <= aDy {
		goto qc
	}
	sq = 0
	f = nZ
	e = bk
	g = aM
	h = sq
	i = sq
	j = c0
	k = sq
	l = sq
	n = gV
	goto b
U:
	vn = 0
	bb = rk
	bc = rl
	bd = vn
	be = vn
	bf = vn
	bg = vn
	bh = rm
	goto i
O:
	rj = 0
	f = nq
	e = ke
	g = rj
	h = rj
	i = rj
	j = ke
	k = rj
	l = rj
	n = nr
	goto b
v:
	au2 = 0
	f = eI
	e = eJ
	g = eK
	h = eL
	i = au2
	j = eM
	k = eN
	l = eO
	n = au2
	goto b
aE:
	au1 = 0
	eI = zP
	eJ = zQ
	eK = zR
	eL = zS
	eM = zT
	eN = au1
	eO = au1
	goto v
V:
	zP = rf
	zQ = rg
	zR = rh
	zS = 0
	zT = ri
	goto aE
aF:
	au0 = 0
	bb = zK
	bc = zL
	bd = zM
	be = zN
	bf = au0
	bg = au0
	bh = zO
	goto i
al:
	auZ = 0
	bb = vi
	bc = vj
	bd = vk
	be = vl
	bf = auZ
	bg = auZ
	bh = vm
	goto i
o:
	auY = 0
	vw = ds
	vx = auY
	vy = dt
	vz = du
	vA = auY
	vB = dv
	goto oQ
aG:
	ds = zH
	dt = zI
	du = 0
	dv = zJ
	goto o
G:
	zH = kc
	zI = kd
	zJ = 0
	goto aG
cJ:
	auX = 0
	rE = auW
	rF = zG
	rG = zG
	rH = auX
	rI = auX
	goto ag
W:
	vi = rb
	vj = rc
	vk = rd
	vl = 0
	vm = re
	goto al
w:
	auV = 0
	y = eD
	z = eE
	A = eF
	B = auV
	C = eG
	D = auV
	E = eH
	goto d
p:
	eY = dn
	eZ = do
	e0 = dr
	e1 = dp
	e2 = dq
	e3 = 0
	goto z
H:
	zF = 0
	f = j6
	e = j7
	g = j8
	h = j9
	i = zF
	j = ka
	k = zF
	l = zF
	n = kb
	goto b
cK:
	zE = 0
	dV = 222
	dW = zE
	dX = auS
	dY = 0
	dZ = auT
	d0 = zE
	d1 = zE
	d2 = auU
	goto x
A:
	zD = 0
	eY = fg
	eZ = fh
	e0 = zD
	e1 = zD
	e2 = fi
	e3 = zD
	goto z
B:
	dn = fc
	do = fd
	dp = 0
	dq = fe
	dr = ff
	goto p
X:
	zC = 0
	f = q5
	e = q6
	g = zC
	h = q7
	i = zC
	j = q8
	k = q9
	l = zC
	n = ra
	goto b
Y:
	q5 = q0
	q6 = q1
	q7 = q2
	q8 = q3
	q9 = 0
	ra = q4
	goto X
cL:
	vh = 0
	aT = 226
	aU = vh
	aV = auP
	aW = auQ
	aX = auR
	aY = vh
	aZ = vh
	a0 = vh
	goto k
cM:
	zB = 0
	dV = 239
	dW = zB
	dX = auM
	dY = 0
	dZ = auN
	d0 = zB
	d1 = zB
	d2 = auO
	goto x
cN:
	vg = 0
	aT = 246
	aU = vg
	aV = auJ
	aW = auK
	aX = auL
	aY = vg
	aZ = vg
	a0 = vg
	goto k
cO:
	L = 250
	N = aG
	O = ac
	P = br
	Q = auI
	goto e
cP:
	L = 256
	N = aG
	O = ac
	P = br
	Q = auH
	goto e
cQ:
	L = 266
	N = aG
	O = ac
	P = br
	Q = auG
	goto e
am:
	auF = 0
	gi = vc
	gj = vd
	gk = ve
	gl = auF
	gm = vf
	gn = auF
	goto F
I:
	auE = 0
	bb = j1
	bc = j2
	bd = j3
	be = auE
	bf = j4
	bg = auE
	bh = j5
	goto i
cR:
	L = 280
	N = cN
	O = a1
	P = auD
	Q = ar
	goto e
an:
	j1 = u8
	j2 = u9
	j3 = va
	j4 = 0
	j5 = vb
	goto I
Z:
	auC = 0
	rE = qZ
	rF = np
	rG = np
	rH = auC
	rI = auC
	goto ag
D:
	auB = 0
	au7 = gf
	au8 = gg
	au9 = auB
	ava = auB
	avb = gh
	goto cD
m:
	zA = 0
	f = cG
	e = cH
	g = cI
	h = zA
	i = zA
	j = cJ
	k = cK
	l = zA
	n = cL
	goto b
cS:
	u7 = 0
	aT = 303
	aU = aN
	aV = az
	aW = u7
	aX = R
	aY = u7
	aZ = u7
	a0 = u7
	goto k
cT:
	u6 = 0
	aT = 307
	aU = aN
	aV = az
	aW = u6
	aX = R
	aY = u6
	aZ = u6
	a0 = u6
	goto k
cU:
	zz = 0
	dV = 311
	dW = zz
	dX = auy
	dY = 0
	dZ = auz
	d0 = zz
	d1 = zz
	d2 = auA
	goto x
aH:
	aux = 0
	q5 = zv
	q6 = zw
	q7 = aux
	q8 = zx
	q9 = aux
	ra = zy
	goto X
cV:
	u5 = 0
	aT = 330
	aU = u5
	aV = auu
	aW = auv
	aX = auw
	aY = u5
	aZ = u5
	a0 = u5
	goto k
cW:
	L = 334
	N = aI
	O = ad
	P = bu
	Q = aut
	goto e
cX:
	L = 339
	N = aI
	O = ad
	P = bu
	Q = aus
	goto e
cY:
	L = 347
	N = aI
	O = ad
	P = bu
	Q = aur
	goto e
cZ:
	L = 359
	N = cO
	O = a2
	P = auq
	Q = at
	goto e
c0:
	L = 363
	N = cO
	O = a2
	P = aup
	Q = at
	goto e
c1:
	u4 = 0
	aT = 373
	aU = cP
	aV = a3
	aW = u4
	aX = au
	aY = u4
	aZ = u4
	a0 = u4
	goto k
c2:
	u3 = 0
	aT = 379
	aU = cP
	aV = a3
	aW = u3
	aX = au
	aY = u3
	aZ = u3
	a0 = u3
	goto k
c3:
	zu = 0
	dV = 386
	dW = zu
	dX = aum
	dY = 0
	dZ = aun
	d0 = zu
	d1 = zu
	d2 = auo
	goto x
c4:
	u2 = 0
	aT = 407
	aU = u2
	aV = auj
	aW = auk
	aX = aul
	aY = u2
	aZ = u2
	a0 = u2
	goto k
c5:
	L = 411
	N = aj
	O = F
	P = aB
	Q = aui
	goto e
c6:
	L = 417
	N = aj
	O = F
	P = aB
	Q = auh
	goto e
c7:
	L = 421
	N = aj
	O = F
	P = aB
	Q = aug
	goto e
c8:
	L = 425
	N = aj
	O = F
	P = aB
	Q = auf
	goto e
c9:
	L = 429
	N = aj
	O = F
	P = aB
	Q = aue
	goto e
da:
	L = 439
	N = aK
	O = aw
	P = aud
	Q = G
	goto e
db:
	L = 445
	N = aK
	O = aw
	P = auc
	Q = G
	goto e
dc:
	L = 451
	N = aK
	O = aw
	P = aub
	Q = G
	goto e
dd:
	L = 457
	N = aK
	O = aw
	P = aua
	Q = G
	goto e
de:
	u1 = 0
	aT = 473
	aU = dB
	aV = b8
	aW = u1
	aX = a4
	aY = u1
	aZ = u1
	a0 = u1
	goto k
df:
	zt = 0
	dV = 478
	dW = zt
	dX = at7
	dY = 0
	dZ = at8
	d0 = zt
	d1 = zt
	d2 = at9
	goto x
J:
	at6 = 0
	eY = jX
	eZ = jY
	e0 = jZ
	e1 = at6
	e2 = j0
	e3 = at6
	goto z
aa:
	jX = qW
	jY = qX
	jZ = 0
	j0 = qY
	goto J
q:
	zs = 0
	y = dj
	z = dk
	A = zs
	B = zs
	C = dl
	D = zs
	E = dm
	goto d
dg:
	u0 = 0
	aT = 505
	aU = u0
	aV = at3
	aW = at4
	aX = at5
	aY = u0
	aZ = u0
	a0 = u0
	goto k
f:
	at2 = 0
	y = X
	z = Y
	A = Z
	B = at2
	C = aa
	D = at2
	E = ab
	goto d
dh:
	X = 509
	Y = aO
	Z = K
	aa = b9
	ab = at1
	goto f
aI:
	X = 513
	Y = aO
	Z = K
	aa = b9
	ab = c7
	goto f
K:
	uZ = 0
	bb = jU
	bc = jV
	bd = uZ
	be = uZ
	bf = uZ
	bg = uZ
	bh = jW
	goto i
P:
	zr = 0
	eI = nl
	eJ = nm
	eK = nn
	eL = zr
	eM = no
	eN = zr
	eO = zr
	goto v
di:
	X = 521
	Y = cQ
	Z = a5
	aa = eu
	ab = ax
	goto f
dj:
	y = atV
	z = atW
	A = atX
	B = 0
	C = atY
	D = atZ
	E = at0
	goto d
dk:
	zq = 0
	dV = 530
	dW = zq
	dX = atS
	dY = 0
	dZ = atT
	d0 = zq
	d1 = zq
	d2 = atU
	goto x
aJ:
	bb = zk
	bc = zl
	bd = zm
	be = zn
	bf = zp
	bg = 0
	bh = zo
	goto i
dl:
	zk = atQ
	zl = cc
	zm = atR
	zn = 0
	zo = ew
	zp = c9
	goto aJ
aK:
	bb = ze
	bc = zf
	bd = zg
	be = zh
	bf = zj
	bg = 0
	bh = zi
	goto i
dm:
	atP = 0
	kf = atO
	kg = atP
	kh = zd
	ki = zd
	kj = atP
	goto N
ab:
	atN = 0
	f = qP
	e = qQ
	g = qR
	h = qS
	i = atN
	j = qU
	k = qV
	l = atN
	n = qT
	goto b
aL:
	qP = y7
	qQ = y8
	qR = 0
	qS = y9
	qT = za
	qU = zb
	qV = zc
	goto ab
dn:
	X = 545
	Y = aL
	Z = ay
	aa = atM
	ab = H
	goto f
do:
	X = 549
	Y = aL
	Z = ay
	aa = atL
	ab = H
	goto f
dp:
	X = 555
	Y = aL
	Z = ay
	aa = atK
	ab = H
	goto f
dq:
	X = 561
	Y = aL
	Z = ay
	aa = atJ
	ab = H
	goto f
aM:
	kf = y5
	kg = eP
	kh = dD
	ki = cS
	kj = y6
	goto N
dr:
	y4 = 0
	dV = 579
	dW = y4
	dX = atG
	dY = 0
	dZ = atH
	d0 = y4
	d1 = y4
	d2 = atI
	goto x
ao:
	bb = uW
	bc = ak
	bd = uX
	be = 0
	bf = cf
	bg = uY
	bh = dE
	goto i
ds:
	qP = atE
	qQ = ak
	qR = d5
	qS = 0
	qT = dE
	qU = atF
	qV = cf
	goto ab
dt:
	atE = 584
	atF = atD
	goto ds
du:
	atE = 603
	atF = atC
	goto ds
aN:
	y3 = 0
	zk = y0
	zl = y1
	zm = y3
	zn = y3
	zo = y2
	zp = y3
	goto aJ
aO:
	gi = yY
	gj = ch
	gk = yZ
	gl = 0
	gm = al
	gn = dF
	goto F
dv:
	atB = 0
	y = atz
	z = ch
	A = atB
	B = atB
	C = al
	D = dF
	E = atA
	goto d
dw:
	atz = 632
	atA = aty
	goto dv
dx:
	atz = 639
	atA = atx
	goto dv
aP:
	yX = 0
	f = yV
	e = da
	g = yW
	h = yX
	i = yX
	j = bE
	k = eQ
	l = yX
	n = ai
	goto b
dy:
	atw = 0
	y = atv
	z = da
	A = atw
	B = atw
	C = bE
	D = eQ
	E = ai
	goto d
dz:
	atv = 668
	goto dy
dA:
	atv = 672
	goto dy
y:
	atu = 0
	rx = eW
	ry = atu
	rz = atu
	rA = eX
	goto ai
aQ:
	nk = 0
	f = yU
	e = uV
	g = nk
	h = nk
	i = nk
	j = uV
	k = nk
	l = nk
	n = nk
	goto b
aR:
	att = 0
	zK = yR
	zL = yS
	zM = att
	zN = att
	zO = yT
	goto aF
j:
	eY = bR
	eZ = bS
	e0 = bV
	e1 = 0
	e2 = bT
	e3 = bU
	goto z
Q:
	yQ = 0
	f = ne
	e = nf
	g = ng
	h = yQ
	i = yQ
	j = nh
	k = yQ
	l = ni
	n = nj
	goto b
ap:
	ats = 0
	nx = uU
	ny = qO
	nz = ats
	nA = qO
	nB = ats
	goto R
s:
	atr = 0
	bb = eg
	bc = eh
	bd = ei
	be = atr
	bf = atr
	bg = ej
	bh = ek
	goto i
dB:
	X = 693
	Y = I
	Z = aD
	aa = atq
	ab = a6
	goto f
dC:
	X = 699
	Y = I
	Z = aD
	aa = atp
	ab = a6
	goto f
dD:
	eg = atl
	eh = atm
	ei = atn
	ej = 0
	ek = ato
	goto s
ac:
	atk = 0
	ds = qM
	dt = qN
	du = atk
	dv = atk
	goto o
aq:
	vp = uT
	vq = qL
	vr = qL
	vs = 0
	goto aC
ar:
	atj = 0
	ze = uP
	zf = uQ
	zg = uR
	zh = atj
	zi = uS
	zj = atj
	goto aK
as:
	ati = 0
	qP = uK
	qQ = uL
	qR = uM
	qS = ati
	qT = uN
	qU = uO
	qV = ati
	goto ab
at:
	ath = 0
	avr = uF
	avs = uG
	avt = uH
	avu = ath
	avv = uI
	avw = ath
	avx = uJ
	goto oU
L:
	atg = 0
	eI = jP
	eJ = jQ
	eK = jR
	eL = atg
	eM = jS
	eN = atg
	eO = jT
	goto v
au:
	qK = 0
	f = uD
	e = qJ
	g = qJ
	h = qK
	i = qK
	j = qK
	k = qK
	l = qK
	n = uE
	goto b
dE:
	dj = 723
	dk = dI
	dl = cn
	dm = a7
	goto q
dF:
	atf = 0
	j6 = atb
	j7 = atc
	j8 = atf
	j9 = atf
	ka = atd
	kb = ate
	goto H
dG:
	X = 739
	Y = a8
	Z = cq
	aa = ata
	ab = dJ
	goto f
dH:
	X = 755
	Y = aP
	Z = cs
	aa = ae
	ab = as9
	goto f
dI:
	dj = 846
	dk = dK
	dl = cu
	dm = a9
	goto q
dJ:
	uC = 0
	bb = as6
	bc = as7
	bd = uC
	be = uC
	bf = uC
	bg = uC
	bh = as8
	goto i
ad:
	as5 = 0
	eI = qE
	eJ = qF
	eK = qG
	eL = as5
	eM = qH
	eN = as5
	eO = qI
	goto v
dK:
	X = 870
	Y = eR
	Z = as4
	aa = dM
	ab = d9
	goto f
dL:
	nd = 0
	f = as3
	e = yP
	g = nd
	h = nd
	i = nd
	j = yP
	k = nd
	l = nd
	n = nd
	goto b
dM:
	as2 = 0
	vi = asZ
	vj = as0
	vk = as2
	vl = as2
	vm = as1
	goto al
t:
	yO = 0
	f = ea
	e = eb
	g = ec
	h = yO
	i = yO
	j = ed
	k = yO
	l = ee
	n = ef
	goto b
dN:
	dj = 893
	dk = dP
	dl = cE
	dm = ba
	goto q
dO:
	X = 923
	Y = p
	Z = J
	aa = S
	ab = V
	goto f
dP:
	X = 940
	Y = p
	Z = J
	aa = S
	ab = V
	goto f
dQ:
	asY = 0
	zP = asV
	zQ = asW
	zR = asY
	zS = asY
	zT = asX
	goto aE
dR:
	jP = 953
	jQ = bL
	jR = dg
	jS = asU
	jT = aQ
	goto L
dS:
	eg = asQ
	eh = asR
	ei = asS
	ej = asT
	ek = 0
	goto s
aS:
	yN = 0
	eI = yJ
	eJ = yK
	eK = yN
	eL = yN
	eM = yL
	eN = yN
	eO = yM
	goto v
dT:
	yJ = 963
	yK = dh
	yL = aR
	yM = bN
	goto aS
dU:
	yI = 0
	aT = 973
	aU = aS
	aV = asP
	aW = yI
	aX = bP
	aY = yI
	aZ = yI
	a0 = di
	goto k
dV:
	yH = 0
	q = asL
	r = asM
	s = yH
	t = yH
	u = asN
	v = yH
	w = asO
	goto c
r:
	asL = dS
	asM = dT
	asN = 0
	asO = dU
	goto dV
dW:
	c = 1
	d = 1015
	goto a
dX:
	asK = 0
	rE = asH
	rF = asI
	rG = asJ
	rH = asK
	rI = asK
	goto ag
dY:
	aT = 1015
	aU = asC
	aV = asD
	aW = asE
	aX = fQ
	aY = 0
	aZ = asF
	a0 = asG
	goto k
aT:
	gi = yC
	gj = yD
	gk = yE
	gl = yF
	gm = yG
	gn = 0
	goto F
cI:
	yC = asy
	yD = asz
	yE = asA
	yF = 0
	yG = asB
	goto aT
qc:
	F2 = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < F2 {
		goto dZ
	}
	F3 = F2 + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = F3
	if F3 != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
dZ:
	F4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < F4 {
		goto d0
	}
	F5 = F4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = F5
	if F5 != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
d0:
	F6 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < F6 {
		goto d1
	}
	F7 = F6 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = F7
	if F7 != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
d1:
	F8 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < F8 {
		goto d2
	}
	F9 = F8 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = F9
	if F9 != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
d2:
	aDz = m.G1
	aDA = *(*int32)(unsafe.Add(a, uint32(aDz)+uint32(_consts[68])))
	lf = Fn998(m, aDA)
	a = m.M
	if lf == 0 {
		c = 1
		d = 215
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lf
	ww = 0
	Ga = 215
	bY = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if bY == ww {
		rk = Ga
		rl = lf
		rm = ww
		goto U
	}
	Gb = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < Gb {
		goto d3
	}
	Gc = Gb + -1
	*(*int32)(unsafe.Add(a, uint32(lf))) = Gc
	if Gc != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, lf)
	a = m.M
d3:
	Gd = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < Gd {
		goto qd
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = Gd + 1
qd:
	c1 = Fn1002(m, bY)
	a = m.M
	if c1 == 0 {
		nq = Ga
		ke = bY
		nr = ww
		goto O
	}
	Ge = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < Ge {
		goto d4
	}
	Gf = Ge + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = Gf
	if Gf != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
d4:
	ep = Fn1003(m, c1)
	a = m.M
	if ep == 0 {
		fg = 215
		fh = c1
		fi = bY
		goto A
	}
	sr = 215
	Gg = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[116])))
	aDB = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[57])))
	Gi = 0
	dw = Fn1004(m, ep, c1, Gh, Gh, aDB, Gi)
	a = m.M
	if dw == Gi {
		rf = sr
		rg = ep
		rh = c1
		ri = bY
		goto V
	}
	if c1 == bY {
		goto qe
	}
	aDC = m.G1
	aDD = m.Env.PyDict_SetItemString(m, dw, aDC+79663, bY)
	a = m.M
	if aDD < 0 {
		L = sr
		N = ep
		O = c1
		P = bY
		Q = dw
		goto e
	}
qe:
	Gj = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < Gj {
		goto d5
	}
	Gk = Gj + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = Gk
	if Gk != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
d5:
	aDE = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	aDF = m.G23
	Gl = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(Gl)+uint32(_consts[117])))
	Gn = *(*int32)(unsafe.Add(a, uint32(Gl)+uint32(_consts[69])))
	if aDE != aDF {
		goto qf
	}
	aDG = m.Env.PyDict_SetItem(m, dw, Gn, Gm)
	a = m.M
	Go = aDG
qg:
	wx = 0
	if wx <= Go {
		goto qh
	}
	zK = 216
	zL = ep
	zM = c1
	zN = wx
	zO = dw
	goto aF
qf:
	aDH = m.Env.PyObject_SetItem(m, dw, Gn, Gm)
	a = m.M
	Go = aDH
	goto qg
qh:
	aDI = m.G1
	aDJ = *(*int32)(unsafe.Add(a, uint32(aDI)+uint32(_consts[116])))
	gW = Fn1005(m, ep, aDJ, c1, dw)
	a = m.M
	if gW == 0 {
		vi = sr
		vj = ep
		vk = c1
		vl = wx
		vm = dw
		goto al
	}
	aDK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gW)
	a = m.M
	Gp = m.G1
	aDL = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[1])))
	aDM = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[116])))
	aDN = m.Env.PyDict_SetItem(m, aDL, aDM, gW)
	a = m.M
	if !(0 <= aDN) {
		ss = 0
		f = sr
		e = ep
		g = c1
		h = ss
		i = ss
		j = gW
		k = ss
		l = ss
		n = dw
		goto b
	}
	Gq = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < Gq {
		goto d6
	}
	Gr = Gq + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = Gr
	if Gr != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
d6:
	Gs = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < Gs {
		goto d7
	}
	Gt = Gs + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = Gt
	if Gt != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
d7:
	Gu = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < Gu {
		goto d8
	}
	Gv = Gu + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = Gv
	if Gv != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
d8:
	Gw = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < Gw {
		goto d9
	}
	Gx = Gw + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = Gx
	if Gx != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
d9:
	aDO = m.G1
	aDP = *(*int32)(unsafe.Add(a, uint32(aDO)+uint32(_consts[68])))
	lg = Fn998(m, aDP)
	a = m.M
	if lg == 0 {
		c = 1
		d = 219
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lg
	bZ = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if bZ == 0 {
		kc = 219
		kd = lg
		goto G
	}
	Gy = *(*int32)(unsafe.Add(a, uint32(lg)))
	if 1073741823 < Gy {
		goto ea
	}
	Gz = Gy + -1
	*(*int32)(unsafe.Add(a, uint32(lg))) = Gz
	if Gz != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, lg)
	a = m.M
ea:
	GA = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < GA {
		goto qi
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = GA + 1
qi:
	st = 219
	c2 = Fn1002(m, bZ)
	a = m.M
	if c2 == 0 {
		auW = st
		zG = bZ
		goto cJ
	}
	GB = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < GB {
		goto eb
	}
	GC = GB + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = GC
	if GC != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
eb:
	eq = Fn1003(m, c2)
	a = m.M
	if eq == 0 {
		rn = st
		ro = bZ
		rp = c2
		goto T
	}
	GD = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[118])))
	aDQ = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[57])))
	GF = 0
	dx = Fn1004(m, eq, c2, GE, GE, aDQ, GF)
	a = m.M
	if dx == GF {
		rb = st
		rc = bZ
		rd = eq
		re = c2
		goto W
	}
	if c2 == bZ {
		goto qj
	}
	aDR = m.G1
	aDS = m.Env.PyDict_SetItemString(m, dx, aDR+79663, bZ)
	a = m.M
	if aDS < 0 {
		eD = st
		eE = bZ
		eF = eq
		eG = dx
		eH = c2
		goto w
	}
qj:
	GG = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < GG {
		goto ec
	}
	GH = GG + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = GH
	if GH != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ec:
	aDT = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	aDU = m.G23
	GI = m.G1
	GJ = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[119])))
	GK = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[69])))
	if aDT != aDU {
		goto qk
	}
	aDV = m.Env.PyDict_SetItem(m, dx, GK, GJ)
	a = m.M
	GL = aDV
ql:
	wy = 0
	if wy <= GL {
		goto qm
	}
	dn = 220
	do = eq
	dp = wy
	dq = dx
	dr = c2
	goto p
qk:
	aDW = m.Env.PyObject_SetItem(m, dx, GK, GJ)
	a = m.M
	GL = aDW
	goto ql
qm:
	aDX = m.G1
	aDY = *(*int32)(unsafe.Add(a, uint32(aDX)+uint32(_consts[118])))
	gX = Fn1005(m, eq, aDY, c2, dx)
	a = m.M
	if gX == 0 {
		dn = 219
		do = eq
		dp = wy
		dq = dx
		dr = c2
		goto p
	}
	aDZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gX)
	a = m.M
	GM = 0
	GN = m.G1
	aD0 = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[1])))
	aD1 = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[118])))
	aD2 = m.Env.PyDict_SetItem(m, aD0, aD1, gX)
	a = m.M
	if !(GM <= aD2) {
		j6 = 219
		j7 = gX
		j8 = eq
		j9 = GM
		ka = dx
		kb = c2
		goto H
	}
	GO = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < GO {
		goto ed
	}
	GP = GO + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = GP
	if GP != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
ed:
	GQ = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < GQ {
		goto ee
	}
	GR = GQ + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = GR
	if GR != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
ee:
	GS = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < GS {
		goto ef
	}
	GT = GS + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = GT
	if GT != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
ef:
	GU = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < GU {
		goto eg
	}
	GV = GU + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = GV
	if GV != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
eg:
	aD3 = m.G1
	aD4 = *(*int32)(unsafe.Add(a, uint32(aD3)+uint32(_consts[68])))
	lh = Fn998(m, aD4)
	a = m.M
	if lh == 0 {
		c = 1
		d = 222
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lh
	bl = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if bl == 0 {
		GW = 0
		auS = GW
		auT = lh
		auU = GW
		goto cK
	}
	GX = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < GX {
		goto eh
	}
	GY = GX + -1
	*(*int32)(unsafe.Add(a, uint32(lh))) = GY
	if GY != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, lh)
	a = m.M
eh:
	GZ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < GZ {
		goto qn
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = GZ + 1
qn:
	c3 = Fn1002(m, bl)
	a = m.M
	if c3 == 0 {
		auS = bl
		auT = bl
		auU = 0
		goto cK
	}
	G2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < G2 {
		goto ei
	}
	G4 = G2 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = G4
	if G4 != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ei:
	G8 = 222
	er = Fn1003(m, c3)
	a = m.M
	if er == 0 {
		fg = G8
		fh = bl
		fi = c3
		goto A
	}
	G9 = m.G1
	Ha = *(*int32)(unsafe.Add(a, uint32(G9)+uint32(_consts[120])))
	aD5 = *(*int32)(unsafe.Add(a, uint32(G9)+uint32(_consts[57])))
	Hb = 0
	dy = Fn1004(m, er, c3, Ha, Ha, aD5, Hb)
	a = m.M
	if dy == Hb {
		fc = G8
		fd = bl
		fe = c3
		ff = er
		goto B
	}
	if c3 == bl {
		goto qo
	}
	Hc = 0
	aD6 = m.G1
	aD7 = m.Env.PyDict_SetItemString(m, dy, aD6+79663, bl)
	a = m.M
	if !(Hc <= aD7) {
		j6 = 222
		j7 = dy
		j8 = bl
		j9 = Hc
		ka = c3
		kb = er
		goto H
	}
qo:
	Hd = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Hd {
		goto ej
	}
	He = Hd + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = He
	if He != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ej:
	aD8 = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	aD9 = m.G23
	Hf = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(Hf)+uint32(_consts[121])))
	Hh = *(*int32)(unsafe.Add(a, uint32(Hf)+uint32(_consts[69])))
	if aD8 != aD9 {
		goto qp
	}
	aEa = m.Env.PyDict_SetItem(m, dy, Hh, Hg)
	a = m.M
	Hi = aEa
qq:
	wz = 0
	if wz <= Hi {
		goto qr
	}
	q0 = 223
	q1 = dy
	q2 = wz
	q3 = c3
	q4 = er
	goto Y
qp:
	aEb = m.Env.PyObject_SetItem(m, dy, Hh, Hg)
	a = m.M
	Hi = aEb
	goto qq
qr:
	Hj = 222
	aEc = m.G1
	aEd = *(*int32)(unsafe.Add(a, uint32(aEc)+uint32(_consts[120])))
	gY = Fn1005(m, er, aEd, c3, dy)
	a = m.M
	if gY == 0 {
		zV = Hj
		zW = dy
		zX = wz
		zY = c3
		zZ = er
		goto aD
	}
	aEe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gY)
	a = m.M
	Hk = m.G1
	aEf = *(*int32)(unsafe.Add(a, uint32(Hk)+uint32(_consts[1])))
	aEg = *(*int32)(unsafe.Add(a, uint32(Hk)+uint32(_consts[120])))
	aEh = m.Env.PyDict_SetItem(m, aEf, aEg, gY)
	a = m.M
	if !(0 <= aEh) {
		Hl = 0
		y = Hj
		z = dy
		A = gY
		B = Hl
		C = c3
		D = Hl
		E = er
		goto d
	}
	Hm = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < Hm {
		goto ek
	}
	Hn = Hm + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = Hn
	if Hn != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
ek:
	Ho = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < Ho {
		goto el
	}
	Hp = Ho + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = Hp
	if Hp != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
el:
	Hq = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < Hq {
		goto em
	}
	Hr = Hq + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = Hr
	if Hr != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
em:
	Hs = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < Hs {
		goto en
	}
	Ht = Hs + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = Ht
	if Ht != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
en:
	aEi = m.G1
	aEj = *(*int32)(unsafe.Add(a, uint32(aEi)+uint32(_consts[111])))
	li = Fn998(m, aEj)
	a = m.M
	if li == 0 {
		c = 1
		d = 226
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = li
	bm = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if bm == 0 {
		Hu = 0
		auP = Hu
		auQ = Hu
		auR = li
		goto cL
	}
	Hv = *(*int32)(unsafe.Add(a, uint32(li)))
	if 1073741823 < Hv {
		goto eo
	}
	Hw = Hv + -1
	*(*int32)(unsafe.Add(a, uint32(li))) = Hw
	if Hw != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, li)
	a = m.M
eo:
	Hx = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < Hx {
		goto qs
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = Hx + 1
qs:
	c4 = Fn1002(m, bm)
	a = m.M
	if c4 == 0 {
		auP = bm
		auQ = 0
		auR = bm
		goto cL
	}
	Hy = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < Hy {
		goto ep
	}
	Hz = Hy + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = Hz
	if Hz != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ep:
	n2 = 226
	es = Fn1003(m, c4)
	a = m.M
	if es == 0 {
		rn = n2
		ro = c4
		rp = bm
		goto T
	}
	HA = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[122])))
	aEk = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[57])))
	HC = 0
	dz = Fn1004(m, es, c4, HB, HB, aEk, HC)
	a = m.M
	if dz == HC {
		am = n2
		an = c4
		ao = es
		ap = bm
		goto g
	}
	if c4 == bm {
		goto qt
	}
	aEl = m.G1
	aEm = m.Env.PyDict_SetItemString(m, dz, aEl+79663, bm)
	a = m.M
	if aEm < 0 {
		L = n2
		N = c4
		O = dz
		P = es
		Q = bm
		goto e
	}
qt:
	HD = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < HD {
		goto eq
	}
	HE = HD + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = HE
	if HE != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
eq:
	aEn = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	aEo = m.G23
	HF = m.G1
	HG = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[123])))
	HH = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[69])))
	if aEn != aEo {
		goto qu
	}
	aEp = m.Env.PyDict_SetItem(m, dz, HH, HG)
	a = m.M
	HI = aEp
qv:
	wA = 0
	if wA <= HI {
		goto qw
	}
	yC = 227
	yD = c4
	yE = dz
	yF = wA
	yG = es
	goto aT
qu:
	aEq = m.Env.PyObject_SetItem(m, dz, HH, HG)
	a = m.M
	HI = aEq
	goto qv
qw:
	aEr = m.G1
	aEs = *(*int32)(unsafe.Add(a, uint32(aEr)+uint32(_consts[122])))
	gZ = Fn1005(m, es, aEs, c4, dz)
	a = m.M
	if gZ == 0 {
		zP = n2
		zQ = c4
		zR = dz
		zS = wA
		zT = es
		goto aE
	}
	aEt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gZ)
	a = m.M
	HJ = m.G1
	aEu = *(*int32)(unsafe.Add(a, uint32(HJ)+uint32(_consts[1])))
	aEv = *(*int32)(unsafe.Add(a, uint32(HJ)+uint32(_consts[122])))
	aEw = m.Env.PyDict_SetItem(m, aEu, aEv, gZ)
	a = m.M
	if !(0 <= aEw) {
		su = 0
		f = n2
		e = c4
		g = dz
		h = su
		i = su
		j = es
		k = su
		l = su
		n = gZ
		goto b
	}
	HK = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < HK {
		goto er
	}
	HL = HK + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = HL
	if HL != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
er:
	HM = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < HM {
		goto es
	}
	HN = HM + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = HN
	if HN != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
es:
	HO = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < HO {
		goto et
	}
	HP = HO + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = HP
	if HP != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
et:
	HQ = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < HQ {
		goto eu
	}
	HR = HQ + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = HR
	if HR != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
eu:
	aEx = m.G1
	aEy = *(*int32)(unsafe.Add(a, uint32(aEx)+uint32(_consts[68])))
	lj = Fn998(m, aEy)
	a = m.M
	if lj == 0 {
		c = 1
		d = 230
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lj
	wB = 0
	HS = 230
	b0 = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if b0 == wB {
		rk = HS
		rl = lj
		rm = wB
		goto U
	}
	HT = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < HT {
		goto ev
	}
	HU = HT + -1
	*(*int32)(unsafe.Add(a, uint32(lj))) = HU
	if HU != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, lj)
	a = m.M
ev:
	HV = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < HV {
		goto qx
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = HV + 1
qx:
	c5 = Fn1002(m, b0)
	a = m.M
	if c5 == 0 {
		nq = HS
		ke = b0
		nr = wB
		goto O
	}
	HW = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < HW {
		goto ew
	}
	HX = HW + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = HX
	if HX != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ew:
	et = Fn1003(m, c5)
	a = m.M
	if et == 0 {
		fg = 230
		fh = c5
		fi = b0
		goto A
	}
	sv = 230
	HY = m.G1
	HZ = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[124])))
	aEz = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[57])))
	H0 = 0
	dA = Fn1004(m, et, c5, HZ, HZ, aEz, H0)
	a = m.M
	if dA == H0 {
		rf = sv
		rg = et
		rh = c5
		ri = b0
		goto V
	}
	if c5 == b0 {
		goto qy
	}
	aEA = m.G1
	aEB = m.Env.PyDict_SetItemString(m, dA, aEA+79663, b0)
	a = m.M
	if aEB < 0 {
		L = sv
		N = et
		O = c5
		P = b0
		Q = dA
		goto e
	}
qy:
	H1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < H1 {
		goto ex
	}
	H2 = H1 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = H2
	if H2 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ex:
	aEC = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	aED = m.G23
	H3 = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[125])))
	H5 = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[69])))
	if aEC != aED {
		goto qz
	}
	aEE = m.Env.PyDict_SetItem(m, dA, H5, H4)
	a = m.M
	H6 = aEE
qA:
	wC = 0
	if wC <= H6 {
		goto qB
	}
	zK = 231
	zL = et
	zM = c5
	zN = wC
	zO = dA
	goto aF
qz:
	aEF = m.Env.PyObject_SetItem(m, dA, H5, H4)
	a = m.M
	H6 = aEF
	goto qA
qB:
	aEG = m.G1
	aEH = *(*int32)(unsafe.Add(a, uint32(aEG)+uint32(_consts[124])))
	g0 = Fn1005(m, et, aEH, c5, dA)
	a = m.M
	if g0 == 0 {
		vi = sv
		vj = et
		vk = c5
		vl = wC
		vm = dA
		goto al
	}
	aEI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g0)
	a = m.M
	H7 = m.G1
	aEJ = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[1])))
	aEK = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[124])))
	aEL = m.Env.PyDict_SetItem(m, aEJ, aEK, g0)
	a = m.M
	if !(0 <= aEL) {
		sw = 0
		f = sv
		e = et
		g = c5
		h = sw
		i = sw
		j = g0
		k = sw
		l = sw
		n = dA
		goto b
	}
	H8 = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < H8 {
		goto ey
	}
	H9 = H8 + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = H9
	if H9 != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
ey:
	Ia = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < Ia {
		goto ez
	}
	Ib = Ia + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = Ib
	if Ib != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
ez:
	Ic = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < Ic {
		goto eA
	}
	Id = Ic + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = Id
	if Id != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
eA:
	Ie = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < Ie {
		goto eB
	}
	If = Ie + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = If
	if If != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
eB:
	aEM = m.G1
	aEN = *(*int32)(unsafe.Add(a, uint32(aEM)+uint32(_consts[68])))
	lk = Fn998(m, aEN)
	a = m.M
	if lk == 0 {
		c = 1
		d = 234
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lk
	b1 = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if b1 == 0 {
		kc = 234
		kd = lk
		goto G
	}
	Ig = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < Ig {
		goto eC
	}
	Ih = Ig + -1
	*(*int32)(unsafe.Add(a, uint32(lk))) = Ih
	if Ih != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, lk)
	a = m.M
eC:
	Ii = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < Ii {
		goto qC
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = Ii + 1
qC:
	sx = 234
	cM = Fn1002(m, b1)
	a = m.M
	if cM == 0 {
		auW = sx
		zG = b1
		goto cJ
	}
	Ij = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < Ij {
		goto eD
	}
	Ik = Ij + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = Ik
	if Ik != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
eD:
	d3 = Fn1003(m, cM)
	a = m.M
	if d3 == 0 {
		rn = sx
		ro = b1
		rp = cM
		goto T
	}
	Il = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[126])))
	aEO = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[57])))
	In = 0
	bn = Fn1004(m, d3, cM, Im, Im, aEO, In)
	a = m.M
	if bn == In {
		rb = sx
		rc = b1
		rd = d3
		re = cM
		goto W
	}
	if cM == b1 {
		goto qD
	}
	aEP = m.G1
	aEQ = m.Env.PyDict_SetItemString(m, bn, aEP+79663, b1)
	a = m.M
	if aEQ < 0 {
		eD = sx
		eE = b1
		eF = d3
		eG = bn
		eH = cM
		goto w
	}
qD:
	Io = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < Io {
		goto eE
	}
	Ip = Io + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = Ip
	if Ip != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
eE:
	aER = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	aES = m.G23
	Iq = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[127])))
	Is = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[69])))
	if aER != aES {
		goto qE
	}
	aET = m.Env.PyDict_SetItem(m, bn, Is, Ir)
	a = m.M
	It = aET
qF:
	Iu = 0
	if Iu <= It {
		goto qG
	}
	dn = 235
	do = d3
	dp = Iu
	dq = bn
	dr = cM
	goto p
qE:
	aEU = m.Env.PyObject_SetItem(m, bn, Is, Ir)
	a = m.M
	It = aEU
	goto qF
qG:
	aEV = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	aEW = m.G23
	aEX = m.G1
	Iv = *(*int32)(unsafe.Add(a, uint32(aEX)+uint32(_consts[128])))
	if aEV != aEW {
		goto qH
	}
	aEY = m.G34
	aEZ = m.Env.PyDict_SetItem(m, bn, Iv, aEY)
	a = m.M
	Iw = aEZ
qI:
	wD = 0
	if wD <= Iw {
		goto qJ
	}
	dn = 236
	do = d3
	dp = wD
	dq = bn
	dr = cM
	goto p
qH:
	aE0 = m.G34
	aE1 = m.Env.PyObject_SetItem(m, bn, Iv, aE0)
	a = m.M
	Iw = aE1
	goto qI
qJ:
	aE2 = m.G1
	aE3 = *(*int32)(unsafe.Add(a, uint32(aE2)+uint32(_consts[126])))
	g1 = Fn1005(m, d3, aE3, cM, bn)
	a = m.M
	if g1 == 0 {
		dn = 234
		do = d3
		dp = wD
		dq = bn
		dr = cM
		goto p
	}
	aE4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g1)
	a = m.M
	Ix = 0
	Iy = m.G1
	aE5 = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[1])))
	aE6 = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[126])))
	aE7 = m.Env.PyDict_SetItem(m, aE5, aE6, g1)
	a = m.M
	if !(Ix <= aE7) {
		j6 = 234
		j7 = g1
		j8 = d3
		j9 = Ix
		ka = bn
		kb = cM
		goto H
	}
	Iz = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < Iz {
		goto eF
	}
	IA = Iz + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = IA
	if IA != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
eF:
	IB = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < IB {
		goto eG
	}
	IC = IB + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = IC
	if IC != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
eG:
	ID = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < ID {
		goto eH
	}
	IE = ID + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = IE
	if IE != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
eH:
	IF = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < IF {
		goto eI
	}
	IG = IF + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = IG
	if IG != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
eI:
	aE8 = m.G1
	aE9 = *(*int32)(unsafe.Add(a, uint32(aE8)+uint32(_consts[68])))
	ll = Fn998(m, aE9)
	a = m.M
	if ll == 0 {
		c = 1
		d = 239
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ll
	bo = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if bo == 0 {
		IH = 0
		auM = IH
		auN = ll
		auO = IH
		goto cM
	}
	II = *(*int32)(unsafe.Add(a, uint32(ll)))
	if 1073741823 < II {
		goto eJ
	}
	IJ = II + -1
	*(*int32)(unsafe.Add(a, uint32(ll))) = IJ
	if IJ != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, ll)
	a = m.M
eJ:
	IK = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < IK {
		goto qK
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = IK + 1
qK:
	bp = Fn1002(m, bo)
	a = m.M
	if bp == 0 {
		auM = bo
		auN = bo
		auO = 0
		goto cM
	}
	IL = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < IL {
		goto eK
	}
	IM = IL + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = IM
	if IM != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
eK:
	IN = 239
	c6 = Fn1003(m, bp)
	a = m.M
	if c6 == 0 {
		fg = IN
		fh = bo
		fi = bp
		goto A
	}
	IO = m.G1
	IP = *(*int32)(unsafe.Add(a, uint32(IO)+uint32(_consts[129])))
	aFa = *(*int32)(unsafe.Add(a, uint32(IO)+uint32(_consts[57])))
	IQ = 0
	ah = Fn1004(m, c6, bp, IP, IP, aFa, IQ)
	a = m.M
	if ah == IQ {
		fc = IN
		fd = bo
		fe = bp
		ff = c6
		goto B
	}
	if bp == bo {
		goto qL
	}
	IR = 0
	aFb = m.G1
	aFc = m.Env.PyDict_SetItemString(m, ah, aFb+79663, bo)
	a = m.M
	if !(IR <= aFc) {
		j6 = 239
		j7 = ah
		j8 = bo
		j9 = IR
		ka = bp
		kb = c6
		goto H
	}
qL:
	IS = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < IS {
		goto eL
	}
	IT = IS + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = IT
	if IT != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
eL:
	aFd = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aFe = m.G23
	IU = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[130])))
	IW = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[69])))
	if aFd != aFe {
		goto qM
	}
	aFf = m.Env.PyDict_SetItem(m, ah, IW, IV)
	a = m.M
	IX = aFf
qN:
	IY = 0
	if IY <= IX {
		goto qO
	}
	q0 = 240
	q1 = ah
	q2 = IY
	q3 = bp
	q4 = c6
	goto Y
qM:
	aFg = m.Env.PyObject_SetItem(m, ah, IW, IV)
	a = m.M
	IX = aFg
	goto qN
qO:
	aFh = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aFi = m.G23
	aFj = m.G1
	IZ = *(*int32)(unsafe.Add(a, uint32(aFj)+uint32(_consts[131])))
	if aFh != aFi {
		goto qP
	}
	aFk = m.G5
	aFl = m.Env.PyDict_SetItem(m, ah, IZ, aFk)
	a = m.M
	I0 = aFl
qQ:
	I1 = 0
	if I1 <= I0 {
		goto qR
	}
	q0 = 241
	q1 = ah
	q2 = I1
	q3 = bp
	q4 = c6
	goto Y
qP:
	aFm = m.G5
	aFn = m.Env.PyObject_SetItem(m, ah, IZ, aFm)
	a = m.M
	I0 = aFn
	goto qQ
qR:
	aFo = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aFp = m.G23
	aFq = m.G1
	I2 = *(*int32)(unsafe.Add(a, uint32(aFq)+uint32(_consts[132])))
	if aFo != aFp {
		goto qS
	}
	aFr = m.G5
	aFs = m.Env.PyDict_SetItem(m, ah, I2, aFr)
	a = m.M
	I3 = aFs
qT:
	I4 = 0
	if I4 <= I3 {
		goto qU
	}
	q0 = 242
	q1 = ah
	q2 = I4
	q3 = bp
	q4 = c6
	goto Y
qS:
	aFt = m.G5
	aFu = m.Env.PyObject_SetItem(m, ah, I2, aFt)
	a = m.M
	I3 = aFu
	goto qT
qU:
	aFv = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aFw = m.G23
	aFx = m.G1
	I5 = *(*int32)(unsafe.Add(a, uint32(aFx)+uint32(_consts[133])))
	if aFv != aFw {
		goto qV
	}
	aFy = m.G5
	aFz = m.Env.PyDict_SetItem(m, ah, I5, aFy)
	a = m.M
	I6 = aFz
qW:
	wE = 0
	if wE <= I6 {
		goto qX
	}
	q0 = 243
	q1 = ah
	q2 = wE
	q3 = bp
	q4 = c6
	goto Y
qV:
	aFA = m.G5
	aFB = m.Env.PyObject_SetItem(m, ah, I5, aFA)
	a = m.M
	I6 = aFB
	goto qW
qX:
	I7 = 239
	aFC = m.G1
	aFD = *(*int32)(unsafe.Add(a, uint32(aFC)+uint32(_consts[129])))
	g2 = Fn1005(m, c6, aFD, bp, ah)
	a = m.M
	if g2 == 0 {
		zV = I7
		zW = ah
		zX = wE
		zY = bp
		zZ = c6
		goto aD
	}
	aFE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g2)
	a = m.M
	I8 = m.G1
	aFF = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[1])))
	aFG = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[129])))
	aFH = m.Env.PyDict_SetItem(m, aFF, aFG, g2)
	a = m.M
	if !(0 <= aFH) {
		I9 = 0
		y = I7
		z = ah
		A = g2
		B = I9
		C = bp
		D = I9
		E = c6
		goto d
	}
	Ja = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < Ja {
		goto eM
	}
	Jb = Ja + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = Jb
	if Jb != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
eM:
	Jc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < Jc {
		goto eN
	}
	Jd = Jc + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = Jd
	if Jd != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
eN:
	Je = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < Je {
		goto eO
	}
	Jf = Je + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = Jf
	if Jf != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
eO:
	Jg = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < Jg {
		goto eP
	}
	Jh = Jg + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = Jh
	if Jh != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
eP:
	aFI = m.G1
	aFJ = *(*int32)(unsafe.Add(a, uint32(aFI)+uint32(_consts[68])))
	lm = Fn998(m, aFJ)
	a = m.M
	if lm == 0 {
		c = 1
		d = 246
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lm
	bq = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if bq == 0 {
		Ji = 0
		auJ = Ji
		auK = Ji
		auL = lm
		goto cN
	}
	Jj = *(*int32)(unsafe.Add(a, uint32(lm)))
	if 1073741823 < Jj {
		goto eQ
	}
	Jk = Jj + -1
	*(*int32)(unsafe.Add(a, uint32(lm))) = Jk
	if Jk != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, lm)
	a = m.M
eQ:
	Jl = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < Jl {
		goto qY
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = Jl + 1
qY:
	aG = Fn1002(m, bq)
	a = m.M
	if aG == 0 {
		auJ = bq
		auK = 0
		auL = bq
		goto cN
	}
	Jm = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < Jm {
		goto eR
	}
	Jn = Jm + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = Jn
	if Jn != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
eR:
	n3 = 246
	br = Fn1003(m, aG)
	a = m.M
	if br == 0 {
		rn = n3
		ro = aG
		rp = bq
		goto T
	}
	Jo = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[134])))
	aFK = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[57])))
	Jq = 0
	ac = Fn1004(m, br, aG, Jp, Jp, aFK, Jq)
	a = m.M
	if ac == Jq {
		am = n3
		an = aG
		ao = br
		ap = bq
		goto g
	}
	if aG == bq {
		goto qZ
	}
	aFL = m.G1
	aFM = m.Env.PyDict_SetItemString(m, ac, aFL+79663, bq)
	a = m.M
	if aFM < 0 {
		L = n3
		N = aG
		O = ac
		P = br
		Q = bq
		goto e
	}
qZ:
	Jr = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < Jr {
		goto eS
	}
	Js = Jr + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = Js
	if Js != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
eS:
	aFN = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aFO = m.G23
	Jt = m.G1
	Ju = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[135])))
	Jv = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[69])))
	if aFN != aFO {
		goto q0
	}
	aFP = m.Env.PyDict_SetItem(m, ac, Jv, Ju)
	a = m.M
	Jw = aFP
q1:
	Jx = 0
	if Jx <= Jw {
		goto q2
	}
	yC = 248
	yD = aG
	yE = ac
	yF = Jx
	yG = br
	goto aT
q0:
	aFQ = m.Env.PyObject_SetItem(m, ac, Jv, Ju)
	a = m.M
	Jw = aFQ
	goto q1
q2:
	wF = 0
	n4 = m.G1
	aFR = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[136])))
	aFS = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[57])))
	aFT = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[1])))
	aFU = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[137])))
	ln = Fn1000(m, n4+702288, wF, aFR, aFS, aFT, aFU)
	a = m.M
	if ln == wF {
		auI = wF
		goto cO
	}
	aFV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ln)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ln
	Jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Jy
	aFW = m.G1
	aFX = *(*int32)(unsafe.Add(a, uint32(aFW)+uint32(_consts[83])))
	g3 = Fn1001(m, aFX, b+100, -2147483647)
	a = m.M
	Jz = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < Jz {
		goto eT
	}
	JA = Jz + -1
	*(*int32)(unsafe.Add(a, uint32(ln))) = JA
	if JA != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, ln)
	a = m.M
eT:
	if g3 == 0 {
		auI = Jy
		goto cO
	}
	aFY = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aFZ = m.G23
	aF0 = m.G1
	JB = *(*int32)(unsafe.Add(a, uint32(aF0)+uint32(_consts[138])))
	if aFY != aFZ {
		goto q3
	}
	aF1 = m.Env.PyDict_SetItem(m, ac, JB, g3)
	a = m.M
	JC = aF1
q4:
	if 0 <= JC {
		goto q5
	}
	sy = 0
	f = 250
	e = aG
	g = ac
	h = sy
	i = sy
	j = br
	k = sy
	l = sy
	n = g3
	goto b
q3:
	aF2 = m.Env.PyObject_SetItem(m, ac, JB, g3)
	a = m.M
	JC = aF2
	goto q4
q5:
	JD = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < JD {
		goto eU
	}
	JE = JD + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = JE
	if JE != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
eU:
	wG = 0
	n5 = m.G1
	aF3 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[139])))
	aF4 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[57])))
	aF5 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[1])))
	aF6 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[140])))
	lo = Fn1000(m, n5+702304, wG, aF3, aF4, aF5, aF6)
	a = m.M
	if lo == wG {
		auH = wG
		goto cP
	}
	aF7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lo
	JF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = JF
	aF8 = m.G1
	aF9 = *(*int32)(unsafe.Add(a, uint32(aF8)+uint32(_consts[83])))
	g4 = Fn1001(m, aF9, b+100, -2147483647)
	a = m.M
	JG = *(*int32)(unsafe.Add(a, uint32(lo)))
	if 1073741823 < JG {
		goto eV
	}
	JH = JG + -1
	*(*int32)(unsafe.Add(a, uint32(lo))) = JH
	if JH != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, lo)
	a = m.M
eV:
	if g4 == 0 {
		auH = JF
		goto cP
	}
	aGa = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aGb = m.G23
	aGc = m.G1
	JI = *(*int32)(unsafe.Add(a, uint32(aGc)+uint32(_consts[141])))
	if aGa != aGb {
		goto q6
	}
	aGd = m.Env.PyDict_SetItem(m, ac, JI, g4)
	a = m.M
	JJ = aGd
q7:
	if 0 <= JJ {
		goto q8
	}
	sz = 0
	f = 256
	e = aG
	g = ac
	h = sz
	i = sz
	j = br
	k = sz
	l = sz
	n = g4
	goto b
q6:
	aGe = m.Env.PyObject_SetItem(m, ac, JI, g4)
	a = m.M
	JJ = aGe
	goto q7
q8:
	JK = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < JK {
		goto eW
	}
	JL = JK + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = JL
	if JL != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
eW:
	wH = 0
	n6 = m.G1
	aGf = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[142])))
	aGg = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[57])))
	aGh = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[1])))
	aGi = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[143])))
	lp = Fn1000(m, n6+702320, wH, aGf, aGg, aGh, aGi)
	a = m.M
	if lp == wH {
		auG = wH
		goto cQ
	}
	aGj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lp
	JM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = JM
	aGk = m.G1
	aGl = *(*int32)(unsafe.Add(a, uint32(aGk)+uint32(_consts[83])))
	g5 = Fn1001(m, aGl, b+100, -2147483647)
	a = m.M
	JN = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < JN {
		goto eX
	}
	JO = JN + -1
	*(*int32)(unsafe.Add(a, uint32(lp))) = JO
	if JO != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, lp)
	a = m.M
eX:
	if g5 == 0 {
		auG = JM
		goto cQ
	}
	aGm = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aGn = m.G23
	aGo = m.G1
	JP = *(*int32)(unsafe.Add(a, uint32(aGo)+uint32(_consts[144])))
	if aGm != aGn {
		goto q9
	}
	aGp = m.Env.PyDict_SetItem(m, ac, JP, g5)
	a = m.M
	JQ = aGp
ra:
	if 0 <= JQ {
		goto rb
	}
	sA = 0
	f = 266
	e = aG
	g = ac
	h = sA
	i = sA
	j = br
	k = sA
	l = sA
	n = g5
	goto b
q9:
	aGq = m.Env.PyObject_SetItem(m, ac, JP, g5)
	a = m.M
	JQ = aGq
	goto ra
rb:
	JR = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < JR {
		goto eY
	}
	JS = JR + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = JS
	if JS != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
eY:
	aGr = m.G1
	aGs = *(*int32)(unsafe.Add(a, uint32(aGr)+uint32(_consts[134])))
	g6 = Fn1005(m, br, aGs, aG, ac)
	a = m.M
	if g6 == 0 {
		vc = n3
		vd = aG
		ve = ac
		vf = br
		goto am
	}
	aGt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g6)
	a = m.M
	JT = m.G1
	aGu = *(*int32)(unsafe.Add(a, uint32(JT)+uint32(_consts[1])))
	aGv = *(*int32)(unsafe.Add(a, uint32(JT)+uint32(_consts[134])))
	aGw = m.Env.PyDict_SetItem(m, aGu, aGv, g6)
	a = m.M
	if !(0 <= aGw) {
		sB = 0
		f = n3
		e = aG
		g = ac
		h = sB
		i = sB
		j = br
		k = sB
		l = sB
		n = g6
		goto b
	}
	JU = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < JU {
		goto eZ
	}
	JV = JU + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = JV
	if JV != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
eZ:
	JW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < JW {
		goto e0
	}
	JX = JW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = JX
	if JX != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
e0:
	JY = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < JY {
		goto e1
	}
	JZ = JY + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = JZ
	if JZ != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
e1:
	J0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < J0 {
		goto e2
	}
	J1 = J0 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = J1
	if J1 != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
e2:
	aGx = m.G1
	aGy = *(*int32)(unsafe.Add(a, uint32(aGx)+uint32(_consts[134])))
	lq = Fn998(m, aGy)
	a = m.M
	if lq == 0 {
		c = 1
		d = 273
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lq
	wI = 0
	J2 = 273
	b2 = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if b2 == wI {
		rk = J2
		rl = lq
		rm = wI
		goto U
	}
	J3 = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < J3 {
		goto e3
	}
	J4 = J3 + -1
	*(*int32)(unsafe.Add(a, uint32(lq))) = J4
	if J4 != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, lq)
	a = m.M
e3:
	J5 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < J5 {
		goto rc
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = J5 + 1
rc:
	a1 = Fn1002(m, b2)
	a = m.M
	if a1 == 0 {
		nq = J2
		ke = b2
		nr = wI
		goto O
	}
	J6 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < J6 {
		goto e4
	}
	J7 = J6 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = J7
	if J7 != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
e4:
	cN = Fn1003(m, a1)
	a = m.M
	if cN == 0 {
		fg = 273
		fh = a1
		fi = b2
		goto A
	}
	sC = 273
	J8 = m.G1
	J9 = *(*int32)(unsafe.Add(a, uint32(J8)+uint32(_consts[145])))
	aGz = *(*int32)(unsafe.Add(a, uint32(J8)+uint32(_consts[57])))
	Ka = 0
	ar = Fn1004(m, cN, a1, J9, J9, aGz, Ka)
	a = m.M
	if ar == Ka {
		rf = sC
		rg = cN
		rh = a1
		ri = b2
		goto V
	}
	if a1 == b2 {
		goto rd
	}
	aGA = m.G1
	aGB = m.Env.PyDict_SetItemString(m, ar, aGA+79663, b2)
	a = m.M
	if aGB < 0 {
		L = sC
		N = cN
		O = a1
		P = b2
		Q = ar
		goto e
	}
rd:
	Kb = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < Kb {
		goto e5
	}
	Kc = Kb + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = Kc
	if Kc != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
e5:
	aGC = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	aGD = m.G23
	Kd = m.G1
	Ke = *(*int32)(unsafe.Add(a, uint32(Kd)+uint32(_consts[146])))
	Kf = *(*int32)(unsafe.Add(a, uint32(Kd)+uint32(_consts[69])))
	if aGC != aGD {
		goto re
	}
	aGE = m.Env.PyDict_SetItem(m, ar, Kf, Ke)
	a = m.M
	Kg = aGE
rf:
	Kh = 0
	if Kh <= Kg {
		goto rg
	}
	j1 = 275
	j2 = cN
	j3 = a1
	j4 = Kh
	j5 = ar
	goto I
re:
	aGF = m.Env.PyObject_SetItem(m, ar, Kf, Ke)
	a = m.M
	Kg = aGF
	goto rf
rg:
	Ki = 0
	n7 = m.G1
	aGG = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[147])))
	aGH = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[57])))
	aGI = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[1])))
	aGJ = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[148])))
	fv = Fn1000(m, n7+702336, Ki, aGG, aGH, aGI, aGJ)
	a = m.M
	if fv == 0 {
		L = 277
		N = cN
		O = a1
		P = Ki
		Q = ar
		goto e
	}
	aGK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fv)
	a = m.M
	aGL = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	aGM = m.G23
	aGN = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(aGN)+uint32(_consts[77])))
	if aGL != aGM {
		goto rh
	}
	aGO = m.Env.PyDict_SetItem(m, ar, Kj, fv)
	a = m.M
	Kk = aGO
ri:
	if 0 <= Kk {
		goto rj
	}
	sD = 0
	f = 277
	e = cN
	g = a1
	h = sD
	i = sD
	j = fv
	k = sD
	l = sD
	n = ar
	goto b
rh:
	aGP = m.Env.PyObject_SetItem(m, ar, Kj, fv)
	a = m.M
	Kk = aGP
	goto ri
rj:
	Kl = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < Kl {
		goto e6
	}
	Km = Kl + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = Km
	if Km != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
e6:
	wJ = 0
	n8 = m.G1
	aGQ = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[149])))
	aGR = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[57])))
	aGS = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[1])))
	aGT = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[150])))
	lr = Fn1000(m, n8+702352, wJ, aGQ, aGR, aGS, aGT)
	a = m.M
	if lr == wJ {
		auD = wJ
		goto cR
	}
	aGU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lr
	Kn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Kn
	aGV = m.G1
	aGW = *(*int32)(unsafe.Add(a, uint32(aGV)+uint32(_consts[83])))
	g7 = Fn1001(m, aGW, b+100, -2147483647)
	a = m.M
	Ko = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < Ko {
		goto e7
	}
	Kp = Ko + -1
	*(*int32)(unsafe.Add(a, uint32(lr))) = Kp
	if Kp != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, lr)
	a = m.M
e7:
	if g7 == 0 {
		auD = Kn
		goto cR
	}
	aGX = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	aGY = m.G23
	aGZ = m.G1
	Kq = *(*int32)(unsafe.Add(a, uint32(aGZ)+uint32(_consts[84])))
	if aGX != aGY {
		goto rk
	}
	aG0 = m.Env.PyDict_SetItem(m, ar, Kq, g7)
	a = m.M
	Kr = aG0
rl:
	if 0 <= Kr {
		goto rm
	}
	sE = 0
	f = 280
	e = cN
	g = a1
	h = sE
	i = sE
	j = g7
	k = sE
	l = sE
	n = ar
	goto b
rk:
	aG1 = m.Env.PyObject_SetItem(m, ar, Kq, g7)
	a = m.M
	Kr = aG1
	goto rl
rm:
	Ks = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < Ks {
		goto e8
	}
	Kt = Ks + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = Kt
	if Kt != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
e8:
	aG2 = m.G1
	aG3 = *(*int32)(unsafe.Add(a, uint32(aG2)+uint32(_consts[145])))
	g8 = Fn1005(m, cN, aG3, a1, ar)
	a = m.M
	if g8 == 0 {
		u8 = sC
		u9 = cN
		va = a1
		vb = ar
		goto an
	}
	aG4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g8)
	a = m.M
	Ku = m.G1
	aG5 = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[1])))
	aG6 = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[145])))
	aG7 = m.Env.PyDict_SetItem(m, aG5, aG6, g8)
	a = m.M
	if !(0 <= aG7) {
		sF = 0
		f = sC
		e = cN
		g = a1
		h = sF
		i = sF
		j = g8
		k = sF
		l = sF
		n = ar
		goto b
	}
	Kv = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < Kv {
		goto e9
	}
	Kw = Kv + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = Kw
	if Kw != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
e9:
	Kx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < Kx {
		goto fa
	}
	Ky = Kx + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = Ky
	if Ky != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
fa:
	Kz = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < Kz {
		goto fb
	}
	KA = Kz + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = KA
	if KA != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
fb:
	KB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < KB {
		goto fc
	}
	KC = KB + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = KC
	if KC != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
fc:
	aG8 = m.G1
	aG9 = *(*int32)(unsafe.Add(a, uint32(aG8)+uint32(_consts[111])))
	ls = Fn998(m, aG9)
	a = m.M
	if ls == 0 {
		c = 1
		d = 285
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ls
	b3 = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if b3 == 0 {
		kc = 285
		kd = ls
		goto G
	}
	KD = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < KD {
		goto fd
	}
	KE = KD + -1
	*(*int32)(unsafe.Add(a, uint32(ls))) = KE
	if KE != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, ls)
	a = m.M
fd:
	KF = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < KF {
		goto rn
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = KF + 1
rn:
	sG = 285
	az = Fn1002(m, b3)
	a = m.M
	if az == 0 {
		qZ = sG
		np = b3
		goto Z
	}
	KG = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < KG {
		goto fe
	}
	KH = KG + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = KH
	if KH != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
fe:
	aN = Fn1003(m, az)
	a = m.M
	if aN == 0 {
		gf = sG
		gg = b3
		gh = az
		goto D
	}
	KI = m.G1
	KJ = *(*int32)(unsafe.Add(a, uint32(KI)+uint32(_consts[151])))
	aHa = *(*int32)(unsafe.Add(a, uint32(KI)+uint32(_consts[57])))
	KK = 0
	R = Fn1004(m, aN, az, KJ, KJ, aHa, KK)
	a = m.M
	if R == KK {
		rb = sG
		rc = b3
		rd = aN
		re = az
		goto W
	}
	if az == b3 {
		goto ro
	}
	aHb = m.G1
	aHc = m.Env.PyDict_SetItemString(m, R, aHb+79663, b3)
	a = m.M
	if aHc < 0 {
		eD = sG
		eE = b3
		eF = aN
		eG = R
		eH = az
		goto w
	}
ro:
	KL = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < KL {
		goto ff
	}
	KM = KL + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = KM
	if KM != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ff:
	aHd = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aHe = m.G23
	KN = m.G1
	KO = *(*int32)(unsafe.Add(a, uint32(KN)+uint32(_consts[152])))
	KP = *(*int32)(unsafe.Add(a, uint32(KN)+uint32(_consts[69])))
	if aHd != aHe {
		goto rp
	}
	aHf = m.Env.PyDict_SetItem(m, R, KP, KO)
	a = m.M
	KQ = aHf
rq:
	KR = 0
	if KR <= KQ {
		goto rr
	}
	dn = 287
	do = aN
	dp = KR
	dq = R
	dr = az
	goto p
rp:
	aHg = m.Env.PyObject_SetItem(m, R, KP, KO)
	a = m.M
	KQ = aHg
	goto rq
rr:
	KS = 0
	n9 = m.G1
	aHh = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[153])))
	aHi = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[57])))
	aHj = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[1])))
	aHk = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[154])))
	fw = Fn1000(m, n9+702368, KS, aHh, aHi, aHj, aHk)
	a = m.M
	if fw == 0 {
		dn = 289
		do = aN
		dp = KS
		dq = R
		dr = az
		goto p
	}
	aHl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fw)
	a = m.M
	aHm = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aHn = m.G23
	aHo = m.G1
	KT = *(*int32)(unsafe.Add(a, uint32(aHo)+uint32(_consts[77])))
	if aHm != aHn {
		goto rs
	}
	aHp = m.Env.PyDict_SetItem(m, R, KT, fw)
	a = m.M
	KU = aHp
rt:
	KV = 0
	if KV <= KU {
		goto ru
	}
	cG = 289
	cH = fw
	cI = aN
	cJ = R
	cK = KV
	cL = az
	goto m
rs:
	aHq = m.Env.PyObject_SetItem(m, R, KT, fw)
	a = m.M
	KU = aHq
	goto rt
ru:
	KW = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < KW {
		goto fg
	}
	KX = KW + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = KX
	if KX != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
fg:
	KY = 0
	oa = m.G1
	aHr = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[155])))
	aHs = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[57])))
	aHt = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[1])))
	aHu = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[156])))
	fx = Fn1000(m, oa+702384, KY, aHr, aHs, aHt, aHu)
	a = m.M
	if fx == 0 {
		dn = 296
		do = aN
		dp = KY
		dq = R
		dr = az
		goto p
	}
	aHv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fx)
	a = m.M
	aHw = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aHx = m.G23
	aHy = m.G1
	KZ = *(*int32)(unsafe.Add(a, uint32(aHy)+uint32(_consts[157])))
	if aHw != aHx {
		goto rv
	}
	aHz = m.Env.PyDict_SetItem(m, R, KZ, fx)
	a = m.M
	K0 = aHz
rw:
	K1 = 0
	if K1 <= K0 {
		goto rx
	}
	cG = 296
	cH = fx
	cI = aN
	cJ = R
	cK = K1
	cL = az
	goto m
rv:
	aHA = m.Env.PyObject_SetItem(m, R, KZ, fx)
	a = m.M
	K0 = aHA
	goto rw
rx:
	K2 = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < K2 {
		goto fh
	}
	K3 = K2 + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = K3
	if K3 != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
fh:
	ob = m.G1
	K4 = 0
	aHB = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[158])))
	aHC = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[57])))
	aHD = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[1])))
	aHE = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[159])))
	lt = Fn1000(m, ob+702400, K4, aHB, aHC, aHD, aHE)
	a = m.M
	if lt == K4 {
		goto cS
	}
	aHF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lt
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aHG = m.G1
	aHH = *(*int32)(unsafe.Add(a, uint32(aHG)+uint32(_consts[83])))
	g9 = Fn1001(m, aHH, b+100, -2147483647)
	a = m.M
	K5 = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < K5 {
		goto fi
	}
	K6 = K5 + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = K6
	if K6 != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
fi:
	if g9 == 0 {
		goto cS
	}
	aHI = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aHJ = m.G23
	aHK = m.G1
	K7 = *(*int32)(unsafe.Add(a, uint32(aHK)+uint32(_consts[138])))
	if aHI != aHJ {
		goto ry
	}
	aHL = m.Env.PyDict_SetItem(m, R, K7, g9)
	a = m.M
	K8 = aHL
rz:
	K9 = 0
	if K9 <= K8 {
		goto rA
	}
	cG = 303
	cH = g9
	cI = aN
	cJ = R
	cK = K9
	cL = az
	goto m
ry:
	aHM = m.Env.PyObject_SetItem(m, R, K7, g9)
	a = m.M
	K8 = aHM
	goto rz
rA:
	La = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < La {
		goto fj
	}
	Lb = La + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = Lb
	if Lb != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
fj:
	oc = m.G1
	Lc = 0
	aHN = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[160])))
	aHO = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[57])))
	aHP = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[1])))
	aHQ = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[161])))
	lu = Fn1000(m, oc+702416, Lc, aHN, aHO, aHP, aHQ)
	a = m.M
	if lu == Lc {
		goto cT
	}
	aHR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lu
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aHS = m.G1
	aHT = *(*int32)(unsafe.Add(a, uint32(aHS)+uint32(_consts[83])))
	ha = Fn1001(m, aHT, b+100, -2147483647)
	a = m.M
	Ld = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < Ld {
		goto fk
	}
	Le = Ld + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = Le
	if Le != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
fk:
	if ha == 0 {
		goto cT
	}
	aHU = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aHV = m.G23
	aHW = m.G1
	Lf = *(*int32)(unsafe.Add(a, uint32(aHW)+uint32(_consts[94])))
	if aHU != aHV {
		goto rB
	}
	aHX = m.Env.PyDict_SetItem(m, R, Lf, ha)
	a = m.M
	Lg = aHX
rC:
	Lh = 0
	if Lh <= Lg {
		goto rD
	}
	cG = 307
	cH = ha
	cI = aN
	cJ = R
	cK = Lh
	cL = az
	goto m
rB:
	aHY = m.Env.PyObject_SetItem(m, R, Lf, ha)
	a = m.M
	Lg = aHY
	goto rC
rD:
	Li = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < Li {
		goto fl
	}
	Lj = Li + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = Lj
	if Lj != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
fl:
	aHZ = m.G1
	aH0 = *(*int32)(unsafe.Add(a, uint32(aHZ)+uint32(_consts[151])))
	hb = Fn1005(m, aN, aH0, az, R)
	a = m.M
	if hb == 0 {
		dn = 285
		do = aN
		dp = 0
		dq = R
		dr = az
		goto p
	}
	aH1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hb)
	a = m.M
	Lk = 0
	Ll = m.G1
	aH2 = *(*int32)(unsafe.Add(a, uint32(Ll)+uint32(_consts[1])))
	aH3 = *(*int32)(unsafe.Add(a, uint32(Ll)+uint32(_consts[151])))
	aH4 = m.Env.PyDict_SetItem(m, aH2, aH3, hb)
	a = m.M
	if !(Lk <= aH4) {
		cG = 285
		cH = hb
		cI = aN
		cJ = R
		cK = Lk
		cL = az
		goto m
	}
	Lm = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < Lm {
		goto fm
	}
	Ln = Lm + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = Ln
	if Ln != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
fm:
	Lo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < Lo {
		goto fn
	}
	Lp = Lo + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = Lp
	if Lp != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
fn:
	Lq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < Lq {
		goto fo
	}
	Lr = Lq + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = Lr
	if Lr != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
fo:
	Ls = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < Ls {
		goto fp
	}
	Lt = Ls + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = Lt
	if Lt != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
fp:
	aH5 = m.G1
	aH6 = *(*int32)(unsafe.Add(a, uint32(aH5)+uint32(_consts[68])))
	lv = Fn998(m, aH6)
	a = m.M
	if lv == 0 {
		c = 1
		d = 311
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lv
	bs = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if bs == 0 {
		Lu = 0
		auy = Lu
		auz = lv
		auA = Lu
		goto cU
	}
	Lv = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < Lv {
		goto fq
	}
	Lw = Lv + -1
	*(*int32)(unsafe.Add(a, uint32(lv))) = Lw
	if Lw != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, lv)
	a = m.M
fq:
	Lx = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < Lx {
		goto rE
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = Lx + 1
rE:
	as = Fn1002(m, bs)
	a = m.M
	if as == 0 {
		auy = bs
		auz = bs
		auA = 0
		goto cU
	}
	Ly = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < Ly {
		goto fr
	}
	Lz = Ly + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = Lz
	if Lz != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
fr:
	LA = 311
	aH = Fn1003(m, as)
	a = m.M
	if aH == 0 {
		fg = LA
		fh = bs
		fi = as
		goto A
	}
	LB = m.G1
	LC = *(*int32)(unsafe.Add(a, uint32(LB)+uint32(_consts[162])))
	aH7 = *(*int32)(unsafe.Add(a, uint32(LB)+uint32(_consts[57])))
	LD = 0
	T = Fn1004(m, aH, as, LC, LC, aH7, LD)
	a = m.M
	if T == LD {
		fc = LA
		fd = bs
		fe = as
		ff = aH
		goto B
	}
	if as == bs {
		goto rF
	}
	LE = 0
	aH8 = m.G1
	aH9 = m.Env.PyDict_SetItemString(m, T, aH8+79663, bs)
	a = m.M
	if !(LE <= aH9) {
		cG = 311
		cH = T
		cI = bs
		cJ = as
		cK = LE
		cL = aH
		goto m
	}
rF:
	LF = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < LF {
		goto fs
	}
	LG = LF + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = LG
	if LG != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
fs:
	aIa = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aIb = m.G23
	LH = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(LH)+uint32(_consts[163])))
	LJ = *(*int32)(unsafe.Add(a, uint32(LH)+uint32(_consts[69])))
	if aIa != aIb {
		goto rG
	}
	aIc = m.Env.PyDict_SetItem(m, T, LJ, LI)
	a = m.M
	LK = aIc
rH:
	LL = 0
	if LL <= LK {
		goto rI
	}
	q5 = 313
	q6 = T
	q7 = 0
	q8 = as
	q9 = LL
	ra = aH
	goto X
rG:
	aId = m.Env.PyObject_SetItem(m, T, LJ, LI)
	a = m.M
	LK = aId
	goto rH
rI:
	wK = 315
	od = m.G1
	LM = 0
	aIe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[164])))
	aIf = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[57])))
	aIg = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[1])))
	aIh = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[165])))
	lw = Fn1000(m, od+702432, LM, aIe, aIf, aIg, aIh)
	a = m.M
	if lw == LM {
		am = wK
		an = T
		ao = as
		ap = aH
		goto g
	}
	aIi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lw
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aIj = m.G1
	aIk = *(*int32)(unsafe.Add(a, uint32(aIj)+uint32(_consts[83])))
	hc = Fn1001(m, aIk, b+100, -2147483647)
	a = m.M
	LN = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < LN {
		goto ft
	}
	LO = LN + -1
	*(*int32)(unsafe.Add(a, uint32(lw))) = LO
	if LO != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, lw)
	a = m.M
ft:
	if hc == 0 {
		am = wK
		an = T
		ao = as
		ap = aH
		goto g
	}
	aIl = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aIm = m.G23
	aIn = m.G1
	LP = *(*int32)(unsafe.Add(a, uint32(aIn)+uint32(_consts[166])))
	if aIl != aIm {
		goto rJ
	}
	aIo = m.Env.PyDict_SetItem(m, T, LP, hc)
	a = m.M
	LQ = aIo
rK:
	if 0 <= LQ {
		goto rL
	}
	LR = 0
	y = wK
	z = T
	A = hc
	B = LR
	C = as
	D = LR
	E = aH
	goto d
rJ:
	aIp = m.Env.PyObject_SetItem(m, T, LP, hc)
	a = m.M
	LQ = aIp
	goto rK
rL:
	LS = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < LS {
		goto fu
	}
	LT = LS + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = LT
	if LT != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
fu:
	wL = 319
	oe = m.G1
	LU = 0
	aIq = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[167])))
	aIr = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[57])))
	aIs = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[1])))
	aIt = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[168])))
	lx = Fn1000(m, oe+702448, LU, aIq, aIr, aIs, aIt)
	a = m.M
	if lx == LU {
		am = wL
		an = T
		ao = as
		ap = aH
		goto g
	}
	aIu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lx
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aIv = m.G1
	aIw = *(*int32)(unsafe.Add(a, uint32(aIv)+uint32(_consts[83])))
	hd = Fn1001(m, aIw, b+100, -2147483647)
	a = m.M
	LV = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < LV {
		goto fv
	}
	LW = LV + -1
	*(*int32)(unsafe.Add(a, uint32(lx))) = LW
	if LW != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, lx)
	a = m.M
fv:
	if hd == 0 {
		am = wL
		an = T
		ao = as
		ap = aH
		goto g
	}
	aIx = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aIy = m.G23
	aIz = m.G1
	LX = *(*int32)(unsafe.Add(a, uint32(aIz)+uint32(_consts[169])))
	if aIx != aIy {
		goto rM
	}
	aIA = m.Env.PyDict_SetItem(m, T, LX, hd)
	a = m.M
	LY = aIA
rN:
	if 0 <= LY {
		goto rO
	}
	LZ = 0
	y = wL
	z = T
	A = hd
	B = LZ
	C = as
	D = LZ
	E = aH
	goto d
rM:
	aIB = m.Env.PyObject_SetItem(m, T, LX, hd)
	a = m.M
	LY = aIB
	goto rN
rO:
	L0 = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < L0 {
		goto fw
	}
	L3 = L0 + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = L3
	if L3 != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
fw:
	wM = 324
	of = m.G1
	L5 = 0
	aIC = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[170])))
	aID = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[57])))
	aIE = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[1])))
	aIF = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[171])))
	ly = Fn1000(m, of+702464, L5, aIC, aID, aIE, aIF)
	a = m.M
	if ly == L5 {
		am = wM
		an = T
		ao = as
		ap = aH
		goto g
	}
	aIG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ly)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ly
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aIH = m.G1
	aII = *(*int32)(unsafe.Add(a, uint32(aIH)+uint32(_consts[83])))
	he = Fn1001(m, aII, b+100, -2147483647)
	a = m.M
	L7 = *(*int32)(unsafe.Add(a, uint32(ly)))
	if 1073741823 < L7 {
		goto fx
	}
	Ma = L7 + -1
	*(*int32)(unsafe.Add(a, uint32(ly))) = Ma
	if Ma != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, ly)
	a = m.M
fx:
	if he == 0 {
		am = wM
		an = T
		ao = as
		ap = aH
		goto g
	}
	aIJ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aIK = m.G23
	aIL = m.G1
	Mb = *(*int32)(unsafe.Add(a, uint32(aIL)+uint32(_consts[172])))
	if aIJ != aIK {
		goto rP
	}
	aIM = m.Env.PyDict_SetItem(m, T, Mb, he)
	a = m.M
	Mc = aIM
rQ:
	if 0 <= Mc {
		goto rR
	}
	Md = 0
	y = wM
	z = T
	A = he
	B = Md
	C = as
	D = Md
	E = aH
	goto d
rP:
	aIN = m.Env.PyObject_SetItem(m, T, Mb, he)
	a = m.M
	Mc = aIN
	goto rQ
rR:
	Me = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < Me {
		goto fy
	}
	Mf = Me + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = Mf
	if Mf != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
fy:
	Mg = 311
	aIO = m.G1
	aIP = *(*int32)(unsafe.Add(a, uint32(aIO)+uint32(_consts[162])))
	hf = Fn1005(m, aH, aIP, as, T)
	a = m.M
	if hf == 0 {
		zv = Mg
		zw = T
		zx = as
		zy = aH
		goto aH
	}
	aIQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hf)
	a = m.M
	Mh = m.G1
	aIR = *(*int32)(unsafe.Add(a, uint32(Mh)+uint32(_consts[1])))
	aIS = *(*int32)(unsafe.Add(a, uint32(Mh)+uint32(_consts[162])))
	aIT = m.Env.PyDict_SetItem(m, aIR, aIS, hf)
	a = m.M
	if !(0 <= aIT) {
		Mi = 0
		y = Mg
		z = T
		A = hf
		B = Mi
		C = as
		D = Mi
		E = aH
		goto d
	}
	Mj = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < Mj {
		goto fz
	}
	Mk = Mj + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = Mk
	if Mk != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
fz:
	Ml = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < Ml {
		goto fA
	}
	Mm = Ml + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = Mm
	if Mm != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
fA:
	Mn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < Mn {
		goto fB
	}
	Mo = Mn + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = Mo
	if Mo != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
fB:
	Mp = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < Mp {
		goto fC
	}
	Mq = Mp + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = Mq
	if Mq != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
fC:
	aIU = m.G1
	aIV = *(*int32)(unsafe.Add(a, uint32(aIU)+uint32(_consts[68])))
	lz = Fn998(m, aIV)
	a = m.M
	if lz == 0 {
		c = 1
		d = 330
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lz
	bt = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if bt == 0 {
		Mr = 0
		auu = Mr
		auv = Mr
		auw = lz
		goto cV
	}
	Ms = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < Ms {
		goto fD
	}
	Mt = Ms + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = Mt
	if Mt != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
fD:
	Mu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < Mu {
		goto rS
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = Mu + 1
rS:
	aI = Fn1002(m, bt)
	a = m.M
	if aI == 0 {
		auu = bt
		auv = 0
		auw = bt
		goto cV
	}
	Mv = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < Mv {
		goto fE
	}
	Mw = Mv + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = Mw
	if Mw != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
fE:
	og = 330
	bu = Fn1003(m, aI)
	a = m.M
	if bu == 0 {
		gf = og
		gg = aI
		gh = bt
		goto D
	}
	Mx = m.G1
	My = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[173])))
	aIW = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[57])))
	Mz = 0
	ad = Fn1004(m, bu, aI, My, My, aIW, Mz)
	a = m.M
	if ad == Mz {
		am = og
		an = aI
		ao = bu
		ap = bt
		goto g
	}
	if aI == bt {
		goto rT
	}
	aIX = m.G1
	aIY = m.Env.PyDict_SetItemString(m, ad, aIX+79663, bt)
	a = m.M
	if aIY < 0 {
		L = og
		N = aI
		O = ad
		P = bu
		Q = bt
		goto e
	}
rT:
	MA = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < MA {
		goto fF
	}
	MB = MA + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = MB
	if MB != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
fF:
	aIZ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aI0 = m.G23
	MC = m.G1
	MD = *(*int32)(unsafe.Add(a, uint32(MC)+uint32(_consts[174])))
	ME = *(*int32)(unsafe.Add(a, uint32(MC)+uint32(_consts[69])))
	if aIZ != aI0 {
		goto rU
	}
	aI1 = m.Env.PyDict_SetItem(m, ad, ME, MD)
	a = m.M
	MF = aI1
rV:
	MG = 0
	if MG <= MF {
		goto rW
	}
	gi = 332
	gj = aI
	gk = ad
	gl = 0
	gm = bu
	gn = MG
	goto F
rU:
	aI2 = m.Env.PyObject_SetItem(m, ad, ME, MD)
	a = m.M
	MF = aI2
	goto rV
rW:
	wN = 0
	oh = m.G1
	aI3 = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[175])))
	aI4 = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[57])))
	aI5 = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[1])))
	aI6 = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[176])))
	lA = Fn1000(m, oh+702480, wN, aI3, aI4, aI5, aI6)
	a = m.M
	if lA == wN {
		aut = wN
		goto cW
	}
	aI7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lA
	MH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = MH
	aI8 = m.G1
	aI9 = *(*int32)(unsafe.Add(a, uint32(aI8)+uint32(_consts[83])))
	hg = Fn1001(m, aI9, b+100, -2147483647)
	a = m.M
	MI = *(*int32)(unsafe.Add(a, uint32(lA)))
	if 1073741823 < MI {
		goto fG
	}
	MJ = MI + -1
	*(*int32)(unsafe.Add(a, uint32(lA))) = MJ
	if MJ != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, lA)
	a = m.M
fG:
	if hg == 0 {
		aut = MH
		goto cW
	}
	aJa = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aJb = m.G23
	aJc = m.G1
	MK = *(*int32)(unsafe.Add(a, uint32(aJc)+uint32(_consts[177])))
	if aJa != aJb {
		goto rX
	}
	aJd = m.Env.PyDict_SetItem(m, ad, MK, hg)
	a = m.M
	ML = aJd
rY:
	if 0 <= ML {
		goto rZ
	}
	sH = 0
	f = 334
	e = aI
	g = ad
	h = sH
	i = sH
	j = bu
	k = sH
	l = sH
	n = hg
	goto b
rX:
	aJe = m.Env.PyObject_SetItem(m, ad, MK, hg)
	a = m.M
	ML = aJe
	goto rY
rZ:
	MM = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < MM {
		goto fH
	}
	MN = MM + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = MN
	if MN != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
fH:
	wO = 0
	oi = m.G1
	aJf = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[178])))
	aJg = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[57])))
	aJh = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[1])))
	aJi = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[179])))
	lB = Fn1000(m, oi+702496, wO, aJf, aJg, aJh, aJi)
	a = m.M
	if lB == wO {
		aus = wO
		goto cX
	}
	aJj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lB
	MO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = MO
	aJk = m.G1
	aJl = *(*int32)(unsafe.Add(a, uint32(aJk)+uint32(_consts[83])))
	hh = Fn1001(m, aJl, b+100, -2147483647)
	a = m.M
	MP = *(*int32)(unsafe.Add(a, uint32(lB)))
	if 1073741823 < MP {
		goto fI
	}
	MQ = MP + -1
	*(*int32)(unsafe.Add(a, uint32(lB))) = MQ
	if MQ != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, lB)
	a = m.M
fI:
	if hh == 0 {
		aus = MO
		goto cX
	}
	aJm = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aJn = m.G23
	aJo = m.G1
	MR = *(*int32)(unsafe.Add(a, uint32(aJo)+uint32(_consts[169])))
	if aJm != aJn {
		goto r0
	}
	aJp = m.Env.PyDict_SetItem(m, ad, MR, hh)
	a = m.M
	MS = aJp
r1:
	if 0 <= MS {
		goto r2
	}
	sI = 0
	f = 339
	e = aI
	g = ad
	h = sI
	i = sI
	j = bu
	k = sI
	l = sI
	n = hh
	goto b
r0:
	aJq = m.Env.PyObject_SetItem(m, ad, MR, hh)
	a = m.M
	MS = aJq
	goto r1
r2:
	MT = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < MT {
		goto fJ
	}
	MU = MT + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = MU
	if MU != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
fJ:
	wP = 0
	oj = m.G1
	aJr = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[180])))
	aJs = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[57])))
	aJt = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[1])))
	aJu = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[181])))
	lC = Fn1000(m, oj+702512, wP, aJr, aJs, aJt, aJu)
	a = m.M
	if lC == wP {
		aur = wP
		goto cY
	}
	aJv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lC
	MV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = MV
	aJw = m.G1
	aJx = *(*int32)(unsafe.Add(a, uint32(aJw)+uint32(_consts[83])))
	hi = Fn1001(m, aJx, b+100, -2147483647)
	a = m.M
	MW = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < MW {
		goto fK
	}
	MX = MW + -1
	*(*int32)(unsafe.Add(a, uint32(lC))) = MX
	if MX != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, lC)
	a = m.M
fK:
	if hi == 0 {
		aur = MV
		goto cY
	}
	aJy = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aJz = m.G23
	aJA = m.G1
	MY = *(*int32)(unsafe.Add(a, uint32(aJA)+uint32(_consts[172])))
	if aJy != aJz {
		goto r3
	}
	aJB = m.Env.PyDict_SetItem(m, ad, MY, hi)
	a = m.M
	MZ = aJB
r4:
	if 0 <= MZ {
		goto r5
	}
	sJ = 0
	f = 347
	e = aI
	g = ad
	h = sJ
	i = sJ
	j = bu
	k = sJ
	l = sJ
	n = hi
	goto b
r3:
	aJC = m.Env.PyObject_SetItem(m, ad, MY, hi)
	a = m.M
	MZ = aJC
	goto r4
r5:
	M0 = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < M0 {
		goto fL
	}
	M1 = M0 + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = M1
	if M1 != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
fL:
	aJD = m.G1
	aJE = *(*int32)(unsafe.Add(a, uint32(aJD)+uint32(_consts[173])))
	hj = Fn1005(m, bu, aJE, aI, ad)
	a = m.M
	if hj == 0 {
		vc = og
		vd = aI
		ve = ad
		vf = bu
		goto am
	}
	aJF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hj)
	a = m.M
	M2 = m.G1
	aJG = *(*int32)(unsafe.Add(a, uint32(M2)+uint32(_consts[1])))
	aJH = *(*int32)(unsafe.Add(a, uint32(M2)+uint32(_consts[173])))
	aJI = m.Env.PyDict_SetItem(m, aJG, aJH, hj)
	a = m.M
	if !(0 <= aJI) {
		sK = 0
		f = og
		e = aI
		g = ad
		h = sK
		i = sK
		j = bu
		k = sK
		l = sK
		n = hj
		goto b
	}
	M3 = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < M3 {
		goto fM
	}
	M4 = M3 + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = M4
	if M4 != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
fM:
	M5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < M5 {
		goto fN
	}
	M6 = M5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = M6
	if M6 != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
fN:
	M7 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < M7 {
		goto fO
	}
	M8 = M7 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = M8
	if M8 != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
fO:
	M9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < M9 {
		goto fP
	}
	Na = M9 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = Na
	if Na != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
fP:
	aJJ = m.G1
	aJK = *(*int32)(unsafe.Add(a, uint32(aJJ)+uint32(_consts[68])))
	lD = Fn998(m, aJK)
	a = m.M
	if lD == 0 {
		c = 1
		d = 355
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lD
	wQ = 0
	Nb = 355
	b4 = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if b4 == wQ {
		rk = Nb
		rl = lD
		rm = wQ
		goto U
	}
	Nc = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < Nc {
		goto fQ
	}
	Nd = Nc + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = Nd
	if Nd != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, lD)
	a = m.M
fQ:
	Ne = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < Ne {
		goto r6
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = Ne + 1
r6:
	a2 = Fn1002(m, b4)
	a = m.M
	if a2 == 0 {
		nq = Nb
		ke = b4
		nr = wQ
		goto O
	}
	Nf = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < Nf {
		goto fR
	}
	Ng = Nf + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = Ng
	if Ng != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
fR:
	cO = Fn1003(m, a2)
	a = m.M
	if cO == 0 {
		fg = 355
		fh = a2
		fi = b4
		goto A
	}
	sL = 355
	Nh = m.G1
	Ni = *(*int32)(unsafe.Add(a, uint32(Nh)+uint32(_consts[182])))
	aJL = *(*int32)(unsafe.Add(a, uint32(Nh)+uint32(_consts[57])))
	Nj = 0
	at = Fn1004(m, cO, a2, Ni, Ni, aJL, Nj)
	a = m.M
	if at == Nj {
		rf = sL
		rg = cO
		rh = a2
		ri = b4
		goto V
	}
	if a2 == b4 {
		goto r7
	}
	aJM = m.G1
	aJN = m.Env.PyDict_SetItemString(m, at, aJM+79663, b4)
	a = m.M
	if aJN < 0 {
		L = sL
		N = cO
		O = a2
		P = b4
		Q = at
		goto e
	}
r7:
	Nk = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < Nk {
		goto fS
	}
	Nl = Nk + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = Nl
	if Nl != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
fS:
	aJO = *(*int32)(unsafe.Add(a, uint32(at)+4))
	aJP = m.G23
	Nm = m.G1
	Nn = *(*int32)(unsafe.Add(a, uint32(Nm)+uint32(_consts[183])))
	No = *(*int32)(unsafe.Add(a, uint32(Nm)+uint32(_consts[69])))
	if aJO != aJP {
		goto r8
	}
	aJQ = m.Env.PyDict_SetItem(m, at, No, Nn)
	a = m.M
	Np = aJQ
r9:
	Nq = 0
	if Nq <= Np {
		goto sa
	}
	j1 = 357
	j2 = cO
	j3 = a2
	j4 = Nq
	j5 = at
	goto I
r8:
	aJR = m.Env.PyObject_SetItem(m, at, No, Nn)
	a = m.M
	Np = aJR
	goto r9
sa:
	wR = 0
	ok = m.G1
	aJS = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[184])))
	aJT = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[57])))
	aJU = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[1])))
	aJV = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[185])))
	lE = Fn1000(m, ok+702528, wR, aJS, aJT, aJU, aJV)
	a = m.M
	if lE == wR {
		auq = wR
		goto cZ
	}
	aJW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lE
	Nr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Nr
	aJX = m.G1
	aJY = *(*int32)(unsafe.Add(a, uint32(aJX)+uint32(_consts[83])))
	hk = Fn1001(m, aJY, b+100, -2147483647)
	a = m.M
	Ns = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < Ns {
		goto fT
	}
	Nt = Ns + -1
	*(*int32)(unsafe.Add(a, uint32(lE))) = Nt
	if Nt != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, lE)
	a = m.M
fT:
	if hk == 0 {
		auq = Nr
		goto cZ
	}
	aJZ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	aJ0 = m.G23
	aJ1 = m.G1
	Nu = *(*int32)(unsafe.Add(a, uint32(aJ1)+uint32(_consts[169])))
	if aJZ != aJ0 {
		goto sb
	}
	aJ2 = m.Env.PyDict_SetItem(m, at, Nu, hk)
	a = m.M
	Nv = aJ2
sc:
	if 0 <= Nv {
		goto sd
	}
	sM = 0
	f = 359
	e = cO
	g = a2
	h = sM
	i = sM
	j = hk
	k = sM
	l = sM
	n = at
	goto b
sb:
	aJ3 = m.Env.PyObject_SetItem(m, at, Nu, hk)
	a = m.M
	Nv = aJ3
	goto sc
sd:
	Nw = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < Nw {
		goto fU
	}
	Nx = Nw + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = Nx
	if Nx != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
fU:
	wS = 0
	ol = m.G1
	aJ4 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[186])))
	aJ5 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[57])))
	aJ6 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[1])))
	aJ7 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[187])))
	lF = Fn1000(m, ol+702544, wS, aJ4, aJ5, aJ6, aJ7)
	a = m.M
	if lF == wS {
		aup = wS
		goto c0
	}
	aJ8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lF
	Ny = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Ny
	aJ9 = m.G1
	aKa = *(*int32)(unsafe.Add(a, uint32(aJ9)+uint32(_consts[83])))
	hl = Fn1001(m, aKa, b+100, -2147483647)
	a = m.M
	Nz = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < Nz {
		goto fV
	}
	NA = Nz + -1
	*(*int32)(unsafe.Add(a, uint32(lF))) = NA
	if NA != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, lF)
	a = m.M
fV:
	if hl == 0 {
		aup = Ny
		goto c0
	}
	aKb = *(*int32)(unsafe.Add(a, uint32(at)+4))
	aKc = m.G23
	aKd = m.G1
	NB = *(*int32)(unsafe.Add(a, uint32(aKd)+uint32(_consts[172])))
	if aKb != aKc {
		goto se
	}
	aKe = m.Env.PyDict_SetItem(m, at, NB, hl)
	a = m.M
	NC = aKe
sf:
	if 0 <= NC {
		goto sg
	}
	sN = 0
	f = 363
	e = cO
	g = a2
	h = sN
	i = sN
	j = hl
	k = sN
	l = sN
	n = at
	goto b
se:
	aKf = m.Env.PyObject_SetItem(m, at, NB, hl)
	a = m.M
	NC = aKf
	goto sf
sg:
	ND = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < ND {
		goto fW
	}
	NE = ND + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = NE
	if NE != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
fW:
	aKg = m.G1
	aKh = *(*int32)(unsafe.Add(a, uint32(aKg)+uint32(_consts[182])))
	hm = Fn1005(m, cO, aKh, a2, at)
	a = m.M
	if hm == 0 {
		u8 = sL
		u9 = cO
		va = a2
		vb = at
		goto an
	}
	aKi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hm)
	a = m.M
	NF = m.G1
	aKj = *(*int32)(unsafe.Add(a, uint32(NF)+uint32(_consts[1])))
	aKk = *(*int32)(unsafe.Add(a, uint32(NF)+uint32(_consts[182])))
	aKl = m.Env.PyDict_SetItem(m, aKj, aKk, hm)
	a = m.M
	if !(0 <= aKl) {
		sO = 0
		f = sL
		e = cO
		g = a2
		h = sO
		i = sO
		j = hm
		k = sO
		l = sO
		n = at
		goto b
	}
	NG = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < NG {
		goto fX
	}
	NH = NG + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = NH
	if NH != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
fX:
	NI = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < NI {
		goto fY
	}
	NJ = NI + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = NJ
	if NJ != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
fY:
	NK = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < NK {
		goto fZ
	}
	NL = NK + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = NL
	if NL != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
fZ:
	NM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < NM {
		goto f0
	}
	NN = NM + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = NN
	if NN != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
f0:
	aKm = m.G1
	aKn = *(*int32)(unsafe.Add(a, uint32(aKm)+uint32(_consts[68])))
	lG = Fn998(m, aKn)
	a = m.M
	if lG == 0 {
		c = 1
		d = 369
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lG
	b5 = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if b5 == 0 {
		kc = 369
		kd = lG
		goto G
	}
	NO = *(*int32)(unsafe.Add(a, uint32(lG)))
	if 1073741823 < NO {
		goto f1
	}
	NP = NO + -1
	*(*int32)(unsafe.Add(a, uint32(lG))) = NP
	if NP != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, lG)
	a = m.M
f1:
	NQ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < NQ {
		goto sh
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = NQ + 1
sh:
	sP = 369
	a3 = Fn1002(m, b5)
	a = m.M
	if a3 == 0 {
		qZ = sP
		np = b5
		goto Z
	}
	NR = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < NR {
		goto f2
	}
	NS = NR + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = NS
	if NS != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
f2:
	cP = Fn1003(m, a3)
	a = m.M
	if cP == 0 {
		gf = sP
		gg = b5
		gh = a3
		goto D
	}
	NT = m.G1
	NU = *(*int32)(unsafe.Add(a, uint32(NT)+uint32(_consts[188])))
	aKo = *(*int32)(unsafe.Add(a, uint32(NT)+uint32(_consts[57])))
	NV = 0
	au = Fn1004(m, cP, a3, NU, NU, aKo, NV)
	a = m.M
	if au == NV {
		rb = sP
		rc = b5
		rd = cP
		re = a3
		goto W
	}
	if a3 == b5 {
		goto si
	}
	aKp = m.G1
	aKq = m.Env.PyDict_SetItemString(m, au, aKp+79663, b5)
	a = m.M
	if aKq < 0 {
		eD = sP
		eE = b5
		eF = cP
		eG = au
		eH = a3
		goto w
	}
si:
	NW = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < NW {
		goto f3
	}
	NX = NW + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = NX
	if NX != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
f3:
	aKr = *(*int32)(unsafe.Add(a, uint32(au)+4))
	aKs = m.G23
	NY = m.G1
	NZ = *(*int32)(unsafe.Add(a, uint32(NY)+uint32(_consts[189])))
	N0 = *(*int32)(unsafe.Add(a, uint32(NY)+uint32(_consts[69])))
	if aKr != aKs {
		goto sj
	}
	aKt = m.Env.PyDict_SetItem(m, au, N0, NZ)
	a = m.M
	N1 = aKt
sk:
	N2 = 0
	if N2 <= N1 {
		goto sl
	}
	dn = 371
	do = cP
	dp = N2
	dq = au
	dr = a3
	goto p
sj:
	aKu = m.Env.PyObject_SetItem(m, au, N0, NZ)
	a = m.M
	N1 = aKu
	goto sk
sl:
	om = m.G1
	N3 = 0
	aKv = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[190])))
	aKw = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[57])))
	aKx = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[1])))
	aKy = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[191])))
	lH = Fn1000(m, om+702560, N3, aKv, aKw, aKx, aKy)
	a = m.M
	if lH == N3 {
		goto c1
	}
	aKz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lH
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aKA = m.G1
	aKB = *(*int32)(unsafe.Add(a, uint32(aKA)+uint32(_consts[83])))
	hn = Fn1001(m, aKB, b+100, -2147483647)
	a = m.M
	N4 = *(*int32)(unsafe.Add(a, uint32(lH)))
	if 1073741823 < N4 {
		goto f4
	}
	N5 = N4 + -1
	*(*int32)(unsafe.Add(a, uint32(lH))) = N5
	if N5 != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, lH)
	a = m.M
f4:
	if hn == 0 {
		goto c1
	}
	aKC = *(*int32)(unsafe.Add(a, uint32(au)+4))
	aKD = m.G23
	aKE = m.G1
	N6 = *(*int32)(unsafe.Add(a, uint32(aKE)+uint32(_consts[169])))
	if aKC != aKD {
		goto sm
	}
	aKF = m.Env.PyDict_SetItem(m, au, N6, hn)
	a = m.M
	N7 = aKF
sn:
	N8 = 0
	if N8 <= N7 {
		goto so
	}
	cG = 373
	cH = hn
	cI = cP
	cJ = au
	cK = N8
	cL = a3
	goto m
sm:
	aKG = m.Env.PyObject_SetItem(m, au, N6, hn)
	a = m.M
	N7 = aKG
	goto sn
so:
	N9 = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < N9 {
		goto f5
	}
	Oa = N9 + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = Oa
	if Oa != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
f5:
	on = m.G1
	Ob = 0
	aKH = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[192])))
	aKI = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[57])))
	aKJ = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[1])))
	aKK = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[193])))
	lI = Fn1000(m, on+702576, Ob, aKH, aKI, aKJ, aKK)
	a = m.M
	if lI == Ob {
		goto c2
	}
	aKL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lI
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aKM = m.G1
	aKN = *(*int32)(unsafe.Add(a, uint32(aKM)+uint32(_consts[83])))
	ho = Fn1001(m, aKN, b+100, -2147483647)
	a = m.M
	Oc = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < Oc {
		goto f6
	}
	Od = Oc + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = Od
	if Od != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
f6:
	if ho == 0 {
		goto c2
	}
	aKO = *(*int32)(unsafe.Add(a, uint32(au)+4))
	aKP = m.G23
	aKQ = m.G1
	Oe = *(*int32)(unsafe.Add(a, uint32(aKQ)+uint32(_consts[172])))
	if aKO != aKP {
		goto sp
	}
	aKR = m.Env.PyDict_SetItem(m, au, Oe, ho)
	a = m.M
	Of = aKR
sq:
	Og = 0
	if Og <= Of {
		goto sr
	}
	cG = 379
	cH = ho
	cI = cP
	cJ = au
	cK = Og
	cL = a3
	goto m
sp:
	aKS = m.Env.PyObject_SetItem(m, au, Oe, ho)
	a = m.M
	Of = aKS
	goto sq
sr:
	Oh = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < Oh {
		goto f7
	}
	Oi = Oh + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = Oi
	if Oi != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
f7:
	aKT = m.G1
	aKU = *(*int32)(unsafe.Add(a, uint32(aKT)+uint32(_consts[188])))
	hp = Fn1005(m, cP, aKU, a3, au)
	a = m.M
	if hp == 0 {
		dn = 369
		do = cP
		dp = 0
		dq = au
		dr = a3
		goto p
	}
	aKV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hp)
	a = m.M
	Oj = 0
	Ok = m.G1
	aKW = *(*int32)(unsafe.Add(a, uint32(Ok)+uint32(_consts[1])))
	aKX = *(*int32)(unsafe.Add(a, uint32(Ok)+uint32(_consts[188])))
	aKY = m.Env.PyDict_SetItem(m, aKW, aKX, hp)
	a = m.M
	if !(Oj <= aKY) {
		cG = 369
		cH = hp
		cI = cP
		cJ = au
		cK = Oj
		cL = a3
		goto m
	}
	Ol = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < Ol {
		goto f8
	}
	Om = Ol + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = Om
	if Om != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
f8:
	On = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < On {
		goto f9
	}
	Oo = On + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = Oo
	if Oo != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
f9:
	Op = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < Op {
		goto ga
	}
	Oq = Op + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = Oq
	if Oq != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
ga:
	Or = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < Or {
		goto gb
	}
	Os = Or + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = Os
	if Os != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
gb:
	aKZ = m.G1
	aK0 = *(*int32)(unsafe.Add(a, uint32(aKZ)+uint32(_consts[68])))
	lJ = Fn998(m, aK0)
	a = m.M
	if lJ == 0 {
		c = 1
		d = 386
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lJ
	bv = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if bv == 0 {
		Ot = 0
		aum = Ot
		aun = lJ
		auo = Ot
		goto c3
	}
	Ou = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < Ou {
		goto gc
	}
	Ov = Ou + -1
	*(*int32)(unsafe.Add(a, uint32(lJ))) = Ov
	if Ov != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, lJ)
	a = m.M
gc:
	Ow = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < Ow {
		goto ss
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = Ow + 1
ss:
	av = Fn1002(m, bv)
	a = m.M
	if av == 0 {
		aum = bv
		aun = bv
		auo = 0
		goto c3
	}
	Ox = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < Ox {
		goto gd
	}
	Oy = Ox + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = Oy
	if Oy != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
gd:
	Oz = 386
	aJ = Fn1003(m, av)
	a = m.M
	if aJ == 0 {
		fg = Oz
		fh = bv
		fi = av
		goto A
	}
	OA = m.G1
	OB = *(*int32)(unsafe.Add(a, uint32(OA)+uint32(_consts[194])))
	aK1 = *(*int32)(unsafe.Add(a, uint32(OA)+uint32(_consts[57])))
	OC = 0
	U = Fn1004(m, aJ, av, OB, OB, aK1, OC)
	a = m.M
	if U == OC {
		fc = Oz
		fd = bv
		fe = av
		ff = aJ
		goto B
	}
	if av == bv {
		goto st
	}
	OD = 0
	aK2 = m.G1
	aK3 = m.Env.PyDict_SetItemString(m, U, aK2+79663, bv)
	a = m.M
	if !(OD <= aK3) {
		cG = 386
		cH = U
		cI = bv
		cJ = av
		cK = OD
		cL = aJ
		goto m
	}
st:
	OE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < OE {
		goto ge
	}
	OF = OE + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = OF
	if OF != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ge:
	aK4 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aK5 = m.G23
	OG = m.G1
	OH = *(*int32)(unsafe.Add(a, uint32(OG)+uint32(_consts[195])))
	OI = *(*int32)(unsafe.Add(a, uint32(OG)+uint32(_consts[69])))
	if aK4 != aK5 {
		goto su
	}
	aK6 = m.Env.PyDict_SetItem(m, U, OI, OH)
	a = m.M
	OJ = aK6
sv:
	OK = 0
	if OK <= OJ {
		goto sw
	}
	q5 = 388
	q6 = U
	q7 = 0
	q8 = av
	q9 = OK
	ra = aJ
	goto X
su:
	aK7 = m.Env.PyObject_SetItem(m, U, OI, OH)
	a = m.M
	OJ = aK7
	goto sv
sw:
	wT = 390
	oo = m.G1
	OL = 0
	aK8 = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[196])))
	aK9 = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[57])))
	aLa = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[1])))
	aLb = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[197])))
	lK = Fn1000(m, oo+702592, OL, aK8, aK9, aLa, aLb)
	a = m.M
	if lK == OL {
		am = wT
		an = U
		ao = av
		ap = aJ
		goto g
	}
	aLc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aLd = m.G1
	aLe = *(*int32)(unsafe.Add(a, uint32(aLd)+uint32(_consts[83])))
	hq = Fn1001(m, aLe, b+100, -2147483647)
	a = m.M
	OM = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < OM {
		goto gf
	}
	ON = OM + -1
	*(*int32)(unsafe.Add(a, uint32(lK))) = ON
	if ON != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, lK)
	a = m.M
gf:
	if hq == 0 {
		am = wT
		an = U
		ao = av
		ap = aJ
		goto g
	}
	aLf = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aLg = m.G23
	aLh = m.G1
	OO = *(*int32)(unsafe.Add(a, uint32(aLh)+uint32(_consts[169])))
	if aLf != aLg {
		goto sx
	}
	aLi = m.Env.PyDict_SetItem(m, U, OO, hq)
	a = m.M
	OP = aLi
sy:
	if 0 <= OP {
		goto sz
	}
	OQ = 0
	y = wT
	z = U
	A = hq
	B = OQ
	C = av
	D = OQ
	E = aJ
	goto d
sx:
	aLj = m.Env.PyObject_SetItem(m, U, OO, hq)
	a = m.M
	OP = aLj
	goto sy
sz:
	OR = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < OR {
		goto gg
	}
	OS = OR + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = OS
	if OS != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
gg:
	wU = 396
	op = m.G1
	OT = 0
	aLk = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[198])))
	aLl = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[57])))
	aLm = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[1])))
	aLn = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[199])))
	lL = Fn1000(m, op+702608, OT, aLk, aLl, aLm, aLn)
	a = m.M
	if lL == OT {
		am = wU
		an = U
		ao = av
		ap = aJ
		goto g
	}
	aLo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lL
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aLp = m.G1
	aLq = *(*int32)(unsafe.Add(a, uint32(aLp)+uint32(_consts[83])))
	hr = Fn1001(m, aLq, b+100, -2147483647)
	a = m.M
	OU = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < OU {
		goto gh
	}
	OV = OU + -1
	*(*int32)(unsafe.Add(a, uint32(lL))) = OV
	if OV != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, lL)
	a = m.M
gh:
	if hr == 0 {
		am = wU
		an = U
		ao = av
		ap = aJ
		goto g
	}
	aLr = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aLs = m.G23
	aLt = m.G1
	OW = *(*int32)(unsafe.Add(a, uint32(aLt)+uint32(_consts[172])))
	if aLr != aLs {
		goto sA
	}
	aLu = m.Env.PyDict_SetItem(m, U, OW, hr)
	a = m.M
	OX = aLu
sB:
	if 0 <= OX {
		goto sC
	}
	OY = 0
	y = wU
	z = U
	A = hr
	B = OY
	C = av
	D = OY
	E = aJ
	goto d
sA:
	aLv = m.Env.PyObject_SetItem(m, U, OW, hr)
	a = m.M
	OX = aLv
	goto sB
sC:
	OZ = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < OZ {
		goto gi
	}
	O0 = OZ + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = O0
	if O0 != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
gi:
	wV = 402
	oq = m.G1
	O1 = 0
	aLw = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[200])))
	aLx = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[57])))
	aLy = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[1])))
	aLz = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[201])))
	lM = Fn1000(m, oq+702624, O1, aLw, aLx, aLy, aLz)
	a = m.M
	if lM == O1 {
		am = wV
		an = U
		ao = av
		ap = aJ
		goto g
	}
	aLA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lM
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aLB = m.G1
	aLC = *(*int32)(unsafe.Add(a, uint32(aLB)+uint32(_consts[83])))
	hs = Fn1001(m, aLC, b+100, -2147483647)
	a = m.M
	O2 = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < O2 {
		goto gj
	}
	O3 = O2 + -1
	*(*int32)(unsafe.Add(a, uint32(lM))) = O3
	if O3 != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, lM)
	a = m.M
gj:
	if hs == 0 {
		am = wV
		an = U
		ao = av
		ap = aJ
		goto g
	}
	aLD = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aLE = m.G23
	aLF = m.G1
	O4 = *(*int32)(unsafe.Add(a, uint32(aLF)+uint32(_consts[177])))
	if aLD != aLE {
		goto sD
	}
	aLG = m.Env.PyDict_SetItem(m, U, O4, hs)
	a = m.M
	O5 = aLG
sE:
	if 0 <= O5 {
		goto sF
	}
	O6 = 0
	y = wV
	z = U
	A = hs
	B = O6
	C = av
	D = O6
	E = aJ
	goto d
sD:
	aLH = m.Env.PyObject_SetItem(m, U, O4, hs)
	a = m.M
	O5 = aLH
	goto sE
sF:
	O7 = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < O7 {
		goto gk
	}
	O8 = O7 + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = O8
	if O8 != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
gk:
	O9 = 386
	aLI = m.G1
	aLJ = *(*int32)(unsafe.Add(a, uint32(aLI)+uint32(_consts[194])))
	ht = Fn1005(m, aJ, aLJ, av, U)
	a = m.M
	if ht == 0 {
		zv = O9
		zw = U
		zx = av
		zy = aJ
		goto aH
	}
	aLK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ht)
	a = m.M
	Pa = m.G1
	aLL = *(*int32)(unsafe.Add(a, uint32(Pa)+uint32(_consts[1])))
	aLM = *(*int32)(unsafe.Add(a, uint32(Pa)+uint32(_consts[194])))
	aLN = m.Env.PyDict_SetItem(m, aLL, aLM, ht)
	a = m.M
	if !(0 <= aLN) {
		Pb = 0
		y = O9
		z = U
		A = ht
		B = Pb
		C = av
		D = Pb
		E = aJ
		goto d
	}
	Pc = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < Pc {
		goto gl
	}
	Pd = Pc + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = Pd
	if Pd != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
gl:
	Pe = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < Pe {
		goto gm
	}
	Pf = Pe + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = Pf
	if Pf != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
gm:
	Pg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < Pg {
		goto gn
	}
	Ph = Pg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Ph
	if Ph != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
gn:
	Pi = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < Pi {
		goto gp
	}
	Pj = Pi + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = Pj
	if Pj != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
gp:
	aLO = m.G1
	aLP = *(*int32)(unsafe.Add(a, uint32(aLO)+uint32(_consts[68])))
	lN = Fn998(m, aLP)
	a = m.M
	if lN == 0 {
		c = 1
		d = 407
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lN
	bw = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if bw == 0 {
		Pk = 0
		auj = Pk
		auk = Pk
		aul = lN
		goto c4
	}
	Pl = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < Pl {
		goto gq
	}
	Pm = Pl + -1
	*(*int32)(unsafe.Add(a, uint32(lN))) = Pm
	if Pm != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, lN)
	a = m.M
gq:
	Pn = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < Pn {
		goto sG
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = Pn + 1
sG:
	aj = Fn1002(m, bw)
	a = m.M
	if aj == 0 {
		auj = bw
		auk = 0
		aul = bw
		goto c4
	}
	Po = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < Po {
		goto gr
	}
	Pp = Po + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = Pp
	if Pp != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
gr:
	or = 407
	aB = Fn1003(m, aj)
	a = m.M
	if aB == 0 {
		gf = or
		gg = aj
		gh = bw
		goto D
	}
	Pq = m.G1
	Pr = *(*int32)(unsafe.Add(a, uint32(Pq)+uint32(_consts[202])))
	aLQ = *(*int32)(unsafe.Add(a, uint32(Pq)+uint32(_consts[57])))
	Ps = 0
	F = Fn1004(m, aB, aj, Pr, Pr, aLQ, Ps)
	a = m.M
	if F == Ps {
		am = or
		an = aj
		ao = aB
		ap = bw
		goto g
	}
	if aj == bw {
		goto sH
	}
	aLR = m.G1
	aLS = m.Env.PyDict_SetItemString(m, F, aLR+79663, bw)
	a = m.M
	if aLS < 0 {
		L = or
		N = aj
		O = F
		P = aB
		Q = bw
		goto e
	}
sH:
	Pt = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < Pt {
		goto gs
	}
	Pu = Pt + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = Pu
	if Pu != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
gs:
	aLT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aLU = m.G23
	Pv = m.G1
	Pw = *(*int32)(unsafe.Add(a, uint32(Pv)+uint32(_consts[203])))
	Px = *(*int32)(unsafe.Add(a, uint32(Pv)+uint32(_consts[69])))
	if aLT != aLU {
		goto sI
	}
	aLV = m.Env.PyDict_SetItem(m, F, Px, Pw)
	a = m.M
	Py = aLV
sJ:
	Pz = 0
	if Pz <= Py {
		goto sK
	}
	gi = 409
	gj = aj
	gk = F
	gl = 0
	gm = aB
	gn = Pz
	goto F
sI:
	aLW = m.Env.PyObject_SetItem(m, F, Px, Pw)
	a = m.M
	Py = aLW
	goto sJ
sK:
	wW = 0
	os = m.G1
	aLX = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[204])))
	aLY = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[57])))
	aLZ = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[1])))
	aL0 = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[205])))
	lO = Fn1000(m, os+702640, wW, aLX, aLY, aLZ, aL0)
	a = m.M
	if lO == wW {
		aui = wW
		goto c5
	}
	aL1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lO
	PA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = PA
	aL2 = m.G1
	aL3 = *(*int32)(unsafe.Add(a, uint32(aL2)+uint32(_consts[83])))
	hu = Fn1001(m, aL3, b+100, -2147483647)
	a = m.M
	PB = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < PB {
		goto gt
	}
	PC = PB + -1
	*(*int32)(unsafe.Add(a, uint32(lO))) = PC
	if PC != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, lO)
	a = m.M
gt:
	if hu == 0 {
		aui = PA
		goto c5
	}
	aL4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aL5 = m.G23
	aL6 = m.G1
	PD = *(*int32)(unsafe.Add(a, uint32(aL6)+uint32(_consts[177])))
	if aL4 != aL5 {
		goto sL
	}
	aL7 = m.Env.PyDict_SetItem(m, F, PD, hu)
	a = m.M
	PE = aL7
sM:
	if 0 <= PE {
		goto sN
	}
	sQ = 0
	f = 411
	e = aj
	g = F
	h = sQ
	i = sQ
	j = aB
	k = sQ
	l = sQ
	n = hu
	goto b
sL:
	aL8 = m.Env.PyObject_SetItem(m, F, PD, hu)
	a = m.M
	PE = aL8
	goto sM
sN:
	PF = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < PF {
		goto gu
	}
	PG = PF + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = PG
	if PG != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
gu:
	wX = 0
	ot = m.G1
	aL9 = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[206])))
	aMa = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[57])))
	aMb = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[1])))
	aMc = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[207])))
	lP = Fn1000(m, ot+702656, wX, aL9, aMa, aMb, aMc)
	a = m.M
	if lP == wX {
		auh = wX
		goto c6
	}
	aMd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lP
	PH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = PH
	aMe = m.G1
	aMf = *(*int32)(unsafe.Add(a, uint32(aMe)+uint32(_consts[83])))
	hv = Fn1001(m, aMf, b+100, -2147483647)
	a = m.M
	PI = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < PI {
		goto gv
	}
	PJ = PI + -1
	*(*int32)(unsafe.Add(a, uint32(lP))) = PJ
	if PJ != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, lP)
	a = m.M
gv:
	if hv == 0 {
		auh = PH
		goto c6
	}
	aMg = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aMh = m.G23
	aMi = m.G1
	PK = *(*int32)(unsafe.Add(a, uint32(aMi)+uint32(_consts[208])))
	if aMg != aMh {
		goto sO
	}
	aMj = m.Env.PyDict_SetItem(m, F, PK, hv)
	a = m.M
	PL = aMj
sP:
	if 0 <= PL {
		goto sQ
	}
	sR = 0
	f = 417
	e = aj
	g = F
	h = sR
	i = sR
	j = aB
	k = sR
	l = sR
	n = hv
	goto b
sO:
	aMk = m.Env.PyObject_SetItem(m, F, PK, hv)
	a = m.M
	PL = aMk
	goto sP
sQ:
	PM = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < PM {
		goto gw
	}
	PN = PM + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = PN
	if PN != 0 {
		goto gw
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
gw:
	wY = 0
	ou = m.G1
	aMl = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[209])))
	aMm = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[57])))
	aMn = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[1])))
	aMo = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[210])))
	lQ = Fn1000(m, ou+702672, wY, aMl, aMm, aMn, aMo)
	a = m.M
	if lQ == wY {
		aug = wY
		goto c7
	}
	aMp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lQ
	PO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = PO
	aMq = m.G1
	aMr = *(*int32)(unsafe.Add(a, uint32(aMq)+uint32(_consts[83])))
	hw = Fn1001(m, aMr, b+100, -2147483647)
	a = m.M
	PP = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if 1073741823 < PP {
		goto gx
	}
	PQ = PP + -1
	*(*int32)(unsafe.Add(a, uint32(lQ))) = PQ
	if PQ != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, lQ)
	a = m.M
gx:
	if hw == 0 {
		aug = PO
		goto c7
	}
	aMs = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aMt = m.G23
	aMu = m.G1
	PR = *(*int32)(unsafe.Add(a, uint32(aMu)+uint32(_consts[211])))
	if aMs != aMt {
		goto sR
	}
	aMv = m.Env.PyDict_SetItem(m, F, PR, hw)
	a = m.M
	PS = aMv
sS:
	if 0 <= PS {
		goto sT
	}
	sS = 0
	f = 421
	e = aj
	g = F
	h = sS
	i = sS
	j = aB
	k = sS
	l = sS
	n = hw
	goto b
sR:
	aMw = m.Env.PyObject_SetItem(m, F, PR, hw)
	a = m.M
	PS = aMw
	goto sS
sT:
	PT = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < PT {
		goto gy
	}
	PU = PT + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = PU
	if PU != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
gy:
	wZ = 0
	ov = m.G1
	aMx = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[212])))
	aMy = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[57])))
	aMz = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[1])))
	aMA = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[213])))
	lR = Fn1000(m, ov+702688, wZ, aMx, aMy, aMz, aMA)
	a = m.M
	if lR == wZ {
		auf = wZ
		goto c8
	}
	aMB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lR
	PV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = PV
	aMC = m.G1
	aMD = *(*int32)(unsafe.Add(a, uint32(aMC)+uint32(_consts[83])))
	hx = Fn1001(m, aMD, b+100, -2147483647)
	a = m.M
	PW = *(*int32)(unsafe.Add(a, uint32(lR)))
	if 1073741823 < PW {
		goto gz
	}
	PX = PW + -1
	*(*int32)(unsafe.Add(a, uint32(lR))) = PX
	if PX != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, lR)
	a = m.M
gz:
	if hx == 0 {
		auf = PV
		goto c8
	}
	aME = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aMF = m.G23
	aMG = m.G1
	PY = *(*int32)(unsafe.Add(a, uint32(aMG)+uint32(_consts[214])))
	if aME != aMF {
		goto sU
	}
	aMH = m.Env.PyDict_SetItem(m, F, PY, hx)
	a = m.M
	PZ = aMH
sV:
	if 0 <= PZ {
		goto sW
	}
	sT = 0
	f = 425
	e = aj
	g = F
	h = sT
	i = sT
	j = aB
	k = sT
	l = sT
	n = hx
	goto b
sU:
	aMI = m.Env.PyObject_SetItem(m, F, PY, hx)
	a = m.M
	PZ = aMI
	goto sV
sW:
	P0 = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < P0 {
		goto gA
	}
	P1 = P0 + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = P1
	if P1 != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
gA:
	w0 = 0
	ow = m.G1
	aMJ = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[215])))
	aMK = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[57])))
	aML = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[1])))
	aMM = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[216])))
	lS = Fn1000(m, ow+702704, w0, aMJ, aMK, aML, aMM)
	a = m.M
	if lS == w0 {
		aue = w0
		goto c9
	}
	aMN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lS
	P2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P2
	aMO = m.G1
	aMP = *(*int32)(unsafe.Add(a, uint32(aMO)+uint32(_consts[83])))
	hy = Fn1001(m, aMP, b+100, -2147483647)
	a = m.M
	P3 = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < P3 {
		goto gB
	}
	P4 = P3 + -1
	*(*int32)(unsafe.Add(a, uint32(lS))) = P4
	if P4 != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, lS)
	a = m.M
gB:
	if hy == 0 {
		aue = P2
		goto c9
	}
	aMQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aMR = m.G23
	aMS = m.G1
	P5 = *(*int32)(unsafe.Add(a, uint32(aMS)+uint32(_consts[217])))
	if aMQ != aMR {
		goto sX
	}
	aMT = m.Env.PyDict_SetItem(m, F, P5, hy)
	a = m.M
	P6 = aMT
sY:
	if 0 <= P6 {
		goto sZ
	}
	sU = 0
	f = 429
	e = aj
	g = F
	h = sU
	i = sU
	j = aB
	k = sU
	l = sU
	n = hy
	goto b
sX:
	aMU = m.Env.PyObject_SetItem(m, F, P5, hy)
	a = m.M
	P6 = aMU
	goto sY
sZ:
	P7 = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < P7 {
		goto gC
	}
	P8 = P7 + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = P8
	if P8 != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
gC:
	aMV = m.G1
	aMW = *(*int32)(unsafe.Add(a, uint32(aMV)+uint32(_consts[202])))
	hz = Fn1005(m, aB, aMW, aj, F)
	a = m.M
	if hz == 0 {
		vc = or
		vd = aj
		ve = F
		vf = aB
		goto am
	}
	aMX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hz)
	a = m.M
	P9 = m.G1
	aMY = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[1])))
	aMZ = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[202])))
	aM0 = m.Env.PyDict_SetItem(m, aMY, aMZ, hz)
	a = m.M
	if !(0 <= aM0) {
		sV = 0
		f = or
		e = aj
		g = F
		h = sV
		i = sV
		j = aB
		k = sV
		l = sV
		n = hz
		goto b
	}
	Qa = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < Qa {
		goto gD
	}
	Qb = Qa + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = Qb
	if Qb != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
gD:
	Qc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Qc {
		goto gE
	}
	Qd = Qc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = Qd
	if Qd != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
gE:
	Qe = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < Qe {
		goto gF
	}
	Qf = Qe + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = Qf
	if Qf != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
gF:
	Qg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < Qg {
		goto gG
	}
	Qh = Qg + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = Qh
	if Qh != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
gG:
	aM1 = m.G1
	aM2 = *(*int32)(unsafe.Add(a, uint32(aM1)+uint32(_consts[68])))
	lT = Fn998(m, aM2)
	a = m.M
	if lT == 0 {
		c = 1
		d = 434
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lT
	w1 = 0
	Qi = 434
	b6 = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if b6 == w1 {
		rk = Qi
		rl = lT
		rm = w1
		goto U
	}
	Qj = *(*int32)(unsafe.Add(a, uint32(lT)))
	if 1073741823 < Qj {
		goto gH
	}
	Qk = Qj + -1
	*(*int32)(unsafe.Add(a, uint32(lT))) = Qk
	if Qk != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, lT)
	a = m.M
gH:
	Ql = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Ql {
		goto s0
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = Ql + 1
s0:
	aw = Fn1002(m, b6)
	a = m.M
	if aw == 0 {
		nq = Qi
		ke = b6
		nr = w1
		goto O
	}
	Qm = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Qm {
		goto gI
	}
	Qn = Qm + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = Qn
	if Qn != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
gI:
	aK = Fn1003(m, aw)
	a = m.M
	if aK == 0 {
		fg = 434
		fh = aw
		fi = b6
		goto A
	}
	sW = 434
	Qo = m.G1
	Qp = *(*int32)(unsafe.Add(a, uint32(Qo)+uint32(_consts[218])))
	aM3 = *(*int32)(unsafe.Add(a, uint32(Qo)+uint32(_consts[57])))
	Qq = 0
	G = Fn1004(m, aK, aw, Qp, Qp, aM3, Qq)
	a = m.M
	if G == Qq {
		rf = sW
		rg = aK
		rh = aw
		ri = b6
		goto V
	}
	if aw == b6 {
		goto s1
	}
	aM4 = m.G1
	aM5 = m.Env.PyDict_SetItemString(m, G, aM4+79663, b6)
	a = m.M
	if aM5 < 0 {
		L = sW
		N = aK
		O = aw
		P = b6
		Q = G
		goto e
	}
s1:
	Qr = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Qr {
		goto gJ
	}
	Qs = Qr + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = Qs
	if Qs != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
gJ:
	aM6 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aM7 = m.G23
	Qt = m.G1
	Qu = *(*int32)(unsafe.Add(a, uint32(Qt)+uint32(_consts[219])))
	Qv = *(*int32)(unsafe.Add(a, uint32(Qt)+uint32(_consts[69])))
	if aM6 != aM7 {
		goto s2
	}
	aM8 = m.Env.PyDict_SetItem(m, G, Qv, Qu)
	a = m.M
	Qw = aM8
s3:
	Qx = 0
	if Qx <= Qw {
		goto s4
	}
	j1 = 436
	j2 = aK
	j3 = aw
	j4 = Qx
	j5 = G
	goto I
s2:
	aM9 = m.Env.PyObject_SetItem(m, G, Qv, Qu)
	a = m.M
	Qw = aM9
	goto s3
s4:
	aNa = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aNb = m.G23
	aNc = m.G1
	Qy = *(*int32)(unsafe.Add(a, uint32(aNc)+uint32(_consts[91])))
	if aNa != aNb {
		goto s5
	}
	aNd = m.G34
	aNe = m.Env.PyDict_SetItem(m, G, Qy, aNd)
	a = m.M
	Qz = aNe
s6:
	QA = 0
	if QA <= Qz {
		goto s7
	}
	j1 = 437
	j2 = aK
	j3 = aw
	j4 = QA
	j5 = G
	goto I
s5:
	aNf = m.G34
	aNg = m.Env.PyObject_SetItem(m, G, Qy, aNf)
	a = m.M
	Qz = aNg
	goto s6
s7:
	w2 = 0
	ox = m.G1
	aNh = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[220])))
	aNi = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[57])))
	aNj = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[1])))
	aNk = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[221])))
	lU = Fn1000(m, ox+702720, w2, aNh, aNi, aNj, aNk)
	a = m.M
	if lU == w2 {
		aud = w2
		goto da
	}
	aNl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lU
	QB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = QB
	aNm = m.G1
	aNn = *(*int32)(unsafe.Add(a, uint32(aNm)+uint32(_consts[83])))
	hA = Fn1001(m, aNn, b+100, -2147483647)
	a = m.M
	QC = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < QC {
		goto gK
	}
	QD = QC + -1
	*(*int32)(unsafe.Add(a, uint32(lU))) = QD
	if QD != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, lU)
	a = m.M
gK:
	if hA == 0 {
		aud = QB
		goto da
	}
	aNo = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aNp = m.G23
	aNq = m.G1
	QE = *(*int32)(unsafe.Add(a, uint32(aNq)+uint32(_consts[208])))
	if aNo != aNp {
		goto s8
	}
	aNr = m.Env.PyDict_SetItem(m, G, QE, hA)
	a = m.M
	QF = aNr
s9:
	if 0 <= QF {
		goto ta
	}
	sX = 0
	f = 439
	e = aK
	g = aw
	h = sX
	i = sX
	j = hA
	k = sX
	l = sX
	n = G
	goto b
s8:
	aNs = m.Env.PyObject_SetItem(m, G, QE, hA)
	a = m.M
	QF = aNs
	goto s9
ta:
	QG = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < QG {
		goto gL
	}
	QH = QG + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = QH
	if QH != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
gL:
	w3 = 0
	oy = m.G1
	aNt = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[222])))
	aNu = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[57])))
	aNv = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[1])))
	aNw = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[223])))
	lV = Fn1000(m, oy+702736, w3, aNt, aNu, aNv, aNw)
	a = m.M
	if lV == w3 {
		auc = w3
		goto db
	}
	aNx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lV
	QI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = QI
	aNy = m.G1
	aNz = *(*int32)(unsafe.Add(a, uint32(aNy)+uint32(_consts[83])))
	hB = Fn1001(m, aNz, b+100, -2147483647)
	a = m.M
	QJ = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < QJ {
		goto gM
	}
	QK = QJ + -1
	*(*int32)(unsafe.Add(a, uint32(lV))) = QK
	if QK != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, lV)
	a = m.M
gM:
	if hB == 0 {
		auc = QI
		goto db
	}
	aNA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aNB = m.G23
	aNC = m.G1
	QL = *(*int32)(unsafe.Add(a, uint32(aNC)+uint32(_consts[211])))
	if aNA != aNB {
		goto tb
	}
	aND = m.Env.PyDict_SetItem(m, G, QL, hB)
	a = m.M
	QM = aND
tc:
	if 0 <= QM {
		goto td
	}
	sY = 0
	f = 445
	e = aK
	g = aw
	h = sY
	i = sY
	j = hB
	k = sY
	l = sY
	n = G
	goto b
tb:
	aNE = m.Env.PyObject_SetItem(m, G, QL, hB)
	a = m.M
	QM = aNE
	goto tc
td:
	QN = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < QN {
		goto gN
	}
	QO = QN + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = QO
	if QO != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
gN:
	w4 = 0
	oz = m.G1
	aNF = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[224])))
	aNG = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[57])))
	aNH = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[1])))
	aNI = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[225])))
	lW = Fn1000(m, oz+702752, w4, aNF, aNG, aNH, aNI)
	a = m.M
	if lW == w4 {
		aub = w4
		goto dc
	}
	aNJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lW
	QP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = QP
	aNK = m.G1
	aNL = *(*int32)(unsafe.Add(a, uint32(aNK)+uint32(_consts[83])))
	hC = Fn1001(m, aNL, b+100, -2147483647)
	a = m.M
	QQ = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < QQ {
		goto gO
	}
	QR = QQ + -1
	*(*int32)(unsafe.Add(a, uint32(lW))) = QR
	if QR != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, lW)
	a = m.M
gO:
	if hC == 0 {
		aub = QP
		goto dc
	}
	aNM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aNN = m.G23
	aNO = m.G1
	QS = *(*int32)(unsafe.Add(a, uint32(aNO)+uint32(_consts[214])))
	if aNM != aNN {
		goto te
	}
	aNP = m.Env.PyDict_SetItem(m, G, QS, hC)
	a = m.M
	QT = aNP
tf:
	if 0 <= QT {
		goto tg
	}
	sZ = 0
	f = 451
	e = aK
	g = aw
	h = sZ
	i = sZ
	j = hC
	k = sZ
	l = sZ
	n = G
	goto b
te:
	aNQ = m.Env.PyObject_SetItem(m, G, QS, hC)
	a = m.M
	QT = aNQ
	goto tf
tg:
	QU = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < QU {
		goto gP
	}
	QV = QU + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = QV
	if QV != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
gP:
	w5 = 0
	oA = m.G1
	aNR = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[226])))
	aNS = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[57])))
	aNT = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[1])))
	aNU = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[227])))
	lX = Fn1000(m, oA+702768, w5, aNR, aNS, aNT, aNU)
	a = m.M
	if lX == w5 {
		aua = w5
		goto dd
	}
	aNV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lX
	QW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = QW
	aNW = m.G1
	aNX = *(*int32)(unsafe.Add(a, uint32(aNW)+uint32(_consts[83])))
	hD = Fn1001(m, aNX, b+100, -2147483647)
	a = m.M
	QX = *(*int32)(unsafe.Add(a, uint32(lX)))
	if 1073741823 < QX {
		goto gQ
	}
	QY = QX + -1
	*(*int32)(unsafe.Add(a, uint32(lX))) = QY
	if QY != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, lX)
	a = m.M
gQ:
	if hD == 0 {
		aua = QW
		goto dd
	}
	aNY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aNZ = m.G23
	aN0 = m.G1
	QZ = *(*int32)(unsafe.Add(a, uint32(aN0)+uint32(_consts[217])))
	if aNY != aNZ {
		goto th
	}
	aN1 = m.Env.PyDict_SetItem(m, G, QZ, hD)
	a = m.M
	Q0 = aN1
ti:
	if 0 <= Q0 {
		goto tj
	}
	s0 = 0
	f = 457
	e = aK
	g = aw
	h = s0
	i = s0
	j = hD
	k = s0
	l = s0
	n = G
	goto b
th:
	aN2 = m.Env.PyObject_SetItem(m, G, QZ, hD)
	a = m.M
	Q0 = aN2
	goto ti
tj:
	Q1 = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < Q1 {
		goto gR
	}
	Q2 = Q1 + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = Q2
	if Q2 != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
gR:
	aN3 = m.G1
	aN4 = *(*int32)(unsafe.Add(a, uint32(aN3)+uint32(_consts[218])))
	hE = Fn1005(m, aK, aN4, aw, G)
	a = m.M
	if hE == 0 {
		u8 = sW
		u9 = aK
		va = aw
		vb = G
		goto an
	}
	aN5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hE)
	a = m.M
	Q3 = m.G1
	aN6 = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[1])))
	aN7 = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[218])))
	aN8 = m.Env.PyDict_SetItem(m, aN6, aN7, hE)
	a = m.M
	if !(0 <= aN8) {
		s1 = 0
		f = sW
		e = aK
		g = aw
		h = s1
		i = s1
		j = hE
		k = s1
		l = s1
		n = G
		goto b
	}
	Q4 = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < Q4 {
		goto gS
	}
	Q5 = Q4 + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = Q5
	if Q5 != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
gS:
	Q6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Q6 {
		goto gT
	}
	Q7 = Q6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = Q7
	if Q7 != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
gT:
	Q8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < Q8 {
		goto gU
	}
	Q9 = Q8 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = Q9
	if Q9 != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
gU:
	Ra = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < Ra {
		goto gV
	}
	Rb = Ra + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = Rb
	if Rb != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
gV:
	aN9 = m.G1
	aOa = *(*int32)(unsafe.Add(a, uint32(aN9)+uint32(_consts[68])))
	lY = Fn998(m, aOa)
	a = m.M
	if lY == 0 {
		c = 1
		d = 469
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lY
	b7 = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if b7 == 0 {
		kc = 469
		kd = lY
		goto G
	}
	Rc = *(*int32)(unsafe.Add(a, uint32(lY)))
	if 1073741823 < Rc {
		goto gW
	}
	Rd = Rc + -1
	*(*int32)(unsafe.Add(a, uint32(lY))) = Rd
	if Rd != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, lY)
	a = m.M
gW:
	Re = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < Re {
		goto tk
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = Re + 1
tk:
	s2 = 469
	b8 = Fn1002(m, b7)
	a = m.M
	if b8 == 0 {
		qZ = s2
		np = b7
		goto Z
	}
	Rf = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < Rf {
		goto gX
	}
	Rg = Rf + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = Rg
	if Rg != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
gX:
	dB = Fn1003(m, b8)
	a = m.M
	if dB == 0 {
		gf = s2
		gg = b7
		gh = b8
		goto D
	}
	Rh = m.G1
	Ri = *(*int32)(unsafe.Add(a, uint32(Rh)+uint32(_consts[228])))
	aOb = *(*int32)(unsafe.Add(a, uint32(Rh)+uint32(_consts[57])))
	Rj = 0
	a4 = Fn1004(m, dB, b8, Ri, Ri, aOb, Rj)
	a = m.M
	if a4 == Rj {
		rb = s2
		rc = b7
		rd = dB
		re = b8
		goto W
	}
	if b8 == b7 {
		goto tl
	}
	aOc = m.G1
	aOd = m.Env.PyDict_SetItemString(m, a4, aOc+79663, b7)
	a = m.M
	if aOd < 0 {
		eD = s2
		eE = b7
		eF = dB
		eG = a4
		eH = b8
		goto w
	}
tl:
	Rk = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < Rk {
		goto gY
	}
	Rl = Rk + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = Rl
	if Rl != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
gY:
	aOe = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	aOf = m.G23
	Rm = m.G1
	Rn = *(*int32)(unsafe.Add(a, uint32(Rm)+uint32(_consts[229])))
	Ro = *(*int32)(unsafe.Add(a, uint32(Rm)+uint32(_consts[69])))
	if aOe != aOf {
		goto tm
	}
	aOg = m.Env.PyDict_SetItem(m, a4, Ro, Rn)
	a = m.M
	Rp = aOg
tn:
	Rq = 0
	if Rq <= Rp {
		goto to
	}
	dn = 471
	do = dB
	dp = Rq
	dq = a4
	dr = b8
	goto p
tm:
	aOh = m.Env.PyObject_SetItem(m, a4, Ro, Rn)
	a = m.M
	Rp = aOh
	goto tn
to:
	oB = m.G1
	Rr = 0
	aOi = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[230])))
	aOj = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[57])))
	aOk = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[1])))
	aOl = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[231])))
	lZ = Fn1000(m, oB+702784, Rr, aOi, aOj, aOk, aOl)
	a = m.M
	if lZ == Rr {
		goto de
	}
	aOm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lZ
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aOn = m.G1
	aOo = *(*int32)(unsafe.Add(a, uint32(aOn)+uint32(_consts[83])))
	hF = Fn1001(m, aOo, b+100, -2147483647)
	a = m.M
	Rs = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if 1073741823 < Rs {
		goto gZ
	}
	Rt = Rs + -1
	*(*int32)(unsafe.Add(a, uint32(lZ))) = Rt
	if Rt != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, lZ)
	a = m.M
gZ:
	if hF == 0 {
		goto de
	}
	aOp = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	aOq = m.G23
	aOr = m.G1
	Ru = *(*int32)(unsafe.Add(a, uint32(aOr)+uint32(_consts[232])))
	if aOp != aOq {
		goto tp
	}
	aOs = m.Env.PyDict_SetItem(m, a4, Ru, hF)
	a = m.M
	Rv = aOs
tq:
	Rw = 0
	if Rw <= Rv {
		goto tr
	}
	cG = 473
	cH = hF
	cI = dB
	cJ = a4
	cK = Rw
	cL = b8
	goto m
tp:
	aOt = m.Env.PyObject_SetItem(m, a4, Ru, hF)
	a = m.M
	Rv = aOt
	goto tq
tr:
	Rx = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < Rx {
		goto g0
	}
	Ry = Rx + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = Ry
	if Ry != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
g0:
	aOu = m.G1
	aOv = *(*int32)(unsafe.Add(a, uint32(aOu)+uint32(_consts[228])))
	hG = Fn1005(m, dB, aOv, b8, a4)
	a = m.M
	if hG == 0 {
		dn = 469
		do = dB
		dp = 0
		dq = a4
		dr = b8
		goto p
	}
	aOw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hG)
	a = m.M
	Rz = 0
	RA = m.G1
	aOx = *(*int32)(unsafe.Add(a, uint32(RA)+uint32(_consts[1])))
	aOy = *(*int32)(unsafe.Add(a, uint32(RA)+uint32(_consts[228])))
	aOz = m.Env.PyDict_SetItem(m, aOx, aOy, hG)
	a = m.M
	if !(Rz <= aOz) {
		cG = 469
		cH = hG
		cI = dB
		cJ = a4
		cK = Rz
		cL = b8
		goto m
	}
	RB = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < RB {
		goto g1
	}
	RC = RB + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = RC
	if RC != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
g1:
	RD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < RD {
		goto g2
	}
	RE = RD + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = RE
	if RE != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
g2:
	RF = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < RF {
		goto g3
	}
	RG = RF + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = RG
	if RG != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
g3:
	RH = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < RH {
		goto g4
	}
	RI = RH + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = RI
	if RI != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
g4:
	aOA = m.G1
	aOB = *(*int32)(unsafe.Add(a, uint32(aOA)+uint32(_consts[68])))
	l1 = Fn998(m, aOB)
	a = m.M
	if l1 == 0 {
		c = 1
		d = 478
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l1
	bx = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if bx == 0 {
		RJ = 0
		at7 = RJ
		at8 = l1
		at9 = RJ
		goto df
	}
	RK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < RK {
		goto g5
	}
	RL = RK + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = RL
	if RL != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
g5:
	RM = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < RM {
		goto ts
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = RM + 1
ts:
	W = Fn1002(m, bx)
	a = m.M
	if W == 0 {
		at7 = bx
		at8 = bx
		at9 = 0
		goto df
	}
	RN = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < RN {
		goto g6
	}
	RO = RN + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = RO
	if RO != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
g6:
	RP = 478
	ag = Fn1003(m, W)
	a = m.M
	if ag == 0 {
		qW = RP
		qX = bx
		qY = W
		goto aa
	}
	RQ = m.G1
	RR = *(*int32)(unsafe.Add(a, uint32(RQ)+uint32(_consts[233])))
	aOC = *(*int32)(unsafe.Add(a, uint32(RQ)+uint32(_consts[57])))
	RS = 0
	x = Fn1004(m, ag, W, RR, RR, aOC, RS)
	a = m.M
	if x == RS {
		fc = RP
		fd = bx
		fe = W
		ff = ag
		goto B
	}
	if W == bx {
		goto tt
	}
	RT = 0
	aOD = m.G1
	aOE = m.Env.PyDict_SetItemString(m, x, aOD+79663, bx)
	a = m.M
	if !(RT <= aOE) {
		cG = 478
		cH = x
		cI = bx
		cJ = W
		cK = RT
		cL = ag
		goto m
	}
tt:
	RU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < RU {
		goto g7
	}
	RV = RU + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = RV
	if RV != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
g7:
	aOF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aOG = m.G23
	RW = m.G1
	RX = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[234])))
	RY = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[69])))
	if aOF != aOG {
		goto tu
	}
	aOH = m.Env.PyDict_SetItem(m, x, RY, RX)
	a = m.M
	RZ = aOH
tv:
	R0 = 0
	if R0 <= RZ {
		goto tw
	}
	q5 = 480
	q6 = x
	q7 = 0
	q8 = W
	q9 = R0
	ra = ag
	goto X
tu:
	aOI = m.Env.PyObject_SetItem(m, x, RY, RX)
	a = m.M
	RZ = aOI
	goto tv
tw:
	w6 = 482
	oC = m.G1
	R1 = 0
	aOJ = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[235])))
	aOK = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[57])))
	aOL = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[1])))
	aOM = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[236])))
	l2 = Fn1000(m, oC+702800, R1, aOJ, aOK, aOL, aOM)
	a = m.M
	if l2 == R1 {
		am = w6
		an = x
		ao = W
		ap = ag
		goto g
	}
	aON = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aOO = m.G1
	aOP = *(*int32)(unsafe.Add(a, uint32(aOO)+uint32(_consts[83])))
	hH = Fn1001(m, aOP, b+100, -2147483647)
	a = m.M
	R2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < R2 {
		goto g8
	}
	R3 = R2 + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = R3
	if R3 != 0 {
		goto g8
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
g8:
	if hH == 0 {
		am = w6
		an = x
		ao = W
		ap = ag
		goto g
	}
	aOQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aOR = m.G23
	aOS = m.G1
	R4 = *(*int32)(unsafe.Add(a, uint32(aOS)+uint32(_consts[177])))
	if aOQ != aOR {
		goto tx
	}
	aOT = m.Env.PyDict_SetItem(m, x, R4, hH)
	a = m.M
	R5 = aOT
ty:
	if 0 <= R5 {
		goto tz
	}
	R6 = 0
	y = w6
	z = x
	A = hH
	B = R6
	C = W
	D = R6
	E = ag
	goto d
tx:
	aOU = m.Env.PyObject_SetItem(m, x, R4, hH)
	a = m.M
	R5 = aOU
	goto ty
tz:
	R7 = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < R7 {
		goto g9
	}
	R8 = R7 + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = R8
	if R8 != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
g9:
	w7 = 487
	oD = m.G1
	R9 = 0
	aOV = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[237])))
	aOW = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[57])))
	aOX = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[1])))
	aOY = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[238])))
	l3 = Fn1000(m, oD+702816, R9, aOV, aOW, aOX, aOY)
	a = m.M
	if l3 == R9 {
		am = w7
		an = x
		ao = W
		ap = ag
		goto g
	}
	aOZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aO0 = m.G1
	aO1 = *(*int32)(unsafe.Add(a, uint32(aO0)+uint32(_consts[83])))
	hI = Fn1001(m, aO1, b+100, -2147483647)
	a = m.M
	Sa = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < Sa {
		goto ha
	}
	Sb = Sa + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = Sb
	if Sb != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
ha:
	if hI == 0 {
		am = w7
		an = x
		ao = W
		ap = ag
		goto g
	}
	aO2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aO3 = m.G23
	aO4 = m.G1
	Sc = *(*int32)(unsafe.Add(a, uint32(aO4)+uint32(_consts[208])))
	if aO2 != aO3 {
		goto tA
	}
	aO5 = m.Env.PyDict_SetItem(m, x, Sc, hI)
	a = m.M
	Sd = aO5
tB:
	if 0 <= Sd {
		goto tC
	}
	Se = 0
	y = w7
	z = x
	A = hI
	B = Se
	C = W
	D = Se
	E = ag
	goto d
tA:
	aO6 = m.Env.PyObject_SetItem(m, x, Sc, hI)
	a = m.M
	Sd = aO6
	goto tB
tC:
	Sf = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < Sf {
		goto hb
	}
	Sg = Sf + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = Sg
	if Sg != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
hb:
	w8 = 491
	oE = m.G1
	Sh = 0
	aO7 = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[239])))
	aO8 = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[57])))
	aO9 = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[1])))
	aPa = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[240])))
	l4 = Fn1000(m, oE+702832, Sh, aO7, aO8, aO9, aPa)
	a = m.M
	if l4 == Sh {
		am = w8
		an = x
		ao = W
		ap = ag
		goto g
	}
	aPb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aPc = m.G1
	aPd = *(*int32)(unsafe.Add(a, uint32(aPc)+uint32(_consts[83])))
	hJ = Fn1001(m, aPd, b+100, -2147483647)
	a = m.M
	Si = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < Si {
		goto hc
	}
	Sj = Si + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = Sj
	if Sj != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
hc:
	if hJ == 0 {
		am = w8
		an = x
		ao = W
		ap = ag
		goto g
	}
	aPe = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aPf = m.G23
	aPg = m.G1
	Sk = *(*int32)(unsafe.Add(a, uint32(aPg)+uint32(_consts[211])))
	if aPe != aPf {
		goto tD
	}
	aPh = m.Env.PyDict_SetItem(m, x, Sk, hJ)
	a = m.M
	Sl = aPh
tE:
	if 0 <= Sl {
		goto tF
	}
	Sm = 0
	y = w8
	z = x
	A = hJ
	B = Sm
	C = W
	D = Sm
	E = ag
	goto d
tD:
	aPi = m.Env.PyObject_SetItem(m, x, Sk, hJ)
	a = m.M
	Sl = aPi
	goto tE
tF:
	Sn = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < Sn {
		goto hd
	}
	So = Sn + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = So
	if So != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
hd:
	w9 = 495
	oF = m.G1
	Sp = 0
	aPj = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[241])))
	aPk = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[57])))
	aPl = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[1])))
	aPm = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[242])))
	l5 = Fn1000(m, oF+702848, Sp, aPj, aPk, aPl, aPm)
	a = m.M
	if l5 == Sp {
		dj = w9
		dk = x
		dl = W
		dm = ag
		goto q
	}
	aPn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aPo = m.G1
	aPp = *(*int32)(unsafe.Add(a, uint32(aPo)+uint32(_consts[83])))
	hK = Fn1001(m, aPp, b+100, -2147483647)
	a = m.M
	Sq = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < Sq {
		goto he
	}
	Sr = Sq + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = Sr
	if Sr != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
he:
	if hK == 0 {
		dj = w9
		dk = x
		dl = W
		dm = ag
		goto q
	}
	aPq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aPr = m.G23
	aPs = m.G1
	Ss = *(*int32)(unsafe.Add(a, uint32(aPs)+uint32(_consts[214])))
	if aPq != aPr {
		goto tG
	}
	aPt = m.Env.PyDict_SetItem(m, x, Ss, hK)
	a = m.M
	St = aPt
tH:
	if 0 <= St {
		goto tI
	}
	Su = 0
	y = w9
	z = x
	A = hK
	B = Su
	C = W
	D = Su
	E = ag
	goto d
tG:
	aPu = m.Env.PyObject_SetItem(m, x, Ss, hK)
	a = m.M
	St = aPu
	goto tH
tI:
	Sv = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < Sv {
		goto hf
	}
	Sw = Sv + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = Sw
	if Sw != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
hf:
	xa = 500
	oG = m.G1
	Sx = 0
	aPv = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[243])))
	aPw = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[57])))
	aPx = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[1])))
	aPy = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[244])))
	l6 = Fn1000(m, oG+702864, Sx, aPv, aPw, aPx, aPy)
	a = m.M
	if l6 == Sx {
		dj = xa
		dk = x
		dl = W
		dm = ag
		goto q
	}
	aPz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aPA = m.G1
	aPB = *(*int32)(unsafe.Add(a, uint32(aPA)+uint32(_consts[83])))
	hL = Fn1001(m, aPB, b+100, -2147483647)
	a = m.M
	Sy = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < Sy {
		goto hg
	}
	Sz = Sy + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = Sz
	if Sz != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
hg:
	if hL == 0 {
		dj = xa
		dk = x
		dl = W
		dm = ag
		goto q
	}
	aPC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aPD = m.G23
	aPE = m.G1
	SA = *(*int32)(unsafe.Add(a, uint32(aPE)+uint32(_consts[217])))
	if aPC != aPD {
		goto tJ
	}
	aPF = m.Env.PyDict_SetItem(m, x, SA, hL)
	a = m.M
	SB = aPF
tK:
	if 0 <= SB {
		goto tL
	}
	SC = 0
	y = xa
	z = x
	A = hL
	B = SC
	C = W
	D = SC
	E = ag
	goto d
tJ:
	aPG = m.Env.PyObject_SetItem(m, x, SA, hL)
	a = m.M
	SB = aPG
	goto tK
tL:
	SD = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < SD {
		goto hh
	}
	SE = SD + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = SE
	if SE != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
hh:
	SF = 478
	aPH = m.G1
	aPI = *(*int32)(unsafe.Add(a, uint32(aPH)+uint32(_consts[233])))
	hM = Fn1005(m, ag, aPI, W, x)
	a = m.M
	if hM == 0 {
		zv = SF
		zw = x
		zx = W
		zy = ag
		goto aH
	}
	aPJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hM)
	a = m.M
	SG = m.G1
	aPK = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[1])))
	aPL = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[233])))
	aPM = m.Env.PyDict_SetItem(m, aPK, aPL, hM)
	a = m.M
	if !(0 <= aPM) {
		SH = 0
		y = SF
		z = x
		A = hM
		B = SH
		C = W
		D = SH
		E = ag
		goto d
	}
	SI = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < SI {
		goto hi
	}
	SJ = SI + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = SJ
	if SJ != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
hi:
	SK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < SK {
		goto hj
	}
	SL = SK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = SL
	if SL != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
hj:
	SM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < SM {
		goto hk
	}
	SN = SM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = SN
	if SN != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
hk:
	SO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < SO {
		goto hl
	}
	SP = SO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = SP
	if SP != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
hl:
	aPN = m.G1
	aPO = *(*int32)(unsafe.Add(a, uint32(aPN)+uint32(_consts[68])))
	l7 = Fn998(m, aPO)
	a = m.M
	if l7 == 0 {
		c = 1
		d = 505
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l7
	by = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if by == 0 {
		SQ = 0
		at3 = SQ
		at4 = SQ
		at5 = l7
		goto dg
	}
	SR = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < SR {
		goto hm
	}
	SS = SR + -1
	*(*int32)(unsafe.Add(a, uint32(l7))) = SS
	if SS != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
hm:
	ST = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ST {
		goto tM
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ST + 1
tM:
	aO = Fn1002(m, by)
	a = m.M
	if aO == 0 {
		at3 = by
		at4 = 0
		at5 = by
		goto dg
	}
	SU = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < SU {
		goto hn
	}
	SV = SU + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = SV
	if SV != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
hn:
	oH = 505
	b9 = Fn1003(m, aO)
	a = m.M
	if b9 == 0 {
		gf = oH
		gg = aO
		gh = by
		goto D
	}
	SW = m.G1
	SX = *(*int32)(unsafe.Add(a, uint32(SW)+uint32(_consts[245])))
	aPP = *(*int32)(unsafe.Add(a, uint32(SW)+uint32(_consts[57])))
	SY = 0
	K = Fn1004(m, b9, aO, SX, SX, aPP, SY)
	a = m.M
	if K == SY {
		dj = oH
		dk = aO
		dl = b9
		dm = by
		goto q
	}
	if aO == by {
		goto tN
	}
	aPQ = m.G1
	aPR = m.Env.PyDict_SetItemString(m, K, aPQ+79663, by)
	a = m.M
	if aPR < 0 {
		X = oH
		Y = aO
		Z = K
		aa = b9
		ab = by
		goto f
	}
tN:
	SZ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < SZ {
		goto ho
	}
	S0 = SZ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = S0
	if S0 != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ho:
	aPS = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aPT = m.G23
	S1 = m.G1
	S2 = *(*int32)(unsafe.Add(a, uint32(S1)+uint32(_consts[246])))
	S3 = *(*int32)(unsafe.Add(a, uint32(S1)+uint32(_consts[69])))
	if aPS != aPT {
		goto tO
	}
	aPU = m.Env.PyDict_SetItem(m, K, S3, S2)
	a = m.M
	S4 = aPU
tP:
	S5 = 0
	if S5 <= S4 {
		goto tQ
	}
	gi = 507
	gj = aO
	gk = K
	gl = 0
	gm = b9
	gn = S5
	goto F
tO:
	aPV = m.Env.PyObject_SetItem(m, K, S3, S2)
	a = m.M
	S4 = aPV
	goto tP
tQ:
	xb = 0
	oI = m.G1
	aPW = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[247])))
	aPX = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[57])))
	aPY = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[1])))
	aPZ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[248])))
	l8 = Fn1000(m, oI+702880, xb, aPW, aPX, aPY, aPZ)
	a = m.M
	if l8 == xb {
		at1 = xb
		goto dh
	}
	aP0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l8
	S6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S6
	aP1 = m.G1
	aP2 = *(*int32)(unsafe.Add(a, uint32(aP1)+uint32(_consts[83])))
	hN = Fn1001(m, aP2, b+100, -2147483647)
	a = m.M
	S7 = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < S7 {
		goto hp
	}
	S8 = S7 + -1
	*(*int32)(unsafe.Add(a, uint32(l8))) = S8
	if S8 != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, l8)
	a = m.M
hp:
	if hN == 0 {
		at1 = S6
		goto dh
	}
	aP3 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aP4 = m.G23
	aP5 = m.G1
	S9 = *(*int32)(unsafe.Add(a, uint32(aP5)+uint32(_consts[177])))
	if aP3 != aP4 {
		goto tR
	}
	aP6 = m.Env.PyDict_SetItem(m, K, S9, hN)
	a = m.M
	Ta = aP6
tS:
	if 0 <= Ta {
		goto tT
	}
	s3 = 0
	f = 509
	e = aO
	g = K
	h = s3
	i = s3
	j = b9
	k = s3
	l = s3
	n = hN
	goto b
tR:
	aP7 = m.Env.PyObject_SetItem(m, K, S9, hN)
	a = m.M
	Ta = aP7
	goto tS
tT:
	Tb = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < Tb {
		goto hq
	}
	Tc = Tb + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = Tc
	if Tc != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
hq:
	aP8 = m.G1
	aP9 = *(*int32)(unsafe.Add(a, uint32(aP8)+uint32(_consts[177])))
	Td = m.Env.PyObject_GetItem(m, K, aP9)
	a = m.M
	if Td != 0 {
		c7 = Td
		goto hr
	}
	aQa = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aQb = *(*int32)(unsafe.Add(a, uint32(aQa)+uint32(_consts[177])))
	Te = Fn998(m, aQb)
	a = m.M
	if Te != 0 {
		c7 = Te
		goto hr
	}
	Tf = 0
	gi = 513
	gj = aO
	gk = K
	gl = Tf
	gm = b9
	gn = Tf
	goto F
hr:
	aQc = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aQd = m.G23
	aQe = m.G1
	Tg = *(*int32)(unsafe.Add(a, uint32(aQe)+uint32(_consts[208])))
	if aQc != aQd {
		goto tU
	}
	aQf = m.Env.PyDict_SetItem(m, K, Tg, c7)
	a = m.M
	Th = aQf
tV:
	if Th < 0 {
		goto aI
	}
	aQh = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aQi = m.G23
	aQj = m.G1
	Ti = *(*int32)(unsafe.Add(a, uint32(aQj)+uint32(_consts[211])))
	if aQh != aQi {
		goto tW
	}
	aQk = m.Env.PyDict_SetItem(m, K, Ti, c7)
	a = m.M
	Tj = aQk
tX:
	if Tj < 0 {
		goto aI
	}
	aQm = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aQn = m.G23
	aQo = m.G1
	Tk = *(*int32)(unsafe.Add(a, uint32(aQo)+uint32(_consts[214])))
	if aQm != aQn {
		goto tY
	}
	aQp = m.Env.PyDict_SetItem(m, K, Tk, c7)
	a = m.M
	Tl = aQp
tZ:
	if Tl < 0 {
		goto aI
	}
	aQr = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aQs = m.G23
	aQt = m.G1
	Tm = *(*int32)(unsafe.Add(a, uint32(aQt)+uint32(_consts[217])))
	if aQr != aQs {
		goto t0
	}
	aQu = m.Env.PyDict_SetItem(m, K, Tm, c7)
	a = m.M
	Tn = aQu
t1:
	if 0 <= Tn {
		goto t2
	}
	eD = 513
	eE = aO
	eF = K
	eG = b9
	eH = c7
	goto w
tU:
	aQg = m.Env.PyObject_SetItem(m, K, Tg, c7)
	a = m.M
	Th = aQg
	goto tV
tW:
	aQl = m.Env.PyObject_SetItem(m, K, Ti, c7)
	a = m.M
	Tj = aQl
	goto tX
tY:
	aQq = m.Env.PyObject_SetItem(m, K, Tk, c7)
	a = m.M
	Tl = aQq
	goto tZ
t0:
	aQv = m.Env.PyObject_SetItem(m, K, Tm, c7)
	a = m.M
	Tn = aQv
	goto t1
t2:
	To = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < To {
		goto hs
	}
	Tp = To + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = Tp
	if Tp != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
hs:
	aQw = m.G1
	aQx = *(*int32)(unsafe.Add(a, uint32(aQw)+uint32(_consts[245])))
	hO = Fn1005(m, b9, aQx, aO, K)
	a = m.M
	if hO == 0 {
		vc = oH
		vd = aO
		ve = K
		vf = b9
		goto am
	}
	aQy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hO)
	a = m.M
	Tq = m.G1
	aQz = *(*int32)(unsafe.Add(a, uint32(Tq)+uint32(_consts[1])))
	aQA = *(*int32)(unsafe.Add(a, uint32(Tq)+uint32(_consts[245])))
	aQB = m.Env.PyDict_SetItem(m, aQz, aQA, hO)
	a = m.M
	if !(0 <= aQB) {
		s4 = 0
		f = oH
		e = aO
		g = K
		h = s4
		i = s4
		j = b9
		k = s4
		l = s4
		n = hO
		goto b
	}
	Tr = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < Tr {
		goto ht
	}
	Ts = Tr + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = Ts
	if Ts != 0 {
		goto ht
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
ht:
	Tt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Tt {
		goto hu
	}
	Tu = Tt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = Tu
	if Tu != 0 {
		goto hu
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
hu:
	Tv = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < Tv {
		goto hv
	}
	Tw = Tv + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = Tw
	if Tw != 0 {
		goto hv
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
hv:
	Tx = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < Tx {
		goto hw
	}
	Ty = Tx + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = Ty
	if Ty != 0 {
		goto hw
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
hw:
	aQC = m.G1
	aQD = *(*int32)(unsafe.Add(a, uint32(aQC)+uint32(_consts[68])))
	l9 = Fn998(m, aQD)
	a = m.M
	if l9 == 0 {
		c = 1
		d = 516
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l9
	Tz = 0
	ca = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if ca == 0 {
		jU = 516
		jV = l9
		jW = Tz
		goto K
	}
	TA = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 1073741823 < TA {
		goto hx
	}
	TB = TA + -1
	*(*int32)(unsafe.Add(a, uint32(l9))) = TB
	if TB != 0 {
		goto hx
	}
	m.Env.X_Py_Dealloc(m, l9)
	a = m.M
hx:
	TC = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < TC {
		goto t3
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = TC + 1
t3:
	a5 = Fn1002(m, ca)
	a = m.M
	if a5 == 0 {
		nq = 516
		ke = ca
		nr = Tz
		goto O
	}
	TD = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < TD {
		goto hy
	}
	TE = TD + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = TE
	if TE != 0 {
		goto hy
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
hy:
	cQ = Fn1003(m, a5)
	a = m.M
	if cQ == 0 {
		jX = 516
		jY = a5
		jZ = 0
		j0 = ca
		goto J
	}
	oJ = 516
	TF = m.G1
	TG = *(*int32)(unsafe.Add(a, uint32(TF)+uint32(_consts[249])))
	aQE = *(*int32)(unsafe.Add(a, uint32(TF)+uint32(_consts[57])))
	TH = 0
	ax = Fn1004(m, cQ, a5, TG, TG, aQE, TH)
	a = m.M
	if ax == TH {
		nl = oJ
		nm = cQ
		nn = a5
		no = ca
		goto P
	}
	if a5 == ca {
		goto t4
	}
	aQF = m.G1
	aQG = m.Env.PyDict_SetItemString(m, ax, aQF+79663, ca)
	a = m.M
	if aQG < 0 {
		X = oJ
		Y = cQ
		Z = a5
		aa = ca
		ab = ax
		goto f
	}
t4:
	TI = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < TI {
		goto hz
	}
	TJ = TI + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = TJ
	if TJ != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
hz:
	eu = m.Env.PyList_New(m, int32(0))
	a = m.M
	if eu == 0 {
		xc = 0
		bb = oJ
		bc = cQ
		bd = a5
		be = xc
		bf = xc
		bg = xc
		bh = ax
		goto i
	}
	aQH = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	aQI = m.G23
	TK = m.G1
	TL = *(*int32)(unsafe.Add(a, uint32(TK)+uint32(_consts[211])))
	TM = *(*int32)(unsafe.Add(a, uint32(TK)+uint32(_consts[69])))
	if aQH != aQI {
		goto t5
	}
	aQJ = m.Env.PyDict_SetItem(m, ax, TM, TL)
	a = m.M
	TN = aQJ
t6:
	TO = 0
	if TO <= TN {
		goto t7
	}
	cG = 518
	cH = cQ
	cI = a5
	cJ = eu
	cK = TO
	cL = ax
	goto m
t5:
	aQK = m.Env.PyObject_SetItem(m, ax, TM, TL)
	a = m.M
	TN = aQK
	goto t6
t7:
	aQL = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	aQM = m.G23
	aQN = m.G1
	TP = *(*int32)(unsafe.Add(a, uint32(aQN)+uint32(_consts[91])))
	if aQL != aQM {
		goto t8
	}
	aQO = m.G34
	aQP = m.Env.PyDict_SetItem(m, ax, TP, aQO)
	a = m.M
	TQ = aQP
t9:
	TR = 0
	if TR <= TQ {
		goto ua
	}
	cG = 519
	cH = cQ
	cI = a5
	cJ = eu
	cK = TR
	cL = ax
	goto m
t8:
	aQQ = m.G34
	aQR = m.Env.PyObject_SetItem(m, ax, TP, aQQ)
	a = m.M
	TQ = aQR
	goto t9
ua:
	oK = m.G1
	TS = 0
	aQS = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[250])))
	aQT = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[57])))
	aQU = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[1])))
	aQV = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[251])))
	hP = Fn1000(m, oK+702896, TS, aQS, aQT, aQU, aQV)
	a = m.M
	if hP == TS {
		goto di
	}
	aQW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hP)
	a = m.M
	aQX = m.Env.PyList_Append(m, eu, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hP
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aQY = m.G1
	aQZ = *(*int32)(unsafe.Add(a, uint32(aQY)+uint32(_consts[83])))
	hQ = Fn1001(m, aQZ, b+100, -2147483647)
	a = m.M
	TT = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < TT {
		goto hA
	}
	TU = TT + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = TU
	if TU != 0 {
		goto hA
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
hA:
	if hQ == 0 {
		goto di
	}
	aQ0 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	aQ1 = m.G23
	aQ2 = m.G1
	TV = *(*int32)(unsafe.Add(a, uint32(aQ2)+uint32(_consts[211])))
	if aQ0 != aQ1 {
		goto ub
	}
	aQ3 = m.Env.PyDict_SetItem(m, ax, TV, hQ)
	a = m.M
	TW = aQ3
uc:
	if 0 <= TW {
		goto ud
	}
	y = 521
	z = cQ
	A = a5
	B = 0
	C = eu
	D = hQ
	E = ax
	goto d
ub:
	aQ4 = m.Env.PyObject_SetItem(m, ax, TV, hQ)
	a = m.M
	TW = aQ4
	goto uc
ud:
	TX = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < TX {
		goto hB
	}
	TY = TX + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = TY
	if TY != 0 {
		goto hB
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
hB:
	aQ5 = m.G1
	aQ6 = *(*int32)(unsafe.Add(a, uint32(aQ5)+uint32(_consts[249])))
	fy = Fn1005(m, cQ, aQ6, a5, ax)
	a = m.M
	if fy == 0 {
		cG = oJ
		cH = cQ
		cI = a5
		cJ = eu
		cK = 0
		cL = ax
		goto m
	}
	aQ7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fy)
	a = m.M
	Fn1006(m, eu, fy)
	a = m.M
	TZ = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < TZ {
		goto hC
	}
	T1 = TZ + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = T1
	if T1 != 0 {
		goto hC
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
hC:
	T2 = 0
	T3 = m.G1
	aQ8 = *(*int32)(unsafe.Add(a, uint32(T3)+uint32(_consts[1])))
	aQ9 = *(*int32)(unsafe.Add(a, uint32(T3)+uint32(_consts[249])))
	aRa = m.Env.PyDict_SetItem(m, aQ8, aQ9, fy)
	a = m.M
	if !(T2 <= aRa) {
		y = oJ
		z = cQ
		A = a5
		B = 0
		C = T2
		D = fy
		E = ax
		goto d
	}
	T4 = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < T4 {
		goto hD
	}
	T5 = T4 + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = T5
	if T5 != 0 {
		goto hD
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
hD:
	T6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < T6 {
		goto hE
	}
	T7 = T6 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = T7
	if T7 != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
hE:
	T8 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < T8 {
		goto hF
	}
	T9 = T8 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = T9
	if T9 != 0 {
		goto hF
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
hF:
	Ua = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Ua {
		goto hG
	}
	Ub = Ua + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = Ub
	if Ub != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
hG:
	aRb = m.G1
	aRc = *(*int32)(unsafe.Add(a, uint32(aRb)+uint32(_consts[68])))
	ma = Fn998(m, aRc)
	a = m.M
	if ma == 0 {
		c = 1
		d = 526
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ma
	cb = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if cb == 0 {
		kc = 526
		kd = ma
		goto G
	}
	Uc = *(*int32)(unsafe.Add(a, uint32(ma)))
	if 1073741823 < Uc {
		goto hH
	}
	Ud = Uc + -1
	*(*int32)(unsafe.Add(a, uint32(ma))) = Ud
	if Ud != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, ma)
	a = m.M
hH:
	Ue = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < Ue {
		goto ue
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = Ue + 1
ue:
	s5 = 526
	c8 = Fn1002(m, cb)
	a = m.M
	if c8 == 0 {
		qZ = s5
		np = cb
		goto Z
	}
	Uf = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < Uf {
		goto hI
	}
	Ug = Uf + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = Ug
	if Ug != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
hI:
	ev = Fn1003(m, c8)
	a = m.M
	if ev == 0 {
		gf = s5
		gg = cb
		gh = c8
		goto D
	}
	xd = 0
	Uh = m.G1
	Ui = *(*int32)(unsafe.Add(a, uint32(Uh)+uint32(_consts[252])))
	aRd = *(*int32)(unsafe.Add(a, uint32(Uh)+uint32(_consts[57])))
	dC = Fn1004(m, ev, c8, Ui, Ui, aRd, xd)
	a = m.M
	if dC == xd {
		X = s5
		Y = cb
		Z = ev
		aa = xd
		ab = c8
		goto f
	}
	if c8 == cb {
		goto uf
	}
	Uj = 0
	aRe = m.G1
	aRf = m.Env.PyDict_SetItemString(m, dC, aRe+79663, cb)
	a = m.M
	if aRf < Uj {
		atV = s5
		atW = cb
		atX = ev
		atY = Uj
		atZ = dC
		at0 = c8
		goto dj
	}
uf:
	Uk = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < Uk {
		goto hJ
	}
	Ul = Uk + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = Ul
	if Ul != 0 {
		goto hJ
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
hJ:
	aRg = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	aRh = m.G23
	Um = m.G1
	Un = *(*int32)(unsafe.Add(a, uint32(Um)+uint32(_consts[253])))
	Uo = *(*int32)(unsafe.Add(a, uint32(Um)+uint32(_consts[69])))
	if aRg != aRh {
		goto ug
	}
	aRi = m.Env.PyDict_SetItem(m, dC, Uo, Un)
	a = m.M
	Up = aRi
uh:
	xe = 0
	if xe <= Up {
		goto ui
	}
	kf = 527
	kg = ev
	kh = c8
	ki = dC
	kj = xe
	goto N
ug:
	aRj = m.Env.PyObject_SetItem(m, dC, Uo, Un)
	a = m.M
	Up = aRj
	goto uh
ui:
	aRk = m.G1
	aRl = *(*int32)(unsafe.Add(a, uint32(aRk)+uint32(_consts[252])))
	hR = Fn1005(m, ev, aRl, c8, dC)
	a = m.M
	if hR == 0 {
		kf = 526
		kg = ev
		kh = c8
		ki = dC
		kj = xe
		goto N
	}
	aRm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hR)
	a = m.M
	Uq = 0
	Ur = m.G1
	aRn = *(*int32)(unsafe.Add(a, uint32(Ur)+uint32(_consts[1])))
	aRo = *(*int32)(unsafe.Add(a, uint32(Ur)+uint32(_consts[252])))
	aRp = m.Env.PyDict_SetItem(m, aRn, aRo, hR)
	a = m.M
	if !(Uq <= aRp) {
		bb = 526
		bc = hR
		bd = ev
		be = 0
		bf = dC
		bg = Uq
		bh = c8
		goto i
	}
	Us = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < Us {
		goto hK
	}
	Ut = Us + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = Ut
	if Ut != 0 {
		goto hK
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
hK:
	Uu = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < Uu {
		goto hL
	}
	Uv = Uu + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = Uv
	if Uv != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
hL:
	Uw = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < Uw {
		goto hM
	}
	Ux = Uw + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = Ux
	if Ux != 0 {
		goto hM
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
hM:
	Uy = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < Uy {
		goto hN
	}
	Uz = Uy + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = Uz
	if Uz != 0 {
		goto hN
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
hN:
	aRq = m.G1
	aRr = *(*int32)(unsafe.Add(a, uint32(aRq)+uint32(_consts[68])))
	mb = Fn998(m, aRr)
	a = m.M
	if mb == 0 {
		c = 1
		d = 530
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mb
	bz = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if bz == 0 {
		UA = 0
		atS = UA
		atT = mb
		atU = UA
		goto dk
	}
	UB = *(*int32)(unsafe.Add(a, uint32(mb)))
	if 1073741823 < UB {
		goto hO
	}
	UC = UB + -1
	*(*int32)(unsafe.Add(a, uint32(mb))) = UC
	if UC != 0 {
		goto hO
	}
	m.Env.X_Py_Dealloc(m, mb)
	a = m.M
hO:
	UD = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < UD {
		goto uj
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = UD + 1
uj:
	c9 = Fn1002(m, bz)
	a = m.M
	if c9 == 0 {
		atS = bz
		atT = bz
		atU = 0
		goto dk
	}
	UE = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < UE {
		goto hP
	}
	UF = UE + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = UF
	if UF != 0 {
		goto hP
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
hP:
	ew = Fn1003(m, c9)
	a = m.M
	if ew == 0 {
		zH = 530
		zI = bz
		zJ = c9
		goto aG
	}
	UG = 0
	UH = m.G1
	UI = *(*int32)(unsafe.Add(a, uint32(UH)+uint32(_consts[254])))
	aRs = *(*int32)(unsafe.Add(a, uint32(UH)+uint32(_consts[57])))
	cc = Fn1004(m, ew, c9, UI, UI, aRs, UG)
	a = m.M
	if cc == 0 {
		kf = 530
		kg = bz
		kh = ew
		ki = c9
		kj = UG
		goto N
	}
	if c9 == bz {
		goto uk
	}
	UJ = 0
	aRt = m.G1
	aRu = m.Env.PyDict_SetItemString(m, cc, aRt+79663, bz)
	a = m.M
	if !(UJ <= aRu) {
		bb = 530
		bc = cc
		bd = bz
		be = 0
		bf = c9
		bg = UJ
		bh = ew
		goto i
	}
uk:
	UK = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < UK {
		goto hQ
	}
	UL = UK + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = UL
	if UL != 0 {
		goto hQ
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
hQ:
	aRv = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	aRw = m.G23
	UM = m.G1
	UN = *(*int32)(unsafe.Add(a, uint32(UM)+uint32(_consts[255])))
	UO = *(*int32)(unsafe.Add(a, uint32(UM)+uint32(_consts[69])))
	if aRv != aRw {
		goto ul
	}
	aRx = m.Env.PyDict_SetItem(m, cc, UO, UN)
	a = m.M
	UP = aRx
um:
	UQ = 0
	if UQ <= UP {
		goto un
	}
	atQ = 531
	atR = UQ
	goto dl
ul:
	aRy = m.Env.PyObject_SetItem(m, cc, UO, UN)
	a = m.M
	UP = aRy
	goto um
un:
	aRz = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	aRA = m.G23
	aRB = m.G1
	UR = *(*int32)(unsafe.Add(a, uint32(aRB)+uint32(_consts[91])))
	if aRz != aRA {
		goto uo
	}
	aRC = m.G33
	aRD = m.Env.PyDict_SetItem(m, cc, UR, aRC)
	a = m.M
	US = aRD
up:
	xf = 0
	if xf <= US {
		goto uq
	}
	atQ = 532
	atR = xf
	goto dl
uo:
	aRE = m.G33
	aRF = m.Env.PyObject_SetItem(m, cc, UR, aRE)
	a = m.M
	US = aRF
	goto up
uq:
	aRG = m.G1
	aRH = *(*int32)(unsafe.Add(a, uint32(aRG)+uint32(_consts[254])))
	hS = Fn1005(m, ew, aRH, c9, cc)
	a = m.M
	if hS == 0 {
		ze = 530
		zf = cc
		zg = xf
		zh = 0
		zi = ew
		zj = c9
		goto aK
	}
	aRI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hS)
	a = m.M
	UT = 0
	UU = m.G1
	aRJ = *(*int32)(unsafe.Add(a, uint32(UU)+uint32(_consts[1])))
	aRK = *(*int32)(unsafe.Add(a, uint32(UU)+uint32(_consts[254])))
	aRL = m.Env.PyDict_SetItem(m, aRJ, aRK, hS)
	a = m.M
	if !(UT <= aRL) {
		qP = 530
		qQ = cc
		qR = hS
		qS = 0
		qT = ew
		qU = UT
		qV = c9
		goto ab
	}
	UV = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < UV {
		goto hR
	}
	UW = UV + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = UW
	if UW != 0 {
		goto hR
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
hR:
	UX = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < UX {
		goto hS
	}
	UY = UX + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = UY
	if UY != 0 {
		goto hS
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
hS:
	UZ = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < UZ {
		goto hT
	}
	U0 = UZ + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = U0
	if U0 != 0 {
		goto hT
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
hT:
	U1 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < U1 {
		goto hU
	}
	U2 = U1 + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = U2
	if U2 != 0 {
		goto hU
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
hU:
	aRM = m.G1
	aRN = *(*int32)(unsafe.Add(a, uint32(aRM)+uint32(_consts[68])))
	mc = Fn998(m, aRN)
	a = m.M
	if mc == 0 {
		c = 1
		d = 535
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mc
	cd = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if cd == 0 {
		xg = 0
		r9 = 535
		sa = xg
		sb = xg
		sc = xg
		sd = mc
		goto a7
	}
	U3 = *(*int32)(unsafe.Add(a, uint32(mc)))
	if 1073741823 < U3 {
		goto hV
	}
	U4 = U3 + -1
	*(*int32)(unsafe.Add(a, uint32(mc))) = U4
	if U4 != 0 {
		goto hV
	}
	m.Env.X_Py_Dealloc(m, mc)
	a = m.M
hV:
	U5 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < U5 {
		goto ur
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = U5 + 1
ur:
	cR = Fn1002(m, cd)
	a = m.M
	if cR == 0 {
		atO = 535
		zd = cd
		goto dm
	}
	U6 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < U6 {
		goto hW
	}
	U7 = U6 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = U7
	if U7 != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
hW:
	oL = 535
	d4 = Fn1003(m, cR)
	a = m.M
	if d4 == 0 {
		xh = 0
		zk = oL
		zl = cR
		zm = xh
		zn = xh
		zo = cd
		zp = xh
		goto aJ
	}
	U8 = 0
	U9 = m.G1
	Va = *(*int32)(unsafe.Add(a, uint32(U9)+uint32(_consts[256])))
	aRO = *(*int32)(unsafe.Add(a, uint32(U9)+uint32(_consts[57])))
	bA = Fn1004(m, d4, cR, Va, Va, aRO, U8)
	a = m.M
	if bA == 0 {
		y7 = oL
		y8 = cR
		y9 = 0
		za = cd
		zb = U8
		zc = d4
		goto aL
	}
	if cR == cd {
		goto us
	}
	Vb = 0
	aRP = m.G1
	aRQ = m.Env.PyDict_SetItemString(m, bA, aRP+79663, cd)
	a = m.M
	if !(Vb <= aRQ) {
		qP = oL
		qQ = cR
		qR = bA
		qS = 0
		qT = cd
		qU = Vb
		qV = d4
		goto ab
	}
us:
	Vc = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < Vc {
		goto hX
	}
	Vd = Vc + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = Vd
	if Vd != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
hX:
	aRR = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	aRS = m.G23
	Ve = m.G1
	Vf = *(*int32)(unsafe.Add(a, uint32(Ve)+uint32(_consts[257])))
	Vg = *(*int32)(unsafe.Add(a, uint32(Ve)+uint32(_consts[69])))
	if aRR != aRS {
		goto ut
	}
	aRT = m.Env.PyDict_SetItem(m, bA, Vg, Vf)
	a = m.M
	Vh = aRT
uu:
	Vi = 0
	if Vi <= Vh {
		goto uv
	}
	gp = 536
	gq = cR
	gr = bA
	gs = 0
	gt = d4
	gu = Vi
	goto E
ut:
	aRU = m.Env.PyObject_SetItem(m, bA, Vg, Vf)
	a = m.M
	Vh = aRU
	goto uu
uv:
	aRV = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	aRW = m.G23
	aRX = m.G1
	Vj = *(*int32)(unsafe.Add(a, uint32(aRX)+uint32(_consts[91])))
	if aRV != aRW {
		goto uw
	}
	aRY = m.G34
	aRZ = m.Env.PyDict_SetItem(m, bA, Vj, aRY)
	a = m.M
	Vk = aRZ
ux:
	xi = 0
	if xi <= Vk {
		goto uy
	}
	gp = 537
	gq = cR
	gr = bA
	gs = 0
	gt = d4
	gu = xi
	goto E
uw:
	aR0 = m.G34
	aR1 = m.Env.PyObject_SetItem(m, bA, Vj, aR0)
	a = m.M
	Vk = aR1
	goto ux
uy:
	aR2 = m.G1
	aR3 = *(*int32)(unsafe.Add(a, uint32(aR2)+uint32(_consts[256])))
	hT = Fn1005(m, d4, aR3, cR, bA)
	a = m.M
	if hT == 0 {
		gp = oL
		gq = cR
		gr = bA
		gs = 0
		gt = d4
		gu = xi
		goto E
	}
	aR4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hT)
	a = m.M
	Vl = 0
	Vm = m.G1
	aR5 = *(*int32)(unsafe.Add(a, uint32(Vm)+uint32(_consts[1])))
	aR6 = *(*int32)(unsafe.Add(a, uint32(Vm)+uint32(_consts[256])))
	aR7 = m.Env.PyDict_SetItem(m, aR5, aR6, hT)
	a = m.M
	if !(Vl <= aR7) {
		xj = 0
		f = oL
		e = cR
		g = bA
		h = xj
		i = xj
		j = Vl
		k = d4
		l = xj
		n = hT
		goto b
	}
	Vn = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < Vn {
		goto hY
	}
	Vo = Vn + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = Vo
	if Vo != 0 {
		goto hY
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
hY:
	Vp = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < Vp {
		goto hZ
	}
	Vq = Vp + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = Vq
	if Vq != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
hZ:
	Vr = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < Vr {
		goto h0
	}
	Vs = Vr + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = Vs
	if Vs != 0 {
		goto h0
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
h0:
	Vt = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < Vt {
		goto h1
	}
	Vu = Vt + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = Vu
	if Vu != 0 {
		goto h1
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
h1:
	aR8 = m.G1
	aR9 = *(*int32)(unsafe.Add(a, uint32(aR8)+uint32(_consts[68])))
	md = Fn998(m, aR9)
	a = m.M
	if md == 0 {
		c = 1
		d = 540
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = md
	Vv = 0
	bB = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if bB == 0 {
		jU = 540
		jV = md
		jW = Vv
		goto K
	}
	Vw = *(*int32)(unsafe.Add(a, uint32(md)))
	if 1073741823 < Vw {
		goto h2
	}
	Vx = Vw + -1
	*(*int32)(unsafe.Add(a, uint32(md))) = Vx
	if Vx != 0 {
		goto h2
	}
	m.Env.X_Py_Dealloc(m, md)
	a = m.M
h2:
	Vy = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < Vy {
		goto uz
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = Vy + 1
uz:
	ay = Fn1002(m, bB)
	a = m.M
	if ay == 0 {
		oM = 0
		f = 540
		e = bB
		g = oM
		h = oM
		i = oM
		j = oM
		k = bB
		l = oM
		n = Vv
		goto b
	}
	Vz = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < Vz {
		goto h3
	}
	VA = Vz + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = VA
	if VA != 0 {
		goto h3
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
h3:
	aL = Fn1003(m, ay)
	a = m.M
	if aL == 0 {
		zH = 540
		zI = ay
		zJ = bB
		goto aG
	}
	VB = 0
	s6 = 540
	VC = m.G1
	VD = *(*int32)(unsafe.Add(a, uint32(VC)+uint32(_consts[258])))
	aSa = *(*int32)(unsafe.Add(a, uint32(VC)+uint32(_consts[57])))
	H = Fn1004(m, aL, ay, VD, VD, aSa, VB)
	a = m.M
	if H == 0 {
		VE = 0
		eI = s6
		eJ = aL
		eK = ay
		eL = VE
		eM = VB
		eN = bB
		eO = VE
		goto v
	}
	if ay == bB {
		goto uA
	}
	VF = 0
	aSb = m.G1
	aSc = m.Env.PyDict_SetItemString(m, H, aSb+79663, bB)
	a = m.M
	if aSc < VF {
		atV = s6
		atW = aL
		atX = ay
		atY = VF
		atZ = bB
		at0 = H
		goto dj
	}
uA:
	VG = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < VG {
		goto h4
	}
	VH = VG + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = VH
	if VH != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
h4:
	aSd = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aSe = m.G23
	VI = m.G1
	VJ = *(*int32)(unsafe.Add(a, uint32(VI)+uint32(_consts[259])))
	VK = *(*int32)(unsafe.Add(a, uint32(VI)+uint32(_consts[69])))
	if aSd != aSe {
		goto uB
	}
	aSf = m.Env.PyDict_SetItem(m, H, VK, VJ)
	a = m.M
	VL = aSf
uC:
	VM = 0
	if VM <= VL {
		goto uD
	}
	j1 = 542
	j2 = aL
	j3 = ay
	j4 = VM
	j5 = H
	goto I
uB:
	aSg = m.Env.PyObject_SetItem(m, H, VK, VJ)
	a = m.M
	VL = aSg
	goto uC
uD:
	aSh = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aSi = m.G23
	aSj = m.G1
	VN = *(*int32)(unsafe.Add(a, uint32(aSj)+uint32(_consts[91])))
	if aSh != aSi {
		goto uE
	}
	aSk = m.G34
	aSl = m.Env.PyDict_SetItem(m, H, VN, aSk)
	a = m.M
	VO = aSl
uF:
	VP = 0
	if VP <= VO {
		goto uG
	}
	j1 = 543
	j2 = aL
	j3 = ay
	j4 = VP
	j5 = H
	goto I
uE:
	aSm = m.G34
	aSn = m.Env.PyObject_SetItem(m, H, VN, aSm)
	a = m.M
	VO = aSn
	goto uF
uG:
	xk = 0
	oN = m.G1
	aSo = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[260])))
	aSp = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[57])))
	aSq = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[1])))
	aSr = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[261])))
	me = Fn1000(m, oN+702912, xk, aSo, aSp, aSq, aSr)
	a = m.M
	if me == xk {
		atM = xk
		goto dn
	}
	aSs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, me)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = me
	VQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = VQ
	aSt = m.G1
	aSu = *(*int32)(unsafe.Add(a, uint32(aSt)+uint32(_consts[83])))
	hU = Fn1001(m, aSu, b+100, -2147483647)
	a = m.M
	VR = *(*int32)(unsafe.Add(a, uint32(me)))
	if 1073741823 < VR {
		goto h5
	}
	VS = VR + -1
	*(*int32)(unsafe.Add(a, uint32(me))) = VS
	if VS != 0 {
		goto h5
	}
	m.Env.X_Py_Dealloc(m, me)
	a = m.M
h5:
	if hU == 0 {
		atM = VQ
		goto dn
	}
	aSv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aSw = m.G23
	aSx = m.G1
	VT = *(*int32)(unsafe.Add(a, uint32(aSx)+uint32(_consts[208])))
	if aSv != aSw {
		goto uH
	}
	aSy = m.Env.PyDict_SetItem(m, H, VT, hU)
	a = m.M
	VU = aSy
uI:
	VV = 0
	if VV <= VU {
		goto uJ
	}
	y = 545
	z = aL
	A = ay
	B = 0
	C = VV
	D = hU
	E = H
	goto d
uH:
	aSz = m.Env.PyObject_SetItem(m, H, VT, hU)
	a = m.M
	VU = aSz
	goto uI
uJ:
	VW = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < VW {
		goto h6
	}
	VX = VW + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = VX
	if VX != 0 {
		goto h6
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
h6:
	xl = 0
	oO = m.G1
	aSA = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[262])))
	aSB = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[57])))
	aSC = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[1])))
	aSD = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[263])))
	mf = Fn1000(m, oO+702928, xl, aSA, aSB, aSC, aSD)
	a = m.M
	if mf == xl {
		atL = xl
		goto do
	}
	aSE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mf
	VY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = VY
	aSF = m.G1
	aSG = *(*int32)(unsafe.Add(a, uint32(aSF)+uint32(_consts[83])))
	hV = Fn1001(m, aSG, b+100, -2147483647)
	a = m.M
	VZ = *(*int32)(unsafe.Add(a, uint32(mf)))
	if 1073741823 < VZ {
		goto h7
	}
	V0 = VZ + -1
	*(*int32)(unsafe.Add(a, uint32(mf))) = V0
	if V0 != 0 {
		goto h7
	}
	m.Env.X_Py_Dealloc(m, mf)
	a = m.M
h7:
	if hV == 0 {
		atL = VY
		goto do
	}
	aSH = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aSI = m.G23
	aSJ = m.G1
	V1 = *(*int32)(unsafe.Add(a, uint32(aSJ)+uint32(_consts[211])))
	if aSH != aSI {
		goto uK
	}
	aSK = m.Env.PyDict_SetItem(m, H, V1, hV)
	a = m.M
	V2 = aSK
uL:
	V3 = 0
	if V3 <= V2 {
		goto uM
	}
	y = 549
	z = aL
	A = ay
	B = 0
	C = V3
	D = hV
	E = H
	goto d
uK:
	aSL = m.Env.PyObject_SetItem(m, H, V1, hV)
	a = m.M
	V2 = aSL
	goto uL
uM:
	V4 = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < V4 {
		goto h8
	}
	V5 = V4 + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = V5
	if V5 != 0 {
		goto h8
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
h8:
	xm = 0
	oP = m.G1
	aSM = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[264])))
	aSN = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[57])))
	aSO = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[1])))
	aSP = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[265])))
	mg = Fn1000(m, oP+702944, xm, aSM, aSN, aSO, aSP)
	a = m.M
	if mg == xm {
		atK = xm
		goto dp
	}
	aSQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mg
	V6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V6
	aSR = m.G1
	aSS = *(*int32)(unsafe.Add(a, uint32(aSR)+uint32(_consts[83])))
	hW = Fn1001(m, aSS, b+100, -2147483647)
	a = m.M
	V7 = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < V7 {
		goto h9
	}
	V8 = V7 + -1
	*(*int32)(unsafe.Add(a, uint32(mg))) = V8
	if V8 != 0 {
		goto h9
	}
	m.Env.X_Py_Dealloc(m, mg)
	a = m.M
h9:
	if hW == 0 {
		atK = V6
		goto dp
	}
	aST = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aSU = m.G23
	aSV = m.G1
	V9 = *(*int32)(unsafe.Add(a, uint32(aSV)+uint32(_consts[84])))
	if aST != aSU {
		goto uN
	}
	aSW = m.Env.PyDict_SetItem(m, H, V9, hW)
	a = m.M
	Wa = aSW
uO:
	Wb = 0
	if Wb <= Wa {
		goto uP
	}
	y = 555
	z = aL
	A = ay
	B = 0
	C = Wb
	D = hW
	E = H
	goto d
uN:
	aSX = m.Env.PyObject_SetItem(m, H, V9, hW)
	a = m.M
	Wa = aSX
	goto uO
uP:
	Wc = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < Wc {
		goto ia
	}
	Wd = Wc + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = Wd
	if Wd != 0 {
		goto ia
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
ia:
	xn = 0
	oQ = m.G1
	aSY = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[266])))
	aSZ = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[57])))
	aS0 = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[1])))
	aS1 = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[267])))
	mh = Fn1000(m, oQ+702960, xn, aSY, aSZ, aS0, aS1)
	a = m.M
	if mh == xn {
		atJ = xn
		goto dq
	}
	aS2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mh
	We = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = We
	aS3 = m.G1
	aS4 = *(*int32)(unsafe.Add(a, uint32(aS3)+uint32(_consts[83])))
	hX = Fn1001(m, aS4, b+100, -2147483647)
	a = m.M
	Wf = *(*int32)(unsafe.Add(a, uint32(mh)))
	if 1073741823 < Wf {
		goto ib
	}
	Wg = Wf + -1
	*(*int32)(unsafe.Add(a, uint32(mh))) = Wg
	if Wg != 0 {
		goto ib
	}
	m.Env.X_Py_Dealloc(m, mh)
	a = m.M
ib:
	if hX == 0 {
		atJ = We
		goto dq
	}
	aS5 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aS6 = m.G23
	aS7 = m.G1
	Wh = *(*int32)(unsafe.Add(a, uint32(aS7)+uint32(_consts[217])))
	if aS5 != aS6 {
		goto uQ
	}
	aS8 = m.Env.PyDict_SetItem(m, H, Wh, hX)
	a = m.M
	Wi = aS8
uR:
	Wj = 0
	if Wj <= Wi {
		goto uS
	}
	y = 561
	z = aL
	A = ay
	B = 0
	C = Wj
	D = hX
	E = H
	goto d
uQ:
	aS9 = m.Env.PyObject_SetItem(m, H, Wh, hX)
	a = m.M
	Wi = aS9
	goto uR
uS:
	Wk = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < Wk {
		goto ic
	}
	Wl = Wk + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = Wl
	if Wl != 0 {
		goto ic
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
ic:
	aTa = m.G1
	aTb = *(*int32)(unsafe.Add(a, uint32(aTa)+uint32(_consts[258])))
	hY = Fn1005(m, aL, aTb, ay, H)
	a = m.M
	if hY == 0 {
		u8 = s6
		u9 = aL
		va = ay
		vb = H
		goto an
	}
	aTc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hY)
	a = m.M
	Wm = m.G1
	aTd = *(*int32)(unsafe.Add(a, uint32(Wm)+uint32(_consts[1])))
	aTe = *(*int32)(unsafe.Add(a, uint32(Wm)+uint32(_consts[258])))
	aTf = m.Env.PyDict_SetItem(m, aTd, aTe, hY)
	a = m.M
	if !(0 <= aTf) {
		Wn = 0
		bb = s6
		bc = aL
		bd = ay
		be = Wn
		bf = hY
		bg = Wn
		bh = H
		goto i
	}
	Wo = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < Wo {
		goto id
	}
	Wp = Wo + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = Wp
	if Wp != 0 {
		goto id
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
id:
	Wq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Wq {
		goto ie
	}
	Wr = Wq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = Wr
	if Wr != 0 {
		goto ie
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ie:
	Ws = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < Ws {
		goto ig
	}
	Wt = Ws + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = Wt
	if Wt != 0 {
		goto ig
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ig:
	Wu = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < Wu {
		goto ih
	}
	Wv = Wu + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = Wv
	if Wv != 0 {
		goto ih
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ih:
	aTg = m.G1
	aTh = *(*int32)(unsafe.Add(a, uint32(aTg)+uint32(_consts[68])))
	mi = Fn998(m, aTh)
	a = m.M
	if mi == 0 {
		c = 1
		d = 573
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mi
	ce = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if ce == 0 {
		kc = 573
		kd = mi
		goto G
	}
	Ww = *(*int32)(unsafe.Add(a, uint32(mi)))
	if 1073741823 < Ww {
		goto ii
	}
	Wx = Ww + -1
	*(*int32)(unsafe.Add(a, uint32(mi))) = Wx
	if Wx != 0 {
		goto ii
	}
	m.Env.X_Py_Dealloc(m, mi)
	a = m.M
ii:
	Wy = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < Wy {
		goto uT
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = Wy + 1
uT:
	s7 = 573
	dD = Fn1002(m, ce)
	a = m.M
	if dD == 0 {
		qZ = s7
		np = ce
		goto Z
	}
	Wz = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < Wz {
		goto ij
	}
	WA = Wz + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = WA
	if WA != 0 {
		goto ij
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
ij:
	eP = Fn1003(m, dD)
	a = m.M
	if eP == 0 {
		gf = s7
		gg = ce
		gh = dD
		goto D
	}
	xo = 0
	WB = m.G1
	WC = *(*int32)(unsafe.Add(a, uint32(WB)+uint32(_consts[268])))
	aTi = *(*int32)(unsafe.Add(a, uint32(WB)+uint32(_consts[57])))
	cS = Fn1004(m, eP, dD, WC, WC, aTi, xo)
	a = m.M
	if cS == xo {
		X = s7
		Y = ce
		Z = eP
		aa = xo
		ab = dD
		goto f
	}
	if dD == ce {
		goto uU
	}
	aTj = m.G1
	aTk = m.Env.PyDict_SetItemString(m, cS, aTj+79663, ce)
	a = m.M
	if !(0 <= aTk) {
		WD = 0
		bb = s7
		bc = ce
		bd = eP
		be = WD
		bf = cS
		bg = WD
		bh = dD
		goto i
	}
uU:
	WE = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < WE {
		goto ik
	}
	WF = WE + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = WF
	if WF != 0 {
		goto ik
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
ik:
	aTl = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	aTm = m.G23
	WG = m.G1
	WH = *(*int32)(unsafe.Add(a, uint32(WG)+uint32(_consts[269])))
	WI = *(*int32)(unsafe.Add(a, uint32(WG)+uint32(_consts[69])))
	if aTl != aTm {
		goto uV
	}
	aTn = m.Env.PyDict_SetItem(m, cS, WI, WH)
	a = m.M
	WJ = aTn
uW:
	WK = 0
	if WK <= WJ {
		goto uX
	}
	y5 = 575
	y6 = WK
	goto aM
uV:
	aTo = m.Env.PyObject_SetItem(m, cS, WI, WH)
	a = m.M
	WJ = aTo
	goto uW
uX:
	aTp = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	aTq = m.G23
	aTr = m.G1
	WL = *(*int32)(unsafe.Add(a, uint32(aTr)+uint32(_consts[91])))
	if aTp != aTq {
		goto uY
	}
	aTs = m.G34
	aTt = m.Env.PyDict_SetItem(m, cS, WL, aTs)
	a = m.M
	WM = aTt
uZ:
	xp = 0
	if xp <= WM {
		goto u0
	}
	y5 = 576
	y6 = xp
	goto aM
uY:
	aTu = m.G34
	aTv = m.Env.PyObject_SetItem(m, cS, WL, aTu)
	a = m.M
	WM = aTv
	goto uZ
u0:
	aTw = m.G1
	aTx = *(*int32)(unsafe.Add(a, uint32(aTw)+uint32(_consts[268])))
	hZ = Fn1005(m, eP, aTx, dD, cS)
	a = m.M
	if hZ == 0 {
		y5 = 573
		y6 = xp
		goto aM
	}
	aTy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hZ)
	a = m.M
	WN = 0
	WO = m.G1
	aTz = *(*int32)(unsafe.Add(a, uint32(WO)+uint32(_consts[1])))
	aTA = *(*int32)(unsafe.Add(a, uint32(WO)+uint32(_consts[268])))
	aTB = m.Env.PyDict_SetItem(m, aTz, aTA, hZ)
	a = m.M
	if !(WN <= aTB) {
		bb = 573
		bc = hZ
		bd = eP
		be = 0
		bf = cS
		bg = WN
		bh = dD
		goto i
	}
	WP = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < WP {
		goto il
	}
	WQ = WP + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = WQ
	if WQ != 0 {
		goto il
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
il:
	WR = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < WR {
		goto im
	}
	WS = WR + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = WS
	if WS != 0 {
		goto im
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
im:
	WT = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < WT {
		goto in
	}
	WU = WT + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = WU
	if WU != 0 {
		goto in
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
in:
	WV = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < WV {
		goto io
	}
	WW = WV + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = WW
	if WW != 0 {
		goto io
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
io:
	aTC = m.G1
	aTD = *(*int32)(unsafe.Add(a, uint32(aTC)+uint32(_consts[118])))
	mj = Fn998(m, aTD)
	a = m.M
	if mj == 0 {
		c = 1
		d = 579
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mj
	bC = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if bC == 0 {
		WX = 0
		atG = WX
		atH = mj
		atI = WX
		goto dr
	}
	WY = *(*int32)(unsafe.Add(a, uint32(mj)))
	if 1073741823 < WY {
		goto ip
	}
	WZ = WY + -1
	*(*int32)(unsafe.Add(a, uint32(mj))) = WZ
	if WZ != 0 {
		goto ip
	}
	m.Env.X_Py_Dealloc(m, mj)
	a = m.M
ip:
	W0 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < W0 {
		goto u1
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = W0 + 1
u1:
	cf = Fn1002(m, bC)
	a = m.M
	if cf == 0 {
		atG = bC
		atH = bC
		atI = 0
		goto dr
	}
	W1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < W1 {
		goto iq
	}
	W2 = W1 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = W2
	if W2 != 0 {
		goto iq
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
iq:
	dE = Fn1003(m, cf)
	a = m.M
	if dE == 0 {
		ds = 579
		dt = bC
		du = 0
		dv = cf
		goto o
	}
	W3 = 0
	W4 = m.G1
	W5 = *(*int32)(unsafe.Add(a, uint32(W4)+uint32(_consts[270])))
	aTE = *(*int32)(unsafe.Add(a, uint32(W4)+uint32(_consts[57])))
	ak = Fn1004(m, dE, cf, W5, W5, aTE, W3)
	a = m.M
	if ak == 0 {
		kf = 579
		kg = bC
		kh = dE
		ki = cf
		kj = W3
		goto N
	}
	if cf == bC {
		goto u2
	}
	W6 = 0
	aTF = m.G1
	aTG = m.Env.PyDict_SetItemString(m, ak, aTF+79663, bC)
	a = m.M
	if !(W6 <= aTG) {
		uW = 579
		uX = bC
		uY = W6
		goto ao
	}
u2:
	W7 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < W7 {
		goto ir
	}
	W8 = W7 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = W8
	if W8 != 0 {
		goto ir
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ir:
	W9 = 0
	xq = 579
	d5 = m.Env.PyList_New(m, W9)
	a = m.M
	if d5 == 0 {
		y7 = xq
		y8 = ak
		y9 = 0
		za = dE
		zb = W9
		zc = cf
		goto aL
	}
	aTH = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aTI = m.G23
	Xa = m.G1
	Xb = *(*int32)(unsafe.Add(a, uint32(Xa)+uint32(_consts[271])))
	Xc = *(*int32)(unsafe.Add(a, uint32(Xa)+uint32(_consts[69])))
	if aTH != aTI {
		goto u3
	}
	aTJ = m.Env.PyDict_SetItem(m, ak, Xc, Xb)
	a = m.M
	Xd = aTJ
u4:
	Xe = 0
	if Xe <= Xd {
		goto u5
	}
	uW = 581
	uX = d5
	uY = Xe
	goto ao
u3:
	aTK = m.Env.PyObject_SetItem(m, ak, Xc, Xb)
	a = m.M
	Xd = aTK
	goto u4
u5:
	aTL = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aTM = m.G23
	aTN = m.G1
	Xf = *(*int32)(unsafe.Add(a, uint32(aTN)+uint32(_consts[71])))
	if aTL != aTM {
		goto u6
	}
	aTO = m.G34
	aTP = m.Env.PyDict_SetItem(m, ak, Xf, aTO)
	a = m.M
	Xg = aTP
u7:
	Xh = 0
	if Xh <= Xg {
		goto u8
	}
	uW = 582
	uX = d5
	uY = Xh
	goto ao
u6:
	aTQ = m.G34
	aTR = m.Env.PyObject_SetItem(m, ak, Xf, aTQ)
	a = m.M
	Xg = aTR
	goto u7
u8:
	xr = 0
	oR = m.G1
	aTS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[272])))
	aTT = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[57])))
	aTU = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[1])))
	aTV = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[273])))
	mk = Fn1000(m, oR+702976, xr, aTS, aTT, aTU, aTV)
	a = m.M
	if mk == xr {
		atD = xr
		goto dt
	}
	aTW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mk
	Xi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Xi
	aTX = m.G1
	aTY = *(*int32)(unsafe.Add(a, uint32(aTX)+uint32(_consts[83])))
	h0 = Fn1001(m, aTY, b+100, -2147483647)
	a = m.M
	Xj = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < Xj {
		goto is
	}
	Xk = Xj + -1
	*(*int32)(unsafe.Add(a, uint32(mk))) = Xk
	if Xk != 0 {
		goto is
	}
	m.Env.X_Py_Dealloc(m, mk)
	a = m.M
is:
	if h0 == 0 {
		atD = Xi
		goto dt
	}
	aTZ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aT0 = m.G23
	aT1 = m.G1
	Xl = *(*int32)(unsafe.Add(a, uint32(aT1)+uint32(_consts[177])))
	if aTZ != aT0 {
		goto u9
	}
	aT2 = m.Env.PyDict_SetItem(m, ak, Xl, h0)
	a = m.M
	Xm = aT2
va:
	if 0 <= Xm {
		goto vb
	}
	xs = 0
	f = 584
	e = ak
	g = d5
	h = xs
	i = xs
	j = h0
	k = cf
	l = xs
	n = dE
	goto b
u9:
	aT3 = m.Env.PyObject_SetItem(m, ak, Xl, h0)
	a = m.M
	Xm = aT3
	goto va
vb:
	Xn = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < Xn {
		goto it
	}
	Xo = Xn + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = Xo
	if Xo != 0 {
		goto it
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
it:
	xt = 0
	oS = m.G1
	aT4 = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[274])))
	aT5 = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[57])))
	aT6 = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[1])))
	aT7 = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[275])))
	h1 = Fn1000(m, oS+702992, xt, aT4, aT5, aT6, aT7)
	a = m.M
	if h1 == xt {
		atC = xt
		goto du
	}
	aT8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h1)
	a = m.M
	aT9 = m.Env.PyList_Append(m, d5, h1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h1
	Xp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Xp
	aUa = m.G1
	aUb = *(*int32)(unsafe.Add(a, uint32(aUa)+uint32(_consts[83])))
	h2 = Fn1001(m, aUb, b+100, -2147483647)
	a = m.M
	Xq = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < Xq {
		goto iu
	}
	Xr = Xq + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = Xr
	if Xr != 0 {
		goto iu
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
iu:
	if h2 == 0 {
		atC = Xp
		goto du
	}
	aUc = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aUd = m.G23
	aUe = m.G1
	Xs = *(*int32)(unsafe.Add(a, uint32(aUe)+uint32(_consts[84])))
	if aUc != aUd {
		goto vc
	}
	aUf = m.Env.PyDict_SetItem(m, ak, Xs, h2)
	a = m.M
	Xt = aUf
vd:
	if 0 <= Xt {
		goto ve
	}
	xu = 0
	f = 603
	e = ak
	g = d5
	h = xu
	i = xu
	j = h2
	k = cf
	l = xu
	n = dE
	goto b
vc:
	aUg = m.Env.PyObject_SetItem(m, ak, Xs, h2)
	a = m.M
	Xt = aUg
	goto vd
ve:
	Xu = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < Xu {
		goto iv
	}
	Xv = Xu + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = Xv
	if Xv != 0 {
		goto iv
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
iv:
	aUh = m.G1
	aUi = *(*int32)(unsafe.Add(a, uint32(aUh)+uint32(_consts[270])))
	fz = Fn1005(m, dE, aUi, cf, ak)
	a = m.M
	if fz == 0 {
		uW = xq
		uX = d5
		uY = 0
		goto ao
	}
	aUj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fz)
	a = m.M
	Fn1006(m, d5, fz)
	a = m.M
	Xw = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < Xw {
		goto iw
	}
	Xx = Xw + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = Xx
	if Xx != 0 {
		goto iw
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
iw:
	Xy = m.G1
	aUk = *(*int32)(unsafe.Add(a, uint32(Xy)+uint32(_consts[1])))
	aUl = *(*int32)(unsafe.Add(a, uint32(Xy)+uint32(_consts[270])))
	aUm = m.Env.PyDict_SetItem(m, aUk, aUl, fz)
	a = m.M
	if !(0 <= aUm) {
		s8 = 0
		f = xq
		e = ak
		g = s8
		h = s8
		i = s8
		j = fz
		k = cf
		l = s8
		n = dE
		goto b
	}
	Xz = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < Xz {
		goto ix
	}
	XA = Xz + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = XA
	if XA != 0 {
		goto ix
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
ix:
	XB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < XB {
		goto iy
	}
	XC = XB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = XC
	if XC != 0 {
		goto iy
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
iy:
	XD = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < XD {
		goto iz
	}
	XE = XD + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = XE
	if XE != 0 {
		goto iz
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
iz:
	XF = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < XF {
		goto iA
	}
	XG = XF + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = XG
	if XG != 0 {
		goto iA
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
iA:
	aUn = m.G1
	aUo = *(*int32)(unsafe.Add(a, uint32(aUn)+uint32(_consts[68])))
	ml = Fn998(m, aUo)
	a = m.M
	if ml == 0 {
		c = 1
		d = 627
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ml
	cg = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if cg == 0 {
		xv = 0
		r9 = 627
		sa = xv
		sb = xv
		sc = xv
		sd = ml
		goto a7
	}
	XH = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 1073741823 < XH {
		goto iB
	}
	XI = XH + -1
	*(*int32)(unsafe.Add(a, uint32(ml))) = XI
	if XI != 0 {
		goto iB
	}
	m.Env.X_Py_Dealloc(m, ml)
	a = m.M
iB:
	XJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < XJ {
		goto vf
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = XJ + 1
vf:
	ch = Fn1002(m, cg)
	a = m.M
	if ch == 0 {
		atO = 627
		zd = cg
		goto dm
	}
	XK = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < XK {
		goto iC
	}
	XL = XK + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = XL
	if XL != 0 {
		goto iC
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
iC:
	oT = 627
	dF = Fn1003(m, ch)
	a = m.M
	if dF == 0 {
		y0 = oT
		y1 = ch
		y2 = cg
		goto aN
	}
	XM = m.G1
	XN = *(*int32)(unsafe.Add(a, uint32(XM)+uint32(_consts[276])))
	aUp = *(*int32)(unsafe.Add(a, uint32(XM)+uint32(_consts[57])))
	al = Fn1004(m, dF, ch, XN, XN, aUp, 0)
	a = m.M
	if al == 0 {
		XO = 0
		ze = oT
		zf = ch
		zg = XO
		zh = XO
		zi = cg
		zj = dF
		goto aK
	}
	if ch == cg {
		goto vg
	}
	aUq = m.G1
	aUr = m.Env.PyDict_SetItemString(m, al, aUq+79663, cg)
	a = m.M
	if !(0 <= aUr) {
		y7 = oT
		y8 = ch
		y9 = 0
		za = cg
		zb = al
		zc = dF
		goto aL
	}
vg:
	XP = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < XP {
		goto iD
	}
	XQ = XP + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = XQ
	if XQ != 0 {
		goto iD
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
iD:
	aUs = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aUt = m.G23
	XR = m.G1
	XS = *(*int32)(unsafe.Add(a, uint32(XR)+uint32(_consts[277])))
	XT = *(*int32)(unsafe.Add(a, uint32(XR)+uint32(_consts[69])))
	if aUs != aUt {
		goto vh
	}
	aUu = m.Env.PyDict_SetItem(m, al, XT, XS)
	a = m.M
	XU = aUu
vi:
	XV = 0
	if XV <= XU {
		goto vj
	}
	yY = 629
	yZ = XV
	goto aO
vh:
	aUv = m.Env.PyObject_SetItem(m, al, XT, XS)
	a = m.M
	XU = aUv
	goto vi
vj:
	aUw = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aUx = m.G23
	aUy = m.G1
	XW = *(*int32)(unsafe.Add(a, uint32(aUy)+uint32(_consts[91])))
	if aUw != aUx {
		goto vk
	}
	aUz = m.G34
	aUA = m.Env.PyDict_SetItem(m, al, XW, aUz)
	a = m.M
	XX = aUA
vl:
	XY = 0
	if XY <= XX {
		goto vm
	}
	yY = 630
	yZ = XY
	goto aO
vk:
	aUB = m.G34
	aUC = m.Env.PyObject_SetItem(m, al, XW, aUB)
	a = m.M
	XX = aUC
	goto vl
vm:
	xw = 0
	oU = m.G1
	aUD = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[278])))
	aUE = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[57])))
	aUF = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[1])))
	aUG = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[279])))
	mm = Fn1000(m, oU+703008, xw, aUD, aUE, aUF, aUG)
	a = m.M
	if mm == xw {
		aty = xw
		goto dw
	}
	aUH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mm
	XZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = XZ
	aUI = m.G1
	aUJ = *(*int32)(unsafe.Add(a, uint32(aUI)+uint32(_consts[83])))
	h3 = Fn1001(m, aUJ, b+100, -2147483647)
	a = m.M
	X0 = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < X0 {
		goto iE
	}
	X1 = X0 + -1
	*(*int32)(unsafe.Add(a, uint32(mm))) = X1
	if X1 != 0 {
		goto iE
	}
	m.Env.X_Py_Dealloc(m, mm)
	a = m.M
iE:
	if h3 == 0 {
		aty = XZ
		goto dw
	}
	aUK = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aUL = m.G23
	aUM = m.G1
	X2 = *(*int32)(unsafe.Add(a, uint32(aUM)+uint32(_consts[84])))
	if aUK != aUL {
		goto vn
	}
	aUN = m.Env.PyDict_SetItem(m, al, X2, h3)
	a = m.M
	X3 = aUN
vo:
	if 0 <= X3 {
		goto vp
	}
	s9 = 0
	f = 632
	e = ch
	g = s9
	h = s9
	i = s9
	j = al
	k = dF
	l = s9
	n = h3
	goto b
vn:
	aUO = m.Env.PyObject_SetItem(m, al, X2, h3)
	a = m.M
	X3 = aUO
	goto vo
vp:
	X4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < X4 {
		goto iF
	}
	X5 = X4 + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = X5
	if X5 != 0 {
		goto iF
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
iF:
	xx = 0
	oV = m.G1
	aUP = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[280])))
	aUQ = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[57])))
	aUR = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[1])))
	aUS = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[281])))
	mn = Fn1000(m, oV+703024, xx, aUP, aUQ, aUR, aUS)
	a = m.M
	if mn == xx {
		atx = xx
		goto dx
	}
	aUT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mn
	X6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X6
	aUU = m.G1
	aUV = *(*int32)(unsafe.Add(a, uint32(aUU)+uint32(_consts[83])))
	h4 = Fn1001(m, aUV, b+100, -2147483647)
	a = m.M
	X7 = *(*int32)(unsafe.Add(a, uint32(mn)))
	if 1073741823 < X7 {
		goto iG
	}
	X8 = X7 + -1
	*(*int32)(unsafe.Add(a, uint32(mn))) = X8
	if X8 != 0 {
		goto iG
	}
	m.Env.X_Py_Dealloc(m, mn)
	a = m.M
iG:
	if h4 == 0 {
		atx = X6
		goto dx
	}
	aUW = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aUX = m.G23
	aUY = m.G1
	X9 = *(*int32)(unsafe.Add(a, uint32(aUY)+uint32(_consts[208])))
	if aUW != aUX {
		goto vq
	}
	aUZ = m.Env.PyDict_SetItem(m, al, X9, h4)
	a = m.M
	Ya = aUZ
vr:
	if 0 <= Ya {
		goto vs
	}
	ta = 0
	f = 639
	e = ch
	g = ta
	h = ta
	i = ta
	j = al
	k = dF
	l = ta
	n = h4
	goto b
vq:
	aU0 = m.Env.PyObject_SetItem(m, al, X9, h4)
	a = m.M
	Ya = aU0
	goto vr
vs:
	Yb = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < Yb {
		goto iH
	}
	Yc = Yb + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = Yc
	if Yc != 0 {
		goto iH
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
iH:
	aU1 = m.G1
	aU2 = *(*int32)(unsafe.Add(a, uint32(aU1)+uint32(_consts[276])))
	h5 = Fn1005(m, dF, aU2, ch, al)
	a = m.M
	if h5 == 0 {
		yY = oT
		yZ = 0
		goto aO
	}
	aU3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h5)
	a = m.M
	Yd = m.G1
	aU4 = *(*int32)(unsafe.Add(a, uint32(Yd)+uint32(_consts[1])))
	aU5 = *(*int32)(unsafe.Add(a, uint32(Yd)+uint32(_consts[276])))
	aU6 = m.Env.PyDict_SetItem(m, aU4, aU5, h5)
	a = m.M
	if !(0 <= aU6) {
		tb = 0
		f = oT
		e = ch
		g = tb
		h = tb
		i = tb
		j = al
		k = dF
		l = tb
		n = h5
		goto b
	}
	Ye = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < Ye {
		goto iI
	}
	Yf = Ye + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = Yf
	if Yf != 0 {
		goto iI
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
iI:
	Yg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < Yg {
		goto iJ
	}
	Yh = Yg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = Yh
	if Yh != 0 {
		goto iJ
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
iJ:
	Yi = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < Yi {
		goto iK
	}
	Yj = Yi + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = Yj
	if Yj != 0 {
		goto iK
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
iK:
	Yk = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < Yk {
		goto iL
	}
	Yl = Yk + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = Yl
	if Yl != 0 {
		goto iL
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
iL:
	aU7 = m.G1
	aU8 = *(*int32)(unsafe.Add(a, uint32(aU7)+uint32(_consts[68])))
	mo = Fn998(m, aU8)
	a = m.M
	if mo == 0 {
		c = 1
		d = 663
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mo
	Ym = 0
	bD = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if bD == 0 {
		jU = 663
		jV = mo
		jW = Ym
		goto K
	}
	Yn = *(*int32)(unsafe.Add(a, uint32(mo)))
	if 1073741823 < Yn {
		goto iM
	}
	Yo = Yn + -1
	*(*int32)(unsafe.Add(a, uint32(mo))) = Yo
	if Yo != 0 {
		goto iM
	}
	m.Env.X_Py_Dealloc(m, mo)
	a = m.M
iM:
	Yp = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < Yp {
		goto vt
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = Yp + 1
vt:
	bE = Fn1002(m, bD)
	a = m.M
	if bE == 0 {
		oW = 0
		f = 663
		e = bD
		g = oW
		h = oW
		i = oW
		j = oW
		k = bD
		l = oW
		n = Ym
		goto b
	}
	Yq = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < Yq {
		goto iN
	}
	Yr = Yq + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = Yr
	if Yr != 0 {
		goto iN
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
iN:
	da = Fn1003(m, bE)
	a = m.M
	if da == 0 {
		oX = 0
		aT = 663
		aU = oX
		aV = oX
		aW = oX
		aX = bE
		aY = oX
		aZ = bD
		a0 = oX
		goto k
	}
	oY = 663
	Ys = m.G1
	Yt = *(*int32)(unsafe.Add(a, uint32(Ys)+uint32(_consts[282])))
	aU9 = *(*int32)(unsafe.Add(a, uint32(Ys)+uint32(_consts[57])))
	ai = Fn1004(m, da, bE, Yt, Yt, aU9, 0)
	a = m.M
	if ai != 0 {
		goto vu
	}
	yp = oY
	yq = da
	yr = 0
	ys = bE
	yt = bD
iO:
	asv = 0
	eI = yp
	eJ = yq
	eK = asv
	eL = yr
	eM = ys
	eN = yt
	eO = asv
	goto v
aU:
	asx = m.G1
	bhQ = *(*int32)(unsafe.Add(a, uint32(yA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = asx + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bhQ
	bhR = m.G26
	bhS = *(*int32)(unsafe.Add(a, uint32(bhR)))
	bhT = m.Env.PyErr_Format(m, bhS, asx+26051, b+32)
	a = m.M
	asy = yx
	asz = yy
	asA = yz
	asB = yB
	goto cI
iP:
	c = 1
	d = 1016
	goto a
aV:
	asw = 0
	kk = alJ
	kl = yu
	km = eU
	kn = 0
	fj = m3
	ko = yv
	kp = yw
	kq = asw
	kr = asw
	goto M
iQ:
	c = 1
	d = 1018
	goto a
iR:
	c = 1
	d = 1019
	goto a
vu:
	if bE == bD {
		goto vv
	}
	aVa = m.G1
	aVb = m.Env.PyDict_SetItemString(m, ai, aVa+79663, bD)
	a = m.M
	if !(0 <= aVb) {
		Yu = 0
		y = oY
		z = da
		A = Yu
		B = Yu
		C = bE
		D = bD
		E = ai
		goto d
	}
vv:
	Yv = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < Yv {
		goto iS
	}
	Yw = Yv + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = Yw
	if Yw != 0 {
		goto iS
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
iS:
	Yx = 0
	eQ = m.Env.PyList_New(m, Yx)
	a = m.M
	if eQ == Yx {
		dj = oY
		dk = da
		dl = bE
		dm = ai
		goto q
	}
	aVc = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aVd = m.G23
	Yy = m.G1
	Yz = *(*int32)(unsafe.Add(a, uint32(Yy)+uint32(_consts[283])))
	YA = *(*int32)(unsafe.Add(a, uint32(Yy)+uint32(_consts[69])))
	if aVc != aVd {
		goto vw
	}
	aVe = m.Env.PyDict_SetItem(m, ai, YA, Yz)
	a = m.M
	YB = aVe
vx:
	YC = 0
	if YC <= YB {
		goto vy
	}
	yV = 665
	yW = YC
	goto aP
vw:
	aVf = m.Env.PyObject_SetItem(m, ai, YA, Yz)
	a = m.M
	YB = aVf
	goto vx
vy:
	aVg = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aVh = m.G23
	aVi = m.G1
	YD = *(*int32)(unsafe.Add(a, uint32(aVi)+uint32(_consts[91])))
	if aVg != aVh {
		goto vz
	}
	aVj = m.G34
	aVk = m.Env.PyDict_SetItem(m, ai, YD, aVj)
	a = m.M
	YE = aVk
vA:
	YF = 0
	if YF <= YE {
		goto vB
	}
	yV = 666
	yW = YF
	goto aP
vz:
	aVl = m.G34
	aVm = m.Env.PyObject_SetItem(m, ai, YD, aVl)
	a = m.M
	YE = aVm
	goto vA
vB:
	oZ = m.G1
	YG = 0
	aVn = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[284])))
	aVo = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[57])))
	aVp = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[1])))
	aVq = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[285])))
	h6 = Fn1000(m, oZ+703040, YG, aVn, aVo, aVp, aVq)
	a = m.M
	if h6 == YG {
		goto dz
	}
	aVr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h6)
	a = m.M
	aVs = m.Env.PyList_Append(m, eQ, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h6
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aVt = m.G1
	aVu = *(*int32)(unsafe.Add(a, uint32(aVt)+uint32(_consts[83])))
	h7 = Fn1001(m, aVu, b+100, -2147483647)
	a = m.M
	YH = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < YH {
		goto iT
	}
	YI = YH + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = YI
	if YI != 0 {
		goto iT
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
iT:
	if h7 == 0 {
		goto dz
	}
	aVv = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aVw = m.G23
	aVx = m.G1
	YJ = *(*int32)(unsafe.Add(a, uint32(aVx)+uint32(_consts[211])))
	if aVv != aVw {
		goto vC
	}
	aVy = m.Env.PyDict_SetItem(m, ai, YJ, h7)
	a = m.M
	YK = aVy
vD:
	if 0 <= YK {
		goto vE
	}
	y = 668
	z = da
	A = h7
	B = 0
	C = bE
	D = eQ
	E = ai
	goto d
vC:
	aVz = m.Env.PyObject_SetItem(m, ai, YJ, h7)
	a = m.M
	YK = aVz
	goto vD
vE:
	YL = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < YL {
		goto iU
	}
	YM = YL + -1
	*(*int32)(unsafe.Add(a, uint32(h7))) = YM
	if YM != 0 {
		goto iU
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
iU:
	o0 = m.G1
	YN = 0
	aVA = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[286])))
	aVB = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[57])))
	aVC = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[1])))
	aVD = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[287])))
	mp = Fn1000(m, o0+703056, YN, aVA, aVB, aVC, aVD)
	a = m.M
	if mp == YN {
		goto dA
	}
	aVE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mp
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aVF = m.G1
	aVG = *(*int32)(unsafe.Add(a, uint32(aVF)+uint32(_consts[83])))
	h8 = Fn1001(m, aVG, b+100, -2147483647)
	a = m.M
	YO = *(*int32)(unsafe.Add(a, uint32(mp)))
	if 1073741823 < YO {
		goto iV
	}
	YP = YO + -1
	*(*int32)(unsafe.Add(a, uint32(mp))) = YP
	if YP != 0 {
		goto iV
	}
	m.Env.X_Py_Dealloc(m, mp)
	a = m.M
iV:
	if h8 == 0 {
		goto dA
	}
	aVH = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aVI = m.G23
	aVJ = m.G1
	YQ = *(*int32)(unsafe.Add(a, uint32(aVJ)+uint32(_consts[288])))
	if aVH != aVI {
		goto vF
	}
	aVK = m.Env.PyDict_SetItem(m, ai, YQ, h8)
	a = m.M
	YR = aVK
vG:
	if 0 <= YR {
		goto vH
	}
	y = 672
	z = da
	A = h8
	B = 0
	C = bE
	D = eQ
	E = ai
	goto d
vF:
	aVL = m.Env.PyObject_SetItem(m, ai, YQ, h8)
	a = m.M
	YR = aVL
	goto vG
vH:
	YS = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < YS {
		goto iW
	}
	YT = YS + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = YT
	if YT != 0 {
		goto iW
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
iW:
	aVM = m.G1
	aVN = *(*int32)(unsafe.Add(a, uint32(aVM)+uint32(_consts[282])))
	fA = Fn1005(m, da, aVN, bE, ai)
	a = m.M
	if fA == 0 {
		yV = oY
		yW = 0
		goto aP
	}
	aVO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fA)
	a = m.M
	Fn1006(m, eQ, fA)
	a = m.M
	YU = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < YU {
		goto iX
	}
	YV = YU + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = YV
	if YV != 0 {
		goto iX
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
iX:
	YW = m.G1
	aVP = *(*int32)(unsafe.Add(a, uint32(YW)+uint32(_consts[1])))
	aVQ = *(*int32)(unsafe.Add(a, uint32(YW)+uint32(_consts[282])))
	aVR = m.Env.PyDict_SetItem(m, aVP, aVQ, fA)
	a = m.M
	if !(0 <= aVR) {
		YX = 0
		y = oY
		z = da
		A = fA
		B = YX
		C = bE
		D = YX
		E = ai
		goto d
	}
	YY = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < YY {
		goto iY
	}
	YZ = YY + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = YZ
	if YZ != 0 {
		goto iY
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
iY:
	Y0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < Y0 {
		goto iZ
	}
	Y1 = Y0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = Y1
	if Y1 != 0 {
		goto iZ
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
iZ:
	Y2 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < Y2 {
		goto i0
	}
	Y3 = Y2 + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = Y3
	if Y3 != 0 {
		goto i0
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
i0:
	Y4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < Y4 {
		goto i1
	}
	Y5 = Y4 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = Y5
	if Y5 != 0 {
		goto i1
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
i1:
	aVS = m.G1
	aVT = *(*int32)(unsafe.Add(a, uint32(aVS)+uint32(_consts[68])))
	mq = Fn998(m, aVT)
	a = m.M
	if mq == 0 {
		c = 1
		d = 679
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mq
	ci = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if ci == 0 {
		eW = 679
		eX = mq
		goto y
	}
	Y6 = *(*int32)(unsafe.Add(a, uint32(mq)))
	if 1073741823 < Y6 {
		goto i2
	}
	Y7 = Y6 + -1
	*(*int32)(unsafe.Add(a, uint32(mq))) = Y7
	if Y7 != 0 {
		goto i2
	}
	m.Env.X_Py_Dealloc(m, mq)
	a = m.M
i2:
	Y8 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < Y8 {
		goto vI
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = Y8 + 1
vI:
	tc = 679
	cj = Fn1002(m, ci)
	a = m.M
	if cj == 0 {
		yU = tc
		uV = ci
		goto aQ
	}
	Y9 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < Y9 {
		goto i3
	}
	Za = Y9 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = Za
	if Za != 0 {
		goto i3
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
i3:
	dG = Fn1003(m, cj)
	a = m.M
	if dG == 0 {
		yR = tc
		yS = ci
		yT = cj
		goto aR
	}
	Zb = m.G1
	Zc = *(*int32)(unsafe.Add(a, uint32(Zb)+uint32(_consts[289])))
	aVU = *(*int32)(unsafe.Add(a, uint32(Zb)+uint32(_consts[57])))
	Zd = 0
	aC = Fn1004(m, dG, cj, Zc, Zc, aVU, Zd)
	a = m.M
	if aC == Zd {
		dj = tc
		dk = ci
		dl = dG
		dm = cj
		goto q
	}
	if cj == ci {
		goto vJ
	}
	aVV = m.G1
	aVW = m.Env.PyDict_SetItemString(m, aC, aVV+79663, ci)
	a = m.M
	if aVW < 0 {
		eD = tc
		eE = ci
		eF = aC
		eG = dG
		eH = cj
		goto w
	}
vJ:
	Ze = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < Ze {
		goto i4
	}
	Zf = Ze + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = Zf
	if Zf != 0 {
		goto i4
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
i4:
	aVX = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aVY = m.G23
	Zg = m.G1
	Zh = *(*int32)(unsafe.Add(a, uint32(Zg)+uint32(_consts[290])))
	Zi = *(*int32)(unsafe.Add(a, uint32(Zg)+uint32(_consts[69])))
	if aVX != aVY {
		goto vK
	}
	aVZ = m.Env.PyDict_SetItem(m, aC, Zi, Zh)
	a = m.M
	Zj = aVZ
vL:
	Zk = 0
	if Zk <= Zj {
		goto vM
	}
	bR = 681
	bS = aC
	bT = dG
	bU = Zk
	bV = cj
	goto j
vK:
	aV0 = m.Env.PyObject_SetItem(m, aC, Zi, Zh)
	a = m.M
	Zj = aV0
	goto vL
vM:
	aV1 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aV2 = m.G23
	aV3 = m.G1
	Zl = *(*int32)(unsafe.Add(a, uint32(aV3)+uint32(_consts[291])))
	if aV1 != aV2 {
		goto vN
	}
	aV4 = m.G5
	aV5 = m.Env.PyDict_SetItem(m, aC, Zl, aV4)
	a = m.M
	Zm = aV5
vO:
	Zn = 0
	if Zn <= Zm {
		goto vP
	}
	bR = 682
	bS = aC
	bT = dG
	bU = Zn
	bV = cj
	goto j
vN:
	aV6 = m.G5
	aV7 = m.Env.PyObject_SetItem(m, aC, Zl, aV6)
	a = m.M
	Zm = aV7
	goto vO
vP:
	aV8 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aV9 = m.G23
	aWa = m.G1
	Zo = *(*int32)(unsafe.Add(a, uint32(aWa)+uint32(_consts[292])))
	if aV8 != aV9 {
		goto vQ
	}
	aWb = m.G5
	aWc = m.Env.PyDict_SetItem(m, aC, Zo, aWb)
	a = m.M
	Zp = aWc
vR:
	xy = 0
	if xy <= Zp {
		goto vS
	}
	bR = 683
	bS = aC
	bT = dG
	bU = xy
	bV = cj
	goto j
vQ:
	aWd = m.G5
	aWe = m.Env.PyObject_SetItem(m, aC, Zo, aWd)
	a = m.M
	Zp = aWe
	goto vR
vS:
	aWf = m.G1
	aWg = *(*int32)(unsafe.Add(a, uint32(aWf)+uint32(_consts[289])))
	h9 = Fn1005(m, dG, aWg, cj, aC)
	a = m.M
	if h9 == 0 {
		bR = 679
		bS = aC
		bT = dG
		bU = xy
		bV = cj
		goto j
	}
	aWh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h9)
	a = m.M
	Zq = 0
	Zr = m.G1
	aWi = *(*int32)(unsafe.Add(a, uint32(Zr)+uint32(_consts[1])))
	aWj = *(*int32)(unsafe.Add(a, uint32(Zr)+uint32(_consts[289])))
	aWk = m.Env.PyDict_SetItem(m, aWi, aWj, h9)
	a = m.M
	if !(Zq <= aWk) {
		ne = 679
		nf = h9
		ng = aC
		nh = dG
		ni = Zq
		nj = cj
		goto Q
	}
	Zs = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < Zs {
		goto i5
	}
	Zt = Zs + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = Zt
	if Zt != 0 {
		goto i5
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
i5:
	Zu = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < Zu {
		goto i6
	}
	Zv = Zu + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = Zv
	if Zv != 0 {
		goto i6
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
i6:
	Zw = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < Zw {
		goto i7
	}
	Zx = Zw + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = Zx
	if Zx != 0 {
		goto i7
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
i7:
	Zy = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < Zy {
		goto i8
	}
	Zz = Zy + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = Zz
	if Zz != 0 {
		goto i8
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
i8:
	aWl = m.G1
	aWm = *(*int32)(unsafe.Add(a, uint32(aWl)+uint32(_consts[68])))
	mr = Fn998(m, aWm)
	a = m.M
	if mr == 0 {
		c = 1
		d = 686
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mr
	ck = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if ck == 0 {
		rq = 686
		rr = mr
		goto ak
	}
	ZA = *(*int32)(unsafe.Add(a, uint32(mr)))
	if 1073741823 < ZA {
		goto i9
	}
	ZB = ZA + -1
	*(*int32)(unsafe.Add(a, uint32(mr))) = ZB
	if ZB != 0 {
		goto i9
	}
	m.Env.X_Py_Dealloc(m, mr)
	a = m.M
i9:
	ZC = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ZC {
		goto vT
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ZC + 1
vT:
	xz = 686
	aD = Fn1002(m, ck)
	a = m.M
	if aD == 0 {
		uU = xz
		qO = ck
		goto ap
	}
	ZD = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ZD {
		goto ja
	}
	ZE = ZD + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ZE
	if ZE != 0 {
		goto ja
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ja:
	a6 = Fn1003(m, aD)
	a = m.M
	if a6 == 0 {
		qW = xz
		qX = aD
		qY = ck
		goto aa
	}
	ZF = m.G1
	ZG = *(*int32)(unsafe.Add(a, uint32(ZF)+uint32(_consts[293])))
	aWn = *(*int32)(unsafe.Add(a, uint32(ZF)+uint32(_consts[57])))
	ZH = 0
	I = Fn1004(m, a6, aD, ZG, ZG, aWn, ZH)
	a = m.M
	if I == ZH {
		fc = xz
		fd = aD
		fe = ck
		ff = a6
		goto B
	}
	if aD == ck {
		goto vU
	}
	ZI = 0
	aWo = m.G1
	aWp = m.Env.PyDict_SetItemString(m, I, aWo+79663, ck)
	a = m.M
	if !(ZI <= aWp) {
		ne = 686
		nf = I
		ng = aD
		nh = ck
		ni = ZI
		nj = a6
		goto Q
	}
vU:
	ZJ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ZJ {
		goto jb
	}
	ZK = ZJ + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ZK
	if ZK != 0 {
		goto jb
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
jb:
	aWq = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aWr = m.G23
	ZL = m.G1
	ZM = *(*int32)(unsafe.Add(a, uint32(ZL)+uint32(_consts[294])))
	ZN = *(*int32)(unsafe.Add(a, uint32(ZL)+uint32(_consts[69])))
	if aWq != aWr {
		goto vV
	}
	aWs = m.Env.PyDict_SetItem(m, I, ZN, ZM)
	a = m.M
	ZO = aWs
vW:
	ZP = 0
	if ZP <= ZO {
		goto vX
	}
	eg = 688
	eh = I
	ei = aD
	ej = ZP
	ek = a6
	goto s
vV:
	aWt = m.Env.PyObject_SetItem(m, I, ZN, ZM)
	a = m.M
	ZO = aWt
	goto vW
vX:
	aWu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aWv = m.G23
	aWw = m.G1
	ZQ = *(*int32)(unsafe.Add(a, uint32(aWw)+uint32(_consts[295])))
	if aWu != aWv {
		goto vY
	}
	aWx = m.G34
	aWy = m.Env.PyDict_SetItem(m, I, ZQ, aWx)
	a = m.M
	ZR = aWy
vZ:
	ZS = 0
	if ZS <= ZR {
		goto v0
	}
	eg = 689
	eh = I
	ei = aD
	ej = ZS
	ek = a6
	goto s
vY:
	aWz = m.G34
	aWA = m.Env.PyObject_SetItem(m, I, ZQ, aWz)
	a = m.M
	ZR = aWA
	goto vZ
v0:
	aWB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aWC = m.G23
	aWD = m.G1
	ZT = *(*int32)(unsafe.Add(a, uint32(aWD)+uint32(_consts[296])))
	if aWB != aWC {
		goto v1
	}
	aWE = m.G34
	aWF = m.Env.PyDict_SetItem(m, I, ZT, aWE)
	a = m.M
	ZU = aWF
v2:
	ZV = 0
	if ZV <= ZU {
		goto v3
	}
	eg = 690
	eh = I
	ei = aD
	ej = ZV
	ek = a6
	goto s
v1:
	aWG = m.G34
	aWH = m.Env.PyObject_SetItem(m, I, ZT, aWG)
	a = m.M
	ZU = aWH
	goto v2
v3:
	aWI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aWJ = m.G23
	ZW = m.G1
	ZX = *(*int32)(unsafe.Add(a, uint32(ZW)+uint32(_consts[297])))
	ZY = *(*int32)(unsafe.Add(a, uint32(ZW)+uint32(_consts[132])))
	if aWI != aWJ {
		goto v4
	}
	aWK = m.Env.PyDict_SetItem(m, I, ZY, ZX)
	a = m.M
	ZZ = aWK
v5:
	Z0 = 0
	if Z0 <= ZZ {
		goto v6
	}
	eg = 691
	eh = I
	ei = aD
	ej = Z0
	ek = a6
	goto s
v4:
	aWL = m.Env.PyObject_SetItem(m, I, ZY, ZX)
	a = m.M
	ZZ = aWL
	goto v5
v6:
	xA = 0
	o1 = m.G1
	aWM = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[298])))
	aWN = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[57])))
	aWO = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[1])))
	aWP = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[299])))
	ms = Fn1000(m, o1+703072, xA, aWM, aWN, aWO, aWP)
	a = m.M
	if ms == xA {
		atq = xA
		goto dB
	}
	aWQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ms)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ms
	Z1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z1
	aWR = m.G1
	aWS = *(*int32)(unsafe.Add(a, uint32(aWR)+uint32(_consts[83])))
	ia = Fn1001(m, aWS, b+100, -2147483647)
	a = m.M
	Z2 = *(*int32)(unsafe.Add(a, uint32(ms)))
	if 1073741823 < Z2 {
		goto jc
	}
	Z3 = Z2 + -1
	*(*int32)(unsafe.Add(a, uint32(ms))) = Z3
	if Z3 != 0 {
		goto jc
	}
	m.Env.X_Py_Dealloc(m, ms)
	a = m.M
jc:
	if ia == 0 {
		atq = Z1
		goto dB
	}
	aWT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aWU = m.G23
	aWV = m.G1
	Z4 = *(*int32)(unsafe.Add(a, uint32(aWV)+uint32(_consts[300])))
	if aWT != aWU {
		goto v7
	}
	aWW = m.Env.PyDict_SetItem(m, I, Z4, ia)
	a = m.M
	Z5 = aWW
v8:
	if 0 <= Z5 {
		goto v9
	}
	td = 0
	f = 693
	e = I
	g = aD
	h = td
	i = td
	j = ia
	k = td
	l = td
	n = a6
	goto b
v7:
	aWX = m.Env.PyObject_SetItem(m, I, Z4, ia)
	a = m.M
	Z5 = aWX
	goto v8
v9:
	Z6 = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < Z6 {
		goto jd
	}
	Z7 = Z6 + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = Z7
	if Z7 != 0 {
		goto jd
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
jd:
	xB = 0
	o2 = m.G1
	aWY = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[301])))
	aWZ = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[57])))
	aW0 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[1])))
	aW1 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[302])))
	mt = Fn1000(m, o2+703088, xB, aWY, aWZ, aW0, aW1)
	a = m.M
	if mt == xB {
		atp = xB
		goto dC
	}
	aW2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mt
	Z8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z8
	aW3 = m.G1
	aW4 = *(*int32)(unsafe.Add(a, uint32(aW3)+uint32(_consts[83])))
	ib = Fn1001(m, aW4, b+100, -2147483647)
	a = m.M
	Z9 = *(*int32)(unsafe.Add(a, uint32(mt)))
	if 1073741823 < Z9 {
		goto je
	}
	aaa = Z9 + -1
	*(*int32)(unsafe.Add(a, uint32(mt))) = aaa
	if aaa != 0 {
		goto je
	}
	m.Env.X_Py_Dealloc(m, mt)
	a = m.M
je:
	if ib == 0 {
		atp = Z8
		goto dC
	}
	aW5 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aW6 = m.G23
	aW7 = m.G1
	aab = *(*int32)(unsafe.Add(a, uint32(aW7)+uint32(_consts[303])))
	if aW5 != aW6 {
		goto wa
	}
	aW8 = m.Env.PyDict_SetItem(m, I, aab, ib)
	a = m.M
	aac = aW8
wb:
	if 0 <= aac {
		goto wc
	}
	te = 0
	f = 699
	e = I
	g = aD
	h = te
	i = te
	j = ib
	k = te
	l = te
	n = a6
	goto b
wa:
	aW9 = m.Env.PyObject_SetItem(m, I, aab, ib)
	a = m.M
	aac = aW9
	goto wb
wc:
	aad = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < aad {
		goto jf
	}
	aae = aad + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = aae
	if aae != 0 {
		goto jf
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
jf:
	aaf = 686
	aXa = m.G1
	aXb = *(*int32)(unsafe.Add(a, uint32(aXa)+uint32(_consts[293])))
	ic = Fn1005(m, a6, aXb, aD, I)
	a = m.M
	if ic == 0 {
		atl = aaf
		atm = I
		atn = aD
		ato = a6
		goto dD
	}
	aXc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ic)
	a = m.M
	aag = m.G1
	aXd = *(*int32)(unsafe.Add(a, uint32(aag)+uint32(_consts[1])))
	aXe = *(*int32)(unsafe.Add(a, uint32(aag)+uint32(_consts[293])))
	aXf = m.Env.PyDict_SetItem(m, aXd, aXe, ic)
	a = m.M
	if !(0 <= aXf) {
		tf = 0
		f = aaf
		e = I
		g = aD
		h = tf
		i = tf
		j = ic
		k = tf
		l = tf
		n = a6
		goto b
	}
	aah = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < aah {
		goto jg
	}
	aai = aah + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = aai
	if aai != 0 {
		goto jg
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
jg:
	aaj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aaj {
		goto jh
	}
	aak = aaj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aak
	if aak != 0 {
		goto jh
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
jh:
	aal = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < aal {
		goto ji
	}
	aam = aal + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = aam
	if aam != 0 {
		goto ji
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ji:
	aan = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aan {
		goto jj
	}
	aao = aan + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aao
	if aao != 0 {
		goto jj
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
jj:
	aXg = m.G1
	aXh = *(*int32)(unsafe.Add(a, uint32(aXg)+uint32(_consts[293])))
	mu = Fn998(m, aXh)
	a = m.M
	if mu == 0 {
		c = 1
		d = 714
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mu
	cl = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if cl == 0 {
		qM = 714
		qN = mu
		goto ac
	}
	aap = *(*int32)(unsafe.Add(a, uint32(mu)))
	if 1073741823 < aap {
		goto jk
	}
	aaq = aap + -1
	*(*int32)(unsafe.Add(a, uint32(mu))) = aaq
	if aaq != 0 {
		goto jk
	}
	m.Env.X_Py_Dealloc(m, mu)
	a = m.M
jk:
	aar = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aar {
		goto wd
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = aar + 1
wd:
	db = Fn1002(m, cl)
	a = m.M
	if db == 0 {
		uT = 714
		qL = cl
		goto aq
	}
	aas = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aas {
		goto jl
	}
	aat = aas + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = aat
	if aat != 0 {
		goto jl
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
jl:
	o3 = 714
	ex = Fn1003(m, db)
	a = m.M
	if ex == 0 {
		y0 = o3
		y1 = db
		y2 = cl
		goto aN
	}
	aau = m.G1
	aav = *(*int32)(unsafe.Add(a, uint32(aau)+uint32(_consts[304])))
	aXi = *(*int32)(unsafe.Add(a, uint32(aau)+uint32(_consts[57])))
	aaw = 0
	dH = Fn1004(m, ex, db, aav, aav, aXi, aaw)
	a = m.M
	if dH == aaw {
		uP = o3
		uQ = db
		uR = ex
		uS = cl
		goto ar
	}
	if db == cl {
		goto we
	}
	aXj = m.G1
	aXk = m.Env.PyDict_SetItemString(m, dH, aXj+79663, cl)
	a = m.M
	if aXk < 0 {
		uK = o3
		uL = db
		uM = ex
		uN = cl
		uO = dH
		goto as
	}
we:
	aax = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aax {
		goto jm
	}
	aay = aax + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = aay
	if aay != 0 {
		goto jm
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
jm:
	aXl = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	aXm = m.G23
	aaz = m.G1
	aaA = *(*int32)(unsafe.Add(a, uint32(aaz)+uint32(_consts[305])))
	aaB = *(*int32)(unsafe.Add(a, uint32(aaz)+uint32(_consts[69])))
	if aXl != aXm {
		goto wf
	}
	aXn = m.Env.PyDict_SetItem(m, dH, aaB, aaA)
	a = m.M
	aaC = aXn
wg:
	xC = 0
	if xC <= aaC {
		goto wh
	}
	uF = 716
	uG = db
	uH = ex
	uI = dH
	uJ = xC
	goto at
wf:
	aXo = m.Env.PyObject_SetItem(m, dH, aaB, aaA)
	a = m.M
	aaC = aXo
	goto wg
wh:
	aXp = m.G1
	aXq = *(*int32)(unsafe.Add(a, uint32(aXp)+uint32(_consts[304])))
	id = Fn1005(m, ex, aXq, db, dH)
	a = m.M
	if id == 0 {
		jP = o3
		jQ = db
		jR = ex
		jS = dH
		jT = xC
		goto L
	}
	aXr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, id)
	a = m.M
	aaD = m.G1
	aXs = *(*int32)(unsafe.Add(a, uint32(aaD)+uint32(_consts[1])))
	aXt = *(*int32)(unsafe.Add(a, uint32(aaD)+uint32(_consts[304])))
	aXu = m.Env.PyDict_SetItem(m, aXs, aXt, id)
	a = m.M
	if !(0 <= aXu) {
		tg = 0
		f = o3
		e = db
		g = ex
		h = tg
		i = tg
		j = dH
		k = tg
		l = tg
		n = id
		goto b
	}
	aaE = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < aaE {
		goto jn
	}
	aaF = aaE + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = aaF
	if aaF != 0 {
		goto jn
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
jn:
	aaG = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < aaG {
		goto jo
	}
	aaH = aaG + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = aaH
	if aaH != 0 {
		goto jo
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
jo:
	aaI = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < aaI {
		goto jp
	}
	aaJ = aaI + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = aaJ
	if aaJ != 0 {
		goto jp
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
jp:
	aaK = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aaK {
		goto jq
	}
	aaL = aaK + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = aaL
	if aaL != 0 {
		goto jq
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
jq:
	aXv = m.G1
	aXw = *(*int32)(unsafe.Add(a, uint32(aXv)+uint32(_consts[68])))
	mv = Fn998(m, aXw)
	a = m.M
	if mv == 0 {
		c = 1
		d = 719
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mv
	aaM = 0
	cm = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if cm == 0 {
		jU = 719
		jV = mv
		jW = aaM
		goto K
	}
	aaN = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 1073741823 < aaN {
		goto jr
	}
	aaO = aaN + -1
	*(*int32)(unsafe.Add(a, uint32(mv))) = aaO
	if aaO != 0 {
		goto jr
	}
	m.Env.X_Py_Dealloc(m, mv)
	a = m.M
jr:
	aaP = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aaP {
		goto wi
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = aaP + 1
wi:
	cn = Fn1002(m, cm)
	a = m.M
	if cn == 0 {
		uD = 719
		qJ = cm
		uE = aaM
		goto au
	}
	aaQ = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aaQ {
		goto js
	}
	aaR = aaQ + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = aaR
	if aaR != 0 {
		goto js
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
js:
	dI = Fn1003(m, cn)
	a = m.M
	if dI == 0 {
		jX = 719
		jY = cm
		jZ = 0
		j0 = cn
		goto J
	}
	th = 719
	aaS = m.G1
	aaT = *(*int32)(unsafe.Add(a, uint32(aaS)+uint32(_consts[306])))
	aXx = *(*int32)(unsafe.Add(a, uint32(aaS)+uint32(_consts[57])))
	aaU = 0
	a7 = Fn1004(m, dI, cn, aaT, aaT, aXx, aaU)
	a = m.M
	if a7 == aaU {
		nl = th
		nm = dI
		nn = cm
		no = cn
		goto P
	}
	if cn == cm {
		goto wj
	}
	aXy = m.G1
	aXz = m.Env.PyDict_SetItemString(m, a7, aXy+79663, cm)
	a = m.M
	if aXz < 0 {
		X = th
		Y = dI
		Z = cm
		aa = cn
		ab = a7
		goto f
	}
wj:
	aaV = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aaV {
		goto jt
	}
	aaW = aaV + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = aaW
	if aaW != 0 {
		goto jt
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
jt:
	aXA = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	aXB = m.G23
	aaX = m.G1
	aaY = *(*int32)(unsafe.Add(a, uint32(aaX)+uint32(_consts[307])))
	aaZ = *(*int32)(unsafe.Add(a, uint32(aaX)+uint32(_consts[69])))
	if aXA != aXB {
		goto wk
	}
	aXC = m.Env.PyDict_SetItem(m, a7, aaZ, aaY)
	a = m.M
	aa0 = aXC
wl:
	aa1 = 0
	if aa1 <= aa0 {
		goto wm
	}
	j6 = 721
	j7 = dI
	j8 = aa1
	j9 = 0
	ka = cn
	kb = a7
	goto H
wk:
	aXD = m.Env.PyObject_SetItem(m, a7, aaZ, aaY)
	a = m.M
	aa0 = aXD
	goto wl
wm:
	o4 = m.G1
	aa2 = 0
	aXE = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[308])))
	aXF = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[57])))
	aXG = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[1])))
	aXH = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[309])))
	mw = Fn1000(m, o4+703104, aa2, aXE, aXF, aXG, aXH)
	a = m.M
	if mw == aa2 {
		goto dE
	}
	aXI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mw
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aXJ = m.G1
	aXK = *(*int32)(unsafe.Add(a, uint32(aXJ)+uint32(_consts[83])))
	ie = Fn1001(m, aXK, b+100, -2147483647)
	a = m.M
	aa3 = *(*int32)(unsafe.Add(a, uint32(mw)))
	if 1073741823 < aa3 {
		goto ju
	}
	aa4 = aa3 + -1
	*(*int32)(unsafe.Add(a, uint32(mw))) = aa4
	if aa4 != 0 {
		goto ju
	}
	m.Env.X_Py_Dealloc(m, mw)
	a = m.M
ju:
	if ie == 0 {
		goto dE
	}
	aXL = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	aXM = m.G23
	aXN = m.G1
	aa5 = *(*int32)(unsafe.Add(a, uint32(aXN)+uint32(_consts[144])))
	if aXL != aXM {
		goto wn
	}
	aXO = m.Env.PyDict_SetItem(m, a7, aa5, ie)
	a = m.M
	aa6 = aXO
wo:
	if 0 <= aa6 {
		goto wp
	}
	aa7 = 0
	y = 723
	z = dI
	A = ie
	B = aa7
	C = cn
	D = aa7
	E = a7
	goto d
wn:
	aXP = m.Env.PyObject_SetItem(m, a7, aa5, ie)
	a = m.M
	aa6 = aXP
	goto wo
wp:
	aa8 = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < aa8 {
		goto jv
	}
	aa9 = aa8 + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = aa9
	if aa9 != 0 {
		goto jv
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
jv:
	aXQ = m.G1
	aXR = *(*int32)(unsafe.Add(a, uint32(aXQ)+uint32(_consts[306])))
	ig = Fn1005(m, dI, aXR, cn, a7)
	a = m.M
	if ig == 0 {
		atb = th
		atc = dI
		atd = cn
		ate = a7
		goto dF
	}
	aXS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ig)
	a = m.M
	aba = m.G1
	aXT = *(*int32)(unsafe.Add(a, uint32(aba)+uint32(_consts[1])))
	aXU = *(*int32)(unsafe.Add(a, uint32(aba)+uint32(_consts[306])))
	aXV = m.Env.PyDict_SetItem(m, aXT, aXU, ig)
	a = m.M
	if !(0 <= aXV) {
		abb = 0
		y = th
		z = dI
		A = ig
		B = abb
		C = cn
		D = abb
		E = a7
		goto d
	}
	abc = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < abc {
		goto jw
	}
	abd = abc + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = abd
	if abd != 0 {
		goto jw
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
jw:
	abe = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < abe {
		goto jx
	}
	abf = abe + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = abf
	if abf != 0 {
		goto jx
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
jx:
	abg = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < abg {
		goto jy
	}
	abh = abg + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = abh
	if abh != 0 {
		goto jy
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
jy:
	abi = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < abi {
		goto jz
	}
	abj = abi + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = abj
	if abj != 0 {
		goto jz
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
jz:
	aXW = m.G1
	aXX = *(*int32)(unsafe.Add(a, uint32(aXW)+uint32(_consts[68])))
	mx = Fn998(m, aXX)
	a = m.M
	if mx == 0 {
		c = 1
		d = 729
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mx
	co = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if co == 0 {
		eW = 729
		eX = mx
		goto y
	}
	abk = *(*int32)(unsafe.Add(a, uint32(mx)))
	if 1073741823 < abk {
		goto jA
	}
	abl = abk + -1
	*(*int32)(unsafe.Add(a, uint32(mx))) = abl
	if abl != 0 {
		goto jA
	}
	m.Env.X_Py_Dealloc(m, mx)
	a = m.M
jA:
	abm = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < abm {
		goto wq
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = abm + 1
wq:
	ti = 729
	cT = Fn1002(m, co)
	a = m.M
	if cT == 0 {
		yU = ti
		uV = co
		goto aQ
	}
	abn = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < abn {
		goto jB
	}
	abo = abn + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = abo
	if abo != 0 {
		goto jB
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
jB:
	d6 = Fn1003(m, cT)
	a = m.M
	if d6 == 0 {
		yR = ti
		yS = co
		yT = cT
		goto aR
	}
	abp = m.G1
	abq = *(*int32)(unsafe.Add(a, uint32(abp)+uint32(_consts[310])))
	aXY = *(*int32)(unsafe.Add(a, uint32(abp)+uint32(_consts[57])))
	abr = 0
	bF = Fn1004(m, d6, cT, abq, abq, aXY, abr)
	a = m.M
	if bF == abr {
		dj = ti
		dk = co
		dl = d6
		dm = cT
		goto q
	}
	if cT == co {
		goto wr
	}
	aXZ = m.G1
	aX0 = m.Env.PyDict_SetItemString(m, bF, aXZ+79663, co)
	a = m.M
	if aX0 < 0 {
		eD = ti
		eE = co
		eF = bF
		eG = d6
		eH = cT
		goto w
	}
wr:
	abs = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < abs {
		goto jC
	}
	abt = abs + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = abt
	if abt != 0 {
		goto jC
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
jC:
	aX1 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	aX2 = m.G23
	abu = m.G1
	abv = *(*int32)(unsafe.Add(a, uint32(abu)+uint32(_consts[311])))
	abw = *(*int32)(unsafe.Add(a, uint32(abu)+uint32(_consts[69])))
	if aX1 != aX2 {
		goto ws
	}
	aX3 = m.Env.PyDict_SetItem(m, bF, abw, abv)
	a = m.M
	abx = aX3
wt:
	aby = 0
	if aby <= abx {
		goto wu
	}
	bR = 731
	bS = bF
	bT = d6
	bU = aby
	bV = cT
	goto j
ws:
	aX4 = m.Env.PyObject_SetItem(m, bF, abw, abv)
	a = m.M
	abx = aX4
	goto wt
wu:
	aX5 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	aX6 = m.G23
	aX7 = m.G1
	abz = *(*int32)(unsafe.Add(a, uint32(aX7)+uint32(_consts[312])))
	if aX5 != aX6 {
		goto wv
	}
	aX8 = m.G5
	aX9 = m.Env.PyDict_SetItem(m, bF, abz, aX8)
	a = m.M
	abA = aX9
ww:
	xD = 0
	if xD <= abA {
		goto wx
	}
	bR = 732
	bS = bF
	bT = d6
	bU = xD
	bV = cT
	goto j
wv:
	aYa = m.G5
	aYb = m.Env.PyObject_SetItem(m, bF, abz, aYa)
	a = m.M
	abA = aYb
	goto ww
wx:
	aYc = m.G1
	aYd = *(*int32)(unsafe.Add(a, uint32(aYc)+uint32(_consts[310])))
	ih = Fn1005(m, d6, aYd, cT, bF)
	a = m.M
	if ih == 0 {
		bR = 729
		bS = bF
		bT = d6
		bU = xD
		bV = cT
		goto j
	}
	aYe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ih)
	a = m.M
	abB = 0
	abC = m.G1
	aYf = *(*int32)(unsafe.Add(a, uint32(abC)+uint32(_consts[1])))
	aYg = *(*int32)(unsafe.Add(a, uint32(abC)+uint32(_consts[310])))
	aYh = m.Env.PyDict_SetItem(m, aYf, aYg, ih)
	a = m.M
	if !(abB <= aYh) {
		ne = 729
		nf = ih
		ng = bF
		nh = d6
		ni = abB
		nj = cT
		goto Q
	}
	abD = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < abD {
		goto jD
	}
	abE = abD + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = abE
	if abE != 0 {
		goto jD
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
jD:
	abF = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < abF {
		goto jE
	}
	abG = abF + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = abG
	if abG != 0 {
		goto jE
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
jE:
	abH = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < abH {
		goto jF
	}
	abI = abH + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = abI
	if abI != 0 {
		goto jF
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
jF:
	abJ = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < abJ {
		goto jG
	}
	abK = abJ + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = abK
	if abK != 0 {
		goto jG
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
jG:
	aYi = m.G1
	aYj = *(*int32)(unsafe.Add(a, uint32(aYi)+uint32(_consts[68])))
	my = Fn998(m, aYj)
	a = m.M
	if my == 0 {
		c = 1
		d = 735
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = my
	cp = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if cp == 0 {
		rq = 735
		rr = my
		goto ak
	}
	abL = *(*int32)(unsafe.Add(a, uint32(my)))
	if 1073741823 < abL {
		goto jH
	}
	abM = abL + -1
	*(*int32)(unsafe.Add(a, uint32(my))) = abM
	if abM != 0 {
		goto jH
	}
	m.Env.X_Py_Dealloc(m, my)
	a = m.M
jH:
	abN = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < abN {
		goto wy
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = abN + 1
wy:
	xE = 735
	cq = Fn1002(m, cp)
	a = m.M
	if cq == 0 {
		uU = xE
		qO = cp
		goto ap
	}
	abO = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < abO {
		goto jI
	}
	abP = abO + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = abP
	if abP != 0 {
		goto jI
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
jI:
	dJ = Fn1003(m, cq)
	a = m.M
	if dJ == 0 {
		qW = xE
		qX = cq
		qY = cp
		goto aa
	}
	abQ = m.G1
	abR = *(*int32)(unsafe.Add(a, uint32(abQ)+uint32(_consts[313])))
	aYk = *(*int32)(unsafe.Add(a, uint32(abQ)+uint32(_consts[57])))
	abS = 0
	a8 = Fn1004(m, dJ, cq, abR, abR, aYk, abS)
	a = m.M
	if a8 == abS {
		fc = xE
		fd = cq
		fe = cp
		ff = dJ
		goto B
	}
	if cq == cp {
		goto wz
	}
	abT = 0
	aYl = m.G1
	aYm = m.Env.PyDict_SetItemString(m, a8, aYl+79663, cp)
	a = m.M
	if !(abT <= aYm) {
		ne = 735
		nf = a8
		ng = cq
		nh = cp
		ni = abT
		nj = dJ
		goto Q
	}
wz:
	abU = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < abU {
		goto jJ
	}
	abV = abU + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = abV
	if abV != 0 {
		goto jJ
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
jJ:
	aYn = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	aYo = m.G23
	abW = m.G1
	abX = *(*int32)(unsafe.Add(a, uint32(abW)+uint32(_consts[84])))
	abY = *(*int32)(unsafe.Add(a, uint32(abW)+uint32(_consts[69])))
	if aYn != aYo {
		goto wA
	}
	aYp = m.Env.PyDict_SetItem(m, a8, abY, abX)
	a = m.M
	abZ = aYp
wB:
	ab0 = 0
	if ab0 <= abZ {
		goto wC
	}
	eg = 737
	eh = a8
	ei = cq
	ej = ab0
	ek = dJ
	goto s
wA:
	aYq = m.Env.PyObject_SetItem(m, a8, abY, abX)
	a = m.M
	abZ = aYq
	goto wB
wC:
	xF = 0
	o5 = m.G1
	aYr = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[314])))
	aYs = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[57])))
	aYt = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[1])))
	aYu = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[315])))
	mz = Fn1000(m, o5+703120, xF, aYr, aYs, aYt, aYu)
	a = m.M
	if mz == xF {
		ata = xF
		goto dG
	}
	aYv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mz
	ab1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab1
	aYw = m.G1
	aYx = *(*int32)(unsafe.Add(a, uint32(aYw)+uint32(_consts[83])))
	ii = Fn1001(m, aYx, b+100, -2147483647)
	a = m.M
	ab2 = *(*int32)(unsafe.Add(a, uint32(mz)))
	if 1073741823 < ab2 {
		goto jK
	}
	ab3 = ab2 + -1
	*(*int32)(unsafe.Add(a, uint32(mz))) = ab3
	if ab3 != 0 {
		goto jK
	}
	m.Env.X_Py_Dealloc(m, mz)
	a = m.M
jK:
	if ii == 0 {
		ata = ab1
		goto dG
	}
	aYy = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	aYz = m.G23
	aYA = m.G1
	ab4 = *(*int32)(unsafe.Add(a, uint32(aYA)+uint32(_consts[144])))
	if aYy != aYz {
		goto wD
	}
	aYB = m.Env.PyDict_SetItem(m, a8, ab4, ii)
	a = m.M
	ab5 = aYB
wE:
	if 0 <= ab5 {
		goto wF
	}
	tj = 0
	f = 739
	e = a8
	g = cq
	h = tj
	i = tj
	j = ii
	k = tj
	l = tj
	n = dJ
	goto b
wD:
	aYC = m.Env.PyObject_SetItem(m, a8, ab4, ii)
	a = m.M
	ab5 = aYC
	goto wE
wF:
	ab6 = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < ab6 {
		goto jL
	}
	ab7 = ab6 + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = ab7
	if ab7 != 0 {
		goto jL
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
jL:
	ab8 = 735
	aYD = m.G1
	aYE = *(*int32)(unsafe.Add(a, uint32(aYD)+uint32(_consts[313])))
	ij = Fn1005(m, dJ, aYE, cq, a8)
	a = m.M
	if ij == 0 {
		atl = ab8
		atm = a8
		atn = cq
		ato = dJ
		goto dD
	}
	aYF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ij)
	a = m.M
	ab9 = m.G1
	aYG = *(*int32)(unsafe.Add(a, uint32(ab9)+uint32(_consts[1])))
	aYH = *(*int32)(unsafe.Add(a, uint32(ab9)+uint32(_consts[313])))
	aYI = m.Env.PyDict_SetItem(m, aYG, aYH, ij)
	a = m.M
	if !(0 <= aYI) {
		tk = 0
		f = ab8
		e = a8
		g = cq
		h = tk
		i = tk
		j = ij
		k = tk
		l = tk
		n = dJ
		goto b
	}
	aca = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < aca {
		goto jM
	}
	acb = aca + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = acb
	if acb != 0 {
		goto jM
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
jM:
	acc = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < acc {
		goto jN
	}
	acd = acc + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = acd
	if acd != 0 {
		goto jN
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
jN:
	ace = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < ace {
		goto jO
	}
	acf = ace + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = acf
	if acf != 0 {
		goto jO
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
jO:
	acg = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < acg {
		goto jP
	}
	ach = acg + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ach
	if ach != 0 {
		goto jP
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
jP:
	aYJ = m.G1
	aYK = *(*int32)(unsafe.Add(a, uint32(aYJ)+uint32(_consts[68])))
	mA = Fn998(m, aYK)
	a = m.M
	if mA == 0 {
		c = 1
		d = 750
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mA
	cr = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if cr == 0 {
		qM = 750
		qN = mA
		goto ac
	}
	aci = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < aci {
		goto jQ
	}
	acj = aci + -1
	*(*int32)(unsafe.Add(a, uint32(mA))) = acj
	if acj != 0 {
		goto jQ
	}
	m.Env.X_Py_Dealloc(m, mA)
	a = m.M
jQ:
	ack = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ack {
		goto wG
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = ack + 1
wG:
	aP = Fn1002(m, cr)
	a = m.M
	if aP == 0 {
		uT = 750
		qL = cr
		goto aq
	}
	acl = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < acl {
		goto jR
	}
	acm = acl + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = acm
	if acm != 0 {
		goto jR
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
jR:
	o6 = 750
	cs = Fn1003(m, aP)
	a = m.M
	if cs == 0 {
		y0 = o6
		y1 = aP
		y2 = cr
		goto aN
	}
	acn = m.G1
	aco = *(*int32)(unsafe.Add(a, uint32(acn)+uint32(_consts[316])))
	aYL = *(*int32)(unsafe.Add(a, uint32(acn)+uint32(_consts[57])))
	acp = 0
	ae = Fn1004(m, cs, aP, aco, aco, aYL, acp)
	a = m.M
	if ae == acp {
		uP = o6
		uQ = aP
		uR = cs
		uS = cr
		goto ar
	}
	if aP == cr {
		goto wH
	}
	aYM = m.G1
	aYN = m.Env.PyDict_SetItemString(m, ae, aYM+79663, cr)
	a = m.M
	if aYN < 0 {
		uK = o6
		uL = aP
		uM = cs
		uN = cr
		uO = ae
		goto as
	}
wH:
	acq = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < acq {
		goto jS
	}
	acr = acq + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = acr
	if acr != 0 {
		goto jS
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
jS:
	aYO = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aYP = m.G23
	acs = m.G1
	act = *(*int32)(unsafe.Add(a, uint32(acs)+uint32(_consts[317])))
	acu = *(*int32)(unsafe.Add(a, uint32(acs)+uint32(_consts[69])))
	if aYO != aYP {
		goto wI
	}
	aYQ = m.Env.PyDict_SetItem(m, ae, acu, act)
	a = m.M
	acv = aYQ
wJ:
	acw = 0
	if acw <= acv {
		goto wK
	}
	uF = 752
	uG = aP
	uH = cs
	uI = ae
	uJ = acw
	goto at
wI:
	aYR = m.Env.PyObject_SetItem(m, ae, acu, act)
	a = m.M
	acv = aYR
	goto wJ
wK:
	aYS = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aYT = m.G23
	aYU = m.G1
	acx = *(*int32)(unsafe.Add(a, uint32(aYU)+uint32(_consts[70])))
	if aYS != aYT {
		goto wL
	}
	aYV = m.G34
	aYW = m.Env.PyDict_SetItem(m, ae, acx, aYV)
	a = m.M
	acy = aYW
wM:
	acz = 0
	if acz <= acy {
		goto wN
	}
	uF = 753
	uG = aP
	uH = cs
	uI = ae
	uJ = acz
	goto at
wL:
	aYX = m.G34
	aYY = m.Env.PyObject_SetItem(m, ae, acx, aYX)
	a = m.M
	acy = aYY
	goto wM
wN:
	xG = 0
	o7 = m.G1
	aYZ = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[318])))
	aY0 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[57])))
	aY1 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[1])))
	aY2 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[319])))
	mB = Fn1000(m, o7+703136, xG, aYZ, aY0, aY1, aY2)
	a = m.M
	if mB == xG {
		as9 = xG
		goto dH
	}
	aY3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mB
	acA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = acA
	aY4 = m.G1
	aY5 = *(*int32)(unsafe.Add(a, uint32(aY4)+uint32(_consts[83])))
	ik = Fn1001(m, aY5, b+100, -2147483647)
	a = m.M
	acB = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < acB {
		goto jT
	}
	acC = acB + -1
	*(*int32)(unsafe.Add(a, uint32(mB))) = acC
	if acC != 0 {
		goto jT
	}
	m.Env.X_Py_Dealloc(m, mB)
	a = m.M
jT:
	if ik == 0 {
		as9 = acA
		goto dH
	}
	aY6 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aY7 = m.G23
	aY8 = m.G1
	acD = *(*int32)(unsafe.Add(a, uint32(aY8)+uint32(_consts[320])))
	if aY6 != aY7 {
		goto wO
	}
	aY9 = m.Env.PyDict_SetItem(m, ae, acD, ik)
	a = m.M
	acE = aY9
wP:
	if 0 <= acE {
		goto wQ
	}
	tl = 0
	f = 755
	e = aP
	g = cs
	h = tl
	i = tl
	j = ae
	k = tl
	l = tl
	n = ik
	goto b
wO:
	aZa = m.Env.PyObject_SetItem(m, ae, acD, ik)
	a = m.M
	acE = aZa
	goto wP
wQ:
	acF = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < acF {
		goto jU
	}
	acG = acF + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = acG
	if acG != 0 {
		goto jU
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
jU:
	acH = 0
	o8 = m.G1
	aZb = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[321])))
	aZc = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[57])))
	aZd = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[1])))
	aZe = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[322])))
	fB = Fn1000(m, o8+703152, acH, aZb, aZc, aZd, aZe)
	a = m.M
	if fB == 0 {
		X = 829
		Y = aP
		Z = cs
		aa = ae
		ab = acH
		goto f
	}
	aZf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fB)
	a = m.M
	aZg = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aZh = m.G23
	aZi = m.G1
	acI = *(*int32)(unsafe.Add(a, uint32(aZi)+uint32(_consts[77])))
	if aZg != aZh {
		goto wR
	}
	aZj = m.Env.PyDict_SetItem(m, ae, acI, fB)
	a = m.M
	acJ = aZj
wS:
	if 0 <= acJ {
		goto wT
	}
	tm = 0
	f = 829
	e = aP
	g = cs
	h = tm
	i = tm
	j = ae
	k = tm
	l = tm
	n = fB
	goto b
wR:
	aZk = m.Env.PyObject_SetItem(m, ae, acI, fB)
	a = m.M
	acJ = aZk
	goto wS
wT:
	acK = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < acK {
		goto jV
	}
	acL = acK + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = acL
	if acL != 0 {
		goto jV
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
jV:
	aZl = m.G1
	aZm = *(*int32)(unsafe.Add(a, uint32(aZl)+uint32(_consts[316])))
	il = Fn1005(m, cs, aZm, aP, ae)
	a = m.M
	if il == 0 {
		uF = o6
		uG = aP
		uH = cs
		uI = ae
		uJ = 0
		goto at
	}
	aZn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, il)
	a = m.M
	acM = m.G1
	aZo = *(*int32)(unsafe.Add(a, uint32(acM)+uint32(_consts[1])))
	aZp = *(*int32)(unsafe.Add(a, uint32(acM)+uint32(_consts[316])))
	aZq = m.Env.PyDict_SetItem(m, aZo, aZp, il)
	a = m.M
	if !(0 <= aZq) {
		tn = 0
		f = o6
		e = aP
		g = cs
		h = tn
		i = tn
		j = ae
		k = tn
		l = tn
		n = il
		goto b
	}
	acN = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < acN {
		goto jW
	}
	acO = acN + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = acO
	if acO != 0 {
		goto jW
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
jW:
	acP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < acP {
		goto jX
	}
	acQ = acP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = acQ
	if acQ != 0 {
		goto jX
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
jX:
	acR = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < acR {
		goto jY
	}
	acS = acR + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = acS
	if acS != 0 {
		goto jY
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
jY:
	acT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < acT {
		goto jZ
	}
	acU = acT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = acU
	if acU != 0 {
		goto jZ
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
jZ:
	aZr = m.G1
	aZs = *(*int32)(unsafe.Add(a, uint32(aZr)+uint32(_consts[68])))
	mC = Fn998(m, aZs)
	a = m.M
	if mC == 0 {
		c = 1
		d = 840
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mC
	acV = 0
	ct = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if ct == 0 {
		jU = 840
		jV = mC
		jW = acV
		goto K
	}
	acW = *(*int32)(unsafe.Add(a, uint32(mC)))
	if 1073741823 < acW {
		goto j0
	}
	acX = acW + -1
	*(*int32)(unsafe.Add(a, uint32(mC))) = acX
	if acX != 0 {
		goto j0
	}
	m.Env.X_Py_Dealloc(m, mC)
	a = m.M
j0:
	acY = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < acY {
		goto wU
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = acY + 1
wU:
	cu = Fn1002(m, ct)
	a = m.M
	if cu == 0 {
		uD = 840
		qJ = ct
		uE = acV
		goto au
	}
	acZ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < acZ {
		goto j1
	}
	ac0 = acZ + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ac0
	if ac0 != 0 {
		goto j1
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
j1:
	dK = Fn1003(m, cu)
	a = m.M
	if dK == 0 {
		jX = 840
		jY = ct
		jZ = 0
		j0 = cu
		goto J
	}
	to = 840
	ac1 = m.G1
	ac2 = *(*int32)(unsafe.Add(a, uint32(ac1)+uint32(_consts[323])))
	aZt = *(*int32)(unsafe.Add(a, uint32(ac1)+uint32(_consts[57])))
	ac3 = 0
	a9 = Fn1004(m, dK, cu, ac2, ac2, aZt, ac3)
	a = m.M
	if a9 == ac3 {
		nl = to
		nm = dK
		nn = ct
		no = cu
		goto P
	}
	if cu == ct {
		goto wV
	}
	aZu = m.G1
	aZv = m.Env.PyDict_SetItemString(m, a9, aZu+79663, ct)
	a = m.M
	if aZv < 0 {
		X = to
		Y = dK
		Z = ct
		aa = cu
		ab = a9
		goto f
	}
wV:
	ac4 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ac4 {
		goto j2
	}
	ac5 = ac4 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ac5
	if ac5 != 0 {
		goto j2
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
j2:
	aZw = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	aZx = m.G23
	aZy = m.G1
	ac6 = *(*int32)(unsafe.Add(a, uint32(aZy)+uint32(_consts[70])))
	if aZw != aZx {
		goto wW
	}
	aZz = m.G34
	aZA = m.Env.PyDict_SetItem(m, a9, ac6, aZz)
	a = m.M
	ac7 = aZA
wX:
	ac8 = 0
	if ac8 <= ac7 {
		goto wY
	}
	j6 = 844
	j7 = dK
	j8 = ac8
	j9 = 0
	ka = cu
	kb = a9
	goto H
wW:
	aZB = m.G34
	aZC = m.Env.PyObject_SetItem(m, a9, ac6, aZB)
	a = m.M
	ac7 = aZC
	goto wX
wY:
	o9 = m.G1
	ac9 = 0
	aZD = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[324])))
	aZE = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[57])))
	aZF = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[1])))
	aZG = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[325])))
	mD = Fn1000(m, o9+703168, ac9, aZD, aZE, aZF, aZG)
	a = m.M
	if mD == ac9 {
		goto dI
	}
	aZH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mD
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aZI = m.G1
	aZJ = *(*int32)(unsafe.Add(a, uint32(aZI)+uint32(_consts[83])))
	im = Fn1001(m, aZJ, b+100, -2147483647)
	a = m.M
	ada = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < ada {
		goto j3
	}
	adb = ada + -1
	*(*int32)(unsafe.Add(a, uint32(mD))) = adb
	if adb != 0 {
		goto j3
	}
	m.Env.X_Py_Dealloc(m, mD)
	a = m.M
j3:
	if im == 0 {
		goto dI
	}
	aZK = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	aZL = m.G23
	aZM = m.G1
	adc = *(*int32)(unsafe.Add(a, uint32(aZM)+uint32(_consts[320])))
	if aZK != aZL {
		goto wZ
	}
	aZN = m.Env.PyDict_SetItem(m, a9, adc, im)
	a = m.M
	add = aZN
w0:
	if 0 <= add {
		goto w1
	}
	ade = 0
	y = 846
	z = dK
	A = im
	B = ade
	C = cu
	D = ade
	E = a9
	goto d
wZ:
	aZO = m.Env.PyObject_SetItem(m, a9, adc, im)
	a = m.M
	add = aZO
	goto w0
w1:
	adf = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < adf {
		goto j4
	}
	adg = adf + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = adg
	if adg != 0 {
		goto j4
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
j4:
	aZP = m.G1
	aZQ = *(*int32)(unsafe.Add(a, uint32(aZP)+uint32(_consts[323])))
	in = Fn1005(m, dK, aZQ, cu, a9)
	a = m.M
	if in == 0 {
		atb = to
		atc = dK
		atd = cu
		ate = a9
		goto dF
	}
	aZR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, in)
	a = m.M
	adh = m.G1
	aZS = *(*int32)(unsafe.Add(a, uint32(adh)+uint32(_consts[1])))
	aZT = *(*int32)(unsafe.Add(a, uint32(adh)+uint32(_consts[323])))
	aZU = m.Env.PyDict_SetItem(m, aZS, aZT, in)
	a = m.M
	if !(0 <= aZU) {
		adi = 0
		y = to
		z = dK
		A = in
		B = adi
		C = cu
		D = adi
		E = a9
		goto d
	}
	adj = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < adj {
		goto j5
	}
	adk = adj + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = adk
	if adk != 0 {
		goto j5
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
j5:
	adl = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < adl {
		goto j6
	}
	adm = adl + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = adm
	if adm != 0 {
		goto j6
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
j6:
	adn = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < adn {
		goto j7
	}
	ado = adn + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = ado
	if ado != 0 {
		goto j7
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
j7:
	adp = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < adp {
		goto j8
	}
	adq = adp + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = adq
	if adq != 0 {
		goto j8
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
j8:
	aZV = m.G1
	aZW = *(*int32)(unsafe.Add(a, uint32(aZV)+uint32(_consts[323])))
	mE = Fn998(m, aZW)
	a = m.M
	if mE == 0 {
		c = 1
		d = 854
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mE
	cv = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if cv == 0 {
		eW = 854
		eX = mE
		goto y
	}
	adr = *(*int32)(unsafe.Add(a, uint32(mE)))
	if 1073741823 < adr {
		goto j9
	}
	ads = adr + -1
	*(*int32)(unsafe.Add(a, uint32(mE))) = ads
	if ads != 0 {
		goto j9
	}
	m.Env.X_Py_Dealloc(m, mE)
	a = m.M
j9:
	adt = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < adt {
		goto w2
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = adt + 1
w2:
	tp = 854
	cw = Fn1002(m, cv)
	a = m.M
	if cw == 0 {
		yU = tp
		uV = cv
		goto aQ
	}
	adu = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < adu {
		goto ka
	}
	adv = adu + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = adv
	if adv != 0 {
		goto ka
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
ka:
	dL = Fn1003(m, cw)
	a = m.M
	if dL == 0 {
		yR = tp
		yS = cv
		yT = cw
		goto aR
	}
	adw = m.G1
	adx = *(*int32)(unsafe.Add(a, uint32(adw)+uint32(_consts[326])))
	aZX = *(*int32)(unsafe.Add(a, uint32(adw)+uint32(_consts[57])))
	ady = 0
	aE = Fn1004(m, dL, cw, adx, adx, aZX, ady)
	a = m.M
	if aE == ady {
		dj = tp
		dk = cv
		dl = dL
		dm = cw
		goto q
	}
	if cw == cv {
		goto w3
	}
	aZY = m.G1
	aZZ = m.Env.PyDict_SetItemString(m, aE, aZY+79663, cv)
	a = m.M
	if aZZ < 0 {
		eD = tp
		eE = cv
		eF = aE
		eG = dL
		eH = cw
		goto w
	}
w3:
	adz = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < adz {
		goto kb
	}
	adA = adz + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = adA
	if adA != 0 {
		goto kb
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
kb:
	aZ0 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aZ1 = m.G23
	adB = m.G1
	adC = *(*int32)(unsafe.Add(a, uint32(adB)+uint32(_consts[327])))
	adD = *(*int32)(unsafe.Add(a, uint32(adB)+uint32(_consts[69])))
	if aZ0 != aZ1 {
		goto w4
	}
	aZ2 = m.Env.PyDict_SetItem(m, aE, adD, adC)
	a = m.M
	adE = aZ2
w5:
	adF = 0
	if adF <= adE {
		goto w6
	}
	bR = 855
	bS = aE
	bT = dL
	bU = adF
	bV = cw
	goto j
w4:
	aZ3 = m.Env.PyObject_SetItem(m, aE, adD, adC)
	a = m.M
	adE = aZ3
	goto w5
w6:
	aZ4 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aZ5 = m.G23
	adG = m.G1
	adH = *(*int32)(unsafe.Add(a, uint32(adG)+uint32(_consts[328])))
	adI = *(*int32)(unsafe.Add(a, uint32(adG)+uint32(_consts[329])))
	if aZ4 != aZ5 {
		goto w7
	}
	aZ6 = m.Env.PyDict_SetItem(m, aE, adI, adH)
	a = m.M
	adJ = aZ6
w8:
	adK = 0
	if adK <= adJ {
		goto w9
	}
	bR = 856
	bS = aE
	bT = dL
	bU = adK
	bV = cw
	goto j
w7:
	aZ7 = m.Env.PyObject_SetItem(m, aE, adI, adH)
	a = m.M
	adJ = aZ7
	goto w8
w9:
	aZ8 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aZ9 = m.G23
	adL = m.G1
	adM = *(*int32)(unsafe.Add(a, uint32(adL)+uint32(_consts[330])))
	adN = *(*int32)(unsafe.Add(a, uint32(adL)+uint32(_consts[331])))
	if aZ8 != aZ9 {
		goto xa
	}
	a0a = m.Env.PyDict_SetItem(m, aE, adN, adM)
	a = m.M
	adO = a0a
xb:
	xH = 0
	if xH <= adO {
		goto xc
	}
	bR = 857
	bS = aE
	bT = dL
	bU = xH
	bV = cw
	goto j
xa:
	a0b = m.Env.PyObject_SetItem(m, aE, adN, adM)
	a = m.M
	adO = a0b
	goto xb
xc:
	a0c = m.G1
	a0d = *(*int32)(unsafe.Add(a, uint32(a0c)+uint32(_consts[326])))
	io = Fn1005(m, dL, a0d, cw, aE)
	a = m.M
	if io == 0 {
		bR = 854
		bS = aE
		bT = dL
		bU = xH
		bV = cw
		goto j
	}
	a0e = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, io)
	a = m.M
	adP = 0
	adQ = m.G1
	a0f = *(*int32)(unsafe.Add(a, uint32(adQ)+uint32(_consts[1])))
	a0g = *(*int32)(unsafe.Add(a, uint32(adQ)+uint32(_consts[326])))
	a0h = m.Env.PyDict_SetItem(m, a0f, a0g, io)
	a = m.M
	if !(adP <= a0h) {
		ne = 854
		nf = io
		ng = aE
		nh = dL
		ni = adP
		nj = cw
		goto Q
	}
	adR = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < adR {
		goto kc
	}
	adS = adR + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = adS
	if adS != 0 {
		goto kc
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
kc:
	adT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < adT {
		goto kd
	}
	adU = adT + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = adU
	if adU != 0 {
		goto kd
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
kd:
	adV = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < adV {
		goto ke
	}
	adW = adV + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = adW
	if adW != 0 {
		goto ke
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
ke:
	adX = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < adX {
		goto kf
	}
	adY = adX + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = adY
	if adY != 0 {
		goto kf
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
kf:
	a0i = m.G1
	a0j = *(*int32)(unsafe.Add(a, uint32(a0i)+uint32(_consts[323])))
	mF = Fn998(m, a0j)
	a = m.M
	if mF == 0 {
		c = 1
		d = 860
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mF
	cx = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if cx == 0 {
		rq = 860
		rr = mF
		goto ak
	}
	adZ = *(*int32)(unsafe.Add(a, uint32(mF)))
	if 1073741823 < adZ {
		goto kg
	}
	ad0 = adZ + -1
	*(*int32)(unsafe.Add(a, uint32(mF))) = ad0
	if ad0 != 0 {
		goto kg
	}
	m.Env.X_Py_Dealloc(m, mF)
	a = m.M
kg:
	ad1 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ad1 {
		goto xd
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = ad1 + 1
xd:
	xI = 860
	cU = Fn1002(m, cx)
	a = m.M
	if cU == 0 {
		uU = xI
		qO = cx
		goto ap
	}
	ad2 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ad2 {
		goto kh
	}
	ad3 = ad2 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = ad3
	if ad3 != 0 {
		goto kh
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
kh:
	d7 = Fn1003(m, cU)
	a = m.M
	if d7 == 0 {
		qW = xI
		qX = cU
		qY = cx
		goto aa
	}
	ad4 = m.G1
	ad5 = *(*int32)(unsafe.Add(a, uint32(ad4)+uint32(_consts[332])))
	a0k = *(*int32)(unsafe.Add(a, uint32(ad4)+uint32(_consts[57])))
	ad6 = 0
	bG = Fn1004(m, d7, cU, ad5, ad5, a0k, ad6)
	a = m.M
	if bG == ad6 {
		fc = xI
		fd = cU
		fe = cx
		ff = d7
		goto B
	}
	if cU == cx {
		goto xe
	}
	ad7 = 0
	a0l = m.G1
	a0m = m.Env.PyDict_SetItemString(m, bG, a0l+79663, cx)
	a = m.M
	if !(ad7 <= a0m) {
		ne = 860
		nf = bG
		ng = cU
		nh = cx
		ni = ad7
		nj = d7
		goto Q
	}
xe:
	ad8 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ad8 {
		goto ki
	}
	ad9 = ad8 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = ad9
	if ad9 != 0 {
		goto ki
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ki:
	a0n = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	a0o = m.G23
	aea = m.G1
	aeb = *(*int32)(unsafe.Add(a, uint32(aea)+uint32(_consts[333])))
	aec = *(*int32)(unsafe.Add(a, uint32(aea)+uint32(_consts[69])))
	if a0n != a0o {
		goto xf
	}
	a0p = m.Env.PyDict_SetItem(m, bG, aec, aeb)
	a = m.M
	aed = a0p
xg:
	aee = 0
	if aee <= aed {
		goto xh
	}
	eg = 861
	eh = bG
	ei = cU
	ej = aee
	ek = d7
	goto s
xf:
	a0q = m.Env.PyObject_SetItem(m, bG, aec, aeb)
	a = m.M
	aed = a0q
	goto xg
xh:
	a0r = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	a0s = m.G23
	a0t = m.G1
	aef = *(*int32)(unsafe.Add(a, uint32(a0t)+uint32(_consts[334])))
	if a0r != a0s {
		goto xi
	}
	a0u = m.G5
	a0v = m.Env.PyDict_SetItem(m, bG, aef, a0u)
	a = m.M
	aeg = a0v
xj:
	xJ = 0
	if xJ <= aeg {
		goto xk
	}
	eg = 862
	eh = bG
	ei = cU
	ej = xJ
	ek = d7
	goto s
xi:
	a0w = m.G5
	a0x = m.Env.PyObject_SetItem(m, bG, aef, a0w)
	a = m.M
	aeg = a0x
	goto xj
xk:
	a0y = m.G1
	a0z = *(*int32)(unsafe.Add(a, uint32(a0y)+uint32(_consts[332])))
	ip = Fn1005(m, d7, a0z, cU, bG)
	a = m.M
	if ip == 0 {
		eg = 860
		eh = bG
		ei = cU
		ej = xJ
		ek = d7
		goto s
	}
	a0A = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ip)
	a = m.M
	aeh = m.G1
	a0B = *(*int32)(unsafe.Add(a, uint32(aeh)+uint32(_consts[1])))
	a0C = *(*int32)(unsafe.Add(a, uint32(aeh)+uint32(_consts[332])))
	a0D = m.Env.PyDict_SetItem(m, a0B, a0C, ip)
	a = m.M
	if !(0 <= a0D) {
		tq = 0
		f = 860
		e = bG
		g = cU
		h = tq
		i = tq
		j = ip
		k = tq
		l = tq
		n = d7
		goto b
	}
	aei = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < aei {
		goto kj
	}
	aej = aei + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = aej
	if aej != 0 {
		goto kj
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
kj:
	aek = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < aek {
		goto kk
	}
	ael = aek + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ael
	if ael != 0 {
		goto kk
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
kk:
	aem = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < aem {
		goto kl
	}
	aen = aem + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = aen
	if aen != 0 {
		goto kl
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
kl:
	aeo = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < aeo {
		goto km
	}
	aep = aeo + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = aep
	if aep != 0 {
		goto km
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
km:
	a0E = m.G1
	a0F = *(*int32)(unsafe.Add(a, uint32(a0E)+uint32(_consts[68])))
	mG = Fn998(m, a0F)
	a = m.M
	if mG == 0 {
		c = 1
		d = 865
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mG
	cy = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if cy == 0 {
		qM = 865
		qN = mG
		goto ac
	}
	aeq = *(*int32)(unsafe.Add(a, uint32(mG)))
	if 1073741823 < aeq {
		goto kn
	}
	aer = aeq + -1
	*(*int32)(unsafe.Add(a, uint32(mG))) = aer
	if aer != 0 {
		goto kn
	}
	m.Env.X_Py_Dealloc(m, mG)
	a = m.M
kn:
	aes = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aes {
		goto xl
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = aes + 1
xl:
	cV = Fn1002(m, cy)
	a = m.M
	if cV == 0 {
		uT = 865
		qL = cy
		goto aq
	}
	aet = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aet {
		goto ko
	}
	aeu = aet + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = aeu
	if aeu != 0 {
		goto ko
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ko:
	pa = 865
	d8 = Fn1003(m, cV)
	a = m.M
	if d8 == 0 {
		as6 = pa
		as7 = cV
		as8 = cy
		goto dJ
	}
	aev = m.G1
	aew = *(*int32)(unsafe.Add(a, uint32(aev)+uint32(_consts[335])))
	a0G = *(*int32)(unsafe.Add(a, uint32(aev)+uint32(_consts[57])))
	aex = 0
	bH = Fn1004(m, d8, cV, aew, aew, a0G, aex)
	a = m.M
	if bH == aex {
		uP = pa
		uQ = cV
		uR = d8
		uS = cy
		goto ar
	}
	if cV == cy {
		goto xm
	}
	a0H = m.G1
	a0I = m.Env.PyDict_SetItemString(m, bH, a0H+79663, cy)
	a = m.M
	if a0I < 0 {
		uK = pa
		uL = cV
		uM = d8
		uN = cy
		uO = bH
		goto as
	}
xm:
	aey = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aey {
		goto kp
	}
	aez = aey + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = aez
	if aez != 0 {
		goto kp
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
kp:
	a0J = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	a0K = m.G23
	aeA = m.G1
	aeB = *(*int32)(unsafe.Add(a, uint32(aeA)+uint32(_consts[336])))
	aeC = *(*int32)(unsafe.Add(a, uint32(aeA)+uint32(_consts[69])))
	if a0J != a0K {
		goto xn
	}
	a0L = m.Env.PyDict_SetItem(m, bH, aeC, aeB)
	a = m.M
	aeD = a0L
xo:
	aeE = 0
	if aeE <= aeD {
		goto xp
	}
	qE = 866
	qF = cV
	qG = d8
	qH = bH
	qI = aeE
	goto ad
xn:
	a0M = m.Env.PyObject_SetItem(m, bH, aeC, aeB)
	a = m.M
	aeD = a0M
	goto xo
xp:
	a0N = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	a0O = m.G23
	aeF = m.G1
	aeG = *(*int32)(unsafe.Add(a, uint32(aeF)+uint32(_consts[337])))
	aeH = *(*int32)(unsafe.Add(a, uint32(aeF)+uint32(_consts[131])))
	if a0N != a0O {
		goto xq
	}
	a0P = m.Env.PyDict_SetItem(m, bH, aeH, aeG)
	a = m.M
	aeI = a0P
xr:
	xK = 0
	if xK <= aeI {
		goto xs
	}
	qE = 867
	qF = cV
	qG = d8
	qH = bH
	qI = xK
	goto ad
xq:
	a0Q = m.Env.PyObject_SetItem(m, bH, aeH, aeG)
	a = m.M
	aeI = a0Q
	goto xr
xs:
	a0R = m.G1
	a0S = *(*int32)(unsafe.Add(a, uint32(a0R)+uint32(_consts[335])))
	iq = Fn1005(m, d8, a0S, cV, bH)
	a = m.M
	if iq == 0 {
		jP = pa
		jQ = cV
		jR = d8
		jS = bH
		jT = xK
		goto L
	}
	a0T = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iq)
	a = m.M
	aeJ = m.G1
	a0U = *(*int32)(unsafe.Add(a, uint32(aeJ)+uint32(_consts[1])))
	a0V = *(*int32)(unsafe.Add(a, uint32(aeJ)+uint32(_consts[335])))
	a0W = m.Env.PyDict_SetItem(m, a0U, a0V, iq)
	a = m.M
	if !(0 <= a0W) {
		tr = 0
		f = pa
		e = cV
		g = d8
		h = tr
		i = tr
		j = bH
		k = tr
		l = tr
		n = iq
		goto b
	}
	aeK = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < aeK {
		goto kq
	}
	aeL = aeK + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = aeL
	if aeL != 0 {
		goto kq
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
kq:
	aeM = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < aeM {
		goto kr
	}
	aeN = aeM + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = aeN
	if aeN != 0 {
		goto kr
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
kr:
	aeO = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < aeO {
		goto ks
	}
	aeP = aeO + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = aeP
	if aeP != 0 {
		goto ks
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
ks:
	aeQ = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < aeQ {
		goto kt
	}
	aeR = aeQ + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = aeR
	if aeR != 0 {
		goto kt
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
kt:
	a0X = m.G1
	a0Y = *(*int32)(unsafe.Add(a, uint32(a0X)+uint32(_consts[68])))
	mH = Fn998(m, a0Y)
	a = m.M
	if mH == 0 {
		c = 1
		d = 870
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mH
	aeS = 0
	cz = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if cz == 0 {
		jU = 870
		jV = mH
		jW = aeS
		goto K
	}
	aeT = *(*int32)(unsafe.Add(a, uint32(mH)))
	if 1073741823 < aeT {
		goto ku
	}
	aeU = aeT + -1
	*(*int32)(unsafe.Add(a, uint32(mH))) = aeU
	if aeU != 0 {
		goto ku
	}
	m.Env.X_Py_Dealloc(m, mH)
	a = m.M
ku:
	aeV = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aeV {
		goto xt
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = aeV + 1
xt:
	dM = Fn1002(m, cz)
	a = m.M
	if dM == 0 {
		uD = 870
		qJ = cz
		uE = aeS
		goto au
	}
	aeW = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aeW {
		goto kv
	}
	aeX = aeW + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = aeX
	if aeX != 0 {
		goto kv
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
kv:
	eR = Fn1003(m, dM)
	a = m.M
	if eR == 0 {
		jX = 870
		jY = cz
		jZ = 0
		j0 = dM
		goto J
	}
	aeY = m.G1
	aeZ = *(*int32)(unsafe.Add(a, uint32(aeY)+uint32(_consts[338])))
	a0Z = *(*int32)(unsafe.Add(a, uint32(aeY)+uint32(_consts[57])))
	d9 = Fn1004(m, eR, dM, aeZ, aeZ, a0Z, 0)
	a = m.M
	if d9 == 0 {
		nl = 870
		nm = eR
		nn = cz
		no = dM
		goto P
	}
	if dM == cz {
		goto xu
	}
	a00 = m.G1
	a01 = m.Env.PyDict_SetItemString(m, d9, a00+79663, cz)
	a = m.M
	if a01 < 0 {
		as4 = cz
		goto dK
	}
xu:
	ae0 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ae0 {
		goto kw
	}
	ae1 = ae0 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = ae1
	if ae1 != 0 {
		goto kw
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
kw:
	a02 = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	a03 = m.G23
	ae2 = m.G1
	ae3 = *(*int32)(unsafe.Add(a, uint32(ae2)+uint32(_consts[339])))
	ae4 = *(*int32)(unsafe.Add(a, uint32(ae2)+uint32(_consts[69])))
	if a02 != a03 {
		goto xv
	}
	a04 = m.Env.PyDict_SetItem(m, d9, ae4, ae3)
	a = m.M
	ae5 = a04
xw:
	xL = 0
	if xL <= ae5 {
		goto xx
	}
	L = 871
	N = eR
	O = xL
	P = dM
	Q = d9
	goto e
xv:
	a05 = m.Env.PyObject_SetItem(m, d9, ae4, ae3)
	a = m.M
	ae5 = a05
	goto xw
xx:
	a06 = m.G1
	a07 = *(*int32)(unsafe.Add(a, uint32(a06)+uint32(_consts[338])))
	ir = Fn1005(m, eR, a07, dM, d9)
	a = m.M
	if ir == 0 {
		as4 = xL
		goto dK
	}
	a08 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ir)
	a = m.M
	ae6 = m.G1
	a09 = *(*int32)(unsafe.Add(a, uint32(ae6)+uint32(_consts[1])))
	a1a = *(*int32)(unsafe.Add(a, uint32(ae6)+uint32(_consts[338])))
	a1b = m.Env.PyDict_SetItem(m, a09, a1a, ir)
	a = m.M
	if !(0 <= a1b) {
		ae7 = 0
		y = 870
		z = eR
		A = ir
		B = ae7
		C = dM
		D = ae7
		E = d9
		goto d
	}
	ae8 = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < ae8 {
		goto kx
	}
	ae9 = ae8 + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = ae9
	if ae9 != 0 {
		goto kx
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
kx:
	afa = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < afa {
		goto ky
	}
	afb = afa + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = afb
	if afb != 0 {
		goto ky
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
ky:
	afc = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < afc {
		goto kz
	}
	afd = afc + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = afd
	if afd != 0 {
		goto kz
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
kz:
	afe = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < afe {
		goto kA
	}
	aff = afe + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = aff
	if aff != 0 {
		goto kA
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
kA:
	a1c = m.G1
	a1d = *(*int32)(unsafe.Add(a, uint32(a1c)+uint32(_consts[68])))
	mI = Fn998(m, a1d)
	a = m.M
	if mI == 0 {
		c = 1
		d = 874
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mI
	cA = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if cA == 0 {
		eW = 874
		eX = mI
		goto y
	}
	afg = *(*int32)(unsafe.Add(a, uint32(mI)))
	if 1073741823 < afg {
		goto kB
	}
	afh = afg + -1
	*(*int32)(unsafe.Add(a, uint32(mI))) = afh
	if afh != 0 {
		goto kB
	}
	m.Env.X_Py_Dealloc(m, mI)
	a = m.M
kB:
	afi = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < afi {
		goto xy
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = afi + 1
xy:
	ts = 874
	bI = Fn1002(m, cA)
	a = m.M
	if bI == 0 {
		as3 = ts
		yP = cA
		goto dL
	}
	afj = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < afj {
		goto kC
	}
	afk = afj + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = afk
	if afk != 0 {
		goto kC
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
kC:
	dc = Fn1003(m, bI)
	a = m.M
	if dc == 0 {
		asZ = ts
		as0 = cA
		as1 = bI
		goto dM
	}
	afl = m.G1
	afm = *(*int32)(unsafe.Add(a, uint32(afl)+uint32(_consts[340])))
	a1e = *(*int32)(unsafe.Add(a, uint32(afl)+uint32(_consts[57])))
	afn = 0
	aA = Fn1004(m, dc, bI, afm, afm, a1e, afn)
	a = m.M
	if aA == afn {
		dj = ts
		dk = cA
		dl = dc
		dm = bI
		goto q
	}
	if bI == cA {
		goto xz
	}
	a1f = m.G1
	a1g = m.Env.PyDict_SetItemString(m, aA, a1f+79663, cA)
	a = m.M
	if a1g < 0 {
		eD = ts
		eE = cA
		eF = aA
		eG = dc
		eH = bI
		goto w
	}
xz:
	afo = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < afo {
		goto kD
	}
	afp = afo + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = afp
	if afp != 0 {
		goto kD
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
kD:
	a1h = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	a1i = m.G23
	afq = m.G1
	afr = *(*int32)(unsafe.Add(a, uint32(afq)+uint32(_consts[341])))
	afs = *(*int32)(unsafe.Add(a, uint32(afq)+uint32(_consts[69])))
	if a1h != a1i {
		goto xA
	}
	a1j = m.Env.PyDict_SetItem(m, aA, afs, afr)
	a = m.M
	aft = a1j
xB:
	afu = 0
	if afu <= aft {
		goto xC
	}
	bR = 875
	bS = aA
	bT = dc
	bU = afu
	bV = bI
	goto j
xA:
	a1k = m.Env.PyObject_SetItem(m, aA, afs, afr)
	a = m.M
	aft = a1k
	goto xB
xC:
	a1l = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	a1m = m.G23
	a1n = m.G1
	afv = *(*int32)(unsafe.Add(a, uint32(a1n)+uint32(_consts[91])))
	if a1l != a1m {
		goto xD
	}
	a1o = m.G34
	a1p = m.Env.PyDict_SetItem(m, aA, afv, a1o)
	a = m.M
	afw = a1p
xE:
	afx = 0
	if afx <= afw {
		goto xF
	}
	bR = 876
	bS = aA
	bT = dc
	bU = afx
	bV = bI
	goto j
xD:
	a1q = m.G34
	a1r = m.Env.PyObject_SetItem(m, aA, afv, a1q)
	a = m.M
	afw = a1r
	goto xE
xF:
	afy = 0
	pb = m.G1
	a1s = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[342])))
	a1t = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[57])))
	a1u = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[1])))
	a1v = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[343])))
	fC = Fn1000(m, pb+703184, afy, a1s, a1t, a1u, a1v)
	a = m.M
	if fC == 0 {
		bR = 878
		bS = aA
		bT = dc
		bU = afy
		bV = bI
		goto j
	}
	a1w = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fC)
	a = m.M
	a1x = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	a1y = m.G23
	a1z = m.G1
	afz = *(*int32)(unsafe.Add(a, uint32(a1z)+uint32(_consts[100])))
	if a1x != a1y {
		goto xG
	}
	a1A = m.Env.PyDict_SetItem(m, aA, afz, fC)
	a = m.M
	afA = a1A
xH:
	afB = 0
	if afB <= afA {
		goto xI
	}
	ea = 878
	eb = fC
	ec = aA
	ed = dc
	ee = afB
	ef = bI
	goto t
xG:
	a1B = m.Env.PyObject_SetItem(m, aA, afz, fC)
	a = m.M
	afA = a1B
	goto xH
xI:
	afC = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < afC {
		goto kE
	}
	afD = afC + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = afD
	if afD != 0 {
		goto kE
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
kE:
	a1C = m.G1
	a1D = *(*int32)(unsafe.Add(a, uint32(a1C)+uint32(_consts[340])))
	is = Fn1005(m, dc, a1D, bI, aA)
	a = m.M
	if is == 0 {
		bR = 874
		bS = aA
		bT = dc
		bU = 0
		bV = bI
		goto j
	}
	a1E = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, is)
	a = m.M
	afE = 0
	afF = m.G1
	a1F = *(*int32)(unsafe.Add(a, uint32(afF)+uint32(_consts[1])))
	a1G = *(*int32)(unsafe.Add(a, uint32(afF)+uint32(_consts[340])))
	a1H = m.Env.PyDict_SetItem(m, a1F, a1G, is)
	a = m.M
	if !(afE <= a1H) {
		ea = 874
		eb = is
		ec = aA
		ed = dc
		ee = afE
		ef = bI
		goto t
	}
	afG = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < afG {
		goto kF
	}
	afH = afG + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = afH
	if afH != 0 {
		goto kF
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
kF:
	afI = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < afI {
		goto kG
	}
	afJ = afI + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = afJ
	if afJ != 0 {
		goto kG
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
kG:
	afK = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < afK {
		goto kH
	}
	afL = afK + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = afL
	if afL != 0 {
		goto kH
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
kH:
	afM = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < afM {
		goto kI
	}
	afN = afM + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = afN
	if afN != 0 {
		goto kI
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
kI:
	a1I = m.G1
	a1J = *(*int32)(unsafe.Add(a, uint32(a1I)+uint32(_consts[340])))
	mJ = Fn998(m, a1J)
	a = m.M
	if mJ == 0 {
		c = 1
		d = 883
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mJ
	cB = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if cB == 0 {
		rq = 883
		rr = mJ
		goto ak
	}
	afO = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 1073741823 < afO {
		goto kJ
	}
	afP = afO + -1
	*(*int32)(unsafe.Add(a, uint32(mJ))) = afP
	if afP != 0 {
		goto kJ
	}
	m.Env.X_Py_Dealloc(m, mJ)
	a = m.M
kJ:
	afQ = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < afQ {
		goto xJ
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = afQ + 1
xJ:
	xM = 883
	dd = Fn1002(m, cB)
	a = m.M
	if dd == 0 {
		uU = xM
		qO = cB
		goto ap
	}
	afR = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < afR {
		goto kK
	}
	afS = afR + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = afS
	if afS != 0 {
		goto kK
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
kK:
	ey = Fn1003(m, dd)
	a = m.M
	if ey == 0 {
		qW = xM
		qX = dd
		qY = cB
		goto aa
	}
	afT = m.G1
	afU = *(*int32)(unsafe.Add(a, uint32(afT)+uint32(_consts[344])))
	a1K = *(*int32)(unsafe.Add(a, uint32(afT)+uint32(_consts[57])))
	afV = 0
	dN = Fn1004(m, ey, dd, afU, afU, a1K, afV)
	a = m.M
	if dN == afV {
		fc = xM
		fd = dd
		fe = cB
		ff = ey
		goto B
	}
	if dd == cB {
		goto xK
	}
	afW = 0
	a1L = m.G1
	a1M = m.Env.PyDict_SetItemString(m, dN, a1L+79663, cB)
	a = m.M
	if !(afW <= a1M) {
		ea = 883
		eb = dN
		ec = dd
		ed = cB
		ee = afW
		ef = ey
		goto t
	}
xK:
	afX = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < afX {
		goto kL
	}
	afY = afX + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = afY
	if afY != 0 {
		goto kL
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
kL:
	a1N = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	a1O = m.G23
	afZ = m.G1
	af0 = *(*int32)(unsafe.Add(a, uint32(afZ)+uint32(_consts[345])))
	af1 = *(*int32)(unsafe.Add(a, uint32(afZ)+uint32(_consts[69])))
	if a1N != a1O {
		goto xL
	}
	a1P = m.Env.PyDict_SetItem(m, dN, af1, af0)
	a = m.M
	af2 = a1P
xM:
	xN = 0
	if xN <= af2 {
		goto xN
	}
	eg = 884
	eh = dN
	ei = dd
	ej = xN
	ek = ey
	goto s
xL:
	a1Q = m.Env.PyObject_SetItem(m, dN, af1, af0)
	a = m.M
	af2 = a1Q
	goto xM
xN:
	a1R = m.G1
	a1S = *(*int32)(unsafe.Add(a, uint32(a1R)+uint32(_consts[344])))
	it = Fn1005(m, ey, a1S, dd, dN)
	a = m.M
	if it == 0 {
		eg = 883
		eh = dN
		ei = dd
		ej = xN
		ek = ey
		goto s
	}
	a1T = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, it)
	a = m.M
	af3 = m.G1
	a1U = *(*int32)(unsafe.Add(a, uint32(af3)+uint32(_consts[1])))
	a1V = *(*int32)(unsafe.Add(a, uint32(af3)+uint32(_consts[344])))
	a1W = m.Env.PyDict_SetItem(m, a1U, a1V, it)
	a = m.M
	if !(0 <= a1W) {
		tt = 0
		f = 883
		e = dN
		g = dd
		h = tt
		i = tt
		j = it
		k = tt
		l = tt
		n = ey
		goto b
	}
	af4 = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < af4 {
		goto kM
	}
	af5 = af4 + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = af5
	if af5 != 0 {
		goto kM
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
kM:
	af6 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < af6 {
		goto kN
	}
	af7 = af6 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = af7
	if af7 != 0 {
		goto kN
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
kN:
	af8 = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < af8 {
		goto kO
	}
	af9 = af8 + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = af9
	if af9 != 0 {
		goto kO
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
kO:
	aga = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < aga {
		goto kP
	}
	agb = aga + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = agb
	if agb != 0 {
		goto kP
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
kP:
	a1X = m.G1
	a1Y = *(*int32)(unsafe.Add(a, uint32(a1X)+uint32(_consts[344])))
	mK = Fn998(m, a1Y)
	a = m.M
	if mK == 0 {
		c = 1
		d = 887
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mK
	cC = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if cC == 0 {
		qM = 887
		qN = mK
		goto ac
	}
	agc = *(*int32)(unsafe.Add(a, uint32(mK)))
	if 1073741823 < agc {
		goto kQ
	}
	agd = agc + -1
	*(*int32)(unsafe.Add(a, uint32(mK))) = agd
	if agd != 0 {
		goto kQ
	}
	m.Env.X_Py_Dealloc(m, mK)
	a = m.M
kQ:
	age = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < age {
		goto xO
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = age + 1
xO:
	de = Fn1002(m, cC)
	a = m.M
	if de == 0 {
		uT = 887
		qL = cC
		goto aq
	}
	agf = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < agf {
		goto kR
	}
	agg = agf + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = agg
	if agg != 0 {
		goto kR
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
kR:
	pc = 887
	ez = Fn1003(m, de)
	a = m.M
	if ez == 0 {
		as6 = pc
		as7 = de
		as8 = cC
		goto dJ
	}
	agh = m.G1
	agi = *(*int32)(unsafe.Add(a, uint32(agh)+uint32(_consts[346])))
	a1Z = *(*int32)(unsafe.Add(a, uint32(agh)+uint32(_consts[57])))
	agj = 0
	dO = Fn1004(m, ez, de, agi, agi, a1Z, agj)
	a = m.M
	if dO == agj {
		uP = pc
		uQ = de
		uR = ez
		uS = cC
		goto ar
	}
	if de == cC {
		goto xP
	}
	a10 = m.G1
	a11 = m.Env.PyDict_SetItemString(m, dO, a10+79663, cC)
	a = m.M
	if a11 < 0 {
		uK = pc
		uL = de
		uM = ez
		uN = cC
		uO = dO
		goto as
	}
xP:
	agk = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < agk {
		goto kS
	}
	agl = agk + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = agl
	if agl != 0 {
		goto kS
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
kS:
	a12 = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	a13 = m.G23
	agm = m.G1
	agn = *(*int32)(unsafe.Add(a, uint32(agm)+uint32(_consts[347])))
	ago = *(*int32)(unsafe.Add(a, uint32(agm)+uint32(_consts[69])))
	if a12 != a13 {
		goto xQ
	}
	a14 = m.Env.PyDict_SetItem(m, dO, ago, agn)
	a = m.M
	agp = a14
xR:
	xO = 0
	if xO <= agp {
		goto xS
	}
	qE = 888
	qF = de
	qG = ez
	qH = dO
	qI = xO
	goto ad
xQ:
	a15 = m.Env.PyObject_SetItem(m, dO, ago, agn)
	a = m.M
	agp = a15
	goto xR
xS:
	a16 = m.G1
	a17 = *(*int32)(unsafe.Add(a, uint32(a16)+uint32(_consts[346])))
	iu = Fn1005(m, ez, a17, de, dO)
	a = m.M
	if iu == 0 {
		jP = pc
		jQ = de
		jR = ez
		jS = dO
		jT = xO
		goto L
	}
	a18 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iu)
	a = m.M
	agq = m.G1
	a19 = *(*int32)(unsafe.Add(a, uint32(agq)+uint32(_consts[1])))
	a2a = *(*int32)(unsafe.Add(a, uint32(agq)+uint32(_consts[346])))
	a2b = m.Env.PyDict_SetItem(m, a19, a2a, iu)
	a = m.M
	if !(0 <= a2b) {
		tu = 0
		f = pc
		e = de
		g = ez
		h = tu
		i = tu
		j = dO
		k = tu
		l = tu
		n = iu
		goto b
	}
	agr = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < agr {
		goto kT
	}
	ags = agr + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = ags
	if ags != 0 {
		goto kT
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
kT:
	agt = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < agt {
		goto kU
	}
	agu = agt + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = agu
	if agu != 0 {
		goto kU
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
kU:
	agv = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < agv {
		goto kV
	}
	agw = agv + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = agw
	if agw != 0 {
		goto kV
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
kV:
	agx = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < agx {
		goto kW
	}
	agy = agx + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = agy
	if agy != 0 {
		goto kW
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
kW:
	a2c = m.G1
	a2d = *(*int32)(unsafe.Add(a, uint32(a2c)+uint32(_consts[68])))
	mL = Fn998(m, a2d)
	a = m.M
	if mL == 0 {
		c = 1
		d = 890
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mL
	agz = 0
	cD = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if cD == 0 {
		jU = 890
		jV = mL
		jW = agz
		goto K
	}
	agA = *(*int32)(unsafe.Add(a, uint32(mL)))
	if 1073741823 < agA {
		goto kX
	}
	agB = agA + -1
	*(*int32)(unsafe.Add(a, uint32(mL))) = agB
	if agB != 0 {
		goto kX
	}
	m.Env.X_Py_Dealloc(m, mL)
	a = m.M
kX:
	agC = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < agC {
		goto xT
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = agC + 1
xT:
	cE = Fn1002(m, cD)
	a = m.M
	if cE == 0 {
		uD = 890
		qJ = cD
		uE = agz
		goto au
	}
	agD = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < agD {
		goto kY
	}
	agE = agD + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = agE
	if agE != 0 {
		goto kY
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
kY:
	dP = Fn1003(m, cE)
	a = m.M
	if dP == 0 {
		jX = 890
		jY = cD
		jZ = 0
		j0 = cE
		goto J
	}
	tv = 890
	agF = m.G1
	agG = *(*int32)(unsafe.Add(a, uint32(agF)+uint32(_consts[348])))
	a2e = *(*int32)(unsafe.Add(a, uint32(agF)+uint32(_consts[57])))
	agH = 0
	ba = Fn1004(m, dP, cE, agG, agG, a2e, agH)
	a = m.M
	if ba == agH {
		nl = tv
		nm = dP
		nn = cD
		no = cE
		goto P
	}
	if cE == cD {
		goto xU
	}
	a2f = m.G1
	a2g = m.Env.PyDict_SetItemString(m, ba, a2f+79663, cD)
	a = m.M
	if a2g < 0 {
		X = tv
		Y = dP
		Z = cD
		aa = cE
		ab = ba
		goto f
	}
xU:
	agI = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < agI {
		goto kZ
	}
	agJ = agI + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = agJ
	if agJ != 0 {
		goto kZ
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
kZ:
	a2h = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	a2i = m.G23
	agK = m.G1
	agL = *(*int32)(unsafe.Add(a, uint32(agK)+uint32(_consts[349])))
	agM = *(*int32)(unsafe.Add(a, uint32(agK)+uint32(_consts[69])))
	if a2h != a2i {
		goto xV
	}
	a2j = m.Env.PyDict_SetItem(m, ba, agM, agL)
	a = m.M
	agN = a2j
xW:
	agO = 0
	if agO <= agN {
		goto xX
	}
	L = 891
	N = dP
	O = agO
	P = cE
	Q = ba
	goto e
xV:
	a2k = m.Env.PyObject_SetItem(m, ba, agM, agL)
	a = m.M
	agN = a2k
	goto xW
xX:
	pd = m.G1
	agP = 0
	a2l = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[350])))
	a2m = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[57])))
	a2n = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[1])))
	a2o = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[351])))
	mM = Fn1000(m, pd+703200, agP, a2l, a2m, a2n, a2o)
	a = m.M
	if mM == agP {
		goto dN
	}
	a2p = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mM
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	a2q = m.G1
	a2r = *(*int32)(unsafe.Add(a, uint32(a2q)+uint32(_consts[83])))
	iv = Fn1001(m, a2r, b+100, -2147483647)
	a = m.M
	agQ = *(*int32)(unsafe.Add(a, uint32(mM)))
	if 1073741823 < agQ {
		goto k0
	}
	agR = agQ + -1
	*(*int32)(unsafe.Add(a, uint32(mM))) = agR
	if agR != 0 {
		goto k0
	}
	m.Env.X_Py_Dealloc(m, mM)
	a = m.M
k0:
	if iv == 0 {
		goto dN
	}
	a2s = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	a2t = m.G23
	a2u = m.G1
	agS = *(*int32)(unsafe.Add(a, uint32(a2u)+uint32(_consts[352])))
	if a2s != a2t {
		goto xY
	}
	a2v = m.Env.PyDict_SetItem(m, ba, agS, iv)
	a = m.M
	agT = a2v
xZ:
	if 0 <= agT {
		goto x0
	}
	agU = 0
	y = 893
	z = dP
	A = iv
	B = agU
	C = cE
	D = agU
	E = ba
	goto d
xY:
	a2w = m.Env.PyObject_SetItem(m, ba, agS, iv)
	a = m.M
	agT = a2w
	goto xZ
x0:
	agV = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < agV {
		goto k1
	}
	agW = agV + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = agW
	if agW != 0 {
		goto k1
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
k1:
	a2x = m.G1
	a2y = *(*int32)(unsafe.Add(a, uint32(a2x)+uint32(_consts[348])))
	iw = Fn1005(m, dP, a2y, cE, ba)
	a = m.M
	if iw == 0 {
		L = tv
		N = dP
		O = 0
		P = cE
		Q = ba
		goto e
	}
	a2z = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iw)
	a = m.M
	agX = m.G1
	a2A = *(*int32)(unsafe.Add(a, uint32(agX)+uint32(_consts[1])))
	a2B = *(*int32)(unsafe.Add(a, uint32(agX)+uint32(_consts[348])))
	a2C = m.Env.PyDict_SetItem(m, a2A, a2B, iw)
	a = m.M
	if !(0 <= a2C) {
		agY = 0
		y = tv
		z = dP
		A = iw
		B = agY
		C = cE
		D = agY
		E = ba
		goto d
	}
	agZ = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < agZ {
		goto k2
	}
	ag0 = agZ + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = ag0
	if ag0 != 0 {
		goto k2
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
k2:
	ag1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ag1 {
		goto k3
	}
	ag2 = ag1 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ag2
	if ag2 != 0 {
		goto k3
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
k3:
	ag3 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < ag3 {
		goto k4
	}
	ag4 = ag3 + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = ag4
	if ag4 != 0 {
		goto k4
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
k4:
	ag5 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ag5 {
		goto k5
	}
	ag6 = ag5 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = ag6
	if ag6 != 0 {
		goto k5
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
k5:
	a2D = m.G1
	a2E = *(*int32)(unsafe.Add(a, uint32(a2D)+uint32(_consts[68])))
	mN = Fn998(m, a2E)
	a = m.M
	if mN == 0 {
		c = 1
		d = 897
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mN
	cF = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if cF == 0 {
		eW = 897
		eX = mN
		goto y
	}
	ag7 = *(*int32)(unsafe.Add(a, uint32(mN)))
	if 1073741823 < ag7 {
		goto k6
	}
	ag8 = ag7 + -1
	*(*int32)(unsafe.Add(a, uint32(mN))) = ag8
	if ag8 != 0 {
		goto k6
	}
	m.Env.X_Py_Dealloc(m, mN)
	a = m.M
k6:
	ag9 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ag9 {
		goto x1
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = ag9 + 1
x1:
	tw = 897
	df = Fn1002(m, cF)
	a = m.M
	if df == 0 {
		as3 = tw
		yP = cF
		goto dL
	}
	aha = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aha {
		goto k7
	}
	ahb = aha + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ahb
	if ahb != 0 {
		goto k7
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
k7:
	eA = Fn1003(m, df)
	a = m.M
	if eA == 0 {
		asZ = tw
		as0 = cF
		as1 = df
		goto dM
	}
	ahc = m.G1
	ahd = *(*int32)(unsafe.Add(a, uint32(ahc)+uint32(_consts[353])))
	a2F = *(*int32)(unsafe.Add(a, uint32(ahc)+uint32(_consts[57])))
	ahe = 0
	dQ = Fn1004(m, eA, df, ahd, ahd, a2F, ahe)
	a = m.M
	if dQ == ahe {
		dj = tw
		dk = cF
		dl = eA
		dm = df
		goto q
	}
	if df == cF {
		goto x2
	}
	a2G = m.G1
	a2H = m.Env.PyDict_SetItemString(m, dQ, a2G+79663, cF)
	a = m.M
	if a2H < 0 {
		eD = tw
		eE = cF
		eF = dQ
		eG = eA
		eH = df
		goto w
	}
x2:
	ahf = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ahf {
		goto k8
	}
	ahg = ahf + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ahg
	if ahg != 0 {
		goto k8
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
k8:
	a2I = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	a2J = m.G23
	ahh = m.G1
	ahi = *(*int32)(unsafe.Add(a, uint32(ahh)+uint32(_consts[354])))
	ahj = *(*int32)(unsafe.Add(a, uint32(ahh)+uint32(_consts[69])))
	if a2I != a2J {
		goto x3
	}
	a2K = m.Env.PyDict_SetItem(m, dQ, ahj, ahi)
	a = m.M
	ahk = a2K
x4:
	xP = 0
	if xP <= ahk {
		goto x5
	}
	bR = 898
	bS = dQ
	bT = eA
	bU = xP
	bV = df
	goto j
x3:
	a2L = m.Env.PyObject_SetItem(m, dQ, ahj, ahi)
	a = m.M
	ahk = a2L
	goto x4
x5:
	a2M = m.G1
	a2N = *(*int32)(unsafe.Add(a, uint32(a2M)+uint32(_consts[353])))
	ix = Fn1005(m, eA, a2N, df, dQ)
	a = m.M
	if ix == 0 {
		bR = 897
		bS = dQ
		bT = eA
		bU = xP
		bV = df
		goto j
	}
	a2O = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ix)
	a = m.M
	ahl = 0
	ahm = m.G1
	a2P = *(*int32)(unsafe.Add(a, uint32(ahm)+uint32(_consts[1])))
	a2Q = *(*int32)(unsafe.Add(a, uint32(ahm)+uint32(_consts[353])))
	a2R = m.Env.PyDict_SetItem(m, a2P, a2Q, ix)
	a = m.M
	if !(ahl <= a2R) {
		ea = 897
		eb = ix
		ec = dQ
		ed = eA
		ee = ahl
		ef = df
		goto t
	}
	ahn = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < ahn {
		goto k9
	}
	aho = ahn + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = aho
	if aho != 0 {
		goto k9
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
k9:
	ahp = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < ahp {
		goto la
	}
	ahq = ahp + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = ahq
	if ahq != 0 {
		goto la
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
la:
	ahr = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < ahr {
		goto lb
	}
	ahs = ahr + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = ahs
	if ahs != 0 {
		goto lb
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
lb:
	aht = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aht {
		goto lc
	}
	ahu = aht + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = ahu
	if ahu != 0 {
		goto lc
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
lc:
	a2S = m.G15
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a2S
	bJ = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if bJ == 0 {
		c = 1
		d = 905
		goto a
	}
	ahv = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ahv {
		goto x6
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ahv + 1
x6:
	J = Fn1002(m, bJ)
	a = m.M
	if J == 0 {
		ahw = 0
		nx = 905
		ny = bJ
		nz = ahw
		nA = bJ
		nB = ahw
		goto R
	}
	ahx = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ahx {
		goto ld
	}
	ahy = ahx + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ahy
	if ahy != 0 {
		goto ld
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ld:
	S = Fn1003(m, J)
	a = m.M
	if S == 0 {
		vp = 905
		vq = J
		vr = bJ
		vs = 0
		goto aC
	}
	ahz = 0
	ahA = m.G1
	ahB = *(*int32)(unsafe.Add(a, uint32(ahA)+uint32(_consts[355])))
	a2T = *(*int32)(unsafe.Add(a, uint32(ahA)+uint32(_consts[57])))
	p = Fn1004(m, S, J, ahB, ahB, a2T, ahz)
	a = m.M
	if p == 0 {
		eY = 905
		eZ = J
		e0 = bJ
		e1 = 0
		e2 = S
		e3 = ahz
		goto z
	}
	if J == bJ {
		goto x7
	}
	ahC = 0
	a2U = m.G1
	a2V = m.Env.PyDict_SetItemString(m, p, a2U+79663, bJ)
	a = m.M
	if !(ahC <= a2V) {
		xQ = 0
		f = 905
		e = p
		g = J
		h = xQ
		i = xQ
		j = S
		k = xQ
		l = ahC
		n = bJ
		goto b
	}
x7:
	ahD = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ahD {
		goto le
	}
	ahE = ahD + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ahE
	if ahE != 0 {
		goto le
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
le:
	xR = 905
	ahF = 0
	V = m.Env.PyList_New(m, ahF)
	a = m.M
	if V == ahF {
		nl = xR
		nm = p
		nn = J
		no = S
		goto P
	}
	a2W = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a2X = m.G23
	a2Y = m.G1
	ahG = *(*int32)(unsafe.Add(a, uint32(a2Y)+uint32(_consts[91])))
	if a2W != a2X {
		goto x8
	}
	a2Z = m.G33
	a20 = m.Env.PyDict_SetItem(m, p, ahG, a2Z)
	a = m.M
	ahH = a20
x9:
	ahI = 0
	if ahI <= ahH {
		goto ya
	}
	ea = 907
	eb = p
	ec = J
	ed = S
	ee = ahI
	ef = V
	goto t
x8:
	a21 = m.G33
	a22 = m.Env.PyObject_SetItem(m, p, ahG, a21)
	a = m.M
	ahH = a22
	goto x9
ya:
	a23 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a24 = m.G23
	a25 = m.G1
	ahJ = *(*int32)(unsafe.Add(a, uint32(a25)+uint32(_consts[71])))
	if a23 != a24 {
		goto yb
	}
	a26 = m.G33
	a27 = m.Env.PyDict_SetItem(m, p, ahJ, a26)
	a = m.M
	ahK = a27
yc:
	ahL = 0
	if ahL <= ahK {
		goto yd
	}
	ea = 908
	eb = p
	ec = J
	ed = S
	ee = ahL
	ef = V
	goto t
yb:
	a28 = m.G33
	a29 = m.Env.PyObject_SetItem(m, p, ahJ, a28)
	a = m.M
	ahK = a29
	goto yc
yd:
	a3a = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a3b = m.G23
	a3c = m.G1
	ahM = *(*int32)(unsafe.Add(a, uint32(a3c)+uint32(_consts[70])))
	if a3a != a3b {
		goto ye
	}
	a3d = m.G33
	a3e = m.Env.PyDict_SetItem(m, p, ahM, a3d)
	a = m.M
	ahN = a3e
yf:
	xS = 0
	if xS <= ahN {
		goto yg
	}
	ea = 909
	eb = p
	ec = J
	ed = S
	ee = xS
	ef = V
	goto t
ye:
	a3f = m.G33
	a3g = m.Env.PyObject_SetItem(m, p, ahM, a3f)
	a = m.M
	ahN = a3g
	goto yf
yg:
	pe = m.G1
	a3h = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[356])))
	a3i = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[57])))
	a3j = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[1])))
	a3k = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[357])))
	fD = Fn1000(m, pe+703216, 1, a3h, a3i, a3j, a3k)
	a = m.M
	if fD == 0 {
		xT = 0
		f = 911
		e = p
		g = J
		h = xT
		i = xT
		j = S
		k = xT
		l = xS
		n = V
		goto b
	}
	a3l = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fD)
	a = m.M
	a3m = m.Env.PyList_Append(m, V, fD)
	a = m.M
	a3n = m.G1
	a3o = *(*int32)(unsafe.Add(a, uint32(a3n)+uint32(_consts[358])))
	a3p = Fn1007(m, p, a3o, fD)
	a = m.M
	if !(0 <= a3p) {
		xU = 0
		f = 911
		e = p
		g = J
		h = xU
		i = xU
		j = S
		k = xU
		l = fD
		n = V
		goto b
	}
	ahO = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < ahO {
		goto lf
	}
	ahP = ahO + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = ahP
	if ahP != 0 {
		goto lf
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
lf:
	pf = m.G1
	a3q = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[359])))
	a3r = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[57])))
	a3s = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[1])))
	a3t = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[360])))
	fa = Fn1000(m, pf+703232, 0, a3q, a3r, a3s, a3t)
	a = m.M
	if fa == 0 {
		X = 917
		Y = p
		Z = J
		aa = S
		ab = V
		goto f
	}
	a3u = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fa)
	a = m.M
	a3v = m.Env.PyList_Append(m, V, fa)
	a = m.M
	a3w = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a3x = m.G23
	a3y = m.G1
	ahQ = *(*int32)(unsafe.Add(a, uint32(a3y)+uint32(_consts[80])))
	if a3w != a3x {
		goto yh
	}
	a3z = m.Env.PyDict_SetItem(m, p, ahQ, fa)
	a = m.M
	ahR = a3z
yi:
	if 0 <= ahR {
		goto yj
	}
	xV = 0
	f = 917
	e = p
	g = J
	h = xV
	i = xV
	j = S
	k = xV
	l = fa
	n = V
	goto b
yh:
	a3A = m.Env.PyObject_SetItem(m, p, ahQ, fa)
	a = m.M
	ahR = a3A
	goto yi
yj:
	ahS = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < ahS {
		goto lg
	}
	ahT = ahS + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = ahT
	if ahT != 0 {
		goto lg
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
lg:
	pg = m.G1
	a3B = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[361])))
	a3C = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[57])))
	a3D = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[1])))
	a3E = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[362])))
	fE = Fn1000(m, pg+703248, 0, a3B, a3C, a3D, a3E)
	a = m.M
	if fE == 0 {
		X = 920
		Y = p
		Z = J
		aa = S
		ab = V
		goto f
	}
	a3F = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fE)
	a = m.M
	a3G = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a3H = m.G23
	a3I = m.G1
	ahU = *(*int32)(unsafe.Add(a, uint32(a3I)+uint32(_consts[104])))
	if a3G != a3H {
		goto yk
	}
	a3J = m.Env.PyDict_SetItem(m, p, ahU, fE)
	a = m.M
	ahV = a3J
yl:
	if 0 <= ahV {
		goto ym
	}
	xW = 0
	f = 920
	e = p
	g = J
	h = xW
	i = xW
	j = S
	k = xW
	l = fE
	n = V
	goto b
yk:
	a3K = m.Env.PyObject_SetItem(m, p, ahU, fE)
	a = m.M
	ahV = a3K
	goto yl
ym:
	ahW = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < ahW {
		goto lh
	}
	ahX = ahW + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = ahX
	if ahX != 0 {
		goto lh
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
lh:
	ph = m.G1
	ahY = 0
	a3L = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[363])))
	a3M = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[57])))
	a3N = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[1])))
	a3O = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[364])))
	mO = Fn1000(m, ph+703264, ahY, a3L, a3M, a3N, a3O)
	a = m.M
	if mO == ahY {
		goto dO
	}
	a3P = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mO
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	a3Q = m.G1
	a3R = *(*int32)(unsafe.Add(a, uint32(a3Q)+uint32(_consts[83])))
	iy = Fn1001(m, a3R, b+100, -2147483647)
	a = m.M
	ahZ = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < ahZ {
		goto li
	}
	ah0 = ahZ + -1
	*(*int32)(unsafe.Add(a, uint32(mO))) = ah0
	if ah0 != 0 {
		goto li
	}
	m.Env.X_Py_Dealloc(m, mO)
	a = m.M
li:
	if iy == 0 {
		goto dO
	}
	a3S = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a3T = m.G23
	a3U = m.G1
	ah1 = *(*int32)(unsafe.Add(a, uint32(a3U)+uint32(_consts[87])))
	if a3S != a3T {
		goto yn
	}
	a3V = m.Env.PyDict_SetItem(m, p, ah1, iy)
	a = m.M
	ah2 = a3V
yo:
	if 0 <= ah2 {
		goto yp
	}
	xX = 0
	f = 923
	e = p
	g = J
	h = xX
	i = xX
	j = S
	k = xX
	l = iy
	n = V
	goto b
yn:
	a3W = m.Env.PyObject_SetItem(m, p, ah1, iy)
	a = m.M
	ah2 = a3W
	goto yo
yp:
	ah3 = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < ah3 {
		goto lj
	}
	ah4 = ah3 + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = ah4
	if ah4 != 0 {
		goto lj
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
lj:
	pi = m.G1
	a3X = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[365])))
	a3Y = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[57])))
	a3Z = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[1])))
	a30 = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[366])))
	eS = Fn1000(m, pi+703280, 0, a3X, a3Y, a3Z, a30)
	a = m.M
	if eS == 0 {
		X = 927
		Y = p
		Z = J
		aa = S
		ab = V
		goto f
	}
	a31 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eS)
	a = m.M
	a32 = m.Env.PyList_Append(m, V, eS)
	a = m.M
	a33 = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(a33)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(eS)+64)) = xY
	ah5 = *(*int32)(unsafe.Add(a, uint32(xY)))
	if 1073741823 < ah5 {
		goto yq
	}
	*(*int32)(unsafe.Add(a, uint32(xY))) = ah5 + 1
yq:
	a34 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a35 = m.G23
	a36 = m.G1
	ah6 = *(*int32)(unsafe.Add(a, uint32(a36)+uint32(_consts[110])))
	if a34 != a35 {
		goto yr
	}
	a37 = m.Env.PyDict_SetItem(m, p, ah6, eS)
	a = m.M
	ah7 = a37
ys:
	if 0 <= ah7 {
		goto yt
	}
	xZ = 0
	f = 927
	e = p
	g = J
	h = xZ
	i = xZ
	j = S
	k = xZ
	l = eS
	n = V
	goto b
yr:
	a38 = m.Env.PyObject_SetItem(m, p, ah6, eS)
	a = m.M
	ah7 = a38
	goto ys
yt:
	ah8 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < ah8 {
		goto lk
	}
	ah9 = ah8 + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = ah9
	if ah9 != 0 {
		goto lk
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
lk:
	pj = m.G1
	a39 = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[367])))
	a4a = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[57])))
	a4b = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[1])))
	a4c = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[368])))
	fF = Fn1000(m, pj+703296, 0, a39, a4a, a4b, a4c)
	a = m.M
	if fF == 0 {
		X = 936
		Y = p
		Z = J
		aa = S
		ab = V
		goto f
	}
	a4d = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fF)
	a = m.M
	a4e = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a4f = m.G23
	a4g = m.G1
	aia = *(*int32)(unsafe.Add(a, uint32(a4g)+uint32(_consts[369])))
	if a4e != a4f {
		goto yu
	}
	a4h = m.Env.PyDict_SetItem(m, p, aia, fF)
	a = m.M
	aib = a4h
yv:
	if 0 <= aib {
		goto yw
	}
	x0 = 0
	f = 936
	e = p
	g = J
	h = x0
	i = x0
	j = S
	k = x0
	l = fF
	n = V
	goto b
yu:
	a4i = m.Env.PyObject_SetItem(m, p, aia, fF)
	a = m.M
	aib = a4i
	goto yv
yw:
	aic = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < aic {
		goto ll
	}
	aid = aic + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = aid
	if aid != 0 {
		goto ll
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
ll:
	pk = m.G1
	aie = 0
	a4j = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[370])))
	a4k = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[57])))
	a4l = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[1])))
	a4m = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[371])))
	mP = Fn1000(m, pk+703312, aie, a4j, a4k, a4l, a4m)
	a = m.M
	if mP == aie {
		goto dP
	}
	a4n = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mP
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	a4o = m.G1
	a4p = *(*int32)(unsafe.Add(a, uint32(a4o)+uint32(_consts[83])))
	iz = Fn1001(m, a4p, b+100, -2147483647)
	a = m.M
	aif = *(*int32)(unsafe.Add(a, uint32(mP)))
	if 1073741823 < aif {
		goto lm
	}
	aig = aif + -1
	*(*int32)(unsafe.Add(a, uint32(mP))) = aig
	if aig != 0 {
		goto lm
	}
	m.Env.X_Py_Dealloc(m, mP)
	a = m.M
lm:
	if iz == 0 {
		goto dP
	}
	a4q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a4r = m.G23
	a4s = m.G1
	aih = *(*int32)(unsafe.Add(a, uint32(a4s)+uint32(_consts[94])))
	if a4q != a4r {
		goto yx
	}
	a4t = m.Env.PyDict_SetItem(m, p, aih, iz)
	a = m.M
	aii = a4t
yy:
	if 0 <= aii {
		goto yz
	}
	x1 = 0
	f = 940
	e = p
	g = J
	h = x1
	i = x1
	j = S
	k = x1
	l = iz
	n = V
	goto b
yx:
	a4u = m.Env.PyObject_SetItem(m, p, aih, iz)
	a = m.M
	aii = a4u
	goto yy
yz:
	aij = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < aij {
		goto ln
	}
	aik = aij + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = aik
	if aik != 0 {
		goto ln
	}
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
ln:
	pl = m.G1
	a4v = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[372])))
	a4w = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[57])))
	a4x = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[1])))
	a4y = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[373])))
	fG = Fn1000(m, pl+703328, 0, a4v, a4w, a4x, a4y)
	a = m.M
	if fG == 0 {
		X = 944
		Y = p
		Z = J
		aa = S
		ab = V
		goto f
	}
	a4z = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fG)
	a = m.M
	a4A = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a4B = m.G23
	a4C = m.G1
	ail = *(*int32)(unsafe.Add(a, uint32(a4C)+uint32(_consts[97])))
	if a4A != a4B {
		goto yA
	}
	a4D = m.Env.PyDict_SetItem(m, p, ail, fG)
	a = m.M
	aim = a4D
yB:
	if 0 <= aim {
		goto yC
	}
	x2 = 0
	f = 944
	e = p
	g = J
	h = x2
	i = x2
	j = S
	k = x2
	l = fG
	n = V
	goto b
yA:
	a4E = m.Env.PyObject_SetItem(m, p, ail, fG)
	a = m.M
	aim = a4E
	goto yB
yC:
	ain = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < ain {
		goto lo
	}
	aio = ain + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = aio
	if aio != 0 {
		goto lo
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
lo:
	pm = m.G1
	a4F = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[374])))
	a4G = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[57])))
	a4H = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[1])))
	a4I = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[375])))
	fH = Fn1000(m, pm+703344, 0, a4F, a4G, a4H, a4I)
	a = m.M
	if fH == 0 {
		X = 947
		Y = p
		Z = J
		aa = S
		ab = V
		goto f
	}
	a4J = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fH)
	a = m.M
	a4K = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a4L = m.G23
	a4M = m.G1
	aip = *(*int32)(unsafe.Add(a, uint32(a4M)+uint32(_consts[376])))
	if a4K != a4L {
		goto yD
	}
	a4N = m.Env.PyDict_SetItem(m, p, aip, fH)
	a = m.M
	aiq = a4N
yE:
	if 0 <= aiq {
		goto yF
	}
	x3 = 0
	f = 947
	e = p
	g = J
	h = x3
	i = x3
	j = S
	k = x3
	l = fH
	n = V
	goto b
yD:
	a4O = m.Env.PyObject_SetItem(m, p, aip, fH)
	a = m.M
	aiq = a4O
	goto yE
yF:
	air = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < air {
		goto lp
	}
	ais = air + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = ais
	if ais != 0 {
		goto lp
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
lp:
	a4P = m.G1
	a4Q = *(*int32)(unsafe.Add(a, uint32(a4P)+uint32(_consts[355])))
	fI = Fn1005(m, S, a4Q, J, p)
	a = m.M
	if fI == 0 {
		ea = xR
		eb = p
		ec = J
		ed = S
		ee = 0
		ef = V
		goto t
	}
	a4R = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fI)
	a = m.M
	Fn1006(m, V, fI)
	a = m.M
	ait = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ait {
		goto lq
	}
	aiu = ait + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aiu
	if aiu != 0 {
		goto lq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
lq:
	aiv = m.G1
	a4S = *(*int32)(unsafe.Add(a, uint32(aiv)+uint32(_consts[1])))
	a4T = *(*int32)(unsafe.Add(a, uint32(aiv)+uint32(_consts[355])))
	a4U = m.Env.PyDict_SetItem(m, a4S, a4T, fI)
	a = m.M
	if !(0 <= a4U) {
		aiw = 0
		eI = xR
		eJ = p
		eK = J
		eL = aiw
		eM = S
		eN = aiw
		eO = fI
		goto v
	}
	aix = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < aix {
		goto lr
	}
	aiy = aix + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = aiy
	if aiy != 0 {
		goto lr
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
lr:
	aiz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aiz {
		goto ls
	}
	aiA = aiz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aiA
	if aiA != 0 {
		goto ls
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ls:
	aiB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aiB {
		goto lt
	}
	aiC = aiB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aiC
	if aiC != 0 {
		goto lt
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
lt:
	aiD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aiD {
		goto lu
	}
	aiE = aiD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aiE
	if aiE != 0 {
		goto lu
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
lu:
	a4V = m.G1
	a4W = *(*int32)(unsafe.Add(a, uint32(a4V)+uint32(_consts[355])))
	mQ = Fn998(m, a4W)
	a = m.M
	if mQ == 0 {
		c = 1
		d = 951
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mQ
	bK = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if bK == 0 {
		qM = 951
		qN = mQ
		goto ac
	}
	aiF = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if 1073741823 < aiF {
		goto lv
	}
	aiG = aiF + -1
	*(*int32)(unsafe.Add(a, uint32(mQ))) = aiG
	if aiG != 0 {
		goto lv
	}
	m.Env.X_Py_Dealloc(m, mQ)
	a = m.M
lv:
	aiH = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aiH {
		goto yG
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = aiH + 1
yG:
	bL = Fn1002(m, bK)
	a = m.M
	if bL == 0 {
		x4 = 0
		eY = 951
		eZ = bK
		e0 = x4
		e1 = x4
		e2 = bK
		e3 = x4
		goto z
	}
	aiI = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aiI {
		goto lw
	}
	aiJ = aiI + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = aiJ
	if aiJ != 0 {
		goto lw
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
lw:
	pn = 951
	dg = Fn1003(m, bL)
	a = m.M
	if dg == 0 {
		asV = pn
		asW = bL
		asX = bK
		goto dQ
	}
	x5 = 0
	aiK = m.G1
	aiL = *(*int32)(unsafe.Add(a, uint32(aiK)+uint32(_consts[377])))
	a4X = *(*int32)(unsafe.Add(a, uint32(aiK)+uint32(_consts[57])))
	aQ = Fn1004(m, dg, bL, aiL, aiL, a4X, x5)
	a = m.M
	if aQ == x5 {
		X = pn
		Y = bL
		Z = dg
		aa = bK
		ab = x5
		goto f
	}
	if bL == bK {
		goto yH
	}
	a4Y = m.G1
	a4Z = m.Env.PyDict_SetItemString(m, aQ, a4Y+79663, bK)
	a = m.M
	if a4Z < 0 {
		jP = pn
		jQ = bL
		jR = dg
		jS = bK
		jT = aQ
		goto L
	}
yH:
	aiM = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aiM {
		goto lx
	}
	aiN = aiM + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = aiN
	if aiN != 0 {
		goto lx
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
lx:
	x6 = 0
	po = m.G1
	a40 = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[378])))
	a41 = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[57])))
	a42 = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[1])))
	a43 = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[379])))
	mR = Fn1000(m, po+703360, x6, a40, a41, a42, a43)
	a = m.M
	if mR == x6 {
		asU = x6
		goto dR
	}
	a44 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mR
	aiO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aiO
	a45 = m.G1
	a46 = *(*int32)(unsafe.Add(a, uint32(a45)+uint32(_consts[83])))
	iA = Fn1001(m, a46, b+100, -2147483647)
	a = m.M
	aiP = *(*int32)(unsafe.Add(a, uint32(mR)))
	if 1073741823 < aiP {
		goto ly
	}
	aiQ = aiP + -1
	*(*int32)(unsafe.Add(a, uint32(mR))) = aiQ
	if aiQ != 0 {
		goto ly
	}
	m.Env.X_Py_Dealloc(m, mR)
	a = m.M
ly:
	if iA == 0 {
		asU = aiO
		goto dR
	}
	a47 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	a48 = m.G23
	a49 = m.G1
	aiR = *(*int32)(unsafe.Add(a, uint32(a49)+uint32(_consts[84])))
	if a47 != a48 {
		goto yI
	}
	a5a = m.Env.PyDict_SetItem(m, aQ, aiR, iA)
	a = m.M
	aiS = a5a
yJ:
	if 0 <= aiS {
		goto yK
	}
	tx = 0
	f = 953
	e = bL
	g = dg
	h = tx
	i = tx
	j = iA
	k = tx
	l = aQ
	n = tx
	goto b
yI:
	a5b = m.Env.PyObject_SetItem(m, aQ, aiR, iA)
	a = m.M
	aiS = a5b
	goto yJ
yK:
	aiT = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < aiT {
		goto lz
	}
	aiU = aiT + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = aiU
	if aiU != 0 {
		goto lz
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
lz:
	aiV = 0
	pp = m.G1
	a5c = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[380])))
	a5d = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[57])))
	a5e = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[1])))
	a5f = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[381])))
	fJ = Fn1000(m, pp+703376, aiV, a5c, a5d, a5e, a5f)
	a = m.M
	if fJ == 0 {
		jP = 957
		jQ = bL
		jR = dg
		jS = aiV
		jT = aQ
		goto L
	}
	a5g = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fJ)
	a = m.M
	a5h = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	a5i = m.G23
	a5j = m.G1
	aiW = *(*int32)(unsafe.Add(a, uint32(a5j)+uint32(_consts[90])))
	if a5h != a5i {
		goto yL
	}
	a5k = m.Env.PyDict_SetItem(m, aQ, aiW, fJ)
	a = m.M
	aiX = a5k
yM:
	if 0 <= aiX {
		goto yN
	}
	ty = 0
	f = 957
	e = bL
	g = dg
	h = ty
	i = ty
	j = fJ
	k = ty
	l = aQ
	n = ty
	goto b
yL:
	a5l = m.Env.PyObject_SetItem(m, aQ, aiW, fJ)
	a = m.M
	aiX = a5l
	goto yM
yN:
	aiY = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < aiY {
		goto lA
	}
	aiZ = aiY + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = aiZ
	if aiZ != 0 {
		goto lA
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
lA:
	a5m = m.G1
	a5n = *(*int32)(unsafe.Add(a, uint32(a5m)+uint32(_consts[377])))
	iB = Fn1005(m, dg, a5n, bL, aQ)
	a = m.M
	if iB == 0 {
		asQ = pn
		asR = bL
		asS = dg
		asT = aQ
		goto dS
	}
	a5o = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iB)
	a = m.M
	ai0 = m.G1
	a5p = *(*int32)(unsafe.Add(a, uint32(ai0)+uint32(_consts[1])))
	a5q = *(*int32)(unsafe.Add(a, uint32(ai0)+uint32(_consts[377])))
	a5r = m.Env.PyDict_SetItem(m, a5p, a5q, iB)
	a = m.M
	if !(0 <= a5r) {
		tz = 0
		f = pn
		e = bL
		g = dg
		h = tz
		i = tz
		j = iB
		k = tz
		l = aQ
		n = tz
		goto b
	}
	ai1 = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < ai1 {
		goto lB
	}
	ai2 = ai1 + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = ai2
	if ai2 != 0 {
		goto lB
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
lB:
	ai3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ai3 {
		goto lC
	}
	ai4 = ai3 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ai4
	if ai4 != 0 {
		goto lC
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
lC:
	ai5 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < ai5 {
		goto lD
	}
	ai6 = ai5 + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = ai6
	if ai6 != 0 {
		goto lD
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
lD:
	ai7 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ai7 {
		goto lE
	}
	ai8 = ai7 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ai8
	if ai8 != 0 {
		goto lE
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
lE:
	a5s = m.G1
	a5t = *(*int32)(unsafe.Add(a, uint32(a5s)+uint32(_consts[355])))
	mS = Fn998(m, a5t)
	a = m.M
	if mS == 0 {
		c = 1
		d = 961
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mS
	ai9 = 0
	bM = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if bM == 0 {
		aja = 0
		yp = 961
		yq = mS
		yr = aja
		ys = ai9
		yt = aja
		goto iO
	}
	ajb = *(*int32)(unsafe.Add(a, uint32(mS)))
	if 1073741823 < ajb {
		goto lF
	}
	ajc = ajb + -1
	*(*int32)(unsafe.Add(a, uint32(mS))) = ajc
	if ajc != 0 {
		goto lF
	}
	m.Env.X_Py_Dealloc(m, mS)
	a = m.M
lF:
	ajd = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ajd {
		goto yO
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = ajd + 1
yO:
	bN = Fn1002(m, bM)
	a = m.M
	if bN == 0 {
		pq = 0
		f = 961
		e = bM
		g = bM
		h = pq
		i = pq
		j = ai9
		k = pq
		l = pq
		n = pq
		goto b
	}
	aje = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < aje {
		goto lG
	}
	ajf = aje + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ajf
	if ajf != 0 {
		goto lG
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
lG:
	dh = Fn1003(m, bN)
	a = m.M
	if dh == 0 {
		tA = 0
		q = 961
		r = tA
		s = bM
		t = tA
		u = tA
		v = tA
		w = bN
		goto c
	}
	tB = 961
	ajg = m.G1
	ajh = *(*int32)(unsafe.Add(a, uint32(ajg)+uint32(_consts[382])))
	a5u = *(*int32)(unsafe.Add(a, uint32(ajg)+uint32(_consts[57])))
	aR = Fn1004(m, dh, bN, ajh, ajh, a5u, 0)
	a = m.M
	if aR == 0 {
		aji = 0
		gp = tB
		gq = dh
		gr = bM
		gs = aji
		gt = aji
		gu = bN
		goto E
	}
	if bN == bM {
		goto yP
	}
	a5v = m.G1
	a5w = m.Env.PyDict_SetItemString(m, aR, a5v+79663, bM)
	a = m.M
	if a5w < 0 {
		jP = tB
		jQ = dh
		jR = bM
		jS = aR
		jT = bN
		goto L
	}
yP:
	ajj = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ajj {
		goto lH
	}
	ajk = ajj + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ajk
	if ajk != 0 {
		goto lH
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
lH:
	pr = m.G1
	ajl = 0
	a5x = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[383])))
	a5y = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[57])))
	a5z = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[1])))
	a5A = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[384])))
	mT = Fn1000(m, pr+703392, ajl, a5x, a5y, a5z, a5A)
	a = m.M
	if mT == ajl {
		goto dT
	}
	a5B = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mT
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	a5C = m.G1
	a5D = *(*int32)(unsafe.Add(a, uint32(a5C)+uint32(_consts[83])))
	iC = Fn1001(m, a5D, b+100, -2147483647)
	a = m.M
	ajm = *(*int32)(unsafe.Add(a, uint32(mT)))
	if 1073741823 < ajm {
		goto lI
	}
	ajn = ajm + -1
	*(*int32)(unsafe.Add(a, uint32(mT))) = ajn
	if ajn != 0 {
		goto lI
	}
	m.Env.X_Py_Dealloc(m, mT)
	a = m.M
lI:
	if iC == 0 {
		goto dT
	}
	a5E = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	a5F = m.G23
	a5G = m.G1
	ajo = *(*int32)(unsafe.Add(a, uint32(a5G)+uint32(_consts[84])))
	if a5E != a5F {
		goto yQ
	}
	a5H = m.Env.PyDict_SetItem(m, aR, ajo, iC)
	a = m.M
	ajp = a5H
yR:
	if 0 <= ajp {
		goto yS
	}
	ajq = 0
	eI = 963
	eJ = dh
	eK = iC
	eL = ajq
	eM = aR
	eN = ajq
	eO = bN
	goto v
yQ:
	a5I = m.Env.PyObject_SetItem(m, aR, ajo, iC)
	a = m.M
	ajp = a5I
	goto yR
yS:
	ajr = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < ajr {
		goto lJ
	}
	ajs = ajr + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = ajs
	if ajs != 0 {
		goto lJ
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
lJ:
	ps = m.G1
	a5J = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[385])))
	a5K = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[57])))
	a5L = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[1])))
	a5M = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[386])))
	fK = Fn1000(m, ps+703408, 0, a5J, a5K, a5L, a5M)
	a = m.M
	if fK == 0 {
		yJ = 967
		yK = dh
		yL = aR
		yM = bN
		goto aS
	}
	a5N = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fK)
	a = m.M
	a5O = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	a5P = m.G23
	a5Q = m.G1
	ajt = *(*int32)(unsafe.Add(a, uint32(a5Q)+uint32(_consts[90])))
	if a5O != a5P {
		goto yT
	}
	a5R = m.Env.PyDict_SetItem(m, aR, ajt, fK)
	a = m.M
	aju = a5R
yU:
	if 0 <= aju {
		goto yV
	}
	ajv = 0
	eI = 967
	eJ = dh
	eK = fK
	eL = ajv
	eM = aR
	eN = ajv
	eO = bN
	goto v
yT:
	a5S = m.Env.PyObject_SetItem(m, aR, ajt, fK)
	a = m.M
	aju = a5S
	goto yU
yV:
	ajw = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < ajw {
		goto lK
	}
	ajx = ajw + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = ajx
	if ajx != 0 {
		goto lK
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
lK:
	a5T = m.G1
	a5U = *(*int32)(unsafe.Add(a, uint32(a5T)+uint32(_consts[382])))
	iD = Fn1005(m, dh, a5U, bN, aR)
	a = m.M
	if iD == 0 {
		qE = tB
		qF = dh
		qG = 0
		qH = aR
		qI = bN
		goto ad
	}
	a5V = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iD)
	a = m.M
	ajy = m.G1
	a5W = *(*int32)(unsafe.Add(a, uint32(ajy)+uint32(_consts[1])))
	a5X = *(*int32)(unsafe.Add(a, uint32(ajy)+uint32(_consts[382])))
	a5Y = m.Env.PyDict_SetItem(m, a5W, a5X, iD)
	a = m.M
	if !(0 <= a5Y) {
		ajz = 0
		eI = tB
		eJ = dh
		eK = iD
		eL = ajz
		eM = aR
		eN = ajz
		eO = bN
		goto v
	}
	ajA = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < ajA {
		goto lL
	}
	ajB = ajA + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = ajB
	if ajB != 0 {
		goto lL
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
lL:
	ajC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ajC {
		goto lM
	}
	ajD = ajC + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ajD
	if ajD != 0 {
		goto lM
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
lM:
	ajE = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < ajE {
		goto lN
	}
	ajF = ajE + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = ajF
	if ajF != 0 {
		goto lN
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
lN:
	ajG = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ajG {
		goto lO
	}
	ajH = ajG + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ajH
	if ajH != 0 {
		goto lO
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
lO:
	a5Z = m.G1
	a50 = *(*int32)(unsafe.Add(a, uint32(a5Z)+uint32(_consts[377])))
	mU = Fn998(m, a50)
	a = m.M
	if mU == 0 {
		c = 1
		d = 971
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mU
	bO = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if bO == 0 {
		ajI = 0
		asL = 971
		asM = ajI
		asN = ajI
		asO = mU
		goto dV
	}
	ajJ = *(*int32)(unsafe.Add(a, uint32(mU)))
	if 1073741823 < ajJ {
		goto lP
	}
	ajK = ajJ + -1
	*(*int32)(unsafe.Add(a, uint32(mU))) = ajK
	if ajK != 0 {
		goto lP
	}
	m.Env.X_Py_Dealloc(m, mU)
	a = m.M
lP:
	ajL = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ajL {
		goto yW
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = ajL + 1
yW:
	tC = 971
	bP = Fn1002(m, bO)
	a = m.M
	if bP == 0 {
		x7 = 0
		gp = tC
		gq = bO
		gr = x7
		gs = x7
		gt = x7
		gu = bO
		goto E
	}
	ajM = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ajM {
		goto lQ
	}
	ajN = ajM + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ajN
	if ajN != 0 {
		goto lQ
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
lQ:
	di = Fn1003(m, bP)
	a = m.M
	if di == 0 {
		asV = tC
		asW = bO
		asX = bP
		goto dQ
	}
	ajO = m.G1
	ajP = *(*int32)(unsafe.Add(a, uint32(ajO)+uint32(_consts[387])))
	a51 = *(*int32)(unsafe.Add(a, uint32(ajO)+uint32(_consts[57])))
	ajQ = 0
	aS = Fn1004(m, di, bP, ajP, ajP, a51, ajQ)
	a = m.M
	if aS == ajQ {
		yJ = tC
		yK = bO
		yL = bP
		yM = di
		goto aS
	}
	if bP == bO {
		goto yX
	}
	a52 = m.G1
	a53 = m.Env.PyDict_SetItemString(m, aS, a52+79663, bO)
	a = m.M
	if a53 < 0 {
		qE = tC
		qF = bO
		qG = aS
		qH = bP
		qI = di
		goto ad
	}
yX:
	ajR = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ajR {
		goto lR
	}
	ajS = ajR + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ajS
	if ajS != 0 {
		goto lR
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
lR:
	x8 = 0
	pt = m.G1
	a54 = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[388])))
	a55 = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[57])))
	a56 = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[1])))
	a57 = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[389])))
	mV = Fn1000(m, pt+703424, x8, a54, a55, a56, a57)
	a = m.M
	if mV == x8 {
		asP = x8
		goto dU
	}
	a58 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mV
	ajT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ajT
	a59 = m.G1
	a6a = *(*int32)(unsafe.Add(a, uint32(a59)+uint32(_consts[83])))
	iE = Fn1001(m, a6a, b+100, -2147483647)
	a = m.M
	ajU = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 1073741823 < ajU {
		goto lS
	}
	ajV = ajU + -1
	*(*int32)(unsafe.Add(a, uint32(mV))) = ajV
	if ajV != 0 {
		goto lS
	}
	m.Env.X_Py_Dealloc(m, mV)
	a = m.M
lS:
	if iE == 0 {
		asP = ajT
		goto dU
	}
	a6b = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	a6c = m.G23
	a6d = m.G1
	ajW = *(*int32)(unsafe.Add(a, uint32(a6d)+uint32(_consts[84])))
	if a6b != a6c {
		goto yY
	}
	a6e = m.Env.PyDict_SetItem(m, aS, ajW, iE)
	a = m.M
	ajX = a6e
yZ:
	ajY = 0
	if ajY <= ajX {
		goto y0
	}
	ea = 973
	eb = iE
	ec = aS
	ed = bP
	ee = di
	ef = ajY
	goto t
yY:
	a6f = m.Env.PyObject_SetItem(m, aS, ajW, iE)
	a = m.M
	ajX = a6f
	goto yZ
y0:
	ajZ = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < ajZ {
		goto lT
	}
	aj0 = ajZ + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = aj0
	if aj0 != 0 {
		goto lT
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
lT:
	aj1 = 0
	pu = m.G1
	a6g = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[390])))
	a6h = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[57])))
	a6i = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[1])))
	a6j = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[391])))
	fL = Fn1000(m, pu+703440, aj1, a6g, a6h, a6i, a6j)
	a = m.M
	if fL == 0 {
		eY = 977
		eZ = aS
		e0 = aj1
		e1 = 0
		e2 = bP
		e3 = di
		goto z
	}
	a6k = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fL)
	a = m.M
	a6l = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	a6m = m.G23
	a6n = m.G1
	aj2 = *(*int32)(unsafe.Add(a, uint32(a6n)+uint32(_consts[77])))
	if a6l != a6m {
		goto y1
	}
	a6o = m.Env.PyDict_SetItem(m, aS, aj2, fL)
	a = m.M
	aj3 = a6o
y2:
	aj4 = 0
	if aj4 <= aj3 {
		goto y3
	}
	ea = 977
	eb = fL
	ec = aS
	ed = bP
	ee = di
	ef = aj4
	goto t
y1:
	a6p = m.Env.PyObject_SetItem(m, aS, aj2, fL)
	a = m.M
	aj3 = a6p
	goto y2
y3:
	aj5 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < aj5 {
		goto lU
	}
	aj6 = aj5 + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = aj6
	if aj6 != 0 {
		goto lU
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
lU:
	a6q = m.G1
	a6r = *(*int32)(unsafe.Add(a, uint32(a6q)+uint32(_consts[387])))
	iF = Fn1005(m, di, a6r, bP, aS)
	a = m.M
	if iF == 0 {
		aj7 = 0
		eY = 971
		eZ = aS
		e0 = aj7
		e1 = aj7
		e2 = bP
		e3 = di
		goto z
	}
	a6s = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iF)
	a = m.M
	aj8 = 0
	aj9 = m.G1
	a6t = *(*int32)(unsafe.Add(a, uint32(aj9)+uint32(_consts[1])))
	a6u = *(*int32)(unsafe.Add(a, uint32(aj9)+uint32(_consts[387])))
	a6v = m.Env.PyDict_SetItem(m, a6t, a6u, iF)
	a = m.M
	if !(aj8 <= a6v) {
		ea = 971
		eb = iF
		ec = aS
		ed = bP
		ee = di
		ef = aj8
		goto t
	}
	aka = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < aka {
		goto lV
	}
	akb = aka + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = akb
	if akb != 0 {
		goto lV
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
lV:
	akc = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < akc {
		goto lW
	}
	akd = akc + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = akd
	if akd != 0 {
		goto lW
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
lW:
	ake = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < ake {
		goto lX
	}
	akf = ake + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = akf
	if akf != 0 {
		goto lX
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
lX:
	akg = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < akg {
		goto lY
	}
	akh = akg + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = akh
	if akh != 0 {
		goto lY
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
lY:
	a6w = m.G1
	a6x = *(*int32)(unsafe.Add(a, uint32(a6w)+uint32(_consts[30])))
	fM = Fn998(m, a6x)
	a = m.M
	if fM == 0 {
		c = 1
		d = 981
		goto a
	}
	a6y = m.G1
	aki = *(*int32)(unsafe.Add(a, uint32(a6y)+uint32(_consts[392])))
	a6z = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	akj = *(*int32)(unsafe.Add(a, uint32(a6z)+72))
	if akj == 0 {
		goto y4
	}
	a6A = m.T0[akj].(func(*base.Module, int32, int32) int32)(m, fM, aki)
	a = m.M
	iG = a6A
y5:
	if iG != 0 {
		goto y6
	}
	eW = 981
	eX = fM
	goto y
y4:
	a6B = m.Env.PyObject_GetAttr(m, fM, aki)
	a = m.M
	iG = a6B
	goto y5
y6:
	akk = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < akk {
		goto lZ
	}
	akl = akk + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = akl
	if akl != 0 {
		goto lZ
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
lZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iG
	bQ = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if bQ == 0 {
		dS = 981
		dT = 0
		dU = iG
		goto r
	}
	akm = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < akm {
		goto l0
	}
	akn = akm + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = akn
	if akn != 0 {
		goto l0
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
l0:
	ako = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ako {
		goto y7
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ako + 1
y7:
	x9 = 981
	dR = Fn1002(m, bQ)
	a = m.M
	if dR == 0 {
		akp = 0
		nx = x9
		ny = akp
		nz = akp
		nA = bQ
		nB = bQ
		goto R
	}
	akq = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < akq {
		goto l1
	}
	akr = akq + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = akr
	if akr != 0 {
		goto l1
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
l1:
	ya = 0
	eT = Fn1003(m, dR)
	a = m.M
	if eT == ya {
		jX = x9
		jY = dR
		jZ = ya
		j0 = bQ
		goto J
	}
	yb = m.G1
	aks = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[393])))
	a6C = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[57])))
	a6D = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[394])))
	fb = Fn1004(m, eT, dR, aks, aks, a6C, a6D)
	a = m.M
	if fb == 0 {
		eY = x9
		eZ = dR
		e0 = ya
		e1 = 0
		e2 = bQ
		e3 = eT
		goto z
	}
	if dR == bQ {
		goto y8
	}
	akt = 0
	a6E = m.G1
	a6F = m.Env.PyDict_SetItemString(m, fb, a6E+79663, bQ)
	a = m.M
	if !(akt <= a6F) {
		ea = 981
		eb = fb
		ec = dR
		ed = bQ
		ee = eT
		ef = akt
		goto t
	}
y8:
	aku = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aku {
		goto l2
	}
	akv = aku + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = akv
	if akv != 0 {
		goto l2
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
l2:
	akw = 981
	a6G = m.G1
	a6H = *(*int32)(unsafe.Add(a, uint32(a6G)+uint32(_consts[393])))
	iH = Fn1005(m, eT, a6H, dR, fb)
	a = m.M
	if iH == 0 {
		asQ = akw
		asR = fb
		asS = dR
		asT = eT
		goto dS
	}
	a6I = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iH)
	a = m.M
	akx = m.G1
	a6J = *(*int32)(unsafe.Add(a, uint32(akx)+uint32(_consts[1])))
	a6K = *(*int32)(unsafe.Add(a, uint32(akx)+uint32(_consts[393])))
	a6L = m.Env.PyDict_SetItem(m, a6J, a6K, iH)
	a = m.M
	if !(0 <= a6L) {
		tD = 0
		f = akw
		e = fb
		g = dR
		h = tD
		i = tD
		j = iH
		k = tD
		l = eT
		n = tD
		goto b
	}
	aky = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < aky {
		goto l3
	}
	akz = aky + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = akz
	if akz != 0 {
		goto l3
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
l3:
	akA = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < akA {
		goto l4
	}
	akB = akA + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = akB
	if akB != 0 {
		goto l4
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
l4:
	akC = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < akC {
		goto l5
	}
	akD = akC + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = akD
	if akD != 0 {
		goto l5
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
l5:
	akE = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < akE {
		goto l6
	}
	akF = akE + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = akF
	if akF != 0 {
		goto l6
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
l6:
	a6M = m.G1
	a6N = *(*int32)(unsafe.Add(a, uint32(a6M)+uint32(_consts[382])))
	mW = Fn998(m, a6N)
	a = m.M
	if mW == 0 {
		c = 1
		d = 988
		goto a
	}
	akG = 0
	a6O = m.G1
	a6P = *(*int32)(unsafe.Add(a, uint32(a6O)+uint32(_consts[395])))
	mX = Fn1008(m, mW, a6P, akG)
	a = m.M
	if mX == 0 {
		ds = 988
		dt = mW
		du = akG
		dv = 0
		goto o
	}
	akH = *(*int32)(unsafe.Add(a, uint32(mW)))
	if 1073741823 < akH {
		goto l7
	}
	akI = akH + -1
	*(*int32)(unsafe.Add(a, uint32(mW))) = akI
	if akI != 0 {
		goto l7
	}
	m.Env.X_Py_Dealloc(m, mW)
	a = m.M
l7:
	akJ = 0
	akK = m.G1
	a6Q = *(*int32)(unsafe.Add(a, uint32(akK)+uint32(_consts[1])))
	a6R = *(*int32)(unsafe.Add(a, uint32(akK)+uint32(_consts[396])))
	a6S = m.Env.PyDict_SetItem(m, a6Q, a6R, mX)
	a = m.M
	if !(akJ <= a6S) {
		dS = 988
		dT = akJ
		dU = mX
		goto r
	}
	akL = *(*int32)(unsafe.Add(a, uint32(mX)))
	if 1073741823 < akL {
		goto l8
	}
	akM = akL + -1
	*(*int32)(unsafe.Add(a, uint32(mX))) = akM
	if akM != 0 {
		goto l8
	}
	m.Env.X_Py_Dealloc(m, mX)
	a = m.M
l8:
	a6T = m.G1
	a6U = *(*int32)(unsafe.Add(a, uint32(a6T)+uint32(_consts[382])))
	mY = Fn998(m, a6U)
	a = m.M
	if mY == 0 {
		c = 1
		d = 989
		goto a
	}
	akN = 0
	a6V = m.G1
	a6W = *(*int32)(unsafe.Add(a, uint32(a6V)+uint32(_consts[397])))
	mZ = Fn1008(m, mY, a6W, akN)
	a = m.M
	if mZ == 0 {
		dS = 989
		dT = akN
		dU = mY
		goto r
	}
	akO = *(*int32)(unsafe.Add(a, uint32(mY)))
	if 1073741823 < akO {
		goto l9
	}
	akP = akO + -1
	*(*int32)(unsafe.Add(a, uint32(mY))) = akP
	if akP != 0 {
		goto l9
	}
	m.Env.X_Py_Dealloc(m, mY)
	a = m.M
l9:
	akQ = 0
	akR = m.G1
	a6X = *(*int32)(unsafe.Add(a, uint32(akR)+uint32(_consts[1])))
	a6Y = *(*int32)(unsafe.Add(a, uint32(akR)+uint32(_consts[398])))
	a6Z = m.Env.PyDict_SetItem(m, a6X, a6Y, mZ)
	a = m.M
	if !(akQ <= a6Z) {
		ds = 989
		dt = mZ
		du = akQ
		dv = 0
		goto o
	}
	akS = *(*int32)(unsafe.Add(a, uint32(mZ)))
	if 1073741823 < akS {
		goto ma
	}
	akT = akS + -1
	*(*int32)(unsafe.Add(a, uint32(mZ))) = akT
	if akT != 0 {
		goto ma
	}
	m.Env.X_Py_Dealloc(m, mZ)
	a = m.M
ma:
	a60 = m.G1
	a61 = *(*int32)(unsafe.Add(a, uint32(a60)+uint32(_consts[398])))
	fN = Fn998(m, a61)
	a = m.M
	if fN == 0 {
		c = 1
		d = 990
		goto a
	}
	a62 = m.G1
	akU = *(*int32)(unsafe.Add(a, uint32(a62)+uint32(_consts[91])))
	a63 = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	akV = *(*int32)(unsafe.Add(a, uint32(a63)+76))
	if akV == 0 {
		goto y9
	}
	a64 = m.G34
	a65 = m.T0[akV].(func(*base.Module, int32, int32, int32) int32)(m, fN, akU, a64)
	a = m.M
	akW = a65
za:
	akX = 0
	if akX <= akW {
		goto zb
	}
	ds = 990
	dt = fN
	du = akX
	dv = 0
	goto o
y9:
	a66 = m.G34
	a67 = m.Env.PyObject_SetAttr(m, fN, akU, a66)
	a = m.M
	akW = a67
	goto za
zb:
	akY = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < akY {
		goto mb
	}
	akZ = akY + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = akZ
	if akZ != 0 {
		goto mb
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
mb:
	a68 = m.G1
	a69 = *(*int32)(unsafe.Add(a, uint32(a68)+uint32(_consts[398])))
	fO = Fn998(m, a69)
	a = m.M
	if fO == 0 {
		c = 1
		d = 991
		goto a
	}
	a7a = m.G1
	ak0 = *(*int32)(unsafe.Add(a, uint32(a7a)+uint32(_consts[70])))
	a7b = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	ak1 = *(*int32)(unsafe.Add(a, uint32(a7b)+76))
	if ak1 == 0 {
		goto zc
	}
	a7c = m.G34
	a7d = m.T0[ak1].(func(*base.Module, int32, int32, int32) int32)(m, fO, ak0, a7c)
	a = m.M
	ak2 = a7d
zd:
	ak3 = 0
	if ak3 <= ak2 {
		goto ze
	}
	ds = 991
	dt = fO
	du = ak3
	dv = 0
	goto o
zc:
	a7e = m.G34
	a7f = m.Env.PyObject_SetAttr(m, fO, ak0, a7e)
	a = m.M
	ak2 = a7f
	goto zd
ze:
	ak4 = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < ak4 {
		goto mc
	}
	ak5 = ak4 + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = ak5
	if ak5 != 0 {
		goto mc
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
mc:
	a7g = m.G1
	a7h = *(*int32)(unsafe.Add(a, uint32(a7g)+uint32(_consts[382])))
	m0 = Fn998(m, a7h)
	a = m.M
	if m0 == 0 {
		c = 1
		d = 992
		goto a
	}
	ak6 = 0
	a7i = m.G1
	a7j = *(*int32)(unsafe.Add(a, uint32(a7i)+uint32(_consts[399])))
	m1 = Fn1008(m, m0, a7j, ak6)
	a = m.M
	if m1 == 0 {
		ds = 992
		dt = m0
		du = ak6
		dv = 0
		goto o
	}
	ak7 = *(*int32)(unsafe.Add(a, uint32(m0)))
	if 1073741823 < ak7 {
		goto md
	}
	ak8 = ak7 + -1
	*(*int32)(unsafe.Add(a, uint32(m0))) = ak8
	if ak8 != 0 {
		goto md
	}
	m.Env.X_Py_Dealloc(m, m0)
	a = m.M
md:
	ak9 = 0
	ala = m.G1
	a7k = *(*int32)(unsafe.Add(a, uint32(ala)+uint32(_consts[1])))
	a7l = *(*int32)(unsafe.Add(a, uint32(ala)+uint32(_consts[400])))
	a7m = m.Env.PyDict_SetItem(m, a7k, a7l, m1)
	a = m.M
	if !(ak9 <= a7m) {
		dS = 992
		dT = ak9
		dU = m1
		goto r
	}
	alb = *(*int32)(unsafe.Add(a, uint32(m1)))
	if 1073741823 < alb {
		goto me
	}
	alc = alb + -1
	*(*int32)(unsafe.Add(a, uint32(m1))) = alc
	if alc != 0 {
		goto me
	}
	m.Env.X_Py_Dealloc(m, m1)
	a = m.M
me:
	a7n = m.G1
	a7o = *(*int32)(unsafe.Add(a, uint32(a7n)+uint32(_consts[20])))
	fP = Fn998(m, a7o)
	a = m.M
	if fP == 0 {
		goto dW
	}
	a7p = m.G1
	ald = *(*int32)(unsafe.Add(a, uint32(a7p)+uint32(_consts[63])))
	a7q = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	ale = *(*int32)(unsafe.Add(a, uint32(a7q)+72))
	if ale == 0 {
		goto zf
	}
	a7r = m.T0[ale].(func(*base.Module, int32, int32) int32)(m, fP, ald)
	a = m.M
	fQ = a7r
zg:
	if fQ != 0 {
		goto zh
	}
	asH = 1015
	asI = fP
	asJ = 0
	goto dX
zf:
	a7s = m.Env.PyObject_GetAttr(m, fP, ald)
	a = m.M
	fQ = a7s
	goto zg
zh:
	alf = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < alf {
		goto mf
	}
	alg = alf + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = alg
	if alg != 0 {
		goto mf
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
mf:
	a7t = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(a7t)+uint32(_consts[401])))
	alh = *(*int32)(unsafe.Add(a, uint32(pv)))
	if 1073741823 < alh {
		goto zi
	}
	*(*int32)(unsafe.Add(a, uint32(pv))) = alh + 1
zi:
	a7u = m.G1
	a7v = *(*int32)(unsafe.Add(a, uint32(a7u)+uint32(_consts[34])))
	m2 = Fn998(m, a7v)
	a = m.M
	if m2 != 0 {
		goto zj
	}
	ali = 0
	alj = ali
	alk = ali
zk:
	all = 0
	asC = all
	asD = alj
	asE = alk
	asF = pv
	asG = all
	goto dY
zl:
	alm = *(*int32)(unsafe.Add(a, uint32(m2)))
	if 1073741823 < alm {
		goto mg
	}
	aln = alm + -1
	*(*int32)(unsafe.Add(a, uint32(m2))) = aln
	if aln != 0 {
		goto mg
	}
	m.Env.X_Py_Dealloc(m, m2)
	a = m.M
mg:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pv
	a7y = m.G1
	a7z = *(*int32)(unsafe.Add(a, uint32(a7y)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pw
	alo = 0
	fR = m.Env.PyObject_VectorcallMethod(m, a7z, b+96, int32(-2147483646), alo)
	a = m.M
	Fn975(m, pv)
	a = m.M
	alp = *(*int32)(unsafe.Add(a, uint32(pw)))
	if 1073741823 < alp {
		goto mh
	}
	alq = alp + -1
	*(*int32)(unsafe.Add(a, uint32(pw))) = alq
	if alq != 0 {
		goto mh
	}
	m.Env.X_Py_Dealloc(m, pw)
	a = m.M
mh:
	if fR != 0 {
		goto zm
	}
	tE = 0
	asC = tE
	asD = alo
	asE = tE
	asF = tE
	asG = tE
	goto dY
zj:
	a7w = m.G1
	a7x = *(*int32)(unsafe.Add(a, uint32(a7w)+uint32(_consts[403])))
	pw = m.Env.PyUnicode_Join(m, a7x, m2)
	a = m.M
	if pw != 0 {
		goto zl
	}
	alj = m2
	alk = 0
	goto zk
zm:
	alr = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	a7A = m.G15
	if alr == a7A {
		goto zn
	}
	a7B = m.G5
	if fR != a7B {
		yx = 1015
		yy = fR
		yz = 0
		yA = alr
		yB = fQ
		goto aU
	}
zn:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fR
	fS = Fn1001(m, fQ, b+100, -2147483647)
	a = m.M
	als = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < als {
		goto mi
	}
	alt = als + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = alt
	if alt != 0 {
		goto mi
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
mi:
	alu = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < alu {
		goto mj
	}
	alv = alu + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = alv
	if alv != 0 {
		goto mj
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
mj:
	if fS == 0 {
		goto dW
	}
	a7C = m.G1
	alw = *(*int32)(unsafe.Add(a, uint32(a7C)+uint32(_consts[404])))
	a7D = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	alx = *(*int32)(unsafe.Add(a, uint32(a7D)+72))
	if alx == 0 {
		goto zo
	}
	a7E = m.T0[alx].(func(*base.Module, int32, int32) int32)(m, fS, alw)
	a = m.M
	iI = a7E
zp:
	if iI != 0 {
		goto zq
	}
	dS = 1015
	dT = 0
	dU = fS
	goto r
zo:
	a7F = m.Env.PyObject_GetAttr(m, fS, alw)
	a = m.M
	iI = a7F
	goto zp
zq:
	aly = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < aly {
		goto mk
	}
	alz = aly + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = alz
	if alz != 0 {
		goto mk
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
mk:
	alA = 0
	alB = m.G1
	a7G = *(*int32)(unsafe.Add(a, uint32(alB)+uint32(_consts[1])))
	a7H = *(*int32)(unsafe.Add(a, uint32(alB)+uint32(_consts[405])))
	a7I = m.Env.PyDict_SetItem(m, a7G, a7H, iI)
	a = m.M
	if !(alA <= a7I) {
		rx = 1015
		ry = alA
		rz = 0
		rA = iI
		goto ai
	}
	alC = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < alC {
		goto ml
	}
	alD = alC + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = alD
	if alD != 0 {
		goto ml
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
ml:
	a7J = m.G1
	a7K = *(*int32)(unsafe.Add(a, uint32(a7J)+uint32(_consts[20])))
	fT = Fn998(m, a7K)
	a = m.M
	if fT == 0 {
		goto iP
	}
	a7L = m.G1
	alE = *(*int32)(unsafe.Add(a, uint32(a7L)+uint32(_consts[63])))
	a7M = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	alF = *(*int32)(unsafe.Add(a, uint32(a7M)+72))
	if alF == 0 {
		goto zr
	}
	a7N = m.T0[alF].(func(*base.Module, int32, int32) int32)(m, fT, alE)
	a = m.M
	eU = a7N
zs:
	if eU != 0 {
		goto zt
	}
	asH = 1016
	asI = fT
	asJ = 0
	goto dX
zr:
	a7O = m.Env.PyObject_GetAttr(m, fT, alE)
	a = m.M
	eU = a7O
	goto zs
zt:
	alG = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < alG {
		goto mm
	}
	alH = alG + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = alH
	if alH != 0 {
		goto mm
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
mm:
	a7P = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(a7P)+uint32(_consts[406])))
	alI = *(*int32)(unsafe.Add(a, uint32(m3)))
	if 1073741823 < alI {
		goto zu
	}
	*(*int32)(unsafe.Add(a, uint32(m3))) = alI + 1
zu:
	alJ = 1017
	a7Q = m.G1
	a7R = *(*int32)(unsafe.Add(a, uint32(a7Q)+uint32(_consts[20])))
	fU = Fn998(m, a7R)
	a = m.M
	if fU != 0 {
		goto zv
	}
	alK = 0
	alQ = alK
	alR = alK
zw:
	yu = alQ
	yv = 0
	yw = alR
	goto aV
zx:
	a7Y = m.G1
	a7Z = *(*int32)(unsafe.Add(a, uint32(a7Y)+uint32(_consts[403])))
	px = m.Env.PyUnicode_Join(m, a7Z, m4)
	a = m.M
	if px != 0 {
		goto zy
	}
	yu = fV
	yv = m4
	yw = 0
	goto aV
zv:
	a7S = m.G1
	alL = *(*int32)(unsafe.Add(a, uint32(a7S)+uint32(_consts[407])))
	a7T = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	alM = *(*int32)(unsafe.Add(a, uint32(a7T)+72))
	if alM == 0 {
		goto zz
	}
	a7U = m.T0[alM].(func(*base.Module, int32, int32) int32)(m, fU, alL)
	a = m.M
	fV = a7U
zA:
	if fV != 0 {
		goto zB
	}
	alN = 0
	yu = alN
	yv = fU
	yw = alN
	goto aV
zz:
	a7V = m.Env.PyObject_GetAttr(m, fU, alL)
	a = m.M
	fV = a7V
	goto zA
zB:
	alO = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < alO {
		goto mn
	}
	alP = alO + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = alP
	if alP != 0 {
		goto mn
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
mn:
	a7W = m.G1
	a7X = *(*int32)(unsafe.Add(a, uint32(a7W)+uint32(_consts[39])))
	m4 = Fn998(m, a7X)
	a = m.M
	if m4 != 0 {
		goto zx
	}
	alQ = fV
	alR = 0
	goto zw
zy:
	alS = *(*int32)(unsafe.Add(a, uint32(m4)))
	if 1073741823 < alS {
		goto mo
	}
	alT = alS + -1
	*(*int32)(unsafe.Add(a, uint32(m4))) = alT
	if alT != 0 {
		goto mo
	}
	m.Env.X_Py_Dealloc(m, m4)
	a = m.M
mo:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = px
	py = Fn1001(m, fV, b+100, -2147483647)
	a = m.M
	alU = *(*int32)(unsafe.Add(a, uint32(px)))
	if 1073741823 < alU {
		goto mp
	}
	alV = alU + -1
	*(*int32)(unsafe.Add(a, uint32(px))) = alV
	if alV != 0 {
		goto mp
	}
	m.Env.X_Py_Dealloc(m, px)
	a = m.M
mp:
	alW = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < alW {
		goto mq
	}
	alX = alW + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = alX
	if alX != 0 {
		goto mq
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
mq:
	if py == 0 {
		m5 = 0
		kk = alJ
		kl = m5
		km = eU
		kn = m5
		fj = m3
		ko = m5
		kp = m5
		kq = m5
		kr = m5
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = m3
	a70 = m.G1
	a71 = *(*int32)(unsafe.Add(a, uint32(a70)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = py
	alY = 0
	fW = m.Env.PyObject_VectorcallMethod(m, a71, b+96, int32(-2147483646), alY)
	a = m.M
	Fn975(m, m3)
	a = m.M
	alZ = *(*int32)(unsafe.Add(a, uint32(py)))
	if 1073741823 < alZ {
		goto mr
	}
	al0 = alZ + -1
	*(*int32)(unsafe.Add(a, uint32(py))) = al0
	if al0 != 0 {
		goto mr
	}
	m.Env.X_Py_Dealloc(m, py)
	a = m.M
mr:
	if fW == 0 {
		ds = 1016
		dt = eU
		du = alY
		dv = 0
		goto o
	}
	al1 = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	a72 = m.G15
	if al1 == a72 {
		goto zC
	}
	a73 = m.G5
	if fW != a73 {
		yx = 1016
		yy = fW
		yz = eU
		yA = al1
		yB = 0
		goto aU
	}
zC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fW
	fX = Fn1001(m, eU, b+100, -2147483647)
	a = m.M
	al2 = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < al2 {
		goto ms
	}
	al3 = al2 + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = al3
	if al3 != 0 {
		goto ms
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
ms:
	al4 = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < al4 {
		goto mt
	}
	al5 = al4 + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = al5
	if al5 != 0 {
		goto mt
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
mt:
	if fX == 0 {
		goto iP
	}
	a74 = m.G1
	al6 = *(*int32)(unsafe.Add(a, uint32(a74)+uint32(_consts[408])))
	a75 = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	al7 = *(*int32)(unsafe.Add(a, uint32(a75)+72))
	if al7 == 0 {
		goto zD
	}
	a76 = m.T0[al7].(func(*base.Module, int32, int32) int32)(m, fX, al6)
	a = m.M
	iJ = a76
zE:
	if iJ != 0 {
		goto zF
	}
	eW = 1017
	eX = fX
	goto y
zD:
	a77 = m.Env.PyObject_GetAttr(m, fX, al6)
	a = m.M
	iJ = a77
	goto zE
zF:
	al8 = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < al8 {
		goto mu
	}
	al9 = al8 + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = al9
	if al9 != 0 {
		goto mu
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
mu:
	ama = 0
	amb = m.G1
	a78 = *(*int32)(unsafe.Add(a, uint32(amb)+uint32(_consts[1])))
	a79 = *(*int32)(unsafe.Add(a, uint32(amb)+uint32(_consts[409])))
	a8a = m.Env.PyDict_SetItem(m, a78, a79, iJ)
	a = m.M
	if !(ama <= a8a) {
		ds = 1016
		dt = iJ
		du = ama
		dv = 0
		goto o
	}
	amc = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < amc {
		goto mv
	}
	amd = amc + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = amd
	if amd != 0 {
		goto mv
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
mv:
	a8b = m.G1
	a8c = *(*int32)(unsafe.Add(a, uint32(a8b)+uint32(_consts[20])))
	fY = Fn998(m, a8c)
	a = m.M
	if fY == 0 {
		goto iQ
	}
	a8d = m.G1
	ame = *(*int32)(unsafe.Add(a, uint32(a8d)+uint32(_consts[63])))
	a8e = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	amf = *(*int32)(unsafe.Add(a, uint32(a8e)+72))
	if amf == 0 {
		goto zG
	}
	a8f = m.T0[amf].(func(*base.Module, int32, int32) int32)(m, fY, ame)
	a = m.M
	m6 = a8f
zH:
	if m6 != 0 {
		goto zI
	}
	yk = 1018
	yl = fY
	ym = 0
mw:
	yn = 0
	gp = yk
	gq = yl
	gr = yn
	gs = yn
	gt = yn
	gu = ym
	goto E
zG:
	a8g = m.Env.PyObject_GetAttr(m, fY, ame)
	a = m.M
	m6 = a8g
	goto zH
mx:
	yp = yc
	yq = eB
	yr = asu
	ys = amy
	yt = iL
	goto iO
my:
	yo = 0
	f = yc
	e = eB
	g = yo
	h = ast
	i = yo
	j = amy
	k = iL
	l = yo
	n = iM
	goto b
zI:
	amg = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < amg {
		goto mz
	}
	amh = amg + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = amh
	if amh != 0 {
		goto mz
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
mz:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	a8h = m.G1
	a8i = *(*int32)(unsafe.Add(a, uint32(a8h)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8i
	fZ = Fn1001(m, m6, b+100, -2147483647)
	a = m.M
	ami = *(*int32)(unsafe.Add(a, uint32(m6)))
	if 1073741823 < ami {
		goto mA
	}
	amj = ami + -1
	*(*int32)(unsafe.Add(a, uint32(m6))) = amj
	if amj != 0 {
		goto mA
	}
	m.Env.X_Py_Dealloc(m, m6)
	a = m.M
mA:
	if fZ == 0 {
		goto iQ
	}
	a8j = m.G1
	amk = *(*int32)(unsafe.Add(a, uint32(a8j)+uint32(_consts[411])))
	a8k = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	aml = *(*int32)(unsafe.Add(a, uint32(a8k)+72))
	if aml == 0 {
		goto zJ
	}
	a8l = m.T0[aml].(func(*base.Module, int32, int32) int32)(m, fZ, amk)
	a = m.M
	iK = a8l
zK:
	if iK != 0 {
		goto zL
	}
	amm = 0
	ds = 1018
	dt = fZ
	du = amm
	dv = amm
	goto o
zJ:
	a8m = m.Env.PyObject_GetAttr(m, fZ, amk)
	a = m.M
	iK = a8m
	goto zK
zL:
	amn = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < amn {
		goto mB
	}
	amo = amn + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = amo
	if amo != 0 {
		goto mB
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
mB:
	amp = 0
	amq = m.G1
	a8n = *(*int32)(unsafe.Add(a, uint32(amq)+uint32(_consts[1])))
	a8o = *(*int32)(unsafe.Add(a, uint32(amq)+uint32(_consts[412])))
	a8p = m.Env.PyDict_SetItem(m, a8n, a8o, iK)
	a = m.M
	if !(amp <= a8p) {
		dS = 1018
		dT = amp
		dU = iK
		goto r
	}
	amr = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < amr {
		goto mC
	}
	ams = amr + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = ams
	if ams != 0 {
		goto mC
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
mC:
	a8q = m.G1
	a8r = *(*int32)(unsafe.Add(a, uint32(a8q)+uint32(_consts[20])))
	f0 = Fn998(m, a8r)
	a = m.M
	if f0 == 0 {
		goto iR
	}
	a8s = m.G1
	amt = *(*int32)(unsafe.Add(a, uint32(a8s)+uint32(_consts[63])))
	a8t = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	amu = *(*int32)(unsafe.Add(a, uint32(a8t)+72))
	if amu == 0 {
		goto zM
	}
	a8u = m.T0[amu].(func(*base.Module, int32, int32) int32)(m, f0, amt)
	a = m.M
	eB = a8u
zN:
	if eB != 0 {
		goto zO
	}
	eW = 1019
	eX = f0
	goto y
zM:
	a8v = m.Env.PyObject_GetAttr(m, f0, amt)
	a = m.M
	eB = a8v
	goto zN
zO:
	amv = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < amv {
		goto mD
	}
	amw = amv + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = amw
	if amw != 0 {
		goto mD
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
mD:
	a8w = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(a8w)+uint32(_consts[406])))
	amx = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < amx {
		goto zP
	}
	*(*int32)(unsafe.Add(a, uint32(iL))) = amx + 1
zP:
	amy = 0
	yc = 1020
	a8x = m.G1
	a8y = *(*int32)(unsafe.Add(a, uint32(a8x)+uint32(_consts[20])))
	f1 = Fn998(m, a8y)
	a = m.M
	if f1 == 0 {
		asu = 0
		goto mx
	}
	a8z = m.G1
	amz = *(*int32)(unsafe.Add(a, uint32(a8z)+uint32(_consts[407])))
	a8A = *(*int32)(unsafe.Add(a, uint32(f1)+4))
	amA = *(*int32)(unsafe.Add(a, uint32(a8A)+72))
	if amA == 0 {
		goto zQ
	}
	a8B = m.T0[amA].(func(*base.Module, int32, int32) int32)(m, f1, amz)
	a = m.M
	iM = a8B
zR:
	if iM != 0 {
		goto zS
	}
	asu = f1
	goto mx
zQ:
	a8C = m.Env.PyObject_GetAttr(m, f1, amz)
	a = m.M
	iM = a8C
	goto zR
zS:
	amB = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < amB {
		goto mE
	}
	amC = amB + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = amC
	if amC != 0 {
		goto mE
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
mE:
	a8D = m.G1
	a8E = *(*int32)(unsafe.Add(a, uint32(a8D)+uint32(_consts[46])))
	m7 = Fn998(m, a8E)
	a = m.M
	if m7 == 0 {
		ast = 0
		goto my
	}
	a8F = m.G1
	a8G = *(*int32)(unsafe.Add(a, uint32(a8F)+uint32(_consts[403])))
	pz = m.Env.PyUnicode_Join(m, a8G, m7)
	a = m.M
	if pz == 0 {
		ast = m7
		goto my
	}
	amD = *(*int32)(unsafe.Add(a, uint32(m7)))
	if 1073741823 < amD {
		goto mF
	}
	amE = amD + -1
	*(*int32)(unsafe.Add(a, uint32(m7))) = amE
	if amE != 0 {
		goto mF
	}
	m.Env.X_Py_Dealloc(m, m7)
	a = m.M
mF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pz
	pA = Fn1001(m, iM, b+100, -2147483647)
	a = m.M
	amF = *(*int32)(unsafe.Add(a, uint32(pz)))
	if 1073741823 < amF {
		goto mG
	}
	amG = amF + -1
	*(*int32)(unsafe.Add(a, uint32(pz))) = amG
	if amG != 0 {
		goto mG
	}
	m.Env.X_Py_Dealloc(m, pz)
	a = m.M
mG:
	amH = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < amH {
		goto mH
	}
	amI = amH + -1
	*(*int32)(unsafe.Add(a, uint32(iM))) = amI
	if amI != 0 {
		goto mH
	}
	m.Env.X_Py_Dealloc(m, iM)
	a = m.M
mH:
	if pA == 0 {
		yd = 0
		gp = yc
		gq = eB
		gr = yd
		gs = yd
		gt = iL
		gu = yd
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iL
	a8H = m.G1
	a8I = *(*int32)(unsafe.Add(a, uint32(a8H)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pA
	amJ = 0
	f2 = m.Env.PyObject_VectorcallMethod(m, a8I, b+96, int32(-2147483646), amJ)
	a = m.M
	Fn975(m, iL)
	a = m.M
	amK = *(*int32)(unsafe.Add(a, uint32(pA)))
	if 1073741823 < amK {
		goto mI
	}
	amL = amK + -1
	*(*int32)(unsafe.Add(a, uint32(pA))) = amL
	if amL != 0 {
		goto mI
	}
	m.Env.X_Py_Dealloc(m, pA)
	a = m.M
mI:
	if f2 == 0 {
		asr = eB
		ass = amJ
		goto mJ
	}
	amM = *(*int32)(unsafe.Add(a, uint32(f2)+4))
	a8J = m.G15
	if amM == a8J {
		goto mK
	}
	a8K = m.G5
	if f2 == a8K {
		goto mK
	}
	yx = 1019
	yy = eB
	yz = 0
	yA = amM
	yB = f2
	goto aU
mJ:
	yk = 1019
	yl = asr
	ym = ass
	goto mw
mK:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f2
	f3 = Fn1001(m, eB, b+100, -2147483647)
	a = m.M
	amN = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < amN {
		goto mL
	}
	amO = amN + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = amO
	if amO != 0 {
		goto mL
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
mL:
	amP = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < amP {
		goto mM
	}
	amQ = amP + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = amQ
	if amQ != 0 {
		goto mM
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
mM:
	if f3 == 0 {
		goto iR
	}
	a8L = m.G1
	amR = *(*int32)(unsafe.Add(a, uint32(a8L)+uint32(_consts[408])))
	a8M = *(*int32)(unsafe.Add(a, uint32(f3)+4))
	amS = *(*int32)(unsafe.Add(a, uint32(a8M)+72))
	if amS == 0 {
		goto zT
	}
	a8N = m.T0[amS].(func(*base.Module, int32, int32) int32)(m, f3, amR)
	a = m.M
	iN = a8N
zU:
	if iN != 0 {
		goto zV
	}
	dS = 1020
	dT = 0
	dU = f3
	goto r
zT:
	a8O = m.Env.PyObject_GetAttr(m, f3, amR)
	a = m.M
	iN = a8O
	goto zU
zV:
	amT = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < amT {
		goto mN
	}
	amU = amT + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = amU
	if amU != 0 {
		goto mN
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
mN:
	amV = 0
	amW = m.G1
	a8P = *(*int32)(unsafe.Add(a, uint32(amW)+uint32(_consts[1])))
	a8Q = *(*int32)(unsafe.Add(a, uint32(amW)+uint32(_consts[413])))
	a8R = m.Env.PyDict_SetItem(m, a8P, a8Q, iN)
	a = m.M
	if a8R < amV {
		asr = iN
		ass = amV
		goto mJ
	}
	amX = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < amX {
		goto mO
	}
	amY = amX + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = amY
	if amY != 0 {
		goto mO
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
mO:
	a8S = m.G1
	a8T = *(*int32)(unsafe.Add(a, uint32(a8S)+uint32(_consts[20])))
	f4 = Fn998(m, a8T)
	a = m.M
	if f4 == 0 {
		goto mP
	}
	a8U = m.G1
	amZ = *(*int32)(unsafe.Add(a, uint32(a8U)+uint32(_consts[63])))
	a8V = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	am0 = *(*int32)(unsafe.Add(a, uint32(a8V)+72))
	if am0 == 0 {
		goto zW
	}
	a8W = m.T0[am0].(func(*base.Module, int32, int32) int32)(m, f4, amZ)
	a = m.M
	eV = a8W
zX:
	if eV != 0 {
		goto zY
	}
	eW = 1021
	eX = f4
	goto y
mP:
	c = 1
	d = 1021
	goto a
zW:
	a8X = m.Env.PyObject_GetAttr(m, f4, amZ)
	a = m.M
	eV = a8X
	goto zX
zY:
	am1 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < am1 {
		goto mQ
	}
	am2 = am1 + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = am2
	if am2 != 0 {
		goto mQ
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
mQ:
	a8Y = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(a8Y)+uint32(_consts[406])))
	am3 = *(*int32)(unsafe.Add(a, uint32(m8)))
	if 1073741823 < am3 {
		goto zZ
	}
	*(*int32)(unsafe.Add(a, uint32(m8))) = am3 + 1
zZ:
	am4 = 1022
	a8Z = m.G1
	a80 = *(*int32)(unsafe.Add(a, uint32(a8Z)+uint32(_consts[20])))
	f5 = Fn998(m, a80)
	a = m.M
	if f5 != 0 {
		goto z0
	}
	am5 = 0
	anb = am5
	anc = am5
z1:
	yh = anb
	yi = 0
	yj = anc
mR:
	asq = 0
	kk = am4
	kl = yh
	km = eV
	kn = 0
	fj = m8
	ko = yi
	kp = yj
	kq = asq
	kr = asq
	goto M
z2:
	a87 = m.G1
	a88 = *(*int32)(unsafe.Add(a, uint32(a87)+uint32(_consts[403])))
	pB = m.Env.PyUnicode_Join(m, a88, m9)
	a = m.M
	if pB != 0 {
		goto z3
	}
	yh = f6
	yi = m9
	yj = 0
	goto mR
z0:
	a81 = m.G1
	am6 = *(*int32)(unsafe.Add(a, uint32(a81)+uint32(_consts[407])))
	a82 = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	am7 = *(*int32)(unsafe.Add(a, uint32(a82)+72))
	if am7 == 0 {
		goto z4
	}
	a83 = m.T0[am7].(func(*base.Module, int32, int32) int32)(m, f5, am6)
	a = m.M
	f6 = a83
z5:
	if f6 != 0 {
		goto z6
	}
	am8 = 0
	yh = am8
	yi = f5
	yj = am8
	goto mR
z4:
	a84 = m.Env.PyObject_GetAttr(m, f5, am6)
	a = m.M
	f6 = a84
	goto z5
z6:
	am9 = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < am9 {
		goto mS
	}
	ana = am9 + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = ana
	if ana != 0 {
		goto mS
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
mS:
	a85 = m.G1
	a86 = *(*int32)(unsafe.Add(a, uint32(a85)+uint32(_consts[49])))
	m9 = Fn998(m, a86)
	a = m.M
	if m9 != 0 {
		goto z2
	}
	anb = f6
	anc = 0
	goto z1
z3:
	and = *(*int32)(unsafe.Add(a, uint32(m9)))
	if 1073741823 < and {
		goto mT
	}
	ane = and + -1
	*(*int32)(unsafe.Add(a, uint32(m9))) = ane
	if ane != 0 {
		goto mT
	}
	m.Env.X_Py_Dealloc(m, m9)
	a = m.M
mT:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pB
	pC = Fn1001(m, f6, b+100, -2147483647)
	a = m.M
	anf = *(*int32)(unsafe.Add(a, uint32(pB)))
	if 1073741823 < anf {
		goto mU
	}
	ang = anf + -1
	*(*int32)(unsafe.Add(a, uint32(pB))) = ang
	if ang != 0 {
		goto mU
	}
	m.Env.X_Py_Dealloc(m, pB)
	a = m.M
mU:
	anh = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < anh {
		goto mV
	}
	ani = anh + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = ani
	if ani != 0 {
		goto mV
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
mV:
	if pC == 0 {
		na = 0
		kk = am4
		kl = na
		km = eV
		kn = na
		fj = m8
		ko = na
		kp = na
		kq = na
		kr = na
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = m8
	a89 = m.G1
	a9a = *(*int32)(unsafe.Add(a, uint32(a89)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pC
	anj = 0
	f7 = m.Env.PyObject_VectorcallMethod(m, a9a, b+96, int32(-2147483646), anj)
	a = m.M
	Fn975(m, m8)
	a = m.M
	ank = *(*int32)(unsafe.Add(a, uint32(pC)))
	if 1073741823 < ank {
		goto mW
	}
	anl = ank + -1
	*(*int32)(unsafe.Add(a, uint32(pC))) = anl
	if anl != 0 {
		goto mW
	}
	m.Env.X_Py_Dealloc(m, pC)
	a = m.M
mW:
	if f7 == 0 {
		ds = 1021
		dt = eV
		du = anj
		dv = 0
		goto o
	}
	anm = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	a9b = m.G15
	if anm == a9b {
		goto mX
	}
	a9c = m.G5
	if f7 == a9c {
		goto mX
	}
	ann = m.G1
	a9d = *(*int32)(unsafe.Add(a, uint32(anm)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ann + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9d
	a9e = m.G26
	a9f = *(*int32)(unsafe.Add(a, uint32(a9e)))
	a9g = m.Env.PyErr_Format(m, a9f, ann+26051, b+16)
	a = m.M
	tF = 0
	asj = 1021
	ask = eV
	asl = tF
	asm = f7
	asn = tF
	aso = tF
	asp = tF
z7:
	z1 = asj
	z2 = ask
	z3 = asl
	z4 = 0
	z5 = asm
	z6 = asn
	z7 = aso
	z8 = asp
	goto oO
mX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f7
	f8 = Fn1001(m, eV, b+100, -2147483647)
	a = m.M
	ano = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < ano {
		goto mY
	}
	anp = ano + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = anp
	if anp != 0 {
		goto mY
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
mY:
	anq = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < anq {
		goto mZ
	}
	anr = anq + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = anr
	if anr != 0 {
		goto mZ
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
mZ:
	if f8 == 0 {
		goto mP
	}
	a9h = m.G1
	ans = *(*int32)(unsafe.Add(a, uint32(a9h)+uint32(_consts[408])))
	a9i = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	ant = *(*int32)(unsafe.Add(a, uint32(a9i)+72))
	if ant == 0 {
		goto z8
	}
	a9j = m.T0[ant].(func(*base.Module, int32, int32) int32)(m, f8, ans)
	a = m.M
	iO = a9j
z9:
	if iO != 0 {
		goto Aa
	}
	yk = 1022
	yl = f8
	ym = 0
	goto mw
z8:
	a9k = m.Env.PyObject_GetAttr(m, f8, ans)
	a = m.M
	iO = a9k
	goto z9
Aa:
	anu = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < anu {
		goto m0
	}
	anv = anu + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = anv
	if anv != 0 {
		goto m0
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
m0:
	anw = 0
	anx = m.G1
	a9l = *(*int32)(unsafe.Add(a, uint32(anx)+uint32(_consts[1])))
	a9m = *(*int32)(unsafe.Add(a, uint32(anx)+uint32(_consts[414])))
	a9n = m.Env.PyDict_SetItem(m, a9l, a9m, iO)
	a = m.M
	if !(anw <= a9n) {
		ds = 1021
		dt = iO
		du = anw
		dv = 0
		goto o
	}
	anz = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < anz {
		goto m1
	}
	anA = anz + -1
	*(*int32)(unsafe.Add(a, uint32(iO))) = anA
	if anA != 0 {
		goto m1
	}
	m.Env.X_Py_Dealloc(m, iO)
	a = m.M
m1:
	a9o = m.G1
	a9p = *(*int32)(unsafe.Add(a, uint32(a9o)+uint32(_consts[20])))
	f9 = Fn998(m, a9p)
	a = m.M
	if f9 == 0 {
		goto m2
	}
	a9q = m.G1
	anB = *(*int32)(unsafe.Add(a, uint32(a9q)+uint32(_consts[63])))
	a9r = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	anC = *(*int32)(unsafe.Add(a, uint32(a9r)+72))
	if anC == 0 {
		goto Ab
	}
	a9s = m.T0[anC].(func(*base.Module, int32, int32) int32)(m, f9, anB)
	a = m.M
	eC = a9s
Ac:
	if eC != 0 {
		goto Ad
	}
	eW = 1023
	eX = f9
	goto y
m2:
	c = 1
	d = 1023
	goto a
Ab:
	a9t = m.Env.PyObject_GetAttr(m, f9, anB)
	a = m.M
	eC = a9t
	goto Ac
Ad:
	anD = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < anD {
		goto m3
	}
	anE = anD + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = anE
	if anE != 0 {
		goto m3
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
m3:
	a9u = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(a9u)+uint32(_consts[406])))
	anF = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < anF {
		goto Ae
	}
	*(*int32)(unsafe.Add(a, uint32(iP))) = anF + 1
Ae:
	ye = 0
	a9v = m.G1
	a9w = *(*int32)(unsafe.Add(a, uint32(a9v)+uint32(_consts[20])))
	ga = Fn998(m, a9w)
	a = m.M
	if ga == ye {
		ase = ye
		goto m4
	}
	a9x = m.G1
	anG = *(*int32)(unsafe.Add(a, uint32(a9x)+uint32(_consts[407])))
	a9y = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	anH = *(*int32)(unsafe.Add(a, uint32(a9y)+72))
	if anH == 0 {
		goto Af
	}
	a9z = m.T0[anH].(func(*base.Module, int32, int32) int32)(m, ga, anG)
	a = m.M
	gb = a9z
Ag:
	if gb != 0 {
		goto Ah
	}
	asf = 1024
	asg = ye
	ash = ga
Ai:
	asi = 0
	q = asf
	r = asg
	s = asi
	t = asi
	u = ash
	v = iP
	w = eC
	goto c
m4:
	asf = 1024
	asg = ase
	ash = 0
	goto Ai
Af:
	a9A = m.Env.PyObject_GetAttr(m, ga, anG)
	a = m.M
	gb = a9A
	goto Ag
Ah:
	anI = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < anI {
		goto m5
	}
	anJ = anI + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = anJ
	if anJ != 0 {
		goto m5
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
m5:
	anK = 0
	a9B = m.G1
	a9C = *(*int32)(unsafe.Add(a, uint32(a9B)+uint32(_consts[51])))
	nb = Fn998(m, a9C)
	a = m.M
	if nb == 0 {
		yf = 0
		dV = 1024
		dW = yf
		dX = yf
		dY = anK
		dZ = gb
		d0 = yf
		d1 = iP
		d2 = eC
		goto x
	}
	a9D = m.G1
	a9E = *(*int32)(unsafe.Add(a, uint32(a9D)+uint32(_consts[403])))
	pD = m.Env.PyUnicode_Join(m, a9E, nb)
	a = m.M
	if pD == 0 {
		anL = 0
		dV = 1024
		dW = anL
		dX = anL
		dY = anK
		dZ = gb
		d0 = nb
		d1 = iP
		d2 = eC
		goto x
	}
	anM = *(*int32)(unsafe.Add(a, uint32(nb)))
	if 1073741823 < anM {
		goto m6
	}
	anN = anM + -1
	*(*int32)(unsafe.Add(a, uint32(nb))) = anN
	if anN != 0 {
		goto m6
	}
	m.Env.X_Py_Dealloc(m, nb)
	a = m.M
m6:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pD
	pE = Fn1001(m, gb, b+100, -2147483647)
	a = m.M
	anO = *(*int32)(unsafe.Add(a, uint32(pD)))
	if 1073741823 < anO {
		goto m7
	}
	anP = anO + -1
	*(*int32)(unsafe.Add(a, uint32(pD))) = anP
	if anP != 0 {
		goto m7
	}
	m.Env.X_Py_Dealloc(m, pD)
	a = m.M
m7:
	anQ = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < anQ {
		goto m8
	}
	anR = anQ + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = anR
	if anR != 0 {
		goto m8
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
m8:
	if pE == 0 {
		ase = 0
		goto m4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iP
	a9F = m.G1
	a9G = *(*int32)(unsafe.Add(a, uint32(a9F)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pE
	anS = 0
	gc = m.Env.PyObject_VectorcallMethod(m, a9G, b+96, int32(-2147483646), anS)
	a = m.M
	Fn975(m, iP)
	a = m.M
	anT = *(*int32)(unsafe.Add(a, uint32(pE)))
	if 1073741823 < anT {
		goto m9
	}
	anU = anT + -1
	*(*int32)(unsafe.Add(a, uint32(pE))) = anU
	if anU != 0 {
		goto m9
	}
	m.Env.X_Py_Dealloc(m, pE)
	a = m.M
m9:
	if gc == 0 {
		asc = anS
		asd = eC
		goto na
	}
	anV = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	a9H = m.G15
	if anV == a9H {
		goto nb
	}
	a9I = m.G5
	if gc == a9I {
		goto nb
	}
	anW = m.G1
	a9J = *(*int32)(unsafe.Add(a, uint32(anV)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = anW + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9J
	a9K = m.G26
	a9L = *(*int32)(unsafe.Add(a, uint32(a9K)))
	a9M = m.Env.PyErr_Format(m, a9L, anW+26051, b)
	a = m.M
	tG = 0
	asj = 1023
	ask = tG
	asl = tG
	asm = gc
	asn = tG
	aso = tG
	asp = eC
	goto z7
na:
	dS = 1023
	dT = asc
	dU = asd
	goto r
nb:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gc
	gd = Fn1001(m, eC, b+100, -2147483647)
	a = m.M
	anX = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < anX {
		goto nc
	}
	anY = anX + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = anY
	if anY != 0 {
		goto nc
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
nc:
	anZ = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < anZ {
		goto nd
	}
	an0 = anZ + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = an0
	if an0 != 0 {
		goto nd
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
nd:
	if gd == 0 {
		goto m2
	}
	a9N = m.G1
	an1 = *(*int32)(unsafe.Add(a, uint32(a9N)+uint32(_consts[408])))
	a9O = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	an2 = *(*int32)(unsafe.Add(a, uint32(a9O)+72))
	if an2 == 0 {
		goto Aj
	}
	a9P = m.T0[an2].(func(*base.Module, int32, int32) int32)(m, gd, an1)
	a = m.M
	iQ = a9P
Ak:
	if iQ != 0 {
		goto Al
	}
	an3 = 0
	ds = 1024
	dt = gd
	du = an3
	dv = an3
	goto o
Aj:
	a9Q = m.Env.PyObject_GetAttr(m, gd, an1)
	a = m.M
	iQ = a9Q
	goto Ak
Al:
	an4 = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < an4 {
		goto ne
	}
	an5 = an4 + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = an5
	if an5 != 0 {
		goto ne
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
ne:
	an6 = 0
	an7 = m.G1
	a9R = *(*int32)(unsafe.Add(a, uint32(an7)+uint32(_consts[1])))
	a9S = *(*int32)(unsafe.Add(a, uint32(an7)+uint32(_consts[415])))
	a9T = m.Env.PyDict_SetItem(m, a9R, a9S, iQ)
	a = m.M
	if a9T < an6 {
		asc = an6
		asd = iQ
		goto na
	}
	an8 = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < an8 {
		goto nf
	}
	an9 = an8 + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = an9
	if an9 != 0 {
		goto nf
	}
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
nf:
	aoa = 0
	pF = m.G1
	a9U = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[416])))
	a9V = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[57])))
	a9W = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[1])))
	a9X = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[417])))
	iR = Fn1000(m, pF+703456, aoa, a9U, a9V, a9W, a9X)
	a = m.M
	if iR == 0 {
		c = 1
		d = 1026
		goto a
	}
	a9Y = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iR)
	a = m.M
	aob = m.G1
	a9Z = *(*int32)(unsafe.Add(a, uint32(aob)+uint32(_consts[1])))
	a90 = *(*int32)(unsafe.Add(a, uint32(aob)+uint32(_consts[416])))
	a91 = m.Env.PyDict_SetItem(m, a9Z, a90, iR)
	a = m.M
	if !(0 <= a91) {
		dS = 1026
		dT = aoa
		dU = iR
		goto r
	}
	aoc = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < aoc {
		goto ng
	}
	aod = aoc + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = aod
	if aod != 0 {
		goto ng
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
ng:
	aoe = 0
	pG = m.G1
	a92 = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[418])))
	a93 = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[57])))
	a94 = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[1])))
	a95 = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[419])))
	iS = Fn1000(m, pG+703472, aoe, a92, a93, a94, a95)
	a = m.M
	if iS == 0 {
		c = 1
		d = 1036
		goto a
	}
	a96 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iS)
	a = m.M
	aof = m.G1
	a97 = *(*int32)(unsafe.Add(a, uint32(aof)+uint32(_consts[1])))
	a98 = *(*int32)(unsafe.Add(a, uint32(aof)+uint32(_consts[418])))
	a99 = m.Env.PyDict_SetItem(m, a97, a98, iS)
	a = m.M
	if !(0 <= a99) {
		dS = 1036
		dT = aoe
		dU = iS
		goto r
	}
	aog = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < aog {
		goto nh
	}
	aoh = aog + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = aoh
	if aoh != 0 {
		goto nh
	}
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
nh:
	aoi = 0
	pH = m.G1
	baa = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[420])))
	bab = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[57])))
	bac = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[1])))
	bad = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[421])))
	iT = Fn1000(m, pH+703488, aoi, baa, bab, bac, bad)
	a = m.M
	if iT == 0 {
		c = 1
		d = 1068
		goto a
	}
	bae = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iT)
	a = m.M
	aoj = m.G1
	baf = *(*int32)(unsafe.Add(a, uint32(aoj)+uint32(_consts[1])))
	bag = *(*int32)(unsafe.Add(a, uint32(aoj)+uint32(_consts[420])))
	bah = m.Env.PyDict_SetItem(m, baf, bag, iT)
	a = m.M
	if !(0 <= bah) {
		dS = 1068
		dT = aoi
		dU = iT
		goto r
	}
	aok = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < aok {
		goto ni
	}
	aol = aok + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = aol
	if aol != 0 {
		goto ni
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
ni:
	pI = m.G1
	bai = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[422])))
	baj = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[57])))
	bak = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[1])))
	bal = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[423])))
	ge = Fn1000(m, pI+703504, 0, bai, baj, bak, bal)
	a = m.M
	if ge == 0 {
		c = 1
		d = 1080
		goto a
	}
	bam = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ge)
	a = m.M
	ban = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(ban)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(ge)+64)) = yg
	aom = *(*int32)(unsafe.Add(a, uint32(yg)))
	if 1073741823 < aom {
		goto Am
	}
	*(*int32)(unsafe.Add(a, uint32(yg))) = aom + 1
Am:
	aon = 0
	aoo = m.G1
	bao = *(*int32)(unsafe.Add(a, uint32(aoo)+uint32(_consts[1])))
	bap = *(*int32)(unsafe.Add(a, uint32(aoo)+uint32(_consts[422])))
	baq = m.Env.PyDict_SetItem(m, bao, bap, ge)
	a = m.M
	if !(aon <= baq) {
		dS = 1080
		dT = aon
		dU = ge
		goto r
	}
	aop = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < aop {
		goto nj
	}
	aoq = aop + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = aoq
	if aoq != 0 {
		goto nj
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
nj:
	aor = 0
	pJ = m.G1
	bar = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[425])))
	bas = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[57])))
	bat = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[1])))
	bau = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[426])))
	iU = Fn1000(m, pJ+703520, aor, bar, bas, bat, bau)
	a = m.M
	if iU == 0 {
		c = 1
		d = 1129
		goto a
	}
	bav = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iU)
	a = m.M
	aos = m.G1
	baw = *(*int32)(unsafe.Add(a, uint32(aos)+uint32(_consts[1])))
	bax = *(*int32)(unsafe.Add(a, uint32(aos)+uint32(_consts[425])))
	bay = m.Env.PyDict_SetItem(m, baw, bax, iU)
	a = m.M
	if !(0 <= bay) {
		dS = 1129
		dT = aor
		dU = iU
		goto r
	}
	aot = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < aot {
		goto nk
	}
	aou = aot + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = aou
	if aou != 0 {
		goto nk
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
nk:
	aov = 0
	pK = m.G1
	baz = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[427])))
	baA = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[57])))
	baB = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[1])))
	baC = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[428])))
	iV = Fn1000(m, pK+703536, aov, baz, baA, baB, baC)
	a = m.M
	if iV == 0 {
		c = 1
		d = 1196
		goto a
	}
	baD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iV)
	a = m.M
	aow = m.G1
	baE = *(*int32)(unsafe.Add(a, uint32(aow)+uint32(_consts[1])))
	baF = *(*int32)(unsafe.Add(a, uint32(aow)+uint32(_consts[427])))
	baG = m.Env.PyDict_SetItem(m, baE, baF, iV)
	a = m.M
	if !(0 <= baG) {
		tH = 0
		q = 1196
		r = aov
		s = tH
		t = tH
		u = tH
		v = tH
		w = iV
		goto c
	}
	aox = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < aox {
		goto nl
	}
	aoy = aox + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = aoy
	if aoy != 0 {
		goto nl
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
nl:
	aoz = 0
	pL = m.G1
	baH = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[429])))
	baI = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[57])))
	baJ = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[1])))
	baK = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[430])))
	iW = Fn1000(m, pL+703552, aoz, baH, baI, baJ, baK)
	a = m.M
	if iW == 0 {
		c = 1
		d = 1213
		goto a
	}
	baL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iW)
	a = m.M
	aoA = m.G1
	baM = *(*int32)(unsafe.Add(a, uint32(aoA)+uint32(_consts[1])))
	baN = *(*int32)(unsafe.Add(a, uint32(aoA)+uint32(_consts[429])))
	baO = m.Env.PyDict_SetItem(m, baM, baN, iW)
	a = m.M
	if !(0 <= baO) {
		tI = 0
		q = 1213
		r = aoz
		s = tI
		t = tI
		u = tI
		v = tI
		w = iW
		goto c
	}
	aoB = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < aoB {
		goto nm
	}
	aoC = aoB + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = aoC
	if aoC != 0 {
		goto nm
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
nm:
	aoD = 0
	pM = m.G1
	baP = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[431])))
	baQ = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[57])))
	baR = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[1])))
	baS = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[432])))
	iX = Fn1000(m, pM+703568, aoD, baP, baQ, baR, baS)
	a = m.M
	if iX == 0 {
		c = 1
		d = 1228
		goto a
	}
	baT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iX)
	a = m.M
	aoE = m.G1
	baU = *(*int32)(unsafe.Add(a, uint32(aoE)+uint32(_consts[1])))
	baV = *(*int32)(unsafe.Add(a, uint32(aoE)+uint32(_consts[431])))
	baW = m.Env.PyDict_SetItem(m, baU, baV, iX)
	a = m.M
	if !(0 <= baW) {
		tJ = 0
		q = 1228
		r = aoD
		s = tJ
		t = tJ
		u = tJ
		v = tJ
		w = iX
		goto c
	}
	aoF = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < aoF {
		goto nn
	}
	aoG = aoF + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = aoG
	if aoG != 0 {
		goto nn
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
nn:
	aoH = 0
	pN = m.G1
	baX = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[433])))
	baY = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[57])))
	baZ = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[1])))
	ba0 = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[434])))
	iY = Fn1000(m, pN+703584, aoH, baX, baY, baZ, ba0)
	a = m.M
	if iY == 0 {
		c = 1
		d = 1244
		goto a
	}
	ba1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iY)
	a = m.M
	aoI = m.G1
	ba2 = *(*int32)(unsafe.Add(a, uint32(aoI)+uint32(_consts[1])))
	ba3 = *(*int32)(unsafe.Add(a, uint32(aoI)+uint32(_consts[433])))
	ba4 = m.Env.PyDict_SetItem(m, ba2, ba3, iY)
	a = m.M
	if !(0 <= ba4) {
		tK = 0
		q = 1244
		r = aoH
		s = tK
		t = tK
		u = tK
		v = tK
		w = iY
		goto c
	}
	aoJ = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < aoJ {
		goto no
	}
	aoK = aoJ + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = aoK
	if aoK != 0 {
		goto no
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
no:
	aoL = 0
	pO = m.G1
	ba5 = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[435])))
	ba6 = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[57])))
	ba7 = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[1])))
	ba8 = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[436])))
	iZ = Fn1000(m, pO+703600, aoL, ba5, ba6, ba7, ba8)
	a = m.M
	if iZ == 0 {
		c = 1
		d = 1286
		goto a
	}
	ba9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iZ)
	a = m.M
	aoM = m.G1
	bba = *(*int32)(unsafe.Add(a, uint32(aoM)+uint32(_consts[1])))
	bbb = *(*int32)(unsafe.Add(a, uint32(aoM)+uint32(_consts[435])))
	bbc = m.Env.PyDict_SetItem(m, bba, bbb, iZ)
	a = m.M
	if !(0 <= bbc) {
		tL = 0
		q = 1286
		r = aoL
		s = tL
		t = tL
		u = tL
		v = tL
		w = iZ
		goto c
	}
	aoN = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < aoN {
		goto np
	}
	aoO = aoN + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = aoO
	if aoO != 0 {
		goto np
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
np:
	aoP = 0
	pP = m.G1
	bbd = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[437])))
	bbe = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[57])))
	bbf = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[1])))
	bbg = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[438])))
	i0 = Fn1000(m, pP+703616, aoP, bbd, bbe, bbf, bbg)
	a = m.M
	if i0 == 0 {
		c = 1
		d = 1311
		goto a
	}
	bbh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i0)
	a = m.M
	aoQ = m.G1
	bbi = *(*int32)(unsafe.Add(a, uint32(aoQ)+uint32(_consts[1])))
	bbj = *(*int32)(unsafe.Add(a, uint32(aoQ)+uint32(_consts[437])))
	bbk = m.Env.PyDict_SetItem(m, bbi, bbj, i0)
	a = m.M
	if !(0 <= bbk) {
		tM = 0
		q = 1311
		r = aoP
		s = tM
		t = tM
		u = tM
		v = tM
		w = i0
		goto c
	}
	aoR = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < aoR {
		goto nq
	}
	aoS = aoR + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = aoS
	if aoS != 0 {
		goto nq
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
nq:
	aoT = 0
	pQ = m.G1
	bbl = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[439])))
	bbm = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[57])))
	bbn = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[1])))
	bbo = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[440])))
	i1 = Fn1000(m, pQ+703632, aoT, bbl, bbm, bbn, bbo)
	a = m.M
	if i1 == 0 {
		c = 1
		d = 1324
		goto a
	}
	bbp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i1)
	a = m.M
	aoU = m.G1
	bbq = *(*int32)(unsafe.Add(a, uint32(aoU)+uint32(_consts[1])))
	bbr = *(*int32)(unsafe.Add(a, uint32(aoU)+uint32(_consts[439])))
	bbs = m.Env.PyDict_SetItem(m, bbq, bbr, i1)
	a = m.M
	if !(0 <= bbs) {
		tN = 0
		q = 1324
		r = aoT
		s = tN
		t = tN
		u = tN
		v = tN
		w = i1
		goto c
	}
	aoV = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < aoV {
		goto nr
	}
	aoW = aoV + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = aoW
	if aoW != 0 {
		goto nr
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
nr:
	aoX = 0
	pR = m.G1
	bbt = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[441])))
	bbu = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[57])))
	bbv = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[1])))
	bbw = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[442])))
	i2 = Fn1000(m, pR+703648, aoX, bbt, bbu, bbv, bbw)
	a = m.M
	if i2 == 0 {
		c = 1
		d = 1342
		goto a
	}
	bbx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i2)
	a = m.M
	aoY = m.G1
	bby = *(*int32)(unsafe.Add(a, uint32(aoY)+uint32(_consts[1])))
	bbz = *(*int32)(unsafe.Add(a, uint32(aoY)+uint32(_consts[441])))
	bbA = m.Env.PyDict_SetItem(m, bby, bbz, i2)
	a = m.M
	if !(0 <= bbA) {
		tO = 0
		q = 1342
		r = aoX
		s = tO
		t = tO
		u = tO
		v = tO
		w = i2
		goto c
	}
	aoZ = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < aoZ {
		goto ns
	}
	ao0 = aoZ + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = ao0
	if ao0 != 0 {
		goto ns
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
ns:
	ao1 = 0
	pS = m.G1
	bbB = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[443])))
	bbC = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[57])))
	bbD = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[1])))
	bbE = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[444])))
	i3 = Fn1000(m, pS+703664, ao1, bbB, bbC, bbD, bbE)
	a = m.M
	if i3 == 0 {
		c = 1
		d = 1369
		goto a
	}
	bbF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i3)
	a = m.M
	ao2 = m.G1
	bbG = *(*int32)(unsafe.Add(a, uint32(ao2)+uint32(_consts[1])))
	bbH = *(*int32)(unsafe.Add(a, uint32(ao2)+uint32(_consts[443])))
	bbI = m.Env.PyDict_SetItem(m, bbG, bbH, i3)
	a = m.M
	if !(0 <= bbI) {
		tP = 0
		q = 1369
		r = ao1
		s = tP
		t = tP
		u = tP
		v = tP
		w = i3
		goto c
	}
	ao3 = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < ao3 {
		goto nt
	}
	ao4 = ao3 + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = ao4
	if ao4 != 0 {
		goto nt
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
nt:
	ao5 = 0
	pT = m.G1
	bbJ = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[445])))
	bbK = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[57])))
	bbL = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[1])))
	bbM = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[446])))
	i4 = Fn1000(m, pT+703680, ao5, bbJ, bbK, bbL, bbM)
	a = m.M
	if i4 == 0 {
		c = 1
		d = 1388
		goto a
	}
	bbN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i4)
	a = m.M
	ao6 = m.G1
	bbO = *(*int32)(unsafe.Add(a, uint32(ao6)+uint32(_consts[1])))
	bbP = *(*int32)(unsafe.Add(a, uint32(ao6)+uint32(_consts[445])))
	bbQ = m.Env.PyDict_SetItem(m, bbO, bbP, i4)
	a = m.M
	if !(0 <= bbQ) {
		tQ = 0
		q = 1388
		r = ao5
		s = tQ
		t = tQ
		u = tQ
		v = tQ
		w = i4
		goto c
	}
	ao7 = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < ao7 {
		goto nu
	}
	ao8 = ao7 + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = ao8
	if ao8 != 0 {
		goto nu
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
nu:
	ao9 = 0
	pU = m.G1
	bbR = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[447])))
	bbS = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[57])))
	bbT = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[1])))
	bbU = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[448])))
	i5 = Fn1000(m, pU+703696, ao9, bbR, bbS, bbT, bbU)
	a = m.M
	if i5 == 0 {
		c = 1
		d = 1413
		goto a
	}
	bbV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i5)
	a = m.M
	apa = m.G1
	bbW = *(*int32)(unsafe.Add(a, uint32(apa)+uint32(_consts[1])))
	bbX = *(*int32)(unsafe.Add(a, uint32(apa)+uint32(_consts[447])))
	bbY = m.Env.PyDict_SetItem(m, bbW, bbX, i5)
	a = m.M
	if !(0 <= bbY) {
		tR = 0
		q = 1413
		r = ao9
		s = tR
		t = tR
		u = tR
		v = tR
		w = i5
		goto c
	}
	apb = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < apb {
		goto nv
	}
	apc = apb + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = apc
	if apc != 0 {
		goto nv
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
nv:
	apd = 0
	pV = m.G1
	bbZ = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[449])))
	bb0 = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[57])))
	bb1 = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[1])))
	bb2 = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[450])))
	i6 = Fn1000(m, pV+703712, apd, bbZ, bb0, bb1, bb2)
	a = m.M
	if i6 == 0 {
		c = 1
		d = 1447
		goto a
	}
	bb3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i6)
	a = m.M
	ape = m.G1
	bb4 = *(*int32)(unsafe.Add(a, uint32(ape)+uint32(_consts[1])))
	bb5 = *(*int32)(unsafe.Add(a, uint32(ape)+uint32(_consts[449])))
	bb6 = m.Env.PyDict_SetItem(m, bb4, bb5, i6)
	a = m.M
	if !(0 <= bb6) {
		tS = 0
		q = 1447
		r = apd
		s = tS
		t = tS
		u = tS
		v = tS
		w = i6
		goto c
	}
	apf = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < apf {
		goto nw
	}
	apg = apf + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = apg
	if apg != 0 {
		goto nw
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
nw:
	aph = 0
	pW = m.G1
	bb7 = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[451])))
	bb8 = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[57])))
	bb9 = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[1])))
	bca = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[452])))
	i7 = Fn1000(m, pW+703728, aph, bb7, bb8, bb9, bca)
	a = m.M
	if i7 == 0 {
		c = 1
		d = 1495
		goto a
	}
	bcb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i7)
	a = m.M
	api = m.G1
	bcc = *(*int32)(unsafe.Add(a, uint32(api)+uint32(_consts[1])))
	bcd = *(*int32)(unsafe.Add(a, uint32(api)+uint32(_consts[451])))
	bce = m.Env.PyDict_SetItem(m, bcc, bcd, i7)
	a = m.M
	if !(0 <= bce) {
		tT = 0
		q = 1495
		r = aph
		s = tT
		t = tT
		u = tT
		v = tT
		w = i7
		goto c
	}
	apj = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < apj {
		goto nx
	}
	apk = apj + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = apk
	if apk != 0 {
		goto nx
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
nx:
	apl = 0
	pX = m.G1
	bcf = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[453])))
	bcg = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[57])))
	bch = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[1])))
	bci = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[454])))
	i8 = Fn1000(m, pX+703744, apl, bcf, bcg, bch, bci)
	a = m.M
	if i8 == 0 {
		c = 1
		d = 1529
		goto a
	}
	bcj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i8)
	a = m.M
	apm = m.G1
	bck = *(*int32)(unsafe.Add(a, uint32(apm)+uint32(_consts[1])))
	bcl = *(*int32)(unsafe.Add(a, uint32(apm)+uint32(_consts[453])))
	bcm = m.Env.PyDict_SetItem(m, bck, bcl, i8)
	a = m.M
	if !(0 <= bcm) {
		tU = 0
		q = 1529
		r = apl
		s = tU
		t = tU
		u = tU
		v = tU
		w = i8
		goto c
	}
	apn = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < apn {
		goto ny
	}
	apo = apn + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = apo
	if apo != 0 {
		goto ny
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
ny:
	app = 0
	pY = m.G1
	bcn = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[455])))
	bco = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[57])))
	bcp = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[1])))
	bcq = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[456])))
	i9 = Fn1000(m, pY+703760, app, bcn, bco, bcp, bcq)
	a = m.M
	if i9 == 0 {
		c = 1
		d = 1581
		goto a
	}
	bcr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i9)
	a = m.M
	apq = m.G1
	bcs = *(*int32)(unsafe.Add(a, uint32(apq)+uint32(_consts[1])))
	bct = *(*int32)(unsafe.Add(a, uint32(apq)+uint32(_consts[455])))
	bcu = m.Env.PyDict_SetItem(m, bcs, bct, i9)
	a = m.M
	if !(0 <= bcu) {
		tV = 0
		q = 1581
		r = app
		s = tV
		t = tV
		u = tV
		v = tV
		w = i9
		goto c
	}
	apr = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < apr {
		goto nz
	}
	aps = apr + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = aps
	if aps != 0 {
		goto nz
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
nz:
	apt = 0
	pZ = m.G1
	bcv = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[457])))
	bcw = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[57])))
	bcx = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[1])))
	bcy = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[458])))
	ja = Fn1000(m, pZ+703776, apt, bcv, bcw, bcx, bcy)
	a = m.M
	if ja == 0 {
		c = 1
		d = 1601
		goto a
	}
	bcz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ja)
	a = m.M
	apu = m.G1
	bcA = *(*int32)(unsafe.Add(a, uint32(apu)+uint32(_consts[1])))
	bcB = *(*int32)(unsafe.Add(a, uint32(apu)+uint32(_consts[457])))
	bcC = m.Env.PyDict_SetItem(m, bcA, bcB, ja)
	a = m.M
	if !(0 <= bcC) {
		tW = 0
		q = 1601
		r = apt
		s = tW
		t = tW
		u = tW
		v = tW
		w = ja
		goto c
	}
	apv = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < apv {
		goto nA
	}
	apw = apv + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = apw
	if apw != 0 {
		goto nA
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
nA:
	apx = 0
	p0 = m.G1
	bcD = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[459])))
	bcE = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[57])))
	bcF = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[1])))
	bcG = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[460])))
	jb = Fn1000(m, p0+703792, apx, bcD, bcE, bcF, bcG)
	a = m.M
	if jb == 0 {
		c = 1
		d = 1609
		goto a
	}
	bcH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jb)
	a = m.M
	apy = m.G1
	bcI = *(*int32)(unsafe.Add(a, uint32(apy)+uint32(_consts[1])))
	bcJ = *(*int32)(unsafe.Add(a, uint32(apy)+uint32(_consts[459])))
	bcK = m.Env.PyDict_SetItem(m, bcI, bcJ, jb)
	a = m.M
	if !(0 <= bcK) {
		tX = 0
		q = 1609
		r = apx
		s = tX
		t = tX
		u = tX
		v = tX
		w = jb
		goto c
	}
	apz = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < apz {
		goto nB
	}
	apA = apz + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = apA
	if apA != 0 {
		goto nB
	}
	m.Env.X_Py_Dealloc(m, jb)
	a = m.M
nB:
	apB = 0
	p1 = m.G1
	bcL = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[461])))
	bcM = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[57])))
	bcN = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[1])))
	bcO = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[462])))
	jc = Fn1000(m, p1+703808, apB, bcL, bcM, bcN, bcO)
	a = m.M
	if jc == 0 {
		c = 1
		d = 1648
		goto a
	}
	bcP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jc)
	a = m.M
	apC = m.G1
	bcQ = *(*int32)(unsafe.Add(a, uint32(apC)+uint32(_consts[1])))
	bcR = *(*int32)(unsafe.Add(a, uint32(apC)+uint32(_consts[461])))
	bcS = m.Env.PyDict_SetItem(m, bcQ, bcR, jc)
	a = m.M
	if !(0 <= bcS) {
		tY = 0
		q = 1648
		r = apB
		s = tY
		t = tY
		u = tY
		v = tY
		w = jc
		goto c
	}
	apD = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < apD {
		goto nC
	}
	apE = apD + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = apE
	if apE != 0 {
		goto nC
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
nC:
	apF = 0
	p2 = m.G1
	bcT = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[463])))
	bcU = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[57])))
	bcV = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[1])))
	bcW = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[464])))
	jd = Fn1000(m, p2+703824, apF, bcT, bcU, bcV, bcW)
	a = m.M
	if jd == 0 {
		c = 1
		d = 1686
		goto a
	}
	bcX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jd)
	a = m.M
	apG = m.G1
	bcY = *(*int32)(unsafe.Add(a, uint32(apG)+uint32(_consts[1])))
	bcZ = *(*int32)(unsafe.Add(a, uint32(apG)+uint32(_consts[463])))
	bc0 = m.Env.PyDict_SetItem(m, bcY, bcZ, jd)
	a = m.M
	if !(0 <= bc0) {
		tZ = 0
		q = 1686
		r = apF
		s = tZ
		t = tZ
		u = tZ
		v = tZ
		w = jd
		goto c
	}
	apH = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < apH {
		goto nD
	}
	apI = apH + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = apI
	if apI != 0 {
		goto nD
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
nD:
	apJ = 0
	p3 = m.G1
	bc1 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[465])))
	bc2 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[57])))
	bc3 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[1])))
	bc4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[466])))
	je = Fn1000(m, p3+703840, apJ, bc1, bc2, bc3, bc4)
	a = m.M
	if je == 0 {
		c = 1
		d = 1702
		goto a
	}
	bc5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, je)
	a = m.M
	apK = m.G1
	bc6 = *(*int32)(unsafe.Add(a, uint32(apK)+uint32(_consts[1])))
	bc7 = *(*int32)(unsafe.Add(a, uint32(apK)+uint32(_consts[465])))
	bc8 = m.Env.PyDict_SetItem(m, bc6, bc7, je)
	a = m.M
	if !(0 <= bc8) {
		t0 = 0
		q = 1702
		r = apJ
		s = t0
		t = t0
		u = t0
		v = t0
		w = je
		goto c
	}
	apL = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < apL {
		goto nE
	}
	apM = apL + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = apM
	if apM != 0 {
		goto nE
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
nE:
	apN = 0
	p4 = m.G1
	bc9 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[467])))
	bda = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[57])))
	bdb = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[1])))
	bdc = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[468])))
	jf = Fn1000(m, p4+703856, apN, bc9, bda, bdb, bdc)
	a = m.M
	if jf == 0 {
		c = 1
		d = 1745
		goto a
	}
	bdd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jf)
	a = m.M
	apO = m.G1
	bde = *(*int32)(unsafe.Add(a, uint32(apO)+uint32(_consts[1])))
	bdf = *(*int32)(unsafe.Add(a, uint32(apO)+uint32(_consts[467])))
	bdg = m.Env.PyDict_SetItem(m, bde, bdf, jf)
	a = m.M
	if !(0 <= bdg) {
		t1 = 0
		q = 1745
		r = apN
		s = t1
		t = t1
		u = t1
		v = t1
		w = jf
		goto c
	}
	apP = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < apP {
		goto nF
	}
	apQ = apP + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = apQ
	if apQ != 0 {
		goto nF
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
nF:
	apR = 0
	p5 = m.G1
	bdh = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[469])))
	bdi = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[57])))
	bdj = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[1])))
	bdk = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[470])))
	jg = Fn1000(m, p5+703872, apR, bdh, bdi, bdj, bdk)
	a = m.M
	if jg == 0 {
		c = 1
		d = 1791
		goto a
	}
	bdl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jg)
	a = m.M
	apS = m.G1
	bdm = *(*int32)(unsafe.Add(a, uint32(apS)+uint32(_consts[1])))
	bdn = *(*int32)(unsafe.Add(a, uint32(apS)+uint32(_consts[469])))
	bdo = m.Env.PyDict_SetItem(m, bdm, bdn, jg)
	a = m.M
	if !(0 <= bdo) {
		t2 = 0
		q = 1791
		r = apR
		s = t2
		t = t2
		u = t2
		v = t2
		w = jg
		goto c
	}
	apT = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < apT {
		goto nG
	}
	apU = apT + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = apU
	if apU != 0 {
		goto nG
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
nG:
	apV = 0
	p6 = m.G1
	bdp = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[471])))
	bdq = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[57])))
	bdr = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[1])))
	bds = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[472])))
	jh = Fn1000(m, p6+703888, apV, bdp, bdq, bdr, bds)
	a = m.M
	if jh == 0 {
		c = 1
		d = 1806
		goto a
	}
	bdt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jh)
	a = m.M
	apW = m.G1
	bdu = *(*int32)(unsafe.Add(a, uint32(apW)+uint32(_consts[1])))
	bdv = *(*int32)(unsafe.Add(a, uint32(apW)+uint32(_consts[471])))
	bdw = m.Env.PyDict_SetItem(m, bdu, bdv, jh)
	a = m.M
	if !(0 <= bdw) {
		t3 = 0
		q = 1806
		r = apV
		s = t3
		t = t3
		u = t3
		v = t3
		w = jh
		goto c
	}
	apX = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < apX {
		goto nH
	}
	apY = apX + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = apY
	if apY != 0 {
		goto nH
	}
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
nH:
	apZ = 0
	p7 = m.G1
	bdx = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[473])))
	bdy = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[57])))
	bdz = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[1])))
	bdA = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[474])))
	ji = Fn1000(m, p7+703904, apZ, bdx, bdy, bdz, bdA)
	a = m.M
	if ji == 0 {
		c = 1
		d = 1842
		goto a
	}
	bdB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ji)
	a = m.M
	ap0 = m.G1
	bdC = *(*int32)(unsafe.Add(a, uint32(ap0)+uint32(_consts[1])))
	bdD = *(*int32)(unsafe.Add(a, uint32(ap0)+uint32(_consts[473])))
	bdE = m.Env.PyDict_SetItem(m, bdC, bdD, ji)
	a = m.M
	if !(0 <= bdE) {
		t4 = 0
		q = 1842
		r = apZ
		s = t4
		t = t4
		u = t4
		v = t4
		w = ji
		goto c
	}
	ap1 = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < ap1 {
		goto nI
	}
	ap2 = ap1 + -1
	*(*int32)(unsafe.Add(a, uint32(ji))) = ap2
	if ap2 != 0 {
		goto nI
	}
	m.Env.X_Py_Dealloc(m, ji)
	a = m.M
nI:
	ap3 = 0
	p8 = m.G1
	bdF = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[475])))
	bdG = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[57])))
	bdH = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[1])))
	bdI = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[476])))
	jj = Fn1000(m, p8+703920, ap3, bdF, bdG, bdH, bdI)
	a = m.M
	if jj == 0 {
		c = 1
		d = 1863
		goto a
	}
	bdJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jj)
	a = m.M
	ap4 = m.G1
	bdK = *(*int32)(unsafe.Add(a, uint32(ap4)+uint32(_consts[1])))
	bdL = *(*int32)(unsafe.Add(a, uint32(ap4)+uint32(_consts[475])))
	bdM = m.Env.PyDict_SetItem(m, bdK, bdL, jj)
	a = m.M
	if !(0 <= bdM) {
		t5 = 0
		q = 1863
		r = ap3
		s = t5
		t = t5
		u = t5
		v = t5
		w = jj
		goto c
	}
	ap5 = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < ap5 {
		goto nJ
	}
	ap6 = ap5 + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = ap6
	if ap6 != 0 {
		goto nJ
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
nJ:
	ap7 = 0
	p9 = m.G1
	bdN = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[477])))
	bdO = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[57])))
	bdP = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[1])))
	bdQ = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[478])))
	jk = Fn1000(m, p9+703936, ap7, bdN, bdO, bdP, bdQ)
	a = m.M
	if jk == 0 {
		c = 1
		d = 1881
		goto a
	}
	bdR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jk)
	a = m.M
	ap8 = m.G1
	bdS = *(*int32)(unsafe.Add(a, uint32(ap8)+uint32(_consts[1])))
	bdT = *(*int32)(unsafe.Add(a, uint32(ap8)+uint32(_consts[477])))
	bdU = m.Env.PyDict_SetItem(m, bdS, bdT, jk)
	a = m.M
	if !(0 <= bdU) {
		t6 = 0
		q = 1881
		r = ap7
		s = t6
		t = t6
		u = t6
		v = t6
		w = jk
		goto c
	}
	ap9 = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < ap9 {
		goto nK
	}
	aqa = ap9 + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = aqa
	if aqa != 0 {
		goto nK
	}
	m.Env.X_Py_Dealloc(m, jk)
	a = m.M
nK:
	aqb = 0
	qa = m.G1
	bdV = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[479])))
	bdW = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[57])))
	bdX = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[1])))
	bdY = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[480])))
	jl = Fn1000(m, qa+703952, aqb, bdV, bdW, bdX, bdY)
	a = m.M
	if jl == 0 {
		c = 1
		d = 1938
		goto a
	}
	bdZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jl)
	a = m.M
	aqc = m.G1
	bd0 = *(*int32)(unsafe.Add(a, uint32(aqc)+uint32(_consts[1])))
	bd1 = *(*int32)(unsafe.Add(a, uint32(aqc)+uint32(_consts[479])))
	bd2 = m.Env.PyDict_SetItem(m, bd0, bd1, jl)
	a = m.M
	if !(0 <= bd2) {
		t7 = 0
		q = 1938
		r = aqb
		s = t7
		t = t7
		u = t7
		v = t7
		w = jl
		goto c
	}
	aqd = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < aqd {
		goto nL
	}
	aqe = aqd + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = aqe
	if aqe != 0 {
		goto nL
	}
	m.Env.X_Py_Dealloc(m, jl)
	a = m.M
nL:
	aqf = 0
	qb = m.G1
	bd3 = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[481])))
	bd4 = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[57])))
	bd5 = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[1])))
	bd6 = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[482])))
	jm = Fn1000(m, qb+703968, aqf, bd3, bd4, bd5, bd6)
	a = m.M
	if jm == 0 {
		c = 1
		d = 1975
		goto a
	}
	bd7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jm)
	a = m.M
	aqg = m.G1
	bd8 = *(*int32)(unsafe.Add(a, uint32(aqg)+uint32(_consts[1])))
	bd9 = *(*int32)(unsafe.Add(a, uint32(aqg)+uint32(_consts[481])))
	bea = m.Env.PyDict_SetItem(m, bd8, bd9, jm)
	a = m.M
	if !(0 <= bea) {
		t8 = 0
		q = 1975
		r = aqf
		s = t8
		t = t8
		u = t8
		v = t8
		w = jm
		goto c
	}
	aqh = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < aqh {
		goto nM
	}
	aqi = aqh + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = aqi
	if aqi != 0 {
		goto nM
	}
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
nM:
	aqj = 0
	qc = m.G1
	beb = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[483])))
	bec = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[57])))
	bed = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[1])))
	bee = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[484])))
	jn = Fn1000(m, qc+703984, aqj, beb, bec, bed, bee)
	a = m.M
	if jn == 0 {
		c = 1
		d = 2005
		goto a
	}
	bef = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jn)
	a = m.M
	aqk = m.G1
	beg = *(*int32)(unsafe.Add(a, uint32(aqk)+uint32(_consts[1])))
	beh = *(*int32)(unsafe.Add(a, uint32(aqk)+uint32(_consts[483])))
	bei = m.Env.PyDict_SetItem(m, beg, beh, jn)
	a = m.M
	if !(0 <= bei) {
		t9 = 0
		q = 2005
		r = aqj
		s = t9
		t = t9
		u = t9
		v = t9
		w = jn
		goto c
	}
	aql = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < aql {
		goto nN
	}
	aqm = aql + -1
	*(*int32)(unsafe.Add(a, uint32(jn))) = aqm
	if aqm != 0 {
		goto nN
	}
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
nN:
	aqn = 0
	qd = m.G1
	bej = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[485])))
	bek = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[57])))
	bel = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[1])))
	bem = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[486])))
	jo = Fn1000(m, qd+704000, aqn, bej, bek, bel, bem)
	a = m.M
	if jo == 0 {
		c = 1
		d = 2034
		goto a
	}
	ben = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jo)
	a = m.M
	aqo = m.G1
	beo = *(*int32)(unsafe.Add(a, uint32(aqo)+uint32(_consts[1])))
	bep = *(*int32)(unsafe.Add(a, uint32(aqo)+uint32(_consts[485])))
	beq = m.Env.PyDict_SetItem(m, beo, bep, jo)
	a = m.M
	if !(0 <= beq) {
		ua = 0
		q = 2034
		r = aqn
		s = ua
		t = ua
		u = ua
		v = ua
		w = jo
		goto c
	}
	aqp = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < aqp {
		goto nO
	}
	aqq = aqp + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = aqq
	if aqq != 0 {
		goto nO
	}
	m.Env.X_Py_Dealloc(m, jo)
	a = m.M
nO:
	aqr = 0
	qe = m.G1
	ber = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[487])))
	bes = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[57])))
	bet = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[1])))
	beu = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[488])))
	jp = Fn1000(m, qe+704016, aqr, ber, bes, bet, beu)
	a = m.M
	if jp == 0 {
		c = 1
		d = 2087
		goto a
	}
	bev = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jp)
	a = m.M
	aqs = m.G1
	bew = *(*int32)(unsafe.Add(a, uint32(aqs)+uint32(_consts[1])))
	bex = *(*int32)(unsafe.Add(a, uint32(aqs)+uint32(_consts[487])))
	bey = m.Env.PyDict_SetItem(m, bew, bex, jp)
	a = m.M
	if !(0 <= bey) {
		ub = 0
		q = 2087
		r = aqr
		s = ub
		t = ub
		u = ub
		v = ub
		w = jp
		goto c
	}
	aqt = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < aqt {
		goto nP
	}
	aqu = aqt + -1
	*(*int32)(unsafe.Add(a, uint32(jp))) = aqu
	if aqu != 0 {
		goto nP
	}
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
nP:
	aqv = 0
	qf = m.G1
	bez = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[489])))
	beA = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[57])))
	beB = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[1])))
	beC = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[490])))
	jq = Fn1000(m, qf+704032, aqv, bez, beA, beB, beC)
	a = m.M
	if jq == 0 {
		c = 1
		d = 2109
		goto a
	}
	beD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jq)
	a = m.M
	aqw = m.G1
	beE = *(*int32)(unsafe.Add(a, uint32(aqw)+uint32(_consts[1])))
	beF = *(*int32)(unsafe.Add(a, uint32(aqw)+uint32(_consts[489])))
	beG = m.Env.PyDict_SetItem(m, beE, beF, jq)
	a = m.M
	if !(0 <= beG) {
		uc = 0
		q = 2109
		r = aqv
		s = uc
		t = uc
		u = uc
		v = uc
		w = jq
		goto c
	}
	aqx = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < aqx {
		goto nQ
	}
	aqy = aqx + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = aqy
	if aqy != 0 {
		goto nQ
	}
	m.Env.X_Py_Dealloc(m, jq)
	a = m.M
nQ:
	aqz = 0
	qg = m.G1
	beH = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[491])))
	beI = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[57])))
	beJ = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[1])))
	beK = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[492])))
	jr = Fn1000(m, qg+704048, aqz, beH, beI, beJ, beK)
	a = m.M
	if jr == 0 {
		c = 1
		d = 2178
		goto a
	}
	beL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jr)
	a = m.M
	aqA = m.G1
	beM = *(*int32)(unsafe.Add(a, uint32(aqA)+uint32(_consts[1])))
	beN = *(*int32)(unsafe.Add(a, uint32(aqA)+uint32(_consts[491])))
	beO = m.Env.PyDict_SetItem(m, beM, beN, jr)
	a = m.M
	if !(0 <= beO) {
		ud = 0
		q = 2178
		r = aqz
		s = ud
		t = ud
		u = ud
		v = ud
		w = jr
		goto c
	}
	aqB = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < aqB {
		goto nR
	}
	aqC = aqB + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = aqC
	if aqC != 0 {
		goto nR
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
nR:
	aqD = 0
	qh = m.G1
	beP = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[493])))
	beQ = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[57])))
	beR = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[1])))
	beS = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[494])))
	js = Fn1000(m, qh+704064, aqD, beP, beQ, beR, beS)
	a = m.M
	if js == 0 {
		c = 1
		d = 2198
		goto a
	}
	beT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, js)
	a = m.M
	aqE = m.G1
	beU = *(*int32)(unsafe.Add(a, uint32(aqE)+uint32(_consts[1])))
	beV = *(*int32)(unsafe.Add(a, uint32(aqE)+uint32(_consts[493])))
	beW = m.Env.PyDict_SetItem(m, beU, beV, js)
	a = m.M
	if !(0 <= beW) {
		ue = 0
		q = 2198
		r = aqD
		s = ue
		t = ue
		u = ue
		v = ue
		w = js
		goto c
	}
	aqF = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < aqF {
		goto nS
	}
	aqG = aqF + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = aqG
	if aqG != 0 {
		goto nS
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
nS:
	aqH = 0
	qi = m.G1
	beX = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[495])))
	beY = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[57])))
	beZ = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[1])))
	be0 = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[496])))
	jt = Fn1000(m, qi+704080, aqH, beX, beY, beZ, be0)
	a = m.M
	if jt == 0 {
		c = 1
		d = 2232
		goto a
	}
	be1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jt)
	a = m.M
	aqI = m.G1
	be2 = *(*int32)(unsafe.Add(a, uint32(aqI)+uint32(_consts[1])))
	be3 = *(*int32)(unsafe.Add(a, uint32(aqI)+uint32(_consts[495])))
	be4 = m.Env.PyDict_SetItem(m, be2, be3, jt)
	a = m.M
	if !(0 <= be4) {
		uf = 0
		q = 2232
		r = aqH
		s = uf
		t = uf
		u = uf
		v = uf
		w = jt
		goto c
	}
	aqJ = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < aqJ {
		goto nT
	}
	aqK = aqJ + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = aqK
	if aqK != 0 {
		goto nT
	}
	m.Env.X_Py_Dealloc(m, jt)
	a = m.M
nT:
	aqL = 0
	qj = m.G1
	be5 = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[497])))
	be6 = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[57])))
	be7 = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[1])))
	be8 = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[498])))
	ju = Fn1000(m, qj+704096, aqL, be5, be6, be7, be8)
	a = m.M
	if ju == 0 {
		c = 1
		d = 2300
		goto a
	}
	be9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ju)
	a = m.M
	aqM = m.G1
	bfa = *(*int32)(unsafe.Add(a, uint32(aqM)+uint32(_consts[1])))
	bfb = *(*int32)(unsafe.Add(a, uint32(aqM)+uint32(_consts[497])))
	bfc = m.Env.PyDict_SetItem(m, bfa, bfb, ju)
	a = m.M
	if !(0 <= bfc) {
		ug = 0
		q = 2300
		r = aqL
		s = ug
		t = ug
		u = ug
		v = ug
		w = ju
		goto c
	}
	aqN = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < aqN {
		goto nU
	}
	aqO = aqN + -1
	*(*int32)(unsafe.Add(a, uint32(ju))) = aqO
	if aqO != 0 {
		goto nU
	}
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
nU:
	aqP = 0
	qk = m.G1
	bfd = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[499])))
	bfe = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[57])))
	bff = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[1])))
	bfg = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[500])))
	jv = Fn1000(m, qk+704112, aqP, bfd, bfe, bff, bfg)
	a = m.M
	if jv == 0 {
		c = 1
		d = 2318
		goto a
	}
	bfh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jv)
	a = m.M
	aqQ = m.G1
	bfi = *(*int32)(unsafe.Add(a, uint32(aqQ)+uint32(_consts[1])))
	bfj = *(*int32)(unsafe.Add(a, uint32(aqQ)+uint32(_consts[499])))
	bfk = m.Env.PyDict_SetItem(m, bfi, bfj, jv)
	a = m.M
	if !(0 <= bfk) {
		uh = 0
		q = 2318
		r = aqP
		s = uh
		t = uh
		u = uh
		v = uh
		w = jv
		goto c
	}
	aqR = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < aqR {
		goto nV
	}
	aqS = aqR + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = aqS
	if aqS != 0 {
		goto nV
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
nV:
	aqT = 0
	ql = m.G1
	bfl = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[501])))
	bfm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[57])))
	bfn = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[1])))
	bfo = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[502])))
	jw = Fn1000(m, ql+704128, aqT, bfl, bfm, bfn, bfo)
	a = m.M
	if jw == 0 {
		c = 1
		d = 2337
		goto a
	}
	bfp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jw)
	a = m.M
	aqU = m.G1
	bfq = *(*int32)(unsafe.Add(a, uint32(aqU)+uint32(_consts[1])))
	bfr = *(*int32)(unsafe.Add(a, uint32(aqU)+uint32(_consts[501])))
	bfs = m.Env.PyDict_SetItem(m, bfq, bfr, jw)
	a = m.M
	if !(0 <= bfs) {
		ui = 0
		q = 2337
		r = aqT
		s = ui
		t = ui
		u = ui
		v = ui
		w = jw
		goto c
	}
	aqV = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < aqV {
		goto nW
	}
	aqW = aqV + -1
	*(*int32)(unsafe.Add(a, uint32(jw))) = aqW
	if aqW != 0 {
		goto nW
	}
	m.Env.X_Py_Dealloc(m, jw)
	a = m.M
nW:
	aqX = 0
	qm = m.G1
	bft = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[503])))
	bfu = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[57])))
	bfv = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[1])))
	bfw = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[504])))
	jx = Fn1000(m, qm+704144, aqX, bft, bfu, bfv, bfw)
	a = m.M
	if jx == 0 {
		c = 1
		d = 2360
		goto a
	}
	bfx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jx)
	a = m.M
	aqY = m.G1
	bfy = *(*int32)(unsafe.Add(a, uint32(aqY)+uint32(_consts[1])))
	bfz = *(*int32)(unsafe.Add(a, uint32(aqY)+uint32(_consts[503])))
	bfA = m.Env.PyDict_SetItem(m, bfy, bfz, jx)
	a = m.M
	if !(0 <= bfA) {
		uj = 0
		q = 2360
		r = aqX
		s = uj
		t = uj
		u = uj
		v = uj
		w = jx
		goto c
	}
	aqZ = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < aqZ {
		goto nX
	}
	aq0 = aqZ + -1
	*(*int32)(unsafe.Add(a, uint32(jx))) = aq0
	if aq0 != 0 {
		goto nX
	}
	m.Env.X_Py_Dealloc(m, jx)
	a = m.M
nX:
	aq1 = 0
	qn = m.G1
	bfB = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[505])))
	bfC = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[57])))
	bfD = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[1])))
	bfE = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[506])))
	jy = Fn1000(m, qn+704160, aq1, bfB, bfC, bfD, bfE)
	a = m.M
	if jy == 0 {
		c = 1
		d = 2379
		goto a
	}
	bfF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jy)
	a = m.M
	aq2 = m.G1
	bfG = *(*int32)(unsafe.Add(a, uint32(aq2)+uint32(_consts[1])))
	bfH = *(*int32)(unsafe.Add(a, uint32(aq2)+uint32(_consts[505])))
	bfI = m.Env.PyDict_SetItem(m, bfG, bfH, jy)
	a = m.M
	if !(0 <= bfI) {
		uk = 0
		q = 2379
		r = aq1
		s = uk
		t = uk
		u = uk
		v = uk
		w = jy
		goto c
	}
	aq3 = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < aq3 {
		goto nY
	}
	aq4 = aq3 + -1
	*(*int32)(unsafe.Add(a, uint32(jy))) = aq4
	if aq4 != 0 {
		goto nY
	}
	m.Env.X_Py_Dealloc(m, jy)
	a = m.M
nY:
	aq5 = 0
	qo = m.G1
	bfJ = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[507])))
	bfK = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[57])))
	bfL = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[1])))
	bfM = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[508])))
	jz = Fn1000(m, qo+704176, aq5, bfJ, bfK, bfL, bfM)
	a = m.M
	if jz == 0 {
		c = 1
		d = 2402
		goto a
	}
	bfN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jz)
	a = m.M
	aq6 = m.G1
	bfO = *(*int32)(unsafe.Add(a, uint32(aq6)+uint32(_consts[1])))
	bfP = *(*int32)(unsafe.Add(a, uint32(aq6)+uint32(_consts[507])))
	bfQ = m.Env.PyDict_SetItem(m, bfO, bfP, jz)
	a = m.M
	if !(0 <= bfQ) {
		ul = 0
		q = 2402
		r = aq5
		s = ul
		t = ul
		u = ul
		v = ul
		w = jz
		goto c
	}
	aq7 = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < aq7 {
		goto nZ
	}
	aq8 = aq7 + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = aq8
	if aq8 != 0 {
		goto nZ
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
nZ:
	aq9 = 0
	qp = m.G1
	bfR = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[509])))
	bfS = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[57])))
	bfT = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[1])))
	bfU = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[510])))
	jA = Fn1000(m, qp+704192, aq9, bfR, bfS, bfT, bfU)
	a = m.M
	if jA == 0 {
		c = 1
		d = 2420
		goto a
	}
	bfV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jA)
	a = m.M
	ara = m.G1
	bfW = *(*int32)(unsafe.Add(a, uint32(ara)+uint32(_consts[1])))
	bfX = *(*int32)(unsafe.Add(a, uint32(ara)+uint32(_consts[509])))
	bfY = m.Env.PyDict_SetItem(m, bfW, bfX, jA)
	a = m.M
	if !(0 <= bfY) {
		um = 0
		q = 2420
		r = aq9
		s = um
		t = um
		u = um
		v = um
		w = jA
		goto c
	}
	arb = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < arb {
		goto n0
	}
	arc = arb + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = arc
	if arc != 0 {
		goto n0
	}
	m.Env.X_Py_Dealloc(m, jA)
	a = m.M
n0:
	ard = 0
	qq = m.G1
	bfZ = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[511])))
	bf0 = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[57])))
	bf1 = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[1])))
	bf2 = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[512])))
	jB = Fn1000(m, qq+704208, ard, bfZ, bf0, bf1, bf2)
	a = m.M
	if jB == 0 {
		c = 1
		d = 2442
		goto a
	}
	bf3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jB)
	a = m.M
	are = m.G1
	bf4 = *(*int32)(unsafe.Add(a, uint32(are)+uint32(_consts[1])))
	bf5 = *(*int32)(unsafe.Add(a, uint32(are)+uint32(_consts[511])))
	bf6 = m.Env.PyDict_SetItem(m, bf4, bf5, jB)
	a = m.M
	if !(0 <= bf6) {
		un = 0
		q = 2442
		r = ard
		s = un
		t = un
		u = un
		v = un
		w = jB
		goto c
	}
	arf = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < arf {
		goto n1
	}
	arg = arf + -1
	*(*int32)(unsafe.Add(a, uint32(jB))) = arg
	if arg != 0 {
		goto n1
	}
	m.Env.X_Py_Dealloc(m, jB)
	a = m.M
n1:
	arh = 0
	qr = m.G1
	bf7 = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[513])))
	bf8 = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[57])))
	bf9 = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[1])))
	bga = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[514])))
	jC = Fn1000(m, qr+704224, arh, bf7, bf8, bf9, bga)
	a = m.M
	if jC == 0 {
		c = 1
		d = 2472
		goto a
	}
	bgb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jC)
	a = m.M
	ari = m.G1
	bgc = *(*int32)(unsafe.Add(a, uint32(ari)+uint32(_consts[1])))
	bgd = *(*int32)(unsafe.Add(a, uint32(ari)+uint32(_consts[513])))
	bge = m.Env.PyDict_SetItem(m, bgc, bgd, jC)
	a = m.M
	if !(0 <= bge) {
		uo = 0
		q = 2472
		r = arh
		s = uo
		t = uo
		u = uo
		v = uo
		w = jC
		goto c
	}
	arj = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < arj {
		goto n2
	}
	ark = arj + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = ark
	if ark != 0 {
		goto n2
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
n2:
	arl = 0
	qs = m.G1
	bgf = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[515])))
	bgg = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[57])))
	bgh = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[1])))
	bgi = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[516])))
	jD = Fn1000(m, qs+704240, arl, bgf, bgg, bgh, bgi)
	a = m.M
	if jD == 0 {
		c = 1
		d = 2494
		goto a
	}
	bgj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jD)
	a = m.M
	arm = m.G1
	bgk = *(*int32)(unsafe.Add(a, uint32(arm)+uint32(_consts[1])))
	bgl = *(*int32)(unsafe.Add(a, uint32(arm)+uint32(_consts[515])))
	bgm = m.Env.PyDict_SetItem(m, bgk, bgl, jD)
	a = m.M
	if !(0 <= bgm) {
		up = 0
		q = 2494
		r = arl
		s = up
		t = up
		u = up
		v = up
		w = jD
		goto c
	}
	arn = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < arn {
		goto n3
	}
	aro = arn + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = aro
	if aro != 0 {
		goto n3
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
n3:
	arp = 0
	qt = m.G1
	bgn = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[517])))
	bgo = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[57])))
	bgp = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[1])))
	bgq = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[518])))
	jE = Fn1000(m, qt+704256, arp, bgn, bgo, bgp, bgq)
	a = m.M
	if jE == 0 {
		c = 1
		d = 2635
		goto a
	}
	bgr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jE)
	a = m.M
	arq = m.G1
	bgs = *(*int32)(unsafe.Add(a, uint32(arq)+uint32(_consts[1])))
	bgt = *(*int32)(unsafe.Add(a, uint32(arq)+uint32(_consts[517])))
	bgu = m.Env.PyDict_SetItem(m, bgs, bgt, jE)
	a = m.M
	if !(0 <= bgu) {
		uq = 0
		q = 2635
		r = arp
		s = uq
		t = uq
		u = uq
		v = uq
		w = jE
		goto c
	}
	arr = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < arr {
		goto n4
	}
	ars = arr + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = ars
	if ars != 0 {
		goto n4
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
n4:
	art = 0
	qu = m.G1
	bgv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[519])))
	bgw = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[57])))
	bgx = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[1])))
	bgy = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[520])))
	jF = Fn1000(m, qu+704272, art, bgv, bgw, bgx, bgy)
	a = m.M
	if jF == 0 {
		c = 1
		d = 2687
		goto a
	}
	bgz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jF)
	a = m.M
	aru = m.G1
	bgA = *(*int32)(unsafe.Add(a, uint32(aru)+uint32(_consts[1])))
	bgB = *(*int32)(unsafe.Add(a, uint32(aru)+uint32(_consts[519])))
	bgC = m.Env.PyDict_SetItem(m, bgA, bgB, jF)
	a = m.M
	if !(0 <= bgC) {
		ur = 0
		q = 2687
		r = art
		s = ur
		t = ur
		u = ur
		v = ur
		w = jF
		goto c
	}
	arv = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < arv {
		goto n5
	}
	arw = arv + -1
	*(*int32)(unsafe.Add(a, uint32(jF))) = arw
	if arw != 0 {
		goto n5
	}
	m.Env.X_Py_Dealloc(m, jF)
	a = m.M
n5:
	arx = 0
	qv = m.G1
	bgD = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[521])))
	bgE = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[57])))
	bgF = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[1])))
	bgG = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[522])))
	jG = Fn1000(m, qv+704288, arx, bgD, bgE, bgF, bgG)
	a = m.M
	if jG == 0 {
		c = 1
		d = 2703
		goto a
	}
	bgH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jG)
	a = m.M
	ary = m.G1
	bgI = *(*int32)(unsafe.Add(a, uint32(ary)+uint32(_consts[1])))
	bgJ = *(*int32)(unsafe.Add(a, uint32(ary)+uint32(_consts[521])))
	bgK = m.Env.PyDict_SetItem(m, bgI, bgJ, jG)
	a = m.M
	if !(0 <= bgK) {
		us = 0
		q = 2703
		r = arx
		s = us
		t = us
		u = us
		v = us
		w = jG
		goto c
	}
	arz = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < arz {
		goto n6
	}
	arA = arz + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = arA
	if arA != 0 {
		goto n6
	}
	m.Env.X_Py_Dealloc(m, jG)
	a = m.M
n6:
	arB = 0
	qw = m.G1
	bgL = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[523])))
	bgM = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[57])))
	bgN = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[1])))
	bgO = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[524])))
	jH = Fn1000(m, qw+704304, arB, bgL, bgM, bgN, bgO)
	a = m.M
	if jH == 0 {
		c = 1
		d = 2759
		goto a
	}
	bgP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jH)
	a = m.M
	arC = m.G1
	bgQ = *(*int32)(unsafe.Add(a, uint32(arC)+uint32(_consts[1])))
	bgR = *(*int32)(unsafe.Add(a, uint32(arC)+uint32(_consts[523])))
	bgS = m.Env.PyDict_SetItem(m, bgQ, bgR, jH)
	a = m.M
	if !(0 <= bgS) {
		ut = 0
		q = 2759
		r = arB
		s = ut
		t = ut
		u = ut
		v = ut
		w = jH
		goto c
	}
	arD = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < arD {
		goto n7
	}
	arE = arD + -1
	*(*int32)(unsafe.Add(a, uint32(jH))) = arE
	if arE != 0 {
		goto n7
	}
	m.Env.X_Py_Dealloc(m, jH)
	a = m.M
n7:
	arF = 0
	qx = m.G1
	bgT = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[525])))
	bgU = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[57])))
	bgV = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[1])))
	bgW = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[526])))
	jI = Fn1000(m, qx+704320, arF, bgT, bgU, bgV, bgW)
	a = m.M
	if jI == 0 {
		c = 1
		d = 2789
		goto a
	}
	bgX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jI)
	a = m.M
	arG = m.G1
	bgY = *(*int32)(unsafe.Add(a, uint32(arG)+uint32(_consts[1])))
	bgZ = *(*int32)(unsafe.Add(a, uint32(arG)+uint32(_consts[525])))
	bg0 = m.Env.PyDict_SetItem(m, bgY, bgZ, jI)
	a = m.M
	if !(0 <= bg0) {
		uu = 0
		q = 2789
		r = arF
		s = uu
		t = uu
		u = uu
		v = uu
		w = jI
		goto c
	}
	arH = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < arH {
		goto n8
	}
	arI = arH + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = arI
	if arI != 0 {
		goto n8
	}
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
n8:
	arJ = 0
	qy = m.G1
	bg1 = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[527])))
	bg2 = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[57])))
	bg3 = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[1])))
	bg4 = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[528])))
	jJ = Fn1000(m, qy+704336, arJ, bg1, bg2, bg3, bg4)
	a = m.M
	if jJ == 0 {
		c = 1
		d = 2836
		goto a
	}
	bg5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jJ)
	a = m.M
	arK = m.G1
	bg6 = *(*int32)(unsafe.Add(a, uint32(arK)+uint32(_consts[1])))
	bg7 = *(*int32)(unsafe.Add(a, uint32(arK)+uint32(_consts[527])))
	bg8 = m.Env.PyDict_SetItem(m, bg6, bg7, jJ)
	a = m.M
	if !(0 <= bg8) {
		uv = 0
		q = 2836
		r = arJ
		s = uv
		t = uv
		u = uv
		v = uv
		w = jJ
		goto c
	}
	arL = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < arL {
		goto n9
	}
	arM = arL + -1
	*(*int32)(unsafe.Add(a, uint32(jJ))) = arM
	if arM != 0 {
		goto n9
	}
	m.Env.X_Py_Dealloc(m, jJ)
	a = m.M
n9:
	arN = 0
	qz = m.G1
	bg9 = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[529])))
	bha = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[57])))
	bhb = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[1])))
	bhc = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[530])))
	jK = Fn1000(m, qz+704352, arN, bg9, bha, bhb, bhc)
	a = m.M
	if jK == 0 {
		c = 1
		d = 2847
		goto a
	}
	bhd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jK)
	a = m.M
	arO = m.G1
	bhe = *(*int32)(unsafe.Add(a, uint32(arO)+uint32(_consts[1])))
	bhf = *(*int32)(unsafe.Add(a, uint32(arO)+uint32(_consts[529])))
	bhg = m.Env.PyDict_SetItem(m, bhe, bhf, jK)
	a = m.M
	if !(0 <= bhg) {
		uw = 0
		q = 2847
		r = arN
		s = uw
		t = uw
		u = uw
		v = uw
		w = jK
		goto c
	}
	arP = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < arP {
		goto oa
	}
	arQ = arP + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = arQ
	if arQ != 0 {
		goto oa
	}
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
oa:
	arR = 0
	qA = m.G1
	bhh = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[531])))
	bhi = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[57])))
	bhj = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[1])))
	bhk = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[532])))
	jL = Fn1000(m, qA+704368, arR, bhh, bhi, bhj, bhk)
	a = m.M
	if jL == 0 {
		c = 1
		d = 2858
		goto a
	}
	bhl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jL)
	a = m.M
	arS = m.G1
	bhm = *(*int32)(unsafe.Add(a, uint32(arS)+uint32(_consts[1])))
	bhn = *(*int32)(unsafe.Add(a, uint32(arS)+uint32(_consts[531])))
	bho = m.Env.PyDict_SetItem(m, bhm, bhn, jL)
	a = m.M
	if !(0 <= bho) {
		ux = 0
		q = 2858
		r = arR
		s = ux
		t = ux
		u = ux
		v = ux
		w = jL
		goto c
	}
	arT = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < arT {
		goto ob
	}
	arU = arT + -1
	*(*int32)(unsafe.Add(a, uint32(jL))) = arU
	if arU != 0 {
		goto ob
	}
	m.Env.X_Py_Dealloc(m, jL)
	a = m.M
ob:
	arV = 0
	qB = m.G1
	bhp = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[533])))
	bhq = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[57])))
	bhr = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[1])))
	bhs = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[534])))
	jM = Fn1000(m, qB+704384, arV, bhp, bhq, bhr, bhs)
	a = m.M
	if jM == 0 {
		c = 1
		d = 2906
		goto a
	}
	bht = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jM)
	a = m.M
	arW = m.G1
	bhu = *(*int32)(unsafe.Add(a, uint32(arW)+uint32(_consts[1])))
	bhv = *(*int32)(unsafe.Add(a, uint32(arW)+uint32(_consts[533])))
	bhw = m.Env.PyDict_SetItem(m, bhu, bhv, jM)
	a = m.M
	if !(0 <= bhw) {
		uy = 0
		q = 2906
		r = arV
		s = uy
		t = uy
		u = uy
		v = uy
		w = jM
		goto c
	}
	arX = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < arX {
		goto oc
	}
	arY = arX + -1
	*(*int32)(unsafe.Add(a, uint32(jM))) = arY
	if arY != 0 {
		goto oc
	}
	m.Env.X_Py_Dealloc(m, jM)
	a = m.M
oc:
	arZ = 0
	qC = m.G1
	bhx = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[535])))
	bhy = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[57])))
	bhz = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[1])))
	bhA = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[536])))
	jN = Fn1000(m, qC+704400, arZ, bhx, bhy, bhz, bhA)
	a = m.M
	if jN == 0 {
		c = 1
		d = 3065
		goto a
	}
	bhB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jN)
	a = m.M
	ar0 = m.G1
	bhC = *(*int32)(unsafe.Add(a, uint32(ar0)+uint32(_consts[1])))
	bhD = *(*int32)(unsafe.Add(a, uint32(ar0)+uint32(_consts[535])))
	bhE = m.Env.PyDict_SetItem(m, bhC, bhD, jN)
	a = m.M
	if !(0 <= bhE) {
		uz = 0
		q = 3065
		r = arZ
		s = uz
		t = uz
		u = uz
		v = uz
		w = jN
		goto c
	}
	ar1 = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < ar1 {
		goto od
	}
	ar2 = ar1 + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = ar2
	if ar2 != 0 {
		goto od
	}
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
od:
	ar3 = 0
	qD = m.G1
	bhF = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[537])))
	bhG = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[57])))
	bhH = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[1])))
	bhI = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[538])))
	jO = Fn1000(m, qD+704416, ar3, bhF, bhG, bhH, bhI)
	a = m.M
	if jO == 0 {
		c = 1
		d = 3143
		goto a
	}
	bhJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jO)
	a = m.M
	ar4 = m.G1
	bhK = *(*int32)(unsafe.Add(a, uint32(ar4)+uint32(_consts[1])))
	bhL = *(*int32)(unsafe.Add(a, uint32(ar4)+uint32(_consts[537])))
	bhM = m.Env.PyDict_SetItem(m, bhK, bhL, jO)
	a = m.M
	if !(0 <= bhM) {
		uA = 0
		q = 3143
		r = ar3
		s = uA
		t = uA
		u = uA
		v = uA
		w = jO
		goto c
	}
	ar5 = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < ar5 {
		goto oe
	}
	ar6 = ar5 + -1
	*(*int32)(unsafe.Add(a, uint32(jO))) = ar6
	if ar6 != 0 {
		goto oe
	}
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
oe:
	nc = m.Env.PyDict_New(m)
	a = m.M
	if nc == 0 {
		ar7 = 1
		c = ar7
		d = ar7
		goto a
	}
	ar8 = 0
	ar9 = m.G1
	bhN = *(*int32)(unsafe.Add(a, uint32(ar9)+uint32(_consts[1])))
	bhO = *(*int32)(unsafe.Add(a, uint32(ar9)+uint32(_consts[539])))
	bhP = m.Env.PyDict_SetItem(m, bhN, bhO, nc)
	a = m.M
	if !(ar8 <= bhP) {
		uB = 0
		q = 1
		r = ar8
		s = uB
		t = uB
		u = uB
		v = uB
		w = nc
		goto c
	}
	asa = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < asa {
		goto C
	}
	asb = asa + -1
	*(*int32)(unsafe.Add(a, uint32(nc))) = asb
	if asb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, nc)
	a = m.M
	goto C
oj:
	bh1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh1 != 0 {
		goto C
	}
	bh2 = m.G1
	bh3 = m.G3
	bh4 = *(*int32)(unsafe.Add(a, uint32(bh3)))
	m.Env.PyErr_SetString(m, bh4, bh2+37651)
	a = m.M
	goto C
ol:
	av3 = 0
	goto om
}
