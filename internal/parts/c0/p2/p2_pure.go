//go:build !arm64 && !amd64

package p2

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p1"
	"unsafe"
)

func Fn7933(m *base.Module, l0 int32) int32 {
	a := m.M
	var av6, b, av7, Al, av8, av9, awa, Am, An, se, vD, Ao, Ap, Aq, Ar, As int32
	var At, vE, awb, awc, awd, awe, vF, vG, Au, awf, Av, vH, awg, Aw, awh, Ax int32
	var Ay, Az, AA, AB, AC, AD, vI, cZ, nC, AE, AF, vJ, awi, awj, kw, sf int32
	var gv, awk, awl, AG, AH, awm, AI, AJ, vK, nD, awn, awo, vL, sg, vM, vN int32
	var sh, si, vO, vP, sj, vQ, awp, AK, AL, sk, awq, sl, AM, AN, awr, AO int32
	var AP, vR, sm, AQ, aws, AR, AS, vS, vT, AT, AU, AV, AW, AX, vU, vV int32
	var awt, awu, awv, AY, fk, aww, AZ, awx, A0, nE, awy, A1, awz, A2, awA, A3 int32
	var awB, A4, awC, awD, A5, nF, A6, A7, A8, A9, awE, awF, vW, awG, awH, awI int32
	var Ba, Bb, Bc, awJ, Bd, awK, nG, nH, Be, Bf, Bg, Bh, Bi, awL, Bj, awM int32
	var awN, awO, awP, awQ, vX, awR, awS, awT, awU, vY, awV, awW, Bk, awX, awY, awZ int32
	var aw0, aw1, aw2, aw3, aw4, aw5, aw6, aw7, aw8, aw9, axa, axb, axc, axd, axe, axf int32
	var fl, axg, vZ, axh, axi, kx, Bl, axj, axk, axl, Bm, Bn, v0, axm, axn, ky int32
	var Bo, axo, axp, axq, Bp, Bq, sn, axr, axs, kz, Br, axt, axu, axv, Bs, Bt int32
	var Bu, axw, axx, gw, Bv, axy, Bw, kA, Bx, axz, axA, axB, kB, By, Bz, BA int32
	var BB, BC, axC, axD, gx, BD, axE, BE, kC, axF, axG, axH, kD, BF, BG, BH int32
	var BI, BJ, axI, axJ, gy, BK, axK, axL, kE, BL, axM, axN, axO, kF, BM, BN int32
	var BO, BP, BQ, axP, axQ, gz, BR, axR, BS, kG, axS, axT, axU, kH, BT, BU int32
	var BV, BW, BX, axV, axW, gA, BY, axX, BZ, kI, axY, axZ, ax0, kJ, B0, B1 int32
	var B2, B3, v1, ax1, ax2, ax3, ax4, ax5, ax6, kK, kL, B4, B5, v2, B6, ax7 int32
	var ax8, ax9, B7, B8, aya, ayb, gB, ayc, ayd, kM, kN, B9, Ca, Cb, Cc, Cd int32
	var Ce, aye, ayf, ayg, Cf, Cg, ayh, ayi, kO, v3, Ch, ayj, ayk, ayl, Ci, Cj int32
	var aym, ayn, gC, ayo, ayp, kP, kQ, Ck, Cl, Cm, Cn, v4, Co, ayq, ayr, ays int32
	var Cp, Cq, ayt, ayu, gD, ayv, ayw, kR, kS, Cr, Cs, Ct, Cu, v5, Cv, ayx int32
	var ayy, ayz, Cw, Cx, ayA, ayB, gE, ayC, ayD, kT, kU, Cy, Cz, CA, CB, v6 int32
	var CC, ayE, ayF, ayG, CD, CE, ayH, ayI, gF, ayJ, ayK, kV, gG, CF, CG, CH int32
	var CI, ayL, ayM, kW, kX, CJ, CK, CL, CM, v7, CN, ayN, ayO, ayP, CO, CP int32
	var ayQ, ayR, gH, ayS, ayT, kY, kZ, CQ, CR, CS, CT, v8, CU, ayU, ayV, ayW int32
	var CV, CW, ayX, ayY, gI, ayZ, ay0, k0, k1, CX, CY, CZ, C0, v9, C1, ay1 int32
	var ay2, ay3, C2, C3, ay4, ay5, gJ, ay6, ay7, k2, k3, C4, C5, C6, C7, wa int32
	var C8, ay8, ay9, aza, C9, Da, azb, azc, gK, azd, aze, k4, k5, Db, Dc, Dd int32
	var De, Df, Dg, azf, azg, azh, Dh, Di, Dj, fm, azi, azj, azk, Dk, azl, azm int32
	var azn, wb, Dl, azo, azp, azq, Dm, Dn, azr, azs, gL, azt, azu, k6, k7, Do int32
	var Dp, Dq, Dr, Ds, Dt, azv, azw, azx, Du, Dv, Dw, nI, azy, azz, azA, azB int32
	var gM, azC, Dx, azD, azE, azF, Dy, Dz, DA, nJ, azG, azH, azI, azJ, gN, azK int32
	var DB, azL, azM, azN, DC, DD, DE, nK, azO, azP, azQ, azR, gO, azS, DF, azT int32
	var azU, azV, DG, DH, azW, azX, fn, azY, DI, azZ, DJ, az0, az1, eo, DK, DL int32
	var az2, az3, fo, az4, DM, az5, DN, az6, az7, e4, DO, DP, az8, az9, fp, aAa int32
	var DQ, aAb, DR, aAc, aAd, gP, DS, DT, nL, DU, DV, DW, DX, aAe, aAf, k8 int32
	var DY, DZ, D0, D1, wc, D2, aAg, aAh, aAi, D3, D4, aAj, bi, D5, af, nM int32
	var D6, D7, D8, aq, D9, Ea, Eb, aAk, o, Ec, aAl, aAm, wd, Ed, Ee, we int32
	var Ef, aF, aAn, aAo, aAp, Eg, aAq, aAr, aAs, aAt, Eh, Ei, aAu, aAv, aAw, Ej int32
	var aAx, aAy, aAz, aAA, Ek, El, aAB, aAC, aAD, Em, aAE, aAF, aAG, aAH, En, Eo int32
	var nN, aAI, aAJ, aAK, aAL, e5, aAM, aAN, aAO, aAP, aAQ, Ep, aAR, aAS, Eq, wf int32
	var Er, Es, nO, aAT, aAU, aAV, aAW, fq, aAX, aAY, aAZ, aA0, Et, aA1, aA2, Eu int32
	var wg, Ev, Ew, nP, aA3, aA4, aA5, aA6, e6, aA7, aA8, aA9, aBa, aBb, Ex, aBc int32
	var aBd, Ey, wh, Ez, EA, nQ, EB, aBe, aBf, aBg, aBh, k9, aBi, aBj, aBk, gQ int32
	var EC, ED, aBl, aBm, aBn, EE, aBo, aBp, EF, wi, EG, EH, nR, EI, aBq, aBr int32
	var aBs, aBt, la, aBu, aBv, aBw, gR, EJ, EK, aBx, aBy, aBz, EL, aBA, aBB, EM int32
	var wj, EN, EO, nS, aBC, aBD, aBE, aBF, fr, aBG, aBH, aBI, aBJ, EP, aBK, aBL int32
	var EQ, wk, ER, ES, aBM, aBN, aBO, ET, aBP, aBQ, aBR, aBS, EU, EV, nT, EW int32
	var aBT, aBU, aBV, aBW, lb, aBX, aBY, aBZ, gS, EX, EY, aB0, aB1, aB2, EZ, aB3 int32
	var aB4, E0, wl, E1, E2, nU, aB5, aB6, aB7, aB8, fs, aB9, aCa, aCb, aCc, E3 int32
	var aCd, aCe, E4, wm, E5, E6, nV, aCf, aCg, aCh, aCi, ft, aCj, aCk, aCl, aCm int32
	var E7, aCn, aCo, E8, wn, E9, Fa, nW, aCp, aCq, aCr, aCs, e7, aCt, aCu, wo int32
	var Fb, aCv, aCw, aCx, Fc, aCy, aCz, Fd, wp, Fe, Ff, nX, aCA, aCB, aCC, aCD int32
	var e8, aCE, aCF, wq, Fg, aCG, aCH, aCI, Fh, aCJ, aCK, Fi, wr, Fj, Fk, nY int32
	var aCL, aCM, aCN, aCO, e9, aCP, aCQ, ws, Fl, aCR, aCS, aCT, Fm, aCU, aCV, Fn int32
	var wt, Fo, Fp, aCW, aCX, fu, aCY, Fq, Fr, Fs, aCZ, aC0, aC1, Ft, Fu, Fv int32
	var Fw, Fx, Fy, Fz, FA, FB, aC2, aC3, lc, bj, FC, FD, FE, FF, bk, FG int32
	var FH, nZ, c0, FI, FJ, aC4, FK, aM, aC5, aC6, FL, FM, wu, n0, aC7, aC8 int32
	var aC9, aDa, ld, aDb, FN, aDc, aDd, gT, FO, FP, aDe, aDf, aDg, FQ, aDh, aDi int32
	var FR, so, FS, FT, wv, n1, aDj, aDk, aDl, aDm, le, aDn, FU, aDo, aDp, gU int32
	var FV, FW, aDq, aDr, aDs, FX, aDt, aDu, FY, sp, FZ, F0, aDv, aDw, gV, aDx int32
	var F1, aDy, aDz, aDA, sq, F2, F3, F4, F5, F6, F7, F8, F9, aDB, aDC, lf int32
	var ww, Ga, bY, Gb, Gc, Gd, c1, Ge, Gf, ep, sr, Gg, Gh, aDD, Gi, dw int32
	var aDE, aDF, Gj, Gk, aDG, aDH, Gl, Gm, Gn, aDI, aDJ, Go, wx, aDK, aDL, gW int32
	var aDM, Gp, aDN, aDO, aDP, ss, Gq, Gr, Gs, Gt, Gu, Gv, Gw, Gx, aDQ, aDR int32
	var lg, bZ, Gy, Gz, GA, st, c2, GB, GC, eq, GD, GE, aDS, GF, dx, aDT int32
	var aDU, GG, GH, aDV, aDW, GI, GJ, GK, aDX, aDY, GL, wy, aDZ, aD0, gX, aD1 int32
	var GM, GN, aD2, aD3, aD4, GO, GP, GQ, GR, GS, GT, GU, GV, aD5, aD6, lh int32
	var bl, GW, GX, GY, GZ, c3, G2, G4, Ha, er, Hb, Hc, aD7, Hd, dy, He int32
	var aD8, aD9, Hf, Hg, aEa, aEb, Hh, Hi, Hj, aEc, aEd, Hk, wz, Hl, aEe, aEf int32
	var gY, aEg, Hm, aEh, aEi, aEj, Hn, Ho, Hp, Hq, Hr, Hs, Ht, Hu, Hv, aEk int32
	var aEl, li, bm, Hw, Hx, Hy, Hz, c4, HA, HB, n2, es, HC, HD, aEm, HE int32
	var dz, aEn, aEo, HF, HG, aEp, aEq, HH, HI, HJ, aEr, aEs, HK, wA, aEt, aEu int32
	var gZ, aEv, HL, aEw, aEx, aEy, su, HM, HN, HO, HP, HQ, HR, HS, HT, aEz int32
	var aEA, lj, wB, HU, b0, HV, HW, HX, c5, HY, HZ, et, sv, H0, H1, aEB int32
	var H2, dA, aEC, aED, H3, H4, aEE, aEF, H5, H6, H7, aEG, aEH, H8, wC, aEI int32
	var aEJ, g0, aEK, H9, aEL, aEM, aEN, sw, Ia, Ib, Ic, Id, Ie, If, Ig, Ih int32
	var aEO, aEP, lk, b1, Ii, Ij, Ik, sx, cM, Il, Im, d3, In, Io, aEQ, Ip int32
	var bn, aER, aES, Iq, Ir, aET, aEU, Is, It, Iu, aEV, aEW, Iv, Iw, aEX, aEY int32
	var aEZ, Ix, aE0, aE1, aE2, aE3, Iy, wD, aE4, aE5, g1, aE6, Iz, IA, aE7, aE8 int32
	var aE9, IB, IC, ID, IE, IF, IG, IH, II, aFa, aFb, ll, bo, IJ, IK, IL int32
	var IM, bp, IN, IO, IP, c6, IQ, IR, aFc, IS, ah, IT, aFd, aFe, IU, IV int32
	var aFf, aFg, IW, IX, IY, aFh, aFi, IZ, I0, aFj, aFk, aFl, I1, aFm, aFn, aFo int32
	var aFp, I2, I3, aFq, aFr, aFs, I4, aFt, aFu, aFv, aFw, I5, I6, aFx, aFy, aFz int32
	var I7, aFA, aFB, aFC, aFD, I8, wE, I9, aFE, aFF, g2, aFG, Ja, aFH, aFI, aFJ int32
	var Jb, Jc, Jd, Je, Jf, Jg, Jh, Ji, Jj, aFK, aFL, lm, bq, Jk, Jl, Jm int32
	var Jn, aG, Jo, Jp, n3, br, Jq, Jr, aFM, Js, ac, aFN, aFO, Jt, Ju, aFP int32
	var aFQ, Jv, Jw, Jx, aFR, aFS, Jy, Jz, wF, n4, aFT, aFU, aFV, aFW, ln, aFX int32
	var JA, aFY, aFZ, g3, JB, JC, aF0, aF1, aF2, JD, aF3, aF4, JE, sy, JF, JG int32
	var wG, n5, aF5, aF6, aF7, aF8, lo, aF9, JH, aGa, aGb, g4, JI, JJ, aGc, aGd int32
	var aGe, JK, aGf, aGg, JL, sz, JM, JN, wH, n6, aGh, aGi, aGj, aGk, lp, aGl int32
	var JO, aGm, aGn, g5, JP, JQ, aGo, aGp, aGq, JR, aGr, aGs, JS, sA, JT, JU int32
	var aGt, aGu, g6, aGv, JV, aGw, aGx, aGy, sB, JW, JX, JY, JZ, J0, J1, J2 int32
	var J3, aGz, aGA, lq, wI, J4, b2, J5, J6, J7, a1, J8, J9, cN, sC, Ka int32
	var Kb, aGB, Kc, ar, aGC, aGD, Kd, Ke, aGE, aGF, Kf, Kg, Kh, aGG, aGH, Ki int32
	var Kj, Kk, n7, aGI, aGJ, aGK, aGL, fv, aGM, aGN, aGO, aGP, Kl, aGQ, aGR, Km int32
	var sD, Kn, Ko, wJ, n8, aGS, aGT, aGU, aGV, lr, aGW, Kp, aGX, aGY, g7, Kq int32
	var Kr, aGZ, aG0, aG1, Ks, aG2, aG3, Kt, sE, Ku, Kv, aG4, aG5, g8, aG6, Kw int32
	var aG7, aG8, aG9, sF, Kx, Ky, Kz, KA, KB, KC, KD, KE, aHa, aHb, ls, b3 int32
	var KF, KG, KH, sG, az, KI, KJ, aN, KK, KL, aHc, KM, R, aHd, aHe, KN int32
	var KO, aHf, aHg, KP, KQ, KR, aHh, aHi, KS, KT, KU, n9, aHj, aHk, aHl, aHm int32
	var fw, aHn, aHo, aHp, aHq, KV, aHr, aHs, KW, KX, KY, KZ, K0, oa, aHt, aHu int32
	var aHv, aHw, fx, aHx, aHy, aHz, aHA, K1, aHB, aHC, K2, K3, K4, K5, ob, K6 int32
	var aHD, aHE, aHF, aHG, lt, aHH, aHI, aHJ, g9, K7, K8, aHK, aHL, aHM, K9, aHN int32
	var aHO, La, Lb, Lc, Ld, oc, Le, aHP, aHQ, aHR, aHS, lu, aHT, aHU, aHV, ha int32
	var Lf, Lg, aHW, aHX, aHY, Lh, aHZ, aH0, Li, Lj, Lk, Ll, aH1, aH2, hb, aH3 int32
	var Lm, Ln, aH4, aH5, aH6, Lo, Lp, Lq, Lr, Ls, Lt, Lu, Lv, aH7, aH8, lv int32
	var bs, Lw, Lx, Ly, Lz, as, LA, LB, LC, aH, LD, LE, aH9, LF, T, LG int32
	var aIa, aIb, LH, LI, aIc, aId, LJ, LK, LL, aIe, aIf, LM, LN, wK, od, LO int32
	var aIg, aIh, aIi, aIj, lw, aIk, aIl, aIm, hc, LP, LQ, aIn, aIo, aIp, LR, aIq int32
	var aIr, LS, LT, LU, LV, wL, oe, LW, aIs, aIt, aIu, aIv, lx, aIw, aIx, aIy int32
	var hd, LX, LY, aIz, aIA, aIB, LZ, aIC, aID, L0, L3, L5, L7, wM, of, Ma int32
	var aIE, aIF, aIG, aIH, ly, aII, aIJ, aIK, he, Mb, Mc, aIL, aIM, aIN, Md, aIO int32
	var aIP, Me, Mf, Mg, Mh, Mi, aIQ, aIR, hf, aIS, Mj, aIT, aIU, aIV, Mk, Ml int32
	var Mm, Mn, Mo, Mp, Mq, Mr, Ms, aIW, aIX, lz, bt, Mt, Mu, Mv, Mw, aI int32
	var Mx, My, og, bu, Mz, MA, aIY, MB, ad, aIZ, aI0, MC, MD, aI1, aI2, ME int32
	var MF, MG, aI3, aI4, MH, MI, wN, oh, aI5, aI6, aI7, aI8, lA, aI9, MJ, aJa int32
	var aJb, hg, MK, ML, aJc, aJd, aJe, MM, aJf, aJg, MN, sH, MO, MP, wO, oi int32
	var aJh, aJi, aJj, aJk, lB, aJl, MQ, aJm, aJn, hh, MR, MS, aJo, aJp, aJq, MT int32
	var aJr, aJs, MU, sI, MV, MW, wP, oj, aJt, aJu, aJv, aJw, lC, aJx, MX, aJy int32
	var aJz, hi, MY, MZ, aJA, aJB, aJC, M0, aJD, aJE, M1, sJ, M2, M3, aJF, aJG int32
	var hj, aJH, M4, aJI, aJJ, aJK, sK, M5, M6, M7, M8, M9, Na, Nb, Nc, aJL int32
	var aJM, lD, wQ, Nd, b4, Ne, Nf, Ng, a2, Nh, Ni, cO, sL, Nj, Nk, aJN int32
	var Nl, at, aJO, aJP, Nm, Nn, aJQ, aJR, No, Np, Nq, aJS, aJT, Nr, Ns, wR int32
	var ok, aJU, aJV, aJW, aJX, lE, aJY, Nt, aJZ, aJ0, hk, Nu, Nv, aJ1, aJ2, aJ3 int32
	var Nw, aJ4, aJ5, Nx, sM, Ny, Nz, wS, ol, aJ6, aJ7, aJ8, aJ9, lF, aKa, NA int32
	var aKb, aKc, hl, NB, NC, aKd, aKe, aKf, ND, aKg, aKh, NE, sN, NF, NG, aKi int32
	var aKj, hm, aKk, NH, aKl, aKm, aKn, sO, NI, NJ, NK, NL, NM, NN, NO, NP int32
	var aKo, aKp, lG, b5, NQ, NR, NS, sP, a3, NT, NU, cP, NV, NW, aKq, NX int32
	var au, aKr, aKs, NY, NZ, aKt, aKu, N0, N1, N2, aKv, aKw, N3, N4, om, N5 int32
	var aKx, aKy, aKz, aKA, lH, aKB, aKC, aKD, hn, N6, N7, aKE, aKF, aKG, N8, aKH int32
	var aKI, N9, Oa, Ob, Oc, on, Od, aKJ, aKK, aKL, aKM, lI, aKN, aKO, aKP, ho int32
	var Oe, Of, aKQ, aKR, aKS, Og, aKT, aKU, Oh, Oi, Oj, Ok, aKV, aKW, hp, aKX int32
	var Ol, Om, aKY, aKZ, aK0, On, Oo, Op, Oq, Or, Os, Ot, Ou, aK1, aK2, lJ int32
	var bv, Ov, Ow, Ox, Oy, av, Oz, OA, OB, aJ, OC, OD, aK3, OE, U, OF int32
	var aK4, aK5, OG, OH, aK6, aK7, OI, OJ, OK, aK8, aK9, OL, OM, wT, oo, ON int32
	var aLa, aLb, aLc, aLd, lK, aLe, aLf, aLg, hq, OO, OP, aLh, aLi, aLj, OQ, aLk int32
	var aLl, OR, OS, OT, OU, wU, op, OV, aLm, aLn, aLo, aLp, lL, aLq, aLr, aLs int32
	var hr, OW, OX, aLt, aLu, aLv, OY, aLw, aLx, OZ, O0, O1, O2, wV, oq, O3 int32
	var aLy, aLz, aLA, aLB, lM, aLC, aLD, aLE, hs, O4, O5, aLF, aLG, aLH, O6, aLI int32
	var aLJ, O7, O8, O9, Pa, Pb, aLK, aLL, ht, aLM, Pc, aLN, aLO, aLP, Pd, Pe int32
	var Pf, Pg, Ph, Pi, Pj, Pk, Pl, aLQ, aLR, lN, bw, Pm, Pn, Po, Pp, aj int32
	var Pq, Pr, or, aB, Ps, Pt, aLS, Pu, F, aLT, aLU, Pv, Pw, aLV, aLW, Px int32
	var Py, Pz, aLX, aLY, PA, PB, wW, os, aLZ, aL0, aL1, aL2, lO, aL3, PC, aL4 int32
	var aL5, hu, PD, PE, aL6, aL7, aL8, PF, aL9, aMa, PG, sQ, PH, PI, wX, ot int32
	var aMb, aMc, aMd, aMe, lP, aMf, PJ, aMg, aMh, hv, PK, PL, aMi, aMj, aMk, PM int32
	var aMl, aMm, PN, sR, PO, PP, wY, ou, aMn, aMo, aMp, aMq, lQ, aMr, PQ, aMs int32
	var aMt, hw, PR, PS, aMu, aMv, aMw, PT, aMx, aMy, PU, sS, PV, PW, wZ, ov int32
	var aMz, aMA, aMB, aMC, lR, aMD, PX, aME, aMF, hx, PY, PZ, aMG, aMH, aMI, P0 int32
	var aMJ, aMK, P1, sT, P2, P3, w0, ow, aML, aMM, aMN, aMO, lS, aMP, P4, aMQ int32
	var aMR, hy, P5, P6, aMS, aMT, aMU, P7, aMV, aMW, P8, sU, P9, Qa, aMX, aMY int32
	var hz, aMZ, Qb, aM0, aM1, aM2, sV, Qc, Qd, Qe, Qf, Qg, Qh, Qi, Qj, aM3 int32
	var aM4, lT, w1, Qk, b6, Ql, Qm, Qn, aw, Qo, Qp, aK, sW, Qq, Qr, aM5 int32
	var Qs, G, aM6, aM7, Qt, Qu, aM8, aM9, Qv, Qw, Qx, aNa, aNb, Qy, Qz, aNc int32
	var aNd, aNe, QA, aNf, aNg, aNh, aNi, QB, QC, w2, ox, aNj, aNk, aNl, aNm, lU int32
	var aNn, QD, aNo, aNp, hA, QE, QF, aNq, aNr, aNs, QG, aNt, aNu, QH, sX, QI int32
	var QJ, w3, oy, aNv, aNw, aNx, aNy, lV, aNz, QK, aNA, aNB, hB, QL, QM, aNC int32
	var aND, aNE, QN, aNF, aNG, QO, sY, QP, QQ, w4, oz, aNH, aNI, aNJ, aNK, lW int32
	var aNL, QR, aNM, aNN, hC, QS, QT, aNO, aNP, aNQ, QU, aNR, aNS, QV, sZ, QW int32
	var QX, w5, oA, aNT, aNU, aNV, aNW, lX, aNX, QY, aNY, aNZ, hD, QZ, Q0, aN0 int32
	var aN1, aN2, Q1, aN3, aN4, Q2, s0, Q3, Q4, aN5, aN6, hE, aN7, Q5, aN8, aN9 int32
	var aOa, s1, Q6, Q7, Q8, Q9, Ra, Rb, Rc, Rd, aOb, aOc, lY, b7, Re, Rf int32
	var Rg, s2, b8, Rh, Ri, dB, Rj, Rk, aOd, Rl, a4, aOe, aOf, Rm, Rn, aOg int32
	var aOh, Ro, Rp, Rq, aOi, aOj, Rr, Rs, oB, Rt, aOk, aOl, aOm, aOn, lZ, aOo int32
	var aOp, aOq, hF, Ru, Rv, aOr, aOs, aOt, Rw, aOu, aOv, Rx, Ry, Rz, RA, aOw int32
	var aOx, hG, aOy, RB, RC, aOz, aOA, aOB, RD, RE, RF, RG, RH, RI, RJ, RK int32
	var aOC, aOD, l1, bx, RL, RM, RN, RO, W, RP, RQ, RR, ag, RS, RT, aOE int32
	var RU, x, RV, aOF, aOG, RW, RX, aOH, aOI, RY, RZ, R0, aOJ, aOK, R1, R2 int32
	var w6, oC, R3, aOL, aOM, aON, aOO, l2, aOP, aOQ, aOR, hH, R4, R5, aOS, aOT int32
	var aOU, R6, aOV, aOW, R7, R8, R9, Sa, w7, oD, Sb, aOX, aOY, aOZ, aO0, l3 int32
	var aO1, aO2, aO3, hI, Sc, Sd, aO4, aO5, aO6, Se, aO7, aO8, Sf, Sg, Sh, Si int32
	var w8, oE, Sj, aO9, aPa, aPb, aPc, l4, aPd, aPe, aPf, hJ, Sk, Sl, aPg, aPh int32
	var aPi, Sm, aPj, aPk, Sn, So, Sp, Sq, w9, oF, Sr, aPl, aPm, aPn, aPo, l5 int32
	var aPp, aPq, aPr, hK, Ss, St, aPs, aPt, aPu, Su, aPv, aPw, Sv, Sw, Sx, Sy int32
	var xa, oG, Sz, aPx, aPy, aPz, aPA, l6, aPB, aPC, aPD, hL, SA, SB, aPE, aPF int32
	var aPG, SC, aPH, aPI, SD, SE, SF, SG, SH, aPJ, aPK, hM, aPL, SI, aPM, aPN int32
	var aPO, SJ, SK, SL, SM, SN, SO, SP, SQ, SR, aPP, aPQ, l7, by, SS, ST int32
	var SU, SV, aO, SW, SX, oH, b9, SY, SZ, aPR, S0, K, aPS, aPT, S1, S2 int32
	var aPU, aPV, S3, S4, S5, aPW, aPX, S6, S7, xb, oI, aPY, aPZ, aP0, aP1, l8 int32
	var aP2, S8, aP3, aP4, hN, S9, Ta, aP5, aP6, aP7, Tb, aP8, aP9, Tc, s3, Td int32
	var Te, aQa, aQb, Tf, aQc, aQd, Tg, Th, c7, aQe, aQf, aQg, Ti, aQh, aQi, Tj int32
	var aQj, aQk, aQl, Tk, aQm, aQn, Tl, aQo, aQp, aQq, Tm, aQr, aQs, Tn, aQt, aQu int32
	var aQv, To, aQw, aQx, Tp, Tq, Tr, aQy, aQz, hO, aQA, Ts, aQB, aQC, aQD, s4 int32
	var Tt, Tu, Tv, Tw, Tx, Ty, Tz, TA, aQE, aQF, l9, TB, ca, TC, TD, TE int32
	var a5, TF, TG, cQ, oJ, TH, TI, aQG, TJ, ax, aQH, aQI, TK, TL, eu, xc int32
	var aQJ, aQK, TM, TN, TO, aQL, aQM, TP, TQ, aQN, aQO, aQP, TR, aQQ, aQR, aQS int32
	var aQT, TS, TT, oK, TU, aQU, aQV, aQW, aQX, hP, aQY, aQZ, aQ0, aQ1, hQ, TV int32
	var TW, aQ2, aQ3, aQ4, TX, aQ5, aQ6, TY, TZ, T1, aQ7, aQ8, fy, aQ9, T2, T3 int32
	var T4, T5, aRa, aRb, aRc, T6, T7, T8, T9, Ua, Ub, Uc, Ud, aRd, aRe, ma int32
	var cb, Ue, Uf, Ug, s5, c8, Uh, Ui, ev, xd, Uj, Uk, aRf, dC, Ul, aRg int32
	var aRh, Um, Un, aRi, aRj, Uo, Up, Uq, aRk, aRl, Ur, xe, aRm, aRn, hR, aRo int32
	var Us, Ut, aRp, aRq, aRr, Uu, Uv, Uw, Ux, Uy, Uz, UA, UB, aRs, aRt, mb int32
	var bz, UC, UD, UE, UF, c9, UG, UH, ew, UI, UJ, UK, aRu, cc, UL, aRv int32
	var aRw, UM, UN, aRx, aRy, UO, UP, UQ, aRz, aRA, UR, US, aRB, aRC, aRD, UT int32
	var aRE, aRF, aRG, aRH, UU, xf, aRI, aRJ, hS, aRK, UV, UW, aRL, aRM, aRN, UX int32
	var UY, UZ, U0, U1, U2, U3, U4, aRO, aRP, mc, cd, xg, U5, U6, U7, cR int32
	var U8, U9, oL, d4, xh, Va, Vb, Vc, aRQ, bA, Vd, aRR, aRS, Ve, Vf, aRT int32
	var aRU, Vg, Vh, Vi, aRV, aRW, Vj, Vk, aRX, aRY, aRZ, Vl, aR0, aR1, aR2, aR3 int32
	var Vm, xi, aR4, aR5, hT, aR6, Vn, Vo, aR7, aR8, aR9, xj, Vp, Vq, Vr, Vs int32
	var Vt, Vu, Vv, Vw, aSa, aSb, md, Vx, bB, Vy, Vz, VA, ay, oM, VB, VC int32
	var aL, VD, s6, VE, VF, aSc, H, VG, VH, aSd, aSe, VI, VJ, aSf, aSg, VK int32
	var VL, VM, aSh, aSi, VN, VO, aSj, aSk, aSl, VP, aSm, aSn, aSo, aSp, VQ, VR int32
	var xk, oN, aSq, aSr, aSs, aSt, me, aSu, VS, aSv, aSw, hU, VT, VU, aSx, aSy int32
	var aSz, VV, aSA, aSB, VW, VX, VY, VZ, xl, oO, aSC, aSD, aSE, aSF, mf, aSG int32
	var V0, aSH, aSI, hV, V1, V2, aSJ, aSK, aSL, V3, aSM, aSN, V4, V5, V6, V7 int32
	var xm, oP, aSO, aSP, aSQ, aSR, mg, aSS, V8, aST, aSU, hW, V9, Wa, aSV, aSW int32
	var aSX, Wb, aSY, aSZ, Wc, Wd, We, Wf, xn, oQ, aS0, aS1, aS2, aS3, mh, aS4 int32
	var Wg, aS5, aS6, hX, Wh, Wi, aS7, aS8, aS9, Wj, aTa, aTb, Wk, Wl, Wm, Wn int32
	var aTc, aTd, hY, aTe, Wo, aTf, aTg, aTh, Wp, Wq, Wr, Ws, Wt, Wu, Wv, Ww int32
	var Wx, aTi, aTj, mi, ce, Wy, Wz, WA, s7, dD, WB, WC, eP, xo, WD, WE int32
	var aTk, cS, aTl, aTm, WF, WG, WH, aTn, aTo, WI, WJ, WK, aTp, aTq, WL, WM int32
	var aTr, aTs, aTt, WN, aTu, aTv, aTw, aTx, WO, xp, aTy, aTz, hZ, aTA, WP, WQ int32
	var aTB, aTC, aTD, WR, WS, WT, WU, WV, WW, WX, WY, aTE, aTF, mj, bC, WZ int32
	var W0, W1, W2, cf, W3, W4, dE, W5, W6, W7, aTG, ak, W8, aTH, aTI, W9 int32
	var Xa, Xb, xq, d5, aTJ, aTK, Xc, Xd, Xe, aTL, aTM, Xf, Xg, aTN, aTO, aTP int32
	var Xh, aTQ, aTR, aTS, aTT, Xi, Xj, xr, oR, aTU, aTV, aTW, aTX, mk, aTY, Xk int32
	var aTZ, aT0, h0, Xl, Xm, aT1, aT2, aT3, Xn, aT4, aT5, Xo, xs, Xp, Xq, xt int32
	var oS, aT6, aT7, aT8, aT9, h1, aUa, aUb, Xr, aUc, aUd, h2, Xs, Xt, aUe, aUf int32
	var aUg, Xu, aUh, aUi, Xv, xu, Xw, Xx, aUj, aUk, fz, aUl, Xy, Xz, XA, aUm int32
	var aUn, aUo, s8, XB, XC, XD, XE, XF, XG, XH, XI, aUp, aUq, ml, cg, xv int32
	var XJ, XK, XL, ch, XM, XN, oT, dF, XO, XP, aUr, al, XQ, aUs, aUt, XR int32
	var XS, aUu, aUv, XT, XU, XV, aUw, aUx, XW, XX, aUy, aUz, aUA, XY, aUB, aUC int32
	var aUD, aUE, XZ, X0, xw, oU, aUF, aUG, aUH, aUI, mm, aUJ, X1, aUK, aUL, h3 int32
	var X2, X3, aUM, aUN, aUO, X4, aUP, aUQ, X5, s9, X6, X7, xx, oV, aUR, aUS int32
	var aUT, aUU, mn, aUV, X8, aUW, aUX, h4, X9, Ya, aUY, aUZ, aU0, Yb, aU1, aU2 int32
	var Yc, ta, Yd, Ye, aU3, aU4, h5, aU5, Yf, aU6, aU7, aU8, tb, Yg, Yh, Yi int32
	var Yj, Yk, Yl, Ym, Yn, aU9, aVa, mo, Yo, bD, Yp, Yq, Yr, bE, oW, Ys int32
	var Yt, da, oX, oY, Yu, Yv, aVb, ai, aVc, aVd, Yw, Yx, Yy, Yz, eQ, aVe int32
	var aVf, YA, YB, YC, aVg, aVh, YD, YE, aVi, aVj, aVk, YF, aVl, aVm, aVn, aVo int32
	var YG, YH, oZ, YI, aVp, aVq, aVr, aVs, h6, aVt, aVu, aVv, aVw, h7, YJ, YK int32
	var aVx, aVy, aVz, YL, aVA, aVB, YM, YN, YO, o0, YP, aVC, aVD, aVE, aVF, mp int32
	var aVG, aVH, aVI, h8, YQ, YR, aVJ, aVK, aVL, YS, aVM, aVN, YT, YU, YV, aVO int32
	var aVP, fA, aVQ, YW, YX, YY, aVR, aVS, aVT, YZ, Y0, Y1, Y2, Y3, Y4, Y5 int32
	var Y6, Y7, aVU, aVV, mq, ci, Y8, Y9, Za, tc, cj, Zb, Zc, dG, Zd, Ze int32
	var aVW, Zf, aC, aVX, aVY, Zg, Zh, aVZ, aV0, Zi, Zj, Zk, aV1, aV2, Zl, Zm int32
	var aV3, aV4, aV5, Zn, aV6, aV7, aV8, aV9, Zo, Zp, aWa, aWb, aWc, Zq, aWd, aWe int32
	var aWf, aWg, Zr, xy, aWh, aWi, h9, aWj, Zs, Zt, aWk, aWl, aWm, Zu, Zv, Zw int32
	var Zx, Zy, Zz, ZA, ZB, aWn, aWo, mr, ck, ZC, ZD, ZE, xz, aD, ZF, ZG int32
	var a6, ZH, ZI, aWp, ZJ, I, ZK, aWq, aWr, ZL, ZM, aWs, aWt, ZN, ZO, ZP int32
	var aWu, aWv, ZQ, ZR, aWw, aWx, aWy, ZS, aWz, aWA, aWB, aWC, ZT, ZU, aWD, aWE int32
	var aWF, ZV, aWG, aWH, aWI, aWJ, ZW, ZX, aWK, aWL, ZY, ZZ, Z0, aWM, aWN, Z1 int32
	var Z2, xA, o1, aWO, aWP, aWQ, aWR, ms, aWS, Z3, aWT, aWU, ia, Z4, Z5, aWV int32
	var aWW, aWX, Z6, aWY, aWZ, Z7, td, Z8, Z9, xB, o2, aW0, aW1, aW2, aW3, mt int32
	var aW4, aaa, aW5, aW6, ib, aab, aac, aW7, aW8, aW9, aad, aXa, aXb, aae, te, aaf int32
	var aag, aah, aXc, aXd, ic, aXe, aai, aXf, aXg, aXh, tf, aaj, aak, aal, aam, aan int32
	var aao, aap, aaq, aXi, aXj, mu, cl, aar, aas, aat, db, aau, aav, o3, ex, aaw int32
	var aax, aXk, aay, dH, aXl, aXm, aaz, aaA, aXn, aXo, aaB, aaC, aaD, aXp, aXq, aaE int32
	var xC, aXr, aXs, id, aXt, aaF, aXu, aXv, aXw, tg, aaG, aaH, aaI, aaJ, aaK, aaL int32
	var aaM, aaN, aXx, aXy, mv, aaO, cm, aaP, aaQ, aaR, cn, aaS, aaT, dI, th, aaU int32
	var aaV, aXz, aaW, a7, aXA, aXB, aaX, aaY, aXC, aXD, aaZ, aa0, aa1, aXE, aXF, aa2 int32
	var aa3, o4, aa4, aXG, aXH, aXI, aXJ, mw, aXK, aXL, aXM, ie, aa5, aa6, aXN, aXO int32
	var aXP, aa7, aXQ, aXR, aa8, aa9, aba, abb, aXS, aXT, ig, aXU, abc, aXV, aXW, aXX int32
	var abd, abe, abf, abg, abh, abi, abj, abk, abl, aXY, aXZ, mx, co, abm, abn, abo int32
	var ti, cT, abp, abq, d6, abr, abs, aX0, abt, bF, aX1, aX2, abu, abv, aX3, aX4 int32
	var abw, abx, aby, aX5, aX6, abz, abA, aX7, aX8, aX9, abB, aYa, aYb, aYc, aYd, abC int32
	var xD, aYe, aYf, ih, aYg, abD, abE, aYh, aYi, aYj, abF, abG, abH, abI, abJ, abK int32
	var abL, abM, aYk, aYl, my, cp, abN, abO, abP, xE, cq, abQ, abR, dJ, abS, abT int32
	var aYm, abU, a8, abV, aYn, aYo, abW, abX, aYp, aYq, abY, abZ, ab0, aYr, aYs, ab1 int32
	var ab2, xF, o5, aYt, aYu, aYv, aYw, mz, aYx, ab3, aYy, aYz, ii, ab4, ab5, aYA int32
	var aYB, aYC, ab6, aYD, aYE, ab7, tj, ab8, ab9, aca, aYF, aYG, ij, aYH, acb, aYI int32
	var aYJ, aYK, tk, acc, acd, ace, acf, acg, ach, aci, acj, aYL, aYM, mA, cr, ack int32
	var acl, acm, aP, acn, aco, o6, cs, acp, acq, aYN, acr, ae, aYO, aYP, acs, act int32
	var aYQ, aYR, acu, acv, acw, aYS, aYT, acx, acy, aYU, aYV, aYW, acz, aYX, aYY, aYZ int32
	var aY0, acA, acB, xG, o7, aY1, aY2, aY3, aY4, mB, aY5, acC, aY6, aY7, ik, acD int32
	var acE, aY8, aY9, aZa, acF, aZb, aZc, acG, tl, acH, acI, acJ, o8, aZd, aZe, aZf int32
	var aZg, fB, aZh, aZi, aZj, aZk, acK, aZl, aZm, acL, tm, acM, acN, aZn, aZo, il int32
	var aZp, acO, aZq, aZr, aZs, tn, acP, acQ, acR, acS, acT, acU, acV, acW, aZt, aZu int32
	var mC, acX, ct, acY, acZ, ac0, cu, ac1, ac2, dK, to, ac3, ac4, aZv, ac5, a9 int32
	var aZw, aZx, ac6, ac7, aZy, aZz, aZA, ac8, aZB, aZC, aZD, aZE, ac9, ada, o9, adb int32
	var aZF, aZG, aZH, aZI, mD, aZJ, aZK, aZL, im, adc, add, aZM, aZN, aZO, ade, aZP int32
	var aZQ, adf, adg, adh, adi, aZR, aZS, in, aZT, adj, aZU, aZV, aZW, adk, adl, adm int32
	var adn, ado, adp, adq, adr, ads, aZX, aZY, mE, cv, adt, adu, adv, tp, cw, adw int32
	var adx, dL, ady, adz, aZZ, adA, aE, aZ0, aZ1, adB, adC, aZ2, aZ3, adD, adE, adF int32
	var aZ4, aZ5, adG, adH, aZ6, aZ7, adI, adJ, adK, aZ8, aZ9, adL, adM, a0a, a0b, adN int32
	var adO, adP, a0c, a0d, adQ, xH, a0e, a0f, io, a0g, adR, adS, a0h, a0i, a0j, adT int32
	var adU, adV, adW, adX, adY, adZ, ad0, a0k, a0l, mF, cx, ad1, ad2, ad3, xI, cU int32
	var ad4, ad5, d7, ad6, ad7, a0m, ad8, bG, ad9, a0n, a0o, aea, aeb, a0p, a0q, aec int32
	var aed, aee, a0r, a0s, aef, aeg, a0t, a0u, a0v, aeh, a0w, a0x, a0y, a0z, aei, xJ int32
	var a0A, a0B, ip, a0C, aej, a0D, a0E, a0F, tq, aek, ael, aem, aen, aeo, aep, aeq int32
	var aer, a0G, a0H, mG, cy, aes, aet, aeu, cV, aev, aew, pa, d8, aex, aey, a0I int32
	var aez, bH, a0J, a0K, aeA, aeB, a0L, a0M, aeC, aeD, aeE, a0N, a0O, aeF, aeG, a0P int32
	var a0Q, aeH, aeI, aeJ, a0R, a0S, aeK, xK, a0T, a0U, iq, a0V, aeL, a0W, a0X, a0Y int32
	var tr, aeM, aeN, aeO, aeP, aeQ, aeR, aeS, aeT, a0Z, a00, mH, aeU, cz, aeV, aeW int32
	var aeX, dM, aeY, aeZ, eR, ae0, ae1, a01, d9, a02, a03, ae2, ae3, a04, a05, ae4 int32
	var ae5, ae6, a06, a07, ae7, xL, a08, a09, ir, a1a, ae8, a1b, a1c, a1d, ae9, afa int32
	var afb, afc, afd, afe, aff, afg, afh, a1e, a1f, mI, cA, afi, afj, afk, ts, bI int32
	var afl, afm, dc, afn, afo, a1g, afp, aA, a1h, a1i, afq, afr, a1j, a1k, afs, aft int32
	var afu, a1l, a1m, afv, afw, a1n, a1o, a1p, afx, a1q, a1r, a1s, a1t, afy, afz, afA int32
	var pb, a1u, a1v, a1w, a1x, fC, a1y, a1z, a1A, a1B, afB, a1C, a1D, afC, afD, afE int32
	var afF, a1E, a1F, is, a1G, afG, afH, a1H, a1I, a1J, afI, afJ, afK, afL, afM, afN int32
	var afO, afP, a1K, a1L, mJ, cB, afQ, afR, afS, xM, dd, afT, afU, ey, afV, afW int32
	var a1M, afX, dN, afY, a1N, a1O, afZ, af0, a1P, a1Q, af1, af2, af3, a1R, a1S, af4 int32
	var xN, a1T, a1U, it, a1V, af5, a1W, a1X, a1Y, tt, af6, af7, af8, af9, aga, agb int32
	var agc, agd, a1Z, a10, mK, cC, age, agf, agg, de, agh, agi, pc, ez, agj, agk int32
	var a11, agl, dO, a12, a13, agm, agn, a14, a15, ago, agp, agq, a16, a17, agr, xO int32
	var a18, a19, iu, a2a, ags, a2b, a2c, a2d, tu, agt, agu, agv, agw, agx, agy, agz int32
	var agA, a2e, a2f, mL, agB, cD, agC, agD, agE, cE, agF, agG, dP, tv, agH, agI int32
	var a2g, agJ, ba, a2h, a2i, agK, agL, a2j, a2k, agM, agN, agO, a2l, a2m, agP, agQ int32
	var pd, agR, a2n, a2o, a2p, a2q, mM, a2r, a2s, a2t, iv, agS, agT, a2u, a2v, a2w int32
	var agU, a2x, a2y, agV, agW, agX, agY, a2z, a2A, iw, a2B, agZ, a2C, a2D, a2E, ag0 int32
	var ag1, ag2, ag3, ag4, ag5, ag6, ag7, ag8, a2F, a2G, mN, cF, ag9, aha, ahb, tw int32
	var df, ahc, ahd, eA, ahe, ahf, a2H, ahg, dQ, a2I, a2J, ahh, ahi, a2K, a2L, ahj int32
	var ahk, ahl, a2M, a2N, ahm, xP, a2O, a2P, ix, a2Q, ahn, aho, a2R, a2S, a2T, ahp int32
	var ahq, ahr, ahs, aht, ahu, ahv, ahw, a2U, bJ, ahx, J, ahy, ahz, ahA, S, ahB int32
	var ahC, ahD, a2V, p, ahE, a2W, a2X, xQ, ahF, ahG, xR, ahH, V, a2Y, a2Z, a20 int32
	var ahI, a21, a22, a23, a24, ahJ, ahK, a25, a26, a27, ahL, a28, a29, a3a, a3b, ahM int32
	var ahN, a3c, a3d, a3e, ahO, a3f, a3g, a3h, a3i, ahP, xS, pe, a3j, a3k, a3l, a3m int32
	var fD, xT, a3n, a3o, a3p, a3q, a3r, xU, ahQ, ahR, pf, a3s, a3t, a3u, a3v, fa int32
	var a3w, a3x, a3y, a3z, a3A, ahS, a3B, a3C, ahT, xV, ahU, ahV, pg, a3D, a3E, a3F int32
	var a3G, fE, a3H, a3I, a3J, a3K, ahW, a3L, a3M, ahX, xW, ahY, ahZ, ph, ah0, a3N int32
	var a3O, a3P, a3Q, mO, a3R, a3S, a3T, iy, ah1, ah2, a3U, a3V, a3W, ah3, a3X, a3Y int32
	var ah4, xX, ah5, ah6, pi, a3Z, a30, a31, a32, eS, a33, a34, a35, xY, ah7, a36 int32
	var a37, a38, ah8, a39, a4a, ah9, xZ, aia, aib, pj, a4b, a4c, a4d, a4e, fF, a4f int32
	var a4g, a4h, a4i, aic, a4j, a4k, aid, x0, aie, aif, pk, aig, a4l, a4m, a4n, a4o int32
	var mP, a4p, a4q, a4r, iz, aih, aii, a4s, a4t, a4u, aij, a4v, a4w, aik, x1, ail int32
	var aim, pl, a4x, a4y, a4z, a4A, fG, a4B, a4C, a4D, a4E, ain, a4F, a4G, aio, x2 int32
	var aip, aiq, pm, a4H, a4I, a4J, a4K, fH, a4L, a4M, a4N, a4O, air, a4P, a4Q, ais int32
	var x3, ait, aiu, a4R, a4S, fI, a4T, aiv, aiw, aix, a4U, a4V, a4W, aiy, aiz, aiA int32
	var aiB, aiC, aiD, aiE, aiF, aiG, a4X, a4Y, mQ, bK, aiH, aiI, aiJ, bL, x4, aiK int32
	var aiL, pn, dg, x5, aiM, aiN, a4Z, aQ, a40, a41, aiO, aiP, x6, po, a42, a43 int32
	var a44, a45, mR, a46, aiQ, a47, a48, iA, aiR, aiS, a49, a5a, a5b, aiT, a5c, a5d int32
	var aiU, tx, aiV, aiW, aiX, pp, a5e, a5f, a5g, a5h, fJ, a5i, a5j, a5k, a5l, aiY int32
	var a5m, a5n, aiZ, ty, ai0, ai1, a5o, a5p, iB, a5q, ai2, a5r, a5s, a5t, tz, ai3 int32
	var ai4, ai5, ai6, ai7, ai8, ai9, aja, a5u, a5v, mS, ajb, bM, ajc, ajd, aje, ajf int32
	var bN, pq, ajg, ajh, dh, tA, tB, aji, ajj, a5w, aR, ajk, a5x, a5y, ajl, ajm int32
	var pr, ajn, a5z, a5A, a5B, a5C, mT, a5D, a5E, a5F, iC, ajo, ajp, a5G, a5H, a5I int32
	var ajq, a5J, a5K, ajr, ajs, ajt, aju, ps, a5L, a5M, a5N, a5O, fK, a5P, a5Q, a5R int32
	var a5S, ajv, a5T, a5U, ajw, ajx, ajy, ajz, a5V, a5W, iD, a5X, ajA, a5Y, a5Z, a50 int32
	var ajB, ajC, ajD, ajE, ajF, ajG, ajH, ajI, ajJ, a51, a52, mU, bO, ajK, ajL, ajM int32
	var ajN, tC, bP, x7, ajO, ajP, di, ajQ, ajR, a53, ajS, aS, a54, a55, ajT, ajU int32
	var x8, pt, a56, a57, a58, a59, mV, a6a, ajV, a6b, a6c, iE, ajW, ajX, a6d, a6e int32
	var a6f, ajY, a6g, a6h, ajZ, aj0, aj1, aj2, aj3, pu, a6i, a6j, a6k, a6l, fL, a6m int32
	var a6n, a6o, a6p, aj4, a6q, a6r, aj5, aj6, aj7, aj8, a6s, a6t, iF, aj9, a6u, aka int32
	var akb, a6v, a6w, a6x, akc, akd, ake, akf, akg, akh, aki, akj, a6y, a6z, fM, a6A int32
	var akk, a6B, akl, a6C, a6D, iG, akm, akn, bQ, ako, akp, akq, x9, dR, akr, aks int32
	var akt, ya, eT, yb, aku, a6E, a6F, fb, akv, a6G, a6H, akw, akx, aky, a6I, a6J int32
	var iH, a6K, akz, a6L, a6M, a6N, tD, akA, akB, akC, akD, akE, akF, akG, akH, a6O int32
	var a6P, mW, akI, a6Q, a6R, mX, akJ, akK, akL, akM, a6S, a6T, a6U, akN, akO, a6V int32
	var a6W, mY, akP, a6X, a6Y, mZ, akQ, akR, akS, akT, a6Z, a60, a61, akU, akV, a62 int32
	var a63, fN, a64, akW, a65, akX, a66, a67, a68, a69, akY, akZ, ak0, ak1, a7a, a7b int32
	var fO, a7c, ak2, a7d, ak3, a7e, a7f, a7g, a7h, ak4, ak5, ak6, ak7, a7i, a7j, m0 int32
	var ak8, a7k, a7l, m1, ak9, ala, alb, alc, a7m, a7n, a7o, ald, ale, a7p, a7q, fP int32
	var a7r, alf, a7s, alg, a7t, a7u, fQ, alh, ali, a7v, pv, alj, a7w, a7x, m2, alk int32
	var a7y, a7z, pw, all, alm, aln, alo, alp, a7A, a7B, alq, fR, alr, als, tE, alt int32
	var a7C, a7D, fS, alu, alv, alw, alx, a7E, aly, a7F, alz, a7G, a7H, iI, alA, alB int32
	var alC, alD, a7I, a7J, a7K, alE, alF, a7L, a7M, fT, a7N, alG, a7O, alH, a7P, a7Q int32
	var eU, alI, alJ, a7R, m3, alK, alL, a7S, a7T, fU, alM, a7U, alN, a7V, alO, a7W int32
	var a7X, fV, alP, alQ, alR, a7Y, a7Z, m4, alS, alT, a70, a71, px, alU, alV, py int32
	var alW, alX, alY, alZ, m5, a72, a73, al0, fW, al1, al2, al3, a74, a75, fX, al4 int32
	var al5, al6, al7, a76, al8, a77, al9, a78, a79, iJ, ama, amb, amc, amd, a8a, a8b int32
	var a8c, ame, amf, a8d, a8e, fY, a8f, amg, a8g, amh, a8h, a8i, m6, ami, amj, a8j int32
	var a8k, fZ, amk, aml, a8l, amm, a8m, amn, a8n, a8o, iK, amo, amp, amq, amr, ams int32
	var a8p, a8q, a8r, amt, amu, a8s, a8t, f0, a8u, amv, a8v, amw, a8w, a8x, eB, amx int32
	var amy, a8y, iL, amz, amA, yc, a8z, a8A, f1, a8B, amB, a8C, amC, a8D, a8E, iM int32
	var amD, amE, a8F, a8G, m7, a8H, a8I, pz, amF, amG, pA, amH, amI, amJ, amK, yd int32
	var a8J, a8K, amL, f2, amM, amN, amO, a8L, a8M, f3, amP, amQ, amR, amS, a8N, amT int32
	var a8O, amU, a8P, a8Q, iN, amV, amW, amX, amY, a8R, a8S, a8T, amZ, am0, a8U, a8V int32
	var f4, a8W, am1, a8X, am2, a8Y, a8Z, eV, am3, am4, a80, m8, am5, am6, a81, a82 int32
	var f5, am7, a83, am8, a84, am9, a85, a86, f6, ana, anb, anc, a87, a88, m9, and int32
	var ane, a89, a9a, pB, anf, ang, pC, anh, ani, anj, ank, na, a9b, a9c, anl, f7 int32
	var anm, ann, ano, a9d, a9e, anp, a9f, a9g, a9h, a9i, tF, f8, anq, anr, ans, ant int32
	var a9j, anu, a9k, anv, a9l, a9m, iO, anw, anx, anz, anA, a9n, a9o, a9p, anB, anC int32
	var a9q, a9r, f9, a9s, anD, a9t, anE, a9u, a9v, eC, anF, anG, a9w, iP, anH, ye int32
	var a9x, a9y, ga, a9z, anI, a9A, anJ, a9B, a9C, gb, anK, anL, anM, a9D, a9E, nb int32
	var yf, a9F, a9G, pD, anN, anO, anP, pE, anQ, anR, anS, anT, a9H, a9I, anU, gc int32
	var anV, anW, anX, a9J, a9K, anY, a9L, a9M, a9N, a9O, tG, gd, anZ, an0, an1, an2 int32
	var a9P, an3, a9Q, an4, a9R, a9S, iQ, an5, an6, an7, an8, an9, a9T, a9U, a9V, aoa int32
	var aob, aoc, pF, a9W, a9X, a9Y, a9Z, iR, a90, aod, a91, a92, a93, aoe, aof, aog int32
	var pG, a94, a95, a96, a97, iS, a98, aoh, a99, baa, bab, aoi, aoj, aok, pH, bac int32
	var bad, bae, baf, iT, bag, aol, bah, bai, baj, aom, aon, pI, bak, bal, bam, ban int32
	var ge, bao, bap, yg, aoo, aop, aoq, baq, bar, bas, aor, aos, aot, pJ, bat, bau int32
	var bav, baw, iU, bax, aou, bay, baz, baA, aov, aow, aox, pK, baB, baC, baD, baE int32
	var iV, baF, aoy, baG, baH, baI, tH, aoz, aoA, aoB, pL, baJ, baK, baL, baM, iW int32
	var baN, aoC, baO, baP, baQ, tI, aoD, aoE, aoF, pM, baR, baS, baT, baU, iX, baV int32
	var aoG, baW, baX, baY, tJ, aoH, aoI, aoJ, pN, baZ, ba0, ba1, ba2, iY, ba3, aoK int32
	var ba4, ba5, ba6, tK, aoL, aoM, aoN, pO, ba7, ba8, ba9, bba, iZ, bbb, aoO, bbc int32
	var bbd, bbe, tL, aoP, aoQ, aoR, pP, bbf, bbg, bbh, bbi, i0, bbj, aoS, bbk, bbl int32
	var bbm, tM, aoT, aoU, aoV, pQ, bbn, bbo, bbp, bbq, i1, bbr, aoW, bbs, bbt, bbu int32
	var tN, aoX, aoY, aoZ, pR, bbv, bbw, bbx, bby, i2, bbz, ao0, bbA, bbB, bbC, tO int32
	var ao1, ao2, ao3, pS, bbD, bbE, bbF, bbG, i3, bbH, ao4, bbI, bbJ, bbK, tP, ao5 int32
	var ao6, ao7, pT, bbL, bbM, bbN, bbO, i4, bbP, ao8, bbQ, bbR, bbS, tQ, ao9, apa int32
	var apb, pU, bbT, bbU, bbV, bbW, i5, bbX, apc, bbY, bbZ, bb0, tR, apd, ape, apf int32
	var pV, bb1, bb2, bb3, bb4, i6, bb5, apg, bb6, bb7, bb8, tS, aph, api, apj, pW int32
	var bb9, bca, bcb, bcc, i7, bcd, apk, bce, bcf, bcg, tT, apl, apm, apn, pX, bch int32
	var bci, bcj, bck, i8, bcl, apo, bcm, bcn, bco, tU, app, apq, apr, pY, bcp, bcq int32
	var bcr, bcs, i9, bct, aps, bcu, bcv, bcw, tV, apt, apu, apv, pZ, bcx, bcy, bcz int32
	var bcA, ja, bcB, apw, bcC, bcD, bcE, tW, apx, apy, apz, p0, bcF, bcG, bcH, bcI int32
	var jb, bcJ, apA, bcK, bcL, bcM, tX, apB, apC, apD, p1, bcN, bcO, bcP, bcQ, jc int32
	var bcR, apE, bcS, bcT, bcU, tY, apF, apG, apH, p2, bcV, bcW, bcX, bcY, jd, bcZ int32
	var apI, bc0, bc1, bc2, tZ, apJ, apK, apL, p3, bc3, bc4, bc5, bc6, je, bc7, apM int32
	var bc8, bc9, bda, t0, apN, apO, apP, p4, bdb, bdc, bdd, bde, jf, bdf, apQ, bdg int32
	var bdh, bdi, t1, apR, apS, apT, p5, bdj, bdk, bdl, bdm, jg, bdn, apU, bdo, bdp int32
	var bdq, t2, apV, apW, apX, p6, bdr, bds, bdt, bdu, jh, bdv, apY, bdw, bdx, bdy int32
	var t3, apZ, ap0, ap1, p7, bdz, bdA, bdB, bdC, ji, bdD, ap2, bdE, bdF, bdG, t4 int32
	var ap3, ap4, ap5, p8, bdH, bdI, bdJ, bdK, jj, bdL, ap6, bdM, bdN, bdO, t5, ap7 int32
	var ap8, ap9, p9, bdP, bdQ, bdR, bdS, jk, bdT, aqa, bdU, bdV, bdW, t6, aqb, aqc int32
	var aqd, qa, bdX, bdY, bdZ, bd0, jl, bd1, aqe, bd2, bd3, bd4, t7, aqf, aqg, aqh int32
	var qb, bd5, bd6, bd7, bd8, jm, bd9, aqi, bea, beb, bec, t8, aqj, aqk, aql, qc int32
	var bed, bee, bef, beg, jn, beh, aqm, bei, bej, bek, t9, aqn, aqo, aqp, qd, bel int32
	var bem, ben, beo, jo, bep, aqq, beq, ber, bes, ua, aqr, aqs, aqt, qe, bet, beu int32
	var bev, bew, jp, bex, aqu, bey, bez, beA, ub, aqv, aqw, aqx, qf, beB, beC, beD int32
	var beE, jq, beF, aqy, beG, beH, beI, uc, aqz, aqA, aqB, qg, beJ, beK, beL, beM int32
	var jr, beN, aqC, beO, beP, beQ, ud, aqD, aqE, aqF, qh, beR, beS, beT, beU, js int32
	var beV, aqG, beW, beX, beY, ue, aqH, aqI, aqJ, qi, beZ, be0, be1, be2, jt, be3 int32
	var aqK, be4, be5, be6, uf, aqL, aqM, aqN, qj, be7, be8, be9, bfa, ju, bfb, aqO int32
	var bfc, bfd, bfe, ug, aqP, aqQ, aqR, qk, bff, bfg, bfh, bfi, jv, bfj, aqS, bfk int32
	var bfl, bfm, uh, aqT, aqU, aqV, ql, bfn, bfo, bfp, bfq, jw, bfr, aqW, bfs, bft int32
	var bfu, ui, aqX, aqY, aqZ, qm, bfv, bfw, bfx, bfy, jx, bfz, aq0, bfA, bfB, bfC int32
	var uj, aq1, aq2, aq3, qn, bfD, bfE, bfF, bfG, jy, bfH, aq4, bfI, bfJ, bfK, uk int32
	var aq5, aq6, aq7, qo, bfL, bfM, bfN, bfO, jz, bfP, aq8, bfQ, bfR, bfS, ul, aq9 int32
	var ara, arb, qp, bfT, bfU, bfV, bfW, jA, bfX, arc, bfY, bfZ, bf0, um, ard, are int32
	var arf, qq, bf1, bf2, bf3, bf4, jB, bf5, arg, bf6, bf7, bf8, un, arh, ari, arj int32
	var qr, bf9, bga, bgb, bgc, jC, bgd, ark, bge, bgf, bgg, uo, arl, arm, arn, qs int32
	var bgh, bgi, bgj, bgk, jD, bgl, aro, bgm, bgn, bgo, up, arp, arq, arr, qt, bgp int32
	var bgq, bgr, bgs, jE, bgt, ars, bgu, bgv, bgw, uq, art, aru, arv, qu, bgx, bgy int32
	var bgz, bgA, jF, bgB, arw, bgC, bgD, bgE, ur, arx, ary, arz, qv, bgF, bgG, bgH int32
	var bgI, jG, bgJ, arA, bgK, bgL, bgM, us, arB, arC, arD, qw, bgN, bgO, bgP, bgQ int32
	var jH, bgR, arE, bgS, bgT, bgU, ut, arF, arG, arH, qx, bgV, bgW, bgX, bgY, jI int32
	var bgZ, arI, bg0, bg1, bg2, uu, arJ, arK, arL, qy, bg3, bg4, bg5, bg6, jJ, bg7 int32
	var arM, bg8, bg9, bha, uv, arN, arO, arP, qz, bhb, bhc, bhd, bhe, jK, bhf, arQ int32
	var bhg, bhh, bhi, uw, arR, arS, arT, qA, bhj, bhk, bhl, bhm, jL, bhn, arU, bho int32
	var bhp, bhq, ux, arV, arW, arX, qB, bhr, bhs, bht, bhu, jM, bhv, arY, bhw, bhx int32
	var bhy, uy, arZ, ar0, ar1, qC, bhz, bhA, bhB, bhC, jN, bhD, ar2, bhE, bhF, bhG int32
	var uz, ar3, ar4, ar5, qD, bhH, bhI, bhJ, bhK, jO, bhL, ar6, bhM, bhN, bhO, uA int32
	var ar7, ar8, nc, ar9, asa, asb, bhP, bhQ, bhR, uB, asc, asd, ase, asf, asg, ash int32
	var asi, asj, ask, asl, asm, asn, aso, asp, asq, asr, yh, yi, yj, ass, ast, asu int32
	var yk, yl, ym, yn, asv, yo, asw, yp, yq, yr, ys, yt, asx, yu, yv, yw int32
	var asy, yx, yy, yz, yA, yB, asz, bhS, bhT, bhU, bhV, asA, asB, asC, asD, yC int32
	var yD, yE, yF, yG, asE, asF, asG, asH, asI, asJ, asK, asL, asM, dS, dT, dU int32
	var asN, asO, asP, asQ, yH, asR, yI, yJ, yK, yL, yM, yN, asS, asT, asU, asV int32
	var asW, asX, asY, asZ, as0, ea, eb, ec, ed, ee, ef, yO, as1, as2, as3, as4 int32
	var as5, yP, nd, as6, qE, qF, qG, qH, qI, as7, as8, as9, ata, uC, atb, atc int32
	var atd, ate, atf, atg, ath, uD, qJ, uE, qK, jP, jQ, jR, jS, jT, ati, uF int32
	var uG, uH, uI, uJ, atj, uK, uL, uM, uN, uO, atk, uP, uQ, uR, uS, atl int32
	var uT, qL, qM, qN, atm, atn, ato, atp, atq, atr, ats, eg, eh, ei, ej, ek int32
	var att, uU, qO, atu, ne, nf, ng, nh, ni, nj, yQ, bR, bS, bT, bU, bV int32
	var yR, yS, yT, atv, yU, uV, nk, eW, eX, atw, atx, aty, yV, yW, yX, atz int32
	var atA, atB, atC, atD, yY, yZ, y0, y1, y2, y3, atE, atF, atG, atH, uW, uX int32
	var uY, atI, atJ, atK, y4, y5, y6, atL, atM, atN, atO, y7, y8, y9, za, zb int32
	var zc, qP, qQ, qR, qS, qT, qU, qV, atP, atQ, zd, atR, ze, zf, zg, zh int32
	var zi, zj, atS, atT, zk, zl, zm, zn, zo, zp, atU, atV, atW, zq, atX, atY int32
	var atZ, at0, at1, at2, nl, nm, nn, no, zr, jU, jV, jW, uZ, at3, X, Y int32
	var Z, aa, ab, at4, at5, at6, at7, u0, dj, dk, dl, dm, zs, qW, qX, qY int32
	var jX, jY, jZ, j0, at8, at9, aua, aub, zt, u1, auc, aud, aue, auf, aug, auh int32
	var aui, auj, auk, aul, aum, aun, u2, auo, aup, auq, zu, u3, u4, aur, aus, aut int32
	var auu, auv, auw, aux, auy, u5, zv, zw, zx, zy, auz, auA, auB, auC, zz, u6 int32
	var u7, cG, cH, cI, cJ, cK, cL, zA, gf, gg, gh, auD, qZ, np, auE, u8 int32
	var u9, va, vb, auF, j1, j2, j3, j4, j5, auG, vc, vd, ve, vf, auH, auI int32
	var auJ, auK, auL, auM, auN, vg, auO, auP, auQ, zB, auR, auS, auT, vh, q0, q1 int32
	var q2, q3, q4, q5, q6, q7, q8, q9, ra, zC, fc, fd, fe, ff, fg, fh int32
	var fi, zD, auU, auV, auW, zE, j6, j7, j8, j9, ka, kb, zF, dn, do, dp int32
	var dq, dr, eD, eE, eF, eG, eH, auX, rb, rc, rd, re, auY, zG, auZ, kc int32
	var kd, zH, zI, zJ, ds, dt, du, dv, au0, vi, vj, vk, vl, vm, au1, zK int32
	var zL, zM, zN, zO, au2, rf, rg, rh, ri, zP, zQ, zR, zS, zT, au3, eI int32
	var eJ, eK, eL, eM, eN, eO, au4, nq, ke, nr, rj, rk, rl, rm, vn, au5 int32
	var au6, L, N, O, P, Q, au7, rn, ro, rp, au8, au9, ava, avb, avc, avd int32
	var ave, avf, avg, avh, vo, bW, bX, zU, am, an, ao, ap, zV, zW, zX, zY int32
	var zZ, avi, y, z, A, B, C, D, E, avj, rq, rr, avk, avl, avm, vp int32
	var vq, vr, vs, kf, kg, kh, ki, kj, z0, avn, avo, avp, vt, avq, avr, rs int32
	var rt, ru, rv, rw, cW, cX, cY, ns, nt, nu, nv, nw, avs, gi, gj, gk int32
	var gl, gm, gn, avt, avu, avv, avw, avx, avy, avz, avA, el, em, en, rx, ry int32
	var rz, rA, nx, ny, nz, nA, nB, eY, eZ, e0, e1, e2, e3, avB, vu, vv int32
	var rB, rC, rD, avC, rE, rF, rG, rH, rI, gp, gq, gr, gs, gt, gu, bb int32
	var bc, bd, be, bf, bg, bh, avD, f, e, g, h, i, j, k, l, n int32
	var avE, avF, z1, z2, z3, z4, z5, z6, z7, z8, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, avG, avH, rJ, rK, rL, rM, rN, rO, rP, rQ, kk, kl, km, kn int32
	var fj, ko, kp, kq, kr, avI, avJ, z9, Aa, Ab, Ac, Ad, Ae, Af, Ag, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, avK, avL, rR, rS, rT, rU, rV, rW, rX int32
	var q, r, s, t, u, v, w, avM, avN, rY, rZ, r0, r1, r2, r3, vw int32
	var vx, vy, vz, vA, vB, avO, avP, r4, r5, r6, r7, r8, r9, sa, sb, sc int32
	var sd, avQ, avR, ks, kt, ku, kv, avS, avT, avU, avV, avW, avX, avY, bhW, bhX int32
	var bhY, Ah, Ai, avZ, av0, c, d, bhZ, av1, bh0, bh1, Aj, av2, vC, bh2, av3 int32
	var av4, bh3, bh4, bh5, bh6, bh7, bh8, av5, Ak int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = awf, azC, azK, azS, aAM, aAN, aAX, aA7, aA8, aBi, aBu, aBG, aBX, aB9, aCj, aCt
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aCE, aCP, aCY, aDb, aDn, aDx, aDM, aD1, aEg, aEv, aEK, aE6, aFG, aFX, aF9, aGl
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aGv, aGM, aGW, aG6, aHn, aHx, aHH, aHT, aH3, aIk, aIw, aII, aIS, aI9, aJl, aJx
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aJH, aJY, aKa, aKk, aKB, aKN, aKX, aLe, aLq, aLC, aLM, aL3, aMf, aMr, aMD, aMP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aMZ, aNn, aNz, aNL, aNX, aN7, aOo, aOy, aOP, aO1, aPd, aPp, aPB, aPL, aP2, aQA
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aQY, aQZ, aQ9, aRo, aRK, aR6, aSu, aSG, aSS, aS4, aTe, aTA, aTY, aUa, aUb, aUl
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aUJ, aUV, aU5, aVt, aVu, aVG, aVQ, aWj, aWS, aW4, aXe, aXt, aXK, aXU, aYg, aYx
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aYH, aY5, aZh, aZp, aZJ, aZT, a0g, a0C, a0V, a1a, a1y, a1G, a1V, a2a, a2r, a2B
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a2Q, a3n, a3o, a3w, a3x, a3H, a3R, a33, a34, a4f, a4p, a4B, a4L, a4T, a46, a5i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a5q, a5D, a5P, a5X, a6a, a6m, a6u, a6K, a9i, a9O, a90, a98, bag, bao, bax, baF
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = baN, baV, ba3, bbb, bbj, bbr, bbz, bbH, bbP, bbX, bb5, bcd, bcl, bct, bcB, bcJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bcR, bcZ, bc7, bdf, bdn, bdv, bdD, bdL, bdT, bd1, bd9, beh, bep, bex, beF, beN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = beV, be3, bfb, bfj, bfr, bfz, bfH, bfP, bfX, bf5, bgd, bgl, bgt, bgB, bgJ, bgR
	_, _, _, _, _, _, _, _ = bgZ, bg7, bhf, bhn, bhv, bhD, bhL, bhV
	av6 = m.G0
	b = av6 - 304
	m.G0 = b
	av7 = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(av7)+uint32(_consts[0])))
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
	bhZ = m.G1
	av1 = *(*int32)(unsafe.Add(a, uint32(bhZ)+uint32(_consts[0])))
	if av1 == 0 {
		goto oj
	}
	bh0 = m.G1
	bh1 = *(*int32)(unsafe.Add(a, uint32(bh0)+uint32(_consts[1])))
	if c^1|base.B2i32(bh1 == 0) != 0 {
		vC = av1
		goto ok
	}
	Aj = m.G1
	Fn7966(m, Aj+32422, d, Aj+1698)
	a = m.M
	av2 = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[0])))
	if av2 == 0 {
		goto C
	}
	vC = av2
ok:
	bh2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(bh2)+uint32(_consts[0]))) = 0
	av3 = *(*int32)(unsafe.Add(a, uint32(vC)))
	if 1073741823 < av3 {
		goto C
	}
	av4 = av3 + -1
	*(*int32)(unsafe.Add(a, uint32(vC))) = av4
	if av4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, vC)
	a = m.M
C:
	bh7 = m.G1
	bh8 = *(*int32)(unsafe.Add(a, uint32(bh7)+uint32(_consts[0])))
	if bh8 != 0 {
		goto ol
	}
	av5 = -1
om:
	Ak = av5
	goto aW
og:
	av8 = m.G1
	av9 = m.G6
	awa = *(*int32)(unsafe.Add(a, uint32(av9)))
	m.Env.PyErr_SetString(m, awa, av8+96095)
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
	Aq = m.Env.PyImport_AddModuleRef(m, Ap+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[2]))) = Aq
	if Aq == 0 {
		c = vD
		d = 1
		goto a
	}
	Ar = m.G1
	As = m.Env.PyImport_AddModuleRef(m, Ar+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[3]))) = As
	if As == 0 {
		c = vD
		d = 1
		goto a
	}
	At = 0
	vE = m.G1
	awb = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[0])))
	awc = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[2])))
	awd = m.Env.PyObject_SetAttrString(m, awb, vE+83040, awc)
	a = m.M
	if !(At <= awd) {
		c = At
		d = 1
		goto a
	}
	awe = m.G7
	vF = *(*int32)(unsafe.Add(a, uint32(awe)))
	if vF&-65536 == 51314688 {
		goto oo
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = int32(uint32(vF) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+84))) = int32(uint32(vF)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 64424509443
	vG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = vG + 32427
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = vG + 50801
	Au = b + 96
	awf = m.Env.PyOS_snprintf(m, Au, int32(200), vG+74492, b+64)
	a = m.M
	Av = 1
	vH = 0
	awg = m.Env.PyErr_WarnEx(m, vH, Au, Av)
	a = m.M
	if awg < vH {
		c = vH
		d = Av
		goto a
	}
oo:
	Aw = 0
	awh = m.G1
	Ax = m.Env.PyTuple_New(m, Aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(awh)+uint32(_consts[4]))) = Ax
	if Ax == 0 {
		c = Aw
		d = 1
		goto a
	}
	Ay = 0
	Az = m.G1
	AA = m.Env.PyBytes_FromStringAndSize(m, Az+98896, Ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[5]))) = AA
	if AA == 0 {
		c = Ay
		d = 1
		goto a
	}
	AB = 0
	AC = m.G1
	AD = m.Env.PyUnicode_FromStringAndSize(m, AC+98896, AB)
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
	awi = m.G1
	awj = int32(*(*uint8)(unsafe.Add(a, uint32(awi+495280+vJ))))
	kw = AF
	sf = awj | 65280
	gv = vJ + 1
oq:
	if sf&1 == 0 {
		goto or
	}
	awk = m.G1
	awl = int32(*(*uint8)(unsafe.Add(a, uint32(awk+495280+gv))))
	*(*uint8)(unsafe.Add(a, uint32(nC+kw))) = uint8(awl)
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
	awp = m.G1
	AK = int32(*(*uint8)(unsafe.Add(a, uint32(awp+491712+sj))))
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
	awq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	sl = awq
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
	awm = m.G1
	AI = awm + 495280 + gv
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
	awn = m.G1
	awo = int32(*(*uint8)(unsafe.Add(a, uint32(awn+495280+gv+2))))
	vL = gv + 3
	sg = awo
	vM = nD<<7&16256 + vK
	goto aZ
ou:
	bhW = m.G1
	bhX = m.G6
	bhY = *(*int32)(unsafe.Add(a, uint32(bhX)))
	m.Env.PyErr_SetString(m, bhY, bhW+73750)
	a = m.M
	Ah = 0
	Ai = 1
	avZ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < avZ {
		c = Ah
		d = Ai
		goto a
	}
	av0 = avZ + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = av0
	if av0 != 0 {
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
	aws = int32(*(*uint16)(unsafe.Add(a, uint32(AQ+494752+sm+520))))
	AR = aws & 2047
	AS = m.Env.PyBytes_FromStringAndSize(m, nC+vR, AR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(AQ+835812+sm)+uint32(_consts[7]))) = AS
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
	awr = m.G1
	*(*int32)(unsafe.Add(a, uint32(awr+835812+sj+1080))) = sl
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
	awt = m.G1
	awu = *(*int32)(unsafe.Add(a, uint32(awt+835812+vU)))
	awv = m.Env.PyObject_Hash(m, awu)
	a = m.M
	if awv == -1 {
		goto oE
	}
	AY = vU + 4
	if AY != 4632 {
		vU = AY
		goto oD
	}
	fk = 0
	aww = m.G1
	AZ = m.Env.PyLong_FromLong(m, fk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aww)+uint32(_consts[8]))) = AZ
	if AZ == fk {
		c = fk
		d = vV
		goto a
	}
	awx = m.G1
	A0 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(awx)+uint32(_consts[9]))) = A0
	if A0 == 0 {
		c = fk
		d = vV
		goto a
	}
	nE = 1
	awy = m.G1
	A1 = m.Env.PyLong_FromLong(m, nE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(awy)+uint32(_consts[10]))) = A1
	if A1 == 0 {
		c = fk
		d = nE
		goto a
	}
	awz = m.G1
	A2 = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(awz)+uint32(_consts[11]))) = A2
	if A2 == 0 {
		c = fk
		d = nE
		goto a
	}
	awA = m.G1
	A3 = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(awA)+uint32(_consts[12]))) = A3
	if A3 == 0 {
		c = fk
		d = nE
		goto a
	}
	awB = m.G1
	A4 = m.Env.PyLong_FromLong(m, int32(78))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(awB)+uint32(_consts[13]))) = A4
	if A4 == 0 {
		c = fk
		d = nE
		goto a
	}
	awC = m.Env.PyErr_Occurred(m)
	a = m.M
	if awC != 0 {
		goto h
	}
	awD = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = awD
	A5 = 1
	nF = m.Env.PyTuple_Pack(m, A5, b+48)
	a = m.M
	if nF == 0 {
		goto oF
	}
	A6 = m.G1
	A7 = Fn7934(m, 0, A6+740864, nF)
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
	awE = m.G1
	awF = *(*int32)(unsafe.Add(a, uint32(awE)+uint32(_consts[14])))
	vW = awF
oG:
	if vW != 0 {
		Ba = vW
		goto a1
	}
oF:
	awG = m.Env.PyErr_Occurred(m)
	a = m.M
	if awG == 0 {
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
	avY = 1
	c = avY
	d = avY
	goto a
a2:
	awO = m.Env.PyErr_Occurred(m)
	a = m.M
	if awO != 0 {
		goto h
	}
	awP = m.G1
	awQ = *(*int32)(unsafe.Add(a, uint32(awP)+uint32(_consts[15])))
	if awQ == 0 {
		goto oJ
	}
	vX = m.G1
	awR = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[0])))
	awS = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[16])))
	awT = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[17])))
	awU = m.Env.PyObject_SetAttr(m, awR, awS, awT)
	a = m.M
	if awU < 0 {
		goto h
	}
oJ:
	vY = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if vY == 0 {
		goto h
	}
	awV = m.G1
	awW = m.Env.PyDict_GetItemString(m, vY, awV+32427)
	a = m.M
	if awW != 0 {
		goto oK
	}
	Bk = m.G1
	awX = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[0])))
	awY = m.Env.PyDict_SetItemString(m, vY, Bk+32427, awX)
	a = m.M
	if awY < 0 {
		goto h
	}
oK:
	awZ = Fn7935(m)
	a = m.M
	if awZ < 0 {
		goto h
	}
	aw0 = Fn7936(m)
	a = m.M
	if aw0 < 0 {
		goto h
	}
	aw1 = Fn7937(m)
	a = m.M
	if aw1 < 0 {
		goto h
	}
	aw2 = Fn7938(m)
	a = m.M
	if aw2 < 0 {
		goto h
	}
	aw3 = Fn7939(m)
	a = m.M
	if aw3 < 0 {
		goto h
	}
	aw4 = Fn7940(m)
	a = m.M
	if aw4 < 0 {
		goto h
	}
	aw5 = Fn7941(m)
	a = m.M
	if aw5 < 0 {
		goto h
	}
	aw6 = Fn7942(m)
	a = m.M
	if aw6 < 0 {
		goto h
	}
	aw7 = Fn7943(m)
	a = m.M
	if aw7 < 0 {
		goto h
	}
	aw8 = Fn7944(m)
	a = m.M
	if aw8 < 0 {
		goto h
	}
	aw9 = Fn7945(m)
	a = m.M
	if aw9 < 0 {
		goto h
	}
	axa = Fn7946(m)
	a = m.M
	if axa < 0 {
		goto h
	}
	axb = Fn7947(m)
	a = m.M
	if axb < 0 {
		goto h
	}
	axc = Fn7948(m)
	a = m.M
	if axc < 0 {
		goto h
	}
	axd = Fn7949(m)
	a = m.M
	if axd < 0 {
		goto h
	}
	axe = Fn7950(m)
	a = m.M
	if axe < 0 {
		goto h
	}
	axf = Fn7951(m)
	a = m.M
	if axf < 0 {
		goto h
	}
	fl = 1
	axg = Fn7952(m)
	a = m.M
	if 0 <= axg {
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
	Bc = Fn7934(m, Ba, Bb+740952, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[18]))) = Bc
	if Bc != 0 {
		goto oM
	}
	awJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if awJ != 0 {
		goto h
	}
oM:
	Bd = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if Bd == 0 {
		goto ae
	}
	awK = m.G1
	nG = m.Env.PyUnicode_FromStringAndSize(m, awK+89535, int32(9))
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
	awL = m.G1
	*(*int32)(unsafe.Add(a, uint32(awL)+uint32(_consts[19]))) = Bg
	goto a2
oI:
	awH = m.G1
	awI = *(*int32)(unsafe.Add(a, uint32(awH)+uint32(_consts[14])))
	Ba = awI
	goto a1
ae:
	Bj = 1
	awM = m.G1
	*(*int32)(unsafe.Add(a, uint32(awM)+uint32(_consts[19]))) = Bj
	awN = m.Env.PyErr_Occurred(m)
	a = m.M
	if awN == 0 {
		goto a2
	}
	c = 1
	d = Bj
	goto a
oL:
	vZ = 0
	axh = m.G1
	axi = *(*int32)(unsafe.Add(a, uint32(axh)+uint32(_consts[20])))
	kx = Fn7953(m, axi, vZ, vZ)
	a = m.M
	if kx == 0 {
		c = fl
		d = 70
		goto a
	}
	Bl = m.G1
	axj = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[1])))
	axk = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[20])))
	axl = m.Env.PyDict_SetItem(m, axj, axk, kx)
	a = m.M
	if 0 <= axl {
		goto oN
	}
	rB = 70
	rC = kx
	rD = vZ
af:
	avC = 0
	rE = rB
	rF = rC
	rG = avC
	rH = rD
	rI = avC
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
	avD = 0
	f = bb
	e = bc
	g = bd
	h = be
	i = avD
	j = avD
	k = bf
	l = bg
	n = bh
b:
	avE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < avE {
		goto a5
	}
	avF = avE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = avF
	if avF != 0 {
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
	avG = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < avG {
		rJ = aT
		rK = aU
		rL = aV
		rM = aW
		rN = aY
		rO = aZ
		rP = a0
		goto av
	}
	avH = avG + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = avH
	if avH != 0 {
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
	avI = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < avI {
		goto a6
	}
	avJ = avI + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = avJ
	if avJ != 0 {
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
	avK = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < avK {
		rR = dV
		rS = dW
		rT = dX
		rU = dY
		rV = d0
		rW = d1
		rX = d2
		goto aw
	}
	avL = avK + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = avL
	if avL != 0 {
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
	avM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < avM {
		rY = q
		rZ = r
		r0 = s
		r1 = t
		r2 = u
		r3 = v
		goto ax
	}
	avN = avM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = avN
	if avN != 0 {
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
	avO = *(*int32)(unsafe.Add(a, uint32(vy)))
	if 1073741823 < avO {
		r4 = vw
		r5 = vx
		r6 = vz
		r7 = vA
		r8 = vB
		goto ay
	}
	avP = avO + -1
	*(*int32)(unsafe.Add(a, uint32(vy))) = avP
	if avP != 0 {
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
	avQ = *(*int32)(unsafe.Add(a, uint32(sd)))
	if 1073741823 < avQ {
		ks = r9
		kt = sa
		ku = sb
		kv = sc
		goto az
	}
	avR = avQ + -1
	*(*int32)(unsafe.Add(a, uint32(sd))) = avR
	if avR != 0 {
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
	avS = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < avS {
		goto aA
	}
	avT = avS + -1
	*(*int32)(unsafe.Add(a, uint32(ku))) = avT
	if avT != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ku)
	a = m.M
aA:
	if kt == 0 {
		goto aB
	}
	avU = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < avU {
		goto aB
	}
	avV = avU + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = avV
	if avV != 0 {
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
	avW = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < avW {
		c = fl
		d = ks
		goto a
	}
	avX = avW + -1
	*(*int32)(unsafe.Add(a, uint32(kv))) = avX
	if avX != 0 {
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
	axm = m.G1
	axn = *(*int32)(unsafe.Add(a, uint32(axm)+uint32(_consts[21])))
	ky = Fn7953(m, axn, v0, v0)
	a = m.M
	if ky == 0 {
		c = fl
		d = 71
		goto a
	}
	Bo = m.G1
	axo = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[1])))
	axp = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[21])))
	axq = m.Env.PyDict_SetItem(m, axo, axp, ky)
	a = m.M
	if !(0 <= axq) {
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
	axr = m.G1
	axs = *(*int32)(unsafe.Add(a, uint32(axr)+uint32(_consts[22])))
	kz = Fn7953(m, axs, sn, sn)
	a = m.M
	if kz == 0 {
		c = fl
		d = 72
		goto a
	}
	Br = m.G1
	axt = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[1])))
	axu = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[22])))
	axv = m.Env.PyDict_SetItem(m, axt, axu, kz)
	a = m.M
	if !(0 <= axv) {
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
	axw = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = axw
	axx = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[24])))
	gw = Fn7953(m, axx, b+96, 1)
	a = m.M
	if gw == 0 {
		c = 1
		d = 73
		goto a
	}
	Bv = 73
	axy = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(axy)+uint32(_consts[23])))
	kA = Fn7954(m, gw, Bw)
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
	axz = m.G1
	axA = *(*int32)(unsafe.Add(a, uint32(axz)+uint32(_consts[1])))
	axB = m.Env.PyDict_SetItem(m, axA, Bw, kA)
	a = m.M
	if !(0 <= axB) {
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
	axC = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = axC
	axD = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[26])))
	gx = Fn7953(m, axD, b+96, 1)
	a = m.M
	if gx == 0 {
		c = 1
		d = 74
		goto a
	}
	BD = 74
	axE = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(axE)+uint32(_consts[25])))
	kC = Fn7954(m, gx, BE)
	a = m.M
	if kC == 0 {
		vu = BD
		vv = gx
		goto ah
	}
	axF = m.G1
	axG = *(*int32)(unsafe.Add(a, uint32(axF)+uint32(_consts[1])))
	axH = m.Env.PyDict_SetItem(m, axG, BE, kC)
	a = m.M
	if 0 <= axH {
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
	axI = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = axI
	axJ = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[28])))
	gy = Fn7953(m, axJ, b+96, 1)
	a = m.M
	if gy == 0 {
		c = 1
		d = 75
		goto a
	}
	BK = 75
	axK = m.G1
	axL = *(*int32)(unsafe.Add(a, uint32(axK)+uint32(_consts[27])))
	kE = Fn7954(m, gy, axL)
	a = m.M
	if kE == 0 {
		vu = BK
		vv = gy
		goto ah
	}
	BL = m.G1
	axM = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[1])))
	axN = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[29])))
	axO = m.Env.PyDict_SetItem(m, axM, axN, kE)
	a = m.M
	if !(0 <= axO) {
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
	axP = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = axP
	axQ = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[28])))
	gz = Fn7953(m, axQ, b+96, 1)
	a = m.M
	if gz == 0 {
		c = 1
		d = 76
		goto a
	}
	BR = 76
	axR = m.G1
	BS = *(*int32)(unsafe.Add(a, uint32(axR)+uint32(_consts[30])))
	kG = Fn7954(m, gz, BS)
	a = m.M
	if kG == 0 {
		vu = BR
		vv = gz
		goto ah
	}
	axS = m.G1
	axT = *(*int32)(unsafe.Add(a, uint32(axS)+uint32(_consts[1])))
	axU = m.Env.PyDict_SetItem(m, axT, BS, kG)
	a = m.M
	if !(0 <= axU) {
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
	axV = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = axV
	axW = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[28])))
	gA = Fn7953(m, axW, b+96, 1)
	a = m.M
	if gA == 0 {
		c = 1
		d = 77
		goto a
	}
	BY = 77
	axX = m.G1
	BZ = *(*int32)(unsafe.Add(a, uint32(axX)+uint32(_consts[31])))
	kI = Fn7954(m, gA, BZ)
	a = m.M
	if kI == 0 {
		vu = BY
		vv = gA
		goto ah
	}
	axY = m.G1
	axZ = *(*int32)(unsafe.Add(a, uint32(axY)+uint32(_consts[1])))
	ax0 = m.Env.PyDict_SetItem(m, axZ, BZ, kI)
	a = m.M
	if !(0 <= ax0) {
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
	ax1 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[1])))
	ax2 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[32])))
	ax3 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[33])))
	ax4 = m.Env.PyDict_SetItem(m, ax1, ax2, ax3)
	a = m.M
	if !(0 <= ax4) {
		c = 1
		d = 83
		goto a
	}
	ax5 = m.G1
	ax6 = *(*int32)(unsafe.Add(a, uint32(ax5)+uint32(_consts[32])))
	kK = Fn7955(m, ax6)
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
	ax7 = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[1])))
	ax8 = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[34])))
	ax9 = m.Env.PyDict_SetItem(m, ax7, ax8, kL)
	a = m.M
	if v2 <= ax9 {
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
	avB = 0
	aT = eY
	aU = eZ
	aV = e0
	aW = e1
	aX = e2
	aY = avB
	aZ = avB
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
	aya = m.G1
	ayb = *(*int32)(unsafe.Add(a, uint32(aya)+uint32(_consts[34])))
	gB = Fn7955(m, ayb)
	a = m.M
	if gB == 0 {
		c = 1
		d = 85
		goto a
	}
	ayc = m.G1
	ayd = *(*int32)(unsafe.Add(a, uint32(ayc)+uint32(_consts[35])))
	kM = m.Env.PySet_New(m, ayd)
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
	avs = 0
	gi = nt
	gj = nu
	gk = avs
	gl = nv
	gm = nw
	gn = avs
F:
	avt = gi
	avu = gj
	avv = gk
	avw = gl
	avx = gm
	avy = gn
	avz = 0
oU:
	avA = 0
	f = avt
	e = avu
	g = avv
	h = avw
	i = avA
	j = avx
	k = avy
	l = avz
	n = avA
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
	aye = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[1])))
	ayf = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[36])))
	ayg = m.Env.PyDict_SetItem(m, aye, ayf, kN)
	a = m.M
	if Cd <= ayg {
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
	ayh = m.G1
	ayi = *(*int32)(unsafe.Add(a, uint32(ayh)+uint32(_consts[37])))
	kO = m.Env.PySet_New(m, ayi)
	a = m.M
	if kO == 0 {
		c = 1
		d = 86
		goto a
	}
	v3 = 0
	Ch = m.G1
	ayj = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[1])))
	ayk = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[38])))
	ayl = m.Env.PyDict_SetItem(m, ayj, ayk, kO)
	a = m.M
	if !(v3 <= ayl) {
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
	aym = m.G1
	ayn = *(*int32)(unsafe.Add(a, uint32(aym)+uint32(_consts[38])))
	gC = Fn7955(m, ayn)
	a = m.M
	if gC == 0 {
		c = 1
		d = 87
		goto a
	}
	ayo = m.G1
	ayp = *(*int32)(unsafe.Add(a, uint32(ayo)+uint32(_consts[34])))
	kP = Fn7955(m, ayp)
	a = m.M
	if kP == 0 {
		cW = 87
		cX = gC
		cY = v3
		goto n
	}
	kQ = Fn7956(m, gC, kP)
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
	ayq = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[1])))
	ayr = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[39])))
	ays = m.Env.PyDict_SetItem(m, ayq, ayr, kQ)
	a = m.M
	if !(v4 <= ays) {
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
	ayt = m.G1
	ayu = *(*int32)(unsafe.Add(a, uint32(ayt)+uint32(_consts[39])))
	gD = Fn7955(m, ayu)
	a = m.M
	if gD == 0 {
		c = 1
		d = 88
		goto a
	}
	ayv = m.G1
	ayw = *(*int32)(unsafe.Add(a, uint32(ayv)+uint32(_consts[40])))
	kR = m.Env.PySet_New(m, ayw)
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
	ayx = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[1])))
	ayy = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[41])))
	ayz = m.Env.PyDict_SetItem(m, ayx, ayy, kS)
	a = m.M
	if !(v5 <= ayz) {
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
	ayA = m.G1
	ayB = *(*int32)(unsafe.Add(a, uint32(ayA)+uint32(_consts[38])))
	gE = Fn7955(m, ayB)
	a = m.M
	if gE == 0 {
		c = 1
		d = 90
		goto a
	}
	ayC = m.G1
	ayD = *(*int32)(unsafe.Add(a, uint32(ayC)+uint32(_consts[42])))
	kT = m.Env.PySet_New(m, ayD)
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
	ayE = *(*int32)(unsafe.Add(a, uint32(CC)+uint32(_consts[1])))
	ayF = *(*int32)(unsafe.Add(a, uint32(CC)+uint32(_consts[43])))
	ayG = m.Env.PyDict_SetItem(m, ayE, ayF, kU)
	a = m.M
	if !(v6 <= ayG) {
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
	ayH = m.G1
	ayI = *(*int32)(unsafe.Add(a, uint32(ayH)+uint32(_consts[38])))
	gF = Fn7955(m, ayI)
	a = m.M
	if gF == 0 {
		c = 1
		d = 91
		goto a
	}
	ayJ = m.G1
	ayK = *(*int32)(unsafe.Add(a, uint32(ayJ)+uint32(_consts[44])))
	kV = m.Env.PySet_New(m, ayK)
	a = m.M
	if kV == 0 {
		avq = v6
		avr = gF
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
	em = avq
	en = avr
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
	ayL = m.G1
	ayM = *(*int32)(unsafe.Add(a, uint32(ayL)+uint32(_consts[40])))
	kW = m.Env.PySet_New(m, ayM)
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
	ayN = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[1])))
	ayO = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[45])))
	ayP = m.Env.PyDict_SetItem(m, ayN, ayO, kX)
	a = m.M
	if ayP < v7 {
		avq = v7
		avr = kX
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
	ayQ = m.G1
	ayR = *(*int32)(unsafe.Add(a, uint32(ayQ)+uint32(_consts[45])))
	gH = Fn7955(m, ayR)
	a = m.M
	if gH == 0 {
		c = 1
		d = 92
		goto a
	}
	ayS = m.G1
	ayT = *(*int32)(unsafe.Add(a, uint32(ayS)+uint32(_consts[34])))
	kY = Fn7955(m, ayT)
	a = m.M
	if kY == 0 {
		el = 92
		em = v7
		en = gH
		goto u
	}
	kZ = Fn7956(m, gH, kY)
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
	ayU = *(*int32)(unsafe.Add(a, uint32(CU)+uint32(_consts[1])))
	ayV = *(*int32)(unsafe.Add(a, uint32(CU)+uint32(_consts[46])))
	ayW = m.Env.PyDict_SetItem(m, ayU, ayV, kZ)
	a = m.M
	if !(v8 <= ayW) {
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
	ayX = m.G1
	ayY = *(*int32)(unsafe.Add(a, uint32(ayX)+uint32(_consts[45])))
	gI = Fn7955(m, ayY)
	a = m.M
	if gI == 0 {
		c = 1
		d = 93
		goto a
	}
	ayZ = m.G1
	ay0 = *(*int32)(unsafe.Add(a, uint32(ayZ)+uint32(_consts[47])))
	k0 = m.Env.PySet_New(m, ay0)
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
	ay1 = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[1])))
	ay2 = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[48])))
	ay3 = m.Env.PyDict_SetItem(m, ay1, ay2, k1)
	a = m.M
	if !(v9 <= ay3) {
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
	ay4 = m.G1
	ay5 = *(*int32)(unsafe.Add(a, uint32(ay4)+uint32(_consts[48])))
	gJ = Fn7955(m, ay5)
	a = m.M
	if gJ == 0 {
		c = 1
		d = 94
		goto a
	}
	ay6 = m.G1
	ay7 = *(*int32)(unsafe.Add(a, uint32(ay6)+uint32(_consts[34])))
	k2 = Fn7955(m, ay7)
	a = m.M
	if k2 == 0 {
		el = 94
		em = v9
		en = gJ
		goto u
	}
	k3 = Fn7956(m, gJ, k2)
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
	ay8 = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[1])))
	ay9 = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[49])))
	aza = m.Env.PyDict_SetItem(m, ay8, ay9, k3)
	a = m.M
	if !(wa <= aza) {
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
	azb = m.G1
	azc = *(*int32)(unsafe.Add(a, uint32(azb)+uint32(_consts[49])))
	gK = Fn7955(m, azc)
	a = m.M
	if gK == 0 {
		c = 1
		d = 95
		goto a
	}
	azd = m.G1
	aze = *(*int32)(unsafe.Add(a, uint32(azd)+uint32(_consts[50])))
	k4 = m.Env.PySet_New(m, aze)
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
	azf = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[1])))
	azg = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[51])))
	azh = m.Env.PyDict_SetItem(m, azf, azg, k5)
	a = m.M
	if !(Df <= azh) {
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
	azi = m.G1
	azj = *(*int32)(unsafe.Add(a, uint32(azi)+uint32(_consts[52])))
	azk = m.Env.PySet_Add(m, fm, azj)
	a = m.M
	if azk < 0 {
		avn = Dj
		goto bS
	}
	Dk = 0
	azl = m.G1
	azm = *(*int32)(unsafe.Add(a, uint32(azl)+uint32(_consts[53])))
	azn = m.Env.PySet_Add(m, fm, azm)
	a = m.M
	if azn < Dk {
		avn = Dk
		goto bS
	}
	wb = 0
	Dl = m.G1
	azo = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[1])))
	azp = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[54])))
	azq = m.Env.PyDict_SetItem(m, azo, azp, fm)
	a = m.M
	if wb <= azq {
		goto oY
	}
	avo = 0
	avp = wb
oZ:
	vt = 0
	aT = 96
	aU = vt
	aV = avo
	aW = avp
	aX = fm
	aY = vt
	aZ = vt
	a0 = vt
	goto k
bS:
	avo = avn
	avp = 0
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
	azr = m.G1
	azs = *(*int32)(unsafe.Add(a, uint32(azr)+uint32(_consts[38])))
	gL = Fn7955(m, azs)
	a = m.M
	if gL == 0 {
		c = 1
		d = 97
		goto a
	}
	azt = m.G1
	azu = *(*int32)(unsafe.Add(a, uint32(azt)+uint32(_consts[54])))
	k6 = Fn7955(m, azu)
	a = m.M
	if k6 == 0 {
		el = 97
		em = wb
		en = gL
		goto u
	}
	k7 = Fn7956(m, gL, k6)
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
	azv = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[1])))
	azw = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[55])))
	azx = m.Env.PyDict_SetItem(m, azv, azw, k7)
	a = m.M
	if !(Ds <= azx) {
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
	azy = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[56])))
	azz = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[57])))
	azA = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[1])))
	azB = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[58])))
	gM = Fn7957(m, nI+738448, Dw, azy, azz, azA, azB)
	a = m.M
	if gM == 0 {
		c = 1
		d = 100
		goto a
	}
	azC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gM)
	a = m.M
	Dx = m.G1
	azD = *(*int32)(unsafe.Add(a, uint32(Dx)+uint32(_consts[1])))
	azE = *(*int32)(unsafe.Add(a, uint32(Dx)+uint32(_consts[56])))
	azF = m.Env.PyDict_SetItem(m, azD, azE, gM)
	a = m.M
	if !(0 <= azF) {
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
	azG = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[59])))
	azH = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[57])))
	azI = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[1])))
	azJ = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[60])))
	gN = Fn7957(m, nJ+738464, DA, azG, azH, azI, azJ)
	a = m.M
	if gN == 0 {
		c = 1
		d = 105
		goto a
	}
	azK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gN)
	a = m.M
	DB = m.G1
	azL = *(*int32)(unsafe.Add(a, uint32(DB)+uint32(_consts[1])))
	azM = *(*int32)(unsafe.Add(a, uint32(DB)+uint32(_consts[59])))
	azN = m.Env.PyDict_SetItem(m, azL, azM, gN)
	a = m.M
	if !(0 <= azN) {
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
	azO = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[61])))
	azP = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[57])))
	azQ = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[1])))
	azR = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[62])))
	gO = Fn7957(m, nK+738480, DE, azO, azP, azQ, azR)
	a = m.M
	if gO == 0 {
		c = 1
		d = 111
		goto a
	}
	azS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gO)
	a = m.M
	DF = m.G1
	azT = *(*int32)(unsafe.Add(a, uint32(DF)+uint32(_consts[1])))
	azU = *(*int32)(unsafe.Add(a, uint32(DF)+uint32(_consts[61])))
	azV = m.Env.PyDict_SetItem(m, azT, azU, gO)
	a = m.M
	if !(0 <= azV) {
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
	azW = m.G1
	azX = *(*int32)(unsafe.Add(a, uint32(azW)+uint32(_consts[20])))
	fn = Fn7955(m, azX)
	a = m.M
	if fn == 0 {
		goto b0
	}
	azY = m.G1
	DI = *(*int32)(unsafe.Add(a, uint32(azY)+uint32(_consts[63])))
	azZ = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	DJ = *(*int32)(unsafe.Add(a, uint32(azZ)+72))
	if DJ == 0 {
		goto o0
	}
	az0 = m.T0[DJ].(func(*base.Module, int32, int32) int32)(m, fn, DI)
	a = m.M
	eo = az0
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
	az1 = m.Env.PyObject_GetAttr(m, fn, DI)
	a = m.M
	eo = az1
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
	az2 = m.G1
	az3 = *(*int32)(unsafe.Add(a, uint32(az2)+uint32(_consts[20])))
	fo = Fn7955(m, az3)
	a = m.M
	if fo != 0 {
		goto o3
	}
	rq = 125
	rr = eo
ak:
	avk = rq
	avl = rr
	avm = 0
o4:
	vp = avk
	vq = 0
	vr = avl
	vs = avm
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
	az4 = m.G1
	DM = *(*int32)(unsafe.Add(a, uint32(az4)+uint32(_consts[64])))
	az5 = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	DN = *(*int32)(unsafe.Add(a, uint32(az5)+72))
	if DN == 0 {
		goto o5
	}
	az6 = m.T0[DN].(func(*base.Module, int32, int32) int32)(m, fo, DM)
	a = m.M
	e4 = az6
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
	az7 = m.Env.PyObject_GetAttr(m, fo, DM)
	a = m.M
	e4 = az7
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
	az8 = m.G1
	az9 = *(*int32)(unsafe.Add(a, uint32(az8)+uint32(_consts[20])))
	fp = Fn7955(m, az9)
	a = m.M
	if fp == 0 {
		avk = 125
		avl = eo
		avm = e4
		goto o4
	}
	aAa = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(aAa)+uint32(_consts[65])))
	aAb = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	DR = *(*int32)(unsafe.Add(a, uint32(aAb)+72))
	if DR == 0 {
		goto o8
	}
	aAc = m.T0[DR].(func(*base.Module, int32, int32) int32)(m, fp, DQ)
	a = m.M
	gP = aAc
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
	aAd = m.Env.PyObject_GetAttr(m, fp, DQ)
	a = m.M
	gP = aAd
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
	nL = Fn7956(m, e4, gP)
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
	aAe = m.G1
	aAf = *(*int32)(unsafe.Add(a, uint32(aAe)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aAf
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nL
	k8 = Fn7958(m, eo, b+100, -2147483646)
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
	aAg = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[1])))
	aAh = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[67])))
	aAi = m.Env.PyDict_SetItem(m, aAg, aAh, k8)
	a = m.M
	if !(wc <= aAi) {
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
	aAj = m.G20
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aAj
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
	af = Fn7959(m, bi)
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
	aq = Fn7960(m, af)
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
	aAk = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[57])))
	o = Fn7961(m, aq, af, Eb, Eb, aAk, 0)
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
	aAl = m.G1
	aAm = m.Env.PyDict_SetItemString(m, o, aAl+83216, bi)
	a = m.M
	if !(Ec <= aAm) {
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
	aAn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aAo = m.G9
	aAp = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(aAp)+uint32(_consts[69])))
	if aAn != aAo {
		goto pd
	}
	aAq = m.G5
	aAr = m.Env.PyDict_SetItem(m, o, Eg, aAq)
	a = m.M
	Eh = aAr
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
	avj = 0
	f = y
	e = z
	g = A
	h = B
	i = avj
	j = C
	k = D
	l = avj
	n = E
	goto b
aD:
	avi = 0
	y = zV
	z = zW
	A = avi
	B = zX
	C = zY
	D = avi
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
	aAs = m.G5
	aAt = m.Env.PyObject_SetItem(m, o, Eg, aAs)
	a = m.M
	Eh = aAt
	goto pe
pf:
	aAu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aAv = m.G9
	aAw = m.G1
	Ej = *(*int32)(unsafe.Add(a, uint32(aAw)+uint32(_consts[70])))
	if aAu != aAv {
		goto pg
	}
	aAx = m.G31
	aAy = m.Env.PyDict_SetItem(m, o, Ej, aAx)
	a = m.M
	Ek = aAy
ph:
	El = 0
	if El <= Ek {
		goto pi
	}
	bW = 135
	bX = El
	goto l
pg:
	aAz = m.G31
	aAA = m.Env.PyObject_SetItem(m, o, Ej, aAz)
	a = m.M
	Ek = aAA
	goto ph
pi:
	aAB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aAC = m.G9
	aAD = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(aAD)+uint32(_consts[71])))
	if aAB != aAC {
		goto pj
	}
	aAE = m.G31
	aAF = m.Env.PyDict_SetItem(m, o, Em, aAE)
	a = m.M
	En = aAF
pk:
	Eo = 0
	if Eo <= En {
		goto pl
	}
	bW = 136
	bX = Eo
	goto l
pj:
	aAG = m.G31
	aAH = m.Env.PyObject_SetItem(m, o, Em, aAG)
	a = m.M
	En = aAH
	goto pk
pl:
	nN = m.G1
	aAI = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[72])))
	aAJ = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[57])))
	aAK = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[1])))
	aAL = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[73])))
	e5 = Fn7957(m, nN+738496, 0, aAI, aAJ, aAK, aAL)
	a = m.M
	if e5 == 0 {
		bW = 138
		bX = 0
		goto l
	}
	aAM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e5)
	a = m.M
	aAN = m.Env.PyList_Append(m, aF, e5)
	a = m.M
	aAO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aAP = m.G9
	aAQ = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(aAQ)+uint32(_consts[74])))
	if aAO != aAP {
		goto pm
	}
	aAR = m.Env.PyDict_SetItem(m, o, Ep, e5)
	a = m.M
	Eq = aAR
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
	aAS = m.Env.PyObject_SetItem(m, o, Ep, e5)
	a = m.M
	Eq = aAS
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
	aAT = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[75])))
	aAU = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[57])))
	aAV = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[1])))
	aAW = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[76])))
	fq = Fn7957(m, nO+738512, 0, aAT, aAU, aAV, aAW)
	a = m.M
	if fq == 0 {
		bW = 142
		bX = 0
		goto l
	}
	aAX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fq)
	a = m.M
	aAY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aAZ = m.G9
	aA0 = m.G1
	Et = *(*int32)(unsafe.Add(a, uint32(aA0)+uint32(_consts[77])))
	if aAY != aAZ {
		goto pp
	}
	aA1 = m.Env.PyDict_SetItem(m, o, Et, fq)
	a = m.M
	Eu = aA1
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
	aA2 = m.Env.PyObject_SetItem(m, o, Et, fq)
	a = m.M
	Eu = aA2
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
	aA3 = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[78])))
	aA4 = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[57])))
	aA5 = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[1])))
	aA6 = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[79])))
	e6 = Fn7957(m, nP+738528, 0, aA3, aA4, aA5, aA6)
	a = m.M
	if e6 == 0 {
		bW = 145
		bX = 0
		goto l
	}
	aA7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e6)
	a = m.M
	aA8 = m.Env.PyList_Append(m, aF, e6)
	a = m.M
	aA9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aBa = m.G9
	aBb = m.G1
	Ex = *(*int32)(unsafe.Add(a, uint32(aBb)+uint32(_consts[80])))
	if aA9 != aBa {
		goto ps
	}
	aBc = m.Env.PyDict_SetItem(m, o, Ex, e6)
	a = m.M
	Ey = aBc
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
	aBd = m.Env.PyObject_SetItem(m, o, Ex, e6)
	a = m.M
	Ey = aBd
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
	aBe = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[81])))
	aBf = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[57])))
	aBg = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[1])))
	aBh = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[82])))
	k9 = Fn7957(m, nQ+738544, EB, aBe, aBf, aBg, aBh)
	a = m.M
	if k9 == EB {
		goto ce
	}
	aBi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k9
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aBj = m.G1
	aBk = *(*int32)(unsafe.Add(a, uint32(aBj)+uint32(_consts[83])))
	gQ = Fn7958(m, aBk, b+100, -2147483647)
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
	aBl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aBm = m.G9
	aBn = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(aBn)+uint32(_consts[84])))
	if aBl != aBm {
		goto pv
	}
	aBo = m.Env.PyDict_SetItem(m, o, EE, gQ)
	a = m.M
	EF = aBo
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
	aBp = m.Env.PyObject_SetItem(m, o, EE, gQ)
	a = m.M
	EF = aBp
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
	aBq = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[85])))
	aBr = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[57])))
	aBs = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[1])))
	aBt = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[86])))
	la = Fn7957(m, nR+738560, EI, aBq, aBr, aBs, aBt)
	a = m.M
	if la == EI {
		goto ch
	}
	aBu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, la)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = la
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aBv = m.G1
	aBw = *(*int32)(unsafe.Add(a, uint32(aBv)+uint32(_consts[83])))
	gR = Fn7958(m, aBw, b+100, -2147483647)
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
	aBx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aBy = m.G9
	aBz = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(aBz)+uint32(_consts[87])))
	if aBx != aBy {
		goto py
	}
	aBA = m.Env.PyDict_SetItem(m, o, EL, gR)
	a = m.M
	EM = aBA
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
	aBB = m.Env.PyObject_SetItem(m, o, EL, gR)
	a = m.M
	EM = aBB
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
	aBC = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[88])))
	aBD = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[57])))
	aBE = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[1])))
	aBF = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[89])))
	fr = Fn7957(m, nS+738576, 0, aBC, aBD, aBE, aBF)
	a = m.M
	if fr == 0 {
		bW = 157
		bX = 0
		goto l
	}
	aBG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fr)
	a = m.M
	aBH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aBI = m.G9
	aBJ = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(aBJ)+uint32(_consts[90])))
	if aBH != aBI {
		goto pB
	}
	aBK = m.Env.PyDict_SetItem(m, o, EP, fr)
	a = m.M
	EQ = aBK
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
	aBL = m.Env.PyObject_SetItem(m, o, EP, fr)
	a = m.M
	EQ = aBL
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
	aBM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aBN = m.G9
	aBO = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(aBO)+uint32(_consts[91])))
	if aBM != aBN {
		goto pE
	}
	aBP = m.G31
	aBQ = m.Env.PyDict_SetItem(m, o, ET, aBP)
	a = m.M
	EU = aBQ
pF:
	EV = 0
	if EV <= EU {
		goto pG
	}
	bW = 160
	bX = EV
	goto l
pE:
	aBR = m.G31
	aBS = m.Env.PyObject_SetItem(m, o, ET, aBR)
	a = m.M
	EU = aBS
	goto pF
pG:
	nT = m.G1
	EW = 0
	aBT = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[92])))
	aBU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[57])))
	aBV = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[1])))
	aBW = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[93])))
	lb = Fn7957(m, nT+738592, EW, aBT, aBU, aBV, aBW)
	a = m.M
	if lb == EW {
		goto cl
	}
	aBX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lb
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aBY = m.G1
	aBZ = *(*int32)(unsafe.Add(a, uint32(aBY)+uint32(_consts[83])))
	gS = Fn7958(m, aBZ, b+100, -2147483647)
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
	aB0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aB1 = m.G9
	aB2 = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(aB2)+uint32(_consts[94])))
	if aB0 != aB1 {
		goto pH
	}
	aB3 = m.Env.PyDict_SetItem(m, o, EZ, gS)
	a = m.M
	E0 = aB3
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
	aB4 = m.Env.PyObject_SetItem(m, o, EZ, gS)
	a = m.M
	E0 = aB4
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
	aB5 = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[95])))
	aB6 = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[57])))
	aB7 = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[1])))
	aB8 = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[96])))
	fs = Fn7957(m, nU+738608, 0, aB5, aB6, aB7, aB8)
	a = m.M
	if fs == 0 {
		bW = 169
		bX = 0
		goto l
	}
	aB9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fs)
	a = m.M
	aCa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aCb = m.G9
	aCc = m.G1
	E3 = *(*int32)(unsafe.Add(a, uint32(aCc)+uint32(_consts[97])))
	if aCa != aCb {
		goto pK
	}
	aCd = m.Env.PyDict_SetItem(m, o, E3, fs)
	a = m.M
	E4 = aCd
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
	aCe = m.Env.PyObject_SetItem(m, o, E3, fs)
	a = m.M
	E4 = aCe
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
	aCf = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[98])))
	aCg = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[57])))
	aCh = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[1])))
	aCi = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[99])))
	ft = Fn7957(m, nV+738624, 0, aCf, aCg, aCh, aCi)
	a = m.M
	if ft == 0 {
		bW = 177
		bX = 0
		goto l
	}
	aCj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ft)
	a = m.M
	aCk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aCl = m.G9
	aCm = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(aCm)+uint32(_consts[100])))
	if aCk != aCl {
		goto pN
	}
	aCn = m.Env.PyDict_SetItem(m, o, E7, ft)
	a = m.M
	E8 = aCn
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
	aCo = m.Env.PyObject_SetItem(m, o, E7, ft)
	a = m.M
	E8 = aCo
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
	aCp = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[101])))
	aCq = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[57])))
	aCr = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[1])))
	aCs = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[102])))
	e7 = Fn7957(m, nW+738640, 0, aCp, aCq, aCr, aCs)
	a = m.M
	if e7 == 0 {
		bW = 180
		bX = 0
		goto l
	}
	aCt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e7)
	a = m.M
	aCu = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(aCu)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(e7)+64)) = wo
	Fb = *(*int32)(unsafe.Add(a, uint32(wo)))
	if 1073741823 < Fb {
		goto pQ
	}
	*(*int32)(unsafe.Add(a, uint32(wo))) = Fb + 1
pQ:
	aCv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aCw = m.G9
	aCx = m.G1
	Fc = *(*int32)(unsafe.Add(a, uint32(aCx)+uint32(_consts[104])))
	if aCv != aCw {
		goto pR
	}
	aCy = m.Env.PyDict_SetItem(m, o, Fc, e7)
	a = m.M
	Fd = aCy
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
	aCz = m.Env.PyObject_SetItem(m, o, Fc, e7)
	a = m.M
	Fd = aCz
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
	aCA = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[105])))
	aCB = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[57])))
	aCC = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[1])))
	aCD = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[106])))
	e8 = Fn7957(m, nX+738656, 0, aCA, aCB, aCC, aCD)
	a = m.M
	if e8 == 0 {
		bW = 183
		bX = 0
		goto l
	}
	aCE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e8)
	a = m.M
	aCF = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(aCF)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(e8)+64)) = wq
	Fg = *(*int32)(unsafe.Add(a, uint32(wq)))
	if 1073741823 < Fg {
		goto pU
	}
	*(*int32)(unsafe.Add(a, uint32(wq))) = Fg + 1
pU:
	aCG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aCH = m.G9
	aCI = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(aCI)+uint32(_consts[107])))
	if aCG != aCH {
		goto pV
	}
	aCJ = m.Env.PyDict_SetItem(m, o, Fh, e8)
	a = m.M
	Fi = aCJ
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
	aCK = m.Env.PyObject_SetItem(m, o, Fh, e8)
	a = m.M
	Fi = aCK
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
	aCL = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[108])))
	aCM = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[57])))
	aCN = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[1])))
	aCO = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[109])))
	e9 = Fn7957(m, nY+738672, 0, aCL, aCM, aCN, aCO)
	a = m.M
	if e9 == 0 {
		bW = 186
		bX = 0
		goto l
	}
	aCP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e9)
	a = m.M
	aCQ = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(aCQ)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(e9)+64)) = ws
	Fl = *(*int32)(unsafe.Add(a, uint32(ws)))
	if 1073741823 < Fl {
		goto pY
	}
	*(*int32)(unsafe.Add(a, uint32(ws))) = Fl + 1
pY:
	aCR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aCS = m.G9
	aCT = m.G1
	Fm = *(*int32)(unsafe.Add(a, uint32(aCT)+uint32(_consts[110])))
	if aCR != aCS {
		goto pZ
	}
	aCU = m.Env.PyDict_SetItem(m, o, Fm, e9)
	a = m.M
	Fn = aCU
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
	aCV = m.Env.PyObject_SetItem(m, o, Fm, e9)
	a = m.M
	Fn = aCV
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
	aCW = m.G1
	aCX = *(*int32)(unsafe.Add(a, uint32(aCW)+uint32(_consts[68])))
	fu = Fn7962(m, aq, aCX, af, o)
	a = m.M
	if fu == 0 {
		bW = we
		bX = 0
		goto l
	}
	aCY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fu)
	a = m.M
	Fn7963(m, aF, fu)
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
	aCZ = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[1])))
	aC0 = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[68])))
	aC1 = m.Env.PyDict_SetItem(m, aCZ, aC0, fu)
	a = m.M
	if !(0 <= aC1) {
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
	aC2 = m.G1
	aC3 = *(*int32)(unsafe.Add(a, uint32(aC2)+uint32(_consts[68])))
	lc = Fn7955(m, aC3)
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
	avf = FC
	avg = FC
	avh = lc
p3:
	vo = 0
	aT = 204
	aU = vo
	aV = avf
	aW = avg
	aX = avh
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
	bk = Fn7959(m, bj)
	a = m.M
	if bk == 0 {
		avf = bj
		avg = 0
		avh = bj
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
	c0 = Fn7960(m, bk)
	a = m.M
	if c0 == 0 {
		rn = nZ
		ro = bk
		rp = bj
		goto T
	}
	FI = m.G1
	FJ = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[111])))
	aC4 = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[57])))
	FK = 0
	aM = Fn7961(m, c0, bk, FJ, FJ, aC4, FK)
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
	aC5 = m.G1
	aC6 = m.Env.PyDict_SetItemString(m, aM, aC5+83216, bj)
	a = m.M
	if aC6 < 0 {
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
	aC7 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[112])))
	aC8 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[57])))
	aC9 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[1])))
	aDa = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[113])))
	ld = Fn7957(m, n0+738688, wu, aC7, aC8, aC9, aDa)
	a = m.M
	if ld == wu {
		au6 = wu
		goto cB
	}
	aDb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ld)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ld
	FN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = FN
	aDc = m.G1
	aDd = *(*int32)(unsafe.Add(a, uint32(aDc)+uint32(_consts[83])))
	gT = Fn7958(m, aDd, b+100, -2147483647)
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
		au6 = FN
		goto cB
	}
	aDe = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aDf = m.G9
	aDg = m.G1
	FQ = *(*int32)(unsafe.Add(a, uint32(aDg)+uint32(_consts[84])))
	if aDe != aDf {
		goto p6
	}
	aDh = m.Env.PyDict_SetItem(m, aM, FQ, gT)
	a = m.M
	FR = aDh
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
	ave = 0
	bb = au9
	bc = ava
	bd = ave
	be = avb
	bf = avc
	bg = ave
	bh = avd
	goto i
T:
	au8 = 0
	au9 = rn
	ava = ro
	avb = au8
	avc = au8
	avd = rp
	goto cD
e:
	au7 = 0
	y = L
	z = N
	A = O
	B = au7
	C = P
	D = au7
	E = Q
	goto d
cB:
	L = 206
	N = bk
	O = aM
	P = c0
	Q = au6
	goto e
p6:
	aDi = m.Env.PyObject_SetItem(m, aM, FQ, gT)
	a = m.M
	FR = aDi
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
	aDj = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[114])))
	aDk = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[57])))
	aDl = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[1])))
	aDm = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[115])))
	le = Fn7957(m, n1+738704, wv, aDj, aDk, aDl, aDm)
	a = m.M
	if le == wv {
		au5 = wv
		goto cF
	}
	aDn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = le
	FU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = FU
	aDo = m.G1
	aDp = *(*int32)(unsafe.Add(a, uint32(aDo)+uint32(_consts[83])))
	gU = Fn7958(m, aDp, b+100, -2147483647)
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
		au5 = FU
		goto cF
	}
	aDq = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aDr = m.G9
	aDs = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(aDs)+uint32(_consts[94])))
	if aDq != aDr {
		goto p9
	}
	aDt = m.Env.PyDict_SetItem(m, aM, FX, gU)
	a = m.M
	FY = aDt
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
	Q = au5
	goto e
p9:
	aDu = m.Env.PyObject_SetItem(m, aM, FX, gU)
	a = m.M
	FY = aDu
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
	aDv = m.G1
	aDw = *(*int32)(unsafe.Add(a, uint32(aDv)+uint32(_consts[111])))
	gV = Fn7962(m, c0, aDw, bk, aM)
	a = m.M
	if gV == 0 {
		asA = nZ
		asB = bk
		asC = aM
		asD = c0
		goto cI
	}
	aDx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gV)
	a = m.M
	F1 = m.G1
	aDy = *(*int32)(unsafe.Add(a, uint32(F1)+uint32(_consts[1])))
	aDz = *(*int32)(unsafe.Add(a, uint32(F1)+uint32(_consts[111])))
	aDA = m.Env.PyDict_SetItem(m, aDy, aDz, gV)
	a = m.M
	if 0 <= aDA {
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
	au4 = 0
	f = eI
	e = eJ
	g = eK
	h = eL
	i = au4
	j = eM
	k = eN
	l = eO
	n = au4
	goto b
aE:
	au3 = 0
	eI = zP
	eJ = zQ
	eK = zR
	eL = zS
	eM = zT
	eN = au3
	eO = au3
	goto v
V:
	zP = rf
	zQ = rg
	zR = rh
	zS = 0
	zT = ri
	goto aE
aF:
	au2 = 0
	bb = zK
	bc = zL
	bd = zM
	be = zN
	bf = au2
	bg = au2
	bh = zO
	goto i
al:
	au1 = 0
	bb = vi
	bc = vj
	bd = vk
	be = vl
	bf = au1
	bg = au1
	bh = vm
	goto i
o:
	au0 = 0
	vw = ds
	vx = au0
	vy = dt
	vz = du
	vA = au0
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
	auZ = 0
	rE = auY
	rF = zG
	rG = zG
	rH = auZ
	rI = auZ
	goto ag
W:
	vi = rb
	vj = rc
	vk = rd
	vl = 0
	vm = re
	goto al
w:
	auX = 0
	y = eD
	z = eE
	A = eF
	B = auX
	C = eG
	D = auX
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
	dX = auU
	dY = 0
	dZ = auV
	d0 = zE
	d1 = zE
	d2 = auW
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
	aV = auR
	aW = auS
	aX = auT
	aY = vh
	aZ = vh
	a0 = vh
	goto k
cM:
	zB = 0
	dV = 239
	dW = zB
	dX = auO
	dY = 0
	dZ = auP
	d0 = zB
	d1 = zB
	d2 = auQ
	goto x
cN:
	vg = 0
	aT = 246
	aU = vg
	aV = auL
	aW = auM
	aX = auN
	aY = vg
	aZ = vg
	a0 = vg
	goto k
cO:
	L = 250
	N = aG
	O = ac
	P = br
	Q = auK
	goto e
cP:
	L = 256
	N = aG
	O = ac
	P = br
	Q = auJ
	goto e
cQ:
	L = 266
	N = aG
	O = ac
	P = br
	Q = auI
	goto e
am:
	auH = 0
	gi = vc
	gj = vd
	gk = ve
	gl = auH
	gm = vf
	gn = auH
	goto F
I:
	auG = 0
	bb = j1
	bc = j2
	bd = j3
	be = auG
	bf = j4
	bg = auG
	bh = j5
	goto i
cR:
	L = 280
	N = cN
	O = a1
	P = auF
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
	auE = 0
	rE = qZ
	rF = np
	rG = np
	rH = auE
	rI = auE
	goto ag
D:
	auD = 0
	au9 = gf
	ava = gg
	avb = auD
	avc = auD
	avd = gh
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
	dX = auA
	dY = 0
	dZ = auB
	d0 = zz
	d1 = zz
	d2 = auC
	goto x
aH:
	auz = 0
	q5 = zv
	q6 = zw
	q7 = auz
	q8 = zx
	q9 = auz
	ra = zy
	goto X
cV:
	u5 = 0
	aT = 330
	aU = u5
	aV = auw
	aW = aux
	aX = auy
	aY = u5
	aZ = u5
	a0 = u5
	goto k
cW:
	L = 334
	N = aI
	O = ad
	P = bu
	Q = auv
	goto e
cX:
	L = 339
	N = aI
	O = ad
	P = bu
	Q = auu
	goto e
cY:
	L = 347
	N = aI
	O = ad
	P = bu
	Q = aut
	goto e
cZ:
	L = 359
	N = cO
	O = a2
	P = aus
	Q = at
	goto e
c0:
	L = 363
	N = cO
	O = a2
	P = aur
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
	dX = auo
	dY = 0
	dZ = aup
	d0 = zu
	d1 = zu
	d2 = auq
	goto x
c4:
	u2 = 0
	aT = 407
	aU = u2
	aV = aul
	aW = aum
	aX = aun
	aY = u2
	aZ = u2
	a0 = u2
	goto k
c5:
	L = 411
	N = aj
	O = F
	P = aB
	Q = auk
	goto e
c6:
	L = 417
	N = aj
	O = F
	P = aB
	Q = auj
	goto e
c7:
	L = 421
	N = aj
	O = F
	P = aB
	Q = aui
	goto e
c8:
	L = 425
	N = aj
	O = F
	P = aB
	Q = auh
	goto e
c9:
	L = 429
	N = aj
	O = F
	P = aB
	Q = aug
	goto e
da:
	L = 439
	N = aK
	O = aw
	P = auf
	Q = G
	goto e
db:
	L = 445
	N = aK
	O = aw
	P = aue
	Q = G
	goto e
dc:
	L = 451
	N = aK
	O = aw
	P = aud
	Q = G
	goto e
dd:
	L = 457
	N = aK
	O = aw
	P = auc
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
	dX = at9
	dY = 0
	dZ = aua
	d0 = zt
	d1 = zt
	d2 = aub
	goto x
J:
	at8 = 0
	eY = jX
	eZ = jY
	e0 = jZ
	e1 = at8
	e2 = j0
	e3 = at8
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
	aV = at5
	aW = at6
	aX = at7
	aY = u0
	aZ = u0
	a0 = u0
	goto k
f:
	at4 = 0
	y = X
	z = Y
	A = Z
	B = at4
	C = aa
	D = at4
	E = ab
	goto d
dh:
	X = 509
	Y = aO
	Z = K
	aa = b9
	ab = at3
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
	y = atX
	z = atY
	A = atZ
	B = 0
	C = at0
	D = at1
	E = at2
	goto d
dk:
	zq = 0
	dV = 530
	dW = zq
	dX = atU
	dY = 0
	dZ = atV
	d0 = zq
	d1 = zq
	d2 = atW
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
	zk = atS
	zl = cc
	zm = atT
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
	atR = 0
	kf = atQ
	kg = atR
	kh = zd
	ki = zd
	kj = atR
	goto N
ab:
	atP = 0
	f = qP
	e = qQ
	g = qR
	h = qS
	i = atP
	j = qU
	k = qV
	l = atP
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
	aa = atO
	ab = H
	goto f
do:
	X = 549
	Y = aL
	Z = ay
	aa = atN
	ab = H
	goto f
dp:
	X = 555
	Y = aL
	Z = ay
	aa = atM
	ab = H
	goto f
dq:
	X = 561
	Y = aL
	Z = ay
	aa = atL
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
	dX = atI
	dY = 0
	dZ = atJ
	d0 = y4
	d1 = y4
	d2 = atK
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
	qP = atG
	qQ = ak
	qR = d5
	qS = 0
	qT = dE
	qU = atH
	qV = cf
	goto ab
dt:
	atG = 584
	atH = atF
	goto ds
du:
	atG = 603
	atH = atE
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
	atD = 0
	y = atB
	z = ch
	A = atD
	B = atD
	C = al
	D = dF
	E = atC
	goto d
dw:
	atB = 632
	atC = atA
	goto dv
dx:
	atB = 639
	atC = atz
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
	aty = 0
	y = atx
	z = da
	A = aty
	B = aty
	C = bE
	D = eQ
	E = ai
	goto d
dz:
	atx = 668
	goto dy
dA:
	atx = 672
	goto dy
y:
	atw = 0
	rx = eW
	ry = atw
	rz = atw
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
	atv = 0
	zK = yR
	zL = yS
	zM = atv
	zN = atv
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
	atu = 0
	nx = uU
	ny = qO
	nz = atu
	nA = qO
	nB = atu
	goto R
s:
	att = 0
	bb = eg
	bc = eh
	bd = ei
	be = att
	bf = att
	bg = ej
	bh = ek
	goto i
dB:
	X = 693
	Y = I
	Z = aD
	aa = ats
	ab = a6
	goto f
dC:
	X = 699
	Y = I
	Z = aD
	aa = atr
	ab = a6
	goto f
dD:
	eg = atn
	eh = ato
	ei = atp
	ej = 0
	ek = atq
	goto s
ac:
	atm = 0
	ds = qM
	dt = qN
	du = atm
	dv = atm
	goto o
aq:
	vp = uT
	vq = qL
	vr = qL
	vs = 0
	goto aC
ar:
	atl = 0
	ze = uP
	zf = uQ
	zg = uR
	zh = atl
	zi = uS
	zj = atl
	goto aK
as:
	atk = 0
	qP = uK
	qQ = uL
	qR = uM
	qS = atk
	qT = uN
	qU = uO
	qV = atk
	goto ab
at:
	atj = 0
	avt = uF
	avu = uG
	avv = uH
	avw = atj
	avx = uI
	avy = atj
	avz = uJ
	goto oU
L:
	ati = 0
	eI = jP
	eJ = jQ
	eK = jR
	eL = ati
	eM = jS
	eN = ati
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
	ath = 0
	j6 = atd
	j7 = ate
	j8 = ath
	j9 = ath
	ka = atf
	kb = atg
	goto H
dG:
	X = 739
	Y = a8
	Z = cq
	aa = atc
	ab = dJ
	goto f
dH:
	X = 755
	Y = aP
	Z = cs
	aa = ae
	ab = atb
	goto f
dI:
	dj = 846
	dk = dK
	dl = cu
	dm = a9
	goto q
dJ:
	uC = 0
	bb = as8
	bc = as9
	bd = uC
	be = uC
	bf = uC
	bg = uC
	bh = ata
	goto i
ad:
	as7 = 0
	eI = qE
	eJ = qF
	eK = qG
	eL = as7
	eM = qH
	eN = as7
	eO = qI
	goto v
dK:
	X = 870
	Y = eR
	Z = as6
	aa = dM
	ab = d9
	goto f
dL:
	nd = 0
	f = as5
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
	as4 = 0
	vi = as1
	vj = as2
	vk = as4
	vl = as4
	vm = as3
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
	as0 = 0
	zP = asX
	zQ = asY
	zR = as0
	zS = as0
	zT = asZ
	goto aE
dR:
	jP = 953
	jQ = bL
	jR = dg
	jS = asW
	jT = aQ
	goto L
dS:
	eg = asS
	eh = asT
	ei = asU
	ej = asV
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
	aV = asR
	aW = yI
	aX = bP
	aY = yI
	aZ = yI
	a0 = di
	goto k
dV:
	yH = 0
	q = asN
	r = asO
	s = yH
	t = yH
	u = asP
	v = yH
	w = asQ
	goto c
r:
	asN = dS
	asO = dT
	asP = 0
	asQ = dU
	goto dV
dW:
	c = 1
	d = 1015
	goto a
dX:
	asM = 0
	rE = asJ
	rF = asK
	rG = asL
	rH = asM
	rI = asM
	goto ag
dY:
	aT = 1015
	aU = asE
	aV = asF
	aW = asG
	aX = fQ
	aY = 0
	aZ = asH
	a0 = asI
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
	yC = asA
	yD = asB
	yE = asC
	yF = 0
	yG = asD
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
	aDB = m.G1
	aDC = *(*int32)(unsafe.Add(a, uint32(aDB)+uint32(_consts[68])))
	lf = Fn7955(m, aDC)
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
	c1 = Fn7959(m, bY)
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
	ep = Fn7960(m, c1)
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
	aDD = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[57])))
	Gi = 0
	dw = Fn7961(m, ep, c1, Gh, Gh, aDD, Gi)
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
	aDE = m.G1
	aDF = m.Env.PyDict_SetItemString(m, dw, aDE+83216, bY)
	a = m.M
	if aDF < 0 {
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
	aDG = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	aDH = m.G9
	Gl = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(Gl)+uint32(_consts[117])))
	Gn = *(*int32)(unsafe.Add(a, uint32(Gl)+uint32(_consts[69])))
	if aDG != aDH {
		goto qf
	}
	aDI = m.Env.PyDict_SetItem(m, dw, Gn, Gm)
	a = m.M
	Go = aDI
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
	aDJ = m.Env.PyObject_SetItem(m, dw, Gn, Gm)
	a = m.M
	Go = aDJ
	goto qg
qh:
	aDK = m.G1
	aDL = *(*int32)(unsafe.Add(a, uint32(aDK)+uint32(_consts[116])))
	gW = Fn7962(m, ep, aDL, c1, dw)
	a = m.M
	if gW == 0 {
		vi = sr
		vj = ep
		vk = c1
		vl = wx
		vm = dw
		goto al
	}
	aDM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gW)
	a = m.M
	Gp = m.G1
	aDN = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[1])))
	aDO = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[116])))
	aDP = m.Env.PyDict_SetItem(m, aDN, aDO, gW)
	a = m.M
	if !(0 <= aDP) {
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
	aDQ = m.G1
	aDR = *(*int32)(unsafe.Add(a, uint32(aDQ)+uint32(_consts[68])))
	lg = Fn7955(m, aDR)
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
	c2 = Fn7959(m, bZ)
	a = m.M
	if c2 == 0 {
		auY = st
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
	eq = Fn7960(m, c2)
	a = m.M
	if eq == 0 {
		rn = st
		ro = bZ
		rp = c2
		goto T
	}
	GD = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[118])))
	aDS = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[57])))
	GF = 0
	dx = Fn7961(m, eq, c2, GE, GE, aDS, GF)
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
	aDT = m.G1
	aDU = m.Env.PyDict_SetItemString(m, dx, aDT+83216, bZ)
	a = m.M
	if aDU < 0 {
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
	aDV = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	aDW = m.G9
	GI = m.G1
	GJ = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[119])))
	GK = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[69])))
	if aDV != aDW {
		goto qk
	}
	aDX = m.Env.PyDict_SetItem(m, dx, GK, GJ)
	a = m.M
	GL = aDX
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
	aDY = m.Env.PyObject_SetItem(m, dx, GK, GJ)
	a = m.M
	GL = aDY
	goto ql
qm:
	aDZ = m.G1
	aD0 = *(*int32)(unsafe.Add(a, uint32(aDZ)+uint32(_consts[118])))
	gX = Fn7962(m, eq, aD0, c2, dx)
	a = m.M
	if gX == 0 {
		dn = 219
		do = eq
		dp = wy
		dq = dx
		dr = c2
		goto p
	}
	aD1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gX)
	a = m.M
	GM = 0
	GN = m.G1
	aD2 = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[1])))
	aD3 = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[118])))
	aD4 = m.Env.PyDict_SetItem(m, aD2, aD3, gX)
	a = m.M
	if !(GM <= aD4) {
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
	aD5 = m.G1
	aD6 = *(*int32)(unsafe.Add(a, uint32(aD5)+uint32(_consts[68])))
	lh = Fn7955(m, aD6)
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
		auU = GW
		auV = lh
		auW = GW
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
	c3 = Fn7959(m, bl)
	a = m.M
	if c3 == 0 {
		auU = bl
		auV = bl
		auW = 0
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
	Ha = 222
	er = Fn7960(m, c3)
	a = m.M
	if er == 0 {
		fg = Ha
		fh = bl
		fi = c3
		goto A
	}
	Hb = m.G1
	Hc = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[120])))
	aD7 = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[57])))
	Hd = 0
	dy = Fn7961(m, er, c3, Hc, Hc, aD7, Hd)
	a = m.M
	if dy == Hd {
		fc = Ha
		fd = bl
		fe = c3
		ff = er
		goto B
	}
	if c3 == bl {
		goto qo
	}
	He = 0
	aD8 = m.G1
	aD9 = m.Env.PyDict_SetItemString(m, dy, aD8+83216, bl)
	a = m.M
	if !(He <= aD9) {
		j6 = 222
		j7 = dy
		j8 = bl
		j9 = He
		ka = c3
		kb = er
		goto H
	}
qo:
	Hf = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Hf {
		goto ej
	}
	Hg = Hf + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = Hg
	if Hg != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ej:
	aEa = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	aEb = m.G9
	Hh = m.G1
	Hi = *(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[121])))
	Hj = *(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[69])))
	if aEa != aEb {
		goto qp
	}
	aEc = m.Env.PyDict_SetItem(m, dy, Hj, Hi)
	a = m.M
	Hk = aEc
qq:
	wz = 0
	if wz <= Hk {
		goto qr
	}
	q0 = 223
	q1 = dy
	q2 = wz
	q3 = c3
	q4 = er
	goto Y
qp:
	aEd = m.Env.PyObject_SetItem(m, dy, Hj, Hi)
	a = m.M
	Hk = aEd
	goto qq
qr:
	Hl = 222
	aEe = m.G1
	aEf = *(*int32)(unsafe.Add(a, uint32(aEe)+uint32(_consts[120])))
	gY = Fn7962(m, er, aEf, c3, dy)
	a = m.M
	if gY == 0 {
		zV = Hl
		zW = dy
		zX = wz
		zY = c3
		zZ = er
		goto aD
	}
	aEg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gY)
	a = m.M
	Hm = m.G1
	aEh = *(*int32)(unsafe.Add(a, uint32(Hm)+uint32(_consts[1])))
	aEi = *(*int32)(unsafe.Add(a, uint32(Hm)+uint32(_consts[120])))
	aEj = m.Env.PyDict_SetItem(m, aEh, aEi, gY)
	a = m.M
	if !(0 <= aEj) {
		Hn = 0
		y = Hl
		z = dy
		A = gY
		B = Hn
		C = c3
		D = Hn
		E = er
		goto d
	}
	Ho = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < Ho {
		goto ek
	}
	Hp = Ho + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = Hp
	if Hp != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
ek:
	Hq = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < Hq {
		goto el
	}
	Hr = Hq + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = Hr
	if Hr != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
el:
	Hs = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < Hs {
		goto em
	}
	Ht = Hs + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = Ht
	if Ht != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
em:
	Hu = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < Hu {
		goto en
	}
	Hv = Hu + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = Hv
	if Hv != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
en:
	aEk = m.G1
	aEl = *(*int32)(unsafe.Add(a, uint32(aEk)+uint32(_consts[111])))
	li = Fn7955(m, aEl)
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
		Hw = 0
		auR = Hw
		auS = Hw
		auT = li
		goto cL
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(li)))
	if 1073741823 < Hx {
		goto eo
	}
	Hy = Hx + -1
	*(*int32)(unsafe.Add(a, uint32(li))) = Hy
	if Hy != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, li)
	a = m.M
eo:
	Hz = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < Hz {
		goto qs
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = Hz + 1
qs:
	c4 = Fn7959(m, bm)
	a = m.M
	if c4 == 0 {
		auR = bm
		auS = 0
		auT = bm
		goto cL
	}
	HA = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < HA {
		goto ep
	}
	HB = HA + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = HB
	if HB != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ep:
	n2 = 226
	es = Fn7960(m, c4)
	a = m.M
	if es == 0 {
		rn = n2
		ro = c4
		rp = bm
		goto T
	}
	HC = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(HC)+uint32(_consts[122])))
	aEm = *(*int32)(unsafe.Add(a, uint32(HC)+uint32(_consts[57])))
	HE = 0
	dz = Fn7961(m, es, c4, HD, HD, aEm, HE)
	a = m.M
	if dz == HE {
		am = n2
		an = c4
		ao = es
		ap = bm
		goto g
	}
	if c4 == bm {
		goto qt
	}
	aEn = m.G1
	aEo = m.Env.PyDict_SetItemString(m, dz, aEn+83216, bm)
	a = m.M
	if aEo < 0 {
		L = n2
		N = c4
		O = dz
		P = es
		Q = bm
		goto e
	}
qt:
	HF = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < HF {
		goto eq
	}
	HG = HF + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = HG
	if HG != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
eq:
	aEp = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	aEq = m.G9
	HH = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[123])))
	HJ = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[69])))
	if aEp != aEq {
		goto qu
	}
	aEr = m.Env.PyDict_SetItem(m, dz, HJ, HI)
	a = m.M
	HK = aEr
qv:
	wA = 0
	if wA <= HK {
		goto qw
	}
	yC = 227
	yD = c4
	yE = dz
	yF = wA
	yG = es
	goto aT
qu:
	aEs = m.Env.PyObject_SetItem(m, dz, HJ, HI)
	a = m.M
	HK = aEs
	goto qv
qw:
	aEt = m.G1
	aEu = *(*int32)(unsafe.Add(a, uint32(aEt)+uint32(_consts[122])))
	gZ = Fn7962(m, es, aEu, c4, dz)
	a = m.M
	if gZ == 0 {
		zP = n2
		zQ = c4
		zR = dz
		zS = wA
		zT = es
		goto aE
	}
	aEv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gZ)
	a = m.M
	HL = m.G1
	aEw = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[1])))
	aEx = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[122])))
	aEy = m.Env.PyDict_SetItem(m, aEw, aEx, gZ)
	a = m.M
	if !(0 <= aEy) {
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
	HM = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < HM {
		goto er
	}
	HN = HM + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = HN
	if HN != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
er:
	HO = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < HO {
		goto es
	}
	HP = HO + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = HP
	if HP != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
es:
	HQ = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < HQ {
		goto et
	}
	HR = HQ + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = HR
	if HR != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
et:
	HS = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < HS {
		goto eu
	}
	HT = HS + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = HT
	if HT != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
eu:
	aEz = m.G1
	aEA = *(*int32)(unsafe.Add(a, uint32(aEz)+uint32(_consts[68])))
	lj = Fn7955(m, aEA)
	a = m.M
	if lj == 0 {
		c = 1
		d = 230
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lj
	wB = 0
	HU = 230
	b0 = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if b0 == wB {
		rk = HU
		rl = lj
		rm = wB
		goto U
	}
	HV = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < HV {
		goto ev
	}
	HW = HV + -1
	*(*int32)(unsafe.Add(a, uint32(lj))) = HW
	if HW != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, lj)
	a = m.M
ev:
	HX = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < HX {
		goto qx
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = HX + 1
qx:
	c5 = Fn7959(m, b0)
	a = m.M
	if c5 == 0 {
		nq = HU
		ke = b0
		nr = wB
		goto O
	}
	HY = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < HY {
		goto ew
	}
	HZ = HY + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = HZ
	if HZ != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ew:
	et = Fn7960(m, c5)
	a = m.M
	if et == 0 {
		fg = 230
		fh = c5
		fi = b0
		goto A
	}
	sv = 230
	H0 = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[124])))
	aEB = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[57])))
	H2 = 0
	dA = Fn7961(m, et, c5, H1, H1, aEB, H2)
	a = m.M
	if dA == H2 {
		rf = sv
		rg = et
		rh = c5
		ri = b0
		goto V
	}
	if c5 == b0 {
		goto qy
	}
	aEC = m.G1
	aED = m.Env.PyDict_SetItemString(m, dA, aEC+83216, b0)
	a = m.M
	if aED < 0 {
		L = sv
		N = et
		O = c5
		P = b0
		Q = dA
		goto e
	}
qy:
	H3 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < H3 {
		goto ex
	}
	H4 = H3 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = H4
	if H4 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ex:
	aEE = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	aEF = m.G9
	H5 = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[125])))
	H7 = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[69])))
	if aEE != aEF {
		goto qz
	}
	aEG = m.Env.PyDict_SetItem(m, dA, H7, H6)
	a = m.M
	H8 = aEG
qA:
	wC = 0
	if wC <= H8 {
		goto qB
	}
	zK = 231
	zL = et
	zM = c5
	zN = wC
	zO = dA
	goto aF
qz:
	aEH = m.Env.PyObject_SetItem(m, dA, H7, H6)
	a = m.M
	H8 = aEH
	goto qA
qB:
	aEI = m.G1
	aEJ = *(*int32)(unsafe.Add(a, uint32(aEI)+uint32(_consts[124])))
	g0 = Fn7962(m, et, aEJ, c5, dA)
	a = m.M
	if g0 == 0 {
		vi = sv
		vj = et
		vk = c5
		vl = wC
		vm = dA
		goto al
	}
	aEK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g0)
	a = m.M
	H9 = m.G1
	aEL = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[1])))
	aEM = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[124])))
	aEN = m.Env.PyDict_SetItem(m, aEL, aEM, g0)
	a = m.M
	if !(0 <= aEN) {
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
	Ia = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < Ia {
		goto ey
	}
	Ib = Ia + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = Ib
	if Ib != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
ey:
	Ic = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < Ic {
		goto ez
	}
	Id = Ic + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = Id
	if Id != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
ez:
	Ie = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < Ie {
		goto eA
	}
	If = Ie + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = If
	if If != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
eA:
	Ig = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < Ig {
		goto eB
	}
	Ih = Ig + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = Ih
	if Ih != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
eB:
	aEO = m.G1
	aEP = *(*int32)(unsafe.Add(a, uint32(aEO)+uint32(_consts[68])))
	lk = Fn7955(m, aEP)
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
	Ii = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < Ii {
		goto eC
	}
	Ij = Ii + -1
	*(*int32)(unsafe.Add(a, uint32(lk))) = Ij
	if Ij != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, lk)
	a = m.M
eC:
	Ik = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < Ik {
		goto qC
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = Ik + 1
qC:
	sx = 234
	cM = Fn7959(m, b1)
	a = m.M
	if cM == 0 {
		auY = sx
		zG = b1
		goto cJ
	}
	Il = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < Il {
		goto eD
	}
	Im = Il + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = Im
	if Im != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
eD:
	d3 = Fn7960(m, cM)
	a = m.M
	if d3 == 0 {
		rn = sx
		ro = b1
		rp = cM
		goto T
	}
	In = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[126])))
	aEQ = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[57])))
	Ip = 0
	bn = Fn7961(m, d3, cM, Io, Io, aEQ, Ip)
	a = m.M
	if bn == Ip {
		rb = sx
		rc = b1
		rd = d3
		re = cM
		goto W
	}
	if cM == b1 {
		goto qD
	}
	aER = m.G1
	aES = m.Env.PyDict_SetItemString(m, bn, aER+83216, b1)
	a = m.M
	if aES < 0 {
		eD = sx
		eE = b1
		eF = d3
		eG = bn
		eH = cM
		goto w
	}
qD:
	Iq = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < Iq {
		goto eE
	}
	Ir = Iq + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = Ir
	if Ir != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
eE:
	aET = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	aEU = m.G9
	Is = m.G1
	It = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[127])))
	Iu = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[69])))
	if aET != aEU {
		goto qE
	}
	aEV = m.Env.PyDict_SetItem(m, bn, Iu, It)
	a = m.M
	Iv = aEV
qF:
	Iw = 0
	if Iw <= Iv {
		goto qG
	}
	dn = 235
	do = d3
	dp = Iw
	dq = bn
	dr = cM
	goto p
qE:
	aEW = m.Env.PyObject_SetItem(m, bn, Iu, It)
	a = m.M
	Iv = aEW
	goto qF
qG:
	aEX = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	aEY = m.G9
	aEZ = m.G1
	Ix = *(*int32)(unsafe.Add(a, uint32(aEZ)+uint32(_consts[128])))
	if aEX != aEY {
		goto qH
	}
	aE0 = m.G30
	aE1 = m.Env.PyDict_SetItem(m, bn, Ix, aE0)
	a = m.M
	Iy = aE1
qI:
	wD = 0
	if wD <= Iy {
		goto qJ
	}
	dn = 236
	do = d3
	dp = wD
	dq = bn
	dr = cM
	goto p
qH:
	aE2 = m.G30
	aE3 = m.Env.PyObject_SetItem(m, bn, Ix, aE2)
	a = m.M
	Iy = aE3
	goto qI
qJ:
	aE4 = m.G1
	aE5 = *(*int32)(unsafe.Add(a, uint32(aE4)+uint32(_consts[126])))
	g1 = Fn7962(m, d3, aE5, cM, bn)
	a = m.M
	if g1 == 0 {
		dn = 234
		do = d3
		dp = wD
		dq = bn
		dr = cM
		goto p
	}
	aE6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g1)
	a = m.M
	Iz = 0
	IA = m.G1
	aE7 = *(*int32)(unsafe.Add(a, uint32(IA)+uint32(_consts[1])))
	aE8 = *(*int32)(unsafe.Add(a, uint32(IA)+uint32(_consts[126])))
	aE9 = m.Env.PyDict_SetItem(m, aE7, aE8, g1)
	a = m.M
	if !(Iz <= aE9) {
		j6 = 234
		j7 = g1
		j8 = d3
		j9 = Iz
		ka = bn
		kb = cM
		goto H
	}
	IB = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < IB {
		goto eF
	}
	IC = IB + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = IC
	if IC != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
eF:
	ID = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ID {
		goto eG
	}
	IE = ID + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = IE
	if IE != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
eG:
	IF = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < IF {
		goto eH
	}
	IG = IF + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = IG
	if IG != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
eH:
	IH = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < IH {
		goto eI
	}
	II = IH + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = II
	if II != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
eI:
	aFa = m.G1
	aFb = *(*int32)(unsafe.Add(a, uint32(aFa)+uint32(_consts[68])))
	ll = Fn7955(m, aFb)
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
		IJ = 0
		auO = IJ
		auP = ll
		auQ = IJ
		goto cM
	}
	IK = *(*int32)(unsafe.Add(a, uint32(ll)))
	if 1073741823 < IK {
		goto eJ
	}
	IL = IK + -1
	*(*int32)(unsafe.Add(a, uint32(ll))) = IL
	if IL != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, ll)
	a = m.M
eJ:
	IM = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < IM {
		goto qK
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = IM + 1
qK:
	bp = Fn7959(m, bo)
	a = m.M
	if bp == 0 {
		auO = bo
		auP = bo
		auQ = 0
		goto cM
	}
	IN = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < IN {
		goto eK
	}
	IO = IN + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = IO
	if IO != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
eK:
	IP = 239
	c6 = Fn7960(m, bp)
	a = m.M
	if c6 == 0 {
		fg = IP
		fh = bo
		fi = bp
		goto A
	}
	IQ = m.G1
	IR = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[129])))
	aFc = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[57])))
	IS = 0
	ah = Fn7961(m, c6, bp, IR, IR, aFc, IS)
	a = m.M
	if ah == IS {
		fc = IP
		fd = bo
		fe = bp
		ff = c6
		goto B
	}
	if bp == bo {
		goto qL
	}
	IT = 0
	aFd = m.G1
	aFe = m.Env.PyDict_SetItemString(m, ah, aFd+83216, bo)
	a = m.M
	if !(IT <= aFe) {
		j6 = 239
		j7 = ah
		j8 = bo
		j9 = IT
		ka = bp
		kb = c6
		goto H
	}
qL:
	IU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < IU {
		goto eL
	}
	IV = IU + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = IV
	if IV != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
eL:
	aFf = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aFg = m.G9
	IW = m.G1
	IX = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[130])))
	IY = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[69])))
	if aFf != aFg {
		goto qM
	}
	aFh = m.Env.PyDict_SetItem(m, ah, IY, IX)
	a = m.M
	IZ = aFh
qN:
	I0 = 0
	if I0 <= IZ {
		goto qO
	}
	q0 = 240
	q1 = ah
	q2 = I0
	q3 = bp
	q4 = c6
	goto Y
qM:
	aFi = m.Env.PyObject_SetItem(m, ah, IY, IX)
	a = m.M
	IZ = aFi
	goto qN
qO:
	aFj = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aFk = m.G9
	aFl = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(aFl)+uint32(_consts[131])))
	if aFj != aFk {
		goto qP
	}
	aFm = m.G5
	aFn = m.Env.PyDict_SetItem(m, ah, I1, aFm)
	a = m.M
	I2 = aFn
qQ:
	I3 = 0
	if I3 <= I2 {
		goto qR
	}
	q0 = 241
	q1 = ah
	q2 = I3
	q3 = bp
	q4 = c6
	goto Y
qP:
	aFo = m.G5
	aFp = m.Env.PyObject_SetItem(m, ah, I1, aFo)
	a = m.M
	I2 = aFp
	goto qQ
qR:
	aFq = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aFr = m.G9
	aFs = m.G1
	I4 = *(*int32)(unsafe.Add(a, uint32(aFs)+uint32(_consts[132])))
	if aFq != aFr {
		goto qS
	}
	aFt = m.G5
	aFu = m.Env.PyDict_SetItem(m, ah, I4, aFt)
	a = m.M
	I5 = aFu
qT:
	I6 = 0
	if I6 <= I5 {
		goto qU
	}
	q0 = 242
	q1 = ah
	q2 = I6
	q3 = bp
	q4 = c6
	goto Y
qS:
	aFv = m.G5
	aFw = m.Env.PyObject_SetItem(m, ah, I4, aFv)
	a = m.M
	I5 = aFw
	goto qT
qU:
	aFx = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aFy = m.G9
	aFz = m.G1
	I7 = *(*int32)(unsafe.Add(a, uint32(aFz)+uint32(_consts[133])))
	if aFx != aFy {
		goto qV
	}
	aFA = m.G5
	aFB = m.Env.PyDict_SetItem(m, ah, I7, aFA)
	a = m.M
	I8 = aFB
qW:
	wE = 0
	if wE <= I8 {
		goto qX
	}
	q0 = 243
	q1 = ah
	q2 = wE
	q3 = bp
	q4 = c6
	goto Y
qV:
	aFC = m.G5
	aFD = m.Env.PyObject_SetItem(m, ah, I7, aFC)
	a = m.M
	I8 = aFD
	goto qW
qX:
	I9 = 239
	aFE = m.G1
	aFF = *(*int32)(unsafe.Add(a, uint32(aFE)+uint32(_consts[129])))
	g2 = Fn7962(m, c6, aFF, bp, ah)
	a = m.M
	if g2 == 0 {
		zV = I9
		zW = ah
		zX = wE
		zY = bp
		zZ = c6
		goto aD
	}
	aFG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g2)
	a = m.M
	Ja = m.G1
	aFH = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[1])))
	aFI = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[129])))
	aFJ = m.Env.PyDict_SetItem(m, aFH, aFI, g2)
	a = m.M
	if !(0 <= aFJ) {
		Jb = 0
		y = I9
		z = ah
		A = g2
		B = Jb
		C = bp
		D = Jb
		E = c6
		goto d
	}
	Jc = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < Jc {
		goto eM
	}
	Jd = Jc + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = Jd
	if Jd != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
eM:
	Je = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < Je {
		goto eN
	}
	Jf = Je + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = Jf
	if Jf != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
eN:
	Jg = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < Jg {
		goto eO
	}
	Jh = Jg + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = Jh
	if Jh != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
eO:
	Ji = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < Ji {
		goto eP
	}
	Jj = Ji + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = Jj
	if Jj != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
eP:
	aFK = m.G1
	aFL = *(*int32)(unsafe.Add(a, uint32(aFK)+uint32(_consts[68])))
	lm = Fn7955(m, aFL)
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
		Jk = 0
		auL = Jk
		auM = Jk
		auN = lm
		goto cN
	}
	Jl = *(*int32)(unsafe.Add(a, uint32(lm)))
	if 1073741823 < Jl {
		goto eQ
	}
	Jm = Jl + -1
	*(*int32)(unsafe.Add(a, uint32(lm))) = Jm
	if Jm != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, lm)
	a = m.M
eQ:
	Jn = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < Jn {
		goto qY
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = Jn + 1
qY:
	aG = Fn7959(m, bq)
	a = m.M
	if aG == 0 {
		auL = bq
		auM = 0
		auN = bq
		goto cN
	}
	Jo = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < Jo {
		goto eR
	}
	Jp = Jo + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = Jp
	if Jp != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
eR:
	n3 = 246
	br = Fn7960(m, aG)
	a = m.M
	if br == 0 {
		rn = n3
		ro = aG
		rp = bq
		goto T
	}
	Jq = m.G1
	Jr = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[134])))
	aFM = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[57])))
	Js = 0
	ac = Fn7961(m, br, aG, Jr, Jr, aFM, Js)
	a = m.M
	if ac == Js {
		am = n3
		an = aG
		ao = br
		ap = bq
		goto g
	}
	if aG == bq {
		goto qZ
	}
	aFN = m.G1
	aFO = m.Env.PyDict_SetItemString(m, ac, aFN+83216, bq)
	a = m.M
	if aFO < 0 {
		L = n3
		N = aG
		O = ac
		P = br
		Q = bq
		goto e
	}
qZ:
	Jt = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < Jt {
		goto eS
	}
	Ju = Jt + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = Ju
	if Ju != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
eS:
	aFP = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aFQ = m.G9
	Jv = m.G1
	Jw = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[135])))
	Jx = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[69])))
	if aFP != aFQ {
		goto q0
	}
	aFR = m.Env.PyDict_SetItem(m, ac, Jx, Jw)
	a = m.M
	Jy = aFR
q1:
	Jz = 0
	if Jz <= Jy {
		goto q2
	}
	yC = 248
	yD = aG
	yE = ac
	yF = Jz
	yG = br
	goto aT
q0:
	aFS = m.Env.PyObject_SetItem(m, ac, Jx, Jw)
	a = m.M
	Jy = aFS
	goto q1
q2:
	wF = 0
	n4 = m.G1
	aFT = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[136])))
	aFU = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[57])))
	aFV = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[1])))
	aFW = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[137])))
	ln = Fn7957(m, n4+738720, wF, aFT, aFU, aFV, aFW)
	a = m.M
	if ln == wF {
		auK = wF
		goto cO
	}
	aFX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ln)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ln
	JA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = JA
	aFY = m.G1
	aFZ = *(*int32)(unsafe.Add(a, uint32(aFY)+uint32(_consts[83])))
	g3 = Fn7958(m, aFZ, b+100, -2147483647)
	a = m.M
	JB = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < JB {
		goto eT
	}
	JC = JB + -1
	*(*int32)(unsafe.Add(a, uint32(ln))) = JC
	if JC != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, ln)
	a = m.M
eT:
	if g3 == 0 {
		auK = JA
		goto cO
	}
	aF0 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aF1 = m.G9
	aF2 = m.G1
	JD = *(*int32)(unsafe.Add(a, uint32(aF2)+uint32(_consts[138])))
	if aF0 != aF1 {
		goto q3
	}
	aF3 = m.Env.PyDict_SetItem(m, ac, JD, g3)
	a = m.M
	JE = aF3
q4:
	if 0 <= JE {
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
	aF4 = m.Env.PyObject_SetItem(m, ac, JD, g3)
	a = m.M
	JE = aF4
	goto q4
q5:
	JF = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < JF {
		goto eU
	}
	JG = JF + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = JG
	if JG != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
eU:
	wG = 0
	n5 = m.G1
	aF5 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[139])))
	aF6 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[57])))
	aF7 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[1])))
	aF8 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[140])))
	lo = Fn7957(m, n5+738736, wG, aF5, aF6, aF7, aF8)
	a = m.M
	if lo == wG {
		auJ = wG
		goto cP
	}
	aF9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lo
	JH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = JH
	aGa = m.G1
	aGb = *(*int32)(unsafe.Add(a, uint32(aGa)+uint32(_consts[83])))
	g4 = Fn7958(m, aGb, b+100, -2147483647)
	a = m.M
	JI = *(*int32)(unsafe.Add(a, uint32(lo)))
	if 1073741823 < JI {
		goto eV
	}
	JJ = JI + -1
	*(*int32)(unsafe.Add(a, uint32(lo))) = JJ
	if JJ != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, lo)
	a = m.M
eV:
	if g4 == 0 {
		auJ = JH
		goto cP
	}
	aGc = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aGd = m.G9
	aGe = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(aGe)+uint32(_consts[141])))
	if aGc != aGd {
		goto q6
	}
	aGf = m.Env.PyDict_SetItem(m, ac, JK, g4)
	a = m.M
	JL = aGf
q7:
	if 0 <= JL {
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
	aGg = m.Env.PyObject_SetItem(m, ac, JK, g4)
	a = m.M
	JL = aGg
	goto q7
q8:
	JM = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < JM {
		goto eW
	}
	JN = JM + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = JN
	if JN != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
eW:
	wH = 0
	n6 = m.G1
	aGh = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[142])))
	aGi = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[57])))
	aGj = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[1])))
	aGk = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[143])))
	lp = Fn7957(m, n6+738752, wH, aGh, aGi, aGj, aGk)
	a = m.M
	if lp == wH {
		auI = wH
		goto cQ
	}
	aGl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lp
	JO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = JO
	aGm = m.G1
	aGn = *(*int32)(unsafe.Add(a, uint32(aGm)+uint32(_consts[83])))
	g5 = Fn7958(m, aGn, b+100, -2147483647)
	a = m.M
	JP = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < JP {
		goto eX
	}
	JQ = JP + -1
	*(*int32)(unsafe.Add(a, uint32(lp))) = JQ
	if JQ != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, lp)
	a = m.M
eX:
	if g5 == 0 {
		auI = JO
		goto cQ
	}
	aGo = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aGp = m.G9
	aGq = m.G1
	JR = *(*int32)(unsafe.Add(a, uint32(aGq)+uint32(_consts[144])))
	if aGo != aGp {
		goto q9
	}
	aGr = m.Env.PyDict_SetItem(m, ac, JR, g5)
	a = m.M
	JS = aGr
ra:
	if 0 <= JS {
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
	aGs = m.Env.PyObject_SetItem(m, ac, JR, g5)
	a = m.M
	JS = aGs
	goto ra
rb:
	JT = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < JT {
		goto eY
	}
	JU = JT + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = JU
	if JU != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
eY:
	aGt = m.G1
	aGu = *(*int32)(unsafe.Add(a, uint32(aGt)+uint32(_consts[134])))
	g6 = Fn7962(m, br, aGu, aG, ac)
	a = m.M
	if g6 == 0 {
		vc = n3
		vd = aG
		ve = ac
		vf = br
		goto am
	}
	aGv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g6)
	a = m.M
	JV = m.G1
	aGw = *(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[1])))
	aGx = *(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[134])))
	aGy = m.Env.PyDict_SetItem(m, aGw, aGx, g6)
	a = m.M
	if !(0 <= aGy) {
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
	JW = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < JW {
		goto eZ
	}
	JX = JW + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = JX
	if JX != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
eZ:
	JY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < JY {
		goto e0
	}
	JZ = JY + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = JZ
	if JZ != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
e0:
	J0 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < J0 {
		goto e1
	}
	J1 = J0 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = J1
	if J1 != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
e1:
	J2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < J2 {
		goto e2
	}
	J3 = J2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = J3
	if J3 != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
e2:
	aGz = m.G1
	aGA = *(*int32)(unsafe.Add(a, uint32(aGz)+uint32(_consts[134])))
	lq = Fn7955(m, aGA)
	a = m.M
	if lq == 0 {
		c = 1
		d = 273
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lq
	wI = 0
	J4 = 273
	b2 = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if b2 == wI {
		rk = J4
		rl = lq
		rm = wI
		goto U
	}
	J5 = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < J5 {
		goto e3
	}
	J6 = J5 + -1
	*(*int32)(unsafe.Add(a, uint32(lq))) = J6
	if J6 != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, lq)
	a = m.M
e3:
	J7 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < J7 {
		goto rc
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = J7 + 1
rc:
	a1 = Fn7959(m, b2)
	a = m.M
	if a1 == 0 {
		nq = J4
		ke = b2
		nr = wI
		goto O
	}
	J8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < J8 {
		goto e4
	}
	J9 = J8 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = J9
	if J9 != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
e4:
	cN = Fn7960(m, a1)
	a = m.M
	if cN == 0 {
		fg = 273
		fh = a1
		fi = b2
		goto A
	}
	sC = 273
	Ka = m.G1
	Kb = *(*int32)(unsafe.Add(a, uint32(Ka)+uint32(_consts[145])))
	aGB = *(*int32)(unsafe.Add(a, uint32(Ka)+uint32(_consts[57])))
	Kc = 0
	ar = Fn7961(m, cN, a1, Kb, Kb, aGB, Kc)
	a = m.M
	if ar == Kc {
		rf = sC
		rg = cN
		rh = a1
		ri = b2
		goto V
	}
	if a1 == b2 {
		goto rd
	}
	aGC = m.G1
	aGD = m.Env.PyDict_SetItemString(m, ar, aGC+83216, b2)
	a = m.M
	if aGD < 0 {
		L = sC
		N = cN
		O = a1
		P = b2
		Q = ar
		goto e
	}
rd:
	Kd = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < Kd {
		goto e5
	}
	Ke = Kd + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = Ke
	if Ke != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
e5:
	aGE = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	aGF = m.G9
	Kf = m.G1
	Kg = *(*int32)(unsafe.Add(a, uint32(Kf)+uint32(_consts[146])))
	Kh = *(*int32)(unsafe.Add(a, uint32(Kf)+uint32(_consts[69])))
	if aGE != aGF {
		goto re
	}
	aGG = m.Env.PyDict_SetItem(m, ar, Kh, Kg)
	a = m.M
	Ki = aGG
rf:
	Kj = 0
	if Kj <= Ki {
		goto rg
	}
	j1 = 275
	j2 = cN
	j3 = a1
	j4 = Kj
	j5 = ar
	goto I
re:
	aGH = m.Env.PyObject_SetItem(m, ar, Kh, Kg)
	a = m.M
	Ki = aGH
	goto rf
rg:
	Kk = 0
	n7 = m.G1
	aGI = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[147])))
	aGJ = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[57])))
	aGK = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[1])))
	aGL = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[148])))
	fv = Fn7957(m, n7+738768, Kk, aGI, aGJ, aGK, aGL)
	a = m.M
	if fv == 0 {
		L = 277
		N = cN
		O = a1
		P = Kk
		Q = ar
		goto e
	}
	aGM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fv)
	a = m.M
	aGN = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	aGO = m.G9
	aGP = m.G1
	Kl = *(*int32)(unsafe.Add(a, uint32(aGP)+uint32(_consts[77])))
	if aGN != aGO {
		goto rh
	}
	aGQ = m.Env.PyDict_SetItem(m, ar, Kl, fv)
	a = m.M
	Km = aGQ
ri:
	if 0 <= Km {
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
	aGR = m.Env.PyObject_SetItem(m, ar, Kl, fv)
	a = m.M
	Km = aGR
	goto ri
rj:
	Kn = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < Kn {
		goto e6
	}
	Ko = Kn + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = Ko
	if Ko != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
e6:
	wJ = 0
	n8 = m.G1
	aGS = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[149])))
	aGT = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[57])))
	aGU = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[1])))
	aGV = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[150])))
	lr = Fn7957(m, n8+738784, wJ, aGS, aGT, aGU, aGV)
	a = m.M
	if lr == wJ {
		auF = wJ
		goto cR
	}
	aGW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lr
	Kp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Kp
	aGX = m.G1
	aGY = *(*int32)(unsafe.Add(a, uint32(aGX)+uint32(_consts[83])))
	g7 = Fn7958(m, aGY, b+100, -2147483647)
	a = m.M
	Kq = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < Kq {
		goto e7
	}
	Kr = Kq + -1
	*(*int32)(unsafe.Add(a, uint32(lr))) = Kr
	if Kr != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, lr)
	a = m.M
e7:
	if g7 == 0 {
		auF = Kp
		goto cR
	}
	aGZ = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	aG0 = m.G9
	aG1 = m.G1
	Ks = *(*int32)(unsafe.Add(a, uint32(aG1)+uint32(_consts[84])))
	if aGZ != aG0 {
		goto rk
	}
	aG2 = m.Env.PyDict_SetItem(m, ar, Ks, g7)
	a = m.M
	Kt = aG2
rl:
	if 0 <= Kt {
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
	aG3 = m.Env.PyObject_SetItem(m, ar, Ks, g7)
	a = m.M
	Kt = aG3
	goto rl
rm:
	Ku = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < Ku {
		goto e8
	}
	Kv = Ku + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = Kv
	if Kv != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
e8:
	aG4 = m.G1
	aG5 = *(*int32)(unsafe.Add(a, uint32(aG4)+uint32(_consts[145])))
	g8 = Fn7962(m, cN, aG5, a1, ar)
	a = m.M
	if g8 == 0 {
		u8 = sC
		u9 = cN
		va = a1
		vb = ar
		goto an
	}
	aG6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g8)
	a = m.M
	Kw = m.G1
	aG7 = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[1])))
	aG8 = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[145])))
	aG9 = m.Env.PyDict_SetItem(m, aG7, aG8, g8)
	a = m.M
	if !(0 <= aG9) {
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
	Kx = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < Kx {
		goto e9
	}
	Ky = Kx + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = Ky
	if Ky != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
e9:
	Kz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < Kz {
		goto fa
	}
	KA = Kz + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = KA
	if KA != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
fa:
	KB = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < KB {
		goto fb
	}
	KC = KB + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = KC
	if KC != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
fb:
	KD = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < KD {
		goto fc
	}
	KE = KD + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = KE
	if KE != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
fc:
	aHa = m.G1
	aHb = *(*int32)(unsafe.Add(a, uint32(aHa)+uint32(_consts[111])))
	ls = Fn7955(m, aHb)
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
	KF = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < KF {
		goto fd
	}
	KG = KF + -1
	*(*int32)(unsafe.Add(a, uint32(ls))) = KG
	if KG != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, ls)
	a = m.M
fd:
	KH = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < KH {
		goto rn
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = KH + 1
rn:
	sG = 285
	az = Fn7959(m, b3)
	a = m.M
	if az == 0 {
		qZ = sG
		np = b3
		goto Z
	}
	KI = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < KI {
		goto fe
	}
	KJ = KI + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = KJ
	if KJ != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
fe:
	aN = Fn7960(m, az)
	a = m.M
	if aN == 0 {
		gf = sG
		gg = b3
		gh = az
		goto D
	}
	KK = m.G1
	KL = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[151])))
	aHc = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[57])))
	KM = 0
	R = Fn7961(m, aN, az, KL, KL, aHc, KM)
	a = m.M
	if R == KM {
		rb = sG
		rc = b3
		rd = aN
		re = az
		goto W
	}
	if az == b3 {
		goto ro
	}
	aHd = m.G1
	aHe = m.Env.PyDict_SetItemString(m, R, aHd+83216, b3)
	a = m.M
	if aHe < 0 {
		eD = sG
		eE = b3
		eF = aN
		eG = R
		eH = az
		goto w
	}
ro:
	KN = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < KN {
		goto ff
	}
	KO = KN + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = KO
	if KO != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ff:
	aHf = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aHg = m.G9
	KP = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(KP)+uint32(_consts[152])))
	KR = *(*int32)(unsafe.Add(a, uint32(KP)+uint32(_consts[69])))
	if aHf != aHg {
		goto rp
	}
	aHh = m.Env.PyDict_SetItem(m, R, KR, KQ)
	a = m.M
	KS = aHh
rq:
	KT = 0
	if KT <= KS {
		goto rr
	}
	dn = 287
	do = aN
	dp = KT
	dq = R
	dr = az
	goto p
rp:
	aHi = m.Env.PyObject_SetItem(m, R, KR, KQ)
	a = m.M
	KS = aHi
	goto rq
rr:
	KU = 0
	n9 = m.G1
	aHj = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[153])))
	aHk = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[57])))
	aHl = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[1])))
	aHm = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[154])))
	fw = Fn7957(m, n9+738800, KU, aHj, aHk, aHl, aHm)
	a = m.M
	if fw == 0 {
		dn = 289
		do = aN
		dp = KU
		dq = R
		dr = az
		goto p
	}
	aHn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fw)
	a = m.M
	aHo = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aHp = m.G9
	aHq = m.G1
	KV = *(*int32)(unsafe.Add(a, uint32(aHq)+uint32(_consts[77])))
	if aHo != aHp {
		goto rs
	}
	aHr = m.Env.PyDict_SetItem(m, R, KV, fw)
	a = m.M
	KW = aHr
rt:
	KX = 0
	if KX <= KW {
		goto ru
	}
	cG = 289
	cH = fw
	cI = aN
	cJ = R
	cK = KX
	cL = az
	goto m
rs:
	aHs = m.Env.PyObject_SetItem(m, R, KV, fw)
	a = m.M
	KW = aHs
	goto rt
ru:
	KY = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < KY {
		goto fg
	}
	KZ = KY + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = KZ
	if KZ != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
fg:
	K0 = 0
	oa = m.G1
	aHt = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[155])))
	aHu = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[57])))
	aHv = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[1])))
	aHw = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[156])))
	fx = Fn7957(m, oa+738816, K0, aHt, aHu, aHv, aHw)
	a = m.M
	if fx == 0 {
		dn = 296
		do = aN
		dp = K0
		dq = R
		dr = az
		goto p
	}
	aHx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fx)
	a = m.M
	aHy = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aHz = m.G9
	aHA = m.G1
	K1 = *(*int32)(unsafe.Add(a, uint32(aHA)+uint32(_consts[157])))
	if aHy != aHz {
		goto rv
	}
	aHB = m.Env.PyDict_SetItem(m, R, K1, fx)
	a = m.M
	K2 = aHB
rw:
	K3 = 0
	if K3 <= K2 {
		goto rx
	}
	cG = 296
	cH = fx
	cI = aN
	cJ = R
	cK = K3
	cL = az
	goto m
rv:
	aHC = m.Env.PyObject_SetItem(m, R, K1, fx)
	a = m.M
	K2 = aHC
	goto rw
rx:
	K4 = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < K4 {
		goto fh
	}
	K5 = K4 + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = K5
	if K5 != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
fh:
	ob = m.G1
	K6 = 0
	aHD = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[158])))
	aHE = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[57])))
	aHF = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[1])))
	aHG = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[159])))
	lt = Fn7957(m, ob+738832, K6, aHD, aHE, aHF, aHG)
	a = m.M
	if lt == K6 {
		goto cS
	}
	aHH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lt
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aHI = m.G1
	aHJ = *(*int32)(unsafe.Add(a, uint32(aHI)+uint32(_consts[83])))
	g9 = Fn7958(m, aHJ, b+100, -2147483647)
	a = m.M
	K7 = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < K7 {
		goto fi
	}
	K8 = K7 + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = K8
	if K8 != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
fi:
	if g9 == 0 {
		goto cS
	}
	aHK = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aHL = m.G9
	aHM = m.G1
	K9 = *(*int32)(unsafe.Add(a, uint32(aHM)+uint32(_consts[138])))
	if aHK != aHL {
		goto ry
	}
	aHN = m.Env.PyDict_SetItem(m, R, K9, g9)
	a = m.M
	La = aHN
rz:
	Lb = 0
	if Lb <= La {
		goto rA
	}
	cG = 303
	cH = g9
	cI = aN
	cJ = R
	cK = Lb
	cL = az
	goto m
ry:
	aHO = m.Env.PyObject_SetItem(m, R, K9, g9)
	a = m.M
	La = aHO
	goto rz
rA:
	Lc = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < Lc {
		goto fj
	}
	Ld = Lc + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = Ld
	if Ld != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
fj:
	oc = m.G1
	Le = 0
	aHP = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[160])))
	aHQ = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[57])))
	aHR = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[1])))
	aHS = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[161])))
	lu = Fn7957(m, oc+738848, Le, aHP, aHQ, aHR, aHS)
	a = m.M
	if lu == Le {
		goto cT
	}
	aHT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lu
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aHU = m.G1
	aHV = *(*int32)(unsafe.Add(a, uint32(aHU)+uint32(_consts[83])))
	ha = Fn7958(m, aHV, b+100, -2147483647)
	a = m.M
	Lf = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < Lf {
		goto fk
	}
	Lg = Lf + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = Lg
	if Lg != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
fk:
	if ha == 0 {
		goto cT
	}
	aHW = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aHX = m.G9
	aHY = m.G1
	Lh = *(*int32)(unsafe.Add(a, uint32(aHY)+uint32(_consts[94])))
	if aHW != aHX {
		goto rB
	}
	aHZ = m.Env.PyDict_SetItem(m, R, Lh, ha)
	a = m.M
	Li = aHZ
rC:
	Lj = 0
	if Lj <= Li {
		goto rD
	}
	cG = 307
	cH = ha
	cI = aN
	cJ = R
	cK = Lj
	cL = az
	goto m
rB:
	aH0 = m.Env.PyObject_SetItem(m, R, Lh, ha)
	a = m.M
	Li = aH0
	goto rC
rD:
	Lk = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < Lk {
		goto fl
	}
	Ll = Lk + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = Ll
	if Ll != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
fl:
	aH1 = m.G1
	aH2 = *(*int32)(unsafe.Add(a, uint32(aH1)+uint32(_consts[151])))
	hb = Fn7962(m, aN, aH2, az, R)
	a = m.M
	if hb == 0 {
		dn = 285
		do = aN
		dp = 0
		dq = R
		dr = az
		goto p
	}
	aH3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hb)
	a = m.M
	Lm = 0
	Ln = m.G1
	aH4 = *(*int32)(unsafe.Add(a, uint32(Ln)+uint32(_consts[1])))
	aH5 = *(*int32)(unsafe.Add(a, uint32(Ln)+uint32(_consts[151])))
	aH6 = m.Env.PyDict_SetItem(m, aH4, aH5, hb)
	a = m.M
	if !(Lm <= aH6) {
		cG = 285
		cH = hb
		cI = aN
		cJ = R
		cK = Lm
		cL = az
		goto m
	}
	Lo = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < Lo {
		goto fm
	}
	Lp = Lo + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = Lp
	if Lp != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
fm:
	Lq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < Lq {
		goto fn
	}
	Lr = Lq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = Lr
	if Lr != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
fn:
	Ls = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < Ls {
		goto fo
	}
	Lt = Ls + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = Lt
	if Lt != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
fo:
	Lu = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < Lu {
		goto fp
	}
	Lv = Lu + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = Lv
	if Lv != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
fp:
	aH7 = m.G1
	aH8 = *(*int32)(unsafe.Add(a, uint32(aH7)+uint32(_consts[68])))
	lv = Fn7955(m, aH8)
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
		Lw = 0
		auA = Lw
		auB = lv
		auC = Lw
		goto cU
	}
	Lx = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < Lx {
		goto fq
	}
	Ly = Lx + -1
	*(*int32)(unsafe.Add(a, uint32(lv))) = Ly
	if Ly != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, lv)
	a = m.M
fq:
	Lz = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < Lz {
		goto rE
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = Lz + 1
rE:
	as = Fn7959(m, bs)
	a = m.M
	if as == 0 {
		auA = bs
		auB = bs
		auC = 0
		goto cU
	}
	LA = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < LA {
		goto fr
	}
	LB = LA + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = LB
	if LB != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
fr:
	LC = 311
	aH = Fn7960(m, as)
	a = m.M
	if aH == 0 {
		fg = LC
		fh = bs
		fi = as
		goto A
	}
	LD = m.G1
	LE = *(*int32)(unsafe.Add(a, uint32(LD)+uint32(_consts[162])))
	aH9 = *(*int32)(unsafe.Add(a, uint32(LD)+uint32(_consts[57])))
	LF = 0
	T = Fn7961(m, aH, as, LE, LE, aH9, LF)
	a = m.M
	if T == LF {
		fc = LC
		fd = bs
		fe = as
		ff = aH
		goto B
	}
	if as == bs {
		goto rF
	}
	LG = 0
	aIa = m.G1
	aIb = m.Env.PyDict_SetItemString(m, T, aIa+83216, bs)
	a = m.M
	if !(LG <= aIb) {
		cG = 311
		cH = T
		cI = bs
		cJ = as
		cK = LG
		cL = aH
		goto m
	}
rF:
	LH = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < LH {
		goto fs
	}
	LI = LH + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = LI
	if LI != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
fs:
	aIc = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aId = m.G9
	LJ = m.G1
	LK = *(*int32)(unsafe.Add(a, uint32(LJ)+uint32(_consts[163])))
	LL = *(*int32)(unsafe.Add(a, uint32(LJ)+uint32(_consts[69])))
	if aIc != aId {
		goto rG
	}
	aIe = m.Env.PyDict_SetItem(m, T, LL, LK)
	a = m.M
	LM = aIe
rH:
	LN = 0
	if LN <= LM {
		goto rI
	}
	q5 = 313
	q6 = T
	q7 = 0
	q8 = as
	q9 = LN
	ra = aH
	goto X
rG:
	aIf = m.Env.PyObject_SetItem(m, T, LL, LK)
	a = m.M
	LM = aIf
	goto rH
rI:
	wK = 315
	od = m.G1
	LO = 0
	aIg = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[164])))
	aIh = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[57])))
	aIi = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[1])))
	aIj = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[165])))
	lw = Fn7957(m, od+738864, LO, aIg, aIh, aIi, aIj)
	a = m.M
	if lw == LO {
		am = wK
		an = T
		ao = as
		ap = aH
		goto g
	}
	aIk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lw
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aIl = m.G1
	aIm = *(*int32)(unsafe.Add(a, uint32(aIl)+uint32(_consts[83])))
	hc = Fn7958(m, aIm, b+100, -2147483647)
	a = m.M
	LP = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < LP {
		goto ft
	}
	LQ = LP + -1
	*(*int32)(unsafe.Add(a, uint32(lw))) = LQ
	if LQ != 0 {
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
	aIn = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aIo = m.G9
	aIp = m.G1
	LR = *(*int32)(unsafe.Add(a, uint32(aIp)+uint32(_consts[166])))
	if aIn != aIo {
		goto rJ
	}
	aIq = m.Env.PyDict_SetItem(m, T, LR, hc)
	a = m.M
	LS = aIq
rK:
	if 0 <= LS {
		goto rL
	}
	LT = 0
	y = wK
	z = T
	A = hc
	B = LT
	C = as
	D = LT
	E = aH
	goto d
rJ:
	aIr = m.Env.PyObject_SetItem(m, T, LR, hc)
	a = m.M
	LS = aIr
	goto rK
rL:
	LU = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < LU {
		goto fu
	}
	LV = LU + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = LV
	if LV != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
fu:
	wL = 319
	oe = m.G1
	LW = 0
	aIs = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[167])))
	aIt = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[57])))
	aIu = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[1])))
	aIv = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[168])))
	lx = Fn7957(m, oe+738880, LW, aIs, aIt, aIu, aIv)
	a = m.M
	if lx == LW {
		am = wL
		an = T
		ao = as
		ap = aH
		goto g
	}
	aIw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lx
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aIx = m.G1
	aIy = *(*int32)(unsafe.Add(a, uint32(aIx)+uint32(_consts[83])))
	hd = Fn7958(m, aIy, b+100, -2147483647)
	a = m.M
	LX = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < LX {
		goto fv
	}
	LY = LX + -1
	*(*int32)(unsafe.Add(a, uint32(lx))) = LY
	if LY != 0 {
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
	aIz = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aIA = m.G9
	aIB = m.G1
	LZ = *(*int32)(unsafe.Add(a, uint32(aIB)+uint32(_consts[169])))
	if aIz != aIA {
		goto rM
	}
	aIC = m.Env.PyDict_SetItem(m, T, LZ, hd)
	a = m.M
	L0 = aIC
rN:
	if 0 <= L0 {
		goto rO
	}
	L3 = 0
	y = wL
	z = T
	A = hd
	B = L3
	C = as
	D = L3
	E = aH
	goto d
rM:
	aID = m.Env.PyObject_SetItem(m, T, LZ, hd)
	a = m.M
	L0 = aID
	goto rN
rO:
	L5 = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < L5 {
		goto fw
	}
	L7 = L5 + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = L7
	if L7 != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
fw:
	wM = 324
	of = m.G1
	Ma = 0
	aIE = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[170])))
	aIF = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[57])))
	aIG = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[1])))
	aIH = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[171])))
	ly = Fn7957(m, of+738896, Ma, aIE, aIF, aIG, aIH)
	a = m.M
	if ly == Ma {
		am = wM
		an = T
		ao = as
		ap = aH
		goto g
	}
	aII = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ly)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ly
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aIJ = m.G1
	aIK = *(*int32)(unsafe.Add(a, uint32(aIJ)+uint32(_consts[83])))
	he = Fn7958(m, aIK, b+100, -2147483647)
	a = m.M
	Mb = *(*int32)(unsafe.Add(a, uint32(ly)))
	if 1073741823 < Mb {
		goto fx
	}
	Mc = Mb + -1
	*(*int32)(unsafe.Add(a, uint32(ly))) = Mc
	if Mc != 0 {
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
	aIL = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aIM = m.G9
	aIN = m.G1
	Md = *(*int32)(unsafe.Add(a, uint32(aIN)+uint32(_consts[172])))
	if aIL != aIM {
		goto rP
	}
	aIO = m.Env.PyDict_SetItem(m, T, Md, he)
	a = m.M
	Me = aIO
rQ:
	if 0 <= Me {
		goto rR
	}
	Mf = 0
	y = wM
	z = T
	A = he
	B = Mf
	C = as
	D = Mf
	E = aH
	goto d
rP:
	aIP = m.Env.PyObject_SetItem(m, T, Md, he)
	a = m.M
	Me = aIP
	goto rQ
rR:
	Mg = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < Mg {
		goto fy
	}
	Mh = Mg + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = Mh
	if Mh != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
fy:
	Mi = 311
	aIQ = m.G1
	aIR = *(*int32)(unsafe.Add(a, uint32(aIQ)+uint32(_consts[162])))
	hf = Fn7962(m, aH, aIR, as, T)
	a = m.M
	if hf == 0 {
		zv = Mi
		zw = T
		zx = as
		zy = aH
		goto aH
	}
	aIS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hf)
	a = m.M
	Mj = m.G1
	aIT = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[1])))
	aIU = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[162])))
	aIV = m.Env.PyDict_SetItem(m, aIT, aIU, hf)
	a = m.M
	if !(0 <= aIV) {
		Mk = 0
		y = Mi
		z = T
		A = hf
		B = Mk
		C = as
		D = Mk
		E = aH
		goto d
	}
	Ml = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < Ml {
		goto fz
	}
	Mm = Ml + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = Mm
	if Mm != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
fz:
	Mn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < Mn {
		goto fA
	}
	Mo = Mn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = Mo
	if Mo != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
fA:
	Mp = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < Mp {
		goto fB
	}
	Mq = Mp + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = Mq
	if Mq != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
fB:
	Mr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < Mr {
		goto fC
	}
	Ms = Mr + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = Ms
	if Ms != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
fC:
	aIW = m.G1
	aIX = *(*int32)(unsafe.Add(a, uint32(aIW)+uint32(_consts[68])))
	lz = Fn7955(m, aIX)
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
		Mt = 0
		auw = Mt
		aux = Mt
		auy = lz
		goto cV
	}
	Mu = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < Mu {
		goto fD
	}
	Mv = Mu + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = Mv
	if Mv != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
fD:
	Mw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < Mw {
		goto rS
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = Mw + 1
rS:
	aI = Fn7959(m, bt)
	a = m.M
	if aI == 0 {
		auw = bt
		aux = 0
		auy = bt
		goto cV
	}
	Mx = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < Mx {
		goto fE
	}
	My = Mx + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = My
	if My != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
fE:
	og = 330
	bu = Fn7960(m, aI)
	a = m.M
	if bu == 0 {
		gf = og
		gg = aI
		gh = bt
		goto D
	}
	Mz = m.G1
	MA = *(*int32)(unsafe.Add(a, uint32(Mz)+uint32(_consts[173])))
	aIY = *(*int32)(unsafe.Add(a, uint32(Mz)+uint32(_consts[57])))
	MB = 0
	ad = Fn7961(m, bu, aI, MA, MA, aIY, MB)
	a = m.M
	if ad == MB {
		am = og
		an = aI
		ao = bu
		ap = bt
		goto g
	}
	if aI == bt {
		goto rT
	}
	aIZ = m.G1
	aI0 = m.Env.PyDict_SetItemString(m, ad, aIZ+83216, bt)
	a = m.M
	if aI0 < 0 {
		L = og
		N = aI
		O = ad
		P = bu
		Q = bt
		goto e
	}
rT:
	MC = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < MC {
		goto fF
	}
	MD = MC + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = MD
	if MD != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
fF:
	aI1 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aI2 = m.G9
	ME = m.G1
	MF = *(*int32)(unsafe.Add(a, uint32(ME)+uint32(_consts[174])))
	MG = *(*int32)(unsafe.Add(a, uint32(ME)+uint32(_consts[69])))
	if aI1 != aI2 {
		goto rU
	}
	aI3 = m.Env.PyDict_SetItem(m, ad, MG, MF)
	a = m.M
	MH = aI3
rV:
	MI = 0
	if MI <= MH {
		goto rW
	}
	gi = 332
	gj = aI
	gk = ad
	gl = 0
	gm = bu
	gn = MI
	goto F
rU:
	aI4 = m.Env.PyObject_SetItem(m, ad, MG, MF)
	a = m.M
	MH = aI4
	goto rV
rW:
	wN = 0
	oh = m.G1
	aI5 = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[175])))
	aI6 = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[57])))
	aI7 = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[1])))
	aI8 = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[176])))
	lA = Fn7957(m, oh+738912, wN, aI5, aI6, aI7, aI8)
	a = m.M
	if lA == wN {
		auv = wN
		goto cW
	}
	aI9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lA
	MJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = MJ
	aJa = m.G1
	aJb = *(*int32)(unsafe.Add(a, uint32(aJa)+uint32(_consts[83])))
	hg = Fn7958(m, aJb, b+100, -2147483647)
	a = m.M
	MK = *(*int32)(unsafe.Add(a, uint32(lA)))
	if 1073741823 < MK {
		goto fG
	}
	ML = MK + -1
	*(*int32)(unsafe.Add(a, uint32(lA))) = ML
	if ML != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, lA)
	a = m.M
fG:
	if hg == 0 {
		auv = MJ
		goto cW
	}
	aJc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aJd = m.G9
	aJe = m.G1
	MM = *(*int32)(unsafe.Add(a, uint32(aJe)+uint32(_consts[177])))
	if aJc != aJd {
		goto rX
	}
	aJf = m.Env.PyDict_SetItem(m, ad, MM, hg)
	a = m.M
	MN = aJf
rY:
	if 0 <= MN {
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
	aJg = m.Env.PyObject_SetItem(m, ad, MM, hg)
	a = m.M
	MN = aJg
	goto rY
rZ:
	MO = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < MO {
		goto fH
	}
	MP = MO + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = MP
	if MP != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
fH:
	wO = 0
	oi = m.G1
	aJh = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[178])))
	aJi = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[57])))
	aJj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[1])))
	aJk = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[179])))
	lB = Fn7957(m, oi+738928, wO, aJh, aJi, aJj, aJk)
	a = m.M
	if lB == wO {
		auu = wO
		goto cX
	}
	aJl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lB
	MQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = MQ
	aJm = m.G1
	aJn = *(*int32)(unsafe.Add(a, uint32(aJm)+uint32(_consts[83])))
	hh = Fn7958(m, aJn, b+100, -2147483647)
	a = m.M
	MR = *(*int32)(unsafe.Add(a, uint32(lB)))
	if 1073741823 < MR {
		goto fI
	}
	MS = MR + -1
	*(*int32)(unsafe.Add(a, uint32(lB))) = MS
	if MS != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, lB)
	a = m.M
fI:
	if hh == 0 {
		auu = MQ
		goto cX
	}
	aJo = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aJp = m.G9
	aJq = m.G1
	MT = *(*int32)(unsafe.Add(a, uint32(aJq)+uint32(_consts[169])))
	if aJo != aJp {
		goto r0
	}
	aJr = m.Env.PyDict_SetItem(m, ad, MT, hh)
	a = m.M
	MU = aJr
r1:
	if 0 <= MU {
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
	aJs = m.Env.PyObject_SetItem(m, ad, MT, hh)
	a = m.M
	MU = aJs
	goto r1
r2:
	MV = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < MV {
		goto fJ
	}
	MW = MV + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = MW
	if MW != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
fJ:
	wP = 0
	oj = m.G1
	aJt = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[180])))
	aJu = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[57])))
	aJv = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[1])))
	aJw = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[181])))
	lC = Fn7957(m, oj+738944, wP, aJt, aJu, aJv, aJw)
	a = m.M
	if lC == wP {
		aut = wP
		goto cY
	}
	aJx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lC
	MX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = MX
	aJy = m.G1
	aJz = *(*int32)(unsafe.Add(a, uint32(aJy)+uint32(_consts[83])))
	hi = Fn7958(m, aJz, b+100, -2147483647)
	a = m.M
	MY = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < MY {
		goto fK
	}
	MZ = MY + -1
	*(*int32)(unsafe.Add(a, uint32(lC))) = MZ
	if MZ != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, lC)
	a = m.M
fK:
	if hi == 0 {
		aut = MX
		goto cY
	}
	aJA = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aJB = m.G9
	aJC = m.G1
	M0 = *(*int32)(unsafe.Add(a, uint32(aJC)+uint32(_consts[172])))
	if aJA != aJB {
		goto r3
	}
	aJD = m.Env.PyDict_SetItem(m, ad, M0, hi)
	a = m.M
	M1 = aJD
r4:
	if 0 <= M1 {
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
	aJE = m.Env.PyObject_SetItem(m, ad, M0, hi)
	a = m.M
	M1 = aJE
	goto r4
r5:
	M2 = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < M2 {
		goto fL
	}
	M3 = M2 + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = M3
	if M3 != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
fL:
	aJF = m.G1
	aJG = *(*int32)(unsafe.Add(a, uint32(aJF)+uint32(_consts[173])))
	hj = Fn7962(m, bu, aJG, aI, ad)
	a = m.M
	if hj == 0 {
		vc = og
		vd = aI
		ve = ad
		vf = bu
		goto am
	}
	aJH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hj)
	a = m.M
	M4 = m.G1
	aJI = *(*int32)(unsafe.Add(a, uint32(M4)+uint32(_consts[1])))
	aJJ = *(*int32)(unsafe.Add(a, uint32(M4)+uint32(_consts[173])))
	aJK = m.Env.PyDict_SetItem(m, aJI, aJJ, hj)
	a = m.M
	if !(0 <= aJK) {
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
	M5 = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < M5 {
		goto fM
	}
	M6 = M5 + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = M6
	if M6 != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
fM:
	M7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < M7 {
		goto fN
	}
	M8 = M7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = M8
	if M8 != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
fN:
	M9 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < M9 {
		goto fO
	}
	Na = M9 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = Na
	if Na != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
fO:
	Nb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < Nb {
		goto fP
	}
	Nc = Nb + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = Nc
	if Nc != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
fP:
	aJL = m.G1
	aJM = *(*int32)(unsafe.Add(a, uint32(aJL)+uint32(_consts[68])))
	lD = Fn7955(m, aJM)
	a = m.M
	if lD == 0 {
		c = 1
		d = 355
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lD
	wQ = 0
	Nd = 355
	b4 = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if b4 == wQ {
		rk = Nd
		rl = lD
		rm = wQ
		goto U
	}
	Ne = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < Ne {
		goto fQ
	}
	Nf = Ne + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = Nf
	if Nf != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, lD)
	a = m.M
fQ:
	Ng = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < Ng {
		goto r6
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = Ng + 1
r6:
	a2 = Fn7959(m, b4)
	a = m.M
	if a2 == 0 {
		nq = Nd
		ke = b4
		nr = wQ
		goto O
	}
	Nh = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < Nh {
		goto fR
	}
	Ni = Nh + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = Ni
	if Ni != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
fR:
	cO = Fn7960(m, a2)
	a = m.M
	if cO == 0 {
		fg = 355
		fh = a2
		fi = b4
		goto A
	}
	sL = 355
	Nj = m.G1
	Nk = *(*int32)(unsafe.Add(a, uint32(Nj)+uint32(_consts[182])))
	aJN = *(*int32)(unsafe.Add(a, uint32(Nj)+uint32(_consts[57])))
	Nl = 0
	at = Fn7961(m, cO, a2, Nk, Nk, aJN, Nl)
	a = m.M
	if at == Nl {
		rf = sL
		rg = cO
		rh = a2
		ri = b4
		goto V
	}
	if a2 == b4 {
		goto r7
	}
	aJO = m.G1
	aJP = m.Env.PyDict_SetItemString(m, at, aJO+83216, b4)
	a = m.M
	if aJP < 0 {
		L = sL
		N = cO
		O = a2
		P = b4
		Q = at
		goto e
	}
r7:
	Nm = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < Nm {
		goto fS
	}
	Nn = Nm + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = Nn
	if Nn != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
fS:
	aJQ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	aJR = m.G9
	No = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(No)+uint32(_consts[183])))
	Nq = *(*int32)(unsafe.Add(a, uint32(No)+uint32(_consts[69])))
	if aJQ != aJR {
		goto r8
	}
	aJS = m.Env.PyDict_SetItem(m, at, Nq, Np)
	a = m.M
	Nr = aJS
r9:
	Ns = 0
	if Ns <= Nr {
		goto sa
	}
	j1 = 357
	j2 = cO
	j3 = a2
	j4 = Ns
	j5 = at
	goto I
r8:
	aJT = m.Env.PyObject_SetItem(m, at, Nq, Np)
	a = m.M
	Nr = aJT
	goto r9
sa:
	wR = 0
	ok = m.G1
	aJU = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[184])))
	aJV = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[57])))
	aJW = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[1])))
	aJX = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[185])))
	lE = Fn7957(m, ok+738960, wR, aJU, aJV, aJW, aJX)
	a = m.M
	if lE == wR {
		aus = wR
		goto cZ
	}
	aJY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lE
	Nt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Nt
	aJZ = m.G1
	aJ0 = *(*int32)(unsafe.Add(a, uint32(aJZ)+uint32(_consts[83])))
	hk = Fn7958(m, aJ0, b+100, -2147483647)
	a = m.M
	Nu = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < Nu {
		goto fT
	}
	Nv = Nu + -1
	*(*int32)(unsafe.Add(a, uint32(lE))) = Nv
	if Nv != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, lE)
	a = m.M
fT:
	if hk == 0 {
		aus = Nt
		goto cZ
	}
	aJ1 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	aJ2 = m.G9
	aJ3 = m.G1
	Nw = *(*int32)(unsafe.Add(a, uint32(aJ3)+uint32(_consts[169])))
	if aJ1 != aJ2 {
		goto sb
	}
	aJ4 = m.Env.PyDict_SetItem(m, at, Nw, hk)
	a = m.M
	Nx = aJ4
sc:
	if 0 <= Nx {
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
	aJ5 = m.Env.PyObject_SetItem(m, at, Nw, hk)
	a = m.M
	Nx = aJ5
	goto sc
sd:
	Ny = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < Ny {
		goto fU
	}
	Nz = Ny + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = Nz
	if Nz != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
fU:
	wS = 0
	ol = m.G1
	aJ6 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[186])))
	aJ7 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[57])))
	aJ8 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[1])))
	aJ9 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[187])))
	lF = Fn7957(m, ol+738976, wS, aJ6, aJ7, aJ8, aJ9)
	a = m.M
	if lF == wS {
		aur = wS
		goto c0
	}
	aKa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lF
	NA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = NA
	aKb = m.G1
	aKc = *(*int32)(unsafe.Add(a, uint32(aKb)+uint32(_consts[83])))
	hl = Fn7958(m, aKc, b+100, -2147483647)
	a = m.M
	NB = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < NB {
		goto fV
	}
	NC = NB + -1
	*(*int32)(unsafe.Add(a, uint32(lF))) = NC
	if NC != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, lF)
	a = m.M
fV:
	if hl == 0 {
		aur = NA
		goto c0
	}
	aKd = *(*int32)(unsafe.Add(a, uint32(at)+4))
	aKe = m.G9
	aKf = m.G1
	ND = *(*int32)(unsafe.Add(a, uint32(aKf)+uint32(_consts[172])))
	if aKd != aKe {
		goto se
	}
	aKg = m.Env.PyDict_SetItem(m, at, ND, hl)
	a = m.M
	NE = aKg
sf:
	if 0 <= NE {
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
	aKh = m.Env.PyObject_SetItem(m, at, ND, hl)
	a = m.M
	NE = aKh
	goto sf
sg:
	NF = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < NF {
		goto fW
	}
	NG = NF + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = NG
	if NG != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
fW:
	aKi = m.G1
	aKj = *(*int32)(unsafe.Add(a, uint32(aKi)+uint32(_consts[182])))
	hm = Fn7962(m, cO, aKj, a2, at)
	a = m.M
	if hm == 0 {
		u8 = sL
		u9 = cO
		va = a2
		vb = at
		goto an
	}
	aKk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hm)
	a = m.M
	NH = m.G1
	aKl = *(*int32)(unsafe.Add(a, uint32(NH)+uint32(_consts[1])))
	aKm = *(*int32)(unsafe.Add(a, uint32(NH)+uint32(_consts[182])))
	aKn = m.Env.PyDict_SetItem(m, aKl, aKm, hm)
	a = m.M
	if !(0 <= aKn) {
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
	NI = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < NI {
		goto fX
	}
	NJ = NI + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = NJ
	if NJ != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
fX:
	NK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < NK {
		goto fY
	}
	NL = NK + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = NL
	if NL != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
fY:
	NM = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < NM {
		goto fZ
	}
	NN = NM + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = NN
	if NN != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
fZ:
	NO = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < NO {
		goto f0
	}
	NP = NO + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = NP
	if NP != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
f0:
	aKo = m.G1
	aKp = *(*int32)(unsafe.Add(a, uint32(aKo)+uint32(_consts[68])))
	lG = Fn7955(m, aKp)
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
	NQ = *(*int32)(unsafe.Add(a, uint32(lG)))
	if 1073741823 < NQ {
		goto f1
	}
	NR = NQ + -1
	*(*int32)(unsafe.Add(a, uint32(lG))) = NR
	if NR != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, lG)
	a = m.M
f1:
	NS = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < NS {
		goto sh
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = NS + 1
sh:
	sP = 369
	a3 = Fn7959(m, b5)
	a = m.M
	if a3 == 0 {
		qZ = sP
		np = b5
		goto Z
	}
	NT = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < NT {
		goto f2
	}
	NU = NT + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = NU
	if NU != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
f2:
	cP = Fn7960(m, a3)
	a = m.M
	if cP == 0 {
		gf = sP
		gg = b5
		gh = a3
		goto D
	}
	NV = m.G1
	NW = *(*int32)(unsafe.Add(a, uint32(NV)+uint32(_consts[188])))
	aKq = *(*int32)(unsafe.Add(a, uint32(NV)+uint32(_consts[57])))
	NX = 0
	au = Fn7961(m, cP, a3, NW, NW, aKq, NX)
	a = m.M
	if au == NX {
		rb = sP
		rc = b5
		rd = cP
		re = a3
		goto W
	}
	if a3 == b5 {
		goto si
	}
	aKr = m.G1
	aKs = m.Env.PyDict_SetItemString(m, au, aKr+83216, b5)
	a = m.M
	if aKs < 0 {
		eD = sP
		eE = b5
		eF = cP
		eG = au
		eH = a3
		goto w
	}
si:
	NY = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < NY {
		goto f3
	}
	NZ = NY + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = NZ
	if NZ != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
f3:
	aKt = *(*int32)(unsafe.Add(a, uint32(au)+4))
	aKu = m.G9
	N0 = m.G1
	N1 = *(*int32)(unsafe.Add(a, uint32(N0)+uint32(_consts[189])))
	N2 = *(*int32)(unsafe.Add(a, uint32(N0)+uint32(_consts[69])))
	if aKt != aKu {
		goto sj
	}
	aKv = m.Env.PyDict_SetItem(m, au, N2, N1)
	a = m.M
	N3 = aKv
sk:
	N4 = 0
	if N4 <= N3 {
		goto sl
	}
	dn = 371
	do = cP
	dp = N4
	dq = au
	dr = a3
	goto p
sj:
	aKw = m.Env.PyObject_SetItem(m, au, N2, N1)
	a = m.M
	N3 = aKw
	goto sk
sl:
	om = m.G1
	N5 = 0
	aKx = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[190])))
	aKy = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[57])))
	aKz = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[1])))
	aKA = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[191])))
	lH = Fn7957(m, om+738992, N5, aKx, aKy, aKz, aKA)
	a = m.M
	if lH == N5 {
		goto c1
	}
	aKB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lH
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aKC = m.G1
	aKD = *(*int32)(unsafe.Add(a, uint32(aKC)+uint32(_consts[83])))
	hn = Fn7958(m, aKD, b+100, -2147483647)
	a = m.M
	N6 = *(*int32)(unsafe.Add(a, uint32(lH)))
	if 1073741823 < N6 {
		goto f4
	}
	N7 = N6 + -1
	*(*int32)(unsafe.Add(a, uint32(lH))) = N7
	if N7 != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, lH)
	a = m.M
f4:
	if hn == 0 {
		goto c1
	}
	aKE = *(*int32)(unsafe.Add(a, uint32(au)+4))
	aKF = m.G9
	aKG = m.G1
	N8 = *(*int32)(unsafe.Add(a, uint32(aKG)+uint32(_consts[169])))
	if aKE != aKF {
		goto sm
	}
	aKH = m.Env.PyDict_SetItem(m, au, N8, hn)
	a = m.M
	N9 = aKH
sn:
	Oa = 0
	if Oa <= N9 {
		goto so
	}
	cG = 373
	cH = hn
	cI = cP
	cJ = au
	cK = Oa
	cL = a3
	goto m
sm:
	aKI = m.Env.PyObject_SetItem(m, au, N8, hn)
	a = m.M
	N9 = aKI
	goto sn
so:
	Ob = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < Ob {
		goto f5
	}
	Oc = Ob + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = Oc
	if Oc != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
f5:
	on = m.G1
	Od = 0
	aKJ = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[192])))
	aKK = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[57])))
	aKL = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[1])))
	aKM = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[193])))
	lI = Fn7957(m, on+739008, Od, aKJ, aKK, aKL, aKM)
	a = m.M
	if lI == Od {
		goto c2
	}
	aKN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lI
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aKO = m.G1
	aKP = *(*int32)(unsafe.Add(a, uint32(aKO)+uint32(_consts[83])))
	ho = Fn7958(m, aKP, b+100, -2147483647)
	a = m.M
	Oe = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < Oe {
		goto f6
	}
	Of = Oe + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = Of
	if Of != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
f6:
	if ho == 0 {
		goto c2
	}
	aKQ = *(*int32)(unsafe.Add(a, uint32(au)+4))
	aKR = m.G9
	aKS = m.G1
	Og = *(*int32)(unsafe.Add(a, uint32(aKS)+uint32(_consts[172])))
	if aKQ != aKR {
		goto sp
	}
	aKT = m.Env.PyDict_SetItem(m, au, Og, ho)
	a = m.M
	Oh = aKT
sq:
	Oi = 0
	if Oi <= Oh {
		goto sr
	}
	cG = 379
	cH = ho
	cI = cP
	cJ = au
	cK = Oi
	cL = a3
	goto m
sp:
	aKU = m.Env.PyObject_SetItem(m, au, Og, ho)
	a = m.M
	Oh = aKU
	goto sq
sr:
	Oj = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < Oj {
		goto f7
	}
	Ok = Oj + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = Ok
	if Ok != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
f7:
	aKV = m.G1
	aKW = *(*int32)(unsafe.Add(a, uint32(aKV)+uint32(_consts[188])))
	hp = Fn7962(m, cP, aKW, a3, au)
	a = m.M
	if hp == 0 {
		dn = 369
		do = cP
		dp = 0
		dq = au
		dr = a3
		goto p
	}
	aKX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hp)
	a = m.M
	Ol = 0
	Om = m.G1
	aKY = *(*int32)(unsafe.Add(a, uint32(Om)+uint32(_consts[1])))
	aKZ = *(*int32)(unsafe.Add(a, uint32(Om)+uint32(_consts[188])))
	aK0 = m.Env.PyDict_SetItem(m, aKY, aKZ, hp)
	a = m.M
	if !(Ol <= aK0) {
		cG = 369
		cH = hp
		cI = cP
		cJ = au
		cK = Ol
		cL = a3
		goto m
	}
	On = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < On {
		goto f8
	}
	Oo = On + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = Oo
	if Oo != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
f8:
	Op = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < Op {
		goto f9
	}
	Oq = Op + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = Oq
	if Oq != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
f9:
	Or = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < Or {
		goto ga
	}
	Os = Or + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = Os
	if Os != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
ga:
	Ot = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < Ot {
		goto gb
	}
	Ou = Ot + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = Ou
	if Ou != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
gb:
	aK1 = m.G1
	aK2 = *(*int32)(unsafe.Add(a, uint32(aK1)+uint32(_consts[68])))
	lJ = Fn7955(m, aK2)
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
		Ov = 0
		auo = Ov
		aup = lJ
		auq = Ov
		goto c3
	}
	Ow = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < Ow {
		goto gc
	}
	Ox = Ow + -1
	*(*int32)(unsafe.Add(a, uint32(lJ))) = Ox
	if Ox != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, lJ)
	a = m.M
gc:
	Oy = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < Oy {
		goto ss
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = Oy + 1
ss:
	av = Fn7959(m, bv)
	a = m.M
	if av == 0 {
		auo = bv
		aup = bv
		auq = 0
		goto c3
	}
	Oz = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < Oz {
		goto gd
	}
	OA = Oz + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = OA
	if OA != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
gd:
	OB = 386
	aJ = Fn7960(m, av)
	a = m.M
	if aJ == 0 {
		fg = OB
		fh = bv
		fi = av
		goto A
	}
	OC = m.G1
	OD = *(*int32)(unsafe.Add(a, uint32(OC)+uint32(_consts[194])))
	aK3 = *(*int32)(unsafe.Add(a, uint32(OC)+uint32(_consts[57])))
	OE = 0
	U = Fn7961(m, aJ, av, OD, OD, aK3, OE)
	a = m.M
	if U == OE {
		fc = OB
		fd = bv
		fe = av
		ff = aJ
		goto B
	}
	if av == bv {
		goto st
	}
	OF = 0
	aK4 = m.G1
	aK5 = m.Env.PyDict_SetItemString(m, U, aK4+83216, bv)
	a = m.M
	if !(OF <= aK5) {
		cG = 386
		cH = U
		cI = bv
		cJ = av
		cK = OF
		cL = aJ
		goto m
	}
st:
	OG = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < OG {
		goto ge
	}
	OH = OG + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = OH
	if OH != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ge:
	aK6 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aK7 = m.G9
	OI = m.G1
	OJ = *(*int32)(unsafe.Add(a, uint32(OI)+uint32(_consts[195])))
	OK = *(*int32)(unsafe.Add(a, uint32(OI)+uint32(_consts[69])))
	if aK6 != aK7 {
		goto su
	}
	aK8 = m.Env.PyDict_SetItem(m, U, OK, OJ)
	a = m.M
	OL = aK8
sv:
	OM = 0
	if OM <= OL {
		goto sw
	}
	q5 = 388
	q6 = U
	q7 = 0
	q8 = av
	q9 = OM
	ra = aJ
	goto X
su:
	aK9 = m.Env.PyObject_SetItem(m, U, OK, OJ)
	a = m.M
	OL = aK9
	goto sv
sw:
	wT = 390
	oo = m.G1
	ON = 0
	aLa = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[196])))
	aLb = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[57])))
	aLc = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[1])))
	aLd = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[197])))
	lK = Fn7957(m, oo+739024, ON, aLa, aLb, aLc, aLd)
	a = m.M
	if lK == ON {
		am = wT
		an = U
		ao = av
		ap = aJ
		goto g
	}
	aLe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aLf = m.G1
	aLg = *(*int32)(unsafe.Add(a, uint32(aLf)+uint32(_consts[83])))
	hq = Fn7958(m, aLg, b+100, -2147483647)
	a = m.M
	OO = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < OO {
		goto gf
	}
	OP = OO + -1
	*(*int32)(unsafe.Add(a, uint32(lK))) = OP
	if OP != 0 {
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
	aLh = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aLi = m.G9
	aLj = m.G1
	OQ = *(*int32)(unsafe.Add(a, uint32(aLj)+uint32(_consts[169])))
	if aLh != aLi {
		goto sx
	}
	aLk = m.Env.PyDict_SetItem(m, U, OQ, hq)
	a = m.M
	OR = aLk
sy:
	if 0 <= OR {
		goto sz
	}
	OS = 0
	y = wT
	z = U
	A = hq
	B = OS
	C = av
	D = OS
	E = aJ
	goto d
sx:
	aLl = m.Env.PyObject_SetItem(m, U, OQ, hq)
	a = m.M
	OR = aLl
	goto sy
sz:
	OT = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < OT {
		goto gg
	}
	OU = OT + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = OU
	if OU != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
gg:
	wU = 396
	op = m.G1
	OV = 0
	aLm = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[198])))
	aLn = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[57])))
	aLo = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[1])))
	aLp = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[199])))
	lL = Fn7957(m, op+739040, OV, aLm, aLn, aLo, aLp)
	a = m.M
	if lL == OV {
		am = wU
		an = U
		ao = av
		ap = aJ
		goto g
	}
	aLq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lL
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aLr = m.G1
	aLs = *(*int32)(unsafe.Add(a, uint32(aLr)+uint32(_consts[83])))
	hr = Fn7958(m, aLs, b+100, -2147483647)
	a = m.M
	OW = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < OW {
		goto gh
	}
	OX = OW + -1
	*(*int32)(unsafe.Add(a, uint32(lL))) = OX
	if OX != 0 {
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
	aLt = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aLu = m.G9
	aLv = m.G1
	OY = *(*int32)(unsafe.Add(a, uint32(aLv)+uint32(_consts[172])))
	if aLt != aLu {
		goto sA
	}
	aLw = m.Env.PyDict_SetItem(m, U, OY, hr)
	a = m.M
	OZ = aLw
sB:
	if 0 <= OZ {
		goto sC
	}
	O0 = 0
	y = wU
	z = U
	A = hr
	B = O0
	C = av
	D = O0
	E = aJ
	goto d
sA:
	aLx = m.Env.PyObject_SetItem(m, U, OY, hr)
	a = m.M
	OZ = aLx
	goto sB
sC:
	O1 = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < O1 {
		goto gi
	}
	O2 = O1 + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = O2
	if O2 != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
gi:
	wV = 402
	oq = m.G1
	O3 = 0
	aLy = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[200])))
	aLz = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[57])))
	aLA = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[1])))
	aLB = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[201])))
	lM = Fn7957(m, oq+739056, O3, aLy, aLz, aLA, aLB)
	a = m.M
	if lM == O3 {
		am = wV
		an = U
		ao = av
		ap = aJ
		goto g
	}
	aLC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lM
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aLD = m.G1
	aLE = *(*int32)(unsafe.Add(a, uint32(aLD)+uint32(_consts[83])))
	hs = Fn7958(m, aLE, b+100, -2147483647)
	a = m.M
	O4 = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < O4 {
		goto gj
	}
	O5 = O4 + -1
	*(*int32)(unsafe.Add(a, uint32(lM))) = O5
	if O5 != 0 {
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
	aLF = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aLG = m.G9
	aLH = m.G1
	O6 = *(*int32)(unsafe.Add(a, uint32(aLH)+uint32(_consts[177])))
	if aLF != aLG {
		goto sD
	}
	aLI = m.Env.PyDict_SetItem(m, U, O6, hs)
	a = m.M
	O7 = aLI
sE:
	if 0 <= O7 {
		goto sF
	}
	O8 = 0
	y = wV
	z = U
	A = hs
	B = O8
	C = av
	D = O8
	E = aJ
	goto d
sD:
	aLJ = m.Env.PyObject_SetItem(m, U, O6, hs)
	a = m.M
	O7 = aLJ
	goto sE
sF:
	O9 = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < O9 {
		goto gk
	}
	Pa = O9 + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = Pa
	if Pa != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
gk:
	Pb = 386
	aLK = m.G1
	aLL = *(*int32)(unsafe.Add(a, uint32(aLK)+uint32(_consts[194])))
	ht = Fn7962(m, aJ, aLL, av, U)
	a = m.M
	if ht == 0 {
		zv = Pb
		zw = U
		zx = av
		zy = aJ
		goto aH
	}
	aLM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ht)
	a = m.M
	Pc = m.G1
	aLN = *(*int32)(unsafe.Add(a, uint32(Pc)+uint32(_consts[1])))
	aLO = *(*int32)(unsafe.Add(a, uint32(Pc)+uint32(_consts[194])))
	aLP = m.Env.PyDict_SetItem(m, aLN, aLO, ht)
	a = m.M
	if !(0 <= aLP) {
		Pd = 0
		y = Pb
		z = U
		A = ht
		B = Pd
		C = av
		D = Pd
		E = aJ
		goto d
	}
	Pe = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < Pe {
		goto gl
	}
	Pf = Pe + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = Pf
	if Pf != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
gl:
	Pg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < Pg {
		goto gm
	}
	Ph = Pg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = Ph
	if Ph != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
gm:
	Pi = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < Pi {
		goto gn
	}
	Pj = Pi + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Pj
	if Pj != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
gn:
	Pk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < Pk {
		goto gp
	}
	Pl = Pk + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = Pl
	if Pl != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
gp:
	aLQ = m.G1
	aLR = *(*int32)(unsafe.Add(a, uint32(aLQ)+uint32(_consts[68])))
	lN = Fn7955(m, aLR)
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
		Pm = 0
		aul = Pm
		aum = Pm
		aun = lN
		goto c4
	}
	Pn = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < Pn {
		goto gq
	}
	Po = Pn + -1
	*(*int32)(unsafe.Add(a, uint32(lN))) = Po
	if Po != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, lN)
	a = m.M
gq:
	Pp = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < Pp {
		goto sG
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = Pp + 1
sG:
	aj = Fn7959(m, bw)
	a = m.M
	if aj == 0 {
		aul = bw
		aum = 0
		aun = bw
		goto c4
	}
	Pq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < Pq {
		goto gr
	}
	Pr = Pq + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = Pr
	if Pr != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
gr:
	or = 407
	aB = Fn7960(m, aj)
	a = m.M
	if aB == 0 {
		gf = or
		gg = aj
		gh = bw
		goto D
	}
	Ps = m.G1
	Pt = *(*int32)(unsafe.Add(a, uint32(Ps)+uint32(_consts[202])))
	aLS = *(*int32)(unsafe.Add(a, uint32(Ps)+uint32(_consts[57])))
	Pu = 0
	F = Fn7961(m, aB, aj, Pt, Pt, aLS, Pu)
	a = m.M
	if F == Pu {
		am = or
		an = aj
		ao = aB
		ap = bw
		goto g
	}
	if aj == bw {
		goto sH
	}
	aLT = m.G1
	aLU = m.Env.PyDict_SetItemString(m, F, aLT+83216, bw)
	a = m.M
	if aLU < 0 {
		L = or
		N = aj
		O = F
		P = aB
		Q = bw
		goto e
	}
sH:
	Pv = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < Pv {
		goto gs
	}
	Pw = Pv + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = Pw
	if Pw != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
gs:
	aLV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aLW = m.G9
	Px = m.G1
	Py = *(*int32)(unsafe.Add(a, uint32(Px)+uint32(_consts[203])))
	Pz = *(*int32)(unsafe.Add(a, uint32(Px)+uint32(_consts[69])))
	if aLV != aLW {
		goto sI
	}
	aLX = m.Env.PyDict_SetItem(m, F, Pz, Py)
	a = m.M
	PA = aLX
sJ:
	PB = 0
	if PB <= PA {
		goto sK
	}
	gi = 409
	gj = aj
	gk = F
	gl = 0
	gm = aB
	gn = PB
	goto F
sI:
	aLY = m.Env.PyObject_SetItem(m, F, Pz, Py)
	a = m.M
	PA = aLY
	goto sJ
sK:
	wW = 0
	os = m.G1
	aLZ = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[204])))
	aL0 = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[57])))
	aL1 = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[1])))
	aL2 = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[205])))
	lO = Fn7957(m, os+739072, wW, aLZ, aL0, aL1, aL2)
	a = m.M
	if lO == wW {
		auk = wW
		goto c5
	}
	aL3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lO
	PC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = PC
	aL4 = m.G1
	aL5 = *(*int32)(unsafe.Add(a, uint32(aL4)+uint32(_consts[83])))
	hu = Fn7958(m, aL5, b+100, -2147483647)
	a = m.M
	PD = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < PD {
		goto gt
	}
	PE = PD + -1
	*(*int32)(unsafe.Add(a, uint32(lO))) = PE
	if PE != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, lO)
	a = m.M
gt:
	if hu == 0 {
		auk = PC
		goto c5
	}
	aL6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aL7 = m.G9
	aL8 = m.G1
	PF = *(*int32)(unsafe.Add(a, uint32(aL8)+uint32(_consts[177])))
	if aL6 != aL7 {
		goto sL
	}
	aL9 = m.Env.PyDict_SetItem(m, F, PF, hu)
	a = m.M
	PG = aL9
sM:
	if 0 <= PG {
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
	aMa = m.Env.PyObject_SetItem(m, F, PF, hu)
	a = m.M
	PG = aMa
	goto sM
sN:
	PH = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < PH {
		goto gu
	}
	PI = PH + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = PI
	if PI != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
gu:
	wX = 0
	ot = m.G1
	aMb = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[206])))
	aMc = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[57])))
	aMd = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[1])))
	aMe = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[207])))
	lP = Fn7957(m, ot+739088, wX, aMb, aMc, aMd, aMe)
	a = m.M
	if lP == wX {
		auj = wX
		goto c6
	}
	aMf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lP
	PJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = PJ
	aMg = m.G1
	aMh = *(*int32)(unsafe.Add(a, uint32(aMg)+uint32(_consts[83])))
	hv = Fn7958(m, aMh, b+100, -2147483647)
	a = m.M
	PK = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < PK {
		goto gv
	}
	PL = PK + -1
	*(*int32)(unsafe.Add(a, uint32(lP))) = PL
	if PL != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, lP)
	a = m.M
gv:
	if hv == 0 {
		auj = PJ
		goto c6
	}
	aMi = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aMj = m.G9
	aMk = m.G1
	PM = *(*int32)(unsafe.Add(a, uint32(aMk)+uint32(_consts[208])))
	if aMi != aMj {
		goto sO
	}
	aMl = m.Env.PyDict_SetItem(m, F, PM, hv)
	a = m.M
	PN = aMl
sP:
	if 0 <= PN {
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
	aMm = m.Env.PyObject_SetItem(m, F, PM, hv)
	a = m.M
	PN = aMm
	goto sP
sQ:
	PO = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < PO {
		goto gw
	}
	PP = PO + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = PP
	if PP != 0 {
		goto gw
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
gw:
	wY = 0
	ou = m.G1
	aMn = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[209])))
	aMo = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[57])))
	aMp = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[1])))
	aMq = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[210])))
	lQ = Fn7957(m, ou+739104, wY, aMn, aMo, aMp, aMq)
	a = m.M
	if lQ == wY {
		aui = wY
		goto c7
	}
	aMr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lQ
	PQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = PQ
	aMs = m.G1
	aMt = *(*int32)(unsafe.Add(a, uint32(aMs)+uint32(_consts[83])))
	hw = Fn7958(m, aMt, b+100, -2147483647)
	a = m.M
	PR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if 1073741823 < PR {
		goto gx
	}
	PS = PR + -1
	*(*int32)(unsafe.Add(a, uint32(lQ))) = PS
	if PS != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, lQ)
	a = m.M
gx:
	if hw == 0 {
		aui = PQ
		goto c7
	}
	aMu = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aMv = m.G9
	aMw = m.G1
	PT = *(*int32)(unsafe.Add(a, uint32(aMw)+uint32(_consts[211])))
	if aMu != aMv {
		goto sR
	}
	aMx = m.Env.PyDict_SetItem(m, F, PT, hw)
	a = m.M
	PU = aMx
sS:
	if 0 <= PU {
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
	aMy = m.Env.PyObject_SetItem(m, F, PT, hw)
	a = m.M
	PU = aMy
	goto sS
sT:
	PV = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < PV {
		goto gy
	}
	PW = PV + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = PW
	if PW != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
gy:
	wZ = 0
	ov = m.G1
	aMz = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[212])))
	aMA = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[57])))
	aMB = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[1])))
	aMC = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[213])))
	lR = Fn7957(m, ov+739120, wZ, aMz, aMA, aMB, aMC)
	a = m.M
	if lR == wZ {
		auh = wZ
		goto c8
	}
	aMD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lR
	PX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = PX
	aME = m.G1
	aMF = *(*int32)(unsafe.Add(a, uint32(aME)+uint32(_consts[83])))
	hx = Fn7958(m, aMF, b+100, -2147483647)
	a = m.M
	PY = *(*int32)(unsafe.Add(a, uint32(lR)))
	if 1073741823 < PY {
		goto gz
	}
	PZ = PY + -1
	*(*int32)(unsafe.Add(a, uint32(lR))) = PZ
	if PZ != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, lR)
	a = m.M
gz:
	if hx == 0 {
		auh = PX
		goto c8
	}
	aMG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aMH = m.G9
	aMI = m.G1
	P0 = *(*int32)(unsafe.Add(a, uint32(aMI)+uint32(_consts[214])))
	if aMG != aMH {
		goto sU
	}
	aMJ = m.Env.PyDict_SetItem(m, F, P0, hx)
	a = m.M
	P1 = aMJ
sV:
	if 0 <= P1 {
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
	aMK = m.Env.PyObject_SetItem(m, F, P0, hx)
	a = m.M
	P1 = aMK
	goto sV
sW:
	P2 = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < P2 {
		goto gA
	}
	P3 = P2 + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = P3
	if P3 != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
gA:
	w0 = 0
	ow = m.G1
	aML = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[215])))
	aMM = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[57])))
	aMN = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[1])))
	aMO = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[216])))
	lS = Fn7957(m, ow+739136, w0, aML, aMM, aMN, aMO)
	a = m.M
	if lS == w0 {
		aug = w0
		goto c9
	}
	aMP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lS
	P4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P4
	aMQ = m.G1
	aMR = *(*int32)(unsafe.Add(a, uint32(aMQ)+uint32(_consts[83])))
	hy = Fn7958(m, aMR, b+100, -2147483647)
	a = m.M
	P5 = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < P5 {
		goto gB
	}
	P6 = P5 + -1
	*(*int32)(unsafe.Add(a, uint32(lS))) = P6
	if P6 != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, lS)
	a = m.M
gB:
	if hy == 0 {
		aug = P4
		goto c9
	}
	aMS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aMT = m.G9
	aMU = m.G1
	P7 = *(*int32)(unsafe.Add(a, uint32(aMU)+uint32(_consts[217])))
	if aMS != aMT {
		goto sX
	}
	aMV = m.Env.PyDict_SetItem(m, F, P7, hy)
	a = m.M
	P8 = aMV
sY:
	if 0 <= P8 {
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
	aMW = m.Env.PyObject_SetItem(m, F, P7, hy)
	a = m.M
	P8 = aMW
	goto sY
sZ:
	P9 = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < P9 {
		goto gC
	}
	Qa = P9 + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = Qa
	if Qa != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
gC:
	aMX = m.G1
	aMY = *(*int32)(unsafe.Add(a, uint32(aMX)+uint32(_consts[202])))
	hz = Fn7962(m, aB, aMY, aj, F)
	a = m.M
	if hz == 0 {
		vc = or
		vd = aj
		ve = F
		vf = aB
		goto am
	}
	aMZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hz)
	a = m.M
	Qb = m.G1
	aM0 = *(*int32)(unsafe.Add(a, uint32(Qb)+uint32(_consts[1])))
	aM1 = *(*int32)(unsafe.Add(a, uint32(Qb)+uint32(_consts[202])))
	aM2 = m.Env.PyDict_SetItem(m, aM0, aM1, hz)
	a = m.M
	if !(0 <= aM2) {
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
	Qc = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < Qc {
		goto gD
	}
	Qd = Qc + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = Qd
	if Qd != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
gD:
	Qe = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Qe {
		goto gE
	}
	Qf = Qe + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = Qf
	if Qf != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
gE:
	Qg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < Qg {
		goto gF
	}
	Qh = Qg + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = Qh
	if Qh != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
gF:
	Qi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < Qi {
		goto gG
	}
	Qj = Qi + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = Qj
	if Qj != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
gG:
	aM3 = m.G1
	aM4 = *(*int32)(unsafe.Add(a, uint32(aM3)+uint32(_consts[68])))
	lT = Fn7955(m, aM4)
	a = m.M
	if lT == 0 {
		c = 1
		d = 434
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lT
	w1 = 0
	Qk = 434
	b6 = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if b6 == w1 {
		rk = Qk
		rl = lT
		rm = w1
		goto U
	}
	Ql = *(*int32)(unsafe.Add(a, uint32(lT)))
	if 1073741823 < Ql {
		goto gH
	}
	Qm = Ql + -1
	*(*int32)(unsafe.Add(a, uint32(lT))) = Qm
	if Qm != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, lT)
	a = m.M
gH:
	Qn = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Qn {
		goto s0
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = Qn + 1
s0:
	aw = Fn7959(m, b6)
	a = m.M
	if aw == 0 {
		nq = Qk
		ke = b6
		nr = w1
		goto O
	}
	Qo = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Qo {
		goto gI
	}
	Qp = Qo + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = Qp
	if Qp != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
gI:
	aK = Fn7960(m, aw)
	a = m.M
	if aK == 0 {
		fg = 434
		fh = aw
		fi = b6
		goto A
	}
	sW = 434
	Qq = m.G1
	Qr = *(*int32)(unsafe.Add(a, uint32(Qq)+uint32(_consts[218])))
	aM5 = *(*int32)(unsafe.Add(a, uint32(Qq)+uint32(_consts[57])))
	Qs = 0
	G = Fn7961(m, aK, aw, Qr, Qr, aM5, Qs)
	a = m.M
	if G == Qs {
		rf = sW
		rg = aK
		rh = aw
		ri = b6
		goto V
	}
	if aw == b6 {
		goto s1
	}
	aM6 = m.G1
	aM7 = m.Env.PyDict_SetItemString(m, G, aM6+83216, b6)
	a = m.M
	if aM7 < 0 {
		L = sW
		N = aK
		O = aw
		P = b6
		Q = G
		goto e
	}
s1:
	Qt = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Qt {
		goto gJ
	}
	Qu = Qt + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = Qu
	if Qu != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
gJ:
	aM8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aM9 = m.G9
	Qv = m.G1
	Qw = *(*int32)(unsafe.Add(a, uint32(Qv)+uint32(_consts[219])))
	Qx = *(*int32)(unsafe.Add(a, uint32(Qv)+uint32(_consts[69])))
	if aM8 != aM9 {
		goto s2
	}
	aNa = m.Env.PyDict_SetItem(m, G, Qx, Qw)
	a = m.M
	Qy = aNa
s3:
	Qz = 0
	if Qz <= Qy {
		goto s4
	}
	j1 = 436
	j2 = aK
	j3 = aw
	j4 = Qz
	j5 = G
	goto I
s2:
	aNb = m.Env.PyObject_SetItem(m, G, Qx, Qw)
	a = m.M
	Qy = aNb
	goto s3
s4:
	aNc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aNd = m.G9
	aNe = m.G1
	QA = *(*int32)(unsafe.Add(a, uint32(aNe)+uint32(_consts[91])))
	if aNc != aNd {
		goto s5
	}
	aNf = m.G30
	aNg = m.Env.PyDict_SetItem(m, G, QA, aNf)
	a = m.M
	QB = aNg
s6:
	QC = 0
	if QC <= QB {
		goto s7
	}
	j1 = 437
	j2 = aK
	j3 = aw
	j4 = QC
	j5 = G
	goto I
s5:
	aNh = m.G30
	aNi = m.Env.PyObject_SetItem(m, G, QA, aNh)
	a = m.M
	QB = aNi
	goto s6
s7:
	w2 = 0
	ox = m.G1
	aNj = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[220])))
	aNk = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[57])))
	aNl = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[1])))
	aNm = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[221])))
	lU = Fn7957(m, ox+739152, w2, aNj, aNk, aNl, aNm)
	a = m.M
	if lU == w2 {
		auf = w2
		goto da
	}
	aNn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lU
	QD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = QD
	aNo = m.G1
	aNp = *(*int32)(unsafe.Add(a, uint32(aNo)+uint32(_consts[83])))
	hA = Fn7958(m, aNp, b+100, -2147483647)
	a = m.M
	QE = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < QE {
		goto gK
	}
	QF = QE + -1
	*(*int32)(unsafe.Add(a, uint32(lU))) = QF
	if QF != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, lU)
	a = m.M
gK:
	if hA == 0 {
		auf = QD
		goto da
	}
	aNq = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aNr = m.G9
	aNs = m.G1
	QG = *(*int32)(unsafe.Add(a, uint32(aNs)+uint32(_consts[208])))
	if aNq != aNr {
		goto s8
	}
	aNt = m.Env.PyDict_SetItem(m, G, QG, hA)
	a = m.M
	QH = aNt
s9:
	if 0 <= QH {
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
	aNu = m.Env.PyObject_SetItem(m, G, QG, hA)
	a = m.M
	QH = aNu
	goto s9
ta:
	QI = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < QI {
		goto gL
	}
	QJ = QI + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = QJ
	if QJ != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
gL:
	w3 = 0
	oy = m.G1
	aNv = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[222])))
	aNw = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[57])))
	aNx = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[1])))
	aNy = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[223])))
	lV = Fn7957(m, oy+739168, w3, aNv, aNw, aNx, aNy)
	a = m.M
	if lV == w3 {
		aue = w3
		goto db
	}
	aNz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lV
	QK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = QK
	aNA = m.G1
	aNB = *(*int32)(unsafe.Add(a, uint32(aNA)+uint32(_consts[83])))
	hB = Fn7958(m, aNB, b+100, -2147483647)
	a = m.M
	QL = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < QL {
		goto gM
	}
	QM = QL + -1
	*(*int32)(unsafe.Add(a, uint32(lV))) = QM
	if QM != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, lV)
	a = m.M
gM:
	if hB == 0 {
		aue = QK
		goto db
	}
	aNC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aND = m.G9
	aNE = m.G1
	QN = *(*int32)(unsafe.Add(a, uint32(aNE)+uint32(_consts[211])))
	if aNC != aND {
		goto tb
	}
	aNF = m.Env.PyDict_SetItem(m, G, QN, hB)
	a = m.M
	QO = aNF
tc:
	if 0 <= QO {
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
	aNG = m.Env.PyObject_SetItem(m, G, QN, hB)
	a = m.M
	QO = aNG
	goto tc
td:
	QP = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < QP {
		goto gN
	}
	QQ = QP + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = QQ
	if QQ != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
gN:
	w4 = 0
	oz = m.G1
	aNH = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[224])))
	aNI = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[57])))
	aNJ = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[1])))
	aNK = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[225])))
	lW = Fn7957(m, oz+739184, w4, aNH, aNI, aNJ, aNK)
	a = m.M
	if lW == w4 {
		aud = w4
		goto dc
	}
	aNL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lW
	QR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = QR
	aNM = m.G1
	aNN = *(*int32)(unsafe.Add(a, uint32(aNM)+uint32(_consts[83])))
	hC = Fn7958(m, aNN, b+100, -2147483647)
	a = m.M
	QS = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < QS {
		goto gO
	}
	QT = QS + -1
	*(*int32)(unsafe.Add(a, uint32(lW))) = QT
	if QT != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, lW)
	a = m.M
gO:
	if hC == 0 {
		aud = QR
		goto dc
	}
	aNO = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aNP = m.G9
	aNQ = m.G1
	QU = *(*int32)(unsafe.Add(a, uint32(aNQ)+uint32(_consts[214])))
	if aNO != aNP {
		goto te
	}
	aNR = m.Env.PyDict_SetItem(m, G, QU, hC)
	a = m.M
	QV = aNR
tf:
	if 0 <= QV {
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
	aNS = m.Env.PyObject_SetItem(m, G, QU, hC)
	a = m.M
	QV = aNS
	goto tf
tg:
	QW = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < QW {
		goto gP
	}
	QX = QW + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = QX
	if QX != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
gP:
	w5 = 0
	oA = m.G1
	aNT = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[226])))
	aNU = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[57])))
	aNV = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[1])))
	aNW = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[227])))
	lX = Fn7957(m, oA+739200, w5, aNT, aNU, aNV, aNW)
	a = m.M
	if lX == w5 {
		auc = w5
		goto dd
	}
	aNX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lX
	QY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = QY
	aNY = m.G1
	aNZ = *(*int32)(unsafe.Add(a, uint32(aNY)+uint32(_consts[83])))
	hD = Fn7958(m, aNZ, b+100, -2147483647)
	a = m.M
	QZ = *(*int32)(unsafe.Add(a, uint32(lX)))
	if 1073741823 < QZ {
		goto gQ
	}
	Q0 = QZ + -1
	*(*int32)(unsafe.Add(a, uint32(lX))) = Q0
	if Q0 != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, lX)
	a = m.M
gQ:
	if hD == 0 {
		auc = QY
		goto dd
	}
	aN0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aN1 = m.G9
	aN2 = m.G1
	Q1 = *(*int32)(unsafe.Add(a, uint32(aN2)+uint32(_consts[217])))
	if aN0 != aN1 {
		goto th
	}
	aN3 = m.Env.PyDict_SetItem(m, G, Q1, hD)
	a = m.M
	Q2 = aN3
ti:
	if 0 <= Q2 {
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
	aN4 = m.Env.PyObject_SetItem(m, G, Q1, hD)
	a = m.M
	Q2 = aN4
	goto ti
tj:
	Q3 = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < Q3 {
		goto gR
	}
	Q4 = Q3 + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = Q4
	if Q4 != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
gR:
	aN5 = m.G1
	aN6 = *(*int32)(unsafe.Add(a, uint32(aN5)+uint32(_consts[218])))
	hE = Fn7962(m, aK, aN6, aw, G)
	a = m.M
	if hE == 0 {
		u8 = sW
		u9 = aK
		va = aw
		vb = G
		goto an
	}
	aN7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hE)
	a = m.M
	Q5 = m.G1
	aN8 = *(*int32)(unsafe.Add(a, uint32(Q5)+uint32(_consts[1])))
	aN9 = *(*int32)(unsafe.Add(a, uint32(Q5)+uint32(_consts[218])))
	aOa = m.Env.PyDict_SetItem(m, aN8, aN9, hE)
	a = m.M
	if !(0 <= aOa) {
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
	Q6 = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < Q6 {
		goto gS
	}
	Q7 = Q6 + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = Q7
	if Q7 != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
gS:
	Q8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Q8 {
		goto gT
	}
	Q9 = Q8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = Q9
	if Q9 != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
gT:
	Ra = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < Ra {
		goto gU
	}
	Rb = Ra + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = Rb
	if Rb != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
gU:
	Rc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < Rc {
		goto gV
	}
	Rd = Rc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = Rd
	if Rd != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
gV:
	aOb = m.G1
	aOc = *(*int32)(unsafe.Add(a, uint32(aOb)+uint32(_consts[68])))
	lY = Fn7955(m, aOc)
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
	Re = *(*int32)(unsafe.Add(a, uint32(lY)))
	if 1073741823 < Re {
		goto gW
	}
	Rf = Re + -1
	*(*int32)(unsafe.Add(a, uint32(lY))) = Rf
	if Rf != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, lY)
	a = m.M
gW:
	Rg = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < Rg {
		goto tk
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = Rg + 1
tk:
	s2 = 469
	b8 = Fn7959(m, b7)
	a = m.M
	if b8 == 0 {
		qZ = s2
		np = b7
		goto Z
	}
	Rh = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < Rh {
		goto gX
	}
	Ri = Rh + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = Ri
	if Ri != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
gX:
	dB = Fn7960(m, b8)
	a = m.M
	if dB == 0 {
		gf = s2
		gg = b7
		gh = b8
		goto D
	}
	Rj = m.G1
	Rk = *(*int32)(unsafe.Add(a, uint32(Rj)+uint32(_consts[228])))
	aOd = *(*int32)(unsafe.Add(a, uint32(Rj)+uint32(_consts[57])))
	Rl = 0
	a4 = Fn7961(m, dB, b8, Rk, Rk, aOd, Rl)
	a = m.M
	if a4 == Rl {
		rb = s2
		rc = b7
		rd = dB
		re = b8
		goto W
	}
	if b8 == b7 {
		goto tl
	}
	aOe = m.G1
	aOf = m.Env.PyDict_SetItemString(m, a4, aOe+83216, b7)
	a = m.M
	if aOf < 0 {
		eD = s2
		eE = b7
		eF = dB
		eG = a4
		eH = b8
		goto w
	}
tl:
	Rm = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < Rm {
		goto gY
	}
	Rn = Rm + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = Rn
	if Rn != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
gY:
	aOg = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	aOh = m.G9
	Ro = m.G1
	Rp = *(*int32)(unsafe.Add(a, uint32(Ro)+uint32(_consts[229])))
	Rq = *(*int32)(unsafe.Add(a, uint32(Ro)+uint32(_consts[69])))
	if aOg != aOh {
		goto tm
	}
	aOi = m.Env.PyDict_SetItem(m, a4, Rq, Rp)
	a = m.M
	Rr = aOi
tn:
	Rs = 0
	if Rs <= Rr {
		goto to
	}
	dn = 471
	do = dB
	dp = Rs
	dq = a4
	dr = b8
	goto p
tm:
	aOj = m.Env.PyObject_SetItem(m, a4, Rq, Rp)
	a = m.M
	Rr = aOj
	goto tn
to:
	oB = m.G1
	Rt = 0
	aOk = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[230])))
	aOl = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[57])))
	aOm = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[1])))
	aOn = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[231])))
	lZ = Fn7957(m, oB+739216, Rt, aOk, aOl, aOm, aOn)
	a = m.M
	if lZ == Rt {
		goto de
	}
	aOo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lZ
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aOp = m.G1
	aOq = *(*int32)(unsafe.Add(a, uint32(aOp)+uint32(_consts[83])))
	hF = Fn7958(m, aOq, b+100, -2147483647)
	a = m.M
	Ru = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if 1073741823 < Ru {
		goto gZ
	}
	Rv = Ru + -1
	*(*int32)(unsafe.Add(a, uint32(lZ))) = Rv
	if Rv != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, lZ)
	a = m.M
gZ:
	if hF == 0 {
		goto de
	}
	aOr = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	aOs = m.G9
	aOt = m.G1
	Rw = *(*int32)(unsafe.Add(a, uint32(aOt)+uint32(_consts[232])))
	if aOr != aOs {
		goto tp
	}
	aOu = m.Env.PyDict_SetItem(m, a4, Rw, hF)
	a = m.M
	Rx = aOu
tq:
	Ry = 0
	if Ry <= Rx {
		goto tr
	}
	cG = 473
	cH = hF
	cI = dB
	cJ = a4
	cK = Ry
	cL = b8
	goto m
tp:
	aOv = m.Env.PyObject_SetItem(m, a4, Rw, hF)
	a = m.M
	Rx = aOv
	goto tq
tr:
	Rz = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < Rz {
		goto g0
	}
	RA = Rz + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = RA
	if RA != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
g0:
	aOw = m.G1
	aOx = *(*int32)(unsafe.Add(a, uint32(aOw)+uint32(_consts[228])))
	hG = Fn7962(m, dB, aOx, b8, a4)
	a = m.M
	if hG == 0 {
		dn = 469
		do = dB
		dp = 0
		dq = a4
		dr = b8
		goto p
	}
	aOy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hG)
	a = m.M
	RB = 0
	RC = m.G1
	aOz = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[1])))
	aOA = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[228])))
	aOB = m.Env.PyDict_SetItem(m, aOz, aOA, hG)
	a = m.M
	if !(RB <= aOB) {
		cG = 469
		cH = hG
		cI = dB
		cJ = a4
		cK = RB
		cL = b8
		goto m
	}
	RD = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < RD {
		goto g1
	}
	RE = RD + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = RE
	if RE != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
g1:
	RF = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < RF {
		goto g2
	}
	RG = RF + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = RG
	if RG != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
g2:
	RH = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < RH {
		goto g3
	}
	RI = RH + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = RI
	if RI != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
g3:
	RJ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < RJ {
		goto g4
	}
	RK = RJ + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = RK
	if RK != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
g4:
	aOC = m.G1
	aOD = *(*int32)(unsafe.Add(a, uint32(aOC)+uint32(_consts[68])))
	l1 = Fn7955(m, aOD)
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
		RL = 0
		at9 = RL
		aua = l1
		aub = RL
		goto df
	}
	RM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < RM {
		goto g5
	}
	RN = RM + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = RN
	if RN != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
g5:
	RO = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < RO {
		goto ts
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = RO + 1
ts:
	W = Fn7959(m, bx)
	a = m.M
	if W == 0 {
		at9 = bx
		aua = bx
		aub = 0
		goto df
	}
	RP = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < RP {
		goto g6
	}
	RQ = RP + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = RQ
	if RQ != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
g6:
	RR = 478
	ag = Fn7960(m, W)
	a = m.M
	if ag == 0 {
		qW = RR
		qX = bx
		qY = W
		goto aa
	}
	RS = m.G1
	RT = *(*int32)(unsafe.Add(a, uint32(RS)+uint32(_consts[233])))
	aOE = *(*int32)(unsafe.Add(a, uint32(RS)+uint32(_consts[57])))
	RU = 0
	x = Fn7961(m, ag, W, RT, RT, aOE, RU)
	a = m.M
	if x == RU {
		fc = RR
		fd = bx
		fe = W
		ff = ag
		goto B
	}
	if W == bx {
		goto tt
	}
	RV = 0
	aOF = m.G1
	aOG = m.Env.PyDict_SetItemString(m, x, aOF+83216, bx)
	a = m.M
	if !(RV <= aOG) {
		cG = 478
		cH = x
		cI = bx
		cJ = W
		cK = RV
		cL = ag
		goto m
	}
tt:
	RW = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < RW {
		goto g7
	}
	RX = RW + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = RX
	if RX != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
g7:
	aOH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aOI = m.G9
	RY = m.G1
	RZ = *(*int32)(unsafe.Add(a, uint32(RY)+uint32(_consts[234])))
	R0 = *(*int32)(unsafe.Add(a, uint32(RY)+uint32(_consts[69])))
	if aOH != aOI {
		goto tu
	}
	aOJ = m.Env.PyDict_SetItem(m, x, R0, RZ)
	a = m.M
	R1 = aOJ
tv:
	R2 = 0
	if R2 <= R1 {
		goto tw
	}
	q5 = 480
	q6 = x
	q7 = 0
	q8 = W
	q9 = R2
	ra = ag
	goto X
tu:
	aOK = m.Env.PyObject_SetItem(m, x, R0, RZ)
	a = m.M
	R1 = aOK
	goto tv
tw:
	w6 = 482
	oC = m.G1
	R3 = 0
	aOL = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[235])))
	aOM = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[57])))
	aON = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[1])))
	aOO = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[236])))
	l2 = Fn7957(m, oC+739232, R3, aOL, aOM, aON, aOO)
	a = m.M
	if l2 == R3 {
		am = w6
		an = x
		ao = W
		ap = ag
		goto g
	}
	aOP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aOQ = m.G1
	aOR = *(*int32)(unsafe.Add(a, uint32(aOQ)+uint32(_consts[83])))
	hH = Fn7958(m, aOR, b+100, -2147483647)
	a = m.M
	R4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < R4 {
		goto g8
	}
	R5 = R4 + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = R5
	if R5 != 0 {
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
	aOS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aOT = m.G9
	aOU = m.G1
	R6 = *(*int32)(unsafe.Add(a, uint32(aOU)+uint32(_consts[177])))
	if aOS != aOT {
		goto tx
	}
	aOV = m.Env.PyDict_SetItem(m, x, R6, hH)
	a = m.M
	R7 = aOV
ty:
	if 0 <= R7 {
		goto tz
	}
	R8 = 0
	y = w6
	z = x
	A = hH
	B = R8
	C = W
	D = R8
	E = ag
	goto d
tx:
	aOW = m.Env.PyObject_SetItem(m, x, R6, hH)
	a = m.M
	R7 = aOW
	goto ty
tz:
	R9 = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < R9 {
		goto g9
	}
	Sa = R9 + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = Sa
	if Sa != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
g9:
	w7 = 487
	oD = m.G1
	Sb = 0
	aOX = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[237])))
	aOY = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[57])))
	aOZ = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[1])))
	aO0 = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[238])))
	l3 = Fn7957(m, oD+739248, Sb, aOX, aOY, aOZ, aO0)
	a = m.M
	if l3 == Sb {
		am = w7
		an = x
		ao = W
		ap = ag
		goto g
	}
	aO1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aO2 = m.G1
	aO3 = *(*int32)(unsafe.Add(a, uint32(aO2)+uint32(_consts[83])))
	hI = Fn7958(m, aO3, b+100, -2147483647)
	a = m.M
	Sc = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < Sc {
		goto ha
	}
	Sd = Sc + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = Sd
	if Sd != 0 {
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
	aO4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aO5 = m.G9
	aO6 = m.G1
	Se = *(*int32)(unsafe.Add(a, uint32(aO6)+uint32(_consts[208])))
	if aO4 != aO5 {
		goto tA
	}
	aO7 = m.Env.PyDict_SetItem(m, x, Se, hI)
	a = m.M
	Sf = aO7
tB:
	if 0 <= Sf {
		goto tC
	}
	Sg = 0
	y = w7
	z = x
	A = hI
	B = Sg
	C = W
	D = Sg
	E = ag
	goto d
tA:
	aO8 = m.Env.PyObject_SetItem(m, x, Se, hI)
	a = m.M
	Sf = aO8
	goto tB
tC:
	Sh = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < Sh {
		goto hb
	}
	Si = Sh + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = Si
	if Si != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
hb:
	w8 = 491
	oE = m.G1
	Sj = 0
	aO9 = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[239])))
	aPa = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[57])))
	aPb = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[1])))
	aPc = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[240])))
	l4 = Fn7957(m, oE+739264, Sj, aO9, aPa, aPb, aPc)
	a = m.M
	if l4 == Sj {
		am = w8
		an = x
		ao = W
		ap = ag
		goto g
	}
	aPd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aPe = m.G1
	aPf = *(*int32)(unsafe.Add(a, uint32(aPe)+uint32(_consts[83])))
	hJ = Fn7958(m, aPf, b+100, -2147483647)
	a = m.M
	Sk = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < Sk {
		goto hc
	}
	Sl = Sk + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = Sl
	if Sl != 0 {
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
	aPg = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aPh = m.G9
	aPi = m.G1
	Sm = *(*int32)(unsafe.Add(a, uint32(aPi)+uint32(_consts[211])))
	if aPg != aPh {
		goto tD
	}
	aPj = m.Env.PyDict_SetItem(m, x, Sm, hJ)
	a = m.M
	Sn = aPj
tE:
	if 0 <= Sn {
		goto tF
	}
	So = 0
	y = w8
	z = x
	A = hJ
	B = So
	C = W
	D = So
	E = ag
	goto d
tD:
	aPk = m.Env.PyObject_SetItem(m, x, Sm, hJ)
	a = m.M
	Sn = aPk
	goto tE
tF:
	Sp = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < Sp {
		goto hd
	}
	Sq = Sp + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = Sq
	if Sq != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
hd:
	w9 = 495
	oF = m.G1
	Sr = 0
	aPl = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[241])))
	aPm = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[57])))
	aPn = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[1])))
	aPo = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[242])))
	l5 = Fn7957(m, oF+739280, Sr, aPl, aPm, aPn, aPo)
	a = m.M
	if l5 == Sr {
		dj = w9
		dk = x
		dl = W
		dm = ag
		goto q
	}
	aPp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aPq = m.G1
	aPr = *(*int32)(unsafe.Add(a, uint32(aPq)+uint32(_consts[83])))
	hK = Fn7958(m, aPr, b+100, -2147483647)
	a = m.M
	Ss = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < Ss {
		goto he
	}
	St = Ss + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = St
	if St != 0 {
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
	aPs = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aPt = m.G9
	aPu = m.G1
	Su = *(*int32)(unsafe.Add(a, uint32(aPu)+uint32(_consts[214])))
	if aPs != aPt {
		goto tG
	}
	aPv = m.Env.PyDict_SetItem(m, x, Su, hK)
	a = m.M
	Sv = aPv
tH:
	if 0 <= Sv {
		goto tI
	}
	Sw = 0
	y = w9
	z = x
	A = hK
	B = Sw
	C = W
	D = Sw
	E = ag
	goto d
tG:
	aPw = m.Env.PyObject_SetItem(m, x, Su, hK)
	a = m.M
	Sv = aPw
	goto tH
tI:
	Sx = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < Sx {
		goto hf
	}
	Sy = Sx + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = Sy
	if Sy != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
hf:
	xa = 500
	oG = m.G1
	Sz = 0
	aPx = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[243])))
	aPy = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[57])))
	aPz = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[1])))
	aPA = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[244])))
	l6 = Fn7957(m, oG+739296, Sz, aPx, aPy, aPz, aPA)
	a = m.M
	if l6 == Sz {
		dj = xa
		dk = x
		dl = W
		dm = ag
		goto q
	}
	aPB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aPC = m.G1
	aPD = *(*int32)(unsafe.Add(a, uint32(aPC)+uint32(_consts[83])))
	hL = Fn7958(m, aPD, b+100, -2147483647)
	a = m.M
	SA = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < SA {
		goto hg
	}
	SB = SA + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = SB
	if SB != 0 {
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
	aPE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aPF = m.G9
	aPG = m.G1
	SC = *(*int32)(unsafe.Add(a, uint32(aPG)+uint32(_consts[217])))
	if aPE != aPF {
		goto tJ
	}
	aPH = m.Env.PyDict_SetItem(m, x, SC, hL)
	a = m.M
	SD = aPH
tK:
	if 0 <= SD {
		goto tL
	}
	SE = 0
	y = xa
	z = x
	A = hL
	B = SE
	C = W
	D = SE
	E = ag
	goto d
tJ:
	aPI = m.Env.PyObject_SetItem(m, x, SC, hL)
	a = m.M
	SD = aPI
	goto tK
tL:
	SF = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < SF {
		goto hh
	}
	SG = SF + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = SG
	if SG != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
hh:
	SH = 478
	aPJ = m.G1
	aPK = *(*int32)(unsafe.Add(a, uint32(aPJ)+uint32(_consts[233])))
	hM = Fn7962(m, ag, aPK, W, x)
	a = m.M
	if hM == 0 {
		zv = SH
		zw = x
		zx = W
		zy = ag
		goto aH
	}
	aPL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hM)
	a = m.M
	SI = m.G1
	aPM = *(*int32)(unsafe.Add(a, uint32(SI)+uint32(_consts[1])))
	aPN = *(*int32)(unsafe.Add(a, uint32(SI)+uint32(_consts[233])))
	aPO = m.Env.PyDict_SetItem(m, aPM, aPN, hM)
	a = m.M
	if !(0 <= aPO) {
		SJ = 0
		y = SH
		z = x
		A = hM
		B = SJ
		C = W
		D = SJ
		E = ag
		goto d
	}
	SK = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < SK {
		goto hi
	}
	SL = SK + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = SL
	if SL != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
hi:
	SM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < SM {
		goto hj
	}
	SN = SM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = SN
	if SN != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
hj:
	SO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < SO {
		goto hk
	}
	SP = SO + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = SP
	if SP != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
hk:
	SQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < SQ {
		goto hl
	}
	SR = SQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = SR
	if SR != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
hl:
	aPP = m.G1
	aPQ = *(*int32)(unsafe.Add(a, uint32(aPP)+uint32(_consts[68])))
	l7 = Fn7955(m, aPQ)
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
		SS = 0
		at5 = SS
		at6 = SS
		at7 = l7
		goto dg
	}
	ST = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < ST {
		goto hm
	}
	SU = ST + -1
	*(*int32)(unsafe.Add(a, uint32(l7))) = SU
	if SU != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
hm:
	SV = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < SV {
		goto tM
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = SV + 1
tM:
	aO = Fn7959(m, by)
	a = m.M
	if aO == 0 {
		at5 = by
		at6 = 0
		at7 = by
		goto dg
	}
	SW = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < SW {
		goto hn
	}
	SX = SW + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = SX
	if SX != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
hn:
	oH = 505
	b9 = Fn7960(m, aO)
	a = m.M
	if b9 == 0 {
		gf = oH
		gg = aO
		gh = by
		goto D
	}
	SY = m.G1
	SZ = *(*int32)(unsafe.Add(a, uint32(SY)+uint32(_consts[245])))
	aPR = *(*int32)(unsafe.Add(a, uint32(SY)+uint32(_consts[57])))
	S0 = 0
	K = Fn7961(m, b9, aO, SZ, SZ, aPR, S0)
	a = m.M
	if K == S0 {
		dj = oH
		dk = aO
		dl = b9
		dm = by
		goto q
	}
	if aO == by {
		goto tN
	}
	aPS = m.G1
	aPT = m.Env.PyDict_SetItemString(m, K, aPS+83216, by)
	a = m.M
	if aPT < 0 {
		X = oH
		Y = aO
		Z = K
		aa = b9
		ab = by
		goto f
	}
tN:
	S1 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < S1 {
		goto ho
	}
	S2 = S1 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = S2
	if S2 != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ho:
	aPU = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aPV = m.G9
	S3 = m.G1
	S4 = *(*int32)(unsafe.Add(a, uint32(S3)+uint32(_consts[246])))
	S5 = *(*int32)(unsafe.Add(a, uint32(S3)+uint32(_consts[69])))
	if aPU != aPV {
		goto tO
	}
	aPW = m.Env.PyDict_SetItem(m, K, S5, S4)
	a = m.M
	S6 = aPW
tP:
	S7 = 0
	if S7 <= S6 {
		goto tQ
	}
	gi = 507
	gj = aO
	gk = K
	gl = 0
	gm = b9
	gn = S7
	goto F
tO:
	aPX = m.Env.PyObject_SetItem(m, K, S5, S4)
	a = m.M
	S6 = aPX
	goto tP
tQ:
	xb = 0
	oI = m.G1
	aPY = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[247])))
	aPZ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[57])))
	aP0 = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[1])))
	aP1 = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[248])))
	l8 = Fn7957(m, oI+739312, xb, aPY, aPZ, aP0, aP1)
	a = m.M
	if l8 == xb {
		at3 = xb
		goto dh
	}
	aP2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l8
	S8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S8
	aP3 = m.G1
	aP4 = *(*int32)(unsafe.Add(a, uint32(aP3)+uint32(_consts[83])))
	hN = Fn7958(m, aP4, b+100, -2147483647)
	a = m.M
	S9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < S9 {
		goto hp
	}
	Ta = S9 + -1
	*(*int32)(unsafe.Add(a, uint32(l8))) = Ta
	if Ta != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, l8)
	a = m.M
hp:
	if hN == 0 {
		at3 = S8
		goto dh
	}
	aP5 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aP6 = m.G9
	aP7 = m.G1
	Tb = *(*int32)(unsafe.Add(a, uint32(aP7)+uint32(_consts[177])))
	if aP5 != aP6 {
		goto tR
	}
	aP8 = m.Env.PyDict_SetItem(m, K, Tb, hN)
	a = m.M
	Tc = aP8
tS:
	if 0 <= Tc {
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
	aP9 = m.Env.PyObject_SetItem(m, K, Tb, hN)
	a = m.M
	Tc = aP9
	goto tS
tT:
	Td = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < Td {
		goto hq
	}
	Te = Td + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = Te
	if Te != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
hq:
	aQa = m.G1
	aQb = *(*int32)(unsafe.Add(a, uint32(aQa)+uint32(_consts[177])))
	Tf = m.Env.PyObject_GetItem(m, K, aQb)
	a = m.M
	if Tf != 0 {
		c7 = Tf
		goto hr
	}
	aQc = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aQd = *(*int32)(unsafe.Add(a, uint32(aQc)+uint32(_consts[177])))
	Tg = Fn7955(m, aQd)
	a = m.M
	if Tg != 0 {
		c7 = Tg
		goto hr
	}
	Th = 0
	gi = 513
	gj = aO
	gk = K
	gl = Th
	gm = b9
	gn = Th
	goto F
hr:
	aQe = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aQf = m.G9
	aQg = m.G1
	Ti = *(*int32)(unsafe.Add(a, uint32(aQg)+uint32(_consts[208])))
	if aQe != aQf {
		goto tU
	}
	aQh = m.Env.PyDict_SetItem(m, K, Ti, c7)
	a = m.M
	Tj = aQh
tV:
	if Tj < 0 {
		goto aI
	}
	aQj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aQk = m.G9
	aQl = m.G1
	Tk = *(*int32)(unsafe.Add(a, uint32(aQl)+uint32(_consts[211])))
	if aQj != aQk {
		goto tW
	}
	aQm = m.Env.PyDict_SetItem(m, K, Tk, c7)
	a = m.M
	Tl = aQm
tX:
	if Tl < 0 {
		goto aI
	}
	aQo = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aQp = m.G9
	aQq = m.G1
	Tm = *(*int32)(unsafe.Add(a, uint32(aQq)+uint32(_consts[214])))
	if aQo != aQp {
		goto tY
	}
	aQr = m.Env.PyDict_SetItem(m, K, Tm, c7)
	a = m.M
	Tn = aQr
tZ:
	if Tn < 0 {
		goto aI
	}
	aQt = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aQu = m.G9
	aQv = m.G1
	To = *(*int32)(unsafe.Add(a, uint32(aQv)+uint32(_consts[217])))
	if aQt != aQu {
		goto t0
	}
	aQw = m.Env.PyDict_SetItem(m, K, To, c7)
	a = m.M
	Tp = aQw
t1:
	if 0 <= Tp {
		goto t2
	}
	eD = 513
	eE = aO
	eF = K
	eG = b9
	eH = c7
	goto w
tU:
	aQi = m.Env.PyObject_SetItem(m, K, Ti, c7)
	a = m.M
	Tj = aQi
	goto tV
tW:
	aQn = m.Env.PyObject_SetItem(m, K, Tk, c7)
	a = m.M
	Tl = aQn
	goto tX
tY:
	aQs = m.Env.PyObject_SetItem(m, K, Tm, c7)
	a = m.M
	Tn = aQs
	goto tZ
t0:
	aQx = m.Env.PyObject_SetItem(m, K, To, c7)
	a = m.M
	Tp = aQx
	goto t1
t2:
	Tq = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < Tq {
		goto hs
	}
	Tr = Tq + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = Tr
	if Tr != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
hs:
	aQy = m.G1
	aQz = *(*int32)(unsafe.Add(a, uint32(aQy)+uint32(_consts[245])))
	hO = Fn7962(m, b9, aQz, aO, K)
	a = m.M
	if hO == 0 {
		vc = oH
		vd = aO
		ve = K
		vf = b9
		goto am
	}
	aQA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hO)
	a = m.M
	Ts = m.G1
	aQB = *(*int32)(unsafe.Add(a, uint32(Ts)+uint32(_consts[1])))
	aQC = *(*int32)(unsafe.Add(a, uint32(Ts)+uint32(_consts[245])))
	aQD = m.Env.PyDict_SetItem(m, aQB, aQC, hO)
	a = m.M
	if !(0 <= aQD) {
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
	Tt = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < Tt {
		goto ht
	}
	Tu = Tt + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = Tu
	if Tu != 0 {
		goto ht
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
ht:
	Tv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Tv {
		goto hu
	}
	Tw = Tv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = Tw
	if Tw != 0 {
		goto hu
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
hu:
	Tx = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < Tx {
		goto hv
	}
	Ty = Tx + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = Ty
	if Ty != 0 {
		goto hv
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
hv:
	Tz = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < Tz {
		goto hw
	}
	TA = Tz + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = TA
	if TA != 0 {
		goto hw
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
hw:
	aQE = m.G1
	aQF = *(*int32)(unsafe.Add(a, uint32(aQE)+uint32(_consts[68])))
	l9 = Fn7955(m, aQF)
	a = m.M
	if l9 == 0 {
		c = 1
		d = 516
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l9
	TB = 0
	ca = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if ca == 0 {
		jU = 516
		jV = l9
		jW = TB
		goto K
	}
	TC = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 1073741823 < TC {
		goto hx
	}
	TD = TC + -1
	*(*int32)(unsafe.Add(a, uint32(l9))) = TD
	if TD != 0 {
		goto hx
	}
	m.Env.X_Py_Dealloc(m, l9)
	a = m.M
hx:
	TE = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < TE {
		goto t3
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = TE + 1
t3:
	a5 = Fn7959(m, ca)
	a = m.M
	if a5 == 0 {
		nq = 516
		ke = ca
		nr = TB
		goto O
	}
	TF = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < TF {
		goto hy
	}
	TG = TF + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = TG
	if TG != 0 {
		goto hy
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
hy:
	cQ = Fn7960(m, a5)
	a = m.M
	if cQ == 0 {
		jX = 516
		jY = a5
		jZ = 0
		j0 = ca
		goto J
	}
	oJ = 516
	TH = m.G1
	TI = *(*int32)(unsafe.Add(a, uint32(TH)+uint32(_consts[249])))
	aQG = *(*int32)(unsafe.Add(a, uint32(TH)+uint32(_consts[57])))
	TJ = 0
	ax = Fn7961(m, cQ, a5, TI, TI, aQG, TJ)
	a = m.M
	if ax == TJ {
		nl = oJ
		nm = cQ
		nn = a5
		no = ca
		goto P
	}
	if a5 == ca {
		goto t4
	}
	aQH = m.G1
	aQI = m.Env.PyDict_SetItemString(m, ax, aQH+83216, ca)
	a = m.M
	if aQI < 0 {
		X = oJ
		Y = cQ
		Z = a5
		aa = ca
		ab = ax
		goto f
	}
t4:
	TK = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < TK {
		goto hz
	}
	TL = TK + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = TL
	if TL != 0 {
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
	aQJ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	aQK = m.G9
	TM = m.G1
	TN = *(*int32)(unsafe.Add(a, uint32(TM)+uint32(_consts[211])))
	TO = *(*int32)(unsafe.Add(a, uint32(TM)+uint32(_consts[69])))
	if aQJ != aQK {
		goto t5
	}
	aQL = m.Env.PyDict_SetItem(m, ax, TO, TN)
	a = m.M
	TP = aQL
t6:
	TQ = 0
	if TQ <= TP {
		goto t7
	}
	cG = 518
	cH = cQ
	cI = a5
	cJ = eu
	cK = TQ
	cL = ax
	goto m
t5:
	aQM = m.Env.PyObject_SetItem(m, ax, TO, TN)
	a = m.M
	TP = aQM
	goto t6
t7:
	aQN = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	aQO = m.G9
	aQP = m.G1
	TR = *(*int32)(unsafe.Add(a, uint32(aQP)+uint32(_consts[91])))
	if aQN != aQO {
		goto t8
	}
	aQQ = m.G30
	aQR = m.Env.PyDict_SetItem(m, ax, TR, aQQ)
	a = m.M
	TS = aQR
t9:
	TT = 0
	if TT <= TS {
		goto ua
	}
	cG = 519
	cH = cQ
	cI = a5
	cJ = eu
	cK = TT
	cL = ax
	goto m
t8:
	aQS = m.G30
	aQT = m.Env.PyObject_SetItem(m, ax, TR, aQS)
	a = m.M
	TS = aQT
	goto t9
ua:
	oK = m.G1
	TU = 0
	aQU = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[250])))
	aQV = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[57])))
	aQW = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[1])))
	aQX = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[251])))
	hP = Fn7957(m, oK+739328, TU, aQU, aQV, aQW, aQX)
	a = m.M
	if hP == TU {
		goto di
	}
	aQY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hP)
	a = m.M
	aQZ = m.Env.PyList_Append(m, eu, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hP
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aQ0 = m.G1
	aQ1 = *(*int32)(unsafe.Add(a, uint32(aQ0)+uint32(_consts[83])))
	hQ = Fn7958(m, aQ1, b+100, -2147483647)
	a = m.M
	TV = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < TV {
		goto hA
	}
	TW = TV + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = TW
	if TW != 0 {
		goto hA
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
hA:
	if hQ == 0 {
		goto di
	}
	aQ2 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	aQ3 = m.G9
	aQ4 = m.G1
	TX = *(*int32)(unsafe.Add(a, uint32(aQ4)+uint32(_consts[211])))
	if aQ2 != aQ3 {
		goto ub
	}
	aQ5 = m.Env.PyDict_SetItem(m, ax, TX, hQ)
	a = m.M
	TY = aQ5
uc:
	if 0 <= TY {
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
	aQ6 = m.Env.PyObject_SetItem(m, ax, TX, hQ)
	a = m.M
	TY = aQ6
	goto uc
ud:
	TZ = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < TZ {
		goto hB
	}
	T1 = TZ + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = T1
	if T1 != 0 {
		goto hB
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
hB:
	aQ7 = m.G1
	aQ8 = *(*int32)(unsafe.Add(a, uint32(aQ7)+uint32(_consts[249])))
	fy = Fn7962(m, cQ, aQ8, a5, ax)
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
	aQ9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fy)
	a = m.M
	Fn7963(m, eu, fy)
	a = m.M
	T2 = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < T2 {
		goto hC
	}
	T3 = T2 + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = T3
	if T3 != 0 {
		goto hC
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
hC:
	T4 = 0
	T5 = m.G1
	aRa = *(*int32)(unsafe.Add(a, uint32(T5)+uint32(_consts[1])))
	aRb = *(*int32)(unsafe.Add(a, uint32(T5)+uint32(_consts[249])))
	aRc = m.Env.PyDict_SetItem(m, aRa, aRb, fy)
	a = m.M
	if !(T4 <= aRc) {
		y = oJ
		z = cQ
		A = a5
		B = 0
		C = T4
		D = fy
		E = ax
		goto d
	}
	T6 = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < T6 {
		goto hD
	}
	T7 = T6 + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = T7
	if T7 != 0 {
		goto hD
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
hD:
	T8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < T8 {
		goto hE
	}
	T9 = T8 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = T9
	if T9 != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
hE:
	Ua = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < Ua {
		goto hF
	}
	Ub = Ua + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = Ub
	if Ub != 0 {
		goto hF
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
hF:
	Uc = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Uc {
		goto hG
	}
	Ud = Uc + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = Ud
	if Ud != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
hG:
	aRd = m.G1
	aRe = *(*int32)(unsafe.Add(a, uint32(aRd)+uint32(_consts[68])))
	ma = Fn7955(m, aRe)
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
	Ue = *(*int32)(unsafe.Add(a, uint32(ma)))
	if 1073741823 < Ue {
		goto hH
	}
	Uf = Ue + -1
	*(*int32)(unsafe.Add(a, uint32(ma))) = Uf
	if Uf != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, ma)
	a = m.M
hH:
	Ug = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < Ug {
		goto ue
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = Ug + 1
ue:
	s5 = 526
	c8 = Fn7959(m, cb)
	a = m.M
	if c8 == 0 {
		qZ = s5
		np = cb
		goto Z
	}
	Uh = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < Uh {
		goto hI
	}
	Ui = Uh + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = Ui
	if Ui != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
hI:
	ev = Fn7960(m, c8)
	a = m.M
	if ev == 0 {
		gf = s5
		gg = cb
		gh = c8
		goto D
	}
	xd = 0
	Uj = m.G1
	Uk = *(*int32)(unsafe.Add(a, uint32(Uj)+uint32(_consts[252])))
	aRf = *(*int32)(unsafe.Add(a, uint32(Uj)+uint32(_consts[57])))
	dC = Fn7961(m, ev, c8, Uk, Uk, aRf, xd)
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
	Ul = 0
	aRg = m.G1
	aRh = m.Env.PyDict_SetItemString(m, dC, aRg+83216, cb)
	a = m.M
	if aRh < Ul {
		atX = s5
		atY = cb
		atZ = ev
		at0 = Ul
		at1 = dC
		at2 = c8
		goto dj
	}
uf:
	Um = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < Um {
		goto hJ
	}
	Un = Um + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = Un
	if Un != 0 {
		goto hJ
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
hJ:
	aRi = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	aRj = m.G9
	Uo = m.G1
	Up = *(*int32)(unsafe.Add(a, uint32(Uo)+uint32(_consts[253])))
	Uq = *(*int32)(unsafe.Add(a, uint32(Uo)+uint32(_consts[69])))
	if aRi != aRj {
		goto ug
	}
	aRk = m.Env.PyDict_SetItem(m, dC, Uq, Up)
	a = m.M
	Ur = aRk
uh:
	xe = 0
	if xe <= Ur {
		goto ui
	}
	kf = 527
	kg = ev
	kh = c8
	ki = dC
	kj = xe
	goto N
ug:
	aRl = m.Env.PyObject_SetItem(m, dC, Uq, Up)
	a = m.M
	Ur = aRl
	goto uh
ui:
	aRm = m.G1
	aRn = *(*int32)(unsafe.Add(a, uint32(aRm)+uint32(_consts[252])))
	hR = Fn7962(m, ev, aRn, c8, dC)
	a = m.M
	if hR == 0 {
		kf = 526
		kg = ev
		kh = c8
		ki = dC
		kj = xe
		goto N
	}
	aRo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hR)
	a = m.M
	Us = 0
	Ut = m.G1
	aRp = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[1])))
	aRq = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[252])))
	aRr = m.Env.PyDict_SetItem(m, aRp, aRq, hR)
	a = m.M
	if !(Us <= aRr) {
		bb = 526
		bc = hR
		bd = ev
		be = 0
		bf = dC
		bg = Us
		bh = c8
		goto i
	}
	Uu = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < Uu {
		goto hK
	}
	Uv = Uu + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = Uv
	if Uv != 0 {
		goto hK
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
hK:
	Uw = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < Uw {
		goto hL
	}
	Ux = Uw + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = Ux
	if Ux != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
hL:
	Uy = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < Uy {
		goto hM
	}
	Uz = Uy + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = Uz
	if Uz != 0 {
		goto hM
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
hM:
	UA = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < UA {
		goto hN
	}
	UB = UA + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = UB
	if UB != 0 {
		goto hN
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
hN:
	aRs = m.G1
	aRt = *(*int32)(unsafe.Add(a, uint32(aRs)+uint32(_consts[68])))
	mb = Fn7955(m, aRt)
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
		UC = 0
		atU = UC
		atV = mb
		atW = UC
		goto dk
	}
	UD = *(*int32)(unsafe.Add(a, uint32(mb)))
	if 1073741823 < UD {
		goto hO
	}
	UE = UD + -1
	*(*int32)(unsafe.Add(a, uint32(mb))) = UE
	if UE != 0 {
		goto hO
	}
	m.Env.X_Py_Dealloc(m, mb)
	a = m.M
hO:
	UF = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < UF {
		goto uj
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = UF + 1
uj:
	c9 = Fn7959(m, bz)
	a = m.M
	if c9 == 0 {
		atU = bz
		atV = bz
		atW = 0
		goto dk
	}
	UG = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < UG {
		goto hP
	}
	UH = UG + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = UH
	if UH != 0 {
		goto hP
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
hP:
	ew = Fn7960(m, c9)
	a = m.M
	if ew == 0 {
		zH = 530
		zI = bz
		zJ = c9
		goto aG
	}
	UI = 0
	UJ = m.G1
	UK = *(*int32)(unsafe.Add(a, uint32(UJ)+uint32(_consts[254])))
	aRu = *(*int32)(unsafe.Add(a, uint32(UJ)+uint32(_consts[57])))
	cc = Fn7961(m, ew, c9, UK, UK, aRu, UI)
	a = m.M
	if cc == 0 {
		kf = 530
		kg = bz
		kh = ew
		ki = c9
		kj = UI
		goto N
	}
	if c9 == bz {
		goto uk
	}
	UL = 0
	aRv = m.G1
	aRw = m.Env.PyDict_SetItemString(m, cc, aRv+83216, bz)
	a = m.M
	if !(UL <= aRw) {
		bb = 530
		bc = cc
		bd = bz
		be = 0
		bf = c9
		bg = UL
		bh = ew
		goto i
	}
uk:
	UM = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < UM {
		goto hQ
	}
	UN = UM + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = UN
	if UN != 0 {
		goto hQ
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
hQ:
	aRx = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	aRy = m.G9
	UO = m.G1
	UP = *(*int32)(unsafe.Add(a, uint32(UO)+uint32(_consts[255])))
	UQ = *(*int32)(unsafe.Add(a, uint32(UO)+uint32(_consts[69])))
	if aRx != aRy {
		goto ul
	}
	aRz = m.Env.PyDict_SetItem(m, cc, UQ, UP)
	a = m.M
	UR = aRz
um:
	US = 0
	if US <= UR {
		goto un
	}
	atS = 531
	atT = US
	goto dl
ul:
	aRA = m.Env.PyObject_SetItem(m, cc, UQ, UP)
	a = m.M
	UR = aRA
	goto um
un:
	aRB = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	aRC = m.G9
	aRD = m.G1
	UT = *(*int32)(unsafe.Add(a, uint32(aRD)+uint32(_consts[91])))
	if aRB != aRC {
		goto uo
	}
	aRE = m.G31
	aRF = m.Env.PyDict_SetItem(m, cc, UT, aRE)
	a = m.M
	UU = aRF
up:
	xf = 0
	if xf <= UU {
		goto uq
	}
	atS = 532
	atT = xf
	goto dl
uo:
	aRG = m.G31
	aRH = m.Env.PyObject_SetItem(m, cc, UT, aRG)
	a = m.M
	UU = aRH
	goto up
uq:
	aRI = m.G1
	aRJ = *(*int32)(unsafe.Add(a, uint32(aRI)+uint32(_consts[254])))
	hS = Fn7962(m, ew, aRJ, c9, cc)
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
	aRK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hS)
	a = m.M
	UV = 0
	UW = m.G1
	aRL = *(*int32)(unsafe.Add(a, uint32(UW)+uint32(_consts[1])))
	aRM = *(*int32)(unsafe.Add(a, uint32(UW)+uint32(_consts[254])))
	aRN = m.Env.PyDict_SetItem(m, aRL, aRM, hS)
	a = m.M
	if !(UV <= aRN) {
		qP = 530
		qQ = cc
		qR = hS
		qS = 0
		qT = ew
		qU = UV
		qV = c9
		goto ab
	}
	UX = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < UX {
		goto hR
	}
	UY = UX + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = UY
	if UY != 0 {
		goto hR
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
hR:
	UZ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < UZ {
		goto hS
	}
	U0 = UZ + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = U0
	if U0 != 0 {
		goto hS
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
hS:
	U1 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < U1 {
		goto hT
	}
	U2 = U1 + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = U2
	if U2 != 0 {
		goto hT
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
hT:
	U3 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < U3 {
		goto hU
	}
	U4 = U3 + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = U4
	if U4 != 0 {
		goto hU
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
hU:
	aRO = m.G1
	aRP = *(*int32)(unsafe.Add(a, uint32(aRO)+uint32(_consts[68])))
	mc = Fn7955(m, aRP)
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
	U5 = *(*int32)(unsafe.Add(a, uint32(mc)))
	if 1073741823 < U5 {
		goto hV
	}
	U6 = U5 + -1
	*(*int32)(unsafe.Add(a, uint32(mc))) = U6
	if U6 != 0 {
		goto hV
	}
	m.Env.X_Py_Dealloc(m, mc)
	a = m.M
hV:
	U7 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < U7 {
		goto ur
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = U7 + 1
ur:
	cR = Fn7959(m, cd)
	a = m.M
	if cR == 0 {
		atQ = 535
		zd = cd
		goto dm
	}
	U8 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < U8 {
		goto hW
	}
	U9 = U8 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = U9
	if U9 != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
hW:
	oL = 535
	d4 = Fn7960(m, cR)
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
	Va = 0
	Vb = m.G1
	Vc = *(*int32)(unsafe.Add(a, uint32(Vb)+uint32(_consts[256])))
	aRQ = *(*int32)(unsafe.Add(a, uint32(Vb)+uint32(_consts[57])))
	bA = Fn7961(m, d4, cR, Vc, Vc, aRQ, Va)
	a = m.M
	if bA == 0 {
		y7 = oL
		y8 = cR
		y9 = 0
		za = cd
		zb = Va
		zc = d4
		goto aL
	}
	if cR == cd {
		goto us
	}
	Vd = 0
	aRR = m.G1
	aRS = m.Env.PyDict_SetItemString(m, bA, aRR+83216, cd)
	a = m.M
	if !(Vd <= aRS) {
		qP = oL
		qQ = cR
		qR = bA
		qS = 0
		qT = cd
		qU = Vd
		qV = d4
		goto ab
	}
us:
	Ve = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < Ve {
		goto hX
	}
	Vf = Ve + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = Vf
	if Vf != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
hX:
	aRT = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	aRU = m.G9
	Vg = m.G1
	Vh = *(*int32)(unsafe.Add(a, uint32(Vg)+uint32(_consts[257])))
	Vi = *(*int32)(unsafe.Add(a, uint32(Vg)+uint32(_consts[69])))
	if aRT != aRU {
		goto ut
	}
	aRV = m.Env.PyDict_SetItem(m, bA, Vi, Vh)
	a = m.M
	Vj = aRV
uu:
	Vk = 0
	if Vk <= Vj {
		goto uv
	}
	gp = 536
	gq = cR
	gr = bA
	gs = 0
	gt = d4
	gu = Vk
	goto E
ut:
	aRW = m.Env.PyObject_SetItem(m, bA, Vi, Vh)
	a = m.M
	Vj = aRW
	goto uu
uv:
	aRX = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	aRY = m.G9
	aRZ = m.G1
	Vl = *(*int32)(unsafe.Add(a, uint32(aRZ)+uint32(_consts[91])))
	if aRX != aRY {
		goto uw
	}
	aR0 = m.G30
	aR1 = m.Env.PyDict_SetItem(m, bA, Vl, aR0)
	a = m.M
	Vm = aR1
ux:
	xi = 0
	if xi <= Vm {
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
	aR2 = m.G30
	aR3 = m.Env.PyObject_SetItem(m, bA, Vl, aR2)
	a = m.M
	Vm = aR3
	goto ux
uy:
	aR4 = m.G1
	aR5 = *(*int32)(unsafe.Add(a, uint32(aR4)+uint32(_consts[256])))
	hT = Fn7962(m, d4, aR5, cR, bA)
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
	aR6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hT)
	a = m.M
	Vn = 0
	Vo = m.G1
	aR7 = *(*int32)(unsafe.Add(a, uint32(Vo)+uint32(_consts[1])))
	aR8 = *(*int32)(unsafe.Add(a, uint32(Vo)+uint32(_consts[256])))
	aR9 = m.Env.PyDict_SetItem(m, aR7, aR8, hT)
	a = m.M
	if !(Vn <= aR9) {
		xj = 0
		f = oL
		e = cR
		g = bA
		h = xj
		i = xj
		j = Vn
		k = d4
		l = xj
		n = hT
		goto b
	}
	Vp = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < Vp {
		goto hY
	}
	Vq = Vp + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = Vq
	if Vq != 0 {
		goto hY
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
hY:
	Vr = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < Vr {
		goto hZ
	}
	Vs = Vr + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = Vs
	if Vs != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
hZ:
	Vt = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < Vt {
		goto h0
	}
	Vu = Vt + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = Vu
	if Vu != 0 {
		goto h0
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
h0:
	Vv = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < Vv {
		goto h1
	}
	Vw = Vv + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = Vw
	if Vw != 0 {
		goto h1
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
h1:
	aSa = m.G1
	aSb = *(*int32)(unsafe.Add(a, uint32(aSa)+uint32(_consts[68])))
	md = Fn7955(m, aSb)
	a = m.M
	if md == 0 {
		c = 1
		d = 540
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = md
	Vx = 0
	bB = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if bB == 0 {
		jU = 540
		jV = md
		jW = Vx
		goto K
	}
	Vy = *(*int32)(unsafe.Add(a, uint32(md)))
	if 1073741823 < Vy {
		goto h2
	}
	Vz = Vy + -1
	*(*int32)(unsafe.Add(a, uint32(md))) = Vz
	if Vz != 0 {
		goto h2
	}
	m.Env.X_Py_Dealloc(m, md)
	a = m.M
h2:
	VA = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < VA {
		goto uz
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = VA + 1
uz:
	ay = Fn7959(m, bB)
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
		n = Vx
		goto b
	}
	VB = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < VB {
		goto h3
	}
	VC = VB + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = VC
	if VC != 0 {
		goto h3
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
h3:
	aL = Fn7960(m, ay)
	a = m.M
	if aL == 0 {
		zH = 540
		zI = ay
		zJ = bB
		goto aG
	}
	VD = 0
	s6 = 540
	VE = m.G1
	VF = *(*int32)(unsafe.Add(a, uint32(VE)+uint32(_consts[258])))
	aSc = *(*int32)(unsafe.Add(a, uint32(VE)+uint32(_consts[57])))
	H = Fn7961(m, aL, ay, VF, VF, aSc, VD)
	a = m.M
	if H == 0 {
		VG = 0
		eI = s6
		eJ = aL
		eK = ay
		eL = VG
		eM = VD
		eN = bB
		eO = VG
		goto v
	}
	if ay == bB {
		goto uA
	}
	VH = 0
	aSd = m.G1
	aSe = m.Env.PyDict_SetItemString(m, H, aSd+83216, bB)
	a = m.M
	if aSe < VH {
		atX = s6
		atY = aL
		atZ = ay
		at0 = VH
		at1 = bB
		at2 = H
		goto dj
	}
uA:
	VI = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < VI {
		goto h4
	}
	VJ = VI + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = VJ
	if VJ != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
h4:
	aSf = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aSg = m.G9
	VK = m.G1
	VL = *(*int32)(unsafe.Add(a, uint32(VK)+uint32(_consts[259])))
	VM = *(*int32)(unsafe.Add(a, uint32(VK)+uint32(_consts[69])))
	if aSf != aSg {
		goto uB
	}
	aSh = m.Env.PyDict_SetItem(m, H, VM, VL)
	a = m.M
	VN = aSh
uC:
	VO = 0
	if VO <= VN {
		goto uD
	}
	j1 = 542
	j2 = aL
	j3 = ay
	j4 = VO
	j5 = H
	goto I
uB:
	aSi = m.Env.PyObject_SetItem(m, H, VM, VL)
	a = m.M
	VN = aSi
	goto uC
uD:
	aSj = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aSk = m.G9
	aSl = m.G1
	VP = *(*int32)(unsafe.Add(a, uint32(aSl)+uint32(_consts[91])))
	if aSj != aSk {
		goto uE
	}
	aSm = m.G30
	aSn = m.Env.PyDict_SetItem(m, H, VP, aSm)
	a = m.M
	VQ = aSn
uF:
	VR = 0
	if VR <= VQ {
		goto uG
	}
	j1 = 543
	j2 = aL
	j3 = ay
	j4 = VR
	j5 = H
	goto I
uE:
	aSo = m.G30
	aSp = m.Env.PyObject_SetItem(m, H, VP, aSo)
	a = m.M
	VQ = aSp
	goto uF
uG:
	xk = 0
	oN = m.G1
	aSq = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[260])))
	aSr = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[57])))
	aSs = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[1])))
	aSt = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[261])))
	me = Fn7957(m, oN+739344, xk, aSq, aSr, aSs, aSt)
	a = m.M
	if me == xk {
		atO = xk
		goto dn
	}
	aSu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, me)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = me
	VS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = VS
	aSv = m.G1
	aSw = *(*int32)(unsafe.Add(a, uint32(aSv)+uint32(_consts[83])))
	hU = Fn7958(m, aSw, b+100, -2147483647)
	a = m.M
	VT = *(*int32)(unsafe.Add(a, uint32(me)))
	if 1073741823 < VT {
		goto h5
	}
	VU = VT + -1
	*(*int32)(unsafe.Add(a, uint32(me))) = VU
	if VU != 0 {
		goto h5
	}
	m.Env.X_Py_Dealloc(m, me)
	a = m.M
h5:
	if hU == 0 {
		atO = VS
		goto dn
	}
	aSx = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aSy = m.G9
	aSz = m.G1
	VV = *(*int32)(unsafe.Add(a, uint32(aSz)+uint32(_consts[208])))
	if aSx != aSy {
		goto uH
	}
	aSA = m.Env.PyDict_SetItem(m, H, VV, hU)
	a = m.M
	VW = aSA
uI:
	VX = 0
	if VX <= VW {
		goto uJ
	}
	y = 545
	z = aL
	A = ay
	B = 0
	C = VX
	D = hU
	E = H
	goto d
uH:
	aSB = m.Env.PyObject_SetItem(m, H, VV, hU)
	a = m.M
	VW = aSB
	goto uI
uJ:
	VY = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < VY {
		goto h6
	}
	VZ = VY + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = VZ
	if VZ != 0 {
		goto h6
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
h6:
	xl = 0
	oO = m.G1
	aSC = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[262])))
	aSD = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[57])))
	aSE = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[1])))
	aSF = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[263])))
	mf = Fn7957(m, oO+739360, xl, aSC, aSD, aSE, aSF)
	a = m.M
	if mf == xl {
		atN = xl
		goto do
	}
	aSG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mf
	V0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V0
	aSH = m.G1
	aSI = *(*int32)(unsafe.Add(a, uint32(aSH)+uint32(_consts[83])))
	hV = Fn7958(m, aSI, b+100, -2147483647)
	a = m.M
	V1 = *(*int32)(unsafe.Add(a, uint32(mf)))
	if 1073741823 < V1 {
		goto h7
	}
	V2 = V1 + -1
	*(*int32)(unsafe.Add(a, uint32(mf))) = V2
	if V2 != 0 {
		goto h7
	}
	m.Env.X_Py_Dealloc(m, mf)
	a = m.M
h7:
	if hV == 0 {
		atN = V0
		goto do
	}
	aSJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aSK = m.G9
	aSL = m.G1
	V3 = *(*int32)(unsafe.Add(a, uint32(aSL)+uint32(_consts[211])))
	if aSJ != aSK {
		goto uK
	}
	aSM = m.Env.PyDict_SetItem(m, H, V3, hV)
	a = m.M
	V4 = aSM
uL:
	V5 = 0
	if V5 <= V4 {
		goto uM
	}
	y = 549
	z = aL
	A = ay
	B = 0
	C = V5
	D = hV
	E = H
	goto d
uK:
	aSN = m.Env.PyObject_SetItem(m, H, V3, hV)
	a = m.M
	V4 = aSN
	goto uL
uM:
	V6 = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < V6 {
		goto h8
	}
	V7 = V6 + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = V7
	if V7 != 0 {
		goto h8
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
h8:
	xm = 0
	oP = m.G1
	aSO = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[264])))
	aSP = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[57])))
	aSQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[1])))
	aSR = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[265])))
	mg = Fn7957(m, oP+739376, xm, aSO, aSP, aSQ, aSR)
	a = m.M
	if mg == xm {
		atM = xm
		goto dp
	}
	aSS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mg
	V8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V8
	aST = m.G1
	aSU = *(*int32)(unsafe.Add(a, uint32(aST)+uint32(_consts[83])))
	hW = Fn7958(m, aSU, b+100, -2147483647)
	a = m.M
	V9 = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < V9 {
		goto h9
	}
	Wa = V9 + -1
	*(*int32)(unsafe.Add(a, uint32(mg))) = Wa
	if Wa != 0 {
		goto h9
	}
	m.Env.X_Py_Dealloc(m, mg)
	a = m.M
h9:
	if hW == 0 {
		atM = V8
		goto dp
	}
	aSV = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aSW = m.G9
	aSX = m.G1
	Wb = *(*int32)(unsafe.Add(a, uint32(aSX)+uint32(_consts[84])))
	if aSV != aSW {
		goto uN
	}
	aSY = m.Env.PyDict_SetItem(m, H, Wb, hW)
	a = m.M
	Wc = aSY
uO:
	Wd = 0
	if Wd <= Wc {
		goto uP
	}
	y = 555
	z = aL
	A = ay
	B = 0
	C = Wd
	D = hW
	E = H
	goto d
uN:
	aSZ = m.Env.PyObject_SetItem(m, H, Wb, hW)
	a = m.M
	Wc = aSZ
	goto uO
uP:
	We = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < We {
		goto ia
	}
	Wf = We + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = Wf
	if Wf != 0 {
		goto ia
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
ia:
	xn = 0
	oQ = m.G1
	aS0 = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[266])))
	aS1 = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[57])))
	aS2 = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[1])))
	aS3 = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[267])))
	mh = Fn7957(m, oQ+739392, xn, aS0, aS1, aS2, aS3)
	a = m.M
	if mh == xn {
		atL = xn
		goto dq
	}
	aS4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mh
	Wg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Wg
	aS5 = m.G1
	aS6 = *(*int32)(unsafe.Add(a, uint32(aS5)+uint32(_consts[83])))
	hX = Fn7958(m, aS6, b+100, -2147483647)
	a = m.M
	Wh = *(*int32)(unsafe.Add(a, uint32(mh)))
	if 1073741823 < Wh {
		goto ib
	}
	Wi = Wh + -1
	*(*int32)(unsafe.Add(a, uint32(mh))) = Wi
	if Wi != 0 {
		goto ib
	}
	m.Env.X_Py_Dealloc(m, mh)
	a = m.M
ib:
	if hX == 0 {
		atL = Wg
		goto dq
	}
	aS7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aS8 = m.G9
	aS9 = m.G1
	Wj = *(*int32)(unsafe.Add(a, uint32(aS9)+uint32(_consts[217])))
	if aS7 != aS8 {
		goto uQ
	}
	aTa = m.Env.PyDict_SetItem(m, H, Wj, hX)
	a = m.M
	Wk = aTa
uR:
	Wl = 0
	if Wl <= Wk {
		goto uS
	}
	y = 561
	z = aL
	A = ay
	B = 0
	C = Wl
	D = hX
	E = H
	goto d
uQ:
	aTb = m.Env.PyObject_SetItem(m, H, Wj, hX)
	a = m.M
	Wk = aTb
	goto uR
uS:
	Wm = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < Wm {
		goto ic
	}
	Wn = Wm + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = Wn
	if Wn != 0 {
		goto ic
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
ic:
	aTc = m.G1
	aTd = *(*int32)(unsafe.Add(a, uint32(aTc)+uint32(_consts[258])))
	hY = Fn7962(m, aL, aTd, ay, H)
	a = m.M
	if hY == 0 {
		u8 = s6
		u9 = aL
		va = ay
		vb = H
		goto an
	}
	aTe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hY)
	a = m.M
	Wo = m.G1
	aTf = *(*int32)(unsafe.Add(a, uint32(Wo)+uint32(_consts[1])))
	aTg = *(*int32)(unsafe.Add(a, uint32(Wo)+uint32(_consts[258])))
	aTh = m.Env.PyDict_SetItem(m, aTf, aTg, hY)
	a = m.M
	if !(0 <= aTh) {
		Wp = 0
		bb = s6
		bc = aL
		bd = ay
		be = Wp
		bf = hY
		bg = Wp
		bh = H
		goto i
	}
	Wq = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < Wq {
		goto id
	}
	Wr = Wq + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = Wr
	if Wr != 0 {
		goto id
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
id:
	Ws = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Ws {
		goto ie
	}
	Wt = Ws + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = Wt
	if Wt != 0 {
		goto ie
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ie:
	Wu = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < Wu {
		goto ig
	}
	Wv = Wu + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = Wv
	if Wv != 0 {
		goto ig
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ig:
	Ww = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < Ww {
		goto ih
	}
	Wx = Ww + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = Wx
	if Wx != 0 {
		goto ih
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ih:
	aTi = m.G1
	aTj = *(*int32)(unsafe.Add(a, uint32(aTi)+uint32(_consts[68])))
	mi = Fn7955(m, aTj)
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
	Wy = *(*int32)(unsafe.Add(a, uint32(mi)))
	if 1073741823 < Wy {
		goto ii
	}
	Wz = Wy + -1
	*(*int32)(unsafe.Add(a, uint32(mi))) = Wz
	if Wz != 0 {
		goto ii
	}
	m.Env.X_Py_Dealloc(m, mi)
	a = m.M
ii:
	WA = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < WA {
		goto uT
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = WA + 1
uT:
	s7 = 573
	dD = Fn7959(m, ce)
	a = m.M
	if dD == 0 {
		qZ = s7
		np = ce
		goto Z
	}
	WB = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < WB {
		goto ij
	}
	WC = WB + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = WC
	if WC != 0 {
		goto ij
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
ij:
	eP = Fn7960(m, dD)
	a = m.M
	if eP == 0 {
		gf = s7
		gg = ce
		gh = dD
		goto D
	}
	xo = 0
	WD = m.G1
	WE = *(*int32)(unsafe.Add(a, uint32(WD)+uint32(_consts[268])))
	aTk = *(*int32)(unsafe.Add(a, uint32(WD)+uint32(_consts[57])))
	cS = Fn7961(m, eP, dD, WE, WE, aTk, xo)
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
	aTl = m.G1
	aTm = m.Env.PyDict_SetItemString(m, cS, aTl+83216, ce)
	a = m.M
	if !(0 <= aTm) {
		WF = 0
		bb = s7
		bc = ce
		bd = eP
		be = WF
		bf = cS
		bg = WF
		bh = dD
		goto i
	}
uU:
	WG = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < WG {
		goto ik
	}
	WH = WG + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = WH
	if WH != 0 {
		goto ik
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
ik:
	aTn = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	aTo = m.G9
	WI = m.G1
	WJ = *(*int32)(unsafe.Add(a, uint32(WI)+uint32(_consts[269])))
	WK = *(*int32)(unsafe.Add(a, uint32(WI)+uint32(_consts[69])))
	if aTn != aTo {
		goto uV
	}
	aTp = m.Env.PyDict_SetItem(m, cS, WK, WJ)
	a = m.M
	WL = aTp
uW:
	WM = 0
	if WM <= WL {
		goto uX
	}
	y5 = 575
	y6 = WM
	goto aM
uV:
	aTq = m.Env.PyObject_SetItem(m, cS, WK, WJ)
	a = m.M
	WL = aTq
	goto uW
uX:
	aTr = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	aTs = m.G9
	aTt = m.G1
	WN = *(*int32)(unsafe.Add(a, uint32(aTt)+uint32(_consts[91])))
	if aTr != aTs {
		goto uY
	}
	aTu = m.G30
	aTv = m.Env.PyDict_SetItem(m, cS, WN, aTu)
	a = m.M
	WO = aTv
uZ:
	xp = 0
	if xp <= WO {
		goto u0
	}
	y5 = 576
	y6 = xp
	goto aM
uY:
	aTw = m.G30
	aTx = m.Env.PyObject_SetItem(m, cS, WN, aTw)
	a = m.M
	WO = aTx
	goto uZ
u0:
	aTy = m.G1
	aTz = *(*int32)(unsafe.Add(a, uint32(aTy)+uint32(_consts[268])))
	hZ = Fn7962(m, eP, aTz, dD, cS)
	a = m.M
	if hZ == 0 {
		y5 = 573
		y6 = xp
		goto aM
	}
	aTA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hZ)
	a = m.M
	WP = 0
	WQ = m.G1
	aTB = *(*int32)(unsafe.Add(a, uint32(WQ)+uint32(_consts[1])))
	aTC = *(*int32)(unsafe.Add(a, uint32(WQ)+uint32(_consts[268])))
	aTD = m.Env.PyDict_SetItem(m, aTB, aTC, hZ)
	a = m.M
	if !(WP <= aTD) {
		bb = 573
		bc = hZ
		bd = eP
		be = 0
		bf = cS
		bg = WP
		bh = dD
		goto i
	}
	WR = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < WR {
		goto il
	}
	WS = WR + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = WS
	if WS != 0 {
		goto il
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
il:
	WT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < WT {
		goto im
	}
	WU = WT + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = WU
	if WU != 0 {
		goto im
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
im:
	WV = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < WV {
		goto in
	}
	WW = WV + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = WW
	if WW != 0 {
		goto in
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
in:
	WX = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < WX {
		goto io
	}
	WY = WX + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = WY
	if WY != 0 {
		goto io
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
io:
	aTE = m.G1
	aTF = *(*int32)(unsafe.Add(a, uint32(aTE)+uint32(_consts[118])))
	mj = Fn7955(m, aTF)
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
		WZ = 0
		atI = WZ
		atJ = mj
		atK = WZ
		goto dr
	}
	W0 = *(*int32)(unsafe.Add(a, uint32(mj)))
	if 1073741823 < W0 {
		goto ip
	}
	W1 = W0 + -1
	*(*int32)(unsafe.Add(a, uint32(mj))) = W1
	if W1 != 0 {
		goto ip
	}
	m.Env.X_Py_Dealloc(m, mj)
	a = m.M
ip:
	W2 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < W2 {
		goto u1
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = W2 + 1
u1:
	cf = Fn7959(m, bC)
	a = m.M
	if cf == 0 {
		atI = bC
		atJ = bC
		atK = 0
		goto dr
	}
	W3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < W3 {
		goto iq
	}
	W4 = W3 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = W4
	if W4 != 0 {
		goto iq
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
iq:
	dE = Fn7960(m, cf)
	a = m.M
	if dE == 0 {
		ds = 579
		dt = bC
		du = 0
		dv = cf
		goto o
	}
	W5 = 0
	W6 = m.G1
	W7 = *(*int32)(unsafe.Add(a, uint32(W6)+uint32(_consts[270])))
	aTG = *(*int32)(unsafe.Add(a, uint32(W6)+uint32(_consts[57])))
	ak = Fn7961(m, dE, cf, W7, W7, aTG, W5)
	a = m.M
	if ak == 0 {
		kf = 579
		kg = bC
		kh = dE
		ki = cf
		kj = W5
		goto N
	}
	if cf == bC {
		goto u2
	}
	W8 = 0
	aTH = m.G1
	aTI = m.Env.PyDict_SetItemString(m, ak, aTH+83216, bC)
	a = m.M
	if !(W8 <= aTI) {
		uW = 579
		uX = bC
		uY = W8
		goto ao
	}
u2:
	W9 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < W9 {
		goto ir
	}
	Xa = W9 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = Xa
	if Xa != 0 {
		goto ir
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ir:
	Xb = 0
	xq = 579
	d5 = m.Env.PyList_New(m, Xb)
	a = m.M
	if d5 == 0 {
		y7 = xq
		y8 = ak
		y9 = 0
		za = dE
		zb = Xb
		zc = cf
		goto aL
	}
	aTJ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aTK = m.G9
	Xc = m.G1
	Xd = *(*int32)(unsafe.Add(a, uint32(Xc)+uint32(_consts[271])))
	Xe = *(*int32)(unsafe.Add(a, uint32(Xc)+uint32(_consts[69])))
	if aTJ != aTK {
		goto u3
	}
	aTL = m.Env.PyDict_SetItem(m, ak, Xe, Xd)
	a = m.M
	Xf = aTL
u4:
	Xg = 0
	if Xg <= Xf {
		goto u5
	}
	uW = 581
	uX = d5
	uY = Xg
	goto ao
u3:
	aTM = m.Env.PyObject_SetItem(m, ak, Xe, Xd)
	a = m.M
	Xf = aTM
	goto u4
u5:
	aTN = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aTO = m.G9
	aTP = m.G1
	Xh = *(*int32)(unsafe.Add(a, uint32(aTP)+uint32(_consts[71])))
	if aTN != aTO {
		goto u6
	}
	aTQ = m.G30
	aTR = m.Env.PyDict_SetItem(m, ak, Xh, aTQ)
	a = m.M
	Xi = aTR
u7:
	Xj = 0
	if Xj <= Xi {
		goto u8
	}
	uW = 582
	uX = d5
	uY = Xj
	goto ao
u6:
	aTS = m.G30
	aTT = m.Env.PyObject_SetItem(m, ak, Xh, aTS)
	a = m.M
	Xi = aTT
	goto u7
u8:
	xr = 0
	oR = m.G1
	aTU = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[272])))
	aTV = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[57])))
	aTW = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[1])))
	aTX = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[273])))
	mk = Fn7957(m, oR+739408, xr, aTU, aTV, aTW, aTX)
	a = m.M
	if mk == xr {
		atF = xr
		goto dt
	}
	aTY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mk
	Xk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Xk
	aTZ = m.G1
	aT0 = *(*int32)(unsafe.Add(a, uint32(aTZ)+uint32(_consts[83])))
	h0 = Fn7958(m, aT0, b+100, -2147483647)
	a = m.M
	Xl = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < Xl {
		goto is
	}
	Xm = Xl + -1
	*(*int32)(unsafe.Add(a, uint32(mk))) = Xm
	if Xm != 0 {
		goto is
	}
	m.Env.X_Py_Dealloc(m, mk)
	a = m.M
is:
	if h0 == 0 {
		atF = Xk
		goto dt
	}
	aT1 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aT2 = m.G9
	aT3 = m.G1
	Xn = *(*int32)(unsafe.Add(a, uint32(aT3)+uint32(_consts[177])))
	if aT1 != aT2 {
		goto u9
	}
	aT4 = m.Env.PyDict_SetItem(m, ak, Xn, h0)
	a = m.M
	Xo = aT4
va:
	if 0 <= Xo {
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
	aT5 = m.Env.PyObject_SetItem(m, ak, Xn, h0)
	a = m.M
	Xo = aT5
	goto va
vb:
	Xp = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < Xp {
		goto it
	}
	Xq = Xp + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = Xq
	if Xq != 0 {
		goto it
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
it:
	xt = 0
	oS = m.G1
	aT6 = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[274])))
	aT7 = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[57])))
	aT8 = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[1])))
	aT9 = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[275])))
	h1 = Fn7957(m, oS+739424, xt, aT6, aT7, aT8, aT9)
	a = m.M
	if h1 == xt {
		atE = xt
		goto du
	}
	aUa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h1)
	a = m.M
	aUb = m.Env.PyList_Append(m, d5, h1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h1
	Xr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Xr
	aUc = m.G1
	aUd = *(*int32)(unsafe.Add(a, uint32(aUc)+uint32(_consts[83])))
	h2 = Fn7958(m, aUd, b+100, -2147483647)
	a = m.M
	Xs = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < Xs {
		goto iu
	}
	Xt = Xs + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = Xt
	if Xt != 0 {
		goto iu
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
iu:
	if h2 == 0 {
		atE = Xr
		goto du
	}
	aUe = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aUf = m.G9
	aUg = m.G1
	Xu = *(*int32)(unsafe.Add(a, uint32(aUg)+uint32(_consts[84])))
	if aUe != aUf {
		goto vc
	}
	aUh = m.Env.PyDict_SetItem(m, ak, Xu, h2)
	a = m.M
	Xv = aUh
vd:
	if 0 <= Xv {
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
	aUi = m.Env.PyObject_SetItem(m, ak, Xu, h2)
	a = m.M
	Xv = aUi
	goto vd
ve:
	Xw = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < Xw {
		goto iv
	}
	Xx = Xw + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = Xx
	if Xx != 0 {
		goto iv
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
iv:
	aUj = m.G1
	aUk = *(*int32)(unsafe.Add(a, uint32(aUj)+uint32(_consts[270])))
	fz = Fn7962(m, dE, aUk, cf, ak)
	a = m.M
	if fz == 0 {
		uW = xq
		uX = d5
		uY = 0
		goto ao
	}
	aUl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fz)
	a = m.M
	Fn7963(m, d5, fz)
	a = m.M
	Xy = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < Xy {
		goto iw
	}
	Xz = Xy + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = Xz
	if Xz != 0 {
		goto iw
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
iw:
	XA = m.G1
	aUm = *(*int32)(unsafe.Add(a, uint32(XA)+uint32(_consts[1])))
	aUn = *(*int32)(unsafe.Add(a, uint32(XA)+uint32(_consts[270])))
	aUo = m.Env.PyDict_SetItem(m, aUm, aUn, fz)
	a = m.M
	if !(0 <= aUo) {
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
	XB = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < XB {
		goto ix
	}
	XC = XB + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = XC
	if XC != 0 {
		goto ix
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
ix:
	XD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < XD {
		goto iy
	}
	XE = XD + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = XE
	if XE != 0 {
		goto iy
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
iy:
	XF = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < XF {
		goto iz
	}
	XG = XF + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = XG
	if XG != 0 {
		goto iz
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
iz:
	XH = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < XH {
		goto iA
	}
	XI = XH + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = XI
	if XI != 0 {
		goto iA
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
iA:
	aUp = m.G1
	aUq = *(*int32)(unsafe.Add(a, uint32(aUp)+uint32(_consts[68])))
	ml = Fn7955(m, aUq)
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
	XJ = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 1073741823 < XJ {
		goto iB
	}
	XK = XJ + -1
	*(*int32)(unsafe.Add(a, uint32(ml))) = XK
	if XK != 0 {
		goto iB
	}
	m.Env.X_Py_Dealloc(m, ml)
	a = m.M
iB:
	XL = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < XL {
		goto vf
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = XL + 1
vf:
	ch = Fn7959(m, cg)
	a = m.M
	if ch == 0 {
		atQ = 627
		zd = cg
		goto dm
	}
	XM = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < XM {
		goto iC
	}
	XN = XM + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = XN
	if XN != 0 {
		goto iC
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
iC:
	oT = 627
	dF = Fn7960(m, ch)
	a = m.M
	if dF == 0 {
		y0 = oT
		y1 = ch
		y2 = cg
		goto aN
	}
	XO = m.G1
	XP = *(*int32)(unsafe.Add(a, uint32(XO)+uint32(_consts[276])))
	aUr = *(*int32)(unsafe.Add(a, uint32(XO)+uint32(_consts[57])))
	al = Fn7961(m, dF, ch, XP, XP, aUr, 0)
	a = m.M
	if al == 0 {
		XQ = 0
		ze = oT
		zf = ch
		zg = XQ
		zh = XQ
		zi = cg
		zj = dF
		goto aK
	}
	if ch == cg {
		goto vg
	}
	aUs = m.G1
	aUt = m.Env.PyDict_SetItemString(m, al, aUs+83216, cg)
	a = m.M
	if !(0 <= aUt) {
		y7 = oT
		y8 = ch
		y9 = 0
		za = cg
		zb = al
		zc = dF
		goto aL
	}
vg:
	XR = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < XR {
		goto iD
	}
	XS = XR + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = XS
	if XS != 0 {
		goto iD
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
iD:
	aUu = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aUv = m.G9
	XT = m.G1
	XU = *(*int32)(unsafe.Add(a, uint32(XT)+uint32(_consts[277])))
	XV = *(*int32)(unsafe.Add(a, uint32(XT)+uint32(_consts[69])))
	if aUu != aUv {
		goto vh
	}
	aUw = m.Env.PyDict_SetItem(m, al, XV, XU)
	a = m.M
	XW = aUw
vi:
	XX = 0
	if XX <= XW {
		goto vj
	}
	yY = 629
	yZ = XX
	goto aO
vh:
	aUx = m.Env.PyObject_SetItem(m, al, XV, XU)
	a = m.M
	XW = aUx
	goto vi
vj:
	aUy = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aUz = m.G9
	aUA = m.G1
	XY = *(*int32)(unsafe.Add(a, uint32(aUA)+uint32(_consts[91])))
	if aUy != aUz {
		goto vk
	}
	aUB = m.G30
	aUC = m.Env.PyDict_SetItem(m, al, XY, aUB)
	a = m.M
	XZ = aUC
vl:
	X0 = 0
	if X0 <= XZ {
		goto vm
	}
	yY = 630
	yZ = X0
	goto aO
vk:
	aUD = m.G30
	aUE = m.Env.PyObject_SetItem(m, al, XY, aUD)
	a = m.M
	XZ = aUE
	goto vl
vm:
	xw = 0
	oU = m.G1
	aUF = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[278])))
	aUG = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[57])))
	aUH = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[1])))
	aUI = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[279])))
	mm = Fn7957(m, oU+739440, xw, aUF, aUG, aUH, aUI)
	a = m.M
	if mm == xw {
		atA = xw
		goto dw
	}
	aUJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mm
	X1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X1
	aUK = m.G1
	aUL = *(*int32)(unsafe.Add(a, uint32(aUK)+uint32(_consts[83])))
	h3 = Fn7958(m, aUL, b+100, -2147483647)
	a = m.M
	X2 = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < X2 {
		goto iE
	}
	X3 = X2 + -1
	*(*int32)(unsafe.Add(a, uint32(mm))) = X3
	if X3 != 0 {
		goto iE
	}
	m.Env.X_Py_Dealloc(m, mm)
	a = m.M
iE:
	if h3 == 0 {
		atA = X1
		goto dw
	}
	aUM = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aUN = m.G9
	aUO = m.G1
	X4 = *(*int32)(unsafe.Add(a, uint32(aUO)+uint32(_consts[84])))
	if aUM != aUN {
		goto vn
	}
	aUP = m.Env.PyDict_SetItem(m, al, X4, h3)
	a = m.M
	X5 = aUP
vo:
	if 0 <= X5 {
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
	aUQ = m.Env.PyObject_SetItem(m, al, X4, h3)
	a = m.M
	X5 = aUQ
	goto vo
vp:
	X6 = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < X6 {
		goto iF
	}
	X7 = X6 + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = X7
	if X7 != 0 {
		goto iF
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
iF:
	xx = 0
	oV = m.G1
	aUR = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[280])))
	aUS = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[57])))
	aUT = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[1])))
	aUU = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[281])))
	mn = Fn7957(m, oV+739456, xx, aUR, aUS, aUT, aUU)
	a = m.M
	if mn == xx {
		atz = xx
		goto dx
	}
	aUV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mn
	X8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X8
	aUW = m.G1
	aUX = *(*int32)(unsafe.Add(a, uint32(aUW)+uint32(_consts[83])))
	h4 = Fn7958(m, aUX, b+100, -2147483647)
	a = m.M
	X9 = *(*int32)(unsafe.Add(a, uint32(mn)))
	if 1073741823 < X9 {
		goto iG
	}
	Ya = X9 + -1
	*(*int32)(unsafe.Add(a, uint32(mn))) = Ya
	if Ya != 0 {
		goto iG
	}
	m.Env.X_Py_Dealloc(m, mn)
	a = m.M
iG:
	if h4 == 0 {
		atz = X8
		goto dx
	}
	aUY = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aUZ = m.G9
	aU0 = m.G1
	Yb = *(*int32)(unsafe.Add(a, uint32(aU0)+uint32(_consts[208])))
	if aUY != aUZ {
		goto vq
	}
	aU1 = m.Env.PyDict_SetItem(m, al, Yb, h4)
	a = m.M
	Yc = aU1
vr:
	if 0 <= Yc {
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
	aU2 = m.Env.PyObject_SetItem(m, al, Yb, h4)
	a = m.M
	Yc = aU2
	goto vr
vs:
	Yd = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < Yd {
		goto iH
	}
	Ye = Yd + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = Ye
	if Ye != 0 {
		goto iH
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
iH:
	aU3 = m.G1
	aU4 = *(*int32)(unsafe.Add(a, uint32(aU3)+uint32(_consts[276])))
	h5 = Fn7962(m, dF, aU4, ch, al)
	a = m.M
	if h5 == 0 {
		yY = oT
		yZ = 0
		goto aO
	}
	aU5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h5)
	a = m.M
	Yf = m.G1
	aU6 = *(*int32)(unsafe.Add(a, uint32(Yf)+uint32(_consts[1])))
	aU7 = *(*int32)(unsafe.Add(a, uint32(Yf)+uint32(_consts[276])))
	aU8 = m.Env.PyDict_SetItem(m, aU6, aU7, h5)
	a = m.M
	if !(0 <= aU8) {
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
	Yg = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < Yg {
		goto iI
	}
	Yh = Yg + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = Yh
	if Yh != 0 {
		goto iI
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
iI:
	Yi = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < Yi {
		goto iJ
	}
	Yj = Yi + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = Yj
	if Yj != 0 {
		goto iJ
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
iJ:
	Yk = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < Yk {
		goto iK
	}
	Yl = Yk + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = Yl
	if Yl != 0 {
		goto iK
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
iK:
	Ym = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < Ym {
		goto iL
	}
	Yn = Ym + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = Yn
	if Yn != 0 {
		goto iL
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
iL:
	aU9 = m.G1
	aVa = *(*int32)(unsafe.Add(a, uint32(aU9)+uint32(_consts[68])))
	mo = Fn7955(m, aVa)
	a = m.M
	if mo == 0 {
		c = 1
		d = 663
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mo
	Yo = 0
	bD = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if bD == 0 {
		jU = 663
		jV = mo
		jW = Yo
		goto K
	}
	Yp = *(*int32)(unsafe.Add(a, uint32(mo)))
	if 1073741823 < Yp {
		goto iM
	}
	Yq = Yp + -1
	*(*int32)(unsafe.Add(a, uint32(mo))) = Yq
	if Yq != 0 {
		goto iM
	}
	m.Env.X_Py_Dealloc(m, mo)
	a = m.M
iM:
	Yr = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < Yr {
		goto vt
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = Yr + 1
vt:
	bE = Fn7959(m, bD)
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
		n = Yo
		goto b
	}
	Ys = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < Ys {
		goto iN
	}
	Yt = Ys + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = Yt
	if Yt != 0 {
		goto iN
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
iN:
	da = Fn7960(m, bE)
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
	Yu = m.G1
	Yv = *(*int32)(unsafe.Add(a, uint32(Yu)+uint32(_consts[282])))
	aVb = *(*int32)(unsafe.Add(a, uint32(Yu)+uint32(_consts[57])))
	ai = Fn7961(m, da, bE, Yv, Yv, aVb, 0)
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
	asx = 0
	eI = yp
	eJ = yq
	eK = asx
	eL = yr
	eM = ys
	eN = yt
	eO = asx
	goto v
aU:
	asz = m.G1
	bhS = *(*int32)(unsafe.Add(a, uint32(yA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = asz + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bhS
	bhT = m.G10
	bhU = *(*int32)(unsafe.Add(a, uint32(bhT)))
	bhV = m.Env.PyErr_Format(m, bhU, asz+24481, b+32)
	a = m.M
	asA = yx
	asB = yy
	asC = yz
	asD = yB
	goto cI
iP:
	c = 1
	d = 1016
	goto a
aV:
	asy = 0
	kk = alL
	kl = yu
	km = eU
	kn = 0
	fj = m3
	ko = yv
	kp = yw
	kq = asy
	kr = asy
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
	aVc = m.G1
	aVd = m.Env.PyDict_SetItemString(m, ai, aVc+83216, bD)
	a = m.M
	if !(0 <= aVd) {
		Yw = 0
		y = oY
		z = da
		A = Yw
		B = Yw
		C = bE
		D = bD
		E = ai
		goto d
	}
vv:
	Yx = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < Yx {
		goto iS
	}
	Yy = Yx + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = Yy
	if Yy != 0 {
		goto iS
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
iS:
	Yz = 0
	eQ = m.Env.PyList_New(m, Yz)
	a = m.M
	if eQ == Yz {
		dj = oY
		dk = da
		dl = bE
		dm = ai
		goto q
	}
	aVe = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aVf = m.G9
	YA = m.G1
	YB = *(*int32)(unsafe.Add(a, uint32(YA)+uint32(_consts[283])))
	YC = *(*int32)(unsafe.Add(a, uint32(YA)+uint32(_consts[69])))
	if aVe != aVf {
		goto vw
	}
	aVg = m.Env.PyDict_SetItem(m, ai, YC, YB)
	a = m.M
	YD = aVg
vx:
	YE = 0
	if YE <= YD {
		goto vy
	}
	yV = 665
	yW = YE
	goto aP
vw:
	aVh = m.Env.PyObject_SetItem(m, ai, YC, YB)
	a = m.M
	YD = aVh
	goto vx
vy:
	aVi = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aVj = m.G9
	aVk = m.G1
	YF = *(*int32)(unsafe.Add(a, uint32(aVk)+uint32(_consts[91])))
	if aVi != aVj {
		goto vz
	}
	aVl = m.G30
	aVm = m.Env.PyDict_SetItem(m, ai, YF, aVl)
	a = m.M
	YG = aVm
vA:
	YH = 0
	if YH <= YG {
		goto vB
	}
	yV = 666
	yW = YH
	goto aP
vz:
	aVn = m.G30
	aVo = m.Env.PyObject_SetItem(m, ai, YF, aVn)
	a = m.M
	YG = aVo
	goto vA
vB:
	oZ = m.G1
	YI = 0
	aVp = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[284])))
	aVq = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[57])))
	aVr = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[1])))
	aVs = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[285])))
	h6 = Fn7957(m, oZ+739472, YI, aVp, aVq, aVr, aVs)
	a = m.M
	if h6 == YI {
		goto dz
	}
	aVt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h6)
	a = m.M
	aVu = m.Env.PyList_Append(m, eQ, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h6
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aVv = m.G1
	aVw = *(*int32)(unsafe.Add(a, uint32(aVv)+uint32(_consts[83])))
	h7 = Fn7958(m, aVw, b+100, -2147483647)
	a = m.M
	YJ = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < YJ {
		goto iT
	}
	YK = YJ + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = YK
	if YK != 0 {
		goto iT
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
iT:
	if h7 == 0 {
		goto dz
	}
	aVx = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aVy = m.G9
	aVz = m.G1
	YL = *(*int32)(unsafe.Add(a, uint32(aVz)+uint32(_consts[211])))
	if aVx != aVy {
		goto vC
	}
	aVA = m.Env.PyDict_SetItem(m, ai, YL, h7)
	a = m.M
	YM = aVA
vD:
	if 0 <= YM {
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
	aVB = m.Env.PyObject_SetItem(m, ai, YL, h7)
	a = m.M
	YM = aVB
	goto vD
vE:
	YN = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < YN {
		goto iU
	}
	YO = YN + -1
	*(*int32)(unsafe.Add(a, uint32(h7))) = YO
	if YO != 0 {
		goto iU
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
iU:
	o0 = m.G1
	YP = 0
	aVC = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[286])))
	aVD = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[57])))
	aVE = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[1])))
	aVF = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[287])))
	mp = Fn7957(m, o0+739488, YP, aVC, aVD, aVE, aVF)
	a = m.M
	if mp == YP {
		goto dA
	}
	aVG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mp
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aVH = m.G1
	aVI = *(*int32)(unsafe.Add(a, uint32(aVH)+uint32(_consts[83])))
	h8 = Fn7958(m, aVI, b+100, -2147483647)
	a = m.M
	YQ = *(*int32)(unsafe.Add(a, uint32(mp)))
	if 1073741823 < YQ {
		goto iV
	}
	YR = YQ + -1
	*(*int32)(unsafe.Add(a, uint32(mp))) = YR
	if YR != 0 {
		goto iV
	}
	m.Env.X_Py_Dealloc(m, mp)
	a = m.M
iV:
	if h8 == 0 {
		goto dA
	}
	aVJ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aVK = m.G9
	aVL = m.G1
	YS = *(*int32)(unsafe.Add(a, uint32(aVL)+uint32(_consts[288])))
	if aVJ != aVK {
		goto vF
	}
	aVM = m.Env.PyDict_SetItem(m, ai, YS, h8)
	a = m.M
	YT = aVM
vG:
	if 0 <= YT {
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
	aVN = m.Env.PyObject_SetItem(m, ai, YS, h8)
	a = m.M
	YT = aVN
	goto vG
vH:
	YU = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < YU {
		goto iW
	}
	YV = YU + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = YV
	if YV != 0 {
		goto iW
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
iW:
	aVO = m.G1
	aVP = *(*int32)(unsafe.Add(a, uint32(aVO)+uint32(_consts[282])))
	fA = Fn7962(m, da, aVP, bE, ai)
	a = m.M
	if fA == 0 {
		yV = oY
		yW = 0
		goto aP
	}
	aVQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fA)
	a = m.M
	Fn7963(m, eQ, fA)
	a = m.M
	YW = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < YW {
		goto iX
	}
	YX = YW + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = YX
	if YX != 0 {
		goto iX
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
iX:
	YY = m.G1
	aVR = *(*int32)(unsafe.Add(a, uint32(YY)+uint32(_consts[1])))
	aVS = *(*int32)(unsafe.Add(a, uint32(YY)+uint32(_consts[282])))
	aVT = m.Env.PyDict_SetItem(m, aVR, aVS, fA)
	a = m.M
	if !(0 <= aVT) {
		YZ = 0
		y = oY
		z = da
		A = fA
		B = YZ
		C = bE
		D = YZ
		E = ai
		goto d
	}
	Y0 = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < Y0 {
		goto iY
	}
	Y1 = Y0 + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = Y1
	if Y1 != 0 {
		goto iY
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
iY:
	Y2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < Y2 {
		goto iZ
	}
	Y3 = Y2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = Y3
	if Y3 != 0 {
		goto iZ
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
iZ:
	Y4 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < Y4 {
		goto i0
	}
	Y5 = Y4 + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = Y5
	if Y5 != 0 {
		goto i0
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
i0:
	Y6 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < Y6 {
		goto i1
	}
	Y7 = Y6 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = Y7
	if Y7 != 0 {
		goto i1
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
i1:
	aVU = m.G1
	aVV = *(*int32)(unsafe.Add(a, uint32(aVU)+uint32(_consts[68])))
	mq = Fn7955(m, aVV)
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
	Y8 = *(*int32)(unsafe.Add(a, uint32(mq)))
	if 1073741823 < Y8 {
		goto i2
	}
	Y9 = Y8 + -1
	*(*int32)(unsafe.Add(a, uint32(mq))) = Y9
	if Y9 != 0 {
		goto i2
	}
	m.Env.X_Py_Dealloc(m, mq)
	a = m.M
i2:
	Za = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < Za {
		goto vI
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = Za + 1
vI:
	tc = 679
	cj = Fn7959(m, ci)
	a = m.M
	if cj == 0 {
		yU = tc
		uV = ci
		goto aQ
	}
	Zb = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < Zb {
		goto i3
	}
	Zc = Zb + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = Zc
	if Zc != 0 {
		goto i3
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
i3:
	dG = Fn7960(m, cj)
	a = m.M
	if dG == 0 {
		yR = tc
		yS = ci
		yT = cj
		goto aR
	}
	Zd = m.G1
	Ze = *(*int32)(unsafe.Add(a, uint32(Zd)+uint32(_consts[289])))
	aVW = *(*int32)(unsafe.Add(a, uint32(Zd)+uint32(_consts[57])))
	Zf = 0
	aC = Fn7961(m, dG, cj, Ze, Ze, aVW, Zf)
	a = m.M
	if aC == Zf {
		dj = tc
		dk = ci
		dl = dG
		dm = cj
		goto q
	}
	if cj == ci {
		goto vJ
	}
	aVX = m.G1
	aVY = m.Env.PyDict_SetItemString(m, aC, aVX+83216, ci)
	a = m.M
	if aVY < 0 {
		eD = tc
		eE = ci
		eF = aC
		eG = dG
		eH = cj
		goto w
	}
vJ:
	Zg = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < Zg {
		goto i4
	}
	Zh = Zg + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = Zh
	if Zh != 0 {
		goto i4
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
i4:
	aVZ = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aV0 = m.G9
	Zi = m.G1
	Zj = *(*int32)(unsafe.Add(a, uint32(Zi)+uint32(_consts[290])))
	Zk = *(*int32)(unsafe.Add(a, uint32(Zi)+uint32(_consts[69])))
	if aVZ != aV0 {
		goto vK
	}
	aV1 = m.Env.PyDict_SetItem(m, aC, Zk, Zj)
	a = m.M
	Zl = aV1
vL:
	Zm = 0
	if Zm <= Zl {
		goto vM
	}
	bR = 681
	bS = aC
	bT = dG
	bU = Zm
	bV = cj
	goto j
vK:
	aV2 = m.Env.PyObject_SetItem(m, aC, Zk, Zj)
	a = m.M
	Zl = aV2
	goto vL
vM:
	aV3 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aV4 = m.G9
	aV5 = m.G1
	Zn = *(*int32)(unsafe.Add(a, uint32(aV5)+uint32(_consts[291])))
	if aV3 != aV4 {
		goto vN
	}
	aV6 = m.G5
	aV7 = m.Env.PyDict_SetItem(m, aC, Zn, aV6)
	a = m.M
	Zo = aV7
vO:
	Zp = 0
	if Zp <= Zo {
		goto vP
	}
	bR = 682
	bS = aC
	bT = dG
	bU = Zp
	bV = cj
	goto j
vN:
	aV8 = m.G5
	aV9 = m.Env.PyObject_SetItem(m, aC, Zn, aV8)
	a = m.M
	Zo = aV9
	goto vO
vP:
	aWa = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aWb = m.G9
	aWc = m.G1
	Zq = *(*int32)(unsafe.Add(a, uint32(aWc)+uint32(_consts[292])))
	if aWa != aWb {
		goto vQ
	}
	aWd = m.G5
	aWe = m.Env.PyDict_SetItem(m, aC, Zq, aWd)
	a = m.M
	Zr = aWe
vR:
	xy = 0
	if xy <= Zr {
		goto vS
	}
	bR = 683
	bS = aC
	bT = dG
	bU = xy
	bV = cj
	goto j
vQ:
	aWf = m.G5
	aWg = m.Env.PyObject_SetItem(m, aC, Zq, aWf)
	a = m.M
	Zr = aWg
	goto vR
vS:
	aWh = m.G1
	aWi = *(*int32)(unsafe.Add(a, uint32(aWh)+uint32(_consts[289])))
	h9 = Fn7962(m, dG, aWi, cj, aC)
	a = m.M
	if h9 == 0 {
		bR = 679
		bS = aC
		bT = dG
		bU = xy
		bV = cj
		goto j
	}
	aWj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h9)
	a = m.M
	Zs = 0
	Zt = m.G1
	aWk = *(*int32)(unsafe.Add(a, uint32(Zt)+uint32(_consts[1])))
	aWl = *(*int32)(unsafe.Add(a, uint32(Zt)+uint32(_consts[289])))
	aWm = m.Env.PyDict_SetItem(m, aWk, aWl, h9)
	a = m.M
	if !(Zs <= aWm) {
		ne = 679
		nf = h9
		ng = aC
		nh = dG
		ni = Zs
		nj = cj
		goto Q
	}
	Zu = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < Zu {
		goto i5
	}
	Zv = Zu + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = Zv
	if Zv != 0 {
		goto i5
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
i5:
	Zw = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < Zw {
		goto i6
	}
	Zx = Zw + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = Zx
	if Zx != 0 {
		goto i6
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
i6:
	Zy = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < Zy {
		goto i7
	}
	Zz = Zy + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = Zz
	if Zz != 0 {
		goto i7
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
i7:
	ZA = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ZA {
		goto i8
	}
	ZB = ZA + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ZB
	if ZB != 0 {
		goto i8
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
i8:
	aWn = m.G1
	aWo = *(*int32)(unsafe.Add(a, uint32(aWn)+uint32(_consts[68])))
	mr = Fn7955(m, aWo)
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
	ZC = *(*int32)(unsafe.Add(a, uint32(mr)))
	if 1073741823 < ZC {
		goto i9
	}
	ZD = ZC + -1
	*(*int32)(unsafe.Add(a, uint32(mr))) = ZD
	if ZD != 0 {
		goto i9
	}
	m.Env.X_Py_Dealloc(m, mr)
	a = m.M
i9:
	ZE = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ZE {
		goto vT
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ZE + 1
vT:
	xz = 686
	aD = Fn7959(m, ck)
	a = m.M
	if aD == 0 {
		uU = xz
		qO = ck
		goto ap
	}
	ZF = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ZF {
		goto ja
	}
	ZG = ZF + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ZG
	if ZG != 0 {
		goto ja
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ja:
	a6 = Fn7960(m, aD)
	a = m.M
	if a6 == 0 {
		qW = xz
		qX = aD
		qY = ck
		goto aa
	}
	ZH = m.G1
	ZI = *(*int32)(unsafe.Add(a, uint32(ZH)+uint32(_consts[293])))
	aWp = *(*int32)(unsafe.Add(a, uint32(ZH)+uint32(_consts[57])))
	ZJ = 0
	I = Fn7961(m, a6, aD, ZI, ZI, aWp, ZJ)
	a = m.M
	if I == ZJ {
		fc = xz
		fd = aD
		fe = ck
		ff = a6
		goto B
	}
	if aD == ck {
		goto vU
	}
	ZK = 0
	aWq = m.G1
	aWr = m.Env.PyDict_SetItemString(m, I, aWq+83216, ck)
	a = m.M
	if !(ZK <= aWr) {
		ne = 686
		nf = I
		ng = aD
		nh = ck
		ni = ZK
		nj = a6
		goto Q
	}
vU:
	ZL = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ZL {
		goto jb
	}
	ZM = ZL + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ZM
	if ZM != 0 {
		goto jb
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
jb:
	aWs = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aWt = m.G9
	ZN = m.G1
	ZO = *(*int32)(unsafe.Add(a, uint32(ZN)+uint32(_consts[294])))
	ZP = *(*int32)(unsafe.Add(a, uint32(ZN)+uint32(_consts[69])))
	if aWs != aWt {
		goto vV
	}
	aWu = m.Env.PyDict_SetItem(m, I, ZP, ZO)
	a = m.M
	ZQ = aWu
vW:
	ZR = 0
	if ZR <= ZQ {
		goto vX
	}
	eg = 688
	eh = I
	ei = aD
	ej = ZR
	ek = a6
	goto s
vV:
	aWv = m.Env.PyObject_SetItem(m, I, ZP, ZO)
	a = m.M
	ZQ = aWv
	goto vW
vX:
	aWw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aWx = m.G9
	aWy = m.G1
	ZS = *(*int32)(unsafe.Add(a, uint32(aWy)+uint32(_consts[295])))
	if aWw != aWx {
		goto vY
	}
	aWz = m.G30
	aWA = m.Env.PyDict_SetItem(m, I, ZS, aWz)
	a = m.M
	ZT = aWA
vZ:
	ZU = 0
	if ZU <= ZT {
		goto v0
	}
	eg = 689
	eh = I
	ei = aD
	ej = ZU
	ek = a6
	goto s
vY:
	aWB = m.G30
	aWC = m.Env.PyObject_SetItem(m, I, ZS, aWB)
	a = m.M
	ZT = aWC
	goto vZ
v0:
	aWD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aWE = m.G9
	aWF = m.G1
	ZV = *(*int32)(unsafe.Add(a, uint32(aWF)+uint32(_consts[296])))
	if aWD != aWE {
		goto v1
	}
	aWG = m.G30
	aWH = m.Env.PyDict_SetItem(m, I, ZV, aWG)
	a = m.M
	ZW = aWH
v2:
	ZX = 0
	if ZX <= ZW {
		goto v3
	}
	eg = 690
	eh = I
	ei = aD
	ej = ZX
	ek = a6
	goto s
v1:
	aWI = m.G30
	aWJ = m.Env.PyObject_SetItem(m, I, ZV, aWI)
	a = m.M
	ZW = aWJ
	goto v2
v3:
	aWK = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aWL = m.G9
	ZY = m.G1
	ZZ = *(*int32)(unsafe.Add(a, uint32(ZY)+uint32(_consts[297])))
	Z0 = *(*int32)(unsafe.Add(a, uint32(ZY)+uint32(_consts[132])))
	if aWK != aWL {
		goto v4
	}
	aWM = m.Env.PyDict_SetItem(m, I, Z0, ZZ)
	a = m.M
	Z1 = aWM
v5:
	Z2 = 0
	if Z2 <= Z1 {
		goto v6
	}
	eg = 691
	eh = I
	ei = aD
	ej = Z2
	ek = a6
	goto s
v4:
	aWN = m.Env.PyObject_SetItem(m, I, Z0, ZZ)
	a = m.M
	Z1 = aWN
	goto v5
v6:
	xA = 0
	o1 = m.G1
	aWO = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[298])))
	aWP = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[57])))
	aWQ = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[1])))
	aWR = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[299])))
	ms = Fn7957(m, o1+739504, xA, aWO, aWP, aWQ, aWR)
	a = m.M
	if ms == xA {
		ats = xA
		goto dB
	}
	aWS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ms)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ms
	Z3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z3
	aWT = m.G1
	aWU = *(*int32)(unsafe.Add(a, uint32(aWT)+uint32(_consts[83])))
	ia = Fn7958(m, aWU, b+100, -2147483647)
	a = m.M
	Z4 = *(*int32)(unsafe.Add(a, uint32(ms)))
	if 1073741823 < Z4 {
		goto jc
	}
	Z5 = Z4 + -1
	*(*int32)(unsafe.Add(a, uint32(ms))) = Z5
	if Z5 != 0 {
		goto jc
	}
	m.Env.X_Py_Dealloc(m, ms)
	a = m.M
jc:
	if ia == 0 {
		ats = Z3
		goto dB
	}
	aWV = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aWW = m.G9
	aWX = m.G1
	Z6 = *(*int32)(unsafe.Add(a, uint32(aWX)+uint32(_consts[300])))
	if aWV != aWW {
		goto v7
	}
	aWY = m.Env.PyDict_SetItem(m, I, Z6, ia)
	a = m.M
	Z7 = aWY
v8:
	if 0 <= Z7 {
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
	aWZ = m.Env.PyObject_SetItem(m, I, Z6, ia)
	a = m.M
	Z7 = aWZ
	goto v8
v9:
	Z8 = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < Z8 {
		goto jd
	}
	Z9 = Z8 + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = Z9
	if Z9 != 0 {
		goto jd
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
jd:
	xB = 0
	o2 = m.G1
	aW0 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[301])))
	aW1 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[57])))
	aW2 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[1])))
	aW3 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[302])))
	mt = Fn7957(m, o2+739520, xB, aW0, aW1, aW2, aW3)
	a = m.M
	if mt == xB {
		atr = xB
		goto dC
	}
	aW4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mt
	aaa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aaa
	aW5 = m.G1
	aW6 = *(*int32)(unsafe.Add(a, uint32(aW5)+uint32(_consts[83])))
	ib = Fn7958(m, aW6, b+100, -2147483647)
	a = m.M
	aab = *(*int32)(unsafe.Add(a, uint32(mt)))
	if 1073741823 < aab {
		goto je
	}
	aac = aab + -1
	*(*int32)(unsafe.Add(a, uint32(mt))) = aac
	if aac != 0 {
		goto je
	}
	m.Env.X_Py_Dealloc(m, mt)
	a = m.M
je:
	if ib == 0 {
		atr = aaa
		goto dC
	}
	aW7 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aW8 = m.G9
	aW9 = m.G1
	aad = *(*int32)(unsafe.Add(a, uint32(aW9)+uint32(_consts[303])))
	if aW7 != aW8 {
		goto wa
	}
	aXa = m.Env.PyDict_SetItem(m, I, aad, ib)
	a = m.M
	aae = aXa
wb:
	if 0 <= aae {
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
	aXb = m.Env.PyObject_SetItem(m, I, aad, ib)
	a = m.M
	aae = aXb
	goto wb
wc:
	aaf = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < aaf {
		goto jf
	}
	aag = aaf + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = aag
	if aag != 0 {
		goto jf
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
jf:
	aah = 686
	aXc = m.G1
	aXd = *(*int32)(unsafe.Add(a, uint32(aXc)+uint32(_consts[293])))
	ic = Fn7962(m, a6, aXd, aD, I)
	a = m.M
	if ic == 0 {
		atn = aah
		ato = I
		atp = aD
		atq = a6
		goto dD
	}
	aXe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ic)
	a = m.M
	aai = m.G1
	aXf = *(*int32)(unsafe.Add(a, uint32(aai)+uint32(_consts[1])))
	aXg = *(*int32)(unsafe.Add(a, uint32(aai)+uint32(_consts[293])))
	aXh = m.Env.PyDict_SetItem(m, aXf, aXg, ic)
	a = m.M
	if !(0 <= aXh) {
		tf = 0
		f = aah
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
	aaj = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < aaj {
		goto jg
	}
	aak = aaj + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = aak
	if aak != 0 {
		goto jg
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
jg:
	aal = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aal {
		goto jh
	}
	aam = aal + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aam
	if aam != 0 {
		goto jh
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
jh:
	aan = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < aan {
		goto ji
	}
	aao = aan + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = aao
	if aao != 0 {
		goto ji
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ji:
	aap = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aap {
		goto jj
	}
	aaq = aap + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aaq
	if aaq != 0 {
		goto jj
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
jj:
	aXi = m.G1
	aXj = *(*int32)(unsafe.Add(a, uint32(aXi)+uint32(_consts[293])))
	mu = Fn7955(m, aXj)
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
	aar = *(*int32)(unsafe.Add(a, uint32(mu)))
	if 1073741823 < aar {
		goto jk
	}
	aas = aar + -1
	*(*int32)(unsafe.Add(a, uint32(mu))) = aas
	if aas != 0 {
		goto jk
	}
	m.Env.X_Py_Dealloc(m, mu)
	a = m.M
jk:
	aat = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aat {
		goto wd
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = aat + 1
wd:
	db = Fn7959(m, cl)
	a = m.M
	if db == 0 {
		uT = 714
		qL = cl
		goto aq
	}
	aau = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aau {
		goto jl
	}
	aav = aau + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = aav
	if aav != 0 {
		goto jl
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
jl:
	o3 = 714
	ex = Fn7960(m, db)
	a = m.M
	if ex == 0 {
		y0 = o3
		y1 = db
		y2 = cl
		goto aN
	}
	aaw = m.G1
	aax = *(*int32)(unsafe.Add(a, uint32(aaw)+uint32(_consts[304])))
	aXk = *(*int32)(unsafe.Add(a, uint32(aaw)+uint32(_consts[57])))
	aay = 0
	dH = Fn7961(m, ex, db, aax, aax, aXk, aay)
	a = m.M
	if dH == aay {
		uP = o3
		uQ = db
		uR = ex
		uS = cl
		goto ar
	}
	if db == cl {
		goto we
	}
	aXl = m.G1
	aXm = m.Env.PyDict_SetItemString(m, dH, aXl+83216, cl)
	a = m.M
	if aXm < 0 {
		uK = o3
		uL = db
		uM = ex
		uN = cl
		uO = dH
		goto as
	}
we:
	aaz = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aaz {
		goto jm
	}
	aaA = aaz + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = aaA
	if aaA != 0 {
		goto jm
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
jm:
	aXn = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	aXo = m.G9
	aaB = m.G1
	aaC = *(*int32)(unsafe.Add(a, uint32(aaB)+uint32(_consts[305])))
	aaD = *(*int32)(unsafe.Add(a, uint32(aaB)+uint32(_consts[69])))
	if aXn != aXo {
		goto wf
	}
	aXp = m.Env.PyDict_SetItem(m, dH, aaD, aaC)
	a = m.M
	aaE = aXp
wg:
	xC = 0
	if xC <= aaE {
		goto wh
	}
	uF = 716
	uG = db
	uH = ex
	uI = dH
	uJ = xC
	goto at
wf:
	aXq = m.Env.PyObject_SetItem(m, dH, aaD, aaC)
	a = m.M
	aaE = aXq
	goto wg
wh:
	aXr = m.G1
	aXs = *(*int32)(unsafe.Add(a, uint32(aXr)+uint32(_consts[304])))
	id = Fn7962(m, ex, aXs, db, dH)
	a = m.M
	if id == 0 {
		jP = o3
		jQ = db
		jR = ex
		jS = dH
		jT = xC
		goto L
	}
	aXt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, id)
	a = m.M
	aaF = m.G1
	aXu = *(*int32)(unsafe.Add(a, uint32(aaF)+uint32(_consts[1])))
	aXv = *(*int32)(unsafe.Add(a, uint32(aaF)+uint32(_consts[304])))
	aXw = m.Env.PyDict_SetItem(m, aXu, aXv, id)
	a = m.M
	if !(0 <= aXw) {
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
	aaG = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < aaG {
		goto jn
	}
	aaH = aaG + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = aaH
	if aaH != 0 {
		goto jn
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
jn:
	aaI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < aaI {
		goto jo
	}
	aaJ = aaI + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = aaJ
	if aaJ != 0 {
		goto jo
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
jo:
	aaK = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < aaK {
		goto jp
	}
	aaL = aaK + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = aaL
	if aaL != 0 {
		goto jp
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
jp:
	aaM = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aaM {
		goto jq
	}
	aaN = aaM + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = aaN
	if aaN != 0 {
		goto jq
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
jq:
	aXx = m.G1
	aXy = *(*int32)(unsafe.Add(a, uint32(aXx)+uint32(_consts[68])))
	mv = Fn7955(m, aXy)
	a = m.M
	if mv == 0 {
		c = 1
		d = 719
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mv
	aaO = 0
	cm = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if cm == 0 {
		jU = 719
		jV = mv
		jW = aaO
		goto K
	}
	aaP = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 1073741823 < aaP {
		goto jr
	}
	aaQ = aaP + -1
	*(*int32)(unsafe.Add(a, uint32(mv))) = aaQ
	if aaQ != 0 {
		goto jr
	}
	m.Env.X_Py_Dealloc(m, mv)
	a = m.M
jr:
	aaR = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aaR {
		goto wi
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = aaR + 1
wi:
	cn = Fn7959(m, cm)
	a = m.M
	if cn == 0 {
		uD = 719
		qJ = cm
		uE = aaO
		goto au
	}
	aaS = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aaS {
		goto js
	}
	aaT = aaS + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = aaT
	if aaT != 0 {
		goto js
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
js:
	dI = Fn7960(m, cn)
	a = m.M
	if dI == 0 {
		jX = 719
		jY = cm
		jZ = 0
		j0 = cn
		goto J
	}
	th = 719
	aaU = m.G1
	aaV = *(*int32)(unsafe.Add(a, uint32(aaU)+uint32(_consts[306])))
	aXz = *(*int32)(unsafe.Add(a, uint32(aaU)+uint32(_consts[57])))
	aaW = 0
	a7 = Fn7961(m, dI, cn, aaV, aaV, aXz, aaW)
	a = m.M
	if a7 == aaW {
		nl = th
		nm = dI
		nn = cm
		no = cn
		goto P
	}
	if cn == cm {
		goto wj
	}
	aXA = m.G1
	aXB = m.Env.PyDict_SetItemString(m, a7, aXA+83216, cm)
	a = m.M
	if aXB < 0 {
		X = th
		Y = dI
		Z = cm
		aa = cn
		ab = a7
		goto f
	}
wj:
	aaX = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aaX {
		goto jt
	}
	aaY = aaX + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = aaY
	if aaY != 0 {
		goto jt
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
jt:
	aXC = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	aXD = m.G9
	aaZ = m.G1
	aa0 = *(*int32)(unsafe.Add(a, uint32(aaZ)+uint32(_consts[307])))
	aa1 = *(*int32)(unsafe.Add(a, uint32(aaZ)+uint32(_consts[69])))
	if aXC != aXD {
		goto wk
	}
	aXE = m.Env.PyDict_SetItem(m, a7, aa1, aa0)
	a = m.M
	aa2 = aXE
wl:
	aa3 = 0
	if aa3 <= aa2 {
		goto wm
	}
	j6 = 721
	j7 = dI
	j8 = aa3
	j9 = 0
	ka = cn
	kb = a7
	goto H
wk:
	aXF = m.Env.PyObject_SetItem(m, a7, aa1, aa0)
	a = m.M
	aa2 = aXF
	goto wl
wm:
	o4 = m.G1
	aa4 = 0
	aXG = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[308])))
	aXH = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[57])))
	aXI = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[1])))
	aXJ = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[309])))
	mw = Fn7957(m, o4+739536, aa4, aXG, aXH, aXI, aXJ)
	a = m.M
	if mw == aa4 {
		goto dE
	}
	aXK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mw
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aXL = m.G1
	aXM = *(*int32)(unsafe.Add(a, uint32(aXL)+uint32(_consts[83])))
	ie = Fn7958(m, aXM, b+100, -2147483647)
	a = m.M
	aa5 = *(*int32)(unsafe.Add(a, uint32(mw)))
	if 1073741823 < aa5 {
		goto ju
	}
	aa6 = aa5 + -1
	*(*int32)(unsafe.Add(a, uint32(mw))) = aa6
	if aa6 != 0 {
		goto ju
	}
	m.Env.X_Py_Dealloc(m, mw)
	a = m.M
ju:
	if ie == 0 {
		goto dE
	}
	aXN = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	aXO = m.G9
	aXP = m.G1
	aa7 = *(*int32)(unsafe.Add(a, uint32(aXP)+uint32(_consts[144])))
	if aXN != aXO {
		goto wn
	}
	aXQ = m.Env.PyDict_SetItem(m, a7, aa7, ie)
	a = m.M
	aa8 = aXQ
wo:
	if 0 <= aa8 {
		goto wp
	}
	aa9 = 0
	y = 723
	z = dI
	A = ie
	B = aa9
	C = cn
	D = aa9
	E = a7
	goto d
wn:
	aXR = m.Env.PyObject_SetItem(m, a7, aa7, ie)
	a = m.M
	aa8 = aXR
	goto wo
wp:
	aba = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < aba {
		goto jv
	}
	abb = aba + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = abb
	if abb != 0 {
		goto jv
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
jv:
	aXS = m.G1
	aXT = *(*int32)(unsafe.Add(a, uint32(aXS)+uint32(_consts[306])))
	ig = Fn7962(m, dI, aXT, cn, a7)
	a = m.M
	if ig == 0 {
		atd = th
		ate = dI
		atf = cn
		atg = a7
		goto dF
	}
	aXU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ig)
	a = m.M
	abc = m.G1
	aXV = *(*int32)(unsafe.Add(a, uint32(abc)+uint32(_consts[1])))
	aXW = *(*int32)(unsafe.Add(a, uint32(abc)+uint32(_consts[306])))
	aXX = m.Env.PyDict_SetItem(m, aXV, aXW, ig)
	a = m.M
	if !(0 <= aXX) {
		abd = 0
		y = th
		z = dI
		A = ig
		B = abd
		C = cn
		D = abd
		E = a7
		goto d
	}
	abe = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < abe {
		goto jw
	}
	abf = abe + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = abf
	if abf != 0 {
		goto jw
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
jw:
	abg = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < abg {
		goto jx
	}
	abh = abg + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = abh
	if abh != 0 {
		goto jx
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
jx:
	abi = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < abi {
		goto jy
	}
	abj = abi + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = abj
	if abj != 0 {
		goto jy
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
jy:
	abk = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < abk {
		goto jz
	}
	abl = abk + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = abl
	if abl != 0 {
		goto jz
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
jz:
	aXY = m.G1
	aXZ = *(*int32)(unsafe.Add(a, uint32(aXY)+uint32(_consts[68])))
	mx = Fn7955(m, aXZ)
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
	abm = *(*int32)(unsafe.Add(a, uint32(mx)))
	if 1073741823 < abm {
		goto jA
	}
	abn = abm + -1
	*(*int32)(unsafe.Add(a, uint32(mx))) = abn
	if abn != 0 {
		goto jA
	}
	m.Env.X_Py_Dealloc(m, mx)
	a = m.M
jA:
	abo = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < abo {
		goto wq
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = abo + 1
wq:
	ti = 729
	cT = Fn7959(m, co)
	a = m.M
	if cT == 0 {
		yU = ti
		uV = co
		goto aQ
	}
	abp = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < abp {
		goto jB
	}
	abq = abp + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = abq
	if abq != 0 {
		goto jB
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
jB:
	d6 = Fn7960(m, cT)
	a = m.M
	if d6 == 0 {
		yR = ti
		yS = co
		yT = cT
		goto aR
	}
	abr = m.G1
	abs = *(*int32)(unsafe.Add(a, uint32(abr)+uint32(_consts[310])))
	aX0 = *(*int32)(unsafe.Add(a, uint32(abr)+uint32(_consts[57])))
	abt = 0
	bF = Fn7961(m, d6, cT, abs, abs, aX0, abt)
	a = m.M
	if bF == abt {
		dj = ti
		dk = co
		dl = d6
		dm = cT
		goto q
	}
	if cT == co {
		goto wr
	}
	aX1 = m.G1
	aX2 = m.Env.PyDict_SetItemString(m, bF, aX1+83216, co)
	a = m.M
	if aX2 < 0 {
		eD = ti
		eE = co
		eF = bF
		eG = d6
		eH = cT
		goto w
	}
wr:
	abu = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < abu {
		goto jC
	}
	abv = abu + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = abv
	if abv != 0 {
		goto jC
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
jC:
	aX3 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	aX4 = m.G9
	abw = m.G1
	abx = *(*int32)(unsafe.Add(a, uint32(abw)+uint32(_consts[311])))
	aby = *(*int32)(unsafe.Add(a, uint32(abw)+uint32(_consts[69])))
	if aX3 != aX4 {
		goto ws
	}
	aX5 = m.Env.PyDict_SetItem(m, bF, aby, abx)
	a = m.M
	abz = aX5
wt:
	abA = 0
	if abA <= abz {
		goto wu
	}
	bR = 731
	bS = bF
	bT = d6
	bU = abA
	bV = cT
	goto j
ws:
	aX6 = m.Env.PyObject_SetItem(m, bF, aby, abx)
	a = m.M
	abz = aX6
	goto wt
wu:
	aX7 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	aX8 = m.G9
	aX9 = m.G1
	abB = *(*int32)(unsafe.Add(a, uint32(aX9)+uint32(_consts[312])))
	if aX7 != aX8 {
		goto wv
	}
	aYa = m.G5
	aYb = m.Env.PyDict_SetItem(m, bF, abB, aYa)
	a = m.M
	abC = aYb
ww:
	xD = 0
	if xD <= abC {
		goto wx
	}
	bR = 732
	bS = bF
	bT = d6
	bU = xD
	bV = cT
	goto j
wv:
	aYc = m.G5
	aYd = m.Env.PyObject_SetItem(m, bF, abB, aYc)
	a = m.M
	abC = aYd
	goto ww
wx:
	aYe = m.G1
	aYf = *(*int32)(unsafe.Add(a, uint32(aYe)+uint32(_consts[310])))
	ih = Fn7962(m, d6, aYf, cT, bF)
	a = m.M
	if ih == 0 {
		bR = 729
		bS = bF
		bT = d6
		bU = xD
		bV = cT
		goto j
	}
	aYg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ih)
	a = m.M
	abD = 0
	abE = m.G1
	aYh = *(*int32)(unsafe.Add(a, uint32(abE)+uint32(_consts[1])))
	aYi = *(*int32)(unsafe.Add(a, uint32(abE)+uint32(_consts[310])))
	aYj = m.Env.PyDict_SetItem(m, aYh, aYi, ih)
	a = m.M
	if !(abD <= aYj) {
		ne = 729
		nf = ih
		ng = bF
		nh = d6
		ni = abD
		nj = cT
		goto Q
	}
	abF = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < abF {
		goto jD
	}
	abG = abF + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = abG
	if abG != 0 {
		goto jD
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
jD:
	abH = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < abH {
		goto jE
	}
	abI = abH + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = abI
	if abI != 0 {
		goto jE
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
jE:
	abJ = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < abJ {
		goto jF
	}
	abK = abJ + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = abK
	if abK != 0 {
		goto jF
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
jF:
	abL = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < abL {
		goto jG
	}
	abM = abL + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = abM
	if abM != 0 {
		goto jG
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
jG:
	aYk = m.G1
	aYl = *(*int32)(unsafe.Add(a, uint32(aYk)+uint32(_consts[68])))
	my = Fn7955(m, aYl)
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
	abN = *(*int32)(unsafe.Add(a, uint32(my)))
	if 1073741823 < abN {
		goto jH
	}
	abO = abN + -1
	*(*int32)(unsafe.Add(a, uint32(my))) = abO
	if abO != 0 {
		goto jH
	}
	m.Env.X_Py_Dealloc(m, my)
	a = m.M
jH:
	abP = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < abP {
		goto wy
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = abP + 1
wy:
	xE = 735
	cq = Fn7959(m, cp)
	a = m.M
	if cq == 0 {
		uU = xE
		qO = cp
		goto ap
	}
	abQ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < abQ {
		goto jI
	}
	abR = abQ + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = abR
	if abR != 0 {
		goto jI
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
jI:
	dJ = Fn7960(m, cq)
	a = m.M
	if dJ == 0 {
		qW = xE
		qX = cq
		qY = cp
		goto aa
	}
	abS = m.G1
	abT = *(*int32)(unsafe.Add(a, uint32(abS)+uint32(_consts[313])))
	aYm = *(*int32)(unsafe.Add(a, uint32(abS)+uint32(_consts[57])))
	abU = 0
	a8 = Fn7961(m, dJ, cq, abT, abT, aYm, abU)
	a = m.M
	if a8 == abU {
		fc = xE
		fd = cq
		fe = cp
		ff = dJ
		goto B
	}
	if cq == cp {
		goto wz
	}
	abV = 0
	aYn = m.G1
	aYo = m.Env.PyDict_SetItemString(m, a8, aYn+83216, cp)
	a = m.M
	if !(abV <= aYo) {
		ne = 735
		nf = a8
		ng = cq
		nh = cp
		ni = abV
		nj = dJ
		goto Q
	}
wz:
	abW = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < abW {
		goto jJ
	}
	abX = abW + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = abX
	if abX != 0 {
		goto jJ
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
jJ:
	aYp = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	aYq = m.G9
	abY = m.G1
	abZ = *(*int32)(unsafe.Add(a, uint32(abY)+uint32(_consts[84])))
	ab0 = *(*int32)(unsafe.Add(a, uint32(abY)+uint32(_consts[69])))
	if aYp != aYq {
		goto wA
	}
	aYr = m.Env.PyDict_SetItem(m, a8, ab0, abZ)
	a = m.M
	ab1 = aYr
wB:
	ab2 = 0
	if ab2 <= ab1 {
		goto wC
	}
	eg = 737
	eh = a8
	ei = cq
	ej = ab2
	ek = dJ
	goto s
wA:
	aYs = m.Env.PyObject_SetItem(m, a8, ab0, abZ)
	a = m.M
	ab1 = aYs
	goto wB
wC:
	xF = 0
	o5 = m.G1
	aYt = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[314])))
	aYu = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[57])))
	aYv = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[1])))
	aYw = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[315])))
	mz = Fn7957(m, o5+739552, xF, aYt, aYu, aYv, aYw)
	a = m.M
	if mz == xF {
		atc = xF
		goto dG
	}
	aYx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mz
	ab3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab3
	aYy = m.G1
	aYz = *(*int32)(unsafe.Add(a, uint32(aYy)+uint32(_consts[83])))
	ii = Fn7958(m, aYz, b+100, -2147483647)
	a = m.M
	ab4 = *(*int32)(unsafe.Add(a, uint32(mz)))
	if 1073741823 < ab4 {
		goto jK
	}
	ab5 = ab4 + -1
	*(*int32)(unsafe.Add(a, uint32(mz))) = ab5
	if ab5 != 0 {
		goto jK
	}
	m.Env.X_Py_Dealloc(m, mz)
	a = m.M
jK:
	if ii == 0 {
		atc = ab3
		goto dG
	}
	aYA = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	aYB = m.G9
	aYC = m.G1
	ab6 = *(*int32)(unsafe.Add(a, uint32(aYC)+uint32(_consts[144])))
	if aYA != aYB {
		goto wD
	}
	aYD = m.Env.PyDict_SetItem(m, a8, ab6, ii)
	a = m.M
	ab7 = aYD
wE:
	if 0 <= ab7 {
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
	aYE = m.Env.PyObject_SetItem(m, a8, ab6, ii)
	a = m.M
	ab7 = aYE
	goto wE
wF:
	ab8 = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < ab8 {
		goto jL
	}
	ab9 = ab8 + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = ab9
	if ab9 != 0 {
		goto jL
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
jL:
	aca = 735
	aYF = m.G1
	aYG = *(*int32)(unsafe.Add(a, uint32(aYF)+uint32(_consts[313])))
	ij = Fn7962(m, dJ, aYG, cq, a8)
	a = m.M
	if ij == 0 {
		atn = aca
		ato = a8
		atp = cq
		atq = dJ
		goto dD
	}
	aYH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ij)
	a = m.M
	acb = m.G1
	aYI = *(*int32)(unsafe.Add(a, uint32(acb)+uint32(_consts[1])))
	aYJ = *(*int32)(unsafe.Add(a, uint32(acb)+uint32(_consts[313])))
	aYK = m.Env.PyDict_SetItem(m, aYI, aYJ, ij)
	a = m.M
	if !(0 <= aYK) {
		tk = 0
		f = aca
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
	acc = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < acc {
		goto jM
	}
	acd = acc + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = acd
	if acd != 0 {
		goto jM
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
jM:
	ace = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ace {
		goto jN
	}
	acf = ace + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = acf
	if acf != 0 {
		goto jN
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
jN:
	acg = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < acg {
		goto jO
	}
	ach = acg + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ach
	if ach != 0 {
		goto jO
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
jO:
	aci = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aci {
		goto jP
	}
	acj = aci + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = acj
	if acj != 0 {
		goto jP
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
jP:
	aYL = m.G1
	aYM = *(*int32)(unsafe.Add(a, uint32(aYL)+uint32(_consts[68])))
	mA = Fn7955(m, aYM)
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
	ack = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < ack {
		goto jQ
	}
	acl = ack + -1
	*(*int32)(unsafe.Add(a, uint32(mA))) = acl
	if acl != 0 {
		goto jQ
	}
	m.Env.X_Py_Dealloc(m, mA)
	a = m.M
jQ:
	acm = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < acm {
		goto wG
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = acm + 1
wG:
	aP = Fn7959(m, cr)
	a = m.M
	if aP == 0 {
		uT = 750
		qL = cr
		goto aq
	}
	acn = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < acn {
		goto jR
	}
	aco = acn + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = aco
	if aco != 0 {
		goto jR
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
jR:
	o6 = 750
	cs = Fn7960(m, aP)
	a = m.M
	if cs == 0 {
		y0 = o6
		y1 = aP
		y2 = cr
		goto aN
	}
	acp = m.G1
	acq = *(*int32)(unsafe.Add(a, uint32(acp)+uint32(_consts[316])))
	aYN = *(*int32)(unsafe.Add(a, uint32(acp)+uint32(_consts[57])))
	acr = 0
	ae = Fn7961(m, cs, aP, acq, acq, aYN, acr)
	a = m.M
	if ae == acr {
		uP = o6
		uQ = aP
		uR = cs
		uS = cr
		goto ar
	}
	if aP == cr {
		goto wH
	}
	aYO = m.G1
	aYP = m.Env.PyDict_SetItemString(m, ae, aYO+83216, cr)
	a = m.M
	if aYP < 0 {
		uK = o6
		uL = aP
		uM = cs
		uN = cr
		uO = ae
		goto as
	}
wH:
	acs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < acs {
		goto jS
	}
	act = acs + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = act
	if act != 0 {
		goto jS
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
jS:
	aYQ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aYR = m.G9
	acu = m.G1
	acv = *(*int32)(unsafe.Add(a, uint32(acu)+uint32(_consts[317])))
	acw = *(*int32)(unsafe.Add(a, uint32(acu)+uint32(_consts[69])))
	if aYQ != aYR {
		goto wI
	}
	aYS = m.Env.PyDict_SetItem(m, ae, acw, acv)
	a = m.M
	acx = aYS
wJ:
	acy = 0
	if acy <= acx {
		goto wK
	}
	uF = 752
	uG = aP
	uH = cs
	uI = ae
	uJ = acy
	goto at
wI:
	aYT = m.Env.PyObject_SetItem(m, ae, acw, acv)
	a = m.M
	acx = aYT
	goto wJ
wK:
	aYU = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aYV = m.G9
	aYW = m.G1
	acz = *(*int32)(unsafe.Add(a, uint32(aYW)+uint32(_consts[70])))
	if aYU != aYV {
		goto wL
	}
	aYX = m.G30
	aYY = m.Env.PyDict_SetItem(m, ae, acz, aYX)
	a = m.M
	acA = aYY
wM:
	acB = 0
	if acB <= acA {
		goto wN
	}
	uF = 753
	uG = aP
	uH = cs
	uI = ae
	uJ = acB
	goto at
wL:
	aYZ = m.G30
	aY0 = m.Env.PyObject_SetItem(m, ae, acz, aYZ)
	a = m.M
	acA = aY0
	goto wM
wN:
	xG = 0
	o7 = m.G1
	aY1 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[318])))
	aY2 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[57])))
	aY3 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[1])))
	aY4 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[319])))
	mB = Fn7957(m, o7+739568, xG, aY1, aY2, aY3, aY4)
	a = m.M
	if mB == xG {
		atb = xG
		goto dH
	}
	aY5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mB
	acC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = acC
	aY6 = m.G1
	aY7 = *(*int32)(unsafe.Add(a, uint32(aY6)+uint32(_consts[83])))
	ik = Fn7958(m, aY7, b+100, -2147483647)
	a = m.M
	acD = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < acD {
		goto jT
	}
	acE = acD + -1
	*(*int32)(unsafe.Add(a, uint32(mB))) = acE
	if acE != 0 {
		goto jT
	}
	m.Env.X_Py_Dealloc(m, mB)
	a = m.M
jT:
	if ik == 0 {
		atb = acC
		goto dH
	}
	aY8 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aY9 = m.G9
	aZa = m.G1
	acF = *(*int32)(unsafe.Add(a, uint32(aZa)+uint32(_consts[320])))
	if aY8 != aY9 {
		goto wO
	}
	aZb = m.Env.PyDict_SetItem(m, ae, acF, ik)
	a = m.M
	acG = aZb
wP:
	if 0 <= acG {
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
	aZc = m.Env.PyObject_SetItem(m, ae, acF, ik)
	a = m.M
	acG = aZc
	goto wP
wQ:
	acH = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < acH {
		goto jU
	}
	acI = acH + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = acI
	if acI != 0 {
		goto jU
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
jU:
	acJ = 0
	o8 = m.G1
	aZd = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[321])))
	aZe = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[57])))
	aZf = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[1])))
	aZg = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[322])))
	fB = Fn7957(m, o8+739584, acJ, aZd, aZe, aZf, aZg)
	a = m.M
	if fB == 0 {
		X = 829
		Y = aP
		Z = cs
		aa = ae
		ab = acJ
		goto f
	}
	aZh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fB)
	a = m.M
	aZi = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aZj = m.G9
	aZk = m.G1
	acK = *(*int32)(unsafe.Add(a, uint32(aZk)+uint32(_consts[77])))
	if aZi != aZj {
		goto wR
	}
	aZl = m.Env.PyDict_SetItem(m, ae, acK, fB)
	a = m.M
	acL = aZl
wS:
	if 0 <= acL {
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
	aZm = m.Env.PyObject_SetItem(m, ae, acK, fB)
	a = m.M
	acL = aZm
	goto wS
wT:
	acM = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < acM {
		goto jV
	}
	acN = acM + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = acN
	if acN != 0 {
		goto jV
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
jV:
	aZn = m.G1
	aZo = *(*int32)(unsafe.Add(a, uint32(aZn)+uint32(_consts[316])))
	il = Fn7962(m, cs, aZo, aP, ae)
	a = m.M
	if il == 0 {
		uF = o6
		uG = aP
		uH = cs
		uI = ae
		uJ = 0
		goto at
	}
	aZp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, il)
	a = m.M
	acO = m.G1
	aZq = *(*int32)(unsafe.Add(a, uint32(acO)+uint32(_consts[1])))
	aZr = *(*int32)(unsafe.Add(a, uint32(acO)+uint32(_consts[316])))
	aZs = m.Env.PyDict_SetItem(m, aZq, aZr, il)
	a = m.M
	if !(0 <= aZs) {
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
	acP = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < acP {
		goto jW
	}
	acQ = acP + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = acQ
	if acQ != 0 {
		goto jW
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
jW:
	acR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < acR {
		goto jX
	}
	acS = acR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = acS
	if acS != 0 {
		goto jX
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
jX:
	acT = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < acT {
		goto jY
	}
	acU = acT + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = acU
	if acU != 0 {
		goto jY
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
jY:
	acV = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < acV {
		goto jZ
	}
	acW = acV + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = acW
	if acW != 0 {
		goto jZ
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
jZ:
	aZt = m.G1
	aZu = *(*int32)(unsafe.Add(a, uint32(aZt)+uint32(_consts[68])))
	mC = Fn7955(m, aZu)
	a = m.M
	if mC == 0 {
		c = 1
		d = 840
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mC
	acX = 0
	ct = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if ct == 0 {
		jU = 840
		jV = mC
		jW = acX
		goto K
	}
	acY = *(*int32)(unsafe.Add(a, uint32(mC)))
	if 1073741823 < acY {
		goto j0
	}
	acZ = acY + -1
	*(*int32)(unsafe.Add(a, uint32(mC))) = acZ
	if acZ != 0 {
		goto j0
	}
	m.Env.X_Py_Dealloc(m, mC)
	a = m.M
j0:
	ac0 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ac0 {
		goto wU
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = ac0 + 1
wU:
	cu = Fn7959(m, ct)
	a = m.M
	if cu == 0 {
		uD = 840
		qJ = ct
		uE = acX
		goto au
	}
	ac1 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ac1 {
		goto j1
	}
	ac2 = ac1 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ac2
	if ac2 != 0 {
		goto j1
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
j1:
	dK = Fn7960(m, cu)
	a = m.M
	if dK == 0 {
		jX = 840
		jY = ct
		jZ = 0
		j0 = cu
		goto J
	}
	to = 840
	ac3 = m.G1
	ac4 = *(*int32)(unsafe.Add(a, uint32(ac3)+uint32(_consts[323])))
	aZv = *(*int32)(unsafe.Add(a, uint32(ac3)+uint32(_consts[57])))
	ac5 = 0
	a9 = Fn7961(m, dK, cu, ac4, ac4, aZv, ac5)
	a = m.M
	if a9 == ac5 {
		nl = to
		nm = dK
		nn = ct
		no = cu
		goto P
	}
	if cu == ct {
		goto wV
	}
	aZw = m.G1
	aZx = m.Env.PyDict_SetItemString(m, a9, aZw+83216, ct)
	a = m.M
	if aZx < 0 {
		X = to
		Y = dK
		Z = ct
		aa = cu
		ab = a9
		goto f
	}
wV:
	ac6 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ac6 {
		goto j2
	}
	ac7 = ac6 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ac7
	if ac7 != 0 {
		goto j2
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
j2:
	aZy = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	aZz = m.G9
	aZA = m.G1
	ac8 = *(*int32)(unsafe.Add(a, uint32(aZA)+uint32(_consts[70])))
	if aZy != aZz {
		goto wW
	}
	aZB = m.G30
	aZC = m.Env.PyDict_SetItem(m, a9, ac8, aZB)
	a = m.M
	ac9 = aZC
wX:
	ada = 0
	if ada <= ac9 {
		goto wY
	}
	j6 = 844
	j7 = dK
	j8 = ada
	j9 = 0
	ka = cu
	kb = a9
	goto H
wW:
	aZD = m.G30
	aZE = m.Env.PyObject_SetItem(m, a9, ac8, aZD)
	a = m.M
	ac9 = aZE
	goto wX
wY:
	o9 = m.G1
	adb = 0
	aZF = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[324])))
	aZG = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[57])))
	aZH = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[1])))
	aZI = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[325])))
	mD = Fn7957(m, o9+739600, adb, aZF, aZG, aZH, aZI)
	a = m.M
	if mD == adb {
		goto dI
	}
	aZJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mD
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aZK = m.G1
	aZL = *(*int32)(unsafe.Add(a, uint32(aZK)+uint32(_consts[83])))
	im = Fn7958(m, aZL, b+100, -2147483647)
	a = m.M
	adc = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < adc {
		goto j3
	}
	add = adc + -1
	*(*int32)(unsafe.Add(a, uint32(mD))) = add
	if add != 0 {
		goto j3
	}
	m.Env.X_Py_Dealloc(m, mD)
	a = m.M
j3:
	if im == 0 {
		goto dI
	}
	aZM = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	aZN = m.G9
	aZO = m.G1
	ade = *(*int32)(unsafe.Add(a, uint32(aZO)+uint32(_consts[320])))
	if aZM != aZN {
		goto wZ
	}
	aZP = m.Env.PyDict_SetItem(m, a9, ade, im)
	a = m.M
	adf = aZP
w0:
	if 0 <= adf {
		goto w1
	}
	adg = 0
	y = 846
	z = dK
	A = im
	B = adg
	C = cu
	D = adg
	E = a9
	goto d
wZ:
	aZQ = m.Env.PyObject_SetItem(m, a9, ade, im)
	a = m.M
	adf = aZQ
	goto w0
w1:
	adh = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < adh {
		goto j4
	}
	adi = adh + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = adi
	if adi != 0 {
		goto j4
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
j4:
	aZR = m.G1
	aZS = *(*int32)(unsafe.Add(a, uint32(aZR)+uint32(_consts[323])))
	in = Fn7962(m, dK, aZS, cu, a9)
	a = m.M
	if in == 0 {
		atd = to
		ate = dK
		atf = cu
		atg = a9
		goto dF
	}
	aZT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, in)
	a = m.M
	adj = m.G1
	aZU = *(*int32)(unsafe.Add(a, uint32(adj)+uint32(_consts[1])))
	aZV = *(*int32)(unsafe.Add(a, uint32(adj)+uint32(_consts[323])))
	aZW = m.Env.PyDict_SetItem(m, aZU, aZV, in)
	a = m.M
	if !(0 <= aZW) {
		adk = 0
		y = to
		z = dK
		A = in
		B = adk
		C = cu
		D = adk
		E = a9
		goto d
	}
	adl = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < adl {
		goto j5
	}
	adm = adl + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = adm
	if adm != 0 {
		goto j5
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
j5:
	adn = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < adn {
		goto j6
	}
	ado = adn + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ado
	if ado != 0 {
		goto j6
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
j6:
	adp = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < adp {
		goto j7
	}
	adq = adp + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = adq
	if adq != 0 {
		goto j7
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
j7:
	adr = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < adr {
		goto j8
	}
	ads = adr + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ads
	if ads != 0 {
		goto j8
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
j8:
	aZX = m.G1
	aZY = *(*int32)(unsafe.Add(a, uint32(aZX)+uint32(_consts[323])))
	mE = Fn7955(m, aZY)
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
	adt = *(*int32)(unsafe.Add(a, uint32(mE)))
	if 1073741823 < adt {
		goto j9
	}
	adu = adt + -1
	*(*int32)(unsafe.Add(a, uint32(mE))) = adu
	if adu != 0 {
		goto j9
	}
	m.Env.X_Py_Dealloc(m, mE)
	a = m.M
j9:
	adv = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < adv {
		goto w2
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = adv + 1
w2:
	tp = 854
	cw = Fn7959(m, cv)
	a = m.M
	if cw == 0 {
		yU = tp
		uV = cv
		goto aQ
	}
	adw = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < adw {
		goto ka
	}
	adx = adw + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = adx
	if adx != 0 {
		goto ka
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
ka:
	dL = Fn7960(m, cw)
	a = m.M
	if dL == 0 {
		yR = tp
		yS = cv
		yT = cw
		goto aR
	}
	ady = m.G1
	adz = *(*int32)(unsafe.Add(a, uint32(ady)+uint32(_consts[326])))
	aZZ = *(*int32)(unsafe.Add(a, uint32(ady)+uint32(_consts[57])))
	adA = 0
	aE = Fn7961(m, dL, cw, adz, adz, aZZ, adA)
	a = m.M
	if aE == adA {
		dj = tp
		dk = cv
		dl = dL
		dm = cw
		goto q
	}
	if cw == cv {
		goto w3
	}
	aZ0 = m.G1
	aZ1 = m.Env.PyDict_SetItemString(m, aE, aZ0+83216, cv)
	a = m.M
	if aZ1 < 0 {
		eD = tp
		eE = cv
		eF = aE
		eG = dL
		eH = cw
		goto w
	}
w3:
	adB = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < adB {
		goto kb
	}
	adC = adB + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = adC
	if adC != 0 {
		goto kb
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
kb:
	aZ2 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aZ3 = m.G9
	adD = m.G1
	adE = *(*int32)(unsafe.Add(a, uint32(adD)+uint32(_consts[327])))
	adF = *(*int32)(unsafe.Add(a, uint32(adD)+uint32(_consts[69])))
	if aZ2 != aZ3 {
		goto w4
	}
	aZ4 = m.Env.PyDict_SetItem(m, aE, adF, adE)
	a = m.M
	adG = aZ4
w5:
	adH = 0
	if adH <= adG {
		goto w6
	}
	bR = 855
	bS = aE
	bT = dL
	bU = adH
	bV = cw
	goto j
w4:
	aZ5 = m.Env.PyObject_SetItem(m, aE, adF, adE)
	a = m.M
	adG = aZ5
	goto w5
w6:
	aZ6 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aZ7 = m.G9
	adI = m.G1
	adJ = *(*int32)(unsafe.Add(a, uint32(adI)+uint32(_consts[328])))
	adK = *(*int32)(unsafe.Add(a, uint32(adI)+uint32(_consts[329])))
	if aZ6 != aZ7 {
		goto w7
	}
	aZ8 = m.Env.PyDict_SetItem(m, aE, adK, adJ)
	a = m.M
	adL = aZ8
w8:
	adM = 0
	if adM <= adL {
		goto w9
	}
	bR = 856
	bS = aE
	bT = dL
	bU = adM
	bV = cw
	goto j
w7:
	aZ9 = m.Env.PyObject_SetItem(m, aE, adK, adJ)
	a = m.M
	adL = aZ9
	goto w8
w9:
	a0a = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	a0b = m.G9
	adN = m.G1
	adO = *(*int32)(unsafe.Add(a, uint32(adN)+uint32(_consts[330])))
	adP = *(*int32)(unsafe.Add(a, uint32(adN)+uint32(_consts[331])))
	if a0a != a0b {
		goto xa
	}
	a0c = m.Env.PyDict_SetItem(m, aE, adP, adO)
	a = m.M
	adQ = a0c
xb:
	xH = 0
	if xH <= adQ {
		goto xc
	}
	bR = 857
	bS = aE
	bT = dL
	bU = xH
	bV = cw
	goto j
xa:
	a0d = m.Env.PyObject_SetItem(m, aE, adP, adO)
	a = m.M
	adQ = a0d
	goto xb
xc:
	a0e = m.G1
	a0f = *(*int32)(unsafe.Add(a, uint32(a0e)+uint32(_consts[326])))
	io = Fn7962(m, dL, a0f, cw, aE)
	a = m.M
	if io == 0 {
		bR = 854
		bS = aE
		bT = dL
		bU = xH
		bV = cw
		goto j
	}
	a0g = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, io)
	a = m.M
	adR = 0
	adS = m.G1
	a0h = *(*int32)(unsafe.Add(a, uint32(adS)+uint32(_consts[1])))
	a0i = *(*int32)(unsafe.Add(a, uint32(adS)+uint32(_consts[326])))
	a0j = m.Env.PyDict_SetItem(m, a0h, a0i, io)
	a = m.M
	if !(adR <= a0j) {
		ne = 854
		nf = io
		ng = aE
		nh = dL
		ni = adR
		nj = cw
		goto Q
	}
	adT = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < adT {
		goto kc
	}
	adU = adT + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = adU
	if adU != 0 {
		goto kc
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
kc:
	adV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < adV {
		goto kd
	}
	adW = adV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = adW
	if adW != 0 {
		goto kd
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
kd:
	adX = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < adX {
		goto ke
	}
	adY = adX + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = adY
	if adY != 0 {
		goto ke
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
ke:
	adZ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < adZ {
		goto kf
	}
	ad0 = adZ + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = ad0
	if ad0 != 0 {
		goto kf
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
kf:
	a0k = m.G1
	a0l = *(*int32)(unsafe.Add(a, uint32(a0k)+uint32(_consts[323])))
	mF = Fn7955(m, a0l)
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
	ad1 = *(*int32)(unsafe.Add(a, uint32(mF)))
	if 1073741823 < ad1 {
		goto kg
	}
	ad2 = ad1 + -1
	*(*int32)(unsafe.Add(a, uint32(mF))) = ad2
	if ad2 != 0 {
		goto kg
	}
	m.Env.X_Py_Dealloc(m, mF)
	a = m.M
kg:
	ad3 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ad3 {
		goto xd
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = ad3 + 1
xd:
	xI = 860
	cU = Fn7959(m, cx)
	a = m.M
	if cU == 0 {
		uU = xI
		qO = cx
		goto ap
	}
	ad4 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ad4 {
		goto kh
	}
	ad5 = ad4 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = ad5
	if ad5 != 0 {
		goto kh
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
kh:
	d7 = Fn7960(m, cU)
	a = m.M
	if d7 == 0 {
		qW = xI
		qX = cU
		qY = cx
		goto aa
	}
	ad6 = m.G1
	ad7 = *(*int32)(unsafe.Add(a, uint32(ad6)+uint32(_consts[332])))
	a0m = *(*int32)(unsafe.Add(a, uint32(ad6)+uint32(_consts[57])))
	ad8 = 0
	bG = Fn7961(m, d7, cU, ad7, ad7, a0m, ad8)
	a = m.M
	if bG == ad8 {
		fc = xI
		fd = cU
		fe = cx
		ff = d7
		goto B
	}
	if cU == cx {
		goto xe
	}
	ad9 = 0
	a0n = m.G1
	a0o = m.Env.PyDict_SetItemString(m, bG, a0n+83216, cx)
	a = m.M
	if !(ad9 <= a0o) {
		ne = 860
		nf = bG
		ng = cU
		nh = cx
		ni = ad9
		nj = d7
		goto Q
	}
xe:
	aea = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aea {
		goto ki
	}
	aeb = aea + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = aeb
	if aeb != 0 {
		goto ki
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ki:
	a0p = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	a0q = m.G9
	aec = m.G1
	aed = *(*int32)(unsafe.Add(a, uint32(aec)+uint32(_consts[333])))
	aee = *(*int32)(unsafe.Add(a, uint32(aec)+uint32(_consts[69])))
	if a0p != a0q {
		goto xf
	}
	a0r = m.Env.PyDict_SetItem(m, bG, aee, aed)
	a = m.M
	aef = a0r
xg:
	aeg = 0
	if aeg <= aef {
		goto xh
	}
	eg = 861
	eh = bG
	ei = cU
	ej = aeg
	ek = d7
	goto s
xf:
	a0s = m.Env.PyObject_SetItem(m, bG, aee, aed)
	a = m.M
	aef = a0s
	goto xg
xh:
	a0t = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	a0u = m.G9
	a0v = m.G1
	aeh = *(*int32)(unsafe.Add(a, uint32(a0v)+uint32(_consts[334])))
	if a0t != a0u {
		goto xi
	}
	a0w = m.G5
	a0x = m.Env.PyDict_SetItem(m, bG, aeh, a0w)
	a = m.M
	aei = a0x
xj:
	xJ = 0
	if xJ <= aei {
		goto xk
	}
	eg = 862
	eh = bG
	ei = cU
	ej = xJ
	ek = d7
	goto s
xi:
	a0y = m.G5
	a0z = m.Env.PyObject_SetItem(m, bG, aeh, a0y)
	a = m.M
	aei = a0z
	goto xj
xk:
	a0A = m.G1
	a0B = *(*int32)(unsafe.Add(a, uint32(a0A)+uint32(_consts[332])))
	ip = Fn7962(m, d7, a0B, cU, bG)
	a = m.M
	if ip == 0 {
		eg = 860
		eh = bG
		ei = cU
		ej = xJ
		ek = d7
		goto s
	}
	a0C = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ip)
	a = m.M
	aej = m.G1
	a0D = *(*int32)(unsafe.Add(a, uint32(aej)+uint32(_consts[1])))
	a0E = *(*int32)(unsafe.Add(a, uint32(aej)+uint32(_consts[332])))
	a0F = m.Env.PyDict_SetItem(m, a0D, a0E, ip)
	a = m.M
	if !(0 <= a0F) {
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
	aek = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < aek {
		goto kj
	}
	ael = aek + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = ael
	if ael != 0 {
		goto kj
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
kj:
	aem = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < aem {
		goto kk
	}
	aen = aem + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = aen
	if aen != 0 {
		goto kk
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
kk:
	aeo = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < aeo {
		goto kl
	}
	aep = aeo + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = aep
	if aep != 0 {
		goto kl
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
kl:
	aeq = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < aeq {
		goto km
	}
	aer = aeq + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = aer
	if aer != 0 {
		goto km
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
km:
	a0G = m.G1
	a0H = *(*int32)(unsafe.Add(a, uint32(a0G)+uint32(_consts[68])))
	mG = Fn7955(m, a0H)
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
	aes = *(*int32)(unsafe.Add(a, uint32(mG)))
	if 1073741823 < aes {
		goto kn
	}
	aet = aes + -1
	*(*int32)(unsafe.Add(a, uint32(mG))) = aet
	if aet != 0 {
		goto kn
	}
	m.Env.X_Py_Dealloc(m, mG)
	a = m.M
kn:
	aeu = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aeu {
		goto xl
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = aeu + 1
xl:
	cV = Fn7959(m, cy)
	a = m.M
	if cV == 0 {
		uT = 865
		qL = cy
		goto aq
	}
	aev = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aev {
		goto ko
	}
	aew = aev + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = aew
	if aew != 0 {
		goto ko
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ko:
	pa = 865
	d8 = Fn7960(m, cV)
	a = m.M
	if d8 == 0 {
		as8 = pa
		as9 = cV
		ata = cy
		goto dJ
	}
	aex = m.G1
	aey = *(*int32)(unsafe.Add(a, uint32(aex)+uint32(_consts[335])))
	a0I = *(*int32)(unsafe.Add(a, uint32(aex)+uint32(_consts[57])))
	aez = 0
	bH = Fn7961(m, d8, cV, aey, aey, a0I, aez)
	a = m.M
	if bH == aez {
		uP = pa
		uQ = cV
		uR = d8
		uS = cy
		goto ar
	}
	if cV == cy {
		goto xm
	}
	a0J = m.G1
	a0K = m.Env.PyDict_SetItemString(m, bH, a0J+83216, cy)
	a = m.M
	if a0K < 0 {
		uK = pa
		uL = cV
		uM = d8
		uN = cy
		uO = bH
		goto as
	}
xm:
	aeA = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aeA {
		goto kp
	}
	aeB = aeA + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = aeB
	if aeB != 0 {
		goto kp
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
kp:
	a0L = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	a0M = m.G9
	aeC = m.G1
	aeD = *(*int32)(unsafe.Add(a, uint32(aeC)+uint32(_consts[336])))
	aeE = *(*int32)(unsafe.Add(a, uint32(aeC)+uint32(_consts[69])))
	if a0L != a0M {
		goto xn
	}
	a0N = m.Env.PyDict_SetItem(m, bH, aeE, aeD)
	a = m.M
	aeF = a0N
xo:
	aeG = 0
	if aeG <= aeF {
		goto xp
	}
	qE = 866
	qF = cV
	qG = d8
	qH = bH
	qI = aeG
	goto ad
xn:
	a0O = m.Env.PyObject_SetItem(m, bH, aeE, aeD)
	a = m.M
	aeF = a0O
	goto xo
xp:
	a0P = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	a0Q = m.G9
	aeH = m.G1
	aeI = *(*int32)(unsafe.Add(a, uint32(aeH)+uint32(_consts[337])))
	aeJ = *(*int32)(unsafe.Add(a, uint32(aeH)+uint32(_consts[131])))
	if a0P != a0Q {
		goto xq
	}
	a0R = m.Env.PyDict_SetItem(m, bH, aeJ, aeI)
	a = m.M
	aeK = a0R
xr:
	xK = 0
	if xK <= aeK {
		goto xs
	}
	qE = 867
	qF = cV
	qG = d8
	qH = bH
	qI = xK
	goto ad
xq:
	a0S = m.Env.PyObject_SetItem(m, bH, aeJ, aeI)
	a = m.M
	aeK = a0S
	goto xr
xs:
	a0T = m.G1
	a0U = *(*int32)(unsafe.Add(a, uint32(a0T)+uint32(_consts[335])))
	iq = Fn7962(m, d8, a0U, cV, bH)
	a = m.M
	if iq == 0 {
		jP = pa
		jQ = cV
		jR = d8
		jS = bH
		jT = xK
		goto L
	}
	a0V = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iq)
	a = m.M
	aeL = m.G1
	a0W = *(*int32)(unsafe.Add(a, uint32(aeL)+uint32(_consts[1])))
	a0X = *(*int32)(unsafe.Add(a, uint32(aeL)+uint32(_consts[335])))
	a0Y = m.Env.PyDict_SetItem(m, a0W, a0X, iq)
	a = m.M
	if !(0 <= a0Y) {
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
	aeM = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < aeM {
		goto kq
	}
	aeN = aeM + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = aeN
	if aeN != 0 {
		goto kq
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
kq:
	aeO = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < aeO {
		goto kr
	}
	aeP = aeO + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = aeP
	if aeP != 0 {
		goto kr
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
kr:
	aeQ = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < aeQ {
		goto ks
	}
	aeR = aeQ + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = aeR
	if aeR != 0 {
		goto ks
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
ks:
	aeS = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < aeS {
		goto kt
	}
	aeT = aeS + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = aeT
	if aeT != 0 {
		goto kt
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
kt:
	a0Z = m.G1
	a00 = *(*int32)(unsafe.Add(a, uint32(a0Z)+uint32(_consts[68])))
	mH = Fn7955(m, a00)
	a = m.M
	if mH == 0 {
		c = 1
		d = 870
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mH
	aeU = 0
	cz = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if cz == 0 {
		jU = 870
		jV = mH
		jW = aeU
		goto K
	}
	aeV = *(*int32)(unsafe.Add(a, uint32(mH)))
	if 1073741823 < aeV {
		goto ku
	}
	aeW = aeV + -1
	*(*int32)(unsafe.Add(a, uint32(mH))) = aeW
	if aeW != 0 {
		goto ku
	}
	m.Env.X_Py_Dealloc(m, mH)
	a = m.M
ku:
	aeX = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aeX {
		goto xt
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = aeX + 1
xt:
	dM = Fn7959(m, cz)
	a = m.M
	if dM == 0 {
		uD = 870
		qJ = cz
		uE = aeU
		goto au
	}
	aeY = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aeY {
		goto kv
	}
	aeZ = aeY + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = aeZ
	if aeZ != 0 {
		goto kv
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
kv:
	eR = Fn7960(m, dM)
	a = m.M
	if eR == 0 {
		jX = 870
		jY = cz
		jZ = 0
		j0 = dM
		goto J
	}
	ae0 = m.G1
	ae1 = *(*int32)(unsafe.Add(a, uint32(ae0)+uint32(_consts[338])))
	a01 = *(*int32)(unsafe.Add(a, uint32(ae0)+uint32(_consts[57])))
	d9 = Fn7961(m, eR, dM, ae1, ae1, a01, 0)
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
	a02 = m.G1
	a03 = m.Env.PyDict_SetItemString(m, d9, a02+83216, cz)
	a = m.M
	if a03 < 0 {
		as6 = cz
		goto dK
	}
xu:
	ae2 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ae2 {
		goto kw
	}
	ae3 = ae2 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = ae3
	if ae3 != 0 {
		goto kw
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
kw:
	a04 = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	a05 = m.G9
	ae4 = m.G1
	ae5 = *(*int32)(unsafe.Add(a, uint32(ae4)+uint32(_consts[339])))
	ae6 = *(*int32)(unsafe.Add(a, uint32(ae4)+uint32(_consts[69])))
	if a04 != a05 {
		goto xv
	}
	a06 = m.Env.PyDict_SetItem(m, d9, ae6, ae5)
	a = m.M
	ae7 = a06
xw:
	xL = 0
	if xL <= ae7 {
		goto xx
	}
	L = 871
	N = eR
	O = xL
	P = dM
	Q = d9
	goto e
xv:
	a07 = m.Env.PyObject_SetItem(m, d9, ae6, ae5)
	a = m.M
	ae7 = a07
	goto xw
xx:
	a08 = m.G1
	a09 = *(*int32)(unsafe.Add(a, uint32(a08)+uint32(_consts[338])))
	ir = Fn7962(m, eR, a09, dM, d9)
	a = m.M
	if ir == 0 {
		as6 = xL
		goto dK
	}
	a1a = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ir)
	a = m.M
	ae8 = m.G1
	a1b = *(*int32)(unsafe.Add(a, uint32(ae8)+uint32(_consts[1])))
	a1c = *(*int32)(unsafe.Add(a, uint32(ae8)+uint32(_consts[338])))
	a1d = m.Env.PyDict_SetItem(m, a1b, a1c, ir)
	a = m.M
	if !(0 <= a1d) {
		ae9 = 0
		y = 870
		z = eR
		A = ir
		B = ae9
		C = dM
		D = ae9
		E = d9
		goto d
	}
	afa = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < afa {
		goto kx
	}
	afb = afa + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = afb
	if afb != 0 {
		goto kx
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
kx:
	afc = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < afc {
		goto ky
	}
	afd = afc + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = afd
	if afd != 0 {
		goto ky
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
ky:
	afe = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < afe {
		goto kz
	}
	aff = afe + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = aff
	if aff != 0 {
		goto kz
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
kz:
	afg = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < afg {
		goto kA
	}
	afh = afg + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = afh
	if afh != 0 {
		goto kA
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
kA:
	a1e = m.G1
	a1f = *(*int32)(unsafe.Add(a, uint32(a1e)+uint32(_consts[68])))
	mI = Fn7955(m, a1f)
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
	afi = *(*int32)(unsafe.Add(a, uint32(mI)))
	if 1073741823 < afi {
		goto kB
	}
	afj = afi + -1
	*(*int32)(unsafe.Add(a, uint32(mI))) = afj
	if afj != 0 {
		goto kB
	}
	m.Env.X_Py_Dealloc(m, mI)
	a = m.M
kB:
	afk = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < afk {
		goto xy
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = afk + 1
xy:
	ts = 874
	bI = Fn7959(m, cA)
	a = m.M
	if bI == 0 {
		as5 = ts
		yP = cA
		goto dL
	}
	afl = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < afl {
		goto kC
	}
	afm = afl + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = afm
	if afm != 0 {
		goto kC
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
kC:
	dc = Fn7960(m, bI)
	a = m.M
	if dc == 0 {
		as1 = ts
		as2 = cA
		as3 = bI
		goto dM
	}
	afn = m.G1
	afo = *(*int32)(unsafe.Add(a, uint32(afn)+uint32(_consts[340])))
	a1g = *(*int32)(unsafe.Add(a, uint32(afn)+uint32(_consts[57])))
	afp = 0
	aA = Fn7961(m, dc, bI, afo, afo, a1g, afp)
	a = m.M
	if aA == afp {
		dj = ts
		dk = cA
		dl = dc
		dm = bI
		goto q
	}
	if bI == cA {
		goto xz
	}
	a1h = m.G1
	a1i = m.Env.PyDict_SetItemString(m, aA, a1h+83216, cA)
	a = m.M
	if a1i < 0 {
		eD = ts
		eE = cA
		eF = aA
		eG = dc
		eH = bI
		goto w
	}
xz:
	afq = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < afq {
		goto kD
	}
	afr = afq + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = afr
	if afr != 0 {
		goto kD
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
kD:
	a1j = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	a1k = m.G9
	afs = m.G1
	aft = *(*int32)(unsafe.Add(a, uint32(afs)+uint32(_consts[341])))
	afu = *(*int32)(unsafe.Add(a, uint32(afs)+uint32(_consts[69])))
	if a1j != a1k {
		goto xA
	}
	a1l = m.Env.PyDict_SetItem(m, aA, afu, aft)
	a = m.M
	afv = a1l
xB:
	afw = 0
	if afw <= afv {
		goto xC
	}
	bR = 875
	bS = aA
	bT = dc
	bU = afw
	bV = bI
	goto j
xA:
	a1m = m.Env.PyObject_SetItem(m, aA, afu, aft)
	a = m.M
	afv = a1m
	goto xB
xC:
	a1n = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	a1o = m.G9
	a1p = m.G1
	afx = *(*int32)(unsafe.Add(a, uint32(a1p)+uint32(_consts[91])))
	if a1n != a1o {
		goto xD
	}
	a1q = m.G30
	a1r = m.Env.PyDict_SetItem(m, aA, afx, a1q)
	a = m.M
	afy = a1r
xE:
	afz = 0
	if afz <= afy {
		goto xF
	}
	bR = 876
	bS = aA
	bT = dc
	bU = afz
	bV = bI
	goto j
xD:
	a1s = m.G30
	a1t = m.Env.PyObject_SetItem(m, aA, afx, a1s)
	a = m.M
	afy = a1t
	goto xE
xF:
	afA = 0
	pb = m.G1
	a1u = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[342])))
	a1v = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[57])))
	a1w = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[1])))
	a1x = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[343])))
	fC = Fn7957(m, pb+739616, afA, a1u, a1v, a1w, a1x)
	a = m.M
	if fC == 0 {
		bR = 878
		bS = aA
		bT = dc
		bU = afA
		bV = bI
		goto j
	}
	a1y = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fC)
	a = m.M
	a1z = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	a1A = m.G9
	a1B = m.G1
	afB = *(*int32)(unsafe.Add(a, uint32(a1B)+uint32(_consts[100])))
	if a1z != a1A {
		goto xG
	}
	a1C = m.Env.PyDict_SetItem(m, aA, afB, fC)
	a = m.M
	afC = a1C
xH:
	afD = 0
	if afD <= afC {
		goto xI
	}
	ea = 878
	eb = fC
	ec = aA
	ed = dc
	ee = afD
	ef = bI
	goto t
xG:
	a1D = m.Env.PyObject_SetItem(m, aA, afB, fC)
	a = m.M
	afC = a1D
	goto xH
xI:
	afE = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < afE {
		goto kE
	}
	afF = afE + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = afF
	if afF != 0 {
		goto kE
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
kE:
	a1E = m.G1
	a1F = *(*int32)(unsafe.Add(a, uint32(a1E)+uint32(_consts[340])))
	is = Fn7962(m, dc, a1F, bI, aA)
	a = m.M
	if is == 0 {
		bR = 874
		bS = aA
		bT = dc
		bU = 0
		bV = bI
		goto j
	}
	a1G = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, is)
	a = m.M
	afG = 0
	afH = m.G1
	a1H = *(*int32)(unsafe.Add(a, uint32(afH)+uint32(_consts[1])))
	a1I = *(*int32)(unsafe.Add(a, uint32(afH)+uint32(_consts[340])))
	a1J = m.Env.PyDict_SetItem(m, a1H, a1I, is)
	a = m.M
	if !(afG <= a1J) {
		ea = 874
		eb = is
		ec = aA
		ed = dc
		ee = afG
		ef = bI
		goto t
	}
	afI = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < afI {
		goto kF
	}
	afJ = afI + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = afJ
	if afJ != 0 {
		goto kF
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
kF:
	afK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < afK {
		goto kG
	}
	afL = afK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = afL
	if afL != 0 {
		goto kG
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
kG:
	afM = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < afM {
		goto kH
	}
	afN = afM + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = afN
	if afN != 0 {
		goto kH
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
kH:
	afO = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < afO {
		goto kI
	}
	afP = afO + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = afP
	if afP != 0 {
		goto kI
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
kI:
	a1K = m.G1
	a1L = *(*int32)(unsafe.Add(a, uint32(a1K)+uint32(_consts[340])))
	mJ = Fn7955(m, a1L)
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
	afQ = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 1073741823 < afQ {
		goto kJ
	}
	afR = afQ + -1
	*(*int32)(unsafe.Add(a, uint32(mJ))) = afR
	if afR != 0 {
		goto kJ
	}
	m.Env.X_Py_Dealloc(m, mJ)
	a = m.M
kJ:
	afS = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < afS {
		goto xJ
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = afS + 1
xJ:
	xM = 883
	dd = Fn7959(m, cB)
	a = m.M
	if dd == 0 {
		uU = xM
		qO = cB
		goto ap
	}
	afT = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < afT {
		goto kK
	}
	afU = afT + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = afU
	if afU != 0 {
		goto kK
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
kK:
	ey = Fn7960(m, dd)
	a = m.M
	if ey == 0 {
		qW = xM
		qX = dd
		qY = cB
		goto aa
	}
	afV = m.G1
	afW = *(*int32)(unsafe.Add(a, uint32(afV)+uint32(_consts[344])))
	a1M = *(*int32)(unsafe.Add(a, uint32(afV)+uint32(_consts[57])))
	afX = 0
	dN = Fn7961(m, ey, dd, afW, afW, a1M, afX)
	a = m.M
	if dN == afX {
		fc = xM
		fd = dd
		fe = cB
		ff = ey
		goto B
	}
	if dd == cB {
		goto xK
	}
	afY = 0
	a1N = m.G1
	a1O = m.Env.PyDict_SetItemString(m, dN, a1N+83216, cB)
	a = m.M
	if !(afY <= a1O) {
		ea = 883
		eb = dN
		ec = dd
		ed = cB
		ee = afY
		ef = ey
		goto t
	}
xK:
	afZ = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < afZ {
		goto kL
	}
	af0 = afZ + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = af0
	if af0 != 0 {
		goto kL
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
kL:
	a1P = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	a1Q = m.G9
	af1 = m.G1
	af2 = *(*int32)(unsafe.Add(a, uint32(af1)+uint32(_consts[345])))
	af3 = *(*int32)(unsafe.Add(a, uint32(af1)+uint32(_consts[69])))
	if a1P != a1Q {
		goto xL
	}
	a1R = m.Env.PyDict_SetItem(m, dN, af3, af2)
	a = m.M
	af4 = a1R
xM:
	xN = 0
	if xN <= af4 {
		goto xN
	}
	eg = 884
	eh = dN
	ei = dd
	ej = xN
	ek = ey
	goto s
xL:
	a1S = m.Env.PyObject_SetItem(m, dN, af3, af2)
	a = m.M
	af4 = a1S
	goto xM
xN:
	a1T = m.G1
	a1U = *(*int32)(unsafe.Add(a, uint32(a1T)+uint32(_consts[344])))
	it = Fn7962(m, ey, a1U, dd, dN)
	a = m.M
	if it == 0 {
		eg = 883
		eh = dN
		ei = dd
		ej = xN
		ek = ey
		goto s
	}
	a1V = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, it)
	a = m.M
	af5 = m.G1
	a1W = *(*int32)(unsafe.Add(a, uint32(af5)+uint32(_consts[1])))
	a1X = *(*int32)(unsafe.Add(a, uint32(af5)+uint32(_consts[344])))
	a1Y = m.Env.PyDict_SetItem(m, a1W, a1X, it)
	a = m.M
	if !(0 <= a1Y) {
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
	af6 = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < af6 {
		goto kM
	}
	af7 = af6 + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = af7
	if af7 != 0 {
		goto kM
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
kM:
	af8 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < af8 {
		goto kN
	}
	af9 = af8 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = af9
	if af9 != 0 {
		goto kN
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
kN:
	aga = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < aga {
		goto kO
	}
	agb = aga + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = agb
	if agb != 0 {
		goto kO
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
kO:
	agc = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < agc {
		goto kP
	}
	agd = agc + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = agd
	if agd != 0 {
		goto kP
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
kP:
	a1Z = m.G1
	a10 = *(*int32)(unsafe.Add(a, uint32(a1Z)+uint32(_consts[344])))
	mK = Fn7955(m, a10)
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
	age = *(*int32)(unsafe.Add(a, uint32(mK)))
	if 1073741823 < age {
		goto kQ
	}
	agf = age + -1
	*(*int32)(unsafe.Add(a, uint32(mK))) = agf
	if agf != 0 {
		goto kQ
	}
	m.Env.X_Py_Dealloc(m, mK)
	a = m.M
kQ:
	agg = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < agg {
		goto xO
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = agg + 1
xO:
	de = Fn7959(m, cC)
	a = m.M
	if de == 0 {
		uT = 887
		qL = cC
		goto aq
	}
	agh = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < agh {
		goto kR
	}
	agi = agh + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = agi
	if agi != 0 {
		goto kR
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
kR:
	pc = 887
	ez = Fn7960(m, de)
	a = m.M
	if ez == 0 {
		as8 = pc
		as9 = de
		ata = cC
		goto dJ
	}
	agj = m.G1
	agk = *(*int32)(unsafe.Add(a, uint32(agj)+uint32(_consts[346])))
	a11 = *(*int32)(unsafe.Add(a, uint32(agj)+uint32(_consts[57])))
	agl = 0
	dO = Fn7961(m, ez, de, agk, agk, a11, agl)
	a = m.M
	if dO == agl {
		uP = pc
		uQ = de
		uR = ez
		uS = cC
		goto ar
	}
	if de == cC {
		goto xP
	}
	a12 = m.G1
	a13 = m.Env.PyDict_SetItemString(m, dO, a12+83216, cC)
	a = m.M
	if a13 < 0 {
		uK = pc
		uL = de
		uM = ez
		uN = cC
		uO = dO
		goto as
	}
xP:
	agm = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < agm {
		goto kS
	}
	agn = agm + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = agn
	if agn != 0 {
		goto kS
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
kS:
	a14 = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	a15 = m.G9
	ago = m.G1
	agp = *(*int32)(unsafe.Add(a, uint32(ago)+uint32(_consts[347])))
	agq = *(*int32)(unsafe.Add(a, uint32(ago)+uint32(_consts[69])))
	if a14 != a15 {
		goto xQ
	}
	a16 = m.Env.PyDict_SetItem(m, dO, agq, agp)
	a = m.M
	agr = a16
xR:
	xO = 0
	if xO <= agr {
		goto xS
	}
	qE = 888
	qF = de
	qG = ez
	qH = dO
	qI = xO
	goto ad
xQ:
	a17 = m.Env.PyObject_SetItem(m, dO, agq, agp)
	a = m.M
	agr = a17
	goto xR
xS:
	a18 = m.G1
	a19 = *(*int32)(unsafe.Add(a, uint32(a18)+uint32(_consts[346])))
	iu = Fn7962(m, ez, a19, de, dO)
	a = m.M
	if iu == 0 {
		jP = pc
		jQ = de
		jR = ez
		jS = dO
		jT = xO
		goto L
	}
	a2a = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iu)
	a = m.M
	ags = m.G1
	a2b = *(*int32)(unsafe.Add(a, uint32(ags)+uint32(_consts[1])))
	a2c = *(*int32)(unsafe.Add(a, uint32(ags)+uint32(_consts[346])))
	a2d = m.Env.PyDict_SetItem(m, a2b, a2c, iu)
	a = m.M
	if !(0 <= a2d) {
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
	agt = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < agt {
		goto kT
	}
	agu = agt + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = agu
	if agu != 0 {
		goto kT
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
kT:
	agv = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < agv {
		goto kU
	}
	agw = agv + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = agw
	if agw != 0 {
		goto kU
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
kU:
	agx = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < agx {
		goto kV
	}
	agy = agx + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = agy
	if agy != 0 {
		goto kV
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
kV:
	agz = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < agz {
		goto kW
	}
	agA = agz + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = agA
	if agA != 0 {
		goto kW
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
kW:
	a2e = m.G1
	a2f = *(*int32)(unsafe.Add(a, uint32(a2e)+uint32(_consts[68])))
	mL = Fn7955(m, a2f)
	a = m.M
	if mL == 0 {
		c = 1
		d = 890
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mL
	agB = 0
	cD = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if cD == 0 {
		jU = 890
		jV = mL
		jW = agB
		goto K
	}
	agC = *(*int32)(unsafe.Add(a, uint32(mL)))
	if 1073741823 < agC {
		goto kX
	}
	agD = agC + -1
	*(*int32)(unsafe.Add(a, uint32(mL))) = agD
	if agD != 0 {
		goto kX
	}
	m.Env.X_Py_Dealloc(m, mL)
	a = m.M
kX:
	agE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < agE {
		goto xT
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = agE + 1
xT:
	cE = Fn7959(m, cD)
	a = m.M
	if cE == 0 {
		uD = 890
		qJ = cD
		uE = agB
		goto au
	}
	agF = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < agF {
		goto kY
	}
	agG = agF + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = agG
	if agG != 0 {
		goto kY
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
kY:
	dP = Fn7960(m, cE)
	a = m.M
	if dP == 0 {
		jX = 890
		jY = cD
		jZ = 0
		j0 = cE
		goto J
	}
	tv = 890
	agH = m.G1
	agI = *(*int32)(unsafe.Add(a, uint32(agH)+uint32(_consts[348])))
	a2g = *(*int32)(unsafe.Add(a, uint32(agH)+uint32(_consts[57])))
	agJ = 0
	ba = Fn7961(m, dP, cE, agI, agI, a2g, agJ)
	a = m.M
	if ba == agJ {
		nl = tv
		nm = dP
		nn = cD
		no = cE
		goto P
	}
	if cE == cD {
		goto xU
	}
	a2h = m.G1
	a2i = m.Env.PyDict_SetItemString(m, ba, a2h+83216, cD)
	a = m.M
	if a2i < 0 {
		X = tv
		Y = dP
		Z = cD
		aa = cE
		ab = ba
		goto f
	}
xU:
	agK = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < agK {
		goto kZ
	}
	agL = agK + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = agL
	if agL != 0 {
		goto kZ
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
kZ:
	a2j = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	a2k = m.G9
	agM = m.G1
	agN = *(*int32)(unsafe.Add(a, uint32(agM)+uint32(_consts[349])))
	agO = *(*int32)(unsafe.Add(a, uint32(agM)+uint32(_consts[69])))
	if a2j != a2k {
		goto xV
	}
	a2l = m.Env.PyDict_SetItem(m, ba, agO, agN)
	a = m.M
	agP = a2l
xW:
	agQ = 0
	if agQ <= agP {
		goto xX
	}
	L = 891
	N = dP
	O = agQ
	P = cE
	Q = ba
	goto e
xV:
	a2m = m.Env.PyObject_SetItem(m, ba, agO, agN)
	a = m.M
	agP = a2m
	goto xW
xX:
	pd = m.G1
	agR = 0
	a2n = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[350])))
	a2o = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[57])))
	a2p = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[1])))
	a2q = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[351])))
	mM = Fn7957(m, pd+739632, agR, a2n, a2o, a2p, a2q)
	a = m.M
	if mM == agR {
		goto dN
	}
	a2r = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mM
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	a2s = m.G1
	a2t = *(*int32)(unsafe.Add(a, uint32(a2s)+uint32(_consts[83])))
	iv = Fn7958(m, a2t, b+100, -2147483647)
	a = m.M
	agS = *(*int32)(unsafe.Add(a, uint32(mM)))
	if 1073741823 < agS {
		goto k0
	}
	agT = agS + -1
	*(*int32)(unsafe.Add(a, uint32(mM))) = agT
	if agT != 0 {
		goto k0
	}
	m.Env.X_Py_Dealloc(m, mM)
	a = m.M
k0:
	if iv == 0 {
		goto dN
	}
	a2u = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	a2v = m.G9
	a2w = m.G1
	agU = *(*int32)(unsafe.Add(a, uint32(a2w)+uint32(_consts[352])))
	if a2u != a2v {
		goto xY
	}
	a2x = m.Env.PyDict_SetItem(m, ba, agU, iv)
	a = m.M
	agV = a2x
xZ:
	if 0 <= agV {
		goto x0
	}
	agW = 0
	y = 893
	z = dP
	A = iv
	B = agW
	C = cE
	D = agW
	E = ba
	goto d
xY:
	a2y = m.Env.PyObject_SetItem(m, ba, agU, iv)
	a = m.M
	agV = a2y
	goto xZ
x0:
	agX = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < agX {
		goto k1
	}
	agY = agX + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = agY
	if agY != 0 {
		goto k1
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
k1:
	a2z = m.G1
	a2A = *(*int32)(unsafe.Add(a, uint32(a2z)+uint32(_consts[348])))
	iw = Fn7962(m, dP, a2A, cE, ba)
	a = m.M
	if iw == 0 {
		L = tv
		N = dP
		O = 0
		P = cE
		Q = ba
		goto e
	}
	a2B = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iw)
	a = m.M
	agZ = m.G1
	a2C = *(*int32)(unsafe.Add(a, uint32(agZ)+uint32(_consts[1])))
	a2D = *(*int32)(unsafe.Add(a, uint32(agZ)+uint32(_consts[348])))
	a2E = m.Env.PyDict_SetItem(m, a2C, a2D, iw)
	a = m.M
	if !(0 <= a2E) {
		ag0 = 0
		y = tv
		z = dP
		A = iw
		B = ag0
		C = cE
		D = ag0
		E = ba
		goto d
	}
	ag1 = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < ag1 {
		goto k2
	}
	ag2 = ag1 + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = ag2
	if ag2 != 0 {
		goto k2
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
k2:
	ag3 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ag3 {
		goto k3
	}
	ag4 = ag3 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ag4
	if ag4 != 0 {
		goto k3
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
k3:
	ag5 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < ag5 {
		goto k4
	}
	ag6 = ag5 + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = ag6
	if ag6 != 0 {
		goto k4
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
k4:
	ag7 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ag7 {
		goto k5
	}
	ag8 = ag7 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = ag8
	if ag8 != 0 {
		goto k5
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
k5:
	a2F = m.G1
	a2G = *(*int32)(unsafe.Add(a, uint32(a2F)+uint32(_consts[68])))
	mN = Fn7955(m, a2G)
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
	ag9 = *(*int32)(unsafe.Add(a, uint32(mN)))
	if 1073741823 < ag9 {
		goto k6
	}
	aha = ag9 + -1
	*(*int32)(unsafe.Add(a, uint32(mN))) = aha
	if aha != 0 {
		goto k6
	}
	m.Env.X_Py_Dealloc(m, mN)
	a = m.M
k6:
	ahb = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ahb {
		goto x1
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = ahb + 1
x1:
	tw = 897
	df = Fn7959(m, cF)
	a = m.M
	if df == 0 {
		as5 = tw
		yP = cF
		goto dL
	}
	ahc = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ahc {
		goto k7
	}
	ahd = ahc + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ahd
	if ahd != 0 {
		goto k7
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
k7:
	eA = Fn7960(m, df)
	a = m.M
	if eA == 0 {
		as1 = tw
		as2 = cF
		as3 = df
		goto dM
	}
	ahe = m.G1
	ahf = *(*int32)(unsafe.Add(a, uint32(ahe)+uint32(_consts[353])))
	a2H = *(*int32)(unsafe.Add(a, uint32(ahe)+uint32(_consts[57])))
	ahg = 0
	dQ = Fn7961(m, eA, df, ahf, ahf, a2H, ahg)
	a = m.M
	if dQ == ahg {
		dj = tw
		dk = cF
		dl = eA
		dm = df
		goto q
	}
	if df == cF {
		goto x2
	}
	a2I = m.G1
	a2J = m.Env.PyDict_SetItemString(m, dQ, a2I+83216, cF)
	a = m.M
	if a2J < 0 {
		eD = tw
		eE = cF
		eF = dQ
		eG = eA
		eH = df
		goto w
	}
x2:
	ahh = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ahh {
		goto k8
	}
	ahi = ahh + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ahi
	if ahi != 0 {
		goto k8
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
k8:
	a2K = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	a2L = m.G9
	ahj = m.G1
	ahk = *(*int32)(unsafe.Add(a, uint32(ahj)+uint32(_consts[354])))
	ahl = *(*int32)(unsafe.Add(a, uint32(ahj)+uint32(_consts[69])))
	if a2K != a2L {
		goto x3
	}
	a2M = m.Env.PyDict_SetItem(m, dQ, ahl, ahk)
	a = m.M
	ahm = a2M
x4:
	xP = 0
	if xP <= ahm {
		goto x5
	}
	bR = 898
	bS = dQ
	bT = eA
	bU = xP
	bV = df
	goto j
x3:
	a2N = m.Env.PyObject_SetItem(m, dQ, ahl, ahk)
	a = m.M
	ahm = a2N
	goto x4
x5:
	a2O = m.G1
	a2P = *(*int32)(unsafe.Add(a, uint32(a2O)+uint32(_consts[353])))
	ix = Fn7962(m, eA, a2P, df, dQ)
	a = m.M
	if ix == 0 {
		bR = 897
		bS = dQ
		bT = eA
		bU = xP
		bV = df
		goto j
	}
	a2Q = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ix)
	a = m.M
	ahn = 0
	aho = m.G1
	a2R = *(*int32)(unsafe.Add(a, uint32(aho)+uint32(_consts[1])))
	a2S = *(*int32)(unsafe.Add(a, uint32(aho)+uint32(_consts[353])))
	a2T = m.Env.PyDict_SetItem(m, a2R, a2S, ix)
	a = m.M
	if !(ahn <= a2T) {
		ea = 897
		eb = ix
		ec = dQ
		ed = eA
		ee = ahn
		ef = df
		goto t
	}
	ahp = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < ahp {
		goto k9
	}
	ahq = ahp + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = ahq
	if ahq != 0 {
		goto k9
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
k9:
	ahr = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < ahr {
		goto la
	}
	ahs = ahr + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = ahs
	if ahs != 0 {
		goto la
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
la:
	aht = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < aht {
		goto lb
	}
	ahu = aht + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = ahu
	if ahu != 0 {
		goto lb
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
lb:
	ahv = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < ahv {
		goto lc
	}
	ahw = ahv + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = ahw
	if ahw != 0 {
		goto lc
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
lc:
	a2U = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a2U
	bJ = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if bJ == 0 {
		c = 1
		d = 905
		goto a
	}
	ahx = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ahx {
		goto x6
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ahx + 1
x6:
	J = Fn7959(m, bJ)
	a = m.M
	if J == 0 {
		ahy = 0
		nx = 905
		ny = bJ
		nz = ahy
		nA = bJ
		nB = ahy
		goto R
	}
	ahz = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ahz {
		goto ld
	}
	ahA = ahz + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ahA
	if ahA != 0 {
		goto ld
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ld:
	S = Fn7960(m, J)
	a = m.M
	if S == 0 {
		vp = 905
		vq = J
		vr = bJ
		vs = 0
		goto aC
	}
	ahB = 0
	ahC = m.G1
	ahD = *(*int32)(unsafe.Add(a, uint32(ahC)+uint32(_consts[355])))
	a2V = *(*int32)(unsafe.Add(a, uint32(ahC)+uint32(_consts[57])))
	p = Fn7961(m, S, J, ahD, ahD, a2V, ahB)
	a = m.M
	if p == 0 {
		eY = 905
		eZ = J
		e0 = bJ
		e1 = 0
		e2 = S
		e3 = ahB
		goto z
	}
	if J == bJ {
		goto x7
	}
	ahE = 0
	a2W = m.G1
	a2X = m.Env.PyDict_SetItemString(m, p, a2W+83216, bJ)
	a = m.M
	if !(ahE <= a2X) {
		xQ = 0
		f = 905
		e = p
		g = J
		h = xQ
		i = xQ
		j = S
		k = xQ
		l = ahE
		n = bJ
		goto b
	}
x7:
	ahF = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ahF {
		goto le
	}
	ahG = ahF + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ahG
	if ahG != 0 {
		goto le
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
le:
	xR = 905
	ahH = 0
	V = m.Env.PyList_New(m, ahH)
	a = m.M
	if V == ahH {
		nl = xR
		nm = p
		nn = J
		no = S
		goto P
	}
	a2Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a2Z = m.G9
	a20 = m.G1
	ahI = *(*int32)(unsafe.Add(a, uint32(a20)+uint32(_consts[91])))
	if a2Y != a2Z {
		goto x8
	}
	a21 = m.G31
	a22 = m.Env.PyDict_SetItem(m, p, ahI, a21)
	a = m.M
	ahJ = a22
x9:
	ahK = 0
	if ahK <= ahJ {
		goto ya
	}
	ea = 907
	eb = p
	ec = J
	ed = S
	ee = ahK
	ef = V
	goto t
x8:
	a23 = m.G31
	a24 = m.Env.PyObject_SetItem(m, p, ahI, a23)
	a = m.M
	ahJ = a24
	goto x9
ya:
	a25 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a26 = m.G9
	a27 = m.G1
	ahL = *(*int32)(unsafe.Add(a, uint32(a27)+uint32(_consts[71])))
	if a25 != a26 {
		goto yb
	}
	a28 = m.G31
	a29 = m.Env.PyDict_SetItem(m, p, ahL, a28)
	a = m.M
	ahM = a29
yc:
	ahN = 0
	if ahN <= ahM {
		goto yd
	}
	ea = 908
	eb = p
	ec = J
	ed = S
	ee = ahN
	ef = V
	goto t
yb:
	a3a = m.G31
	a3b = m.Env.PyObject_SetItem(m, p, ahL, a3a)
	a = m.M
	ahM = a3b
	goto yc
yd:
	a3c = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a3d = m.G9
	a3e = m.G1
	ahO = *(*int32)(unsafe.Add(a, uint32(a3e)+uint32(_consts[70])))
	if a3c != a3d {
		goto ye
	}
	a3f = m.G31
	a3g = m.Env.PyDict_SetItem(m, p, ahO, a3f)
	a = m.M
	ahP = a3g
yf:
	xS = 0
	if xS <= ahP {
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
	a3h = m.G31
	a3i = m.Env.PyObject_SetItem(m, p, ahO, a3h)
	a = m.M
	ahP = a3i
	goto yf
yg:
	pe = m.G1
	a3j = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[356])))
	a3k = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[57])))
	a3l = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[1])))
	a3m = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[357])))
	fD = Fn7957(m, pe+739648, 1, a3j, a3k, a3l, a3m)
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
	a3n = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fD)
	a = m.M
	a3o = m.Env.PyList_Append(m, V, fD)
	a = m.M
	a3p = m.G1
	a3q = *(*int32)(unsafe.Add(a, uint32(a3p)+uint32(_consts[358])))
	a3r = Fn7964(m, p, a3q, fD)
	a = m.M
	if !(0 <= a3r) {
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
	ahQ = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < ahQ {
		goto lf
	}
	ahR = ahQ + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = ahR
	if ahR != 0 {
		goto lf
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
lf:
	pf = m.G1
	a3s = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[359])))
	a3t = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[57])))
	a3u = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[1])))
	a3v = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[360])))
	fa = Fn7957(m, pf+739664, 0, a3s, a3t, a3u, a3v)
	a = m.M
	if fa == 0 {
		X = 917
		Y = p
		Z = J
		aa = S
		ab = V
		goto f
	}
	a3w = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fa)
	a = m.M
	a3x = m.Env.PyList_Append(m, V, fa)
	a = m.M
	a3y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a3z = m.G9
	a3A = m.G1
	ahS = *(*int32)(unsafe.Add(a, uint32(a3A)+uint32(_consts[80])))
	if a3y != a3z {
		goto yh
	}
	a3B = m.Env.PyDict_SetItem(m, p, ahS, fa)
	a = m.M
	ahT = a3B
yi:
	if 0 <= ahT {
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
	a3C = m.Env.PyObject_SetItem(m, p, ahS, fa)
	a = m.M
	ahT = a3C
	goto yi
yj:
	ahU = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < ahU {
		goto lg
	}
	ahV = ahU + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = ahV
	if ahV != 0 {
		goto lg
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
lg:
	pg = m.G1
	a3D = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[361])))
	a3E = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[57])))
	a3F = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[1])))
	a3G = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[362])))
	fE = Fn7957(m, pg+739680, 0, a3D, a3E, a3F, a3G)
	a = m.M
	if fE == 0 {
		X = 920
		Y = p
		Z = J
		aa = S
		ab = V
		goto f
	}
	a3H = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fE)
	a = m.M
	a3I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a3J = m.G9
	a3K = m.G1
	ahW = *(*int32)(unsafe.Add(a, uint32(a3K)+uint32(_consts[104])))
	if a3I != a3J {
		goto yk
	}
	a3L = m.Env.PyDict_SetItem(m, p, ahW, fE)
	a = m.M
	ahX = a3L
yl:
	if 0 <= ahX {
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
	a3M = m.Env.PyObject_SetItem(m, p, ahW, fE)
	a = m.M
	ahX = a3M
	goto yl
ym:
	ahY = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < ahY {
		goto lh
	}
	ahZ = ahY + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = ahZ
	if ahZ != 0 {
		goto lh
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
lh:
	ph = m.G1
	ah0 = 0
	a3N = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[363])))
	a3O = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[57])))
	a3P = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[1])))
	a3Q = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[364])))
	mO = Fn7957(m, ph+739696, ah0, a3N, a3O, a3P, a3Q)
	a = m.M
	if mO == ah0 {
		goto dO
	}
	a3R = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mO
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	a3S = m.G1
	a3T = *(*int32)(unsafe.Add(a, uint32(a3S)+uint32(_consts[83])))
	iy = Fn7958(m, a3T, b+100, -2147483647)
	a = m.M
	ah1 = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < ah1 {
		goto li
	}
	ah2 = ah1 + -1
	*(*int32)(unsafe.Add(a, uint32(mO))) = ah2
	if ah2 != 0 {
		goto li
	}
	m.Env.X_Py_Dealloc(m, mO)
	a = m.M
li:
	if iy == 0 {
		goto dO
	}
	a3U = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a3V = m.G9
	a3W = m.G1
	ah3 = *(*int32)(unsafe.Add(a, uint32(a3W)+uint32(_consts[87])))
	if a3U != a3V {
		goto yn
	}
	a3X = m.Env.PyDict_SetItem(m, p, ah3, iy)
	a = m.M
	ah4 = a3X
yo:
	if 0 <= ah4 {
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
	a3Y = m.Env.PyObject_SetItem(m, p, ah3, iy)
	a = m.M
	ah4 = a3Y
	goto yo
yp:
	ah5 = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < ah5 {
		goto lj
	}
	ah6 = ah5 + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = ah6
	if ah6 != 0 {
		goto lj
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
lj:
	pi = m.G1
	a3Z = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[365])))
	a30 = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[57])))
	a31 = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[1])))
	a32 = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[366])))
	eS = Fn7957(m, pi+739712, 0, a3Z, a30, a31, a32)
	a = m.M
	if eS == 0 {
		X = 927
		Y = p
		Z = J
		aa = S
		ab = V
		goto f
	}
	a33 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eS)
	a = m.M
	a34 = m.Env.PyList_Append(m, V, eS)
	a = m.M
	a35 = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(a35)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(eS)+64)) = xY
	ah7 = *(*int32)(unsafe.Add(a, uint32(xY)))
	if 1073741823 < ah7 {
		goto yq
	}
	*(*int32)(unsafe.Add(a, uint32(xY))) = ah7 + 1
yq:
	a36 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a37 = m.G9
	a38 = m.G1
	ah8 = *(*int32)(unsafe.Add(a, uint32(a38)+uint32(_consts[110])))
	if a36 != a37 {
		goto yr
	}
	a39 = m.Env.PyDict_SetItem(m, p, ah8, eS)
	a = m.M
	ah9 = a39
ys:
	if 0 <= ah9 {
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
	a4a = m.Env.PyObject_SetItem(m, p, ah8, eS)
	a = m.M
	ah9 = a4a
	goto ys
yt:
	aia = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < aia {
		goto lk
	}
	aib = aia + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = aib
	if aib != 0 {
		goto lk
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
lk:
	pj = m.G1
	a4b = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[367])))
	a4c = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[57])))
	a4d = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[1])))
	a4e = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[368])))
	fF = Fn7957(m, pj+739728, 0, a4b, a4c, a4d, a4e)
	a = m.M
	if fF == 0 {
		X = 936
		Y = p
		Z = J
		aa = S
		ab = V
		goto f
	}
	a4f = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fF)
	a = m.M
	a4g = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a4h = m.G9
	a4i = m.G1
	aic = *(*int32)(unsafe.Add(a, uint32(a4i)+uint32(_consts[369])))
	if a4g != a4h {
		goto yu
	}
	a4j = m.Env.PyDict_SetItem(m, p, aic, fF)
	a = m.M
	aid = a4j
yv:
	if 0 <= aid {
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
	a4k = m.Env.PyObject_SetItem(m, p, aic, fF)
	a = m.M
	aid = a4k
	goto yv
yw:
	aie = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < aie {
		goto ll
	}
	aif = aie + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = aif
	if aif != 0 {
		goto ll
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
ll:
	pk = m.G1
	aig = 0
	a4l = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[370])))
	a4m = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[57])))
	a4n = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[1])))
	a4o = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[371])))
	mP = Fn7957(m, pk+739744, aig, a4l, a4m, a4n, a4o)
	a = m.M
	if mP == aig {
		goto dP
	}
	a4p = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mP
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	a4q = m.G1
	a4r = *(*int32)(unsafe.Add(a, uint32(a4q)+uint32(_consts[83])))
	iz = Fn7958(m, a4r, b+100, -2147483647)
	a = m.M
	aih = *(*int32)(unsafe.Add(a, uint32(mP)))
	if 1073741823 < aih {
		goto lm
	}
	aii = aih + -1
	*(*int32)(unsafe.Add(a, uint32(mP))) = aii
	if aii != 0 {
		goto lm
	}
	m.Env.X_Py_Dealloc(m, mP)
	a = m.M
lm:
	if iz == 0 {
		goto dP
	}
	a4s = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a4t = m.G9
	a4u = m.G1
	aij = *(*int32)(unsafe.Add(a, uint32(a4u)+uint32(_consts[94])))
	if a4s != a4t {
		goto yx
	}
	a4v = m.Env.PyDict_SetItem(m, p, aij, iz)
	a = m.M
	aik = a4v
yy:
	if 0 <= aik {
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
	a4w = m.Env.PyObject_SetItem(m, p, aij, iz)
	a = m.M
	aik = a4w
	goto yy
yz:
	ail = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < ail {
		goto ln
	}
	aim = ail + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = aim
	if aim != 0 {
		goto ln
	}
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
ln:
	pl = m.G1
	a4x = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[372])))
	a4y = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[57])))
	a4z = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[1])))
	a4A = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[373])))
	fG = Fn7957(m, pl+739760, 0, a4x, a4y, a4z, a4A)
	a = m.M
	if fG == 0 {
		X = 944
		Y = p
		Z = J
		aa = S
		ab = V
		goto f
	}
	a4B = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fG)
	a = m.M
	a4C = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a4D = m.G9
	a4E = m.G1
	ain = *(*int32)(unsafe.Add(a, uint32(a4E)+uint32(_consts[97])))
	if a4C != a4D {
		goto yA
	}
	a4F = m.Env.PyDict_SetItem(m, p, ain, fG)
	a = m.M
	aio = a4F
yB:
	if 0 <= aio {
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
	a4G = m.Env.PyObject_SetItem(m, p, ain, fG)
	a = m.M
	aio = a4G
	goto yB
yC:
	aip = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < aip {
		goto lo
	}
	aiq = aip + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = aiq
	if aiq != 0 {
		goto lo
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
lo:
	pm = m.G1
	a4H = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[374])))
	a4I = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[57])))
	a4J = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[1])))
	a4K = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[375])))
	fH = Fn7957(m, pm+739776, 0, a4H, a4I, a4J, a4K)
	a = m.M
	if fH == 0 {
		X = 947
		Y = p
		Z = J
		aa = S
		ab = V
		goto f
	}
	a4L = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fH)
	a = m.M
	a4M = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a4N = m.G9
	a4O = m.G1
	air = *(*int32)(unsafe.Add(a, uint32(a4O)+uint32(_consts[376])))
	if a4M != a4N {
		goto yD
	}
	a4P = m.Env.PyDict_SetItem(m, p, air, fH)
	a = m.M
	ais = a4P
yE:
	if 0 <= ais {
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
	a4Q = m.Env.PyObject_SetItem(m, p, air, fH)
	a = m.M
	ais = a4Q
	goto yE
yF:
	ait = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < ait {
		goto lp
	}
	aiu = ait + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = aiu
	if aiu != 0 {
		goto lp
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
lp:
	a4R = m.G1
	a4S = *(*int32)(unsafe.Add(a, uint32(a4R)+uint32(_consts[355])))
	fI = Fn7962(m, S, a4S, J, p)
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
	a4T = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fI)
	a = m.M
	Fn7963(m, V, fI)
	a = m.M
	aiv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aiv {
		goto lq
	}
	aiw = aiv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aiw
	if aiw != 0 {
		goto lq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
lq:
	aix = m.G1
	a4U = *(*int32)(unsafe.Add(a, uint32(aix)+uint32(_consts[1])))
	a4V = *(*int32)(unsafe.Add(a, uint32(aix)+uint32(_consts[355])))
	a4W = m.Env.PyDict_SetItem(m, a4U, a4V, fI)
	a = m.M
	if !(0 <= a4W) {
		aiy = 0
		eI = xR
		eJ = p
		eK = J
		eL = aiy
		eM = S
		eN = aiy
		eO = fI
		goto v
	}
	aiz = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < aiz {
		goto lr
	}
	aiA = aiz + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = aiA
	if aiA != 0 {
		goto lr
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
lr:
	aiB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aiB {
		goto ls
	}
	aiC = aiB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aiC
	if aiC != 0 {
		goto ls
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ls:
	aiD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aiD {
		goto lt
	}
	aiE = aiD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aiE
	if aiE != 0 {
		goto lt
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
lt:
	aiF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aiF {
		goto lu
	}
	aiG = aiF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aiG
	if aiG != 0 {
		goto lu
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
lu:
	a4X = m.G1
	a4Y = *(*int32)(unsafe.Add(a, uint32(a4X)+uint32(_consts[355])))
	mQ = Fn7955(m, a4Y)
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
	aiH = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if 1073741823 < aiH {
		goto lv
	}
	aiI = aiH + -1
	*(*int32)(unsafe.Add(a, uint32(mQ))) = aiI
	if aiI != 0 {
		goto lv
	}
	m.Env.X_Py_Dealloc(m, mQ)
	a = m.M
lv:
	aiJ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aiJ {
		goto yG
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = aiJ + 1
yG:
	bL = Fn7959(m, bK)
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
	aiK = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aiK {
		goto lw
	}
	aiL = aiK + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = aiL
	if aiL != 0 {
		goto lw
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
lw:
	pn = 951
	dg = Fn7960(m, bL)
	a = m.M
	if dg == 0 {
		asX = pn
		asY = bL
		asZ = bK
		goto dQ
	}
	x5 = 0
	aiM = m.G1
	aiN = *(*int32)(unsafe.Add(a, uint32(aiM)+uint32(_consts[377])))
	a4Z = *(*int32)(unsafe.Add(a, uint32(aiM)+uint32(_consts[57])))
	aQ = Fn7961(m, dg, bL, aiN, aiN, a4Z, x5)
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
	a40 = m.G1
	a41 = m.Env.PyDict_SetItemString(m, aQ, a40+83216, bK)
	a = m.M
	if a41 < 0 {
		jP = pn
		jQ = bL
		jR = dg
		jS = bK
		jT = aQ
		goto L
	}
yH:
	aiO = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aiO {
		goto lx
	}
	aiP = aiO + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = aiP
	if aiP != 0 {
		goto lx
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
lx:
	x6 = 0
	po = m.G1
	a42 = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[378])))
	a43 = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[57])))
	a44 = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[1])))
	a45 = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[379])))
	mR = Fn7957(m, po+739792, x6, a42, a43, a44, a45)
	a = m.M
	if mR == x6 {
		asW = x6
		goto dR
	}
	a46 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mR
	aiQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aiQ
	a47 = m.G1
	a48 = *(*int32)(unsafe.Add(a, uint32(a47)+uint32(_consts[83])))
	iA = Fn7958(m, a48, b+100, -2147483647)
	a = m.M
	aiR = *(*int32)(unsafe.Add(a, uint32(mR)))
	if 1073741823 < aiR {
		goto ly
	}
	aiS = aiR + -1
	*(*int32)(unsafe.Add(a, uint32(mR))) = aiS
	if aiS != 0 {
		goto ly
	}
	m.Env.X_Py_Dealloc(m, mR)
	a = m.M
ly:
	if iA == 0 {
		asW = aiQ
		goto dR
	}
	a49 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	a5a = m.G9
	a5b = m.G1
	aiT = *(*int32)(unsafe.Add(a, uint32(a5b)+uint32(_consts[84])))
	if a49 != a5a {
		goto yI
	}
	a5c = m.Env.PyDict_SetItem(m, aQ, aiT, iA)
	a = m.M
	aiU = a5c
yJ:
	if 0 <= aiU {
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
	a5d = m.Env.PyObject_SetItem(m, aQ, aiT, iA)
	a = m.M
	aiU = a5d
	goto yJ
yK:
	aiV = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < aiV {
		goto lz
	}
	aiW = aiV + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = aiW
	if aiW != 0 {
		goto lz
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
lz:
	aiX = 0
	pp = m.G1
	a5e = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[380])))
	a5f = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[57])))
	a5g = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[1])))
	a5h = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[381])))
	fJ = Fn7957(m, pp+739808, aiX, a5e, a5f, a5g, a5h)
	a = m.M
	if fJ == 0 {
		jP = 957
		jQ = bL
		jR = dg
		jS = aiX
		jT = aQ
		goto L
	}
	a5i = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fJ)
	a = m.M
	a5j = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	a5k = m.G9
	a5l = m.G1
	aiY = *(*int32)(unsafe.Add(a, uint32(a5l)+uint32(_consts[90])))
	if a5j != a5k {
		goto yL
	}
	a5m = m.Env.PyDict_SetItem(m, aQ, aiY, fJ)
	a = m.M
	aiZ = a5m
yM:
	if 0 <= aiZ {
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
	a5n = m.Env.PyObject_SetItem(m, aQ, aiY, fJ)
	a = m.M
	aiZ = a5n
	goto yM
yN:
	ai0 = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < ai0 {
		goto lA
	}
	ai1 = ai0 + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = ai1
	if ai1 != 0 {
		goto lA
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
lA:
	a5o = m.G1
	a5p = *(*int32)(unsafe.Add(a, uint32(a5o)+uint32(_consts[377])))
	iB = Fn7962(m, dg, a5p, bL, aQ)
	a = m.M
	if iB == 0 {
		asS = pn
		asT = bL
		asU = dg
		asV = aQ
		goto dS
	}
	a5q = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iB)
	a = m.M
	ai2 = m.G1
	a5r = *(*int32)(unsafe.Add(a, uint32(ai2)+uint32(_consts[1])))
	a5s = *(*int32)(unsafe.Add(a, uint32(ai2)+uint32(_consts[377])))
	a5t = m.Env.PyDict_SetItem(m, a5r, a5s, iB)
	a = m.M
	if !(0 <= a5t) {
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
	ai3 = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < ai3 {
		goto lB
	}
	ai4 = ai3 + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = ai4
	if ai4 != 0 {
		goto lB
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
lB:
	ai5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ai5 {
		goto lC
	}
	ai6 = ai5 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ai6
	if ai6 != 0 {
		goto lC
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
lC:
	ai7 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < ai7 {
		goto lD
	}
	ai8 = ai7 + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = ai8
	if ai8 != 0 {
		goto lD
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
lD:
	ai9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ai9 {
		goto lE
	}
	aja = ai9 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = aja
	if aja != 0 {
		goto lE
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
lE:
	a5u = m.G1
	a5v = *(*int32)(unsafe.Add(a, uint32(a5u)+uint32(_consts[355])))
	mS = Fn7955(m, a5v)
	a = m.M
	if mS == 0 {
		c = 1
		d = 961
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mS
	ajb = 0
	bM = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if bM == 0 {
		ajc = 0
		yp = 961
		yq = mS
		yr = ajc
		ys = ajb
		yt = ajc
		goto iO
	}
	ajd = *(*int32)(unsafe.Add(a, uint32(mS)))
	if 1073741823 < ajd {
		goto lF
	}
	aje = ajd + -1
	*(*int32)(unsafe.Add(a, uint32(mS))) = aje
	if aje != 0 {
		goto lF
	}
	m.Env.X_Py_Dealloc(m, mS)
	a = m.M
lF:
	ajf = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ajf {
		goto yO
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = ajf + 1
yO:
	bN = Fn7959(m, bM)
	a = m.M
	if bN == 0 {
		pq = 0
		f = 961
		e = bM
		g = bM
		h = pq
		i = pq
		j = ajb
		k = pq
		l = pq
		n = pq
		goto b
	}
	ajg = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ajg {
		goto lG
	}
	ajh = ajg + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ajh
	if ajh != 0 {
		goto lG
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
lG:
	dh = Fn7960(m, bN)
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
	aji = m.G1
	ajj = *(*int32)(unsafe.Add(a, uint32(aji)+uint32(_consts[382])))
	a5w = *(*int32)(unsafe.Add(a, uint32(aji)+uint32(_consts[57])))
	aR = Fn7961(m, dh, bN, ajj, ajj, a5w, 0)
	a = m.M
	if aR == 0 {
		ajk = 0
		gp = tB
		gq = dh
		gr = bM
		gs = ajk
		gt = ajk
		gu = bN
		goto E
	}
	if bN == bM {
		goto yP
	}
	a5x = m.G1
	a5y = m.Env.PyDict_SetItemString(m, aR, a5x+83216, bM)
	a = m.M
	if a5y < 0 {
		jP = tB
		jQ = dh
		jR = bM
		jS = aR
		jT = bN
		goto L
	}
yP:
	ajl = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ajl {
		goto lH
	}
	ajm = ajl + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ajm
	if ajm != 0 {
		goto lH
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
lH:
	pr = m.G1
	ajn = 0
	a5z = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[383])))
	a5A = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[57])))
	a5B = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[1])))
	a5C = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[384])))
	mT = Fn7957(m, pr+739824, ajn, a5z, a5A, a5B, a5C)
	a = m.M
	if mT == ajn {
		goto dT
	}
	a5D = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mT
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	a5E = m.G1
	a5F = *(*int32)(unsafe.Add(a, uint32(a5E)+uint32(_consts[83])))
	iC = Fn7958(m, a5F, b+100, -2147483647)
	a = m.M
	ajo = *(*int32)(unsafe.Add(a, uint32(mT)))
	if 1073741823 < ajo {
		goto lI
	}
	ajp = ajo + -1
	*(*int32)(unsafe.Add(a, uint32(mT))) = ajp
	if ajp != 0 {
		goto lI
	}
	m.Env.X_Py_Dealloc(m, mT)
	a = m.M
lI:
	if iC == 0 {
		goto dT
	}
	a5G = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	a5H = m.G9
	a5I = m.G1
	ajq = *(*int32)(unsafe.Add(a, uint32(a5I)+uint32(_consts[84])))
	if a5G != a5H {
		goto yQ
	}
	a5J = m.Env.PyDict_SetItem(m, aR, ajq, iC)
	a = m.M
	ajr = a5J
yR:
	if 0 <= ajr {
		goto yS
	}
	ajs = 0
	eI = 963
	eJ = dh
	eK = iC
	eL = ajs
	eM = aR
	eN = ajs
	eO = bN
	goto v
yQ:
	a5K = m.Env.PyObject_SetItem(m, aR, ajq, iC)
	a = m.M
	ajr = a5K
	goto yR
yS:
	ajt = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < ajt {
		goto lJ
	}
	aju = ajt + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = aju
	if aju != 0 {
		goto lJ
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
lJ:
	ps = m.G1
	a5L = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[385])))
	a5M = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[57])))
	a5N = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[1])))
	a5O = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[386])))
	fK = Fn7957(m, ps+739840, 0, a5L, a5M, a5N, a5O)
	a = m.M
	if fK == 0 {
		yJ = 967
		yK = dh
		yL = aR
		yM = bN
		goto aS
	}
	a5P = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fK)
	a = m.M
	a5Q = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	a5R = m.G9
	a5S = m.G1
	ajv = *(*int32)(unsafe.Add(a, uint32(a5S)+uint32(_consts[90])))
	if a5Q != a5R {
		goto yT
	}
	a5T = m.Env.PyDict_SetItem(m, aR, ajv, fK)
	a = m.M
	ajw = a5T
yU:
	if 0 <= ajw {
		goto yV
	}
	ajx = 0
	eI = 967
	eJ = dh
	eK = fK
	eL = ajx
	eM = aR
	eN = ajx
	eO = bN
	goto v
yT:
	a5U = m.Env.PyObject_SetItem(m, aR, ajv, fK)
	a = m.M
	ajw = a5U
	goto yU
yV:
	ajy = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < ajy {
		goto lK
	}
	ajz = ajy + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = ajz
	if ajz != 0 {
		goto lK
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
lK:
	a5V = m.G1
	a5W = *(*int32)(unsafe.Add(a, uint32(a5V)+uint32(_consts[382])))
	iD = Fn7962(m, dh, a5W, bN, aR)
	a = m.M
	if iD == 0 {
		qE = tB
		qF = dh
		qG = 0
		qH = aR
		qI = bN
		goto ad
	}
	a5X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iD)
	a = m.M
	ajA = m.G1
	a5Y = *(*int32)(unsafe.Add(a, uint32(ajA)+uint32(_consts[1])))
	a5Z = *(*int32)(unsafe.Add(a, uint32(ajA)+uint32(_consts[382])))
	a50 = m.Env.PyDict_SetItem(m, a5Y, a5Z, iD)
	a = m.M
	if !(0 <= a50) {
		ajB = 0
		eI = tB
		eJ = dh
		eK = iD
		eL = ajB
		eM = aR
		eN = ajB
		eO = bN
		goto v
	}
	ajC = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < ajC {
		goto lL
	}
	ajD = ajC + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = ajD
	if ajD != 0 {
		goto lL
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
lL:
	ajE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ajE {
		goto lM
	}
	ajF = ajE + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ajF
	if ajF != 0 {
		goto lM
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
lM:
	ajG = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < ajG {
		goto lN
	}
	ajH = ajG + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = ajH
	if ajH != 0 {
		goto lN
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
lN:
	ajI = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ajI {
		goto lO
	}
	ajJ = ajI + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ajJ
	if ajJ != 0 {
		goto lO
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
lO:
	a51 = m.G1
	a52 = *(*int32)(unsafe.Add(a, uint32(a51)+uint32(_consts[377])))
	mU = Fn7955(m, a52)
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
		ajK = 0
		asN = 971
		asO = ajK
		asP = ajK
		asQ = mU
		goto dV
	}
	ajL = *(*int32)(unsafe.Add(a, uint32(mU)))
	if 1073741823 < ajL {
		goto lP
	}
	ajM = ajL + -1
	*(*int32)(unsafe.Add(a, uint32(mU))) = ajM
	if ajM != 0 {
		goto lP
	}
	m.Env.X_Py_Dealloc(m, mU)
	a = m.M
lP:
	ajN = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ajN {
		goto yW
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = ajN + 1
yW:
	tC = 971
	bP = Fn7959(m, bO)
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
	ajO = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ajO {
		goto lQ
	}
	ajP = ajO + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ajP
	if ajP != 0 {
		goto lQ
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
lQ:
	di = Fn7960(m, bP)
	a = m.M
	if di == 0 {
		asX = tC
		asY = bO
		asZ = bP
		goto dQ
	}
	ajQ = m.G1
	ajR = *(*int32)(unsafe.Add(a, uint32(ajQ)+uint32(_consts[387])))
	a53 = *(*int32)(unsafe.Add(a, uint32(ajQ)+uint32(_consts[57])))
	ajS = 0
	aS = Fn7961(m, di, bP, ajR, ajR, a53, ajS)
	a = m.M
	if aS == ajS {
		yJ = tC
		yK = bO
		yL = bP
		yM = di
		goto aS
	}
	if bP == bO {
		goto yX
	}
	a54 = m.G1
	a55 = m.Env.PyDict_SetItemString(m, aS, a54+83216, bO)
	a = m.M
	if a55 < 0 {
		qE = tC
		qF = bO
		qG = aS
		qH = bP
		qI = di
		goto ad
	}
yX:
	ajT = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ajT {
		goto lR
	}
	ajU = ajT + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ajU
	if ajU != 0 {
		goto lR
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
lR:
	x8 = 0
	pt = m.G1
	a56 = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[388])))
	a57 = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[57])))
	a58 = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[1])))
	a59 = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[389])))
	mV = Fn7957(m, pt+739856, x8, a56, a57, a58, a59)
	a = m.M
	if mV == x8 {
		asR = x8
		goto dU
	}
	a6a = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mV
	ajV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ajV
	a6b = m.G1
	a6c = *(*int32)(unsafe.Add(a, uint32(a6b)+uint32(_consts[83])))
	iE = Fn7958(m, a6c, b+100, -2147483647)
	a = m.M
	ajW = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 1073741823 < ajW {
		goto lS
	}
	ajX = ajW + -1
	*(*int32)(unsafe.Add(a, uint32(mV))) = ajX
	if ajX != 0 {
		goto lS
	}
	m.Env.X_Py_Dealloc(m, mV)
	a = m.M
lS:
	if iE == 0 {
		asR = ajV
		goto dU
	}
	a6d = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	a6e = m.G9
	a6f = m.G1
	ajY = *(*int32)(unsafe.Add(a, uint32(a6f)+uint32(_consts[84])))
	if a6d != a6e {
		goto yY
	}
	a6g = m.Env.PyDict_SetItem(m, aS, ajY, iE)
	a = m.M
	ajZ = a6g
yZ:
	aj0 = 0
	if aj0 <= ajZ {
		goto y0
	}
	ea = 973
	eb = iE
	ec = aS
	ed = bP
	ee = di
	ef = aj0
	goto t
yY:
	a6h = m.Env.PyObject_SetItem(m, aS, ajY, iE)
	a = m.M
	ajZ = a6h
	goto yZ
y0:
	aj1 = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < aj1 {
		goto lT
	}
	aj2 = aj1 + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = aj2
	if aj2 != 0 {
		goto lT
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
lT:
	aj3 = 0
	pu = m.G1
	a6i = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[390])))
	a6j = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[57])))
	a6k = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[1])))
	a6l = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[391])))
	fL = Fn7957(m, pu+739872, aj3, a6i, a6j, a6k, a6l)
	a = m.M
	if fL == 0 {
		eY = 977
		eZ = aS
		e0 = aj3
		e1 = 0
		e2 = bP
		e3 = di
		goto z
	}
	a6m = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fL)
	a = m.M
	a6n = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	a6o = m.G9
	a6p = m.G1
	aj4 = *(*int32)(unsafe.Add(a, uint32(a6p)+uint32(_consts[77])))
	if a6n != a6o {
		goto y1
	}
	a6q = m.Env.PyDict_SetItem(m, aS, aj4, fL)
	a = m.M
	aj5 = a6q
y2:
	aj6 = 0
	if aj6 <= aj5 {
		goto y3
	}
	ea = 977
	eb = fL
	ec = aS
	ed = bP
	ee = di
	ef = aj6
	goto t
y1:
	a6r = m.Env.PyObject_SetItem(m, aS, aj4, fL)
	a = m.M
	aj5 = a6r
	goto y2
y3:
	aj7 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < aj7 {
		goto lU
	}
	aj8 = aj7 + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = aj8
	if aj8 != 0 {
		goto lU
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
lU:
	a6s = m.G1
	a6t = *(*int32)(unsafe.Add(a, uint32(a6s)+uint32(_consts[387])))
	iF = Fn7962(m, di, a6t, bP, aS)
	a = m.M
	if iF == 0 {
		aj9 = 0
		eY = 971
		eZ = aS
		e0 = aj9
		e1 = aj9
		e2 = bP
		e3 = di
		goto z
	}
	a6u = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iF)
	a = m.M
	aka = 0
	akb = m.G1
	a6v = *(*int32)(unsafe.Add(a, uint32(akb)+uint32(_consts[1])))
	a6w = *(*int32)(unsafe.Add(a, uint32(akb)+uint32(_consts[387])))
	a6x = m.Env.PyDict_SetItem(m, a6v, a6w, iF)
	a = m.M
	if !(aka <= a6x) {
		ea = 971
		eb = iF
		ec = aS
		ed = bP
		ee = di
		ef = aka
		goto t
	}
	akc = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < akc {
		goto lV
	}
	akd = akc + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = akd
	if akd != 0 {
		goto lV
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
lV:
	ake = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ake {
		goto lW
	}
	akf = ake + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = akf
	if akf != 0 {
		goto lW
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
lW:
	akg = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < akg {
		goto lX
	}
	akh = akg + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = akh
	if akh != 0 {
		goto lX
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
lX:
	aki = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < aki {
		goto lY
	}
	akj = aki + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = akj
	if akj != 0 {
		goto lY
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
lY:
	a6y = m.G1
	a6z = *(*int32)(unsafe.Add(a, uint32(a6y)+uint32(_consts[30])))
	fM = Fn7955(m, a6z)
	a = m.M
	if fM == 0 {
		c = 1
		d = 981
		goto a
	}
	a6A = m.G1
	akk = *(*int32)(unsafe.Add(a, uint32(a6A)+uint32(_consts[392])))
	a6B = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	akl = *(*int32)(unsafe.Add(a, uint32(a6B)+72))
	if akl == 0 {
		goto y4
	}
	a6C = m.T0[akl].(func(*base.Module, int32, int32) int32)(m, fM, akk)
	a = m.M
	iG = a6C
y5:
	if iG != 0 {
		goto y6
	}
	eW = 981
	eX = fM
	goto y
y4:
	a6D = m.Env.PyObject_GetAttr(m, fM, akk)
	a = m.M
	iG = a6D
	goto y5
y6:
	akm = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < akm {
		goto lZ
	}
	akn = akm + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = akn
	if akn != 0 {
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
	ako = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < ako {
		goto l0
	}
	akp = ako + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = akp
	if akp != 0 {
		goto l0
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
l0:
	akq = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < akq {
		goto y7
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = akq + 1
y7:
	x9 = 981
	dR = Fn7959(m, bQ)
	a = m.M
	if dR == 0 {
		akr = 0
		nx = x9
		ny = akr
		nz = akr
		nA = bQ
		nB = bQ
		goto R
	}
	aks = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aks {
		goto l1
	}
	akt = aks + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = akt
	if akt != 0 {
		goto l1
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
l1:
	ya = 0
	eT = Fn7960(m, dR)
	a = m.M
	if eT == ya {
		jX = x9
		jY = dR
		jZ = ya
		j0 = bQ
		goto J
	}
	yb = m.G1
	aku = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[393])))
	a6E = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[57])))
	a6F = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[394])))
	fb = Fn7961(m, eT, dR, aku, aku, a6E, a6F)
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
	akv = 0
	a6G = m.G1
	a6H = m.Env.PyDict_SetItemString(m, fb, a6G+83216, bQ)
	a = m.M
	if !(akv <= a6H) {
		ea = 981
		eb = fb
		ec = dR
		ed = bQ
		ee = eT
		ef = akv
		goto t
	}
y8:
	akw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < akw {
		goto l2
	}
	akx = akw + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = akx
	if akx != 0 {
		goto l2
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
l2:
	aky = 981
	a6I = m.G1
	a6J = *(*int32)(unsafe.Add(a, uint32(a6I)+uint32(_consts[393])))
	iH = Fn7962(m, eT, a6J, dR, fb)
	a = m.M
	if iH == 0 {
		asS = aky
		asT = fb
		asU = dR
		asV = eT
		goto dS
	}
	a6K = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iH)
	a = m.M
	akz = m.G1
	a6L = *(*int32)(unsafe.Add(a, uint32(akz)+uint32(_consts[1])))
	a6M = *(*int32)(unsafe.Add(a, uint32(akz)+uint32(_consts[393])))
	a6N = m.Env.PyDict_SetItem(m, a6L, a6M, iH)
	a = m.M
	if !(0 <= a6N) {
		tD = 0
		f = aky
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
	akA = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < akA {
		goto l3
	}
	akB = akA + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = akB
	if akB != 0 {
		goto l3
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
l3:
	akC = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < akC {
		goto l4
	}
	akD = akC + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = akD
	if akD != 0 {
		goto l4
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
l4:
	akE = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < akE {
		goto l5
	}
	akF = akE + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = akF
	if akF != 0 {
		goto l5
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
l5:
	akG = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < akG {
		goto l6
	}
	akH = akG + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = akH
	if akH != 0 {
		goto l6
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
l6:
	a6O = m.G1
	a6P = *(*int32)(unsafe.Add(a, uint32(a6O)+uint32(_consts[382])))
	mW = Fn7955(m, a6P)
	a = m.M
	if mW == 0 {
		c = 1
		d = 988
		goto a
	}
	akI = 0
	a6Q = m.G1
	a6R = *(*int32)(unsafe.Add(a, uint32(a6Q)+uint32(_consts[395])))
	mX = Fn7965(m, mW, a6R, akI)
	a = m.M
	if mX == 0 {
		ds = 988
		dt = mW
		du = akI
		dv = 0
		goto o
	}
	akJ = *(*int32)(unsafe.Add(a, uint32(mW)))
	if 1073741823 < akJ {
		goto l7
	}
	akK = akJ + -1
	*(*int32)(unsafe.Add(a, uint32(mW))) = akK
	if akK != 0 {
		goto l7
	}
	m.Env.X_Py_Dealloc(m, mW)
	a = m.M
l7:
	akL = 0
	akM = m.G1
	a6S = *(*int32)(unsafe.Add(a, uint32(akM)+uint32(_consts[1])))
	a6T = *(*int32)(unsafe.Add(a, uint32(akM)+uint32(_consts[396])))
	a6U = m.Env.PyDict_SetItem(m, a6S, a6T, mX)
	a = m.M
	if !(akL <= a6U) {
		dS = 988
		dT = akL
		dU = mX
		goto r
	}
	akN = *(*int32)(unsafe.Add(a, uint32(mX)))
	if 1073741823 < akN {
		goto l8
	}
	akO = akN + -1
	*(*int32)(unsafe.Add(a, uint32(mX))) = akO
	if akO != 0 {
		goto l8
	}
	m.Env.X_Py_Dealloc(m, mX)
	a = m.M
l8:
	a6V = m.G1
	a6W = *(*int32)(unsafe.Add(a, uint32(a6V)+uint32(_consts[382])))
	mY = Fn7955(m, a6W)
	a = m.M
	if mY == 0 {
		c = 1
		d = 989
		goto a
	}
	akP = 0
	a6X = m.G1
	a6Y = *(*int32)(unsafe.Add(a, uint32(a6X)+uint32(_consts[397])))
	mZ = Fn7965(m, mY, a6Y, akP)
	a = m.M
	if mZ == 0 {
		dS = 989
		dT = akP
		dU = mY
		goto r
	}
	akQ = *(*int32)(unsafe.Add(a, uint32(mY)))
	if 1073741823 < akQ {
		goto l9
	}
	akR = akQ + -1
	*(*int32)(unsafe.Add(a, uint32(mY))) = akR
	if akR != 0 {
		goto l9
	}
	m.Env.X_Py_Dealloc(m, mY)
	a = m.M
l9:
	akS = 0
	akT = m.G1
	a6Z = *(*int32)(unsafe.Add(a, uint32(akT)+uint32(_consts[1])))
	a60 = *(*int32)(unsafe.Add(a, uint32(akT)+uint32(_consts[398])))
	a61 = m.Env.PyDict_SetItem(m, a6Z, a60, mZ)
	a = m.M
	if !(akS <= a61) {
		ds = 989
		dt = mZ
		du = akS
		dv = 0
		goto o
	}
	akU = *(*int32)(unsafe.Add(a, uint32(mZ)))
	if 1073741823 < akU {
		goto ma
	}
	akV = akU + -1
	*(*int32)(unsafe.Add(a, uint32(mZ))) = akV
	if akV != 0 {
		goto ma
	}
	m.Env.X_Py_Dealloc(m, mZ)
	a = m.M
ma:
	a62 = m.G1
	a63 = *(*int32)(unsafe.Add(a, uint32(a62)+uint32(_consts[398])))
	fN = Fn7955(m, a63)
	a = m.M
	if fN == 0 {
		c = 1
		d = 990
		goto a
	}
	a64 = m.G1
	akW = *(*int32)(unsafe.Add(a, uint32(a64)+uint32(_consts[91])))
	a65 = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	akX = *(*int32)(unsafe.Add(a, uint32(a65)+76))
	if akX == 0 {
		goto y9
	}
	a66 = m.G30
	a67 = m.T0[akX].(func(*base.Module, int32, int32, int32) int32)(m, fN, akW, a66)
	a = m.M
	akY = a67
za:
	akZ = 0
	if akZ <= akY {
		goto zb
	}
	ds = 990
	dt = fN
	du = akZ
	dv = 0
	goto o
y9:
	a68 = m.G30
	a69 = m.Env.PyObject_SetAttr(m, fN, akW, a68)
	a = m.M
	akY = a69
	goto za
zb:
	ak0 = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < ak0 {
		goto mb
	}
	ak1 = ak0 + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = ak1
	if ak1 != 0 {
		goto mb
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
mb:
	a7a = m.G1
	a7b = *(*int32)(unsafe.Add(a, uint32(a7a)+uint32(_consts[398])))
	fO = Fn7955(m, a7b)
	a = m.M
	if fO == 0 {
		c = 1
		d = 991
		goto a
	}
	a7c = m.G1
	ak2 = *(*int32)(unsafe.Add(a, uint32(a7c)+uint32(_consts[70])))
	a7d = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	ak3 = *(*int32)(unsafe.Add(a, uint32(a7d)+76))
	if ak3 == 0 {
		goto zc
	}
	a7e = m.G30
	a7f = m.T0[ak3].(func(*base.Module, int32, int32, int32) int32)(m, fO, ak2, a7e)
	a = m.M
	ak4 = a7f
zd:
	ak5 = 0
	if ak5 <= ak4 {
		goto ze
	}
	ds = 991
	dt = fO
	du = ak5
	dv = 0
	goto o
zc:
	a7g = m.G30
	a7h = m.Env.PyObject_SetAttr(m, fO, ak2, a7g)
	a = m.M
	ak4 = a7h
	goto zd
ze:
	ak6 = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < ak6 {
		goto mc
	}
	ak7 = ak6 + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = ak7
	if ak7 != 0 {
		goto mc
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
mc:
	a7i = m.G1
	a7j = *(*int32)(unsafe.Add(a, uint32(a7i)+uint32(_consts[382])))
	m0 = Fn7955(m, a7j)
	a = m.M
	if m0 == 0 {
		c = 1
		d = 992
		goto a
	}
	ak8 = 0
	a7k = m.G1
	a7l = *(*int32)(unsafe.Add(a, uint32(a7k)+uint32(_consts[399])))
	m1 = Fn7965(m, m0, a7l, ak8)
	a = m.M
	if m1 == 0 {
		ds = 992
		dt = m0
		du = ak8
		dv = 0
		goto o
	}
	ak9 = *(*int32)(unsafe.Add(a, uint32(m0)))
	if 1073741823 < ak9 {
		goto md
	}
	ala = ak9 + -1
	*(*int32)(unsafe.Add(a, uint32(m0))) = ala
	if ala != 0 {
		goto md
	}
	m.Env.X_Py_Dealloc(m, m0)
	a = m.M
md:
	alb = 0
	alc = m.G1
	a7m = *(*int32)(unsafe.Add(a, uint32(alc)+uint32(_consts[1])))
	a7n = *(*int32)(unsafe.Add(a, uint32(alc)+uint32(_consts[400])))
	a7o = m.Env.PyDict_SetItem(m, a7m, a7n, m1)
	a = m.M
	if !(alb <= a7o) {
		dS = 992
		dT = alb
		dU = m1
		goto r
	}
	ald = *(*int32)(unsafe.Add(a, uint32(m1)))
	if 1073741823 < ald {
		goto me
	}
	ale = ald + -1
	*(*int32)(unsafe.Add(a, uint32(m1))) = ale
	if ale != 0 {
		goto me
	}
	m.Env.X_Py_Dealloc(m, m1)
	a = m.M
me:
	a7p = m.G1
	a7q = *(*int32)(unsafe.Add(a, uint32(a7p)+uint32(_consts[20])))
	fP = Fn7955(m, a7q)
	a = m.M
	if fP == 0 {
		goto dW
	}
	a7r = m.G1
	alf = *(*int32)(unsafe.Add(a, uint32(a7r)+uint32(_consts[63])))
	a7s = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	alg = *(*int32)(unsafe.Add(a, uint32(a7s)+72))
	if alg == 0 {
		goto zf
	}
	a7t = m.T0[alg].(func(*base.Module, int32, int32) int32)(m, fP, alf)
	a = m.M
	fQ = a7t
zg:
	if fQ != 0 {
		goto zh
	}
	asJ = 1015
	asK = fP
	asL = 0
	goto dX
zf:
	a7u = m.Env.PyObject_GetAttr(m, fP, alf)
	a = m.M
	fQ = a7u
	goto zg
zh:
	alh = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < alh {
		goto mf
	}
	ali = alh + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = ali
	if ali != 0 {
		goto mf
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
mf:
	a7v = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(a7v)+uint32(_consts[401])))
	alj = *(*int32)(unsafe.Add(a, uint32(pv)))
	if 1073741823 < alj {
		goto zi
	}
	*(*int32)(unsafe.Add(a, uint32(pv))) = alj + 1
zi:
	a7w = m.G1
	a7x = *(*int32)(unsafe.Add(a, uint32(a7w)+uint32(_consts[34])))
	m2 = Fn7955(m, a7x)
	a = m.M
	if m2 != 0 {
		goto zj
	}
	alk = 0
	all = alk
	alm = alk
zk:
	aln = 0
	asE = aln
	asF = all
	asG = alm
	asH = pv
	asI = aln
	goto dY
zl:
	alo = *(*int32)(unsafe.Add(a, uint32(m2)))
	if 1073741823 < alo {
		goto mg
	}
	alp = alo + -1
	*(*int32)(unsafe.Add(a, uint32(m2))) = alp
	if alp != 0 {
		goto mg
	}
	m.Env.X_Py_Dealloc(m, m2)
	a = m.M
mg:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pv
	a7A = m.G1
	a7B = *(*int32)(unsafe.Add(a, uint32(a7A)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pw
	alq = 0
	fR = m.Env.PyObject_VectorcallMethod(m, a7B, b+96, int32(-2147483646), alq)
	a = m.M
	Fn7932(m, pv)
	a = m.M
	alr = *(*int32)(unsafe.Add(a, uint32(pw)))
	if 1073741823 < alr {
		goto mh
	}
	als = alr + -1
	*(*int32)(unsafe.Add(a, uint32(pw))) = als
	if als != 0 {
		goto mh
	}
	m.Env.X_Py_Dealloc(m, pw)
	a = m.M
mh:
	if fR != 0 {
		goto zm
	}
	tE = 0
	asE = tE
	asF = alq
	asG = tE
	asH = tE
	asI = tE
	goto dY
zj:
	a7y = m.G1
	a7z = *(*int32)(unsafe.Add(a, uint32(a7y)+uint32(_consts[403])))
	pw = m.Env.PyUnicode_Join(m, a7z, m2)
	a = m.M
	if pw != 0 {
		goto zl
	}
	all = m2
	alm = 0
	goto zk
zm:
	alt = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	a7C = m.G17
	if alt == a7C {
		goto zn
	}
	a7D = m.G5
	if fR != a7D {
		yx = 1015
		yy = fR
		yz = 0
		yA = alt
		yB = fQ
		goto aU
	}
zn:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fR
	fS = Fn7958(m, fQ, b+100, -2147483647)
	a = m.M
	alu = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < alu {
		goto mi
	}
	alv = alu + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = alv
	if alv != 0 {
		goto mi
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
mi:
	alw = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < alw {
		goto mj
	}
	alx = alw + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = alx
	if alx != 0 {
		goto mj
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
mj:
	if fS == 0 {
		goto dW
	}
	a7E = m.G1
	aly = *(*int32)(unsafe.Add(a, uint32(a7E)+uint32(_consts[404])))
	a7F = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	alz = *(*int32)(unsafe.Add(a, uint32(a7F)+72))
	if alz == 0 {
		goto zo
	}
	a7G = m.T0[alz].(func(*base.Module, int32, int32) int32)(m, fS, aly)
	a = m.M
	iI = a7G
zp:
	if iI != 0 {
		goto zq
	}
	dS = 1015
	dT = 0
	dU = fS
	goto r
zo:
	a7H = m.Env.PyObject_GetAttr(m, fS, aly)
	a = m.M
	iI = a7H
	goto zp
zq:
	alA = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < alA {
		goto mk
	}
	alB = alA + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = alB
	if alB != 0 {
		goto mk
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
mk:
	alC = 0
	alD = m.G1
	a7I = *(*int32)(unsafe.Add(a, uint32(alD)+uint32(_consts[1])))
	a7J = *(*int32)(unsafe.Add(a, uint32(alD)+uint32(_consts[405])))
	a7K = m.Env.PyDict_SetItem(m, a7I, a7J, iI)
	a = m.M
	if !(alC <= a7K) {
		rx = 1015
		ry = alC
		rz = 0
		rA = iI
		goto ai
	}
	alE = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < alE {
		goto ml
	}
	alF = alE + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = alF
	if alF != 0 {
		goto ml
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
ml:
	a7L = m.G1
	a7M = *(*int32)(unsafe.Add(a, uint32(a7L)+uint32(_consts[20])))
	fT = Fn7955(m, a7M)
	a = m.M
	if fT == 0 {
		goto iP
	}
	a7N = m.G1
	alG = *(*int32)(unsafe.Add(a, uint32(a7N)+uint32(_consts[63])))
	a7O = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	alH = *(*int32)(unsafe.Add(a, uint32(a7O)+72))
	if alH == 0 {
		goto zr
	}
	a7P = m.T0[alH].(func(*base.Module, int32, int32) int32)(m, fT, alG)
	a = m.M
	eU = a7P
zs:
	if eU != 0 {
		goto zt
	}
	asJ = 1016
	asK = fT
	asL = 0
	goto dX
zr:
	a7Q = m.Env.PyObject_GetAttr(m, fT, alG)
	a = m.M
	eU = a7Q
	goto zs
zt:
	alI = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < alI {
		goto mm
	}
	alJ = alI + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = alJ
	if alJ != 0 {
		goto mm
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
mm:
	a7R = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(a7R)+uint32(_consts[406])))
	alK = *(*int32)(unsafe.Add(a, uint32(m3)))
	if 1073741823 < alK {
		goto zu
	}
	*(*int32)(unsafe.Add(a, uint32(m3))) = alK + 1
zu:
	alL = 1017
	a7S = m.G1
	a7T = *(*int32)(unsafe.Add(a, uint32(a7S)+uint32(_consts[20])))
	fU = Fn7955(m, a7T)
	a = m.M
	if fU != 0 {
		goto zv
	}
	alM = 0
	alS = alM
	alT = alM
zw:
	yu = alS
	yv = 0
	yw = alT
	goto aV
zx:
	a70 = m.G1
	a71 = *(*int32)(unsafe.Add(a, uint32(a70)+uint32(_consts[403])))
	px = m.Env.PyUnicode_Join(m, a71, m4)
	a = m.M
	if px != 0 {
		goto zy
	}
	yu = fV
	yv = m4
	yw = 0
	goto aV
zv:
	a7U = m.G1
	alN = *(*int32)(unsafe.Add(a, uint32(a7U)+uint32(_consts[407])))
	a7V = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	alO = *(*int32)(unsafe.Add(a, uint32(a7V)+72))
	if alO == 0 {
		goto zz
	}
	a7W = m.T0[alO].(func(*base.Module, int32, int32) int32)(m, fU, alN)
	a = m.M
	fV = a7W
zA:
	if fV != 0 {
		goto zB
	}
	alP = 0
	yu = alP
	yv = fU
	yw = alP
	goto aV
zz:
	a7X = m.Env.PyObject_GetAttr(m, fU, alN)
	a = m.M
	fV = a7X
	goto zA
zB:
	alQ = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < alQ {
		goto mn
	}
	alR = alQ + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = alR
	if alR != 0 {
		goto mn
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
mn:
	a7Y = m.G1
	a7Z = *(*int32)(unsafe.Add(a, uint32(a7Y)+uint32(_consts[39])))
	m4 = Fn7955(m, a7Z)
	a = m.M
	if m4 != 0 {
		goto zx
	}
	alS = fV
	alT = 0
	goto zw
zy:
	alU = *(*int32)(unsafe.Add(a, uint32(m4)))
	if 1073741823 < alU {
		goto mo
	}
	alV = alU + -1
	*(*int32)(unsafe.Add(a, uint32(m4))) = alV
	if alV != 0 {
		goto mo
	}
	m.Env.X_Py_Dealloc(m, m4)
	a = m.M
mo:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = px
	py = Fn7958(m, fV, b+100, -2147483647)
	a = m.M
	alW = *(*int32)(unsafe.Add(a, uint32(px)))
	if 1073741823 < alW {
		goto mp
	}
	alX = alW + -1
	*(*int32)(unsafe.Add(a, uint32(px))) = alX
	if alX != 0 {
		goto mp
	}
	m.Env.X_Py_Dealloc(m, px)
	a = m.M
mp:
	alY = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < alY {
		goto mq
	}
	alZ = alY + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = alZ
	if alZ != 0 {
		goto mq
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
mq:
	if py == 0 {
		m5 = 0
		kk = alL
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
	a72 = m.G1
	a73 = *(*int32)(unsafe.Add(a, uint32(a72)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = py
	al0 = 0
	fW = m.Env.PyObject_VectorcallMethod(m, a73, b+96, int32(-2147483646), al0)
	a = m.M
	Fn7932(m, m3)
	a = m.M
	al1 = *(*int32)(unsafe.Add(a, uint32(py)))
	if 1073741823 < al1 {
		goto mr
	}
	al2 = al1 + -1
	*(*int32)(unsafe.Add(a, uint32(py))) = al2
	if al2 != 0 {
		goto mr
	}
	m.Env.X_Py_Dealloc(m, py)
	a = m.M
mr:
	if fW == 0 {
		ds = 1016
		dt = eU
		du = al0
		dv = 0
		goto o
	}
	al3 = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	a74 = m.G17
	if al3 == a74 {
		goto zC
	}
	a75 = m.G5
	if fW != a75 {
		yx = 1016
		yy = fW
		yz = eU
		yA = al3
		yB = 0
		goto aU
	}
zC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fW
	fX = Fn7958(m, eU, b+100, -2147483647)
	a = m.M
	al4 = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < al4 {
		goto ms
	}
	al5 = al4 + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = al5
	if al5 != 0 {
		goto ms
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
ms:
	al6 = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < al6 {
		goto mt
	}
	al7 = al6 + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = al7
	if al7 != 0 {
		goto mt
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
mt:
	if fX == 0 {
		goto iP
	}
	a76 = m.G1
	al8 = *(*int32)(unsafe.Add(a, uint32(a76)+uint32(_consts[408])))
	a77 = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	al9 = *(*int32)(unsafe.Add(a, uint32(a77)+72))
	if al9 == 0 {
		goto zD
	}
	a78 = m.T0[al9].(func(*base.Module, int32, int32) int32)(m, fX, al8)
	a = m.M
	iJ = a78
zE:
	if iJ != 0 {
		goto zF
	}
	eW = 1017
	eX = fX
	goto y
zD:
	a79 = m.Env.PyObject_GetAttr(m, fX, al8)
	a = m.M
	iJ = a79
	goto zE
zF:
	ama = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < ama {
		goto mu
	}
	amb = ama + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = amb
	if amb != 0 {
		goto mu
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
mu:
	amc = 0
	amd = m.G1
	a8a = *(*int32)(unsafe.Add(a, uint32(amd)+uint32(_consts[1])))
	a8b = *(*int32)(unsafe.Add(a, uint32(amd)+uint32(_consts[409])))
	a8c = m.Env.PyDict_SetItem(m, a8a, a8b, iJ)
	a = m.M
	if !(amc <= a8c) {
		ds = 1016
		dt = iJ
		du = amc
		dv = 0
		goto o
	}
	ame = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < ame {
		goto mv
	}
	amf = ame + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = amf
	if amf != 0 {
		goto mv
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
mv:
	a8d = m.G1
	a8e = *(*int32)(unsafe.Add(a, uint32(a8d)+uint32(_consts[20])))
	fY = Fn7955(m, a8e)
	a = m.M
	if fY == 0 {
		goto iQ
	}
	a8f = m.G1
	amg = *(*int32)(unsafe.Add(a, uint32(a8f)+uint32(_consts[63])))
	a8g = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	amh = *(*int32)(unsafe.Add(a, uint32(a8g)+72))
	if amh == 0 {
		goto zG
	}
	a8h = m.T0[amh].(func(*base.Module, int32, int32) int32)(m, fY, amg)
	a = m.M
	m6 = a8h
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
	a8i = m.Env.PyObject_GetAttr(m, fY, amg)
	a = m.M
	m6 = a8i
	goto zH
mx:
	yp = yc
	yq = eB
	yr = asw
	ys = amA
	yt = iL
	goto iO
my:
	yo = 0
	f = yc
	e = eB
	g = yo
	h = asv
	i = yo
	j = amA
	k = iL
	l = yo
	n = iM
	goto b
zI:
	ami = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < ami {
		goto mz
	}
	amj = ami + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = amj
	if amj != 0 {
		goto mz
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
mz:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	a8j = m.G1
	a8k = *(*int32)(unsafe.Add(a, uint32(a8j)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8k
	fZ = Fn7958(m, m6, b+100, -2147483647)
	a = m.M
	amk = *(*int32)(unsafe.Add(a, uint32(m6)))
	if 1073741823 < amk {
		goto mA
	}
	aml = amk + -1
	*(*int32)(unsafe.Add(a, uint32(m6))) = aml
	if aml != 0 {
		goto mA
	}
	m.Env.X_Py_Dealloc(m, m6)
	a = m.M
mA:
	if fZ == 0 {
		goto iQ
	}
	a8l = m.G1
	amm = *(*int32)(unsafe.Add(a, uint32(a8l)+uint32(_consts[411])))
	a8m = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	amn = *(*int32)(unsafe.Add(a, uint32(a8m)+72))
	if amn == 0 {
		goto zJ
	}
	a8n = m.T0[amn].(func(*base.Module, int32, int32) int32)(m, fZ, amm)
	a = m.M
	iK = a8n
zK:
	if iK != 0 {
		goto zL
	}
	amo = 0
	ds = 1018
	dt = fZ
	du = amo
	dv = amo
	goto o
zJ:
	a8o = m.Env.PyObject_GetAttr(m, fZ, amm)
	a = m.M
	iK = a8o
	goto zK
zL:
	amp = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < amp {
		goto mB
	}
	amq = amp + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = amq
	if amq != 0 {
		goto mB
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
mB:
	amr = 0
	ams = m.G1
	a8p = *(*int32)(unsafe.Add(a, uint32(ams)+uint32(_consts[1])))
	a8q = *(*int32)(unsafe.Add(a, uint32(ams)+uint32(_consts[412])))
	a8r = m.Env.PyDict_SetItem(m, a8p, a8q, iK)
	a = m.M
	if !(amr <= a8r) {
		dS = 1018
		dT = amr
		dU = iK
		goto r
	}
	amt = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < amt {
		goto mC
	}
	amu = amt + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = amu
	if amu != 0 {
		goto mC
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
mC:
	a8s = m.G1
	a8t = *(*int32)(unsafe.Add(a, uint32(a8s)+uint32(_consts[20])))
	f0 = Fn7955(m, a8t)
	a = m.M
	if f0 == 0 {
		goto iR
	}
	a8u = m.G1
	amv = *(*int32)(unsafe.Add(a, uint32(a8u)+uint32(_consts[63])))
	a8v = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	amw = *(*int32)(unsafe.Add(a, uint32(a8v)+72))
	if amw == 0 {
		goto zM
	}
	a8w = m.T0[amw].(func(*base.Module, int32, int32) int32)(m, f0, amv)
	a = m.M
	eB = a8w
zN:
	if eB != 0 {
		goto zO
	}
	eW = 1019
	eX = f0
	goto y
zM:
	a8x = m.Env.PyObject_GetAttr(m, f0, amv)
	a = m.M
	eB = a8x
	goto zN
zO:
	amx = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < amx {
		goto mD
	}
	amy = amx + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = amy
	if amy != 0 {
		goto mD
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
mD:
	a8y = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(a8y)+uint32(_consts[406])))
	amz = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < amz {
		goto zP
	}
	*(*int32)(unsafe.Add(a, uint32(iL))) = amz + 1
zP:
	amA = 0
	yc = 1020
	a8z = m.G1
	a8A = *(*int32)(unsafe.Add(a, uint32(a8z)+uint32(_consts[20])))
	f1 = Fn7955(m, a8A)
	a = m.M
	if f1 == 0 {
		asw = 0
		goto mx
	}
	a8B = m.G1
	amB = *(*int32)(unsafe.Add(a, uint32(a8B)+uint32(_consts[407])))
	a8C = *(*int32)(unsafe.Add(a, uint32(f1)+4))
	amC = *(*int32)(unsafe.Add(a, uint32(a8C)+72))
	if amC == 0 {
		goto zQ
	}
	a8D = m.T0[amC].(func(*base.Module, int32, int32) int32)(m, f1, amB)
	a = m.M
	iM = a8D
zR:
	if iM != 0 {
		goto zS
	}
	asw = f1
	goto mx
zQ:
	a8E = m.Env.PyObject_GetAttr(m, f1, amB)
	a = m.M
	iM = a8E
	goto zR
zS:
	amD = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < amD {
		goto mE
	}
	amE = amD + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = amE
	if amE != 0 {
		goto mE
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
mE:
	a8F = m.G1
	a8G = *(*int32)(unsafe.Add(a, uint32(a8F)+uint32(_consts[46])))
	m7 = Fn7955(m, a8G)
	a = m.M
	if m7 == 0 {
		asv = 0
		goto my
	}
	a8H = m.G1
	a8I = *(*int32)(unsafe.Add(a, uint32(a8H)+uint32(_consts[403])))
	pz = m.Env.PyUnicode_Join(m, a8I, m7)
	a = m.M
	if pz == 0 {
		asv = m7
		goto my
	}
	amF = *(*int32)(unsafe.Add(a, uint32(m7)))
	if 1073741823 < amF {
		goto mF
	}
	amG = amF + -1
	*(*int32)(unsafe.Add(a, uint32(m7))) = amG
	if amG != 0 {
		goto mF
	}
	m.Env.X_Py_Dealloc(m, m7)
	a = m.M
mF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pz
	pA = Fn7958(m, iM, b+100, -2147483647)
	a = m.M
	amH = *(*int32)(unsafe.Add(a, uint32(pz)))
	if 1073741823 < amH {
		goto mG
	}
	amI = amH + -1
	*(*int32)(unsafe.Add(a, uint32(pz))) = amI
	if amI != 0 {
		goto mG
	}
	m.Env.X_Py_Dealloc(m, pz)
	a = m.M
mG:
	amJ = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < amJ {
		goto mH
	}
	amK = amJ + -1
	*(*int32)(unsafe.Add(a, uint32(iM))) = amK
	if amK != 0 {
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
	a8J = m.G1
	a8K = *(*int32)(unsafe.Add(a, uint32(a8J)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pA
	amL = 0
	f2 = m.Env.PyObject_VectorcallMethod(m, a8K, b+96, int32(-2147483646), amL)
	a = m.M
	Fn7932(m, iL)
	a = m.M
	amM = *(*int32)(unsafe.Add(a, uint32(pA)))
	if 1073741823 < amM {
		goto mI
	}
	amN = amM + -1
	*(*int32)(unsafe.Add(a, uint32(pA))) = amN
	if amN != 0 {
		goto mI
	}
	m.Env.X_Py_Dealloc(m, pA)
	a = m.M
mI:
	if f2 == 0 {
		ast = eB
		asu = amL
		goto mJ
	}
	amO = *(*int32)(unsafe.Add(a, uint32(f2)+4))
	a8L = m.G17
	if amO == a8L {
		goto mK
	}
	a8M = m.G5
	if f2 == a8M {
		goto mK
	}
	yx = 1019
	yy = eB
	yz = 0
	yA = amO
	yB = f2
	goto aU
mJ:
	yk = 1019
	yl = ast
	ym = asu
	goto mw
mK:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f2
	f3 = Fn7958(m, eB, b+100, -2147483647)
	a = m.M
	amP = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < amP {
		goto mL
	}
	amQ = amP + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = amQ
	if amQ != 0 {
		goto mL
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
mL:
	amR = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < amR {
		goto mM
	}
	amS = amR + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = amS
	if amS != 0 {
		goto mM
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
mM:
	if f3 == 0 {
		goto iR
	}
	a8N = m.G1
	amT = *(*int32)(unsafe.Add(a, uint32(a8N)+uint32(_consts[408])))
	a8O = *(*int32)(unsafe.Add(a, uint32(f3)+4))
	amU = *(*int32)(unsafe.Add(a, uint32(a8O)+72))
	if amU == 0 {
		goto zT
	}
	a8P = m.T0[amU].(func(*base.Module, int32, int32) int32)(m, f3, amT)
	a = m.M
	iN = a8P
zU:
	if iN != 0 {
		goto zV
	}
	dS = 1020
	dT = 0
	dU = f3
	goto r
zT:
	a8Q = m.Env.PyObject_GetAttr(m, f3, amT)
	a = m.M
	iN = a8Q
	goto zU
zV:
	amV = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < amV {
		goto mN
	}
	amW = amV + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = amW
	if amW != 0 {
		goto mN
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
mN:
	amX = 0
	amY = m.G1
	a8R = *(*int32)(unsafe.Add(a, uint32(amY)+uint32(_consts[1])))
	a8S = *(*int32)(unsafe.Add(a, uint32(amY)+uint32(_consts[413])))
	a8T = m.Env.PyDict_SetItem(m, a8R, a8S, iN)
	a = m.M
	if a8T < amX {
		ast = iN
		asu = amX
		goto mJ
	}
	amZ = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < amZ {
		goto mO
	}
	am0 = amZ + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = am0
	if am0 != 0 {
		goto mO
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
mO:
	a8U = m.G1
	a8V = *(*int32)(unsafe.Add(a, uint32(a8U)+uint32(_consts[20])))
	f4 = Fn7955(m, a8V)
	a = m.M
	if f4 == 0 {
		goto mP
	}
	a8W = m.G1
	am1 = *(*int32)(unsafe.Add(a, uint32(a8W)+uint32(_consts[63])))
	a8X = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	am2 = *(*int32)(unsafe.Add(a, uint32(a8X)+72))
	if am2 == 0 {
		goto zW
	}
	a8Y = m.T0[am2].(func(*base.Module, int32, int32) int32)(m, f4, am1)
	a = m.M
	eV = a8Y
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
	a8Z = m.Env.PyObject_GetAttr(m, f4, am1)
	a = m.M
	eV = a8Z
	goto zX
zY:
	am3 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < am3 {
		goto mQ
	}
	am4 = am3 + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = am4
	if am4 != 0 {
		goto mQ
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
mQ:
	a80 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(a80)+uint32(_consts[406])))
	am5 = *(*int32)(unsafe.Add(a, uint32(m8)))
	if 1073741823 < am5 {
		goto zZ
	}
	*(*int32)(unsafe.Add(a, uint32(m8))) = am5 + 1
zZ:
	am6 = 1022
	a81 = m.G1
	a82 = *(*int32)(unsafe.Add(a, uint32(a81)+uint32(_consts[20])))
	f5 = Fn7955(m, a82)
	a = m.M
	if f5 != 0 {
		goto z0
	}
	am7 = 0
	and = am7
	ane = am7
z1:
	yh = and
	yi = 0
	yj = ane
mR:
	ass = 0
	kk = am6
	kl = yh
	km = eV
	kn = 0
	fj = m8
	ko = yi
	kp = yj
	kq = ass
	kr = ass
	goto M
z2:
	a89 = m.G1
	a9a = *(*int32)(unsafe.Add(a, uint32(a89)+uint32(_consts[403])))
	pB = m.Env.PyUnicode_Join(m, a9a, m9)
	a = m.M
	if pB != 0 {
		goto z3
	}
	yh = f6
	yi = m9
	yj = 0
	goto mR
z0:
	a83 = m.G1
	am8 = *(*int32)(unsafe.Add(a, uint32(a83)+uint32(_consts[407])))
	a84 = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	am9 = *(*int32)(unsafe.Add(a, uint32(a84)+72))
	if am9 == 0 {
		goto z4
	}
	a85 = m.T0[am9].(func(*base.Module, int32, int32) int32)(m, f5, am8)
	a = m.M
	f6 = a85
z5:
	if f6 != 0 {
		goto z6
	}
	ana = 0
	yh = ana
	yi = f5
	yj = ana
	goto mR
z4:
	a86 = m.Env.PyObject_GetAttr(m, f5, am8)
	a = m.M
	f6 = a86
	goto z5
z6:
	anb = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < anb {
		goto mS
	}
	anc = anb + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = anc
	if anc != 0 {
		goto mS
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
mS:
	a87 = m.G1
	a88 = *(*int32)(unsafe.Add(a, uint32(a87)+uint32(_consts[49])))
	m9 = Fn7955(m, a88)
	a = m.M
	if m9 != 0 {
		goto z2
	}
	and = f6
	ane = 0
	goto z1
z3:
	anf = *(*int32)(unsafe.Add(a, uint32(m9)))
	if 1073741823 < anf {
		goto mT
	}
	ang = anf + -1
	*(*int32)(unsafe.Add(a, uint32(m9))) = ang
	if ang != 0 {
		goto mT
	}
	m.Env.X_Py_Dealloc(m, m9)
	a = m.M
mT:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pB
	pC = Fn7958(m, f6, b+100, -2147483647)
	a = m.M
	anh = *(*int32)(unsafe.Add(a, uint32(pB)))
	if 1073741823 < anh {
		goto mU
	}
	ani = anh + -1
	*(*int32)(unsafe.Add(a, uint32(pB))) = ani
	if ani != 0 {
		goto mU
	}
	m.Env.X_Py_Dealloc(m, pB)
	a = m.M
mU:
	anj = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < anj {
		goto mV
	}
	ank = anj + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = ank
	if ank != 0 {
		goto mV
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
mV:
	if pC == 0 {
		na = 0
		kk = am6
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
	a9b = m.G1
	a9c = *(*int32)(unsafe.Add(a, uint32(a9b)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pC
	anl = 0
	f7 = m.Env.PyObject_VectorcallMethod(m, a9c, b+96, int32(-2147483646), anl)
	a = m.M
	Fn7932(m, m8)
	a = m.M
	anm = *(*int32)(unsafe.Add(a, uint32(pC)))
	if 1073741823 < anm {
		goto mW
	}
	ann = anm + -1
	*(*int32)(unsafe.Add(a, uint32(pC))) = ann
	if ann != 0 {
		goto mW
	}
	m.Env.X_Py_Dealloc(m, pC)
	a = m.M
mW:
	if f7 == 0 {
		ds = 1021
		dt = eV
		du = anl
		dv = 0
		goto o
	}
	ano = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	a9d = m.G17
	if ano == a9d {
		goto mX
	}
	a9e = m.G5
	if f7 == a9e {
		goto mX
	}
	anp = m.G1
	a9f = *(*int32)(unsafe.Add(a, uint32(ano)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = anp + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9f
	a9g = m.G10
	a9h = *(*int32)(unsafe.Add(a, uint32(a9g)))
	a9i = m.Env.PyErr_Format(m, a9h, anp+24481, b+16)
	a = m.M
	tF = 0
	asl = 1021
	asm = eV
	asn = tF
	aso = f7
	asp = tF
	asq = tF
	asr = tF
z7:
	z1 = asl
	z2 = asm
	z3 = asn
	z4 = 0
	z5 = aso
	z6 = asp
	z7 = asq
	z8 = asr
	goto oO
mX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f7
	f8 = Fn7958(m, eV, b+100, -2147483647)
	a = m.M
	anq = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < anq {
		goto mY
	}
	anr = anq + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = anr
	if anr != 0 {
		goto mY
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
mY:
	ans = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < ans {
		goto mZ
	}
	ant = ans + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = ant
	if ant != 0 {
		goto mZ
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
mZ:
	if f8 == 0 {
		goto mP
	}
	a9j = m.G1
	anu = *(*int32)(unsafe.Add(a, uint32(a9j)+uint32(_consts[408])))
	a9k = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	anv = *(*int32)(unsafe.Add(a, uint32(a9k)+72))
	if anv == 0 {
		goto z8
	}
	a9l = m.T0[anv].(func(*base.Module, int32, int32) int32)(m, f8, anu)
	a = m.M
	iO = a9l
z9:
	if iO != 0 {
		goto Aa
	}
	yk = 1022
	yl = f8
	ym = 0
	goto mw
z8:
	a9m = m.Env.PyObject_GetAttr(m, f8, anu)
	a = m.M
	iO = a9m
	goto z9
Aa:
	anw = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < anw {
		goto m0
	}
	anx = anw + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = anx
	if anx != 0 {
		goto m0
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
m0:
	anz = 0
	anA = m.G1
	a9n = *(*int32)(unsafe.Add(a, uint32(anA)+uint32(_consts[1])))
	a9o = *(*int32)(unsafe.Add(a, uint32(anA)+uint32(_consts[414])))
	a9p = m.Env.PyDict_SetItem(m, a9n, a9o, iO)
	a = m.M
	if !(anz <= a9p) {
		ds = 1021
		dt = iO
		du = anz
		dv = 0
		goto o
	}
	anB = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < anB {
		goto m1
	}
	anC = anB + -1
	*(*int32)(unsafe.Add(a, uint32(iO))) = anC
	if anC != 0 {
		goto m1
	}
	m.Env.X_Py_Dealloc(m, iO)
	a = m.M
m1:
	a9q = m.G1
	a9r = *(*int32)(unsafe.Add(a, uint32(a9q)+uint32(_consts[20])))
	f9 = Fn7955(m, a9r)
	a = m.M
	if f9 == 0 {
		goto m2
	}
	a9s = m.G1
	anD = *(*int32)(unsafe.Add(a, uint32(a9s)+uint32(_consts[63])))
	a9t = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	anE = *(*int32)(unsafe.Add(a, uint32(a9t)+72))
	if anE == 0 {
		goto Ab
	}
	a9u = m.T0[anE].(func(*base.Module, int32, int32) int32)(m, f9, anD)
	a = m.M
	eC = a9u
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
	a9v = m.Env.PyObject_GetAttr(m, f9, anD)
	a = m.M
	eC = a9v
	goto Ac
Ad:
	anF = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < anF {
		goto m3
	}
	anG = anF + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = anG
	if anG != 0 {
		goto m3
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
m3:
	a9w = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(a9w)+uint32(_consts[406])))
	anH = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < anH {
		goto Ae
	}
	*(*int32)(unsafe.Add(a, uint32(iP))) = anH + 1
Ae:
	ye = 0
	a9x = m.G1
	a9y = *(*int32)(unsafe.Add(a, uint32(a9x)+uint32(_consts[20])))
	ga = Fn7955(m, a9y)
	a = m.M
	if ga == ye {
		asg = ye
		goto m4
	}
	a9z = m.G1
	anI = *(*int32)(unsafe.Add(a, uint32(a9z)+uint32(_consts[407])))
	a9A = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	anJ = *(*int32)(unsafe.Add(a, uint32(a9A)+72))
	if anJ == 0 {
		goto Af
	}
	a9B = m.T0[anJ].(func(*base.Module, int32, int32) int32)(m, ga, anI)
	a = m.M
	gb = a9B
Ag:
	if gb != 0 {
		goto Ah
	}
	ash = 1024
	asi = ye
	asj = ga
Ai:
	ask = 0
	q = ash
	r = asi
	s = ask
	t = ask
	u = asj
	v = iP
	w = eC
	goto c
m4:
	ash = 1024
	asi = asg
	asj = 0
	goto Ai
Af:
	a9C = m.Env.PyObject_GetAttr(m, ga, anI)
	a = m.M
	gb = a9C
	goto Ag
Ah:
	anK = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < anK {
		goto m5
	}
	anL = anK + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = anL
	if anL != 0 {
		goto m5
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
m5:
	anM = 0
	a9D = m.G1
	a9E = *(*int32)(unsafe.Add(a, uint32(a9D)+uint32(_consts[51])))
	nb = Fn7955(m, a9E)
	a = m.M
	if nb == 0 {
		yf = 0
		dV = 1024
		dW = yf
		dX = yf
		dY = anM
		dZ = gb
		d0 = yf
		d1 = iP
		d2 = eC
		goto x
	}
	a9F = m.G1
	a9G = *(*int32)(unsafe.Add(a, uint32(a9F)+uint32(_consts[403])))
	pD = m.Env.PyUnicode_Join(m, a9G, nb)
	a = m.M
	if pD == 0 {
		anN = 0
		dV = 1024
		dW = anN
		dX = anN
		dY = anM
		dZ = gb
		d0 = nb
		d1 = iP
		d2 = eC
		goto x
	}
	anO = *(*int32)(unsafe.Add(a, uint32(nb)))
	if 1073741823 < anO {
		goto m6
	}
	anP = anO + -1
	*(*int32)(unsafe.Add(a, uint32(nb))) = anP
	if anP != 0 {
		goto m6
	}
	m.Env.X_Py_Dealloc(m, nb)
	a = m.M
m6:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pD
	pE = Fn7958(m, gb, b+100, -2147483647)
	a = m.M
	anQ = *(*int32)(unsafe.Add(a, uint32(pD)))
	if 1073741823 < anQ {
		goto m7
	}
	anR = anQ + -1
	*(*int32)(unsafe.Add(a, uint32(pD))) = anR
	if anR != 0 {
		goto m7
	}
	m.Env.X_Py_Dealloc(m, pD)
	a = m.M
m7:
	anS = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < anS {
		goto m8
	}
	anT = anS + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = anT
	if anT != 0 {
		goto m8
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
m8:
	if pE == 0 {
		asg = 0
		goto m4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iP
	a9H = m.G1
	a9I = *(*int32)(unsafe.Add(a, uint32(a9H)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pE
	anU = 0
	gc = m.Env.PyObject_VectorcallMethod(m, a9I, b+96, int32(-2147483646), anU)
	a = m.M
	Fn7932(m, iP)
	a = m.M
	anV = *(*int32)(unsafe.Add(a, uint32(pE)))
	if 1073741823 < anV {
		goto m9
	}
	anW = anV + -1
	*(*int32)(unsafe.Add(a, uint32(pE))) = anW
	if anW != 0 {
		goto m9
	}
	m.Env.X_Py_Dealloc(m, pE)
	a = m.M
m9:
	if gc == 0 {
		ase = anU
		asf = eC
		goto na
	}
	anX = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	a9J = m.G17
	if anX == a9J {
		goto nb
	}
	a9K = m.G5
	if gc == a9K {
		goto nb
	}
	anY = m.G1
	a9L = *(*int32)(unsafe.Add(a, uint32(anX)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = anY + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9L
	a9M = m.G10
	a9N = *(*int32)(unsafe.Add(a, uint32(a9M)))
	a9O = m.Env.PyErr_Format(m, a9N, anY+24481, b)
	a = m.M
	tG = 0
	asl = 1023
	asm = tG
	asn = tG
	aso = gc
	asp = tG
	asq = tG
	asr = eC
	goto z7
na:
	dS = 1023
	dT = ase
	dU = asf
	goto r
nb:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gc
	gd = Fn7958(m, eC, b+100, -2147483647)
	a = m.M
	anZ = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < anZ {
		goto nc
	}
	an0 = anZ + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = an0
	if an0 != 0 {
		goto nc
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
nc:
	an1 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < an1 {
		goto nd
	}
	an2 = an1 + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = an2
	if an2 != 0 {
		goto nd
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
nd:
	if gd == 0 {
		goto m2
	}
	a9P = m.G1
	an3 = *(*int32)(unsafe.Add(a, uint32(a9P)+uint32(_consts[408])))
	a9Q = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	an4 = *(*int32)(unsafe.Add(a, uint32(a9Q)+72))
	if an4 == 0 {
		goto Aj
	}
	a9R = m.T0[an4].(func(*base.Module, int32, int32) int32)(m, gd, an3)
	a = m.M
	iQ = a9R
Ak:
	if iQ != 0 {
		goto Al
	}
	an5 = 0
	ds = 1024
	dt = gd
	du = an5
	dv = an5
	goto o
Aj:
	a9S = m.Env.PyObject_GetAttr(m, gd, an3)
	a = m.M
	iQ = a9S
	goto Ak
Al:
	an6 = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < an6 {
		goto ne
	}
	an7 = an6 + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = an7
	if an7 != 0 {
		goto ne
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
ne:
	an8 = 0
	an9 = m.G1
	a9T = *(*int32)(unsafe.Add(a, uint32(an9)+uint32(_consts[1])))
	a9U = *(*int32)(unsafe.Add(a, uint32(an9)+uint32(_consts[415])))
	a9V = m.Env.PyDict_SetItem(m, a9T, a9U, iQ)
	a = m.M
	if a9V < an8 {
		ase = an8
		asf = iQ
		goto na
	}
	aoa = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < aoa {
		goto nf
	}
	aob = aoa + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = aob
	if aob != 0 {
		goto nf
	}
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
nf:
	aoc = 0
	pF = m.G1
	a9W = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[416])))
	a9X = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[57])))
	a9Y = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[1])))
	a9Z = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[417])))
	iR = Fn7957(m, pF+739888, aoc, a9W, a9X, a9Y, a9Z)
	a = m.M
	if iR == 0 {
		c = 1
		d = 1026
		goto a
	}
	a90 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iR)
	a = m.M
	aod = m.G1
	a91 = *(*int32)(unsafe.Add(a, uint32(aod)+uint32(_consts[1])))
	a92 = *(*int32)(unsafe.Add(a, uint32(aod)+uint32(_consts[416])))
	a93 = m.Env.PyDict_SetItem(m, a91, a92, iR)
	a = m.M
	if !(0 <= a93) {
		dS = 1026
		dT = aoc
		dU = iR
		goto r
	}
	aoe = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < aoe {
		goto ng
	}
	aof = aoe + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = aof
	if aof != 0 {
		goto ng
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
ng:
	aog = 0
	pG = m.G1
	a94 = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[418])))
	a95 = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[57])))
	a96 = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[1])))
	a97 = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[419])))
	iS = Fn7957(m, pG+739904, aog, a94, a95, a96, a97)
	a = m.M
	if iS == 0 {
		c = 1
		d = 1036
		goto a
	}
	a98 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iS)
	a = m.M
	aoh = m.G1
	a99 = *(*int32)(unsafe.Add(a, uint32(aoh)+uint32(_consts[1])))
	baa = *(*int32)(unsafe.Add(a, uint32(aoh)+uint32(_consts[418])))
	bab = m.Env.PyDict_SetItem(m, a99, baa, iS)
	a = m.M
	if !(0 <= bab) {
		dS = 1036
		dT = aog
		dU = iS
		goto r
	}
	aoi = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < aoi {
		goto nh
	}
	aoj = aoi + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = aoj
	if aoj != 0 {
		goto nh
	}
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
nh:
	aok = 0
	pH = m.G1
	bac = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[420])))
	bad = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[57])))
	bae = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[1])))
	baf = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[421])))
	iT = Fn7957(m, pH+739920, aok, bac, bad, bae, baf)
	a = m.M
	if iT == 0 {
		c = 1
		d = 1068
		goto a
	}
	bag = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iT)
	a = m.M
	aol = m.G1
	bah = *(*int32)(unsafe.Add(a, uint32(aol)+uint32(_consts[1])))
	bai = *(*int32)(unsafe.Add(a, uint32(aol)+uint32(_consts[420])))
	baj = m.Env.PyDict_SetItem(m, bah, bai, iT)
	a = m.M
	if !(0 <= baj) {
		dS = 1068
		dT = aok
		dU = iT
		goto r
	}
	aom = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < aom {
		goto ni
	}
	aon = aom + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = aon
	if aon != 0 {
		goto ni
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
ni:
	pI = m.G1
	bak = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[422])))
	bal = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[57])))
	bam = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[1])))
	ban = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[423])))
	ge = Fn7957(m, pI+739936, 0, bak, bal, bam, ban)
	a = m.M
	if ge == 0 {
		c = 1
		d = 1080
		goto a
	}
	bao = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ge)
	a = m.M
	bap = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(bap)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(ge)+64)) = yg
	aoo = *(*int32)(unsafe.Add(a, uint32(yg)))
	if 1073741823 < aoo {
		goto Am
	}
	*(*int32)(unsafe.Add(a, uint32(yg))) = aoo + 1
Am:
	aop = 0
	aoq = m.G1
	baq = *(*int32)(unsafe.Add(a, uint32(aoq)+uint32(_consts[1])))
	bar = *(*int32)(unsafe.Add(a, uint32(aoq)+uint32(_consts[422])))
	bas = m.Env.PyDict_SetItem(m, baq, bar, ge)
	a = m.M
	if !(aop <= bas) {
		dS = 1080
		dT = aop
		dU = ge
		goto r
	}
	aor = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < aor {
		goto nj
	}
	aos = aor + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = aos
	if aos != 0 {
		goto nj
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
nj:
	aot = 0
	pJ = m.G1
	bat = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[425])))
	bau = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[57])))
	bav = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[1])))
	baw = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[426])))
	iU = Fn7957(m, pJ+739952, aot, bat, bau, bav, baw)
	a = m.M
	if iU == 0 {
		c = 1
		d = 1129
		goto a
	}
	bax = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iU)
	a = m.M
	aou = m.G1
	bay = *(*int32)(unsafe.Add(a, uint32(aou)+uint32(_consts[1])))
	baz = *(*int32)(unsafe.Add(a, uint32(aou)+uint32(_consts[425])))
	baA = m.Env.PyDict_SetItem(m, bay, baz, iU)
	a = m.M
	if !(0 <= baA) {
		dS = 1129
		dT = aot
		dU = iU
		goto r
	}
	aov = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < aov {
		goto nk
	}
	aow = aov + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = aow
	if aow != 0 {
		goto nk
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
nk:
	aox = 0
	pK = m.G1
	baB = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[427])))
	baC = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[57])))
	baD = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[1])))
	baE = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[428])))
	iV = Fn7957(m, pK+739968, aox, baB, baC, baD, baE)
	a = m.M
	if iV == 0 {
		c = 1
		d = 1196
		goto a
	}
	baF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iV)
	a = m.M
	aoy = m.G1
	baG = *(*int32)(unsafe.Add(a, uint32(aoy)+uint32(_consts[1])))
	baH = *(*int32)(unsafe.Add(a, uint32(aoy)+uint32(_consts[427])))
	baI = m.Env.PyDict_SetItem(m, baG, baH, iV)
	a = m.M
	if !(0 <= baI) {
		tH = 0
		q = 1196
		r = aox
		s = tH
		t = tH
		u = tH
		v = tH
		w = iV
		goto c
	}
	aoz = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < aoz {
		goto nl
	}
	aoA = aoz + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = aoA
	if aoA != 0 {
		goto nl
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
nl:
	aoB = 0
	pL = m.G1
	baJ = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[429])))
	baK = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[57])))
	baL = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[1])))
	baM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[430])))
	iW = Fn7957(m, pL+739984, aoB, baJ, baK, baL, baM)
	a = m.M
	if iW == 0 {
		c = 1
		d = 1213
		goto a
	}
	baN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iW)
	a = m.M
	aoC = m.G1
	baO = *(*int32)(unsafe.Add(a, uint32(aoC)+uint32(_consts[1])))
	baP = *(*int32)(unsafe.Add(a, uint32(aoC)+uint32(_consts[429])))
	baQ = m.Env.PyDict_SetItem(m, baO, baP, iW)
	a = m.M
	if !(0 <= baQ) {
		tI = 0
		q = 1213
		r = aoB
		s = tI
		t = tI
		u = tI
		v = tI
		w = iW
		goto c
	}
	aoD = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < aoD {
		goto nm
	}
	aoE = aoD + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = aoE
	if aoE != 0 {
		goto nm
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
nm:
	aoF = 0
	pM = m.G1
	baR = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[431])))
	baS = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[57])))
	baT = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[1])))
	baU = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[432])))
	iX = Fn7957(m, pM+740000, aoF, baR, baS, baT, baU)
	a = m.M
	if iX == 0 {
		c = 1
		d = 1228
		goto a
	}
	baV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iX)
	a = m.M
	aoG = m.G1
	baW = *(*int32)(unsafe.Add(a, uint32(aoG)+uint32(_consts[1])))
	baX = *(*int32)(unsafe.Add(a, uint32(aoG)+uint32(_consts[431])))
	baY = m.Env.PyDict_SetItem(m, baW, baX, iX)
	a = m.M
	if !(0 <= baY) {
		tJ = 0
		q = 1228
		r = aoF
		s = tJ
		t = tJ
		u = tJ
		v = tJ
		w = iX
		goto c
	}
	aoH = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < aoH {
		goto nn
	}
	aoI = aoH + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = aoI
	if aoI != 0 {
		goto nn
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
nn:
	aoJ = 0
	pN = m.G1
	baZ = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[433])))
	ba0 = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[57])))
	ba1 = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[1])))
	ba2 = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[434])))
	iY = Fn7957(m, pN+740016, aoJ, baZ, ba0, ba1, ba2)
	a = m.M
	if iY == 0 {
		c = 1
		d = 1244
		goto a
	}
	ba3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iY)
	a = m.M
	aoK = m.G1
	ba4 = *(*int32)(unsafe.Add(a, uint32(aoK)+uint32(_consts[1])))
	ba5 = *(*int32)(unsafe.Add(a, uint32(aoK)+uint32(_consts[433])))
	ba6 = m.Env.PyDict_SetItem(m, ba4, ba5, iY)
	a = m.M
	if !(0 <= ba6) {
		tK = 0
		q = 1244
		r = aoJ
		s = tK
		t = tK
		u = tK
		v = tK
		w = iY
		goto c
	}
	aoL = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < aoL {
		goto no
	}
	aoM = aoL + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = aoM
	if aoM != 0 {
		goto no
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
no:
	aoN = 0
	pO = m.G1
	ba7 = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[435])))
	ba8 = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[57])))
	ba9 = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[1])))
	bba = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[436])))
	iZ = Fn7957(m, pO+740032, aoN, ba7, ba8, ba9, bba)
	a = m.M
	if iZ == 0 {
		c = 1
		d = 1286
		goto a
	}
	bbb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iZ)
	a = m.M
	aoO = m.G1
	bbc = *(*int32)(unsafe.Add(a, uint32(aoO)+uint32(_consts[1])))
	bbd = *(*int32)(unsafe.Add(a, uint32(aoO)+uint32(_consts[435])))
	bbe = m.Env.PyDict_SetItem(m, bbc, bbd, iZ)
	a = m.M
	if !(0 <= bbe) {
		tL = 0
		q = 1286
		r = aoN
		s = tL
		t = tL
		u = tL
		v = tL
		w = iZ
		goto c
	}
	aoP = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < aoP {
		goto np
	}
	aoQ = aoP + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = aoQ
	if aoQ != 0 {
		goto np
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
np:
	aoR = 0
	pP = m.G1
	bbf = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[437])))
	bbg = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[57])))
	bbh = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[1])))
	bbi = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[438])))
	i0 = Fn7957(m, pP+740048, aoR, bbf, bbg, bbh, bbi)
	a = m.M
	if i0 == 0 {
		c = 1
		d = 1311
		goto a
	}
	bbj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i0)
	a = m.M
	aoS = m.G1
	bbk = *(*int32)(unsafe.Add(a, uint32(aoS)+uint32(_consts[1])))
	bbl = *(*int32)(unsafe.Add(a, uint32(aoS)+uint32(_consts[437])))
	bbm = m.Env.PyDict_SetItem(m, bbk, bbl, i0)
	a = m.M
	if !(0 <= bbm) {
		tM = 0
		q = 1311
		r = aoR
		s = tM
		t = tM
		u = tM
		v = tM
		w = i0
		goto c
	}
	aoT = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < aoT {
		goto nq
	}
	aoU = aoT + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = aoU
	if aoU != 0 {
		goto nq
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
nq:
	aoV = 0
	pQ = m.G1
	bbn = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[439])))
	bbo = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[57])))
	bbp = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[1])))
	bbq = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[440])))
	i1 = Fn7957(m, pQ+740064, aoV, bbn, bbo, bbp, bbq)
	a = m.M
	if i1 == 0 {
		c = 1
		d = 1324
		goto a
	}
	bbr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i1)
	a = m.M
	aoW = m.G1
	bbs = *(*int32)(unsafe.Add(a, uint32(aoW)+uint32(_consts[1])))
	bbt = *(*int32)(unsafe.Add(a, uint32(aoW)+uint32(_consts[439])))
	bbu = m.Env.PyDict_SetItem(m, bbs, bbt, i1)
	a = m.M
	if !(0 <= bbu) {
		tN = 0
		q = 1324
		r = aoV
		s = tN
		t = tN
		u = tN
		v = tN
		w = i1
		goto c
	}
	aoX = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < aoX {
		goto nr
	}
	aoY = aoX + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = aoY
	if aoY != 0 {
		goto nr
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
nr:
	aoZ = 0
	pR = m.G1
	bbv = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[441])))
	bbw = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[57])))
	bbx = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[1])))
	bby = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[442])))
	i2 = Fn7957(m, pR+740080, aoZ, bbv, bbw, bbx, bby)
	a = m.M
	if i2 == 0 {
		c = 1
		d = 1342
		goto a
	}
	bbz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i2)
	a = m.M
	ao0 = m.G1
	bbA = *(*int32)(unsafe.Add(a, uint32(ao0)+uint32(_consts[1])))
	bbB = *(*int32)(unsafe.Add(a, uint32(ao0)+uint32(_consts[441])))
	bbC = m.Env.PyDict_SetItem(m, bbA, bbB, i2)
	a = m.M
	if !(0 <= bbC) {
		tO = 0
		q = 1342
		r = aoZ
		s = tO
		t = tO
		u = tO
		v = tO
		w = i2
		goto c
	}
	ao1 = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < ao1 {
		goto ns
	}
	ao2 = ao1 + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = ao2
	if ao2 != 0 {
		goto ns
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
ns:
	ao3 = 0
	pS = m.G1
	bbD = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[443])))
	bbE = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[57])))
	bbF = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[1])))
	bbG = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[444])))
	i3 = Fn7957(m, pS+740096, ao3, bbD, bbE, bbF, bbG)
	a = m.M
	if i3 == 0 {
		c = 1
		d = 1369
		goto a
	}
	bbH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i3)
	a = m.M
	ao4 = m.G1
	bbI = *(*int32)(unsafe.Add(a, uint32(ao4)+uint32(_consts[1])))
	bbJ = *(*int32)(unsafe.Add(a, uint32(ao4)+uint32(_consts[443])))
	bbK = m.Env.PyDict_SetItem(m, bbI, bbJ, i3)
	a = m.M
	if !(0 <= bbK) {
		tP = 0
		q = 1369
		r = ao3
		s = tP
		t = tP
		u = tP
		v = tP
		w = i3
		goto c
	}
	ao5 = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < ao5 {
		goto nt
	}
	ao6 = ao5 + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = ao6
	if ao6 != 0 {
		goto nt
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
nt:
	ao7 = 0
	pT = m.G1
	bbL = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[445])))
	bbM = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[57])))
	bbN = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[1])))
	bbO = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[446])))
	i4 = Fn7957(m, pT+740112, ao7, bbL, bbM, bbN, bbO)
	a = m.M
	if i4 == 0 {
		c = 1
		d = 1388
		goto a
	}
	bbP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i4)
	a = m.M
	ao8 = m.G1
	bbQ = *(*int32)(unsafe.Add(a, uint32(ao8)+uint32(_consts[1])))
	bbR = *(*int32)(unsafe.Add(a, uint32(ao8)+uint32(_consts[445])))
	bbS = m.Env.PyDict_SetItem(m, bbQ, bbR, i4)
	a = m.M
	if !(0 <= bbS) {
		tQ = 0
		q = 1388
		r = ao7
		s = tQ
		t = tQ
		u = tQ
		v = tQ
		w = i4
		goto c
	}
	ao9 = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < ao9 {
		goto nu
	}
	apa = ao9 + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = apa
	if apa != 0 {
		goto nu
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
nu:
	apb = 0
	pU = m.G1
	bbT = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[447])))
	bbU = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[57])))
	bbV = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[1])))
	bbW = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[448])))
	i5 = Fn7957(m, pU+740128, apb, bbT, bbU, bbV, bbW)
	a = m.M
	if i5 == 0 {
		c = 1
		d = 1413
		goto a
	}
	bbX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i5)
	a = m.M
	apc = m.G1
	bbY = *(*int32)(unsafe.Add(a, uint32(apc)+uint32(_consts[1])))
	bbZ = *(*int32)(unsafe.Add(a, uint32(apc)+uint32(_consts[447])))
	bb0 = m.Env.PyDict_SetItem(m, bbY, bbZ, i5)
	a = m.M
	if !(0 <= bb0) {
		tR = 0
		q = 1413
		r = apb
		s = tR
		t = tR
		u = tR
		v = tR
		w = i5
		goto c
	}
	apd = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < apd {
		goto nv
	}
	ape = apd + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = ape
	if ape != 0 {
		goto nv
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
nv:
	apf = 0
	pV = m.G1
	bb1 = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[449])))
	bb2 = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[57])))
	bb3 = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[1])))
	bb4 = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[450])))
	i6 = Fn7957(m, pV+740144, apf, bb1, bb2, bb3, bb4)
	a = m.M
	if i6 == 0 {
		c = 1
		d = 1447
		goto a
	}
	bb5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i6)
	a = m.M
	apg = m.G1
	bb6 = *(*int32)(unsafe.Add(a, uint32(apg)+uint32(_consts[1])))
	bb7 = *(*int32)(unsafe.Add(a, uint32(apg)+uint32(_consts[449])))
	bb8 = m.Env.PyDict_SetItem(m, bb6, bb7, i6)
	a = m.M
	if !(0 <= bb8) {
		tS = 0
		q = 1447
		r = apf
		s = tS
		t = tS
		u = tS
		v = tS
		w = i6
		goto c
	}
	aph = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < aph {
		goto nw
	}
	api = aph + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = api
	if api != 0 {
		goto nw
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
nw:
	apj = 0
	pW = m.G1
	bb9 = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[451])))
	bca = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[57])))
	bcb = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[1])))
	bcc = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[452])))
	i7 = Fn7957(m, pW+740160, apj, bb9, bca, bcb, bcc)
	a = m.M
	if i7 == 0 {
		c = 1
		d = 1495
		goto a
	}
	bcd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i7)
	a = m.M
	apk = m.G1
	bce = *(*int32)(unsafe.Add(a, uint32(apk)+uint32(_consts[1])))
	bcf = *(*int32)(unsafe.Add(a, uint32(apk)+uint32(_consts[451])))
	bcg = m.Env.PyDict_SetItem(m, bce, bcf, i7)
	a = m.M
	if !(0 <= bcg) {
		tT = 0
		q = 1495
		r = apj
		s = tT
		t = tT
		u = tT
		v = tT
		w = i7
		goto c
	}
	apl = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < apl {
		goto nx
	}
	apm = apl + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = apm
	if apm != 0 {
		goto nx
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
nx:
	apn = 0
	pX = m.G1
	bch = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[453])))
	bci = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[57])))
	bcj = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[1])))
	bck = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[454])))
	i8 = Fn7957(m, pX+740176, apn, bch, bci, bcj, bck)
	a = m.M
	if i8 == 0 {
		c = 1
		d = 1529
		goto a
	}
	bcl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i8)
	a = m.M
	apo = m.G1
	bcm = *(*int32)(unsafe.Add(a, uint32(apo)+uint32(_consts[1])))
	bcn = *(*int32)(unsafe.Add(a, uint32(apo)+uint32(_consts[453])))
	bco = m.Env.PyDict_SetItem(m, bcm, bcn, i8)
	a = m.M
	if !(0 <= bco) {
		tU = 0
		q = 1529
		r = apn
		s = tU
		t = tU
		u = tU
		v = tU
		w = i8
		goto c
	}
	app = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < app {
		goto ny
	}
	apq = app + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = apq
	if apq != 0 {
		goto ny
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
ny:
	apr = 0
	pY = m.G1
	bcp = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[455])))
	bcq = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[57])))
	bcr = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[1])))
	bcs = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[456])))
	i9 = Fn7957(m, pY+740192, apr, bcp, bcq, bcr, bcs)
	a = m.M
	if i9 == 0 {
		c = 1
		d = 1581
		goto a
	}
	bct = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i9)
	a = m.M
	aps = m.G1
	bcu = *(*int32)(unsafe.Add(a, uint32(aps)+uint32(_consts[1])))
	bcv = *(*int32)(unsafe.Add(a, uint32(aps)+uint32(_consts[455])))
	bcw = m.Env.PyDict_SetItem(m, bcu, bcv, i9)
	a = m.M
	if !(0 <= bcw) {
		tV = 0
		q = 1581
		r = apr
		s = tV
		t = tV
		u = tV
		v = tV
		w = i9
		goto c
	}
	apt = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < apt {
		goto nz
	}
	apu = apt + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = apu
	if apu != 0 {
		goto nz
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
nz:
	apv = 0
	pZ = m.G1
	bcx = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[457])))
	bcy = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[57])))
	bcz = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[1])))
	bcA = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[458])))
	ja = Fn7957(m, pZ+740208, apv, bcx, bcy, bcz, bcA)
	a = m.M
	if ja == 0 {
		c = 1
		d = 1601
		goto a
	}
	bcB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ja)
	a = m.M
	apw = m.G1
	bcC = *(*int32)(unsafe.Add(a, uint32(apw)+uint32(_consts[1])))
	bcD = *(*int32)(unsafe.Add(a, uint32(apw)+uint32(_consts[457])))
	bcE = m.Env.PyDict_SetItem(m, bcC, bcD, ja)
	a = m.M
	if !(0 <= bcE) {
		tW = 0
		q = 1601
		r = apv
		s = tW
		t = tW
		u = tW
		v = tW
		w = ja
		goto c
	}
	apx = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < apx {
		goto nA
	}
	apy = apx + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = apy
	if apy != 0 {
		goto nA
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
nA:
	apz = 0
	p0 = m.G1
	bcF = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[459])))
	bcG = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[57])))
	bcH = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[1])))
	bcI = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[460])))
	jb = Fn7957(m, p0+740224, apz, bcF, bcG, bcH, bcI)
	a = m.M
	if jb == 0 {
		c = 1
		d = 1609
		goto a
	}
	bcJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jb)
	a = m.M
	apA = m.G1
	bcK = *(*int32)(unsafe.Add(a, uint32(apA)+uint32(_consts[1])))
	bcL = *(*int32)(unsafe.Add(a, uint32(apA)+uint32(_consts[459])))
	bcM = m.Env.PyDict_SetItem(m, bcK, bcL, jb)
	a = m.M
	if !(0 <= bcM) {
		tX = 0
		q = 1609
		r = apz
		s = tX
		t = tX
		u = tX
		v = tX
		w = jb
		goto c
	}
	apB = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < apB {
		goto nB
	}
	apC = apB + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = apC
	if apC != 0 {
		goto nB
	}
	m.Env.X_Py_Dealloc(m, jb)
	a = m.M
nB:
	apD = 0
	p1 = m.G1
	bcN = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[461])))
	bcO = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[57])))
	bcP = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[1])))
	bcQ = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[462])))
	jc = Fn7957(m, p1+740240, apD, bcN, bcO, bcP, bcQ)
	a = m.M
	if jc == 0 {
		c = 1
		d = 1648
		goto a
	}
	bcR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jc)
	a = m.M
	apE = m.G1
	bcS = *(*int32)(unsafe.Add(a, uint32(apE)+uint32(_consts[1])))
	bcT = *(*int32)(unsafe.Add(a, uint32(apE)+uint32(_consts[461])))
	bcU = m.Env.PyDict_SetItem(m, bcS, bcT, jc)
	a = m.M
	if !(0 <= bcU) {
		tY = 0
		q = 1648
		r = apD
		s = tY
		t = tY
		u = tY
		v = tY
		w = jc
		goto c
	}
	apF = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < apF {
		goto nC
	}
	apG = apF + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = apG
	if apG != 0 {
		goto nC
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
nC:
	apH = 0
	p2 = m.G1
	bcV = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[463])))
	bcW = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[57])))
	bcX = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[1])))
	bcY = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[464])))
	jd = Fn7957(m, p2+740256, apH, bcV, bcW, bcX, bcY)
	a = m.M
	if jd == 0 {
		c = 1
		d = 1686
		goto a
	}
	bcZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jd)
	a = m.M
	apI = m.G1
	bc0 = *(*int32)(unsafe.Add(a, uint32(apI)+uint32(_consts[1])))
	bc1 = *(*int32)(unsafe.Add(a, uint32(apI)+uint32(_consts[463])))
	bc2 = m.Env.PyDict_SetItem(m, bc0, bc1, jd)
	a = m.M
	if !(0 <= bc2) {
		tZ = 0
		q = 1686
		r = apH
		s = tZ
		t = tZ
		u = tZ
		v = tZ
		w = jd
		goto c
	}
	apJ = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < apJ {
		goto nD
	}
	apK = apJ + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = apK
	if apK != 0 {
		goto nD
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
nD:
	apL = 0
	p3 = m.G1
	bc3 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[465])))
	bc4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[57])))
	bc5 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[1])))
	bc6 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[466])))
	je = Fn7957(m, p3+740272, apL, bc3, bc4, bc5, bc6)
	a = m.M
	if je == 0 {
		c = 1
		d = 1702
		goto a
	}
	bc7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, je)
	a = m.M
	apM = m.G1
	bc8 = *(*int32)(unsafe.Add(a, uint32(apM)+uint32(_consts[1])))
	bc9 = *(*int32)(unsafe.Add(a, uint32(apM)+uint32(_consts[465])))
	bda = m.Env.PyDict_SetItem(m, bc8, bc9, je)
	a = m.M
	if !(0 <= bda) {
		t0 = 0
		q = 1702
		r = apL
		s = t0
		t = t0
		u = t0
		v = t0
		w = je
		goto c
	}
	apN = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < apN {
		goto nE
	}
	apO = apN + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = apO
	if apO != 0 {
		goto nE
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
nE:
	apP = 0
	p4 = m.G1
	bdb = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[467])))
	bdc = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[57])))
	bdd = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[1])))
	bde = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[468])))
	jf = Fn7957(m, p4+740288, apP, bdb, bdc, bdd, bde)
	a = m.M
	if jf == 0 {
		c = 1
		d = 1745
		goto a
	}
	bdf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jf)
	a = m.M
	apQ = m.G1
	bdg = *(*int32)(unsafe.Add(a, uint32(apQ)+uint32(_consts[1])))
	bdh = *(*int32)(unsafe.Add(a, uint32(apQ)+uint32(_consts[467])))
	bdi = m.Env.PyDict_SetItem(m, bdg, bdh, jf)
	a = m.M
	if !(0 <= bdi) {
		t1 = 0
		q = 1745
		r = apP
		s = t1
		t = t1
		u = t1
		v = t1
		w = jf
		goto c
	}
	apR = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < apR {
		goto nF
	}
	apS = apR + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = apS
	if apS != 0 {
		goto nF
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
nF:
	apT = 0
	p5 = m.G1
	bdj = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[469])))
	bdk = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[57])))
	bdl = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[1])))
	bdm = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[470])))
	jg = Fn7957(m, p5+740304, apT, bdj, bdk, bdl, bdm)
	a = m.M
	if jg == 0 {
		c = 1
		d = 1791
		goto a
	}
	bdn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jg)
	a = m.M
	apU = m.G1
	bdo = *(*int32)(unsafe.Add(a, uint32(apU)+uint32(_consts[1])))
	bdp = *(*int32)(unsafe.Add(a, uint32(apU)+uint32(_consts[469])))
	bdq = m.Env.PyDict_SetItem(m, bdo, bdp, jg)
	a = m.M
	if !(0 <= bdq) {
		t2 = 0
		q = 1791
		r = apT
		s = t2
		t = t2
		u = t2
		v = t2
		w = jg
		goto c
	}
	apV = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < apV {
		goto nG
	}
	apW = apV + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = apW
	if apW != 0 {
		goto nG
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
nG:
	apX = 0
	p6 = m.G1
	bdr = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[471])))
	bds = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[57])))
	bdt = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[1])))
	bdu = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[472])))
	jh = Fn7957(m, p6+740320, apX, bdr, bds, bdt, bdu)
	a = m.M
	if jh == 0 {
		c = 1
		d = 1806
		goto a
	}
	bdv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jh)
	a = m.M
	apY = m.G1
	bdw = *(*int32)(unsafe.Add(a, uint32(apY)+uint32(_consts[1])))
	bdx = *(*int32)(unsafe.Add(a, uint32(apY)+uint32(_consts[471])))
	bdy = m.Env.PyDict_SetItem(m, bdw, bdx, jh)
	a = m.M
	if !(0 <= bdy) {
		t3 = 0
		q = 1806
		r = apX
		s = t3
		t = t3
		u = t3
		v = t3
		w = jh
		goto c
	}
	apZ = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < apZ {
		goto nH
	}
	ap0 = apZ + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = ap0
	if ap0 != 0 {
		goto nH
	}
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
nH:
	ap1 = 0
	p7 = m.G1
	bdz = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[473])))
	bdA = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[57])))
	bdB = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[1])))
	bdC = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[474])))
	ji = Fn7957(m, p7+740336, ap1, bdz, bdA, bdB, bdC)
	a = m.M
	if ji == 0 {
		c = 1
		d = 1842
		goto a
	}
	bdD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ji)
	a = m.M
	ap2 = m.G1
	bdE = *(*int32)(unsafe.Add(a, uint32(ap2)+uint32(_consts[1])))
	bdF = *(*int32)(unsafe.Add(a, uint32(ap2)+uint32(_consts[473])))
	bdG = m.Env.PyDict_SetItem(m, bdE, bdF, ji)
	a = m.M
	if !(0 <= bdG) {
		t4 = 0
		q = 1842
		r = ap1
		s = t4
		t = t4
		u = t4
		v = t4
		w = ji
		goto c
	}
	ap3 = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < ap3 {
		goto nI
	}
	ap4 = ap3 + -1
	*(*int32)(unsafe.Add(a, uint32(ji))) = ap4
	if ap4 != 0 {
		goto nI
	}
	m.Env.X_Py_Dealloc(m, ji)
	a = m.M
nI:
	ap5 = 0
	p8 = m.G1
	bdH = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[475])))
	bdI = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[57])))
	bdJ = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[1])))
	bdK = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[476])))
	jj = Fn7957(m, p8+740352, ap5, bdH, bdI, bdJ, bdK)
	a = m.M
	if jj == 0 {
		c = 1
		d = 1863
		goto a
	}
	bdL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jj)
	a = m.M
	ap6 = m.G1
	bdM = *(*int32)(unsafe.Add(a, uint32(ap6)+uint32(_consts[1])))
	bdN = *(*int32)(unsafe.Add(a, uint32(ap6)+uint32(_consts[475])))
	bdO = m.Env.PyDict_SetItem(m, bdM, bdN, jj)
	a = m.M
	if !(0 <= bdO) {
		t5 = 0
		q = 1863
		r = ap5
		s = t5
		t = t5
		u = t5
		v = t5
		w = jj
		goto c
	}
	ap7 = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < ap7 {
		goto nJ
	}
	ap8 = ap7 + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = ap8
	if ap8 != 0 {
		goto nJ
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
nJ:
	ap9 = 0
	p9 = m.G1
	bdP = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[477])))
	bdQ = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[57])))
	bdR = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[1])))
	bdS = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[478])))
	jk = Fn7957(m, p9+740368, ap9, bdP, bdQ, bdR, bdS)
	a = m.M
	if jk == 0 {
		c = 1
		d = 1881
		goto a
	}
	bdT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jk)
	a = m.M
	aqa = m.G1
	bdU = *(*int32)(unsafe.Add(a, uint32(aqa)+uint32(_consts[1])))
	bdV = *(*int32)(unsafe.Add(a, uint32(aqa)+uint32(_consts[477])))
	bdW = m.Env.PyDict_SetItem(m, bdU, bdV, jk)
	a = m.M
	if !(0 <= bdW) {
		t6 = 0
		q = 1881
		r = ap9
		s = t6
		t = t6
		u = t6
		v = t6
		w = jk
		goto c
	}
	aqb = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < aqb {
		goto nK
	}
	aqc = aqb + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = aqc
	if aqc != 0 {
		goto nK
	}
	m.Env.X_Py_Dealloc(m, jk)
	a = m.M
nK:
	aqd = 0
	qa = m.G1
	bdX = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[479])))
	bdY = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[57])))
	bdZ = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[1])))
	bd0 = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[480])))
	jl = Fn7957(m, qa+740384, aqd, bdX, bdY, bdZ, bd0)
	a = m.M
	if jl == 0 {
		c = 1
		d = 1938
		goto a
	}
	bd1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jl)
	a = m.M
	aqe = m.G1
	bd2 = *(*int32)(unsafe.Add(a, uint32(aqe)+uint32(_consts[1])))
	bd3 = *(*int32)(unsafe.Add(a, uint32(aqe)+uint32(_consts[479])))
	bd4 = m.Env.PyDict_SetItem(m, bd2, bd3, jl)
	a = m.M
	if !(0 <= bd4) {
		t7 = 0
		q = 1938
		r = aqd
		s = t7
		t = t7
		u = t7
		v = t7
		w = jl
		goto c
	}
	aqf = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < aqf {
		goto nL
	}
	aqg = aqf + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = aqg
	if aqg != 0 {
		goto nL
	}
	m.Env.X_Py_Dealloc(m, jl)
	a = m.M
nL:
	aqh = 0
	qb = m.G1
	bd5 = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[481])))
	bd6 = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[57])))
	bd7 = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[1])))
	bd8 = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[482])))
	jm = Fn7957(m, qb+740400, aqh, bd5, bd6, bd7, bd8)
	a = m.M
	if jm == 0 {
		c = 1
		d = 1975
		goto a
	}
	bd9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jm)
	a = m.M
	aqi = m.G1
	bea = *(*int32)(unsafe.Add(a, uint32(aqi)+uint32(_consts[1])))
	beb = *(*int32)(unsafe.Add(a, uint32(aqi)+uint32(_consts[481])))
	bec = m.Env.PyDict_SetItem(m, bea, beb, jm)
	a = m.M
	if !(0 <= bec) {
		t8 = 0
		q = 1975
		r = aqh
		s = t8
		t = t8
		u = t8
		v = t8
		w = jm
		goto c
	}
	aqj = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < aqj {
		goto nM
	}
	aqk = aqj + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = aqk
	if aqk != 0 {
		goto nM
	}
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
nM:
	aql = 0
	qc = m.G1
	bed = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[483])))
	bee = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[57])))
	bef = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[1])))
	beg = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[484])))
	jn = Fn7957(m, qc+740416, aql, bed, bee, bef, beg)
	a = m.M
	if jn == 0 {
		c = 1
		d = 2005
		goto a
	}
	beh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jn)
	a = m.M
	aqm = m.G1
	bei = *(*int32)(unsafe.Add(a, uint32(aqm)+uint32(_consts[1])))
	bej = *(*int32)(unsafe.Add(a, uint32(aqm)+uint32(_consts[483])))
	bek = m.Env.PyDict_SetItem(m, bei, bej, jn)
	a = m.M
	if !(0 <= bek) {
		t9 = 0
		q = 2005
		r = aql
		s = t9
		t = t9
		u = t9
		v = t9
		w = jn
		goto c
	}
	aqn = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < aqn {
		goto nN
	}
	aqo = aqn + -1
	*(*int32)(unsafe.Add(a, uint32(jn))) = aqo
	if aqo != 0 {
		goto nN
	}
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
nN:
	aqp = 0
	qd = m.G1
	bel = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[485])))
	bem = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[57])))
	ben = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[1])))
	beo = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[486])))
	jo = Fn7957(m, qd+740432, aqp, bel, bem, ben, beo)
	a = m.M
	if jo == 0 {
		c = 1
		d = 2034
		goto a
	}
	bep = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jo)
	a = m.M
	aqq = m.G1
	beq = *(*int32)(unsafe.Add(a, uint32(aqq)+uint32(_consts[1])))
	ber = *(*int32)(unsafe.Add(a, uint32(aqq)+uint32(_consts[485])))
	bes = m.Env.PyDict_SetItem(m, beq, ber, jo)
	a = m.M
	if !(0 <= bes) {
		ua = 0
		q = 2034
		r = aqp
		s = ua
		t = ua
		u = ua
		v = ua
		w = jo
		goto c
	}
	aqr = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < aqr {
		goto nO
	}
	aqs = aqr + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = aqs
	if aqs != 0 {
		goto nO
	}
	m.Env.X_Py_Dealloc(m, jo)
	a = m.M
nO:
	aqt = 0
	qe = m.G1
	bet = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[487])))
	beu = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[57])))
	bev = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[1])))
	bew = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[488])))
	jp = Fn7957(m, qe+740448, aqt, bet, beu, bev, bew)
	a = m.M
	if jp == 0 {
		c = 1
		d = 2087
		goto a
	}
	bex = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jp)
	a = m.M
	aqu = m.G1
	bey = *(*int32)(unsafe.Add(a, uint32(aqu)+uint32(_consts[1])))
	bez = *(*int32)(unsafe.Add(a, uint32(aqu)+uint32(_consts[487])))
	beA = m.Env.PyDict_SetItem(m, bey, bez, jp)
	a = m.M
	if !(0 <= beA) {
		ub = 0
		q = 2087
		r = aqt
		s = ub
		t = ub
		u = ub
		v = ub
		w = jp
		goto c
	}
	aqv = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < aqv {
		goto nP
	}
	aqw = aqv + -1
	*(*int32)(unsafe.Add(a, uint32(jp))) = aqw
	if aqw != 0 {
		goto nP
	}
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
nP:
	aqx = 0
	qf = m.G1
	beB = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[489])))
	beC = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[57])))
	beD = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[1])))
	beE = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[490])))
	jq = Fn7957(m, qf+740464, aqx, beB, beC, beD, beE)
	a = m.M
	if jq == 0 {
		c = 1
		d = 2109
		goto a
	}
	beF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jq)
	a = m.M
	aqy = m.G1
	beG = *(*int32)(unsafe.Add(a, uint32(aqy)+uint32(_consts[1])))
	beH = *(*int32)(unsafe.Add(a, uint32(aqy)+uint32(_consts[489])))
	beI = m.Env.PyDict_SetItem(m, beG, beH, jq)
	a = m.M
	if !(0 <= beI) {
		uc = 0
		q = 2109
		r = aqx
		s = uc
		t = uc
		u = uc
		v = uc
		w = jq
		goto c
	}
	aqz = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < aqz {
		goto nQ
	}
	aqA = aqz + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = aqA
	if aqA != 0 {
		goto nQ
	}
	m.Env.X_Py_Dealloc(m, jq)
	a = m.M
nQ:
	aqB = 0
	qg = m.G1
	beJ = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[491])))
	beK = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[57])))
	beL = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[1])))
	beM = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[492])))
	jr = Fn7957(m, qg+740480, aqB, beJ, beK, beL, beM)
	a = m.M
	if jr == 0 {
		c = 1
		d = 2178
		goto a
	}
	beN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jr)
	a = m.M
	aqC = m.G1
	beO = *(*int32)(unsafe.Add(a, uint32(aqC)+uint32(_consts[1])))
	beP = *(*int32)(unsafe.Add(a, uint32(aqC)+uint32(_consts[491])))
	beQ = m.Env.PyDict_SetItem(m, beO, beP, jr)
	a = m.M
	if !(0 <= beQ) {
		ud = 0
		q = 2178
		r = aqB
		s = ud
		t = ud
		u = ud
		v = ud
		w = jr
		goto c
	}
	aqD = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < aqD {
		goto nR
	}
	aqE = aqD + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = aqE
	if aqE != 0 {
		goto nR
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
nR:
	aqF = 0
	qh = m.G1
	beR = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[493])))
	beS = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[57])))
	beT = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[1])))
	beU = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[494])))
	js = Fn7957(m, qh+740496, aqF, beR, beS, beT, beU)
	a = m.M
	if js == 0 {
		c = 1
		d = 2198
		goto a
	}
	beV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, js)
	a = m.M
	aqG = m.G1
	beW = *(*int32)(unsafe.Add(a, uint32(aqG)+uint32(_consts[1])))
	beX = *(*int32)(unsafe.Add(a, uint32(aqG)+uint32(_consts[493])))
	beY = m.Env.PyDict_SetItem(m, beW, beX, js)
	a = m.M
	if !(0 <= beY) {
		ue = 0
		q = 2198
		r = aqF
		s = ue
		t = ue
		u = ue
		v = ue
		w = js
		goto c
	}
	aqH = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < aqH {
		goto nS
	}
	aqI = aqH + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = aqI
	if aqI != 0 {
		goto nS
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
nS:
	aqJ = 0
	qi = m.G1
	beZ = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[495])))
	be0 = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[57])))
	be1 = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[1])))
	be2 = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[496])))
	jt = Fn7957(m, qi+740512, aqJ, beZ, be0, be1, be2)
	a = m.M
	if jt == 0 {
		c = 1
		d = 2232
		goto a
	}
	be3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jt)
	a = m.M
	aqK = m.G1
	be4 = *(*int32)(unsafe.Add(a, uint32(aqK)+uint32(_consts[1])))
	be5 = *(*int32)(unsafe.Add(a, uint32(aqK)+uint32(_consts[495])))
	be6 = m.Env.PyDict_SetItem(m, be4, be5, jt)
	a = m.M
	if !(0 <= be6) {
		uf = 0
		q = 2232
		r = aqJ
		s = uf
		t = uf
		u = uf
		v = uf
		w = jt
		goto c
	}
	aqL = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < aqL {
		goto nT
	}
	aqM = aqL + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = aqM
	if aqM != 0 {
		goto nT
	}
	m.Env.X_Py_Dealloc(m, jt)
	a = m.M
nT:
	aqN = 0
	qj = m.G1
	be7 = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[497])))
	be8 = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[57])))
	be9 = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[1])))
	bfa = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[498])))
	ju = Fn7957(m, qj+740528, aqN, be7, be8, be9, bfa)
	a = m.M
	if ju == 0 {
		c = 1
		d = 2300
		goto a
	}
	bfb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ju)
	a = m.M
	aqO = m.G1
	bfc = *(*int32)(unsafe.Add(a, uint32(aqO)+uint32(_consts[1])))
	bfd = *(*int32)(unsafe.Add(a, uint32(aqO)+uint32(_consts[497])))
	bfe = m.Env.PyDict_SetItem(m, bfc, bfd, ju)
	a = m.M
	if !(0 <= bfe) {
		ug = 0
		q = 2300
		r = aqN
		s = ug
		t = ug
		u = ug
		v = ug
		w = ju
		goto c
	}
	aqP = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < aqP {
		goto nU
	}
	aqQ = aqP + -1
	*(*int32)(unsafe.Add(a, uint32(ju))) = aqQ
	if aqQ != 0 {
		goto nU
	}
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
nU:
	aqR = 0
	qk = m.G1
	bff = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[499])))
	bfg = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[57])))
	bfh = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[1])))
	bfi = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[500])))
	jv = Fn7957(m, qk+740544, aqR, bff, bfg, bfh, bfi)
	a = m.M
	if jv == 0 {
		c = 1
		d = 2318
		goto a
	}
	bfj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jv)
	a = m.M
	aqS = m.G1
	bfk = *(*int32)(unsafe.Add(a, uint32(aqS)+uint32(_consts[1])))
	bfl = *(*int32)(unsafe.Add(a, uint32(aqS)+uint32(_consts[499])))
	bfm = m.Env.PyDict_SetItem(m, bfk, bfl, jv)
	a = m.M
	if !(0 <= bfm) {
		uh = 0
		q = 2318
		r = aqR
		s = uh
		t = uh
		u = uh
		v = uh
		w = jv
		goto c
	}
	aqT = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < aqT {
		goto nV
	}
	aqU = aqT + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = aqU
	if aqU != 0 {
		goto nV
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
nV:
	aqV = 0
	ql = m.G1
	bfn = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[501])))
	bfo = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[57])))
	bfp = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[1])))
	bfq = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[502])))
	jw = Fn7957(m, ql+740560, aqV, bfn, bfo, bfp, bfq)
	a = m.M
	if jw == 0 {
		c = 1
		d = 2337
		goto a
	}
	bfr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jw)
	a = m.M
	aqW = m.G1
	bfs = *(*int32)(unsafe.Add(a, uint32(aqW)+uint32(_consts[1])))
	bft = *(*int32)(unsafe.Add(a, uint32(aqW)+uint32(_consts[501])))
	bfu = m.Env.PyDict_SetItem(m, bfs, bft, jw)
	a = m.M
	if !(0 <= bfu) {
		ui = 0
		q = 2337
		r = aqV
		s = ui
		t = ui
		u = ui
		v = ui
		w = jw
		goto c
	}
	aqX = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < aqX {
		goto nW
	}
	aqY = aqX + -1
	*(*int32)(unsafe.Add(a, uint32(jw))) = aqY
	if aqY != 0 {
		goto nW
	}
	m.Env.X_Py_Dealloc(m, jw)
	a = m.M
nW:
	aqZ = 0
	qm = m.G1
	bfv = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[503])))
	bfw = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[57])))
	bfx = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[1])))
	bfy = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[504])))
	jx = Fn7957(m, qm+740576, aqZ, bfv, bfw, bfx, bfy)
	a = m.M
	if jx == 0 {
		c = 1
		d = 2360
		goto a
	}
	bfz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jx)
	a = m.M
	aq0 = m.G1
	bfA = *(*int32)(unsafe.Add(a, uint32(aq0)+uint32(_consts[1])))
	bfB = *(*int32)(unsafe.Add(a, uint32(aq0)+uint32(_consts[503])))
	bfC = m.Env.PyDict_SetItem(m, bfA, bfB, jx)
	a = m.M
	if !(0 <= bfC) {
		uj = 0
		q = 2360
		r = aqZ
		s = uj
		t = uj
		u = uj
		v = uj
		w = jx
		goto c
	}
	aq1 = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < aq1 {
		goto nX
	}
	aq2 = aq1 + -1
	*(*int32)(unsafe.Add(a, uint32(jx))) = aq2
	if aq2 != 0 {
		goto nX
	}
	m.Env.X_Py_Dealloc(m, jx)
	a = m.M
nX:
	aq3 = 0
	qn = m.G1
	bfD = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[505])))
	bfE = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[57])))
	bfF = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[1])))
	bfG = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[506])))
	jy = Fn7957(m, qn+740592, aq3, bfD, bfE, bfF, bfG)
	a = m.M
	if jy == 0 {
		c = 1
		d = 2379
		goto a
	}
	bfH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jy)
	a = m.M
	aq4 = m.G1
	bfI = *(*int32)(unsafe.Add(a, uint32(aq4)+uint32(_consts[1])))
	bfJ = *(*int32)(unsafe.Add(a, uint32(aq4)+uint32(_consts[505])))
	bfK = m.Env.PyDict_SetItem(m, bfI, bfJ, jy)
	a = m.M
	if !(0 <= bfK) {
		uk = 0
		q = 2379
		r = aq3
		s = uk
		t = uk
		u = uk
		v = uk
		w = jy
		goto c
	}
	aq5 = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < aq5 {
		goto nY
	}
	aq6 = aq5 + -1
	*(*int32)(unsafe.Add(a, uint32(jy))) = aq6
	if aq6 != 0 {
		goto nY
	}
	m.Env.X_Py_Dealloc(m, jy)
	a = m.M
nY:
	aq7 = 0
	qo = m.G1
	bfL = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[507])))
	bfM = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[57])))
	bfN = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[1])))
	bfO = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[508])))
	jz = Fn7957(m, qo+740608, aq7, bfL, bfM, bfN, bfO)
	a = m.M
	if jz == 0 {
		c = 1
		d = 2402
		goto a
	}
	bfP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jz)
	a = m.M
	aq8 = m.G1
	bfQ = *(*int32)(unsafe.Add(a, uint32(aq8)+uint32(_consts[1])))
	bfR = *(*int32)(unsafe.Add(a, uint32(aq8)+uint32(_consts[507])))
	bfS = m.Env.PyDict_SetItem(m, bfQ, bfR, jz)
	a = m.M
	if !(0 <= bfS) {
		ul = 0
		q = 2402
		r = aq7
		s = ul
		t = ul
		u = ul
		v = ul
		w = jz
		goto c
	}
	aq9 = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < aq9 {
		goto nZ
	}
	ara = aq9 + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = ara
	if ara != 0 {
		goto nZ
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
nZ:
	arb = 0
	qp = m.G1
	bfT = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[509])))
	bfU = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[57])))
	bfV = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[1])))
	bfW = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[510])))
	jA = Fn7957(m, qp+740624, arb, bfT, bfU, bfV, bfW)
	a = m.M
	if jA == 0 {
		c = 1
		d = 2420
		goto a
	}
	bfX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jA)
	a = m.M
	arc = m.G1
	bfY = *(*int32)(unsafe.Add(a, uint32(arc)+uint32(_consts[1])))
	bfZ = *(*int32)(unsafe.Add(a, uint32(arc)+uint32(_consts[509])))
	bf0 = m.Env.PyDict_SetItem(m, bfY, bfZ, jA)
	a = m.M
	if !(0 <= bf0) {
		um = 0
		q = 2420
		r = arb
		s = um
		t = um
		u = um
		v = um
		w = jA
		goto c
	}
	ard = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < ard {
		goto n0
	}
	are = ard + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = are
	if are != 0 {
		goto n0
	}
	m.Env.X_Py_Dealloc(m, jA)
	a = m.M
n0:
	arf = 0
	qq = m.G1
	bf1 = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[511])))
	bf2 = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[57])))
	bf3 = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[1])))
	bf4 = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[512])))
	jB = Fn7957(m, qq+740640, arf, bf1, bf2, bf3, bf4)
	a = m.M
	if jB == 0 {
		c = 1
		d = 2442
		goto a
	}
	bf5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jB)
	a = m.M
	arg = m.G1
	bf6 = *(*int32)(unsafe.Add(a, uint32(arg)+uint32(_consts[1])))
	bf7 = *(*int32)(unsafe.Add(a, uint32(arg)+uint32(_consts[511])))
	bf8 = m.Env.PyDict_SetItem(m, bf6, bf7, jB)
	a = m.M
	if !(0 <= bf8) {
		un = 0
		q = 2442
		r = arf
		s = un
		t = un
		u = un
		v = un
		w = jB
		goto c
	}
	arh = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < arh {
		goto n1
	}
	ari = arh + -1
	*(*int32)(unsafe.Add(a, uint32(jB))) = ari
	if ari != 0 {
		goto n1
	}
	m.Env.X_Py_Dealloc(m, jB)
	a = m.M
n1:
	arj = 0
	qr = m.G1
	bf9 = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[513])))
	bga = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[57])))
	bgb = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[1])))
	bgc = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[514])))
	jC = Fn7957(m, qr+740656, arj, bf9, bga, bgb, bgc)
	a = m.M
	if jC == 0 {
		c = 1
		d = 2472
		goto a
	}
	bgd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jC)
	a = m.M
	ark = m.G1
	bge = *(*int32)(unsafe.Add(a, uint32(ark)+uint32(_consts[1])))
	bgf = *(*int32)(unsafe.Add(a, uint32(ark)+uint32(_consts[513])))
	bgg = m.Env.PyDict_SetItem(m, bge, bgf, jC)
	a = m.M
	if !(0 <= bgg) {
		uo = 0
		q = 2472
		r = arj
		s = uo
		t = uo
		u = uo
		v = uo
		w = jC
		goto c
	}
	arl = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < arl {
		goto n2
	}
	arm = arl + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = arm
	if arm != 0 {
		goto n2
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
n2:
	arn = 0
	qs = m.G1
	bgh = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[515])))
	bgi = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[57])))
	bgj = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[1])))
	bgk = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[516])))
	jD = Fn7957(m, qs+740672, arn, bgh, bgi, bgj, bgk)
	a = m.M
	if jD == 0 {
		c = 1
		d = 2494
		goto a
	}
	bgl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jD)
	a = m.M
	aro = m.G1
	bgm = *(*int32)(unsafe.Add(a, uint32(aro)+uint32(_consts[1])))
	bgn = *(*int32)(unsafe.Add(a, uint32(aro)+uint32(_consts[515])))
	bgo = m.Env.PyDict_SetItem(m, bgm, bgn, jD)
	a = m.M
	if !(0 <= bgo) {
		up = 0
		q = 2494
		r = arn
		s = up
		t = up
		u = up
		v = up
		w = jD
		goto c
	}
	arp = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < arp {
		goto n3
	}
	arq = arp + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = arq
	if arq != 0 {
		goto n3
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
n3:
	arr = 0
	qt = m.G1
	bgp = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[517])))
	bgq = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[57])))
	bgr = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[1])))
	bgs = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[518])))
	jE = Fn7957(m, qt+740688, arr, bgp, bgq, bgr, bgs)
	a = m.M
	if jE == 0 {
		c = 1
		d = 2635
		goto a
	}
	bgt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jE)
	a = m.M
	ars = m.G1
	bgu = *(*int32)(unsafe.Add(a, uint32(ars)+uint32(_consts[1])))
	bgv = *(*int32)(unsafe.Add(a, uint32(ars)+uint32(_consts[517])))
	bgw = m.Env.PyDict_SetItem(m, bgu, bgv, jE)
	a = m.M
	if !(0 <= bgw) {
		uq = 0
		q = 2635
		r = arr
		s = uq
		t = uq
		u = uq
		v = uq
		w = jE
		goto c
	}
	art = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < art {
		goto n4
	}
	aru = art + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = aru
	if aru != 0 {
		goto n4
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
n4:
	arv = 0
	qu = m.G1
	bgx = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[519])))
	bgy = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[57])))
	bgz = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[1])))
	bgA = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[520])))
	jF = Fn7957(m, qu+740704, arv, bgx, bgy, bgz, bgA)
	a = m.M
	if jF == 0 {
		c = 1
		d = 2687
		goto a
	}
	bgB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jF)
	a = m.M
	arw = m.G1
	bgC = *(*int32)(unsafe.Add(a, uint32(arw)+uint32(_consts[1])))
	bgD = *(*int32)(unsafe.Add(a, uint32(arw)+uint32(_consts[519])))
	bgE = m.Env.PyDict_SetItem(m, bgC, bgD, jF)
	a = m.M
	if !(0 <= bgE) {
		ur = 0
		q = 2687
		r = arv
		s = ur
		t = ur
		u = ur
		v = ur
		w = jF
		goto c
	}
	arx = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < arx {
		goto n5
	}
	ary = arx + -1
	*(*int32)(unsafe.Add(a, uint32(jF))) = ary
	if ary != 0 {
		goto n5
	}
	m.Env.X_Py_Dealloc(m, jF)
	a = m.M
n5:
	arz = 0
	qv = m.G1
	bgF = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[521])))
	bgG = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[57])))
	bgH = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[1])))
	bgI = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[522])))
	jG = Fn7957(m, qv+740720, arz, bgF, bgG, bgH, bgI)
	a = m.M
	if jG == 0 {
		c = 1
		d = 2703
		goto a
	}
	bgJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jG)
	a = m.M
	arA = m.G1
	bgK = *(*int32)(unsafe.Add(a, uint32(arA)+uint32(_consts[1])))
	bgL = *(*int32)(unsafe.Add(a, uint32(arA)+uint32(_consts[521])))
	bgM = m.Env.PyDict_SetItem(m, bgK, bgL, jG)
	a = m.M
	if !(0 <= bgM) {
		us = 0
		q = 2703
		r = arz
		s = us
		t = us
		u = us
		v = us
		w = jG
		goto c
	}
	arB = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < arB {
		goto n6
	}
	arC = arB + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = arC
	if arC != 0 {
		goto n6
	}
	m.Env.X_Py_Dealloc(m, jG)
	a = m.M
n6:
	arD = 0
	qw = m.G1
	bgN = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[523])))
	bgO = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[57])))
	bgP = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[1])))
	bgQ = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[524])))
	jH = Fn7957(m, qw+740736, arD, bgN, bgO, bgP, bgQ)
	a = m.M
	if jH == 0 {
		c = 1
		d = 2759
		goto a
	}
	bgR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jH)
	a = m.M
	arE = m.G1
	bgS = *(*int32)(unsafe.Add(a, uint32(arE)+uint32(_consts[1])))
	bgT = *(*int32)(unsafe.Add(a, uint32(arE)+uint32(_consts[523])))
	bgU = m.Env.PyDict_SetItem(m, bgS, bgT, jH)
	a = m.M
	if !(0 <= bgU) {
		ut = 0
		q = 2759
		r = arD
		s = ut
		t = ut
		u = ut
		v = ut
		w = jH
		goto c
	}
	arF = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < arF {
		goto n7
	}
	arG = arF + -1
	*(*int32)(unsafe.Add(a, uint32(jH))) = arG
	if arG != 0 {
		goto n7
	}
	m.Env.X_Py_Dealloc(m, jH)
	a = m.M
n7:
	arH = 0
	qx = m.G1
	bgV = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[525])))
	bgW = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[57])))
	bgX = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[1])))
	bgY = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[526])))
	jI = Fn7957(m, qx+740752, arH, bgV, bgW, bgX, bgY)
	a = m.M
	if jI == 0 {
		c = 1
		d = 2789
		goto a
	}
	bgZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jI)
	a = m.M
	arI = m.G1
	bg0 = *(*int32)(unsafe.Add(a, uint32(arI)+uint32(_consts[1])))
	bg1 = *(*int32)(unsafe.Add(a, uint32(arI)+uint32(_consts[525])))
	bg2 = m.Env.PyDict_SetItem(m, bg0, bg1, jI)
	a = m.M
	if !(0 <= bg2) {
		uu = 0
		q = 2789
		r = arH
		s = uu
		t = uu
		u = uu
		v = uu
		w = jI
		goto c
	}
	arJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < arJ {
		goto n8
	}
	arK = arJ + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = arK
	if arK != 0 {
		goto n8
	}
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
n8:
	arL = 0
	qy = m.G1
	bg3 = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[527])))
	bg4 = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[57])))
	bg5 = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[1])))
	bg6 = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[528])))
	jJ = Fn7957(m, qy+740768, arL, bg3, bg4, bg5, bg6)
	a = m.M
	if jJ == 0 {
		c = 1
		d = 2836
		goto a
	}
	bg7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jJ)
	a = m.M
	arM = m.G1
	bg8 = *(*int32)(unsafe.Add(a, uint32(arM)+uint32(_consts[1])))
	bg9 = *(*int32)(unsafe.Add(a, uint32(arM)+uint32(_consts[527])))
	bha = m.Env.PyDict_SetItem(m, bg8, bg9, jJ)
	a = m.M
	if !(0 <= bha) {
		uv = 0
		q = 2836
		r = arL
		s = uv
		t = uv
		u = uv
		v = uv
		w = jJ
		goto c
	}
	arN = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < arN {
		goto n9
	}
	arO = arN + -1
	*(*int32)(unsafe.Add(a, uint32(jJ))) = arO
	if arO != 0 {
		goto n9
	}
	m.Env.X_Py_Dealloc(m, jJ)
	a = m.M
n9:
	arP = 0
	qz = m.G1
	bhb = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[529])))
	bhc = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[57])))
	bhd = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[1])))
	bhe = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[530])))
	jK = Fn7957(m, qz+740784, arP, bhb, bhc, bhd, bhe)
	a = m.M
	if jK == 0 {
		c = 1
		d = 2847
		goto a
	}
	bhf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jK)
	a = m.M
	arQ = m.G1
	bhg = *(*int32)(unsafe.Add(a, uint32(arQ)+uint32(_consts[1])))
	bhh = *(*int32)(unsafe.Add(a, uint32(arQ)+uint32(_consts[529])))
	bhi = m.Env.PyDict_SetItem(m, bhg, bhh, jK)
	a = m.M
	if !(0 <= bhi) {
		uw = 0
		q = 2847
		r = arP
		s = uw
		t = uw
		u = uw
		v = uw
		w = jK
		goto c
	}
	arR = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < arR {
		goto oa
	}
	arS = arR + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = arS
	if arS != 0 {
		goto oa
	}
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
oa:
	arT = 0
	qA = m.G1
	bhj = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[531])))
	bhk = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[57])))
	bhl = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[1])))
	bhm = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[532])))
	jL = Fn7957(m, qA+740800, arT, bhj, bhk, bhl, bhm)
	a = m.M
	if jL == 0 {
		c = 1
		d = 2858
		goto a
	}
	bhn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jL)
	a = m.M
	arU = m.G1
	bho = *(*int32)(unsafe.Add(a, uint32(arU)+uint32(_consts[1])))
	bhp = *(*int32)(unsafe.Add(a, uint32(arU)+uint32(_consts[531])))
	bhq = m.Env.PyDict_SetItem(m, bho, bhp, jL)
	a = m.M
	if !(0 <= bhq) {
		ux = 0
		q = 2858
		r = arT
		s = ux
		t = ux
		u = ux
		v = ux
		w = jL
		goto c
	}
	arV = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < arV {
		goto ob
	}
	arW = arV + -1
	*(*int32)(unsafe.Add(a, uint32(jL))) = arW
	if arW != 0 {
		goto ob
	}
	m.Env.X_Py_Dealloc(m, jL)
	a = m.M
ob:
	arX = 0
	qB = m.G1
	bhr = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[533])))
	bhs = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[57])))
	bht = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[1])))
	bhu = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[534])))
	jM = Fn7957(m, qB+740816, arX, bhr, bhs, bht, bhu)
	a = m.M
	if jM == 0 {
		c = 1
		d = 2906
		goto a
	}
	bhv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jM)
	a = m.M
	arY = m.G1
	bhw = *(*int32)(unsafe.Add(a, uint32(arY)+uint32(_consts[1])))
	bhx = *(*int32)(unsafe.Add(a, uint32(arY)+uint32(_consts[533])))
	bhy = m.Env.PyDict_SetItem(m, bhw, bhx, jM)
	a = m.M
	if !(0 <= bhy) {
		uy = 0
		q = 2906
		r = arX
		s = uy
		t = uy
		u = uy
		v = uy
		w = jM
		goto c
	}
	arZ = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < arZ {
		goto oc
	}
	ar0 = arZ + -1
	*(*int32)(unsafe.Add(a, uint32(jM))) = ar0
	if ar0 != 0 {
		goto oc
	}
	m.Env.X_Py_Dealloc(m, jM)
	a = m.M
oc:
	ar1 = 0
	qC = m.G1
	bhz = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[535])))
	bhA = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[57])))
	bhB = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[1])))
	bhC = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[536])))
	jN = Fn7957(m, qC+740832, ar1, bhz, bhA, bhB, bhC)
	a = m.M
	if jN == 0 {
		c = 1
		d = 3065
		goto a
	}
	bhD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jN)
	a = m.M
	ar2 = m.G1
	bhE = *(*int32)(unsafe.Add(a, uint32(ar2)+uint32(_consts[1])))
	bhF = *(*int32)(unsafe.Add(a, uint32(ar2)+uint32(_consts[535])))
	bhG = m.Env.PyDict_SetItem(m, bhE, bhF, jN)
	a = m.M
	if !(0 <= bhG) {
		uz = 0
		q = 3065
		r = ar1
		s = uz
		t = uz
		u = uz
		v = uz
		w = jN
		goto c
	}
	ar3 = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < ar3 {
		goto od
	}
	ar4 = ar3 + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = ar4
	if ar4 != 0 {
		goto od
	}
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
od:
	ar5 = 0
	qD = m.G1
	bhH = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[537])))
	bhI = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[57])))
	bhJ = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[1])))
	bhK = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[538])))
	jO = Fn7957(m, qD+740848, ar5, bhH, bhI, bhJ, bhK)
	a = m.M
	if jO == 0 {
		c = 1
		d = 3143
		goto a
	}
	bhL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jO)
	a = m.M
	ar6 = m.G1
	bhM = *(*int32)(unsafe.Add(a, uint32(ar6)+uint32(_consts[1])))
	bhN = *(*int32)(unsafe.Add(a, uint32(ar6)+uint32(_consts[537])))
	bhO = m.Env.PyDict_SetItem(m, bhM, bhN, jO)
	a = m.M
	if !(0 <= bhO) {
		uA = 0
		q = 3143
		r = ar5
		s = uA
		t = uA
		u = uA
		v = uA
		w = jO
		goto c
	}
	ar7 = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < ar7 {
		goto oe
	}
	ar8 = ar7 + -1
	*(*int32)(unsafe.Add(a, uint32(jO))) = ar8
	if ar8 != 0 {
		goto oe
	}
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
oe:
	nc = m.Env.PyDict_New(m)
	a = m.M
	if nc == 0 {
		ar9 = 1
		c = ar9
		d = ar9
		goto a
	}
	asa = 0
	asb = m.G1
	bhP = *(*int32)(unsafe.Add(a, uint32(asb)+uint32(_consts[1])))
	bhQ = *(*int32)(unsafe.Add(a, uint32(asb)+uint32(_consts[539])))
	bhR = m.Env.PyDict_SetItem(m, bhP, bhQ, nc)
	a = m.M
	if !(asa <= bhR) {
		uB = 0
		q = 1
		r = asa
		s = uB
		t = uB
		u = uB
		v = uB
		w = nc
		goto c
	}
	asc = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < asc {
		goto C
	}
	asd = asc + -1
	*(*int32)(unsafe.Add(a, uint32(nc))) = asd
	if asd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, nc)
	a = m.M
	goto C
oj:
	bh3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh3 != 0 {
		goto C
	}
	bh4 = m.G1
	bh5 = m.G3
	bh6 = *(*int32)(unsafe.Add(a, uint32(bh5)))
	m.Env.PyErr_SetString(m, bh6, bh4+32422)
	a = m.M
	goto C
ol:
	av5 = 0
	goto om
}
