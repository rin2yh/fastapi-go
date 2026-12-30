//go:build !arm64 && !amd64

package p2

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p1"
	"unsafe"
)

func Fn5651(m *base.Module, l0 int32) int32 {
	a := m.M
	var aAm, b, aAn, Hf, aAo, aAp, aAq, Hg, Hh, yj, AG, Hi, Hj, Hk, Hl, Hm int32
	var Hn, AH, aAr, aAs, aAt, aAu, AI, Ho, AJ, Hp, aAv, Hq, AK, aAw, Hr, aAx int32
	var Hs, Ht, Hu, Hv, Hw, Hx, Hy, AL, br, rt, Hz, HA, AM, aAy, aAz, m3 int32
	var yk, jD, aAA, aAB, HB, HC, aAC, HD, HE, AN, ru, aAD, aAE, AO, yl, AP int32
	var AQ, ym, yn, AR, AS, yo, AT, aAF, aAG, HF, HG, yp, aAH, yq, HH, HI int32
	var aAI, HJ, HK, AU, yr, HL, aAJ, HM, HN, AV, AW, HO, HP, HQ, HR, HS int32
	var AX, AY, aAK, aAL, aAM, HT, dE, aAN, HU, aAO, HV, m4, aAP, HW, aAQ, HX int32
	var aAR, HY, aAS, HZ, aAT, H0, aAU, H1, rv, H2, H3, H4, H5, aAV, aAW, H6 int32
	var aAX, aAY, aAZ, H7, aA0, rw, rx, H8, H9, Ia, Ib, Ic, aA1, Id, aA2, aA3 int32
	var AZ, aA4, Ie, aA5, aA6, aA7, A0, aA8, aA9, aBa, aBb, A1, aBc, aBd, If, aBe int32
	var aBf, aBg, aBh, aBi, aBj, aBk, aBl, aBm, aBn, aBo, aBp, aBq, aBr, aBs, aBt, aBu int32
	var aBv, aBw, aBx, aBy, aBz, aBA, aBB, aBC, aBD, aBE, aBF, e, ry, aBG, aBH, m5 int32
	var Ig, aBI, aBJ, aBK, Ih, Ii, rz, aBL, aBM, m6, Ij, aBN, aBO, aBP, Ik, Il int32
	var rA, aBQ, aBR, m7, Im, aBS, aBT, aBU, In, Io, rB, aBV, aBW, m8, Ip, aBX int32
	var aBY, aBZ, Iq, Ir, rC, aB0, aB1, m9, Is, aB2, aB3, aB4, It, Iu, rD, aB5 int32
	var aB6, na, Iv, aB7, aB8, aB9, Iw, Ix, rE, aCa, aCb, nb, Iy, aCc, aCd, aCe int32
	var Iz, IA, rF, aCf, aCg, nc, IB, aCh, aCi, aCj, IC, ID, rG, aCk, aCl, nd int32
	var IE, aCm, aCn, aCo, IF, IG, rH, aCp, aCq, ne, IH, aCr, aCs, aCt, II, IJ int32
	var rI, aCu, aCv, aCw, A2, aCx, aP, rJ, IK, IL, IM, IN, cG, IO, nf, IP int32
	var aCy, aCz, aCA, IQ, IR, ng, IS, aCB, aCC, aCD, IT, IU, nh, IV, aCE, aCF int32
	var aCG, IW, IX, ni, IY, aCH, aCI, aCJ, IZ, I0, nj, I1, aCK, aCL, aCM, fS int32
	var I2, I3, I4, I5, aCN, I6, A3, jE, aCO, I7, nk, I8, aCP, aCQ, aCR, fT int32
	var I9, Ja, Jb, Jc, Jd, aCS, A4, aCT, jF, aCU, Je, nl, Jf, aCV, aCW, aCX int32
	var fU, Jg, Jh, Ji, Jj, Jk, aCY, A5, aCZ, jG, aC0, Jl, nm, Jm, aC1, aC2 int32
	var aC3, fV, Jn, Jo, Jp, Jq, Jr, aC4, A6, aC5, jH, aC6, Js, nn, Jt, aC7 int32
	var aC8, aC9, fW, Ju, Jv, Jw, Jx, Jy, aDa, A7, aDb, jI, aDc, Jz, no, JA int32
	var aDd, aDe, aDf, fX, JB, JC, JD, JE, A8, aDg, aDh, A9, aDi, cH, JF, JG int32
	var ys, JH, np, JI, aDj, aDk, aDl, JJ, JK, nq, JL, aDm, aDn, aDo, fY, JM int32
	var JN, JO, JP, yt, aDp, JQ, nr, Ba, Bb, JR, ns, aDq, aDr, aDs, JS, JT int32
	var JU, JV, JW, JX, aDt, Bc, aDu, jJ, aDv, JY, nt, JZ, aDw, aDx, aDy, fZ int32
	var J0, J1, J2, J3, J4, aDz, Bd, aDA, jK, aDB, J5, nu, J6, aDC, aDD, aDE int32
	var f0, J7, J8, J9, Ka, jL, aDF, aDG, aDH, aDI, aDJ, aDK, aDL, Kb, nv, nw int32
	var aDM, aDN, aDO, aDP, aDQ, aDR, Be, Kc, nx, aDS, aDT, aDU, Kd, Ke, Kf, Kg int32
	var Kh, cI, aDV, aDW, aDX, aDY, aDZ, aD0, aD1, aD2, aD3, aD4, Ki, ny, dF, aD5 int32
	var aD6, aD7, aD8, aD9, aEa, aEb, aEc, aEd, Bf, Kj, nz, aEe, aEf, aEg, Kk, Kl int32
	var Km, Kn, Ko, Kp, aEh, Bg, aEi, jM, aEj, Kq, nA, Kr, aEk, aEl, aEm, f1 int32
	var Ks, Kt, Ku, Kv, Kw, aEn, Bh, aEo, jN, aEp, Kx, nB, Ky, aEq, aEr, aEs int32
	var f2, Kz, KA, KB, KC, rK, aEt, aEu, nC, KD, aEv, aEw, aEx, KE, KF, dG int32
	var aEy, aEz, aEA, aEB, aEC, aED, aEE, aEF, KG, nD, f3, aEG, aEH, aEI, aEJ, aEK int32
	var aEL, aEM, Bi, KH, nE, aEN, aEO, aEP, KI, KJ, KK, KL, KM, rL, aEQ, aER int32
	var aES, aET, Bj, aEU, bh, yu, KN, KO, KP, f4, KQ, nF, KR, aEV, aEW, aEX int32
	var KS, KT, nG, KU, aEY, aEZ, aE0, KV, KW, nH, KX, aE1, aE2, aE3, KY, KZ int32
	var nI, K0, aE4, aE5, aE6, f5, K1, K2, K3, K4, K5, aE7, Bk, aE8, jO, aE9 int32
	var K6, nJ, K7, aFa, aFb, aFc, f6, K8, K9, La, Lb, yv, aFd, aFe, aFf, Bl int32
	var aFg, by, Bm, Lc, Ld, nK, Le, nL, Lf, Lg, Lh, nM, Li, aFh, aFi, aFj int32
	var Lj, Lk, nN, Ll, aFk, aFl, aFm, Lm, Ln, nO, Lo, aFn, aFo, aFp, f7, Lp int32
	var Lq, Lr, Ls, Bn, aFq, Lt, aFr, cJ, Lu, Lv, yw, Lw, nP, Lx, aFs, aFt int32
	var aFu, Ly, Lz, nQ, LA, aFv, aFw, aFx, f8, LB, LC, LD, LE, yx, aFy, aFz int32
	var aFA, LF, aFB, cK, LG, LH, yy, LI, nR, LJ, aFC, aFD, aFE, LK, LL, nS int32
	var LM, aFF, aFG, aFH, f9, LN, LO, LP, LQ, rM, aFI, aFJ, aFK, aFL, bi, yz int32
	var LR, LS, LT, ga, LU, nT, LV, aFM, aFN, aFO, LW, LX, nU, LY, aFP, aFQ int32
	var aFR, LZ, L0, nV, L3, aFS, aFT, aFU, L5, L7, nW, Ma, aFV, aFW, aFX, gb int32
	var Mb, Mc, Md, Me, rN, aFY, aFZ, aF0, aQ, rO, Mf, Mg, Mh, Mi, cL, Mj int32
	var nX, Mk, aF1, aF2, aF3, Ml, Mm, nY, Mn, aF4, aF5, aF6, Mo, Mp, nZ, Mq int32
	var aF7, aF8, aF9, Mr, Ms, n0, Mt, aGa, aGb, aGc, Mu, Mv, n1, Mw, aGd, aGe int32
	var aGf, gc, Mx, My, Mz, MA, jP, aGg, aGh, aGi, aGj, aGk, aGl, aGm, aR, rP int32
	var MB, MC, MD, ME, cM, MF, n2, MG, aGn, aGo, aGp, MH, MI, n3, MJ, aGq int32
	var aGr, aGs, MK, ML, n4, MM, aGt, aGu, aGv, MN, MO, n5, MP, aGw, aGx, aGy int32
	var MQ, MR, n6, MS, aGz, aGA, aGB, gd, MT, MU, MV, MW, Bo, aGC, aGD, aGE int32
	var jQ, MX, aGF, MY, n7, MZ, aGG, aGH, aGI, ge, M0, M1, M2, M3, Bp, aGJ int32
	var aGK, aGL, jR, M4, aGM, M5, n8, M6, aGN, aGO, aGP, gf, M7, M8, M9, Na int32
	var n9, aGQ, aGR, aGS, aGT, aGU, aGV, bj, yA, Nb, Nc, Nd, gg, Ne, oa, Nf int32
	var aGW, aGX, aGY, Ng, Nh, ob, Ni, aGZ, aG0, aG1, Nj, Nk, oc, Nl, aG2, aG3 int32
	var aG4, gh, Nm, Nn, od, No, aG5, aG6, aG7, gi, Np, Nq, Nr, Ns, gj, aG8 int32
	var aG9, aHa, aHb, aHc, aHd, aHe, aHf, oe, of, aHg, aHh, aHi, aHj, aHk, aHl, Bq int32
	var Nt, og, aHm, aHn, aHo, Nu, Nv, Nw, Nx, Ny, Br, aHp, aHq, cN, Nz, NA int32
	var yB, NB, oh, NC, aHr, aHs, aHt, gk, ND, NE, oi, NF, aHu, aHv, aHw, gl int32
	var NG, NH, NI, NJ, Bs, aHx, aHy, NK, aHz, jS, NL, aHA, NM, oj, NN, aHB int32
	var aHC, aHD, gm, NO, NP, NQ, NR, yC, aHE, aHF, aHG, aHH, cO, NS, NT, yD int32
	var NU, ok, NV, aHI, aHJ, aHK, gn, NW, NX, ol, NY, aHL, aHM, aHN, gp, NZ int32
	var N0, N1, N2, yE, aHO, aHP, aHQ, aHR, cP, N3, N4, yF, N5, om, N6, aHS int32
	var aHT, aHU, gq, N7, N8, on, N9, aHV, aHW, aHX, gr, Oa, Ob, Oc, Od, bL int32
	var aHY, aHZ, aH0, aH1, aH2, aH3, aH4, aH5, aH6, oo, cQ, aH7, aH8, aH9, aIa, aIb int32
	var aIc, aId, Bt, Oe, op, aIe, aIf, aIg, Of, Og, Oh, Oi, Oj, Bu, aIh, aIi int32
	var Ok, aIj, jT, Ol, aIk, Om, oq, On, aIl, aIm, aIn, gs, Oo, Op, Oq, Or int32
	var or, aIo, aIp, aIq, aIr, aIs, aS, rQ, Os, Ot, Ou, Ov, cR, Ow, os, Ox int32
	var aIt, aIu, aIv, gt, Oy, Oz, ot, OA, aIw, aIx, aIy, gu, OB, OC, ou, OD int32
	var aIz, aIA, aIB, gv, OE, OF, ov, OG, aIC, aID, aIE, gw, OH, OI, ow, OJ int32
	var aIF, aIG, aIH, gx, OK, OL, OM, ON, Bv, aII, aIJ, OO, aIK, jU, OP, aIL int32
	var OQ, ox, OR, aIM, aIN, aIO, gy, OS, OT, OU, OV, rR, aIP, aIQ, aIR, aIS int32
	var aIT, bz, Bw, OW, OX, oy, OY, oz, OZ, aIU, aIV, aIW, gz, O0, O1, oA int32
	var O2, aIX, aIY, aIZ, gA, O3, O4, oB, O5, aI0, aI1, aI2, gB, O6, O7, O8 int32
	var O9, Bx, aI3, aI4, cS, Pa, Pb, yG, Pc, oC, Pd, aI5, aI6, aI7, gC, Pe int32
	var Pf, oD, Pg, aI8, aI9, aJa, gD, Ph, Pi, Pj, Pk, By, aJb, aJc, Pl, aJd int32
	var jV, Pm, aJe, Pn, oE, Po, aJf, aJg, aJh, gE, Pp, Pq, Pr, Ps, yH, aJi int32
	var aJj, aJk, aJl, cT, Pt, Pu, yI, Pv, oF, Pw, aJm, aJn, aJo, gF, Px, Py int32
	var oG, Pz, aJp, aJq, aJr, gG, PA, PB, PC, PD, yJ, aJs, aJt, aJu, aJv, cU int32
	var PE, PF, yK, PG, oH, PH, aJw, aJx, aJy, gH, PI, PJ, oI, PK, aJz, aJA int32
	var aJB, gI, PL, PM, PN, PO, Bz, aJC, aJD, PP, aJE, jW, PQ, aJF, PR, oJ int32
	var PS, aJG, aJH, aJI, gJ, PT, PU, PV, PW, yL, aJJ, aJK, aJL, aJM, cV, PX int32
	var PY, yM, PZ, oK, P0, aJN, aJO, aJP, gK, P1, P2, oL, aJQ, aJR, aJS, dH int32
	var P3, P4, P5, P6, aJT, aJU, cW, aJV, aJW, aJX, aJY, P7, P8, P9, Qa, Qb int32
	var yN, aJZ, aJ0, aJ1, Qc, aJ2, cX, Qd, Qe, yO, Qf, oM, Qg, aJ3, aJ4, aJ5 int32
	var gL, Qh, Qi, oN, aJ6, aJ7, aJ8, dI, Qj, Qk, Ql, Qm, BA, aJ9, aKa, aKb int32
	var jX, Qn, aKc, Qo, oO, aKd, aKe, aKf, dJ, Qp, Qq, Qr, Qs, BB, aKg, aKh int32
	var aKi, jY, Qt, aKj, Qu, oP, aKk, aKl, aKm, dK, Qv, Qw, Qx, Qy, BC, aKn int32
	var aKo, Qz, aKp, jZ, QA, aKq, QB, oQ, aKr, aKs, aKt, dL, QC, QD, QE, QF int32
	var BD, aKu, aKv, QG, aKw, j0, QH, aKx, QI, oR, aKy, aKz, aKA, dM, QJ, QK int32
	var QL, QM, aKB, aKC, gM, aKD, QN, aKE, QO, aKF, aKG, j1, QP, QQ, BE, aKH int32
	var aKI, aKJ, QR, QS, QT, QU, aKK, BF, aKL, j2, aKM, QV, oS, QW, aKN, aKO int32
	var aKP, QX, QY, QZ, Q0, aKQ, aKR, gN, aKS, Q1, aKT, Q2, aKU, aKV, j3, Q3 int32
	var Q4, aKW, aKX, oT, Q5, Q6, BG, Q7, aKY, aKZ, aK0, Q8, Q9, aK1, aK2, j4 int32
	var aK3, aK4, oU, j5, Ra, Rb, Rc, Rd, aK5, aK6, oV, oW, j6, Re, Rf, Rg int32
	var Rh, Ri, Rj, aK7, aK8, aK9, Rk, Rl, aLa, aLb, j7, aLc, aLd, oX, Rm, Rn int32
	var aLe, j8, Ro, oY, Rp, Rq, Rr, Rs, Rt, Ru, Rv, Rw, Rx, oZ, yP, Ry int32
	var aLf, aLg, aLh, Rz, RA, aLi, aLj, j9, aLk, aLl, o0, dN, RB, RC, RD, RE int32
	var aLm, aLn, ka, aLo, aLp, o1, o2, RF, RG, RH, RI, gO, RJ, RK, RL, RM int32
	var aLq, aLr, kb, aLs, aLt, o3, o4, RN, RO, RP, RQ, o5, RR, RS, RT, RU int32
	var RV, RW, aLu, aLv, aLw, RX, RY, aLx, aLy, o6, BH, RZ, aLz, aLA, aLB, R0 int32
	var R1, aLC, aLD, bM, aLE, aLF, kc, aLG, aLH, o7, gP, R2, R3, R4, R5, aLI int32
	var aLJ, gQ, aLK, R6, aLL, R7, aLM, aLN, kd, R8, R9, o8, Sa, Sb, Sc, Sd int32
	var o9, Se, Sf, Sg, Sh, Si, BI, Sj, aLO, aLP, aLQ, Sk, Sl, aLR, aLS, b8 int32
	var aLT, aLU, pa, aLV, aLW, gR, Sm, Sn, aLX, aLY, gS, So, aLZ, aL0, Sp, aL1 int32
	var aL2, aL3, ke, Sq, Sr, aL4, pb, Ss, St, pc, Su, Sv, Sw, Sx, pd, kf int32
	var Sy, Sz, SA, SB, BJ, SC, aL5, aL6, aL7, SD, SE, aL8, aL9, gT, aMa, SF int32
	var aMb, SG, aMc, aMd, kg, SH, SI, aMe, pe, SJ, SK, SL, SM, aMf, aMg, aMh int32
	var SN, SO, aMi, aMj, gU, aMk, SP, aMl, SQ, aMm, aMn, pf, rS, SR, SS, pg int32
	var ST, SU, SV, SW, aMo, aMp, aMq, SX, SY, aMr, aMs, gV, aMt, SZ, aMu, S0 int32
	var aMv, aMw, ph, S1, S2, pi, S3, S4, yQ, S5, aMx, aMy, aMz, S6, S7, aMA int32
	var aMB, a2, aMC, aMD, a3, aME, aMF, gW, S8, aMG, S9, aMH, Ta, aMI, aMJ, aX int32
	var Tb, Tc, aMK, aML, gX, aMM, Td, aMN, Te, aMO, aMP, aY, Tf, Tg, yR, aMQ int32
	var aMR, gY, pj, aMS, Th, aMT, Ti, aMU, aMV, a4, pk, Tj, Tk, aMW, aMX, gZ int32
	var rT, aMY, Tl, aMZ, Tm, aM0, aM1, bk, rU, Tn, To, aM2, aM3, g0, yS, aM4 int32
	var Tp, aM5, Tq, aM6, aM7, bs, yT, Tr, Ts, aM8, aM9, bA, BK, aNa, aNb, bB int32
	var BL, ar, Tt, aNc, aNd, aNe, aNf, aNg, aNh, aNi, aNj, aNk, aNl, aNm, aNn, aNo int32
	var Tu, Tv, aNp, aNq, aNr, aNs, aNt, aNu, Tw, Tx, aNv, Ty, Tz, aNw, TA, TB int32
	var aNx, TC, TD, aNy, TE, TF, aNz, TG, TH, TI, aNA, yU, TJ, TK, aNB, TL int32
	var TM, aNC, aND, TN, TO, TP, aNE, yV, BM, TQ, g1, TR, aNF, aNG, aNH, TS int32
	var TT, TU, dO, TV, aNI, aNJ, aNK, TW, aNL, aNM, aNN, rV, BN, aNO, aNP, aNQ int32
	var aNR, g2, aNS, rW, TX, aNT, aNU, aNV, TY, TZ, dP, T1, aNW, aNX, aNY, T2 int32
	var aNZ, aN0, aN1, rX, BO, aN2, aN3, aN4, aN5, g3, aN6, rY, T3, aN7, aN8, aN9 int32
	var T4, T5, T6, aOa, aOb, kh, aOc, aOd, pl, T7, ki, T8, T9, Ua, Ub, aOe int32
	var aOf, pm, pn, kj, rZ, Uc, Ud, Ue, Uf, aOg, aOh, po, Ug, pp, Uh, Ui int32
	var Uj, Uk, Ul, Um, aOi, aOj, aOk, Un, Uo, aOl, aOm, pq, aOn, aOo, r0, Up int32
	var pr, Uq, Ur, Us, Ut, BP, Uu, aOp, aOq, aOr, Uv, Uw, aOs, aOt, ps, aOu int32
	var aOv, pt, Ux, Uy, kk, aOw, aOx, pu, Uz, UA, UB, BQ, UC, aOy, aOz, aOA int32
	var UD, UE, bl, pv, aOB, aOC, pw, aOD, aOE, aOF, UF, UG, UH, aOG, aOH, px int32
	var aOI, aOJ, aOK, UI, UJ, UK, aOL, aOM, py, aON, aOO, aOP, UL, UM, UN, aOQ int32
	var aOR, pz, aOS, aOT, aOU, UO, UP, UQ, UR, US, aOV, aOW, aOX, UT, UU, b9 int32
	var UV, aOY, aOZ, aO0, UW, aO1, aO2, aO3, UX, aO4, aO5, aO6, r1, UY, aO7, aO8 int32
	var aO9, aPa, g4, pA, aPb, r2, UZ, aPc, aPd, aPe, U0, U1, U2, cY, U3, aPf int32
	var aPg, aPh, U4, aPi, aPj, aPk, U5, aPl, aPm, aPn, r3, BR, aPo, aPp, aPq, aPr int32
	var g5, aPs, r4, U6, U7, aPt, aPu, aPv, U8, U9, ca, Va, aPw, aPx, aPy, Vb int32
	var aPz, aPA, aPB, Vc, aPC, aPD, aPE, r5, Vd, aPF, aPG, aPH, aPI, g6, pB, aPJ int32
	var r6, Ve, aPK, aPL, aPM, Vf, Vg, Vh, cZ, Vi, aPN, aPO, aPP, Vj, aPQ, aPR int32
	var aPS, Vk, aPT, aPU, aPV, r7, BS, aPW, aPX, aPY, aPZ, g7, aP0, r8, Vl, Vm int32
	var aP1, aP2, aP3, Vn, Vo, c0, Vp, aP4, aP5, aP6, Vq, aP7, aP8, aP9, r9, Vr int32
	var aQa, aQb, aQc, aQd, g8, pC, aQe, sa, Vs, aQf, aQg, aQh, Vt, Vu, Vv, aQi int32
	var aQj, pD, aQk, kl, Vw, Vx, Vy, aQl, aQm, pE, pF, pG, sb, Vz, VA, VB int32
	var VC, aQn, pH, VD, VE, VF, aQo, aQp, aQq, VG, VH, VI, cb, VJ, aQr, aQs int32
	var aQt, VK, aQu, aQv, aQw, VL, aQx, aQy, aQz, VM, aQA, aQB, aQC, sc, BT, aQD int32
	var aQE, aQF, aQG, g9, aQH, sd, VN, aQI, aQJ, aQK, VO, VP, aQL, aQM, ha, aQN int32
	var aQO, km, aQP, aQQ, pI, aQR, aQS, pJ, VQ, pK, VR, VS, VT, VU, VV, VW int32
	var VX, VY, VZ, aQT, aQU, aQV, yW, V0, V1, dQ, V2, aQW, aQX, aQY, V3, aQZ int32
	var aQ0, aQ1, se, BU, aQ2, aQ3, aQ4, aQ5, hb, aQ6, sf, V4, aQ7, aQ8, aQ9, V5 int32
	var V6, aRa, aRb, bm, V7, bN, BV, V8, V9, yX, dR, Wa, BW, Wb, aRc, aRd int32
	var dS, Wc, aRe, aRf, Wd, We, aRg, aRh, kn, yY, aRi, Wf, aRj, aRk, aRl, BX int32
	var Wg, Wh, Wi, Wj, Wk, Wl, Wm, Wn, yZ, aRm, Wo, aRn, aRo, c, d, BY int32
	var dT, Wp, aRp, aRq, aRr, Wq, aRs, aRt, aRu, aRv, aRw, aRx, Wr, aRy, aRz, Ws int32
	var Wt, Wu, aRA, aRB, Wv, Ww, Wx, aRC, aRD, Wy, BZ, Wz, cc, WA, WB, aRE int32
	var aRF, aRG, WC, aRH, aRI, aRJ, WD, aRK, aRL, aRM, WE, aRN, aRO, aRP, sg, B0 int32
	var aRQ, aRR, aRS, aRT, c1, aRU, aRV, B1, WF, sh, aRW, aRX, aRY, WG, aRZ, aR0 int32
	var WH, WI, WJ, q, aR1, aR2, hc, aR3, aR4, hd, aR5, WK, aR6, WL, aR7, aR8 int32
	var pL, WM, WN, si, WO, WP, aT, pM, WQ, WR, WS, WT, aR9, aSa, WU, WV int32
	var aSb, aSc, he, aSd, aSe, hf, aSf, WW, aSg, WX, aSh, aSi, pN, y0, WY, WZ int32
	var sj, W0, W1, pO, W2, W3, W4, W5, aSj, aSk, W6, W7, aSl, aSm, hg, aSn int32
	var aSo, hh, B2, aSp, W8, aSq, W9, aSr, aSs, pP, B3, Xa, Xb, sk, Xc, Xd int32
	var B4, pQ, Xe, Xf, Xg, Xh, aSt, aSu, Xi, Xj, aSv, aSw, hi, aSx, aSy, hj int32
	var aSz, Xk, aSA, Xl, aSB, aSC, pR, Xm, Xn, sl, Xo, Xp, pS, Xq, Xr, Xs int32
	var Xt, aSD, aSE, Xu, Xv, aSF, aSG, hk, aSH, aSI, hl, aSJ, Xw, aSK, Xx, aSL int32
	var aSM, pT, y1, Xy, Xz, sm, XA, XB, pU, XC, XD, XE, XF, aSN, aSO, XG int32
	var XH, aSP, aSQ, hm, aSR, aSS, hn, B5, aST, XI, aSU, XJ, aSV, aSW, pV, B6 int32
	var XK, XL, sn, XM, XN, B7, pW, XO, XP, XQ, XR, aSX, aSY, XS, XT, aSZ int32
	var aS0, ho, aS1, aS2, hp, aS3, XU, aS4, XV, aS5, aS6, pX, XW, XX, so, XY int32
	var XZ, pY, X0, X1, X2, X3, aS7, aS8, aS9, X4, X5, aTa, aTb, hq, aTc, X6 int32
	var aTd, X7, aTe, aTf, bO, X8, X9, aTg, aTh, hr, aTi, aTj, hs, Ya, aTk, Yb int32
	var aTl, Yc, aTm, aTn, pZ, B8, Yd, Ye, sp, Yf, Yg, Yh, p0, Yi, Yj, Yk int32
	var Yl, aTo, Ym, Yn, Yo, Yp, Yq, aTp, aTq, ht, aTr, Yr, aTs, Ys, aTt, aTu int32
	var c2, Yt, Yu, aTv, aTw, p1, aTx, aTy, hu, aTz, Yv, aTA, Yw, aTB, aTC, p2 int32
	var Yx, Yy, sq, Yz, YA, p3, YB, YC, YD, YE, aTD, YF, YG, YH, YI, YJ int32
	var aTE, aTF, hv, aTG, YK, aTH, YL, aTI, aTJ, bP, YM, YN, aTK, aTL, hw, aTM int32
	var aTN, hx, aTO, YO, aTP, YP, aTQ, aTR, p4, YQ, YR, sr, YS, YT, p5, YU int32
	var YV, YW, YX, aTS, YY, YZ, Y0, Y1, Y2, aTT, aTU, hy, aTV, Y3, aTW, Y4 int32
	var aTX, aTY, bQ, Y5, Y6, aTZ, aT0, hz, aT1, aT2, hA, Y7, aT3, Y8, aT4, Y9 int32
	var aT5, aT6, p6, B9, Za, Zb, ss, Zc, Zd, Ze, p7, Zf, Zg, Zh, Zi, aT7 int32
	var Zj, Zk, Zl, Zm, Zn, aT8, aT9, dU, aUa, aUb, p8, aUc, aUd, hB, aUe, Zo int32
	var aUf, Zp, aUg, aUh, p9, Zq, Zr, st, Zs, Zt, qa, Zu, Zv, Zw, Zx, Ca int32
	var aUi, Zy, Zz, ZA, ZB, ZC, aUj, aUk, cd, aUl, aUm, hC, aUn, aUo, hD, aUp int32
	var ZD, aUq, ZE, aUr, aUs, qb, ZF, ZG, su, ZH, ZI, qc, ZJ, ZK, ZL, ZM int32
	var aUt, ZN, ZO, ZP, ZQ, ZR, aUu, aUv, ce, aUw, aUx, hE, aUy, aUz, hF, ZS int32
	var aUA, ZT, aUB, ZU, aUC, aUD, qd, Cb, ZV, ZW, sv, ZX, ZY, ZZ, qe, Z0 int32
	var Z1, Z2, Z3, Cc, aUE, Z4, Z5, Z6, Z7, Z8, aUF, aUG, dV, aUH, aUI, qf int32
	var aUJ, aUK, hG, aUL, Z9, aUM, aaa, aUN, aUO, qg, aab, aac, sw, aad, aae, qh int32
	var aaf, aag, aah, aai, aUP, aaj, aak, aal, aam, aan, aUQ, aUR, c3, aUS, aUT, ko int32
	var aUU, aUV, hH, aUW, aao, aUX, aap, aUY, aUZ, qi, aaq, aar, sx, aas, aat, qj int32
	var aau, aav, aaw, aax, Cd, aU0, aay, aaz, aaA, aaB, aaC, aU1, aU2, qk, aU3, aU4 int32
	var sy, ql, aaD, aaE, aaF, aaG, aU5, aU6, Ce, aaH, aaI, y2, aU7, aU8, dW, aU9 int32
	var aVa, qm, aVb, aVc, sz, aaJ, qn, aaK, aaL, aaM, aaN, aVd, aaO, aaP, aaQ, aaR int32
	var aVe, aVf, c4, y3, aVg, aVh, kp, aVi, aVj, hI, aVk, aaS, aVl, aaT, aVm, aVn int32
	var qo, sA, aaU, aaV, sB, aaW, aaX, qp, aaY, aaZ, aa0, aa1, aVo, Cf, aa2, aa3 int32
	var aa4, aa5, aVp, aVq, cf, aVr, aVs, hJ, aVt, aVu, hK, aa6, aVv, aa7, aVw, aa8 int32
	var aVx, aVy, qq, aa9, aba, abb, sC, abc, abd, abe, abf, qr, abg, abh, abi, abj int32
	var aVz, abk, abl, abm, abn, Cg, sD, aVA, aVB, aVC, aVD, kq, aVE, aVF, aVG, abo int32
	var abp, Ch, sE, aVH, aVI, aVJ, aVK, kr, aVL, aVM, aVN, abq, abr, Ci, sF, aVO int32
	var aVP, aVQ, aVR, ks, aVS, aVT, aVU, abs, abt, Cj, sG, aVV, aVW, aVX, aVY, kt int32
	var aVZ, aV0, aV1, abu, abv, Ck, sH, aV2, aV3, aV4, aV5, ku, aV6, aV7, aV8, abw int32
	var abx, aV9, aWa, hL, aWb, aby, aWc, abz, aWd, aWe, dX, abA, abB, aWf, abC, aWg int32
	var abD, aWh, aWi, hM, abE, abF, Cl, sI, aWj, aWk, aWl, aWm, kv, aWn, aWo, Cm int32
	var abG, abH, abI, abJ, Cn, sJ, aWp, aWq, aWr, aWs, kw, aWt, aWu, aWv, Co, abK int32
	var abL, aWw, aWx, hN, aWy, abM, aWz, abN, aWA, aWB, dY, Cp, abO, abP, aWC, abQ int32
	var aWD, abR, aWE, aWF, hO, abS, abT, sK, abU, aWG, aWH, aWI, aWJ, kx, aWK, aWL int32
	var abV, abW, abX, abY, aWM, aWN, hP, aWO, abZ, aWP, ab0, aWQ, aWR, dZ, ab1, ab2 int32
	var aWS, ab3, aWT, ab4, aWU, aWV, hQ, ab5, ab6, Cq, sL, aWW, aWX, aWY, aWZ, ky int32
	var aW0, aW1, Cr, ab7, ab8, ab9, aca, aW2, aW3, hR, aW4, acb, aW5, acc, aW6, aW7 int32
	var d0, Cs, acd, ace, aW8, acf, aW9, acg, aXa, aXb, hS, ach, aci, sM, acj, aXc int32
	var aXd, aXe, aXf, kz, aXg, aXh, ack, acl, acm, acn, aXi, aXj, hT, aXk, aco, aXl int32
	var acp, aXm, aXn, hU, acq, acr, sN, acs, aXo, aXp, aXq, aXr, kA, aXs, aXt, act int32
	var acu, acv, acw, aXu, aXv, hV, aXw, acx, aXx, acy, aXy, aXz, d1, acz, acA, aXA int32
	var acB, aXB, acC, aXC, aXD, hW, acD, acE, Ct, sO, aXE, aXF, aXG, aXH, kB, aXI int32
	var aXJ, Cu, acF, acG, acH, acI, aXK, aXL, hX, aXM, acJ, aXN, acK, aXO, aXP, d2 int32
	var Cv, acL, acM, aXQ, acN, aXR, acO, aXS, aXT, hY, acP, acQ, sP, acR, aXU, aXV int32
	var aXW, aXX, kC, aXY, aXZ, acS, acT, acU, acV, aX0, aX1, hZ, aX2, acW, aX3, acX int32
	var aX4, aX5, d3, acY, acZ, aX6, ac0, aX7, ac1, aX8, aX9, h0, Cw, ac2, ac3, Cx int32
	var sQ, aYa, aYb, aYc, aYd, kD, ac4, ac5, aYe, aYf, Cy, ac6, ac7, ac8, ac9, aYg int32
	var aYh, h1, aYi, ada, aYj, adb, aYk, aYl, d4, Cz, adc, add, aYm, ade, aYn, adf int32
	var aYo, aYp, h2, adg, adh, sR, adi, aYq, aYr, aYs, aYt, kE, CA, aYu, aYv, CB int32
	var adj, adk, adl, adm, aYw, aYx, h3, aYy, adn, aYz, ado, aYA, aYB, h4, adp, adq int32
	var sS, adr, aYC, aYD, aYE, aYF, kF, CC, aYG, aYH, CD, ads, adt, adu, adv, aYI int32
	var aYJ, h5, aYK, adw, aYL, adx, aYM, aYN, h6, ady, adz, sT, adA, aYO, aYP, aYQ int32
	var aYR, kG, CE, aYS, aYT, CF, adB, adC, adD, adE, aYU, aYV, h7, aYW, adF, aYX int32
	var adG, aYY, aYZ, h8, adH, adI, sU, adJ, aY0, aY1, aY2, aY3, kH, CG, aY4, aY5 int32
	var CH, adK, adL, adM, adN, aY6, aY7, h9, aY8, adO, aY9, adP, aZa, aZb, d5, adQ int32
	var adR, aZc, adS, aZd, adT, aZe, aZf, c5, CI, adU, adV, CJ, aZg, aZh, qs, aZi int32
	var aZj, sV, qt, adW, adX, adY, adZ, aZk, CK, ad0, ad1, ad2, ad3, aZl, aZm, ia int32
	var aZn, ad4, aZo, ad5, aZp, aZq, d6, CL, ad6, ad7, aZr, ad8, aZs, ad9, aZt, aZu int32
	var ib, aea, aeb, sW, aec, aZv, aZw, aZx, aZy, kI, CM, aZz, aZA, CN, aed, aee int32
	var aef, aeg, aZB, aZC, kJ, CO, sX, aZD, aZE, aZF, aZG, kK, aZH, aZI, CP, aeh int32
	var aei, aej, aek, ael, aZJ, aZK, kL, sY, aem, aZL, aZM, aZN, aZO, kM, CQ, aZP int32
	var aZQ, CR, aen, aeo, aep, aeq, aZR, aZS, kN, CS, sZ, aZT, aZU, aZV, aZW, kO int32
	var aZX, aZY, CT, aer, aes, aet, aeu, aev, aZZ, aZ0, kP, s0, aew, aZ1, aZ2, aZ3 int32
	var aZ4, kQ, CU, aZ5, aZ6, CV, aex, aey, aez, aeA, aZ7, aZ8, kR, CW, s1, aZ9 int32
	var a0a, a0b, a0c, kS, a0d, a0e, CX, aeB, aeC, aeD, aeE, aeF, a0f, a0g, kT, s2 int32
	var aeG, a0h, a0i, a0j, a0k, kU, CY, a0l, a0m, CZ, aeH, aeI, aeJ, aeK, a0n, a0o int32
	var ic, a0p, aeL, a0q, aeM, a0r, a0s, id, aeN, aeO, s3, aeP, a0t, a0u, a0v, a0w int32
	var kV, C0, a0x, a0y, C1, aeQ, aeR, aeS, aeT, a0z, a0A, ie, a0B, aeU, a0C, aeV int32
	var a0D, a0E, ig, aeW, aeX, s4, aeY, a0F, a0G, a0H, a0I, kW, C2, a0J, a0K, C3 int32
	var aeZ, ae0, ae1, ae2, a0L, a0M, ih, a0N, ae3, a0O, ae4, a0P, a0Q, ii, ae5, ae6 int32
	var s5, ae7, a0R, a0S, a0T, a0U, kX, C4, a0V, a0W, C5, ae8, ae9, afa, afb, a0X int32
	var a0Y, ij, a0Z, afc, a00, afd, a01, a02, ik, afe, aff, s6, afg, a03, a04, a05 int32
	var a06, kY, C6, a07, a08, C7, afh, afi, afj, afk, a09, a1a, il, a1b, afl, a1c int32
	var afm, a1d, a1e, im, afn, afo, s7, afp, a1f, a1g, a1h, a1i, kZ, C8, a1j, a1k int32
	var C9, afq, afr, afs, aft, a1l, a1m, in, a1n, afu, a1o, afv, a1p, a1q, io, afw int32
	var afx, s8, afy, a1r, a1s, a1t, a1u, k0, Da, a1v, a1w, Db, afz, afA, afB, afC int32
	var a1x, a1y, ip, a1z, afD, a1A, afE, a1B, a1C, iq, afF, afG, s9, afH, a1D, a1E int32
	var a1F, a1G, k1, Dc, a1H, a1I, Dd, afI, afJ, afK, afL, a1J, a1K, ir, a1L, afM int32
	var a1M, afN, a1N, a1O, is, afO, afP, ta, afQ, a1P, a1Q, a1R, a1S, k2, De, a1T int32
	var a1U, Df, afR, afS, afT, afU, a1V, a1W, k3, Dg, tb, a1X, a1Y, a1Z, a10, k4 int32
	var a11, a12, Dh, afV, afW, afX, afY, a13, a14, a15, afZ, a16, a17, af0, af1, af2 int32
	var x, tc, af3, a18, a19, a2a, a2b, k5, a2c, a2d, a2e, Di, af4, af5, td, af6 int32
	var a2f, a2g, a2h, a2i, k6, a2j, a2k, a2l, Dj, af7, af8, te, af9, a2m, a2n, a2o int32
	var a2p, k7, a2q, a2r, a2s, Dk, aga, agb, tf, agc, a2t, a2u, a2v, a2w, k8, a2x int32
	var a2y, a2z, Dl, agd, age, tg, agf, a2A, a2B, a2C, a2D, k9, a2E, a2F, a2G, Dm int32
	var agg, agh, th, agi, a2H, a2I, a2J, a2K, la, a2L, a2M, a2N, Dn, agj, agk, a2O int32
	var a2P, it, a2Q, agl, a2R, agm, a2S, a2T, d7, Do, agn, ago, a2U, agp, a2V, agq int32
	var a2W, a2X, iu, agr, ags, ti, agt, a2Y, a2Z, a20, a21, lb, Dp, a22, a23, Dq int32
	var agu, agv, agw, agx, a24, a25, iv, a26, agy, a27, agz, a28, a29, d8, agA, agB int32
	var a3a, agC, a3b, agD, a3c, a3d, iw, Dr, agE, agF, Ds, tj, a3e, a3f, a3g, a3h int32
	var lc, agG, agH, a3i, a3j, Dt, agI, agJ, agK, agL, a3k, a3l, ix, a3m, agM, a3n int32
	var agN, a3o, a3p, d9, Du, agO, agP, a3q, agQ, a3r, agR, a3s, a3t, iy, agS, agT int32
	var tk, agU, a3u, a3v, a3w, a3x, ld, Dv, a3y, a3z, Dw, agV, agW, agX, agY, a3A int32
	var a3B, iz, a3C, agZ, a3D, ag0, a3E, a3F, iA, ag1, ag2, tl, ag3, a3G, a3H, a3I int32
	var a3J, le, Dx, a3K, a3L, Dy, ag4, ag5, ag6, ag7, a3M, a3N, iB, a3O, ag8, a3P int32
	var ag9, a3Q, a3R, ea, aha, ahb, a3S, ahc, a3T, ahd, a3U, a3V, iC, Dz, ahe, ahf int32
	var DA, tm, a3W, a3X, a3Y, a3Z, lf, a30, a31, DB, ahg, ahh, ahi, ahj, a32, a33 int32
	var iD, a34, ahk, a35, ahl, a36, a37, eb, DC, ahm, ahn, a38, aho, a39, ahp, a4a int32
	var a4b, iE, ahq, ahr, tn, ahs, a4c, a4d, a4e, a4f, lg, DD, a4g, a4h, DE, aht int32
	var ahu, ahv, ahw, a4i, a4j, iF, a4k, ahx, a4l, ahy, a4m, a4n, iG, ahz, ahA, to int32
	var ahB, a4o, a4p, a4q, a4r, lh, DF, a4s, a4t, DG, ahC, ahD, ahE, ahF, a4u, a4v int32
	var iH, a4w, ahG, a4x, ahH, a4y, a4z, iI, ahI, ahJ, tp, ahK, a4A, a4B, a4C, a4D int32
	var li, DH, a4E, a4F, DI, ahL, ahM, ahN, ahO, a4G, a4H, iJ, a4I, ahP, a4J, ahQ int32
	var a4K, a4L, iK, ahR, ahS, tq, ahT, a4M, a4N, a4O, a4P, lj, DJ, a4Q, a4R, DK int32
	var ahU, ahV, ahW, ahX, a4S, a4T, iL, a4U, ahY, a4V, ahZ, a4W, a4X, iM, ah0, ah1 int32
	var tr, ah2, a4Y, a4Z, a40, a41, lk, DL, a42, a43, DM, ah3, ah4, ah5, ah6, a44 int32
	var a45, iN, a46, ah7, a47, ah8, a48, a49, iO, ah9, aia, ts, aib, a5a, a5b, a5c int32
	var a5d, ll, DN, a5e, a5f, DO, aic, aid, aie, aif, a5g, a5h, iP, a5i, aig, a5j int32
	var aih, a5k, a5l, iQ, aii, aij, tt, aik, a5m, a5n, a5o, a5p, lm, DP, a5q, a5r int32
	var DQ, ail, aim, ain, aio, a5s, a5t, iR, a5u, aip, a5v, aiq, a5w, a5x, iS, air int32
	var ais, tu, ait, a5y, a5z, a5A, a5B, ln, DR, a5C, a5D, DS, aiu, aiv, aiw, aix int32
	var a5E, a5F, iT, a5G, aiy, a5H, aiz, a5I, a5J, iU, aiA, aiB, tv, aiC, a5K, a5L int32
	var a5M, a5N, lo, DT, a5O, a5P, DU, aiD, aiE, aiF, aiG, a5Q, a5R, iV, a5S, aiH int32
	var a5T, aiI, a5U, a5V, iW, aiJ, aiK, tw, aiL, a5W, a5X, a5Y, a5Z, lp, DV, a50 int32
	var a51, DW, aiM, aiN, aiO, aiP, a52, a53, iX, a54, aiQ, a55, aiR, a56, a57, iY int32
	var aiS, aiT, tx, aiU, a58, a59, a6a, a6b, lq, DX, a6c, a6d, DY, aiV, aiW, aiX int32
	var aiY, a6e, a6f, iZ, a6g, aiZ, a6h, ai0, a6i, a6j, ec, ai1, ai2, a6k, ai3, a6l int32
	var ai4, a6m, a6n, i0, DZ, ai5, ai6, D0, ty, a6o, a6p, a6q, a6r, lr, ai7, ai8 int32
	var a6s, a6t, D1, ai9, aja, ajb, ajc, a6u, a6v, i1, a6w, ajd, a6x, aje, a6y, a6z int32
	var ed, D2, ajf, ajg, a6A, ajh, a6B, aji, a6C, a6D, i2, ajj, ajk, tz, ajl, a6E int32
	var a6F, a6G, a6H, ls, D3, a6I, a6J, D4, ajm, ajn, ajo, ajp, a6K, a6L, i3, a6M int32
	var ajq, a6N, ajr, a6O, a6P, ee, ajs, ajt, a6Q, aju, a6R, ajv, a6S, a6T, i4, D5 int32
	var ajw, ajx, D6, tA, a6U, a6V, a6W, a6X, lt, a6Y, a6Z, D7, ajy, ajz, ajA, ajB int32
	var a60, a61, i5, a62, ajC, a63, ajD, a64, a65, i6, D8, ajE, ajF, D9, tB, a66 int32
	var a67, a68, a69, lu, a7a, a7b, Ea, ajG, ajH, ajI, ajJ, a7c, a7d, i7, a7e, ajK int32
	var a7f, ajL, a7g, a7h, ef, Eb, ajM, ajN, a7i, ajO, a7j, ajP, a7k, a7l, eg, ajQ int32
	var ajR, a7m, a7n, qu, a7o, a7p, tC, tD, qv, ajS, ajT, ajU, ajV, a7q, Ec, ajW int32
	var ajX, ajY, ajZ, a7r, a7s, a7t, aj0, a7u, a7v, aj1, aj2, aj3, a7w, a7x, i8, a7y int32
	var aj4, a7z, aj5, a7A, a7B, lv, aj6, aj7, aj8, a7C, a7D, a7E, aj9, aka, akb, tE int32
	var akc, a7F, a7G, a7H, a7I, eh, a7J, a7K, a7L, akd, a7M, a7N, ake, lw, a7O, a7P int32
	var qw, akf, a7Q, Ed, akg, akh, aki, akj, akk, akl, tF, akm, a7R, a7S, a7T, a7U int32
	var ei, a7V, a7W, a7X, akn, a7Y, a7Z, ako, lx, a70, a71, qx, tG, a72, Ee, akp int32
	var akq, akr, aks, akt, aku, i9, akv, a73, a74, a75, tH, a76, akw, a77, a78, a79 int32
	var ej, a8a, a8b, tI, ly, akx, aky, a8c, a8d, a8e, akz, a8f, a8g, akA, akB, akC int32
	var akD, ja, akE, a8h, a8i, a8j, tJ, Ef, a8k, a8l, a8m, a8n, lz, a8o, tK, a8p int32
	var a8q, lA, akF, akG, a8r, a8s, a8t, akH, a8u, a8v, akI, akJ, akK, akL, jb, akM int32
	var a8w, a8x, a8y, tL, Eg, a8z, a8A, a8B, a8C, lB, a8D, tM, a8E, a8F, lC, akN int32
	var akO, a8G, a8H, a8I, akP, a8J, a8K, akQ, akR, akS, akT, jc, akU, a8L, a8M, a8N int32
	var tN, Eh, a8O, a8P, a8Q, a8R, lD, a8S, tO, a8T, a8U, lE, akV, akW, a8V, a8W int32
	var a8X, akX, a8Y, a8Z, akY, akZ, ak0, ak1, ek, ak2, a80, a81, a82, ak3, a83, a84 int32
	var a85, tP, Ei, a86, a87, a88, a89, el, a9a, tQ, a9b, a9c, a9d, ak4, a9e, a9f int32
	var ak5, ak6, ak7, cg, ak8, a9g, a9h, a9i, ak9, a9j, a9k, a9l, ala, a9m, a9n, a9o int32
	var tR, alb, a9p, a9q, a9r, a9s, em, a9t, tS, a9u, a9v, a9w, alc, a9x, a9y, ald int32
	var ale, alf, alg, c6, alh, a9z, a9A, a9B, ali, a9C, a9D, a9E, alj, a9F, a9G, a9H int32
	var tT, Ej, a9I, a9J, a9K, a9L, en, a9M, tU, a9N, a9O, a9P, alk, a9Q, a9R, all int32
	var alm, aln, ch, alo, a9S, a9T, a9U, alp, a9V, a9W, a9X, alq, a9Y, a9Z, a90, tV int32
	var alr, a91, a92, a93, a94, eo, a95, tW, a96, a97, a98, als, a99, baa, alt, alu int32
	var alv, alw, ep, alx, bab, bac, bad, aly, bae, baf, bag, tX, Ek, bah, bai, baj int32
	var bak, eq, bal, tY, bam, ban, bao, alz, bap, baq, alA, alB, alC, c7, alD, bar int32
	var bas, bat, alE, bau, bav, baw, tZ, alF, bax, bay, baz, baA, er, baB, t0, baC int32
	var baD, baE, alG, baF, baG, alH, alI, alJ, alK, es, alL, baH, baI, baJ, alM, baK int32
	var baL, baM, t1, El, baN, baO, baP, baQ, et, baR, t2, baS, baT, baU, alN, baV int32
	var baW, alO, alP, alQ, c8, alR, baX, baY, baZ, alS, ba0, ba1, ba2, t3, alT, ba3 int32
	var ba4, ba5, ba6, eu, ba7, t4, ba8, ba9, bba, alU, bbb, bbc, alV, alW, alX, alY int32
	var ev, alZ, bbd, bbe, bbf, al0, bbg, bbh, bbi, t5, Em, bbj, bbk, bbl, bbm, ew int32
	var bbn, t6, bbo, bbp, bbq, al1, bbr, bbs, al2, al3, al4, ci, al5, bbt, bbu, bbv int32
	var al6, bbw, bbx, bby, al7, bbz, bbA, bbB, t7, al8, bbC, bbD, bbE, bbF, ex, bbG int32
	var t8, bbH, bbI, bbJ, al9, bbK, bbL, ama, amb, amc, amd, ey, ame, bbM, bbN, bbO int32
	var amf, bbP, bbQ, bbR, t9, En, bbS, bbT, bbU, bbV, ez, bbW, ua, bbX, bbY, bbZ int32
	var amg, bb0, bb1, amh, ami, amj, bR, amk, bb2, bb3, bb4, aml, bb5, bb6, bb7, amm int32
	var bb8, bb9, bca, amn, bcb, bcc, bcd, ub, amo, bce, bcf, bcg, bch, eA, bci, uc int32
	var bcj, bck, bcl, amp, bcm, bcn, amq, amr, ams, amt, eB, amu, bco, bcp, bcq, amv int32
	var bcr, bcs, bct, ud, Eo, bcu, bcv, bcw, bcx, eC, bcy, ue, bcz, bcA, bcB, amw int32
	var bcC, bcD, amx, amy, amz, c9, amA, bcE, bcF, bcG, amB, bcH, bcI, bcJ, uf, amC int32
	var bcK, bcL, bcM, bcN, eD, bcO, ug, bcP, bcQ, bcR, amD, bcS, bcT, amE, amF, amG int32
	var amH, da, amI, bcU, bcV, bcW, amJ, bcX, bcY, bcZ, amK, bc0, bc1, bc2, uh, Ep int32
	var bc3, bc4, bc5, bc6, eE, bc7, ui, bc8, bc9, bda, amL, bdb, bdc, amM, amN, amO int32
	var db, amP, bdd, bde, bdf, amQ, bdg, bdh, bdi, uj, amR, bdj, bdk, bdl, bdm, eF int32
	var bdn, uk, bdo, bdp, bdq, amS, bdr, bds, amT, amU, amV, amW, dc, amX, bdt, bdu int32
	var bdv, amY, bdw, bdx, bdy, amZ, bdz, bdA, bdB, ul, Eq, bdC, bdD, bdE, bdF, eG int32
	var bdG, um, bdH, bdI, bdJ, am0, bdK, bdL, am1, am2, am3, dd, am4, bdM, bdN, bdO int32
	var am5, bdP, bdQ, bdR, un, am6, bdS, bdT, bdU, bdV, eH, bdW, uo, bdX, bdY, bdZ int32
	var am7, bd0, bd1, am8, am9, ana, anb, eI, anc, bd2, bd3, bd4, and, bd5, bd6, bd7 int32
	var up, Er, bd8, bd9, bea, beb, eJ, bec, uq, bed, bee, bef, ane, beg, beh, anf int32
	var ang, anh, de, ani, bei, bej, bek, anj, bel, bem, ben, ur, ank, beo, bep, beq int32
	var ber, eK, bes, us, bet, beu, bev, anl, bew, bex, anm, ann, ano, anp, df, anq int32
	var bey, bez, beA, anr, beB, beC, beD, ans, beE, beF, beG, ut, Es, beH, beI, beJ int32
	var beK, eL, beL, uu, beM, beN, beO, ant, beP, beQ, anu, anv, anw, dg, anx, beR int32
	var beS, beT, anz, beU, beV, beW, uv, anA, beX, beY, beZ, be0, eM, be1, uw, be2 int32
	var be3, be4, anB, be5, be6, anC, anD, anE, anF, be7, be8, lF, dh, y4, anG, be9 int32
	var bfa, bfb, anH, bfc, bfd, bfe, anI, bff, bfg, bfh, ux, Et, bfi, bfj, bfk, bfl int32
	var lG, bfm, uy, lH, anJ, anK, anL, anM, bfn, bfo, bfp, anN, bfq, bfr, anO, anP int32
	var anQ, anR, bfs, bft, qy, eN, anS, anT, bfu, bfv, bfw, anU, bfx, bfy, bfz, uz int32
	var Eu, bfA, bfB, bfC, bfD, lI, bfE, uA, lJ, anV, anW, anX, anY, bfF, bfG, bfH int32
	var anZ, bfI, bfJ, an0, an1, an2, an3, di, an4, bfK, bfL, bfM, an5, bfN, bfO, bfP int32
	var an6, bfQ, bfR, bfS, uB, Ev, bfT, bfU, bfV, bfW, dj, bfX, bfY, Ew, an7, uC int32
	var bfZ, bf0, bf1, an8, bf2, bf3, an9, y5, aoa, aob, dk, aoc, bf4, bf5, bf6, aod int32
	var bf7, bf8, bf9, uD, aoe, bga, bgb, bgc, bgd, eO, y6, bge, uE, bgf, bgg, bgh int32
	var aof, bgi, bgj, aog, aoh, aoi, aoj, eP, aok, bgk, bgl, bgm, aol, bgn, bgo, bgp int32
	var uF, Ex, bgq, bgr, bgs, bgt, eQ, bgu, uG, bgv, bgw, bgx, aom, bgy, bgz, aon int32
	var y7, aoo, aop, bS, aoq, bgA, bgB, bgC, aor, bgD, bgE, bgF, aos, bgG, bgH, bgI int32
	var uH, aot, bgJ, bgK, bgL, bgM, bC, y8, bgN, bgO, bgP, aou, aov, bgQ, bgR, aow int32
	var bgS, bgT, uI, bgU, bgV, bgW, aox, bgX, bgY, aoy, aoz, aoA, dl, aoB, bgZ, bg0 int32
	var bg1, aoC, bg2, bg3, bg4, aoD, bg5, bg6, bg7, uJ, Ey, bg8, bg9, bha, bhb, eR int32
	var bhc, uK, bhd, bhe, bhf, aoE, bhg, bhh, aoF, y9, aoG, aoH, cj, aoI, bhi, bhj int32
	var bhk, aoJ, bhl, bhm, bhn, aoK, bho, bhp, bhq, uL, aoL, bhr, bhs, bht, bhu, eS int32
	var za, bhv, uM, bhw, bhx, bhy, aoM, bhz, bhA, aoN, aoO, aoP, aoQ, dm, bhB, bhC int32
	var bhD, bhE, bD, aoR, bhF, bhG, bhH, aoS, bhI, bhJ, bhK, aoT, bhL, bhM, bhN, aoU int32
	var bhO, bhP, bhQ, aoV, bhR, bhS, bhT, uN, Ez, bhU, bhV, bhW, bhX, dn, bhY, aoW int32
	var aoX, aoY, aoZ, ao0, ao1, bhZ, bh0, bh1, ao2, bh2, bh3, ao3, lK, ao4, ao5, ck int32
	var ao6, bh4, bh5, bh6, ao7, bh7, bh8, bh9, ao8, bia, bib, bic, ao9, bid, bie, bif int32
	var uO, EA, big, bih, bii, bij, eT, bik, uP, bil, bim, bin, apa, bio, bip, apb int32
	var zb, apc, apd, bT, ape, biq, bir, bis, apf, bit, biu, biv, apg, biw, bix, biy int32
	var aph, biz, biA, biB, uQ, api, biC, biD, biE, biF, eU, zc, biG, uR, biH, biI int32
	var biJ, apj, biK, biL, apk, lL, apl, apm, cl, apn, biM, biN, biO, apo, biP, biQ int32
	var biR, app, biS, biT, biU, apq, biV, biW, biX, uS, EB, biY, biZ, bi0, bi1, eV int32
	var bi2, uT, bi3, bi4, bi5, apr, bi6, bi7, aps, zd, apt, apu, do, apv, bi8, bi9 int32
	var bja, apw, bjb, bjc, bjd, uU, apx, bje, bjf, bjg, bjh, eW, ze, bji, uV, bjj int32
	var bjk, bjl, apy, bjm, bjn, apz, lM, apA, apB, eX, apC, bjo, bjp, bjq, apD, bjr int32
	var bjs, bjt, uW, EC, bju, bjv, bjw, bjx, eY, bjy, uX, bjz, bjA, bjB, apE, bjC int32
	var bjD, apF, zf, apG, apH, dp, apI, bjE, bjF, bjG, apJ, bjH, bjI, bjJ, uY, apK int32
	var bjK, bjL, bjM, bjN, eZ, zg, bjO, uZ, bjP, bjQ, bjR, apL, bjS, bjT, apM, lN int32
	var apN, apO, e0, apP, bjU, bjV, bjW, apQ, bjX, bjY, bjZ, u0, ED, bj0, bj1, bj2 int32
	var bj3, e1, bj4, u1, bj5, bj6, bj7, apR, bj8, bj9, apS, zh, apT, apU, cm, apV int32
	var bka, bkb, bkc, apW, bkd, bke, bkf, apX, bkg, bkh, bki, u2, apY, bkj, bkk, bkl int32
	var bkm, e2, zi, bkn, u3, bko, bkp, bkq, apZ, bkr, bks, ap0, lO, ap1, ap2, dq int32
	var ap3, bkt, bku, bkv, ap4, bkw, bkx, bky, ap5, bkz, bkA, bkB, u4, EE, bkC, bkD int32
	var bkE, bkF, e3, bkG, u5, bkH, bkI, bkJ, ap6, bkK, bkL, ap7, zj, ap8, ap9, bq int32
	var aqa, bkM, bkN, bkO, aqb, bkP, bkQ, bkR, aqc, bkS, bkT, bkU, aqd, bkV, bkW, bkX int32
	var u6, aqe, bkY, bkZ, bk0, bk1, bt, zk, bk2, bk3, bk4, aqf, EF, bk5, bk6, jd int32
	var qz, bk7, aqg, bk8, aqh, bk9, bla, EG, EH, aqi, aqj, blb, blc, u7, bld, ble int32
	var blf, aqk, blg, blh, aql, zl, aqm, aqn, bu, aqo, bli, blj, blk, aqp, bll, blm int32
	var bln, aqq, blo, blp, blq, aqr, blr, bls, blt, aqs, blu, blv, blw, aqt, blx, bly int32
	var blz, u8, EI, blA, blB, blC, blD, bv, blE, blF, blG, aqu, EJ, blH, blI, je int32
	var EK, blJ, aqv, blK, aqw, blL, blM, EL, aqx, aqy, aqz, blN, blO, u9, blP, blQ int32
	var blR, aqA, blS, blT, aqB, zm, aqC, aqD, a5, aqE, blU, blV, blW, aqF, blX, blY int32
	var blZ, aqG, bl0, bl1, bl2, aqH, bl3, bl4, bl5, aqI, bl6, bl7, bl8, aqJ, bl9, bma int32
	var bmb, va, aqK, bmc, bmd, bme, bmf, bw, zn, bmg, bmh, bmi, aqL, EM, bmj, bmk int32
	var jf, qA, bml, aqM, bmm, aqN, bmn, bmo, EN, EO, aqO, aqP, bmp, bmq, vb, bmr int32
	var bms, bmt, aqQ, bmu, bmv, aqR, zo, aqS, aqT, e4, aqU, bmw, bmx, bmy, aqV, bmz int32
	var bmA, bmB, vc, EP, bmC, bmD, bmE, bmF, e5, bmG, vd, bmH, bmI, bmJ, aqW, bmK int32
	var bmL, aqX, zp, aqY, aqZ, jg, aq0, bmM, bmN, bmO, ve, EQ, bmP, bmQ, bmR, bmS int32
	var e6, bmT, vf, bmU, bmV, bmW, aq1, bmX, bmY, aq2, lP, aq3, aq4, jh, aq5, bmZ int32
	var bm0, bm1, vg, ER, bm2, bm3, bm4, bm5, e7, bm6, vh, bm7, bm8, bm9, aq6, bna int32
	var bnb, aq7, zq, aq8, aq9, e8, ara, bnc, bnd, bne, arb, bnf, bng, bnh, vi, ES int32
	var bni, bnj, bnk, bnl, e9, bnm, vj, bnn, bno, bnp, arc, bnq, bnr, ard, lQ, are int32
	var arf, fa, arg, bns, bnt, bnu, arh, bnv, bnw, bnx, vk, ET, bny, bnz, bnA, bnB int32
	var fb, bnC, vl, bnD, bnE, bnF, ari, bnG, bnH, arj, zr, ark, arl, fc, arm, bnI int32
	var bnJ, bnK, arn, bnL, bnM, bnN, vm, EU, bnO, bnP, bnQ, bnR, fd, bnS, vn, bnT int32
	var bnU, bnV, aro, bnW, bnX, arp, lR, arq, arr, fe, ars, bnY, bnZ, bn0, art, bn1 int32
	var bn2, bn3, vo, EV, bn4, bn5, bn6, bn7, ff, bn8, vp, bn9, boa, bob, aru, boc int32
	var bod, arv, zs, arw, arx, fg, ary, boe, bof, bog, arz, boh, boi, boj, vq, EW int32
	var bok, bol, bom, bon, fh, boo, vr, bop, boq, bor, arA, bos, bot, arB, lS, arC int32
	var arD, ji, arE, bou, bov, bow, vs, EX, box, boy, boz, boA, fi, boB, vt, boC int32
	var boD, boE, arF, boF, boG, arG, zt, arH, arI, dr, arJ, boH, boI, boJ, arK, boK int32
	var boL, boM, arL, boN, boO, boP, vu, EY, boQ, boR, boS, boT, fj, boU, vv, boV int32
	var boW, boX, arM, boY, boZ, arN, lT, arO, arP, fk, arQ, bo0, bo1, bo2, arR, bo3 int32
	var bo4, bo5, vw, EZ, bo6, bo7, bo8, bo9, fl, bpa, vx, bpb, bpc, bpd, arS, bpe int32
	var bpf, arT, zu, arU, arV, ds, arW, bpg, bph, bpi, arX, bpj, bpk, bpl, arY, bpm int32
	var bpn, bpo, vy, E0, bpp, bpq, bpr, bps, dt, bpt, bpu, E1, arZ, vz, bpv, bpw int32
	var bpx, ar0, bpy, bpz, ar1, lU, ar2, ar3, du, ar4, bpA, bpB, bpC, ar5, bpD, bpE int32
	var bpF, ar6, bpG, bpH, bpI, vA, E2, bpJ, bpK, bpL, bpM, dv, bpN, bpO, E3, ar7 int32
	var vB, bpP, bpQ, bpR, ar8, bpS, bpT, ar9, zv, asa, asb, fm, asc, bpU, bpV, bpW int32
	var asd, bpX, bpY, bpZ, vC, E4, bp0, bp1, bp2, bp3, fn, bp4, vD, bp5, bp6, bp7 int32
	var ase, bp8, bp9, asf, lV, asg, ash, dw, asi, bqa, bqb, bqc, asj, bqd, bqe, bqf int32
	var ask, bqg, bqh, bqi, vE, E5, bqj, bqk, bql, bqm, fo, bqn, vF, bqo, bqp, bqq int32
	var asl, bqr, bqs, asm, zw, asn, aso, fp, asp, bqt, bqu, bqv, asq, bqw, bqx, bqy int32
	var vG, E6, bqz, bqA, bqB, bqC, fq, bqD, vH, bqE, bqF, bqG, asr, bqH, bqI, ass int32
	var lW, ast, asu, bE, asv, bqJ, bqK, bqL, asw, bqM, bqN, bqO, asx, bqP, bqQ, bqR int32
	var asy, bqS, bqT, bqU, asz, bqV, bqW, bqX, vI, E7, bqY, bqZ, bq0, bq1, bx, bq2 int32
	var bq3, bq4, asA, E8, vJ, asB, bq5, bq6, bq7, bq8, E9, qB, bq9, bra, brb, vK int32
	var brc, brd, bre, asC, brf, brg, asD, zx, asE, asF, cn, asG, brh, bri, brj, asH int32
	var brk, brl, brm, asI, brn, bro, brp, asJ, brq, brr, brs, vL, Fa, brt, bru, brv int32
	var brw, dx, brx, bry, Fb, asK, vM, brz, brA, brB, asL, brC, brD, asM, lX, asN int32
	var asO, dy, asP, brE, brF, brG, asQ, brH, brI, brJ, asR, brK, brL, brM, vN, Fc int32
	var brN, brO, brP, brQ, fr, brR, vO, brS, brT, brU, asS, brV, brW, asT, zy, asU int32
	var asV, fs, asW, brX, brY, brZ, asX, br0, br1, br2, vP, Fd, br3, br4, br5, br6 int32
	var ft, br7, vQ, br8, br9, bsa, asY, bsb, bsc, asZ, lY, as0, as1, bU, as2, bsd int32
	var bse, bsf, as3, bsg, bsh, bsi, as4, bsj, bsk, bsl, as5, bsm, bsn, bso, as6, bsp int32
	var bsq, bsr, vR, Fe, bss, bst, bsu, bsv, dz, bsw, bsx, Ff, as7, vS, bsy, bsz int32
	var bsA, as8, bsB, bsC, as9, zz, ata, atb, dA, atc, bsD, bsE, bsF, atd, bsG, bsH int32
	var bsI, ate, bsJ, bsK, bsL, vT, Fg, bsM, bsN, bsO, bsP, fu, bsQ, vU, bsR, bsS int32
	var bsT, atf, bsU, bsV, atg, lZ, ath, ati, co, atj, bsW, bsX, bsY, atk, bsZ, bs0 int32
	var bs1, atl, bs2, bs3, bs4, vV, Fh, bs5, bs6, bs7, bs8, fv, bs9, vW, bta, btb int32
	var btc, atm, btd, bte, atn, zA, ato, atp, atq, btf, btg, bth, jj, bti, atr, ats int32
	var att, btj, btk, btl, Fi, atu, atv, atw, atx, as, vX, aty, btm, btn, bto, btp int32
	var l1, btq, btr, bts, btt, Fj, atz, atA, Fk, vY, btu, btv, btw, btx, l2, bty int32
	var btz, btA, btB, Fl, atB, atC, Fm, vZ, btC, btD, btE, btF, l3, btG, btH, btI int32
	var btJ, Fn, atD, atE, Fo, v0, btK, btL, btM, btN, l4, btO, btP, btQ, btR, Fp int32
	var atF, atG, Fq, v1, btS, btT, btU, btV, l5, btW, btX, btY, btZ, Fr, atH, atI int32
	var Fs, v2, bt0, bt1, bt2, bt3, l6, bt4, bt5, bt6, bt7, Ft, atJ, atK, Fu, v3 int32
	var bt8, bt9, bua, bub, l7, buc, bud, bue, buf, Fv, atL, atM, Fw, v4, bug, buh int32
	var bui, buj, l8, buk, bul, bum, bun, Fx, atN, atO, atP, atQ, buo, bup, buq, atR int32
	var atS, cp, atT, bur, bus, but, atU, buu, buv, buw, atV, bux, buy, buz, v5, atW int32
	var buA, buB, buC, buD, jk, qC, buE, v6, atX, buF, buG, buH, Fy, atY, atZ, fw int32
	var at0, buI, buJ, buK, at1, buL, buM, buN, v7, Fz, buO, buP, buQ, buR, jl, buS int32
	var v8, at2, at3, buT, buU, buV, at4, at5, dB, at6, buW, buX, buY, at7, buZ, bu0 int32
	var bu1, v9, at8, bu2, bu3, bu4, bu5, jm, qD, bu6, wa, at9, bu7, bu8, bu9, FA int32
	var aua, aub, cq, auc, bva, bvb, bvc, aud, bvd, bve, bvf, aue, bvg, bvh, bvi, auf int32
	var bvj, bvk, bvl, wb, FB, bvm, bvn, bvo, bvp, jn, bvq, wc, aug, auh, bvr, bvs int32
	var bvt, aui, auj, cr, auk, bvu, bvv, bvw, aul, bvx, bvy, bvz, aum, bvA, bvB, bvC int32
	var wd, aun, bvD, bvE, bvF, bvG, jo, qE, bvH, we, auo, bvI, bvJ, bvK, FC, aup int32
	var auq, fx, aur, bvL, bvM, bvN, aus, bvO, bvP, bvQ, wf, FD, bvR, bvS, bvT, bvU int32
	var jp, bvV, wg, aut, auu, bvW, bvX, bvY, auv, auw, cs, aux, bvZ, bv0, bv1, auy int32
	var bv2, bv3, bv4, auz, bv5, bv6, bv7, wh, auA, bv8, bv9, bwa, bwb, jq, qF, bwc int32
	var wi, auB, bwd, bwe, bwf, FE, auC, auD, fy, auE, bwg, bwh, bwi, auF, bwj, bwk int32
	var bwl, wj, FF, bwm, bwn, bwo, bwp, jr, bwq, wk, auG, auH, bwr, bws, bwt, auI int32
	var auJ, zB, bwu, auK, bwv, bww, aj, fz, auL, bwx, bwy, bwz, auM, bwA, bwB, bwC int32
	var bwD, bwE, bwF, auN, bwG, bwH, auO, auP, auQ, js, auR, bwI, bwJ, bwK, wl, FG int32
	var bwL, bwM, bwN, bwO, fA, bwP, wm, bwQ, bwR, bwS, auS, bwT, bwU, auT, wn, auU int32
	var auV, bwV, bwW, l9, fB, jt, auW, bwX, bwY, bwZ, auX, bw0, bw1, bw2, wo, FH int32
	var bw3, bw4, bw5, bw6, ma, bw7, wp, mb, auY, auZ, au0, au1, bw8, bw9, bxa, au2 int32
	var bxb, bxc, au3, wq, au4, au5, fC, au6, bxd, bxe, bxf, au7, bxg, bxh, bxi, wr int32
	var FI, bxj, bxk, bxl, bxm, fD, bxn, ws, bxo, bxp, bxq, au8, bxr, bxs, au9, ava int32
	var mc, avb, avc, fE, avd, bxt, bxu, bxv, ave, bxw, bxx, bxy, wt, FJ, bxz, bxA int32
	var bxB, bxC, fF, bxD, wu, bxE, bxF, bxG, avf, bxH, bxI, avg, avh, avi, fG, avj int32
	var bxJ, bxK, bxL, avk, bxM, bxN, bxO, wv, FK, bxP, bxQ, bxR, bxS, fH, bxT, ww int32
	var bxU, bxV, bxW, avl, bxX, bxY, avm, avn, md, avo, avp, fI, avq, bxZ, bx0, bx1 int32
	var avr, bx2, bx3, bx4, wx, FL, bx5, bx6, bx7, bx8, fJ, bx9, wy, bya, byb, byc int32
	var avs, byd, bye, avt, avu, avv, ct, avw, byf, byg, byh, avx, byi, byj, byk, avy int32
	var byl, bym, byn, avz, byo, byp, byq, wz, FM, byr, bys, byt, byu, fK, byv, wA int32
	var byw, byx, byy, avA, byz, byA, avB, avC, me, avD, avE, avF, byB, byC, byD, mf int32
	var byE, avG, avH, byF, byG, byH, mg, avI, avJ, avK, avL, avM, FN, byI, avN, byJ int32
	var av, byK, byL, avO, avP, avQ, byM, byN, avR, FO, ju, avS, byO, byP, byQ, wB int32
	var FP, byR, byS, byT, byU, fL, byV, wC, byW, byX, byY, avT, byZ, by0, avU, avV int32
	var avW, by1, by2, mh, fM, avX, by3, by4, by5, avY, by6, by7, by8, wD, FQ, by9 int32
	var bza, bzb, bzc, mi, bzd, wE, mj, avZ, av0, av1, av2, bze, bzf, bzg, av3, bzh int32
	var bzi, av4, wF, av5, av6, jv, av7, bzj, bzk, bzl, wG, FR, bzm, bzn, bzo, bzp int32
	var fN, bzq, wH, bzr, bzs, bzt, av8, bzu, bzv, av9, awa, awb, awc, awd, bzw, bzx int32
	var bzy, mk, bzz, awe, awf, bzA, bzB, bzC, awg, awh, awi, awj, awk, FS, bzD, awl int32
	var bzE, at, bzF, bzG, awm, awn, awo, bzH, bzI, awp, FT, jw, awq, bzJ, bzK, bzL int32
	var wI, FU, bzM, bzN, bzO, bzP, fO, bzQ, wJ, bzR, bzS, bzT, awr, bzU, bzV, aws int32
	var awt, awu, bzW, bzX, ml, fP, wK, awv, bzY, bzZ, bz0, aww, bz1, bz2, bz3, wL int32
	var FV, bz4, bz5, bz6, bz7, mm, bz8, wM, mn, awx, awy, awz, awA, bz9, bAa, bAb int32
	var awB, bAc, bAd, awC, wN, awD, awE, jx, awF, bAe, bAf, bAg, wO, FW, bAh, bAi int32
	var bAj, bAk, fQ, bAl, wP, bAm, bAn, bAo, awG, bAp, bAq, awH, wQ, awI, awJ, awK int32
	var bAr, bAs, bAt, mo, bAu, awL, bAv, bAw, bAx, wR, awM, awN, awO, awP, qG, awQ int32
	var awR, bAy, bAz, bAA, awS, awT, wS, mp, zC, awU, FX, FY, FZ, awV, wT, F0 int32
	var awW, awX, awY, awZ, aw0, aw1, aw2, aw3, jy, aw4, wU, jz, wV, jA, wW, mq int32
	var F1, F2, F3, qH, F4, qI, F5, qJ, F6, qK, F7, F8, F9, mr, ms, zD int32
	var mt, zE, mu, zF, zG, aw5, aw6, aw7, aw8, Ga, zH, mv, zI, mw, zJ, mx int32
	var zK, my, zL, mz, zM, mA, zN, mB, zO, mC, aw9, axa, axb, axc, Gb, zP int32
	var axd, axe, axf, Gc, zQ, axg, axh, axi, axj, Gd, axk, axl, axm, axn, Ge, zR int32
	var mD, zS, mE, zT, mF, zU, mG, zV, mH, zW, zX, zY, zZ, z0, axo, axp int32
	var axq, axr, qL, mI, z1, aU, aV, aW, z2, a6, a7, axs, Gf, Gg, Gh, axt int32
	var Gi, bn, bo, bp, Gj, Gk, Gl, Gm, Gn, Go, axu, axv, axw, axx, axy, axz int32
	var axA, axB, axC, axD, axE, mJ, mK, mL, au, aH, aI, aJ, aK, axF, axG, axH int32
	var axI, axJ, Gp, wX, qM, wY, wZ, axK, axL, axM, axN, axO, axP, qN, qO, z3 int32
	var z4, aA, axQ, axR, Gq, Gr, Gs, Gt, Gu, Gv, Gw, axS, axT, axU, axV, Gx int32
	var axW, axX, axY, Gy, a8, a9, ba, Gz, GA, GB, GC, axZ, ax0, ax1, ax2, GD int32
	var ax3, ax4, ax5, ax6, ax7, ax8, ax9, aya, ayb, ayc, ayd, aye, ayf, ayg, ayh, ayi int32
	var ayj, ayk, ayl, ap, aq, GE, GF, GG, GH, GI, mM, mN, w0, w1, w2, w3 int32
	var aym, ayn, ayo, ayp, ayq, ayr, z5, ays, ayt, ayu, ayv, GJ, GK, ayw, ayx, ayy int32
	var ayz, qP, ayA, qQ, ayB, qR, mO, mP, mQ, mR, mS, aZ, a0, a1, ayC, u int32
	var v, w, ayD, ak, al, am, an, ao, bb, bc, bd, be, bf, bg, ayE, ayF int32
	var ayG, ayH, ayI, ayJ, ayK, ayL, ayM, ayN, w4, ayO, ayP, w5, ayQ, ayR, GL, ayS int32
	var ayT, ayU, ayV, ayW, z6, z7, z8, z9, ayX, ayY, ayZ, ay0, ay1, ay2, ay3, GM int32
	var ay4, ay5, ay6, ay7, ay8, w6, Aa, Ab, Ac, GN, bF, bG, bH, bI, bJ, bK int32
	var ay9, aza, Ad, Ae, Af, azb, azc, azd, aze, qS, Ag, Ah, Ai, qT, GO, GP int32
	var GQ, GR, qU, azf, azg, azh, azi, azj, azk, azl, azm, GS, qV, qW, qX, GT int32
	var GU, GV, GW, qY, qZ, q0, q1, q2, azn, azo, azp, azq, azr, azs, w7, dC int32
	var dD, Aj, Ak, Al, GX, aw, ax, GY, ay, az, azt, aL, aM, aN, aO, w8 int32
	var Am, An, Ao, Ap, Aq, Ar, As, At, Au, q3, q4, q5, q6, GZ, azu, azv int32
	var azw, azx, azy, azz, azA, G4, jB, jC, w9, xa, xb, xc, q7, Av, Aw, Ax int32
	var Ay, Az, AA, AB, AC, AD, AE, azB, bV, bW, bX, q8, bY, bZ, b0, azC int32
	var azD, azE, azF, azG, azH, azI, azJ, azK, azL, azM, azN, azO, azP, azQ, G9, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, xd, xe, xf, xg, xh, xi, xj, xk int32
	var xl, xm, azR, z, A, y, B, C, D, E, F, G, H, I, J, K int32
	var L, azS, azT, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var azU, azV, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, rj, rk, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, azW, azX, xn, xo, xp, xq int32
	var xr, xs, xt, xu, xv, xw, xx, xy, xz, xA, xB, xC, xD, xE, xF, xG int32
	var xH, xI, azY, azZ, xJ, xK, xL, xM, xN, xO, xP, xQ, xR, xS, f, g int32
	var h, i, j, k, l, n, o, p, az0, az1, xT, xU, xV, xW, xX, xY int32
	var xZ, x0, mT, az2, az3, rl, rm, rn, ro, rp, rq, rr, rs, az4, az5, x1 int32
	var x2, x3, x4, x5, x6, x7, b1, b2, b3, b4, b5, b6, b7, az6, az7, x8 int32
	var x9, ya, yb, yc, yd, aB, aC, aD, aE, aF, aG, az8, az9, ye, yf, yg int32
	var yh, yi, mU, mV, mW, mX, mY, aAa, aAb, mZ, m0, m1, m2, aAc, aAd, aAe int32
	var bAB, bAC, bAD, Ha, Hb, aAf, aAg, s, r, t, bAE, aAh, bAF, bAG, Hc, aAi int32
	var AF, bAH, aAj, aAk, bAI, bAJ, bAK, bAL, fR, bAM, bAN, aAl, Hd, He int32
	var bAO, bAP, bAQ, bAR, bAS, bAT, bAU, bAV, bAW, bAX, bAY, bAZ, bA0, bA1, bA2, bA3 int64
	var bA4, bA5, bA6, bA7, bA8, bA9, bBa, bBb, bBc, bBd, bBe int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aAv, aNS, aN6, aPb, aPs, aPJ, aP0, aQe, aQH, aQ6, aRi, aRU, aVE, aVL, aVS, aVZ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aV6, aWn, aWt, aWK, aW0, aXg, aXs, aXI, aXY, aYe, aYu, aYG, aYS, aY4, aZz, aZH
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aZP, aZX, aZ5, a0d, a0l, a0x, a0J, a0V, a07, a1j, a1v, a1H, a1T, a11, a2c, a2j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a2q, a2x, a2E, a2L, a22, a3i, a3y, a3K, a30, a4g, a4s, a4E, a4Q, a42, a5e, a5q
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a5C, a5O, a50, a6c, a6s, a6I, a6Y, a7a, a7J, a7V, a8a, a8b, a8o, a8D, a8S, a9a
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a9t, a9M, a95, bal, baB, baR, ba7, bbn, bbG, bbW, bci, bcy, bcO, bc7, bdn, bdG
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bdW, bec, bes, beL, be1, bfm, bfE, bfX, bge, bgu, bgN, bhc, bhv, bhY, bik, biG
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bi2, bji, bjy, bjO, bj4, bkn, bkG, bk2, blE, bmg, bmG, bmT, bm6, bnm, bnC, bnS
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bn8, boo, boB, boU, bpa, bpt, bpN, bp4, bqn, bqD, bq2, bq9, brx, brR, br7, bsw
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bsQ, bs9, bti, btq, bty, btG, btO, btW, bt4, buc, buk, buE, buS, bu6, bvq, bvH
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bvV, bwc, bwq, bwP, bw7, bxn, bxD, bxT, bx9, byv, byE, byV, bzd, bzq, bzz, bzQ
	_, _, _ = bz8, bAl, bAu
	aAm = m.G0
	b = aAm - 256
	m.G0 = b
	aAn = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(aAn)+uint32(_consts[0])))
	if Hf == 0 {
		goto p6
	}
	if Hf != l0 {
		goto p7
	}
	Hd = 0
	He = b
dp:
	m.G0 = He + 256
	return Hd
p6:
	Hg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Hg {
		goto p8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Hg + 1
p8:
	Hh = m.G1
	*(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[0]))) = l0
	yj = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[1]))) = yj
	AG = 0
	if yj != 0 {
		goto p9
	}
	s = AG
	r = b
	t = 1
b:
	bAE = m.G1
	aAh = *(*int32)(unsafe.Add(a, uint32(bAE)+uint32(_consts[0])))
	if aAh == 0 {
		goto qa
	}
	bAF = m.G1
	bAG = *(*int32)(unsafe.Add(a, uint32(bAF)+uint32(_consts[1])))
	if s^1|base.B2i32(bAG == 0) != 0 {
		AF = aAh
		goto qb
	}
	Hc = m.G1
	Fn5700(m, Hc+82500, t, Hc+3818)
	a = m.M
	aAi = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[0])))
	if aAi == 0 {
		fR = r
		goto C
	}
	AF = aAi
qb:
	bAH = m.G1
	*(*int32)(unsafe.Add(a, uint32(bAH)+uint32(_consts[0]))) = 0
	aAj = *(*int32)(unsafe.Add(a, uint32(AF)))
	if 1073741823 < aAj {
		fR = r
		goto C
	}
	aAk = aAj + -1
	*(*int32)(unsafe.Add(a, uint32(AF))) = aAk
	if aAk != 0 {
		fR = r
		goto C
	}
	m.Env.X_Py_Dealloc(m, AF)
	a = m.M
	fR = r
C:
	bAM = m.G1
	bAN = *(*int32)(unsafe.Add(a, uint32(bAM)+uint32(_consts[0])))
	if bAN != 0 {
		goto qc
	}
	aAl = -1
qd:
	Hd = aAl
	He = fR
	goto dp
p7:
	aAo = m.G1
	aAp = m.G6
	aAq = *(*int32)(unsafe.Add(a, uint32(aAp)))
	m.Env.PyErr_SetString(m, aAq, aAo+124648)
	a = m.M
	Hd = -1
	He = b
	goto dp
p9:
	Hi = *(*int32)(unsafe.Add(a, uint32(yj)))
	if 1073741823 < Hi {
		goto qe
	}
	*(*int32)(unsafe.Add(a, uint32(yj))) = Hi + 1
qe:
	Hj = m.G1
	Hk = m.Env.PyImport_AddModuleRef(m, Hj+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[2]))) = Hk
	if Hk == 0 {
		s = AG
		r = b
		t = 1
		goto b
	}
	Hl = m.G1
	Hm = m.Env.PyImport_AddModuleRef(m, Hl+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[3]))) = Hm
	if Hm == 0 {
		s = AG
		r = b
		t = 1
		goto b
	}
	Hn = 0
	AH = m.G1
	aAr = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[0])))
	aAs = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[2])))
	aAt = m.Env.PyObject_SetAttrString(m, aAr, AH+95811, aAs)
	a = m.M
	if !(Hn <= aAt) {
		s = Hn
		r = b
		t = 1
		goto b
	}
	aAu = m.G7
	AI = *(*int32)(unsafe.Add(a, uint32(aAu)))
	if AI&-65536 == 51314688 {
		goto qf
	}
	Ho = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(AI) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(AI)>>(uint(Ho)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	AJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = AJ + 82505
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = AJ + 54375
	Hp = b + 48
	aAv = m.Env.PyOS_snprintf(m, Hp, int32(200), AJ+72655, b+Ho)
	a = m.M
	Hq = 1
	AK = 0
	aAw = m.Env.PyErr_WarnEx(m, AK, Hp, Hq)
	a = m.M
	if aAw < AK {
		s = AK
		r = b
		t = Hq
		goto b
	}
qf:
	Hr = 0
	aAx = m.G1
	Hs = m.Env.PyTuple_New(m, Hr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aAx)+uint32(_consts[4]))) = Hs
	if Hs == 0 {
		s = Hr
		r = b
		t = 1
		goto b
	}
	Ht = 0
	Hu = m.G1
	Hv = m.Env.PyBytes_FromStringAndSize(m, Hu+125320, Ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[5]))) = Hv
	if Hv == 0 {
		s = Ht
		r = b
		t = 1
		goto b
	}
	Hw = 0
	Hx = m.G1
	Hy = m.Env.PyUnicode_FromStringAndSize(m, Hx+125320, Hw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Hx)+uint32(_consts[6]))) = Hy
	if Hy == 0 {
		s = Hw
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
	Hz = 0
	HA = Hz
	AM = Hz
qg:
	aAy = m.G1
	aAz = int32(*(*uint8)(unsafe.Add(a, uint32(aAy+405472+AM))))
	m3 = HA
	yk = aAz | 65280
	jD = AM + 1
qh:
	if yk&1 == 0 {
		goto qi
	}
	aAA = m.G1
	aAB = int32(*(*uint8)(unsafe.Add(a, uint32(aAA+405472+jD))))
	*(*uint8)(unsafe.Add(a, uint32(rt+m3))) = uint8(aAB)
	HB = 1
	ym = m3 + HB
	yn = jD + HB
qj:
	if 41795 <= uint32(ym) {
		goto qk
	}
	if yk&512 == 0 {
		HA = ym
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
	aAF = m.G1
	aAG = int32(*(*uint16)(unsafe.Add(a, uint32(aAF+399840+yo))))
	HF = aAG & 511
	HG = 0
	yp = m.Env.PyUnicode_DecodeUTF8(m, rt+AS, HF, HG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yp
	if yp == HG {
		yq = yp
		goto dq
	}
	if uint32(AT) < 199 {
		yq = yp
		goto dq
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	aAH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	yq = aAH
dq:
	if yq != 0 {
		goto qn
	}
	HH = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < HH {
		goto dr
	}
	HI = HH + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = HI
	if HI != 0 {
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
	HC = jD + 2
	aAC = m.G1
	HD = aAC + 405472 + jD
	HE = int32(*(*int8)(unsafe.Add(a, uint32(HD))))
	AN = HE & 255
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(HD+1))))
	if HE <= -1 {
		goto qo
	}
	AO = HC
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
		AO = HC
		yl = ru & 31
		AP = ru<<2&384 + AN
		goto ds
	}
	aAD = m.G1
	aAE = int32(*(*uint8)(unsafe.Add(a, uint32(aAD+405472+jD+2))))
	AO = jD + 3
	yl = aAE
	AP = ru<<7&16256 + AN
	goto ds
ql:
	bAB = m.G1
	bAC = m.G6
	bAD = *(*int32)(unsafe.Add(a, uint32(bAC)))
	m.Env.PyErr_SetString(m, bAD, bAB+71636)
	a = m.M
	Ha = 1
	Hb = 0
	aAf = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < aAf {
		s = Hb
		r = b
		t = Ha
		goto b
	}
	aAg = aAf + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = aAg
	if aAg != 0 {
		s = Hb
		r = b
		t = Ha
		goto b
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	s = Hb
	r = b
	t = Ha
	goto b
qq:
	AU = HJ
	yr = -732
qr:
	HL = m.G1
	aAJ = int32(*(*uint16)(unsafe.Add(a, uint32(HL+404736+yr+732))))
	HM = aAJ & 2047
	HN = m.Env.PyBytes_FromStringAndSize(m, rt+AU, HM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(HL+1000052+yr)+uint32(_consts[7]))) = HN
	if HN != 0 {
		goto qs
	}
	AV = 1
	AW = 0
	HO = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < HO {
		s = AW
		r = b
		t = AV
		goto b
	}
	HP = HO + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = HP
	if HP != 0 {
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
	aAI = m.G1
	*(*int32)(unsafe.Add(a, uint32(aAI+1000052+yo+1556))) = yq
	HJ = AS + HF
	HK = AT + 1
	if HK != 1224 {
		AS = HJ
		yo = yo + 4
		AT = HK
		goto qm
	}
	goto qq
qt:
	HR = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < HR {
		goto dt
	}
	HS = HR + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = HS
	if HS != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
dt:
	AX = 1556
qu:
	AY = 1
	aAK = m.G1
	aAL = *(*int32)(unsafe.Add(a, uint32(aAK+1000052+AX)))
	aAM = m.Env.PyObject_Hash(m, aAL)
	a = m.M
	if aAM == -1 {
		goto qv
	}
	HT = AX + 4
	if HT != 7184 {
		AX = HT
		goto qu
	}
	dE = 0
	aAN = m.G1
	HU = m.Env.PyLong_FromLong(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aAN)+uint32(_consts[8]))) = HU
	if HU == dE {
		s = dE
		r = b
		t = AY
		goto b
	}
	aAO = m.G1
	HV = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aAO)+uint32(_consts[9]))) = HV
	if HV == 0 {
		s = dE
		r = b
		t = AY
		goto b
	}
	m4 = 1
	aAP = m.G1
	HW = m.Env.PyLong_FromLong(m, m4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aAP)+uint32(_consts[10]))) = HW
	if HW == 0 {
		s = dE
		r = b
		t = m4
		goto b
	}
	aAQ = m.G1
	HX = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aAQ)+uint32(_consts[11]))) = HX
	if HX == 0 {
		s = dE
		r = b
		t = m4
		goto b
	}
	aAR = m.G1
	HY = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aAR)+uint32(_consts[12]))) = HY
	if HY == 0 {
		s = dE
		r = b
		t = m4
		goto b
	}
	aAS = m.G1
	HZ = m.Env.PyLong_FromLong(m, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aAS)+uint32(_consts[13]))) = HZ
	if HZ == 0 {
		s = dE
		r = b
		t = m4
		goto b
	}
	aAT = m.G1
	H0 = m.Env.PyLong_FromLong(m, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aAT)+uint32(_consts[14]))) = H0
	if H0 == 0 {
		s = dE
		r = b
		t = m4
		goto b
	}
	aAU = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = aAU
	H1 = 1
	rv = m.Env.PyTuple_Pack(m, H1, b)
	a = m.M
	if rv == 0 {
		goto qw
	}
	H2 = m.G1
	H3 = Fn5652(m, 0, H2+851632, rv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[15]))) = H3
	H4 = *(*int32)(unsafe.Add(a, uint32(rv)))
	if 1073741823 < H4 {
		H6 = H3
		goto qx
	}
	H5 = H4 + -1
	*(*int32)(unsafe.Add(a, uint32(rv))) = H5
	if H5 != 0 {
		goto qy
	}
	m.Env.X_Py_Dealloc(m, rv)
	a = m.M
qy:
	aAV = m.G1
	aAW = *(*int32)(unsafe.Add(a, uint32(aAV)+uint32(_consts[15])))
	H6 = aAW
qx:
	if H6 != 0 {
		goto du
	}
qw:
	aAX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aAX == 0 {
		goto du
	}
	s = H1
	r = b
	t = 1
	goto b
qs:
	HQ = yr + 4
	if HQ != 0 {
		AU = AU + HM
		yr = HQ
		goto qr
	}
	goto qt
i:
	aAe = 1
	s = aAe
	r = b
	t = aAe
	goto b
dv:
	AZ = m.G1
	aA4 = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[15])))
	Ie = Fn5652(m, aA4, AZ+851720, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[16]))) = Ie
	if Ie != 0 {
		goto qz
	}
	aA5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA5 != 0 {
		goto i
	}
qz:
	aA6 = m.G1
	aA7 = *(*int32)(unsafe.Add(a, uint32(aA6)+uint32(_consts[17])))
	if aA7 == 0 {
		goto qA
	}
	A0 = m.G1
	aA8 = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[0])))
	aA9 = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[18])))
	aBa = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[19])))
	aBb = m.Env.PyObject_SetAttr(m, aA8, aA9, aBa)
	a = m.M
	if aBb < 0 {
		goto i
	}
qA:
	A1 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if A1 == 0 {
		goto i
	}
	aBc = m.G1
	aBd = m.Env.PyDict_GetItemString(m, A1, aBc+82505)
	a = m.M
	if aBd != 0 {
		goto qB
	}
	If = m.G1
	aBe = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[0])))
	aBf = m.Env.PyDict_SetItemString(m, A1, If+82505, aBe)
	a = m.M
	if aBf < 0 {
		goto i
	}
qB:
	aBg = Fn5653(m)
	a = m.M
	if aBg < 0 {
		goto i
	}
	aBh = Fn5654(m)
	a = m.M
	if aBh < 0 {
		goto i
	}
	aBi = Fn5655(m)
	a = m.M
	if aBi < 0 {
		goto i
	}
	aBj = Fn5656(m)
	a = m.M
	if aBj < 0 {
		goto i
	}
	aBk = Fn5657(m)
	a = m.M
	if aBk < 0 {
		goto i
	}
	aBl = Fn5658(m)
	a = m.M
	if aBl < 0 {
		goto i
	}
	aBm = Fn5659(m)
	a = m.M
	if aBm < 0 {
		goto i
	}
	aBn = Fn5660(m)
	a = m.M
	if aBn < 0 {
		goto i
	}
	aBo = Fn5661(m)
	a = m.M
	if aBo < 0 {
		goto i
	}
	aBp = Fn5662(m)
	a = m.M
	if aBp < 0 {
		goto i
	}
	aBq = Fn5663(m)
	a = m.M
	if aBq < 0 {
		goto i
	}
	aBr = Fn5664(m)
	a = m.M
	if aBr < 0 {
		goto i
	}
	aBs = Fn5665(m)
	a = m.M
	if aBs < 0 {
		goto i
	}
	aBt = Fn5666(m)
	a = m.M
	if aBt < 0 {
		goto i
	}
	aBu = Fn5667(m)
	a = m.M
	if aBu < 0 {
		goto i
	}
	aBv = Fn5668(m)
	a = m.M
	if aBv < 0 {
		goto i
	}
	aBw = Fn5669(m)
	a = m.M
	if aBw < 0 {
		goto i
	}
	aBx = Fn5670(m)
	a = m.M
	if aBx < 0 {
		goto i
	}
	aBy = Fn5671(m)
	a = m.M
	if aBy < 0 {
		goto i
	}
	aBz = Fn5672(m)
	a = m.M
	if aBz < 0 {
		goto i
	}
	aBA = Fn5673(m)
	a = m.M
	if aBA < 0 {
		goto i
	}
	aBB = Fn5674(m)
	a = m.M
	if aBB < 0 {
		goto i
	}
	aBC = Fn5675(m)
	a = m.M
	if aBC < 0 {
		goto i
	}
	aBD = Fn5676(m)
	a = m.M
	if aBD < 0 {
		goto i
	}
	aBE = Fn5677(m)
	a = m.M
	if aBE < 0 {
		goto i
	}
	aBF = Fn5678(m)
	a = m.M
	if aBF < 0 {
		goto i
	}
	e = 1
	ry = 0
	aBG = m.G1
	aBH = *(*int32)(unsafe.Add(a, uint32(aBG)+uint32(_consts[20])))
	m5 = Fn5679(m, aBH, ry, ry, ry, ry)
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
	aAY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aAY != 0 {
		goto i
	}
	aAZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aAZ != 0 {
		goto i
	}
	H7 = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if H7 == 0 {
		goto aJ
	}
	aA0 = m.G1
	rw = m.Env.PyUnicode_FromStringAndSize(m, aA0+105021, int32(9))
	a = m.M
	if rw == 0 {
		goto aJ
	}
	rx = m.Env.PyObject_GetItem(m, H7, rw)
	a = m.M
	H8 = *(*int32)(unsafe.Add(a, uint32(rw)))
	if 1073741823 < H8 {
		goto dw
	}
	H9 = H8 + -1
	*(*int32)(unsafe.Add(a, uint32(rw))) = H9
	if H9 != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, rw)
	a = m.M
dw:
	if rx == 0 {
		goto aJ
	}
	Ia = m.Env.PyObject_IsTrue(m, rx)
	a = m.M
	Ib = *(*int32)(unsafe.Add(a, uint32(rx)))
	if 1073741823 < Ib {
		goto dx
	}
	Ic = Ib + -1
	*(*int32)(unsafe.Add(a, uint32(rx))) = Ic
	if Ic != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, rx)
	a = m.M
dx:
	if Ia != -1 {
		aA1 = m.G1
		*(*int32)(unsafe.Add(a, uint32(aA1)+uint32(_consts[21]))) = Ia
		goto dv
	}
aJ:
	Id = 1
	aA2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(aA2)+uint32(_consts[21]))) = Id
	aA3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA3 == 0 {
		goto dv
	}
	s = Id
	r = b
	t = 1
	goto b
qC:
	Ig = m.G1
	aBI = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[1])))
	aBJ = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[22])))
	aBK = m.Env.PyDict_SetItem(m, aBI, aBJ, m5)
	a = m.M
	if 0 <= aBK {
		goto qD
	}
	bY = m5
	bZ = ry
	b0 = 5
z:
	azC = bY
	azD = bZ
	azE = 0
	azF = b0
qE:
	azG = azC
	azH = azD
	azI = 0
	azJ = azE
	azK = azF
qF:
	azL = azG
	azM = azH
	azN = 0
	azO = azI
	azP = azJ
	azQ = azK
qG:
	G9 = 0
	aa = azL
	ab = azM
	ac = azN
	ad = azO
	ae = G9
	af = G9
	ag = azP
	ah = azQ
	ai = G9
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
	azR = 0
	z = e
	A = b
	y = xd
	B = xe
	C = xf
	D = azR
	E = xg
	F = xh
	G = xi
	H = xj
	I = xk
	J = xl
	K = xm
	L = azR
d:
	azS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < azS {
		goto dy
	}
	azT = azS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = azT
	if azT != 0 {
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
	azU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < azU {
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
	azV = azU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = azV
	if azV != 0 {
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
	azW = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < azW {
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
	azX = azW + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = azX
	if azX != 0 {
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
	azY = *(*int32)(unsafe.Add(a, uint32(xI)))
	if 1073741823 < azY {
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
	azZ = azY + -1
	*(*int32)(unsafe.Add(a, uint32(xI))) = azZ
	if azZ != 0 {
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
	az0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az0 {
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
	az1 = az0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az1
	if az1 != 0 {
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
	az2 = *(*int32)(unsafe.Add(a, uint32(mT)))
	if 1073741823 < az2 {
		goto aN
	}
	az3 = az2 + -1
	*(*int32)(unsafe.Add(a, uint32(mT))) = az3
	if az3 != 0 {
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
	az4 = *(*int32)(unsafe.Add(a, uint32(rq)))
	if 1073741823 < az4 {
		x1 = rl
		x2 = rm
		x3 = rn
		x4 = ro
		x5 = rp
		x6 = rr
		x7 = rs
		goto aO
	}
	az5 = az4 + -1
	*(*int32)(unsafe.Add(a, uint32(rq))) = az5
	if az5 != 0 {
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
	az6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < az6 {
		x8 = b1
		x9 = b2
		ya = b3
		yb = b5
		yc = b6
		yd = b7
		goto aQ
	}
	az7 = az6 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = az7
	if az7 != 0 {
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
	az8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < az8 {
		ye = aB
		yf = aC
		yg = aD
		yh = aF
		yi = aG
		goto aR
	}
	az9 = az8 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = az9
	if az9 != 0 {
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
	aAa = *(*int32)(unsafe.Add(a, uint32(mX)))
	if 1073741823 < aAa {
		mZ = mU
		m0 = mV
		m1 = mW
		m2 = mY
		goto aS
	}
	aAb = aAa + -1
	*(*int32)(unsafe.Add(a, uint32(mX))) = aAb
	if aAb != 0 {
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
	Ih = *(*int32)(unsafe.Add(a, uint32(m5)))
	if 1073741823 < Ih {
		goto dA
	}
	Ii = Ih + -1
	*(*int32)(unsafe.Add(a, uint32(m5))) = Ii
	if Ii != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, m5)
	a = m.M
dA:
	rz = 0
	aBL = m.G1
	aBM = *(*int32)(unsafe.Add(a, uint32(aBL)+uint32(_consts[23])))
	m6 = Fn5679(m, aBM, rz, rz, rz, rz)
	a = m.M
	if m6 == 0 {
		s = e
		r = b
		t = 6
		goto b
	}
	Ij = m.G1
	aBN = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[1])))
	aBO = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[23])))
	aBP = m.Env.PyDict_SetItem(m, aBN, aBO, m6)
	a = m.M
	if !(0 <= aBP) {
		bY = m6
		bZ = rz
		b0 = 6
		goto z
	}
	Ik = *(*int32)(unsafe.Add(a, uint32(m6)))
	if 1073741823 < Ik {
		goto dB
	}
	Il = Ik + -1
	*(*int32)(unsafe.Add(a, uint32(m6))) = Il
	if Il != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, m6)
	a = m.M
dB:
	rA = 0
	aBQ = m.G1
	aBR = *(*int32)(unsafe.Add(a, uint32(aBQ)+uint32(_consts[24])))
	m7 = Fn5679(m, aBR, rA, rA, rA, rA)
	a = m.M
	if m7 == 0 {
		s = e
		r = b
		t = 7
		goto b
	}
	Im = m.G1
	aBS = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[1])))
	aBT = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[24])))
	aBU = m.Env.PyDict_SetItem(m, aBS, aBT, m7)
	a = m.M
	if !(0 <= aBU) {
		bY = m7
		bZ = rA
		b0 = 7
		goto z
	}
	In = *(*int32)(unsafe.Add(a, uint32(m7)))
	if 1073741823 < In {
		goto dC
	}
	Io = In + -1
	*(*int32)(unsafe.Add(a, uint32(m7))) = Io
	if Io != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, m7)
	a = m.M
dC:
	rB = 0
	aBV = m.G1
	aBW = *(*int32)(unsafe.Add(a, uint32(aBV)+uint32(_consts[25])))
	m8 = Fn5679(m, aBW, rB, rB, rB, rB)
	a = m.M
	if m8 == 0 {
		s = e
		r = b
		t = 8
		goto b
	}
	Ip = m.G1
	aBX = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[1])))
	aBY = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[25])))
	aBZ = m.Env.PyDict_SetItem(m, aBX, aBY, m8)
	a = m.M
	if !(0 <= aBZ) {
		bY = m8
		bZ = rB
		b0 = 8
		goto z
	}
	Iq = *(*int32)(unsafe.Add(a, uint32(m8)))
	if 1073741823 < Iq {
		goto dD
	}
	Ir = Iq + -1
	*(*int32)(unsafe.Add(a, uint32(m8))) = Ir
	if Ir != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, m8)
	a = m.M
dD:
	rC = 0
	aB0 = m.G1
	aB1 = *(*int32)(unsafe.Add(a, uint32(aB0)+uint32(_consts[26])))
	m9 = Fn5679(m, aB1, rC, rC, rC, rC)
	a = m.M
	if m9 == 0 {
		s = e
		r = b
		t = 9
		goto b
	}
	Is = m.G1
	aB2 = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[1])))
	aB3 = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[26])))
	aB4 = m.Env.PyDict_SetItem(m, aB2, aB3, m9)
	a = m.M
	if !(0 <= aB4) {
		bY = m9
		bZ = rC
		b0 = 9
		goto z
	}
	It = *(*int32)(unsafe.Add(a, uint32(m9)))
	if 1073741823 < It {
		goto dE
	}
	Iu = It + -1
	*(*int32)(unsafe.Add(a, uint32(m9))) = Iu
	if Iu != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, m9)
	a = m.M
dE:
	rD = 0
	aB5 = m.G1
	aB6 = *(*int32)(unsafe.Add(a, uint32(aB5)+uint32(_consts[27])))
	na = Fn5679(m, aB6, rD, rD, rD, rD)
	a = m.M
	if na == 0 {
		s = e
		r = b
		t = 10
		goto b
	}
	Iv = m.G1
	aB7 = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[1])))
	aB8 = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[27])))
	aB9 = m.Env.PyDict_SetItem(m, aB7, aB8, na)
	a = m.M
	if !(0 <= aB9) {
		bY = na
		bZ = rD
		b0 = 10
		goto z
	}
	Iw = *(*int32)(unsafe.Add(a, uint32(na)))
	if 1073741823 < Iw {
		goto dF
	}
	Ix = Iw + -1
	*(*int32)(unsafe.Add(a, uint32(na))) = Ix
	if Ix != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, na)
	a = m.M
dF:
	rE = 0
	aCa = m.G1
	aCb = *(*int32)(unsafe.Add(a, uint32(aCa)+uint32(_consts[28])))
	nb = Fn5679(m, aCb, rE, rE, rE, rE)
	a = m.M
	if nb == 0 {
		s = e
		r = b
		t = 11
		goto b
	}
	Iy = m.G1
	aCc = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[1])))
	aCd = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[28])))
	aCe = m.Env.PyDict_SetItem(m, aCc, aCd, nb)
	a = m.M
	if !(0 <= aCe) {
		bY = nb
		bZ = rE
		b0 = 11
		goto z
	}
	Iz = *(*int32)(unsafe.Add(a, uint32(nb)))
	if 1073741823 < Iz {
		goto dG
	}
	IA = Iz + -1
	*(*int32)(unsafe.Add(a, uint32(nb))) = IA
	if IA != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, nb)
	a = m.M
dG:
	rF = 0
	aCf = m.G1
	aCg = *(*int32)(unsafe.Add(a, uint32(aCf)+uint32(_consts[29])))
	nc = Fn5679(m, aCg, rF, rF, rF, rF)
	a = m.M
	if nc == 0 {
		s = e
		r = b
		t = 12
		goto b
	}
	IB = m.G1
	aCh = *(*int32)(unsafe.Add(a, uint32(IB)+uint32(_consts[1])))
	aCi = *(*int32)(unsafe.Add(a, uint32(IB)+uint32(_consts[29])))
	aCj = m.Env.PyDict_SetItem(m, aCh, aCi, nc)
	a = m.M
	if !(0 <= aCj) {
		bY = nc
		bZ = rF
		b0 = 12
		goto z
	}
	IC = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < IC {
		goto dH
	}
	ID = IC + -1
	*(*int32)(unsafe.Add(a, uint32(nc))) = ID
	if ID != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, nc)
	a = m.M
dH:
	rG = 0
	aCk = m.G1
	aCl = *(*int32)(unsafe.Add(a, uint32(aCk)+uint32(_consts[30])))
	nd = Fn5679(m, aCl, rG, rG, rG, rG)
	a = m.M
	if nd == 0 {
		s = e
		r = b
		t = 13
		goto b
	}
	IE = m.G1
	aCm = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[1])))
	aCn = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[30])))
	aCo = m.Env.PyDict_SetItem(m, aCm, aCn, nd)
	a = m.M
	if !(0 <= aCo) {
		bY = nd
		bZ = rG
		b0 = 13
		goto z
	}
	IF = *(*int32)(unsafe.Add(a, uint32(nd)))
	if 1073741823 < IF {
		goto dI
	}
	IG = IF + -1
	*(*int32)(unsafe.Add(a, uint32(nd))) = IG
	if IG != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, nd)
	a = m.M
dI:
	rH = 0
	aCp = m.G1
	aCq = *(*int32)(unsafe.Add(a, uint32(aCp)+uint32(_consts[31])))
	ne = Fn5679(m, aCq, rH, rH, rH, rH)
	a = m.M
	if ne == 0 {
		s = e
		r = b
		t = 14
		goto b
	}
	IH = m.G1
	aCr = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[1])))
	aCs = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[31])))
	aCt = m.Env.PyDict_SetItem(m, aCr, aCs, ne)
	a = m.M
	if !(0 <= aCt) {
		bY = ne
		bZ = rH
		b0 = 14
		goto z
	}
	II = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < II {
		goto dJ
	}
	IJ = II + -1
	*(*int32)(unsafe.Add(a, uint32(ne))) = IJ
	if IJ != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, ne)
	a = m.M
dJ:
	rI = m.G1
	aCu = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aCu
	aCv = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aCv
	bAO = *(*int64)(unsafe.Add(a, uint32(rI)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bAO
	aCw = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aCw
	A2 = 0
	aCx = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[20])))
	aP = Fn5679(m, aCx, b+48, 5, A2, A2)
	a = m.M
	if aP == 0 {
		s = e
		r = b
		t = 15
		goto b
	}
	rJ = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[35])))
	IL = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[36])))
	IM = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[34])))
	IN = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[33])))
	cG = 15
	IO = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[32])))
	nf = Fn5680(m, aP, IO)
	a = m.M
	if nf == 0 {
		bV = aP
		bW = A2
		bX = cG
		goto y
	}
	IP = 0
	aCy = m.G1
	aCz = *(*int32)(unsafe.Add(a, uint32(aCy)+uint32(_consts[1])))
	aCA = m.Env.PyDict_SetItem(m, aCz, IO, nf)
	a = m.M
	if aCA < IP {
		w9 = aP
		xa = nf
		xb = IP
		xc = cG
		goto Q
	}
	IQ = *(*int32)(unsafe.Add(a, uint32(nf)))
	if 1073741823 < IQ {
		goto dK
	}
	IR = IQ + -1
	*(*int32)(unsafe.Add(a, uint32(nf))) = IR
	if IR != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, nf)
	a = m.M
dK:
	ng = Fn5680(m, aP, IN)
	a = m.M
	if ng == 0 {
		jB = aP
		jC = cG
		goto E
	}
	IS = 0
	aCB = m.G1
	aCC = *(*int32)(unsafe.Add(a, uint32(aCB)+uint32(_consts[1])))
	aCD = m.Env.PyDict_SetItem(m, aCC, IN, ng)
	a = m.M
	if aCD < IS {
		w9 = aP
		xa = ng
		xb = IS
		xc = cG
		goto Q
	}
	IT = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < IT {
		goto dL
	}
	IU = IT + -1
	*(*int32)(unsafe.Add(a, uint32(ng))) = IU
	if IU != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, ng)
	a = m.M
dL:
	nh = Fn5680(m, aP, IM)
	a = m.M
	if nh == 0 {
		jB = aP
		jC = cG
		goto E
	}
	IV = 0
	aCE = m.G1
	aCF = *(*int32)(unsafe.Add(a, uint32(aCE)+uint32(_consts[1])))
	aCG = m.Env.PyDict_SetItem(m, aCF, IM, nh)
	a = m.M
	if aCG < IV {
		w9 = aP
		xa = nh
		xb = IV
		xc = cG
		goto Q
	}
	IW = *(*int32)(unsafe.Add(a, uint32(nh)))
	if 1073741823 < IW {
		goto dM
	}
	IX = IW + -1
	*(*int32)(unsafe.Add(a, uint32(nh))) = IX
	if IX != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, nh)
	a = m.M
dM:
	ni = Fn5680(m, aP, IL)
	a = m.M
	if ni == 0 {
		jB = aP
		jC = cG
		goto E
	}
	IY = 0
	aCH = m.G1
	aCI = *(*int32)(unsafe.Add(a, uint32(aCH)+uint32(_consts[1])))
	aCJ = m.Env.PyDict_SetItem(m, aCI, IL, ni)
	a = m.M
	if aCJ < IY {
		w9 = aP
		xa = ni
		xb = IY
		xc = cG
		goto Q
	}
	IZ = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < IZ {
		goto dN
	}
	I0 = IZ + -1
	*(*int32)(unsafe.Add(a, uint32(ni))) = I0
	if I0 != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, ni)
	a = m.M
dN:
	nj = Fn5680(m, aP, IK)
	a = m.M
	if nj == 0 {
		jB = aP
		jC = cG
		goto E
	}
	I1 = 0
	aCK = m.G1
	aCL = *(*int32)(unsafe.Add(a, uint32(aCK)+uint32(_consts[1])))
	aCM = m.Env.PyDict_SetItem(m, aCL, IK, nj)
	a = m.M
	if I1 <= aCM {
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
	G = I1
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
	azB = 0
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
	K = azB
	L = azB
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
	I2 = *(*int32)(unsafe.Add(a, uint32(nj)))
	if 1073741823 < I2 {
		goto dO
	}
	I3 = I2 + -1
	*(*int32)(unsafe.Add(a, uint32(nj))) = I3
	if I3 != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, nj)
	a = m.M
dO:
	I4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < I4 {
		goto dP
	}
	I5 = I4 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = I5
	if I5 != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
dP:
	aCN = m.G1
	I6 = *(*int32)(unsafe.Add(a, uint32(aCN)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I6
	A3 = 0
	jE = Fn5679(m, I6, b+48, 1, A3, A3)
	a = m.M
	if jE == 0 {
		s = 1
		r = b
		t = 16
		goto b
	}
	aCO = m.G1
	I7 = *(*int32)(unsafe.Add(a, uint32(aCO)+uint32(_consts[37])))
	nk = Fn5680(m, jE, I7)
	a = m.M
	if nk == 0 {
		bV = jE
		bW = A3
		bX = 16
		goto y
	}
	I8 = 0
	aCP = m.G1
	aCQ = *(*int32)(unsafe.Add(a, uint32(aCP)+uint32(_consts[1])))
	aCR = m.Env.PyDict_SetItem(m, aCQ, I7, nk)
	a = m.M
	if !(I8 <= aCR) {
		fT = 0
		z = e
		A = b
		y = jE
		B = fT
		C = fT
		D = nk
		E = fT
		F = fT
		G = I8
		H = fT
		I = 16
		J = fT
		K = fT
		L = fT
		goto d
	}
	I9 = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741823 < I9 {
		goto dQ
	}
	Ja = I9 + -1
	*(*int32)(unsafe.Add(a, uint32(nk))) = Ja
	if Ja != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, nk)
	a = m.M
dQ:
	Jb = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < Jb {
		goto dR
	}
	Jc = Jb + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = Jc
	if Jc != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
dR:
	Jd = m.G1
	aCS = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aCS
	A4 = 0
	aCT = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[39])))
	jF = Fn5679(m, aCT, b+48, 1, A4, A4)
	a = m.M
	if jF == 0 {
		s = 1
		r = b
		t = 17
		goto b
	}
	aCU = m.G1
	Je = *(*int32)(unsafe.Add(a, uint32(aCU)+uint32(_consts[38])))
	nl = Fn5680(m, jF, Je)
	a = m.M
	if nl == 0 {
		bV = jF
		bW = A4
		bX = 17
		goto y
	}
	Jf = 0
	aCV = m.G1
	aCW = *(*int32)(unsafe.Add(a, uint32(aCV)+uint32(_consts[1])))
	aCX = m.Env.PyDict_SetItem(m, aCW, Je, nl)
	a = m.M
	if !(Jf <= aCX) {
		fU = 0
		z = e
		A = b
		y = jF
		B = fU
		C = fU
		D = nl
		E = fU
		F = fU
		G = Jf
		H = fU
		I = 17
		J = fU
		K = fU
		L = fU
		goto d
	}
	Jg = *(*int32)(unsafe.Add(a, uint32(nl)))
	if 1073741823 < Jg {
		goto dS
	}
	Jh = Jg + -1
	*(*int32)(unsafe.Add(a, uint32(nl))) = Jh
	if Jh != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, nl)
	a = m.M
dS:
	Ji = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < Ji {
		goto dT
	}
	Jj = Ji + -1
	*(*int32)(unsafe.Add(a, uint32(jF))) = Jj
	if Jj != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, jF)
	a = m.M
dT:
	Jk = m.G1
	aCY = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aCY
	A5 = 0
	aCZ = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[41])))
	jG = Fn5679(m, aCZ, b+48, 1, A5, A5)
	a = m.M
	if jG == 0 {
		s = 1
		r = b
		t = 18
		goto b
	}
	aC0 = m.G1
	Jl = *(*int32)(unsafe.Add(a, uint32(aC0)+uint32(_consts[40])))
	nm = Fn5680(m, jG, Jl)
	a = m.M
	if nm == 0 {
		bV = jG
		bW = A5
		bX = 18
		goto y
	}
	Jm = 0
	aC1 = m.G1
	aC2 = *(*int32)(unsafe.Add(a, uint32(aC1)+uint32(_consts[1])))
	aC3 = m.Env.PyDict_SetItem(m, aC2, Jl, nm)
	a = m.M
	if !(Jm <= aC3) {
		fV = 0
		z = e
		A = b
		y = jG
		B = fV
		C = fV
		D = nm
		E = fV
		F = fV
		G = Jm
		H = fV
		I = 18
		J = fV
		K = fV
		L = fV
		goto d
	}
	Jn = *(*int32)(unsafe.Add(a, uint32(nm)))
	if 1073741823 < Jn {
		goto dU
	}
	Jo = Jn + -1
	*(*int32)(unsafe.Add(a, uint32(nm))) = Jo
	if Jo != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, nm)
	a = m.M
dU:
	Jp = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < Jp {
		goto dV
	}
	Jq = Jp + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = Jq
	if Jq != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, jG)
	a = m.M
dV:
	Jr = m.G1
	aC4 = *(*int32)(unsafe.Add(a, uint32(Jr)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC4
	A6 = 0
	aC5 = *(*int32)(unsafe.Add(a, uint32(Jr)+uint32(_consts[43])))
	jH = Fn5679(m, aC5, b+48, 1, A6, A6)
	a = m.M
	if jH == 0 {
		s = 1
		r = b
		t = 19
		goto b
	}
	aC6 = m.G1
	Js = *(*int32)(unsafe.Add(a, uint32(aC6)+uint32(_consts[42])))
	nn = Fn5680(m, jH, Js)
	a = m.M
	if nn == 0 {
		bV = jH
		bW = A6
		bX = 19
		goto y
	}
	Jt = 0
	aC7 = m.G1
	aC8 = *(*int32)(unsafe.Add(a, uint32(aC7)+uint32(_consts[1])))
	aC9 = m.Env.PyDict_SetItem(m, aC8, Js, nn)
	a = m.M
	if !(Jt <= aC9) {
		fW = 0
		z = e
		A = b
		y = jH
		B = fW
		C = fW
		D = nn
		E = fW
		F = fW
		G = Jt
		H = fW
		I = 19
		J = fW
		K = fW
		L = fW
		goto d
	}
	Ju = *(*int32)(unsafe.Add(a, uint32(nn)))
	if 1073741823 < Ju {
		goto dW
	}
	Jv = Ju + -1
	*(*int32)(unsafe.Add(a, uint32(nn))) = Jv
	if Jv != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, nn)
	a = m.M
dW:
	Jw = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < Jw {
		goto dX
	}
	Jx = Jw + -1
	*(*int32)(unsafe.Add(a, uint32(jH))) = Jx
	if Jx != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, jH)
	a = m.M
dX:
	Jy = m.G1
	aDa = *(*int32)(unsafe.Add(a, uint32(Jy)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aDa
	A7 = 0
	aDb = *(*int32)(unsafe.Add(a, uint32(Jy)+uint32(_consts[45])))
	jI = Fn5679(m, aDb, b+48, 1, A7, A7)
	a = m.M
	if jI == 0 {
		s = 1
		r = b
		t = 20
		goto b
	}
	aDc = m.G1
	Jz = *(*int32)(unsafe.Add(a, uint32(aDc)+uint32(_consts[44])))
	no = Fn5680(m, jI, Jz)
	a = m.M
	if no == 0 {
		bV = jI
		bW = A7
		bX = 20
		goto y
	}
	JA = 0
	aDd = m.G1
	aDe = *(*int32)(unsafe.Add(a, uint32(aDd)+uint32(_consts[1])))
	aDf = m.Env.PyDict_SetItem(m, aDe, Jz, no)
	a = m.M
	if !(JA <= aDf) {
		fX = 0
		z = e
		A = b
		y = jI
		B = fX
		C = fX
		D = no
		E = fX
		F = fX
		G = JA
		H = fX
		I = 20
		J = fX
		K = fX
		L = fX
		goto d
	}
	JB = *(*int32)(unsafe.Add(a, uint32(no)))
	if 1073741823 < JB {
		goto dY
	}
	JC = JB + -1
	*(*int32)(unsafe.Add(a, uint32(no))) = JC
	if JC != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, no)
	a = m.M
dY:
	JD = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < JD {
		goto dZ
	}
	JE = JD + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = JE
	if JE != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
dZ:
	A8 = m.G1
	aDg = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aDg
	aDh = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aDh
	A9 = 0
	aDi = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[25])))
	cH = Fn5679(m, aDi, b+48, 2, A9, A9)
	a = m.M
	if cH == 0 {
		s = 1
		r = b
		t = 21
		goto b
	}
	JF = m.G1
	JG = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[47])))
	ys = 21
	JH = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[46])))
	np = Fn5680(m, cH, JH)
	a = m.M
	if np == 0 {
		bV = cH
		bW = A9
		bX = ys
		goto y
	}
	JI = 0
	aDj = m.G1
	aDk = *(*int32)(unsafe.Add(a, uint32(aDj)+uint32(_consts[1])))
	aDl = m.Env.PyDict_SetItem(m, aDk, JH, np)
	a = m.M
	if aDl < JI {
		w9 = cH
		xa = np
		xb = JI
		xc = ys
		goto Q
	}
	JJ = *(*int32)(unsafe.Add(a, uint32(np)))
	if 1073741823 < JJ {
		goto d0
	}
	JK = JJ + -1
	*(*int32)(unsafe.Add(a, uint32(np))) = JK
	if JK != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, np)
	a = m.M
d0:
	nq = Fn5680(m, cH, JG)
	a = m.M
	if nq == 0 {
		jB = cH
		jC = ys
		goto E
	}
	JL = 0
	aDm = m.G1
	aDn = *(*int32)(unsafe.Add(a, uint32(aDm)+uint32(_consts[1])))
	aDo = m.Env.PyDict_SetItem(m, aDn, JG, nq)
	a = m.M
	if !(JL <= aDo) {
		fY = 0
		z = e
		A = b
		y = cH
		B = fY
		C = fY
		D = nq
		E = fY
		F = fY
		G = JL
		H = fY
		I = ys
		J = fY
		K = fY
		L = fY
		goto d
	}
	JM = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < JM {
		goto d1
	}
	JN = JM + -1
	*(*int32)(unsafe.Add(a, uint32(nq))) = JN
	if JN != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, nq)
	a = m.M
d1:
	JO = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < JO {
		goto d2
	}
	JP = JO + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = JP
	if JP != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
d2:
	yt = m.G1
	bAP = *(*int64)(unsafe.Add(a, uint32(yt)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bAP
	bAQ = *(*int64)(unsafe.Add(a, uint32(yt)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bAQ
	bAR = *(*int64)(unsafe.Add(a, uint32(yt)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bAR
	aDp = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[51])))
	JQ = 0
	nr = Fn5679(m, aDp, b+48, 6, JQ, JQ)
	a = m.M
	if nr == 0 {
		s = 1
		r = b
		t = 22
		goto b
	}
	Ba = m.G1
	bAS = *(*int64)(unsafe.Add(a, uint32(Ba)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bAS
	bAT = *(*int64)(unsafe.Add(a, uint32(Ba)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bAT
	bAU = *(*int64)(unsafe.Add(a, uint32(Ba)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bAU
	Bb = 0
qJ:
	JR = *(*int32)(unsafe.Add(a, uint32(b+48+Bb)))
	ns = Fn5680(m, nr, JR)
	a = m.M
	if ns == 0 {
		goto d3
	}
	aDq = m.G1
	aDr = *(*int32)(unsafe.Add(a, uint32(aDq)+uint32(_consts[1])))
	aDs = m.Env.PyDict_SetItem(m, aDr, JR, ns)
	a = m.M
	if aDs < 0 {
		goto d3
	}
	JS = *(*int32)(unsafe.Add(a, uint32(ns)))
	if 1073741823 < JS {
		goto d4
	}
	JT = JS + -1
	*(*int32)(unsafe.Add(a, uint32(ns))) = JT
	if JT != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, ns)
	a = m.M
d4:
	JU = Bb + 4
	if JU != 24 {
		Bb = JU
		goto qJ
	}
	JV = *(*int32)(unsafe.Add(a, uint32(nr)))
	if 1073741823 < JV {
		goto d5
	}
	JW = JV + -1
	*(*int32)(unsafe.Add(a, uint32(nr))) = JW
	if JW != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, nr)
	a = m.M
d5:
	JX = m.G1
	aDt = *(*int32)(unsafe.Add(a, uint32(JX)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aDt
	Bc = 0
	aDu = *(*int32)(unsafe.Add(a, uint32(JX)+uint32(_consts[53])))
	jJ = Fn5679(m, aDu, b+48, 1, Bc, Bc)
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
	Av = azu
	Aw = azv
	Ax = azw
	Ay = azx
	Az = azy
	AA = G4
	AB = G4
	AC = azz
	AD = azA
	AE = G4
	goto ag
K:
	GZ = 0
	azu = q3
	azv = q4
	azw = GZ
	azx = q5
	azy = GZ
	azz = GZ
	azA = q6
	goto d6
qK:
	aDv = m.G1
	JY = *(*int32)(unsafe.Add(a, uint32(aDv)+uint32(_consts[52])))
	nt = Fn5680(m, jJ, JY)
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
	JZ = 0
	aDw = m.G1
	aDx = *(*int32)(unsafe.Add(a, uint32(aDw)+uint32(_consts[1])))
	aDy = m.Env.PyDict_SetItem(m, aDx, JY, nt)
	a = m.M
	if !(JZ <= aDy) {
		fZ = 0
		z = e
		A = b
		y = jJ
		B = fZ
		C = fZ
		D = nt
		E = fZ
		F = fZ
		G = JZ
		H = fZ
		I = 23
		J = fZ
		K = fZ
		L = fZ
		goto d
	}
	J0 = *(*int32)(unsafe.Add(a, uint32(nt)))
	if 1073741823 < J0 {
		goto d7
	}
	J1 = J0 + -1
	*(*int32)(unsafe.Add(a, uint32(nt))) = J1
	if J1 != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, nt)
	a = m.M
d7:
	J2 = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < J2 {
		goto d8
	}
	J3 = J2 + -1
	*(*int32)(unsafe.Add(a, uint32(jJ))) = J3
	if J3 != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, jJ)
	a = m.M
d8:
	J4 = m.G1
	aDz = *(*int32)(unsafe.Add(a, uint32(J4)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aDz
	Bd = 0
	aDA = *(*int32)(unsafe.Add(a, uint32(J4)+uint32(_consts[55])))
	jK = Fn5679(m, aDA, b+48, 1, Bd, Bd)
	a = m.M
	if jK == 0 {
		s = 1
		r = b
		t = 24
		goto b
	}
	aDB = m.G1
	J5 = *(*int32)(unsafe.Add(a, uint32(aDB)+uint32(_consts[54])))
	nu = Fn5680(m, jK, J5)
	a = m.M
	if nu == 0 {
		bV = jK
		bW = Bd
		bX = 24
		goto y
	}
	J6 = 0
	aDC = m.G1
	aDD = *(*int32)(unsafe.Add(a, uint32(aDC)+uint32(_consts[1])))
	aDE = m.Env.PyDict_SetItem(m, aDD, J5, nu)
	a = m.M
	if !(J6 <= aDE) {
		f0 = 0
		z = e
		A = b
		y = jK
		B = f0
		C = f0
		D = nu
		E = f0
		F = f0
		G = J6
		H = f0
		I = 24
		J = f0
		K = f0
		L = f0
		goto d
	}
	J7 = *(*int32)(unsafe.Add(a, uint32(nu)))
	if 1073741823 < J7 {
		goto d9
	}
	J8 = J7 + -1
	*(*int32)(unsafe.Add(a, uint32(nu))) = J8
	if J8 != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, nu)
	a = m.M
d9:
	J9 = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < J9 {
		goto ea
	}
	Ka = J9 + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = Ka
	if Ka != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
ea:
	jL = m.G1
	aDF = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aDF
	aDG = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aDG
	aDH = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aDH
	aDI = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aDI
	aDJ = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aDJ
	aDK = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aDK
	aDL = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[62])))
	Kb = 0
	nv = Fn5679(m, aDL, b+48, 6, Kb, Kb)
	a = m.M
	if nv == 0 {
		s = 1
		r = b
		t = 25
		goto b
	}
	nw = m.G1
	aDM = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aDM
	aDN = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aDN
	aDO = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aDO
	aDP = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aDP
	aDQ = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aDQ
	aDR = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aDR
	Be = 0
qM:
	Kc = *(*int32)(unsafe.Add(a, uint32(b+48+Be)))
	nx = Fn5680(m, nv, Kc)
	a = m.M
	if nx == 0 {
		goto eb
	}
	aDS = m.G1
	aDT = *(*int32)(unsafe.Add(a, uint32(aDS)+uint32(_consts[1])))
	aDU = m.Env.PyDict_SetItem(m, aDT, Kc, nx)
	a = m.M
	if aDU < 0 {
		goto eb
	}
	Kd = *(*int32)(unsafe.Add(a, uint32(nx)))
	if 1073741823 < Kd {
		goto ec
	}
	Ke = Kd + -1
	*(*int32)(unsafe.Add(a, uint32(nx))) = Ke
	if Ke != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, nx)
	a = m.M
ec:
	Kf = Be + 4
	if Kf != 24 {
		Be = Kf
		goto qM
	}
	Kg = *(*int32)(unsafe.Add(a, uint32(nv)))
	if 1073741823 < Kg {
		goto ed
	}
	Kh = Kg + -1
	*(*int32)(unsafe.Add(a, uint32(nv))) = Kh
	if Kh != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, nv)
	a = m.M
ed:
	cI = m.G1
	aDV = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aDV
	aDW = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aDW
	aDX = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aDX
	aDY = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aDY
	aDZ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aDZ
	aD0 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD0
	aD1 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD1
	aD2 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD2
	aD3 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD3
	aD4 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[30])))
	Ki = 0
	ny = Fn5679(m, aD4, b+48, 9, Ki, Ki)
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
	azt = 0
	azC = ay
	azD = azt
	azE = azt
	azF = az
	goto qE
k:
	GY = 0
	azG = aw
	azH = GY
	azI = GY
	azJ = GY
	azK = ax
	goto qF
ai:
	GX = 0
	azL = Aj
	azM = GX
	azN = Ak
	azO = GX
	azP = GX
	azQ = Al
	goto qG
A:
	Aj = dC
	Ak = 0
	Al = dD
	goto ai
ee:
	Qa = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < Qa {
		goto ef
	}
	Qb = Qa + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = Qb
	if Qb != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ef:
	if P9 == 0 {
		goto aj
	}
	yN = m.G1
	aJZ = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJZ
	aJ0 = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ0
	aJ1 = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[74])))
	Qc = 2
	aJ2 = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[75])))
	cX = Fn5679(m, aJ1, b+48, Qc, aJ2, Qc)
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
	aD5 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD5
	aD6 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD6
	aD7 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD7
	aD8 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD8
	aD9 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD9
	aEa = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aEa
	aEb = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aEb
	aEc = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aEc
	aEd = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aEd
	Bf = 0
qP:
	Kj = *(*int32)(unsafe.Add(a, uint32(b+48+Bf)))
	nz = Fn5680(m, ny, Kj)
	a = m.M
	if nz == 0 {
		goto ej
	}
	aEe = m.G1
	aEf = *(*int32)(unsafe.Add(a, uint32(aEe)+uint32(_consts[1])))
	aEg = m.Env.PyDict_SetItem(m, aEf, Kj, nz)
	a = m.M
	if aEg < 0 {
		goto ej
	}
	Kk = *(*int32)(unsafe.Add(a, uint32(nz)))
	if 1073741823 < Kk {
		goto ek
	}
	Kl = Kk + -1
	*(*int32)(unsafe.Add(a, uint32(nz))) = Kl
	if Kl != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, nz)
	a = m.M
ek:
	Km = Bf + 4
	if Km != 36 {
		Bf = Km
		goto qP
	}
	Kn = *(*int32)(unsafe.Add(a, uint32(ny)))
	if 1073741823 < Kn {
		goto el
	}
	Ko = Kn + -1
	*(*int32)(unsafe.Add(a, uint32(ny))) = Ko
	if Ko != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, ny)
	a = m.M
el:
	Kp = m.G1
	aEh = *(*int32)(unsafe.Add(a, uint32(Kp)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aEh
	Bg = 0
	aEi = *(*int32)(unsafe.Add(a, uint32(Kp)+uint32(_consts[77])))
	jM = Fn5679(m, aEi, b+48, 1, Bg, Bg)
	a = m.M
	if jM == 0 {
		s = 1
		r = b
		t = 37
		goto b
	}
	aEj = m.G1
	Kq = *(*int32)(unsafe.Add(a, uint32(aEj)+uint32(_consts[76])))
	nA = Fn5680(m, jM, Kq)
	a = m.M
	if nA == 0 {
		bV = jM
		bW = Bg
		bX = 37
		goto y
	}
	Kr = 0
	aEk = m.G1
	aEl = *(*int32)(unsafe.Add(a, uint32(aEk)+uint32(_consts[1])))
	aEm = m.Env.PyDict_SetItem(m, aEl, Kq, nA)
	a = m.M
	if !(Kr <= aEm) {
		f1 = 0
		z = e
		A = b
		y = jM
		B = f1
		C = f1
		D = nA
		E = f1
		F = f1
		G = Kr
		H = f1
		I = 37
		J = f1
		K = f1
		L = f1
		goto d
	}
	Ks = *(*int32)(unsafe.Add(a, uint32(nA)))
	if 1073741823 < Ks {
		goto em
	}
	Kt = Ks + -1
	*(*int32)(unsafe.Add(a, uint32(nA))) = Kt
	if Kt != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, nA)
	a = m.M
em:
	Ku = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < Ku {
		goto en
	}
	Kv = Ku + -1
	*(*int32)(unsafe.Add(a, uint32(jM))) = Kv
	if Kv != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, jM)
	a = m.M
en:
	Kw = m.G1
	aEn = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aEn
	Bh = 0
	aEo = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[79])))
	jN = Fn5679(m, aEo, b+48, 1, Bh, Bh)
	a = m.M
	if jN == 0 {
		s = 1
		r = b
		t = 38
		goto b
	}
	aEp = m.G1
	Kx = *(*int32)(unsafe.Add(a, uint32(aEp)+uint32(_consts[78])))
	nB = Fn5680(m, jN, Kx)
	a = m.M
	if nB == 0 {
		bV = jN
		bW = Bh
		bX = 38
		goto y
	}
	Ky = 0
	aEq = m.G1
	aEr = *(*int32)(unsafe.Add(a, uint32(aEq)+uint32(_consts[1])))
	aEs = m.Env.PyDict_SetItem(m, aEr, Kx, nB)
	a = m.M
	if !(Ky <= aEs) {
		f2 = 0
		z = e
		A = b
		y = jN
		B = f2
		C = f2
		D = nB
		E = f2
		F = f2
		G = Ky
		H = f2
		I = 38
		J = f2
		K = f2
		L = f2
		goto d
	}
	Kz = *(*int32)(unsafe.Add(a, uint32(nB)))
	if 1073741823 < Kz {
		goto eo
	}
	KA = Kz + -1
	*(*int32)(unsafe.Add(a, uint32(nB))) = KA
	if KA != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, nB)
	a = m.M
eo:
	KB = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < KB {
		goto ep
	}
	KC = KB + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = KC
	if KC != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
ep:
	rK = 0
	aEt = m.G1
	aEu = *(*int32)(unsafe.Add(a, uint32(aEt)+uint32(_consts[80])))
	nC = Fn5679(m, aEu, rK, rK, rK, rK)
	a = m.M
	if nC == 0 {
		s = 1
		r = b
		t = 40
		goto b
	}
	KD = m.G1
	aEv = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[1])))
	aEw = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[80])))
	aEx = m.Env.PyDict_SetItem(m, aEv, aEw, nC)
	a = m.M
	if !(0 <= aEx) {
		bY = nC
		bZ = rK
		b0 = 40
		goto z
	}
	KE = *(*int32)(unsafe.Add(a, uint32(nC)))
	if 1073741823 < KE {
		goto eq
	}
	KF = KE + -1
	*(*int32)(unsafe.Add(a, uint32(nC))) = KF
	if KF != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, nC)
	a = m.M
eq:
	dG = m.G1
	aEy = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aEy
	aEz = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aEz
	aEA = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aEA
	aEB = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aEB
	bAV = *(*int64)(unsafe.Add(a, uint32(dG)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bAV
	aEC = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aEC
	aED = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aED
	aEE = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aEE
	aEF = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[89])))
	KG = 0
	nD = Fn5679(m, aEF, b+48, 9, KG, KG)
	a = m.M
	if nD == 0 {
		s = 1
		r = b
		t = 41
		goto b
	}
	f3 = m.G1
	aEG = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aEG
	aEH = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aEH
	aEI = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aEI
	aEJ = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aEJ
	bAW = *(*int64)(unsafe.Add(a, uint32(f3)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bAW
	aEK = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aEK
	aEL = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aEL
	aEM = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aEM
	Bi = 0
qQ:
	KH = *(*int32)(unsafe.Add(a, uint32(b+48+Bi)))
	nE = Fn5680(m, nD, KH)
	a = m.M
	if nE == 0 {
		goto ei
	}
	aEN = m.G1
	aEO = *(*int32)(unsafe.Add(a, uint32(aEN)+uint32(_consts[1])))
	aEP = m.Env.PyDict_SetItem(m, aEO, KH, nE)
	a = m.M
	if aEP < 0 {
		goto ei
	}
	KI = *(*int32)(unsafe.Add(a, uint32(nE)))
	if 1073741823 < KI {
		goto er
	}
	KJ = KI + -1
	*(*int32)(unsafe.Add(a, uint32(nE))) = KJ
	if KJ != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, nE)
	a = m.M
er:
	KK = Bi + 4
	if KK != 36 {
		Bi = KK
		goto qQ
	}
	KL = *(*int32)(unsafe.Add(a, uint32(nD)))
	if 1073741823 < KL {
		goto es
	}
	KM = KL + -1
	*(*int32)(unsafe.Add(a, uint32(nD))) = KM
	if KM != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, nD)
	a = m.M
es:
	rL = m.G1
	aEQ = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aEQ
	aER = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aER
	aES = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aES
	aET = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aET
	Bj = 0
	aEU = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[80])))
	bh = Fn5679(m, aEU, b+48, 4, Bj, Bj)
	a = m.M
	if bh == 0 {
		s = 1
		r = b
		t = 52
		goto b
	}
	yu = m.G1
	KN = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[93])))
	KO = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[92])))
	KP = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[91])))
	f4 = 52
	KQ = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[90])))
	nF = Fn5680(m, bh, KQ)
	a = m.M
	if nF == 0 {
		bV = bh
		bW = Bj
		bX = f4
		goto y
	}
	KR = 0
	aEV = m.G1
	aEW = *(*int32)(unsafe.Add(a, uint32(aEV)+uint32(_consts[1])))
	aEX = m.Env.PyDict_SetItem(m, aEW, KQ, nF)
	a = m.M
	if aEX < KR {
		aL = bh
		aM = nF
		aN = KR
		aO = f4
		goto n
	}
	KS = *(*int32)(unsafe.Add(a, uint32(nF)))
	if 1073741823 < KS {
		goto et
	}
	KT = KS + -1
	*(*int32)(unsafe.Add(a, uint32(nF))) = KT
	if KT != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, nF)
	a = m.M
et:
	nG = Fn5680(m, bh, KP)
	a = m.M
	if nG == 0 {
		jB = bh
		jC = f4
		goto E
	}
	KU = 0
	aEY = m.G1
	aEZ = *(*int32)(unsafe.Add(a, uint32(aEY)+uint32(_consts[1])))
	aE0 = m.Env.PyDict_SetItem(m, aEZ, KP, nG)
	a = m.M
	if aE0 < KU {
		aL = bh
		aM = nG
		aN = KU
		aO = f4
		goto n
	}
	KV = *(*int32)(unsafe.Add(a, uint32(nG)))
	if 1073741823 < KV {
		goto eu
	}
	KW = KV + -1
	*(*int32)(unsafe.Add(a, uint32(nG))) = KW
	if KW != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, nG)
	a = m.M
eu:
	nH = Fn5680(m, bh, KO)
	a = m.M
	if nH == 0 {
		jB = bh
		jC = f4
		goto E
	}
	KX = 0
	aE1 = m.G1
	aE2 = *(*int32)(unsafe.Add(a, uint32(aE1)+uint32(_consts[1])))
	aE3 = m.Env.PyDict_SetItem(m, aE2, KO, nH)
	a = m.M
	if aE3 < KX {
		aL = bh
		aM = nH
		aN = KX
		aO = f4
		goto n
	}
	KY = *(*int32)(unsafe.Add(a, uint32(nH)))
	if 1073741823 < KY {
		goto ev
	}
	KZ = KY + -1
	*(*int32)(unsafe.Add(a, uint32(nH))) = KZ
	if KZ != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, nH)
	a = m.M
ev:
	nI = Fn5680(m, bh, KN)
	a = m.M
	if nI == 0 {
		jB = bh
		jC = f4
		goto E
	}
	K0 = 0
	aE4 = m.G1
	aE5 = *(*int32)(unsafe.Add(a, uint32(aE4)+uint32(_consts[1])))
	aE6 = m.Env.PyDict_SetItem(m, aE5, KN, nI)
	a = m.M
	if !(K0 <= aE6) {
		f5 = 0
		z = e
		A = b
		y = bh
		B = f5
		C = f5
		D = nI
		E = f5
		F = f5
		G = K0
		H = f5
		I = f4
		J = f5
		K = f5
		L = f5
		goto d
	}
	K1 = *(*int32)(unsafe.Add(a, uint32(nI)))
	if 1073741823 < K1 {
		goto ew
	}
	K2 = K1 + -1
	*(*int32)(unsafe.Add(a, uint32(nI))) = K2
	if K2 != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, nI)
	a = m.M
ew:
	K3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < K3 {
		goto ex
	}
	K4 = K3 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = K4
	if K4 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ex:
	K5 = m.G1
	aE7 = *(*int32)(unsafe.Add(a, uint32(K5)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE7
	Bk = 0
	aE8 = *(*int32)(unsafe.Add(a, uint32(K5)+uint32(_consts[95])))
	jO = Fn5679(m, aE8, b+48, 1, Bk, Bk)
	a = m.M
	if jO == 0 {
		s = 1
		r = b
		t = 58
		goto b
	}
	aE9 = m.G1
	K6 = *(*int32)(unsafe.Add(a, uint32(aE9)+uint32(_consts[94])))
	nJ = Fn5680(m, jO, K6)
	a = m.M
	if nJ != 0 {
		goto qR
	}
	Lf = jO
	Lg = Bk
	Lh = 58
qS:
	nM = 0
	aa = Lf
	ab = nM
	ac = nM
	ad = nM
	ae = nM
	af = Lg
	ag = nM
	ah = Lh
	ai = nM
	goto f
qT:
	Li = 0
	aFh = m.G1
	aFi = *(*int32)(unsafe.Add(a, uint32(aFh)+uint32(_consts[1])))
	aFj = m.Env.PyDict_SetItem(m, aFi, Le, nL)
	a = m.M
	if aFj < Li {
		aL = by
		aM = nL
		aN = Li
		aO = nK
		goto n
	}
	Lj = *(*int32)(unsafe.Add(a, uint32(nL)))
	if 1073741823 < Lj {
		goto ey
	}
	Lk = Lj + -1
	*(*int32)(unsafe.Add(a, uint32(nL))) = Lk
	if Lk != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, nL)
	a = m.M
ey:
	nN = Fn5680(m, by, Ld)
	a = m.M
	if nN == 0 {
		ay = by
		az = nK
		goto l
	}
	Ll = 0
	aFk = m.G1
	aFl = *(*int32)(unsafe.Add(a, uint32(aFk)+uint32(_consts[1])))
	aFm = m.Env.PyDict_SetItem(m, aFl, Ld, nN)
	a = m.M
	if aFm < Ll {
		aL = by
		aM = nN
		aN = Ll
		aO = nK
		goto n
	}
	Lm = *(*int32)(unsafe.Add(a, uint32(nN)))
	if 1073741823 < Lm {
		goto ez
	}
	Ln = Lm + -1
	*(*int32)(unsafe.Add(a, uint32(nN))) = Ln
	if Ln != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, nN)
	a = m.M
ez:
	nO = Fn5680(m, by, Lc)
	a = m.M
	if nO == 0 {
		ay = by
		az = nK
		goto l
	}
	Lo = 0
	aFn = m.G1
	aFo = *(*int32)(unsafe.Add(a, uint32(aFn)+uint32(_consts[1])))
	aFp = m.Env.PyDict_SetItem(m, aFo, Lc, nO)
	a = m.M
	if Lo <= aFp {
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
	G = Lo
	H = f7
	I = nK
	J = f7
	K = f7
	L = f7
	goto d
qR:
	K7 = 0
	aFa = m.G1
	aFb = *(*int32)(unsafe.Add(a, uint32(aFa)+uint32(_consts[1])))
	aFc = m.Env.PyDict_SetItem(m, aFb, K6, nJ)
	a = m.M
	if !(K7 <= aFc) {
		f6 = 0
		z = e
		A = b
		y = jO
		B = f6
		C = f6
		D = nJ
		E = f6
		F = f6
		G = K7
		H = f6
		I = 58
		J = f6
		K = f6
		L = f6
		goto d
	}
	K8 = *(*int32)(unsafe.Add(a, uint32(nJ)))
	if 1073741823 < K8 {
		goto eA
	}
	K9 = K8 + -1
	*(*int32)(unsafe.Add(a, uint32(nJ))) = K9
	if K9 != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, nJ)
	a = m.M
eA:
	La = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < La {
		goto eB
	}
	Lb = La + -1
	*(*int32)(unsafe.Add(a, uint32(jO))) = Lb
	if Lb != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
eB:
	yv = m.G1
	aFd = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aFd
	aFe = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aFe
	aFf = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aFf
	Bl = 0
	aFg = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[99])))
	by = Fn5679(m, aFg, b+48, 3, Bl, Bl)
	a = m.M
	if by == 0 {
		s = 1
		r = b
		t = 59
		goto b
	}
	Bm = m.G1
	Lc = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[98])))
	Ld = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[97])))
	nK = 59
	Le = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[96])))
	nL = Fn5680(m, by, Le)
	a = m.M
	if nL != 0 {
		goto qT
	}
	Lf = by
	Lg = Bl
	Lh = nK
	goto qS
qU:
	Lp = *(*int32)(unsafe.Add(a, uint32(nO)))
	if 1073741823 < Lp {
		goto eC
	}
	Lq = Lp + -1
	*(*int32)(unsafe.Add(a, uint32(nO))) = Lq
	if Lq != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, nO)
	a = m.M
eC:
	Lr = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < Lr {
		goto eD
	}
	Ls = Lr + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = Ls
	if Ls != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
eD:
	Bn = m.G1
	bAX = *(*int64)(unsafe.Add(a, uint32(Bn)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bAX
	aFq = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[101])))
	Lt = 2
	aFr = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[102])))
	cJ = Fn5679(m, aFq, b+48, Lt, aFr, Lt)
	a = m.M
	if cJ == 0 {
		s = 1
		r = b
		t = 61
		goto b
	}
	Lu = m.G1
	Lv = *(*int32)(unsafe.Add(a, uint32(Lu)+uint32(_consts[103])))
	yw = 61
	Lw = *(*int32)(unsafe.Add(a, uint32(Lu)+uint32(_consts[100])))
	nP = Fn5680(m, cJ, Lw)
	a = m.M
	if nP == 0 {
		ay = cJ
		az = yw
		goto l
	}
	Lx = 0
	aFs = m.G1
	aFt = *(*int32)(unsafe.Add(a, uint32(aFs)+uint32(_consts[1])))
	aFu = m.Env.PyDict_SetItem(m, aFt, Lw, nP)
	a = m.M
	if aFu < Lx {
		aL = cJ
		aM = nP
		aN = Lx
		aO = yw
		goto n
	}
	Ly = *(*int32)(unsafe.Add(a, uint32(nP)))
	if 1073741823 < Ly {
		goto eE
	}
	Lz = Ly + -1
	*(*int32)(unsafe.Add(a, uint32(nP))) = Lz
	if Lz != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, nP)
	a = m.M
eE:
	nQ = Fn5680(m, cJ, Lv)
	a = m.M
	if nQ == 0 {
		ay = cJ
		az = yw
		goto l
	}
	LA = 0
	aFv = m.G1
	aFw = *(*int32)(unsafe.Add(a, uint32(aFv)+uint32(_consts[1])))
	aFx = m.Env.PyDict_SetItem(m, aFw, Lv, nQ)
	a = m.M
	if !(LA <= aFx) {
		f8 = 0
		z = e
		A = b
		y = cJ
		B = f8
		C = f8
		D = nQ
		E = f8
		F = f8
		G = LA
		H = f8
		I = yw
		J = f8
		K = f8
		L = f8
		goto d
	}
	LB = *(*int32)(unsafe.Add(a, uint32(nQ)))
	if 1073741823 < LB {
		goto eF
	}
	LC = LB + -1
	*(*int32)(unsafe.Add(a, uint32(nQ))) = LC
	if LC != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, nQ)
	a = m.M
eF:
	LD = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < LD {
		goto eG
	}
	LE = LD + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = LE
	if LE != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
eG:
	yx = m.G1
	aFy = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aFy
	aFz = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aFz
	aFA = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[106])))
	LF = 2
	aFB = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[107])))
	cK = Fn5679(m, aFA, b+48, LF, aFB, LF)
	a = m.M
	if cK == 0 {
		s = 1
		r = b
		t = 62
		goto b
	}
	LG = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(LG)+uint32(_consts[105])))
	yy = 62
	LI = *(*int32)(unsafe.Add(a, uint32(LG)+uint32(_consts[104])))
	nR = Fn5680(m, cK, LI)
	a = m.M
	if nR == 0 {
		ay = cK
		az = yy
		goto l
	}
	LJ = 0
	aFC = m.G1
	aFD = *(*int32)(unsafe.Add(a, uint32(aFC)+uint32(_consts[1])))
	aFE = m.Env.PyDict_SetItem(m, aFD, LI, nR)
	a = m.M
	if aFE < LJ {
		aL = cK
		aM = nR
		aN = LJ
		aO = yy
		goto n
	}
	LK = *(*int32)(unsafe.Add(a, uint32(nR)))
	if 1073741823 < LK {
		goto eH
	}
	LL = LK + -1
	*(*int32)(unsafe.Add(a, uint32(nR))) = LL
	if LL != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, nR)
	a = m.M
eH:
	nS = Fn5680(m, cK, LH)
	a = m.M
	if nS == 0 {
		ay = cK
		az = yy
		goto l
	}
	LM = 0
	aFF = m.G1
	aFG = *(*int32)(unsafe.Add(a, uint32(aFF)+uint32(_consts[1])))
	aFH = m.Env.PyDict_SetItem(m, aFG, LH, nS)
	a = m.M
	if !(LM <= aFH) {
		f9 = 0
		z = e
		A = b
		y = cK
		B = f9
		C = f9
		D = nS
		E = f9
		F = f9
		G = LM
		H = f9
		I = yy
		J = f9
		K = f9
		L = f9
		goto d
	}
	LN = *(*int32)(unsafe.Add(a, uint32(nS)))
	if 1073741823 < LN {
		goto eI
	}
	LO = LN + -1
	*(*int32)(unsafe.Add(a, uint32(nS))) = LO
	if LO != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, nS)
	a = m.M
eI:
	LP = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < LP {
		goto eJ
	}
	LQ = LP + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = LQ
	if LQ != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
eJ:
	rM = m.G1
	aFI = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aFI
	bAY = *(*int64)(unsafe.Add(a, uint32(rM)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bAY
	aFJ = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aFJ
	aFK = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[111])))
	aFL = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[112])))
	bi = Fn5679(m, aFK, b+48, 4, aFL, 2)
	a = m.M
	if bi == 0 {
		s = 1
		r = b
		t = 63
		goto b
	}
	yz = m.G1
	LR = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[110])))
	LS = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[113])))
	LT = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[109])))
	ga = 63
	LU = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[108])))
	nT = Fn5680(m, bi, LU)
	a = m.M
	if nT == 0 {
		ay = bi
		az = ga
		goto l
	}
	LV = 0
	aFM = m.G1
	aFN = *(*int32)(unsafe.Add(a, uint32(aFM)+uint32(_consts[1])))
	aFO = m.Env.PyDict_SetItem(m, aFN, LU, nT)
	a = m.M
	if aFO < LV {
		aL = bi
		aM = nT
		aN = LV
		aO = ga
		goto n
	}
	LW = *(*int32)(unsafe.Add(a, uint32(nT)))
	if 1073741823 < LW {
		goto eK
	}
	LX = LW + -1
	*(*int32)(unsafe.Add(a, uint32(nT))) = LX
	if LX != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, nT)
	a = m.M
eK:
	nU = Fn5680(m, bi, LT)
	a = m.M
	if nU == 0 {
		ay = bi
		az = ga
		goto l
	}
	LY = 0
	aFP = m.G1
	aFQ = *(*int32)(unsafe.Add(a, uint32(aFP)+uint32(_consts[1])))
	aFR = m.Env.PyDict_SetItem(m, aFQ, LT, nU)
	a = m.M
	if aFR < LY {
		aL = bi
		aM = nU
		aN = LY
		aO = ga
		goto n
	}
	LZ = *(*int32)(unsafe.Add(a, uint32(nU)))
	if 1073741823 < LZ {
		goto eL
	}
	L0 = LZ + -1
	*(*int32)(unsafe.Add(a, uint32(nU))) = L0
	if L0 != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, nU)
	a = m.M
eL:
	nV = Fn5680(m, bi, LS)
	a = m.M
	if nV == 0 {
		ay = bi
		az = ga
		goto l
	}
	L3 = 0
	aFS = m.G1
	aFT = *(*int32)(unsafe.Add(a, uint32(aFS)+uint32(_consts[1])))
	aFU = m.Env.PyDict_SetItem(m, aFT, LS, nV)
	a = m.M
	if aFU < L3 {
		aL = bi
		aM = nV
		aN = L3
		aO = ga
		goto n
	}
	L5 = *(*int32)(unsafe.Add(a, uint32(nV)))
	if 1073741823 < L5 {
		goto eM
	}
	L7 = L5 + -1
	*(*int32)(unsafe.Add(a, uint32(nV))) = L7
	if L7 != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, nV)
	a = m.M
eM:
	nW = Fn5680(m, bi, LR)
	a = m.M
	if nW == 0 {
		ay = bi
		az = ga
		goto l
	}
	Ma = 0
	aFV = m.G1
	aFW = *(*int32)(unsafe.Add(a, uint32(aFV)+uint32(_consts[1])))
	aFX = m.Env.PyDict_SetItem(m, aFW, LR, nW)
	a = m.M
	if !(Ma <= aFX) {
		gb = 0
		z = e
		A = b
		y = bi
		B = gb
		C = gb
		D = nW
		E = gb
		F = gb
		G = Ma
		H = gb
		I = ga
		J = gb
		K = gb
		L = gb
		goto d
	}
	Mb = *(*int32)(unsafe.Add(a, uint32(nW)))
	if 1073741823 < Mb {
		goto eN
	}
	Mc = Mb + -1
	*(*int32)(unsafe.Add(a, uint32(nW))) = Mc
	if Mc != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, nW)
	a = m.M
eN:
	Md = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < Md {
		goto eO
	}
	Me = Md + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = Me
	if Me != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
eO:
	rN = m.G1
	bAZ = *(*int64)(unsafe.Add(a, uint32(rN)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bAZ
	aFY = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aFY
	bA0 = *(*int64)(unsafe.Add(a, uint32(rN)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bA0
	aFZ = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[117])))
	aF0 = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[118])))
	aQ = Fn5679(m, aFZ, b+48, 5, aF0, 2)
	a = m.M
	if aQ == 0 {
		s = 1
		r = b
		t = 64
		goto b
	}
	rO = m.G1
	Mf = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[119])))
	Mg = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[116])))
	Mh = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[115])))
	Mi = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[120])))
	cL = 64
	Mj = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[114])))
	nX = Fn5680(m, aQ, Mj)
	a = m.M
	if nX == 0 {
		ay = aQ
		az = cL
		goto l
	}
	Mk = 0
	aF1 = m.G1
	aF2 = *(*int32)(unsafe.Add(a, uint32(aF1)+uint32(_consts[1])))
	aF3 = m.Env.PyDict_SetItem(m, aF2, Mj, nX)
	a = m.M
	if aF3 < Mk {
		aL = aQ
		aM = nX
		aN = Mk
		aO = cL
		goto n
	}
	Ml = *(*int32)(unsafe.Add(a, uint32(nX)))
	if 1073741823 < Ml {
		goto eP
	}
	Mm = Ml + -1
	*(*int32)(unsafe.Add(a, uint32(nX))) = Mm
	if Mm != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, nX)
	a = m.M
eP:
	nY = Fn5680(m, aQ, Mi)
	a = m.M
	if nY == 0 {
		ay = aQ
		az = cL
		goto l
	}
	Mn = 0
	aF4 = m.G1
	aF5 = *(*int32)(unsafe.Add(a, uint32(aF4)+uint32(_consts[1])))
	aF6 = m.Env.PyDict_SetItem(m, aF5, Mi, nY)
	a = m.M
	if aF6 < Mn {
		aL = aQ
		aM = nY
		aN = Mn
		aO = cL
		goto n
	}
	Mo = *(*int32)(unsafe.Add(a, uint32(nY)))
	if 1073741823 < Mo {
		goto eQ
	}
	Mp = Mo + -1
	*(*int32)(unsafe.Add(a, uint32(nY))) = Mp
	if Mp != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, nY)
	a = m.M
eQ:
	nZ = Fn5680(m, aQ, Mh)
	a = m.M
	if nZ == 0 {
		ay = aQ
		az = cL
		goto l
	}
	Mq = 0
	aF7 = m.G1
	aF8 = *(*int32)(unsafe.Add(a, uint32(aF7)+uint32(_consts[1])))
	aF9 = m.Env.PyDict_SetItem(m, aF8, Mh, nZ)
	a = m.M
	if aF9 < Mq {
		aL = aQ
		aM = nZ
		aN = Mq
		aO = cL
		goto n
	}
	Mr = *(*int32)(unsafe.Add(a, uint32(nZ)))
	if 1073741823 < Mr {
		goto eR
	}
	Ms = Mr + -1
	*(*int32)(unsafe.Add(a, uint32(nZ))) = Ms
	if Ms != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, nZ)
	a = m.M
eR:
	n0 = Fn5680(m, aQ, Mg)
	a = m.M
	if n0 == 0 {
		ay = aQ
		az = cL
		goto l
	}
	Mt = 0
	aGa = m.G1
	aGb = *(*int32)(unsafe.Add(a, uint32(aGa)+uint32(_consts[1])))
	aGc = m.Env.PyDict_SetItem(m, aGb, Mg, n0)
	a = m.M
	if aGc < Mt {
		aL = aQ
		aM = n0
		aN = Mt
		aO = cL
		goto n
	}
	Mu = *(*int32)(unsafe.Add(a, uint32(n0)))
	if 1073741823 < Mu {
		goto eS
	}
	Mv = Mu + -1
	*(*int32)(unsafe.Add(a, uint32(n0))) = Mv
	if Mv != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, n0)
	a = m.M
eS:
	n1 = Fn5680(m, aQ, Mf)
	a = m.M
	if n1 == 0 {
		ay = aQ
		az = cL
		goto l
	}
	Mw = 0
	aGd = m.G1
	aGe = *(*int32)(unsafe.Add(a, uint32(aGd)+uint32(_consts[1])))
	aGf = m.Env.PyDict_SetItem(m, aGe, Mf, n1)
	a = m.M
	if !(Mw <= aGf) {
		gc = 0
		z = e
		A = b
		y = aQ
		B = gc
		C = gc
		D = n1
		E = gc
		F = gc
		G = Mw
		H = gc
		I = cL
		J = gc
		K = gc
		L = gc
		goto d
	}
	Mx = *(*int32)(unsafe.Add(a, uint32(n1)))
	if 1073741823 < Mx {
		goto eT
	}
	My = Mx + -1
	*(*int32)(unsafe.Add(a, uint32(n1))) = My
	if My != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, n1)
	a = m.M
eT:
	Mz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Mz {
		goto eU
	}
	MA = Mz + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = MA
	if MA != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
eU:
	jP = m.G1
	aGg = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aGg
	aGh = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aGh
	aGi = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aGi
	aGj = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aGj
	aGk = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aGk
	aGl = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[126])))
	aGm = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[127])))
	aR = Fn5679(m, aGl, b+48, 5, aGm, 2)
	a = m.M
	if aR == 0 {
		s = 1
		r = b
		t = 71
		goto b
	}
	rP = m.G1
	MB = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[125])))
	MC = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[124])))
	MD = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[123])))
	ME = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[122])))
	cM = 71
	MF = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[121])))
	n2 = Fn5680(m, aR, MF)
	a = m.M
	if n2 == 0 {
		ay = aR
		az = cM
		goto l
	}
	MG = 0
	aGn = m.G1
	aGo = *(*int32)(unsafe.Add(a, uint32(aGn)+uint32(_consts[1])))
	aGp = m.Env.PyDict_SetItem(m, aGo, MF, n2)
	a = m.M
	if aGp < MG {
		aL = aR
		aM = n2
		aN = MG
		aO = cM
		goto n
	}
	MH = *(*int32)(unsafe.Add(a, uint32(n2)))
	if 1073741823 < MH {
		goto eV
	}
	MI = MH + -1
	*(*int32)(unsafe.Add(a, uint32(n2))) = MI
	if MI != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, n2)
	a = m.M
eV:
	n3 = Fn5680(m, aR, ME)
	a = m.M
	if n3 == 0 {
		ay = aR
		az = cM
		goto l
	}
	MJ = 0
	aGq = m.G1
	aGr = *(*int32)(unsafe.Add(a, uint32(aGq)+uint32(_consts[1])))
	aGs = m.Env.PyDict_SetItem(m, aGr, ME, n3)
	a = m.M
	if aGs < MJ {
		aL = aR
		aM = n3
		aN = MJ
		aO = cM
		goto n
	}
	MK = *(*int32)(unsafe.Add(a, uint32(n3)))
	if 1073741823 < MK {
		goto eW
	}
	ML = MK + -1
	*(*int32)(unsafe.Add(a, uint32(n3))) = ML
	if ML != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, n3)
	a = m.M
eW:
	n4 = Fn5680(m, aR, MD)
	a = m.M
	if n4 == 0 {
		ay = aR
		az = cM
		goto l
	}
	MM = 0
	aGt = m.G1
	aGu = *(*int32)(unsafe.Add(a, uint32(aGt)+uint32(_consts[1])))
	aGv = m.Env.PyDict_SetItem(m, aGu, MD, n4)
	a = m.M
	if aGv < MM {
		aL = aR
		aM = n4
		aN = MM
		aO = cM
		goto n
	}
	MN = *(*int32)(unsafe.Add(a, uint32(n4)))
	if 1073741823 < MN {
		goto eX
	}
	MO = MN + -1
	*(*int32)(unsafe.Add(a, uint32(n4))) = MO
	if MO != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, n4)
	a = m.M
eX:
	n5 = Fn5680(m, aR, MC)
	a = m.M
	if n5 == 0 {
		ay = aR
		az = cM
		goto l
	}
	MP = 0
	aGw = m.G1
	aGx = *(*int32)(unsafe.Add(a, uint32(aGw)+uint32(_consts[1])))
	aGy = m.Env.PyDict_SetItem(m, aGx, MC, n5)
	a = m.M
	if aGy < MP {
		aL = aR
		aM = n5
		aN = MP
		aO = cM
		goto n
	}
	MQ = *(*int32)(unsafe.Add(a, uint32(n5)))
	if 1073741823 < MQ {
		goto eY
	}
	MR = MQ + -1
	*(*int32)(unsafe.Add(a, uint32(n5))) = MR
	if MR != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, n5)
	a = m.M
eY:
	n6 = Fn5680(m, aR, MB)
	a = m.M
	if n6 == 0 {
		ay = aR
		az = cM
		goto l
	}
	MS = 0
	aGz = m.G1
	aGA = *(*int32)(unsafe.Add(a, uint32(aGz)+uint32(_consts[1])))
	aGB = m.Env.PyDict_SetItem(m, aGA, MB, n6)
	a = m.M
	if !(MS <= aGB) {
		gd = 0
		z = e
		A = b
		y = aR
		B = gd
		C = gd
		D = n6
		E = gd
		F = gd
		G = MS
		H = gd
		I = cM
		J = gd
		K = gd
		L = gd
		goto d
	}
	MT = *(*int32)(unsafe.Add(a, uint32(n6)))
	if 1073741823 < MT {
		goto eZ
	}
	MU = MT + -1
	*(*int32)(unsafe.Add(a, uint32(n6))) = MU
	if MU != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, n6)
	a = m.M
eZ:
	MV = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < MV {
		goto e0
	}
	MW = MV + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = MW
	if MW != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
e0:
	Bo = m.G1
	aGC = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aGC
	aGD = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[129])))
	aGE = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[130])))
	jQ = Fn5679(m, aGD, b+48, 1, aGE, 2)
	a = m.M
	if jQ == 0 {
		s = 1
		r = b
		t = 72
		goto b
	}
	MX = 72
	aGF = m.G1
	MY = *(*int32)(unsafe.Add(a, uint32(aGF)+uint32(_consts[128])))
	n7 = Fn5680(m, jQ, MY)
	a = m.M
	if n7 == 0 {
		ay = jQ
		az = MX
		goto l
	}
	MZ = 0
	aGG = m.G1
	aGH = *(*int32)(unsafe.Add(a, uint32(aGG)+uint32(_consts[1])))
	aGI = m.Env.PyDict_SetItem(m, aGH, MY, n7)
	a = m.M
	if !(MZ <= aGI) {
		ge = 0
		z = e
		A = b
		y = jQ
		B = ge
		C = ge
		D = n7
		E = ge
		F = ge
		G = MZ
		H = ge
		I = MX
		J = ge
		K = ge
		L = ge
		goto d
	}
	M0 = *(*int32)(unsafe.Add(a, uint32(n7)))
	if 1073741823 < M0 {
		goto e1
	}
	M1 = M0 + -1
	*(*int32)(unsafe.Add(a, uint32(n7))) = M1
	if M1 != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, n7)
	a = m.M
e1:
	M2 = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < M2 {
		goto e2
	}
	M3 = M2 + -1
	*(*int32)(unsafe.Add(a, uint32(jQ))) = M3
	if M3 != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, jQ)
	a = m.M
e2:
	Bp = m.G1
	aGJ = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aGJ
	aGK = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[132])))
	aGL = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[133])))
	jR = Fn5679(m, aGK, b+48, 1, aGL, 2)
	a = m.M
	if jR == 0 {
		s = 1
		r = b
		t = 73
		goto b
	}
	M4 = 73
	aGM = m.G1
	M5 = *(*int32)(unsafe.Add(a, uint32(aGM)+uint32(_consts[131])))
	n8 = Fn5680(m, jR, M5)
	a = m.M
	if n8 == 0 {
		ay = jR
		az = M4
		goto l
	}
	M6 = 0
	aGN = m.G1
	aGO = *(*int32)(unsafe.Add(a, uint32(aGN)+uint32(_consts[1])))
	aGP = m.Env.PyDict_SetItem(m, aGO, M5, n8)
	a = m.M
	if !(M6 <= aGP) {
		gf = 0
		z = e
		A = b
		y = jR
		B = gf
		C = gf
		D = n8
		E = gf
		F = gf
		G = M6
		H = gf
		I = M4
		J = gf
		K = gf
		L = gf
		goto d
	}
	M7 = *(*int32)(unsafe.Add(a, uint32(n8)))
	if 1073741823 < M7 {
		goto e3
	}
	M8 = M7 + -1
	*(*int32)(unsafe.Add(a, uint32(n8))) = M8
	if M8 != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, n8)
	a = m.M
e3:
	M9 = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < M9 {
		goto e4
	}
	Na = M9 + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = Na
	if Na != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
e4:
	n9 = m.G1
	aGQ = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aGQ
	aGR = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aGR
	aGS = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aGS
	aGT = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aGT
	aGU = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[31])))
	aGV = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[138])))
	bj = Fn5679(m, aGU, b+48, 4, aGV, 2)
	a = m.M
	if bj == 0 {
		s = 1
		r = b
		t = 74
		goto b
	}
	yA = m.G1
	Nb = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[137])))
	Nc = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[136])))
	Nd = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[135])))
	gg = 74
	Ne = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[134])))
	oa = Fn5680(m, bj, Ne)
	a = m.M
	if oa == 0 {
		ay = bj
		az = gg
		goto l
	}
	Nf = 0
	aGW = m.G1
	aGX = *(*int32)(unsafe.Add(a, uint32(aGW)+uint32(_consts[1])))
	aGY = m.Env.PyDict_SetItem(m, aGX, Ne, oa)
	a = m.M
	if aGY < Nf {
		aL = bj
		aM = oa
		aN = Nf
		aO = gg
		goto n
	}
	Ng = *(*int32)(unsafe.Add(a, uint32(oa)))
	if 1073741823 < Ng {
		goto e5
	}
	Nh = Ng + -1
	*(*int32)(unsafe.Add(a, uint32(oa))) = Nh
	if Nh != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, oa)
	a = m.M
e5:
	ob = Fn5680(m, bj, Nd)
	a = m.M
	if ob == 0 {
		ay = bj
		az = gg
		goto l
	}
	Ni = 0
	aGZ = m.G1
	aG0 = *(*int32)(unsafe.Add(a, uint32(aGZ)+uint32(_consts[1])))
	aG1 = m.Env.PyDict_SetItem(m, aG0, Nd, ob)
	a = m.M
	if aG1 < Ni {
		aL = bj
		aM = ob
		aN = Ni
		aO = gg
		goto n
	}
	Nj = *(*int32)(unsafe.Add(a, uint32(ob)))
	if 1073741823 < Nj {
		goto e6
	}
	Nk = Nj + -1
	*(*int32)(unsafe.Add(a, uint32(ob))) = Nk
	if Nk != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, ob)
	a = m.M
e6:
	oc = Fn5680(m, bj, Nc)
	a = m.M
	if oc == 0 {
		aw = bj
		ax = gg
		goto k
	}
	Nl = 0
	aG2 = m.G1
	aG3 = *(*int32)(unsafe.Add(a, uint32(aG2)+uint32(_consts[1])))
	aG4 = m.Env.PyDict_SetItem(m, aG3, Nc, oc)
	a = m.M
	if !(Nl <= aG4) {
		gh = 0
		z = e
		A = b
		y = bj
		B = gh
		C = gh
		D = oc
		E = gh
		F = gh
		G = Nl
		H = gh
		I = gg
		J = gh
		K = gh
		L = gh
		goto d
	}
	Nm = *(*int32)(unsafe.Add(a, uint32(oc)))
	if 1073741823 < Nm {
		goto e7
	}
	Nn = Nm + -1
	*(*int32)(unsafe.Add(a, uint32(oc))) = Nn
	if Nn != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, oc)
	a = m.M
e7:
	od = Fn5680(m, bj, Nb)
	a = m.M
	if od == 0 {
		aw = bj
		ax = gg
		goto k
	}
	No = 0
	aG5 = m.G1
	aG6 = *(*int32)(unsafe.Add(a, uint32(aG5)+uint32(_consts[1])))
	aG7 = m.Env.PyDict_SetItem(m, aG6, Nb, od)
	a = m.M
	if !(No <= aG7) {
		gi = 0
		z = e
		A = b
		y = bj
		B = gi
		C = gi
		D = od
		E = gi
		F = gi
		G = No
		H = gi
		I = gg
		J = gi
		K = gi
		L = gi
		goto d
	}
	Np = *(*int32)(unsafe.Add(a, uint32(od)))
	if 1073741823 < Np {
		goto e8
	}
	Nq = Np + -1
	*(*int32)(unsafe.Add(a, uint32(od))) = Nq
	if Nq != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, od)
	a = m.M
e8:
	Nr = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Nr {
		goto e9
	}
	Ns = Nr + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = Ns
	if Ns != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
e9:
	gj = m.G1
	aG8 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG8
	aG9 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG9
	aHa = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aHa
	aHb = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aHb
	aHc = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aHc
	aHd = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aHd
	aHe = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[145])))
	aHf = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[146])))
	oe = Fn5679(m, aHe, b+48, 6, aHf, 1)
	a = m.M
	if oe == 0 {
		s = 1
		r = b
		t = 80
		goto b
	}
	of = m.G1
	aHg = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aHg
	aHh = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aHh
	aHi = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aHi
	aHj = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aHj
	aHk = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aHk
	aHl = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aHl
	Bq = 0
qV:
	Nt = *(*int32)(unsafe.Add(a, uint32(b+48+Bq)))
	og = Fn5680(m, oe, Nt)
	a = m.M
	if og == 0 {
		goto eh
	}
	aHm = m.G1
	aHn = *(*int32)(unsafe.Add(a, uint32(aHm)+uint32(_consts[1])))
	aHo = m.Env.PyDict_SetItem(m, aHn, Nt, og)
	a = m.M
	if aHo < 0 {
		goto eh
	}
	Nu = *(*int32)(unsafe.Add(a, uint32(og)))
	if 1073741823 < Nu {
		goto fa
	}
	Nv = Nu + -1
	*(*int32)(unsafe.Add(a, uint32(og))) = Nv
	if Nv != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, og)
	a = m.M
fa:
	Nw = Bq + 4
	if Nw != 24 {
		Bq = Nw
		goto qV
	}
	Nx = *(*int32)(unsafe.Add(a, uint32(oe)))
	if 1073741823 < Nx {
		goto fb
	}
	Ny = Nx + -1
	*(*int32)(unsafe.Add(a, uint32(oe))) = Ny
	if Ny != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, oe)
	a = m.M
fb:
	Br = m.G1
	bA1 = *(*int64)(unsafe.Add(a, uint32(Br)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bA1
	aHp = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[148])))
	aHq = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[149])))
	cN = Fn5679(m, aHp, b+48, 2, aHq, 1)
	a = m.M
	if cN == 0 {
		s = 1
		r = b
		t = 81
		goto b
	}
	Nz = m.G1
	NA = *(*int32)(unsafe.Add(a, uint32(Nz)+uint32(_consts[150])))
	yB = 81
	NB = *(*int32)(unsafe.Add(a, uint32(Nz)+uint32(_consts[147])))
	oh = Fn5680(m, cN, NB)
	a = m.M
	if oh == 0 {
		aw = cN
		ax = yB
		goto k
	}
	NC = 0
	aHr = m.G1
	aHs = *(*int32)(unsafe.Add(a, uint32(aHr)+uint32(_consts[1])))
	aHt = m.Env.PyDict_SetItem(m, aHs, NB, oh)
	a = m.M
	if !(NC <= aHt) {
		gk = 0
		z = e
		A = b
		y = cN
		B = gk
		C = gk
		D = oh
		E = gk
		F = gk
		G = NC
		H = gk
		I = yB
		J = gk
		K = gk
		L = gk
		goto d
	}
	ND = *(*int32)(unsafe.Add(a, uint32(oh)))
	if 1073741823 < ND {
		goto fc
	}
	NE = ND + -1
	*(*int32)(unsafe.Add(a, uint32(oh))) = NE
	if NE != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, oh)
	a = m.M
fc:
	oi = Fn5680(m, cN, NA)
	a = m.M
	if oi == 0 {
		aw = cN
		ax = yB
		goto k
	}
	NF = 0
	aHu = m.G1
	aHv = *(*int32)(unsafe.Add(a, uint32(aHu)+uint32(_consts[1])))
	aHw = m.Env.PyDict_SetItem(m, aHv, NA, oi)
	a = m.M
	if !(NF <= aHw) {
		gl = 0
		z = e
		A = b
		y = cN
		B = gl
		C = gl
		D = oi
		E = gl
		F = gl
		G = NF
		H = gl
		I = yB
		J = gl
		K = gl
		L = gl
		goto d
	}
	NG = *(*int32)(unsafe.Add(a, uint32(oi)))
	if 1073741823 < NG {
		goto fd
	}
	NH = NG + -1
	*(*int32)(unsafe.Add(a, uint32(oi))) = NH
	if NH != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, oi)
	a = m.M
fd:
	NI = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < NI {
		goto fe
	}
	NJ = NI + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = NJ
	if NJ != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
fe:
	Bs = m.G1
	aHx = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aHx
	aHy = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[152])))
	NK = 1
	aHz = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[153])))
	jS = Fn5679(m, aHy, b+48, NK, aHz, NK)
	a = m.M
	if jS == 0 {
		s = 1
		r = b
		t = 82
		goto b
	}
	NL = 82
	aHA = m.G1
	NM = *(*int32)(unsafe.Add(a, uint32(aHA)+uint32(_consts[151])))
	oj = Fn5680(m, jS, NM)
	a = m.M
	if oj == 0 {
		aw = jS
		ax = NL
		goto k
	}
	NN = 0
	aHB = m.G1
	aHC = *(*int32)(unsafe.Add(a, uint32(aHB)+uint32(_consts[1])))
	aHD = m.Env.PyDict_SetItem(m, aHC, NM, oj)
	a = m.M
	if !(NN <= aHD) {
		gm = 0
		z = e
		A = b
		y = jS
		B = gm
		C = gm
		D = oj
		E = gm
		F = gm
		G = NN
		H = gm
		I = NL
		J = gm
		K = gm
		L = gm
		goto d
	}
	NO = *(*int32)(unsafe.Add(a, uint32(oj)))
	if 1073741823 < NO {
		goto ff
	}
	NP = NO + -1
	*(*int32)(unsafe.Add(a, uint32(oj))) = NP
	if NP != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, oj)
	a = m.M
ff:
	NQ = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < NQ {
		goto fg
	}
	NR = NQ + -1
	*(*int32)(unsafe.Add(a, uint32(jS))) = NR
	if NR != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
fg:
	yC = m.G1
	aHE = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aHE
	aHF = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aHF
	aHG = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[156])))
	aHH = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[157])))
	cO = Fn5679(m, aHG, b+48, 2, aHH, 1)
	a = m.M
	if cO == 0 {
		s = 1
		r = b
		t = 83
		goto b
	}
	NS = m.G1
	NT = *(*int32)(unsafe.Add(a, uint32(NS)+uint32(_consts[155])))
	yD = 83
	NU = *(*int32)(unsafe.Add(a, uint32(NS)+uint32(_consts[154])))
	ok = Fn5680(m, cO, NU)
	a = m.M
	if ok == 0 {
		aw = cO
		ax = yD
		goto k
	}
	NV = 0
	aHI = m.G1
	aHJ = *(*int32)(unsafe.Add(a, uint32(aHI)+uint32(_consts[1])))
	aHK = m.Env.PyDict_SetItem(m, aHJ, NU, ok)
	a = m.M
	if !(NV <= aHK) {
		gn = 0
		z = e
		A = b
		y = cO
		B = gn
		C = gn
		D = ok
		E = gn
		F = gn
		G = NV
		H = gn
		I = yD
		J = gn
		K = gn
		L = gn
		goto d
	}
	NW = *(*int32)(unsafe.Add(a, uint32(ok)))
	if 1073741823 < NW {
		goto fh
	}
	NX = NW + -1
	*(*int32)(unsafe.Add(a, uint32(ok))) = NX
	if NX != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, ok)
	a = m.M
fh:
	ol = Fn5680(m, cO, NT)
	a = m.M
	if ol == 0 {
		aw = cO
		ax = yD
		goto k
	}
	NY = 0
	aHL = m.G1
	aHM = *(*int32)(unsafe.Add(a, uint32(aHL)+uint32(_consts[1])))
	aHN = m.Env.PyDict_SetItem(m, aHM, NT, ol)
	a = m.M
	if !(NY <= aHN) {
		gp = 0
		z = e
		A = b
		y = cO
		B = gp
		C = gp
		D = ol
		E = gp
		F = gp
		G = NY
		H = gp
		I = yD
		J = gp
		K = gp
		L = gp
		goto d
	}
	NZ = *(*int32)(unsafe.Add(a, uint32(ol)))
	if 1073741823 < NZ {
		goto fi
	}
	N0 = NZ + -1
	*(*int32)(unsafe.Add(a, uint32(ol))) = N0
	if N0 != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, ol)
	a = m.M
fi:
	N1 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < N1 {
		goto fj
	}
	N2 = N1 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = N2
	if N2 != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
fj:
	yE = m.G1
	aHO = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aHO
	aHP = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aHP
	aHQ = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[160])))
	aHR = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[161])))
	cP = Fn5679(m, aHQ, b+48, 2, aHR, 1)
	a = m.M
	if cP == 0 {
		s = 1
		r = b
		t = 84
		goto b
	}
	N3 = m.G1
	N4 = *(*int32)(unsafe.Add(a, uint32(N3)+uint32(_consts[159])))
	yF = 84
	N5 = *(*int32)(unsafe.Add(a, uint32(N3)+uint32(_consts[158])))
	om = Fn5680(m, cP, N5)
	a = m.M
	if om == 0 {
		aw = cP
		ax = yF
		goto k
	}
	N6 = 0
	aHS = m.G1
	aHT = *(*int32)(unsafe.Add(a, uint32(aHS)+uint32(_consts[1])))
	aHU = m.Env.PyDict_SetItem(m, aHT, N5, om)
	a = m.M
	if !(N6 <= aHU) {
		gq = 0
		z = e
		A = b
		y = cP
		B = gq
		C = gq
		D = om
		E = gq
		F = gq
		G = N6
		H = gq
		I = yF
		J = gq
		K = gq
		L = gq
		goto d
	}
	N7 = *(*int32)(unsafe.Add(a, uint32(om)))
	if 1073741823 < N7 {
		goto fk
	}
	N8 = N7 + -1
	*(*int32)(unsafe.Add(a, uint32(om))) = N8
	if N8 != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, om)
	a = m.M
fk:
	on = Fn5680(m, cP, N4)
	a = m.M
	if on == 0 {
		aw = cP
		ax = yF
		goto k
	}
	N9 = 0
	aHV = m.G1
	aHW = *(*int32)(unsafe.Add(a, uint32(aHV)+uint32(_consts[1])))
	aHX = m.Env.PyDict_SetItem(m, aHW, N4, on)
	a = m.M
	if !(N9 <= aHX) {
		gr = 0
		z = e
		A = b
		y = cP
		B = gr
		C = gr
		D = on
		E = gr
		F = gr
		G = N9
		H = gr
		I = yF
		J = gr
		K = gr
		L = gr
		goto d
	}
	Oa = *(*int32)(unsafe.Add(a, uint32(on)))
	if 1073741823 < Oa {
		goto fl
	}
	Ob = Oa + -1
	*(*int32)(unsafe.Add(a, uint32(on))) = Ob
	if Ob != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, on)
	a = m.M
fl:
	Oc = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < Oc {
		goto fm
	}
	Od = Oc + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = Od
	if Od != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
fm:
	bL = m.G1
	bA2 = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bA2
	bA3 = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA3
	bA4 = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA4
	aHY = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aHY
	aHZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aHZ
	aH0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH0
	aH1 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH1
	aH2 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH2
	aH3 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH3
	aH4 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH4
	aH5 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[139])))
	aH6 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[172])))
	oo = Fn5679(m, aH5, b+48, 13, aH6, 1)
	a = m.M
	if oo == 0 {
		s = 1
		r = b
		t = 88
		goto b
	}
	cQ = m.G1
	bA5 = *(*int64)(unsafe.Add(a, uint32(cQ)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bA5
	bA6 = *(*int64)(unsafe.Add(a, uint32(cQ)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA6
	bA7 = *(*int64)(unsafe.Add(a, uint32(cQ)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA7
	aH7 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH7
	aH8 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH8
	aH9 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH9
	aIa = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aIa
	aIb = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aIb
	aIc = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aIc
	aId = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aId
	Bt = 0
qW:
	Oe = *(*int32)(unsafe.Add(a, uint32(b+48+Bt)))
	op = Fn5680(m, oo, Oe)
	a = m.M
	if op == 0 {
		goto eg
	}
	aIe = m.G1
	aIf = *(*int32)(unsafe.Add(a, uint32(aIe)+uint32(_consts[1])))
	aIg = m.Env.PyDict_SetItem(m, aIf, Oe, op)
	a = m.M
	if aIg < 0 {
		goto eg
	}
	Of = *(*int32)(unsafe.Add(a, uint32(op)))
	if 1073741823 < Of {
		goto fn
	}
	Og = Of + -1
	*(*int32)(unsafe.Add(a, uint32(op))) = Og
	if Og != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, op)
	a = m.M
fn:
	Oh = Bt + 4
	if Oh != 52 {
		Bt = Oh
		goto qW
	}
	Oi = *(*int32)(unsafe.Add(a, uint32(oo)))
	if 1073741823 < Oi {
		goto fo
	}
	Oj = Oi + -1
	*(*int32)(unsafe.Add(a, uint32(oo))) = Oj
	if Oj != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, oo)
	a = m.M
fo:
	Bu = m.G1
	aIh = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aIh
	aIi = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[174])))
	Ok = 1
	aIj = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[175])))
	jT = Fn5679(m, aIi, b+48, Ok, aIj, Ok)
	a = m.M
	if jT == 0 {
		s = 1
		r = b
		t = 103
		goto b
	}
	Ol = 103
	aIk = m.G1
	Om = *(*int32)(unsafe.Add(a, uint32(aIk)+uint32(_consts[173])))
	oq = Fn5680(m, jT, Om)
	a = m.M
	if oq == 0 {
		aw = jT
		ax = Ol
		goto k
	}
	On = 0
	aIl = m.G1
	aIm = *(*int32)(unsafe.Add(a, uint32(aIl)+uint32(_consts[1])))
	aIn = m.Env.PyDict_SetItem(m, aIm, Om, oq)
	a = m.M
	if !(On <= aIn) {
		gs = 0
		z = e
		A = b
		y = jT
		B = gs
		C = gs
		D = oq
		E = gs
		F = gs
		G = On
		H = gs
		I = Ol
		J = gs
		K = gs
		L = gs
		goto d
	}
	Oo = *(*int32)(unsafe.Add(a, uint32(oq)))
	if 1073741823 < Oo {
		goto fp
	}
	Op = Oo + -1
	*(*int32)(unsafe.Add(a, uint32(oq))) = Op
	if Op != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, oq)
	a = m.M
fp:
	Oq = *(*int32)(unsafe.Add(a, uint32(jT)))
	if 1073741823 < Oq {
		goto fq
	}
	Or = Oq + -1
	*(*int32)(unsafe.Add(a, uint32(jT))) = Or
	if Or != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, jT)
	a = m.M
fq:
	or = m.G1
	aIo = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aIo
	bA8 = *(*int64)(unsafe.Add(a, uint32(or)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bA8
	aIp = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aIp
	aIq = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aIq
	aIr = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[180])))
	aIs = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[181])))
	aS = Fn5679(m, aIr, b+48, 5, aIs, 1)
	a = m.M
	if aS == 0 {
		s = 1
		r = b
		t = 104
		goto b
	}
	rQ = m.G1
	Os = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[179])))
	Ot = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[178])))
	Ou = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[182])))
	Ov = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[177])))
	cR = 104
	Ow = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[176])))
	os = Fn5680(m, aS, Ow)
	a = m.M
	if os == 0 {
		aw = aS
		ax = cR
		goto k
	}
	Ox = 0
	aIt = m.G1
	aIu = *(*int32)(unsafe.Add(a, uint32(aIt)+uint32(_consts[1])))
	aIv = m.Env.PyDict_SetItem(m, aIu, Ow, os)
	a = m.M
	if !(Ox <= aIv) {
		gt = 0
		z = e
		A = b
		y = aS
		B = gt
		C = gt
		D = os
		E = gt
		F = gt
		G = Ox
		H = gt
		I = cR
		J = gt
		K = gt
		L = gt
		goto d
	}
	Oy = *(*int32)(unsafe.Add(a, uint32(os)))
	if 1073741823 < Oy {
		goto fr
	}
	Oz = Oy + -1
	*(*int32)(unsafe.Add(a, uint32(os))) = Oz
	if Oz != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, os)
	a = m.M
fr:
	ot = Fn5680(m, aS, Ov)
	a = m.M
	if ot == 0 {
		aw = aS
		ax = cR
		goto k
	}
	OA = 0
	aIw = m.G1
	aIx = *(*int32)(unsafe.Add(a, uint32(aIw)+uint32(_consts[1])))
	aIy = m.Env.PyDict_SetItem(m, aIx, Ov, ot)
	a = m.M
	if !(OA <= aIy) {
		gu = 0
		z = e
		A = b
		y = aS
		B = gu
		C = gu
		D = ot
		E = gu
		F = gu
		G = OA
		H = gu
		I = cR
		J = gu
		K = gu
		L = gu
		goto d
	}
	OB = *(*int32)(unsafe.Add(a, uint32(ot)))
	if 1073741823 < OB {
		goto fs
	}
	OC = OB + -1
	*(*int32)(unsafe.Add(a, uint32(ot))) = OC
	if OC != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, ot)
	a = m.M
fs:
	ou = Fn5680(m, aS, Ou)
	a = m.M
	if ou == 0 {
		aw = aS
		ax = cR
		goto k
	}
	OD = 0
	aIz = m.G1
	aIA = *(*int32)(unsafe.Add(a, uint32(aIz)+uint32(_consts[1])))
	aIB = m.Env.PyDict_SetItem(m, aIA, Ou, ou)
	a = m.M
	if !(OD <= aIB) {
		gv = 0
		z = e
		A = b
		y = aS
		B = gv
		C = gv
		D = ou
		E = gv
		F = gv
		G = OD
		H = gv
		I = cR
		J = gv
		K = gv
		L = gv
		goto d
	}
	OE = *(*int32)(unsafe.Add(a, uint32(ou)))
	if 1073741823 < OE {
		goto ft
	}
	OF = OE + -1
	*(*int32)(unsafe.Add(a, uint32(ou))) = OF
	if OF != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, ou)
	a = m.M
ft:
	ov = Fn5680(m, aS, Ot)
	a = m.M
	if ov == 0 {
		aw = aS
		ax = cR
		goto k
	}
	OG = 0
	aIC = m.G1
	aID = *(*int32)(unsafe.Add(a, uint32(aIC)+uint32(_consts[1])))
	aIE = m.Env.PyDict_SetItem(m, aID, Ot, ov)
	a = m.M
	if !(OG <= aIE) {
		gw = 0
		z = e
		A = b
		y = aS
		B = gw
		C = gw
		D = ov
		E = gw
		F = gw
		G = OG
		H = gw
		I = cR
		J = gw
		K = gw
		L = gw
		goto d
	}
	OH = *(*int32)(unsafe.Add(a, uint32(ov)))
	if 1073741823 < OH {
		goto fu
	}
	OI = OH + -1
	*(*int32)(unsafe.Add(a, uint32(ov))) = OI
	if OI != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, ov)
	a = m.M
fu:
	ow = Fn5680(m, aS, Os)
	a = m.M
	if ow == 0 {
		aw = aS
		ax = cR
		goto k
	}
	OJ = 0
	aIF = m.G1
	aIG = *(*int32)(unsafe.Add(a, uint32(aIF)+uint32(_consts[1])))
	aIH = m.Env.PyDict_SetItem(m, aIG, Os, ow)
	a = m.M
	if !(OJ <= aIH) {
		gx = 0
		z = e
		A = b
		y = aS
		B = gx
		C = gx
		D = ow
		E = gx
		F = gx
		G = OJ
		H = gx
		I = cR
		J = gx
		K = gx
		L = gx
		goto d
	}
	OK = *(*int32)(unsafe.Add(a, uint32(ow)))
	if 1073741823 < OK {
		goto fv
	}
	OL = OK + -1
	*(*int32)(unsafe.Add(a, uint32(ow))) = OL
	if OL != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, ow)
	a = m.M
fv:
	OM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < OM {
		goto fw
	}
	ON = OM + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ON
	if ON != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
fw:
	Bv = m.G1
	aII = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aII
	aIJ = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[184])))
	OO = 1
	aIK = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[185])))
	jU = Fn5679(m, aIJ, b+48, OO, aIK, OO)
	a = m.M
	if jU == 0 {
		s = 1
		r = b
		t = 111
		goto b
	}
	OP = 111
	aIL = m.G1
	OQ = *(*int32)(unsafe.Add(a, uint32(aIL)+uint32(_consts[183])))
	ox = Fn5680(m, jU, OQ)
	a = m.M
	if ox == 0 {
		aw = jU
		ax = OP
		goto k
	}
	OR = 0
	aIM = m.G1
	aIN = *(*int32)(unsafe.Add(a, uint32(aIM)+uint32(_consts[1])))
	aIO = m.Env.PyDict_SetItem(m, aIN, OQ, ox)
	a = m.M
	if !(OR <= aIO) {
		gy = 0
		z = e
		A = b
		y = jU
		B = gy
		C = gy
		D = ox
		E = gy
		F = gy
		G = OR
		H = gy
		I = OP
		J = gy
		K = gy
		L = gy
		goto d
	}
	OS = *(*int32)(unsafe.Add(a, uint32(ox)))
	if 1073741823 < OS {
		goto fx
	}
	OT = OS + -1
	*(*int32)(unsafe.Add(a, uint32(ox))) = OT
	if OT != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, ox)
	a = m.M
fx:
	OU = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < OU {
		goto fy
	}
	OV = OU + -1
	*(*int32)(unsafe.Add(a, uint32(jU))) = OV
	if OV != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, jU)
	a = m.M
fy:
	rR = m.G1
	aIP = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aIP
	aIQ = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aIQ
	aIR = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aIR
	aIS = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[189])))
	aIT = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[190])))
	bz = Fn5679(m, aIS, b+48, 3, aIT, 1)
	a = m.M
	if bz == 0 {
		s = 1
		r = b
		t = 112
		goto b
	}
	Bw = m.G1
	OW = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[188])))
	OX = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[187])))
	oy = 112
	OY = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[186])))
	oz = Fn5680(m, bz, OY)
	a = m.M
	if oz == 0 {
		aw = bz
		ax = oy
		goto k
	}
	OZ = 0
	aIU = m.G1
	aIV = *(*int32)(unsafe.Add(a, uint32(aIU)+uint32(_consts[1])))
	aIW = m.Env.PyDict_SetItem(m, aIV, OY, oz)
	a = m.M
	if !(OZ <= aIW) {
		gz = 0
		z = e
		A = b
		y = bz
		B = gz
		C = gz
		D = oz
		E = gz
		F = gz
		G = OZ
		H = gz
		I = oy
		J = gz
		K = gz
		L = gz
		goto d
	}
	O0 = *(*int32)(unsafe.Add(a, uint32(oz)))
	if 1073741823 < O0 {
		goto fz
	}
	O1 = O0 + -1
	*(*int32)(unsafe.Add(a, uint32(oz))) = O1
	if O1 != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, oz)
	a = m.M
fz:
	oA = Fn5680(m, bz, OX)
	a = m.M
	if oA == 0 {
		aw = bz
		ax = oy
		goto k
	}
	O2 = 0
	aIX = m.G1
	aIY = *(*int32)(unsafe.Add(a, uint32(aIX)+uint32(_consts[1])))
	aIZ = m.Env.PyDict_SetItem(m, aIY, OX, oA)
	a = m.M
	if !(O2 <= aIZ) {
		gA = 0
		z = e
		A = b
		y = bz
		B = gA
		C = gA
		D = oA
		E = gA
		F = gA
		G = O2
		H = gA
		I = oy
		J = gA
		K = gA
		L = gA
		goto d
	}
	O3 = *(*int32)(unsafe.Add(a, uint32(oA)))
	if 1073741823 < O3 {
		goto fA
	}
	O4 = O3 + -1
	*(*int32)(unsafe.Add(a, uint32(oA))) = O4
	if O4 != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, oA)
	a = m.M
fA:
	oB = Fn5680(m, bz, OW)
	a = m.M
	if oB == 0 {
		aw = bz
		ax = oy
		goto k
	}
	O5 = 0
	aI0 = m.G1
	aI1 = *(*int32)(unsafe.Add(a, uint32(aI0)+uint32(_consts[1])))
	aI2 = m.Env.PyDict_SetItem(m, aI1, OW, oB)
	a = m.M
	if !(O5 <= aI2) {
		gB = 0
		z = e
		A = b
		y = bz
		B = gB
		C = gB
		D = oB
		E = gB
		F = gB
		G = O5
		H = gB
		I = oy
		J = gB
		K = gB
		L = gB
		goto d
	}
	O6 = *(*int32)(unsafe.Add(a, uint32(oB)))
	if 1073741823 < O6 {
		goto fB
	}
	O7 = O6 + -1
	*(*int32)(unsafe.Add(a, uint32(oB))) = O7
	if O7 != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, oB)
	a = m.M
fB:
	O8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < O8 {
		goto fC
	}
	O9 = O8 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = O9
	if O9 != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
fC:
	Bx = m.G1
	bA9 = *(*int64)(unsafe.Add(a, uint32(Bx)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bA9
	aI3 = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[192])))
	aI4 = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[193])))
	cS = Fn5679(m, aI3, b+48, 2, aI4, 1)
	a = m.M
	if cS == 0 {
		s = 1
		r = b
		t = 113
		goto b
	}
	Pa = m.G1
	Pb = *(*int32)(unsafe.Add(a, uint32(Pa)+uint32(_consts[194])))
	yG = 113
	Pc = *(*int32)(unsafe.Add(a, uint32(Pa)+uint32(_consts[191])))
	oC = Fn5680(m, cS, Pc)
	a = m.M
	if oC == 0 {
		aw = cS
		ax = yG
		goto k
	}
	Pd = 0
	aI5 = m.G1
	aI6 = *(*int32)(unsafe.Add(a, uint32(aI5)+uint32(_consts[1])))
	aI7 = m.Env.PyDict_SetItem(m, aI6, Pc, oC)
	a = m.M
	if !(Pd <= aI7) {
		gC = 0
		z = e
		A = b
		y = cS
		B = gC
		C = gC
		D = oC
		E = gC
		F = gC
		G = Pd
		H = gC
		I = yG
		J = gC
		K = gC
		L = gC
		goto d
	}
	Pe = *(*int32)(unsafe.Add(a, uint32(oC)))
	if 1073741823 < Pe {
		goto fD
	}
	Pf = Pe + -1
	*(*int32)(unsafe.Add(a, uint32(oC))) = Pf
	if Pf != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, oC)
	a = m.M
fD:
	oD = Fn5680(m, cS, Pb)
	a = m.M
	if oD == 0 {
		aw = cS
		ax = yG
		goto k
	}
	Pg = 0
	aI8 = m.G1
	aI9 = *(*int32)(unsafe.Add(a, uint32(aI8)+uint32(_consts[1])))
	aJa = m.Env.PyDict_SetItem(m, aI9, Pb, oD)
	a = m.M
	if !(Pg <= aJa) {
		gD = 0
		z = e
		A = b
		y = cS
		B = gD
		C = gD
		D = oD
		E = gD
		F = gD
		G = Pg
		H = gD
		I = yG
		J = gD
		K = gD
		L = gD
		goto d
	}
	Ph = *(*int32)(unsafe.Add(a, uint32(oD)))
	if 1073741823 < Ph {
		goto fE
	}
	Pi = Ph + -1
	*(*int32)(unsafe.Add(a, uint32(oD))) = Pi
	if Pi != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, oD)
	a = m.M
fE:
	Pj = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < Pj {
		goto fF
	}
	Pk = Pj + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = Pk
	if Pk != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
fF:
	By = m.G1
	aJb = *(*int32)(unsafe.Add(a, uint32(By)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJb
	aJc = *(*int32)(unsafe.Add(a, uint32(By)+uint32(_consts[196])))
	Pl = 1
	aJd = *(*int32)(unsafe.Add(a, uint32(By)+uint32(_consts[197])))
	jV = Fn5679(m, aJc, b+48, Pl, aJd, Pl)
	a = m.M
	if jV == 0 {
		s = 1
		r = b
		t = 114
		goto b
	}
	Pm = 114
	aJe = m.G1
	Pn = *(*int32)(unsafe.Add(a, uint32(aJe)+uint32(_consts[195])))
	oE = Fn5680(m, jV, Pn)
	a = m.M
	if oE == 0 {
		aw = jV
		ax = Pm
		goto k
	}
	Po = 0
	aJf = m.G1
	aJg = *(*int32)(unsafe.Add(a, uint32(aJf)+uint32(_consts[1])))
	aJh = m.Env.PyDict_SetItem(m, aJg, Pn, oE)
	a = m.M
	if !(Po <= aJh) {
		gE = 0
		z = e
		A = b
		y = jV
		B = gE
		C = gE
		D = oE
		E = gE
		F = gE
		G = Po
		H = gE
		I = Pm
		J = gE
		K = gE
		L = gE
		goto d
	}
	Pp = *(*int32)(unsafe.Add(a, uint32(oE)))
	if 1073741823 < Pp {
		goto fG
	}
	Pq = Pp + -1
	*(*int32)(unsafe.Add(a, uint32(oE))) = Pq
	if Pq != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, oE)
	a = m.M
fG:
	Pr = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < Pr {
		goto fH
	}
	Ps = Pr + -1
	*(*int32)(unsafe.Add(a, uint32(jV))) = Ps
	if Ps != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, jV)
	a = m.M
fH:
	yH = m.G1
	aJi = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJi
	aJj = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJj
	aJk = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[200])))
	aJl = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[201])))
	cT = Fn5679(m, aJk, b+48, 2, aJl, 1)
	a = m.M
	if cT == 0 {
		s = 1
		r = b
		t = 115
		goto b
	}
	Pt = m.G1
	Pu = *(*int32)(unsafe.Add(a, uint32(Pt)+uint32(_consts[199])))
	yI = 115
	Pv = *(*int32)(unsafe.Add(a, uint32(Pt)+uint32(_consts[198])))
	oF = Fn5680(m, cT, Pv)
	a = m.M
	if oF == 0 {
		aw = cT
		ax = yI
		goto k
	}
	Pw = 0
	aJm = m.G1
	aJn = *(*int32)(unsafe.Add(a, uint32(aJm)+uint32(_consts[1])))
	aJo = m.Env.PyDict_SetItem(m, aJn, Pv, oF)
	a = m.M
	if !(Pw <= aJo) {
		gF = 0
		z = e
		A = b
		y = cT
		B = gF
		C = gF
		D = oF
		E = gF
		F = gF
		G = Pw
		H = gF
		I = yI
		J = gF
		K = gF
		L = gF
		goto d
	}
	Px = *(*int32)(unsafe.Add(a, uint32(oF)))
	if 1073741823 < Px {
		goto fI
	}
	Py = Px + -1
	*(*int32)(unsafe.Add(a, uint32(oF))) = Py
	if Py != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, oF)
	a = m.M
fI:
	oG = Fn5680(m, cT, Pu)
	a = m.M
	if oG == 0 {
		aw = cT
		ax = yI
		goto k
	}
	Pz = 0
	aJp = m.G1
	aJq = *(*int32)(unsafe.Add(a, uint32(aJp)+uint32(_consts[1])))
	aJr = m.Env.PyDict_SetItem(m, aJq, Pu, oG)
	a = m.M
	if !(Pz <= aJr) {
		gG = 0
		z = e
		A = b
		y = cT
		B = gG
		C = gG
		D = oG
		E = gG
		F = gG
		G = Pz
		H = gG
		I = yI
		J = gG
		K = gG
		L = gG
		goto d
	}
	PA = *(*int32)(unsafe.Add(a, uint32(oG)))
	if 1073741823 < PA {
		goto fJ
	}
	PB = PA + -1
	*(*int32)(unsafe.Add(a, uint32(oG))) = PB
	if PB != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, oG)
	a = m.M
fJ:
	PC = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < PC {
		goto fK
	}
	PD = PC + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = PD
	if PD != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
fK:
	yJ = m.G1
	aJs = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJs
	aJt = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJt
	aJu = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[204])))
	aJv = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[205])))
	cU = Fn5679(m, aJu, b+48, 2, aJv, 1)
	a = m.M
	if cU == 0 {
		s = 1
		r = b
		t = 116
		goto b
	}
	PE = m.G1
	PF = *(*int32)(unsafe.Add(a, uint32(PE)+uint32(_consts[203])))
	yK = 116
	PG = *(*int32)(unsafe.Add(a, uint32(PE)+uint32(_consts[202])))
	oH = Fn5680(m, cU, PG)
	a = m.M
	if oH == 0 {
		aw = cU
		ax = yK
		goto k
	}
	PH = 0
	aJw = m.G1
	aJx = *(*int32)(unsafe.Add(a, uint32(aJw)+uint32(_consts[1])))
	aJy = m.Env.PyDict_SetItem(m, aJx, PG, oH)
	a = m.M
	if !(PH <= aJy) {
		gH = 0
		z = e
		A = b
		y = cU
		B = gH
		C = gH
		D = oH
		E = gH
		F = gH
		G = PH
		H = gH
		I = yK
		J = gH
		K = gH
		L = gH
		goto d
	}
	PI = *(*int32)(unsafe.Add(a, uint32(oH)))
	if 1073741823 < PI {
		goto fL
	}
	PJ = PI + -1
	*(*int32)(unsafe.Add(a, uint32(oH))) = PJ
	if PJ != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, oH)
	a = m.M
fL:
	oI = Fn5680(m, cU, PF)
	a = m.M
	if oI == 0 {
		dC = cU
		dD = yK
		goto A
	}
	PK = 0
	aJz = m.G1
	aJA = *(*int32)(unsafe.Add(a, uint32(aJz)+uint32(_consts[1])))
	aJB = m.Env.PyDict_SetItem(m, aJA, PF, oI)
	a = m.M
	if !(PK <= aJB) {
		gI = 0
		z = e
		A = b
		y = cU
		B = gI
		C = gI
		D = oI
		E = gI
		F = gI
		G = PK
		H = gI
		I = yK
		J = gI
		K = gI
		L = gI
		goto d
	}
	PL = *(*int32)(unsafe.Add(a, uint32(oI)))
	if 1073741823 < PL {
		goto fM
	}
	PM = PL + -1
	*(*int32)(unsafe.Add(a, uint32(oI))) = PM
	if PM != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, oI)
	a = m.M
fM:
	PN = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < PN {
		goto fN
	}
	PO = PN + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = PO
	if PO != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
fN:
	Bz = m.G1
	aJC = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJC
	aJD = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[207])))
	PP = 1
	aJE = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[208])))
	jW = Fn5679(m, aJD, b+48, PP, aJE, PP)
	a = m.M
	if jW == 0 {
		s = 1
		r = b
		t = 117
		goto b
	}
	PQ = 117
	aJF = m.G1
	PR = *(*int32)(unsafe.Add(a, uint32(aJF)+uint32(_consts[206])))
	oJ = Fn5680(m, jW, PR)
	a = m.M
	if oJ == 0 {
		dC = jW
		dD = PQ
		goto A
	}
	PS = 0
	aJG = m.G1
	aJH = *(*int32)(unsafe.Add(a, uint32(aJG)+uint32(_consts[1])))
	aJI = m.Env.PyDict_SetItem(m, aJH, PR, oJ)
	a = m.M
	if !(PS <= aJI) {
		gJ = 0
		z = e
		A = b
		y = jW
		B = gJ
		C = gJ
		D = oJ
		E = gJ
		F = gJ
		G = PS
		H = gJ
		I = PQ
		J = gJ
		K = gJ
		L = gJ
		goto d
	}
	PT = *(*int32)(unsafe.Add(a, uint32(oJ)))
	if 1073741823 < PT {
		goto fO
	}
	PU = PT + -1
	*(*int32)(unsafe.Add(a, uint32(oJ))) = PU
	if PU != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, oJ)
	a = m.M
fO:
	PV = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < PV {
		goto fP
	}
	PW = PV + -1
	*(*int32)(unsafe.Add(a, uint32(jW))) = PW
	if PW != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
fP:
	yL = m.G1
	aJJ = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJJ
	aJK = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJK
	aJL = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[211])))
	aJM = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[212])))
	cV = Fn5679(m, aJL, b+48, 2, aJM, 1)
	a = m.M
	if cV == 0 {
		s = 1
		r = b
		t = 118
		goto b
	}
	PX = m.G1
	PY = *(*int32)(unsafe.Add(a, uint32(PX)+uint32(_consts[210])))
	yM = 118
	PZ = *(*int32)(unsafe.Add(a, uint32(PX)+uint32(_consts[209])))
	oK = Fn5680(m, cV, PZ)
	a = m.M
	if oK == 0 {
		dC = cV
		dD = yM
		goto A
	}
	P0 = 0
	aJN = m.G1
	aJO = *(*int32)(unsafe.Add(a, uint32(aJN)+uint32(_consts[1])))
	aJP = m.Env.PyDict_SetItem(m, aJO, PZ, oK)
	a = m.M
	if !(P0 <= aJP) {
		gK = 0
		z = e
		A = b
		y = cV
		B = gK
		C = gK
		D = oK
		E = gK
		F = gK
		G = P0
		H = gK
		I = yM
		J = gK
		K = gK
		L = gK
		goto d
	}
	P1 = *(*int32)(unsafe.Add(a, uint32(oK)))
	if 1073741823 < P1 {
		goto fQ
	}
	P2 = P1 + -1
	*(*int32)(unsafe.Add(a, uint32(oK))) = P2
	if P2 != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, oK)
	a = m.M
fQ:
	oL = Fn5680(m, cV, PY)
	a = m.M
	if oL == 0 {
		dC = cV
		dD = yM
		goto A
	}
	aJQ = m.G1
	aJR = *(*int32)(unsafe.Add(a, uint32(aJQ)+uint32(_consts[1])))
	aJS = m.Env.PyDict_SetItem(m, aJR, PY, oL)
	a = m.M
	if !(0 <= aJS) {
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
	P3 = *(*int32)(unsafe.Add(a, uint32(oL)))
	if 1073741823 < P3 {
		goto fR
	}
	P4 = P3 + -1
	*(*int32)(unsafe.Add(a, uint32(oL))) = P4
	if P4 != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, oL)
	a = m.M
fR:
	P5 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < P5 {
		goto fS
	}
	P6 = P5 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = P6
	if P6 != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
fS:
	aJT = m.G1
	aJU = *(*int32)(unsafe.Add(a, uint32(aJT)+uint32(_consts[63])))
	cW = Fn5681(m, aJU)
	a = m.M
	if cW == 0 {
		s = 1
		r = b
		t = 120
		goto b
	}
	aJV = m.G18
	if cW == aJV {
		goto fT
	}
	aJW = m.G17
	if cW == aJW {
		goto fT
	}
	aJX = m.G5
	if cW != aJX {
		goto qX
	}
fT:
	aJY = m.G18
	P9 = base.B2i32(cW == aJY)
	goto ee
qX:
	P7 = 0
	P8 = m.Env.PyObject_IsTrue(m, cW)
	a = m.M
	if P7 <= P8 {
		P9 = P8
		goto ee
	}
	Aj = cW
	Ak = P7
	Al = 120
	goto ai
aj:
	aKB = m.G1
	aKC = *(*int32)(unsafe.Add(a, uint32(aKB)+uint32(_consts[29])))
	gM = Fn5681(m, aKC)
	a = m.M
	if gM != 0 {
		goto qY
	}
	s = 1
	r = b
	t = 127
	goto b
qO:
	Qd = m.G1
	Qe = *(*int32)(unsafe.Add(a, uint32(Qd)+uint32(_consts[73])))
	yO = 121
	Qf = *(*int32)(unsafe.Add(a, uint32(Qd)+uint32(_consts[72])))
	oM = Fn5680(m, cX, Qf)
	a = m.M
	if oM == 0 {
		dC = cX
		dD = yO
		goto A
	}
	Qg = 0
	aJ3 = m.G1
	aJ4 = *(*int32)(unsafe.Add(a, uint32(aJ3)+uint32(_consts[1])))
	aJ5 = m.Env.PyDict_SetItem(m, aJ4, Qf, oM)
	a = m.M
	if !(Qg <= aJ5) {
		gL = 0
		z = e
		A = b
		y = cX
		B = gL
		C = gL
		D = oM
		E = gL
		F = gL
		G = Qg
		H = gL
		I = yO
		J = gL
		K = gL
		L = gL
		goto d
	}
	Qh = *(*int32)(unsafe.Add(a, uint32(oM)))
	if 1073741823 < Qh {
		goto fU
	}
	Qi = Qh + -1
	*(*int32)(unsafe.Add(a, uint32(oM))) = Qi
	if Qi != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, oM)
	a = m.M
fU:
	oN = Fn5680(m, cX, Qe)
	a = m.M
	if oN == 0 {
		dC = cX
		dD = yO
		goto A
	}
	aJ6 = m.G1
	aJ7 = *(*int32)(unsafe.Add(a, uint32(aJ6)+uint32(_consts[1])))
	aJ8 = m.Env.PyDict_SetItem(m, aJ7, Qe, oN)
	a = m.M
	if !(0 <= aJ8) {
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
	Qj = *(*int32)(unsafe.Add(a, uint32(oN)))
	if 1073741823 < Qj {
		goto fV
	}
	Qk = Qj + -1
	*(*int32)(unsafe.Add(a, uint32(oN))) = Qk
	if Qk != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, oN)
	a = m.M
fV:
	Ql = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < Ql {
		goto fW
	}
	Qm = Ql + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = Qm
	if Qm != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
fW:
	BA = m.G1
	aJ9 = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ9
	aKa = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[214])))
	aKb = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[215])))
	jX = Fn5679(m, aKa, b+48, 1, aKb, 2)
	a = m.M
	if jX == 0 {
		s = 1
		r = b
		t = 122
		goto b
	}
	Qn = 122
	aKc = m.G1
	Qo = *(*int32)(unsafe.Add(a, uint32(aKc)+uint32(_consts[213])))
	oO = Fn5680(m, jX, Qo)
	a = m.M
	if oO == 0 {
		dC = jX
		dD = Qn
		goto A
	}
	aKd = m.G1
	aKe = *(*int32)(unsafe.Add(a, uint32(aKd)+uint32(_consts[1])))
	aKf = m.Env.PyDict_SetItem(m, aKe, Qo, oO)
	a = m.M
	if !(0 <= aKf) {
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
		I = Qn
		J = dJ
		K = dJ
		L = dJ
		goto d
	}
	Qp = *(*int32)(unsafe.Add(a, uint32(oO)))
	if 1073741823 < Qp {
		goto fX
	}
	Qq = Qp + -1
	*(*int32)(unsafe.Add(a, uint32(oO))) = Qq
	if Qq != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, oO)
	a = m.M
fX:
	Qr = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < Qr {
		goto fY
	}
	Qs = Qr + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = Qs
	if Qs != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
fY:
	BB = m.G1
	aKg = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aKg
	aKh = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[62])))
	aKi = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[217])))
	jY = Fn5679(m, aKh, b+48, 1, aKi, 2)
	a = m.M
	if jY == 0 {
		s = 1
		r = b
		t = 123
		goto b
	}
	Qt = 123
	aKj = m.G1
	Qu = *(*int32)(unsafe.Add(a, uint32(aKj)+uint32(_consts[216])))
	oP = Fn5680(m, jY, Qu)
	a = m.M
	if oP == 0 {
		dC = jY
		dD = Qt
		goto A
	}
	aKk = m.G1
	aKl = *(*int32)(unsafe.Add(a, uint32(aKk)+uint32(_consts[1])))
	aKm = m.Env.PyDict_SetItem(m, aKl, Qu, oP)
	a = m.M
	if !(0 <= aKm) {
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
		I = Qt
		J = dK
		K = dK
		L = dK
		goto d
	}
	Qv = *(*int32)(unsafe.Add(a, uint32(oP)))
	if 1073741823 < Qv {
		goto fZ
	}
	Qw = Qv + -1
	*(*int32)(unsafe.Add(a, uint32(oP))) = Qw
	if Qw != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, oP)
	a = m.M
fZ:
	Qx = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < Qx {
		goto f0
	}
	Qy = Qx + -1
	*(*int32)(unsafe.Add(a, uint32(jY))) = Qy
	if Qy != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, jY)
	a = m.M
f0:
	BC = m.G1
	aKn = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aKn
	aKo = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[219])))
	Qz = 1
	aKp = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[220])))
	jZ = Fn5679(m, aKo, b+48, Qz, aKp, Qz)
	a = m.M
	if jZ == 0 {
		s = 1
		r = b
		t = 124
		goto b
	}
	QA = 124
	aKq = m.G1
	QB = *(*int32)(unsafe.Add(a, uint32(aKq)+uint32(_consts[218])))
	oQ = Fn5680(m, jZ, QB)
	a = m.M
	if oQ == 0 {
		dC = jZ
		dD = QA
		goto A
	}
	aKr = m.G1
	aKs = *(*int32)(unsafe.Add(a, uint32(aKr)+uint32(_consts[1])))
	aKt = m.Env.PyDict_SetItem(m, aKs, QB, oQ)
	a = m.M
	if !(0 <= aKt) {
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
		I = QA
		J = dL
		K = dL
		L = dL
		goto d
	}
	QC = *(*int32)(unsafe.Add(a, uint32(oQ)))
	if 1073741823 < QC {
		goto f1
	}
	QD = QC + -1
	*(*int32)(unsafe.Add(a, uint32(oQ))) = QD
	if QD != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, oQ)
	a = m.M
f1:
	QE = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < QE {
		goto f2
	}
	QF = QE + -1
	*(*int32)(unsafe.Add(a, uint32(jZ))) = QF
	if QF != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, jZ)
	a = m.M
f2:
	BD = m.G1
	aKu = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aKu
	aKv = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[207])))
	QG = 1
	aKw = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[208])))
	j0 = Fn5679(m, aKv, b+48, QG, aKw, QG)
	a = m.M
	if j0 == 0 {
		s = 1
		r = b
		t = 125
		goto b
	}
	QH = 125
	aKx = m.G1
	QI = *(*int32)(unsafe.Add(a, uint32(aKx)+uint32(_consts[221])))
	oR = Fn5680(m, j0, QI)
	a = m.M
	if oR == 0 {
		dC = j0
		dD = QH
		goto A
	}
	aKy = m.G1
	aKz = *(*int32)(unsafe.Add(a, uint32(aKy)+uint32(_consts[1])))
	aKA = m.Env.PyDict_SetItem(m, aKz, QI, oR)
	a = m.M
	if !(0 <= aKA) {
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
		I = QH
		J = dM
		K = dM
		L = dM
		goto d
	}
	QJ = *(*int32)(unsafe.Add(a, uint32(oR)))
	if 1073741823 < QJ {
		goto f3
	}
	QK = QJ + -1
	*(*int32)(unsafe.Add(a, uint32(oR))) = QK
	if QK != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, oR)
	a = m.M
f3:
	QL = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < QL {
		goto aj
	}
	QM = QL + -1
	*(*int32)(unsafe.Add(a, uint32(j0))) = QM
	if QM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, j0)
	a = m.M
	goto aj
qY:
	aKD = m.G1
	QN = *(*int32)(unsafe.Add(a, uint32(aKD)+uint32(_consts[222])))
	aKE = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	QO = *(*int32)(unsafe.Add(a, uint32(aKE)+72))
	if QO == 0 {
		goto qZ
	}
	aKF = m.T0[QO].(func(*base.Module, int32, int32) int32)(m, gM, QN)
	a = m.M
	j1 = aKF
q0:
	if j1 != 0 {
		goto q1
	}
	Aj = gM
	Ak = 0
	Al = 127
	goto ai
qZ:
	aKG = m.Env.PyObject_GetAttr(m, gM, QN)
	a = m.M
	j1 = aKG
	goto q0
q1:
	QP = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < QP {
		goto f4
	}
	QQ = QP + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = QQ
	if QQ != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
f4:
	BE = 0
	aKH = m.G1
	aKI = *(*int32)(unsafe.Add(a, uint32(aKH)+uint32(_consts[223])))
	aKJ = m.Env.PyObject_RichCompare(m, j1, aKI, int32(5))
	a = m.M
	QR = Fn5682(m, aKJ)
	a = m.M
	if BE <= QR {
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
	azn = qY
	azo = qZ
	azp = q0
	azq = 0
	azr = q1
	azs = q2
q3:
	w7 = 0
	N = e
	O = b
	P = w7
	Q = w7
	R = azn
	S = w7
	T = w7
	U = azo
	V = w7
	W = azp
	X = azq
	Y = azr
	Z = azs
	goto e
q2:
	QS = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < QS {
		goto f6
	}
	QT = QS + -1
	*(*int32)(unsafe.Add(a, uint32(j1))) = QT
	if QT != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, j1)
	a = m.M
f6:
	if QR == 0 {
		goto ak
	}
	QU = m.G1
	aKK = *(*int32)(unsafe.Add(a, uint32(QU)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aKK
	BF = 0
	aKL = *(*int32)(unsafe.Add(a, uint32(QU)+uint32(_consts[225])))
	j2 = Fn5679(m, aKL, b+48, 1, BF, BF)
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
	azu = azj
	azv = GS
	azw = azk
	azx = azl
	azy = GS
	azz = GS
	azA = azm
	goto d6
ak:
	aKQ = m.G1
	aKR = *(*int32)(unsafe.Add(a, uint32(aKQ)+uint32(_consts[29])))
	gN = Fn5681(m, aKR)
	a = m.M
	if gN != 0 {
		goto q5
	}
	s = 1
	r = b
	t = 130
	goto b
q4:
	aKM = m.G1
	QV = *(*int32)(unsafe.Add(a, uint32(aKM)+uint32(_consts[224])))
	oS = Fn5680(m, j2, QV)
	a = m.M
	if oS == 0 {
		GT = j2
		GU = 128
		GV = BF
		GW = 0
		goto f5
	}
	QW = 0
	aKN = m.G1
	aKO = *(*int32)(unsafe.Add(a, uint32(aKN)+uint32(_consts[1])))
	aKP = m.Env.PyDict_SetItem(m, aKO, QV, oS)
	a = m.M
	if !(QW <= aKP) {
		azj = oS
		azk = QW
		azl = j2
		azm = 128
		goto f7
	}
	QX = *(*int32)(unsafe.Add(a, uint32(oS)))
	if 1073741823 < QX {
		goto f8
	}
	QY = QX + -1
	*(*int32)(unsafe.Add(a, uint32(oS))) = QY
	if QY != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, oS)
	a = m.M
f8:
	QZ = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < QZ {
		goto ak
	}
	Q0 = QZ + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = Q0
	if Q0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
	goto ak
q5:
	aKS = m.G1
	Q1 = *(*int32)(unsafe.Add(a, uint32(aKS)+uint32(_consts[222])))
	aKT = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	Q2 = *(*int32)(unsafe.Add(a, uint32(aKT)+72))
	if Q2 == 0 {
		goto q6
	}
	aKU = m.T0[Q2].(func(*base.Module, int32, int32) int32)(m, gN, Q1)
	a = m.M
	j3 = aKU
q7:
	if j3 == 0 {
		azh = gN
		azi = BE
		goto f9
	}
	Q3 = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < Q3 {
		goto ga
	}
	Q4 = Q3 + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = Q4
	if Q4 != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
ga:
	aKW = m.G1
	aKX = *(*int32)(unsafe.Add(a, uint32(aKW)+uint32(_consts[226])))
	oT = m.Env.PyObject_RichCompare(m, j3, aKX, int32(5))
	a = m.M
	if oT != 0 {
		goto q8
	}
	Aj = j3
	Ak = 0
	Al = 130
	goto ai
q6:
	aKV = m.Env.PyObject_GetAttr(m, gN, Q1)
	a = m.M
	j3 = aKV
	goto q7
f9:
	qV = azh
	qW = 130
	qX = azi
	goto R
q8:
	Q5 = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < Q5 {
		goto gb
	}
	Q6 = Q5 + -1
	*(*int32)(unsafe.Add(a, uint32(j3))) = Q6
	if Q6 != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, j3)
	a = m.M
gb:
	BG = 0
	Q7 = m.G1
	aKY = *(*int32)(unsafe.Add(a, uint32(Q7)+uint32(_consts[1])))
	aKZ = *(*int32)(unsafe.Add(a, uint32(Q7)+uint32(_consts[227])))
	aK0 = m.Env.PyDict_SetItem(m, aKY, aKZ, oT)
	a = m.M
	if aK0 < BG {
		azh = oT
		azi = BG
		goto f9
	}
	Q8 = *(*int32)(unsafe.Add(a, uint32(oT)))
	if 1073741823 < Q8 {
		goto gc
	}
	Q9 = Q8 + -1
	*(*int32)(unsafe.Add(a, uint32(oT))) = Q9
	if Q9 != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, oT)
	a = m.M
gc:
	aK1 = m.G1
	aK2 = *(*int32)(unsafe.Add(a, uint32(aK1)+uint32(_consts[166])))
	j4 = Fn5681(m, aK2)
	a = m.M
	if j4 == 0 {
		s = 1
		r = b
		t = 132
		goto b
	}
	aK3 = m.G1
	aK4 = *(*int32)(unsafe.Add(a, uint32(aK3)+uint32(_consts[228])))
	oU = Fn5681(m, aK4)
	a = m.M
	if oU == 0 {
		azf = j4
		azg = BG
		goto gd
	}
	j5 = Fn5683(m, j4, oU)
	a = m.M
	if j5 != 0 {
		goto q9
	}
	azj = oU
	azk = 0
	azl = j4
	azm = 132
	goto f7
gd:
	qV = azf
	qW = 132
	qX = azg
	goto R
q9:
	Ra = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < Ra {
		goto ge
	}
	Rb = Ra + -1
	*(*int32)(unsafe.Add(a, uint32(j4))) = Rb
	if Rb != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, j4)
	a = m.M
ge:
	Rc = *(*int32)(unsafe.Add(a, uint32(oU)))
	if 1073741823 < Rc {
		goto gf
	}
	Rd = Rc + -1
	*(*int32)(unsafe.Add(a, uint32(oU))) = Rd
	if Rd != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, oU)
	a = m.M
gf:
	aK5 = m.G1
	aK6 = *(*int32)(unsafe.Add(a, uint32(aK5)+uint32(_consts[163])))
	oV = Fn5681(m, aK6)
	a = m.M
	if oV != 0 {
		goto ra
	}
	z6 = 0
	z7 = 132
	z8 = j5
aT:
	z9 = 0
	ayX = z9
	ayY = z6
	ayZ = z9
	ay0 = z9
	ay1 = z9
	ay2 = z7
	ay3 = z8
rb:
	GM = 0
	cu = e
	cv = b
	cw = ayX
	cx = ayY
	cy = ayZ
	cz = ay0
	cA = GM
	cB = ay1
	cC = ay2
	cD = GM
	cE = GM
	cF = ay3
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
	R = azb
	S = qS
	T = qS
	U = azc
	V = qS
	W = 135
	X = qS
	Y = azd
	Z = aze
	goto e
am:
	azb = Ad
	azc = 0
	azd = Ae
	aze = Af
	goto gg
gh:
	Ad = gO
	Ae = 0
	Af = aza
	goto am
x:
	ay9 = 0
	f = e
	g = b
	h = bF
	i = bG
	j = bH
	k = ay9
	l = bI
	n = bJ
	o = bK
	p = ay9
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
	cx = ay4
	cy = w6
	cz = w6
	cA = ay5
	cB = w6
	cC = ay6
	cD = w6
	cE = ay7
	cF = ay8
	goto D
ra:
	oW = Fn5683(m, j5, oV)
	a = m.M
	if oW != 0 {
		goto rc
	}
	j6 = 0
	axu = oV
	axv = j6
	axw = j6
	axx = j6
	axy = j6
	axz = j6
	axA = j6
	axB = 132
	axC = j6
	axD = j5
rd:
	axE = 0
	z = e
	A = b
	y = axu
	B = axv
	C = axw
	D = axE
	E = axx
	F = axy
	G = axz
	H = axA
	I = axB
	J = axC
	K = axE
	L = axD
	goto d
gj:
	qV = ayV
	qW = 140
	qX = ayW
	goto R
gk:
	qY = ayU
	qZ = gR
	q0 = 140
	q1 = 0
	q2 = b8
	goto S
gl:
	qV = ayS
	qW = 142
	qX = ayT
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
	azn = ayQ
	azo = GL
	azp = ayR
	azq = yQ
	azr = GL
	azs = GL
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
	U = ayO
	V = w5
	W = 159
	X = yQ
	Y = ayP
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
	U = ayN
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
	B = ayK
	C = bs
	D = a2
	E = bB
	F = bk
	G = bA
	H = ayL
	I = ayM
	J = a4
	K = aX
	L = a3
	goto d
F:
	ayK = 0
	ayL = ar
	ayM = 149
	goto gs
aV:
	ayJ = 0
	z = e
	A = b
	y = aY
	B = ayJ
	C = bs
	D = ayJ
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
	h = ayG
	i = bs
	j = bB
	k = ayH
	l = bA
	n = ar
	o = ayI
	p = 0
	goto a
aW:
	ayF = 0
	aB = e
	aC = b
	aD = ayF
	aE = dO
	aF = ayF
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
	ayE = 0
	f = e
	g = b
	h = bb
	i = ayE
	j = bc
	k = bd
	l = be
	n = bf
	o = bg
	p = ayE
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
	ayD = 0
	ak = ayD
	al = u
	am = v
	an = ayD
	ao = w
	goto g
r:
	ayC = 0
	ak = ayC
	al = aZ
	am = a0
	an = ayC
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
	ayB = 0
	aB = e
	aC = b
	aD = ayB
	aE = cY
	aF = ayB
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
	ayA = 0
	aB = e
	aC = b
	aD = ayA
	aE = cZ
	aF = ayA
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
	ayz = 0
	b1 = e
	b2 = b
	b3 = ayz
	b4 = ayw
	b5 = ayx
	b6 = ayz
	b7 = ayy
	goto B
a1:
	ayw = GJ
	ayx = 0
	ayy = GK
	goto gw
T:
	ayv = 0
	aB = e
	aC = b
	aD = ayv
	aE = cb
	aF = ayv
	aG = 318
	goto q
gx:
	f = e
	g = b
	h = ays
	i = ha
	j = km
	k = 0
	l = pI
	n = ayt
	o = ayu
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
	ayr = 0
	f = e
	g = b
	h = ayp
	i = ayr
	j = ayq
	k = dR
	l = bN
	n = bm
	o = yX
	p = ayr
	goto a
a3:
	ayo = 0
	bb = ayo
	bc = dT
	bd = d
	be = c
	bf = ayo
	bg = 396
	goto t
U:
	ayn = 0
	bb = ayn
	bc = cc
	bd = d
	be = c
	bf = ayn
	bg = 408
	goto t
V:
	aym = 0
	f = e
	g = b
	h = w0
	i = aym
	j = aym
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
	ayl = 0
	aa = ayg
	ab = ayh
	ac = ayl
	ad = ayi
	ae = d
	af = c
	ag = ayj
	ah = ayk
	ai = ayl
	goto f
gB:
	ayg = ayc
	ayh = ayd
	ayi = 0
	ayj = aye
	ayk = ayf
	goto gA
gC:
	ayc = aya
	ayd = 0
	aye = q
	ayf = ayb
	goto gB
gD:
	ax9 = 0
	N = e
	O = b
	P = ax9
	Q = ax3
	R = ax4
	S = ax9
	T = d
	U = c
	V = q
	W = ax5
	X = ax6
	Y = ax7
	Z = ax8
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
	Y = ax1
	Z = ax2
	goto e
gG:
	ax0 = 0
	ax1 = ax0
	ax2 = ax0
	goto gF
a5:
	axZ = 0
	aa = Gz
	ab = GA
	ac = axZ
	ad = axZ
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
	Y = axX
	Z = axY
	goto e
gI:
	axW = 0
	axX = axW
	axY = axW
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
	Y = axU
	Z = axV
	goto e
gK:
	axT = 0
	axU = axT
	axV = axT
	goto gJ
a6:
	axS = 0
	aa = Gq
	ab = Gr
	ac = axS
	ad = Gs
	ae = Gt
	af = Gu
	ag = Gv
	ah = Gw
	ai = axS
	goto f
gL:
	Gq = ko
	Gr = axQ
	Gs = c3
	Gt = d
	Gu = c
	Gv = q
	Gw = axR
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
	Gq = axK
	Gr = axL
	Gs = 0
	Gt = axM
	Gu = axN
	Gv = axO
	Gw = axP
	goto a6
W:
	axK = wY
	axL = 0
	axM = d
	axN = c
	axO = q
	axP = wZ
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
	xd = axF
	xe = axG
	xf = Gp
	xg = Gp
	xh = d
	xi = c
	xj = axH
	xk = axI
	xl = Gp
	xm = axJ
	goto ad
o:
	axF = aI
	axG = 0
	axH = q
	axI = aJ
	axJ = aK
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
	axF = mJ
	axG = 0
	axH = x
	axI = mK
	axJ = mL
	goto gP
rc:
	Re = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < Re {
		goto gQ
	}
	Rf = Re + -1
	*(*int32)(unsafe.Add(a, uint32(j5))) = Rf
	if Rf != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, j5)
	a = m.M
gQ:
	Rg = *(*int32)(unsafe.Add(a, uint32(oV)))
	if 1073741823 < Rg {
		goto gR
	}
	Rh = Rg + -1
	*(*int32)(unsafe.Add(a, uint32(oV))) = Rh
	if Rh != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, oV)
	a = m.M
gR:
	Ri = 0
	Rj = m.G1
	aK7 = *(*int32)(unsafe.Add(a, uint32(Rj)+uint32(_consts[1])))
	aK8 = *(*int32)(unsafe.Add(a, uint32(Rj)+uint32(_consts[229])))
	aK9 = m.Env.PyDict_SetItem(m, aK7, aK8, oW)
	a = m.M
	if aK9 < Ri {
		azf = oW
		azg = Ri
		goto gd
	}
	Rk = *(*int32)(unsafe.Add(a, uint32(oW)))
	if 1073741823 < Rk {
		goto gS
	}
	Rl = Rk + -1
	*(*int32)(unsafe.Add(a, uint32(oW))) = Rl
	if Rl != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, oW)
	a = m.M
gS:
	aLa = m.G1
	aLb = *(*int32)(unsafe.Add(a, uint32(aLa)+uint32(_consts[69])))
	j7 = Fn5681(m, aLb)
	a = m.M
	if j7 == 0 {
		s = 1
		r = b
		t = 133
		goto b
	}
	aLc = m.G1
	aLd = *(*int32)(unsafe.Add(a, uint32(aLc)+uint32(_consts[229])))
	oX = Fn5681(m, aLd)
	a = m.M
	if oX == 0 {
		z6 = 0
		z7 = 133
		z8 = j7
		goto aT
	}
	Rm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Rm
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oX
	Rn = m.G1
	aLe = *(*int32)(unsafe.Add(a, uint32(Rn)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aLe
	j8 = *(*int32)(unsafe.Add(a, uint32(Rn)+uint32(_consts[231])))
	if j8 != 0 {
		goto re
	}
	Rw = oX
	Rx = j7
rf:
	oZ = 0
	q9 = e
	ra = b
	rb = oZ
	rc = oZ
	rd = oZ
	re = oZ
	rf = Rm
	rg = oZ
	rh = 133
	ri = oZ
	rj = Rw
	rk = Rx
	goto ae
rg:
	yP = 0
	Ry = m.G1
	aLf = *(*int32)(unsafe.Add(a, uint32(Ry)+uint32(_consts[1])))
	aLg = *(*int32)(unsafe.Add(a, uint32(Ry)+uint32(_consts[230])))
	aLh = m.Env.PyDict_SetItem(m, aLf, aLg, oY)
	a = m.M
	if yP <= aLh {
		goto rh
	}
	GT = oY
	GU = 133
	GV = yP
	GW = 0
	goto f5
re:
	Ro = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < Ro {
		goto ri
	}
	*(*int32)(unsafe.Add(a, uint32(j8))) = Ro + 1
ri:
	oY = m.Env.PyObject_Vectorcall(m, j7, b+52, int32(-2147483647), j8)
	a = m.M
	Rp = *(*int32)(unsafe.Add(a, uint32(oX)))
	if 1073741823 < Rp {
		goto gT
	}
	Rq = Rp + -1
	*(*int32)(unsafe.Add(a, uint32(oX))) = Rq
	if Rq != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, oX)
	a = m.M
gT:
	Rr = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < Rr {
		goto gU
	}
	Rs = Rr + -1
	*(*int32)(unsafe.Add(a, uint32(j8))) = Rs
	if Rs != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, j8)
	a = m.M
gU:
	Rt = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < Rt {
		goto gV
	}
	Ru = Rt + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = Ru
	if Ru != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
gV:
	if oY != 0 {
		goto rg
	}
	Rv = 0
	Rw = Rv
	Rx = Rv
	goto rf
rh:
	Rz = *(*int32)(unsafe.Add(a, uint32(oY)))
	if 1073741823 < Rz {
		goto gW
	}
	RA = Rz + -1
	*(*int32)(unsafe.Add(a, uint32(oY))) = RA
	if RA != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, oY)
	a = m.M
gW:
	aLi = m.G1
	aLj = *(*int32)(unsafe.Add(a, uint32(aLi)+uint32(_consts[162])))
	j9 = Fn5681(m, aLj)
	a = m.M
	if j9 == 0 {
		s = 1
		r = b
		t = 135
		goto b
	}
	aLk = m.G1
	aLl = *(*int32)(unsafe.Add(a, uint32(aLk)+uint32(_consts[166])))
	o0 = Fn5681(m, aLl)
	a = m.M
	if o0 == 0 {
		Ad = j9
		Ae = yP
		Af = 0
		goto am
	}
	dN = Fn5684(m, j9, o0)
	a = m.M
	if dN == 0 {
		Ad = j9
		Ae = yP
		Af = o0
		goto am
	}
	RB = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < RB {
		goto gX
	}
	RC = RB + -1
	*(*int32)(unsafe.Add(a, uint32(j9))) = RC
	if RC != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, j9)
	a = m.M
gX:
	RD = *(*int32)(unsafe.Add(a, uint32(o0)))
	if 1073741823 < RD {
		goto gY
	}
	RE = RD + -1
	*(*int32)(unsafe.Add(a, uint32(o0))) = RE
	if RE != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, o0)
	a = m.M
gY:
	aLm = m.G1
	aLn = *(*int32)(unsafe.Add(a, uint32(aLm)+uint32(_consts[162])))
	ka = Fn5681(m, aLn)
	a = m.M
	if ka == 0 {
		Aa = 0
		Ab = dN
		Ac = 135
		goto an
	}
	aLo = m.G1
	aLp = *(*int32)(unsafe.Add(a, uint32(aLo)+uint32(_consts[228])))
	o1 = Fn5681(m, aLp)
	a = m.M
	if o1 == 0 {
		GO = 0
		GP = dN
		GQ = 135
		GR = ka
		goto aU
	}
	o2 = Fn5684(m, ka, o1)
	a = m.M
	if o2 == 0 {
		qY = o1
		qZ = dN
		q0 = 135
		q1 = 0
		q2 = ka
		goto S
	}
	RF = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < RF {
		goto gZ
	}
	RG = RF + -1
	*(*int32)(unsafe.Add(a, uint32(ka))) = RG
	if RG != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, ka)
	a = m.M
gZ:
	RH = *(*int32)(unsafe.Add(a, uint32(o1)))
	if 1073741823 < RH {
		goto g0
	}
	RI = RH + -1
	*(*int32)(unsafe.Add(a, uint32(o1))) = RI
	if RI != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, o1)
	a = m.M
g0:
	gO = Fn5683(m, dN, o2)
	a = m.M
	if gO == 0 {
		Ag = dN
		Ah = 135
		Ai = o2
		goto al
	}
	RJ = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < RJ {
		goto g1
	}
	RK = RJ + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = RK
	if RK != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
g1:
	RL = *(*int32)(unsafe.Add(a, uint32(o2)))
	if 1073741823 < RL {
		goto g2
	}
	RM = RL + -1
	*(*int32)(unsafe.Add(a, uint32(o2))) = RM
	if RM != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, o2)
	a = m.M
g2:
	aLq = m.G1
	aLr = *(*int32)(unsafe.Add(a, uint32(aLq)+uint32(_consts[162])))
	kb = Fn5681(m, aLr)
	a = m.M
	if kb == 0 {
		aza = 0
		goto gh
	}
	aLs = m.G1
	aLt = *(*int32)(unsafe.Add(a, uint32(aLs)+uint32(_consts[163])))
	o3 = Fn5681(m, aLt)
	a = m.M
	if o3 == 0 {
		Ad = gO
		Ae = kb
		Af = 0
		goto am
	}
	o4 = Fn5684(m, kb, o3)
	a = m.M
	if o4 == 0 {
		azb = gO
		azc = o3
		azd = kb
		aze = 0
		goto gg
	}
	RN = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < RN {
		goto g3
	}
	RO = RN + -1
	*(*int32)(unsafe.Add(a, uint32(kb))) = RO
	if RO != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, kb)
	a = m.M
g3:
	RP = *(*int32)(unsafe.Add(a, uint32(o3)))
	if 1073741823 < RP {
		goto g4
	}
	RQ = RP + -1
	*(*int32)(unsafe.Add(a, uint32(o3))) = RQ
	if RQ != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, o3)
	a = m.M
g4:
	o5 = Fn5683(m, gO, o4)
	a = m.M
	if o5 == 0 {
		aza = o4
		goto gh
	}
	RR = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < RR {
		goto g5
	}
	RS = RR + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = RS
	if RS != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
g5:
	RT = *(*int32)(unsafe.Add(a, uint32(o4)))
	if 1073741823 < RT {
		goto g6
	}
	RU = RT + -1
	*(*int32)(unsafe.Add(a, uint32(o4))) = RU
	if RU != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, o4)
	a = m.M
g6:
	RV = 0
	RW = m.G1
	aLu = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[1])))
	aLv = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[232])))
	aLw = m.Env.PyDict_SetItem(m, aLu, aLv, o5)
	a = m.M
	if !(RV <= aLw) {
		Aa = RV
		Ab = o5
		Ac = 134
		goto an
	}
	RX = *(*int32)(unsafe.Add(a, uint32(o5)))
	if 1073741823 < RX {
		goto g7
	}
	RY = RX + -1
	*(*int32)(unsafe.Add(a, uint32(o5))) = RY
	if RY != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, o5)
	a = m.M
g7:
	aLx = m.G1
	aLy = *(*int32)(unsafe.Add(a, uint32(aLx)+uint32(_consts[104])))
	o6 = Fn5681(m, aLy)
	a = m.M
	if o6 == 0 {
		s = 1
		r = b
		t = 138
		goto b
	}
	BH = 0
	RZ = m.G1
	aLz = *(*int32)(unsafe.Add(a, uint32(RZ)+uint32(_consts[1])))
	aLA = *(*int32)(unsafe.Add(a, uint32(RZ)+uint32(_consts[233])))
	aLB = m.Env.PyDict_SetItem(m, aLz, aLA, o6)
	a = m.M
	if !(BH <= aLB) {
		Aa = BH
		Ab = o6
		Ac = 138
		goto an
	}
	R0 = *(*int32)(unsafe.Add(a, uint32(o6)))
	if 1073741823 < R0 {
		goto g8
	}
	R1 = R0 + -1
	*(*int32)(unsafe.Add(a, uint32(o6))) = R1
	if R1 != 0 {
		goto g8
	}
	m.Env.X_Py_Dealloc(m, o6)
	a = m.M
g8:
	aLC = m.G1
	aLD = *(*int32)(unsafe.Add(a, uint32(aLC)+uint32(_consts[32])))
	bM = Fn5681(m, aLD)
	a = m.M
	if bM == 0 {
		s = 1
		r = b
		t = 139
		goto b
	}
	aLE = m.G1
	aLF = *(*int32)(unsafe.Add(a, uint32(aLE)+uint32(_consts[64])))
	kc = Fn5681(m, aLF)
	a = m.M
	if kc == 0 {
		Aa = BH
		Ab = bM
		Ac = 139
		goto an
	}
	aLG = m.G1
	aLH = *(*int32)(unsafe.Add(a, uint32(aLG)+uint32(_consts[233])))
	o7 = Fn5681(m, aLH)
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
	gP = Fn5685(m, b+48, 2)
	a = m.M
	if gP == 0 {
		qY = o7
		qZ = bM
		q0 = 139
		q1 = 0
		q2 = kc
		goto S
	}
	R2 = *(*int32)(unsafe.Add(a, uint32(kc)))
	if 1073741823 < R2 {
		goto g9
	}
	R3 = R2 + -1
	*(*int32)(unsafe.Add(a, uint32(kc))) = R3
	if R3 != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, kc)
	a = m.M
g9:
	R4 = *(*int32)(unsafe.Add(a, uint32(o7)))
	if 1073741823 < R4 {
		goto ha
	}
	R5 = R4 + -1
	*(*int32)(unsafe.Add(a, uint32(o7))) = R5
	if R5 != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, o7)
	a = m.M
ha:
	aLI = m.G1
	aLJ = *(*int32)(unsafe.Add(a, uint32(aLI)+uint32(_consts[87])))
	gQ = Fn5681(m, aLJ)
	a = m.M
	if gQ == 0 {
		Ag = bM
		Ah = 139
		Ai = gP
		goto al
	}
	aLK = m.G1
	R6 = *(*int32)(unsafe.Add(a, uint32(aLK)+uint32(_consts[82])))
	aLL = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	R7 = *(*int32)(unsafe.Add(a, uint32(aLL)+72))
	if R7 == 0 {
		goto rj
	}
	aLM = m.T0[R7].(func(*base.Module, int32, int32) int32)(m, gQ, R6)
	a = m.M
	kd = aLM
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
	aLN = m.Env.PyObject_GetAttr(m, gQ, R6)
	a = m.M
	kd = aLN
	goto rk
rl:
	R8 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < R8 {
		goto hb
	}
	R9 = R8 + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = R9
	if R9 != 0 {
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
		ay4 = 0
		ay5 = bM
		ay6 = 139
		ay7 = gP
		ay8 = kd
		goto gi
	}
	Sa = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < Sa {
		goto hc
	}
	Sb = Sa + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = Sb
	if Sb != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
hc:
	Sc = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < Sc {
		goto hd
	}
	Sd = Sc + -1
	*(*int32)(unsafe.Add(a, uint32(kd))) = Sd
	if Sd != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, kd)
	a = m.M
hd:
	o9 = Fn5684(m, bM, o8)
	a = m.M
	if o9 == 0 {
		Se = 0
		qY = o8
		qZ = bM
		q0 = 139
		q1 = Se
		q2 = Se
		goto S
	}
	Sf = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < Sf {
		goto he
	}
	Sg = Sf + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = Sg
	if Sg != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
he:
	Sh = *(*int32)(unsafe.Add(a, uint32(o8)))
	if 1073741823 < Sh {
		goto hf
	}
	Si = Sh + -1
	*(*int32)(unsafe.Add(a, uint32(o8))) = Si
	if Si != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, o8)
	a = m.M
hf:
	BI = 0
	Sj = m.G1
	aLO = *(*int32)(unsafe.Add(a, uint32(Sj)+uint32(_consts[1])))
	aLP = *(*int32)(unsafe.Add(a, uint32(Sj)+uint32(_consts[234])))
	aLQ = m.Env.PyDict_SetItem(m, aLO, aLP, o9)
	a = m.M
	if !(BI <= aLQ) {
		z6 = BI
		z7 = 139
		z8 = o9
		goto aT
	}
	Sk = *(*int32)(unsafe.Add(a, uint32(o9)))
	if 1073741823 < Sk {
		goto hg
	}
	Sl = Sk + -1
	*(*int32)(unsafe.Add(a, uint32(o9))) = Sl
	if Sl != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, o9)
	a = m.M
hg:
	aLR = m.G1
	aLS = *(*int32)(unsafe.Add(a, uint32(aLR)+uint32(_consts[32])))
	b8 = Fn5681(m, aLS)
	a = m.M
	if b8 == 0 {
		s = 1
		r = b
		t = 140
		goto b
	}
	aLT = m.G1
	aLU = *(*int32)(unsafe.Add(a, uint32(aLT)+uint32(_consts[64])))
	pa = Fn5681(m, aLU)
	a = m.M
	if pa == 0 {
		z6 = BI
		z7 = 140
		z8 = b8
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pa
	aLV = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aLV
	aLW = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aLW
	gR = Fn5685(m, b+48, 3)
	a = m.M
	if gR == 0 {
		ayV = pa
		ayW = b8
		goto gj
	}
	Sm = *(*int32)(unsafe.Add(a, uint32(pa)))
	if 1073741823 < Sm {
		goto hh
	}
	Sn = Sm + -1
	*(*int32)(unsafe.Add(a, uint32(pa))) = Sn
	if Sn != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, pa)
	a = m.M
hh:
	aLX = m.G1
	aLY = *(*int32)(unsafe.Add(a, uint32(aLX)+uint32(_consts[67])))
	gS = Fn5681(m, aLY)
	a = m.M
	if gS == 0 {
		GO = 0
		GP = gR
		GQ = 140
		GR = b8
		goto aU
	}
	So = *(*int32)(unsafe.Add(a, uint32(gS)+4))
	aLZ = m.G16
	aL0 = m.G1
	Sp = *(*int32)(unsafe.Add(a, uint32(aL0)+uint32(_consts[235])))
	if So == aLZ {
		goto rm
	}
	aL1 = m.G35
	if So != aL1 {
		goto rn
	}
rm:
	aL2 = Fn5686(m, gS, Sp)
	a = m.M
	ke = aL2
ro:
	if ke == 0 {
		ayU = gS
		goto gk
	}
	Sq = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < Sq {
		goto hi
	}
	Sr = Sq + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = Sr
	if Sr != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
hi:
	aL4 = m.G5
	pb = Fn5683(m, ke, aL4)
	a = m.M
	if pb != 0 {
		goto rp
	}
	ay4 = 0
	ay5 = gR
	ay6 = 140
	ay7 = ke
	ay8 = b8
	goto gi
rn:
	aL3 = m.Env.PyObject_GetItem(m, gS, Sp)
	a = m.M
	ke = aL3
	goto ro
rp:
	Ss = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < Ss {
		goto hj
	}
	St = Ss + -1
	*(*int32)(unsafe.Add(a, uint32(ke))) = St
	if St != 0 {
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
		ayU = pb
		goto gk
	}
	Su = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < Su {
		goto hk
	}
	Sv = Su + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = Sv
	if Sv != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
hk:
	Sw = *(*int32)(unsafe.Add(a, uint32(pb)))
	if 1073741823 < Sw {
		goto hl
	}
	Sx = Sw + -1
	*(*int32)(unsafe.Add(a, uint32(pb))) = Sx
	if Sx != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, pb)
	a = m.M
hl:
	pd = Fn5684(m, b8, pc)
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
	Sy = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < Sy {
		goto hm
	}
	Sz = Sy + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = Sz
	if Sz != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
hm:
	SA = *(*int32)(unsafe.Add(a, uint32(pc)))
	if 1073741823 < SA {
		goto hn
	}
	SB = SA + -1
	*(*int32)(unsafe.Add(a, uint32(pc))) = SB
	if SB != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, pc)
	a = m.M
hn:
	BJ = 0
	SC = m.G1
	aL5 = *(*int32)(unsafe.Add(a, uint32(SC)+uint32(_consts[1])))
	aL6 = *(*int32)(unsafe.Add(a, uint32(SC)+uint32(_consts[236])))
	aL7 = m.Env.PyDict_SetItem(m, aL5, aL6, pd)
	a = m.M
	if aL7 < BJ {
		ayV = pd
		ayW = BJ
		goto gj
	}
	SD = *(*int32)(unsafe.Add(a, uint32(pd)))
	if 1073741823 < SD {
		goto ho
	}
	SE = SD + -1
	*(*int32)(unsafe.Add(a, uint32(pd))) = SE
	if SE != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, pd)
	a = m.M
ho:
	aL8 = m.G1
	aL9 = *(*int32)(unsafe.Add(a, uint32(aL8)+uint32(_consts[30])))
	gT = Fn5681(m, aL9)
	a = m.M
	if gT == 0 {
		s = 1
		r = b
		t = 142
		goto b
	}
	aMa = m.G1
	SF = *(*int32)(unsafe.Add(a, uint32(aMa)+uint32(_consts[237])))
	aMb = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	SG = *(*int32)(unsafe.Add(a, uint32(aMb)+72))
	if SG == 0 {
		goto rq
	}
	aMc = m.T0[SG].(func(*base.Module, int32, int32) int32)(m, gT, SF)
	a = m.M
	kg = aMc
rr:
	if kg == 0 {
		ayS = gT
		ayT = BJ
		goto gl
	}
	SH = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < SH {
		goto hp
	}
	SI = SH + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = SI
	if SI != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
hp:
	aMe = m.G13
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aMe
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kg
	pe = Fn5685(m, b+48, 2)
	a = m.M
	if pe != 0 {
		goto rs
	}
	Ag = 0
	Ah = 142
	Ai = kg
	goto al
rq:
	aMd = m.Env.PyObject_GetAttr(m, gT, SF)
	a = m.M
	kg = aMd
	goto rr
rs:
	SJ = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < SJ {
		goto hq
	}
	SK = SJ + -1
	*(*int32)(unsafe.Add(a, uint32(kg))) = SK
	if SK != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
hq:
	SL = 0
	SM = m.G1
	aMf = *(*int32)(unsafe.Add(a, uint32(SM)+uint32(_consts[1])))
	aMg = *(*int32)(unsafe.Add(a, uint32(SM)+uint32(_consts[238])))
	aMh = m.Env.PyDict_SetItem(m, aMf, aMg, pe)
	a = m.M
	if aMh < SL {
		ayS = pe
		ayT = SL
		goto gl
	}
	SN = *(*int32)(unsafe.Add(a, uint32(pe)))
	if 1073741823 < SN {
		goto hr
	}
	SO = SN + -1
	*(*int32)(unsafe.Add(a, uint32(pe))) = SO
	if SO != 0 {
		goto hr
	}
	m.Env.X_Py_Dealloc(m, pe)
	a = m.M
hr:
	aMi = m.G1
	aMj = *(*int32)(unsafe.Add(a, uint32(aMi)+uint32(_consts[87])))
	gU = Fn5681(m, aMj)
	a = m.M
	if gU == 0 {
		goto gm
	}
	aMk = m.G1
	SP = *(*int32)(unsafe.Add(a, uint32(aMk)+uint32(_consts[239])))
	aMl = *(*int32)(unsafe.Add(a, uint32(gU)+4))
	SQ = *(*int32)(unsafe.Add(a, uint32(aMl)+72))
	if SQ == 0 {
		goto rt
	}
	aMm = m.T0[SQ].(func(*base.Module, int32, int32) int32)(m, gU, SP)
	a = m.M
	pf = aMm
ru:
	if pf != 0 {
		goto rv
	}
	rS = 0
	ayX = rS
	ayY = rS
	ayZ = rS
	ay0 = rS
	ay1 = rS
	ay2 = 143
	ay3 = gU
	goto rb
rt:
	aMn = m.Env.PyObject_GetAttr(m, gU, SP)
	a = m.M
	pf = aMn
	goto ru
rv:
	SR = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < SR {
		goto hs
	}
	SS = SR + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = SS
	if SS != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
hs:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	pg = Fn5687(m, pf, b+52, -2147483648)
	a = m.M
	ST = *(*int32)(unsafe.Add(a, uint32(pf)))
	if 1073741823 < ST {
		goto ht
	}
	SU = ST + -1
	*(*int32)(unsafe.Add(a, uint32(pf))) = SU
	if SU != 0 {
		goto ht
	}
	m.Env.X_Py_Dealloc(m, pf)
	a = m.M
ht:
	if pg == 0 {
		goto gm
	}
	SV = 0
	SW = m.G1
	aMo = *(*int32)(unsafe.Add(a, uint32(SW)+uint32(_consts[1])))
	aMp = *(*int32)(unsafe.Add(a, uint32(SW)+uint32(_consts[240])))
	aMq = m.Env.PyDict_SetItem(m, aMo, aMp, pg)
	a = m.M
	if !(SV <= aMq) {
		qV = pg
		qW = 143
		qX = SV
		goto R
	}
	SX = *(*int32)(unsafe.Add(a, uint32(pg)))
	if 1073741823 < SX {
		goto hu
	}
	SY = SX + -1
	*(*int32)(unsafe.Add(a, uint32(pg))) = SY
	if SY != 0 {
		goto hu
	}
	m.Env.X_Py_Dealloc(m, pg)
	a = m.M
hu:
	aMr = m.G1
	aMs = *(*int32)(unsafe.Add(a, uint32(aMr)+uint32(_consts[87])))
	gV = Fn5681(m, aMs)
	a = m.M
	if gV == 0 {
		goto gn
	}
	aMt = m.G1
	SZ = *(*int32)(unsafe.Add(a, uint32(aMt)+uint32(_consts[241])))
	aMu = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	S0 = *(*int32)(unsafe.Add(a, uint32(aMu)+72))
	if S0 == 0 {
		goto rw
	}
	aMv = m.T0[S0].(func(*base.Module, int32, int32) int32)(m, gV, SZ)
	a = m.M
	ph = aMv
rx:
	if ph != 0 {
		goto ry
	}
	Ag = 0
	Ah = 144
	Ai = gV
	goto al
rw:
	aMw = m.Env.PyObject_GetAttr(m, gV, SZ)
	a = m.M
	ph = aMw
	goto rx
ry:
	S1 = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < S1 {
		goto hv
	}
	S2 = S1 + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = S2
	if S2 != 0 {
		goto hv
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
hv:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	pi = Fn5687(m, ph, b+52, -2147483648)
	a = m.M
	S3 = *(*int32)(unsafe.Add(a, uint32(ph)))
	if 1073741823 < S3 {
		goto hw
	}
	S4 = S3 + -1
	*(*int32)(unsafe.Add(a, uint32(ph))) = S4
	if S4 != 0 {
		goto hw
	}
	m.Env.X_Py_Dealloc(m, ph)
	a = m.M
hw:
	if pi == 0 {
		goto gn
	}
	yQ = 0
	S5 = m.G1
	aMx = *(*int32)(unsafe.Add(a, uint32(S5)+uint32(_consts[1])))
	aMy = *(*int32)(unsafe.Add(a, uint32(S5)+uint32(_consts[242])))
	aMz = m.Env.PyDict_SetItem(m, aMx, aMy, pi)
	a = m.M
	if !(yQ <= aMz) {
		ayQ = pi
		ayR = 144
		goto gp
	}
	S6 = *(*int32)(unsafe.Add(a, uint32(pi)))
	if 1073741823 < S6 {
		goto hx
	}
	S7 = S6 + -1
	*(*int32)(unsafe.Add(a, uint32(pi))) = S7
	if S7 != 0 {
		goto hx
	}
	m.Env.X_Py_Dealloc(m, pi)
	a = m.M
hx:
	aMA = m.G1
	aMB = *(*int32)(unsafe.Add(a, uint32(aMA)+uint32(_consts[61])))
	a2 = Fn5681(m, aMB)
	a = m.M
	if a2 == 0 {
		s = 1
		r = b
		t = 155
		goto b
	}
	aMC = m.G1
	aMD = *(*int32)(unsafe.Add(a, uint32(aMC)+uint32(_consts[56])))
	a3 = Fn5681(m, aMD)
	a = m.M
	if a3 == 0 {
		ayQ = a2
		ayR = 158
		goto gp
	}
	aME = m.G1
	aMF = *(*int32)(unsafe.Add(a, uint32(aME)+uint32(_consts[28])))
	gW = Fn5681(m, aMF)
	a = m.M
	if gW == 0 {
		S8 = 0
		ayO = S8
		ayP = S8
		goto gq
	}
	aMG = m.G1
	S9 = *(*int32)(unsafe.Add(a, uint32(aMG)+uint32(_consts[243])))
	aMH = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	Ta = *(*int32)(unsafe.Add(a, uint32(aMH)+72))
	if Ta == 0 {
		goto rz
	}
	aMI = m.T0[Ta].(func(*base.Module, int32, int32) int32)(m, gW, S9)
	a = m.M
	aX = aMI
rA:
	if aX != 0 {
		goto rB
	}
	ayO = gW
	ayP = 0
	goto gq
rz:
	aMJ = m.Env.PyObject_GetAttr(m, gW, S9)
	a = m.M
	aX = aMJ
	goto rA
rB:
	Tb = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < Tb {
		goto hy
	}
	Tc = Tb + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = Tc
	if Tc != 0 {
		goto hy
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
hy:
	aMK = m.G1
	aML = *(*int32)(unsafe.Add(a, uint32(aMK)+uint32(_consts[24])))
	gX = Fn5681(m, aML)
	a = m.M
	if gX == 0 {
		ayN = 0
		goto gr
	}
	aMM = m.G1
	Td = *(*int32)(unsafe.Add(a, uint32(aMM)+uint32(_consts[24])))
	aMN = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	Te = *(*int32)(unsafe.Add(a, uint32(aMN)+72))
	if Te == 0 {
		goto rC
	}
	aMO = m.T0[Te].(func(*base.Module, int32, int32) int32)(m, gX, Td)
	a = m.M
	aY = aMO
rD:
	if aY != 0 {
		goto rE
	}
	ayN = gX
	goto gr
rC:
	aMP = m.Env.PyObject_GetAttr(m, gX, Td)
	a = m.M
	aY = aMP
	goto rD
rE:
	Tf = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < Tf {
		goto hz
	}
	Tg = Tf + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = Tg
	if Tg != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
hz:
	yR = 0
	aMQ = m.G1
	aMR = *(*int32)(unsafe.Add(a, uint32(aMQ)+uint32(_consts[24])))
	gY = Fn5681(m, aMR)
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
	aMS = m.G1
	Th = *(*int32)(unsafe.Add(a, uint32(aMS)+uint32(_consts[244])))
	aMT = *(*int32)(unsafe.Add(a, uint32(gY)+4))
	Ti = *(*int32)(unsafe.Add(a, uint32(aMT)+72))
	if Ti == 0 {
		goto rF
	}
	aMU = m.T0[Ti].(func(*base.Module, int32, int32) int32)(m, gY, Th)
	a = m.M
	a4 = aMU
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
	aMV = m.Env.PyObject_GetAttr(m, gY, Th)
	a = m.M
	a4 = aMV
	goto rG
rH:
	Tj = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < Tj {
		goto hA
	}
	Tk = Tj + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = Tk
	if Tk != 0 {
		goto hA
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
hA:
	aMW = m.G1
	aMX = *(*int32)(unsafe.Add(a, uint32(aMW)+uint32(_consts[24])))
	gZ = Fn5681(m, aMX)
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
	aMY = m.G1
	Tl = *(*int32)(unsafe.Add(a, uint32(aMY)+uint32(_consts[245])))
	aMZ = *(*int32)(unsafe.Add(a, uint32(gZ)+4))
	Tm = *(*int32)(unsafe.Add(a, uint32(aMZ)+72))
	if Tm == 0 {
		goto rI
	}
	aM0 = m.T0[Tm].(func(*base.Module, int32, int32) int32)(m, gZ, Tl)
	a = m.M
	bk = aM0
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
	aM1 = m.Env.PyObject_GetAttr(m, gZ, Tl)
	a = m.M
	bk = aM1
	goto rJ
rK:
	Tn = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < Tn {
		goto hB
	}
	To = Tn + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = To
	if To != 0 {
		goto hB
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
hB:
	aM2 = m.G1
	aM3 = *(*int32)(unsafe.Add(a, uint32(aM2)+uint32(_consts[24])))
	g0 = Fn5681(m, aM3)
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
	aM4 = m.G1
	Tp = *(*int32)(unsafe.Add(a, uint32(aM4)+uint32(_consts[246])))
	aM5 = *(*int32)(unsafe.Add(a, uint32(g0)+4))
	Tq = *(*int32)(unsafe.Add(a, uint32(aM5)+72))
	if Tq == 0 {
		goto rL
	}
	aM6 = m.T0[Tq].(func(*base.Module, int32, int32) int32)(m, g0, Tp)
	a = m.M
	bs = aM6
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
	aM7 = m.Env.PyObject_GetAttr(m, g0, Tp)
	a = m.M
	bs = aM7
	goto rM
rN:
	Tr = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < Tr {
		goto hC
	}
	Ts = Tr + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = Ts
	if Ts != 0 {
		goto hC
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
hC:
	aM8 = m.G1
	aM9 = *(*int32)(unsafe.Add(a, uint32(aM8)+uint32(_consts[38])))
	bA = Fn5681(m, aM9)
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
	aNa = m.G1
	aNb = *(*int32)(unsafe.Add(a, uint32(aNa)+uint32(_consts[78])))
	bB = Fn5681(m, aNb)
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
		Tt = 0
		ayK = Tt
		ayL = Tt
		ayM = 149
		goto gs
	}
	aNc = m.G27
	aNd = m.Env.PySet_Add(m, ar, aNc)
	a = m.M
	if aNd < 0 {
		goto F
	}
	aNe = m.G26
	aNf = m.Env.PySet_Add(m, ar, aNe)
	a = m.M
	if aNf < 0 {
		goto F
	}
	aNg = m.G47
	aNh = m.Env.PySet_Add(m, ar, aNg)
	a = m.M
	if aNh < 0 {
		goto F
	}
	aNi = m.G10
	aNj = m.Env.PySet_Add(m, ar, aNi)
	a = m.M
	if aNj < 0 {
		goto F
	}
	aNk = m.G31
	aNl = m.Env.PySet_Add(m, ar, aNk)
	a = m.M
	if aNl < 0 {
		goto F
	}
	aNm = m.G43
	aNn = m.Env.PySet_Add(m, ar, aNm)
	a = m.M
	if aNn < 0 {
		goto F
	}
	aNo = m.Env.PySet_Add(m, ar, a2)
	a = m.M
	if aNo < 0 {
		goto F
	}
	Tu = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < Tu {
		goto hD
	}
	Tv = Tu + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = Tv
	if Tv != 0 {
		goto hD
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
hD:
	aNp = m.G1
	aNq = *(*int32)(unsafe.Add(a, uint32(aNp)+uint32(_consts[247])))
	aNr = m.Env.PySet_Add(m, ar, aNq)
	a = m.M
	if aNr < 0 {
		goto aV
	}
	aNs = m.G8
	aNt = m.Env.PySet_Add(m, ar, aNs)
	a = m.M
	if aNt < 0 {
		goto aV
	}
	aNu = m.Env.PySet_Add(m, ar, a3)
	a = m.M
	if aNu < 0 {
		goto aV
	}
	Tw = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < Tw {
		goto hE
	}
	Tx = Tw + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = Tx
	if Tx != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
hE:
	aNv = m.Env.PySet_Add(m, ar, aX)
	a = m.M
	if !(0 <= aNv) {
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
	Ty = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < Ty {
		goto hF
	}
	Tz = Ty + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = Tz
	if Tz != 0 {
		goto hF
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
hF:
	aNw = m.Env.PySet_Add(m, ar, aY)
	a = m.M
	if !(0 <= aNw) {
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
	TA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < TA {
		goto hG
	}
	TB = TA + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = TB
	if TB != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
hG:
	aNx = m.Env.PySet_Add(m, ar, a4)
	a = m.M
	if !(0 <= aNx) {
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
	TC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < TC {
		goto hH
	}
	TD = TC + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = TD
	if TD != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
hH:
	aNy = m.Env.PySet_Add(m, ar, bk)
	a = m.M
	if !(0 <= aNy) {
		ayG = 0
		ayH = bk
		ayI = 149
		goto gt
	}
	TE = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < TE {
		goto hI
	}
	TF = TE + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = TF
	if TF != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
hI:
	aNz = m.Env.PySet_Add(m, ar, bs)
	a = m.M
	if !(0 <= aNz) {
		TG = 0
		ayG = TG
		ayH = TG
		ayI = 149
		goto gt
	}
	TH = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < TH {
		goto hJ
	}
	TI = TH + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = TI
	if TI != 0 {
		goto hJ
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
hJ:
	aNA = m.Env.PySet_Add(m, ar, bA)
	a = m.M
	if !(0 <= aNA) {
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
	TJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < TJ {
		goto hK
	}
	TK = TJ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = TK
	if TK != 0 {
		goto hK
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
hK:
	aNB = m.Env.PySet_Add(m, ar, bB)
	a = m.M
	if !(0 <= aNB) {
		aB = e
		aC = b
		aD = 0
		aE = bB
		aF = ar
		aG = 149
		goto q
	}
	TL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < TL {
		goto hL
	}
	TM = TL + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = TM
	if TM != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
hL:
	aNC = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	aND = m.G48
	if aNC != aND {
		goto rO
	}
	TN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if TN <= 1073741823 {
		goto rP
	}
	g1 = ar
a7:
	TR = m.G1
	aNF = *(*int32)(unsafe.Add(a, uint32(TR)+uint32(_consts[1])))
	aNG = *(*int32)(unsafe.Add(a, uint32(TR)+uint32(_consts[248])))
	aNH = m.Env.PyDict_SetItem(m, aNF, aNG, g1)
	a = m.M
	if 0 <= aNH {
		goto rQ
	}
	TS = 0
	aB = e
	aC = b
	aD = TS
	aE = g1
	aF = TS
	aG = 147
	goto q
hM:
	if 1073741823 < BM {
		g1 = yV
		goto a7
	}
	TQ = BM + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = TQ
	if TQ != 0 {
		g1 = yV
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	g1 = yV
	goto a7
rO:
	TP = m.Env.PyFrozenSet_New(m, ar)
	a = m.M
	if TP != 0 {
		goto rR
	}
	mU = e
	mV = b
	mW = 0
	mX = ar
	mY = 147
	goto af
rP:
	TO = TN + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = TO
	yV = ar
	BM = TO
	goto hM
rR:
	aNE = *(*int32)(unsafe.Add(a, uint32(ar)))
	yV = TP
	BM = aNE
	goto hM
rQ:
	TT = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < TT {
		goto hN
	}
	TU = TT + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = TU
	if TU != 0 {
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
	TV = m.G1
	aNI = *(*int32)(unsafe.Add(a, uint32(TV)+uint32(_consts[249])))
	aNJ = *(*int32)(unsafe.Add(a, uint32(TV)+uint32(_consts[64])))
	aNK = m.Env.PyDict_SetItem(m, dO, aNI, aNJ)
	a = m.M
	if aNK < 0 {
		goto aW
	}
	TW = m.G1
	aNL = *(*int32)(unsafe.Add(a, uint32(TW)+uint32(_consts[250])))
	aNM = *(*int32)(unsafe.Add(a, uint32(TW)+uint32(_consts[251])))
	aNN = m.Env.PyDict_SetItem(m, dO, aNL, aNM)
	a = m.M
	if aNN < 0 {
		goto aW
	}
	rV = m.G1
	BN = 0
	aNO = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[252])))
	aNP = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[253])))
	aNQ = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[1])))
	aNR = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[254])))
	g2 = Fn5688(m, rV+848880, BN, aNO, BN, aNP, aNQ, aNR)
	a = m.M
	if g2 == BN {
		goto aW
	}
	aNS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g2)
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
	TX = m.G1
	aNT = *(*int32)(unsafe.Add(a, uint32(TX)+uint32(_consts[1])))
	aNU = *(*int32)(unsafe.Add(a, uint32(TX)+uint32(_consts[252])))
	aNV = m.Env.PyDict_SetItem(m, aNT, aNU, g2)
	a = m.M
	if !(0 <= aNV) {
		mU = e
		mV = b
		mW = 0
		mX = g2
		mY = 171
		goto af
	}
	TY = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < TY {
		goto hO
	}
	TZ = TY + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = TZ
	if TZ != 0 {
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
	T1 = m.G1
	aNW = *(*int32)(unsafe.Add(a, uint32(T1)+uint32(_consts[255])))
	aNX = *(*int32)(unsafe.Add(a, uint32(T1)+uint32(_consts[82])))
	aNY = m.Env.PyDict_SetItem(m, dP, aNW, aNX)
	a = m.M
	if aNY < 0 {
		goto aX
	}
	T2 = m.G1
	aNZ = *(*int32)(unsafe.Add(a, uint32(T2)+uint32(_consts[250])))
	aN0 = *(*int32)(unsafe.Add(a, uint32(T2)+uint32(_consts[256])))
	aN1 = m.Env.PyDict_SetItem(m, dP, aNZ, aN0)
	a = m.M
	if aN1 < 0 {
		goto aX
	}
	rX = m.G1
	BO = 0
	aN2 = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[257])))
	aN3 = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[253])))
	aN4 = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[1])))
	aN5 = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[258])))
	g3 = Fn5688(m, rX+848896, BO, aN2, BO, aN3, aN4, aN5)
	a = m.M
	if g3 == BO {
		goto aX
	}
	aN6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g3)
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
	T3 = m.G1
	aN7 = *(*int32)(unsafe.Add(a, uint32(T3)+uint32(_consts[1])))
	aN8 = *(*int32)(unsafe.Add(a, uint32(T3)+uint32(_consts[257])))
	aN9 = m.Env.PyDict_SetItem(m, aN7, aN8, g3)
	a = m.M
	if !(0 <= aN9) {
		T4 = 0
		aB = e
		aC = b
		aD = T4
		aE = g3
		aF = T4
		aG = 175
		goto q
	}
	T5 = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < T5 {
		goto hP
	}
	T6 = T5 + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = T6
	if T6 != 0 {
		goto hP
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
hP:
	aOa = m.G1
	aOb = *(*int32)(unsafe.Add(a, uint32(aOa)+uint32(_consts[59])))
	kh = Fn5681(m, aOb)
	a = m.M
	if kh == 0 {
		s = 1
		r = b
		t = 186
		goto b
	}
	aOc = m.G1
	aOd = *(*int32)(unsafe.Add(a, uint32(aOc)+uint32(_consts[57])))
	pl = Fn5681(m, aOd)
	a = m.M
	if pl == 0 {
		T7 = 0
		aB = e
		aC = b
		aD = T7
		aE = kh
		aF = T7
		aG = 186
		goto q
	}
	ki = Fn5683(m, kh, pl)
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
	T8 = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < T8 {
		goto hQ
	}
	T9 = T8 + -1
	*(*int32)(unsafe.Add(a, uint32(kh))) = T9
	if T9 != 0 {
		goto hQ
	}
	m.Env.X_Py_Dealloc(m, kh)
	a = m.M
hQ:
	Ua = *(*int32)(unsafe.Add(a, uint32(pl)))
	if 1073741823 < Ua {
		goto hR
	}
	Ub = Ua + -1
	*(*int32)(unsafe.Add(a, uint32(pl))) = Ub
	if Ub != 0 {
		goto hR
	}
	m.Env.X_Py_Dealloc(m, pl)
	a = m.M
hR:
	aOe = m.G1
	aOf = *(*int32)(unsafe.Add(a, uint32(aOe)+uint32(_consts[60])))
	pm = Fn5681(m, aOf)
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
	kj = Fn5683(m, ki, pm)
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
	Uc = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < Uc {
		goto hS
	}
	Ud = Uc + -1
	*(*int32)(unsafe.Add(a, uint32(ki))) = Ud
	if Ud != 0 {
		goto hS
	}
	m.Env.X_Py_Dealloc(m, ki)
	a = m.M
hS:
	Ue = *(*int32)(unsafe.Add(a, uint32(pm)))
	if 1073741823 < Ue {
		goto hT
	}
	Uf = Ue + -1
	*(*int32)(unsafe.Add(a, uint32(pm))) = Uf
	if Uf != 0 {
		goto hT
	}
	m.Env.X_Py_Dealloc(m, pm)
	a = m.M
hT:
	aOg = m.G1
	aOh = *(*int32)(unsafe.Add(a, uint32(aOg)+uint32(_consts[44])))
	po = Fn5681(m, aOh)
	a = m.M
	if po == 0 {
		Ug = 0
		aB = e
		aC = b
		aD = Ug
		aE = kj
		aF = Ug
		aG = 186
		goto q
	}
	pp = Fn5683(m, kj, po)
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
	Uh = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741823 < Uh {
		goto hU
	}
	Ui = Uh + -1
	*(*int32)(unsafe.Add(a, uint32(kj))) = Ui
	if Ui != 0 {
		goto hU
	}
	m.Env.X_Py_Dealloc(m, kj)
	a = m.M
hU:
	Uj = *(*int32)(unsafe.Add(a, uint32(po)))
	if 1073741823 < Uj {
		goto hV
	}
	Uk = Uj + -1
	*(*int32)(unsafe.Add(a, uint32(po))) = Uk
	if Uk != 0 {
		goto hV
	}
	m.Env.X_Py_Dealloc(m, po)
	a = m.M
hV:
	Ul = 0
	Um = m.G1
	aOi = *(*int32)(unsafe.Add(a, uint32(Um)+uint32(_consts[1])))
	aOj = *(*int32)(unsafe.Add(a, uint32(Um)+uint32(_consts[259])))
	aOk = m.Env.PyDict_SetItem(m, aOi, aOj, pp)
	a = m.M
	if !(Ul <= aOk) {
		aZ = Ul
		a0 = pp
		a1 = 186
		goto r
	}
	Un = *(*int32)(unsafe.Add(a, uint32(pp)))
	if 1073741823 < Un {
		goto hW
	}
	Uo = Un + -1
	*(*int32)(unsafe.Add(a, uint32(pp))) = Uo
	if Uo != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, pp)
	a = m.M
hW:
	aOl = m.G1
	aOm = *(*int32)(unsafe.Add(a, uint32(aOl)+uint32(_consts[91])))
	pq = Fn5681(m, aOm)
	a = m.M
	if pq == 0 {
		goto gu
	}
	aOn = m.G1
	aOo = *(*int32)(unsafe.Add(a, uint32(aOn)+uint32(_consts[259])))
	r0 = Fn5681(m, aOo)
	a = m.M
	if r0 == 0 {
		Up = 0
		aB = e
		aC = b
		aD = Up
		aE = pq
		aF = Up
		aG = 189
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r0
	pr = Fn5687(m, pq, b+52, -2147483647)
	a = m.M
	Uq = *(*int32)(unsafe.Add(a, uint32(r0)))
	if 1073741823 < Uq {
		goto hX
	}
	Ur = Uq + -1
	*(*int32)(unsafe.Add(a, uint32(r0))) = Ur
	if Ur != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, r0)
	a = m.M
hX:
	Us = *(*int32)(unsafe.Add(a, uint32(pq)))
	if 1073741823 < Us {
		goto hY
	}
	Ut = Us + -1
	*(*int32)(unsafe.Add(a, uint32(pq))) = Ut
	if Ut != 0 {
		goto hY
	}
	m.Env.X_Py_Dealloc(m, pq)
	a = m.M
hY:
	if pr == 0 {
		goto gu
	}
	BP = 0
	Uu = m.G1
	aOp = *(*int32)(unsafe.Add(a, uint32(Uu)+uint32(_consts[1])))
	aOq = *(*int32)(unsafe.Add(a, uint32(Uu)+uint32(_consts[260])))
	aOr = m.Env.PyDict_SetItem(m, aOp, aOq, pr)
	a = m.M
	if !(BP <= aOr) {
		aZ = BP
		a0 = pr
		a1 = 189
		goto r
	}
	Uv = *(*int32)(unsafe.Add(a, uint32(pr)))
	if 1073741823 < Uv {
		goto hZ
	}
	Uw = Uv + -1
	*(*int32)(unsafe.Add(a, uint32(pr))) = Uw
	if Uw != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, pr)
	a = m.M
hZ:
	aOs = m.G1
	aOt = *(*int32)(unsafe.Add(a, uint32(aOs)+uint32(_consts[261])))
	ps = Fn5681(m, aOt)
	a = m.M
	if ps == 0 {
		s = 1
		r = b
		t = 196
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ps
	aOu = m.G1
	aOv = *(*int32)(unsafe.Add(a, uint32(aOu)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aOv
	pt = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if pt == 0 {
		aZ = BP
		a0 = ps
		a1 = 196
		goto r
	}
	Ux = *(*int32)(unsafe.Add(a, uint32(ps)))
	if 1073741823 < Ux {
		goto h0
	}
	Uy = Ux + -1
	*(*int32)(unsafe.Add(a, uint32(ps))) = Uy
	if Uy != 0 {
		goto h0
	}
	m.Env.X_Py_Dealloc(m, ps)
	a = m.M
h0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pt
	kk = m.G1
	aOw = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aOw
	bBa = *(*int64)(unsafe.Add(a, uint32(kk)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bBa
	bBb = *(*int64)(unsafe.Add(a, uint32(kk)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bBb
	bBc = *(*int64)(unsafe.Add(a, uint32(kk)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bBc
	bBd = *(*int64)(unsafe.Add(a, uint32(kk)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bBd
	bBe = *(*int64)(unsafe.Add(a, uint32(kk)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bBe
	aOx = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aOx
	pu = Fn5685(m, b+48, 13)
	a = m.M
	if pu == 0 {
		Uz = 0
		aB = e
		aC = b
		aD = Uz
		aE = pt
		aF = Uz
		aG = 190
		goto q
	}
	UA = *(*int32)(unsafe.Add(a, uint32(pt)))
	if 1073741823 < UA {
		goto h1
	}
	UB = UA + -1
	*(*int32)(unsafe.Add(a, uint32(pt))) = UB
	if UB != 0 {
		goto h1
	}
	m.Env.X_Py_Dealloc(m, pt)
	a = m.M
h1:
	BQ = 0
	UC = m.G1
	aOy = *(*int32)(unsafe.Add(a, uint32(UC)+uint32(_consts[1])))
	aOz = *(*int32)(unsafe.Add(a, uint32(UC)+uint32(_consts[270])))
	aOA = m.Env.PyDict_SetItem(m, aOy, aOz, pu)
	a = m.M
	if !(BQ <= aOA) {
		aZ = BQ
		a0 = pu
		a1 = 190
		goto r
	}
	UD = *(*int32)(unsafe.Add(a, uint32(pu)))
	if 1073741823 < UD {
		goto h2
	}
	UE = UD + -1
	*(*int32)(unsafe.Add(a, uint32(pu))) = UE
	if UE != 0 {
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
	aOB = m.G1
	aOC = *(*int32)(unsafe.Add(a, uint32(aOB)+uint32(_consts[122])))
	pw = Fn5681(m, aOC)
	a = m.M
	if pw == 0 {
		u = BQ
		v = bl
		w = pv
		goto c
	}
	aOD = m.G1
	aOE = *(*int32)(unsafe.Add(a, uint32(aOD)+uint32(_consts[271])))
	aOF = m.Env.PyDict_SetItem(m, bl, aOE, pw)
	a = m.M
	if !(0 <= aOF) {
		UF = 0
		mO = UF
		mP = pw
		mQ = bl
		mR = UF
		mS = pv
		goto G
	}
	UG = *(*int32)(unsafe.Add(a, uint32(pw)))
	if 1073741823 < UG {
		goto h3
	}
	UH = UG + -1
	*(*int32)(unsafe.Add(a, uint32(pw))) = UH
	if UH != 0 {
		goto h3
	}
	m.Env.X_Py_Dealloc(m, pw)
	a = m.M
h3:
	aOG = m.G1
	aOH = *(*int32)(unsafe.Add(a, uint32(aOG)+uint32(_consts[121])))
	px = Fn5681(m, aOH)
	a = m.M
	if px == 0 {
		goto aY
	}
	aOI = m.G1
	aOJ = *(*int32)(unsafe.Add(a, uint32(aOI)+uint32(_consts[272])))
	aOK = m.Env.PyDict_SetItem(m, bl, aOJ, px)
	a = m.M
	if !(0 <= aOK) {
		UI = 0
		mO = UI
		mP = px
		mQ = bl
		mR = UI
		mS = pv
		goto G
	}
	UJ = *(*int32)(unsafe.Add(a, uint32(px)))
	if 1073741823 < UJ {
		goto h4
	}
	UK = UJ + -1
	*(*int32)(unsafe.Add(a, uint32(px))) = UK
	if UK != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, px)
	a = m.M
h4:
	aOL = m.G1
	aOM = *(*int32)(unsafe.Add(a, uint32(aOL)+uint32(_consts[124])))
	py = Fn5681(m, aOM)
	a = m.M
	if py == 0 {
		goto aY
	}
	aON = m.G1
	aOO = *(*int32)(unsafe.Add(a, uint32(aON)+uint32(_consts[273])))
	aOP = m.Env.PyDict_SetItem(m, bl, aOO, py)
	a = m.M
	if !(0 <= aOP) {
		UL = 0
		mO = UL
		mP = py
		mQ = bl
		mR = UL
		mS = pv
		goto G
	}
	UM = *(*int32)(unsafe.Add(a, uint32(py)))
	if 1073741823 < UM {
		goto h5
	}
	UN = UM + -1
	*(*int32)(unsafe.Add(a, uint32(py))) = UN
	if UN != 0 {
		goto h5
	}
	m.Env.X_Py_Dealloc(m, py)
	a = m.M
h5:
	aOQ = m.G1
	aOR = *(*int32)(unsafe.Add(a, uint32(aOQ)+uint32(_consts[125])))
	pz = Fn5681(m, aOR)
	a = m.M
	if pz == 0 {
		goto aY
	}
	aOS = m.G1
	aOT = *(*int32)(unsafe.Add(a, uint32(aOS)+uint32(_consts[274])))
	aOU = m.Env.PyDict_SetItem(m, bl, aOT, pz)
	a = m.M
	if !(0 <= aOU) {
		UO = 0
		mO = UO
		mP = pz
		mQ = bl
		mR = UO
		mS = pv
		goto G
	}
	UP = *(*int32)(unsafe.Add(a, uint32(pz)))
	if 1073741823 < UP {
		goto h6
	}
	UQ = UP + -1
	*(*int32)(unsafe.Add(a, uint32(pz))) = UQ
	if UQ != 0 {
		goto h6
	}
	m.Env.X_Py_Dealloc(m, pz)
	a = m.M
h6:
	UR = 0
	US = m.G1
	aOV = *(*int32)(unsafe.Add(a, uint32(US)+uint32(_consts[1])))
	aOW = *(*int32)(unsafe.Add(a, uint32(US)+uint32(_consts[275])))
	aOX = m.Env.PyDict_SetItem(m, aOV, aOW, bl)
	a = m.M
	if !(UR <= aOX) {
		aZ = UR
		a0 = bl
		a1 = 209
		goto r
	}
	UT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < UT {
		goto h7
	}
	UU = UT + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = UU
	if UU != 0 {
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
	UV = m.G1
	aOY = *(*int32)(unsafe.Add(a, uint32(UV)+uint32(_consts[276])))
	aOZ = *(*int32)(unsafe.Add(a, uint32(UV)+uint32(_consts[229])))
	aO0 = m.Env.PyDict_SetItem(m, b9, aOY, aOZ)
	a = m.M
	if aO0 < 0 {
		goto aZ
	}
	UW = m.G1
	aO1 = *(*int32)(unsafe.Add(a, uint32(UW)+uint32(_consts[277])))
	aO2 = *(*int32)(unsafe.Add(a, uint32(UW)+uint32(_consts[278])))
	aO3 = m.Env.PyDict_SetItem(m, b9, aO1, aO2)
	a = m.M
	if aO3 < 0 {
		goto aZ
	}
	UX = m.G1
	aO4 = *(*int32)(unsafe.Add(a, uint32(UX)+uint32(_consts[250])))
	aO5 = *(*int32)(unsafe.Add(a, uint32(UX)+uint32(_consts[251])))
	aO6 = m.Env.PyDict_SetItem(m, b9, aO4, aO5)
	a = m.M
	if aO6 < 0 {
		goto aZ
	}
	r1 = m.G1
	UY = 0
	aO7 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[279])))
	aO8 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[253])))
	aO9 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[1])))
	aPa = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[280])))
	g4 = Fn5688(m, r1+848912, UY, aO7, UY, aO8, aO9, aPa)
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
	aPb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g4)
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
	UZ = m.G1
	aPc = *(*int32)(unsafe.Add(a, uint32(UZ)+uint32(_consts[1])))
	aPd = *(*int32)(unsafe.Add(a, uint32(UZ)+uint32(_consts[279])))
	aPe = m.Env.PyDict_SetItem(m, aPc, aPd, g4)
	a = m.M
	if !(0 <= aPe) {
		U0 = 0
		aB = e
		aC = b
		aD = U0
		aE = g4
		aF = U0
		aG = 214
		goto q
	}
	U1 = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < U1 {
		goto h8
	}
	U2 = U1 + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = U2
	if U2 != 0 {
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
	U3 = m.G1
	aPf = *(*int32)(unsafe.Add(a, uint32(U3)+uint32(_consts[281])))
	aPg = *(*int32)(unsafe.Add(a, uint32(U3)+uint32(_consts[282])))
	aPh = m.Env.PyDict_SetItem(m, cY, aPf, aPg)
	a = m.M
	if aPh < 0 {
		goto ao
	}
	U4 = m.G1
	aPi = *(*int32)(unsafe.Add(a, uint32(U4)+uint32(_consts[74])))
	aPj = *(*int32)(unsafe.Add(a, uint32(U4)+uint32(_consts[283])))
	aPk = m.Env.PyDict_SetItem(m, cY, aPi, aPj)
	a = m.M
	if aPk < 0 {
		goto ao
	}
	U5 = m.G1
	aPl = *(*int32)(unsafe.Add(a, uint32(U5)+uint32(_consts[250])))
	aPm = *(*int32)(unsafe.Add(a, uint32(U5)+uint32(_consts[284])))
	aPn = m.Env.PyDict_SetItem(m, cY, aPl, aPm)
	a = m.M
	if aPn < 0 {
		goto ao
	}
	r3 = m.G1
	BR = 0
	aPo = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[285])))
	aPp = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[253])))
	aPq = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[1])))
	aPr = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[286])))
	g5 = Fn5688(m, r3+848928, BR, aPo, BR, aPp, aPq, aPr)
	a = m.M
	if g5 == BR {
		goto ao
	}
	aPs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g5)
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
	U6 = 0
	U7 = m.G1
	aPt = *(*int32)(unsafe.Add(a, uint32(U7)+uint32(_consts[1])))
	aPu = *(*int32)(unsafe.Add(a, uint32(U7)+uint32(_consts[285])))
	aPv = m.Env.PyDict_SetItem(m, aPt, aPu, g5)
	a = m.M
	if !(U6 <= aPv) {
		aZ = U6
		a0 = g5
		a1 = 231
		goto r
	}
	U8 = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < U8 {
		goto h9
	}
	U9 = U8 + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = U9
	if U9 != 0 {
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
	Va = m.G1
	aPw = *(*int32)(unsafe.Add(a, uint32(Va)+uint32(_consts[287])))
	aPx = *(*int32)(unsafe.Add(a, uint32(Va)+uint32(_consts[288])))
	aPy = m.Env.PyDict_SetItem(m, ca, aPw, aPx)
	a = m.M
	if aPy < 0 {
		goto a0
	}
	Vb = m.G1
	aPz = *(*int32)(unsafe.Add(a, uint32(Vb)+uint32(_consts[277])))
	aPA = *(*int32)(unsafe.Add(a, uint32(Vb)+uint32(_consts[278])))
	aPB = m.Env.PyDict_SetItem(m, ca, aPz, aPA)
	a = m.M
	if aPB < 0 {
		goto a0
	}
	Vc = m.G1
	aPC = *(*int32)(unsafe.Add(a, uint32(Vc)+uint32(_consts[250])))
	aPD = *(*int32)(unsafe.Add(a, uint32(Vc)+uint32(_consts[289])))
	aPE = m.Env.PyDict_SetItem(m, ca, aPC, aPD)
	a = m.M
	if aPE < 0 {
		goto a0
	}
	r5 = m.G1
	Vd = 0
	aPF = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[290])))
	aPG = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[253])))
	aPH = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[1])))
	aPI = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[291])))
	g6 = Fn5688(m, r5+848944, Vd, aPF, Vd, aPG, aPH, aPI)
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
	aPJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g6)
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
	Ve = m.G1
	aPK = *(*int32)(unsafe.Add(a, uint32(Ve)+uint32(_consts[1])))
	aPL = *(*int32)(unsafe.Add(a, uint32(Ve)+uint32(_consts[290])))
	aPM = m.Env.PyDict_SetItem(m, aPK, aPL, g6)
	a = m.M
	if !(0 <= aPM) {
		Vf = 0
		aB = e
		aC = b
		aD = Vf
		aE = g6
		aF = Vf
		aG = 258
		goto q
	}
	Vg = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < Vg {
		goto ia
	}
	Vh = Vg + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = Vh
	if Vh != 0 {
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
	Vi = m.G1
	aPN = *(*int32)(unsafe.Add(a, uint32(Vi)+uint32(_consts[255])))
	aPO = *(*int32)(unsafe.Add(a, uint32(Vi)+uint32(_consts[292])))
	aPP = m.Env.PyDict_SetItem(m, cZ, aPN, aPO)
	a = m.M
	if aPP < 0 {
		goto ap
	}
	Vj = m.G1
	aPQ = *(*int32)(unsafe.Add(a, uint32(Vj)+uint32(_consts[293])))
	aPR = *(*int32)(unsafe.Add(a, uint32(Vj)+uint32(_consts[294])))
	aPS = m.Env.PyDict_SetItem(m, cZ, aPQ, aPR)
	a = m.M
	if aPS < 0 {
		goto ap
	}
	Vk = m.G1
	aPT = *(*int32)(unsafe.Add(a, uint32(Vk)+uint32(_consts[250])))
	aPU = *(*int32)(unsafe.Add(a, uint32(Vk)+uint32(_consts[292])))
	aPV = m.Env.PyDict_SetItem(m, cZ, aPT, aPU)
	a = m.M
	if aPV < 0 {
		goto ap
	}
	r7 = m.G1
	BS = 0
	aPW = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[295])))
	aPX = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[253])))
	aPY = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[1])))
	aPZ = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[296])))
	g7 = Fn5688(m, r7+848960, BS, aPW, BS, aPX, aPY, aPZ)
	a = m.M
	if g7 == BS {
		goto ap
	}
	aP0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g7)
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
	Vl = 0
	Vm = m.G1
	aP1 = *(*int32)(unsafe.Add(a, uint32(Vm)+uint32(_consts[1])))
	aP2 = *(*int32)(unsafe.Add(a, uint32(Vm)+uint32(_consts[295])))
	aP3 = m.Env.PyDict_SetItem(m, aP1, aP2, g7)
	a = m.M
	if !(Vl <= aP3) {
		aZ = Vl
		a0 = g7
		a1 = 264
		goto r
	}
	Vn = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < Vn {
		goto ib
	}
	Vo = Vn + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = Vo
	if Vo != 0 {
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
	Vp = m.G1
	aP4 = *(*int32)(unsafe.Add(a, uint32(Vp)+uint32(_consts[276])))
	aP5 = *(*int32)(unsafe.Add(a, uint32(Vp)+uint32(_consts[297])))
	aP6 = m.Env.PyDict_SetItem(m, c0, aP4, aP5)
	a = m.M
	if aP6 < 0 {
		goto gv
	}
	Vq = m.G1
	aP7 = *(*int32)(unsafe.Add(a, uint32(Vq)+uint32(_consts[250])))
	aP8 = *(*int32)(unsafe.Add(a, uint32(Vq)+uint32(_consts[298])))
	aP9 = m.Env.PyDict_SetItem(m, c0, aP7, aP8)
	a = m.M
	if aP9 < 0 {
		goto gv
	}
	r9 = m.G1
	Vr = 0
	aQa = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[299])))
	aQb = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[253])))
	aQc = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[1])))
	aQd = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[300])))
	g8 = Fn5688(m, r9+848976, Vr, aQa, Vr, aQb, aQc, aQd)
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
	aQe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g8)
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
	Vs = m.G1
	aQf = *(*int32)(unsafe.Add(a, uint32(Vs)+uint32(_consts[1])))
	aQg = *(*int32)(unsafe.Add(a, uint32(Vs)+uint32(_consts[299])))
	aQh = m.Env.PyDict_SetItem(m, aQf, aQg, g8)
	a = m.M
	if !(0 <= aQh) {
		Vt = 0
		aB = e
		aC = b
		aD = Vt
		aE = g8
		aF = Vt
		aG = 302
		goto q
	}
	Vu = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < Vu {
		goto ic
	}
	Vv = Vu + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = Vv
	if Vv != 0 {
		goto ic
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
ic:
	aQi = m.G1
	aQj = *(*int32)(unsafe.Add(a, uint32(aQi)+uint32(_consts[64])))
	pD = Fn5681(m, aQj)
	a = m.M
	if pD == 0 {
		s = 1
		r = b
		t = 315
		goto b
	}
	aQk = m.G8
	kl = Fn5684(m, aQk, pD)
	a = m.M
	if kl == 0 {
		Vw = 0
		aB = e
		aC = b
		aD = Vw
		aE = pD
		aF = Vw
		aG = 315
		goto q
	}
	Vx = *(*int32)(unsafe.Add(a, uint32(pD)))
	if 1073741823 < Vx {
		goto id
	}
	Vy = Vx + -1
	*(*int32)(unsafe.Add(a, uint32(pD))) = Vy
	if Vy != 0 {
		goto id
	}
	m.Env.X_Py_Dealloc(m, pD)
	a = m.M
id:
	aQl = m.G1
	aQm = *(*int32)(unsafe.Add(a, uint32(aQl)+uint32(_consts[113])))
	pE = Fn5681(m, aQm)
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
	Vz = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < Vz {
		goto ie
	}
	VA = Vz + -1
	*(*int32)(unsafe.Add(a, uint32(kl))) = VA
	if VA != 0 {
		goto ie
	}
	m.Env.X_Py_Dealloc(m, kl)
	a = m.M
ie:
	VB = *(*int32)(unsafe.Add(a, uint32(pE)))
	if 1073741823 < VB {
		goto ig
	}
	VC = VB + -1
	*(*int32)(unsafe.Add(a, uint32(pE))) = VC
	if VC != 0 {
		goto ig
	}
	m.Env.X_Py_Dealloc(m, pE)
	a = m.M
ig:
	aQn = m.G16
	pH = Fn5684(m, aQn, pG)
	a = m.M
	if pH == 0 {
		GJ = pG
		GK = 315
		goto a1
	}
	VD = *(*int32)(unsafe.Add(a, uint32(pG)))
	if 1073741823 < VD {
		goto ih
	}
	VE = VD + -1
	*(*int32)(unsafe.Add(a, uint32(pG))) = VE
	if VE != 0 {
		goto ih
	}
	m.Env.X_Py_Dealloc(m, pG)
	a = m.M
ih:
	VF = m.G1
	aQo = *(*int32)(unsafe.Add(a, uint32(VF)+uint32(_consts[1])))
	aQp = *(*int32)(unsafe.Add(a, uint32(VF)+uint32(_consts[301])))
	aQq = m.Env.PyDict_SetItem(m, aQo, aQp, pH)
	a = m.M
	if !(0 <= aQq) {
		VG = 0
		aB = e
		aC = b
		aD = VG
		aE = pH
		aF = VG
		aG = 315
		goto q
	}
	VH = *(*int32)(unsafe.Add(a, uint32(pH)))
	if 1073741823 < VH {
		goto ii
	}
	VI = VH + -1
	*(*int32)(unsafe.Add(a, uint32(pH))) = VI
	if VI != 0 {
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
	VJ = m.G1
	aQr = *(*int32)(unsafe.Add(a, uint32(VJ)+uint32(_consts[302])))
	aQs = *(*int32)(unsafe.Add(a, uint32(VJ)+uint32(_consts[303])))
	aQt = m.Env.PyDict_SetItem(m, cb, aQr, aQs)
	a = m.M
	if aQt < 0 {
		goto T
	}
	VK = m.G1
	aQu = *(*int32)(unsafe.Add(a, uint32(VK)+uint32(_consts[304])))
	aQv = *(*int32)(unsafe.Add(a, uint32(VK)+uint32(_consts[64])))
	aQw = m.Env.PyDict_SetItem(m, cb, aQu, aQv)
	a = m.M
	if aQw < 0 {
		goto T
	}
	VL = m.G1
	aQx = *(*int32)(unsafe.Add(a, uint32(VL)+uint32(_consts[255])))
	aQy = *(*int32)(unsafe.Add(a, uint32(VL)+uint32(_consts[82])))
	aQz = m.Env.PyDict_SetItem(m, cb, aQx, aQy)
	a = m.M
	if aQz < 0 {
		goto T
	}
	VM = m.G1
	aQA = *(*int32)(unsafe.Add(a, uint32(VM)+uint32(_consts[250])))
	aQB = *(*int32)(unsafe.Add(a, uint32(VM)+uint32(_consts[82])))
	aQC = m.Env.PyDict_SetItem(m, cb, aQA, aQB)
	a = m.M
	if aQC < 0 {
		goto T
	}
	sc = m.G1
	BT = 0
	aQD = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[305])))
	aQE = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[253])))
	aQF = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[1])))
	aQG = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[306])))
	g9 = Fn5688(m, sc+848992, BT, aQD, BT, aQE, aQF, aQG)
	a = m.M
	if g9 == BT {
		goto T
	}
	aQH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g9)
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
	VN = m.G1
	aQI = *(*int32)(unsafe.Add(a, uint32(VN)+uint32(_consts[1])))
	aQJ = *(*int32)(unsafe.Add(a, uint32(VN)+uint32(_consts[305])))
	aQK = m.Env.PyDict_SetItem(m, aQI, aQJ, g9)
	a = m.M
	if !(0 <= aQK) {
		GJ = g9
		GK = 318
		goto a1
	}
	VO = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < VO {
		goto ij
	}
	VP = VO + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = VP
	if VP != 0 {
		goto ij
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
ij:
	aQL = m.G1
	aQM = *(*int32)(unsafe.Add(a, uint32(aQL)+uint32(_consts[114])))
	ha = Fn5681(m, aQM)
	a = m.M
	if ha == 0 {
		s = 1
		r = b
		t = 353
		goto b
	}
	aQN = m.G1
	aQO = *(*int32)(unsafe.Add(a, uint32(aQN)+uint32(_consts[120])))
	km = Fn5681(m, aQO)
	a = m.M
	if km == 0 {
		GJ = ha
		GK = 354
		goto a1
	}
	aQP = m.G1
	aQQ = *(*int32)(unsafe.Add(a, uint32(aQP)+uint32(_consts[115])))
	pI = Fn5681(m, aQQ)
	a = m.M
	if pI == 0 {
		ayw = ha
		ayx = km
		ayy = 355
		goto gw
	}
	aQR = m.G1
	aQS = *(*int32)(unsafe.Add(a, uint32(aQR)+uint32(_consts[116])))
	pJ = Fn5681(m, aQS)
	a = m.M
	if pJ == 0 {
		VQ = 0
		ays = VQ
		ayt = VQ
		ayu = 356
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pJ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = km
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ha
	pK = m.Env.PyTuple_FromArray(m, b+48, int32(4))
	a = m.M
	if pK == 0 {
		ays = 0
		ayt = pJ
		ayu = 353
		goto gx
	}
	VR = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < VR {
		goto ik
	}
	VS = VR + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = VS
	if VS != 0 {
		goto ik
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
ik:
	VT = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < VT {
		goto il
	}
	VU = VT + -1
	*(*int32)(unsafe.Add(a, uint32(km))) = VU
	if VU != 0 {
		goto il
	}
	m.Env.X_Py_Dealloc(m, km)
	a = m.M
il:
	VV = *(*int32)(unsafe.Add(a, uint32(pI)))
	if 1073741823 < VV {
		goto im
	}
	VW = VV + -1
	*(*int32)(unsafe.Add(a, uint32(pI))) = VW
	if VW != 0 {
		goto im
	}
	m.Env.X_Py_Dealloc(m, pI)
	a = m.M
im:
	VX = *(*int32)(unsafe.Add(a, uint32(pJ)))
	if 1073741823 < VX {
		goto in
	}
	VY = VX + -1
	*(*int32)(unsafe.Add(a, uint32(pJ))) = VY
	if VY != 0 {
		goto in
	}
	m.Env.X_Py_Dealloc(m, pJ)
	a = m.M
in:
	VZ = m.G1
	aQT = *(*int32)(unsafe.Add(a, uint32(VZ)+uint32(_consts[1])))
	aQU = *(*int32)(unsafe.Add(a, uint32(VZ)+uint32(_consts[307])))
	aQV = m.Env.PyDict_SetItem(m, aQT, aQU, pK)
	a = m.M
	if !(0 <= aQV) {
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
	V0 = *(*int32)(unsafe.Add(a, uint32(pK)))
	if 1073741823 < V0 {
		goto io
	}
	V1 = V0 + -1
	*(*int32)(unsafe.Add(a, uint32(pK))) = V1
	if V1 != 0 {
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
	V2 = m.G1
	aQW = *(*int32)(unsafe.Add(a, uint32(V2)+uint32(_consts[308])))
	aQX = *(*int32)(unsafe.Add(a, uint32(V2)+uint32(_consts[309])))
	aQY = m.Env.PyDict_SetItem(m, dQ, aQW, aQX)
	a = m.M
	if aQY < 0 {
		goto a2
	}
	V3 = m.G1
	aQZ = *(*int32)(unsafe.Add(a, uint32(V3)+uint32(_consts[250])))
	aQ0 = *(*int32)(unsafe.Add(a, uint32(V3)+uint32(_consts[310])))
	aQ1 = m.Env.PyDict_SetItem(m, dQ, aQZ, aQ0)
	a = m.M
	if aQ1 < 0 {
		goto a2
	}
	se = m.G1
	BU = 0
	aQ2 = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[311])))
	aQ3 = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[253])))
	aQ4 = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[1])))
	aQ5 = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[312])))
	hb = Fn5688(m, se+849008, BU, aQ2, BU, aQ3, aQ4, aQ5)
	a = m.M
	if hb == BU {
		goto a2
	}
	aQ6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hb)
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
	V4 = m.G1
	aQ7 = *(*int32)(unsafe.Add(a, uint32(V4)+uint32(_consts[1])))
	aQ8 = *(*int32)(unsafe.Add(a, uint32(V4)+uint32(_consts[311])))
	aQ9 = m.Env.PyDict_SetItem(m, aQ7, aQ8, hb)
	a = m.M
	if !(0 <= aQ9) {
		mU = e
		mV = b
		mW = 0
		mX = hb
		mY = 361
		goto af
	}
	V5 = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < V5 {
		goto ip
	}
	V6 = V5 + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = V6
	if V6 != 0 {
		goto ip
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
ip:
	aRa = m.G22
	aRb = *(*int32)(unsafe.Add(a, uint32(aRa)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aRb
	bm = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bm == 0 {
		s = 1
		r = b
		t = 392
		goto b
	}
	V7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < V7 {
		goto rS
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = V7 + 1
rS:
	bN = Fn5689(m, bm)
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
	V8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < V8 {
		goto iq
	}
	V9 = V8 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = V9
	if V9 != 0 {
		goto iq
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
iq:
	yX = 392
	dR = Fn5690(m, bN)
	a = m.M
	if dR == 0 {
		Wa = 0
		mO = Wa
		mP = Wa
		mQ = bN
		mR = bm
		mS = yX
		goto G
	}
	BW = m.G1
	Wb = *(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[313])))
	aRc = *(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[253])))
	aRd = *(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[314])))
	dS = Fn5691(m, dR, bN, Wb, Wb, aRc, aRd)
	a = m.M
	if dS == 0 {
		Wc = 0
		ayp = Wc
		ayq = Wc
		goto gy
	}
	if bN == bm {
		goto rT
	}
	aRe = m.G1
	aRf = m.Env.PyDict_SetItemString(m, dS, aRe+96764, bm)
	a = m.M
	if !(0 <= aRf) {
		ayp = 0
		ayq = dS
		goto gy
	}
rT:
	Wd = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < Wd {
		goto ir
	}
	We = Wd + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = We
	if We != 0 {
		goto ir
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ir:
	aRg = m.G1
	aRh = *(*int32)(unsafe.Add(a, uint32(aRg)+uint32(_consts[313])))
	kn = Fn5692(m, dR, aRh, bN, dS)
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
	aRi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kn)
	a = m.M
	Wf = m.G1
	aRj = *(*int32)(unsafe.Add(a, uint32(Wf)+uint32(_consts[1])))
	aRk = *(*int32)(unsafe.Add(a, uint32(Wf)+uint32(_consts[313])))
	aRl = m.Env.PyDict_SetItem(m, aRj, aRk, kn)
	a = m.M
	if !(0 <= aRl) {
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
	Wg = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < Wg {
		goto is
	}
	Wh = Wg + -1
	*(*int32)(unsafe.Add(a, uint32(kn))) = Wh
	if Wh != 0 {
		goto is
	}
	m.Env.X_Py_Dealloc(m, kn)
	a = m.M
is:
	Wi = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < Wi {
		goto it
	}
	Wj = Wi + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = Wj
	if Wj != 0 {
		goto it
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
it:
	Wk = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < Wk {
		goto iu
	}
	Wl = Wk + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = Wl
	if Wl != 0 {
		goto iu
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
iu:
	Wm = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < Wm {
		goto iv
	}
	Wn = Wm + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = Wn
	if Wn != 0 {
		goto iv
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
iv:
	yZ = m.G1
	aRm = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[4])))
	Wo = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[315])))
	aRn = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[253])))
	aRo = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[316])))
	c = Fn5691(m, 0, aRm, Wo, Wo, aRn, aRo)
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
	Wp = m.G1
	aRp = *(*int32)(unsafe.Add(a, uint32(Wp)+uint32(_consts[317])))
	aRq = *(*int32)(unsafe.Add(a, uint32(Wp)+uint32(_consts[318])))
	aRr = m.Env.PyDict_SetItem(m, dT, aRp, aRq)
	a = m.M
	if aRr < 0 {
		goto a3
	}
	Wq = m.G1
	aRs = *(*int32)(unsafe.Add(a, uint32(Wq)+uint32(_consts[319])))
	aRt = *(*int32)(unsafe.Add(a, uint32(Wq)+uint32(_consts[318])))
	aRu = m.Env.PyDict_SetItem(m, dT, aRs, aRt)
	a = m.M
	if aRu < 0 {
		goto a3
	}
	aRv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aRw = m.G16
	aRx = m.G1
	Wr = *(*int32)(unsafe.Add(a, uint32(aRx)+uint32(_consts[320])))
	if aRv != aRw {
		goto rU
	}
	aRy = m.Env.PyDict_SetItem(m, c, Wr, dT)
	a = m.M
	Ws = aRy
rV:
	if Ws < 0 {
		goto a3
	}
	Wt = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < Wt {
		goto iw
	}
	Wu = Wt + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = Wu
	if Wu != 0 {
		goto iw
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
iw:
	aRA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aRB = m.G16
	Wv = m.G1
	Ww = *(*int32)(unsafe.Add(a, uint32(Wv)+uint32(_consts[321])))
	Wx = *(*int32)(unsafe.Add(a, uint32(Wv)+uint32(_consts[322])))
	if aRA != aRB {
		goto rW
	}
	aRC = m.Env.PyDict_SetItem(m, c, Wx, Ww)
	a = m.M
	Wy = aRC
rX:
	BZ = 0
	if BZ <= Wy {
		goto rY
	}
	Wz = 0
	w0 = Wz
	w1 = Wz
	w2 = 399
	w3 = BZ
	goto V
rU:
	aRz = m.Env.PyObject_SetItem(m, c, Wr, dT)
	a = m.M
	Ws = aRz
	goto rV
rW:
	aRD = m.Env.PyObject_SetItem(m, c, Wx, Ww)
	a = m.M
	Wy = aRD
	goto rX
rY:
	cc = m.Env.PyDict_New(m)
	a = m.M
	if cc == 0 {
		WA = 0
		w0 = WA
		w1 = WA
		w2 = 408
		w3 = BZ
		goto V
	}
	WB = m.G1
	aRE = *(*int32)(unsafe.Add(a, uint32(WB)+uint32(_consts[323])))
	aRF = *(*int32)(unsafe.Add(a, uint32(WB)+uint32(_consts[147])))
	aRG = m.Env.PyDict_SetItem(m, cc, aRE, aRF)
	a = m.M
	if aRG < 0 {
		goto U
	}
	WC = m.G1
	aRH = *(*int32)(unsafe.Add(a, uint32(WC)+uint32(_consts[324])))
	aRI = *(*int32)(unsafe.Add(a, uint32(WC)+uint32(_consts[325])))
	aRJ = m.Env.PyDict_SetItem(m, cc, aRH, aRI)
	a = m.M
	if aRJ < 0 {
		goto U
	}
	WD = m.G1
	aRK = *(*int32)(unsafe.Add(a, uint32(WD)+uint32(_consts[326])))
	aRL = *(*int32)(unsafe.Add(a, uint32(WD)+uint32(_consts[327])))
	aRM = m.Env.PyDict_SetItem(m, cc, aRK, aRL)
	a = m.M
	if aRM < 0 {
		goto U
	}
	WE = m.G1
	aRN = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[250])))
	aRO = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[284])))
	aRP = m.Env.PyDict_SetItem(m, cc, aRN, aRO)
	a = m.M
	if aRP < 0 {
		goto U
	}
	sg = m.G1
	B0 = 0
	aRQ = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[328])))
	aRR = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[253])))
	aRS = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[1])))
	aRT = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[329])))
	c1 = Fn5688(m, sg+849024, B0, aRQ, B0, aRR, aRS, aRT)
	a = m.M
	if c1 == B0 {
		goto U
	}
	aRU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c1)
	a = m.M
	aRV = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(aRV)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(c1)+64)) = B1
	WF = *(*int32)(unsafe.Add(a, uint32(B1)))
	if 1073741823 < WF {
		goto rZ
	}
	*(*int32)(unsafe.Add(a, uint32(B1))) = WF + 1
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
	aRW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aRX = m.G16
	aRY = m.G1
	WG = *(*int32)(unsafe.Add(a, uint32(aRY)+uint32(_consts[331])))
	if aRW != aRX {
		goto r0
	}
	aRZ = m.Env.PyDict_SetItem(m, c, WG, c1)
	a = m.M
	WH = aRZ
r1:
	if 0 <= WH {
		goto r2
	}
	ak = 0
	al = d
	am = c
	an = c1
	ao = 408
	goto g
r0:
	aR0 = m.Env.PyObject_SetItem(m, c, WG, c1)
	a = m.M
	WH = aR0
	goto r1
r2:
	WI = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < WI {
		goto ix
	}
	WJ = WI + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = WJ
	if WJ != 0 {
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
	aR1 = m.G1
	aR2 = *(*int32)(unsafe.Add(a, uint32(aR1)+uint32(_consts[257])))
	hc = Fn5681(m, aR2)
	a = m.M
	if hc == 0 {
		aA = 425
		goto m
	}
	aR3 = m.G1
	aR4 = *(*int32)(unsafe.Add(a, uint32(aR3)+uint32(_consts[87])))
	hd = Fn5681(m, aR4)
	a = m.M
	if hd == 0 {
		mM = 425
		mN = hc
		goto H
	}
	aR5 = m.G1
	WK = *(*int32)(unsafe.Add(a, uint32(aR5)+uint32(_consts[332])))
	aR6 = *(*int32)(unsafe.Add(a, uint32(hd)+4))
	WL = *(*int32)(unsafe.Add(a, uint32(aR6)+72))
	if WL == 0 {
		goto r3
	}
	aR7 = m.T0[WL].(func(*base.Module, int32, int32) int32)(m, hd, WK)
	a = m.M
	pL = aR7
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
	aR8 = m.Env.PyObject_GetAttr(m, hd, WK)
	a = m.M
	pL = aR8
	goto r4
r5:
	WM = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < WM {
		goto iy
	}
	WN = WM + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = WN
	if WN != 0 {
		goto iy
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
iy:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	si = Fn5687(m, pL, b+52, -2147483648)
	a = m.M
	WO = *(*int32)(unsafe.Add(a, uint32(pL)))
	if 1073741823 < WO {
		goto iz
	}
	WP = WO + -1
	*(*int32)(unsafe.Add(a, uint32(pL))) = WP
	if WP != 0 {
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
	pM = Fn5687(m, hc, b+52, -2147483647)
	a = m.M
	WQ = *(*int32)(unsafe.Add(a, uint32(si)))
	if 1073741823 < WQ {
		goto iA
	}
	WR = WQ + -1
	*(*int32)(unsafe.Add(a, uint32(si))) = WR
	if WR != 0 {
		goto iA
	}
	m.Env.X_Py_Dealloc(m, si)
	a = m.M
iA:
	WS = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < WS {
		goto iB
	}
	WT = WS + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = WT
	if WT != 0 {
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
	aR9 = m.G27
	aSa = m.Env.PyDict_SetItem(m, q, aR9, pM)
	a = m.M
	if !(0 <= aSa) {
		bb = 0
		bc = pM
		bd = d
		be = c
		bf = q
		bg = aT
		goto t
	}
	WU = *(*int32)(unsafe.Add(a, uint32(pM)))
	if 1073741823 < WU {
		goto iC
	}
	WV = WU + -1
	*(*int32)(unsafe.Add(a, uint32(pM))) = WV
	if WV != 0 {
		goto iC
	}
	m.Env.X_Py_Dealloc(m, pM)
	a = m.M
iC:
	aSb = m.G1
	aSc = *(*int32)(unsafe.Add(a, uint32(aSb)+uint32(_consts[257])))
	he = Fn5681(m, aSc)
	a = m.M
	if he == 0 {
		goto gz
	}
	aSd = m.G1
	aSe = *(*int32)(unsafe.Add(a, uint32(aSd)+uint32(_consts[87])))
	hf = Fn5681(m, aSe)
	a = m.M
	if hf == 0 {
		wY = he
		wZ = 426
		goto W
	}
	aSf = m.G1
	WW = *(*int32)(unsafe.Add(a, uint32(aSf)+uint32(_consts[333])))
	aSg = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	WX = *(*int32)(unsafe.Add(a, uint32(aSg)+72))
	if WX == 0 {
		goto r6
	}
	aSh = m.T0[WX].(func(*base.Module, int32, int32) int32)(m, hf, WW)
	a = m.M
	pN = aSh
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
	aSi = m.Env.PyObject_GetAttr(m, hf, WW)
	a = m.M
	pN = aSi
	goto r7
r8:
	WY = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < WY {
		goto iD
	}
	WZ = WY + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = WZ
	if WZ != 0 {
		goto iD
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
iD:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sj = Fn5687(m, pN, b+52, -2147483648)
	a = m.M
	W0 = *(*int32)(unsafe.Add(a, uint32(pN)))
	if 1073741823 < W0 {
		goto iE
	}
	W1 = W0 + -1
	*(*int32)(unsafe.Add(a, uint32(pN))) = W1
	if W1 != 0 {
		goto iE
	}
	m.Env.X_Py_Dealloc(m, pN)
	a = m.M
iE:
	if sj == 0 {
		aya = he
		ayb = 426
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sj
	pO = Fn5687(m, he, b+52, -2147483647)
	a = m.M
	W2 = *(*int32)(unsafe.Add(a, uint32(sj)))
	if 1073741823 < W2 {
		goto iF
	}
	W3 = W2 + -1
	*(*int32)(unsafe.Add(a, uint32(sj))) = W3
	if W3 != 0 {
		goto iF
	}
	m.Env.X_Py_Dealloc(m, sj)
	a = m.M
iF:
	W4 = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < W4 {
		goto iG
	}
	W5 = W4 + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = W5
	if W5 != 0 {
		goto iG
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
iG:
	if pO == 0 {
		goto gz
	}
	aSj = m.G31
	aSk = m.Env.PyDict_SetItem(m, q, aSj, pO)
	a = m.M
	if !(0 <= aSk) {
		bb = 0
		bc = pO
		bd = d
		be = c
		bf = q
		bg = aT
		goto t
	}
	W6 = *(*int32)(unsafe.Add(a, uint32(pO)))
	if 1073741823 < W6 {
		goto iH
	}
	W7 = W6 + -1
	*(*int32)(unsafe.Add(a, uint32(pO))) = W7
	if W7 != 0 {
		goto iH
	}
	m.Env.X_Py_Dealloc(m, pO)
	a = m.M
iH:
	aSl = m.G1
	aSm = *(*int32)(unsafe.Add(a, uint32(aSl)+uint32(_consts[257])))
	hg = Fn5681(m, aSm)
	a = m.M
	if hg == 0 {
		aA = 427
		goto m
	}
	aSn = m.G1
	aSo = *(*int32)(unsafe.Add(a, uint32(aSn)+uint32(_consts[87])))
	hh = Fn5681(m, aSo)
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
	aSp = m.G1
	W8 = *(*int32)(unsafe.Add(a, uint32(aSp)+uint32(_consts[334])))
	aSq = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	W9 = *(*int32)(unsafe.Add(a, uint32(aSq)+72))
	if W9 == 0 {
		goto r9
	}
	aSr = m.T0[W9].(func(*base.Module, int32, int32) int32)(m, hh, W8)
	a = m.M
	pP = aSr
sa:
	if pP != 0 {
		goto sb
	}
	B3 = 0
	ax3 = hg
	ax4 = hh
	ax5 = 427
	ax6 = B3
	ax7 = B3
	ax8 = B3
	goto gD
r9:
	aSs = m.Env.PyObject_GetAttr(m, hh, W8)
	a = m.M
	pP = aSs
	goto sa
sb:
	Xa = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < Xa {
		goto iI
	}
	Xb = Xa + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = Xb
	if Xb != 0 {
		goto iI
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
iI:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sk = Fn5687(m, pP, b+52, -2147483648)
	a = m.M
	Xc = *(*int32)(unsafe.Add(a, uint32(pP)))
	if 1073741823 < Xc {
		goto iJ
	}
	Xd = Xc + -1
	*(*int32)(unsafe.Add(a, uint32(pP))) = Xd
	if Xd != 0 {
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
	pQ = Fn5687(m, hg, b+52, -2147483647)
	a = m.M
	Xe = *(*int32)(unsafe.Add(a, uint32(sk)))
	if 1073741823 < Xe {
		goto iK
	}
	Xf = Xe + -1
	*(*int32)(unsafe.Add(a, uint32(sk))) = Xf
	if Xf != 0 {
		goto iK
	}
	m.Env.X_Py_Dealloc(m, sk)
	a = m.M
iK:
	Xg = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < Xg {
		goto iL
	}
	Xh = Xg + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = Xh
	if Xh != 0 {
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
	aSt = m.G26
	aSu = m.Env.PyDict_SetItem(m, q, aSt, pQ)
	a = m.M
	if !(0 <= aSu) {
		bb = 0
		bc = pQ
		bd = d
		be = c
		bf = q
		bg = aT
		goto t
	}
	Xi = *(*int32)(unsafe.Add(a, uint32(pQ)))
	if 1073741823 < Xi {
		goto iM
	}
	Xj = Xi + -1
	*(*int32)(unsafe.Add(a, uint32(pQ))) = Xj
	if Xj != 0 {
		goto iM
	}
	m.Env.X_Py_Dealloc(m, pQ)
	a = m.M
iM:
	aSv = m.G1
	aSw = *(*int32)(unsafe.Add(a, uint32(aSv)+uint32(_consts[257])))
	hi = Fn5681(m, aSw)
	a = m.M
	if hi == 0 {
		aA = 428
		goto m
	}
	aSx = m.G1
	aSy = *(*int32)(unsafe.Add(a, uint32(aSx)+uint32(_consts[87])))
	hj = Fn5681(m, aSy)
	a = m.M
	if hj == 0 {
		mM = 428
		mN = hi
		goto H
	}
	aSz = m.G1
	Xk = *(*int32)(unsafe.Add(a, uint32(aSz)+uint32(_consts[335])))
	aSA = *(*int32)(unsafe.Add(a, uint32(hj)+4))
	Xl = *(*int32)(unsafe.Add(a, uint32(aSA)+72))
	if Xl == 0 {
		goto sc
	}
	aSB = m.T0[Xl].(func(*base.Module, int32, int32) int32)(m, hj, Xk)
	a = m.M
	pR = aSB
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
	aSC = m.Env.PyObject_GetAttr(m, hj, Xk)
	a = m.M
	pR = aSC
	goto sd
se:
	Xm = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < Xm {
		goto iN
	}
	Xn = Xm + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = Xn
	if Xn != 0 {
		goto iN
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
iN:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sl = Fn5687(m, pR, b+52, -2147483648)
	a = m.M
	Xo = *(*int32)(unsafe.Add(a, uint32(pR)))
	if 1073741823 < Xo {
		goto iO
	}
	Xp = Xo + -1
	*(*int32)(unsafe.Add(a, uint32(pR))) = Xp
	if Xp != 0 {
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
	pS = Fn5687(m, hi, b+52, -2147483647)
	a = m.M
	Xq = *(*int32)(unsafe.Add(a, uint32(sl)))
	if 1073741823 < Xq {
		goto iP
	}
	Xr = Xq + -1
	*(*int32)(unsafe.Add(a, uint32(sl))) = Xr
	if Xr != 0 {
		goto iP
	}
	m.Env.X_Py_Dealloc(m, sl)
	a = m.M
iP:
	Xs = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < Xs {
		goto iQ
	}
	Xt = Xs + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = Xt
	if Xt != 0 {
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
	aSD = m.G10
	aSE = m.Env.PyDict_SetItem(m, q, aSD, pS)
	a = m.M
	if !(0 <= aSE) {
		bb = 0
		bc = pS
		bd = d
		be = c
		bf = q
		bg = aT
		goto t
	}
	Xu = *(*int32)(unsafe.Add(a, uint32(pS)))
	if 1073741823 < Xu {
		goto iR
	}
	Xv = Xu + -1
	*(*int32)(unsafe.Add(a, uint32(pS))) = Xv
	if Xv != 0 {
		goto iR
	}
	m.Env.X_Py_Dealloc(m, pS)
	a = m.M
iR:
	aSF = m.G1
	aSG = *(*int32)(unsafe.Add(a, uint32(aSF)+uint32(_consts[257])))
	hk = Fn5681(m, aSG)
	a = m.M
	if hk == 0 {
		goto gE
	}
	aSH = m.G1
	aSI = *(*int32)(unsafe.Add(a, uint32(aSH)+uint32(_consts[87])))
	hl = Fn5681(m, aSI)
	a = m.M
	if hl == 0 {
		wY = hk
		wZ = 429
		goto W
	}
	aSJ = m.G1
	Xw = *(*int32)(unsafe.Add(a, uint32(aSJ)+uint32(_consts[336])))
	aSK = *(*int32)(unsafe.Add(a, uint32(hl)+4))
	Xx = *(*int32)(unsafe.Add(a, uint32(aSK)+72))
	if Xx == 0 {
		goto sf
	}
	aSL = m.T0[Xx].(func(*base.Module, int32, int32) int32)(m, hl, Xw)
	a = m.M
	pT = aSL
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
	aSM = m.Env.PyObject_GetAttr(m, hl, Xw)
	a = m.M
	pT = aSM
	goto sg
sh:
	Xy = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < Xy {
		goto iS
	}
	Xz = Xy + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = Xz
	if Xz != 0 {
		goto iS
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
iS:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sm = Fn5687(m, pT, b+52, -2147483648)
	a = m.M
	XA = *(*int32)(unsafe.Add(a, uint32(pT)))
	if 1073741823 < XA {
		goto iT
	}
	XB = XA + -1
	*(*int32)(unsafe.Add(a, uint32(pT))) = XB
	if XB != 0 {
		goto iT
	}
	m.Env.X_Py_Dealloc(m, pT)
	a = m.M
iT:
	if sm == 0 {
		aya = hk
		ayb = 429
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sm
	pU = Fn5687(m, hk, b+52, -2147483647)
	a = m.M
	XC = *(*int32)(unsafe.Add(a, uint32(sm)))
	if 1073741823 < XC {
		goto iU
	}
	XD = XC + -1
	*(*int32)(unsafe.Add(a, uint32(sm))) = XD
	if XD != 0 {
		goto iU
	}
	m.Env.X_Py_Dealloc(m, sm)
	a = m.M
iU:
	XE = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < XE {
		goto iV
	}
	XF = XE + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = XF
	if XF != 0 {
		goto iV
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
iV:
	if pU == 0 {
		goto gE
	}
	aSN = m.G47
	aSO = m.Env.PyDict_SetItem(m, q, aSN, pU)
	a = m.M
	if !(0 <= aSO) {
		bb = 0
		bc = pU
		bd = d
		be = c
		bf = q
		bg = aT
		goto t
	}
	XG = *(*int32)(unsafe.Add(a, uint32(pU)))
	if 1073741823 < XG {
		goto iW
	}
	XH = XG + -1
	*(*int32)(unsafe.Add(a, uint32(pU))) = XH
	if XH != 0 {
		goto iW
	}
	m.Env.X_Py_Dealloc(m, pU)
	a = m.M
iW:
	aSP = m.G1
	aSQ = *(*int32)(unsafe.Add(a, uint32(aSP)+uint32(_consts[257])))
	hm = Fn5681(m, aSQ)
	a = m.M
	if hm == 0 {
		aA = 430
		goto m
	}
	aSR = m.G1
	aSS = *(*int32)(unsafe.Add(a, uint32(aSR)+uint32(_consts[87])))
	hn = Fn5681(m, aSS)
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
	aST = m.G1
	XI = *(*int32)(unsafe.Add(a, uint32(aST)+uint32(_consts[337])))
	aSU = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	XJ = *(*int32)(unsafe.Add(a, uint32(aSU)+72))
	if XJ == 0 {
		goto si
	}
	aSV = m.T0[XJ].(func(*base.Module, int32, int32) int32)(m, hn, XI)
	a = m.M
	pV = aSV
sj:
	if pV != 0 {
		goto sk
	}
	B6 = 0
	ax3 = hm
	ax4 = hn
	ax5 = 430
	ax6 = B6
	ax7 = B6
	ax8 = B6
	goto gD
si:
	aSW = m.Env.PyObject_GetAttr(m, hn, XI)
	a = m.M
	pV = aSW
	goto sj
sk:
	XK = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < XK {
		goto iX
	}
	XL = XK + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = XL
	if XL != 0 {
		goto iX
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
iX:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sn = Fn5687(m, pV, b+52, -2147483648)
	a = m.M
	XM = *(*int32)(unsafe.Add(a, uint32(pV)))
	if 1073741823 < XM {
		goto iY
	}
	XN = XM + -1
	*(*int32)(unsafe.Add(a, uint32(pV))) = XN
	if XN != 0 {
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
	pW = Fn5687(m, hm, b+52, -2147483647)
	a = m.M
	XO = *(*int32)(unsafe.Add(a, uint32(sn)))
	if 1073741823 < XO {
		goto iZ
	}
	XP = XO + -1
	*(*int32)(unsafe.Add(a, uint32(sn))) = XP
	if XP != 0 {
		goto iZ
	}
	m.Env.X_Py_Dealloc(m, sn)
	a = m.M
iZ:
	XQ = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < XQ {
		goto i0
	}
	XR = XQ + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = XR
	if XR != 0 {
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
	aSX = m.G43
	aSY = m.Env.PyDict_SetItem(m, q, aSX, pW)
	a = m.M
	if !(0 <= aSY) {
		bb = 0
		bc = pW
		bd = d
		be = c
		bf = q
		bg = aT
		goto t
	}
	XS = *(*int32)(unsafe.Add(a, uint32(pW)))
	if 1073741823 < XS {
		goto i1
	}
	XT = XS + -1
	*(*int32)(unsafe.Add(a, uint32(pW))) = XT
	if XT != 0 {
		goto i1
	}
	m.Env.X_Py_Dealloc(m, pW)
	a = m.M
i1:
	aSZ = m.G1
	aS0 = *(*int32)(unsafe.Add(a, uint32(aSZ)+uint32(_consts[257])))
	ho = Fn5681(m, aS0)
	a = m.M
	if ho == 0 {
		aA = 431
		goto m
	}
	aS1 = m.G1
	aS2 = *(*int32)(unsafe.Add(a, uint32(aS1)+uint32(_consts[87])))
	hp = Fn5681(m, aS2)
	a = m.M
	if hp == 0 {
		mM = 431
		mN = ho
		goto H
	}
	aS3 = m.G1
	XU = *(*int32)(unsafe.Add(a, uint32(aS3)+uint32(_consts[338])))
	aS4 = *(*int32)(unsafe.Add(a, uint32(hp)+4))
	XV = *(*int32)(unsafe.Add(a, uint32(aS4)+72))
	if XV == 0 {
		goto sl
	}
	aS5 = m.T0[XV].(func(*base.Module, int32, int32) int32)(m, hp, XU)
	a = m.M
	pX = aS5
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
	aS6 = m.Env.PyObject_GetAttr(m, hp, XU)
	a = m.M
	pX = aS6
	goto sm
sn:
	XW = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < XW {
		goto i2
	}
	XX = XW + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = XX
	if XX != 0 {
		goto i2
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
i2:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	so = Fn5687(m, pX, b+52, -2147483648)
	a = m.M
	XY = *(*int32)(unsafe.Add(a, uint32(pX)))
	if 1073741823 < XY {
		goto i3
	}
	XZ = XY + -1
	*(*int32)(unsafe.Add(a, uint32(pX))) = XZ
	if XZ != 0 {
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
	pY = Fn5687(m, ho, b+52, -2147483647)
	a = m.M
	X0 = *(*int32)(unsafe.Add(a, uint32(so)))
	if 1073741823 < X0 {
		goto i4
	}
	X1 = X0 + -1
	*(*int32)(unsafe.Add(a, uint32(so))) = X1
	if X1 != 0 {
		goto i4
	}
	m.Env.X_Py_Dealloc(m, so)
	a = m.M
i4:
	X2 = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < X2 {
		goto i5
	}
	X3 = X2 + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = X3
	if X3 != 0 {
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
	aS7 = m.G1
	aS8 = *(*int32)(unsafe.Add(a, uint32(aS7)+uint32(_consts[247])))
	aS9 = m.Env.PyDict_SetItem(m, q, aS8, pY)
	a = m.M
	if !(0 <= aS9) {
		bb = 0
		bc = pY
		bd = d
		be = c
		bf = q
		bg = aT
		goto t
	}
	X4 = *(*int32)(unsafe.Add(a, uint32(pY)))
	if 1073741823 < X4 {
		goto i6
	}
	X5 = X4 + -1
	*(*int32)(unsafe.Add(a, uint32(pY))) = X5
	if X5 != 0 {
		goto i6
	}
	m.Env.X_Py_Dealloc(m, pY)
	a = m.M
i6:
	aTa = m.G1
	aTb = *(*int32)(unsafe.Add(a, uint32(aTa)+uint32(_consts[24])))
	hq = Fn5681(m, aTb)
	a = m.M
	if hq == 0 {
		aA = 432
		goto m
	}
	aTc = m.G1
	X6 = *(*int32)(unsafe.Add(a, uint32(aTc)+uint32(_consts[244])))
	aTd = *(*int32)(unsafe.Add(a, uint32(hq)+4))
	X7 = *(*int32)(unsafe.Add(a, uint32(aTd)+72))
	if X7 == 0 {
		goto so
	}
	aTe = m.T0[X7].(func(*base.Module, int32, int32) int32)(m, hq, X6)
	a = m.M
	bO = aTe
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
	aTf = m.Env.PyObject_GetAttr(m, hq, X6)
	a = m.M
	bO = aTf
	goto sp
sq:
	X8 = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < X8 {
		goto i7
	}
	X9 = X8 + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = X9
	if X9 != 0 {
		goto i7
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
i7:
	aTg = m.G1
	aTh = *(*int32)(unsafe.Add(a, uint32(aTg)+uint32(_consts[257])))
	hr = Fn5681(m, aTh)
	a = m.M
	if hr == 0 {
		z3 = 432
		z4 = bO
		goto aq
	}
	aTi = m.G1
	aTj = *(*int32)(unsafe.Add(a, uint32(aTi)+uint32(_consts[87])))
	hs = Fn5681(m, aTj)
	a = m.M
	if hs == 0 {
		Ya = 0
		f = e
		g = b
		h = Ya
		i = hr
		j = Ya
		k = d
		l = c
		n = q
		o = 432
		p = bO
		goto a
	}
	aTk = m.G1
	Yb = *(*int32)(unsafe.Add(a, uint32(aTk)+uint32(_consts[339])))
	aTl = *(*int32)(unsafe.Add(a, uint32(hs)+4))
	Yc = *(*int32)(unsafe.Add(a, uint32(aTl)+72))
	if Yc == 0 {
		goto sr
	}
	aTm = m.T0[Yc].(func(*base.Module, int32, int32) int32)(m, hs, Yb)
	a = m.M
	pZ = aTm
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
	aTn = m.Env.PyObject_GetAttr(m, hs, Yb)
	a = m.M
	pZ = aTn
	goto ss
st:
	Yd = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < Yd {
		goto i8
	}
	Ye = Yd + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = Ye
	if Ye != 0 {
		goto i8
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
i8:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sp = Fn5687(m, pZ, b+52, -2147483648)
	a = m.M
	Yf = *(*int32)(unsafe.Add(a, uint32(pZ)))
	if 1073741823 < Yf {
		goto i9
	}
	Yg = Yf + -1
	*(*int32)(unsafe.Add(a, uint32(pZ))) = Yg
	if Yg != 0 {
		goto i9
	}
	m.Env.X_Py_Dealloc(m, pZ)
	a = m.M
i9:
	if sp == 0 {
		Yh = 0
		f = e
		g = b
		h = Yh
		i = hr
		j = Yh
		k = d
		l = c
		n = q
		o = 432
		p = bO
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sp
	p0 = Fn5687(m, hr, b+52, -2147483647)
	a = m.M
	Yi = *(*int32)(unsafe.Add(a, uint32(sp)))
	if 1073741823 < Yi {
		goto ja
	}
	Yj = Yi + -1
	*(*int32)(unsafe.Add(a, uint32(sp))) = Yj
	if Yj != 0 {
		goto ja
	}
	m.Env.X_Py_Dealloc(m, sp)
	a = m.M
ja:
	Yk = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < Yk {
		goto jb
	}
	Yl = Yk + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = Yl
	if Yl != 0 {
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
	aTo = m.Env.PyDict_SetItem(m, q, bO, p0)
	a = m.M
	if !(0 <= aTo) {
		Ym = 0
		f = e
		g = b
		h = Ym
		i = Ym
		j = p0
		k = d
		l = c
		n = q
		o = aT
		p = bO
		goto a
	}
	Yn = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < Yn {
		goto jc
	}
	Yo = Yn + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = Yo
	if Yo != 0 {
		goto jc
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
jc:
	Yp = *(*int32)(unsafe.Add(a, uint32(p0)))
	if 1073741823 < Yp {
		goto jd
	}
	Yq = Yp + -1
	*(*int32)(unsafe.Add(a, uint32(p0))) = Yq
	if Yq != 0 {
		goto jd
	}
	m.Env.X_Py_Dealloc(m, p0)
	a = m.M
jd:
	aTp = m.G1
	aTq = *(*int32)(unsafe.Add(a, uint32(aTp)+uint32(_consts[24])))
	ht = Fn5681(m, aTq)
	a = m.M
	if ht == 0 {
		aA = 433
		goto m
	}
	aTr = m.G1
	Yr = *(*int32)(unsafe.Add(a, uint32(aTr)+uint32(_consts[24])))
	aTs = *(*int32)(unsafe.Add(a, uint32(ht)+4))
	Ys = *(*int32)(unsafe.Add(a, uint32(aTs)+72))
	if Ys == 0 {
		goto su
	}
	aTt = m.T0[Ys].(func(*base.Module, int32, int32) int32)(m, ht, Yr)
	a = m.M
	c2 = aTt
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
	aTu = m.Env.PyObject_GetAttr(m, ht, Yr)
	a = m.M
	c2 = aTu
	goto sv
sw:
	Yt = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < Yt {
		goto je
	}
	Yu = Yt + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = Yu
	if Yu != 0 {
		goto je
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
je:
	aTv = m.G1
	aTw = *(*int32)(unsafe.Add(a, uint32(aTv)+uint32(_consts[257])))
	p1 = Fn5681(m, aTw)
	a = m.M
	if p1 == 0 {
		mM = 433
		mN = c2
		goto H
	}
	aTx = m.G1
	aTy = *(*int32)(unsafe.Add(a, uint32(aTx)+uint32(_consts[87])))
	hu = Fn5681(m, aTy)
	a = m.M
	if hu == 0 {
		goto gG
	}
	aTz = m.G1
	Yv = *(*int32)(unsafe.Add(a, uint32(aTz)+uint32(_consts[340])))
	aTA = *(*int32)(unsafe.Add(a, uint32(hu)+4))
	Yw = *(*int32)(unsafe.Add(a, uint32(aTA)+72))
	if Yw == 0 {
		goto sx
	}
	aTB = m.T0[Yw].(func(*base.Module, int32, int32) int32)(m, hu, Yv)
	a = m.M
	p2 = aTB
sy:
	if p2 != 0 {
		goto sz
	}
	ax1 = hu
	ax2 = 0
	goto gF
sx:
	aTC = m.Env.PyObject_GetAttr(m, hu, Yv)
	a = m.M
	p2 = aTC
	goto sy
sz:
	Yx = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < Yx {
		goto jf
	}
	Yy = Yx + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = Yy
	if Yy != 0 {
		goto jf
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
jf:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sq = Fn5687(m, p2, b+52, -2147483648)
	a = m.M
	Yz = *(*int32)(unsafe.Add(a, uint32(p2)))
	if 1073741823 < Yz {
		goto jg
	}
	YA = Yz + -1
	*(*int32)(unsafe.Add(a, uint32(p2))) = YA
	if YA != 0 {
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
	p3 = Fn5687(m, p1, b+52, -2147483647)
	a = m.M
	YB = *(*int32)(unsafe.Add(a, uint32(sq)))
	if 1073741823 < YB {
		goto jh
	}
	YC = YB + -1
	*(*int32)(unsafe.Add(a, uint32(sq))) = YC
	if YC != 0 {
		goto jh
	}
	m.Env.X_Py_Dealloc(m, sq)
	a = m.M
jh:
	YD = *(*int32)(unsafe.Add(a, uint32(p1)))
	if 1073741823 < YD {
		goto ji
	}
	YE = YD + -1
	*(*int32)(unsafe.Add(a, uint32(p1))) = YE
	if YE != 0 {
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
	aTD = m.Env.PyDict_SetItem(m, q, c2, p3)
	a = m.M
	if !(0 <= aTD) {
		YF = 0
		f = e
		g = b
		h = YF
		i = YF
		j = p3
		k = d
		l = c
		n = q
		o = aT
		p = c2
		goto a
	}
	YG = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < YG {
		goto jj
	}
	YH = YG + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = YH
	if YH != 0 {
		goto jj
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
jj:
	YI = *(*int32)(unsafe.Add(a, uint32(p3)))
	if 1073741823 < YI {
		goto jk
	}
	YJ = YI + -1
	*(*int32)(unsafe.Add(a, uint32(p3))) = YJ
	if YJ != 0 {
		goto jk
	}
	m.Env.X_Py_Dealloc(m, p3)
	a = m.M
jk:
	aTE = m.G1
	aTF = *(*int32)(unsafe.Add(a, uint32(aTE)+uint32(_consts[24])))
	hv = Fn5681(m, aTF)
	a = m.M
	if hv == 0 {
		aA = 434
		goto m
	}
	aTG = m.G1
	YK = *(*int32)(unsafe.Add(a, uint32(aTG)+uint32(_consts[245])))
	aTH = *(*int32)(unsafe.Add(a, uint32(hv)+4))
	YL = *(*int32)(unsafe.Add(a, uint32(aTH)+72))
	if YL == 0 {
		goto sA
	}
	aTI = m.T0[YL].(func(*base.Module, int32, int32) int32)(m, hv, YK)
	a = m.M
	bP = aTI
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
	aTJ = m.Env.PyObject_GetAttr(m, hv, YK)
	a = m.M
	bP = aTJ
	goto sB
sC:
	YM = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < YM {
		goto jl
	}
	YN = YM + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = YN
	if YN != 0 {
		goto jl
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
jl:
	aTK = m.G1
	aTL = *(*int32)(unsafe.Add(a, uint32(aTK)+uint32(_consts[257])))
	hw = Fn5681(m, aTL)
	a = m.M
	if hw == 0 {
		mM = 434
		mN = bP
		goto H
	}
	aTM = m.G1
	aTN = *(*int32)(unsafe.Add(a, uint32(aTM)+uint32(_consts[87])))
	hx = Fn5681(m, aTN)
	a = m.M
	if hx == 0 {
		a8 = hw
		a9 = 434
		ba = bP
		goto u
	}
	aTO = m.G1
	YO = *(*int32)(unsafe.Add(a, uint32(aTO)+uint32(_consts[341])))
	aTP = *(*int32)(unsafe.Add(a, uint32(hx)+4))
	YP = *(*int32)(unsafe.Add(a, uint32(aTP)+72))
	if YP == 0 {
		goto sD
	}
	aTQ = m.T0[YP].(func(*base.Module, int32, int32) int32)(m, hx, YO)
	a = m.M
	p4 = aTQ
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
	aTR = m.Env.PyObject_GetAttr(m, hx, YO)
	a = m.M
	p4 = aTR
	goto sE
sF:
	YQ = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < YQ {
		goto jm
	}
	YR = YQ + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = YR
	if YR != 0 {
		goto jm
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
jm:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sr = Fn5687(m, p4, b+52, -2147483648)
	a = m.M
	YS = *(*int32)(unsafe.Add(a, uint32(p4)))
	if 1073741823 < YS {
		goto jn
	}
	YT = YS + -1
	*(*int32)(unsafe.Add(a, uint32(p4))) = YT
	if YT != 0 {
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
	p5 = Fn5687(m, hw, b+52, -2147483647)
	a = m.M
	YU = *(*int32)(unsafe.Add(a, uint32(sr)))
	if 1073741823 < YU {
		goto jo
	}
	YV = YU + -1
	*(*int32)(unsafe.Add(a, uint32(sr))) = YV
	if YV != 0 {
		goto jo
	}
	m.Env.X_Py_Dealloc(m, sr)
	a = m.M
jo:
	YW = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < YW {
		goto jp
	}
	YX = YW + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = YX
	if YX != 0 {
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
	aTS = m.Env.PyDict_SetItem(m, q, bP, p5)
	a = m.M
	if !(0 <= aTS) {
		YY = 0
		f = e
		g = b
		h = YY
		i = YY
		j = p5
		k = d
		l = c
		n = q
		o = aT
		p = bP
		goto a
	}
	YZ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < YZ {
		goto jq
	}
	Y0 = YZ + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = Y0
	if Y0 != 0 {
		goto jq
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
jq:
	Y1 = *(*int32)(unsafe.Add(a, uint32(p5)))
	if 1073741823 < Y1 {
		goto jr
	}
	Y2 = Y1 + -1
	*(*int32)(unsafe.Add(a, uint32(p5))) = Y2
	if Y2 != 0 {
		goto jr
	}
	m.Env.X_Py_Dealloc(m, p5)
	a = m.M
jr:
	aTT = m.G1
	aTU = *(*int32)(unsafe.Add(a, uint32(aTT)+uint32(_consts[24])))
	hy = Fn5681(m, aTU)
	a = m.M
	if hy == 0 {
		aA = 435
		goto m
	}
	aTV = m.G1
	Y3 = *(*int32)(unsafe.Add(a, uint32(aTV)+uint32(_consts[246])))
	aTW = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	Y4 = *(*int32)(unsafe.Add(a, uint32(aTW)+72))
	if Y4 == 0 {
		goto sG
	}
	aTX = m.T0[Y4].(func(*base.Module, int32, int32) int32)(m, hy, Y3)
	a = m.M
	bQ = aTX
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
	aTY = m.Env.PyObject_GetAttr(m, hy, Y3)
	a = m.M
	bQ = aTY
	goto sH
sI:
	Y5 = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < Y5 {
		goto js
	}
	Y6 = Y5 + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = Y6
	if Y6 != 0 {
		goto js
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
js:
	aTZ = m.G1
	aT0 = *(*int32)(unsafe.Add(a, uint32(aTZ)+uint32(_consts[257])))
	hz = Fn5681(m, aT0)
	a = m.M
	if hz == 0 {
		z3 = 435
		z4 = bQ
		goto aq
	}
	aT1 = m.G1
	aT2 = *(*int32)(unsafe.Add(a, uint32(aT1)+uint32(_consts[87])))
	hA = Fn5681(m, aT2)
	a = m.M
	if hA == 0 {
		Y7 = 0
		f = e
		g = b
		h = Y7
		i = hz
		j = Y7
		k = d
		l = c
		n = q
		o = 435
		p = bQ
		goto a
	}
	aT3 = m.G1
	Y8 = *(*int32)(unsafe.Add(a, uint32(aT3)+uint32(_consts[342])))
	aT4 = *(*int32)(unsafe.Add(a, uint32(hA)+4))
	Y9 = *(*int32)(unsafe.Add(a, uint32(aT4)+72))
	if Y9 == 0 {
		goto sJ
	}
	aT5 = m.T0[Y9].(func(*base.Module, int32, int32) int32)(m, hA, Y8)
	a = m.M
	p6 = aT5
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
	aT6 = m.Env.PyObject_GetAttr(m, hA, Y8)
	a = m.M
	p6 = aT6
	goto sK
sL:
	Za = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < Za {
		goto jt
	}
	Zb = Za + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = Zb
	if Zb != 0 {
		goto jt
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
jt:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	ss = Fn5687(m, p6, b+52, -2147483648)
	a = m.M
	Zc = *(*int32)(unsafe.Add(a, uint32(p6)))
	if 1073741823 < Zc {
		goto ju
	}
	Zd = Zc + -1
	*(*int32)(unsafe.Add(a, uint32(p6))) = Zd
	if Zd != 0 {
		goto ju
	}
	m.Env.X_Py_Dealloc(m, p6)
	a = m.M
ju:
	if ss == 0 {
		Ze = 0
		f = e
		g = b
		h = Ze
		i = hz
		j = Ze
		k = d
		l = c
		n = q
		o = 435
		p = bQ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ss
	p7 = Fn5687(m, hz, b+52, -2147483647)
	a = m.M
	Zf = *(*int32)(unsafe.Add(a, uint32(ss)))
	if 1073741823 < Zf {
		goto jv
	}
	Zg = Zf + -1
	*(*int32)(unsafe.Add(a, uint32(ss))) = Zg
	if Zg != 0 {
		goto jv
	}
	m.Env.X_Py_Dealloc(m, ss)
	a = m.M
jv:
	Zh = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < Zh {
		goto jw
	}
	Zi = Zh + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = Zi
	if Zi != 0 {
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
	aT7 = m.Env.PyDict_SetItem(m, q, bQ, p7)
	a = m.M
	if !(0 <= aT7) {
		Zj = 0
		f = e
		g = b
		h = Zj
		i = Zj
		j = p7
		k = d
		l = c
		n = q
		o = aT
		p = bQ
		goto a
	}
	Zk = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Zk {
		goto jx
	}
	Zl = Zk + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = Zl
	if Zl != 0 {
		goto jx
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
jx:
	Zm = *(*int32)(unsafe.Add(a, uint32(p7)))
	if 1073741823 < Zm {
		goto jy
	}
	Zn = Zm + -1
	*(*int32)(unsafe.Add(a, uint32(p7))) = Zn
	if Zn != 0 {
		goto jy
	}
	m.Env.X_Py_Dealloc(m, p7)
	a = m.M
jy:
	aT8 = m.G1
	aT9 = *(*int32)(unsafe.Add(a, uint32(aT8)+uint32(_consts[38])))
	dU = Fn5681(m, aT9)
	a = m.M
	if dU == 0 {
		aA = 436
		goto m
	}
	aUa = m.G1
	aUb = *(*int32)(unsafe.Add(a, uint32(aUa)+uint32(_consts[257])))
	p8 = Fn5681(m, aUb)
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
	aUc = m.G1
	aUd = *(*int32)(unsafe.Add(a, uint32(aUc)+uint32(_consts[87])))
	hB = Fn5681(m, aUd)
	a = m.M
	if hB == 0 {
		goto gI
	}
	aUe = m.G1
	Zo = *(*int32)(unsafe.Add(a, uint32(aUe)+uint32(_consts[343])))
	aUf = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	Zp = *(*int32)(unsafe.Add(a, uint32(aUf)+72))
	if Zp == 0 {
		goto sM
	}
	aUg = m.T0[Zp].(func(*base.Module, int32, int32) int32)(m, hB, Zo)
	a = m.M
	p9 = aUg
sN:
	if p9 != 0 {
		goto sO
	}
	axX = hB
	axY = 0
	goto gH
sM:
	aUh = m.Env.PyObject_GetAttr(m, hB, Zo)
	a = m.M
	p9 = aUh
	goto sN
sO:
	Zq = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < Zq {
		goto jz
	}
	Zr = Zq + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = Zr
	if Zr != 0 {
		goto jz
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
jz:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	st = Fn5687(m, p9, b+52, -2147483648)
	a = m.M
	Zs = *(*int32)(unsafe.Add(a, uint32(p9)))
	if 1073741823 < Zs {
		goto jA
	}
	Zt = Zs + -1
	*(*int32)(unsafe.Add(a, uint32(p9))) = Zt
	if Zt != 0 {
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
	qa = Fn5687(m, p8, b+52, -2147483647)
	a = m.M
	Zu = *(*int32)(unsafe.Add(a, uint32(st)))
	if 1073741823 < Zu {
		goto jB
	}
	Zv = Zu + -1
	*(*int32)(unsafe.Add(a, uint32(st))) = Zv
	if Zv != 0 {
		goto jB
	}
	m.Env.X_Py_Dealloc(m, st)
	a = m.M
jB:
	Zw = *(*int32)(unsafe.Add(a, uint32(p8)))
	if 1073741823 < Zw {
		goto jC
	}
	Zx = Zw + -1
	*(*int32)(unsafe.Add(a, uint32(p8))) = Zx
	if Zx != 0 {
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
	aUi = m.Env.PyDict_SetItem(m, q, dU, qa)
	a = m.M
	if !(0 <= aUi) {
		Zy = 0
		f = e
		g = b
		h = Zy
		i = Zy
		j = dU
		k = d
		l = c
		n = q
		o = aT
		p = qa
		goto a
	}
	Zz = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < Zz {
		goto jD
	}
	ZA = Zz + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = ZA
	if ZA != 0 {
		goto jD
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
jD:
	ZB = *(*int32)(unsafe.Add(a, uint32(qa)))
	if 1073741823 < ZB {
		goto jE
	}
	ZC = ZB + -1
	*(*int32)(unsafe.Add(a, uint32(qa))) = ZC
	if ZC != 0 {
		goto jE
	}
	m.Env.X_Py_Dealloc(m, qa)
	a = m.M
jE:
	aUj = m.G1
	aUk = *(*int32)(unsafe.Add(a, uint32(aUj)+uint32(_consts[76])))
	cd = Fn5681(m, aUk)
	a = m.M
	if cd == 0 {
		aA = 437
		goto m
	}
	aUl = m.G1
	aUm = *(*int32)(unsafe.Add(a, uint32(aUl)+uint32(_consts[257])))
	hC = Fn5681(m, aUm)
	a = m.M
	if hC == 0 {
		mM = 437
		mN = cd
		goto H
	}
	aUn = m.G1
	aUo = *(*int32)(unsafe.Add(a, uint32(aUn)+uint32(_consts[87])))
	hD = Fn5681(m, aUo)
	a = m.M
	if hD == 0 {
		a8 = hC
		a9 = 437
		ba = cd
		goto u
	}
	aUp = m.G1
	ZD = *(*int32)(unsafe.Add(a, uint32(aUp)+uint32(_consts[344])))
	aUq = *(*int32)(unsafe.Add(a, uint32(hD)+4))
	ZE = *(*int32)(unsafe.Add(a, uint32(aUq)+72))
	if ZE == 0 {
		goto sP
	}
	aUr = m.T0[ZE].(func(*base.Module, int32, int32) int32)(m, hD, ZD)
	a = m.M
	qb = aUr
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
	aUs = m.Env.PyObject_GetAttr(m, hD, ZD)
	a = m.M
	qb = aUs
	goto sQ
sR:
	ZF = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < ZF {
		goto jF
	}
	ZG = ZF + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = ZG
	if ZG != 0 {
		goto jF
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
jF:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	su = Fn5687(m, qb, b+52, -2147483648)
	a = m.M
	ZH = *(*int32)(unsafe.Add(a, uint32(qb)))
	if 1073741823 < ZH {
		goto jG
	}
	ZI = ZH + -1
	*(*int32)(unsafe.Add(a, uint32(qb))) = ZI
	if ZI != 0 {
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
	qc = Fn5687(m, hC, b+52, -2147483647)
	a = m.M
	ZJ = *(*int32)(unsafe.Add(a, uint32(su)))
	if 1073741823 < ZJ {
		goto jH
	}
	ZK = ZJ + -1
	*(*int32)(unsafe.Add(a, uint32(su))) = ZK
	if ZK != 0 {
		goto jH
	}
	m.Env.X_Py_Dealloc(m, su)
	a = m.M
jH:
	ZL = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < ZL {
		goto jI
	}
	ZM = ZL + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = ZM
	if ZM != 0 {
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
	aUt = m.Env.PyDict_SetItem(m, q, cd, qc)
	a = m.M
	if !(0 <= aUt) {
		ZN = 0
		f = e
		g = b
		h = ZN
		i = ZN
		j = qc
		k = d
		l = c
		n = q
		o = aT
		p = cd
		goto a
	}
	ZO = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ZO {
		goto jJ
	}
	ZP = ZO + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ZP
	if ZP != 0 {
		goto jJ
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
jJ:
	ZQ = *(*int32)(unsafe.Add(a, uint32(qc)))
	if 1073741823 < ZQ {
		goto jK
	}
	ZR = ZQ + -1
	*(*int32)(unsafe.Add(a, uint32(qc))) = ZR
	if ZR != 0 {
		goto jK
	}
	m.Env.X_Py_Dealloc(m, qc)
	a = m.M
jK:
	aUu = m.G1
	aUv = *(*int32)(unsafe.Add(a, uint32(aUu)+uint32(_consts[86])))
	ce = Fn5681(m, aUv)
	a = m.M
	if ce == 0 {
		aA = 438
		goto m
	}
	aUw = m.G1
	aUx = *(*int32)(unsafe.Add(a, uint32(aUw)+uint32(_consts[257])))
	hE = Fn5681(m, aUx)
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
	aUy = m.G1
	aUz = *(*int32)(unsafe.Add(a, uint32(aUy)+uint32(_consts[87])))
	hF = Fn5681(m, aUz)
	a = m.M
	if hF == 0 {
		ZS = 0
		f = e
		g = b
		h = ZS
		i = hE
		j = ce
		k = d
		l = c
		n = q
		o = 438
		p = ZS
		goto a
	}
	aUA = m.G1
	ZT = *(*int32)(unsafe.Add(a, uint32(aUA)+uint32(_consts[345])))
	aUB = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	ZU = *(*int32)(unsafe.Add(a, uint32(aUB)+72))
	if ZU == 0 {
		goto sS
	}
	aUC = m.T0[ZU].(func(*base.Module, int32, int32) int32)(m, hF, ZT)
	a = m.M
	qd = aUC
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
	aUD = m.Env.PyObject_GetAttr(m, hF, ZT)
	a = m.M
	qd = aUD
	goto sT
sU:
	ZV = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < ZV {
		goto jL
	}
	ZW = ZV + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = ZW
	if ZW != 0 {
		goto jL
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
jL:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sv = Fn5687(m, qd, b+52, -2147483648)
	a = m.M
	ZX = *(*int32)(unsafe.Add(a, uint32(qd)))
	if 1073741823 < ZX {
		goto jM
	}
	ZY = ZX + -1
	*(*int32)(unsafe.Add(a, uint32(qd))) = ZY
	if ZY != 0 {
		goto jM
	}
	m.Env.X_Py_Dealloc(m, qd)
	a = m.M
jM:
	if sv == 0 {
		ZZ = 0
		f = e
		g = b
		h = ZZ
		i = hE
		j = ce
		k = d
		l = c
		n = q
		o = 438
		p = ZZ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sv
	qe = Fn5687(m, hE, b+52, -2147483647)
	a = m.M
	Z0 = *(*int32)(unsafe.Add(a, uint32(sv)))
	if 1073741823 < Z0 {
		goto jN
	}
	Z1 = Z0 + -1
	*(*int32)(unsafe.Add(a, uint32(sv))) = Z1
	if Z1 != 0 {
		goto jN
	}
	m.Env.X_Py_Dealloc(m, sv)
	a = m.M
jN:
	Z2 = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < Z2 {
		goto jO
	}
	Z3 = Z2 + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = Z3
	if Z3 != 0 {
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
	aUE = m.Env.PyDict_SetItem(m, q, ce, qe)
	a = m.M
	if !(0 <= aUE) {
		Z4 = 0
		f = e
		g = b
		h = Z4
		i = Z4
		j = ce
		k = d
		l = c
		n = q
		o = aT
		p = qe
		goto a
	}
	Z5 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < Z5 {
		goto jP
	}
	Z6 = Z5 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = Z6
	if Z6 != 0 {
		goto jP
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
jP:
	Z7 = *(*int32)(unsafe.Add(a, uint32(qe)))
	if 1073741823 < Z7 {
		goto jQ
	}
	Z8 = Z7 + -1
	*(*int32)(unsafe.Add(a, uint32(qe))) = Z8
	if Z8 != 0 {
		goto jQ
	}
	m.Env.X_Py_Dealloc(m, qe)
	a = m.M
jQ:
	aUF = m.G1
	aUG = *(*int32)(unsafe.Add(a, uint32(aUF)+uint32(_consts[42])))
	dV = Fn5681(m, aUG)
	a = m.M
	if dV == 0 {
		aA = 439
		goto m
	}
	aUH = m.G1
	aUI = *(*int32)(unsafe.Add(a, uint32(aUH)+uint32(_consts[257])))
	qf = Fn5681(m, aUI)
	a = m.M
	if qf == 0 {
		mM = 439
		mN = dV
		goto H
	}
	aUJ = m.G1
	aUK = *(*int32)(unsafe.Add(a, uint32(aUJ)+uint32(_consts[87])))
	hG = Fn5681(m, aUK)
	a = m.M
	if hG == 0 {
		goto gK
	}
	aUL = m.G1
	Z9 = *(*int32)(unsafe.Add(a, uint32(aUL)+uint32(_consts[346])))
	aUM = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	aaa = *(*int32)(unsafe.Add(a, uint32(aUM)+72))
	if aaa == 0 {
		goto sV
	}
	aUN = m.T0[aaa].(func(*base.Module, int32, int32) int32)(m, hG, Z9)
	a = m.M
	qg = aUN
sW:
	if qg != 0 {
		goto sX
	}
	axU = hG
	axV = 0
	goto gJ
sV:
	aUO = m.Env.PyObject_GetAttr(m, hG, Z9)
	a = m.M
	qg = aUO
	goto sW
sX:
	aab = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < aab {
		goto jR
	}
	aac = aab + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = aac
	if aac != 0 {
		goto jR
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
jR:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sw = Fn5687(m, qg, b+52, -2147483648)
	a = m.M
	aad = *(*int32)(unsafe.Add(a, uint32(qg)))
	if 1073741823 < aad {
		goto jS
	}
	aae = aad + -1
	*(*int32)(unsafe.Add(a, uint32(qg))) = aae
	if aae != 0 {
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
	qh = Fn5687(m, qf, b+52, -2147483647)
	a = m.M
	aaf = *(*int32)(unsafe.Add(a, uint32(sw)))
	if 1073741823 < aaf {
		goto jT
	}
	aag = aaf + -1
	*(*int32)(unsafe.Add(a, uint32(sw))) = aag
	if aag != 0 {
		goto jT
	}
	m.Env.X_Py_Dealloc(m, sw)
	a = m.M
jT:
	aah = *(*int32)(unsafe.Add(a, uint32(qf)))
	if 1073741823 < aah {
		goto jU
	}
	aai = aah + -1
	*(*int32)(unsafe.Add(a, uint32(qf))) = aai
	if aai != 0 {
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
	aUP = m.Env.PyDict_SetItem(m, q, dV, qh)
	a = m.M
	if !(0 <= aUP) {
		aaj = 0
		f = e
		g = b
		h = aaj
		i = aaj
		j = qh
		k = d
		l = c
		n = q
		o = aT
		p = dV
		goto a
	}
	aak = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < aak {
		goto jV
	}
	aal = aak + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = aal
	if aal != 0 {
		goto jV
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
jV:
	aam = *(*int32)(unsafe.Add(a, uint32(qh)))
	if 1073741823 < aam {
		goto jW
	}
	aan = aam + -1
	*(*int32)(unsafe.Add(a, uint32(qh))) = aan
	if aan != 0 {
		goto jW
	}
	m.Env.X_Py_Dealloc(m, qh)
	a = m.M
jW:
	aUQ = m.G1
	aUR = *(*int32)(unsafe.Add(a, uint32(aUQ)+uint32(_consts[83])))
	c3 = Fn5681(m, aUR)
	a = m.M
	if c3 == 0 {
		aA = 440
		goto m
	}
	aUS = m.G1
	aUT = *(*int32)(unsafe.Add(a, uint32(aUS)+uint32(_consts[257])))
	ko = Fn5681(m, aUT)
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
	aUU = m.G1
	aUV = *(*int32)(unsafe.Add(a, uint32(aUU)+uint32(_consts[87])))
	hH = Fn5681(m, aUV)
	a = m.M
	if hH == 0 {
		axQ = 0
		axR = 440
		goto gL
	}
	aUW = m.G1
	aao = *(*int32)(unsafe.Add(a, uint32(aUW)+uint32(_consts[347])))
	aUX = *(*int32)(unsafe.Add(a, uint32(hH)+4))
	aap = *(*int32)(unsafe.Add(a, uint32(aUX)+72))
	if aap == 0 {
		goto sY
	}
	aUY = m.T0[aap].(func(*base.Module, int32, int32) int32)(m, hH, aao)
	a = m.M
	qi = aUY
sZ:
	if qi != 0 {
		goto s0
	}
	axQ = hH
	axR = 440
	goto gL
sY:
	aUZ = m.Env.PyObject_GetAttr(m, hH, aao)
	a = m.M
	qi = aUZ
	goto sZ
s0:
	aaq = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < aaq {
		goto jX
	}
	aar = aaq + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = aar
	if aar != 0 {
		goto jX
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
jX:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sx = Fn5687(m, qi, b+52, -2147483648)
	a = m.M
	aas = *(*int32)(unsafe.Add(a, uint32(qi)))
	if 1073741823 < aas {
		goto jY
	}
	aat = aas + -1
	*(*int32)(unsafe.Add(a, uint32(qi))) = aat
	if aat != 0 {
		goto jY
	}
	m.Env.X_Py_Dealloc(m, qi)
	a = m.M
jY:
	if sx == 0 {
		ayg = ko
		ayh = 0
		ayi = c3
		ayj = q
		ayk = 440
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sx
	qj = Fn5687(m, ko, b+52, -2147483647)
	a = m.M
	aau = *(*int32)(unsafe.Add(a, uint32(sx)))
	if 1073741823 < aau {
		goto jZ
	}
	aav = aau + -1
	*(*int32)(unsafe.Add(a, uint32(sx))) = aav
	if aav != 0 {
		goto jZ
	}
	m.Env.X_Py_Dealloc(m, sx)
	a = m.M
jZ:
	aaw = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < aaw {
		goto j0
	}
	aax = aaw + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = aax
	if aax != 0 {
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
	aU0 = m.Env.PyDict_SetItem(m, q, c3, qj)
	a = m.M
	if !(0 <= aU0) {
		aay = 0
		f = e
		g = b
		h = aay
		i = aay
		j = c3
		k = d
		l = c
		n = q
		o = aT
		p = qj
		goto a
	}
	aaz = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aaz {
		goto j1
	}
	aaA = aaz + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = aaA
	if aaA != 0 {
		goto j1
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
j1:
	aaB = *(*int32)(unsafe.Add(a, uint32(qj)))
	if 1073741823 < aaB {
		goto j2
	}
	aaC = aaB + -1
	*(*int32)(unsafe.Add(a, uint32(qj))) = aaC
	if aaC != 0 {
		goto j2
	}
	m.Env.X_Py_Dealloc(m, qj)
	a = m.M
j2:
	aU1 = m.G1
	aU2 = *(*int32)(unsafe.Add(a, uint32(aU1)+uint32(_consts[257])))
	qk = Fn5681(m, aU2)
	a = m.M
	if qk == 0 {
		goto gM
	}
	aU3 = m.G1
	aU4 = *(*int32)(unsafe.Add(a, uint32(aU3)+uint32(_consts[240])))
	sy = Fn5681(m, aU4)
	a = m.M
	if sy == 0 {
		a8 = qk
		a9 = 441
		ba = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sy
	ql = Fn5687(m, qk, b+52, -2147483647)
	a = m.M
	aaD = *(*int32)(unsafe.Add(a, uint32(sy)))
	if 1073741823 < aaD {
		goto j3
	}
	aaE = aaD + -1
	*(*int32)(unsafe.Add(a, uint32(sy))) = aaE
	if aaE != 0 {
		goto j3
	}
	m.Env.X_Py_Dealloc(m, sy)
	a = m.M
j3:
	aaF = *(*int32)(unsafe.Add(a, uint32(qk)))
	if 1073741823 < aaF {
		goto j4
	}
	aaG = aaF + -1
	*(*int32)(unsafe.Add(a, uint32(qk))) = aaG
	if aaG != 0 {
		goto j4
	}
	m.Env.X_Py_Dealloc(m, qk)
	a = m.M
j4:
	if ql == 0 {
		goto gM
	}
	aU5 = m.G5
	aU6 = m.Env.PyDict_SetItem(m, q, aU5, ql)
	a = m.M
	if !(0 <= aU6) {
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
	aaH = *(*int32)(unsafe.Add(a, uint32(ql)))
	if 1073741823 < aaH {
		goto j5
	}
	aaI = aaH + -1
	*(*int32)(unsafe.Add(a, uint32(ql))) = aaI
	if aaI != 0 {
		goto j5
	}
	m.Env.X_Py_Dealloc(m, ql)
	a = m.M
j5:
	y2 = 442
	aU7 = m.G1
	aU8 = *(*int32)(unsafe.Add(a, uint32(aU7)+uint32(_consts[61])))
	dW = Fn5681(m, aU8)
	a = m.M
	if dW == 0 {
		aA = y2
		goto m
	}
	aU9 = m.G1
	aVa = *(*int32)(unsafe.Add(a, uint32(aU9)+uint32(_consts[257])))
	qm = Fn5681(m, aVa)
	a = m.M
	if qm == 0 {
		z3 = y2
		z4 = dW
		goto aq
	}
	aVb = m.G1
	aVc = *(*int32)(unsafe.Add(a, uint32(aVb)+uint32(_consts[240])))
	sz = Fn5681(m, aVc)
	a = m.M
	if sz == 0 {
		aaJ = 0
		f = e
		g = b
		h = aaJ
		i = aaJ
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
	qn = Fn5687(m, qm, b+52, -2147483647)
	a = m.M
	aaK = *(*int32)(unsafe.Add(a, uint32(sz)))
	if 1073741823 < aaK {
		goto j6
	}
	aaL = aaK + -1
	*(*int32)(unsafe.Add(a, uint32(sz))) = aaL
	if aaL != 0 {
		goto j6
	}
	m.Env.X_Py_Dealloc(m, sz)
	a = m.M
j6:
	aaM = *(*int32)(unsafe.Add(a, uint32(qm)))
	if 1073741823 < aaM {
		goto j7
	}
	aaN = aaM + -1
	*(*int32)(unsafe.Add(a, uint32(qm))) = aaN
	if aaN != 0 {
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
	aVd = m.Env.PyDict_SetItem(m, q, dW, qn)
	a = m.M
	if aVd < 0 {
		qN = qn
		qO = dW
		goto L
	}
	aaO = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < aaO {
		goto j8
	}
	aaP = aaO + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = aaP
	if aaP != 0 {
		goto j8
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
j8:
	aaQ = *(*int32)(unsafe.Add(a, uint32(qn)))
	if 1073741823 < aaQ {
		goto j9
	}
	aaR = aaQ + -1
	*(*int32)(unsafe.Add(a, uint32(qn))) = aaR
	if aaR != 0 {
		goto j9
	}
	m.Env.X_Py_Dealloc(m, qn)
	a = m.M
j9:
	aVe = m.G1
	aVf = *(*int32)(unsafe.Add(a, uint32(aVe)+uint32(_consts[81])))
	c4 = Fn5681(m, aVf)
	a = m.M
	if c4 == 0 {
		ap = 443
		aq = 0
		goto h
	}
	y3 = 443
	aVg = m.G1
	aVh = *(*int32)(unsafe.Add(a, uint32(aVg)+uint32(_consts[257])))
	kp = Fn5681(m, aVh)
	a = m.M
	if kp == 0 {
		wY = c4
		wZ = y3
		goto W
	}
	aVi = m.G1
	aVj = *(*int32)(unsafe.Add(a, uint32(aVi)+uint32(_consts[87])))
	hI = Fn5681(m, aVj)
	a = m.M
	if hI == 0 {
		goto gO
	}
	aVk = m.G1
	aaS = *(*int32)(unsafe.Add(a, uint32(aVk)+uint32(_consts[348])))
	aVl = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	aaT = *(*int32)(unsafe.Add(a, uint32(aVl)+72))
	if aaT == 0 {
		goto s1
	}
	aVm = m.T0[aaT].(func(*base.Module, int32, int32) int32)(m, hI, aaS)
	a = m.M
	qo = aVm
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
	aVn = m.Env.PyObject_GetAttr(m, hI, aaS)
	a = m.M
	qo = aVn
	goto s2
s3:
	aaU = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < aaU {
		goto ka
	}
	aaV = aaU + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = aaV
	if aaV != 0 {
		goto ka
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
ka:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sB = Fn5687(m, qo, b+52, -2147483648)
	a = m.M
	aaW = *(*int32)(unsafe.Add(a, uint32(qo)))
	if 1073741823 < aaW {
		goto kb
	}
	aaX = aaW + -1
	*(*int32)(unsafe.Add(a, uint32(qo))) = aaX
	if aaX != 0 {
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
	qp = Fn5687(m, kp, b+52, -2147483647)
	a = m.M
	aaY = *(*int32)(unsafe.Add(a, uint32(sB)))
	if 1073741823 < aaY {
		goto kc
	}
	aaZ = aaY + -1
	*(*int32)(unsafe.Add(a, uint32(sB))) = aaZ
	if aaZ != 0 {
		goto kc
	}
	m.Env.X_Py_Dealloc(m, sB)
	a = m.M
kc:
	aa0 = *(*int32)(unsafe.Add(a, uint32(kp)))
	if 1073741823 < aa0 {
		goto kd
	}
	aa1 = aa0 + -1
	*(*int32)(unsafe.Add(a, uint32(kp))) = aa1
	if aa1 != 0 {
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
	aVo = m.Env.PyDict_SetItem(m, q, c4, qp)
	a = m.M
	if !(0 <= aVo) {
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
	aa2 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aa2 {
		goto ke
	}
	aa3 = aa2 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = aa3
	if aa3 != 0 {
		goto ke
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
ke:
	aa4 = *(*int32)(unsafe.Add(a, uint32(qp)))
	if 1073741823 < aa4 {
		goto kf
	}
	aa5 = aa4 + -1
	*(*int32)(unsafe.Add(a, uint32(qp))) = aa5
	if aa5 != 0 {
		goto kf
	}
	m.Env.X_Py_Dealloc(m, qp)
	a = m.M
kf:
	aVp = m.G1
	aVq = *(*int32)(unsafe.Add(a, uint32(aVp)+uint32(_consts[56])))
	cf = Fn5681(m, aVq)
	a = m.M
	if cf == 0 {
		aA = 444
		goto m
	}
	aVr = m.G1
	aVs = *(*int32)(unsafe.Add(a, uint32(aVr)+uint32(_consts[257])))
	hJ = Fn5681(m, aVs)
	a = m.M
	if hJ == 0 {
		z3 = 444
		z4 = cf
		goto aq
	}
	aVt = m.G1
	aVu = *(*int32)(unsafe.Add(a, uint32(aVt)+uint32(_consts[87])))
	hK = Fn5681(m, aVu)
	a = m.M
	if hK == 0 {
		aa6 = 0
		f = e
		g = b
		h = aa6
		i = hJ
		j = aa6
		k = d
		l = c
		n = q
		o = 444
		p = cf
		goto a
	}
	aVv = m.G1
	aa7 = *(*int32)(unsafe.Add(a, uint32(aVv)+uint32(_consts[349])))
	aVw = *(*int32)(unsafe.Add(a, uint32(hK)+4))
	aa8 = *(*int32)(unsafe.Add(a, uint32(aVw)+72))
	if aa8 == 0 {
		goto s4
	}
	aVx = m.T0[aa8].(func(*base.Module, int32, int32) int32)(m, hK, aa7)
	a = m.M
	qq = aVx
s5:
	if qq != 0 {
		goto s6
	}
	aa9 = 0
	xy = e
	xz = b
	xA = aa9
	xB = hJ
	xC = aa9
	xD = d
	xE = c
	xF = q
	xG = 444
	xH = cf
	xI = hK
	goto dz
s4:
	aVy = m.Env.PyObject_GetAttr(m, hK, aa7)
	a = m.M
	qq = aVy
	goto s5
s6:
	aba = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < aba {
		goto kg
	}
	abb = aba + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = abb
	if abb != 0 {
		goto kg
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
kg:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sC = Fn5687(m, qq, b+52, -2147483648)
	a = m.M
	abc = *(*int32)(unsafe.Add(a, uint32(qq)))
	if 1073741823 < abc {
		goto kh
	}
	abd = abc + -1
	*(*int32)(unsafe.Add(a, uint32(qq))) = abd
	if abd != 0 {
		goto kh
	}
	m.Env.X_Py_Dealloc(m, qq)
	a = m.M
kh:
	abe = 444
	if sC == 0 {
		abf = 0
		f = e
		g = b
		h = abf
		i = hJ
		j = abf
		k = d
		l = c
		n = q
		o = abe
		p = cf
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sC
	qr = Fn5687(m, hJ, b+52, -2147483647)
	a = m.M
	abg = *(*int32)(unsafe.Add(a, uint32(sC)))
	if 1073741823 < abg {
		goto ki
	}
	abh = abg + -1
	*(*int32)(unsafe.Add(a, uint32(sC))) = abh
	if abh != 0 {
		goto ki
	}
	m.Env.X_Py_Dealloc(m, sC)
	a = m.M
ki:
	abi = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < abi {
		goto kj
	}
	abj = abi + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = abj
	if abj != 0 {
		goto kj
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
kj:
	if qr == 0 {
		ap = abe
		aq = cf
		goto h
	}
	aVz = m.Env.PyDict_SetItem(m, q, cf, qr)
	a = m.M
	if aVz < 0 {
		qN = qr
		qO = cf
		goto L
	}
	abk = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < abk {
		goto kk
	}
	abl = abk + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = abl
	if abl != 0 {
		goto kk
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
kk:
	abm = *(*int32)(unsafe.Add(a, uint32(qr)))
	if 1073741823 < abm {
		goto kl
	}
	abn = abm + -1
	*(*int32)(unsafe.Add(a, uint32(qr))) = abn
	if abn != 0 {
		goto kl
	}
	m.Env.X_Py_Dealloc(m, qr)
	a = m.M
kl:
	Cg = 0
	sD = m.G1
	aVA = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[350])))
	aVB = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[253])))
	aVC = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[1])))
	aVD = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[351])))
	kq = Fn5688(m, sD+849040, Cg, aVA, Cg, aVB, aVC, aVD)
	a = m.M
	if kq == 0 {
		ap = 445
		aq = Cg
		goto h
	}
	aVE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kq)
	a = m.M
	aVF = m.G8
	aVG = m.Env.PyDict_SetItem(m, q, aVF, kq)
	a = m.M
	if aVG < 0 {
		wX = kq
		goto X
	}
	abo = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < abo {
		goto km
	}
	abp = abo + -1
	*(*int32)(unsafe.Add(a, uint32(kq))) = abp
	if abp != 0 {
		goto km
	}
	m.Env.X_Py_Dealloc(m, kq)
	a = m.M
km:
	Ch = 0
	sE = m.G1
	aVH = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[350])))
	aVI = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[253])))
	aVJ = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[1])))
	aVK = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[352])))
	kr = Fn5688(m, sE+849056, Ch, aVH, Ch, aVI, aVJ, aVK)
	a = m.M
	if kr == 0 {
		ap = 446
		aq = Ch
		goto h
	}
	aVL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kr)
	a = m.M
	aVM = m.G16
	aVN = m.Env.PyDict_SetItem(m, q, aVM, kr)
	a = m.M
	if aVN < 0 {
		wX = kr
		goto X
	}
	abq = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < abq {
		goto kn
	}
	abr = abq + -1
	*(*int32)(unsafe.Add(a, uint32(kr))) = abr
	if abr != 0 {
		goto kn
	}
	m.Env.X_Py_Dealloc(m, kr)
	a = m.M
kn:
	Ci = 0
	sF = m.G1
	aVO = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[350])))
	aVP = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[253])))
	aVQ = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[1])))
	aVR = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[353])))
	ks = Fn5688(m, sF+849072, Ci, aVO, Ci, aVP, aVQ, aVR)
	a = m.M
	if ks == 0 {
		ap = 447
		aq = Ci
		goto h
	}
	aVS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ks)
	a = m.M
	aVT = m.G13
	aVU = m.Env.PyDict_SetItem(m, q, aVT, ks)
	a = m.M
	if aVU < 0 {
		wX = ks
		goto X
	}
	abs = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < abs {
		goto ko
	}
	abt = abs + -1
	*(*int32)(unsafe.Add(a, uint32(ks))) = abt
	if abt != 0 {
		goto ko
	}
	m.Env.X_Py_Dealloc(m, ks)
	a = m.M
ko:
	Cj = 0
	sG = m.G1
	aVV = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[350])))
	aVW = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[253])))
	aVX = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[1])))
	aVY = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[354])))
	kt = Fn5688(m, sG+849088, Cj, aVV, Cj, aVW, aVX, aVY)
	a = m.M
	if kt == 0 {
		ap = 448
		aq = Cj
		goto h
	}
	aVZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kt)
	a = m.M
	aV0 = m.G14
	aV1 = m.Env.PyDict_SetItem(m, q, aV0, kt)
	a = m.M
	if aV1 < 0 {
		wX = kt
		goto X
	}
	abu = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < abu {
		goto kp
	}
	abv = abu + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = abv
	if abv != 0 {
		goto kp
	}
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
kp:
	Ck = 0
	sH = m.G1
	aV2 = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[350])))
	aV3 = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[253])))
	aV4 = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[1])))
	aV5 = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[355])))
	ku = Fn5688(m, sH+849104, Ck, aV2, Ck, aV3, aV4, aV5)
	a = m.M
	if ku == 0 {
		ap = 449
		aq = Ck
		goto h
	}
	aV6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ku)
	a = m.M
	aV7 = m.G55
	aV8 = m.Env.PyDict_SetItem(m, q, aV7, ku)
	a = m.M
	if aV8 < 0 {
		wX = ku
		goto X
	}
	abw = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < abw {
		goto kq
	}
	abx = abw + -1
	*(*int32)(unsafe.Add(a, uint32(ku))) = abx
	if abx != 0 {
		goto kq
	}
	m.Env.X_Py_Dealloc(m, ku)
	a = m.M
kq:
	aV9 = m.G1
	aWa = *(*int32)(unsafe.Add(a, uint32(aV9)+uint32(_consts[22])))
	hL = Fn5681(m, aWa)
	a = m.M
	if hL == 0 {
		ap = 450
		aq = 0
		goto h
	}
	aWb = m.G1
	aby = *(*int32)(unsafe.Add(a, uint32(aWb)+uint32(_consts[356])))
	aWc = *(*int32)(unsafe.Add(a, uint32(hL)+4))
	abz = *(*int32)(unsafe.Add(a, uint32(aWc)+72))
	if abz == 0 {
		goto s7
	}
	aWd = m.T0[abz].(func(*base.Module, int32, int32) int32)(m, hL, aby)
	a = m.M
	dX = aWd
s8:
	if dX != 0 {
		goto s9
	}
	a8 = hL
	a9 = 450
	ba = 0
	goto u
s7:
	aWe = m.Env.PyObject_GetAttr(m, hL, aby)
	a = m.M
	dX = aWe
	goto s8
s9:
	abA = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < abA {
		goto kr
	}
	abB = abA + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = abB
	if abB != 0 {
		goto kr
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
kr:
	aWf = m.G1
	abC = *(*int32)(unsafe.Add(a, uint32(aWf)+uint32(_consts[357])))
	aWg = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	abD = *(*int32)(unsafe.Add(a, uint32(aWg)+72))
	if abD == 0 {
		goto ta
	}
	aWh = m.T0[abD].(func(*base.Module, int32, int32) int32)(m, dX, abC)
	a = m.M
	hM = aWh
tb:
	if hM != 0 {
		goto tc
	}
	ap = 450
	aq = dX
	goto h
ta:
	aWi = m.Env.PyObject_GetAttr(m, dX, abC)
	a = m.M
	hM = aWi
	goto tb
tc:
	abE = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < abE {
		goto ks
	}
	abF = abE + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = abF
	if abF != 0 {
		goto ks
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
ks:
	Cl = 0
	sI = m.G1
	aWj = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[350])))
	aWk = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[253])))
	aWl = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[1])))
	aWm = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[358])))
	kv = Fn5688(m, sI+849120, Cl, aWj, Cl, aWk, aWl, aWm)
	a = m.M
	if kv == 0 {
		a8 = hM
		a9 = 450
		ba = Cl
		goto u
	}
	aWn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kv)
	a = m.M
	aWo = m.Env.PyDict_SetItem(m, q, hM, kv)
	a = m.M
	if !(0 <= aWo) {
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
	abG = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < abG {
		goto kt
	}
	abH = abG + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = abH
	if abH != 0 {
		goto kt
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
kt:
	abI = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < abI {
		goto ku
	}
	abJ = abI + -1
	*(*int32)(unsafe.Add(a, uint32(kv))) = abJ
	if abJ != 0 {
		goto ku
	}
	m.Env.X_Py_Dealloc(m, kv)
	a = m.M
ku:
	Cn = 0
	sJ = m.G1
	aWp = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[350])))
	aWq = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[253])))
	aWr = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[1])))
	aWs = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[359])))
	kw = Fn5688(m, sJ+849136, Cn, aWp, Cn, aWq, aWr, aWs)
	a = m.M
	if kw == 0 {
		ap = 451
		aq = Cn
		goto h
	}
	aWt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kw)
	a = m.M
	aWu = m.G48
	aWv = m.Env.PyDict_SetItem(m, q, aWu, kw)
	a = m.M
	if !(0 <= aWv) {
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
	abK = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < abK {
		goto kv
	}
	abL = abK + -1
	*(*int32)(unsafe.Add(a, uint32(kw))) = abL
	if abL != 0 {
		goto kv
	}
	m.Env.X_Py_Dealloc(m, kw)
	a = m.M
kv:
	aWw = m.G1
	aWx = *(*int32)(unsafe.Add(a, uint32(aWw)+uint32(_consts[22])))
	hN = Fn5681(m, aWx)
	a = m.M
	if hN == 0 {
		aA = 452
		goto m
	}
	aWy = m.G1
	abM = *(*int32)(unsafe.Add(a, uint32(aWy)+uint32(_consts[356])))
	aWz = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	abN = *(*int32)(unsafe.Add(a, uint32(aWz)+72))
	if abN == 0 {
		goto td
	}
	aWA = m.T0[abN].(func(*base.Module, int32, int32) int32)(m, hN, abM)
	a = m.M
	dY = aWA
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
	aWB = m.Env.PyObject_GetAttr(m, hN, abM)
	a = m.M
	dY = aWB
	goto te
tf:
	abO = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < abO {
		goto kw
	}
	abP = abO + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = abP
	if abP != 0 {
		goto kw
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
kw:
	aWC = m.G1
	abQ = *(*int32)(unsafe.Add(a, uint32(aWC)+uint32(_consts[360])))
	aWD = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	abR = *(*int32)(unsafe.Add(a, uint32(aWD)+72))
	if abR == 0 {
		goto tg
	}
	aWE = m.T0[abR].(func(*base.Module, int32, int32) int32)(m, dY, abQ)
	a = m.M
	hO = aWE
th:
	if hO != 0 {
		goto ti
	}
	a8 = dY
	a9 = 452
	ba = 0
	goto u
tg:
	aWF = m.Env.PyObject_GetAttr(m, dY, abQ)
	a = m.M
	hO = aWF
	goto th
ti:
	abS = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < abS {
		goto kx
	}
	abT = abS + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = abT
	if abT != 0 {
		goto kx
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
kx:
	sK = m.G1
	abU = 0
	aWG = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[350])))
	aWH = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[253])))
	aWI = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[1])))
	aWJ = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[361])))
	kx = Fn5688(m, sK+849152, abU, aWG, abU, aWH, aWI, aWJ)
	a = m.M
	if kx == 0 {
		ap = 452
		aq = hO
		goto h
	}
	aWK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kx)
	a = m.M
	aWL = m.Env.PyDict_SetItem(m, q, hO, kx)
	a = m.M
	if aWL < 0 {
		qN = kx
		qO = hO
		goto L
	}
	abV = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < abV {
		goto ky
	}
	abW = abV + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = abW
	if abW != 0 {
		goto ky
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
ky:
	abX = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < abX {
		goto kz
	}
	abY = abX + -1
	*(*int32)(unsafe.Add(a, uint32(kx))) = abY
	if abY != 0 {
		goto kz
	}
	m.Env.X_Py_Dealloc(m, kx)
	a = m.M
kz:
	aWM = m.G1
	aWN = *(*int32)(unsafe.Add(a, uint32(aWM)+uint32(_consts[22])))
	hP = Fn5681(m, aWN)
	a = m.M
	if hP == 0 {
		ap = 453
		aq = 0
		goto h
	}
	aWO = m.G1
	abZ = *(*int32)(unsafe.Add(a, uint32(aWO)+uint32(_consts[356])))
	aWP = *(*int32)(unsafe.Add(a, uint32(hP)+4))
	ab0 = *(*int32)(unsafe.Add(a, uint32(aWP)+72))
	if ab0 == 0 {
		goto tj
	}
	aWQ = m.T0[ab0].(func(*base.Module, int32, int32) int32)(m, hP, abZ)
	a = m.M
	dZ = aWQ
tk:
	if dZ != 0 {
		goto tl
	}
	a8 = hP
	a9 = 453
	ba = 0
	goto u
tj:
	aWR = m.Env.PyObject_GetAttr(m, hP, abZ)
	a = m.M
	dZ = aWR
	goto tk
tl:
	ab1 = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < ab1 {
		goto kA
	}
	ab2 = ab1 + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = ab2
	if ab2 != 0 {
		goto kA
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
kA:
	aWS = m.G1
	ab3 = *(*int32)(unsafe.Add(a, uint32(aWS)+uint32(_consts[362])))
	aWT = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	ab4 = *(*int32)(unsafe.Add(a, uint32(aWT)+72))
	if ab4 == 0 {
		goto tm
	}
	aWU = m.T0[ab4].(func(*base.Module, int32, int32) int32)(m, dZ, ab3)
	a = m.M
	hQ = aWU
tn:
	if hQ != 0 {
		goto to
	}
	ap = 453
	aq = dZ
	goto h
tm:
	aWV = m.Env.PyObject_GetAttr(m, dZ, ab3)
	a = m.M
	hQ = aWV
	goto tn
to:
	ab5 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < ab5 {
		goto kB
	}
	ab6 = ab5 + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ab6
	if ab6 != 0 {
		goto kB
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
kB:
	Cq = 0
	sL = m.G1
	aWW = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[350])))
	aWX = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[253])))
	aWY = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[1])))
	aWZ = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[363])))
	ky = Fn5688(m, sL+849168, Cq, aWW, Cq, aWX, aWY, aWZ)
	a = m.M
	if ky == 0 {
		a8 = hQ
		a9 = 453
		ba = Cq
		goto u
	}
	aW0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ky)
	a = m.M
	aW1 = m.Env.PyDict_SetItem(m, q, hQ, ky)
	a = m.M
	if !(0 <= aW1) {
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
	ab7 = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < ab7 {
		goto kC
	}
	ab8 = ab7 + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = ab8
	if ab8 != 0 {
		goto kC
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
kC:
	ab9 = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < ab9 {
		goto kD
	}
	aca = ab9 + -1
	*(*int32)(unsafe.Add(a, uint32(ky))) = aca
	if aca != 0 {
		goto kD
	}
	m.Env.X_Py_Dealloc(m, ky)
	a = m.M
kD:
	aW2 = m.G1
	aW3 = *(*int32)(unsafe.Add(a, uint32(aW2)+uint32(_consts[22])))
	hR = Fn5681(m, aW3)
	a = m.M
	if hR == 0 {
		aA = 454
		goto m
	}
	aW4 = m.G1
	acb = *(*int32)(unsafe.Add(a, uint32(aW4)+uint32(_consts[356])))
	aW5 = *(*int32)(unsafe.Add(a, uint32(hR)+4))
	acc = *(*int32)(unsafe.Add(a, uint32(aW5)+72))
	if acc == 0 {
		goto tp
	}
	aW6 = m.T0[acc].(func(*base.Module, int32, int32) int32)(m, hR, acb)
	a = m.M
	d0 = aW6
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
	aW7 = m.Env.PyObject_GetAttr(m, hR, acb)
	a = m.M
	d0 = aW7
	goto tq
tr:
	acd = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < acd {
		goto kE
	}
	ace = acd + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = ace
	if ace != 0 {
		goto kE
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
kE:
	aW8 = m.G1
	acf = *(*int32)(unsafe.Add(a, uint32(aW8)+uint32(_consts[364])))
	aW9 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	acg = *(*int32)(unsafe.Add(a, uint32(aW9)+72))
	if acg == 0 {
		goto ts
	}
	aXa = m.T0[acg].(func(*base.Module, int32, int32) int32)(m, d0, acf)
	a = m.M
	hS = aXa
tt:
	if hS != 0 {
		goto tu
	}
	a8 = d0
	a9 = 454
	ba = 0
	goto u
ts:
	aXb = m.Env.PyObject_GetAttr(m, d0, acf)
	a = m.M
	hS = aXb
	goto tt
tu:
	ach = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < ach {
		goto kF
	}
	aci = ach + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = aci
	if aci != 0 {
		goto kF
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
kF:
	sM = m.G1
	acj = 0
	aXc = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[350])))
	aXd = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[253])))
	aXe = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[1])))
	aXf = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[365])))
	kz = Fn5688(m, sM+849184, acj, aXc, acj, aXd, aXe, aXf)
	a = m.M
	if kz == 0 {
		ap = 454
		aq = hS
		goto h
	}
	aXg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kz)
	a = m.M
	aXh = m.Env.PyDict_SetItem(m, q, hS, kz)
	a = m.M
	if aXh < 0 {
		qN = kz
		qO = hS
		goto L
	}
	ack = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < ack {
		goto kG
	}
	acl = ack + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = acl
	if acl != 0 {
		goto kG
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
kG:
	acm = *(*int32)(unsafe.Add(a, uint32(kz)))
	if 1073741823 < acm {
		goto kH
	}
	acn = acm + -1
	*(*int32)(unsafe.Add(a, uint32(kz))) = acn
	if acn != 0 {
		goto kH
	}
	m.Env.X_Py_Dealloc(m, kz)
	a = m.M
kH:
	aXi = m.G1
	aXj = *(*int32)(unsafe.Add(a, uint32(aXi)+uint32(_consts[22])))
	hT = Fn5681(m, aXj)
	a = m.M
	if hT == 0 {
		ap = 455
		aq = 0
		goto h
	}
	aXk = m.G1
	aco = *(*int32)(unsafe.Add(a, uint32(aXk)+uint32(_consts[366])))
	aXl = *(*int32)(unsafe.Add(a, uint32(hT)+4))
	acp = *(*int32)(unsafe.Add(a, uint32(aXl)+72))
	if acp == 0 {
		goto tv
	}
	aXm = m.T0[acp].(func(*base.Module, int32, int32) int32)(m, hT, aco)
	a = m.M
	hU = aXm
tw:
	if hU != 0 {
		goto tx
	}
	a8 = hT
	a9 = 455
	ba = 0
	goto u
tv:
	aXn = m.Env.PyObject_GetAttr(m, hT, aco)
	a = m.M
	hU = aXn
	goto tw
tx:
	acq = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < acq {
		goto kI
	}
	acr = acq + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = acr
	if acr != 0 {
		goto kI
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
kI:
	sN = m.G1
	acs = 0
	aXo = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[350])))
	aXp = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[253])))
	aXq = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[1])))
	aXr = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[367])))
	kA = Fn5688(m, sN+849200, acs, aXo, acs, aXp, aXq, aXr)
	a = m.M
	if kA == 0 {
		ap = 455
		aq = hU
		goto h
	}
	aXs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kA)
	a = m.M
	aXt = m.Env.PyDict_SetItem(m, q, hU, kA)
	a = m.M
	if aXt < 0 {
		qN = kA
		qO = hU
		goto L
	}
	act = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < act {
		goto kJ
	}
	acu = act + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = acu
	if acu != 0 {
		goto kJ
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
kJ:
	acv = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < acv {
		goto kK
	}
	acw = acv + -1
	*(*int32)(unsafe.Add(a, uint32(kA))) = acw
	if acw != 0 {
		goto kK
	}
	m.Env.X_Py_Dealloc(m, kA)
	a = m.M
kK:
	aXu = m.G1
	aXv = *(*int32)(unsafe.Add(a, uint32(aXu)+uint32(_consts[22])))
	hV = Fn5681(m, aXv)
	a = m.M
	if hV == 0 {
		ap = 456
		aq = 0
		goto h
	}
	aXw = m.G1
	acx = *(*int32)(unsafe.Add(a, uint32(aXw)+uint32(_consts[356])))
	aXx = *(*int32)(unsafe.Add(a, uint32(hV)+4))
	acy = *(*int32)(unsafe.Add(a, uint32(aXx)+72))
	if acy == 0 {
		goto ty
	}
	aXy = m.T0[acy].(func(*base.Module, int32, int32) int32)(m, hV, acx)
	a = m.M
	d1 = aXy
tz:
	if d1 != 0 {
		goto tA
	}
	a8 = hV
	a9 = 456
	ba = 0
	goto u
ty:
	aXz = m.Env.PyObject_GetAttr(m, hV, acx)
	a = m.M
	d1 = aXz
	goto tz
tA:
	acz = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < acz {
		goto kL
	}
	acA = acz + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = acA
	if acA != 0 {
		goto kL
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
kL:
	aXA = m.G1
	acB = *(*int32)(unsafe.Add(a, uint32(aXA)+uint32(_consts[34])))
	aXB = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	acC = *(*int32)(unsafe.Add(a, uint32(aXB)+72))
	if acC == 0 {
		goto tB
	}
	aXC = m.T0[acC].(func(*base.Module, int32, int32) int32)(m, d1, acB)
	a = m.M
	hW = aXC
tC:
	if hW != 0 {
		goto tD
	}
	ap = 456
	aq = d1
	goto h
tB:
	aXD = m.Env.PyObject_GetAttr(m, d1, acB)
	a = m.M
	hW = aXD
	goto tC
tD:
	acD = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < acD {
		goto kM
	}
	acE = acD + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = acE
	if acE != 0 {
		goto kM
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
kM:
	Ct = 0
	sO = m.G1
	aXE = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[350])))
	aXF = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[253])))
	aXG = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[1])))
	aXH = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[368])))
	kB = Fn5688(m, sO+849216, Ct, aXE, Ct, aXF, aXG, aXH)
	a = m.M
	if kB == 0 {
		a8 = hW
		a9 = 456
		ba = Ct
		goto u
	}
	aXI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kB)
	a = m.M
	aXJ = m.Env.PyDict_SetItem(m, q, hW, kB)
	a = m.M
	if !(0 <= aXJ) {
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
	acF = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < acF {
		goto kN
	}
	acG = acF + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = acG
	if acG != 0 {
		goto kN
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
kN:
	acH = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < acH {
		goto kO
	}
	acI = acH + -1
	*(*int32)(unsafe.Add(a, uint32(kB))) = acI
	if acI != 0 {
		goto kO
	}
	m.Env.X_Py_Dealloc(m, kB)
	a = m.M
kO:
	aXK = m.G1
	aXL = *(*int32)(unsafe.Add(a, uint32(aXK)+uint32(_consts[22])))
	hX = Fn5681(m, aXL)
	a = m.M
	if hX == 0 {
		aA = 457
		goto m
	}
	aXM = m.G1
	acJ = *(*int32)(unsafe.Add(a, uint32(aXM)+uint32(_consts[356])))
	aXN = *(*int32)(unsafe.Add(a, uint32(hX)+4))
	acK = *(*int32)(unsafe.Add(a, uint32(aXN)+72))
	if acK == 0 {
		goto tE
	}
	aXO = m.T0[acK].(func(*base.Module, int32, int32) int32)(m, hX, acJ)
	a = m.M
	d2 = aXO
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
	aXP = m.Env.PyObject_GetAttr(m, hX, acJ)
	a = m.M
	d2 = aXP
	goto tF
tG:
	acL = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < acL {
		goto kP
	}
	acM = acL + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = acM
	if acM != 0 {
		goto kP
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
kP:
	aXQ = m.G1
	acN = *(*int32)(unsafe.Add(a, uint32(aXQ)+uint32(_consts[33])))
	aXR = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	acO = *(*int32)(unsafe.Add(a, uint32(aXR)+72))
	if acO == 0 {
		goto tH
	}
	aXS = m.T0[acO].(func(*base.Module, int32, int32) int32)(m, d2, acN)
	a = m.M
	hY = aXS
tI:
	if hY != 0 {
		goto tJ
	}
	a8 = d2
	a9 = 457
	ba = 0
	goto u
tH:
	aXT = m.Env.PyObject_GetAttr(m, d2, acN)
	a = m.M
	hY = aXT
	goto tI
tJ:
	acP = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < acP {
		goto kQ
	}
	acQ = acP + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = acQ
	if acQ != 0 {
		goto kQ
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
kQ:
	sP = m.G1
	acR = 0
	aXU = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[350])))
	aXV = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[253])))
	aXW = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[1])))
	aXX = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[369])))
	kC = Fn5688(m, sP+849232, acR, aXU, acR, aXV, aXW, aXX)
	a = m.M
	if kC == 0 {
		ap = 457
		aq = hY
		goto h
	}
	aXY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kC)
	a = m.M
	aXZ = m.Env.PyDict_SetItem(m, q, hY, kC)
	a = m.M
	if aXZ < 0 {
		qN = kC
		qO = hY
		goto L
	}
	acS = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < acS {
		goto kR
	}
	acT = acS + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = acT
	if acT != 0 {
		goto kR
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
kR:
	acU = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < acU {
		goto kS
	}
	acV = acU + -1
	*(*int32)(unsafe.Add(a, uint32(kC))) = acV
	if acV != 0 {
		goto kS
	}
	m.Env.X_Py_Dealloc(m, kC)
	a = m.M
kS:
	aX0 = m.G1
	aX1 = *(*int32)(unsafe.Add(a, uint32(aX0)+uint32(_consts[22])))
	hZ = Fn5681(m, aX1)
	a = m.M
	if hZ == 0 {
		ap = 458
		aq = 0
		goto h
	}
	aX2 = m.G1
	acW = *(*int32)(unsafe.Add(a, uint32(aX2)+uint32(_consts[356])))
	aX3 = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	acX = *(*int32)(unsafe.Add(a, uint32(aX3)+72))
	if acX == 0 {
		goto tK
	}
	aX4 = m.T0[acX].(func(*base.Module, int32, int32) int32)(m, hZ, acW)
	a = m.M
	d3 = aX4
tL:
	if d3 != 0 {
		goto tM
	}
	ac4 = hZ
	ac5 = 0
tN:
	aI = ac4
	aJ = 458
	aK = ac5
	goto o
tK:
	aX5 = m.Env.PyObject_GetAttr(m, hZ, acW)
	a = m.M
	d3 = aX5
	goto tL
tO:
	aYe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kD)
	a = m.M
	aYf = m.Env.PyDict_SetItem(m, q, h0, kD)
	a = m.M
	if 0 <= aYf {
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
	acY = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < acY {
		goto kT
	}
	acZ = acY + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = acZ
	if acZ != 0 {
		goto kT
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
kT:
	aX6 = m.G1
	ac0 = *(*int32)(unsafe.Add(a, uint32(aX6)+uint32(_consts[35])))
	aX7 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	ac1 = *(*int32)(unsafe.Add(a, uint32(aX7)+72))
	if ac1 == 0 {
		goto tQ
	}
	aX8 = m.T0[ac1].(func(*base.Module, int32, int32) int32)(m, d3, ac0)
	a = m.M
	h0 = aX8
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
	aX9 = m.Env.PyObject_GetAttr(m, d3, ac0)
	a = m.M
	h0 = aX9
	goto tR
tS:
	ac2 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < ac2 {
		goto kU
	}
	ac3 = ac2 + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = ac3
	if ac3 != 0 {
		goto kU
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
kU:
	Cx = 0
	sQ = m.G1
	aYa = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[350])))
	aYb = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[253])))
	aYc = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[1])))
	aYd = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[370])))
	kD = Fn5688(m, sQ+849248, Cx, aYa, Cx, aYb, aYc, aYd)
	a = m.M
	if kD != 0 {
		goto tO
	}
	ac4 = h0
	ac5 = Cx
	goto tN
tP:
	ac6 = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < ac6 {
		goto kV
	}
	ac7 = ac6 + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = ac7
	if ac7 != 0 {
		goto kV
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
kV:
	ac8 = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < ac8 {
		goto kW
	}
	ac9 = ac8 + -1
	*(*int32)(unsafe.Add(a, uint32(kD))) = ac9
	if ac9 != 0 {
		goto kW
	}
	m.Env.X_Py_Dealloc(m, kD)
	a = m.M
kW:
	aYg = m.G1
	aYh = *(*int32)(unsafe.Add(a, uint32(aYg)+uint32(_consts[22])))
	h1 = Fn5681(m, aYh)
	a = m.M
	if h1 == 0 {
		aA = 459
		goto m
	}
	aYi = m.G1
	ada = *(*int32)(unsafe.Add(a, uint32(aYi)+uint32(_consts[356])))
	aYj = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	adb = *(*int32)(unsafe.Add(a, uint32(aYj)+72))
	if adb == 0 {
		goto tT
	}
	aYk = m.T0[adb].(func(*base.Module, int32, int32) int32)(m, h1, ada)
	a = m.M
	d4 = aYk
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
	aYl = m.Env.PyObject_GetAttr(m, h1, ada)
	a = m.M
	d4 = aYl
	goto tU
tV:
	adc = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < adc {
		goto kX
	}
	add = adc + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = add
	if add != 0 {
		goto kX
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
kX:
	aYm = m.G1
	ade = *(*int32)(unsafe.Add(a, uint32(aYm)+uint32(_consts[371])))
	aYn = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	adf = *(*int32)(unsafe.Add(a, uint32(aYn)+72))
	if adf == 0 {
		goto tW
	}
	aYo = m.T0[adf].(func(*base.Module, int32, int32) int32)(m, d4, ade)
	a = m.M
	h2 = aYo
tX:
	if h2 != 0 {
		goto tY
	}
	aI = d4
	aJ = 459
	aK = 0
	goto o
tW:
	aYp = m.Env.PyObject_GetAttr(m, d4, ade)
	a = m.M
	h2 = aYp
	goto tX
tY:
	adg = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < adg {
		goto kY
	}
	adh = adg + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = adh
	if adh != 0 {
		goto kY
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
kY:
	sR = m.G1
	adi = 0
	aYq = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[350])))
	aYr = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[253])))
	aYs = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[1])))
	aYt = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[372])))
	kE = Fn5688(m, sR+849264, adi, aYq, adi, aYr, aYs, aYt)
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
	aYu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kE)
	a = m.M
	aYv = m.Env.PyDict_SetItem(m, q, h2, kE)
	a = m.M
	if !(0 <= aYv) {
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
	adj = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < adj {
		goto kZ
	}
	adk = adj + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = adk
	if adk != 0 {
		goto kZ
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
kZ:
	adl = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < adl {
		goto k0
	}
	adm = adl + -1
	*(*int32)(unsafe.Add(a, uint32(kE))) = adm
	if adm != 0 {
		goto k0
	}
	m.Env.X_Py_Dealloc(m, kE)
	a = m.M
k0:
	aYw = m.G1
	aYx = *(*int32)(unsafe.Add(a, uint32(aYw)+uint32(_consts[22])))
	h3 = Fn5681(m, aYx)
	a = m.M
	if h3 == 0 {
		aH = 460
		goto p
	}
	aYy = m.G1
	adn = *(*int32)(unsafe.Add(a, uint32(aYy)+uint32(_consts[373])))
	aYz = *(*int32)(unsafe.Add(a, uint32(h3)+4))
	ado = *(*int32)(unsafe.Add(a, uint32(aYz)+72))
	if ado == 0 {
		goto tZ
	}
	aYA = m.T0[ado].(func(*base.Module, int32, int32) int32)(m, h3, adn)
	a = m.M
	h4 = aYA
t0:
	if h4 != 0 {
		goto t1
	}
	aI = h3
	aJ = 460
	aK = 0
	goto o
tZ:
	aYB = m.Env.PyObject_GetAttr(m, h3, adn)
	a = m.M
	h4 = aYB
	goto t0
t1:
	adp = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < adp {
		goto k1
	}
	adq = adp + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = adq
	if adq != 0 {
		goto k1
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
k1:
	sS = m.G1
	adr = 0
	aYC = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[350])))
	aYD = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[253])))
	aYE = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[1])))
	aYF = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[374])))
	kF = Fn5688(m, sS+849280, adr, aYC, adr, aYD, aYE, aYF)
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
	aYG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kF)
	a = m.M
	aYH = m.Env.PyDict_SetItem(m, q, h4, kF)
	a = m.M
	if !(0 <= aYH) {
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
	ads = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < ads {
		goto k2
	}
	adt = ads + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = adt
	if adt != 0 {
		goto k2
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
k2:
	adu = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < adu {
		goto k3
	}
	adv = adu + -1
	*(*int32)(unsafe.Add(a, uint32(kF))) = adv
	if adv != 0 {
		goto k3
	}
	m.Env.X_Py_Dealloc(m, kF)
	a = m.M
k3:
	aYI = m.G1
	aYJ = *(*int32)(unsafe.Add(a, uint32(aYI)+uint32(_consts[22])))
	h5 = Fn5681(m, aYJ)
	a = m.M
	if h5 == 0 {
		aH = 461
		goto p
	}
	aYK = m.G1
	adw = *(*int32)(unsafe.Add(a, uint32(aYK)+uint32(_consts[375])))
	aYL = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	adx = *(*int32)(unsafe.Add(a, uint32(aYL)+72))
	if adx == 0 {
		goto t2
	}
	aYM = m.T0[adx].(func(*base.Module, int32, int32) int32)(m, h5, adw)
	a = m.M
	h6 = aYM
t3:
	if h6 != 0 {
		goto t4
	}
	aI = h5
	aJ = 461
	aK = 0
	goto o
t2:
	aYN = m.Env.PyObject_GetAttr(m, h5, adw)
	a = m.M
	h6 = aYN
	goto t3
t4:
	ady = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < ady {
		goto k4
	}
	adz = ady + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = adz
	if adz != 0 {
		goto k4
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
k4:
	sT = m.G1
	adA = 0
	aYO = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[350])))
	aYP = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[253])))
	aYQ = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[1])))
	aYR = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[376])))
	kG = Fn5688(m, sT+849296, adA, aYO, adA, aYP, aYQ, aYR)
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
	aYS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kG)
	a = m.M
	aYT = m.Env.PyDict_SetItem(m, q, h6, kG)
	a = m.M
	if !(0 <= aYT) {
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
	adB = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < adB {
		goto k5
	}
	adC = adB + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = adC
	if adC != 0 {
		goto k5
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
k5:
	adD = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < adD {
		goto k6
	}
	adE = adD + -1
	*(*int32)(unsafe.Add(a, uint32(kG))) = adE
	if adE != 0 {
		goto k6
	}
	m.Env.X_Py_Dealloc(m, kG)
	a = m.M
k6:
	aYU = m.G1
	aYV = *(*int32)(unsafe.Add(a, uint32(aYU)+uint32(_consts[22])))
	h7 = Fn5681(m, aYV)
	a = m.M
	if h7 == 0 {
		aH = 462
		goto p
	}
	aYW = m.G1
	adF = *(*int32)(unsafe.Add(a, uint32(aYW)+uint32(_consts[377])))
	aYX = *(*int32)(unsafe.Add(a, uint32(h7)+4))
	adG = *(*int32)(unsafe.Add(a, uint32(aYX)+72))
	if adG == 0 {
		goto t5
	}
	aYY = m.T0[adG].(func(*base.Module, int32, int32) int32)(m, h7, adF)
	a = m.M
	h8 = aYY
t6:
	if h8 != 0 {
		goto t7
	}
	aI = h7
	aJ = 462
	aK = 0
	goto o
t5:
	aYZ = m.Env.PyObject_GetAttr(m, h7, adF)
	a = m.M
	h8 = aYZ
	goto t6
t7:
	adH = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < adH {
		goto k7
	}
	adI = adH + -1
	*(*int32)(unsafe.Add(a, uint32(h7))) = adI
	if adI != 0 {
		goto k7
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
k7:
	sU = m.G1
	adJ = 0
	aY0 = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[350])))
	aY1 = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[253])))
	aY2 = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[1])))
	aY3 = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[378])))
	kH = Fn5688(m, sU+849312, adJ, aY0, adJ, aY1, aY2, aY3)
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
	aY4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kH)
	a = m.M
	aY5 = m.Env.PyDict_SetItem(m, q, h8, kH)
	a = m.M
	if !(0 <= aY5) {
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
	adK = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < adK {
		goto k8
	}
	adL = adK + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = adL
	if adL != 0 {
		goto k8
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
k8:
	adM = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < adM {
		goto k9
	}
	adN = adM + -1
	*(*int32)(unsafe.Add(a, uint32(kH))) = adN
	if adN != 0 {
		goto k9
	}
	m.Env.X_Py_Dealloc(m, kH)
	a = m.M
k9:
	aY6 = m.G1
	aY7 = *(*int32)(unsafe.Add(a, uint32(aY6)+uint32(_consts[22])))
	h9 = Fn5681(m, aY7)
	a = m.M
	if h9 == 0 {
		aH = 463
		goto p
	}
	aY8 = m.G1
	adO = *(*int32)(unsafe.Add(a, uint32(aY8)+uint32(_consts[356])))
	aY9 = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	adP = *(*int32)(unsafe.Add(a, uint32(aY9)+72))
	if adP == 0 {
		goto t8
	}
	aZa = m.T0[adP].(func(*base.Module, int32, int32) int32)(m, h9, adO)
	a = m.M
	d5 = aZa
t9:
	if d5 != 0 {
		goto ua
	}
	aI = h9
	aJ = 463
	aK = 0
	goto o
t8:
	aZb = m.Env.PyObject_GetAttr(m, h9, adO)
	a = m.M
	d5 = aZb
	goto t9
ua:
	adQ = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < adQ {
		goto la
	}
	adR = adQ + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = adR
	if adR != 0 {
		goto la
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
la:
	aZc = m.G1
	adS = *(*int32)(unsafe.Add(a, uint32(aZc)+uint32(_consts[32])))
	aZd = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	adT = *(*int32)(unsafe.Add(a, uint32(aZd)+72))
	if adT == 0 {
		goto ub
	}
	aZe = m.T0[adT].(func(*base.Module, int32, int32) int32)(m, d5, adS)
	a = m.M
	c5 = aZe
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
	aZf = m.Env.PyObject_GetAttr(m, d5, adS)
	a = m.M
	c5 = aZf
	goto uc
ud:
	adU = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < adU {
		goto lb
	}
	adV = adU + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = adV
	if adV != 0 {
		goto lb
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
lb:
	CJ = 463
	aZg = m.G1
	aZh = *(*int32)(unsafe.Add(a, uint32(aZg)+uint32(_consts[257])))
	qs = Fn5681(m, aZh)
	a = m.M
	if qs == 0 {
		wY = c5
		wZ = CJ
		goto W
	}
	aZi = m.G1
	aZj = *(*int32)(unsafe.Add(a, uint32(aZi)+uint32(_consts[242])))
	sV = Fn5681(m, aZj)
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
	qt = Fn5687(m, qs, b+52, -2147483647)
	a = m.M
	adW = *(*int32)(unsafe.Add(a, uint32(sV)))
	if 1073741823 < adW {
		goto lc
	}
	adX = adW + -1
	*(*int32)(unsafe.Add(a, uint32(sV))) = adX
	if adX != 0 {
		goto lc
	}
	m.Env.X_Py_Dealloc(m, sV)
	a = m.M
lc:
	adY = *(*int32)(unsafe.Add(a, uint32(qs)))
	if 1073741823 < adY {
		goto ld
	}
	adZ = adY + -1
	*(*int32)(unsafe.Add(a, uint32(qs))) = adZ
	if adZ != 0 {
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
	aZk = m.Env.PyDict_SetItem(m, q, c5, qt)
	a = m.M
	if !(0 <= aZk) {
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
	ad0 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ad0 {
		goto le
	}
	ad1 = ad0 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = ad1
	if ad1 != 0 {
		goto le
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
le:
	ad2 = *(*int32)(unsafe.Add(a, uint32(qt)))
	if 1073741823 < ad2 {
		goto lf
	}
	ad3 = ad2 + -1
	*(*int32)(unsafe.Add(a, uint32(qt))) = ad3
	if ad3 != 0 {
		goto lf
	}
	m.Env.X_Py_Dealloc(m, qt)
	a = m.M
lf:
	aZl = m.G1
	aZm = *(*int32)(unsafe.Add(a, uint32(aZl)+uint32(_consts[22])))
	ia = Fn5681(m, aZm)
	a = m.M
	if ia == 0 {
		aA = 464
		goto m
	}
	aZn = m.G1
	ad4 = *(*int32)(unsafe.Add(a, uint32(aZn)+uint32(_consts[356])))
	aZo = *(*int32)(unsafe.Add(a, uint32(ia)+4))
	ad5 = *(*int32)(unsafe.Add(a, uint32(aZo)+72))
	if ad5 == 0 {
		goto ue
	}
	aZp = m.T0[ad5].(func(*base.Module, int32, int32) int32)(m, ia, ad4)
	a = m.M
	d6 = aZp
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
	aZq = m.Env.PyObject_GetAttr(m, ia, ad4)
	a = m.M
	d6 = aZq
	goto uf
ug:
	ad6 = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < ad6 {
		goto lg
	}
	ad7 = ad6 + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = ad7
	if ad7 != 0 {
		goto lg
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
lg:
	aZr = m.G1
	ad8 = *(*int32)(unsafe.Add(a, uint32(aZr)+uint32(_consts[379])))
	aZs = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	ad9 = *(*int32)(unsafe.Add(a, uint32(aZs)+72))
	if ad9 == 0 {
		goto uh
	}
	aZt = m.T0[ad9].(func(*base.Module, int32, int32) int32)(m, d6, ad8)
	a = m.M
	ib = aZt
ui:
	if ib != 0 {
		goto uj
	}
	aI = d6
	aJ = 464
	aK = 0
	goto o
uh:
	aZu = m.Env.PyObject_GetAttr(m, d6, ad8)
	a = m.M
	ib = aZu
	goto ui
uj:
	aea = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < aea {
		goto lh
	}
	aeb = aea + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = aeb
	if aeb != 0 {
		goto lh
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
lh:
	sW = m.G1
	aec = 0
	aZv = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[350])))
	aZw = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[253])))
	aZx = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[1])))
	aZy = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[380])))
	kI = Fn5688(m, sW+849328, aec, aZv, aec, aZw, aZx, aZy)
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
	aZz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kI)
	a = m.M
	aZA = m.Env.PyDict_SetItem(m, q, ib, kI)
	a = m.M
	if !(0 <= aZA) {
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
	aed = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < aed {
		goto li
	}
	aee = aed + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = aee
	if aee != 0 {
		goto li
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
li:
	aef = *(*int32)(unsafe.Add(a, uint32(kI)))
	if 1073741823 < aef {
		goto lj
	}
	aeg = aef + -1
	*(*int32)(unsafe.Add(a, uint32(kI))) = aeg
	if aeg != 0 {
		goto lj
	}
	m.Env.X_Py_Dealloc(m, kI)
	a = m.M
lj:
	aZB = m.G1
	aZC = *(*int32)(unsafe.Add(a, uint32(aZB)+uint32(_consts[48])))
	kJ = Fn5681(m, aZC)
	a = m.M
	if kJ == 0 {
		aH = 465
		goto p
	}
	CO = 0
	sX = m.G1
	aZD = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[350])))
	aZE = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[253])))
	aZF = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[1])))
	aZG = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[381])))
	kK = Fn5688(m, sX+849344, CO, aZD, CO, aZE, aZF, aZG)
	a = m.M
	if kK == 0 {
		aI = kJ
		aJ = 465
		aK = CO
		goto o
	}
	aZH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kK)
	a = m.M
	aZI = m.Env.PyDict_SetItem(m, q, kJ, kK)
	a = m.M
	if !(0 <= aZI) {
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
	aeh = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < aeh {
		goto lk
	}
	aei = aeh + -1
	*(*int32)(unsafe.Add(a, uint32(kJ))) = aei
	if aei != 0 {
		goto lk
	}
	m.Env.X_Py_Dealloc(m, kJ)
	a = m.M
lk:
	aej = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < aej {
		goto ll
	}
	aek = aej + -1
	*(*int32)(unsafe.Add(a, uint32(kK))) = aek
	if aek != 0 {
		goto ll
	}
	m.Env.X_Py_Dealloc(m, kK)
	a = m.M
ll:
	ael = 466
	aZJ = m.G1
	aZK = *(*int32)(unsafe.Add(a, uint32(aZJ)+uint32(_consts[382])))
	kL = Fn5681(m, aZK)
	a = m.M
	if kL == 0 {
		aH = ael
		goto p
	}
	sY = m.G1
	aem = 0
	aZL = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[350])))
	aZM = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[253])))
	aZN = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[1])))
	aZO = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[383])))
	kM = Fn5688(m, sY+849360, aem, aZL, aem, aZM, aZN, aZO)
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
		o = ael
		p = kL
		goto a
	}
	aZP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kM)
	a = m.M
	aZQ = m.Env.PyDict_SetItem(m, q, kL, kM)
	a = m.M
	if !(0 <= aZQ) {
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
	aen = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < aen {
		goto lm
	}
	aeo = aen + -1
	*(*int32)(unsafe.Add(a, uint32(kL))) = aeo
	if aeo != 0 {
		goto lm
	}
	m.Env.X_Py_Dealloc(m, kL)
	a = m.M
lm:
	aep = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < aep {
		goto ln
	}
	aeq = aep + -1
	*(*int32)(unsafe.Add(a, uint32(kM))) = aeq
	if aeq != 0 {
		goto ln
	}
	m.Env.X_Py_Dealloc(m, kM)
	a = m.M
ln:
	aZR = m.G1
	aZS = *(*int32)(unsafe.Add(a, uint32(aZR)+uint32(_consts[49])))
	kN = Fn5681(m, aZS)
	a = m.M
	if kN == 0 {
		aH = 467
		goto p
	}
	CS = 0
	sZ = m.G1
	aZT = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[350])))
	aZU = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[253])))
	aZV = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[1])))
	aZW = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[384])))
	kO = Fn5688(m, sZ+849376, CS, aZT, CS, aZU, aZV, aZW)
	a = m.M
	if kO == 0 {
		aI = kN
		aJ = 467
		aK = CS
		goto o
	}
	aZX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kO)
	a = m.M
	aZY = m.Env.PyDict_SetItem(m, q, kN, kO)
	a = m.M
	if !(0 <= aZY) {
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
	aer = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < aer {
		goto lo
	}
	aes = aer + -1
	*(*int32)(unsafe.Add(a, uint32(kN))) = aes
	if aes != 0 {
		goto lo
	}
	m.Env.X_Py_Dealloc(m, kN)
	a = m.M
lo:
	aet = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < aet {
		goto lp
	}
	aeu = aet + -1
	*(*int32)(unsafe.Add(a, uint32(kO))) = aeu
	if aeu != 0 {
		goto lp
	}
	m.Env.X_Py_Dealloc(m, kO)
	a = m.M
lp:
	aev = 468
	aZZ = m.G1
	aZ0 = *(*int32)(unsafe.Add(a, uint32(aZZ)+uint32(_consts[385])))
	kP = Fn5681(m, aZ0)
	a = m.M
	if kP == 0 {
		aH = aev
		goto p
	}
	s0 = m.G1
	aew = 0
	aZ1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[350])))
	aZ2 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[253])))
	aZ3 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[1])))
	aZ4 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[386])))
	kQ = Fn5688(m, s0+849392, aew, aZ1, aew, aZ2, aZ3, aZ4)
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
		o = aev
		p = kP
		goto a
	}
	aZ5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kQ)
	a = m.M
	aZ6 = m.Env.PyDict_SetItem(m, q, kP, kQ)
	a = m.M
	if !(0 <= aZ6) {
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
	aex = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < aex {
		goto lq
	}
	aey = aex + -1
	*(*int32)(unsafe.Add(a, uint32(kP))) = aey
	if aey != 0 {
		goto lq
	}
	m.Env.X_Py_Dealloc(m, kP)
	a = m.M
lq:
	aez = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < aez {
		goto lr
	}
	aeA = aez + -1
	*(*int32)(unsafe.Add(a, uint32(kQ))) = aeA
	if aeA != 0 {
		goto lr
	}
	m.Env.X_Py_Dealloc(m, kQ)
	a = m.M
lr:
	aZ7 = m.G1
	aZ8 = *(*int32)(unsafe.Add(a, uint32(aZ7)+uint32(_consts[50])))
	kR = Fn5681(m, aZ8)
	a = m.M
	if kR == 0 {
		aH = 469
		goto p
	}
	CW = 0
	s1 = m.G1
	aZ9 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[350])))
	a0a = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[253])))
	a0b = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[1])))
	a0c = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[387])))
	kS = Fn5688(m, s1+849408, CW, aZ9, CW, a0a, a0b, a0c)
	a = m.M
	if kS == 0 {
		aI = kR
		aJ = 469
		aK = CW
		goto o
	}
	a0d = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kS)
	a = m.M
	a0e = m.Env.PyDict_SetItem(m, q, kR, kS)
	a = m.M
	if !(0 <= a0e) {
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
	aeB = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < aeB {
		goto ls
	}
	aeC = aeB + -1
	*(*int32)(unsafe.Add(a, uint32(kR))) = aeC
	if aeC != 0 {
		goto ls
	}
	m.Env.X_Py_Dealloc(m, kR)
	a = m.M
ls:
	aeD = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < aeD {
		goto lt
	}
	aeE = aeD + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = aeE
	if aeE != 0 {
		goto lt
	}
	m.Env.X_Py_Dealloc(m, kS)
	a = m.M
lt:
	aeF = 470
	a0f = m.G1
	a0g = *(*int32)(unsafe.Add(a, uint32(a0f)+uint32(_consts[388])))
	kT = Fn5681(m, a0g)
	a = m.M
	if kT == 0 {
		aH = aeF
		goto p
	}
	s2 = m.G1
	aeG = 0
	a0h = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[350])))
	a0i = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[253])))
	a0j = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[1])))
	a0k = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[389])))
	kU = Fn5688(m, s2+849424, aeG, a0h, aeG, a0i, a0j, a0k)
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
		o = aeF
		p = kT
		goto a
	}
	a0l = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kU)
	a = m.M
	a0m = m.Env.PyDict_SetItem(m, q, kT, kU)
	a = m.M
	if !(0 <= a0m) {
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
	aeH = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < aeH {
		goto lu
	}
	aeI = aeH + -1
	*(*int32)(unsafe.Add(a, uint32(kT))) = aeI
	if aeI != 0 {
		goto lu
	}
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
lu:
	aeJ = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < aeJ {
		goto lv
	}
	aeK = aeJ + -1
	*(*int32)(unsafe.Add(a, uint32(kU))) = aeK
	if aeK != 0 {
		goto lv
	}
	m.Env.X_Py_Dealloc(m, kU)
	a = m.M
lv:
	a0n = m.G1
	a0o = *(*int32)(unsafe.Add(a, uint32(a0n)+uint32(_consts[26])))
	ic = Fn5681(m, a0o)
	a = m.M
	if ic == 0 {
		aH = 471
		goto p
	}
	a0p = m.G1
	aeL = *(*int32)(unsafe.Add(a, uint32(a0p)+uint32(_consts[390])))
	a0q = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	aeM = *(*int32)(unsafe.Add(a, uint32(a0q)+72))
	if aeM == 0 {
		goto uk
	}
	a0r = m.T0[aeM].(func(*base.Module, int32, int32) int32)(m, ic, aeL)
	a = m.M
	id = a0r
ul:
	if id != 0 {
		goto um
	}
	aI = ic
	aJ = 471
	aK = 0
	goto o
uk:
	a0s = m.Env.PyObject_GetAttr(m, ic, aeL)
	a = m.M
	id = a0s
	goto ul
um:
	aeN = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < aeN {
		goto lw
	}
	aeO = aeN + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = aeO
	if aeO != 0 {
		goto lw
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
lw:
	s3 = m.G1
	aeP = 0
	a0t = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[350])))
	a0u = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[253])))
	a0v = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[1])))
	a0w = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[391])))
	kV = Fn5688(m, s3+849440, aeP, a0t, aeP, a0u, a0v, a0w)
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
	a0x = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kV)
	a = m.M
	a0y = m.Env.PyDict_SetItem(m, q, id, kV)
	a = m.M
	if !(0 <= a0y) {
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
	aeQ = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < aeQ {
		goto lx
	}
	aeR = aeQ + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = aeR
	if aeR != 0 {
		goto lx
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
lx:
	aeS = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < aeS {
		goto ly
	}
	aeT = aeS + -1
	*(*int32)(unsafe.Add(a, uint32(kV))) = aeT
	if aeT != 0 {
		goto ly
	}
	m.Env.X_Py_Dealloc(m, kV)
	a = m.M
ly:
	a0z = m.G1
	a0A = *(*int32)(unsafe.Add(a, uint32(a0z)+uint32(_consts[27])))
	ie = Fn5681(m, a0A)
	a = m.M
	if ie == 0 {
		aH = 472
		goto p
	}
	a0B = m.G1
	aeU = *(*int32)(unsafe.Add(a, uint32(a0B)+uint32(_consts[392])))
	a0C = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	aeV = *(*int32)(unsafe.Add(a, uint32(a0C)+72))
	if aeV == 0 {
		goto un
	}
	a0D = m.T0[aeV].(func(*base.Module, int32, int32) int32)(m, ie, aeU)
	a = m.M
	ig = a0D
uo:
	if ig != 0 {
		goto up
	}
	aI = ie
	aJ = 472
	aK = 0
	goto o
un:
	a0E = m.Env.PyObject_GetAttr(m, ie, aeU)
	a = m.M
	ig = a0E
	goto uo
up:
	aeW = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < aeW {
		goto lz
	}
	aeX = aeW + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = aeX
	if aeX != 0 {
		goto lz
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
lz:
	s4 = m.G1
	aeY = 0
	a0F = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[350])))
	a0G = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[253])))
	a0H = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[1])))
	a0I = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[393])))
	kW = Fn5688(m, s4+849456, aeY, a0F, aeY, a0G, a0H, a0I)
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
	a0J = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kW)
	a = m.M
	a0K = m.Env.PyDict_SetItem(m, q, ig, kW)
	a = m.M
	if !(0 <= a0K) {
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
	aeZ = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < aeZ {
		goto lA
	}
	ae0 = aeZ + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = ae0
	if ae0 != 0 {
		goto lA
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
lA:
	ae1 = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < ae1 {
		goto lB
	}
	ae2 = ae1 + -1
	*(*int32)(unsafe.Add(a, uint32(kW))) = ae2
	if ae2 != 0 {
		goto lB
	}
	m.Env.X_Py_Dealloc(m, kW)
	a = m.M
lB:
	a0L = m.G1
	a0M = *(*int32)(unsafe.Add(a, uint32(a0L)+uint32(_consts[27])))
	ih = Fn5681(m, a0M)
	a = m.M
	if ih == 0 {
		aH = 473
		goto p
	}
	a0N = m.G1
	ae3 = *(*int32)(unsafe.Add(a, uint32(a0N)+uint32(_consts[394])))
	a0O = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	ae4 = *(*int32)(unsafe.Add(a, uint32(a0O)+72))
	if ae4 == 0 {
		goto uq
	}
	a0P = m.T0[ae4].(func(*base.Module, int32, int32) int32)(m, ih, ae3)
	a = m.M
	ii = a0P
ur:
	if ii != 0 {
		goto us
	}
	aI = ih
	aJ = 473
	aK = 0
	goto o
uq:
	a0Q = m.Env.PyObject_GetAttr(m, ih, ae3)
	a = m.M
	ii = a0Q
	goto ur
us:
	ae5 = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < ae5 {
		goto lC
	}
	ae6 = ae5 + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = ae6
	if ae6 != 0 {
		goto lC
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
lC:
	s5 = m.G1
	ae7 = 0
	a0R = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[350])))
	a0S = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[253])))
	a0T = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[1])))
	a0U = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[395])))
	kX = Fn5688(m, s5+849472, ae7, a0R, ae7, a0S, a0T, a0U)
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
	a0V = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kX)
	a = m.M
	a0W = m.Env.PyDict_SetItem(m, q, ii, kX)
	a = m.M
	if !(0 <= a0W) {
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
	ae8 = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < ae8 {
		goto lD
	}
	ae9 = ae8 + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = ae9
	if ae9 != 0 {
		goto lD
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
lD:
	afa = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < afa {
		goto lE
	}
	afb = afa + -1
	*(*int32)(unsafe.Add(a, uint32(kX))) = afb
	if afb != 0 {
		goto lE
	}
	m.Env.X_Py_Dealloc(m, kX)
	a = m.M
lE:
	a0X = m.G1
	a0Y = *(*int32)(unsafe.Add(a, uint32(a0X)+uint32(_consts[27])))
	ij = Fn5681(m, a0Y)
	a = m.M
	if ij == 0 {
		aH = 474
		goto p
	}
	a0Z = m.G1
	afc = *(*int32)(unsafe.Add(a, uint32(a0Z)+uint32(_consts[396])))
	a00 = *(*int32)(unsafe.Add(a, uint32(ij)+4))
	afd = *(*int32)(unsafe.Add(a, uint32(a00)+72))
	if afd == 0 {
		goto ut
	}
	a01 = m.T0[afd].(func(*base.Module, int32, int32) int32)(m, ij, afc)
	a = m.M
	ik = a01
uu:
	if ik != 0 {
		goto uv
	}
	aI = ij
	aJ = 474
	aK = 0
	goto o
ut:
	a02 = m.Env.PyObject_GetAttr(m, ij, afc)
	a = m.M
	ik = a02
	goto uu
uv:
	afe = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < afe {
		goto lF
	}
	aff = afe + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = aff
	if aff != 0 {
		goto lF
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
lF:
	s6 = m.G1
	afg = 0
	a03 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[350])))
	a04 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[253])))
	a05 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[1])))
	a06 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[397])))
	kY = Fn5688(m, s6+849488, afg, a03, afg, a04, a05, a06)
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
	a07 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kY)
	a = m.M
	a08 = m.Env.PyDict_SetItem(m, q, ik, kY)
	a = m.M
	if !(0 <= a08) {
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
	afh = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < afh {
		goto lG
	}
	afi = afh + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = afi
	if afi != 0 {
		goto lG
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
lG:
	afj = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < afj {
		goto lH
	}
	afk = afj + -1
	*(*int32)(unsafe.Add(a, uint32(kY))) = afk
	if afk != 0 {
		goto lH
	}
	m.Env.X_Py_Dealloc(m, kY)
	a = m.M
lH:
	a09 = m.G1
	a1a = *(*int32)(unsafe.Add(a, uint32(a09)+uint32(_consts[27])))
	il = Fn5681(m, a1a)
	a = m.M
	if il == 0 {
		aH = 475
		goto p
	}
	a1b = m.G1
	afl = *(*int32)(unsafe.Add(a, uint32(a1b)+uint32(_consts[398])))
	a1c = *(*int32)(unsafe.Add(a, uint32(il)+4))
	afm = *(*int32)(unsafe.Add(a, uint32(a1c)+72))
	if afm == 0 {
		goto uw
	}
	a1d = m.T0[afm].(func(*base.Module, int32, int32) int32)(m, il, afl)
	a = m.M
	im = a1d
ux:
	if im != 0 {
		goto uy
	}
	aI = il
	aJ = 475
	aK = 0
	goto o
uw:
	a1e = m.Env.PyObject_GetAttr(m, il, afl)
	a = m.M
	im = a1e
	goto ux
uy:
	afn = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < afn {
		goto lI
	}
	afo = afn + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = afo
	if afo != 0 {
		goto lI
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
lI:
	s7 = m.G1
	afp = 0
	a1f = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[350])))
	a1g = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[253])))
	a1h = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[1])))
	a1i = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[399])))
	kZ = Fn5688(m, s7+849504, afp, a1f, afp, a1g, a1h, a1i)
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
	a1j = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kZ)
	a = m.M
	a1k = m.Env.PyDict_SetItem(m, q, im, kZ)
	a = m.M
	if !(0 <= a1k) {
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
	afq = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < afq {
		goto lJ
	}
	afr = afq + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = afr
	if afr != 0 {
		goto lJ
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
lJ:
	afs = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < afs {
		goto lK
	}
	aft = afs + -1
	*(*int32)(unsafe.Add(a, uint32(kZ))) = aft
	if aft != 0 {
		goto lK
	}
	m.Env.X_Py_Dealloc(m, kZ)
	a = m.M
lK:
	a1l = m.G1
	a1m = *(*int32)(unsafe.Add(a, uint32(a1l)+uint32(_consts[27])))
	in = Fn5681(m, a1m)
	a = m.M
	if in == 0 {
		aH = 476
		goto p
	}
	a1n = m.G1
	afu = *(*int32)(unsafe.Add(a, uint32(a1n)+uint32(_consts[400])))
	a1o = *(*int32)(unsafe.Add(a, uint32(in)+4))
	afv = *(*int32)(unsafe.Add(a, uint32(a1o)+72))
	if afv == 0 {
		goto uz
	}
	a1p = m.T0[afv].(func(*base.Module, int32, int32) int32)(m, in, afu)
	a = m.M
	io = a1p
uA:
	if io != 0 {
		goto uB
	}
	aI = in
	aJ = 476
	aK = 0
	goto o
uz:
	a1q = m.Env.PyObject_GetAttr(m, in, afu)
	a = m.M
	io = a1q
	goto uA
uB:
	afw = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < afw {
		goto lL
	}
	afx = afw + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = afx
	if afx != 0 {
		goto lL
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
lL:
	s8 = m.G1
	afy = 0
	a1r = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[350])))
	a1s = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[253])))
	a1t = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[1])))
	a1u = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[401])))
	k0 = Fn5688(m, s8+849520, afy, a1r, afy, a1s, a1t, a1u)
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
	a1v = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k0)
	a = m.M
	a1w = m.Env.PyDict_SetItem(m, q, io, k0)
	a = m.M
	if !(0 <= a1w) {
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
	afz = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < afz {
		goto lM
	}
	afA = afz + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = afA
	if afA != 0 {
		goto lM
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
lM:
	afB = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < afB {
		goto lN
	}
	afC = afB + -1
	*(*int32)(unsafe.Add(a, uint32(k0))) = afC
	if afC != 0 {
		goto lN
	}
	m.Env.X_Py_Dealloc(m, k0)
	a = m.M
lN:
	a1x = m.G1
	a1y = *(*int32)(unsafe.Add(a, uint32(a1x)+uint32(_consts[27])))
	ip = Fn5681(m, a1y)
	a = m.M
	if ip == 0 {
		aH = 477
		goto p
	}
	a1z = m.G1
	afD = *(*int32)(unsafe.Add(a, uint32(a1z)+uint32(_consts[402])))
	a1A = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	afE = *(*int32)(unsafe.Add(a, uint32(a1A)+72))
	if afE == 0 {
		goto uC
	}
	a1B = m.T0[afE].(func(*base.Module, int32, int32) int32)(m, ip, afD)
	a = m.M
	iq = a1B
uD:
	if iq != 0 {
		goto uE
	}
	aI = ip
	aJ = 477
	aK = 0
	goto o
uC:
	a1C = m.Env.PyObject_GetAttr(m, ip, afD)
	a = m.M
	iq = a1C
	goto uD
uE:
	afF = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < afF {
		goto lO
	}
	afG = afF + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = afG
	if afG != 0 {
		goto lO
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
lO:
	s9 = m.G1
	afH = 0
	a1D = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[350])))
	a1E = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[253])))
	a1F = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[1])))
	a1G = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[403])))
	k1 = Fn5688(m, s9+849536, afH, a1D, afH, a1E, a1F, a1G)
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
	a1H = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k1)
	a = m.M
	a1I = m.Env.PyDict_SetItem(m, q, iq, k1)
	a = m.M
	if !(0 <= a1I) {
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
	afI = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < afI {
		goto lP
	}
	afJ = afI + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = afJ
	if afJ != 0 {
		goto lP
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
lP:
	afK = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < afK {
		goto lQ
	}
	afL = afK + -1
	*(*int32)(unsafe.Add(a, uint32(k1))) = afL
	if afL != 0 {
		goto lQ
	}
	m.Env.X_Py_Dealloc(m, k1)
	a = m.M
lQ:
	a1J = m.G1
	a1K = *(*int32)(unsafe.Add(a, uint32(a1J)+uint32(_consts[28])))
	ir = Fn5681(m, a1K)
	a = m.M
	if ir == 0 {
		aH = 478
		goto p
	}
	a1L = m.G1
	afM = *(*int32)(unsafe.Add(a, uint32(a1L)+uint32(_consts[243])))
	a1M = *(*int32)(unsafe.Add(a, uint32(ir)+4))
	afN = *(*int32)(unsafe.Add(a, uint32(a1M)+72))
	if afN == 0 {
		goto uF
	}
	a1N = m.T0[afN].(func(*base.Module, int32, int32) int32)(m, ir, afM)
	a = m.M
	is = a1N
uG:
	if is != 0 {
		goto uH
	}
	aI = ir
	aJ = 478
	aK = 0
	goto o
uF:
	a1O = m.Env.PyObject_GetAttr(m, ir, afM)
	a = m.M
	is = a1O
	goto uG
uH:
	afO = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < afO {
		goto lR
	}
	afP = afO + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = afP
	if afP != 0 {
		goto lR
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
lR:
	ta = m.G1
	afQ = 0
	a1P = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[350])))
	a1Q = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[253])))
	a1R = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[1])))
	a1S = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[404])))
	k2 = Fn5688(m, ta+849552, afQ, a1P, afQ, a1Q, a1R, a1S)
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
	a1T = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k2)
	a = m.M
	a1U = m.Env.PyDict_SetItem(m, q, is, k2)
	a = m.M
	if !(0 <= a1U) {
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
	afR = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < afR {
		goto lS
	}
	afS = afR + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = afS
	if afS != 0 {
		goto lS
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
lS:
	afT = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < afT {
		goto lT
	}
	afU = afT + -1
	*(*int32)(unsafe.Add(a, uint32(k2))) = afU
	if afU != 0 {
		goto lT
	}
	m.Env.X_Py_Dealloc(m, k2)
	a = m.M
lT:
	a1V = m.G1
	a1W = *(*int32)(unsafe.Add(a, uint32(a1V)+uint32(_consts[78])))
	k3 = Fn5681(m, a1W)
	a = m.M
	if k3 == 0 {
		aH = 479
		goto p
	}
	Dg = 0
	tb = m.G1
	a1X = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[350])))
	a1Y = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[253])))
	a1Z = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[1])))
	a10 = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[405])))
	k4 = Fn5688(m, tb+849568, Dg, a1X, Dg, a1Y, a1Z, a10)
	a = m.M
	if k4 == 0 {
		aI = k3
		aJ = 479
		aK = Dg
		goto o
	}
	a11 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k4)
	a = m.M
	a12 = m.Env.PyDict_SetItem(m, q, k3, k4)
	a = m.M
	if !(0 <= a12) {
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
	afV = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < afV {
		goto lU
	}
	afW = afV + -1
	*(*int32)(unsafe.Add(a, uint32(k3))) = afW
	if afW != 0 {
		goto lU
	}
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
lU:
	afX = *(*int32)(unsafe.Add(a, uint32(k4)))
	if 1073741823 < afX {
		goto lV
	}
	afY = afX + -1
	*(*int32)(unsafe.Add(a, uint32(k4))) = afY
	if afY != 0 {
		goto lV
	}
	m.Env.X_Py_Dealloc(m, k4)
	a = m.M
lV:
	a13 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a14 = m.G16
	a15 = m.G1
	afZ = *(*int32)(unsafe.Add(a, uint32(a15)+uint32(_consts[317])))
	if a13 != a14 {
		goto uI
	}
	a16 = m.Env.PyDict_SetItem(m, c, afZ, q)
	a = m.M
	af0 = a16
uJ:
	if 0 <= af0 {
		goto uK
	}
	aH = 424
	goto p
uI:
	a17 = m.Env.PyObject_SetItem(m, c, afZ, q)
	a = m.M
	af0 = a17
	goto uJ
uK:
	af1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af1 {
		goto lW
	}
	af2 = af1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af2
	if af2 != 0 {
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
	af3 = 0
	a18 = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[350])))
	a19 = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[253])))
	a2a = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[1])))
	a2b = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[406])))
	k5 = Fn5688(m, tc+849584, af3, a18, af3, a19, a2a, a2b)
	a = m.M
	if k5 == 0 {
		au = 483
		goto j
	}
	a2c = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k5)
	a = m.M
	a2d = m.G13
	a2e = m.Env.PyDict_SetItem(m, x, a2d, k5)
	a = m.M
	if !(0 <= a2e) {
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
	af4 = *(*int32)(unsafe.Add(a, uint32(k5)))
	if 1073741823 < af4 {
		goto lX
	}
	af5 = af4 + -1
	*(*int32)(unsafe.Add(a, uint32(k5))) = af5
	if af5 != 0 {
		goto lX
	}
	m.Env.X_Py_Dealloc(m, k5)
	a = m.M
lX:
	td = m.G1
	af6 = 0
	a2f = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[350])))
	a2g = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[253])))
	a2h = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[1])))
	a2i = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[407])))
	k6 = Fn5688(m, td+849600, af6, a2f, af6, a2g, a2h, a2i)
	a = m.M
	if k6 == 0 {
		au = 484
		goto j
	}
	a2j = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k6)
	a = m.M
	a2k = m.G14
	a2l = m.Env.PyDict_SetItem(m, x, a2k, k6)
	a = m.M
	if !(0 <= a2l) {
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
	af7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < af7 {
		goto lY
	}
	af8 = af7 + -1
	*(*int32)(unsafe.Add(a, uint32(k6))) = af8
	if af8 != 0 {
		goto lY
	}
	m.Env.X_Py_Dealloc(m, k6)
	a = m.M
lY:
	te = m.G1
	af9 = 0
	a2m = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[350])))
	a2n = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[253])))
	a2o = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[1])))
	a2p = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[408])))
	k7 = Fn5688(m, te+849616, af9, a2m, af9, a2n, a2o, a2p)
	a = m.M
	if k7 == 0 {
		au = 485
		goto j
	}
	a2q = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k7)
	a = m.M
	a2r = m.G16
	a2s = m.Env.PyDict_SetItem(m, x, a2r, k7)
	a = m.M
	if !(0 <= a2s) {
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
	aga = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < aga {
		goto lZ
	}
	agb = aga + -1
	*(*int32)(unsafe.Add(a, uint32(k7))) = agb
	if agb != 0 {
		goto lZ
	}
	m.Env.X_Py_Dealloc(m, k7)
	a = m.M
lZ:
	tf = m.G1
	agc = 0
	a2t = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[350])))
	a2u = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[253])))
	a2v = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[1])))
	a2w = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[409])))
	k8 = Fn5688(m, tf+849632, agc, a2t, agc, a2u, a2v, a2w)
	a = m.M
	if k8 == 0 {
		au = 486
		goto j
	}
	a2x = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k8)
	a = m.M
	a2y = m.G55
	a2z = m.Env.PyDict_SetItem(m, x, a2y, k8)
	a = m.M
	if !(0 <= a2z) {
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
	agd = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < agd {
		goto l0
	}
	age = agd + -1
	*(*int32)(unsafe.Add(a, uint32(k8))) = age
	if age != 0 {
		goto l0
	}
	m.Env.X_Py_Dealloc(m, k8)
	a = m.M
l0:
	tg = m.G1
	agf = 0
	a2A = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[350])))
	a2B = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[253])))
	a2C = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[1])))
	a2D = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[410])))
	k9 = Fn5688(m, tg+849648, agf, a2A, agf, a2B, a2C, a2D)
	a = m.M
	if k9 == 0 {
		au = 487
		goto j
	}
	a2E = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k9)
	a = m.M
	a2F = m.G48
	a2G = m.Env.PyDict_SetItem(m, x, a2F, k9)
	a = m.M
	if !(0 <= a2G) {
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
	agg = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < agg {
		goto l1
	}
	agh = agg + -1
	*(*int32)(unsafe.Add(a, uint32(k9))) = agh
	if agh != 0 {
		goto l1
	}
	m.Env.X_Py_Dealloc(m, k9)
	a = m.M
l1:
	th = m.G1
	agi = 0
	a2H = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[350])))
	a2I = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[253])))
	a2J = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[1])))
	a2K = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[411])))
	la = Fn5688(m, th+849664, agi, a2H, agi, a2I, a2J, a2K)
	a = m.M
	if la == 0 {
		au = 488
		goto j
	}
	a2L = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, la)
	a = m.M
	a2M = m.G8
	a2N = m.Env.PyDict_SetItem(m, x, a2M, la)
	a = m.M
	if !(0 <= a2N) {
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
	agj = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < agj {
		goto l2
	}
	agk = agj + -1
	*(*int32)(unsafe.Add(a, uint32(la))) = agk
	if agk != 0 {
		goto l2
	}
	m.Env.X_Py_Dealloc(m, la)
	a = m.M
l2:
	a2O = m.G1
	a2P = *(*int32)(unsafe.Add(a, uint32(a2O)+uint32(_consts[22])))
	it = Fn5681(m, a2P)
	a = m.M
	if it == 0 {
		au = 489
		goto j
	}
	a2Q = m.G1
	agl = *(*int32)(unsafe.Add(a, uint32(a2Q)+uint32(_consts[356])))
	a2R = *(*int32)(unsafe.Add(a, uint32(it)+4))
	agm = *(*int32)(unsafe.Add(a, uint32(a2R)+72))
	if agm == 0 {
		goto uL
	}
	a2S = m.T0[agm].(func(*base.Module, int32, int32) int32)(m, it, agl)
	a = m.M
	d7 = a2S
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
	a2T = m.Env.PyObject_GetAttr(m, it, agl)
	a = m.M
	d7 = a2T
	goto uM
uN:
	agn = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < agn {
		goto l3
	}
	ago = agn + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = ago
	if ago != 0 {
		goto l3
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
l3:
	a2U = m.G1
	agp = *(*int32)(unsafe.Add(a, uint32(a2U)+uint32(_consts[362])))
	a2V = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	agq = *(*int32)(unsafe.Add(a, uint32(a2V)+72))
	if agq == 0 {
		goto uO
	}
	a2W = m.T0[agq].(func(*base.Module, int32, int32) int32)(m, d7, agp)
	a = m.M
	iu = a2W
uP:
	if iu != 0 {
		goto uQ
	}
	mJ = d7
	mK = 489
	mL = 0
	goto I
uO:
	a2X = m.Env.PyObject_GetAttr(m, d7, agp)
	a = m.M
	iu = a2X
	goto uP
uQ:
	agr = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < agr {
		goto l4
	}
	ags = agr + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = ags
	if ags != 0 {
		goto l4
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
l4:
	ti = m.G1
	agt = 0
	a2Y = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[350])))
	a2Z = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[253])))
	a20 = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[1])))
	a21 = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[412])))
	lb = Fn5688(m, ti+849680, agt, a2Y, agt, a2Z, a20, a21)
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
	a22 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lb)
	a = m.M
	a23 = m.Env.PyDict_SetItem(m, x, iu, lb)
	a = m.M
	if !(0 <= a23) {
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
	agu = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < agu {
		goto l5
	}
	agv = agu + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = agv
	if agv != 0 {
		goto l5
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
l5:
	agw = *(*int32)(unsafe.Add(a, uint32(lb)))
	if 1073741823 < agw {
		goto l6
	}
	agx = agw + -1
	*(*int32)(unsafe.Add(a, uint32(lb))) = agx
	if agx != 0 {
		goto l6
	}
	m.Env.X_Py_Dealloc(m, lb)
	a = m.M
l6:
	a24 = m.G1
	a25 = *(*int32)(unsafe.Add(a, uint32(a24)+uint32(_consts[22])))
	iv = Fn5681(m, a25)
	a = m.M
	if iv == 0 {
		au = 490
		goto j
	}
	a26 = m.G1
	agy = *(*int32)(unsafe.Add(a, uint32(a26)+uint32(_consts[356])))
	a27 = *(*int32)(unsafe.Add(a, uint32(iv)+4))
	agz = *(*int32)(unsafe.Add(a, uint32(a27)+72))
	if agz == 0 {
		goto uR
	}
	a28 = m.T0[agz].(func(*base.Module, int32, int32) int32)(m, iv, agy)
	a = m.M
	d8 = a28
uS:
	if d8 != 0 {
		goto uT
	}
	agG = iv
	agH = 0
uU:
	mJ = agG
	mK = 490
	mL = agH
	goto I
uR:
	a29 = m.Env.PyObject_GetAttr(m, iv, agy)
	a = m.M
	d8 = a29
	goto uS
uV:
	a3i = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lc)
	a = m.M
	a3j = m.Env.PyDict_SetItem(m, x, iw, lc)
	a = m.M
	if 0 <= a3j {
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
	agA = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < agA {
		goto l7
	}
	agB = agA + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = agB
	if agB != 0 {
		goto l7
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
l7:
	a3a = m.G1
	agC = *(*int32)(unsafe.Add(a, uint32(a3a)+uint32(_consts[357])))
	a3b = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	agD = *(*int32)(unsafe.Add(a, uint32(a3b)+72))
	if agD == 0 {
		goto uX
	}
	a3c = m.T0[agD].(func(*base.Module, int32, int32) int32)(m, d8, agC)
	a = m.M
	iw = a3c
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
	a3d = m.Env.PyObject_GetAttr(m, d8, agC)
	a = m.M
	iw = a3d
	goto uY
uZ:
	agE = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < agE {
		goto l8
	}
	agF = agE + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = agF
	if agF != 0 {
		goto l8
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
l8:
	Ds = 0
	tj = m.G1
	a3e = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[350])))
	a3f = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[253])))
	a3g = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[1])))
	a3h = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[413])))
	lc = Fn5688(m, tj+849696, Ds, a3e, Ds, a3f, a3g, a3h)
	a = m.M
	if lc != 0 {
		goto uV
	}
	agG = iw
	agH = Ds
	goto uU
uW:
	agI = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < agI {
		goto l9
	}
	agJ = agI + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = agJ
	if agJ != 0 {
		goto l9
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
l9:
	agK = *(*int32)(unsafe.Add(a, uint32(lc)))
	if 1073741823 < agK {
		goto ma
	}
	agL = agK + -1
	*(*int32)(unsafe.Add(a, uint32(lc))) = agL
	if agL != 0 {
		goto ma
	}
	m.Env.X_Py_Dealloc(m, lc)
	a = m.M
ma:
	a3k = m.G1
	a3l = *(*int32)(unsafe.Add(a, uint32(a3k)+uint32(_consts[22])))
	ix = Fn5681(m, a3l)
	a = m.M
	if ix == 0 {
		au = 491
		goto j
	}
	a3m = m.G1
	agM = *(*int32)(unsafe.Add(a, uint32(a3m)+uint32(_consts[356])))
	a3n = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	agN = *(*int32)(unsafe.Add(a, uint32(a3n)+72))
	if agN == 0 {
		goto u0
	}
	a3o = m.T0[agN].(func(*base.Module, int32, int32) int32)(m, ix, agM)
	a = m.M
	d9 = a3o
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
	a3p = m.Env.PyObject_GetAttr(m, ix, agM)
	a = m.M
	d9 = a3p
	goto u1
u2:
	agO = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < agO {
		goto mb
	}
	agP = agO + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = agP
	if agP != 0 {
		goto mb
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
mb:
	a3q = m.G1
	agQ = *(*int32)(unsafe.Add(a, uint32(a3q)+uint32(_consts[360])))
	a3r = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	agR = *(*int32)(unsafe.Add(a, uint32(a3r)+72))
	if agR == 0 {
		goto u3
	}
	a3s = m.T0[agR].(func(*base.Module, int32, int32) int32)(m, d9, agQ)
	a = m.M
	iy = a3s
u4:
	if iy != 0 {
		goto u5
	}
	mJ = d9
	mK = 491
	mL = 0
	goto I
u3:
	a3t = m.Env.PyObject_GetAttr(m, d9, agQ)
	a = m.M
	iy = a3t
	goto u4
u5:
	agS = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < agS {
		goto mc
	}
	agT = agS + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = agT
	if agT != 0 {
		goto mc
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
mc:
	tk = m.G1
	agU = 0
	a3u = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[350])))
	a3v = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[253])))
	a3w = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[1])))
	a3x = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[414])))
	ld = Fn5688(m, tk+849712, agU, a3u, agU, a3v, a3w, a3x)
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
	a3y = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ld)
	a = m.M
	a3z = m.Env.PyDict_SetItem(m, x, iy, ld)
	a = m.M
	if !(0 <= a3z) {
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
	agV = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < agV {
		goto md
	}
	agW = agV + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = agW
	if agW != 0 {
		goto md
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
md:
	agX = *(*int32)(unsafe.Add(a, uint32(ld)))
	if 1073741823 < agX {
		goto me
	}
	agY = agX + -1
	*(*int32)(unsafe.Add(a, uint32(ld))) = agY
	if agY != 0 {
		goto me
	}
	m.Env.X_Py_Dealloc(m, ld)
	a = m.M
me:
	a3A = m.G1
	a3B = *(*int32)(unsafe.Add(a, uint32(a3A)+uint32(_consts[22])))
	iz = Fn5681(m, a3B)
	a = m.M
	if iz == 0 {
		au = 492
		goto j
	}
	a3C = m.G1
	agZ = *(*int32)(unsafe.Add(a, uint32(a3C)+uint32(_consts[366])))
	a3D = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	ag0 = *(*int32)(unsafe.Add(a, uint32(a3D)+72))
	if ag0 == 0 {
		goto u6
	}
	a3E = m.T0[ag0].(func(*base.Module, int32, int32) int32)(m, iz, agZ)
	a = m.M
	iA = a3E
u7:
	if iA != 0 {
		goto u8
	}
	mJ = iz
	mK = 492
	mL = 0
	goto I
u6:
	a3F = m.Env.PyObject_GetAttr(m, iz, agZ)
	a = m.M
	iA = a3F
	goto u7
u8:
	ag1 = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < ag1 {
		goto mf
	}
	ag2 = ag1 + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = ag2
	if ag2 != 0 {
		goto mf
	}
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
mf:
	tl = m.G1
	ag3 = 0
	a3G = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[350])))
	a3H = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[253])))
	a3I = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[1])))
	a3J = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[415])))
	le = Fn5688(m, tl+849728, ag3, a3G, ag3, a3H, a3I, a3J)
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
	a3K = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, le)
	a = m.M
	a3L = m.Env.PyDict_SetItem(m, x, iA, le)
	a = m.M
	if !(0 <= a3L) {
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
	ag4 = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < ag4 {
		goto mg
	}
	ag5 = ag4 + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = ag5
	if ag5 != 0 {
		goto mg
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
mg:
	ag6 = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < ag6 {
		goto mh
	}
	ag7 = ag6 + -1
	*(*int32)(unsafe.Add(a, uint32(le))) = ag7
	if ag7 != 0 {
		goto mh
	}
	m.Env.X_Py_Dealloc(m, le)
	a = m.M
mh:
	a3M = m.G1
	a3N = *(*int32)(unsafe.Add(a, uint32(a3M)+uint32(_consts[22])))
	iB = Fn5681(m, a3N)
	a = m.M
	if iB == 0 {
		au = 493
		goto j
	}
	a3O = m.G1
	ag8 = *(*int32)(unsafe.Add(a, uint32(a3O)+uint32(_consts[356])))
	a3P = *(*int32)(unsafe.Add(a, uint32(iB)+4))
	ag9 = *(*int32)(unsafe.Add(a, uint32(a3P)+72))
	if ag9 == 0 {
		goto u9
	}
	a3Q = m.T0[ag9].(func(*base.Module, int32, int32) int32)(m, iB, ag8)
	a = m.M
	ea = a3Q
va:
	if ea != 0 {
		goto vb
	}
	mJ = iB
	mK = 493
	mL = 0
	goto I
u9:
	a3R = m.Env.PyObject_GetAttr(m, iB, ag8)
	a = m.M
	ea = a3R
	goto va
vb:
	aha = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < aha {
		goto mi
	}
	ahb = aha + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = ahb
	if ahb != 0 {
		goto mi
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
mi:
	a3S = m.G1
	ahc = *(*int32)(unsafe.Add(a, uint32(a3S)+uint32(_consts[35])))
	a3T = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	ahd = *(*int32)(unsafe.Add(a, uint32(a3T)+72))
	if ahd == 0 {
		goto vc
	}
	a3U = m.T0[ahd].(func(*base.Module, int32, int32) int32)(m, ea, ahc)
	a = m.M
	iC = a3U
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
	a3V = m.Env.PyObject_GetAttr(m, ea, ahc)
	a = m.M
	iC = a3V
	goto vd
ve:
	ahe = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < ahe {
		goto mj
	}
	ahf = ahe + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = ahf
	if ahf != 0 {
		goto mj
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
mj:
	DA = 0
	tm = m.G1
	a3W = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[350])))
	a3X = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[253])))
	a3Y = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[1])))
	a3Z = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[416])))
	lf = Fn5688(m, tm+849744, DA, a3W, DA, a3X, a3Y, a3Z)
	a = m.M
	if lf == 0 {
		mJ = iC
		mK = 493
		mL = DA
		goto I
	}
	a30 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lf)
	a = m.M
	a31 = m.Env.PyDict_SetItem(m, x, iC, lf)
	a = m.M
	if !(0 <= a31) {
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
	ahg = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < ahg {
		goto mk
	}
	ahh = ahg + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = ahh
	if ahh != 0 {
		goto mk
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
mk:
	ahi = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < ahi {
		goto ml
	}
	ahj = ahi + -1
	*(*int32)(unsafe.Add(a, uint32(lf))) = ahj
	if ahj != 0 {
		goto ml
	}
	m.Env.X_Py_Dealloc(m, lf)
	a = m.M
ml:
	a32 = m.G1
	a33 = *(*int32)(unsafe.Add(a, uint32(a32)+uint32(_consts[22])))
	iD = Fn5681(m, a33)
	a = m.M
	if iD == 0 {
		au = 496
		goto j
	}
	a34 = m.G1
	ahk = *(*int32)(unsafe.Add(a, uint32(a34)+uint32(_consts[356])))
	a35 = *(*int32)(unsafe.Add(a, uint32(iD)+4))
	ahl = *(*int32)(unsafe.Add(a, uint32(a35)+72))
	if ahl == 0 {
		goto vf
	}
	a36 = m.T0[ahl].(func(*base.Module, int32, int32) int32)(m, iD, ahk)
	a = m.M
	eb = a36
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
	a37 = m.Env.PyObject_GetAttr(m, iD, ahk)
	a = m.M
	eb = a37
	goto vg
vh:
	ahm = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < ahm {
		goto mm
	}
	ahn = ahm + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = ahn
	if ahn != 0 {
		goto mm
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
mm:
	a38 = m.G1
	aho = *(*int32)(unsafe.Add(a, uint32(a38)+uint32(_consts[371])))
	a39 = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	ahp = *(*int32)(unsafe.Add(a, uint32(a39)+72))
	if ahp == 0 {
		goto vi
	}
	a4a = m.T0[ahp].(func(*base.Module, int32, int32) int32)(m, eb, aho)
	a = m.M
	iE = a4a
vj:
	if iE != 0 {
		goto vk
	}
	mJ = eb
	mK = 496
	mL = 0
	goto I
vi:
	a4b = m.Env.PyObject_GetAttr(m, eb, aho)
	a = m.M
	iE = a4b
	goto vj
vk:
	ahq = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < ahq {
		goto mn
	}
	ahr = ahq + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = ahr
	if ahr != 0 {
		goto mn
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
mn:
	tn = m.G1
	ahs = 0
	a4c = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[350])))
	a4d = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[253])))
	a4e = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[1])))
	a4f = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[417])))
	lg = Fn5688(m, tn+849760, ahs, a4c, ahs, a4d, a4e, a4f)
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
	a4g = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lg)
	a = m.M
	a4h = m.Env.PyDict_SetItem(m, x, iE, lg)
	a = m.M
	if !(0 <= a4h) {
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
	aht = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < aht {
		goto mo
	}
	ahu = aht + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = ahu
	if ahu != 0 {
		goto mo
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
mo:
	ahv = *(*int32)(unsafe.Add(a, uint32(lg)))
	if 1073741823 < ahv {
		goto mp
	}
	ahw = ahv + -1
	*(*int32)(unsafe.Add(a, uint32(lg))) = ahw
	if ahw != 0 {
		goto mp
	}
	m.Env.X_Py_Dealloc(m, lg)
	a = m.M
mp:
	a4i = m.G1
	a4j = *(*int32)(unsafe.Add(a, uint32(a4i)+uint32(_consts[22])))
	iF = Fn5681(m, a4j)
	a = m.M
	if iF == 0 {
		au = 499
		goto j
	}
	a4k = m.G1
	ahx = *(*int32)(unsafe.Add(a, uint32(a4k)+uint32(_consts[373])))
	a4l = *(*int32)(unsafe.Add(a, uint32(iF)+4))
	ahy = *(*int32)(unsafe.Add(a, uint32(a4l)+72))
	if ahy == 0 {
		goto vl
	}
	a4m = m.T0[ahy].(func(*base.Module, int32, int32) int32)(m, iF, ahx)
	a = m.M
	iG = a4m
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
	axu = Gj
	axv = Gk
	axw = Go
	axx = Go
	axy = d
	axz = c
	axA = Gl
	axB = Gm
	axC = Go
	axD = Gn
	goto rd
vl:
	a4n = m.Env.PyObject_GetAttr(m, iF, ahx)
	a = m.M
	iG = a4n
	goto vm
vn:
	ahz = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < ahz {
		goto mr
	}
	ahA = ahz + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = ahA
	if ahA != 0 {
		goto mr
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
mr:
	to = m.G1
	ahB = 0
	a4o = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[350])))
	a4p = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[253])))
	a4q = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[1])))
	a4r = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[418])))
	lh = Fn5688(m, to+849776, ahB, a4o, ahB, a4p, a4q, a4r)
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
	a4s = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lh)
	a = m.M
	a4t = m.Env.PyDict_SetItem(m, x, iG, lh)
	a = m.M
	if !(0 <= a4t) {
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
	ahC = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < ahC {
		goto ms
	}
	ahD = ahC + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = ahD
	if ahD != 0 {
		goto ms
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
ms:
	ahE = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < ahE {
		goto mt
	}
	ahF = ahE + -1
	*(*int32)(unsafe.Add(a, uint32(lh))) = ahF
	if ahF != 0 {
		goto mt
	}
	m.Env.X_Py_Dealloc(m, lh)
	a = m.M
mt:
	a4u = m.G1
	a4v = *(*int32)(unsafe.Add(a, uint32(a4u)+uint32(_consts[22])))
	iH = Fn5681(m, a4v)
	a = m.M
	if iH == 0 {
		au = 500
		goto j
	}
	a4w = m.G1
	ahG = *(*int32)(unsafe.Add(a, uint32(a4w)+uint32(_consts[375])))
	a4x = *(*int32)(unsafe.Add(a, uint32(iH)+4))
	ahH = *(*int32)(unsafe.Add(a, uint32(a4x)+72))
	if ahH == 0 {
		goto vo
	}
	a4y = m.T0[ahH].(func(*base.Module, int32, int32) int32)(m, iH, ahG)
	a = m.M
	iI = a4y
vp:
	if iI != 0 {
		goto vq
	}
	bn = iH
	bo = 500
	bp = 0
	goto w
vo:
	a4z = m.Env.PyObject_GetAttr(m, iH, ahG)
	a = m.M
	iI = a4z
	goto vp
vq:
	ahI = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < ahI {
		goto mu
	}
	ahJ = ahI + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = ahJ
	if ahJ != 0 {
		goto mu
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
mu:
	tp = m.G1
	ahK = 0
	a4A = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[350])))
	a4B = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[253])))
	a4C = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[1])))
	a4D = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[419])))
	li = Fn5688(m, tp+849792, ahK, a4A, ahK, a4B, a4C, a4D)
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
	a4E = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, li)
	a = m.M
	a4F = m.Env.PyDict_SetItem(m, x, iI, li)
	a = m.M
	if !(0 <= a4F) {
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
	ahL = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < ahL {
		goto mv
	}
	ahM = ahL + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = ahM
	if ahM != 0 {
		goto mv
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
mv:
	ahN = *(*int32)(unsafe.Add(a, uint32(li)))
	if 1073741823 < ahN {
		goto mw
	}
	ahO = ahN + -1
	*(*int32)(unsafe.Add(a, uint32(li))) = ahO
	if ahO != 0 {
		goto mw
	}
	m.Env.X_Py_Dealloc(m, li)
	a = m.M
mw:
	a4G = m.G1
	a4H = *(*int32)(unsafe.Add(a, uint32(a4G)+uint32(_consts[22])))
	iJ = Fn5681(m, a4H)
	a = m.M
	if iJ == 0 {
		au = 503
		goto j
	}
	a4I = m.G1
	ahP = *(*int32)(unsafe.Add(a, uint32(a4I)+uint32(_consts[377])))
	a4J = *(*int32)(unsafe.Add(a, uint32(iJ)+4))
	ahQ = *(*int32)(unsafe.Add(a, uint32(a4J)+72))
	if ahQ == 0 {
		goto vr
	}
	a4K = m.T0[ahQ].(func(*base.Module, int32, int32) int32)(m, iJ, ahP)
	a = m.M
	iK = a4K
vs:
	if iK != 0 {
		goto vt
	}
	bn = iJ
	bo = 503
	bp = 0
	goto w
vr:
	a4L = m.Env.PyObject_GetAttr(m, iJ, ahP)
	a = m.M
	iK = a4L
	goto vs
vt:
	ahR = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < ahR {
		goto mx
	}
	ahS = ahR + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = ahS
	if ahS != 0 {
		goto mx
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
mx:
	tq = m.G1
	ahT = 0
	a4M = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[350])))
	a4N = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[253])))
	a4O = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[1])))
	a4P = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[420])))
	lj = Fn5688(m, tq+849808, ahT, a4M, ahT, a4N, a4O, a4P)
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
	a4Q = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lj)
	a = m.M
	a4R = m.Env.PyDict_SetItem(m, x, iK, lj)
	a = m.M
	if !(0 <= a4R) {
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
	ahU = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < ahU {
		goto my
	}
	ahV = ahU + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = ahV
	if ahV != 0 {
		goto my
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
my:
	ahW = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < ahW {
		goto mz
	}
	ahX = ahW + -1
	*(*int32)(unsafe.Add(a, uint32(lj))) = ahX
	if ahX != 0 {
		goto mz
	}
	m.Env.X_Py_Dealloc(m, lj)
	a = m.M
mz:
	a4S = m.G1
	a4T = *(*int32)(unsafe.Add(a, uint32(a4S)+uint32(_consts[26])))
	iL = Fn5681(m, a4T)
	a = m.M
	if iL == 0 {
		au = 504
		goto j
	}
	a4U = m.G1
	ahY = *(*int32)(unsafe.Add(a, uint32(a4U)+uint32(_consts[390])))
	a4V = *(*int32)(unsafe.Add(a, uint32(iL)+4))
	ahZ = *(*int32)(unsafe.Add(a, uint32(a4V)+72))
	if ahZ == 0 {
		goto vu
	}
	a4W = m.T0[ahZ].(func(*base.Module, int32, int32) int32)(m, iL, ahY)
	a = m.M
	iM = a4W
vv:
	if iM != 0 {
		goto vw
	}
	bn = iL
	bo = 504
	bp = 0
	goto w
vu:
	a4X = m.Env.PyObject_GetAttr(m, iL, ahY)
	a = m.M
	iM = a4X
	goto vv
vw:
	ah0 = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < ah0 {
		goto mA
	}
	ah1 = ah0 + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = ah1
	if ah1 != 0 {
		goto mA
	}
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
mA:
	tr = m.G1
	ah2 = 0
	a4Y = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[350])))
	a4Z = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[253])))
	a40 = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[1])))
	a41 = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[421])))
	lk = Fn5688(m, tr+849824, ah2, a4Y, ah2, a4Z, a40, a41)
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
	a42 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lk)
	a = m.M
	a43 = m.Env.PyDict_SetItem(m, x, iM, lk)
	a = m.M
	if !(0 <= a43) {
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
	ah3 = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < ah3 {
		goto mB
	}
	ah4 = ah3 + -1
	*(*int32)(unsafe.Add(a, uint32(iM))) = ah4
	if ah4 != 0 {
		goto mB
	}
	m.Env.X_Py_Dealloc(m, iM)
	a = m.M
mB:
	ah5 = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < ah5 {
		goto mC
	}
	ah6 = ah5 + -1
	*(*int32)(unsafe.Add(a, uint32(lk))) = ah6
	if ah6 != 0 {
		goto mC
	}
	m.Env.X_Py_Dealloc(m, lk)
	a = m.M
mC:
	a44 = m.G1
	a45 = *(*int32)(unsafe.Add(a, uint32(a44)+uint32(_consts[27])))
	iN = Fn5681(m, a45)
	a = m.M
	if iN == 0 {
		au = 505
		goto j
	}
	a46 = m.G1
	ah7 = *(*int32)(unsafe.Add(a, uint32(a46)+uint32(_consts[392])))
	a47 = *(*int32)(unsafe.Add(a, uint32(iN)+4))
	ah8 = *(*int32)(unsafe.Add(a, uint32(a47)+72))
	if ah8 == 0 {
		goto vx
	}
	a48 = m.T0[ah8].(func(*base.Module, int32, int32) int32)(m, iN, ah7)
	a = m.M
	iO = a48
vy:
	if iO != 0 {
		goto vz
	}
	bn = iN
	bo = 505
	bp = 0
	goto w
vx:
	a49 = m.Env.PyObject_GetAttr(m, iN, ah7)
	a = m.M
	iO = a49
	goto vy
vz:
	ah9 = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < ah9 {
		goto mD
	}
	aia = ah9 + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = aia
	if aia != 0 {
		goto mD
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
mD:
	ts = m.G1
	aib = 0
	a5a = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[350])))
	a5b = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[253])))
	a5c = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[1])))
	a5d = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[422])))
	ll = Fn5688(m, ts+849840, aib, a5a, aib, a5b, a5c, a5d)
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
	a5e = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ll)
	a = m.M
	a5f = m.Env.PyDict_SetItem(m, x, iO, ll)
	a = m.M
	if !(0 <= a5f) {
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
	aic = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < aic {
		goto mE
	}
	aid = aic + -1
	*(*int32)(unsafe.Add(a, uint32(iO))) = aid
	if aid != 0 {
		goto mE
	}
	m.Env.X_Py_Dealloc(m, iO)
	a = m.M
mE:
	aie = *(*int32)(unsafe.Add(a, uint32(ll)))
	if 1073741823 < aie {
		goto mF
	}
	aif = aie + -1
	*(*int32)(unsafe.Add(a, uint32(ll))) = aif
	if aif != 0 {
		goto mF
	}
	m.Env.X_Py_Dealloc(m, ll)
	a = m.M
mF:
	a5g = m.G1
	a5h = *(*int32)(unsafe.Add(a, uint32(a5g)+uint32(_consts[27])))
	iP = Fn5681(m, a5h)
	a = m.M
	if iP == 0 {
		au = 506
		goto j
	}
	a5i = m.G1
	aig = *(*int32)(unsafe.Add(a, uint32(a5i)+uint32(_consts[394])))
	a5j = *(*int32)(unsafe.Add(a, uint32(iP)+4))
	aih = *(*int32)(unsafe.Add(a, uint32(a5j)+72))
	if aih == 0 {
		goto vA
	}
	a5k = m.T0[aih].(func(*base.Module, int32, int32) int32)(m, iP, aig)
	a = m.M
	iQ = a5k
vB:
	if iQ != 0 {
		goto vC
	}
	bn = iP
	bo = 506
	bp = 0
	goto w
vA:
	a5l = m.Env.PyObject_GetAttr(m, iP, aig)
	a = m.M
	iQ = a5l
	goto vB
vC:
	aii = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < aii {
		goto mG
	}
	aij = aii + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = aij
	if aij != 0 {
		goto mG
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
mG:
	tt = m.G1
	aik = 0
	a5m = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[350])))
	a5n = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[253])))
	a5o = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[1])))
	a5p = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[423])))
	lm = Fn5688(m, tt+849856, aik, a5m, aik, a5n, a5o, a5p)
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
	a5q = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lm)
	a = m.M
	a5r = m.Env.PyDict_SetItem(m, x, iQ, lm)
	a = m.M
	if !(0 <= a5r) {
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
	ail = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < ail {
		goto mH
	}
	aim = ail + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = aim
	if aim != 0 {
		goto mH
	}
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
mH:
	ain = *(*int32)(unsafe.Add(a, uint32(lm)))
	if 1073741823 < ain {
		goto mI
	}
	aio = ain + -1
	*(*int32)(unsafe.Add(a, uint32(lm))) = aio
	if aio != 0 {
		goto mI
	}
	m.Env.X_Py_Dealloc(m, lm)
	a = m.M
mI:
	a5s = m.G1
	a5t = *(*int32)(unsafe.Add(a, uint32(a5s)+uint32(_consts[27])))
	iR = Fn5681(m, a5t)
	a = m.M
	if iR == 0 {
		au = 507
		goto j
	}
	a5u = m.G1
	aip = *(*int32)(unsafe.Add(a, uint32(a5u)+uint32(_consts[396])))
	a5v = *(*int32)(unsafe.Add(a, uint32(iR)+4))
	aiq = *(*int32)(unsafe.Add(a, uint32(a5v)+72))
	if aiq == 0 {
		goto vD
	}
	a5w = m.T0[aiq].(func(*base.Module, int32, int32) int32)(m, iR, aip)
	a = m.M
	iS = a5w
vE:
	if iS != 0 {
		goto vF
	}
	bn = iR
	bo = 507
	bp = 0
	goto w
vD:
	a5x = m.Env.PyObject_GetAttr(m, iR, aip)
	a = m.M
	iS = a5x
	goto vE
vF:
	air = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < air {
		goto mJ
	}
	ais = air + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = ais
	if ais != 0 {
		goto mJ
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
mJ:
	tu = m.G1
	ait = 0
	a5y = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[350])))
	a5z = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[253])))
	a5A = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[1])))
	a5B = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[424])))
	ln = Fn5688(m, tu+849872, ait, a5y, ait, a5z, a5A, a5B)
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
	a5C = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ln)
	a = m.M
	a5D = m.Env.PyDict_SetItem(m, x, iS, ln)
	a = m.M
	if !(0 <= a5D) {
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
	aiu = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < aiu {
		goto mK
	}
	aiv = aiu + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = aiv
	if aiv != 0 {
		goto mK
	}
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
mK:
	aiw = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < aiw {
		goto mL
	}
	aix = aiw + -1
	*(*int32)(unsafe.Add(a, uint32(ln))) = aix
	if aix != 0 {
		goto mL
	}
	m.Env.X_Py_Dealloc(m, ln)
	a = m.M
mL:
	a5E = m.G1
	a5F = *(*int32)(unsafe.Add(a, uint32(a5E)+uint32(_consts[27])))
	iT = Fn5681(m, a5F)
	a = m.M
	if iT == 0 {
		au = 508
		goto j
	}
	a5G = m.G1
	aiy = *(*int32)(unsafe.Add(a, uint32(a5G)+uint32(_consts[398])))
	a5H = *(*int32)(unsafe.Add(a, uint32(iT)+4))
	aiz = *(*int32)(unsafe.Add(a, uint32(a5H)+72))
	if aiz == 0 {
		goto vG
	}
	a5I = m.T0[aiz].(func(*base.Module, int32, int32) int32)(m, iT, aiy)
	a = m.M
	iU = a5I
vH:
	if iU != 0 {
		goto vI
	}
	bn = iT
	bo = 508
	bp = 0
	goto w
vG:
	a5J = m.Env.PyObject_GetAttr(m, iT, aiy)
	a = m.M
	iU = a5J
	goto vH
vI:
	aiA = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < aiA {
		goto mM
	}
	aiB = aiA + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = aiB
	if aiB != 0 {
		goto mM
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
mM:
	tv = m.G1
	aiC = 0
	a5K = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[350])))
	a5L = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[253])))
	a5M = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[1])))
	a5N = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[425])))
	lo = Fn5688(m, tv+849888, aiC, a5K, aiC, a5L, a5M, a5N)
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
	a5O = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lo)
	a = m.M
	a5P = m.Env.PyDict_SetItem(m, x, iU, lo)
	a = m.M
	if !(0 <= a5P) {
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
	aiD = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < aiD {
		goto mN
	}
	aiE = aiD + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = aiE
	if aiE != 0 {
		goto mN
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
mN:
	aiF = *(*int32)(unsafe.Add(a, uint32(lo)))
	if 1073741823 < aiF {
		goto mO
	}
	aiG = aiF + -1
	*(*int32)(unsafe.Add(a, uint32(lo))) = aiG
	if aiG != 0 {
		goto mO
	}
	m.Env.X_Py_Dealloc(m, lo)
	a = m.M
mO:
	a5Q = m.G1
	a5R = *(*int32)(unsafe.Add(a, uint32(a5Q)+uint32(_consts[27])))
	iV = Fn5681(m, a5R)
	a = m.M
	if iV == 0 {
		au = 509
		goto j
	}
	a5S = m.G1
	aiH = *(*int32)(unsafe.Add(a, uint32(a5S)+uint32(_consts[400])))
	a5T = *(*int32)(unsafe.Add(a, uint32(iV)+4))
	aiI = *(*int32)(unsafe.Add(a, uint32(a5T)+72))
	if aiI == 0 {
		goto vJ
	}
	a5U = m.T0[aiI].(func(*base.Module, int32, int32) int32)(m, iV, aiH)
	a = m.M
	iW = a5U
vK:
	if iW != 0 {
		goto vL
	}
	bn = iV
	bo = 509
	bp = 0
	goto w
vJ:
	a5V = m.Env.PyObject_GetAttr(m, iV, aiH)
	a = m.M
	iW = a5V
	goto vK
vL:
	aiJ = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < aiJ {
		goto mP
	}
	aiK = aiJ + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = aiK
	if aiK != 0 {
		goto mP
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
mP:
	tw = m.G1
	aiL = 0
	a5W = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[350])))
	a5X = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[253])))
	a5Y = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[1])))
	a5Z = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[426])))
	lp = Fn5688(m, tw+849904, aiL, a5W, aiL, a5X, a5Y, a5Z)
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
	a50 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lp)
	a = m.M
	a51 = m.Env.PyDict_SetItem(m, x, iW, lp)
	a = m.M
	if !(0 <= a51) {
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
	aiM = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < aiM {
		goto mQ
	}
	aiN = aiM + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = aiN
	if aiN != 0 {
		goto mQ
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
mQ:
	aiO = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < aiO {
		goto mR
	}
	aiP = aiO + -1
	*(*int32)(unsafe.Add(a, uint32(lp))) = aiP
	if aiP != 0 {
		goto mR
	}
	m.Env.X_Py_Dealloc(m, lp)
	a = m.M
mR:
	a52 = m.G1
	a53 = *(*int32)(unsafe.Add(a, uint32(a52)+uint32(_consts[27])))
	iX = Fn5681(m, a53)
	a = m.M
	if iX == 0 {
		au = 512
		goto j
	}
	a54 = m.G1
	aiQ = *(*int32)(unsafe.Add(a, uint32(a54)+uint32(_consts[402])))
	a55 = *(*int32)(unsafe.Add(a, uint32(iX)+4))
	aiR = *(*int32)(unsafe.Add(a, uint32(a55)+72))
	if aiR == 0 {
		goto vM
	}
	a56 = m.T0[aiR].(func(*base.Module, int32, int32) int32)(m, iX, aiQ)
	a = m.M
	iY = a56
vN:
	if iY != 0 {
		goto vO
	}
	bn = iX
	bo = 512
	bp = 0
	goto w
vM:
	a57 = m.Env.PyObject_GetAttr(m, iX, aiQ)
	a = m.M
	iY = a57
	goto vN
vO:
	aiS = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < aiS {
		goto mS
	}
	aiT = aiS + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = aiT
	if aiT != 0 {
		goto mS
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
mS:
	tx = m.G1
	aiU = 0
	a58 = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[350])))
	a59 = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[253])))
	a6a = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[1])))
	a6b = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[427])))
	lq = Fn5688(m, tx+849920, aiU, a58, aiU, a59, a6a, a6b)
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
	a6c = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lq)
	a = m.M
	a6d = m.Env.PyDict_SetItem(m, x, iY, lq)
	a = m.M
	if !(0 <= a6d) {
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
	aiV = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < aiV {
		goto mT
	}
	aiW = aiV + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = aiW
	if aiW != 0 {
		goto mT
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
mT:
	aiX = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < aiX {
		goto mU
	}
	aiY = aiX + -1
	*(*int32)(unsafe.Add(a, uint32(lq))) = aiY
	if aiY != 0 {
		goto mU
	}
	m.Env.X_Py_Dealloc(m, lq)
	a = m.M
mU:
	a6e = m.G1
	a6f = *(*int32)(unsafe.Add(a, uint32(a6e)+uint32(_consts[22])))
	iZ = Fn5681(m, a6f)
	a = m.M
	if iZ == 0 {
		au = 515
		goto j
	}
	a6g = m.G1
	aiZ = *(*int32)(unsafe.Add(a, uint32(a6g)+uint32(_consts[356])))
	a6h = *(*int32)(unsafe.Add(a, uint32(iZ)+4))
	ai0 = *(*int32)(unsafe.Add(a, uint32(a6h)+72))
	if ai0 == 0 {
		goto vP
	}
	a6i = m.T0[ai0].(func(*base.Module, int32, int32) int32)(m, iZ, aiZ)
	a = m.M
	ec = a6i
vQ:
	if ec != 0 {
		goto vR
	}
	ai7 = iZ
	ai8 = 0
vS:
	bn = ai7
	bo = 515
	bp = ai8
	goto w
vP:
	a6j = m.Env.PyObject_GetAttr(m, iZ, aiZ)
	a = m.M
	ec = a6j
	goto vQ
vT:
	a6s = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lr)
	a = m.M
	a6t = m.Env.PyDict_SetItem(m, x, i0, lr)
	a = m.M
	if 0 <= a6t {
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
	ai1 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < ai1 {
		goto mV
	}
	ai2 = ai1 + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = ai2
	if ai2 != 0 {
		goto mV
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
mV:
	a6k = m.G1
	ai3 = *(*int32)(unsafe.Add(a, uint32(a6k)+uint32(_consts[364])))
	a6l = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	ai4 = *(*int32)(unsafe.Add(a, uint32(a6l)+72))
	if ai4 == 0 {
		goto vV
	}
	a6m = m.T0[ai4].(func(*base.Module, int32, int32) int32)(m, ec, ai3)
	a = m.M
	i0 = a6m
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
	a6n = m.Env.PyObject_GetAttr(m, ec, ai3)
	a = m.M
	i0 = a6n
	goto vW
vX:
	ai5 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < ai5 {
		goto mW
	}
	ai6 = ai5 + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = ai6
	if ai6 != 0 {
		goto mW
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
mW:
	D0 = 0
	ty = m.G1
	a6o = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[350])))
	a6p = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[253])))
	a6q = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[1])))
	a6r = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[428])))
	lr = Fn5688(m, ty+849936, D0, a6o, D0, a6p, a6q, a6r)
	a = m.M
	if lr != 0 {
		goto vT
	}
	ai7 = i0
	ai8 = D0
	goto vS
vU:
	ai9 = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < ai9 {
		goto mX
	}
	aja = ai9 + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = aja
	if aja != 0 {
		goto mX
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
mX:
	ajb = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < ajb {
		goto mY
	}
	ajc = ajb + -1
	*(*int32)(unsafe.Add(a, uint32(lr))) = ajc
	if ajc != 0 {
		goto mY
	}
	m.Env.X_Py_Dealloc(m, lr)
	a = m.M
mY:
	a6u = m.G1
	a6v = *(*int32)(unsafe.Add(a, uint32(a6u)+uint32(_consts[22])))
	i1 = Fn5681(m, a6v)
	a = m.M
	if i1 == 0 {
		au = 516
		goto j
	}
	a6w = m.G1
	ajd = *(*int32)(unsafe.Add(a, uint32(a6w)+uint32(_consts[356])))
	a6x = *(*int32)(unsafe.Add(a, uint32(i1)+4))
	aje = *(*int32)(unsafe.Add(a, uint32(a6x)+72))
	if aje == 0 {
		goto vY
	}
	a6y = m.T0[aje].(func(*base.Module, int32, int32) int32)(m, i1, ajd)
	a = m.M
	ed = a6y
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
	a6z = m.Env.PyObject_GetAttr(m, i1, ajd)
	a = m.M
	ed = a6z
	goto vZ
v0:
	ajf = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < ajf {
		goto mZ
	}
	ajg = ajf + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = ajg
	if ajg != 0 {
		goto mZ
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
mZ:
	a6A = m.G1
	ajh = *(*int32)(unsafe.Add(a, uint32(a6A)+uint32(_consts[34])))
	a6B = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	aji = *(*int32)(unsafe.Add(a, uint32(a6B)+72))
	if aji == 0 {
		goto v1
	}
	a6C = m.T0[aji].(func(*base.Module, int32, int32) int32)(m, ed, ajh)
	a = m.M
	i2 = a6C
v2:
	if i2 != 0 {
		goto v3
	}
	bn = ed
	bo = 516
	bp = 0
	goto w
v1:
	a6D = m.Env.PyObject_GetAttr(m, ed, ajh)
	a = m.M
	i2 = a6D
	goto v2
v3:
	ajj = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < ajj {
		goto m0
	}
	ajk = ajj + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = ajk
	if ajk != 0 {
		goto m0
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
m0:
	tz = m.G1
	ajl = 0
	a6E = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[350])))
	a6F = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[253])))
	a6G = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[1])))
	a6H = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[429])))
	ls = Fn5688(m, tz+849952, ajl, a6E, ajl, a6F, a6G, a6H)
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
	a6I = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ls)
	a = m.M
	a6J = m.Env.PyDict_SetItem(m, x, i2, ls)
	a = m.M
	if !(0 <= a6J) {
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
	ajm = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < ajm {
		goto m1
	}
	ajn = ajm + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = ajn
	if ajn != 0 {
		goto m1
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
m1:
	ajo = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < ajo {
		goto m2
	}
	ajp = ajo + -1
	*(*int32)(unsafe.Add(a, uint32(ls))) = ajp
	if ajp != 0 {
		goto m2
	}
	m.Env.X_Py_Dealloc(m, ls)
	a = m.M
m2:
	a6K = m.G1
	a6L = *(*int32)(unsafe.Add(a, uint32(a6K)+uint32(_consts[22])))
	i3 = Fn5681(m, a6L)
	a = m.M
	if i3 == 0 {
		au = 517
		goto j
	}
	a6M = m.G1
	ajq = *(*int32)(unsafe.Add(a, uint32(a6M)+uint32(_consts[356])))
	a6N = *(*int32)(unsafe.Add(a, uint32(i3)+4))
	ajr = *(*int32)(unsafe.Add(a, uint32(a6N)+72))
	if ajr == 0 {
		goto v4
	}
	a6O = m.T0[ajr].(func(*base.Module, int32, int32) int32)(m, i3, ajq)
	a = m.M
	ee = a6O
v5:
	if ee != 0 {
		goto v6
	}
	bn = i3
	bo = 517
	bp = 0
	goto w
v4:
	a6P = m.Env.PyObject_GetAttr(m, i3, ajq)
	a = m.M
	ee = a6P
	goto v5
v6:
	ajs = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < ajs {
		goto m3
	}
	ajt = ajs + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = ajt
	if ajt != 0 {
		goto m3
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
m3:
	a6Q = m.G1
	aju = *(*int32)(unsafe.Add(a, uint32(a6Q)+uint32(_consts[33])))
	a6R = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	ajv = *(*int32)(unsafe.Add(a, uint32(a6R)+72))
	if ajv == 0 {
		goto v7
	}
	a6S = m.T0[ajv].(func(*base.Module, int32, int32) int32)(m, ee, aju)
	a = m.M
	i4 = a6S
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
	a6T = m.Env.PyObject_GetAttr(m, ee, aju)
	a = m.M
	i4 = a6T
	goto v8
v9:
	ajw = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < ajw {
		goto m4
	}
	ajx = ajw + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = ajx
	if ajx != 0 {
		goto m4
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
m4:
	D6 = 0
	tA = m.G1
	a6U = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[350])))
	a6V = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[253])))
	a6W = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[1])))
	a6X = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[430])))
	lt = Fn5688(m, tA+849968, D6, a6U, D6, a6V, a6W, a6X)
	a = m.M
	if lt == 0 {
		bn = i4
		bo = 517
		bp = D6
		goto w
	}
	a6Y = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lt)
	a = m.M
	a6Z = m.Env.PyDict_SetItem(m, x, i4, lt)
	a = m.M
	if !(0 <= a6Z) {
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
	ajy = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < ajy {
		goto m5
	}
	ajz = ajy + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = ajz
	if ajz != 0 {
		goto m5
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
m5:
	ajA = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < ajA {
		goto m6
	}
	ajB = ajA + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = ajB
	if ajB != 0 {
		goto m6
	}
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
m6:
	a60 = m.G1
	a61 = *(*int32)(unsafe.Add(a, uint32(a60)+uint32(_consts[28])))
	i5 = Fn5681(m, a61)
	a = m.M
	if i5 == 0 {
		au = 518
		goto j
	}
	a62 = m.G1
	ajC = *(*int32)(unsafe.Add(a, uint32(a62)+uint32(_consts[243])))
	a63 = *(*int32)(unsafe.Add(a, uint32(i5)+4))
	ajD = *(*int32)(unsafe.Add(a, uint32(a63)+72))
	if ajD == 0 {
		goto wa
	}
	a64 = m.T0[ajD].(func(*base.Module, int32, int32) int32)(m, i5, ajC)
	a = m.M
	i6 = a64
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
	a65 = m.Env.PyObject_GetAttr(m, i5, ajC)
	a = m.M
	i6 = a65
	goto wb
wc:
	ajE = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < ajE {
		goto m7
	}
	ajF = ajE + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = ajF
	if ajF != 0 {
		goto m7
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
m7:
	D9 = 0
	tB = m.G1
	a66 = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[350])))
	a67 = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[253])))
	a68 = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[1])))
	a69 = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[431])))
	lu = Fn5688(m, tB+849984, D9, a66, D9, a67, a68, a69)
	a = m.M
	if lu == 0 {
		bn = i6
		bo = 518
		bp = D9
		goto w
	}
	a7a = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lu)
	a = m.M
	a7b = m.Env.PyDict_SetItem(m, x, i6, lu)
	a = m.M
	if !(0 <= a7b) {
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
	ajG = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < ajG {
		goto m8
	}
	ajH = ajG + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = ajH
	if ajH != 0 {
		goto m8
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
m8:
	ajI = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < ajI {
		goto m9
	}
	ajJ = ajI + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = ajJ
	if ajJ != 0 {
		goto m9
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
m9:
	a7c = m.G1
	a7d = *(*int32)(unsafe.Add(a, uint32(a7c)+uint32(_consts[22])))
	i7 = Fn5681(m, a7d)
	a = m.M
	if i7 == 0 {
		au = 519
		goto j
	}
	a7e = m.G1
	ajK = *(*int32)(unsafe.Add(a, uint32(a7e)+uint32(_consts[356])))
	a7f = *(*int32)(unsafe.Add(a, uint32(i7)+4))
	ajL = *(*int32)(unsafe.Add(a, uint32(a7f)+72))
	if ajL == 0 {
		goto wd
	}
	a7g = m.T0[ajL].(func(*base.Module, int32, int32) int32)(m, i7, ajK)
	a = m.M
	ef = a7g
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
	a7h = m.Env.PyObject_GetAttr(m, i7, ajK)
	a = m.M
	ef = a7h
	goto we
wf:
	ajM = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < ajM {
		goto na
	}
	ajN = ajM + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = ajN
	if ajN != 0 {
		goto na
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
na:
	a7i = m.G1
	ajO = *(*int32)(unsafe.Add(a, uint32(a7i)+uint32(_consts[32])))
	a7j = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	ajP = *(*int32)(unsafe.Add(a, uint32(a7j)+72))
	if ajP == 0 {
		goto wg
	}
	a7k = m.T0[ajP].(func(*base.Module, int32, int32) int32)(m, ef, ajO)
	a = m.M
	eg = a7k
wh:
	if eg != 0 {
		goto wi
	}
	bn = ef
	bo = 519
	bp = 0
	goto w
wg:
	a7l = m.Env.PyObject_GetAttr(m, ef, ajO)
	a = m.M
	eg = a7l
	goto wh
wi:
	ajQ = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < ajQ {
		goto nb
	}
	ajR = ajQ + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = ajR
	if ajR != 0 {
		goto nb
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
nb:
	a7m = m.G1
	a7n = *(*int32)(unsafe.Add(a, uint32(a7m)+uint32(_consts[257])))
	qu = Fn5681(m, a7n)
	a = m.M
	if qu == 0 {
		goto nc
	}
	a7o = m.G1
	a7p = *(*int32)(unsafe.Add(a, uint32(a7o)+uint32(_consts[242])))
	tC = Fn5681(m, a7p)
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
	qv = Fn5687(m, qu, b+52, -2147483647)
	a = m.M
	ajS = *(*int32)(unsafe.Add(a, uint32(tC)))
	if 1073741823 < ajS {
		goto nd
	}
	ajT = ajS + -1
	*(*int32)(unsafe.Add(a, uint32(tC))) = ajT
	if ajT != 0 {
		goto nd
	}
	m.Env.X_Py_Dealloc(m, tC)
	a = m.M
nd:
	ajU = *(*int32)(unsafe.Add(a, uint32(qu)))
	if 1073741823 < ajU {
		goto ne
	}
	ajV = ajU + -1
	*(*int32)(unsafe.Add(a, uint32(qu))) = ajV
	if ajV != 0 {
		goto ne
	}
	m.Env.X_Py_Dealloc(m, qu)
	a = m.M
ne:
	if qv == 0 {
		goto nc
	}
	a7q = m.Env.PyDict_SetItem(m, x, eg, qv)
	a = m.M
	if !(0 <= a7q) {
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
	ajW = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < ajW {
		goto nf
	}
	ajX = ajW + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = ajX
	if ajX != 0 {
		goto nf
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
nf:
	ajY = *(*int32)(unsafe.Add(a, uint32(qv)))
	if 1073741823 < ajY {
		goto ng
	}
	ajZ = ajY + -1
	*(*int32)(unsafe.Add(a, uint32(qv))) = ajZ
	if ajZ != 0 {
		goto ng
	}
	m.Env.X_Py_Dealloc(m, qv)
	a = m.M
ng:
	a7r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7s = m.G16
	a7t = m.G1
	aj0 = *(*int32)(unsafe.Add(a, uint32(a7t)+uint32(_consts[319])))
	if a7r != a7s {
		goto wk
	}
	a7u = m.Env.PyDict_SetItem(m, c, aj0, x)
	a = m.M
	aj1 = a7u
wl:
	if 0 <= aj1 {
		goto wm
	}
	au = 482
	goto j
wk:
	a7v = m.Env.PyObject_SetItem(m, c, aj0, x)
	a = m.M
	aj1 = a7v
	goto wl
wm:
	aj2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj2 {
		goto nh
	}
	aj3 = aj2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aj3
	if aj3 != 0 {
		goto nh
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
nh:
	a7w = m.G1
	a7x = *(*int32)(unsafe.Add(a, uint32(a7w)+uint32(_consts[29])))
	i8 = Fn5681(m, a7x)
	a = m.M
	if i8 == 0 {
		aZ = d
		a0 = c
		a1 = 522
		goto r
	}
	a7y = m.G1
	aj4 = *(*int32)(unsafe.Add(a, uint32(a7y)+uint32(_consts[222])))
	a7z = *(*int32)(unsafe.Add(a, uint32(i8)+4))
	aj5 = *(*int32)(unsafe.Add(a, uint32(a7z)+72))
	if aj5 == 0 {
		goto wn
	}
	a7A = m.T0[aj5].(func(*base.Module, int32, int32) int32)(m, i8, aj4)
	a = m.M
	lv = a7A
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
	a7B = m.Env.PyObject_GetAttr(m, i8, aj4)
	a = m.M
	lv = a7B
	goto wo
wp:
	aj6 = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < aj6 {
		goto ni
	}
	aj7 = aj6 + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = aj7
	if aj7 != 0 {
		goto ni
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
ni:
	aj8 = 0
	a7C = m.G1
	a7D = *(*int32)(unsafe.Add(a, uint32(a7C)+uint32(_consts[223])))
	a7E = m.Env.PyObject_RichCompare(m, lv, a7D, int32(5))
	a = m.M
	aj9 = Fn5682(m, a7E)
	a = m.M
	if aj8 <= aj9 {
		goto wq
	}
	Gf = lv
	Gg = 522
	Gh = aj8
nj:
	axt = 0
	Gj = Gf
	Gk = axt
	Gl = axt
	Gm = Gg
	Gn = Gh
	goto mq
wq:
	aka = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < aka {
		goto nk
	}
	akb = aka + -1
	*(*int32)(unsafe.Add(a, uint32(lv))) = akb
	if akb != 0 {
		goto nk
	}
	m.Env.X_Py_Dealloc(m, lv)
	a = m.M
nk:
	if aj9 == 0 {
		goto ar
	}
	tE = m.G1
	akc = 0
	a7F = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[350])))
	a7G = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[253])))
	a7H = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[1])))
	a7I = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[432])))
	eh = Fn5688(m, tE+850000, akc, a7F, akc, a7G, a7H, a7I)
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
	a7J = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eh)
	a = m.M
	a7K = m.G1
	a7L = *(*int32)(unsafe.Add(a, uint32(a7K)+uint32(_consts[317])))
	akd = m.Env.PyObject_GetItem(m, c, a7L)
	a = m.M
	if akd != 0 {
		lw = akd
		goto nl
	}
	a7M = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a7N = *(*int32)(unsafe.Add(a, uint32(a7M)+uint32(_consts[317])))
	ake = Fn5681(m, a7N)
	a = m.M
	if ake != 0 {
		lw = ake
		goto nl
	}
	Gf = eh
	Gg = 523
	Gh = 0
	goto nj
nl:
	a7O = m.G1
	a7P = *(*int32)(unsafe.Add(a, uint32(a7O)+uint32(_consts[224])))
	qw = Fn5681(m, a7P)
	a = m.M
	if qw == 0 {
		akf = 0
		Gj = eh
		Gk = akf
		Gl = lw
		Gm = 523
		Gn = akf
		goto mq
	}
	a7Q = m.Env.PyObject_SetItem(m, lw, qw, eh)
	a = m.M
	if !(0 <= a7Q) {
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
	akg = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < akg {
		goto nm
	}
	akh = akg + -1
	*(*int32)(unsafe.Add(a, uint32(lw))) = akh
	if akh != 0 {
		goto nm
	}
	m.Env.X_Py_Dealloc(m, lw)
	a = m.M
nm:
	aki = *(*int32)(unsafe.Add(a, uint32(qw)))
	if 1073741823 < aki {
		goto nn
	}
	akj = aki + -1
	*(*int32)(unsafe.Add(a, uint32(qw))) = akj
	if akj != 0 {
		goto nn
	}
	m.Env.X_Py_Dealloc(m, qw)
	a = m.M
nn:
	akk = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < akk {
		goto no
	}
	akl = akk + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = akl
	if akl != 0 {
		goto no
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
no:
	tF = m.G1
	akm = 0
	a7R = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[350])))
	a7S = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[253])))
	a7T = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[1])))
	a7U = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[433])))
	ei = Fn5688(m, tF+850016, akm, a7R, akm, a7S, a7T, a7U)
	a = m.M
	if ei == 0 {
		aZ = d
		a0 = c
		a1 = 524
		goto r
	}
	a7V = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ei)
	a = m.M
	a7W = m.G1
	a7X = *(*int32)(unsafe.Add(a, uint32(a7W)+uint32(_consts[319])))
	akn = m.Env.PyObject_GetItem(m, c, a7X)
	a = m.M
	if akn != 0 {
		lx = akn
		goto np
	}
	a7Y = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a7Z = *(*int32)(unsafe.Add(a, uint32(a7Y)+uint32(_consts[319])))
	ako = Fn5681(m, a7Z)
	a = m.M
	if ako != 0 {
		lx = ako
		goto np
	}
	Gf = ei
	Gg = 524
	Gh = 0
	goto nj
np:
	a70 = m.G1
	a71 = *(*int32)(unsafe.Add(a, uint32(a70)+uint32(_consts[224])))
	qx = Fn5681(m, a71)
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
	a72 = m.Env.PyObject_SetItem(m, lx, qx, ei)
	a = m.M
	if !(0 <= a72) {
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
	akp = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < akp {
		goto nq
	}
	akq = akp + -1
	*(*int32)(unsafe.Add(a, uint32(lx))) = akq
	if akq != 0 {
		goto nq
	}
	m.Env.X_Py_Dealloc(m, lx)
	a = m.M
nq:
	akr = *(*int32)(unsafe.Add(a, uint32(qx)))
	if 1073741823 < akr {
		goto nr
	}
	aks = akr + -1
	*(*int32)(unsafe.Add(a, uint32(qx))) = aks
	if aks != 0 {
		goto nr
	}
	m.Env.X_Py_Dealloc(m, qx)
	a = m.M
nr:
	akt = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < akt {
		goto ar
	}
	aku = akt + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = aku
	if aku != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
	goto ar
ws:
	akv = m.G1
	a73 = *(*int32)(unsafe.Add(a, uint32(akv)+uint32(_consts[250])))
	a74 = *(*int32)(unsafe.Add(a, uint32(akv)+uint32(_consts[284])))
	a75 = m.Env.PyDict_SetItem(m, i9, a73, a74)
	a = m.M
	if a75 < 0 {
		goto ns
	}
	tH = m.G1
	a76 = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[434])))
	akw = 0
	a77 = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[253])))
	a78 = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[1])))
	a79 = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[435])))
	ej = Fn5688(m, tH+850032, 2, a76, akw, a77, a78, a79)
	a = m.M
	if ej == akw {
		goto ns
	}
	a8a = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ej)
	a = m.M
	a8b = m.Env.PyList_Append(m, d, ej)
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
	ly = Fn5693(m, ej)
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
	axs = 0
	ayc = a6
	ayd = axs
	aye = axs
	ayf = a7
	goto gB
ns:
	a6 = i9
	a7 = 526
	goto v
wt:
	akx = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < akx {
		goto nt
	}
	aky = akx + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = aky
	if aky != 0 {
		goto nt
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
nt:
	a8c = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8d = m.G16
	a8e = m.G1
	akz = *(*int32)(unsafe.Add(a, uint32(a8e)+uint32(_consts[436])))
	if a8c != a8d {
		goto wu
	}
	a8f = m.Env.PyDict_SetItem(m, c, akz, ly)
	a = m.M
	akA = a8f
wv:
	akB = 0
	if akB <= akA {
		goto ww
	}
	aU = ly
	aV = akB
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
	a8g = m.Env.PyObject_SetItem(m, c, akz, ly)
	a = m.M
	akA = a8g
	goto wv
ww:
	akC = *(*int32)(unsafe.Add(a, uint32(ly)))
	if 1073741823 < akC {
		goto nu
	}
	akD = akC + -1
	*(*int32)(unsafe.Add(a, uint32(ly))) = akD
	if akD != 0 {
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
	akE = m.G1
	a8h = *(*int32)(unsafe.Add(a, uint32(akE)+uint32(_consts[250])))
	a8i = *(*int32)(unsafe.Add(a, uint32(akE)+uint32(_consts[147])))
	a8j = m.Env.PyDict_SetItem(m, ja, a8h, a8i)
	a = m.M
	if a8j < 0 {
		goto nv
	}
	tJ = m.G1
	Ef = 0
	a8k = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[437])))
	a8l = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[253])))
	a8m = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[1])))
	a8n = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[438])))
	lz = Fn5688(m, tJ+850048, Ef, a8k, Ef, a8l, a8m, a8n)
	a = m.M
	if lz == Ef {
		goto nv
	}
	a8o = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lz)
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
	a8p = m.G1
	a8q = *(*int32)(unsafe.Add(a, uint32(a8p)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lz
	lA = Fn5687(m, a8q, b+52, -2147483647)
	a = m.M
	akF = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < akF {
		goto nw
	}
	akG = akF + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = akG
	if akG != 0 {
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
	a8r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8s = m.G16
	a8t = m.G1
	akH = *(*int32)(unsafe.Add(a, uint32(a8t)+uint32(_consts[440])))
	if a8r != a8s {
		goto wy
	}
	a8u = m.Env.PyDict_SetItem(m, c, akH, lA)
	a = m.M
	akI = a8u
wz:
	akJ = 0
	if akJ <= akI {
		goto wA
	}
	aU = lA
	aV = akJ
	aW = 534
	goto s
wy:
	a8v = m.Env.PyObject_SetItem(m, c, akH, lA)
	a = m.M
	akI = a8v
	goto wz
wA:
	akK = *(*int32)(unsafe.Add(a, uint32(lA)))
	if 1073741823 < akK {
		goto nx
	}
	akL = akK + -1
	*(*int32)(unsafe.Add(a, uint32(lA))) = akL
	if akL != 0 {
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
	akM = m.G1
	a8w = *(*int32)(unsafe.Add(a, uint32(akM)+uint32(_consts[250])))
	a8x = *(*int32)(unsafe.Add(a, uint32(akM)+uint32(_consts[198])))
	a8y = m.Env.PyDict_SetItem(m, jb, a8w, a8x)
	a = m.M
	if a8y < 0 {
		goto ny
	}
	tL = m.G1
	Eg = 0
	a8z = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[441])))
	a8A = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[253])))
	a8B = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[1])))
	a8C = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[442])))
	lB = Fn5688(m, tL+850064, Eg, a8z, Eg, a8A, a8B, a8C)
	a = m.M
	if lB == Eg {
		goto ny
	}
	a8D = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lB)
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
	a8E = m.G1
	a8F = *(*int32)(unsafe.Add(a, uint32(a8E)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lB
	lC = Fn5687(m, a8F, b+52, -2147483647)
	a = m.M
	akN = *(*int32)(unsafe.Add(a, uint32(lB)))
	if 1073741823 < akN {
		goto nz
	}
	akO = akN + -1
	*(*int32)(unsafe.Add(a, uint32(lB))) = akO
	if akO != 0 {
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
	a8G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8H = m.G16
	a8I = m.G1
	akP = *(*int32)(unsafe.Add(a, uint32(a8I)+uint32(_consts[443])))
	if a8G != a8H {
		goto wC
	}
	a8J = m.Env.PyDict_SetItem(m, c, akP, lC)
	a = m.M
	akQ = a8J
wD:
	akR = 0
	if akR <= akQ {
		goto wE
	}
	aU = lC
	aV = akR
	aW = 538
	goto s
wC:
	a8K = m.Env.PyObject_SetItem(m, c, akP, lC)
	a = m.M
	akQ = a8K
	goto wD
wE:
	akS = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < akS {
		goto nA
	}
	akT = akS + -1
	*(*int32)(unsafe.Add(a, uint32(lC))) = akT
	if akT != 0 {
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
	akU = m.G1
	a8L = *(*int32)(unsafe.Add(a, uint32(akU)+uint32(_consts[250])))
	a8M = *(*int32)(unsafe.Add(a, uint32(akU)+uint32(_consts[251])))
	a8N = m.Env.PyDict_SetItem(m, jc, a8L, a8M)
	a = m.M
	if a8N < 0 {
		goto nC
	}
	tN = m.G1
	Eh = 0
	a8O = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[444])))
	a8P = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[253])))
	a8Q = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[1])))
	a8R = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[445])))
	lD = Fn5688(m, tN+850080, Eh, a8O, Eh, a8P, a8Q, a8R)
	a = m.M
	if lD == Eh {
		goto nC
	}
	a8S = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lD)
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
	a8T = m.G1
	a8U = *(*int32)(unsafe.Add(a, uint32(a8T)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lD
	lE = Fn5687(m, a8U, b+52, -2147483647)
	a = m.M
	akV = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < akV {
		goto nD
	}
	akW = akV + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = akW
	if akW != 0 {
		goto nD
	}
	m.Env.X_Py_Dealloc(m, lD)
	a = m.M
nD:
	if lE == 0 {
		goto nB
	}
	a8V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8W = m.G16
	a8X = m.G1
	akX = *(*int32)(unsafe.Add(a, uint32(a8X)+uint32(_consts[446])))
	if a8V != a8W {
		goto wF
	}
	a8Y = m.Env.PyDict_SetItem(m, c, akX, lE)
	a = m.M
	akY = a8Y
wG:
	akZ = 0
	if akZ <= akY {
		goto wH
	}
	aU = lE
	aV = akZ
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
	a8Z = m.Env.PyObject_SetItem(m, c, akX, lE)
	a = m.M
	akY = a8Z
	goto wG
wH:
	ak0 = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < ak0 {
		goto nE
	}
	ak1 = ak0 + -1
	*(*int32)(unsafe.Add(a, uint32(lE))) = ak1
	if ak1 != 0 {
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
	ak2 = m.G1
	a80 = *(*int32)(unsafe.Add(a, uint32(ak2)+uint32(_consts[447])))
	a81 = *(*int32)(unsafe.Add(a, uint32(ak2)+uint32(_consts[64])))
	a82 = m.Env.PyDict_SetItem(m, ek, a80, a81)
	a = m.M
	if a82 < 0 {
		goto bm
	}
	ak3 = m.G1
	a83 = *(*int32)(unsafe.Add(a, uint32(ak3)+uint32(_consts[250])))
	a84 = *(*int32)(unsafe.Add(a, uint32(ak3)+uint32(_consts[82])))
	a85 = m.Env.PyDict_SetItem(m, ek, a83, a84)
	a = m.M
	if a85 < 0 {
		goto bm
	}
	tP = m.G1
	Ei = 0
	a86 = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[448])))
	a87 = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[253])))
	a88 = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[1])))
	a89 = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[449])))
	el = Fn5688(m, tP+850096, Ei, a86, Ei, a87, a88, a89)
	a = m.M
	if el == Ei {
		goto bm
	}
	a9a = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, el)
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
	a9b = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9c = m.G16
	a9d = m.G1
	ak4 = *(*int32)(unsafe.Add(a, uint32(a9d)+uint32(_consts[450])))
	if a9b != a9c {
		goto wI
	}
	a9e = m.Env.PyDict_SetItem(m, c, ak4, el)
	a = m.M
	ak5 = a9e
wJ:
	if 0 <= ak5 {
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
	a9f = m.Env.PyObject_SetItem(m, c, ak4, el)
	a = m.M
	ak5 = a9f
	goto wJ
wK:
	ak6 = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < ak6 {
		goto nF
	}
	ak7 = ak6 + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = ak7
	if ak7 != 0 {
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
	ak8 = m.G1
	a9g = *(*int32)(unsafe.Add(a, uint32(ak8)+uint32(_consts[451])))
	a9h = *(*int32)(unsafe.Add(a, uint32(ak8)+uint32(_consts[64])))
	a9i = m.Env.PyDict_SetItem(m, cg, a9g, a9h)
	a = m.M
	if a9i < 0 {
		goto bo
	}
	ak9 = m.G1
	a9j = *(*int32)(unsafe.Add(a, uint32(ak9)+uint32(_consts[452])))
	a9k = *(*int32)(unsafe.Add(a, uint32(ak9)+uint32(_consts[64])))
	a9l = m.Env.PyDict_SetItem(m, cg, a9j, a9k)
	a = m.M
	if a9l < 0 {
		goto bo
	}
	ala = m.G1
	a9m = *(*int32)(unsafe.Add(a, uint32(ala)+uint32(_consts[250])))
	a9n = *(*int32)(unsafe.Add(a, uint32(ala)+uint32(_consts[82])))
	a9o = m.Env.PyDict_SetItem(m, cg, a9m, a9n)
	a = m.M
	if a9o < 0 {
		goto bo
	}
	tR = m.G1
	alb = 0
	a9p = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[453])))
	a9q = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[253])))
	a9r = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[1])))
	a9s = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[454])))
	em = Fn5688(m, tR+850112, alb, a9p, alb, a9q, a9r, a9s)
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
	a9t = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, em)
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
	a9u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9v = m.G16
	a9w = m.G1
	alc = *(*int32)(unsafe.Add(a, uint32(a9w)+uint32(_consts[455])))
	if a9u != a9v {
		goto wM
	}
	a9x = m.Env.PyDict_SetItem(m, c, alc, em)
	a = m.M
	ald = a9x
wN:
	ale = 0
	if ale <= ald {
		goto wO
	}
	aU = em
	aV = ale
	aW = 551
	goto s
wM:
	a9y = m.Env.PyObject_SetItem(m, c, alc, em)
	a = m.M
	ald = a9y
	goto wN
wO:
	alf = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < alf {
		goto nG
	}
	alg = alf + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = alg
	if alg != 0 {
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
	alh = m.G1
	a9z = *(*int32)(unsafe.Add(a, uint32(alh)+uint32(_consts[451])))
	a9A = *(*int32)(unsafe.Add(a, uint32(alh)+uint32(_consts[64])))
	a9B = m.Env.PyDict_SetItem(m, c6, a9z, a9A)
	a = m.M
	if a9B < 0 {
		goto as
	}
	ali = m.G1
	a9C = *(*int32)(unsafe.Add(a, uint32(ali)+uint32(_consts[452])))
	a9D = *(*int32)(unsafe.Add(a, uint32(ali)+uint32(_consts[64])))
	a9E = m.Env.PyDict_SetItem(m, c6, a9C, a9D)
	a = m.M
	if a9E < 0 {
		goto as
	}
	alj = m.G1
	a9F = *(*int32)(unsafe.Add(a, uint32(alj)+uint32(_consts[250])))
	a9G = *(*int32)(unsafe.Add(a, uint32(alj)+uint32(_consts[82])))
	a9H = m.Env.PyDict_SetItem(m, c6, a9F, a9G)
	a = m.M
	if a9H < 0 {
		goto as
	}
	tT = m.G1
	Ej = 0
	a9I = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[456])))
	a9J = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[253])))
	a9K = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[1])))
	a9L = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[457])))
	en = Fn5688(m, tT+850128, Ej, a9I, Ej, a9J, a9K, a9L)
	a = m.M
	if en == Ej {
		goto as
	}
	a9M = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, en)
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
	a9N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9O = m.G16
	a9P = m.G1
	alk = *(*int32)(unsafe.Add(a, uint32(a9P)+uint32(_consts[458])))
	if a9N != a9O {
		goto wP
	}
	a9Q = m.Env.PyDict_SetItem(m, c, alk, en)
	a = m.M
	all = a9Q
wQ:
	if 0 <= all {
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
	a9R = m.Env.PyObject_SetItem(m, c, alk, en)
	a = m.M
	all = a9R
	goto wQ
wR:
	alm = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < alm {
		goto nH
	}
	aln = alm + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = aln
	if aln != 0 {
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
	alo = m.G1
	a9S = *(*int32)(unsafe.Add(a, uint32(alo)+uint32(_consts[451])))
	a9T = *(*int32)(unsafe.Add(a, uint32(alo)+uint32(_consts[64])))
	a9U = m.Env.PyDict_SetItem(m, ch, a9S, a9T)
	a = m.M
	if a9U < 0 {
		goto br
	}
	alp = m.G1
	a9V = *(*int32)(unsafe.Add(a, uint32(alp)+uint32(_consts[452])))
	a9W = *(*int32)(unsafe.Add(a, uint32(alp)+uint32(_consts[64])))
	a9X = m.Env.PyDict_SetItem(m, ch, a9V, a9W)
	a = m.M
	if a9X < 0 {
		goto br
	}
	alq = m.G1
	a9Y = *(*int32)(unsafe.Add(a, uint32(alq)+uint32(_consts[250])))
	a9Z = *(*int32)(unsafe.Add(a, uint32(alq)+uint32(_consts[82])))
	a90 = m.Env.PyDict_SetItem(m, ch, a9Y, a9Z)
	a = m.M
	if a90 < 0 {
		goto br
	}
	tV = m.G1
	alr = 0
	a91 = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[459])))
	a92 = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[253])))
	a93 = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[1])))
	a94 = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[460])))
	eo = Fn5688(m, tV+850144, alr, a91, alr, a92, a93, a94)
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
	a95 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eo)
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
	a96 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a97 = m.G16
	a98 = m.G1
	als = *(*int32)(unsafe.Add(a, uint32(a98)+uint32(_consts[461])))
	if a96 != a97 {
		goto wT
	}
	a99 = m.Env.PyDict_SetItem(m, c, als, eo)
	a = m.M
	alt = a99
wU:
	alu = 0
	if alu <= alt {
		goto wV
	}
	aU = eo
	aV = alu
	aW = 557
	goto s
wT:
	baa = m.Env.PyObject_SetItem(m, c, als, eo)
	a = m.M
	alt = baa
	goto wU
wV:
	alv = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < alv {
		goto nI
	}
	alw = alv + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = alw
	if alw != 0 {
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
	alx = m.G1
	bab = *(*int32)(unsafe.Add(a, uint32(alx)+uint32(_consts[451])))
	bac = *(*int32)(unsafe.Add(a, uint32(alx)+uint32(_consts[64])))
	bad = m.Env.PyDict_SetItem(m, ep, bab, bac)
	a = m.M
	if bad < 0 {
		goto bt
	}
	aly = m.G1
	bae = *(*int32)(unsafe.Add(a, uint32(aly)+uint32(_consts[250])))
	baf = *(*int32)(unsafe.Add(a, uint32(aly)+uint32(_consts[82])))
	bag = m.Env.PyDict_SetItem(m, ep, bae, baf)
	a = m.M
	if bag < 0 {
		goto bt
	}
	tX = m.G1
	Ek = 0
	bah = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[462])))
	bai = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[253])))
	baj = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[1])))
	bak = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[463])))
	eq = Fn5688(m, tX+850160, Ek, bah, Ek, bai, baj, bak)
	a = m.M
	if eq == Ek {
		goto bt
	}
	bal = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eq)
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
	bam = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ban = m.G16
	bao = m.G1
	alz = *(*int32)(unsafe.Add(a, uint32(bao)+uint32(_consts[464])))
	if bam != ban {
		goto wW
	}
	bap = m.Env.PyDict_SetItem(m, c, alz, eq)
	a = m.M
	alA = bap
wX:
	if 0 <= alA {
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
	baq = m.Env.PyObject_SetItem(m, c, alz, eq)
	a = m.M
	alA = baq
	goto wX
wY:
	alB = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < alB {
		goto nJ
	}
	alC = alB + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = alC
	if alC != 0 {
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
	alD = m.G1
	bar = *(*int32)(unsafe.Add(a, uint32(alD)+uint32(_consts[447])))
	bas = *(*int32)(unsafe.Add(a, uint32(alD)+uint32(_consts[64])))
	bat = m.Env.PyDict_SetItem(m, c7, bar, bas)
	a = m.M
	if bat < 0 {
		goto nK
	}
	alE = m.G1
	bau = *(*int32)(unsafe.Add(a, uint32(alE)+uint32(_consts[250])))
	bav = *(*int32)(unsafe.Add(a, uint32(alE)+uint32(_consts[82])))
	baw = m.Env.PyDict_SetItem(m, c7, bau, bav)
	a = m.M
	if baw < 0 {
		goto nK
	}
	tZ = m.G1
	alF = 0
	bax = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[465])))
	bay = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[253])))
	baz = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[1])))
	baA = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[466])))
	er = Fn5688(m, tZ+850176, alF, bax, alF, bay, baz, baA)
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
	baB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, er)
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
	baC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	baD = m.G16
	baE = m.G1
	alG = *(*int32)(unsafe.Add(a, uint32(baE)+uint32(_consts[467])))
	if baC != baD {
		goto w0
	}
	baF = m.Env.PyDict_SetItem(m, c, alG, er)
	a = m.M
	alH = baF
w1:
	alI = 0
	if alI <= alH {
		goto w2
	}
	aU = er
	aV = alI
	aW = 563
	goto s
w0:
	baG = m.Env.PyObject_SetItem(m, c, alG, er)
	a = m.M
	alH = baG
	goto w1
w2:
	alJ = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < alJ {
		goto nL
	}
	alK = alJ + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = alK
	if alK != 0 {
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
	alL = m.G1
	baH = *(*int32)(unsafe.Add(a, uint32(alL)+uint32(_consts[447])))
	baI = *(*int32)(unsafe.Add(a, uint32(alL)+uint32(_consts[64])))
	baJ = m.Env.PyDict_SetItem(m, es, baH, baI)
	a = m.M
	if baJ < 0 {
		goto bw
	}
	alM = m.G1
	baK = *(*int32)(unsafe.Add(a, uint32(alM)+uint32(_consts[250])))
	baL = *(*int32)(unsafe.Add(a, uint32(alM)+uint32(_consts[82])))
	baM = m.Env.PyDict_SetItem(m, es, baK, baL)
	a = m.M
	if baM < 0 {
		goto bw
	}
	t1 = m.G1
	El = 0
	baN = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[468])))
	baO = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[253])))
	baP = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[1])))
	baQ = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[469])))
	et = Fn5688(m, t1+850192, El, baN, El, baO, baP, baQ)
	a = m.M
	if et == El {
		goto bw
	}
	baR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, et)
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
	baS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	baT = m.G16
	baU = m.G1
	alN = *(*int32)(unsafe.Add(a, uint32(baU)+uint32(_consts[470])))
	if baS != baT {
		goto w3
	}
	baV = m.Env.PyDict_SetItem(m, c, alN, et)
	a = m.M
	alO = baV
w4:
	if 0 <= alO {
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
	baW = m.Env.PyObject_SetItem(m, c, alN, et)
	a = m.M
	alO = baW
	goto w4
w5:
	alP = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < alP {
		goto nM
	}
	alQ = alP + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = alQ
	if alQ != 0 {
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
	alR = m.G1
	baX = *(*int32)(unsafe.Add(a, uint32(alR)+uint32(_consts[471])))
	baY = *(*int32)(unsafe.Add(a, uint32(alR)+uint32(_consts[472])))
	baZ = m.Env.PyDict_SetItem(m, c8, baX, baY)
	a = m.M
	if baZ < 0 {
		goto nN
	}
	alS = m.G1
	ba0 = *(*int32)(unsafe.Add(a, uint32(alS)+uint32(_consts[250])))
	ba1 = *(*int32)(unsafe.Add(a, uint32(alS)+uint32(_consts[82])))
	ba2 = m.Env.PyDict_SetItem(m, c8, ba0, ba1)
	a = m.M
	if ba2 < 0 {
		goto nN
	}
	t3 = m.G1
	alT = 0
	ba3 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[473])))
	ba4 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[253])))
	ba5 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[1])))
	ba6 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[474])))
	eu = Fn5688(m, t3+850208, alT, ba3, alT, ba4, ba5, ba6)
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
	ba7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eu)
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
	ba8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba9 = m.G16
	bba = m.G1
	alU = *(*int32)(unsafe.Add(a, uint32(bba)+uint32(_consts[475])))
	if ba8 != ba9 {
		goto w7
	}
	bbb = m.Env.PyDict_SetItem(m, c, alU, eu)
	a = m.M
	alV = bbb
w8:
	alW = 0
	if alW <= alV {
		goto w9
	}
	aU = eu
	aV = alW
	aW = 569
	goto s
w7:
	bbc = m.Env.PyObject_SetItem(m, c, alU, eu)
	a = m.M
	alV = bbc
	goto w8
w9:
	alX = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < alX {
		goto nO
	}
	alY = alX + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = alY
	if alY != 0 {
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
	alZ = m.G1
	bbd = *(*int32)(unsafe.Add(a, uint32(alZ)+uint32(_consts[304])))
	bbe = *(*int32)(unsafe.Add(a, uint32(alZ)+uint32(_consts[64])))
	bbf = m.Env.PyDict_SetItem(m, ev, bbd, bbe)
	a = m.M
	if bbf < 0 {
		goto bz
	}
	al0 = m.G1
	bbg = *(*int32)(unsafe.Add(a, uint32(al0)+uint32(_consts[250])))
	bbh = *(*int32)(unsafe.Add(a, uint32(al0)+uint32(_consts[82])))
	bbi = m.Env.PyDict_SetItem(m, ev, bbg, bbh)
	a = m.M
	if bbi < 0 {
		goto bz
	}
	t5 = m.G1
	Em = 0
	bbj = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[476])))
	bbk = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[253])))
	bbl = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[1])))
	bbm = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[477])))
	ew = Fn5688(m, t5+850224, Em, bbj, Em, bbk, bbl, bbm)
	a = m.M
	if ew == Em {
		goto bz
	}
	bbn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ew)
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
	bbo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bbp = m.G16
	bbq = m.G1
	al1 = *(*int32)(unsafe.Add(a, uint32(bbq)+uint32(_consts[478])))
	if bbo != bbp {
		goto xa
	}
	bbr = m.Env.PyDict_SetItem(m, c, al1, ew)
	a = m.M
	al2 = bbr
xb:
	if 0 <= al2 {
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
	bbs = m.Env.PyObject_SetItem(m, c, al1, ew)
	a = m.M
	al2 = bbs
	goto xb
xc:
	al3 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < al3 {
		goto nP
	}
	al4 = al3 + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = al4
	if al4 != 0 {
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
	al5 = m.G1
	bbt = *(*int32)(unsafe.Add(a, uint32(al5)+uint32(_consts[304])))
	bbu = *(*int32)(unsafe.Add(a, uint32(al5)+uint32(_consts[64])))
	bbv = m.Env.PyDict_SetItem(m, ci, bbt, bbu)
	a = m.M
	if bbv < 0 {
		goto bB
	}
	al6 = m.G1
	bbw = *(*int32)(unsafe.Add(a, uint32(al6)+uint32(_consts[479])))
	bbx = *(*int32)(unsafe.Add(a, uint32(al6)+uint32(_consts[64])))
	bby = m.Env.PyDict_SetItem(m, ci, bbw, bbx)
	a = m.M
	if bby < 0 {
		goto bB
	}
	al7 = m.G1
	bbz = *(*int32)(unsafe.Add(a, uint32(al7)+uint32(_consts[250])))
	bbA = *(*int32)(unsafe.Add(a, uint32(al7)+uint32(_consts[82])))
	bbB = m.Env.PyDict_SetItem(m, ci, bbz, bbA)
	a = m.M
	if bbB < 0 {
		goto bB
	}
	t7 = m.G1
	al8 = 0
	bbC = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[480])))
	bbD = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[253])))
	bbE = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[1])))
	bbF = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[481])))
	ex = Fn5688(m, t7+850240, al8, bbC, al8, bbD, bbE, bbF)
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
	bbG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ex)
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
	bbH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bbI = m.G16
	bbJ = m.G1
	al9 = *(*int32)(unsafe.Add(a, uint32(bbJ)+uint32(_consts[482])))
	if bbH != bbI {
		goto xe
	}
	bbK = m.Env.PyDict_SetItem(m, c, al9, ex)
	a = m.M
	ama = bbK
xf:
	amb = 0
	if amb <= ama {
		goto xg
	}
	aU = ex
	aV = amb
	aW = 671
	goto s
xe:
	bbL = m.Env.PyObject_SetItem(m, c, al9, ex)
	a = m.M
	ama = bbL
	goto xf
xg:
	amc = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < amc {
		goto nQ
	}
	amd = amc + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = amd
	if amd != 0 {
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
	ame = m.G1
	bbM = *(*int32)(unsafe.Add(a, uint32(ame)+uint32(_consts[447])))
	bbN = *(*int32)(unsafe.Add(a, uint32(ame)+uint32(_consts[64])))
	bbO = m.Env.PyDict_SetItem(m, ey, bbM, bbN)
	a = m.M
	if bbO < 0 {
		goto bD
	}
	amf = m.G1
	bbP = *(*int32)(unsafe.Add(a, uint32(amf)+uint32(_consts[250])))
	bbQ = *(*int32)(unsafe.Add(a, uint32(amf)+uint32(_consts[82])))
	bbR = m.Env.PyDict_SetItem(m, ey, bbP, bbQ)
	a = m.M
	if bbR < 0 {
		goto bD
	}
	t9 = m.G1
	En = 0
	bbS = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[483])))
	bbT = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[253])))
	bbU = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[1])))
	bbV = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[484])))
	ez = Fn5688(m, t9+850256, En, bbS, En, bbT, bbU, bbV)
	a = m.M
	if ez == En {
		goto bD
	}
	bbW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ez)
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
	bbX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bbY = m.G16
	bbZ = m.G1
	amg = *(*int32)(unsafe.Add(a, uint32(bbZ)+uint32(_consts[485])))
	if bbX != bbY {
		goto xh
	}
	bb0 = m.Env.PyDict_SetItem(m, c, amg, ez)
	a = m.M
	amh = bb0
xi:
	if 0 <= amh {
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
	bb1 = m.Env.PyObject_SetItem(m, c, amg, ez)
	a = m.M
	amh = bb1
	goto xi
xj:
	ami = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < ami {
		goto nR
	}
	amj = ami + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = amj
	if amj != 0 {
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
	amk = m.G1
	bb2 = *(*int32)(unsafe.Add(a, uint32(amk)+uint32(_consts[304])))
	bb3 = *(*int32)(unsafe.Add(a, uint32(amk)+uint32(_consts[64])))
	bb4 = m.Env.PyDict_SetItem(m, bR, bb2, bb3)
	a = m.M
	if bb4 < 0 {
		goto at
	}
	aml = m.G1
	bb5 = *(*int32)(unsafe.Add(a, uint32(aml)+uint32(_consts[451])))
	bb6 = *(*int32)(unsafe.Add(a, uint32(aml)+uint32(_consts[64])))
	bb7 = m.Env.PyDict_SetItem(m, bR, bb5, bb6)
	a = m.M
	if bb7 < 0 {
		goto at
	}
	amm = m.G1
	bb8 = *(*int32)(unsafe.Add(a, uint32(amm)+uint32(_consts[452])))
	bb9 = *(*int32)(unsafe.Add(a, uint32(amm)+uint32(_consts[64])))
	bca = m.Env.PyDict_SetItem(m, bR, bb8, bb9)
	a = m.M
	if bca < 0 {
		goto at
	}
	amn = m.G1
	bcb = *(*int32)(unsafe.Add(a, uint32(amn)+uint32(_consts[250])))
	bcc = *(*int32)(unsafe.Add(a, uint32(amn)+uint32(_consts[82])))
	bcd = m.Env.PyDict_SetItem(m, bR, bcb, bcc)
	a = m.M
	if bcd < 0 {
		goto at
	}
	ub = m.G1
	amo = 0
	bce = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[486])))
	bcf = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[253])))
	bcg = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[1])))
	bch = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[487])))
	eA = Fn5688(m, ub+850272, amo, bce, amo, bcf, bcg, bch)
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
	bci = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eA)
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
	bcj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bck = m.G16
	bcl = m.G1
	amp = *(*int32)(unsafe.Add(a, uint32(bcl)+uint32(_consts[488])))
	if bcj != bck {
		goto xl
	}
	bcm = m.Env.PyDict_SetItem(m, c, amp, eA)
	a = m.M
	amq = bcm
xm:
	amr = 0
	if amr <= amq {
		goto xn
	}
	aU = eA
	aV = amr
	aW = 732
	goto s
xl:
	bcn = m.Env.PyObject_SetItem(m, c, amp, eA)
	a = m.M
	amq = bcn
	goto xm
xn:
	ams = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < ams {
		goto nS
	}
	amt = ams + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = amt
	if amt != 0 {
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
	amu = m.G1
	bco = *(*int32)(unsafe.Add(a, uint32(amu)+uint32(_consts[304])))
	bcp = *(*int32)(unsafe.Add(a, uint32(amu)+uint32(_consts[64])))
	bcq = m.Env.PyDict_SetItem(m, eB, bco, bcp)
	a = m.M
	if bcq < 0 {
		goto bG
	}
	amv = m.G1
	bcr = *(*int32)(unsafe.Add(a, uint32(amv)+uint32(_consts[250])))
	bcs = *(*int32)(unsafe.Add(a, uint32(amv)+uint32(_consts[82])))
	bct = m.Env.PyDict_SetItem(m, eB, bcr, bcs)
	a = m.M
	if bct < 0 {
		goto bG
	}
	ud = m.G1
	Eo = 0
	bcu = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[489])))
	bcv = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[253])))
	bcw = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[1])))
	bcx = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[490])))
	eC = Fn5688(m, ud+850288, Eo, bcu, Eo, bcv, bcw, bcx)
	a = m.M
	if eC == Eo {
		goto bG
	}
	bcy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eC)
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
	bcz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bcA = m.G16
	bcB = m.G1
	amw = *(*int32)(unsafe.Add(a, uint32(bcB)+uint32(_consts[491])))
	if bcz != bcA {
		goto xo
	}
	bcC = m.Env.PyDict_SetItem(m, c, amw, eC)
	a = m.M
	amx = bcC
xp:
	if 0 <= amx {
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
	bcD = m.Env.PyObject_SetItem(m, c, amw, eC)
	a = m.M
	amx = bcD
	goto xp
xq:
	amy = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < amy {
		goto nT
	}
	amz = amy + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = amz
	if amz != 0 {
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
	amA = m.G1
	bcE = *(*int32)(unsafe.Add(a, uint32(amA)+uint32(_consts[249])))
	bcF = *(*int32)(unsafe.Add(a, uint32(amA)+uint32(_consts[64])))
	bcG = m.Env.PyDict_SetItem(m, c9, bcE, bcF)
	a = m.M
	if bcG < 0 {
		goto nU
	}
	amB = m.G1
	bcH = *(*int32)(unsafe.Add(a, uint32(amB)+uint32(_consts[250])))
	bcI = *(*int32)(unsafe.Add(a, uint32(amB)+uint32(_consts[82])))
	bcJ = m.Env.PyDict_SetItem(m, c9, bcH, bcI)
	a = m.M
	if bcJ < 0 {
		goto nU
	}
	uf = m.G1
	amC = 0
	bcK = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[492])))
	bcL = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[253])))
	bcM = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[1])))
	bcN = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[493])))
	eD = Fn5688(m, uf+850304, amC, bcK, amC, bcL, bcM, bcN)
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
	bcO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eD)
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
	bcP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bcQ = m.G16
	bcR = m.G1
	amD = *(*int32)(unsafe.Add(a, uint32(bcR)+uint32(_consts[494])))
	if bcP != bcQ {
		goto xs
	}
	bcS = m.Env.PyDict_SetItem(m, c, amD, eD)
	a = m.M
	amE = bcS
xt:
	amF = 0
	if amF <= amE {
		goto xu
	}
	aU = eD
	aV = amF
	aW = 790
	goto s
xs:
	bcT = m.Env.PyObject_SetItem(m, c, amD, eD)
	a = m.M
	amE = bcT
	goto xt
xu:
	amG = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < amG {
		goto nV
	}
	amH = amG + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = amH
	if amH != 0 {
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
	amI = m.G1
	bcU = *(*int32)(unsafe.Add(a, uint32(amI)+uint32(_consts[255])))
	bcV = *(*int32)(unsafe.Add(a, uint32(amI)+uint32(_consts[82])))
	bcW = m.Env.PyDict_SetItem(m, da, bcU, bcV)
	a = m.M
	if bcW < 0 {
		goto au
	}
	amJ = m.G1
	bcX = *(*int32)(unsafe.Add(a, uint32(amJ)+uint32(_consts[495])))
	bcY = *(*int32)(unsafe.Add(a, uint32(amJ)+uint32(_consts[496])))
	bcZ = m.Env.PyDict_SetItem(m, da, bcX, bcY)
	a = m.M
	if bcZ < 0 {
		goto au
	}
	amK = m.G1
	bc0 = *(*int32)(unsafe.Add(a, uint32(amK)+uint32(_consts[250])))
	bc1 = *(*int32)(unsafe.Add(a, uint32(amK)+uint32(_consts[82])))
	bc2 = m.Env.PyDict_SetItem(m, da, bc0, bc1)
	a = m.M
	if bc2 < 0 {
		goto au
	}
	uh = m.G1
	Ep = 0
	bc3 = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[497])))
	bc4 = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[253])))
	bc5 = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[1])))
	bc6 = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[498])))
	eE = Fn5688(m, uh+850320, Ep, bc3, Ep, bc4, bc5, bc6)
	a = m.M
	if eE == Ep {
		goto au
	}
	bc7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eE)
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
	bc8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc9 = m.G16
	bda = m.G1
	amL = *(*int32)(unsafe.Add(a, uint32(bda)+uint32(_consts[499])))
	if bc8 != bc9 {
		goto xv
	}
	bdb = m.Env.PyDict_SetItem(m, c, amL, eE)
	a = m.M
	amM = bdb
xw:
	if 0 <= amM {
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
	bdc = m.Env.PyObject_SetItem(m, c, amL, eE)
	a = m.M
	amM = bdc
	goto xw
xx:
	amN = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < amN {
		goto nW
	}
	amO = amN + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = amO
	if amO != 0 {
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
	amP = m.G1
	bdd = *(*int32)(unsafe.Add(a, uint32(amP)+uint32(_consts[255])))
	bde = *(*int32)(unsafe.Add(a, uint32(amP)+uint32(_consts[82])))
	bdf = m.Env.PyDict_SetItem(m, db, bdd, bde)
	a = m.M
	if bdf < 0 {
		goto nX
	}
	amQ = m.G1
	bdg = *(*int32)(unsafe.Add(a, uint32(amQ)+uint32(_consts[250])))
	bdh = *(*int32)(unsafe.Add(a, uint32(amQ)+uint32(_consts[82])))
	bdi = m.Env.PyDict_SetItem(m, db, bdg, bdh)
	a = m.M
	if bdi < 0 {
		goto nX
	}
	uj = m.G1
	amR = 0
	bdj = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[500])))
	bdk = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[253])))
	bdl = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[1])))
	bdm = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[501])))
	eF = Fn5688(m, uj+850336, amR, bdj, amR, bdk, bdl, bdm)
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
	bdn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eF)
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
	bdo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bdp = m.G16
	bdq = m.G1
	amS = *(*int32)(unsafe.Add(a, uint32(bdq)+uint32(_consts[502])))
	if bdo != bdp {
		goto xz
	}
	bdr = m.Env.PyDict_SetItem(m, c, amS, eF)
	a = m.M
	amT = bdr
xA:
	amU = 0
	if amU <= amT {
		goto xB
	}
	aU = eF
	aV = amU
	aW = 820
	goto s
xz:
	bds = m.Env.PyObject_SetItem(m, c, amS, eF)
	a = m.M
	amT = bds
	goto xA
xB:
	amV = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < amV {
		goto nY
	}
	amW = amV + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = amW
	if amW != 0 {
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
	amX = m.G1
	bdt = *(*int32)(unsafe.Add(a, uint32(amX)+uint32(_consts[503])))
	bdu = *(*int32)(unsafe.Add(a, uint32(amX)+uint32(_consts[82])))
	bdv = m.Env.PyDict_SetItem(m, dc, bdt, bdu)
	a = m.M
	if bdv < 0 {
		goto av
	}
	amY = m.G1
	bdw = *(*int32)(unsafe.Add(a, uint32(amY)+uint32(_consts[504])))
	bdx = *(*int32)(unsafe.Add(a, uint32(amY)+uint32(_consts[505])))
	bdy = m.Env.PyDict_SetItem(m, dc, bdw, bdx)
	a = m.M
	if bdy < 0 {
		goto av
	}
	amZ = m.G1
	bdz = *(*int32)(unsafe.Add(a, uint32(amZ)+uint32(_consts[250])))
	bdA = *(*int32)(unsafe.Add(a, uint32(amZ)+uint32(_consts[284])))
	bdB = m.Env.PyDict_SetItem(m, dc, bdz, bdA)
	a = m.M
	if bdB < 0 {
		goto av
	}
	ul = m.G1
	Eq = 0
	bdC = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[506])))
	bdD = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[253])))
	bdE = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[1])))
	bdF = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[507])))
	eG = Fn5688(m, ul+850352, Eq, bdC, Eq, bdD, bdE, bdF)
	a = m.M
	if eG == Eq {
		goto av
	}
	bdG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eG)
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
	bdH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bdI = m.G16
	bdJ = m.G1
	am0 = *(*int32)(unsafe.Add(a, uint32(bdJ)+uint32(_consts[508])))
	if bdH != bdI {
		goto xC
	}
	bdK = m.Env.PyDict_SetItem(m, c, am0, eG)
	a = m.M
	am1 = bdK
xD:
	if 0 <= am1 {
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
	bdL = m.Env.PyObject_SetItem(m, c, am0, eG)
	a = m.M
	am1 = bdL
	goto xD
xE:
	am2 = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < am2 {
		goto nZ
	}
	am3 = am2 + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = am3
	if am3 != 0 {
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
	am4 = m.G1
	bdM = *(*int32)(unsafe.Add(a, uint32(am4)+uint32(_consts[249])))
	bdN = *(*int32)(unsafe.Add(a, uint32(am4)+uint32(_consts[64])))
	bdO = m.Env.PyDict_SetItem(m, dd, bdM, bdN)
	a = m.M
	if bdO < 0 {
		goto n0
	}
	am5 = m.G1
	bdP = *(*int32)(unsafe.Add(a, uint32(am5)+uint32(_consts[250])))
	bdQ = *(*int32)(unsafe.Add(a, uint32(am5)+uint32(_consts[292])))
	bdR = m.Env.PyDict_SetItem(m, dd, bdP, bdQ)
	a = m.M
	if bdR < 0 {
		goto n0
	}
	un = m.G1
	am6 = 0
	bdS = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[509])))
	bdT = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[253])))
	bdU = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[1])))
	bdV = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[510])))
	eH = Fn5688(m, un+850368, am6, bdS, am6, bdT, bdU, bdV)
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
	bdW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eH)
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
	bdX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bdY = m.G16
	bdZ = m.G1
	am7 = *(*int32)(unsafe.Add(a, uint32(bdZ)+uint32(_consts[511])))
	if bdX != bdY {
		goto xG
	}
	bd0 = m.Env.PyDict_SetItem(m, c, am7, eH)
	a = m.M
	am8 = bd0
xH:
	am9 = 0
	if am9 <= am8 {
		goto xI
	}
	aU = eH
	aV = am9
	aW = 834
	goto s
xG:
	bd1 = m.Env.PyObject_SetItem(m, c, am7, eH)
	a = m.M
	am8 = bd1
	goto xH
xI:
	ana = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < ana {
		goto n1
	}
	anb = ana + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = anb
	if anb != 0 {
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
	anc = m.G1
	bd2 = *(*int32)(unsafe.Add(a, uint32(anc)+uint32(_consts[512])))
	bd3 = *(*int32)(unsafe.Add(a, uint32(anc)+uint32(_consts[513])))
	bd4 = m.Env.PyDict_SetItem(m, eI, bd2, bd3)
	a = m.M
	if bd4 < 0 {
		goto bN
	}
	and = m.G1
	bd5 = *(*int32)(unsafe.Add(a, uint32(and)+uint32(_consts[250])))
	bd6 = *(*int32)(unsafe.Add(a, uint32(and)+uint32(_consts[292])))
	bd7 = m.Env.PyDict_SetItem(m, eI, bd5, bd6)
	a = m.M
	if bd7 < 0 {
		goto bN
	}
	up = m.G1
	Er = 0
	bd8 = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[514])))
	bd9 = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[253])))
	bea = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[1])))
	beb = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[515])))
	eJ = Fn5688(m, up+850384, Er, bd8, Er, bd9, bea, beb)
	a = m.M
	if eJ == Er {
		goto bN
	}
	bec = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eJ)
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
	bed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bee = m.G16
	bef = m.G1
	ane = *(*int32)(unsafe.Add(a, uint32(bef)+uint32(_consts[516])))
	if bed != bee {
		goto xJ
	}
	beg = m.Env.PyDict_SetItem(m, c, ane, eJ)
	a = m.M
	anf = beg
xK:
	if 0 <= anf {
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
	beh = m.Env.PyObject_SetItem(m, c, ane, eJ)
	a = m.M
	anf = beh
	goto xK
xL:
	ang = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < ang {
		goto n2
	}
	anh = ang + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = anh
	if anh != 0 {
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
	ani = m.G1
	bei = *(*int32)(unsafe.Add(a, uint32(ani)+uint32(_consts[249])))
	bej = *(*int32)(unsafe.Add(a, uint32(ani)+uint32(_consts[64])))
	bek = m.Env.PyDict_SetItem(m, de, bei, bej)
	a = m.M
	if bek < 0 {
		goto n3
	}
	anj = m.G1
	bel = *(*int32)(unsafe.Add(a, uint32(anj)+uint32(_consts[250])))
	bem = *(*int32)(unsafe.Add(a, uint32(anj)+uint32(_consts[64])))
	ben = m.Env.PyDict_SetItem(m, de, bel, bem)
	a = m.M
	if ben < 0 {
		goto n3
	}
	ur = m.G1
	ank = 0
	beo = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[517])))
	bep = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[253])))
	beq = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[1])))
	ber = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[518])))
	eK = Fn5688(m, ur+850400, ank, beo, ank, bep, beq, ber)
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
	bes = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eK)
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
	bet = *(*int32)(unsafe.Add(a, uint32(c)+4))
	beu = m.G16
	bev = m.G1
	anl = *(*int32)(unsafe.Add(a, uint32(bev)+uint32(_consts[519])))
	if bet != beu {
		goto xN
	}
	bew = m.Env.PyDict_SetItem(m, c, anl, eK)
	a = m.M
	anm = bew
xO:
	ann = 0
	if ann <= anm {
		goto xP
	}
	aU = eK
	aV = ann
	aW = 1025
	goto s
xN:
	bex = m.Env.PyObject_SetItem(m, c, anl, eK)
	a = m.M
	anm = bex
	goto xO
xP:
	ano = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < ano {
		goto n4
	}
	anp = ano + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = anp
	if anp != 0 {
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
	anq = m.G1
	bey = *(*int32)(unsafe.Add(a, uint32(anq)+uint32(_consts[249])))
	bez = *(*int32)(unsafe.Add(a, uint32(anq)+uint32(_consts[64])))
	beA = m.Env.PyDict_SetItem(m, df, bey, bez)
	a = m.M
	if beA < 0 {
		goto aw
	}
	anr = m.G1
	beB = *(*int32)(unsafe.Add(a, uint32(anr)+uint32(_consts[520])))
	beC = *(*int32)(unsafe.Add(a, uint32(anr)+uint32(_consts[64])))
	beD = m.Env.PyDict_SetItem(m, df, beB, beC)
	a = m.M
	if beD < 0 {
		goto aw
	}
	ans = m.G1
	beE = *(*int32)(unsafe.Add(a, uint32(ans)+uint32(_consts[250])))
	beF = *(*int32)(unsafe.Add(a, uint32(ans)+uint32(_consts[521])))
	beG = m.Env.PyDict_SetItem(m, df, beE, beF)
	a = m.M
	if beG < 0 {
		goto aw
	}
	ut = m.G1
	Es = 0
	beH = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[522])))
	beI = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[253])))
	beJ = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[1])))
	beK = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[523])))
	eL = Fn5688(m, ut+850416, Es, beH, Es, beI, beJ, beK)
	a = m.M
	if eL == Es {
		goto aw
	}
	beL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eL)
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
	beM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	beN = m.G16
	beO = m.G1
	ant = *(*int32)(unsafe.Add(a, uint32(beO)+uint32(_consts[524])))
	if beM != beN {
		goto xQ
	}
	beP = m.Env.PyDict_SetItem(m, c, ant, eL)
	a = m.M
	anu = beP
xR:
	if 0 <= anu {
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
	beQ = m.Env.PyObject_SetItem(m, c, ant, eL)
	a = m.M
	anu = beQ
	goto xR
xS:
	anv = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < anv {
		goto n5
	}
	anw = anv + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = anw
	if anw != 0 {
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
	anx = m.G1
	beR = *(*int32)(unsafe.Add(a, uint32(anx)+uint32(_consts[249])))
	beS = *(*int32)(unsafe.Add(a, uint32(anx)+uint32(_consts[64])))
	beT = m.Env.PyDict_SetItem(m, dg, beR, beS)
	a = m.M
	if beT < 0 {
		goto n6
	}
	anz = m.G1
	beU = *(*int32)(unsafe.Add(a, uint32(anz)+uint32(_consts[250])))
	beV = *(*int32)(unsafe.Add(a, uint32(anz)+uint32(_consts[64])))
	beW = m.Env.PyDict_SetItem(m, dg, beU, beV)
	a = m.M
	if beW < 0 {
		goto n6
	}
	uv = m.G1
	anA = 0
	beX = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[525])))
	beY = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[253])))
	beZ = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[1])))
	be0 = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[526])))
	eM = Fn5688(m, uv+850432, anA, beX, anA, beY, beZ, be0)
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
	be1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eM)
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
	be2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be3 = m.G16
	be4 = m.G1
	anB = *(*int32)(unsafe.Add(a, uint32(be4)+uint32(_consts[527])))
	if be2 != be3 {
		goto xU
	}
	be5 = m.Env.PyDict_SetItem(m, c, anB, eM)
	a = m.M
	anC = be5
xV:
	anD = 0
	if anD <= anC {
		goto xW
	}
	aU = eM
	aV = anD
	aW = 1087
	goto s
xU:
	be6 = m.Env.PyObject_SetItem(m, c, anB, eM)
	a = m.M
	anC = be6
	goto xV
xW:
	anE = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < anE {
		goto n7
	}
	anF = anE + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = anF
	if anF != 0 {
		goto n7
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
n7:
	be7 = m.G1
	be8 = *(*int32)(unsafe.Add(a, uint32(be7)+uint32(_consts[71])))
	lF = Fn5681(m, be8)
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
	anG = m.G1
	be9 = *(*int32)(unsafe.Add(a, uint32(anG)+uint32(_consts[249])))
	bfa = *(*int32)(unsafe.Add(a, uint32(anG)+uint32(_consts[64])))
	bfb = m.Env.PyDict_SetItem(m, dh, be9, bfa)
	a = m.M
	if bfb < 0 {
		goto ax
	}
	anH = m.G1
	bfc = *(*int32)(unsafe.Add(a, uint32(anH)+uint32(_consts[528])))
	bfd = *(*int32)(unsafe.Add(a, uint32(anH)+uint32(_consts[529])))
	bfe = m.Env.PyDict_SetItem(m, dh, bfc, bfd)
	a = m.M
	if bfe < 0 {
		goto ax
	}
	anI = m.G1
	bff = *(*int32)(unsafe.Add(a, uint32(anI)+uint32(_consts[250])))
	bfg = *(*int32)(unsafe.Add(a, uint32(anI)+uint32(_consts[530])))
	bfh = m.Env.PyDict_SetItem(m, dh, bff, bfg)
	a = m.M
	if bfh < 0 {
		goto ax
	}
	ux = m.G1
	Et = 0
	bfi = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[531])))
	bfj = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[253])))
	bfk = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[1])))
	bfl = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[532])))
	lG = Fn5688(m, ux+850448, Et, bfi, Et, bfj, bfk, bfl)
	a = m.M
	if lG == Et {
		goto ax
	}
	bfm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lG)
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
	lH = Fn5687(m, lF, b+52, -2147483647)
	a = m.M
	anJ = *(*int32)(unsafe.Add(a, uint32(lG)))
	if 1073741823 < anJ {
		goto n8
	}
	anK = anJ + -1
	*(*int32)(unsafe.Add(a, uint32(lG))) = anK
	if anK != 0 {
		goto n8
	}
	m.Env.X_Py_Dealloc(m, lG)
	a = m.M
n8:
	anL = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < anL {
		goto n9
	}
	anM = anL + -1
	*(*int32)(unsafe.Add(a, uint32(lF))) = anM
	if anM != 0 {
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
	bfn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bfo = m.G16
	bfp = m.G1
	anN = *(*int32)(unsafe.Add(a, uint32(bfp)+uint32(_consts[533])))
	if bfn != bfo {
		goto xY
	}
	bfq = m.Env.PyDict_SetItem(m, c, anN, lH)
	a = m.M
	anO = bfq
xZ:
	anP = 0
	if anP <= anO {
		goto x0
	}
	aU = lH
	aV = anP
	aW = 1109
	goto s
xY:
	bfr = m.Env.PyObject_SetItem(m, c, anN, lH)
	a = m.M
	anO = bfr
	goto xZ
x0:
	anQ = *(*int32)(unsafe.Add(a, uint32(lH)))
	if 1073741823 < anQ {
		goto oa
	}
	anR = anQ + -1
	*(*int32)(unsafe.Add(a, uint32(lH))) = anR
	if anR != 0 {
		goto oa
	}
	m.Env.X_Py_Dealloc(m, lH)
	a = m.M
oa:
	bfs = m.G1
	bft = *(*int32)(unsafe.Add(a, uint32(bfs)+uint32(_consts[71])))
	qy = Fn5681(m, bft)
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
	anS = 0
	axo = anS
	axp = anS
	axq = 1112
x2:
	axr = 0
	f = e
	g = b
	h = axo
	i = qy
	j = axr
	k = d
	l = c
	n = axp
	o = axq
	p = axr
	goto a
x1:
	anT = m.G1
	bfu = *(*int32)(unsafe.Add(a, uint32(anT)+uint32(_consts[249])))
	bfv = *(*int32)(unsafe.Add(a, uint32(anT)+uint32(_consts[64])))
	bfw = m.Env.PyDict_SetItem(m, eN, bfu, bfv)
	a = m.M
	if bfw < 0 {
		goto bT
	}
	anU = m.G1
	bfx = *(*int32)(unsafe.Add(a, uint32(anU)+uint32(_consts[250])))
	bfy = *(*int32)(unsafe.Add(a, uint32(anU)+uint32(_consts[534])))
	bfz = m.Env.PyDict_SetItem(m, eN, bfx, bfy)
	a = m.M
	if bfz < 0 {
		goto bT
	}
	uz = m.G1
	Eu = 0
	bfA = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[531])))
	bfB = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[253])))
	bfC = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[1])))
	bfD = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[535])))
	lI = Fn5688(m, uz+850464, Eu, bfA, Eu, bfB, bfC, bfD)
	a = m.M
	if lI == Eu {
		goto bT
	}
	bfE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lI)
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
	lJ = Fn5687(m, qy, b+52, -2147483647)
	a = m.M
	anV = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < anV {
		goto ob
	}
	anW = anV + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = anW
	if anW != 0 {
		goto ob
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
ob:
	anX = *(*int32)(unsafe.Add(a, uint32(qy)))
	if 1073741823 < anX {
		goto oc
	}
	anY = anX + -1
	*(*int32)(unsafe.Add(a, uint32(qy))) = anY
	if anY != 0 {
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
	axo = 0
	axp = eN
	axq = 1112
	goto x2
x3:
	bfF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bfG = m.G16
	bfH = m.G1
	anZ = *(*int32)(unsafe.Add(a, uint32(bfH)+uint32(_consts[533])))
	if bfF != bfG {
		goto x4
	}
	bfI = m.Env.PyDict_SetItem(m, c, anZ, lJ)
	a = m.M
	an0 = bfI
x5:
	an1 = 0
	if an1 <= an0 {
		goto x6
	}
	aU = lJ
	aV = an1
	aW = 1112
	goto s
x4:
	bfJ = m.Env.PyObject_SetItem(m, c, anZ, lJ)
	a = m.M
	an0 = bfJ
	goto x5
x6:
	an2 = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < an2 {
		goto od
	}
	an3 = an2 + -1
	*(*int32)(unsafe.Add(a, uint32(lJ))) = an3
	if an3 != 0 {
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
	an4 = m.G1
	bfK = *(*int32)(unsafe.Add(a, uint32(an4)+uint32(_consts[249])))
	bfL = *(*int32)(unsafe.Add(a, uint32(an4)+uint32(_consts[64])))
	bfM = m.Env.PyDict_SetItem(m, di, bfK, bfL)
	a = m.M
	if bfM < 0 {
		goto ay
	}
	an5 = m.G1
	bfN = *(*int32)(unsafe.Add(a, uint32(an5)+uint32(_consts[528])))
	bfO = *(*int32)(unsafe.Add(a, uint32(an5)+uint32(_consts[251])))
	bfP = m.Env.PyDict_SetItem(m, di, bfN, bfO)
	a = m.M
	if bfP < 0 {
		goto ay
	}
	an6 = m.G1
	bfQ = *(*int32)(unsafe.Add(a, uint32(an6)+uint32(_consts[250])))
	bfR = *(*int32)(unsafe.Add(a, uint32(an6)+uint32(_consts[534])))
	bfS = m.Env.PyDict_SetItem(m, di, bfQ, bfR)
	a = m.M
	if bfS < 0 {
		goto ay
	}
	uB = m.G1
	Ev = 0
	bfT = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[531])))
	bfU = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[253])))
	bfV = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[1])))
	bfW = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[536])))
	dj = Fn5688(m, uB+850480, Ev, bfT, Ev, bfU, bfV, bfW)
	a = m.M
	if dj == Ev {
		goto ay
	}
	bfX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dj)
	a = m.M
	bfY = m.G1
	Ew = *(*int32)(unsafe.Add(a, uint32(bfY)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(dj)+64)) = Ew
	an7 = *(*int32)(unsafe.Add(a, uint32(Ew)))
	if 1073741823 < an7 {
		goto x7
	}
	*(*int32)(unsafe.Add(a, uint32(Ew))) = an7 + 1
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
	bfZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf0 = m.G16
	bf1 = m.G1
	an8 = *(*int32)(unsafe.Add(a, uint32(bf1)+uint32(_consts[533])))
	if bfZ != bf0 {
		goto x8
	}
	bf2 = m.Env.PyDict_SetItem(m, c, an8, dj)
	a = m.M
	an9 = bf2
x9:
	if 0 <= an9 {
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
	bf3 = m.Env.PyObject_SetItem(m, c, an8, dj)
	a = m.M
	an9 = bf3
	goto x9
ya:
	aoa = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < aoa {
		goto oe
	}
	aob = aoa + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = aob
	if aob != 0 {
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
	aoc = m.G1
	bf4 = *(*int32)(unsafe.Add(a, uint32(aoc)+uint32(_consts[249])))
	bf5 = *(*int32)(unsafe.Add(a, uint32(aoc)+uint32(_consts[64])))
	bf6 = m.Env.PyDict_SetItem(m, dk, bf4, bf5)
	a = m.M
	if bf6 < 0 {
		goto of
	}
	aod = m.G1
	bf7 = *(*int32)(unsafe.Add(a, uint32(aod)+uint32(_consts[250])))
	bf8 = *(*int32)(unsafe.Add(a, uint32(aod)+uint32(_consts[64])))
	bf9 = m.Env.PyDict_SetItem(m, dk, bf7, bf8)
	a = m.M
	if bf9 < 0 {
		goto of
	}
	uD = m.G1
	aoe = 0
	bga = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[538])))
	bgb = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[253])))
	bgc = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[1])))
	bgd = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[539])))
	eO = Fn5688(m, uD+850496, aoe, bga, aoe, bgb, bgc, bgd)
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
	bge = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eO)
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
	bgf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bgg = m.G16
	bgh = m.G1
	aof = *(*int32)(unsafe.Add(a, uint32(bgh)+uint32(_consts[540])))
	if bgf != bgg {
		goto yc
	}
	bgi = m.Env.PyDict_SetItem(m, c, aof, eO)
	a = m.M
	aog = bgi
yd:
	aoh = 0
	if aoh <= aog {
		goto ye
	}
	aU = eO
	aV = aoh
	aW = 1129
	goto s
yc:
	bgj = m.Env.PyObject_SetItem(m, c, aof, eO)
	a = m.M
	aog = bgj
	goto yd
ye:
	aoi = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < aoi {
		goto og
	}
	aoj = aoi + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = aoj
	if aoj != 0 {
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
	aok = m.G1
	bgk = *(*int32)(unsafe.Add(a, uint32(aok)+uint32(_consts[249])))
	bgl = *(*int32)(unsafe.Add(a, uint32(aok)+uint32(_consts[64])))
	bgm = m.Env.PyDict_SetItem(m, eP, bgk, bgl)
	a = m.M
	if bgm < 0 {
		goto bX
	}
	aol = m.G1
	bgn = *(*int32)(unsafe.Add(a, uint32(aol)+uint32(_consts[250])))
	bgo = *(*int32)(unsafe.Add(a, uint32(aol)+uint32(_consts[541])))
	bgp = m.Env.PyDict_SetItem(m, eP, bgn, bgo)
	a = m.M
	if bgp < 0 {
		goto bX
	}
	uF = m.G1
	Ex = 0
	bgq = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[542])))
	bgr = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[253])))
	bgs = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[1])))
	bgt = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[543])))
	eQ = Fn5688(m, uF+850512, Ex, bgq, Ex, bgr, bgs, bgt)
	a = m.M
	if eQ == Ex {
		goto bX
	}
	bgu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eQ)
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
	bgv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bgw = m.G16
	bgx = m.G1
	aom = *(*int32)(unsafe.Add(a, uint32(bgx)+uint32(_consts[544])))
	if bgv != bgw {
		goto yf
	}
	bgy = m.Env.PyDict_SetItem(m, c, aom, eQ)
	a = m.M
	aon = bgy
yg:
	if 0 <= aon {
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
	bgz = m.Env.PyObject_SetItem(m, c, aom, eQ)
	a = m.M
	aon = bgz
	goto yg
yh:
	aoo = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < aoo {
		goto oh
	}
	aop = aoo + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = aop
	if aop != 0 {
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
	aoq = m.G1
	bgA = *(*int32)(unsafe.Add(a, uint32(aoq)+uint32(_consts[249])))
	bgB = *(*int32)(unsafe.Add(a, uint32(aoq)+uint32(_consts[64])))
	bgC = m.Env.PyDict_SetItem(m, bS, bgA, bgB)
	a = m.M
	if bgC < 0 {
		goto bZ
	}
	aor = m.G1
	bgD = *(*int32)(unsafe.Add(a, uint32(aor)+uint32(_consts[545])))
	bgE = *(*int32)(unsafe.Add(a, uint32(aor)+uint32(_consts[546])))
	bgF = m.Env.PyDict_SetItem(m, bS, bgD, bgE)
	a = m.M
	if bgF < 0 {
		goto bZ
	}
	aos = m.G1
	bgG = *(*int32)(unsafe.Add(a, uint32(aos)+uint32(_consts[250])))
	bgH = *(*int32)(unsafe.Add(a, uint32(aos)+uint32(_consts[292])))
	bgI = m.Env.PyDict_SetItem(m, bS, bgG, bgH)
	a = m.M
	if bgI < 0 {
		goto bZ
	}
	uH = m.G1
	aot = 0
	bgJ = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[547])))
	bgK = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[253])))
	bgL = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[1])))
	bgM = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[548])))
	bC = Fn5688(m, uH+850528, aot, bgJ, aot, bgK, bgL, bgM)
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
	bgN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	bgO = m.G1
	bgP = *(*int32)(unsafe.Add(a, uint32(bgO)+uint32(_consts[549])))
	aou = 0
	aov = m.Env.PyObject_CallObject(m, bgP, aou)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+56)) = aov
	if aov == aou {
		goto oi
	}
	bgQ = m.G1
	bgR = *(*int32)(unsafe.Add(a, uint32(bgQ)+uint32(_consts[261])))
	aow = Fn5681(m, bgR)
	a = m.M
	if aow == 0 {
		goto oi
	}
	*(*int32)(unsafe.Add(a, uint32(bC)+76)) = bS
	bgS = *(*int32)(unsafe.Add(a, uint32(bC)+56))
	*(*int32)(unsafe.Add(a, uint32(bgS)+8)) = aow
	bgT = m.G2
	*(*int32)(unsafe.Add(a, uint32(bC)+72)) = bgT + 2983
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
	bgU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bgV = m.G16
	bgW = m.G1
	aox = *(*int32)(unsafe.Add(a, uint32(bgW)+uint32(_consts[550])))
	if bgU != bgV {
		goto yj
	}
	bgX = m.Env.PyDict_SetItem(m, c, aox, bC)
	a = m.M
	aoy = bgX
yk:
	if 0 <= aoy {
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
	bgY = m.Env.PyObject_SetItem(m, c, aox, bC)
	a = m.M
	aoy = bgY
	goto yk
yl:
	aoz = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < aoz {
		goto oj
	}
	aoA = aoz + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = aoA
	if aoA != 0 {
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
	aoB = m.G1
	bgZ = *(*int32)(unsafe.Add(a, uint32(aoB)+uint32(_consts[249])))
	bg0 = *(*int32)(unsafe.Add(a, uint32(aoB)+uint32(_consts[64])))
	bg1 = m.Env.PyDict_SetItem(m, dl, bgZ, bg0)
	a = m.M
	if bg1 < 0 {
		goto az
	}
	aoC = m.G1
	bg2 = *(*int32)(unsafe.Add(a, uint32(aoC)+uint32(_consts[545])))
	bg3 = *(*int32)(unsafe.Add(a, uint32(aoC)+uint32(_consts[64])))
	bg4 = m.Env.PyDict_SetItem(m, dl, bg2, bg3)
	a = m.M
	if bg4 < 0 {
		goto az
	}
	aoD = m.G1
	bg5 = *(*int32)(unsafe.Add(a, uint32(aoD)+uint32(_consts[250])))
	bg6 = *(*int32)(unsafe.Add(a, uint32(aoD)+uint32(_consts[292])))
	bg7 = m.Env.PyDict_SetItem(m, dl, bg5, bg6)
	a = m.M
	if bg7 < 0 {
		goto az
	}
	uJ = m.G1
	Ey = 0
	bg8 = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[551])))
	bg9 = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[253])))
	bha = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[1])))
	bhb = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[552])))
	eR = Fn5688(m, uJ+850544, Ey, bg8, Ey, bg9, bha, bhb)
	a = m.M
	if eR == Ey {
		goto az
	}
	bhc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eR)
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
	bhd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bhe = m.G16
	bhf = m.G1
	aoE = *(*int32)(unsafe.Add(a, uint32(bhf)+uint32(_consts[553])))
	if bhd != bhe {
		goto ym
	}
	bhg = m.Env.PyDict_SetItem(m, c, aoE, eR)
	a = m.M
	aoF = bhg
yn:
	if 0 <= aoF {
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
	bhh = m.Env.PyObject_SetItem(m, c, aoE, eR)
	a = m.M
	aoF = bhh
	goto yn
yo:
	aoG = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < aoG {
		goto ok
	}
	aoH = aoG + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = aoH
	if aoH != 0 {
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
	aoI = m.G1
	bhi = *(*int32)(unsafe.Add(a, uint32(aoI)+uint32(_consts[249])))
	bhj = *(*int32)(unsafe.Add(a, uint32(aoI)+uint32(_consts[64])))
	bhk = m.Env.PyDict_SetItem(m, cj, bhi, bhj)
	a = m.M
	if bhk < 0 {
		goto b2
	}
	aoJ = m.G1
	bhl = *(*int32)(unsafe.Add(a, uint32(aoJ)+uint32(_consts[545])))
	bhm = *(*int32)(unsafe.Add(a, uint32(aoJ)+uint32(_consts[64])))
	bhn = m.Env.PyDict_SetItem(m, cj, bhl, bhm)
	a = m.M
	if bhn < 0 {
		goto b2
	}
	aoK = m.G1
	bho = *(*int32)(unsafe.Add(a, uint32(aoK)+uint32(_consts[250])))
	bhp = *(*int32)(unsafe.Add(a, uint32(aoK)+uint32(_consts[82])))
	bhq = m.Env.PyDict_SetItem(m, cj, bho, bhp)
	a = m.M
	if bhq < 0 {
		goto b2
	}
	uL = m.G1
	aoL = 0
	bhr = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[554])))
	bhs = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[253])))
	bht = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[1])))
	bhu = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[555])))
	eS = Fn5688(m, uL+850560, aoL, bhr, aoL, bhs, bht, bhu)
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
	bhv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eS)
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
	bhw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bhx = m.G16
	bhy = m.G1
	aoM = *(*int32)(unsafe.Add(a, uint32(bhy)+uint32(_consts[556])))
	if bhw != bhx {
		goto yq
	}
	bhz = m.Env.PyDict_SetItem(m, c, aoM, eS)
	a = m.M
	aoN = bhz
yr:
	aoO = 0
	if aoO <= aoN {
		goto ys
	}
	aU = eS
	aV = aoO
	aW = 1246
	goto s
yq:
	bhA = m.Env.PyObject_SetItem(m, c, aoM, eS)
	a = m.M
	aoN = bhA
	goto yr
ys:
	aoP = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < aoP {
		goto ol
	}
	aoQ = aoP + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = aoQ
	if aoQ != 0 {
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
	bhB = m.G1
	bhC = *(*int32)(unsafe.Add(a, uint32(bhB)+uint32(_consts[528])))
	bhD = m.G18
	bhE = m.Env.PyDict_SetItem(m, dm, bhC, bhD)
	a = m.M
	if bhE < 0 {
		goto om
	}
	bD = m.Env.PyDict_New(m)
	a = m.M
	if bD == 0 {
		goto om
	}
	aoR = m.G1
	bhF = *(*int32)(unsafe.Add(a, uint32(aoR)+uint32(_consts[557])))
	bhG = *(*int32)(unsafe.Add(a, uint32(aoR)+uint32(_consts[278])))
	bhH = m.Env.PyDict_SetItem(m, bD, bhF, bhG)
	a = m.M
	if bhH < 0 {
		goto M
	}
	aoS = m.G1
	bhI = *(*int32)(unsafe.Add(a, uint32(aoS)+uint32(_consts[558])))
	bhJ = *(*int32)(unsafe.Add(a, uint32(aoS)+uint32(_consts[73])))
	bhK = m.Env.PyDict_SetItem(m, bD, bhI, bhJ)
	a = m.M
	if bhK < 0 {
		goto M
	}
	aoT = m.G1
	bhL = *(*int32)(unsafe.Add(a, uint32(aoT)+uint32(_consts[281])))
	bhM = *(*int32)(unsafe.Add(a, uint32(aoT)+uint32(_consts[559])))
	bhN = m.Env.PyDict_SetItem(m, bD, bhL, bhM)
	a = m.M
	if bhN < 0 {
		goto M
	}
	aoU = m.G1
	bhO = *(*int32)(unsafe.Add(a, uint32(aoU)+uint32(_consts[528])))
	bhP = *(*int32)(unsafe.Add(a, uint32(aoU)+uint32(_consts[251])))
	bhQ = m.Env.PyDict_SetItem(m, bD, bhO, bhP)
	a = m.M
	if bhQ < 0 {
		goto M
	}
	aoV = m.G1
	bhR = *(*int32)(unsafe.Add(a, uint32(aoV)+uint32(_consts[250])))
	bhS = *(*int32)(unsafe.Add(a, uint32(aoV)+uint32(_consts[560])))
	bhT = m.Env.PyDict_SetItem(m, bD, bhR, bhS)
	a = m.M
	if bhT < 0 {
		goto M
	}
	uN = m.G1
	Ez = 0
	bhU = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[561])))
	bhV = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[253])))
	bhW = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[1])))
	bhX = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[562])))
	dn = Fn5688(m, uN+850576, Ez, bhU, Ez, bhV, bhW, bhX)
	a = m.M
	if dn == Ez {
		goto M
	}
	bhY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dn)+68)) = dm
	aoW = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aoW {
		goto yt
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = aoW + 1
yt:
	*(*int32)(unsafe.Add(a, uint32(dn)+76)) = bD
	aoX = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aoX {
		goto yu
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = aoX + 1
yu:
	aoY = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aoY {
		goto on
	}
	aoZ = aoY + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = aoZ
	if aoZ != 0 {
		goto on
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
on:
	ao0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ao0 {
		goto oo
	}
	ao1 = ao0 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ao1
	if ao1 != 0 {
		goto oo
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
oo:
	bhZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh0 = m.G16
	bh1 = m.G1
	ao2 = *(*int32)(unsafe.Add(a, uint32(bh1)+uint32(_consts[563])))
	if bhZ != bh0 {
		goto yv
	}
	bh2 = m.Env.PyDict_SetItem(m, c, ao2, dn)
	a = m.M
	ao3 = bh2
yw:
	if 0 <= ao3 {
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
	bh3 = m.Env.PyObject_SetItem(m, c, ao2, dn)
	a = m.M
	ao3 = bh3
	goto yw
yx:
	ao4 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < ao4 {
		goto op
	}
	ao5 = ao4 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = ao5
	if ao5 != 0 {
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
	ao6 = m.G1
	bh4 = *(*int32)(unsafe.Add(a, uint32(ao6)+uint32(_consts[557])))
	bh5 = *(*int32)(unsafe.Add(a, uint32(ao6)+uint32(_consts[278])))
	bh6 = m.Env.PyDict_SetItem(m, ck, bh4, bh5)
	a = m.M
	if bh6 < 0 {
		goto Y
	}
	ao7 = m.G1
	bh7 = *(*int32)(unsafe.Add(a, uint32(ao7)+uint32(_consts[558])))
	bh8 = *(*int32)(unsafe.Add(a, uint32(ao7)+uint32(_consts[73])))
	bh9 = m.Env.PyDict_SetItem(m, ck, bh7, bh8)
	a = m.M
	if bh9 < 0 {
		goto Y
	}
	ao8 = m.G1
	bia = *(*int32)(unsafe.Add(a, uint32(ao8)+uint32(_consts[281])))
	bib = *(*int32)(unsafe.Add(a, uint32(ao8)+uint32(_consts[559])))
	bic = m.Env.PyDict_SetItem(m, ck, bia, bib)
	a = m.M
	if bic < 0 {
		goto Y
	}
	ao9 = m.G1
	bid = *(*int32)(unsafe.Add(a, uint32(ao9)+uint32(_consts[250])))
	bie = *(*int32)(unsafe.Add(a, uint32(ao9)+uint32(_consts[564])))
	bif = m.Env.PyDict_SetItem(m, ck, bid, bie)
	a = m.M
	if bif < 0 {
		goto Y
	}
	uO = m.G1
	EA = 0
	big = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[565])))
	bih = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[253])))
	bii = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[1])))
	bij = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[566])))
	eT = Fn5688(m, uO+850592, EA, big, EA, bih, bii, bij)
	a = m.M
	if eT == EA {
		goto Y
	}
	bik = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eT)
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
	bil = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bim = m.G16
	bin = m.G1
	apa = *(*int32)(unsafe.Add(a, uint32(bin)+uint32(_consts[567])))
	if bil != bim {
		goto yy
	}
	bio = m.Env.PyDict_SetItem(m, c, apa, eT)
	a = m.M
	apb = bio
yz:
	if 0 <= apb {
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
	bip = m.Env.PyObject_SetItem(m, c, apa, eT)
	a = m.M
	apb = bip
	goto yz
yA:
	apc = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < apc {
		goto oq
	}
	apd = apc + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = apd
	if apd != 0 {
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
	ape = m.G1
	biq = *(*int32)(unsafe.Add(a, uint32(ape)+uint32(_consts[557])))
	bir = *(*int32)(unsafe.Add(a, uint32(ape)+uint32(_consts[278])))
	bis = m.Env.PyDict_SetItem(m, bT, biq, bir)
	a = m.M
	if bis < 0 {
		goto aA
	}
	apf = m.G1
	bit = *(*int32)(unsafe.Add(a, uint32(apf)+uint32(_consts[558])))
	biu = *(*int32)(unsafe.Add(a, uint32(apf)+uint32(_consts[73])))
	biv = m.Env.PyDict_SetItem(m, bT, bit, biu)
	a = m.M
	if biv < 0 {
		goto aA
	}
	apg = m.G1
	biw = *(*int32)(unsafe.Add(a, uint32(apg)+uint32(_consts[281])))
	bix = *(*int32)(unsafe.Add(a, uint32(apg)+uint32(_consts[559])))
	biy = m.Env.PyDict_SetItem(m, bT, biw, bix)
	a = m.M
	if biy < 0 {
		goto aA
	}
	aph = m.G1
	biz = *(*int32)(unsafe.Add(a, uint32(aph)+uint32(_consts[250])))
	biA = *(*int32)(unsafe.Add(a, uint32(aph)+uint32(_consts[568])))
	biB = m.Env.PyDict_SetItem(m, bT, biz, biA)
	a = m.M
	if biB < 0 {
		goto aA
	}
	uQ = m.G1
	api = 0
	biC = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[569])))
	biD = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[253])))
	biE = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[1])))
	biF = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[570])))
	eU = Fn5688(m, uQ+850608, api, biC, api, biD, biE, biF)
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
	biG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eU)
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
	biH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	biI = m.G16
	biJ = m.G1
	apj = *(*int32)(unsafe.Add(a, uint32(biJ)+uint32(_consts[571])))
	if biH != biI {
		goto yC
	}
	biK = m.Env.PyDict_SetItem(m, c, apj, eU)
	a = m.M
	apk = biK
yD:
	if 0 <= apk {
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
	biL = m.Env.PyObject_SetItem(m, c, apj, eU)
	a = m.M
	apk = biL
	goto yD
yE:
	apl = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < apl {
		goto or
	}
	apm = apl + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = apm
	if apm != 0 {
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
	apn = m.G1
	biM = *(*int32)(unsafe.Add(a, uint32(apn)+uint32(_consts[557])))
	biN = *(*int32)(unsafe.Add(a, uint32(apn)+uint32(_consts[278])))
	biO = m.Env.PyDict_SetItem(m, cl, biM, biN)
	a = m.M
	if biO < 0 {
		goto Z
	}
	apo = m.G1
	biP = *(*int32)(unsafe.Add(a, uint32(apo)+uint32(_consts[558])))
	biQ = *(*int32)(unsafe.Add(a, uint32(apo)+uint32(_consts[73])))
	biR = m.Env.PyDict_SetItem(m, cl, biP, biQ)
	a = m.M
	if biR < 0 {
		goto Z
	}
	app = m.G1
	biS = *(*int32)(unsafe.Add(a, uint32(app)+uint32(_consts[281])))
	biT = *(*int32)(unsafe.Add(a, uint32(app)+uint32(_consts[559])))
	biU = m.Env.PyDict_SetItem(m, cl, biS, biT)
	a = m.M
	if biU < 0 {
		goto Z
	}
	apq = m.G1
	biV = *(*int32)(unsafe.Add(a, uint32(apq)+uint32(_consts[250])))
	biW = *(*int32)(unsafe.Add(a, uint32(apq)+uint32(_consts[572])))
	biX = m.Env.PyDict_SetItem(m, cl, biV, biW)
	a = m.M
	if biX < 0 {
		goto Z
	}
	uS = m.G1
	EB = 0
	biY = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[573])))
	biZ = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[253])))
	bi0 = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[1])))
	bi1 = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[574])))
	eV = Fn5688(m, uS+850624, EB, biY, EB, biZ, bi0, bi1)
	a = m.M
	if eV == EB {
		goto Z
	}
	bi2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eV)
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
	bi3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi4 = m.G16
	bi5 = m.G1
	apr = *(*int32)(unsafe.Add(a, uint32(bi5)+uint32(_consts[575])))
	if bi3 != bi4 {
		goto yF
	}
	bi6 = m.Env.PyDict_SetItem(m, c, apr, eV)
	a = m.M
	aps = bi6
yG:
	if 0 <= aps {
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
	bi7 = m.Env.PyObject_SetItem(m, c, apr, eV)
	a = m.M
	aps = bi7
	goto yG
yH:
	apt = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < apt {
		goto os
	}
	apu = apt + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = apu
	if apu != 0 {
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
	apv = m.G1
	bi8 = *(*int32)(unsafe.Add(a, uint32(apv)+uint32(_consts[249])))
	bi9 = *(*int32)(unsafe.Add(a, uint32(apv)+uint32(_consts[64])))
	bja = m.Env.PyDict_SetItem(m, do, bi8, bi9)
	a = m.M
	if bja < 0 {
		goto ot
	}
	apw = m.G1
	bjb = *(*int32)(unsafe.Add(a, uint32(apw)+uint32(_consts[250])))
	bjc = *(*int32)(unsafe.Add(a, uint32(apw)+uint32(_consts[82])))
	bjd = m.Env.PyDict_SetItem(m, do, bjb, bjc)
	a = m.M
	if bjd < 0 {
		goto ot
	}
	uU = m.G1
	apx = 0
	bje = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[576])))
	bjf = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[253])))
	bjg = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[1])))
	bjh = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[577])))
	eW = Fn5688(m, uU+850640, apx, bje, apx, bjf, bjg, bjh)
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
	bji = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eW)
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
	bjj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bjk = m.G16
	bjl = m.G1
	apy = *(*int32)(unsafe.Add(a, uint32(bjl)+uint32(_consts[578])))
	if bjj != bjk {
		goto yJ
	}
	bjm = m.Env.PyDict_SetItem(m, c, apy, eW)
	a = m.M
	apz = bjm
yK:
	if 0 <= apz {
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
	bjn = m.Env.PyObject_SetItem(m, c, apy, eW)
	a = m.M
	apz = bjn
	goto yK
yL:
	apA = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < apA {
		goto ou
	}
	apB = apA + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = apB
	if apB != 0 {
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
	apC = m.G1
	bjo = *(*int32)(unsafe.Add(a, uint32(apC)+uint32(_consts[579])))
	bjp = *(*int32)(unsafe.Add(a, uint32(apC)+uint32(_consts[64])))
	bjq = m.Env.PyDict_SetItem(m, eX, bjo, bjp)
	a = m.M
	if bjq < 0 {
		goto b8
	}
	apD = m.G1
	bjr = *(*int32)(unsafe.Add(a, uint32(apD)+uint32(_consts[250])))
	bjs = *(*int32)(unsafe.Add(a, uint32(apD)+uint32(_consts[292])))
	bjt = m.Env.PyDict_SetItem(m, eX, bjr, bjs)
	a = m.M
	if bjt < 0 {
		goto b8
	}
	uW = m.G1
	EC = 0
	bju = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[580])))
	bjv = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[253])))
	bjw = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[1])))
	bjx = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[581])))
	eY = Fn5688(m, uW+850656, EC, bju, EC, bjv, bjw, bjx)
	a = m.M
	if eY == EC {
		goto b8
	}
	bjy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eY)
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
	bjz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bjA = m.G16
	bjB = m.G1
	apE = *(*int32)(unsafe.Add(a, uint32(bjB)+uint32(_consts[582])))
	if bjz != bjA {
		goto yM
	}
	bjC = m.Env.PyDict_SetItem(m, c, apE, eY)
	a = m.M
	apF = bjC
yN:
	if 0 <= apF {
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
	bjD = m.Env.PyObject_SetItem(m, c, apE, eY)
	a = m.M
	apF = bjD
	goto yN
yO:
	apG = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < apG {
		goto ov
	}
	apH = apG + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = apH
	if apH != 0 {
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
	apI = m.G1
	bjE = *(*int32)(unsafe.Add(a, uint32(apI)+uint32(_consts[249])))
	bjF = *(*int32)(unsafe.Add(a, uint32(apI)+uint32(_consts[90])))
	bjG = m.Env.PyDict_SetItem(m, dp, bjE, bjF)
	a = m.M
	if bjG < 0 {
		goto ow
	}
	apJ = m.G1
	bjH = *(*int32)(unsafe.Add(a, uint32(apJ)+uint32(_consts[250])))
	bjI = *(*int32)(unsafe.Add(a, uint32(apJ)+uint32(_consts[82])))
	bjJ = m.Env.PyDict_SetItem(m, dp, bjH, bjI)
	a = m.M
	if bjJ < 0 {
		goto ow
	}
	uY = m.G1
	apK = 0
	bjK = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[583])))
	bjL = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[253])))
	bjM = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[1])))
	bjN = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[584])))
	eZ = Fn5688(m, uY+850672, apK, bjK, apK, bjL, bjM, bjN)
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
	bjO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eZ)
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
	bjP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bjQ = m.G16
	bjR = m.G1
	apL = *(*int32)(unsafe.Add(a, uint32(bjR)+uint32(_consts[585])))
	if bjP != bjQ {
		goto yQ
	}
	bjS = m.Env.PyDict_SetItem(m, c, apL, eZ)
	a = m.M
	apM = bjS
yR:
	if 0 <= apM {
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
	bjT = m.Env.PyObject_SetItem(m, c, apL, eZ)
	a = m.M
	apM = bjT
	goto yR
yS:
	apN = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < apN {
		goto ox
	}
	apO = apN + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = apO
	if apO != 0 {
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
	apP = m.G1
	bjU = *(*int32)(unsafe.Add(a, uint32(apP)+uint32(_consts[586])))
	bjV = *(*int32)(unsafe.Add(a, uint32(apP)+uint32(_consts[64])))
	bjW = m.Env.PyDict_SetItem(m, e0, bjU, bjV)
	a = m.M
	if bjW < 0 {
		goto cb
	}
	apQ = m.G1
	bjX = *(*int32)(unsafe.Add(a, uint32(apQ)+uint32(_consts[250])))
	bjY = *(*int32)(unsafe.Add(a, uint32(apQ)+uint32(_consts[82])))
	bjZ = m.Env.PyDict_SetItem(m, e0, bjX, bjY)
	a = m.M
	if bjZ < 0 {
		goto cb
	}
	u0 = m.G1
	ED = 0
	bj0 = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[587])))
	bj1 = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[253])))
	bj2 = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[1])))
	bj3 = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[588])))
	e1 = Fn5688(m, u0+850688, ED, bj0, ED, bj1, bj2, bj3)
	a = m.M
	if e1 == ED {
		goto cb
	}
	bj4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e1)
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
	bj5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj6 = m.G16
	bj7 = m.G1
	apR = *(*int32)(unsafe.Add(a, uint32(bj7)+uint32(_consts[589])))
	if bj5 != bj6 {
		goto yT
	}
	bj8 = m.Env.PyDict_SetItem(m, c, apR, e1)
	a = m.M
	apS = bj8
yU:
	if 0 <= apS {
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
	bj9 = m.Env.PyObject_SetItem(m, c, apR, e1)
	a = m.M
	apS = bj9
	goto yU
yV:
	apT = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < apT {
		goto oy
	}
	apU = apT + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = apU
	if apU != 0 {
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
	apV = m.G1
	bka = *(*int32)(unsafe.Add(a, uint32(apV)+uint32(_consts[308])))
	bkb = *(*int32)(unsafe.Add(a, uint32(apV)+uint32(_consts[64])))
	bkc = m.Env.PyDict_SetItem(m, cm, bka, bkb)
	a = m.M
	if bkc < 0 {
		goto cd
	}
	apW = m.G1
	bkd = *(*int32)(unsafe.Add(a, uint32(apW)+uint32(_consts[545])))
	bke = *(*int32)(unsafe.Add(a, uint32(apW)+uint32(_consts[64])))
	bkf = m.Env.PyDict_SetItem(m, cm, bkd, bke)
	a = m.M
	if bkf < 0 {
		goto cd
	}
	apX = m.G1
	bkg = *(*int32)(unsafe.Add(a, uint32(apX)+uint32(_consts[250])))
	bkh = *(*int32)(unsafe.Add(a, uint32(apX)+uint32(_consts[292])))
	bki = m.Env.PyDict_SetItem(m, cm, bkg, bkh)
	a = m.M
	if bki < 0 {
		goto cd
	}
	u2 = m.G1
	apY = 0
	bkj = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[590])))
	bkk = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[253])))
	bkl = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[1])))
	bkm = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[591])))
	e2 = Fn5688(m, u2+850704, apY, bkj, apY, bkk, bkl, bkm)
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
	bkn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e2)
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
	bko = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bkp = m.G16
	bkq = m.G1
	apZ = *(*int32)(unsafe.Add(a, uint32(bkq)+uint32(_consts[592])))
	if bko != bkp {
		goto yX
	}
	bkr = m.Env.PyDict_SetItem(m, c, apZ, e2)
	a = m.M
	ap0 = bkr
yY:
	if 0 <= ap0 {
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
	bks = m.Env.PyObject_SetItem(m, c, apZ, e2)
	a = m.M
	ap0 = bks
	goto yY
yZ:
	ap1 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < ap1 {
		goto oz
	}
	ap2 = ap1 + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = ap2
	if ap2 != 0 {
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
	ap3 = m.G1
	bkt = *(*int32)(unsafe.Add(a, uint32(ap3)+uint32(_consts[593])))
	bku = *(*int32)(unsafe.Add(a, uint32(ap3)+uint32(_consts[64])))
	bkv = m.Env.PyDict_SetItem(m, dq, bkt, bku)
	a = m.M
	if bkv < 0 {
		goto aB
	}
	ap4 = m.G1
	bkw = *(*int32)(unsafe.Add(a, uint32(ap4)+uint32(_consts[545])))
	bkx = *(*int32)(unsafe.Add(a, uint32(ap4)+uint32(_consts[64])))
	bky = m.Env.PyDict_SetItem(m, dq, bkw, bkx)
	a = m.M
	if bky < 0 {
		goto aB
	}
	ap5 = m.G1
	bkz = *(*int32)(unsafe.Add(a, uint32(ap5)+uint32(_consts[250])))
	bkA = *(*int32)(unsafe.Add(a, uint32(ap5)+uint32(_consts[292])))
	bkB = m.Env.PyDict_SetItem(m, dq, bkz, bkA)
	a = m.M
	if bkB < 0 {
		goto aB
	}
	u4 = m.G1
	EE = 0
	bkC = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[594])))
	bkD = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[253])))
	bkE = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[1])))
	bkF = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[595])))
	e3 = Fn5688(m, u4+850720, EE, bkC, EE, bkD, bkE, bkF)
	a = m.M
	if e3 == EE {
		goto aB
	}
	bkG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e3)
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
	bkH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bkI = m.G16
	bkJ = m.G1
	ap6 = *(*int32)(unsafe.Add(a, uint32(bkJ)+uint32(_consts[596])))
	if bkH != bkI {
		goto y0
	}
	bkK = m.Env.PyDict_SetItem(m, c, ap6, e3)
	a = m.M
	ap7 = bkK
y1:
	if 0 <= ap7 {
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
	bkL = m.Env.PyObject_SetItem(m, c, ap6, e3)
	a = m.M
	ap7 = bkL
	goto y1
y2:
	ap8 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < ap8 {
		goto oA
	}
	ap9 = ap8 + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = ap9
	if ap9 != 0 {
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
	aqa = m.G1
	bkM = *(*int32)(unsafe.Add(a, uint32(aqa)+uint32(_consts[557])))
	bkN = *(*int32)(unsafe.Add(a, uint32(aqa)+uint32(_consts[278])))
	bkO = m.Env.PyDict_SetItem(m, bq, bkM, bkN)
	a = m.M
	if bkO < 0 {
		goto aC
	}
	aqb = m.G1
	bkP = *(*int32)(unsafe.Add(a, uint32(aqb)+uint32(_consts[597])))
	bkQ = *(*int32)(unsafe.Add(a, uint32(aqb)+uint32(_consts[64])))
	bkR = m.Env.PyDict_SetItem(m, bq, bkP, bkQ)
	a = m.M
	if bkR < 0 {
		goto aC
	}
	aqc = m.G1
	bkS = *(*int32)(unsafe.Add(a, uint32(aqc)+uint32(_consts[262])))
	bkT = *(*int32)(unsafe.Add(a, uint32(aqc)+uint32(_consts[64])))
	bkU = m.Env.PyDict_SetItem(m, bq, bkS, bkT)
	a = m.M
	if bkU < 0 {
		goto aC
	}
	aqd = m.G1
	bkV = *(*int32)(unsafe.Add(a, uint32(aqd)+uint32(_consts[250])))
	bkW = *(*int32)(unsafe.Add(a, uint32(aqd)+uint32(_consts[598])))
	bkX = m.Env.PyDict_SetItem(m, bq, bkV, bkW)
	a = m.M
	if bkX < 0 {
		goto aC
	}
	u6 = m.G1
	aqe = 0
	bkY = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[599])))
	bkZ = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[253])))
	bk0 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[1])))
	bk1 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[600])))
	bt = Fn5688(m, u6+850736, aqe, bkY, aqe, bkZ, bk0, bk1)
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
	bk2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	bk3 = m.G1
	bk4 = *(*int32)(unsafe.Add(a, uint32(bk3)+uint32(_consts[549])))
	aqf = m.Env.PyObject_CallObject(m, bk4, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+56)) = aqf
	if aqf != 0 {
		goto y4
	}
	EF = 0
	axk = bq
	axl = EF
	axm = EF
	axn = EF
y5:
	Ge = 0
	N = e
	O = b
	P = Ge
	Q = axk
	R = bt
	S = Ge
	T = d
	U = c
	V = Ge
	W = 1675
	X = axl
	Y = axm
	Z = axn
	goto e
y4:
	bk5 = m.G1
	bk6 = *(*int32)(unsafe.Add(a, uint32(bk5)+uint32(_consts[46])))
	jd = Fn5681(m, bk6)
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
	bk7 = m.G1
	aqg = *(*int32)(unsafe.Add(a, uint32(bk7)+uint32(_consts[601])))
	bk8 = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	aqh = *(*int32)(unsafe.Add(a, uint32(bk8)+72))
	if aqh == 0 {
		goto y6
	}
	bk9 = m.T0[aqh].(func(*base.Module, int32, int32) int32)(m, jd, aqg)
	a = m.M
	EG = bk9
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
	bla = m.Env.PyObject_GetAttr(m, jd, aqg)
	a = m.M
	EG = bla
	goto y7
y8:
	aqi = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < aqi {
		goto oB
	}
	aqj = aqi + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = aqj
	if aqj != 0 {
		goto oB
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
oB:
	*(*int32)(unsafe.Add(a, uint32(bt)+76)) = bq
	blb = *(*int32)(unsafe.Add(a, uint32(bt)+56))
	*(*int32)(unsafe.Add(a, uint32(blb)+8)) = EG
	blc = m.G2
	*(*int32)(unsafe.Add(a, uint32(bt)+72)) = blc + 2984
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
	bld = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ble = m.G16
	blf = m.G1
	aqk = *(*int32)(unsafe.Add(a, uint32(blf)+uint32(_consts[602])))
	if bld != ble {
		goto y9
	}
	blg = m.Env.PyDict_SetItem(m, c, aqk, bt)
	a = m.M
	aql = blg
za:
	if 0 <= aql {
		goto zb
	}
	zl = 0
	axk = zl
	axl = zl
	axm = zl
	axn = zl
	goto y5
y9:
	blh = m.Env.PyObject_SetItem(m, c, aqk, bt)
	a = m.M
	aql = blh
	goto za
zb:
	aqm = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < aqm {
		goto oC
	}
	aqn = aqm + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = aqn
	if aqn != 0 {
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
	aqo = m.G1
	bli = *(*int32)(unsafe.Add(a, uint32(aqo)+uint32(_consts[557])))
	blj = *(*int32)(unsafe.Add(a, uint32(aqo)+uint32(_consts[278])))
	blk = m.Env.PyDict_SetItem(m, bu, bli, blj)
	a = m.M
	if blk < 0 {
		goto J
	}
	aqp = m.G1
	bll = *(*int32)(unsafe.Add(a, uint32(aqp)+uint32(_consts[597])))
	blm = *(*int32)(unsafe.Add(a, uint32(aqp)+uint32(_consts[309])))
	bln = m.Env.PyDict_SetItem(m, bu, bll, blm)
	a = m.M
	if bln < 0 {
		goto J
	}
	aqq = m.G1
	blo = *(*int32)(unsafe.Add(a, uint32(aqq)+uint32(_consts[520])))
	blp = *(*int32)(unsafe.Add(a, uint32(aqq)+uint32(_consts[96])))
	blq = m.Env.PyDict_SetItem(m, bu, blo, blp)
	a = m.M
	if blq < 0 {
		goto J
	}
	aqr = m.G1
	blr = *(*int32)(unsafe.Add(a, uint32(aqr)+uint32(_consts[262])))
	bls = *(*int32)(unsafe.Add(a, uint32(aqr)+uint32(_consts[64])))
	blt = m.Env.PyDict_SetItem(m, bu, blr, bls)
	a = m.M
	if blt < 0 {
		goto J
	}
	aqs = m.G1
	blu = *(*int32)(unsafe.Add(a, uint32(aqs)+uint32(_consts[603])))
	blv = *(*int32)(unsafe.Add(a, uint32(aqs)+uint32(_consts[604])))
	blw = m.Env.PyDict_SetItem(m, bu, blu, blv)
	a = m.M
	if blw < 0 {
		goto J
	}
	aqt = m.G1
	blx = *(*int32)(unsafe.Add(a, uint32(aqt)+uint32(_consts[250])))
	bly = *(*int32)(unsafe.Add(a, uint32(aqt)+uint32(_consts[605])))
	blz = m.Env.PyDict_SetItem(m, bu, blx, bly)
	a = m.M
	if blz < 0 {
		goto J
	}
	u8 = m.G1
	EI = 0
	blA = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[606])))
	blB = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[253])))
	blC = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[1])))
	blD = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[607])))
	bv = Fn5688(m, u8+850752, EI, blA, EI, blB, blC, blD)
	a = m.M
	if bv == EI {
		goto J
	}
	blE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	blF = m.G1
	blG = *(*int32)(unsafe.Add(a, uint32(blF)+uint32(_consts[549])))
	aqu = m.Env.PyObject_CallObject(m, blG, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+56)) = aqu
	if aqu != 0 {
		goto zc
	}
	EJ = 0
	axg = bv
	axh = EJ
	axi = EJ
	axj = EJ
zd:
	Gd = 0
	N = e
	O = b
	P = Gd
	Q = axg
	R = bu
	S = Gd
	T = d
	U = c
	V = Gd
	W = 1711
	X = axh
	Y = axi
	Z = axj
	goto e
J:
	zQ = 0
	axg = zQ
	axh = zQ
	axi = zQ
	axj = zQ
	goto zd
zc:
	blH = m.G1
	blI = *(*int32)(unsafe.Add(a, uint32(blH)+uint32(_consts[46])))
	je = Fn5681(m, blI)
	a = m.M
	if je != 0 {
		goto ze
	}
	EK = 0
	axd = EK
	axe = EK
	axf = EK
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
	X = axd
	Y = axe
	Z = axf
	goto e
ze:
	blJ = m.G1
	aqv = *(*int32)(unsafe.Add(a, uint32(blJ)+uint32(_consts[601])))
	blK = *(*int32)(unsafe.Add(a, uint32(je)+4))
	aqw = *(*int32)(unsafe.Add(a, uint32(blK)+72))
	if aqw == 0 {
		goto zg
	}
	blL = m.T0[aqw].(func(*base.Module, int32, int32) int32)(m, je, aqv)
	a = m.M
	EL = blL
zh:
	if EL != 0 {
		goto zi
	}
	aqx = 0
	axd = je
	axe = aqx
	axf = aqx
	goto zf
zg:
	blM = m.Env.PyObject_GetAttr(m, je, aqv)
	a = m.M
	EL = blM
	goto zh
zi:
	aqy = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < aqy {
		goto oD
	}
	aqz = aqy + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = aqz
	if aqz != 0 {
		goto oD
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
oD:
	*(*int32)(unsafe.Add(a, uint32(bv)+76)) = bu
	blN = *(*int32)(unsafe.Add(a, uint32(bv)+56))
	*(*int32)(unsafe.Add(a, uint32(blN)+8)) = EL
	blO = m.G2
	*(*int32)(unsafe.Add(a, uint32(bv)+72)) = blO + 2985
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
	blP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	blQ = m.G16
	blR = m.G1
	aqA = *(*int32)(unsafe.Add(a, uint32(blR)+uint32(_consts[608])))
	if blP != blQ {
		goto zj
	}
	blS = m.Env.PyDict_SetItem(m, c, aqA, bv)
	a = m.M
	aqB = blS
zk:
	if 0 <= aqB {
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
	blT = m.Env.PyObject_SetItem(m, c, aqA, bv)
	a = m.M
	aqB = blT
	goto zk
zl:
	aqC = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aqC {
		goto oE
	}
	aqD = aqC + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = aqD
	if aqD != 0 {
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
	aqE = m.G1
	blU = *(*int32)(unsafe.Add(a, uint32(aqE)+uint32(_consts[557])))
	blV = *(*int32)(unsafe.Add(a, uint32(aqE)+uint32(_consts[278])))
	blW = m.Env.PyDict_SetItem(m, a5, blU, blV)
	a = m.M
	if blW < 0 {
		goto N
	}
	aqF = m.G1
	blX = *(*int32)(unsafe.Add(a, uint32(aqF)+uint32(_consts[597])))
	blY = *(*int32)(unsafe.Add(a, uint32(aqF)+uint32(_consts[64])))
	blZ = m.Env.PyDict_SetItem(m, a5, blX, blY)
	a = m.M
	if blZ < 0 {
		goto N
	}
	aqG = m.G1
	bl0 = *(*int32)(unsafe.Add(a, uint32(aqG)+uint32(_consts[520])))
	bl1 = *(*int32)(unsafe.Add(a, uint32(aqG)+uint32(_consts[96])))
	bl2 = m.Env.PyDict_SetItem(m, a5, bl0, bl1)
	a = m.M
	if bl2 < 0 {
		goto N
	}
	aqH = m.G1
	bl3 = *(*int32)(unsafe.Add(a, uint32(aqH)+uint32(_consts[603])))
	bl4 = *(*int32)(unsafe.Add(a, uint32(aqH)+uint32(_consts[609])))
	bl5 = m.Env.PyDict_SetItem(m, a5, bl3, bl4)
	a = m.M
	if bl5 < 0 {
		goto N
	}
	aqI = m.G1
	bl6 = *(*int32)(unsafe.Add(a, uint32(aqI)+uint32(_consts[262])))
	bl7 = *(*int32)(unsafe.Add(a, uint32(aqI)+uint32(_consts[64])))
	bl8 = m.Env.PyDict_SetItem(m, a5, bl6, bl7)
	a = m.M
	if bl8 < 0 {
		goto N
	}
	aqJ = m.G1
	bl9 = *(*int32)(unsafe.Add(a, uint32(aqJ)+uint32(_consts[250])))
	bma = *(*int32)(unsafe.Add(a, uint32(aqJ)+uint32(_consts[610])))
	bmb = m.Env.PyDict_SetItem(m, a5, bl9, bma)
	a = m.M
	if bmb < 0 {
		goto N
	}
	va = m.G1
	aqK = 0
	bmc = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[611])))
	bmd = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[253])))
	bme = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[1])))
	bmf = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[612])))
	bw = Fn5688(m, va+850768, aqK, bmc, aqK, bmd, bme, bmf)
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
	bmg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	bmh = m.G1
	bmi = *(*int32)(unsafe.Add(a, uint32(bmh)+uint32(_consts[549])))
	aqL = m.Env.PyObject_CallObject(m, bmi, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+56)) = aqL
	if aqL != 0 {
		goto zn
	}
	EM = 0
	aw9 = a5
	axa = EM
	axb = EM
	axc = EM
zo:
	Gb = 0
	N = e
	O = b
	P = Gb
	Q = aw9
	R = bw
	S = Gb
	T = d
	U = c
	V = Gb
	W = 1756
	X = axa
	Y = axb
	Z = axc
	goto e
zn:
	bmj = m.G1
	bmk = *(*int32)(unsafe.Add(a, uint32(bmj)+uint32(_consts[46])))
	jf = Fn5681(m, bmk)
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
	bml = m.G1
	aqM = *(*int32)(unsafe.Add(a, uint32(bml)+uint32(_consts[601])))
	bmm = *(*int32)(unsafe.Add(a, uint32(jf)+4))
	aqN = *(*int32)(unsafe.Add(a, uint32(bmm)+72))
	if aqN == 0 {
		goto zp
	}
	bmn = m.T0[aqN].(func(*base.Module, int32, int32) int32)(m, jf, aqM)
	a = m.M
	EN = bmn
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
	bmo = m.Env.PyObject_GetAttr(m, jf, aqM)
	a = m.M
	EN = bmo
	goto zq
zr:
	aqO = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < aqO {
		goto oF
	}
	aqP = aqO + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = aqP
	if aqP != 0 {
		goto oF
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
oF:
	*(*int32)(unsafe.Add(a, uint32(bw)+76)) = a5
	bmp = *(*int32)(unsafe.Add(a, uint32(bw)+56))
	*(*int32)(unsafe.Add(a, uint32(bmp)+8)) = EN
	bmq = m.G2
	*(*int32)(unsafe.Add(a, uint32(bw)+72)) = bmq + 2986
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
	bmr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bms = m.G16
	bmt = m.G1
	aqQ = *(*int32)(unsafe.Add(a, uint32(bmt)+uint32(_consts[613])))
	if bmr != bms {
		goto zs
	}
	bmu = m.Env.PyDict_SetItem(m, c, aqQ, bw)
	a = m.M
	aqR = bmu
zt:
	if 0 <= aqR {
		goto zu
	}
	zo = 0
	aw9 = zo
	axa = zo
	axb = zo
	axc = zo
	goto zo
zs:
	bmv = m.Env.PyObject_SetItem(m, c, aqQ, bw)
	a = m.M
	aqR = bmv
	goto zt
zu:
	aqS = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < aqS {
		goto oG
	}
	aqT = aqS + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = aqT
	if aqT != 0 {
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
	aqU = m.G1
	bmw = *(*int32)(unsafe.Add(a, uint32(aqU)+uint32(_consts[614])))
	bmx = *(*int32)(unsafe.Add(a, uint32(aqU)+uint32(_consts[64])))
	bmy = m.Env.PyDict_SetItem(m, e4, bmw, bmx)
	a = m.M
	if bmy < 0 {
		goto cj
	}
	aqV = m.G1
	bmz = *(*int32)(unsafe.Add(a, uint32(aqV)+uint32(_consts[250])))
	bmA = *(*int32)(unsafe.Add(a, uint32(aqV)+uint32(_consts[292])))
	bmB = m.Env.PyDict_SetItem(m, e4, bmz, bmA)
	a = m.M
	if bmB < 0 {
		goto cj
	}
	vc = m.G1
	EP = 0
	bmC = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[615])))
	bmD = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[253])))
	bmE = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[1])))
	bmF = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[616])))
	e5 = Fn5688(m, vc+850784, EP, bmC, EP, bmD, bmE, bmF)
	a = m.M
	if e5 == EP {
		goto cj
	}
	bmG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e5)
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
	bmH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bmI = m.G16
	bmJ = m.G1
	aqW = *(*int32)(unsafe.Add(a, uint32(bmJ)+uint32(_consts[617])))
	if bmH != bmI {
		goto zv
	}
	bmK = m.Env.PyDict_SetItem(m, c, aqW, e5)
	a = m.M
	aqX = bmK
zw:
	if 0 <= aqX {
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
	bmL = m.Env.PyObject_SetItem(m, c, aqW, e5)
	a = m.M
	aqX = bmL
	goto zw
zx:
	aqY = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < aqY {
		goto oH
	}
	aqZ = aqY + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = aqZ
	if aqZ != 0 {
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
	aq0 = m.G1
	bmM = *(*int32)(unsafe.Add(a, uint32(aq0)+uint32(_consts[250])))
	bmN = *(*int32)(unsafe.Add(a, uint32(aq0)+uint32(_consts[292])))
	bmO = m.Env.PyDict_SetItem(m, jg, bmM, bmN)
	a = m.M
	if bmO < 0 {
		goto oI
	}
	ve = m.G1
	EQ = 0
	bmP = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[618])))
	bmQ = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[253])))
	bmR = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[1])))
	bmS = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[619])))
	e6 = Fn5688(m, ve+850800, EQ, bmP, EQ, bmQ, bmR, bmS)
	a = m.M
	if e6 == EQ {
		goto oI
	}
	bmT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e6)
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
	bmU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bmV = m.G16
	bmW = m.G1
	aq1 = *(*int32)(unsafe.Add(a, uint32(bmW)+uint32(_consts[620])))
	if bmU != bmV {
		goto zy
	}
	bmX = m.Env.PyDict_SetItem(m, c, aq1, e6)
	a = m.M
	aq2 = bmX
zz:
	if 0 <= aq2 {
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
	bmY = m.Env.PyObject_SetItem(m, c, aq1, e6)
	a = m.M
	aq2 = bmY
	goto zz
zA:
	aq3 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < aq3 {
		goto oJ
	}
	aq4 = aq3 + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = aq4
	if aq4 != 0 {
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
	aq5 = m.G1
	bmZ = *(*int32)(unsafe.Add(a, uint32(aq5)+uint32(_consts[250])))
	bm0 = *(*int32)(unsafe.Add(a, uint32(aq5)+uint32(_consts[292])))
	bm1 = m.Env.PyDict_SetItem(m, jh, bmZ, bm0)
	a = m.M
	if bm1 < 0 {
		goto oK
	}
	vg = m.G1
	ER = 0
	bm2 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[621])))
	bm3 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[253])))
	bm4 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[1])))
	bm5 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[622])))
	e7 = Fn5688(m, vg+850816, ER, bm2, ER, bm3, bm4, bm5)
	a = m.M
	if e7 == ER {
		goto oK
	}
	bm6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e7)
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
	bm7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm8 = m.G16
	bm9 = m.G1
	aq6 = *(*int32)(unsafe.Add(a, uint32(bm9)+uint32(_consts[623])))
	if bm7 != bm8 {
		goto zB
	}
	bna = m.Env.PyDict_SetItem(m, c, aq6, e7)
	a = m.M
	aq7 = bna
zC:
	if 0 <= aq7 {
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
	bnb = m.Env.PyObject_SetItem(m, c, aq6, e7)
	a = m.M
	aq7 = bnb
	goto zC
zD:
	aq8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < aq8 {
		goto oL
	}
	aq9 = aq8 + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = aq9
	if aq9 != 0 {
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
	ara = m.G1
	bnc = *(*int32)(unsafe.Add(a, uint32(ara)+uint32(_consts[579])))
	bnd = *(*int32)(unsafe.Add(a, uint32(ara)+uint32(_consts[64])))
	bne = m.Env.PyDict_SetItem(m, e8, bnc, bnd)
	a = m.M
	if bne < 0 {
		goto cn
	}
	arb = m.G1
	bnf = *(*int32)(unsafe.Add(a, uint32(arb)+uint32(_consts[250])))
	bng = *(*int32)(unsafe.Add(a, uint32(arb)+uint32(_consts[292])))
	bnh = m.Env.PyDict_SetItem(m, e8, bnf, bng)
	a = m.M
	if bnh < 0 {
		goto cn
	}
	vi = m.G1
	ES = 0
	bni = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[624])))
	bnj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[253])))
	bnk = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[1])))
	bnl = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[625])))
	e9 = Fn5688(m, vi+850832, ES, bni, ES, bnj, bnk, bnl)
	a = m.M
	if e9 == ES {
		goto cn
	}
	bnm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e9)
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
	bnn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bno = m.G16
	bnp = m.G1
	arc = *(*int32)(unsafe.Add(a, uint32(bnp)+uint32(_consts[626])))
	if bnn != bno {
		goto zE
	}
	bnq = m.Env.PyDict_SetItem(m, c, arc, e9)
	a = m.M
	ard = bnq
zF:
	if 0 <= ard {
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
	bnr = m.Env.PyObject_SetItem(m, c, arc, e9)
	a = m.M
	ard = bnr
	goto zF
zG:
	are = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < are {
		goto oM
	}
	arf = are + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = arf
	if arf != 0 {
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
	arg = m.G1
	bns = *(*int32)(unsafe.Add(a, uint32(arg)+uint32(_consts[627])))
	bnt = *(*int32)(unsafe.Add(a, uint32(arg)+uint32(_consts[64])))
	bnu = m.Env.PyDict_SetItem(m, fa, bns, bnt)
	a = m.M
	if bnu < 0 {
		goto cp
	}
	arh = m.G1
	bnv = *(*int32)(unsafe.Add(a, uint32(arh)+uint32(_consts[250])))
	bnw = *(*int32)(unsafe.Add(a, uint32(arh)+uint32(_consts[292])))
	bnx = m.Env.PyDict_SetItem(m, fa, bnv, bnw)
	a = m.M
	if bnx < 0 {
		goto cp
	}
	vk = m.G1
	ET = 0
	bny = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[628])))
	bnz = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[253])))
	bnA = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[1])))
	bnB = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[629])))
	fb = Fn5688(m, vk+850848, ET, bny, ET, bnz, bnA, bnB)
	a = m.M
	if fb == ET {
		goto cp
	}
	bnC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fb)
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
	bnD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bnE = m.G16
	bnF = m.G1
	ari = *(*int32)(unsafe.Add(a, uint32(bnF)+uint32(_consts[630])))
	if bnD != bnE {
		goto zH
	}
	bnG = m.Env.PyDict_SetItem(m, c, ari, fb)
	a = m.M
	arj = bnG
zI:
	if 0 <= arj {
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
	bnH = m.Env.PyObject_SetItem(m, c, ari, fb)
	a = m.M
	arj = bnH
	goto zI
zJ:
	ark = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < ark {
		goto oN
	}
	arl = ark + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = arl
	if arl != 0 {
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
	arm = m.G1
	bnI = *(*int32)(unsafe.Add(a, uint32(arm)+uint32(_consts[447])))
	bnJ = *(*int32)(unsafe.Add(a, uint32(arm)+uint32(_consts[64])))
	bnK = m.Env.PyDict_SetItem(m, fc, bnI, bnJ)
	a = m.M
	if bnK < 0 {
		goto cr
	}
	arn = m.G1
	bnL = *(*int32)(unsafe.Add(a, uint32(arn)+uint32(_consts[250])))
	bnM = *(*int32)(unsafe.Add(a, uint32(arn)+uint32(_consts[292])))
	bnN = m.Env.PyDict_SetItem(m, fc, bnL, bnM)
	a = m.M
	if bnN < 0 {
		goto cr
	}
	vm = m.G1
	EU = 0
	bnO = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[631])))
	bnP = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[253])))
	bnQ = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[1])))
	bnR = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[632])))
	fd = Fn5688(m, vm+850864, EU, bnO, EU, bnP, bnQ, bnR)
	a = m.M
	if fd == EU {
		goto cr
	}
	bnS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fd)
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
	bnT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bnU = m.G16
	bnV = m.G1
	aro = *(*int32)(unsafe.Add(a, uint32(bnV)+uint32(_consts[633])))
	if bnT != bnU {
		goto zK
	}
	bnW = m.Env.PyDict_SetItem(m, c, aro, fd)
	a = m.M
	arp = bnW
zL:
	if 0 <= arp {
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
	bnX = m.Env.PyObject_SetItem(m, c, aro, fd)
	a = m.M
	arp = bnX
	goto zL
zM:
	arq = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < arq {
		goto oO
	}
	arr = arq + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = arr
	if arr != 0 {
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
	ars = m.G1
	bnY = *(*int32)(unsafe.Add(a, uint32(ars)+uint32(_consts[627])))
	bnZ = *(*int32)(unsafe.Add(a, uint32(ars)+uint32(_consts[64])))
	bn0 = m.Env.PyDict_SetItem(m, fe, bnY, bnZ)
	a = m.M
	if bn0 < 0 {
		goto ct
	}
	art = m.G1
	bn1 = *(*int32)(unsafe.Add(a, uint32(art)+uint32(_consts[250])))
	bn2 = *(*int32)(unsafe.Add(a, uint32(art)+uint32(_consts[634])))
	bn3 = m.Env.PyDict_SetItem(m, fe, bn1, bn2)
	a = m.M
	if bn3 < 0 {
		goto ct
	}
	vo = m.G1
	EV = 0
	bn4 = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[635])))
	bn5 = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[253])))
	bn6 = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[1])))
	bn7 = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[636])))
	ff = Fn5688(m, vo+850880, EV, bn4, EV, bn5, bn6, bn7)
	a = m.M
	if ff == EV {
		goto ct
	}
	bn8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ff)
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
	bn9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	boa = m.G16
	bob = m.G1
	aru = *(*int32)(unsafe.Add(a, uint32(bob)+uint32(_consts[637])))
	if bn9 != boa {
		goto zN
	}
	boc = m.Env.PyDict_SetItem(m, c, aru, ff)
	a = m.M
	arv = boc
zO:
	if 0 <= arv {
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
	bod = m.Env.PyObject_SetItem(m, c, aru, ff)
	a = m.M
	arv = bod
	goto zO
zP:
	arw = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < arw {
		goto oP
	}
	arx = arw + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = arx
	if arx != 0 {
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
	ary = m.G1
	boe = *(*int32)(unsafe.Add(a, uint32(ary)+uint32(_consts[638])))
	bof = *(*int32)(unsafe.Add(a, uint32(ary)+uint32(_consts[64])))
	bog = m.Env.PyDict_SetItem(m, fg, boe, bof)
	a = m.M
	if bog < 0 {
		goto cv
	}
	arz = m.G1
	boh = *(*int32)(unsafe.Add(a, uint32(arz)+uint32(_consts[250])))
	boi = *(*int32)(unsafe.Add(a, uint32(arz)+uint32(_consts[292])))
	boj = m.Env.PyDict_SetItem(m, fg, boh, boi)
	a = m.M
	if boj < 0 {
		goto cv
	}
	vq = m.G1
	EW = 0
	bok = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[639])))
	bol = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[253])))
	bom = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[1])))
	bon = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[640])))
	fh = Fn5688(m, vq+850896, EW, bok, EW, bol, bom, bon)
	a = m.M
	if fh == EW {
		goto cv
	}
	boo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fh)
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
	bop = *(*int32)(unsafe.Add(a, uint32(c)+4))
	boq = m.G16
	bor = m.G1
	arA = *(*int32)(unsafe.Add(a, uint32(bor)+uint32(_consts[641])))
	if bop != boq {
		goto zQ
	}
	bos = m.Env.PyDict_SetItem(m, c, arA, fh)
	a = m.M
	arB = bos
zR:
	if 0 <= arB {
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
	bot = m.Env.PyObject_SetItem(m, c, arA, fh)
	a = m.M
	arB = bot
	goto zR
zS:
	arC = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < arC {
		goto oQ
	}
	arD = arC + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = arD
	if arD != 0 {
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
	arE = m.G1
	bou = *(*int32)(unsafe.Add(a, uint32(arE)+uint32(_consts[250])))
	bov = *(*int32)(unsafe.Add(a, uint32(arE)+uint32(_consts[292])))
	bow = m.Env.PyDict_SetItem(m, ji, bou, bov)
	a = m.M
	if bow < 0 {
		goto oR
	}
	vs = m.G1
	EX = 0
	box = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[642])))
	boy = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[253])))
	boz = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[1])))
	boA = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[643])))
	fi = Fn5688(m, vs+850912, EX, box, EX, boy, boz, boA)
	a = m.M
	if fi == EX {
		goto oR
	}
	boB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fi)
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
	boC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	boD = m.G16
	boE = m.G1
	arF = *(*int32)(unsafe.Add(a, uint32(boE)+uint32(_consts[644])))
	if boC != boD {
		goto zT
	}
	boF = m.Env.PyDict_SetItem(m, c, arF, fi)
	a = m.M
	arG = boF
zU:
	if 0 <= arG {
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
	boG = m.Env.PyObject_SetItem(m, c, arF, fi)
	a = m.M
	arG = boG
	goto zU
zV:
	arH = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < arH {
		goto oS
	}
	arI = arH + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = arI
	if arI != 0 {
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
	arJ = m.G1
	boH = *(*int32)(unsafe.Add(a, uint32(arJ)+uint32(_consts[645])))
	boI = *(*int32)(unsafe.Add(a, uint32(arJ)+uint32(_consts[646])))
	boJ = m.Env.PyDict_SetItem(m, dr, boH, boI)
	a = m.M
	if boJ < 0 {
		goto aD
	}
	arK = m.G1
	boK = *(*int32)(unsafe.Add(a, uint32(arK)+uint32(_consts[545])))
	boL = *(*int32)(unsafe.Add(a, uint32(arK)+uint32(_consts[647])))
	boM = m.Env.PyDict_SetItem(m, dr, boK, boL)
	a = m.M
	if boM < 0 {
		goto aD
	}
	arL = m.G1
	boN = *(*int32)(unsafe.Add(a, uint32(arL)+uint32(_consts[250])))
	boO = *(*int32)(unsafe.Add(a, uint32(arL)+uint32(_consts[292])))
	boP = m.Env.PyDict_SetItem(m, dr, boN, boO)
	a = m.M
	if boP < 0 {
		goto aD
	}
	vu = m.G1
	EY = 0
	boQ = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[648])))
	boR = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[253])))
	boS = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[1])))
	boT = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[649])))
	fj = Fn5688(m, vu+850928, EY, boQ, EY, boR, boS, boT)
	a = m.M
	if fj == EY {
		goto aD
	}
	boU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fj)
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
	boV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	boW = m.G16
	boX = m.G1
	arM = *(*int32)(unsafe.Add(a, uint32(boX)+uint32(_consts[650])))
	if boV != boW {
		goto zW
	}
	boY = m.Env.PyDict_SetItem(m, c, arM, fj)
	a = m.M
	arN = boY
zX:
	if 0 <= arN {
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
	boZ = m.Env.PyObject_SetItem(m, c, arM, fj)
	a = m.M
	arN = boZ
	goto zX
zY:
	arO = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < arO {
		goto oT
	}
	arP = arO + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = arP
	if arP != 0 {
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
	arQ = m.G1
	bo0 = *(*int32)(unsafe.Add(a, uint32(arQ)+uint32(_consts[651])))
	bo1 = *(*int32)(unsafe.Add(a, uint32(arQ)+uint32(_consts[259])))
	bo2 = m.Env.PyDict_SetItem(m, fk, bo0, bo1)
	a = m.M
	if bo2 < 0 {
		goto cz
	}
	arR = m.G1
	bo3 = *(*int32)(unsafe.Add(a, uint32(arR)+uint32(_consts[250])))
	bo4 = *(*int32)(unsafe.Add(a, uint32(arR)+uint32(_consts[652])))
	bo5 = m.Env.PyDict_SetItem(m, fk, bo3, bo4)
	a = m.M
	if bo5 < 0 {
		goto cz
	}
	vw = m.G1
	EZ = 0
	bo6 = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[653])))
	bo7 = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[253])))
	bo8 = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[1])))
	bo9 = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[654])))
	fl = Fn5688(m, vw+850944, EZ, bo6, EZ, bo7, bo8, bo9)
	a = m.M
	if fl == EZ {
		goto cz
	}
	bpa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fl)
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
	bpb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bpc = m.G16
	bpd = m.G1
	arS = *(*int32)(unsafe.Add(a, uint32(bpd)+uint32(_consts[655])))
	if bpb != bpc {
		goto zZ
	}
	bpe = m.Env.PyDict_SetItem(m, c, arS, fl)
	a = m.M
	arT = bpe
z0:
	if 0 <= arT {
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
	bpf = m.Env.PyObject_SetItem(m, c, arS, fl)
	a = m.M
	arT = bpf
	goto z0
z1:
	arU = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < arU {
		goto oU
	}
	arV = arU + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = arV
	if arV != 0 {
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
	arW = m.G1
	bpg = *(*int32)(unsafe.Add(a, uint32(arW)+uint32(_consts[651])))
	bph = *(*int32)(unsafe.Add(a, uint32(arW)+uint32(_consts[259])))
	bpi = m.Env.PyDict_SetItem(m, ds, bpg, bph)
	a = m.M
	if bpi < 0 {
		goto aE
	}
	arX = m.G1
	bpj = *(*int32)(unsafe.Add(a, uint32(arX)+uint32(_consts[656])))
	bpk = *(*int32)(unsafe.Add(a, uint32(arX)+uint32(_consts[657])))
	bpl = m.Env.PyDict_SetItem(m, ds, bpj, bpk)
	a = m.M
	if bpl < 0 {
		goto aE
	}
	arY = m.G1
	bpm = *(*int32)(unsafe.Add(a, uint32(arY)+uint32(_consts[250])))
	bpn = *(*int32)(unsafe.Add(a, uint32(arY)+uint32(_consts[658])))
	bpo = m.Env.PyDict_SetItem(m, ds, bpm, bpn)
	a = m.M
	if bpo < 0 {
		goto aE
	}
	vy = m.G1
	E0 = 0
	bpp = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[659])))
	bpq = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[253])))
	bpr = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[1])))
	bps = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[660])))
	dt = Fn5688(m, vy+850960, E0, bpp, E0, bpq, bpr, bps)
	a = m.M
	if dt == E0 {
		goto aE
	}
	bpt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dt)
	a = m.M
	bpu = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(bpu)+uint32(_consts[661])))
	*(*int32)(unsafe.Add(a, uint32(dt)+64)) = E1
	arZ = *(*int32)(unsafe.Add(a, uint32(E1)))
	if 1073741823 < arZ {
		goto z2
	}
	*(*int32)(unsafe.Add(a, uint32(E1))) = arZ + 1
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
	bpv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bpw = m.G16
	bpx = m.G1
	ar0 = *(*int32)(unsafe.Add(a, uint32(bpx)+uint32(_consts[662])))
	if bpv != bpw {
		goto z3
	}
	bpy = m.Env.PyDict_SetItem(m, c, ar0, dt)
	a = m.M
	ar1 = bpy
z4:
	if 0 <= ar1 {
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
	bpz = m.Env.PyObject_SetItem(m, c, ar0, dt)
	a = m.M
	ar1 = bpz
	goto z4
z5:
	ar2 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < ar2 {
		goto oV
	}
	ar3 = ar2 + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = ar3
	if ar3 != 0 {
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
	ar4 = m.G1
	bpA = *(*int32)(unsafe.Add(a, uint32(ar4)+uint32(_consts[651])))
	bpB = *(*int32)(unsafe.Add(a, uint32(ar4)+uint32(_consts[259])))
	bpC = m.Env.PyDict_SetItem(m, du, bpA, bpB)
	a = m.M
	if bpC < 0 {
		goto aF
	}
	ar5 = m.G1
	bpD = *(*int32)(unsafe.Add(a, uint32(ar5)+uint32(_consts[656])))
	bpE = *(*int32)(unsafe.Add(a, uint32(ar5)+uint32(_consts[657])))
	bpF = m.Env.PyDict_SetItem(m, du, bpD, bpE)
	a = m.M
	if bpF < 0 {
		goto aF
	}
	ar6 = m.G1
	bpG = *(*int32)(unsafe.Add(a, uint32(ar6)+uint32(_consts[250])))
	bpH = *(*int32)(unsafe.Add(a, uint32(ar6)+uint32(_consts[663])))
	bpI = m.Env.PyDict_SetItem(m, du, bpG, bpH)
	a = m.M
	if bpI < 0 {
		goto aF
	}
	vA = m.G1
	E2 = 0
	bpJ = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[664])))
	bpK = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[253])))
	bpL = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[1])))
	bpM = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[665])))
	dv = Fn5688(m, vA+850976, E2, bpJ, E2, bpK, bpL, bpM)
	a = m.M
	if dv == E2 {
		goto aF
	}
	bpN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dv)
	a = m.M
	bpO = m.G1
	E3 = *(*int32)(unsafe.Add(a, uint32(bpO)+uint32(_consts[661])))
	*(*int32)(unsafe.Add(a, uint32(dv)+64)) = E3
	ar7 = *(*int32)(unsafe.Add(a, uint32(E3)))
	if 1073741823 < ar7 {
		goto z6
	}
	*(*int32)(unsafe.Add(a, uint32(E3))) = ar7 + 1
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
	bpP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bpQ = m.G16
	bpR = m.G1
	ar8 = *(*int32)(unsafe.Add(a, uint32(bpR)+uint32(_consts[666])))
	if bpP != bpQ {
		goto z7
	}
	bpS = m.Env.PyDict_SetItem(m, c, ar8, dv)
	a = m.M
	ar9 = bpS
z8:
	if 0 <= ar9 {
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
	bpT = m.Env.PyObject_SetItem(m, c, ar8, dv)
	a = m.M
	ar9 = bpT
	goto z8
z9:
	asa = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < asa {
		goto oW
	}
	asb = asa + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = asb
	if asb != 0 {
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
	asc = m.G1
	bpU = *(*int32)(unsafe.Add(a, uint32(asc)+uint32(_consts[667])))
	bpV = *(*int32)(unsafe.Add(a, uint32(asc)+uint32(_consts[668])))
	bpW = m.Env.PyDict_SetItem(m, fm, bpU, bpV)
	a = m.M
	if bpW < 0 {
		goto cD
	}
	asd = m.G1
	bpX = *(*int32)(unsafe.Add(a, uint32(asd)+uint32(_consts[250])))
	bpY = *(*int32)(unsafe.Add(a, uint32(asd)+uint32(_consts[292])))
	bpZ = m.Env.PyDict_SetItem(m, fm, bpX, bpY)
	a = m.M
	if bpZ < 0 {
		goto cD
	}
	vC = m.G1
	E4 = 0
	bp0 = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[669])))
	bp1 = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[253])))
	bp2 = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[1])))
	bp3 = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[670])))
	fn = Fn5688(m, vC+850992, E4, bp0, E4, bp1, bp2, bp3)
	a = m.M
	if fn == E4 {
		goto cD
	}
	bp4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fn)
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
	bp5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp6 = m.G16
	bp7 = m.G1
	ase = *(*int32)(unsafe.Add(a, uint32(bp7)+uint32(_consts[671])))
	if bp5 != bp6 {
		goto Aa
	}
	bp8 = m.Env.PyDict_SetItem(m, c, ase, fn)
	a = m.M
	asf = bp8
Ab:
	if 0 <= asf {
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
	bp9 = m.Env.PyObject_SetItem(m, c, ase, fn)
	a = m.M
	asf = bp9
	goto Ab
Ac:
	asg = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < asg {
		goto oX
	}
	ash = asg + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = ash
	if ash != 0 {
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
	asi = m.G1
	bqa = *(*int32)(unsafe.Add(a, uint32(asi)+uint32(_consts[672])))
	bqb = *(*int32)(unsafe.Add(a, uint32(asi)+uint32(_consts[673])))
	bqc = m.Env.PyDict_SetItem(m, dw, bqa, bqb)
	a = m.M
	if bqc < 0 {
		goto aG
	}
	asj = m.G1
	bqd = *(*int32)(unsafe.Add(a, uint32(asj)+uint32(_consts[674])))
	bqe = *(*int32)(unsafe.Add(a, uint32(asj)+uint32(_consts[675])))
	bqf = m.Env.PyDict_SetItem(m, dw, bqd, bqe)
	a = m.M
	if bqf < 0 {
		goto aG
	}
	ask = m.G1
	bqg = *(*int32)(unsafe.Add(a, uint32(ask)+uint32(_consts[250])))
	bqh = *(*int32)(unsafe.Add(a, uint32(ask)+uint32(_consts[676])))
	bqi = m.Env.PyDict_SetItem(m, dw, bqg, bqh)
	a = m.M
	if bqi < 0 {
		goto aG
	}
	vE = m.G1
	E5 = 0
	bqj = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[677])))
	bqk = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[253])))
	bql = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[1])))
	bqm = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[678])))
	fo = Fn5688(m, vE+851008, E5, bqj, E5, bqk, bql, bqm)
	a = m.M
	if fo == E5 {
		goto aG
	}
	bqn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fo)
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
	bqo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bqp = m.G16
	bqq = m.G1
	asl = *(*int32)(unsafe.Add(a, uint32(bqq)+uint32(_consts[679])))
	if bqo != bqp {
		goto Ad
	}
	bqr = m.Env.PyDict_SetItem(m, c, asl, fo)
	a = m.M
	asm = bqr
Ae:
	if 0 <= asm {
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
	bqs = m.Env.PyObject_SetItem(m, c, asl, fo)
	a = m.M
	asm = bqs
	goto Ae
Af:
	asn = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < asn {
		goto oY
	}
	aso = asn + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = aso
	if aso != 0 {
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
	asp = m.G1
	bqt = *(*int32)(unsafe.Add(a, uint32(asp)+uint32(_consts[680])))
	bqu = *(*int32)(unsafe.Add(a, uint32(asp)+uint32(_consts[64])))
	bqv = m.Env.PyDict_SetItem(m, fp, bqt, bqu)
	a = m.M
	if bqv < 0 {
		goto cG
	}
	asq = m.G1
	bqw = *(*int32)(unsafe.Add(a, uint32(asq)+uint32(_consts[250])))
	bqx = *(*int32)(unsafe.Add(a, uint32(asq)+uint32(_consts[292])))
	bqy = m.Env.PyDict_SetItem(m, fp, bqw, bqx)
	a = m.M
	if bqy < 0 {
		goto cG
	}
	vG = m.G1
	E6 = 0
	bqz = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[681])))
	bqA = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[253])))
	bqB = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[1])))
	bqC = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[682])))
	fq = Fn5688(m, vG+851024, E6, bqz, E6, bqA, bqB, bqC)
	a = m.M
	if fq == E6 {
		goto cG
	}
	bqD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fq)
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
	bqE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bqF = m.G16
	bqG = m.G1
	asr = *(*int32)(unsafe.Add(a, uint32(bqG)+uint32(_consts[683])))
	if bqE != bqF {
		goto Ag
	}
	bqH = m.Env.PyDict_SetItem(m, c, asr, fq)
	a = m.M
	ass = bqH
Ah:
	if 0 <= ass {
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
	bqI = m.Env.PyObject_SetItem(m, c, asr, fq)
	a = m.M
	ass = bqI
	goto Ah
Ai:
	ast = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < ast {
		goto oZ
	}
	asu = ast + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = asu
	if asu != 0 {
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
	asv = m.G1
	bqJ = *(*int32)(unsafe.Add(a, uint32(asv)+uint32(_consts[684])))
	bqK = *(*int32)(unsafe.Add(a, uint32(asv)+uint32(_consts[64])))
	bqL = m.Env.PyDict_SetItem(m, bE, bqJ, bqK)
	a = m.M
	if bqL < 0 {
		goto O
	}
	asw = m.G1
	bqM = *(*int32)(unsafe.Add(a, uint32(asw)+uint32(_consts[685])))
	bqN = *(*int32)(unsafe.Add(a, uint32(asw)+uint32(_consts[686])))
	bqO = m.Env.PyDict_SetItem(m, bE, bqM, bqN)
	a = m.M
	if bqO < 0 {
		goto O
	}
	asx = m.G1
	bqP = *(*int32)(unsafe.Add(a, uint32(asx)+uint32(_consts[687])))
	bqQ = *(*int32)(unsafe.Add(a, uint32(asx)+uint32(_consts[688])))
	bqR = m.Env.PyDict_SetItem(m, bE, bqP, bqQ)
	a = m.M
	if bqR < 0 {
		goto O
	}
	asy = m.G1
	bqS = *(*int32)(unsafe.Add(a, uint32(asy)+uint32(_consts[689])))
	bqT = *(*int32)(unsafe.Add(a, uint32(asy)+uint32(_consts[251])))
	bqU = m.Env.PyDict_SetItem(m, bE, bqS, bqT)
	a = m.M
	if bqU < 0 {
		goto O
	}
	asz = m.G1
	bqV = *(*int32)(unsafe.Add(a, uint32(asz)+uint32(_consts[250])))
	bqW = *(*int32)(unsafe.Add(a, uint32(asz)+uint32(_consts[82])))
	bqX = m.Env.PyDict_SetItem(m, bE, bqV, bqW)
	a = m.M
	if bqX < 0 {
		goto O
	}
	vI = m.G1
	E7 = 0
	bqY = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[690])))
	bqZ = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[253])))
	bq0 = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[1])))
	bq1 = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[691])))
	bx = Fn5688(m, vI+851040, E7, bqY, E7, bqZ, bq0, bq1)
	a = m.M
	if bx == E7 {
		goto O
	}
	bq2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	bq3 = m.G1
	bq4 = *(*int32)(unsafe.Add(a, uint32(bq3)+uint32(_consts[549])))
	asA = m.Env.PyObject_CallObject(m, bq4, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+56)) = asA
	if asA != 0 {
		goto Aj
	}
	E8 = 0
	aw5 = bx
	aw6 = E8
	aw7 = E8
	aw8 = E8
Ak:
	Ga = 0
	N = e
	O = b
	P = Ga
	Q = aw5
	R = bE
	S = Ga
	T = d
	U = c
	V = Ga
	W = 2343
	X = aw6
	Y = aw7
	Z = aw8
	goto e
O:
	zG = 0
	aw5 = zG
	aw6 = zG
	aw7 = zG
	aw8 = zG
	goto Ak
Aj:
	vJ = m.G1
	asB = 0
	bq5 = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[692])))
	bq6 = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[253])))
	bq7 = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[1])))
	bq8 = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[693])))
	E9 = Fn5688(m, vJ+851056, asB, bq5, asB, bq6, bq7, bq8)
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
	bq9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+76)) = bE
	bra = m.G2
	*(*int32)(unsafe.Add(a, uint32(bx)+72)) = bra + 2987
	brb = *(*int32)(unsafe.Add(a, uint32(bx)+56))
	*(*int32)(unsafe.Add(a, uint32(brb)+8)) = E9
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
	brc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	brd = m.G16
	bre = m.G1
	asC = *(*int32)(unsafe.Add(a, uint32(bre)+uint32(_consts[694])))
	if brc != brd {
		goto Al
	}
	brf = m.Env.PyDict_SetItem(m, c, asC, bx)
	a = m.M
	asD = brf
Am:
	if 0 <= asD {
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
	brg = m.Env.PyObject_SetItem(m, c, asC, bx)
	a = m.M
	asD = brg
	goto Am
An:
	asE = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < asE {
		goto o0
	}
	asF = asE + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = asF
	if asF != 0 {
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
	asG = m.G1
	brh = *(*int32)(unsafe.Add(a, uint32(asG)+uint32(_consts[255])))
	bri = *(*int32)(unsafe.Add(a, uint32(asG)+uint32(_consts[292])))
	brj = m.Env.PyDict_SetItem(m, cn, brh, bri)
	a = m.M
	if brj < 0 {
		goto aa
	}
	asH = m.G1
	brk = *(*int32)(unsafe.Add(a, uint32(asH)+uint32(_consts[695])))
	brl = *(*int32)(unsafe.Add(a, uint32(asH)+uint32(_consts[64])))
	brm = m.Env.PyDict_SetItem(m, cn, brk, brl)
	a = m.M
	if brm < 0 {
		goto aa
	}
	asI = m.G1
	brn = *(*int32)(unsafe.Add(a, uint32(asI)+uint32(_consts[689])))
	bro = *(*int32)(unsafe.Add(a, uint32(asI)+uint32(_consts[251])))
	brp = m.Env.PyDict_SetItem(m, cn, brn, bro)
	a = m.M
	if brp < 0 {
		goto aa
	}
	asJ = m.G1
	brq = *(*int32)(unsafe.Add(a, uint32(asJ)+uint32(_consts[250])))
	brr = *(*int32)(unsafe.Add(a, uint32(asJ)+uint32(_consts[292])))
	brs = m.Env.PyDict_SetItem(m, cn, brq, brr)
	a = m.M
	if brs < 0 {
		goto aa
	}
	vL = m.G1
	Fa = 0
	brt = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[696])))
	bru = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[253])))
	brv = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[1])))
	brw = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[697])))
	dx = Fn5688(m, vL+851072, Fa, brt, Fa, bru, brv, brw)
	a = m.M
	if dx == Fa {
		goto aa
	}
	brx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dx)
	a = m.M
	bry = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(bry)+uint32(_consts[698])))
	*(*int32)(unsafe.Add(a, uint32(dx)+64)) = Fb
	asK = *(*int32)(unsafe.Add(a, uint32(Fb)))
	if 1073741823 < asK {
		goto Ao
	}
	*(*int32)(unsafe.Add(a, uint32(Fb))) = asK + 1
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
	brz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	brA = m.G16
	brB = m.G1
	asL = *(*int32)(unsafe.Add(a, uint32(brB)+uint32(_consts[699])))
	if brz != brA {
		goto Ap
	}
	brC = m.Env.PyDict_SetItem(m, c, asL, dx)
	a = m.M
	asM = brC
Aq:
	if 0 <= asM {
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
	brD = m.Env.PyObject_SetItem(m, c, asL, dx)
	a = m.M
	asM = brD
	goto Aq
Ar:
	asN = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < asN {
		goto o1
	}
	asO = asN + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = asO
	if asO != 0 {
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
	asP = m.G1
	brE = *(*int32)(unsafe.Add(a, uint32(asP)+uint32(_consts[255])))
	brF = *(*int32)(unsafe.Add(a, uint32(asP)+uint32(_consts[292])))
	brG = m.Env.PyDict_SetItem(m, dy, brE, brF)
	a = m.M
	if brG < 0 {
		goto aH
	}
	asQ = m.G1
	brH = *(*int32)(unsafe.Add(a, uint32(asQ)+uint32(_consts[695])))
	brI = *(*int32)(unsafe.Add(a, uint32(asQ)+uint32(_consts[64])))
	brJ = m.Env.PyDict_SetItem(m, dy, brH, brI)
	a = m.M
	if brJ < 0 {
		goto aH
	}
	asR = m.G1
	brK = *(*int32)(unsafe.Add(a, uint32(asR)+uint32(_consts[250])))
	brL = *(*int32)(unsafe.Add(a, uint32(asR)+uint32(_consts[292])))
	brM = m.Env.PyDict_SetItem(m, dy, brK, brL)
	a = m.M
	if brM < 0 {
		goto aH
	}
	vN = m.G1
	Fc = 0
	brN = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[700])))
	brO = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[253])))
	brP = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[1])))
	brQ = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[701])))
	fr = Fn5688(m, vN+851088, Fc, brN, Fc, brO, brP, brQ)
	a = m.M
	if fr == Fc {
		goto aH
	}
	brR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fr)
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
	brS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	brT = m.G16
	brU = m.G1
	asS = *(*int32)(unsafe.Add(a, uint32(brU)+uint32(_consts[702])))
	if brS != brT {
		goto As
	}
	brV = m.Env.PyDict_SetItem(m, c, asS, fr)
	a = m.M
	asT = brV
At:
	if 0 <= asT {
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
	brW = m.Env.PyObject_SetItem(m, c, asS, fr)
	a = m.M
	asT = brW
	goto At
Au:
	asU = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < asU {
		goto o2
	}
	asV = asU + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = asV
	if asV != 0 {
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
	asW = m.G1
	brX = *(*int32)(unsafe.Add(a, uint32(asW)+uint32(_consts[558])))
	brY = *(*int32)(unsafe.Add(a, uint32(asW)+uint32(_consts[73])))
	brZ = m.Env.PyDict_SetItem(m, fs, brX, brY)
	a = m.M
	if brZ < 0 {
		goto cL
	}
	asX = m.G1
	br0 = *(*int32)(unsafe.Add(a, uint32(asX)+uint32(_consts[250])))
	br1 = *(*int32)(unsafe.Add(a, uint32(asX)+uint32(_consts[703])))
	br2 = m.Env.PyDict_SetItem(m, fs, br0, br1)
	a = m.M
	if br2 < 0 {
		goto cL
	}
	vP = m.G1
	Fd = 0
	br3 = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[704])))
	br4 = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[253])))
	br5 = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[1])))
	br6 = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[705])))
	ft = Fn5688(m, vP+851104, Fd, br3, Fd, br4, br5, br6)
	a = m.M
	if ft == Fd {
		goto cL
	}
	br7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ft)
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
	br8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br9 = m.G16
	bsa = m.G1
	asY = *(*int32)(unsafe.Add(a, uint32(bsa)+uint32(_consts[706])))
	if br8 != br9 {
		goto Av
	}
	bsb = m.Env.PyDict_SetItem(m, c, asY, ft)
	a = m.M
	asZ = bsb
Aw:
	if 0 <= asZ {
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
	bsc = m.Env.PyObject_SetItem(m, c, asY, ft)
	a = m.M
	asZ = bsc
	goto Aw
Ax:
	as0 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < as0 {
		goto o3
	}
	as1 = as0 + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = as1
	if as1 != 0 {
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
	as2 = m.G1
	bsd = *(*int32)(unsafe.Add(a, uint32(as2)+uint32(_consts[707])))
	bse = *(*int32)(unsafe.Add(a, uint32(as2)+uint32(_consts[104])))
	bsf = m.Env.PyDict_SetItem(m, bU, bsd, bse)
	a = m.M
	if bsf < 0 {
		goto P
	}
	as3 = m.G1
	bsg = *(*int32)(unsafe.Add(a, uint32(as3)+uint32(_consts[597])))
	bsh = *(*int32)(unsafe.Add(a, uint32(as3)+uint32(_consts[64])))
	bsi = m.Env.PyDict_SetItem(m, bU, bsg, bsh)
	a = m.M
	if bsi < 0 {
		goto P
	}
	as4 = m.G1
	bsj = *(*int32)(unsafe.Add(a, uint32(as4)+uint32(_consts[708])))
	bsk = *(*int32)(unsafe.Add(a, uint32(as4)+uint32(_consts[709])))
	bsl = m.Env.PyDict_SetItem(m, bU, bsj, bsk)
	a = m.M
	if bsl < 0 {
		goto P
	}
	as5 = m.G1
	bsm = *(*int32)(unsafe.Add(a, uint32(as5)+uint32(_consts[689])))
	bsn = *(*int32)(unsafe.Add(a, uint32(as5)+uint32(_consts[251])))
	bso = m.Env.PyDict_SetItem(m, bU, bsm, bsn)
	a = m.M
	if bso < 0 {
		goto P
	}
	as6 = m.G1
	bsp = *(*int32)(unsafe.Add(a, uint32(as6)+uint32(_consts[250])))
	bsq = *(*int32)(unsafe.Add(a, uint32(as6)+uint32(_consts[206])))
	bsr = m.Env.PyDict_SetItem(m, bU, bsp, bsq)
	a = m.M
	if bsr < 0 {
		goto P
	}
	vR = m.G1
	Fe = 0
	bss = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[710])))
	bst = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[253])))
	bsu = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[1])))
	bsv = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[711])))
	dz = Fn5688(m, vR+851120, Fe, bss, Fe, bst, bsu, bsv)
	a = m.M
	if dz == Fe {
		goto P
	}
	bsw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dz)
	a = m.M
	bsx = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(bsx)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(dz)+64)) = Ff
	as7 = *(*int32)(unsafe.Add(a, uint32(Ff)))
	if 1073741823 < as7 {
		goto Ay
	}
	*(*int32)(unsafe.Add(a, uint32(Ff))) = as7 + 1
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
	bsy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bsz = m.G16
	bsA = m.G1
	as8 = *(*int32)(unsafe.Add(a, uint32(bsA)+uint32(_consts[712])))
	if bsy != bsz {
		goto Az
	}
	bsB = m.Env.PyDict_SetItem(m, c, as8, dz)
	a = m.M
	as9 = bsB
AA:
	if 0 <= as9 {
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
	bsC = m.Env.PyObject_SetItem(m, c, as8, dz)
	a = m.M
	as9 = bsC
	goto AA
AB:
	ata = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < ata {
		goto o4
	}
	atb = ata + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = atb
	if atb != 0 {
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
	atc = m.G1
	bsD = *(*int32)(unsafe.Add(a, uint32(atc)+uint32(_consts[255])))
	bsE = *(*int32)(unsafe.Add(a, uint32(atc)+uint32(_consts[292])))
	bsF = m.Env.PyDict_SetItem(m, dA, bsD, bsE)
	a = m.M
	if bsF < 0 {
		goto aI
	}
	atd = m.G1
	bsG = *(*int32)(unsafe.Add(a, uint32(atd)+uint32(_consts[713])))
	bsH = *(*int32)(unsafe.Add(a, uint32(atd)+uint32(_consts[714])))
	bsI = m.Env.PyDict_SetItem(m, dA, bsG, bsH)
	a = m.M
	if bsI < 0 {
		goto aI
	}
	ate = m.G1
	bsJ = *(*int32)(unsafe.Add(a, uint32(ate)+uint32(_consts[250])))
	bsK = *(*int32)(unsafe.Add(a, uint32(ate)+uint32(_consts[292])))
	bsL = m.Env.PyDict_SetItem(m, dA, bsJ, bsK)
	a = m.M
	if bsL < 0 {
		goto aI
	}
	vT = m.G1
	Fg = 0
	bsM = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[715])))
	bsN = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[253])))
	bsO = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[1])))
	bsP = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[716])))
	fu = Fn5688(m, vT+851136, Fg, bsM, Fg, bsN, bsO, bsP)
	a = m.M
	if fu == Fg {
		goto aI
	}
	bsQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fu)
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
	bsR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bsS = m.G16
	bsT = m.G1
	atf = *(*int32)(unsafe.Add(a, uint32(bsT)+uint32(_consts[717])))
	if bsR != bsS {
		goto AC
	}
	bsU = m.Env.PyDict_SetItem(m, c, atf, fu)
	a = m.M
	atg = bsU
AD:
	if 0 <= atg {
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
	bsV = m.Env.PyObject_SetItem(m, c, atf, fu)
	a = m.M
	atg = bsV
	goto AD
AE:
	ath = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < ath {
		goto o5
	}
	ati = ath + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = ati
	if ati != 0 {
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
	atj = m.G1
	bsW = *(*int32)(unsafe.Add(a, uint32(atj)+uint32(_consts[255])))
	bsX = *(*int32)(unsafe.Add(a, uint32(atj)+uint32(_consts[292])))
	bsY = m.Env.PyDict_SetItem(m, co, bsW, bsX)
	a = m.M
	if bsY < 0 {
		goto o6
	}
	atk = m.G1
	bsZ = *(*int32)(unsafe.Add(a, uint32(atk)+uint32(_consts[713])))
	bs0 = *(*int32)(unsafe.Add(a, uint32(atk)+uint32(_consts[718])))
	bs1 = m.Env.PyDict_SetItem(m, co, bsZ, bs0)
	a = m.M
	if bs1 < 0 {
		goto o6
	}
	atl = m.G1
	bs2 = *(*int32)(unsafe.Add(a, uint32(atl)+uint32(_consts[250])))
	bs3 = *(*int32)(unsafe.Add(a, uint32(atl)+uint32(_consts[292])))
	bs4 = m.Env.PyDict_SetItem(m, co, bs2, bs3)
	a = m.M
	if bs4 < 0 {
		goto o7
	}
	vV = m.G1
	Fh = 0
	bs5 = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[719])))
	bs6 = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[253])))
	bs7 = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[1])))
	bs8 = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[720])))
	fv = Fn5688(m, vV+851152, Fh, bs5, Fh, bs6, bs7, bs8)
	a = m.M
	if fv == Fh {
		goto o7
	}
	bs9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fv)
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
	bta = *(*int32)(unsafe.Add(a, uint32(c)+4))
	btb = m.G16
	btc = m.G1
	atm = *(*int32)(unsafe.Add(a, uint32(btc)+uint32(_consts[721])))
	if bta != btb {
		goto AF
	}
	btd = m.Env.PyDict_SetItem(m, c, atm, fv)
	a = m.M
	atn = btd
AG:
	if 0 <= atn {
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
	bte = m.Env.PyObject_SetItem(m, c, atm, fv)
	a = m.M
	atn = bte
	goto AG
AH:
	ato = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < ato {
		goto o8
	}
	atp = ato + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = atp
	if atp != 0 {
		goto o8
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
o8:
	atq = m.G1
	btf = *(*int32)(unsafe.Add(a, uint32(atq)+uint32(_consts[4])))
	btg = *(*int32)(unsafe.Add(a, uint32(atq)+uint32(_consts[315])))
	bth = m.G8
	jj = Fn5692(m, bth, btg, btf, c)
	a = m.M
	if jj == 0 {
		u = d
		v = c
		w = 396
		goto c
	}
	bti = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jj)
	a = m.M
	Fn5699(m, d, jj)
	a = m.M
	atr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < atr {
		goto o9
	}
	ats = atr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ats
	if ats != 0 {
		goto o9
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o9:
	att = m.G1
	btj = *(*int32)(unsafe.Add(a, uint32(att)+uint32(_consts[1])))
	btk = *(*int32)(unsafe.Add(a, uint32(att)+uint32(_consts[315])))
	btl = m.Env.PyDict_SetItem(m, btj, btk, jj)
	a = m.M
	if !(0 <= btl) {
		Fi = 0
		bF = Fi
		bG = jj
		bH = Fi
		bI = c
		bJ = Fi
		bK = 396
		goto x
	}
	atu = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < atu {
		goto pa
	}
	atv = atu + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = atv
	if atv != 0 {
		goto pa
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
pa:
	atw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < atw {
		goto pb
	}
	atx = atw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = atx
	if atx != 0 {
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
	aty = 0
	btm = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[722])))
	btn = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[253])))
	bto = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[1])))
	btp = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[723])))
	l1 = Fn5688(m, vX+851168, aty, btm, aty, btn, bto, btp)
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
	btq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l1)
	a = m.M
	btr = m.G1
	bts = *(*int32)(unsafe.Add(a, uint32(btr)+uint32(_consts[724])))
	btt = m.Env.PyDict_SetItem(m, as, bts, l1)
	a = m.M
	if !(0 <= btt) {
		Fj = 0
		bF = Fj
		bG = l1
		bH = Fj
		bI = as
		bJ = Fj
		bK = 2658
		goto x
	}
	atz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < atz {
		goto pd
	}
	atA = atz + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = atA
	if atA != 0 {
		goto pd
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
pd:
	Fk = 0
	vY = m.G1
	btu = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[722])))
	btv = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[253])))
	btw = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[1])))
	btx = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[725])))
	l2 = Fn5688(m, vY+851184, Fk, btu, Fk, btv, btw, btx)
	a = m.M
	if l2 == 0 {
		u = Fk
		v = as
		w = 2659
		goto c
	}
	bty = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l2)
	a = m.M
	btz = m.G1
	btA = *(*int32)(unsafe.Add(a, uint32(btz)+uint32(_consts[726])))
	btB = m.Env.PyDict_SetItem(m, as, btA, l2)
	a = m.M
	if !(0 <= btB) {
		Fl = 0
		bF = Fl
		bG = l2
		bH = Fl
		bI = as
		bJ = Fl
		bK = 2658
		goto x
	}
	atB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < atB {
		goto pe
	}
	atC = atB + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = atC
	if atC != 0 {
		goto pe
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
pe:
	Fm = 0
	vZ = m.G1
	btC = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[722])))
	btD = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[253])))
	btE = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[1])))
	btF = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[727])))
	l3 = Fn5688(m, vZ+851200, Fm, btC, Fm, btD, btE, btF)
	a = m.M
	if l3 == 0 {
		u = Fm
		v = as
		w = 2660
		goto c
	}
	btG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l3)
	a = m.M
	btH = m.G1
	btI = *(*int32)(unsafe.Add(a, uint32(btH)+uint32(_consts[728])))
	btJ = m.Env.PyDict_SetItem(m, as, btI, l3)
	a = m.M
	if !(0 <= btJ) {
		Fn = 0
		bF = Fn
		bG = l3
		bH = Fn
		bI = as
		bJ = Fn
		bK = 2658
		goto x
	}
	atD = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < atD {
		goto pf
	}
	atE = atD + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = atE
	if atE != 0 {
		goto pf
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
pf:
	Fo = 0
	v0 = m.G1
	btK = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[722])))
	btL = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[253])))
	btM = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[1])))
	btN = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[729])))
	l4 = Fn5688(m, v0+851216, Fo, btK, Fo, btL, btM, btN)
	a = m.M
	if l4 == 0 {
		u = Fo
		v = as
		w = 2661
		goto c
	}
	btO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l4)
	a = m.M
	btP = m.G1
	btQ = *(*int32)(unsafe.Add(a, uint32(btP)+uint32(_consts[730])))
	btR = m.Env.PyDict_SetItem(m, as, btQ, l4)
	a = m.M
	if !(0 <= btR) {
		Fp = 0
		bF = Fp
		bG = l4
		bH = Fp
		bI = as
		bJ = Fp
		bK = 2658
		goto x
	}
	atF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < atF {
		goto pg
	}
	atG = atF + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = atG
	if atG != 0 {
		goto pg
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
pg:
	Fq = 0
	v1 = m.G1
	btS = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[722])))
	btT = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[253])))
	btU = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[1])))
	btV = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[731])))
	l5 = Fn5688(m, v1+851232, Fq, btS, Fq, btT, btU, btV)
	a = m.M
	if l5 == 0 {
		u = Fq
		v = as
		w = 2662
		goto c
	}
	btW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l5)
	a = m.M
	btX = m.G1
	btY = *(*int32)(unsafe.Add(a, uint32(btX)+uint32(_consts[732])))
	btZ = m.Env.PyDict_SetItem(m, as, btY, l5)
	a = m.M
	if !(0 <= btZ) {
		Fr = 0
		bF = Fr
		bG = l5
		bH = Fr
		bI = as
		bJ = Fr
		bK = 2658
		goto x
	}
	atH = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < atH {
		goto ph
	}
	atI = atH + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = atI
	if atI != 0 {
		goto ph
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
ph:
	Fs = 0
	v2 = m.G1
	bt0 = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[722])))
	bt1 = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[253])))
	bt2 = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[1])))
	bt3 = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[733])))
	l6 = Fn5688(m, v2+851248, Fs, bt0, Fs, bt1, bt2, bt3)
	a = m.M
	if l6 == 0 {
		u = Fs
		v = as
		w = 2663
		goto c
	}
	bt4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l6)
	a = m.M
	bt5 = m.G1
	bt6 = *(*int32)(unsafe.Add(a, uint32(bt5)+uint32(_consts[734])))
	bt7 = m.Env.PyDict_SetItem(m, as, bt6, l6)
	a = m.M
	if !(0 <= bt7) {
		Ft = 0
		bF = Ft
		bG = l6
		bH = Ft
		bI = as
		bJ = Ft
		bK = 2658
		goto x
	}
	atJ = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < atJ {
		goto pi
	}
	atK = atJ + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = atK
	if atK != 0 {
		goto pi
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
pi:
	Fu = 0
	v3 = m.G1
	bt8 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[722])))
	bt9 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[253])))
	bua = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[1])))
	bub = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[735])))
	l7 = Fn5688(m, v3+851264, Fu, bt8, Fu, bt9, bua, bub)
	a = m.M
	if l7 == 0 {
		u = Fu
		v = as
		w = 2664
		goto c
	}
	buc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l7)
	a = m.M
	bud = m.G1
	bue = *(*int32)(unsafe.Add(a, uint32(bud)+uint32(_consts[736])))
	buf = m.Env.PyDict_SetItem(m, as, bue, l7)
	a = m.M
	if !(0 <= buf) {
		Fv = 0
		bF = Fv
		bG = l7
		bH = Fv
		bI = as
		bJ = Fv
		bK = 2658
		goto x
	}
	atL = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < atL {
		goto pj
	}
	atM = atL + -1
	*(*int32)(unsafe.Add(a, uint32(l7))) = atM
	if atM != 0 {
		goto pj
	}
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
pj:
	Fw = 0
	v4 = m.G1
	bug = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[722])))
	buh = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[253])))
	bui = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[1])))
	buj = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[737])))
	l8 = Fn5688(m, v4+851280, Fw, bug, Fw, buh, bui, buj)
	a = m.M
	if l8 == 0 {
		u = Fw
		v = as
		w = 2665
		goto c
	}
	buk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l8)
	a = m.M
	bul = m.G1
	bum = *(*int32)(unsafe.Add(a, uint32(bul)+uint32(_consts[738])))
	bun = m.Env.PyDict_SetItem(m, as, bum, l8)
	a = m.M
	if !(0 <= bun) {
		Fx = 0
		bF = Fx
		bG = l8
		bH = Fx
		bI = as
		bJ = Fx
		bK = 2658
		goto x
	}
	atN = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < atN {
		goto pk
	}
	atO = atN + -1
	*(*int32)(unsafe.Add(a, uint32(l8))) = atO
	if atO != 0 {
		goto pk
	}
	m.Env.X_Py_Dealloc(m, l8)
	a = m.M
pk:
	atP = 0
	atQ = m.G1
	buo = *(*int32)(unsafe.Add(a, uint32(atQ)+uint32(_consts[1])))
	bup = *(*int32)(unsafe.Add(a, uint32(atQ)+uint32(_consts[739])))
	buq = m.Env.PyDict_SetItem(m, buo, bup, as)
	a = m.M
	if !(atP <= buq) {
		u = atP
		v = as
		w = 2654
		goto c
	}
	atR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < atR {
		goto pl
	}
	atS = atR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = atS
	if atS != 0 {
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
	atT = m.G1
	bur = *(*int32)(unsafe.Add(a, uint32(atT)+uint32(_consts[255])))
	bus = *(*int32)(unsafe.Add(a, uint32(atT)+uint32(_consts[292])))
	but = m.Env.PyDict_SetItem(m, cp, bur, bus)
	a = m.M
	if but < 0 {
		goto cQ
	}
	atU = m.G1
	buu = *(*int32)(unsafe.Add(a, uint32(atU)+uint32(_consts[740])))
	buv = *(*int32)(unsafe.Add(a, uint32(atU)+uint32(_consts[741])))
	buw = m.Env.PyDict_SetItem(m, cp, buu, buv)
	a = m.M
	if buw < 0 {
		goto cQ
	}
	atV = m.G1
	bux = *(*int32)(unsafe.Add(a, uint32(atV)+uint32(_consts[250])))
	buy = *(*int32)(unsafe.Add(a, uint32(atV)+uint32(_consts[292])))
	buz = m.Env.PyDict_SetItem(m, cp, bux, buy)
	a = m.M
	if buz < 0 {
		goto cQ
	}
	v5 = m.G1
	atW = 0
	buA = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[742])))
	buB = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[253])))
	buC = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[1])))
	buD = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[743])))
	jk = Fn5688(m, v5+851296, atW, buA, atW, buB, buC, buD)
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
	buE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jk)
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
	atX = m.G1
	buF = *(*int32)(unsafe.Add(a, uint32(atX)+uint32(_consts[1])))
	buG = *(*int32)(unsafe.Add(a, uint32(atX)+uint32(_consts[742])))
	buH = m.Env.PyDict_SetItem(m, buF, buG, jk)
	a = m.M
	if !(0 <= buH) {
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
	atY = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < atY {
		goto pm
	}
	atZ = atY + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = atZ
	if atZ != 0 {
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
	at0 = m.G1
	buI = *(*int32)(unsafe.Add(a, uint32(at0)+uint32(_consts[740])))
	buJ = *(*int32)(unsafe.Add(a, uint32(at0)+uint32(_consts[744])))
	buK = m.Env.PyDict_SetItem(m, fw, buI, buJ)
	a = m.M
	if buK < 0 {
		goto cS
	}
	at1 = m.G1
	buL = *(*int32)(unsafe.Add(a, uint32(at1)+uint32(_consts[250])))
	buM = *(*int32)(unsafe.Add(a, uint32(at1)+uint32(_consts[251])))
	buN = m.Env.PyDict_SetItem(m, fw, buL, buM)
	a = m.M
	if buN < 0 {
		goto cS
	}
	v7 = m.G1
	Fz = 0
	buO = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[745])))
	buP = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[253])))
	buQ = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[1])))
	buR = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[746])))
	jl = Fn5688(m, v7+851312, Fz, buO, Fz, buP, buQ, buR)
	a = m.M
	if jl == Fz {
		goto cS
	}
	buS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jl)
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
	at2 = 0
	at3 = m.G1
	buT = *(*int32)(unsafe.Add(a, uint32(at3)+uint32(_consts[1])))
	buU = *(*int32)(unsafe.Add(a, uint32(at3)+uint32(_consts[745])))
	buV = m.Env.PyDict_SetItem(m, buT, buU, jl)
	a = m.M
	if at2 <= buV {
		goto AK
	}
	u = at2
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
	at4 = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < at4 {
		goto pn
	}
	at5 = at4 + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = at5
	if at5 != 0 {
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
	at6 = m.G1
	buW = *(*int32)(unsafe.Add(a, uint32(at6)+uint32(_consts[747])))
	buX = *(*int32)(unsafe.Add(a, uint32(at6)+uint32(_consts[748])))
	buY = m.Env.PyDict_SetItem(m, dB, buW, buX)
	a = m.M
	if buY < 0 {
		goto po
	}
	at7 = m.G1
	buZ = *(*int32)(unsafe.Add(a, uint32(at7)+uint32(_consts[250])))
	bu0 = *(*int32)(unsafe.Add(a, uint32(at7)+uint32(_consts[749])))
	bu1 = m.Env.PyDict_SetItem(m, dB, buZ, bu0)
	a = m.M
	if bu1 < 0 {
		goto po
	}
	v9 = m.G1
	at8 = 0
	bu2 = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[750])))
	bu3 = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[253])))
	bu4 = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[1])))
	bu5 = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[751])))
	jm = Fn5688(m, v9+851328, at8, bu2, at8, bu3, bu4, bu5)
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
	bu6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jm)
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
	at9 = m.G1
	bu7 = *(*int32)(unsafe.Add(a, uint32(at9)+uint32(_consts[1])))
	bu8 = *(*int32)(unsafe.Add(a, uint32(at9)+uint32(_consts[750])))
	bu9 = m.Env.PyDict_SetItem(m, bu7, bu8, jm)
	a = m.M
	if !(0 <= bu9) {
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
	aua = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < aua {
		goto pp
	}
	aub = aua + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = aub
	if aub != 0 {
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
	auc = m.G1
	bva = *(*int32)(unsafe.Add(a, uint32(auc)+uint32(_consts[255])))
	bvb = *(*int32)(unsafe.Add(a, uint32(auc)+uint32(_consts[292])))
	bvc = m.Env.PyDict_SetItem(m, cq, bva, bvb)
	a = m.M
	if bvc < 0 {
		goto ab
	}
	aud = m.G1
	bvd = *(*int32)(unsafe.Add(a, uint32(aud)+uint32(_consts[740])))
	bve = *(*int32)(unsafe.Add(a, uint32(aud)+uint32(_consts[752])))
	bvf = m.Env.PyDict_SetItem(m, cq, bvd, bve)
	a = m.M
	if bvf < 0 {
		goto ab
	}
	aue = m.G1
	bvg = *(*int32)(unsafe.Add(a, uint32(aue)+uint32(_consts[603])))
	bvh = *(*int32)(unsafe.Add(a, uint32(aue)+uint32(_consts[753])))
	bvi = m.Env.PyDict_SetItem(m, cq, bvg, bvh)
	a = m.M
	if bvi < 0 {
		goto ab
	}
	auf = m.G1
	bvj = *(*int32)(unsafe.Add(a, uint32(auf)+uint32(_consts[250])))
	bvk = *(*int32)(unsafe.Add(a, uint32(auf)+uint32(_consts[292])))
	bvl = m.Env.PyDict_SetItem(m, cq, bvj, bvk)
	a = m.M
	if bvl < 0 {
		goto ab
	}
	wb = m.G1
	FB = 0
	bvm = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[754])))
	bvn = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[253])))
	bvo = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[1])))
	bvp = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[755])))
	jn = Fn5688(m, wb+851344, FB, bvm, FB, bvn, bvo, bvp)
	a = m.M
	if jn == FB {
		goto ab
	}
	bvq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jn)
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
	aug = 0
	auh = m.G1
	bvr = *(*int32)(unsafe.Add(a, uint32(auh)+uint32(_consts[1])))
	bvs = *(*int32)(unsafe.Add(a, uint32(auh)+uint32(_consts[754])))
	bvt = m.Env.PyDict_SetItem(m, bvr, bvs, jn)
	a = m.M
	if aug <= bvt {
		goto AM
	}
	u = aug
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
	aui = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < aui {
		goto pq
	}
	auj = aui + -1
	*(*int32)(unsafe.Add(a, uint32(jn))) = auj
	if auj != 0 {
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
	auk = m.G1
	bvu = *(*int32)(unsafe.Add(a, uint32(auk)+uint32(_consts[558])))
	bvv = *(*int32)(unsafe.Add(a, uint32(auk)+uint32(_consts[73])))
	bvw = m.Env.PyDict_SetItem(m, cr, bvu, bvv)
	a = m.M
	if bvw < 0 {
		goto cW
	}
	aul = m.G1
	bvx = *(*int32)(unsafe.Add(a, uint32(aul)+uint32(_consts[255])))
	bvy = *(*int32)(unsafe.Add(a, uint32(aul)+uint32(_consts[292])))
	bvz = m.Env.PyDict_SetItem(m, cr, bvx, bvy)
	a = m.M
	if bvz < 0 {
		goto cW
	}
	aum = m.G1
	bvA = *(*int32)(unsafe.Add(a, uint32(aum)+uint32(_consts[250])))
	bvB = *(*int32)(unsafe.Add(a, uint32(aum)+uint32(_consts[292])))
	bvC = m.Env.PyDict_SetItem(m, cr, bvA, bvB)
	a = m.M
	if bvC < 0 {
		goto cW
	}
	wd = m.G1
	aun = 0
	bvD = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[756])))
	bvE = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[253])))
	bvF = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[1])))
	bvG = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[757])))
	jo = Fn5688(m, wd+851360, aun, bvD, aun, bvE, bvF, bvG)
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
	bvH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jo)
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
	auo = m.G1
	bvI = *(*int32)(unsafe.Add(a, uint32(auo)+uint32(_consts[1])))
	bvJ = *(*int32)(unsafe.Add(a, uint32(auo)+uint32(_consts[756])))
	bvK = m.Env.PyDict_SetItem(m, bvI, bvJ, jo)
	a = m.M
	if !(0 <= bvK) {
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
	aup = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < aup {
		goto pr
	}
	auq = aup + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = auq
	if auq != 0 {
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
	aur = m.G1
	bvL = *(*int32)(unsafe.Add(a, uint32(aur)+uint32(_consts[304])))
	bvM = *(*int32)(unsafe.Add(a, uint32(aur)+uint32(_consts[64])))
	bvN = m.Env.PyDict_SetItem(m, fx, bvL, bvM)
	a = m.M
	if bvN < 0 {
		goto cY
	}
	aus = m.G1
	bvO = *(*int32)(unsafe.Add(a, uint32(aus)+uint32(_consts[250])))
	bvP = *(*int32)(unsafe.Add(a, uint32(aus)+uint32(_consts[758])))
	bvQ = m.Env.PyDict_SetItem(m, fx, bvO, bvP)
	a = m.M
	if bvQ < 0 {
		goto cY
	}
	wf = m.G1
	FD = 0
	bvR = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[759])))
	bvS = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[253])))
	bvT = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[1])))
	bvU = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[760])))
	jp = Fn5688(m, wf+851376, FD, bvR, FD, bvS, bvT, bvU)
	a = m.M
	if jp == FD {
		goto cY
	}
	bvV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jp)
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
	aut = 0
	auu = m.G1
	bvW = *(*int32)(unsafe.Add(a, uint32(auu)+uint32(_consts[1])))
	bvX = *(*int32)(unsafe.Add(a, uint32(auu)+uint32(_consts[759])))
	bvY = m.Env.PyDict_SetItem(m, bvW, bvX, jp)
	a = m.M
	if aut <= bvY {
		goto AO
	}
	u = aut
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
	auv = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < auv {
		goto ps
	}
	auw = auv + -1
	*(*int32)(unsafe.Add(a, uint32(jp))) = auw
	if auw != 0 {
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
	aux = m.G1
	bvZ = *(*int32)(unsafe.Add(a, uint32(aux)+uint32(_consts[255])))
	bv0 = *(*int32)(unsafe.Add(a, uint32(aux)+uint32(_consts[82])))
	bv1 = m.Env.PyDict_SetItem(m, cs, bvZ, bv0)
	a = m.M
	if bv1 < 0 {
		goto c0
	}
	auy = m.G1
	bv2 = *(*int32)(unsafe.Add(a, uint32(auy)+uint32(_consts[761])))
	bv3 = *(*int32)(unsafe.Add(a, uint32(auy)+uint32(_consts[762])))
	bv4 = m.Env.PyDict_SetItem(m, cs, bv2, bv3)
	a = m.M
	if bv4 < 0 {
		goto c0
	}
	auz = m.G1
	bv5 = *(*int32)(unsafe.Add(a, uint32(auz)+uint32(_consts[250])))
	bv6 = *(*int32)(unsafe.Add(a, uint32(auz)+uint32(_consts[763])))
	bv7 = m.Env.PyDict_SetItem(m, cs, bv5, bv6)
	a = m.M
	if bv7 < 0 {
		goto c0
	}
	wh = m.G1
	auA = 0
	bv8 = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[764])))
	bv9 = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[253])))
	bwa = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[1])))
	bwb = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[765])))
	jq = Fn5688(m, wh+851392, auA, bv8, auA, bv9, bwa, bwb)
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
	bwc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jq)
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
	auB = m.G1
	bwd = *(*int32)(unsafe.Add(a, uint32(auB)+uint32(_consts[1])))
	bwe = *(*int32)(unsafe.Add(a, uint32(auB)+uint32(_consts[764])))
	bwf = m.Env.PyDict_SetItem(m, bwd, bwe, jq)
	a = m.M
	if !(0 <= bwf) {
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
	auC = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < auC {
		goto pt
	}
	auD = auC + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = auD
	if auD != 0 {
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
	auE = m.G1
	bwg = *(*int32)(unsafe.Add(a, uint32(auE)+uint32(_consts[766])))
	bwh = *(*int32)(unsafe.Add(a, uint32(auE)+uint32(_consts[767])))
	bwi = m.Env.PyDict_SetItem(m, fy, bwg, bwh)
	a = m.M
	if bwi < 0 {
		goto c2
	}
	auF = m.G1
	bwj = *(*int32)(unsafe.Add(a, uint32(auF)+uint32(_consts[250])))
	bwk = *(*int32)(unsafe.Add(a, uint32(auF)+uint32(_consts[768])))
	bwl = m.Env.PyDict_SetItem(m, fy, bwj, bwk)
	a = m.M
	if bwl < 0 {
		goto c2
	}
	wj = m.G1
	FF = 0
	bwm = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[769])))
	bwn = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[253])))
	bwo = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[1])))
	bwp = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[770])))
	jr = Fn5688(m, wj+851408, FF, bwm, FF, bwn, bwo, bwp)
	a = m.M
	if jr == FF {
		goto c2
	}
	bwq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jr)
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
	auG = 0
	auH = m.G1
	bwr = *(*int32)(unsafe.Add(a, uint32(auH)+uint32(_consts[1])))
	bws = *(*int32)(unsafe.Add(a, uint32(auH)+uint32(_consts[769])))
	bwt = m.Env.PyDict_SetItem(m, bwr, bws, jr)
	a = m.M
	if auG <= bwt {
		goto AQ
	}
	u = auG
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
	auI = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < auI {
		goto pu
	}
	auJ = auI + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = auJ
	if auJ != 0 {
		goto pu
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
pu:
	zB = m.G1
	bwu = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[4])))
	auK = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[762])))
	bwv = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[253])))
	bww = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[771])))
	aj = Fn5691(m, 0, bwu, auK, auK, bwv, bww)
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
	auL = m.G1
	bwx = *(*int32)(unsafe.Add(a, uint32(auL)+uint32(_consts[772])))
	bwy = *(*int32)(unsafe.Add(a, uint32(auL)+uint32(_consts[773])))
	bwz = m.Env.PyDict_SetItem(m, fz, bwx, bwy)
	a = m.M
	if bwz < 0 {
		goto c4
	}
	auM = m.G1
	bwA = *(*int32)(unsafe.Add(a, uint32(auM)+uint32(_consts[774])))
	bwB = *(*int32)(unsafe.Add(a, uint32(auM)+uint32(_consts[775])))
	bwC = m.Env.PyDict_SetItem(m, fz, bwA, bwB)
	a = m.M
	if bwC < 0 {
		goto c4
	}
	bwD = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bwE = m.G16
	bwF = m.G1
	auN = *(*int32)(unsafe.Add(a, uint32(bwF)+uint32(_consts[320])))
	if bwD != bwE {
		goto AR
	}
	bwG = m.Env.PyDict_SetItem(m, aj, auN, fz)
	a = m.M
	auO = bwG
AS:
	if auO < 0 {
		goto c4
	}
	auP = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < auP {
		goto pv
	}
	auQ = auP + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = auQ
	if auQ != 0 {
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
	bwH = m.Env.PyObject_SetItem(m, aj, auN, fz)
	a = m.M
	auO = bwH
	goto AS
AT:
	auR = m.G1
	bwI = *(*int32)(unsafe.Add(a, uint32(auR)+uint32(_consts[250])))
	bwJ = *(*int32)(unsafe.Add(a, uint32(auR)+uint32(_consts[284])))
	bwK = m.Env.PyDict_SetItem(m, js, bwI, bwJ)
	a = m.M
	if bwK < 0 {
		goto pw
	}
	wl = m.G1
	FG = 0
	bwL = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[776])))
	bwM = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[253])))
	bwN = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[1])))
	bwO = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[777])))
	fA = Fn5688(m, wl+851424, FG, bwL, FG, bwM, bwN, bwO)
	a = m.M
	if fA == FG {
		goto pw
	}
	bwP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fA)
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
	bwQ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bwR = m.G16
	bwS = m.G1
	auS = *(*int32)(unsafe.Add(a, uint32(bwS)+uint32(_consts[331])))
	if bwQ != bwR {
		goto AU
	}
	bwT = m.Env.PyDict_SetItem(m, aj, auS, fA)
	a = m.M
	auT = bwT
AV:
	if 0 <= auT {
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
	bwU = m.Env.PyObject_SetItem(m, aj, auS, fA)
	a = m.M
	auT = bwU
	goto AV
AW:
	auU = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < auU {
		goto px
	}
	auV = auU + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = auV
	if auV != 0 {
		goto px
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
px:
	bwV = m.G1
	bwW = *(*int32)(unsafe.Add(a, uint32(bwV)+uint32(_consts[151])))
	l9 = Fn5681(m, bwW)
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
	auW = m.G1
	bwX = *(*int32)(unsafe.Add(a, uint32(auW)+uint32(_consts[778])))
	bwY = *(*int32)(unsafe.Add(a, uint32(auW)+uint32(_consts[278])))
	bwZ = m.Env.PyDict_SetItem(m, fB, bwX, bwY)
	a = m.M
	if bwZ < 0 {
		goto c6
	}
	auX = m.G1
	bw0 = *(*int32)(unsafe.Add(a, uint32(auX)+uint32(_consts[250])))
	bw1 = *(*int32)(unsafe.Add(a, uint32(auX)+uint32(_consts[779])))
	bw2 = m.Env.PyDict_SetItem(m, fB, bw0, bw1)
	a = m.M
	if bw2 < 0 {
		goto c6
	}
	wo = m.G1
	FH = 0
	bw3 = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[780])))
	bw4 = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[253])))
	bw5 = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[1])))
	bw6 = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[781])))
	ma = Fn5688(m, wo+851440, FH, bw3, FH, bw4, bw5, bw6)
	a = m.M
	if ma == FH {
		goto c6
	}
	bw7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ma)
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
	mb = Fn5687(m, l9, b+52, -2147483647)
	a = m.M
	auY = *(*int32)(unsafe.Add(a, uint32(ma)))
	if 1073741823 < auY {
		goto pz
	}
	auZ = auY + -1
	*(*int32)(unsafe.Add(a, uint32(ma))) = auZ
	if auZ != 0 {
		goto pz
	}
	m.Env.X_Py_Dealloc(m, ma)
	a = m.M
pz:
	au0 = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 1073741823 < au0 {
		goto pA
	}
	au1 = au0 + -1
	*(*int32)(unsafe.Add(a, uint32(l9))) = au1
	if au1 != 0 {
		goto pA
	}
	m.Env.X_Py_Dealloc(m, l9)
	a = m.M
pA:
	if mb == 0 {
		goto py
	}
	bw8 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bw9 = m.G16
	bxa = m.G1
	au2 = *(*int32)(unsafe.Add(a, uint32(bxa)+uint32(_consts[782])))
	if bw8 != bw9 {
		goto AY
	}
	bxb = m.Env.PyDict_SetItem(m, aj, au2, mb)
	a = m.M
	au3 = bxb
AZ:
	if 0 <= au3 {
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
	bxc = m.Env.PyObject_SetItem(m, aj, au2, mb)
	a = m.M
	au3 = bxc
	goto AZ
A0:
	au4 = *(*int32)(unsafe.Add(a, uint32(mb)))
	if 1073741823 < au4 {
		goto pB
	}
	au5 = au4 + -1
	*(*int32)(unsafe.Add(a, uint32(mb))) = au5
	if au5 != 0 {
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
	au6 = m.G1
	bxd = *(*int32)(unsafe.Add(a, uint32(au6)+uint32(_consts[778])))
	bxe = *(*int32)(unsafe.Add(a, uint32(au6)+uint32(_consts[278])))
	bxf = m.Env.PyDict_SetItem(m, fC, bxd, bxe)
	a = m.M
	if bxf < 0 {
		goto c8
	}
	au7 = m.G1
	bxg = *(*int32)(unsafe.Add(a, uint32(au7)+uint32(_consts[250])))
	bxh = *(*int32)(unsafe.Add(a, uint32(au7)+uint32(_consts[763])))
	bxi = m.Env.PyDict_SetItem(m, fC, bxg, bxh)
	a = m.M
	if bxi < 0 {
		goto c8
	}
	wr = m.G1
	FI = 0
	bxj = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[783])))
	bxk = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[253])))
	bxl = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[1])))
	bxm = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[784])))
	fD = Fn5688(m, wr+851456, FI, bxj, FI, bxk, bxl, bxm)
	a = m.M
	if fD == FI {
		goto c8
	}
	bxn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fD)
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
	bxo = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bxp = m.G16
	bxq = m.G1
	au8 = *(*int32)(unsafe.Add(a, uint32(bxq)+uint32(_consts[785])))
	if bxo != bxp {
		goto A1
	}
	bxr = m.Env.PyDict_SetItem(m, aj, au8, fD)
	a = m.M
	au9 = bxr
A2:
	ava = 0
	if ava <= au9 {
		goto A3
	}
	mc = 0
	N = e
	O = b
	P = mc
	Q = mc
	R = fD
	S = mc
	T = ava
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
	bxs = m.Env.PyObject_SetItem(m, aj, au8, fD)
	a = m.M
	au9 = bxs
	goto A2
A3:
	avb = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < avb {
		goto pC
	}
	avc = avb + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = avc
	if avc != 0 {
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
	avd = m.G1
	bxt = *(*int32)(unsafe.Add(a, uint32(avd)+uint32(_consts[255])))
	bxu = *(*int32)(unsafe.Add(a, uint32(avd)+uint32(_consts[82])))
	bxv = m.Env.PyDict_SetItem(m, fE, bxt, bxu)
	a = m.M
	if bxv < 0 {
		goto da
	}
	ave = m.G1
	bxw = *(*int32)(unsafe.Add(a, uint32(ave)+uint32(_consts[250])))
	bxx = *(*int32)(unsafe.Add(a, uint32(ave)+uint32(_consts[767])))
	bxy = m.Env.PyDict_SetItem(m, fE, bxw, bxx)
	a = m.M
	if bxy < 0 {
		goto da
	}
	wt = m.G1
	FJ = 0
	bxz = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[786])))
	bxA = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[253])))
	bxB = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[1])))
	bxC = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[787])))
	fF = Fn5688(m, wt+851472, FJ, bxz, FJ, bxA, bxB, bxC)
	a = m.M
	if fF == FJ {
		goto da
	}
	bxD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fF)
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
	bxE = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bxF = m.G16
	bxG = m.G1
	avf = *(*int32)(unsafe.Add(a, uint32(bxG)+uint32(_consts[788])))
	if bxE != bxF {
		goto A4
	}
	bxH = m.Env.PyDict_SetItem(m, aj, avf, fF)
	a = m.M
	avg = bxH
A5:
	if 0 <= avg {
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
	bxI = m.Env.PyObject_SetItem(m, aj, avf, fF)
	a = m.M
	avg = bxI
	goto A5
A6:
	avh = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < avh {
		goto pD
	}
	avi = avh + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = avi
	if avi != 0 {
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
	avj = m.G1
	bxJ = *(*int32)(unsafe.Add(a, uint32(avj)+uint32(_consts[255])))
	bxK = *(*int32)(unsafe.Add(a, uint32(avj)+uint32(_consts[789])))
	bxL = m.Env.PyDict_SetItem(m, fG, bxJ, bxK)
	a = m.M
	if bxL < 0 {
		goto dc
	}
	avk = m.G1
	bxM = *(*int32)(unsafe.Add(a, uint32(avk)+uint32(_consts[250])))
	bxN = *(*int32)(unsafe.Add(a, uint32(avk)+uint32(_consts[82])))
	bxO = m.Env.PyDict_SetItem(m, fG, bxM, bxN)
	a = m.M
	if bxO < 0 {
		goto dc
	}
	wv = m.G1
	FK = 0
	bxP = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[790])))
	bxQ = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[253])))
	bxR = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[1])))
	bxS = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[791])))
	fH = Fn5688(m, wv+851488, FK, bxP, FK, bxQ, bxR, bxS)
	a = m.M
	if fH == FK {
		goto dc
	}
	bxT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fH)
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
	bxU = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bxV = m.G16
	bxW = m.G1
	avl = *(*int32)(unsafe.Add(a, uint32(bxW)+uint32(_consts[792])))
	if bxU != bxV {
		goto A7
	}
	bxX = m.Env.PyDict_SetItem(m, aj, avl, fH)
	a = m.M
	avm = bxX
A8:
	avn = 0
	if avn <= avm {
		goto A9
	}
	md = 0
	N = e
	O = b
	P = md
	Q = md
	R = fH
	S = md
	T = avn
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
	bxY = m.Env.PyObject_SetItem(m, aj, avl, fH)
	a = m.M
	avm = bxY
	goto A8
A9:
	avo = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < avo {
		goto pE
	}
	avp = avo + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = avp
	if avp != 0 {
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
	avq = m.G1
	bxZ = *(*int32)(unsafe.Add(a, uint32(avq)+uint32(_consts[255])))
	bx0 = *(*int32)(unsafe.Add(a, uint32(avq)+uint32(_consts[82])))
	bx1 = m.Env.PyDict_SetItem(m, fI, bxZ, bx0)
	a = m.M
	if bx1 < 0 {
		goto de
	}
	avr = m.G1
	bx2 = *(*int32)(unsafe.Add(a, uint32(avr)+uint32(_consts[250])))
	bx3 = *(*int32)(unsafe.Add(a, uint32(avr)+uint32(_consts[82])))
	bx4 = m.Env.PyDict_SetItem(m, fI, bx2, bx3)
	a = m.M
	if bx4 < 0 {
		goto de
	}
	wx = m.G1
	FL = 0
	bx5 = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[793])))
	bx6 = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[253])))
	bx7 = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[1])))
	bx8 = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[794])))
	fJ = Fn5688(m, wx+851504, FL, bx5, FL, bx6, bx7, bx8)
	a = m.M
	if fJ == FL {
		goto de
	}
	bx9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fJ)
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
	bya = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	byb = m.G16
	byc = m.G1
	avs = *(*int32)(unsafe.Add(a, uint32(byc)+uint32(_consts[795])))
	if bya != byb {
		goto Ba
	}
	byd = m.Env.PyDict_SetItem(m, aj, avs, fJ)
	a = m.M
	avt = byd
Bb:
	if 0 <= avt {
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
	bye = m.Env.PyObject_SetItem(m, aj, avs, fJ)
	a = m.M
	avt = bye
	goto Bb
Bc:
	avu = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < avu {
		goto pF
	}
	avv = avu + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = avv
	if avv != 0 {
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
	avw = m.G1
	byf = *(*int32)(unsafe.Add(a, uint32(avw)+uint32(_consts[778])))
	byg = *(*int32)(unsafe.Add(a, uint32(avw)+uint32(_consts[278])))
	byh = m.Env.PyDict_SetItem(m, ct, byf, byg)
	a = m.M
	if byh < 0 {
		goto ac
	}
	avx = m.G1
	byi = *(*int32)(unsafe.Add(a, uint32(avx)+uint32(_consts[761])))
	byj = *(*int32)(unsafe.Add(a, uint32(avx)+uint32(_consts[796])))
	byk = m.Env.PyDict_SetItem(m, ct, byi, byj)
	a = m.M
	if byk < 0 {
		goto ac
	}
	avy = m.G1
	byl = *(*int32)(unsafe.Add(a, uint32(avy)+uint32(_consts[797])))
	bym = *(*int32)(unsafe.Add(a, uint32(avy)+uint32(_consts[773])))
	byn = m.Env.PyDict_SetItem(m, ct, byl, bym)
	a = m.M
	if byn < 0 {
		goto ac
	}
	avz = m.G1
	byo = *(*int32)(unsafe.Add(a, uint32(avz)+uint32(_consts[250])))
	byp = *(*int32)(unsafe.Add(a, uint32(avz)+uint32(_consts[82])))
	byq = m.Env.PyDict_SetItem(m, ct, byo, byp)
	a = m.M
	if byq < 0 {
		goto ac
	}
	wz = m.G1
	FM = 0
	byr = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[798])))
	bys = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[253])))
	byt = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[1])))
	byu = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[799])))
	fK = Fn5688(m, wz+851520, FM, byr, FM, bys, byt, byu)
	a = m.M
	if fK == FM {
		goto ac
	}
	byv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fK)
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
	byw = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	byx = m.G16
	byy = m.G1
	avA = *(*int32)(unsafe.Add(a, uint32(byy)+uint32(_consts[800])))
	if byw != byx {
		goto Bd
	}
	byz = m.Env.PyDict_SetItem(m, aj, avA, fK)
	a = m.M
	avB = byz
Be:
	avC = 0
	if avC <= avB {
		goto Bf
	}
	me = 0
	N = e
	O = b
	P = me
	Q = me
	R = fK
	S = me
	T = avC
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
	byA = m.Env.PyObject_SetItem(m, aj, avA, fK)
	a = m.M
	avB = byA
	goto Be
Bf:
	avD = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < avD {
		goto pG
	}
	avE = avD + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = avE
	if avE != 0 {
		goto pG
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
pG:
	avF = m.G1
	byB = *(*int32)(unsafe.Add(a, uint32(avF)+uint32(_consts[4])))
	byC = *(*int32)(unsafe.Add(a, uint32(avF)+uint32(_consts[762])))
	byD = m.G8
	mf = Fn5692(m, byD, byC, byB, aj)
	a = m.M
	if mf == 0 {
		u = 0
		v = aj
		w = 2849
		goto c
	}
	byE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mf)
	a = m.M
	avG = 0
	avH = m.G1
	byF = *(*int32)(unsafe.Add(a, uint32(avH)+uint32(_consts[1])))
	byG = *(*int32)(unsafe.Add(a, uint32(avH)+uint32(_consts[762])))
	byH = m.Env.PyDict_SetItem(m, byF, byG, mf)
	a = m.M
	if !(avG <= byH) {
		mg = 0
		N = e
		O = b
		P = mg
		Q = mg
		R = mf
		S = mg
		T = avG
		U = aj
		V = mg
		W = 2849
		X = mg
		Y = mg
		Z = mg
		goto e
	}
	avI = *(*int32)(unsafe.Add(a, uint32(mf)))
	if 1073741823 < avI {
		goto pH
	}
	avJ = avI + -1
	*(*int32)(unsafe.Add(a, uint32(mf))) = avJ
	if avJ != 0 {
		goto pH
	}
	m.Env.X_Py_Dealloc(m, mf)
	a = m.M
pH:
	avK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < avK {
		goto pI
	}
	avL = avK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = avL
	if avL != 0 {
		goto pI
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
pI:
	avM = 0
	FN = m.G1
	byI = *(*int32)(unsafe.Add(a, uint32(FN)+uint32(_consts[4])))
	avN = *(*int32)(unsafe.Add(a, uint32(FN)+uint32(_consts[801])))
	byJ = *(*int32)(unsafe.Add(a, uint32(FN)+uint32(_consts[253])))
	av = Fn5691(m, avM, byI, avN, avN, byJ, avM)
	a = m.M
	if av == 0 {
		s = 1
		r = b
		t = 3014
		goto b
	}
	byK = *(*int32)(unsafe.Add(a, uint32(av)+4))
	byL = m.G16
	avO = m.G1
	avP = *(*int32)(unsafe.Add(a, uint32(avO)+uint32(_consts[802])))
	avQ = *(*int32)(unsafe.Add(a, uint32(avO)+uint32(_consts[322])))
	if byK != byL {
		goto Bg
	}
	byM = m.Env.PyDict_SetItem(m, av, avQ, avP)
	a = m.M
	avR = byM
Bh:
	FO = 0
	if FO <= avR {
		goto Bi
	}
	u = FO
	v = av
	w = 3015
	goto c
Bg:
	byN = m.Env.PyObject_SetItem(m, av, avQ, avP)
	a = m.M
	avR = byN
	goto Bh
Bi:
	ju = m.Env.PyDict_New(m)
	a = m.M
	if ju == 0 {
		aw4 = FO
		goto pJ
	}
	avS = m.G1
	byO = *(*int32)(unsafe.Add(a, uint32(avS)+uint32(_consts[250])))
	byP = *(*int32)(unsafe.Add(a, uint32(avS)+uint32(_consts[284])))
	byQ = m.Env.PyDict_SetItem(m, ju, byO, byP)
	a = m.M
	if byQ < 0 {
		goto pK
	}
	wB = m.G1
	FP = 0
	byR = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[803])))
	byS = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[253])))
	byT = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[1])))
	byU = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[804])))
	fL = Fn5688(m, wB+851536, FP, byR, FP, byS, byT, byU)
	a = m.M
	if fL == FP {
		goto pK
	}
	byV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fL)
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
	byW = *(*int32)(unsafe.Add(a, uint32(av)+4))
	byX = m.G16
	byY = m.G1
	avT = *(*int32)(unsafe.Add(a, uint32(byY)+uint32(_consts[331])))
	if byW != byX {
		goto Bj
	}
	byZ = m.Env.PyDict_SetItem(m, av, avT, fL)
	a = m.M
	avU = byZ
Bk:
	if avU < 0 {
		aw4 = fL
		goto pJ
	}
	avV = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < avV {
		goto pL
	}
	avW = avV + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = avW
	if avW != 0 {
		goto pL
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
pL:
	by1 = m.G1
	by2 = *(*int32)(unsafe.Add(a, uint32(by1)+uint32(_consts[151])))
	mh = Fn5681(m, by2)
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
	awV = 0
	axK = FX
	axL = awV
	axM = FY
	axN = av
	axO = awV
	axP = FZ
	goto gN
pJ:
	u = aw4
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
	by0 = m.Env.PyObject_SetItem(m, av, avT, fL)
	a = m.M
	avU = by0
	goto Bk
pM:
	u = 0
	v = av
	w = 3020
	goto c
pO:
	aw3 = 0
	aa = awW
	ab = awX
	ac = awY
	ad = awZ
	ae = aw3
	af = aw0
	ag = aw1
	ah = aw2
	ai = aw3
	goto f
di:
	F0 = 0
	awW = mh
	awX = F0
	awY = fM
	awZ = F0
	aw0 = av
	aw1 = F0
	aw2 = 3020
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
	avX = m.G1
	by3 = *(*int32)(unsafe.Add(a, uint32(avX)+uint32(_consts[805])))
	by4 = *(*int32)(unsafe.Add(a, uint32(avX)+uint32(_consts[278])))
	by5 = m.Env.PyDict_SetItem(m, fM, by3, by4)
	a = m.M
	if by5 < 0 {
		goto di
	}
	avY = m.G1
	by6 = *(*int32)(unsafe.Add(a, uint32(avY)+uint32(_consts[250])))
	by7 = *(*int32)(unsafe.Add(a, uint32(avY)+uint32(_consts[806])))
	by8 = m.Env.PyDict_SetItem(m, fM, by6, by7)
	a = m.M
	if by8 < 0 {
		goto di
	}
	wD = m.G1
	FQ = 0
	by9 = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[807])))
	bza = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[253])))
	bzb = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[1])))
	bzc = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[808])))
	mi = Fn5688(m, wD+851552, FQ, by9, FQ, bza, bzb, bzc)
	a = m.M
	if mi == FQ {
		goto di
	}
	bzd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mi)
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
	mj = Fn5687(m, mh, b+52, -2147483647)
	a = m.M
	avZ = *(*int32)(unsafe.Add(a, uint32(mi)))
	if 1073741823 < avZ {
		goto pQ
	}
	av0 = avZ + -1
	*(*int32)(unsafe.Add(a, uint32(mi))) = av0
	if av0 != 0 {
		goto pQ
	}
	m.Env.X_Py_Dealloc(m, mi)
	a = m.M
pQ:
	av1 = *(*int32)(unsafe.Add(a, uint32(mh)))
	if 1073741823 < av1 {
		goto pR
	}
	av2 = av1 + -1
	*(*int32)(unsafe.Add(a, uint32(mh))) = av2
	if av2 != 0 {
		goto pR
	}
	m.Env.X_Py_Dealloc(m, mh)
	a = m.M
pR:
	if mj == 0 {
		goto pM
	}
	bze = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bzf = m.G16
	bzg = m.G1
	av3 = *(*int32)(unsafe.Add(a, uint32(bzg)+uint32(_consts[809])))
	if bze != bzf {
		goto Bm
	}
	bzh = m.Env.PyDict_SetItem(m, av, av3, mj)
	a = m.M
	av4 = bzh
Bn:
	if 0 <= av4 {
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
	bzi = m.Env.PyObject_SetItem(m, av, av3, mj)
	a = m.M
	av4 = bzi
	goto Bn
Bo:
	av5 = *(*int32)(unsafe.Add(a, uint32(mj)))
	if 1073741823 < av5 {
		goto pS
	}
	av6 = av5 + -1
	*(*int32)(unsafe.Add(a, uint32(mj))) = av6
	if av6 != 0 {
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
	av7 = m.G1
	bzj = *(*int32)(unsafe.Add(a, uint32(av7)+uint32(_consts[250])))
	bzk = *(*int32)(unsafe.Add(a, uint32(av7)+uint32(_consts[810])))
	bzl = m.Env.PyDict_SetItem(m, jv, bzj, bzk)
	a = m.M
	if bzl < 0 {
		goto pP
	}
	wG = m.G1
	FR = 0
	bzm = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[811])))
	bzn = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[253])))
	bzo = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[1])))
	bzp = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[812])))
	fN = Fn5688(m, wG+851568, FR, bzm, FR, bzn, bzo, bzp)
	a = m.M
	if fN == FR {
		goto pP
	}
	bzq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fN)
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
	bzr = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bzs = m.G16
	bzt = m.G1
	av8 = *(*int32)(unsafe.Add(a, uint32(bzt)+uint32(_consts[813])))
	if bzr != bzs {
		goto Bp
	}
	bzu = m.Env.PyDict_SetItem(m, av, av8, fN)
	a = m.M
	av9 = bzu
Bq:
	awa = 0
	if awa <= av9 {
		goto Br
	}
	FX = fN
	FY = awa
	FZ = 3028
	goto pN
Bp:
	bzv = m.Env.PyObject_SetItem(m, av, av8, fN)
	a = m.M
	av9 = bzv
	goto Bq
Br:
	awb = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < awb {
		goto pT
	}
	awc = awb + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = awc
	if awc != 0 {
		goto pT
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
pT:
	awd = m.G1
	bzw = *(*int32)(unsafe.Add(a, uint32(awd)+uint32(_consts[4])))
	bzx = *(*int32)(unsafe.Add(a, uint32(awd)+uint32(_consts[801])))
	bzy = m.G8
	mk = Fn5692(m, bzy, bzx, bzw, av)
	a = m.M
	if mk == 0 {
		u = 0
		v = av
		w = 3014
		goto c
	}
	bzz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mk)
	a = m.M
	awe = 0
	awf = m.G1
	bzA = *(*int32)(unsafe.Add(a, uint32(awf)+uint32(_consts[1])))
	bzB = *(*int32)(unsafe.Add(a, uint32(awf)+uint32(_consts[801])))
	bzC = m.Env.PyDict_SetItem(m, bzA, bzB, mk)
	a = m.M
	if !(awe <= bzC) {
		FX = mk
		FY = awe
		FZ = 3014
		goto pN
	}
	awg = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < awg {
		goto pU
	}
	awh = awg + -1
	*(*int32)(unsafe.Add(a, uint32(mk))) = awh
	if awh != 0 {
		goto pU
	}
	m.Env.X_Py_Dealloc(m, mk)
	a = m.M
pU:
	awi = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < awi {
		goto pV
	}
	awj = awi + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = awj
	if awj != 0 {
		goto pV
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
pV:
	awk = 0
	FS = m.G1
	bzD = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[4])))
	awl = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[814])))
	bzE = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[253])))
	at = Fn5691(m, awk, bzD, awl, awl, bzE, awk)
	a = m.M
	if at == 0 {
		s = 1
		r = b
		t = 3035
		goto b
	}
	bzF = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bzG = m.G16
	awm = m.G1
	awn = *(*int32)(unsafe.Add(a, uint32(awm)+uint32(_consts[802])))
	awo = *(*int32)(unsafe.Add(a, uint32(awm)+uint32(_consts[322])))
	if bzF != bzG {
		goto Bs
	}
	bzH = m.Env.PyDict_SetItem(m, at, awo, awn)
	a = m.M
	awp = bzH
Bt:
	FT = 0
	if FT <= awp {
		goto Bu
	}
	u = FT
	v = at
	w = 3036
	goto c
Bs:
	bzI = m.Env.PyObject_SetItem(m, at, awo, awn)
	a = m.M
	awp = bzI
	goto Bt
Bu:
	jw = m.Env.PyDict_New(m)
	a = m.M
	if jw == 0 {
		awU = FT
		goto pW
	}
	awq = m.G1
	bzJ = *(*int32)(unsafe.Add(a, uint32(awq)+uint32(_consts[250])))
	bzK = *(*int32)(unsafe.Add(a, uint32(awq)+uint32(_consts[284])))
	bzL = m.Env.PyDict_SetItem(m, jw, bzJ, bzK)
	a = m.M
	if bzL < 0 {
		goto pX
	}
	wI = m.G1
	FU = 0
	bzM = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[815])))
	bzN = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[253])))
	bzO = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[1])))
	bzP = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[816])))
	fO = Fn5688(m, wI+851584, FU, bzM, FU, bzN, bzO, bzP)
	a = m.M
	if fO == FU {
		goto pX
	}
	bzQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fO)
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
	bzR = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bzS = m.G16
	bzT = m.G1
	awr = *(*int32)(unsafe.Add(a, uint32(bzT)+uint32(_consts[331])))
	if bzR != bzS {
		goto Bv
	}
	bzU = m.Env.PyDict_SetItem(m, at, awr, fO)
	a = m.M
	aws = bzU
Bw:
	if aws < 0 {
		awU = fO
		goto pW
	}
	awt = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < awt {
		goto pY
	}
	awu = awt + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = awu
	if awu != 0 {
		goto pY
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
pY:
	bzW = m.G1
	bzX = *(*int32)(unsafe.Add(a, uint32(bzW)+uint32(_consts[151])))
	ml = Fn5681(m, bzX)
	a = m.M
	if ml != 0 {
		goto Bx
	}
	F7 = at
	F8 = 3041
	goto pc
pW:
	u = awU
	v = at
	w = 3038
	goto c
pX:
	zC = 0
	awW = jw
	awX = zC
	awY = zC
	awZ = zC
	aw0 = at
	aw1 = zC
	aw2 = 3038
	goto pO
Bv:
	bzV = m.Env.PyObject_SetItem(m, at, awr, fO)
	a = m.M
	aws = bzV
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
	awv = m.G1
	bzY = *(*int32)(unsafe.Add(a, uint32(awv)+uint32(_consts[817])))
	bzZ = *(*int32)(unsafe.Add(a, uint32(awv)+uint32(_consts[818])))
	bz0 = m.Env.PyDict_SetItem(m, fP, bzY, bzZ)
	a = m.M
	if bz0 < 0 {
		goto dm
	}
	aww = m.G1
	bz1 = *(*int32)(unsafe.Add(a, uint32(aww)+uint32(_consts[250])))
	bz2 = *(*int32)(unsafe.Add(a, uint32(aww)+uint32(_consts[806])))
	bz3 = m.Env.PyDict_SetItem(m, fP, bz1, bz2)
	a = m.M
	if bz3 < 0 {
		goto dm
	}
	wL = m.G1
	FV = 0
	bz4 = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[819])))
	bz5 = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[253])))
	bz6 = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[1])))
	bz7 = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[820])))
	mm = Fn5688(m, wL+851600, FV, bz4, FV, bz5, bz6, bz7)
	a = m.M
	if mm == FV {
		goto dm
	}
	bz8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mm)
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
	mn = Fn5687(m, ml, b+52, -2147483647)
	a = m.M
	awx = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < awx {
		goto pZ
	}
	awy = awx + -1
	*(*int32)(unsafe.Add(a, uint32(mm))) = awy
	if awy != 0 {
		goto pZ
	}
	m.Env.X_Py_Dealloc(m, mm)
	a = m.M
pZ:
	awz = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 1073741823 < awz {
		goto p0
	}
	awA = awz + -1
	*(*int32)(unsafe.Add(a, uint32(ml))) = awA
	if awA != 0 {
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
	bz9 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bAa = m.G16
	bAb = m.G1
	awB = *(*int32)(unsafe.Add(a, uint32(bAb)+uint32(_consts[809])))
	if bz9 != bAa {
		goto Bz
	}
	bAc = m.Env.PyDict_SetItem(m, at, awB, mn)
	a = m.M
	awC = bAc
BA:
	if 0 <= awC {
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
	bAd = m.Env.PyObject_SetItem(m, at, awB, mn)
	a = m.M
	awC = bAd
	goto BA
BB:
	awD = *(*int32)(unsafe.Add(a, uint32(mn)))
	if 1073741823 < awD {
		goto p1
	}
	awE = awD + -1
	*(*int32)(unsafe.Add(a, uint32(mn))) = awE
	if awE != 0 {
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
	awF = m.G1
	bAe = *(*int32)(unsafe.Add(a, uint32(awF)+uint32(_consts[250])))
	bAf = *(*int32)(unsafe.Add(a, uint32(awF)+uint32(_consts[821])))
	bAg = m.Env.PyDict_SetItem(m, jx, bAe, bAf)
	a = m.M
	if bAg < 0 {
		goto p2
	}
	wO = m.G1
	FW = 0
	bAh = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[822])))
	bAi = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[253])))
	bAj = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[1])))
	bAk = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[823])))
	fQ = Fn5688(m, wO+851616, FW, bAh, FW, bAi, bAj, bAk)
	a = m.M
	if fQ == FW {
		goto p2
	}
	bAl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fQ)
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
	bAm = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bAn = m.G16
	bAo = m.G1
	awG = *(*int32)(unsafe.Add(a, uint32(bAo)+uint32(_consts[813])))
	if bAm != bAn {
		goto BC
	}
	bAp = m.Env.PyDict_SetItem(m, at, awG, fQ)
	a = m.M
	awH = bAp
BD:
	if 0 <= awH {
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
	bAq = m.Env.PyObject_SetItem(m, at, awG, fQ)
	a = m.M
	awH = bAq
	goto BD
BE:
	awI = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < awI {
		goto p3
	}
	awJ = awI + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = awJ
	if awJ != 0 {
		goto p3
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
p3:
	awK = m.G1
	bAr = *(*int32)(unsafe.Add(a, uint32(awK)+uint32(_consts[4])))
	bAs = *(*int32)(unsafe.Add(a, uint32(awK)+uint32(_consts[814])))
	bAt = m.G8
	mo = Fn5692(m, bAt, bAs, bAr, at)
	a = m.M
	if mo == 0 {
		u = 0
		v = at
		w = 3035
		goto c
	}
	bAu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mo)
	a = m.M
	awL = m.G1
	bAv = *(*int32)(unsafe.Add(a, uint32(awL)+uint32(_consts[1])))
	bAw = *(*int32)(unsafe.Add(a, uint32(awL)+uint32(_consts[814])))
	bAx = m.Env.PyDict_SetItem(m, bAv, bAw, mo)
	a = m.M
	if !(0 <= bAx) {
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
	awM = *(*int32)(unsafe.Add(a, uint32(mo)))
	if 1073741823 < awM {
		goto p4
	}
	awN = awM + -1
	*(*int32)(unsafe.Add(a, uint32(mo))) = awN
	if awN != 0 {
		goto p4
	}
	m.Env.X_Py_Dealloc(m, mo)
	a = m.M
p4:
	awO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < awO {
		goto p5
	}
	awP = awO + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = awP
	if awP != 0 {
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
	awQ = 0
	awR = m.G1
	bAy = *(*int32)(unsafe.Add(a, uint32(awR)+uint32(_consts[1])))
	bAz = *(*int32)(unsafe.Add(a, uint32(awR)+uint32(_consts[824])))
	bAA = m.Env.PyDict_SetItem(m, bAy, bAz, qG)
	a = m.M
	if !(awQ <= bAA) {
		u = awQ
		v = qG
		w = 1
		goto c
	}
	awS = *(*int32)(unsafe.Add(a, uint32(qG)))
	if 1073741823 < awS {
		fR = b
		goto C
	}
	awT = awS + -1
	*(*int32)(unsafe.Add(a, uint32(qG))) = awT
	if awT != 0 {
		fR = b
		goto C
	}
	m.Env.X_Py_Dealloc(m, qG)
	a = m.M
	fR = b
	goto C
qH:
	aAc = *(*int32)(unsafe.Add(a, uint32(m1)))
	if !(aAc <= 1073741823) {
		s = mZ
		r = m0
		t = m2
		goto b
	}
	aAd = aAc + -1
	*(*int32)(unsafe.Add(a, uint32(m1))) = aAd
	if aAd != 0 {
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
	bAI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bAI != 0 {
		fR = r
		goto C
	}
	bAJ = m.G1
	bAK = m.G3
	bAL = *(*int32)(unsafe.Add(a, uint32(bAK)))
	m.Env.PyErr_SetString(m, bAL, bAJ+82500)
	a = m.M
	fR = r
	goto C
qc:
	aAl = 0
	goto qd
}
