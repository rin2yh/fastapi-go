//go:build !arm64 && !amd64

package p2

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p1"
	"unsafe"
)

func Fn4895(m *base.Module, l0 int32) int32 {
	a := m.M
	var aAn, b, aAo, Hg, aAp, aAq, aAr, Hh, Hi, yj, AG, Hj, Hk, Hl, Hm, Hn int32
	var Ho, AH, aAs, aAt, aAu, aAv, AI, Hp, AJ, Hq, aAw, Hr, AK, aAx, Hs, aAy int32
	var Ht, Hu, Hv, Hw, Hx, Hy, Hz, AL, br, rt, HA, HB, AM, aAz, aAA, m3 int32
	var yk, jD, aAB, aAC, HC, HD, aAD, HE, HF, AN, ru, aAE, aAF, AO, yl, AP int32
	var AQ, ym, yn, AR, AS, yo, AT, aAG, aAH, HG, HH, yp, aAI, yq, HI, HJ int32
	var aAJ, HK, HL, AU, yr, HM, aAK, HN, HO, AV, AW, HP, HQ, HR, HS, HT int32
	var AX, AY, aAL, aAM, aAN, HU, dE, aAO, HV, aAP, HW, m4, aAQ, HX, aAR, HY int32
	var aAS, HZ, aAT, H0, aAU, H1, aAV, H2, rv, H3, H4, H5, H6, aAW, aAX, H7 int32
	var aAY, aAZ, aA0, H8, aA1, rw, rx, H9, Ia, Ib, Ic, Id, aA2, Ie, aA3, aA4 int32
	var AZ, aA5, If, aA6, aA7, aA8, A0, aA9, aBa, aBb, aBc, A1, aBd, aBe, Ig, aBf int32
	var aBg, aBh, aBi, aBj, aBk, aBl, aBm, aBn, aBo, aBp, aBq, aBr, aBs, aBt, aBu, aBv int32
	var aBw, aBx, aBy, aBz, aBA, aBB, aBC, aBD, aBE, aBF, aBG, e, ry, aBH, aBI, m5 int32
	var Ih, aBJ, aBK, aBL, Ii, Ij, rz, aBM, aBN, m6, Ik, aBO, aBP, aBQ, Il, Im int32
	var rA, aBR, aBS, m7, In, aBT, aBU, aBV, Io, Ip, rB, aBW, aBX, m8, Iq, aBY int32
	var aBZ, aB0, Ir, Is, rC, aB1, aB2, m9, It, aB3, aB4, aB5, Iu, Iv, rD, aB6 int32
	var aB7, na, Iw, aB8, aB9, aCa, Ix, Iy, rE, aCb, aCc, nb, Iz, aCd, aCe, aCf int32
	var IA, IB, rF, aCg, aCh, nc, IC, aCi, aCj, aCk, ID, IE, rG, aCl, aCm, nd int32
	var IF, aCn, aCo, aCp, IG, IH, rH, aCq, aCr, ne, II, aCs, aCt, aCu, IJ, IK int32
	var rI, aCv, aCw, aCx, A2, aCy, aP, rJ, IL, IM, IN, IO, cG, IP, nf, IQ int32
	var aCz, aCA, aCB, IR, IS, ng, IT, aCC, aCD, aCE, IU, IV, nh, IW, aCF, aCG int32
	var aCH, IX, IY, ni, IZ, aCI, aCJ, aCK, I0, I1, nj, I2, aCL, aCM, aCN, fS int32
	var I3, I4, I5, I6, aCO, I7, A3, jE, aCP, I8, nk, I9, aCQ, aCR, aCS, fT int32
	var Ja, Jb, Jc, Jd, Je, aCT, A4, aCU, jF, aCV, Jf, nl, Jg, aCW, aCX, aCY int32
	var fU, Jh, Ji, Jj, Jk, Jl, aCZ, A5, aC0, jG, aC1, Jm, nm, Jn, aC2, aC3 int32
	var aC4, fV, Jo, Jp, Jq, Jr, Js, aC5, A6, aC6, jH, aC7, Jt, nn, Ju, aC8 int32
	var aC9, aDa, fW, Jv, Jw, Jx, Jy, Jz, aDb, A7, aDc, jI, aDd, JA, no, JB int32
	var aDe, aDf, aDg, fX, JC, JD, JE, JF, A8, aDh, aDi, A9, aDj, cH, JG, JH int32
	var ys, JI, np, JJ, aDk, aDl, aDm, JK, JL, nq, JM, aDn, aDo, aDp, fY, JN int32
	var JO, JP, JQ, yt, aDq, JR, nr, Ba, Bb, JS, ns, aDr, aDs, aDt, JT, JU int32
	var JV, JW, JX, JY, aDu, Bc, aDv, jJ, aDw, JZ, nt, J0, aDx, aDy, aDz, fZ int32
	var J1, J2, J3, J4, J5, aDA, Bd, aDB, jK, aDC, J6, nu, J7, aDD, aDE, aDF int32
	var f0, J8, J9, Ka, Kb, jL, aDG, aDH, aDI, aDJ, aDK, aDL, aDM, Kc, nv, nw int32
	var aDN, aDO, aDP, aDQ, aDR, aDS, Be, Kd, nx, aDT, aDU, aDV, Ke, Kf, Kg, Kh int32
	var Ki, cI, aDW, aDX, aDY, aDZ, aD0, aD1, aD2, aD3, aD4, aD5, Kj, ny, dF, aD6 int32
	var aD7, aD8, aD9, aEa, aEb, aEc, aEd, aEe, Bf, Kk, nz, aEf, aEg, aEh, Kl, Km int32
	var Kn, Ko, Kp, Kq, aEi, Bg, aEj, jM, aEk, Kr, nA, Ks, aEl, aEm, aEn, f1 int32
	var Kt, Ku, Kv, Kw, Kx, aEo, Bh, aEp, jN, aEq, Ky, nB, Kz, aEr, aEs, aEt int32
	var f2, KA, KB, KC, KD, rK, aEu, aEv, nC, KE, aEw, aEx, aEy, KF, KG, dG int32
	var aEz, aEA, aEB, aEC, aED, aEE, aEF, aEG, KH, nD, f3, aEH, aEI, aEJ, aEK, aEL int32
	var aEM, aEN, Bi, KI, nE, aEO, aEP, aEQ, KJ, KK, KL, KM, KN, rL, aER, aES int32
	var aET, aEU, Bj, aEV, bh, yu, KO, KP, KQ, f4, KR, nF, KS, aEW, aEX, aEY int32
	var KT, KU, nG, KV, aEZ, aE0, aE1, KW, KX, nH, KY, aE2, aE3, aE4, KZ, K0 int32
	var nI, K1, aE5, aE6, aE7, f5, K2, K3, K4, K5, K6, aE8, Bk, aE9, jO, aFa int32
	var K7, nJ, K8, aFb, aFc, aFd, f6, K9, La, Lb, Lc, yv, aFe, aFf, aFg, Bl int32
	var aFh, by, Bm, Ld, Le, nK, Lf, nL, Lg, Lh, Li, nM, Lj, aFi, aFj, aFk int32
	var Lk, Ll, nN, Lm, aFl, aFm, aFn, Ln, Lo, nO, Lp, aFo, aFp, aFq, f7, Lq int32
	var Lr, Ls, Lt, Bn, aFr, Lu, aFs, cJ, Lv, Lw, yw, Lx, nP, Ly, aFt, aFu int32
	var aFv, Lz, LA, nQ, LB, aFw, aFx, aFy, f8, LC, LD, LE, LF, yx, aFz, aFA int32
	var aFB, LG, aFC, cK, LH, LI, yy, LJ, nR, LK, aFD, aFE, aFF, LL, LM, nS int32
	var LN, aFG, aFH, aFI, f9, LO, LP, LQ, LR, rM, aFJ, aFK, aFL, aFM, bi, yz int32
	var LS, LT, LU, ga, LV, nT, LW, aFN, aFO, aFP, LX, LY, nU, LZ, aFQ, aFR int32
	var aFS, L0, L3, nV, L5, aFT, aFU, aFV, L7, Ma, nW, Mb, aFW, aFX, aFY, gb int32
	var Mc, Md, Me, Mf, rN, aFZ, aF0, aF1, aQ, rO, Mg, Mh, Mi, Mj, cL, Mk int32
	var nX, Ml, aF2, aF3, aF4, Mm, Mn, nY, Mo, aF5, aF6, aF7, Mp, Mq, nZ, Mr int32
	var aF8, aF9, aGa, Ms, Mt, n0, Mu, aGb, aGc, aGd, Mv, Mw, n1, Mx, aGe, aGf int32
	var aGg, gc, My, Mz, MA, MB, jP, aGh, aGi, aGj, aGk, aGl, aGm, aGn, aR, rP int32
	var MC, MD, ME, MF, cM, MG, n2, MH, aGo, aGp, aGq, MI, MJ, n3, MK, aGr int32
	var aGs, aGt, ML, MM, n4, MN, aGu, aGv, aGw, MO, MP, n5, MQ, aGx, aGy, aGz int32
	var MR, MS, n6, MT, aGA, aGB, aGC, gd, MU, MV, MW, MX, Bo, aGD, aGE, aGF int32
	var jQ, MY, aGG, MZ, n7, M0, aGH, aGI, aGJ, ge, M1, M2, M3, M4, Bp, aGK int32
	var aGL, aGM, jR, M5, aGN, M6, n8, M7, aGO, aGP, aGQ, gf, M8, M9, Na, Nb int32
	var n9, aGR, aGS, aGT, aGU, aGV, aGW, bj, yA, Nc, Nd, Ne, gg, Nf, oa, Ng int32
	var aGX, aGY, aGZ, Nh, Ni, ob, Nj, aG0, aG1, aG2, Nk, Nl, oc, Nm, aG3, aG4 int32
	var aG5, gh, Nn, No, od, Np, aG6, aG7, aG8, gi, Nq, Nr, Ns, Nt, gj, aG9 int32
	var aHa, aHb, aHc, aHd, aHe, aHf, aHg, oe, of, aHh, aHi, aHj, aHk, aHl, aHm, Bq int32
	var Nu, og, aHn, aHo, aHp, Nv, Nw, Nx, Ny, Nz, Br, aHq, aHr, cN, NA, NB int32
	var yB, NC, oh, ND, aHs, aHt, aHu, gk, NE, NF, oi, NG, aHv, aHw, aHx, gl int32
	var NH, NI, NJ, NK, Bs, aHy, aHz, NL, aHA, jS, NM, aHB, NN, oj, NO, aHC int32
	var aHD, aHE, gm, NP, NQ, NR, NS, yC, aHF, aHG, aHH, aHI, cO, NT, NU, yD int32
	var NV, ok, NW, aHJ, aHK, aHL, gn, NX, NY, ol, NZ, aHM, aHN, aHO, gp, N0 int32
	var N1, N2, N3, yE, aHP, aHQ, aHR, aHS, cP, N4, N5, yF, N6, om, N7, aHT int32
	var aHU, aHV, gq, N8, N9, on, Oa, aHW, aHX, aHY, gr, Ob, Oc, Od, Oe, bL int32
	var aHZ, aH0, aH1, aH2, aH3, aH4, aH5, aH6, aH7, oo, cQ, aH8, aH9, aIa, aIb, aIc int32
	var aId, aIe, Bt, Of, op, aIf, aIg, aIh, Og, Oh, Oi, Oj, Ok, Bu, aIi, aIj int32
	var Ol, aIk, jT, Om, aIl, On, oq, Oo, aIm, aIn, aIo, gs, Op, Oq, Or, Os int32
	var or, aIp, aIq, aIr, aIs, aIt, aS, rQ, Ot, Ou, Ov, Ow, cR, Ox, os, Oy int32
	var aIu, aIv, aIw, gt, Oz, OA, ot, OB, aIx, aIy, aIz, gu, OC, OD, ou, OE int32
	var aIA, aIB, aIC, gv, OF, OG, ov, OH, aID, aIE, aIF, gw, OI, OJ, ow, OK int32
	var aIG, aIH, aII, gx, OL, OM, ON, OO, Bv, aIJ, aIK, OP, aIL, jU, OQ, aIM int32
	var OR, ox, OS, aIN, aIO, aIP, gy, OT, OU, OV, OW, rR, aIQ, aIR, aIS, aIT int32
	var aIU, bz, Bw, OX, OY, oy, OZ, oz, O0, aIV, aIW, aIX, gz, O1, O2, oA int32
	var O3, aIY, aIZ, aI0, gA, O4, O5, oB, O6, aI1, aI2, aI3, gB, O7, O8, O9 int32
	var Pa, Bx, aI4, aI5, cS, Pb, Pc, yG, Pd, oC, Pe, aI6, aI7, aI8, gC, Pf int32
	var Pg, oD, Ph, aI9, aJa, aJb, gD, Pi, Pj, Pk, Pl, By, aJc, aJd, Pm, aJe int32
	var jV, Pn, aJf, Po, oE, Pp, aJg, aJh, aJi, gE, Pq, Pr, Ps, Pt, yH, aJj int32
	var aJk, aJl, aJm, cT, Pu, Pv, yI, Pw, oF, Px, aJn, aJo, aJp, gF, Py, Pz int32
	var oG, PA, aJq, aJr, aJs, gG, PB, PC, PD, PE, yJ, aJt, aJu, aJv, aJw, cU int32
	var PF, PG, yK, PH, oH, PI, aJx, aJy, aJz, gH, PJ, PK, oI, PL, aJA, aJB int32
	var aJC, gI, PM, PN, PO, PP, Bz, aJD, aJE, PQ, aJF, jW, PR, aJG, PS, oJ int32
	var PT, aJH, aJI, aJJ, gJ, PU, PV, PW, PX, yL, aJK, aJL, aJM, aJN, cV, PY int32
	var PZ, yM, P0, oK, P1, aJO, aJP, aJQ, gK, P2, P3, oL, aJR, aJS, aJT, dH int32
	var P4, P5, P6, P7, aJU, aJV, cW, aJW, aJX, aJY, aJZ, P8, P9, Qa, Qb, Qc int32
	var yN, aJ0, aJ1, aJ2, Qd, aJ3, cX, Qe, Qf, yO, Qg, oM, Qh, aJ4, aJ5, aJ6 int32
	var gL, Qi, Qj, oN, aJ7, aJ8, aJ9, dI, Qk, Ql, Qm, Qn, BA, aKa, aKb, aKc int32
	var jX, Qo, aKd, Qp, oO, aKe, aKf, aKg, dJ, Qq, Qr, Qs, Qt, BB, aKh, aKi int32
	var aKj, jY, Qu, aKk, Qv, oP, aKl, aKm, aKn, dK, Qw, Qx, Qy, Qz, BC, aKo int32
	var aKp, QA, aKq, jZ, QB, aKr, QC, oQ, aKs, aKt, aKu, dL, QD, QE, QF, QG int32
	var BD, aKv, aKw, QH, aKx, j0, QI, aKy, QJ, oR, aKz, aKA, aKB, dM, QK, QL int32
	var QM, QN, aKC, aKD, gM, aKE, QO, aKF, QP, aKG, aKH, j1, QQ, QR, BE, aKI int32
	var aKJ, aKK, QS, QT, QU, QV, aKL, BF, aKM, j2, aKN, QW, oS, QX, aKO, aKP int32
	var aKQ, QY, QZ, Q0, Q1, aKR, aKS, gN, aKT, Q2, aKU, Q3, aKV, aKW, j3, Q4 int32
	var Q5, aKX, aKY, oT, Q6, Q7, BG, Q8, aKZ, aK0, aK1, Q9, Ra, aK2, aK3, j4 int32
	var aK4, aK5, oU, j5, Rb, Rc, Rd, Re, aK6, aK7, oV, oW, j6, Rf, Rg, Rh int32
	var Ri, Rj, Rk, aK8, aK9, aLa, Rl, Rm, aLb, aLc, j7, aLd, aLe, oX, Rn, Ro int32
	var aLf, j8, Rp, oY, Rq, Rr, Rs, Rt, Ru, Rv, Rw, Rx, Ry, oZ, yP, Rz int32
	var aLg, aLh, aLi, RA, RB, aLj, aLk, j9, aLl, aLm, o0, dN, RC, RD, RE, RF int32
	var aLn, aLo, ka, aLp, aLq, o1, o2, RG, RH, RI, RJ, gO, RK, RL, RM, RN int32
	var aLr, aLs, kb, aLt, aLu, o3, o4, RO, RP, RQ, RR, o5, RS, RT, RU, RV int32
	var RW, RX, aLv, aLw, aLx, RY, RZ, aLy, aLz, o6, BH, R0, aLA, aLB, aLC, R1 int32
	var R2, aLD, aLE, bM, aLF, aLG, kc, aLH, aLI, o7, gP, R3, R4, R5, R6, aLJ int32
	var aLK, gQ, aLL, R7, aLM, R8, aLN, aLO, kd, R9, Sa, o8, Sb, Sc, Sd, Se int32
	var o9, Sf, Sg, Sh, Si, Sj, BI, Sk, aLP, aLQ, aLR, Sl, Sm, aLS, aLT, b8 int32
	var aLU, aLV, pa, aLW, aLX, gR, Sn, So, aLY, aLZ, gS, Sp, aL0, aL1, Sq, aL2 int32
	var aL3, aL4, ke, Sr, Ss, aL5, pb, St, Su, pc, Sv, Sw, Sx, Sy, pd, kf int32
	var Sz, SA, SB, SC, BJ, SD, aL6, aL7, aL8, SE, SF, aL9, aMa, gT, aMb, SG int32
	var aMc, SH, aMd, aMe, kg, SI, SJ, aMf, pe, SK, SL, SM, SN, aMg, aMh, aMi int32
	var SO, SP, aMj, aMk, gU, aMl, SQ, aMm, SR, aMn, aMo, pf, rS, SS, ST, pg int32
	var SU, SV, SW, SX, aMp, aMq, aMr, SY, SZ, aMs, aMt, gV, aMu, S0, aMv, S1 int32
	var aMw, aMx, ph, S2, S3, pi, S4, S5, yQ, S6, aMy, aMz, aMA, S7, S8, aMB int32
	var aMC, a2, aMD, aME, a3, aMF, aMG, gW, S9, aMH, Ta, aMI, Tb, aMJ, aMK, aX int32
	var Tc, Td, aML, aMM, gX, aMN, Te, aMO, Tf, aMP, aMQ, aY, Tg, Th, yR, aMR int32
	var aMS, gY, pj, aMT, Ti, aMU, Tj, aMV, aMW, a4, pk, Tk, Tl, aMX, aMY, gZ int32
	var rT, aMZ, Tm, aM0, Tn, aM1, aM2, bk, rU, To, Tp, aM3, aM4, g0, yS, aM5 int32
	var Tq, aM6, Tr, aM7, aM8, bs, yT, Ts, Tt, aM9, aNa, bA, BK, aNb, aNc, bB int32
	var BL, ar, Tu, aNd, aNe, aNf, aNg, aNh, aNi, aNj, aNk, aNl, aNm, aNn, aNo, aNp int32
	var Tv, Tw, aNq, aNr, aNs, aNt, aNu, aNv, Tx, Ty, aNw, Tz, TA, aNx, TB, TC int32
	var aNy, TD, TE, aNz, TF, TG, aNA, TH, TI, TJ, aNB, yU, TK, TL, aNC, TM int32
	var TN, aND, aNE, TO, TP, TQ, aNF, yV, BM, TR, g1, TS, aNG, aNH, aNI, TT int32
	var TU, TV, dO, TW, aNJ, aNK, aNL, TX, aNM, aNN, aNO, rV, BN, aNP, aNQ, aNR int32
	var aNS, g2, aNT, rW, TY, aNU, aNV, aNW, TZ, T1, dP, T2, aNX, aNY, aNZ, T3 int32
	var aN0, aN1, aN2, rX, BO, aN3, aN4, aN5, aN6, g3, aN7, rY, T4, aN8, aN9, aOa int32
	var T5, T6, T7, aOb, aOc, kh, aOd, aOe, pl, T8, ki, T9, Ua, Ub, Uc, aOf int32
	var aOg, pm, pn, kj, rZ, Ud, Ue, Uf, Ug, aOh, aOi, po, Uh, pp, Ui, Uj int32
	var Uk, Ul, Um, Un, aOj, aOk, aOl, Uo, Up, aOm, aOn, pq, aOo, aOp, r0, Uq int32
	var pr, Ur, Us, Ut, Uu, BP, Uv, aOq, aOr, aOs, Uw, Ux, aOt, aOu, ps, aOv int32
	var aOw, pt, Uy, Uz, kk, aOx, aOy, pu, UA, UB, UC, BQ, UD, aOz, aOA, aOB int32
	var UE, UF, bl, pv, aOC, aOD, pw, aOE, aOF, aOG, UG, UH, UI, aOH, aOI, px int32
	var aOJ, aOK, aOL, UJ, UK, UL, aOM, aON, py, aOO, aOP, aOQ, UM, UN, UO, aOR int32
	var aOS, pz, aOT, aOU, aOV, UP, UQ, UR, US, UT, aOW, aOX, aOY, UU, UV, b9 int32
	var UW, aOZ, aO0, aO1, UX, aO2, aO3, aO4, UY, aO5, aO6, aO7, r1, UZ, aO8, aO9 int32
	var aPa, aPb, g4, pA, aPc, r2, U0, aPd, aPe, aPf, U1, U2, U3, cY, U4, aPg int32
	var aPh, aPi, U5, aPj, aPk, aPl, U6, aPm, aPn, aPo, r3, BR, aPp, aPq, aPr, aPs int32
	var g5, aPt, r4, U7, U8, aPu, aPv, aPw, U9, Va, ca, Vb, aPx, aPy, aPz, Vc int32
	var aPA, aPB, aPC, Vd, aPD, aPE, aPF, r5, Ve, aPG, aPH, aPI, aPJ, g6, pB, aPK int32
	var r6, Vf, aPL, aPM, aPN, Vg, Vh, Vi, cZ, Vj, aPO, aPP, aPQ, Vk, aPR, aPS int32
	var aPT, Vl, aPU, aPV, aPW, r7, BS, aPX, aPY, aPZ, aP0, g7, aP1, r8, Vm, Vn int32
	var aP2, aP3, aP4, Vo, Vp, c0, Vq, aP5, aP6, aP7, Vr, aP8, aP9, aQa, r9, Vs int32
	var aQb, aQc, aQd, aQe, g8, pC, aQf, sa, Vt, aQg, aQh, aQi, Vu, Vv, Vw, aQj int32
	var aQk, pD, aQl, kl, Vx, Vy, Vz, aQm, aQn, pE, pF, pG, sb, VA, VB, VC int32
	var VD, aQo, pH, VE, VF, VG, aQp, aQq, aQr, VH, VI, VJ, cb, VK, aQs, aQt int32
	var aQu, VL, aQv, aQw, aQx, VM, aQy, aQz, aQA, VN, aQB, aQC, aQD, sc, BT, aQE int32
	var aQF, aQG, aQH, g9, aQI, sd, VO, aQJ, aQK, aQL, VP, VQ, aQM, aQN, ha, aQO int32
	var aQP, km, aQQ, aQR, pI, aQS, aQT, pJ, VR, pK, VS, VT, VU, VV, VW, VX int32
	var VY, VZ, V0, aQU, aQV, aQW, yW, V1, V2, dQ, V3, aQX, aQY, aQZ, V4, aQ0 int32
	var aQ1, aQ2, se, BU, aQ3, aQ4, aQ5, aQ6, hb, aQ7, sf, V5, aQ8, aQ9, aRa, V6 int32
	var V7, aRb, aRc, bm, V8, bN, BV, V9, Wa, yX, dR, Wb, BW, Wc, aRd, aRe int32
	var dS, Wd, aRf, aRg, We, Wf, aRh, aRi, kn, yY, aRj, Wg, aRk, aRl, aRm, BX int32
	var Wh, Wi, Wj, Wk, Wl, Wm, Wn, Wo, yZ, aRn, Wp, aRo, aRp, c, d, BY int32
	var dT, Wq, aRq, aRr, aRs, Wr, aRt, aRu, aRv, aRw, aRx, aRy, Ws, aRz, aRA, Wt int32
	var Wu, Wv, aRB, aRC, Ww, Wx, Wy, aRD, aRE, Wz, BZ, WA, cc, WB, WC, aRF int32
	var aRG, aRH, WD, aRI, aRJ, aRK, WE, aRL, aRM, aRN, WF, aRO, aRP, aRQ, sg, B0 int32
	var aRR, aRS, aRT, aRU, c1, aRV, aRW, B1, WG, sh, aRX, aRY, aRZ, WH, aR0, aR1 int32
	var WI, WJ, WK, q, aR2, aR3, hc, aR4, aR5, hd, aR6, WL, aR7, WM, aR8, aR9 int32
	var pL, WN, WO, si, WP, WQ, aT, pM, WR, WS, WT, WU, aSa, aSb, WV, WW int32
	var aSc, aSd, he, aSe, aSf, hf, aSg, WX, aSh, WY, aSi, aSj, pN, y0, WZ, W0 int32
	var sj, W1, W2, pO, W3, W4, W5, W6, aSk, aSl, W7, W8, aSm, aSn, hg, aSo int32
	var aSp, hh, B2, aSq, W9, aSr, Xa, aSs, aSt, pP, B3, Xb, Xc, sk, Xd, Xe int32
	var B4, pQ, Xf, Xg, Xh, Xi, aSu, aSv, Xj, Xk, aSw, aSx, hi, aSy, aSz, hj int32
	var aSA, Xl, aSB, Xm, aSC, aSD, pR, Xn, Xo, sl, Xp, Xq, pS, Xr, Xs, Xt int32
	var Xu, aSE, aSF, Xv, Xw, aSG, aSH, hk, aSI, aSJ, hl, aSK, Xx, aSL, Xy, aSM int32
	var aSN, pT, y1, Xz, XA, sm, XB, XC, pU, XD, XE, XF, XG, aSO, aSP, XH int32
	var XI, aSQ, aSR, hm, aSS, aST, hn, B5, aSU, XJ, aSV, XK, aSW, aSX, pV, B6 int32
	var XL, XM, sn, XN, XO, B7, pW, XP, XQ, XR, XS, aSY, aSZ, XT, XU, aS0 int32
	var aS1, ho, aS2, aS3, hp, aS4, XV, aS5, XW, aS6, aS7, pX, XX, XY, so, XZ int32
	var X0, pY, X1, X2, X3, X4, aS8, aS9, aTa, X5, X6, aTb, aTc, hq, aTd, X7 int32
	var aTe, X8, aTf, aTg, bO, X9, Ya, aTh, aTi, hr, aTj, aTk, hs, Yb, aTl, Yc int32
	var aTm, Yd, aTn, aTo, pZ, B8, Ye, Yf, sp, Yg, Yh, Yi, p0, Yj, Yk, Yl int32
	var Ym, aTp, Yn, Yo, Yp, Yq, Yr, aTq, aTr, ht, aTs, Ys, aTt, Yt, aTu, aTv int32
	var c2, Yu, Yv, aTw, aTx, p1, aTy, aTz, hu, aTA, Yw, aTB, Yx, aTC, aTD, p2 int32
	var Yy, Yz, sq, YA, YB, p3, YC, YD, YE, YF, aTE, YG, YH, YI, YJ, YK int32
	var aTF, aTG, hv, aTH, YL, aTI, YM, aTJ, aTK, bP, YN, YO, aTL, aTM, hw, aTN int32
	var aTO, hx, aTP, YP, aTQ, YQ, aTR, aTS, p4, YR, YS, sr, YT, YU, p5, YV int32
	var YW, YX, YY, aTT, YZ, Y0, Y1, Y2, Y3, aTU, aTV, hy, aTW, Y4, aTX, Y5 int32
	var aTY, aTZ, bQ, Y6, Y7, aT0, aT1, hz, aT2, aT3, hA, Y8, aT4, Y9, aT5, Za int32
	var aT6, aT7, p6, B9, Zb, Zc, ss, Zd, Ze, Zf, p7, Zg, Zh, Zi, Zj, aT8 int32
	var Zk, Zl, Zm, Zn, Zo, aT9, aUa, dU, aUb, aUc, p8, aUd, aUe, hB, aUf, Zp int32
	var aUg, Zq, aUh, aUi, p9, Zr, Zs, st, Zt, Zu, qa, Zv, Zw, Zx, Zy, Ca int32
	var aUj, Zz, ZA, ZB, ZC, ZD, aUk, aUl, cd, aUm, aUn, hC, aUo, aUp, hD, aUq int32
	var ZE, aUr, ZF, aUs, aUt, qb, ZG, ZH, su, ZI, ZJ, qc, ZK, ZL, ZM, ZN int32
	var aUu, ZO, ZP, ZQ, ZR, ZS, aUv, aUw, ce, aUx, aUy, hE, aUz, aUA, hF, ZT int32
	var aUB, ZU, aUC, ZV, aUD, aUE, qd, Cb, ZW, ZX, sv, ZY, ZZ, Z0, qe, Z1 int32
	var Z2, Z3, Z4, Cc, aUF, Z5, Z6, Z7, Z8, Z9, aUG, aUH, dV, aUI, aUJ, qf int32
	var aUK, aUL, hG, aUM, aaa, aUN, aab, aUO, aUP, qg, aac, aad, sw, aae, aaf, qh int32
	var aag, aah, aai, aaj, aUQ, aak, aal, aam, aan, aao, aUR, aUS, c3, aUT, aUU, ko int32
	var aUV, aUW, hH, aUX, aap, aUY, aaq, aUZ, aU0, qi, aar, aas, sx, aat, aau, qj int32
	var aav, aaw, aax, aay, Cd, aU1, aaz, aaA, aaB, aaC, aaD, aU2, aU3, qk, aU4, aU5 int32
	var sy, ql, aaE, aaF, aaG, aaH, aU6, aU7, Ce, aaI, aaJ, y2, aU8, aU9, dW, aVa int32
	var aVb, qm, aVc, aVd, sz, aaK, qn, aaL, aaM, aaN, aaO, aVe, aaP, aaQ, aaR, aaS int32
	var aVf, aVg, c4, y3, aVh, aVi, kp, aVj, aVk, hI, aVl, aaT, aVm, aaU, aVn, aVo int32
	var qo, sA, aaV, aaW, sB, aaX, aaY, qp, aaZ, aa0, aa1, aa2, aVp, Cf, aa3, aa4 int32
	var aa5, aa6, aVq, aVr, cf, aVs, aVt, hJ, aVu, aVv, hK, aa7, aVw, aa8, aVx, aa9 int32
	var aVy, aVz, qq, aba, abb, abc, sC, abd, abe, abf, abg, qr, abh, abi, abj, abk int32
	var aVA, abl, abm, abn, abo, Cg, sD, aVB, aVC, aVD, aVE, kq, aVF, aVG, aVH, abp int32
	var abq, Ch, sE, aVI, aVJ, aVK, aVL, kr, aVM, aVN, aVO, abr, abs, Ci, sF, aVP int32
	var aVQ, aVR, aVS, ks, aVT, aVU, aVV, abt, abu, Cj, sG, aVW, aVX, aVY, aVZ, kt int32
	var aV0, aV1, aV2, abv, abw, Ck, sH, aV3, aV4, aV5, aV6, ku, aV7, aV8, aV9, abx int32
	var aby, aWa, aWb, hL, aWc, abz, aWd, abA, aWe, aWf, dX, abB, abC, aWg, abD, aWh int32
	var abE, aWi, aWj, hM, abF, abG, Cl, sI, aWk, aWl, aWm, aWn, kv, aWo, aWp, Cm int32
	var abH, abI, abJ, abK, Cn, sJ, aWq, aWr, aWs, aWt, kw, aWu, aWv, aWw, Co, abL int32
	var abM, aWx, aWy, hN, aWz, abN, aWA, abO, aWB, aWC, dY, Cp, abP, abQ, aWD, abR int32
	var aWE, abS, aWF, aWG, hO, abT, abU, sK, abV, aWH, aWI, aWJ, aWK, kx, aWL, aWM int32
	var abW, abX, abY, abZ, aWN, aWO, hP, aWP, ab0, aWQ, ab1, aWR, aWS, dZ, ab2, ab3 int32
	var aWT, ab4, aWU, ab5, aWV, aWW, hQ, ab6, ab7, Cq, sL, aWX, aWY, aWZ, aW0, ky int32
	var aW1, aW2, Cr, ab8, ab9, aca, acb, aW3, aW4, hR, aW5, acc, aW6, acd, aW7, aW8 int32
	var d0, Cs, ace, acf, aW9, acg, aXa, ach, aXb, aXc, hS, aci, acj, sM, ack, aXd int32
	var aXe, aXf, aXg, kz, aXh, aXi, acl, acm, acn, aco, aXj, aXk, hT, aXl, acp, aXm int32
	var acq, aXn, aXo, hU, acr, acs, sN, act, aXp, aXq, aXr, aXs, kA, aXt, aXu, acu int32
	var acv, acw, acx, aXv, aXw, hV, aXx, acy, aXy, acz, aXz, aXA, d1, acA, acB, aXB int32
	var acC, aXC, acD, aXD, aXE, hW, acE, acF, Ct, sO, aXF, aXG, aXH, aXI, kB, aXJ int32
	var aXK, Cu, acG, acH, acI, acJ, aXL, aXM, hX, aXN, acK, aXO, acL, aXP, aXQ, d2 int32
	var Cv, acM, acN, aXR, acO, aXS, acP, aXT, aXU, hY, acQ, acR, sP, acS, aXV, aXW int32
	var aXX, aXY, kC, aXZ, aX0, acT, acU, acV, acW, aX1, aX2, hZ, aX3, acX, aX4, acY int32
	var aX5, aX6, d3, acZ, ac0, aX7, ac1, aX8, ac2, aX9, aYa, h0, Cw, ac3, ac4, Cx int32
	var sQ, aYb, aYc, aYd, aYe, kD, ac5, ac6, aYf, aYg, Cy, ac7, ac8, ac9, ada, aYh int32
	var aYi, h1, aYj, adb, aYk, adc, aYl, aYm, d4, Cz, add, ade, aYn, adf, aYo, adg int32
	var aYp, aYq, h2, adh, adi, sR, adj, aYr, aYs, aYt, aYu, kE, CA, aYv, aYw, CB int32
	var adk, adl, adm, adn, aYx, aYy, h3, aYz, ado, aYA, adp, aYB, aYC, h4, adq, adr int32
	var sS, ads, aYD, aYE, aYF, aYG, kF, CC, aYH, aYI, CD, adt, adu, adv, adw, aYJ int32
	var aYK, h5, aYL, adx, aYM, ady, aYN, aYO, h6, adz, adA, sT, adB, aYP, aYQ, aYR int32
	var aYS, kG, CE, aYT, aYU, CF, adC, adD, adE, adF, aYV, aYW, h7, aYX, adG, aYY int32
	var adH, aYZ, aY0, h8, adI, adJ, sU, adK, aY1, aY2, aY3, aY4, kH, CG, aY5, aY6 int32
	var CH, adL, adM, adN, adO, aY7, aY8, h9, aY9, adP, aZa, adQ, aZb, aZc, d5, adR int32
	var adS, aZd, adT, aZe, adU, aZf, aZg, c5, CI, adV, adW, CJ, aZh, aZi, qs, aZj int32
	var aZk, sV, qt, adX, adY, adZ, ad0, aZl, CK, ad1, ad2, ad3, ad4, aZm, aZn, ia int32
	var aZo, ad5, aZp, ad6, aZq, aZr, d6, CL, ad7, ad8, aZs, ad9, aZt, aea, aZu, aZv int32
	var ib, aeb, aec, sW, aed, aZw, aZx, aZy, aZz, kI, CM, aZA, aZB, CN, aee, aef int32
	var aeg, aeh, aZC, aZD, kJ, CO, sX, aZE, aZF, aZG, aZH, kK, aZI, aZJ, CP, aei int32
	var aej, aek, ael, aem, aZK, aZL, kL, sY, aen, aZM, aZN, aZO, aZP, kM, CQ, aZQ int32
	var aZR, CR, aeo, aep, aeq, aer, aZS, aZT, kN, CS, sZ, aZU, aZV, aZW, aZX, kO int32
	var aZY, aZZ, CT, aes, aet, aeu, aev, aew, aZ0, aZ1, kP, s0, aex, aZ2, aZ3, aZ4 int32
	var aZ5, kQ, CU, aZ6, aZ7, CV, aey, aez, aeA, aeB, aZ8, aZ9, kR, CW, s1, a0a int32
	var a0b, a0c, a0d, kS, a0e, a0f, CX, aeC, aeD, aeE, aeF, aeG, a0g, a0h, kT, s2 int32
	var aeH, a0i, a0j, a0k, a0l, kU, CY, a0m, a0n, CZ, aeI, aeJ, aeK, aeL, a0o, a0p int32
	var ic, a0q, aeM, a0r, aeN, a0s, a0t, id, aeO, aeP, s3, aeQ, a0u, a0v, a0w, a0x int32
	var kV, C0, a0y, a0z, C1, aeR, aeS, aeT, aeU, a0A, a0B, ie, a0C, aeV, a0D, aeW int32
	var a0E, a0F, ig, aeX, aeY, s4, aeZ, a0G, a0H, a0I, a0J, kW, C2, a0K, a0L, C3 int32
	var ae0, ae1, ae2, ae3, a0M, a0N, ih, a0O, ae4, a0P, ae5, a0Q, a0R, ii, ae6, ae7 int32
	var s5, ae8, a0S, a0T, a0U, a0V, kX, C4, a0W, a0X, C5, ae9, afa, afb, afc, a0Y int32
	var a0Z, ij, a00, afd, a01, afe, a02, a03, ik, aff, afg, s6, afh, a04, a05, a06 int32
	var a07, kY, C6, a08, a09, C7, afi, afj, afk, afl, a1a, a1b, il, a1c, afm, a1d int32
	var afn, a1e, a1f, im, afo, afp, s7, afq, a1g, a1h, a1i, a1j, kZ, C8, a1k, a1l int32
	var C9, afr, afs, aft, afu, a1m, a1n, in, a1o, afv, a1p, afw, a1q, a1r, io, afx int32
	var afy, s8, afz, a1s, a1t, a1u, a1v, k0, Da, a1w, a1x, Db, afA, afB, afC, afD int32
	var a1y, a1z, ip, a1A, afE, a1B, afF, a1C, a1D, iq, afG, afH, s9, afI, a1E, a1F int32
	var a1G, a1H, k1, Dc, a1I, a1J, Dd, afJ, afK, afL, afM, a1K, a1L, ir, a1M, afN int32
	var a1N, afO, a1O, a1P, is, afP, afQ, ta, afR, a1Q, a1R, a1S, a1T, k2, De, a1U int32
	var a1V, Df, afS, afT, afU, afV, a1W, a1X, k3, Dg, tb, a1Y, a1Z, a10, a11, k4 int32
	var a12, a13, Dh, afW, afX, afY, afZ, a14, a15, a16, af0, a17, a18, af1, af2, af3 int32
	var x, tc, af4, a19, a2a, a2b, a2c, k5, a2d, a2e, a2f, Di, af5, af6, td, af7 int32
	var a2g, a2h, a2i, a2j, k6, a2k, a2l, a2m, Dj, af8, af9, te, aga, a2n, a2o, a2p int32
	var a2q, k7, a2r, a2s, a2t, Dk, agb, agc, tf, agd, a2u, a2v, a2w, a2x, k8, a2y int32
	var a2z, a2A, Dl, age, agf, tg, agg, a2B, a2C, a2D, a2E, k9, a2F, a2G, a2H, Dm int32
	var agh, agi, th, agj, a2I, a2J, a2K, a2L, la, a2M, a2N, a2O, Dn, agk, agl, a2P int32
	var a2Q, it, a2R, agm, a2S, agn, a2T, a2U, d7, Do, ago, agp, a2V, agq, a2W, agr int32
	var a2X, a2Y, iu, ags, agt, ti, agu, a2Z, a20, a21, a22, lb, Dp, a23, a24, Dq int32
	var agv, agw, agx, agy, a25, a26, iv, a27, agz, a28, agA, a29, a3a, d8, agB, agC int32
	var a3b, agD, a3c, agE, a3d, a3e, iw, Dr, agF, agG, Ds, tj, a3f, a3g, a3h, a3i int32
	var lc, agH, agI, a3j, a3k, Dt, agJ, agK, agL, agM, a3l, a3m, ix, a3n, agN, a3o int32
	var agO, a3p, a3q, d9, Du, agP, agQ, a3r, agR, a3s, agS, a3t, a3u, iy, agT, agU int32
	var tk, agV, a3v, a3w, a3x, a3y, ld, Dv, a3z, a3A, Dw, agW, agX, agY, agZ, a3B int32
	var a3C, iz, a3D, ag0, a3E, ag1, a3F, a3G, iA, ag2, ag3, tl, ag4, a3H, a3I, a3J int32
	var a3K, le, Dx, a3L, a3M, Dy, ag5, ag6, ag7, ag8, a3N, a3O, iB, a3P, ag9, a3Q int32
	var aha, a3R, a3S, ea, ahb, ahc, a3T, ahd, a3U, ahe, a3V, a3W, iC, Dz, ahf, ahg int32
	var DA, tm, a3X, a3Y, a3Z, a30, lf, a31, a32, DB, ahh, ahi, ahj, ahk, a33, a34 int32
	var iD, a35, ahl, a36, ahm, a37, a38, eb, DC, ahn, aho, a39, ahp, a4a, ahq, a4b int32
	var a4c, iE, ahr, ahs, tn, aht, a4d, a4e, a4f, a4g, lg, DD, a4h, a4i, DE, ahu int32
	var ahv, ahw, ahx, a4j, a4k, iF, a4l, ahy, a4m, ahz, a4n, a4o, iG, ahA, ahB, to int32
	var ahC, a4p, a4q, a4r, a4s, lh, DF, a4t, a4u, DG, ahD, ahE, ahF, ahG, a4v, a4w int32
	var iH, a4x, ahH, a4y, ahI, a4z, a4A, iI, ahJ, ahK, tp, ahL, a4B, a4C, a4D, a4E int32
	var li, DH, a4F, a4G, DI, ahM, ahN, ahO, ahP, a4H, a4I, iJ, a4J, ahQ, a4K, ahR int32
	var a4L, a4M, iK, ahS, ahT, tq, ahU, a4N, a4O, a4P, a4Q, lj, DJ, a4R, a4S, DK int32
	var ahV, ahW, ahX, ahY, a4T, a4U, iL, a4V, ahZ, a4W, ah0, a4X, a4Y, iM, ah1, ah2 int32
	var tr, ah3, a4Z, a40, a41, a42, lk, DL, a43, a44, DM, ah4, ah5, ah6, ah7, a45 int32
	var a46, iN, a47, ah8, a48, ah9, a49, a5a, iO, aia, aib, ts, aic, a5b, a5c, a5d int32
	var a5e, ll, DN, a5f, a5g, DO, aid, aie, aif, aig, a5h, a5i, iP, a5j, aih, a5k int32
	var aii, a5l, a5m, iQ, aij, aik, tt, ail, a5n, a5o, a5p, a5q, lm, DP, a5r, a5s int32
	var DQ, aim, ain, aio, aip, a5t, a5u, iR, a5v, aiq, a5w, air, a5x, a5y, iS, ais int32
	var ait, tu, aiu, a5z, a5A, a5B, a5C, ln, DR, a5D, a5E, DS, aiv, aiw, aix, aiy int32
	var a5F, a5G, iT, a5H, aiz, a5I, aiA, a5J, a5K, iU, aiB, aiC, tv, aiD, a5L, a5M int32
	var a5N, a5O, lo, DT, a5P, a5Q, DU, aiE, aiF, aiG, aiH, a5R, a5S, iV, a5T, aiI int32
	var a5U, aiJ, a5V, a5W, iW, aiK, aiL, tw, aiM, a5X, a5Y, a5Z, a50, lp, DV, a51 int32
	var a52, DW, aiN, aiO, aiP, aiQ, a53, a54, iX, a55, aiR, a56, aiS, a57, a58, iY int32
	var aiT, aiU, tx, aiV, a59, a6a, a6b, a6c, lq, DX, a6d, a6e, DY, aiW, aiX, aiY int32
	var aiZ, a6f, a6g, iZ, a6h, ai0, a6i, ai1, a6j, a6k, ec, ai2, ai3, a6l, ai4, a6m int32
	var ai5, a6n, a6o, i0, DZ, ai6, ai7, D0, ty, a6p, a6q, a6r, a6s, lr, ai8, ai9 int32
	var a6t, a6u, D1, aja, ajb, ajc, ajd, a6v, a6w, i1, a6x, aje, a6y, ajf, a6z, a6A int32
	var ed, D2, ajg, ajh, a6B, aji, a6C, ajj, a6D, a6E, i2, ajk, ajl, tz, ajm, a6F int32
	var a6G, a6H, a6I, ls, D3, a6J, a6K, D4, ajn, ajo, ajp, ajq, a6L, a6M, i3, a6N int32
	var ajr, a6O, ajs, a6P, a6Q, ee, ajt, aju, a6R, ajv, a6S, ajw, a6T, a6U, i4, D5 int32
	var ajx, ajy, D6, tA, a6V, a6W, a6X, a6Y, lt, a6Z, a60, D7, ajz, ajA, ajB, ajC int32
	var a61, a62, i5, a63, ajD, a64, ajE, a65, a66, i6, D8, ajF, ajG, D9, tB, a67 int32
	var a68, a69, a7a, lu, a7b, a7c, Ea, ajH, ajI, ajJ, ajK, a7d, a7e, i7, a7f, ajL int32
	var a7g, ajM, a7h, a7i, ef, Eb, ajN, ajO, a7j, ajP, a7k, ajQ, a7l, a7m, eg, ajR int32
	var ajS, a7n, a7o, qu, a7p, a7q, tC, tD, qv, ajT, ajU, ajV, ajW, a7r, Ec, ajX int32
	var ajY, ajZ, aj0, a7s, a7t, a7u, aj1, a7v, a7w, aj2, aj3, aj4, a7x, a7y, i8, a7z int32
	var aj5, a7A, aj6, a7B, a7C, lv, aj7, aj8, aj9, a7D, a7E, a7F, aka, akb, akc, tE int32
	var akd, a7G, a7H, a7I, a7J, eh, a7K, a7L, a7M, ake, a7N, a7O, akf, lw, a7P, a7Q int32
	var qw, akg, a7R, Ed, akh, aki, akj, akk, akl, akm, tF, akn, a7S, a7T, a7U, a7V int32
	var ei, a7W, a7X, a7Y, ako, a7Z, a70, akp, lx, a71, a72, qx, tG, a73, Ee, akq int32
	var akr, aks, akt, aku, akv, i9, akw, a74, a75, a76, tH, a77, akx, a78, a79, a8a int32
	var ej, a8b, a8c, tI, ly, aky, akz, a8d, a8e, a8f, akA, a8g, a8h, akB, akC, akD int32
	var akE, ja, akF, a8i, a8j, a8k, tJ, Ef, a8l, a8m, a8n, a8o, lz, a8p, tK, a8q int32
	var a8r, lA, akG, akH, a8s, a8t, a8u, akI, a8v, a8w, akJ, akK, akL, akM, jb, akN int32
	var a8x, a8y, a8z, tL, Eg, a8A, a8B, a8C, a8D, lB, a8E, tM, a8F, a8G, lC, akO int32
	var akP, a8H, a8I, a8J, akQ, a8K, a8L, akR, akS, akT, akU, jc, akV, a8M, a8N, a8O int32
	var tN, Eh, a8P, a8Q, a8R, a8S, lD, a8T, tO, a8U, a8V, lE, akW, akX, a8W, a8X int32
	var a8Y, akY, a8Z, a80, akZ, ak0, ak1, ak2, ek, ak3, a81, a82, a83, ak4, a84, a85 int32
	var a86, tP, Ei, a87, a88, a89, a9a, el, a9b, tQ, a9c, a9d, a9e, ak5, a9f, a9g int32
	var ak6, ak7, ak8, cg, ak9, a9h, a9i, a9j, ala, a9k, a9l, a9m, alb, a9n, a9o, a9p int32
	var tR, alc, a9q, a9r, a9s, a9t, em, a9u, tS, a9v, a9w, a9x, ald, a9y, a9z, ale int32
	var alf, alg, alh, c6, ali, a9A, a9B, a9C, alj, a9D, a9E, a9F, alk, a9G, a9H, a9I int32
	var tT, Ej, a9J, a9K, a9L, a9M, en, a9N, tU, a9O, a9P, a9Q, all, a9R, a9S, alm int32
	var aln, alo, ch, alp, a9T, a9U, a9V, alq, a9W, a9X, a9Y, alr, a9Z, a90, a91, tV int32
	var als, a92, a93, a94, a95, eo, a96, tW, a97, a98, a99, alt, baa, bab, alu, alv int32
	var alw, alx, ep, aly, bac, bad, bae, alz, baf, bag, bah, tX, Ek, bai, baj, bak int32
	var bal, eq, bam, tY, ban, bao, bap, alA, baq, bar, alB, alC, alD, c7, alE, bas int32
	var bat, bau, alF, bav, baw, bax, tZ, alG, bay, baz, baA, baB, er, baC, t0, baD int32
	var baE, baF, alH, baG, baH, alI, alJ, alK, alL, es, alM, baI, baJ, baK, alN, baL int32
	var baM, baN, t1, El, baO, baP, baQ, baR, et, baS, t2, baT, baU, baV, alO, baW int32
	var baX, alP, alQ, alR, c8, alS, baY, baZ, ba0, alT, ba1, ba2, ba3, t3, alU, ba4 int32
	var ba5, ba6, ba7, eu, ba8, t4, ba9, bba, bbb, alV, bbc, bbd, alW, alX, alY, alZ int32
	var ev, al0, bbe, bbf, bbg, al1, bbh, bbi, bbj, t5, Em, bbk, bbl, bbm, bbn, ew int32
	var bbo, t6, bbp, bbq, bbr, al2, bbs, bbt, al3, al4, al5, ci, al6, bbu, bbv, bbw int32
	var al7, bbx, bby, bbz, al8, bbA, bbB, bbC, t7, al9, bbD, bbE, bbF, bbG, ex, bbH int32
	var t8, bbI, bbJ, bbK, ama, bbL, bbM, amb, amc, amd, ame, ey, amf, bbN, bbO, bbP int32
	var amg, bbQ, bbR, bbS, t9, En, bbT, bbU, bbV, bbW, ez, bbX, ua, bbY, bbZ, bb0 int32
	var amh, bb1, bb2, ami, amj, amk, bR, aml, bb3, bb4, bb5, amm, bb6, bb7, bb8, amn int32
	var bb9, bca, bcb, amo, bcc, bcd, bce, ub, amp, bcf, bcg, bch, bci, eA, bcj, uc int32
	var bck, bcl, bcm, amq, bcn, bco, amr, ams, amt, amu, eB, amv, bcp, bcq, bcr, amw int32
	var bcs, bct, bcu, ud, Eo, bcv, bcw, bcx, bcy, eC, bcz, ue, bcA, bcB, bcC, amx int32
	var bcD, bcE, amy, amz, amA, c9, amB, bcF, bcG, bcH, amC, bcI, bcJ, bcK, uf, amD int32
	var bcL, bcM, bcN, bcO, eD, bcP, ug, bcQ, bcR, bcS, amE, bcT, bcU, amF, amG, amH int32
	var amI, da, amJ, bcV, bcW, bcX, amK, bcY, bcZ, bc0, amL, bc1, bc2, bc3, uh, Ep int32
	var bc4, bc5, bc6, bc7, eE, bc8, ui, bc9, bda, bdb, amM, bdc, bdd, amN, amO, amP int32
	var db, amQ, bde, bdf, bdg, amR, bdh, bdi, bdj, uj, amS, bdk, bdl, bdm, bdn, eF int32
	var bdo, uk, bdp, bdq, bdr, amT, bds, bdt, amU, amV, amW, amX, dc, amY, bdu, bdv int32
	var bdw, amZ, bdx, bdy, bdz, am0, bdA, bdB, bdC, ul, Eq, bdD, bdE, bdF, bdG, eG int32
	var bdH, um, bdI, bdJ, bdK, am1, bdL, bdM, am2, am3, am4, dd, am5, bdN, bdO, bdP int32
	var am6, bdQ, bdR, bdS, un, am7, bdT, bdU, bdV, bdW, eH, bdX, uo, bdY, bdZ, bd0 int32
	var am8, bd1, bd2, am9, ana, anb, anc, eI, and, bd3, bd4, bd5, ane, bd6, bd7, bd8 int32
	var up, Er, bd9, bea, beb, bec, eJ, bed, uq, bee, bef, beg, anf, beh, bei, ang int32
	var anh, ani, de, anj, bej, bek, bel, ank, bem, ben, beo, ur, anl, bep, beq, ber int32
	var bes, eK, bet, us, beu, bev, bew, anm, bex, bey, ann, ano, anp, anq, df, anr int32
	var bez, beA, beB, ans, beC, beD, beE, ant, beF, beG, beH, ut, Es, beI, beJ, beK int32
	var beL, eL, beM, uu, beN, beO, beP, anu, beQ, beR, anv, anw, anx, dg, anz, beS int32
	var beT, beU, anA, beV, beW, beX, uv, anB, beY, beZ, be0, be1, eM, be2, uw, be3 int32
	var be4, be5, anC, be6, be7, anD, anE, anF, anG, be8, be9, lF, dh, y4, anH, bfa int32
	var bfb, bfc, anI, bfd, bfe, bff, anJ, bfg, bfh, bfi, ux, Et, bfj, bfk, bfl, bfm int32
	var lG, bfn, uy, lH, anK, anL, anM, anN, bfo, bfp, bfq, anO, bfr, bfs, anP, anQ int32
	var anR, anS, bft, bfu, qy, eN, anT, anU, bfv, bfw, bfx, anV, bfy, bfz, bfA, uz int32
	var Eu, bfB, bfC, bfD, bfE, lI, bfF, uA, lJ, anW, anX, anY, anZ, bfG, bfH, bfI int32
	var an0, bfJ, bfK, an1, an2, an3, an4, di, an5, bfL, bfM, bfN, an6, bfO, bfP, bfQ int32
	var an7, bfR, bfS, bfT, uB, Ev, bfU, bfV, bfW, bfX, dj, bfY, bfZ, Ew, an8, uC int32
	var bf0, bf1, bf2, an9, bf3, bf4, aoa, y5, aob, aoc, dk, aod, bf5, bf6, bf7, aoe int32
	var bf8, bf9, bga, uD, aof, bgb, bgc, bgd, bge, eO, y6, bgf, uE, bgg, bgh, bgi int32
	var aog, bgj, bgk, aoh, aoi, aoj, aok, eP, aol, bgl, bgm, bgn, aom, bgo, bgp, bgq int32
	var uF, Ex, bgr, bgs, bgt, bgu, eQ, bgv, uG, bgw, bgx, bgy, aon, bgz, bgA, aoo int32
	var y7, aop, aoq, bS, aor, bgB, bgC, bgD, aos, bgE, bgF, bgG, aot, bgH, bgI, bgJ int32
	var uH, aou, bgK, bgL, bgM, bgN, bC, y8, bgO, bgP, bgQ, aov, aow, bgR, bgS, aox int32
	var bgT, bgU, uI, bgV, bgW, bgX, aoy, bgY, bgZ, aoz, aoA, aoB, dl, aoC, bg0, bg1 int32
	var bg2, aoD, bg3, bg4, bg5, aoE, bg6, bg7, bg8, uJ, Ey, bg9, bha, bhb, bhc, eR int32
	var bhd, uK, bhe, bhf, bhg, aoF, bhh, bhi, aoG, y9, aoH, aoI, cj, aoJ, bhj, bhk int32
	var bhl, aoK, bhm, bhn, bho, aoL, bhp, bhq, bhr, uL, aoM, bhs, bht, bhu, bhv, eS int32
	var za, bhw, uM, bhx, bhy, bhz, aoN, bhA, bhB, aoO, aoP, aoQ, aoR, dm, bhC, bhD int32
	var bhE, bhF, bD, aoS, bhG, bhH, bhI, aoT, bhJ, bhK, bhL, aoU, bhM, bhN, bhO, aoV int32
	var bhP, bhQ, bhR, aoW, bhS, bhT, bhU, uN, Ez, bhV, bhW, bhX, bhY, dn, bhZ, aoX int32
	var aoY, aoZ, ao0, ao1, ao2, bh0, bh1, bh2, ao3, bh3, bh4, ao4, lK, ao5, ao6, ck int32
	var ao7, bh5, bh6, bh7, ao8, bh8, bh9, bia, ao9, bib, bic, bid, apa, bie, bif, big int32
	var uO, EA, bih, bii, bij, bik, eT, bil, uP, bim, bin, bio, apb, bip, biq, apc int32
	var zb, apd, ape, bT, apf, bir, bis, bit, apg, biu, biv, biw, aph, bix, biy, biz int32
	var api, biA, biB, biC, uQ, apj, biD, biE, biF, biG, eU, zc, biH, uR, biI, biJ int32
	var biK, apk, biL, biM, apl, lL, apm, apn, cl, apo, biN, biO, biP, app, biQ, biR int32
	var biS, apq, biT, biU, biV, apr, biW, biX, biY, uS, EB, biZ, bi0, bi1, bi2, eV int32
	var bi3, uT, bi4, bi5, bi6, aps, bi7, bi8, apt, zd, apu, apv, do, apw, bi9, bja int32
	var bjb, apx, bjc, bjd, bje, uU, apy, bjf, bjg, bjh, bji, eW, ze, bjj, uV, bjk int32
	var bjl, bjm, apz, bjn, bjo, apA, lM, apB, apC, eX, apD, bjp, bjq, bjr, apE, bjs int32
	var bjt, bju, uW, EC, bjv, bjw, bjx, bjy, eY, bjz, uX, bjA, bjB, bjC, apF, bjD int32
	var bjE, apG, zf, apH, apI, dp, apJ, bjF, bjG, bjH, apK, bjI, bjJ, bjK, uY, apL int32
	var bjL, bjM, bjN, bjO, eZ, zg, bjP, uZ, bjQ, bjR, bjS, apM, bjT, bjU, apN, lN int32
	var apO, apP, e0, apQ, bjV, bjW, bjX, apR, bjY, bjZ, bj0, u0, ED, bj1, bj2, bj3 int32
	var bj4, e1, bj5, u1, bj6, bj7, bj8, apS, bj9, bka, apT, zh, apU, apV, cm, apW int32
	var bkb, bkc, bkd, apX, bke, bkf, bkg, apY, bkh, bki, bkj, u2, apZ, bkk, bkl, bkm int32
	var bkn, e2, zi, bko, u3, bkp, bkq, bkr, ap0, bks, bkt, ap1, lO, ap2, ap3, dq int32
	var ap4, bku, bkv, bkw, ap5, bkx, bky, bkz, ap6, bkA, bkB, bkC, u4, EE, bkD, bkE int32
	var bkF, bkG, e3, bkH, u5, bkI, bkJ, bkK, ap7, bkL, bkM, ap8, zj, ap9, aqa, bq int32
	var aqb, bkN, bkO, bkP, aqc, bkQ, bkR, bkS, aqd, bkT, bkU, bkV, aqe, bkW, bkX, bkY int32
	var u6, aqf, bkZ, bk0, bk1, bk2, bt, zk, bk3, bk4, bk5, aqg, EF, bk6, bk7, jd int32
	var qz, bk8, aqh, bk9, aqi, bla, blb, EG, EH, aqj, aqk, blc, bld, u7, ble, blf int32
	var blg, aql, blh, bli, aqm, zl, aqn, aqo, bu, aqp, blj, blk, bll, aqq, blm, bln int32
	var blo, aqr, blp, blq, blr, aqs, bls, blt, blu, aqt, blv, blw, blx, aqu, bly, blz int32
	var blA, u8, EI, blB, blC, blD, blE, bv, blF, blG, blH, aqv, EJ, blI, blJ, je int32
	var EK, blK, aqw, blL, aqx, blM, blN, EL, aqy, aqz, aqA, blO, blP, u9, blQ, blR int32
	var blS, aqB, blT, blU, aqC, zm, aqD, aqE, a5, aqF, blV, blW, blX, aqG, blY, blZ int32
	var bl0, aqH, bl1, bl2, bl3, aqI, bl4, bl5, bl6, aqJ, bl7, bl8, bl9, aqK, bma, bmb int32
	var bmc, va, aqL, bmd, bme, bmf, bmg, bw, zn, bmh, bmi, bmj, aqM, EM, bmk, bml int32
	var jf, qA, bmm, aqN, bmn, aqO, bmo, bmp, EN, EO, aqP, aqQ, bmq, bmr, vb, bms int32
	var bmt, bmu, aqR, bmv, bmw, aqS, zo, aqT, aqU, e4, aqV, bmx, bmy, bmz, aqW, bmA int32
	var bmB, bmC, vc, EP, bmD, bmE, bmF, bmG, e5, bmH, vd, bmI, bmJ, bmK, aqX, bmL int32
	var bmM, aqY, zp, aqZ, aq0, jg, aq1, bmN, bmO, bmP, ve, EQ, bmQ, bmR, bmS, bmT int32
	var e6, bmU, vf, bmV, bmW, bmX, aq2, bmY, bmZ, aq3, lP, aq4, aq5, jh, aq6, bm0 int32
	var bm1, bm2, vg, ER, bm3, bm4, bm5, bm6, e7, bm7, vh, bm8, bm9, bna, aq7, bnb int32
	var bnc, aq8, zq, aq9, ara, e8, arb, bnd, bne, bnf, arc, bng, bnh, bni, vi, ES int32
	var bnj, bnk, bnl, bnm, e9, bnn, vj, bno, bnp, bnq, ard, bnr, bns, are, lQ, arf int32
	var arg, fa, arh, bnt, bnu, bnv, ari, bnw, bnx, bny, vk, ET, bnz, bnA, bnB, bnC int32
	var fb, bnD, vl, bnE, bnF, bnG, arj, bnH, bnI, ark, zr, arl, arm, fc, arn, bnJ int32
	var bnK, bnL, aro, bnM, bnN, bnO, vm, EU, bnP, bnQ, bnR, bnS, fd, bnT, vn, bnU int32
	var bnV, bnW, arp, bnX, bnY, arq, lR, arr, ars, fe, art, bnZ, bn0, bn1, aru, bn2 int32
	var bn3, bn4, vo, EV, bn5, bn6, bn7, bn8, ff, bn9, vp, boa, bob, boc, arv, bod int32
	var boe, arw, zs, arx, ary, fg, arz, bof, bog, boh, arA, boi, boj, bok, vq, EW int32
	var bol, bom, bon, boo, fh, bop, vr, boq, bor, bos, arB, bot, bou, arC, lS, arD int32
	var arE, ji, arF, bov, bow, box, vs, EX, boy, boz, boA, boB, fi, boC, vt, boD int32
	var boE, boF, arG, boG, boH, arH, zt, arI, arJ, dr, arK, boI, boJ, boK, arL, boL int32
	var boM, boN, arM, boO, boP, boQ, vu, EY, boR, boS, boT, boU, fj, boV, vv, boW int32
	var boX, boY, arN, boZ, bo0, arO, lT, arP, arQ, fk, arR, bo1, bo2, bo3, arS, bo4 int32
	var bo5, bo6, vw, EZ, bo7, bo8, bo9, bpa, fl, bpb, vx, bpc, bpd, bpe, arT, bpf int32
	var bpg, arU, zu, arV, arW, ds, arX, bph, bpi, bpj, arY, bpk, bpl, bpm, arZ, bpn int32
	var bpo, bpp, vy, E0, bpq, bpr, bps, bpt, dt, bpu, bpv, E1, ar0, vz, bpw, bpx int32
	var bpy, ar1, bpz, bpA, ar2, lU, ar3, ar4, du, ar5, bpB, bpC, bpD, ar6, bpE, bpF int32
	var bpG, ar7, bpH, bpI, bpJ, vA, E2, bpK, bpL, bpM, bpN, dv, bpO, bpP, E3, ar8 int32
	var vB, bpQ, bpR, bpS, ar9, bpT, bpU, asa, zv, asb, asc, fm, asd, bpV, bpW, bpX int32
	var ase, bpY, bpZ, bp0, vC, E4, bp1, bp2, bp3, bp4, fn, bp5, vD, bp6, bp7, bp8 int32
	var asf, bp9, bqa, asg, lV, ash, asi, dw, asj, bqb, bqc, bqd, ask, bqe, bqf, bqg int32
	var asl, bqh, bqi, bqj, vE, E5, bqk, bql, bqm, bqn, fo, bqo, vF, bqp, bqq, bqr int32
	var asm, bqs, bqt, asn, zw, aso, asp, fp, asq, bqu, bqv, bqw, asr, bqx, bqy, bqz int32
	var vG, E6, bqA, bqB, bqC, bqD, fq, bqE, vH, bqF, bqG, bqH, ass, bqI, bqJ, ast int32
	var lW, asu, asv, bE, asw, bqK, bqL, bqM, asx, bqN, bqO, bqP, asy, bqQ, bqR, bqS int32
	var asz, bqT, bqU, bqV, asA, bqW, bqX, bqY, vI, E7, bqZ, bq0, bq1, bq2, bx, bq3 int32
	var bq4, bq5, asB, E8, vJ, asC, bq6, bq7, bq8, bq9, E9, qB, bra, brb, brc, vK int32
	var brd, bre, brf, asD, brg, brh, asE, zx, asF, asG, cn, asH, bri, brj, brk, asI int32
	var brl, brm, brn, asJ, bro, brp, brq, asK, brr, brs, brt, vL, Fa, bru, brv, brw int32
	var brx, dx, bry, brz, Fb, asL, vM, brA, brB, brC, asM, brD, brE, asN, lX, asO int32
	var asP, dy, asQ, brF, brG, brH, asR, brI, brJ, brK, asS, brL, brM, brN, vN, Fc int32
	var brO, brP, brQ, brR, fr, brS, vO, brT, brU, brV, asT, brW, brX, asU, zy, asV int32
	var asW, fs, asX, brY, brZ, br0, asY, br1, br2, br3, vP, Fd, br4, br5, br6, br7 int32
	var ft, br8, vQ, br9, bsa, bsb, asZ, bsc, bsd, as0, lY, as1, as2, bU, as3, bse int32
	var bsf, bsg, as4, bsh, bsi, bsj, as5, bsk, bsl, bsm, as6, bsn, bso, bsp, as7, bsq int32
	var bsr, bss, vR, Fe, bst, bsu, bsv, bsw, dz, bsx, bsy, Ff, as8, vS, bsz, bsA int32
	var bsB, as9, bsC, bsD, ata, zz, atb, atc, dA, atd, bsE, bsF, bsG, ate, bsH, bsI int32
	var bsJ, atf, bsK, bsL, bsM, vT, Fg, bsN, bsO, bsP, bsQ, fu, bsR, vU, bsS, bsT int32
	var bsU, atg, bsV, bsW, ath, lZ, ati, atj, co, atk, bsX, bsY, bsZ, atl, bs0, bs1 int32
	var bs2, atm, bs3, bs4, bs5, vV, Fh, bs6, bs7, bs8, bs9, fv, bta, vW, btb, btc int32
	var btd, atn, bte, btf, ato, zA, atp, atq, atr, btg, bth, bti, jj, btj, ats, att int32
	var atu, btk, btl, btm, Fi, atv, atw, atx, aty, as, vX, atz, btn, bto, btp, btq int32
	var l1, btr, bts, btt, btu, Fj, atA, atB, Fk, vY, btv, btw, btx, bty, l2, btz int32
	var btA, btB, btC, Fl, atC, atD, Fm, vZ, btD, btE, btF, btG, l3, btH, btI, btJ int32
	var btK, Fn, atE, atF, Fo, v0, btL, btM, btN, btO, l4, btP, btQ, btR, btS, Fp int32
	var atG, atH, Fq, v1, btT, btU, btV, btW, l5, btX, btY, btZ, bt0, Fr, atI, atJ int32
	var Fs, v2, bt1, bt2, bt3, bt4, l6, bt5, bt6, bt7, bt8, Ft, atK, atL, Fu, v3 int32
	var bt9, bua, bub, buc, l7, bud, bue, buf, bug, Fv, atM, atN, Fw, v4, buh, bui int32
	var buj, buk, l8, bul, bum, bun, buo, Fx, atO, atP, atQ, atR, bup, buq, bur, atS int32
	var atT, cp, atU, bus, but, buu, atV, buv, buw, bux, atW, buy, buz, buA, v5, atX int32
	var buB, buC, buD, buE, jk, qC, buF, v6, atY, buG, buH, buI, Fy, atZ, at0, fw int32
	var at1, buJ, buK, buL, at2, buM, buN, buO, v7, Fz, buP, buQ, buR, buS, jl, buT int32
	var v8, at3, at4, buU, buV, buW, at5, at6, dB, at7, buX, buY, buZ, at8, bu0, bu1 int32
	var bu2, v9, at9, bu3, bu4, bu5, bu6, jm, qD, bu7, wa, aua, bu8, bu9, bva, FA int32
	var aub, auc, cq, aud, bvb, bvc, bvd, aue, bve, bvf, bvg, auf, bvh, bvi, bvj, aug int32
	var bvk, bvl, bvm, wb, FB, bvn, bvo, bvp, bvq, jn, bvr, wc, auh, aui, bvs, bvt int32
	var bvu, auj, auk, cr, aul, bvv, bvw, bvx, aum, bvy, bvz, bvA, aun, bvB, bvC, bvD int32
	var wd, auo, bvE, bvF, bvG, bvH, jo, qE, bvI, we, aup, bvJ, bvK, bvL, FC, auq int32
	var aur, fx, aus, bvM, bvN, bvO, aut, bvP, bvQ, bvR, wf, FD, bvS, bvT, bvU, bvV int32
	var jp, bvW, wg, auu, auv, bvX, bvY, bvZ, auw, aux, cs, auy, bv0, bv1, bv2, auz int32
	var bv3, bv4, bv5, auA, bv6, bv7, bv8, wh, auB, bv9, bwa, bwb, bwc, jq, qF, bwd int32
	var wi, auC, bwe, bwf, bwg, FE, auD, auE, fy, auF, bwh, bwi, bwj, auG, bwk, bwl int32
	var bwm, wj, FF, bwn, bwo, bwp, bwq, jr, bwr, wk, auH, auI, bws, bwt, bwu, auJ int32
	var auK, zB, bwv, auL, bww, bwx, aj, fz, auM, bwy, bwz, bwA, auN, bwB, bwC, bwD int32
	var bwE, bwF, bwG, auO, bwH, bwI, auP, auQ, auR, js, auS, bwJ, bwK, bwL, wl, FG int32
	var bwM, bwN, bwO, bwP, fA, bwQ, wm, bwR, bwS, bwT, auT, bwU, bwV, auU, wn, auV int32
	var auW, bwW, bwX, l9, fB, jt, auX, bwY, bwZ, bw0, auY, bw1, bw2, bw3, wo, FH int32
	var bw4, bw5, bw6, bw7, ma, bw8, wp, mb, auZ, au0, au1, au2, bw9, bxa, bxb, au3 int32
	var bxc, bxd, au4, wq, au5, au6, fC, au7, bxe, bxf, bxg, au8, bxh, bxi, bxj, wr int32
	var FI, bxk, bxl, bxm, bxn, fD, bxo, ws, bxp, bxq, bxr, au9, bxs, bxt, ava, avb int32
	var mc, avc, avd, fE, ave, bxu, bxv, bxw, avf, bxx, bxy, bxz, wt, FJ, bxA, bxB int32
	var bxC, bxD, fF, bxE, wu, bxF, bxG, bxH, avg, bxI, bxJ, avh, avi, avj, fG, avk int32
	var bxK, bxL, bxM, avl, bxN, bxO, bxP, wv, FK, bxQ, bxR, bxS, bxT, fH, bxU, ww int32
	var bxV, bxW, bxX, avm, bxY, bxZ, avn, avo, md, avp, avq, fI, avr, bx0, bx1, bx2 int32
	var avs, bx3, bx4, bx5, wx, FL, bx6, bx7, bx8, bx9, fJ, bya, wy, byb, byc, byd int32
	var avt, bye, byf, avu, avv, avw, ct, avx, byg, byh, byi, avy, byj, byk, byl, avz int32
	var bym, byn, byo, avA, byp, byq, byr, wz, FM, bys, byt, byu, byv, fK, byw, wA int32
	var byx, byy, byz, avB, byA, byB, avC, avD, me, avE, avF, avG, byC, byD, byE, mf int32
	var byF, avH, avI, byG, byH, byI, mg, avJ, avK, avL, avM, avN, FN, byJ, avO, byK int32
	var av, byL, byM, avP, avQ, avR, byN, byO, avS, FO, ju, avT, byP, byQ, byR, wB int32
	var FP, byS, byT, byU, byV, fL, byW, wC, byX, byY, byZ, avU, by0, by1, avV, avW int32
	var avX, by2, by3, mh, fM, avY, by4, by5, by6, avZ, by7, by8, by9, wD, FQ, bza int32
	var bzb, bzc, bzd, mi, bze, wE, mj, av0, av1, av2, av3, bzf, bzg, bzh, av4, bzi int32
	var bzj, av5, wF, av6, av7, jv, av8, bzk, bzl, bzm, wG, FR, bzn, bzo, bzp, bzq int32
	var fN, bzr, wH, bzs, bzt, bzu, av9, bzv, bzw, awa, awb, awc, awd, awe, bzx, bzy int32
	var bzz, mk, bzA, awf, awg, bzB, bzC, bzD, awh, awi, awj, awk, awl, FS, bzE, awm int32
	var bzF, at, bzG, bzH, awn, awo, awp, bzI, bzJ, awq, FT, jw, awr, bzK, bzL, bzM int32
	var wI, FU, bzN, bzO, bzP, bzQ, fO, bzR, wJ, bzS, bzT, bzU, aws, bzV, bzW, awt int32
	var awu, awv, bzX, bzY, ml, fP, wK, aww, bzZ, bz0, bz1, awx, bz2, bz3, bz4, wL int32
	var FV, bz5, bz6, bz7, bz8, mm, bz9, wM, mn, awy, awz, awA, awB, bAa, bAb, bAc int32
	var awC, bAd, bAe, awD, wN, awE, awF, jx, awG, bAf, bAg, bAh, wO, FW, bAi, bAj int32
	var bAk, bAl, fQ, bAm, wP, bAn, bAo, bAp, awH, bAq, bAr, awI, wQ, awJ, awK, awL int32
	var bAs, bAt, bAu, mo, bAv, awM, bAw, bAx, bAy, wR, awN, awO, awP, awQ, qG, awR int32
	var awS, bAz, bAA, bAB, awT, awU, wS, mp, zC, awV, FX, FY, FZ, awW, wT, F0 int32
	var awX, awY, awZ, aw0, aw1, aw2, aw3, aw4, jy, aw5, wU, jz, wV, jA, wW, mq int32
	var F1, F2, F3, qH, F4, qI, F5, qJ, F6, qK, F7, F8, F9, mr, ms, zD int32
	var mt, zE, mu, zF, zG, aw6, aw7, aw8, aw9, Ga, zH, mv, zI, mw, zJ, mx int32
	var zK, my, zL, mz, zM, mA, zN, mB, zO, mC, axa, axb, axc, axd, Gb, zP int32
	var axe, axf, axg, Gc, zQ, axh, axi, axj, axk, Gd, axl, axm, axn, axo, Ge, zR int32
	var mD, zS, mE, zT, mF, zU, mG, zV, mH, zW, zX, zY, zZ, z0, axp, axq int32
	var axr, axs, qL, mI, z1, aU, aV, aW, z2, a6, a7, axt, Gf, Gg, Gh, axu int32
	var Gi, bn, bo, bp, Gj, Gk, Gl, Gm, Gn, Go, axv, axw, axx, axy, axz, axA int32
	var axB, axC, axD, axE, axF, mJ, mK, mL, au, aH, aI, aJ, aK, axG, axH, axI int32
	var axJ, axK, Gp, wX, qM, wY, wZ, axL, axM, axN, axO, axP, axQ, qN, qO, z3 int32
	var z4, aA, axR, axS, Gq, Gr, Gs, Gt, Gu, Gv, Gw, axT, axU, axV, axW, Gx int32
	var axX, axY, axZ, Gy, a8, a9, ba, Gz, GA, GB, GC, ax0, ax1, ax2, ax3, GD int32
	var ax4, ax5, ax6, ax7, ax8, ax9, aya, ayb, ayc, ayd, aye, ayf, ayg, ayh, ayi, ayj int32
	var ayk, ayl, aym, ap, aq, GE, GF, GG, GH, GI, mM, mN, w0, w1, w2, w3 int32
	var ayn, ayo, ayp, ayq, ayr, ays, z5, ayt, ayu, ayv, ayw, GJ, GK, ayx, ayy, ayz int32
	var ayA, qP, ayB, qQ, ayC, qR, mO, mP, mQ, mR, mS, aZ, a0, a1, ayD, u int32
	var v, w, ayE, ak, al, am, an, ao, bb, bc, bd, be, bf, bg, ayF, ayG int32
	var ayH, ayI, ayJ, ayK, ayL, ayM, ayN, ayO, w4, ayP, ayQ, w5, ayR, ayS, GL, ayT int32
	var ayU, ayV, ayW, ayX, z6, z7, z8, z9, ayY, ayZ, ay0, ay1, ay2, ay3, ay4, GM int32
	var ay5, ay6, ay7, ay8, ay9, w6, Aa, Ab, Ac, GN, bF, bG, bH, bI, bJ, bK int32
	var aza, azb, Ad, Ae, Af, azc, azd, aze, azf, qS, Ag, Ah, Ai, qT, GO, GP int32
	var GQ, GR, qU, azg, azh, azi, azj, azk, azl, azm, azn, GS, qV, qW, qX, GT int32
	var GU, GV, GW, qY, qZ, q0, q1, q2, azo, azp, azq, azr, azs, azt, w7, dC int32
	var dD, Aj, Ak, Al, GX, aw, ax, GY, ay, az, azu, aL, aM, aN, aO, w8 int32
	var Am, An, Ao, Ap, Aq, Ar, As, At, Au, q3, q4, q5, q6, GZ, azv, azw int32
	var azx, azy, azz, azA, azB, G4, jB, jC, w9, xa, xb, xc, q7, Av, Aw, Ax int32
	var Ay, Az, AA, AB, AC, AD, AE, azC, bV, bW, bX, q8, bY, bZ, b0, azD int32
	var azE, azF, azG, azH, azI, azJ, azK, azL, azM, azN, azO, azP, azQ, azR, Ha, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, xd, xe, xf, xg, xh, xi, xj, xk int32
	var xl, xm, azS, z, A, y, B, C, D, E, F, G, H, I, J, K int32
	var L, azT, azU, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var azV, azW, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, rj, rk, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, azX, azY, xn, xo, xp, xq int32
	var xr, xs, xt, xu, xv, xw, xx, xy, xz, xA, xB, xC, xD, xE, xF, xG int32
	var xH, xI, azZ, az0, xJ, xK, xL, xM, xN, xO, xP, xQ, xR, xS, f, g int32
	var h, i, j, k, l, n, o, p, az1, az2, xT, xU, xV, xW, xX, xY int32
	var xZ, x0, mT, az3, az4, rl, rm, rn, ro, rp, rq, rr, rs, az5, az6, x1 int32
	var x2, x3, x4, x5, x6, x7, b1, b2, b3, b4, b5, b6, b7, az7, az8, x8 int32
	var x9, ya, yb, yc, yd, aB, aC, aD, aE, aF, aG, az9, aAa, ye, yf, yg int32
	var yh, yi, mU, mV, mW, mX, mY, aAb, aAc, mZ, m0, m1, m2, aAd, aAe, aAf int32
	var bAC, bAD, bAE, Hb, Hc, aAg, aAh, s, r, t, bAF, aAi, bAG, bAH, Hd, aAj int32
	var AF, bAI, aAk, aAl, bAJ, bAK, bAL, bAM, fR, bAN, bAO, aAm, He, Hf int32
	var bAP, bAQ, bAR, bAS, bAT, bAU, bAV, bAW, bAX, bAY, bAZ, bA0, bA1, bA2, bA3, bA4 int64
	var bA5, bA6, bA7, bA8, bA9, bBa, bBb, bBc, bBd, bBe, bBf int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aAw, aNT, aN7, aPc, aPt, aPK, aP1, aQf, aQI, aQ7, aRj, aRV, aVF, aVM, aVT, aV0
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aV7, aWo, aWu, aWL, aW1, aXh, aXt, aXJ, aXZ, aYf, aYv, aYH, aYT, aY5, aZA, aZI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aZQ, aZY, aZ6, a0e, a0m, a0y, a0K, a0W, a08, a1k, a1w, a1I, a1U, a12, a2d, a2k
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a2r, a2y, a2F, a2M, a23, a3j, a3z, a3L, a31, a4h, a4t, a4F, a4R, a43, a5f, a5r
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a5D, a5P, a51, a6d, a6t, a6J, a6Z, a7b, a7K, a7W, a8b, a8c, a8p, a8E, a8T, a9b
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a9u, a9N, a96, bam, baC, baS, ba8, bbo, bbH, bbX, bcj, bcz, bcP, bc8, bdo, bdH
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bdX, bed, bet, beM, be2, bfn, bfF, bfY, bgf, bgv, bgO, bhd, bhw, bhZ, bil, biH
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bi3, bjj, bjz, bjP, bj5, bko, bkH, bk3, blF, bmh, bmH, bmU, bm7, bnn, bnD, bnT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bn9, bop, boC, boV, bpb, bpu, bpO, bp5, bqo, bqE, bq3, bra, bry, brS, br8, bsx
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bsR, bta, btj, btr, btz, btH, btP, btX, bt5, bud, bul, buF, buT, bu7, bvr, bvI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bvW, bwd, bwr, bwQ, bw8, bxo, bxE, bxU, bya, byw, byF, byW, bze, bzr, bzA, bzR
	_, _, _ = bz9, bAm, bAv
	aAn = m.G0
	b = aAn - 256
	m.G0 = b
	aAo = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(aAo)+uint32(_consts[0])))
	if Hg == 0 {
		goto p6
	}
	if Hg != l0 {
		goto p7
	}
	He = 0
	Hf = b
dp:
	m.G0 = Hf + 256
	return He
p6:
	Hh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Hh {
		goto p8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Hh + 1
p8:
	Hi = m.G1
	*(*int32)(unsafe.Add(a, uint32(Hi)+uint32(_consts[0]))) = l0
	yj = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Hi)+uint32(_consts[1]))) = yj
	AG = 0
	if yj != 0 {
		goto p9
	}
	s = AG
	r = b
	t = 1
b:
	bAF = m.G1
	aAi = *(*int32)(unsafe.Add(a, uint32(bAF)+uint32(_consts[0])))
	if aAi == 0 {
		goto qa
	}
	bAG = m.G1
	bAH = *(*int32)(unsafe.Add(a, uint32(bAG)+uint32(_consts[1])))
	if s^1|base.B2i32(bAH == 0) != 0 {
		AF = aAi
		goto qb
	}
	Hd = m.G1
	Fn4944(m, Hd+81155, t, Hd+3579)
	a = m.M
	aAj = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[0])))
	if aAj == 0 {
		fR = r
		goto C
	}
	AF = aAj
qb:
	bAI = m.G1
	*(*int32)(unsafe.Add(a, uint32(bAI)+uint32(_consts[0]))) = 0
	aAk = *(*int32)(unsafe.Add(a, uint32(AF)))
	if 1073741823 < aAk {
		fR = r
		goto C
	}
	aAl = aAk + -1
	*(*int32)(unsafe.Add(a, uint32(AF))) = aAl
	if aAl != 0 {
		fR = r
		goto C
	}
	m.Env.X_Py_Dealloc(m, AF)
	a = m.M
	fR = r
C:
	bAN = m.G1
	bAO = *(*int32)(unsafe.Add(a, uint32(bAN)+uint32(_consts[0])))
	if bAO != 0 {
		goto qc
	}
	aAm = -1
qd:
	He = aAm
	Hf = fR
	goto dp
p7:
	aAp = m.G1
	aAq = m.G6
	aAr = *(*int32)(unsafe.Add(a, uint32(aAq)))
	m.Env.PyErr_SetString(m, aAr, aAp+122032)
	a = m.M
	He = -1
	Hf = b
	goto dp
p9:
	Hj = *(*int32)(unsafe.Add(a, uint32(yj)))
	if 1073741823 < Hj {
		goto qe
	}
	*(*int32)(unsafe.Add(a, uint32(yj))) = Hj + 1
qe:
	Hk = m.G1
	Hl = m.Env.PyImport_AddModuleRef(m, Hk+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Hk)+uint32(_consts[2]))) = Hl
	if Hl == 0 {
		s = AG
		r = b
		t = 1
		goto b
	}
	Hm = m.G1
	Hn = m.Env.PyImport_AddModuleRef(m, Hm+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Hm)+uint32(_consts[3]))) = Hn
	if Hn == 0 {
		s = AG
		r = b
		t = 1
		goto b
	}
	Ho = 0
	AH = m.G1
	aAs = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[0])))
	aAt = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[2])))
	aAu = m.Env.PyObject_SetAttrString(m, aAs, AH+93996, aAt)
	a = m.M
	if !(Ho <= aAu) {
		s = Ho
		r = b
		t = 1
		goto b
	}
	aAv = m.G7
	AI = *(*int32)(unsafe.Add(a, uint32(aAv)))
	if AI&-65536 == 51314688 {
		goto qf
	}
	Hp = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(AI) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(AI)>>(uint(Hp)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	AJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = AJ + 81160
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = AJ + 53884
	Hq = b + 48
	aAw = m.Env.PyOS_snprintf(m, Hq, int32(200), AJ+71310, b+Hp)
	a = m.M
	Hr = 1
	AK = 0
	aAx = m.Env.PyErr_WarnEx(m, AK, Hq, Hr)
	a = m.M
	if aAx < AK {
		s = AK
		r = b
		t = Hr
		goto b
	}
qf:
	Hs = 0
	aAy = m.G1
	Ht = m.Env.PyTuple_New(m, Hs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aAy)+uint32(_consts[4]))) = Ht
	if Ht == 0 {
		s = Hs
		r = b
		t = 1
		goto b
	}
	Hu = 0
	Hv = m.G1
	Hw = m.Env.PyBytes_FromStringAndSize(m, Hv+122704, Hu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[5]))) = Hw
	if Hw == 0 {
		s = Hu
		r = b
		t = 1
		goto b
	}
	Hx = 0
	Hy = m.G1
	Hz = m.Env.PyUnicode_FromStringAndSize(m, Hy+122704, Hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[6]))) = Hz
	if Hz == 0 {
		s = Hx
		r = b
		t = 1
		goto b
	}
	AL = 0
	br = m.Env.PyBytes_FromStringAndSize(m, AL, int32(41795))
	a = m.M
	if br == AL {
		s = AL
		r = b
		t = 1
		goto b
	}
	rt = br + 16
	HA = 0
	HB = HA
	AM = HA
qg:
	aAz = m.G1
	aAA = int32(*(*uint8)(unsafe.Add(a, uint32(aAz+351616+AM))))
	m3 = HB
	yk = aAA | 65280
	jD = AM + 1
qh:
	if yk&1 == 0 {
		goto qi
	}
	aAB = m.G1
	aAC = int32(*(*uint8)(unsafe.Add(a, uint32(aAB+351616+jD))))
	*(*uint8)(unsafe.Add(a, uint32(rt+m3))) = uint8(aAC)
	HC = 1
	ym = m3 + HC
	yn = jD + HC
qj:
	if 41795 <= uint32(ym) {
		goto qk
	}
	if yk&512 == 0 {
		HB = ym
		AM = yn
		goto qg
	}
	m3 = ym
	yk = int32(uint32(yk) >> 1)
	jD = yn
	goto qh
qk:
	if yn != 23298 {
		goto ql
	}
	AR = 0
	AS = AR
	yo = AR
	AT = AR
qm:
	aAG = m.G1
	aAH = int32(*(*uint16)(unsafe.Add(a, uint32(aAG+345984+yo))))
	HG = aAH & 511
	HH = 0
	yp = m.Env.PyUnicode_DecodeUTF8(m, rt+AS, HG, HH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yp
	if yp == HH {
		yq = yp
		goto dq
	}
	if uint32(AT) < 199 {
		yq = yp
		goto dq
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	aAI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	yq = aAI
dq:
	if yq != 0 {
		goto qn
	}
	HI = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < HI {
		goto dr
	}
	HJ = HI + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = HJ
	if HJ != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
dr:
	s = 0
	r = b
	t = 1
	goto b
qi:
	HD = jD + 2
	aAD = m.G1
	HE = aAD + 351616 + jD
	HF = int32(*(*int8)(unsafe.Add(a, uint32(HE))))
	AN = HF & 255
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(HE+1))))
	if HF <= -1 {
		goto qo
	}
	AO = HD
	yl = ru
	AP = AN
ds:
	AQ = yl + 3
	if AQ == 0 {
		goto qp
	}
	base.MemoryCopy(m, rt+m3, rt+(m3-(AP+yl))+-3, AQ)
qp:
	ym = AQ + m3
	yn = AO
	goto qj
qo:
	if !(base.I32_extend8_s(ru) < 0) {
		AO = HD
		yl = ru & 31
		AP = ru<<2&384 + AN
		goto ds
	}
	aAE = m.G1
	aAF = int32(*(*uint8)(unsafe.Add(a, uint32(aAE+351616+jD+2))))
	AO = jD + 3
	yl = aAF
	AP = ru<<7&16256 + AN
	goto ds
ql:
	bAC = m.G1
	bAD = m.G6
	bAE = *(*int32)(unsafe.Add(a, uint32(bAD)))
	m.Env.PyErr_SetString(m, bAE, bAC+70322)
	a = m.M
	Hb = 1
	Hc = 0
	aAg = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < aAg {
		s = Hc
		r = b
		t = Hb
		goto b
	}
	aAh = aAg + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = aAh
	if aAh != 0 {
		s = Hc
		r = b
		t = Hb
		goto b
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	s = Hc
	r = b
	t = Hb
	goto b
qq:
	AU = HK
	yr = -732
qr:
	HM = m.G1
	aAK = int32(*(*uint16)(unsafe.Add(a, uint32(HM+350880+yr+732))))
	HN = aAK & 2047
	HO = m.Env.PyBytes_FromStringAndSize(m, rt+AU, HN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(HM+940308+yr)+uint32(_consts[7]))) = HO
	if HO != 0 {
		goto qs
	}
	AV = 1
	AW = 0
	HP = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < HP {
		s = AW
		r = b
		t = AV
		goto b
	}
	HQ = HP + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = HQ
	if HQ != 0 {
		s = AW
		r = b
		t = AV
		goto b
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	s = AW
	r = b
	t = AV
	goto b
qn:
	aAJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(aAJ+940308+yo+1556))) = yq
	HK = AS + HG
	HL = AT + 1
	if HL != 1224 {
		AS = HK
		yo = yo + 4
		AT = HL
		goto qm
	}
	goto qq
qt:
	HS = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < HS {
		goto dt
	}
	HT = HS + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = HT
	if HT != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
dt:
	AX = 1556
qu:
	AY = 1
	aAL = m.G1
	aAM = *(*int32)(unsafe.Add(a, uint32(aAL+940308+AX)))
	aAN = m.Env.PyObject_Hash(m, aAM)
	a = m.M
	if aAN == -1 {
		goto qv
	}
	HU = AX + 4
	if HU != 7184 {
		AX = HU
		goto qu
	}
	dE = 0
	aAO = m.G1
	HV = m.Env.PyLong_FromLong(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aAO)+uint32(_consts[8]))) = HV
	if HV == dE {
		s = dE
		r = b
		t = AY
		goto b
	}
	aAP = m.G1
	HW = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aAP)+uint32(_consts[9]))) = HW
	if HW == 0 {
		s = dE
		r = b
		t = AY
		goto b
	}
	m4 = 1
	aAQ = m.G1
	HX = m.Env.PyLong_FromLong(m, m4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aAQ)+uint32(_consts[10]))) = HX
	if HX == 0 {
		s = dE
		r = b
		t = m4
		goto b
	}
	aAR = m.G1
	HY = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aAR)+uint32(_consts[11]))) = HY
	if HY == 0 {
		s = dE
		r = b
		t = m4
		goto b
	}
	aAS = m.G1
	HZ = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aAS)+uint32(_consts[12]))) = HZ
	if HZ == 0 {
		s = dE
		r = b
		t = m4
		goto b
	}
	aAT = m.G1
	H0 = m.Env.PyLong_FromLong(m, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aAT)+uint32(_consts[13]))) = H0
	if H0 == 0 {
		s = dE
		r = b
		t = m4
		goto b
	}
	aAU = m.G1
	H1 = m.Env.PyLong_FromLong(m, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aAU)+uint32(_consts[14]))) = H1
	if H1 == 0 {
		s = dE
		r = b
		t = m4
		goto b
	}
	aAV = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = aAV
	H2 = 1
	rv = m.Env.PyTuple_Pack(m, H2, b)
	a = m.M
	if rv == 0 {
		goto qw
	}
	H3 = m.G1
	H4 = Fn4896(m, 0, H3+802176, rv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[15]))) = H4
	H5 = *(*int32)(unsafe.Add(a, uint32(rv)))
	if 1073741823 < H5 {
		H7 = H4
		goto qx
	}
	H6 = H5 + -1
	*(*int32)(unsafe.Add(a, uint32(rv))) = H6
	if H6 != 0 {
		goto qy
	}
	m.Env.X_Py_Dealloc(m, rv)
	a = m.M
qy:
	aAW = m.G1
	aAX = *(*int32)(unsafe.Add(a, uint32(aAW)+uint32(_consts[15])))
	H7 = aAX
qx:
	if H7 != 0 {
		goto du
	}
qw:
	aAY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aAY == 0 {
		goto du
	}
	s = H2
	r = b
	t = 1
	goto b
qs:
	HR = yr + 4
	if HR != 0 {
		AU = AU + HN
		yr = HR
		goto qr
	}
	goto qt
i:
	aAf = 1
	s = aAf
	r = b
	t = aAf
	goto b
dv:
	AZ = m.G1
	aA5 = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[15])))
	If = Fn4896(m, aA5, AZ+802264, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[16]))) = If
	if If != 0 {
		goto qz
	}
	aA6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA6 != 0 {
		goto i
	}
qz:
	aA7 = m.G1
	aA8 = *(*int32)(unsafe.Add(a, uint32(aA7)+uint32(_consts[17])))
	if aA8 == 0 {
		goto qA
	}
	A0 = m.G1
	aA9 = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[0])))
	aBa = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[18])))
	aBb = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[19])))
	aBc = m.Env.PyObject_SetAttr(m, aA9, aBa, aBb)
	a = m.M
	if aBc < 0 {
		goto i
	}
qA:
	A1 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if A1 == 0 {
		goto i
	}
	aBd = m.G1
	aBe = m.Env.PyDict_GetItemString(m, A1, aBd+81160)
	a = m.M
	if aBe != 0 {
		goto qB
	}
	Ig = m.G1
	aBf = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[0])))
	aBg = m.Env.PyDict_SetItemString(m, A1, Ig+81160, aBf)
	a = m.M
	if aBg < 0 {
		goto i
	}
qB:
	aBh = Fn4897(m)
	a = m.M
	if aBh < 0 {
		goto i
	}
	aBi = Fn4898(m)
	a = m.M
	if aBi < 0 {
		goto i
	}
	aBj = Fn4899(m)
	a = m.M
	if aBj < 0 {
		goto i
	}
	aBk = Fn4900(m)
	a = m.M
	if aBk < 0 {
		goto i
	}
	aBl = Fn4901(m)
	a = m.M
	if aBl < 0 {
		goto i
	}
	aBm = Fn4902(m)
	a = m.M
	if aBm < 0 {
		goto i
	}
	aBn = Fn4903(m)
	a = m.M
	if aBn < 0 {
		goto i
	}
	aBo = Fn4904(m)
	a = m.M
	if aBo < 0 {
		goto i
	}
	aBp = Fn4905(m)
	a = m.M
	if aBp < 0 {
		goto i
	}
	aBq = Fn4906(m)
	a = m.M
	if aBq < 0 {
		goto i
	}
	aBr = Fn4907(m)
	a = m.M
	if aBr < 0 {
		goto i
	}
	aBs = Fn4908(m)
	a = m.M
	if aBs < 0 {
		goto i
	}
	aBt = Fn4909(m)
	a = m.M
	if aBt < 0 {
		goto i
	}
	aBu = Fn4910(m)
	a = m.M
	if aBu < 0 {
		goto i
	}
	aBv = Fn4911(m)
	a = m.M
	if aBv < 0 {
		goto i
	}
	aBw = Fn4912(m)
	a = m.M
	if aBw < 0 {
		goto i
	}
	aBx = Fn4913(m)
	a = m.M
	if aBx < 0 {
		goto i
	}
	aBy = Fn4914(m)
	a = m.M
	if aBy < 0 {
		goto i
	}
	aBz = Fn4915(m)
	a = m.M
	if aBz < 0 {
		goto i
	}
	aBA = Fn4916(m)
	a = m.M
	if aBA < 0 {
		goto i
	}
	aBB = Fn4917(m)
	a = m.M
	if aBB < 0 {
		goto i
	}
	aBC = Fn4918(m)
	a = m.M
	if aBC < 0 {
		goto i
	}
	aBD = Fn4919(m)
	a = m.M
	if aBD < 0 {
		goto i
	}
	aBE = Fn4920(m)
	a = m.M
	if aBE < 0 {
		goto i
	}
	aBF = Fn4921(m)
	a = m.M
	if aBF < 0 {
		goto i
	}
	aBG = Fn4922(m)
	a = m.M
	if aBG < 0 {
		goto i
	}
	e = 1
	ry = 0
	aBH = m.G1
	aBI = *(*int32)(unsafe.Add(a, uint32(aBH)+uint32(_consts[20])))
	m5 = Fn4923(m, aBI, ry, ry, ry, ry)
	a = m.M
	if m5 != 0 {
		goto qC
	}
	s = e
	r = b
	t = 5
	goto b
qv:
	s = 0
	r = b
	t = AY
	goto b
du:
	aAZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aAZ != 0 {
		goto i
	}
	aA0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA0 != 0 {
		goto i
	}
	H8 = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if H8 == 0 {
		goto aJ
	}
	aA1 = m.G1
	rw = m.Env.PyUnicode_FromStringAndSize(m, aA1+102922, int32(9))
	a = m.M
	if rw == 0 {
		goto aJ
	}
	rx = m.Env.PyObject_GetItem(m, H8, rw)
	a = m.M
	H9 = *(*int32)(unsafe.Add(a, uint32(rw)))
	if 1073741823 < H9 {
		goto dw
	}
	Ia = H9 + -1
	*(*int32)(unsafe.Add(a, uint32(rw))) = Ia
	if Ia != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, rw)
	a = m.M
dw:
	if rx == 0 {
		goto aJ
	}
	Ib = m.Env.PyObject_IsTrue(m, rx)
	a = m.M
	Ic = *(*int32)(unsafe.Add(a, uint32(rx)))
	if 1073741823 < Ic {
		goto dx
	}
	Id = Ic + -1
	*(*int32)(unsafe.Add(a, uint32(rx))) = Id
	if Id != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, rx)
	a = m.M
dx:
	if Ib != -1 {
		aA2 = m.G1
		*(*int32)(unsafe.Add(a, uint32(aA2)+uint32(_consts[21]))) = Ib
		goto dv
	}
aJ:
	Ie = 1
	aA3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(aA3)+uint32(_consts[21]))) = Ie
	aA4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA4 == 0 {
		goto dv
	}
	s = Ie
	r = b
	t = 1
	goto b
qC:
	Ih = m.G1
	aBJ = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[1])))
	aBK = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[22])))
	aBL = m.Env.PyDict_SetItem(m, aBJ, aBK, m5)
	a = m.M
	if 0 <= aBL {
		goto qD
	}
	bY = m5
	bZ = ry
	b0 = 5
z:
	azD = bY
	azE = bZ
	azF = 0
	azG = b0
qE:
	azH = azD
	azI = azE
	azJ = 0
	azK = azF
	azL = azG
qF:
	azM = azH
	azN = azI
	azO = 0
	azP = azJ
	azQ = azK
	azR = azL
qG:
	Ha = 0
	aa = azM
	ab = azN
	ac = azO
	ad = azP
	ae = Ha
	af = Ha
	ag = azQ
	ah = azR
	ai = Ha
f:
	xd = aa
	xe = ab
	xf = ac
	xg = ad
	xh = ae
	xi = af
	xj = ag
	xk = ah
	xl = ai
	xm = 0
ad:
	azS = 0
	z = e
	A = b
	y = xd
	B = xe
	C = xf
	D = azS
	E = xg
	F = xh
	G = xi
	H = xj
	I = xk
	J = xl
	K = xm
	L = azS
d:
	azT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < azT {
		goto dy
	}
	azU = azT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = azU
	if azU != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
dy:
	if D == 0 {
		q9 = z
		ra = A
		rb = B
		rc = C
		rd = E
		re = F
		rf = G
		rg = H
		rh = I
		ri = J
		rj = K
		rk = L
		goto ae
	}
	N = z
	O = A
	P = B
	Q = C
	R = D
	S = E
	T = F
	U = G
	V = H
	W = I
	X = J
	Y = K
	Z = L
e:
	azV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < azV {
		q9 = N
		ra = O
		rb = P
		rc = Q
		rd = S
		re = T
		rf = U
		rg = V
		rh = W
		ri = X
		rj = Y
		rk = Z
		goto ae
	}
	azW = azV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = azW
	if azW != 0 {
		q9 = N
		ra = O
		rb = P
		rc = Q
		rd = S
		re = T
		rf = U
		rg = V
		rh = W
		ri = X
		rj = Y
		rk = Z
		goto ae
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	q9 = N
	ra = O
	rb = P
	rc = Q
	rd = S
	re = T
	rf = U
	rg = V
	rh = W
	ri = X
	rj = Y
	rk = Z
ae:
	if rk == 0 {
		xn = q9
		xo = ra
		xp = rb
		xq = rc
		xr = rd
		xs = re
		xt = rf
		xu = rg
		xv = rh
		xw = ri
		xx = rj
		goto aK
	}
	cu = q9
	cv = ra
	cw = rb
	cx = rc
	cy = rd
	cz = re
	cA = rf
	cB = rg
	cC = rh
	cD = ri
	cE = rj
	cF = rk
D:
	azX = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < azX {
		xn = cu
		xo = cv
		xp = cw
		xq = cx
		xr = cy
		xs = cz
		xt = cA
		xu = cB
		xv = cC
		xw = cD
		xx = cE
		goto aK
	}
	azY = azX + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = azY
	if azY != 0 {
		xn = cu
		xo = cv
		xp = cw
		xq = cx
		xr = cy
		xs = cz
		xt = cA
		xu = cB
		xv = cC
		xw = cD
		xx = cE
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	xn = cu
	xo = cv
	xp = cw
	xq = cx
	xr = cy
	xs = cz
	xt = cA
	xu = cB
	xv = cC
	xw = cD
	xx = cE
aK:
	if xx == 0 {
		xJ = xn
		xK = xo
		xL = xp
		xM = xq
		xN = xr
		xO = xs
		xP = xt
		xQ = xu
		xR = xv
		xS = xw
		goto aL
	}
	xy = xn
	xz = xo
	xA = xp
	xB = xq
	xC = xr
	xD = xs
	xE = xt
	xF = xu
	xG = xv
	xH = xw
	xI = xx
dz:
	azZ = *(*int32)(unsafe.Add(a, uint32(xI)))
	if 1073741823 < azZ {
		xJ = xy
		xK = xz
		xL = xA
		xM = xB
		xN = xC
		xO = xD
		xP = xE
		xQ = xF
		xR = xG
		xS = xH
		goto aL
	}
	az0 = azZ + -1
	*(*int32)(unsafe.Add(a, uint32(xI))) = az0
	if az0 != 0 {
		xJ = xy
		xK = xz
		xL = xA
		xM = xB
		xN = xC
		xO = xD
		xP = xE
		xQ = xF
		xR = xG
		xS = xH
		goto aL
	}
	m.Env.X_Py_Dealloc(m, xI)
	a = m.M
	xJ = xy
	xK = xz
	xL = xA
	xM = xB
	xN = xC
	xO = xD
	xP = xE
	xQ = xF
	xR = xG
	xS = xH
aL:
	if xP == 0 {
		xT = xJ
		xU = xK
		xV = xL
		xW = xM
		xX = xN
		xY = xO
		xZ = xQ
		x0 = xR
		mT = xS
		goto aM
	}
	f = xJ
	g = xK
	h = xL
	i = xM
	j = xN
	k = xO
	l = xP
	n = xQ
	o = xR
	p = xS
a:
	az1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az1 {
		xT = f
		xU = g
		xV = h
		xW = i
		xX = j
		xY = k
		xZ = n
		x0 = o
		mT = p
		goto aM
	}
	az2 = az1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az2
	if az2 != 0 {
		xT = f
		xU = g
		xV = h
		xW = i
		xX = j
		xY = k
		xZ = n
		x0 = o
		mT = p
		goto aM
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	xT = f
	xU = g
	xV = h
	xW = i
	xX = j
	xY = k
	xZ = n
	x0 = o
	mT = p
aM:
	if mT == 0 {
		goto aN
	}
	az3 = *(*int32)(unsafe.Add(a, uint32(mT)))
	if 1073741823 < az3 {
		goto aN
	}
	az4 = az3 + -1
	*(*int32)(unsafe.Add(a, uint32(mT))) = az4
	if az4 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, mT)
	a = m.M
aN:
	if xY == 0 {
		x1 = xT
		x2 = xU
		x3 = xV
		x4 = xW
		x5 = xX
		x6 = xZ
		x7 = x0
		goto aO
	}
	rl = xT
	rm = xU
	rn = xV
	ro = xW
	rp = xX
	rq = xY
	rr = xZ
	rs = x0
aP:
	az5 = *(*int32)(unsafe.Add(a, uint32(rq)))
	if 1073741823 < az5 {
		x1 = rl
		x2 = rm
		x3 = rn
		x4 = ro
		x5 = rp
		x6 = rr
		x7 = rs
		goto aO
	}
	az6 = az5 + -1
	*(*int32)(unsafe.Add(a, uint32(rq))) = az6
	if az6 != 0 {
		x1 = rl
		x2 = rm
		x3 = rn
		x4 = ro
		x5 = rp
		x6 = rr
		x7 = rs
		goto aO
	}
	m.Env.X_Py_Dealloc(m, rq)
	a = m.M
	x1 = rl
	x2 = rm
	x3 = rn
	x4 = ro
	x5 = rp
	x6 = rr
	x7 = rs
aO:
	if x4 == 0 {
		x8 = x1
		x9 = x2
		ya = x3
		yb = x5
		yc = x6
		yd = x7
		goto aQ
	}
	b1 = x1
	b2 = x2
	b3 = x3
	b4 = x4
	b5 = x5
	b6 = x6
	b7 = x7
B:
	az7 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < az7 {
		x8 = b1
		x9 = b2
		ya = b3
		yb = b5
		yc = b6
		yd = b7
		goto aQ
	}
	az8 = az7 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = az8
	if az8 != 0 {
		x8 = b1
		x9 = b2
		ya = b3
		yb = b5
		yc = b6
		yd = b7
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	x8 = b1
	x9 = b2
	ya = b3
	yb = b5
	yc = b6
	yd = b7
aQ:
	if yb == 0 {
		ye = x8
		yf = x9
		yg = ya
		yh = yc
		yi = yd
		goto aR
	}
	aB = x8
	aC = x9
	aD = ya
	aE = yb
	aF = yc
	aG = yd
q:
	az9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < az9 {
		ye = aB
		yf = aC
		yg = aD
		yh = aF
		yi = aG
		goto aR
	}
	aAa = az9 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = aAa
	if aAa != 0 {
		ye = aB
		yf = aC
		yg = aD
		yh = aF
		yi = aG
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	ye = aB
	yf = aC
	yg = aD
	yh = aF
	yi = aG
aR:
	if yh == 0 {
		mZ = ye
		m0 = yf
		m1 = yg
		m2 = yi
		goto aS
	}
	mU = ye
	mV = yf
	mW = yg
	mX = yh
	mY = yi
af:
	aAb = *(*int32)(unsafe.Add(a, uint32(mX)))
	if 1073741823 < aAb {
		mZ = mU
		m0 = mV
		m1 = mW
		m2 = mY
		goto aS
	}
	aAc = aAb + -1
	*(*int32)(unsafe.Add(a, uint32(mX))) = aAc
	if aAc != 0 {
		mZ = mU
		m0 = mV
		m1 = mW
		m2 = mY
		goto aS
	}
	m.Env.X_Py_Dealloc(m, mX)
	a = m.M
	mZ = mU
	m0 = mV
	m1 = mW
	m2 = mY
aS:
	if m1 != 0 {
		goto qH
	}
	s = mZ
	r = m0
	t = m2
	goto b
qD:
	Ii = *(*int32)(unsafe.Add(a, uint32(m5)))
	if 1073741823 < Ii {
		goto dA
	}
	Ij = Ii + -1
	*(*int32)(unsafe.Add(a, uint32(m5))) = Ij
	if Ij != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, m5)
	a = m.M
dA:
	rz = 0
	aBM = m.G1
	aBN = *(*int32)(unsafe.Add(a, uint32(aBM)+uint32(_consts[23])))
	m6 = Fn4923(m, aBN, rz, rz, rz, rz)
	a = m.M
	if m6 == 0 {
		s = e
		r = b
		t = 6
		goto b
	}
	Ik = m.G1
	aBO = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[1])))
	aBP = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[23])))
	aBQ = m.Env.PyDict_SetItem(m, aBO, aBP, m6)
	a = m.M
	if !(0 <= aBQ) {
		bY = m6
		bZ = rz
		b0 = 6
		goto z
	}
	Il = *(*int32)(unsafe.Add(a, uint32(m6)))
	if 1073741823 < Il {
		goto dB
	}
	Im = Il + -1
	*(*int32)(unsafe.Add(a, uint32(m6))) = Im
	if Im != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, m6)
	a = m.M
dB:
	rA = 0
	aBR = m.G1
	aBS = *(*int32)(unsafe.Add(a, uint32(aBR)+uint32(_consts[24])))
	m7 = Fn4923(m, aBS, rA, rA, rA, rA)
	a = m.M
	if m7 == 0 {
		s = e
		r = b
		t = 7
		goto b
	}
	In = m.G1
	aBT = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[1])))
	aBU = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[24])))
	aBV = m.Env.PyDict_SetItem(m, aBT, aBU, m7)
	a = m.M
	if !(0 <= aBV) {
		bY = m7
		bZ = rA
		b0 = 7
		goto z
	}
	Io = *(*int32)(unsafe.Add(a, uint32(m7)))
	if 1073741823 < Io {
		goto dC
	}
	Ip = Io + -1
	*(*int32)(unsafe.Add(a, uint32(m7))) = Ip
	if Ip != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, m7)
	a = m.M
dC:
	rB = 0
	aBW = m.G1
	aBX = *(*int32)(unsafe.Add(a, uint32(aBW)+uint32(_consts[25])))
	m8 = Fn4923(m, aBX, rB, rB, rB, rB)
	a = m.M
	if m8 == 0 {
		s = e
		r = b
		t = 8
		goto b
	}
	Iq = m.G1
	aBY = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[1])))
	aBZ = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[25])))
	aB0 = m.Env.PyDict_SetItem(m, aBY, aBZ, m8)
	a = m.M
	if !(0 <= aB0) {
		bY = m8
		bZ = rB
		b0 = 8
		goto z
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(m8)))
	if 1073741823 < Ir {
		goto dD
	}
	Is = Ir + -1
	*(*int32)(unsafe.Add(a, uint32(m8))) = Is
	if Is != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, m8)
	a = m.M
dD:
	rC = 0
	aB1 = m.G1
	aB2 = *(*int32)(unsafe.Add(a, uint32(aB1)+uint32(_consts[26])))
	m9 = Fn4923(m, aB2, rC, rC, rC, rC)
	a = m.M
	if m9 == 0 {
		s = e
		r = b
		t = 9
		goto b
	}
	It = m.G1
	aB3 = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[1])))
	aB4 = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[26])))
	aB5 = m.Env.PyDict_SetItem(m, aB3, aB4, m9)
	a = m.M
	if !(0 <= aB5) {
		bY = m9
		bZ = rC
		b0 = 9
		goto z
	}
	Iu = *(*int32)(unsafe.Add(a, uint32(m9)))
	if 1073741823 < Iu {
		goto dE
	}
	Iv = Iu + -1
	*(*int32)(unsafe.Add(a, uint32(m9))) = Iv
	if Iv != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, m9)
	a = m.M
dE:
	rD = 0
	aB6 = m.G1
	aB7 = *(*int32)(unsafe.Add(a, uint32(aB6)+uint32(_consts[27])))
	na = Fn4923(m, aB7, rD, rD, rD, rD)
	a = m.M
	if na == 0 {
		s = e
		r = b
		t = 10
		goto b
	}
	Iw = m.G1
	aB8 = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[1])))
	aB9 = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[27])))
	aCa = m.Env.PyDict_SetItem(m, aB8, aB9, na)
	a = m.M
	if !(0 <= aCa) {
		bY = na
		bZ = rD
		b0 = 10
		goto z
	}
	Ix = *(*int32)(unsafe.Add(a, uint32(na)))
	if 1073741823 < Ix {
		goto dF
	}
	Iy = Ix + -1
	*(*int32)(unsafe.Add(a, uint32(na))) = Iy
	if Iy != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, na)
	a = m.M
dF:
	rE = 0
	aCb = m.G1
	aCc = *(*int32)(unsafe.Add(a, uint32(aCb)+uint32(_consts[28])))
	nb = Fn4923(m, aCc, rE, rE, rE, rE)
	a = m.M
	if nb == 0 {
		s = e
		r = b
		t = 11
		goto b
	}
	Iz = m.G1
	aCd = *(*int32)(unsafe.Add(a, uint32(Iz)+uint32(_consts[1])))
	aCe = *(*int32)(unsafe.Add(a, uint32(Iz)+uint32(_consts[28])))
	aCf = m.Env.PyDict_SetItem(m, aCd, aCe, nb)
	a = m.M
	if !(0 <= aCf) {
		bY = nb
		bZ = rE
		b0 = 11
		goto z
	}
	IA = *(*int32)(unsafe.Add(a, uint32(nb)))
	if 1073741823 < IA {
		goto dG
	}
	IB = IA + -1
	*(*int32)(unsafe.Add(a, uint32(nb))) = IB
	if IB != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, nb)
	a = m.M
dG:
	rF = 0
	aCg = m.G1
	aCh = *(*int32)(unsafe.Add(a, uint32(aCg)+uint32(_consts[29])))
	nc = Fn4923(m, aCh, rF, rF, rF, rF)
	a = m.M
	if nc == 0 {
		s = e
		r = b
		t = 12
		goto b
	}
	IC = m.G1
	aCi = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[1])))
	aCj = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[29])))
	aCk = m.Env.PyDict_SetItem(m, aCi, aCj, nc)
	a = m.M
	if !(0 <= aCk) {
		bY = nc
		bZ = rF
		b0 = 12
		goto z
	}
	ID = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < ID {
		goto dH
	}
	IE = ID + -1
	*(*int32)(unsafe.Add(a, uint32(nc))) = IE
	if IE != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, nc)
	a = m.M
dH:
	rG = 0
	aCl = m.G1
	aCm = *(*int32)(unsafe.Add(a, uint32(aCl)+uint32(_consts[30])))
	nd = Fn4923(m, aCm, rG, rG, rG, rG)
	a = m.M
	if nd == 0 {
		s = e
		r = b
		t = 13
		goto b
	}
	IF = m.G1
	aCn = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[1])))
	aCo = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[30])))
	aCp = m.Env.PyDict_SetItem(m, aCn, aCo, nd)
	a = m.M
	if !(0 <= aCp) {
		bY = nd
		bZ = rG
		b0 = 13
		goto z
	}
	IG = *(*int32)(unsafe.Add(a, uint32(nd)))
	if 1073741823 < IG {
		goto dI
	}
	IH = IG + -1
	*(*int32)(unsafe.Add(a, uint32(nd))) = IH
	if IH != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, nd)
	a = m.M
dI:
	rH = 0
	aCq = m.G1
	aCr = *(*int32)(unsafe.Add(a, uint32(aCq)+uint32(_consts[31])))
	ne = Fn4923(m, aCr, rH, rH, rH, rH)
	a = m.M
	if ne == 0 {
		s = e
		r = b
		t = 14
		goto b
	}
	II = m.G1
	aCs = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[1])))
	aCt = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[31])))
	aCu = m.Env.PyDict_SetItem(m, aCs, aCt, ne)
	a = m.M
	if !(0 <= aCu) {
		bY = ne
		bZ = rH
		b0 = 14
		goto z
	}
	IJ = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < IJ {
		goto dJ
	}
	IK = IJ + -1
	*(*int32)(unsafe.Add(a, uint32(ne))) = IK
	if IK != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, ne)
	a = m.M
dJ:
	rI = m.G1
	aCv = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aCv
	aCw = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aCw
	bAP = *(*int64)(unsafe.Add(a, uint32(rI)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bAP
	aCx = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aCx
	A2 = 0
	aCy = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[20])))
	aP = Fn4923(m, aCy, b+48, 5, A2, A2)
	a = m.M
	if aP == 0 {
		s = e
		r = b
		t = 15
		goto b
	}
	rJ = m.G1
	IL = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[35])))
	IM = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[36])))
	IN = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[34])))
	IO = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[33])))
	cG = 15
	IP = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[32])))
	nf = Fn4924(m, aP, IP)
	a = m.M
	if nf == 0 {
		bV = aP
		bW = A2
		bX = cG
		goto y
	}
	IQ = 0
	aCz = m.G1
	aCA = *(*int32)(unsafe.Add(a, uint32(aCz)+uint32(_consts[1])))
	aCB = m.Env.PyDict_SetItem(m, aCA, IP, nf)
	a = m.M
	if aCB < IQ {
		w9 = aP
		xa = nf
		xb = IQ
		xc = cG
		goto Q
	}
	IR = *(*int32)(unsafe.Add(a, uint32(nf)))
	if 1073741823 < IR {
		goto dK
	}
	IS = IR + -1
	*(*int32)(unsafe.Add(a, uint32(nf))) = IS
	if IS != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, nf)
	a = m.M
dK:
	ng = Fn4924(m, aP, IO)
	a = m.M
	if ng == 0 {
		jB = aP
		jC = cG
		goto E
	}
	IT = 0
	aCC = m.G1
	aCD = *(*int32)(unsafe.Add(a, uint32(aCC)+uint32(_consts[1])))
	aCE = m.Env.PyDict_SetItem(m, aCD, IO, ng)
	a = m.M
	if aCE < IT {
		w9 = aP
		xa = ng
		xb = IT
		xc = cG
		goto Q
	}
	IU = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < IU {
		goto dL
	}
	IV = IU + -1
	*(*int32)(unsafe.Add(a, uint32(ng))) = IV
	if IV != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, ng)
	a = m.M
dL:
	nh = Fn4924(m, aP, IN)
	a = m.M
	if nh == 0 {
		jB = aP
		jC = cG
		goto E
	}
	IW = 0
	aCF = m.G1
	aCG = *(*int32)(unsafe.Add(a, uint32(aCF)+uint32(_consts[1])))
	aCH = m.Env.PyDict_SetItem(m, aCG, IN, nh)
	a = m.M
	if aCH < IW {
		w9 = aP
		xa = nh
		xb = IW
		xc = cG
		goto Q
	}
	IX = *(*int32)(unsafe.Add(a, uint32(nh)))
	if 1073741823 < IX {
		goto dM
	}
	IY = IX + -1
	*(*int32)(unsafe.Add(a, uint32(nh))) = IY
	if IY != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, nh)
	a = m.M
dM:
	ni = Fn4924(m, aP, IM)
	a = m.M
	if ni == 0 {
		jB = aP
		jC = cG
		goto E
	}
	IZ = 0
	aCI = m.G1
	aCJ = *(*int32)(unsafe.Add(a, uint32(aCI)+uint32(_consts[1])))
	aCK = m.Env.PyDict_SetItem(m, aCJ, IM, ni)
	a = m.M
	if aCK < IZ {
		w9 = aP
		xa = ni
		xb = IZ
		xc = cG
		goto Q
	}
	I0 = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < I0 {
		goto dN
	}
	I1 = I0 + -1
	*(*int32)(unsafe.Add(a, uint32(ni))) = I1
	if I1 != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, ni)
	a = m.M
dN:
	nj = Fn4924(m, aP, IL)
	a = m.M
	if nj == 0 {
		jB = aP
		jC = cG
		goto E
	}
	I2 = 0
	aCL = m.G1
	aCM = *(*int32)(unsafe.Add(a, uint32(aCL)+uint32(_consts[1])))
	aCN = m.Env.PyDict_SetItem(m, aCM, IL, nj)
	a = m.M
	if I2 <= aCN {
		goto qI
	}
	fS = 0
	z = e
	A = b
	y = aP
	B = fS
	C = fS
	D = nj
	E = fS
	F = fS
	G = I2
	H = fS
	I = cG
	J = fS
	K = fS
	L = fS
	goto d
y:
	q8 = 0
	aa = bV
	ab = q8
	ac = q8
	ad = q8
	ae = bW
	af = q8
	ag = q8
	ah = bX
	ai = q8
	goto f
ag:
	azC = 0
	z = e
	A = b
	y = Av
	B = Aw
	C = Ax
	D = Ay
	E = Az
	F = AA
	G = AB
	H = AC
	I = AD
	J = AE
	K = azC
	L = azC
	goto d
Q:
	q7 = 0
	Av = w9
	Aw = q7
	Ax = q7
	Ay = xa
	Az = q7
	AA = xb
	AB = q7
	AC = q7
	AD = xc
	AE = q7
	goto ag
E:
	bY = jB
	bZ = 0
	b0 = jC
	goto z
qI:
	I3 = *(*int32)(unsafe.Add(a, uint32(nj)))
	if 1073741823 < I3 {
		goto dO
	}
	I4 = I3 + -1
	*(*int32)(unsafe.Add(a, uint32(nj))) = I4
	if I4 != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, nj)
	a = m.M
dO:
	I5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < I5 {
		goto dP
	}
	I6 = I5 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = I6
	if I6 != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
dP:
	aCO = m.G1
	I7 = *(*int32)(unsafe.Add(a, uint32(aCO)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I7
	A3 = 0
	jE = Fn4923(m, I7, b+48, 1, A3, A3)
	a = m.M
	if jE == 0 {
		s = 1
		r = b
		t = 16
		goto b
	}
	aCP = m.G1
	I8 = *(*int32)(unsafe.Add(a, uint32(aCP)+uint32(_consts[37])))
	nk = Fn4924(m, jE, I8)
	a = m.M
	if nk == 0 {
		bV = jE
		bW = A3
		bX = 16
		goto y
	}
	I9 = 0
	aCQ = m.G1
	aCR = *(*int32)(unsafe.Add(a, uint32(aCQ)+uint32(_consts[1])))
	aCS = m.Env.PyDict_SetItem(m, aCR, I8, nk)
	a = m.M
	if !(I9 <= aCS) {
		fT = 0
		z = e
		A = b
		y = jE
		B = fT
		C = fT
		D = nk
		E = fT
		F = fT
		G = I9
		H = fT
		I = 16
		J = fT
		K = fT
		L = fT
		goto d
	}
	Ja = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741823 < Ja {
		goto dQ
	}
	Jb = Ja + -1
	*(*int32)(unsafe.Add(a, uint32(nk))) = Jb
	if Jb != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, nk)
	a = m.M
dQ:
	Jc = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < Jc {
		goto dR
	}
	Jd = Jc + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = Jd
	if Jd != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
dR:
	Je = m.G1
	aCT = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aCT
	A4 = 0
	aCU = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[39])))
	jF = Fn4923(m, aCU, b+48, 1, A4, A4)
	a = m.M
	if jF == 0 {
		s = 1
		r = b
		t = 17
		goto b
	}
	aCV = m.G1
	Jf = *(*int32)(unsafe.Add(a, uint32(aCV)+uint32(_consts[38])))
	nl = Fn4924(m, jF, Jf)
	a = m.M
	if nl == 0 {
		bV = jF
		bW = A4
		bX = 17
		goto y
	}
	Jg = 0
	aCW = m.G1
	aCX = *(*int32)(unsafe.Add(a, uint32(aCW)+uint32(_consts[1])))
	aCY = m.Env.PyDict_SetItem(m, aCX, Jf, nl)
	a = m.M
	if !(Jg <= aCY) {
		fU = 0
		z = e
		A = b
		y = jF
		B = fU
		C = fU
		D = nl
		E = fU
		F = fU
		G = Jg
		H = fU
		I = 17
		J = fU
		K = fU
		L = fU
		goto d
	}
	Jh = *(*int32)(unsafe.Add(a, uint32(nl)))
	if 1073741823 < Jh {
		goto dS
	}
	Ji = Jh + -1
	*(*int32)(unsafe.Add(a, uint32(nl))) = Ji
	if Ji != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, nl)
	a = m.M
dS:
	Jj = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < Jj {
		goto dT
	}
	Jk = Jj + -1
	*(*int32)(unsafe.Add(a, uint32(jF))) = Jk
	if Jk != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, jF)
	a = m.M
dT:
	Jl = m.G1
	aCZ = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aCZ
	A5 = 0
	aC0 = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[41])))
	jG = Fn4923(m, aC0, b+48, 1, A5, A5)
	a = m.M
	if jG == 0 {
		s = 1
		r = b
		t = 18
		goto b
	}
	aC1 = m.G1
	Jm = *(*int32)(unsafe.Add(a, uint32(aC1)+uint32(_consts[40])))
	nm = Fn4924(m, jG, Jm)
	a = m.M
	if nm == 0 {
		bV = jG
		bW = A5
		bX = 18
		goto y
	}
	Jn = 0
	aC2 = m.G1
	aC3 = *(*int32)(unsafe.Add(a, uint32(aC2)+uint32(_consts[1])))
	aC4 = m.Env.PyDict_SetItem(m, aC3, Jm, nm)
	a = m.M
	if !(Jn <= aC4) {
		fV = 0
		z = e
		A = b
		y = jG
		B = fV
		C = fV
		D = nm
		E = fV
		F = fV
		G = Jn
		H = fV
		I = 18
		J = fV
		K = fV
		L = fV
		goto d
	}
	Jo = *(*int32)(unsafe.Add(a, uint32(nm)))
	if 1073741823 < Jo {
		goto dU
	}
	Jp = Jo + -1
	*(*int32)(unsafe.Add(a, uint32(nm))) = Jp
	if Jp != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, nm)
	a = m.M
dU:
	Jq = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < Jq {
		goto dV
	}
	Jr = Jq + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = Jr
	if Jr != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, jG)
	a = m.M
dV:
	Js = m.G1
	aC5 = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC5
	A6 = 0
	aC6 = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[43])))
	jH = Fn4923(m, aC6, b+48, 1, A6, A6)
	a = m.M
	if jH == 0 {
		s = 1
		r = b
		t = 19
		goto b
	}
	aC7 = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(aC7)+uint32(_consts[42])))
	nn = Fn4924(m, jH, Jt)
	a = m.M
	if nn == 0 {
		bV = jH
		bW = A6
		bX = 19
		goto y
	}
	Ju = 0
	aC8 = m.G1
	aC9 = *(*int32)(unsafe.Add(a, uint32(aC8)+uint32(_consts[1])))
	aDa = m.Env.PyDict_SetItem(m, aC9, Jt, nn)
	a = m.M
	if !(Ju <= aDa) {
		fW = 0
		z = e
		A = b
		y = jH
		B = fW
		C = fW
		D = nn
		E = fW
		F = fW
		G = Ju
		H = fW
		I = 19
		J = fW
		K = fW
		L = fW
		goto d
	}
	Jv = *(*int32)(unsafe.Add(a, uint32(nn)))
	if 1073741823 < Jv {
		goto dW
	}
	Jw = Jv + -1
	*(*int32)(unsafe.Add(a, uint32(nn))) = Jw
	if Jw != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, nn)
	a = m.M
dW:
	Jx = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < Jx {
		goto dX
	}
	Jy = Jx + -1
	*(*int32)(unsafe.Add(a, uint32(jH))) = Jy
	if Jy != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, jH)
	a = m.M
dX:
	Jz = m.G1
	aDb = *(*int32)(unsafe.Add(a, uint32(Jz)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aDb
	A7 = 0
	aDc = *(*int32)(unsafe.Add(a, uint32(Jz)+uint32(_consts[45])))
	jI = Fn4923(m, aDc, b+48, 1, A7, A7)
	a = m.M
	if jI == 0 {
		s = 1
		r = b
		t = 20
		goto b
	}
	aDd = m.G1
	JA = *(*int32)(unsafe.Add(a, uint32(aDd)+uint32(_consts[44])))
	no = Fn4924(m, jI, JA)
	a = m.M
	if no == 0 {
		bV = jI
		bW = A7
		bX = 20
		goto y
	}
	JB = 0
	aDe = m.G1
	aDf = *(*int32)(unsafe.Add(a, uint32(aDe)+uint32(_consts[1])))
	aDg = m.Env.PyDict_SetItem(m, aDf, JA, no)
	a = m.M
	if !(JB <= aDg) {
		fX = 0
		z = e
		A = b
		y = jI
		B = fX
		C = fX
		D = no
		E = fX
		F = fX
		G = JB
		H = fX
		I = 20
		J = fX
		K = fX
		L = fX
		goto d
	}
	JC = *(*int32)(unsafe.Add(a, uint32(no)))
	if 1073741823 < JC {
		goto dY
	}
	JD = JC + -1
	*(*int32)(unsafe.Add(a, uint32(no))) = JD
	if JD != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, no)
	a = m.M
dY:
	JE = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < JE {
		goto dZ
	}
	JF = JE + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = JF
	if JF != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
dZ:
	A8 = m.G1
	aDh = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aDh
	aDi = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aDi
	A9 = 0
	aDj = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[25])))
	cH = Fn4923(m, aDj, b+48, 2, A9, A9)
	a = m.M
	if cH == 0 {
		s = 1
		r = b
		t = 21
		goto b
	}
	JG = m.G1
	JH = *(*int32)(unsafe.Add(a, uint32(JG)+uint32(_consts[47])))
	ys = 21
	JI = *(*int32)(unsafe.Add(a, uint32(JG)+uint32(_consts[46])))
	np = Fn4924(m, cH, JI)
	a = m.M
	if np == 0 {
		bV = cH
		bW = A9
		bX = ys
		goto y
	}
	JJ = 0
	aDk = m.G1
	aDl = *(*int32)(unsafe.Add(a, uint32(aDk)+uint32(_consts[1])))
	aDm = m.Env.PyDict_SetItem(m, aDl, JI, np)
	a = m.M
	if aDm < JJ {
		w9 = cH
		xa = np
		xb = JJ
		xc = ys
		goto Q
	}
	JK = *(*int32)(unsafe.Add(a, uint32(np)))
	if 1073741823 < JK {
		goto d0
	}
	JL = JK + -1
	*(*int32)(unsafe.Add(a, uint32(np))) = JL
	if JL != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, np)
	a = m.M
d0:
	nq = Fn4924(m, cH, JH)
	a = m.M
	if nq == 0 {
		jB = cH
		jC = ys
		goto E
	}
	JM = 0
	aDn = m.G1
	aDo = *(*int32)(unsafe.Add(a, uint32(aDn)+uint32(_consts[1])))
	aDp = m.Env.PyDict_SetItem(m, aDo, JH, nq)
	a = m.M
	if !(JM <= aDp) {
		fY = 0
		z = e
		A = b
		y = cH
		B = fY
		C = fY
		D = nq
		E = fY
		F = fY
		G = JM
		H = fY
		I = ys
		J = fY
		K = fY
		L = fY
		goto d
	}
	JN = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < JN {
		goto d1
	}
	JO = JN + -1
	*(*int32)(unsafe.Add(a, uint32(nq))) = JO
	if JO != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, nq)
	a = m.M
d1:
	JP = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < JP {
		goto d2
	}
	JQ = JP + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = JQ
	if JQ != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
d2:
	yt = m.G1
	bAQ = *(*int64)(unsafe.Add(a, uint32(yt)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bAQ
	bAR = *(*int64)(unsafe.Add(a, uint32(yt)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bAR
	bAS = *(*int64)(unsafe.Add(a, uint32(yt)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bAS
	aDq = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[51])))
	JR = 0
	nr = Fn4923(m, aDq, b+48, 6, JR, JR)
	a = m.M
	if nr == 0 {
		s = 1
		r = b
		t = 22
		goto b
	}
	Ba = m.G1
	bAT = *(*int64)(unsafe.Add(a, uint32(Ba)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bAT
	bAU = *(*int64)(unsafe.Add(a, uint32(Ba)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bAU
	bAV = *(*int64)(unsafe.Add(a, uint32(Ba)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bAV
	Bb = 0
qJ:
	JS = *(*int32)(unsafe.Add(a, uint32(b+48+Bb)))
	ns = Fn4924(m, nr, JS)
	a = m.M
	if ns == 0 {
		goto d3
	}
	aDr = m.G1
	aDs = *(*int32)(unsafe.Add(a, uint32(aDr)+uint32(_consts[1])))
	aDt = m.Env.PyDict_SetItem(m, aDs, JS, ns)
	a = m.M
	if aDt < 0 {
		goto d3
	}
	JT = *(*int32)(unsafe.Add(a, uint32(ns)))
	if 1073741823 < JT {
		goto d4
	}
	JU = JT + -1
	*(*int32)(unsafe.Add(a, uint32(ns))) = JU
	if JU != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, ns)
	a = m.M
d4:
	JV = Bb + 4
	if JV != 24 {
		Bb = JV
		goto qJ
	}
	JW = *(*int32)(unsafe.Add(a, uint32(nr)))
	if 1073741823 < JW {
		goto d5
	}
	JX = JW + -1
	*(*int32)(unsafe.Add(a, uint32(nr))) = JX
	if JX != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, nr)
	a = m.M
d5:
	JY = m.G1
	aDu = *(*int32)(unsafe.Add(a, uint32(JY)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aDu
	Bc = 0
	aDv = *(*int32)(unsafe.Add(a, uint32(JY)+uint32(_consts[53])))
	jJ = Fn4923(m, aDv, b+48, 1, Bc, Bc)
	a = m.M
	if jJ != 0 {
		goto qK
	}
	s = 1
	r = b
	t = 23
	goto b
d6:
	G4 = 0
	Av = azv
	Aw = azw
	Ax = azx
	Ay = azy
	Az = azz
	AA = G4
	AB = G4
	AC = azA
	AD = azB
	AE = G4
	goto ag
K:
	GZ = 0
	azv = q3
	azw = q4
	azx = GZ
	azy = q5
	azz = GZ
	azA = GZ
	azB = q6
	goto d6
qK:
	aDw = m.G1
	JZ = *(*int32)(unsafe.Add(a, uint32(aDw)+uint32(_consts[52])))
	nt = Fn4924(m, jJ, JZ)
	a = m.M
	if nt != 0 {
		goto qL
	}
	bV = jJ
	bW = Bc
	bX = 23
	goto y
d3:
	q3 = nr
	q4 = 0
	q5 = ns
	q6 = 22
	goto K
qL:
	J0 = 0
	aDx = m.G1
	aDy = *(*int32)(unsafe.Add(a, uint32(aDx)+uint32(_consts[1])))
	aDz = m.Env.PyDict_SetItem(m, aDy, JZ, nt)
	a = m.M
	if !(J0 <= aDz) {
		fZ = 0
		z = e
		A = b
		y = jJ
		B = fZ
		C = fZ
		D = nt
		E = fZ
		F = fZ
		G = J0
		H = fZ
		I = 23
		J = fZ
		K = fZ
		L = fZ
		goto d
	}
	J1 = *(*int32)(unsafe.Add(a, uint32(nt)))
	if 1073741823 < J1 {
		goto d7
	}
	J2 = J1 + -1
	*(*int32)(unsafe.Add(a, uint32(nt))) = J2
	if J2 != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, nt)
	a = m.M
d7:
	J3 = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < J3 {
		goto d8
	}
	J4 = J3 + -1
	*(*int32)(unsafe.Add(a, uint32(jJ))) = J4
	if J4 != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, jJ)
	a = m.M
d8:
	J5 = m.G1
	aDA = *(*int32)(unsafe.Add(a, uint32(J5)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aDA
	Bd = 0
	aDB = *(*int32)(unsafe.Add(a, uint32(J5)+uint32(_consts[55])))
	jK = Fn4923(m, aDB, b+48, 1, Bd, Bd)
	a = m.M
	if jK == 0 {
		s = 1
		r = b
		t = 24
		goto b
	}
	aDC = m.G1
	J6 = *(*int32)(unsafe.Add(a, uint32(aDC)+uint32(_consts[54])))
	nu = Fn4924(m, jK, J6)
	a = m.M
	if nu == 0 {
		bV = jK
		bW = Bd
		bX = 24
		goto y
	}
	J7 = 0
	aDD = m.G1
	aDE = *(*int32)(unsafe.Add(a, uint32(aDD)+uint32(_consts[1])))
	aDF = m.Env.PyDict_SetItem(m, aDE, J6, nu)
	a = m.M
	if !(J7 <= aDF) {
		f0 = 0
		z = e
		A = b
		y = jK
		B = f0
		C = f0
		D = nu
		E = f0
		F = f0
		G = J7
		H = f0
		I = 24
		J = f0
		K = f0
		L = f0
		goto d
	}
	J8 = *(*int32)(unsafe.Add(a, uint32(nu)))
	if 1073741823 < J8 {
		goto d9
	}
	J9 = J8 + -1
	*(*int32)(unsafe.Add(a, uint32(nu))) = J9
	if J9 != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, nu)
	a = m.M
d9:
	Ka = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < Ka {
		goto ea
	}
	Kb = Ka + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = Kb
	if Kb != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
ea:
	jL = m.G1
	aDG = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aDG
	aDH = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aDH
	aDI = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aDI
	aDJ = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aDJ
	aDK = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aDK
	aDL = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aDL
	aDM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[62])))
	Kc = 0
	nv = Fn4923(m, aDM, b+48, 6, Kc, Kc)
	a = m.M
	if nv == 0 {
		s = 1
		r = b
		t = 25
		goto b
	}
	nw = m.G1
	aDN = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aDN
	aDO = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aDO
	aDP = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aDP
	aDQ = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aDQ
	aDR = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aDR
	aDS = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aDS
	Be = 0
qM:
	Kd = *(*int32)(unsafe.Add(a, uint32(b+48+Be)))
	nx = Fn4924(m, nv, Kd)
	a = m.M
	if nx == 0 {
		goto eb
	}
	aDT = m.G1
	aDU = *(*int32)(unsafe.Add(a, uint32(aDT)+uint32(_consts[1])))
	aDV = m.Env.PyDict_SetItem(m, aDU, Kd, nx)
	a = m.M
	if aDV < 0 {
		goto eb
	}
	Ke = *(*int32)(unsafe.Add(a, uint32(nx)))
	if 1073741823 < Ke {
		goto ec
	}
	Kf = Ke + -1
	*(*int32)(unsafe.Add(a, uint32(nx))) = Kf
	if Kf != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, nx)
	a = m.M
ec:
	Kg = Be + 4
	if Kg != 24 {
		Be = Kg
		goto qM
	}
	Kh = *(*int32)(unsafe.Add(a, uint32(nv)))
	if 1073741823 < Kh {
		goto ed
	}
	Ki = Kh + -1
	*(*int32)(unsafe.Add(a, uint32(nv))) = Ki
	if Ki != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, nv)
	a = m.M
ed:
	cI = m.G1
	aDW = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aDW
	aDX = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aDX
	aDY = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aDY
	aDZ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aDZ
	aD0 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD0
	aD1 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD1
	aD2 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD2
	aD3 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD3
	aD4 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD4
	aD5 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[30])))
	Kj = 0
	ny = Fn4923(m, aD5, b+48, 9, Kj, Kj)
	a = m.M
	if ny != 0 {
		goto qN
	}
	s = 1
	r = b
	t = 26
	goto b
ah:
	Av = Am
	Aw = An
	Ax = Ao
	Ay = Ap
	Az = Aq
	AA = Ar
	AB = As
	AC = At
	AD = Au
	AE = 0
	goto ag
n:
	w8 = 0
	Am = aL
	An = w8
	Ao = w8
	Ap = aM
	Aq = w8
	Ar = w8
	As = aN
	At = w8
	Au = aO
	goto ah
l:
	azu = 0
	azD = ay
	azE = azu
	azF = azu
	azG = az
	goto qE
k:
	GY = 0
	azH = aw
	azI = GY
	azJ = GY
	azK = GY
	azL = ax
	goto qF
ai:
	GX = 0
	azM = Aj
	azN = GX
	azO = Ak
	azP = GX
	azQ = GX
	azR = Al
	goto qG
A:
	Aj = dC
	Ak = 0
	Al = dD
	goto ai
ee:
	Qb = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < Qb {
		goto ef
	}
	Qc = Qb + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = Qc
	if Qc != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ef:
	if Qa == 0 {
		goto aj
	}
	yN = m.G1
	aJ0 = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ0
	aJ1 = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ1
	aJ2 = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[74])))
	Qd = 2
	aJ3 = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[75])))
	cX = Fn4923(m, aJ2, b+48, Qd, aJ3, Qd)
	a = m.M
	if cX != 0 {
		goto qO
	}
	s = 1
	r = b
	t = 121
	goto b
eg:
	q3 = oo
	q4 = 0
	q5 = op
	q6 = 88
	goto K
eh:
	q3 = oe
	q4 = 0
	q5 = og
	q6 = 80
	goto K
ei:
	q3 = nD
	q4 = 0
	q5 = nE
	q6 = 41
	goto K
ej:
	q3 = ny
	q4 = 0
	q5 = nz
	q6 = 26
	goto K
eb:
	q3 = nv
	q4 = 0
	q5 = nx
	q6 = 25
	goto K
qN:
	dF = m.G1
	aD6 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD6
	aD7 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD7
	aD8 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD8
	aD9 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD9
	aEa = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aEa
	aEb = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aEb
	aEc = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aEc
	aEd = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aEd
	aEe = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aEe
	Bf = 0
qP:
	Kk = *(*int32)(unsafe.Add(a, uint32(b+48+Bf)))
	nz = Fn4924(m, ny, Kk)
	a = m.M
	if nz == 0 {
		goto ej
	}
	aEf = m.G1
	aEg = *(*int32)(unsafe.Add(a, uint32(aEf)+uint32(_consts[1])))
	aEh = m.Env.PyDict_SetItem(m, aEg, Kk, nz)
	a = m.M
	if aEh < 0 {
		goto ej
	}
	Kl = *(*int32)(unsafe.Add(a, uint32(nz)))
	if 1073741823 < Kl {
		goto ek
	}
	Km = Kl + -1
	*(*int32)(unsafe.Add(a, uint32(nz))) = Km
	if Km != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, nz)
	a = m.M
ek:
	Kn = Bf + 4
	if Kn != 36 {
		Bf = Kn
		goto qP
	}
	Ko = *(*int32)(unsafe.Add(a, uint32(ny)))
	if 1073741823 < Ko {
		goto el
	}
	Kp = Ko + -1
	*(*int32)(unsafe.Add(a, uint32(ny))) = Kp
	if Kp != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, ny)
	a = m.M
el:
	Kq = m.G1
	aEi = *(*int32)(unsafe.Add(a, uint32(Kq)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aEi
	Bg = 0
	aEj = *(*int32)(unsafe.Add(a, uint32(Kq)+uint32(_consts[77])))
	jM = Fn4923(m, aEj, b+48, 1, Bg, Bg)
	a = m.M
	if jM == 0 {
		s = 1
		r = b
		t = 37
		goto b
	}
	aEk = m.G1
	Kr = *(*int32)(unsafe.Add(a, uint32(aEk)+uint32(_consts[76])))
	nA = Fn4924(m, jM, Kr)
	a = m.M
	if nA == 0 {
		bV = jM
		bW = Bg
		bX = 37
		goto y
	}
	Ks = 0
	aEl = m.G1
	aEm = *(*int32)(unsafe.Add(a, uint32(aEl)+uint32(_consts[1])))
	aEn = m.Env.PyDict_SetItem(m, aEm, Kr, nA)
	a = m.M
	if !(Ks <= aEn) {
		f1 = 0
		z = e
		A = b
		y = jM
		B = f1
		C = f1
		D = nA
		E = f1
		F = f1
		G = Ks
		H = f1
		I = 37
		J = f1
		K = f1
		L = f1
		goto d
	}
	Kt = *(*int32)(unsafe.Add(a, uint32(nA)))
	if 1073741823 < Kt {
		goto em
	}
	Ku = Kt + -1
	*(*int32)(unsafe.Add(a, uint32(nA))) = Ku
	if Ku != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, nA)
	a = m.M
em:
	Kv = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < Kv {
		goto en
	}
	Kw = Kv + -1
	*(*int32)(unsafe.Add(a, uint32(jM))) = Kw
	if Kw != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, jM)
	a = m.M
en:
	Kx = m.G1
	aEo = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aEo
	Bh = 0
	aEp = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[79])))
	jN = Fn4923(m, aEp, b+48, 1, Bh, Bh)
	a = m.M
	if jN == 0 {
		s = 1
		r = b
		t = 38
		goto b
	}
	aEq = m.G1
	Ky = *(*int32)(unsafe.Add(a, uint32(aEq)+uint32(_consts[78])))
	nB = Fn4924(m, jN, Ky)
	a = m.M
	if nB == 0 {
		bV = jN
		bW = Bh
		bX = 38
		goto y
	}
	Kz = 0
	aEr = m.G1
	aEs = *(*int32)(unsafe.Add(a, uint32(aEr)+uint32(_consts[1])))
	aEt = m.Env.PyDict_SetItem(m, aEs, Ky, nB)
	a = m.M
	if !(Kz <= aEt) {
		f2 = 0
		z = e
		A = b
		y = jN
		B = f2
		C = f2
		D = nB
		E = f2
		F = f2
		G = Kz
		H = f2
		I = 38
		J = f2
		K = f2
		L = f2
		goto d
	}
	KA = *(*int32)(unsafe.Add(a, uint32(nB)))
	if 1073741823 < KA {
		goto eo
	}
	KB = KA + -1
	*(*int32)(unsafe.Add(a, uint32(nB))) = KB
	if KB != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, nB)
	a = m.M
eo:
	KC = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < KC {
		goto ep
	}
	KD = KC + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = KD
	if KD != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
ep:
	rK = 0
	aEu = m.G1
	aEv = *(*int32)(unsafe.Add(a, uint32(aEu)+uint32(_consts[80])))
	nC = Fn4923(m, aEv, rK, rK, rK, rK)
	a = m.M
	if nC == 0 {
		s = 1
		r = b
		t = 40
		goto b
	}
	KE = m.G1
	aEw = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[1])))
	aEx = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[80])))
	aEy = m.Env.PyDict_SetItem(m, aEw, aEx, nC)
	a = m.M
	if !(0 <= aEy) {
		bY = nC
		bZ = rK
		b0 = 40
		goto z
	}
	KF = *(*int32)(unsafe.Add(a, uint32(nC)))
	if 1073741823 < KF {
		goto eq
	}
	KG = KF + -1
	*(*int32)(unsafe.Add(a, uint32(nC))) = KG
	if KG != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, nC)
	a = m.M
eq:
	dG = m.G1
	aEz = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aEz
	aEA = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aEA
	aEB = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aEB
	aEC = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aEC
	bAW = *(*int64)(unsafe.Add(a, uint32(dG)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bAW
	aED = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aED
	aEE = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aEE
	aEF = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aEF
	aEG = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[89])))
	KH = 0
	nD = Fn4923(m, aEG, b+48, 9, KH, KH)
	a = m.M
	if nD == 0 {
		s = 1
		r = b
		t = 41
		goto b
	}
	f3 = m.G1
	aEH = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aEH
	aEI = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aEI
	aEJ = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aEJ
	aEK = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aEK
	bAX = *(*int64)(unsafe.Add(a, uint32(f3)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bAX
	aEL = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aEL
	aEM = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aEM
	aEN = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aEN
	Bi = 0
qQ:
	KI = *(*int32)(unsafe.Add(a, uint32(b+48+Bi)))
	nE = Fn4924(m, nD, KI)
	a = m.M
	if nE == 0 {
		goto ei
	}
	aEO = m.G1
	aEP = *(*int32)(unsafe.Add(a, uint32(aEO)+uint32(_consts[1])))
	aEQ = m.Env.PyDict_SetItem(m, aEP, KI, nE)
	a = m.M
	if aEQ < 0 {
		goto ei
	}
	KJ = *(*int32)(unsafe.Add(a, uint32(nE)))
	if 1073741823 < KJ {
		goto er
	}
	KK = KJ + -1
	*(*int32)(unsafe.Add(a, uint32(nE))) = KK
	if KK != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, nE)
	a = m.M
er:
	KL = Bi + 4
	if KL != 36 {
		Bi = KL
		goto qQ
	}
	KM = *(*int32)(unsafe.Add(a, uint32(nD)))
	if 1073741823 < KM {
		goto es
	}
	KN = KM + -1
	*(*int32)(unsafe.Add(a, uint32(nD))) = KN
	if KN != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, nD)
	a = m.M
es:
	rL = m.G1
	aER = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aER
	aES = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aES
	aET = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aET
	aEU = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aEU
	Bj = 0
	aEV = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[80])))
	bh = Fn4923(m, aEV, b+48, 4, Bj, Bj)
	a = m.M
	if bh == 0 {
		s = 1
		r = b
		t = 52
		goto b
	}
	yu = m.G1
	KO = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[93])))
	KP = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[92])))
	KQ = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[91])))
	f4 = 52
	KR = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[90])))
	nF = Fn4924(m, bh, KR)
	a = m.M
	if nF == 0 {
		bV = bh
		bW = Bj
		bX = f4
		goto y
	}
	KS = 0
	aEW = m.G1
	aEX = *(*int32)(unsafe.Add(a, uint32(aEW)+uint32(_consts[1])))
	aEY = m.Env.PyDict_SetItem(m, aEX, KR, nF)
	a = m.M
	if aEY < KS {
		aL = bh
		aM = nF
		aN = KS
		aO = f4
		goto n
	}
	KT = *(*int32)(unsafe.Add(a, uint32(nF)))
	if 1073741823 < KT {
		goto et
	}
	KU = KT + -1
	*(*int32)(unsafe.Add(a, uint32(nF))) = KU
	if KU != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, nF)
	a = m.M
et:
	nG = Fn4924(m, bh, KQ)
	a = m.M
	if nG == 0 {
		jB = bh
		jC = f4
		goto E
	}
	KV = 0
	aEZ = m.G1
	aE0 = *(*int32)(unsafe.Add(a, uint32(aEZ)+uint32(_consts[1])))
	aE1 = m.Env.PyDict_SetItem(m, aE0, KQ, nG)
	a = m.M
	if aE1 < KV {
		aL = bh
		aM = nG
		aN = KV
		aO = f4
		goto n
	}
	KW = *(*int32)(unsafe.Add(a, uint32(nG)))
	if 1073741823 < KW {
		goto eu
	}
	KX = KW + -1
	*(*int32)(unsafe.Add(a, uint32(nG))) = KX
	if KX != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, nG)
	a = m.M
eu:
	nH = Fn4924(m, bh, KP)
	a = m.M
	if nH == 0 {
		jB = bh
		jC = f4
		goto E
	}
	KY = 0
	aE2 = m.G1
	aE3 = *(*int32)(unsafe.Add(a, uint32(aE2)+uint32(_consts[1])))
	aE4 = m.Env.PyDict_SetItem(m, aE3, KP, nH)
	a = m.M
	if aE4 < KY {
		aL = bh
		aM = nH
		aN = KY
		aO = f4
		goto n
	}
	KZ = *(*int32)(unsafe.Add(a, uint32(nH)))
	if 1073741823 < KZ {
		goto ev
	}
	K0 = KZ + -1
	*(*int32)(unsafe.Add(a, uint32(nH))) = K0
	if K0 != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, nH)
	a = m.M
ev:
	nI = Fn4924(m, bh, KO)
	a = m.M
	if nI == 0 {
		jB = bh
		jC = f4
		goto E
	}
	K1 = 0
	aE5 = m.G1
	aE6 = *(*int32)(unsafe.Add(a, uint32(aE5)+uint32(_consts[1])))
	aE7 = m.Env.PyDict_SetItem(m, aE6, KO, nI)
	a = m.M
	if !(K1 <= aE7) {
		f5 = 0
		z = e
		A = b
		y = bh
		B = f5
		C = f5
		D = nI
		E = f5
		F = f5
		G = K1
		H = f5
		I = f4
		J = f5
		K = f5
		L = f5
		goto d
	}
	K2 = *(*int32)(unsafe.Add(a, uint32(nI)))
	if 1073741823 < K2 {
		goto ew
	}
	K3 = K2 + -1
	*(*int32)(unsafe.Add(a, uint32(nI))) = K3
	if K3 != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, nI)
	a = m.M
ew:
	K4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < K4 {
		goto ex
	}
	K5 = K4 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = K5
	if K5 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ex:
	K6 = m.G1
	aE8 = *(*int32)(unsafe.Add(a, uint32(K6)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE8
	Bk = 0
	aE9 = *(*int32)(unsafe.Add(a, uint32(K6)+uint32(_consts[95])))
	jO = Fn4923(m, aE9, b+48, 1, Bk, Bk)
	a = m.M
	if jO == 0 {
		s = 1
		r = b
		t = 58
		goto b
	}
	aFa = m.G1
	K7 = *(*int32)(unsafe.Add(a, uint32(aFa)+uint32(_consts[94])))
	nJ = Fn4924(m, jO, K7)
	a = m.M
	if nJ != 0 {
		goto qR
	}
	Lg = jO
	Lh = Bk
	Li = 58
qS:
	nM = 0
	aa = Lg
	ab = nM
	ac = nM
	ad = nM
	ae = nM
	af = Lh
	ag = nM
	ah = Li
	ai = nM
	goto f
qT:
	Lj = 0
	aFi = m.G1
	aFj = *(*int32)(unsafe.Add(a, uint32(aFi)+uint32(_consts[1])))
	aFk = m.Env.PyDict_SetItem(m, aFj, Lf, nL)
	a = m.M
	if aFk < Lj {
		aL = by
		aM = nL
		aN = Lj
		aO = nK
		goto n
	}
	Lk = *(*int32)(unsafe.Add(a, uint32(nL)))
	if 1073741823 < Lk {
		goto ey
	}
	Ll = Lk + -1
	*(*int32)(unsafe.Add(a, uint32(nL))) = Ll
	if Ll != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, nL)
	a = m.M
ey:
	nN = Fn4924(m, by, Le)
	a = m.M
	if nN == 0 {
		ay = by
		az = nK
		goto l
	}
	Lm = 0
	aFl = m.G1
	aFm = *(*int32)(unsafe.Add(a, uint32(aFl)+uint32(_consts[1])))
	aFn = m.Env.PyDict_SetItem(m, aFm, Le, nN)
	a = m.M
	if aFn < Lm {
		aL = by
		aM = nN
		aN = Lm
		aO = nK
		goto n
	}
	Ln = *(*int32)(unsafe.Add(a, uint32(nN)))
	if 1073741823 < Ln {
		goto ez
	}
	Lo = Ln + -1
	*(*int32)(unsafe.Add(a, uint32(nN))) = Lo
	if Lo != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, nN)
	a = m.M
ez:
	nO = Fn4924(m, by, Ld)
	a = m.M
	if nO == 0 {
		ay = by
		az = nK
		goto l
	}
	Lp = 0
	aFo = m.G1
	aFp = *(*int32)(unsafe.Add(a, uint32(aFo)+uint32(_consts[1])))
	aFq = m.Env.PyDict_SetItem(m, aFp, Ld, nO)
	a = m.M
	if Lp <= aFq {
		goto qU
	}
	f7 = 0
	z = e
	A = b
	y = by
	B = f7
	C = f7
	D = nO
	E = f7
	F = f7
	G = Lp
	H = f7
	I = nK
	J = f7
	K = f7
	L = f7
	goto d
qR:
	K8 = 0
	aFb = m.G1
	aFc = *(*int32)(unsafe.Add(a, uint32(aFb)+uint32(_consts[1])))
	aFd = m.Env.PyDict_SetItem(m, aFc, K7, nJ)
	a = m.M
	if !(K8 <= aFd) {
		f6 = 0
		z = e
		A = b
		y = jO
		B = f6
		C = f6
		D = nJ
		E = f6
		F = f6
		G = K8
		H = f6
		I = 58
		J = f6
		K = f6
		L = f6
		goto d
	}
	K9 = *(*int32)(unsafe.Add(a, uint32(nJ)))
	if 1073741823 < K9 {
		goto eA
	}
	La = K9 + -1
	*(*int32)(unsafe.Add(a, uint32(nJ))) = La
	if La != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, nJ)
	a = m.M
eA:
	Lb = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < Lb {
		goto eB
	}
	Lc = Lb + -1
	*(*int32)(unsafe.Add(a, uint32(jO))) = Lc
	if Lc != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
eB:
	yv = m.G1
	aFe = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aFe
	aFf = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aFf
	aFg = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aFg
	Bl = 0
	aFh = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[99])))
	by = Fn4923(m, aFh, b+48, 3, Bl, Bl)
	a = m.M
	if by == 0 {
		s = 1
		r = b
		t = 59
		goto b
	}
	Bm = m.G1
	Ld = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[98])))
	Le = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[97])))
	nK = 59
	Lf = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[96])))
	nL = Fn4924(m, by, Lf)
	a = m.M
	if nL != 0 {
		goto qT
	}
	Lg = by
	Lh = Bl
	Li = nK
	goto qS
qU:
	Lq = *(*int32)(unsafe.Add(a, uint32(nO)))
	if 1073741823 < Lq {
		goto eC
	}
	Lr = Lq + -1
	*(*int32)(unsafe.Add(a, uint32(nO))) = Lr
	if Lr != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, nO)
	a = m.M
eC:
	Ls = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < Ls {
		goto eD
	}
	Lt = Ls + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = Lt
	if Lt != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
eD:
	Bn = m.G1
	bAY = *(*int64)(unsafe.Add(a, uint32(Bn)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bAY
	aFr = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[101])))
	Lu = 2
	aFs = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[102])))
	cJ = Fn4923(m, aFr, b+48, Lu, aFs, Lu)
	a = m.M
	if cJ == 0 {
		s = 1
		r = b
		t = 61
		goto b
	}
	Lv = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[103])))
	yw = 61
	Lx = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[100])))
	nP = Fn4924(m, cJ, Lx)
	a = m.M
	if nP == 0 {
		ay = cJ
		az = yw
		goto l
	}
	Ly = 0
	aFt = m.G1
	aFu = *(*int32)(unsafe.Add(a, uint32(aFt)+uint32(_consts[1])))
	aFv = m.Env.PyDict_SetItem(m, aFu, Lx, nP)
	a = m.M
	if aFv < Ly {
		aL = cJ
		aM = nP
		aN = Ly
		aO = yw
		goto n
	}
	Lz = *(*int32)(unsafe.Add(a, uint32(nP)))
	if 1073741823 < Lz {
		goto eE
	}
	LA = Lz + -1
	*(*int32)(unsafe.Add(a, uint32(nP))) = LA
	if LA != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, nP)
	a = m.M
eE:
	nQ = Fn4924(m, cJ, Lw)
	a = m.M
	if nQ == 0 {
		ay = cJ
		az = yw
		goto l
	}
	LB = 0
	aFw = m.G1
	aFx = *(*int32)(unsafe.Add(a, uint32(aFw)+uint32(_consts[1])))
	aFy = m.Env.PyDict_SetItem(m, aFx, Lw, nQ)
	a = m.M
	if !(LB <= aFy) {
		f8 = 0
		z = e
		A = b
		y = cJ
		B = f8
		C = f8
		D = nQ
		E = f8
		F = f8
		G = LB
		H = f8
		I = yw
		J = f8
		K = f8
		L = f8
		goto d
	}
	LC = *(*int32)(unsafe.Add(a, uint32(nQ)))
	if 1073741823 < LC {
		goto eF
	}
	LD = LC + -1
	*(*int32)(unsafe.Add(a, uint32(nQ))) = LD
	if LD != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, nQ)
	a = m.M
eF:
	LE = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < LE {
		goto eG
	}
	LF = LE + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = LF
	if LF != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
eG:
	yx = m.G1
	aFz = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aFz
	aFA = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aFA
	aFB = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[106])))
	LG = 2
	aFC = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[107])))
	cK = Fn4923(m, aFB, b+48, LG, aFC, LG)
	a = m.M
	if cK == 0 {
		s = 1
		r = b
		t = 62
		goto b
	}
	LH = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(LH)+uint32(_consts[105])))
	yy = 62
	LJ = *(*int32)(unsafe.Add(a, uint32(LH)+uint32(_consts[104])))
	nR = Fn4924(m, cK, LJ)
	a = m.M
	if nR == 0 {
		ay = cK
		az = yy
		goto l
	}
	LK = 0
	aFD = m.G1
	aFE = *(*int32)(unsafe.Add(a, uint32(aFD)+uint32(_consts[1])))
	aFF = m.Env.PyDict_SetItem(m, aFE, LJ, nR)
	a = m.M
	if aFF < LK {
		aL = cK
		aM = nR
		aN = LK
		aO = yy
		goto n
	}
	LL = *(*int32)(unsafe.Add(a, uint32(nR)))
	if 1073741823 < LL {
		goto eH
	}
	LM = LL + -1
	*(*int32)(unsafe.Add(a, uint32(nR))) = LM
	if LM != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, nR)
	a = m.M
eH:
	nS = Fn4924(m, cK, LI)
	a = m.M
	if nS == 0 {
		ay = cK
		az = yy
		goto l
	}
	LN = 0
	aFG = m.G1
	aFH = *(*int32)(unsafe.Add(a, uint32(aFG)+uint32(_consts[1])))
	aFI = m.Env.PyDict_SetItem(m, aFH, LI, nS)
	a = m.M
	if !(LN <= aFI) {
		f9 = 0
		z = e
		A = b
		y = cK
		B = f9
		C = f9
		D = nS
		E = f9
		F = f9
		G = LN
		H = f9
		I = yy
		J = f9
		K = f9
		L = f9
		goto d
	}
	LO = *(*int32)(unsafe.Add(a, uint32(nS)))
	if 1073741823 < LO {
		goto eI
	}
	LP = LO + -1
	*(*int32)(unsafe.Add(a, uint32(nS))) = LP
	if LP != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, nS)
	a = m.M
eI:
	LQ = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < LQ {
		goto eJ
	}
	LR = LQ + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = LR
	if LR != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
eJ:
	rM = m.G1
	aFJ = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aFJ
	bAZ = *(*int64)(unsafe.Add(a, uint32(rM)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bAZ
	aFK = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aFK
	aFL = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[111])))
	aFM = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[112])))
	bi = Fn4923(m, aFL, b+48, 4, aFM, 2)
	a = m.M
	if bi == 0 {
		s = 1
		r = b
		t = 63
		goto b
	}
	yz = m.G1
	LS = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[110])))
	LT = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[113])))
	LU = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[109])))
	ga = 63
	LV = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[108])))
	nT = Fn4924(m, bi, LV)
	a = m.M
	if nT == 0 {
		ay = bi
		az = ga
		goto l
	}
	LW = 0
	aFN = m.G1
	aFO = *(*int32)(unsafe.Add(a, uint32(aFN)+uint32(_consts[1])))
	aFP = m.Env.PyDict_SetItem(m, aFO, LV, nT)
	a = m.M
	if aFP < LW {
		aL = bi
		aM = nT
		aN = LW
		aO = ga
		goto n
	}
	LX = *(*int32)(unsafe.Add(a, uint32(nT)))
	if 1073741823 < LX {
		goto eK
	}
	LY = LX + -1
	*(*int32)(unsafe.Add(a, uint32(nT))) = LY
	if LY != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, nT)
	a = m.M
eK:
	nU = Fn4924(m, bi, LU)
	a = m.M
	if nU == 0 {
		ay = bi
		az = ga
		goto l
	}
	LZ = 0
	aFQ = m.G1
	aFR = *(*int32)(unsafe.Add(a, uint32(aFQ)+uint32(_consts[1])))
	aFS = m.Env.PyDict_SetItem(m, aFR, LU, nU)
	a = m.M
	if aFS < LZ {
		aL = bi
		aM = nU
		aN = LZ
		aO = ga
		goto n
	}
	L0 = *(*int32)(unsafe.Add(a, uint32(nU)))
	if 1073741823 < L0 {
		goto eL
	}
	L3 = L0 + -1
	*(*int32)(unsafe.Add(a, uint32(nU))) = L3
	if L3 != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, nU)
	a = m.M
eL:
	nV = Fn4924(m, bi, LT)
	a = m.M
	if nV == 0 {
		ay = bi
		az = ga
		goto l
	}
	L5 = 0
	aFT = m.G1
	aFU = *(*int32)(unsafe.Add(a, uint32(aFT)+uint32(_consts[1])))
	aFV = m.Env.PyDict_SetItem(m, aFU, LT, nV)
	a = m.M
	if aFV < L5 {
		aL = bi
		aM = nV
		aN = L5
		aO = ga
		goto n
	}
	L7 = *(*int32)(unsafe.Add(a, uint32(nV)))
	if 1073741823 < L7 {
		goto eM
	}
	Ma = L7 + -1
	*(*int32)(unsafe.Add(a, uint32(nV))) = Ma
	if Ma != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, nV)
	a = m.M
eM:
	nW = Fn4924(m, bi, LS)
	a = m.M
	if nW == 0 {
		ay = bi
		az = ga
		goto l
	}
	Mb = 0
	aFW = m.G1
	aFX = *(*int32)(unsafe.Add(a, uint32(aFW)+uint32(_consts[1])))
	aFY = m.Env.PyDict_SetItem(m, aFX, LS, nW)
	a = m.M
	if !(Mb <= aFY) {
		gb = 0
		z = e
		A = b
		y = bi
		B = gb
		C = gb
		D = nW
		E = gb
		F = gb
		G = Mb
		H = gb
		I = ga
		J = gb
		K = gb
		L = gb
		goto d
	}
	Mc = *(*int32)(unsafe.Add(a, uint32(nW)))
	if 1073741823 < Mc {
		goto eN
	}
	Md = Mc + -1
	*(*int32)(unsafe.Add(a, uint32(nW))) = Md
	if Md != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, nW)
	a = m.M
eN:
	Me = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < Me {
		goto eO
	}
	Mf = Me + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = Mf
	if Mf != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
eO:
	rN = m.G1
	bA0 = *(*int64)(unsafe.Add(a, uint32(rN)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bA0
	aFZ = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aFZ
	bA1 = *(*int64)(unsafe.Add(a, uint32(rN)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bA1
	aF0 = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[117])))
	aF1 = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[118])))
	aQ = Fn4923(m, aF0, b+48, 5, aF1, 2)
	a = m.M
	if aQ == 0 {
		s = 1
		r = b
		t = 64
		goto b
	}
	rO = m.G1
	Mg = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[119])))
	Mh = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[116])))
	Mi = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[115])))
	Mj = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[120])))
	cL = 64
	Mk = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[114])))
	nX = Fn4924(m, aQ, Mk)
	a = m.M
	if nX == 0 {
		ay = aQ
		az = cL
		goto l
	}
	Ml = 0
	aF2 = m.G1
	aF3 = *(*int32)(unsafe.Add(a, uint32(aF2)+uint32(_consts[1])))
	aF4 = m.Env.PyDict_SetItem(m, aF3, Mk, nX)
	a = m.M
	if aF4 < Ml {
		aL = aQ
		aM = nX
		aN = Ml
		aO = cL
		goto n
	}
	Mm = *(*int32)(unsafe.Add(a, uint32(nX)))
	if 1073741823 < Mm {
		goto eP
	}
	Mn = Mm + -1
	*(*int32)(unsafe.Add(a, uint32(nX))) = Mn
	if Mn != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, nX)
	a = m.M
eP:
	nY = Fn4924(m, aQ, Mj)
	a = m.M
	if nY == 0 {
		ay = aQ
		az = cL
		goto l
	}
	Mo = 0
	aF5 = m.G1
	aF6 = *(*int32)(unsafe.Add(a, uint32(aF5)+uint32(_consts[1])))
	aF7 = m.Env.PyDict_SetItem(m, aF6, Mj, nY)
	a = m.M
	if aF7 < Mo {
		aL = aQ
		aM = nY
		aN = Mo
		aO = cL
		goto n
	}
	Mp = *(*int32)(unsafe.Add(a, uint32(nY)))
	if 1073741823 < Mp {
		goto eQ
	}
	Mq = Mp + -1
	*(*int32)(unsafe.Add(a, uint32(nY))) = Mq
	if Mq != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, nY)
	a = m.M
eQ:
	nZ = Fn4924(m, aQ, Mi)
	a = m.M
	if nZ == 0 {
		ay = aQ
		az = cL
		goto l
	}
	Mr = 0
	aF8 = m.G1
	aF9 = *(*int32)(unsafe.Add(a, uint32(aF8)+uint32(_consts[1])))
	aGa = m.Env.PyDict_SetItem(m, aF9, Mi, nZ)
	a = m.M
	if aGa < Mr {
		aL = aQ
		aM = nZ
		aN = Mr
		aO = cL
		goto n
	}
	Ms = *(*int32)(unsafe.Add(a, uint32(nZ)))
	if 1073741823 < Ms {
		goto eR
	}
	Mt = Ms + -1
	*(*int32)(unsafe.Add(a, uint32(nZ))) = Mt
	if Mt != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, nZ)
	a = m.M
eR:
	n0 = Fn4924(m, aQ, Mh)
	a = m.M
	if n0 == 0 {
		ay = aQ
		az = cL
		goto l
	}
	Mu = 0
	aGb = m.G1
	aGc = *(*int32)(unsafe.Add(a, uint32(aGb)+uint32(_consts[1])))
	aGd = m.Env.PyDict_SetItem(m, aGc, Mh, n0)
	a = m.M
	if aGd < Mu {
		aL = aQ
		aM = n0
		aN = Mu
		aO = cL
		goto n
	}
	Mv = *(*int32)(unsafe.Add(a, uint32(n0)))
	if 1073741823 < Mv {
		goto eS
	}
	Mw = Mv + -1
	*(*int32)(unsafe.Add(a, uint32(n0))) = Mw
	if Mw != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, n0)
	a = m.M
eS:
	n1 = Fn4924(m, aQ, Mg)
	a = m.M
	if n1 == 0 {
		ay = aQ
		az = cL
		goto l
	}
	Mx = 0
	aGe = m.G1
	aGf = *(*int32)(unsafe.Add(a, uint32(aGe)+uint32(_consts[1])))
	aGg = m.Env.PyDict_SetItem(m, aGf, Mg, n1)
	a = m.M
	if !(Mx <= aGg) {
		gc = 0
		z = e
		A = b
		y = aQ
		B = gc
		C = gc
		D = n1
		E = gc
		F = gc
		G = Mx
		H = gc
		I = cL
		J = gc
		K = gc
		L = gc
		goto d
	}
	My = *(*int32)(unsafe.Add(a, uint32(n1)))
	if 1073741823 < My {
		goto eT
	}
	Mz = My + -1
	*(*int32)(unsafe.Add(a, uint32(n1))) = Mz
	if Mz != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, n1)
	a = m.M
eT:
	MA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < MA {
		goto eU
	}
	MB = MA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = MB
	if MB != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
eU:
	jP = m.G1
	aGh = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aGh
	aGi = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aGi
	aGj = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aGj
	aGk = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aGk
	aGl = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aGl
	aGm = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[126])))
	aGn = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[127])))
	aR = Fn4923(m, aGm, b+48, 5, aGn, 2)
	a = m.M
	if aR == 0 {
		s = 1
		r = b
		t = 71
		goto b
	}
	rP = m.G1
	MC = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[125])))
	MD = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[124])))
	ME = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[123])))
	MF = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[122])))
	cM = 71
	MG = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[121])))
	n2 = Fn4924(m, aR, MG)
	a = m.M
	if n2 == 0 {
		ay = aR
		az = cM
		goto l
	}
	MH = 0
	aGo = m.G1
	aGp = *(*int32)(unsafe.Add(a, uint32(aGo)+uint32(_consts[1])))
	aGq = m.Env.PyDict_SetItem(m, aGp, MG, n2)
	a = m.M
	if aGq < MH {
		aL = aR
		aM = n2
		aN = MH
		aO = cM
		goto n
	}
	MI = *(*int32)(unsafe.Add(a, uint32(n2)))
	if 1073741823 < MI {
		goto eV
	}
	MJ = MI + -1
	*(*int32)(unsafe.Add(a, uint32(n2))) = MJ
	if MJ != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, n2)
	a = m.M
eV:
	n3 = Fn4924(m, aR, MF)
	a = m.M
	if n3 == 0 {
		ay = aR
		az = cM
		goto l
	}
	MK = 0
	aGr = m.G1
	aGs = *(*int32)(unsafe.Add(a, uint32(aGr)+uint32(_consts[1])))
	aGt = m.Env.PyDict_SetItem(m, aGs, MF, n3)
	a = m.M
	if aGt < MK {
		aL = aR
		aM = n3
		aN = MK
		aO = cM
		goto n
	}
	ML = *(*int32)(unsafe.Add(a, uint32(n3)))
	if 1073741823 < ML {
		goto eW
	}
	MM = ML + -1
	*(*int32)(unsafe.Add(a, uint32(n3))) = MM
	if MM != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, n3)
	a = m.M
eW:
	n4 = Fn4924(m, aR, ME)
	a = m.M
	if n4 == 0 {
		ay = aR
		az = cM
		goto l
	}
	MN = 0
	aGu = m.G1
	aGv = *(*int32)(unsafe.Add(a, uint32(aGu)+uint32(_consts[1])))
	aGw = m.Env.PyDict_SetItem(m, aGv, ME, n4)
	a = m.M
	if aGw < MN {
		aL = aR
		aM = n4
		aN = MN
		aO = cM
		goto n
	}
	MO = *(*int32)(unsafe.Add(a, uint32(n4)))
	if 1073741823 < MO {
		goto eX
	}
	MP = MO + -1
	*(*int32)(unsafe.Add(a, uint32(n4))) = MP
	if MP != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, n4)
	a = m.M
eX:
	n5 = Fn4924(m, aR, MD)
	a = m.M
	if n5 == 0 {
		ay = aR
		az = cM
		goto l
	}
	MQ = 0
	aGx = m.G1
	aGy = *(*int32)(unsafe.Add(a, uint32(aGx)+uint32(_consts[1])))
	aGz = m.Env.PyDict_SetItem(m, aGy, MD, n5)
	a = m.M
	if aGz < MQ {
		aL = aR
		aM = n5
		aN = MQ
		aO = cM
		goto n
	}
	MR = *(*int32)(unsafe.Add(a, uint32(n5)))
	if 1073741823 < MR {
		goto eY
	}
	MS = MR + -1
	*(*int32)(unsafe.Add(a, uint32(n5))) = MS
	if MS != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, n5)
	a = m.M
eY:
	n6 = Fn4924(m, aR, MC)
	a = m.M
	if n6 == 0 {
		ay = aR
		az = cM
		goto l
	}
	MT = 0
	aGA = m.G1
	aGB = *(*int32)(unsafe.Add(a, uint32(aGA)+uint32(_consts[1])))
	aGC = m.Env.PyDict_SetItem(m, aGB, MC, n6)
	a = m.M
	if !(MT <= aGC) {
		gd = 0
		z = e
		A = b
		y = aR
		B = gd
		C = gd
		D = n6
		E = gd
		F = gd
		G = MT
		H = gd
		I = cM
		J = gd
		K = gd
		L = gd
		goto d
	}
	MU = *(*int32)(unsafe.Add(a, uint32(n6)))
	if 1073741823 < MU {
		goto eZ
	}
	MV = MU + -1
	*(*int32)(unsafe.Add(a, uint32(n6))) = MV
	if MV != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, n6)
	a = m.M
eZ:
	MW = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < MW {
		goto e0
	}
	MX = MW + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = MX
	if MX != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
e0:
	Bo = m.G1
	aGD = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aGD
	aGE = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[129])))
	aGF = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[130])))
	jQ = Fn4923(m, aGE, b+48, 1, aGF, 2)
	a = m.M
	if jQ == 0 {
		s = 1
		r = b
		t = 72
		goto b
	}
	MY = 72
	aGG = m.G1
	MZ = *(*int32)(unsafe.Add(a, uint32(aGG)+uint32(_consts[128])))
	n7 = Fn4924(m, jQ, MZ)
	a = m.M
	if n7 == 0 {
		ay = jQ
		az = MY
		goto l
	}
	M0 = 0
	aGH = m.G1
	aGI = *(*int32)(unsafe.Add(a, uint32(aGH)+uint32(_consts[1])))
	aGJ = m.Env.PyDict_SetItem(m, aGI, MZ, n7)
	a = m.M
	if !(M0 <= aGJ) {
		ge = 0
		z = e
		A = b
		y = jQ
		B = ge
		C = ge
		D = n7
		E = ge
		F = ge
		G = M0
		H = ge
		I = MY
		J = ge
		K = ge
		L = ge
		goto d
	}
	M1 = *(*int32)(unsafe.Add(a, uint32(n7)))
	if 1073741823 < M1 {
		goto e1
	}
	M2 = M1 + -1
	*(*int32)(unsafe.Add(a, uint32(n7))) = M2
	if M2 != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, n7)
	a = m.M
e1:
	M3 = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < M3 {
		goto e2
	}
	M4 = M3 + -1
	*(*int32)(unsafe.Add(a, uint32(jQ))) = M4
	if M4 != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, jQ)
	a = m.M
e2:
	Bp = m.G1
	aGK = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aGK
	aGL = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[132])))
	aGM = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[133])))
	jR = Fn4923(m, aGL, b+48, 1, aGM, 2)
	a = m.M
	if jR == 0 {
		s = 1
		r = b
		t = 73
		goto b
	}
	M5 = 73
	aGN = m.G1
	M6 = *(*int32)(unsafe.Add(a, uint32(aGN)+uint32(_consts[131])))
	n8 = Fn4924(m, jR, M6)
	a = m.M
	if n8 == 0 {
		ay = jR
		az = M5
		goto l
	}
	M7 = 0
	aGO = m.G1
	aGP = *(*int32)(unsafe.Add(a, uint32(aGO)+uint32(_consts[1])))
	aGQ = m.Env.PyDict_SetItem(m, aGP, M6, n8)
	a = m.M
	if !(M7 <= aGQ) {
		gf = 0
		z = e
		A = b
		y = jR
		B = gf
		C = gf
		D = n8
		E = gf
		F = gf
		G = M7
		H = gf
		I = M5
		J = gf
		K = gf
		L = gf
		goto d
	}
	M8 = *(*int32)(unsafe.Add(a, uint32(n8)))
	if 1073741823 < M8 {
		goto e3
	}
	M9 = M8 + -1
	*(*int32)(unsafe.Add(a, uint32(n8))) = M9
	if M9 != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, n8)
	a = m.M
e3:
	Na = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < Na {
		goto e4
	}
	Nb = Na + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = Nb
	if Nb != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
e4:
	n9 = m.G1
	aGR = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aGR
	aGS = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aGS
	aGT = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aGT
	aGU = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aGU
	aGV = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[31])))
	aGW = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[138])))
	bj = Fn4923(m, aGV, b+48, 4, aGW, 2)
	a = m.M
	if bj == 0 {
		s = 1
		r = b
		t = 74
		goto b
	}
	yA = m.G1
	Nc = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[137])))
	Nd = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[136])))
	Ne = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[135])))
	gg = 74
	Nf = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[134])))
	oa = Fn4924(m, bj, Nf)
	a = m.M
	if oa == 0 {
		ay = bj
		az = gg
		goto l
	}
	Ng = 0
	aGX = m.G1
	aGY = *(*int32)(unsafe.Add(a, uint32(aGX)+uint32(_consts[1])))
	aGZ = m.Env.PyDict_SetItem(m, aGY, Nf, oa)
	a = m.M
	if aGZ < Ng {
		aL = bj
		aM = oa
		aN = Ng
		aO = gg
		goto n
	}
	Nh = *(*int32)(unsafe.Add(a, uint32(oa)))
	if 1073741823 < Nh {
		goto e5
	}
	Ni = Nh + -1
	*(*int32)(unsafe.Add(a, uint32(oa))) = Ni
	if Ni != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, oa)
	a = m.M
e5:
	ob = Fn4924(m, bj, Ne)
	a = m.M
	if ob == 0 {
		ay = bj
		az = gg
		goto l
	}
	Nj = 0
	aG0 = m.G1
	aG1 = *(*int32)(unsafe.Add(a, uint32(aG0)+uint32(_consts[1])))
	aG2 = m.Env.PyDict_SetItem(m, aG1, Ne, ob)
	a = m.M
	if aG2 < Nj {
		aL = bj
		aM = ob
		aN = Nj
		aO = gg
		goto n
	}
	Nk = *(*int32)(unsafe.Add(a, uint32(ob)))
	if 1073741823 < Nk {
		goto e6
	}
	Nl = Nk + -1
	*(*int32)(unsafe.Add(a, uint32(ob))) = Nl
	if Nl != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, ob)
	a = m.M
e6:
	oc = Fn4924(m, bj, Nd)
	a = m.M
	if oc == 0 {
		aw = bj
		ax = gg
		goto k
	}
	Nm = 0
	aG3 = m.G1
	aG4 = *(*int32)(unsafe.Add(a, uint32(aG3)+uint32(_consts[1])))
	aG5 = m.Env.PyDict_SetItem(m, aG4, Nd, oc)
	a = m.M
	if !(Nm <= aG5) {
		gh = 0
		z = e
		A = b
		y = bj
		B = gh
		C = gh
		D = oc
		E = gh
		F = gh
		G = Nm
		H = gh
		I = gg
		J = gh
		K = gh
		L = gh
		goto d
	}
	Nn = *(*int32)(unsafe.Add(a, uint32(oc)))
	if 1073741823 < Nn {
		goto e7
	}
	No = Nn + -1
	*(*int32)(unsafe.Add(a, uint32(oc))) = No
	if No != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, oc)
	a = m.M
e7:
	od = Fn4924(m, bj, Nc)
	a = m.M
	if od == 0 {
		aw = bj
		ax = gg
		goto k
	}
	Np = 0
	aG6 = m.G1
	aG7 = *(*int32)(unsafe.Add(a, uint32(aG6)+uint32(_consts[1])))
	aG8 = m.Env.PyDict_SetItem(m, aG7, Nc, od)
	a = m.M
	if !(Np <= aG8) {
		gi = 0
		z = e
		A = b
		y = bj
		B = gi
		C = gi
		D = od
		E = gi
		F = gi
		G = Np
		H = gi
		I = gg
		J = gi
		K = gi
		L = gi
		goto d
	}
	Nq = *(*int32)(unsafe.Add(a, uint32(od)))
	if 1073741823 < Nq {
		goto e8
	}
	Nr = Nq + -1
	*(*int32)(unsafe.Add(a, uint32(od))) = Nr
	if Nr != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, od)
	a = m.M
e8:
	Ns = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Ns {
		goto e9
	}
	Nt = Ns + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = Nt
	if Nt != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
e9:
	gj = m.G1
	aG9 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG9
	aHa = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aHa
	aHb = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aHb
	aHc = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aHc
	aHd = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aHd
	aHe = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aHe
	aHf = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[145])))
	aHg = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[146])))
	oe = Fn4923(m, aHf, b+48, 6, aHg, 1)
	a = m.M
	if oe == 0 {
		s = 1
		r = b
		t = 80
		goto b
	}
	of = m.G1
	aHh = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aHh
	aHi = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aHi
	aHj = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aHj
	aHk = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aHk
	aHl = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aHl
	aHm = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aHm
	Bq = 0
qV:
	Nu = *(*int32)(unsafe.Add(a, uint32(b+48+Bq)))
	og = Fn4924(m, oe, Nu)
	a = m.M
	if og == 0 {
		goto eh
	}
	aHn = m.G1
	aHo = *(*int32)(unsafe.Add(a, uint32(aHn)+uint32(_consts[1])))
	aHp = m.Env.PyDict_SetItem(m, aHo, Nu, og)
	a = m.M
	if aHp < 0 {
		goto eh
	}
	Nv = *(*int32)(unsafe.Add(a, uint32(og)))
	if 1073741823 < Nv {
		goto fa
	}
	Nw = Nv + -1
	*(*int32)(unsafe.Add(a, uint32(og))) = Nw
	if Nw != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, og)
	a = m.M
fa:
	Nx = Bq + 4
	if Nx != 24 {
		Bq = Nx
		goto qV
	}
	Ny = *(*int32)(unsafe.Add(a, uint32(oe)))
	if 1073741823 < Ny {
		goto fb
	}
	Nz = Ny + -1
	*(*int32)(unsafe.Add(a, uint32(oe))) = Nz
	if Nz != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, oe)
	a = m.M
fb:
	Br = m.G1
	bA2 = *(*int64)(unsafe.Add(a, uint32(Br)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bA2
	aHq = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[148])))
	aHr = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[149])))
	cN = Fn4923(m, aHq, b+48, 2, aHr, 1)
	a = m.M
	if cN == 0 {
		s = 1
		r = b
		t = 81
		goto b
	}
	NA = m.G1
	NB = *(*int32)(unsafe.Add(a, uint32(NA)+uint32(_consts[150])))
	yB = 81
	NC = *(*int32)(unsafe.Add(a, uint32(NA)+uint32(_consts[147])))
	oh = Fn4924(m, cN, NC)
	a = m.M
	if oh == 0 {
		aw = cN
		ax = yB
		goto k
	}
	ND = 0
	aHs = m.G1
	aHt = *(*int32)(unsafe.Add(a, uint32(aHs)+uint32(_consts[1])))
	aHu = m.Env.PyDict_SetItem(m, aHt, NC, oh)
	a = m.M
	if !(ND <= aHu) {
		gk = 0
		z = e
		A = b
		y = cN
		B = gk
		C = gk
		D = oh
		E = gk
		F = gk
		G = ND
		H = gk
		I = yB
		J = gk
		K = gk
		L = gk
		goto d
	}
	NE = *(*int32)(unsafe.Add(a, uint32(oh)))
	if 1073741823 < NE {
		goto fc
	}
	NF = NE + -1
	*(*int32)(unsafe.Add(a, uint32(oh))) = NF
	if NF != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, oh)
	a = m.M
fc:
	oi = Fn4924(m, cN, NB)
	a = m.M
	if oi == 0 {
		aw = cN
		ax = yB
		goto k
	}
	NG = 0
	aHv = m.G1
	aHw = *(*int32)(unsafe.Add(a, uint32(aHv)+uint32(_consts[1])))
	aHx = m.Env.PyDict_SetItem(m, aHw, NB, oi)
	a = m.M
	if !(NG <= aHx) {
		gl = 0
		z = e
		A = b
		y = cN
		B = gl
		C = gl
		D = oi
		E = gl
		F = gl
		G = NG
		H = gl
		I = yB
		J = gl
		K = gl
		L = gl
		goto d
	}
	NH = *(*int32)(unsafe.Add(a, uint32(oi)))
	if 1073741823 < NH {
		goto fd
	}
	NI = NH + -1
	*(*int32)(unsafe.Add(a, uint32(oi))) = NI
	if NI != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, oi)
	a = m.M
fd:
	NJ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < NJ {
		goto fe
	}
	NK = NJ + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = NK
	if NK != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
fe:
	Bs = m.G1
	aHy = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aHy
	aHz = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[152])))
	NL = 1
	aHA = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[153])))
	jS = Fn4923(m, aHz, b+48, NL, aHA, NL)
	a = m.M
	if jS == 0 {
		s = 1
		r = b
		t = 82
		goto b
	}
	NM = 82
	aHB = m.G1
	NN = *(*int32)(unsafe.Add(a, uint32(aHB)+uint32(_consts[151])))
	oj = Fn4924(m, jS, NN)
	a = m.M
	if oj == 0 {
		aw = jS
		ax = NM
		goto k
	}
	NO = 0
	aHC = m.G1
	aHD = *(*int32)(unsafe.Add(a, uint32(aHC)+uint32(_consts[1])))
	aHE = m.Env.PyDict_SetItem(m, aHD, NN, oj)
	a = m.M
	if !(NO <= aHE) {
		gm = 0
		z = e
		A = b
		y = jS
		B = gm
		C = gm
		D = oj
		E = gm
		F = gm
		G = NO
		H = gm
		I = NM
		J = gm
		K = gm
		L = gm
		goto d
	}
	NP = *(*int32)(unsafe.Add(a, uint32(oj)))
	if 1073741823 < NP {
		goto ff
	}
	NQ = NP + -1
	*(*int32)(unsafe.Add(a, uint32(oj))) = NQ
	if NQ != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, oj)
	a = m.M
ff:
	NR = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < NR {
		goto fg
	}
	NS = NR + -1
	*(*int32)(unsafe.Add(a, uint32(jS))) = NS
	if NS != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
fg:
	yC = m.G1
	aHF = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aHF
	aHG = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aHG
	aHH = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[156])))
	aHI = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[157])))
	cO = Fn4923(m, aHH, b+48, 2, aHI, 1)
	a = m.M
	if cO == 0 {
		s = 1
		r = b
		t = 83
		goto b
	}
	NT = m.G1
	NU = *(*int32)(unsafe.Add(a, uint32(NT)+uint32(_consts[155])))
	yD = 83
	NV = *(*int32)(unsafe.Add(a, uint32(NT)+uint32(_consts[154])))
	ok = Fn4924(m, cO, NV)
	a = m.M
	if ok == 0 {
		aw = cO
		ax = yD
		goto k
	}
	NW = 0
	aHJ = m.G1
	aHK = *(*int32)(unsafe.Add(a, uint32(aHJ)+uint32(_consts[1])))
	aHL = m.Env.PyDict_SetItem(m, aHK, NV, ok)
	a = m.M
	if !(NW <= aHL) {
		gn = 0
		z = e
		A = b
		y = cO
		B = gn
		C = gn
		D = ok
		E = gn
		F = gn
		G = NW
		H = gn
		I = yD
		J = gn
		K = gn
		L = gn
		goto d
	}
	NX = *(*int32)(unsafe.Add(a, uint32(ok)))
	if 1073741823 < NX {
		goto fh
	}
	NY = NX + -1
	*(*int32)(unsafe.Add(a, uint32(ok))) = NY
	if NY != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, ok)
	a = m.M
fh:
	ol = Fn4924(m, cO, NU)
	a = m.M
	if ol == 0 {
		aw = cO
		ax = yD
		goto k
	}
	NZ = 0
	aHM = m.G1
	aHN = *(*int32)(unsafe.Add(a, uint32(aHM)+uint32(_consts[1])))
	aHO = m.Env.PyDict_SetItem(m, aHN, NU, ol)
	a = m.M
	if !(NZ <= aHO) {
		gp = 0
		z = e
		A = b
		y = cO
		B = gp
		C = gp
		D = ol
		E = gp
		F = gp
		G = NZ
		H = gp
		I = yD
		J = gp
		K = gp
		L = gp
		goto d
	}
	N0 = *(*int32)(unsafe.Add(a, uint32(ol)))
	if 1073741823 < N0 {
		goto fi
	}
	N1 = N0 + -1
	*(*int32)(unsafe.Add(a, uint32(ol))) = N1
	if N1 != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, ol)
	a = m.M
fi:
	N2 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < N2 {
		goto fj
	}
	N3 = N2 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = N3
	if N3 != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
fj:
	yE = m.G1
	aHP = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aHP
	aHQ = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aHQ
	aHR = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[160])))
	aHS = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[161])))
	cP = Fn4923(m, aHR, b+48, 2, aHS, 1)
	a = m.M
	if cP == 0 {
		s = 1
		r = b
		t = 84
		goto b
	}
	N4 = m.G1
	N5 = *(*int32)(unsafe.Add(a, uint32(N4)+uint32(_consts[159])))
	yF = 84
	N6 = *(*int32)(unsafe.Add(a, uint32(N4)+uint32(_consts[158])))
	om = Fn4924(m, cP, N6)
	a = m.M
	if om == 0 {
		aw = cP
		ax = yF
		goto k
	}
	N7 = 0
	aHT = m.G1
	aHU = *(*int32)(unsafe.Add(a, uint32(aHT)+uint32(_consts[1])))
	aHV = m.Env.PyDict_SetItem(m, aHU, N6, om)
	a = m.M
	if !(N7 <= aHV) {
		gq = 0
		z = e
		A = b
		y = cP
		B = gq
		C = gq
		D = om
		E = gq
		F = gq
		G = N7
		H = gq
		I = yF
		J = gq
		K = gq
		L = gq
		goto d
	}
	N8 = *(*int32)(unsafe.Add(a, uint32(om)))
	if 1073741823 < N8 {
		goto fk
	}
	N9 = N8 + -1
	*(*int32)(unsafe.Add(a, uint32(om))) = N9
	if N9 != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, om)
	a = m.M
fk:
	on = Fn4924(m, cP, N5)
	a = m.M
	if on == 0 {
		aw = cP
		ax = yF
		goto k
	}
	Oa = 0
	aHW = m.G1
	aHX = *(*int32)(unsafe.Add(a, uint32(aHW)+uint32(_consts[1])))
	aHY = m.Env.PyDict_SetItem(m, aHX, N5, on)
	a = m.M
	if !(Oa <= aHY) {
		gr = 0
		z = e
		A = b
		y = cP
		B = gr
		C = gr
		D = on
		E = gr
		F = gr
		G = Oa
		H = gr
		I = yF
		J = gr
		K = gr
		L = gr
		goto d
	}
	Ob = *(*int32)(unsafe.Add(a, uint32(on)))
	if 1073741823 < Ob {
		goto fl
	}
	Oc = Ob + -1
	*(*int32)(unsafe.Add(a, uint32(on))) = Oc
	if Oc != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, on)
	a = m.M
fl:
	Od = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < Od {
		goto fm
	}
	Oe = Od + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = Oe
	if Oe != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
fm:
	bL = m.G1
	bA3 = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bA3
	bA4 = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA4
	bA5 = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA5
	aHZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aHZ
	aH0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH0
	aH1 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH1
	aH2 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH2
	aH3 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH3
	aH4 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH4
	aH5 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH5
	aH6 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[139])))
	aH7 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[172])))
	oo = Fn4923(m, aH6, b+48, 13, aH7, 1)
	a = m.M
	if oo == 0 {
		s = 1
		r = b
		t = 88
		goto b
	}
	cQ = m.G1
	bA6 = *(*int64)(unsafe.Add(a, uint32(cQ)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bA6
	bA7 = *(*int64)(unsafe.Add(a, uint32(cQ)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA7
	bA8 = *(*int64)(unsafe.Add(a, uint32(cQ)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA8
	aH8 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH8
	aH9 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH9
	aIa = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aIa
	aIb = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aIb
	aIc = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aIc
	aId = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aId
	aIe = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aIe
	Bt = 0
qW:
	Of = *(*int32)(unsafe.Add(a, uint32(b+48+Bt)))
	op = Fn4924(m, oo, Of)
	a = m.M
	if op == 0 {
		goto eg
	}
	aIf = m.G1
	aIg = *(*int32)(unsafe.Add(a, uint32(aIf)+uint32(_consts[1])))
	aIh = m.Env.PyDict_SetItem(m, aIg, Of, op)
	a = m.M
	if aIh < 0 {
		goto eg
	}
	Og = *(*int32)(unsafe.Add(a, uint32(op)))
	if 1073741823 < Og {
		goto fn
	}
	Oh = Og + -1
	*(*int32)(unsafe.Add(a, uint32(op))) = Oh
	if Oh != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, op)
	a = m.M
fn:
	Oi = Bt + 4
	if Oi != 52 {
		Bt = Oi
		goto qW
	}
	Oj = *(*int32)(unsafe.Add(a, uint32(oo)))
	if 1073741823 < Oj {
		goto fo
	}
	Ok = Oj + -1
	*(*int32)(unsafe.Add(a, uint32(oo))) = Ok
	if Ok != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, oo)
	a = m.M
fo:
	Bu = m.G1
	aIi = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aIi
	aIj = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[174])))
	Ol = 1
	aIk = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[175])))
	jT = Fn4923(m, aIj, b+48, Ol, aIk, Ol)
	a = m.M
	if jT == 0 {
		s = 1
		r = b
		t = 103
		goto b
	}
	Om = 103
	aIl = m.G1
	On = *(*int32)(unsafe.Add(a, uint32(aIl)+uint32(_consts[173])))
	oq = Fn4924(m, jT, On)
	a = m.M
	if oq == 0 {
		aw = jT
		ax = Om
		goto k
	}
	Oo = 0
	aIm = m.G1
	aIn = *(*int32)(unsafe.Add(a, uint32(aIm)+uint32(_consts[1])))
	aIo = m.Env.PyDict_SetItem(m, aIn, On, oq)
	a = m.M
	if !(Oo <= aIo) {
		gs = 0
		z = e
		A = b
		y = jT
		B = gs
		C = gs
		D = oq
		E = gs
		F = gs
		G = Oo
		H = gs
		I = Om
		J = gs
		K = gs
		L = gs
		goto d
	}
	Op = *(*int32)(unsafe.Add(a, uint32(oq)))
	if 1073741823 < Op {
		goto fp
	}
	Oq = Op + -1
	*(*int32)(unsafe.Add(a, uint32(oq))) = Oq
	if Oq != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, oq)
	a = m.M
fp:
	Or = *(*int32)(unsafe.Add(a, uint32(jT)))
	if 1073741823 < Or {
		goto fq
	}
	Os = Or + -1
	*(*int32)(unsafe.Add(a, uint32(jT))) = Os
	if Os != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, jT)
	a = m.M
fq:
	or = m.G1
	aIp = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aIp
	bA9 = *(*int64)(unsafe.Add(a, uint32(or)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bA9
	aIq = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aIq
	aIr = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aIr
	aIs = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[180])))
	aIt = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[181])))
	aS = Fn4923(m, aIs, b+48, 5, aIt, 1)
	a = m.M
	if aS == 0 {
		s = 1
		r = b
		t = 104
		goto b
	}
	rQ = m.G1
	Ot = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[179])))
	Ou = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[178])))
	Ov = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[182])))
	Ow = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[177])))
	cR = 104
	Ox = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[176])))
	os = Fn4924(m, aS, Ox)
	a = m.M
	if os == 0 {
		aw = aS
		ax = cR
		goto k
	}
	Oy = 0
	aIu = m.G1
	aIv = *(*int32)(unsafe.Add(a, uint32(aIu)+uint32(_consts[1])))
	aIw = m.Env.PyDict_SetItem(m, aIv, Ox, os)
	a = m.M
	if !(Oy <= aIw) {
		gt = 0
		z = e
		A = b
		y = aS
		B = gt
		C = gt
		D = os
		E = gt
		F = gt
		G = Oy
		H = gt
		I = cR
		J = gt
		K = gt
		L = gt
		goto d
	}
	Oz = *(*int32)(unsafe.Add(a, uint32(os)))
	if 1073741823 < Oz {
		goto fr
	}
	OA = Oz + -1
	*(*int32)(unsafe.Add(a, uint32(os))) = OA
	if OA != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, os)
	a = m.M
fr:
	ot = Fn4924(m, aS, Ow)
	a = m.M
	if ot == 0 {
		aw = aS
		ax = cR
		goto k
	}
	OB = 0
	aIx = m.G1
	aIy = *(*int32)(unsafe.Add(a, uint32(aIx)+uint32(_consts[1])))
	aIz = m.Env.PyDict_SetItem(m, aIy, Ow, ot)
	a = m.M
	if !(OB <= aIz) {
		gu = 0
		z = e
		A = b
		y = aS
		B = gu
		C = gu
		D = ot
		E = gu
		F = gu
		G = OB
		H = gu
		I = cR
		J = gu
		K = gu
		L = gu
		goto d
	}
	OC = *(*int32)(unsafe.Add(a, uint32(ot)))
	if 1073741823 < OC {
		goto fs
	}
	OD = OC + -1
	*(*int32)(unsafe.Add(a, uint32(ot))) = OD
	if OD != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, ot)
	a = m.M
fs:
	ou = Fn4924(m, aS, Ov)
	a = m.M
	if ou == 0 {
		aw = aS
		ax = cR
		goto k
	}
	OE = 0
	aIA = m.G1
	aIB = *(*int32)(unsafe.Add(a, uint32(aIA)+uint32(_consts[1])))
	aIC = m.Env.PyDict_SetItem(m, aIB, Ov, ou)
	a = m.M
	if !(OE <= aIC) {
		gv = 0
		z = e
		A = b
		y = aS
		B = gv
		C = gv
		D = ou
		E = gv
		F = gv
		G = OE
		H = gv
		I = cR
		J = gv
		K = gv
		L = gv
		goto d
	}
	OF = *(*int32)(unsafe.Add(a, uint32(ou)))
	if 1073741823 < OF {
		goto ft
	}
	OG = OF + -1
	*(*int32)(unsafe.Add(a, uint32(ou))) = OG
	if OG != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, ou)
	a = m.M
ft:
	ov = Fn4924(m, aS, Ou)
	a = m.M
	if ov == 0 {
		aw = aS
		ax = cR
		goto k
	}
	OH = 0
	aID = m.G1
	aIE = *(*int32)(unsafe.Add(a, uint32(aID)+uint32(_consts[1])))
	aIF = m.Env.PyDict_SetItem(m, aIE, Ou, ov)
	a = m.M
	if !(OH <= aIF) {
		gw = 0
		z = e
		A = b
		y = aS
		B = gw
		C = gw
		D = ov
		E = gw
		F = gw
		G = OH
		H = gw
		I = cR
		J = gw
		K = gw
		L = gw
		goto d
	}
	OI = *(*int32)(unsafe.Add(a, uint32(ov)))
	if 1073741823 < OI {
		goto fu
	}
	OJ = OI + -1
	*(*int32)(unsafe.Add(a, uint32(ov))) = OJ
	if OJ != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, ov)
	a = m.M
fu:
	ow = Fn4924(m, aS, Ot)
	a = m.M
	if ow == 0 {
		aw = aS
		ax = cR
		goto k
	}
	OK = 0
	aIG = m.G1
	aIH = *(*int32)(unsafe.Add(a, uint32(aIG)+uint32(_consts[1])))
	aII = m.Env.PyDict_SetItem(m, aIH, Ot, ow)
	a = m.M
	if !(OK <= aII) {
		gx = 0
		z = e
		A = b
		y = aS
		B = gx
		C = gx
		D = ow
		E = gx
		F = gx
		G = OK
		H = gx
		I = cR
		J = gx
		K = gx
		L = gx
		goto d
	}
	OL = *(*int32)(unsafe.Add(a, uint32(ow)))
	if 1073741823 < OL {
		goto fv
	}
	OM = OL + -1
	*(*int32)(unsafe.Add(a, uint32(ow))) = OM
	if OM != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, ow)
	a = m.M
fv:
	ON = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ON {
		goto fw
	}
	OO = ON + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = OO
	if OO != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
fw:
	Bv = m.G1
	aIJ = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aIJ
	aIK = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[184])))
	OP = 1
	aIL = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[185])))
	jU = Fn4923(m, aIK, b+48, OP, aIL, OP)
	a = m.M
	if jU == 0 {
		s = 1
		r = b
		t = 111
		goto b
	}
	OQ = 111
	aIM = m.G1
	OR = *(*int32)(unsafe.Add(a, uint32(aIM)+uint32(_consts[183])))
	ox = Fn4924(m, jU, OR)
	a = m.M
	if ox == 0 {
		aw = jU
		ax = OQ
		goto k
	}
	OS = 0
	aIN = m.G1
	aIO = *(*int32)(unsafe.Add(a, uint32(aIN)+uint32(_consts[1])))
	aIP = m.Env.PyDict_SetItem(m, aIO, OR, ox)
	a = m.M
	if !(OS <= aIP) {
		gy = 0
		z = e
		A = b
		y = jU
		B = gy
		C = gy
		D = ox
		E = gy
		F = gy
		G = OS
		H = gy
		I = OQ
		J = gy
		K = gy
		L = gy
		goto d
	}
	OT = *(*int32)(unsafe.Add(a, uint32(ox)))
	if 1073741823 < OT {
		goto fx
	}
	OU = OT + -1
	*(*int32)(unsafe.Add(a, uint32(ox))) = OU
	if OU != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, ox)
	a = m.M
fx:
	OV = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < OV {
		goto fy
	}
	OW = OV + -1
	*(*int32)(unsafe.Add(a, uint32(jU))) = OW
	if OW != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, jU)
	a = m.M
fy:
	rR = m.G1
	aIQ = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aIQ
	aIR = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aIR
	aIS = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aIS
	aIT = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[189])))
	aIU = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[190])))
	bz = Fn4923(m, aIT, b+48, 3, aIU, 1)
	a = m.M
	if bz == 0 {
		s = 1
		r = b
		t = 112
		goto b
	}
	Bw = m.G1
	OX = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[188])))
	OY = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[187])))
	oy = 112
	OZ = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[186])))
	oz = Fn4924(m, bz, OZ)
	a = m.M
	if oz == 0 {
		aw = bz
		ax = oy
		goto k
	}
	O0 = 0
	aIV = m.G1
	aIW = *(*int32)(unsafe.Add(a, uint32(aIV)+uint32(_consts[1])))
	aIX = m.Env.PyDict_SetItem(m, aIW, OZ, oz)
	a = m.M
	if !(O0 <= aIX) {
		gz = 0
		z = e
		A = b
		y = bz
		B = gz
		C = gz
		D = oz
		E = gz
		F = gz
		G = O0
		H = gz
		I = oy
		J = gz
		K = gz
		L = gz
		goto d
	}
	O1 = *(*int32)(unsafe.Add(a, uint32(oz)))
	if 1073741823 < O1 {
		goto fz
	}
	O2 = O1 + -1
	*(*int32)(unsafe.Add(a, uint32(oz))) = O2
	if O2 != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, oz)
	a = m.M
fz:
	oA = Fn4924(m, bz, OY)
	a = m.M
	if oA == 0 {
		aw = bz
		ax = oy
		goto k
	}
	O3 = 0
	aIY = m.G1
	aIZ = *(*int32)(unsafe.Add(a, uint32(aIY)+uint32(_consts[1])))
	aI0 = m.Env.PyDict_SetItem(m, aIZ, OY, oA)
	a = m.M
	if !(O3 <= aI0) {
		gA = 0
		z = e
		A = b
		y = bz
		B = gA
		C = gA
		D = oA
		E = gA
		F = gA
		G = O3
		H = gA
		I = oy
		J = gA
		K = gA
		L = gA
		goto d
	}
	O4 = *(*int32)(unsafe.Add(a, uint32(oA)))
	if 1073741823 < O4 {
		goto fA
	}
	O5 = O4 + -1
	*(*int32)(unsafe.Add(a, uint32(oA))) = O5
	if O5 != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, oA)
	a = m.M
fA:
	oB = Fn4924(m, bz, OX)
	a = m.M
	if oB == 0 {
		aw = bz
		ax = oy
		goto k
	}
	O6 = 0
	aI1 = m.G1
	aI2 = *(*int32)(unsafe.Add(a, uint32(aI1)+uint32(_consts[1])))
	aI3 = m.Env.PyDict_SetItem(m, aI2, OX, oB)
	a = m.M
	if !(O6 <= aI3) {
		gB = 0
		z = e
		A = b
		y = bz
		B = gB
		C = gB
		D = oB
		E = gB
		F = gB
		G = O6
		H = gB
		I = oy
		J = gB
		K = gB
		L = gB
		goto d
	}
	O7 = *(*int32)(unsafe.Add(a, uint32(oB)))
	if 1073741823 < O7 {
		goto fB
	}
	O8 = O7 + -1
	*(*int32)(unsafe.Add(a, uint32(oB))) = O8
	if O8 != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, oB)
	a = m.M
fB:
	O9 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < O9 {
		goto fC
	}
	Pa = O9 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = Pa
	if Pa != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
fC:
	Bx = m.G1
	bBa = *(*int64)(unsafe.Add(a, uint32(Bx)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bBa
	aI4 = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[192])))
	aI5 = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[193])))
	cS = Fn4923(m, aI4, b+48, 2, aI5, 1)
	a = m.M
	if cS == 0 {
		s = 1
		r = b
		t = 113
		goto b
	}
	Pb = m.G1
	Pc = *(*int32)(unsafe.Add(a, uint32(Pb)+uint32(_consts[194])))
	yG = 113
	Pd = *(*int32)(unsafe.Add(a, uint32(Pb)+uint32(_consts[191])))
	oC = Fn4924(m, cS, Pd)
	a = m.M
	if oC == 0 {
		aw = cS
		ax = yG
		goto k
	}
	Pe = 0
	aI6 = m.G1
	aI7 = *(*int32)(unsafe.Add(a, uint32(aI6)+uint32(_consts[1])))
	aI8 = m.Env.PyDict_SetItem(m, aI7, Pd, oC)
	a = m.M
	if !(Pe <= aI8) {
		gC = 0
		z = e
		A = b
		y = cS
		B = gC
		C = gC
		D = oC
		E = gC
		F = gC
		G = Pe
		H = gC
		I = yG
		J = gC
		K = gC
		L = gC
		goto d
	}
	Pf = *(*int32)(unsafe.Add(a, uint32(oC)))
	if 1073741823 < Pf {
		goto fD
	}
	Pg = Pf + -1
	*(*int32)(unsafe.Add(a, uint32(oC))) = Pg
	if Pg != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, oC)
	a = m.M
fD:
	oD = Fn4924(m, cS, Pc)
	a = m.M
	if oD == 0 {
		aw = cS
		ax = yG
		goto k
	}
	Ph = 0
	aI9 = m.G1
	aJa = *(*int32)(unsafe.Add(a, uint32(aI9)+uint32(_consts[1])))
	aJb = m.Env.PyDict_SetItem(m, aJa, Pc, oD)
	a = m.M
	if !(Ph <= aJb) {
		gD = 0
		z = e
		A = b
		y = cS
		B = gD
		C = gD
		D = oD
		E = gD
		F = gD
		G = Ph
		H = gD
		I = yG
		J = gD
		K = gD
		L = gD
		goto d
	}
	Pi = *(*int32)(unsafe.Add(a, uint32(oD)))
	if 1073741823 < Pi {
		goto fE
	}
	Pj = Pi + -1
	*(*int32)(unsafe.Add(a, uint32(oD))) = Pj
	if Pj != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, oD)
	a = m.M
fE:
	Pk = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < Pk {
		goto fF
	}
	Pl = Pk + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = Pl
	if Pl != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
fF:
	By = m.G1
	aJc = *(*int32)(unsafe.Add(a, uint32(By)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJc
	aJd = *(*int32)(unsafe.Add(a, uint32(By)+uint32(_consts[196])))
	Pm = 1
	aJe = *(*int32)(unsafe.Add(a, uint32(By)+uint32(_consts[197])))
	jV = Fn4923(m, aJd, b+48, Pm, aJe, Pm)
	a = m.M
	if jV == 0 {
		s = 1
		r = b
		t = 114
		goto b
	}
	Pn = 114
	aJf = m.G1
	Po = *(*int32)(unsafe.Add(a, uint32(aJf)+uint32(_consts[195])))
	oE = Fn4924(m, jV, Po)
	a = m.M
	if oE == 0 {
		aw = jV
		ax = Pn
		goto k
	}
	Pp = 0
	aJg = m.G1
	aJh = *(*int32)(unsafe.Add(a, uint32(aJg)+uint32(_consts[1])))
	aJi = m.Env.PyDict_SetItem(m, aJh, Po, oE)
	a = m.M
	if !(Pp <= aJi) {
		gE = 0
		z = e
		A = b
		y = jV
		B = gE
		C = gE
		D = oE
		E = gE
		F = gE
		G = Pp
		H = gE
		I = Pn
		J = gE
		K = gE
		L = gE
		goto d
	}
	Pq = *(*int32)(unsafe.Add(a, uint32(oE)))
	if 1073741823 < Pq {
		goto fG
	}
	Pr = Pq + -1
	*(*int32)(unsafe.Add(a, uint32(oE))) = Pr
	if Pr != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, oE)
	a = m.M
fG:
	Ps = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < Ps {
		goto fH
	}
	Pt = Ps + -1
	*(*int32)(unsafe.Add(a, uint32(jV))) = Pt
	if Pt != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, jV)
	a = m.M
fH:
	yH = m.G1
	aJj = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJj
	aJk = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJk
	aJl = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[200])))
	aJm = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[201])))
	cT = Fn4923(m, aJl, b+48, 2, aJm, 1)
	a = m.M
	if cT == 0 {
		s = 1
		r = b
		t = 115
		goto b
	}
	Pu = m.G1
	Pv = *(*int32)(unsafe.Add(a, uint32(Pu)+uint32(_consts[199])))
	yI = 115
	Pw = *(*int32)(unsafe.Add(a, uint32(Pu)+uint32(_consts[198])))
	oF = Fn4924(m, cT, Pw)
	a = m.M
	if oF == 0 {
		aw = cT
		ax = yI
		goto k
	}
	Px = 0
	aJn = m.G1
	aJo = *(*int32)(unsafe.Add(a, uint32(aJn)+uint32(_consts[1])))
	aJp = m.Env.PyDict_SetItem(m, aJo, Pw, oF)
	a = m.M
	if !(Px <= aJp) {
		gF = 0
		z = e
		A = b
		y = cT
		B = gF
		C = gF
		D = oF
		E = gF
		F = gF
		G = Px
		H = gF
		I = yI
		J = gF
		K = gF
		L = gF
		goto d
	}
	Py = *(*int32)(unsafe.Add(a, uint32(oF)))
	if 1073741823 < Py {
		goto fI
	}
	Pz = Py + -1
	*(*int32)(unsafe.Add(a, uint32(oF))) = Pz
	if Pz != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, oF)
	a = m.M
fI:
	oG = Fn4924(m, cT, Pv)
	a = m.M
	if oG == 0 {
		aw = cT
		ax = yI
		goto k
	}
	PA = 0
	aJq = m.G1
	aJr = *(*int32)(unsafe.Add(a, uint32(aJq)+uint32(_consts[1])))
	aJs = m.Env.PyDict_SetItem(m, aJr, Pv, oG)
	a = m.M
	if !(PA <= aJs) {
		gG = 0
		z = e
		A = b
		y = cT
		B = gG
		C = gG
		D = oG
		E = gG
		F = gG
		G = PA
		H = gG
		I = yI
		J = gG
		K = gG
		L = gG
		goto d
	}
	PB = *(*int32)(unsafe.Add(a, uint32(oG)))
	if 1073741823 < PB {
		goto fJ
	}
	PC = PB + -1
	*(*int32)(unsafe.Add(a, uint32(oG))) = PC
	if PC != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, oG)
	a = m.M
fJ:
	PD = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < PD {
		goto fK
	}
	PE = PD + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = PE
	if PE != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
fK:
	yJ = m.G1
	aJt = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJt
	aJu = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJu
	aJv = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[204])))
	aJw = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[205])))
	cU = Fn4923(m, aJv, b+48, 2, aJw, 1)
	a = m.M
	if cU == 0 {
		s = 1
		r = b
		t = 116
		goto b
	}
	PF = m.G1
	PG = *(*int32)(unsafe.Add(a, uint32(PF)+uint32(_consts[203])))
	yK = 116
	PH = *(*int32)(unsafe.Add(a, uint32(PF)+uint32(_consts[202])))
	oH = Fn4924(m, cU, PH)
	a = m.M
	if oH == 0 {
		aw = cU
		ax = yK
		goto k
	}
	PI = 0
	aJx = m.G1
	aJy = *(*int32)(unsafe.Add(a, uint32(aJx)+uint32(_consts[1])))
	aJz = m.Env.PyDict_SetItem(m, aJy, PH, oH)
	a = m.M
	if !(PI <= aJz) {
		gH = 0
		z = e
		A = b
		y = cU
		B = gH
		C = gH
		D = oH
		E = gH
		F = gH
		G = PI
		H = gH
		I = yK
		J = gH
		K = gH
		L = gH
		goto d
	}
	PJ = *(*int32)(unsafe.Add(a, uint32(oH)))
	if 1073741823 < PJ {
		goto fL
	}
	PK = PJ + -1
	*(*int32)(unsafe.Add(a, uint32(oH))) = PK
	if PK != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, oH)
	a = m.M
fL:
	oI = Fn4924(m, cU, PG)
	a = m.M
	if oI == 0 {
		dC = cU
		dD = yK
		goto A
	}
	PL = 0
	aJA = m.G1
	aJB = *(*int32)(unsafe.Add(a, uint32(aJA)+uint32(_consts[1])))
	aJC = m.Env.PyDict_SetItem(m, aJB, PG, oI)
	a = m.M
	if !(PL <= aJC) {
		gI = 0
		z = e
		A = b
		y = cU
		B = gI
		C = gI
		D = oI
		E = gI
		F = gI
		G = PL
		H = gI
		I = yK
		J = gI
		K = gI
		L = gI
		goto d
	}
	PM = *(*int32)(unsafe.Add(a, uint32(oI)))
	if 1073741823 < PM {
		goto fM
	}
	PN = PM + -1
	*(*int32)(unsafe.Add(a, uint32(oI))) = PN
	if PN != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, oI)
	a = m.M
fM:
	PO = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < PO {
		goto fN
	}
	PP = PO + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = PP
	if PP != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
fN:
	Bz = m.G1
	aJD = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJD
	aJE = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[207])))
	PQ = 1
	aJF = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[208])))
	jW = Fn4923(m, aJE, b+48, PQ, aJF, PQ)
	a = m.M
	if jW == 0 {
		s = 1
		r = b
		t = 117
		goto b
	}
	PR = 117
	aJG = m.G1
	PS = *(*int32)(unsafe.Add(a, uint32(aJG)+uint32(_consts[206])))
	oJ = Fn4924(m, jW, PS)
	a = m.M
	if oJ == 0 {
		dC = jW
		dD = PR
		goto A
	}
	PT = 0
	aJH = m.G1
	aJI = *(*int32)(unsafe.Add(a, uint32(aJH)+uint32(_consts[1])))
	aJJ = m.Env.PyDict_SetItem(m, aJI, PS, oJ)
	a = m.M
	if !(PT <= aJJ) {
		gJ = 0
		z = e
		A = b
		y = jW
		B = gJ
		C = gJ
		D = oJ
		E = gJ
		F = gJ
		G = PT
		H = gJ
		I = PR
		J = gJ
		K = gJ
		L = gJ
		goto d
	}
	PU = *(*int32)(unsafe.Add(a, uint32(oJ)))
	if 1073741823 < PU {
		goto fO
	}
	PV = PU + -1
	*(*int32)(unsafe.Add(a, uint32(oJ))) = PV
	if PV != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, oJ)
	a = m.M
fO:
	PW = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < PW {
		goto fP
	}
	PX = PW + -1
	*(*int32)(unsafe.Add(a, uint32(jW))) = PX
	if PX != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
fP:
	yL = m.G1
	aJK = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJK
	aJL = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJL
	aJM = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[211])))
	aJN = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[212])))
	cV = Fn4923(m, aJM, b+48, 2, aJN, 1)
	a = m.M
	if cV == 0 {
		s = 1
		r = b
		t = 118
		goto b
	}
	PY = m.G1
	PZ = *(*int32)(unsafe.Add(a, uint32(PY)+uint32(_consts[210])))
	yM = 118
	P0 = *(*int32)(unsafe.Add(a, uint32(PY)+uint32(_consts[209])))
	oK = Fn4924(m, cV, P0)
	a = m.M
	if oK == 0 {
		dC = cV
		dD = yM
		goto A
	}
	P1 = 0
	aJO = m.G1
	aJP = *(*int32)(unsafe.Add(a, uint32(aJO)+uint32(_consts[1])))
	aJQ = m.Env.PyDict_SetItem(m, aJP, P0, oK)
	a = m.M
	if !(P1 <= aJQ) {
		gK = 0
		z = e
		A = b
		y = cV
		B = gK
		C = gK
		D = oK
		E = gK
		F = gK
		G = P1
		H = gK
		I = yM
		J = gK
		K = gK
		L = gK
		goto d
	}
	P2 = *(*int32)(unsafe.Add(a, uint32(oK)))
	if 1073741823 < P2 {
		goto fQ
	}
	P3 = P2 + -1
	*(*int32)(unsafe.Add(a, uint32(oK))) = P3
	if P3 != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, oK)
	a = m.M
fQ:
	oL = Fn4924(m, cV, PZ)
	a = m.M
	if oL == 0 {
		dC = cV
		dD = yM
		goto A
	}
	aJR = m.G1
	aJS = *(*int32)(unsafe.Add(a, uint32(aJR)+uint32(_consts[1])))
	aJT = m.Env.PyDict_SetItem(m, aJS, PZ, oL)
	a = m.M
	if !(0 <= aJT) {
		dH = 0
		z = e
		A = b
		y = cV
		B = dH
		C = dH
		D = oL
		E = dH
		F = dH
		G = dH
		H = dH
		I = yM
		J = dH
		K = dH
		L = dH
		goto d
	}
	P4 = *(*int32)(unsafe.Add(a, uint32(oL)))
	if 1073741823 < P4 {
		goto fR
	}
	P5 = P4 + -1
	*(*int32)(unsafe.Add(a, uint32(oL))) = P5
	if P5 != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, oL)
	a = m.M
fR:
	P6 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < P6 {
		goto fS
	}
	P7 = P6 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = P7
	if P7 != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
fS:
	aJU = m.G1
	aJV = *(*int32)(unsafe.Add(a, uint32(aJU)+uint32(_consts[63])))
	cW = Fn4925(m, aJV)
	a = m.M
	if cW == 0 {
		s = 1
		r = b
		t = 120
		goto b
	}
	aJW = m.G22
	if cW == aJW {
		goto fT
	}
	aJX = m.G21
	if cW == aJX {
		goto fT
	}
	aJY = m.G5
	if cW != aJY {
		goto qX
	}
fT:
	aJZ = m.G22
	Qa = base.B2i32(cW == aJZ)
	goto ee
qX:
	P8 = 0
	P9 = m.Env.PyObject_IsTrue(m, cW)
	a = m.M
	if P8 <= P9 {
		Qa = P9
		goto ee
	}
	Aj = cW
	Ak = P8
	Al = 120
	goto ai
aj:
	aKC = m.G1
	aKD = *(*int32)(unsafe.Add(a, uint32(aKC)+uint32(_consts[29])))
	gM = Fn4925(m, aKD)
	a = m.M
	if gM != 0 {
		goto qY
	}
	s = 1
	r = b
	t = 127
	goto b
qO:
	Qe = m.G1
	Qf = *(*int32)(unsafe.Add(a, uint32(Qe)+uint32(_consts[73])))
	yO = 121
	Qg = *(*int32)(unsafe.Add(a, uint32(Qe)+uint32(_consts[72])))
	oM = Fn4924(m, cX, Qg)
	a = m.M
	if oM == 0 {
		dC = cX
		dD = yO
		goto A
	}
	Qh = 0
	aJ4 = m.G1
	aJ5 = *(*int32)(unsafe.Add(a, uint32(aJ4)+uint32(_consts[1])))
	aJ6 = m.Env.PyDict_SetItem(m, aJ5, Qg, oM)
	a = m.M
	if !(Qh <= aJ6) {
		gL = 0
		z = e
		A = b
		y = cX
		B = gL
		C = gL
		D = oM
		E = gL
		F = gL
		G = Qh
		H = gL
		I = yO
		J = gL
		K = gL
		L = gL
		goto d
	}
	Qi = *(*int32)(unsafe.Add(a, uint32(oM)))
	if 1073741823 < Qi {
		goto fU
	}
	Qj = Qi + -1
	*(*int32)(unsafe.Add(a, uint32(oM))) = Qj
	if Qj != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, oM)
	a = m.M
fU:
	oN = Fn4924(m, cX, Qf)
	a = m.M
	if oN == 0 {
		dC = cX
		dD = yO
		goto A
	}
	aJ7 = m.G1
	aJ8 = *(*int32)(unsafe.Add(a, uint32(aJ7)+uint32(_consts[1])))
	aJ9 = m.Env.PyDict_SetItem(m, aJ8, Qf, oN)
	a = m.M
	if !(0 <= aJ9) {
		dI = 0
		z = e
		A = b
		y = cX
		B = dI
		C = dI
		D = oN
		E = dI
		F = dI
		G = dI
		H = dI
		I = yO
		J = dI
		K = dI
		L = dI
		goto d
	}
	Qk = *(*int32)(unsafe.Add(a, uint32(oN)))
	if 1073741823 < Qk {
		goto fV
	}
	Ql = Qk + -1
	*(*int32)(unsafe.Add(a, uint32(oN))) = Ql
	if Ql != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, oN)
	a = m.M
fV:
	Qm = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < Qm {
		goto fW
	}
	Qn = Qm + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = Qn
	if Qn != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
fW:
	BA = m.G1
	aKa = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aKa
	aKb = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[214])))
	aKc = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[215])))
	jX = Fn4923(m, aKb, b+48, 1, aKc, 2)
	a = m.M
	if jX == 0 {
		s = 1
		r = b
		t = 122
		goto b
	}
	Qo = 122
	aKd = m.G1
	Qp = *(*int32)(unsafe.Add(a, uint32(aKd)+uint32(_consts[213])))
	oO = Fn4924(m, jX, Qp)
	a = m.M
	if oO == 0 {
		dC = jX
		dD = Qo
		goto A
	}
	aKe = m.G1
	aKf = *(*int32)(unsafe.Add(a, uint32(aKe)+uint32(_consts[1])))
	aKg = m.Env.PyDict_SetItem(m, aKf, Qp, oO)
	a = m.M
	if !(0 <= aKg) {
		dJ = 0
		z = e
		A = b
		y = jX
		B = dJ
		C = dJ
		D = oO
		E = dJ
		F = dJ
		G = dJ
		H = dJ
		I = Qo
		J = dJ
		K = dJ
		L = dJ
		goto d
	}
	Qq = *(*int32)(unsafe.Add(a, uint32(oO)))
	if 1073741823 < Qq {
		goto fX
	}
	Qr = Qq + -1
	*(*int32)(unsafe.Add(a, uint32(oO))) = Qr
	if Qr != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, oO)
	a = m.M
fX:
	Qs = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < Qs {
		goto fY
	}
	Qt = Qs + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = Qt
	if Qt != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
fY:
	BB = m.G1
	aKh = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aKh
	aKi = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[62])))
	aKj = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[217])))
	jY = Fn4923(m, aKi, b+48, 1, aKj, 2)
	a = m.M
	if jY == 0 {
		s = 1
		r = b
		t = 123
		goto b
	}
	Qu = 123
	aKk = m.G1
	Qv = *(*int32)(unsafe.Add(a, uint32(aKk)+uint32(_consts[216])))
	oP = Fn4924(m, jY, Qv)
	a = m.M
	if oP == 0 {
		dC = jY
		dD = Qu
		goto A
	}
	aKl = m.G1
	aKm = *(*int32)(unsafe.Add(a, uint32(aKl)+uint32(_consts[1])))
	aKn = m.Env.PyDict_SetItem(m, aKm, Qv, oP)
	a = m.M
	if !(0 <= aKn) {
		dK = 0
		z = e
		A = b
		y = jY
		B = dK
		C = dK
		D = oP
		E = dK
		F = dK
		G = dK
		H = dK
		I = Qu
		J = dK
		K = dK
		L = dK
		goto d
	}
	Qw = *(*int32)(unsafe.Add(a, uint32(oP)))
	if 1073741823 < Qw {
		goto fZ
	}
	Qx = Qw + -1
	*(*int32)(unsafe.Add(a, uint32(oP))) = Qx
	if Qx != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, oP)
	a = m.M
fZ:
	Qy = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < Qy {
		goto f0
	}
	Qz = Qy + -1
	*(*int32)(unsafe.Add(a, uint32(jY))) = Qz
	if Qz != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, jY)
	a = m.M
f0:
	BC = m.G1
	aKo = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aKo
	aKp = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[219])))
	QA = 1
	aKq = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[220])))
	jZ = Fn4923(m, aKp, b+48, QA, aKq, QA)
	a = m.M
	if jZ == 0 {
		s = 1
		r = b
		t = 124
		goto b
	}
	QB = 124
	aKr = m.G1
	QC = *(*int32)(unsafe.Add(a, uint32(aKr)+uint32(_consts[218])))
	oQ = Fn4924(m, jZ, QC)
	a = m.M
	if oQ == 0 {
		dC = jZ
		dD = QB
		goto A
	}
	aKs = m.G1
	aKt = *(*int32)(unsafe.Add(a, uint32(aKs)+uint32(_consts[1])))
	aKu = m.Env.PyDict_SetItem(m, aKt, QC, oQ)
	a = m.M
	if !(0 <= aKu) {
		dL = 0
		z = e
		A = b
		y = jZ
		B = dL
		C = dL
		D = oQ
		E = dL
		F = dL
		G = dL
		H = dL
		I = QB
		J = dL
		K = dL
		L = dL
		goto d
	}
	QD = *(*int32)(unsafe.Add(a, uint32(oQ)))
	if 1073741823 < QD {
		goto f1
	}
	QE = QD + -1
	*(*int32)(unsafe.Add(a, uint32(oQ))) = QE
	if QE != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, oQ)
	a = m.M
f1:
	QF = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < QF {
		goto f2
	}
	QG = QF + -1
	*(*int32)(unsafe.Add(a, uint32(jZ))) = QG
	if QG != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, jZ)
	a = m.M
f2:
	BD = m.G1
	aKv = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aKv
	aKw = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[207])))
	QH = 1
	aKx = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[208])))
	j0 = Fn4923(m, aKw, b+48, QH, aKx, QH)
	a = m.M
	if j0 == 0 {
		s = 1
		r = b
		t = 125
		goto b
	}
	QI = 125
	aKy = m.G1
	QJ = *(*int32)(unsafe.Add(a, uint32(aKy)+uint32(_consts[221])))
	oR = Fn4924(m, j0, QJ)
	a = m.M
	if oR == 0 {
		dC = j0
		dD = QI
		goto A
	}
	aKz = m.G1
	aKA = *(*int32)(unsafe.Add(a, uint32(aKz)+uint32(_consts[1])))
	aKB = m.Env.PyDict_SetItem(m, aKA, QJ, oR)
	a = m.M
	if !(0 <= aKB) {
		dM = 0
		z = e
		A = b
		y = j0
		B = dM
		C = dM
		D = oR
		E = dM
		F = dM
		G = dM
		H = dM
		I = QI
		J = dM
		K = dM
		L = dM
		goto d
	}
	QK = *(*int32)(unsafe.Add(a, uint32(oR)))
	if 1073741823 < QK {
		goto f3
	}
	QL = QK + -1
	*(*int32)(unsafe.Add(a, uint32(oR))) = QL
	if QL != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, oR)
	a = m.M
f3:
	QM = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < QM {
		goto aj
	}
	QN = QM + -1
	*(*int32)(unsafe.Add(a, uint32(j0))) = QN
	if QN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, j0)
	a = m.M
	goto aj
qY:
	aKE = m.G1
	QO = *(*int32)(unsafe.Add(a, uint32(aKE)+uint32(_consts[222])))
	aKF = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	QP = *(*int32)(unsafe.Add(a, uint32(aKF)+72))
	if QP == 0 {
		goto qZ
	}
	aKG = m.T0[QP].(func(*base.Module, int32, int32) int32)(m, gM, QO)
	a = m.M
	j1 = aKG
q0:
	if j1 != 0 {
		goto q1
	}
	Aj = gM
	Ak = 0
	Al = 127
	goto ai
qZ:
	aKH = m.Env.PyObject_GetAttr(m, gM, QO)
	a = m.M
	j1 = aKH
	goto q0
q1:
	QQ = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < QQ {
		goto f4
	}
	QR = QQ + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = QR
	if QR != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
f4:
	BE = 0
	aKI = m.G1
	aKJ = *(*int32)(unsafe.Add(a, uint32(aKI)+uint32(_consts[223])))
	aKK = m.Env.PyObject_RichCompare(m, j1, aKJ, int32(5))
	a = m.M
	QS = Fn4926(m, aKK)
	a = m.M
	if BE <= QS {
		goto q2
	}
	qV = j1
	qW = 127
	qX = BE
R:
	GT = qV
	GU = qW
	GV = 0
	GW = qX
f5:
	qY = GT
	qZ = 0
	q0 = GU
	q1 = GV
	q2 = GW
S:
	azo = qY
	azp = qZ
	azq = q0
	azr = 0
	azs = q1
	azt = q2
q3:
	w7 = 0
	N = e
	O = b
	P = w7
	Q = w7
	R = azo
	S = w7
	T = w7
	U = azp
	V = w7
	W = azq
	X = azr
	Y = azs
	Z = azt
	goto e
q2:
	QT = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < QT {
		goto f6
	}
	QU = QT + -1
	*(*int32)(unsafe.Add(a, uint32(j1))) = QU
	if QU != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, j1)
	a = m.M
f6:
	if QS == 0 {
		goto ak
	}
	QV = m.G1
	aKL = *(*int32)(unsafe.Add(a, uint32(QV)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aKL
	BF = 0
	aKM = *(*int32)(unsafe.Add(a, uint32(QV)+uint32(_consts[225])))
	j2 = Fn4923(m, aKM, b+48, 1, BF, BF)
	a = m.M
	if j2 != 0 {
		goto q4
	}
	s = 1
	r = b
	t = 128
	goto b
f7:
	GS = 0
	azv = azk
	azw = GS
	azx = azl
	azy = azm
	azz = GS
	azA = GS
	azB = azn
	goto d6
ak:
	aKR = m.G1
	aKS = *(*int32)(unsafe.Add(a, uint32(aKR)+uint32(_consts[29])))
	gN = Fn4925(m, aKS)
	a = m.M
	if gN != 0 {
		goto q5
	}
	s = 1
	r = b
	t = 130
	goto b
q4:
	aKN = m.G1
	QW = *(*int32)(unsafe.Add(a, uint32(aKN)+uint32(_consts[224])))
	oS = Fn4924(m, j2, QW)
	a = m.M
	if oS == 0 {
		GT = j2
		GU = 128
		GV = BF
		GW = 0
		goto f5
	}
	QX = 0
	aKO = m.G1
	aKP = *(*int32)(unsafe.Add(a, uint32(aKO)+uint32(_consts[1])))
	aKQ = m.Env.PyDict_SetItem(m, aKP, QW, oS)
	a = m.M
	if !(QX <= aKQ) {
		azk = oS
		azl = QX
		azm = j2
		azn = 128
		goto f7
	}
	QY = *(*int32)(unsafe.Add(a, uint32(oS)))
	if 1073741823 < QY {
		goto f8
	}
	QZ = QY + -1
	*(*int32)(unsafe.Add(a, uint32(oS))) = QZ
	if QZ != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, oS)
	a = m.M
f8:
	Q0 = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < Q0 {
		goto ak
	}
	Q1 = Q0 + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = Q1
	if Q1 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
	goto ak
q5:
	aKT = m.G1
	Q2 = *(*int32)(unsafe.Add(a, uint32(aKT)+uint32(_consts[222])))
	aKU = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	Q3 = *(*int32)(unsafe.Add(a, uint32(aKU)+72))
	if Q3 == 0 {
		goto q6
	}
	aKV = m.T0[Q3].(func(*base.Module, int32, int32) int32)(m, gN, Q2)
	a = m.M
	j3 = aKV
q7:
	if j3 == 0 {
		azi = gN
		azj = BE
		goto f9
	}
	Q4 = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < Q4 {
		goto ga
	}
	Q5 = Q4 + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = Q5
	if Q5 != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
ga:
	aKX = m.G1
	aKY = *(*int32)(unsafe.Add(a, uint32(aKX)+uint32(_consts[226])))
	oT = m.Env.PyObject_RichCompare(m, j3, aKY, int32(5))
	a = m.M
	if oT != 0 {
		goto q8
	}
	Aj = j3
	Ak = 0
	Al = 130
	goto ai
q6:
	aKW = m.Env.PyObject_GetAttr(m, gN, Q2)
	a = m.M
	j3 = aKW
	goto q7
f9:
	qV = azi
	qW = 130
	qX = azj
	goto R
q8:
	Q6 = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < Q6 {
		goto gb
	}
	Q7 = Q6 + -1
	*(*int32)(unsafe.Add(a, uint32(j3))) = Q7
	if Q7 != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, j3)
	a = m.M
gb:
	BG = 0
	Q8 = m.G1
	aKZ = *(*int32)(unsafe.Add(a, uint32(Q8)+uint32(_consts[1])))
	aK0 = *(*int32)(unsafe.Add(a, uint32(Q8)+uint32(_consts[227])))
	aK1 = m.Env.PyDict_SetItem(m, aKZ, aK0, oT)
	a = m.M
	if aK1 < BG {
		azi = oT
		azj = BG
		goto f9
	}
	Q9 = *(*int32)(unsafe.Add(a, uint32(oT)))
	if 1073741823 < Q9 {
		goto gc
	}
	Ra = Q9 + -1
	*(*int32)(unsafe.Add(a, uint32(oT))) = Ra
	if Ra != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, oT)
	a = m.M
gc:
	aK2 = m.G1
	aK3 = *(*int32)(unsafe.Add(a, uint32(aK2)+uint32(_consts[166])))
	j4 = Fn4925(m, aK3)
	a = m.M
	if j4 == 0 {
		s = 1
		r = b
		t = 132
		goto b
	}
	aK4 = m.G1
	aK5 = *(*int32)(unsafe.Add(a, uint32(aK4)+uint32(_consts[228])))
	oU = Fn4925(m, aK5)
	a = m.M
	if oU == 0 {
		azg = j4
		azh = BG
		goto gd
	}
	j5 = Fn4927(m, j4, oU)
	a = m.M
	if j5 != 0 {
		goto q9
	}
	azk = oU
	azl = 0
	azm = j4
	azn = 132
	goto f7
gd:
	qV = azg
	qW = 132
	qX = azh
	goto R
q9:
	Rb = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < Rb {
		goto ge
	}
	Rc = Rb + -1
	*(*int32)(unsafe.Add(a, uint32(j4))) = Rc
	if Rc != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, j4)
	a = m.M
ge:
	Rd = *(*int32)(unsafe.Add(a, uint32(oU)))
	if 1073741823 < Rd {
		goto gf
	}
	Re = Rd + -1
	*(*int32)(unsafe.Add(a, uint32(oU))) = Re
	if Re != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, oU)
	a = m.M
gf:
	aK6 = m.G1
	aK7 = *(*int32)(unsafe.Add(a, uint32(aK6)+uint32(_consts[163])))
	oV = Fn4925(m, aK7)
	a = m.M
	if oV != 0 {
		goto ra
	}
	z6 = 0
	z7 = 132
	z8 = j5
aT:
	z9 = 0
	ayY = z9
	ayZ = z6
	ay0 = z9
	ay1 = z9
	ay2 = z9
	ay3 = z7
	ay4 = z8
rb:
	GM = 0
	cu = e
	cv = b
	cw = ayY
	cx = ayZ
	cy = ay0
	cz = ay1
	cA = GM
	cB = ay2
	cC = ay3
	cD = GM
	cE = GM
	cF = ay4
	goto D
aU:
	qU = 0
	cu = e
	cv = b
	cw = qU
	cx = GO
	cy = qU
	cz = qU
	cA = GP
	cB = qU
	cC = GQ
	cD = qU
	cE = qU
	cF = GR
	goto D
al:
	qT = 0
	xy = e
	xz = b
	xA = qT
	xB = qT
	xC = qT
	xD = qT
	xE = Ag
	xF = qT
	xG = Ah
	xH = qT
	xI = Ai
	goto dz
gg:
	qS = 0
	N = e
	O = b
	P = qS
	Q = qS
	R = azc
	S = qS
	T = qS
	U = azd
	V = qS
	W = 135
	X = qS
	Y = aze
	Z = azf
	goto e
am:
	azc = Ad
	azd = 0
	aze = Ae
	azf = Af
	goto gg
gh:
	Ad = gO
	Ae = 0
	Af = azb
	goto am
x:
	aza = 0
	f = e
	g = b
	h = bF
	i = bG
	j = bH
	k = aza
	l = bI
	n = bJ
	o = bK
	p = aza
	goto a
an:
	GN = 0
	bF = GN
	bG = Aa
	bH = GN
	bI = Ab
	bJ = GN
	bK = Ac
	goto x
gi:
	w6 = 0
	cu = e
	cv = b
	cw = w6
	cx = ay5
	cy = w6
	cz = w6
	cA = ay6
	cB = w6
	cC = ay7
	cD = w6
	cE = ay8
	cF = ay9
	goto D
ra:
	oW = Fn4927(m, j5, oV)
	a = m.M
	if oW != 0 {
		goto rc
	}
	j6 = 0
	axv = oV
	axw = j6
	axx = j6
	axy = j6
	axz = j6
	axA = j6
	axB = j6
	axC = 132
	axD = j6
	axE = j5
rd:
	axF = 0
	z = e
	A = b
	y = axv
	B = axw
	C = axx
	D = axF
	E = axy
	F = axz
	G = axA
	H = axB
	I = axC
	J = axD
	K = axF
	L = axE
	goto d
gj:
	qV = ayW
	qW = 140
	qX = ayX
	goto R
gk:
	qY = ayV
	qZ = gR
	q0 = 140
	q1 = 0
	q2 = b8
	goto S
gl:
	qV = ayT
	qW = 142
	qX = ayU
	goto R
gm:
	s = 1
	r = b
	t = 143
	goto b
gn:
	s = 1
	r = b
	t = 144
	goto b
gp:
	GL = 0
	azo = ayR
	azp = GL
	azq = ayS
	azr = yQ
	azs = GL
	azt = GL
	goto q3
gq:
	w5 = 0
	N = e
	O = b
	P = w5
	Q = w5
	R = a2
	S = w5
	T = w5
	U = ayP
	V = w5
	W = 159
	X = yQ
	Y = ayQ
	Z = a3
	goto e
gr:
	w4 = 0
	N = e
	O = b
	P = w4
	Q = w4
	R = a2
	S = w4
	T = w4
	U = ayO
	V = w4
	W = 160
	X = yQ
	Y = aX
	Z = a3
	goto e
gs:
	z = e
	A = b
	y = aY
	B = ayL
	C = bs
	D = a2
	E = bB
	F = bk
	G = bA
	H = ayM
	I = ayN
	J = a4
	K = aX
	L = a3
	goto d
F:
	ayL = 0
	ayM = ar
	ayN = 149
	goto gs
aV:
	ayK = 0
	z = e
	A = b
	y = aY
	B = ayK
	C = bs
	D = ayK
	E = bB
	F = bk
	G = bA
	H = ar
	I = 149
	J = a4
	K = aX
	L = a3
	goto d
gt:
	f = e
	g = b
	h = ayH
	i = bs
	j = bB
	k = ayI
	l = bA
	n = ar
	o = ayJ
	p = 0
	goto a
aW:
	ayG = 0
	aB = e
	aC = b
	aD = ayG
	aE = dO
	aF = ayG
	aG = 171
	goto q
aX:
	mU = e
	mV = b
	mW = 0
	mX = dP
	mY = 175
	goto af
gu:
	s = 1
	r = b
	t = 189
	goto b
t:
	ayF = 0
	f = e
	g = b
	h = bb
	i = ayF
	j = bc
	k = bd
	l = be
	n = bf
	o = bg
	p = ayF
	goto a
g:
	bb = ak
	bc = 0
	bd = al
	be = am
	bf = an
	bg = ao
	goto t
c:
	ayE = 0
	ak = ayE
	al = u
	am = v
	an = ayE
	ao = w
	goto g
r:
	ayD = 0
	ak = ayD
	al = aZ
	am = a0
	an = ayD
	ao = a1
	goto g
aY:
	aZ = 0
	a0 = bl
	a1 = pv
	goto r
G:
	bF = mO
	bG = 0
	bH = mP
	bI = mQ
	bJ = mR
	bK = mS
	goto x
aZ:
	qR = 0
	f = e
	g = b
	h = qR
	i = qR
	j = qR
	k = qR
	l = b9
	n = qR
	o = 214
	p = qR
	goto a
ao:
	ayC = 0
	aB = e
	aC = b
	aD = ayC
	aE = cY
	aF = ayC
	aG = 231
	goto q
a0:
	qQ = 0
	f = e
	g = b
	h = qQ
	i = qQ
	j = qQ
	k = qQ
	l = ca
	n = qQ
	o = 258
	p = qQ
	goto a
ap:
	ayB = 0
	aB = e
	aC = b
	aD = ayB
	aE = cZ
	aF = ayB
	aG = 264
	goto q
gv:
	qP = 0
	f = e
	g = b
	h = qP
	i = qP
	j = qP
	k = qP
	l = c0
	n = qP
	o = 302
	p = qP
	goto a
gw:
	ayA = 0
	b1 = e
	b2 = b
	b3 = ayA
	b4 = ayx
	b5 = ayy
	b6 = ayA
	b7 = ayz
	goto B
a1:
	ayx = GJ
	ayy = 0
	ayz = GK
	goto gw
T:
	ayw = 0
	aB = e
	aC = b
	aD = ayw
	aE = cb
	aF = ayw
	aG = 318
	goto q
gx:
	f = e
	g = b
	h = ayt
	i = ha
	j = km
	k = 0
	l = pI
	n = ayu
	o = ayv
	p = 0
	goto a
a2:
	z5 = 0
	rl = e
	rm = b
	rn = z5
	ro = z5
	rp = z5
	rq = dQ
	rr = z5
	rs = 361
	goto aP
gy:
	ays = 0
	f = e
	g = b
	h = ayq
	i = ays
	j = ayr
	k = dR
	l = bN
	n = bm
	o = yX
	p = ays
	goto a
a3:
	ayp = 0
	bb = ayp
	bc = dT
	bd = d
	be = c
	bf = ayp
	bg = 396
	goto t
U:
	ayo = 0
	bb = ayo
	bc = cc
	bd = d
	be = c
	bf = ayo
	bg = 408
	goto t
V:
	ayn = 0
	f = e
	g = b
	h = w0
	i = ayn
	j = ayn
	k = d
	l = c
	n = w1
	o = w2
	p = w3
	goto a
H:
	w0 = 0
	w1 = q
	w2 = mM
	w3 = mN
	goto V
a4:
	GI = 0
	cu = e
	cv = b
	cw = GI
	cx = GI
	cy = GI
	cz = d
	cA = c
	cB = q
	cC = GE
	cD = GF
	cE = GG
	cF = GH
	goto D
h:
	w0 = 0
	w1 = q
	w2 = ap
	w3 = aq
	goto V
gz:
	ap = 426
	aq = 0
	goto h
gA:
	aym = 0
	aa = ayh
	ab = ayi
	ac = aym
	ad = ayj
	ae = d
	af = c
	ag = ayk
	ah = ayl
	ai = aym
	goto f
gB:
	ayh = ayd
	ayi = aye
	ayj = 0
	ayk = ayf
	ayl = ayg
	goto gA
gC:
	ayd = ayb
	aye = 0
	ayf = q
	ayg = ayc
	goto gB
gD:
	aya = 0
	N = e
	O = b
	P = aya
	Q = ax4
	R = ax5
	S = aya
	T = d
	U = c
	V = q
	W = ax6
	X = ax7
	Y = ax8
	Z = ax9
	goto e
gE:
	ap = 429
	aq = 0
	goto h
gF:
	GD = 0
	N = e
	O = b
	P = GD
	Q = GD
	R = p1
	S = GD
	T = d
	U = c
	V = q
	W = 433
	X = c2
	Y = ax2
	Z = ax3
	goto e
gG:
	ax1 = 0
	ax2 = ax1
	ax3 = ax1
	goto gF
a5:
	ax0 = 0
	aa = Gz
	ab = GA
	ac = ax0
	ad = ax0
	ae = d
	af = c
	ag = q
	ah = GB
	ai = GC
	goto f
u:
	Gz = a8
	GA = 0
	GB = a9
	GC = ba
	goto a5
gH:
	Gy = 0
	N = e
	O = b
	P = Gy
	Q = Gy
	R = p8
	S = dU
	T = d
	U = c
	V = q
	W = 436
	X = Gy
	Y = axY
	Z = axZ
	goto e
gI:
	axX = 0
	axY = axX
	axZ = axX
	goto gH
gJ:
	Gx = 0
	N = e
	O = b
	P = Gx
	Q = Gx
	R = qf
	S = Gx
	T = d
	U = c
	V = q
	W = 439
	X = dV
	Y = axV
	Z = axW
	goto e
gK:
	axU = 0
	axV = axU
	axW = axU
	goto gJ
a6:
	axT = 0
	aa = Gq
	ab = Gr
	ac = axT
	ad = Gs
	ae = Gt
	af = Gu
	ag = Gv
	ah = Gw
	ai = axT
	goto f
gL:
	Gq = ko
	Gr = axR
	Gs = c3
	Gt = d
	Gu = c
	Gv = q
	Gw = axS
	goto a6
gM:
	ap = 441
	aq = 0
	goto h
m:
	ak = 0
	al = d
	am = c
	an = q
	ao = aA
	goto g
aq:
	w0 = 0
	w1 = q
	w2 = z3
	w3 = z4
	goto V
L:
	a8 = qN
	a9 = 425
	ba = qO
	goto u
gN:
	Gq = axL
	Gr = axM
	Gs = 0
	Gt = axN
	Gu = axO
	Gv = axP
	Gw = axQ
	goto a6
W:
	axL = wY
	axM = 0
	axN = d
	axO = c
	axP = q
	axQ = wZ
	goto gN
gO:
	qM = 0
	z = e
	A = b
	y = c4
	B = qM
	C = qM
	D = kp
	E = qM
	F = d
	G = c
	H = q
	I = y3
	J = qM
	K = qM
	L = qM
	goto d
X:
	wY = wX
	wZ = 425
	goto W
gP:
	Gp = 0
	xd = axG
	xe = axH
	xf = Gp
	xg = Gp
	xh = d
	xi = c
	xj = axI
	xk = axJ
	xl = Gp
	xm = axK
	goto ad
o:
	axG = aI
	axH = 0
	axI = q
	axJ = aJ
	axK = aK
	goto gP
p:
	ak = 0
	al = d
	am = c
	an = q
	ao = aH
	goto g
j:
	ak = 0
	al = d
	am = c
	an = x
	ao = au
	goto g
I:
	axG = mJ
	axH = 0
	axI = x
	axJ = mK
	axK = mL
	goto gP
rc:
	Rf = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < Rf {
		goto gQ
	}
	Rg = Rf + -1
	*(*int32)(unsafe.Add(a, uint32(j5))) = Rg
	if Rg != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, j5)
	a = m.M
gQ:
	Rh = *(*int32)(unsafe.Add(a, uint32(oV)))
	if 1073741823 < Rh {
		goto gR
	}
	Ri = Rh + -1
	*(*int32)(unsafe.Add(a, uint32(oV))) = Ri
	if Ri != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, oV)
	a = m.M
gR:
	Rj = 0
	Rk = m.G1
	aK8 = *(*int32)(unsafe.Add(a, uint32(Rk)+uint32(_consts[1])))
	aK9 = *(*int32)(unsafe.Add(a, uint32(Rk)+uint32(_consts[229])))
	aLa = m.Env.PyDict_SetItem(m, aK8, aK9, oW)
	a = m.M
	if aLa < Rj {
		azg = oW
		azh = Rj
		goto gd
	}
	Rl = *(*int32)(unsafe.Add(a, uint32(oW)))
	if 1073741823 < Rl {
		goto gS
	}
	Rm = Rl + -1
	*(*int32)(unsafe.Add(a, uint32(oW))) = Rm
	if Rm != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, oW)
	a = m.M
gS:
	aLb = m.G1
	aLc = *(*int32)(unsafe.Add(a, uint32(aLb)+uint32(_consts[69])))
	j7 = Fn4925(m, aLc)
	a = m.M
	if j7 == 0 {
		s = 1
		r = b
		t = 133
		goto b
	}
	aLd = m.G1
	aLe = *(*int32)(unsafe.Add(a, uint32(aLd)+uint32(_consts[229])))
	oX = Fn4925(m, aLe)
	a = m.M
	if oX == 0 {
		z6 = 0
		z7 = 133
		z8 = j7
		goto aT
	}
	Rn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Rn
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oX
	Ro = m.G1
	aLf = *(*int32)(unsafe.Add(a, uint32(Ro)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aLf
	j8 = *(*int32)(unsafe.Add(a, uint32(Ro)+uint32(_consts[231])))
	if j8 != 0 {
		goto re
	}
	Rx = oX
	Ry = j7
rf:
	oZ = 0
	q9 = e
	ra = b
	rb = oZ
	rc = oZ
	rd = oZ
	re = oZ
	rf = Rn
	rg = oZ
	rh = 133
	ri = oZ
	rj = Rx
	rk = Ry
	goto ae
rg:
	yP = 0
	Rz = m.G1
	aLg = *(*int32)(unsafe.Add(a, uint32(Rz)+uint32(_consts[1])))
	aLh = *(*int32)(unsafe.Add(a, uint32(Rz)+uint32(_consts[230])))
	aLi = m.Env.PyDict_SetItem(m, aLg, aLh, oY)
	a = m.M
	if yP <= aLi {
		goto rh
	}
	GT = oY
	GU = 133
	GV = yP
	GW = 0
	goto f5
re:
	Rp = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < Rp {
		goto ri
	}
	*(*int32)(unsafe.Add(a, uint32(j8))) = Rp + 1
ri:
	oY = m.Env.PyObject_Vectorcall(m, j7, b+52, int32(-2147483647), j8)
	a = m.M
	Rq = *(*int32)(unsafe.Add(a, uint32(oX)))
	if 1073741823 < Rq {
		goto gT
	}
	Rr = Rq + -1
	*(*int32)(unsafe.Add(a, uint32(oX))) = Rr
	if Rr != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, oX)
	a = m.M
gT:
	Rs = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < Rs {
		goto gU
	}
	Rt = Rs + -1
	*(*int32)(unsafe.Add(a, uint32(j8))) = Rt
	if Rt != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, j8)
	a = m.M
gU:
	Ru = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < Ru {
		goto gV
	}
	Rv = Ru + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = Rv
	if Rv != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
gV:
	if oY != 0 {
		goto rg
	}
	Rw = 0
	Rx = Rw
	Ry = Rw
	goto rf
rh:
	RA = *(*int32)(unsafe.Add(a, uint32(oY)))
	if 1073741823 < RA {
		goto gW
	}
	RB = RA + -1
	*(*int32)(unsafe.Add(a, uint32(oY))) = RB
	if RB != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, oY)
	a = m.M
gW:
	aLj = m.G1
	aLk = *(*int32)(unsafe.Add(a, uint32(aLj)+uint32(_consts[162])))
	j9 = Fn4925(m, aLk)
	a = m.M
	if j9 == 0 {
		s = 1
		r = b
		t = 135
		goto b
	}
	aLl = m.G1
	aLm = *(*int32)(unsafe.Add(a, uint32(aLl)+uint32(_consts[166])))
	o0 = Fn4925(m, aLm)
	a = m.M
	if o0 == 0 {
		Ad = j9
		Ae = yP
		Af = 0
		goto am
	}
	dN = Fn4928(m, j9, o0)
	a = m.M
	if dN == 0 {
		Ad = j9
		Ae = yP
		Af = o0
		goto am
	}
	RC = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < RC {
		goto gX
	}
	RD = RC + -1
	*(*int32)(unsafe.Add(a, uint32(j9))) = RD
	if RD != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, j9)
	a = m.M
gX:
	RE = *(*int32)(unsafe.Add(a, uint32(o0)))
	if 1073741823 < RE {
		goto gY
	}
	RF = RE + -1
	*(*int32)(unsafe.Add(a, uint32(o0))) = RF
	if RF != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, o0)
	a = m.M
gY:
	aLn = m.G1
	aLo = *(*int32)(unsafe.Add(a, uint32(aLn)+uint32(_consts[162])))
	ka = Fn4925(m, aLo)
	a = m.M
	if ka == 0 {
		Aa = 0
		Ab = dN
		Ac = 135
		goto an
	}
	aLp = m.G1
	aLq = *(*int32)(unsafe.Add(a, uint32(aLp)+uint32(_consts[228])))
	o1 = Fn4925(m, aLq)
	a = m.M
	if o1 == 0 {
		GO = 0
		GP = dN
		GQ = 135
		GR = ka
		goto aU
	}
	o2 = Fn4928(m, ka, o1)
	a = m.M
	if o2 == 0 {
		qY = o1
		qZ = dN
		q0 = 135
		q1 = 0
		q2 = ka
		goto S
	}
	RG = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < RG {
		goto gZ
	}
	RH = RG + -1
	*(*int32)(unsafe.Add(a, uint32(ka))) = RH
	if RH != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, ka)
	a = m.M
gZ:
	RI = *(*int32)(unsafe.Add(a, uint32(o1)))
	if 1073741823 < RI {
		goto g0
	}
	RJ = RI + -1
	*(*int32)(unsafe.Add(a, uint32(o1))) = RJ
	if RJ != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, o1)
	a = m.M
g0:
	gO = Fn4927(m, dN, o2)
	a = m.M
	if gO == 0 {
		Ag = dN
		Ah = 135
		Ai = o2
		goto al
	}
	RK = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < RK {
		goto g1
	}
	RL = RK + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = RL
	if RL != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
g1:
	RM = *(*int32)(unsafe.Add(a, uint32(o2)))
	if 1073741823 < RM {
		goto g2
	}
	RN = RM + -1
	*(*int32)(unsafe.Add(a, uint32(o2))) = RN
	if RN != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, o2)
	a = m.M
g2:
	aLr = m.G1
	aLs = *(*int32)(unsafe.Add(a, uint32(aLr)+uint32(_consts[162])))
	kb = Fn4925(m, aLs)
	a = m.M
	if kb == 0 {
		azb = 0
		goto gh
	}
	aLt = m.G1
	aLu = *(*int32)(unsafe.Add(a, uint32(aLt)+uint32(_consts[163])))
	o3 = Fn4925(m, aLu)
	a = m.M
	if o3 == 0 {
		Ad = gO
		Ae = kb
		Af = 0
		goto am
	}
	o4 = Fn4928(m, kb, o3)
	a = m.M
	if o4 == 0 {
		azc = gO
		azd = o3
		aze = kb
		azf = 0
		goto gg
	}
	RO = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < RO {
		goto g3
	}
	RP = RO + -1
	*(*int32)(unsafe.Add(a, uint32(kb))) = RP
	if RP != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, kb)
	a = m.M
g3:
	RQ = *(*int32)(unsafe.Add(a, uint32(o3)))
	if 1073741823 < RQ {
		goto g4
	}
	RR = RQ + -1
	*(*int32)(unsafe.Add(a, uint32(o3))) = RR
	if RR != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, o3)
	a = m.M
g4:
	o5 = Fn4927(m, gO, o4)
	a = m.M
	if o5 == 0 {
		azb = o4
		goto gh
	}
	RS = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < RS {
		goto g5
	}
	RT = RS + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = RT
	if RT != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
g5:
	RU = *(*int32)(unsafe.Add(a, uint32(o4)))
	if 1073741823 < RU {
		goto g6
	}
	RV = RU + -1
	*(*int32)(unsafe.Add(a, uint32(o4))) = RV
	if RV != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, o4)
	a = m.M
g6:
	RW = 0
	RX = m.G1
	aLv = *(*int32)(unsafe.Add(a, uint32(RX)+uint32(_consts[1])))
	aLw = *(*int32)(unsafe.Add(a, uint32(RX)+uint32(_consts[232])))
	aLx = m.Env.PyDict_SetItem(m, aLv, aLw, o5)
	a = m.M
	if !(RW <= aLx) {
		Aa = RW
		Ab = o5
		Ac = 134
		goto an
	}
	RY = *(*int32)(unsafe.Add(a, uint32(o5)))
	if 1073741823 < RY {
		goto g7
	}
	RZ = RY + -1
	*(*int32)(unsafe.Add(a, uint32(o5))) = RZ
	if RZ != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, o5)
	a = m.M
g7:
	aLy = m.G1
	aLz = *(*int32)(unsafe.Add(a, uint32(aLy)+uint32(_consts[104])))
	o6 = Fn4925(m, aLz)
	a = m.M
	if o6 == 0 {
		s = 1
		r = b
		t = 138
		goto b
	}
	BH = 0
	R0 = m.G1
	aLA = *(*int32)(unsafe.Add(a, uint32(R0)+uint32(_consts[1])))
	aLB = *(*int32)(unsafe.Add(a, uint32(R0)+uint32(_consts[233])))
	aLC = m.Env.PyDict_SetItem(m, aLA, aLB, o6)
	a = m.M
	if !(BH <= aLC) {
		Aa = BH
		Ab = o6
		Ac = 138
		goto an
	}
	R1 = *(*int32)(unsafe.Add(a, uint32(o6)))
	if 1073741823 < R1 {
		goto g8
	}
	R2 = R1 + -1
	*(*int32)(unsafe.Add(a, uint32(o6))) = R2
	if R2 != 0 {
		goto g8
	}
	m.Env.X_Py_Dealloc(m, o6)
	a = m.M
g8:
	aLD = m.G1
	aLE = *(*int32)(unsafe.Add(a, uint32(aLD)+uint32(_consts[32])))
	bM = Fn4925(m, aLE)
	a = m.M
	if bM == 0 {
		s = 1
		r = b
		t = 139
		goto b
	}
	aLF = m.G1
	aLG = *(*int32)(unsafe.Add(a, uint32(aLF)+uint32(_consts[64])))
	kc = Fn4925(m, aLG)
	a = m.M
	if kc == 0 {
		Aa = BH
		Ab = bM
		Ac = 139
		goto an
	}
	aLH = m.G1
	aLI = *(*int32)(unsafe.Add(a, uint32(aLH)+uint32(_consts[233])))
	o7 = Fn4925(m, aLI)
	a = m.M
	if o7 == 0 {
		GO = 0
		GP = bM
		GQ = 139
		GR = kc
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kc
	gP = Fn4929(m, b+48, 2)
	a = m.M
	if gP == 0 {
		qY = o7
		qZ = bM
		q0 = 139
		q1 = 0
		q2 = kc
		goto S
	}
	R3 = *(*int32)(unsafe.Add(a, uint32(kc)))
	if 1073741823 < R3 {
		goto g9
	}
	R4 = R3 + -1
	*(*int32)(unsafe.Add(a, uint32(kc))) = R4
	if R4 != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, kc)
	a = m.M
g9:
	R5 = *(*int32)(unsafe.Add(a, uint32(o7)))
	if 1073741823 < R5 {
		goto ha
	}
	R6 = R5 + -1
	*(*int32)(unsafe.Add(a, uint32(o7))) = R6
	if R6 != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, o7)
	a = m.M
ha:
	aLJ = m.G1
	aLK = *(*int32)(unsafe.Add(a, uint32(aLJ)+uint32(_consts[87])))
	gQ = Fn4925(m, aLK)
	a = m.M
	if gQ == 0 {
		Ag = bM
		Ah = 139
		Ai = gP
		goto al
	}
	aLL = m.G1
	R7 = *(*int32)(unsafe.Add(a, uint32(aLL)+uint32(_consts[82])))
	aLM = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	R8 = *(*int32)(unsafe.Add(a, uint32(aLM)+72))
	if R8 == 0 {
		goto rj
	}
	aLN = m.T0[R8].(func(*base.Module, int32, int32) int32)(m, gQ, R7)
	a = m.M
	kd = aLN
rk:
	if kd != 0 {
		goto rl
	}
	qY = gQ
	qZ = bM
	q0 = 139
	q1 = gP
	q2 = 0
	goto S
rj:
	aLO = m.Env.PyObject_GetAttr(m, gQ, R7)
	a = m.M
	kd = aLO
	goto rk
rl:
	R9 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < R9 {
		goto hb
	}
	Sa = R9 + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = Sa
	if Sa != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
hb:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kd
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gP
	o8 = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if o8 == 0 {
		ay5 = 0
		ay6 = bM
		ay7 = 139
		ay8 = gP
		ay9 = kd
		goto gi
	}
	Sb = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < Sb {
		goto hc
	}
	Sc = Sb + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = Sc
	if Sc != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
hc:
	Sd = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < Sd {
		goto hd
	}
	Se = Sd + -1
	*(*int32)(unsafe.Add(a, uint32(kd))) = Se
	if Se != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, kd)
	a = m.M
hd:
	o9 = Fn4928(m, bM, o8)
	a = m.M
	if o9 == 0 {
		Sf = 0
		qY = o8
		qZ = bM
		q0 = 139
		q1 = Sf
		q2 = Sf
		goto S
	}
	Sg = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < Sg {
		goto he
	}
	Sh = Sg + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = Sh
	if Sh != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
he:
	Si = *(*int32)(unsafe.Add(a, uint32(o8)))
	if 1073741823 < Si {
		goto hf
	}
	Sj = Si + -1
	*(*int32)(unsafe.Add(a, uint32(o8))) = Sj
	if Sj != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, o8)
	a = m.M
hf:
	BI = 0
	Sk = m.G1
	aLP = *(*int32)(unsafe.Add(a, uint32(Sk)+uint32(_consts[1])))
	aLQ = *(*int32)(unsafe.Add(a, uint32(Sk)+uint32(_consts[234])))
	aLR = m.Env.PyDict_SetItem(m, aLP, aLQ, o9)
	a = m.M
	if !(BI <= aLR) {
		z6 = BI
		z7 = 139
		z8 = o9
		goto aT
	}
	Sl = *(*int32)(unsafe.Add(a, uint32(o9)))
	if 1073741823 < Sl {
		goto hg
	}
	Sm = Sl + -1
	*(*int32)(unsafe.Add(a, uint32(o9))) = Sm
	if Sm != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, o9)
	a = m.M
hg:
	aLS = m.G1
	aLT = *(*int32)(unsafe.Add(a, uint32(aLS)+uint32(_consts[32])))
	b8 = Fn4925(m, aLT)
	a = m.M
	if b8 == 0 {
		s = 1
		r = b
		t = 140
		goto b
	}
	aLU = m.G1
	aLV = *(*int32)(unsafe.Add(a, uint32(aLU)+uint32(_consts[64])))
	pa = Fn4925(m, aLV)
	a = m.M
	if pa == 0 {
		z6 = BI
		z7 = 140
		z8 = b8
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pa
	aLW = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aLW
	aLX = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aLX
	gR = Fn4929(m, b+48, 3)
	a = m.M
	if gR == 0 {
		ayW = pa
		ayX = b8
		goto gj
	}
	Sn = *(*int32)(unsafe.Add(a, uint32(pa)))
	if 1073741823 < Sn {
		goto hh
	}
	So = Sn + -1
	*(*int32)(unsafe.Add(a, uint32(pa))) = So
	if So != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, pa)
	a = m.M
hh:
	aLY = m.G1
	aLZ = *(*int32)(unsafe.Add(a, uint32(aLY)+uint32(_consts[67])))
	gS = Fn4925(m, aLZ)
	a = m.M
	if gS == 0 {
		GO = 0
		GP = gR
		GQ = 140
		GR = b8
		goto aU
	}
	Sp = *(*int32)(unsafe.Add(a, uint32(gS)+4))
	aL0 = m.G9
	aL1 = m.G1
	Sq = *(*int32)(unsafe.Add(a, uint32(aL1)+uint32(_consts[235])))
	if Sp == aL0 {
		goto rm
	}
	aL2 = m.G33
	if Sp != aL2 {
		goto rn
	}
rm:
	aL3 = Fn4930(m, gS, Sq)
	a = m.M
	ke = aL3
ro:
	if ke == 0 {
		ayV = gS
		goto gk
	}
	Sr = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < Sr {
		goto hi
	}
	Ss = Sr + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = Ss
	if Ss != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
hi:
	aL5 = m.G5
	pb = Fn4927(m, ke, aL5)
	a = m.M
	if pb != 0 {
		goto rp
	}
	ay5 = 0
	ay6 = gR
	ay7 = 140
	ay8 = ke
	ay9 = b8
	goto gi
rn:
	aL4 = m.Env.PyObject_GetItem(m, gS, Sq)
	a = m.M
	ke = aL4
	goto ro
rp:
	St = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < St {
		goto hj
	}
	Su = St + -1
	*(*int32)(unsafe.Add(a, uint32(ke))) = Su
	if Su != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, ke)
	a = m.M
hj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pb
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gR
	pc = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if pc == 0 {
		ayV = pb
		goto gk
	}
	Sv = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < Sv {
		goto hk
	}
	Sw = Sv + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = Sw
	if Sw != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
hk:
	Sx = *(*int32)(unsafe.Add(a, uint32(pb)))
	if 1073741823 < Sx {
		goto hl
	}
	Sy = Sx + -1
	*(*int32)(unsafe.Add(a, uint32(pb))) = Sy
	if Sy != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, pb)
	a = m.M
hl:
	pd = Fn4928(m, b8, pc)
	a = m.M
	if pd == 0 {
		kf = 0
		cu = e
		cv = b
		cw = kf
		cx = kf
		cy = kf
		cz = kf
		cA = kf
		cB = kf
		cC = 140
		cD = kf
		cE = pc
		cF = b8
		goto D
	}
	Sz = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < Sz {
		goto hm
	}
	SA = Sz + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = SA
	if SA != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
hm:
	SB = *(*int32)(unsafe.Add(a, uint32(pc)))
	if 1073741823 < SB {
		goto hn
	}
	SC = SB + -1
	*(*int32)(unsafe.Add(a, uint32(pc))) = SC
	if SC != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, pc)
	a = m.M
hn:
	BJ = 0
	SD = m.G1
	aL6 = *(*int32)(unsafe.Add(a, uint32(SD)+uint32(_consts[1])))
	aL7 = *(*int32)(unsafe.Add(a, uint32(SD)+uint32(_consts[236])))
	aL8 = m.Env.PyDict_SetItem(m, aL6, aL7, pd)
	a = m.M
	if aL8 < BJ {
		ayW = pd
		ayX = BJ
		goto gj
	}
	SE = *(*int32)(unsafe.Add(a, uint32(pd)))
	if 1073741823 < SE {
		goto ho
	}
	SF = SE + -1
	*(*int32)(unsafe.Add(a, uint32(pd))) = SF
	if SF != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, pd)
	a = m.M
ho:
	aL9 = m.G1
	aMa = *(*int32)(unsafe.Add(a, uint32(aL9)+uint32(_consts[30])))
	gT = Fn4925(m, aMa)
	a = m.M
	if gT == 0 {
		s = 1
		r = b
		t = 142
		goto b
	}
	aMb = m.G1
	SG = *(*int32)(unsafe.Add(a, uint32(aMb)+uint32(_consts[237])))
	aMc = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	SH = *(*int32)(unsafe.Add(a, uint32(aMc)+72))
	if SH == 0 {
		goto rq
	}
	aMd = m.T0[SH].(func(*base.Module, int32, int32) int32)(m, gT, SG)
	a = m.M
	kg = aMd
rr:
	if kg == 0 {
		ayT = gT
		ayU = BJ
		goto gl
	}
	SI = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < SI {
		goto hp
	}
	SJ = SI + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = SJ
	if SJ != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
hp:
	aMf = m.G29
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aMf
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kg
	pe = Fn4929(m, b+48, 2)
	a = m.M
	if pe != 0 {
		goto rs
	}
	Ag = 0
	Ah = 142
	Ai = kg
	goto al
rq:
	aMe = m.Env.PyObject_GetAttr(m, gT, SG)
	a = m.M
	kg = aMe
	goto rr
rs:
	SK = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < SK {
		goto hq
	}
	SL = SK + -1
	*(*int32)(unsafe.Add(a, uint32(kg))) = SL
	if SL != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
hq:
	SM = 0
	SN = m.G1
	aMg = *(*int32)(unsafe.Add(a, uint32(SN)+uint32(_consts[1])))
	aMh = *(*int32)(unsafe.Add(a, uint32(SN)+uint32(_consts[238])))
	aMi = m.Env.PyDict_SetItem(m, aMg, aMh, pe)
	a = m.M
	if aMi < SM {
		ayT = pe
		ayU = SM
		goto gl
	}
	SO = *(*int32)(unsafe.Add(a, uint32(pe)))
	if 1073741823 < SO {
		goto hr
	}
	SP = SO + -1
	*(*int32)(unsafe.Add(a, uint32(pe))) = SP
	if SP != 0 {
		goto hr
	}
	m.Env.X_Py_Dealloc(m, pe)
	a = m.M
hr:
	aMj = m.G1
	aMk = *(*int32)(unsafe.Add(a, uint32(aMj)+uint32(_consts[87])))
	gU = Fn4925(m, aMk)
	a = m.M
	if gU == 0 {
		goto gm
	}
	aMl = m.G1
	SQ = *(*int32)(unsafe.Add(a, uint32(aMl)+uint32(_consts[239])))
	aMm = *(*int32)(unsafe.Add(a, uint32(gU)+4))
	SR = *(*int32)(unsafe.Add(a, uint32(aMm)+72))
	if SR == 0 {
		goto rt
	}
	aMn = m.T0[SR].(func(*base.Module, int32, int32) int32)(m, gU, SQ)
	a = m.M
	pf = aMn
ru:
	if pf != 0 {
		goto rv
	}
	rS = 0
	ayY = rS
	ayZ = rS
	ay0 = rS
	ay1 = rS
	ay2 = rS
	ay3 = 143
	ay4 = gU
	goto rb
rt:
	aMo = m.Env.PyObject_GetAttr(m, gU, SQ)
	a = m.M
	pf = aMo
	goto ru
rv:
	SS = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < SS {
		goto hs
	}
	ST = SS + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = ST
	if ST != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
hs:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	pg = Fn4931(m, pf, b+52, -2147483648)
	a = m.M
	SU = *(*int32)(unsafe.Add(a, uint32(pf)))
	if 1073741823 < SU {
		goto ht
	}
	SV = SU + -1
	*(*int32)(unsafe.Add(a, uint32(pf))) = SV
	if SV != 0 {
		goto ht
	}
	m.Env.X_Py_Dealloc(m, pf)
	a = m.M
ht:
	if pg == 0 {
		goto gm
	}
	SW = 0
	SX = m.G1
	aMp = *(*int32)(unsafe.Add(a, uint32(SX)+uint32(_consts[1])))
	aMq = *(*int32)(unsafe.Add(a, uint32(SX)+uint32(_consts[240])))
	aMr = m.Env.PyDict_SetItem(m, aMp, aMq, pg)
	a = m.M
	if !(SW <= aMr) {
		qV = pg
		qW = 143
		qX = SW
		goto R
	}
	SY = *(*int32)(unsafe.Add(a, uint32(pg)))
	if 1073741823 < SY {
		goto hu
	}
	SZ = SY + -1
	*(*int32)(unsafe.Add(a, uint32(pg))) = SZ
	if SZ != 0 {
		goto hu
	}
	m.Env.X_Py_Dealloc(m, pg)
	a = m.M
hu:
	aMs = m.G1
	aMt = *(*int32)(unsafe.Add(a, uint32(aMs)+uint32(_consts[87])))
	gV = Fn4925(m, aMt)
	a = m.M
	if gV == 0 {
		goto gn
	}
	aMu = m.G1
	S0 = *(*int32)(unsafe.Add(a, uint32(aMu)+uint32(_consts[241])))
	aMv = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	S1 = *(*int32)(unsafe.Add(a, uint32(aMv)+72))
	if S1 == 0 {
		goto rw
	}
	aMw = m.T0[S1].(func(*base.Module, int32, int32) int32)(m, gV, S0)
	a = m.M
	ph = aMw
rx:
	if ph != 0 {
		goto ry
	}
	Ag = 0
	Ah = 144
	Ai = gV
	goto al
rw:
	aMx = m.Env.PyObject_GetAttr(m, gV, S0)
	a = m.M
	ph = aMx
	goto rx
ry:
	S2 = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < S2 {
		goto hv
	}
	S3 = S2 + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = S3
	if S3 != 0 {
		goto hv
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
hv:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	pi = Fn4931(m, ph, b+52, -2147483648)
	a = m.M
	S4 = *(*int32)(unsafe.Add(a, uint32(ph)))
	if 1073741823 < S4 {
		goto hw
	}
	S5 = S4 + -1
	*(*int32)(unsafe.Add(a, uint32(ph))) = S5
	if S5 != 0 {
		goto hw
	}
	m.Env.X_Py_Dealloc(m, ph)
	a = m.M
hw:
	if pi == 0 {
		goto gn
	}
	yQ = 0
	S6 = m.G1
	aMy = *(*int32)(unsafe.Add(a, uint32(S6)+uint32(_consts[1])))
	aMz = *(*int32)(unsafe.Add(a, uint32(S6)+uint32(_consts[242])))
	aMA = m.Env.PyDict_SetItem(m, aMy, aMz, pi)
	a = m.M
	if !(yQ <= aMA) {
		ayR = pi
		ayS = 144
		goto gp
	}
	S7 = *(*int32)(unsafe.Add(a, uint32(pi)))
	if 1073741823 < S7 {
		goto hx
	}
	S8 = S7 + -1
	*(*int32)(unsafe.Add(a, uint32(pi))) = S8
	if S8 != 0 {
		goto hx
	}
	m.Env.X_Py_Dealloc(m, pi)
	a = m.M
hx:
	aMB = m.G1
	aMC = *(*int32)(unsafe.Add(a, uint32(aMB)+uint32(_consts[61])))
	a2 = Fn4925(m, aMC)
	a = m.M
	if a2 == 0 {
		s = 1
		r = b
		t = 155
		goto b
	}
	aMD = m.G1
	aME = *(*int32)(unsafe.Add(a, uint32(aMD)+uint32(_consts[56])))
	a3 = Fn4925(m, aME)
	a = m.M
	if a3 == 0 {
		ayR = a2
		ayS = 158
		goto gp
	}
	aMF = m.G1
	aMG = *(*int32)(unsafe.Add(a, uint32(aMF)+uint32(_consts[28])))
	gW = Fn4925(m, aMG)
	a = m.M
	if gW == 0 {
		S9 = 0
		ayP = S9
		ayQ = S9
		goto gq
	}
	aMH = m.G1
	Ta = *(*int32)(unsafe.Add(a, uint32(aMH)+uint32(_consts[243])))
	aMI = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	Tb = *(*int32)(unsafe.Add(a, uint32(aMI)+72))
	if Tb == 0 {
		goto rz
	}
	aMJ = m.T0[Tb].(func(*base.Module, int32, int32) int32)(m, gW, Ta)
	a = m.M
	aX = aMJ
rA:
	if aX != 0 {
		goto rB
	}
	ayP = gW
	ayQ = 0
	goto gq
rz:
	aMK = m.Env.PyObject_GetAttr(m, gW, Ta)
	a = m.M
	aX = aMK
	goto rA
rB:
	Tc = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < Tc {
		goto hy
	}
	Td = Tc + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = Td
	if Td != 0 {
		goto hy
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
hy:
	aML = m.G1
	aMM = *(*int32)(unsafe.Add(a, uint32(aML)+uint32(_consts[24])))
	gX = Fn4925(m, aMM)
	a = m.M
	if gX == 0 {
		ayO = 0
		goto gr
	}
	aMN = m.G1
	Te = *(*int32)(unsafe.Add(a, uint32(aMN)+uint32(_consts[24])))
	aMO = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	Tf = *(*int32)(unsafe.Add(a, uint32(aMO)+72))
	if Tf == 0 {
		goto rC
	}
	aMP = m.T0[Tf].(func(*base.Module, int32, int32) int32)(m, gX, Te)
	a = m.M
	aY = aMP
rD:
	if aY != 0 {
		goto rE
	}
	ayO = gX
	goto gr
rC:
	aMQ = m.Env.PyObject_GetAttr(m, gX, Te)
	a = m.M
	aY = aMQ
	goto rD
rE:
	Tg = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < Tg {
		goto hz
	}
	Th = Tg + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = Th
	if Th != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
hz:
	yR = 0
	aMR = m.G1
	aMS = *(*int32)(unsafe.Add(a, uint32(aMR)+uint32(_consts[24])))
	gY = Fn4925(m, aMS)
	a = m.M
	if gY == 0 {
		pj = 0
		z = e
		A = b
		y = aY
		B = pj
		C = pj
		D = a2
		E = pj
		F = pj
		G = yR
		H = pj
		I = 161
		J = pj
		K = aX
		L = a3
		goto d
	}
	aMT = m.G1
	Ti = *(*int32)(unsafe.Add(a, uint32(aMT)+uint32(_consts[244])))
	aMU = *(*int32)(unsafe.Add(a, uint32(gY)+4))
	Tj = *(*int32)(unsafe.Add(a, uint32(aMU)+72))
	if Tj == 0 {
		goto rF
	}
	aMV = m.T0[Tj].(func(*base.Module, int32, int32) int32)(m, gY, Ti)
	a = m.M
	a4 = aMV
rG:
	if a4 != 0 {
		goto rH
	}
	pk = 0
	z = e
	A = b
	y = aY
	B = pk
	C = pk
	D = a2
	E = pk
	F = pk
	G = gY
	H = pk
	I = 161
	J = pk
	K = aX
	L = a3
	goto d
rF:
	aMW = m.Env.PyObject_GetAttr(m, gY, Ti)
	a = m.M
	a4 = aMW
	goto rG
rH:
	Tk = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < Tk {
		goto hA
	}
	Tl = Tk + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = Tl
	if Tl != 0 {
		goto hA
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
hA:
	aMX = m.G1
	aMY = *(*int32)(unsafe.Add(a, uint32(aMX)+uint32(_consts[24])))
	gZ = Fn4925(m, aMY)
	a = m.M
	if gZ == 0 {
		rT = 0
		z = e
		A = b
		y = aY
		B = rT
		C = rT
		D = a2
		E = rT
		F = rT
		G = yR
		H = rT
		I = 162
		J = a4
		K = aX
		L = a3
		goto d
	}
	aMZ = m.G1
	Tm = *(*int32)(unsafe.Add(a, uint32(aMZ)+uint32(_consts[245])))
	aM0 = *(*int32)(unsafe.Add(a, uint32(gZ)+4))
	Tn = *(*int32)(unsafe.Add(a, uint32(aM0)+72))
	if Tn == 0 {
		goto rI
	}
	aM1 = m.T0[Tn].(func(*base.Module, int32, int32) int32)(m, gZ, Tm)
	a = m.M
	bk = aM1
rJ:
	if bk != 0 {
		goto rK
	}
	rU = 0
	z = e
	A = b
	y = aY
	B = rU
	C = rU
	D = a2
	E = rU
	F = rU
	G = gZ
	H = rU
	I = 162
	J = a4
	K = aX
	L = a3
	goto d
rI:
	aM2 = m.Env.PyObject_GetAttr(m, gZ, Tm)
	a = m.M
	bk = aM2
	goto rJ
rK:
	To = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < To {
		goto hB
	}
	Tp = To + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = Tp
	if Tp != 0 {
		goto hB
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
hB:
	aM3 = m.G1
	aM4 = *(*int32)(unsafe.Add(a, uint32(aM3)+uint32(_consts[24])))
	g0 = Fn4925(m, aM4)
	a = m.M
	if g0 == 0 {
		yS = 0
		z = e
		A = b
		y = aY
		B = yS
		C = yS
		D = a2
		E = yS
		F = bk
		G = yR
		H = yS
		I = 163
		J = a4
		K = aX
		L = a3
		goto d
	}
	aM5 = m.G1
	Tq = *(*int32)(unsafe.Add(a, uint32(aM5)+uint32(_consts[246])))
	aM6 = *(*int32)(unsafe.Add(a, uint32(g0)+4))
	Tr = *(*int32)(unsafe.Add(a, uint32(aM6)+72))
	if Tr == 0 {
		goto rL
	}
	aM7 = m.T0[Tr].(func(*base.Module, int32, int32) int32)(m, g0, Tq)
	a = m.M
	bs = aM7
rM:
	if bs != 0 {
		goto rN
	}
	yT = 0
	z = e
	A = b
	y = aY
	B = yT
	C = yT
	D = a2
	E = yT
	F = bk
	G = g0
	H = yT
	I = 163
	J = a4
	K = aX
	L = a3
	goto d
rL:
	aM8 = m.Env.PyObject_GetAttr(m, g0, Tq)
	a = m.M
	bs = aM8
	goto rM
rN:
	Ts = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < Ts {
		goto hC
	}
	Tt = Ts + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = Tt
	if Tt != 0 {
		goto hC
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
hC:
	aM9 = m.G1
	aNa = *(*int32)(unsafe.Add(a, uint32(aM9)+uint32(_consts[38])))
	bA = Fn4925(m, aNa)
	a = m.M
	if bA == 0 {
		BK = 0
		z = e
		A = b
		y = aY
		B = BK
		C = bs
		D = a2
		E = BK
		F = bk
		G = yR
		H = BK
		I = 164
		J = a4
		K = aX
		L = a3
		goto d
	}
	aNb = m.G1
	aNc = *(*int32)(unsafe.Add(a, uint32(aNb)+uint32(_consts[78])))
	bB = Fn4925(m, aNc)
	a = m.M
	if bB == 0 {
		BL = 0
		z = e
		A = b
		y = aY
		B = BL
		C = bs
		D = a2
		E = BL
		F = bk
		G = bA
		H = BL
		I = 165
		J = a4
		K = aX
		L = a3
		goto d
	}
	ar = m.Env.PySet_New(m, int32(0))
	a = m.M
	if ar == 0 {
		Tu = 0
		ayL = Tu
		ayM = Tu
		ayN = 149
		goto gs
	}
	aNd = m.G26
	aNe = m.Env.PySet_Add(m, ar, aNd)
	a = m.M
	if aNe < 0 {
		goto F
	}
	aNf = m.G24
	aNg = m.Env.PySet_Add(m, ar, aNf)
	a = m.M
	if aNg < 0 {
		goto F
	}
	aNh = m.G42
	aNi = m.Env.PySet_Add(m, ar, aNh)
	a = m.M
	if aNi < 0 {
		goto F
	}
	aNj = m.G25
	aNk = m.Env.PySet_Add(m, ar, aNj)
	a = m.M
	if aNk < 0 {
		goto F
	}
	aNl = m.G30
	aNm = m.Env.PySet_Add(m, ar, aNl)
	a = m.M
	if aNm < 0 {
		goto F
	}
	aNn = m.G64
	aNo = m.Env.PySet_Add(m, ar, aNn)
	a = m.M
	if aNo < 0 {
		goto F
	}
	aNp = m.Env.PySet_Add(m, ar, a2)
	a = m.M
	if aNp < 0 {
		goto F
	}
	Tv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < Tv {
		goto hD
	}
	Tw = Tv + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = Tw
	if Tw != 0 {
		goto hD
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
hD:
	aNq = m.G1
	aNr = *(*int32)(unsafe.Add(a, uint32(aNq)+uint32(_consts[247])))
	aNs = m.Env.PySet_Add(m, ar, aNr)
	a = m.M
	if aNs < 0 {
		goto aV
	}
	aNt = m.G8
	aNu = m.Env.PySet_Add(m, ar, aNt)
	a = m.M
	if aNu < 0 {
		goto aV
	}
	aNv = m.Env.PySet_Add(m, ar, a3)
	a = m.M
	if aNv < 0 {
		goto aV
	}
	Tx = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < Tx {
		goto hE
	}
	Ty = Tx + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = Ty
	if Ty != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
hE:
	aNw = m.Env.PySet_Add(m, ar, aX)
	a = m.M
	if !(0 <= aNw) {
		xd = aY
		xe = 0
		xf = bs
		xg = bB
		xh = bk
		xi = bA
		xj = ar
		xk = 149
		xl = a4
		xm = aX
		goto ad
	}
	Tz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < Tz {
		goto hF
	}
	TA = Tz + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = TA
	if TA != 0 {
		goto hF
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
hF:
	aNx = m.Env.PySet_Add(m, ar, aY)
	a = m.M
	if !(0 <= aNx) {
		aa = aY
		ab = 0
		ac = bs
		ad = bB
		ae = bk
		af = bA
		ag = ar
		ah = 149
		ai = a4
		goto f
	}
	TB = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < TB {
		goto hG
	}
	TC = TB + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = TC
	if TC != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
hG:
	aNy = m.Env.PySet_Add(m, ar, a4)
	a = m.M
	if !(0 <= aNy) {
		f = e
		g = b
		h = 0
		i = bs
		j = bB
		k = bk
		l = bA
		n = ar
		o = 149
		p = a4
		goto a
	}
	TD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < TD {
		goto hH
	}
	TE = TD + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = TE
	if TE != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
hH:
	aNz = m.Env.PySet_Add(m, ar, bk)
	a = m.M
	if !(0 <= aNz) {
		ayH = 0
		ayI = bk
		ayJ = 149
		goto gt
	}
	TF = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < TF {
		goto hI
	}
	TG = TF + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = TG
	if TG != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
hI:
	aNA = m.Env.PySet_Add(m, ar, bs)
	a = m.M
	if !(0 <= aNA) {
		TH = 0
		ayH = TH
		ayI = TH
		ayJ = 149
		goto gt
	}
	TI = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < TI {
		goto hJ
	}
	TJ = TI + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = TJ
	if TJ != 0 {
		goto hJ
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
hJ:
	aNB = m.Env.PySet_Add(m, ar, bA)
	a = m.M
	if !(0 <= aNB) {
		yU = 0
		f = e
		g = b
		h = yU
		i = yU
		j = bB
		k = yU
		l = bA
		n = ar
		o = 149
		p = yU
		goto a
	}
	TK = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < TK {
		goto hK
	}
	TL = TK + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = TL
	if TL != 0 {
		goto hK
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
hK:
	aNC = m.Env.PySet_Add(m, ar, bB)
	a = m.M
	if !(0 <= aNC) {
		aB = e
		aC = b
		aD = 0
		aE = bB
		aF = ar
		aG = 149
		goto q
	}
	TM = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < TM {
		goto hL
	}
	TN = TM + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = TN
	if TN != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
hL:
	aND = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	aNE = m.G40
	if aND != aNE {
		goto rO
	}
	TO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if TO <= 1073741823 {
		goto rP
	}
	g1 = ar
a7:
	TS = m.G1
	aNG = *(*int32)(unsafe.Add(a, uint32(TS)+uint32(_consts[1])))
	aNH = *(*int32)(unsafe.Add(a, uint32(TS)+uint32(_consts[248])))
	aNI = m.Env.PyDict_SetItem(m, aNG, aNH, g1)
	a = m.M
	if 0 <= aNI {
		goto rQ
	}
	TT = 0
	aB = e
	aC = b
	aD = TT
	aE = g1
	aF = TT
	aG = 147
	goto q
hM:
	if 1073741823 < BM {
		g1 = yV
		goto a7
	}
	TR = BM + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = TR
	if TR != 0 {
		g1 = yV
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	g1 = yV
	goto a7
rO:
	TQ = m.Env.PyFrozenSet_New(m, ar)
	a = m.M
	if TQ != 0 {
		goto rR
	}
	mU = e
	mV = b
	mW = 0
	mX = ar
	mY = 147
	goto af
rP:
	TP = TO + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = TP
	yV = ar
	BM = TP
	goto hM
rR:
	aNF = *(*int32)(unsafe.Add(a, uint32(ar)))
	yV = TQ
	BM = aNF
	goto hM
rQ:
	TU = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < TU {
		goto hN
	}
	TV = TU + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = TV
	if TV != 0 {
		goto hN
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
hN:
	dO = m.Env.PyDict_New(m)
	a = m.M
	if dO == 0 {
		s = 1
		r = b
		t = 171
		goto b
	}
	TW = m.G1
	aNJ = *(*int32)(unsafe.Add(a, uint32(TW)+uint32(_consts[249])))
	aNK = *(*int32)(unsafe.Add(a, uint32(TW)+uint32(_consts[64])))
	aNL = m.Env.PyDict_SetItem(m, dO, aNJ, aNK)
	a = m.M
	if aNL < 0 {
		goto aW
	}
	TX = m.G1
	aNM = *(*int32)(unsafe.Add(a, uint32(TX)+uint32(_consts[250])))
	aNN = *(*int32)(unsafe.Add(a, uint32(TX)+uint32(_consts[251])))
	aNO = m.Env.PyDict_SetItem(m, dO, aNM, aNN)
	a = m.M
	if aNO < 0 {
		goto aW
	}
	rV = m.G1
	BN = 0
	aNP = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[252])))
	aNQ = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[253])))
	aNR = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[1])))
	aNS = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[254])))
	g2 = Fn4932(m, rV+799424, BN, aNP, BN, aNQ, aNR, aNS)
	a = m.M
	if g2 == BN {
		goto aW
	}
	aNT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g2)+76)) = dO
	rW = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < rW {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = rW + 1
	if rW == 1073741823 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = rW
	if rW != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
a8:
	TY = m.G1
	aNU = *(*int32)(unsafe.Add(a, uint32(TY)+uint32(_consts[1])))
	aNV = *(*int32)(unsafe.Add(a, uint32(TY)+uint32(_consts[252])))
	aNW = m.Env.PyDict_SetItem(m, aNU, aNV, g2)
	a = m.M
	if !(0 <= aNW) {
		mU = e
		mV = b
		mW = 0
		mX = g2
		mY = 171
		goto af
	}
	TZ = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < TZ {
		goto hO
	}
	T1 = TZ + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = T1
	if T1 != 0 {
		goto hO
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
hO:
	dP = m.Env.PyDict_New(m)
	a = m.M
	if dP == 0 {
		s = 1
		r = b
		t = 175
		goto b
	}
	T2 = m.G1
	aNX = *(*int32)(unsafe.Add(a, uint32(T2)+uint32(_consts[255])))
	aNY = *(*int32)(unsafe.Add(a, uint32(T2)+uint32(_consts[82])))
	aNZ = m.Env.PyDict_SetItem(m, dP, aNX, aNY)
	a = m.M
	if aNZ < 0 {
		goto aX
	}
	T3 = m.G1
	aN0 = *(*int32)(unsafe.Add(a, uint32(T3)+uint32(_consts[250])))
	aN1 = *(*int32)(unsafe.Add(a, uint32(T3)+uint32(_consts[256])))
	aN2 = m.Env.PyDict_SetItem(m, dP, aN0, aN1)
	a = m.M
	if aN2 < 0 {
		goto aX
	}
	rX = m.G1
	BO = 0
	aN3 = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[257])))
	aN4 = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[253])))
	aN5 = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[1])))
	aN6 = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[258])))
	g3 = Fn4932(m, rX+799440, BO, aN3, BO, aN4, aN5, aN6)
	a = m.M
	if g3 == BO {
		goto aX
	}
	aN7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g3)+76)) = dP
	rY = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < rY {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = rY + 1
	if rY == 1073741823 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = rY
	if rY != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
a9:
	T4 = m.G1
	aN8 = *(*int32)(unsafe.Add(a, uint32(T4)+uint32(_consts[1])))
	aN9 = *(*int32)(unsafe.Add(a, uint32(T4)+uint32(_consts[257])))
	aOa = m.Env.PyDict_SetItem(m, aN8, aN9, g3)
	a = m.M
	if !(0 <= aOa) {
		T5 = 0
		aB = e
		aC = b
		aD = T5
		aE = g3
		aF = T5
		aG = 175
		goto q
	}
	T6 = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < T6 {
		goto hP
	}
	T7 = T6 + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = T7
	if T7 != 0 {
		goto hP
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
hP:
	aOb = m.G1
	aOc = *(*int32)(unsafe.Add(a, uint32(aOb)+uint32(_consts[59])))
	kh = Fn4925(m, aOc)
	a = m.M
	if kh == 0 {
		s = 1
		r = b
		t = 186
		goto b
	}
	aOd = m.G1
	aOe = *(*int32)(unsafe.Add(a, uint32(aOd)+uint32(_consts[57])))
	pl = Fn4925(m, aOe)
	a = m.M
	if pl == 0 {
		T8 = 0
		aB = e
		aC = b
		aD = T8
		aE = kh
		aF = T8
		aG = 186
		goto q
	}
	ki = Fn4927(m, kh, pl)
	a = m.M
	if ki == 0 {
		aB = e
		aC = b
		aD = 0
		aE = kh
		aF = pl
		aG = 186
		goto q
	}
	T9 = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < T9 {
		goto hQ
	}
	Ua = T9 + -1
	*(*int32)(unsafe.Add(a, uint32(kh))) = Ua
	if Ua != 0 {
		goto hQ
	}
	m.Env.X_Py_Dealloc(m, kh)
	a = m.M
hQ:
	Ub = *(*int32)(unsafe.Add(a, uint32(pl)))
	if 1073741823 < Ub {
		goto hR
	}
	Uc = Ub + -1
	*(*int32)(unsafe.Add(a, uint32(pl))) = Uc
	if Uc != 0 {
		goto hR
	}
	m.Env.X_Py_Dealloc(m, pl)
	a = m.M
hR:
	aOf = m.G1
	aOg = *(*int32)(unsafe.Add(a, uint32(aOf)+uint32(_consts[60])))
	pm = Fn4925(m, aOg)
	a = m.M
	if pm == 0 {
		pn = 0
		f = e
		g = b
		h = pn
		i = pn
		j = pn
		k = pn
		l = ki
		n = pn
		o = 186
		p = pn
		goto a
	}
	kj = Fn4927(m, ki, pm)
	a = m.M
	if kj == 0 {
		rZ = 0
		f = e
		g = b
		h = rZ
		i = rZ
		j = rZ
		k = rZ
		l = ki
		n = pm
		o = 186
		p = rZ
		goto a
	}
	Ud = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < Ud {
		goto hS
	}
	Ue = Ud + -1
	*(*int32)(unsafe.Add(a, uint32(ki))) = Ue
	if Ue != 0 {
		goto hS
	}
	m.Env.X_Py_Dealloc(m, ki)
	a = m.M
hS:
	Uf = *(*int32)(unsafe.Add(a, uint32(pm)))
	if 1073741823 < Uf {
		goto hT
	}
	Ug = Uf + -1
	*(*int32)(unsafe.Add(a, uint32(pm))) = Ug
	if Ug != 0 {
		goto hT
	}
	m.Env.X_Py_Dealloc(m, pm)
	a = m.M
hT:
	aOh = m.G1
	aOi = *(*int32)(unsafe.Add(a, uint32(aOh)+uint32(_consts[44])))
	po = Fn4925(m, aOi)
	a = m.M
	if po == 0 {
		Uh = 0
		aB = e
		aC = b
		aD = Uh
		aE = kj
		aF = Uh
		aG = 186
		goto q
	}
	pp = Fn4927(m, kj, po)
	a = m.M
	if pp == 0 {
		aB = e
		aC = b
		aD = 0
		aE = kj
		aF = po
		aG = 186
		goto q
	}
	Ui = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741823 < Ui {
		goto hU
	}
	Uj = Ui + -1
	*(*int32)(unsafe.Add(a, uint32(kj))) = Uj
	if Uj != 0 {
		goto hU
	}
	m.Env.X_Py_Dealloc(m, kj)
	a = m.M
hU:
	Uk = *(*int32)(unsafe.Add(a, uint32(po)))
	if 1073741823 < Uk {
		goto hV
	}
	Ul = Uk + -1
	*(*int32)(unsafe.Add(a, uint32(po))) = Ul
	if Ul != 0 {
		goto hV
	}
	m.Env.X_Py_Dealloc(m, po)
	a = m.M
hV:
	Um = 0
	Un = m.G1
	aOj = *(*int32)(unsafe.Add(a, uint32(Un)+uint32(_consts[1])))
	aOk = *(*int32)(unsafe.Add(a, uint32(Un)+uint32(_consts[259])))
	aOl = m.Env.PyDict_SetItem(m, aOj, aOk, pp)
	a = m.M
	if !(Um <= aOl) {
		aZ = Um
		a0 = pp
		a1 = 186
		goto r
	}
	Uo = *(*int32)(unsafe.Add(a, uint32(pp)))
	if 1073741823 < Uo {
		goto hW
	}
	Up = Uo + -1
	*(*int32)(unsafe.Add(a, uint32(pp))) = Up
	if Up != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, pp)
	a = m.M
hW:
	aOm = m.G1
	aOn = *(*int32)(unsafe.Add(a, uint32(aOm)+uint32(_consts[91])))
	pq = Fn4925(m, aOn)
	a = m.M
	if pq == 0 {
		goto gu
	}
	aOo = m.G1
	aOp = *(*int32)(unsafe.Add(a, uint32(aOo)+uint32(_consts[259])))
	r0 = Fn4925(m, aOp)
	a = m.M
	if r0 == 0 {
		Uq = 0
		aB = e
		aC = b
		aD = Uq
		aE = pq
		aF = Uq
		aG = 189
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r0
	pr = Fn4931(m, pq, b+52, -2147483647)
	a = m.M
	Ur = *(*int32)(unsafe.Add(a, uint32(r0)))
	if 1073741823 < Ur {
		goto hX
	}
	Us = Ur + -1
	*(*int32)(unsafe.Add(a, uint32(r0))) = Us
	if Us != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, r0)
	a = m.M
hX:
	Ut = *(*int32)(unsafe.Add(a, uint32(pq)))
	if 1073741823 < Ut {
		goto hY
	}
	Uu = Ut + -1
	*(*int32)(unsafe.Add(a, uint32(pq))) = Uu
	if Uu != 0 {
		goto hY
	}
	m.Env.X_Py_Dealloc(m, pq)
	a = m.M
hY:
	if pr == 0 {
		goto gu
	}
	BP = 0
	Uv = m.G1
	aOq = *(*int32)(unsafe.Add(a, uint32(Uv)+uint32(_consts[1])))
	aOr = *(*int32)(unsafe.Add(a, uint32(Uv)+uint32(_consts[260])))
	aOs = m.Env.PyDict_SetItem(m, aOq, aOr, pr)
	a = m.M
	if !(BP <= aOs) {
		aZ = BP
		a0 = pr
		a1 = 189
		goto r
	}
	Uw = *(*int32)(unsafe.Add(a, uint32(pr)))
	if 1073741823 < Uw {
		goto hZ
	}
	Ux = Uw + -1
	*(*int32)(unsafe.Add(a, uint32(pr))) = Ux
	if Ux != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, pr)
	a = m.M
hZ:
	aOt = m.G1
	aOu = *(*int32)(unsafe.Add(a, uint32(aOt)+uint32(_consts[261])))
	ps = Fn4925(m, aOu)
	a = m.M
	if ps == 0 {
		s = 1
		r = b
		t = 196
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ps
	aOv = m.G1
	aOw = *(*int32)(unsafe.Add(a, uint32(aOv)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aOw
	pt = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if pt == 0 {
		aZ = BP
		a0 = ps
		a1 = 196
		goto r
	}
	Uy = *(*int32)(unsafe.Add(a, uint32(ps)))
	if 1073741823 < Uy {
		goto h0
	}
	Uz = Uy + -1
	*(*int32)(unsafe.Add(a, uint32(ps))) = Uz
	if Uz != 0 {
		goto h0
	}
	m.Env.X_Py_Dealloc(m, ps)
	a = m.M
h0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pt
	kk = m.G1
	aOx = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aOx
	bBb = *(*int64)(unsafe.Add(a, uint32(kk)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bBb
	bBc = *(*int64)(unsafe.Add(a, uint32(kk)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bBc
	bBd = *(*int64)(unsafe.Add(a, uint32(kk)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bBd
	bBe = *(*int64)(unsafe.Add(a, uint32(kk)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bBe
	bBf = *(*int64)(unsafe.Add(a, uint32(kk)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bBf
	aOy = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aOy
	pu = Fn4929(m, b+48, 13)
	a = m.M
	if pu == 0 {
		UA = 0
		aB = e
		aC = b
		aD = UA
		aE = pt
		aF = UA
		aG = 190
		goto q
	}
	UB = *(*int32)(unsafe.Add(a, uint32(pt)))
	if 1073741823 < UB {
		goto h1
	}
	UC = UB + -1
	*(*int32)(unsafe.Add(a, uint32(pt))) = UC
	if UC != 0 {
		goto h1
	}
	m.Env.X_Py_Dealloc(m, pt)
	a = m.M
h1:
	BQ = 0
	UD = m.G1
	aOz = *(*int32)(unsafe.Add(a, uint32(UD)+uint32(_consts[1])))
	aOA = *(*int32)(unsafe.Add(a, uint32(UD)+uint32(_consts[270])))
	aOB = m.Env.PyDict_SetItem(m, aOz, aOA, pu)
	a = m.M
	if !(BQ <= aOB) {
		aZ = BQ
		a0 = pu
		a1 = 190
		goto r
	}
	UE = *(*int32)(unsafe.Add(a, uint32(pu)))
	if 1073741823 < UE {
		goto h2
	}
	UF = UE + -1
	*(*int32)(unsafe.Add(a, uint32(pu))) = UF
	if UF != 0 {
		goto h2
	}
	m.Env.X_Py_Dealloc(m, pu)
	a = m.M
h2:
	bl = m.Env.PyDict_New(m)
	a = m.M
	if bl == 0 {
		s = 1
		r = b
		t = 211
		goto b
	}
	pv = 211
	aOC = m.G1
	aOD = *(*int32)(unsafe.Add(a, uint32(aOC)+uint32(_consts[122])))
	pw = Fn4925(m, aOD)
	a = m.M
	if pw == 0 {
		u = BQ
		v = bl
		w = pv
		goto c
	}
	aOE = m.G1
	aOF = *(*int32)(unsafe.Add(a, uint32(aOE)+uint32(_consts[271])))
	aOG = m.Env.PyDict_SetItem(m, bl, aOF, pw)
	a = m.M
	if !(0 <= aOG) {
		UG = 0
		mO = UG
		mP = pw
		mQ = bl
		mR = UG
		mS = pv
		goto G
	}
	UH = *(*int32)(unsafe.Add(a, uint32(pw)))
	if 1073741823 < UH {
		goto h3
	}
	UI = UH + -1
	*(*int32)(unsafe.Add(a, uint32(pw))) = UI
	if UI != 0 {
		goto h3
	}
	m.Env.X_Py_Dealloc(m, pw)
	a = m.M
h3:
	aOH = m.G1
	aOI = *(*int32)(unsafe.Add(a, uint32(aOH)+uint32(_consts[121])))
	px = Fn4925(m, aOI)
	a = m.M
	if px == 0 {
		goto aY
	}
	aOJ = m.G1
	aOK = *(*int32)(unsafe.Add(a, uint32(aOJ)+uint32(_consts[272])))
	aOL = m.Env.PyDict_SetItem(m, bl, aOK, px)
	a = m.M
	if !(0 <= aOL) {
		UJ = 0
		mO = UJ
		mP = px
		mQ = bl
		mR = UJ
		mS = pv
		goto G
	}
	UK = *(*int32)(unsafe.Add(a, uint32(px)))
	if 1073741823 < UK {
		goto h4
	}
	UL = UK + -1
	*(*int32)(unsafe.Add(a, uint32(px))) = UL
	if UL != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, px)
	a = m.M
h4:
	aOM = m.G1
	aON = *(*int32)(unsafe.Add(a, uint32(aOM)+uint32(_consts[124])))
	py = Fn4925(m, aON)
	a = m.M
	if py == 0 {
		goto aY
	}
	aOO = m.G1
	aOP = *(*int32)(unsafe.Add(a, uint32(aOO)+uint32(_consts[273])))
	aOQ = m.Env.PyDict_SetItem(m, bl, aOP, py)
	a = m.M
	if !(0 <= aOQ) {
		UM = 0
		mO = UM
		mP = py
		mQ = bl
		mR = UM
		mS = pv
		goto G
	}
	UN = *(*int32)(unsafe.Add(a, uint32(py)))
	if 1073741823 < UN {
		goto h5
	}
	UO = UN + -1
	*(*int32)(unsafe.Add(a, uint32(py))) = UO
	if UO != 0 {
		goto h5
	}
	m.Env.X_Py_Dealloc(m, py)
	a = m.M
h5:
	aOR = m.G1
	aOS = *(*int32)(unsafe.Add(a, uint32(aOR)+uint32(_consts[125])))
	pz = Fn4925(m, aOS)
	a = m.M
	if pz == 0 {
		goto aY
	}
	aOT = m.G1
	aOU = *(*int32)(unsafe.Add(a, uint32(aOT)+uint32(_consts[274])))
	aOV = m.Env.PyDict_SetItem(m, bl, aOU, pz)
	a = m.M
	if !(0 <= aOV) {
		UP = 0
		mO = UP
		mP = pz
		mQ = bl
		mR = UP
		mS = pv
		goto G
	}
	UQ = *(*int32)(unsafe.Add(a, uint32(pz)))
	if 1073741823 < UQ {
		goto h6
	}
	UR = UQ + -1
	*(*int32)(unsafe.Add(a, uint32(pz))) = UR
	if UR != 0 {
		goto h6
	}
	m.Env.X_Py_Dealloc(m, pz)
	a = m.M
h6:
	US = 0
	UT = m.G1
	aOW = *(*int32)(unsafe.Add(a, uint32(UT)+uint32(_consts[1])))
	aOX = *(*int32)(unsafe.Add(a, uint32(UT)+uint32(_consts[275])))
	aOY = m.Env.PyDict_SetItem(m, aOW, aOX, bl)
	a = m.M
	if !(US <= aOY) {
		aZ = US
		a0 = bl
		a1 = 209
		goto r
	}
	UU = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < UU {
		goto h7
	}
	UV = UU + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = UV
	if UV != 0 {
		goto h7
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
h7:
	b9 = m.Env.PyDict_New(m)
	a = m.M
	if b9 == 0 {
		s = 1
		r = b
		t = 214
		goto b
	}
	UW = m.G1
	aOZ = *(*int32)(unsafe.Add(a, uint32(UW)+uint32(_consts[276])))
	aO0 = *(*int32)(unsafe.Add(a, uint32(UW)+uint32(_consts[229])))
	aO1 = m.Env.PyDict_SetItem(m, b9, aOZ, aO0)
	a = m.M
	if aO1 < 0 {
		goto aZ
	}
	UX = m.G1
	aO2 = *(*int32)(unsafe.Add(a, uint32(UX)+uint32(_consts[277])))
	aO3 = *(*int32)(unsafe.Add(a, uint32(UX)+uint32(_consts[278])))
	aO4 = m.Env.PyDict_SetItem(m, b9, aO2, aO3)
	a = m.M
	if aO4 < 0 {
		goto aZ
	}
	UY = m.G1
	aO5 = *(*int32)(unsafe.Add(a, uint32(UY)+uint32(_consts[250])))
	aO6 = *(*int32)(unsafe.Add(a, uint32(UY)+uint32(_consts[251])))
	aO7 = m.Env.PyDict_SetItem(m, b9, aO5, aO6)
	a = m.M
	if aO7 < 0 {
		goto aZ
	}
	r1 = m.G1
	UZ = 0
	aO8 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[279])))
	aO9 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[253])))
	aPa = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[1])))
	aPb = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[280])))
	g4 = Fn4932(m, r1+799456, UZ, aO8, UZ, aO9, aPa, aPb)
	a = m.M
	if g4 == 0 {
		pA = 0
		f = e
		g = b
		h = pA
		i = pA
		j = pA
		k = pA
		l = b9
		n = pA
		o = 214
		p = pA
		goto a
	}
	aPc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g4)+76)) = b9
	r2 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < r2 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = r2 + 1
	if r2 == 1073741823 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = r2
	if r2 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ba:
	U0 = m.G1
	aPd = *(*int32)(unsafe.Add(a, uint32(U0)+uint32(_consts[1])))
	aPe = *(*int32)(unsafe.Add(a, uint32(U0)+uint32(_consts[279])))
	aPf = m.Env.PyDict_SetItem(m, aPd, aPe, g4)
	a = m.M
	if !(0 <= aPf) {
		U1 = 0
		aB = e
		aC = b
		aD = U1
		aE = g4
		aF = U1
		aG = 214
		goto q
	}
	U2 = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < U2 {
		goto h8
	}
	U3 = U2 + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = U3
	if U3 != 0 {
		goto h8
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
h8:
	cY = m.Env.PyDict_New(m)
	a = m.M
	if cY == 0 {
		s = 1
		r = b
		t = 231
		goto b
	}
	U4 = m.G1
	aPg = *(*int32)(unsafe.Add(a, uint32(U4)+uint32(_consts[281])))
	aPh = *(*int32)(unsafe.Add(a, uint32(U4)+uint32(_consts[282])))
	aPi = m.Env.PyDict_SetItem(m, cY, aPg, aPh)
	a = m.M
	if aPi < 0 {
		goto ao
	}
	U5 = m.G1
	aPj = *(*int32)(unsafe.Add(a, uint32(U5)+uint32(_consts[74])))
	aPk = *(*int32)(unsafe.Add(a, uint32(U5)+uint32(_consts[283])))
	aPl = m.Env.PyDict_SetItem(m, cY, aPj, aPk)
	a = m.M
	if aPl < 0 {
		goto ao
	}
	U6 = m.G1
	aPm = *(*int32)(unsafe.Add(a, uint32(U6)+uint32(_consts[250])))
	aPn = *(*int32)(unsafe.Add(a, uint32(U6)+uint32(_consts[284])))
	aPo = m.Env.PyDict_SetItem(m, cY, aPm, aPn)
	a = m.M
	if aPo < 0 {
		goto ao
	}
	r3 = m.G1
	BR = 0
	aPp = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[285])))
	aPq = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[253])))
	aPr = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[1])))
	aPs = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[286])))
	g5 = Fn4932(m, r3+799472, BR, aPp, BR, aPq, aPr, aPs)
	a = m.M
	if g5 == BR {
		goto ao
	}
	aPt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g5)+76)) = cY
	r4 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < r4 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = r4 + 1
	if r4 == 1073741823 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = r4
	if r4 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
bb:
	U7 = 0
	U8 = m.G1
	aPu = *(*int32)(unsafe.Add(a, uint32(U8)+uint32(_consts[1])))
	aPv = *(*int32)(unsafe.Add(a, uint32(U8)+uint32(_consts[285])))
	aPw = m.Env.PyDict_SetItem(m, aPu, aPv, g5)
	a = m.M
	if !(U7 <= aPw) {
		aZ = U7
		a0 = g5
		a1 = 231
		goto r
	}
	U9 = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < U9 {
		goto h9
	}
	Va = U9 + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = Va
	if Va != 0 {
		goto h9
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
h9:
	ca = m.Env.PyDict_New(m)
	a = m.M
	if ca == 0 {
		s = 1
		r = b
		t = 258
		goto b
	}
	Vb = m.G1
	aPx = *(*int32)(unsafe.Add(a, uint32(Vb)+uint32(_consts[287])))
	aPy = *(*int32)(unsafe.Add(a, uint32(Vb)+uint32(_consts[288])))
	aPz = m.Env.PyDict_SetItem(m, ca, aPx, aPy)
	a = m.M
	if aPz < 0 {
		goto a0
	}
	Vc = m.G1
	aPA = *(*int32)(unsafe.Add(a, uint32(Vc)+uint32(_consts[277])))
	aPB = *(*int32)(unsafe.Add(a, uint32(Vc)+uint32(_consts[278])))
	aPC = m.Env.PyDict_SetItem(m, ca, aPA, aPB)
	a = m.M
	if aPC < 0 {
		goto a0
	}
	Vd = m.G1
	aPD = *(*int32)(unsafe.Add(a, uint32(Vd)+uint32(_consts[250])))
	aPE = *(*int32)(unsafe.Add(a, uint32(Vd)+uint32(_consts[289])))
	aPF = m.Env.PyDict_SetItem(m, ca, aPD, aPE)
	a = m.M
	if aPF < 0 {
		goto a0
	}
	r5 = m.G1
	Ve = 0
	aPG = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[290])))
	aPH = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[253])))
	aPI = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[1])))
	aPJ = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[291])))
	g6 = Fn4932(m, r5+799488, Ve, aPG, Ve, aPH, aPI, aPJ)
	a = m.M
	if g6 == 0 {
		pB = 0
		f = e
		g = b
		h = pB
		i = pB
		j = pB
		k = pB
		l = ca
		n = pB
		o = 258
		p = pB
		goto a
	}
	aPK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g6)+76)) = ca
	r6 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < r6 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = r6 + 1
	if r6 == 1073741823 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = r6
	if r6 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bc:
	Vf = m.G1
	aPL = *(*int32)(unsafe.Add(a, uint32(Vf)+uint32(_consts[1])))
	aPM = *(*int32)(unsafe.Add(a, uint32(Vf)+uint32(_consts[290])))
	aPN = m.Env.PyDict_SetItem(m, aPL, aPM, g6)
	a = m.M
	if !(0 <= aPN) {
		Vg = 0
		aB = e
		aC = b
		aD = Vg
		aE = g6
		aF = Vg
		aG = 258
		goto q
	}
	Vh = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < Vh {
		goto ia
	}
	Vi = Vh + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = Vi
	if Vi != 0 {
		goto ia
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
ia:
	cZ = m.Env.PyDict_New(m)
	a = m.M
	if cZ == 0 {
		s = 1
		r = b
		t = 264
		goto b
	}
	Vj = m.G1
	aPO = *(*int32)(unsafe.Add(a, uint32(Vj)+uint32(_consts[255])))
	aPP = *(*int32)(unsafe.Add(a, uint32(Vj)+uint32(_consts[292])))
	aPQ = m.Env.PyDict_SetItem(m, cZ, aPO, aPP)
	a = m.M
	if aPQ < 0 {
		goto ap
	}
	Vk = m.G1
	aPR = *(*int32)(unsafe.Add(a, uint32(Vk)+uint32(_consts[293])))
	aPS = *(*int32)(unsafe.Add(a, uint32(Vk)+uint32(_consts[294])))
	aPT = m.Env.PyDict_SetItem(m, cZ, aPR, aPS)
	a = m.M
	if aPT < 0 {
		goto ap
	}
	Vl = m.G1
	aPU = *(*int32)(unsafe.Add(a, uint32(Vl)+uint32(_consts[250])))
	aPV = *(*int32)(unsafe.Add(a, uint32(Vl)+uint32(_consts[292])))
	aPW = m.Env.PyDict_SetItem(m, cZ, aPU, aPV)
	a = m.M
	if aPW < 0 {
		goto ap
	}
	r7 = m.G1
	BS = 0
	aPX = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[295])))
	aPY = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[253])))
	aPZ = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[1])))
	aP0 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[296])))
	g7 = Fn4932(m, r7+799504, BS, aPX, BS, aPY, aPZ, aP0)
	a = m.M
	if g7 == BS {
		goto ap
	}
	aP1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g7)+76)) = cZ
	r8 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < r8 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = r8 + 1
	if r8 == 1073741823 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = r8
	if r8 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bd:
	Vm = 0
	Vn = m.G1
	aP2 = *(*int32)(unsafe.Add(a, uint32(Vn)+uint32(_consts[1])))
	aP3 = *(*int32)(unsafe.Add(a, uint32(Vn)+uint32(_consts[295])))
	aP4 = m.Env.PyDict_SetItem(m, aP2, aP3, g7)
	a = m.M
	if !(Vm <= aP4) {
		aZ = Vm
		a0 = g7
		a1 = 264
		goto r
	}
	Vo = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < Vo {
		goto ib
	}
	Vp = Vo + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = Vp
	if Vp != 0 {
		goto ib
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
ib:
	c0 = m.Env.PyDict_New(m)
	a = m.M
	if c0 == 0 {
		s = 1
		r = b
		t = 302
		goto b
	}
	Vq = m.G1
	aP5 = *(*int32)(unsafe.Add(a, uint32(Vq)+uint32(_consts[276])))
	aP6 = *(*int32)(unsafe.Add(a, uint32(Vq)+uint32(_consts[297])))
	aP7 = m.Env.PyDict_SetItem(m, c0, aP5, aP6)
	a = m.M
	if aP7 < 0 {
		goto gv
	}
	Vr = m.G1
	aP8 = *(*int32)(unsafe.Add(a, uint32(Vr)+uint32(_consts[250])))
	aP9 = *(*int32)(unsafe.Add(a, uint32(Vr)+uint32(_consts[298])))
	aQa = m.Env.PyDict_SetItem(m, c0, aP8, aP9)
	a = m.M
	if aQa < 0 {
		goto gv
	}
	r9 = m.G1
	Vs = 0
	aQb = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[299])))
	aQc = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[253])))
	aQd = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[1])))
	aQe = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[300])))
	g8 = Fn4932(m, r9+799520, Vs, aQb, Vs, aQc, aQd, aQe)
	a = m.M
	if g8 == 0 {
		pC = 0
		f = e
		g = b
		h = pC
		i = pC
		j = pC
		k = pC
		l = c0
		n = pC
		o = 302
		p = pC
		goto a
	}
	aQf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g8)+76)) = c0
	sa = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < sa {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = sa + 1
	if sa == 1073741823 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = sa
	if sa != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
be:
	Vt = m.G1
	aQg = *(*int32)(unsafe.Add(a, uint32(Vt)+uint32(_consts[1])))
	aQh = *(*int32)(unsafe.Add(a, uint32(Vt)+uint32(_consts[299])))
	aQi = m.Env.PyDict_SetItem(m, aQg, aQh, g8)
	a = m.M
	if !(0 <= aQi) {
		Vu = 0
		aB = e
		aC = b
		aD = Vu
		aE = g8
		aF = Vu
		aG = 302
		goto q
	}
	Vv = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < Vv {
		goto ic
	}
	Vw = Vv + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = Vw
	if Vw != 0 {
		goto ic
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
ic:
	aQj = m.G1
	aQk = *(*int32)(unsafe.Add(a, uint32(aQj)+uint32(_consts[64])))
	pD = Fn4925(m, aQk)
	a = m.M
	if pD == 0 {
		s = 1
		r = b
		t = 315
		goto b
	}
	aQl = m.G8
	kl = Fn4928(m, aQl, pD)
	a = m.M
	if kl == 0 {
		Vx = 0
		aB = e
		aC = b
		aD = Vx
		aE = pD
		aF = Vx
		aG = 315
		goto q
	}
	Vy = *(*int32)(unsafe.Add(a, uint32(pD)))
	if 1073741823 < Vy {
		goto id
	}
	Vz = Vy + -1
	*(*int32)(unsafe.Add(a, uint32(pD))) = Vz
	if Vz != 0 {
		goto id
	}
	m.Env.X_Py_Dealloc(m, pD)
	a = m.M
id:
	aQm = m.G1
	aQn = *(*int32)(unsafe.Add(a, uint32(aQm)+uint32(_consts[113])))
	pE = Fn4925(m, aQn)
	a = m.M
	if pE == 0 {
		pF = 0
		f = e
		g = b
		h = pF
		i = pF
		j = pF
		k = pF
		l = kl
		n = pF
		o = 315
		p = pF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kl
	pG = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if pG == 0 {
		sb = 0
		f = e
		g = b
		h = sb
		i = sb
		j = pE
		k = sb
		l = kl
		n = sb
		o = 315
		p = sb
		goto a
	}
	VA = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < VA {
		goto ie
	}
	VB = VA + -1
	*(*int32)(unsafe.Add(a, uint32(kl))) = VB
	if VB != 0 {
		goto ie
	}
	m.Env.X_Py_Dealloc(m, kl)
	a = m.M
ie:
	VC = *(*int32)(unsafe.Add(a, uint32(pE)))
	if 1073741823 < VC {
		goto ig
	}
	VD = VC + -1
	*(*int32)(unsafe.Add(a, uint32(pE))) = VD
	if VD != 0 {
		goto ig
	}
	m.Env.X_Py_Dealloc(m, pE)
	a = m.M
ig:
	aQo = m.G9
	pH = Fn4928(m, aQo, pG)
	a = m.M
	if pH == 0 {
		GJ = pG
		GK = 315
		goto a1
	}
	VE = *(*int32)(unsafe.Add(a, uint32(pG)))
	if 1073741823 < VE {
		goto ih
	}
	VF = VE + -1
	*(*int32)(unsafe.Add(a, uint32(pG))) = VF
	if VF != 0 {
		goto ih
	}
	m.Env.X_Py_Dealloc(m, pG)
	a = m.M
ih:
	VG = m.G1
	aQp = *(*int32)(unsafe.Add(a, uint32(VG)+uint32(_consts[1])))
	aQq = *(*int32)(unsafe.Add(a, uint32(VG)+uint32(_consts[301])))
	aQr = m.Env.PyDict_SetItem(m, aQp, aQq, pH)
	a = m.M
	if !(0 <= aQr) {
		VH = 0
		aB = e
		aC = b
		aD = VH
		aE = pH
		aF = VH
		aG = 315
		goto q
	}
	VI = *(*int32)(unsafe.Add(a, uint32(pH)))
	if 1073741823 < VI {
		goto ii
	}
	VJ = VI + -1
	*(*int32)(unsafe.Add(a, uint32(pH))) = VJ
	if VJ != 0 {
		goto ii
	}
	m.Env.X_Py_Dealloc(m, pH)
	a = m.M
ii:
	cb = m.Env.PyDict_New(m)
	a = m.M
	if cb == 0 {
		s = 1
		r = b
		t = 318
		goto b
	}
	VK = m.G1
	aQs = *(*int32)(unsafe.Add(a, uint32(VK)+uint32(_consts[302])))
	aQt = *(*int32)(unsafe.Add(a, uint32(VK)+uint32(_consts[303])))
	aQu = m.Env.PyDict_SetItem(m, cb, aQs, aQt)
	a = m.M
	if aQu < 0 {
		goto T
	}
	VL = m.G1
	aQv = *(*int32)(unsafe.Add(a, uint32(VL)+uint32(_consts[304])))
	aQw = *(*int32)(unsafe.Add(a, uint32(VL)+uint32(_consts[64])))
	aQx = m.Env.PyDict_SetItem(m, cb, aQv, aQw)
	a = m.M
	if aQx < 0 {
		goto T
	}
	VM = m.G1
	aQy = *(*int32)(unsafe.Add(a, uint32(VM)+uint32(_consts[255])))
	aQz = *(*int32)(unsafe.Add(a, uint32(VM)+uint32(_consts[82])))
	aQA = m.Env.PyDict_SetItem(m, cb, aQy, aQz)
	a = m.M
	if aQA < 0 {
		goto T
	}
	VN = m.G1
	aQB = *(*int32)(unsafe.Add(a, uint32(VN)+uint32(_consts[250])))
	aQC = *(*int32)(unsafe.Add(a, uint32(VN)+uint32(_consts[82])))
	aQD = m.Env.PyDict_SetItem(m, cb, aQB, aQC)
	a = m.M
	if aQD < 0 {
		goto T
	}
	sc = m.G1
	BT = 0
	aQE = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[305])))
	aQF = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[253])))
	aQG = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[1])))
	aQH = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[306])))
	g9 = Fn4932(m, sc+799536, BT, aQE, BT, aQF, aQG, aQH)
	a = m.M
	if g9 == BT {
		goto T
	}
	aQI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g9)+76)) = cb
	sd = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < sd {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = sd + 1
	if sd == 1073741823 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = sd
	if sd != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bf:
	VO = m.G1
	aQJ = *(*int32)(unsafe.Add(a, uint32(VO)+uint32(_consts[1])))
	aQK = *(*int32)(unsafe.Add(a, uint32(VO)+uint32(_consts[305])))
	aQL = m.Env.PyDict_SetItem(m, aQJ, aQK, g9)
	a = m.M
	if !(0 <= aQL) {
		GJ = g9
		GK = 318
		goto a1
	}
	VP = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < VP {
		goto ij
	}
	VQ = VP + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = VQ
	if VQ != 0 {
		goto ij
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
ij:
	aQM = m.G1
	aQN = *(*int32)(unsafe.Add(a, uint32(aQM)+uint32(_consts[114])))
	ha = Fn4925(m, aQN)
	a = m.M
	if ha == 0 {
		s = 1
		r = b
		t = 353
		goto b
	}
	aQO = m.G1
	aQP = *(*int32)(unsafe.Add(a, uint32(aQO)+uint32(_consts[120])))
	km = Fn4925(m, aQP)
	a = m.M
	if km == 0 {
		GJ = ha
		GK = 354
		goto a1
	}
	aQQ = m.G1
	aQR = *(*int32)(unsafe.Add(a, uint32(aQQ)+uint32(_consts[115])))
	pI = Fn4925(m, aQR)
	a = m.M
	if pI == 0 {
		ayx = ha
		ayy = km
		ayz = 355
		goto gw
	}
	aQS = m.G1
	aQT = *(*int32)(unsafe.Add(a, uint32(aQS)+uint32(_consts[116])))
	pJ = Fn4925(m, aQT)
	a = m.M
	if pJ == 0 {
		VR = 0
		ayt = VR
		ayu = VR
		ayv = 356
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pJ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = km
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ha
	pK = m.Env.PyTuple_FromArray(m, b+48, int32(4))
	a = m.M
	if pK == 0 {
		ayt = 0
		ayu = pJ
		ayv = 353
		goto gx
	}
	VS = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < VS {
		goto ik
	}
	VT = VS + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = VT
	if VT != 0 {
		goto ik
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
ik:
	VU = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < VU {
		goto il
	}
	VV = VU + -1
	*(*int32)(unsafe.Add(a, uint32(km))) = VV
	if VV != 0 {
		goto il
	}
	m.Env.X_Py_Dealloc(m, km)
	a = m.M
il:
	VW = *(*int32)(unsafe.Add(a, uint32(pI)))
	if 1073741823 < VW {
		goto im
	}
	VX = VW + -1
	*(*int32)(unsafe.Add(a, uint32(pI))) = VX
	if VX != 0 {
		goto im
	}
	m.Env.X_Py_Dealloc(m, pI)
	a = m.M
im:
	VY = *(*int32)(unsafe.Add(a, uint32(pJ)))
	if 1073741823 < VY {
		goto in
	}
	VZ = VY + -1
	*(*int32)(unsafe.Add(a, uint32(pJ))) = VZ
	if VZ != 0 {
		goto in
	}
	m.Env.X_Py_Dealloc(m, pJ)
	a = m.M
in:
	V0 = m.G1
	aQU = *(*int32)(unsafe.Add(a, uint32(V0)+uint32(_consts[1])))
	aQV = *(*int32)(unsafe.Add(a, uint32(V0)+uint32(_consts[307])))
	aQW = m.Env.PyDict_SetItem(m, aQU, aQV, pK)
	a = m.M
	if !(0 <= aQW) {
		yW = 0
		rl = e
		rm = b
		rn = yW
		ro = yW
		rp = yW
		rq = pK
		rr = yW
		rs = 352
		goto aP
	}
	V1 = *(*int32)(unsafe.Add(a, uint32(pK)))
	if 1073741823 < V1 {
		goto io
	}
	V2 = V1 + -1
	*(*int32)(unsafe.Add(a, uint32(pK))) = V2
	if V2 != 0 {
		goto io
	}
	m.Env.X_Py_Dealloc(m, pK)
	a = m.M
io:
	dQ = m.Env.PyDict_New(m)
	a = m.M
	if dQ == 0 {
		s = 1
		r = b
		t = 361
		goto b
	}
	V3 = m.G1
	aQX = *(*int32)(unsafe.Add(a, uint32(V3)+uint32(_consts[308])))
	aQY = *(*int32)(unsafe.Add(a, uint32(V3)+uint32(_consts[309])))
	aQZ = m.Env.PyDict_SetItem(m, dQ, aQX, aQY)
	a = m.M
	if aQZ < 0 {
		goto a2
	}
	V4 = m.G1
	aQ0 = *(*int32)(unsafe.Add(a, uint32(V4)+uint32(_consts[250])))
	aQ1 = *(*int32)(unsafe.Add(a, uint32(V4)+uint32(_consts[310])))
	aQ2 = m.Env.PyDict_SetItem(m, dQ, aQ0, aQ1)
	a = m.M
	if aQ2 < 0 {
		goto a2
	}
	se = m.G1
	BU = 0
	aQ3 = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[311])))
	aQ4 = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[253])))
	aQ5 = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[1])))
	aQ6 = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[312])))
	hb = Fn4932(m, se+799552, BU, aQ3, BU, aQ4, aQ5, aQ6)
	a = m.M
	if hb == BU {
		goto a2
	}
	aQ7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hb)+76)) = dQ
	sf = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < sf {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = sf + 1
	if sf == 1073741823 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = sf
	if sf != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
bg:
	V5 = m.G1
	aQ8 = *(*int32)(unsafe.Add(a, uint32(V5)+uint32(_consts[1])))
	aQ9 = *(*int32)(unsafe.Add(a, uint32(V5)+uint32(_consts[311])))
	aRa = m.Env.PyDict_SetItem(m, aQ8, aQ9, hb)
	a = m.M
	if !(0 <= aRa) {
		mU = e
		mV = b
		mW = 0
		mX = hb
		mY = 361
		goto af
	}
	V6 = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < V6 {
		goto ip
	}
	V7 = V6 + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = V7
	if V7 != 0 {
		goto ip
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
ip:
	aRb = m.G13
	aRc = *(*int32)(unsafe.Add(a, uint32(aRb)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aRc
	bm = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bm == 0 {
		s = 1
		r = b
		t = 392
		goto b
	}
	V8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < V8 {
		goto rS
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = V8 + 1
rS:
	bN = Fn4933(m, bm)
	a = m.M
	if bN == 0 {
		BV = 0
		rl = e
		rm = b
		rn = BV
		ro = BV
		rp = BV
		rq = bm
		rr = bm
		rs = 392
		goto aP
	}
	V9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < V9 {
		goto iq
	}
	Wa = V9 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = Wa
	if Wa != 0 {
		goto iq
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
iq:
	yX = 392
	dR = Fn4934(m, bN)
	a = m.M
	if dR == 0 {
		Wb = 0
		mO = Wb
		mP = Wb
		mQ = bN
		mR = bm
		mS = yX
		goto G
	}
	BW = m.G1
	Wc = *(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[313])))
	aRd = *(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[253])))
	aRe = *(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[314])))
	dS = Fn4935(m, dR, bN, Wc, Wc, aRd, aRe)
	a = m.M
	if dS == 0 {
		Wd = 0
		ayq = Wd
		ayr = Wd
		goto gy
	}
	if bN == bm {
		goto rT
	}
	aRf = m.G1
	aRg = m.Env.PyDict_SetItemString(m, dS, aRf+95045, bm)
	a = m.M
	if !(0 <= aRg) {
		ayq = 0
		ayr = dS
		goto gy
	}
rT:
	We = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < We {
		goto ir
	}
	Wf = We + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = Wf
	if Wf != 0 {
		goto ir
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ir:
	aRh = m.G1
	aRi = *(*int32)(unsafe.Add(a, uint32(aRh)+uint32(_consts[313])))
	kn = Fn4936(m, dR, aRi, bN, dS)
	a = m.M
	if kn == 0 {
		yY = 0
		f = e
		g = b
		h = yY
		i = yY
		j = dS
		k = dR
		l = bN
		n = yY
		o = yX
		p = yY
		goto a
	}
	aRj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kn)
	a = m.M
	Wg = m.G1
	aRk = *(*int32)(unsafe.Add(a, uint32(Wg)+uint32(_consts[1])))
	aRl = *(*int32)(unsafe.Add(a, uint32(Wg)+uint32(_consts[313])))
	aRm = m.Env.PyDict_SetItem(m, aRk, aRl, kn)
	a = m.M
	if !(0 <= aRm) {
		BX = 0
		f = e
		g = b
		h = BX
		i = BX
		j = dS
		k = dR
		l = bN
		n = kn
		o = yX
		p = BX
		goto a
	}
	Wh = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < Wh {
		goto is
	}
	Wi = Wh + -1
	*(*int32)(unsafe.Add(a, uint32(kn))) = Wi
	if Wi != 0 {
		goto is
	}
	m.Env.X_Py_Dealloc(m, kn)
	a = m.M
is:
	Wj = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < Wj {
		goto it
	}
	Wk = Wj + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = Wk
	if Wk != 0 {
		goto it
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
it:
	Wl = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < Wl {
		goto iu
	}
	Wm = Wl + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = Wm
	if Wm != 0 {
		goto iu
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
iu:
	Wn = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < Wn {
		goto iv
	}
	Wo = Wn + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = Wo
	if Wo != 0 {
		goto iv
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
iv:
	yZ = m.G1
	aRn = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[4])))
	Wp = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[315])))
	aRo = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[253])))
	aRp = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[316])))
	c = Fn4935(m, 0, aRn, Wp, Wp, aRo, aRp)
	a = m.M
	if c == 0 {
		s = 1
		r = b
		t = 396
		goto b
	}
	d = m.Env.PyList_New(m, int32(0))
	a = m.M
	if d == 0 {
		BY = 0
		mO = BY
		mP = BY
		mQ = c
		mR = BY
		mS = 396
		goto G
	}
	dT = m.Env.PyDict_New(m)
	a = m.M
	if dT == 0 {
		aZ = d
		a0 = c
		a1 = 396
		goto r
	}
	Wq = m.G1
	aRq = *(*int32)(unsafe.Add(a, uint32(Wq)+uint32(_consts[317])))
	aRr = *(*int32)(unsafe.Add(a, uint32(Wq)+uint32(_consts[318])))
	aRs = m.Env.PyDict_SetItem(m, dT, aRq, aRr)
	a = m.M
	if aRs < 0 {
		goto a3
	}
	Wr = m.G1
	aRt = *(*int32)(unsafe.Add(a, uint32(Wr)+uint32(_consts[319])))
	aRu = *(*int32)(unsafe.Add(a, uint32(Wr)+uint32(_consts[318])))
	aRv = m.Env.PyDict_SetItem(m, dT, aRt, aRu)
	a = m.M
	if aRv < 0 {
		goto a3
	}
	aRw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aRx = m.G9
	aRy = m.G1
	Ws = *(*int32)(unsafe.Add(a, uint32(aRy)+uint32(_consts[320])))
	if aRw != aRx {
		goto rU
	}
	aRz = m.Env.PyDict_SetItem(m, c, Ws, dT)
	a = m.M
	Wt = aRz
rV:
	if Wt < 0 {
		goto a3
	}
	Wu = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < Wu {
		goto iw
	}
	Wv = Wu + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = Wv
	if Wv != 0 {
		goto iw
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
iw:
	aRB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aRC = m.G9
	Ww = m.G1
	Wx = *(*int32)(unsafe.Add(a, uint32(Ww)+uint32(_consts[321])))
	Wy = *(*int32)(unsafe.Add(a, uint32(Ww)+uint32(_consts[322])))
	if aRB != aRC {
		goto rW
	}
	aRD = m.Env.PyDict_SetItem(m, c, Wy, Wx)
	a = m.M
	Wz = aRD
rX:
	BZ = 0
	if BZ <= Wz {
		goto rY
	}
	WA = 0
	w0 = WA
	w1 = WA
	w2 = 399
	w3 = BZ
	goto V
rU:
	aRA = m.Env.PyObject_SetItem(m, c, Ws, dT)
	a = m.M
	Wt = aRA
	goto rV
rW:
	aRE = m.Env.PyObject_SetItem(m, c, Wy, Wx)
	a = m.M
	Wz = aRE
	goto rX
rY:
	cc = m.Env.PyDict_New(m)
	a = m.M
	if cc == 0 {
		WB = 0
		w0 = WB
		w1 = WB
		w2 = 408
		w3 = BZ
		goto V
	}
	WC = m.G1
	aRF = *(*int32)(unsafe.Add(a, uint32(WC)+uint32(_consts[323])))
	aRG = *(*int32)(unsafe.Add(a, uint32(WC)+uint32(_consts[147])))
	aRH = m.Env.PyDict_SetItem(m, cc, aRF, aRG)
	a = m.M
	if aRH < 0 {
		goto U
	}
	WD = m.G1
	aRI = *(*int32)(unsafe.Add(a, uint32(WD)+uint32(_consts[324])))
	aRJ = *(*int32)(unsafe.Add(a, uint32(WD)+uint32(_consts[325])))
	aRK = m.Env.PyDict_SetItem(m, cc, aRI, aRJ)
	a = m.M
	if aRK < 0 {
		goto U
	}
	WE = m.G1
	aRL = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[326])))
	aRM = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[327])))
	aRN = m.Env.PyDict_SetItem(m, cc, aRL, aRM)
	a = m.M
	if aRN < 0 {
		goto U
	}
	WF = m.G1
	aRO = *(*int32)(unsafe.Add(a, uint32(WF)+uint32(_consts[250])))
	aRP = *(*int32)(unsafe.Add(a, uint32(WF)+uint32(_consts[284])))
	aRQ = m.Env.PyDict_SetItem(m, cc, aRO, aRP)
	a = m.M
	if aRQ < 0 {
		goto U
	}
	sg = m.G1
	B0 = 0
	aRR = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[328])))
	aRS = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[253])))
	aRT = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[1])))
	aRU = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[329])))
	c1 = Fn4932(m, sg+799568, B0, aRR, B0, aRS, aRT, aRU)
	a = m.M
	if c1 == B0 {
		goto U
	}
	aRV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c1)
	a = m.M
	aRW = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(aRW)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(c1)+64)) = B1
	WG = *(*int32)(unsafe.Add(a, uint32(B1)))
	if 1073741823 < WG {
		goto rZ
	}
	*(*int32)(unsafe.Add(a, uint32(B1))) = WG + 1
rZ:
	*(*int32)(unsafe.Add(a, uint32(c1)+76)) = cc
	sh = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < sh {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = sh + 1
	if sh == 1073741823 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = sh
	if sh != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bh:
	aRX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aRY = m.G9
	aRZ = m.G1
	WH = *(*int32)(unsafe.Add(a, uint32(aRZ)+uint32(_consts[331])))
	if aRX != aRY {
		goto r0
	}
	aR0 = m.Env.PyDict_SetItem(m, c, WH, c1)
	a = m.M
	WI = aR0
r1:
	if 0 <= WI {
		goto r2
	}
	ak = 0
	al = d
	am = c
	an = c1
	ao = 408
	goto g
r0:
	aR1 = m.Env.PyObject_SetItem(m, c, WH, c1)
	a = m.M
	WI = aR1
	goto r1
r2:
	WJ = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < WJ {
		goto ix
	}
	WK = WJ + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = WK
	if WK != 0 {
		goto ix
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
ix:
	q = m.Env.X_PyDict_NewPresized(m, int32(55))
	a = m.M
	if q == 0 {
		aZ = d
		a0 = c
		a1 = 425
		goto r
	}
	aR2 = m.G1
	aR3 = *(*int32)(unsafe.Add(a, uint32(aR2)+uint32(_consts[257])))
	hc = Fn4925(m, aR3)
	a = m.M
	if hc == 0 {
		aA = 425
		goto m
	}
	aR4 = m.G1
	aR5 = *(*int32)(unsafe.Add(a, uint32(aR4)+uint32(_consts[87])))
	hd = Fn4925(m, aR5)
	a = m.M
	if hd == 0 {
		mM = 425
		mN = hc
		goto H
	}
	aR6 = m.G1
	WL = *(*int32)(unsafe.Add(a, uint32(aR6)+uint32(_consts[332])))
	aR7 = *(*int32)(unsafe.Add(a, uint32(hd)+4))
	WM = *(*int32)(unsafe.Add(a, uint32(aR7)+72))
	if WM == 0 {
		goto r3
	}
	aR8 = m.T0[WM].(func(*base.Module, int32, int32) int32)(m, hd, WL)
	a = m.M
	pL = aR8
r4:
	if pL != 0 {
		goto r5
	}
	GE = 425
	GF = hc
	GG = 0
	GH = hd
	goto a4
r3:
	aR9 = m.Env.PyObject_GetAttr(m, hd, WL)
	a = m.M
	pL = aR9
	goto r4
r5:
	WN = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < WN {
		goto iy
	}
	WO = WN + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = WO
	if WO != 0 {
		goto iy
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
iy:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	si = Fn4931(m, pL, b+52, -2147483648)
	a = m.M
	WP = *(*int32)(unsafe.Add(a, uint32(pL)))
	if 1073741823 < WP {
		goto iz
	}
	WQ = WP + -1
	*(*int32)(unsafe.Add(a, uint32(pL))) = WQ
	if WQ != 0 {
		goto iz
	}
	m.Env.X_Py_Dealloc(m, pL)
	a = m.M
iz:
	aT = 425
	if si == 0 {
		ap = aT
		aq = hc
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = si
	pM = Fn4931(m, hc, b+52, -2147483647)
	a = m.M
	WR = *(*int32)(unsafe.Add(a, uint32(si)))
	if 1073741823 < WR {
		goto iA
	}
	WS = WR + -1
	*(*int32)(unsafe.Add(a, uint32(si))) = WS
	if WS != 0 {
		goto iA
	}
	m.Env.X_Py_Dealloc(m, si)
	a = m.M
iA:
	WT = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < WT {
		goto iB
	}
	WU = WT + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = WU
	if WU != 0 {
		goto iB
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
iB:
	if pM == 0 {
		ap = aT
		aq = 0
		goto h
	}
	aSa = m.G26
	aSb = m.Env.PyDict_SetItem(m, q, aSa, pM)
	a = m.M
	if !(0 <= aSb) {
		bb = 0
		bc = pM
		bd = d
		be = c
		bf = q
		bg = aT
		goto t
	}
	WV = *(*int32)(unsafe.Add(a, uint32(pM)))
	if 1073741823 < WV {
		goto iC
	}
	WW = WV + -1
	*(*int32)(unsafe.Add(a, uint32(pM))) = WW
	if WW != 0 {
		goto iC
	}
	m.Env.X_Py_Dealloc(m, pM)
	a = m.M
iC:
	aSc = m.G1
	aSd = *(*int32)(unsafe.Add(a, uint32(aSc)+uint32(_consts[257])))
	he = Fn4925(m, aSd)
	a = m.M
	if he == 0 {
		goto gz
	}
	aSe = m.G1
	aSf = *(*int32)(unsafe.Add(a, uint32(aSe)+uint32(_consts[87])))
	hf = Fn4925(m, aSf)
	a = m.M
	if hf == 0 {
		wY = he
		wZ = 426
		goto W
	}
	aSg = m.G1
	WX = *(*int32)(unsafe.Add(a, uint32(aSg)+uint32(_consts[333])))
	aSh = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	WY = *(*int32)(unsafe.Add(a, uint32(aSh)+72))
	if WY == 0 {
		goto r6
	}
	aSi = m.T0[WY].(func(*base.Module, int32, int32) int32)(m, hf, WX)
	a = m.M
	pN = aSi
r7:
	if pN != 0 {
		goto r8
	}
	y0 = 0
	xd = he
	xe = y0
	xf = y0
	xg = y0
	xh = d
	xi = c
	xj = q
	xk = 426
	xl = y0
	xm = hf
	goto ad
r6:
	aSj = m.Env.PyObject_GetAttr(m, hf, WX)
	a = m.M
	pN = aSj
	goto r7
r8:
	WZ = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < WZ {
		goto iD
	}
	W0 = WZ + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = W0
	if W0 != 0 {
		goto iD
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
iD:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sj = Fn4931(m, pN, b+52, -2147483648)
	a = m.M
	W1 = *(*int32)(unsafe.Add(a, uint32(pN)))
	if 1073741823 < W1 {
		goto iE
	}
	W2 = W1 + -1
	*(*int32)(unsafe.Add(a, uint32(pN))) = W2
	if W2 != 0 {
		goto iE
	}
	m.Env.X_Py_Dealloc(m, pN)
	a = m.M
iE:
	if sj == 0 {
		ayb = he
		ayc = 426
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sj
	pO = Fn4931(m, he, b+52, -2147483647)
	a = m.M
	W3 = *(*int32)(unsafe.Add(a, uint32(sj)))
	if 1073741823 < W3 {
		goto iF
	}
	W4 = W3 + -1
	*(*int32)(unsafe.Add(a, uint32(sj))) = W4
	if W4 != 0 {
		goto iF
	}
	m.Env.X_Py_Dealloc(m, sj)
	a = m.M
iF:
	W5 = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < W5 {
		goto iG
	}
	W6 = W5 + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = W6
	if W6 != 0 {
		goto iG
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
iG:
	if pO == 0 {
		goto gz
	}
	aSk = m.G30
	aSl = m.Env.PyDict_SetItem(m, q, aSk, pO)
	a = m.M
	if !(0 <= aSl) {
		bb = 0
		bc = pO
		bd = d
		be = c
		bf = q
		bg = aT
		goto t
	}
	W7 = *(*int32)(unsafe.Add(a, uint32(pO)))
	if 1073741823 < W7 {
		goto iH
	}
	W8 = W7 + -1
	*(*int32)(unsafe.Add(a, uint32(pO))) = W8
	if W8 != 0 {
		goto iH
	}
	m.Env.X_Py_Dealloc(m, pO)
	a = m.M
iH:
	aSm = m.G1
	aSn = *(*int32)(unsafe.Add(a, uint32(aSm)+uint32(_consts[257])))
	hg = Fn4925(m, aSn)
	a = m.M
	if hg == 0 {
		aA = 427
		goto m
	}
	aSo = m.G1
	aSp = *(*int32)(unsafe.Add(a, uint32(aSo)+uint32(_consts[87])))
	hh = Fn4925(m, aSp)
	a = m.M
	if hh == 0 {
		B2 = 0
		f = e
		g = b
		h = B2
		i = hg
		j = B2
		k = d
		l = c
		n = q
		o = 427
		p = B2
		goto a
	}
	aSq = m.G1
	W9 = *(*int32)(unsafe.Add(a, uint32(aSq)+uint32(_consts[334])))
	aSr = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	Xa = *(*int32)(unsafe.Add(a, uint32(aSr)+72))
	if Xa == 0 {
		goto r9
	}
	aSs = m.T0[Xa].(func(*base.Module, int32, int32) int32)(m, hh, W9)
	a = m.M
	pP = aSs
sa:
	if pP != 0 {
		goto sb
	}
	B3 = 0
	ax4 = hg
	ax5 = hh
	ax6 = 427
	ax7 = B3
	ax8 = B3
	ax9 = B3
	goto gD
r9:
	aSt = m.Env.PyObject_GetAttr(m, hh, W9)
	a = m.M
	pP = aSt
	goto sa
sb:
	Xb = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < Xb {
		goto iI
	}
	Xc = Xb + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = Xc
	if Xc != 0 {
		goto iI
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
iI:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sk = Fn4931(m, pP, b+52, -2147483648)
	a = m.M
	Xd = *(*int32)(unsafe.Add(a, uint32(pP)))
	if 1073741823 < Xd {
		goto iJ
	}
	Xe = Xd + -1
	*(*int32)(unsafe.Add(a, uint32(pP))) = Xe
	if Xe != 0 {
		goto iJ
	}
	m.Env.X_Py_Dealloc(m, pP)
	a = m.M
iJ:
	if sk == 0 {
		B4 = 0
		f = e
		g = b
		h = B4
		i = hg
		j = B4
		k = d
		l = c
		n = q
		o = 427
		p = B4
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sk
	pQ = Fn4931(m, hg, b+52, -2147483647)
	a = m.M
	Xf = *(*int32)(unsafe.Add(a, uint32(sk)))
	if 1073741823 < Xf {
		goto iK
	}
	Xg = Xf + -1
	*(*int32)(unsafe.Add(a, uint32(sk))) = Xg
	if Xg != 0 {
		goto iK
	}
	m.Env.X_Py_Dealloc(m, sk)
	a = m.M
iK:
	Xh = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < Xh {
		goto iL
	}
	Xi = Xh + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = Xi
	if Xi != 0 {
		goto iL
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
iL:
	if pQ == 0 {
		ap = 427
		aq = 0
		goto h
	}
	aSu = m.G24
	aSv = m.Env.PyDict_SetItem(m, q, aSu, pQ)
	a = m.M
	if !(0 <= aSv) {
		bb = 0
		bc = pQ
		bd = d
		be = c
		bf = q
		bg = aT
		goto t
	}
	Xj = *(*int32)(unsafe.Add(a, uint32(pQ)))
	if 1073741823 < Xj {
		goto iM
	}
	Xk = Xj + -1
	*(*int32)(unsafe.Add(a, uint32(pQ))) = Xk
	if Xk != 0 {
		goto iM
	}
	m.Env.X_Py_Dealloc(m, pQ)
	a = m.M
iM:
	aSw = m.G1
	aSx = *(*int32)(unsafe.Add(a, uint32(aSw)+uint32(_consts[257])))
	hi = Fn4925(m, aSx)
	a = m.M
	if hi == 0 {
		aA = 428
		goto m
	}
	aSy = m.G1
	aSz = *(*int32)(unsafe.Add(a, uint32(aSy)+uint32(_consts[87])))
	hj = Fn4925(m, aSz)
	a = m.M
	if hj == 0 {
		mM = 428
		mN = hi
		goto H
	}
	aSA = m.G1
	Xl = *(*int32)(unsafe.Add(a, uint32(aSA)+uint32(_consts[335])))
	aSB = *(*int32)(unsafe.Add(a, uint32(hj)+4))
	Xm = *(*int32)(unsafe.Add(a, uint32(aSB)+72))
	if Xm == 0 {
		goto sc
	}
	aSC = m.T0[Xm].(func(*base.Module, int32, int32) int32)(m, hj, Xl)
	a = m.M
	pR = aSC
sd:
	if pR != 0 {
		goto se
	}
	GE = 428
	GF = hi
	GG = 0
	GH = hj
	goto a4
sc:
	aSD = m.Env.PyObject_GetAttr(m, hj, Xl)
	a = m.M
	pR = aSD
	goto sd
se:
	Xn = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < Xn {
		goto iN
	}
	Xo = Xn + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = Xo
	if Xo != 0 {
		goto iN
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
iN:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sl = Fn4931(m, pR, b+52, -2147483648)
	a = m.M
	Xp = *(*int32)(unsafe.Add(a, uint32(pR)))
	if 1073741823 < Xp {
		goto iO
	}
	Xq = Xp + -1
	*(*int32)(unsafe.Add(a, uint32(pR))) = Xq
	if Xq != 0 {
		goto iO
	}
	m.Env.X_Py_Dealloc(m, pR)
	a = m.M
iO:
	if sl == 0 {
		ap = 428
		aq = hi
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sl
	pS = Fn4931(m, hi, b+52, -2147483647)
	a = m.M
	Xr = *(*int32)(unsafe.Add(a, uint32(sl)))
	if 1073741823 < Xr {
		goto iP
	}
	Xs = Xr + -1
	*(*int32)(unsafe.Add(a, uint32(sl))) = Xs
	if Xs != 0 {
		goto iP
	}
	m.Env.X_Py_Dealloc(m, sl)
	a = m.M
iP:
	Xt = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < Xt {
		goto iQ
	}
	Xu = Xt + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = Xu
	if Xu != 0 {
		goto iQ
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
iQ:
	if pS == 0 {
		ap = 428
		aq = 0
		goto h
	}
	aSE = m.G25
	aSF = m.Env.PyDict_SetItem(m, q, aSE, pS)
	a = m.M
	if !(0 <= aSF) {
		bb = 0
		bc = pS
		bd = d
		be = c
		bf = q
		bg = aT
		goto t
	}
	Xv = *(*int32)(unsafe.Add(a, uint32(pS)))
	if 1073741823 < Xv {
		goto iR
	}
	Xw = Xv + -1
	*(*int32)(unsafe.Add(a, uint32(pS))) = Xw
	if Xw != 0 {
		goto iR
	}
	m.Env.X_Py_Dealloc(m, pS)
	a = m.M
iR:
	aSG = m.G1
	aSH = *(*int32)(unsafe.Add(a, uint32(aSG)+uint32(_consts[257])))
	hk = Fn4925(m, aSH)
	a = m.M
	if hk == 0 {
		goto gE
	}
	aSI = m.G1
	aSJ = *(*int32)(unsafe.Add(a, uint32(aSI)+uint32(_consts[87])))
	hl = Fn4925(m, aSJ)
	a = m.M
	if hl == 0 {
		wY = hk
		wZ = 429
		goto W
	}
	aSK = m.G1
	Xx = *(*int32)(unsafe.Add(a, uint32(aSK)+uint32(_consts[336])))
	aSL = *(*int32)(unsafe.Add(a, uint32(hl)+4))
	Xy = *(*int32)(unsafe.Add(a, uint32(aSL)+72))
	if Xy == 0 {
		goto sf
	}
	aSM = m.T0[Xy].(func(*base.Module, int32, int32) int32)(m, hl, Xx)
	a = m.M
	pT = aSM
sg:
	if pT != 0 {
		goto sh
	}
	y1 = 0
	xd = hk
	xe = y1
	xf = y1
	xg = y1
	xh = d
	xi = c
	xj = q
	xk = 429
	xl = y1
	xm = hl
	goto ad
sf:
	aSN = m.Env.PyObject_GetAttr(m, hl, Xx)
	a = m.M
	pT = aSN
	goto sg
sh:
	Xz = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < Xz {
		goto iS
	}
	XA = Xz + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = XA
	if XA != 0 {
		goto iS
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
iS:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sm = Fn4931(m, pT, b+52, -2147483648)
	a = m.M
	XB = *(*int32)(unsafe.Add(a, uint32(pT)))
	if 1073741823 < XB {
		goto iT
	}
	XC = XB + -1
	*(*int32)(unsafe.Add(a, uint32(pT))) = XC
	if XC != 0 {
		goto iT
	}
	m.Env.X_Py_Dealloc(m, pT)
	a = m.M
iT:
	if sm == 0 {
		ayb = hk
		ayc = 429
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sm
	pU = Fn4931(m, hk, b+52, -2147483647)
	a = m.M
	XD = *(*int32)(unsafe.Add(a, uint32(sm)))
	if 1073741823 < XD {
		goto iU
	}
	XE = XD + -1
	*(*int32)(unsafe.Add(a, uint32(sm))) = XE
	if XE != 0 {
		goto iU
	}
	m.Env.X_Py_Dealloc(m, sm)
	a = m.M
iU:
	XF = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < XF {
		goto iV
	}
	XG = XF + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = XG
	if XG != 0 {
		goto iV
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
iV:
	if pU == 0 {
		goto gE
	}
	aSO = m.G42
	aSP = m.Env.PyDict_SetItem(m, q, aSO, pU)
	a = m.M
	if !(0 <= aSP) {
		bb = 0
		bc = pU
		bd = d
		be = c
		bf = q
		bg = aT
		goto t
	}
	XH = *(*int32)(unsafe.Add(a, uint32(pU)))
	if 1073741823 < XH {
		goto iW
	}
	XI = XH + -1
	*(*int32)(unsafe.Add(a, uint32(pU))) = XI
	if XI != 0 {
		goto iW
	}
	m.Env.X_Py_Dealloc(m, pU)
	a = m.M
iW:
	aSQ = m.G1
	aSR = *(*int32)(unsafe.Add(a, uint32(aSQ)+uint32(_consts[257])))
	hm = Fn4925(m, aSR)
	a = m.M
	if hm == 0 {
		aA = 430
		goto m
	}
	aSS = m.G1
	aST = *(*int32)(unsafe.Add(a, uint32(aSS)+uint32(_consts[87])))
	hn = Fn4925(m, aST)
	a = m.M
	if hn == 0 {
		B5 = 0
		f = e
		g = b
		h = B5
		i = hm
		j = B5
		k = d
		l = c
		n = q
		o = 430
		p = B5
		goto a
	}
	aSU = m.G1
	XJ = *(*int32)(unsafe.Add(a, uint32(aSU)+uint32(_consts[337])))
	aSV = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	XK = *(*int32)(unsafe.Add(a, uint32(aSV)+72))
	if XK == 0 {
		goto si
	}
	aSW = m.T0[XK].(func(*base.Module, int32, int32) int32)(m, hn, XJ)
	a = m.M
	pV = aSW
sj:
	if pV != 0 {
		goto sk
	}
	B6 = 0
	ax4 = hm
	ax5 = hn
	ax6 = 430
	ax7 = B6
	ax8 = B6
	ax9 = B6
	goto gD
si:
	aSX = m.Env.PyObject_GetAttr(m, hn, XJ)
	a = m.M
	pV = aSX
	goto sj
sk:
	XL = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < XL {
		goto iX
	}
	XM = XL + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = XM
	if XM != 0 {
		goto iX
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
iX:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sn = Fn4931(m, pV, b+52, -2147483648)
	a = m.M
	XN = *(*int32)(unsafe.Add(a, uint32(pV)))
	if 1073741823 < XN {
		goto iY
	}
	XO = XN + -1
	*(*int32)(unsafe.Add(a, uint32(pV))) = XO
	if XO != 0 {
		goto iY
	}
	m.Env.X_Py_Dealloc(m, pV)
	a = m.M
iY:
	if sn == 0 {
		B7 = 0
		f = e
		g = b
		h = B7
		i = hm
		j = B7
		k = d
		l = c
		n = q
		o = 430
		p = B7
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sn
	pW = Fn4931(m, hm, b+52, -2147483647)
	a = m.M
	XP = *(*int32)(unsafe.Add(a, uint32(sn)))
	if 1073741823 < XP {
		goto iZ
	}
	XQ = XP + -1
	*(*int32)(unsafe.Add(a, uint32(sn))) = XQ
	if XQ != 0 {
		goto iZ
	}
	m.Env.X_Py_Dealloc(m, sn)
	a = m.M
iZ:
	XR = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < XR {
		goto i0
	}
	XS = XR + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = XS
	if XS != 0 {
		goto i0
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
i0:
	if pW == 0 {
		ap = 430
		aq = 0
		goto h
	}
	aSY = m.G64
	aSZ = m.Env.PyDict_SetItem(m, q, aSY, pW)
	a = m.M
	if !(0 <= aSZ) {
		bb = 0
		bc = pW
		bd = d
		be = c
		bf = q
		bg = aT
		goto t
	}
	XT = *(*int32)(unsafe.Add(a, uint32(pW)))
	if 1073741823 < XT {
		goto i1
	}
	XU = XT + -1
	*(*int32)(unsafe.Add(a, uint32(pW))) = XU
	if XU != 0 {
		goto i1
	}
	m.Env.X_Py_Dealloc(m, pW)
	a = m.M
i1:
	aS0 = m.G1
	aS1 = *(*int32)(unsafe.Add(a, uint32(aS0)+uint32(_consts[257])))
	ho = Fn4925(m, aS1)
	a = m.M
	if ho == 0 {
		aA = 431
		goto m
	}
	aS2 = m.G1
	aS3 = *(*int32)(unsafe.Add(a, uint32(aS2)+uint32(_consts[87])))
	hp = Fn4925(m, aS3)
	a = m.M
	if hp == 0 {
		mM = 431
		mN = ho
		goto H
	}
	aS4 = m.G1
	XV = *(*int32)(unsafe.Add(a, uint32(aS4)+uint32(_consts[338])))
	aS5 = *(*int32)(unsafe.Add(a, uint32(hp)+4))
	XW = *(*int32)(unsafe.Add(a, uint32(aS5)+72))
	if XW == 0 {
		goto sl
	}
	aS6 = m.T0[XW].(func(*base.Module, int32, int32) int32)(m, hp, XV)
	a = m.M
	pX = aS6
sm:
	if pX != 0 {
		goto sn
	}
	GE = 431
	GF = ho
	GG = 0
	GH = hp
	goto a4
sl:
	aS7 = m.Env.PyObject_GetAttr(m, hp, XV)
	a = m.M
	pX = aS7
	goto sm
sn:
	XX = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < XX {
		goto i2
	}
	XY = XX + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = XY
	if XY != 0 {
		goto i2
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
i2:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	so = Fn4931(m, pX, b+52, -2147483648)
	a = m.M
	XZ = *(*int32)(unsafe.Add(a, uint32(pX)))
	if 1073741823 < XZ {
		goto i3
	}
	X0 = XZ + -1
	*(*int32)(unsafe.Add(a, uint32(pX))) = X0
	if X0 != 0 {
		goto i3
	}
	m.Env.X_Py_Dealloc(m, pX)
	a = m.M
i3:
	if so == 0 {
		ap = 431
		aq = ho
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = so
	pY = Fn4931(m, ho, b+52, -2147483647)
	a = m.M
	X1 = *(*int32)(unsafe.Add(a, uint32(so)))
	if 1073741823 < X1 {
		goto i4
	}
	X2 = X1 + -1
	*(*int32)(unsafe.Add(a, uint32(so))) = X2
	if X2 != 0 {
		goto i4
	}
	m.Env.X_Py_Dealloc(m, so)
	a = m.M
i4:
	X3 = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < X3 {
		goto i5
	}
	X4 = X3 + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = X4
	if X4 != 0 {
		goto i5
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
i5:
	if pY == 0 {
		ap = 431
		aq = 0
		goto h
	}
	aS8 = m.G1
	aS9 = *(*int32)(unsafe.Add(a, uint32(aS8)+uint32(_consts[247])))
	aTa = m.Env.PyDict_SetItem(m, q, aS9, pY)
	a = m.M
	if !(0 <= aTa) {
		bb = 0
		bc = pY
		bd = d
		be = c
		bf = q
		bg = aT
		goto t
	}
	X5 = *(*int32)(unsafe.Add(a, uint32(pY)))
	if 1073741823 < X5 {
		goto i6
	}
	X6 = X5 + -1
	*(*int32)(unsafe.Add(a, uint32(pY))) = X6
	if X6 != 0 {
		goto i6
	}
	m.Env.X_Py_Dealloc(m, pY)
	a = m.M
i6:
	aTb = m.G1
	aTc = *(*int32)(unsafe.Add(a, uint32(aTb)+uint32(_consts[24])))
	hq = Fn4925(m, aTc)
	a = m.M
	if hq == 0 {
		aA = 432
		goto m
	}
	aTd = m.G1
	X7 = *(*int32)(unsafe.Add(a, uint32(aTd)+uint32(_consts[244])))
	aTe = *(*int32)(unsafe.Add(a, uint32(hq)+4))
	X8 = *(*int32)(unsafe.Add(a, uint32(aTe)+72))
	if X8 == 0 {
		goto so
	}
	aTf = m.T0[X8].(func(*base.Module, int32, int32) int32)(m, hq, X7)
	a = m.M
	bO = aTf
sp:
	if bO != 0 {
		goto sq
	}
	bb = 0
	bc = hq
	bd = d
	be = c
	bf = q
	bg = 432
	goto t
so:
	aTg = m.Env.PyObject_GetAttr(m, hq, X7)
	a = m.M
	bO = aTg
	goto sp
sq:
	X9 = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < X9 {
		goto i7
	}
	Ya = X9 + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = Ya
	if Ya != 0 {
		goto i7
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
i7:
	aTh = m.G1
	aTi = *(*int32)(unsafe.Add(a, uint32(aTh)+uint32(_consts[257])))
	hr = Fn4925(m, aTi)
	a = m.M
	if hr == 0 {
		z3 = 432
		z4 = bO
		goto aq
	}
	aTj = m.G1
	aTk = *(*int32)(unsafe.Add(a, uint32(aTj)+uint32(_consts[87])))
	hs = Fn4925(m, aTk)
	a = m.M
	if hs == 0 {
		Yb = 0
		f = e
		g = b
		h = Yb
		i = hr
		j = Yb
		k = d
		l = c
		n = q
		o = 432
		p = bO
		goto a
	}
	aTl = m.G1
	Yc = *(*int32)(unsafe.Add(a, uint32(aTl)+uint32(_consts[339])))
	aTm = *(*int32)(unsafe.Add(a, uint32(hs)+4))
	Yd = *(*int32)(unsafe.Add(a, uint32(aTm)+72))
	if Yd == 0 {
		goto sr
	}
	aTn = m.T0[Yd].(func(*base.Module, int32, int32) int32)(m, hs, Yc)
	a = m.M
	pZ = aTn
ss:
	if pZ != 0 {
		goto st
	}
	B8 = 0
	cu = e
	cv = b
	cw = B8
	cx = hr
	cy = B8
	cz = d
	cA = c
	cB = q
	cC = 432
	cD = bO
	cE = B8
	cF = hs
	goto D
sr:
	aTo = m.Env.PyObject_GetAttr(m, hs, Yc)
	a = m.M
	pZ = aTo
	goto ss
st:
	Ye = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < Ye {
		goto i8
	}
	Yf = Ye + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = Yf
	if Yf != 0 {
		goto i8
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
i8:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sp = Fn4931(m, pZ, b+52, -2147483648)
	a = m.M
	Yg = *(*int32)(unsafe.Add(a, uint32(pZ)))
	if 1073741823 < Yg {
		goto i9
	}
	Yh = Yg + -1
	*(*int32)(unsafe.Add(a, uint32(pZ))) = Yh
	if Yh != 0 {
		goto i9
	}
	m.Env.X_Py_Dealloc(m, pZ)
	a = m.M
i9:
	if sp == 0 {
		Yi = 0
		f = e
		g = b
		h = Yi
		i = hr
		j = Yi
		k = d
		l = c
		n = q
		o = 432
		p = bO
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sp
	p0 = Fn4931(m, hr, b+52, -2147483647)
	a = m.M
	Yj = *(*int32)(unsafe.Add(a, uint32(sp)))
	if 1073741823 < Yj {
		goto ja
	}
	Yk = Yj + -1
	*(*int32)(unsafe.Add(a, uint32(sp))) = Yk
	if Yk != 0 {
		goto ja
	}
	m.Env.X_Py_Dealloc(m, sp)
	a = m.M
ja:
	Yl = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < Yl {
		goto jb
	}
	Ym = Yl + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = Ym
	if Ym != 0 {
		goto jb
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
jb:
	if p0 == 0 {
		ap = 432
		aq = bO
		goto h
	}
	aTp = m.Env.PyDict_SetItem(m, q, bO, p0)
	a = m.M
	if !(0 <= aTp) {
		Yn = 0
		f = e
		g = b
		h = Yn
		i = Yn
		j = p0
		k = d
		l = c
		n = q
		o = aT
		p = bO
		goto a
	}
	Yo = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < Yo {
		goto jc
	}
	Yp = Yo + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = Yp
	if Yp != 0 {
		goto jc
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
jc:
	Yq = *(*int32)(unsafe.Add(a, uint32(p0)))
	if 1073741823 < Yq {
		goto jd
	}
	Yr = Yq + -1
	*(*int32)(unsafe.Add(a, uint32(p0))) = Yr
	if Yr != 0 {
		goto jd
	}
	m.Env.X_Py_Dealloc(m, p0)
	a = m.M
jd:
	aTq = m.G1
	aTr = *(*int32)(unsafe.Add(a, uint32(aTq)+uint32(_consts[24])))
	ht = Fn4925(m, aTr)
	a = m.M
	if ht == 0 {
		aA = 433
		goto m
	}
	aTs = m.G1
	Ys = *(*int32)(unsafe.Add(a, uint32(aTs)+uint32(_consts[24])))
	aTt = *(*int32)(unsafe.Add(a, uint32(ht)+4))
	Yt = *(*int32)(unsafe.Add(a, uint32(aTt)+72))
	if Yt == 0 {
		goto su
	}
	aTu = m.T0[Yt].(func(*base.Module, int32, int32) int32)(m, ht, Ys)
	a = m.M
	c2 = aTu
sv:
	if c2 != 0 {
		goto sw
	}
	bb = 0
	bc = ht
	bd = d
	be = c
	bf = q
	bg = 433
	goto t
su:
	aTv = m.Env.PyObject_GetAttr(m, ht, Ys)
	a = m.M
	c2 = aTv
	goto sv
sw:
	Yu = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < Yu {
		goto je
	}
	Yv = Yu + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = Yv
	if Yv != 0 {
		goto je
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
je:
	aTw = m.G1
	aTx = *(*int32)(unsafe.Add(a, uint32(aTw)+uint32(_consts[257])))
	p1 = Fn4925(m, aTx)
	a = m.M
	if p1 == 0 {
		mM = 433
		mN = c2
		goto H
	}
	aTy = m.G1
	aTz = *(*int32)(unsafe.Add(a, uint32(aTy)+uint32(_consts[87])))
	hu = Fn4925(m, aTz)
	a = m.M
	if hu == 0 {
		goto gG
	}
	aTA = m.G1
	Yw = *(*int32)(unsafe.Add(a, uint32(aTA)+uint32(_consts[340])))
	aTB = *(*int32)(unsafe.Add(a, uint32(hu)+4))
	Yx = *(*int32)(unsafe.Add(a, uint32(aTB)+72))
	if Yx == 0 {
		goto sx
	}
	aTC = m.T0[Yx].(func(*base.Module, int32, int32) int32)(m, hu, Yw)
	a = m.M
	p2 = aTC
sy:
	if p2 != 0 {
		goto sz
	}
	ax2 = hu
	ax3 = 0
	goto gF
sx:
	aTD = m.Env.PyObject_GetAttr(m, hu, Yw)
	a = m.M
	p2 = aTD
	goto sy
sz:
	Yy = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < Yy {
		goto jf
	}
	Yz = Yy + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = Yz
	if Yz != 0 {
		goto jf
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
jf:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sq = Fn4931(m, p2, b+52, -2147483648)
	a = m.M
	YA = *(*int32)(unsafe.Add(a, uint32(p2)))
	if 1073741823 < YA {
		goto jg
	}
	YB = YA + -1
	*(*int32)(unsafe.Add(a, uint32(p2))) = YB
	if YB != 0 {
		goto jg
	}
	m.Env.X_Py_Dealloc(m, p2)
	a = m.M
jg:
	if sq == 0 {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sq
	p3 = Fn4931(m, p1, b+52, -2147483647)
	a = m.M
	YC = *(*int32)(unsafe.Add(a, uint32(sq)))
	if 1073741823 < YC {
		goto jh
	}
	YD = YC + -1
	*(*int32)(unsafe.Add(a, uint32(sq))) = YD
	if YD != 0 {
		goto jh
	}
	m.Env.X_Py_Dealloc(m, sq)
	a = m.M
jh:
	YE = *(*int32)(unsafe.Add(a, uint32(p1)))
	if 1073741823 < YE {
		goto ji
	}
	YF = YE + -1
	*(*int32)(unsafe.Add(a, uint32(p1))) = YF
	if YF != 0 {
		goto ji
	}
	m.Env.X_Py_Dealloc(m, p1)
	a = m.M
ji:
	if p3 == 0 {
		ap = 433
		aq = c2
		goto h
	}
	aTE = m.Env.PyDict_SetItem(m, q, c2, p3)
	a = m.M
	if !(0 <= aTE) {
		YG = 0
		f = e
		g = b
		h = YG
		i = YG
		j = p3
		k = d
		l = c
		n = q
		o = aT
		p = c2
		goto a
	}
	YH = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < YH {
		goto jj
	}
	YI = YH + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = YI
	if YI != 0 {
		goto jj
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
jj:
	YJ = *(*int32)(unsafe.Add(a, uint32(p3)))
	if 1073741823 < YJ {
		goto jk
	}
	YK = YJ + -1
	*(*int32)(unsafe.Add(a, uint32(p3))) = YK
	if YK != 0 {
		goto jk
	}
	m.Env.X_Py_Dealloc(m, p3)
	a = m.M
jk:
	aTF = m.G1
	aTG = *(*int32)(unsafe.Add(a, uint32(aTF)+uint32(_consts[24])))
	hv = Fn4925(m, aTG)
	a = m.M
	if hv == 0 {
		aA = 434
		goto m
	}
	aTH = m.G1
	YL = *(*int32)(unsafe.Add(a, uint32(aTH)+uint32(_consts[245])))
	aTI = *(*int32)(unsafe.Add(a, uint32(hv)+4))
	YM = *(*int32)(unsafe.Add(a, uint32(aTI)+72))
	if YM == 0 {
		goto sA
	}
	aTJ = m.T0[YM].(func(*base.Module, int32, int32) int32)(m, hv, YL)
	a = m.M
	bP = aTJ
sB:
	if bP != 0 {
		goto sC
	}
	bb = 0
	bc = hv
	bd = d
	be = c
	bf = q
	bg = 434
	goto t
sA:
	aTK = m.Env.PyObject_GetAttr(m, hv, YL)
	a = m.M
	bP = aTK
	goto sB
sC:
	YN = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < YN {
		goto jl
	}
	YO = YN + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = YO
	if YO != 0 {
		goto jl
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
jl:
	aTL = m.G1
	aTM = *(*int32)(unsafe.Add(a, uint32(aTL)+uint32(_consts[257])))
	hw = Fn4925(m, aTM)
	a = m.M
	if hw == 0 {
		mM = 434
		mN = bP
		goto H
	}
	aTN = m.G1
	aTO = *(*int32)(unsafe.Add(a, uint32(aTN)+uint32(_consts[87])))
	hx = Fn4925(m, aTO)
	a = m.M
	if hx == 0 {
		a8 = hw
		a9 = 434
		ba = bP
		goto u
	}
	aTP = m.G1
	YP = *(*int32)(unsafe.Add(a, uint32(aTP)+uint32(_consts[341])))
	aTQ = *(*int32)(unsafe.Add(a, uint32(hx)+4))
	YQ = *(*int32)(unsafe.Add(a, uint32(aTQ)+72))
	if YQ == 0 {
		goto sD
	}
	aTR = m.T0[YQ].(func(*base.Module, int32, int32) int32)(m, hx, YP)
	a = m.M
	p4 = aTR
sE:
	if p4 != 0 {
		goto sF
	}
	Gz = hw
	GA = hx
	GB = 434
	GC = bP
	goto a5
sD:
	aTS = m.Env.PyObject_GetAttr(m, hx, YP)
	a = m.M
	p4 = aTS
	goto sE
sF:
	YR = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < YR {
		goto jm
	}
	YS = YR + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = YS
	if YS != 0 {
		goto jm
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
jm:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sr = Fn4931(m, p4, b+52, -2147483648)
	a = m.M
	YT = *(*int32)(unsafe.Add(a, uint32(p4)))
	if 1073741823 < YT {
		goto jn
	}
	YU = YT + -1
	*(*int32)(unsafe.Add(a, uint32(p4))) = YU
	if YU != 0 {
		goto jn
	}
	m.Env.X_Py_Dealloc(m, p4)
	a = m.M
jn:
	if sr == 0 {
		a8 = hw
		a9 = 434
		ba = bP
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sr
	p5 = Fn4931(m, hw, b+52, -2147483647)
	a = m.M
	YV = *(*int32)(unsafe.Add(a, uint32(sr)))
	if 1073741823 < YV {
		goto jo
	}
	YW = YV + -1
	*(*int32)(unsafe.Add(a, uint32(sr))) = YW
	if YW != 0 {
		goto jo
	}
	m.Env.X_Py_Dealloc(m, sr)
	a = m.M
jo:
	YX = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < YX {
		goto jp
	}
	YY = YX + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = YY
	if YY != 0 {
		goto jp
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
jp:
	if p5 == 0 {
		ap = 434
		aq = bP
		goto h
	}
	aTT = m.Env.PyDict_SetItem(m, q, bP, p5)
	a = m.M
	if !(0 <= aTT) {
		YZ = 0
		f = e
		g = b
		h = YZ
		i = YZ
		j = p5
		k = d
		l = c
		n = q
		o = aT
		p = bP
		goto a
	}
	Y0 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < Y0 {
		goto jq
	}
	Y1 = Y0 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = Y1
	if Y1 != 0 {
		goto jq
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
jq:
	Y2 = *(*int32)(unsafe.Add(a, uint32(p5)))
	if 1073741823 < Y2 {
		goto jr
	}
	Y3 = Y2 + -1
	*(*int32)(unsafe.Add(a, uint32(p5))) = Y3
	if Y3 != 0 {
		goto jr
	}
	m.Env.X_Py_Dealloc(m, p5)
	a = m.M
jr:
	aTU = m.G1
	aTV = *(*int32)(unsafe.Add(a, uint32(aTU)+uint32(_consts[24])))
	hy = Fn4925(m, aTV)
	a = m.M
	if hy == 0 {
		aA = 435
		goto m
	}
	aTW = m.G1
	Y4 = *(*int32)(unsafe.Add(a, uint32(aTW)+uint32(_consts[246])))
	aTX = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	Y5 = *(*int32)(unsafe.Add(a, uint32(aTX)+72))
	if Y5 == 0 {
		goto sG
	}
	aTY = m.T0[Y5].(func(*base.Module, int32, int32) int32)(m, hy, Y4)
	a = m.M
	bQ = aTY
sH:
	if bQ != 0 {
		goto sI
	}
	bb = 0
	bc = hy
	bd = d
	be = c
	bf = q
	bg = 435
	goto t
sG:
	aTZ = m.Env.PyObject_GetAttr(m, hy, Y4)
	a = m.M
	bQ = aTZ
	goto sH
sI:
	Y6 = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < Y6 {
		goto js
	}
	Y7 = Y6 + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = Y7
	if Y7 != 0 {
		goto js
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
js:
	aT0 = m.G1
	aT1 = *(*int32)(unsafe.Add(a, uint32(aT0)+uint32(_consts[257])))
	hz = Fn4925(m, aT1)
	a = m.M
	if hz == 0 {
		z3 = 435
		z4 = bQ
		goto aq
	}
	aT2 = m.G1
	aT3 = *(*int32)(unsafe.Add(a, uint32(aT2)+uint32(_consts[87])))
	hA = Fn4925(m, aT3)
	a = m.M
	if hA == 0 {
		Y8 = 0
		f = e
		g = b
		h = Y8
		i = hz
		j = Y8
		k = d
		l = c
		n = q
		o = 435
		p = bQ
		goto a
	}
	aT4 = m.G1
	Y9 = *(*int32)(unsafe.Add(a, uint32(aT4)+uint32(_consts[342])))
	aT5 = *(*int32)(unsafe.Add(a, uint32(hA)+4))
	Za = *(*int32)(unsafe.Add(a, uint32(aT5)+72))
	if Za == 0 {
		goto sJ
	}
	aT6 = m.T0[Za].(func(*base.Module, int32, int32) int32)(m, hA, Y9)
	a = m.M
	p6 = aT6
sK:
	if p6 != 0 {
		goto sL
	}
	B9 = 0
	cu = e
	cv = b
	cw = B9
	cx = hz
	cy = B9
	cz = d
	cA = c
	cB = q
	cC = 435
	cD = bQ
	cE = B9
	cF = hA
	goto D
sJ:
	aT7 = m.Env.PyObject_GetAttr(m, hA, Y9)
	a = m.M
	p6 = aT7
	goto sK
sL:
	Zb = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < Zb {
		goto jt
	}
	Zc = Zb + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = Zc
	if Zc != 0 {
		goto jt
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
jt:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	ss = Fn4931(m, p6, b+52, -2147483648)
	a = m.M
	Zd = *(*int32)(unsafe.Add(a, uint32(p6)))
	if 1073741823 < Zd {
		goto ju
	}
	Ze = Zd + -1
	*(*int32)(unsafe.Add(a, uint32(p6))) = Ze
	if Ze != 0 {
		goto ju
	}
	m.Env.X_Py_Dealloc(m, p6)
	a = m.M
ju:
	if ss == 0 {
		Zf = 0
		f = e
		g = b
		h = Zf
		i = hz
		j = Zf
		k = d
		l = c
		n = q
		o = 435
		p = bQ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ss
	p7 = Fn4931(m, hz, b+52, -2147483647)
	a = m.M
	Zg = *(*int32)(unsafe.Add(a, uint32(ss)))
	if 1073741823 < Zg {
		goto jv
	}
	Zh = Zg + -1
	*(*int32)(unsafe.Add(a, uint32(ss))) = Zh
	if Zh != 0 {
		goto jv
	}
	m.Env.X_Py_Dealloc(m, ss)
	a = m.M
jv:
	Zi = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < Zi {
		goto jw
	}
	Zj = Zi + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = Zj
	if Zj != 0 {
		goto jw
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
jw:
	if p7 == 0 {
		ap = 435
		aq = bQ
		goto h
	}
	aT8 = m.Env.PyDict_SetItem(m, q, bQ, p7)
	a = m.M
	if !(0 <= aT8) {
		Zk = 0
		f = e
		g = b
		h = Zk
		i = Zk
		j = p7
		k = d
		l = c
		n = q
		o = aT
		p = bQ
		goto a
	}
	Zl = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Zl {
		goto jx
	}
	Zm = Zl + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = Zm
	if Zm != 0 {
		goto jx
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
jx:
	Zn = *(*int32)(unsafe.Add(a, uint32(p7)))
	if 1073741823 < Zn {
		goto jy
	}
	Zo = Zn + -1
	*(*int32)(unsafe.Add(a, uint32(p7))) = Zo
	if Zo != 0 {
		goto jy
	}
	m.Env.X_Py_Dealloc(m, p7)
	a = m.M
jy:
	aT9 = m.G1
	aUa = *(*int32)(unsafe.Add(a, uint32(aT9)+uint32(_consts[38])))
	dU = Fn4925(m, aUa)
	a = m.M
	if dU == 0 {
		aA = 436
		goto m
	}
	aUb = m.G1
	aUc = *(*int32)(unsafe.Add(a, uint32(aUb)+uint32(_consts[257])))
	p8 = Fn4925(m, aUc)
	a = m.M
	if p8 == 0 {
		bb = 0
		bc = dU
		bd = d
		be = c
		bf = q
		bg = 436
		goto t
	}
	aUd = m.G1
	aUe = *(*int32)(unsafe.Add(a, uint32(aUd)+uint32(_consts[87])))
	hB = Fn4925(m, aUe)
	a = m.M
	if hB == 0 {
		goto gI
	}
	aUf = m.G1
	Zp = *(*int32)(unsafe.Add(a, uint32(aUf)+uint32(_consts[343])))
	aUg = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	Zq = *(*int32)(unsafe.Add(a, uint32(aUg)+72))
	if Zq == 0 {
		goto sM
	}
	aUh = m.T0[Zq].(func(*base.Module, int32, int32) int32)(m, hB, Zp)
	a = m.M
	p9 = aUh
sN:
	if p9 != 0 {
		goto sO
	}
	axY = hB
	axZ = 0
	goto gH
sM:
	aUi = m.Env.PyObject_GetAttr(m, hB, Zp)
	a = m.M
	p9 = aUi
	goto sN
sO:
	Zr = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < Zr {
		goto jz
	}
	Zs = Zr + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = Zs
	if Zs != 0 {
		goto jz
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
jz:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	st = Fn4931(m, p9, b+52, -2147483648)
	a = m.M
	Zt = *(*int32)(unsafe.Add(a, uint32(p9)))
	if 1073741823 < Zt {
		goto jA
	}
	Zu = Zt + -1
	*(*int32)(unsafe.Add(a, uint32(p9))) = Zu
	if Zu != 0 {
		goto jA
	}
	m.Env.X_Py_Dealloc(m, p9)
	a = m.M
jA:
	if st == 0 {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = st
	qa = Fn4931(m, p8, b+52, -2147483647)
	a = m.M
	Zv = *(*int32)(unsafe.Add(a, uint32(st)))
	if 1073741823 < Zv {
		goto jB
	}
	Zw = Zv + -1
	*(*int32)(unsafe.Add(a, uint32(st))) = Zw
	if Zw != 0 {
		goto jB
	}
	m.Env.X_Py_Dealloc(m, st)
	a = m.M
jB:
	Zx = *(*int32)(unsafe.Add(a, uint32(p8)))
	if 1073741823 < Zx {
		goto jC
	}
	Zy = Zx + -1
	*(*int32)(unsafe.Add(a, uint32(p8))) = Zy
	if Zy != 0 {
		goto jC
	}
	m.Env.X_Py_Dealloc(m, p8)
	a = m.M
jC:
	if qa == 0 {
		Ca = 0
		f = e
		g = b
		h = Ca
		i = Ca
		j = dU
		k = d
		l = c
		n = q
		o = 436
		p = Ca
		goto a
	}
	aUj = m.Env.PyDict_SetItem(m, q, dU, qa)
	a = m.M
	if !(0 <= aUj) {
		Zz = 0
		f = e
		g = b
		h = Zz
		i = Zz
		j = dU
		k = d
		l = c
		n = q
		o = aT
		p = qa
		goto a
	}
	ZA = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < ZA {
		goto jD
	}
	ZB = ZA + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = ZB
	if ZB != 0 {
		goto jD
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
jD:
	ZC = *(*int32)(unsafe.Add(a, uint32(qa)))
	if 1073741823 < ZC {
		goto jE
	}
	ZD = ZC + -1
	*(*int32)(unsafe.Add(a, uint32(qa))) = ZD
	if ZD != 0 {
		goto jE
	}
	m.Env.X_Py_Dealloc(m, qa)
	a = m.M
jE:
	aUk = m.G1
	aUl = *(*int32)(unsafe.Add(a, uint32(aUk)+uint32(_consts[76])))
	cd = Fn4925(m, aUl)
	a = m.M
	if cd == 0 {
		aA = 437
		goto m
	}
	aUm = m.G1
	aUn = *(*int32)(unsafe.Add(a, uint32(aUm)+uint32(_consts[257])))
	hC = Fn4925(m, aUn)
	a = m.M
	if hC == 0 {
		mM = 437
		mN = cd
		goto H
	}
	aUo = m.G1
	aUp = *(*int32)(unsafe.Add(a, uint32(aUo)+uint32(_consts[87])))
	hD = Fn4925(m, aUp)
	a = m.M
	if hD == 0 {
		a8 = hC
		a9 = 437
		ba = cd
		goto u
	}
	aUq = m.G1
	ZE = *(*int32)(unsafe.Add(a, uint32(aUq)+uint32(_consts[344])))
	aUr = *(*int32)(unsafe.Add(a, uint32(hD)+4))
	ZF = *(*int32)(unsafe.Add(a, uint32(aUr)+72))
	if ZF == 0 {
		goto sP
	}
	aUs = m.T0[ZF].(func(*base.Module, int32, int32) int32)(m, hD, ZE)
	a = m.M
	qb = aUs
sQ:
	if qb != 0 {
		goto sR
	}
	Gz = hC
	GA = hD
	GB = 437
	GC = cd
	goto a5
sP:
	aUt = m.Env.PyObject_GetAttr(m, hD, ZE)
	a = m.M
	qb = aUt
	goto sQ
sR:
	ZG = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < ZG {
		goto jF
	}
	ZH = ZG + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = ZH
	if ZH != 0 {
		goto jF
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
jF:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	su = Fn4931(m, qb, b+52, -2147483648)
	a = m.M
	ZI = *(*int32)(unsafe.Add(a, uint32(qb)))
	if 1073741823 < ZI {
		goto jG
	}
	ZJ = ZI + -1
	*(*int32)(unsafe.Add(a, uint32(qb))) = ZJ
	if ZJ != 0 {
		goto jG
	}
	m.Env.X_Py_Dealloc(m, qb)
	a = m.M
jG:
	if su == 0 {
		a8 = hC
		a9 = 437
		ba = cd
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = su
	qc = Fn4931(m, hC, b+52, -2147483647)
	a = m.M
	ZK = *(*int32)(unsafe.Add(a, uint32(su)))
	if 1073741823 < ZK {
		goto jH
	}
	ZL = ZK + -1
	*(*int32)(unsafe.Add(a, uint32(su))) = ZL
	if ZL != 0 {
		goto jH
	}
	m.Env.X_Py_Dealloc(m, su)
	a = m.M
jH:
	ZM = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < ZM {
		goto jI
	}
	ZN = ZM + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = ZN
	if ZN != 0 {
		goto jI
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
jI:
	if qc == 0 {
		ap = 437
		aq = cd
		goto h
	}
	aUu = m.Env.PyDict_SetItem(m, q, cd, qc)
	a = m.M
	if !(0 <= aUu) {
		ZO = 0
		f = e
		g = b
		h = ZO
		i = ZO
		j = qc
		k = d
		l = c
		n = q
		o = aT
		p = cd
		goto a
	}
	ZP = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ZP {
		goto jJ
	}
	ZQ = ZP + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ZQ
	if ZQ != 0 {
		goto jJ
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
jJ:
	ZR = *(*int32)(unsafe.Add(a, uint32(qc)))
	if 1073741823 < ZR {
		goto jK
	}
	ZS = ZR + -1
	*(*int32)(unsafe.Add(a, uint32(qc))) = ZS
	if ZS != 0 {
		goto jK
	}
	m.Env.X_Py_Dealloc(m, qc)
	a = m.M
jK:
	aUv = m.G1
	aUw = *(*int32)(unsafe.Add(a, uint32(aUv)+uint32(_consts[86])))
	ce = Fn4925(m, aUw)
	a = m.M
	if ce == 0 {
		aA = 438
		goto m
	}
	aUx = m.G1
	aUy = *(*int32)(unsafe.Add(a, uint32(aUx)+uint32(_consts[257])))
	hE = Fn4925(m, aUy)
	a = m.M
	if hE == 0 {
		bb = 0
		bc = ce
		bd = d
		be = c
		bf = q
		bg = 438
		goto t
	}
	aUz = m.G1
	aUA = *(*int32)(unsafe.Add(a, uint32(aUz)+uint32(_consts[87])))
	hF = Fn4925(m, aUA)
	a = m.M
	if hF == 0 {
		ZT = 0
		f = e
		g = b
		h = ZT
		i = hE
		j = ce
		k = d
		l = c
		n = q
		o = 438
		p = ZT
		goto a
	}
	aUB = m.G1
	ZU = *(*int32)(unsafe.Add(a, uint32(aUB)+uint32(_consts[345])))
	aUC = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	ZV = *(*int32)(unsafe.Add(a, uint32(aUC)+72))
	if ZV == 0 {
		goto sS
	}
	aUD = m.T0[ZV].(func(*base.Module, int32, int32) int32)(m, hF, ZU)
	a = m.M
	qd = aUD
sT:
	if qd != 0 {
		goto sU
	}
	Cb = 0
	cu = e
	cv = b
	cw = Cb
	cx = hE
	cy = ce
	cz = d
	cA = c
	cB = q
	cC = 438
	cD = Cb
	cE = Cb
	cF = hF
	goto D
sS:
	aUE = m.Env.PyObject_GetAttr(m, hF, ZU)
	a = m.M
	qd = aUE
	goto sT
sU:
	ZW = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < ZW {
		goto jL
	}
	ZX = ZW + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = ZX
	if ZX != 0 {
		goto jL
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
jL:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sv = Fn4931(m, qd, b+52, -2147483648)
	a = m.M
	ZY = *(*int32)(unsafe.Add(a, uint32(qd)))
	if 1073741823 < ZY {
		goto jM
	}
	ZZ = ZY + -1
	*(*int32)(unsafe.Add(a, uint32(qd))) = ZZ
	if ZZ != 0 {
		goto jM
	}
	m.Env.X_Py_Dealloc(m, qd)
	a = m.M
jM:
	if sv == 0 {
		Z0 = 0
		f = e
		g = b
		h = Z0
		i = hE
		j = ce
		k = d
		l = c
		n = q
		o = 438
		p = Z0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sv
	qe = Fn4931(m, hE, b+52, -2147483647)
	a = m.M
	Z1 = *(*int32)(unsafe.Add(a, uint32(sv)))
	if 1073741823 < Z1 {
		goto jN
	}
	Z2 = Z1 + -1
	*(*int32)(unsafe.Add(a, uint32(sv))) = Z2
	if Z2 != 0 {
		goto jN
	}
	m.Env.X_Py_Dealloc(m, sv)
	a = m.M
jN:
	Z3 = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < Z3 {
		goto jO
	}
	Z4 = Z3 + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = Z4
	if Z4 != 0 {
		goto jO
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
jO:
	if qe == 0 {
		Cc = 0
		f = e
		g = b
		h = Cc
		i = Cc
		j = ce
		k = d
		l = c
		n = q
		o = 438
		p = Cc
		goto a
	}
	aUF = m.Env.PyDict_SetItem(m, q, ce, qe)
	a = m.M
	if !(0 <= aUF) {
		Z5 = 0
		f = e
		g = b
		h = Z5
		i = Z5
		j = ce
		k = d
		l = c
		n = q
		o = aT
		p = qe
		goto a
	}
	Z6 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < Z6 {
		goto jP
	}
	Z7 = Z6 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = Z7
	if Z7 != 0 {
		goto jP
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
jP:
	Z8 = *(*int32)(unsafe.Add(a, uint32(qe)))
	if 1073741823 < Z8 {
		goto jQ
	}
	Z9 = Z8 + -1
	*(*int32)(unsafe.Add(a, uint32(qe))) = Z9
	if Z9 != 0 {
		goto jQ
	}
	m.Env.X_Py_Dealloc(m, qe)
	a = m.M
jQ:
	aUG = m.G1
	aUH = *(*int32)(unsafe.Add(a, uint32(aUG)+uint32(_consts[42])))
	dV = Fn4925(m, aUH)
	a = m.M
	if dV == 0 {
		aA = 439
		goto m
	}
	aUI = m.G1
	aUJ = *(*int32)(unsafe.Add(a, uint32(aUI)+uint32(_consts[257])))
	qf = Fn4925(m, aUJ)
	a = m.M
	if qf == 0 {
		mM = 439
		mN = dV
		goto H
	}
	aUK = m.G1
	aUL = *(*int32)(unsafe.Add(a, uint32(aUK)+uint32(_consts[87])))
	hG = Fn4925(m, aUL)
	a = m.M
	if hG == 0 {
		goto gK
	}
	aUM = m.G1
	aaa = *(*int32)(unsafe.Add(a, uint32(aUM)+uint32(_consts[346])))
	aUN = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	aab = *(*int32)(unsafe.Add(a, uint32(aUN)+72))
	if aab == 0 {
		goto sV
	}
	aUO = m.T0[aab].(func(*base.Module, int32, int32) int32)(m, hG, aaa)
	a = m.M
	qg = aUO
sW:
	if qg != 0 {
		goto sX
	}
	axV = hG
	axW = 0
	goto gJ
sV:
	aUP = m.Env.PyObject_GetAttr(m, hG, aaa)
	a = m.M
	qg = aUP
	goto sW
sX:
	aac = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < aac {
		goto jR
	}
	aad = aac + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = aad
	if aad != 0 {
		goto jR
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
jR:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sw = Fn4931(m, qg, b+52, -2147483648)
	a = m.M
	aae = *(*int32)(unsafe.Add(a, uint32(qg)))
	if 1073741823 < aae {
		goto jS
	}
	aaf = aae + -1
	*(*int32)(unsafe.Add(a, uint32(qg))) = aaf
	if aaf != 0 {
		goto jS
	}
	m.Env.X_Py_Dealloc(m, qg)
	a = m.M
jS:
	if sw == 0 {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sw
	qh = Fn4931(m, qf, b+52, -2147483647)
	a = m.M
	aag = *(*int32)(unsafe.Add(a, uint32(sw)))
	if 1073741823 < aag {
		goto jT
	}
	aah = aag + -1
	*(*int32)(unsafe.Add(a, uint32(sw))) = aah
	if aah != 0 {
		goto jT
	}
	m.Env.X_Py_Dealloc(m, sw)
	a = m.M
jT:
	aai = *(*int32)(unsafe.Add(a, uint32(qf)))
	if 1073741823 < aai {
		goto jU
	}
	aaj = aai + -1
	*(*int32)(unsafe.Add(a, uint32(qf))) = aaj
	if aaj != 0 {
		goto jU
	}
	m.Env.X_Py_Dealloc(m, qf)
	a = m.M
jU:
	if qh == 0 {
		ap = 439
		aq = dV
		goto h
	}
	aUQ = m.Env.PyDict_SetItem(m, q, dV, qh)
	a = m.M
	if !(0 <= aUQ) {
		aak = 0
		f = e
		g = b
		h = aak
		i = aak
		j = qh
		k = d
		l = c
		n = q
		o = aT
		p = dV
		goto a
	}
	aal = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < aal {
		goto jV
	}
	aam = aal + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = aam
	if aam != 0 {
		goto jV
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
jV:
	aan = *(*int32)(unsafe.Add(a, uint32(qh)))
	if 1073741823 < aan {
		goto jW
	}
	aao = aan + -1
	*(*int32)(unsafe.Add(a, uint32(qh))) = aao
	if aao != 0 {
		goto jW
	}
	m.Env.X_Py_Dealloc(m, qh)
	a = m.M
jW:
	aUR = m.G1
	aUS = *(*int32)(unsafe.Add(a, uint32(aUR)+uint32(_consts[83])))
	c3 = Fn4925(m, aUS)
	a = m.M
	if c3 == 0 {
		aA = 440
		goto m
	}
	aUT = m.G1
	aUU = *(*int32)(unsafe.Add(a, uint32(aUT)+uint32(_consts[257])))
	ko = Fn4925(m, aUU)
	a = m.M
	if ko == 0 {
		bb = 0
		bc = c3
		bd = d
		be = c
		bf = q
		bg = 440
		goto t
	}
	aUV = m.G1
	aUW = *(*int32)(unsafe.Add(a, uint32(aUV)+uint32(_consts[87])))
	hH = Fn4925(m, aUW)
	a = m.M
	if hH == 0 {
		axR = 0
		axS = 440
		goto gL
	}
	aUX = m.G1
	aap = *(*int32)(unsafe.Add(a, uint32(aUX)+uint32(_consts[347])))
	aUY = *(*int32)(unsafe.Add(a, uint32(hH)+4))
	aaq = *(*int32)(unsafe.Add(a, uint32(aUY)+72))
	if aaq == 0 {
		goto sY
	}
	aUZ = m.T0[aaq].(func(*base.Module, int32, int32) int32)(m, hH, aap)
	a = m.M
	qi = aUZ
sZ:
	if qi != 0 {
		goto s0
	}
	axR = hH
	axS = 440
	goto gL
sY:
	aU0 = m.Env.PyObject_GetAttr(m, hH, aap)
	a = m.M
	qi = aU0
	goto sZ
s0:
	aar = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < aar {
		goto jX
	}
	aas = aar + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = aas
	if aas != 0 {
		goto jX
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
jX:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sx = Fn4931(m, qi, b+52, -2147483648)
	a = m.M
	aat = *(*int32)(unsafe.Add(a, uint32(qi)))
	if 1073741823 < aat {
		goto jY
	}
	aau = aat + -1
	*(*int32)(unsafe.Add(a, uint32(qi))) = aau
	if aau != 0 {
		goto jY
	}
	m.Env.X_Py_Dealloc(m, qi)
	a = m.M
jY:
	if sx == 0 {
		ayh = ko
		ayi = 0
		ayj = c3
		ayk = q
		ayl = 440
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sx
	qj = Fn4931(m, ko, b+52, -2147483647)
	a = m.M
	aav = *(*int32)(unsafe.Add(a, uint32(sx)))
	if 1073741823 < aav {
		goto jZ
	}
	aaw = aav + -1
	*(*int32)(unsafe.Add(a, uint32(sx))) = aaw
	if aaw != 0 {
		goto jZ
	}
	m.Env.X_Py_Dealloc(m, sx)
	a = m.M
jZ:
	aax = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < aax {
		goto j0
	}
	aay = aax + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = aay
	if aay != 0 {
		goto j0
	}
	m.Env.X_Py_Dealloc(m, ko)
	a = m.M
j0:
	if qj == 0 {
		Cd = 0
		f = e
		g = b
		h = Cd
		i = Cd
		j = c3
		k = d
		l = c
		n = q
		o = 440
		p = Cd
		goto a
	}
	aU1 = m.Env.PyDict_SetItem(m, q, c3, qj)
	a = m.M
	if !(0 <= aU1) {
		aaz = 0
		f = e
		g = b
		h = aaz
		i = aaz
		j = c3
		k = d
		l = c
		n = q
		o = aT
		p = qj
		goto a
	}
	aaA = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aaA {
		goto j1
	}
	aaB = aaA + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = aaB
	if aaB != 0 {
		goto j1
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
j1:
	aaC = *(*int32)(unsafe.Add(a, uint32(qj)))
	if 1073741823 < aaC {
		goto j2
	}
	aaD = aaC + -1
	*(*int32)(unsafe.Add(a, uint32(qj))) = aaD
	if aaD != 0 {
		goto j2
	}
	m.Env.X_Py_Dealloc(m, qj)
	a = m.M
j2:
	aU2 = m.G1
	aU3 = *(*int32)(unsafe.Add(a, uint32(aU2)+uint32(_consts[257])))
	qk = Fn4925(m, aU3)
	a = m.M
	if qk == 0 {
		goto gM
	}
	aU4 = m.G1
	aU5 = *(*int32)(unsafe.Add(a, uint32(aU4)+uint32(_consts[240])))
	sy = Fn4925(m, aU5)
	a = m.M
	if sy == 0 {
		a8 = qk
		a9 = 441
		ba = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sy
	ql = Fn4931(m, qk, b+52, -2147483647)
	a = m.M
	aaE = *(*int32)(unsafe.Add(a, uint32(sy)))
	if 1073741823 < aaE {
		goto j3
	}
	aaF = aaE + -1
	*(*int32)(unsafe.Add(a, uint32(sy))) = aaF
	if aaF != 0 {
		goto j3
	}
	m.Env.X_Py_Dealloc(m, sy)
	a = m.M
j3:
	aaG = *(*int32)(unsafe.Add(a, uint32(qk)))
	if 1073741823 < aaG {
		goto j4
	}
	aaH = aaG + -1
	*(*int32)(unsafe.Add(a, uint32(qk))) = aaH
	if aaH != 0 {
		goto j4
	}
	m.Env.X_Py_Dealloc(m, qk)
	a = m.M
j4:
	if ql == 0 {
		goto gM
	}
	aU6 = m.G5
	aU7 = m.Env.PyDict_SetItem(m, q, aU6, ql)
	a = m.M
	if !(0 <= aU7) {
		Ce = 0
		f = e
		g = b
		h = Ce
		i = Ce
		j = Ce
		k = d
		l = c
		n = q
		o = aT
		p = ql
		goto a
	}
	aaI = *(*int32)(unsafe.Add(a, uint32(ql)))
	if 1073741823 < aaI {
		goto j5
	}
	aaJ = aaI + -1
	*(*int32)(unsafe.Add(a, uint32(ql))) = aaJ
	if aaJ != 0 {
		goto j5
	}
	m.Env.X_Py_Dealloc(m, ql)
	a = m.M
j5:
	y2 = 442
	aU8 = m.G1
	aU9 = *(*int32)(unsafe.Add(a, uint32(aU8)+uint32(_consts[61])))
	dW = Fn4925(m, aU9)
	a = m.M
	if dW == 0 {
		aA = y2
		goto m
	}
	aVa = m.G1
	aVb = *(*int32)(unsafe.Add(a, uint32(aVa)+uint32(_consts[257])))
	qm = Fn4925(m, aVb)
	a = m.M
	if qm == 0 {
		z3 = y2
		z4 = dW
		goto aq
	}
	aVc = m.G1
	aVd = *(*int32)(unsafe.Add(a, uint32(aVc)+uint32(_consts[240])))
	sz = Fn4925(m, aVd)
	a = m.M
	if sz == 0 {
		aaK = 0
		f = e
		g = b
		h = aaK
		i = aaK
		j = qm
		k = d
		l = c
		n = q
		o = y2
		p = dW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sz
	qn = Fn4931(m, qm, b+52, -2147483647)
	a = m.M
	aaL = *(*int32)(unsafe.Add(a, uint32(sz)))
	if 1073741823 < aaL {
		goto j6
	}
	aaM = aaL + -1
	*(*int32)(unsafe.Add(a, uint32(sz))) = aaM
	if aaM != 0 {
		goto j6
	}
	m.Env.X_Py_Dealloc(m, sz)
	a = m.M
j6:
	aaN = *(*int32)(unsafe.Add(a, uint32(qm)))
	if 1073741823 < aaN {
		goto j7
	}
	aaO = aaN + -1
	*(*int32)(unsafe.Add(a, uint32(qm))) = aaO
	if aaO != 0 {
		goto j7
	}
	m.Env.X_Py_Dealloc(m, qm)
	a = m.M
j7:
	if qn == 0 {
		ap = y2
		aq = dW
		goto h
	}
	aVe = m.Env.PyDict_SetItem(m, q, dW, qn)
	a = m.M
	if aVe < 0 {
		qN = qn
		qO = dW
		goto L
	}
	aaP = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < aaP {
		goto j8
	}
	aaQ = aaP + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = aaQ
	if aaQ != 0 {
		goto j8
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
j8:
	aaR = *(*int32)(unsafe.Add(a, uint32(qn)))
	if 1073741823 < aaR {
		goto j9
	}
	aaS = aaR + -1
	*(*int32)(unsafe.Add(a, uint32(qn))) = aaS
	if aaS != 0 {
		goto j9
	}
	m.Env.X_Py_Dealloc(m, qn)
	a = m.M
j9:
	aVf = m.G1
	aVg = *(*int32)(unsafe.Add(a, uint32(aVf)+uint32(_consts[81])))
	c4 = Fn4925(m, aVg)
	a = m.M
	if c4 == 0 {
		ap = 443
		aq = 0
		goto h
	}
	y3 = 443
	aVh = m.G1
	aVi = *(*int32)(unsafe.Add(a, uint32(aVh)+uint32(_consts[257])))
	kp = Fn4925(m, aVi)
	a = m.M
	if kp == 0 {
		wY = c4
		wZ = y3
		goto W
	}
	aVj = m.G1
	aVk = *(*int32)(unsafe.Add(a, uint32(aVj)+uint32(_consts[87])))
	hI = Fn4925(m, aVk)
	a = m.M
	if hI == 0 {
		goto gO
	}
	aVl = m.G1
	aaT = *(*int32)(unsafe.Add(a, uint32(aVl)+uint32(_consts[348])))
	aVm = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	aaU = *(*int32)(unsafe.Add(a, uint32(aVm)+72))
	if aaU == 0 {
		goto s1
	}
	aVn = m.T0[aaU].(func(*base.Module, int32, int32) int32)(m, hI, aaT)
	a = m.M
	qo = aVn
s2:
	if qo != 0 {
		goto s3
	}
	sA = 0
	z = e
	A = b
	y = c4
	B = sA
	C = sA
	D = kp
	E = sA
	F = d
	G = c
	H = q
	I = y3
	J = sA
	K = sA
	L = hI
	goto d
s1:
	aVo = m.Env.PyObject_GetAttr(m, hI, aaT)
	a = m.M
	qo = aVo
	goto s2
s3:
	aaV = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < aaV {
		goto ka
	}
	aaW = aaV + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = aaW
	if aaW != 0 {
		goto ka
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
ka:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sB = Fn4931(m, qo, b+52, -2147483648)
	a = m.M
	aaX = *(*int32)(unsafe.Add(a, uint32(qo)))
	if 1073741823 < aaX {
		goto kb
	}
	aaY = aaX + -1
	*(*int32)(unsafe.Add(a, uint32(qo))) = aaY
	if aaY != 0 {
		goto kb
	}
	m.Env.X_Py_Dealloc(m, qo)
	a = m.M
kb:
	if sB == 0 {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sB
	qp = Fn4931(m, kp, b+52, -2147483647)
	a = m.M
	aaZ = *(*int32)(unsafe.Add(a, uint32(sB)))
	if 1073741823 < aaZ {
		goto kc
	}
	aa0 = aaZ + -1
	*(*int32)(unsafe.Add(a, uint32(sB))) = aa0
	if aa0 != 0 {
		goto kc
	}
	m.Env.X_Py_Dealloc(m, sB)
	a = m.M
kc:
	aa1 = *(*int32)(unsafe.Add(a, uint32(kp)))
	if 1073741823 < aa1 {
		goto kd
	}
	aa2 = aa1 + -1
	*(*int32)(unsafe.Add(a, uint32(kp))) = aa2
	if aa2 != 0 {
		goto kd
	}
	m.Env.X_Py_Dealloc(m, kp)
	a = m.M
kd:
	if qp == 0 {
		a8 = c4
		a9 = y3
		ba = 0
		goto u
	}
	aVp = m.Env.PyDict_SetItem(m, q, c4, qp)
	a = m.M
	if !(0 <= aVp) {
		Cf = 0
		aa = c4
		ab = Cf
		ac = Cf
		ad = Cf
		ae = d
		af = c
		ag = q
		ah = 425
		ai = qp
		goto f
	}
	aa3 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aa3 {
		goto ke
	}
	aa4 = aa3 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = aa4
	if aa4 != 0 {
		goto ke
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
ke:
	aa5 = *(*int32)(unsafe.Add(a, uint32(qp)))
	if 1073741823 < aa5 {
		goto kf
	}
	aa6 = aa5 + -1
	*(*int32)(unsafe.Add(a, uint32(qp))) = aa6
	if aa6 != 0 {
		goto kf
	}
	m.Env.X_Py_Dealloc(m, qp)
	a = m.M
kf:
	aVq = m.G1
	aVr = *(*int32)(unsafe.Add(a, uint32(aVq)+uint32(_consts[56])))
	cf = Fn4925(m, aVr)
	a = m.M
	if cf == 0 {
		aA = 444
		goto m
	}
	aVs = m.G1
	aVt = *(*int32)(unsafe.Add(a, uint32(aVs)+uint32(_consts[257])))
	hJ = Fn4925(m, aVt)
	a = m.M
	if hJ == 0 {
		z3 = 444
		z4 = cf
		goto aq
	}
	aVu = m.G1
	aVv = *(*int32)(unsafe.Add(a, uint32(aVu)+uint32(_consts[87])))
	hK = Fn4925(m, aVv)
	a = m.M
	if hK == 0 {
		aa7 = 0
		f = e
		g = b
		h = aa7
		i = hJ
		j = aa7
		k = d
		l = c
		n = q
		o = 444
		p = cf
		goto a
	}
	aVw = m.G1
	aa8 = *(*int32)(unsafe.Add(a, uint32(aVw)+uint32(_consts[349])))
	aVx = *(*int32)(unsafe.Add(a, uint32(hK)+4))
	aa9 = *(*int32)(unsafe.Add(a, uint32(aVx)+72))
	if aa9 == 0 {
		goto s4
	}
	aVy = m.T0[aa9].(func(*base.Module, int32, int32) int32)(m, hK, aa8)
	a = m.M
	qq = aVy
s5:
	if qq != 0 {
		goto s6
	}
	aba = 0
	xy = e
	xz = b
	xA = aba
	xB = hJ
	xC = aba
	xD = d
	xE = c
	xF = q
	xG = 444
	xH = cf
	xI = hK
	goto dz
s4:
	aVz = m.Env.PyObject_GetAttr(m, hK, aa8)
	a = m.M
	qq = aVz
	goto s5
s6:
	abb = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < abb {
		goto kg
	}
	abc = abb + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = abc
	if abc != 0 {
		goto kg
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
kg:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sC = Fn4931(m, qq, b+52, -2147483648)
	a = m.M
	abd = *(*int32)(unsafe.Add(a, uint32(qq)))
	if 1073741823 < abd {
		goto kh
	}
	abe = abd + -1
	*(*int32)(unsafe.Add(a, uint32(qq))) = abe
	if abe != 0 {
		goto kh
	}
	m.Env.X_Py_Dealloc(m, qq)
	a = m.M
kh:
	abf = 444
	if sC == 0 {
		abg = 0
		f = e
		g = b
		h = abg
		i = hJ
		j = abg
		k = d
		l = c
		n = q
		o = abf
		p = cf
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sC
	qr = Fn4931(m, hJ, b+52, -2147483647)
	a = m.M
	abh = *(*int32)(unsafe.Add(a, uint32(sC)))
	if 1073741823 < abh {
		goto ki
	}
	abi = abh + -1
	*(*int32)(unsafe.Add(a, uint32(sC))) = abi
	if abi != 0 {
		goto ki
	}
	m.Env.X_Py_Dealloc(m, sC)
	a = m.M
ki:
	abj = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < abj {
		goto kj
	}
	abk = abj + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = abk
	if abk != 0 {
		goto kj
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
kj:
	if qr == 0 {
		ap = abf
		aq = cf
		goto h
	}
	aVA = m.Env.PyDict_SetItem(m, q, cf, qr)
	a = m.M
	if aVA < 0 {
		qN = qr
		qO = cf
		goto L
	}
	abl = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < abl {
		goto kk
	}
	abm = abl + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = abm
	if abm != 0 {
		goto kk
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
kk:
	abn = *(*int32)(unsafe.Add(a, uint32(qr)))
	if 1073741823 < abn {
		goto kl
	}
	abo = abn + -1
	*(*int32)(unsafe.Add(a, uint32(qr))) = abo
	if abo != 0 {
		goto kl
	}
	m.Env.X_Py_Dealloc(m, qr)
	a = m.M
kl:
	Cg = 0
	sD = m.G1
	aVB = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[350])))
	aVC = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[253])))
	aVD = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[1])))
	aVE = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[351])))
	kq = Fn4932(m, sD+799584, Cg, aVB, Cg, aVC, aVD, aVE)
	a = m.M
	if kq == 0 {
		ap = 445
		aq = Cg
		goto h
	}
	aVF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kq)
	a = m.M
	aVG = m.G8
	aVH = m.Env.PyDict_SetItem(m, q, aVG, kq)
	a = m.M
	if aVH < 0 {
		wX = kq
		goto X
	}
	abp = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < abp {
		goto km
	}
	abq = abp + -1
	*(*int32)(unsafe.Add(a, uint32(kq))) = abq
	if abq != 0 {
		goto km
	}
	m.Env.X_Py_Dealloc(m, kq)
	a = m.M
km:
	Ch = 0
	sE = m.G1
	aVI = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[350])))
	aVJ = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[253])))
	aVK = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[1])))
	aVL = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[352])))
	kr = Fn4932(m, sE+799600, Ch, aVI, Ch, aVJ, aVK, aVL)
	a = m.M
	if kr == 0 {
		ap = 446
		aq = Ch
		goto h
	}
	aVM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kr)
	a = m.M
	aVN = m.G9
	aVO = m.Env.PyDict_SetItem(m, q, aVN, kr)
	a = m.M
	if aVO < 0 {
		wX = kr
		goto X
	}
	abr = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < abr {
		goto kn
	}
	abs = abr + -1
	*(*int32)(unsafe.Add(a, uint32(kr))) = abs
	if abs != 0 {
		goto kn
	}
	m.Env.X_Py_Dealloc(m, kr)
	a = m.M
kn:
	Ci = 0
	sF = m.G1
	aVP = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[350])))
	aVQ = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[253])))
	aVR = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[1])))
	aVS = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[353])))
	ks = Fn4932(m, sF+799616, Ci, aVP, Ci, aVQ, aVR, aVS)
	a = m.M
	if ks == 0 {
		ap = 447
		aq = Ci
		goto h
	}
	aVT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ks)
	a = m.M
	aVU = m.G29
	aVV = m.Env.PyDict_SetItem(m, q, aVU, ks)
	a = m.M
	if aVV < 0 {
		wX = ks
		goto X
	}
	abt = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < abt {
		goto ko
	}
	abu = abt + -1
	*(*int32)(unsafe.Add(a, uint32(ks))) = abu
	if abu != 0 {
		goto ko
	}
	m.Env.X_Py_Dealloc(m, ks)
	a = m.M
ko:
	Cj = 0
	sG = m.G1
	aVW = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[350])))
	aVX = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[253])))
	aVY = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[1])))
	aVZ = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[354])))
	kt = Fn4932(m, sG+799632, Cj, aVW, Cj, aVX, aVY, aVZ)
	a = m.M
	if kt == 0 {
		ap = 448
		aq = Cj
		goto h
	}
	aV0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kt)
	a = m.M
	aV1 = m.G28
	aV2 = m.Env.PyDict_SetItem(m, q, aV1, kt)
	a = m.M
	if aV2 < 0 {
		wX = kt
		goto X
	}
	abv = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < abv {
		goto kp
	}
	abw = abv + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = abw
	if abw != 0 {
		goto kp
	}
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
kp:
	Ck = 0
	sH = m.G1
	aV3 = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[350])))
	aV4 = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[253])))
	aV5 = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[1])))
	aV6 = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[355])))
	ku = Fn4932(m, sH+799648, Ck, aV3, Ck, aV4, aV5, aV6)
	a = m.M
	if ku == 0 {
		ap = 449
		aq = Ck
		goto h
	}
	aV7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ku)
	a = m.M
	aV8 = m.G53
	aV9 = m.Env.PyDict_SetItem(m, q, aV8, ku)
	a = m.M
	if aV9 < 0 {
		wX = ku
		goto X
	}
	abx = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < abx {
		goto kq
	}
	aby = abx + -1
	*(*int32)(unsafe.Add(a, uint32(ku))) = aby
	if aby != 0 {
		goto kq
	}
	m.Env.X_Py_Dealloc(m, ku)
	a = m.M
kq:
	aWa = m.G1
	aWb = *(*int32)(unsafe.Add(a, uint32(aWa)+uint32(_consts[22])))
	hL = Fn4925(m, aWb)
	a = m.M
	if hL == 0 {
		ap = 450
		aq = 0
		goto h
	}
	aWc = m.G1
	abz = *(*int32)(unsafe.Add(a, uint32(aWc)+uint32(_consts[356])))
	aWd = *(*int32)(unsafe.Add(a, uint32(hL)+4))
	abA = *(*int32)(unsafe.Add(a, uint32(aWd)+72))
	if abA == 0 {
		goto s7
	}
	aWe = m.T0[abA].(func(*base.Module, int32, int32) int32)(m, hL, abz)
	a = m.M
	dX = aWe
s8:
	if dX != 0 {
		goto s9
	}
	a8 = hL
	a9 = 450
	ba = 0
	goto u
s7:
	aWf = m.Env.PyObject_GetAttr(m, hL, abz)
	a = m.M
	dX = aWf
	goto s8
s9:
	abB = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < abB {
		goto kr
	}
	abC = abB + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = abC
	if abC != 0 {
		goto kr
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
kr:
	aWg = m.G1
	abD = *(*int32)(unsafe.Add(a, uint32(aWg)+uint32(_consts[357])))
	aWh = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	abE = *(*int32)(unsafe.Add(a, uint32(aWh)+72))
	if abE == 0 {
		goto ta
	}
	aWi = m.T0[abE].(func(*base.Module, int32, int32) int32)(m, dX, abD)
	a = m.M
	hM = aWi
tb:
	if hM != 0 {
		goto tc
	}
	ap = 450
	aq = dX
	goto h
ta:
	aWj = m.Env.PyObject_GetAttr(m, dX, abD)
	a = m.M
	hM = aWj
	goto tb
tc:
	abF = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < abF {
		goto ks
	}
	abG = abF + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = abG
	if abG != 0 {
		goto ks
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
ks:
	Cl = 0
	sI = m.G1
	aWk = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[350])))
	aWl = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[253])))
	aWm = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[1])))
	aWn = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[358])))
	kv = Fn4932(m, sI+799664, Cl, aWk, Cl, aWl, aWm, aWn)
	a = m.M
	if kv == 0 {
		a8 = hM
		a9 = 450
		ba = Cl
		goto u
	}
	aWo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kv)
	a = m.M
	aWp = m.Env.PyDict_SetItem(m, q, hM, kv)
	a = m.M
	if !(0 <= aWp) {
		Cm = 0
		aa = hM
		ab = Cm
		ac = Cm
		ad = Cm
		ae = d
		af = c
		ag = q
		ah = 425
		ai = kv
		goto f
	}
	abH = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < abH {
		goto kt
	}
	abI = abH + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = abI
	if abI != 0 {
		goto kt
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
kt:
	abJ = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < abJ {
		goto ku
	}
	abK = abJ + -1
	*(*int32)(unsafe.Add(a, uint32(kv))) = abK
	if abK != 0 {
		goto ku
	}
	m.Env.X_Py_Dealloc(m, kv)
	a = m.M
ku:
	Cn = 0
	sJ = m.G1
	aWq = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[350])))
	aWr = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[253])))
	aWs = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[1])))
	aWt = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[359])))
	kw = Fn4932(m, sJ+799680, Cn, aWq, Cn, aWr, aWs, aWt)
	a = m.M
	if kw == 0 {
		ap = 451
		aq = Cn
		goto h
	}
	aWu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kw)
	a = m.M
	aWv = m.G40
	aWw = m.Env.PyDict_SetItem(m, q, aWv, kw)
	a = m.M
	if !(0 <= aWw) {
		Co = 0
		f = e
		g = b
		h = Co
		i = Co
		j = Co
		k = d
		l = c
		n = q
		o = 425
		p = kw
		goto a
	}
	abL = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < abL {
		goto kv
	}
	abM = abL + -1
	*(*int32)(unsafe.Add(a, uint32(kw))) = abM
	if abM != 0 {
		goto kv
	}
	m.Env.X_Py_Dealloc(m, kw)
	a = m.M
kv:
	aWx = m.G1
	aWy = *(*int32)(unsafe.Add(a, uint32(aWx)+uint32(_consts[22])))
	hN = Fn4925(m, aWy)
	a = m.M
	if hN == 0 {
		aA = 452
		goto m
	}
	aWz = m.G1
	abN = *(*int32)(unsafe.Add(a, uint32(aWz)+uint32(_consts[356])))
	aWA = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	abO = *(*int32)(unsafe.Add(a, uint32(aWA)+72))
	if abO == 0 {
		goto td
	}
	aWB = m.T0[abO].(func(*base.Module, int32, int32) int32)(m, hN, abN)
	a = m.M
	dY = aWB
te:
	if dY != 0 {
		goto tf
	}
	Cp = 0
	f = e
	g = b
	h = Cp
	i = Cp
	j = Cp
	k = d
	l = c
	n = q
	o = 452
	p = hN
	goto a
td:
	aWC = m.Env.PyObject_GetAttr(m, hN, abN)
	a = m.M
	dY = aWC
	goto te
tf:
	abP = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < abP {
		goto kw
	}
	abQ = abP + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = abQ
	if abQ != 0 {
		goto kw
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
kw:
	aWD = m.G1
	abR = *(*int32)(unsafe.Add(a, uint32(aWD)+uint32(_consts[360])))
	aWE = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	abS = *(*int32)(unsafe.Add(a, uint32(aWE)+72))
	if abS == 0 {
		goto tg
	}
	aWF = m.T0[abS].(func(*base.Module, int32, int32) int32)(m, dY, abR)
	a = m.M
	hO = aWF
th:
	if hO != 0 {
		goto ti
	}
	a8 = dY
	a9 = 452
	ba = 0
	goto u
tg:
	aWG = m.Env.PyObject_GetAttr(m, dY, abR)
	a = m.M
	hO = aWG
	goto th
ti:
	abT = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < abT {
		goto kx
	}
	abU = abT + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = abU
	if abU != 0 {
		goto kx
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
kx:
	sK = m.G1
	abV = 0
	aWH = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[350])))
	aWI = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[253])))
	aWJ = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[1])))
	aWK = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[361])))
	kx = Fn4932(m, sK+799696, abV, aWH, abV, aWI, aWJ, aWK)
	a = m.M
	if kx == 0 {
		ap = 452
		aq = hO
		goto h
	}
	aWL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kx)
	a = m.M
	aWM = m.Env.PyDict_SetItem(m, q, hO, kx)
	a = m.M
	if aWM < 0 {
		qN = kx
		qO = hO
		goto L
	}
	abW = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < abW {
		goto ky
	}
	abX = abW + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = abX
	if abX != 0 {
		goto ky
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
ky:
	abY = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < abY {
		goto kz
	}
	abZ = abY + -1
	*(*int32)(unsafe.Add(a, uint32(kx))) = abZ
	if abZ != 0 {
		goto kz
	}
	m.Env.X_Py_Dealloc(m, kx)
	a = m.M
kz:
	aWN = m.G1
	aWO = *(*int32)(unsafe.Add(a, uint32(aWN)+uint32(_consts[22])))
	hP = Fn4925(m, aWO)
	a = m.M
	if hP == 0 {
		ap = 453
		aq = 0
		goto h
	}
	aWP = m.G1
	ab0 = *(*int32)(unsafe.Add(a, uint32(aWP)+uint32(_consts[356])))
	aWQ = *(*int32)(unsafe.Add(a, uint32(hP)+4))
	ab1 = *(*int32)(unsafe.Add(a, uint32(aWQ)+72))
	if ab1 == 0 {
		goto tj
	}
	aWR = m.T0[ab1].(func(*base.Module, int32, int32) int32)(m, hP, ab0)
	a = m.M
	dZ = aWR
tk:
	if dZ != 0 {
		goto tl
	}
	a8 = hP
	a9 = 453
	ba = 0
	goto u
tj:
	aWS = m.Env.PyObject_GetAttr(m, hP, ab0)
	a = m.M
	dZ = aWS
	goto tk
tl:
	ab2 = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < ab2 {
		goto kA
	}
	ab3 = ab2 + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = ab3
	if ab3 != 0 {
		goto kA
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
kA:
	aWT = m.G1
	ab4 = *(*int32)(unsafe.Add(a, uint32(aWT)+uint32(_consts[362])))
	aWU = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	ab5 = *(*int32)(unsafe.Add(a, uint32(aWU)+72))
	if ab5 == 0 {
		goto tm
	}
	aWV = m.T0[ab5].(func(*base.Module, int32, int32) int32)(m, dZ, ab4)
	a = m.M
	hQ = aWV
tn:
	if hQ != 0 {
		goto to
	}
	ap = 453
	aq = dZ
	goto h
tm:
	aWW = m.Env.PyObject_GetAttr(m, dZ, ab4)
	a = m.M
	hQ = aWW
	goto tn
to:
	ab6 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < ab6 {
		goto kB
	}
	ab7 = ab6 + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ab7
	if ab7 != 0 {
		goto kB
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
kB:
	Cq = 0
	sL = m.G1
	aWX = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[350])))
	aWY = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[253])))
	aWZ = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[1])))
	aW0 = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[363])))
	ky = Fn4932(m, sL+799712, Cq, aWX, Cq, aWY, aWZ, aW0)
	a = m.M
	if ky == 0 {
		a8 = hQ
		a9 = 453
		ba = Cq
		goto u
	}
	aW1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ky)
	a = m.M
	aW2 = m.Env.PyDict_SetItem(m, q, hQ, ky)
	a = m.M
	if !(0 <= aW2) {
		Cr = 0
		aa = hQ
		ab = Cr
		ac = Cr
		ad = Cr
		ae = d
		af = c
		ag = q
		ah = 425
		ai = ky
		goto f
	}
	ab8 = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < ab8 {
		goto kC
	}
	ab9 = ab8 + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = ab9
	if ab9 != 0 {
		goto kC
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
kC:
	aca = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < aca {
		goto kD
	}
	acb = aca + -1
	*(*int32)(unsafe.Add(a, uint32(ky))) = acb
	if acb != 0 {
		goto kD
	}
	m.Env.X_Py_Dealloc(m, ky)
	a = m.M
kD:
	aW3 = m.G1
	aW4 = *(*int32)(unsafe.Add(a, uint32(aW3)+uint32(_consts[22])))
	hR = Fn4925(m, aW4)
	a = m.M
	if hR == 0 {
		aA = 454
		goto m
	}
	aW5 = m.G1
	acc = *(*int32)(unsafe.Add(a, uint32(aW5)+uint32(_consts[356])))
	aW6 = *(*int32)(unsafe.Add(a, uint32(hR)+4))
	acd = *(*int32)(unsafe.Add(a, uint32(aW6)+72))
	if acd == 0 {
		goto tp
	}
	aW7 = m.T0[acd].(func(*base.Module, int32, int32) int32)(m, hR, acc)
	a = m.M
	d0 = aW7
tq:
	if d0 != 0 {
		goto tr
	}
	Cs = 0
	f = e
	g = b
	h = Cs
	i = Cs
	j = Cs
	k = d
	l = c
	n = q
	o = 454
	p = hR
	goto a
tp:
	aW8 = m.Env.PyObject_GetAttr(m, hR, acc)
	a = m.M
	d0 = aW8
	goto tq
tr:
	ace = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < ace {
		goto kE
	}
	acf = ace + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = acf
	if acf != 0 {
		goto kE
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
kE:
	aW9 = m.G1
	acg = *(*int32)(unsafe.Add(a, uint32(aW9)+uint32(_consts[364])))
	aXa = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	ach = *(*int32)(unsafe.Add(a, uint32(aXa)+72))
	if ach == 0 {
		goto ts
	}
	aXb = m.T0[ach].(func(*base.Module, int32, int32) int32)(m, d0, acg)
	a = m.M
	hS = aXb
tt:
	if hS != 0 {
		goto tu
	}
	a8 = d0
	a9 = 454
	ba = 0
	goto u
ts:
	aXc = m.Env.PyObject_GetAttr(m, d0, acg)
	a = m.M
	hS = aXc
	goto tt
tu:
	aci = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < aci {
		goto kF
	}
	acj = aci + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = acj
	if acj != 0 {
		goto kF
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
kF:
	sM = m.G1
	ack = 0
	aXd = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[350])))
	aXe = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[253])))
	aXf = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[1])))
	aXg = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[365])))
	kz = Fn4932(m, sM+799728, ack, aXd, ack, aXe, aXf, aXg)
	a = m.M
	if kz == 0 {
		ap = 454
		aq = hS
		goto h
	}
	aXh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kz)
	a = m.M
	aXi = m.Env.PyDict_SetItem(m, q, hS, kz)
	a = m.M
	if aXi < 0 {
		qN = kz
		qO = hS
		goto L
	}
	acl = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < acl {
		goto kG
	}
	acm = acl + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = acm
	if acm != 0 {
		goto kG
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
kG:
	acn = *(*int32)(unsafe.Add(a, uint32(kz)))
	if 1073741823 < acn {
		goto kH
	}
	aco = acn + -1
	*(*int32)(unsafe.Add(a, uint32(kz))) = aco
	if aco != 0 {
		goto kH
	}
	m.Env.X_Py_Dealloc(m, kz)
	a = m.M
kH:
	aXj = m.G1
	aXk = *(*int32)(unsafe.Add(a, uint32(aXj)+uint32(_consts[22])))
	hT = Fn4925(m, aXk)
	a = m.M
	if hT == 0 {
		ap = 455
		aq = 0
		goto h
	}
	aXl = m.G1
	acp = *(*int32)(unsafe.Add(a, uint32(aXl)+uint32(_consts[366])))
	aXm = *(*int32)(unsafe.Add(a, uint32(hT)+4))
	acq = *(*int32)(unsafe.Add(a, uint32(aXm)+72))
	if acq == 0 {
		goto tv
	}
	aXn = m.T0[acq].(func(*base.Module, int32, int32) int32)(m, hT, acp)
	a = m.M
	hU = aXn
tw:
	if hU != 0 {
		goto tx
	}
	a8 = hT
	a9 = 455
	ba = 0
	goto u
tv:
	aXo = m.Env.PyObject_GetAttr(m, hT, acp)
	a = m.M
	hU = aXo
	goto tw
tx:
	acr = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < acr {
		goto kI
	}
	acs = acr + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = acs
	if acs != 0 {
		goto kI
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
kI:
	sN = m.G1
	act = 0
	aXp = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[350])))
	aXq = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[253])))
	aXr = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[1])))
	aXs = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[367])))
	kA = Fn4932(m, sN+799744, act, aXp, act, aXq, aXr, aXs)
	a = m.M
	if kA == 0 {
		ap = 455
		aq = hU
		goto h
	}
	aXt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kA)
	a = m.M
	aXu = m.Env.PyDict_SetItem(m, q, hU, kA)
	a = m.M
	if aXu < 0 {
		qN = kA
		qO = hU
		goto L
	}
	acu = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < acu {
		goto kJ
	}
	acv = acu + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = acv
	if acv != 0 {
		goto kJ
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
kJ:
	acw = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < acw {
		goto kK
	}
	acx = acw + -1
	*(*int32)(unsafe.Add(a, uint32(kA))) = acx
	if acx != 0 {
		goto kK
	}
	m.Env.X_Py_Dealloc(m, kA)
	a = m.M
kK:
	aXv = m.G1
	aXw = *(*int32)(unsafe.Add(a, uint32(aXv)+uint32(_consts[22])))
	hV = Fn4925(m, aXw)
	a = m.M
	if hV == 0 {
		ap = 456
		aq = 0
		goto h
	}
	aXx = m.G1
	acy = *(*int32)(unsafe.Add(a, uint32(aXx)+uint32(_consts[356])))
	aXy = *(*int32)(unsafe.Add(a, uint32(hV)+4))
	acz = *(*int32)(unsafe.Add(a, uint32(aXy)+72))
	if acz == 0 {
		goto ty
	}
	aXz = m.T0[acz].(func(*base.Module, int32, int32) int32)(m, hV, acy)
	a = m.M
	d1 = aXz
tz:
	if d1 != 0 {
		goto tA
	}
	a8 = hV
	a9 = 456
	ba = 0
	goto u
ty:
	aXA = m.Env.PyObject_GetAttr(m, hV, acy)
	a = m.M
	d1 = aXA
	goto tz
tA:
	acA = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < acA {
		goto kL
	}
	acB = acA + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = acB
	if acB != 0 {
		goto kL
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
kL:
	aXB = m.G1
	acC = *(*int32)(unsafe.Add(a, uint32(aXB)+uint32(_consts[34])))
	aXC = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	acD = *(*int32)(unsafe.Add(a, uint32(aXC)+72))
	if acD == 0 {
		goto tB
	}
	aXD = m.T0[acD].(func(*base.Module, int32, int32) int32)(m, d1, acC)
	a = m.M
	hW = aXD
tC:
	if hW != 0 {
		goto tD
	}
	ap = 456
	aq = d1
	goto h
tB:
	aXE = m.Env.PyObject_GetAttr(m, d1, acC)
	a = m.M
	hW = aXE
	goto tC
tD:
	acE = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < acE {
		goto kM
	}
	acF = acE + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = acF
	if acF != 0 {
		goto kM
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
kM:
	Ct = 0
	sO = m.G1
	aXF = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[350])))
	aXG = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[253])))
	aXH = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[1])))
	aXI = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[368])))
	kB = Fn4932(m, sO+799760, Ct, aXF, Ct, aXG, aXH, aXI)
	a = m.M
	if kB == 0 {
		a8 = hW
		a9 = 456
		ba = Ct
		goto u
	}
	aXJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kB)
	a = m.M
	aXK = m.Env.PyDict_SetItem(m, q, hW, kB)
	a = m.M
	if !(0 <= aXK) {
		Cu = 0
		aa = hW
		ab = Cu
		ac = Cu
		ad = Cu
		ae = d
		af = c
		ag = q
		ah = 425
		ai = kB
		goto f
	}
	acG = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < acG {
		goto kN
	}
	acH = acG + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = acH
	if acH != 0 {
		goto kN
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
kN:
	acI = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < acI {
		goto kO
	}
	acJ = acI + -1
	*(*int32)(unsafe.Add(a, uint32(kB))) = acJ
	if acJ != 0 {
		goto kO
	}
	m.Env.X_Py_Dealloc(m, kB)
	a = m.M
kO:
	aXL = m.G1
	aXM = *(*int32)(unsafe.Add(a, uint32(aXL)+uint32(_consts[22])))
	hX = Fn4925(m, aXM)
	a = m.M
	if hX == 0 {
		aA = 457
		goto m
	}
	aXN = m.G1
	acK = *(*int32)(unsafe.Add(a, uint32(aXN)+uint32(_consts[356])))
	aXO = *(*int32)(unsafe.Add(a, uint32(hX)+4))
	acL = *(*int32)(unsafe.Add(a, uint32(aXO)+72))
	if acL == 0 {
		goto tE
	}
	aXP = m.T0[acL].(func(*base.Module, int32, int32) int32)(m, hX, acK)
	a = m.M
	d2 = aXP
tF:
	if d2 != 0 {
		goto tG
	}
	Cv = 0
	f = e
	g = b
	h = Cv
	i = Cv
	j = Cv
	k = d
	l = c
	n = q
	o = 457
	p = hX
	goto a
tE:
	aXQ = m.Env.PyObject_GetAttr(m, hX, acK)
	a = m.M
	d2 = aXQ
	goto tF
tG:
	acM = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < acM {
		goto kP
	}
	acN = acM + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = acN
	if acN != 0 {
		goto kP
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
kP:
	aXR = m.G1
	acO = *(*int32)(unsafe.Add(a, uint32(aXR)+uint32(_consts[33])))
	aXS = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	acP = *(*int32)(unsafe.Add(a, uint32(aXS)+72))
	if acP == 0 {
		goto tH
	}
	aXT = m.T0[acP].(func(*base.Module, int32, int32) int32)(m, d2, acO)
	a = m.M
	hY = aXT
tI:
	if hY != 0 {
		goto tJ
	}
	a8 = d2
	a9 = 457
	ba = 0
	goto u
tH:
	aXU = m.Env.PyObject_GetAttr(m, d2, acO)
	a = m.M
	hY = aXU
	goto tI
tJ:
	acQ = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < acQ {
		goto kQ
	}
	acR = acQ + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = acR
	if acR != 0 {
		goto kQ
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
kQ:
	sP = m.G1
	acS = 0
	aXV = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[350])))
	aXW = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[253])))
	aXX = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[1])))
	aXY = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[369])))
	kC = Fn4932(m, sP+799776, acS, aXV, acS, aXW, aXX, aXY)
	a = m.M
	if kC == 0 {
		ap = 457
		aq = hY
		goto h
	}
	aXZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kC)
	a = m.M
	aX0 = m.Env.PyDict_SetItem(m, q, hY, kC)
	a = m.M
	if aX0 < 0 {
		qN = kC
		qO = hY
		goto L
	}
	acT = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < acT {
		goto kR
	}
	acU = acT + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = acU
	if acU != 0 {
		goto kR
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
kR:
	acV = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < acV {
		goto kS
	}
	acW = acV + -1
	*(*int32)(unsafe.Add(a, uint32(kC))) = acW
	if acW != 0 {
		goto kS
	}
	m.Env.X_Py_Dealloc(m, kC)
	a = m.M
kS:
	aX1 = m.G1
	aX2 = *(*int32)(unsafe.Add(a, uint32(aX1)+uint32(_consts[22])))
	hZ = Fn4925(m, aX2)
	a = m.M
	if hZ == 0 {
		ap = 458
		aq = 0
		goto h
	}
	aX3 = m.G1
	acX = *(*int32)(unsafe.Add(a, uint32(aX3)+uint32(_consts[356])))
	aX4 = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	acY = *(*int32)(unsafe.Add(a, uint32(aX4)+72))
	if acY == 0 {
		goto tK
	}
	aX5 = m.T0[acY].(func(*base.Module, int32, int32) int32)(m, hZ, acX)
	a = m.M
	d3 = aX5
tL:
	if d3 != 0 {
		goto tM
	}
	ac5 = hZ
	ac6 = 0
tN:
	aI = ac5
	aJ = 458
	aK = ac6
	goto o
tK:
	aX6 = m.Env.PyObject_GetAttr(m, hZ, acX)
	a = m.M
	d3 = aX6
	goto tL
tO:
	aYf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kD)
	a = m.M
	aYg = m.Env.PyDict_SetItem(m, q, h0, kD)
	a = m.M
	if 0 <= aYg {
		goto tP
	}
	Cy = 0
	aa = h0
	ab = Cy
	ac = Cy
	ad = Cy
	ae = d
	af = c
	ag = q
	ah = 425
	ai = kD
	goto f
tM:
	acZ = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < acZ {
		goto kT
	}
	ac0 = acZ + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = ac0
	if ac0 != 0 {
		goto kT
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
kT:
	aX7 = m.G1
	ac1 = *(*int32)(unsafe.Add(a, uint32(aX7)+uint32(_consts[35])))
	aX8 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	ac2 = *(*int32)(unsafe.Add(a, uint32(aX8)+72))
	if ac2 == 0 {
		goto tQ
	}
	aX9 = m.T0[ac2].(func(*base.Module, int32, int32) int32)(m, d3, ac1)
	a = m.M
	h0 = aX9
tR:
	if h0 != 0 {
		goto tS
	}
	Cw = 0
	f = e
	g = b
	h = Cw
	i = Cw
	j = Cw
	k = d
	l = c
	n = q
	o = 458
	p = d3
	goto a
tQ:
	aYa = m.Env.PyObject_GetAttr(m, d3, ac1)
	a = m.M
	h0 = aYa
	goto tR
tS:
	ac3 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < ac3 {
		goto kU
	}
	ac4 = ac3 + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = ac4
	if ac4 != 0 {
		goto kU
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
kU:
	Cx = 0
	sQ = m.G1
	aYb = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[350])))
	aYc = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[253])))
	aYd = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[1])))
	aYe = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[370])))
	kD = Fn4932(m, sQ+799792, Cx, aYb, Cx, aYc, aYd, aYe)
	a = m.M
	if kD != 0 {
		goto tO
	}
	ac5 = h0
	ac6 = Cx
	goto tN
tP:
	ac7 = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < ac7 {
		goto kV
	}
	ac8 = ac7 + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = ac8
	if ac8 != 0 {
		goto kV
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
kV:
	ac9 = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < ac9 {
		goto kW
	}
	ada = ac9 + -1
	*(*int32)(unsafe.Add(a, uint32(kD))) = ada
	if ada != 0 {
		goto kW
	}
	m.Env.X_Py_Dealloc(m, kD)
	a = m.M
kW:
	aYh = m.G1
	aYi = *(*int32)(unsafe.Add(a, uint32(aYh)+uint32(_consts[22])))
	h1 = Fn4925(m, aYi)
	a = m.M
	if h1 == 0 {
		aA = 459
		goto m
	}
	aYj = m.G1
	adb = *(*int32)(unsafe.Add(a, uint32(aYj)+uint32(_consts[356])))
	aYk = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	adc = *(*int32)(unsafe.Add(a, uint32(aYk)+72))
	if adc == 0 {
		goto tT
	}
	aYl = m.T0[adc].(func(*base.Module, int32, int32) int32)(m, h1, adb)
	a = m.M
	d4 = aYl
tU:
	if d4 != 0 {
		goto tV
	}
	Cz = 0
	f = e
	g = b
	h = Cz
	i = Cz
	j = Cz
	k = d
	l = c
	n = q
	o = 459
	p = h1
	goto a
tT:
	aYm = m.Env.PyObject_GetAttr(m, h1, adb)
	a = m.M
	d4 = aYm
	goto tU
tV:
	add = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < add {
		goto kX
	}
	ade = add + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = ade
	if ade != 0 {
		goto kX
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
kX:
	aYn = m.G1
	adf = *(*int32)(unsafe.Add(a, uint32(aYn)+uint32(_consts[371])))
	aYo = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	adg = *(*int32)(unsafe.Add(a, uint32(aYo)+72))
	if adg == 0 {
		goto tW
	}
	aYp = m.T0[adg].(func(*base.Module, int32, int32) int32)(m, d4, adf)
	a = m.M
	h2 = aYp
tX:
	if h2 != 0 {
		goto tY
	}
	aI = d4
	aJ = 459
	aK = 0
	goto o
tW:
	aYq = m.Env.PyObject_GetAttr(m, d4, adf)
	a = m.M
	h2 = aYq
	goto tX
tY:
	adh = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < adh {
		goto kY
	}
	adi = adh + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = adi
	if adi != 0 {
		goto kY
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
kY:
	sR = m.G1
	adj = 0
	aYr = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[350])))
	aYs = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[253])))
	aYt = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[1])))
	aYu = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[372])))
	kE = Fn4932(m, sR+799808, adj, aYr, adj, aYs, aYt, aYu)
	a = m.M
	if kE == 0 {
		CA = 0
		f = e
		g = b
		h = CA
		i = CA
		j = CA
		k = d
		l = c
		n = q
		o = 459
		p = h2
		goto a
	}
	aYv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kE)
	a = m.M
	aYw = m.Env.PyDict_SetItem(m, q, h2, kE)
	a = m.M
	if !(0 <= aYw) {
		CB = 0
		aa = kE
		ab = CB
		ac = CB
		ad = CB
		ae = d
		af = c
		ag = q
		ah = 425
		ai = h2
		goto f
	}
	adk = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < adk {
		goto kZ
	}
	adl = adk + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = adl
	if adl != 0 {
		goto kZ
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
kZ:
	adm = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < adm {
		goto k0
	}
	adn = adm + -1
	*(*int32)(unsafe.Add(a, uint32(kE))) = adn
	if adn != 0 {
		goto k0
	}
	m.Env.X_Py_Dealloc(m, kE)
	a = m.M
k0:
	aYx = m.G1
	aYy = *(*int32)(unsafe.Add(a, uint32(aYx)+uint32(_consts[22])))
	h3 = Fn4925(m, aYy)
	a = m.M
	if h3 == 0 {
		aH = 460
		goto p
	}
	aYz = m.G1
	ado = *(*int32)(unsafe.Add(a, uint32(aYz)+uint32(_consts[373])))
	aYA = *(*int32)(unsafe.Add(a, uint32(h3)+4))
	adp = *(*int32)(unsafe.Add(a, uint32(aYA)+72))
	if adp == 0 {
		goto tZ
	}
	aYB = m.T0[adp].(func(*base.Module, int32, int32) int32)(m, h3, ado)
	a = m.M
	h4 = aYB
t0:
	if h4 != 0 {
		goto t1
	}
	aI = h3
	aJ = 460
	aK = 0
	goto o
tZ:
	aYC = m.Env.PyObject_GetAttr(m, h3, ado)
	a = m.M
	h4 = aYC
	goto t0
t1:
	adq = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < adq {
		goto k1
	}
	adr = adq + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = adr
	if adr != 0 {
		goto k1
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
k1:
	sS = m.G1
	ads = 0
	aYD = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[350])))
	aYE = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[253])))
	aYF = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[1])))
	aYG = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[374])))
	kF = Fn4932(m, sS+799824, ads, aYD, ads, aYE, aYF, aYG)
	a = m.M
	if kF == 0 {
		CC = 0
		f = e
		g = b
		h = CC
		i = CC
		j = CC
		k = d
		l = c
		n = q
		o = 460
		p = h4
		goto a
	}
	aYH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kF)
	a = m.M
	aYI = m.Env.PyDict_SetItem(m, q, h4, kF)
	a = m.M
	if !(0 <= aYI) {
		CD = 0
		aa = kF
		ab = CD
		ac = CD
		ad = CD
		ae = d
		af = c
		ag = q
		ah = 425
		ai = h4
		goto f
	}
	adt = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < adt {
		goto k2
	}
	adu = adt + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = adu
	if adu != 0 {
		goto k2
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
k2:
	adv = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < adv {
		goto k3
	}
	adw = adv + -1
	*(*int32)(unsafe.Add(a, uint32(kF))) = adw
	if adw != 0 {
		goto k3
	}
	m.Env.X_Py_Dealloc(m, kF)
	a = m.M
k3:
	aYJ = m.G1
	aYK = *(*int32)(unsafe.Add(a, uint32(aYJ)+uint32(_consts[22])))
	h5 = Fn4925(m, aYK)
	a = m.M
	if h5 == 0 {
		aH = 461
		goto p
	}
	aYL = m.G1
	adx = *(*int32)(unsafe.Add(a, uint32(aYL)+uint32(_consts[375])))
	aYM = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	ady = *(*int32)(unsafe.Add(a, uint32(aYM)+72))
	if ady == 0 {
		goto t2
	}
	aYN = m.T0[ady].(func(*base.Module, int32, int32) int32)(m, h5, adx)
	a = m.M
	h6 = aYN
t3:
	if h6 != 0 {
		goto t4
	}
	aI = h5
	aJ = 461
	aK = 0
	goto o
t2:
	aYO = m.Env.PyObject_GetAttr(m, h5, adx)
	a = m.M
	h6 = aYO
	goto t3
t4:
	adz = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < adz {
		goto k4
	}
	adA = adz + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = adA
	if adA != 0 {
		goto k4
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
k4:
	sT = m.G1
	adB = 0
	aYP = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[350])))
	aYQ = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[253])))
	aYR = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[1])))
	aYS = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[376])))
	kG = Fn4932(m, sT+799840, adB, aYP, adB, aYQ, aYR, aYS)
	a = m.M
	if kG == 0 {
		CE = 0
		f = e
		g = b
		h = CE
		i = CE
		j = CE
		k = d
		l = c
		n = q
		o = 461
		p = h6
		goto a
	}
	aYT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kG)
	a = m.M
	aYU = m.Env.PyDict_SetItem(m, q, h6, kG)
	a = m.M
	if !(0 <= aYU) {
		CF = 0
		aa = kG
		ab = CF
		ac = CF
		ad = CF
		ae = d
		af = c
		ag = q
		ah = 425
		ai = h6
		goto f
	}
	adC = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < adC {
		goto k5
	}
	adD = adC + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = adD
	if adD != 0 {
		goto k5
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
k5:
	adE = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < adE {
		goto k6
	}
	adF = adE + -1
	*(*int32)(unsafe.Add(a, uint32(kG))) = adF
	if adF != 0 {
		goto k6
	}
	m.Env.X_Py_Dealloc(m, kG)
	a = m.M
k6:
	aYV = m.G1
	aYW = *(*int32)(unsafe.Add(a, uint32(aYV)+uint32(_consts[22])))
	h7 = Fn4925(m, aYW)
	a = m.M
	if h7 == 0 {
		aH = 462
		goto p
	}
	aYX = m.G1
	adG = *(*int32)(unsafe.Add(a, uint32(aYX)+uint32(_consts[377])))
	aYY = *(*int32)(unsafe.Add(a, uint32(h7)+4))
	adH = *(*int32)(unsafe.Add(a, uint32(aYY)+72))
	if adH == 0 {
		goto t5
	}
	aYZ = m.T0[adH].(func(*base.Module, int32, int32) int32)(m, h7, adG)
	a = m.M
	h8 = aYZ
t6:
	if h8 != 0 {
		goto t7
	}
	aI = h7
	aJ = 462
	aK = 0
	goto o
t5:
	aY0 = m.Env.PyObject_GetAttr(m, h7, adG)
	a = m.M
	h8 = aY0
	goto t6
t7:
	adI = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < adI {
		goto k7
	}
	adJ = adI + -1
	*(*int32)(unsafe.Add(a, uint32(h7))) = adJ
	if adJ != 0 {
		goto k7
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
k7:
	sU = m.G1
	adK = 0
	aY1 = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[350])))
	aY2 = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[253])))
	aY3 = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[1])))
	aY4 = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[378])))
	kH = Fn4932(m, sU+799856, adK, aY1, adK, aY2, aY3, aY4)
	a = m.M
	if kH == 0 {
		CG = 0
		f = e
		g = b
		h = CG
		i = CG
		j = CG
		k = d
		l = c
		n = q
		o = 462
		p = h8
		goto a
	}
	aY5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kH)
	a = m.M
	aY6 = m.Env.PyDict_SetItem(m, q, h8, kH)
	a = m.M
	if !(0 <= aY6) {
		CH = 0
		aa = kH
		ab = CH
		ac = CH
		ad = CH
		ae = d
		af = c
		ag = q
		ah = 425
		ai = h8
		goto f
	}
	adL = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < adL {
		goto k8
	}
	adM = adL + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = adM
	if adM != 0 {
		goto k8
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
k8:
	adN = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < adN {
		goto k9
	}
	adO = adN + -1
	*(*int32)(unsafe.Add(a, uint32(kH))) = adO
	if adO != 0 {
		goto k9
	}
	m.Env.X_Py_Dealloc(m, kH)
	a = m.M
k9:
	aY7 = m.G1
	aY8 = *(*int32)(unsafe.Add(a, uint32(aY7)+uint32(_consts[22])))
	h9 = Fn4925(m, aY8)
	a = m.M
	if h9 == 0 {
		aH = 463
		goto p
	}
	aY9 = m.G1
	adP = *(*int32)(unsafe.Add(a, uint32(aY9)+uint32(_consts[356])))
	aZa = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	adQ = *(*int32)(unsafe.Add(a, uint32(aZa)+72))
	if adQ == 0 {
		goto t8
	}
	aZb = m.T0[adQ].(func(*base.Module, int32, int32) int32)(m, h9, adP)
	a = m.M
	d5 = aZb
t9:
	if d5 != 0 {
		goto ua
	}
	aI = h9
	aJ = 463
	aK = 0
	goto o
t8:
	aZc = m.Env.PyObject_GetAttr(m, h9, adP)
	a = m.M
	d5 = aZc
	goto t9
ua:
	adR = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < adR {
		goto la
	}
	adS = adR + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = adS
	if adS != 0 {
		goto la
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
la:
	aZd = m.G1
	adT = *(*int32)(unsafe.Add(a, uint32(aZd)+uint32(_consts[32])))
	aZe = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	adU = *(*int32)(unsafe.Add(a, uint32(aZe)+72))
	if adU == 0 {
		goto ub
	}
	aZf = m.T0[adU].(func(*base.Module, int32, int32) int32)(m, d5, adT)
	a = m.M
	c5 = aZf
uc:
	if c5 != 0 {
		goto ud
	}
	CI = 0
	f = e
	g = b
	h = CI
	i = CI
	j = CI
	k = d
	l = c
	n = q
	o = 463
	p = d5
	goto a
ub:
	aZg = m.Env.PyObject_GetAttr(m, d5, adT)
	a = m.M
	c5 = aZg
	goto uc
ud:
	adV = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < adV {
		goto lb
	}
	adW = adV + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = adW
	if adW != 0 {
		goto lb
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
lb:
	CJ = 463
	aZh = m.G1
	aZi = *(*int32)(unsafe.Add(a, uint32(aZh)+uint32(_consts[257])))
	qs = Fn4925(m, aZi)
	a = m.M
	if qs == 0 {
		wY = c5
		wZ = CJ
		goto W
	}
	aZj = m.G1
	aZk = *(*int32)(unsafe.Add(a, uint32(aZj)+uint32(_consts[242])))
	sV = Fn4925(m, aZk)
	a = m.M
	if sV == 0 {
		Gq = c5
		Gr = 0
		Gs = qs
		Gt = d
		Gu = c
		Gv = q
		Gw = CJ
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sV
	qt = Fn4931(m, qs, b+52, -2147483647)
	a = m.M
	adX = *(*int32)(unsafe.Add(a, uint32(sV)))
	if 1073741823 < adX {
		goto lc
	}
	adY = adX + -1
	*(*int32)(unsafe.Add(a, uint32(sV))) = adY
	if adY != 0 {
		goto lc
	}
	m.Env.X_Py_Dealloc(m, sV)
	a = m.M
lc:
	adZ = *(*int32)(unsafe.Add(a, uint32(qs)))
	if 1073741823 < adZ {
		goto ld
	}
	ad0 = adZ + -1
	*(*int32)(unsafe.Add(a, uint32(qs))) = ad0
	if ad0 != 0 {
		goto ld
	}
	m.Env.X_Py_Dealloc(m, qs)
	a = m.M
ld:
	if qt == 0 {
		aI = c5
		aJ = CJ
		aK = 0
		goto o
	}
	aZl = m.Env.PyDict_SetItem(m, q, c5, qt)
	a = m.M
	if !(0 <= aZl) {
		CK = 0
		aa = c5
		ab = CK
		ac = CK
		ad = CK
		ae = d
		af = c
		ag = q
		ah = 425
		ai = qt
		goto f
	}
	ad1 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ad1 {
		goto le
	}
	ad2 = ad1 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = ad2
	if ad2 != 0 {
		goto le
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
le:
	ad3 = *(*int32)(unsafe.Add(a, uint32(qt)))
	if 1073741823 < ad3 {
		goto lf
	}
	ad4 = ad3 + -1
	*(*int32)(unsafe.Add(a, uint32(qt))) = ad4
	if ad4 != 0 {
		goto lf
	}
	m.Env.X_Py_Dealloc(m, qt)
	a = m.M
lf:
	aZm = m.G1
	aZn = *(*int32)(unsafe.Add(a, uint32(aZm)+uint32(_consts[22])))
	ia = Fn4925(m, aZn)
	a = m.M
	if ia == 0 {
		aA = 464
		goto m
	}
	aZo = m.G1
	ad5 = *(*int32)(unsafe.Add(a, uint32(aZo)+uint32(_consts[356])))
	aZp = *(*int32)(unsafe.Add(a, uint32(ia)+4))
	ad6 = *(*int32)(unsafe.Add(a, uint32(aZp)+72))
	if ad6 == 0 {
		goto ue
	}
	aZq = m.T0[ad6].(func(*base.Module, int32, int32) int32)(m, ia, ad5)
	a = m.M
	d6 = aZq
uf:
	if d6 != 0 {
		goto ug
	}
	CL = 0
	f = e
	g = b
	h = CL
	i = CL
	j = CL
	k = d
	l = c
	n = q
	o = 464
	p = ia
	goto a
ue:
	aZr = m.Env.PyObject_GetAttr(m, ia, ad5)
	a = m.M
	d6 = aZr
	goto uf
ug:
	ad7 = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < ad7 {
		goto lg
	}
	ad8 = ad7 + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = ad8
	if ad8 != 0 {
		goto lg
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
lg:
	aZs = m.G1
	ad9 = *(*int32)(unsafe.Add(a, uint32(aZs)+uint32(_consts[379])))
	aZt = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	aea = *(*int32)(unsafe.Add(a, uint32(aZt)+72))
	if aea == 0 {
		goto uh
	}
	aZu = m.T0[aea].(func(*base.Module, int32, int32) int32)(m, d6, ad9)
	a = m.M
	ib = aZu
ui:
	if ib != 0 {
		goto uj
	}
	aI = d6
	aJ = 464
	aK = 0
	goto o
uh:
	aZv = m.Env.PyObject_GetAttr(m, d6, ad9)
	a = m.M
	ib = aZv
	goto ui
uj:
	aeb = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < aeb {
		goto lh
	}
	aec = aeb + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = aec
	if aec != 0 {
		goto lh
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
lh:
	sW = m.G1
	aed = 0
	aZw = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[350])))
	aZx = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[253])))
	aZy = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[1])))
	aZz = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[380])))
	kI = Fn4932(m, sW+799872, aed, aZw, aed, aZx, aZy, aZz)
	a = m.M
	if kI == 0 {
		CM = 0
		f = e
		g = b
		h = CM
		i = CM
		j = CM
		k = d
		l = c
		n = q
		o = 464
		p = ib
		goto a
	}
	aZA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kI)
	a = m.M
	aZB = m.Env.PyDict_SetItem(m, q, ib, kI)
	a = m.M
	if !(0 <= aZB) {
		CN = 0
		aa = kI
		ab = CN
		ac = CN
		ad = CN
		ae = d
		af = c
		ag = q
		ah = 425
		ai = ib
		goto f
	}
	aee = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < aee {
		goto li
	}
	aef = aee + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = aef
	if aef != 0 {
		goto li
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
li:
	aeg = *(*int32)(unsafe.Add(a, uint32(kI)))
	if 1073741823 < aeg {
		goto lj
	}
	aeh = aeg + -1
	*(*int32)(unsafe.Add(a, uint32(kI))) = aeh
	if aeh != 0 {
		goto lj
	}
	m.Env.X_Py_Dealloc(m, kI)
	a = m.M
lj:
	aZC = m.G1
	aZD = *(*int32)(unsafe.Add(a, uint32(aZC)+uint32(_consts[48])))
	kJ = Fn4925(m, aZD)
	a = m.M
	if kJ == 0 {
		aH = 465
		goto p
	}
	CO = 0
	sX = m.G1
	aZE = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[350])))
	aZF = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[253])))
	aZG = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[1])))
	aZH = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[381])))
	kK = Fn4932(m, sX+799888, CO, aZE, CO, aZF, aZG, aZH)
	a = m.M
	if kK == 0 {
		aI = kJ
		aJ = 465
		aK = CO
		goto o
	}
	aZI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kK)
	a = m.M
	aZJ = m.Env.PyDict_SetItem(m, q, kJ, kK)
	a = m.M
	if !(0 <= aZJ) {
		CP = 0
		aa = kJ
		ab = CP
		ac = CP
		ad = CP
		ae = d
		af = c
		ag = q
		ah = 425
		ai = kK
		goto f
	}
	aei = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < aei {
		goto lk
	}
	aej = aei + -1
	*(*int32)(unsafe.Add(a, uint32(kJ))) = aej
	if aej != 0 {
		goto lk
	}
	m.Env.X_Py_Dealloc(m, kJ)
	a = m.M
lk:
	aek = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < aek {
		goto ll
	}
	ael = aek + -1
	*(*int32)(unsafe.Add(a, uint32(kK))) = ael
	if ael != 0 {
		goto ll
	}
	m.Env.X_Py_Dealloc(m, kK)
	a = m.M
ll:
	aem = 466
	aZK = m.G1
	aZL = *(*int32)(unsafe.Add(a, uint32(aZK)+uint32(_consts[382])))
	kL = Fn4925(m, aZL)
	a = m.M
	if kL == 0 {
		aH = aem
		goto p
	}
	sY = m.G1
	aen = 0
	aZM = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[350])))
	aZN = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[253])))
	aZO = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[1])))
	aZP = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[383])))
	kM = Fn4932(m, sY+799904, aen, aZM, aen, aZN, aZO, aZP)
	a = m.M
	if kM == 0 {
		CQ = 0
		f = e
		g = b
		h = CQ
		i = CQ
		j = CQ
		k = d
		l = c
		n = q
		o = aem
		p = kL
		goto a
	}
	aZQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kM)
	a = m.M
	aZR = m.Env.PyDict_SetItem(m, q, kL, kM)
	a = m.M
	if !(0 <= aZR) {
		CR = 0
		aa = kM
		ab = CR
		ac = CR
		ad = CR
		ae = d
		af = c
		ag = q
		ah = 425
		ai = kL
		goto f
	}
	aeo = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < aeo {
		goto lm
	}
	aep = aeo + -1
	*(*int32)(unsafe.Add(a, uint32(kL))) = aep
	if aep != 0 {
		goto lm
	}
	m.Env.X_Py_Dealloc(m, kL)
	a = m.M
lm:
	aeq = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < aeq {
		goto ln
	}
	aer = aeq + -1
	*(*int32)(unsafe.Add(a, uint32(kM))) = aer
	if aer != 0 {
		goto ln
	}
	m.Env.X_Py_Dealloc(m, kM)
	a = m.M
ln:
	aZS = m.G1
	aZT = *(*int32)(unsafe.Add(a, uint32(aZS)+uint32(_consts[49])))
	kN = Fn4925(m, aZT)
	a = m.M
	if kN == 0 {
		aH = 467
		goto p
	}
	CS = 0
	sZ = m.G1
	aZU = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[350])))
	aZV = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[253])))
	aZW = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[1])))
	aZX = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[384])))
	kO = Fn4932(m, sZ+799920, CS, aZU, CS, aZV, aZW, aZX)
	a = m.M
	if kO == 0 {
		aI = kN
		aJ = 467
		aK = CS
		goto o
	}
	aZY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kO)
	a = m.M
	aZZ = m.Env.PyDict_SetItem(m, q, kN, kO)
	a = m.M
	if !(0 <= aZZ) {
		CT = 0
		aa = kN
		ab = CT
		ac = CT
		ad = CT
		ae = d
		af = c
		ag = q
		ah = 425
		ai = kO
		goto f
	}
	aes = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < aes {
		goto lo
	}
	aet = aes + -1
	*(*int32)(unsafe.Add(a, uint32(kN))) = aet
	if aet != 0 {
		goto lo
	}
	m.Env.X_Py_Dealloc(m, kN)
	a = m.M
lo:
	aeu = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < aeu {
		goto lp
	}
	aev = aeu + -1
	*(*int32)(unsafe.Add(a, uint32(kO))) = aev
	if aev != 0 {
		goto lp
	}
	m.Env.X_Py_Dealloc(m, kO)
	a = m.M
lp:
	aew = 468
	aZ0 = m.G1
	aZ1 = *(*int32)(unsafe.Add(a, uint32(aZ0)+uint32(_consts[385])))
	kP = Fn4925(m, aZ1)
	a = m.M
	if kP == 0 {
		aH = aew
		goto p
	}
	s0 = m.G1
	aex = 0
	aZ2 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[350])))
	aZ3 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[253])))
	aZ4 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[1])))
	aZ5 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[386])))
	kQ = Fn4932(m, s0+799936, aex, aZ2, aex, aZ3, aZ4, aZ5)
	a = m.M
	if kQ == 0 {
		CU = 0
		f = e
		g = b
		h = CU
		i = CU
		j = CU
		k = d
		l = c
		n = q
		o = aew
		p = kP
		goto a
	}
	aZ6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kQ)
	a = m.M
	aZ7 = m.Env.PyDict_SetItem(m, q, kP, kQ)
	a = m.M
	if !(0 <= aZ7) {
		CV = 0
		aa = kQ
		ab = CV
		ac = CV
		ad = CV
		ae = d
		af = c
		ag = q
		ah = 425
		ai = kP
		goto f
	}
	aey = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < aey {
		goto lq
	}
	aez = aey + -1
	*(*int32)(unsafe.Add(a, uint32(kP))) = aez
	if aez != 0 {
		goto lq
	}
	m.Env.X_Py_Dealloc(m, kP)
	a = m.M
lq:
	aeA = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < aeA {
		goto lr
	}
	aeB = aeA + -1
	*(*int32)(unsafe.Add(a, uint32(kQ))) = aeB
	if aeB != 0 {
		goto lr
	}
	m.Env.X_Py_Dealloc(m, kQ)
	a = m.M
lr:
	aZ8 = m.G1
	aZ9 = *(*int32)(unsafe.Add(a, uint32(aZ8)+uint32(_consts[50])))
	kR = Fn4925(m, aZ9)
	a = m.M
	if kR == 0 {
		aH = 469
		goto p
	}
	CW = 0
	s1 = m.G1
	a0a = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[350])))
	a0b = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[253])))
	a0c = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[1])))
	a0d = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[387])))
	kS = Fn4932(m, s1+799952, CW, a0a, CW, a0b, a0c, a0d)
	a = m.M
	if kS == 0 {
		aI = kR
		aJ = 469
		aK = CW
		goto o
	}
	a0e = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kS)
	a = m.M
	a0f = m.Env.PyDict_SetItem(m, q, kR, kS)
	a = m.M
	if !(0 <= a0f) {
		CX = 0
		aa = kR
		ab = CX
		ac = CX
		ad = CX
		ae = d
		af = c
		ag = q
		ah = 425
		ai = kS
		goto f
	}
	aeC = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < aeC {
		goto ls
	}
	aeD = aeC + -1
	*(*int32)(unsafe.Add(a, uint32(kR))) = aeD
	if aeD != 0 {
		goto ls
	}
	m.Env.X_Py_Dealloc(m, kR)
	a = m.M
ls:
	aeE = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < aeE {
		goto lt
	}
	aeF = aeE + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = aeF
	if aeF != 0 {
		goto lt
	}
	m.Env.X_Py_Dealloc(m, kS)
	a = m.M
lt:
	aeG = 470
	a0g = m.G1
	a0h = *(*int32)(unsafe.Add(a, uint32(a0g)+uint32(_consts[388])))
	kT = Fn4925(m, a0h)
	a = m.M
	if kT == 0 {
		aH = aeG
		goto p
	}
	s2 = m.G1
	aeH = 0
	a0i = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[350])))
	a0j = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[253])))
	a0k = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[1])))
	a0l = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[389])))
	kU = Fn4932(m, s2+799968, aeH, a0i, aeH, a0j, a0k, a0l)
	a = m.M
	if kU == 0 {
		CY = 0
		f = e
		g = b
		h = CY
		i = CY
		j = CY
		k = d
		l = c
		n = q
		o = aeG
		p = kT
		goto a
	}
	a0m = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kU)
	a = m.M
	a0n = m.Env.PyDict_SetItem(m, q, kT, kU)
	a = m.M
	if !(0 <= a0n) {
		CZ = 0
		aa = kU
		ab = CZ
		ac = CZ
		ad = CZ
		ae = d
		af = c
		ag = q
		ah = 425
		ai = kT
		goto f
	}
	aeI = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < aeI {
		goto lu
	}
	aeJ = aeI + -1
	*(*int32)(unsafe.Add(a, uint32(kT))) = aeJ
	if aeJ != 0 {
		goto lu
	}
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
lu:
	aeK = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < aeK {
		goto lv
	}
	aeL = aeK + -1
	*(*int32)(unsafe.Add(a, uint32(kU))) = aeL
	if aeL != 0 {
		goto lv
	}
	m.Env.X_Py_Dealloc(m, kU)
	a = m.M
lv:
	a0o = m.G1
	a0p = *(*int32)(unsafe.Add(a, uint32(a0o)+uint32(_consts[26])))
	ic = Fn4925(m, a0p)
	a = m.M
	if ic == 0 {
		aH = 471
		goto p
	}
	a0q = m.G1
	aeM = *(*int32)(unsafe.Add(a, uint32(a0q)+uint32(_consts[390])))
	a0r = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	aeN = *(*int32)(unsafe.Add(a, uint32(a0r)+72))
	if aeN == 0 {
		goto uk
	}
	a0s = m.T0[aeN].(func(*base.Module, int32, int32) int32)(m, ic, aeM)
	a = m.M
	id = a0s
ul:
	if id != 0 {
		goto um
	}
	aI = ic
	aJ = 471
	aK = 0
	goto o
uk:
	a0t = m.Env.PyObject_GetAttr(m, ic, aeM)
	a = m.M
	id = a0t
	goto ul
um:
	aeO = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < aeO {
		goto lw
	}
	aeP = aeO + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = aeP
	if aeP != 0 {
		goto lw
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
lw:
	s3 = m.G1
	aeQ = 0
	a0u = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[350])))
	a0v = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[253])))
	a0w = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[1])))
	a0x = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[391])))
	kV = Fn4932(m, s3+799984, aeQ, a0u, aeQ, a0v, a0w, a0x)
	a = m.M
	if kV == 0 {
		C0 = 0
		f = e
		g = b
		h = C0
		i = C0
		j = C0
		k = d
		l = c
		n = q
		o = 471
		p = id
		goto a
	}
	a0y = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kV)
	a = m.M
	a0z = m.Env.PyDict_SetItem(m, q, id, kV)
	a = m.M
	if !(0 <= a0z) {
		C1 = 0
		aa = kV
		ab = C1
		ac = C1
		ad = C1
		ae = d
		af = c
		ag = q
		ah = 425
		ai = id
		goto f
	}
	aeR = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < aeR {
		goto lx
	}
	aeS = aeR + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = aeS
	if aeS != 0 {
		goto lx
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
lx:
	aeT = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < aeT {
		goto ly
	}
	aeU = aeT + -1
	*(*int32)(unsafe.Add(a, uint32(kV))) = aeU
	if aeU != 0 {
		goto ly
	}
	m.Env.X_Py_Dealloc(m, kV)
	a = m.M
ly:
	a0A = m.G1
	a0B = *(*int32)(unsafe.Add(a, uint32(a0A)+uint32(_consts[27])))
	ie = Fn4925(m, a0B)
	a = m.M
	if ie == 0 {
		aH = 472
		goto p
	}
	a0C = m.G1
	aeV = *(*int32)(unsafe.Add(a, uint32(a0C)+uint32(_consts[392])))
	a0D = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	aeW = *(*int32)(unsafe.Add(a, uint32(a0D)+72))
	if aeW == 0 {
		goto un
	}
	a0E = m.T0[aeW].(func(*base.Module, int32, int32) int32)(m, ie, aeV)
	a = m.M
	ig = a0E
uo:
	if ig != 0 {
		goto up
	}
	aI = ie
	aJ = 472
	aK = 0
	goto o
un:
	a0F = m.Env.PyObject_GetAttr(m, ie, aeV)
	a = m.M
	ig = a0F
	goto uo
up:
	aeX = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < aeX {
		goto lz
	}
	aeY = aeX + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = aeY
	if aeY != 0 {
		goto lz
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
lz:
	s4 = m.G1
	aeZ = 0
	a0G = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[350])))
	a0H = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[253])))
	a0I = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[1])))
	a0J = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[393])))
	kW = Fn4932(m, s4+800000, aeZ, a0G, aeZ, a0H, a0I, a0J)
	a = m.M
	if kW == 0 {
		C2 = 0
		f = e
		g = b
		h = C2
		i = C2
		j = C2
		k = d
		l = c
		n = q
		o = 472
		p = ig
		goto a
	}
	a0K = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kW)
	a = m.M
	a0L = m.Env.PyDict_SetItem(m, q, ig, kW)
	a = m.M
	if !(0 <= a0L) {
		C3 = 0
		aa = kW
		ab = C3
		ac = C3
		ad = C3
		ae = d
		af = c
		ag = q
		ah = 425
		ai = ig
		goto f
	}
	ae0 = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < ae0 {
		goto lA
	}
	ae1 = ae0 + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = ae1
	if ae1 != 0 {
		goto lA
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
lA:
	ae2 = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < ae2 {
		goto lB
	}
	ae3 = ae2 + -1
	*(*int32)(unsafe.Add(a, uint32(kW))) = ae3
	if ae3 != 0 {
		goto lB
	}
	m.Env.X_Py_Dealloc(m, kW)
	a = m.M
lB:
	a0M = m.G1
	a0N = *(*int32)(unsafe.Add(a, uint32(a0M)+uint32(_consts[27])))
	ih = Fn4925(m, a0N)
	a = m.M
	if ih == 0 {
		aH = 473
		goto p
	}
	a0O = m.G1
	ae4 = *(*int32)(unsafe.Add(a, uint32(a0O)+uint32(_consts[394])))
	a0P = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	ae5 = *(*int32)(unsafe.Add(a, uint32(a0P)+72))
	if ae5 == 0 {
		goto uq
	}
	a0Q = m.T0[ae5].(func(*base.Module, int32, int32) int32)(m, ih, ae4)
	a = m.M
	ii = a0Q
ur:
	if ii != 0 {
		goto us
	}
	aI = ih
	aJ = 473
	aK = 0
	goto o
uq:
	a0R = m.Env.PyObject_GetAttr(m, ih, ae4)
	a = m.M
	ii = a0R
	goto ur
us:
	ae6 = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < ae6 {
		goto lC
	}
	ae7 = ae6 + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = ae7
	if ae7 != 0 {
		goto lC
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
lC:
	s5 = m.G1
	ae8 = 0
	a0S = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[350])))
	a0T = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[253])))
	a0U = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[1])))
	a0V = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[395])))
	kX = Fn4932(m, s5+800016, ae8, a0S, ae8, a0T, a0U, a0V)
	a = m.M
	if kX == 0 {
		C4 = 0
		f = e
		g = b
		h = C4
		i = C4
		j = C4
		k = d
		l = c
		n = q
		o = 473
		p = ii
		goto a
	}
	a0W = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kX)
	a = m.M
	a0X = m.Env.PyDict_SetItem(m, q, ii, kX)
	a = m.M
	if !(0 <= a0X) {
		C5 = 0
		aa = kX
		ab = C5
		ac = C5
		ad = C5
		ae = d
		af = c
		ag = q
		ah = 425
		ai = ii
		goto f
	}
	ae9 = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < ae9 {
		goto lD
	}
	afa = ae9 + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = afa
	if afa != 0 {
		goto lD
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
lD:
	afb = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < afb {
		goto lE
	}
	afc = afb + -1
	*(*int32)(unsafe.Add(a, uint32(kX))) = afc
	if afc != 0 {
		goto lE
	}
	m.Env.X_Py_Dealloc(m, kX)
	a = m.M
lE:
	a0Y = m.G1
	a0Z = *(*int32)(unsafe.Add(a, uint32(a0Y)+uint32(_consts[27])))
	ij = Fn4925(m, a0Z)
	a = m.M
	if ij == 0 {
		aH = 474
		goto p
	}
	a00 = m.G1
	afd = *(*int32)(unsafe.Add(a, uint32(a00)+uint32(_consts[396])))
	a01 = *(*int32)(unsafe.Add(a, uint32(ij)+4))
	afe = *(*int32)(unsafe.Add(a, uint32(a01)+72))
	if afe == 0 {
		goto ut
	}
	a02 = m.T0[afe].(func(*base.Module, int32, int32) int32)(m, ij, afd)
	a = m.M
	ik = a02
uu:
	if ik != 0 {
		goto uv
	}
	aI = ij
	aJ = 474
	aK = 0
	goto o
ut:
	a03 = m.Env.PyObject_GetAttr(m, ij, afd)
	a = m.M
	ik = a03
	goto uu
uv:
	aff = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < aff {
		goto lF
	}
	afg = aff + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = afg
	if afg != 0 {
		goto lF
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
lF:
	s6 = m.G1
	afh = 0
	a04 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[350])))
	a05 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[253])))
	a06 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[1])))
	a07 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[397])))
	kY = Fn4932(m, s6+800032, afh, a04, afh, a05, a06, a07)
	a = m.M
	if kY == 0 {
		C6 = 0
		f = e
		g = b
		h = C6
		i = C6
		j = C6
		k = d
		l = c
		n = q
		o = 474
		p = ik
		goto a
	}
	a08 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kY)
	a = m.M
	a09 = m.Env.PyDict_SetItem(m, q, ik, kY)
	a = m.M
	if !(0 <= a09) {
		C7 = 0
		aa = kY
		ab = C7
		ac = C7
		ad = C7
		ae = d
		af = c
		ag = q
		ah = 425
		ai = ik
		goto f
	}
	afi = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < afi {
		goto lG
	}
	afj = afi + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = afj
	if afj != 0 {
		goto lG
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
lG:
	afk = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < afk {
		goto lH
	}
	afl = afk + -1
	*(*int32)(unsafe.Add(a, uint32(kY))) = afl
	if afl != 0 {
		goto lH
	}
	m.Env.X_Py_Dealloc(m, kY)
	a = m.M
lH:
	a1a = m.G1
	a1b = *(*int32)(unsafe.Add(a, uint32(a1a)+uint32(_consts[27])))
	il = Fn4925(m, a1b)
	a = m.M
	if il == 0 {
		aH = 475
		goto p
	}
	a1c = m.G1
	afm = *(*int32)(unsafe.Add(a, uint32(a1c)+uint32(_consts[398])))
	a1d = *(*int32)(unsafe.Add(a, uint32(il)+4))
	afn = *(*int32)(unsafe.Add(a, uint32(a1d)+72))
	if afn == 0 {
		goto uw
	}
	a1e = m.T0[afn].(func(*base.Module, int32, int32) int32)(m, il, afm)
	a = m.M
	im = a1e
ux:
	if im != 0 {
		goto uy
	}
	aI = il
	aJ = 475
	aK = 0
	goto o
uw:
	a1f = m.Env.PyObject_GetAttr(m, il, afm)
	a = m.M
	im = a1f
	goto ux
uy:
	afo = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < afo {
		goto lI
	}
	afp = afo + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = afp
	if afp != 0 {
		goto lI
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
lI:
	s7 = m.G1
	afq = 0
	a1g = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[350])))
	a1h = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[253])))
	a1i = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[1])))
	a1j = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[399])))
	kZ = Fn4932(m, s7+800048, afq, a1g, afq, a1h, a1i, a1j)
	a = m.M
	if kZ == 0 {
		C8 = 0
		f = e
		g = b
		h = C8
		i = C8
		j = C8
		k = d
		l = c
		n = q
		o = 475
		p = im
		goto a
	}
	a1k = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kZ)
	a = m.M
	a1l = m.Env.PyDict_SetItem(m, q, im, kZ)
	a = m.M
	if !(0 <= a1l) {
		C9 = 0
		aa = kZ
		ab = C9
		ac = C9
		ad = C9
		ae = d
		af = c
		ag = q
		ah = 425
		ai = im
		goto f
	}
	afr = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < afr {
		goto lJ
	}
	afs = afr + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = afs
	if afs != 0 {
		goto lJ
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
lJ:
	aft = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < aft {
		goto lK
	}
	afu = aft + -1
	*(*int32)(unsafe.Add(a, uint32(kZ))) = afu
	if afu != 0 {
		goto lK
	}
	m.Env.X_Py_Dealloc(m, kZ)
	a = m.M
lK:
	a1m = m.G1
	a1n = *(*int32)(unsafe.Add(a, uint32(a1m)+uint32(_consts[27])))
	in = Fn4925(m, a1n)
	a = m.M
	if in == 0 {
		aH = 476
		goto p
	}
	a1o = m.G1
	afv = *(*int32)(unsafe.Add(a, uint32(a1o)+uint32(_consts[400])))
	a1p = *(*int32)(unsafe.Add(a, uint32(in)+4))
	afw = *(*int32)(unsafe.Add(a, uint32(a1p)+72))
	if afw == 0 {
		goto uz
	}
	a1q = m.T0[afw].(func(*base.Module, int32, int32) int32)(m, in, afv)
	a = m.M
	io = a1q
uA:
	if io != 0 {
		goto uB
	}
	aI = in
	aJ = 476
	aK = 0
	goto o
uz:
	a1r = m.Env.PyObject_GetAttr(m, in, afv)
	a = m.M
	io = a1r
	goto uA
uB:
	afx = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < afx {
		goto lL
	}
	afy = afx + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = afy
	if afy != 0 {
		goto lL
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
lL:
	s8 = m.G1
	afz = 0
	a1s = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[350])))
	a1t = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[253])))
	a1u = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[1])))
	a1v = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[401])))
	k0 = Fn4932(m, s8+800064, afz, a1s, afz, a1t, a1u, a1v)
	a = m.M
	if k0 == 0 {
		Da = 0
		f = e
		g = b
		h = Da
		i = Da
		j = Da
		k = d
		l = c
		n = q
		o = 476
		p = io
		goto a
	}
	a1w = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k0)
	a = m.M
	a1x = m.Env.PyDict_SetItem(m, q, io, k0)
	a = m.M
	if !(0 <= a1x) {
		Db = 0
		aa = k0
		ab = Db
		ac = Db
		ad = Db
		ae = d
		af = c
		ag = q
		ah = 425
		ai = io
		goto f
	}
	afA = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < afA {
		goto lM
	}
	afB = afA + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = afB
	if afB != 0 {
		goto lM
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
lM:
	afC = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < afC {
		goto lN
	}
	afD = afC + -1
	*(*int32)(unsafe.Add(a, uint32(k0))) = afD
	if afD != 0 {
		goto lN
	}
	m.Env.X_Py_Dealloc(m, k0)
	a = m.M
lN:
	a1y = m.G1
	a1z = *(*int32)(unsafe.Add(a, uint32(a1y)+uint32(_consts[27])))
	ip = Fn4925(m, a1z)
	a = m.M
	if ip == 0 {
		aH = 477
		goto p
	}
	a1A = m.G1
	afE = *(*int32)(unsafe.Add(a, uint32(a1A)+uint32(_consts[402])))
	a1B = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	afF = *(*int32)(unsafe.Add(a, uint32(a1B)+72))
	if afF == 0 {
		goto uC
	}
	a1C = m.T0[afF].(func(*base.Module, int32, int32) int32)(m, ip, afE)
	a = m.M
	iq = a1C
uD:
	if iq != 0 {
		goto uE
	}
	aI = ip
	aJ = 477
	aK = 0
	goto o
uC:
	a1D = m.Env.PyObject_GetAttr(m, ip, afE)
	a = m.M
	iq = a1D
	goto uD
uE:
	afG = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < afG {
		goto lO
	}
	afH = afG + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = afH
	if afH != 0 {
		goto lO
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
lO:
	s9 = m.G1
	afI = 0
	a1E = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[350])))
	a1F = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[253])))
	a1G = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[1])))
	a1H = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[403])))
	k1 = Fn4932(m, s9+800080, afI, a1E, afI, a1F, a1G, a1H)
	a = m.M
	if k1 == 0 {
		Dc = 0
		f = e
		g = b
		h = Dc
		i = Dc
		j = Dc
		k = d
		l = c
		n = q
		o = 477
		p = iq
		goto a
	}
	a1I = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k1)
	a = m.M
	a1J = m.Env.PyDict_SetItem(m, q, iq, k1)
	a = m.M
	if !(0 <= a1J) {
		Dd = 0
		aa = k1
		ab = Dd
		ac = Dd
		ad = Dd
		ae = d
		af = c
		ag = q
		ah = 425
		ai = iq
		goto f
	}
	afJ = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < afJ {
		goto lP
	}
	afK = afJ + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = afK
	if afK != 0 {
		goto lP
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
lP:
	afL = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < afL {
		goto lQ
	}
	afM = afL + -1
	*(*int32)(unsafe.Add(a, uint32(k1))) = afM
	if afM != 0 {
		goto lQ
	}
	m.Env.X_Py_Dealloc(m, k1)
	a = m.M
lQ:
	a1K = m.G1
	a1L = *(*int32)(unsafe.Add(a, uint32(a1K)+uint32(_consts[28])))
	ir = Fn4925(m, a1L)
	a = m.M
	if ir == 0 {
		aH = 478
		goto p
	}
	a1M = m.G1
	afN = *(*int32)(unsafe.Add(a, uint32(a1M)+uint32(_consts[243])))
	a1N = *(*int32)(unsafe.Add(a, uint32(ir)+4))
	afO = *(*int32)(unsafe.Add(a, uint32(a1N)+72))
	if afO == 0 {
		goto uF
	}
	a1O = m.T0[afO].(func(*base.Module, int32, int32) int32)(m, ir, afN)
	a = m.M
	is = a1O
uG:
	if is != 0 {
		goto uH
	}
	aI = ir
	aJ = 478
	aK = 0
	goto o
uF:
	a1P = m.Env.PyObject_GetAttr(m, ir, afN)
	a = m.M
	is = a1P
	goto uG
uH:
	afP = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < afP {
		goto lR
	}
	afQ = afP + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = afQ
	if afQ != 0 {
		goto lR
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
lR:
	ta = m.G1
	afR = 0
	a1Q = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[350])))
	a1R = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[253])))
	a1S = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[1])))
	a1T = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[404])))
	k2 = Fn4932(m, ta+800096, afR, a1Q, afR, a1R, a1S, a1T)
	a = m.M
	if k2 == 0 {
		De = 0
		f = e
		g = b
		h = De
		i = De
		j = De
		k = d
		l = c
		n = q
		o = 478
		p = is
		goto a
	}
	a1U = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k2)
	a = m.M
	a1V = m.Env.PyDict_SetItem(m, q, is, k2)
	a = m.M
	if !(0 <= a1V) {
		Df = 0
		aa = k2
		ab = Df
		ac = Df
		ad = Df
		ae = d
		af = c
		ag = q
		ah = 425
		ai = is
		goto f
	}
	afS = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < afS {
		goto lS
	}
	afT = afS + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = afT
	if afT != 0 {
		goto lS
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
lS:
	afU = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < afU {
		goto lT
	}
	afV = afU + -1
	*(*int32)(unsafe.Add(a, uint32(k2))) = afV
	if afV != 0 {
		goto lT
	}
	m.Env.X_Py_Dealloc(m, k2)
	a = m.M
lT:
	a1W = m.G1
	a1X = *(*int32)(unsafe.Add(a, uint32(a1W)+uint32(_consts[78])))
	k3 = Fn4925(m, a1X)
	a = m.M
	if k3 == 0 {
		aH = 479
		goto p
	}
	Dg = 0
	tb = m.G1
	a1Y = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[350])))
	a1Z = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[253])))
	a10 = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[1])))
	a11 = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[405])))
	k4 = Fn4932(m, tb+800112, Dg, a1Y, Dg, a1Z, a10, a11)
	a = m.M
	if k4 == 0 {
		aI = k3
		aJ = 479
		aK = Dg
		goto o
	}
	a12 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k4)
	a = m.M
	a13 = m.Env.PyDict_SetItem(m, q, k3, k4)
	a = m.M
	if !(0 <= a13) {
		Dh = 0
		aa = k3
		ab = Dh
		ac = Dh
		ad = Dh
		ae = d
		af = c
		ag = q
		ah = 425
		ai = k4
		goto f
	}
	afW = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < afW {
		goto lU
	}
	afX = afW + -1
	*(*int32)(unsafe.Add(a, uint32(k3))) = afX
	if afX != 0 {
		goto lU
	}
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
lU:
	afY = *(*int32)(unsafe.Add(a, uint32(k4)))
	if 1073741823 < afY {
		goto lV
	}
	afZ = afY + -1
	*(*int32)(unsafe.Add(a, uint32(k4))) = afZ
	if afZ != 0 {
		goto lV
	}
	m.Env.X_Py_Dealloc(m, k4)
	a = m.M
lV:
	a14 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a15 = m.G9
	a16 = m.G1
	af0 = *(*int32)(unsafe.Add(a, uint32(a16)+uint32(_consts[317])))
	if a14 != a15 {
		goto uI
	}
	a17 = m.Env.PyDict_SetItem(m, c, af0, q)
	a = m.M
	af1 = a17
uJ:
	if 0 <= af1 {
		goto uK
	}
	aH = 424
	goto p
uI:
	a18 = m.Env.PyObject_SetItem(m, c, af0, q)
	a = m.M
	af1 = a18
	goto uJ
uK:
	af2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af2 {
		goto lW
	}
	af3 = af2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af3
	if af3 != 0 {
		goto lW
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
lW:
	x = m.Env.X_PyDict_NewPresized(m, int32(27))
	a = m.M
	if x == 0 {
		aZ = d
		a0 = c
		a1 = 483
		goto r
	}
	tc = m.G1
	af4 = 0
	a19 = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[350])))
	a2a = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[253])))
	a2b = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[1])))
	a2c = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[406])))
	k5 = Fn4932(m, tc+800128, af4, a19, af4, a2a, a2b, a2c)
	a = m.M
	if k5 == 0 {
		au = 483
		goto j
	}
	a2d = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k5)
	a = m.M
	a2e = m.G29
	a2f = m.Env.PyDict_SetItem(m, x, a2e, k5)
	a = m.M
	if !(0 <= a2f) {
		Di = 0
		f = e
		g = b
		h = Di
		i = Di
		j = Di
		k = d
		l = c
		n = x
		o = 483
		p = k5
		goto a
	}
	af5 = *(*int32)(unsafe.Add(a, uint32(k5)))
	if 1073741823 < af5 {
		goto lX
	}
	af6 = af5 + -1
	*(*int32)(unsafe.Add(a, uint32(k5))) = af6
	if af6 != 0 {
		goto lX
	}
	m.Env.X_Py_Dealloc(m, k5)
	a = m.M
lX:
	td = m.G1
	af7 = 0
	a2g = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[350])))
	a2h = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[253])))
	a2i = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[1])))
	a2j = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[407])))
	k6 = Fn4932(m, td+800144, af7, a2g, af7, a2h, a2i, a2j)
	a = m.M
	if k6 == 0 {
		au = 484
		goto j
	}
	a2k = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k6)
	a = m.M
	a2l = m.G28
	a2m = m.Env.PyDict_SetItem(m, x, a2l, k6)
	a = m.M
	if !(0 <= a2m) {
		Dj = 0
		f = e
		g = b
		h = Dj
		i = Dj
		j = Dj
		k = d
		l = c
		n = x
		o = 483
		p = k6
		goto a
	}
	af8 = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < af8 {
		goto lY
	}
	af9 = af8 + -1
	*(*int32)(unsafe.Add(a, uint32(k6))) = af9
	if af9 != 0 {
		goto lY
	}
	m.Env.X_Py_Dealloc(m, k6)
	a = m.M
lY:
	te = m.G1
	aga = 0
	a2n = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[350])))
	a2o = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[253])))
	a2p = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[1])))
	a2q = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[408])))
	k7 = Fn4932(m, te+800160, aga, a2n, aga, a2o, a2p, a2q)
	a = m.M
	if k7 == 0 {
		au = 485
		goto j
	}
	a2r = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k7)
	a = m.M
	a2s = m.G9
	a2t = m.Env.PyDict_SetItem(m, x, a2s, k7)
	a = m.M
	if !(0 <= a2t) {
		Dk = 0
		f = e
		g = b
		h = Dk
		i = Dk
		j = Dk
		k = d
		l = c
		n = x
		o = 483
		p = k7
		goto a
	}
	agb = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < agb {
		goto lZ
	}
	agc = agb + -1
	*(*int32)(unsafe.Add(a, uint32(k7))) = agc
	if agc != 0 {
		goto lZ
	}
	m.Env.X_Py_Dealloc(m, k7)
	a = m.M
lZ:
	tf = m.G1
	agd = 0
	a2u = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[350])))
	a2v = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[253])))
	a2w = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[1])))
	a2x = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[409])))
	k8 = Fn4932(m, tf+800176, agd, a2u, agd, a2v, a2w, a2x)
	a = m.M
	if k8 == 0 {
		au = 486
		goto j
	}
	a2y = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k8)
	a = m.M
	a2z = m.G53
	a2A = m.Env.PyDict_SetItem(m, x, a2z, k8)
	a = m.M
	if !(0 <= a2A) {
		Dl = 0
		f = e
		g = b
		h = Dl
		i = Dl
		j = Dl
		k = d
		l = c
		n = x
		o = 483
		p = k8
		goto a
	}
	age = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < age {
		goto l0
	}
	agf = age + -1
	*(*int32)(unsafe.Add(a, uint32(k8))) = agf
	if agf != 0 {
		goto l0
	}
	m.Env.X_Py_Dealloc(m, k8)
	a = m.M
l0:
	tg = m.G1
	agg = 0
	a2B = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[350])))
	a2C = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[253])))
	a2D = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[1])))
	a2E = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[410])))
	k9 = Fn4932(m, tg+800192, agg, a2B, agg, a2C, a2D, a2E)
	a = m.M
	if k9 == 0 {
		au = 487
		goto j
	}
	a2F = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k9)
	a = m.M
	a2G = m.G40
	a2H = m.Env.PyDict_SetItem(m, x, a2G, k9)
	a = m.M
	if !(0 <= a2H) {
		Dm = 0
		f = e
		g = b
		h = Dm
		i = Dm
		j = Dm
		k = d
		l = c
		n = x
		o = 483
		p = k9
		goto a
	}
	agh = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < agh {
		goto l1
	}
	agi = agh + -1
	*(*int32)(unsafe.Add(a, uint32(k9))) = agi
	if agi != 0 {
		goto l1
	}
	m.Env.X_Py_Dealloc(m, k9)
	a = m.M
l1:
	th = m.G1
	agj = 0
	a2I = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[350])))
	a2J = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[253])))
	a2K = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[1])))
	a2L = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[411])))
	la = Fn4932(m, th+800208, agj, a2I, agj, a2J, a2K, a2L)
	a = m.M
	if la == 0 {
		au = 488
		goto j
	}
	a2M = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, la)
	a = m.M
	a2N = m.G8
	a2O = m.Env.PyDict_SetItem(m, x, a2N, la)
	a = m.M
	if !(0 <= a2O) {
		Dn = 0
		f = e
		g = b
		h = Dn
		i = Dn
		j = Dn
		k = d
		l = c
		n = x
		o = 483
		p = la
		goto a
	}
	agk = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < agk {
		goto l2
	}
	agl = agk + -1
	*(*int32)(unsafe.Add(a, uint32(la))) = agl
	if agl != 0 {
		goto l2
	}
	m.Env.X_Py_Dealloc(m, la)
	a = m.M
l2:
	a2P = m.G1
	a2Q = *(*int32)(unsafe.Add(a, uint32(a2P)+uint32(_consts[22])))
	it = Fn4925(m, a2Q)
	a = m.M
	if it == 0 {
		au = 489
		goto j
	}
	a2R = m.G1
	agm = *(*int32)(unsafe.Add(a, uint32(a2R)+uint32(_consts[356])))
	a2S = *(*int32)(unsafe.Add(a, uint32(it)+4))
	agn = *(*int32)(unsafe.Add(a, uint32(a2S)+72))
	if agn == 0 {
		goto uL
	}
	a2T = m.T0[agn].(func(*base.Module, int32, int32) int32)(m, it, agm)
	a = m.M
	d7 = a2T
uM:
	if d7 != 0 {
		goto uN
	}
	Do = 0
	f = e
	g = b
	h = Do
	i = Do
	j = Do
	k = d
	l = c
	n = x
	o = 489
	p = it
	goto a
uL:
	a2U = m.Env.PyObject_GetAttr(m, it, agm)
	a = m.M
	d7 = a2U
	goto uM
uN:
	ago = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < ago {
		goto l3
	}
	agp = ago + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = agp
	if agp != 0 {
		goto l3
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
l3:
	a2V = m.G1
	agq = *(*int32)(unsafe.Add(a, uint32(a2V)+uint32(_consts[362])))
	a2W = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	agr = *(*int32)(unsafe.Add(a, uint32(a2W)+72))
	if agr == 0 {
		goto uO
	}
	a2X = m.T0[agr].(func(*base.Module, int32, int32) int32)(m, d7, agq)
	a = m.M
	iu = a2X
uP:
	if iu != 0 {
		goto uQ
	}
	mJ = d7
	mK = 489
	mL = 0
	goto I
uO:
	a2Y = m.Env.PyObject_GetAttr(m, d7, agq)
	a = m.M
	iu = a2Y
	goto uP
uQ:
	ags = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < ags {
		goto l4
	}
	agt = ags + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = agt
	if agt != 0 {
		goto l4
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
l4:
	ti = m.G1
	agu = 0
	a2Z = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[350])))
	a20 = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[253])))
	a21 = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[1])))
	a22 = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[412])))
	lb = Fn4932(m, ti+800224, agu, a2Z, agu, a20, a21, a22)
	a = m.M
	if lb == 0 {
		Dp = 0
		f = e
		g = b
		h = Dp
		i = Dp
		j = Dp
		k = d
		l = c
		n = x
		o = 489
		p = iu
		goto a
	}
	a23 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lb)
	a = m.M
	a24 = m.Env.PyDict_SetItem(m, x, iu, lb)
	a = m.M
	if !(0 <= a24) {
		Dq = 0
		aa = lb
		ab = Dq
		ac = Dq
		ad = Dq
		ae = d
		af = c
		ag = x
		ah = 483
		ai = iu
		goto f
	}
	agv = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < agv {
		goto l5
	}
	agw = agv + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = agw
	if agw != 0 {
		goto l5
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
l5:
	agx = *(*int32)(unsafe.Add(a, uint32(lb)))
	if 1073741823 < agx {
		goto l6
	}
	agy = agx + -1
	*(*int32)(unsafe.Add(a, uint32(lb))) = agy
	if agy != 0 {
		goto l6
	}
	m.Env.X_Py_Dealloc(m, lb)
	a = m.M
l6:
	a25 = m.G1
	a26 = *(*int32)(unsafe.Add(a, uint32(a25)+uint32(_consts[22])))
	iv = Fn4925(m, a26)
	a = m.M
	if iv == 0 {
		au = 490
		goto j
	}
	a27 = m.G1
	agz = *(*int32)(unsafe.Add(a, uint32(a27)+uint32(_consts[356])))
	a28 = *(*int32)(unsafe.Add(a, uint32(iv)+4))
	agA = *(*int32)(unsafe.Add(a, uint32(a28)+72))
	if agA == 0 {
		goto uR
	}
	a29 = m.T0[agA].(func(*base.Module, int32, int32) int32)(m, iv, agz)
	a = m.M
	d8 = a29
uS:
	if d8 != 0 {
		goto uT
	}
	agH = iv
	agI = 0
uU:
	mJ = agH
	mK = 490
	mL = agI
	goto I
uR:
	a3a = m.Env.PyObject_GetAttr(m, iv, agz)
	a = m.M
	d8 = a3a
	goto uS
uV:
	a3j = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lc)
	a = m.M
	a3k = m.Env.PyDict_SetItem(m, x, iw, lc)
	a = m.M
	if 0 <= a3k {
		goto uW
	}
	Dt = 0
	aa = iw
	ab = Dt
	ac = Dt
	ad = Dt
	ae = d
	af = c
	ag = x
	ah = 483
	ai = lc
	goto f
uT:
	agB = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < agB {
		goto l7
	}
	agC = agB + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = agC
	if agC != 0 {
		goto l7
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
l7:
	a3b = m.G1
	agD = *(*int32)(unsafe.Add(a, uint32(a3b)+uint32(_consts[357])))
	a3c = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	agE = *(*int32)(unsafe.Add(a, uint32(a3c)+72))
	if agE == 0 {
		goto uX
	}
	a3d = m.T0[agE].(func(*base.Module, int32, int32) int32)(m, d8, agD)
	a = m.M
	iw = a3d
uY:
	if iw != 0 {
		goto uZ
	}
	Dr = 0
	f = e
	g = b
	h = Dr
	i = Dr
	j = Dr
	k = d
	l = c
	n = x
	o = 490
	p = d8
	goto a
uX:
	a3e = m.Env.PyObject_GetAttr(m, d8, agD)
	a = m.M
	iw = a3e
	goto uY
uZ:
	agF = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < agF {
		goto l8
	}
	agG = agF + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = agG
	if agG != 0 {
		goto l8
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
l8:
	Ds = 0
	tj = m.G1
	a3f = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[350])))
	a3g = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[253])))
	a3h = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[1])))
	a3i = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[413])))
	lc = Fn4932(m, tj+800240, Ds, a3f, Ds, a3g, a3h, a3i)
	a = m.M
	if lc != 0 {
		goto uV
	}
	agH = iw
	agI = Ds
	goto uU
uW:
	agJ = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < agJ {
		goto l9
	}
	agK = agJ + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = agK
	if agK != 0 {
		goto l9
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
l9:
	agL = *(*int32)(unsafe.Add(a, uint32(lc)))
	if 1073741823 < agL {
		goto ma
	}
	agM = agL + -1
	*(*int32)(unsafe.Add(a, uint32(lc))) = agM
	if agM != 0 {
		goto ma
	}
	m.Env.X_Py_Dealloc(m, lc)
	a = m.M
ma:
	a3l = m.G1
	a3m = *(*int32)(unsafe.Add(a, uint32(a3l)+uint32(_consts[22])))
	ix = Fn4925(m, a3m)
	a = m.M
	if ix == 0 {
		au = 491
		goto j
	}
	a3n = m.G1
	agN = *(*int32)(unsafe.Add(a, uint32(a3n)+uint32(_consts[356])))
	a3o = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	agO = *(*int32)(unsafe.Add(a, uint32(a3o)+72))
	if agO == 0 {
		goto u0
	}
	a3p = m.T0[agO].(func(*base.Module, int32, int32) int32)(m, ix, agN)
	a = m.M
	d9 = a3p
u1:
	if d9 != 0 {
		goto u2
	}
	Du = 0
	f = e
	g = b
	h = Du
	i = Du
	j = Du
	k = d
	l = c
	n = x
	o = 491
	p = ix
	goto a
u0:
	a3q = m.Env.PyObject_GetAttr(m, ix, agN)
	a = m.M
	d9 = a3q
	goto u1
u2:
	agP = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < agP {
		goto mb
	}
	agQ = agP + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = agQ
	if agQ != 0 {
		goto mb
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
mb:
	a3r = m.G1
	agR = *(*int32)(unsafe.Add(a, uint32(a3r)+uint32(_consts[360])))
	a3s = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	agS = *(*int32)(unsafe.Add(a, uint32(a3s)+72))
	if agS == 0 {
		goto u3
	}
	a3t = m.T0[agS].(func(*base.Module, int32, int32) int32)(m, d9, agR)
	a = m.M
	iy = a3t
u4:
	if iy != 0 {
		goto u5
	}
	mJ = d9
	mK = 491
	mL = 0
	goto I
u3:
	a3u = m.Env.PyObject_GetAttr(m, d9, agR)
	a = m.M
	iy = a3u
	goto u4
u5:
	agT = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < agT {
		goto mc
	}
	agU = agT + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = agU
	if agU != 0 {
		goto mc
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
mc:
	tk = m.G1
	agV = 0
	a3v = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[350])))
	a3w = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[253])))
	a3x = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[1])))
	a3y = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[414])))
	ld = Fn4932(m, tk+800256, agV, a3v, agV, a3w, a3x, a3y)
	a = m.M
	if ld == 0 {
		Dv = 0
		f = e
		g = b
		h = Dv
		i = Dv
		j = Dv
		k = d
		l = c
		n = x
		o = 491
		p = iy
		goto a
	}
	a3z = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ld)
	a = m.M
	a3A = m.Env.PyDict_SetItem(m, x, iy, ld)
	a = m.M
	if !(0 <= a3A) {
		Dw = 0
		aa = ld
		ab = Dw
		ac = Dw
		ad = Dw
		ae = d
		af = c
		ag = x
		ah = 483
		ai = iy
		goto f
	}
	agW = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < agW {
		goto md
	}
	agX = agW + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = agX
	if agX != 0 {
		goto md
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
md:
	agY = *(*int32)(unsafe.Add(a, uint32(ld)))
	if 1073741823 < agY {
		goto me
	}
	agZ = agY + -1
	*(*int32)(unsafe.Add(a, uint32(ld))) = agZ
	if agZ != 0 {
		goto me
	}
	m.Env.X_Py_Dealloc(m, ld)
	a = m.M
me:
	a3B = m.G1
	a3C = *(*int32)(unsafe.Add(a, uint32(a3B)+uint32(_consts[22])))
	iz = Fn4925(m, a3C)
	a = m.M
	if iz == 0 {
		au = 492
		goto j
	}
	a3D = m.G1
	ag0 = *(*int32)(unsafe.Add(a, uint32(a3D)+uint32(_consts[366])))
	a3E = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	ag1 = *(*int32)(unsafe.Add(a, uint32(a3E)+72))
	if ag1 == 0 {
		goto u6
	}
	a3F = m.T0[ag1].(func(*base.Module, int32, int32) int32)(m, iz, ag0)
	a = m.M
	iA = a3F
u7:
	if iA != 0 {
		goto u8
	}
	mJ = iz
	mK = 492
	mL = 0
	goto I
u6:
	a3G = m.Env.PyObject_GetAttr(m, iz, ag0)
	a = m.M
	iA = a3G
	goto u7
u8:
	ag2 = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < ag2 {
		goto mf
	}
	ag3 = ag2 + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = ag3
	if ag3 != 0 {
		goto mf
	}
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
mf:
	tl = m.G1
	ag4 = 0
	a3H = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[350])))
	a3I = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[253])))
	a3J = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[1])))
	a3K = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[415])))
	le = Fn4932(m, tl+800272, ag4, a3H, ag4, a3I, a3J, a3K)
	a = m.M
	if le == 0 {
		Dx = 0
		f = e
		g = b
		h = Dx
		i = Dx
		j = Dx
		k = d
		l = c
		n = x
		o = 492
		p = iA
		goto a
	}
	a3L = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, le)
	a = m.M
	a3M = m.Env.PyDict_SetItem(m, x, iA, le)
	a = m.M
	if !(0 <= a3M) {
		Dy = 0
		aa = le
		ab = Dy
		ac = Dy
		ad = Dy
		ae = d
		af = c
		ag = x
		ah = 483
		ai = iA
		goto f
	}
	ag5 = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < ag5 {
		goto mg
	}
	ag6 = ag5 + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = ag6
	if ag6 != 0 {
		goto mg
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
mg:
	ag7 = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < ag7 {
		goto mh
	}
	ag8 = ag7 + -1
	*(*int32)(unsafe.Add(a, uint32(le))) = ag8
	if ag8 != 0 {
		goto mh
	}
	m.Env.X_Py_Dealloc(m, le)
	a = m.M
mh:
	a3N = m.G1
	a3O = *(*int32)(unsafe.Add(a, uint32(a3N)+uint32(_consts[22])))
	iB = Fn4925(m, a3O)
	a = m.M
	if iB == 0 {
		au = 493
		goto j
	}
	a3P = m.G1
	ag9 = *(*int32)(unsafe.Add(a, uint32(a3P)+uint32(_consts[356])))
	a3Q = *(*int32)(unsafe.Add(a, uint32(iB)+4))
	aha = *(*int32)(unsafe.Add(a, uint32(a3Q)+72))
	if aha == 0 {
		goto u9
	}
	a3R = m.T0[aha].(func(*base.Module, int32, int32) int32)(m, iB, ag9)
	a = m.M
	ea = a3R
va:
	if ea != 0 {
		goto vb
	}
	mJ = iB
	mK = 493
	mL = 0
	goto I
u9:
	a3S = m.Env.PyObject_GetAttr(m, iB, ag9)
	a = m.M
	ea = a3S
	goto va
vb:
	ahb = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < ahb {
		goto mi
	}
	ahc = ahb + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = ahc
	if ahc != 0 {
		goto mi
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
mi:
	a3T = m.G1
	ahd = *(*int32)(unsafe.Add(a, uint32(a3T)+uint32(_consts[35])))
	a3U = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	ahe = *(*int32)(unsafe.Add(a, uint32(a3U)+72))
	if ahe == 0 {
		goto vc
	}
	a3V = m.T0[ahe].(func(*base.Module, int32, int32) int32)(m, ea, ahd)
	a = m.M
	iC = a3V
vd:
	if iC != 0 {
		goto ve
	}
	Dz = 0
	f = e
	g = b
	h = Dz
	i = Dz
	j = Dz
	k = d
	l = c
	n = x
	o = 493
	p = ea
	goto a
vc:
	a3W = m.Env.PyObject_GetAttr(m, ea, ahd)
	a = m.M
	iC = a3W
	goto vd
ve:
	ahf = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < ahf {
		goto mj
	}
	ahg = ahf + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = ahg
	if ahg != 0 {
		goto mj
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
mj:
	DA = 0
	tm = m.G1
	a3X = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[350])))
	a3Y = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[253])))
	a3Z = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[1])))
	a30 = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[416])))
	lf = Fn4932(m, tm+800288, DA, a3X, DA, a3Y, a3Z, a30)
	a = m.M
	if lf == 0 {
		mJ = iC
		mK = 493
		mL = DA
		goto I
	}
	a31 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lf)
	a = m.M
	a32 = m.Env.PyDict_SetItem(m, x, iC, lf)
	a = m.M
	if !(0 <= a32) {
		DB = 0
		aa = iC
		ab = DB
		ac = DB
		ad = DB
		ae = d
		af = c
		ag = x
		ah = 483
		ai = lf
		goto f
	}
	ahh = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < ahh {
		goto mk
	}
	ahi = ahh + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = ahi
	if ahi != 0 {
		goto mk
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
mk:
	ahj = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < ahj {
		goto ml
	}
	ahk = ahj + -1
	*(*int32)(unsafe.Add(a, uint32(lf))) = ahk
	if ahk != 0 {
		goto ml
	}
	m.Env.X_Py_Dealloc(m, lf)
	a = m.M
ml:
	a33 = m.G1
	a34 = *(*int32)(unsafe.Add(a, uint32(a33)+uint32(_consts[22])))
	iD = Fn4925(m, a34)
	a = m.M
	if iD == 0 {
		au = 496
		goto j
	}
	a35 = m.G1
	ahl = *(*int32)(unsafe.Add(a, uint32(a35)+uint32(_consts[356])))
	a36 = *(*int32)(unsafe.Add(a, uint32(iD)+4))
	ahm = *(*int32)(unsafe.Add(a, uint32(a36)+72))
	if ahm == 0 {
		goto vf
	}
	a37 = m.T0[ahm].(func(*base.Module, int32, int32) int32)(m, iD, ahl)
	a = m.M
	eb = a37
vg:
	if eb != 0 {
		goto vh
	}
	DC = 0
	f = e
	g = b
	h = DC
	i = DC
	j = DC
	k = d
	l = c
	n = x
	o = 496
	p = iD
	goto a
vf:
	a38 = m.Env.PyObject_GetAttr(m, iD, ahl)
	a = m.M
	eb = a38
	goto vg
vh:
	ahn = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < ahn {
		goto mm
	}
	aho = ahn + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = aho
	if aho != 0 {
		goto mm
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
mm:
	a39 = m.G1
	ahp = *(*int32)(unsafe.Add(a, uint32(a39)+uint32(_consts[371])))
	a4a = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	ahq = *(*int32)(unsafe.Add(a, uint32(a4a)+72))
	if ahq == 0 {
		goto vi
	}
	a4b = m.T0[ahq].(func(*base.Module, int32, int32) int32)(m, eb, ahp)
	a = m.M
	iE = a4b
vj:
	if iE != 0 {
		goto vk
	}
	mJ = eb
	mK = 496
	mL = 0
	goto I
vi:
	a4c = m.Env.PyObject_GetAttr(m, eb, ahp)
	a = m.M
	iE = a4c
	goto vj
vk:
	ahr = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < ahr {
		goto mn
	}
	ahs = ahr + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = ahs
	if ahs != 0 {
		goto mn
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
mn:
	tn = m.G1
	aht = 0
	a4d = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[350])))
	a4e = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[253])))
	a4f = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[1])))
	a4g = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[417])))
	lg = Fn4932(m, tn+800304, aht, a4d, aht, a4e, a4f, a4g)
	a = m.M
	if lg == 0 {
		DD = 0
		f = e
		g = b
		h = DD
		i = DD
		j = DD
		k = d
		l = c
		n = x
		o = 496
		p = iE
		goto a
	}
	a4h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lg)
	a = m.M
	a4i = m.Env.PyDict_SetItem(m, x, iE, lg)
	a = m.M
	if !(0 <= a4i) {
		DE = 0
		aa = lg
		ab = DE
		ac = DE
		ad = DE
		ae = d
		af = c
		ag = x
		ah = 483
		ai = iE
		goto f
	}
	ahu = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < ahu {
		goto mo
	}
	ahv = ahu + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = ahv
	if ahv != 0 {
		goto mo
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
mo:
	ahw = *(*int32)(unsafe.Add(a, uint32(lg)))
	if 1073741823 < ahw {
		goto mp
	}
	ahx = ahw + -1
	*(*int32)(unsafe.Add(a, uint32(lg))) = ahx
	if ahx != 0 {
		goto mp
	}
	m.Env.X_Py_Dealloc(m, lg)
	a = m.M
mp:
	a4j = m.G1
	a4k = *(*int32)(unsafe.Add(a, uint32(a4j)+uint32(_consts[22])))
	iF = Fn4925(m, a4k)
	a = m.M
	if iF == 0 {
		au = 499
		goto j
	}
	a4l = m.G1
	ahy = *(*int32)(unsafe.Add(a, uint32(a4l)+uint32(_consts[373])))
	a4m = *(*int32)(unsafe.Add(a, uint32(iF)+4))
	ahz = *(*int32)(unsafe.Add(a, uint32(a4m)+72))
	if ahz == 0 {
		goto vl
	}
	a4n = m.T0[ahz].(func(*base.Module, int32, int32) int32)(m, iF, ahy)
	a = m.M
	iG = a4n
vm:
	if iG != 0 {
		goto vn
	}
	bn = iF
	bo = 499
	bp = 0
w:
	Gj = bn
	Gk = 0
	Gl = x
	Gm = bo
	Gn = bp
mq:
	Go = 0
	axv = Gj
	axw = Gk
	axx = Go
	axy = Go
	axz = d
	axA = c
	axB = Gl
	axC = Gm
	axD = Go
	axE = Gn
	goto rd
vl:
	a4o = m.Env.PyObject_GetAttr(m, iF, ahy)
	a = m.M
	iG = a4o
	goto vm
vn:
	ahA = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < ahA {
		goto mr
	}
	ahB = ahA + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = ahB
	if ahB != 0 {
		goto mr
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
mr:
	to = m.G1
	ahC = 0
	a4p = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[350])))
	a4q = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[253])))
	a4r = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[1])))
	a4s = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[418])))
	lh = Fn4932(m, to+800320, ahC, a4p, ahC, a4q, a4r, a4s)
	a = m.M
	if lh == 0 {
		DF = 0
		f = e
		g = b
		h = DF
		i = DF
		j = DF
		k = d
		l = c
		n = x
		o = 499
		p = iG
		goto a
	}
	a4t = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lh)
	a = m.M
	a4u = m.Env.PyDict_SetItem(m, x, iG, lh)
	a = m.M
	if !(0 <= a4u) {
		DG = 0
		aa = lh
		ab = DG
		ac = DG
		ad = DG
		ae = d
		af = c
		ag = x
		ah = 483
		ai = iG
		goto f
	}
	ahD = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < ahD {
		goto ms
	}
	ahE = ahD + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = ahE
	if ahE != 0 {
		goto ms
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
ms:
	ahF = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < ahF {
		goto mt
	}
	ahG = ahF + -1
	*(*int32)(unsafe.Add(a, uint32(lh))) = ahG
	if ahG != 0 {
		goto mt
	}
	m.Env.X_Py_Dealloc(m, lh)
	a = m.M
mt:
	a4v = m.G1
	a4w = *(*int32)(unsafe.Add(a, uint32(a4v)+uint32(_consts[22])))
	iH = Fn4925(m, a4w)
	a = m.M
	if iH == 0 {
		au = 500
		goto j
	}
	a4x = m.G1
	ahH = *(*int32)(unsafe.Add(a, uint32(a4x)+uint32(_consts[375])))
	a4y = *(*int32)(unsafe.Add(a, uint32(iH)+4))
	ahI = *(*int32)(unsafe.Add(a, uint32(a4y)+72))
	if ahI == 0 {
		goto vo
	}
	a4z = m.T0[ahI].(func(*base.Module, int32, int32) int32)(m, iH, ahH)
	a = m.M
	iI = a4z
vp:
	if iI != 0 {
		goto vq
	}
	bn = iH
	bo = 500
	bp = 0
	goto w
vo:
	a4A = m.Env.PyObject_GetAttr(m, iH, ahH)
	a = m.M
	iI = a4A
	goto vp
vq:
	ahJ = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < ahJ {
		goto mu
	}
	ahK = ahJ + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = ahK
	if ahK != 0 {
		goto mu
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
mu:
	tp = m.G1
	ahL = 0
	a4B = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[350])))
	a4C = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[253])))
	a4D = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[1])))
	a4E = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[419])))
	li = Fn4932(m, tp+800336, ahL, a4B, ahL, a4C, a4D, a4E)
	a = m.M
	if li == 0 {
		DH = 0
		f = e
		g = b
		h = DH
		i = DH
		j = DH
		k = d
		l = c
		n = x
		o = 500
		p = iI
		goto a
	}
	a4F = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, li)
	a = m.M
	a4G = m.Env.PyDict_SetItem(m, x, iI, li)
	a = m.M
	if !(0 <= a4G) {
		DI = 0
		aa = li
		ab = DI
		ac = DI
		ad = DI
		ae = d
		af = c
		ag = x
		ah = 483
		ai = iI
		goto f
	}
	ahM = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < ahM {
		goto mv
	}
	ahN = ahM + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = ahN
	if ahN != 0 {
		goto mv
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
mv:
	ahO = *(*int32)(unsafe.Add(a, uint32(li)))
	if 1073741823 < ahO {
		goto mw
	}
	ahP = ahO + -1
	*(*int32)(unsafe.Add(a, uint32(li))) = ahP
	if ahP != 0 {
		goto mw
	}
	m.Env.X_Py_Dealloc(m, li)
	a = m.M
mw:
	a4H = m.G1
	a4I = *(*int32)(unsafe.Add(a, uint32(a4H)+uint32(_consts[22])))
	iJ = Fn4925(m, a4I)
	a = m.M
	if iJ == 0 {
		au = 503
		goto j
	}
	a4J = m.G1
	ahQ = *(*int32)(unsafe.Add(a, uint32(a4J)+uint32(_consts[377])))
	a4K = *(*int32)(unsafe.Add(a, uint32(iJ)+4))
	ahR = *(*int32)(unsafe.Add(a, uint32(a4K)+72))
	if ahR == 0 {
		goto vr
	}
	a4L = m.T0[ahR].(func(*base.Module, int32, int32) int32)(m, iJ, ahQ)
	a = m.M
	iK = a4L
vs:
	if iK != 0 {
		goto vt
	}
	bn = iJ
	bo = 503
	bp = 0
	goto w
vr:
	a4M = m.Env.PyObject_GetAttr(m, iJ, ahQ)
	a = m.M
	iK = a4M
	goto vs
vt:
	ahS = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < ahS {
		goto mx
	}
	ahT = ahS + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = ahT
	if ahT != 0 {
		goto mx
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
mx:
	tq = m.G1
	ahU = 0
	a4N = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[350])))
	a4O = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[253])))
	a4P = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[1])))
	a4Q = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[420])))
	lj = Fn4932(m, tq+800352, ahU, a4N, ahU, a4O, a4P, a4Q)
	a = m.M
	if lj == 0 {
		DJ = 0
		f = e
		g = b
		h = DJ
		i = DJ
		j = DJ
		k = d
		l = c
		n = x
		o = 503
		p = iK
		goto a
	}
	a4R = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lj)
	a = m.M
	a4S = m.Env.PyDict_SetItem(m, x, iK, lj)
	a = m.M
	if !(0 <= a4S) {
		DK = 0
		aa = lj
		ab = DK
		ac = DK
		ad = DK
		ae = d
		af = c
		ag = x
		ah = 483
		ai = iK
		goto f
	}
	ahV = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < ahV {
		goto my
	}
	ahW = ahV + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = ahW
	if ahW != 0 {
		goto my
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
my:
	ahX = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < ahX {
		goto mz
	}
	ahY = ahX + -1
	*(*int32)(unsafe.Add(a, uint32(lj))) = ahY
	if ahY != 0 {
		goto mz
	}
	m.Env.X_Py_Dealloc(m, lj)
	a = m.M
mz:
	a4T = m.G1
	a4U = *(*int32)(unsafe.Add(a, uint32(a4T)+uint32(_consts[26])))
	iL = Fn4925(m, a4U)
	a = m.M
	if iL == 0 {
		au = 504
		goto j
	}
	a4V = m.G1
	ahZ = *(*int32)(unsafe.Add(a, uint32(a4V)+uint32(_consts[390])))
	a4W = *(*int32)(unsafe.Add(a, uint32(iL)+4))
	ah0 = *(*int32)(unsafe.Add(a, uint32(a4W)+72))
	if ah0 == 0 {
		goto vu
	}
	a4X = m.T0[ah0].(func(*base.Module, int32, int32) int32)(m, iL, ahZ)
	a = m.M
	iM = a4X
vv:
	if iM != 0 {
		goto vw
	}
	bn = iL
	bo = 504
	bp = 0
	goto w
vu:
	a4Y = m.Env.PyObject_GetAttr(m, iL, ahZ)
	a = m.M
	iM = a4Y
	goto vv
vw:
	ah1 = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < ah1 {
		goto mA
	}
	ah2 = ah1 + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = ah2
	if ah2 != 0 {
		goto mA
	}
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
mA:
	tr = m.G1
	ah3 = 0
	a4Z = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[350])))
	a40 = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[253])))
	a41 = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[1])))
	a42 = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[421])))
	lk = Fn4932(m, tr+800368, ah3, a4Z, ah3, a40, a41, a42)
	a = m.M
	if lk == 0 {
		DL = 0
		f = e
		g = b
		h = DL
		i = DL
		j = DL
		k = d
		l = c
		n = x
		o = 504
		p = iM
		goto a
	}
	a43 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lk)
	a = m.M
	a44 = m.Env.PyDict_SetItem(m, x, iM, lk)
	a = m.M
	if !(0 <= a44) {
		DM = 0
		aa = lk
		ab = DM
		ac = DM
		ad = DM
		ae = d
		af = c
		ag = x
		ah = 483
		ai = iM
		goto f
	}
	ah4 = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < ah4 {
		goto mB
	}
	ah5 = ah4 + -1
	*(*int32)(unsafe.Add(a, uint32(iM))) = ah5
	if ah5 != 0 {
		goto mB
	}
	m.Env.X_Py_Dealloc(m, iM)
	a = m.M
mB:
	ah6 = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < ah6 {
		goto mC
	}
	ah7 = ah6 + -1
	*(*int32)(unsafe.Add(a, uint32(lk))) = ah7
	if ah7 != 0 {
		goto mC
	}
	m.Env.X_Py_Dealloc(m, lk)
	a = m.M
mC:
	a45 = m.G1
	a46 = *(*int32)(unsafe.Add(a, uint32(a45)+uint32(_consts[27])))
	iN = Fn4925(m, a46)
	a = m.M
	if iN == 0 {
		au = 505
		goto j
	}
	a47 = m.G1
	ah8 = *(*int32)(unsafe.Add(a, uint32(a47)+uint32(_consts[392])))
	a48 = *(*int32)(unsafe.Add(a, uint32(iN)+4))
	ah9 = *(*int32)(unsafe.Add(a, uint32(a48)+72))
	if ah9 == 0 {
		goto vx
	}
	a49 = m.T0[ah9].(func(*base.Module, int32, int32) int32)(m, iN, ah8)
	a = m.M
	iO = a49
vy:
	if iO != 0 {
		goto vz
	}
	bn = iN
	bo = 505
	bp = 0
	goto w
vx:
	a5a = m.Env.PyObject_GetAttr(m, iN, ah8)
	a = m.M
	iO = a5a
	goto vy
vz:
	aia = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < aia {
		goto mD
	}
	aib = aia + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = aib
	if aib != 0 {
		goto mD
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
mD:
	ts = m.G1
	aic = 0
	a5b = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[350])))
	a5c = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[253])))
	a5d = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[1])))
	a5e = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[422])))
	ll = Fn4932(m, ts+800384, aic, a5b, aic, a5c, a5d, a5e)
	a = m.M
	if ll == 0 {
		DN = 0
		f = e
		g = b
		h = DN
		i = DN
		j = DN
		k = d
		l = c
		n = x
		o = 505
		p = iO
		goto a
	}
	a5f = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ll)
	a = m.M
	a5g = m.Env.PyDict_SetItem(m, x, iO, ll)
	a = m.M
	if !(0 <= a5g) {
		DO = 0
		aa = ll
		ab = DO
		ac = DO
		ad = DO
		ae = d
		af = c
		ag = x
		ah = 483
		ai = iO
		goto f
	}
	aid = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < aid {
		goto mE
	}
	aie = aid + -1
	*(*int32)(unsafe.Add(a, uint32(iO))) = aie
	if aie != 0 {
		goto mE
	}
	m.Env.X_Py_Dealloc(m, iO)
	a = m.M
mE:
	aif = *(*int32)(unsafe.Add(a, uint32(ll)))
	if 1073741823 < aif {
		goto mF
	}
	aig = aif + -1
	*(*int32)(unsafe.Add(a, uint32(ll))) = aig
	if aig != 0 {
		goto mF
	}
	m.Env.X_Py_Dealloc(m, ll)
	a = m.M
mF:
	a5h = m.G1
	a5i = *(*int32)(unsafe.Add(a, uint32(a5h)+uint32(_consts[27])))
	iP = Fn4925(m, a5i)
	a = m.M
	if iP == 0 {
		au = 506
		goto j
	}
	a5j = m.G1
	aih = *(*int32)(unsafe.Add(a, uint32(a5j)+uint32(_consts[394])))
	a5k = *(*int32)(unsafe.Add(a, uint32(iP)+4))
	aii = *(*int32)(unsafe.Add(a, uint32(a5k)+72))
	if aii == 0 {
		goto vA
	}
	a5l = m.T0[aii].(func(*base.Module, int32, int32) int32)(m, iP, aih)
	a = m.M
	iQ = a5l
vB:
	if iQ != 0 {
		goto vC
	}
	bn = iP
	bo = 506
	bp = 0
	goto w
vA:
	a5m = m.Env.PyObject_GetAttr(m, iP, aih)
	a = m.M
	iQ = a5m
	goto vB
vC:
	aij = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < aij {
		goto mG
	}
	aik = aij + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = aik
	if aik != 0 {
		goto mG
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
mG:
	tt = m.G1
	ail = 0
	a5n = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[350])))
	a5o = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[253])))
	a5p = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[1])))
	a5q = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[423])))
	lm = Fn4932(m, tt+800400, ail, a5n, ail, a5o, a5p, a5q)
	a = m.M
	if lm == 0 {
		DP = 0
		f = e
		g = b
		h = DP
		i = DP
		j = DP
		k = d
		l = c
		n = x
		o = 506
		p = iQ
		goto a
	}
	a5r = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lm)
	a = m.M
	a5s = m.Env.PyDict_SetItem(m, x, iQ, lm)
	a = m.M
	if !(0 <= a5s) {
		DQ = 0
		aa = lm
		ab = DQ
		ac = DQ
		ad = DQ
		ae = d
		af = c
		ag = x
		ah = 483
		ai = iQ
		goto f
	}
	aim = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < aim {
		goto mH
	}
	ain = aim + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = ain
	if ain != 0 {
		goto mH
	}
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
mH:
	aio = *(*int32)(unsafe.Add(a, uint32(lm)))
	if 1073741823 < aio {
		goto mI
	}
	aip = aio + -1
	*(*int32)(unsafe.Add(a, uint32(lm))) = aip
	if aip != 0 {
		goto mI
	}
	m.Env.X_Py_Dealloc(m, lm)
	a = m.M
mI:
	a5t = m.G1
	a5u = *(*int32)(unsafe.Add(a, uint32(a5t)+uint32(_consts[27])))
	iR = Fn4925(m, a5u)
	a = m.M
	if iR == 0 {
		au = 507
		goto j
	}
	a5v = m.G1
	aiq = *(*int32)(unsafe.Add(a, uint32(a5v)+uint32(_consts[396])))
	a5w = *(*int32)(unsafe.Add(a, uint32(iR)+4))
	air = *(*int32)(unsafe.Add(a, uint32(a5w)+72))
	if air == 0 {
		goto vD
	}
	a5x = m.T0[air].(func(*base.Module, int32, int32) int32)(m, iR, aiq)
	a = m.M
	iS = a5x
vE:
	if iS != 0 {
		goto vF
	}
	bn = iR
	bo = 507
	bp = 0
	goto w
vD:
	a5y = m.Env.PyObject_GetAttr(m, iR, aiq)
	a = m.M
	iS = a5y
	goto vE
vF:
	ais = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < ais {
		goto mJ
	}
	ait = ais + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = ait
	if ait != 0 {
		goto mJ
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
mJ:
	tu = m.G1
	aiu = 0
	a5z = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[350])))
	a5A = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[253])))
	a5B = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[1])))
	a5C = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[424])))
	ln = Fn4932(m, tu+800416, aiu, a5z, aiu, a5A, a5B, a5C)
	a = m.M
	if ln == 0 {
		DR = 0
		f = e
		g = b
		h = DR
		i = DR
		j = DR
		k = d
		l = c
		n = x
		o = 507
		p = iS
		goto a
	}
	a5D = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ln)
	a = m.M
	a5E = m.Env.PyDict_SetItem(m, x, iS, ln)
	a = m.M
	if !(0 <= a5E) {
		DS = 0
		aa = ln
		ab = DS
		ac = DS
		ad = DS
		ae = d
		af = c
		ag = x
		ah = 483
		ai = iS
		goto f
	}
	aiv = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < aiv {
		goto mK
	}
	aiw = aiv + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = aiw
	if aiw != 0 {
		goto mK
	}
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
mK:
	aix = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < aix {
		goto mL
	}
	aiy = aix + -1
	*(*int32)(unsafe.Add(a, uint32(ln))) = aiy
	if aiy != 0 {
		goto mL
	}
	m.Env.X_Py_Dealloc(m, ln)
	a = m.M
mL:
	a5F = m.G1
	a5G = *(*int32)(unsafe.Add(a, uint32(a5F)+uint32(_consts[27])))
	iT = Fn4925(m, a5G)
	a = m.M
	if iT == 0 {
		au = 508
		goto j
	}
	a5H = m.G1
	aiz = *(*int32)(unsafe.Add(a, uint32(a5H)+uint32(_consts[398])))
	a5I = *(*int32)(unsafe.Add(a, uint32(iT)+4))
	aiA = *(*int32)(unsafe.Add(a, uint32(a5I)+72))
	if aiA == 0 {
		goto vG
	}
	a5J = m.T0[aiA].(func(*base.Module, int32, int32) int32)(m, iT, aiz)
	a = m.M
	iU = a5J
vH:
	if iU != 0 {
		goto vI
	}
	bn = iT
	bo = 508
	bp = 0
	goto w
vG:
	a5K = m.Env.PyObject_GetAttr(m, iT, aiz)
	a = m.M
	iU = a5K
	goto vH
vI:
	aiB = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < aiB {
		goto mM
	}
	aiC = aiB + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = aiC
	if aiC != 0 {
		goto mM
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
mM:
	tv = m.G1
	aiD = 0
	a5L = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[350])))
	a5M = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[253])))
	a5N = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[1])))
	a5O = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[425])))
	lo = Fn4932(m, tv+800432, aiD, a5L, aiD, a5M, a5N, a5O)
	a = m.M
	if lo == 0 {
		DT = 0
		f = e
		g = b
		h = DT
		i = DT
		j = DT
		k = d
		l = c
		n = x
		o = 508
		p = iU
		goto a
	}
	a5P = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lo)
	a = m.M
	a5Q = m.Env.PyDict_SetItem(m, x, iU, lo)
	a = m.M
	if !(0 <= a5Q) {
		DU = 0
		aa = lo
		ab = DU
		ac = DU
		ad = DU
		ae = d
		af = c
		ag = x
		ah = 483
		ai = iU
		goto f
	}
	aiE = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < aiE {
		goto mN
	}
	aiF = aiE + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = aiF
	if aiF != 0 {
		goto mN
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
mN:
	aiG = *(*int32)(unsafe.Add(a, uint32(lo)))
	if 1073741823 < aiG {
		goto mO
	}
	aiH = aiG + -1
	*(*int32)(unsafe.Add(a, uint32(lo))) = aiH
	if aiH != 0 {
		goto mO
	}
	m.Env.X_Py_Dealloc(m, lo)
	a = m.M
mO:
	a5R = m.G1
	a5S = *(*int32)(unsafe.Add(a, uint32(a5R)+uint32(_consts[27])))
	iV = Fn4925(m, a5S)
	a = m.M
	if iV == 0 {
		au = 509
		goto j
	}
	a5T = m.G1
	aiI = *(*int32)(unsafe.Add(a, uint32(a5T)+uint32(_consts[400])))
	a5U = *(*int32)(unsafe.Add(a, uint32(iV)+4))
	aiJ = *(*int32)(unsafe.Add(a, uint32(a5U)+72))
	if aiJ == 0 {
		goto vJ
	}
	a5V = m.T0[aiJ].(func(*base.Module, int32, int32) int32)(m, iV, aiI)
	a = m.M
	iW = a5V
vK:
	if iW != 0 {
		goto vL
	}
	bn = iV
	bo = 509
	bp = 0
	goto w
vJ:
	a5W = m.Env.PyObject_GetAttr(m, iV, aiI)
	a = m.M
	iW = a5W
	goto vK
vL:
	aiK = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < aiK {
		goto mP
	}
	aiL = aiK + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = aiL
	if aiL != 0 {
		goto mP
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
mP:
	tw = m.G1
	aiM = 0
	a5X = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[350])))
	a5Y = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[253])))
	a5Z = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[1])))
	a50 = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[426])))
	lp = Fn4932(m, tw+800448, aiM, a5X, aiM, a5Y, a5Z, a50)
	a = m.M
	if lp == 0 {
		DV = 0
		f = e
		g = b
		h = DV
		i = DV
		j = DV
		k = d
		l = c
		n = x
		o = 509
		p = iW
		goto a
	}
	a51 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lp)
	a = m.M
	a52 = m.Env.PyDict_SetItem(m, x, iW, lp)
	a = m.M
	if !(0 <= a52) {
		DW = 0
		aa = lp
		ab = DW
		ac = DW
		ad = DW
		ae = d
		af = c
		ag = x
		ah = 483
		ai = iW
		goto f
	}
	aiN = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < aiN {
		goto mQ
	}
	aiO = aiN + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = aiO
	if aiO != 0 {
		goto mQ
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
mQ:
	aiP = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < aiP {
		goto mR
	}
	aiQ = aiP + -1
	*(*int32)(unsafe.Add(a, uint32(lp))) = aiQ
	if aiQ != 0 {
		goto mR
	}
	m.Env.X_Py_Dealloc(m, lp)
	a = m.M
mR:
	a53 = m.G1
	a54 = *(*int32)(unsafe.Add(a, uint32(a53)+uint32(_consts[27])))
	iX = Fn4925(m, a54)
	a = m.M
	if iX == 0 {
		au = 512
		goto j
	}
	a55 = m.G1
	aiR = *(*int32)(unsafe.Add(a, uint32(a55)+uint32(_consts[402])))
	a56 = *(*int32)(unsafe.Add(a, uint32(iX)+4))
	aiS = *(*int32)(unsafe.Add(a, uint32(a56)+72))
	if aiS == 0 {
		goto vM
	}
	a57 = m.T0[aiS].(func(*base.Module, int32, int32) int32)(m, iX, aiR)
	a = m.M
	iY = a57
vN:
	if iY != 0 {
		goto vO
	}
	bn = iX
	bo = 512
	bp = 0
	goto w
vM:
	a58 = m.Env.PyObject_GetAttr(m, iX, aiR)
	a = m.M
	iY = a58
	goto vN
vO:
	aiT = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < aiT {
		goto mS
	}
	aiU = aiT + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = aiU
	if aiU != 0 {
		goto mS
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
mS:
	tx = m.G1
	aiV = 0
	a59 = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[350])))
	a6a = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[253])))
	a6b = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[1])))
	a6c = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[427])))
	lq = Fn4932(m, tx+800464, aiV, a59, aiV, a6a, a6b, a6c)
	a = m.M
	if lq == 0 {
		DX = 0
		f = e
		g = b
		h = DX
		i = DX
		j = DX
		k = d
		l = c
		n = x
		o = 512
		p = iY
		goto a
	}
	a6d = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lq)
	a = m.M
	a6e = m.Env.PyDict_SetItem(m, x, iY, lq)
	a = m.M
	if !(0 <= a6e) {
		DY = 0
		aa = lq
		ab = DY
		ac = DY
		ad = DY
		ae = d
		af = c
		ag = x
		ah = 483
		ai = iY
		goto f
	}
	aiW = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < aiW {
		goto mT
	}
	aiX = aiW + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = aiX
	if aiX != 0 {
		goto mT
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
mT:
	aiY = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < aiY {
		goto mU
	}
	aiZ = aiY + -1
	*(*int32)(unsafe.Add(a, uint32(lq))) = aiZ
	if aiZ != 0 {
		goto mU
	}
	m.Env.X_Py_Dealloc(m, lq)
	a = m.M
mU:
	a6f = m.G1
	a6g = *(*int32)(unsafe.Add(a, uint32(a6f)+uint32(_consts[22])))
	iZ = Fn4925(m, a6g)
	a = m.M
	if iZ == 0 {
		au = 515
		goto j
	}
	a6h = m.G1
	ai0 = *(*int32)(unsafe.Add(a, uint32(a6h)+uint32(_consts[356])))
	a6i = *(*int32)(unsafe.Add(a, uint32(iZ)+4))
	ai1 = *(*int32)(unsafe.Add(a, uint32(a6i)+72))
	if ai1 == 0 {
		goto vP
	}
	a6j = m.T0[ai1].(func(*base.Module, int32, int32) int32)(m, iZ, ai0)
	a = m.M
	ec = a6j
vQ:
	if ec != 0 {
		goto vR
	}
	ai8 = iZ
	ai9 = 0
vS:
	bn = ai8
	bo = 515
	bp = ai9
	goto w
vP:
	a6k = m.Env.PyObject_GetAttr(m, iZ, ai0)
	a = m.M
	ec = a6k
	goto vQ
vT:
	a6t = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lr)
	a = m.M
	a6u = m.Env.PyDict_SetItem(m, x, i0, lr)
	a = m.M
	if 0 <= a6u {
		goto vU
	}
	D1 = 0
	aa = i0
	ab = D1
	ac = D1
	ad = D1
	ae = d
	af = c
	ag = x
	ah = 483
	ai = lr
	goto f
vR:
	ai2 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < ai2 {
		goto mV
	}
	ai3 = ai2 + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = ai3
	if ai3 != 0 {
		goto mV
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
mV:
	a6l = m.G1
	ai4 = *(*int32)(unsafe.Add(a, uint32(a6l)+uint32(_consts[364])))
	a6m = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	ai5 = *(*int32)(unsafe.Add(a, uint32(a6m)+72))
	if ai5 == 0 {
		goto vV
	}
	a6n = m.T0[ai5].(func(*base.Module, int32, int32) int32)(m, ec, ai4)
	a = m.M
	i0 = a6n
vW:
	if i0 != 0 {
		goto vX
	}
	DZ = 0
	f = e
	g = b
	h = DZ
	i = DZ
	j = DZ
	k = d
	l = c
	n = x
	o = 515
	p = ec
	goto a
vV:
	a6o = m.Env.PyObject_GetAttr(m, ec, ai4)
	a = m.M
	i0 = a6o
	goto vW
vX:
	ai6 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < ai6 {
		goto mW
	}
	ai7 = ai6 + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = ai7
	if ai7 != 0 {
		goto mW
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
mW:
	D0 = 0
	ty = m.G1
	a6p = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[350])))
	a6q = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[253])))
	a6r = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[1])))
	a6s = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[428])))
	lr = Fn4932(m, ty+800480, D0, a6p, D0, a6q, a6r, a6s)
	a = m.M
	if lr != 0 {
		goto vT
	}
	ai8 = i0
	ai9 = D0
	goto vS
vU:
	aja = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < aja {
		goto mX
	}
	ajb = aja + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = ajb
	if ajb != 0 {
		goto mX
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
mX:
	ajc = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < ajc {
		goto mY
	}
	ajd = ajc + -1
	*(*int32)(unsafe.Add(a, uint32(lr))) = ajd
	if ajd != 0 {
		goto mY
	}
	m.Env.X_Py_Dealloc(m, lr)
	a = m.M
mY:
	a6v = m.G1
	a6w = *(*int32)(unsafe.Add(a, uint32(a6v)+uint32(_consts[22])))
	i1 = Fn4925(m, a6w)
	a = m.M
	if i1 == 0 {
		au = 516
		goto j
	}
	a6x = m.G1
	aje = *(*int32)(unsafe.Add(a, uint32(a6x)+uint32(_consts[356])))
	a6y = *(*int32)(unsafe.Add(a, uint32(i1)+4))
	ajf = *(*int32)(unsafe.Add(a, uint32(a6y)+72))
	if ajf == 0 {
		goto vY
	}
	a6z = m.T0[ajf].(func(*base.Module, int32, int32) int32)(m, i1, aje)
	a = m.M
	ed = a6z
vZ:
	if ed != 0 {
		goto v0
	}
	D2 = 0
	f = e
	g = b
	h = D2
	i = D2
	j = D2
	k = d
	l = c
	n = x
	o = 516
	p = i1
	goto a
vY:
	a6A = m.Env.PyObject_GetAttr(m, i1, aje)
	a = m.M
	ed = a6A
	goto vZ
v0:
	ajg = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < ajg {
		goto mZ
	}
	ajh = ajg + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = ajh
	if ajh != 0 {
		goto mZ
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
mZ:
	a6B = m.G1
	aji = *(*int32)(unsafe.Add(a, uint32(a6B)+uint32(_consts[34])))
	a6C = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	ajj = *(*int32)(unsafe.Add(a, uint32(a6C)+72))
	if ajj == 0 {
		goto v1
	}
	a6D = m.T0[ajj].(func(*base.Module, int32, int32) int32)(m, ed, aji)
	a = m.M
	i2 = a6D
v2:
	if i2 != 0 {
		goto v3
	}
	bn = ed
	bo = 516
	bp = 0
	goto w
v1:
	a6E = m.Env.PyObject_GetAttr(m, ed, aji)
	a = m.M
	i2 = a6E
	goto v2
v3:
	ajk = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < ajk {
		goto m0
	}
	ajl = ajk + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = ajl
	if ajl != 0 {
		goto m0
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
m0:
	tz = m.G1
	ajm = 0
	a6F = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[350])))
	a6G = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[253])))
	a6H = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[1])))
	a6I = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[429])))
	ls = Fn4932(m, tz+800496, ajm, a6F, ajm, a6G, a6H, a6I)
	a = m.M
	if ls == 0 {
		D3 = 0
		f = e
		g = b
		h = D3
		i = D3
		j = D3
		k = d
		l = c
		n = x
		o = 516
		p = i2
		goto a
	}
	a6J = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ls)
	a = m.M
	a6K = m.Env.PyDict_SetItem(m, x, i2, ls)
	a = m.M
	if !(0 <= a6K) {
		D4 = 0
		aa = ls
		ab = D4
		ac = D4
		ad = D4
		ae = d
		af = c
		ag = x
		ah = 483
		ai = i2
		goto f
	}
	ajn = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < ajn {
		goto m1
	}
	ajo = ajn + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = ajo
	if ajo != 0 {
		goto m1
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
m1:
	ajp = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < ajp {
		goto m2
	}
	ajq = ajp + -1
	*(*int32)(unsafe.Add(a, uint32(ls))) = ajq
	if ajq != 0 {
		goto m2
	}
	m.Env.X_Py_Dealloc(m, ls)
	a = m.M
m2:
	a6L = m.G1
	a6M = *(*int32)(unsafe.Add(a, uint32(a6L)+uint32(_consts[22])))
	i3 = Fn4925(m, a6M)
	a = m.M
	if i3 == 0 {
		au = 517
		goto j
	}
	a6N = m.G1
	ajr = *(*int32)(unsafe.Add(a, uint32(a6N)+uint32(_consts[356])))
	a6O = *(*int32)(unsafe.Add(a, uint32(i3)+4))
	ajs = *(*int32)(unsafe.Add(a, uint32(a6O)+72))
	if ajs == 0 {
		goto v4
	}
	a6P = m.T0[ajs].(func(*base.Module, int32, int32) int32)(m, i3, ajr)
	a = m.M
	ee = a6P
v5:
	if ee != 0 {
		goto v6
	}
	bn = i3
	bo = 517
	bp = 0
	goto w
v4:
	a6Q = m.Env.PyObject_GetAttr(m, i3, ajr)
	a = m.M
	ee = a6Q
	goto v5
v6:
	ajt = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < ajt {
		goto m3
	}
	aju = ajt + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = aju
	if aju != 0 {
		goto m3
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
m3:
	a6R = m.G1
	ajv = *(*int32)(unsafe.Add(a, uint32(a6R)+uint32(_consts[33])))
	a6S = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	ajw = *(*int32)(unsafe.Add(a, uint32(a6S)+72))
	if ajw == 0 {
		goto v7
	}
	a6T = m.T0[ajw].(func(*base.Module, int32, int32) int32)(m, ee, ajv)
	a = m.M
	i4 = a6T
v8:
	if i4 != 0 {
		goto v9
	}
	D5 = 0
	f = e
	g = b
	h = D5
	i = D5
	j = D5
	k = d
	l = c
	n = x
	o = 517
	p = ee
	goto a
v7:
	a6U = m.Env.PyObject_GetAttr(m, ee, ajv)
	a = m.M
	i4 = a6U
	goto v8
v9:
	ajx = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < ajx {
		goto m4
	}
	ajy = ajx + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = ajy
	if ajy != 0 {
		goto m4
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
m4:
	D6 = 0
	tA = m.G1
	a6V = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[350])))
	a6W = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[253])))
	a6X = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[1])))
	a6Y = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[430])))
	lt = Fn4932(m, tA+800512, D6, a6V, D6, a6W, a6X, a6Y)
	a = m.M
	if lt == 0 {
		bn = i4
		bo = 517
		bp = D6
		goto w
	}
	a6Z = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lt)
	a = m.M
	a60 = m.Env.PyDict_SetItem(m, x, i4, lt)
	a = m.M
	if !(0 <= a60) {
		D7 = 0
		aa = i4
		ab = D7
		ac = D7
		ad = D7
		ae = d
		af = c
		ag = x
		ah = 483
		ai = lt
		goto f
	}
	ajz = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < ajz {
		goto m5
	}
	ajA = ajz + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = ajA
	if ajA != 0 {
		goto m5
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
m5:
	ajB = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < ajB {
		goto m6
	}
	ajC = ajB + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = ajC
	if ajC != 0 {
		goto m6
	}
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
m6:
	a61 = m.G1
	a62 = *(*int32)(unsafe.Add(a, uint32(a61)+uint32(_consts[28])))
	i5 = Fn4925(m, a62)
	a = m.M
	if i5 == 0 {
		au = 518
		goto j
	}
	a63 = m.G1
	ajD = *(*int32)(unsafe.Add(a, uint32(a63)+uint32(_consts[243])))
	a64 = *(*int32)(unsafe.Add(a, uint32(i5)+4))
	ajE = *(*int32)(unsafe.Add(a, uint32(a64)+72))
	if ajE == 0 {
		goto wa
	}
	a65 = m.T0[ajE].(func(*base.Module, int32, int32) int32)(m, i5, ajD)
	a = m.M
	i6 = a65
wb:
	if i6 != 0 {
		goto wc
	}
	D8 = 0
	f = e
	g = b
	h = D8
	i = D8
	j = D8
	k = d
	l = c
	n = x
	o = 518
	p = i5
	goto a
wa:
	a66 = m.Env.PyObject_GetAttr(m, i5, ajD)
	a = m.M
	i6 = a66
	goto wb
wc:
	ajF = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < ajF {
		goto m7
	}
	ajG = ajF + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = ajG
	if ajG != 0 {
		goto m7
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
m7:
	D9 = 0
	tB = m.G1
	a67 = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[350])))
	a68 = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[253])))
	a69 = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[1])))
	a7a = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[431])))
	lu = Fn4932(m, tB+800528, D9, a67, D9, a68, a69, a7a)
	a = m.M
	if lu == 0 {
		bn = i6
		bo = 518
		bp = D9
		goto w
	}
	a7b = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lu)
	a = m.M
	a7c = m.Env.PyDict_SetItem(m, x, i6, lu)
	a = m.M
	if !(0 <= a7c) {
		Ea = 0
		aa = i6
		ab = Ea
		ac = Ea
		ad = Ea
		ae = d
		af = c
		ag = x
		ah = 483
		ai = lu
		goto f
	}
	ajH = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < ajH {
		goto m8
	}
	ajI = ajH + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = ajI
	if ajI != 0 {
		goto m8
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
m8:
	ajJ = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < ajJ {
		goto m9
	}
	ajK = ajJ + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = ajK
	if ajK != 0 {
		goto m9
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
m9:
	a7d = m.G1
	a7e = *(*int32)(unsafe.Add(a, uint32(a7d)+uint32(_consts[22])))
	i7 = Fn4925(m, a7e)
	a = m.M
	if i7 == 0 {
		au = 519
		goto j
	}
	a7f = m.G1
	ajL = *(*int32)(unsafe.Add(a, uint32(a7f)+uint32(_consts[356])))
	a7g = *(*int32)(unsafe.Add(a, uint32(i7)+4))
	ajM = *(*int32)(unsafe.Add(a, uint32(a7g)+72))
	if ajM == 0 {
		goto wd
	}
	a7h = m.T0[ajM].(func(*base.Module, int32, int32) int32)(m, i7, ajL)
	a = m.M
	ef = a7h
we:
	if ef != 0 {
		goto wf
	}
	Eb = 0
	f = e
	g = b
	h = Eb
	i = Eb
	j = Eb
	k = d
	l = c
	n = x
	o = 519
	p = i7
	goto a
wd:
	a7i = m.Env.PyObject_GetAttr(m, i7, ajL)
	a = m.M
	ef = a7i
	goto we
wf:
	ajN = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < ajN {
		goto na
	}
	ajO = ajN + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = ajO
	if ajO != 0 {
		goto na
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
na:
	a7j = m.G1
	ajP = *(*int32)(unsafe.Add(a, uint32(a7j)+uint32(_consts[32])))
	a7k = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	ajQ = *(*int32)(unsafe.Add(a, uint32(a7k)+72))
	if ajQ == 0 {
		goto wg
	}
	a7l = m.T0[ajQ].(func(*base.Module, int32, int32) int32)(m, ef, ajP)
	a = m.M
	eg = a7l
wh:
	if eg != 0 {
		goto wi
	}
	bn = ef
	bo = 519
	bp = 0
	goto w
wg:
	a7m = m.Env.PyObject_GetAttr(m, ef, ajP)
	a = m.M
	eg = a7m
	goto wh
wi:
	ajR = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < ajR {
		goto nb
	}
	ajS = ajR + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = ajS
	if ajS != 0 {
		goto nb
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
nb:
	a7n = m.G1
	a7o = *(*int32)(unsafe.Add(a, uint32(a7n)+uint32(_consts[257])))
	qu = Fn4925(m, a7o)
	a = m.M
	if qu == 0 {
		goto nc
	}
	a7p = m.G1
	a7q = *(*int32)(unsafe.Add(a, uint32(a7p)+uint32(_consts[242])))
	tC = Fn4925(m, a7q)
	a = m.M
	if tC != 0 {
		goto wj
	}
	tD = 0
	N = e
	O = b
	P = tD
	Q = tD
	R = qu
	S = tD
	T = d
	U = c
	V = x
	W = 519
	X = eg
	Y = tD
	Z = tD
	goto e
nc:
	Gi = 0
	f = e
	g = b
	h = Gi
	i = Gi
	j = Gi
	k = d
	l = c
	n = x
	o = 519
	p = eg
	goto a
wj:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tC
	qv = Fn4931(m, qu, b+52, -2147483647)
	a = m.M
	ajT = *(*int32)(unsafe.Add(a, uint32(tC)))
	if 1073741823 < ajT {
		goto nd
	}
	ajU = ajT + -1
	*(*int32)(unsafe.Add(a, uint32(tC))) = ajU
	if ajU != 0 {
		goto nd
	}
	m.Env.X_Py_Dealloc(m, tC)
	a = m.M
nd:
	ajV = *(*int32)(unsafe.Add(a, uint32(qu)))
	if 1073741823 < ajV {
		goto ne
	}
	ajW = ajV + -1
	*(*int32)(unsafe.Add(a, uint32(qu))) = ajW
	if ajW != 0 {
		goto ne
	}
	m.Env.X_Py_Dealloc(m, qu)
	a = m.M
ne:
	if qv == 0 {
		goto nc
	}
	a7r = m.Env.PyDict_SetItem(m, x, eg, qv)
	a = m.M
	if !(0 <= a7r) {
		Ec = 0
		aa = qv
		ab = Ec
		ac = Ec
		ad = Ec
		ae = d
		af = c
		ag = x
		ah = 483
		ai = eg
		goto f
	}
	ajX = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < ajX {
		goto nf
	}
	ajY = ajX + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = ajY
	if ajY != 0 {
		goto nf
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
nf:
	ajZ = *(*int32)(unsafe.Add(a, uint32(qv)))
	if 1073741823 < ajZ {
		goto ng
	}
	aj0 = ajZ + -1
	*(*int32)(unsafe.Add(a, uint32(qv))) = aj0
	if aj0 != 0 {
		goto ng
	}
	m.Env.X_Py_Dealloc(m, qv)
	a = m.M
ng:
	a7s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7t = m.G9
	a7u = m.G1
	aj1 = *(*int32)(unsafe.Add(a, uint32(a7u)+uint32(_consts[319])))
	if a7s != a7t {
		goto wk
	}
	a7v = m.Env.PyDict_SetItem(m, c, aj1, x)
	a = m.M
	aj2 = a7v
wl:
	if 0 <= aj2 {
		goto wm
	}
	au = 482
	goto j
wk:
	a7w = m.Env.PyObject_SetItem(m, c, aj1, x)
	a = m.M
	aj2 = a7w
	goto wl
wm:
	aj3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj3 {
		goto nh
	}
	aj4 = aj3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aj4
	if aj4 != 0 {
		goto nh
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
nh:
	a7x = m.G1
	a7y = *(*int32)(unsafe.Add(a, uint32(a7x)+uint32(_consts[29])))
	i8 = Fn4925(m, a7y)
	a = m.M
	if i8 == 0 {
		aZ = d
		a0 = c
		a1 = 522
		goto r
	}
	a7z = m.G1
	aj5 = *(*int32)(unsafe.Add(a, uint32(a7z)+uint32(_consts[222])))
	a7A = *(*int32)(unsafe.Add(a, uint32(i8)+4))
	aj6 = *(*int32)(unsafe.Add(a, uint32(a7A)+72))
	if aj6 == 0 {
		goto wn
	}
	a7B = m.T0[aj6].(func(*base.Module, int32, int32) int32)(m, i8, aj5)
	a = m.M
	lv = a7B
wo:
	if lv != 0 {
		goto wp
	}
	ak = 0
	al = d
	am = c
	an = i8
	ao = 522
	goto g
wn:
	a7C = m.Env.PyObject_GetAttr(m, i8, aj5)
	a = m.M
	lv = a7C
	goto wo
wp:
	aj7 = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < aj7 {
		goto ni
	}
	aj8 = aj7 + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = aj8
	if aj8 != 0 {
		goto ni
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
ni:
	aj9 = 0
	a7D = m.G1
	a7E = *(*int32)(unsafe.Add(a, uint32(a7D)+uint32(_consts[223])))
	a7F = m.Env.PyObject_RichCompare(m, lv, a7E, int32(5))
	a = m.M
	aka = Fn4926(m, a7F)
	a = m.M
	if aj9 <= aka {
		goto wq
	}
	Gf = lv
	Gg = 522
	Gh = aj9
nj:
	axu = 0
	Gj = Gf
	Gk = axu
	Gl = axu
	Gm = Gg
	Gn = Gh
	goto mq
wq:
	akb = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < akb {
		goto nk
	}
	akc = akb + -1
	*(*int32)(unsafe.Add(a, uint32(lv))) = akc
	if akc != 0 {
		goto nk
	}
	m.Env.X_Py_Dealloc(m, lv)
	a = m.M
nk:
	if aka == 0 {
		goto ar
	}
	tE = m.G1
	akd = 0
	a7G = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[350])))
	a7H = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[253])))
	a7I = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[1])))
	a7J = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[432])))
	eh = Fn4932(m, tE+800544, akd, a7G, akd, a7H, a7I, a7J)
	a = m.M
	if eh != 0 {
		goto wr
	}
	aZ = d
	a0 = c
	a1 = 523
	goto r
ar:
	i9 = m.Env.PyDict_New(m)
	a = m.M
	if i9 != 0 {
		goto ws
	}
	u = d
	v = c
	w = 526
	goto c
wr:
	a7K = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eh)
	a = m.M
	a7L = m.G1
	a7M = *(*int32)(unsafe.Add(a, uint32(a7L)+uint32(_consts[317])))
	ake = m.Env.PyObject_GetItem(m, c, a7M)
	a = m.M
	if ake != 0 {
		lw = ake
		goto nl
	}
	a7N = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a7O = *(*int32)(unsafe.Add(a, uint32(a7N)+uint32(_consts[317])))
	akf = Fn4925(m, a7O)
	a = m.M
	if akf != 0 {
		lw = akf
		goto nl
	}
	Gf = eh
	Gg = 523
	Gh = 0
	goto nj
nl:
	a7P = m.G1
	a7Q = *(*int32)(unsafe.Add(a, uint32(a7P)+uint32(_consts[224])))
	qw = Fn4925(m, a7Q)
	a = m.M
	if qw == 0 {
		akg = 0
		Gj = eh
		Gk = akg
		Gl = lw
		Gm = 523
		Gn = akg
		goto mq
	}
	a7R = m.Env.PyObject_SetItem(m, lw, qw, eh)
	a = m.M
	if !(0 <= a7R) {
		Ed = 0
		aa = eh
		ab = Ed
		ac = Ed
		ad = Ed
		ae = d
		af = c
		ag = lw
		ah = 523
		ai = qw
		goto f
	}
	akh = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < akh {
		goto nm
	}
	aki = akh + -1
	*(*int32)(unsafe.Add(a, uint32(lw))) = aki
	if aki != 0 {
		goto nm
	}
	m.Env.X_Py_Dealloc(m, lw)
	a = m.M
nm:
	akj = *(*int32)(unsafe.Add(a, uint32(qw)))
	if 1073741823 < akj {
		goto nn
	}
	akk = akj + -1
	*(*int32)(unsafe.Add(a, uint32(qw))) = akk
	if akk != 0 {
		goto nn
	}
	m.Env.X_Py_Dealloc(m, qw)
	a = m.M
nn:
	akl = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < akl {
		goto no
	}
	akm = akl + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = akm
	if akm != 0 {
		goto no
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
no:
	tF = m.G1
	akn = 0
	a7S = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[350])))
	a7T = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[253])))
	a7U = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[1])))
	a7V = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[433])))
	ei = Fn4932(m, tF+800560, akn, a7S, akn, a7T, a7U, a7V)
	a = m.M
	if ei == 0 {
		aZ = d
		a0 = c
		a1 = 524
		goto r
	}
	a7W = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ei)
	a = m.M
	a7X = m.G1
	a7Y = *(*int32)(unsafe.Add(a, uint32(a7X)+uint32(_consts[319])))
	ako = m.Env.PyObject_GetItem(m, c, a7Y)
	a = m.M
	if ako != 0 {
		lx = ako
		goto np
	}
	a7Z = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a70 = *(*int32)(unsafe.Add(a, uint32(a7Z)+uint32(_consts[319])))
	akp = Fn4925(m, a70)
	a = m.M
	if akp != 0 {
		lx = akp
		goto np
	}
	Gf = ei
	Gg = 524
	Gh = 0
	goto nj
np:
	a71 = m.G1
	a72 = *(*int32)(unsafe.Add(a, uint32(a71)+uint32(_consts[224])))
	qx = Fn4925(m, a72)
	a = m.M
	if qx == 0 {
		tG = 0
		Av = ei
		Aw = tG
		Ax = tG
		Ay = tG
		Az = tG
		AA = d
		AB = c
		AC = tG
		AD = 524
		AE = lx
		goto ag
	}
	a73 = m.Env.PyObject_SetItem(m, lx, qx, ei)
	a = m.M
	if !(0 <= a73) {
		Ee = 0
		aa = ei
		ab = Ee
		ac = Ee
		ad = Ee
		ae = d
		af = c
		ag = qx
		ah = 524
		ai = lx
		goto f
	}
	akq = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < akq {
		goto nq
	}
	akr = akq + -1
	*(*int32)(unsafe.Add(a, uint32(lx))) = akr
	if akr != 0 {
		goto nq
	}
	m.Env.X_Py_Dealloc(m, lx)
	a = m.M
nq:
	aks = *(*int32)(unsafe.Add(a, uint32(qx)))
	if 1073741823 < aks {
		goto nr
	}
	akt = aks + -1
	*(*int32)(unsafe.Add(a, uint32(qx))) = akt
	if akt != 0 {
		goto nr
	}
	m.Env.X_Py_Dealloc(m, qx)
	a = m.M
nr:
	aku = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < aku {
		goto ar
	}
	akv = aku + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = akv
	if akv != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
	goto ar
ws:
	akw = m.G1
	a74 = *(*int32)(unsafe.Add(a, uint32(akw)+uint32(_consts[250])))
	a75 = *(*int32)(unsafe.Add(a, uint32(akw)+uint32(_consts[284])))
	a76 = m.Env.PyDict_SetItem(m, i9, a74, a75)
	a = m.M
	if a76 < 0 {
		goto ns
	}
	tH = m.G1
	a77 = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[434])))
	akx = 0
	a78 = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[253])))
	a79 = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[1])))
	a8a = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[435])))
	ej = Fn4932(m, tH+800576, 2, a77, akx, a78, a79, a8a)
	a = m.M
	if ej == akx {
		goto ns
	}
	a8b = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ej)
	a = m.M
	a8c = m.Env.PyList_Append(m, d, ej)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ej)+76)) = i9
	tI = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < tI {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(i9))) = tI + 1
	if tI == 1073741823 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(i9))) = tI
	if tI != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
bi:
	ly = Fn4937(m, ej)
	a = m.M
	if ly != 0 {
		goto wt
	}
	ak = 0
	al = d
	am = c
	an = ej
	ao = 526
	goto g
v:
	axt = 0
	ayd = a6
	aye = axt
	ayf = axt
	ayg = a7
	goto gB
ns:
	a6 = i9
	a7 = 526
	goto v
wt:
	aky = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < aky {
		goto nt
	}
	akz = aky + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = akz
	if akz != 0 {
		goto nt
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
nt:
	a8d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8e = m.G9
	a8f = m.G1
	akA = *(*int32)(unsafe.Add(a, uint32(a8f)+uint32(_consts[436])))
	if a8d != a8e {
		goto wu
	}
	a8g = m.Env.PyDict_SetItem(m, c, akA, ly)
	a = m.M
	akB = a8g
wv:
	akC = 0
	if akC <= akB {
		goto ww
	}
	aU = ly
	aV = akC
	aW = 526
s:
	z2 = 0
	Am = aU
	An = z2
	Ao = z2
	Ap = aV
	Aq = z2
	Ar = d
	As = c
	At = z2
	Au = aW
	goto ah
wu:
	a8h = m.Env.PyObject_SetItem(m, c, akA, ly)
	a = m.M
	akB = a8h
	goto wv
ww:
	akD = *(*int32)(unsafe.Add(a, uint32(ly)))
	if 1073741823 < akD {
		goto nu
	}
	akE = akD + -1
	*(*int32)(unsafe.Add(a, uint32(ly))) = akE
	if akE != 0 {
		goto nu
	}
	m.Env.X_Py_Dealloc(m, ly)
	a = m.M
nu:
	ja = m.Env.PyDict_New(m)
	a = m.M
	if ja == 0 {
		u = d
		v = c
		w = 534
		goto c
	}
	akF = m.G1
	a8i = *(*int32)(unsafe.Add(a, uint32(akF)+uint32(_consts[250])))
	a8j = *(*int32)(unsafe.Add(a, uint32(akF)+uint32(_consts[147])))
	a8k = m.Env.PyDict_SetItem(m, ja, a8i, a8j)
	a = m.M
	if a8k < 0 {
		goto nv
	}
	tJ = m.G1
	Ef = 0
	a8l = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[437])))
	a8m = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[253])))
	a8n = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[1])))
	a8o = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[438])))
	lz = Fn4932(m, tJ+800592, Ef, a8l, Ef, a8m, a8n, a8o)
	a = m.M
	if lz == Ef {
		goto nv
	}
	a8p = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lz)+76)) = ja
	tK = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < tK {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ja))) = tK + 1
	if tK == 1073741823 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ja))) = tK
	if tK != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	a8q = m.G1
	a8r = *(*int32)(unsafe.Add(a, uint32(a8q)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lz
	lA = Fn4931(m, a8r, b+52, -2147483647)
	a = m.M
	akG = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < akG {
		goto nw
	}
	akH = akG + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = akH
	if akH != 0 {
		goto nw
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
nw:
	if lA != 0 {
		goto wx
	}
	aZ = d
	a0 = c
	a1 = 534
	goto r
nv:
	z1 = 0
	f = e
	g = b
	h = z1
	i = z1
	j = z1
	k = d
	l = c
	n = z1
	o = 534
	p = ja
	goto a
wx:
	a8s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8t = m.G9
	a8u = m.G1
	akI = *(*int32)(unsafe.Add(a, uint32(a8u)+uint32(_consts[440])))
	if a8s != a8t {
		goto wy
	}
	a8v = m.Env.PyDict_SetItem(m, c, akI, lA)
	a = m.M
	akJ = a8v
wz:
	akK = 0
	if akK <= akJ {
		goto wA
	}
	aU = lA
	aV = akK
	aW = 534
	goto s
wy:
	a8w = m.Env.PyObject_SetItem(m, c, akI, lA)
	a = m.M
	akJ = a8w
	goto wz
wA:
	akL = *(*int32)(unsafe.Add(a, uint32(lA)))
	if 1073741823 < akL {
		goto nx
	}
	akM = akL + -1
	*(*int32)(unsafe.Add(a, uint32(lA))) = akM
	if akM != 0 {
		goto nx
	}
	m.Env.X_Py_Dealloc(m, lA)
	a = m.M
nx:
	jb = m.Env.PyDict_New(m)
	a = m.M
	if jb == 0 {
		u = d
		v = c
		w = 538
		goto c
	}
	akN = m.G1
	a8x = *(*int32)(unsafe.Add(a, uint32(akN)+uint32(_consts[250])))
	a8y = *(*int32)(unsafe.Add(a, uint32(akN)+uint32(_consts[198])))
	a8z = m.Env.PyDict_SetItem(m, jb, a8x, a8y)
	a = m.M
	if a8z < 0 {
		goto ny
	}
	tL = m.G1
	Eg = 0
	a8A = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[441])))
	a8B = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[253])))
	a8C = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[1])))
	a8D = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[442])))
	lB = Fn4932(m, tL+800608, Eg, a8A, Eg, a8B, a8C, a8D)
	a = m.M
	if lB == Eg {
		goto ny
	}
	a8E = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lB)+76)) = jb
	tM = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < tM {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(jb))) = tM + 1
	if tM == 1073741823 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(jb))) = tM
	if tM != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, jb)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	a8F = m.G1
	a8G = *(*int32)(unsafe.Add(a, uint32(a8F)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lB
	lC = Fn4931(m, a8G, b+52, -2147483647)
	a = m.M
	akO = *(*int32)(unsafe.Add(a, uint32(lB)))
	if 1073741823 < akO {
		goto nz
	}
	akP = akO + -1
	*(*int32)(unsafe.Add(a, uint32(lB))) = akP
	if akP != 0 {
		goto nz
	}
	m.Env.X_Py_Dealloc(m, lB)
	a = m.M
nz:
	if lC != 0 {
		goto wB
	}
	aZ = d
	a0 = c
	a1 = 538
	goto r
ny:
	ak = 0
	al = d
	am = c
	an = jb
	ao = 538
	goto g
wB:
	a8H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8I = m.G9
	a8J = m.G1
	akQ = *(*int32)(unsafe.Add(a, uint32(a8J)+uint32(_consts[443])))
	if a8H != a8I {
		goto wC
	}
	a8K = m.Env.PyDict_SetItem(m, c, akQ, lC)
	a = m.M
	akR = a8K
wD:
	akS = 0
	if akS <= akR {
		goto wE
	}
	aU = lC
	aV = akS
	aW = 538
	goto s
wC:
	a8L = m.Env.PyObject_SetItem(m, c, akQ, lC)
	a = m.M
	akR = a8L
	goto wD
wE:
	akT = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < akT {
		goto nA
	}
	akU = akT + -1
	*(*int32)(unsafe.Add(a, uint32(lC))) = akU
	if akU != 0 {
		goto nA
	}
	m.Env.X_Py_Dealloc(m, lC)
	a = m.M
nA:
	jc = m.Env.PyDict_New(m)
	a = m.M
	if jc == 0 {
		goto nB
	}
	akV = m.G1
	a8M = *(*int32)(unsafe.Add(a, uint32(akV)+uint32(_consts[250])))
	a8N = *(*int32)(unsafe.Add(a, uint32(akV)+uint32(_consts[251])))
	a8O = m.Env.PyDict_SetItem(m, jc, a8M, a8N)
	a = m.M
	if a8O < 0 {
		goto nC
	}
	tN = m.G1
	Eh = 0
	a8P = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[444])))
	a8Q = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[253])))
	a8R = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[1])))
	a8S = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[445])))
	lD = Fn4932(m, tN+800624, Eh, a8P, Eh, a8Q, a8R, a8S)
	a = m.M
	if lD == Eh {
		goto nC
	}
	a8T = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lD)+76)) = jc
	tO = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < tO {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(jc))) = tO + 1
	if tO == 1073741823 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(jc))) = tO
	if tO != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	a8U = m.G1
	a8V = *(*int32)(unsafe.Add(a, uint32(a8U)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lD
	lE = Fn4931(m, a8V, b+52, -2147483647)
	a = m.M
	akW = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < akW {
		goto nD
	}
	akX = akW + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = akX
	if akX != 0 {
		goto nD
	}
	m.Env.X_Py_Dealloc(m, lD)
	a = m.M
nD:
	if lE == 0 {
		goto nB
	}
	a8W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8X = m.G9
	a8Y = m.G1
	akY = *(*int32)(unsafe.Add(a, uint32(a8Y)+uint32(_consts[446])))
	if a8W != a8X {
		goto wF
	}
	a8Z = m.Env.PyDict_SetItem(m, c, akY, lE)
	a = m.M
	akZ = a8Z
wG:
	ak0 = 0
	if ak0 <= akZ {
		goto wH
	}
	aU = lE
	aV = ak0
	aW = 542
	goto s
nB:
	u = d
	v = c
	w = 542
	goto c
nC:
	mI = 0
	N = e
	O = b
	P = mI
	Q = mI
	R = jc
	S = mI
	T = d
	U = c
	V = mI
	W = 542
	X = mI
	Y = mI
	Z = mI
	goto e
wF:
	a80 = m.Env.PyObject_SetItem(m, c, akY, lE)
	a = m.M
	akZ = a80
	goto wG
wH:
	ak1 = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < ak1 {
		goto nE
	}
	ak2 = ak1 + -1
	*(*int32)(unsafe.Add(a, uint32(lE))) = ak2
	if ak2 != 0 {
		goto nE
	}
	m.Env.X_Py_Dealloc(m, lE)
	a = m.M
nE:
	ek = m.Env.PyDict_New(m)
	a = m.M
	if ek == 0 {
		u = d
		v = c
		w = 548
		goto c
	}
	ak3 = m.G1
	a81 = *(*int32)(unsafe.Add(a, uint32(ak3)+uint32(_consts[447])))
	a82 = *(*int32)(unsafe.Add(a, uint32(ak3)+uint32(_consts[64])))
	a83 = m.Env.PyDict_SetItem(m, ek, a81, a82)
	a = m.M
	if a83 < 0 {
		goto bm
	}
	ak4 = m.G1
	a84 = *(*int32)(unsafe.Add(a, uint32(ak4)+uint32(_consts[250])))
	a85 = *(*int32)(unsafe.Add(a, uint32(ak4)+uint32(_consts[82])))
	a86 = m.Env.PyDict_SetItem(m, ek, a84, a85)
	a = m.M
	if a86 < 0 {
		goto bm
	}
	tP = m.G1
	Ei = 0
	a87 = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[448])))
	a88 = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[253])))
	a89 = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[1])))
	a9a = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[449])))
	el = Fn4932(m, tP+800640, Ei, a87, Ei, a88, a89, a9a)
	a = m.M
	if el == Ei {
		goto bm
	}
	a9b = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(el)+76)) = ek
	tQ = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < tQ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = tQ + 1
	if tQ == 1073741823 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = tQ
	if tQ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bn:
	a9c = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9d = m.G9
	a9e = m.G1
	ak5 = *(*int32)(unsafe.Add(a, uint32(a9e)+uint32(_consts[450])))
	if a9c != a9d {
		goto wI
	}
	a9f = m.Env.PyDict_SetItem(m, c, ak5, el)
	a = m.M
	ak6 = a9f
wJ:
	if 0 <= ak6 {
		goto wK
	}
	ak = 0
	al = d
	am = c
	an = el
	ao = 548
	goto g
bm:
	a6 = ek
	a7 = 548
	goto v
wI:
	a9g = m.Env.PyObject_SetItem(m, c, ak5, el)
	a = m.M
	ak6 = a9g
	goto wJ
wK:
	ak7 = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < ak7 {
		goto nF
	}
	ak8 = ak7 + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = ak8
	if ak8 != 0 {
		goto nF
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
nF:
	cg = m.Env.PyDict_New(m)
	a = m.M
	if cg == 0 {
		u = d
		v = c
		w = 551
		goto c
	}
	ak9 = m.G1
	a9h = *(*int32)(unsafe.Add(a, uint32(ak9)+uint32(_consts[451])))
	a9i = *(*int32)(unsafe.Add(a, uint32(ak9)+uint32(_consts[64])))
	a9j = m.Env.PyDict_SetItem(m, cg, a9h, a9i)
	a = m.M
	if a9j < 0 {
		goto bo
	}
	ala = m.G1
	a9k = *(*int32)(unsafe.Add(a, uint32(ala)+uint32(_consts[452])))
	a9l = *(*int32)(unsafe.Add(a, uint32(ala)+uint32(_consts[64])))
	a9m = m.Env.PyDict_SetItem(m, cg, a9k, a9l)
	a = m.M
	if a9m < 0 {
		goto bo
	}
	alb = m.G1
	a9n = *(*int32)(unsafe.Add(a, uint32(alb)+uint32(_consts[250])))
	a9o = *(*int32)(unsafe.Add(a, uint32(alb)+uint32(_consts[82])))
	a9p = m.Env.PyDict_SetItem(m, cg, a9n, a9o)
	a = m.M
	if a9p < 0 {
		goto bo
	}
	tR = m.G1
	alc = 0
	a9q = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[453])))
	a9r = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[253])))
	a9s = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[1])))
	a9t = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[454])))
	em = Fn4932(m, tR+800656, alc, a9q, alc, a9r, a9s, a9t)
	a = m.M
	if em != 0 {
		goto wL
	}
	ak = 0
	al = d
	am = c
	an = cg
	ao = 551
	goto g
bo:
	ak = 0
	al = d
	am = c
	an = cg
	ao = 551
	goto g
wL:
	a9u = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(em)+76)) = cg
	tS = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < tS {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = tS + 1
	if tS == 1073741823 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = tS
	if tS != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bp:
	a9v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9w = m.G9
	a9x = m.G1
	ald = *(*int32)(unsafe.Add(a, uint32(a9x)+uint32(_consts[455])))
	if a9v != a9w {
		goto wM
	}
	a9y = m.Env.PyDict_SetItem(m, c, ald, em)
	a = m.M
	ale = a9y
wN:
	alf = 0
	if alf <= ale {
		goto wO
	}
	aU = em
	aV = alf
	aW = 551
	goto s
wM:
	a9z = m.Env.PyObject_SetItem(m, c, ald, em)
	a = m.M
	ale = a9z
	goto wN
wO:
	alg = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < alg {
		goto nG
	}
	alh = alg + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = alh
	if alh != 0 {
		goto nG
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
nG:
	c6 = m.Env.PyDict_New(m)
	a = m.M
	if c6 == 0 {
		u = d
		v = c
		w = 554
		goto c
	}
	ali = m.G1
	a9A = *(*int32)(unsafe.Add(a, uint32(ali)+uint32(_consts[451])))
	a9B = *(*int32)(unsafe.Add(a, uint32(ali)+uint32(_consts[64])))
	a9C = m.Env.PyDict_SetItem(m, c6, a9A, a9B)
	a = m.M
	if a9C < 0 {
		goto as
	}
	alj = m.G1
	a9D = *(*int32)(unsafe.Add(a, uint32(alj)+uint32(_consts[452])))
	a9E = *(*int32)(unsafe.Add(a, uint32(alj)+uint32(_consts[64])))
	a9F = m.Env.PyDict_SetItem(m, c6, a9D, a9E)
	a = m.M
	if a9F < 0 {
		goto as
	}
	alk = m.G1
	a9G = *(*int32)(unsafe.Add(a, uint32(alk)+uint32(_consts[250])))
	a9H = *(*int32)(unsafe.Add(a, uint32(alk)+uint32(_consts[82])))
	a9I = m.Env.PyDict_SetItem(m, c6, a9G, a9H)
	a = m.M
	if a9I < 0 {
		goto as
	}
	tT = m.G1
	Ej = 0
	a9J = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[456])))
	a9K = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[253])))
	a9L = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[1])))
	a9M = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[457])))
	en = Fn4932(m, tT+800672, Ej, a9J, Ej, a9K, a9L, a9M)
	a = m.M
	if en == Ej {
		goto as
	}
	a9N = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(en)+76)) = c6
	tU = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < tU {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = tU + 1
	if tU == 1073741823 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = tU
	if tU != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bq:
	a9O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9P = m.G9
	a9Q = m.G1
	all = *(*int32)(unsafe.Add(a, uint32(a9Q)+uint32(_consts[458])))
	if a9O != a9P {
		goto wP
	}
	a9R = m.Env.PyDict_SetItem(m, c, all, en)
	a = m.M
	alm = a9R
wQ:
	if 0 <= alm {
		goto wR
	}
	ak = 0
	al = d
	am = c
	an = en
	ao = 554
	goto g
as:
	a6 = c6
	a7 = 554
	goto v
wP:
	a9S = m.Env.PyObject_SetItem(m, c, all, en)
	a = m.M
	alm = a9S
	goto wQ
wR:
	aln = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < aln {
		goto nH
	}
	alo = aln + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = alo
	if alo != 0 {
		goto nH
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
nH:
	ch = m.Env.PyDict_New(m)
	a = m.M
	if ch == 0 {
		u = d
		v = c
		w = 557
		goto c
	}
	alp = m.G1
	a9T = *(*int32)(unsafe.Add(a, uint32(alp)+uint32(_consts[451])))
	a9U = *(*int32)(unsafe.Add(a, uint32(alp)+uint32(_consts[64])))
	a9V = m.Env.PyDict_SetItem(m, ch, a9T, a9U)
	a = m.M
	if a9V < 0 {
		goto br
	}
	alq = m.G1
	a9W = *(*int32)(unsafe.Add(a, uint32(alq)+uint32(_consts[452])))
	a9X = *(*int32)(unsafe.Add(a, uint32(alq)+uint32(_consts[64])))
	a9Y = m.Env.PyDict_SetItem(m, ch, a9W, a9X)
	a = m.M
	if a9Y < 0 {
		goto br
	}
	alr = m.G1
	a9Z = *(*int32)(unsafe.Add(a, uint32(alr)+uint32(_consts[250])))
	a90 = *(*int32)(unsafe.Add(a, uint32(alr)+uint32(_consts[82])))
	a91 = m.Env.PyDict_SetItem(m, ch, a9Z, a90)
	a = m.M
	if a91 < 0 {
		goto br
	}
	tV = m.G1
	als = 0
	a92 = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[459])))
	a93 = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[253])))
	a94 = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[1])))
	a95 = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[460])))
	eo = Fn4932(m, tV+800688, als, a92, als, a93, a94, a95)
	a = m.M
	if eo != 0 {
		goto wS
	}
	ak = 0
	al = d
	am = c
	an = ch
	ao = 557
	goto g
br:
	ak = 0
	al = d
	am = c
	an = ch
	ao = 557
	goto g
wS:
	a96 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eo)+76)) = ch
	tW = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < tW {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = tW + 1
	if tW == 1073741823 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = tW
	if tW != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bs:
	a97 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a98 = m.G9
	a99 = m.G1
	alt = *(*int32)(unsafe.Add(a, uint32(a99)+uint32(_consts[461])))
	if a97 != a98 {
		goto wT
	}
	baa = m.Env.PyDict_SetItem(m, c, alt, eo)
	a = m.M
	alu = baa
wU:
	alv = 0
	if alv <= alu {
		goto wV
	}
	aU = eo
	aV = alv
	aW = 557
	goto s
wT:
	bab = m.Env.PyObject_SetItem(m, c, alt, eo)
	a = m.M
	alu = bab
	goto wU
wV:
	alw = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < alw {
		goto nI
	}
	alx = alw + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = alx
	if alx != 0 {
		goto nI
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
nI:
	ep = m.Env.PyDict_New(m)
	a = m.M
	if ep == 0 {
		u = d
		v = c
		w = 560
		goto c
	}
	aly = m.G1
	bac = *(*int32)(unsafe.Add(a, uint32(aly)+uint32(_consts[451])))
	bad = *(*int32)(unsafe.Add(a, uint32(aly)+uint32(_consts[64])))
	bae = m.Env.PyDict_SetItem(m, ep, bac, bad)
	a = m.M
	if bae < 0 {
		goto bt
	}
	alz = m.G1
	baf = *(*int32)(unsafe.Add(a, uint32(alz)+uint32(_consts[250])))
	bag = *(*int32)(unsafe.Add(a, uint32(alz)+uint32(_consts[82])))
	bah = m.Env.PyDict_SetItem(m, ep, baf, bag)
	a = m.M
	if bah < 0 {
		goto bt
	}
	tX = m.G1
	Ek = 0
	bai = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[462])))
	baj = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[253])))
	bak = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[1])))
	bal = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[463])))
	eq = Fn4932(m, tX+800704, Ek, bai, Ek, baj, bak, bal)
	a = m.M
	if eq == Ek {
		goto bt
	}
	bam = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eq)+76)) = ep
	tY = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < tY {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = tY + 1
	if tY == 1073741823 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = tY
	if tY != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
bu:
	ban = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bao = m.G9
	bap = m.G1
	alA = *(*int32)(unsafe.Add(a, uint32(bap)+uint32(_consts[464])))
	if ban != bao {
		goto wW
	}
	baq = m.Env.PyDict_SetItem(m, c, alA, eq)
	a = m.M
	alB = baq
wX:
	if 0 <= alB {
		goto wY
	}
	ak = 0
	al = d
	am = c
	an = eq
	ao = 560
	goto g
bt:
	a6 = ep
	a7 = 560
	goto v
wW:
	bar = m.Env.PyObject_SetItem(m, c, alA, eq)
	a = m.M
	alB = bar
	goto wX
wY:
	alC = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < alC {
		goto nJ
	}
	alD = alC + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = alD
	if alD != 0 {
		goto nJ
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
nJ:
	c7 = m.Env.PyDict_New(m)
	a = m.M
	if c7 == 0 {
		u = d
		v = c
		w = 563
		goto c
	}
	alE = m.G1
	bas = *(*int32)(unsafe.Add(a, uint32(alE)+uint32(_consts[447])))
	bat = *(*int32)(unsafe.Add(a, uint32(alE)+uint32(_consts[64])))
	bau = m.Env.PyDict_SetItem(m, c7, bas, bat)
	a = m.M
	if bau < 0 {
		goto nK
	}
	alF = m.G1
	bav = *(*int32)(unsafe.Add(a, uint32(alF)+uint32(_consts[250])))
	baw = *(*int32)(unsafe.Add(a, uint32(alF)+uint32(_consts[82])))
	bax = m.Env.PyDict_SetItem(m, c7, bav, baw)
	a = m.M
	if bax < 0 {
		goto nK
	}
	tZ = m.G1
	alG = 0
	bay = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[465])))
	baz = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[253])))
	baA = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[1])))
	baB = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[466])))
	er = Fn4932(m, tZ+800720, alG, bay, alG, baz, baA, baB)
	a = m.M
	if er != 0 {
		goto wZ
	}
	ak = 0
	al = d
	am = c
	an = c7
	ao = 563
	goto g
nK:
	ak = 0
	al = d
	am = c
	an = c7
	ao = 563
	goto g
wZ:
	baC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+76)) = c7
	t0 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < t0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = t0 + 1
	if t0 == 1073741823 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = t0
	if t0 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
bv:
	baD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	baE = m.G9
	baF = m.G1
	alH = *(*int32)(unsafe.Add(a, uint32(baF)+uint32(_consts[467])))
	if baD != baE {
		goto w0
	}
	baG = m.Env.PyDict_SetItem(m, c, alH, er)
	a = m.M
	alI = baG
w1:
	alJ = 0
	if alJ <= alI {
		goto w2
	}
	aU = er
	aV = alJ
	aW = 563
	goto s
w0:
	baH = m.Env.PyObject_SetItem(m, c, alH, er)
	a = m.M
	alI = baH
	goto w1
w2:
	alK = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < alK {
		goto nL
	}
	alL = alK + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = alL
	if alL != 0 {
		goto nL
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
nL:
	es = m.Env.PyDict_New(m)
	a = m.M
	if es == 0 {
		u = d
		v = c
		w = 566
		goto c
	}
	alM = m.G1
	baI = *(*int32)(unsafe.Add(a, uint32(alM)+uint32(_consts[447])))
	baJ = *(*int32)(unsafe.Add(a, uint32(alM)+uint32(_consts[64])))
	baK = m.Env.PyDict_SetItem(m, es, baI, baJ)
	a = m.M
	if baK < 0 {
		goto bw
	}
	alN = m.G1
	baL = *(*int32)(unsafe.Add(a, uint32(alN)+uint32(_consts[250])))
	baM = *(*int32)(unsafe.Add(a, uint32(alN)+uint32(_consts[82])))
	baN = m.Env.PyDict_SetItem(m, es, baL, baM)
	a = m.M
	if baN < 0 {
		goto bw
	}
	t1 = m.G1
	El = 0
	baO = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[468])))
	baP = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[253])))
	baQ = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[1])))
	baR = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[469])))
	et = Fn4932(m, t1+800736, El, baO, El, baP, baQ, baR)
	a = m.M
	if et == El {
		goto bw
	}
	baS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(et)+76)) = es
	t2 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < t2 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = t2 + 1
	if t2 == 1073741823 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = t2
	if t2 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
bx:
	baT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	baU = m.G9
	baV = m.G1
	alO = *(*int32)(unsafe.Add(a, uint32(baV)+uint32(_consts[470])))
	if baT != baU {
		goto w3
	}
	baW = m.Env.PyDict_SetItem(m, c, alO, et)
	a = m.M
	alP = baW
w4:
	if 0 <= alP {
		goto w5
	}
	ak = 0
	al = d
	am = c
	an = et
	ao = 566
	goto g
bw:
	a6 = es
	a7 = 566
	goto v
w3:
	baX = m.Env.PyObject_SetItem(m, c, alO, et)
	a = m.M
	alP = baX
	goto w4
w5:
	alQ = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < alQ {
		goto nM
	}
	alR = alQ + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = alR
	if alR != 0 {
		goto nM
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
nM:
	c8 = m.Env.PyDict_New(m)
	a = m.M
	if c8 == 0 {
		u = d
		v = c
		w = 569
		goto c
	}
	alS = m.G1
	baY = *(*int32)(unsafe.Add(a, uint32(alS)+uint32(_consts[471])))
	baZ = *(*int32)(unsafe.Add(a, uint32(alS)+uint32(_consts[472])))
	ba0 = m.Env.PyDict_SetItem(m, c8, baY, baZ)
	a = m.M
	if ba0 < 0 {
		goto nN
	}
	alT = m.G1
	ba1 = *(*int32)(unsafe.Add(a, uint32(alT)+uint32(_consts[250])))
	ba2 = *(*int32)(unsafe.Add(a, uint32(alT)+uint32(_consts[82])))
	ba3 = m.Env.PyDict_SetItem(m, c8, ba1, ba2)
	a = m.M
	if ba3 < 0 {
		goto nN
	}
	t3 = m.G1
	alU = 0
	ba4 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[473])))
	ba5 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[253])))
	ba6 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[1])))
	ba7 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[474])))
	eu = Fn4932(m, t3+800752, alU, ba4, alU, ba5, ba6, ba7)
	a = m.M
	if eu != 0 {
		goto w6
	}
	ak = 0
	al = d
	am = c
	an = c8
	ao = 569
	goto g
nN:
	ak = 0
	al = d
	am = c
	an = c8
	ao = 569
	goto g
w6:
	ba8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eu)+76)) = c8
	t4 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < t4 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = t4 + 1
	if t4 == 1073741823 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = t4
	if t4 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
by:
	ba9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bba = m.G9
	bbb = m.G1
	alV = *(*int32)(unsafe.Add(a, uint32(bbb)+uint32(_consts[475])))
	if ba9 != bba {
		goto w7
	}
	bbc = m.Env.PyDict_SetItem(m, c, alV, eu)
	a = m.M
	alW = bbc
w8:
	alX = 0
	if alX <= alW {
		goto w9
	}
	aU = eu
	aV = alX
	aW = 569
	goto s
w7:
	bbd = m.Env.PyObject_SetItem(m, c, alV, eu)
	a = m.M
	alW = bbd
	goto w8
w9:
	alY = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < alY {
		goto nO
	}
	alZ = alY + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = alZ
	if alZ != 0 {
		goto nO
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
nO:
	ev = m.Env.PyDict_New(m)
	a = m.M
	if ev == 0 {
		u = d
		v = c
		w = 638
		goto c
	}
	al0 = m.G1
	bbe = *(*int32)(unsafe.Add(a, uint32(al0)+uint32(_consts[304])))
	bbf = *(*int32)(unsafe.Add(a, uint32(al0)+uint32(_consts[64])))
	bbg = m.Env.PyDict_SetItem(m, ev, bbe, bbf)
	a = m.M
	if bbg < 0 {
		goto bz
	}
	al1 = m.G1
	bbh = *(*int32)(unsafe.Add(a, uint32(al1)+uint32(_consts[250])))
	bbi = *(*int32)(unsafe.Add(a, uint32(al1)+uint32(_consts[82])))
	bbj = m.Env.PyDict_SetItem(m, ev, bbh, bbi)
	a = m.M
	if bbj < 0 {
		goto bz
	}
	t5 = m.G1
	Em = 0
	bbk = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[476])))
	bbl = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[253])))
	bbm = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[1])))
	bbn = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[477])))
	ew = Fn4932(m, t5+800768, Em, bbk, Em, bbl, bbm, bbn)
	a = m.M
	if ew == Em {
		goto bz
	}
	bbo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ew)+76)) = ev
	t6 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < t6 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = t6 + 1
	if t6 == 1073741823 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = t6
	if t6 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
bA:
	bbp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bbq = m.G9
	bbr = m.G1
	al2 = *(*int32)(unsafe.Add(a, uint32(bbr)+uint32(_consts[478])))
	if bbp != bbq {
		goto xa
	}
	bbs = m.Env.PyDict_SetItem(m, c, al2, ew)
	a = m.M
	al3 = bbs
xb:
	if 0 <= al3 {
		goto xc
	}
	ak = 0
	al = d
	am = c
	an = ew
	ao = 638
	goto g
bz:
	a6 = ev
	a7 = 638
	goto v
xa:
	bbt = m.Env.PyObject_SetItem(m, c, al2, ew)
	a = m.M
	al3 = bbt
	goto xb
xc:
	al4 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < al4 {
		goto nP
	}
	al5 = al4 + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = al5
	if al5 != 0 {
		goto nP
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
nP:
	ci = m.Env.PyDict_New(m)
	a = m.M
	if ci == 0 {
		u = d
		v = c
		w = 671
		goto c
	}
	al6 = m.G1
	bbu = *(*int32)(unsafe.Add(a, uint32(al6)+uint32(_consts[304])))
	bbv = *(*int32)(unsafe.Add(a, uint32(al6)+uint32(_consts[64])))
	bbw = m.Env.PyDict_SetItem(m, ci, bbu, bbv)
	a = m.M
	if bbw < 0 {
		goto bB
	}
	al7 = m.G1
	bbx = *(*int32)(unsafe.Add(a, uint32(al7)+uint32(_consts[479])))
	bby = *(*int32)(unsafe.Add(a, uint32(al7)+uint32(_consts[64])))
	bbz = m.Env.PyDict_SetItem(m, ci, bbx, bby)
	a = m.M
	if bbz < 0 {
		goto bB
	}
	al8 = m.G1
	bbA = *(*int32)(unsafe.Add(a, uint32(al8)+uint32(_consts[250])))
	bbB = *(*int32)(unsafe.Add(a, uint32(al8)+uint32(_consts[82])))
	bbC = m.Env.PyDict_SetItem(m, ci, bbA, bbB)
	a = m.M
	if bbC < 0 {
		goto bB
	}
	t7 = m.G1
	al9 = 0
	bbD = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[480])))
	bbE = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[253])))
	bbF = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[1])))
	bbG = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[481])))
	ex = Fn4932(m, t7+800784, al9, bbD, al9, bbE, bbF, bbG)
	a = m.M
	if ex != 0 {
		goto xd
	}
	ak = 0
	al = d
	am = c
	an = ci
	ao = 671
	goto g
bB:
	ak = 0
	al = d
	am = c
	an = ci
	ao = 671
	goto g
xd:
	bbH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ex)+76)) = ci
	t8 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < t8 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = t8 + 1
	if t8 == 1073741823 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = t8
	if t8 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bC:
	bbI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bbJ = m.G9
	bbK = m.G1
	ama = *(*int32)(unsafe.Add(a, uint32(bbK)+uint32(_consts[482])))
	if bbI != bbJ {
		goto xe
	}
	bbL = m.Env.PyDict_SetItem(m, c, ama, ex)
	a = m.M
	amb = bbL
xf:
	amc = 0
	if amc <= amb {
		goto xg
	}
	aU = ex
	aV = amc
	aW = 671
	goto s
xe:
	bbM = m.Env.PyObject_SetItem(m, c, ama, ex)
	a = m.M
	amb = bbM
	goto xf
xg:
	amd = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < amd {
		goto nQ
	}
	ame = amd + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = ame
	if ame != 0 {
		goto nQ
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
nQ:
	ey = m.Env.PyDict_New(m)
	a = m.M
	if ey == 0 {
		u = d
		v = c
		w = 729
		goto c
	}
	amf = m.G1
	bbN = *(*int32)(unsafe.Add(a, uint32(amf)+uint32(_consts[447])))
	bbO = *(*int32)(unsafe.Add(a, uint32(amf)+uint32(_consts[64])))
	bbP = m.Env.PyDict_SetItem(m, ey, bbN, bbO)
	a = m.M
	if bbP < 0 {
		goto bD
	}
	amg = m.G1
	bbQ = *(*int32)(unsafe.Add(a, uint32(amg)+uint32(_consts[250])))
	bbR = *(*int32)(unsafe.Add(a, uint32(amg)+uint32(_consts[82])))
	bbS = m.Env.PyDict_SetItem(m, ey, bbQ, bbR)
	a = m.M
	if bbS < 0 {
		goto bD
	}
	t9 = m.G1
	En = 0
	bbT = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[483])))
	bbU = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[253])))
	bbV = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[1])))
	bbW = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[484])))
	ez = Fn4932(m, t9+800800, En, bbT, En, bbU, bbV, bbW)
	a = m.M
	if ez == En {
		goto bD
	}
	bbX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ez)+76)) = ey
	ua = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < ua {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = ua + 1
	if ua == 1073741823 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = ua
	if ua != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
bE:
	bbY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bbZ = m.G9
	bb0 = m.G1
	amh = *(*int32)(unsafe.Add(a, uint32(bb0)+uint32(_consts[485])))
	if bbY != bbZ {
		goto xh
	}
	bb1 = m.Env.PyDict_SetItem(m, c, amh, ez)
	a = m.M
	ami = bb1
xi:
	if 0 <= ami {
		goto xj
	}
	ak = 0
	al = d
	am = c
	an = ez
	ao = 729
	goto g
bD:
	a6 = ey
	a7 = 729
	goto v
xh:
	bb2 = m.Env.PyObject_SetItem(m, c, amh, ez)
	a = m.M
	ami = bb2
	goto xi
xj:
	amj = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < amj {
		goto nR
	}
	amk = amj + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = amk
	if amk != 0 {
		goto nR
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
nR:
	bR = m.Env.PyDict_New(m)
	a = m.M
	if bR == 0 {
		u = d
		v = c
		w = 732
		goto c
	}
	aml = m.G1
	bb3 = *(*int32)(unsafe.Add(a, uint32(aml)+uint32(_consts[304])))
	bb4 = *(*int32)(unsafe.Add(a, uint32(aml)+uint32(_consts[64])))
	bb5 = m.Env.PyDict_SetItem(m, bR, bb3, bb4)
	a = m.M
	if bb5 < 0 {
		goto at
	}
	amm = m.G1
	bb6 = *(*int32)(unsafe.Add(a, uint32(amm)+uint32(_consts[451])))
	bb7 = *(*int32)(unsafe.Add(a, uint32(amm)+uint32(_consts[64])))
	bb8 = m.Env.PyDict_SetItem(m, bR, bb6, bb7)
	a = m.M
	if bb8 < 0 {
		goto at
	}
	amn = m.G1
	bb9 = *(*int32)(unsafe.Add(a, uint32(amn)+uint32(_consts[452])))
	bca = *(*int32)(unsafe.Add(a, uint32(amn)+uint32(_consts[64])))
	bcb = m.Env.PyDict_SetItem(m, bR, bb9, bca)
	a = m.M
	if bcb < 0 {
		goto at
	}
	amo = m.G1
	bcc = *(*int32)(unsafe.Add(a, uint32(amo)+uint32(_consts[250])))
	bcd = *(*int32)(unsafe.Add(a, uint32(amo)+uint32(_consts[82])))
	bce = m.Env.PyDict_SetItem(m, bR, bcc, bcd)
	a = m.M
	if bce < 0 {
		goto at
	}
	ub = m.G1
	amp = 0
	bcf = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[486])))
	bcg = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[253])))
	bch = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[1])))
	bci = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[487])))
	eA = Fn4932(m, ub+800816, amp, bcf, amp, bcg, bch, bci)
	a = m.M
	if eA != 0 {
		goto xk
	}
	ak = 0
	al = d
	am = c
	an = bR
	ao = 732
	goto g
at:
	ak = 0
	al = d
	am = c
	an = bR
	ao = 732
	goto g
xk:
	bcj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eA)+76)) = bR
	uc = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < uc {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = uc + 1
	if uc == 1073741823 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = uc
	if uc != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bF:
	bck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bcl = m.G9
	bcm = m.G1
	amq = *(*int32)(unsafe.Add(a, uint32(bcm)+uint32(_consts[488])))
	if bck != bcl {
		goto xl
	}
	bcn = m.Env.PyDict_SetItem(m, c, amq, eA)
	a = m.M
	amr = bcn
xm:
	ams = 0
	if ams <= amr {
		goto xn
	}
	aU = eA
	aV = ams
	aW = 732
	goto s
xl:
	bco = m.Env.PyObject_SetItem(m, c, amq, eA)
	a = m.M
	amr = bco
	goto xm
xn:
	amt = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < amt {
		goto nS
	}
	amu = amt + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = amu
	if amu != 0 {
		goto nS
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
nS:
	eB = m.Env.PyDict_New(m)
	a = m.M
	if eB == 0 {
		u = d
		v = c
		w = 778
		goto c
	}
	amv = m.G1
	bcp = *(*int32)(unsafe.Add(a, uint32(amv)+uint32(_consts[304])))
	bcq = *(*int32)(unsafe.Add(a, uint32(amv)+uint32(_consts[64])))
	bcr = m.Env.PyDict_SetItem(m, eB, bcp, bcq)
	a = m.M
	if bcr < 0 {
		goto bG
	}
	amw = m.G1
	bcs = *(*int32)(unsafe.Add(a, uint32(amw)+uint32(_consts[250])))
	bct = *(*int32)(unsafe.Add(a, uint32(amw)+uint32(_consts[82])))
	bcu = m.Env.PyDict_SetItem(m, eB, bcs, bct)
	a = m.M
	if bcu < 0 {
		goto bG
	}
	ud = m.G1
	Eo = 0
	bcv = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[489])))
	bcw = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[253])))
	bcx = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[1])))
	bcy = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[490])))
	eC = Fn4932(m, ud+800832, Eo, bcv, Eo, bcw, bcx, bcy)
	a = m.M
	if eC == Eo {
		goto bG
	}
	bcz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eC)+76)) = eB
	ue = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < ue {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = ue + 1
	if ue == 1073741823 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = ue
	if ue != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
bH:
	bcA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bcB = m.G9
	bcC = m.G1
	amx = *(*int32)(unsafe.Add(a, uint32(bcC)+uint32(_consts[491])))
	if bcA != bcB {
		goto xo
	}
	bcD = m.Env.PyDict_SetItem(m, c, amx, eC)
	a = m.M
	amy = bcD
xp:
	if 0 <= amy {
		goto xq
	}
	ak = 0
	al = d
	am = c
	an = eC
	ao = 778
	goto g
bG:
	a6 = eB
	a7 = 778
	goto v
xo:
	bcE = m.Env.PyObject_SetItem(m, c, amx, eC)
	a = m.M
	amy = bcE
	goto xp
xq:
	amz = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < amz {
		goto nT
	}
	amA = amz + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = amA
	if amA != 0 {
		goto nT
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
nT:
	c9 = m.Env.PyDict_New(m)
	a = m.M
	if c9 == 0 {
		u = d
		v = c
		w = 790
		goto c
	}
	amB = m.G1
	bcF = *(*int32)(unsafe.Add(a, uint32(amB)+uint32(_consts[249])))
	bcG = *(*int32)(unsafe.Add(a, uint32(amB)+uint32(_consts[64])))
	bcH = m.Env.PyDict_SetItem(m, c9, bcF, bcG)
	a = m.M
	if bcH < 0 {
		goto nU
	}
	amC = m.G1
	bcI = *(*int32)(unsafe.Add(a, uint32(amC)+uint32(_consts[250])))
	bcJ = *(*int32)(unsafe.Add(a, uint32(amC)+uint32(_consts[82])))
	bcK = m.Env.PyDict_SetItem(m, c9, bcI, bcJ)
	a = m.M
	if bcK < 0 {
		goto nU
	}
	uf = m.G1
	amD = 0
	bcL = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[492])))
	bcM = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[253])))
	bcN = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[1])))
	bcO = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[493])))
	eD = Fn4932(m, uf+800848, amD, bcL, amD, bcM, bcN, bcO)
	a = m.M
	if eD != 0 {
		goto xr
	}
	ak = 0
	al = d
	am = c
	an = c9
	ao = 790
	goto g
nU:
	ak = 0
	al = d
	am = c
	an = c9
	ao = 790
	goto g
xr:
	bcP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eD)+76)) = c9
	ug = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ug {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = ug + 1
	if ug == 1073741823 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = ug
	if ug != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
bI:
	bcQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bcR = m.G9
	bcS = m.G1
	amE = *(*int32)(unsafe.Add(a, uint32(bcS)+uint32(_consts[494])))
	if bcQ != bcR {
		goto xs
	}
	bcT = m.Env.PyDict_SetItem(m, c, amE, eD)
	a = m.M
	amF = bcT
xt:
	amG = 0
	if amG <= amF {
		goto xu
	}
	aU = eD
	aV = amG
	aW = 790
	goto s
xs:
	bcU = m.Env.PyObject_SetItem(m, c, amE, eD)
	a = m.M
	amF = bcU
	goto xt
xu:
	amH = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < amH {
		goto nV
	}
	amI = amH + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = amI
	if amI != 0 {
		goto nV
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
nV:
	da = m.Env.PyDict_New(m)
	a = m.M
	if da == 0 {
		u = d
		v = c
		w = 801
		goto c
	}
	amJ = m.G1
	bcV = *(*int32)(unsafe.Add(a, uint32(amJ)+uint32(_consts[255])))
	bcW = *(*int32)(unsafe.Add(a, uint32(amJ)+uint32(_consts[82])))
	bcX = m.Env.PyDict_SetItem(m, da, bcV, bcW)
	a = m.M
	if bcX < 0 {
		goto au
	}
	amK = m.G1
	bcY = *(*int32)(unsafe.Add(a, uint32(amK)+uint32(_consts[495])))
	bcZ = *(*int32)(unsafe.Add(a, uint32(amK)+uint32(_consts[496])))
	bc0 = m.Env.PyDict_SetItem(m, da, bcY, bcZ)
	a = m.M
	if bc0 < 0 {
		goto au
	}
	amL = m.G1
	bc1 = *(*int32)(unsafe.Add(a, uint32(amL)+uint32(_consts[250])))
	bc2 = *(*int32)(unsafe.Add(a, uint32(amL)+uint32(_consts[82])))
	bc3 = m.Env.PyDict_SetItem(m, da, bc1, bc2)
	a = m.M
	if bc3 < 0 {
		goto au
	}
	uh = m.G1
	Ep = 0
	bc4 = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[497])))
	bc5 = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[253])))
	bc6 = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[1])))
	bc7 = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[498])))
	eE = Fn4932(m, uh+800864, Ep, bc4, Ep, bc5, bc6, bc7)
	a = m.M
	if eE == Ep {
		goto au
	}
	bc8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eE)+76)) = da
	ui = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < ui {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = ui + 1
	if ui == 1073741823 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = ui
	if ui != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
bJ:
	bc9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bda = m.G9
	bdb = m.G1
	amM = *(*int32)(unsafe.Add(a, uint32(bdb)+uint32(_consts[499])))
	if bc9 != bda {
		goto xv
	}
	bdc = m.Env.PyDict_SetItem(m, c, amM, eE)
	a = m.M
	amN = bdc
xw:
	if 0 <= amN {
		goto xx
	}
	ak = 0
	al = d
	am = c
	an = eE
	ao = 801
	goto g
au:
	a6 = da
	a7 = 801
	goto v
xv:
	bdd = m.Env.PyObject_SetItem(m, c, amM, eE)
	a = m.M
	amN = bdd
	goto xw
xx:
	amO = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < amO {
		goto nW
	}
	amP = amO + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = amP
	if amP != 0 {
		goto nW
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
nW:
	db = m.Env.PyDict_New(m)
	a = m.M
	if db == 0 {
		u = d
		v = c
		w = 820
		goto c
	}
	amQ = m.G1
	bde = *(*int32)(unsafe.Add(a, uint32(amQ)+uint32(_consts[255])))
	bdf = *(*int32)(unsafe.Add(a, uint32(amQ)+uint32(_consts[82])))
	bdg = m.Env.PyDict_SetItem(m, db, bde, bdf)
	a = m.M
	if bdg < 0 {
		goto nX
	}
	amR = m.G1
	bdh = *(*int32)(unsafe.Add(a, uint32(amR)+uint32(_consts[250])))
	bdi = *(*int32)(unsafe.Add(a, uint32(amR)+uint32(_consts[82])))
	bdj = m.Env.PyDict_SetItem(m, db, bdh, bdi)
	a = m.M
	if bdj < 0 {
		goto nX
	}
	uj = m.G1
	amS = 0
	bdk = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[500])))
	bdl = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[253])))
	bdm = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[1])))
	bdn = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[501])))
	eF = Fn4932(m, uj+800880, amS, bdk, amS, bdl, bdm, bdn)
	a = m.M
	if eF != 0 {
		goto xy
	}
	ak = 0
	al = d
	am = c
	an = db
	ao = 820
	goto g
nX:
	ak = 0
	al = d
	am = c
	an = db
	ao = 820
	goto g
xy:
	bdo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eF)+76)) = db
	uk = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < uk {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = uk + 1
	if uk == 1073741823 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = uk
	if uk != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
bK:
	bdp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bdq = m.G9
	bdr = m.G1
	amT = *(*int32)(unsafe.Add(a, uint32(bdr)+uint32(_consts[502])))
	if bdp != bdq {
		goto xz
	}
	bds = m.Env.PyDict_SetItem(m, c, amT, eF)
	a = m.M
	amU = bds
xA:
	amV = 0
	if amV <= amU {
		goto xB
	}
	aU = eF
	aV = amV
	aW = 820
	goto s
xz:
	bdt = m.Env.PyObject_SetItem(m, c, amT, eF)
	a = m.M
	amU = bdt
	goto xA
xB:
	amW = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < amW {
		goto nY
	}
	amX = amW + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = amX
	if amX != 0 {
		goto nY
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
nY:
	dc = m.Env.PyDict_New(m)
	a = m.M
	if dc == 0 {
		u = d
		v = c
		w = 823
		goto c
	}
	amY = m.G1
	bdu = *(*int32)(unsafe.Add(a, uint32(amY)+uint32(_consts[503])))
	bdv = *(*int32)(unsafe.Add(a, uint32(amY)+uint32(_consts[82])))
	bdw = m.Env.PyDict_SetItem(m, dc, bdu, bdv)
	a = m.M
	if bdw < 0 {
		goto av
	}
	amZ = m.G1
	bdx = *(*int32)(unsafe.Add(a, uint32(amZ)+uint32(_consts[504])))
	bdy = *(*int32)(unsafe.Add(a, uint32(amZ)+uint32(_consts[505])))
	bdz = m.Env.PyDict_SetItem(m, dc, bdx, bdy)
	a = m.M
	if bdz < 0 {
		goto av
	}
	am0 = m.G1
	bdA = *(*int32)(unsafe.Add(a, uint32(am0)+uint32(_consts[250])))
	bdB = *(*int32)(unsafe.Add(a, uint32(am0)+uint32(_consts[284])))
	bdC = m.Env.PyDict_SetItem(m, dc, bdA, bdB)
	a = m.M
	if bdC < 0 {
		goto av
	}
	ul = m.G1
	Eq = 0
	bdD = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[506])))
	bdE = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[253])))
	bdF = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[1])))
	bdG = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[507])))
	eG = Fn4932(m, ul+800896, Eq, bdD, Eq, bdE, bdF, bdG)
	a = m.M
	if eG == Eq {
		goto av
	}
	bdH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG)+76)) = dc
	um = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < um {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = um + 1
	if um == 1073741823 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = um
	if um != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bL:
	bdI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bdJ = m.G9
	bdK = m.G1
	am1 = *(*int32)(unsafe.Add(a, uint32(bdK)+uint32(_consts[508])))
	if bdI != bdJ {
		goto xC
	}
	bdL = m.Env.PyDict_SetItem(m, c, am1, eG)
	a = m.M
	am2 = bdL
xD:
	if 0 <= am2 {
		goto xE
	}
	ak = 0
	al = d
	am = c
	an = eG
	ao = 823
	goto g
av:
	a6 = dc
	a7 = 823
	goto v
xC:
	bdM = m.Env.PyObject_SetItem(m, c, am1, eG)
	a = m.M
	am2 = bdM
	goto xD
xE:
	am3 = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < am3 {
		goto nZ
	}
	am4 = am3 + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = am4
	if am4 != 0 {
		goto nZ
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
nZ:
	dd = m.Env.PyDict_New(m)
	a = m.M
	if dd == 0 {
		u = d
		v = c
		w = 834
		goto c
	}
	am5 = m.G1
	bdN = *(*int32)(unsafe.Add(a, uint32(am5)+uint32(_consts[249])))
	bdO = *(*int32)(unsafe.Add(a, uint32(am5)+uint32(_consts[64])))
	bdP = m.Env.PyDict_SetItem(m, dd, bdN, bdO)
	a = m.M
	if bdP < 0 {
		goto n0
	}
	am6 = m.G1
	bdQ = *(*int32)(unsafe.Add(a, uint32(am6)+uint32(_consts[250])))
	bdR = *(*int32)(unsafe.Add(a, uint32(am6)+uint32(_consts[292])))
	bdS = m.Env.PyDict_SetItem(m, dd, bdQ, bdR)
	a = m.M
	if bdS < 0 {
		goto n0
	}
	un = m.G1
	am7 = 0
	bdT = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[509])))
	bdU = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[253])))
	bdV = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[1])))
	bdW = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[510])))
	eH = Fn4932(m, un+800912, am7, bdT, am7, bdU, bdV, bdW)
	a = m.M
	if eH != 0 {
		goto xF
	}
	ak = 0
	al = d
	am = c
	an = dd
	ao = 834
	goto g
n0:
	ak = 0
	al = d
	am = c
	an = dd
	ao = 834
	goto g
xF:
	bdX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+76)) = dd
	uo = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < uo {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = uo + 1
	if uo == 1073741823 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = uo
	if uo != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
bM:
	bdY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bdZ = m.G9
	bd0 = m.G1
	am8 = *(*int32)(unsafe.Add(a, uint32(bd0)+uint32(_consts[511])))
	if bdY != bdZ {
		goto xG
	}
	bd1 = m.Env.PyDict_SetItem(m, c, am8, eH)
	a = m.M
	am9 = bd1
xH:
	ana = 0
	if ana <= am9 {
		goto xI
	}
	aU = eH
	aV = ana
	aW = 834
	goto s
xG:
	bd2 = m.Env.PyObject_SetItem(m, c, am8, eH)
	a = m.M
	am9 = bd2
	goto xH
xI:
	anb = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < anb {
		goto n1
	}
	anc = anb + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = anc
	if anc != 0 {
		goto n1
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
n1:
	eI = m.Env.PyDict_New(m)
	a = m.M
	if eI == 0 {
		u = d
		v = c
		w = 884
		goto c
	}
	and = m.G1
	bd3 = *(*int32)(unsafe.Add(a, uint32(and)+uint32(_consts[512])))
	bd4 = *(*int32)(unsafe.Add(a, uint32(and)+uint32(_consts[513])))
	bd5 = m.Env.PyDict_SetItem(m, eI, bd3, bd4)
	a = m.M
	if bd5 < 0 {
		goto bN
	}
	ane = m.G1
	bd6 = *(*int32)(unsafe.Add(a, uint32(ane)+uint32(_consts[250])))
	bd7 = *(*int32)(unsafe.Add(a, uint32(ane)+uint32(_consts[292])))
	bd8 = m.Env.PyDict_SetItem(m, eI, bd6, bd7)
	a = m.M
	if bd8 < 0 {
		goto bN
	}
	up = m.G1
	Er = 0
	bd9 = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[514])))
	bea = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[253])))
	beb = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[1])))
	bec = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[515])))
	eJ = Fn4932(m, up+800928, Er, bd9, Er, bea, beb, bec)
	a = m.M
	if eJ == Er {
		goto bN
	}
	bed = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eJ)+76)) = eI
	uq = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < uq {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = uq + 1
	if uq == 1073741823 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = uq
	if uq != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
bO:
	bee = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bef = m.G9
	beg = m.G1
	anf = *(*int32)(unsafe.Add(a, uint32(beg)+uint32(_consts[516])))
	if bee != bef {
		goto xJ
	}
	beh = m.Env.PyDict_SetItem(m, c, anf, eJ)
	a = m.M
	ang = beh
xK:
	if 0 <= ang {
		goto xL
	}
	ak = 0
	al = d
	am = c
	an = eJ
	ao = 884
	goto g
bN:
	a6 = eI
	a7 = 884
	goto v
xJ:
	bei = m.Env.PyObject_SetItem(m, c, anf, eJ)
	a = m.M
	ang = bei
	goto xK
xL:
	anh = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < anh {
		goto n2
	}
	ani = anh + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = ani
	if ani != 0 {
		goto n2
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
n2:
	de = m.Env.PyDict_New(m)
	a = m.M
	if de == 0 {
		u = d
		v = c
		w = 1025
		goto c
	}
	anj = m.G1
	bej = *(*int32)(unsafe.Add(a, uint32(anj)+uint32(_consts[249])))
	bek = *(*int32)(unsafe.Add(a, uint32(anj)+uint32(_consts[64])))
	bel = m.Env.PyDict_SetItem(m, de, bej, bek)
	a = m.M
	if bel < 0 {
		goto n3
	}
	ank = m.G1
	bem = *(*int32)(unsafe.Add(a, uint32(ank)+uint32(_consts[250])))
	ben = *(*int32)(unsafe.Add(a, uint32(ank)+uint32(_consts[64])))
	beo = m.Env.PyDict_SetItem(m, de, bem, ben)
	a = m.M
	if beo < 0 {
		goto n3
	}
	ur = m.G1
	anl = 0
	bep = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[517])))
	beq = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[253])))
	ber = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[1])))
	bes = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[518])))
	eK = Fn4932(m, ur+800944, anl, bep, anl, beq, ber, bes)
	a = m.M
	if eK != 0 {
		goto xM
	}
	ak = 0
	al = d
	am = c
	an = de
	ao = 1025
	goto g
n3:
	ak = 0
	al = d
	am = c
	an = de
	ao = 1025
	goto g
xM:
	bet = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eK)+76)) = de
	us = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < us {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = us + 1
	if us == 1073741823 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = us
	if us != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
bP:
	beu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bev = m.G9
	bew = m.G1
	anm = *(*int32)(unsafe.Add(a, uint32(bew)+uint32(_consts[519])))
	if beu != bev {
		goto xN
	}
	bex = m.Env.PyDict_SetItem(m, c, anm, eK)
	a = m.M
	ann = bex
xO:
	ano = 0
	if ano <= ann {
		goto xP
	}
	aU = eK
	aV = ano
	aW = 1025
	goto s
xN:
	bey = m.Env.PyObject_SetItem(m, c, anm, eK)
	a = m.M
	ann = bey
	goto xO
xP:
	anp = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < anp {
		goto n4
	}
	anq = anp + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = anq
	if anq != 0 {
		goto n4
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
n4:
	df = m.Env.PyDict_New(m)
	a = m.M
	if df == 0 {
		u = d
		v = c
		w = 1031
		goto c
	}
	anr = m.G1
	bez = *(*int32)(unsafe.Add(a, uint32(anr)+uint32(_consts[249])))
	beA = *(*int32)(unsafe.Add(a, uint32(anr)+uint32(_consts[64])))
	beB = m.Env.PyDict_SetItem(m, df, bez, beA)
	a = m.M
	if beB < 0 {
		goto aw
	}
	ans = m.G1
	beC = *(*int32)(unsafe.Add(a, uint32(ans)+uint32(_consts[520])))
	beD = *(*int32)(unsafe.Add(a, uint32(ans)+uint32(_consts[64])))
	beE = m.Env.PyDict_SetItem(m, df, beC, beD)
	a = m.M
	if beE < 0 {
		goto aw
	}
	ant = m.G1
	beF = *(*int32)(unsafe.Add(a, uint32(ant)+uint32(_consts[250])))
	beG = *(*int32)(unsafe.Add(a, uint32(ant)+uint32(_consts[521])))
	beH = m.Env.PyDict_SetItem(m, df, beF, beG)
	a = m.M
	if beH < 0 {
		goto aw
	}
	ut = m.G1
	Es = 0
	beI = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[522])))
	beJ = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[253])))
	beK = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[1])))
	beL = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[523])))
	eL = Fn4932(m, ut+800960, Es, beI, Es, beJ, beK, beL)
	a = m.M
	if eL == Es {
		goto aw
	}
	beM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eL)+76)) = df
	uu = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < uu {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = uu + 1
	if uu == 1073741823 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = uu
	if uu != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
bQ:
	beN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	beO = m.G9
	beP = m.G1
	anu = *(*int32)(unsafe.Add(a, uint32(beP)+uint32(_consts[524])))
	if beN != beO {
		goto xQ
	}
	beQ = m.Env.PyDict_SetItem(m, c, anu, eL)
	a = m.M
	anv = beQ
xR:
	if 0 <= anv {
		goto xS
	}
	ak = 0
	al = d
	am = c
	an = eL
	ao = 1031
	goto g
aw:
	a6 = df
	a7 = 1031
	goto v
xQ:
	beR = m.Env.PyObject_SetItem(m, c, anu, eL)
	a = m.M
	anv = beR
	goto xR
xS:
	anw = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < anw {
		goto n5
	}
	anx = anw + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = anx
	if anx != 0 {
		goto n5
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
n5:
	dg = m.Env.PyDict_New(m)
	a = m.M
	if dg == 0 {
		u = d
		v = c
		w = 1087
		goto c
	}
	anz = m.G1
	beS = *(*int32)(unsafe.Add(a, uint32(anz)+uint32(_consts[249])))
	beT = *(*int32)(unsafe.Add(a, uint32(anz)+uint32(_consts[64])))
	beU = m.Env.PyDict_SetItem(m, dg, beS, beT)
	a = m.M
	if beU < 0 {
		goto n6
	}
	anA = m.G1
	beV = *(*int32)(unsafe.Add(a, uint32(anA)+uint32(_consts[250])))
	beW = *(*int32)(unsafe.Add(a, uint32(anA)+uint32(_consts[64])))
	beX = m.Env.PyDict_SetItem(m, dg, beV, beW)
	a = m.M
	if beX < 0 {
		goto n6
	}
	uv = m.G1
	anB = 0
	beY = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[525])))
	beZ = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[253])))
	be0 = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[1])))
	be1 = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[526])))
	eM = Fn4932(m, uv+800976, anB, beY, anB, beZ, be0, be1)
	a = m.M
	if eM != 0 {
		goto xT
	}
	ak = 0
	al = d
	am = c
	an = dg
	ao = 1087
	goto g
n6:
	ak = 0
	al = d
	am = c
	an = dg
	ao = 1087
	goto g
xT:
	be2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eM)+76)) = dg
	uw = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < uw {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = uw + 1
	if uw == 1073741823 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = uw
	if uw != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bR:
	be3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be4 = m.G9
	be5 = m.G1
	anC = *(*int32)(unsafe.Add(a, uint32(be5)+uint32(_consts[527])))
	if be3 != be4 {
		goto xU
	}
	be6 = m.Env.PyDict_SetItem(m, c, anC, eM)
	a = m.M
	anD = be6
xV:
	anE = 0
	if anE <= anD {
		goto xW
	}
	aU = eM
	aV = anE
	aW = 1087
	goto s
xU:
	be7 = m.Env.PyObject_SetItem(m, c, anC, eM)
	a = m.M
	anD = be7
	goto xV
xW:
	anF = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < anF {
		goto n7
	}
	anG = anF + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = anG
	if anG != 0 {
		goto n7
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
n7:
	be8 = m.G1
	be9 = *(*int32)(unsafe.Add(a, uint32(be8)+uint32(_consts[71])))
	lF = Fn4925(m, be9)
	a = m.M
	if lF == 0 {
		aZ = d
		a0 = c
		a1 = 1109
		goto r
	}
	dh = m.Env.PyDict_New(m)
	a = m.M
	if dh == 0 {
		y4 = 0
		f = e
		g = b
		h = y4
		i = y4
		j = y4
		k = d
		l = c
		n = y4
		o = 1109
		p = lF
		goto a
	}
	anH = m.G1
	bfa = *(*int32)(unsafe.Add(a, uint32(anH)+uint32(_consts[249])))
	bfb = *(*int32)(unsafe.Add(a, uint32(anH)+uint32(_consts[64])))
	bfc = m.Env.PyDict_SetItem(m, dh, bfa, bfb)
	a = m.M
	if bfc < 0 {
		goto ax
	}
	anI = m.G1
	bfd = *(*int32)(unsafe.Add(a, uint32(anI)+uint32(_consts[528])))
	bfe = *(*int32)(unsafe.Add(a, uint32(anI)+uint32(_consts[529])))
	bff = m.Env.PyDict_SetItem(m, dh, bfd, bfe)
	a = m.M
	if bff < 0 {
		goto ax
	}
	anJ = m.G1
	bfg = *(*int32)(unsafe.Add(a, uint32(anJ)+uint32(_consts[250])))
	bfh = *(*int32)(unsafe.Add(a, uint32(anJ)+uint32(_consts[530])))
	bfi = m.Env.PyDict_SetItem(m, dh, bfg, bfh)
	a = m.M
	if bfi < 0 {
		goto ax
	}
	ux = m.G1
	Et = 0
	bfj = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[531])))
	bfk = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[253])))
	bfl = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[1])))
	bfm = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[532])))
	lG = Fn4932(m, ux+800992, Et, bfj, Et, bfk, bfl, bfm)
	a = m.M
	if lG == Et {
		goto ax
	}
	bfn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lG)+76)) = dh
	uy = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < uy {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = uy + 1
	if uy == 1073741823 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = uy
	if uy != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lG
	lH = Fn4931(m, lF, b+52, -2147483647)
	a = m.M
	anK = *(*int32)(unsafe.Add(a, uint32(lG)))
	if 1073741823 < anK {
		goto n8
	}
	anL = anK + -1
	*(*int32)(unsafe.Add(a, uint32(lG))) = anL
	if anL != 0 {
		goto n8
	}
	m.Env.X_Py_Dealloc(m, lG)
	a = m.M
n8:
	anM = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < anM {
		goto n9
	}
	anN = anM + -1
	*(*int32)(unsafe.Add(a, uint32(lF))) = anN
	if anN != 0 {
		goto n9
	}
	m.Env.X_Py_Dealloc(m, lF)
	a = m.M
n9:
	if lH != 0 {
		goto xX
	}
	u = d
	v = c
	w = 1109
	goto c
ax:
	qL = 0
	N = e
	O = b
	P = qL
	Q = qL
	R = dh
	S = qL
	T = d
	U = c
	V = qL
	W = 1109
	X = lF
	Y = qL
	Z = qL
	goto e
xX:
	bfo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bfp = m.G9
	bfq = m.G1
	anO = *(*int32)(unsafe.Add(a, uint32(bfq)+uint32(_consts[533])))
	if bfo != bfp {
		goto xY
	}
	bfr = m.Env.PyDict_SetItem(m, c, anO, lH)
	a = m.M
	anP = bfr
xZ:
	anQ = 0
	if anQ <= anP {
		goto x0
	}
	aU = lH
	aV = anQ
	aW = 1109
	goto s
xY:
	bfs = m.Env.PyObject_SetItem(m, c, anO, lH)
	a = m.M
	anP = bfs
	goto xZ
x0:
	anR = *(*int32)(unsafe.Add(a, uint32(lH)))
	if 1073741823 < anR {
		goto oa
	}
	anS = anR + -1
	*(*int32)(unsafe.Add(a, uint32(lH))) = anS
	if anS != 0 {
		goto oa
	}
	m.Env.X_Py_Dealloc(m, lH)
	a = m.M
oa:
	bft = m.G1
	bfu = *(*int32)(unsafe.Add(a, uint32(bft)+uint32(_consts[71])))
	qy = Fn4925(m, bfu)
	a = m.M
	if qy == 0 {
		aZ = d
		a0 = c
		a1 = 1112
		goto r
	}
	eN = m.Env.PyDict_New(m)
	a = m.M
	if eN != 0 {
		goto x1
	}
	anT = 0
	axp = anT
	axq = anT
	axr = 1112
x2:
	axs = 0
	f = e
	g = b
	h = axp
	i = qy
	j = axs
	k = d
	l = c
	n = axq
	o = axr
	p = axs
	goto a
x1:
	anU = m.G1
	bfv = *(*int32)(unsafe.Add(a, uint32(anU)+uint32(_consts[249])))
	bfw = *(*int32)(unsafe.Add(a, uint32(anU)+uint32(_consts[64])))
	bfx = m.Env.PyDict_SetItem(m, eN, bfv, bfw)
	a = m.M
	if bfx < 0 {
		goto bT
	}
	anV = m.G1
	bfy = *(*int32)(unsafe.Add(a, uint32(anV)+uint32(_consts[250])))
	bfz = *(*int32)(unsafe.Add(a, uint32(anV)+uint32(_consts[534])))
	bfA = m.Env.PyDict_SetItem(m, eN, bfy, bfz)
	a = m.M
	if bfA < 0 {
		goto bT
	}
	uz = m.G1
	Eu = 0
	bfB = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[531])))
	bfC = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[253])))
	bfD = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[1])))
	bfE = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[535])))
	lI = Fn4932(m, uz+801008, Eu, bfB, Eu, bfC, bfD, bfE)
	a = m.M
	if lI == Eu {
		goto bT
	}
	bfF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lI)+76)) = eN
	uA = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < uA {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = uA + 1
	if uA == 1073741823 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = uA
	if uA != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lI
	lJ = Fn4931(m, qy, b+52, -2147483647)
	a = m.M
	anW = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < anW {
		goto ob
	}
	anX = anW + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = anX
	if anX != 0 {
		goto ob
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
ob:
	anY = *(*int32)(unsafe.Add(a, uint32(qy)))
	if 1073741823 < anY {
		goto oc
	}
	anZ = anY + -1
	*(*int32)(unsafe.Add(a, uint32(qy))) = anZ
	if anZ != 0 {
		goto oc
	}
	m.Env.X_Py_Dealloc(m, qy)
	a = m.M
oc:
	if lJ != 0 {
		goto x3
	}
	u = d
	v = c
	w = 1112
	goto c
bT:
	axp = 0
	axq = eN
	axr = 1112
	goto x2
x3:
	bfG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bfH = m.G9
	bfI = m.G1
	an0 = *(*int32)(unsafe.Add(a, uint32(bfI)+uint32(_consts[533])))
	if bfG != bfH {
		goto x4
	}
	bfJ = m.Env.PyDict_SetItem(m, c, an0, lJ)
	a = m.M
	an1 = bfJ
x5:
	an2 = 0
	if an2 <= an1 {
		goto x6
	}
	aU = lJ
	aV = an2
	aW = 1112
	goto s
x4:
	bfK = m.Env.PyObject_SetItem(m, c, an0, lJ)
	a = m.M
	an1 = bfK
	goto x5
x6:
	an3 = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < an3 {
		goto od
	}
	an4 = an3 + -1
	*(*int32)(unsafe.Add(a, uint32(lJ))) = an4
	if an4 != 0 {
		goto od
	}
	m.Env.X_Py_Dealloc(m, lJ)
	a = m.M
od:
	di = m.Env.PyDict_New(m)
	a = m.M
	if di == 0 {
		u = d
		v = c
		w = 1115
		goto c
	}
	an5 = m.G1
	bfL = *(*int32)(unsafe.Add(a, uint32(an5)+uint32(_consts[249])))
	bfM = *(*int32)(unsafe.Add(a, uint32(an5)+uint32(_consts[64])))
	bfN = m.Env.PyDict_SetItem(m, di, bfL, bfM)
	a = m.M
	if bfN < 0 {
		goto ay
	}
	an6 = m.G1
	bfO = *(*int32)(unsafe.Add(a, uint32(an6)+uint32(_consts[528])))
	bfP = *(*int32)(unsafe.Add(a, uint32(an6)+uint32(_consts[251])))
	bfQ = m.Env.PyDict_SetItem(m, di, bfO, bfP)
	a = m.M
	if bfQ < 0 {
		goto ay
	}
	an7 = m.G1
	bfR = *(*int32)(unsafe.Add(a, uint32(an7)+uint32(_consts[250])))
	bfS = *(*int32)(unsafe.Add(a, uint32(an7)+uint32(_consts[534])))
	bfT = m.Env.PyDict_SetItem(m, di, bfR, bfS)
	a = m.M
	if bfT < 0 {
		goto ay
	}
	uB = m.G1
	Ev = 0
	bfU = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[531])))
	bfV = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[253])))
	bfW = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[1])))
	bfX = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[536])))
	dj = Fn4932(m, uB+801024, Ev, bfU, Ev, bfV, bfW, bfX)
	a = m.M
	if dj == Ev {
		goto ay
	}
	bfY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dj)
	a = m.M
	bfZ = m.G1
	Ew = *(*int32)(unsafe.Add(a, uint32(bfZ)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(dj)+64)) = Ew
	an8 = *(*int32)(unsafe.Add(a, uint32(Ew)))
	if 1073741823 < an8 {
		goto x7
	}
	*(*int32)(unsafe.Add(a, uint32(Ew))) = an8 + 1
x7:
	*(*int32)(unsafe.Add(a, uint32(dj)+76)) = di
	uC = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < uC {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = uC + 1
	if uC == 1073741823 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = uC
	if uC != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
bV:
	bf0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf1 = m.G9
	bf2 = m.G1
	an9 = *(*int32)(unsafe.Add(a, uint32(bf2)+uint32(_consts[533])))
	if bf0 != bf1 {
		goto x8
	}
	bf3 = m.Env.PyDict_SetItem(m, c, an9, dj)
	a = m.M
	aoa = bf3
x9:
	if 0 <= aoa {
		goto ya
	}
	y5 = 0
	f = e
	g = b
	h = y5
	i = dj
	j = y5
	k = d
	l = c
	n = y5
	o = 1115
	p = y5
	goto a
ay:
	a6 = di
	a7 = 1115
	goto v
x8:
	bf4 = m.Env.PyObject_SetItem(m, c, an9, dj)
	a = m.M
	aoa = bf4
	goto x9
ya:
	aob = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < aob {
		goto oe
	}
	aoc = aob + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = aoc
	if aoc != 0 {
		goto oe
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
oe:
	dk = m.Env.PyDict_New(m)
	a = m.M
	if dk == 0 {
		u = d
		v = c
		w = 1129
		goto c
	}
	aod = m.G1
	bf5 = *(*int32)(unsafe.Add(a, uint32(aod)+uint32(_consts[249])))
	bf6 = *(*int32)(unsafe.Add(a, uint32(aod)+uint32(_consts[64])))
	bf7 = m.Env.PyDict_SetItem(m, dk, bf5, bf6)
	a = m.M
	if bf7 < 0 {
		goto of
	}
	aoe = m.G1
	bf8 = *(*int32)(unsafe.Add(a, uint32(aoe)+uint32(_consts[250])))
	bf9 = *(*int32)(unsafe.Add(a, uint32(aoe)+uint32(_consts[64])))
	bga = m.Env.PyDict_SetItem(m, dk, bf8, bf9)
	a = m.M
	if bga < 0 {
		goto of
	}
	uD = m.G1
	aof = 0
	bgb = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[538])))
	bgc = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[253])))
	bgd = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[1])))
	bge = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[539])))
	eO = Fn4932(m, uD+801040, aof, bgb, aof, bgc, bgd, bge)
	a = m.M
	if eO != 0 {
		goto yb
	}
	y6 = 0
	f = e
	g = b
	h = y6
	i = dk
	j = y6
	k = d
	l = c
	n = y6
	o = 1129
	p = y6
	goto a
of:
	z0 = 0
	f = e
	g = b
	h = z0
	i = dk
	j = z0
	k = d
	l = c
	n = z0
	o = 1129
	p = z0
	goto a
yb:
	bgf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eO)+76)) = dk
	uE = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < uE {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = uE + 1
	if uE == 1073741823 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = uE
	if uE != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
bW:
	bgg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bgh = m.G9
	bgi = m.G1
	aog = *(*int32)(unsafe.Add(a, uint32(bgi)+uint32(_consts[540])))
	if bgg != bgh {
		goto yc
	}
	bgj = m.Env.PyDict_SetItem(m, c, aog, eO)
	a = m.M
	aoh = bgj
yd:
	aoi = 0
	if aoi <= aoh {
		goto ye
	}
	aU = eO
	aV = aoi
	aW = 1129
	goto s
yc:
	bgk = m.Env.PyObject_SetItem(m, c, aog, eO)
	a = m.M
	aoh = bgk
	goto yd
ye:
	aoj = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < aoj {
		goto og
	}
	aok = aoj + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = aok
	if aok != 0 {
		goto og
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
og:
	eP = m.Env.PyDict_New(m)
	a = m.M
	if eP == 0 {
		u = d
		v = c
		w = 1135
		goto c
	}
	aol = m.G1
	bgl = *(*int32)(unsafe.Add(a, uint32(aol)+uint32(_consts[249])))
	bgm = *(*int32)(unsafe.Add(a, uint32(aol)+uint32(_consts[64])))
	bgn = m.Env.PyDict_SetItem(m, eP, bgl, bgm)
	a = m.M
	if bgn < 0 {
		goto bX
	}
	aom = m.G1
	bgo = *(*int32)(unsafe.Add(a, uint32(aom)+uint32(_consts[250])))
	bgp = *(*int32)(unsafe.Add(a, uint32(aom)+uint32(_consts[541])))
	bgq = m.Env.PyDict_SetItem(m, eP, bgo, bgp)
	a = m.M
	if bgq < 0 {
		goto bX
	}
	uF = m.G1
	Ex = 0
	bgr = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[542])))
	bgs = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[253])))
	bgt = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[1])))
	bgu = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[543])))
	eQ = Fn4932(m, uF+801056, Ex, bgr, Ex, bgs, bgt, bgu)
	a = m.M
	if eQ == Ex {
		goto bX
	}
	bgv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eQ)+76)) = eP
	uG = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < uG {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = uG + 1
	if uG == 1073741823 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = uG
	if uG != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
bY:
	bgw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bgx = m.G9
	bgy = m.G1
	aon = *(*int32)(unsafe.Add(a, uint32(bgy)+uint32(_consts[544])))
	if bgw != bgx {
		goto yf
	}
	bgz = m.Env.PyDict_SetItem(m, c, aon, eQ)
	a = m.M
	aoo = bgz
yg:
	if 0 <= aoo {
		goto yh
	}
	y7 = 0
	f = e
	g = b
	h = y7
	i = eQ
	j = y7
	k = d
	l = c
	n = y7
	o = 1135
	p = y7
	goto a
bX:
	a6 = eP
	a7 = 1135
	goto v
yf:
	bgA = m.Env.PyObject_SetItem(m, c, aon, eQ)
	a = m.M
	aoo = bgA
	goto yg
yh:
	aop = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < aop {
		goto oh
	}
	aoq = aop + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = aoq
	if aoq != 0 {
		goto oh
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
oh:
	bS = m.Env.PyDict_New(m)
	a = m.M
	if bS == 0 {
		u = d
		v = c
		w = 1144
		goto c
	}
	aor = m.G1
	bgB = *(*int32)(unsafe.Add(a, uint32(aor)+uint32(_consts[249])))
	bgC = *(*int32)(unsafe.Add(a, uint32(aor)+uint32(_consts[64])))
	bgD = m.Env.PyDict_SetItem(m, bS, bgB, bgC)
	a = m.M
	if bgD < 0 {
		goto bZ
	}
	aos = m.G1
	bgE = *(*int32)(unsafe.Add(a, uint32(aos)+uint32(_consts[545])))
	bgF = *(*int32)(unsafe.Add(a, uint32(aos)+uint32(_consts[546])))
	bgG = m.Env.PyDict_SetItem(m, bS, bgE, bgF)
	a = m.M
	if bgG < 0 {
		goto bZ
	}
	aot = m.G1
	bgH = *(*int32)(unsafe.Add(a, uint32(aot)+uint32(_consts[250])))
	bgI = *(*int32)(unsafe.Add(a, uint32(aot)+uint32(_consts[292])))
	bgJ = m.Env.PyDict_SetItem(m, bS, bgH, bgI)
	a = m.M
	if bgJ < 0 {
		goto bZ
	}
	uH = m.G1
	aou = 0
	bgK = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[547])))
	bgL = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[253])))
	bgM = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[1])))
	bgN = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[548])))
	bC = Fn4932(m, uH+801072, aou, bgK, aou, bgL, bgM, bgN)
	a = m.M
	if bC != 0 {
		goto yi
	}
	y8 = 0
	f = e
	g = b
	h = y8
	i = bS
	j = y8
	k = d
	l = c
	n = y8
	o = 1144
	p = y8
	goto a
bZ:
	zZ = 0
	f = e
	g = b
	h = zZ
	i = bS
	j = zZ
	k = d
	l = c
	n = zZ
	o = 1144
	p = zZ
	goto a
yi:
	bgO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	bgP = m.G1
	bgQ = *(*int32)(unsafe.Add(a, uint32(bgP)+uint32(_consts[549])))
	aov = 0
	aow = m.Env.PyObject_CallObject(m, bgQ, aov)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+56)) = aow
	if aow == aov {
		goto oi
	}
	bgR = m.G1
	bgS = *(*int32)(unsafe.Add(a, uint32(bgR)+uint32(_consts[261])))
	aox = Fn4925(m, bgS)
	a = m.M
	if aox == 0 {
		goto oi
	}
	*(*int32)(unsafe.Add(a, uint32(bC)+76)) = bS
	bgT = *(*int32)(unsafe.Add(a, uint32(bC)+56))
	*(*int32)(unsafe.Add(a, uint32(bgT)+8)) = aox
	bgU = m.G2
	*(*int32)(unsafe.Add(a, uint32(bC)+72)) = bgU + 2573
	uI = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < uI {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = uI + 1
	if uI == 1073741823 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = uI
	if uI != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
b0:
	bgV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bgW = m.G9
	bgX = m.G1
	aoy = *(*int32)(unsafe.Add(a, uint32(bgX)+uint32(_consts[550])))
	if bgV != bgW {
		goto yj
	}
	bgY = m.Env.PyDict_SetItem(m, c, aoy, bC)
	a = m.M
	aoz = bgY
yk:
	if 0 <= aoz {
		goto yl
	}
	a6 = bC
	a7 = 1144
	goto v
oi:
	zY = 0
	aa = bC
	ab = zY
	ac = bS
	ad = zY
	ae = d
	af = c
	ag = zY
	ah = 1144
	ai = zY
	goto f
yj:
	bgZ = m.Env.PyObject_SetItem(m, c, aoy, bC)
	a = m.M
	aoz = bgZ
	goto yk
yl:
	aoA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < aoA {
		goto oj
	}
	aoB = aoA + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = aoB
	if aoB != 0 {
		goto oj
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
oj:
	dl = m.Env.PyDict_New(m)
	a = m.M
	if dl == 0 {
		u = d
		v = c
		w = 1183
		goto c
	}
	aoC = m.G1
	bg0 = *(*int32)(unsafe.Add(a, uint32(aoC)+uint32(_consts[249])))
	bg1 = *(*int32)(unsafe.Add(a, uint32(aoC)+uint32(_consts[64])))
	bg2 = m.Env.PyDict_SetItem(m, dl, bg0, bg1)
	a = m.M
	if bg2 < 0 {
		goto az
	}
	aoD = m.G1
	bg3 = *(*int32)(unsafe.Add(a, uint32(aoD)+uint32(_consts[545])))
	bg4 = *(*int32)(unsafe.Add(a, uint32(aoD)+uint32(_consts[64])))
	bg5 = m.Env.PyDict_SetItem(m, dl, bg3, bg4)
	a = m.M
	if bg5 < 0 {
		goto az
	}
	aoE = m.G1
	bg6 = *(*int32)(unsafe.Add(a, uint32(aoE)+uint32(_consts[250])))
	bg7 = *(*int32)(unsafe.Add(a, uint32(aoE)+uint32(_consts[292])))
	bg8 = m.Env.PyDict_SetItem(m, dl, bg6, bg7)
	a = m.M
	if bg8 < 0 {
		goto az
	}
	uJ = m.G1
	Ey = 0
	bg9 = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[551])))
	bha = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[253])))
	bhb = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[1])))
	bhc = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[552])))
	eR = Fn4932(m, uJ+801088, Ey, bg9, Ey, bha, bhb, bhc)
	a = m.M
	if eR == Ey {
		goto az
	}
	bhd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eR)+76)) = dl
	uK = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < uK {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = uK + 1
	if uK == 1073741823 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = uK
	if uK != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
b1:
	bhe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bhf = m.G9
	bhg = m.G1
	aoF = *(*int32)(unsafe.Add(a, uint32(bhg)+uint32(_consts[553])))
	if bhe != bhf {
		goto ym
	}
	bhh = m.Env.PyDict_SetItem(m, c, aoF, eR)
	a = m.M
	aoG = bhh
yn:
	if 0 <= aoG {
		goto yo
	}
	y9 = 0
	f = e
	g = b
	h = y9
	i = eR
	j = y9
	k = d
	l = c
	n = y9
	o = 1183
	p = y9
	goto a
az:
	a6 = dl
	a7 = 1183
	goto v
ym:
	bhi = m.Env.PyObject_SetItem(m, c, aoF, eR)
	a = m.M
	aoG = bhi
	goto yn
yo:
	aoH = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < aoH {
		goto ok
	}
	aoI = aoH + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = aoI
	if aoI != 0 {
		goto ok
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
ok:
	cj = m.Env.PyDict_New(m)
	a = m.M
	if cj == 0 {
		u = d
		v = c
		w = 1246
		goto c
	}
	aoJ = m.G1
	bhj = *(*int32)(unsafe.Add(a, uint32(aoJ)+uint32(_consts[249])))
	bhk = *(*int32)(unsafe.Add(a, uint32(aoJ)+uint32(_consts[64])))
	bhl = m.Env.PyDict_SetItem(m, cj, bhj, bhk)
	a = m.M
	if bhl < 0 {
		goto b2
	}
	aoK = m.G1
	bhm = *(*int32)(unsafe.Add(a, uint32(aoK)+uint32(_consts[545])))
	bhn = *(*int32)(unsafe.Add(a, uint32(aoK)+uint32(_consts[64])))
	bho = m.Env.PyDict_SetItem(m, cj, bhm, bhn)
	a = m.M
	if bho < 0 {
		goto b2
	}
	aoL = m.G1
	bhp = *(*int32)(unsafe.Add(a, uint32(aoL)+uint32(_consts[250])))
	bhq = *(*int32)(unsafe.Add(a, uint32(aoL)+uint32(_consts[82])))
	bhr = m.Env.PyDict_SetItem(m, cj, bhp, bhq)
	a = m.M
	if bhr < 0 {
		goto b2
	}
	uL = m.G1
	aoM = 0
	bhs = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[554])))
	bht = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[253])))
	bhu = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[1])))
	bhv = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[555])))
	eS = Fn4932(m, uL+801104, aoM, bhs, aoM, bht, bhu, bhv)
	a = m.M
	if eS != 0 {
		goto yp
	}
	za = 0
	f = e
	g = b
	h = za
	i = cj
	j = za
	k = d
	l = c
	n = za
	o = 1246
	p = za
	goto a
b2:
	zX = 0
	f = e
	g = b
	h = zX
	i = cj
	j = zX
	k = d
	l = c
	n = zX
	o = 1246
	p = zX
	goto a
yp:
	bhw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eS)+76)) = cj
	uM = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < uM {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = uM + 1
	if uM == 1073741823 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = uM
	if uM != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
b3:
	bhx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bhy = m.G9
	bhz = m.G1
	aoN = *(*int32)(unsafe.Add(a, uint32(bhz)+uint32(_consts[556])))
	if bhx != bhy {
		goto yq
	}
	bhA = m.Env.PyDict_SetItem(m, c, aoN, eS)
	a = m.M
	aoO = bhA
yr:
	aoP = 0
	if aoP <= aoO {
		goto ys
	}
	aU = eS
	aV = aoP
	aW = 1246
	goto s
yq:
	bhB = m.Env.PyObject_SetItem(m, c, aoN, eS)
	a = m.M
	aoO = bhB
	goto yr
ys:
	aoQ = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < aoQ {
		goto ol
	}
	aoR = aoQ + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = aoR
	if aoR != 0 {
		goto ol
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
ol:
	dm = m.Env.PyDict_New(m)
	a = m.M
	if dm == 0 {
		u = d
		v = c
		w = 1281
		goto c
	}
	bhC = m.G1
	bhD = *(*int32)(unsafe.Add(a, uint32(bhC)+uint32(_consts[528])))
	bhE = m.G22
	bhF = m.Env.PyDict_SetItem(m, dm, bhD, bhE)
	a = m.M
	if bhF < 0 {
		goto om
	}
	bD = m.Env.PyDict_New(m)
	a = m.M
	if bD == 0 {
		goto om
	}
	aoS = m.G1
	bhG = *(*int32)(unsafe.Add(a, uint32(aoS)+uint32(_consts[557])))
	bhH = *(*int32)(unsafe.Add(a, uint32(aoS)+uint32(_consts[278])))
	bhI = m.Env.PyDict_SetItem(m, bD, bhG, bhH)
	a = m.M
	if bhI < 0 {
		goto M
	}
	aoT = m.G1
	bhJ = *(*int32)(unsafe.Add(a, uint32(aoT)+uint32(_consts[558])))
	bhK = *(*int32)(unsafe.Add(a, uint32(aoT)+uint32(_consts[73])))
	bhL = m.Env.PyDict_SetItem(m, bD, bhJ, bhK)
	a = m.M
	if bhL < 0 {
		goto M
	}
	aoU = m.G1
	bhM = *(*int32)(unsafe.Add(a, uint32(aoU)+uint32(_consts[281])))
	bhN = *(*int32)(unsafe.Add(a, uint32(aoU)+uint32(_consts[559])))
	bhO = m.Env.PyDict_SetItem(m, bD, bhM, bhN)
	a = m.M
	if bhO < 0 {
		goto M
	}
	aoV = m.G1
	bhP = *(*int32)(unsafe.Add(a, uint32(aoV)+uint32(_consts[528])))
	bhQ = *(*int32)(unsafe.Add(a, uint32(aoV)+uint32(_consts[251])))
	bhR = m.Env.PyDict_SetItem(m, bD, bhP, bhQ)
	a = m.M
	if bhR < 0 {
		goto M
	}
	aoW = m.G1
	bhS = *(*int32)(unsafe.Add(a, uint32(aoW)+uint32(_consts[250])))
	bhT = *(*int32)(unsafe.Add(a, uint32(aoW)+uint32(_consts[560])))
	bhU = m.Env.PyDict_SetItem(m, bD, bhS, bhT)
	a = m.M
	if bhU < 0 {
		goto M
	}
	uN = m.G1
	Ez = 0
	bhV = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[561])))
	bhW = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[253])))
	bhX = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[1])))
	bhY = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[562])))
	dn = Fn4932(m, uN+801120, Ez, bhV, Ez, bhW, bhX, bhY)
	a = m.M
	if dn == Ez {
		goto M
	}
	bhZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dn)+68)) = dm
	aoX = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aoX {
		goto yt
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = aoX + 1
yt:
	*(*int32)(unsafe.Add(a, uint32(dn)+76)) = bD
	aoY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aoY {
		goto yu
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = aoY + 1
yu:
	aoZ = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aoZ {
		goto on
	}
	ao0 = aoZ + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = ao0
	if ao0 != 0 {
		goto on
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
on:
	ao1 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ao1 {
		goto oo
	}
	ao2 = ao1 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ao2
	if ao2 != 0 {
		goto oo
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
oo:
	bh0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh1 = m.G9
	bh2 = m.G1
	ao3 = *(*int32)(unsafe.Add(a, uint32(bh2)+uint32(_consts[563])))
	if bh0 != bh1 {
		goto yv
	}
	bh3 = m.Env.PyDict_SetItem(m, c, ao3, dn)
	a = m.M
	ao4 = bh3
yw:
	if 0 <= ao4 {
		goto yx
	}
	lK = 0
	N = e
	O = b
	P = lK
	Q = lK
	R = dn
	S = lK
	T = d
	U = c
	V = lK
	W = 1281
	X = lK
	Y = lK
	Z = lK
	goto e
om:
	a6 = dm
	a7 = 1281
	goto v
M:
	zW = 0
	aa = dm
	ab = zW
	ac = bD
	ad = zW
	ae = d
	af = c
	ag = zW
	ah = 1281
	ai = zW
	goto f
yv:
	bh4 = m.Env.PyObject_SetItem(m, c, ao3, dn)
	a = m.M
	ao4 = bh4
	goto yw
yx:
	ao5 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < ao5 {
		goto op
	}
	ao6 = ao5 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = ao6
	if ao6 != 0 {
		goto op
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
op:
	ck = m.Env.PyDict_New(m)
	a = m.M
	if ck == 0 {
		u = d
		v = c
		w = 1301
		goto c
	}
	ao7 = m.G1
	bh5 = *(*int32)(unsafe.Add(a, uint32(ao7)+uint32(_consts[557])))
	bh6 = *(*int32)(unsafe.Add(a, uint32(ao7)+uint32(_consts[278])))
	bh7 = m.Env.PyDict_SetItem(m, ck, bh5, bh6)
	a = m.M
	if bh7 < 0 {
		goto Y
	}
	ao8 = m.G1
	bh8 = *(*int32)(unsafe.Add(a, uint32(ao8)+uint32(_consts[558])))
	bh9 = *(*int32)(unsafe.Add(a, uint32(ao8)+uint32(_consts[73])))
	bia = m.Env.PyDict_SetItem(m, ck, bh8, bh9)
	a = m.M
	if bia < 0 {
		goto Y
	}
	ao9 = m.G1
	bib = *(*int32)(unsafe.Add(a, uint32(ao9)+uint32(_consts[281])))
	bic = *(*int32)(unsafe.Add(a, uint32(ao9)+uint32(_consts[559])))
	bid = m.Env.PyDict_SetItem(m, ck, bib, bic)
	a = m.M
	if bid < 0 {
		goto Y
	}
	apa = m.G1
	bie = *(*int32)(unsafe.Add(a, uint32(apa)+uint32(_consts[250])))
	bif = *(*int32)(unsafe.Add(a, uint32(apa)+uint32(_consts[564])))
	big = m.Env.PyDict_SetItem(m, ck, bie, bif)
	a = m.M
	if big < 0 {
		goto Y
	}
	uO = m.G1
	EA = 0
	bih = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[565])))
	bii = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[253])))
	bij = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[1])))
	bik = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[566])))
	eT = Fn4932(m, uO+801136, EA, bih, EA, bii, bij, bik)
	a = m.M
	if eT == EA {
		goto Y
	}
	bil = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eT)+76)) = ck
	uP = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < uP {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = uP + 1
	if uP == 1073741823 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = uP
	if uP != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
b4:
	bim = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bin = m.G9
	bio = m.G1
	apb = *(*int32)(unsafe.Add(a, uint32(bio)+uint32(_consts[567])))
	if bim != bin {
		goto yy
	}
	bip = m.Env.PyDict_SetItem(m, c, apb, eT)
	a = m.M
	apc = bip
yz:
	if 0 <= apc {
		goto yA
	}
	zb = 0
	f = e
	g = b
	h = zb
	i = eT
	j = zb
	k = d
	l = c
	n = zb
	o = 1301
	p = zb
	goto a
Y:
	mH = 0
	N = e
	O = b
	P = mH
	Q = mH
	R = ck
	S = mH
	T = d
	U = c
	V = mH
	W = 1301
	X = mH
	Y = mH
	Z = mH
	goto e
yy:
	biq = m.Env.PyObject_SetItem(m, c, apb, eT)
	a = m.M
	apc = biq
	goto yz
yA:
	apd = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < apd {
		goto oq
	}
	ape = apd + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = ape
	if ape != 0 {
		goto oq
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
oq:
	bT = m.Env.PyDict_New(m)
	a = m.M
	if bT == 0 {
		u = d
		v = c
		w = 1319
		goto c
	}
	apf = m.G1
	bir = *(*int32)(unsafe.Add(a, uint32(apf)+uint32(_consts[557])))
	bis = *(*int32)(unsafe.Add(a, uint32(apf)+uint32(_consts[278])))
	bit = m.Env.PyDict_SetItem(m, bT, bir, bis)
	a = m.M
	if bit < 0 {
		goto aA
	}
	apg = m.G1
	biu = *(*int32)(unsafe.Add(a, uint32(apg)+uint32(_consts[558])))
	biv = *(*int32)(unsafe.Add(a, uint32(apg)+uint32(_consts[73])))
	biw = m.Env.PyDict_SetItem(m, bT, biu, biv)
	a = m.M
	if biw < 0 {
		goto aA
	}
	aph = m.G1
	bix = *(*int32)(unsafe.Add(a, uint32(aph)+uint32(_consts[281])))
	biy = *(*int32)(unsafe.Add(a, uint32(aph)+uint32(_consts[559])))
	biz = m.Env.PyDict_SetItem(m, bT, bix, biy)
	a = m.M
	if biz < 0 {
		goto aA
	}
	api = m.G1
	biA = *(*int32)(unsafe.Add(a, uint32(api)+uint32(_consts[250])))
	biB = *(*int32)(unsafe.Add(a, uint32(api)+uint32(_consts[568])))
	biC = m.Env.PyDict_SetItem(m, bT, biA, biB)
	a = m.M
	if biC < 0 {
		goto aA
	}
	uQ = m.G1
	apj = 0
	biD = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[569])))
	biE = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[253])))
	biF = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[1])))
	biG = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[570])))
	eU = Fn4932(m, uQ+801152, apj, biD, apj, biE, biF, biG)
	a = m.M
	if eU != 0 {
		goto yB
	}
	zc = 0
	f = e
	g = b
	h = zc
	i = bT
	j = zc
	k = d
	l = c
	n = zc
	o = 1319
	p = zc
	goto a
aA:
	zV = 0
	f = e
	g = b
	h = zV
	i = bT
	j = zV
	k = d
	l = c
	n = zV
	o = 1319
	p = zV
	goto a
yB:
	biH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eU)+76)) = bT
	uR = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < uR {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = uR + 1
	if uR == 1073741823 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = uR
	if uR != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
b5:
	biI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	biJ = m.G9
	biK = m.G1
	apk = *(*int32)(unsafe.Add(a, uint32(biK)+uint32(_consts[571])))
	if biI != biJ {
		goto yC
	}
	biL = m.Env.PyDict_SetItem(m, c, apk, eU)
	a = m.M
	apl = biL
yD:
	if 0 <= apl {
		goto yE
	}
	lL = 0
	N = e
	O = b
	P = lL
	Q = lL
	R = eU
	S = lL
	T = d
	U = c
	V = lL
	W = 1319
	X = lL
	Y = lL
	Z = lL
	goto e
yC:
	biM = m.Env.PyObject_SetItem(m, c, apk, eU)
	a = m.M
	apl = biM
	goto yD
yE:
	apm = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < apm {
		goto or
	}
	apn = apm + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = apn
	if apn != 0 {
		goto or
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
or:
	cl = m.Env.PyDict_New(m)
	a = m.M
	if cl == 0 {
		u = d
		v = c
		w = 1341
		goto c
	}
	apo = m.G1
	biN = *(*int32)(unsafe.Add(a, uint32(apo)+uint32(_consts[557])))
	biO = *(*int32)(unsafe.Add(a, uint32(apo)+uint32(_consts[278])))
	biP = m.Env.PyDict_SetItem(m, cl, biN, biO)
	a = m.M
	if biP < 0 {
		goto Z
	}
	app = m.G1
	biQ = *(*int32)(unsafe.Add(a, uint32(app)+uint32(_consts[558])))
	biR = *(*int32)(unsafe.Add(a, uint32(app)+uint32(_consts[73])))
	biS = m.Env.PyDict_SetItem(m, cl, biQ, biR)
	a = m.M
	if biS < 0 {
		goto Z
	}
	apq = m.G1
	biT = *(*int32)(unsafe.Add(a, uint32(apq)+uint32(_consts[281])))
	biU = *(*int32)(unsafe.Add(a, uint32(apq)+uint32(_consts[559])))
	biV = m.Env.PyDict_SetItem(m, cl, biT, biU)
	a = m.M
	if biV < 0 {
		goto Z
	}
	apr = m.G1
	biW = *(*int32)(unsafe.Add(a, uint32(apr)+uint32(_consts[250])))
	biX = *(*int32)(unsafe.Add(a, uint32(apr)+uint32(_consts[572])))
	biY = m.Env.PyDict_SetItem(m, cl, biW, biX)
	a = m.M
	if biY < 0 {
		goto Z
	}
	uS = m.G1
	EB = 0
	biZ = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[573])))
	bi0 = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[253])))
	bi1 = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[1])))
	bi2 = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[574])))
	eV = Fn4932(m, uS+801168, EB, biZ, EB, bi0, bi1, bi2)
	a = m.M
	if eV == EB {
		goto Z
	}
	bi3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eV)+76)) = cl
	uT = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < uT {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = uT + 1
	if uT == 1073741823 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = uT
	if uT != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
b6:
	bi4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi5 = m.G9
	bi6 = m.G1
	aps = *(*int32)(unsafe.Add(a, uint32(bi6)+uint32(_consts[575])))
	if bi4 != bi5 {
		goto yF
	}
	bi7 = m.Env.PyDict_SetItem(m, c, aps, eV)
	a = m.M
	apt = bi7
yG:
	if 0 <= apt {
		goto yH
	}
	zd = 0
	f = e
	g = b
	h = zd
	i = eV
	j = zd
	k = d
	l = c
	n = zd
	o = 1341
	p = zd
	goto a
Z:
	mG = 0
	N = e
	O = b
	P = mG
	Q = mG
	R = cl
	S = mG
	T = d
	U = c
	V = mG
	W = 1341
	X = mG
	Y = mG
	Z = mG
	goto e
yF:
	bi8 = m.Env.PyObject_SetItem(m, c, aps, eV)
	a = m.M
	apt = bi8
	goto yG
yH:
	apu = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < apu {
		goto os
	}
	apv = apu + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = apv
	if apv != 0 {
		goto os
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
os:
	do = m.Env.PyDict_New(m)
	a = m.M
	if do == 0 {
		u = d
		v = c
		w = 1403
		goto c
	}
	apw = m.G1
	bi9 = *(*int32)(unsafe.Add(a, uint32(apw)+uint32(_consts[249])))
	bja = *(*int32)(unsafe.Add(a, uint32(apw)+uint32(_consts[64])))
	bjb = m.Env.PyDict_SetItem(m, do, bi9, bja)
	a = m.M
	if bjb < 0 {
		goto ot
	}
	apx = m.G1
	bjc = *(*int32)(unsafe.Add(a, uint32(apx)+uint32(_consts[250])))
	bjd = *(*int32)(unsafe.Add(a, uint32(apx)+uint32(_consts[82])))
	bje = m.Env.PyDict_SetItem(m, do, bjc, bjd)
	a = m.M
	if bje < 0 {
		goto ot
	}
	uU = m.G1
	apy = 0
	bjf = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[576])))
	bjg = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[253])))
	bjh = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[1])))
	bji = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[577])))
	eW = Fn4932(m, uU+801184, apy, bjf, apy, bjg, bjh, bji)
	a = m.M
	if eW != 0 {
		goto yI
	}
	ze = 0
	f = e
	g = b
	h = ze
	i = do
	j = ze
	k = d
	l = c
	n = ze
	o = 1403
	p = ze
	goto a
ot:
	zU = 0
	f = e
	g = b
	h = zU
	i = do
	j = zU
	k = d
	l = c
	n = zU
	o = 1403
	p = zU
	goto a
yI:
	bjj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eW)+76)) = do
	uV = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < uV {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = uV + 1
	if uV == 1073741823 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = uV
	if uV != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
b7:
	bjk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bjl = m.G9
	bjm = m.G1
	apz = *(*int32)(unsafe.Add(a, uint32(bjm)+uint32(_consts[578])))
	if bjk != bjl {
		goto yJ
	}
	bjn = m.Env.PyDict_SetItem(m, c, apz, eW)
	a = m.M
	apA = bjn
yK:
	if 0 <= apA {
		goto yL
	}
	lM = 0
	N = e
	O = b
	P = lM
	Q = lM
	R = eW
	S = lM
	T = d
	U = c
	V = lM
	W = 1403
	X = lM
	Y = lM
	Z = lM
	goto e
yJ:
	bjo = m.Env.PyObject_SetItem(m, c, apz, eW)
	a = m.M
	apA = bjo
	goto yK
yL:
	apB = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < apB {
		goto ou
	}
	apC = apB + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = apC
	if apC != 0 {
		goto ou
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
ou:
	eX = m.Env.PyDict_New(m)
	a = m.M
	if eX == 0 {
		u = d
		v = c
		w = 1421
		goto c
	}
	apD = m.G1
	bjp = *(*int32)(unsafe.Add(a, uint32(apD)+uint32(_consts[579])))
	bjq = *(*int32)(unsafe.Add(a, uint32(apD)+uint32(_consts[64])))
	bjr = m.Env.PyDict_SetItem(m, eX, bjp, bjq)
	a = m.M
	if bjr < 0 {
		goto b8
	}
	apE = m.G1
	bjs = *(*int32)(unsafe.Add(a, uint32(apE)+uint32(_consts[250])))
	bjt = *(*int32)(unsafe.Add(a, uint32(apE)+uint32(_consts[292])))
	bju = m.Env.PyDict_SetItem(m, eX, bjs, bjt)
	a = m.M
	if bju < 0 {
		goto b8
	}
	uW = m.G1
	EC = 0
	bjv = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[580])))
	bjw = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[253])))
	bjx = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[1])))
	bjy = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[581])))
	eY = Fn4932(m, uW+801200, EC, bjv, EC, bjw, bjx, bjy)
	a = m.M
	if eY == EC {
		goto b8
	}
	bjz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eY)+76)) = eX
	uX = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < uX {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = uX + 1
	if uX == 1073741823 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = uX
	if uX != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
b9:
	bjA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bjB = m.G9
	bjC = m.G1
	apF = *(*int32)(unsafe.Add(a, uint32(bjC)+uint32(_consts[582])))
	if bjA != bjB {
		goto yM
	}
	bjD = m.Env.PyDict_SetItem(m, c, apF, eY)
	a = m.M
	apG = bjD
yN:
	if 0 <= apG {
		goto yO
	}
	zf = 0
	f = e
	g = b
	h = zf
	i = eY
	j = zf
	k = d
	l = c
	n = zf
	o = 1421
	p = zf
	goto a
b8:
	mF = 0
	N = e
	O = b
	P = mF
	Q = mF
	R = eX
	S = mF
	T = d
	U = c
	V = mF
	W = 1421
	X = mF
	Y = mF
	Z = mF
	goto e
yM:
	bjE = m.Env.PyObject_SetItem(m, c, apF, eY)
	a = m.M
	apG = bjE
	goto yN
yO:
	apH = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < apH {
		goto ov
	}
	apI = apH + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = apI
	if apI != 0 {
		goto ov
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
ov:
	dp = m.Env.PyDict_New(m)
	a = m.M
	if dp == 0 {
		u = d
		v = c
		w = 1457
		goto c
	}
	apJ = m.G1
	bjF = *(*int32)(unsafe.Add(a, uint32(apJ)+uint32(_consts[249])))
	bjG = *(*int32)(unsafe.Add(a, uint32(apJ)+uint32(_consts[90])))
	bjH = m.Env.PyDict_SetItem(m, dp, bjF, bjG)
	a = m.M
	if bjH < 0 {
		goto ow
	}
	apK = m.G1
	bjI = *(*int32)(unsafe.Add(a, uint32(apK)+uint32(_consts[250])))
	bjJ = *(*int32)(unsafe.Add(a, uint32(apK)+uint32(_consts[82])))
	bjK = m.Env.PyDict_SetItem(m, dp, bjI, bjJ)
	a = m.M
	if bjK < 0 {
		goto ow
	}
	uY = m.G1
	apL = 0
	bjL = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[583])))
	bjM = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[253])))
	bjN = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[1])))
	bjO = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[584])))
	eZ = Fn4932(m, uY+801216, apL, bjL, apL, bjM, bjN, bjO)
	a = m.M
	if eZ != 0 {
		goto yP
	}
	zg = 0
	f = e
	g = b
	h = zg
	i = dp
	j = zg
	k = d
	l = c
	n = zg
	o = 1457
	p = zg
	goto a
ow:
	zT = 0
	f = e
	g = b
	h = zT
	i = dp
	j = zT
	k = d
	l = c
	n = zT
	o = 1457
	p = zT
	goto a
yP:
	bjP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eZ)+76)) = dp
	uZ = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < uZ {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = uZ + 1
	if uZ == 1073741823 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = uZ
	if uZ != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
ca:
	bjQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bjR = m.G9
	bjS = m.G1
	apM = *(*int32)(unsafe.Add(a, uint32(bjS)+uint32(_consts[585])))
	if bjQ != bjR {
		goto yQ
	}
	bjT = m.Env.PyDict_SetItem(m, c, apM, eZ)
	a = m.M
	apN = bjT
yR:
	if 0 <= apN {
		goto yS
	}
	lN = 0
	N = e
	O = b
	P = lN
	Q = lN
	R = eZ
	S = lN
	T = d
	U = c
	V = lN
	W = 1457
	X = lN
	Y = lN
	Z = lN
	goto e
yQ:
	bjU = m.Env.PyObject_SetItem(m, c, apM, eZ)
	a = m.M
	apN = bjU
	goto yR
yS:
	apO = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < apO {
		goto ox
	}
	apP = apO + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = apP
	if apP != 0 {
		goto ox
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
ox:
	e0 = m.Env.PyDict_New(m)
	a = m.M
	if e0 == 0 {
		u = d
		v = c
		w = 1477
		goto c
	}
	apQ = m.G1
	bjV = *(*int32)(unsafe.Add(a, uint32(apQ)+uint32(_consts[586])))
	bjW = *(*int32)(unsafe.Add(a, uint32(apQ)+uint32(_consts[64])))
	bjX = m.Env.PyDict_SetItem(m, e0, bjV, bjW)
	a = m.M
	if bjX < 0 {
		goto cb
	}
	apR = m.G1
	bjY = *(*int32)(unsafe.Add(a, uint32(apR)+uint32(_consts[250])))
	bjZ = *(*int32)(unsafe.Add(a, uint32(apR)+uint32(_consts[82])))
	bj0 = m.Env.PyDict_SetItem(m, e0, bjY, bjZ)
	a = m.M
	if bj0 < 0 {
		goto cb
	}
	u0 = m.G1
	ED = 0
	bj1 = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[587])))
	bj2 = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[253])))
	bj3 = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[1])))
	bj4 = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[588])))
	e1 = Fn4932(m, u0+801232, ED, bj1, ED, bj2, bj3, bj4)
	a = m.M
	if e1 == ED {
		goto cb
	}
	bj5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e1)+76)) = e0
	u1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < u1 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = u1 + 1
	if u1 == 1073741823 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = u1
	if u1 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
cc:
	bj6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj7 = m.G9
	bj8 = m.G1
	apS = *(*int32)(unsafe.Add(a, uint32(bj8)+uint32(_consts[589])))
	if bj6 != bj7 {
		goto yT
	}
	bj9 = m.Env.PyDict_SetItem(m, c, apS, e1)
	a = m.M
	apT = bj9
yU:
	if 0 <= apT {
		goto yV
	}
	zh = 0
	f = e
	g = b
	h = zh
	i = e1
	j = zh
	k = d
	l = c
	n = zh
	o = 1477
	p = zh
	goto a
cb:
	mE = 0
	N = e
	O = b
	P = mE
	Q = mE
	R = e0
	S = mE
	T = d
	U = c
	V = mE
	W = 1477
	X = mE
	Y = mE
	Z = mE
	goto e
yT:
	bka = m.Env.PyObject_SetItem(m, c, apS, e1)
	a = m.M
	apT = bka
	goto yU
yV:
	apU = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < apU {
		goto oy
	}
	apV = apU + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = apV
	if apV != 0 {
		goto oy
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
oy:
	cm = m.Env.PyDict_New(m)
	a = m.M
	if cm == 0 {
		u = d
		v = c
		w = 1490
		goto c
	}
	apW = m.G1
	bkb = *(*int32)(unsafe.Add(a, uint32(apW)+uint32(_consts[308])))
	bkc = *(*int32)(unsafe.Add(a, uint32(apW)+uint32(_consts[64])))
	bkd = m.Env.PyDict_SetItem(m, cm, bkb, bkc)
	a = m.M
	if bkd < 0 {
		goto cd
	}
	apX = m.G1
	bke = *(*int32)(unsafe.Add(a, uint32(apX)+uint32(_consts[545])))
	bkf = *(*int32)(unsafe.Add(a, uint32(apX)+uint32(_consts[64])))
	bkg = m.Env.PyDict_SetItem(m, cm, bke, bkf)
	a = m.M
	if bkg < 0 {
		goto cd
	}
	apY = m.G1
	bkh = *(*int32)(unsafe.Add(a, uint32(apY)+uint32(_consts[250])))
	bki = *(*int32)(unsafe.Add(a, uint32(apY)+uint32(_consts[292])))
	bkj = m.Env.PyDict_SetItem(m, cm, bkh, bki)
	a = m.M
	if bkj < 0 {
		goto cd
	}
	u2 = m.G1
	apZ = 0
	bkk = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[590])))
	bkl = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[253])))
	bkm = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[1])))
	bkn = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[591])))
	e2 = Fn4932(m, u2+801248, apZ, bkk, apZ, bkl, bkm, bkn)
	a = m.M
	if e2 != 0 {
		goto yW
	}
	zi = 0
	f = e
	g = b
	h = zi
	i = cm
	j = zi
	k = d
	l = c
	n = zi
	o = 1490
	p = zi
	goto a
cd:
	zS = 0
	f = e
	g = b
	h = zS
	i = cm
	j = zS
	k = d
	l = c
	n = zS
	o = 1490
	p = zS
	goto a
yW:
	bko = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e2)+76)) = cm
	u3 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < u3 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = u3 + 1
	if u3 == 1073741823 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = u3
	if u3 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ce:
	bkp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bkq = m.G9
	bkr = m.G1
	ap0 = *(*int32)(unsafe.Add(a, uint32(bkr)+uint32(_consts[592])))
	if bkp != bkq {
		goto yX
	}
	bks = m.Env.PyDict_SetItem(m, c, ap0, e2)
	a = m.M
	ap1 = bks
yY:
	if 0 <= ap1 {
		goto yZ
	}
	lO = 0
	N = e
	O = b
	P = lO
	Q = lO
	R = e2
	S = lO
	T = d
	U = c
	V = lO
	W = 1490
	X = lO
	Y = lO
	Z = lO
	goto e
yX:
	bkt = m.Env.PyObject_SetItem(m, c, ap0, e2)
	a = m.M
	ap1 = bkt
	goto yY
yZ:
	ap2 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < ap2 {
		goto oz
	}
	ap3 = ap2 + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = ap3
	if ap3 != 0 {
		goto oz
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
oz:
	dq = m.Env.PyDict_New(m)
	a = m.M
	if dq == 0 {
		u = d
		v = c
		w = 1632
		goto c
	}
	ap4 = m.G1
	bku = *(*int32)(unsafe.Add(a, uint32(ap4)+uint32(_consts[593])))
	bkv = *(*int32)(unsafe.Add(a, uint32(ap4)+uint32(_consts[64])))
	bkw = m.Env.PyDict_SetItem(m, dq, bku, bkv)
	a = m.M
	if bkw < 0 {
		goto aB
	}
	ap5 = m.G1
	bkx = *(*int32)(unsafe.Add(a, uint32(ap5)+uint32(_consts[545])))
	bky = *(*int32)(unsafe.Add(a, uint32(ap5)+uint32(_consts[64])))
	bkz = m.Env.PyDict_SetItem(m, dq, bkx, bky)
	a = m.M
	if bkz < 0 {
		goto aB
	}
	ap6 = m.G1
	bkA = *(*int32)(unsafe.Add(a, uint32(ap6)+uint32(_consts[250])))
	bkB = *(*int32)(unsafe.Add(a, uint32(ap6)+uint32(_consts[292])))
	bkC = m.Env.PyDict_SetItem(m, dq, bkA, bkB)
	a = m.M
	if bkC < 0 {
		goto aB
	}
	u4 = m.G1
	EE = 0
	bkD = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[594])))
	bkE = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[253])))
	bkF = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[1])))
	bkG = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[595])))
	e3 = Fn4932(m, u4+801264, EE, bkD, EE, bkE, bkF, bkG)
	a = m.M
	if e3 == EE {
		goto aB
	}
	bkH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e3)+76)) = dq
	u5 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < u5 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = u5 + 1
	if u5 == 1073741823 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = u5
	if u5 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
cf:
	bkI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bkJ = m.G9
	bkK = m.G1
	ap7 = *(*int32)(unsafe.Add(a, uint32(bkK)+uint32(_consts[596])))
	if bkI != bkJ {
		goto y0
	}
	bkL = m.Env.PyDict_SetItem(m, c, ap7, e3)
	a = m.M
	ap8 = bkL
y1:
	if 0 <= ap8 {
		goto y2
	}
	zj = 0
	f = e
	g = b
	h = zj
	i = e3
	j = zj
	k = d
	l = c
	n = zj
	o = 1632
	p = zj
	goto a
aB:
	mD = 0
	N = e
	O = b
	P = mD
	Q = mD
	R = dq
	S = mD
	T = d
	U = c
	V = mD
	W = 1632
	X = mD
	Y = mD
	Z = mD
	goto e
y0:
	bkM = m.Env.PyObject_SetItem(m, c, ap7, e3)
	a = m.M
	ap8 = bkM
	goto y1
y2:
	ap9 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < ap9 {
		goto oA
	}
	aqa = ap9 + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = aqa
	if aqa != 0 {
		goto oA
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
oA:
	bq = m.Env.PyDict_New(m)
	a = m.M
	if bq == 0 {
		u = d
		v = c
		w = 1675
		goto c
	}
	aqb = m.G1
	bkN = *(*int32)(unsafe.Add(a, uint32(aqb)+uint32(_consts[557])))
	bkO = *(*int32)(unsafe.Add(a, uint32(aqb)+uint32(_consts[278])))
	bkP = m.Env.PyDict_SetItem(m, bq, bkN, bkO)
	a = m.M
	if bkP < 0 {
		goto aC
	}
	aqc = m.G1
	bkQ = *(*int32)(unsafe.Add(a, uint32(aqc)+uint32(_consts[597])))
	bkR = *(*int32)(unsafe.Add(a, uint32(aqc)+uint32(_consts[64])))
	bkS = m.Env.PyDict_SetItem(m, bq, bkQ, bkR)
	a = m.M
	if bkS < 0 {
		goto aC
	}
	aqd = m.G1
	bkT = *(*int32)(unsafe.Add(a, uint32(aqd)+uint32(_consts[262])))
	bkU = *(*int32)(unsafe.Add(a, uint32(aqd)+uint32(_consts[64])))
	bkV = m.Env.PyDict_SetItem(m, bq, bkT, bkU)
	a = m.M
	if bkV < 0 {
		goto aC
	}
	aqe = m.G1
	bkW = *(*int32)(unsafe.Add(a, uint32(aqe)+uint32(_consts[250])))
	bkX = *(*int32)(unsafe.Add(a, uint32(aqe)+uint32(_consts[598])))
	bkY = m.Env.PyDict_SetItem(m, bq, bkW, bkX)
	a = m.M
	if bkY < 0 {
		goto aC
	}
	u6 = m.G1
	aqf = 0
	bkZ = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[599])))
	bk0 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[253])))
	bk1 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[1])))
	bk2 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[600])))
	bt = Fn4932(m, u6+801280, aqf, bkZ, aqf, bk0, bk1, bk2)
	a = m.M
	if bt != 0 {
		goto y3
	}
	zk = 0
	f = e
	g = b
	h = zk
	i = bq
	j = zk
	k = d
	l = c
	n = zk
	o = 1675
	p = zk
	goto a
aC:
	zR = 0
	f = e
	g = b
	h = zR
	i = bq
	j = zR
	k = d
	l = c
	n = zR
	o = 1675
	p = zR
	goto a
y3:
	bk3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	bk4 = m.G1
	bk5 = *(*int32)(unsafe.Add(a, uint32(bk4)+uint32(_consts[549])))
	aqg = m.Env.PyObject_CallObject(m, bk5, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+56)) = aqg
	if aqg != 0 {
		goto y4
	}
	EF = 0
	axl = bq
	axm = EF
	axn = EF
	axo = EF
y5:
	Ge = 0
	N = e
	O = b
	P = Ge
	Q = axl
	R = bt
	S = Ge
	T = d
	U = c
	V = Ge
	W = 1675
	X = axm
	Y = axn
	Z = axo
	goto e
y4:
	bk6 = m.G1
	bk7 = *(*int32)(unsafe.Add(a, uint32(bk6)+uint32(_consts[46])))
	jd = Fn4925(m, bk7)
	a = m.M
	if jd == 0 {
		qz = 0
		N = e
		O = b
		P = qz
		Q = bq
		R = bt
		S = qz
		T = d
		U = c
		V = qz
		W = 1679
		X = qz
		Y = qz
		Z = qz
		goto e
	}
	bk8 = m.G1
	aqh = *(*int32)(unsafe.Add(a, uint32(bk8)+uint32(_consts[601])))
	bk9 = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	aqi = *(*int32)(unsafe.Add(a, uint32(bk9)+72))
	if aqi == 0 {
		goto y6
	}
	bla = m.T0[aqi].(func(*base.Module, int32, int32) int32)(m, jd, aqh)
	a = m.M
	EG = bla
y7:
	if EG != 0 {
		goto y8
	}
	EH = 0
	Am = jd
	An = EH
	Ao = bq
	Ap = bt
	Aq = EH
	Ar = d
	As = c
	At = EH
	Au = 1679
	goto ah
y6:
	blb = m.Env.PyObject_GetAttr(m, jd, aqh)
	a = m.M
	EG = blb
	goto y7
y8:
	aqj = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < aqj {
		goto oB
	}
	aqk = aqj + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = aqk
	if aqk != 0 {
		goto oB
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
oB:
	*(*int32)(unsafe.Add(a, uint32(bt)+76)) = bq
	blc = *(*int32)(unsafe.Add(a, uint32(bt)+56))
	*(*int32)(unsafe.Add(a, uint32(blc)+8)) = EG
	bld = m.G2
	*(*int32)(unsafe.Add(a, uint32(bt)+72)) = bld + 2574
	u7 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < u7 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = u7 + 1
	if u7 == 1073741823 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = u7
	if u7 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cg:
	ble = *(*int32)(unsafe.Add(a, uint32(c)+4))
	blf = m.G9
	blg = m.G1
	aql = *(*int32)(unsafe.Add(a, uint32(blg)+uint32(_consts[602])))
	if ble != blf {
		goto y9
	}
	blh = m.Env.PyDict_SetItem(m, c, aql, bt)
	a = m.M
	aqm = blh
za:
	if 0 <= aqm {
		goto zb
	}
	zl = 0
	axl = zl
	axm = zl
	axn = zl
	axo = zl
	goto y5
y9:
	bli = m.Env.PyObject_SetItem(m, c, aql, bt)
	a = m.M
	aqm = bli
	goto za
zb:
	aqn = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < aqn {
		goto oC
	}
	aqo = aqn + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = aqo
	if aqo != 0 {
		goto oC
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
oC:
	bu = m.Env.PyDict_New(m)
	a = m.M
	if bu == 0 {
		u = d
		v = c
		w = 1711
		goto c
	}
	aqp = m.G1
	blj = *(*int32)(unsafe.Add(a, uint32(aqp)+uint32(_consts[557])))
	blk = *(*int32)(unsafe.Add(a, uint32(aqp)+uint32(_consts[278])))
	bll = m.Env.PyDict_SetItem(m, bu, blj, blk)
	a = m.M
	if bll < 0 {
		goto J
	}
	aqq = m.G1
	blm = *(*int32)(unsafe.Add(a, uint32(aqq)+uint32(_consts[597])))
	bln = *(*int32)(unsafe.Add(a, uint32(aqq)+uint32(_consts[309])))
	blo = m.Env.PyDict_SetItem(m, bu, blm, bln)
	a = m.M
	if blo < 0 {
		goto J
	}
	aqr = m.G1
	blp = *(*int32)(unsafe.Add(a, uint32(aqr)+uint32(_consts[520])))
	blq = *(*int32)(unsafe.Add(a, uint32(aqr)+uint32(_consts[96])))
	blr = m.Env.PyDict_SetItem(m, bu, blp, blq)
	a = m.M
	if blr < 0 {
		goto J
	}
	aqs = m.G1
	bls = *(*int32)(unsafe.Add(a, uint32(aqs)+uint32(_consts[262])))
	blt = *(*int32)(unsafe.Add(a, uint32(aqs)+uint32(_consts[64])))
	blu = m.Env.PyDict_SetItem(m, bu, bls, blt)
	a = m.M
	if blu < 0 {
		goto J
	}
	aqt = m.G1
	blv = *(*int32)(unsafe.Add(a, uint32(aqt)+uint32(_consts[603])))
	blw = *(*int32)(unsafe.Add(a, uint32(aqt)+uint32(_consts[604])))
	blx = m.Env.PyDict_SetItem(m, bu, blv, blw)
	a = m.M
	if blx < 0 {
		goto J
	}
	aqu = m.G1
	bly = *(*int32)(unsafe.Add(a, uint32(aqu)+uint32(_consts[250])))
	blz = *(*int32)(unsafe.Add(a, uint32(aqu)+uint32(_consts[605])))
	blA = m.Env.PyDict_SetItem(m, bu, bly, blz)
	a = m.M
	if blA < 0 {
		goto J
	}
	u8 = m.G1
	EI = 0
	blB = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[606])))
	blC = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[253])))
	blD = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[1])))
	blE = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[607])))
	bv = Fn4932(m, u8+801296, EI, blB, EI, blC, blD, blE)
	a = m.M
	if bv == EI {
		goto J
	}
	blF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	blG = m.G1
	blH = *(*int32)(unsafe.Add(a, uint32(blG)+uint32(_consts[549])))
	aqv = m.Env.PyObject_CallObject(m, blH, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+56)) = aqv
	if aqv != 0 {
		goto zc
	}
	EJ = 0
	axh = bv
	axi = EJ
	axj = EJ
	axk = EJ
zd:
	Gd = 0
	N = e
	O = b
	P = Gd
	Q = axh
	R = bu
	S = Gd
	T = d
	U = c
	V = Gd
	W = 1711
	X = axi
	Y = axj
	Z = axk
	goto e
J:
	zQ = 0
	axh = zQ
	axi = zQ
	axj = zQ
	axk = zQ
	goto zd
zc:
	blI = m.G1
	blJ = *(*int32)(unsafe.Add(a, uint32(blI)+uint32(_consts[46])))
	je = Fn4925(m, blJ)
	a = m.M
	if je != 0 {
		goto ze
	}
	EK = 0
	axe = EK
	axf = EK
	axg = EK
zf:
	Gc = 0
	N = e
	O = b
	P = Gc
	Q = bv
	R = bu
	S = Gc
	T = d
	U = c
	V = Gc
	W = 1716
	X = axe
	Y = axf
	Z = axg
	goto e
ze:
	blK = m.G1
	aqw = *(*int32)(unsafe.Add(a, uint32(blK)+uint32(_consts[601])))
	blL = *(*int32)(unsafe.Add(a, uint32(je)+4))
	aqx = *(*int32)(unsafe.Add(a, uint32(blL)+72))
	if aqx == 0 {
		goto zg
	}
	blM = m.T0[aqx].(func(*base.Module, int32, int32) int32)(m, je, aqw)
	a = m.M
	EL = blM
zh:
	if EL != 0 {
		goto zi
	}
	aqy = 0
	axe = je
	axf = aqy
	axg = aqy
	goto zf
zg:
	blN = m.Env.PyObject_GetAttr(m, je, aqw)
	a = m.M
	EL = blN
	goto zh
zi:
	aqz = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < aqz {
		goto oD
	}
	aqA = aqz + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = aqA
	if aqA != 0 {
		goto oD
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
oD:
	*(*int32)(unsafe.Add(a, uint32(bv)+76)) = bu
	blO = *(*int32)(unsafe.Add(a, uint32(bv)+56))
	*(*int32)(unsafe.Add(a, uint32(blO)+8)) = EL
	blP = m.G2
	*(*int32)(unsafe.Add(a, uint32(bv)+72)) = blP + 2575
	u9 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < u9 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = u9 + 1
	if u9 == 1073741823 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = u9
	if u9 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ch:
	blQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	blR = m.G9
	blS = m.G1
	aqB = *(*int32)(unsafe.Add(a, uint32(blS)+uint32(_consts[608])))
	if blQ != blR {
		goto zj
	}
	blT = m.Env.PyDict_SetItem(m, c, aqB, bv)
	a = m.M
	aqC = blT
zk:
	if 0 <= aqC {
		goto zl
	}
	zm = 0
	f = e
	g = b
	h = zm
	i = bv
	j = zm
	k = d
	l = c
	n = zm
	o = 1711
	p = zm
	goto a
zj:
	blU = m.Env.PyObject_SetItem(m, c, aqB, bv)
	a = m.M
	aqC = blU
	goto zk
zl:
	aqD = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aqD {
		goto oE
	}
	aqE = aqD + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = aqE
	if aqE != 0 {
		goto oE
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
oE:
	a5 = m.Env.PyDict_New(m)
	a = m.M
	if a5 == 0 {
		u = d
		v = c
		w = 1756
		goto c
	}
	aqF = m.G1
	blV = *(*int32)(unsafe.Add(a, uint32(aqF)+uint32(_consts[557])))
	blW = *(*int32)(unsafe.Add(a, uint32(aqF)+uint32(_consts[278])))
	blX = m.Env.PyDict_SetItem(m, a5, blV, blW)
	a = m.M
	if blX < 0 {
		goto N
	}
	aqG = m.G1
	blY = *(*int32)(unsafe.Add(a, uint32(aqG)+uint32(_consts[597])))
	blZ = *(*int32)(unsafe.Add(a, uint32(aqG)+uint32(_consts[64])))
	bl0 = m.Env.PyDict_SetItem(m, a5, blY, blZ)
	a = m.M
	if bl0 < 0 {
		goto N
	}
	aqH = m.G1
	bl1 = *(*int32)(unsafe.Add(a, uint32(aqH)+uint32(_consts[520])))
	bl2 = *(*int32)(unsafe.Add(a, uint32(aqH)+uint32(_consts[96])))
	bl3 = m.Env.PyDict_SetItem(m, a5, bl1, bl2)
	a = m.M
	if bl3 < 0 {
		goto N
	}
	aqI = m.G1
	bl4 = *(*int32)(unsafe.Add(a, uint32(aqI)+uint32(_consts[603])))
	bl5 = *(*int32)(unsafe.Add(a, uint32(aqI)+uint32(_consts[609])))
	bl6 = m.Env.PyDict_SetItem(m, a5, bl4, bl5)
	a = m.M
	if bl6 < 0 {
		goto N
	}
	aqJ = m.G1
	bl7 = *(*int32)(unsafe.Add(a, uint32(aqJ)+uint32(_consts[262])))
	bl8 = *(*int32)(unsafe.Add(a, uint32(aqJ)+uint32(_consts[64])))
	bl9 = m.Env.PyDict_SetItem(m, a5, bl7, bl8)
	a = m.M
	if bl9 < 0 {
		goto N
	}
	aqK = m.G1
	bma = *(*int32)(unsafe.Add(a, uint32(aqK)+uint32(_consts[250])))
	bmb = *(*int32)(unsafe.Add(a, uint32(aqK)+uint32(_consts[610])))
	bmc = m.Env.PyDict_SetItem(m, a5, bma, bmb)
	a = m.M
	if bmc < 0 {
		goto N
	}
	va = m.G1
	aqL = 0
	bmd = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[611])))
	bme = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[253])))
	bmf = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[1])))
	bmg = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[612])))
	bw = Fn4932(m, va+801312, aqL, bmd, aqL, bme, bmf, bmg)
	a = m.M
	if bw != 0 {
		goto zm
	}
	zn = 0
	f = e
	g = b
	h = zn
	i = a5
	j = zn
	k = d
	l = c
	n = zn
	o = 1756
	p = zn
	goto a
N:
	zP = 0
	f = e
	g = b
	h = zP
	i = a5
	j = zP
	k = d
	l = c
	n = zP
	o = 1756
	p = zP
	goto a
zm:
	bmh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	bmi = m.G1
	bmj = *(*int32)(unsafe.Add(a, uint32(bmi)+uint32(_consts[549])))
	aqM = m.Env.PyObject_CallObject(m, bmj, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+56)) = aqM
	if aqM != 0 {
		goto zn
	}
	EM = 0
	axa = a5
	axb = EM
	axc = EM
	axd = EM
zo:
	Gb = 0
	N = e
	O = b
	P = Gb
	Q = axa
	R = bw
	S = Gb
	T = d
	U = c
	V = Gb
	W = 1756
	X = axb
	Y = axc
	Z = axd
	goto e
zn:
	bmk = m.G1
	bml = *(*int32)(unsafe.Add(a, uint32(bmk)+uint32(_consts[46])))
	jf = Fn4925(m, bml)
	a = m.M
	if jf == 0 {
		qA = 0
		N = e
		O = b
		P = qA
		Q = a5
		R = bw
		S = qA
		T = d
		U = c
		V = qA
		W = 1769
		X = qA
		Y = qA
		Z = qA
		goto e
	}
	bmm = m.G1
	aqN = *(*int32)(unsafe.Add(a, uint32(bmm)+uint32(_consts[601])))
	bmn = *(*int32)(unsafe.Add(a, uint32(jf)+4))
	aqO = *(*int32)(unsafe.Add(a, uint32(bmn)+72))
	if aqO == 0 {
		goto zp
	}
	bmo = m.T0[aqO].(func(*base.Module, int32, int32) int32)(m, jf, aqN)
	a = m.M
	EN = bmo
zq:
	if EN != 0 {
		goto zr
	}
	EO = 0
	Am = jf
	An = EO
	Ao = a5
	Ap = bw
	Aq = EO
	Ar = d
	As = c
	At = EO
	Au = 1769
	goto ah
zp:
	bmp = m.Env.PyObject_GetAttr(m, jf, aqN)
	a = m.M
	EN = bmp
	goto zq
zr:
	aqP = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < aqP {
		goto oF
	}
	aqQ = aqP + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = aqQ
	if aqQ != 0 {
		goto oF
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
oF:
	*(*int32)(unsafe.Add(a, uint32(bw)+76)) = a5
	bmq = *(*int32)(unsafe.Add(a, uint32(bw)+56))
	*(*int32)(unsafe.Add(a, uint32(bmq)+8)) = EN
	bmr = m.G2
	*(*int32)(unsafe.Add(a, uint32(bw)+72)) = bmr + 2576
	vb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < vb {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = vb + 1
	if vb == 1073741823 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = vb
	if vb != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ci:
	bms = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bmt = m.G9
	bmu = m.G1
	aqR = *(*int32)(unsafe.Add(a, uint32(bmu)+uint32(_consts[613])))
	if bms != bmt {
		goto zs
	}
	bmv = m.Env.PyDict_SetItem(m, c, aqR, bw)
	a = m.M
	aqS = bmv
zt:
	if 0 <= aqS {
		goto zu
	}
	zo = 0
	axa = zo
	axb = zo
	axc = zo
	axd = zo
	goto zo
zs:
	bmw = m.Env.PyObject_SetItem(m, c, aqR, bw)
	a = m.M
	aqS = bmw
	goto zt
zu:
	aqT = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < aqT {
		goto oG
	}
	aqU = aqT + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = aqU
	if aqU != 0 {
		goto oG
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
oG:
	e4 = m.Env.PyDict_New(m)
	a = m.M
	if e4 == 0 {
		u = d
		v = c
		w = 1806
		goto c
	}
	aqV = m.G1
	bmx = *(*int32)(unsafe.Add(a, uint32(aqV)+uint32(_consts[614])))
	bmy = *(*int32)(unsafe.Add(a, uint32(aqV)+uint32(_consts[64])))
	bmz = m.Env.PyDict_SetItem(m, e4, bmx, bmy)
	a = m.M
	if bmz < 0 {
		goto cj
	}
	aqW = m.G1
	bmA = *(*int32)(unsafe.Add(a, uint32(aqW)+uint32(_consts[250])))
	bmB = *(*int32)(unsafe.Add(a, uint32(aqW)+uint32(_consts[292])))
	bmC = m.Env.PyDict_SetItem(m, e4, bmA, bmB)
	a = m.M
	if bmC < 0 {
		goto cj
	}
	vc = m.G1
	EP = 0
	bmD = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[615])))
	bmE = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[253])))
	bmF = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[1])))
	bmG = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[616])))
	e5 = Fn4932(m, vc+801328, EP, bmD, EP, bmE, bmF, bmG)
	a = m.M
	if e5 == EP {
		goto cj
	}
	bmH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e5)+76)) = e4
	vd = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < vd {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = vd + 1
	if vd == 1073741823 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = vd
	if vd != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
ck:
	bmI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bmJ = m.G9
	bmK = m.G1
	aqX = *(*int32)(unsafe.Add(a, uint32(bmK)+uint32(_consts[617])))
	if bmI != bmJ {
		goto zv
	}
	bmL = m.Env.PyDict_SetItem(m, c, aqX, e5)
	a = m.M
	aqY = bmL
zw:
	if 0 <= aqY {
		goto zx
	}
	zp = 0
	f = e
	g = b
	h = zp
	i = e5
	j = zp
	k = d
	l = c
	n = zp
	o = 1806
	p = zp
	goto a
cj:
	mC = 0
	N = e
	O = b
	P = mC
	Q = mC
	R = e4
	S = mC
	T = d
	U = c
	V = mC
	W = 1806
	X = mC
	Y = mC
	Z = mC
	goto e
zv:
	bmM = m.Env.PyObject_SetItem(m, c, aqX, e5)
	a = m.M
	aqY = bmM
	goto zw
zx:
	aqZ = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < aqZ {
		goto oH
	}
	aq0 = aqZ + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = aq0
	if aq0 != 0 {
		goto oH
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
oH:
	jg = m.Env.PyDict_New(m)
	a = m.M
	if jg == 0 {
		u = d
		v = c
		w = 1836
		goto c
	}
	aq1 = m.G1
	bmN = *(*int32)(unsafe.Add(a, uint32(aq1)+uint32(_consts[250])))
	bmO = *(*int32)(unsafe.Add(a, uint32(aq1)+uint32(_consts[292])))
	bmP = m.Env.PyDict_SetItem(m, jg, bmN, bmO)
	a = m.M
	if bmP < 0 {
		goto oI
	}
	ve = m.G1
	EQ = 0
	bmQ = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[618])))
	bmR = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[253])))
	bmS = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[1])))
	bmT = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[619])))
	e6 = Fn4932(m, ve+801344, EQ, bmQ, EQ, bmR, bmS, bmT)
	a = m.M
	if e6 == EQ {
		goto oI
	}
	bmU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e6)+76)) = jg
	vf = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < vf {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(jg))) = vf + 1
	if vf == 1073741823 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(jg))) = vf
	if vf != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
cl:
	bmV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bmW = m.G9
	bmX = m.G1
	aq2 = *(*int32)(unsafe.Add(a, uint32(bmX)+uint32(_consts[620])))
	if bmV != bmW {
		goto zy
	}
	bmY = m.Env.PyDict_SetItem(m, c, aq2, e6)
	a = m.M
	aq3 = bmY
zz:
	if 0 <= aq3 {
		goto zA
	}
	lP = 0
	N = e
	O = b
	P = lP
	Q = lP
	R = e6
	S = lP
	T = d
	U = c
	V = lP
	W = 1836
	X = lP
	Y = lP
	Z = lP
	goto e
oI:
	zO = 0
	f = e
	g = b
	h = zO
	i = jg
	j = zO
	k = d
	l = c
	n = zO
	o = 1836
	p = zO
	goto a
zy:
	bmZ = m.Env.PyObject_SetItem(m, c, aq2, e6)
	a = m.M
	aq3 = bmZ
	goto zz
zA:
	aq4 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < aq4 {
		goto oJ
	}
	aq5 = aq4 + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = aq5
	if aq5 != 0 {
		goto oJ
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
oJ:
	jh = m.Env.PyDict_New(m)
	a = m.M
	if jh == 0 {
		u = d
		v = c
		w = 1843
		goto c
	}
	aq6 = m.G1
	bm0 = *(*int32)(unsafe.Add(a, uint32(aq6)+uint32(_consts[250])))
	bm1 = *(*int32)(unsafe.Add(a, uint32(aq6)+uint32(_consts[292])))
	bm2 = m.Env.PyDict_SetItem(m, jh, bm0, bm1)
	a = m.M
	if bm2 < 0 {
		goto oK
	}
	vg = m.G1
	ER = 0
	bm3 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[621])))
	bm4 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[253])))
	bm5 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[1])))
	bm6 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[622])))
	e7 = Fn4932(m, vg+801360, ER, bm3, ER, bm4, bm5, bm6)
	a = m.M
	if e7 == ER {
		goto oK
	}
	bm7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e7)+76)) = jh
	vh = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < vh {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(jh))) = vh + 1
	if vh == 1073741823 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(jh))) = vh
	if vh != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
cm:
	bm8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm9 = m.G9
	bna = m.G1
	aq7 = *(*int32)(unsafe.Add(a, uint32(bna)+uint32(_consts[623])))
	if bm8 != bm9 {
		goto zB
	}
	bnb = m.Env.PyDict_SetItem(m, c, aq7, e7)
	a = m.M
	aq8 = bnb
zC:
	if 0 <= aq8 {
		goto zD
	}
	zq = 0
	f = e
	g = b
	h = zq
	i = e7
	j = zq
	k = d
	l = c
	n = zq
	o = 1843
	p = zq
	goto a
oK:
	mB = 0
	N = e
	O = b
	P = mB
	Q = mB
	R = jh
	S = mB
	T = d
	U = c
	V = mB
	W = 1843
	X = mB
	Y = mB
	Z = mB
	goto e
zB:
	bnc = m.Env.PyObject_SetItem(m, c, aq7, e7)
	a = m.M
	aq8 = bnc
	goto zC
zD:
	aq9 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < aq9 {
		goto oL
	}
	ara = aq9 + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = ara
	if ara != 0 {
		goto oL
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
oL:
	e8 = m.Env.PyDict_New(m)
	a = m.M
	if e8 == 0 {
		u = d
		v = c
		w = 1854
		goto c
	}
	arb = m.G1
	bnd = *(*int32)(unsafe.Add(a, uint32(arb)+uint32(_consts[579])))
	bne = *(*int32)(unsafe.Add(a, uint32(arb)+uint32(_consts[64])))
	bnf = m.Env.PyDict_SetItem(m, e8, bnd, bne)
	a = m.M
	if bnf < 0 {
		goto cn
	}
	arc = m.G1
	bng = *(*int32)(unsafe.Add(a, uint32(arc)+uint32(_consts[250])))
	bnh = *(*int32)(unsafe.Add(a, uint32(arc)+uint32(_consts[292])))
	bni = m.Env.PyDict_SetItem(m, e8, bng, bnh)
	a = m.M
	if bni < 0 {
		goto cn
	}
	vi = m.G1
	ES = 0
	bnj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[624])))
	bnk = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[253])))
	bnl = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[1])))
	bnm = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[625])))
	e9 = Fn4932(m, vi+801376, ES, bnj, ES, bnk, bnl, bnm)
	a = m.M
	if e9 == ES {
		goto cn
	}
	bnn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e9)+76)) = e8
	vj = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < vj {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(e8))) = vj + 1
	if vj == 1073741823 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(e8))) = vj
	if vj != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
co:
	bno = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bnp = m.G9
	bnq = m.G1
	ard = *(*int32)(unsafe.Add(a, uint32(bnq)+uint32(_consts[626])))
	if bno != bnp {
		goto zE
	}
	bnr = m.Env.PyDict_SetItem(m, c, ard, e9)
	a = m.M
	are = bnr
zF:
	if 0 <= are {
		goto zG
	}
	lQ = 0
	N = e
	O = b
	P = lQ
	Q = lQ
	R = e9
	S = lQ
	T = d
	U = c
	V = lQ
	W = 1854
	X = lQ
	Y = lQ
	Z = lQ
	goto e
cn:
	zN = 0
	f = e
	g = b
	h = zN
	i = e8
	j = zN
	k = d
	l = c
	n = zN
	o = 1854
	p = zN
	goto a
zE:
	bns = m.Env.PyObject_SetItem(m, c, ard, e9)
	a = m.M
	are = bns
	goto zF
zG:
	arf = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < arf {
		goto oM
	}
	arg = arf + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = arg
	if arg != 0 {
		goto oM
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
oM:
	fa = m.Env.PyDict_New(m)
	a = m.M
	if fa == 0 {
		u = d
		v = c
		w = 1859
		goto c
	}
	arh = m.G1
	bnt = *(*int32)(unsafe.Add(a, uint32(arh)+uint32(_consts[627])))
	bnu = *(*int32)(unsafe.Add(a, uint32(arh)+uint32(_consts[64])))
	bnv = m.Env.PyDict_SetItem(m, fa, bnt, bnu)
	a = m.M
	if bnv < 0 {
		goto cp
	}
	ari = m.G1
	bnw = *(*int32)(unsafe.Add(a, uint32(ari)+uint32(_consts[250])))
	bnx = *(*int32)(unsafe.Add(a, uint32(ari)+uint32(_consts[292])))
	bny = m.Env.PyDict_SetItem(m, fa, bnw, bnx)
	a = m.M
	if bny < 0 {
		goto cp
	}
	vk = m.G1
	ET = 0
	bnz = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[628])))
	bnA = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[253])))
	bnB = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[1])))
	bnC = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[629])))
	fb = Fn4932(m, vk+801392, ET, bnz, ET, bnA, bnB, bnC)
	a = m.M
	if fb == ET {
		goto cp
	}
	bnD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fb)+76)) = fa
	vl = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < vl {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = vl + 1
	if vl == 1073741823 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = vl
	if vl != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
cq:
	bnE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bnF = m.G9
	bnG = m.G1
	arj = *(*int32)(unsafe.Add(a, uint32(bnG)+uint32(_consts[630])))
	if bnE != bnF {
		goto zH
	}
	bnH = m.Env.PyDict_SetItem(m, c, arj, fb)
	a = m.M
	ark = bnH
zI:
	if 0 <= ark {
		goto zJ
	}
	zr = 0
	f = e
	g = b
	h = zr
	i = fb
	j = zr
	k = d
	l = c
	n = zr
	o = 1859
	p = zr
	goto a
cp:
	mA = 0
	N = e
	O = b
	P = mA
	Q = mA
	R = fa
	S = mA
	T = d
	U = c
	V = mA
	W = 1859
	X = mA
	Y = mA
	Z = mA
	goto e
zH:
	bnI = m.Env.PyObject_SetItem(m, c, arj, fb)
	a = m.M
	ark = bnI
	goto zI
zJ:
	arl = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < arl {
		goto oN
	}
	arm = arl + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = arm
	if arm != 0 {
		goto oN
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
oN:
	fc = m.Env.PyDict_New(m)
	a = m.M
	if fc == 0 {
		u = d
		v = c
		w = 1898
		goto c
	}
	arn = m.G1
	bnJ = *(*int32)(unsafe.Add(a, uint32(arn)+uint32(_consts[447])))
	bnK = *(*int32)(unsafe.Add(a, uint32(arn)+uint32(_consts[64])))
	bnL = m.Env.PyDict_SetItem(m, fc, bnJ, bnK)
	a = m.M
	if bnL < 0 {
		goto cr
	}
	aro = m.G1
	bnM = *(*int32)(unsafe.Add(a, uint32(aro)+uint32(_consts[250])))
	bnN = *(*int32)(unsafe.Add(a, uint32(aro)+uint32(_consts[292])))
	bnO = m.Env.PyDict_SetItem(m, fc, bnM, bnN)
	a = m.M
	if bnO < 0 {
		goto cr
	}
	vm = m.G1
	EU = 0
	bnP = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[631])))
	bnQ = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[253])))
	bnR = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[1])))
	bnS = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[632])))
	fd = Fn4932(m, vm+801408, EU, bnP, EU, bnQ, bnR, bnS)
	a = m.M
	if fd == EU {
		goto cr
	}
	bnT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fd)+76)) = fc
	vn = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < vn {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = vn + 1
	if vn == 1073741823 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = vn
	if vn != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
cs:
	bnU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bnV = m.G9
	bnW = m.G1
	arp = *(*int32)(unsafe.Add(a, uint32(bnW)+uint32(_consts[633])))
	if bnU != bnV {
		goto zK
	}
	bnX = m.Env.PyDict_SetItem(m, c, arp, fd)
	a = m.M
	arq = bnX
zL:
	if 0 <= arq {
		goto zM
	}
	lR = 0
	N = e
	O = b
	P = lR
	Q = lR
	R = fd
	S = lR
	T = d
	U = c
	V = lR
	W = 1898
	X = lR
	Y = lR
	Z = lR
	goto e
cr:
	zM = 0
	f = e
	g = b
	h = zM
	i = fc
	j = zM
	k = d
	l = c
	n = zM
	o = 1898
	p = zM
	goto a
zK:
	bnY = m.Env.PyObject_SetItem(m, c, arp, fd)
	a = m.M
	arq = bnY
	goto zL
zM:
	arr = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < arr {
		goto oO
	}
	ars = arr + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = ars
	if ars != 0 {
		goto oO
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
oO:
	fe = m.Env.PyDict_New(m)
	a = m.M
	if fe == 0 {
		u = d
		v = c
		w = 1921
		goto c
	}
	art = m.G1
	bnZ = *(*int32)(unsafe.Add(a, uint32(art)+uint32(_consts[627])))
	bn0 = *(*int32)(unsafe.Add(a, uint32(art)+uint32(_consts[64])))
	bn1 = m.Env.PyDict_SetItem(m, fe, bnZ, bn0)
	a = m.M
	if bn1 < 0 {
		goto ct
	}
	aru = m.G1
	bn2 = *(*int32)(unsafe.Add(a, uint32(aru)+uint32(_consts[250])))
	bn3 = *(*int32)(unsafe.Add(a, uint32(aru)+uint32(_consts[634])))
	bn4 = m.Env.PyDict_SetItem(m, fe, bn2, bn3)
	a = m.M
	if bn4 < 0 {
		goto ct
	}
	vo = m.G1
	EV = 0
	bn5 = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[635])))
	bn6 = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[253])))
	bn7 = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[1])))
	bn8 = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[636])))
	ff = Fn4932(m, vo+801424, EV, bn5, EV, bn6, bn7, bn8)
	a = m.M
	if ff == EV {
		goto ct
	}
	bn9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ff)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ff)+76)) = fe
	vp = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < vp {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = vp + 1
	if vp == 1073741823 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = vp
	if vp != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
cu:
	boa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bob = m.G9
	boc = m.G1
	arv = *(*int32)(unsafe.Add(a, uint32(boc)+uint32(_consts[637])))
	if boa != bob {
		goto zN
	}
	bod = m.Env.PyDict_SetItem(m, c, arv, ff)
	a = m.M
	arw = bod
zO:
	if 0 <= arw {
		goto zP
	}
	zs = 0
	f = e
	g = b
	h = zs
	i = ff
	j = zs
	k = d
	l = c
	n = zs
	o = 1921
	p = zs
	goto a
ct:
	mz = 0
	N = e
	O = b
	P = mz
	Q = mz
	R = fe
	S = mz
	T = d
	U = c
	V = mz
	W = 1921
	X = mz
	Y = mz
	Z = mz
	goto e
zN:
	boe = m.Env.PyObject_SetItem(m, c, arv, ff)
	a = m.M
	arw = boe
	goto zO
zP:
	arx = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < arx {
		goto oP
	}
	ary = arx + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = ary
	if ary != 0 {
		goto oP
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
oP:
	fg = m.Env.PyDict_New(m)
	a = m.M
	if fg == 0 {
		u = d
		v = c
		w = 1927
		goto c
	}
	arz = m.G1
	bof = *(*int32)(unsafe.Add(a, uint32(arz)+uint32(_consts[638])))
	bog = *(*int32)(unsafe.Add(a, uint32(arz)+uint32(_consts[64])))
	boh = m.Env.PyDict_SetItem(m, fg, bof, bog)
	a = m.M
	if boh < 0 {
		goto cv
	}
	arA = m.G1
	boi = *(*int32)(unsafe.Add(a, uint32(arA)+uint32(_consts[250])))
	boj = *(*int32)(unsafe.Add(a, uint32(arA)+uint32(_consts[292])))
	bok = m.Env.PyDict_SetItem(m, fg, boi, boj)
	a = m.M
	if bok < 0 {
		goto cv
	}
	vq = m.G1
	EW = 0
	bol = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[639])))
	bom = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[253])))
	bon = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[1])))
	boo = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[640])))
	fh = Fn4932(m, vq+801440, EW, bol, EW, bom, bon, boo)
	a = m.M
	if fh == EW {
		goto cv
	}
	bop = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fh)+76)) = fg
	vr = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < vr {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = vr + 1
	if vr == 1073741823 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = vr
	if vr != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
cw:
	boq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bor = m.G9
	bos = m.G1
	arB = *(*int32)(unsafe.Add(a, uint32(bos)+uint32(_consts[641])))
	if boq != bor {
		goto zQ
	}
	bot = m.Env.PyDict_SetItem(m, c, arB, fh)
	a = m.M
	arC = bot
zR:
	if 0 <= arC {
		goto zS
	}
	lS = 0
	N = e
	O = b
	P = lS
	Q = lS
	R = fh
	S = lS
	T = d
	U = c
	V = lS
	W = 1927
	X = lS
	Y = lS
	Z = lS
	goto e
cv:
	zL = 0
	f = e
	g = b
	h = zL
	i = fg
	j = zL
	k = d
	l = c
	n = zL
	o = 1927
	p = zL
	goto a
zQ:
	bou = m.Env.PyObject_SetItem(m, c, arB, fh)
	a = m.M
	arC = bou
	goto zR
zS:
	arD = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < arD {
		goto oQ
	}
	arE = arD + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = arE
	if arE != 0 {
		goto oQ
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
oQ:
	ji = m.Env.PyDict_New(m)
	a = m.M
	if ji == 0 {
		u = d
		v = c
		w = 1955
		goto c
	}
	arF = m.G1
	bov = *(*int32)(unsafe.Add(a, uint32(arF)+uint32(_consts[250])))
	bow = *(*int32)(unsafe.Add(a, uint32(arF)+uint32(_consts[292])))
	box = m.Env.PyDict_SetItem(m, ji, bov, bow)
	a = m.M
	if box < 0 {
		goto oR
	}
	vs = m.G1
	EX = 0
	boy = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[642])))
	boz = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[253])))
	boA = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[1])))
	boB = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[643])))
	fi = Fn4932(m, vs+801456, EX, boy, EX, boz, boA, boB)
	a = m.M
	if fi == EX {
		goto oR
	}
	boC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fi)+76)) = ji
	vt = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < vt {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(ji))) = vt + 1
	if vt == 1073741823 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(ji))) = vt
	if vt != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, ji)
	a = m.M
cx:
	boD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	boE = m.G9
	boF = m.G1
	arG = *(*int32)(unsafe.Add(a, uint32(boF)+uint32(_consts[644])))
	if boD != boE {
		goto zT
	}
	boG = m.Env.PyDict_SetItem(m, c, arG, fi)
	a = m.M
	arH = boG
zU:
	if 0 <= arH {
		goto zV
	}
	zt = 0
	f = e
	g = b
	h = zt
	i = fi
	j = zt
	k = d
	l = c
	n = zt
	o = 1955
	p = zt
	goto a
oR:
	my = 0
	N = e
	O = b
	P = my
	Q = my
	R = ji
	S = my
	T = d
	U = c
	V = my
	W = 1955
	X = my
	Y = my
	Z = my
	goto e
zT:
	boH = m.Env.PyObject_SetItem(m, c, arG, fi)
	a = m.M
	arH = boH
	goto zU
zV:
	arI = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < arI {
		goto oS
	}
	arJ = arI + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = arJ
	if arJ != 0 {
		goto oS
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
oS:
	dr = m.Env.PyDict_New(m)
	a = m.M
	if dr == 0 {
		u = d
		v = c
		w = 1967
		goto c
	}
	arK = m.G1
	boI = *(*int32)(unsafe.Add(a, uint32(arK)+uint32(_consts[645])))
	boJ = *(*int32)(unsafe.Add(a, uint32(arK)+uint32(_consts[646])))
	boK = m.Env.PyDict_SetItem(m, dr, boI, boJ)
	a = m.M
	if boK < 0 {
		goto aD
	}
	arL = m.G1
	boL = *(*int32)(unsafe.Add(a, uint32(arL)+uint32(_consts[545])))
	boM = *(*int32)(unsafe.Add(a, uint32(arL)+uint32(_consts[647])))
	boN = m.Env.PyDict_SetItem(m, dr, boL, boM)
	a = m.M
	if boN < 0 {
		goto aD
	}
	arM = m.G1
	boO = *(*int32)(unsafe.Add(a, uint32(arM)+uint32(_consts[250])))
	boP = *(*int32)(unsafe.Add(a, uint32(arM)+uint32(_consts[292])))
	boQ = m.Env.PyDict_SetItem(m, dr, boO, boP)
	a = m.M
	if boQ < 0 {
		goto aD
	}
	vu = m.G1
	EY = 0
	boR = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[648])))
	boS = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[253])))
	boT = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[1])))
	boU = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[649])))
	fj = Fn4932(m, vu+801472, EY, boR, EY, boS, boT, boU)
	a = m.M
	if fj == EY {
		goto aD
	}
	boV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+76)) = dr
	vv = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < vv {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = vv + 1
	if vv == 1073741823 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = vv
	if vv != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
cy:
	boW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	boX = m.G9
	boY = m.G1
	arN = *(*int32)(unsafe.Add(a, uint32(boY)+uint32(_consts[650])))
	if boW != boX {
		goto zW
	}
	boZ = m.Env.PyDict_SetItem(m, c, arN, fj)
	a = m.M
	arO = boZ
zX:
	if 0 <= arO {
		goto zY
	}
	lT = 0
	N = e
	O = b
	P = lT
	Q = lT
	R = fj
	S = lT
	T = d
	U = c
	V = lT
	W = 1967
	X = lT
	Y = lT
	Z = lT
	goto e
aD:
	zK = 0
	f = e
	g = b
	h = zK
	i = dr
	j = zK
	k = d
	l = c
	n = zK
	o = 1967
	p = zK
	goto a
zW:
	bo0 = m.Env.PyObject_SetItem(m, c, arN, fj)
	a = m.M
	arO = bo0
	goto zX
zY:
	arP = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < arP {
		goto oT
	}
	arQ = arP + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = arQ
	if arQ != 0 {
		goto oT
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
oT:
	fk = m.Env.PyDict_New(m)
	a = m.M
	if fk == 0 {
		u = d
		v = c
		w = 2087
		goto c
	}
	arR = m.G1
	bo1 = *(*int32)(unsafe.Add(a, uint32(arR)+uint32(_consts[651])))
	bo2 = *(*int32)(unsafe.Add(a, uint32(arR)+uint32(_consts[259])))
	bo3 = m.Env.PyDict_SetItem(m, fk, bo1, bo2)
	a = m.M
	if bo3 < 0 {
		goto cz
	}
	arS = m.G1
	bo4 = *(*int32)(unsafe.Add(a, uint32(arS)+uint32(_consts[250])))
	bo5 = *(*int32)(unsafe.Add(a, uint32(arS)+uint32(_consts[652])))
	bo6 = m.Env.PyDict_SetItem(m, fk, bo4, bo5)
	a = m.M
	if bo6 < 0 {
		goto cz
	}
	vw = m.G1
	EZ = 0
	bo7 = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[653])))
	bo8 = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[253])))
	bo9 = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[1])))
	bpa = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[654])))
	fl = Fn4932(m, vw+801488, EZ, bo7, EZ, bo8, bo9, bpa)
	a = m.M
	if fl == EZ {
		goto cz
	}
	bpb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fl)+76)) = fk
	vx = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < vx {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = vx + 1
	if vx == 1073741823 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = vx
	if vx != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
cA:
	bpc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bpd = m.G9
	bpe = m.G1
	arT = *(*int32)(unsafe.Add(a, uint32(bpe)+uint32(_consts[655])))
	if bpc != bpd {
		goto zZ
	}
	bpf = m.Env.PyDict_SetItem(m, c, arT, fl)
	a = m.M
	arU = bpf
z0:
	if 0 <= arU {
		goto z1
	}
	zu = 0
	f = e
	g = b
	h = zu
	i = fl
	j = zu
	k = d
	l = c
	n = zu
	o = 2087
	p = zu
	goto a
cz:
	mx = 0
	N = e
	O = b
	P = mx
	Q = mx
	R = fk
	S = mx
	T = d
	U = c
	V = mx
	W = 2087
	X = mx
	Y = mx
	Z = mx
	goto e
zZ:
	bpg = m.Env.PyObject_SetItem(m, c, arT, fl)
	a = m.M
	arU = bpg
	goto z0
z1:
	arV = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < arV {
		goto oU
	}
	arW = arV + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = arW
	if arW != 0 {
		goto oU
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
oU:
	ds = m.Env.PyDict_New(m)
	a = m.M
	if ds == 0 {
		u = d
		v = c
		w = 2112
		goto c
	}
	arX = m.G1
	bph = *(*int32)(unsafe.Add(a, uint32(arX)+uint32(_consts[651])))
	bpi = *(*int32)(unsafe.Add(a, uint32(arX)+uint32(_consts[259])))
	bpj = m.Env.PyDict_SetItem(m, ds, bph, bpi)
	a = m.M
	if bpj < 0 {
		goto aE
	}
	arY = m.G1
	bpk = *(*int32)(unsafe.Add(a, uint32(arY)+uint32(_consts[656])))
	bpl = *(*int32)(unsafe.Add(a, uint32(arY)+uint32(_consts[657])))
	bpm = m.Env.PyDict_SetItem(m, ds, bpk, bpl)
	a = m.M
	if bpm < 0 {
		goto aE
	}
	arZ = m.G1
	bpn = *(*int32)(unsafe.Add(a, uint32(arZ)+uint32(_consts[250])))
	bpo = *(*int32)(unsafe.Add(a, uint32(arZ)+uint32(_consts[658])))
	bpp = m.Env.PyDict_SetItem(m, ds, bpn, bpo)
	a = m.M
	if bpp < 0 {
		goto aE
	}
	vy = m.G1
	E0 = 0
	bpq = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[659])))
	bpr = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[253])))
	bps = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[1])))
	bpt = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[660])))
	dt = Fn4932(m, vy+801504, E0, bpq, E0, bpr, bps, bpt)
	a = m.M
	if dt == E0 {
		goto aE
	}
	bpu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dt)
	a = m.M
	bpv = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(bpv)+uint32(_consts[661])))
	*(*int32)(unsafe.Add(a, uint32(dt)+64)) = E1
	ar0 = *(*int32)(unsafe.Add(a, uint32(E1)))
	if 1073741823 < ar0 {
		goto z2
	}
	*(*int32)(unsafe.Add(a, uint32(E1))) = ar0 + 1
z2:
	*(*int32)(unsafe.Add(a, uint32(dt)+76)) = ds
	vz = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < vz {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = vz + 1
	if vz == 1073741823 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = vz
	if vz != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
cB:
	bpw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bpx = m.G9
	bpy = m.G1
	ar1 = *(*int32)(unsafe.Add(a, uint32(bpy)+uint32(_consts[662])))
	if bpw != bpx {
		goto z3
	}
	bpz = m.Env.PyDict_SetItem(m, c, ar1, dt)
	a = m.M
	ar2 = bpz
z4:
	if 0 <= ar2 {
		goto z5
	}
	lU = 0
	N = e
	O = b
	P = lU
	Q = lU
	R = dt
	S = lU
	T = d
	U = c
	V = lU
	W = 2112
	X = lU
	Y = lU
	Z = lU
	goto e
aE:
	zJ = 0
	f = e
	g = b
	h = zJ
	i = ds
	j = zJ
	k = d
	l = c
	n = zJ
	o = 2112
	p = zJ
	goto a
z3:
	bpA = m.Env.PyObject_SetItem(m, c, ar1, dt)
	a = m.M
	ar2 = bpA
	goto z4
z5:
	ar3 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < ar3 {
		goto oV
	}
	ar4 = ar3 + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = ar4
	if ar4 != 0 {
		goto oV
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
oV:
	du = m.Env.PyDict_New(m)
	a = m.M
	if du == 0 {
		u = d
		v = c
		w = 2189
		goto c
	}
	ar5 = m.G1
	bpB = *(*int32)(unsafe.Add(a, uint32(ar5)+uint32(_consts[651])))
	bpC = *(*int32)(unsafe.Add(a, uint32(ar5)+uint32(_consts[259])))
	bpD = m.Env.PyDict_SetItem(m, du, bpB, bpC)
	a = m.M
	if bpD < 0 {
		goto aF
	}
	ar6 = m.G1
	bpE = *(*int32)(unsafe.Add(a, uint32(ar6)+uint32(_consts[656])))
	bpF = *(*int32)(unsafe.Add(a, uint32(ar6)+uint32(_consts[657])))
	bpG = m.Env.PyDict_SetItem(m, du, bpE, bpF)
	a = m.M
	if bpG < 0 {
		goto aF
	}
	ar7 = m.G1
	bpH = *(*int32)(unsafe.Add(a, uint32(ar7)+uint32(_consts[250])))
	bpI = *(*int32)(unsafe.Add(a, uint32(ar7)+uint32(_consts[663])))
	bpJ = m.Env.PyDict_SetItem(m, du, bpH, bpI)
	a = m.M
	if bpJ < 0 {
		goto aF
	}
	vA = m.G1
	E2 = 0
	bpK = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[664])))
	bpL = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[253])))
	bpM = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[1])))
	bpN = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[665])))
	dv = Fn4932(m, vA+801520, E2, bpK, E2, bpL, bpM, bpN)
	a = m.M
	if dv == E2 {
		goto aF
	}
	bpO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dv)
	a = m.M
	bpP = m.G1
	E3 = *(*int32)(unsafe.Add(a, uint32(bpP)+uint32(_consts[661])))
	*(*int32)(unsafe.Add(a, uint32(dv)+64)) = E3
	ar8 = *(*int32)(unsafe.Add(a, uint32(E3)))
	if 1073741823 < ar8 {
		goto z6
	}
	*(*int32)(unsafe.Add(a, uint32(E3))) = ar8 + 1
z6:
	*(*int32)(unsafe.Add(a, uint32(dv)+76)) = du
	vB = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < vB {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = vB + 1
	if vB == 1073741823 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = vB
	if vB != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
cC:
	bpQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bpR = m.G9
	bpS = m.G1
	ar9 = *(*int32)(unsafe.Add(a, uint32(bpS)+uint32(_consts[666])))
	if bpQ != bpR {
		goto z7
	}
	bpT = m.Env.PyDict_SetItem(m, c, ar9, dv)
	a = m.M
	asa = bpT
z8:
	if 0 <= asa {
		goto z9
	}
	zv = 0
	f = e
	g = b
	h = zv
	i = dv
	j = zv
	k = d
	l = c
	n = zv
	o = 2189
	p = zv
	goto a
aF:
	mw = 0
	N = e
	O = b
	P = mw
	Q = mw
	R = du
	S = mw
	T = d
	U = c
	V = mw
	W = 2189
	X = mw
	Y = mw
	Z = mw
	goto e
z7:
	bpU = m.Env.PyObject_SetItem(m, c, ar9, dv)
	a = m.M
	asa = bpU
	goto z8
z9:
	asb = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < asb {
		goto oW
	}
	asc = asb + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = asc
	if asc != 0 {
		goto oW
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
oW:
	fm = m.Env.PyDict_New(m)
	a = m.M
	if fm == 0 {
		u = d
		v = c
		w = 2258
		goto c
	}
	asd = m.G1
	bpV = *(*int32)(unsafe.Add(a, uint32(asd)+uint32(_consts[667])))
	bpW = *(*int32)(unsafe.Add(a, uint32(asd)+uint32(_consts[668])))
	bpX = m.Env.PyDict_SetItem(m, fm, bpV, bpW)
	a = m.M
	if bpX < 0 {
		goto cD
	}
	ase = m.G1
	bpY = *(*int32)(unsafe.Add(a, uint32(ase)+uint32(_consts[250])))
	bpZ = *(*int32)(unsafe.Add(a, uint32(ase)+uint32(_consts[292])))
	bp0 = m.Env.PyDict_SetItem(m, fm, bpY, bpZ)
	a = m.M
	if bp0 < 0 {
		goto cD
	}
	vC = m.G1
	E4 = 0
	bp1 = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[669])))
	bp2 = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[253])))
	bp3 = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[1])))
	bp4 = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[670])))
	fn = Fn4932(m, vC+801536, E4, bp1, E4, bp2, bp3, bp4)
	a = m.M
	if fn == E4 {
		goto cD
	}
	bp5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fn)+76)) = fm
	vD = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < vD {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = vD + 1
	if vD == 1073741823 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = vD
	if vD != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
cE:
	bp6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp7 = m.G9
	bp8 = m.G1
	asf = *(*int32)(unsafe.Add(a, uint32(bp8)+uint32(_consts[671])))
	if bp6 != bp7 {
		goto Aa
	}
	bp9 = m.Env.PyDict_SetItem(m, c, asf, fn)
	a = m.M
	asg = bp9
Ab:
	if 0 <= asg {
		goto Ac
	}
	lV = 0
	N = e
	O = b
	P = lV
	Q = lV
	R = fn
	S = lV
	T = d
	U = c
	V = lV
	W = 2258
	X = lV
	Y = lV
	Z = lV
	goto e
cD:
	zI = 0
	f = e
	g = b
	h = zI
	i = fm
	j = zI
	k = d
	l = c
	n = zI
	o = 2258
	p = zI
	goto a
Aa:
	bqa = m.Env.PyObject_SetItem(m, c, asf, fn)
	a = m.M
	asg = bqa
	goto Ab
Ac:
	ash = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < ash {
		goto oX
	}
	asi = ash + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = asi
	if asi != 0 {
		goto oX
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
oX:
	dw = m.Env.PyDict_New(m)
	a = m.M
	if dw == 0 {
		u = d
		v = c
		w = 2278
		goto c
	}
	asj = m.G1
	bqb = *(*int32)(unsafe.Add(a, uint32(asj)+uint32(_consts[672])))
	bqc = *(*int32)(unsafe.Add(a, uint32(asj)+uint32(_consts[673])))
	bqd = m.Env.PyDict_SetItem(m, dw, bqb, bqc)
	a = m.M
	if bqd < 0 {
		goto aG
	}
	ask = m.G1
	bqe = *(*int32)(unsafe.Add(a, uint32(ask)+uint32(_consts[674])))
	bqf = *(*int32)(unsafe.Add(a, uint32(ask)+uint32(_consts[675])))
	bqg = m.Env.PyDict_SetItem(m, dw, bqe, bqf)
	a = m.M
	if bqg < 0 {
		goto aG
	}
	asl = m.G1
	bqh = *(*int32)(unsafe.Add(a, uint32(asl)+uint32(_consts[250])))
	bqi = *(*int32)(unsafe.Add(a, uint32(asl)+uint32(_consts[676])))
	bqj = m.Env.PyDict_SetItem(m, dw, bqh, bqi)
	a = m.M
	if bqj < 0 {
		goto aG
	}
	vE = m.G1
	E5 = 0
	bqk = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[677])))
	bql = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[253])))
	bqm = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[1])))
	bqn = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[678])))
	fo = Fn4932(m, vE+801552, E5, bqk, E5, bql, bqm, bqn)
	a = m.M
	if fo == E5 {
		goto aG
	}
	bqo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fo)+76)) = dw
	vF = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < vF {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = vF + 1
	if vF == 1073741823 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = vF
	if vF != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
cF:
	bqp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bqq = m.G9
	bqr = m.G1
	asm = *(*int32)(unsafe.Add(a, uint32(bqr)+uint32(_consts[679])))
	if bqp != bqq {
		goto Ad
	}
	bqs = m.Env.PyDict_SetItem(m, c, asm, fo)
	a = m.M
	asn = bqs
Ae:
	if 0 <= asn {
		goto Af
	}
	zw = 0
	f = e
	g = b
	h = zw
	i = fo
	j = zw
	k = d
	l = c
	n = zw
	o = 2278
	p = zw
	goto a
aG:
	mv = 0
	N = e
	O = b
	P = mv
	Q = mv
	R = dw
	S = mv
	T = d
	U = c
	V = mv
	W = 2278
	X = mv
	Y = mv
	Z = mv
	goto e
Ad:
	bqt = m.Env.PyObject_SetItem(m, c, asm, fo)
	a = m.M
	asn = bqt
	goto Ae
Af:
	aso = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < aso {
		goto oY
	}
	asp = aso + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = asp
	if asp != 0 {
		goto oY
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
oY:
	fp = m.Env.PyDict_New(m)
	a = m.M
	if fp == 0 {
		u = d
		v = c
		w = 2328
		goto c
	}
	asq = m.G1
	bqu = *(*int32)(unsafe.Add(a, uint32(asq)+uint32(_consts[680])))
	bqv = *(*int32)(unsafe.Add(a, uint32(asq)+uint32(_consts[64])))
	bqw = m.Env.PyDict_SetItem(m, fp, bqu, bqv)
	a = m.M
	if bqw < 0 {
		goto cG
	}
	asr = m.G1
	bqx = *(*int32)(unsafe.Add(a, uint32(asr)+uint32(_consts[250])))
	bqy = *(*int32)(unsafe.Add(a, uint32(asr)+uint32(_consts[292])))
	bqz = m.Env.PyDict_SetItem(m, fp, bqx, bqy)
	a = m.M
	if bqz < 0 {
		goto cG
	}
	vG = m.G1
	E6 = 0
	bqA = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[681])))
	bqB = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[253])))
	bqC = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[1])))
	bqD = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[682])))
	fq = Fn4932(m, vG+801568, E6, bqA, E6, bqB, bqC, bqD)
	a = m.M
	if fq == E6 {
		goto cG
	}
	bqE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fq)+76)) = fp
	vH = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < vH {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = vH + 1
	if vH == 1073741823 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = vH
	if vH != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
cH:
	bqF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bqG = m.G9
	bqH = m.G1
	ass = *(*int32)(unsafe.Add(a, uint32(bqH)+uint32(_consts[683])))
	if bqF != bqG {
		goto Ag
	}
	bqI = m.Env.PyDict_SetItem(m, c, ass, fq)
	a = m.M
	ast = bqI
Ah:
	if 0 <= ast {
		goto Ai
	}
	lW = 0
	N = e
	O = b
	P = lW
	Q = lW
	R = fq
	S = lW
	T = d
	U = c
	V = lW
	W = 2328
	X = lW
	Y = lW
	Z = lW
	goto e
cG:
	zH = 0
	f = e
	g = b
	h = zH
	i = fp
	j = zH
	k = d
	l = c
	n = zH
	o = 2328
	p = zH
	goto a
Ag:
	bqJ = m.Env.PyObject_SetItem(m, c, ass, fq)
	a = m.M
	ast = bqJ
	goto Ah
Ai:
	asu = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < asu {
		goto oZ
	}
	asv = asu + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = asv
	if asv != 0 {
		goto oZ
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
oZ:
	bE = m.Env.PyDict_New(m)
	a = m.M
	if bE == 0 {
		u = d
		v = c
		w = 2343
		goto c
	}
	asw = m.G1
	bqK = *(*int32)(unsafe.Add(a, uint32(asw)+uint32(_consts[684])))
	bqL = *(*int32)(unsafe.Add(a, uint32(asw)+uint32(_consts[64])))
	bqM = m.Env.PyDict_SetItem(m, bE, bqK, bqL)
	a = m.M
	if bqM < 0 {
		goto O
	}
	asx = m.G1
	bqN = *(*int32)(unsafe.Add(a, uint32(asx)+uint32(_consts[685])))
	bqO = *(*int32)(unsafe.Add(a, uint32(asx)+uint32(_consts[686])))
	bqP = m.Env.PyDict_SetItem(m, bE, bqN, bqO)
	a = m.M
	if bqP < 0 {
		goto O
	}
	asy = m.G1
	bqQ = *(*int32)(unsafe.Add(a, uint32(asy)+uint32(_consts[687])))
	bqR = *(*int32)(unsafe.Add(a, uint32(asy)+uint32(_consts[688])))
	bqS = m.Env.PyDict_SetItem(m, bE, bqQ, bqR)
	a = m.M
	if bqS < 0 {
		goto O
	}
	asz = m.G1
	bqT = *(*int32)(unsafe.Add(a, uint32(asz)+uint32(_consts[689])))
	bqU = *(*int32)(unsafe.Add(a, uint32(asz)+uint32(_consts[251])))
	bqV = m.Env.PyDict_SetItem(m, bE, bqT, bqU)
	a = m.M
	if bqV < 0 {
		goto O
	}
	asA = m.G1
	bqW = *(*int32)(unsafe.Add(a, uint32(asA)+uint32(_consts[250])))
	bqX = *(*int32)(unsafe.Add(a, uint32(asA)+uint32(_consts[82])))
	bqY = m.Env.PyDict_SetItem(m, bE, bqW, bqX)
	a = m.M
	if bqY < 0 {
		goto O
	}
	vI = m.G1
	E7 = 0
	bqZ = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[690])))
	bq0 = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[253])))
	bq1 = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[1])))
	bq2 = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[691])))
	bx = Fn4932(m, vI+801584, E7, bqZ, E7, bq0, bq1, bq2)
	a = m.M
	if bx == E7 {
		goto O
	}
	bq3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	bq4 = m.G1
	bq5 = *(*int32)(unsafe.Add(a, uint32(bq4)+uint32(_consts[549])))
	asB = m.Env.PyObject_CallObject(m, bq5, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+56)) = asB
	if asB != 0 {
		goto Aj
	}
	E8 = 0
	aw6 = bx
	aw7 = E8
	aw8 = E8
	aw9 = E8
Ak:
	Ga = 0
	N = e
	O = b
	P = Ga
	Q = aw6
	R = bE
	S = Ga
	T = d
	U = c
	V = Ga
	W = 2343
	X = aw7
	Y = aw8
	Z = aw9
	goto e
O:
	zG = 0
	aw6 = zG
	aw7 = zG
	aw8 = zG
	aw9 = zG
	goto Ak
Aj:
	vJ = m.G1
	asC = 0
	bq6 = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[692])))
	bq7 = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[253])))
	bq8 = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[1])))
	bq9 = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[693])))
	E9 = Fn4932(m, vJ+801600, asC, bq6, asC, bq7, bq8, bq9)
	a = m.M
	if E9 == 0 {
		qB = 0
		N = e
		O = b
		P = qB
		Q = bx
		R = bE
		S = qB
		T = d
		U = c
		V = qB
		W = 2347
		X = qB
		Y = qB
		Z = qB
		goto e
	}
	bra = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+76)) = bE
	brb = m.G2
	*(*int32)(unsafe.Add(a, uint32(bx)+72)) = brb + 2577
	brc = *(*int32)(unsafe.Add(a, uint32(bx)+56))
	*(*int32)(unsafe.Add(a, uint32(brc)+8)) = E9
	vK = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < vK {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = vK + 1
	if vK == 1073741823 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = vK
	if vK != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
cI:
	brd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bre = m.G9
	brf = m.G1
	asD = *(*int32)(unsafe.Add(a, uint32(brf)+uint32(_consts[694])))
	if brd != bre {
		goto Al
	}
	brg = m.Env.PyDict_SetItem(m, c, asD, bx)
	a = m.M
	asE = brg
Am:
	if 0 <= asE {
		goto An
	}
	zx = 0
	f = e
	g = b
	h = zx
	i = bx
	j = zx
	k = d
	l = c
	n = zx
	o = 2343
	p = zx
	goto a
Al:
	brh = m.Env.PyObject_SetItem(m, c, asD, bx)
	a = m.M
	asE = brh
	goto Am
An:
	asF = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < asF {
		goto o0
	}
	asG = asF + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = asG
	if asG != 0 {
		goto o0
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
o0:
	cn = m.Env.PyDict_New(m)
	a = m.M
	if cn == 0 {
		u = d
		v = c
		w = 2406
		goto c
	}
	asH = m.G1
	bri = *(*int32)(unsafe.Add(a, uint32(asH)+uint32(_consts[255])))
	brj = *(*int32)(unsafe.Add(a, uint32(asH)+uint32(_consts[292])))
	brk = m.Env.PyDict_SetItem(m, cn, bri, brj)
	a = m.M
	if brk < 0 {
		goto aa
	}
	asI = m.G1
	brl = *(*int32)(unsafe.Add(a, uint32(asI)+uint32(_consts[695])))
	brm = *(*int32)(unsafe.Add(a, uint32(asI)+uint32(_consts[64])))
	brn = m.Env.PyDict_SetItem(m, cn, brl, brm)
	a = m.M
	if brn < 0 {
		goto aa
	}
	asJ = m.G1
	bro = *(*int32)(unsafe.Add(a, uint32(asJ)+uint32(_consts[689])))
	brp = *(*int32)(unsafe.Add(a, uint32(asJ)+uint32(_consts[251])))
	brq = m.Env.PyDict_SetItem(m, cn, bro, brp)
	a = m.M
	if brq < 0 {
		goto aa
	}
	asK = m.G1
	brr = *(*int32)(unsafe.Add(a, uint32(asK)+uint32(_consts[250])))
	brs = *(*int32)(unsafe.Add(a, uint32(asK)+uint32(_consts[292])))
	brt = m.Env.PyDict_SetItem(m, cn, brr, brs)
	a = m.M
	if brt < 0 {
		goto aa
	}
	vL = m.G1
	Fa = 0
	bru = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[696])))
	brv = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[253])))
	brw = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[1])))
	brx = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[697])))
	dx = Fn4932(m, vL+801616, Fa, bru, Fa, brv, brw, brx)
	a = m.M
	if dx == Fa {
		goto aa
	}
	bry = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dx)
	a = m.M
	brz = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(brz)+uint32(_consts[698])))
	*(*int32)(unsafe.Add(a, uint32(dx)+64)) = Fb
	asL = *(*int32)(unsafe.Add(a, uint32(Fb)))
	if 1073741823 < asL {
		goto Ao
	}
	*(*int32)(unsafe.Add(a, uint32(Fb))) = asL + 1
Ao:
	*(*int32)(unsafe.Add(a, uint32(dx)+76)) = cn
	vM = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < vM {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = vM + 1
	if vM == 1073741823 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = vM
	if vM != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
cJ:
	brA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	brB = m.G9
	brC = m.G1
	asM = *(*int32)(unsafe.Add(a, uint32(brC)+uint32(_consts[699])))
	if brA != brB {
		goto Ap
	}
	brD = m.Env.PyDict_SetItem(m, c, asM, dx)
	a = m.M
	asN = brD
Aq:
	if 0 <= asN {
		goto Ar
	}
	lX = 0
	N = e
	O = b
	P = lX
	Q = lX
	R = dx
	S = lX
	T = d
	U = c
	V = lX
	W = 2406
	X = lX
	Y = lX
	Z = lX
	goto e
aa:
	zF = 0
	f = e
	g = b
	h = zF
	i = cn
	j = zF
	k = d
	l = c
	n = zF
	o = 2406
	p = zF
	goto a
Ap:
	brE = m.Env.PyObject_SetItem(m, c, asM, dx)
	a = m.M
	asN = brE
	goto Aq
Ar:
	asO = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < asO {
		goto o1
	}
	asP = asO + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = asP
	if asP != 0 {
		goto o1
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
o1:
	dy = m.Env.PyDict_New(m)
	a = m.M
	if dy == 0 {
		u = d
		v = c
		w = 2484
		goto c
	}
	asQ = m.G1
	brF = *(*int32)(unsafe.Add(a, uint32(asQ)+uint32(_consts[255])))
	brG = *(*int32)(unsafe.Add(a, uint32(asQ)+uint32(_consts[292])))
	brH = m.Env.PyDict_SetItem(m, dy, brF, brG)
	a = m.M
	if brH < 0 {
		goto aH
	}
	asR = m.G1
	brI = *(*int32)(unsafe.Add(a, uint32(asR)+uint32(_consts[695])))
	brJ = *(*int32)(unsafe.Add(a, uint32(asR)+uint32(_consts[64])))
	brK = m.Env.PyDict_SetItem(m, dy, brI, brJ)
	a = m.M
	if brK < 0 {
		goto aH
	}
	asS = m.G1
	brL = *(*int32)(unsafe.Add(a, uint32(asS)+uint32(_consts[250])))
	brM = *(*int32)(unsafe.Add(a, uint32(asS)+uint32(_consts[292])))
	brN = m.Env.PyDict_SetItem(m, dy, brL, brM)
	a = m.M
	if brN < 0 {
		goto aH
	}
	vN = m.G1
	Fc = 0
	brO = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[700])))
	brP = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[253])))
	brQ = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[1])))
	brR = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[701])))
	fr = Fn4932(m, vN+801632, Fc, brO, Fc, brP, brQ, brR)
	a = m.M
	if fr == Fc {
		goto aH
	}
	brS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fr)+76)) = dy
	vO = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < vO {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = vO + 1
	if vO == 1073741823 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = vO
	if vO != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
cK:
	brT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	brU = m.G9
	brV = m.G1
	asT = *(*int32)(unsafe.Add(a, uint32(brV)+uint32(_consts[702])))
	if brT != brU {
		goto As
	}
	brW = m.Env.PyDict_SetItem(m, c, asT, fr)
	a = m.M
	asU = brW
At:
	if 0 <= asU {
		goto Au
	}
	zy = 0
	f = e
	g = b
	h = zy
	i = fr
	j = zy
	k = d
	l = c
	n = zy
	o = 2484
	p = zy
	goto a
aH:
	mu = 0
	N = e
	O = b
	P = mu
	Q = mu
	R = dy
	S = mu
	T = d
	U = c
	V = mu
	W = 2484
	X = mu
	Y = mu
	Z = mu
	goto e
As:
	brX = m.Env.PyObject_SetItem(m, c, asT, fr)
	a = m.M
	asU = brX
	goto At
Au:
	asV = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < asV {
		goto o2
	}
	asW = asV + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = asW
	if asW != 0 {
		goto o2
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
o2:
	fs = m.Env.PyDict_New(m)
	a = m.M
	if fs == 0 {
		u = d
		v = c
		w = 2500
		goto c
	}
	asX = m.G1
	brY = *(*int32)(unsafe.Add(a, uint32(asX)+uint32(_consts[558])))
	brZ = *(*int32)(unsafe.Add(a, uint32(asX)+uint32(_consts[73])))
	br0 = m.Env.PyDict_SetItem(m, fs, brY, brZ)
	a = m.M
	if br0 < 0 {
		goto cL
	}
	asY = m.G1
	br1 = *(*int32)(unsafe.Add(a, uint32(asY)+uint32(_consts[250])))
	br2 = *(*int32)(unsafe.Add(a, uint32(asY)+uint32(_consts[703])))
	br3 = m.Env.PyDict_SetItem(m, fs, br1, br2)
	a = m.M
	if br3 < 0 {
		goto cL
	}
	vP = m.G1
	Fd = 0
	br4 = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[704])))
	br5 = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[253])))
	br6 = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[1])))
	br7 = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[705])))
	ft = Fn4932(m, vP+801648, Fd, br4, Fd, br5, br6, br7)
	a = m.M
	if ft == Fd {
		goto cL
	}
	br8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ft)+76)) = fs
	vQ = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < vQ {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = vQ + 1
	if vQ == 1073741823 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = vQ
	if vQ != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
cM:
	br9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bsa = m.G9
	bsb = m.G1
	asZ = *(*int32)(unsafe.Add(a, uint32(bsb)+uint32(_consts[706])))
	if br9 != bsa {
		goto Av
	}
	bsc = m.Env.PyDict_SetItem(m, c, asZ, ft)
	a = m.M
	as0 = bsc
Aw:
	if 0 <= as0 {
		goto Ax
	}
	lY = 0
	N = e
	O = b
	P = lY
	Q = lY
	R = ft
	S = lY
	T = d
	U = c
	V = lY
	W = 2500
	X = lY
	Y = lY
	Z = lY
	goto e
cL:
	zE = 0
	f = e
	g = b
	h = zE
	i = fs
	j = zE
	k = d
	l = c
	n = zE
	o = 2500
	p = zE
	goto a
Av:
	bsd = m.Env.PyObject_SetItem(m, c, asZ, ft)
	a = m.M
	as0 = bsd
	goto Aw
Ax:
	as1 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < as1 {
		goto o3
	}
	as2 = as1 + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = as2
	if as2 != 0 {
		goto o3
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
o3:
	bU = m.Env.PyDict_New(m)
	a = m.M
	if bU == 0 {
		u = d
		v = c
		w = 2522
		goto c
	}
	as3 = m.G1
	bse = *(*int32)(unsafe.Add(a, uint32(as3)+uint32(_consts[707])))
	bsf = *(*int32)(unsafe.Add(a, uint32(as3)+uint32(_consts[104])))
	bsg = m.Env.PyDict_SetItem(m, bU, bse, bsf)
	a = m.M
	if bsg < 0 {
		goto P
	}
	as4 = m.G1
	bsh = *(*int32)(unsafe.Add(a, uint32(as4)+uint32(_consts[597])))
	bsi = *(*int32)(unsafe.Add(a, uint32(as4)+uint32(_consts[64])))
	bsj = m.Env.PyDict_SetItem(m, bU, bsh, bsi)
	a = m.M
	if bsj < 0 {
		goto P
	}
	as5 = m.G1
	bsk = *(*int32)(unsafe.Add(a, uint32(as5)+uint32(_consts[708])))
	bsl = *(*int32)(unsafe.Add(a, uint32(as5)+uint32(_consts[709])))
	bsm = m.Env.PyDict_SetItem(m, bU, bsk, bsl)
	a = m.M
	if bsm < 0 {
		goto P
	}
	as6 = m.G1
	bsn = *(*int32)(unsafe.Add(a, uint32(as6)+uint32(_consts[689])))
	bso = *(*int32)(unsafe.Add(a, uint32(as6)+uint32(_consts[251])))
	bsp = m.Env.PyDict_SetItem(m, bU, bsn, bso)
	a = m.M
	if bsp < 0 {
		goto P
	}
	as7 = m.G1
	bsq = *(*int32)(unsafe.Add(a, uint32(as7)+uint32(_consts[250])))
	bsr = *(*int32)(unsafe.Add(a, uint32(as7)+uint32(_consts[206])))
	bss = m.Env.PyDict_SetItem(m, bU, bsq, bsr)
	a = m.M
	if bss < 0 {
		goto P
	}
	vR = m.G1
	Fe = 0
	bst = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[710])))
	bsu = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[253])))
	bsv = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[1])))
	bsw = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[711])))
	dz = Fn4932(m, vR+801664, Fe, bst, Fe, bsu, bsv, bsw)
	a = m.M
	if dz == Fe {
		goto P
	}
	bsx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dz)
	a = m.M
	bsy = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(bsy)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(dz)+64)) = Ff
	as8 = *(*int32)(unsafe.Add(a, uint32(Ff)))
	if 1073741823 < as8 {
		goto Ay
	}
	*(*int32)(unsafe.Add(a, uint32(Ff))) = as8 + 1
Ay:
	*(*int32)(unsafe.Add(a, uint32(dz)+76)) = bU
	vS = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < vS {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = vS + 1
	if vS == 1073741823 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = vS
	if vS != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
cN:
	bsz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bsA = m.G9
	bsB = m.G1
	as9 = *(*int32)(unsafe.Add(a, uint32(bsB)+uint32(_consts[712])))
	if bsz != bsA {
		goto Az
	}
	bsC = m.Env.PyDict_SetItem(m, c, as9, dz)
	a = m.M
	ata = bsC
AA:
	if 0 <= ata {
		goto AB
	}
	zz = 0
	f = e
	g = b
	h = zz
	i = dz
	j = zz
	k = d
	l = c
	n = zz
	o = 2522
	p = zz
	goto a
P:
	mt = 0
	N = e
	O = b
	P = mt
	Q = mt
	R = bU
	S = mt
	T = d
	U = c
	V = mt
	W = 2522
	X = mt
	Y = mt
	Z = mt
	goto e
Az:
	bsD = m.Env.PyObject_SetItem(m, c, as9, dz)
	a = m.M
	ata = bsD
	goto AA
AB:
	atb = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < atb {
		goto o4
	}
	atc = atb + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = atc
	if atc != 0 {
		goto o4
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
o4:
	dA = m.Env.PyDict_New(m)
	a = m.M
	if dA == 0 {
		u = d
		v = c
		w = 2550
		goto c
	}
	atd = m.G1
	bsE = *(*int32)(unsafe.Add(a, uint32(atd)+uint32(_consts[255])))
	bsF = *(*int32)(unsafe.Add(a, uint32(atd)+uint32(_consts[292])))
	bsG = m.Env.PyDict_SetItem(m, dA, bsE, bsF)
	a = m.M
	if bsG < 0 {
		goto aI
	}
	ate = m.G1
	bsH = *(*int32)(unsafe.Add(a, uint32(ate)+uint32(_consts[713])))
	bsI = *(*int32)(unsafe.Add(a, uint32(ate)+uint32(_consts[714])))
	bsJ = m.Env.PyDict_SetItem(m, dA, bsH, bsI)
	a = m.M
	if bsJ < 0 {
		goto aI
	}
	atf = m.G1
	bsK = *(*int32)(unsafe.Add(a, uint32(atf)+uint32(_consts[250])))
	bsL = *(*int32)(unsafe.Add(a, uint32(atf)+uint32(_consts[292])))
	bsM = m.Env.PyDict_SetItem(m, dA, bsK, bsL)
	a = m.M
	if bsM < 0 {
		goto aI
	}
	vT = m.G1
	Fg = 0
	bsN = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[715])))
	bsO = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[253])))
	bsP = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[1])))
	bsQ = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[716])))
	fu = Fn4932(m, vT+801680, Fg, bsN, Fg, bsO, bsP, bsQ)
	a = m.M
	if fu == Fg {
		goto aI
	}
	bsR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fu)+76)) = dA
	vU = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < vU {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = vU + 1
	if vU == 1073741823 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = vU
	if vU != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
cO:
	bsS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bsT = m.G9
	bsU = m.G1
	atg = *(*int32)(unsafe.Add(a, uint32(bsU)+uint32(_consts[717])))
	if bsS != bsT {
		goto AC
	}
	bsV = m.Env.PyDict_SetItem(m, c, atg, fu)
	a = m.M
	ath = bsV
AD:
	if 0 <= ath {
		goto AE
	}
	lZ = 0
	N = e
	O = b
	P = lZ
	Q = lZ
	R = fu
	S = lZ
	T = d
	U = c
	V = lZ
	W = 2550
	X = lZ
	Y = lZ
	Z = lZ
	goto e
aI:
	zD = 0
	f = e
	g = b
	h = zD
	i = dA
	j = zD
	k = d
	l = c
	n = zD
	o = 2550
	p = zD
	goto a
AC:
	bsW = m.Env.PyObject_SetItem(m, c, atg, fu)
	a = m.M
	ath = bsW
	goto AD
AE:
	ati = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < ati {
		goto o5
	}
	atj = ati + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = atj
	if atj != 0 {
		goto o5
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
o5:
	co = m.Env.PyDict_New(m)
	a = m.M
	if co == 0 {
		u = d
		v = c
		w = 2606
		goto c
	}
	atk = m.G1
	bsX = *(*int32)(unsafe.Add(a, uint32(atk)+uint32(_consts[255])))
	bsY = *(*int32)(unsafe.Add(a, uint32(atk)+uint32(_consts[292])))
	bsZ = m.Env.PyDict_SetItem(m, co, bsX, bsY)
	a = m.M
	if bsZ < 0 {
		goto o6
	}
	atl = m.G1
	bs0 = *(*int32)(unsafe.Add(a, uint32(atl)+uint32(_consts[713])))
	bs1 = *(*int32)(unsafe.Add(a, uint32(atl)+uint32(_consts[718])))
	bs2 = m.Env.PyDict_SetItem(m, co, bs0, bs1)
	a = m.M
	if bs2 < 0 {
		goto o6
	}
	atm = m.G1
	bs3 = *(*int32)(unsafe.Add(a, uint32(atm)+uint32(_consts[250])))
	bs4 = *(*int32)(unsafe.Add(a, uint32(atm)+uint32(_consts[292])))
	bs5 = m.Env.PyDict_SetItem(m, co, bs3, bs4)
	a = m.M
	if bs5 < 0 {
		goto o7
	}
	vV = m.G1
	Fh = 0
	bs6 = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[719])))
	bs7 = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[253])))
	bs8 = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[1])))
	bs9 = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[720])))
	fv = Fn4932(m, vV+801696, Fh, bs6, Fh, bs7, bs8, bs9)
	a = m.M
	if fv == Fh {
		goto o7
	}
	bta = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fv)+76)) = co
	vW = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < vW {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = vW + 1
	if vW == 1073741823 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = vW
	if vW != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
cP:
	btb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	btc = m.G9
	btd = m.G1
	atn = *(*int32)(unsafe.Add(a, uint32(btd)+uint32(_consts[721])))
	if btb != btc {
		goto AF
	}
	bte = m.Env.PyDict_SetItem(m, c, atn, fv)
	a = m.M
	ato = bte
AG:
	if 0 <= ato {
		goto AH
	}
	zA = 0
	f = e
	g = b
	h = zA
	i = fv
	j = zA
	k = d
	l = c
	n = zA
	o = 2606
	p = zA
	goto a
o6:
	ms = 0
	N = e
	O = b
	P = ms
	Q = ms
	R = co
	S = ms
	T = d
	U = c
	V = ms
	W = 2606
	X = ms
	Y = ms
	Z = ms
	goto e
o7:
	mr = 0
	N = e
	O = b
	P = mr
	Q = mr
	R = co
	S = mr
	T = d
	U = c
	V = mr
	W = 2606
	X = mr
	Y = mr
	Z = mr
	goto e
AF:
	btf = m.Env.PyObject_SetItem(m, c, atn, fv)
	a = m.M
	ato = btf
	goto AG
AH:
	atp = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < atp {
		goto o8
	}
	atq = atp + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = atq
	if atq != 0 {
		goto o8
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
o8:
	atr = m.G1
	btg = *(*int32)(unsafe.Add(a, uint32(atr)+uint32(_consts[4])))
	bth = *(*int32)(unsafe.Add(a, uint32(atr)+uint32(_consts[315])))
	bti = m.G8
	jj = Fn4936(m, bti, bth, btg, c)
	a = m.M
	if jj == 0 {
		u = d
		v = c
		w = 396
		goto c
	}
	btj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jj)
	a = m.M
	Fn4943(m, d, jj)
	a = m.M
	ats = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ats {
		goto o9
	}
	att = ats + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = att
	if att != 0 {
		goto o9
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o9:
	atu = m.G1
	btk = *(*int32)(unsafe.Add(a, uint32(atu)+uint32(_consts[1])))
	btl = *(*int32)(unsafe.Add(a, uint32(atu)+uint32(_consts[315])))
	btm = m.Env.PyDict_SetItem(m, btk, btl, jj)
	a = m.M
	if !(0 <= btm) {
		Fi = 0
		bF = Fi
		bG = jj
		bH = Fi
		bI = c
		bJ = Fi
		bK = 396
		goto x
	}
	atv = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < atv {
		goto pa
	}
	atw = atv + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = atw
	if atw != 0 {
		goto pa
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
pa:
	atx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < atx {
		goto pb
	}
	aty = atx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aty
	if aty != 0 {
		goto pb
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
pb:
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		s = 1
		r = b
		t = 2658
		goto b
	}
	vX = m.G1
	atz = 0
	btn = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[722])))
	bto = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[253])))
	btp = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[1])))
	btq = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[723])))
	l1 = Fn4932(m, vX+801712, atz, btn, atz, bto, btp, btq)
	a = m.M
	if l1 != 0 {
		goto AI
	}
	F7 = as
	F8 = 2658
pc:
	F9 = 0
	mO = F9
	mP = F9
	mQ = F7
	mR = F9
	mS = F8
	goto G
AI:
	btr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l1)
	a = m.M
	bts = m.G1
	btt = *(*int32)(unsafe.Add(a, uint32(bts)+uint32(_consts[724])))
	btu = m.Env.PyDict_SetItem(m, as, btt, l1)
	a = m.M
	if !(0 <= btu) {
		Fj = 0
		bF = Fj
		bG = l1
		bH = Fj
		bI = as
		bJ = Fj
		bK = 2658
		goto x
	}
	atA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < atA {
		goto pd
	}
	atB = atA + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = atB
	if atB != 0 {
		goto pd
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
pd:
	Fk = 0
	vY = m.G1
	btv = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[722])))
	btw = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[253])))
	btx = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[1])))
	bty = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[725])))
	l2 = Fn4932(m, vY+801728, Fk, btv, Fk, btw, btx, bty)
	a = m.M
	if l2 == 0 {
		u = Fk
		v = as
		w = 2659
		goto c
	}
	btz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l2)
	a = m.M
	btA = m.G1
	btB = *(*int32)(unsafe.Add(a, uint32(btA)+uint32(_consts[726])))
	btC = m.Env.PyDict_SetItem(m, as, btB, l2)
	a = m.M
	if !(0 <= btC) {
		Fl = 0
		bF = Fl
		bG = l2
		bH = Fl
		bI = as
		bJ = Fl
		bK = 2658
		goto x
	}
	atC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < atC {
		goto pe
	}
	atD = atC + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = atD
	if atD != 0 {
		goto pe
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
pe:
	Fm = 0
	vZ = m.G1
	btD = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[722])))
	btE = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[253])))
	btF = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[1])))
	btG = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[727])))
	l3 = Fn4932(m, vZ+801744, Fm, btD, Fm, btE, btF, btG)
	a = m.M
	if l3 == 0 {
		u = Fm
		v = as
		w = 2660
		goto c
	}
	btH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l3)
	a = m.M
	btI = m.G1
	btJ = *(*int32)(unsafe.Add(a, uint32(btI)+uint32(_consts[728])))
	btK = m.Env.PyDict_SetItem(m, as, btJ, l3)
	a = m.M
	if !(0 <= btK) {
		Fn = 0
		bF = Fn
		bG = l3
		bH = Fn
		bI = as
		bJ = Fn
		bK = 2658
		goto x
	}
	atE = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < atE {
		goto pf
	}
	atF = atE + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = atF
	if atF != 0 {
		goto pf
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
pf:
	Fo = 0
	v0 = m.G1
	btL = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[722])))
	btM = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[253])))
	btN = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[1])))
	btO = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[729])))
	l4 = Fn4932(m, v0+801760, Fo, btL, Fo, btM, btN, btO)
	a = m.M
	if l4 == 0 {
		u = Fo
		v = as
		w = 2661
		goto c
	}
	btP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l4)
	a = m.M
	btQ = m.G1
	btR = *(*int32)(unsafe.Add(a, uint32(btQ)+uint32(_consts[730])))
	btS = m.Env.PyDict_SetItem(m, as, btR, l4)
	a = m.M
	if !(0 <= btS) {
		Fp = 0
		bF = Fp
		bG = l4
		bH = Fp
		bI = as
		bJ = Fp
		bK = 2658
		goto x
	}
	atG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < atG {
		goto pg
	}
	atH = atG + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = atH
	if atH != 0 {
		goto pg
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
pg:
	Fq = 0
	v1 = m.G1
	btT = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[722])))
	btU = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[253])))
	btV = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[1])))
	btW = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[731])))
	l5 = Fn4932(m, v1+801776, Fq, btT, Fq, btU, btV, btW)
	a = m.M
	if l5 == 0 {
		u = Fq
		v = as
		w = 2662
		goto c
	}
	btX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l5)
	a = m.M
	btY = m.G1
	btZ = *(*int32)(unsafe.Add(a, uint32(btY)+uint32(_consts[732])))
	bt0 = m.Env.PyDict_SetItem(m, as, btZ, l5)
	a = m.M
	if !(0 <= bt0) {
		Fr = 0
		bF = Fr
		bG = l5
		bH = Fr
		bI = as
		bJ = Fr
		bK = 2658
		goto x
	}
	atI = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < atI {
		goto ph
	}
	atJ = atI + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = atJ
	if atJ != 0 {
		goto ph
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
ph:
	Fs = 0
	v2 = m.G1
	bt1 = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[722])))
	bt2 = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[253])))
	bt3 = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[1])))
	bt4 = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[733])))
	l6 = Fn4932(m, v2+801792, Fs, bt1, Fs, bt2, bt3, bt4)
	a = m.M
	if l6 == 0 {
		u = Fs
		v = as
		w = 2663
		goto c
	}
	bt5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l6)
	a = m.M
	bt6 = m.G1
	bt7 = *(*int32)(unsafe.Add(a, uint32(bt6)+uint32(_consts[734])))
	bt8 = m.Env.PyDict_SetItem(m, as, bt7, l6)
	a = m.M
	if !(0 <= bt8) {
		Ft = 0
		bF = Ft
		bG = l6
		bH = Ft
		bI = as
		bJ = Ft
		bK = 2658
		goto x
	}
	atK = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < atK {
		goto pi
	}
	atL = atK + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = atL
	if atL != 0 {
		goto pi
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
pi:
	Fu = 0
	v3 = m.G1
	bt9 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[722])))
	bua = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[253])))
	bub = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[1])))
	buc = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[735])))
	l7 = Fn4932(m, v3+801808, Fu, bt9, Fu, bua, bub, buc)
	a = m.M
	if l7 == 0 {
		u = Fu
		v = as
		w = 2664
		goto c
	}
	bud = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l7)
	a = m.M
	bue = m.G1
	buf = *(*int32)(unsafe.Add(a, uint32(bue)+uint32(_consts[736])))
	bug = m.Env.PyDict_SetItem(m, as, buf, l7)
	a = m.M
	if !(0 <= bug) {
		Fv = 0
		bF = Fv
		bG = l7
		bH = Fv
		bI = as
		bJ = Fv
		bK = 2658
		goto x
	}
	atM = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < atM {
		goto pj
	}
	atN = atM + -1
	*(*int32)(unsafe.Add(a, uint32(l7))) = atN
	if atN != 0 {
		goto pj
	}
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
pj:
	Fw = 0
	v4 = m.G1
	buh = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[722])))
	bui = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[253])))
	buj = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[1])))
	buk = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[737])))
	l8 = Fn4932(m, v4+801824, Fw, buh, Fw, bui, buj, buk)
	a = m.M
	if l8 == 0 {
		u = Fw
		v = as
		w = 2665
		goto c
	}
	bul = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l8)
	a = m.M
	bum = m.G1
	bun = *(*int32)(unsafe.Add(a, uint32(bum)+uint32(_consts[738])))
	buo = m.Env.PyDict_SetItem(m, as, bun, l8)
	a = m.M
	if !(0 <= buo) {
		Fx = 0
		bF = Fx
		bG = l8
		bH = Fx
		bI = as
		bJ = Fx
		bK = 2658
		goto x
	}
	atO = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < atO {
		goto pk
	}
	atP = atO + -1
	*(*int32)(unsafe.Add(a, uint32(l8))) = atP
	if atP != 0 {
		goto pk
	}
	m.Env.X_Py_Dealloc(m, l8)
	a = m.M
pk:
	atQ = 0
	atR = m.G1
	bup = *(*int32)(unsafe.Add(a, uint32(atR)+uint32(_consts[1])))
	buq = *(*int32)(unsafe.Add(a, uint32(atR)+uint32(_consts[739])))
	bur = m.Env.PyDict_SetItem(m, bup, buq, as)
	a = m.M
	if !(atQ <= bur) {
		u = atQ
		v = as
		w = 2654
		goto c
	}
	atS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < atS {
		goto pl
	}
	atT = atS + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = atT
	if atT != 0 {
		goto pl
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
pl:
	cp = m.Env.PyDict_New(m)
	a = m.M
	if cp == 0 {
		s = 1
		r = b
		t = 2671
		goto b
	}
	atU = m.G1
	bus = *(*int32)(unsafe.Add(a, uint32(atU)+uint32(_consts[255])))
	but = *(*int32)(unsafe.Add(a, uint32(atU)+uint32(_consts[292])))
	buu = m.Env.PyDict_SetItem(m, cp, bus, but)
	a = m.M
	if buu < 0 {
		goto cQ
	}
	atV = m.G1
	buv = *(*int32)(unsafe.Add(a, uint32(atV)+uint32(_consts[740])))
	buw = *(*int32)(unsafe.Add(a, uint32(atV)+uint32(_consts[741])))
	bux = m.Env.PyDict_SetItem(m, cp, buv, buw)
	a = m.M
	if bux < 0 {
		goto cQ
	}
	atW = m.G1
	buy = *(*int32)(unsafe.Add(a, uint32(atW)+uint32(_consts[250])))
	buz = *(*int32)(unsafe.Add(a, uint32(atW)+uint32(_consts[292])))
	buA = m.Env.PyDict_SetItem(m, cp, buy, buz)
	a = m.M
	if buA < 0 {
		goto cQ
	}
	v5 = m.G1
	atX = 0
	buB = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[742])))
	buC = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[253])))
	buD = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[1])))
	buE = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[743])))
	jk = Fn4932(m, v5+801840, atX, buB, atX, buC, buD, buE)
	a = m.M
	if jk != 0 {
		goto AJ
	}
	qC = 0
	f = e
	g = b
	h = qC
	i = qC
	j = qC
	k = qC
	l = cp
	n = qC
	o = 2671
	p = qC
	goto a
cQ:
	qK = 0
	f = e
	g = b
	h = qK
	i = qK
	j = qK
	k = qK
	l = cp
	n = qK
	o = 2671
	p = qK
	goto a
AJ:
	buF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jk)+76)) = cp
	v6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < v6 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = v6 + 1
	if v6 == 1073741823 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = v6
	if v6 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
cR:
	atY = m.G1
	buG = *(*int32)(unsafe.Add(a, uint32(atY)+uint32(_consts[1])))
	buH = *(*int32)(unsafe.Add(a, uint32(atY)+uint32(_consts[742])))
	buI = m.Env.PyDict_SetItem(m, buG, buH, jk)
	a = m.M
	if !(0 <= buI) {
		Fy = 0
		b1 = e
		b2 = b
		b3 = Fy
		b4 = jk
		b5 = Fy
		b6 = Fy
		b7 = 2671
		goto B
	}
	atZ = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < atZ {
		goto pm
	}
	at0 = atZ + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = at0
	if at0 != 0 {
		goto pm
	}
	m.Env.X_Py_Dealloc(m, jk)
	a = m.M
pm:
	fw = m.Env.PyDict_New(m)
	a = m.M
	if fw == 0 {
		s = 1
		r = b
		t = 2696
		goto b
	}
	at1 = m.G1
	buJ = *(*int32)(unsafe.Add(a, uint32(at1)+uint32(_consts[740])))
	buK = *(*int32)(unsafe.Add(a, uint32(at1)+uint32(_consts[744])))
	buL = m.Env.PyDict_SetItem(m, fw, buJ, buK)
	a = m.M
	if buL < 0 {
		goto cS
	}
	at2 = m.G1
	buM = *(*int32)(unsafe.Add(a, uint32(at2)+uint32(_consts[250])))
	buN = *(*int32)(unsafe.Add(a, uint32(at2)+uint32(_consts[251])))
	buO = m.Env.PyDict_SetItem(m, fw, buM, buN)
	a = m.M
	if buO < 0 {
		goto cS
	}
	v7 = m.G1
	Fz = 0
	buP = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[745])))
	buQ = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[253])))
	buR = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[1])))
	buS = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[746])))
	jl = Fn4932(m, v7+801856, Fz, buP, Fz, buQ, buR, buS)
	a = m.M
	if jl == Fz {
		goto cS
	}
	buT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jl)+76)) = fw
	v8 = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < v8 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = v8 + 1
	if v8 == 1073741823 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = v8
	if v8 != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
cT:
	at3 = 0
	at4 = m.G1
	buU = *(*int32)(unsafe.Add(a, uint32(at4)+uint32(_consts[1])))
	buV = *(*int32)(unsafe.Add(a, uint32(at4)+uint32(_consts[745])))
	buW = m.Env.PyDict_SetItem(m, buU, buV, jl)
	a = m.M
	if at3 <= buW {
		goto AK
	}
	u = at3
	v = jl
	w = 2696
	goto c
cS:
	F6 = 0
	b1 = e
	b2 = b
	b3 = F6
	b4 = fw
	b5 = F6
	b6 = F6
	b7 = 2696
	goto B
AK:
	at5 = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < at5 {
		goto pn
	}
	at6 = at5 + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = at6
	if at6 != 0 {
		goto pn
	}
	m.Env.X_Py_Dealloc(m, jl)
	a = m.M
pn:
	dB = m.Env.PyDict_New(m)
	a = m.M
	if dB == 0 {
		s = 1
		r = b
		t = 2712
		goto b
	}
	at7 = m.G1
	buX = *(*int32)(unsafe.Add(a, uint32(at7)+uint32(_consts[747])))
	buY = *(*int32)(unsafe.Add(a, uint32(at7)+uint32(_consts[748])))
	buZ = m.Env.PyDict_SetItem(m, dB, buX, buY)
	a = m.M
	if buZ < 0 {
		goto po
	}
	at8 = m.G1
	bu0 = *(*int32)(unsafe.Add(a, uint32(at8)+uint32(_consts[250])))
	bu1 = *(*int32)(unsafe.Add(a, uint32(at8)+uint32(_consts[749])))
	bu2 = m.Env.PyDict_SetItem(m, dB, bu0, bu1)
	a = m.M
	if bu2 < 0 {
		goto po
	}
	v9 = m.G1
	at9 = 0
	bu3 = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[750])))
	bu4 = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[253])))
	bu5 = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[1])))
	bu6 = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[751])))
	jm = Fn4932(m, v9+801872, at9, bu3, at9, bu4, bu5, bu6)
	a = m.M
	if jm != 0 {
		goto AL
	}
	qD = 0
	f = e
	g = b
	h = qD
	i = qD
	j = qD
	k = qD
	l = dB
	n = qD
	o = 2712
	p = qD
	goto a
po:
	qJ = 0
	f = e
	g = b
	h = qJ
	i = qJ
	j = qJ
	k = qJ
	l = dB
	n = qJ
	o = 2712
	p = qJ
	goto a
AL:
	bu7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jm)+76)) = dB
	wa = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < wa {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = wa + 1
	if wa == 1073741823 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = wa
	if wa != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
cU:
	aua = m.G1
	bu8 = *(*int32)(unsafe.Add(a, uint32(aua)+uint32(_consts[1])))
	bu9 = *(*int32)(unsafe.Add(a, uint32(aua)+uint32(_consts[750])))
	bva = m.Env.PyDict_SetItem(m, bu8, bu9, jm)
	a = m.M
	if !(0 <= bva) {
		FA = 0
		b1 = e
		b2 = b
		b3 = FA
		b4 = jm
		b5 = FA
		b6 = FA
		b7 = 2712
		goto B
	}
	aub = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < aub {
		goto pp
	}
	auc = aub + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = auc
	if auc != 0 {
		goto pp
	}
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
pp:
	cq = m.Env.PyDict_New(m)
	a = m.M
	if cq == 0 {
		s = 1
		r = b
		t = 2721
		goto b
	}
	aud = m.G1
	bvb = *(*int32)(unsafe.Add(a, uint32(aud)+uint32(_consts[255])))
	bvc = *(*int32)(unsafe.Add(a, uint32(aud)+uint32(_consts[292])))
	bvd = m.Env.PyDict_SetItem(m, cq, bvb, bvc)
	a = m.M
	if bvd < 0 {
		goto ab
	}
	aue = m.G1
	bve = *(*int32)(unsafe.Add(a, uint32(aue)+uint32(_consts[740])))
	bvf = *(*int32)(unsafe.Add(a, uint32(aue)+uint32(_consts[752])))
	bvg = m.Env.PyDict_SetItem(m, cq, bve, bvf)
	a = m.M
	if bvg < 0 {
		goto ab
	}
	auf = m.G1
	bvh = *(*int32)(unsafe.Add(a, uint32(auf)+uint32(_consts[603])))
	bvi = *(*int32)(unsafe.Add(a, uint32(auf)+uint32(_consts[753])))
	bvj = m.Env.PyDict_SetItem(m, cq, bvh, bvi)
	a = m.M
	if bvj < 0 {
		goto ab
	}
	aug = m.G1
	bvk = *(*int32)(unsafe.Add(a, uint32(aug)+uint32(_consts[250])))
	bvl = *(*int32)(unsafe.Add(a, uint32(aug)+uint32(_consts[292])))
	bvm = m.Env.PyDict_SetItem(m, cq, bvk, bvl)
	a = m.M
	if bvm < 0 {
		goto ab
	}
	wb = m.G1
	FB = 0
	bvn = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[754])))
	bvo = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[253])))
	bvp = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[1])))
	bvq = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[755])))
	jn = Fn4932(m, wb+801888, FB, bvn, FB, bvo, bvp, bvq)
	a = m.M
	if jn == FB {
		goto ab
	}
	bvr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jn)+76)) = cq
	wc = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < wc {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = wc + 1
	if wc == 1073741823 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = wc
	if wc != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cV:
	auh = 0
	aui = m.G1
	bvs = *(*int32)(unsafe.Add(a, uint32(aui)+uint32(_consts[1])))
	bvt = *(*int32)(unsafe.Add(a, uint32(aui)+uint32(_consts[754])))
	bvu = m.Env.PyDict_SetItem(m, bvs, bvt, jn)
	a = m.M
	if auh <= bvu {
		goto AM
	}
	u = auh
	v = jn
	w = 2721
	goto c
ab:
	F5 = 0
	b1 = e
	b2 = b
	b3 = F5
	b4 = cq
	b5 = F5
	b6 = F5
	b7 = 2721
	goto B
AM:
	auj = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < auj {
		goto pq
	}
	auk = auj + -1
	*(*int32)(unsafe.Add(a, uint32(jn))) = auk
	if auk != 0 {
		goto pq
	}
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
pq:
	cr = m.Env.PyDict_New(m)
	a = m.M
	if cr == 0 {
		s = 1
		r = b
		t = 2768
		goto b
	}
	aul = m.G1
	bvv = *(*int32)(unsafe.Add(a, uint32(aul)+uint32(_consts[558])))
	bvw = *(*int32)(unsafe.Add(a, uint32(aul)+uint32(_consts[73])))
	bvx = m.Env.PyDict_SetItem(m, cr, bvv, bvw)
	a = m.M
	if bvx < 0 {
		goto cW
	}
	aum = m.G1
	bvy = *(*int32)(unsafe.Add(a, uint32(aum)+uint32(_consts[255])))
	bvz = *(*int32)(unsafe.Add(a, uint32(aum)+uint32(_consts[292])))
	bvA = m.Env.PyDict_SetItem(m, cr, bvy, bvz)
	a = m.M
	if bvA < 0 {
		goto cW
	}
	aun = m.G1
	bvB = *(*int32)(unsafe.Add(a, uint32(aun)+uint32(_consts[250])))
	bvC = *(*int32)(unsafe.Add(a, uint32(aun)+uint32(_consts[292])))
	bvD = m.Env.PyDict_SetItem(m, cr, bvB, bvC)
	a = m.M
	if bvD < 0 {
		goto cW
	}
	wd = m.G1
	auo = 0
	bvE = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[756])))
	bvF = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[253])))
	bvG = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[1])))
	bvH = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[757])))
	jo = Fn4932(m, wd+801904, auo, bvE, auo, bvF, bvG, bvH)
	a = m.M
	if jo != 0 {
		goto AN
	}
	qE = 0
	f = e
	g = b
	h = qE
	i = qE
	j = qE
	k = qE
	l = cr
	n = qE
	o = 2768
	p = qE
	goto a
cW:
	qI = 0
	f = e
	g = b
	h = qI
	i = qI
	j = qI
	k = qI
	l = cr
	n = qI
	o = 2768
	p = qI
	goto a
AN:
	bvI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jo)+76)) = cr
	we = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < we {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = we + 1
	if we == 1073741823 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = we
	if we != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
cX:
	aup = m.G1
	bvJ = *(*int32)(unsafe.Add(a, uint32(aup)+uint32(_consts[1])))
	bvK = *(*int32)(unsafe.Add(a, uint32(aup)+uint32(_consts[756])))
	bvL = m.Env.PyDict_SetItem(m, bvJ, bvK, jo)
	a = m.M
	if !(0 <= bvL) {
		FC = 0
		b1 = e
		b2 = b
		b3 = FC
		b4 = jo
		b5 = FC
		b6 = FC
		b7 = 2768
		goto B
	}
	auq = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < auq {
		goto pr
	}
	aur = auq + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = aur
	if aur != 0 {
		goto pr
	}
	m.Env.X_Py_Dealloc(m, jo)
	a = m.M
pr:
	fx = m.Env.PyDict_New(m)
	a = m.M
	if fx == 0 {
		s = 1
		r = b
		t = 2793
		goto b
	}
	aus = m.G1
	bvM = *(*int32)(unsafe.Add(a, uint32(aus)+uint32(_consts[304])))
	bvN = *(*int32)(unsafe.Add(a, uint32(aus)+uint32(_consts[64])))
	bvO = m.Env.PyDict_SetItem(m, fx, bvM, bvN)
	a = m.M
	if bvO < 0 {
		goto cY
	}
	aut = m.G1
	bvP = *(*int32)(unsafe.Add(a, uint32(aut)+uint32(_consts[250])))
	bvQ = *(*int32)(unsafe.Add(a, uint32(aut)+uint32(_consts[758])))
	bvR = m.Env.PyDict_SetItem(m, fx, bvP, bvQ)
	a = m.M
	if bvR < 0 {
		goto cY
	}
	wf = m.G1
	FD = 0
	bvS = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[759])))
	bvT = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[253])))
	bvU = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[1])))
	bvV = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[760])))
	jp = Fn4932(m, wf+801920, FD, bvS, FD, bvT, bvU, bvV)
	a = m.M
	if jp == FD {
		goto cY
	}
	bvW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jp)+76)) = fx
	wg = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < wg {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = wg + 1
	if wg == 1073741823 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = wg
	if wg != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
cZ:
	auu = 0
	auv = m.G1
	bvX = *(*int32)(unsafe.Add(a, uint32(auv)+uint32(_consts[1])))
	bvY = *(*int32)(unsafe.Add(a, uint32(auv)+uint32(_consts[759])))
	bvZ = m.Env.PyDict_SetItem(m, bvX, bvY, jp)
	a = m.M
	if auu <= bvZ {
		goto AO
	}
	u = auu
	v = jp
	w = 2793
	goto c
cY:
	F4 = 0
	b1 = e
	b2 = b
	b3 = F4
	b4 = fx
	b5 = F4
	b6 = F4
	b7 = 2793
	goto B
AO:
	auw = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < auw {
		goto ps
	}
	aux = auw + -1
	*(*int32)(unsafe.Add(a, uint32(jp))) = aux
	if aux != 0 {
		goto ps
	}
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
ps:
	cs = m.Env.PyDict_New(m)
	a = m.M
	if cs == 0 {
		s = 1
		r = b
		t = 2820
		goto b
	}
	auy = m.G1
	bv0 = *(*int32)(unsafe.Add(a, uint32(auy)+uint32(_consts[255])))
	bv1 = *(*int32)(unsafe.Add(a, uint32(auy)+uint32(_consts[82])))
	bv2 = m.Env.PyDict_SetItem(m, cs, bv0, bv1)
	a = m.M
	if bv2 < 0 {
		goto c0
	}
	auz = m.G1
	bv3 = *(*int32)(unsafe.Add(a, uint32(auz)+uint32(_consts[761])))
	bv4 = *(*int32)(unsafe.Add(a, uint32(auz)+uint32(_consts[762])))
	bv5 = m.Env.PyDict_SetItem(m, cs, bv3, bv4)
	a = m.M
	if bv5 < 0 {
		goto c0
	}
	auA = m.G1
	bv6 = *(*int32)(unsafe.Add(a, uint32(auA)+uint32(_consts[250])))
	bv7 = *(*int32)(unsafe.Add(a, uint32(auA)+uint32(_consts[763])))
	bv8 = m.Env.PyDict_SetItem(m, cs, bv6, bv7)
	a = m.M
	if bv8 < 0 {
		goto c0
	}
	wh = m.G1
	auB = 0
	bv9 = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[764])))
	bwa = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[253])))
	bwb = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[1])))
	bwc = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[765])))
	jq = Fn4932(m, wh+801936, auB, bv9, auB, bwa, bwb, bwc)
	a = m.M
	if jq != 0 {
		goto AP
	}
	qF = 0
	f = e
	g = b
	h = qF
	i = qF
	j = qF
	k = qF
	l = cs
	n = qF
	o = 2820
	p = qF
	goto a
c0:
	qH = 0
	f = e
	g = b
	h = qH
	i = qH
	j = qH
	k = qH
	l = cs
	n = qH
	o = 2820
	p = qH
	goto a
AP:
	bwd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jq)+76)) = cs
	wi = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < wi {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = wi + 1
	if wi == 1073741823 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = wi
	if wi != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
c1:
	auC = m.G1
	bwe = *(*int32)(unsafe.Add(a, uint32(auC)+uint32(_consts[1])))
	bwf = *(*int32)(unsafe.Add(a, uint32(auC)+uint32(_consts[764])))
	bwg = m.Env.PyDict_SetItem(m, bwe, bwf, jq)
	a = m.M
	if !(0 <= bwg) {
		FE = 0
		b1 = e
		b2 = b
		b3 = FE
		b4 = jq
		b5 = FE
		b6 = FE
		b7 = 2820
		goto B
	}
	auD = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < auD {
		goto pt
	}
	auE = auD + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = auE
	if auE != 0 {
		goto pt
	}
	m.Env.X_Py_Dealloc(m, jq)
	a = m.M
pt:
	fy = m.Env.PyDict_New(m)
	a = m.M
	if fy == 0 {
		s = 1
		r = b
		t = 2829
		goto b
	}
	auF = m.G1
	bwh = *(*int32)(unsafe.Add(a, uint32(auF)+uint32(_consts[766])))
	bwi = *(*int32)(unsafe.Add(a, uint32(auF)+uint32(_consts[767])))
	bwj = m.Env.PyDict_SetItem(m, fy, bwh, bwi)
	a = m.M
	if bwj < 0 {
		goto c2
	}
	auG = m.G1
	bwk = *(*int32)(unsafe.Add(a, uint32(auG)+uint32(_consts[250])))
	bwl = *(*int32)(unsafe.Add(a, uint32(auG)+uint32(_consts[768])))
	bwm = m.Env.PyDict_SetItem(m, fy, bwk, bwl)
	a = m.M
	if bwm < 0 {
		goto c2
	}
	wj = m.G1
	FF = 0
	bwn = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[769])))
	bwo = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[253])))
	bwp = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[1])))
	bwq = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[770])))
	jr = Fn4932(m, wj+801952, FF, bwn, FF, bwo, bwp, bwq)
	a = m.M
	if jr == FF {
		goto c2
	}
	bwr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jr)+76)) = fy
	wk = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < wk {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = wk + 1
	if wk == 1073741823 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = wk
	if wk != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
c3:
	auH = 0
	auI = m.G1
	bws = *(*int32)(unsafe.Add(a, uint32(auI)+uint32(_consts[1])))
	bwt = *(*int32)(unsafe.Add(a, uint32(auI)+uint32(_consts[769])))
	bwu = m.Env.PyDict_SetItem(m, bws, bwt, jr)
	a = m.M
	if auH <= bwu {
		goto AQ
	}
	u = auH
	v = jr
	w = 2829
	goto c
c2:
	F3 = 0
	b1 = e
	b2 = b
	b3 = F3
	b4 = fy
	b5 = F3
	b6 = F3
	b7 = 2829
	goto B
AQ:
	auJ = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < auJ {
		goto pu
	}
	auK = auJ + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = auK
	if auK != 0 {
		goto pu
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
pu:
	zB = m.G1
	bwv = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[4])))
	auL = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[762])))
	bww = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[253])))
	bwx = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[771])))
	aj = Fn4935(m, 0, bwv, auL, auL, bww, bwx)
	a = m.M
	if aj == 0 {
		s = 1
		r = b
		t = 2849
		goto b
	}
	fz = m.Env.PyDict_New(m)
	a = m.M
	if fz == 0 {
		F7 = aj
		F8 = 2849
		goto pc
	}
	auM = m.G1
	bwy = *(*int32)(unsafe.Add(a, uint32(auM)+uint32(_consts[772])))
	bwz = *(*int32)(unsafe.Add(a, uint32(auM)+uint32(_consts[773])))
	bwA = m.Env.PyDict_SetItem(m, fz, bwy, bwz)
	a = m.M
	if bwA < 0 {
		goto c4
	}
	auN = m.G1
	bwB = *(*int32)(unsafe.Add(a, uint32(auN)+uint32(_consts[774])))
	bwC = *(*int32)(unsafe.Add(a, uint32(auN)+uint32(_consts[775])))
	bwD = m.Env.PyDict_SetItem(m, fz, bwB, bwC)
	a = m.M
	if bwD < 0 {
		goto c4
	}
	bwE = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bwF = m.G9
	bwG = m.G1
	auO = *(*int32)(unsafe.Add(a, uint32(bwG)+uint32(_consts[320])))
	if bwE != bwF {
		goto AR
	}
	bwH = m.Env.PyDict_SetItem(m, aj, auO, fz)
	a = m.M
	auP = bwH
AS:
	if auP < 0 {
		goto c4
	}
	auQ = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < auQ {
		goto pv
	}
	auR = auQ + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = auR
	if auR != 0 {
		goto pv
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
pv:
	js = m.Env.PyDict_New(m)
	a = m.M
	if js != 0 {
		goto AT
	}
	u = 0
	v = aj
	w = 2870
	goto c
c4:
	F2 = 0
	bF = F2
	bG = fz
	bH = F2
	bI = aj
	bJ = F2
	bK = 2849
	goto x
AR:
	bwI = m.Env.PyObject_SetItem(m, aj, auO, fz)
	a = m.M
	auP = bwI
	goto AS
AT:
	auS = m.G1
	bwJ = *(*int32)(unsafe.Add(a, uint32(auS)+uint32(_consts[250])))
	bwK = *(*int32)(unsafe.Add(a, uint32(auS)+uint32(_consts[284])))
	bwL = m.Env.PyDict_SetItem(m, js, bwJ, bwK)
	a = m.M
	if bwL < 0 {
		goto pw
	}
	wl = m.G1
	FG = 0
	bwM = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[776])))
	bwN = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[253])))
	bwO = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[1])))
	bwP = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[777])))
	fA = Fn4932(m, wl+801968, FG, bwM, FG, bwN, bwO, bwP)
	a = m.M
	if fA == FG {
		goto pw
	}
	bwQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fA)+76)) = js
	wm = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < wm {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(js))) = wm + 1
	if wm == 1073741823 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(js))) = wm
	if wm != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
c5:
	bwR = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bwS = m.G9
	bwT = m.G1
	auT = *(*int32)(unsafe.Add(a, uint32(bwT)+uint32(_consts[331])))
	if bwR != bwS {
		goto AU
	}
	bwU = m.Env.PyDict_SetItem(m, aj, auT, fA)
	a = m.M
	auU = bwU
AV:
	if 0 <= auU {
		goto AW
	}
	wn = 0
	f = e
	g = b
	h = wn
	i = wn
	j = wn
	k = fA
	l = aj
	n = wn
	o = 2870
	p = wn
	goto a
pw:
	F1 = 0
	bF = F1
	bG = js
	bH = F1
	bI = aj
	bJ = F1
	bK = 2870
	goto x
AU:
	bwV = m.Env.PyObject_SetItem(m, aj, auT, fA)
	a = m.M
	auU = bwV
	goto AV
AW:
	auV = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < auV {
		goto px
	}
	auW = auV + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = auW
	if auW != 0 {
		goto px
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
px:
	bwW = m.G1
	bwX = *(*int32)(unsafe.Add(a, uint32(bwW)+uint32(_consts[151])))
	l9 = Fn4925(m, bwX)
	a = m.M
	if l9 == 0 {
		goto py
	}
	fB = m.Env.PyDict_New(m)
	a = m.M
	if fB != 0 {
		goto AX
	}
	jt = 0
	N = e
	O = b
	P = jt
	Q = jt
	R = l9
	S = jt
	T = jt
	U = aj
	V = jt
	W = 2874
	X = jt
	Y = jt
	Z = jt
	goto e
py:
	u = 0
	v = aj
	w = 2874
	goto c
AX:
	auX = m.G1
	bwY = *(*int32)(unsafe.Add(a, uint32(auX)+uint32(_consts[778])))
	bwZ = *(*int32)(unsafe.Add(a, uint32(auX)+uint32(_consts[278])))
	bw0 = m.Env.PyDict_SetItem(m, fB, bwY, bwZ)
	a = m.M
	if bw0 < 0 {
		goto c6
	}
	auY = m.G1
	bw1 = *(*int32)(unsafe.Add(a, uint32(auY)+uint32(_consts[250])))
	bw2 = *(*int32)(unsafe.Add(a, uint32(auY)+uint32(_consts[779])))
	bw3 = m.Env.PyDict_SetItem(m, fB, bw1, bw2)
	a = m.M
	if bw3 < 0 {
		goto c6
	}
	wo = m.G1
	FH = 0
	bw4 = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[780])))
	bw5 = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[253])))
	bw6 = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[1])))
	bw7 = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[781])))
	ma = Fn4932(m, wo+801984, FH, bw4, FH, bw5, bw6, bw7)
	a = m.M
	if ma == FH {
		goto c6
	}
	bw8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ma)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ma)+76)) = fB
	wp = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < wp {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = wp + 1
	if wp == 1073741823 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = wp
	if wp != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ma
	mb = Fn4931(m, l9, b+52, -2147483647)
	a = m.M
	auZ = *(*int32)(unsafe.Add(a, uint32(ma)))
	if 1073741823 < auZ {
		goto pz
	}
	au0 = auZ + -1
	*(*int32)(unsafe.Add(a, uint32(ma))) = au0
	if au0 != 0 {
		goto pz
	}
	m.Env.X_Py_Dealloc(m, ma)
	a = m.M
pz:
	au1 = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 1073741823 < au1 {
		goto pA
	}
	au2 = au1 + -1
	*(*int32)(unsafe.Add(a, uint32(l9))) = au2
	if au2 != 0 {
		goto pA
	}
	m.Env.X_Py_Dealloc(m, l9)
	a = m.M
pA:
	if mb == 0 {
		goto py
	}
	bw9 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bxa = m.G9
	bxb = m.G1
	au3 = *(*int32)(unsafe.Add(a, uint32(bxb)+uint32(_consts[782])))
	if bw9 != bxa {
		goto AY
	}
	bxc = m.Env.PyDict_SetItem(m, aj, au3, mb)
	a = m.M
	au4 = bxc
AZ:
	if 0 <= au4 {
		goto A0
	}
	wq = 0
	f = e
	g = b
	h = wq
	i = wq
	j = wq
	k = mb
	l = aj
	n = wq
	o = 2874
	p = wq
	goto a
c6:
	mq = 0
	N = e
	O = b
	P = mq
	Q = mq
	R = l9
	S = mq
	T = mq
	U = aj
	V = mq
	W = 2874
	X = fB
	Y = mq
	Z = mq
	goto e
AY:
	bxd = m.Env.PyObject_SetItem(m, aj, au3, mb)
	a = m.M
	au4 = bxd
	goto AZ
A0:
	au5 = *(*int32)(unsafe.Add(a, uint32(mb)))
	if 1073741823 < au5 {
		goto pB
	}
	au6 = au5 + -1
	*(*int32)(unsafe.Add(a, uint32(mb))) = au6
	if au6 != 0 {
		goto pB
	}
	m.Env.X_Py_Dealloc(m, mb)
	a = m.M
pB:
	fC = m.Env.PyDict_New(m)
	a = m.M
	if fC == 0 {
		u = 0
		v = aj
		w = 2901
		goto c
	}
	au7 = m.G1
	bxe = *(*int32)(unsafe.Add(a, uint32(au7)+uint32(_consts[778])))
	bxf = *(*int32)(unsafe.Add(a, uint32(au7)+uint32(_consts[278])))
	bxg = m.Env.PyDict_SetItem(m, fC, bxe, bxf)
	a = m.M
	if bxg < 0 {
		goto c8
	}
	au8 = m.G1
	bxh = *(*int32)(unsafe.Add(a, uint32(au8)+uint32(_consts[250])))
	bxi = *(*int32)(unsafe.Add(a, uint32(au8)+uint32(_consts[763])))
	bxj = m.Env.PyDict_SetItem(m, fC, bxh, bxi)
	a = m.M
	if bxj < 0 {
		goto c8
	}
	wr = m.G1
	FI = 0
	bxk = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[783])))
	bxl = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[253])))
	bxm = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[1])))
	bxn = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[784])))
	fD = Fn4932(m, wr+802000, FI, bxk, FI, bxl, bxm, bxn)
	a = m.M
	if fD == FI {
		goto c8
	}
	bxo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fD)+76)) = fC
	ws = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < ws {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = ws + 1
	if ws == 1073741823 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = ws
	if ws != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
c9:
	bxp = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bxq = m.G9
	bxr = m.G1
	au9 = *(*int32)(unsafe.Add(a, uint32(bxr)+uint32(_consts[785])))
	if bxp != bxq {
		goto A1
	}
	bxs = m.Env.PyDict_SetItem(m, aj, au9, fD)
	a = m.M
	ava = bxs
A2:
	avb = 0
	if avb <= ava {
		goto A3
	}
	mc = 0
	N = e
	O = b
	P = mc
	Q = mc
	R = fD
	S = mc
	T = avb
	U = aj
	V = mc
	W = 2901
	X = mc
	Y = mc
	Z = mc
	goto e
c8:
	wW = 0
	f = e
	g = b
	h = wW
	i = wW
	j = wW
	k = fC
	l = aj
	n = wW
	o = 2901
	p = wW
	goto a
A1:
	bxt = m.Env.PyObject_SetItem(m, aj, au9, fD)
	a = m.M
	ava = bxt
	goto A2
A3:
	avc = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < avc {
		goto pC
	}
	avd = avc + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = avd
	if avd != 0 {
		goto pC
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
pC:
	fE = m.Env.PyDict_New(m)
	a = m.M
	if fE == 0 {
		u = 0
		v = aj
		w = 2905
		goto c
	}
	ave = m.G1
	bxu = *(*int32)(unsafe.Add(a, uint32(ave)+uint32(_consts[255])))
	bxv = *(*int32)(unsafe.Add(a, uint32(ave)+uint32(_consts[82])))
	bxw = m.Env.PyDict_SetItem(m, fE, bxu, bxv)
	a = m.M
	if bxw < 0 {
		goto da
	}
	avf = m.G1
	bxx = *(*int32)(unsafe.Add(a, uint32(avf)+uint32(_consts[250])))
	bxy = *(*int32)(unsafe.Add(a, uint32(avf)+uint32(_consts[767])))
	bxz = m.Env.PyDict_SetItem(m, fE, bxx, bxy)
	a = m.M
	if bxz < 0 {
		goto da
	}
	wt = m.G1
	FJ = 0
	bxA = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[786])))
	bxB = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[253])))
	bxC = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[1])))
	bxD = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[787])))
	fF = Fn4932(m, wt+802016, FJ, bxA, FJ, bxB, bxC, bxD)
	a = m.M
	if fF == FJ {
		goto da
	}
	bxE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fF)+76)) = fE
	wu = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < wu {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = wu + 1
	if wu == 1073741823 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = wu
	if wu != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
db:
	bxF = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bxG = m.G9
	bxH = m.G1
	avg = *(*int32)(unsafe.Add(a, uint32(bxH)+uint32(_consts[788])))
	if bxF != bxG {
		goto A4
	}
	bxI = m.Env.PyDict_SetItem(m, aj, avg, fF)
	a = m.M
	avh = bxI
A5:
	if 0 <= avh {
		goto A6
	}
	u = fF
	v = aj
	w = 2905
	goto c
da:
	jA = 0
	N = e
	O = b
	P = jA
	Q = jA
	R = fE
	S = jA
	T = jA
	U = aj
	V = jA
	W = 2905
	X = jA
	Y = jA
	Z = jA
	goto e
A4:
	bxJ = m.Env.PyObject_SetItem(m, aj, avg, fF)
	a = m.M
	avh = bxJ
	goto A5
A6:
	avi = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < avi {
		goto pD
	}
	avj = avi + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = avj
	if avj != 0 {
		goto pD
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
pD:
	fG = m.Env.PyDict_New(m)
	a = m.M
	if fG == 0 {
		u = 0
		v = aj
		w = 2914
		goto c
	}
	avk = m.G1
	bxK = *(*int32)(unsafe.Add(a, uint32(avk)+uint32(_consts[255])))
	bxL = *(*int32)(unsafe.Add(a, uint32(avk)+uint32(_consts[789])))
	bxM = m.Env.PyDict_SetItem(m, fG, bxK, bxL)
	a = m.M
	if bxM < 0 {
		goto dc
	}
	avl = m.G1
	bxN = *(*int32)(unsafe.Add(a, uint32(avl)+uint32(_consts[250])))
	bxO = *(*int32)(unsafe.Add(a, uint32(avl)+uint32(_consts[82])))
	bxP = m.Env.PyDict_SetItem(m, fG, bxN, bxO)
	a = m.M
	if bxP < 0 {
		goto dc
	}
	wv = m.G1
	FK = 0
	bxQ = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[790])))
	bxR = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[253])))
	bxS = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[1])))
	bxT = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[791])))
	fH = Fn4932(m, wv+802032, FK, bxQ, FK, bxR, bxS, bxT)
	a = m.M
	if fH == FK {
		goto dc
	}
	bxU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fH)+76)) = fG
	ww = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < ww {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = ww + 1
	if ww == 1073741823 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = ww
	if ww != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
dd:
	bxV = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bxW = m.G9
	bxX = m.G1
	avm = *(*int32)(unsafe.Add(a, uint32(bxX)+uint32(_consts[792])))
	if bxV != bxW {
		goto A7
	}
	bxY = m.Env.PyDict_SetItem(m, aj, avm, fH)
	a = m.M
	avn = bxY
A8:
	avo = 0
	if avo <= avn {
		goto A9
	}
	md = 0
	N = e
	O = b
	P = md
	Q = md
	R = fH
	S = md
	T = avo
	U = aj
	V = md
	W = 2914
	X = md
	Y = md
	Z = md
	goto e
dc:
	wV = 0
	f = e
	g = b
	h = wV
	i = wV
	j = wV
	k = fG
	l = aj
	n = wV
	o = 2914
	p = wV
	goto a
A7:
	bxZ = m.Env.PyObject_SetItem(m, aj, avm, fH)
	a = m.M
	avn = bxZ
	goto A8
A9:
	avp = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < avp {
		goto pE
	}
	avq = avp + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = avq
	if avq != 0 {
		goto pE
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
pE:
	fI = m.Env.PyDict_New(m)
	a = m.M
	if fI == 0 {
		u = 0
		v = aj
		w = 2920
		goto c
	}
	avr = m.G1
	bx0 = *(*int32)(unsafe.Add(a, uint32(avr)+uint32(_consts[255])))
	bx1 = *(*int32)(unsafe.Add(a, uint32(avr)+uint32(_consts[82])))
	bx2 = m.Env.PyDict_SetItem(m, fI, bx0, bx1)
	a = m.M
	if bx2 < 0 {
		goto de
	}
	avs = m.G1
	bx3 = *(*int32)(unsafe.Add(a, uint32(avs)+uint32(_consts[250])))
	bx4 = *(*int32)(unsafe.Add(a, uint32(avs)+uint32(_consts[82])))
	bx5 = m.Env.PyDict_SetItem(m, fI, bx3, bx4)
	a = m.M
	if bx5 < 0 {
		goto de
	}
	wx = m.G1
	FL = 0
	bx6 = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[793])))
	bx7 = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[253])))
	bx8 = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[1])))
	bx9 = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[794])))
	fJ = Fn4932(m, wx+802048, FL, bx6, FL, bx7, bx8, bx9)
	a = m.M
	if fJ == FL {
		goto de
	}
	bya = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fJ)+76)) = fI
	wy = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < wy {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = wy + 1
	if wy == 1073741823 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = wy
	if wy != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
df:
	byb = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	byc = m.G9
	byd = m.G1
	avt = *(*int32)(unsafe.Add(a, uint32(byd)+uint32(_consts[795])))
	if byb != byc {
		goto Ba
	}
	bye = m.Env.PyDict_SetItem(m, aj, avt, fJ)
	a = m.M
	avu = bye
Bb:
	if 0 <= avu {
		goto Bc
	}
	u = fJ
	v = aj
	w = 2920
	goto c
de:
	jz = 0
	N = e
	O = b
	P = jz
	Q = jz
	R = fI
	S = jz
	T = jz
	U = aj
	V = jz
	W = 2920
	X = jz
	Y = jz
	Z = jz
	goto e
Ba:
	byf = m.Env.PyObject_SetItem(m, aj, avt, fJ)
	a = m.M
	avu = byf
	goto Bb
Bc:
	avv = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < avv {
		goto pF
	}
	avw = avv + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = avw
	if avw != 0 {
		goto pF
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
pF:
	ct = m.Env.PyDict_New(m)
	a = m.M
	if ct == 0 {
		u = 0
		v = aj
		w = 2987
		goto c
	}
	avx = m.G1
	byg = *(*int32)(unsafe.Add(a, uint32(avx)+uint32(_consts[778])))
	byh = *(*int32)(unsafe.Add(a, uint32(avx)+uint32(_consts[278])))
	byi = m.Env.PyDict_SetItem(m, ct, byg, byh)
	a = m.M
	if byi < 0 {
		goto ac
	}
	avy = m.G1
	byj = *(*int32)(unsafe.Add(a, uint32(avy)+uint32(_consts[761])))
	byk = *(*int32)(unsafe.Add(a, uint32(avy)+uint32(_consts[796])))
	byl = m.Env.PyDict_SetItem(m, ct, byj, byk)
	a = m.M
	if byl < 0 {
		goto ac
	}
	avz = m.G1
	bym = *(*int32)(unsafe.Add(a, uint32(avz)+uint32(_consts[797])))
	byn = *(*int32)(unsafe.Add(a, uint32(avz)+uint32(_consts[773])))
	byo = m.Env.PyDict_SetItem(m, ct, bym, byn)
	a = m.M
	if byo < 0 {
		goto ac
	}
	avA = m.G1
	byp = *(*int32)(unsafe.Add(a, uint32(avA)+uint32(_consts[250])))
	byq = *(*int32)(unsafe.Add(a, uint32(avA)+uint32(_consts[82])))
	byr = m.Env.PyDict_SetItem(m, ct, byp, byq)
	a = m.M
	if byr < 0 {
		goto ac
	}
	wz = m.G1
	FM = 0
	bys = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[798])))
	byt = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[253])))
	byu = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[1])))
	byv = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[799])))
	fK = Fn4932(m, wz+802064, FM, bys, FM, byt, byu, byv)
	a = m.M
	if fK == FM {
		goto ac
	}
	byw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fK)+76)) = ct
	wA = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < wA {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = wA + 1
	if wA == 1073741823 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = wA
	if wA != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
dg:
	byx = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	byy = m.G9
	byz = m.G1
	avB = *(*int32)(unsafe.Add(a, uint32(byz)+uint32(_consts[800])))
	if byx != byy {
		goto Bd
	}
	byA = m.Env.PyDict_SetItem(m, aj, avB, fK)
	a = m.M
	avC = byA
Be:
	avD = 0
	if avD <= avC {
		goto Bf
	}
	me = 0
	N = e
	O = b
	P = me
	Q = me
	R = fK
	S = me
	T = avD
	U = aj
	V = me
	W = 2987
	X = me
	Y = me
	Z = me
	goto e
ac:
	wU = 0
	f = e
	g = b
	h = wU
	i = wU
	j = wU
	k = ct
	l = aj
	n = wU
	o = 2987
	p = wU
	goto a
Bd:
	byB = m.Env.PyObject_SetItem(m, aj, avB, fK)
	a = m.M
	avC = byB
	goto Be
Bf:
	avE = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < avE {
		goto pG
	}
	avF = avE + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = avF
	if avF != 0 {
		goto pG
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
pG:
	avG = m.G1
	byC = *(*int32)(unsafe.Add(a, uint32(avG)+uint32(_consts[4])))
	byD = *(*int32)(unsafe.Add(a, uint32(avG)+uint32(_consts[762])))
	byE = m.G8
	mf = Fn4936(m, byE, byD, byC, aj)
	a = m.M
	if mf == 0 {
		u = 0
		v = aj
		w = 2849
		goto c
	}
	byF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mf)
	a = m.M
	avH = 0
	avI = m.G1
	byG = *(*int32)(unsafe.Add(a, uint32(avI)+uint32(_consts[1])))
	byH = *(*int32)(unsafe.Add(a, uint32(avI)+uint32(_consts[762])))
	byI = m.Env.PyDict_SetItem(m, byG, byH, mf)
	a = m.M
	if !(avH <= byI) {
		mg = 0
		N = e
		O = b
		P = mg
		Q = mg
		R = mf
		S = mg
		T = avH
		U = aj
		V = mg
		W = 2849
		X = mg
		Y = mg
		Z = mg
		goto e
	}
	avJ = *(*int32)(unsafe.Add(a, uint32(mf)))
	if 1073741823 < avJ {
		goto pH
	}
	avK = avJ + -1
	*(*int32)(unsafe.Add(a, uint32(mf))) = avK
	if avK != 0 {
		goto pH
	}
	m.Env.X_Py_Dealloc(m, mf)
	a = m.M
pH:
	avL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < avL {
		goto pI
	}
	avM = avL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = avM
	if avM != 0 {
		goto pI
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
pI:
	avN = 0
	FN = m.G1
	byJ = *(*int32)(unsafe.Add(a, uint32(FN)+uint32(_consts[4])))
	avO = *(*int32)(unsafe.Add(a, uint32(FN)+uint32(_consts[801])))
	byK = *(*int32)(unsafe.Add(a, uint32(FN)+uint32(_consts[253])))
	av = Fn4935(m, avN, byJ, avO, avO, byK, avN)
	a = m.M
	if av == 0 {
		s = 1
		r = b
		t = 3014
		goto b
	}
	byL = *(*int32)(unsafe.Add(a, uint32(av)+4))
	byM = m.G9
	avP = m.G1
	avQ = *(*int32)(unsafe.Add(a, uint32(avP)+uint32(_consts[802])))
	avR = *(*int32)(unsafe.Add(a, uint32(avP)+uint32(_consts[322])))
	if byL != byM {
		goto Bg
	}
	byN = m.Env.PyDict_SetItem(m, av, avR, avQ)
	a = m.M
	avS = byN
Bh:
	FO = 0
	if FO <= avS {
		goto Bi
	}
	u = FO
	v = av
	w = 3015
	goto c
Bg:
	byO = m.Env.PyObject_SetItem(m, av, avR, avQ)
	a = m.M
	avS = byO
	goto Bh
Bi:
	ju = m.Env.PyDict_New(m)
	a = m.M
	if ju == 0 {
		aw5 = FO
		goto pJ
	}
	avT = m.G1
	byP = *(*int32)(unsafe.Add(a, uint32(avT)+uint32(_consts[250])))
	byQ = *(*int32)(unsafe.Add(a, uint32(avT)+uint32(_consts[284])))
	byR = m.Env.PyDict_SetItem(m, ju, byP, byQ)
	a = m.M
	if byR < 0 {
		goto pK
	}
	wB = m.G1
	FP = 0
	byS = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[803])))
	byT = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[253])))
	byU = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[1])))
	byV = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[804])))
	fL = Fn4932(m, wB+802080, FP, byS, FP, byT, byU, byV)
	a = m.M
	if fL == FP {
		goto pK
	}
	byW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fL)+76)) = ju
	wC = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < wC {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(ju))) = wC + 1
	if wC == 1073741823 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(ju))) = wC
	if wC != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
dh:
	byX = *(*int32)(unsafe.Add(a, uint32(av)+4))
	byY = m.G9
	byZ = m.G1
	avU = *(*int32)(unsafe.Add(a, uint32(byZ)+uint32(_consts[331])))
	if byX != byY {
		goto Bj
	}
	by0 = m.Env.PyDict_SetItem(m, av, avU, fL)
	a = m.M
	avV = by0
Bk:
	if avV < 0 {
		aw5 = fL
		goto pJ
	}
	avW = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < avW {
		goto pL
	}
	avX = avW + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = avX
	if avX != 0 {
		goto pL
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
pL:
	by2 = m.G1
	by3 = *(*int32)(unsafe.Add(a, uint32(by2)+uint32(_consts[151])))
	mh = Fn4925(m, by3)
	a = m.M
	if mh == 0 {
		goto pM
	}
	fM = m.Env.PyDict_New(m)
	a = m.M
	if fM != 0 {
		goto Bl
	}
	FX = mh
	FY = 0
	FZ = 3020
pN:
	awW = 0
	axL = FX
	axM = awW
	axN = FY
	axO = av
	axP = awW
	axQ = FZ
	goto gN
pJ:
	u = aw5
	v = av
	w = 3017
	goto c
pK:
	jy = 0
	N = e
	O = b
	P = jy
	Q = jy
	R = ju
	S = jy
	T = jy
	U = av
	V = jy
	W = 3017
	X = jy
	Y = jy
	Z = jy
	goto e
Bj:
	by1 = m.Env.PyObject_SetItem(m, av, avU, fL)
	a = m.M
	avV = by1
	goto Bk
pM:
	u = 0
	v = av
	w = 3020
	goto c
pO:
	aw4 = 0
	aa = awX
	ab = awY
	ac = awZ
	ad = aw0
	ae = aw4
	af = aw1
	ag = aw2
	ah = aw3
	ai = aw4
	goto f
di:
	F0 = 0
	awX = mh
	awY = F0
	awZ = fM
	aw0 = F0
	aw1 = av
	aw2 = F0
	aw3 = 3020
	goto pO
pP:
	wT = 0
	f = e
	g = b
	h = wT
	i = wT
	j = wT
	k = jv
	l = av
	n = wT
	o = 3028
	p = wT
	goto a
Bl:
	avY = m.G1
	by4 = *(*int32)(unsafe.Add(a, uint32(avY)+uint32(_consts[805])))
	by5 = *(*int32)(unsafe.Add(a, uint32(avY)+uint32(_consts[278])))
	by6 = m.Env.PyDict_SetItem(m, fM, by4, by5)
	a = m.M
	if by6 < 0 {
		goto di
	}
	avZ = m.G1
	by7 = *(*int32)(unsafe.Add(a, uint32(avZ)+uint32(_consts[250])))
	by8 = *(*int32)(unsafe.Add(a, uint32(avZ)+uint32(_consts[806])))
	by9 = m.Env.PyDict_SetItem(m, fM, by7, by8)
	a = m.M
	if by9 < 0 {
		goto di
	}
	wD = m.G1
	FQ = 0
	bza = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[807])))
	bzb = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[253])))
	bzc = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[1])))
	bzd = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[808])))
	mi = Fn4932(m, wD+802096, FQ, bza, FQ, bzb, bzc, bzd)
	a = m.M
	if mi == FQ {
		goto di
	}
	bze = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mi)+76)) = fM
	wE = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < wE {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = wE + 1
	if wE == 1073741823 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = wE
	if wE != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mi
	mj = Fn4931(m, mh, b+52, -2147483647)
	a = m.M
	av0 = *(*int32)(unsafe.Add(a, uint32(mi)))
	if 1073741823 < av0 {
		goto pQ
	}
	av1 = av0 + -1
	*(*int32)(unsafe.Add(a, uint32(mi))) = av1
	if av1 != 0 {
		goto pQ
	}
	m.Env.X_Py_Dealloc(m, mi)
	a = m.M
pQ:
	av2 = *(*int32)(unsafe.Add(a, uint32(mh)))
	if 1073741823 < av2 {
		goto pR
	}
	av3 = av2 + -1
	*(*int32)(unsafe.Add(a, uint32(mh))) = av3
	if av3 != 0 {
		goto pR
	}
	m.Env.X_Py_Dealloc(m, mh)
	a = m.M
pR:
	if mj == 0 {
		goto pM
	}
	bzf = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bzg = m.G9
	bzh = m.G1
	av4 = *(*int32)(unsafe.Add(a, uint32(bzh)+uint32(_consts[809])))
	if bzf != bzg {
		goto Bm
	}
	bzi = m.Env.PyDict_SetItem(m, av, av4, mj)
	a = m.M
	av5 = bzi
Bn:
	if 0 <= av5 {
		goto Bo
	}
	wF = 0
	f = e
	g = b
	h = wF
	i = wF
	j = wF
	k = mj
	l = av
	n = wF
	o = 3020
	p = wF
	goto a
Bm:
	bzj = m.Env.PyObject_SetItem(m, av, av4, mj)
	a = m.M
	av5 = bzj
	goto Bn
Bo:
	av6 = *(*int32)(unsafe.Add(a, uint32(mj)))
	if 1073741823 < av6 {
		goto pS
	}
	av7 = av6 + -1
	*(*int32)(unsafe.Add(a, uint32(mj))) = av7
	if av7 != 0 {
		goto pS
	}
	m.Env.X_Py_Dealloc(m, mj)
	a = m.M
pS:
	jv = m.Env.PyDict_New(m)
	a = m.M
	if jv == 0 {
		u = 0
		v = av
		w = 3028
		goto c
	}
	av8 = m.G1
	bzk = *(*int32)(unsafe.Add(a, uint32(av8)+uint32(_consts[250])))
	bzl = *(*int32)(unsafe.Add(a, uint32(av8)+uint32(_consts[810])))
	bzm = m.Env.PyDict_SetItem(m, jv, bzk, bzl)
	a = m.M
	if bzm < 0 {
		goto pP
	}
	wG = m.G1
	FR = 0
	bzn = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[811])))
	bzo = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[253])))
	bzp = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[1])))
	bzq = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[812])))
	fN = Fn4932(m, wG+802112, FR, bzn, FR, bzo, bzp, bzq)
	a = m.M
	if fN == FR {
		goto pP
	}
	bzr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fN)+76)) = jv
	wH = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < wH {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(jv))) = wH + 1
	if wH == 1073741823 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(jv))) = wH
	if wH != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
dk:
	bzs = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bzt = m.G9
	bzu = m.G1
	av9 = *(*int32)(unsafe.Add(a, uint32(bzu)+uint32(_consts[813])))
	if bzs != bzt {
		goto Bp
	}
	bzv = m.Env.PyDict_SetItem(m, av, av9, fN)
	a = m.M
	awa = bzv
Bq:
	awb = 0
	if awb <= awa {
		goto Br
	}
	FX = fN
	FY = awb
	FZ = 3028
	goto pN
Bp:
	bzw = m.Env.PyObject_SetItem(m, av, av9, fN)
	a = m.M
	awa = bzw
	goto Bq
Br:
	awc = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < awc {
		goto pT
	}
	awd = awc + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = awd
	if awd != 0 {
		goto pT
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
pT:
	awe = m.G1
	bzx = *(*int32)(unsafe.Add(a, uint32(awe)+uint32(_consts[4])))
	bzy = *(*int32)(unsafe.Add(a, uint32(awe)+uint32(_consts[801])))
	bzz = m.G8
	mk = Fn4936(m, bzz, bzy, bzx, av)
	a = m.M
	if mk == 0 {
		u = 0
		v = av
		w = 3014
		goto c
	}
	bzA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mk)
	a = m.M
	awf = 0
	awg = m.G1
	bzB = *(*int32)(unsafe.Add(a, uint32(awg)+uint32(_consts[1])))
	bzC = *(*int32)(unsafe.Add(a, uint32(awg)+uint32(_consts[801])))
	bzD = m.Env.PyDict_SetItem(m, bzB, bzC, mk)
	a = m.M
	if !(awf <= bzD) {
		FX = mk
		FY = awf
		FZ = 3014
		goto pN
	}
	awh = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < awh {
		goto pU
	}
	awi = awh + -1
	*(*int32)(unsafe.Add(a, uint32(mk))) = awi
	if awi != 0 {
		goto pU
	}
	m.Env.X_Py_Dealloc(m, mk)
	a = m.M
pU:
	awj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < awj {
		goto pV
	}
	awk = awj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = awk
	if awk != 0 {
		goto pV
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
pV:
	awl = 0
	FS = m.G1
	bzE = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[4])))
	awm = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[814])))
	bzF = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[253])))
	at = Fn4935(m, awl, bzE, awm, awm, bzF, awl)
	a = m.M
	if at == 0 {
		s = 1
		r = b
		t = 3035
		goto b
	}
	bzG = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bzH = m.G9
	awn = m.G1
	awo = *(*int32)(unsafe.Add(a, uint32(awn)+uint32(_consts[802])))
	awp = *(*int32)(unsafe.Add(a, uint32(awn)+uint32(_consts[322])))
	if bzG != bzH {
		goto Bs
	}
	bzI = m.Env.PyDict_SetItem(m, at, awp, awo)
	a = m.M
	awq = bzI
Bt:
	FT = 0
	if FT <= awq {
		goto Bu
	}
	u = FT
	v = at
	w = 3036
	goto c
Bs:
	bzJ = m.Env.PyObject_SetItem(m, at, awp, awo)
	a = m.M
	awq = bzJ
	goto Bt
Bu:
	jw = m.Env.PyDict_New(m)
	a = m.M
	if jw == 0 {
		awV = FT
		goto pW
	}
	awr = m.G1
	bzK = *(*int32)(unsafe.Add(a, uint32(awr)+uint32(_consts[250])))
	bzL = *(*int32)(unsafe.Add(a, uint32(awr)+uint32(_consts[284])))
	bzM = m.Env.PyDict_SetItem(m, jw, bzK, bzL)
	a = m.M
	if bzM < 0 {
		goto pX
	}
	wI = m.G1
	FU = 0
	bzN = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[815])))
	bzO = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[253])))
	bzP = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[1])))
	bzQ = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[816])))
	fO = Fn4932(m, wI+802128, FU, bzN, FU, bzO, bzP, bzQ)
	a = m.M
	if fO == FU {
		goto pX
	}
	bzR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fO)+76)) = jw
	wJ = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < wJ {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(jw))) = wJ + 1
	if wJ == 1073741823 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(jw))) = wJ
	if wJ != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, jw)
	a = m.M
dl:
	bzS = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bzT = m.G9
	bzU = m.G1
	aws = *(*int32)(unsafe.Add(a, uint32(bzU)+uint32(_consts[331])))
	if bzS != bzT {
		goto Bv
	}
	bzV = m.Env.PyDict_SetItem(m, at, aws, fO)
	a = m.M
	awt = bzV
Bw:
	if awt < 0 {
		awV = fO
		goto pW
	}
	awu = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < awu {
		goto pY
	}
	awv = awu + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = awv
	if awv != 0 {
		goto pY
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
pY:
	bzX = m.G1
	bzY = *(*int32)(unsafe.Add(a, uint32(bzX)+uint32(_consts[151])))
	ml = Fn4925(m, bzY)
	a = m.M
	if ml != 0 {
		goto Bx
	}
	F7 = at
	F8 = 3041
	goto pc
pW:
	u = awV
	v = at
	w = 3038
	goto c
pX:
	zC = 0
	awX = jw
	awY = zC
	awZ = zC
	aw0 = zC
	aw1 = at
	aw2 = zC
	aw3 = 3038
	goto pO
Bv:
	bzW = m.Env.PyObject_SetItem(m, at, aws, fO)
	a = m.M
	awt = bzW
	goto Bw
Bx:
	fP = m.Env.PyDict_New(m)
	a = m.M
	if fP == 0 {
		wK = 0
		f = e
		g = b
		h = wK
		i = wK
		j = wK
		k = wK
		l = at
		n = wK
		o = 3041
		p = ml
		goto a
	}
	aww = m.G1
	bzZ = *(*int32)(unsafe.Add(a, uint32(aww)+uint32(_consts[817])))
	bz0 = *(*int32)(unsafe.Add(a, uint32(aww)+uint32(_consts[818])))
	bz1 = m.Env.PyDict_SetItem(m, fP, bzZ, bz0)
	a = m.M
	if bz1 < 0 {
		goto dm
	}
	awx = m.G1
	bz2 = *(*int32)(unsafe.Add(a, uint32(awx)+uint32(_consts[250])))
	bz3 = *(*int32)(unsafe.Add(a, uint32(awx)+uint32(_consts[806])))
	bz4 = m.Env.PyDict_SetItem(m, fP, bz2, bz3)
	a = m.M
	if bz4 < 0 {
		goto dm
	}
	wL = m.G1
	FV = 0
	bz5 = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[819])))
	bz6 = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[253])))
	bz7 = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[1])))
	bz8 = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[820])))
	mm = Fn4932(m, wL+802144, FV, bz5, FV, bz6, bz7, bz8)
	a = m.M
	if mm == FV {
		goto dm
	}
	bz9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mm)+76)) = fP
	wM = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < wM {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = wM + 1
	if wM == 1073741823 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = wM
	if wM != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mm
	mn = Fn4931(m, ml, b+52, -2147483647)
	a = m.M
	awy = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < awy {
		goto pZ
	}
	awz = awy + -1
	*(*int32)(unsafe.Add(a, uint32(mm))) = awz
	if awz != 0 {
		goto pZ
	}
	m.Env.X_Py_Dealloc(m, mm)
	a = m.M
pZ:
	awA = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 1073741823 < awA {
		goto p0
	}
	awB = awA + -1
	*(*int32)(unsafe.Add(a, uint32(ml))) = awB
	if awB != 0 {
		goto p0
	}
	m.Env.X_Py_Dealloc(m, ml)
	a = m.M
p0:
	if mn != 0 {
		goto By
	}
	u = 0
	v = at
	w = 3041
	goto c
dm:
	mp = 0
	N = e
	O = b
	P = mp
	Q = mp
	R = fP
	S = mp
	T = mp
	U = at
	V = mp
	W = 3041
	X = ml
	Y = mp
	Z = mp
	goto e
By:
	bAa = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bAb = m.G9
	bAc = m.G1
	awC = *(*int32)(unsafe.Add(a, uint32(bAc)+uint32(_consts[809])))
	if bAa != bAb {
		goto Bz
	}
	bAd = m.Env.PyDict_SetItem(m, at, awC, mn)
	a = m.M
	awD = bAd
BA:
	if 0 <= awD {
		goto BB
	}
	wN = 0
	f = e
	g = b
	h = wN
	i = wN
	j = wN
	k = mn
	l = at
	n = wN
	o = 3041
	p = wN
	goto a
Bz:
	bAe = m.Env.PyObject_SetItem(m, at, awC, mn)
	a = m.M
	awD = bAe
	goto BA
BB:
	awE = *(*int32)(unsafe.Add(a, uint32(mn)))
	if 1073741823 < awE {
		goto p1
	}
	awF = awE + -1
	*(*int32)(unsafe.Add(a, uint32(mn))) = awF
	if awF != 0 {
		goto p1
	}
	m.Env.X_Py_Dealloc(m, mn)
	a = m.M
p1:
	jx = m.Env.PyDict_New(m)
	a = m.M
	if jx == 0 {
		u = 0
		v = at
		w = 3049
		goto c
	}
	awG = m.G1
	bAf = *(*int32)(unsafe.Add(a, uint32(awG)+uint32(_consts[250])))
	bAg = *(*int32)(unsafe.Add(a, uint32(awG)+uint32(_consts[821])))
	bAh = m.Env.PyDict_SetItem(m, jx, bAf, bAg)
	a = m.M
	if bAh < 0 {
		goto p2
	}
	wO = m.G1
	FW = 0
	bAi = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[822])))
	bAj = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[253])))
	bAk = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[1])))
	bAl = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[823])))
	fQ = Fn4932(m, wO+802160, FW, bAi, FW, bAj, bAk, bAl)
	a = m.M
	if fQ == FW {
		goto p2
	}
	bAm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fQ)+76)) = jx
	wP = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < wP {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(jx))) = wP + 1
	if wP == 1073741823 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(jx))) = wP
	if wP != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, jx)
	a = m.M
do:
	bAn = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bAo = m.G9
	bAp = m.G1
	awH = *(*int32)(unsafe.Add(a, uint32(bAp)+uint32(_consts[813])))
	if bAn != bAo {
		goto BC
	}
	bAq = m.Env.PyDict_SetItem(m, at, awH, fQ)
	a = m.M
	awI = bAq
BD:
	if 0 <= awI {
		goto BE
	}
	wQ = 0
	f = e
	g = b
	h = wQ
	i = wQ
	j = wQ
	k = wQ
	l = at
	n = wQ
	o = 3049
	p = fQ
	goto a
p2:
	wS = 0
	f = e
	g = b
	h = wS
	i = wS
	j = wS
	k = jx
	l = at
	n = wS
	o = 3049
	p = wS
	goto a
BC:
	bAr = m.Env.PyObject_SetItem(m, at, awH, fQ)
	a = m.M
	awI = bAr
	goto BD
BE:
	awJ = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < awJ {
		goto p3
	}
	awK = awJ + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = awK
	if awK != 0 {
		goto p3
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
p3:
	awL = m.G1
	bAs = *(*int32)(unsafe.Add(a, uint32(awL)+uint32(_consts[4])))
	bAt = *(*int32)(unsafe.Add(a, uint32(awL)+uint32(_consts[814])))
	bAu = m.G8
	mo = Fn4936(m, bAu, bAt, bAs, at)
	a = m.M
	if mo == 0 {
		u = 0
		v = at
		w = 3035
		goto c
	}
	bAv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mo)
	a = m.M
	awM = m.G1
	bAw = *(*int32)(unsafe.Add(a, uint32(awM)+uint32(_consts[1])))
	bAx = *(*int32)(unsafe.Add(a, uint32(awM)+uint32(_consts[814])))
	bAy = m.Env.PyDict_SetItem(m, bAw, bAx, mo)
	a = m.M
	if !(0 <= bAy) {
		wR = 0
		f = e
		g = b
		h = wR
		i = wR
		j = wR
		k = wR
		l = at
		n = wR
		o = 3035
		p = mo
		goto a
	}
	awN = *(*int32)(unsafe.Add(a, uint32(mo)))
	if 1073741823 < awN {
		goto p4
	}
	awO = awN + -1
	*(*int32)(unsafe.Add(a, uint32(mo))) = awO
	if awO != 0 {
		goto p4
	}
	m.Env.X_Py_Dealloc(m, mo)
	a = m.M
p4:
	awP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < awP {
		goto p5
	}
	awQ = awP + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = awQ
	if awQ != 0 {
		goto p5
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
p5:
	qG = m.Env.PyDict_New(m)
	a = m.M
	if qG == 0 {
		goto i
	}
	awR = 0
	awS = m.G1
	bAz = *(*int32)(unsafe.Add(a, uint32(awS)+uint32(_consts[1])))
	bAA = *(*int32)(unsafe.Add(a, uint32(awS)+uint32(_consts[824])))
	bAB = m.Env.PyDict_SetItem(m, bAz, bAA, qG)
	a = m.M
	if !(awR <= bAB) {
		u = awR
		v = qG
		w = 1
		goto c
	}
	awT = *(*int32)(unsafe.Add(a, uint32(qG)))
	if 1073741823 < awT {
		fR = b
		goto C
	}
	awU = awT + -1
	*(*int32)(unsafe.Add(a, uint32(qG))) = awU
	if awU != 0 {
		fR = b
		goto C
	}
	m.Env.X_Py_Dealloc(m, qG)
	a = m.M
	fR = b
	goto C
qH:
	aAd = *(*int32)(unsafe.Add(a, uint32(m1)))
	if !(aAd <= 1073741823) {
		s = mZ
		r = m0
		t = m2
		goto b
	}
	aAe = aAd + -1
	*(*int32)(unsafe.Add(a, uint32(m1))) = aAe
	if aAe != 0 {
		s = mZ
		r = m0
		t = m2
		goto b
	}
	m.Env.X_Py_Dealloc(m, m1)
	a = m.M
	s = mZ
	r = m0
	t = m2
	goto b
qa:
	bAJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bAJ != 0 {
		fR = r
		goto C
	}
	bAK = m.G1
	bAL = m.G3
	bAM = *(*int32)(unsafe.Add(a, uint32(bAL)))
	m.Env.PyErr_SetString(m, bAM, bAK+81155)
	a = m.M
	fR = r
	goto C
qc:
	aAm = 0
	goto qd
}
