//go:build !arm64 && !amd64

package p1

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p0"
	"unsafe"
)

func Fn370(m *base.Module, l0 int32) int32 {
	a := m.M
	var cp, aAO, b, aAP, LH, aAQ, aAR, aAS, LI, LJ, q2, au, LK, LL, LM, LN int32
	var LO, LP, ts, aAT, aAU, aAV, aAW, tt, LQ, tu, LR, aAX, tv, aAY, ib, tw int32
	var aAZ, LS, tx, LT, LU, ty, LV, LW, tz, I, ic, LX, LY, tA, aA0, aA1 int32
	var ex, q3, cq, aA2, aA3, LZ, L0, aA4, L3, L4, tB, id, aA5, aA6, tC, tD int32
	var q4, tE, q5, q6, tF, tG, q7, tH, aA7, aA8, L6, Ma, q8, aA9, q9, Mb int32
	var Mc, aBa, Md, Me, tI, ra, Mf, aBb, Mg, Mh, tJ, Mi, Mj, Mk, Ml, Mm int32
	var Mn, tK, Mo, aBc, aBd, aBe, Mp, aBf, Mq, Mr, ey, rb, tL, tM, aBg, aBh int32
	var aBi, Ms, Mt, rc, aBj, Mu, aBk, ie, ig, Mv, Mw, Mx, My, Mz, aBl, MA int32
	var aBm, aBn, aBo, MB, ih, MC, MD, ME, MF, aBp, aBq, MG, aBr, aBs, tN, MH int32
	var aBt, MI, aBu, aBv, aBw, MJ, tO, aBx, aBy, aBz, aBA, tP, aBB, aBC, MK, ML int32
	var aBD, aBE, MM, aBF, MN, aBG, MO, aBH, MP, aBI, MQ, aBJ, MR, aBK, MS, aBL int32
	var MT, aBM, MU, aBN, tQ, E, aBO, ez, r, aBP, aBQ, aBR, aBS, aBT, aBU, aBV int32
	var aBW, aBX, aBY, aBZ, aB0, aB1, aB2, aB3, aB4, aB5, aB6, aB7, aB8, aB9, aCa, aCb int32
	var aCc, aCd, aCe, aCf, aCg, aCh, aCi, aCj, aCk, aCl, aCm, aCn, aCo, aCp, aCq, tR int32
	var eA, MV, aCr, aCs, aCt, cr, tS, MW, MX, aCu, aCv, tT, cs, MY, aCw, aCx int32
	var aCy, ct, tU, MZ, M0, tV, tW, aCz, aCA, aCB, aCC, M1, tX, aCD, aCE, aCF int32
	var aCG, M2, tY, aCH, aCI, aCJ, aCK, aCL, aCM, M3, rd, cu, M4, aCN, aCO, aCP int32
	var cv, tZ, M5, M6, t0, aCQ, aCR, re, cw, M7, aCS, aCT, aCU, cx, t1, M8 int32
	var M9, rf, aCV, aCW, rg, Na, av, Nb, aCX, aCY, aCZ, t2, Nc, Nd, t3, ii int32
	var Ne, aC0, t4, aC1, t5, aC2, aC3, t6, Nf, aC4, aC5, aC6, t7, Ng, Nh, t8 int32
	var Ni, Nj, Nk, aC7, aC8, Nl, ij, t9, Nm, aC9, aDa, aDb, aDc, aDd, aDe, aDf int32
	var Nn, ua, No, Np, ub, Nq, Nr, Ns, aDg, aDh, Nt, aDi, aDj, uc, Nu, Nv int32
	var rh, aDk, aDl, aDm, Y, aDn, ri, aDo, aDp, aDq, aDr, aDs, cy, Nw, aDt, aDu int32
	var aDv, aDw, cz, aDx, Nx, aDy, aDz, aDA, Ny, Nz, aDB, ud, aDC, aDD, aDE, aDF int32
	var aDG, NA, u, NB, aDH, NC, aDI, ND, NE, aDJ, NF, aDK, NG, NH, aDL, NI int32
	var aDM, NJ, NK, aDN, NL, aDO, NM, NN, aDP, NO, aDQ, NP, NQ, aDR, NR, aDS int32
	var NS, NT, aDT, NU, aDU, NV, NW, aDV, NX, aDW, NY, NZ, aDX, aDY, aDZ, aD0 int32
	var rj, N0, aD1, aD2, aD3, aD4, aD5, aD6, ik, eB, aD7, N1, aD8, N2, aD9, aEa int32
	var ue, eC, uf, N3, N4, N5, aEb, aEc, aEd, N6, cA, ug, N7, N8, il, N9 int32
	var Oa, Ob, aEe, aEf, aEg, Oc, uh, aEh, aEi, aEj, aEk, Od, ui, aEl, aEm, aEn int32
	var aEo, Oe, uj, aEp, aEq, aEr, aEs, Of, aEt, aEu, aEv, Og, uk, aEw, aEx, aEy int32
	var aEz, Oh, ul, aEA, aEB, aEC, aED, Oi, um, aEE, aEF, aEG, aEH, aEI, aEJ, Oj int32
	var im, rk, aEK, aEL, un, Ok, rl, aEM, aEN, Ol, Om, uo, On, Oo, up, aEO int32
	var aEP, Op, uq, Oq, Or, Os, ur, Ot, Ou, aw, Ov, aEQ, aER, aES, aET, us int32
	var Ow, Ox, rm, aEU, aEV, ax, eD, Oy, aEW, Oz, OA, ut, OB, OC, rn, aEX int32
	var uu, uv, aEY, OD, aEZ, aE0, J, aE1, uw, aE2, aE3, aE4, ro, OE, OF, OG int32
	var in, aE5, aE6, aE7, aE8, ux, eE, aE9, aFa, aFb, aFc, OH, OI, aFd, aFe, OJ int32
	var eF, uy, OK, OL, OM, aFf, aFg, aFh, aFi, uz, aFj, ON, aFk, aFl, aFm, aFn int32
	var eG, uA, OO, OP, OQ, OR, uB, OS, OT, uC, uD, OU, OV, OW, aFo, aFp int32
	var uE, eH, OX, uF, OY, OZ, rp, O0, aFq, O1, V, eI, uG, O2, O3, uH int32
	var uI, io, uJ, O4, aFr, aFs, uK, rq, uL, aFt, aFu, aFv, rr, O5, O6, O7 int32
	var aFw, aFx, aFy, aFz, uM, aFA, O8, aFB, aFC, aFD, aFE, ip, uN, O9, Pa, uO int32
	var Pb, Pc, uP, Pd, Pe, rs, Pf, Pg, aFF, aFG, eJ, cB, Ph, Pi, Pj, cC int32
	var Pk, Pl, Pm, Pn, aFH, Z, uQ, aFI, Po, aFJ, aFK, uR, rt, aFL, uS, aFM int32
	var aFN, aFO, ru, Pp, Pq, Pr, iq, aFP, aFQ, aFR, aFS, uT, eK, aFT, uU, aFU int32
	var aFV, aFW, Ps, Pt, aFX, aFY, Pu, eL, uV, Pv, Pw, Px, aFZ, aF0, aF1, aF2 int32
	var uW, aF3, Py, aF4, aF5, aF6, aF7, ir, uX, Pz, PA, uY, PB, PC, PD, PE int32
	var uZ, PF, PG, rv, aF8, aF9, u0, cD, z, F, u1, PH, PI, PJ, aGa, PK int32
	var PL, is, u2, PM, PN, rw, aGb, u3, u4, aGc, PO, aGd, aGe, u5, aGf, aGg int32
	var aGh, PP, PQ, it, aGi, aGj, aGk, aGl, ay, cE, aGm, u6, aGn, aGo, aGp, PR int32
	var aGq, aGr, PS, eM, PT, PU, aGs, aGt, aGu, aGv, aGw, cF, aGx, PV, aGy, aGz int32
	var aGA, eN, PW, PX, u7, PY, PZ, u8, P0, P1, u9, P2, P3, iu, aGB, aGC int32
	var va, aGD, aGE, P4, vb, P5, P6, rx, P7, aGF, P8, P9, vc, Qa, Qb, ry int32
	var aGG, vd, ve, aGH, Qc, aGI, aGJ, K, aGK, vf, aGL, aGM, aGN, rz, Qd, Qe int32
	var Qf, iv, aGO, aGP, aGQ, aGR, vg, eO, aGS, aGT, aGU, aGV, Qg, Qh, aGW, aGX int32
	var Qi, eP, vh, Qj, Qk, Ql, aGY, aGZ, aG0, aG1, vi, aG2, Qm, aG3, aG4, aG5 int32
	var aG6, eQ, vj, Qn, Qo, Qp, Qq, vk, Qr, Qs, vl, vm, Qt, Qu, Qv, aG7 int32
	var aG8, vn, C, Qw, vo, Qx, Qy, rA, Qz, aG9, QA, G, eR, vp, QB, QC int32
	var vq, vr, iw, vs, QD, aHa, aHb, vt, ix, vu, aHc, aHd, aHe, rB, QE, QF int32
	var QG, iy, aHf, aHg, aHh, aHi, vv, eS, aHj, vw, aHk, aHl, aHm, QH, QI, aHn int32
	var aHo, QJ, eT, vx, QK, QL, QM, aHp, aHq, aHr, aHs, vy, aHt, QN, aHu, aHv int32
	var aHw, aHx, eU, vz, QO, QP, vA, QQ, QR, vB, QS, QT, rC, QU, QV, aHy int32
	var aHz, eV, aHA, aHB, QW, QX, QY, cG, QZ, Q0, Q1, Q2, aHC, aa, vC, aHD int32
	var Q3, aHE, aHF, vD, iz, aHG, vE, aHH, aHI, aHJ, rD, Q4, Q5, Q6, iA, aHK int32
	var aHL, aHM, aHN, vF, eW, aHO, vG, aHP, aHQ, aHR, Q7, Q8, aHS, aHT, Q9, eX int32
	var vH, Ra, Rb, Rc, aHU, aHV, aHW, aHX, vI, aHY, Rd, aHZ, aH0, aH1, aH2, eY int32
	var vJ, Re, Rf, vK, Rg, Rh, Ri, Rj, vL, Rk, Rl, iB, aH3, aH4, vM, az int32
	var ab, H, vN, Rm, Rn, Ro, aH5, Rp, Rq, vO, Rr, Rs, rE, aH6, vP, vQ int32
	var aH7, Rt, aH8, aH9, vR, aIa, aIb, aIc, Ru, Rv, aId, aIe, aIf, aIg, aIh, cH int32
	var aIi, Rw, aIj, aIk, aIl, eZ, Rx, Ry, vS, Rz, RA, vT, RB, RC, vU, RD int32
	var RE, iC, aIm, aIn, vV, ac, RF, vW, RG, RH, rF, RI, aIo, RJ, RK, vX int32
	var RL, RM, rG, aIp, vY, vZ, aIq, RN, aIr, aIs, L, aIt, v0, aIu, aIv, aIw int32
	var rH, RO, RP, RQ, iD, aIx, aIy, aIz, aIA, v1, e0, aIB, aIC, aID, aIE, RR int32
	var RS, aIF, aIG, RT, e1, v2, RU, RV, RW, aIH, aII, aIJ, aIK, v3, aIL, RX int32
	var aIM, aIN, aIO, aIP, e2, v4, RY, RZ, R0, R1, v5, R2, R3, v6, v7, R4 int32
	var R5, R6, aIQ, aIR, v8, aA, R7, v9, R8, R9, rI, Sa, aIS, Sb, O, e3 int32
	var wa, Sc, Sd, wb, wc, iE, wd, Se, aIT, aIU, we, iF, wf, aIV, aIW, aIX int32
	var rJ, Sf, Sg, Sh, aIY, aIZ, aI0, aI1, wg, aI2, Si, aI3, aI4, aI5, aI6, e4 int32
	var wh, Sj, Sk, wi, Sl, Sm, wj, Sn, So, rK, Sp, Sq, aI7, aI8, e5, q int32
	var Sr, Ss, St, cI, Su, Sv, Sw, Sx, aI9, cJ, wk, aJa, Sy, aJb, aJc, wl int32
	var iG, aJd, wm, aJe, aJf, aJg, rL, Sz, SA, SB, aJh, aJi, aJj, aJk, wn, aJl int32
	var SC, aJm, aJn, aJo, aJp, e6, wo, SD, SE, wp, SF, SG, SH, SI, wq, SJ int32
	var SK, iH, aJq, aJr, SL, aB, aJs, aJt, e7, aJu, SM, iI, wr, SN, SO, SP int32
	var SQ, cK, SR, SS, ST, SU, SV, ws, aJv, R, wt, aJw, SW, aJx, aJy, wu int32
	var iJ, aJz, wv, aJA, aJB, aJC, rM, SX, SY, SZ, iK, aJD, aJE, aJF, aJG, ww int32
	var e8, aJH, wx, aJI, aJJ, aJK, S0, S1, aJL, aJM, S2, e9, wy, S3, S4, S5 int32
	var aJN, aJO, aJP, aJQ, wz, aJR, S6, aJS, aJT, aJU, aJV, fa, wA, S7, S8, wB int32
	var S9, Ta, Tb, Tc, wC, Td, Te, fb, aJW, aJX, Tf, W, aJY, aJZ, cL, aJ0 int32
	var aJ1, wD, aJ2, Tg, wE, Th, Ti, Tj, Tk, wF, Tl, Tm, rN, Tn, aJ3, To int32
	var N, wG, Tp, Tq, rO, wH, wI, Tr, aJ4, aJ5, wJ, wK, aJ6, aJ7, aJ8, rP int32
	var Ts, Tt, Tu, aJ9, aKa, aKb, aKc, wL, aKd, Tv, aKe, aKf, aKg, aKh, Tw, wM int32
	var Tx, Ty, wN, Tz, TA, wO, TB, TC, rQ, TD, TE, aKi, aKj, fc, aKk, aKl int32
	var TF, TG, TH, cM, TI, TJ, TK, TL, aKm, cN, wP, aKn, TM, aKo, aKp, wQ int32
	var iL, aKq, wR, aKr, aKs, aKt, rR, TN, TO, TP, aKu, aKv, aKw, aKx, wS, aKy int32
	var TQ, aKz, aKA, aKB, aKC, fd, wT, TR, TS, wU, TT, TU, TV, TW, wV, TX int32
	var TY, fe, aKD, aKE, TZ, aKF, aKG, aC, aKH, aKI, T1, aKJ, aKK, T2, aKL, aKM int32
	var cO, aKN, aKO, ad, aKP, aKQ, aD, aKR, aKS, cP, aKT, aKU, ff, aKV, aKW, aKX int32
	var fg, wW, T3, T4, T5, T6, wX, T7, T8, wY, T9, Ua, Ub, Uc, Ud, Ue int32
	var Uf, Ug, Uh, Ui, Uj, Uk, Ul, aKY, aKZ, aK0, fh, Um, Un, wZ, y, fi int32
	var aK1, aK2, cQ, iM, aK3, aK4, fj, rS, aK5, w0, Uo, Up, Uq, Ur, Us, aK6 int32
	var aK7, cR, iN, aK8, aK9, fk, rT, aLa, w1, Ut, Uu, Uv, Uw, Ux, aLb, aLc int32
	var cS, iO, aLd, aLe, fl, rU, aLf, w2, Uy, Uz, UA, UB, UC, aLg, aLh, cT int32
	var iP, aLi, aLj, fm, rV, aLk, w3, UD, UE, UF, UG, UH, aLl, aLm, aLn, iQ int32
	var UI, UJ, rW, aLo, aLp, aE, fn, aLq, aLr, cU, iR, aLs, aLt, cV, rX, aLu int32
	var aLv, cW, w4, aLw, aLx, cX, UK, aLy, aLz, cY, aLA, aLB, UL, aLC, aLD, w5 int32
	var aLE, fo, UM, UN, UO, UP, UQ, UR, US, UT, UU, UV, UW, UX, w6, UY int32
	var UZ, w7, U0, U1, U2, U3, aLF, aLG, aLH, fp, U4, U5, aLI, aLJ, U6, cZ int32
	var c0, U7, aLK, aLL, aLM, fq, U8, U9, w8, aLN, aLO, iS, fr, aLP, Va, aLQ int32
	var Vb, aLR, aLS, fs, iT, w9, Vc, Vd, Ve, aLT, aLU, aLV, ft, aLW, Vf, Vg int32
	var fu, Vh, aLX, aLY, aLZ, fv, Vi, Vj, Vk, xa, aL0, aL1, aL2, aL3, iU, aL4 int32
	var aL5, aL6, aL7, c1, c2, aL8, Vl, aL9, aMa, aMb, fw, Vm, Vn, iV, aMc, aMd int32
	var aMe, aMf, c3, c4, aMg, Vo, aMh, aMi, aMj, fx, Vp, Vq, Vr, Vs, xb, aMk int32
	var Vt, aMl, aMm, Vu, Vv, iW, aMn, aMo, aMp, aMq, aF, c5, aMr, aMs, xc, Vw int32
	var Vx, aMt, aMu, aMv, fy, Vy, Vz, iX, aMw, aMx, aMy, aMz, c6, c7, aMA, VA int32
	var aMB, aMC, aMD, fz, VB, VC, aME, VD, aMF, VE, aMG, aMH, VF, fA, VG, aMI int32
	var VH, aMJ, c8, VI, aMK, aML, aMM, fB, VJ, VK, aMN, aMO, rY, xd, aMP, aMQ int32
	var fC, aMR, aMS, aMT, fD, iY, VL, VM, VN, aMU, aMV, VO, VP, VQ, xe, aMW int32
	var aMX, aMY, VR, aMZ, VS, aM0, aM1, VT, fE, VU, aM2, VV, aM3, c9, VW, VX int32
	var aM4, aM5, aM6, iZ, VY, VZ, aM7, aM8, rZ, xf, aM9, aNa, fF, aNb, aNc, aNd int32
	var fG, V0, V1, aNe, aNf, V2, fH, V3, V4, xg, aNg, aNh, i0, aNi, aNj, aNk int32
	var aNl, da, db, aNm, V5, aNn, aNo, aNp, fI, V6, V7, i1, aNq, aNr, aNs, aNt int32
	var dc, dd, aNu, V8, aNv, aNw, aNx, fJ, V9, Wa, xh, ae, aNy, aNz, aNA, aNB int32
	var Wb, aNC, aND, aNE, i2, Wc, aNF, aNG, aNH, aNI, aG, aNJ, i3, Wd, We, aNK int32
	var aNL, aNM, Wf, Wg, aNN, aNO, o, p, xi, Wh, aNP, aNQ, r0, aNR, Wi, aNS int32
	var aNT, aNU, r1, aNV, aNW, Wj, Wk, Wl, aNX, aNY, Wm, xj, l, i4, aNZ, aN0 int32
	var aN1, aN2, xk, aN3, aN4, Wn, xl, Wo, aN5, Wp, aN6, aN7, aN8, aN9, xm, Wq int32
	var Wr, Ws, i5, aOa, aOb, aOc, aOd, xn, aOe, aOf, de, xo, Wt, Wu, xp, aOg int32
	var aOh, aOi, Wv, aOj, aOk, Ww, Wx, Wy, i6, aOl, aOm, aOn, aOo, df, aOp, Wz int32
	var WA, WB, xq, aOq, aOr, aOs, WC, WD, aOt, aOu, WE, xr, WF, WG, xs, i7 int32
	var aOv, aOw, aOx, aOy, xt, aOz, xu, aOA, aOB, aOC, WH, WI, aOD, aOE, WJ, xv int32
	var WK, WL, xw, i8, aOF, aOG, aOH, aOI, xx, aOJ, xy, aOK, aOL, aOM, WM, WN int32
	var aON, aOO, WO, xz, WP, WQ, xA, i9, aOP, aOQ, aOR, aOS, xB, aOT, aOU, aOV int32
	var xC, WR, xD, aOW, aOX, aOY, WS, WT, aOZ, aO0, WU, xE, WV, WW, xF, ja int32
	var aO1, aO2, aO3, aO4, xG, aO5, xH, aO6, aO7, aO8, WX, WY, aO9, aPa, WZ, xI int32
	var W0, W1, xJ, jb, aPb, aPc, aPd, aPe, xK, aPf, xL, aPg, aPh, aPi, W2, W3 int32
	var aPj, aPk, W4, xM, W5, W6, xN, jc, aPl, aPm, aPn, aPo, xO, aPp, xP, aPq int32
	var aPr, aPs, W7, W8, aPt, aPu, W9, xQ, Xa, Xb, xR, jd, aPv, aPw, aPx, aPy int32
	var xS, aPz, aPA, aPB, xT, Xc, xU, aPC, aPD, aPE, Xd, Xe, aPF, aPG, Xf, xV int32
	var Xg, Xh, xW, je, aPH, aPI, aPJ, aPK, xX, aPL, aPM, aPN, xY, Xi, xZ, aPO int32
	var aPP, aPQ, Xj, Xk, aPR, aPS, Xl, x0, Xm, Xn, x1, jf, aPT, aPU, aPV, aPW int32
	var x2, aPX, aPY, aPZ, x3, Xo, x4, aP0, aP1, aP2, Xp, Xq, aP3, aP4, Xr, x5 int32
	var Xs, Xt, x6, jg, aP5, aP6, aP7, aP8, x7, aP9, aQa, aQb, x8, Xu, x9, aQc int32
	var aQd, aQe, Xv, Xw, aQf, aQg, Xx, ya, Xy, Xz, yb, jh, aQh, aQi, aQj, aQk int32
	var yc, aQl, aQm, aQn, yd, XA, ye, aQo, aQp, aQq, XB, XC, aQr, aQs, XD, yf int32
	var XE, XF, yg, ji, aQt, aQu, aQv, aQw, yh, aQx, aQy, aQz, yi, XG, yj, aQA int32
	var aQB, aQC, XH, XI, aQD, aQE, XJ, yk, XK, XL, yl, jj, aQF, aQG, aQH, aQI int32
	var ym, aQJ, yn, aQK, aQL, aQM, XM, XN, aQN, aQO, XO, yo, XP, XQ, yp, jk int32
	var aQP, aQQ, aQR, aQS, yq, aQT, yr, aQU, aQV, aQW, XR, XS, aQX, aQY, XT, ys int32
	var XU, XV, yt, jl, aQZ, aQ0, aQ1, aQ2, yu, aQ3, yv, aQ4, aQ5, aQ6, XW, XX int32
	var aQ7, aQ8, XY, yw, XZ, X0, yx, jm, aQ9, aRa, aRb, aRc, yy, aRd, yz, aRe int32
	var aRf, aRg, X1, X2, aRh, aRi, X3, yA, X4, X5, yB, jn, aRj, aRk, aRl, aRm int32
	var yC, aRn, aRo, aRp, yD, X6, yE, aRq, aRr, aRs, X7, X8, aRt, aRu, X9, yF int32
	var Ya, Yb, yG, jo, aRv, aRw, aRx, aRy, yH, aRz, aRA, aRB, yI, Yc, yJ, aRC int32
	var aRD, aRE, Yd, Ye, aRF, aRG, Yf, yK, Yg, Yh, yL, jp, aRH, aRI, aRJ, aRK int32
	var yM, aRL, aRM, aRN, yN, Yi, yO, aRO, aRP, aRQ, Yj, Yk, aRR, aRS, Yl, yP int32
	var Ym, Yn, yQ, jq, aRT, aRU, aRV, aRW, yR, aRX, aRY, aRZ, yS, Yo, yT, aR0 int32
	var aR1, aR2, Yp, Yq, aR3, aR4, Yr, yU, Ys, Yt, yV, jr, aR5, aR6, aR7, aR8 int32
	var yW, aR9, aSa, aSb, yX, Yu, yY, aSc, aSd, aSe, Yv, Yw, aSf, aSg, Yx, yZ int32
	var Yy, Yz, y0, js, aSh, aSi, aSj, aSk, y1, aSl, aSm, aSn, y2, YA, y3, aSo int32
	var aSp, aSq, YB, YC, aSr, aSs, YD, y4, YE, YF, YG, aSt, aSu, aSv, y5, aSw int32
	var aSx, y6, y7, y8, aSy, aSz, aSA, YH, aSB, aSC, YI, YJ, y9, YK, YL, za int32
	var jt, aSD, aSE, aSF, aSG, zb, aSH, aSI, aSJ, zc, YM, zd, aSK, aSL, aSM, YN int32
	var YO, aSN, aSO, YP, ze, YQ, YR, zf, ju, aSP, aSQ, aSR, aSS, zg, aST, aSU int32
	var aSV, zh, YS, zi, aSW, aSX, aSY, YT, YU, aSZ, aS0, YV, zj, YW, YX, zk int32
	var jv, aS1, aS2, aS3, aS4, zl, aS5, aS6, aS7, zm, YY, zn, aS8, aS9, aTa, YZ int32
	var Y0, aTb, aTc, Y1, zo, Y2, Y3, Y4, aTd, aTe, aTf, zp, aTg, aTh, zq, zr int32
	var zs, aTi, aTj, aTk, Y5, aTl, aTm, Y6, Y7, zt, Y8, Y9, zu, jw, aTn, aTo int32
	var aTp, aTq, zv, aTr, aTs, aTt, zw, Za, zx, aTu, aTv, aTw, Zb, Zc, aTx, aTy int32
	var Zd, zy, Ze, Zf, zz, jx, aTz, aTA, aTB, aTC, zA, aTD, zB, aTE, aTF, aTG int32
	var Zg, Zh, aTH, aTI, Zi, zC, Zj, Zk, zD, jy, aTJ, aTK, aTL, aTM, zE, aTN int32
	var aTO, aTP, zF, Zl, zG, aTQ, aTR, aTS, Zm, Zn, aTT, aTU, Zo, zH, Zp, Zq int32
	var zI, jz, aTV, aTW, aTX, aTY, zJ, aTZ, aT0, aT1, zK, Zr, zL, aT2, aT3, aT4 int32
	var Zs, Zt, aT5, aT6, Zu, zM, Zv, Zw, zN, jA, aT7, aT8, aT9, aUa, zO, aUb int32
	var aUc, aUd, zP, Zx, zQ, aUe, aUf, aUg, Zy, Zz, aUh, aUi, ZA, zR, ZB, ZC int32
	var zS, jB, aUj, aUk, aUl, aUm, zT, aUn, aUo, aUp, zU, ZD, zV, aUq, aUr, aUs int32
	var ZE, ZF, aUt, aUu, ZG, zW, ZH, ZI, zX, jC, aUv, aUw, aUx, aUy, zY, aUz int32
	var aUA, aUB, zZ, ZJ, z0, aUC, aUD, aUE, ZK, ZL, aUF, aUG, ZM, z1, ZN, ZO int32
	var z2, jD, aUH, aUI, aUJ, aUK, z3, aUL, aUM, aUN, z4, ZP, z5, aUO, aUP, aUQ int32
	var ZQ, ZR, aUR, aUS, ZS, z6, ZT, ZU, z7, jE, aUT, aUU, aUV, aUW, z8, aUX int32
	var aUY, aUZ, z9, ZV, Aa, aU0, aU1, aU2, ZW, ZX, aU3, aU4, ZY, Ab, ZZ, Z0 int32
	var Ac, jF, aU5, aU6, aU7, aU8, Ad, aU9, aVa, aVb, Ae, Z1, Af, aVc, aVd, aVe int32
	var Z2, Z3, aVf, aVg, Z4, Ag, Z5, Z6, Ah, jG, aVh, aVi, aVj, aVk, Ai, aVl int32
	var Aj, aVm, aVn, aVo, Z7, Z8, aVp, aVq, Z9, Ak, aaa, aab, Al, jH, aVr, aVs int32
	var aVt, aVu, Am, aVv, An, aVw, aVx, aVy, aac, aad, aVz, aVA, aae, Ao, aaf, aag int32
	var aah, aVB, aVC, aVD, Ap, aVE, aVF, Aq, Ar, As, aVG, aVH, aVI, aai, aVJ, aVK int32
	var aaj, aak, At, aal, aam, Au, jI, aVL, aVM, aVN, aVO, fK, aVP, aVQ, aVR, aan int32
	var aao, aap, aVS, r2, Av, aVT, aVU, aVV, aaq, aVW, aVX, aar, Aw, aas, aat, Ax int32
	var jJ, aVY, aVZ, aV0, aV1, fL, aV2, aV3, aV4, aau, aav, aaw, aV5, r3, Ay, aV6 int32
	var aV7, aV8, aax, aV9, aWa, aay, Az, aaz, aaA, AA, jK, aWb, aWc, aWd, aWe, AB int32
	var aWf, AC, aWg, aWh, aWi, aaB, aaC, aWj, aWk, aaD, AD, aaE, aaF, AE, jL, aWl int32
	var aWm, aWn, aWo, AF, aWp, AG, aWq, aWr, aWs, aaG, aaH, aWt, aWu, aaI, AH, aaJ int32
	var aaK, AI, jM, aWv, aWw, aWx, aWy, AJ, aWz, AK, aWA, aWB, aWC, aaL, aaM, aWD int32
	var aWE, aaN, AL, aaO, aaP, AM, jN, aWF, aWG, aWH, aWI, AN, aWJ, AO, aWK, aWL int32
	var aWM, aaQ, aaR, aWN, aWO, aaS, AP, aaT, aaU, AQ, jO, aWP, aWQ, aWR, aWS, AR int32
	var aWT, AS, aWU, aWV, aWW, aaV, aaW, aWX, aWY, aaX, AT, aaY, aaZ, AU, jP, aWZ int32
	var aW0, aW1, aW2, AV, aW3, AW, aW4, aW5, aW6, aa0, aa1, aW7, aW8, aa2, AX, aa3 int32
	var aa4, AY, jQ, aW9, aXa, aXb, aXc, AZ, aXd, A0, aXe, aXf, aXg, aa5, aa6, aXh int32
	var aXi, aa7, A1, aa8, aa9, A2, jR, aXj, aXk, aXl, aXm, A3, aXn, A4, aXo, aXp int32
	var aXq, aba, abb, aXr, aXs, abc, A5, abd, abe, A6, jS, aXt, aXu, aXv, aXw, A7 int32
	var aXx, A8, aXy, aXz, aXA, abf, abg, aXB, aXC, abh, A9, abi, abj, Ba, jT, aXD int32
	var aXE, aXF, aXG, Bb, aXH, Bc, aXI, aXJ, aXK, abk, abl, aXL, aXM, abm, Bd, abn int32
	var abo, Be, jU, aXN, aXO, aXP, aXQ, Bf, aXR, Bg, aXS, aXT, aXU, abp, abq, aXV int32
	var aXW, abr, Bh, abs, abt, Bi, jV, aXX, aXY, aXZ, aX0, Bj, aX1, Bk, aX2, aX3 int32
	var aX4, abu, abv, aX5, aX6, abw, Bl, abx, aby, abz, abA, aX7, aX8, aX9, abB, aYa int32
	var aYb, abC, fM, aYc, aYd, aYe, aYf, abD, abE, aYg, aYh, aYi, abF, aYj, aYk, abG int32
	var fN, aYl, aYm, aYn, aYo, abH, abI, aYp, aYq, aYr, abJ, aYs, aYt, abK, fO, aYu int32
	var aYv, aYw, aYx, abL, abM, aYy, aYz, aYA, abN, aYB, aYC, abO, fP, aYD, aYE, aYF int32
	var aYG, abP, abQ, aYH, aYI, aYJ, abR, aYK, aYL, abS, fQ, aYM, aYN, aYO, aYP, abT int32
	var abU, aYQ, aYR, aYS, abV, aYT, aYU, abW, fR, aYV, aYW, aYX, aYY, abX, abY, aYZ int32
	var aY0, aY1, abZ, aY2, aY3, ab0, fS, aY4, aY5, aY6, aY7, ab1, ab2, aY8, aY9, aZa int32
	var ab3, aZb, aZc, ab4, fT, aZd, aZe, aZf, aZg, ab5, ab6, Bm, aZh, aZi, aZj, ab7 int32
	var ab8, aZk, aZl, ab9, aca, Bn, acb, acc, Bo, jW, aZm, aZn, aZo, aZp, Bp, aZq int32
	var aZr, aZs, Bq, acd, Br, aZt, aZu, aZv, ace, acf, aZw, aZx, acg, Bs, ach, aci int32
	var Bt, jX, aZy, aZz, aZA, aZB, Bu, aZC, Bv, aZD, aZE, aZF, acj, ack, aZG, aZH int32
	var acl, Bw, acm, acn, Bx, jY, aZI, aZJ, aZK, aZL, By, aZM, Bz, aZN, aZO, aZP int32
	var aco, acp, aZQ, aZR, acq, BA, acr, acs, BB, jZ, aZS, aZT, aZU, aZV, BC, aZW int32
	var aZX, aZY, BD, act, BE, aZZ, aZ0, aZ1, acu, acv, aZ2, aZ3, acw, BF, acx, acy int32
	var BG, j0, aZ4, aZ5, aZ6, aZ7, BH, aZ8, aZ9, a0a, BI, acz, BJ, a0b, a0c, a0d int32
	var acA, acB, a0e, a0f, acC, BK, acD, acE, BL, j1, a0g, a0h, a0i, a0j, BM, a0k int32
	var BN, a0l, a0m, a0n, acF, acG, a0o, a0p, acH, BO, acI, acJ, BP, j2, a0q, a0r int32
	var a0s, a0t, BQ, a0u, a0v, a0w, BR, acK, BS, a0x, a0y, a0z, acL, acM, a0A, a0B int32
	var acN, BT, acO, acP, BU, j3, a0C, a0D, a0E, a0F, BV, a0G, a0H, a0I, BW, acQ int32
	var BX, a0J, a0K, a0L, acR, acS, a0M, a0N, acT, BY, acU, acV, BZ, j4, a0O, a0P int32
	var a0Q, a0R, B0, a0S, a0T, a0U, B1, acW, B2, a0V, a0W, a0X, acX, acY, a0Y, a0Z int32
	var acZ, B3, ac0, ac1, B4, j5, a00, a01, a02, a03, B5, a04, a05, a06, B6, ac2 int32
	var B7, a07, a08, a09, ac3, ac4, a1a, a1b, ac5, B8, ac6, ac7, B9, j6, a1c, a1d int32
	var a1e, a1f, Ca, a1g, a1h, a1i, Cb, ac8, Cc, a1j, a1k, a1l, ac9, ada, a1m, a1n int32
	var adb, Cd, adc, add, Ce, j7, a1o, a1p, a1q, a1r, Cf, a1s, Cg, a1t, a1u, a1v int32
	var ade, adf, a1w, a1x, adg, Ch, adh, adi, Ci, j8, a1y, a1z, a1A, a1B, Cj, a1C int32
	var Ck, a1D, a1E, a1F, adj, adk, a1G, a1H, adl, Cl, adm, adn, Cm, j9, a1I, a1J int32
	var a1K, a1L, Cn, a1M, a1N, a1O, Co, ado, Cp, a1P, a1Q, a1R, adp, adq, a1S, a1T int32
	var adr, Cq, ads, adt, Cr, ka, a1U, a1V, a1W, a1X, Cs, a1Y, a1Z, a10, Ct, adu int32
	var Cu, a11, a12, a13, adv, adw, a14, a15, adx, Cv, ady, adz, adA, a16, a17, a18 int32
	var Cw, a19, a2a, Cx, Cy, Cz, a2b, a2c, a2d, adB, a2e, a2f, adC, adD, CA, adE int32
	var adF, CB, kb, a2g, a2h, a2i, a2j, CC, a2k, a2l, a2m, CD, adG, CE, a2n, a2o int32
	var a2p, adH, adI, a2q, a2r, adJ, CF, adK, adL, CG, kc, a2s, a2t, a2u, a2v, CH int32
	var a2w, a2x, a2y, CI, adM, CJ, a2z, a2A, a2B, adN, adO, a2C, a2D, adP, CK, adQ int32
	var adR, CL, kd, a2E, a2F, a2G, a2H, CM, a2I, a2J, a2K, CN, adS, CO, a2L, a2M int32
	var a2N, adT, adU, a2O, a2P, adV, CP, adW, adX, CQ, ke, a2Q, a2R, a2S, a2T, CR int32
	var a2U, CS, a2V, a2W, a2X, adY, adZ, a2Y, a2Z, ad0, CT, ad1, ad2, CU, kf, a20 int32
	var a21, a22, a23, CV, a24, CW, a25, a26, a27, ad3, ad4, a28, a29, ad5, CX, ad6 int32
	var ad7, CY, kg, a3a, a3b, a3c, a3d, CZ, a3e, C0, a3f, a3g, a3h, ad8, ad9, a3i int32
	var a3j, aea, C1, aeb, aec, C2, kh, a3k, a3l, a3m, a3n, C3, a3o, C4, a3p, a3q int32
	var a3r, aed, aee, a3s, a3t, aef, C5, aeg, aeh, C6, ki, a3u, a3v, a3w, a3x, C7 int32
	var a3y, a3z, a3A, C8, aei, C9, a3B, a3C, a3D, aej, aek, a3E, a3F, ael, Da, aem int32
	var aen, Db, kj, a3G, a3H, a3I, a3J, Dc, a3K, a3L, a3M, Dd, aeo, De, a3N, a3O int32
	var a3P, aep, aeq, a3Q, a3R, aer, Df, aes, aet, Dg, kk, a3S, a3T, a3U, a3V, Dh int32
	var a3W, a3X, a3Y, Di, aeu, Dj, a3Z, a30, a31, aev, aew, a32, a33, aex, Dk, aey int32
	var aez, Dl, kl, a34, a35, a36, a37, Dm, a38, Dn, a39, a4a, a4b, aeA, aeB, a4c int32
	var a4d, aeC, Do, aeD, aeE, Dp, km, a4e, a4f, a4g, a4h, Dq, a4i, Dr, a4j, a4k int32
	var a4l, aeF, aeG, a4m, a4n, aeH, Ds, aeI, aeJ, Dt, kn, a4o, a4p, a4q, a4r, Du int32
	var a4s, a4t, a4u, Dv, aeK, Dw, a4v, a4w, a4x, aeL, aeM, a4y, a4z, aeN, Dx, aeO int32
	var aeP, Dy, ko, a4A, a4B, a4C, a4D, Dz, a4E, a4F, a4G, DA, aeQ, DB, a4H, a4I int32
	var a4J, aeR, aeS, a4K, a4L, aeT, DC, aeU, aeV, DD, kp, a4M, a4N, a4O, a4P, DE int32
	var a4Q, DF, a4R, a4S, a4T, aeW, aeX, a4U, a4V, aeY, DG, aeZ, ae0, DH, kq, a4W int32
	var a4X, a4Y, a4Z, DI, a40, DJ, a41, a42, a43, ae1, ae2, a44, a45, ae3, DK, ae4 int32
	var ae5, DL, kr, a46, a47, a48, a49, DM, a5a, DN, a5b, a5c, a5d, ae6, ae7, a5e int32
	var a5f, ae8, DO, ae9, afa, DP, ks, a5g, a5h, a5i, a5j, DQ, a5k, DR, a5l, a5m int32
	var a5n, afb, afc, a5o, a5p, afd, DS, afe, aff, DT, kt, a5q, a5r, a5s, a5t, DU int32
	var a5u, a5v, a5w, DV, afg, DW, a5x, a5y, a5z, afh, afi, a5A, a5B, afj, DX, afk int32
	var afl, DY, ku, a5C, a5D, a5E, a5F, DZ, a5G, D0, a5H, a5I, a5J, afm, afn, a5K int32
	var a5L, afo, D1, afp, afq, D2, kv, a5M, a5N, a5O, a5P, D3, a5Q, D4, a5R, a5S int32
	var a5T, afr, afs, a5U, a5V, aft, D5, afu, afv, D6, kw, a5W, a5X, a5Y, a5Z, D7 int32
	var a50, D8, a51, a52, a53, afw, afx, a54, a55, afy, D9, afz, afA, Ea, kx, a56 int32
	var a57, a58, a59, Eb, a6a, a6b, a6c, Ec, afB, Ed, a6d, a6e, a6f, afC, afD, a6g int32
	var a6h, afE, Ee, afF, afG, Ef, ky, a6i, a6j, a6k, a6l, Eg, a6m, Eh, a6n, a6o int32
	var a6p, afH, afI, a6q, a6r, afJ, Ei, afK, afL, Ej, kz, a6s, a6t, a6u, a6v, Ek int32
	var a6w, El, a6x, a6y, a6z, afM, afN, a6A, a6B, afO, Em, afP, afQ, En, kA, a6C int32
	var a6D, a6E, a6F, Eo, a6G, a6H, a6I, Ep, afR, Eq, a6J, a6K, a6L, afS, afT, a6M int32
	var a6N, afU, Er, afV, afW, Es, kB, a6O, a6P, a6Q, a6R, Et, a6S, Eu, a6T, a6U int32
	var a6V, afX, afY, a6W, a6X, afZ, Ev, af0, af1, Ew, kC, a6Y, a6Z, a60, a61, Ex int32
	var a62, a63, a64, Ey, af2, Ez, a65, a66, a67, af3, af4, a68, a69, af5, EA, af6 int32
	var af7, EB, kD, a7a, a7b, a7c, a7d, EC, a7e, a7f, a7g, ED, af8, EE, a7h, a7i int32
	var a7j, af9, aga, a7k, a7l, agb, EF, agc, agd, EG, kE, a7m, a7n, a7o, a7p, EH int32
	var a7q, EI, a7r, a7s, a7t, age, agf, a7u, a7v, agg, EJ, agh, agi, EK, kF, a7w int32
	var a7x, a7y, a7z, EL, a7A, EM, a7B, a7C, a7D, agj, agk, a7E, a7F, agl, EN, agm int32
	var agn, EO, kG, a7G, a7H, a7I, a7J, EP, a7K, a7L, a7M, EQ, ago, ER, a7N, a7O int32
	var a7P, agp, agq, a7Q, a7R, agr, ES, ags, agt, ET, kH, a7S, a7T, a7U, a7V, EU int32
	var a7W, a7X, a7Y, EV, agu, EW, a7Z, a70, a71, agv, agw, a72, a73, agx, EX, agy int32
	var agz, EY, kI, a74, a75, a76, a77, EZ, a78, a79, a8a, E0, agA, E1, a8b, a8c int32
	var a8d, agB, agC, a8e, a8f, agD, E2, agE, agF, E3, kJ, a8g, a8h, a8i, a8j, E4 int32
	var a8k, a8l, a8m, E5, agG, E6, a8n, a8o, a8p, agH, agI, a8q, a8r, agJ, E7, agK int32
	var agL, E8, kK, a8s, a8t, a8u, a8v, E9, a8w, a8x, a8y, Fa, agM, Fb, a8z, a8A int32
	var a8B, agN, agO, a8C, a8D, agP, Fc, agQ, agR, Fd, kL, a8E, a8F, a8G, a8H, Fe int32
	var a8I, a8J, a8K, Ff, agS, Fg, a8L, a8M, a8N, agT, agU, a8O, a8P, agV, Fh, agW int32
	var agX, Fi, kM, a8Q, a8R, a8S, a8T, Fj, a8U, a8V, a8W, Fk, agY, Fl, a8X, a8Y int32
	var a8Z, agZ, ag0, a80, a81, ag1, Fm, ag2, ag3, Fn, kN, a82, a83, a84, a85, Fo int32
	var a86, a87, a88, Fp, ag4, Fq, a89, a9a, a9b, ag5, ag6, a9c, a9d, ag7, Fr, ag8 int32
	var ag9, Fs, kO, a9e, a9f, a9g, a9h, Ft, a9i, a9j, a9k, Fu, aha, Fv, a9l, a9m int32
	var a9n, ahb, ahc, a9o, a9p, ahd, Fw, ahe, ahf, Fx, kP, a9q, a9r, a9s, a9t, Fy int32
	var a9u, a9v, a9w, Fz, ahg, FA, a9x, a9y, a9z, ahh, ahi, a9A, a9B, ahj, FB, ahk int32
	var ahl, FC, kQ, a9C, a9D, a9E, a9F, FD, a9G, FE, a9H, a9I, a9J, ahm, ahn, a9K int32
	var a9L, aho, FF, ahp, ahq, FG, kR, a9M, a9N, a9O, a9P, FH, a9Q, a9R, a9S, FI int32
	var ahr, FJ, a9T, a9U, a9V, ahs, aht, a9W, a9X, ahu, FK, ahv, ahw, FL, kS, a9Y int32
	var a9Z, a90, a91, FM, a92, a93, a94, FN, ahx, FO, a95, a96, a97, ahy, ahz, a98 int32
	var a99, ahA, FP, ahB, ahC, FQ, kT, baa, bab, bac, bad, FR, bae, baf, bag, FS int32
	var ahD, FT, bah, bai, baj, ahE, ahF, bak, bal, ahG, FU, ahH, ahI, FV, kU, bam int32
	var ban, bao, bap, FW, baq, FX, bar, bas, bat, ahJ, ahK, bau, bav, ahL, FY, ahM int32
	var ahN, FZ, kV, baw, bax, bay, baz, F0, baA, F1, baB, baC, baD, ahO, ahP, baE int32
	var baF, ahQ, F2, ahR, ahS, F3, kW, baG, baH, baI, baJ, F4, baK, F5, baL, baM int32
	var baN, ahT, ahU, baO, baP, ahV, F6, ahW, ahX, F7, kX, baQ, baR, baS, baT, F8 int32
	var baU, baV, baW, F9, ahY, Ga, baX, baY, baZ, ahZ, ah0, ba0, ba1, ah1, Gb, ah2 int32
	var ah3, ah4, ba2, ba3, ba4, Gc, ba5, ah5, ba6, ba7, ba8, ba9, Gd, ah6, ah7, Ge int32
	var ah8, ah9, aia, aib, aic, aid, kY, bba, bbb, bbc, bbd, aH, dg, bbe, bbf, Gf int32
	var aie, aif, aig, bbg, bbh, bbi, kZ, aih, aii, bbj, bbk, k0, Gg, bbl, aij, bbm int32
	var aik, bbn, bbo, Gh, fU, Gi, ail, aim, k1, ain, bbp, bbq, Gj, fV, bbr, bbs int32
	var r4, Gk, aio, aip, Gl, aiq, air, fW, ais, ait, Gm, bbt, bbu, A, Gn, Go int32
	var aiu, bbv, bbw, Gp, bbx, aiv, aiw, bby, bbz, aix, k2, bbA, bbB, bbC, bbD, aI int32
	var k3, bbE, Gq, bbF, bbG, bbH, aiy, bbI, bbJ, aiz, k4, aiA, aiB, aiC, k5, bbK int32
	var bbL, bbM, bbN, aJ, k6, bbO, Gr, bbP, bbQ, bbR, aiD, bbS, bbT, aiE, k7, aiF int32
	var aiG, aiH, k8, bbU, bbV, bbW, bbX, aK, k9, bbY, Gs, bbZ, bb0, bb1, aiI, bb2 int32
	var bb3, aiJ, la, aiK, aiL, bb4, bb5, bb6, bb7, dh, bb8, aiM, bb9, bca, bcb, aiN int32
	var aiO, Gt, aiP, aiQ, Gu, aiR, aiS, aiT, aiU, r5, r6, bcc, bcd, n, Gv, Gw int32
	var aiV, bce, bcf, Gx, bcg, aiW, aiX, bch, bci, aiY, lb, bcj, bck, bcl, bcm, af int32
	var lc, bcn, bco, Gy, aiZ, Gz, bcp, bcq, bcr, ai0, bcs, bct, ai1, ld, ai2, ai3 int32
	var ai4, le, bcu, bcv, bcw, bcx, aL, lf, bcy, GA, bcz, bcA, bcB, ai5, bcC, bcD int32
	var ai6, lg, ai7, ai8, ai9, lh, bcE, bcF, bcG, bcH, aM, li, bcI, GB, bcJ, bcK int32
	var bcL, aja, bcM, bcN, ajb, lj, ajc, ajd, aje, lk, bcO, bcP, bcQ, bcR, aN, ll int32
	var bcS, GC, bcT, bcU, bcV, ajf, bcW, bcX, ajg, lm, ajh, aji, ajj, ln, bcY, bcZ int32
	var bc0, bc1, aO, lo, bc2, GD, bc3, bc4, bc5, ajk, bc6, bc7, ajl, lp, ajm, ajn int32
	var ajo, lq, bc8, bc9, bda, bdb, aP, lr, bdc, GE, bdd, bde, bdf, ajp, bdg, bdh int32
	var ajq, ls, ajr, ajs, ajt, lt, bdi, bdj, bdk, bdl, aQ, lu, bdm, GF, bdn, bdo int32
	var bdp, aju, bdq, bdr, ajv, lv, ajw, ajx, ajy, lw, bds, bdt, bdu, bdv, aR, lx int32
	var bdw, GG, bdx, bdy, bdz, ajz, bdA, bdB, ajA, ly, ajB, ajC, ajD, lz, bdC, bdD int32
	var bdE, bdF, aS, lA, bdG, GH, bdH, bdI, bdJ, ajE, bdK, bdL, ajF, lB, ajG, ajH int32
	var ajI, lC, bdM, bdN, bdO, bdP, aT, lD, bdQ, GI, bdR, bdS, bdT, ajJ, bdU, bdV int32
	var ajK, lE, ajL, ajM, lF, bdW, bdX, bdY, bdZ, aU, fX, bd0, GJ, bd1, bd2, bd3 int32
	var ajN, bd4, bd5, ajO, lG, ajP, ajQ, bd6, bd7, bd8, ajR, bd9, bea, ajS, di, GK int32
	var beb, bec, bed, ajT, bee, bef, ajU, ajV, ajW, ajX, lH, beg, beh, bei, bej, ag int32
	var fY, bek, bel, GL, ajY, GM, bem, ben, beo, ajZ, bep, beq, aj0, lI, aj1, aj2 int32
	var lJ, ber, bes, bet, beu, aV, fZ, bev, GN, bew, bex, bey, aj3, bez, beA, aj4 int32
	var lK, aj5, aj6, lL, beB, beC, beD, beE, aW, f0, beF, GO, beG, beH, beI, aj7 int32
	var beJ, beK, aj8, lM, aj9, aka, lN, beL, beM, beN, beO, aX, f1, beP, GP, beQ int32
	var beR, beS, akb, beT, beU, akc, lO, akd, ake, GQ, beV, beW, beX, akf, beY, beZ int32
	var be0, be1, akg, akh, lP, be2, be3, be4, be5, aY, f2, be6, GR, be7, be8, be9 int32
	var aki, bfa, bfb, akj, lQ, akk, akl, lR, bfc, bfd, bfe, bff, aZ, f3, bfg, GS int32
	var bfh, bfi, bfj, akm, bfk, bfl, akn, lS, ako, akp, lT, bfm, bfn, bfo, bfp, a0 int32
	var f4, bfq, GT, bfr, bfs, bft, akq, bfu, bfv, akr, lU, aks, akt, lV, bfw, bfx int32
	var bfy, bfz, ah, f5, bfA, bfB, GU, aku, GV, bfC, bfD, bfE, akv, bfF, bfG, akw int32
	var lW, akx, aky, lX, bfH, bfI, bfJ, bfK, a1, f6, bfL, GW, bfM, bfN, bfO, akz int32
	var bfP, bfQ, akA, lY, akB, akC, lZ, bfR, bfS, bfT, bfU, a2, f7, bfV, GX, bfW int32
	var bfX, bfY, akD, bfZ, bf0, akE, l1, akF, akG, l2, bf1, bf2, bf3, bf4, a3, f8 int32
	var bf5, GY, bf6, bf7, bf8, akH, bf9, bga, akI, l3, akJ, akK, l4, bgb, bgc, bgd int32
	var bge, a4, f9, bgf, GZ, bgg, bgh, bgi, akL, bgj, bgk, akM, l5, akN, akO, l6 int32
	var bgl, bgm, bgn, bgo, a5, ga, bgp, G4, bgq, bgr, bgs, akP, bgt, bgu, akQ, l7 int32
	var akR, akS, l8, bgv, bgw, bgx, bgy, a6, gb, bgz, Ha, bgA, bgB, bgC, akT, bgD int32
	var bgE, akU, l9, akV, akW, ma, bgF, bgG, bgH, bgI, a7, gc, bgJ, Hb, bgK, bgL int32
	var bgM, akX, bgN, bgO, akY, mb, akZ, ak0, mc, bgP, bgQ, bgR, bgS, a8, gd, bgT int32
	var Hc, bgU, bgV, bgW, ak1, bgX, bgY, ak2, md, ak3, ak4, me, bgZ, bg0, bg1, bg2 int32
	var a9, ge, bg3, Hd, bg4, bg5, bg6, ak5, bg7, bg8, ak6, mf, ak7, ak8, mg, bg9 int32
	var bha, bhb, bhc, ba, gf, bhd, He, bhe, bhf, bhg, ak9, bhh, bhi, ala, mh, alb int32
	var alc, mi, bhj, bhk, bhl, bhm, bb, gg, bhn, Hf, bho, bhp, bhq, ald, bhr, bhs int32
	var ale, mj, alf, alg, mk, bht, bhu, bhv, bhw, bc, gh, bhx, Hg, bhy, bhz, bhA int32
	var alh, bhB, bhC, ali, ml, alj, alk, mm, bhD, bhE, bhF, bhG, bd, gi, bhH, Hh int32
	var bhI, bhJ, bhK, all, bhL, bhM, alm, mn, aln, alo, mo, bhN, bhO, bhP, bhQ, be int32
	var gj, bhR, Hi, bhS, bhT, bhU, alp, bhV, bhW, alq, mp, alr, als, mq, bhX, bhY int32
	var bhZ, bh0, bf, gk, bh1, Hj, bh2, bh3, bh4, alt, bh5, bh6, alu, mr, alv, alw int32
	var ms, bh7, bh8, bh9, bia, bg, gl, bib, Hk, bic, bid, bie, alx, bif, big, aly int32
	var mt, alz, alA, mu, bih, bii, bij, bik, bh, gm, bil, Hl, bim, bin, bio, alB int32
	var bip, biq, alC, mv, alD, alE, mw, bir, bis, bit, biu, bi, gn, biv, Hm, biw int32
	var bix, biy, alF, biz, biA, alG, mx, alH, alI, my, biB, biC, biD, biE, bj, gp int32
	var biF, Hn, biG, biH, biI, alJ, biJ, biK, alK, mz, alL, alM, mA, biL, biM, biN int32
	var biO, bk, gq, biP, Ho, biQ, biR, biS, alN, biT, biU, alO, mB, alP, alQ, mC int32
	var biV, biW, biX, biY, bl, gr, biZ, Hp, bi0, bi1, bi2, alR, bi3, bi4, alS, mD int32
	var alT, alU, mE, bi5, bi6, bi7, bi8, bm, gs, bi9, Hq, bja, bjb, bjc, alV, bjd int32
	var bje, alW, mF, alX, alY, mG, bjf, bjg, bjh, bji, bn, gt, bjj, Hr, bjk, bjl int32
	var bjm, alZ, bjn, bjo, al0, mH, al1, al2, mI, bjp, bjq, bjr, bjs, bo, gu, bjt int32
	var Hs, bju, bjv, bjw, al3, bjx, bjy, al4, mJ, al5, al6, mK, bjz, bjA, bjB, bjC int32
	var bp, gv, bjD, Ht, bjE, bjF, bjG, al7, bjH, bjI, al8, mL, al9, ama, mM, bjJ int32
	var bjK, bjL, bjM, bq, gw, bjN, Hu, bjO, bjP, bjQ, amb, bjR, bjS, amc, mN, amd int32
	var ame, mO, bjT, bjU, bjV, bjW, br, gx, bjX, Hv, bjY, bjZ, bj0, amf, bj1, bj2 int32
	var amg, mP, amh, ami, mQ, bj3, bj4, bj5, bj6, bs, gy, bj7, Hw, bj8, bj9, bka int32
	var amj, bkb, bkc, amk, mR, aml, amm, mS, bkd, bke, bkf, bkg, bt, gz, bkh, Hx int32
	var bki, bkj, bkk, amn, bkl, bkm, amo, mT, amp, amq, mU, bkn, bko, bkp, bkq, bu int32
	var gA, bkr, Hy, bks, bkt, bku, amr, bkv, bkw, ams, mV, amt, amu, mW, bkx, bky int32
	var bkz, bkA, bv, gB, bkB, Hz, bkC, bkD, bkE, amv, bkF, bkG, amw, mX, amx, amy int32
	var mY, bkH, bkI, bkJ, bkK, bw, gC, bkL, HA, bkM, bkN, bkO, amz, bkP, bkQ, amA int32
	var mZ, amB, amC, m0, bkR, bkS, bkT, bkU, bx, gD, bkV, HB, bkW, bkX, bkY, amD int32
	var bkZ, bk0, amE, m1, amF, amG, m2, bk1, bk2, bk3, bk4, by, gE, bk5, HC, bk6 int32
	var bk7, bk8, amH, bk9, bla, amI, m3, amJ, amK, m4, blb, blc, bld, ble, bz, gF int32
	var blf, HD, blg, blh, bli, amL, blj, blk, amM, m5, amN, amO, m6, bll, blm, bln int32
	var blo, bA, gG, blp, HE, blq, blr, bls, amP, blt, blu, amQ, m7, amR, amS, m8 int32
	var blv, blw, blx, bly, bB, gH, blz, HF, blA, blB, blC, amT, blD, blE, amU, m9 int32
	var amV, amW, na, blF, blG, blH, blI, bC, gI, blJ, HG, blK, blL, blM, amX, blN int32
	var blO, amY, nb, amZ, am0, nc, blP, blQ, blR, blS, bD, gJ, blT, HH, blU, blV int32
	var blW, am1, blX, blY, am2, nd, am3, am4, ne, blZ, bl0, bl1, bl2, bE, gK, bl3 int32
	var HI, bl4, bl5, bl6, am5, bl7, bl8, am6, nf, am7, am8, ng, bl9, bma, bmb, bmc int32
	var bF, gL, bmd, HJ, bme, bmf, bmg, am9, bmh, bmi, ana, nh, anb, anc, ni, bmj int32
	var bmk, bml, bmm, bG, gM, bmn, HK, bmo, bmp, bmq, and, bmr, bms, ane, nj, anf int32
	var ang, nk, bmt, bmu, bmv, bmw, bH, gN, bmx, HL, bmy, bmz, bmA, anh, bmB, bmC int32
	var ani, nl, anj, ank, nm, bmD, bmE, bmF, bmG, bI, gO, bmH, HM, bmI, bmJ, bmK int32
	var anl, bmL, bmM, anm, nn, ann, ano, no, bmN, bmO, bmP, bmQ, bJ, gP, bmR, HN int32
	var bmS, bmT, bmU, anp, bmV, bmW, anq, np, anr, ans, nq, bmX, bmY, bmZ, bm0, bK int32
	var gQ, bm1, HO, bm2, bm3, bm4, ant, bm5, bm6, anu, nr, anv, anw, ns, bm7, bm8 int32
	var bm9, bna, bL, gR, bnb, HP, bnc, bnd, bne, anx, bnf, bng, anz, nt, anA, anB int32
	var nu, bnh, bni, bnj, bnk, ai, gS, bnl, bnm, HQ, anC, HR, bnn, bno, bnp, anD int32
	var bnq, bnr, anE, nv, anF, anG, nw, bns, bnt, bnu, bnv, bM, gT, bnw, HS, bnx int32
	var bny, bnz, anH, bnA, bnB, anI, nx, anJ, anK, ny, bnC, bnD, bnE, bnF, bN, gU int32
	var bnG, HT, bnH, bnI, bnJ, anL, bnK, bnL, anM, nz, anN, anO, nA, bnM, bnN, bnO int32
	var bnP, bO, gV, bnQ, HU, bnR, bnS, bnT, anP, bnU, bnV, anQ, nB, anR, anS, nC int32
	var bnW, bnX, bnY, bnZ, bP, gW, bn0, HV, bn1, bn2, bn3, anT, bn4, bn5, anU, nD int32
	var anV, anW, nE, bn6, bn7, bn8, bn9, bQ, gX, boa, HW, bob, boc, bod, anX, boe int32
	var bof, anY, nF, anZ, an0, nG, bog, boh, boi, boj, bR, gY, bok, HX, bol, bom int32
	var bon, an1, boo, bop, an2, nH, an3, an4, nI, boq, bor, bos, bot, bS, gZ, bou int32
	var HY, bov, bow, box, an5, boy, boz, an6, nJ, an7, an8, nK, boA, boB, boC, boD int32
	var bT, g0, boE, HZ, boF, boG, boH, an9, boI, boJ, aoa, nL, aob, aoc, nM, boK int32
	var boL, boM, boN, bU, g1, boO, H0, boP, boQ, boR, aod, boS, boT, aoe, nN, aof int32
	var aog, nO, boU, boV, boW, boX, bV, g2, boY, H1, boZ, bo0, bo1, aoh, bo2, bo3 int32
	var aoi, nP, aoj, aok, nQ, bo4, bo5, bo6, bo7, bW, g3, bo8, H2, bo9, bpa, bpb int32
	var aol, bpc, bpd, aom, nR, aon, aoo, nS, bpe, bpf, bpg, bph, bX, g4, bpi, H3 int32
	var bpj, bpk, bpl, aop, bpm, bpn, aoq, nT, aor, aos, nU, bpo, bpp, bpq, bpr, bY int32
	var g5, bps, H4, bpt, bpu, bpv, aot, bpw, bpx, aou, nV, aov, aow, nW, bpy, bpz int32
	var bpA, bpB, bZ, g6, bpC, H5, bpD, bpE, bpF, aox, bpG, bpH, aoy, nX, aoz, aoA int32
	var bpI, bpJ, bpK, aoB, bpL, bpM, aoC, dj, H6, bpN, bpO, bpP, aoD, bpQ, bpR, aoE int32
	var aoF, aoG, aoH, bpS, bpT, bpU, bpV, dk, H7, bpW, aoI, bpX, bpY, bpZ, nY, aoJ int32
	var aoK, H8, aoL, aoM, H9, aoN, aoO, aoP, aoQ, r7, bp0, bp1, B, Ia, aoR, aoS int32
	var bp2, aoT, r8, bp3, aoU, bp4, bp5, bp6, r9, bp7, bp8, aoV, aoW, aoX, bp9, bqa int32
	var aoY, aoZ, nZ, bqb, bqc, bqd, bqe, aj, g7, bqf, bqg, Ib, ao0, Ic, bqh, bqi int32
	var bqj, ao1, bqk, bql, ao2, n0, ao3, ao4, n1, bqm, bqn, bqo, bqp, b0, g8, bqq int32
	var Id, bqr, bqs, bqt, ao5, bqu, bqv, ao6, n2, ao7, ao8, bqw, bqx, bqy, bqz, dl int32
	var bqA, ao9, bqB, bqC, bqD, n3, apa, apb, Ie, apc, apd, If, ape, apf, apg, aph int32
	var n4, bqE, bqF, bqG, bqH, b1, dm, bqI, bqJ, Ig, api, apj, bqK, bqL, bqM, g9 int32
	var apk, apl, bqN, apm, bqO, bqP, apn, bqQ, bqR, bqS, bqT, dn, apo, app, bqU, bqV int32
	var bqW, apq, apr, n5, bqX, bqY, bqZ, bq0, do, dp, bq1, aps, bq2, bq3, bq4, ha int32
	var apt, apu, n6, bq5, bq6, bq7, bq8, dq, dr, bq9, apv, bra, brb, brc, hb, apw int32
	var apx, n7, brd, bre, brf, brg, ds, dt, brh, apy, bri, brj, brk, hc, apz, apA int32
	var n8, brl, brm, brn, bro, du, dv, brp, apB, brq, brr, brs, hd, apC, apD, n9 int32
	var brt, bru, brv, brw, b2, dw, brx, bry, Ih, apE, apF, brz, brA, brB, he, apG int32
	var apH, oa, brC, brD, brE, brF, dx, dy, brG, apI, brH, brI, brJ, hf, apJ, apK int32
	var ob, brK, brL, brM, brN, dz, dA, brO, apL, brP, brQ, brR, hg, apM, apN, sa int32
	var brS, brT, D, Ii, Ij, apO, brU, brV, Ik, brW, apP, brX, brY, oc, brZ, br0 int32
	var br1, br2, b3, hh, br3, Il, br4, br5, br6, apQ, br7, br8, apR, od, apS, apT int32
	var oe, br9, bsa, bsb, bsc, b4, hi, bsd, Im, bse, bsf, bsg, apU, bsh, bsi, apV int32
	var of, apW, apX, bsj, bsk, bsl, bsm, dB, bsn, apY, bso, bsp, bsq, og, apZ, ap0 int32
	var In, ap1, ap2, Io, ap3, ap4, ap5, ap6, bsr, bss, Ip, dC, ap7, bst, b5, bsu int32
	var Iq, ap8, ap9, bsv, aqa, bsw, aqb, bsx, bsy, Ir, aqc, aqd, aqe, bsz, bsA, bsB int32
	var bsC, Is, aqf, aqg, aqh, oh, bsD, bsE, bsF, bsG, It, dD, bsH, bsI, aqi, Iu int32
	var aqj, bsJ, aqk, aql, bsK, bsL, bsM, dE, Iv, aqm, aqn, aqo, oi, bsN, bsO, bsP int32
	var bsQ, Iw, dF, bsR, aqp, bsS, bsT, bsU, bsV, dG, Ix, aqq, aqr, aqs, oj, bsW int32
	var bsX, bsY, bsZ, Iy, dH, bs0, aqt, bs1, bs2, bs3, bs4, dI, Iz, aqu, aqv, aqw int32
	var ok, bs5, bs6, bs7, bs8, IA, dJ, bs9, bta, btb, btc, aqx, dK, P, dL, aqy int32
	var btd, bte, btf, aqz, btg, bth, bti, aqA, btj, btk, btl, aqB, btm, btn, bto, aqC int32
	var btp, btq, btr, aqD, bts, btt, btu, aqE, btv, btw, btx, aqF, bty, btz, btA, aqG int32
	var btB, btC, btD, IB, btE, btF, aqH, btG, btH, btI, dM, IC, aqI, aqJ, aqK, ol int32
	var btJ, btK, btL, btM, ID, dN, btN, btO, aqL, IE, aqM, btP, aqN, aqO, btQ, btR int32
	var btS, dO, IF, aqP, aqQ, aqR, om, btT, btU, btV, btW, IG, dP, btX, btY, aqS int32
	var IH, aqT, btZ, aqU, aqV, bt0, bt1, bt2, dQ, II, aqW, aqX, on, bt3, bt4, aqY int32
	var IJ, sb, bt5, bt6, ak, sc, bt7, bt8, b6, aqZ, bt9, bua, dR, bub, buc, hj int32
	var dS, aq0, aq1, aq2, aq3, aq4, aq5, aq6, aq7, hk, sd, aq8, hl, bud, bue, buf int32
	var bug, buh, dT, aq9, bui, buj, ara, arb, arc, ard, are, arf, arg, arh, IK, ari int32
	var arj, se, ark, arl, arm, arn, IL, aro, buk, bul, bum, IM, arp, arq, hm, IN int32
	var bun, buo, X, hn, bup, buq, al, IO, bur, bus, dU, IP, but, buu, ho, arr int32
	var buv, buw, b7, bux, buy, dV, buz, buA, hp, ars, art, aru, arv, arw, arx, ary int32
	var arz, arA, arB, arC, IQ, hq, buB, buC, arD, buD, dW, arE, buE, buF, arF, arG int32
	var IR, arH, arI, arJ, arK, arL, arM, arN, arO, arP, IS, arQ, arR, arS, arT, buG int32
	var buH, buI, IT, arU, arV, IU, sf, buJ, buK, b8, arW, buL, buM, dX, arX, arY int32
	var arZ, hr, IV, buN, ar0, buO, oo, ar1, buP, ar2, buQ, ar3, ar4, IW, ar5, ar6 int32
	var ar7, ar8, IX, ar9, asa, asb, asc, asd, ase, asf, asg, buR, buS, buT, IY, ash int32
	var asi, IZ, buU, buV, sg, dY, asj, buW, buX, buY, dZ, I0, ask, asl, asm, buZ int32
	var bu0, op, bu1, asn, bu2, aso, bu3, bu4, am, sh, I1, asp, asq, asr, bu5, bu6 int32
	var oq, bu7, ass, bu8, ast, bu9, bva, I2, I3, asu, asv, asw, bvb, bvc, or, bvd int32
	var asx, bve, asy, bvf, bvg, d0, I4, asz, asA, bvh, asB, si, I5, asC, asD, asE int32
	var asF, bvi, bvj, bvk, bvl, I6, asG, asH, asI, asJ, sj, bvm, asK, bvn, asL, bvo int32
	var bvp, d1, hs, I7, asM, asN, asO, asP, bvq, bvr, bvs, I8, asQ, asR, asS, bvt int32
	var bvu, os, bvv, asT, bvw, asU, bvx, bvy, ht, asV, I9, asW, asX, asY, bvz, bvA int32
	var bvB, b9, bvC, asZ, as0, bvD, as1, bvE, as2, bvF, bvG, d2, Ja, as3, as4, as5 int32
	var bvH, bvI, bvJ, as6, as7, bvK, bvL, ot, bvM, as8, bvN, as9, bvO, bvP, Jb, Jc int32
	var ata, atb, atc, bvQ, bvR, bvS, ca, Jd, atd, ate, atf, bvT, atg, bvU, ath, bvV int32
	var bvW, Je, ati, atj, atk, bvX, bvY, bvZ, bv0, atl, Jf, atm, atn, bv1, bv2, cb int32
	var sk, bv3, ato, bv4, atp, bv5, bv6, Jg, Jh, atq, atr, bv7, bv8, cc, sl, bv9 int32
	var ats, bwa, att, bwb, bwc, d3, Ji, atu, atv, bwd, bwe, cd, bwf, atw, bwg, atx int32
	var bwh, bwi, Jj, Jk, aty, atz, bwj, ou, atA, atB, Jl, atC, atD, atE, bwk, bwl int32
	var bwm, bwn, atF, atG, Jm, atH, atI, atJ, atK, atL, bwo, bwp, bwq, Jn, atM, atN int32
	var atO, atP, atQ, Jo, bwr, atR, bws, bwt, atS, atT, hu, bwu, bwv, Jp, Jq, atU int32
	var bww, bwx, bwy, Jr, atV, atW, sm, bwz, bwA, bwB, bwC, sn, bwD, bwE, bwF, bwG int32
	var bwH, so, atX, atY, atZ, bwI, bwJ, bwK, ov, at0, bwL, bwM, bwN, bwO, Js, bwP int32
	var bwQ, at1, Jt, at2, bwR, at3, at4, bwS, bwT, bwU, Ju, at5, at6, Jv, ow, bwV int32
	var bwW, bwX, bwY, Jw, bwZ, at7, bw0, bw1, bw2, bw3, Jx, at8, at9, Jy, ox, bw4 int32
	var bw5, bw6, bw7, Jz, bw8, aua, bw9, bxa, bxb, bxc, JA, aub, auc, JB, oy, bxd int32
	var bxe, bxf, bxg, JC, bxh, bxi, aud, JD, aue, bxj, auf, aug, bxk, bxl, bxm, JE int32
	var auh, aui, JF, oz, bxn, bxo, bxp, bxq, JG, bxr, auj, bxs, bxt, bxu, bxv, JH int32
	var auk, aul, JI, oA, bxw, bxx, bxy, bxz, JJ, bxA, aum, bxB, bxC, bxD, bxE, JK int32
	var aun, auo, JL, bxF, bxG, oB, bxH, bxI, bxJ, bxK, bxL, aup, auq, aur, aus, bxM int32
	var bxN, bxO, JM, aut, auu, auv, bxP, bxQ, JN, bxR, bxS, auw, JO, aux, auy, bxT int32
	var JP, auz, auA, bxU, bxV, bxW, JQ, auB, auC, JR, bxX, bxY, oC, bxZ, bx0, bx1 int32
	var bx2, bx3, auD, auE, auF, auG, bx4, bx5, bx6, JS, auH, auI, auJ, bx7, bx8, JT int32
	var bx9, bya, auK, JU, auL, auM, byb, JV, auN, auO, byc, byd, bye, JW, auP, auQ int32
	var JX, byf, byg, oD, byh, byi, byj, byk, byl, auR, auS, auT, auU, bym, byn, byo int32
	var JY, auV, auW, auX, byp, byq, JZ, byr, bys, auY, J0, auZ, au0, byt, J1, au1 int32
	var au2, byu, byv, byw, J2, au3, au4, au5, byx, byy, au6, byz, byA, J3, byB, hv int32
	var sp, J4, au7, au8, J5, au9, ava, avb, avc, byC, byD, byE, J6, avd, ave, byF int32
	var byG, ce, sq, byH, avf, byI, avg, byJ, byK, J7, J8, avh, avi, byL, avj, J9 int32
	var byM, avk, byN, byO, d4, sr, Ka, avl, avm, avn, avo, byP, byQ, byR, Kb, avp int32
	var avq, byS, byT, cf, ss, byU, avr, byV, avs, byW, byX, Kc, Kd, avt, avu, byY int32
	var avv, Ke, byZ, avw, by0, by1, d5, st, Kf, avx, avy, avz, avA, by2, by3, by4 int32
	var Kg, avB, avC, by5, by6, cg, su, by7, avD, by8, avE, by9, bza, Kh, Ki, avF int32
	var avG, bzb, avH, Kj, bzc, avI, bzd, bze, d6, sv, Kk, avJ, avK, avL, avM, bzf int32
	var bzg, bzh, Kl, avN, avO, oE, bzi, bzj, hw, bzk, bzl, avP, Km, avQ, avR, bzm int32
	var bzn, hx, bzo, bzp, bzq, avS, Kn, Ko, avT, avU, avV, avW, avX, bzr, bzs, bzt int32
	var bzu, Kp, avY, avZ, av0, av1, av2, Kq, bzv, av3, bzw, bzx, av4, av5, oF, av6 int32
	var bzy, bzz, bzA, bzB, Kr, av7, bzC, ch, av8, bzD, bzE, bzF, bzG, Ks, av9, awa int32
	var Kt, Ku, awb, awc, bzH, bzI, bzJ, awd, awe, bzK, bzL, bzM, bzN, awf, awg, bzO int32
	var bzP, bzQ, bzR, awh, awi, bzS, bzT, bzU, bzV, awj, awk, bzW, bzX, bzY, bzZ, awl int32
	var awm, bz0, bz1, bz2, bz3, awn, awo, bz4, bz5, bz6, bz7, awp, awq, bz8, bz9, bAa int32
	var bAb, awr, aws, bAc, bAd, bAe, bAf, awt, awu, bAg, bAh, bAi, bAj, awv, aww, bAk int32
	var bAl, bAm, bAn, awx, awy, bAo, bAp, bAq, bAr, awz, awA, bAs, bAt, bAu, bAv, awB int32
	var awC, bAw, bAx, bAy, bAz, awD, awE, bAA, bAB, bAC, bAD, awF, awG, bAE, bAF, bAG int32
	var bAH, awH, awI, bAI, bAJ, bAK, bAL, awJ, awK, bAM, bAN, bAO, bAP, awL, awM, bAQ int32
	var bAR, bAS, bAT, awN, awO, bAU, bAV, bAW, bAX, awP, awQ, bAY, bAZ, bA0, bA1, awR int32
	var awS, bA2, bA3, bA4, bA5, awT, awU, bA6, bA7, bA8, bA9, awV, awW, bBa, bBb, bBc int32
	var bBd, awX, awY, bBe, bBf, bBg, bBh, awZ, aw0, bBi, bBj, bBk, bBl, aw1, aw2, bBm int32
	var bBn, bBo, bBp, aw3, aw4, bBq, bBr, bBs, bBt, aw5, aw6, bBu, bBv, bBw, bBx, aw7 int32
	var aw8, bBy, bBz, bBA, bBB, aw9, axa, bBC, bBD, bBE, bBF, axb, axc, bBG, bBH, bBI int32
	var bBJ, axd, axe, bBK, bBL, bBM, bBN, axf, axg, bBO, bBP, bBQ, bBR, axh, axi, bBS int32
	var bBT, bBU, bBV, axj, axk, bBW, bBX, bBY, bBZ, axl, axm, bB0, bB1, bB2, bB3, axn int32
	var axo, bB4, bB5, bB6, bB7, axp, axq, bB8, bB9, bCa, bCb, axr, axs, bCc, bCd, bCe int32
	var bCf, axt, axu, bCg, bCh, bCi, bCj, sw, axv, axw, bCk, bCl, bCm, bCn, axx, axy int32
	var bCo, bCp, bCq, bCr, axz, axA, bCs, bCt, bCu, bCv, axB, axC, bCw, bCx, bCy, bCz int32
	var axD, axE, bCA, bCB, bCC, bCD, axF, axG, bCE, bCF, bCG, bCH, axH, axI, bCI, bCJ int32
	var bCK, bCL, axJ, axK, bCM, bCN, bCO, bCP, axL, axM, bCQ, bCR, bCS, bCT, axN, axO int32
	var bCU, bCV, bCW, bCX, axP, axQ, bCY, bCZ, bC0, bC1, axR, axS, bC2, bC3, bC4, bC5 int32
	var axT, axU, bC6, bC7, bC8, bC9, axV, axW, bDa, bDb, bDc, bDd, axX, axY, bDe, bDf int32
	var bDg, bDh, axZ, ax0, bDi, bDj, bDk, bDl, ax1, ax2, bDm, bDn, bDo, bDp, ax3, ax4 int32
	var bDq, bDr, bDs, bDt, ax5, ax6, bDu, bDv, bDw, bDx, ax7, ax8, bDy, bDz, bDA, bDB int32
	var ax9, aya, bDC, bDD, bDE, bDF, ayb, ayc, bDG, bDH, bDI, bDJ, ayd, aye, bDK, bDL int32
	var bDM, bDN, ayf, ayg, bDO, bDP, bDQ, bDR, ayh, ayi, bDS, bDT, bDU, bDV, ayj, ayk int32
	var bDW, bDX, bDY, bDZ, Kv, ayl, aym, bD0, bD1, bD2, t, sx, s, sy, d7, ayn int32
	var sz, sA, sB, sC, Kw, sD, sE, sF, sG, Kx, sH, sI, sJ, sK, Ky, sL int32
	var Kz, KA, KB, KC, KD, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int32
	var ej, sM, sN, ayo, ayp, ayq, ayr, ays, ayt, ayu, ayv, ayw, ayx, ayy, ayz, ayA int32
	var ayB, ayC, KE, KF, KG, KH, KI, ayD, KJ, KK, oG, ayE, ayF, ayG, ayH, ayI int32
	var ayJ, ayK, KL, ek, oH, KM, KN, KO, KP, KQ, KR, hy, ayL, ayM, ayN, ayO int32
	var KS, el, ayP, ayQ, ayR, ayS, ayT, ayU, ayV, ayW, ayX, ayY, ayZ, ay0, ay1, ay2 int32
	var ay3, ay4, ay5, ay6, hz, KT, hA, ay7, ay8, sO, sP, ay9, aza, azb, azc, KU int32
	var sQ, azd, aze, azf, azg, hB, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR int32
	var oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7 int32
	var o8, o9, pa, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn int32
	var po, pp, pq, pr, ps, pt, pu, pv, azh, pw, px, py, pz, pA, pB, pC int32
	var pD, pE, pF, pG, pH, pI, pJ, pK, azi, KV, KW, an, sR, pL, pM, pN int32
	var pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY, azj, pZ, p0, p1, p2 int32
	var p3, p4, p5, p6, p7, p8, p9, qa, azk, qb, qc, qd, azl, qe, qf, qg int32
	var qh, qi, qj, qk, ql, qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw int32
	var qx, qy, qz, azm, sS, azn, sT, azo, sU, ao, ap, aq, qA, azp, hC, hD int32
	var azq, azr, azs, azt, azu, azv, azw, azx, azy, azz, azA, azB, azC, azD, azE, azF int32
	var qB, qC, qD, qE, qF, azG, azH, azI, azJ, azK, azL, qG, hE, hF, KX, KY int32
	var KZ, K0, K1, K2, azM, qH, hG, hH, hI, K3, K4, K5, K6, K7, K8, azN int32
	var qI, azO, hJ, hK, azP, hL, hM, azQ, hN, K9, La, hO, ar, as, at, sV int32
	var sW, sX, sY, Lb, hP, hQ, hR, hS, hT, hU, hV, azR, hW, Lc, Ld, Le int32
	var Lf, Lg, Lh, azS, qJ, hX, hY, azT, hZ, h0, azU, h1, Li, h2, sZ, s0 int32
	var s1, s2, s3, h3, qK, qL, qM, qN, qO, s4, s5, s6, s7, qP, azV, s8 int32
	var qQ, Lj, Lk, Ll, Lm, Ln, azW, qR, azX, h4, qS, Lo, Lp, Lq, Lr, Ls int32
	var azY, h5, h6, azZ, h7, az0, h8, S, T, U, em, en, eo, ep, Lt, Lu int32
	var bD3, bD4, bD5, az1, eq, er, es, et, eu, Lv, Lw, Lx, Ly, Lz, LA, LB int32
	var v, w, x, az2, az3, Q, s9, ta, az4, az5, az6, az7, az8, az9, aAa, aAb int32
	var tb, tc, td, te, tf, tg, aAc, ev, ew, LC, bD6, bD7, bD8, LD, aAd, aAe int32
	var aAf, h9, ia, LE, ci, cj, ck, cl, cm, th, ti, tj, tk, tl, tm, qT int32
	var qU, qV, qW, qX, qY, qZ, aAg, q0, cn, co, q1, aAh, aAi, aAj, aAk, aAl int32
	var aAm, aAn, aAo, c, j, d, e, f, g, h, i, k, tn, aAp, aAq, to int32
	var aAr, aAs, tp, aAt, aAu, aAv, aAw, aAx, aAy, aAz, aAA, aAB, aAC, aAD, aAE, aAF int32
	var aAG, aAH, aAI, bD9, aAJ, bEa, bEb, LF, aAK, tq, bEc, aAL, aAM, bEd, bEe, bEf int32
	var bEg, bEh, bEi, aAN, LG int32
	var bEj, bEk, bEl, bEm, tr, bEn int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aAX, aDx, aE9, aFj, aFA, aFT, aF3, aGm, aGx, aGS, aG2, aHj, aHt, aHO, aHY, aIi
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aIB, aIL, aI2, aJl, aJH, aJR, aKd, aKy, aL8, aMg, aMr, aMA, aNm, aNu, aNJ, aN3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aOe, aOp, aOz, aOJ, aOT, aO5, aPf, aPp, aPz, aPL, aPX, aP9, aQl, aQx, aQJ, aQT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aQ3, aRd, aRn, aRz, aRL, aRX, aR9, aSl, aSH, aST, aS5, aTr, aTD, aTN, aTZ, aUb
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aUn, aUz, aUL, aUX, aU9, aVl, aVv, aVP, aV2, aWf, aWp, aWz, aWJ, aWT, aW3, aXd
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aXn, aXx, aXH, aXR, aX1, aZq, aZC, aZM, aZW, aZ8, a0k, a0u, a0G, a0S, a04, a1g
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a1s, a1C, a1M, a1Y, a2k, a2w, a2I, a2U, a24, a3e, a3o, a3y, a3K, a3W, a38, a4i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a4s, a4E, a4Q, a40, a5a, a5k, a5u, a5G, a5Q, a50, a6a, a6m, a6w, a6G, a6S, a62
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a7e, a7q, a7A, a7K, a7W, a78, a8k, a8w, a8I, a8U, a86, a9i, a9u, a9G, a9Q, a92
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bae, baq, baA, baK, baU, ba5, bbe, bbE, bbO, bbY, bb8, bcn, bcy, bcI, bcS, bc2
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bdc, bdm, bdw, bdG, bdQ, bd0, bek, bev, beF, beP, be6, bfg, bfq, bfA, bfL, bfV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bf5, bgf, bgp, bgz, bgJ, bgT, bg3, bhd, bhn, bhx, bhH, bhR, bh1, bib, bil, biv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = biF, biP, biZ, bi9, bjj, bjt, bjD, bjN, bjX, bj7, bkh, bkr, bkB, bkL, bkV, bk5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = blf, blp, blz, blJ, blT, bl3, bmd, bmn, bmx, bmH, bmR, bm1, bnb, bnl, bnw, bnG
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bnQ, bn0, boa, bok, bou, boE, boO, boY, bo8, bpi, bps, bpC, bpW, bqf, bqq, bqA
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bqI, bq1, bq9, brh, brp, brx, brG, brO, br3, bsd, bsn, bsH, bsR, bs0, bs9, btN
	_, _, _, _, _, _, _, _ = btX, bwP, bwZ, bw8, bxh, bxr, bxA, bzC
	cp = 0
	aAO = m.G0
	b = aAO - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cp
	aAP = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(aAP)+uint32(_consts[0])))
	if LH == cp {
		goto mb
	}
	if LH == l0 {
		LG = cp
		goto ar
	}
	aAQ = m.G1
	aAR = m.G6
	aAS = *(*int32)(unsafe.Add(a, uint32(aAR)))
	m.Env.PyErr_SetString(m, aAS, aAQ+123218)
	a = m.M
	LG = -1
ar:
	m.G0 = b + 272
	return LG
mb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	LI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < LI {
		goto mc
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = LI + 1
mc:
	LJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(LJ)+uint32(_consts[0]))) = l0
	q2 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(LJ)+uint32(_consts[1]))) = q2
	au = 1
	if q2 == 0 {
		q0 = au
		goto u
	}
	LK = *(*int32)(unsafe.Add(a, uint32(q2)))
	if 1073741823 < LK {
		goto md
	}
	*(*int32)(unsafe.Add(a, uint32(q2))) = LK + 1
md:
	LL = m.G1
	LM = m.Env.PyImport_AddModuleRef(m, LL+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(LL)+uint32(_consts[2]))) = LM
	if LM == 0 {
		q0 = au
		goto u
	}
	LN = m.G1
	LO = m.Env.PyImport_AddModuleRef(m, LN+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(LN)+uint32(_consts[3]))) = LO
	if LO == 0 {
		q0 = au
		goto u
	}
	LP = 0
	ts = m.G1
	aAT = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[0])))
	aAU = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[2])))
	aAV = m.Env.PyObject_SetAttrString(m, aAT, ts+106005, aAU)
	a = m.M
	if aAV < LP {
		cn = LP
		co = au
		goto i
	}
	aAW = m.G7
	tt = *(*int32)(unsafe.Add(a, uint32(aAW)))
	if tt&-65536 == 51314688 {
		goto as
	}
	LQ = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(tt) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(tt)>>(uint(LQ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	tu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = tu + 57950
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = tu + 61814
	LR = b + 64
	aAX = m.Env.PyOS_snprintf(m, LR, int32(200), tu+92658, b+LQ)
	a = m.M
	tv = 0
	aAY = m.Env.PyErr_WarnEx(m, tv, LR, int32(1))
	a = m.M
	if tv <= aAY {
		goto as
	}
	ib = 0
	aAh = tv
	aAi = 1
	aAj = ib
	aAk = ib
	aAl = ib
	aAm = ib
	aAn = ib
me:
	aAo = 0
	c = aAh
	j = aAi
	d = aAj
	e = aAk
	f = aAl
	g = aAm
	h = aAn
	i = aAo
	k = aAo
a:
	tn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if tn == 0 {
		goto J
	}
	aAp = *(*int32)(unsafe.Add(a, uint32(tn)))
	if 1073741823 < aAp {
		goto J
	}
	aAq = aAp + -1
	*(*int32)(unsafe.Add(a, uint32(tn))) = aAq
	if aAq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, tn)
	a = m.M
J:
	to = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if to == 0 {
		goto K
	}
	aAr = *(*int32)(unsafe.Add(a, uint32(to)))
	if 1073741823 < aAr {
		goto K
	}
	aAs = aAr + -1
	*(*int32)(unsafe.Add(a, uint32(to))) = aAs
	if aAs != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, to)
	a = m.M
K:
	tp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if tp == 0 {
		goto L
	}
	aAt = *(*int32)(unsafe.Add(a, uint32(tp)))
	if 1073741823 < aAt {
		goto L
	}
	aAu = aAt + -1
	*(*int32)(unsafe.Add(a, uint32(tp))) = aAu
	if aAu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, tp)
	a = m.M
L:
	if i == 0 {
		goto M
	}
	aAv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aAv {
		goto M
	}
	aAw = aAv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aAw
	if aAw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	if c == 0 {
		goto N
	}
	aAx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aAx {
		goto N
	}
	aAy = aAx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aAy
	if aAy != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if d == 0 {
		goto O
	}
	aAz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aAz {
		goto O
	}
	aAA = aAz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aAA
	if aAA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if e == 0 {
		goto P
	}
	aAB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aAB {
		goto P
	}
	aAC = aAB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aAC
	if aAC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	if f == 0 {
		goto Q
	}
	aAD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aAD {
		goto Q
	}
	aAE = aAD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aAE
	if aAE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	if g == 0 {
		goto R
	}
	aAF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aAF {
		goto R
	}
	aAG = aAF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aAG
	if aAG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	if h == 0 {
		goto S
	}
	aAH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aAH {
		goto S
	}
	aAI = aAH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aAI
	if aAI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	bD9 = m.G1
	aAJ = *(*int32)(unsafe.Add(a, uint32(bD9)+uint32(_consts[0])))
	if aAJ == 0 {
		goto mf
	}
	bEa = m.G1
	bEb = *(*int32)(unsafe.Add(a, uint32(bEa)+uint32(_consts[1])))
	if k^1|base.B2i32(bEb == 0) != 0 {
		tq = aAJ
		goto mg
	}
	LF = m.G1
	Fn389(m, LF+57945, j, LF+2451)
	a = m.M
	aAK = *(*int32)(unsafe.Add(a, uint32(LF)+uint32(_consts[0])))
	if aAK == 0 {
		goto j
	}
	tq = aAK
mg:
	bEc = m.G1
	*(*int32)(unsafe.Add(a, uint32(bEc)+uint32(_consts[0]))) = 0
	aAL = *(*int32)(unsafe.Add(a, uint32(tq)))
	if 1073741823 < aAL {
		goto j
	}
	aAM = aAL + -1
	*(*int32)(unsafe.Add(a, uint32(tq))) = aAM
	if aAM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, tq)
	a = m.M
j:
	bEh = m.G1
	bEi = *(*int32)(unsafe.Add(a, uint32(bEh)+uint32(_consts[0])))
	if bEi != 0 {
		goto mh
	}
	aAN = -1
mi:
	LG = aAN
	goto ar
i:
	q1 = 0
	aAh = cn
	aAi = co
	aAj = q1
	aAk = q1
	aAl = q1
	aAm = q1
	aAn = q1
	goto me
u:
	cn = 0
	co = q0
	goto i
as:
	tw = 0
	aAZ = m.G1
	LS = m.Env.PyTuple_New(m, tw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aAZ)+uint32(_consts[4]))) = LS
	if LS == tw {
		cn = tw
		co = au
		goto i
	}
	tx = 0
	LT = m.G1
	LU = m.Env.PyBytes_FromStringAndSize(m, LT+125401, tx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(LT)+uint32(_consts[5]))) = LU
	if LU == tx {
		cn = tx
		co = au
		goto i
	}
	ty = 0
	LV = m.G1
	LW = m.Env.PyUnicode_FromStringAndSize(m, LV+125401, ty)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(LV)+uint32(_consts[6]))) = LW
	if LW == ty {
		cn = ty
		co = au
		goto i
	}
	tz = 0
	I = m.Env.PyBytes_FromStringAndSize(m, tz, int32(100153))
	a = m.M
	if I == tz {
		cn = tz
		co = au
		goto i
	}
	ic = I + 16
	LX = 0
	LY = LX
	tA = LX
mj:
	aA0 = m.G1
	aA1 = int32(*(*uint8)(unsafe.Add(a, uint32(aA0+140288+tA))))
	ex = LY
	q3 = aA1 | 65280
	cq = tA + 1
mk:
	if q3&1 == 0 {
		goto ml
	}
	aA2 = m.G1
	aA3 = int32(*(*uint8)(unsafe.Add(a, uint32(aA2+140288+cq))))
	*(*uint8)(unsafe.Add(a, uint32(ic+ex))) = uint8(aA3)
	LZ = 1
	q5 = ex + LZ
	q6 = cq + LZ
mm:
	if 100153 <= uint32(q5) {
		goto mn
	}
	if q3&512 == 0 {
		LY = q5
		tA = q6
		goto mj
	}
	ex = q5
	q3 = int32(uint32(q3) >> 1)
	cq = q6
	goto mk
mn:
	if q6 != 38769 {
		goto mo
	}
	tF = 0
	tG = tF
	q7 = tF
	tH = tF
mp:
	aA7 = m.G1
	aA8 = int32(*(*uint16)(unsafe.Add(a, uint32(aA7+134976+q7))))
	L6 = aA8 & 4095
	Ma = 0
	q8 = m.Env.PyUnicode_DecodeUTF8(m, ic+tG, L6, Ma)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q8
	if q8 == Ma {
		q9 = q8
		goto at
	}
	if uint32(tH) < 300 {
		q9 = q8
		goto at
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	aA9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	q9 = aA9
at:
	if q9 != 0 {
		goto mq
	}
	Mb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Mb {
		goto T
	}
	Mc = Mb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = Mc
	if Mc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	cn = 0
	co = 1
	goto i
ml:
	L0 = cq + 2
	aA4 = m.G1
	L3 = aA4 + 140288 + cq
	L4 = int32(*(*int8)(unsafe.Add(a, uint32(L3))))
	tB = L4 & 255
	id = int32(*(*uint8)(unsafe.Add(a, uint32(L3+1))))
	if L4 <= -1 {
		goto mr
	}
	tC = L0
	tD = tB
	q4 = id
au:
	tE = q4 + 3
	if tE == 0 {
		goto ms
	}
	base.MemoryCopy(m, ic+ex, ic+(ex-(tD+q4))+-3, tE)
ms:
	q5 = tE + ex
	q6 = tC
	goto mm
mr:
	if !(base.I32_extend8_s(id) < 0) {
		tC = L0
		tD = id<<2&384 + tB
		q4 = id & 31
		goto au
	}
	aA5 = m.G1
	aA6 = int32(*(*uint8)(unsafe.Add(a, uint32(aA5+140288+cq+2))))
	tC = cq + 3
	tD = id<<7&16256 + tB
	q4 = aA6
	goto au
v:
	aAg = 0
	c = qT
	j = qU
	d = qV
	e = qW
	f = qX
	g = qY
	h = aAg
	i = aAg
	k = qZ
	goto a
x:
	qT = th
	qU = ti
	qV = tj
	qW = tk
	qX = tl
	qY = 0
	qZ = tm
	goto v
k:
	th = ci
	ti = cj
	tj = ck
	tk = cl
	tl = 0
	tm = cm
	goto x
r:
	LE = 0
	ci = LE
	cj = h9
	ck = LE
	cl = LE
	cm = ia
	goto k
av:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	cn = 0
	co = aAf
	goto i
mo:
	bD6 = m.G1
	bD7 = m.G6
	bD8 = *(*int32)(unsafe.Add(a, uint32(bD7)))
	m.Env.PyErr_SetString(m, bD8, bD6+90949)
	a = m.M
	LD = 1
	aAd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aAd {
		h9 = LD
		ia = 0
		goto r
	}
	aAe = aAd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aAe
	if aAe != 0 {
		h9 = LD
		ia = 0
		goto r
	}
	aAf = LD
	goto av
mt:
	tI = Md
	ra = -904
mu:
	Mf = m.G1
	aBb = int32(*(*uint16)(unsafe.Add(a, uint32(Mf+139376+ra+904))))
	Mg = aBb & 2047
	Mh = m.Env.PyBytes_FromStringAndSize(m, ic+tI, Mg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Mf+916500+ra)+uint32(_consts[7]))) = Mh
	if Mh != 0 {
		goto mv
	}
	tJ = 1
	Mi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Mi {
		ev = tJ
		ew = 0
		goto s
	}
	Mj = Mi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = Mj
	Mk = 0
	if Mj == Mk {
		aAf = tJ
		goto av
	}
	ev = tJ
	ew = Mk
s:
	LC = 0
	ci = LC
	cj = ev
	ck = LC
	cl = LC
	cm = ew
	goto k
mq:
	aBa = m.G1
	*(*int32)(unsafe.Add(a, uint32(aBa+916500+q7+1320))) = q9
	Md = tG + L6
	Me = tH + 1
	if Me != 1100 {
		tG = Md
		q7 = q7 + 4
		tH = Me
		goto mp
	}
	goto mt
mw:
	Mm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Mm {
		goto aw
	}
	Mn = Mm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = Mn
	if Mn != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aw:
	tK = 1320
mx:
	Mo = 1
	aBc = m.G1
	aBd = *(*int32)(unsafe.Add(a, uint32(aBc+916500+tK)))
	aBe = m.Env.PyObject_Hash(m, aBd)
	a = m.M
	if aBe == -1 {
		q0 = Mo
		goto u
	}
	Mp = tK + 4
	if Mp != 6624 {
		tK = Mp
		goto mx
	}
	aBf = m.G1
	Mq = m.Env.PyFloat_FromDouble(m, float64(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aBf)+uint32(_consts[8]))) = Mq
	if Mq == 0 {
		q0 = Mo
		goto u
	}
	Mr = m.G1
	ey = 0
	rb = -144
	tL = Mr + 179048
	tM = Mr + 178872
my:
	if 24 < uint32(ey) {
		goto mz
	}
	aBg = m.G1
	bEj = int64(*(*int8)(unsafe.Add(a, uint32(aBg+179072+ey))))
	tr = bEj
U:
	aBi = m.G1
	Ms = m.Env.PyLong_FromLongLong(m, tr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aBi+916500+rb)+uint32(_consts[9]))) = Ms
	if Ms == 0 {
		goto T
	}
	Mt = rb + 4
	if Mt != 0 {
		ey = ey + 1
		rb = Mt
		tL = tL + 2
		tM = tM + 8
		goto my
	}
	rc = 0
	aBj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aBj != 0 {
		Q = rc
		goto e
	}
	Mu = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if Mu == 0 {
		goto y
	}
	aBk = m.G1
	ie = m.Env.PyUnicode_FromStringAndSize(m, aBk+114226, int32(9))
	a = m.M
	if ie == 0 {
		goto y
	}
	ig = m.Env.PyObject_GetItem(m, Mu, ie)
	a = m.M
	Mv = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < Mv {
		goto ax
	}
	Mw = Mv + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = Mw
	if Mw != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
ax:
	if ig == 0 {
		goto y
	}
	Mx = m.Env.PyObject_IsTrue(m, ig)
	a = m.M
	My = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < My {
		goto ay
	}
	Mz = My + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = Mz
	if Mz != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
ay:
	if Mx == -1 {
		goto y
	}
	aBl = m.G1
	*(*int32)(unsafe.Add(a, uint32(aBl)+uint32(_consts[10]))) = Mx
mA:
	aBo = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = aBo
	MB = 1
	ih = m.Env.PyTuple_Pack(m, MB, b)
	a = m.M
	if ih == 0 {
		goto mB
	}
	MC = m.G1
	MD = Fn371(m, 0, MC+660400, ih)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MC)+uint32(_consts[11]))) = MD
	ME = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < ME {
		MG = MD
		goto mC
	}
	MF = ME + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = MF
	if MF != 0 {
		goto mD
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
mD:
	aBp = m.G1
	aBq = *(*int32)(unsafe.Add(a, uint32(aBp)+uint32(_consts[11])))
	MG = aBq
mC:
	if MG != 0 {
		goto mE
	}
mB:
	aBr = m.Env.PyErr_Occurred(m)
	a = m.M
	if aBr != 0 {
		s9 = rc
		ta = MB
		goto V
	}
mE:
	aBs = m.Env.PyErr_Occurred(m)
	a = m.M
	if aBs != 0 {
		Q = rc
		goto e
	}
	tN = m.G1
	MH = 0
	aBt = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[11])))
	MI = Fn371(m, aBt, tN+660488, MH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[12]))) = MI
	if MI != 0 {
		goto mF
	}
	aBu = m.Env.PyErr_Occurred(m)
	a = m.M
	if aBu != 0 {
		Q = MH
		goto e
	}
mF:
	aBv = m.G1
	aBw = *(*int32)(unsafe.Add(a, uint32(aBv)+uint32(_consts[13])))
	if aBw == 0 {
		goto mG
	}
	MJ = 0
	tO = m.G1
	aBx = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[0])))
	aBy = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[14])))
	aBz = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[15])))
	aBA = m.Env.PyObject_SetAttr(m, aBx, aBy, aBz)
	a = m.M
	if aBA < MJ {
		Q = MJ
		goto e
	}
mG:
	tP = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if tP != 0 {
		goto mH
	}
	s9 = 0
	ta = 1
V:
	az4 = s9
	az5 = ta
	az6 = 0
mI:
	az7 = az4
	az8 = az5
	az9 = az6
	aAa = 0
mJ:
	aAb = 0
	tb = az7
	tc = az8
	td = az9
	te = aAa
	tf = aAb
	tg = aAb
W:
	aAc = 0
	c = tb
	j = tc
	d = td
	e = te
	f = tf
	g = tg
	h = aAc
	i = aAc
	k = 1
	goto a
mv:
	Ml = ra + 4
	if Ml != 0 {
		tI = tI + Mg
		ra = Ml
		goto mu
	}
	goto mw
mz:
	if !(28 < uint32(ey)) {
		bEk = int64(*(*int16)(unsafe.Add(a, uint32(tL))))
		tr = bEk
		goto U
	}
	if !(32 < uint32(ey)) {
		aBh = m.G1
		bEl = int64(*(*int32)(unsafe.Add(a, uint32(aBh+179120+rb+28))))
		tr = bEl
		goto U
	}
	bEm = *(*int64)(unsafe.Add(a, uint32(tM)))
	tr = bEm
	goto U
e:
	s9 = Q
	ta = 1
	goto V
y:
	MA = 1
	aBm = m.G1
	*(*int32)(unsafe.Add(a, uint32(aBm)+uint32(_consts[10]))) = MA
	aBn = m.Env.PyErr_Occurred(m)
	a = m.M
	if aBn != 0 {
		s9 = rc
		ta = MA
		goto V
	}
	goto mA
mH:
	aBB = m.G1
	aBC = m.Env.PyDict_GetItemString(m, tP, aBB+57950)
	a = m.M
	if aBC != 0 {
		goto mK
	}
	MK = 0
	ML = m.G1
	aBD = *(*int32)(unsafe.Add(a, uint32(ML)+uint32(_consts[0])))
	aBE = m.Env.PyDict_SetItemString(m, tP, ML+57950, aBD)
	a = m.M
	if aBE < MK {
		Q = MK
		goto e
	}
mK:
	MM = 0
	aBF = Fn372(m)
	a = m.M
	if aBF < MM {
		Q = MM
		goto e
	}
	MN = 0
	aBG = Fn373(m)
	a = m.M
	if aBG < MN {
		Q = MN
		goto e
	}
	MO = 0
	aBH = Fn374(m)
	a = m.M
	if aBH < MO {
		Q = MO
		goto e
	}
	MP = 0
	aBI = Fn375(m)
	a = m.M
	if aBI < MP {
		Q = MP
		goto e
	}
	MQ = 0
	aBJ = Fn376(m)
	a = m.M
	if aBJ < MQ {
		Q = MQ
		goto e
	}
	MR = 0
	aBK = Fn377(m)
	a = m.M
	if aBK < MR {
		Q = MR
		goto e
	}
	MS = 0
	aBL = Fn378(m)
	a = m.M
	if aBL < MS {
		Q = MS
		goto e
	}
	MT = 0
	aBM = Fn379(m)
	a = m.M
	if aBM < MT {
		az3 = MT
		goto az
	}
	MU = 0
	aBN = Fn380(m)
	a = m.M
	if aBN < MU {
		az3 = MU
		goto az
	}
	tQ = 0
	E = 1
	aBO = Fn381(m)
	a = m.M
	if tQ <= aBO {
		goto mL
	}
	ez = 0
	c = ez
	j = 1
	d = tQ
	e = ez
	f = ez
	g = ez
	h = ez
	i = ez
	k = E
	goto a
az:
	az4 = 0
	az5 = 1
	az6 = az3
	goto mI
mL:
	r = m.G1
	aBP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aBP
	aBQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aBQ
	bEn = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bEn
	aBR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aBR
	aBS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aBS
	aBT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aBT
	aBU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aBU
	aBV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aBV
	aBW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aBW
	aBX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aBX
	aBY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aBY
	aBZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aBZ
	aB0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aB0
	aB1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB1
	aB2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB2
	aB3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aB3
	aB4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aB4
	aB5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aB5
	aB6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aB6
	aB7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aB7
	aB8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aB8
	aB9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aB9
	aCa = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aCa
	aCb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aCb
	aCc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aCc
	aCd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aCd
	aCe = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aCe
	aCf = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aCf
	aCg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aCg
	aCh = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aCh
	aCi = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aCi
	aCj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aCj
	aCk = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aCk
	aCl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aCl
	aCm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aCm
	aCn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aCn
	aCo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aCo
	aCp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aCp
	aCq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aCq
	tR = Fn382(m, b+64, 40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tR
	if tR == 0 {
		eA = 0
		c = eA
		j = 18
		d = tQ
		e = eA
		f = eA
		g = eA
		h = eA
		i = eA
		k = E
		goto a
	}
	MV = m.G1
	aCr = *(*int32)(unsafe.Add(a, uint32(MV)+uint32(_consts[1])))
	aCs = *(*int32)(unsafe.Add(a, uint32(MV)+uint32(_consts[55])))
	aCt = m.Env.PyDict_SetItem(m, aCr, aCs, tR)
	a = m.M
	if !(0 <= aCt) {
		cr = 0
		c = cr
		j = 18
		d = cr
		e = cr
		f = cr
		g = cr
		h = cr
		i = cr
		k = E
		goto a
	}
	tS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	MW = *(*int32)(unsafe.Add(a, uint32(tS)))
	if 1073741823 < MW {
		goto aA
	}
	MX = MW + -1
	*(*int32)(unsafe.Add(a, uint32(tS))) = MX
	if MX != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, tS)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aCu = m.G1
	aCv = *(*int32)(unsafe.Add(a, uint32(aCu)+uint32(_consts[14])))
	tT = Fn383(m, aCv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tT
	if tT == 0 {
		cs = 0
		c = cs
		j = 56
		d = cs
		e = cs
		f = cs
		g = cs
		h = cs
		i = cs
		k = E
		goto a
	}
	MY = m.G1
	aCw = *(*int32)(unsafe.Add(a, uint32(MY)+uint32(_consts[1])))
	aCx = *(*int32)(unsafe.Add(a, uint32(MY)+uint32(_consts[56])))
	aCy = m.Env.PyDict_SetItem(m, aCw, aCx, tT)
	a = m.M
	if !(0 <= aCy) {
		ct = 0
		c = ct
		j = 56
		d = ct
		e = ct
		f = ct
		g = ct
		h = ct
		i = ct
		k = E
		goto a
	}
	tU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	MZ = *(*int32)(unsafe.Add(a, uint32(tU)))
	if 1073741823 < MZ {
		goto aB
	}
	M0 = MZ + -1
	*(*int32)(unsafe.Add(a, uint32(tU))) = M0
	if M0 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, tU)
	a = m.M
aB:
	tV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tV
	tW = m.G1
	aCz = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[1])))
	aCA = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[14])))
	aCB = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[57])))
	aCC = m.Env.PyDict_SetItem(m, aCz, aCA, aCB)
	a = m.M
	if tV <= aCC {
		goto mM
	}
	v = 57
	w = tV
	x = E
d:
	az2 = 0
	ci = az2
	cj = v
	ck = w
	cl = az2
	cm = x
	goto k
mM:
	M1 = 0
	tX = m.G1
	aCD = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[1])))
	aCE = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[54])))
	aCF = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[58])))
	aCG = m.Env.PyDict_SetItem(m, aCD, aCE, aCF)
	a = m.M
	if !(M1 <= aCG) {
		v = 58
		w = M1
		x = E
		goto d
	}
	M2 = 0
	tY = m.G1
	aCH = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[1])))
	aCI = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[59])))
	aCJ = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[60])))
	aCK = m.Env.PyDict_SetItem(m, aCH, aCI, aCJ)
	a = m.M
	if !(M2 <= aCK) {
		v = 60
		w = M2
		x = E
		goto d
	}
	aCL = m.G1
	aCM = *(*int32)(unsafe.Add(a, uint32(aCL)+uint32(_consts[61])))
	M3 = 0
	rd = Fn384(m, aCM, M3, M3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = rd
	if rd == 0 {
		cu = 0
		c = cu
		j = 62
		d = cu
		e = cu
		f = cu
		g = cu
		h = cu
		i = cu
		k = E
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rd
	M4 = m.G1
	aCN = *(*int32)(unsafe.Add(a, uint32(M4)+uint32(_consts[1])))
	aCO = *(*int32)(unsafe.Add(a, uint32(M4)+uint32(_consts[62])))
	aCP = m.Env.PyDict_SetItem(m, aCN, aCO, rd)
	a = m.M
	if !(0 <= aCP) {
		cv = 0
		c = cv
		j = 62
		d = cv
		e = cv
		f = cv
		g = cv
		h = cv
		i = cv
		k = E
		goto a
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	M5 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	if 1073741823 < M5 {
		goto aC
	}
	M6 = M5 + -1
	*(*int32)(unsafe.Add(a, uint32(tZ))) = M6
	if M6 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, tZ)
	a = m.M
aC:
	t0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t0
	aCQ = m.G1
	aCR = *(*int32)(unsafe.Add(a, uint32(aCQ)+uint32(_consts[63])))
	re = Fn384(m, aCR, t0, t0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = re
	if re == 0 {
		cw = 0
		c = cw
		j = 63
		d = cw
		e = cw
		f = cw
		g = cw
		h = cw
		i = cw
		k = E
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = re
	M7 = m.G1
	aCS = *(*int32)(unsafe.Add(a, uint32(M7)+uint32(_consts[1])))
	aCT = *(*int32)(unsafe.Add(a, uint32(M7)+uint32(_consts[64])))
	aCU = m.Env.PyDict_SetItem(m, aCS, aCT, re)
	a = m.M
	if !(0 <= aCU) {
		cx = 0
		c = cx
		j = 63
		d = cx
		e = cx
		f = cx
		g = cx
		h = cx
		i = cx
		k = E
		goto a
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	M8 = *(*int32)(unsafe.Add(a, uint32(t1)))
	if 1073741823 < M8 {
		goto aD
	}
	M9 = M8 + -1
	*(*int32)(unsafe.Add(a, uint32(t1))) = M9
	if M9 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, t1)
	a = m.M
aD:
	rf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rf
	aCV = m.G1
	aCW = *(*int32)(unsafe.Add(a, uint32(aCV)+uint32(_consts[65])))
	rg = Fn384(m, aCW, rf, rf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = rg
	Na = 64
	if rg == rf {
		h9 = Na
		ia = E
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rg
	av = 0
	Nb = m.G1
	aCX = *(*int32)(unsafe.Add(a, uint32(Nb)+uint32(_consts[1])))
	aCY = *(*int32)(unsafe.Add(a, uint32(Nb)+uint32(_consts[65])))
	aCZ = m.Env.PyDict_SetItem(m, aCX, aCY, rg)
	a = m.M
	if aCZ < av {
		c = av
		j = Na
		d = av
		e = av
		f = av
		g = av
		h = av
		i = av
		k = E
		goto a
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Nc = *(*int32)(unsafe.Add(a, uint32(t2)))
	if 1073741823 < Nc {
		goto aE
	}
	Nd = Nc + -1
	*(*int32)(unsafe.Add(a, uint32(t2))) = Nd
	if Nd != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, t2)
	a = m.M
aE:
	t3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t3
	ii = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn385(m, ii, b+60, b+52, b+48)
	a = m.M
	Ne = m.G1
	aC0 = *(*int32)(unsafe.Add(a, uint32(Ne)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC0
	t4 = 67
	aC1 = *(*int32)(unsafe.Add(a, uint32(Ne)+uint32(_consts[67])))
	t5 = Fn384(m, aC1, b+64, 1)
	a = m.M
	if t5 == t3 {
		Y = t4
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t5
	aC2 = m.G1
	aC3 = *(*int32)(unsafe.Add(a, uint32(aC2)+uint32(_consts[66])))
	t6 = Fn386(m, t5, aC3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t6
	if t6 == 0 {
		Y = t4
		goto l
	}
	Nf = m.G1
	aC4 = *(*int32)(unsafe.Add(a, uint32(Nf)+uint32(_consts[1])))
	aC5 = *(*int32)(unsafe.Add(a, uint32(Nf)+uint32(_consts[68])))
	aC6 = m.Env.PyDict_SetItem(m, aC4, aC5, t6)
	a = m.M
	if aC6 < 0 {
		Y = t4
		goto l
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Ng = *(*int32)(unsafe.Add(a, uint32(t7)))
	if 1073741823 < Ng {
		goto aF
	}
	Nh = Ng + -1
	*(*int32)(unsafe.Add(a, uint32(t7))) = Nh
	if Nh != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, t7)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ni = *(*int32)(unsafe.Add(a, uint32(t8)))
	if 1073741823 < Ni {
		goto aG
	}
	Nj = Ni + -1
	*(*int32)(unsafe.Add(a, uint32(t8))) = Nj
	if Nj != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, t8)
	a = m.M
aG:
	Nk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Nk
	aC7 = m.G1
	aC8 = *(*int32)(unsafe.Add(a, uint32(aC7)+uint32(_consts[68])))
	Nl = Fn383(m, aC8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Nl
	ij = 68
	if Nl == Nk {
		Y = ij
		goto l
	}
	t9 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t9
	if t9 == 0 {
		Y = ij
		goto l
	}
	Nm = m.G1
	aC9 = *(*int32)(unsafe.Add(a, uint32(Nm)+uint32(_consts[69])))
	aDa = *(*int32)(unsafe.Add(a, uint32(Nm)+uint32(_consts[57])))
	aDb = m.Env.PyDict_SetItem(m, t9, aC9, aDa)
	a = m.M
	if aDb < 0 {
		Y = ij
		goto l
	}
	aDc = m.G1
	aDd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aDe = *(*int32)(unsafe.Add(a, uint32(aDc)+uint32(_consts[70])))
	aDf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Nn = Fn387(m, aDd, aDe, aDf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Nn
	if Nn == 0 {
		Y = ij
		goto l
	}
	ua = *(*int32)(unsafe.Add(a, uint32(b)+56))
	No = *(*int32)(unsafe.Add(a, uint32(ua)))
	if 1073741823 < No {
		goto aH
	}
	Np = No + -1
	*(*int32)(unsafe.Add(a, uint32(ua))) = Np
	if Np != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ua)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ub = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Nq = *(*int32)(unsafe.Add(a, uint32(ub)))
	if 1073741823 < Nq {
		goto aI
	}
	Nr = Nq + -1
	*(*int32)(unsafe.Add(a, uint32(ub))) = Nr
	if Nr != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ub)
	a = m.M
aI:
	Ns = m.G1
	aDg = *(*int32)(unsafe.Add(a, uint32(Ns)+uint32(_consts[1])))
	aDh = *(*int32)(unsafe.Add(a, uint32(Ns)+uint32(_consts[18])))
	Nt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Nt
	aDi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aDj = m.Env.PyDict_SetItem(m, aDg, aDh, aDi)
	a = m.M
	if aDj < Nt {
		Y = ij
		goto l
	}
	uc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Nu = *(*int32)(unsafe.Add(a, uint32(uc)))
	if 1073741823 < Nu {
		goto aJ
	}
	Nv = Nu + -1
	*(*int32)(unsafe.Add(a, uint32(uc))) = Nv
	if Nv != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, uc)
	a = m.M
aJ:
	rh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rh
	aDk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn369(m, aDk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = rh
	aDl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn369(m, aDl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rh
	aDm = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn369(m, aDm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rh
mN:
	NA = 0
	u = 1
	NB = m.G1
	aDH = *(*int32)(unsafe.Add(a, uint32(NB)+uint32(_consts[1])))
	NC = *(*int32)(unsafe.Add(a, uint32(NB)+uint32(_consts[35])))
	aDI = m.Env.PyDict_SetItem(m, aDH, NC, NC)
	a = m.M
	if NA <= aDI {
		goto mO
	}
	v = 73
	w = NA
	x = u
	goto d
X:
	LB = 0
	c = Lv
	j = Lw
	d = Lx
	e = Ly
	f = LB
	g = LB
	h = LB
	i = Lz
	k = LA
	goto a
o:
	Lv = eq
	Lw = er
	Lx = es
	Ly = 0
	Lz = et
	LA = eu
	goto X
Y:
	bD3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bD4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bD5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn392(m, ii, bD3, bD4, bD5)
	a = m.M
	az1 = 0
	eq = az1
	er = Lt
	es = az1
	et = Lu
	eu = 1
	goto o
l:
	aDn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn369(m, aDn)
	a = m.M
	ri = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ri
	aDo = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn369(m, aDo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ri
	aDp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn369(m, aDp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ri
	aDq = m.G3
	aDr = *(*int32)(unsafe.Add(a, uint32(aDq)))
	aDs = Fn388(m, ii, aDr)
	a = m.M
	if aDs == ri {
		Lt = Y
		Lu = t3
		goto Y
	}
	cy = m.G1
	Fn389(m, cy+57950, Y, cy+2451)
	a = m.M
	Fn390(m, ii, b+40, b+44, b+56)
	a = m.M
	Nw = 0
	aDt = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[71])))
	aDu = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[72])))
	aDv = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[1])))
	aDw = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[73])))
	cz = Fn391(m, cy+656496, Nw, aDt, aDu, aDv, aDw)
	a = m.M
	if cz == 0 {
		Lt = 70
		Lu = Nw
		goto Y
	}
	aDx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cz)
	a = m.M
	Nx = m.G1
	aDy = *(*int32)(unsafe.Add(a, uint32(Nx)+uint32(_consts[1])))
	aDz = *(*int32)(unsafe.Add(a, uint32(Nx)+uint32(_consts[18])))
	aDA = m.Env.PyDict_SetItem(m, aDy, aDz, cz)
	a = m.M
	if !(0 <= aDA) {
		Lt = 70
		Lu = cz
		goto Y
	}
	Ny = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < Ny {
		goto aK
	}
	Nz = Ny + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = Nz
	if Nz != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aK:
	aDB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn369(m, aDB)
	a = m.M
	ud = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ud
	aDC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn369(m, aDC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ud
	aDD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn369(m, aDD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ud
	aDE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aDF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aDG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn392(m, ii, aDE, aDF, aDG)
	a = m.M
	goto mN
mO:
	ND = 0
	NE = m.G1
	aDJ = *(*int32)(unsafe.Add(a, uint32(NE)+uint32(_consts[1])))
	NF = *(*int32)(unsafe.Add(a, uint32(NE)+uint32(_consts[36])))
	aDK = m.Env.PyDict_SetItem(m, aDJ, NF, NF)
	a = m.M
	if !(ND <= aDK) {
		v = 74
		w = ND
		x = u
		goto d
	}
	NG = 0
	NH = m.G1
	aDL = *(*int32)(unsafe.Add(a, uint32(NH)+uint32(_consts[1])))
	NI = *(*int32)(unsafe.Add(a, uint32(NH)+uint32(_consts[37])))
	aDM = m.Env.PyDict_SetItem(m, aDL, NI, NI)
	a = m.M
	if !(NG <= aDM) {
		v = 75
		w = NG
		x = u
		goto d
	}
	NJ = 0
	NK = m.G1
	aDN = *(*int32)(unsafe.Add(a, uint32(NK)+uint32(_consts[1])))
	NL = *(*int32)(unsafe.Add(a, uint32(NK)+uint32(_consts[38])))
	aDO = m.Env.PyDict_SetItem(m, aDN, NL, NL)
	a = m.M
	if !(NJ <= aDO) {
		v = 76
		w = NJ
		x = u
		goto d
	}
	NM = 0
	NN = m.G1
	aDP = *(*int32)(unsafe.Add(a, uint32(NN)+uint32(_consts[1])))
	NO = *(*int32)(unsafe.Add(a, uint32(NN)+uint32(_consts[39])))
	aDQ = m.Env.PyDict_SetItem(m, aDP, NO, NO)
	a = m.M
	if !(NM <= aDQ) {
		v = 77
		w = NM
		x = u
		goto d
	}
	NP = 0
	NQ = m.G1
	aDR = *(*int32)(unsafe.Add(a, uint32(NQ)+uint32(_consts[1])))
	NR = *(*int32)(unsafe.Add(a, uint32(NQ)+uint32(_consts[40])))
	aDS = m.Env.PyDict_SetItem(m, aDR, NR, NR)
	a = m.M
	if !(NP <= aDS) {
		v = 78
		w = NP
		x = u
		goto d
	}
	NS = 0
	NT = m.G1
	aDT = *(*int32)(unsafe.Add(a, uint32(NT)+uint32(_consts[1])))
	NU = *(*int32)(unsafe.Add(a, uint32(NT)+uint32(_consts[41])))
	aDU = m.Env.PyDict_SetItem(m, aDT, NU, NU)
	a = m.M
	if !(NS <= aDU) {
		v = 79
		w = NS
		x = u
		goto d
	}
	NV = 0
	NW = m.G1
	aDV = *(*int32)(unsafe.Add(a, uint32(NW)+uint32(_consts[1])))
	NX = *(*int32)(unsafe.Add(a, uint32(NW)+uint32(_consts[42])))
	aDW = m.Env.PyDict_SetItem(m, aDV, NX, NX)
	a = m.M
	if !(NV <= aDW) {
		v = 80
		w = NV
		x = u
		goto d
	}
	NY = 0
	NZ = m.G1
	aDX = *(*int32)(unsafe.Add(a, uint32(NZ)+uint32(_consts[1])))
	aDY = *(*int32)(unsafe.Add(a, uint32(NZ)+uint32(_consts[52])))
	aDZ = m.G31
	aD0 = m.Env.PyDict_SetItem(m, aDX, aDY, aDZ)
	a = m.M
	if !(NY <= aD0) {
		v = 83
		w = NY
		x = u
		goto d
	}
	rj = 0
	N0 = m.G1
	aD1 = *(*int32)(unsafe.Add(a, uint32(N0)+uint32(_consts[1])))
	aD2 = *(*int32)(unsafe.Add(a, uint32(N0)+uint32(_consts[53])))
	aD3 = m.G31
	aD4 = m.Env.PyDict_SetItem(m, aD1, aD2, aD3)
	a = m.M
	if !(rj <= aD4) {
		v = 84
		w = rj
		x = u
		goto d
	}
	aD5 = m.G1
	aD6 = *(*int32)(unsafe.Add(a, uint32(aD5)+uint32(_consts[65])))
	ik = Fn383(m, aD6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ik
	if ik == 0 {
		eB = 0
		c = eB
		j = 85
		d = rj
		e = eB
		f = eB
		g = eB
		h = eB
		i = eB
		k = u
		goto a
	}
	aD7 = m.G1
	N1 = *(*int32)(unsafe.Add(a, uint32(aD7)+uint32(_consts[74])))
	aD8 = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	N2 = *(*int32)(unsafe.Add(a, uint32(aD8)+72))
	if N2 == 0 {
		goto mP
	}
	aD9 = m.T0[N2].(func(*base.Module, int32, int32) int32)(m, ik, N1)
	a = m.M
	ue = aD9
mQ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ue
	if ue != 0 {
		goto mR
	}
	eC = 0
	c = eC
	j = 85
	d = rj
	e = eC
	f = eC
	g = eC
	h = eC
	i = eC
	k = u
	goto a
mP:
	aEa = m.Env.PyObject_GetAttr(m, ik, N1)
	a = m.M
	ue = aEa
	goto mQ
mR:
	uf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	N3 = *(*int32)(unsafe.Add(a, uint32(uf)))
	if 1073741823 < N3 {
		goto aL
	}
	N4 = N3 + -1
	*(*int32)(unsafe.Add(a, uint32(uf))) = N4
	if N4 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, uf)
	a = m.M
aL:
	N5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N5
	aEb = m.G1
	aEc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aEd = *(*int32)(unsafe.Add(a, uint32(aEb)+uint32(_consts[75])))
	N6 = Fn393(m, aEc, aEd)
	a = m.M
	if !(N5 <= N6) {
		cA = 0
		c = cA
		j = 85
		d = cA
		e = cA
		f = cA
		g = cA
		h = cA
		i = cA
		k = u
		goto a
	}
	ug = *(*int32)(unsafe.Add(a, uint32(b)+44))
	N7 = *(*int32)(unsafe.Add(a, uint32(ug)))
	if 1073741823 < N7 {
		goto aM
	}
	N8 = N7 + -1
	*(*int32)(unsafe.Add(a, uint32(ug))) = N8
	if N8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ug)
	a = m.M
aM:
	il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = il
	N9 = m.G1
	Oa = *(*int32)(unsafe.Add(a, uint32(N9)+uint32(_consts[47])))
	Ob = *(*int32)(unsafe.Add(a, uint32(N9)+uint32(_consts[1])))
	if N6 == il {
		goto mS
	}
	aEe = m.G1
	aEf = *(*int32)(unsafe.Add(a, uint32(aEe)+uint32(_consts[76])))
	aEg = m.Env.PyDict_SetItem(m, Ob, Oa, aEf)
	a = m.M
	if 0 <= aEg {
		goto mT
	}
	v = 86
	w = il
	x = u
	goto d
p:
	ci = em
	cj = en
	ck = 0
	cl = eo
	cm = ep
	goto k
f:
	em = 0
	en = S
	eo = T
	ep = U
	goto p
aN:
	aEI = m.G1
	aEJ = *(*int32)(unsafe.Add(a, uint32(aEI)+uint32(_consts[49])))
	Oj = Fn383(m, aEJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Oj
	im = 96
	if Oj != 0 {
		goto mU
	}
	rk = 0
	qT = rk
	qU = im
	qV = il
	qW = rk
	qX = rk
	qY = rk
	qZ = u
	goto v
mS:
	Of = 0
	aEt = m.G1
	aEu = *(*int32)(unsafe.Add(a, uint32(aEt)+uint32(_consts[77])))
	aEv = m.Env.PyDict_SetItem(m, Ob, Oa, aEu)
	a = m.M
	if Of <= aEv {
		goto mV
	}
	S = 91
	T = Of
	U = u
	goto f
mT:
	Oc = 0
	uh = m.G1
	aEh = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[1])))
	aEi = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[48])))
	aEj = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[76])))
	aEk = m.Env.PyDict_SetItem(m, aEh, aEi, aEj)
	a = m.M
	if !(Oc <= aEk) {
		S = 87
		T = Oc
		U = u
		goto f
	}
	Od = 0
	ui = m.G1
	aEl = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[1])))
	aEm = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[49])))
	aEn = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[78])))
	aEo = m.Env.PyDict_SetItem(m, aEl, aEm, aEn)
	a = m.M
	if !(Od <= aEo) {
		S = 88
		T = Od
		U = u
		goto f
	}
	Oe = 0
	uj = m.G1
	aEp = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[1])))
	aEq = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[51])))
	aEr = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[79])))
	aEs = m.Env.PyDict_SetItem(m, aEp, aEq, aEr)
	a = m.M
	if Oe <= aEs {
		goto aN
	}
	S = 89
	T = Oe
	U = u
	goto f
mV:
	Og = 0
	uk = m.G1
	aEw = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[1])))
	aEx = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[48])))
	aEy = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[77])))
	aEz = m.Env.PyDict_SetItem(m, aEw, aEx, aEy)
	a = m.M
	if !(Og <= aEz) {
		S = 92
		T = Og
		U = u
		goto f
	}
	Oh = 0
	ul = m.G1
	aEA = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[1])))
	aEB = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[49])))
	aEC = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[80])))
	aED = m.Env.PyDict_SetItem(m, aEA, aEB, aEC)
	a = m.M
	if !(Oh <= aED) {
		S = 93
		T = Oh
		U = u
		goto f
	}
	Oi = 0
	um = m.G1
	aEE = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[1])))
	aEF = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[51])))
	aEG = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[81])))
	aEH = m.Env.PyDict_SetItem(m, aEE, aEF, aEG)
	a = m.M
	if Oi <= aEH {
		goto aN
	}
	S = 94
	T = Oi
	U = u
	goto f
mU:
	aEK = m.G1
	aEL = *(*int32)(unsafe.Add(a, uint32(aEK)+uint32(_consts[47])))
	un = Fn383(m, aEL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = un
	if un == 0 {
		Ok = 0
		ci = Ok
		cj = im
		ck = il
		cl = Ok
		cm = u
		goto k
	}
	rl = 1
	aEM = m.G1
	aEN = *(*int32)(unsafe.Add(a, uint32(aEM)+uint32(_consts[82])))
	Ol = 0
	Om = Fn394(m, un, aEN, rl, Ol)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Om
	if Om == Ol {
		h9 = im
		ia = rl
		goto r
	}
	uo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	On = *(*int32)(unsafe.Add(a, uint32(uo)))
	if 1073741823 < On {
		goto aO
	}
	Oo = On + -1
	*(*int32)(unsafe.Add(a, uint32(uo))) = Oo
	if Oo != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, uo)
	a = m.M
aO:
	up = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = up
	aEO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aEP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Op = Fn395(m, aEO, aEP, up)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Op
	if Op == up {
		h9 = im
		ia = rl
		goto r
	}
	uq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Oq = *(*int32)(unsafe.Add(a, uint32(uq)))
	if 1073741823 < Oq {
		goto aP
	}
	Or = Oq + -1
	*(*int32)(unsafe.Add(a, uint32(uq))) = Or
	if Or != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, uq)
	a = m.M
aP:
	Os = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Os
	ur = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ot = *(*int32)(unsafe.Add(a, uint32(ur)))
	if 1073741823 < Ot {
		goto aQ
	}
	Ou = Ot + -1
	*(*int32)(unsafe.Add(a, uint32(ur))) = Ou
	if Ou != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ur)
	a = m.M
aQ:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	Ov = m.G1
	aEQ = *(*int32)(unsafe.Add(a, uint32(Ov)+uint32(_consts[1])))
	aER = *(*int32)(unsafe.Add(a, uint32(Ov)+uint32(_consts[50])))
	aES = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aET = m.Env.PyDict_SetItem(m, aEQ, aER, aES)
	a = m.M
	if aET < aw {
		c = Os
		j = im
		d = aw
		e = aw
		f = aw
		g = aw
		h = aw
		i = aw
		k = rl
		goto a
	}
	us = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ow = *(*int32)(unsafe.Add(a, uint32(us)))
	if 1073741823 < Ow {
		goto aR
	}
	Ox = Ow + -1
	*(*int32)(unsafe.Add(a, uint32(us))) = Ox
	if Ox != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, us)
	a = m.M
aR:
	rm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rm
	aEU = m.G33
	aEV = *(*int32)(unsafe.Add(a, uint32(aEU)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aEV
	ax = 1
	eD = m.Env.PyTuple_FromArray(m, b+64, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eD
	if eD == rm {
		az0 = rm
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eD
	Oy = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < Oy {
		Oz = eD
		goto mW
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = Oy + 1
	aEW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Oz = aEW
mW:
	OA = Fn396(m, Oz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = OA
	if OA == 0 {
		azZ = rm
		goto aT
	}
	ut = *(*int32)(unsafe.Add(a, uint32(b)+40))
	OB = *(*int32)(unsafe.Add(a, uint32(ut)))
	if 1073741823 < OB {
		goto aU
	}
	OC = OB + -1
	*(*int32)(unsafe.Add(a, uint32(ut))) = OC
	if OC != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ut)
	a = m.M
aU:
	rn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rn
	aEX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	uu = Fn397(m, aEX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = uu
	if uu == rn {
		az0 = rn
		goto aS
	}
	uv = m.G1
	aEY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	OD = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[21])))
	aEZ = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[72])))
	aE0 = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[83])))
	J = Fn398(m, uu, aEY, OD, OD, aEZ, aE0)
	a = m.M
	if J == 0 {
		azZ = rn
		goto aT
	}
	aE1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	uw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aE1 == uw {
		ro = uw
		goto mX
	}
	aE2 = m.G1
	aE3 = m.Env.PyDict_SetItemString(m, J, aE2+106098, uw)
	a = m.M
	if aE3 < 0 {
		goto aV
	}
	aE4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ro = aE4
mX:
	OE = *(*int32)(unsafe.Add(a, uint32(ro)))
	if 1073741823 < OE {
		goto aW
	}
	OF = OE + -1
	*(*int32)(unsafe.Add(a, uint32(ro))) = OF
	if OF != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ro)
	a = m.M
aW:
	OG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = OG
	in = m.G1
	aE5 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[84])))
	aE6 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[72])))
	aE7 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[1])))
	aE8 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[85])))
	ux = Fn391(m, in+656512, OG, aE5, aE6, aE7, aE8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ux
	if ux != 0 {
		goto mY
	}
	eE = 0
	c = eE
	j = 119
	d = eE
	e = eE
	f = eE
	g = eE
	h = eE
	i = J
	k = ax
	goto a
aS:
	h8 = 0
	c = h8
	j = 100
	d = h8
	e = h8
	f = h8
	g = az0
	h = h8
	i = h8
	k = ax
	goto a
aT:
	h7 = 0
	c = h7
	j = 100
	d = h7
	e = h7
	f = h7
	g = azZ
	h = h7
	i = h7
	k = ax
	goto a
aV:
	h6 = 0
	c = h6
	j = 100
	d = h6
	e = h6
	f = h6
	g = h6
	h = h6
	i = J
	k = ax
	goto a
mY:
	aE9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ux)
	a = m.M
	aFa = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aFb = m.G9
	aFc = m.G1
	OH = *(*int32)(unsafe.Add(a, uint32(aFc)+uint32(_consts[86])))
	OI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aFa != aFb {
		goto mZ
	}
	aFd = m.Env.PyDict_SetItem(m, J, OH, OI)
	a = m.M
	OJ = aFd
m0:
	if 0 <= OJ {
		goto m1
	}
	eF = 0
	c = eF
	j = 119
	d = eF
	e = eF
	f = eF
	g = eF
	h = eF
	i = J
	k = ax
	goto a
mZ:
	aFe = m.Env.PyObject_SetItem(m, J, OH, OI)
	a = m.M
	OJ = aFe
	goto m0
m1:
	uy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	OK = *(*int32)(unsafe.Add(a, uint32(uy)))
	if 1073741823 < OK {
		goto aX
	}
	OL = OK + -1
	*(*int32)(unsafe.Add(a, uint32(uy))) = OL
	if OL != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, uy)
	a = m.M
aX:
	OM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = OM
	aFf = m.G1
	aFg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aFh = *(*int32)(unsafe.Add(a, uint32(aFf)+uint32(_consts[21])))
	aFi = *(*int32)(unsafe.Add(a, uint32(b)+44))
	uz = Fn399(m, aFg, aFh, aFi, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uz
	if uz == OM {
		goto aV
	}
	aFj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, uz)
	a = m.M
	ON = m.G1
	aFk = *(*int32)(unsafe.Add(a, uint32(ON)+uint32(_consts[1])))
	aFl = *(*int32)(unsafe.Add(a, uint32(ON)+uint32(_consts[21])))
	aFm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aFn = m.Env.PyDict_SetItem(m, aFk, aFl, aFm)
	a = m.M
	if !(0 <= aFn) {
		eG = 0
		c = eG
		j = 100
		d = eG
		e = eG
		f = eG
		g = eG
		h = eG
		i = J
		k = ax
		goto a
	}
	uA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	OO = *(*int32)(unsafe.Add(a, uint32(uA)))
	if 1073741823 < OO {
		goto aY
	}
	OP = OO + -1
	*(*int32)(unsafe.Add(a, uint32(uA))) = OP
	if OP != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, uA)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	OQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < OQ {
		goto aZ
	}
	OR = OQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = OR
	if OR != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aZ:
	uB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	OS = *(*int32)(unsafe.Add(a, uint32(uB)))
	if 1073741823 < OS {
		goto a0
	}
	OT = OS + -1
	*(*int32)(unsafe.Add(a, uint32(uB))) = OT
	if OT != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, uB)
	a = m.M
a0:
	uC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = uC
	uD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	OU = *(*int32)(unsafe.Add(a, uint32(uD)))
	if 1073741823 < OU {
		goto a1
	}
	OV = OU + -1
	*(*int32)(unsafe.Add(a, uint32(uD))) = OV
	if OV != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, uD)
	a = m.M
a1:
	OW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = OW
	aFo = m.G1
	aFp = *(*int32)(unsafe.Add(a, uint32(aFo)+uint32(_consts[21])))
	uE = Fn383(m, aFp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = uE
	if uE == OW {
		azY = ax
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uE
	eH = 1
	OX = m.Env.PyTuple_FromArray(m, b+64, eH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = OX
	if OX == 0 {
		azY = eH
		goto a2
	}
	uF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	OY = *(*int32)(unsafe.Add(a, uint32(uF)))
	if 1073741823 < OY {
		goto a3
	}
	OZ = OY + -1
	*(*int32)(unsafe.Add(a, uint32(uF))) = OZ
	if OZ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, uF)
	a = m.M
a3:
	rp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = rp
	O0 = *(*int32)(unsafe.Add(a, uint32(rp)))
	if 1073741823 < O0 {
		O1 = rp
		goto m2
	}
	*(*int32)(unsafe.Add(a, uint32(rp))) = O0 + 1
	aFq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	O1 = aFq
m2:
	V = Fn396(m, O1)
	a = m.M
	if V != 0 {
		goto m3
	}
	eI = 0
	c = eI
	j = 123
	d = eI
	e = eI
	f = eI
	g = uC
	h = eI
	i = eI
	k = eH
	goto a
a2:
	h5 = 0
	c = h5
	j = 123
	d = h5
	e = h5
	f = h5
	g = uC
	h = h5
	i = h5
	k = azY
	goto a
m3:
	uG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	O2 = *(*int32)(unsafe.Add(a, uint32(uG)))
	if 1073741823 < O2 {
		goto a4
	}
	O3 = O2 + -1
	*(*int32)(unsafe.Add(a, uint32(uG))) = O3
	if O3 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, uG)
	a = m.M
a4:
	uH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = uH
	uI = Fn397(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = uI
	if uI == 0 {
		io = 0
		c = io
		j = 123
		d = io
		e = io
		f = io
		g = uH
		h = io
		i = V
		k = eH
		goto a
	}
	uJ = m.G1
	O4 = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[22])))
	aFr = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[72])))
	aFs = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[87])))
	uK = Fn398(m, uI, V, O4, O4, aFr, aFs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uK
	if uK != 0 {
		goto m4
	}
	rq = 0
	Lo = rq
	Lp = rq
	Lq = rq
	Lr = rq
	Ls = uH
a5:
	c = Lo
	j = 123
	d = Lp
	e = Lq
	f = Lr
	g = Ls
	h = 0
	i = V
	k = eH
	goto a
m4:
	uL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if V == uL {
		rr = uL
		goto m5
	}
	aFt = m.G1
	aFu = m.Env.PyDict_SetItemString(m, uK, aFt+106098, uL)
	a = m.M
	if aFu < 0 {
		goto a6
	}
	aFv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rr = aFv
m5:
	O5 = *(*int32)(unsafe.Add(a, uint32(rr)))
	if 1073741823 < O5 {
		goto a7
	}
	O6 = O5 + -1
	*(*int32)(unsafe.Add(a, uint32(rr))) = O6
	if O6 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, rr)
	a = m.M
a7:
	O7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O7
	aFw = m.G1
	aFx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aFy = *(*int32)(unsafe.Add(a, uint32(aFw)+uint32(_consts[22])))
	aFz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uM = Fn399(m, aFx, aFy, V, aFz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = uM
	if uM == O7 {
		goto a6
	}
	aFA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, uM)
	a = m.M
	O8 = m.G1
	aFB = *(*int32)(unsafe.Add(a, uint32(O8)+uint32(_consts[1])))
	aFC = *(*int32)(unsafe.Add(a, uint32(O8)+uint32(_consts[22])))
	aFD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aFE = m.Env.PyDict_SetItem(m, aFB, aFC, aFD)
	a = m.M
	if 0 <= aFE {
		goto m6
	}
	ip = 0
	Lo = ip
	Lp = ip
	Lq = ip
	Lr = ip
	Ls = ip
	goto a5
a6:
	qS = 0
	Lo = qS
	Lp = qS
	Lq = qS
	Lr = qS
	Ls = qS
	goto a5
m6:
	uN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	O9 = *(*int32)(unsafe.Add(a, uint32(uN)))
	if 1073741823 < O9 {
		goto a8
	}
	Pa = O9 + -1
	*(*int32)(unsafe.Add(a, uint32(uN))) = Pa
	if Pa != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, uN)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	uO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Pb = *(*int32)(unsafe.Add(a, uint32(uO)))
	if 1073741823 < Pb {
		goto a9
	}
	Pc = Pb + -1
	*(*int32)(unsafe.Add(a, uint32(uO))) = Pc
	if Pc != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, uO)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	uP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Pd = *(*int32)(unsafe.Add(a, uint32(uP)))
	if 1073741823 < Pd {
		goto ba
	}
	Pe = Pd + -1
	*(*int32)(unsafe.Add(a, uint32(uP))) = Pe
	if Pe != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, uP)
	a = m.M
ba:
	rs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = rs
	Pf = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < Pf {
		goto bb
	}
	Pg = Pf + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = Pg
	if Pg != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bb:
	aFF = m.G1
	aFG = *(*int32)(unsafe.Add(a, uint32(aFF)+uint32(_consts[21])))
	eJ = Fn383(m, aFG)
	a = m.M
	if eJ == 0 {
		azX = eH
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eJ
	cB = 1
	Ph = m.Env.PyTuple_FromArray(m, b+64, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ph
	if Ph == 0 {
		azW = eJ
		goto bd
	}
	Pi = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < Pi {
		goto be
	}
	Pj = Pi + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = Pj
	if Pj != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
be:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Pk = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < Pk {
		goto m7
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = Pk + 1
m7:
	Pl = Fn396(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Pl
	if Pl == 0 {
		azW = cC
		goto bd
	}
	Pm = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < Pm {
		goto bf
	}
	Pn = Pm + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = Pn
	if Pn != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
bf:
	aFH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Z = Fn397(m, aFH)
	a = m.M
	if Z == 0 {
		azX = cB
		goto bc
	}
	uQ = m.G1
	aFI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Po = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[23])))
	aFJ = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[72])))
	aFK = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[88])))
	uR = Fn398(m, Z, aFI, Po, Po, aFJ, aFK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = uR
	if uR != 0 {
		goto m8
	}
	rt = 0
	Lj = rt
	Lk = rt
	Ll = rt
	Lm = rt
	Ln = rs
bg:
	c = Lj
	j = 135
	d = Lk
	e = Ll
	f = Lm
	g = Ln
	h = 0
	i = Z
	k = cB
	goto a
bc:
	h4 = 0
	c = h4
	j = 135
	d = h4
	e = h4
	f = h4
	g = rs
	h = h4
	i = h4
	k = azX
	goto a
bd:
	qR = 0
	c = qR
	j = 135
	d = qR
	e = qR
	f = qR
	g = rs
	h = qR
	i = azW
	k = cB
	goto a
m8:
	aFL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aFL == uS {
		ru = uS
		goto m9
	}
	aFM = m.G1
	aFN = m.Env.PyDict_SetItemString(m, uR, aFM+106098, uS)
	a = m.M
	if aFN < 0 {
		goto bh
	}
	aFO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ru = aFO
m9:
	Pp = *(*int32)(unsafe.Add(a, uint32(ru)))
	if 1073741823 < Pp {
		goto bi
	}
	Pq = Pp + -1
	*(*int32)(unsafe.Add(a, uint32(ru))) = Pq
	if Pq != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ru)
	a = m.M
bi:
	Pr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Pr
	iq = m.G1
	aFP = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[89])))
	aFQ = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[72])))
	aFR = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[1])))
	aFS = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[90])))
	uT = Fn391(m, iq+656528, Pr, aFP, aFQ, aFR, aFS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = uT
	if uT != 0 {
		goto na
	}
	eK = 0
	c = eK
	j = 158
	d = eK
	e = eK
	f = eK
	g = eK
	h = eK
	i = Z
	k = cB
	goto a
bh:
	qQ = 0
	Lj = qQ
	Lk = qQ
	Ll = qQ
	Lm = qQ
	Ln = qQ
	goto bg
na:
	aFT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, uT)
	a = m.M
	uU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aFU = *(*int32)(unsafe.Add(a, uint32(uU)+4))
	aFV = m.G9
	aFW = m.G1
	Ps = *(*int32)(unsafe.Add(a, uint32(aFW)+uint32(_consts[86])))
	Pt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aFU != aFV {
		goto nb
	}
	aFX = m.Env.PyDict_SetItem(m, uU, Ps, Pt)
	a = m.M
	Pu = aFX
nc:
	if 0 <= Pu {
		goto nd
	}
	eL = 0
	c = eL
	j = 158
	d = eL
	e = eL
	f = eL
	g = eL
	h = eL
	i = Z
	k = cB
	goto a
nb:
	aFY = m.Env.PyObject_SetItem(m, uU, Ps, Pt)
	a = m.M
	Pu = aFY
	goto nc
nd:
	uV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Pv = *(*int32)(unsafe.Add(a, uint32(uV)))
	if 1073741823 < Pv {
		goto bj
	}
	Pw = Pv + -1
	*(*int32)(unsafe.Add(a, uint32(uV))) = Pw
	if Pw != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, uV)
	a = m.M
bj:
	Px = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Px
	aFZ = m.G1
	aF0 = *(*int32)(unsafe.Add(a, uint32(aFZ)+uint32(_consts[23])))
	aF1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aF2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	uW = Fn399(m, Z, aF0, aF1, aF2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = uW
	if uW == Px {
		goto bh
	}
	aF3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, uW)
	a = m.M
	Py = m.G1
	aF4 = *(*int32)(unsafe.Add(a, uint32(Py)+uint32(_consts[1])))
	aF5 = *(*int32)(unsafe.Add(a, uint32(Py)+uint32(_consts[23])))
	aF6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aF7 = m.Env.PyDict_SetItem(m, aF4, aF5, aF6)
	a = m.M
	if !(0 <= aF7) {
		ir = 0
		Lj = ir
		Lk = ir
		Ll = ir
		Lm = ir
		Ln = ir
		goto bg
	}
	uX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Pz = *(*int32)(unsafe.Add(a, uint32(uX)))
	if 1073741823 < Pz {
		goto bk
	}
	PA = Pz + -1
	*(*int32)(unsafe.Add(a, uint32(uX))) = PA
	if PA != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, uX)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	uY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	PB = *(*int32)(unsafe.Add(a, uint32(uY)))
	if 1073741823 < PB {
		goto bl
	}
	PC = PB + -1
	*(*int32)(unsafe.Add(a, uint32(uY))) = PC
	if PC != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, uY)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	PD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < PD {
		goto bm
	}
	PE = PD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = PE
	if PE != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bm:
	uZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	PF = *(*int32)(unsafe.Add(a, uint32(uZ)))
	if 1073741823 < PF {
		goto bn
	}
	PG = PF + -1
	*(*int32)(unsafe.Add(a, uint32(uZ))) = PG
	if PG != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, uZ)
	a = m.M
bn:
	rv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rv
	aF8 = m.G1
	aF9 = *(*int32)(unsafe.Add(a, uint32(aF8)+uint32(_consts[23])))
	u0 = Fn383(m, aF9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u0
	cD = 164
	if u0 == rv {
		azV = cB
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u0
	z = 1
	F = m.Env.PyTuple_FromArray(m, b+64, z)
	a = m.M
	if F == 0 {
		azV = z
		goto bo
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	PH = *(*int32)(unsafe.Add(a, uint32(u1)))
	if 1073741823 < PH {
		goto bp
	}
	PI = PH + -1
	*(*int32)(unsafe.Add(a, uint32(u1))) = PI
	if PI != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, u1)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	PJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < PJ {
		PK = F
		goto ne
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = PJ + 1
	aGa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	PK = aGa
ne:
	PL = Fn396(m, PK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = PL
	if PL != 0 {
		goto nf
	}
	is = 0
	c = is
	j = cD
	d = is
	e = is
	f = is
	g = rv
	h = is
	i = F
	k = z
	goto a
bo:
	s8 = 0
	qT = s8
	qU = cD
	qV = s8
	qW = s8
	qX = s8
	qY = rv
	qZ = azV
	goto v
nf:
	u2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	PM = *(*int32)(unsafe.Add(a, uint32(u2)))
	if 1073741823 < PM {
		goto bq
	}
	PN = PM + -1
	*(*int32)(unsafe.Add(a, uint32(u2))) = PN
	if PN != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, u2)
	a = m.M
bq:
	rw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rw
	aGb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	u3 = Fn397(m, aGb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u3
	if u3 == rw {
		s4 = cD
		s5 = rw
		s6 = F
		s7 = z
		goto z
	}
	u4 = m.G1
	aGc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	PO = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[33])))
	aGd = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[72])))
	aGe = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[91])))
	u5 = Fn398(m, u3, aGc, PO, PO, aGd, aGe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u5
	if u5 == 0 {
		qK = cD
		qL = rw
		qM = F
		qN = z
		goto w
	}
	aGf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aGf == F {
		goto ng
	}
	aGg = m.G1
	aGh = m.Env.PyDict_SetItemString(m, u5, aGg+106098, F)
	a = m.M
	if aGh < 0 {
		s1 = cD
		s2 = F
		s3 = z
		goto A
	}
ng:
	PP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < PP {
		goto br
	}
	PQ = PP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = PQ
	if PQ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
br:
	it = m.G1
	aGi = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[92])))
	aGj = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[72])))
	aGk = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[1])))
	aGl = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[93])))
	ay = Fn391(m, it+656544, 0, aGi, aGj, aGk, aGl)
	a = m.M
	if ay != 0 {
		goto nh
	}
	cE = 0
	c = cE
	j = 171
	d = cE
	e = cE
	f = cE
	g = cE
	h = cE
	i = cE
	k = z
	goto a
z:
	qP = 0
	c = qP
	j = s4
	d = qP
	e = qP
	f = qP
	g = qP
	h = s5
	i = s6
	k = s7
	goto a
w:
	qO = 0
	c = qO
	j = qK
	d = qO
	e = qO
	f = qO
	g = qO
	h = qL
	i = qM
	k = qN
	goto a
A:
	h3 = 0
	c = h3
	j = s1
	d = h3
	e = h3
	f = h3
	g = h3
	h = h3
	i = s2
	k = s3
	goto a
nh:
	aGm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	u6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aGn = *(*int32)(unsafe.Add(a, uint32(u6)+4))
	aGo = m.G9
	aGp = m.G1
	PR = *(*int32)(unsafe.Add(a, uint32(aGp)+uint32(_consts[86])))
	if aGn != aGo {
		goto ni
	}
	aGq = m.Env.PyDict_SetItem(m, u6, PR, ay)
	a = m.M
	PS = aGq
nj:
	if 0 <= PS {
		goto nk
	}
	eM = 0
	c = eM
	j = 171
	d = eM
	e = eM
	f = eM
	g = eM
	h = eM
	i = ay
	k = z
	goto a
ni:
	aGr = m.Env.PyObject_SetItem(m, u6, PR, ay)
	a = m.M
	PS = aGr
	goto nj
nk:
	PT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < PT {
		goto bs
	}
	PU = PT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = PU
	if PU != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bs:
	aGs = m.G1
	aGt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aGu = *(*int32)(unsafe.Add(a, uint32(aGs)+uint32(_consts[33])))
	aGv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aGw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cF = Fn399(m, aGt, aGu, aGv, aGw)
	a = m.M
	if cF == 0 {
		sZ = cD
		s0 = z
		goto B
	}
	aGx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cF)
	a = m.M
	PV = m.G1
	aGy = *(*int32)(unsafe.Add(a, uint32(PV)+uint32(_consts[1])))
	aGz = *(*int32)(unsafe.Add(a, uint32(PV)+uint32(_consts[33])))
	aGA = m.Env.PyDict_SetItem(m, aGy, aGz, cF)
	a = m.M
	if 0 <= aGA {
		goto nl
	}
	eN = 0
	c = eN
	j = cD
	d = eN
	e = eN
	f = eN
	g = eN
	h = eN
	i = cF
	k = z
	goto a
B:
	v = sZ
	w = 0
	x = s0
	goto d
nl:
	PW = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < PW {
		goto bt
	}
	PX = PW + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = PX
	if PX != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
bt:
	u7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	PY = *(*int32)(unsafe.Add(a, uint32(u7)))
	if 1073741823 < PY {
		goto bu
	}
	PZ = PY + -1
	*(*int32)(unsafe.Add(a, uint32(u7))) = PZ
	if PZ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, u7)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	P0 = *(*int32)(unsafe.Add(a, uint32(u8)))
	if 1073741823 < P0 {
		goto bv
	}
	P1 = P0 + -1
	*(*int32)(unsafe.Add(a, uint32(u8))) = P1
	if P1 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, u8)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	P2 = *(*int32)(unsafe.Add(a, uint32(u9)))
	if 1073741823 < P2 {
		goto bw
	}
	P3 = P2 + -1
	*(*int32)(unsafe.Add(a, uint32(u9))) = P3
	if P3 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, u9)
	a = m.M
bw:
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iu
	aGB = m.G1
	aGC = *(*int32)(unsafe.Add(a, uint32(aGB)+uint32(_consts[21])))
	va = Fn383(m, aGC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = va
	if va == iu {
		Li = iu
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = va
	aGD = m.G34
	aGE = *(*int32)(unsafe.Add(a, uint32(aGD)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aGE
	P4 = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P4
	if P4 == 0 {
		Li = iu
		goto Z
	}
	vb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	P5 = *(*int32)(unsafe.Add(a, uint32(vb)))
	if 1073741823 < P5 {
		goto bx
	}
	P6 = P5 + -1
	*(*int32)(unsafe.Add(a, uint32(vb))) = P6
	if P6 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, vb)
	a = m.M
bx:
	rx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rx
	P7 = *(*int32)(unsafe.Add(a, uint32(rx)))
	if 1073741823 < P7 {
		P8 = rx
		goto nm
	}
	*(*int32)(unsafe.Add(a, uint32(rx))) = P7 + 1
	aGF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	P8 = aGF
nm:
	P9 = Fn396(m, P8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P9
	if P9 == 0 {
		azU = iu
		goto by
	}
	vc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Qa = *(*int32)(unsafe.Add(a, uint32(vc)))
	if 1073741823 < Qa {
		goto bz
	}
	Qb = Qa + -1
	*(*int32)(unsafe.Add(a, uint32(vc))) = Qb
	if Qb != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, vc)
	a = m.M
bz:
	ry = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ry
	aGG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	vd = Fn397(m, aGG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vd
	if vd == ry {
		Li = ry
		goto Z
	}
	ve = m.G1
	aGH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Qc = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[24])))
	aGI = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[72])))
	aGJ = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[94])))
	K = Fn398(m, vd, aGH, Qc, Qc, aGI, aGJ)
	a = m.M
	if K == 0 {
		azU = ry
		goto by
	}
	aGK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	vf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aGK == vf {
		rz = vf
		goto nn
	}
	aGL = m.G1
	aGM = m.Env.PyDict_SetItemString(m, K, aGL+106098, vf)
	a = m.M
	if aGM < 0 {
		goto bA
	}
	aGN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rz = aGN
nn:
	Qd = *(*int32)(unsafe.Add(a, uint32(rz)))
	if 1073741823 < Qd {
		goto bB
	}
	Qe = Qd + -1
	*(*int32)(unsafe.Add(a, uint32(rz))) = Qe
	if Qe != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, rz)
	a = m.M
bB:
	Qf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Qf
	iv = m.G1
	aGO = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[95])))
	aGP = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[72])))
	aGQ = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[1])))
	aGR = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[96])))
	vg = Fn391(m, iv+656560, Qf, aGO, aGP, aGQ, aGR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vg
	if vg != 0 {
		goto no
	}
	eO = 0
	c = eO
	j = 187
	d = eO
	e = eO
	f = eO
	g = eO
	h = eO
	i = K
	k = z
	goto a
Z:
	h2 = 0
	c = h2
	j = 174
	d = h2
	e = h2
	f = h2
	g = h2
	h = Li
	i = h2
	k = z
	goto a
by:
	h1 = 0
	c = h1
	j = 174
	d = h1
	e = h1
	f = h1
	g = h1
	h = azU
	i = h1
	k = z
	goto a
bA:
	h0 = 0
	c = h0
	j = 174
	d = h0
	e = h0
	f = h0
	g = h0
	h = h0
	i = K
	k = z
	goto a
no:
	aGS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, vg)
	a = m.M
	aGT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aGU = m.G9
	aGV = m.G1
	Qg = *(*int32)(unsafe.Add(a, uint32(aGV)+uint32(_consts[86])))
	Qh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aGT != aGU {
		goto np
	}
	aGW = m.Env.PyDict_SetItem(m, K, Qg, Qh)
	a = m.M
	Qi = aGW
nq:
	if 0 <= Qi {
		goto nr
	}
	eP = 0
	c = eP
	j = 187
	d = eP
	e = eP
	f = eP
	g = eP
	h = eP
	i = K
	k = z
	goto a
np:
	aGX = m.Env.PyObject_SetItem(m, K, Qg, Qh)
	a = m.M
	Qi = aGX
	goto nq
nr:
	vh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Qj = *(*int32)(unsafe.Add(a, uint32(vh)))
	if 1073741823 < Qj {
		goto bC
	}
	Qk = Qj + -1
	*(*int32)(unsafe.Add(a, uint32(vh))) = Qk
	if Qk != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, vh)
	a = m.M
bC:
	Ql = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ql
	aGY = m.G1
	aGZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aG0 = *(*int32)(unsafe.Add(a, uint32(aGY)+uint32(_consts[24])))
	aG1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	vi = Fn399(m, aGZ, aG0, aG1, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vi
	if vi == Ql {
		goto bA
	}
	aG2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, vi)
	a = m.M
	Qm = m.G1
	aG3 = *(*int32)(unsafe.Add(a, uint32(Qm)+uint32(_consts[1])))
	aG4 = *(*int32)(unsafe.Add(a, uint32(Qm)+uint32(_consts[24])))
	aG5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aG6 = m.Env.PyDict_SetItem(m, aG3, aG4, aG5)
	a = m.M
	if !(0 <= aG6) {
		eQ = 0
		c = eQ
		j = 174
		d = eQ
		e = eQ
		f = eQ
		g = eQ
		h = eQ
		i = K
		k = z
		goto a
	}
	vj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Qn = *(*int32)(unsafe.Add(a, uint32(vj)))
	if 1073741823 < Qn {
		goto bD
	}
	Qo = Qn + -1
	*(*int32)(unsafe.Add(a, uint32(vj))) = Qo
	if Qo != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, vj)
	a = m.M
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Qp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Qp {
		goto bE
	}
	Qq = Qp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = Qq
	if Qq != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bE:
	vk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Qr = *(*int32)(unsafe.Add(a, uint32(vk)))
	if 1073741823 < Qr {
		goto bF
	}
	Qs = Qr + -1
	*(*int32)(unsafe.Add(a, uint32(vk))) = Qs
	if Qs != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, vk)
	a = m.M
bF:
	vl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vl
	vm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Qt = *(*int32)(unsafe.Add(a, uint32(vm)))
	if 1073741823 < Qt {
		goto bG
	}
	Qu = Qt + -1
	*(*int32)(unsafe.Add(a, uint32(vm))) = Qu
	if Qu != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, vm)
	a = m.M
bG:
	Qv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Qv
	aG7 = m.G1
	aG8 = *(*int32)(unsafe.Add(a, uint32(aG7)+uint32(_consts[23])))
	vn = Fn383(m, aG8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = vn
	if vn == Qv {
		azT = z
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = vn
	C = 1
	Qw = m.Env.PyTuple_FromArray(m, b+64, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Qw
	if Qw == 0 {
		azT = C
		goto bH
	}
	vo = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Qx = *(*int32)(unsafe.Add(a, uint32(vo)))
	if 1073741823 < Qx {
		goto bI
	}
	Qy = Qx + -1
	*(*int32)(unsafe.Add(a, uint32(vo))) = Qy
	if Qy != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, vo)
	a = m.M
bI:
	rA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = rA
	Qz = *(*int32)(unsafe.Add(a, uint32(rA)))
	if 1073741823 < Qz {
		QA = rA
		goto ns
	}
	*(*int32)(unsafe.Add(a, uint32(rA))) = Qz + 1
	aG9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	QA = aG9
ns:
	G = Fn396(m, QA)
	a = m.M
	if G != 0 {
		goto nt
	}
	eR = 0
	c = eR
	j = 190
	d = eR
	e = eR
	f = eR
	g = eR
	h = vl
	i = eR
	k = C
	goto a
bH:
	hZ = 0
	c = hZ
	j = 190
	d = hZ
	e = hZ
	f = hZ
	g = hZ
	h = vl
	i = hZ
	k = azT
	goto a
nt:
	vp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	QB = *(*int32)(unsafe.Add(a, uint32(vp)))
	if 1073741823 < QB {
		goto bJ
	}
	QC = QB + -1
	*(*int32)(unsafe.Add(a, uint32(vp))) = QC
	if QC != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, vp)
	a = m.M
bJ:
	vq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = vq
	vr = Fn397(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = vr
	if vr == 0 {
		iw = 0
		c = iw
		j = 190
		d = iw
		e = iw
		f = iw
		g = iw
		h = vq
		i = G
		k = C
		goto a
	}
	vs = m.G1
	QD = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[31])))
	aHa = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[72])))
	aHb = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[97])))
	vt = Fn398(m, vr, G, QD, QD, aHa, aHb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vt
	if vt == 0 {
		ix = 0
		c = ix
		j = 190
		d = ix
		e = ix
		f = ix
		g = ix
		h = vq
		i = G
		k = C
		goto a
	}
	vu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if G == vu {
		rB = vu
		goto nu
	}
	aHc = m.G1
	aHd = m.Env.PyDict_SetItemString(m, vt, aHc+106098, vu)
	a = m.M
	if aHd < 0 {
		goto bK
	}
	aHe = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rB = aHe
nu:
	QE = *(*int32)(unsafe.Add(a, uint32(rB)))
	if 1073741823 < QE {
		goto bL
	}
	QF = QE + -1
	*(*int32)(unsafe.Add(a, uint32(rB))) = QF
	if QF != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, rB)
	a = m.M
bL:
	QG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = QG
	iy = m.G1
	aHf = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[98])))
	aHg = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[72])))
	aHh = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[1])))
	aHi = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[99])))
	vv = Fn391(m, iy+656576, QG, aHf, aHg, aHh, aHi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vv
	if vv != 0 {
		goto nv
	}
	eS = 0
	c = eS
	j = 198
	d = eS
	e = eS
	f = eS
	g = eS
	h = eS
	i = G
	k = C
	goto a
bK:
	hY = 0
	c = hY
	j = 190
	d = hY
	e = hY
	f = hY
	g = hY
	h = hY
	i = G
	k = C
	goto a
nv:
	aHj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, vv)
	a = m.M
	vw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aHk = *(*int32)(unsafe.Add(a, uint32(vw)+4))
	aHl = m.G9
	aHm = m.G1
	QH = *(*int32)(unsafe.Add(a, uint32(aHm)+uint32(_consts[86])))
	QI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aHk != aHl {
		goto nw
	}
	aHn = m.Env.PyDict_SetItem(m, vw, QH, QI)
	a = m.M
	QJ = aHn
nx:
	if 0 <= QJ {
		goto ny
	}
	eT = 0
	c = eT
	j = 198
	d = eT
	e = eT
	f = eT
	g = eT
	h = eT
	i = G
	k = C
	goto a
nw:
	aHo = m.Env.PyObject_SetItem(m, vw, QH, QI)
	a = m.M
	QJ = aHo
	goto nx
ny:
	vx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	QK = *(*int32)(unsafe.Add(a, uint32(vx)))
	if 1073741823 < QK {
		goto bM
	}
	QL = QK + -1
	*(*int32)(unsafe.Add(a, uint32(vx))) = QL
	if QL != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, vx)
	a = m.M
bM:
	QM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = QM
	aHp = m.G1
	aHq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aHr = *(*int32)(unsafe.Add(a, uint32(aHp)+uint32(_consts[31])))
	aHs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vy = Fn399(m, aHq, aHr, G, aHs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vy
	if vy == QM {
		goto bK
	}
	aHt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, vy)
	a = m.M
	QN = m.G1
	aHu = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[1])))
	aHv = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[31])))
	aHw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aHx = m.Env.PyDict_SetItem(m, aHu, aHv, aHw)
	a = m.M
	if !(0 <= aHx) {
		eU = 0
		c = eU
		j = 190
		d = eU
		e = eU
		f = eU
		g = eU
		h = eU
		i = G
		k = C
		goto a
	}
	vz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	QO = *(*int32)(unsafe.Add(a, uint32(vz)))
	if 1073741823 < QO {
		goto bN
	}
	QP = QO + -1
	*(*int32)(unsafe.Add(a, uint32(vz))) = QP
	if QP != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, vz)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	vA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	QQ = *(*int32)(unsafe.Add(a, uint32(vA)))
	if 1073741823 < QQ {
		goto bO
	}
	QR = QQ + -1
	*(*int32)(unsafe.Add(a, uint32(vA))) = QR
	if QR != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, vA)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	vB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	QS = *(*int32)(unsafe.Add(a, uint32(vB)))
	if 1073741823 < QS {
		goto bP
	}
	QT = QS + -1
	*(*int32)(unsafe.Add(a, uint32(vB))) = QT
	if QT != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, vB)
	a = m.M
bP:
	rC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = rC
	QU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < QU {
		goto bQ
	}
	QV = QU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = QV
	if QV != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bQ:
	aHy = m.G1
	aHz = *(*int32)(unsafe.Add(a, uint32(aHy)+uint32(_consts[23])))
	eV = Fn383(m, aHz)
	a = m.M
	if eV == 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eV
	aHA = m.G34
	aHB = *(*int32)(unsafe.Add(a, uint32(aHA)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aHB
	QW = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = QW
	if QW == 0 {
		azS = eV
		goto bS
	}
	QX = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < QX {
		goto bT
	}
	QY = QX + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = QY
	if QY != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
bT:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	QZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < QZ {
		goto nz
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = QZ + 1
nz:
	Q0 = Fn396(m, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q0
	if Q0 == 0 {
		azS = cG
		goto bS
	}
	Q1 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < Q1 {
		goto bU
	}
	Q2 = Q1 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = Q2
	if Q2 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
bU:
	aHC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aa = Fn397(m, aHC)
	a = m.M
	if aa == 0 {
		goto bR
	}
	vC = m.G1
	aHD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Q3 = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[34])))
	aHE = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[72])))
	aHF = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[100])))
	vD = Fn398(m, aa, aHD, Q3, Q3, aHE, aHF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vD
	if vD != 0 {
		goto nA
	}
	iz = 0
	Lc = iz
	Ld = iz
	Le = iz
	Lf = iz
	Lg = iz
	Lh = rC
bV:
	c = Lc
	j = 201
	d = Ld
	e = Le
	f = Lf
	g = Lg
	h = Lh
	i = aa
	k = C
	goto a
bR:
	hX = 0
	c = hX
	j = 201
	d = hX
	e = hX
	f = hX
	g = hX
	h = rC
	i = hX
	k = C
	goto a
bS:
	qJ = 0
	c = qJ
	j = 201
	d = qJ
	e = qJ
	f = qJ
	g = qJ
	h = rC
	i = azS
	k = C
	goto a
nA:
	aHG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aHG == vE {
		rD = vE
		goto nB
	}
	aHH = m.G1
	aHI = m.Env.PyDict_SetItemString(m, vD, aHH+106098, vE)
	a = m.M
	if aHI < 0 {
		goto bW
	}
	aHJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rD = aHJ
nB:
	Q4 = *(*int32)(unsafe.Add(a, uint32(rD)))
	if 1073741823 < Q4 {
		goto bX
	}
	Q5 = Q4 + -1
	*(*int32)(unsafe.Add(a, uint32(rD))) = Q5
	if Q5 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, rD)
	a = m.M
bX:
	Q6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q6
	iA = m.G1
	aHK = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[101])))
	aHL = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[72])))
	aHM = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[1])))
	aHN = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[102])))
	vF = Fn391(m, iA+656592, Q6, aHK, aHL, aHM, aHN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = vF
	if vF != 0 {
		goto nC
	}
	eW = 0
	c = eW
	j = 209
	d = eW
	e = eW
	f = eW
	g = eW
	h = eW
	i = aa
	k = C
	goto a
bW:
	hW = 0
	Lc = hW
	Ld = hW
	Le = hW
	Lf = hW
	Lg = hW
	Lh = hW
	goto bV
nC:
	aHO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, vF)
	a = m.M
	vG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aHP = *(*int32)(unsafe.Add(a, uint32(vG)+4))
	aHQ = m.G9
	aHR = m.G1
	Q7 = *(*int32)(unsafe.Add(a, uint32(aHR)+uint32(_consts[86])))
	Q8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aHP != aHQ {
		goto nD
	}
	aHS = m.Env.PyDict_SetItem(m, vG, Q7, Q8)
	a = m.M
	Q9 = aHS
nE:
	if 0 <= Q9 {
		goto nF
	}
	eX = 0
	c = eX
	j = 209
	d = eX
	e = eX
	f = eX
	g = eX
	h = eX
	i = aa
	k = C
	goto a
nD:
	aHT = m.Env.PyObject_SetItem(m, vG, Q7, Q8)
	a = m.M
	Q9 = aHT
	goto nE
nF:
	vH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Ra = *(*int32)(unsafe.Add(a, uint32(vH)))
	if 1073741823 < Ra {
		goto bY
	}
	Rb = Ra + -1
	*(*int32)(unsafe.Add(a, uint32(vH))) = Rb
	if Rb != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, vH)
	a = m.M
bY:
	Rc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Rc
	aHU = m.G1
	aHV = *(*int32)(unsafe.Add(a, uint32(aHU)+uint32(_consts[34])))
	aHW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aHX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	vI = Fn399(m, aa, aHV, aHW, aHX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = vI
	if vI == Rc {
		goto bW
	}
	aHY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, vI)
	a = m.M
	Rd = m.G1
	aHZ = *(*int32)(unsafe.Add(a, uint32(Rd)+uint32(_consts[1])))
	aH0 = *(*int32)(unsafe.Add(a, uint32(Rd)+uint32(_consts[34])))
	aH1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aH2 = m.Env.PyDict_SetItem(m, aHZ, aH0, aH1)
	a = m.M
	if !(0 <= aH2) {
		eY = 0
		Lc = eY
		Ld = eY
		Le = eY
		Lf = eY
		Lg = eY
		Lh = eY
		goto bV
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Re = *(*int32)(unsafe.Add(a, uint32(vJ)))
	if 1073741823 < Re {
		goto bZ
	}
	Rf = Re + -1
	*(*int32)(unsafe.Add(a, uint32(vJ))) = Rf
	if Rf != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, vJ)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	vK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Rg = *(*int32)(unsafe.Add(a, uint32(vK)))
	if 1073741823 < Rg {
		goto b0
	}
	Rh = Rg + -1
	*(*int32)(unsafe.Add(a, uint32(vK))) = Rh
	if Rh != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, vK)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Ri = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < Ri {
		goto b1
	}
	Rj = Ri + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = Rj
	if Rj != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
b1:
	vL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Rk = *(*int32)(unsafe.Add(a, uint32(vL)))
	if 1073741823 < Rk {
		goto b2
	}
	Rl = Rk + -1
	*(*int32)(unsafe.Add(a, uint32(vL))) = Rl
	if Rl != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, vL)
	a = m.M
b2:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iB
	aH3 = m.G1
	aH4 = *(*int32)(unsafe.Add(a, uint32(aH3)+uint32(_consts[21])))
	vM = Fn383(m, aH4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vM
	az = 212
	if vM == iB {
		ar = az
		as = iB
		at = C
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = vM
	ab = 1
	H = m.Env.PyTuple_FromArray(m, b+64, ab)
	a = m.M
	if H == 0 {
		ar = az
		as = iB
		at = ab
		goto g
	}
	vN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Rm = *(*int32)(unsafe.Add(a, uint32(vN)))
	if 1073741823 < Rm {
		goto b3
	}
	Rn = Rm + -1
	*(*int32)(unsafe.Add(a, uint32(vN))) = Rn
	if Rn != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, vN)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	Ro = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Ro {
		Rp = H
		goto nG
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Ro + 1
	aH5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Rp = aH5
nG:
	Rq = Fn396(m, Rp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Rq
	if Rq == 0 {
		qK = az
		qL = iB
		qM = H
		qN = ab
		goto w
	}
	vO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Rr = *(*int32)(unsafe.Add(a, uint32(vO)))
	if 1073741823 < Rr {
		goto b4
	}
	Rs = Rr + -1
	*(*int32)(unsafe.Add(a, uint32(vO))) = Rs
	if Rs != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, vO)
	a = m.M
b4:
	rE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rE
	aH6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	vP = Fn397(m, aH6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vP
	if vP == rE {
		s4 = az
		s5 = rE
		s6 = H
		s7 = ab
		goto z
	}
	vQ = m.G1
	aH7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Rt = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[25])))
	aH8 = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[72])))
	aH9 = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[103])))
	vR = Fn398(m, vP, aH7, Rt, Rt, aH8, aH9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = vR
	if vR == 0 {
		qK = az
		qL = rE
		qM = H
		qN = ab
		goto w
	}
	aIa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aIa == H {
		goto nH
	}
	aIb = m.G1
	aIc = m.Env.PyDict_SetItemString(m, vR, aIb+106098, H)
	a = m.M
	if aIc < 0 {
		s1 = az
		s2 = H
		s3 = ab
		goto A
	}
nH:
	Ru = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Ru {
		goto b5
	}
	Rv = Ru + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = Rv
	if Rv != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
b5:
	aId = m.G1
	aIe = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aIf = *(*int32)(unsafe.Add(a, uint32(aId)+uint32(_consts[25])))
	aIg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aIh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cH = Fn399(m, aIe, aIf, aIg, aIh)
	a = m.M
	if cH == 0 {
		sZ = az
		s0 = ab
		goto B
	}
	aIi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cH)
	a = m.M
	Rw = m.G1
	aIj = *(*int32)(unsafe.Add(a, uint32(Rw)+uint32(_consts[1])))
	aIk = *(*int32)(unsafe.Add(a, uint32(Rw)+uint32(_consts[25])))
	aIl = m.Env.PyDict_SetItem(m, aIj, aIk, cH)
	a = m.M
	if 0 <= aIl {
		goto nI
	}
	eZ = 0
	c = eZ
	j = az
	d = eZ
	e = eZ
	f = eZ
	g = eZ
	h = eZ
	i = cH
	k = ab
	goto a
t:
	azR = 0
	c = hP
	j = hQ
	d = hR
	e = hS
	f = hT
	g = azR
	h = hU
	i = azR
	k = hV
	goto a
C:
	Lb = 0
	hP = sV
	hQ = sW
	hR = Lb
	hS = Lb
	hT = Lb
	hU = sX
	hV = sY
	goto t
g:
	sV = 0
	sW = ar
	sX = as
	sY = at
	goto C
nI:
	Rx = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < Rx {
		goto b6
	}
	Ry = Rx + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = Ry
	if Ry != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
b6:
	vS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Rz = *(*int32)(unsafe.Add(a, uint32(vS)))
	if 1073741823 < Rz {
		goto b7
	}
	RA = Rz + -1
	*(*int32)(unsafe.Add(a, uint32(vS))) = RA
	if RA != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, vS)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	vT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	RB = *(*int32)(unsafe.Add(a, uint32(vT)))
	if 1073741823 < RB {
		goto b8
	}
	RC = RB + -1
	*(*int32)(unsafe.Add(a, uint32(vT))) = RC
	if RC != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, vT)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	vU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	RD = *(*int32)(unsafe.Add(a, uint32(vU)))
	if 1073741823 < RD {
		goto b9
	}
	RE = RD + -1
	*(*int32)(unsafe.Add(a, uint32(vU))) = RE
	if RE != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, vU)
	a = m.M
b9:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iC
	aIm = m.G1
	aIn = *(*int32)(unsafe.Add(a, uint32(aIm)+uint32(_consts[23])))
	vV = Fn383(m, aIn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vV
	if vV == iC {
		K9 = iC
		La = ab
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = vV
	ac = 1
	RF = m.Env.PyTuple_FromArray(m, b+64, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = RF
	if RF == 0 {
		K9 = iC
		La = ac
		goto aa
	}
	vW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	RG = *(*int32)(unsafe.Add(a, uint32(vW)))
	if 1073741823 < RG {
		goto ca
	}
	RH = RG + -1
	*(*int32)(unsafe.Add(a, uint32(vW))) = RH
	if RH != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, vW)
	a = m.M
ca:
	rF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rF
	RI = *(*int32)(unsafe.Add(a, uint32(rF)))
	if 1073741823 < RI {
		RJ = rF
		goto nJ
	}
	*(*int32)(unsafe.Add(a, uint32(rF))) = RI + 1
	aIo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	RJ = aIo
nJ:
	RK = Fn396(m, RJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = RK
	if RK == 0 {
		azQ = iC
		goto cb
	}
	vX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	RL = *(*int32)(unsafe.Add(a, uint32(vX)))
	if 1073741823 < RL {
		goto cc
	}
	RM = RL + -1
	*(*int32)(unsafe.Add(a, uint32(vX))) = RM
	if RM != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, vX)
	a = m.M
cc:
	rG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rG
	aIp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	vY = Fn397(m, aIp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vY
	if vY == rG {
		K9 = rG
		La = ac
		goto aa
	}
	vZ = m.G1
	aIq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	RN = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[32])))
	aIr = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[72])))
	aIs = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[104])))
	L = Fn398(m, vY, aIq, RN, RN, aIr, aIs)
	a = m.M
	if L == 0 {
		azQ = rG
		goto cb
	}
	aIt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aIt == v0 {
		rH = v0
		goto nK
	}
	aIu = m.G1
	aIv = m.Env.PyDict_SetItemString(m, L, aIu+106098, v0)
	a = m.M
	if aIv < 0 {
		goto cd
	}
	aIw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rH = aIw
nK:
	RO = *(*int32)(unsafe.Add(a, uint32(rH)))
	if 1073741823 < RO {
		goto ce
	}
	RP = RO + -1
	*(*int32)(unsafe.Add(a, uint32(rH))) = RP
	if RP != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, rH)
	a = m.M
ce:
	RQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = RQ
	iD = m.G1
	aIx = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[105])))
	aIy = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[72])))
	aIz = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[1])))
	aIA = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[106])))
	v1 = Fn391(m, iD+656608, RQ, aIx, aIy, aIz, aIA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v1
	if v1 != 0 {
		goto nL
	}
	e0 = 0
	c = e0
	j = 236
	d = e0
	e = e0
	f = e0
	g = e0
	h = e0
	i = L
	k = ac
	goto a
aa:
	hO = 0
	c = hO
	j = 224
	d = hO
	e = hO
	f = hO
	g = hO
	h = K9
	i = hO
	k = La
	goto a
cb:
	hN = 0
	c = hN
	j = 224
	d = hN
	e = hN
	f = hN
	g = hN
	h = azQ
	i = hN
	k = ac
	goto a
cd:
	hM = 0
	c = hM
	j = 224
	d = hM
	e = hM
	f = hM
	g = hM
	h = hM
	i = L
	k = ac
	goto a
nL:
	aIB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v1)
	a = m.M
	aIC = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aID = m.G9
	aIE = m.G1
	RR = *(*int32)(unsafe.Add(a, uint32(aIE)+uint32(_consts[86])))
	RS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aIC != aID {
		goto nM
	}
	aIF = m.Env.PyDict_SetItem(m, L, RR, RS)
	a = m.M
	RT = aIF
nN:
	if 0 <= RT {
		goto nO
	}
	e1 = 0
	c = e1
	j = 236
	d = e1
	e = e1
	f = e1
	g = e1
	h = e1
	i = L
	k = ac
	goto a
nM:
	aIG = m.Env.PyObject_SetItem(m, L, RR, RS)
	a = m.M
	RT = aIG
	goto nN
nO:
	v2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	RU = *(*int32)(unsafe.Add(a, uint32(v2)))
	if 1073741823 < RU {
		goto cf
	}
	RV = RU + -1
	*(*int32)(unsafe.Add(a, uint32(v2))) = RV
	if RV != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, v2)
	a = m.M
cf:
	RW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = RW
	aIH = m.G1
	aII = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aIJ = *(*int32)(unsafe.Add(a, uint32(aIH)+uint32(_consts[32])))
	aIK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v3 = Fn399(m, aII, aIJ, aIK, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v3
	if v3 == RW {
		goto cd
	}
	aIL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v3)
	a = m.M
	RX = m.G1
	aIM = *(*int32)(unsafe.Add(a, uint32(RX)+uint32(_consts[1])))
	aIN = *(*int32)(unsafe.Add(a, uint32(RX)+uint32(_consts[32])))
	aIO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aIP = m.Env.PyDict_SetItem(m, aIM, aIN, aIO)
	a = m.M
	if !(0 <= aIP) {
		e2 = 0
		c = e2
		j = 224
		d = e2
		e = e2
		f = e2
		g = e2
		h = e2
		i = L
		k = ac
		goto a
	}
	v4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	RY = *(*int32)(unsafe.Add(a, uint32(v4)))
	if 1073741823 < RY {
		goto cg
	}
	RZ = RY + -1
	*(*int32)(unsafe.Add(a, uint32(v4))) = RZ
	if RZ != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, v4)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	R0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < R0 {
		goto ch
	}
	R1 = R0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = R1
	if R1 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ch:
	v5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	R2 = *(*int32)(unsafe.Add(a, uint32(v5)))
	if 1073741823 < R2 {
		goto ci
	}
	R3 = R2 + -1
	*(*int32)(unsafe.Add(a, uint32(v5))) = R3
	if R3 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, v5)
	a = m.M
ci:
	v6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v6
	v7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	R4 = *(*int32)(unsafe.Add(a, uint32(v7)))
	if 1073741823 < R4 {
		goto cj
	}
	R5 = R4 + -1
	*(*int32)(unsafe.Add(a, uint32(v7))) = R5
	if R5 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, v7)
	a = m.M
cj:
	R6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R6
	aIQ = m.G1
	aIR = *(*int32)(unsafe.Add(a, uint32(aIQ)+uint32(_consts[21])))
	v8 = Fn383(m, aIR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v8
	if v8 == R6 {
		azP = ac
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v8
	aA = 1
	R7 = m.Env.PyTuple_FromArray(m, b+64, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R7
	if R7 == 0 {
		azP = aA
		goto ck
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	R8 = *(*int32)(unsafe.Add(a, uint32(v9)))
	if 1073741823 < R8 {
		goto cl
	}
	R9 = R8 + -1
	*(*int32)(unsafe.Add(a, uint32(v9))) = R9
	if R9 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, v9)
	a = m.M
cl:
	rI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = rI
	Sa = *(*int32)(unsafe.Add(a, uint32(rI)))
	if 1073741823 < Sa {
		Sb = rI
		goto nP
	}
	*(*int32)(unsafe.Add(a, uint32(rI))) = Sa + 1
	aIS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Sb = aIS
nP:
	O = Fn396(m, Sb)
	a = m.M
	if O != 0 {
		goto nQ
	}
	e3 = 0
	c = e3
	j = 239
	d = e3
	e = e3
	f = e3
	g = e3
	h = v6
	i = e3
	k = aA
	goto a
ck:
	hL = 0
	c = hL
	j = 239
	d = hL
	e = hL
	f = hL
	g = hL
	h = v6
	i = hL
	k = azP
	goto a
nQ:
	wa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Sc = *(*int32)(unsafe.Add(a, uint32(wa)))
	if 1073741823 < Sc {
		goto cm
	}
	Sd = Sc + -1
	*(*int32)(unsafe.Add(a, uint32(wa))) = Sd
	if Sd != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, wa)
	a = m.M
cm:
	wb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = wb
	wc = Fn397(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = wc
	if wc == 0 {
		iE = 0
		c = iE
		j = 239
		d = iE
		e = iE
		f = iE
		g = iE
		h = wb
		i = O
		k = aA
		goto a
	}
	wd = m.G1
	Se = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[26])))
	aIT = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[72])))
	aIU = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[107])))
	we = Fn398(m, wc, O, Se, Se, aIT, aIU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = we
	if we == 0 {
		iF = 0
		c = iF
		j = 239
		d = iF
		e = iF
		f = iF
		g = iF
		h = wb
		i = O
		k = aA
		goto a
	}
	wf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if O == wf {
		rJ = wf
		goto nR
	}
	aIV = m.G1
	aIW = m.Env.PyDict_SetItemString(m, we, aIV+106098, wf)
	a = m.M
	if aIW < 0 {
		goto cn
	}
	aIX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rJ = aIX
nR:
	Sf = *(*int32)(unsafe.Add(a, uint32(rJ)))
	if 1073741823 < Sf {
		goto co
	}
	Sg = Sf + -1
	*(*int32)(unsafe.Add(a, uint32(rJ))) = Sg
	if Sg != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, rJ)
	a = m.M
co:
	Sh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Sh
	aIY = m.G1
	aIZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aI0 = *(*int32)(unsafe.Add(a, uint32(aIY)+uint32(_consts[26])))
	aI1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wg = Fn399(m, aIZ, aI0, O, aI1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = wg
	if wg == Sh {
		goto cn
	}
	aI2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, wg)
	a = m.M
	Si = m.G1
	aI3 = *(*int32)(unsafe.Add(a, uint32(Si)+uint32(_consts[1])))
	aI4 = *(*int32)(unsafe.Add(a, uint32(Si)+uint32(_consts[26])))
	aI5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aI6 = m.Env.PyDict_SetItem(m, aI3, aI4, aI5)
	a = m.M
	if 0 <= aI6 {
		goto nS
	}
	e4 = 0
	c = e4
	j = 239
	d = e4
	e = e4
	f = e4
	g = e4
	h = e4
	i = O
	k = aA
	goto a
cn:
	hK = 0
	c = hK
	j = 239
	d = hK
	e = hK
	f = hK
	g = hK
	h = hK
	i = O
	k = aA
	goto a
nS:
	wh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Sj = *(*int32)(unsafe.Add(a, uint32(wh)))
	if 1073741823 < Sj {
		goto cp
	}
	Sk = Sj + -1
	*(*int32)(unsafe.Add(a, uint32(wh))) = Sk
	if Sk != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, wh)
	a = m.M
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	wi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Sl = *(*int32)(unsafe.Add(a, uint32(wi)))
	if 1073741823 < Sl {
		goto cq
	}
	Sm = Sl + -1
	*(*int32)(unsafe.Add(a, uint32(wi))) = Sm
	if Sm != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, wi)
	a = m.M
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	wj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Sn = *(*int32)(unsafe.Add(a, uint32(wj)))
	if 1073741823 < Sn {
		goto cr
	}
	So = Sn + -1
	*(*int32)(unsafe.Add(a, uint32(wj))) = So
	if So != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, wj)
	a = m.M
cr:
	rK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = rK
	Sp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < Sp {
		goto cs
	}
	Sq = Sp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = Sq
	if Sq != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cs:
	aI7 = m.G1
	aI8 = *(*int32)(unsafe.Add(a, uint32(aI7)+uint32(_consts[21])))
	e5 = Fn383(m, aI8)
	a = m.M
	if e5 == 0 {
		azO = aA
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e5
	q = 1
	Sr = m.Env.PyTuple_FromArray(m, b+64, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Sr
	if Sr == 0 {
		azN = e5
		goto cu
	}
	Ss = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < Ss {
		goto cv
	}
	St = Ss + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = St
	if St != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
cv:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Su = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < Su {
		goto nT
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = Su + 1
nT:
	Sv = Fn396(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Sv
	if Sv == 0 {
		azN = cI
		goto cu
	}
	Sw = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < Sw {
		goto cw
	}
	Sx = Sw + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = Sx
	if Sx != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
cw:
	aI9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cJ = Fn397(m, aI9)
	a = m.M
	if cJ == 0 {
		azO = q
		goto ct
	}
	wk = m.G1
	aJa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Sy = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[27])))
	aJb = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[72])))
	aJc = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[108])))
	wl = Fn398(m, cJ, aJa, Sy, Sy, aJb, aJc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = wl
	if wl != 0 {
		goto nU
	}
	iG = 0
	K3 = iG
	K4 = iG
	K5 = iG
	K6 = iG
	K7 = iG
	K8 = rK
cx:
	c = K3
	j = 251
	d = K4
	e = K5
	f = K6
	g = K7
	h = K8
	i = cJ
	k = q
	goto a
ct:
	hJ = 0
	c = hJ
	j = 251
	d = hJ
	e = hJ
	f = hJ
	g = hJ
	h = rK
	i = hJ
	k = azO
	goto a
cu:
	qI = 0
	c = qI
	j = 251
	d = qI
	e = qI
	f = qI
	g = qI
	h = rK
	i = azN
	k = q
	goto a
nU:
	aJd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aJd == wm {
		rL = wm
		goto nV
	}
	aJe = m.G1
	aJf = m.Env.PyDict_SetItemString(m, wl, aJe+106098, wm)
	a = m.M
	if aJf < 0 {
		goto cy
	}
	aJg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rL = aJg
nV:
	Sz = *(*int32)(unsafe.Add(a, uint32(rL)))
	if 1073741823 < Sz {
		goto cz
	}
	SA = Sz + -1
	*(*int32)(unsafe.Add(a, uint32(rL))) = SA
	if SA != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, rL)
	a = m.M
cz:
	SB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = SB
	aJh = m.G1
	aJi = *(*int32)(unsafe.Add(a, uint32(aJh)+uint32(_consts[27])))
	aJj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aJk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	wn = Fn399(m, cJ, aJi, aJj, aJk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = wn
	if wn == SB {
		goto cy
	}
	aJl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, wn)
	a = m.M
	SC = m.G1
	aJm = *(*int32)(unsafe.Add(a, uint32(SC)+uint32(_consts[1])))
	aJn = *(*int32)(unsafe.Add(a, uint32(SC)+uint32(_consts[27])))
	aJo = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aJp = m.Env.PyDict_SetItem(m, aJm, aJn, aJo)
	a = m.M
	if 0 <= aJp {
		goto nW
	}
	e6 = 0
	K3 = e6
	K4 = e6
	K5 = e6
	K6 = e6
	K7 = e6
	K8 = e6
	goto cx
cy:
	hI = 0
	K3 = hI
	K4 = hI
	K5 = hI
	K6 = hI
	K7 = hI
	K8 = hI
	goto cx
nW:
	wo = *(*int32)(unsafe.Add(a, uint32(b)+44))
	SD = *(*int32)(unsafe.Add(a, uint32(wo)))
	if 1073741823 < SD {
		goto cA
	}
	SE = SD + -1
	*(*int32)(unsafe.Add(a, uint32(wo))) = SE
	if SE != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, wo)
	a = m.M
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	wp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	SF = *(*int32)(unsafe.Add(a, uint32(wp)))
	if 1073741823 < SF {
		goto cB
	}
	SG = SF + -1
	*(*int32)(unsafe.Add(a, uint32(wp))) = SG
	if SG != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, wp)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	SH = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < SH {
		goto cC
	}
	SI = SH + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = SI
	if SI != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
cC:
	wq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	SJ = *(*int32)(unsafe.Add(a, uint32(wq)))
	if 1073741823 < SJ {
		goto cD
	}
	SK = SJ + -1
	*(*int32)(unsafe.Add(a, uint32(wq))) = SK
	if SK != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, wq)
	a = m.M
cD:
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iH
	aJq = m.G1
	aJr = *(*int32)(unsafe.Add(a, uint32(aJq)+uint32(_consts[25])))
	SL = Fn383(m, aJr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = SL
	aB = 262
	if SL == iH {
		ar = aB
		as = iH
		at = q
		goto g
	}
	aJs = m.G1
	aJt = *(*int32)(unsafe.Add(a, uint32(aJs)+uint32(_consts[26])))
	e7 = Fn383(m, aJt)
	a = m.M
	if e7 == 0 {
		ar = aB
		as = iH
		at = q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e7
	aJu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJu
	SM = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = SM
	if SM == 0 {
		iI = 0
		c = iI
		j = aB
		d = iI
		e = iI
		f = iI
		g = iI
		h = iH
		i = e7
		k = q
		goto a
	}
	wr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	SN = *(*int32)(unsafe.Add(a, uint32(wr)))
	if 1073741823 < SN {
		goto cE
	}
	SO = SN + -1
	*(*int32)(unsafe.Add(a, uint32(wr))) = SO
	if SO != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, wr)
	a = m.M
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	SP = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < SP {
		goto cF
	}
	SQ = SP + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = SQ
	if SQ != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
cF:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	SR = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < SR {
		goto nX
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = SR + 1
nX:
	SS = Fn396(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = SS
	if SS == 0 {
		ST = 0
		eq = ST
		er = aB
		es = ST
		et = cK
		eu = q
		goto o
	}
	SU = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < SU {
		goto cG
	}
	SV = SU + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = SV
	if SV != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
cG:
	ws = 0
	aJv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	R = Fn397(m, aJv)
	a = m.M
	if R == ws {
		ar = aB
		as = ws
		at = q
		goto g
	}
	wt = m.G1
	aJw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	SW = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[28])))
	aJx = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[72])))
	aJy = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[109])))
	wu = Fn398(m, R, aJw, SW, SW, aJx, aJy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = wu
	if wu == 0 {
		iJ = 0
		c = iJ
		j = aB
		d = iJ
		e = iJ
		f = iJ
		g = iJ
		h = ws
		i = R
		k = q
		goto a
	}
	aJz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aJz == wv {
		rM = wv
		goto nY
	}
	aJA = m.G1
	aJB = m.Env.PyDict_SetItemString(m, wu, aJA+106098, wv)
	a = m.M
	if aJB < 0 {
		goto cH
	}
	aJC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rM = aJC
nY:
	SX = *(*int32)(unsafe.Add(a, uint32(rM)))
	if 1073741823 < SX {
		goto cI
	}
	SY = SX + -1
	*(*int32)(unsafe.Add(a, uint32(rM))) = SY
	if SY != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, rM)
	a = m.M
cI:
	SZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = SZ
	iK = m.G1
	aJD = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[110])))
	aJE = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[72])))
	aJF = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[1])))
	aJG = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[111])))
	ww = Fn391(m, iK+656624, SZ, aJD, aJE, aJF, aJG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ww
	if ww != 0 {
		goto nZ
	}
	e8 = 0
	c = e8
	j = 284
	d = e8
	e = e8
	f = e8
	g = e8
	h = e8
	i = R
	k = q
	goto a
cH:
	hH = 0
	c = hH
	j = aB
	d = hH
	e = hH
	f = hH
	g = hH
	h = hH
	i = R
	k = q
	goto a
nZ:
	aJH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ww)
	a = m.M
	wx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aJI = *(*int32)(unsafe.Add(a, uint32(wx)+4))
	aJJ = m.G9
	aJK = m.G1
	S0 = *(*int32)(unsafe.Add(a, uint32(aJK)+uint32(_consts[86])))
	S1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aJI != aJJ {
		goto n0
	}
	aJL = m.Env.PyDict_SetItem(m, wx, S0, S1)
	a = m.M
	S2 = aJL
n1:
	if 0 <= S2 {
		goto n2
	}
	e9 = 0
	c = e9
	j = 284
	d = e9
	e = e9
	f = e9
	g = e9
	h = e9
	i = R
	k = q
	goto a
n0:
	aJM = m.Env.PyObject_SetItem(m, wx, S0, S1)
	a = m.M
	S2 = aJM
	goto n1
n2:
	wy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	S3 = *(*int32)(unsafe.Add(a, uint32(wy)))
	if 1073741823 < S3 {
		goto cJ
	}
	S4 = S3 + -1
	*(*int32)(unsafe.Add(a, uint32(wy))) = S4
	if S4 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, wy)
	a = m.M
cJ:
	S5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S5
	aJN = m.G1
	aJO = *(*int32)(unsafe.Add(a, uint32(aJN)+uint32(_consts[28])))
	aJP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aJQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wz = Fn399(m, R, aJO, aJP, aJQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = wz
	if wz == S5 {
		goto cH
	}
	aJR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, wz)
	a = m.M
	S6 = m.G1
	aJS = *(*int32)(unsafe.Add(a, uint32(S6)+uint32(_consts[1])))
	aJT = *(*int32)(unsafe.Add(a, uint32(S6)+uint32(_consts[28])))
	aJU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aJV = m.Env.PyDict_SetItem(m, aJS, aJT, aJU)
	a = m.M
	if !(0 <= aJV) {
		fa = 0
		c = fa
		j = aB
		d = fa
		e = fa
		f = fa
		g = fa
		h = fa
		i = R
		k = q
		goto a
	}
	wA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	S7 = *(*int32)(unsafe.Add(a, uint32(wA)))
	if 1073741823 < S7 {
		goto cK
	}
	S8 = S7 + -1
	*(*int32)(unsafe.Add(a, uint32(wA))) = S8
	if S8 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, wA)
	a = m.M
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	wB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	S9 = *(*int32)(unsafe.Add(a, uint32(wB)))
	if 1073741823 < S9 {
		goto cL
	}
	Ta = S9 + -1
	*(*int32)(unsafe.Add(a, uint32(wB))) = Ta
	if Ta != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, wB)
	a = m.M
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Tb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < Tb {
		goto cM
	}
	Tc = Tb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = Tc
	if Tc != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
cM:
	wC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Td = *(*int32)(unsafe.Add(a, uint32(wC)))
	if 1073741823 < Td {
		goto cN
	}
	Te = Td + -1
	*(*int32)(unsafe.Add(a, uint32(wC))) = Te
	if Te != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, wC)
	a = m.M
cN:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fb
	aJW = m.G1
	aJX = *(*int32)(unsafe.Add(a, uint32(aJW)+uint32(_consts[25])))
	Tf = Fn383(m, aJX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Tf
	W = 300
	if Tf == fb {
		ar = W
		as = fb
		at = q
		goto g
	}
	aJY = m.G1
	aJZ = *(*int32)(unsafe.Add(a, uint32(aJY)+uint32(_consts[26])))
	cL = Fn383(m, aJZ)
	a = m.M
	if cL == 0 {
		ar = W
		as = fb
		at = q
		goto g
	}
	aJ0 = m.G1
	aJ1 = *(*int32)(unsafe.Add(a, uint32(aJ0)+uint32(_consts[27])))
	wD = Fn383(m, aJ1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = wD
	if wD == 0 {
		s4 = W
		s5 = fb
		s6 = cL
		s7 = q
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = wD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cL
	aJ2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ2
	Tg = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Tg
	if Tg == 0 {
		qK = W
		qL = fb
		qM = cL
		qN = q
		goto w
	}
	wE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Th = *(*int32)(unsafe.Add(a, uint32(wE)))
	if 1073741823 < Th {
		goto cO
	}
	Ti = Th + -1
	*(*int32)(unsafe.Add(a, uint32(wE))) = Ti
	if Ti != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, wE)
	a = m.M
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Tj = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < Tj {
		goto cP
	}
	Tk = Tj + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = Tk
	if Tk != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
cP:
	wF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Tl = *(*int32)(unsafe.Add(a, uint32(wF)))
	if 1073741823 < Tl {
		goto cQ
	}
	Tm = Tl + -1
	*(*int32)(unsafe.Add(a, uint32(wF))) = Tm
	if Tm != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, wF)
	a = m.M
cQ:
	rN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = rN
	Tn = *(*int32)(unsafe.Add(a, uint32(rN)))
	if 1073741823 < Tn {
		To = rN
		goto n3
	}
	*(*int32)(unsafe.Add(a, uint32(rN))) = Tn + 1
	aJ3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	To = aJ3
n3:
	N = Fn396(m, To)
	a = m.M
	if N == 0 {
		sZ = W
		s0 = q
		goto B
	}
	wG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Tp = *(*int32)(unsafe.Add(a, uint32(wG)))
	if 1073741823 < Tp {
		goto cR
	}
	Tq = Tp + -1
	*(*int32)(unsafe.Add(a, uint32(wG))) = Tq
	if Tq != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, wG)
	a = m.M
cR:
	rO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = rO
	wH = Fn397(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = wH
	if wH == rO {
		s4 = W
		s5 = rO
		s6 = N
		s7 = q
		goto z
	}
	wI = m.G1
	Tr = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[29])))
	aJ4 = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[72])))
	aJ5 = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[112])))
	wJ = Fn398(m, wH, N, Tr, Tr, aJ4, aJ5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wJ
	if wJ == 0 {
		qK = W
		qL = rO
		qM = N
		qN = q
		goto w
	}
	wK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if N == wK {
		rP = wK
		goto n4
	}
	aJ6 = m.G1
	aJ7 = m.Env.PyDict_SetItemString(m, wJ, aJ6+106098, wK)
	a = m.M
	if aJ7 < 0 {
		s1 = W
		s2 = N
		s3 = q
		goto A
	}
	aJ8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rP = aJ8
n4:
	Ts = *(*int32)(unsafe.Add(a, uint32(rP)))
	if 1073741823 < Ts {
		goto cS
	}
	Tt = Ts + -1
	*(*int32)(unsafe.Add(a, uint32(rP))) = Tt
	if Tt != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, rP)
	a = m.M
cS:
	Tu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Tu
	aJ9 = m.G1
	aKa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aKb = *(*int32)(unsafe.Add(a, uint32(aJ9)+uint32(_consts[29])))
	aKc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wL = Fn399(m, aKa, aKb, N, aKc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = wL
	if wL == Tu {
		s1 = W
		s2 = N
		s3 = q
		goto A
	}
	aKd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, wL)
	a = m.M
	Tv = m.G1
	aKe = *(*int32)(unsafe.Add(a, uint32(Tv)+uint32(_consts[1])))
	aKf = *(*int32)(unsafe.Add(a, uint32(Tv)+uint32(_consts[29])))
	aKg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aKh = m.Env.PyDict_SetItem(m, aKe, aKf, aKg)
	a = m.M
	if !(0 <= aKh) {
		Tw = 0
		eq = Tw
		er = W
		es = Tw
		et = N
		eu = q
		goto o
	}
	wM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Tx = *(*int32)(unsafe.Add(a, uint32(wM)))
	if 1073741823 < Tx {
		goto cT
	}
	Ty = Tx + -1
	*(*int32)(unsafe.Add(a, uint32(wM))) = Ty
	if Ty != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, wM)
	a = m.M
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	wN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Tz = *(*int32)(unsafe.Add(a, uint32(wN)))
	if 1073741823 < Tz {
		goto cU
	}
	TA = Tz + -1
	*(*int32)(unsafe.Add(a, uint32(wN))) = TA
	if TA != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, wN)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	wO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	TB = *(*int32)(unsafe.Add(a, uint32(wO)))
	if 1073741823 < TB {
		goto cV
	}
	TC = TB + -1
	*(*int32)(unsafe.Add(a, uint32(wO))) = TC
	if TC != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, wO)
	a = m.M
cV:
	rQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = rQ
	TD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < TD {
		goto cW
	}
	TE = TD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = TE
	if TE != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
cW:
	aKi = m.G1
	aKj = *(*int32)(unsafe.Add(a, uint32(aKi)+uint32(_consts[21])))
	fc = Fn383(m, aKj)
	a = m.M
	if fc == 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fc
	aKk = m.G10
	aKl = *(*int32)(unsafe.Add(a, uint32(aKk)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aKl
	TF = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = TF
	if TF == 0 {
		azM = fc
		goto cY
	}
	TG = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < TG {
		goto cZ
	}
	TH = TG + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = TH
	if TH != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
cZ:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	TI = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < TI {
		goto n5
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = TI + 1
n5:
	TJ = Fn396(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = TJ
	if TJ == 0 {
		azM = cM
		goto cY
	}
	TK = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < TK {
		goto c0
	}
	TL = TK + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = TL
	if TL != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
c0:
	aKm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cN = Fn397(m, aKm)
	a = m.M
	if cN == 0 {
		goto cX
	}
	wP = m.G1
	aKn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	TM = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[30])))
	aKo = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[72])))
	aKp = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[113])))
	wQ = Fn398(m, cN, aKn, TM, TM, aKo, aKp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = wQ
	if wQ != 0 {
		goto n6
	}
	iL = 0
	KX = iL
	KY = iL
	KZ = iL
	K0 = iL
	K1 = iL
	K2 = rQ
c1:
	c = KX
	j = 315
	d = KY
	e = KZ
	f = K0
	g = K1
	h = K2
	i = cN
	k = q
	goto a
cX:
	hG = 0
	c = hG
	j = 315
	d = hG
	e = hG
	f = hG
	g = hG
	h = rQ
	i = hG
	k = q
	goto a
cY:
	qH = 0
	c = qH
	j = 315
	d = qH
	e = qH
	f = qH
	g = qH
	h = rQ
	i = azM
	k = q
	goto a
n6:
	aKq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aKq == wR {
		rR = wR
		goto n7
	}
	aKr = m.G1
	aKs = m.Env.PyDict_SetItemString(m, wQ, aKr+106098, wR)
	a = m.M
	if aKs < 0 {
		goto c2
	}
	aKt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rR = aKt
n7:
	TN = *(*int32)(unsafe.Add(a, uint32(rR)))
	if 1073741823 < TN {
		goto c3
	}
	TO = TN + -1
	*(*int32)(unsafe.Add(a, uint32(rR))) = TO
	if TO != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, rR)
	a = m.M
c3:
	TP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = TP
	aKu = m.G1
	aKv = *(*int32)(unsafe.Add(a, uint32(aKu)+uint32(_consts[30])))
	aKw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aKx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	wS = Fn399(m, cN, aKv, aKw, aKx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = wS
	if wS == TP {
		goto c2
	}
	aKy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, wS)
	a = m.M
	TQ = m.G1
	aKz = *(*int32)(unsafe.Add(a, uint32(TQ)+uint32(_consts[1])))
	aKA = *(*int32)(unsafe.Add(a, uint32(TQ)+uint32(_consts[30])))
	aKB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aKC = m.Env.PyDict_SetItem(m, aKz, aKA, aKB)
	a = m.M
	if 0 <= aKC {
		goto n8
	}
	fd = 0
	KX = fd
	KY = fd
	KZ = fd
	K0 = fd
	K1 = fd
	K2 = fd
	goto c1
c2:
	hF = 0
	KX = hF
	KY = hF
	KZ = hF
	K0 = hF
	K1 = hF
	K2 = hF
	goto c1
n8:
	wT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	TR = *(*int32)(unsafe.Add(a, uint32(wT)))
	if 1073741823 < TR {
		goto c4
	}
	TS = TR + -1
	*(*int32)(unsafe.Add(a, uint32(wT))) = TS
	if TS != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, wT)
	a = m.M
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	wU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	TT = *(*int32)(unsafe.Add(a, uint32(wU)))
	if 1073741823 < TT {
		goto c5
	}
	TU = TT + -1
	*(*int32)(unsafe.Add(a, uint32(wU))) = TU
	if TU != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, wU)
	a = m.M
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	TV = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < TV {
		goto c6
	}
	TW = TV + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = TW
	if TW != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
c6:
	wV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	TX = *(*int32)(unsafe.Add(a, uint32(wV)))
	if 1073741823 < TX {
		goto c7
	}
	TY = TX + -1
	*(*int32)(unsafe.Add(a, uint32(wV))) = TY
	if TY != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, wV)
	a = m.M
c7:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fe
	aKD = m.G1
	aKE = *(*int32)(unsafe.Add(a, uint32(aKD)+uint32(_consts[22])))
	TZ = Fn383(m, aKE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = TZ
	if TZ == fe {
		goto c8
	}
	aKF = m.G1
	aKG = *(*int32)(unsafe.Add(a, uint32(aKF)+uint32(_consts[24])))
	aC = Fn383(m, aKG)
	a = m.M
	if aC == 0 {
		goto c8
	}
	aKH = m.G1
	aKI = *(*int32)(unsafe.Add(a, uint32(aKH)+uint32(_consts[25])))
	T1 = Fn383(m, aKI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T1
	if T1 == 0 {
		goto ab
	}
	aKJ = m.G1
	aKK = *(*int32)(unsafe.Add(a, uint32(aKJ)+uint32(_consts[28])))
	T2 = Fn383(m, aKK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T2
	if T2 == 0 {
		goto ab
	}
	aKL = m.G1
	aKM = *(*int32)(unsafe.Add(a, uint32(aKL)+uint32(_consts[26])))
	cO = Fn383(m, aKM)
	a = m.M
	if cO == 0 {
		goto ab
	}
	aKN = m.G1
	aKO = *(*int32)(unsafe.Add(a, uint32(aKN)+uint32(_consts[29])))
	ad = Fn383(m, aKO)
	a = m.M
	if ad != 0 {
		goto n9
	}
	azG = 0
oa:
	azH = azG
	azI = 0
ob:
	azJ = azH
	azK = azI
	azL = 0
oc:
	c = cO
	j = 333
	d = azJ
	e = azK
	f = azL
	g = 0
	h = fe
	i = aC
	k = q
	goto a
c8:
	hE = 0
	c = hE
	j = 332
	d = hE
	e = hE
	f = hE
	g = hE
	h = fe
	i = hE
	k = q
	goto a
ab:
	qG = 0
	c = qG
	j = 332
	d = qG
	e = qG
	f = qG
	g = qG
	h = fe
	i = aC
	k = q
	goto a
n9:
	aKP = m.G1
	aKQ = *(*int32)(unsafe.Add(a, uint32(aKP)+uint32(_consts[23])))
	aD = Fn383(m, aKQ)
	a = m.M
	if aD == 0 {
		azG = ad
		goto oa
	}
	aKR = m.G1
	aKS = *(*int32)(unsafe.Add(a, uint32(aKR)+uint32(_consts[27])))
	cP = Fn383(m, aKS)
	a = m.M
	if cP == 0 {
		azH = ad
		azI = aD
		goto ob
	}
	aKT = m.G1
	aKU = *(*int32)(unsafe.Add(a, uint32(aKT)+uint32(_consts[30])))
	ff = Fn383(m, aKU)
	a = m.M
	if ff == 0 {
		azJ = ad
		azK = aD
		azL = cP
		goto oc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	aKV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aKV
	aKW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aKW
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cO
	aKX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aKX
	fg = Fn382(m, b+64, 9)
	a = m.M
	if fg == 0 {
		c = cO
		j = 332
		d = ad
		e = aD
		f = cP
		g = ff
		h = fe
		i = aC
		k = q
		goto a
	}
	wW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	T3 = *(*int32)(unsafe.Add(a, uint32(wW)))
	if 1073741823 < T3 {
		goto c9
	}
	T4 = T3 + -1
	*(*int32)(unsafe.Add(a, uint32(wW))) = T4
	if T4 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, wW)
	a = m.M
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	T5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < T5 {
		goto da
	}
	T6 = T5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = T6
	if T6 != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
da:
	wX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	T7 = *(*int32)(unsafe.Add(a, uint32(wX)))
	if 1073741823 < T7 {
		goto db
	}
	T8 = T7 + -1
	*(*int32)(unsafe.Add(a, uint32(wX))) = T8
	if T8 != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, wX)
	a = m.M
db:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	wY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	T9 = *(*int32)(unsafe.Add(a, uint32(wY)))
	if 1073741823 < T9 {
		goto dc
	}
	Ua = T9 + -1
	*(*int32)(unsafe.Add(a, uint32(wY))) = Ua
	if Ua != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, wY)
	a = m.M
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Ub = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < Ub {
		goto dd
	}
	Uc = Ub + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = Uc
	if Uc != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
dd:
	Ud = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < Ud {
		goto de
	}
	Ue = Ud + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = Ue
	if Ue != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
de:
	Uf = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < Uf {
		goto df
	}
	Ug = Uf + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = Ug
	if Ug != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
df:
	Uh = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < Uh {
		goto dg
	}
	Ui = Uh + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = Ui
	if Ui != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
dg:
	Uj = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < Uj {
		goto dh
	}
	Uk = Uj + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = Uk
	if Uk != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
dh:
	Ul = m.G1
	aKY = *(*int32)(unsafe.Add(a, uint32(Ul)+uint32(_consts[1])))
	aKZ = *(*int32)(unsafe.Add(a, uint32(Ul)+uint32(_consts[114])))
	aK0 = m.Env.PyDict_SetItem(m, aKY, aKZ, fg)
	a = m.M
	if !(0 <= aK0) {
		fh = 0
		c = fh
		j = 332
		d = fh
		e = fh
		f = fh
		g = fh
		h = fg
		i = fh
		k = q
		goto a
	}
	Um = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < Um {
		goto di
	}
	Un = Um + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = Un
	if Un != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
di:
	wZ = 0
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		fi = 0
		c = fi
		j = 336
		d = fi
		e = fi
		f = fi
		g = fi
		h = fi
		i = wZ
		k = q
		goto a
	}
	aK1 = m.G1
	aK2 = *(*int32)(unsafe.Add(a, uint32(aK1)+uint32(_consts[33])))
	cQ = Fn383(m, aK2)
	a = m.M
	if cQ == 0 {
		iM = 0
		c = iM
		j = 336
		d = iM
		e = iM
		f = iM
		g = iM
		h = y
		i = wZ
		k = q
		goto a
	}
	aK3 = m.G1
	aK4 = *(*int32)(unsafe.Add(a, uint32(aK3)+uint32(_consts[23])))
	fj = Fn383(m, aK4)
	a = m.M
	if fj == 0 {
		rS = 0
		c = rS
		j = 336
		d = rS
		e = rS
		f = rS
		g = cQ
		h = y
		i = wZ
		k = q
		goto a
	}
	aK5 = m.Env.PyDict_SetItem(m, y, cQ, fj)
	a = m.M
	if 0 <= aK5 {
		goto od
	}
	w0 = 0
	qB = w0
	qC = w0
	qD = w0
	qE = fj
	qF = cQ
D:
	c = qB
	j = 336
	d = qC
	e = qD
	f = qE
	g = qF
	h = y
	i = 0
	k = q
	goto a
od:
	Uo = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < Uo {
		goto dj
	}
	Up = Uo + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = Up
	if Up != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
dj:
	Uq = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < Uq {
		goto dk
	}
	Ur = Uq + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = Ur
	if Ur != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
dk:
	Us = 0
	aK6 = m.G1
	aK7 = *(*int32)(unsafe.Add(a, uint32(aK6)+uint32(_consts[31])))
	cR = Fn383(m, aK7)
	a = m.M
	if cR == 0 {
		iN = 0
		c = iN
		j = 337
		d = iN
		e = iN
		f = iN
		g = iN
		h = y
		i = Us
		k = q
		goto a
	}
	aK8 = m.G1
	aK9 = *(*int32)(unsafe.Add(a, uint32(aK8)+uint32(_consts[23])))
	fk = Fn383(m, aK9)
	a = m.M
	if fk == 0 {
		rT = 0
		c = rT
		j = 337
		d = rT
		e = rT
		f = cR
		g = rT
		h = y
		i = Us
		k = q
		goto a
	}
	aLa = m.Env.PyDict_SetItem(m, y, cR, fk)
	a = m.M
	if !(0 <= aLa) {
		w1 = 0
		qB = w1
		qC = w1
		qD = w1
		qE = cR
		qF = fk
		goto D
	}
	Ut = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < Ut {
		goto dl
	}
	Uu = Ut + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = Uu
	if Uu != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
dl:
	Uv = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < Uv {
		goto dm
	}
	Uw = Uv + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = Uw
	if Uw != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
dm:
	Ux = 0
	aLb = m.G1
	aLc = *(*int32)(unsafe.Add(a, uint32(aLb)+uint32(_consts[34])))
	cS = Fn383(m, aLc)
	a = m.M
	if cS == 0 {
		iO = 0
		c = iO
		j = 338
		d = iO
		e = iO
		f = iO
		g = iO
		h = y
		i = Ux
		k = q
		goto a
	}
	aLd = m.G1
	aLe = *(*int32)(unsafe.Add(a, uint32(aLd)+uint32(_consts[23])))
	fl = Fn383(m, aLe)
	a = m.M
	if fl == 0 {
		rU = 0
		c = rU
		j = 338
		d = rU
		e = rU
		f = rU
		g = cS
		h = y
		i = Ux
		k = q
		goto a
	}
	aLf = m.Env.PyDict_SetItem(m, y, cS, fl)
	a = m.M
	if !(0 <= aLf) {
		w2 = 0
		qB = w2
		qC = w2
		qD = w2
		qE = fl
		qF = cS
		goto D
	}
	Uy = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < Uy {
		goto dn
	}
	Uz = Uy + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = Uz
	if Uz != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
dn:
	UA = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < UA {
		goto do
	}
	UB = UA + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = UB
	if UB != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
do:
	UC = 0
	aLg = m.G1
	aLh = *(*int32)(unsafe.Add(a, uint32(aLg)+uint32(_consts[32])))
	cT = Fn383(m, aLh)
	a = m.M
	if cT == 0 {
		iP = 0
		c = iP
		j = 339
		d = iP
		e = iP
		f = iP
		g = iP
		h = y
		i = UC
		k = q
		goto a
	}
	aLi = m.G1
	aLj = *(*int32)(unsafe.Add(a, uint32(aLi)+uint32(_consts[23])))
	fm = Fn383(m, aLj)
	a = m.M
	if fm == 0 {
		rV = 0
		c = rV
		j = 339
		d = rV
		e = rV
		f = cT
		g = rV
		h = y
		i = UC
		k = q
		goto a
	}
	aLk = m.Env.PyDict_SetItem(m, y, cT, fm)
	a = m.M
	if !(0 <= aLk) {
		w3 = 0
		qB = w3
		qC = w3
		qD = w3
		qE = cT
		qF = fm
		goto D
	}
	UD = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < UD {
		goto dp
	}
	UE = UD + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = UE
	if UE != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
dp:
	UF = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < UF {
		goto dq
	}
	UG = UF + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = UG
	if UG != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
dq:
	UH = m.G1
	aLl = *(*int32)(unsafe.Add(a, uint32(UH)+uint32(_consts[1])))
	aLm = *(*int32)(unsafe.Add(a, uint32(UH)+uint32(_consts[115])))
	aLn = m.Env.PyDict_SetItem(m, aLl, aLm, y)
	a = m.M
	if !(0 <= aLn) {
		iQ = 0
		qB = iQ
		qC = iQ
		qD = iQ
		qE = iQ
		qF = iQ
		goto D
	}
	UI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < UI {
		goto dr
	}
	UJ = UI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = UJ
	if UJ != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
dr:
	rW = 0
	aLo = m.G1
	aLp = *(*int32)(unsafe.Add(a, uint32(aLo)+uint32(_consts[35])))
	aE = Fn383(m, aLp)
	a = m.M
	if aE == 0 {
		fn = 0
		c = fn
		j = 342
		d = fn
		e = fn
		f = fn
		g = fn
		h = fn
		i = rW
		k = q
		goto a
	}
	aLq = m.G1
	aLr = *(*int32)(unsafe.Add(a, uint32(aLq)+uint32(_consts[36])))
	cU = Fn383(m, aLr)
	a = m.M
	if cU == 0 {
		iR = 0
		c = iR
		j = 342
		d = iR
		e = iR
		f = iR
		g = iR
		h = aE
		i = rW
		k = q
		goto a
	}
	aLs = m.G1
	aLt = *(*int32)(unsafe.Add(a, uint32(aLs)+uint32(_consts[37])))
	cV = Fn383(m, aLt)
	a = m.M
	if cV != 0 {
		goto oe
	}
	rX = 0
	azC = rX
	azD = rX
	azE = rX
	azF = rX
of:
	c = azC
	j = 342
	d = azD
	e = azE
	f = azF
	g = cU
	h = aE
	i = rW
	k = q
	goto a
oe:
	aLu = m.G1
	aLv = *(*int32)(unsafe.Add(a, uint32(aLu)+uint32(_consts[38])))
	cW = Fn383(m, aLv)
	a = m.M
	if cW != 0 {
		goto og
	}
	w4 = 0
	azz = w4
	azA = w4
	azB = w4
oh:
	azC = azz
	azD = azA
	azE = azB
	azF = cV
	goto of
og:
	aLw = m.G1
	aLx = *(*int32)(unsafe.Add(a, uint32(aLw)+uint32(_consts[39])))
	cX = Fn383(m, aLx)
	a = m.M
	if cX != 0 {
		goto oi
	}
	UK = 0
	azx = UK
	azy = UK
oj:
	c = azx
	j = 343
	d = azy
	e = cW
	f = cV
	g = cU
	h = aE
	i = rW
	k = q
	goto a
oi:
	aLy = m.G1
	aLz = *(*int32)(unsafe.Add(a, uint32(aLy)+uint32(_consts[40])))
	cY = Fn383(m, aLz)
	a = m.M
	if cY != 0 {
		goto ok
	}
	azw = 0
ol:
	azx = azw
	azy = cX
	goto oj
ok:
	aLA = m.G1
	aLB = *(*int32)(unsafe.Add(a, uint32(aLA)+uint32(_consts[41])))
	UL = Fn383(m, aLB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = UL
	if UL == 0 {
		goto ds
	}
	aLC = m.G1
	aLD = *(*int32)(unsafe.Add(a, uint32(aLC)+uint32(_consts[42])))
	w5 = Fn383(m, aLD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w5
	if w5 == 0 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w5
	aLE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aLE
	fo = m.Env.PyTuple_FromArray(m, b+64, int32(8))
	a = m.M
	if fo != 0 {
		goto om
	}
	azz = cY
	azA = cX
	azB = cW
	goto oh
ds:
	azw = cY
	goto ol
om:
	UM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < UM {
		goto dt
	}
	UN = UM + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = UN
	if UN != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
dt:
	UO = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < UO {
		goto du
	}
	UP = UO + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = UP
	if UP != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
du:
	UQ = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < UQ {
		goto dv
	}
	UR = UQ + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = UR
	if UR != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
dv:
	US = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < US {
		goto dw
	}
	UT = US + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = UT
	if UT != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
dw:
	UU = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < UU {
		goto dx
	}
	UV = UU + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = UV
	if UV != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
dx:
	UW = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < UW {
		goto dy
	}
	UX = UW + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = UX
	if UX != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
dy:
	w6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	UY = *(*int32)(unsafe.Add(a, uint32(w6)))
	if 1073741823 < UY {
		goto dz
	}
	UZ = UY + -1
	*(*int32)(unsafe.Add(a, uint32(w6))) = UZ
	if UZ != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, w6)
	a = m.M
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	w7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	U0 = *(*int32)(unsafe.Add(a, uint32(w7)))
	if 1073741823 < U0 {
		goto dA
	}
	U1 = U0 + -1
	*(*int32)(unsafe.Add(a, uint32(w7))) = U1
	if U1 != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, w7)
	a = m.M
dA:
	U2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U2
	U3 = m.G1
	aLF = *(*int32)(unsafe.Add(a, uint32(U3)+uint32(_consts[1])))
	aLG = *(*int32)(unsafe.Add(a, uint32(U3)+uint32(_consts[116])))
	aLH = m.Env.PyDict_SetItem(m, aLF, aLG, fo)
	a = m.M
	if !(U2 <= aLH) {
		fp = 0
		c = fp
		j = 342
		d = fp
		e = fp
		f = fp
		g = fp
		h = fp
		i = fo
		k = q
		goto a
	}
	U4 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < U4 {
		goto dB
	}
	U5 = U4 + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = U5
	if U5 != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
dB:
	aLI = m.G1
	aLJ = *(*int32)(unsafe.Add(a, uint32(aLI)+uint32(_consts[117])))
	U6 = 0
	cZ = Fn384(m, aLJ, U6, U6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cZ
	if cZ == 0 {
		c0 = 0
		c = c0
		j = 350
		d = c0
		e = c0
		f = c0
		g = c0
		h = c0
		i = c0
		k = q
		goto a
	}
	U7 = m.G1
	aLK = *(*int32)(unsafe.Add(a, uint32(U7)+uint32(_consts[1])))
	aLL = *(*int32)(unsafe.Add(a, uint32(U7)+uint32(_consts[117])))
	aLM = m.Env.PyDict_SetItem(m, aLK, aLL, cZ)
	a = m.M
	if !(0 <= aLM) {
		fq = 0
		c = fq
		j = 350
		d = fq
		e = fq
		f = fq
		g = fq
		h = fq
		i = cZ
		k = q
		goto a
	}
	U8 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < U8 {
		goto dC
	}
	U9 = U8 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = U9
	if U9 != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
dC:
	w8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w8
	aLN = m.G1
	aLO = *(*int32)(unsafe.Add(a, uint32(aLN)+uint32(_consts[117])))
	iS = Fn383(m, aLO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iS
	if iS == 0 {
		fr = 0
		c = fr
		j = 352
		d = fr
		e = fr
		f = fr
		g = fr
		h = w8
		i = fr
		k = q
		goto a
	}
	aLP = m.G1
	Va = *(*int32)(unsafe.Add(a, uint32(aLP)+uint32(_consts[118])))
	aLQ = *(*int32)(unsafe.Add(a, uint32(iS)+4))
	Vb = *(*int32)(unsafe.Add(a, uint32(aLQ)+72))
	if Vb == 0 {
		goto on
	}
	aLR = m.T0[Vb].(func(*base.Module, int32, int32) int32)(m, iS, Va)
	a = m.M
	fs = aLR
oo:
	if fs != 0 {
		goto op
	}
	iT = 0
	azq = iT
	azr = iT
	azs = iT
	azt = iT
	azu = iT
	azv = w8
oq:
	c = azq
	j = 352
	d = azr
	e = azs
	f = azt
	g = azu
	h = azv
	i = 0
	k = q
	goto a
on:
	aLS = m.Env.PyObject_GetAttr(m, iS, Va)
	a = m.M
	fs = aLS
	goto oo
op:
	w9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Vc = *(*int32)(unsafe.Add(a, uint32(w9)))
	if 1073741823 < Vc {
		goto dD
	}
	Vd = Vc + -1
	*(*int32)(unsafe.Add(a, uint32(w9))) = Vd
	if Vd != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, w9)
	a = m.M
dD:
	Ve = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ve
	aLT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aLT
	aLU = m.G1
	aLV = *(*int32)(unsafe.Add(a, uint32(aLU)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aLV
	ft = Fn400(m, fs, b+68, -2147483647)
	a = m.M
	aLW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn369(m, aLW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Ve
	Vf = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < Vf {
		goto dE
	}
	Vg = Vf + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = Vg
	if Vg != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
dE:
	if ft == 0 {
		fu = 0
		azq = fu
		azr = fu
		azs = fu
		azt = fu
		azu = fu
		azv = fu
		goto oq
	}
	Vh = m.G1
	aLX = *(*int32)(unsafe.Add(a, uint32(Vh)+uint32(_consts[1])))
	aLY = *(*int32)(unsafe.Add(a, uint32(Vh)+uint32(_consts[120])))
	aLZ = m.Env.PyDict_SetItem(m, aLX, aLY, ft)
	a = m.M
	if !(0 <= aLZ) {
		fv = 0
		c = fv
		j = 352
		d = fv
		e = fv
		f = fv
		g = fv
		h = fv
		i = ft
		k = q
		goto a
	}
	Vi = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < Vi {
		goto dF
	}
	Vj = Vi + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = Vj
	if Vj != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
dF:
	Vk = 0
	xa = m.G1
	aL0 = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[1])))
	aL1 = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[121])))
	aL2 = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[122])))
	aL3 = m.Env.PyDict_SetItem(m, aL0, aL1, aL2)
	a = m.M
	if !(Vk <= aL3) {
		v = 354
		w = Vk
		x = q
		goto d
	}
	iU = m.G1
	aL4 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[44])))
	aL5 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[72])))
	aL6 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[1])))
	aL7 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[123])))
	c1 = Fn391(m, iU+656640, 0, aL4, aL5, aL6, aL7)
	a = m.M
	if c1 == 0 {
		c2 = 0
		c = c2
		j = 358
		d = c2
		e = c2
		f = c2
		g = c2
		h = c2
		i = c2
		k = q
		goto a
	}
	aL8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c1)
	a = m.M
	Vl = m.G1
	aL9 = *(*int32)(unsafe.Add(a, uint32(Vl)+uint32(_consts[1])))
	aMa = *(*int32)(unsafe.Add(a, uint32(Vl)+uint32(_consts[44])))
	aMb = m.Env.PyDict_SetItem(m, aL9, aMa, c1)
	a = m.M
	if !(0 <= aMb) {
		fw = 0
		c = fw
		j = 358
		d = fw
		e = fw
		f = fw
		g = fw
		h = fw
		i = c1
		k = q
		goto a
	}
	Vm = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < Vm {
		goto dG
	}
	Vn = Vm + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = Vn
	if Vn != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
dG:
	iV = m.G1
	aMc = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[43])))
	aMd = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[72])))
	aMe = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[1])))
	aMf = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[124])))
	c3 = Fn391(m, iV+656656, 0, aMc, aMd, aMe, aMf)
	a = m.M
	if c3 == 0 {
		c4 = 0
		c = c4
		j = 372
		d = c4
		e = c4
		f = c4
		g = c4
		h = c4
		i = c4
		k = q
		goto a
	}
	aMg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c3)
	a = m.M
	Vo = m.G1
	aMh = *(*int32)(unsafe.Add(a, uint32(Vo)+uint32(_consts[1])))
	aMi = *(*int32)(unsafe.Add(a, uint32(Vo)+uint32(_consts[43])))
	aMj = m.Env.PyDict_SetItem(m, aMh, aMi, c3)
	a = m.M
	if !(0 <= aMj) {
		fx = 0
		c = fx
		j = 372
		d = fx
		e = fx
		f = fx
		g = fx
		h = fx
		i = c3
		k = q
		goto a
	}
	Vp = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < Vp {
		goto dH
	}
	Vq = Vp + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = Vq
	if Vq != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
dH:
	Vr = m.G1
	Vs = *(*int32)(unsafe.Add(a, uint32(Vr)+uint32(_consts[117])))
	xb = *(*int32)(unsafe.Add(a, uint32(Vr)+uint32(_consts[0])))
	aMk = *(*int32)(unsafe.Add(a, uint32(xb)+4))
	Vt = *(*int32)(unsafe.Add(a, uint32(aMk)+76))
	if Vt == 0 {
		goto or
	}
	aMl = m.T0[Vt].(func(*base.Module, int32, int32, int32) int32)(m, xb, Vs, 0)
	a = m.M
	Vu = aMl
os:
	Vv = 0
	if Vv <= Vu {
		goto ot
	}
	v = 379
	w = Vv
	x = q
	goto d
or:
	aMm = m.Env.PyObject_SetAttr(m, xb, Vs, int32(0))
	a = m.M
	Vu = aMm
	goto os
ot:
	iW = m.G1
	aMn = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[45])))
	aMo = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[72])))
	aMp = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[1])))
	aMq = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[125])))
	aF = Fn391(m, iW+656672, 0, aMn, aMo, aMp, aMq)
	a = m.M
	if aF == 0 {
		c5 = 0
		c = c5
		j = 381
		d = c5
		e = c5
		f = c5
		g = c5
		h = c5
		i = c5
		k = q
		goto a
	}
	aMr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	aMs = m.G1
	xc = *(*int32)(unsafe.Add(a, uint32(aMs)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aF)+64)) = xc
	Vw = *(*int32)(unsafe.Add(a, uint32(xc)))
	if 1073741823 < Vw {
		goto ou
	}
	*(*int32)(unsafe.Add(a, uint32(xc))) = Vw + 1
ou:
	Vx = m.G1
	aMt = *(*int32)(unsafe.Add(a, uint32(Vx)+uint32(_consts[1])))
	aMu = *(*int32)(unsafe.Add(a, uint32(Vx)+uint32(_consts[45])))
	aMv = m.Env.PyDict_SetItem(m, aMt, aMu, aF)
	a = m.M
	if !(0 <= aMv) {
		fy = 0
		c = fy
		j = 381
		d = fy
		e = fy
		f = fy
		g = fy
		h = fy
		i = aF
		k = q
		goto a
	}
	Vy = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < Vy {
		goto dI
	}
	Vz = Vy + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = Vz
	if Vz != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
dI:
	iX = m.G1
	aMw = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[46])))
	aMx = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[72])))
	aMy = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[1])))
	aMz = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[127])))
	c6 = Fn391(m, iX+656688, 0, aMw, aMx, aMy, aMz)
	a = m.M
	if c6 == 0 {
		c7 = 0
		c = c7
		j = 427
		d = c7
		e = c7
		f = c7
		g = c7
		h = c7
		i = c7
		k = q
		goto a
	}
	aMA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c6)
	a = m.M
	VA = m.G1
	aMB = *(*int32)(unsafe.Add(a, uint32(VA)+uint32(_consts[1])))
	aMC = *(*int32)(unsafe.Add(a, uint32(VA)+uint32(_consts[46])))
	aMD = m.Env.PyDict_SetItem(m, aMB, aMC, c6)
	a = m.M
	if !(0 <= aMD) {
		fz = 0
		c = fz
		j = 427
		d = fz
		e = fz
		f = fz
		g = fz
		h = fz
		i = c6
		k = q
		goto a
	}
	VB = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < VB {
		goto dJ
	}
	VC = VB + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = VC
	if VC != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
dJ:
	aME = m.G35
	VD = *(*int32)(unsafe.Add(a, uint32(aME)))
	if 1073741823 < VD {
		goto ov
	}
	aMF = m.G35
	*(*int32)(unsafe.Add(a, uint32(aMF))) = VD + 1
ov:
	VE = m.G1
	aMG = *(*int32)(unsafe.Add(a, uint32(VE)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aMG
	aMH = *(*int32)(unsafe.Add(a, uint32(VE)+uint32(_consts[129])))
	VF = m.G35
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = VF
	fA = m.Env.PyObject_VectorcallMethod(m, aMH, b+64, int32(-2147483646), int32(0))
	a = m.M
	VG = *(*int32)(unsafe.Add(a, uint32(VF)))
	if 1073741823 < VG {
		goto dK
	}
	aMI = m.G35
	VH = VG + -1
	*(*int32)(unsafe.Add(a, uint32(aMI))) = VH
	if VH != 0 {
		goto dK
	}
	aMJ = m.G35
	m.Env.X_Py_Dealloc(m, aMJ)
	a = m.M
dK:
	if fA == 0 {
		c8 = 0
		c = c8
		j = 458
		d = c8
		e = c8
		f = c8
		g = c8
		h = c8
		i = c8
		k = q
		goto a
	}
	VI = m.G1
	aMK = *(*int32)(unsafe.Add(a, uint32(VI)+uint32(_consts[1])))
	aML = *(*int32)(unsafe.Add(a, uint32(VI)+uint32(_consts[130])))
	aMM = m.Env.PyDict_SetItem(m, aMK, aML, fA)
	a = m.M
	if !(0 <= aMM) {
		fB = 0
		c = fB
		j = 458
		d = fB
		e = fB
		f = fB
		g = fB
		h = fB
		i = fA
		k = q
		goto a
	}
	VJ = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < VJ {
		goto dL
	}
	VK = VJ + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = VK
	if VK != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
dL:
	aMN = m.G1
	aMO = *(*int32)(unsafe.Add(a, uint32(aMN)+uint32(_consts[10])))
	if aMO == 0 {
		goto dM
	}
	rY = 459
	xd = 0
	aMP = m.G1
	aMQ = *(*int32)(unsafe.Add(a, uint32(aMP)+uint32(_consts[130])))
	fC = Fn383(m, aMQ)
	a = m.M
	if fC == xd {
		ar = rY
		as = xd
		at = q
		goto g
	}
	aMR = m.G1
	aMS = *(*int32)(unsafe.Add(a, uint32(aMR)+uint32(_consts[131])))
	aMT = m.G5
	fD = m.Env.PyNumber_Power(m, aMS, fC, aMT)
	a = m.M
	if fD != 0 {
		goto ow
	}
	iY = 0
	c = iY
	j = rY
	d = iY
	e = iY
	f = iY
	g = iY
	h = xd
	i = fC
	k = q
	goto a
dM:
	aMY = m.G35
	VR = *(*int32)(unsafe.Add(a, uint32(aMY)))
	if 1073741823 < VR {
		goto ox
	}
	aMZ = m.G35
	*(*int32)(unsafe.Add(a, uint32(aMZ))) = VR + 1
ox:
	VS = m.G1
	aM0 = *(*int32)(unsafe.Add(a, uint32(VS)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM0
	aM1 = *(*int32)(unsafe.Add(a, uint32(VS)+uint32(_consts[129])))
	VT = m.G35
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = VT
	fE = m.Env.PyObject_VectorcallMethod(m, aM1, b+64, int32(-2147483646), int32(0))
	a = m.M
	VU = *(*int32)(unsafe.Add(a, uint32(VT)))
	if 1073741823 < VU {
		goto dN
	}
	aM2 = m.G35
	VV = VU + -1
	*(*int32)(unsafe.Add(a, uint32(aM2))) = VV
	if VV != 0 {
		goto dN
	}
	aM3 = m.G35
	m.Env.X_Py_Dealloc(m, aM3)
	a = m.M
dN:
	if fE != 0 {
		goto oy
	}
	c9 = 0
	c = c9
	j = 461
	d = c9
	e = c9
	f = c9
	g = c9
	h = c9
	i = c9
	k = q
	goto a
ow:
	VL = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < VL {
		goto dO
	}
	VM = VL + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = VM
	if VM != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
dO:
	VN = 0
	aMU = m.G1
	aMV = *(*int32)(unsafe.Add(a, uint32(aMU)+uint32(_consts[133])))
	VO = Fn401(m, fD, aMV)
	a = m.M
	if !(VN <= VO) {
		sV = fD
		sW = rY
		sX = VN
		sY = q
		goto C
	}
	VP = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < VP {
		goto dP
	}
	VQ = VP + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = VQ
	if VQ != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
dP:
	if VO != 0 {
		goto dM
	}
	xe = 0
	aMW = m.G23
	aMX = *(*int32)(unsafe.Add(a, uint32(aMW)))
	Fn402(m, aMX, xe, xe)
	a = m.M
	v = rY
	w = xe
	x = q
	goto d
oy:
	VW = 0
	VX = m.G1
	aM4 = *(*int32)(unsafe.Add(a, uint32(VX)+uint32(_consts[1])))
	aM5 = *(*int32)(unsafe.Add(a, uint32(VX)+uint32(_consts[134])))
	aM6 = m.Env.PyDict_SetItem(m, aM4, aM5, fE)
	a = m.M
	if !(VW <= aM6) {
		iZ = 0
		c = fE
		j = 461
		d = iZ
		e = iZ
		f = iZ
		g = iZ
		h = VW
		i = iZ
		k = q
		goto a
	}
	VY = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < VY {
		goto dQ
	}
	VZ = VY + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = VZ
	if VZ != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
dQ:
	aM7 = m.G1
	aM8 = *(*int32)(unsafe.Add(a, uint32(aM7)+uint32(_consts[10])))
	if aM8 == 0 {
		goto dR
	}
	rZ = 462
	xf = 0
	aM9 = m.G1
	aNa = *(*int32)(unsafe.Add(a, uint32(aM9)+uint32(_consts[134])))
	fF = Fn383(m, aNa)
	a = m.M
	if fF == xf {
		ar = rZ
		as = xf
		at = q
		goto g
	}
	aNb = m.G1
	aNc = *(*int32)(unsafe.Add(a, uint32(aNb)+uint32(_consts[131])))
	aNd = m.G5
	fG = m.Env.PyNumber_Power(m, aNc, fF, aNd)
	a = m.M
	if fG != 0 {
		goto oz
	}
	sV = fF
	sW = rZ
	sX = xf
	sY = q
	goto C
dR:
	i0 = m.G1
	aNi = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[135])))
	aNj = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[72])))
	aNk = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[1])))
	aNl = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[136])))
	da = Fn391(m, i0+656704, 0, aNi, aNj, aNk, aNl)
	a = m.M
	if da != 0 {
		goto oA
	}
	db = 0
	c = db
	j = 465
	d = db
	e = db
	f = db
	g = db
	h = db
	i = db
	k = q
	goto a
oz:
	V0 = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < V0 {
		goto dS
	}
	V1 = V0 + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = V1
	if V1 != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
dS:
	aNe = m.G1
	aNf = *(*int32)(unsafe.Add(a, uint32(aNe)+uint32(_consts[133])))
	V2 = Fn403(m, fG, aNf)
	a = m.M
	if !(0 <= V2) {
		fH = 0
		c = fH
		j = rZ
		d = fH
		e = fH
		f = fH
		g = fH
		h = fH
		i = fG
		k = q
		goto a
	}
	V3 = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < V3 {
		goto dT
	}
	V4 = V3 + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = V4
	if V4 != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
dT:
	if V2 != 0 {
		goto dR
	}
	xg = 0
	aNg = m.G23
	aNh = *(*int32)(unsafe.Add(a, uint32(aNg)))
	Fn402(m, aNh, xg, xg)
	a = m.M
	v = rZ
	w = xg
	x = q
	goto d
oA:
	aNm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, da)
	a = m.M
	V5 = m.G1
	aNn = *(*int32)(unsafe.Add(a, uint32(V5)+uint32(_consts[1])))
	aNo = *(*int32)(unsafe.Add(a, uint32(V5)+uint32(_consts[135])))
	aNp = m.Env.PyDict_SetItem(m, aNn, aNo, da)
	a = m.M
	if !(0 <= aNp) {
		fI = 0
		c = fI
		j = 465
		d = fI
		e = fI
		f = fI
		g = fI
		h = fI
		i = da
		k = q
		goto a
	}
	V6 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < V6 {
		goto dU
	}
	V7 = V6 + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = V7
	if V7 != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
dU:
	i1 = m.G1
	aNq = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[137])))
	aNr = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[72])))
	aNs = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[1])))
	aNt = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[138])))
	dc = Fn391(m, i1+656720, 0, aNq, aNr, aNs, aNt)
	a = m.M
	if dc == 0 {
		dd = 0
		c = dd
		j = 470
		d = dd
		e = dd
		f = dd
		g = dd
		h = dd
		i = dd
		k = q
		goto a
	}
	aNu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dc)
	a = m.M
	V8 = m.G1
	aNv = *(*int32)(unsafe.Add(a, uint32(V8)+uint32(_consts[1])))
	aNw = *(*int32)(unsafe.Add(a, uint32(V8)+uint32(_consts[137])))
	aNx = m.Env.PyDict_SetItem(m, aNv, aNw, dc)
	a = m.M
	if !(0 <= aNx) {
		fJ = 0
		c = fJ
		j = 470
		d = fJ
		e = fJ
		f = fJ
		g = fJ
		h = fJ
		i = dc
		k = q
		goto a
	}
	V9 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < V9 {
		goto dV
	}
	Wa = V9 + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = Wa
	if Wa != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
dV:
	xh = 504
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		sZ = xh
		s0 = q
		goto B
	}
	aNy = m.G1
	aNz = *(*int32)(unsafe.Add(a, uint32(aNy)+uint32(_consts[139])))
	aNA = m.G31
	aNB = m.Env.PyDict_SetItem(m, ae, aNz, aNA)
	a = m.M
	if aNB < 0 {
		goto ac
	}
	Wb = m.G1
	aNC = *(*int32)(unsafe.Add(a, uint32(Wb)+uint32(_consts[140])))
	aND = *(*int32)(unsafe.Add(a, uint32(Wb)+uint32(_consts[141])))
	aNE = m.Env.PyDict_SetItem(m, ae, aNC, aND)
	a = m.M
	if aNE < 0 {
		goto ac
	}
	i2 = m.G1
	Wc = 0
	aNF = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[142])))
	aNG = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[72])))
	aNH = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[1])))
	aNI = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[143])))
	aG = Fn391(m, i2+656736, Wc, aNF, aNG, aNH, aNI)
	a = m.M
	if aG == Wc {
		goto ac
	}
	aNJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+68)) = ae
	i3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < i3 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = i3 + 1
	if i3 == 1073741823 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = i3
	if i3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ad:
	Wd = 0
	We = m.G1
	aNK = *(*int32)(unsafe.Add(a, uint32(We)+uint32(_consts[1])))
	aNL = *(*int32)(unsafe.Add(a, uint32(We)+uint32(_consts[142])))
	aNM = m.Env.PyDict_SetItem(m, aNK, aNL, aG)
	a = m.M
	if Wd <= aNM {
		goto oB
	}
	sV = aG
	sW = xh
	sX = Wd
	sY = q
	goto C
ac:
	hD = 0
	c = hD
	j = xh
	d = hD
	e = hD
	f = hD
	g = hD
	h = hD
	i = ae
	k = q
	goto a
oB:
	Wf = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < Wf {
		goto dW
	}
	Wg = Wf + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = Wg
	if Wg != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
dW:
	aNN = m.G1
	aNO = *(*int32)(unsafe.Add(a, uint32(aNN)+uint32(_consts[144])))
	o = Fn396(m, aNO)
	a = m.M
	if o != 0 {
		goto oC
	}
	azp = 0
oD:
	hC = 0
	c = azp
	j = 543
	d = hC
	e = hC
	f = hC
	g = hC
	h = hC
	i = hC
	k = q
	goto a
oC:
	p = Fn397(m, o)
	a = m.M
	if p == 0 {
		azp = o
		goto oD
	}
	xi = m.G1
	Wh = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[16])))
	aNP = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[72])))
	aNQ = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[145])))
	r0 = Fn398(m, p, o, Wh, Wh, aNP, aNQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r0
	if r0 == 0 {
		goto dX
	}
	aNR = m.G1
	Wi = *(*int32)(unsafe.Add(a, uint32(aNR)+uint32(_consts[144])))
	if o == Wi {
		r1 = r0
		goto oE
	}
	aNS = m.G1
	aNT = m.Env.PyDict_SetItemString(m, r0, aNS+106098, Wi)
	a = m.M
	if aNT < 0 {
		goto dX
	}
	aNU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	r1 = aNU
oE:
	aNV = *(*int32)(unsafe.Add(a, uint32(r1)+4))
	aNW = m.G9
	Wj = m.G1
	Wk = *(*int32)(unsafe.Add(a, uint32(Wj)+uint32(_consts[146])))
	Wl = *(*int32)(unsafe.Add(a, uint32(Wj)+uint32(_consts[147])))
	if aNV != aNW {
		goto oF
	}
	aNX = m.Env.PyDict_SetItem(m, r1, Wl, Wk)
	a = m.M
	Wm = aNX
oG:
	xj = 0
	if xj <= Wm {
		goto oH
	}
	ao = 546
	ap = xj
	aq = q
m:
	eq = o
	er = ao
	es = ap
	et = p
	eu = aq
	goto o
dX:
	qA = 0
	c = o
	j = 543
	d = qA
	e = qA
	f = qA
	g = qA
	h = qA
	i = p
	k = q
	goto a
oF:
	aNY = m.Env.PyObject_SetItem(m, r1, Wl, Wk)
	a = m.M
	Wm = aNY
	goto oG
oH:
	l = 1
	i4 = m.G1
	aNZ = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[148])))
	aN0 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[72])))
	aN1 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[1])))
	aN2 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[149])))
	xk = Fn391(m, i4+656752, l, aNZ, aN0, aN1, aN2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = xk
	if xk != 0 {
		goto oI
	}
	azo = xj
oJ:
	sU = 0
	c = o
	j = 552
	d = azo
	e = sU
	f = sU
	g = sU
	h = sU
	i = p
	k = l
	goto a
oI:
	aN3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, xk)
	a = m.M
	aN4 = m.G1
	Wn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	xl = *(*int32)(unsafe.Add(a, uint32(aN4)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(Wn)+64)) = xl
	Wo = *(*int32)(unsafe.Add(a, uint32(xl)))
	if 1073741823 < Wo {
		Wp = Wn
		goto oK
	}
	*(*int32)(unsafe.Add(a, uint32(xl))) = Wo + 1
	aN5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Wp = aN5
oK:
	aN6 = m.G1
	aN7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aN8 = *(*int32)(unsafe.Add(a, uint32(aN6)+uint32(_consts[151])))
	aN9 = Fn404(m, aN7, aN8, Wp)
	a = m.M
	if !(0 <= aN9) {
		azo = 0
		goto oJ
	}
	xm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Wq = *(*int32)(unsafe.Add(a, uint32(xm)))
	if 1073741823 < Wq {
		goto dY
	}
	Wr = Wq + -1
	*(*int32)(unsafe.Add(a, uint32(xm))) = Wr
	if Wr != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, xm)
	a = m.M
dY:
	Ws = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ws
	i5 = m.G1
	aOa = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[152])))
	aOb = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[72])))
	aOc = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[1])))
	aOd = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[153])))
	xn = Fn391(m, i5+656768, 2, aOa, aOb, aOc, aOd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = xn
	if xn == Ws {
		goto dZ
	}
	aOe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, xn)
	a = m.M
	aOf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	de = Fn405(m, aOf)
	a = m.M
	if de == 0 {
		goto dZ
	}
	xo = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Wt = *(*int32)(unsafe.Add(a, uint32(xo)))
	if 1073741823 < Wt {
		goto d0
	}
	Wu = Wt + -1
	*(*int32)(unsafe.Add(a, uint32(xo))) = Wu
	if Wu != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, xo)
	a = m.M
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	xp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aOg = *(*int32)(unsafe.Add(a, uint32(xp)+4))
	aOh = m.G9
	aOi = m.G1
	Wv = *(*int32)(unsafe.Add(a, uint32(aOi)+uint32(_consts[154])))
	if aOg != aOh {
		goto oL
	}
	aOj = m.Env.PyDict_SetItem(m, xp, Wv, de)
	a = m.M
	Ww = aOj
oM:
	if 0 <= Ww {
		goto oN
	}
	azn = de
oO:
	sT = 0
	c = o
	j = 702
	d = azn
	e = sT
	f = sT
	g = sT
	h = sT
	i = p
	k = l
	goto a
dZ:
	azn = 0
	goto oO
oL:
	aOk = m.Env.PyObject_SetItem(m, xp, Wv, de)
	a = m.M
	Ww = aOk
	goto oM
oN:
	Wx = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < Wx {
		goto d1
	}
	Wy = Wx + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = Wy
	if Wy != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
d1:
	i6 = m.G1
	aOl = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[155])))
	aOm = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[72])))
	aOn = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[1])))
	aOo = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[156])))
	df = Fn391(m, i6+656784, 2, aOl, aOm, aOn, aOo)
	a = m.M
	if df == 0 {
		goto d2
	}
	aOp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, df)
	a = m.M
	Wz = Fn405(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Wz
	if Wz != 0 {
		goto oP
	}
	azm = df
oQ:
	sS = 0
	c = o
	j = 717
	d = azm
	e = sS
	f = sS
	g = sS
	h = sS
	i = p
	k = l
	goto a
d2:
	azm = 0
	goto oQ
oP:
	WA = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < WA {
		goto d3
	}
	WB = WA + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = WB
	if WB != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
d3:
	xq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aOq = *(*int32)(unsafe.Add(a, uint32(xq)+4))
	aOr = m.G9
	aOs = m.G1
	WC = *(*int32)(unsafe.Add(a, uint32(aOs)+uint32(_consts[157])))
	WD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aOq != aOr {
		goto oR
	}
	aOt = m.Env.PyDict_SetItem(m, xq, WC, WD)
	a = m.M
	WE = aOt
oS:
	if WE < 0 {
		goto d2
	}
	xr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	WF = *(*int32)(unsafe.Add(a, uint32(xr)))
	if 1073741823 < WF {
		goto d4
	}
	WG = WF + -1
	*(*int32)(unsafe.Add(a, uint32(xr))) = WG
	if WG != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, xr)
	a = m.M
d4:
	xs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = xs
	i7 = m.G1
	aOv = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[158])))
	aOw = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[72])))
	aOx = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[1])))
	aOy = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[159])))
	xt = Fn391(m, i7+656800, xs, aOv, aOw, aOx, aOy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = xt
	if xt == xs {
		goto d5
	}
	aOz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, xt)
	a = m.M
	xu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aOA = *(*int32)(unsafe.Add(a, uint32(xu)+4))
	aOB = m.G9
	aOC = m.G1
	WH = *(*int32)(unsafe.Add(a, uint32(aOC)+uint32(_consts[160])))
	WI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aOA != aOB {
		goto oT
	}
	aOD = m.Env.PyDict_SetItem(m, xu, WH, WI)
	a = m.M
	WJ = aOD
oU:
	if WJ < 0 {
		goto d5
	}
	xv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	WK = *(*int32)(unsafe.Add(a, uint32(xv)))
	if 1073741823 < WK {
		goto d6
	}
	WL = WK + -1
	*(*int32)(unsafe.Add(a, uint32(xv))) = WL
	if WL != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, xv)
	a = m.M
d6:
	xw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = xw
	i8 = m.G1
	aOF = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[161])))
	aOG = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[72])))
	aOH = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[1])))
	aOI = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[162])))
	xx = Fn391(m, i8+656816, xw, aOF, aOG, aOH, aOI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = xx
	if xx == xw {
		goto d7
	}
	aOJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, xx)
	a = m.M
	xy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aOK = *(*int32)(unsafe.Add(a, uint32(xy)+4))
	aOL = m.G9
	aOM = m.G1
	WM = *(*int32)(unsafe.Add(a, uint32(aOM)+uint32(_consts[163])))
	WN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aOK != aOL {
		goto oV
	}
	aON = m.Env.PyDict_SetItem(m, xy, WM, WN)
	a = m.M
	WO = aON
oW:
	if WO < 0 {
		goto d7
	}
	xz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	WP = *(*int32)(unsafe.Add(a, uint32(xz)))
	if 1073741823 < WP {
		goto d8
	}
	WQ = WP + -1
	*(*int32)(unsafe.Add(a, uint32(xz))) = WQ
	if WQ != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, xz)
	a = m.M
d8:
	xA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = xA
	i9 = m.G1
	aOP = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[164])))
	aOQ = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[72])))
	aOR = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[1])))
	aOS = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[165])))
	xB = Fn391(m, i9+656832, xA, aOP, aOQ, aOR, aOS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = xB
	if xB == xA {
		goto d9
	}
	aOT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, xB)
	a = m.M
	aOU = m.G1
	aOV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	xC = *(*int32)(unsafe.Add(a, uint32(aOU)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(aOV)+64)) = xC
	WR = *(*int32)(unsafe.Add(a, uint32(xC)))
	if 1073741823 < WR {
		goto oX
	}
	*(*int32)(unsafe.Add(a, uint32(xC))) = WR + 1
oX:
	xD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aOW = *(*int32)(unsafe.Add(a, uint32(xD)+4))
	aOX = m.G9
	aOY = m.G1
	WS = *(*int32)(unsafe.Add(a, uint32(aOY)+uint32(_consts[167])))
	WT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aOW != aOX {
		goto oY
	}
	aOZ = m.Env.PyDict_SetItem(m, xD, WS, WT)
	a = m.M
	WU = aOZ
oZ:
	if WU < 0 {
		goto d9
	}
	xE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	WV = *(*int32)(unsafe.Add(a, uint32(xE)))
	if 1073741823 < WV {
		goto ea
	}
	WW = WV + -1
	*(*int32)(unsafe.Add(a, uint32(xE))) = WW
	if WW != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, xE)
	a = m.M
ea:
	xF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = xF
	ja = m.G1
	aO1 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[168])))
	aO2 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[72])))
	aO3 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[1])))
	aO4 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[169])))
	xG = Fn391(m, ja+656848, xF, aO1, aO2, aO3, aO4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = xG
	if xG == xF {
		goto eb
	}
	aO5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, xG)
	a = m.M
	xH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aO6 = *(*int32)(unsafe.Add(a, uint32(xH)+4))
	aO7 = m.G9
	aO8 = m.G1
	WX = *(*int32)(unsafe.Add(a, uint32(aO8)+uint32(_consts[170])))
	WY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aO6 != aO7 {
		goto o0
	}
	aO9 = m.Env.PyDict_SetItem(m, xH, WX, WY)
	a = m.M
	WZ = aO9
o1:
	if WZ < 0 {
		goto eb
	}
	xI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	W0 = *(*int32)(unsafe.Add(a, uint32(xI)))
	if 1073741823 < W0 {
		goto ec
	}
	W1 = W0 + -1
	*(*int32)(unsafe.Add(a, uint32(xI))) = W1
	if W1 != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, xI)
	a = m.M
ec:
	xJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = xJ
	jb = m.G1
	aPb = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[171])))
	aPc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[72])))
	aPd = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[1])))
	aPe = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[172])))
	xK = Fn391(m, jb+656864, xJ, aPb, aPc, aPd, aPe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = xK
	if xK == xJ {
		goto ed
	}
	aPf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, xK)
	a = m.M
	xL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aPg = *(*int32)(unsafe.Add(a, uint32(xL)+4))
	aPh = m.G9
	aPi = m.G1
	W2 = *(*int32)(unsafe.Add(a, uint32(aPi)+uint32(_consts[173])))
	W3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aPg != aPh {
		goto o2
	}
	aPj = m.Env.PyDict_SetItem(m, xL, W2, W3)
	a = m.M
	W4 = aPj
o3:
	if W4 < 0 {
		goto ed
	}
	xM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	W5 = *(*int32)(unsafe.Add(a, uint32(xM)))
	if 1073741823 < W5 {
		goto ee
	}
	W6 = W5 + -1
	*(*int32)(unsafe.Add(a, uint32(xM))) = W6
	if W6 != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, xM)
	a = m.M
ee:
	xN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = xN
	jc = m.G1
	aPl = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[174])))
	aPm = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[72])))
	aPn = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[1])))
	aPo = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[175])))
	xO = Fn391(m, jc+656880, xN, aPl, aPm, aPn, aPo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = xO
	if xO == xN {
		goto ef
	}
	aPp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, xO)
	a = m.M
	xP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aPq = *(*int32)(unsafe.Add(a, uint32(xP)+4))
	aPr = m.G9
	aPs = m.G1
	W7 = *(*int32)(unsafe.Add(a, uint32(aPs)+uint32(_consts[176])))
	W8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aPq != aPr {
		goto o4
	}
	aPt = m.Env.PyDict_SetItem(m, xP, W7, W8)
	a = m.M
	W9 = aPt
o5:
	if W9 < 0 {
		goto ef
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Xa = *(*int32)(unsafe.Add(a, uint32(xQ)))
	if 1073741823 < Xa {
		goto eg
	}
	Xb = Xa + -1
	*(*int32)(unsafe.Add(a, uint32(xQ))) = Xb
	if Xb != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, xQ)
	a = m.M
eg:
	xR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = xR
	jd = m.G1
	aPv = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[177])))
	aPw = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[72])))
	aPx = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[1])))
	aPy = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[178])))
	xS = Fn391(m, jd+656896, xR, aPv, aPw, aPx, aPy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = xS
	if xS == xR {
		goto eh
	}
	aPz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, xS)
	a = m.M
	aPA = m.G1
	aPB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	xT = *(*int32)(unsafe.Add(a, uint32(aPA)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aPB)+64)) = xT
	Xc = *(*int32)(unsafe.Add(a, uint32(xT)))
	if 1073741823 < Xc {
		goto o6
	}
	*(*int32)(unsafe.Add(a, uint32(xT))) = Xc + 1
o6:
	xU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aPC = *(*int32)(unsafe.Add(a, uint32(xU)+4))
	aPD = m.G9
	aPE = m.G1
	Xd = *(*int32)(unsafe.Add(a, uint32(aPE)+uint32(_consts[179])))
	Xe = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aPC != aPD {
		goto o7
	}
	aPF = m.Env.PyDict_SetItem(m, xU, Xd, Xe)
	a = m.M
	Xf = aPF
o8:
	if Xf < 0 {
		goto eh
	}
	xV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Xg = *(*int32)(unsafe.Add(a, uint32(xV)))
	if 1073741823 < Xg {
		goto ei
	}
	Xh = Xg + -1
	*(*int32)(unsafe.Add(a, uint32(xV))) = Xh
	if Xh != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, xV)
	a = m.M
ei:
	xW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = xW
	je = m.G1
	aPH = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[180])))
	aPI = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[72])))
	aPJ = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[1])))
	aPK = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[181])))
	xX = Fn391(m, je+656912, xW, aPH, aPI, aPJ, aPK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = xX
	if xX == xW {
		goto ej
	}
	aPL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, xX)
	a = m.M
	aPM = m.G1
	aPN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	xY = *(*int32)(unsafe.Add(a, uint32(aPM)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aPN)+64)) = xY
	Xi = *(*int32)(unsafe.Add(a, uint32(xY)))
	if 1073741823 < Xi {
		goto o9
	}
	*(*int32)(unsafe.Add(a, uint32(xY))) = Xi + 1
o9:
	xZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aPO = *(*int32)(unsafe.Add(a, uint32(xZ)+4))
	aPP = m.G9
	aPQ = m.G1
	Xj = *(*int32)(unsafe.Add(a, uint32(aPQ)+uint32(_consts[182])))
	Xk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aPO != aPP {
		goto pa
	}
	aPR = m.Env.PyDict_SetItem(m, xZ, Xj, Xk)
	a = m.M
	Xl = aPR
pb:
	if Xl < 0 {
		goto ej
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Xm = *(*int32)(unsafe.Add(a, uint32(x0)))
	if 1073741823 < Xm {
		goto ek
	}
	Xn = Xm + -1
	*(*int32)(unsafe.Add(a, uint32(x0))) = Xn
	if Xn != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, x0)
	a = m.M
ek:
	x1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x1
	jf = m.G1
	aPT = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[183])))
	aPU = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[72])))
	aPV = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[1])))
	aPW = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[184])))
	x2 = Fn391(m, jf+656928, x1, aPT, aPU, aPV, aPW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x2
	if x2 == x1 {
		goto el
	}
	aPX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x2)
	a = m.M
	aPY = m.G1
	aPZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x3 = *(*int32)(unsafe.Add(a, uint32(aPY)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aPZ)+64)) = x3
	Xo = *(*int32)(unsafe.Add(a, uint32(x3)))
	if 1073741823 < Xo {
		goto pc
	}
	*(*int32)(unsafe.Add(a, uint32(x3))) = Xo + 1
pc:
	x4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aP0 = *(*int32)(unsafe.Add(a, uint32(x4)+4))
	aP1 = m.G9
	aP2 = m.G1
	Xp = *(*int32)(unsafe.Add(a, uint32(aP2)+uint32(_consts[185])))
	Xq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aP0 != aP1 {
		goto pd
	}
	aP3 = m.Env.PyDict_SetItem(m, x4, Xp, Xq)
	a = m.M
	Xr = aP3
pe:
	if Xr < 0 {
		goto el
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Xs = *(*int32)(unsafe.Add(a, uint32(x5)))
	if 1073741823 < Xs {
		goto em
	}
	Xt = Xs + -1
	*(*int32)(unsafe.Add(a, uint32(x5))) = Xt
	if Xt != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, x5)
	a = m.M
em:
	x6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x6
	jg = m.G1
	aP5 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[186])))
	aP6 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[72])))
	aP7 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[1])))
	aP8 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[187])))
	x7 = Fn391(m, jg+656944, x6, aP5, aP6, aP7, aP8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x7
	if x7 == x6 {
		goto en
	}
	aP9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x7)
	a = m.M
	aQa = m.G1
	aQb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x8 = *(*int32)(unsafe.Add(a, uint32(aQa)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aQb)+64)) = x8
	Xu = *(*int32)(unsafe.Add(a, uint32(x8)))
	if 1073741823 < Xu {
		goto pf
	}
	*(*int32)(unsafe.Add(a, uint32(x8))) = Xu + 1
pf:
	x9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aQc = *(*int32)(unsafe.Add(a, uint32(x9)+4))
	aQd = m.G9
	aQe = m.G1
	Xv = *(*int32)(unsafe.Add(a, uint32(aQe)+uint32(_consts[188])))
	Xw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aQc != aQd {
		goto pg
	}
	aQf = m.Env.PyDict_SetItem(m, x9, Xv, Xw)
	a = m.M
	Xx = aQf
ph:
	if Xx < 0 {
		goto en
	}
	ya = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Xy = *(*int32)(unsafe.Add(a, uint32(ya)))
	if 1073741823 < Xy {
		goto eo
	}
	Xz = Xy + -1
	*(*int32)(unsafe.Add(a, uint32(ya))) = Xz
	if Xz != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, ya)
	a = m.M
eo:
	yb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yb
	jh = m.G1
	aQh = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[189])))
	aQi = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[72])))
	aQj = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[1])))
	aQk = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[190])))
	yc = Fn391(m, jh+656960, yb, aQh, aQi, aQj, aQk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yc
	if yc == yb {
		goto ep
	}
	aQl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, yc)
	a = m.M
	aQm = m.G1
	aQn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yd = *(*int32)(unsafe.Add(a, uint32(aQm)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aQn)+64)) = yd
	XA = *(*int32)(unsafe.Add(a, uint32(yd)))
	if 1073741823 < XA {
		goto pi
	}
	*(*int32)(unsafe.Add(a, uint32(yd))) = XA + 1
pi:
	ye = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aQo = *(*int32)(unsafe.Add(a, uint32(ye)+4))
	aQp = m.G9
	aQq = m.G1
	XB = *(*int32)(unsafe.Add(a, uint32(aQq)+uint32(_consts[191])))
	XC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aQo != aQp {
		goto pj
	}
	aQr = m.Env.PyDict_SetItem(m, ye, XB, XC)
	a = m.M
	XD = aQr
pk:
	if XD < 0 {
		goto ep
	}
	yf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	XE = *(*int32)(unsafe.Add(a, uint32(yf)))
	if 1073741823 < XE {
		goto eq
	}
	XF = XE + -1
	*(*int32)(unsafe.Add(a, uint32(yf))) = XF
	if XF != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, yf)
	a = m.M
eq:
	yg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yg
	ji = m.G1
	aQt = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[192])))
	aQu = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[72])))
	aQv = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[1])))
	aQw = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[193])))
	yh = Fn391(m, ji+656976, yg, aQt, aQu, aQv, aQw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yh
	if yh == yg {
		goto er
	}
	aQx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, yh)
	a = m.M
	aQy = m.G1
	aQz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yi = *(*int32)(unsafe.Add(a, uint32(aQy)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aQz)+64)) = yi
	XG = *(*int32)(unsafe.Add(a, uint32(yi)))
	if 1073741823 < XG {
		goto pl
	}
	*(*int32)(unsafe.Add(a, uint32(yi))) = XG + 1
pl:
	yj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aQA = *(*int32)(unsafe.Add(a, uint32(yj)+4))
	aQB = m.G9
	aQC = m.G1
	XH = *(*int32)(unsafe.Add(a, uint32(aQC)+uint32(_consts[194])))
	XI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aQA != aQB {
		goto pm
	}
	aQD = m.Env.PyDict_SetItem(m, yj, XH, XI)
	a = m.M
	XJ = aQD
pn:
	if XJ < 0 {
		goto er
	}
	yk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	XK = *(*int32)(unsafe.Add(a, uint32(yk)))
	if 1073741823 < XK {
		goto es
	}
	XL = XK + -1
	*(*int32)(unsafe.Add(a, uint32(yk))) = XL
	if XL != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, yk)
	a = m.M
es:
	yl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yl
	jj = m.G1
	aQF = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[195])))
	aQG = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[72])))
	aQH = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[1])))
	aQI = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[196])))
	ym = Fn391(m, jj+656992, yl, aQF, aQG, aQH, aQI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ym
	if ym == yl {
		goto et
	}
	aQJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ym)
	a = m.M
	yn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aQK = *(*int32)(unsafe.Add(a, uint32(yn)+4))
	aQL = m.G9
	aQM = m.G1
	XM = *(*int32)(unsafe.Add(a, uint32(aQM)+uint32(_consts[197])))
	XN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aQK != aQL {
		goto po
	}
	aQN = m.Env.PyDict_SetItem(m, yn, XM, XN)
	a = m.M
	XO = aQN
pp:
	if XO < 0 {
		goto et
	}
	yo = *(*int32)(unsafe.Add(a, uint32(b)+44))
	XP = *(*int32)(unsafe.Add(a, uint32(yo)))
	if 1073741823 < XP {
		goto eu
	}
	XQ = XP + -1
	*(*int32)(unsafe.Add(a, uint32(yo))) = XQ
	if XQ != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, yo)
	a = m.M
eu:
	yp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yp
	jk = m.G1
	aQP = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[198])))
	aQQ = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[72])))
	aQR = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[1])))
	aQS = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[199])))
	yq = Fn391(m, jk+657008, yp, aQP, aQQ, aQR, aQS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yq
	if yq == yp {
		goto ev
	}
	aQT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, yq)
	a = m.M
	yr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aQU = *(*int32)(unsafe.Add(a, uint32(yr)+4))
	aQV = m.G9
	aQW = m.G1
	XR = *(*int32)(unsafe.Add(a, uint32(aQW)+uint32(_consts[200])))
	XS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aQU != aQV {
		goto pq
	}
	aQX = m.Env.PyDict_SetItem(m, yr, XR, XS)
	a = m.M
	XT = aQX
pr:
	if XT < 0 {
		goto ev
	}
	ys = *(*int32)(unsafe.Add(a, uint32(b)+44))
	XU = *(*int32)(unsafe.Add(a, uint32(ys)))
	if 1073741823 < XU {
		goto ew
	}
	XV = XU + -1
	*(*int32)(unsafe.Add(a, uint32(ys))) = XV
	if XV != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, ys)
	a = m.M
ew:
	yt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yt
	jl = m.G1
	aQZ = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[201])))
	aQ0 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[72])))
	aQ1 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[1])))
	aQ2 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[202])))
	yu = Fn391(m, jl+657024, yt, aQZ, aQ0, aQ1, aQ2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yu
	if yu == yt {
		goto ex
	}
	aQ3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, yu)
	a = m.M
	yv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aQ4 = *(*int32)(unsafe.Add(a, uint32(yv)+4))
	aQ5 = m.G9
	aQ6 = m.G1
	XW = *(*int32)(unsafe.Add(a, uint32(aQ6)+uint32(_consts[203])))
	XX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aQ4 != aQ5 {
		goto ps
	}
	aQ7 = m.Env.PyDict_SetItem(m, yv, XW, XX)
	a = m.M
	XY = aQ7
pt:
	if XY < 0 {
		goto ex
	}
	yw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	XZ = *(*int32)(unsafe.Add(a, uint32(yw)))
	if 1073741823 < XZ {
		goto ey
	}
	X0 = XZ + -1
	*(*int32)(unsafe.Add(a, uint32(yw))) = X0
	if X0 != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, yw)
	a = m.M
ey:
	yx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yx
	jm = m.G1
	aQ9 = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[204])))
	aRa = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[72])))
	aRb = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[1])))
	aRc = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[205])))
	yy = Fn391(m, jm+657040, yx, aQ9, aRa, aRb, aRc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yy
	if yy == yx {
		goto ez
	}
	aRd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, yy)
	a = m.M
	yz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aRe = *(*int32)(unsafe.Add(a, uint32(yz)+4))
	aRf = m.G9
	aRg = m.G1
	X1 = *(*int32)(unsafe.Add(a, uint32(aRg)+uint32(_consts[206])))
	X2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aRe != aRf {
		goto pu
	}
	aRh = m.Env.PyDict_SetItem(m, yz, X1, X2)
	a = m.M
	X3 = aRh
pv:
	if X3 < 0 {
		goto ez
	}
	yA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	X4 = *(*int32)(unsafe.Add(a, uint32(yA)))
	if 1073741823 < X4 {
		goto eA
	}
	X5 = X4 + -1
	*(*int32)(unsafe.Add(a, uint32(yA))) = X5
	if X5 != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, yA)
	a = m.M
eA:
	yB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yB
	jn = m.G1
	aRj = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[207])))
	aRk = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[72])))
	aRl = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[1])))
	aRm = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[208])))
	yC = Fn391(m, jn+657056, yB, aRj, aRk, aRl, aRm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yC
	if yC == yB {
		goto eB
	}
	aRn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, yC)
	a = m.M
	aRo = m.G1
	aRp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yD = *(*int32)(unsafe.Add(a, uint32(aRo)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(aRp)+64)) = yD
	X6 = *(*int32)(unsafe.Add(a, uint32(yD)))
	if 1073741823 < X6 {
		goto pw
	}
	*(*int32)(unsafe.Add(a, uint32(yD))) = X6 + 1
pw:
	yE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aRq = *(*int32)(unsafe.Add(a, uint32(yE)+4))
	aRr = m.G9
	aRs = m.G1
	X7 = *(*int32)(unsafe.Add(a, uint32(aRs)+uint32(_consts[210])))
	X8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aRq != aRr {
		goto px
	}
	aRt = m.Env.PyDict_SetItem(m, yE, X7, X8)
	a = m.M
	X9 = aRt
py:
	if X9 < 0 {
		goto eB
	}
	yF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Ya = *(*int32)(unsafe.Add(a, uint32(yF)))
	if 1073741823 < Ya {
		goto eC
	}
	Yb = Ya + -1
	*(*int32)(unsafe.Add(a, uint32(yF))) = Yb
	if Yb != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, yF)
	a = m.M
eC:
	yG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yG
	jo = m.G1
	aRv = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[211])))
	aRw = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[72])))
	aRx = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[1])))
	aRy = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[212])))
	yH = Fn391(m, jo+657072, yG, aRv, aRw, aRx, aRy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yH
	if yH == yG {
		goto eD
	}
	aRz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, yH)
	a = m.M
	aRA = m.G1
	aRB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yI = *(*int32)(unsafe.Add(a, uint32(aRA)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aRB)+64)) = yI
	Yc = *(*int32)(unsafe.Add(a, uint32(yI)))
	if 1073741823 < Yc {
		goto pz
	}
	*(*int32)(unsafe.Add(a, uint32(yI))) = Yc + 1
pz:
	yJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aRC = *(*int32)(unsafe.Add(a, uint32(yJ)+4))
	aRD = m.G9
	aRE = m.G1
	Yd = *(*int32)(unsafe.Add(a, uint32(aRE)+uint32(_consts[213])))
	Ye = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aRC != aRD {
		goto pA
	}
	aRF = m.Env.PyDict_SetItem(m, yJ, Yd, Ye)
	a = m.M
	Yf = aRF
pB:
	if Yf < 0 {
		goto eD
	}
	yK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Yg = *(*int32)(unsafe.Add(a, uint32(yK)))
	if 1073741823 < Yg {
		goto eE
	}
	Yh = Yg + -1
	*(*int32)(unsafe.Add(a, uint32(yK))) = Yh
	if Yh != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, yK)
	a = m.M
eE:
	yL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yL
	jp = m.G1
	aRH = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[214])))
	aRI = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[72])))
	aRJ = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[1])))
	aRK = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[215])))
	yM = Fn391(m, jp+657088, yL, aRH, aRI, aRJ, aRK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yM
	if yM == yL {
		goto eF
	}
	aRL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, yM)
	a = m.M
	aRM = m.G1
	aRN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yN = *(*int32)(unsafe.Add(a, uint32(aRM)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aRN)+64)) = yN
	Yi = *(*int32)(unsafe.Add(a, uint32(yN)))
	if 1073741823 < Yi {
		goto pC
	}
	*(*int32)(unsafe.Add(a, uint32(yN))) = Yi + 1
pC:
	yO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aRO = *(*int32)(unsafe.Add(a, uint32(yO)+4))
	aRP = m.G9
	aRQ = m.G1
	Yj = *(*int32)(unsafe.Add(a, uint32(aRQ)+uint32(_consts[216])))
	Yk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aRO != aRP {
		goto pD
	}
	aRR = m.Env.PyDict_SetItem(m, yO, Yj, Yk)
	a = m.M
	Yl = aRR
pE:
	if Yl < 0 {
		goto eF
	}
	yP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Ym = *(*int32)(unsafe.Add(a, uint32(yP)))
	if 1073741823 < Ym {
		goto eG
	}
	Yn = Ym + -1
	*(*int32)(unsafe.Add(a, uint32(yP))) = Yn
	if Yn != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, yP)
	a = m.M
eG:
	yQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yQ
	jq = m.G1
	aRT = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[217])))
	aRU = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[72])))
	aRV = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[1])))
	aRW = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[218])))
	yR = Fn391(m, jq+657104, yQ, aRT, aRU, aRV, aRW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yR
	if yR == yQ {
		goto eH
	}
	aRX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, yR)
	a = m.M
	aRY = m.G1
	aRZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yS = *(*int32)(unsafe.Add(a, uint32(aRY)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aRZ)+64)) = yS
	Yo = *(*int32)(unsafe.Add(a, uint32(yS)))
	if 1073741823 < Yo {
		goto pF
	}
	*(*int32)(unsafe.Add(a, uint32(yS))) = Yo + 1
pF:
	yT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aR0 = *(*int32)(unsafe.Add(a, uint32(yT)+4))
	aR1 = m.G9
	aR2 = m.G1
	Yp = *(*int32)(unsafe.Add(a, uint32(aR2)+uint32(_consts[219])))
	Yq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aR0 != aR1 {
		goto pG
	}
	aR3 = m.Env.PyDict_SetItem(m, yT, Yp, Yq)
	a = m.M
	Yr = aR3
pH:
	if Yr < 0 {
		goto eH
	}
	yU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Ys = *(*int32)(unsafe.Add(a, uint32(yU)))
	if 1073741823 < Ys {
		goto eI
	}
	Yt = Ys + -1
	*(*int32)(unsafe.Add(a, uint32(yU))) = Yt
	if Yt != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, yU)
	a = m.M
eI:
	yV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yV
	jr = m.G1
	aR5 = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[220])))
	aR6 = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[72])))
	aR7 = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[1])))
	aR8 = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[221])))
	yW = Fn391(m, jr+657120, yV, aR5, aR6, aR7, aR8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yW
	if yW == yV {
		goto eJ
	}
	aR9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, yW)
	a = m.M
	aSa = m.G1
	aSb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yX = *(*int32)(unsafe.Add(a, uint32(aSa)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(aSb)+64)) = yX
	Yu = *(*int32)(unsafe.Add(a, uint32(yX)))
	if 1073741823 < Yu {
		goto pI
	}
	*(*int32)(unsafe.Add(a, uint32(yX))) = Yu + 1
pI:
	yY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aSc = *(*int32)(unsafe.Add(a, uint32(yY)+4))
	aSd = m.G9
	aSe = m.G1
	Yv = *(*int32)(unsafe.Add(a, uint32(aSe)+uint32(_consts[223])))
	Yw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aSc != aSd {
		goto pJ
	}
	aSf = m.Env.PyDict_SetItem(m, yY, Yv, Yw)
	a = m.M
	Yx = aSf
pK:
	if Yx < 0 {
		goto eJ
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Yy = *(*int32)(unsafe.Add(a, uint32(yZ)))
	if 1073741823 < Yy {
		goto eK
	}
	Yz = Yy + -1
	*(*int32)(unsafe.Add(a, uint32(yZ))) = Yz
	if Yz != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, yZ)
	a = m.M
eK:
	y0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y0
	js = m.G1
	aSh = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[224])))
	aSi = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[72])))
	aSj = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[1])))
	aSk = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[225])))
	y1 = Fn391(m, js+657136, y0, aSh, aSi, aSj, aSk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y1
	if y1 == y0 {
		goto eL
	}
	aSl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y1)
	a = m.M
	aSm = m.G1
	aSn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y2 = *(*int32)(unsafe.Add(a, uint32(aSm)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aSn)+64)) = y2
	YA = *(*int32)(unsafe.Add(a, uint32(y2)))
	if 1073741823 < YA {
		goto pL
	}
	*(*int32)(unsafe.Add(a, uint32(y2))) = YA + 1
pL:
	y3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aSo = *(*int32)(unsafe.Add(a, uint32(y3)+4))
	aSp = m.G9
	aSq = m.G1
	YB = *(*int32)(unsafe.Add(a, uint32(aSq)+uint32(_consts[226])))
	YC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aSo != aSp {
		goto pM
	}
	aSr = m.Env.PyDict_SetItem(m, y3, YB, YC)
	a = m.M
	YD = aSr
pN:
	if YD < 0 {
		goto eL
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	YE = *(*int32)(unsafe.Add(a, uint32(y4)))
	if 1073741823 < YE {
		goto eM
	}
	YF = YE + -1
	*(*int32)(unsafe.Add(a, uint32(y4))) = YF
	if YF != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, y4)
	a = m.M
eM:
	YG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = YG
	aSt = m.G1
	aSu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aSv = *(*int32)(unsafe.Add(a, uint32(aSt)+uint32(_consts[226])))
	y5 = m.Env.PyObject_GetItem(m, aSu, aSv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y5
	if y5 != 0 {
		y7 = y5
		goto pO
	}
	aSw = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aSx = *(*int32)(unsafe.Add(a, uint32(aSw)+uint32(_consts[226])))
	y6 = Fn383(m, aSx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y6
	if y6 == 0 {
		azl = YG
		goto eN
	}
	y7 = y6
pO:
	y8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aSy = *(*int32)(unsafe.Add(a, uint32(y8)+4))
	aSz = m.G9
	aSA = m.G1
	YH = *(*int32)(unsafe.Add(a, uint32(aSA)+uint32(_consts[227])))
	if aSy != aSz {
		goto pP
	}
	aSB = m.Env.PyDict_SetItem(m, y8, YH, y7)
	a = m.M
	YI = aSB
pQ:
	YJ = 0
	if YI < YJ {
		azl = YJ
		goto eN
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	YK = *(*int32)(unsafe.Add(a, uint32(y9)))
	if 1073741823 < YK {
		goto eO
	}
	YL = YK + -1
	*(*int32)(unsafe.Add(a, uint32(y9))) = YL
	if YL != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, y9)
	a = m.M
eO:
	za = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = za
	jt = m.G1
	aSD = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[228])))
	aSE = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[72])))
	aSF = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[1])))
	aSG = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[229])))
	zb = Fn391(m, jt+657152, za, aSD, aSE, aSF, aSG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zb
	if zb == za {
		goto eP
	}
	aSH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, zb)
	a = m.M
	aSI = m.G1
	aSJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	zc = *(*int32)(unsafe.Add(a, uint32(aSI)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aSJ)+64)) = zc
	YM = *(*int32)(unsafe.Add(a, uint32(zc)))
	if 1073741823 < YM {
		goto pR
	}
	*(*int32)(unsafe.Add(a, uint32(zc))) = YM + 1
pR:
	zd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aSK = *(*int32)(unsafe.Add(a, uint32(zd)+4))
	aSL = m.G9
	aSM = m.G1
	YN = *(*int32)(unsafe.Add(a, uint32(aSM)+uint32(_consts[230])))
	YO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aSK != aSL {
		goto pS
	}
	aSN = m.Env.PyDict_SetItem(m, zd, YN, YO)
	a = m.M
	YP = aSN
pT:
	if YP < 0 {
		goto eP
	}
	ze = *(*int32)(unsafe.Add(a, uint32(b)+44))
	YQ = *(*int32)(unsafe.Add(a, uint32(ze)))
	if 1073741823 < YQ {
		goto eQ
	}
	YR = YQ + -1
	*(*int32)(unsafe.Add(a, uint32(ze))) = YR
	if YR != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, ze)
	a = m.M
eQ:
	zf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zf
	ju = m.G1
	aSP = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[231])))
	aSQ = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[72])))
	aSR = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[1])))
	aSS = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[232])))
	zg = Fn391(m, ju+657168, zf, aSP, aSQ, aSR, aSS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zg
	if zg == zf {
		goto eR
	}
	aST = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, zg)
	a = m.M
	aSU = m.G1
	aSV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	zh = *(*int32)(unsafe.Add(a, uint32(aSU)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aSV)+64)) = zh
	YS = *(*int32)(unsafe.Add(a, uint32(zh)))
	if 1073741823 < YS {
		goto pU
	}
	*(*int32)(unsafe.Add(a, uint32(zh))) = YS + 1
pU:
	zi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aSW = *(*int32)(unsafe.Add(a, uint32(zi)+4))
	aSX = m.G9
	aSY = m.G1
	YT = *(*int32)(unsafe.Add(a, uint32(aSY)+uint32(_consts[233])))
	YU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aSW != aSX {
		goto pV
	}
	aSZ = m.Env.PyDict_SetItem(m, zi, YT, YU)
	a = m.M
	YV = aSZ
pW:
	if YV < 0 {
		goto eR
	}
	zj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	YW = *(*int32)(unsafe.Add(a, uint32(zj)))
	if 1073741823 < YW {
		goto eS
	}
	YX = YW + -1
	*(*int32)(unsafe.Add(a, uint32(zj))) = YX
	if YX != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, zj)
	a = m.M
eS:
	zk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zk
	jv = m.G1
	aS1 = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[234])))
	aS2 = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[72])))
	aS3 = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[1])))
	aS4 = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[235])))
	zl = Fn391(m, jv+657184, zk, aS1, aS2, aS3, aS4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zl
	if zl == zk {
		goto eT
	}
	aS5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, zl)
	a = m.M
	aS6 = m.G1
	aS7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	zm = *(*int32)(unsafe.Add(a, uint32(aS6)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aS7)+64)) = zm
	YY = *(*int32)(unsafe.Add(a, uint32(zm)))
	if 1073741823 < YY {
		goto pX
	}
	*(*int32)(unsafe.Add(a, uint32(zm))) = YY + 1
pX:
	zn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aS8 = *(*int32)(unsafe.Add(a, uint32(zn)+4))
	aS9 = m.G9
	aTa = m.G1
	YZ = *(*int32)(unsafe.Add(a, uint32(aTa)+uint32(_consts[236])))
	Y0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aS8 != aS9 {
		goto pY
	}
	aTb = m.Env.PyDict_SetItem(m, zn, YZ, Y0)
	a = m.M
	Y1 = aTb
pZ:
	if Y1 < 0 {
		goto eT
	}
	zo = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Y2 = *(*int32)(unsafe.Add(a, uint32(zo)))
	if 1073741823 < Y2 {
		goto eU
	}
	Y3 = Y2 + -1
	*(*int32)(unsafe.Add(a, uint32(zo))) = Y3
	if Y3 != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, zo)
	a = m.M
eU:
	Y4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y4
	aTd = m.G1
	aTe = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aTf = *(*int32)(unsafe.Add(a, uint32(aTd)+uint32(_consts[236])))
	zp = m.Env.PyObject_GetItem(m, aTe, aTf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zp
	if zp != 0 {
		zr = zp
		goto p0
	}
	aTg = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aTh = *(*int32)(unsafe.Add(a, uint32(aTg)+uint32(_consts[236])))
	zq = Fn383(m, aTh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zq
	if zq == 0 {
		azk = Y4
		goto eV
	}
	zr = zq
p0:
	zs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aTi = *(*int32)(unsafe.Add(a, uint32(zs)+4))
	aTj = m.G9
	aTk = m.G1
	Y5 = *(*int32)(unsafe.Add(a, uint32(aTk)+uint32(_consts[237])))
	if aTi != aTj {
		goto p1
	}
	aTl = m.Env.PyDict_SetItem(m, zs, Y5, zr)
	a = m.M
	Y6 = aTl
p2:
	Y7 = 0
	if Y6 < Y7 {
		azk = Y7
		goto eV
	}
	zt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Y8 = *(*int32)(unsafe.Add(a, uint32(zt)))
	if 1073741823 < Y8 {
		goto eW
	}
	Y9 = Y8 + -1
	*(*int32)(unsafe.Add(a, uint32(zt))) = Y9
	if Y9 != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, zt)
	a = m.M
eW:
	zu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zu
	jw = m.G1
	aTn = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[238])))
	aTo = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[72])))
	aTp = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[1])))
	aTq = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[239])))
	zv = Fn391(m, jw+657200, zu, aTn, aTo, aTp, aTq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zv
	if zv == zu {
		goto eX
	}
	aTr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, zv)
	a = m.M
	aTs = m.G1
	aTt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	zw = *(*int32)(unsafe.Add(a, uint32(aTs)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aTt)+64)) = zw
	Za = *(*int32)(unsafe.Add(a, uint32(zw)))
	if 1073741823 < Za {
		goto p3
	}
	*(*int32)(unsafe.Add(a, uint32(zw))) = Za + 1
p3:
	zx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aTu = *(*int32)(unsafe.Add(a, uint32(zx)+4))
	aTv = m.G9
	aTw = m.G1
	Zb = *(*int32)(unsafe.Add(a, uint32(aTw)+uint32(_consts[240])))
	Zc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aTu != aTv {
		goto p4
	}
	aTx = m.Env.PyDict_SetItem(m, zx, Zb, Zc)
	a = m.M
	Zd = aTx
p5:
	if Zd < 0 {
		goto eX
	}
	zy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Ze = *(*int32)(unsafe.Add(a, uint32(zy)))
	if 1073741823 < Ze {
		goto eY
	}
	Zf = Ze + -1
	*(*int32)(unsafe.Add(a, uint32(zy))) = Zf
	if Zf != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, zy)
	a = m.M
eY:
	zz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zz
	jx = m.G1
	aTz = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[241])))
	aTA = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[72])))
	aTB = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[1])))
	aTC = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[242])))
	zA = Fn391(m, jx+657216, zz, aTz, aTA, aTB, aTC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zA
	if zA == zz {
		goto eZ
	}
	aTD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, zA)
	a = m.M
	zB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aTE = *(*int32)(unsafe.Add(a, uint32(zB)+4))
	aTF = m.G9
	aTG = m.G1
	Zg = *(*int32)(unsafe.Add(a, uint32(aTG)+uint32(_consts[243])))
	Zh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aTE != aTF {
		goto p6
	}
	aTH = m.Env.PyDict_SetItem(m, zB, Zg, Zh)
	a = m.M
	Zi = aTH
p7:
	if Zi < 0 {
		goto eZ
	}
	zC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Zj = *(*int32)(unsafe.Add(a, uint32(zC)))
	if 1073741823 < Zj {
		goto e0
	}
	Zk = Zj + -1
	*(*int32)(unsafe.Add(a, uint32(zC))) = Zk
	if Zk != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, zC)
	a = m.M
e0:
	zD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zD
	jy = m.G1
	aTJ = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[244])))
	aTK = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[72])))
	aTL = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[1])))
	aTM = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[245])))
	zE = Fn391(m, jy+657232, zD, aTJ, aTK, aTL, aTM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zE
	if zE == zD {
		goto e1
	}
	aTN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, zE)
	a = m.M
	aTO = m.G1
	aTP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	zF = *(*int32)(unsafe.Add(a, uint32(aTO)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aTP)+64)) = zF
	Zl = *(*int32)(unsafe.Add(a, uint32(zF)))
	if 1073741823 < Zl {
		goto p8
	}
	*(*int32)(unsafe.Add(a, uint32(zF))) = Zl + 1
p8:
	zG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aTQ = *(*int32)(unsafe.Add(a, uint32(zG)+4))
	aTR = m.G9
	aTS = m.G1
	Zm = *(*int32)(unsafe.Add(a, uint32(aTS)+uint32(_consts[246])))
	Zn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aTQ != aTR {
		goto p9
	}
	aTT = m.Env.PyDict_SetItem(m, zG, Zm, Zn)
	a = m.M
	Zo = aTT
qa:
	if Zo < 0 {
		goto e1
	}
	zH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Zp = *(*int32)(unsafe.Add(a, uint32(zH)))
	if 1073741823 < Zp {
		goto e2
	}
	Zq = Zp + -1
	*(*int32)(unsafe.Add(a, uint32(zH))) = Zq
	if Zq != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, zH)
	a = m.M
e2:
	zI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zI
	jz = m.G1
	aTV = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[247])))
	aTW = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[72])))
	aTX = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[1])))
	aTY = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[248])))
	zJ = Fn391(m, jz+657248, zI, aTV, aTW, aTX, aTY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zJ
	if zJ == zI {
		goto e3
	}
	aTZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, zJ)
	a = m.M
	aT0 = m.G1
	aT1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	zK = *(*int32)(unsafe.Add(a, uint32(aT0)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aT1)+64)) = zK
	Zr = *(*int32)(unsafe.Add(a, uint32(zK)))
	if 1073741823 < Zr {
		goto qb
	}
	*(*int32)(unsafe.Add(a, uint32(zK))) = Zr + 1
qb:
	zL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aT2 = *(*int32)(unsafe.Add(a, uint32(zL)+4))
	aT3 = m.G9
	aT4 = m.G1
	Zs = *(*int32)(unsafe.Add(a, uint32(aT4)+uint32(_consts[249])))
	Zt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aT2 != aT3 {
		goto qc
	}
	aT5 = m.Env.PyDict_SetItem(m, zL, Zs, Zt)
	a = m.M
	Zu = aT5
qd:
	if Zu < 0 {
		goto e3
	}
	zM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Zv = *(*int32)(unsafe.Add(a, uint32(zM)))
	if 1073741823 < Zv {
		goto e4
	}
	Zw = Zv + -1
	*(*int32)(unsafe.Add(a, uint32(zM))) = Zw
	if Zw != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, zM)
	a = m.M
e4:
	zN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zN
	jA = m.G1
	aT7 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[250])))
	aT8 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[72])))
	aT9 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[1])))
	aUa = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[251])))
	zO = Fn391(m, jA+657264, zN, aT7, aT8, aT9, aUa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zO
	if zO == zN {
		goto e5
	}
	aUb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, zO)
	a = m.M
	aUc = m.G1
	aUd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	zP = *(*int32)(unsafe.Add(a, uint32(aUc)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aUd)+64)) = zP
	Zx = *(*int32)(unsafe.Add(a, uint32(zP)))
	if 1073741823 < Zx {
		goto qe
	}
	*(*int32)(unsafe.Add(a, uint32(zP))) = Zx + 1
qe:
	zQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aUe = *(*int32)(unsafe.Add(a, uint32(zQ)+4))
	aUf = m.G9
	aUg = m.G1
	Zy = *(*int32)(unsafe.Add(a, uint32(aUg)+uint32(_consts[252])))
	Zz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aUe != aUf {
		goto qf
	}
	aUh = m.Env.PyDict_SetItem(m, zQ, Zy, Zz)
	a = m.M
	ZA = aUh
qg:
	if ZA < 0 {
		goto e5
	}
	zR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ZB = *(*int32)(unsafe.Add(a, uint32(zR)))
	if 1073741823 < ZB {
		goto e6
	}
	ZC = ZB + -1
	*(*int32)(unsafe.Add(a, uint32(zR))) = ZC
	if ZC != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, zR)
	a = m.M
e6:
	zS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zS
	jB = m.G1
	aUj = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[253])))
	aUk = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[72])))
	aUl = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[1])))
	aUm = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[254])))
	zT = Fn391(m, jB+657280, zS, aUj, aUk, aUl, aUm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zT
	if zT == zS {
		goto e7
	}
	aUn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, zT)
	a = m.M
	aUo = m.G1
	aUp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	zU = *(*int32)(unsafe.Add(a, uint32(aUo)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aUp)+64)) = zU
	ZD = *(*int32)(unsafe.Add(a, uint32(zU)))
	if 1073741823 < ZD {
		goto qh
	}
	*(*int32)(unsafe.Add(a, uint32(zU))) = ZD + 1
qh:
	zV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aUq = *(*int32)(unsafe.Add(a, uint32(zV)+4))
	aUr = m.G9
	aUs = m.G1
	ZE = *(*int32)(unsafe.Add(a, uint32(aUs)+uint32(_consts[255])))
	ZF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aUq != aUr {
		goto qi
	}
	aUt = m.Env.PyDict_SetItem(m, zV, ZE, ZF)
	a = m.M
	ZG = aUt
qj:
	if ZG < 0 {
		goto e7
	}
	zW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ZH = *(*int32)(unsafe.Add(a, uint32(zW)))
	if 1073741823 < ZH {
		goto e8
	}
	ZI = ZH + -1
	*(*int32)(unsafe.Add(a, uint32(zW))) = ZI
	if ZI != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, zW)
	a = m.M
e8:
	zX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zX
	jC = m.G1
	aUv = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[256])))
	aUw = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[72])))
	aUx = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[1])))
	aUy = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[257])))
	zY = Fn391(m, jC+657296, zX, aUv, aUw, aUx, aUy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zY
	if zY == zX {
		goto e9
	}
	aUz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, zY)
	a = m.M
	aUA = m.G1
	aUB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	zZ = *(*int32)(unsafe.Add(a, uint32(aUA)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aUB)+64)) = zZ
	ZJ = *(*int32)(unsafe.Add(a, uint32(zZ)))
	if 1073741823 < ZJ {
		goto qk
	}
	*(*int32)(unsafe.Add(a, uint32(zZ))) = ZJ + 1
qk:
	z0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aUC = *(*int32)(unsafe.Add(a, uint32(z0)+4))
	aUD = m.G9
	aUE = m.G1
	ZK = *(*int32)(unsafe.Add(a, uint32(aUE)+uint32(_consts[258])))
	ZL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aUC != aUD {
		goto ql
	}
	aUF = m.Env.PyDict_SetItem(m, z0, ZK, ZL)
	a = m.M
	ZM = aUF
qm:
	if ZM < 0 {
		goto e9
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ZN = *(*int32)(unsafe.Add(a, uint32(z1)))
	if 1073741823 < ZN {
		goto fa
	}
	ZO = ZN + -1
	*(*int32)(unsafe.Add(a, uint32(z1))) = ZO
	if ZO != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, z1)
	a = m.M
fa:
	z2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z2
	jD = m.G1
	aUH = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[259])))
	aUI = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[72])))
	aUJ = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[1])))
	aUK = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[260])))
	z3 = Fn391(m, jD+657312, z2, aUH, aUI, aUJ, aUK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z3
	if z3 == z2 {
		goto fb
	}
	aUL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z3)
	a = m.M
	aUM = m.G1
	aUN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	z4 = *(*int32)(unsafe.Add(a, uint32(aUM)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aUN)+64)) = z4
	ZP = *(*int32)(unsafe.Add(a, uint32(z4)))
	if 1073741823 < ZP {
		goto qn
	}
	*(*int32)(unsafe.Add(a, uint32(z4))) = ZP + 1
qn:
	z5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aUO = *(*int32)(unsafe.Add(a, uint32(z5)+4))
	aUP = m.G9
	aUQ = m.G1
	ZQ = *(*int32)(unsafe.Add(a, uint32(aUQ)+uint32(_consts[261])))
	ZR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aUO != aUP {
		goto qo
	}
	aUR = m.Env.PyDict_SetItem(m, z5, ZQ, ZR)
	a = m.M
	ZS = aUR
qp:
	if ZS < 0 {
		goto fb
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ZT = *(*int32)(unsafe.Add(a, uint32(z6)))
	if 1073741823 < ZT {
		goto fc
	}
	ZU = ZT + -1
	*(*int32)(unsafe.Add(a, uint32(z6))) = ZU
	if ZU != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, z6)
	a = m.M
fc:
	z7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z7
	jE = m.G1
	aUT = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[262])))
	aUU = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[72])))
	aUV = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[1])))
	aUW = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[263])))
	z8 = Fn391(m, jE+657328, z7, aUT, aUU, aUV, aUW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z8
	if z8 == z7 {
		goto fd
	}
	aUX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z8)
	a = m.M
	aUY = m.G1
	aUZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	z9 = *(*int32)(unsafe.Add(a, uint32(aUY)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aUZ)+64)) = z9
	ZV = *(*int32)(unsafe.Add(a, uint32(z9)))
	if 1073741823 < ZV {
		goto qq
	}
	*(*int32)(unsafe.Add(a, uint32(z9))) = ZV + 1
qq:
	Aa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aU0 = *(*int32)(unsafe.Add(a, uint32(Aa)+4))
	aU1 = m.G9
	aU2 = m.G1
	ZW = *(*int32)(unsafe.Add(a, uint32(aU2)+uint32(_consts[264])))
	ZX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aU0 != aU1 {
		goto qr
	}
	aU3 = m.Env.PyDict_SetItem(m, Aa, ZW, ZX)
	a = m.M
	ZY = aU3
qs:
	if ZY < 0 {
		goto fd
	}
	Ab = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ZZ = *(*int32)(unsafe.Add(a, uint32(Ab)))
	if 1073741823 < ZZ {
		goto fe
	}
	Z0 = ZZ + -1
	*(*int32)(unsafe.Add(a, uint32(Ab))) = Z0
	if Z0 != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, Ab)
	a = m.M
fe:
	Ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ac
	jF = m.G1
	aU5 = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[265])))
	aU6 = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[72])))
	aU7 = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[1])))
	aU8 = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[266])))
	Ad = Fn391(m, jF+657344, Ac, aU5, aU6, aU7, aU8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ad
	if Ad == Ac {
		goto ff
	}
	aU9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Ad)
	a = m.M
	aVa = m.G1
	aVb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Ae = *(*int32)(unsafe.Add(a, uint32(aVa)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aVb)+64)) = Ae
	Z1 = *(*int32)(unsafe.Add(a, uint32(Ae)))
	if 1073741823 < Z1 {
		goto qt
	}
	*(*int32)(unsafe.Add(a, uint32(Ae))) = Z1 + 1
qt:
	Af = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aVc = *(*int32)(unsafe.Add(a, uint32(Af)+4))
	aVd = m.G9
	aVe = m.G1
	Z2 = *(*int32)(unsafe.Add(a, uint32(aVe)+uint32(_consts[267])))
	Z3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aVc != aVd {
		goto qu
	}
	aVf = m.Env.PyDict_SetItem(m, Af, Z2, Z3)
	a = m.M
	Z4 = aVf
qv:
	if Z4 < 0 {
		goto ff
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Z5 = *(*int32)(unsafe.Add(a, uint32(Ag)))
	if 1073741823 < Z5 {
		goto fg
	}
	Z6 = Z5 + -1
	*(*int32)(unsafe.Add(a, uint32(Ag))) = Z6
	if Z6 != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, Ag)
	a = m.M
fg:
	Ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ah
	jG = m.G1
	aVh = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[268])))
	aVi = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[72])))
	aVj = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[1])))
	aVk = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[269])))
	Ai = Fn391(m, jG+657360, Ah, aVh, aVi, aVj, aVk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ai
	if Ai == Ah {
		goto fh
	}
	aVl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Ai)
	a = m.M
	Aj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aVm = *(*int32)(unsafe.Add(a, uint32(Aj)+4))
	aVn = m.G9
	aVo = m.G1
	Z7 = *(*int32)(unsafe.Add(a, uint32(aVo)+uint32(_consts[270])))
	Z8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aVm != aVn {
		goto qw
	}
	aVp = m.Env.PyDict_SetItem(m, Aj, Z7, Z8)
	a = m.M
	Z9 = aVp
qx:
	if Z9 < 0 {
		goto fh
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aaa = *(*int32)(unsafe.Add(a, uint32(Ak)))
	if 1073741823 < aaa {
		goto fi
	}
	aab = aaa + -1
	*(*int32)(unsafe.Add(a, uint32(Ak))) = aab
	if aab != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, Ak)
	a = m.M
fi:
	Al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Al
	jH = m.G1
	aVr = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[271])))
	aVs = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[72])))
	aVt = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[1])))
	aVu = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[272])))
	Am = Fn391(m, jH+657376, Al, aVr, aVs, aVt, aVu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Am
	if Am == Al {
		goto fj
	}
	aVv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Am)
	a = m.M
	An = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aVw = *(*int32)(unsafe.Add(a, uint32(An)+4))
	aVx = m.G9
	aVy = m.G1
	aac = *(*int32)(unsafe.Add(a, uint32(aVy)+uint32(_consts[273])))
	aad = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aVw != aVx {
		goto qy
	}
	aVz = m.Env.PyDict_SetItem(m, An, aac, aad)
	a = m.M
	aae = aVz
qz:
	if aae < 0 {
		goto fj
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aaf = *(*int32)(unsafe.Add(a, uint32(Ao)))
	if 1073741823 < aaf {
		goto fk
	}
	aag = aaf + -1
	*(*int32)(unsafe.Add(a, uint32(Ao))) = aag
	if aag != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, Ao)
	a = m.M
fk:
	aah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aah
	aVB = m.G1
	aVC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aVD = *(*int32)(unsafe.Add(a, uint32(aVB)+uint32(_consts[273])))
	Ap = m.Env.PyObject_GetItem(m, aVC, aVD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ap
	if Ap != 0 {
		Ar = Ap
		goto qA
	}
	aVE = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aVF = *(*int32)(unsafe.Add(a, uint32(aVE)+uint32(_consts[273])))
	Aq = Fn383(m, aVF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Aq
	if Aq == 0 {
		azj = aah
		goto fl
	}
	Ar = Aq
qA:
	As = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aVG = *(*int32)(unsafe.Add(a, uint32(As)+4))
	aVH = m.G9
	aVI = m.G1
	aai = *(*int32)(unsafe.Add(a, uint32(aVI)+uint32(_consts[274])))
	if aVG != aVH {
		goto qB
	}
	aVJ = m.Env.PyDict_SetItem(m, As, aai, Ar)
	a = m.M
	aaj = aVJ
qC:
	aak = 0
	if aaj < aak {
		azj = aak
		goto fl
	}
	At = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aal = *(*int32)(unsafe.Add(a, uint32(At)))
	if 1073741823 < aal {
		goto fm
	}
	aam = aal + -1
	*(*int32)(unsafe.Add(a, uint32(At))) = aam
	if aam != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, At)
	a = m.M
fm:
	Au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Au
	jI = m.G1
	aVL = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[275])))
	aVM = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[72])))
	aVN = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[1])))
	aVO = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[276])))
	fK = Fn391(m, jI+657392, Au, aVL, aVM, aVN, aVO)
	a = m.M
	if fK == Au {
		goto ae
	}
	aVP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fK
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aVQ = m.G1
	aVR = *(*int32)(unsafe.Add(a, uint32(aVQ)+uint32(_consts[277])))
	aan = Fn400(m, aVR, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aan
	aao = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < aao {
		r2 = aan
		goto qD
	}
	aap = aao + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = aap
	if aap != 0 {
		goto qE
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
qE:
	aVS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r2 = aVS
qD:
	if r2 == 0 {
		goto ae
	}
	Av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aVT = *(*int32)(unsafe.Add(a, uint32(Av)+4))
	aVU = m.G9
	aVV = m.G1
	aaq = *(*int32)(unsafe.Add(a, uint32(aVV)+uint32(_consts[278])))
	if aVT != aVU {
		goto qF
	}
	aVW = m.Env.PyDict_SetItem(m, Av, aaq, r2)
	a = m.M
	aar = aVW
qG:
	if aar < 0 {
		goto ae
	}
	Aw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aas = *(*int32)(unsafe.Add(a, uint32(Aw)))
	if 1073741823 < aas {
		goto fn
	}
	aat = aas + -1
	*(*int32)(unsafe.Add(a, uint32(Aw))) = aat
	if aat != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, Aw)
	a = m.M
fn:
	Ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ax
	jJ = m.G1
	aVY = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[279])))
	aVZ = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[72])))
	aV0 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[1])))
	aV1 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[280])))
	fL = Fn391(m, jJ+657408, Ax, aVY, aVZ, aV0, aV1)
	a = m.M
	if fL == Ax {
		goto af
	}
	aV2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fL
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aV3 = m.G1
	aV4 = *(*int32)(unsafe.Add(a, uint32(aV3)+uint32(_consts[277])))
	aau = Fn400(m, aV4, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aau
	aav = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < aav {
		r3 = aau
		goto qH
	}
	aaw = aav + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = aaw
	if aaw != 0 {
		goto qI
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
qI:
	aV5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r3 = aV5
qH:
	if r3 == 0 {
		goto af
	}
	Ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aV6 = *(*int32)(unsafe.Add(a, uint32(Ay)+4))
	aV7 = m.G9
	aV8 = m.G1
	aax = *(*int32)(unsafe.Add(a, uint32(aV8)+uint32(_consts[281])))
	if aV6 != aV7 {
		goto qJ
	}
	aV9 = m.Env.PyDict_SetItem(m, Ay, aax, r3)
	a = m.M
	aay = aV9
qK:
	if aay < 0 {
		goto af
	}
	Az = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aaz = *(*int32)(unsafe.Add(a, uint32(Az)))
	if 1073741823 < aaz {
		goto fo
	}
	aaA = aaz + -1
	*(*int32)(unsafe.Add(a, uint32(Az))) = aaA
	if aaA != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, Az)
	a = m.M
fo:
	AA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = AA
	jK = m.G1
	aWb = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[282])))
	aWc = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[72])))
	aWd = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[1])))
	aWe = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[283])))
	AB = Fn391(m, jK+657424, AA, aWb, aWc, aWd, aWe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = AB
	if AB == AA {
		goto fp
	}
	aWf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, AB)
	a = m.M
	AC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aWg = *(*int32)(unsafe.Add(a, uint32(AC)+4))
	aWh = m.G9
	aWi = m.G1
	aaB = *(*int32)(unsafe.Add(a, uint32(aWi)+uint32(_consts[284])))
	aaC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aWg != aWh {
		goto qL
	}
	aWj = m.Env.PyDict_SetItem(m, AC, aaB, aaC)
	a = m.M
	aaD = aWj
qM:
	if aaD < 0 {
		goto fp
	}
	AD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aaE = *(*int32)(unsafe.Add(a, uint32(AD)))
	if 1073741823 < aaE {
		goto fq
	}
	aaF = aaE + -1
	*(*int32)(unsafe.Add(a, uint32(AD))) = aaF
	if aaF != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, AD)
	a = m.M
fq:
	AE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = AE
	jL = m.G1
	aWl = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[285])))
	aWm = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[72])))
	aWn = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[1])))
	aWo = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[286])))
	AF = Fn391(m, jL+657440, AE, aWl, aWm, aWn, aWo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = AF
	if AF == AE {
		goto fr
	}
	aWp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, AF)
	a = m.M
	AG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aWq = *(*int32)(unsafe.Add(a, uint32(AG)+4))
	aWr = m.G9
	aWs = m.G1
	aaG = *(*int32)(unsafe.Add(a, uint32(aWs)+uint32(_consts[287])))
	aaH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aWq != aWr {
		goto qN
	}
	aWt = m.Env.PyDict_SetItem(m, AG, aaG, aaH)
	a = m.M
	aaI = aWt
qO:
	if aaI < 0 {
		goto fr
	}
	AH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aaJ = *(*int32)(unsafe.Add(a, uint32(AH)))
	if 1073741823 < aaJ {
		goto fs
	}
	aaK = aaJ + -1
	*(*int32)(unsafe.Add(a, uint32(AH))) = aaK
	if aaK != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, AH)
	a = m.M
fs:
	AI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = AI
	jM = m.G1
	aWv = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[288])))
	aWw = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[72])))
	aWx = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[1])))
	aWy = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[289])))
	AJ = Fn391(m, jM+657456, AI, aWv, aWw, aWx, aWy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = AJ
	if AJ == AI {
		goto ft
	}
	aWz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, AJ)
	a = m.M
	AK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aWA = *(*int32)(unsafe.Add(a, uint32(AK)+4))
	aWB = m.G9
	aWC = m.G1
	aaL = *(*int32)(unsafe.Add(a, uint32(aWC)+uint32(_consts[290])))
	aaM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aWA != aWB {
		goto qP
	}
	aWD = m.Env.PyDict_SetItem(m, AK, aaL, aaM)
	a = m.M
	aaN = aWD
qQ:
	if aaN < 0 {
		goto ft
	}
	AL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aaO = *(*int32)(unsafe.Add(a, uint32(AL)))
	if 1073741823 < aaO {
		goto fu
	}
	aaP = aaO + -1
	*(*int32)(unsafe.Add(a, uint32(AL))) = aaP
	if aaP != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, AL)
	a = m.M
fu:
	AM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = AM
	jN = m.G1
	aWF = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[291])))
	aWG = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[72])))
	aWH = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[1])))
	aWI = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[292])))
	AN = Fn391(m, jN+657472, AM, aWF, aWG, aWH, aWI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = AN
	if AN == AM {
		goto fv
	}
	aWJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, AN)
	a = m.M
	AO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aWK = *(*int32)(unsafe.Add(a, uint32(AO)+4))
	aWL = m.G9
	aWM = m.G1
	aaQ = *(*int32)(unsafe.Add(a, uint32(aWM)+uint32(_consts[293])))
	aaR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aWK != aWL {
		goto qR
	}
	aWN = m.Env.PyDict_SetItem(m, AO, aaQ, aaR)
	a = m.M
	aaS = aWN
qS:
	if aaS < 0 {
		goto fv
	}
	AP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aaT = *(*int32)(unsafe.Add(a, uint32(AP)))
	if 1073741823 < aaT {
		goto fw
	}
	aaU = aaT + -1
	*(*int32)(unsafe.Add(a, uint32(AP))) = aaU
	if aaU != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, AP)
	a = m.M
fw:
	AQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = AQ
	jO = m.G1
	aWP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[294])))
	aWQ = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[72])))
	aWR = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[1])))
	aWS = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[295])))
	AR = Fn391(m, jO+657488, AQ, aWP, aWQ, aWR, aWS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = AR
	if AR == AQ {
		goto fx
	}
	aWT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, AR)
	a = m.M
	AS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aWU = *(*int32)(unsafe.Add(a, uint32(AS)+4))
	aWV = m.G9
	aWW = m.G1
	aaV = *(*int32)(unsafe.Add(a, uint32(aWW)+uint32(_consts[296])))
	aaW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aWU != aWV {
		goto qT
	}
	aWX = m.Env.PyDict_SetItem(m, AS, aaV, aaW)
	a = m.M
	aaX = aWX
qU:
	if aaX < 0 {
		goto fx
	}
	AT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aaY = *(*int32)(unsafe.Add(a, uint32(AT)))
	if 1073741823 < aaY {
		goto fy
	}
	aaZ = aaY + -1
	*(*int32)(unsafe.Add(a, uint32(AT))) = aaZ
	if aaZ != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, AT)
	a = m.M
fy:
	AU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = AU
	jP = m.G1
	aWZ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[297])))
	aW0 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[72])))
	aW1 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[1])))
	aW2 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[298])))
	AV = Fn391(m, jP+657504, AU, aWZ, aW0, aW1, aW2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = AV
	if AV == AU {
		goto fz
	}
	aW3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, AV)
	a = m.M
	AW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aW4 = *(*int32)(unsafe.Add(a, uint32(AW)+4))
	aW5 = m.G9
	aW6 = m.G1
	aa0 = *(*int32)(unsafe.Add(a, uint32(aW6)+uint32(_consts[299])))
	aa1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aW4 != aW5 {
		goto qV
	}
	aW7 = m.Env.PyDict_SetItem(m, AW, aa0, aa1)
	a = m.M
	aa2 = aW7
qW:
	if aa2 < 0 {
		goto fz
	}
	AX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aa3 = *(*int32)(unsafe.Add(a, uint32(AX)))
	if 1073741823 < aa3 {
		goto fA
	}
	aa4 = aa3 + -1
	*(*int32)(unsafe.Add(a, uint32(AX))) = aa4
	if aa4 != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, AX)
	a = m.M
fA:
	AY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = AY
	jQ = m.G1
	aW9 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[300])))
	aXa = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[72])))
	aXb = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[1])))
	aXc = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[301])))
	AZ = Fn391(m, jQ+657520, AY, aW9, aXa, aXb, aXc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = AZ
	if AZ == AY {
		goto fB
	}
	aXd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, AZ)
	a = m.M
	A0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aXe = *(*int32)(unsafe.Add(a, uint32(A0)+4))
	aXf = m.G9
	aXg = m.G1
	aa5 = *(*int32)(unsafe.Add(a, uint32(aXg)+uint32(_consts[302])))
	aa6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aXe != aXf {
		goto qX
	}
	aXh = m.Env.PyDict_SetItem(m, A0, aa5, aa6)
	a = m.M
	aa7 = aXh
qY:
	if aa7 < 0 {
		goto fB
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aa8 = *(*int32)(unsafe.Add(a, uint32(A1)))
	if 1073741823 < aa8 {
		goto fC
	}
	aa9 = aa8 + -1
	*(*int32)(unsafe.Add(a, uint32(A1))) = aa9
	if aa9 != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, A1)
	a = m.M
fC:
	A2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A2
	jR = m.G1
	aXj = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[303])))
	aXk = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[72])))
	aXl = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[1])))
	aXm = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[304])))
	A3 = Fn391(m, jR+657536, A2, aXj, aXk, aXl, aXm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A3
	if A3 == A2 {
		goto fD
	}
	aXn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A3)
	a = m.M
	A4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aXo = *(*int32)(unsafe.Add(a, uint32(A4)+4))
	aXp = m.G9
	aXq = m.G1
	aba = *(*int32)(unsafe.Add(a, uint32(aXq)+uint32(_consts[305])))
	abb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aXo != aXp {
		goto qZ
	}
	aXr = m.Env.PyDict_SetItem(m, A4, aba, abb)
	a = m.M
	abc = aXr
q0:
	if abc < 0 {
		goto fD
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	abd = *(*int32)(unsafe.Add(a, uint32(A5)))
	if 1073741823 < abd {
		goto fE
	}
	abe = abd + -1
	*(*int32)(unsafe.Add(a, uint32(A5))) = abe
	if abe != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, A5)
	a = m.M
fE:
	A6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A6
	jS = m.G1
	aXt = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[306])))
	aXu = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[72])))
	aXv = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[1])))
	aXw = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[307])))
	A7 = Fn391(m, jS+657552, A6, aXt, aXu, aXv, aXw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A7
	if A7 == A6 {
		goto fF
	}
	aXx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A7)
	a = m.M
	A8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aXy = *(*int32)(unsafe.Add(a, uint32(A8)+4))
	aXz = m.G9
	aXA = m.G1
	abf = *(*int32)(unsafe.Add(a, uint32(aXA)+uint32(_consts[308])))
	abg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aXy != aXz {
		goto q1
	}
	aXB = m.Env.PyDict_SetItem(m, A8, abf, abg)
	a = m.M
	abh = aXB
q2:
	if abh < 0 {
		goto fF
	}
	A9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	abi = *(*int32)(unsafe.Add(a, uint32(A9)))
	if 1073741823 < abi {
		goto fG
	}
	abj = abi + -1
	*(*int32)(unsafe.Add(a, uint32(A9))) = abj
	if abj != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, A9)
	a = m.M
fG:
	Ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ba
	jT = m.G1
	aXD = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[309])))
	aXE = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[72])))
	aXF = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[1])))
	aXG = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[310])))
	Bb = Fn391(m, jT+657568, Ba, aXD, aXE, aXF, aXG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Bb
	if Bb == Ba {
		goto fH
	}
	aXH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Bb)
	a = m.M
	Bc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aXI = *(*int32)(unsafe.Add(a, uint32(Bc)+4))
	aXJ = m.G9
	aXK = m.G1
	abk = *(*int32)(unsafe.Add(a, uint32(aXK)+uint32(_consts[311])))
	abl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aXI != aXJ {
		goto q3
	}
	aXL = m.Env.PyDict_SetItem(m, Bc, abk, abl)
	a = m.M
	abm = aXL
q4:
	if abm < 0 {
		goto fH
	}
	Bd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	abn = *(*int32)(unsafe.Add(a, uint32(Bd)))
	if 1073741823 < abn {
		goto fI
	}
	abo = abn + -1
	*(*int32)(unsafe.Add(a, uint32(Bd))) = abo
	if abo != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, Bd)
	a = m.M
fI:
	Be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Be
	jU = m.G1
	aXN = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[312])))
	aXO = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[72])))
	aXP = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[1])))
	aXQ = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[313])))
	Bf = Fn391(m, jU+657584, Be, aXN, aXO, aXP, aXQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Bf
	if Bf == Be {
		goto fJ
	}
	aXR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Bf)
	a = m.M
	Bg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aXS = *(*int32)(unsafe.Add(a, uint32(Bg)+4))
	aXT = m.G9
	aXU = m.G1
	abp = *(*int32)(unsafe.Add(a, uint32(aXU)+uint32(_consts[314])))
	abq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aXS != aXT {
		goto q5
	}
	aXV = m.Env.PyDict_SetItem(m, Bg, abp, abq)
	a = m.M
	abr = aXV
q6:
	if abr < 0 {
		goto fJ
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	abs = *(*int32)(unsafe.Add(a, uint32(Bh)))
	if 1073741823 < abs {
		goto fK
	}
	abt = abs + -1
	*(*int32)(unsafe.Add(a, uint32(Bh))) = abt
	if abt != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, Bh)
	a = m.M
fK:
	Bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Bi
	jV = m.G1
	aXX = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[315])))
	aXY = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[72])))
	aXZ = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[1])))
	aX0 = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[316])))
	Bj = Fn391(m, jV+657600, Bi, aXX, aXY, aXZ, aX0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Bj
	if Bj == Bi {
		goto fL
	}
	aX1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Bj)
	a = m.M
	Bk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aX2 = *(*int32)(unsafe.Add(a, uint32(Bk)+4))
	aX3 = m.G9
	aX4 = m.G1
	abu = *(*int32)(unsafe.Add(a, uint32(aX4)+uint32(_consts[317])))
	abv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aX2 != aX3 {
		goto q7
	}
	aX5 = m.Env.PyDict_SetItem(m, Bk, abu, abv)
	a = m.M
	abw = aX5
q8:
	if abw < 0 {
		goto fL
	}
	Bl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	abx = *(*int32)(unsafe.Add(a, uint32(Bl)))
	if 1073741823 < abx {
		goto fM
	}
	aby = abx + -1
	*(*int32)(unsafe.Add(a, uint32(Bl))) = aby
	if aby != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, Bl)
	a = m.M
fM:
	abz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = abz
	abA = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = abA
	if abA == abz {
		goto fN
	}
	aX7 = m.G1
	aX8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aX9 = *(*int32)(unsafe.Add(a, uint32(aX7)+uint32(_consts[296])))
	abB = m.Env.PyObject_GetItem(m, aX8, aX9)
	a = m.M
	if abB != 0 {
		fM = abB
		goto q9
	}
	aYa = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aYb = *(*int32)(unsafe.Add(a, uint32(aYa)+uint32(_consts[296])))
	abC = Fn383(m, aYb)
	a = m.M
	if abC == 0 {
		goto fN
	}
	fM = abC
q9:
	aYc = m.G1
	aYd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aYe = *(*int32)(unsafe.Add(a, uint32(aYc)+uint32(_consts[35])))
	aYf = m.Env.PyDict_SetItem(m, aYd, aYe, fM)
	a = m.M
	if 0 <= aYf {
		goto ra
	}
	an = fM
n:
	sR = 0
	c = o
	j = 1872
	d = an
	e = sR
	f = sR
	g = sR
	h = sR
	i = p
	k = l
	goto a
oR:
	aOu = m.Env.PyObject_SetItem(m, xq, WC, WD)
	a = m.M
	WE = aOu
	goto oS
d5:
	qz = 0
	c = o
	j = 762
	d = qz
	e = qz
	f = qz
	g = qz
	h = qz
	i = p
	k = l
	goto a
oT:
	aOE = m.Env.PyObject_SetItem(m, xu, WH, WI)
	a = m.M
	WJ = aOE
	goto oU
d7:
	qy = 0
	c = o
	j = 777
	d = qy
	e = qy
	f = qy
	g = qy
	h = qy
	i = p
	k = l
	goto a
oV:
	aOO = m.Env.PyObject_SetItem(m, xy, WM, WN)
	a = m.M
	WO = aOO
	goto oW
d9:
	qx = 0
	c = o
	j = 790
	d = qx
	e = qx
	f = qx
	g = qx
	h = qx
	i = p
	k = l
	goto a
oY:
	aO0 = m.Env.PyObject_SetItem(m, xD, WS, WT)
	a = m.M
	WU = aO0
	goto oZ
eb:
	qw = 0
	c = o
	j = 822
	d = qw
	e = qw
	f = qw
	g = qw
	h = qw
	i = p
	k = l
	goto a
o0:
	aPa = m.Env.PyObject_SetItem(m, xH, WX, WY)
	a = m.M
	WZ = aPa
	goto o1
ed:
	qv = 0
	c = o
	j = 855
	d = qv
	e = qv
	f = qv
	g = qv
	h = qv
	i = p
	k = l
	goto a
o2:
	aPk = m.Env.PyObject_SetItem(m, xL, W2, W3)
	a = m.M
	W4 = aPk
	goto o3
ef:
	qu = 0
	c = o
	j = 862
	d = qu
	e = qu
	f = qu
	g = qu
	h = qu
	i = p
	k = l
	goto a
o4:
	aPu = m.Env.PyObject_SetItem(m, xP, W7, W8)
	a = m.M
	W9 = aPu
	goto o5
eh:
	qt = 0
	c = o
	j = 926
	d = qt
	e = qt
	f = qt
	g = qt
	h = qt
	i = p
	k = l
	goto a
o7:
	aPG = m.Env.PyObject_SetItem(m, xU, Xd, Xe)
	a = m.M
	Xf = aPG
	goto o8
ej:
	qs = 0
	c = o
	j = 934
	d = qs
	e = qs
	f = qs
	g = qs
	h = qs
	i = p
	k = l
	goto a
pa:
	aPS = m.Env.PyObject_SetItem(m, xZ, Xj, Xk)
	a = m.M
	Xl = aPS
	goto pb
el:
	qr = 0
	c = o
	j = 943
	d = qr
	e = qr
	f = qr
	g = qr
	h = qr
	i = p
	k = l
	goto a
pd:
	aP4 = m.Env.PyObject_SetItem(m, x4, Xp, Xq)
	a = m.M
	Xr = aP4
	goto pe
en:
	qq = 0
	c = o
	j = 952
	d = qq
	e = qq
	f = qq
	g = qq
	h = qq
	i = p
	k = l
	goto a
pg:
	aQg = m.Env.PyObject_SetItem(m, x9, Xv, Xw)
	a = m.M
	Xx = aQg
	goto ph
ep:
	qp = 0
	c = o
	j = 961
	d = qp
	e = qp
	f = qp
	g = qp
	h = qp
	i = p
	k = l
	goto a
pj:
	aQs = m.Env.PyObject_SetItem(m, ye, XB, XC)
	a = m.M
	XD = aQs
	goto pk
er:
	qo = 0
	c = o
	j = 970
	d = qo
	e = qo
	f = qo
	g = qo
	h = qo
	i = p
	k = l
	goto a
pm:
	aQE = m.Env.PyObject_SetItem(m, yj, XH, XI)
	a = m.M
	XJ = aQE
	goto pn
et:
	qn = 0
	c = o
	j = 988
	d = qn
	e = qn
	f = qn
	g = qn
	h = qn
	i = p
	k = l
	goto a
po:
	aQO = m.Env.PyObject_SetItem(m, yn, XM, XN)
	a = m.M
	XO = aQO
	goto pp
ev:
	qm = 0
	c = o
	j = 1014
	d = qm
	e = qm
	f = qm
	g = qm
	h = qm
	i = p
	k = l
	goto a
pq:
	aQY = m.Env.PyObject_SetItem(m, yr, XR, XS)
	a = m.M
	XT = aQY
	goto pr
ex:
	ql = 0
	c = o
	j = 1021
	d = ql
	e = ql
	f = ql
	g = ql
	h = ql
	i = p
	k = l
	goto a
ps:
	aQ8 = m.Env.PyObject_SetItem(m, yv, XW, XX)
	a = m.M
	XY = aQ8
	goto pt
ez:
	qk = 0
	c = o
	j = 1071
	d = qk
	e = qk
	f = qk
	g = qk
	h = qk
	i = p
	k = l
	goto a
pu:
	aRi = m.Env.PyObject_SetItem(m, yz, X1, X2)
	a = m.M
	X3 = aRi
	goto pv
eB:
	qj = 0
	c = o
	j = 1076
	d = qj
	e = qj
	f = qj
	g = qj
	h = qj
	i = p
	k = l
	goto a
px:
	aRu = m.Env.PyObject_SetItem(m, yE, X7, X8)
	a = m.M
	X9 = aRu
	goto py
eD:
	qi = 0
	c = o
	j = 1128
	d = qi
	e = qi
	f = qi
	g = qi
	h = qi
	i = p
	k = l
	goto a
pA:
	aRG = m.Env.PyObject_SetItem(m, yJ, Yd, Ye)
	a = m.M
	Yf = aRG
	goto pB
eF:
	qh = 0
	c = o
	j = 1137
	d = qh
	e = qh
	f = qh
	g = qh
	h = qh
	i = p
	k = l
	goto a
pD:
	aRS = m.Env.PyObject_SetItem(m, yO, Yj, Yk)
	a = m.M
	Yl = aRS
	goto pE
eH:
	qg = 0
	c = o
	j = 1159
	d = qg
	e = qg
	f = qg
	g = qg
	h = qg
	i = p
	k = l
	goto a
pG:
	aR4 = m.Env.PyObject_SetItem(m, yT, Yp, Yq)
	a = m.M
	Yr = aR4
	goto pH
eJ:
	qf = 0
	c = o
	j = 1180
	d = qf
	e = qf
	f = qf
	g = qf
	h = qf
	i = p
	k = l
	goto a
pJ:
	aSg = m.Env.PyObject_SetItem(m, yY, Yv, Yw)
	a = m.M
	Yx = aSg
	goto pK
eL:
	qe = 0
	c = o
	j = 1202
	d = qe
	e = qe
	f = qe
	g = qe
	h = qe
	i = p
	k = l
	goto a
pM:
	aSs = m.Env.PyObject_SetItem(m, y3, YB, YC)
	a = m.M
	YD = aSs
	goto pN
eN:
	ao = 1288
	ap = azl
	aq = l
	goto m
pP:
	aSC = m.Env.PyObject_SetItem(m, y8, YH, y7)
	a = m.M
	YI = aSC
	goto pQ
eP:
	qd = 0
	c = o
	j = 1290
	d = qd
	e = qd
	f = qd
	g = qd
	h = qd
	i = p
	k = l
	goto a
pS:
	aSO = m.Env.PyObject_SetItem(m, zd, YN, YO)
	a = m.M
	YP = aSO
	goto pT
eR:
	qc = 0
	c = o
	j = 1304
	d = qc
	e = qc
	f = qc
	g = qc
	h = qc
	i = p
	k = l
	goto a
pV:
	aS0 = m.Env.PyObject_SetItem(m, zi, YT, YU)
	a = m.M
	YV = aS0
	goto pW
eT:
	qb = 0
	c = o
	j = 1312
	d = qb
	e = qb
	f = qb
	g = qb
	h = qb
	i = p
	k = l
	goto a
pY:
	aTc = m.Env.PyObject_SetItem(m, zn, YZ, Y0)
	a = m.M
	Y1 = aTc
	goto pZ
eV:
	ao = 1367
	ap = azk
	aq = l
	goto m
p1:
	aTm = m.Env.PyObject_SetItem(m, zs, Y5, zr)
	a = m.M
	Y6 = aTm
	goto p2
eX:
	qa = 0
	c = o
	j = 1369
	d = qa
	e = qa
	f = qa
	g = qa
	h = qa
	i = p
	k = l
	goto a
p4:
	aTy = m.Env.PyObject_SetItem(m, zx, Zb, Zc)
	a = m.M
	Zd = aTy
	goto p5
eZ:
	p9 = 0
	c = o
	j = 1428
	d = p9
	e = p9
	f = p9
	g = p9
	h = p9
	i = p
	k = l
	goto a
p6:
	aTI = m.Env.PyObject_SetItem(m, zB, Zg, Zh)
	a = m.M
	Zi = aTI
	goto p7
e1:
	p8 = 0
	c = o
	j = 1466
	d = p8
	e = p8
	f = p8
	g = p8
	h = p8
	i = p
	k = l
	goto a
p9:
	aTU = m.Env.PyObject_SetItem(m, zG, Zm, Zn)
	a = m.M
	Zo = aTU
	goto qa
e3:
	p7 = 0
	c = o
	j = 1473
	d = p7
	e = p7
	f = p7
	g = p7
	h = p7
	i = p
	k = l
	goto a
qc:
	aT6 = m.Env.PyObject_SetItem(m, zL, Zs, Zt)
	a = m.M
	Zu = aT6
	goto qd
e5:
	p6 = 0
	c = o
	j = 1509
	d = p6
	e = p6
	f = p6
	g = p6
	h = p6
	i = p
	k = l
	goto a
qf:
	aUi = m.Env.PyObject_SetItem(m, zQ, Zy, Zz)
	a = m.M
	ZA = aUi
	goto qg
e7:
	p5 = 0
	c = o
	j = 1516
	d = p5
	e = p5
	f = p5
	g = p5
	h = p5
	i = p
	k = l
	goto a
qi:
	aUu = m.Env.PyObject_SetItem(m, zV, ZE, ZF)
	a = m.M
	ZG = aUu
	goto qj
e9:
	p4 = 0
	c = o
	j = 1543
	d = p4
	e = p4
	f = p4
	g = p4
	h = p4
	i = p
	k = l
	goto a
ql:
	aUG = m.Env.PyObject_SetItem(m, z0, ZK, ZL)
	a = m.M
	ZM = aUG
	goto qm
fb:
	p3 = 0
	c = o
	j = 1550
	d = p3
	e = p3
	f = p3
	g = p3
	h = p3
	i = p
	k = l
	goto a
qo:
	aUS = m.Env.PyObject_SetItem(m, z5, ZQ, ZR)
	a = m.M
	ZS = aUS
	goto qp
fd:
	p2 = 0
	c = o
	j = 1627
	d = p2
	e = p2
	f = p2
	g = p2
	h = p2
	i = p
	k = l
	goto a
qr:
	aU4 = m.Env.PyObject_SetItem(m, Aa, ZW, ZX)
	a = m.M
	ZY = aU4
	goto qs
ff:
	p1 = 0
	c = o
	j = 1655
	d = p1
	e = p1
	f = p1
	g = p1
	h = p1
	i = p
	k = l
	goto a
qu:
	aVg = m.Env.PyObject_SetItem(m, Af, Z2, Z3)
	a = m.M
	Z4 = aVg
	goto qv
fh:
	p0 = 0
	c = o
	j = 1662
	d = p0
	e = p0
	f = p0
	g = p0
	h = p0
	i = p
	k = l
	goto a
qw:
	aVq = m.Env.PyObject_SetItem(m, Aj, Z7, Z8)
	a = m.M
	Z9 = aVq
	goto qx
fj:
	pZ = 0
	c = o
	j = 1672
	d = pZ
	e = pZ
	f = pZ
	g = pZ
	h = pZ
	i = p
	k = l
	goto a
qy:
	aVA = m.Env.PyObject_SetItem(m, An, aac, aad)
	a = m.M
	aae = aVA
	goto qz
fl:
	ao = 1685
	ap = azj
	aq = l
	goto m
qB:
	aVK = m.Env.PyObject_SetItem(m, As, aai, Ar)
	a = m.M
	aaj = aVK
	goto qC
ae:
	pY = 0
	c = o
	j = 1687
	d = pY
	e = pY
	f = pY
	g = pY
	h = pY
	i = p
	k = l
	goto a
qF:
	aVX = m.Env.PyObject_SetItem(m, Av, aaq, r2)
	a = m.M
	aar = aVX
	goto qG
af:
	pX = 0
	c = o
	j = 1691
	d = pX
	e = pX
	f = pX
	g = pX
	h = pX
	i = p
	k = l
	goto a
qJ:
	aWa = m.Env.PyObject_SetItem(m, Ay, aax, r3)
	a = m.M
	aay = aWa
	goto qK
fp:
	pW = 0
	c = o
	j = 1695
	d = pW
	e = pW
	f = pW
	g = pW
	h = pW
	i = p
	k = l
	goto a
qL:
	aWk = m.Env.PyObject_SetItem(m, AC, aaB, aaC)
	a = m.M
	aaD = aWk
	goto qM
fr:
	pV = 0
	c = o
	j = 1698
	d = pV
	e = pV
	f = pV
	g = pV
	h = pV
	i = p
	k = l
	goto a
qN:
	aWu = m.Env.PyObject_SetItem(m, AG, aaG, aaH)
	a = m.M
	aaI = aWu
	goto qO
ft:
	pU = 0
	c = o
	j = 1701
	d = pU
	e = pU
	f = pU
	g = pU
	h = pU
	i = p
	k = l
	goto a
qP:
	aWE = m.Env.PyObject_SetItem(m, AK, aaL, aaM)
	a = m.M
	aaN = aWE
	goto qQ
fv:
	pT = 0
	c = o
	j = 1713
	d = pT
	e = pT
	f = pT
	g = pT
	h = pT
	i = p
	k = l
	goto a
qR:
	aWO = m.Env.PyObject_SetItem(m, AO, aaQ, aaR)
	a = m.M
	aaS = aWO
	goto qS
fx:
	pS = 0
	c = o
	j = 1815
	d = pS
	e = pS
	f = pS
	g = pS
	h = pS
	i = p
	k = l
	goto a
qT:
	aWY = m.Env.PyObject_SetItem(m, AS, aaV, aaW)
	a = m.M
	aaX = aWY
	goto qU
fz:
	pR = 0
	c = o
	j = 1822
	d = pR
	e = pR
	f = pR
	g = pR
	h = pR
	i = p
	k = l
	goto a
qV:
	aW8 = m.Env.PyObject_SetItem(m, AW, aa0, aa1)
	a = m.M
	aa2 = aW8
	goto qW
fB:
	pQ = 0
	c = o
	j = 1826
	d = pQ
	e = pQ
	f = pQ
	g = pQ
	h = pQ
	i = p
	k = l
	goto a
qX:
	aXi = m.Env.PyObject_SetItem(m, A0, aa5, aa6)
	a = m.M
	aa7 = aXi
	goto qY
fD:
	pP = 0
	c = o
	j = 1835
	d = pP
	e = pP
	f = pP
	g = pP
	h = pP
	i = p
	k = l
	goto a
qZ:
	aXs = m.Env.PyObject_SetItem(m, A4, aba, abb)
	a = m.M
	abc = aXs
	goto q0
fF:
	pO = 0
	c = o
	j = 1842
	d = pO
	e = pO
	f = pO
	g = pO
	h = pO
	i = p
	k = l
	goto a
q1:
	aXC = m.Env.PyObject_SetItem(m, A8, abf, abg)
	a = m.M
	abh = aXC
	goto q2
fH:
	pN = 0
	c = o
	j = 1850
	d = pN
	e = pN
	f = pN
	g = pN
	h = pN
	i = p
	k = l
	goto a
q3:
	aXM = m.Env.PyObject_SetItem(m, Bc, abk, abl)
	a = m.M
	abm = aXM
	goto q4
fJ:
	pM = 0
	c = o
	j = 1857
	d = pM
	e = pM
	f = pM
	g = pM
	h = pM
	i = p
	k = l
	goto a
q5:
	aXW = m.Env.PyObject_SetItem(m, Bg, abp, abq)
	a = m.M
	abr = aXW
	goto q6
fL:
	pL = 0
	c = o
	j = 1864
	d = pL
	e = pL
	f = pL
	g = pL
	h = pL
	i = p
	k = l
	goto a
q7:
	aX6 = m.Env.PyObject_SetItem(m, Bk, abu, abv)
	a = m.M
	abw = aX6
	goto q8
fN:
	an = 0
	goto n
ra:
	abD = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < abD {
		goto fO
	}
	abE = abD + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = abE
	if abE != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
fO:
	aYg = m.G1
	aYh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aYi = *(*int32)(unsafe.Add(a, uint32(aYg)+uint32(_consts[299])))
	abF = m.Env.PyObject_GetItem(m, aYh, aYi)
	a = m.M
	if abF != 0 {
		fN = abF
		goto fP
	}
	aYj = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aYk = *(*int32)(unsafe.Add(a, uint32(aYj)+uint32(_consts[299])))
	abG = Fn383(m, aYk)
	a = m.M
	if abG != 0 {
		fN = abG
		goto fP
	}
	ao = 1873
	ap = 0
	aq = l
	goto m
fP:
	aYl = m.G1
	aYm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aYn = *(*int32)(unsafe.Add(a, uint32(aYl)+uint32(_consts[40])))
	aYo = m.Env.PyDict_SetItem(m, aYm, aYn, fN)
	a = m.M
	if !(0 <= aYo) {
		an = fN
		goto n
	}
	abH = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < abH {
		goto fQ
	}
	abI = abH + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = abI
	if abI != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
fQ:
	aYp = m.G1
	aYq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aYr = *(*int32)(unsafe.Add(a, uint32(aYp)+uint32(_consts[302])))
	abJ = m.Env.PyObject_GetItem(m, aYq, aYr)
	a = m.M
	if abJ != 0 {
		fO = abJ
		goto fR
	}
	aYs = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aYt = *(*int32)(unsafe.Add(a, uint32(aYs)+uint32(_consts[302])))
	abK = Fn383(m, aYt)
	a = m.M
	if abK != 0 {
		fO = abK
		goto fR
	}
	ao = 1874
	ap = 0
	aq = l
	goto m
fR:
	aYu = m.G1
	aYv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aYw = *(*int32)(unsafe.Add(a, uint32(aYu)+uint32(_consts[36])))
	aYx = m.Env.PyDict_SetItem(m, aYv, aYw, fO)
	a = m.M
	if !(0 <= aYx) {
		an = fO
		goto n
	}
	abL = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < abL {
		goto fS
	}
	abM = abL + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = abM
	if abM != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
fS:
	aYy = m.G1
	aYz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aYA = *(*int32)(unsafe.Add(a, uint32(aYy)+uint32(_consts[305])))
	abN = m.Env.PyObject_GetItem(m, aYz, aYA)
	a = m.M
	if abN != 0 {
		fP = abN
		goto fT
	}
	aYB = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aYC = *(*int32)(unsafe.Add(a, uint32(aYB)+uint32(_consts[305])))
	abO = Fn383(m, aYC)
	a = m.M
	if abO != 0 {
		fP = abO
		goto fT
	}
	ao = 1875
	ap = 0
	aq = l
	goto m
fT:
	aYD = m.G1
	aYE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aYF = *(*int32)(unsafe.Add(a, uint32(aYD)+uint32(_consts[41])))
	aYG = m.Env.PyDict_SetItem(m, aYE, aYF, fP)
	a = m.M
	if !(0 <= aYG) {
		an = fP
		goto n
	}
	abP = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < abP {
		goto fU
	}
	abQ = abP + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = abQ
	if abQ != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
fU:
	aYH = m.G1
	aYI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aYJ = *(*int32)(unsafe.Add(a, uint32(aYH)+uint32(_consts[308])))
	abR = m.Env.PyObject_GetItem(m, aYI, aYJ)
	a = m.M
	if abR != 0 {
		fQ = abR
		goto fV
	}
	aYK = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aYL = *(*int32)(unsafe.Add(a, uint32(aYK)+uint32(_consts[308])))
	abS = Fn383(m, aYL)
	a = m.M
	if abS != 0 {
		fQ = abS
		goto fV
	}
	ao = 1876
	ap = 0
	aq = l
	goto m
fV:
	aYM = m.G1
	aYN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aYO = *(*int32)(unsafe.Add(a, uint32(aYM)+uint32(_consts[37])))
	aYP = m.Env.PyDict_SetItem(m, aYN, aYO, fQ)
	a = m.M
	if !(0 <= aYP) {
		an = fQ
		goto n
	}
	abT = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < abT {
		goto fW
	}
	abU = abT + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = abU
	if abU != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
fW:
	aYQ = m.G1
	aYR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aYS = *(*int32)(unsafe.Add(a, uint32(aYQ)+uint32(_consts[311])))
	abV = m.Env.PyObject_GetItem(m, aYR, aYS)
	a = m.M
	if abV != 0 {
		fR = abV
		goto fX
	}
	aYT = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aYU = *(*int32)(unsafe.Add(a, uint32(aYT)+uint32(_consts[311])))
	abW = Fn383(m, aYU)
	a = m.M
	if abW != 0 {
		fR = abW
		goto fX
	}
	ao = 1877
	ap = 0
	aq = l
	goto m
fX:
	aYV = m.G1
	aYW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aYX = *(*int32)(unsafe.Add(a, uint32(aYV)+uint32(_consts[38])))
	aYY = m.Env.PyDict_SetItem(m, aYW, aYX, fR)
	a = m.M
	if !(0 <= aYY) {
		an = fR
		goto n
	}
	abX = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < abX {
		goto fY
	}
	abY = abX + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = abY
	if abY != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
fY:
	aYZ = m.G1
	aY0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aY1 = *(*int32)(unsafe.Add(a, uint32(aYZ)+uint32(_consts[314])))
	abZ = m.Env.PyObject_GetItem(m, aY0, aY1)
	a = m.M
	if abZ != 0 {
		fS = abZ
		goto fZ
	}
	aY2 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aY3 = *(*int32)(unsafe.Add(a, uint32(aY2)+uint32(_consts[314])))
	ab0 = Fn383(m, aY3)
	a = m.M
	if ab0 != 0 {
		fS = ab0
		goto fZ
	}
	azi = 1878
rb:
	KV = azi
	KW = 0
f0:
	Lv = o
	Lw = KV
	Lx = 0
	Ly = KW
	Lz = p
	LA = l
	goto X
fZ:
	aY4 = m.G1
	aY5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aY6 = *(*int32)(unsafe.Add(a, uint32(aY4)+uint32(_consts[39])))
	aY7 = m.Env.PyDict_SetItem(m, aY5, aY6, fS)
	a = m.M
	if !(0 <= aY7) {
		an = fS
		goto n
	}
	ab1 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < ab1 {
		goto f1
	}
	ab2 = ab1 + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = ab2
	if ab2 != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
f1:
	aY8 = m.G1
	aY9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aZa = *(*int32)(unsafe.Add(a, uint32(aY8)+uint32(_consts[317])))
	ab3 = m.Env.PyObject_GetItem(m, aY9, aZa)
	a = m.M
	if ab3 != 0 {
		fT = ab3
		goto f2
	}
	aZb = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aZc = *(*int32)(unsafe.Add(a, uint32(aZb)+uint32(_consts[317])))
	ab4 = Fn383(m, aZc)
	a = m.M
	if ab4 != 0 {
		fT = ab4
		goto f2
	}
	azi = 1879
	goto rb
f2:
	aZd = m.G1
	aZe = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aZf = *(*int32)(unsafe.Add(a, uint32(aZd)+uint32(_consts[42])))
	aZg = m.Env.PyDict_SetItem(m, aZe, aZf, fT)
	a = m.M
	if !(0 <= aZg) {
		an = fT
		goto n
	}
	ab5 = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < ab5 {
		goto f3
	}
	ab6 = ab5 + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = ab6
	if ab6 != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
f3:
	Bm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aZh = *(*int32)(unsafe.Add(a, uint32(Bm)+4))
	aZi = m.G9
	aZj = m.G1
	ab7 = *(*int32)(unsafe.Add(a, uint32(aZj)+uint32(_consts[318])))
	ab8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aZh != aZi {
		goto rc
	}
	aZk = m.Env.PyDict_SetItem(m, Bm, ab7, ab8)
	a = m.M
	ab9 = aZk
rd:
	aca = 0
	if aca <= ab9 {
		goto re
	}
	KV = 1871
	KW = aca
	goto f0
rc:
	aZl = m.Env.PyObject_SetItem(m, Bm, ab7, ab8)
	a = m.M
	ab9 = aZl
	goto rd
re:
	Bn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	acb = *(*int32)(unsafe.Add(a, uint32(Bn)))
	if 1073741823 < acb {
		goto f4
	}
	acc = acb + -1
	*(*int32)(unsafe.Add(a, uint32(Bn))) = acc
	if acc != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, Bn)
	a = m.M
f4:
	Bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Bo
	jW = m.G1
	aZm = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[319])))
	aZn = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[72])))
	aZo = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[1])))
	aZp = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[320])))
	Bp = Fn391(m, jW+657616, Bo, aZm, aZn, aZo, aZp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Bp
	if Bp == Bo {
		goto f5
	}
	aZq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Bp)
	a = m.M
	aZr = m.G1
	aZs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Bq = *(*int32)(unsafe.Add(a, uint32(aZr)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aZs)+64)) = Bq
	acd = *(*int32)(unsafe.Add(a, uint32(Bq)))
	if 1073741823 < acd {
		goto rf
	}
	*(*int32)(unsafe.Add(a, uint32(Bq))) = acd + 1
rf:
	Br = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aZt = *(*int32)(unsafe.Add(a, uint32(Br)+4))
	aZu = m.G9
	aZv = m.G1
	ace = *(*int32)(unsafe.Add(a, uint32(aZv)+uint32(_consts[321])))
	acf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aZt != aZu {
		goto rg
	}
	aZw = m.Env.PyDict_SetItem(m, Br, ace, acf)
	a = m.M
	acg = aZw
rh:
	if acg < 0 {
		goto f5
	}
	Bs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ach = *(*int32)(unsafe.Add(a, uint32(Bs)))
	if 1073741823 < ach {
		goto f6
	}
	aci = ach + -1
	*(*int32)(unsafe.Add(a, uint32(Bs))) = aci
	if aci != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, Bs)
	a = m.M
f6:
	Bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Bt
	jX = m.G1
	aZy = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[322])))
	aZz = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[72])))
	aZA = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[1])))
	aZB = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[323])))
	Bu = Fn391(m, jX+657632, Bt, aZy, aZz, aZA, aZB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Bu
	if Bu == Bt {
		goto f7
	}
	aZC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Bu)
	a = m.M
	Bv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aZD = *(*int32)(unsafe.Add(a, uint32(Bv)+4))
	aZE = m.G9
	aZF = m.G1
	acj = *(*int32)(unsafe.Add(a, uint32(aZF)+uint32(_consts[324])))
	ack = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aZD != aZE {
		goto ri
	}
	aZG = m.Env.PyDict_SetItem(m, Bv, acj, ack)
	a = m.M
	acl = aZG
rj:
	if acl < 0 {
		goto f7
	}
	Bw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	acm = *(*int32)(unsafe.Add(a, uint32(Bw)))
	if 1073741823 < acm {
		goto f8
	}
	acn = acm + -1
	*(*int32)(unsafe.Add(a, uint32(Bw))) = acn
	if acn != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, Bw)
	a = m.M
f8:
	Bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Bx
	jY = m.G1
	aZI = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[325])))
	aZJ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[72])))
	aZK = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[1])))
	aZL = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[326])))
	By = Fn391(m, jY+657648, Bx, aZI, aZJ, aZK, aZL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = By
	if By == Bx {
		goto f9
	}
	aZM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, By)
	a = m.M
	Bz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aZN = *(*int32)(unsafe.Add(a, uint32(Bz)+4))
	aZO = m.G9
	aZP = m.G1
	aco = *(*int32)(unsafe.Add(a, uint32(aZP)+uint32(_consts[327])))
	acp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aZN != aZO {
		goto rk
	}
	aZQ = m.Env.PyDict_SetItem(m, Bz, aco, acp)
	a = m.M
	acq = aZQ
rl:
	if acq < 0 {
		goto f9
	}
	BA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	acr = *(*int32)(unsafe.Add(a, uint32(BA)))
	if 1073741823 < acr {
		goto ga
	}
	acs = acr + -1
	*(*int32)(unsafe.Add(a, uint32(BA))) = acs
	if acs != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, BA)
	a = m.M
ga:
	BB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = BB
	jZ = m.G1
	aZS = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[328])))
	aZT = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[72])))
	aZU = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[1])))
	aZV = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[329])))
	BC = Fn391(m, jZ+657664, BB, aZS, aZT, aZU, aZV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = BC
	if BC == BB {
		goto gb
	}
	aZW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, BC)
	a = m.M
	aZX = m.G1
	aZY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	BD = *(*int32)(unsafe.Add(a, uint32(aZX)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aZY)+64)) = BD
	act = *(*int32)(unsafe.Add(a, uint32(BD)))
	if 1073741823 < act {
		goto rm
	}
	*(*int32)(unsafe.Add(a, uint32(BD))) = act + 1
rm:
	BE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aZZ = *(*int32)(unsafe.Add(a, uint32(BE)+4))
	aZ0 = m.G9
	aZ1 = m.G1
	acu = *(*int32)(unsafe.Add(a, uint32(aZ1)+uint32(_consts[330])))
	acv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aZZ != aZ0 {
		goto rn
	}
	aZ2 = m.Env.PyDict_SetItem(m, BE, acu, acv)
	a = m.M
	acw = aZ2
ro:
	if acw < 0 {
		goto gb
	}
	BF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	acx = *(*int32)(unsafe.Add(a, uint32(BF)))
	if 1073741823 < acx {
		goto gc
	}
	acy = acx + -1
	*(*int32)(unsafe.Add(a, uint32(BF))) = acy
	if acy != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, BF)
	a = m.M
gc:
	BG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = BG
	j0 = m.G1
	aZ4 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[331])))
	aZ5 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[72])))
	aZ6 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[1])))
	aZ7 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[332])))
	BH = Fn391(m, j0+657680, BG, aZ4, aZ5, aZ6, aZ7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = BH
	if BH == BG {
		goto gd
	}
	aZ8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, BH)
	a = m.M
	aZ9 = m.G1
	a0a = *(*int32)(unsafe.Add(a, uint32(b)+44))
	BI = *(*int32)(unsafe.Add(a, uint32(aZ9)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a0a)+64)) = BI
	acz = *(*int32)(unsafe.Add(a, uint32(BI)))
	if 1073741823 < acz {
		goto rp
	}
	*(*int32)(unsafe.Add(a, uint32(BI))) = acz + 1
rp:
	BJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a0b = *(*int32)(unsafe.Add(a, uint32(BJ)+4))
	a0c = m.G9
	a0d = m.G1
	acA = *(*int32)(unsafe.Add(a, uint32(a0d)+uint32(_consts[333])))
	acB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a0b != a0c {
		goto rq
	}
	a0e = m.Env.PyDict_SetItem(m, BJ, acA, acB)
	a = m.M
	acC = a0e
rr:
	if acC < 0 {
		goto gd
	}
	BK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	acD = *(*int32)(unsafe.Add(a, uint32(BK)))
	if 1073741823 < acD {
		goto ge
	}
	acE = acD + -1
	*(*int32)(unsafe.Add(a, uint32(BK))) = acE
	if acE != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, BK)
	a = m.M
ge:
	BL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = BL
	j1 = m.G1
	a0g = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[334])))
	a0h = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[72])))
	a0i = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[1])))
	a0j = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[335])))
	BM = Fn391(m, j1+657696, BL, a0g, a0h, a0i, a0j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = BM
	if BM == BL {
		goto gf
	}
	a0k = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, BM)
	a = m.M
	BN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a0l = *(*int32)(unsafe.Add(a, uint32(BN)+4))
	a0m = m.G9
	a0n = m.G1
	acF = *(*int32)(unsafe.Add(a, uint32(a0n)+uint32(_consts[336])))
	acG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a0l != a0m {
		goto rs
	}
	a0o = m.Env.PyDict_SetItem(m, BN, acF, acG)
	a = m.M
	acH = a0o
rt:
	if acH < 0 {
		goto gf
	}
	BO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	acI = *(*int32)(unsafe.Add(a, uint32(BO)))
	if 1073741823 < acI {
		goto gg
	}
	acJ = acI + -1
	*(*int32)(unsafe.Add(a, uint32(BO))) = acJ
	if acJ != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, BO)
	a = m.M
gg:
	BP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = BP
	j2 = m.G1
	a0q = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[337])))
	a0r = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[72])))
	a0s = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[1])))
	a0t = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[338])))
	BQ = Fn391(m, j2+657712, BP, a0q, a0r, a0s, a0t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = BQ
	if BQ == BP {
		goto gh
	}
	a0u = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, BQ)
	a = m.M
	a0v = m.G1
	a0w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	BR = *(*int32)(unsafe.Add(a, uint32(a0v)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(a0w)+64)) = BR
	acK = *(*int32)(unsafe.Add(a, uint32(BR)))
	if 1073741823 < acK {
		goto ru
	}
	*(*int32)(unsafe.Add(a, uint32(BR))) = acK + 1
ru:
	BS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a0x = *(*int32)(unsafe.Add(a, uint32(BS)+4))
	a0y = m.G9
	a0z = m.G1
	acL = *(*int32)(unsafe.Add(a, uint32(a0z)+uint32(_consts[339])))
	acM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a0x != a0y {
		goto rv
	}
	a0A = m.Env.PyDict_SetItem(m, BS, acL, acM)
	a = m.M
	acN = a0A
rw:
	if acN < 0 {
		goto gh
	}
	BT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	acO = *(*int32)(unsafe.Add(a, uint32(BT)))
	if 1073741823 < acO {
		goto gi
	}
	acP = acO + -1
	*(*int32)(unsafe.Add(a, uint32(BT))) = acP
	if acP != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, BT)
	a = m.M
gi:
	BU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = BU
	j3 = m.G1
	a0C = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[340])))
	a0D = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[72])))
	a0E = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[1])))
	a0F = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[341])))
	BV = Fn391(m, j3+657728, BU, a0C, a0D, a0E, a0F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = BV
	if BV == BU {
		goto gj
	}
	a0G = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, BV)
	a = m.M
	a0H = m.G1
	a0I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	BW = *(*int32)(unsafe.Add(a, uint32(a0H)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(a0I)+64)) = BW
	acQ = *(*int32)(unsafe.Add(a, uint32(BW)))
	if 1073741823 < acQ {
		goto rx
	}
	*(*int32)(unsafe.Add(a, uint32(BW))) = acQ + 1
rx:
	BX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a0J = *(*int32)(unsafe.Add(a, uint32(BX)+4))
	a0K = m.G9
	a0L = m.G1
	acR = *(*int32)(unsafe.Add(a, uint32(a0L)+uint32(_consts[342])))
	acS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a0J != a0K {
		goto ry
	}
	a0M = m.Env.PyDict_SetItem(m, BX, acR, acS)
	a = m.M
	acT = a0M
rz:
	if acT < 0 {
		goto gj
	}
	BY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	acU = *(*int32)(unsafe.Add(a, uint32(BY)))
	if 1073741823 < acU {
		goto gk
	}
	acV = acU + -1
	*(*int32)(unsafe.Add(a, uint32(BY))) = acV
	if acV != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, BY)
	a = m.M
gk:
	BZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = BZ
	j4 = m.G1
	a0O = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[343])))
	a0P = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[72])))
	a0Q = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[1])))
	a0R = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[344])))
	B0 = Fn391(m, j4+657744, BZ, a0O, a0P, a0Q, a0R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B0
	if B0 == BZ {
		goto gl
	}
	a0S = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B0)
	a = m.M
	a0T = m.G1
	a0U = *(*int32)(unsafe.Add(a, uint32(b)+44))
	B1 = *(*int32)(unsafe.Add(a, uint32(a0T)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a0U)+64)) = B1
	acW = *(*int32)(unsafe.Add(a, uint32(B1)))
	if 1073741823 < acW {
		goto rA
	}
	*(*int32)(unsafe.Add(a, uint32(B1))) = acW + 1
rA:
	B2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a0V = *(*int32)(unsafe.Add(a, uint32(B2)+4))
	a0W = m.G9
	a0X = m.G1
	acX = *(*int32)(unsafe.Add(a, uint32(a0X)+uint32(_consts[345])))
	acY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a0V != a0W {
		goto rB
	}
	a0Y = m.Env.PyDict_SetItem(m, B2, acX, acY)
	a = m.M
	acZ = a0Y
rC:
	if acZ < 0 {
		goto gl
	}
	B3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ac0 = *(*int32)(unsafe.Add(a, uint32(B3)))
	if 1073741823 < ac0 {
		goto gm
	}
	ac1 = ac0 + -1
	*(*int32)(unsafe.Add(a, uint32(B3))) = ac1
	if ac1 != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, B3)
	a = m.M
gm:
	B4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B4
	j5 = m.G1
	a00 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[346])))
	a01 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[72])))
	a02 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[1])))
	a03 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[347])))
	B5 = Fn391(m, j5+657760, B4, a00, a01, a02, a03)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B5
	if B5 == B4 {
		goto gn
	}
	a04 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B5)
	a = m.M
	a05 = m.G1
	a06 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	B6 = *(*int32)(unsafe.Add(a, uint32(a05)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(a06)+64)) = B6
	ac2 = *(*int32)(unsafe.Add(a, uint32(B6)))
	if 1073741823 < ac2 {
		goto rD
	}
	*(*int32)(unsafe.Add(a, uint32(B6))) = ac2 + 1
rD:
	B7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a07 = *(*int32)(unsafe.Add(a, uint32(B7)+4))
	a08 = m.G9
	a09 = m.G1
	ac3 = *(*int32)(unsafe.Add(a, uint32(a09)+uint32(_consts[348])))
	ac4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a07 != a08 {
		goto rE
	}
	a1a = m.Env.PyDict_SetItem(m, B7, ac3, ac4)
	a = m.M
	ac5 = a1a
rF:
	if ac5 < 0 {
		goto gn
	}
	B8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ac6 = *(*int32)(unsafe.Add(a, uint32(B8)))
	if 1073741823 < ac6 {
		goto gp
	}
	ac7 = ac6 + -1
	*(*int32)(unsafe.Add(a, uint32(B8))) = ac7
	if ac7 != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, B8)
	a = m.M
gp:
	B9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B9
	j6 = m.G1
	a1c = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[349])))
	a1d = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[72])))
	a1e = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[1])))
	a1f = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[350])))
	Ca = Fn391(m, j6+657776, B9, a1c, a1d, a1e, a1f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ca
	if Ca == B9 {
		goto gq
	}
	a1g = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Ca)
	a = m.M
	a1h = m.G1
	a1i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Cb = *(*int32)(unsafe.Add(a, uint32(a1h)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a1i)+64)) = Cb
	ac8 = *(*int32)(unsafe.Add(a, uint32(Cb)))
	if 1073741823 < ac8 {
		goto rG
	}
	*(*int32)(unsafe.Add(a, uint32(Cb))) = ac8 + 1
rG:
	Cc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a1j = *(*int32)(unsafe.Add(a, uint32(Cc)+4))
	a1k = m.G9
	a1l = m.G1
	ac9 = *(*int32)(unsafe.Add(a, uint32(a1l)+uint32(_consts[351])))
	ada = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a1j != a1k {
		goto rH
	}
	a1m = m.Env.PyDict_SetItem(m, Cc, ac9, ada)
	a = m.M
	adb = a1m
rI:
	if adb < 0 {
		goto gq
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	adc = *(*int32)(unsafe.Add(a, uint32(Cd)))
	if 1073741823 < adc {
		goto gr
	}
	add = adc + -1
	*(*int32)(unsafe.Add(a, uint32(Cd))) = add
	if add != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, Cd)
	a = m.M
gr:
	Ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ce
	j7 = m.G1
	a1o = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[352])))
	a1p = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[72])))
	a1q = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[1])))
	a1r = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[353])))
	Cf = Fn391(m, j7+657792, Ce, a1o, a1p, a1q, a1r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Cf
	if Cf == Ce {
		goto gs
	}
	a1s = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Cf)
	a = m.M
	Cg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a1t = *(*int32)(unsafe.Add(a, uint32(Cg)+4))
	a1u = m.G9
	a1v = m.G1
	ade = *(*int32)(unsafe.Add(a, uint32(a1v)+uint32(_consts[354])))
	adf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a1t != a1u {
		goto rJ
	}
	a1w = m.Env.PyDict_SetItem(m, Cg, ade, adf)
	a = m.M
	adg = a1w
rK:
	if adg < 0 {
		goto gs
	}
	Ch = *(*int32)(unsafe.Add(a, uint32(b)+44))
	adh = *(*int32)(unsafe.Add(a, uint32(Ch)))
	if 1073741823 < adh {
		goto gt
	}
	adi = adh + -1
	*(*int32)(unsafe.Add(a, uint32(Ch))) = adi
	if adi != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, Ch)
	a = m.M
gt:
	Ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ci
	j8 = m.G1
	a1y = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[355])))
	a1z = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[72])))
	a1A = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[1])))
	a1B = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[356])))
	Cj = Fn391(m, j8+657808, Ci, a1y, a1z, a1A, a1B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Cj
	if Cj == Ci {
		goto gu
	}
	a1C = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Cj)
	a = m.M
	Ck = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a1D = *(*int32)(unsafe.Add(a, uint32(Ck)+4))
	a1E = m.G9
	a1F = m.G1
	adj = *(*int32)(unsafe.Add(a, uint32(a1F)+uint32(_consts[357])))
	adk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a1D != a1E {
		goto rL
	}
	a1G = m.Env.PyDict_SetItem(m, Ck, adj, adk)
	a = m.M
	adl = a1G
rM:
	if adl < 0 {
		goto gu
	}
	Cl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	adm = *(*int32)(unsafe.Add(a, uint32(Cl)))
	if 1073741823 < adm {
		goto gv
	}
	adn = adm + -1
	*(*int32)(unsafe.Add(a, uint32(Cl))) = adn
	if adn != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, Cl)
	a = m.M
gv:
	Cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Cm
	j9 = m.G1
	a1I = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[358])))
	a1J = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[72])))
	a1K = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[1])))
	a1L = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[359])))
	Cn = Fn391(m, j9+657824, Cm, a1I, a1J, a1K, a1L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Cn
	if Cn == Cm {
		goto gw
	}
	a1M = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Cn)
	a = m.M
	a1N = m.G1
	a1O = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Co = *(*int32)(unsafe.Add(a, uint32(a1N)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(a1O)+64)) = Co
	ado = *(*int32)(unsafe.Add(a, uint32(Co)))
	if 1073741823 < ado {
		goto rN
	}
	*(*int32)(unsafe.Add(a, uint32(Co))) = ado + 1
rN:
	Cp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a1P = *(*int32)(unsafe.Add(a, uint32(Cp)+4))
	a1Q = m.G9
	a1R = m.G1
	adp = *(*int32)(unsafe.Add(a, uint32(a1R)+uint32(_consts[360])))
	adq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a1P != a1Q {
		goto rO
	}
	a1S = m.Env.PyDict_SetItem(m, Cp, adp, adq)
	a = m.M
	adr = a1S
rP:
	if adr < 0 {
		goto gw
	}
	Cq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ads = *(*int32)(unsafe.Add(a, uint32(Cq)))
	if 1073741823 < ads {
		goto gx
	}
	adt = ads + -1
	*(*int32)(unsafe.Add(a, uint32(Cq))) = adt
	if adt != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, Cq)
	a = m.M
gx:
	Cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Cr
	ka = m.G1
	a1U = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[361])))
	a1V = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[72])))
	a1W = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[1])))
	a1X = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[362])))
	Cs = Fn391(m, ka+657840, Cr, a1U, a1V, a1W, a1X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Cs
	if Cs == Cr {
		goto gy
	}
	a1Y = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Cs)
	a = m.M
	a1Z = m.G1
	a10 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Ct = *(*int32)(unsafe.Add(a, uint32(a1Z)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(a10)+64)) = Ct
	adu = *(*int32)(unsafe.Add(a, uint32(Ct)))
	if 1073741823 < adu {
		goto rQ
	}
	*(*int32)(unsafe.Add(a, uint32(Ct))) = adu + 1
rQ:
	Cu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a11 = *(*int32)(unsafe.Add(a, uint32(Cu)+4))
	a12 = m.G9
	a13 = m.G1
	adv = *(*int32)(unsafe.Add(a, uint32(a13)+uint32(_consts[363])))
	adw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a11 != a12 {
		goto rR
	}
	a14 = m.Env.PyDict_SetItem(m, Cu, adv, adw)
	a = m.M
	adx = a14
rS:
	if adx < 0 {
		goto gy
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ady = *(*int32)(unsafe.Add(a, uint32(Cv)))
	if 1073741823 < ady {
		goto gz
	}
	adz = ady + -1
	*(*int32)(unsafe.Add(a, uint32(Cv))) = adz
	if adz != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, Cv)
	a = m.M
gz:
	adA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = adA
	a16 = m.G1
	a17 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a18 = *(*int32)(unsafe.Add(a, uint32(a16)+uint32(_consts[363])))
	Cw = m.Env.PyObject_GetItem(m, a17, a18)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Cw
	if Cw != 0 {
		Cy = Cw
		goto rT
	}
	a19 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a2a = *(*int32)(unsafe.Add(a, uint32(a19)+uint32(_consts[363])))
	Cx = Fn383(m, a2a)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Cx
	if Cx == 0 {
		azh = adA
		goto gA
	}
	Cy = Cx
rT:
	Cz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a2b = *(*int32)(unsafe.Add(a, uint32(Cz)+4))
	a2c = m.G9
	a2d = m.G1
	adB = *(*int32)(unsafe.Add(a, uint32(a2d)+uint32(_consts[364])))
	if a2b != a2c {
		goto rU
	}
	a2e = m.Env.PyDict_SetItem(m, Cz, adB, Cy)
	a = m.M
	adC = a2e
rV:
	adD = 0
	if adC < adD {
		azh = adD
		goto gA
	}
	CA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	adE = *(*int32)(unsafe.Add(a, uint32(CA)))
	if 1073741823 < adE {
		goto gB
	}
	adF = adE + -1
	*(*int32)(unsafe.Add(a, uint32(CA))) = adF
	if adF != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, CA)
	a = m.M
gB:
	CB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = CB
	kb = m.G1
	a2g = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[365])))
	a2h = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[72])))
	a2i = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[1])))
	a2j = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[366])))
	CC = Fn391(m, kb+657856, CB, a2g, a2h, a2i, a2j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = CC
	if CC == CB {
		goto gC
	}
	a2k = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, CC)
	a = m.M
	a2l = m.G1
	a2m = *(*int32)(unsafe.Add(a, uint32(b)+44))
	CD = *(*int32)(unsafe.Add(a, uint32(a2l)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a2m)+64)) = CD
	adG = *(*int32)(unsafe.Add(a, uint32(CD)))
	if 1073741823 < adG {
		goto rW
	}
	*(*int32)(unsafe.Add(a, uint32(CD))) = adG + 1
rW:
	CE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a2n = *(*int32)(unsafe.Add(a, uint32(CE)+4))
	a2o = m.G9
	a2p = m.G1
	adH = *(*int32)(unsafe.Add(a, uint32(a2p)+uint32(_consts[367])))
	adI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a2n != a2o {
		goto rX
	}
	a2q = m.Env.PyDict_SetItem(m, CE, adH, adI)
	a = m.M
	adJ = a2q
rY:
	if adJ < 0 {
		goto gC
	}
	CF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	adK = *(*int32)(unsafe.Add(a, uint32(CF)))
	if 1073741823 < adK {
		goto gD
	}
	adL = adK + -1
	*(*int32)(unsafe.Add(a, uint32(CF))) = adL
	if adL != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, CF)
	a = m.M
gD:
	CG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = CG
	kc = m.G1
	a2s = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[368])))
	a2t = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[72])))
	a2u = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[1])))
	a2v = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[369])))
	CH = Fn391(m, kc+657872, CG, a2s, a2t, a2u, a2v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = CH
	if CH == CG {
		goto gE
	}
	a2w = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, CH)
	a = m.M
	a2x = m.G1
	a2y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	CI = *(*int32)(unsafe.Add(a, uint32(a2x)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a2y)+64)) = CI
	adM = *(*int32)(unsafe.Add(a, uint32(CI)))
	if 1073741823 < adM {
		goto rZ
	}
	*(*int32)(unsafe.Add(a, uint32(CI))) = adM + 1
rZ:
	CJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a2z = *(*int32)(unsafe.Add(a, uint32(CJ)+4))
	a2A = m.G9
	a2B = m.G1
	adN = *(*int32)(unsafe.Add(a, uint32(a2B)+uint32(_consts[370])))
	adO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a2z != a2A {
		goto r0
	}
	a2C = m.Env.PyDict_SetItem(m, CJ, adN, adO)
	a = m.M
	adP = a2C
r1:
	if adP < 0 {
		goto gE
	}
	CK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	adQ = *(*int32)(unsafe.Add(a, uint32(CK)))
	if 1073741823 < adQ {
		goto gF
	}
	adR = adQ + -1
	*(*int32)(unsafe.Add(a, uint32(CK))) = adR
	if adR != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, CK)
	a = m.M
gF:
	CL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = CL
	kd = m.G1
	a2E = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[371])))
	a2F = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[72])))
	a2G = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[1])))
	a2H = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[372])))
	CM = Fn391(m, kd+657888, CL, a2E, a2F, a2G, a2H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = CM
	if CM == CL {
		goto gG
	}
	a2I = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, CM)
	a = m.M
	a2J = m.G1
	a2K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	CN = *(*int32)(unsafe.Add(a, uint32(a2J)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a2K)+64)) = CN
	adS = *(*int32)(unsafe.Add(a, uint32(CN)))
	if 1073741823 < adS {
		goto r2
	}
	*(*int32)(unsafe.Add(a, uint32(CN))) = adS + 1
r2:
	CO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a2L = *(*int32)(unsafe.Add(a, uint32(CO)+4))
	a2M = m.G9
	a2N = m.G1
	adT = *(*int32)(unsafe.Add(a, uint32(a2N)+uint32(_consts[373])))
	adU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a2L != a2M {
		goto r3
	}
	a2O = m.Env.PyDict_SetItem(m, CO, adT, adU)
	a = m.M
	adV = a2O
r4:
	if adV < 0 {
		goto gG
	}
	CP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	adW = *(*int32)(unsafe.Add(a, uint32(CP)))
	if 1073741823 < adW {
		goto gH
	}
	adX = adW + -1
	*(*int32)(unsafe.Add(a, uint32(CP))) = adX
	if adX != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, CP)
	a = m.M
gH:
	CQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = CQ
	ke = m.G1
	a2Q = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[374])))
	a2R = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[72])))
	a2S = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[1])))
	a2T = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[375])))
	CR = Fn391(m, ke+657904, CQ, a2Q, a2R, a2S, a2T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = CR
	if CR == CQ {
		goto gI
	}
	a2U = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, CR)
	a = m.M
	CS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a2V = *(*int32)(unsafe.Add(a, uint32(CS)+4))
	a2W = m.G9
	a2X = m.G1
	adY = *(*int32)(unsafe.Add(a, uint32(a2X)+uint32(_consts[376])))
	adZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a2V != a2W {
		goto r5
	}
	a2Y = m.Env.PyDict_SetItem(m, CS, adY, adZ)
	a = m.M
	ad0 = a2Y
r6:
	if ad0 < 0 {
		goto gI
	}
	CT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ad1 = *(*int32)(unsafe.Add(a, uint32(CT)))
	if 1073741823 < ad1 {
		goto gJ
	}
	ad2 = ad1 + -1
	*(*int32)(unsafe.Add(a, uint32(CT))) = ad2
	if ad2 != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, CT)
	a = m.M
gJ:
	CU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = CU
	kf = m.G1
	a20 = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[377])))
	a21 = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[72])))
	a22 = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[1])))
	a23 = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[378])))
	CV = Fn391(m, kf+657920, CU, a20, a21, a22, a23)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = CV
	if CV == CU {
		goto gK
	}
	a24 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, CV)
	a = m.M
	CW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a25 = *(*int32)(unsafe.Add(a, uint32(CW)+4))
	a26 = m.G9
	a27 = m.G1
	ad3 = *(*int32)(unsafe.Add(a, uint32(a27)+uint32(_consts[379])))
	ad4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a25 != a26 {
		goto r7
	}
	a28 = m.Env.PyDict_SetItem(m, CW, ad3, ad4)
	a = m.M
	ad5 = a28
r8:
	if ad5 < 0 {
		goto gK
	}
	CX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ad6 = *(*int32)(unsafe.Add(a, uint32(CX)))
	if 1073741823 < ad6 {
		goto gL
	}
	ad7 = ad6 + -1
	*(*int32)(unsafe.Add(a, uint32(CX))) = ad7
	if ad7 != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, CX)
	a = m.M
gL:
	CY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = CY
	kg = m.G1
	a3a = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[380])))
	a3b = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[72])))
	a3c = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[1])))
	a3d = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[381])))
	CZ = Fn391(m, kg+657936, CY, a3a, a3b, a3c, a3d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = CZ
	if CZ == CY {
		goto gM
	}
	a3e = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, CZ)
	a = m.M
	C0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a3f = *(*int32)(unsafe.Add(a, uint32(C0)+4))
	a3g = m.G9
	a3h = m.G1
	ad8 = *(*int32)(unsafe.Add(a, uint32(a3h)+uint32(_consts[382])))
	ad9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a3f != a3g {
		goto r9
	}
	a3i = m.Env.PyDict_SetItem(m, C0, ad8, ad9)
	a = m.M
	aea = a3i
sa:
	if aea < 0 {
		goto gM
	}
	C1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aeb = *(*int32)(unsafe.Add(a, uint32(C1)))
	if 1073741823 < aeb {
		goto gN
	}
	aec = aeb + -1
	*(*int32)(unsafe.Add(a, uint32(C1))) = aec
	if aec != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, C1)
	a = m.M
gN:
	C2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C2
	kh = m.G1
	a3k = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[383])))
	a3l = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[72])))
	a3m = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[1])))
	a3n = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[384])))
	C3 = Fn391(m, kh+657952, C2, a3k, a3l, a3m, a3n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C3
	if C3 == C2 {
		goto gO
	}
	a3o = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C3)
	a = m.M
	C4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a3p = *(*int32)(unsafe.Add(a, uint32(C4)+4))
	a3q = m.G9
	a3r = m.G1
	aed = *(*int32)(unsafe.Add(a, uint32(a3r)+uint32(_consts[385])))
	aee = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a3p != a3q {
		goto sb
	}
	a3s = m.Env.PyDict_SetItem(m, C4, aed, aee)
	a = m.M
	aef = a3s
sc:
	if aef < 0 {
		goto gO
	}
	C5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aeg = *(*int32)(unsafe.Add(a, uint32(C5)))
	if 1073741823 < aeg {
		goto gP
	}
	aeh = aeg + -1
	*(*int32)(unsafe.Add(a, uint32(C5))) = aeh
	if aeh != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, C5)
	a = m.M
gP:
	C6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C6
	ki = m.G1
	a3u = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[386])))
	a3v = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[72])))
	a3w = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[1])))
	a3x = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[387])))
	C7 = Fn391(m, ki+657968, C6, a3u, a3v, a3w, a3x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C7
	if C7 == C6 {
		goto gQ
	}
	a3y = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C7)
	a = m.M
	a3z = m.G1
	a3A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	C8 = *(*int32)(unsafe.Add(a, uint32(a3z)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a3A)+64)) = C8
	aei = *(*int32)(unsafe.Add(a, uint32(C8)))
	if 1073741823 < aei {
		goto sd
	}
	*(*int32)(unsafe.Add(a, uint32(C8))) = aei + 1
sd:
	C9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a3B = *(*int32)(unsafe.Add(a, uint32(C9)+4))
	a3C = m.G9
	a3D = m.G1
	aej = *(*int32)(unsafe.Add(a, uint32(a3D)+uint32(_consts[388])))
	aek = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a3B != a3C {
		goto se
	}
	a3E = m.Env.PyDict_SetItem(m, C9, aej, aek)
	a = m.M
	ael = a3E
sf:
	if ael < 0 {
		goto gQ
	}
	Da = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aem = *(*int32)(unsafe.Add(a, uint32(Da)))
	if 1073741823 < aem {
		goto gR
	}
	aen = aem + -1
	*(*int32)(unsafe.Add(a, uint32(Da))) = aen
	if aen != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, Da)
	a = m.M
gR:
	Db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Db
	kj = m.G1
	a3G = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[389])))
	a3H = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[72])))
	a3I = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[1])))
	a3J = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[390])))
	Dc = Fn391(m, kj+657984, Db, a3G, a3H, a3I, a3J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Dc
	if Dc == Db {
		goto gS
	}
	a3K = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Dc)
	a = m.M
	a3L = m.G1
	a3M = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Dd = *(*int32)(unsafe.Add(a, uint32(a3L)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a3M)+64)) = Dd
	aeo = *(*int32)(unsafe.Add(a, uint32(Dd)))
	if 1073741823 < aeo {
		goto sg
	}
	*(*int32)(unsafe.Add(a, uint32(Dd))) = aeo + 1
sg:
	De = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a3N = *(*int32)(unsafe.Add(a, uint32(De)+4))
	a3O = m.G9
	a3P = m.G1
	aep = *(*int32)(unsafe.Add(a, uint32(a3P)+uint32(_consts[391])))
	aeq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a3N != a3O {
		goto sh
	}
	a3Q = m.Env.PyDict_SetItem(m, De, aep, aeq)
	a = m.M
	aer = a3Q
si:
	if aer < 0 {
		goto gS
	}
	Df = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aes = *(*int32)(unsafe.Add(a, uint32(Df)))
	if 1073741823 < aes {
		goto gT
	}
	aet = aes + -1
	*(*int32)(unsafe.Add(a, uint32(Df))) = aet
	if aet != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, Df)
	a = m.M
gT:
	Dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Dg
	kk = m.G1
	a3S = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[392])))
	a3T = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[72])))
	a3U = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[1])))
	a3V = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[393])))
	Dh = Fn391(m, kk+658000, Dg, a3S, a3T, a3U, a3V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Dh
	if Dh == Dg {
		goto gU
	}
	a3W = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Dh)
	a = m.M
	a3X = m.G1
	a3Y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Di = *(*int32)(unsafe.Add(a, uint32(a3X)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a3Y)+64)) = Di
	aeu = *(*int32)(unsafe.Add(a, uint32(Di)))
	if 1073741823 < aeu {
		goto sj
	}
	*(*int32)(unsafe.Add(a, uint32(Di))) = aeu + 1
sj:
	Dj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a3Z = *(*int32)(unsafe.Add(a, uint32(Dj)+4))
	a30 = m.G9
	a31 = m.G1
	aev = *(*int32)(unsafe.Add(a, uint32(a31)+uint32(_consts[394])))
	aew = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a3Z != a30 {
		goto sk
	}
	a32 = m.Env.PyDict_SetItem(m, Dj, aev, aew)
	a = m.M
	aex = a32
sl:
	if aex < 0 {
		goto gU
	}
	Dk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aey = *(*int32)(unsafe.Add(a, uint32(Dk)))
	if 1073741823 < aey {
		goto gV
	}
	aez = aey + -1
	*(*int32)(unsafe.Add(a, uint32(Dk))) = aez
	if aez != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, Dk)
	a = m.M
gV:
	Dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Dl
	kl = m.G1
	a34 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[395])))
	a35 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[72])))
	a36 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[1])))
	a37 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[396])))
	Dm = Fn391(m, kl+658016, Dl, a34, a35, a36, a37)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Dm
	if Dm == Dl {
		goto gW
	}
	a38 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Dm)
	a = m.M
	Dn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a39 = *(*int32)(unsafe.Add(a, uint32(Dn)+4))
	a4a = m.G9
	a4b = m.G1
	aeA = *(*int32)(unsafe.Add(a, uint32(a4b)+uint32(_consts[397])))
	aeB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a39 != a4a {
		goto sm
	}
	a4c = m.Env.PyDict_SetItem(m, Dn, aeA, aeB)
	a = m.M
	aeC = a4c
sn:
	if aeC < 0 {
		goto gW
	}
	Do = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aeD = *(*int32)(unsafe.Add(a, uint32(Do)))
	if 1073741823 < aeD {
		goto gX
	}
	aeE = aeD + -1
	*(*int32)(unsafe.Add(a, uint32(Do))) = aeE
	if aeE != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, Do)
	a = m.M
gX:
	Dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Dp
	km = m.G1
	a4e = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[398])))
	a4f = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[72])))
	a4g = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[1])))
	a4h = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[399])))
	Dq = Fn391(m, km+658032, Dp, a4e, a4f, a4g, a4h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Dq
	if Dq == Dp {
		goto gY
	}
	a4i = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Dq)
	a = m.M
	Dr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a4j = *(*int32)(unsafe.Add(a, uint32(Dr)+4))
	a4k = m.G9
	a4l = m.G1
	aeF = *(*int32)(unsafe.Add(a, uint32(a4l)+uint32(_consts[400])))
	aeG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a4j != a4k {
		goto so
	}
	a4m = m.Env.PyDict_SetItem(m, Dr, aeF, aeG)
	a = m.M
	aeH = a4m
sp:
	if aeH < 0 {
		goto gY
	}
	Ds = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aeI = *(*int32)(unsafe.Add(a, uint32(Ds)))
	if 1073741823 < aeI {
		goto gZ
	}
	aeJ = aeI + -1
	*(*int32)(unsafe.Add(a, uint32(Ds))) = aeJ
	if aeJ != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, Ds)
	a = m.M
gZ:
	Dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Dt
	kn = m.G1
	a4o = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[401])))
	a4p = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[72])))
	a4q = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[1])))
	a4r = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[402])))
	Du = Fn391(m, kn+658048, Dt, a4o, a4p, a4q, a4r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Du
	if Du == Dt {
		goto g0
	}
	a4s = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Du)
	a = m.M
	a4t = m.G1
	a4u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Dv = *(*int32)(unsafe.Add(a, uint32(a4t)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a4u)+64)) = Dv
	aeK = *(*int32)(unsafe.Add(a, uint32(Dv)))
	if 1073741823 < aeK {
		goto sq
	}
	*(*int32)(unsafe.Add(a, uint32(Dv))) = aeK + 1
sq:
	Dw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a4v = *(*int32)(unsafe.Add(a, uint32(Dw)+4))
	a4w = m.G9
	a4x = m.G1
	aeL = *(*int32)(unsafe.Add(a, uint32(a4x)+uint32(_consts[403])))
	aeM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a4v != a4w {
		goto sr
	}
	a4y = m.Env.PyDict_SetItem(m, Dw, aeL, aeM)
	a = m.M
	aeN = a4y
ss:
	if aeN < 0 {
		goto g0
	}
	Dx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aeO = *(*int32)(unsafe.Add(a, uint32(Dx)))
	if 1073741823 < aeO {
		goto g1
	}
	aeP = aeO + -1
	*(*int32)(unsafe.Add(a, uint32(Dx))) = aeP
	if aeP != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, Dx)
	a = m.M
g1:
	Dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Dy
	ko = m.G1
	a4A = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[404])))
	a4B = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[72])))
	a4C = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[1])))
	a4D = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[405])))
	Dz = Fn391(m, ko+658064, Dy, a4A, a4B, a4C, a4D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Dz
	if Dz == Dy {
		goto g2
	}
	a4E = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Dz)
	a = m.M
	a4F = m.G1
	a4G = *(*int32)(unsafe.Add(a, uint32(b)+44))
	DA = *(*int32)(unsafe.Add(a, uint32(a4F)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a4G)+64)) = DA
	aeQ = *(*int32)(unsafe.Add(a, uint32(DA)))
	if 1073741823 < aeQ {
		goto st
	}
	*(*int32)(unsafe.Add(a, uint32(DA))) = aeQ + 1
st:
	DB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a4H = *(*int32)(unsafe.Add(a, uint32(DB)+4))
	a4I = m.G9
	a4J = m.G1
	aeR = *(*int32)(unsafe.Add(a, uint32(a4J)+uint32(_consts[406])))
	aeS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a4H != a4I {
		goto su
	}
	a4K = m.Env.PyDict_SetItem(m, DB, aeR, aeS)
	a = m.M
	aeT = a4K
sv:
	if aeT < 0 {
		goto g2
	}
	DC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aeU = *(*int32)(unsafe.Add(a, uint32(DC)))
	if 1073741823 < aeU {
		goto g3
	}
	aeV = aeU + -1
	*(*int32)(unsafe.Add(a, uint32(DC))) = aeV
	if aeV != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, DC)
	a = m.M
g3:
	DD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = DD
	kp = m.G1
	a4M = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[407])))
	a4N = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[72])))
	a4O = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[1])))
	a4P = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[408])))
	DE = Fn391(m, kp+658080, DD, a4M, a4N, a4O, a4P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = DE
	if DE == DD {
		goto g4
	}
	a4Q = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, DE)
	a = m.M
	DF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a4R = *(*int32)(unsafe.Add(a, uint32(DF)+4))
	a4S = m.G9
	a4T = m.G1
	aeW = *(*int32)(unsafe.Add(a, uint32(a4T)+uint32(_consts[409])))
	aeX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a4R != a4S {
		goto sw
	}
	a4U = m.Env.PyDict_SetItem(m, DF, aeW, aeX)
	a = m.M
	aeY = a4U
sx:
	if aeY < 0 {
		goto g4
	}
	DG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aeZ = *(*int32)(unsafe.Add(a, uint32(DG)))
	if 1073741823 < aeZ {
		goto g5
	}
	ae0 = aeZ + -1
	*(*int32)(unsafe.Add(a, uint32(DG))) = ae0
	if ae0 != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, DG)
	a = m.M
g5:
	DH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = DH
	kq = m.G1
	a4W = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[410])))
	a4X = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[72])))
	a4Y = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[1])))
	a4Z = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[411])))
	DI = Fn391(m, kq+658096, DH, a4W, a4X, a4Y, a4Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = DI
	if DI == DH {
		goto g6
	}
	a40 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, DI)
	a = m.M
	DJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a41 = *(*int32)(unsafe.Add(a, uint32(DJ)+4))
	a42 = m.G9
	a43 = m.G1
	ae1 = *(*int32)(unsafe.Add(a, uint32(a43)+uint32(_consts[412])))
	ae2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a41 != a42 {
		goto sy
	}
	a44 = m.Env.PyDict_SetItem(m, DJ, ae1, ae2)
	a = m.M
	ae3 = a44
sz:
	if ae3 < 0 {
		goto g6
	}
	DK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ae4 = *(*int32)(unsafe.Add(a, uint32(DK)))
	if 1073741823 < ae4 {
		goto g7
	}
	ae5 = ae4 + -1
	*(*int32)(unsafe.Add(a, uint32(DK))) = ae5
	if ae5 != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, DK)
	a = m.M
g7:
	DL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = DL
	kr = m.G1
	a46 = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[413])))
	a47 = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[72])))
	a48 = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[1])))
	a49 = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[414])))
	DM = Fn391(m, kr+658112, DL, a46, a47, a48, a49)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = DM
	if DM == DL {
		goto g8
	}
	a5a = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, DM)
	a = m.M
	DN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a5b = *(*int32)(unsafe.Add(a, uint32(DN)+4))
	a5c = m.G9
	a5d = m.G1
	ae6 = *(*int32)(unsafe.Add(a, uint32(a5d)+uint32(_consts[415])))
	ae7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a5b != a5c {
		goto sA
	}
	a5e = m.Env.PyDict_SetItem(m, DN, ae6, ae7)
	a = m.M
	ae8 = a5e
sB:
	if ae8 < 0 {
		goto g8
	}
	DO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ae9 = *(*int32)(unsafe.Add(a, uint32(DO)))
	if 1073741823 < ae9 {
		goto g9
	}
	afa = ae9 + -1
	*(*int32)(unsafe.Add(a, uint32(DO))) = afa
	if afa != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, DO)
	a = m.M
g9:
	DP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = DP
	ks = m.G1
	a5g = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[416])))
	a5h = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[72])))
	a5i = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[1])))
	a5j = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[417])))
	DQ = Fn391(m, ks+658128, DP, a5g, a5h, a5i, a5j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = DQ
	if DQ == DP {
		goto ha
	}
	a5k = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, DQ)
	a = m.M
	DR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a5l = *(*int32)(unsafe.Add(a, uint32(DR)+4))
	a5m = m.G9
	a5n = m.G1
	afb = *(*int32)(unsafe.Add(a, uint32(a5n)+uint32(_consts[418])))
	afc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a5l != a5m {
		goto sC
	}
	a5o = m.Env.PyDict_SetItem(m, DR, afb, afc)
	a = m.M
	afd = a5o
sD:
	if afd < 0 {
		goto ha
	}
	DS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	afe = *(*int32)(unsafe.Add(a, uint32(DS)))
	if 1073741823 < afe {
		goto hb
	}
	aff = afe + -1
	*(*int32)(unsafe.Add(a, uint32(DS))) = aff
	if aff != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, DS)
	a = m.M
hb:
	DT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = DT
	kt = m.G1
	a5q = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[419])))
	a5r = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[72])))
	a5s = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[1])))
	a5t = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[420])))
	DU = Fn391(m, kt+658144, DT, a5q, a5r, a5s, a5t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = DU
	if DU == DT {
		goto hc
	}
	a5u = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, DU)
	a = m.M
	a5v = m.G1
	a5w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	DV = *(*int32)(unsafe.Add(a, uint32(a5v)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a5w)+64)) = DV
	afg = *(*int32)(unsafe.Add(a, uint32(DV)))
	if 1073741823 < afg {
		goto sE
	}
	*(*int32)(unsafe.Add(a, uint32(DV))) = afg + 1
sE:
	DW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a5x = *(*int32)(unsafe.Add(a, uint32(DW)+4))
	a5y = m.G9
	a5z = m.G1
	afh = *(*int32)(unsafe.Add(a, uint32(a5z)+uint32(_consts[421])))
	afi = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a5x != a5y {
		goto sF
	}
	a5A = m.Env.PyDict_SetItem(m, DW, afh, afi)
	a = m.M
	afj = a5A
sG:
	if afj < 0 {
		goto hc
	}
	DX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	afk = *(*int32)(unsafe.Add(a, uint32(DX)))
	if 1073741823 < afk {
		goto hd
	}
	afl = afk + -1
	*(*int32)(unsafe.Add(a, uint32(DX))) = afl
	if afl != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, DX)
	a = m.M
hd:
	DY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = DY
	ku = m.G1
	a5C = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[422])))
	a5D = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[72])))
	a5E = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[1])))
	a5F = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[423])))
	DZ = Fn391(m, ku+658160, DY, a5C, a5D, a5E, a5F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = DZ
	if DZ == DY {
		goto he
	}
	a5G = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, DZ)
	a = m.M
	D0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a5H = *(*int32)(unsafe.Add(a, uint32(D0)+4))
	a5I = m.G9
	a5J = m.G1
	afm = *(*int32)(unsafe.Add(a, uint32(a5J)+uint32(_consts[424])))
	afn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a5H != a5I {
		goto sH
	}
	a5K = m.Env.PyDict_SetItem(m, D0, afm, afn)
	a = m.M
	afo = a5K
sI:
	if afo < 0 {
		goto he
	}
	D1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	afp = *(*int32)(unsafe.Add(a, uint32(D1)))
	if 1073741823 < afp {
		goto hf
	}
	afq = afp + -1
	*(*int32)(unsafe.Add(a, uint32(D1))) = afq
	if afq != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, D1)
	a = m.M
hf:
	D2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D2
	kv = m.G1
	a5M = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[425])))
	a5N = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[72])))
	a5O = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[1])))
	a5P = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[426])))
	D3 = Fn391(m, kv+658176, D2, a5M, a5N, a5O, a5P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D3
	if D3 == D2 {
		goto hg
	}
	a5Q = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D3)
	a = m.M
	D4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a5R = *(*int32)(unsafe.Add(a, uint32(D4)+4))
	a5S = m.G9
	a5T = m.G1
	afr = *(*int32)(unsafe.Add(a, uint32(a5T)+uint32(_consts[427])))
	afs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a5R != a5S {
		goto sJ
	}
	a5U = m.Env.PyDict_SetItem(m, D4, afr, afs)
	a = m.M
	aft = a5U
sK:
	if aft < 0 {
		goto hg
	}
	D5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	afu = *(*int32)(unsafe.Add(a, uint32(D5)))
	if 1073741823 < afu {
		goto hh
	}
	afv = afu + -1
	*(*int32)(unsafe.Add(a, uint32(D5))) = afv
	if afv != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, D5)
	a = m.M
hh:
	D6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D6
	kw = m.G1
	a5W = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[428])))
	a5X = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[72])))
	a5Y = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[1])))
	a5Z = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[429])))
	D7 = Fn391(m, kw+658192, D6, a5W, a5X, a5Y, a5Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D7
	if D7 == D6 {
		goto hi
	}
	a50 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D7)
	a = m.M
	D8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a51 = *(*int32)(unsafe.Add(a, uint32(D8)+4))
	a52 = m.G9
	a53 = m.G1
	afw = *(*int32)(unsafe.Add(a, uint32(a53)+uint32(_consts[430])))
	afx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a51 != a52 {
		goto sL
	}
	a54 = m.Env.PyDict_SetItem(m, D8, afw, afx)
	a = m.M
	afy = a54
sM:
	if afy < 0 {
		goto hi
	}
	D9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	afz = *(*int32)(unsafe.Add(a, uint32(D9)))
	if 1073741823 < afz {
		goto hj
	}
	afA = afz + -1
	*(*int32)(unsafe.Add(a, uint32(D9))) = afA
	if afA != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, D9)
	a = m.M
hj:
	Ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ea
	kx = m.G1
	a56 = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[431])))
	a57 = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[72])))
	a58 = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[1])))
	a59 = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[432])))
	Eb = Fn391(m, kx+658208, Ea, a56, a57, a58, a59)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Eb
	if Eb == Ea {
		goto hk
	}
	a6a = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Eb)
	a = m.M
	a6b = m.G1
	a6c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Ec = *(*int32)(unsafe.Add(a, uint32(a6b)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a6c)+64)) = Ec
	afB = *(*int32)(unsafe.Add(a, uint32(Ec)))
	if 1073741823 < afB {
		goto sN
	}
	*(*int32)(unsafe.Add(a, uint32(Ec))) = afB + 1
sN:
	Ed = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a6d = *(*int32)(unsafe.Add(a, uint32(Ed)+4))
	a6e = m.G9
	a6f = m.G1
	afC = *(*int32)(unsafe.Add(a, uint32(a6f)+uint32(_consts[433])))
	afD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a6d != a6e {
		goto sO
	}
	a6g = m.Env.PyDict_SetItem(m, Ed, afC, afD)
	a = m.M
	afE = a6g
sP:
	if afE < 0 {
		goto hk
	}
	Ee = *(*int32)(unsafe.Add(a, uint32(b)+44))
	afF = *(*int32)(unsafe.Add(a, uint32(Ee)))
	if 1073741823 < afF {
		goto hl
	}
	afG = afF + -1
	*(*int32)(unsafe.Add(a, uint32(Ee))) = afG
	if afG != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, Ee)
	a = m.M
hl:
	Ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ef
	ky = m.G1
	a6i = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[434])))
	a6j = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[72])))
	a6k = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[1])))
	a6l = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[435])))
	Eg = Fn391(m, ky+658224, Ef, a6i, a6j, a6k, a6l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Eg
	if Eg == Ef {
		goto hm
	}
	a6m = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Eg)
	a = m.M
	Eh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a6n = *(*int32)(unsafe.Add(a, uint32(Eh)+4))
	a6o = m.G9
	a6p = m.G1
	afH = *(*int32)(unsafe.Add(a, uint32(a6p)+uint32(_consts[436])))
	afI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a6n != a6o {
		goto sQ
	}
	a6q = m.Env.PyDict_SetItem(m, Eh, afH, afI)
	a = m.M
	afJ = a6q
sR:
	if afJ < 0 {
		goto hm
	}
	Ei = *(*int32)(unsafe.Add(a, uint32(b)+44))
	afK = *(*int32)(unsafe.Add(a, uint32(Ei)))
	if 1073741823 < afK {
		goto hn
	}
	afL = afK + -1
	*(*int32)(unsafe.Add(a, uint32(Ei))) = afL
	if afL != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, Ei)
	a = m.M
hn:
	Ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ej
	kz = m.G1
	a6s = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[437])))
	a6t = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[72])))
	a6u = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[1])))
	a6v = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[438])))
	Ek = Fn391(m, kz+658240, Ej, a6s, a6t, a6u, a6v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ek
	if Ek == Ej {
		goto ho
	}
	a6w = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Ek)
	a = m.M
	El = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a6x = *(*int32)(unsafe.Add(a, uint32(El)+4))
	a6y = m.G9
	a6z = m.G1
	afM = *(*int32)(unsafe.Add(a, uint32(a6z)+uint32(_consts[439])))
	afN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a6x != a6y {
		goto sS
	}
	a6A = m.Env.PyDict_SetItem(m, El, afM, afN)
	a = m.M
	afO = a6A
sT:
	if afO < 0 {
		goto ho
	}
	Em = *(*int32)(unsafe.Add(a, uint32(b)+44))
	afP = *(*int32)(unsafe.Add(a, uint32(Em)))
	if 1073741823 < afP {
		goto hp
	}
	afQ = afP + -1
	*(*int32)(unsafe.Add(a, uint32(Em))) = afQ
	if afQ != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, Em)
	a = m.M
hp:
	En = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = En
	kA = m.G1
	a6C = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[440])))
	a6D = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[72])))
	a6E = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[1])))
	a6F = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[441])))
	Eo = Fn391(m, kA+658256, En, a6C, a6D, a6E, a6F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Eo
	if Eo == En {
		goto hq
	}
	a6G = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Eo)
	a = m.M
	a6H = m.G1
	a6I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Ep = *(*int32)(unsafe.Add(a, uint32(a6H)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a6I)+64)) = Ep
	afR = *(*int32)(unsafe.Add(a, uint32(Ep)))
	if 1073741823 < afR {
		goto sU
	}
	*(*int32)(unsafe.Add(a, uint32(Ep))) = afR + 1
sU:
	Eq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a6J = *(*int32)(unsafe.Add(a, uint32(Eq)+4))
	a6K = m.G9
	a6L = m.G1
	afS = *(*int32)(unsafe.Add(a, uint32(a6L)+uint32(_consts[442])))
	afT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a6J != a6K {
		goto sV
	}
	a6M = m.Env.PyDict_SetItem(m, Eq, afS, afT)
	a = m.M
	afU = a6M
sW:
	if afU < 0 {
		goto hq
	}
	Er = *(*int32)(unsafe.Add(a, uint32(b)+44))
	afV = *(*int32)(unsafe.Add(a, uint32(Er)))
	if 1073741823 < afV {
		goto hr
	}
	afW = afV + -1
	*(*int32)(unsafe.Add(a, uint32(Er))) = afW
	if afW != 0 {
		goto hr
	}
	m.Env.X_Py_Dealloc(m, Er)
	a = m.M
hr:
	Es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Es
	kB = m.G1
	a6O = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[443])))
	a6P = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[72])))
	a6Q = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[1])))
	a6R = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[444])))
	Et = Fn391(m, kB+658272, Es, a6O, a6P, a6Q, a6R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Et
	if Et == Es {
		goto hs
	}
	a6S = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Et)
	a = m.M
	Eu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a6T = *(*int32)(unsafe.Add(a, uint32(Eu)+4))
	a6U = m.G9
	a6V = m.G1
	afX = *(*int32)(unsafe.Add(a, uint32(a6V)+uint32(_consts[445])))
	afY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a6T != a6U {
		goto sX
	}
	a6W = m.Env.PyDict_SetItem(m, Eu, afX, afY)
	a = m.M
	afZ = a6W
sY:
	if afZ < 0 {
		goto hs
	}
	Ev = *(*int32)(unsafe.Add(a, uint32(b)+44))
	af0 = *(*int32)(unsafe.Add(a, uint32(Ev)))
	if 1073741823 < af0 {
		goto ht
	}
	af1 = af0 + -1
	*(*int32)(unsafe.Add(a, uint32(Ev))) = af1
	if af1 != 0 {
		goto ht
	}
	m.Env.X_Py_Dealloc(m, Ev)
	a = m.M
ht:
	Ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ew
	kC = m.G1
	a6Y = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[446])))
	a6Z = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[72])))
	a60 = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[1])))
	a61 = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[447])))
	Ex = Fn391(m, kC+658288, Ew, a6Y, a6Z, a60, a61)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ex
	if Ex == Ew {
		goto hu
	}
	a62 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Ex)
	a = m.M
	a63 = m.G1
	a64 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Ey = *(*int32)(unsafe.Add(a, uint32(a63)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a64)+64)) = Ey
	af2 = *(*int32)(unsafe.Add(a, uint32(Ey)))
	if 1073741823 < af2 {
		goto sZ
	}
	*(*int32)(unsafe.Add(a, uint32(Ey))) = af2 + 1
sZ:
	Ez = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a65 = *(*int32)(unsafe.Add(a, uint32(Ez)+4))
	a66 = m.G9
	a67 = m.G1
	af3 = *(*int32)(unsafe.Add(a, uint32(a67)+uint32(_consts[448])))
	af4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a65 != a66 {
		goto s0
	}
	a68 = m.Env.PyDict_SetItem(m, Ez, af3, af4)
	a = m.M
	af5 = a68
s1:
	if af5 < 0 {
		goto hu
	}
	EA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	af6 = *(*int32)(unsafe.Add(a, uint32(EA)))
	if 1073741823 < af6 {
		goto hv
	}
	af7 = af6 + -1
	*(*int32)(unsafe.Add(a, uint32(EA))) = af7
	if af7 != 0 {
		goto hv
	}
	m.Env.X_Py_Dealloc(m, EA)
	a = m.M
hv:
	EB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = EB
	kD = m.G1
	a7a = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[449])))
	a7b = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[72])))
	a7c = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[1])))
	a7d = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[450])))
	EC = Fn391(m, kD+658304, EB, a7a, a7b, a7c, a7d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = EC
	if EC == EB {
		goto hw
	}
	a7e = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, EC)
	a = m.M
	a7f = m.G1
	a7g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ED = *(*int32)(unsafe.Add(a, uint32(a7f)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a7g)+64)) = ED
	af8 = *(*int32)(unsafe.Add(a, uint32(ED)))
	if 1073741823 < af8 {
		goto s2
	}
	*(*int32)(unsafe.Add(a, uint32(ED))) = af8 + 1
s2:
	EE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a7h = *(*int32)(unsafe.Add(a, uint32(EE)+4))
	a7i = m.G9
	a7j = m.G1
	af9 = *(*int32)(unsafe.Add(a, uint32(a7j)+uint32(_consts[451])))
	aga = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a7h != a7i {
		goto s3
	}
	a7k = m.Env.PyDict_SetItem(m, EE, af9, aga)
	a = m.M
	agb = a7k
s4:
	if agb < 0 {
		goto hw
	}
	EF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	agc = *(*int32)(unsafe.Add(a, uint32(EF)))
	if 1073741823 < agc {
		goto hx
	}
	agd = agc + -1
	*(*int32)(unsafe.Add(a, uint32(EF))) = agd
	if agd != 0 {
		goto hx
	}
	m.Env.X_Py_Dealloc(m, EF)
	a = m.M
hx:
	EG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = EG
	kE = m.G1
	a7m = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[452])))
	a7n = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[72])))
	a7o = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[1])))
	a7p = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[453])))
	EH = Fn391(m, kE+658320, EG, a7m, a7n, a7o, a7p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = EH
	if EH == EG {
		goto hy
	}
	a7q = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, EH)
	a = m.M
	EI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a7r = *(*int32)(unsafe.Add(a, uint32(EI)+4))
	a7s = m.G9
	a7t = m.G1
	age = *(*int32)(unsafe.Add(a, uint32(a7t)+uint32(_consts[454])))
	agf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a7r != a7s {
		goto s5
	}
	a7u = m.Env.PyDict_SetItem(m, EI, age, agf)
	a = m.M
	agg = a7u
s6:
	if agg < 0 {
		goto hy
	}
	EJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	agh = *(*int32)(unsafe.Add(a, uint32(EJ)))
	if 1073741823 < agh {
		goto hz
	}
	agi = agh + -1
	*(*int32)(unsafe.Add(a, uint32(EJ))) = agi
	if agi != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, EJ)
	a = m.M
hz:
	EK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = EK
	kF = m.G1
	a7w = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[455])))
	a7x = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[72])))
	a7y = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[1])))
	a7z = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[456])))
	EL = Fn391(m, kF+658336, EK, a7w, a7x, a7y, a7z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = EL
	if EL == EK {
		goto hA
	}
	a7A = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, EL)
	a = m.M
	EM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a7B = *(*int32)(unsafe.Add(a, uint32(EM)+4))
	a7C = m.G9
	a7D = m.G1
	agj = *(*int32)(unsafe.Add(a, uint32(a7D)+uint32(_consts[457])))
	agk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a7B != a7C {
		goto s7
	}
	a7E = m.Env.PyDict_SetItem(m, EM, agj, agk)
	a = m.M
	agl = a7E
s8:
	if agl < 0 {
		goto hA
	}
	EN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	agm = *(*int32)(unsafe.Add(a, uint32(EN)))
	if 1073741823 < agm {
		goto hB
	}
	agn = agm + -1
	*(*int32)(unsafe.Add(a, uint32(EN))) = agn
	if agn != 0 {
		goto hB
	}
	m.Env.X_Py_Dealloc(m, EN)
	a = m.M
hB:
	EO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = EO
	kG = m.G1
	a7G = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[458])))
	a7H = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[72])))
	a7I = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[1])))
	a7J = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[459])))
	EP = Fn391(m, kG+658352, EO, a7G, a7H, a7I, a7J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = EP
	if EP == EO {
		goto hC
	}
	a7K = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, EP)
	a = m.M
	a7L = m.G1
	a7M = *(*int32)(unsafe.Add(a, uint32(b)+44))
	EQ = *(*int32)(unsafe.Add(a, uint32(a7L)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a7M)+64)) = EQ
	ago = *(*int32)(unsafe.Add(a, uint32(EQ)))
	if 1073741823 < ago {
		goto s9
	}
	*(*int32)(unsafe.Add(a, uint32(EQ))) = ago + 1
s9:
	ER = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a7N = *(*int32)(unsafe.Add(a, uint32(ER)+4))
	a7O = m.G9
	a7P = m.G1
	agp = *(*int32)(unsafe.Add(a, uint32(a7P)+uint32(_consts[460])))
	agq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a7N != a7O {
		goto ta
	}
	a7Q = m.Env.PyDict_SetItem(m, ER, agp, agq)
	a = m.M
	agr = a7Q
tb:
	if agr < 0 {
		goto hC
	}
	ES = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ags = *(*int32)(unsafe.Add(a, uint32(ES)))
	if 1073741823 < ags {
		goto hD
	}
	agt = ags + -1
	*(*int32)(unsafe.Add(a, uint32(ES))) = agt
	if agt != 0 {
		goto hD
	}
	m.Env.X_Py_Dealloc(m, ES)
	a = m.M
hD:
	ET = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ET
	kH = m.G1
	a7S = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[461])))
	a7T = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[72])))
	a7U = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[1])))
	a7V = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[462])))
	EU = Fn391(m, kH+658368, ET, a7S, a7T, a7U, a7V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = EU
	if EU == ET {
		goto hE
	}
	a7W = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, EU)
	a = m.M
	a7X = m.G1
	a7Y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	EV = *(*int32)(unsafe.Add(a, uint32(a7X)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a7Y)+64)) = EV
	agu = *(*int32)(unsafe.Add(a, uint32(EV)))
	if 1073741823 < agu {
		goto tc
	}
	*(*int32)(unsafe.Add(a, uint32(EV))) = agu + 1
tc:
	EW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a7Z = *(*int32)(unsafe.Add(a, uint32(EW)+4))
	a70 = m.G9
	a71 = m.G1
	agv = *(*int32)(unsafe.Add(a, uint32(a71)+uint32(_consts[463])))
	agw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a7Z != a70 {
		goto td
	}
	a72 = m.Env.PyDict_SetItem(m, EW, agv, agw)
	a = m.M
	agx = a72
te:
	if agx < 0 {
		goto hE
	}
	EX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	agy = *(*int32)(unsafe.Add(a, uint32(EX)))
	if 1073741823 < agy {
		goto hF
	}
	agz = agy + -1
	*(*int32)(unsafe.Add(a, uint32(EX))) = agz
	if agz != 0 {
		goto hF
	}
	m.Env.X_Py_Dealloc(m, EX)
	a = m.M
hF:
	EY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = EY
	kI = m.G1
	a74 = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[464])))
	a75 = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[72])))
	a76 = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[1])))
	a77 = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[465])))
	EZ = Fn391(m, kI+658384, EY, a74, a75, a76, a77)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = EZ
	if EZ == EY {
		goto hG
	}
	a78 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, EZ)
	a = m.M
	a79 = m.G1
	a8a = *(*int32)(unsafe.Add(a, uint32(b)+44))
	E0 = *(*int32)(unsafe.Add(a, uint32(a79)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a8a)+64)) = E0
	agA = *(*int32)(unsafe.Add(a, uint32(E0)))
	if 1073741823 < agA {
		goto tf
	}
	*(*int32)(unsafe.Add(a, uint32(E0))) = agA + 1
tf:
	E1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8b = *(*int32)(unsafe.Add(a, uint32(E1)+4))
	a8c = m.G9
	a8d = m.G1
	agB = *(*int32)(unsafe.Add(a, uint32(a8d)+uint32(_consts[466])))
	agC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a8b != a8c {
		goto tg
	}
	a8e = m.Env.PyDict_SetItem(m, E1, agB, agC)
	a = m.M
	agD = a8e
th:
	if agD < 0 {
		goto hG
	}
	E2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	agE = *(*int32)(unsafe.Add(a, uint32(E2)))
	if 1073741823 < agE {
		goto hH
	}
	agF = agE + -1
	*(*int32)(unsafe.Add(a, uint32(E2))) = agF
	if agF != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, E2)
	a = m.M
hH:
	E3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E3
	kJ = m.G1
	a8g = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[467])))
	a8h = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[72])))
	a8i = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[1])))
	a8j = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[468])))
	E4 = Fn391(m, kJ+658400, E3, a8g, a8h, a8i, a8j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E4
	if E4 == E3 {
		goto hI
	}
	a8k = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E4)
	a = m.M
	a8l = m.G1
	a8m = *(*int32)(unsafe.Add(a, uint32(b)+44))
	E5 = *(*int32)(unsafe.Add(a, uint32(a8l)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a8m)+64)) = E5
	agG = *(*int32)(unsafe.Add(a, uint32(E5)))
	if 1073741823 < agG {
		goto ti
	}
	*(*int32)(unsafe.Add(a, uint32(E5))) = agG + 1
ti:
	E6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8n = *(*int32)(unsafe.Add(a, uint32(E6)+4))
	a8o = m.G9
	a8p = m.G1
	agH = *(*int32)(unsafe.Add(a, uint32(a8p)+uint32(_consts[469])))
	agI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a8n != a8o {
		goto tj
	}
	a8q = m.Env.PyDict_SetItem(m, E6, agH, agI)
	a = m.M
	agJ = a8q
tk:
	if agJ < 0 {
		goto hI
	}
	E7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	agK = *(*int32)(unsafe.Add(a, uint32(E7)))
	if 1073741823 < agK {
		goto hJ
	}
	agL = agK + -1
	*(*int32)(unsafe.Add(a, uint32(E7))) = agL
	if agL != 0 {
		goto hJ
	}
	m.Env.X_Py_Dealloc(m, E7)
	a = m.M
hJ:
	E8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E8
	kK = m.G1
	a8s = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[470])))
	a8t = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[72])))
	a8u = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[1])))
	a8v = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[471])))
	E9 = Fn391(m, kK+658416, E8, a8s, a8t, a8u, a8v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E9
	if E9 == E8 {
		goto hK
	}
	a8w = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E9)
	a = m.M
	a8x = m.G1
	a8y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fa = *(*int32)(unsafe.Add(a, uint32(a8x)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a8y)+64)) = Fa
	agM = *(*int32)(unsafe.Add(a, uint32(Fa)))
	if 1073741823 < agM {
		goto tl
	}
	*(*int32)(unsafe.Add(a, uint32(Fa))) = agM + 1
tl:
	Fb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8z = *(*int32)(unsafe.Add(a, uint32(Fb)+4))
	a8A = m.G9
	a8B = m.G1
	agN = *(*int32)(unsafe.Add(a, uint32(a8B)+uint32(_consts[472])))
	agO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a8z != a8A {
		goto tm
	}
	a8C = m.Env.PyDict_SetItem(m, Fb, agN, agO)
	a = m.M
	agP = a8C
tn:
	if agP < 0 {
		goto hK
	}
	Fc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	agQ = *(*int32)(unsafe.Add(a, uint32(Fc)))
	if 1073741823 < agQ {
		goto hL
	}
	agR = agQ + -1
	*(*int32)(unsafe.Add(a, uint32(Fc))) = agR
	if agR != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, Fc)
	a = m.M
hL:
	Fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Fd
	kL = m.G1
	a8E = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[473])))
	a8F = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[72])))
	a8G = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[1])))
	a8H = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[474])))
	Fe = Fn391(m, kL+658432, Fd, a8E, a8F, a8G, a8H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Fe
	if Fe == Fd {
		goto hM
	}
	a8I = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Fe)
	a = m.M
	a8J = m.G1
	a8K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Ff = *(*int32)(unsafe.Add(a, uint32(a8J)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a8K)+64)) = Ff
	agS = *(*int32)(unsafe.Add(a, uint32(Ff)))
	if 1073741823 < agS {
		goto to
	}
	*(*int32)(unsafe.Add(a, uint32(Ff))) = agS + 1
to:
	Fg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8L = *(*int32)(unsafe.Add(a, uint32(Fg)+4))
	a8M = m.G9
	a8N = m.G1
	agT = *(*int32)(unsafe.Add(a, uint32(a8N)+uint32(_consts[475])))
	agU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a8L != a8M {
		goto tp
	}
	a8O = m.Env.PyDict_SetItem(m, Fg, agT, agU)
	a = m.M
	agV = a8O
tq:
	if agV < 0 {
		goto hM
	}
	Fh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	agW = *(*int32)(unsafe.Add(a, uint32(Fh)))
	if 1073741823 < agW {
		goto hN
	}
	agX = agW + -1
	*(*int32)(unsafe.Add(a, uint32(Fh))) = agX
	if agX != 0 {
		goto hN
	}
	m.Env.X_Py_Dealloc(m, Fh)
	a = m.M
hN:
	Fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Fi
	kM = m.G1
	a8Q = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[476])))
	a8R = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[72])))
	a8S = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[1])))
	a8T = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[477])))
	Fj = Fn391(m, kM+658448, Fi, a8Q, a8R, a8S, a8T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Fj
	if Fj == Fi {
		goto hO
	}
	a8U = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Fj)
	a = m.M
	a8V = m.G1
	a8W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fk = *(*int32)(unsafe.Add(a, uint32(a8V)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a8W)+64)) = Fk
	agY = *(*int32)(unsafe.Add(a, uint32(Fk)))
	if 1073741823 < agY {
		goto tr
	}
	*(*int32)(unsafe.Add(a, uint32(Fk))) = agY + 1
tr:
	Fl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8X = *(*int32)(unsafe.Add(a, uint32(Fl)+4))
	a8Y = m.G9
	a8Z = m.G1
	agZ = *(*int32)(unsafe.Add(a, uint32(a8Z)+uint32(_consts[478])))
	ag0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a8X != a8Y {
		goto ts
	}
	a80 = m.Env.PyDict_SetItem(m, Fl, agZ, ag0)
	a = m.M
	ag1 = a80
tt:
	if ag1 < 0 {
		goto hO
	}
	Fm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ag2 = *(*int32)(unsafe.Add(a, uint32(Fm)))
	if 1073741823 < ag2 {
		goto hP
	}
	ag3 = ag2 + -1
	*(*int32)(unsafe.Add(a, uint32(Fm))) = ag3
	if ag3 != 0 {
		goto hP
	}
	m.Env.X_Py_Dealloc(m, Fm)
	a = m.M
hP:
	Fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Fn
	kN = m.G1
	a82 = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[479])))
	a83 = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[72])))
	a84 = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[1])))
	a85 = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[480])))
	Fo = Fn391(m, kN+658464, Fn, a82, a83, a84, a85)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Fo
	if Fo == Fn {
		goto hQ
	}
	a86 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Fo)
	a = m.M
	a87 = m.G1
	a88 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fp = *(*int32)(unsafe.Add(a, uint32(a87)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a88)+64)) = Fp
	ag4 = *(*int32)(unsafe.Add(a, uint32(Fp)))
	if 1073741823 < ag4 {
		goto tu
	}
	*(*int32)(unsafe.Add(a, uint32(Fp))) = ag4 + 1
tu:
	Fq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a89 = *(*int32)(unsafe.Add(a, uint32(Fq)+4))
	a9a = m.G9
	a9b = m.G1
	ag5 = *(*int32)(unsafe.Add(a, uint32(a9b)+uint32(_consts[481])))
	ag6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a89 != a9a {
		goto tv
	}
	a9c = m.Env.PyDict_SetItem(m, Fq, ag5, ag6)
	a = m.M
	ag7 = a9c
tw:
	if ag7 < 0 {
		goto hQ
	}
	Fr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ag8 = *(*int32)(unsafe.Add(a, uint32(Fr)))
	if 1073741823 < ag8 {
		goto hR
	}
	ag9 = ag8 + -1
	*(*int32)(unsafe.Add(a, uint32(Fr))) = ag9
	if ag9 != 0 {
		goto hR
	}
	m.Env.X_Py_Dealloc(m, Fr)
	a = m.M
hR:
	Fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Fs
	kO = m.G1
	a9e = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[482])))
	a9f = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[72])))
	a9g = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[1])))
	a9h = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[483])))
	Ft = Fn391(m, kO+658480, Fs, a9e, a9f, a9g, a9h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ft
	if Ft == Fs {
		goto hS
	}
	a9i = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Ft)
	a = m.M
	a9j = m.G1
	a9k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fu = *(*int32)(unsafe.Add(a, uint32(a9j)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a9k)+64)) = Fu
	aha = *(*int32)(unsafe.Add(a, uint32(Fu)))
	if 1073741823 < aha {
		goto tx
	}
	*(*int32)(unsafe.Add(a, uint32(Fu))) = aha + 1
tx:
	Fv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a9l = *(*int32)(unsafe.Add(a, uint32(Fv)+4))
	a9m = m.G9
	a9n = m.G1
	ahb = *(*int32)(unsafe.Add(a, uint32(a9n)+uint32(_consts[484])))
	ahc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a9l != a9m {
		goto ty
	}
	a9o = m.Env.PyDict_SetItem(m, Fv, ahb, ahc)
	a = m.M
	ahd = a9o
tz:
	if ahd < 0 {
		goto hS
	}
	Fw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ahe = *(*int32)(unsafe.Add(a, uint32(Fw)))
	if 1073741823 < ahe {
		goto hT
	}
	ahf = ahe + -1
	*(*int32)(unsafe.Add(a, uint32(Fw))) = ahf
	if ahf != 0 {
		goto hT
	}
	m.Env.X_Py_Dealloc(m, Fw)
	a = m.M
hT:
	Fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Fx
	kP = m.G1
	a9q = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[485])))
	a9r = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[72])))
	a9s = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[1])))
	a9t = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[486])))
	Fy = Fn391(m, kP+658496, Fx, a9q, a9r, a9s, a9t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Fy
	if Fy == Fx {
		goto hU
	}
	a9u = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Fy)
	a = m.M
	a9v = m.G1
	a9w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fz = *(*int32)(unsafe.Add(a, uint32(a9v)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a9w)+64)) = Fz
	ahg = *(*int32)(unsafe.Add(a, uint32(Fz)))
	if 1073741823 < ahg {
		goto tA
	}
	*(*int32)(unsafe.Add(a, uint32(Fz))) = ahg + 1
tA:
	FA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a9x = *(*int32)(unsafe.Add(a, uint32(FA)+4))
	a9y = m.G9
	a9z = m.G1
	ahh = *(*int32)(unsafe.Add(a, uint32(a9z)+uint32(_consts[487])))
	ahi = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a9x != a9y {
		goto tB
	}
	a9A = m.Env.PyDict_SetItem(m, FA, ahh, ahi)
	a = m.M
	ahj = a9A
tC:
	if ahj < 0 {
		goto hU
	}
	FB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ahk = *(*int32)(unsafe.Add(a, uint32(FB)))
	if 1073741823 < ahk {
		goto hV
	}
	ahl = ahk + -1
	*(*int32)(unsafe.Add(a, uint32(FB))) = ahl
	if ahl != 0 {
		goto hV
	}
	m.Env.X_Py_Dealloc(m, FB)
	a = m.M
hV:
	FC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = FC
	kQ = m.G1
	a9C = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[488])))
	a9D = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[72])))
	a9E = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[1])))
	a9F = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[489])))
	FD = Fn391(m, kQ+658512, FC, a9C, a9D, a9E, a9F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = FD
	if FD == FC {
		goto hW
	}
	a9G = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, FD)
	a = m.M
	FE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a9H = *(*int32)(unsafe.Add(a, uint32(FE)+4))
	a9I = m.G9
	a9J = m.G1
	ahm = *(*int32)(unsafe.Add(a, uint32(a9J)+uint32(_consts[490])))
	ahn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a9H != a9I {
		goto tD
	}
	a9K = m.Env.PyDict_SetItem(m, FE, ahm, ahn)
	a = m.M
	aho = a9K
tE:
	if aho < 0 {
		goto hW
	}
	FF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ahp = *(*int32)(unsafe.Add(a, uint32(FF)))
	if 1073741823 < ahp {
		goto hX
	}
	ahq = ahp + -1
	*(*int32)(unsafe.Add(a, uint32(FF))) = ahq
	if ahq != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, FF)
	a = m.M
hX:
	FG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = FG
	kR = m.G1
	a9M = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[491])))
	a9N = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[72])))
	a9O = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[1])))
	a9P = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[492])))
	FH = Fn391(m, kR+658528, FG, a9M, a9N, a9O, a9P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = FH
	if FH == FG {
		goto hY
	}
	a9Q = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, FH)
	a = m.M
	a9R = m.G1
	a9S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	FI = *(*int32)(unsafe.Add(a, uint32(a9R)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a9S)+64)) = FI
	ahr = *(*int32)(unsafe.Add(a, uint32(FI)))
	if 1073741823 < ahr {
		goto tF
	}
	*(*int32)(unsafe.Add(a, uint32(FI))) = ahr + 1
tF:
	FJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a9T = *(*int32)(unsafe.Add(a, uint32(FJ)+4))
	a9U = m.G9
	a9V = m.G1
	ahs = *(*int32)(unsafe.Add(a, uint32(a9V)+uint32(_consts[493])))
	aht = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a9T != a9U {
		goto tG
	}
	a9W = m.Env.PyDict_SetItem(m, FJ, ahs, aht)
	a = m.M
	ahu = a9W
tH:
	if ahu < 0 {
		goto hY
	}
	FK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ahv = *(*int32)(unsafe.Add(a, uint32(FK)))
	if 1073741823 < ahv {
		goto hZ
	}
	ahw = ahv + -1
	*(*int32)(unsafe.Add(a, uint32(FK))) = ahw
	if ahw != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, FK)
	a = m.M
hZ:
	FL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = FL
	kS = m.G1
	a9Y = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[494])))
	a9Z = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[72])))
	a90 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[1])))
	a91 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[495])))
	FM = Fn391(m, kS+658544, FL, a9Y, a9Z, a90, a91)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = FM
	if FM == FL {
		goto h0
	}
	a92 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, FM)
	a = m.M
	a93 = m.G1
	a94 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	FN = *(*int32)(unsafe.Add(a, uint32(a93)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(a94)+64)) = FN
	ahx = *(*int32)(unsafe.Add(a, uint32(FN)))
	if 1073741823 < ahx {
		goto tI
	}
	*(*int32)(unsafe.Add(a, uint32(FN))) = ahx + 1
tI:
	FO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a95 = *(*int32)(unsafe.Add(a, uint32(FO)+4))
	a96 = m.G9
	a97 = m.G1
	ahy = *(*int32)(unsafe.Add(a, uint32(a97)+uint32(_consts[496])))
	ahz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a95 != a96 {
		goto tJ
	}
	a98 = m.Env.PyDict_SetItem(m, FO, ahy, ahz)
	a = m.M
	ahA = a98
tK:
	if ahA < 0 {
		goto h0
	}
	FP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ahB = *(*int32)(unsafe.Add(a, uint32(FP)))
	if 1073741823 < ahB {
		goto h1
	}
	ahC = ahB + -1
	*(*int32)(unsafe.Add(a, uint32(FP))) = ahC
	if ahC != 0 {
		goto h1
	}
	m.Env.X_Py_Dealloc(m, FP)
	a = m.M
h1:
	FQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = FQ
	kT = m.G1
	baa = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[497])))
	bab = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[72])))
	bac = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[1])))
	bad = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[498])))
	FR = Fn391(m, kT+658560, FQ, baa, bab, bac, bad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = FR
	if FR == FQ {
		goto h2
	}
	bae = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, FR)
	a = m.M
	baf = m.G1
	bag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	FS = *(*int32)(unsafe.Add(a, uint32(baf)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(bag)+64)) = FS
	ahD = *(*int32)(unsafe.Add(a, uint32(FS)))
	if 1073741823 < ahD {
		goto tL
	}
	*(*int32)(unsafe.Add(a, uint32(FS))) = ahD + 1
tL:
	FT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bah = *(*int32)(unsafe.Add(a, uint32(FT)+4))
	bai = m.G9
	baj = m.G1
	ahE = *(*int32)(unsafe.Add(a, uint32(baj)+uint32(_consts[499])))
	ahF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bah != bai {
		goto tM
	}
	bak = m.Env.PyDict_SetItem(m, FT, ahE, ahF)
	a = m.M
	ahG = bak
tN:
	if ahG < 0 {
		goto h2
	}
	FU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ahH = *(*int32)(unsafe.Add(a, uint32(FU)))
	if 1073741823 < ahH {
		goto h3
	}
	ahI = ahH + -1
	*(*int32)(unsafe.Add(a, uint32(FU))) = ahI
	if ahI != 0 {
		goto h3
	}
	m.Env.X_Py_Dealloc(m, FU)
	a = m.M
h3:
	FV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = FV
	kU = m.G1
	bam = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[500])))
	ban = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[72])))
	bao = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[1])))
	bap = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[501])))
	FW = Fn391(m, kU+658576, FV, bam, ban, bao, bap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = FW
	if FW == FV {
		goto h4
	}
	baq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, FW)
	a = m.M
	FX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bar = *(*int32)(unsafe.Add(a, uint32(FX)+4))
	bas = m.G9
	bat = m.G1
	ahJ = *(*int32)(unsafe.Add(a, uint32(bat)+uint32(_consts[502])))
	ahK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bar != bas {
		goto tO
	}
	bau = m.Env.PyDict_SetItem(m, FX, ahJ, ahK)
	a = m.M
	ahL = bau
tP:
	if ahL < 0 {
		goto h4
	}
	FY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ahM = *(*int32)(unsafe.Add(a, uint32(FY)))
	if 1073741823 < ahM {
		goto h5
	}
	ahN = ahM + -1
	*(*int32)(unsafe.Add(a, uint32(FY))) = ahN
	if ahN != 0 {
		goto h5
	}
	m.Env.X_Py_Dealloc(m, FY)
	a = m.M
h5:
	FZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = FZ
	kV = m.G1
	baw = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[503])))
	bax = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[72])))
	bay = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[1])))
	baz = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[504])))
	F0 = Fn391(m, kV+658592, FZ, baw, bax, bay, baz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F0
	if F0 == FZ {
		goto h6
	}
	baA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F0)
	a = m.M
	F1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	baB = *(*int32)(unsafe.Add(a, uint32(F1)+4))
	baC = m.G9
	baD = m.G1
	ahO = *(*int32)(unsafe.Add(a, uint32(baD)+uint32(_consts[505])))
	ahP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if baB != baC {
		goto tQ
	}
	baE = m.Env.PyDict_SetItem(m, F1, ahO, ahP)
	a = m.M
	ahQ = baE
tR:
	if ahQ < 0 {
		goto h6
	}
	F2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ahR = *(*int32)(unsafe.Add(a, uint32(F2)))
	if 1073741823 < ahR {
		goto h7
	}
	ahS = ahR + -1
	*(*int32)(unsafe.Add(a, uint32(F2))) = ahS
	if ahS != 0 {
		goto h7
	}
	m.Env.X_Py_Dealloc(m, F2)
	a = m.M
h7:
	F3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F3
	kW = m.G1
	baG = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[506])))
	baH = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[72])))
	baI = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[1])))
	baJ = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[507])))
	F4 = Fn391(m, kW+658608, F3, baG, baH, baI, baJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F4
	if F4 == F3 {
		goto h8
	}
	baK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F4)
	a = m.M
	F5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	baL = *(*int32)(unsafe.Add(a, uint32(F5)+4))
	baM = m.G9
	baN = m.G1
	ahT = *(*int32)(unsafe.Add(a, uint32(baN)+uint32(_consts[508])))
	ahU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if baL != baM {
		goto tS
	}
	baO = m.Env.PyDict_SetItem(m, F5, ahT, ahU)
	a = m.M
	ahV = baO
tT:
	if ahV < 0 {
		goto h8
	}
	F6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ahW = *(*int32)(unsafe.Add(a, uint32(F6)))
	if 1073741823 < ahW {
		goto h9
	}
	ahX = ahW + -1
	*(*int32)(unsafe.Add(a, uint32(F6))) = ahX
	if ahX != 0 {
		goto h9
	}
	m.Env.X_Py_Dealloc(m, F6)
	a = m.M
h9:
	F7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F7
	kX = m.G1
	baQ = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[509])))
	baR = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[72])))
	baS = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[1])))
	baT = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[510])))
	F8 = Fn391(m, kX+658624, F7, baQ, baR, baS, baT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F8
	if F8 == F7 {
		goto ia
	}
	baU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F8)
	a = m.M
	baV = m.G1
	baW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	F9 = *(*int32)(unsafe.Add(a, uint32(baV)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(baW)+64)) = F9
	ahY = *(*int32)(unsafe.Add(a, uint32(F9)))
	if 1073741823 < ahY {
		goto tU
	}
	*(*int32)(unsafe.Add(a, uint32(F9))) = ahY + 1
tU:
	Ga = *(*int32)(unsafe.Add(a, uint32(b)+40))
	baX = *(*int32)(unsafe.Add(a, uint32(Ga)+4))
	baY = m.G9
	baZ = m.G1
	ahZ = *(*int32)(unsafe.Add(a, uint32(baZ)+uint32(_consts[511])))
	ah0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if baX != baY {
		goto tV
	}
	ba0 = m.Env.PyDict_SetItem(m, Ga, ahZ, ah0)
	a = m.M
	ah1 = ba0
tW:
	if ah1 < 0 {
		goto ia
	}
	Gb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ah2 = *(*int32)(unsafe.Add(a, uint32(Gb)))
	if 1073741823 < ah2 {
		goto ib
	}
	ah3 = ah2 + -1
	*(*int32)(unsafe.Add(a, uint32(Gb))) = ah3
	if ah3 != 0 {
		goto ib
	}
	m.Env.X_Py_Dealloc(m, Gb)
	a = m.M
ib:
	ah4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah4
	ba2 = m.G1
	ba3 = *(*int32)(unsafe.Add(a, uint32(ba2)+uint32(_consts[16])))
	ba4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Gc = Fn399(m, p, ba3, o, ba4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Gc
	if Gc == ah4 {
		goto ic
	}
	ba5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Gc)
	a = m.M
	ah5 = m.G1
	ba6 = *(*int32)(unsafe.Add(a, uint32(ah5)+uint32(_consts[1])))
	ba7 = *(*int32)(unsafe.Add(a, uint32(ah5)+uint32(_consts[16])))
	ba8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ba9 = m.Env.PyDict_SetItem(m, ba6, ba7, ba8)
	a = m.M
	if ba9 < 0 {
		goto ic
	}
	Gd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ah6 = *(*int32)(unsafe.Add(a, uint32(Gd)))
	if 1073741823 < ah6 {
		goto id
	}
	ah7 = ah6 + -1
	*(*int32)(unsafe.Add(a, uint32(Gd))) = ah7
	if ah7 != 0 {
		goto id
	}
	m.Env.X_Py_Dealloc(m, Gd)
	a = m.M
id:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Ge = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ah8 = *(*int32)(unsafe.Add(a, uint32(Ge)))
	if 1073741823 < ah8 {
		goto ie
	}
	ah9 = ah8 + -1
	*(*int32)(unsafe.Add(a, uint32(Ge))) = ah9
	if ah9 != 0 {
		goto ie
	}
	m.Env.X_Py_Dealloc(m, Ge)
	a = m.M
ie:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	aia = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aia {
		goto ig
	}
	aib = aia + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aib
	if aib != 0 {
		goto ig
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ig:
	aic = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aic {
		goto ih
	}
	aid = aic + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aid
	if aid != 0 {
		goto ih
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ih:
	kY = m.G1
	bba = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[512])))
	bbb = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[72])))
	bbc = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[1])))
	bbd = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[513])))
	aH = Fn391(m, kY+658640, 0, bba, bbb, bbc, bbd)
	a = m.M
	if aH != 0 {
		goto tX
	}
	dg = 0
	c = dg
	j = 3911
	d = dg
	e = dg
	f = dg
	g = dg
	h = dg
	i = dg
	k = l
	goto a
f5:
	pK = 0
	c = o
	j = 1882
	d = pK
	e = pK
	f = pK
	g = pK
	h = pK
	i = p
	k = l
	goto a
rg:
	aZx = m.Env.PyObject_SetItem(m, Br, ace, acf)
	a = m.M
	acg = aZx
	goto rh
f7:
	pJ = 0
	c = o
	j = 1945
	d = pJ
	e = pJ
	f = pJ
	g = pJ
	h = pJ
	i = p
	k = l
	goto a
ri:
	aZH = m.Env.PyObject_SetItem(m, Bv, acj, ack)
	a = m.M
	acl = aZH
	goto rj
f9:
	pI = 0
	c = o
	j = 1960
	d = pI
	e = pI
	f = pI
	g = pI
	h = pI
	i = p
	k = l
	goto a
rk:
	aZR = m.Env.PyObject_SetItem(m, Bz, aco, acp)
	a = m.M
	acq = aZR
	goto rl
gb:
	pH = 0
	c = o
	j = 1975
	d = pH
	e = pH
	f = pH
	g = pH
	h = pH
	i = p
	k = l
	goto a
rn:
	aZ3 = m.Env.PyObject_SetItem(m, BE, acu, acv)
	a = m.M
	acw = aZ3
	goto ro
gd:
	pG = 0
	c = o
	j = 2019
	d = pG
	e = pG
	f = pG
	g = pG
	h = pG
	i = p
	k = l
	goto a
rq:
	a0f = m.Env.PyObject_SetItem(m, BJ, acA, acB)
	a = m.M
	acC = a0f
	goto rr
gf:
	pF = 0
	c = o
	j = 2104
	d = pF
	e = pF
	f = pF
	g = pF
	h = pF
	i = p
	k = l
	goto a
rs:
	a0p = m.Env.PyObject_SetItem(m, BN, acF, acG)
	a = m.M
	acH = a0p
	goto rt
gh:
	pE = 0
	c = o
	j = 2352
	d = pE
	e = pE
	f = pE
	g = pE
	h = pE
	i = p
	k = l
	goto a
rv:
	a0B = m.Env.PyObject_SetItem(m, BS, acL, acM)
	a = m.M
	acN = a0B
	goto rw
gj:
	pD = 0
	c = o
	j = 2568
	d = pD
	e = pD
	f = pD
	g = pD
	h = pD
	i = p
	k = l
	goto a
ry:
	a0N = m.Env.PyObject_SetItem(m, BX, acR, acS)
	a = m.M
	acT = a0N
	goto rz
gl:
	pC = 0
	c = o
	j = 2575
	d = pC
	e = pC
	f = pC
	g = pC
	h = pC
	i = p
	k = l
	goto a
rB:
	a0Z = m.Env.PyObject_SetItem(m, B2, acX, acY)
	a = m.M
	acZ = a0Z
	goto rC
gn:
	pB = 0
	c = o
	j = 2600
	d = pB
	e = pB
	f = pB
	g = pB
	h = pB
	i = p
	k = l
	goto a
rE:
	a1b = m.Env.PyObject_SetItem(m, B7, ac3, ac4)
	a = m.M
	ac5 = a1b
	goto rF
gq:
	pA = 0
	c = o
	j = 2661
	d = pA
	e = pA
	f = pA
	g = pA
	h = pA
	i = p
	k = l
	goto a
rH:
	a1n = m.Env.PyObject_SetItem(m, Cc, ac9, ada)
	a = m.M
	adb = a1n
	goto rI
gs:
	pz = 0
	c = o
	j = 2676
	d = pz
	e = pz
	f = pz
	g = pz
	h = pz
	i = p
	k = l
	goto a
rJ:
	a1x = m.Env.PyObject_SetItem(m, Cg, ade, adf)
	a = m.M
	adg = a1x
	goto rK
gu:
	py = 0
	c = o
	j = 2710
	d = py
	e = py
	f = py
	g = py
	h = py
	i = p
	k = l
	goto a
rL:
	a1H = m.Env.PyObject_SetItem(m, Ck, adj, adk)
	a = m.M
	adl = a1H
	goto rM
gw:
	px = 0
	c = o
	j = 2733
	d = px
	e = px
	f = px
	g = px
	h = px
	i = p
	k = l
	goto a
rO:
	a1T = m.Env.PyObject_SetItem(m, Cp, adp, adq)
	a = m.M
	adr = a1T
	goto rP
gy:
	pw = 0
	c = o
	j = 2762
	d = pw
	e = pw
	f = pw
	g = pw
	h = pw
	i = p
	k = l
	goto a
rR:
	a15 = m.Env.PyObject_SetItem(m, Cu, adv, adw)
	a = m.M
	adx = a15
	goto rS
gA:
	KV = 2779
	KW = azh
	goto f0
rU:
	a2f = m.Env.PyObject_SetItem(m, Cz, adB, Cy)
	a = m.M
	adC = a2f
	goto rV
gC:
	pv = 0
	c = o
	j = 2781
	d = pv
	e = pv
	f = pv
	g = pv
	h = pv
	i = p
	k = l
	goto a
rX:
	a2r = m.Env.PyObject_SetItem(m, CE, adH, adI)
	a = m.M
	adJ = a2r
	goto rY
gE:
	pu = 0
	c = o
	j = 2880
	d = pu
	e = pu
	f = pu
	g = pu
	h = pu
	i = p
	k = l
	goto a
r0:
	a2D = m.Env.PyObject_SetItem(m, CJ, adN, adO)
	a = m.M
	adP = a2D
	goto r1
gG:
	pt = 0
	c = o
	j = 2922
	d = pt
	e = pt
	f = pt
	g = pt
	h = pt
	i = p
	k = l
	goto a
r3:
	a2P = m.Env.PyObject_SetItem(m, CO, adT, adU)
	a = m.M
	adV = a2P
	goto r4
gI:
	ps = 0
	c = o
	j = 2956
	d = ps
	e = ps
	f = ps
	g = ps
	h = ps
	i = p
	k = l
	goto a
r5:
	a2Z = m.Env.PyObject_SetItem(m, CS, adY, adZ)
	a = m.M
	ad0 = a2Z
	goto r6
gK:
	pr = 0
	c = o
	j = 2965
	d = pr
	e = pr
	f = pr
	g = pr
	h = pr
	i = p
	k = l
	goto a
r7:
	a29 = m.Env.PyObject_SetItem(m, CW, ad3, ad4)
	a = m.M
	ad5 = a29
	goto r8
gM:
	pq = 0
	c = o
	j = 2971
	d = pq
	e = pq
	f = pq
	g = pq
	h = pq
	i = p
	k = l
	goto a
r9:
	a3j = m.Env.PyObject_SetItem(m, C0, ad8, ad9)
	a = m.M
	aea = a3j
	goto sa
gO:
	pp = 0
	c = o
	j = 2979
	d = pp
	e = pp
	f = pp
	g = pp
	h = pp
	i = p
	k = l
	goto a
sb:
	a3t = m.Env.PyObject_SetItem(m, C4, aed, aee)
	a = m.M
	aef = a3t
	goto sc
gQ:
	po = 0
	c = o
	j = 2987
	d = po
	e = po
	f = po
	g = po
	h = po
	i = p
	k = l
	goto a
se:
	a3F = m.Env.PyObject_SetItem(m, C9, aej, aek)
	a = m.M
	ael = a3F
	goto sf
gS:
	pn = 0
	c = o
	j = 2999
	d = pn
	e = pn
	f = pn
	g = pn
	h = pn
	i = p
	k = l
	goto a
sh:
	a3R = m.Env.PyObject_SetItem(m, De, aep, aeq)
	a = m.M
	aer = a3R
	goto si
gU:
	pm = 0
	c = o
	j = 3072
	d = pm
	e = pm
	f = pm
	g = pm
	h = pm
	i = p
	k = l
	goto a
sk:
	a33 = m.Env.PyObject_SetItem(m, Dj, aev, aew)
	a = m.M
	aex = a33
	goto sl
gW:
	pl = 0
	c = o
	j = 3084
	d = pl
	e = pl
	f = pl
	g = pl
	h = pl
	i = p
	k = l
	goto a
sm:
	a4d = m.Env.PyObject_SetItem(m, Dn, aeA, aeB)
	a = m.M
	aeC = a4d
	goto sn
gY:
	pk = 0
	c = o
	j = 3088
	d = pk
	e = pk
	f = pk
	g = pk
	h = pk
	i = p
	k = l
	goto a
so:
	a4n = m.Env.PyObject_SetItem(m, Dr, aeF, aeG)
	a = m.M
	aeH = a4n
	goto sp
g0:
	pj = 0
	c = o
	j = 3095
	d = pj
	e = pj
	f = pj
	g = pj
	h = pj
	i = p
	k = l
	goto a
sr:
	a4z = m.Env.PyObject_SetItem(m, Dw, aeL, aeM)
	a = m.M
	aeN = a4z
	goto ss
g2:
	pi = 0
	c = o
	j = 3101
	d = pi
	e = pi
	f = pi
	g = pi
	h = pi
	i = p
	k = l
	goto a
su:
	a4L = m.Env.PyObject_SetItem(m, DB, aeR, aeS)
	a = m.M
	aeT = a4L
	goto sv
g4:
	ph = 0
	c = o
	j = 3176
	d = ph
	e = ph
	f = ph
	g = ph
	h = ph
	i = p
	k = l
	goto a
sw:
	a4V = m.Env.PyObject_SetItem(m, DF, aeW, aeX)
	a = m.M
	aeY = a4V
	goto sx
g6:
	pg = 0
	c = o
	j = 3184
	d = pg
	e = pg
	f = pg
	g = pg
	h = pg
	i = p
	k = l
	goto a
sy:
	a45 = m.Env.PyObject_SetItem(m, DJ, ae1, ae2)
	a = m.M
	ae3 = a45
	goto sz
g8:
	pf = 0
	c = o
	j = 3192
	d = pf
	e = pf
	f = pf
	g = pf
	h = pf
	i = p
	k = l
	goto a
sA:
	a5f = m.Env.PyObject_SetItem(m, DN, ae6, ae7)
	a = m.M
	ae8 = a5f
	goto sB
ha:
	pe = 0
	c = o
	j = 3196
	d = pe
	e = pe
	f = pe
	g = pe
	h = pe
	i = p
	k = l
	goto a
sC:
	a5p = m.Env.PyObject_SetItem(m, DR, afb, afc)
	a = m.M
	afd = a5p
	goto sD
hc:
	pd = 0
	c = o
	j = 3200
	d = pd
	e = pd
	f = pd
	g = pd
	h = pd
	i = p
	k = l
	goto a
sF:
	a5B = m.Env.PyObject_SetItem(m, DW, afh, afi)
	a = m.M
	afj = a5B
	goto sG
he:
	pc = 0
	c = o
	j = 3208
	d = pc
	e = pc
	f = pc
	g = pc
	h = pc
	i = p
	k = l
	goto a
sH:
	a5L = m.Env.PyObject_SetItem(m, D0, afm, afn)
	a = m.M
	afo = a5L
	goto sI
hg:
	pb = 0
	c = o
	j = 3212
	d = pb
	e = pb
	f = pb
	g = pb
	h = pb
	i = p
	k = l
	goto a
sJ:
	a5V = m.Env.PyObject_SetItem(m, D4, afr, afs)
	a = m.M
	aft = a5V
	goto sK
hi:
	pa = 0
	c = o
	j = 3216
	d = pa
	e = pa
	f = pa
	g = pa
	h = pa
	i = p
	k = l
	goto a
sL:
	a55 = m.Env.PyObject_SetItem(m, D8, afw, afx)
	a = m.M
	afy = a55
	goto sM
hk:
	o9 = 0
	c = o
	j = 3220
	d = o9
	e = o9
	f = o9
	g = o9
	h = o9
	i = p
	k = l
	goto a
sO:
	a6h = m.Env.PyObject_SetItem(m, Ed, afC, afD)
	a = m.M
	afE = a6h
	goto sP
hm:
	o8 = 0
	c = o
	j = 3228
	d = o8
	e = o8
	f = o8
	g = o8
	h = o8
	i = p
	k = l
	goto a
sQ:
	a6r = m.Env.PyObject_SetItem(m, Eh, afH, afI)
	a = m.M
	afJ = a6r
	goto sR
ho:
	o7 = 0
	c = o
	j = 3232
	d = o7
	e = o7
	f = o7
	g = o7
	h = o7
	i = p
	k = l
	goto a
sS:
	a6B = m.Env.PyObject_SetItem(m, El, afM, afN)
	a = m.M
	afO = a6B
	goto sT
hq:
	o6 = 0
	c = o
	j = 3257
	d = o6
	e = o6
	f = o6
	g = o6
	h = o6
	i = p
	k = l
	goto a
sV:
	a6N = m.Env.PyObject_SetItem(m, Eq, afS, afT)
	a = m.M
	afU = a6N
	goto sW
hs:
	o5 = 0
	c = o
	j = 3307
	d = o5
	e = o5
	f = o5
	g = o5
	h = o5
	i = p
	k = l
	goto a
sX:
	a6X = m.Env.PyObject_SetItem(m, Eu, afX, afY)
	a = m.M
	afZ = a6X
	goto sY
hu:
	o4 = 0
	c = o
	j = 3337
	d = o4
	e = o4
	f = o4
	g = o4
	h = o4
	i = p
	k = l
	goto a
s0:
	a69 = m.Env.PyObject_SetItem(m, Ez, af3, af4)
	a = m.M
	af5 = a69
	goto s1
hw:
	o3 = 0
	c = o
	j = 3388
	d = o3
	e = o3
	f = o3
	g = o3
	h = o3
	i = p
	k = l
	goto a
s3:
	a7l = m.Env.PyObject_SetItem(m, EE, af9, aga)
	a = m.M
	agb = a7l
	goto s4
hy:
	o2 = 0
	c = o
	j = 3418
	d = o2
	e = o2
	f = o2
	g = o2
	h = o2
	i = p
	k = l
	goto a
s5:
	a7v = m.Env.PyObject_SetItem(m, EI, age, agf)
	a = m.M
	agg = a7v
	goto s6
hA:
	o1 = 0
	c = o
	j = 3432
	d = o1
	e = o1
	f = o1
	g = o1
	h = o1
	i = p
	k = l
	goto a
s7:
	a7F = m.Env.PyObject_SetItem(m, EM, agj, agk)
	a = m.M
	agl = a7F
	goto s8
hC:
	o0 = 0
	c = o
	j = 3445
	d = o0
	e = o0
	f = o0
	g = o0
	h = o0
	i = p
	k = l
	goto a
ta:
	a7R = m.Env.PyObject_SetItem(m, ER, agp, agq)
	a = m.M
	agr = a7R
	goto tb
hE:
	oZ = 0
	c = o
	j = 3465
	d = oZ
	e = oZ
	f = oZ
	g = oZ
	h = oZ
	i = p
	k = l
	goto a
td:
	a73 = m.Env.PyObject_SetItem(m, EW, agv, agw)
	a = m.M
	agx = a73
	goto te
hG:
	oY = 0
	c = o
	j = 3475
	d = oY
	e = oY
	f = oY
	g = oY
	h = oY
	i = p
	k = l
	goto a
tg:
	a8f = m.Env.PyObject_SetItem(m, E1, agB, agC)
	a = m.M
	agD = a8f
	goto th
hI:
	oX = 0
	c = o
	j = 3495
	d = oX
	e = oX
	f = oX
	g = oX
	h = oX
	i = p
	k = l
	goto a
tj:
	a8r = m.Env.PyObject_SetItem(m, E6, agH, agI)
	a = m.M
	agJ = a8r
	goto tk
hK:
	oW = 0
	c = o
	j = 3515
	d = oW
	e = oW
	f = oW
	g = oW
	h = oW
	i = p
	k = l
	goto a
tm:
	a8D = m.Env.PyObject_SetItem(m, Fb, agN, agO)
	a = m.M
	agP = a8D
	goto tn
hM:
	oV = 0
	c = o
	j = 3545
	d = oV
	e = oV
	f = oV
	g = oV
	h = oV
	i = p
	k = l
	goto a
tp:
	a8P = m.Env.PyObject_SetItem(m, Fg, agT, agU)
	a = m.M
	agV = a8P
	goto tq
hO:
	oU = 0
	c = o
	j = 3575
	d = oU
	e = oU
	f = oU
	g = oU
	h = oU
	i = p
	k = l
	goto a
ts:
	a81 = m.Env.PyObject_SetItem(m, Fl, agZ, ag0)
	a = m.M
	ag1 = a81
	goto tt
hQ:
	oT = 0
	c = o
	j = 3598
	d = oT
	e = oT
	f = oT
	g = oT
	h = oT
	i = p
	k = l
	goto a
tv:
	a9d = m.Env.PyObject_SetItem(m, Fq, ag5, ag6)
	a = m.M
	ag7 = a9d
	goto tw
hS:
	oS = 0
	c = o
	j = 3621
	d = oS
	e = oS
	f = oS
	g = oS
	h = oS
	i = p
	k = l
	goto a
ty:
	a9p = m.Env.PyObject_SetItem(m, Fv, ahb, ahc)
	a = m.M
	ahd = a9p
	goto tz
hU:
	oR = 0
	c = o
	j = 3667
	d = oR
	e = oR
	f = oR
	g = oR
	h = oR
	i = p
	k = l
	goto a
tB:
	a9B = m.Env.PyObject_SetItem(m, FA, ahh, ahi)
	a = m.M
	ahj = a9B
	goto tC
hW:
	oQ = 0
	c = o
	j = 3709
	d = oQ
	e = oQ
	f = oQ
	g = oQ
	h = oQ
	i = p
	k = l
	goto a
tD:
	a9L = m.Env.PyObject_SetItem(m, FE, ahm, ahn)
	a = m.M
	aho = a9L
	goto tE
hY:
	oP = 0
	c = o
	j = 3713
	d = oP
	e = oP
	f = oP
	g = oP
	h = oP
	i = p
	k = l
	goto a
tG:
	a9X = m.Env.PyObject_SetItem(m, FJ, ahs, aht)
	a = m.M
	ahu = a9X
	goto tH
h0:
	oO = 0
	c = o
	j = 3746
	d = oO
	e = oO
	f = oO
	g = oO
	h = oO
	i = p
	k = l
	goto a
tJ:
	a99 = m.Env.PyObject_SetItem(m, FO, ahy, ahz)
	a = m.M
	ahA = a99
	goto tK
h2:
	oN = 0
	c = o
	j = 3771
	d = oN
	e = oN
	f = oN
	g = oN
	h = oN
	i = p
	k = l
	goto a
tM:
	bal = m.Env.PyObject_SetItem(m, FT, ahE, ahF)
	a = m.M
	ahG = bal
	goto tN
h4:
	oM = 0
	c = o
	j = 3810
	d = oM
	e = oM
	f = oM
	g = oM
	h = oM
	i = p
	k = l
	goto a
tO:
	bav = m.Env.PyObject_SetItem(m, FX, ahJ, ahK)
	a = m.M
	ahL = bav
	goto tP
h6:
	oL = 0
	c = o
	j = 3813
	d = oL
	e = oL
	f = oL
	g = oL
	h = oL
	i = p
	k = l
	goto a
tQ:
	baF = m.Env.PyObject_SetItem(m, F1, ahO, ahP)
	a = m.M
	ahQ = baF
	goto tR
h8:
	oK = 0
	c = o
	j = 3818
	d = oK
	e = oK
	f = oK
	g = oK
	h = oK
	i = p
	k = l
	goto a
tS:
	baP = m.Env.PyObject_SetItem(m, F5, ahT, ahU)
	a = m.M
	ahV = baP
	goto tT
ia:
	oJ = 0
	c = o
	j = 3825
	d = oJ
	e = oJ
	f = oJ
	g = oJ
	h = oJ
	i = p
	k = l
	goto a
tV:
	ba1 = m.Env.PyObject_SetItem(m, Ga, ahZ, ah0)
	a = m.M
	ah1 = ba1
	goto tW
ic:
	oI = 0
	c = o
	j = 543
	d = oI
	e = oI
	f = oI
	g = oI
	h = oI
	i = p
	k = l
	goto a
tX:
	bbe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	bbf = m.G1
	Gf = *(*int32)(unsafe.Add(a, uint32(bbf)+uint32(_consts[514])))
	*(*int32)(unsafe.Add(a, uint32(aH)+64)) = Gf
	aie = *(*int32)(unsafe.Add(a, uint32(Gf)))
	if 1073741823 < aie {
		goto tY
	}
	*(*int32)(unsafe.Add(a, uint32(Gf))) = aie + 1
tY:
	aif = 0
	aig = m.G1
	bbg = *(*int32)(unsafe.Add(a, uint32(aig)+uint32(_consts[1])))
	bbh = *(*int32)(unsafe.Add(a, uint32(aig)+uint32(_consts[512])))
	bbi = m.Env.PyDict_SetItem(m, bbg, bbh, aH)
	a = m.M
	if !(aif <= bbi) {
		kZ = 0
		c = aH
		j = 3911
		d = kZ
		e = kZ
		f = kZ
		g = kZ
		h = kZ
		i = aif
		k = l
		goto a
	}
	aih = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aih {
		goto ii
	}
	aii = aih + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aii
	if aii != 0 {
		goto ii
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ii:
	bbj = m.G1
	bbk = *(*int32)(unsafe.Add(a, uint32(bbj)+uint32(_consts[64])))
	k0 = Fn383(m, bbk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k0
	Gg = 0
	if k0 == Gg {
		azg = Gg
		goto ij
	}
	bbl = m.G1
	aij = *(*int32)(unsafe.Add(a, uint32(bbl)+uint32(_consts[515])))
	bbm = *(*int32)(unsafe.Add(a, uint32(k0)+4))
	aik = *(*int32)(unsafe.Add(a, uint32(bbm)+72))
	if aik == 0 {
		goto tZ
	}
	bbn = m.T0[aik].(func(*base.Module, int32, int32) int32)(m, k0, aij)
	a = m.M
	Gh = bbn
t0:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Gh
	if Gh != 0 {
		goto t1
	}
	fU = 0
	c = fU
	j = 3930
	d = fU
	e = fU
	f = fU
	g = fU
	h = fU
	i = Gg
	k = l
	goto a
ij:
	hB = 0
	c = hB
	j = 3930
	d = hB
	e = hB
	f = hB
	g = hB
	h = hB
	i = azg
	k = l
	goto a
tZ:
	bbo = m.Env.PyObject_GetAttr(m, k0, aij)
	a = m.M
	Gh = bbo
	goto t0
t1:
	Gi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ail = *(*int32)(unsafe.Add(a, uint32(Gi)))
	if 1073741823 < ail {
		goto ik
	}
	aim = ail + -1
	*(*int32)(unsafe.Add(a, uint32(Gi))) = aim
	if aim != 0 {
		goto ik
	}
	m.Env.X_Py_Dealloc(m, Gi)
	a = m.M
ik:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ain = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < ain {
		goto t2
	}
	*(*int32)(unsafe.Add(a, uint32(k1))) = ain + 1
t2:
	bbp = m.G1
	bbq = *(*int32)(unsafe.Add(a, uint32(bbp)+uint32(_consts[16])))
	Gj = Fn383(m, bbq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Gj
	if Gj == 0 {
		fV = 0
		c = fV
		j = 3930
		d = fV
		e = fV
		f = fV
		g = fV
		h = fV
		i = k1
		k = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Gj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k1
	bbr = m.G1
	bbs = *(*int32)(unsafe.Add(a, uint32(bbr)+uint32(_consts[516])))
	r4 = m.Env.PyObject_VectorcallMethod(m, bbs, b+64, int32(-2147483646), int32(0))
	a = m.M
	Fn369(m, k1)
	a = m.M
	Gk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aio = *(*int32)(unsafe.Add(a, uint32(Gk)))
	if 1073741823 < aio {
		goto il
	}
	aip = aio + -1
	*(*int32)(unsafe.Add(a, uint32(Gk))) = aip
	if aip != 0 {
		goto il
	}
	m.Env.X_Py_Dealloc(m, Gk)
	a = m.M
il:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Gl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aiq = *(*int32)(unsafe.Add(a, uint32(Gl)))
	if 1073741823 < aiq {
		goto im
	}
	air = aiq + -1
	*(*int32)(unsafe.Add(a, uint32(Gl))) = air
	if air != 0 {
		goto im
	}
	m.Env.X_Py_Dealloc(m, Gl)
	a = m.M
im:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fW
	if r4 == fW {
		azg = fW
		goto ij
	}
	ais = *(*int32)(unsafe.Add(a, uint32(r4)))
	if 1073741823 < ais {
		goto in
	}
	ait = ais + -1
	*(*int32)(unsafe.Add(a, uint32(r4))) = ait
	if ait != 0 {
		goto in
	}
	m.Env.X_Py_Dealloc(m, r4)
	a = m.M
in:
	Gm = 3935
	bbt = m.G1
	bbu = *(*int32)(unsafe.Add(a, uint32(bbt)+uint32(_consts[517])))
	A = Fn396(m, bbu)
	a = m.M
	if A == 0 {
		azd = Gm
		aze = fW
		goto io
	}
	Gn = Fn397(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Gn
	if Gn == 0 {
		sQ = fW
		goto E
	}
	Go = m.G1
	aiu = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[518])))
	bbv = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[72])))
	bbw = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[519])))
	Gp = Fn398(m, Gn, A, aiu, aiu, bbv, bbw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Gp
	if Gp == 0 {
		sQ = fW
		goto E
	}
	bbx = m.G1
	aiv = *(*int32)(unsafe.Add(a, uint32(bbx)+uint32(_consts[517])))
	if A == aiv {
		goto t3
	}
	aiw = 0
	bby = m.G1
	bbz = m.Env.PyDict_SetItemString(m, Gp, bby+106098, aiv)
	a = m.M
	if bbz < aiw {
		sQ = aiw
		goto E
	}
t3:
	aix = 0
	k2 = m.G1
	bbA = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[520])))
	bbB = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[72])))
	bbC = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[1])))
	bbD = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[521])))
	aI = Fn391(m, k2+658656, aix, bbA, bbB, bbC, bbD)
	a = m.M
	if aI != 0 {
		goto t4
	}
	k3 = 0
	c = A
	j = 3941
	d = k3
	e = k3
	f = k3
	g = k3
	h = k3
	i = aix
	k = l
	goto a
io:
	azf = 0
	eq = azf
	er = azd
	es = azf
	et = aze
	eu = l
	goto o
E:
	eq = A
	er = Gm
	es = 0
	et = sQ
	eu = l
	goto o
t4:
	bbE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	Gq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bbF = *(*int32)(unsafe.Add(a, uint32(Gq)+4))
	bbG = m.G9
	bbH = m.G1
	aiy = *(*int32)(unsafe.Add(a, uint32(bbH)+uint32(_consts[522])))
	if bbF != bbG {
		goto t5
	}
	bbI = m.Env.PyDict_SetItem(m, Gq, aiy, aI)
	a = m.M
	aiz = bbI
t6:
	if 0 <= aiz {
		goto t7
	}
	k4 = 0
	c = A
	j = 3941
	d = k4
	e = k4
	f = k4
	g = k4
	h = k4
	i = aI
	k = l
	goto a
t5:
	bbJ = m.Env.PyObject_SetItem(m, Gq, aiy, aI)
	a = m.M
	aiz = bbJ
	goto t6
t7:
	aiA = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aiA {
		goto ip
	}
	aiB = aiA + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aiB
	if aiB != 0 {
		goto ip
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ip:
	aiC = 0
	k5 = m.G1
	bbK = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[523])))
	bbL = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[72])))
	bbM = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[1])))
	bbN = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[524])))
	aJ = Fn391(m, k5+658672, aiC, bbK, bbL, bbM, bbN)
	a = m.M
	if aJ == 0 {
		k6 = 0
		c = A
		j = 3943
		d = k6
		e = k6
		f = k6
		g = k6
		h = k6
		i = aiC
		k = l
		goto a
	}
	bbO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	Gr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bbP = *(*int32)(unsafe.Add(a, uint32(Gr)+4))
	bbQ = m.G9
	bbR = m.G1
	aiD = *(*int32)(unsafe.Add(a, uint32(bbR)+uint32(_consts[525])))
	if bbP != bbQ {
		goto t8
	}
	bbS = m.Env.PyDict_SetItem(m, Gr, aiD, aJ)
	a = m.M
	aiE = bbS
t9:
	if 0 <= aiE {
		goto ua
	}
	k7 = 0
	c = A
	j = 3943
	d = k7
	e = k7
	f = k7
	g = k7
	h = k7
	i = aJ
	k = l
	goto a
t8:
	bbT = m.Env.PyObject_SetItem(m, Gr, aiD, aJ)
	a = m.M
	aiE = bbT
	goto t9
ua:
	aiF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aiF {
		goto iq
	}
	aiG = aiF + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aiG
	if aiG != 0 {
		goto iq
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
iq:
	aiH = 0
	k8 = m.G1
	bbU = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[526])))
	bbV = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[72])))
	bbW = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[1])))
	bbX = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[527])))
	aK = Fn391(m, k8+658688, aiH, bbU, bbV, bbW, bbX)
	a = m.M
	if aK == 0 {
		k9 = 0
		c = A
		j = 3947
		d = k9
		e = k9
		f = k9
		g = k9
		h = k9
		i = aiH
		k = l
		goto a
	}
	bbY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	Gs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bbZ = *(*int32)(unsafe.Add(a, uint32(Gs)+4))
	bb0 = m.G9
	bb1 = m.G1
	aiI = *(*int32)(unsafe.Add(a, uint32(bb1)+uint32(_consts[528])))
	if bbZ != bb0 {
		goto ub
	}
	bb2 = m.Env.PyDict_SetItem(m, Gs, aiI, aK)
	a = m.M
	aiJ = bb2
uc:
	if 0 <= aiJ {
		goto ud
	}
	la = 0
	c = A
	j = 3947
	d = la
	e = la
	f = la
	g = la
	h = la
	i = aK
	k = l
	goto a
ub:
	bb3 = m.Env.PyObject_SetItem(m, Gs, aiI, aK)
	a = m.M
	aiJ = bb3
	goto uc
ud:
	aiK = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aiK {
		goto ir
	}
	aiL = aiK + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aiL
	if aiL != 0 {
		goto ir
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ir:
	bb4 = m.G1
	bb5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bb6 = *(*int32)(unsafe.Add(a, uint32(bb4)+uint32(_consts[518])))
	bb7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dh = Fn399(m, bb5, bb6, A, bb7)
	a = m.M
	if dh == 0 {
		em = A
		en = Gm
		eo = 0
		ep = l
		goto p
	}
	bb8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dh)
	a = m.M
	aiM = m.G1
	bb9 = *(*int32)(unsafe.Add(a, uint32(aiM)+uint32(_consts[1])))
	bca = *(*int32)(unsafe.Add(a, uint32(aiM)+uint32(_consts[518])))
	bcb = m.Env.PyDict_SetItem(m, bb9, bca, dh)
	a = m.M
	if bcb < 0 {
		sQ = dh
		goto E
	}
	aiN = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < aiN {
		goto is
	}
	aiO = aiN + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = aiO
	if aiO != 0 {
		goto is
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
is:
	Gt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aiP = *(*int32)(unsafe.Add(a, uint32(Gt)))
	if 1073741823 < aiP {
		goto it
	}
	aiQ = aiP + -1
	*(*int32)(unsafe.Add(a, uint32(Gt))) = aiQ
	if aiQ != 0 {
		goto it
	}
	m.Env.X_Py_Dealloc(m, Gt)
	a = m.M
it:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Gu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aiR = *(*int32)(unsafe.Add(a, uint32(Gu)))
	if 1073741823 < aiR {
		goto iu
	}
	aiS = aiR + -1
	*(*int32)(unsafe.Add(a, uint32(Gu))) = aiS
	if aiS != 0 {
		goto iu
	}
	m.Env.X_Py_Dealloc(m, Gu)
	a = m.M
iu:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aiT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aiT {
		goto iv
	}
	aiU = aiT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aiU
	if aiU != 0 {
		goto iv
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
iv:
	r5 = 3950
	r6 = 0
	bcc = m.G1
	bcd = *(*int32)(unsafe.Add(a, uint32(bcc)+uint32(_consts[529])))
	n = Fn396(m, bcd)
	a = m.M
	if n == r6 {
		azd = r5
		aze = r6
		goto io
	}
	Gv = Fn397(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Gv
	if Gv == 0 {
		KU = r6
		goto ag
	}
	Gw = m.G1
	aiV = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[17])))
	bce = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[72])))
	bcf = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[530])))
	Gx = Fn398(m, Gv, n, aiV, aiV, bce, bcf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Gx
	if Gx == 0 {
		KU = r6
		goto ag
	}
	bcg = m.G1
	aiW = *(*int32)(unsafe.Add(a, uint32(bcg)+uint32(_consts[529])))
	if n == aiW {
		goto ue
	}
	aiX = 0
	bch = m.G1
	bci = m.Env.PyDict_SetItemString(m, Gx, bch+106098, aiW)
	a = m.M
	if bci < aiX {
		KU = aiX
		goto ag
	}
ue:
	aiY = 0
	lb = m.G1
	bcj = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[531])))
	bck = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[72])))
	bcl = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[1])))
	bcm = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[532])))
	af = Fn391(m, lb+658704, aiY, bcj, bck, bcl, bcm)
	a = m.M
	if af != 0 {
		goto uf
	}
	lc = 0
	c = n
	j = 3969
	d = lc
	e = lc
	f = lc
	g = lc
	h = lc
	i = aiY
	k = l
	goto a
ag:
	eq = n
	er = r5
	es = 0
	et = KU
	eu = l
	goto o
uf:
	bcn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	bco = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(bco)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = Gy
	aiZ = *(*int32)(unsafe.Add(a, uint32(Gy)))
	if 1073741823 < aiZ {
		goto ug
	}
	*(*int32)(unsafe.Add(a, uint32(Gy))) = aiZ + 1
ug:
	Gz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bcp = *(*int32)(unsafe.Add(a, uint32(Gz)+4))
	bcq = m.G9
	bcr = m.G1
	ai0 = *(*int32)(unsafe.Add(a, uint32(bcr)+uint32(_consts[522])))
	if bcp != bcq {
		goto uh
	}
	bcs = m.Env.PyDict_SetItem(m, Gz, ai0, af)
	a = m.M
	ai1 = bcs
ui:
	if 0 <= ai1 {
		goto uj
	}
	ld = 0
	c = n
	j = 3969
	d = ld
	e = ld
	f = ld
	g = ld
	h = ld
	i = af
	k = l
	goto a
uh:
	bct = m.Env.PyObject_SetItem(m, Gz, ai0, af)
	a = m.M
	ai1 = bct
	goto ui
uj:
	ai2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ai2 {
		goto iw
	}
	ai3 = ai2 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ai3
	if ai3 != 0 {
		goto iw
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
iw:
	ai4 = 0
	le = m.G1
	bcu = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[534])))
	bcv = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[72])))
	bcw = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[1])))
	bcx = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[535])))
	aL = Fn391(m, le+658720, ai4, bcu, bcv, bcw, bcx)
	a = m.M
	if aL == 0 {
		lf = 0
		c = n
		j = 4005
		d = lf
		e = lf
		f = lf
		g = lf
		h = lf
		i = ai4
		k = l
		goto a
	}
	bcy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	GA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bcz = *(*int32)(unsafe.Add(a, uint32(GA)+4))
	bcA = m.G9
	bcB = m.G1
	ai5 = *(*int32)(unsafe.Add(a, uint32(bcB)+uint32(_consts[536])))
	if bcz != bcA {
		goto uk
	}
	bcC = m.Env.PyDict_SetItem(m, GA, ai5, aL)
	a = m.M
	ai6 = bcC
ul:
	if 0 <= ai6 {
		goto um
	}
	lg = 0
	c = n
	j = 4005
	d = lg
	e = lg
	f = lg
	g = lg
	h = lg
	i = aL
	k = l
	goto a
uk:
	bcD = m.Env.PyObject_SetItem(m, GA, ai5, aL)
	a = m.M
	ai6 = bcD
	goto ul
um:
	ai7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ai7 {
		goto ix
	}
	ai8 = ai7 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ai8
	if ai8 != 0 {
		goto ix
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ix:
	ai9 = 0
	lh = m.G1
	bcE = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[537])))
	bcF = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[72])))
	bcG = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[1])))
	bcH = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[538])))
	aM = Fn391(m, lh+658736, ai9, bcE, bcF, bcG, bcH)
	a = m.M
	if aM == 0 {
		li = 0
		c = n
		j = 4019
		d = li
		e = li
		f = li
		g = li
		h = li
		i = ai9
		k = l
		goto a
	}
	bcI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	GB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bcJ = *(*int32)(unsafe.Add(a, uint32(GB)+4))
	bcK = m.G9
	bcL = m.G1
	aja = *(*int32)(unsafe.Add(a, uint32(bcL)+uint32(_consts[539])))
	if bcJ != bcK {
		goto un
	}
	bcM = m.Env.PyDict_SetItem(m, GB, aja, aM)
	a = m.M
	ajb = bcM
uo:
	if 0 <= ajb {
		goto up
	}
	lj = 0
	c = n
	j = 4019
	d = lj
	e = lj
	f = lj
	g = lj
	h = lj
	i = aM
	k = l
	goto a
un:
	bcN = m.Env.PyObject_SetItem(m, GB, aja, aM)
	a = m.M
	ajb = bcN
	goto uo
up:
	ajc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ajc {
		goto iy
	}
	ajd = ajc + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ajd
	if ajd != 0 {
		goto iy
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
iy:
	aje = 0
	lk = m.G1
	bcO = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[540])))
	bcP = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[72])))
	bcQ = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[1])))
	bcR = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[541])))
	aN = Fn391(m, lk+658752, aje, bcO, bcP, bcQ, bcR)
	a = m.M
	if aN == 0 {
		ll = 0
		c = n
		j = 4030
		d = ll
		e = ll
		f = ll
		g = ll
		h = ll
		i = aje
		k = l
		goto a
	}
	bcS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	GC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bcT = *(*int32)(unsafe.Add(a, uint32(GC)+4))
	bcU = m.G9
	bcV = m.G1
	ajf = *(*int32)(unsafe.Add(a, uint32(bcV)+uint32(_consts[542])))
	if bcT != bcU {
		goto uq
	}
	bcW = m.Env.PyDict_SetItem(m, GC, ajf, aN)
	a = m.M
	ajg = bcW
ur:
	if 0 <= ajg {
		goto us
	}
	lm = 0
	c = n
	j = 4030
	d = lm
	e = lm
	f = lm
	g = lm
	h = lm
	i = aN
	k = l
	goto a
uq:
	bcX = m.Env.PyObject_SetItem(m, GC, ajf, aN)
	a = m.M
	ajg = bcX
	goto ur
us:
	ajh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ajh {
		goto iz
	}
	aji = ajh + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = aji
	if aji != 0 {
		goto iz
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
iz:
	ajj = 0
	ln = m.G1
	bcY = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[543])))
	bcZ = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[72])))
	bc0 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[1])))
	bc1 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[544])))
	aO = Fn391(m, ln+658768, ajj, bcY, bcZ, bc0, bc1)
	a = m.M
	if aO == 0 {
		lo = 0
		c = n
		j = 4055
		d = lo
		e = lo
		f = lo
		g = lo
		h = lo
		i = ajj
		k = l
		goto a
	}
	bc2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	GD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bc3 = *(*int32)(unsafe.Add(a, uint32(GD)+4))
	bc4 = m.G9
	bc5 = m.G1
	ajk = *(*int32)(unsafe.Add(a, uint32(bc5)+uint32(_consts[545])))
	if bc3 != bc4 {
		goto ut
	}
	bc6 = m.Env.PyDict_SetItem(m, GD, ajk, aO)
	a = m.M
	ajl = bc6
uu:
	if 0 <= ajl {
		goto uv
	}
	lp = 0
	c = n
	j = 4055
	d = lp
	e = lp
	f = lp
	g = lp
	h = lp
	i = aO
	k = l
	goto a
ut:
	bc7 = m.Env.PyObject_SetItem(m, GD, ajk, aO)
	a = m.M
	ajl = bc7
	goto uu
uv:
	ajm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ajm {
		goto iA
	}
	ajn = ajm + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ajn
	if ajn != 0 {
		goto iA
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
iA:
	ajo = 0
	lq = m.G1
	bc8 = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[546])))
	bc9 = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[72])))
	bda = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[1])))
	bdb = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[547])))
	aP = Fn391(m, lq+658784, ajo, bc8, bc9, bda, bdb)
	a = m.M
	if aP == 0 {
		lr = 0
		c = n
		j = 4059
		d = lr
		e = lr
		f = lr
		g = lr
		h = lr
		i = ajo
		k = l
		goto a
	}
	bdc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	GE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bdd = *(*int32)(unsafe.Add(a, uint32(GE)+4))
	bde = m.G9
	bdf = m.G1
	ajp = *(*int32)(unsafe.Add(a, uint32(bdf)+uint32(_consts[502])))
	if bdd != bde {
		goto uw
	}
	bdg = m.Env.PyDict_SetItem(m, GE, ajp, aP)
	a = m.M
	ajq = bdg
ux:
	if 0 <= ajq {
		goto uy
	}
	ls = 0
	c = n
	j = 4059
	d = ls
	e = ls
	f = ls
	g = ls
	h = ls
	i = aP
	k = l
	goto a
uw:
	bdh = m.Env.PyObject_SetItem(m, GE, ajp, aP)
	a = m.M
	ajq = bdh
	goto ux
uy:
	ajr = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ajr {
		goto iB
	}
	ajs = ajr + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ajs
	if ajs != 0 {
		goto iB
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
iB:
	ajt = 0
	lt = m.G1
	bdi = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[548])))
	bdj = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[72])))
	bdk = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[1])))
	bdl = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[549])))
	aQ = Fn391(m, lt+658800, ajt, bdi, bdj, bdk, bdl)
	a = m.M
	if aQ == 0 {
		lu = 0
		c = n
		j = 4066
		d = lu
		e = lu
		f = lu
		g = lu
		h = lu
		i = ajt
		k = l
		goto a
	}
	bdm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	GF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bdn = *(*int32)(unsafe.Add(a, uint32(GF)+4))
	bdo = m.G9
	bdp = m.G1
	aju = *(*int32)(unsafe.Add(a, uint32(bdp)+uint32(_consts[206])))
	if bdn != bdo {
		goto uz
	}
	bdq = m.Env.PyDict_SetItem(m, GF, aju, aQ)
	a = m.M
	ajv = bdq
uA:
	if 0 <= ajv {
		goto uB
	}
	lv = 0
	c = n
	j = 4066
	d = lv
	e = lv
	f = lv
	g = lv
	h = lv
	i = aQ
	k = l
	goto a
uz:
	bdr = m.Env.PyObject_SetItem(m, GF, aju, aQ)
	a = m.M
	ajv = bdr
	goto uA
uB:
	ajw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ajw {
		goto iC
	}
	ajx = ajw + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ajx
	if ajx != 0 {
		goto iC
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
iC:
	ajy = 0
	lw = m.G1
	bds = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[550])))
	bdt = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[72])))
	bdu = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[1])))
	bdv = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[551])))
	aR = Fn391(m, lw+658816, ajy, bds, bdt, bdu, bdv)
	a = m.M
	if aR == 0 {
		lx = 0
		c = n
		j = 4079
		d = lx
		e = lx
		f = lx
		g = lx
		h = lx
		i = ajy
		k = l
		goto a
	}
	bdw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	GG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bdx = *(*int32)(unsafe.Add(a, uint32(GG)+4))
	bdy = m.G9
	bdz = m.G1
	ajz = *(*int32)(unsafe.Add(a, uint32(bdz)+uint32(_consts[552])))
	if bdx != bdy {
		goto uC
	}
	bdA = m.Env.PyDict_SetItem(m, GG, ajz, aR)
	a = m.M
	ajA = bdA
uD:
	if 0 <= ajA {
		goto uE
	}
	ly = 0
	c = n
	j = 4079
	d = ly
	e = ly
	f = ly
	g = ly
	h = ly
	i = aR
	k = l
	goto a
uC:
	bdB = m.Env.PyObject_SetItem(m, GG, ajz, aR)
	a = m.M
	ajA = bdB
	goto uD
uE:
	ajB = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ajB {
		goto iD
	}
	ajC = ajB + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ajC
	if ajC != 0 {
		goto iD
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
iD:
	ajD = 0
	lz = m.G1
	bdC = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[553])))
	bdD = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[72])))
	bdE = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[1])))
	bdF = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[554])))
	aS = Fn391(m, lz+658832, ajD, bdC, bdD, bdE, bdF)
	a = m.M
	if aS == 0 {
		lA = 0
		c = n
		j = 4084
		d = lA
		e = lA
		f = lA
		g = lA
		h = lA
		i = ajD
		k = l
		goto a
	}
	bdG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	GH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bdH = *(*int32)(unsafe.Add(a, uint32(GH)+4))
	bdI = m.G9
	bdJ = m.G1
	ajE = *(*int32)(unsafe.Add(a, uint32(bdJ)+uint32(_consts[555])))
	if bdH != bdI {
		goto uF
	}
	bdK = m.Env.PyDict_SetItem(m, GH, ajE, aS)
	a = m.M
	ajF = bdK
uG:
	if 0 <= ajF {
		goto uH
	}
	lB = 0
	c = n
	j = 4084
	d = lB
	e = lB
	f = lB
	g = lB
	h = lB
	i = aS
	k = l
	goto a
uF:
	bdL = m.Env.PyObject_SetItem(m, GH, ajE, aS)
	a = m.M
	ajF = bdL
	goto uG
uH:
	ajG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ajG {
		goto iE
	}
	ajH = ajG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ajH
	if ajH != 0 {
		goto iE
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
iE:
	ajI = 0
	lC = m.G1
	bdM = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[556])))
	bdN = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[72])))
	bdO = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[1])))
	bdP = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[557])))
	aT = Fn391(m, lC+658848, ajI, bdM, bdN, bdO, bdP)
	a = m.M
	if aT == 0 {
		lD = 0
		c = n
		j = 4089
		d = lD
		e = lD
		f = lD
		g = lD
		h = lD
		i = ajI
		k = l
		goto a
	}
	bdQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	GI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bdR = *(*int32)(unsafe.Add(a, uint32(GI)+4))
	bdS = m.G9
	bdT = m.G1
	ajJ = *(*int32)(unsafe.Add(a, uint32(bdT)+uint32(_consts[558])))
	if bdR != bdS {
		goto uI
	}
	bdU = m.Env.PyDict_SetItem(m, GI, ajJ, aT)
	a = m.M
	ajK = bdU
uJ:
	if 0 <= ajK {
		goto uK
	}
	lE = 0
	c = n
	j = 4089
	d = lE
	e = lE
	f = lE
	g = lE
	h = lE
	i = aT
	k = l
	goto a
uI:
	bdV = m.Env.PyObject_SetItem(m, GI, ajJ, aT)
	a = m.M
	ajK = bdV
	goto uJ
uK:
	ajL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ajL {
		goto iF
	}
	ajM = ajL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ajM
	if ajM != 0 {
		goto iF
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
iF:
	lF = m.G1
	bdW = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[559])))
	bdX = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[72])))
	bdY = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[1])))
	bdZ = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[560])))
	aU = Fn391(m, lF+658864, 0, bdW, bdX, bdY, bdZ)
	a = m.M
	if aU == 0 {
		fX = 0
		c = n
		j = 4096
		d = fX
		e = fX
		f = fX
		g = fX
		h = fX
		i = fX
		k = l
		goto a
	}
	bd0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	GJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bd1 = *(*int32)(unsafe.Add(a, uint32(GJ)+4))
	bd2 = m.G9
	bd3 = m.G1
	ajN = *(*int32)(unsafe.Add(a, uint32(bd3)+uint32(_consts[561])))
	if bd1 != bd2 {
		goto uL
	}
	bd4 = m.Env.PyDict_SetItem(m, GJ, ajN, aU)
	a = m.M
	ajO = bd4
uM:
	if 0 <= ajO {
		goto uN
	}
	lG = 0
	c = n
	j = 4096
	d = lG
	e = lG
	f = lG
	g = lG
	h = lG
	i = aU
	k = l
	goto a
uL:
	bd5 = m.Env.PyObject_SetItem(m, GJ, ajN, aU)
	a = m.M
	ajO = bd5
	goto uM
uN:
	ajP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ajP {
		goto iG
	}
	ajQ = ajP + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ajQ
	if ajQ != 0 {
		goto iG
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
iG:
	bd6 = m.G1
	bd7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bd8 = *(*int32)(unsafe.Add(a, uint32(bd6)+uint32(_consts[561])))
	ajR = m.Env.PyObject_GetItem(m, bd7, bd8)
	a = m.M
	if ajR != 0 {
		di = ajR
		goto iH
	}
	bd9 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bea = *(*int32)(unsafe.Add(a, uint32(bd9)+uint32(_consts[561])))
	ajS = Fn383(m, bea)
	a = m.M
	if ajS != 0 {
		di = ajS
		goto iH
	}
	H7 = 4103
iI:
	em = n
	en = H7
	eo = 0
	ep = l
	goto p
iJ:
	Lv = n
	Lw = aza
	Lx = 0
	Ly = azb
	Lz = azc
	LA = l
	goto X
uO:
	bpW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dk)
	a = m.M
	aoI = m.G1
	bpX = *(*int32)(unsafe.Add(a, uint32(aoI)+uint32(_consts[1])))
	bpY = *(*int32)(unsafe.Add(a, uint32(aoI)+uint32(_consts[17])))
	bpZ = m.Env.PyDict_SetItem(m, bpX, bpY, dk)
	a = m.M
	if 0 <= bpZ {
		goto uP
	}
	nY = 0
	c = n
	j = r5
	d = nY
	e = nY
	f = nY
	g = nY
	h = nY
	i = dk
	k = l
	goto a
iH:
	GK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	beb = *(*int32)(unsafe.Add(a, uint32(GK)+4))
	bec = m.G9
	bed = m.G1
	ajT = *(*int32)(unsafe.Add(a, uint32(bed)+uint32(_consts[505])))
	if beb != bec {
		goto uQ
	}
	bee = m.Env.PyDict_SetItem(m, GK, ajT, di)
	a = m.M
	ajU = bee
uR:
	ajV = 0
	if ajV <= ajU {
		goto uS
	}
	aza = 4103
	azb = ajV
	azc = di
	goto iJ
uQ:
	bef = m.Env.PyObject_SetItem(m, GK, ajT, di)
	a = m.M
	ajU = bef
	goto uR
uS:
	ajW = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < ajW {
		goto iK
	}
	ajX = ajW + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = ajX
	if ajX != 0 {
		goto iK
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
iK:
	lH = m.G1
	beg = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[562])))
	beh = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[72])))
	bei = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[1])))
	bej = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[563])))
	ag = Fn391(m, lH+658880, 0, beg, beh, bei, bej)
	a = m.M
	if ag == 0 {
		fY = 0
		c = n
		j = 4105
		d = fY
		e = fY
		f = fY
		g = fY
		h = fY
		i = fY
		k = l
		goto a
	}
	bek = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	bel = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(bel)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(ag)+64)) = GL
	ajY = *(*int32)(unsafe.Add(a, uint32(GL)))
	if 1073741823 < ajY {
		goto uT
	}
	*(*int32)(unsafe.Add(a, uint32(GL))) = ajY + 1
uT:
	GM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bem = *(*int32)(unsafe.Add(a, uint32(GM)+4))
	ben = m.G9
	beo = m.G1
	ajZ = *(*int32)(unsafe.Add(a, uint32(beo)+uint32(_consts[564])))
	if bem != ben {
		goto uU
	}
	bep = m.Env.PyDict_SetItem(m, GM, ajZ, ag)
	a = m.M
	aj0 = bep
uV:
	if 0 <= aj0 {
		goto uW
	}
	lI = 0
	c = n
	j = 4105
	d = lI
	e = lI
	f = lI
	g = lI
	h = lI
	i = ag
	k = l
	goto a
uU:
	beq = m.Env.PyObject_SetItem(m, GM, ajZ, ag)
	a = m.M
	aj0 = beq
	goto uV
uW:
	aj1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aj1 {
		goto iL
	}
	aj2 = aj1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = aj2
	if aj2 != 0 {
		goto iL
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
iL:
	lJ = m.G1
	ber = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[565])))
	bes = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[72])))
	bet = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[1])))
	beu = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[566])))
	aV = Fn391(m, lJ+658896, 0, ber, bes, bet, beu)
	a = m.M
	if aV == 0 {
		fZ = 0
		c = n
		j = 4127
		d = fZ
		e = fZ
		f = fZ
		g = fZ
		h = fZ
		i = fZ
		k = l
		goto a
	}
	bev = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	GN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bew = *(*int32)(unsafe.Add(a, uint32(GN)+4))
	bex = m.G9
	bey = m.G1
	aj3 = *(*int32)(unsafe.Add(a, uint32(bey)+uint32(_consts[567])))
	if bew != bex {
		goto uX
	}
	bez = m.Env.PyDict_SetItem(m, GN, aj3, aV)
	a = m.M
	aj4 = bez
uY:
	if 0 <= aj4 {
		goto uZ
	}
	lK = 0
	c = n
	j = 4127
	d = lK
	e = lK
	f = lK
	g = lK
	h = lK
	i = aV
	k = l
	goto a
uX:
	beA = m.Env.PyObject_SetItem(m, GN, aj3, aV)
	a = m.M
	aj4 = beA
	goto uY
uZ:
	aj5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aj5 {
		goto iM
	}
	aj6 = aj5 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aj6
	if aj6 != 0 {
		goto iM
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
iM:
	lL = m.G1
	beB = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[568])))
	beC = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[72])))
	beD = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[1])))
	beE = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[569])))
	aW = Fn391(m, lL+658912, 0, beB, beC, beD, beE)
	a = m.M
	if aW == 0 {
		f0 = 0
		c = n
		j = 4131
		d = f0
		e = f0
		f = f0
		g = f0
		h = f0
		i = f0
		k = l
		goto a
	}
	beF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	GO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	beG = *(*int32)(unsafe.Add(a, uint32(GO)+4))
	beH = m.G9
	beI = m.G1
	aj7 = *(*int32)(unsafe.Add(a, uint32(beI)+uint32(_consts[570])))
	if beG != beH {
		goto u0
	}
	beJ = m.Env.PyDict_SetItem(m, GO, aj7, aW)
	a = m.M
	aj8 = beJ
u1:
	if 0 <= aj8 {
		goto u2
	}
	lM = 0
	c = n
	j = 4131
	d = lM
	e = lM
	f = lM
	g = lM
	h = lM
	i = aW
	k = l
	goto a
u0:
	beK = m.Env.PyObject_SetItem(m, GO, aj7, aW)
	a = m.M
	aj8 = beK
	goto u1
u2:
	aj9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aj9 {
		goto iN
	}
	aka = aj9 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aka
	if aka != 0 {
		goto iN
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
iN:
	lN = m.G1
	beL = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[571])))
	beM = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[72])))
	beN = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[1])))
	beO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[572])))
	aX = Fn391(m, lN+658928, 0, beL, beM, beN, beO)
	a = m.M
	if aX == 0 {
		f1 = 0
		c = n
		j = 4138
		d = f1
		e = f1
		f = f1
		g = f1
		h = f1
		i = f1
		k = l
		goto a
	}
	beP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	GP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	beQ = *(*int32)(unsafe.Add(a, uint32(GP)+4))
	beR = m.G9
	beS = m.G1
	akb = *(*int32)(unsafe.Add(a, uint32(beS)+uint32(_consts[573])))
	if beQ != beR {
		goto u3
	}
	beT = m.Env.PyDict_SetItem(m, GP, akb, aX)
	a = m.M
	akc = beT
u4:
	if 0 <= akc {
		goto u5
	}
	lO = 0
	c = n
	j = 4138
	d = lO
	e = lO
	f = lO
	g = lO
	h = lO
	i = aX
	k = l
	goto a
u3:
	beU = m.Env.PyObject_SetItem(m, GP, akb, aX)
	a = m.M
	akc = beU
	goto u4
u5:
	akd = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < akd {
		goto iO
	}
	ake = akd + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ake
	if ake != 0 {
		goto iO
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
iO:
	GQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	beV = *(*int32)(unsafe.Add(a, uint32(GQ)+4))
	beW = m.G9
	beX = m.G1
	akf = *(*int32)(unsafe.Add(a, uint32(beX)+uint32(_consts[197])))
	if beV != beW {
		goto u6
	}
	beY = m.G5
	beZ = m.Env.PyDict_SetItem(m, GQ, akf, beY)
	a = m.M
	akg = beZ
u7:
	akh = 0
	if akh <= akg {
		goto u8
	}
	em = n
	en = 4146
	eo = akh
	ep = l
	goto p
u6:
	be0 = m.G5
	be1 = m.Env.PyObject_SetItem(m, GQ, akf, be0)
	a = m.M
	akg = be1
	goto u7
u8:
	lP = m.G1
	be2 = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[574])))
	be3 = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[72])))
	be4 = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[1])))
	be5 = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[575])))
	aY = Fn391(m, lP+658944, 0, be2, be3, be4, be5)
	a = m.M
	if aY == 0 {
		f2 = 0
		c = n
		j = 4148
		d = f2
		e = f2
		f = f2
		g = f2
		h = f2
		i = f2
		k = l
		goto a
	}
	be6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	GR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	be7 = *(*int32)(unsafe.Add(a, uint32(GR)+4))
	be8 = m.G9
	be9 = m.G1
	aki = *(*int32)(unsafe.Add(a, uint32(be9)+uint32(_consts[576])))
	if be7 != be8 {
		goto u9
	}
	bfa = m.Env.PyDict_SetItem(m, GR, aki, aY)
	a = m.M
	akj = bfa
va:
	if 0 <= akj {
		goto vb
	}
	lQ = 0
	c = n
	j = 4148
	d = lQ
	e = lQ
	f = lQ
	g = lQ
	h = lQ
	i = aY
	k = l
	goto a
u9:
	bfb = m.Env.PyObject_SetItem(m, GR, aki, aY)
	a = m.M
	akj = bfb
	goto va
vb:
	akk = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < akk {
		goto iP
	}
	akl = akk + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = akl
	if akl != 0 {
		goto iP
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
iP:
	lR = m.G1
	bfc = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[577])))
	bfd = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[72])))
	bfe = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[1])))
	bff = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[578])))
	aZ = Fn391(m, lR+658960, 0, bfc, bfd, bfe, bff)
	a = m.M
	if aZ == 0 {
		f3 = 0
		c = n
		j = 4152
		d = f3
		e = f3
		f = f3
		g = f3
		h = f3
		i = f3
		k = l
		goto a
	}
	bfg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	GS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bfh = *(*int32)(unsafe.Add(a, uint32(GS)+4))
	bfi = m.G9
	bfj = m.G1
	akm = *(*int32)(unsafe.Add(a, uint32(bfj)+uint32(_consts[579])))
	if bfh != bfi {
		goto vc
	}
	bfk = m.Env.PyDict_SetItem(m, GS, akm, aZ)
	a = m.M
	akn = bfk
vd:
	if 0 <= akn {
		goto ve
	}
	lS = 0
	c = n
	j = 4152
	d = lS
	e = lS
	f = lS
	g = lS
	h = lS
	i = aZ
	k = l
	goto a
vc:
	bfl = m.Env.PyObject_SetItem(m, GS, akm, aZ)
	a = m.M
	akn = bfl
	goto vd
ve:
	ako = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ako {
		goto iQ
	}
	akp = ako + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = akp
	if akp != 0 {
		goto iQ
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
iQ:
	lT = m.G1
	bfm = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[580])))
	bfn = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[72])))
	bfo = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[1])))
	bfp = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[581])))
	a0 = Fn391(m, lT+658976, 0, bfm, bfn, bfo, bfp)
	a = m.M
	if a0 == 0 {
		f4 = 0
		c = n
		j = 4156
		d = f4
		e = f4
		f = f4
		g = f4
		h = f4
		i = f4
		k = l
		goto a
	}
	bfq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	GT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bfr = *(*int32)(unsafe.Add(a, uint32(GT)+4))
	bfs = m.G9
	bft = m.G1
	akq = *(*int32)(unsafe.Add(a, uint32(bft)+uint32(_consts[582])))
	if bfr != bfs {
		goto vf
	}
	bfu = m.Env.PyDict_SetItem(m, GT, akq, a0)
	a = m.M
	akr = bfu
vg:
	if 0 <= akr {
		goto vh
	}
	lU = 0
	c = n
	j = 4156
	d = lU
	e = lU
	f = lU
	g = lU
	h = lU
	i = a0
	k = l
	goto a
vf:
	bfv = m.Env.PyObject_SetItem(m, GT, akq, a0)
	a = m.M
	akr = bfv
	goto vg
vh:
	aks = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < aks {
		goto iR
	}
	akt = aks + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = akt
	if akt != 0 {
		goto iR
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
iR:
	lV = m.G1
	bfw = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[583])))
	bfx = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[72])))
	bfy = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[1])))
	bfz = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[584])))
	ah = Fn391(m, lV+658992, 0, bfw, bfx, bfy, bfz)
	a = m.M
	if ah == 0 {
		f5 = 0
		c = n
		j = 4175
		d = f5
		e = f5
		f = f5
		g = f5
		h = f5
		i = f5
		k = l
		goto a
	}
	bfA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	bfB = m.G1
	GU = *(*int32)(unsafe.Add(a, uint32(bfB)+uint32(_consts[585])))
	*(*int32)(unsafe.Add(a, uint32(ah)+64)) = GU
	aku = *(*int32)(unsafe.Add(a, uint32(GU)))
	if 1073741823 < aku {
		goto vi
	}
	*(*int32)(unsafe.Add(a, uint32(GU))) = aku + 1
vi:
	GV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bfC = *(*int32)(unsafe.Add(a, uint32(GV)+4))
	bfD = m.G9
	bfE = m.G1
	akv = *(*int32)(unsafe.Add(a, uint32(bfE)+uint32(_consts[586])))
	if bfC != bfD {
		goto vj
	}
	bfF = m.Env.PyDict_SetItem(m, GV, akv, ah)
	a = m.M
	akw = bfF
vk:
	if 0 <= akw {
		goto vl
	}
	lW = 0
	c = n
	j = 4175
	d = lW
	e = lW
	f = lW
	g = lW
	h = lW
	i = ah
	k = l
	goto a
vj:
	bfG = m.Env.PyObject_SetItem(m, GV, akv, ah)
	a = m.M
	akw = bfG
	goto vk
vl:
	akx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < akx {
		goto iS
	}
	aky = akx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = aky
	if aky != 0 {
		goto iS
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
iS:
	lX = m.G1
	bfH = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[587])))
	bfI = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[72])))
	bfJ = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[1])))
	bfK = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[588])))
	a1 = Fn391(m, lX+659008, 0, bfH, bfI, bfJ, bfK)
	a = m.M
	if a1 == 0 {
		f6 = 0
		c = n
		j = 4192
		d = f6
		e = f6
		f = f6
		g = f6
		h = f6
		i = f6
		k = l
		goto a
	}
	bfL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	GW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bfM = *(*int32)(unsafe.Add(a, uint32(GW)+4))
	bfN = m.G9
	bfO = m.G1
	akz = *(*int32)(unsafe.Add(a, uint32(bfO)+uint32(_consts[589])))
	if bfM != bfN {
		goto vm
	}
	bfP = m.Env.PyDict_SetItem(m, GW, akz, a1)
	a = m.M
	akA = bfP
vn:
	if 0 <= akA {
		goto vo
	}
	lY = 0
	c = n
	j = 4192
	d = lY
	e = lY
	f = lY
	g = lY
	h = lY
	i = a1
	k = l
	goto a
vm:
	bfQ = m.Env.PyObject_SetItem(m, GW, akz, a1)
	a = m.M
	akA = bfQ
	goto vn
vo:
	akB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < akB {
		goto iT
	}
	akC = akB + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = akC
	if akC != 0 {
		goto iT
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
iT:
	lZ = m.G1
	bfR = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[590])))
	bfS = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[72])))
	bfT = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[1])))
	bfU = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[591])))
	a2 = Fn391(m, lZ+659024, 0, bfR, bfS, bfT, bfU)
	a = m.M
	if a2 == 0 {
		f7 = 0
		c = n
		j = 4210
		d = f7
		e = f7
		f = f7
		g = f7
		h = f7
		i = f7
		k = l
		goto a
	}
	bfV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	GX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bfW = *(*int32)(unsafe.Add(a, uint32(GX)+4))
	bfX = m.G9
	bfY = m.G1
	akD = *(*int32)(unsafe.Add(a, uint32(bfY)+uint32(_consts[592])))
	if bfW != bfX {
		goto vp
	}
	bfZ = m.Env.PyDict_SetItem(m, GX, akD, a2)
	a = m.M
	akE = bfZ
vq:
	if 0 <= akE {
		goto vr
	}
	l1 = 0
	c = n
	j = 4210
	d = l1
	e = l1
	f = l1
	g = l1
	h = l1
	i = a2
	k = l
	goto a
vp:
	bf0 = m.Env.PyObject_SetItem(m, GX, akD, a2)
	a = m.M
	akE = bf0
	goto vq
vr:
	akF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < akF {
		goto iU
	}
	akG = akF + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = akG
	if akG != 0 {
		goto iU
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
iU:
	l2 = m.G1
	bf1 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[593])))
	bf2 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[72])))
	bf3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[1])))
	bf4 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[594])))
	a3 = Fn391(m, l2+659040, 0, bf1, bf2, bf3, bf4)
	a = m.M
	if a3 == 0 {
		f8 = 0
		c = n
		j = 4231
		d = f8
		e = f8
		f = f8
		g = f8
		h = f8
		i = f8
		k = l
		goto a
	}
	bf5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	GY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bf6 = *(*int32)(unsafe.Add(a, uint32(GY)+4))
	bf7 = m.G9
	bf8 = m.G1
	akH = *(*int32)(unsafe.Add(a, uint32(bf8)+uint32(_consts[595])))
	if bf6 != bf7 {
		goto vs
	}
	bf9 = m.Env.PyDict_SetItem(m, GY, akH, a3)
	a = m.M
	akI = bf9
vt:
	if 0 <= akI {
		goto vu
	}
	l3 = 0
	c = n
	j = 4231
	d = l3
	e = l3
	f = l3
	g = l3
	h = l3
	i = a3
	k = l
	goto a
vs:
	bga = m.Env.PyObject_SetItem(m, GY, akH, a3)
	a = m.M
	akI = bga
	goto vt
vu:
	akJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < akJ {
		goto iV
	}
	akK = akJ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = akK
	if akK != 0 {
		goto iV
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
iV:
	l4 = m.G1
	bgb = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[596])))
	bgc = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[72])))
	bgd = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[1])))
	bge = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[597])))
	a4 = Fn391(m, l4+659056, 0, bgb, bgc, bgd, bge)
	a = m.M
	if a4 == 0 {
		f9 = 0
		c = n
		j = 4252
		d = f9
		e = f9
		f = f9
		g = f9
		h = f9
		i = f9
		k = l
		goto a
	}
	bgf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	GZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bgg = *(*int32)(unsafe.Add(a, uint32(GZ)+4))
	bgh = m.G9
	bgi = m.G1
	akL = *(*int32)(unsafe.Add(a, uint32(bgi)+uint32(_consts[598])))
	if bgg != bgh {
		goto vv
	}
	bgj = m.Env.PyDict_SetItem(m, GZ, akL, a4)
	a = m.M
	akM = bgj
vw:
	if 0 <= akM {
		goto vx
	}
	l5 = 0
	c = n
	j = 4252
	d = l5
	e = l5
	f = l5
	g = l5
	h = l5
	i = a4
	k = l
	goto a
vv:
	bgk = m.Env.PyObject_SetItem(m, GZ, akL, a4)
	a = m.M
	akM = bgk
	goto vw
vx:
	akN = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < akN {
		goto iW
	}
	akO = akN + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = akO
	if akO != 0 {
		goto iW
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
iW:
	l6 = m.G1
	bgl = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[599])))
	bgm = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[72])))
	bgn = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[1])))
	bgo = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[600])))
	a5 = Fn391(m, l6+659072, 0, bgl, bgm, bgn, bgo)
	a = m.M
	if a5 == 0 {
		ga = 0
		c = n
		j = 4255
		d = ga
		e = ga
		f = ga
		g = ga
		h = ga
		i = ga
		k = l
		goto a
	}
	bgp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	G4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bgq = *(*int32)(unsafe.Add(a, uint32(G4)+4))
	bgr = m.G9
	bgs = m.G1
	akP = *(*int32)(unsafe.Add(a, uint32(bgs)+uint32(_consts[385])))
	if bgq != bgr {
		goto vy
	}
	bgt = m.Env.PyDict_SetItem(m, G4, akP, a5)
	a = m.M
	akQ = bgt
vz:
	if 0 <= akQ {
		goto vA
	}
	l7 = 0
	c = n
	j = 4255
	d = l7
	e = l7
	f = l7
	g = l7
	h = l7
	i = a5
	k = l
	goto a
vy:
	bgu = m.Env.PyObject_SetItem(m, G4, akP, a5)
	a = m.M
	akQ = bgu
	goto vz
vA:
	akR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < akR {
		goto iX
	}
	akS = akR + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = akS
	if akS != 0 {
		goto iX
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
iX:
	l8 = m.G1
	bgv = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[601])))
	bgw = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[72])))
	bgx = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[1])))
	bgy = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[602])))
	a6 = Fn391(m, l8+659088, 0, bgv, bgw, bgx, bgy)
	a = m.M
	if a6 == 0 {
		gb = 0
		c = n
		j = 4268
		d = gb
		e = gb
		f = gb
		g = gb
		h = gb
		i = gb
		k = l
		goto a
	}
	bgz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	Ha = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bgA = *(*int32)(unsafe.Add(a, uint32(Ha)+4))
	bgB = m.G9
	bgC = m.G1
	akT = *(*int32)(unsafe.Add(a, uint32(bgC)+uint32(_consts[194])))
	if bgA != bgB {
		goto vB
	}
	bgD = m.Env.PyDict_SetItem(m, Ha, akT, a6)
	a = m.M
	akU = bgD
vC:
	if 0 <= akU {
		goto vD
	}
	l9 = 0
	c = n
	j = 4268
	d = l9
	e = l9
	f = l9
	g = l9
	h = l9
	i = a6
	k = l
	goto a
vB:
	bgE = m.Env.PyObject_SetItem(m, Ha, akT, a6)
	a = m.M
	akU = bgE
	goto vC
vD:
	akV = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < akV {
		goto iY
	}
	akW = akV + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = akW
	if akW != 0 {
		goto iY
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
iY:
	ma = m.G1
	bgF = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[603])))
	bgG = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[72])))
	bgH = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[1])))
	bgI = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[604])))
	a7 = Fn391(m, ma+659104, 0, bgF, bgG, bgH, bgI)
	a = m.M
	if a7 == 0 {
		gc = 0
		c = n
		j = 4305
		d = gc
		e = gc
		f = gc
		g = gc
		h = gc
		i = gc
		k = l
		goto a
	}
	bgJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	Hb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bgK = *(*int32)(unsafe.Add(a, uint32(Hb)+4))
	bgL = m.G9
	bgM = m.G1
	akX = *(*int32)(unsafe.Add(a, uint32(bgM)+uint32(_consts[388])))
	if bgK != bgL {
		goto vE
	}
	bgN = m.Env.PyDict_SetItem(m, Hb, akX, a7)
	a = m.M
	akY = bgN
vF:
	if 0 <= akY {
		goto vG
	}
	mb = 0
	c = n
	j = 4305
	d = mb
	e = mb
	f = mb
	g = mb
	h = mb
	i = a7
	k = l
	goto a
vE:
	bgO = m.Env.PyObject_SetItem(m, Hb, akX, a7)
	a = m.M
	akY = bgO
	goto vF
vG:
	akZ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < akZ {
		goto iZ
	}
	ak0 = akZ + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ak0
	if ak0 != 0 {
		goto iZ
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
iZ:
	mc = m.G1
	bgP = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[605])))
	bgQ = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[72])))
	bgR = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[1])))
	bgS = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[606])))
	a8 = Fn391(m, mc+659120, 0, bgP, bgQ, bgR, bgS)
	a = m.M
	if a8 == 0 {
		gd = 0
		c = n
		j = 4340
		d = gd
		e = gd
		f = gd
		g = gd
		h = gd
		i = gd
		k = l
		goto a
	}
	bgT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	Hc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bgU = *(*int32)(unsafe.Add(a, uint32(Hc)+4))
	bgV = m.G9
	bgW = m.G1
	ak1 = *(*int32)(unsafe.Add(a, uint32(bgW)+uint32(_consts[391])))
	if bgU != bgV {
		goto vH
	}
	bgX = m.Env.PyDict_SetItem(m, Hc, ak1, a8)
	a = m.M
	ak2 = bgX
vI:
	if 0 <= ak2 {
		goto vJ
	}
	md = 0
	c = n
	j = 4340
	d = md
	e = md
	f = md
	g = md
	h = md
	i = a8
	k = l
	goto a
vH:
	bgY = m.Env.PyObject_SetItem(m, Hc, ak1, a8)
	a = m.M
	ak2 = bgY
	goto vI
vJ:
	ak3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ak3 {
		goto i0
	}
	ak4 = ak3 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ak4
	if ak4 != 0 {
		goto i0
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
i0:
	me = m.G1
	bgZ = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[607])))
	bg0 = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[72])))
	bg1 = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[1])))
	bg2 = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[608])))
	a9 = Fn391(m, me+659136, 0, bgZ, bg0, bg1, bg2)
	a = m.M
	if a9 == 0 {
		ge = 0
		c = n
		j = 4369
		d = ge
		e = ge
		f = ge
		g = ge
		h = ge
		i = ge
		k = l
		goto a
	}
	bg3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	Hd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bg4 = *(*int32)(unsafe.Add(a, uint32(Hd)+4))
	bg5 = m.G9
	bg6 = m.G1
	ak5 = *(*int32)(unsafe.Add(a, uint32(bg6)+uint32(_consts[394])))
	if bg4 != bg5 {
		goto vK
	}
	bg7 = m.Env.PyDict_SetItem(m, Hd, ak5, a9)
	a = m.M
	ak6 = bg7
vL:
	if 0 <= ak6 {
		goto vM
	}
	mf = 0
	c = n
	j = 4369
	d = mf
	e = mf
	f = mf
	g = mf
	h = mf
	i = a9
	k = l
	goto a
vK:
	bg8 = m.Env.PyObject_SetItem(m, Hd, ak5, a9)
	a = m.M
	ak6 = bg8
	goto vL
vM:
	ak7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ak7 {
		goto i1
	}
	ak8 = ak7 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ak8
	if ak8 != 0 {
		goto i1
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
i1:
	mg = m.G1
	bg9 = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[609])))
	bha = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[72])))
	bhb = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[1])))
	bhc = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[610])))
	ba = Fn391(m, mg+659152, 0, bg9, bha, bhb, bhc)
	a = m.M
	if ba == 0 {
		gf = 0
		c = n
		j = 4378
		d = gf
		e = gf
		f = gf
		g = gf
		h = gf
		i = gf
		k = l
		goto a
	}
	bhd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	He = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bhe = *(*int32)(unsafe.Add(a, uint32(He)+4))
	bhf = m.G9
	bhg = m.G1
	ak9 = *(*int32)(unsafe.Add(a, uint32(bhg)+uint32(_consts[397])))
	if bhe != bhf {
		goto vN
	}
	bhh = m.Env.PyDict_SetItem(m, He, ak9, ba)
	a = m.M
	ala = bhh
vO:
	if 0 <= ala {
		goto vP
	}
	mh = 0
	c = n
	j = 4378
	d = mh
	e = mh
	f = mh
	g = mh
	h = mh
	i = ba
	k = l
	goto a
vN:
	bhi = m.Env.PyObject_SetItem(m, He, ak9, ba)
	a = m.M
	ala = bhi
	goto vO
vP:
	alb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < alb {
		goto i2
	}
	alc = alb + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = alc
	if alc != 0 {
		goto i2
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
i2:
	mi = m.G1
	bhj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[611])))
	bhk = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[72])))
	bhl = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[1])))
	bhm = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[612])))
	bb = Fn391(m, mi+659168, 0, bhj, bhk, bhl, bhm)
	a = m.M
	if bb == 0 {
		gg = 0
		c = n
		j = 4391
		d = gg
		e = gg
		f = gg
		g = gg
		h = gg
		i = gg
		k = l
		goto a
	}
	bhn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	Hf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bho = *(*int32)(unsafe.Add(a, uint32(Hf)+4))
	bhp = m.G9
	bhq = m.G1
	ald = *(*int32)(unsafe.Add(a, uint32(bhq)+uint32(_consts[613])))
	if bho != bhp {
		goto vQ
	}
	bhr = m.Env.PyDict_SetItem(m, Hf, ald, bb)
	a = m.M
	ale = bhr
vR:
	if 0 <= ale {
		goto vS
	}
	mj = 0
	c = n
	j = 4391
	d = mj
	e = mj
	f = mj
	g = mj
	h = mj
	i = bb
	k = l
	goto a
vQ:
	bhs = m.Env.PyObject_SetItem(m, Hf, ald, bb)
	a = m.M
	ale = bhs
	goto vR
vS:
	alf = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < alf {
		goto i3
	}
	alg = alf + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = alg
	if alg != 0 {
		goto i3
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
i3:
	mk = m.G1
	bht = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[614])))
	bhu = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[72])))
	bhv = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[1])))
	bhw = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[615])))
	bc = Fn391(m, mk+659184, 0, bht, bhu, bhv, bhw)
	a = m.M
	if bc == 0 {
		gh = 0
		c = n
		j = 4404
		d = gh
		e = gh
		f = gh
		g = gh
		h = gh
		i = gh
		k = l
		goto a
	}
	bhx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	Hg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bhy = *(*int32)(unsafe.Add(a, uint32(Hg)+4))
	bhz = m.G9
	bhA = m.G1
	alh = *(*int32)(unsafe.Add(a, uint32(bhA)+uint32(_consts[400])))
	if bhy != bhz {
		goto vT
	}
	bhB = m.Env.PyDict_SetItem(m, Hg, alh, bc)
	a = m.M
	ali = bhB
vU:
	if 0 <= ali {
		goto vV
	}
	ml = 0
	c = n
	j = 4404
	d = ml
	e = ml
	f = ml
	g = ml
	h = ml
	i = bc
	k = l
	goto a
vT:
	bhC = m.Env.PyObject_SetItem(m, Hg, alh, bc)
	a = m.M
	ali = bhC
	goto vU
vV:
	alj = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < alj {
		goto i4
	}
	alk = alj + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = alk
	if alk != 0 {
		goto i4
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
i4:
	mm = m.G1
	bhD = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[616])))
	bhE = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[72])))
	bhF = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[1])))
	bhG = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[617])))
	bd = Fn391(m, mm+659200, 0, bhD, bhE, bhF, bhG)
	a = m.M
	if bd == 0 {
		gi = 0
		c = n
		j = 4417
		d = gi
		e = gi
		f = gi
		g = gi
		h = gi
		i = gi
		k = l
		goto a
	}
	bhH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	Hh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bhI = *(*int32)(unsafe.Add(a, uint32(Hh)+4))
	bhJ = m.G9
	bhK = m.G1
	all = *(*int32)(unsafe.Add(a, uint32(bhK)+uint32(_consts[403])))
	if bhI != bhJ {
		goto vW
	}
	bhL = m.Env.PyDict_SetItem(m, Hh, all, bd)
	a = m.M
	alm = bhL
vX:
	if 0 <= alm {
		goto vY
	}
	mn = 0
	c = n
	j = 4417
	d = mn
	e = mn
	f = mn
	g = mn
	h = mn
	i = bd
	k = l
	goto a
vW:
	bhM = m.Env.PyObject_SetItem(m, Hh, all, bd)
	a = m.M
	alm = bhM
	goto vX
vY:
	aln = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < aln {
		goto i5
	}
	alo = aln + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = alo
	if alo != 0 {
		goto i5
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
i5:
	mo = m.G1
	bhN = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[618])))
	bhO = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[72])))
	bhP = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[1])))
	bhQ = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[619])))
	be = Fn391(m, mo+659216, 0, bhN, bhO, bhP, bhQ)
	a = m.M
	if be == 0 {
		gj = 0
		c = n
		j = 4441
		d = gj
		e = gj
		f = gj
		g = gj
		h = gj
		i = gj
		k = l
		goto a
	}
	bhR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	Hi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bhS = *(*int32)(unsafe.Add(a, uint32(Hi)+4))
	bhT = m.G9
	bhU = m.G1
	alp = *(*int32)(unsafe.Add(a, uint32(bhU)+uint32(_consts[620])))
	if bhS != bhT {
		goto vZ
	}
	bhV = m.Env.PyDict_SetItem(m, Hi, alp, be)
	a = m.M
	alq = bhV
v0:
	if 0 <= alq {
		goto v1
	}
	mp = 0
	c = n
	j = 4441
	d = mp
	e = mp
	f = mp
	g = mp
	h = mp
	i = be
	k = l
	goto a
vZ:
	bhW = m.Env.PyObject_SetItem(m, Hi, alp, be)
	a = m.M
	alq = bhW
	goto v0
v1:
	alr = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < alr {
		goto i6
	}
	als = alr + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = als
	if als != 0 {
		goto i6
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
i6:
	mq = m.G1
	bhX = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[621])))
	bhY = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[72])))
	bhZ = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[1])))
	bh0 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[622])))
	bf = Fn391(m, mq+659232, 0, bhX, bhY, bhZ, bh0)
	a = m.M
	if bf == 0 {
		gk = 0
		c = n
		j = 4478
		d = gk
		e = gk
		f = gk
		g = gk
		h = gk
		i = gk
		k = l
		goto a
	}
	bh1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	Hj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bh2 = *(*int32)(unsafe.Add(a, uint32(Hj)+4))
	bh3 = m.G9
	bh4 = m.G1
	alt = *(*int32)(unsafe.Add(a, uint32(bh4)+uint32(_consts[623])))
	if bh2 != bh3 {
		goto v2
	}
	bh5 = m.Env.PyDict_SetItem(m, Hj, alt, bf)
	a = m.M
	alu = bh5
v3:
	if 0 <= alu {
		goto v4
	}
	mr = 0
	c = n
	j = 4478
	d = mr
	e = mr
	f = mr
	g = mr
	h = mr
	i = bf
	k = l
	goto a
v2:
	bh6 = m.Env.PyObject_SetItem(m, Hj, alt, bf)
	a = m.M
	alu = bh6
	goto v3
v4:
	alv = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < alv {
		goto i7
	}
	alw = alv + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = alw
	if alw != 0 {
		goto i7
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
i7:
	ms = m.G1
	bh7 = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[624])))
	bh8 = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[72])))
	bh9 = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[1])))
	bia = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[625])))
	bg = Fn391(m, ms+659248, 0, bh7, bh8, bh9, bia)
	a = m.M
	if bg == 0 {
		gl = 0
		c = n
		j = 4501
		d = gl
		e = gl
		f = gl
		g = gl
		h = gl
		i = gl
		k = l
		goto a
	}
	bib = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	Hk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bic = *(*int32)(unsafe.Add(a, uint32(Hk)+4))
	bid = m.G9
	bie = m.G1
	alx = *(*int32)(unsafe.Add(a, uint32(bie)+uint32(_consts[626])))
	if bic != bid {
		goto v5
	}
	bif = m.Env.PyDict_SetItem(m, Hk, alx, bg)
	a = m.M
	aly = bif
v6:
	if 0 <= aly {
		goto v7
	}
	mt = 0
	c = n
	j = 4501
	d = mt
	e = mt
	f = mt
	g = mt
	h = mt
	i = bg
	k = l
	goto a
v5:
	big = m.Env.PyObject_SetItem(m, Hk, alx, bg)
	a = m.M
	aly = big
	goto v6
v7:
	alz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < alz {
		goto i8
	}
	alA = alz + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = alA
	if alA != 0 {
		goto i8
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
i8:
	mu = m.G1
	bih = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[627])))
	bii = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[72])))
	bij = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[1])))
	bik = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[628])))
	bh = Fn391(m, mu+659264, 0, bih, bii, bij, bik)
	a = m.M
	if bh == 0 {
		gm = 0
		c = n
		j = 4522
		d = gm
		e = gm
		f = gm
		g = gm
		h = gm
		i = gm
		k = l
		goto a
	}
	bil = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	Hl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bim = *(*int32)(unsafe.Add(a, uint32(Hl)+4))
	bin = m.G9
	bio = m.G1
	alB = *(*int32)(unsafe.Add(a, uint32(bio)+uint32(_consts[406])))
	if bim != bin {
		goto v8
	}
	bip = m.Env.PyDict_SetItem(m, Hl, alB, bh)
	a = m.M
	alC = bip
v9:
	if 0 <= alC {
		goto wa
	}
	mv = 0
	c = n
	j = 4522
	d = mv
	e = mv
	f = mv
	g = mv
	h = mv
	i = bh
	k = l
	goto a
v8:
	biq = m.Env.PyObject_SetItem(m, Hl, alB, bh)
	a = m.M
	alC = biq
	goto v9
wa:
	alD = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < alD {
		goto i9
	}
	alE = alD + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = alE
	if alE != 0 {
		goto i9
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
i9:
	mw = m.G1
	bir = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[629])))
	bis = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[72])))
	bit = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[1])))
	biu = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[630])))
	bi = Fn391(m, mw+659280, 0, bir, bis, bit, biu)
	a = m.M
	if bi == 0 {
		gn = 0
		c = n
		j = 4546
		d = gn
		e = gn
		f = gn
		g = gn
		h = gn
		i = gn
		k = l
		goto a
	}
	biv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	Hm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	biw = *(*int32)(unsafe.Add(a, uint32(Hm)+4))
	bix = m.G9
	biy = m.G1
	alF = *(*int32)(unsafe.Add(a, uint32(biy)+uint32(_consts[330])))
	if biw != bix {
		goto wb
	}
	biz = m.Env.PyDict_SetItem(m, Hm, alF, bi)
	a = m.M
	alG = biz
wc:
	if 0 <= alG {
		goto wd
	}
	mx = 0
	c = n
	j = 4546
	d = mx
	e = mx
	f = mx
	g = mx
	h = mx
	i = bi
	k = l
	goto a
wb:
	biA = m.Env.PyObject_SetItem(m, Hm, alF, bi)
	a = m.M
	alG = biA
	goto wc
wd:
	alH = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < alH {
		goto ja
	}
	alI = alH + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = alI
	if alI != 0 {
		goto ja
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ja:
	my = m.G1
	biB = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[631])))
	biC = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[72])))
	biD = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[1])))
	biE = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[632])))
	bj = Fn391(m, my+659296, 0, biB, biC, biD, biE)
	a = m.M
	if bj == 0 {
		gp = 0
		c = n
		j = 4569
		d = gp
		e = gp
		f = gp
		g = gp
		h = gp
		i = gp
		k = l
		goto a
	}
	biF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	Hn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	biG = *(*int32)(unsafe.Add(a, uint32(Hn)+4))
	biH = m.G9
	biI = m.G1
	alJ = *(*int32)(unsafe.Add(a, uint32(biI)+uint32(_consts[409])))
	if biG != biH {
		goto we
	}
	biJ = m.Env.PyDict_SetItem(m, Hn, alJ, bj)
	a = m.M
	alK = biJ
wf:
	if 0 <= alK {
		goto wg
	}
	mz = 0
	c = n
	j = 4569
	d = mz
	e = mz
	f = mz
	g = mz
	h = mz
	i = bj
	k = l
	goto a
we:
	biK = m.Env.PyObject_SetItem(m, Hn, alJ, bj)
	a = m.M
	alK = biK
	goto wf
wg:
	alL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < alL {
		goto jb
	}
	alM = alL + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = alM
	if alM != 0 {
		goto jb
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
jb:
	mA = m.G1
	biL = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[633])))
	biM = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[72])))
	biN = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[1])))
	biO = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[634])))
	bk = Fn391(m, mA+659312, 0, biL, biM, biN, biO)
	a = m.M
	if bk == 0 {
		gq = 0
		c = n
		j = 4582
		d = gq
		e = gq
		f = gq
		g = gq
		h = gq
		i = gq
		k = l
		goto a
	}
	biP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	Ho = *(*int32)(unsafe.Add(a, uint32(b)+40))
	biQ = *(*int32)(unsafe.Add(a, uint32(Ho)+4))
	biR = m.G9
	biS = m.G1
	alN = *(*int32)(unsafe.Add(a, uint32(biS)+uint32(_consts[412])))
	if biQ != biR {
		goto wh
	}
	biT = m.Env.PyDict_SetItem(m, Ho, alN, bk)
	a = m.M
	alO = biT
wi:
	if 0 <= alO {
		goto wj
	}
	mB = 0
	c = n
	j = 4582
	d = mB
	e = mB
	f = mB
	g = mB
	h = mB
	i = bk
	k = l
	goto a
wh:
	biU = m.Env.PyObject_SetItem(m, Ho, alN, bk)
	a = m.M
	alO = biU
	goto wi
wj:
	alP = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < alP {
		goto jc
	}
	alQ = alP + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = alQ
	if alQ != 0 {
		goto jc
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
jc:
	mC = m.G1
	biV = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[635])))
	biW = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[72])))
	biX = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[1])))
	biY = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[636])))
	bl = Fn391(m, mC+659328, 0, biV, biW, biX, biY)
	a = m.M
	if bl == 0 {
		gr = 0
		c = n
		j = 4604
		d = gr
		e = gr
		f = gr
		g = gr
		h = gr
		i = gr
		k = l
		goto a
	}
	biZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	Hp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bi0 = *(*int32)(unsafe.Add(a, uint32(Hp)+4))
	bi1 = m.G9
	bi2 = m.G1
	alR = *(*int32)(unsafe.Add(a, uint32(bi2)+uint32(_consts[415])))
	if bi0 != bi1 {
		goto wk
	}
	bi3 = m.Env.PyDict_SetItem(m, Hp, alR, bl)
	a = m.M
	alS = bi3
wl:
	if 0 <= alS {
		goto wm
	}
	mD = 0
	c = n
	j = 4604
	d = mD
	e = mD
	f = mD
	g = mD
	h = mD
	i = bl
	k = l
	goto a
wk:
	bi4 = m.Env.PyObject_SetItem(m, Hp, alR, bl)
	a = m.M
	alS = bi4
	goto wl
wm:
	alT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < alT {
		goto jd
	}
	alU = alT + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = alU
	if alU != 0 {
		goto jd
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
jd:
	mE = m.G1
	bi5 = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[637])))
	bi6 = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[72])))
	bi7 = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[1])))
	bi8 = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[638])))
	bm = Fn391(m, mE+659344, 0, bi5, bi6, bi7, bi8)
	a = m.M
	if bm == 0 {
		gs = 0
		c = n
		j = 4619
		d = gs
		e = gs
		f = gs
		g = gs
		h = gs
		i = gs
		k = l
		goto a
	}
	bi9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	Hq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bja = *(*int32)(unsafe.Add(a, uint32(Hq)+4))
	bjb = m.G9
	bjc = m.G1
	alV = *(*int32)(unsafe.Add(a, uint32(bjc)+uint32(_consts[418])))
	if bja != bjb {
		goto wn
	}
	bjd = m.Env.PyDict_SetItem(m, Hq, alV, bm)
	a = m.M
	alW = bjd
wo:
	if 0 <= alW {
		goto wp
	}
	mF = 0
	c = n
	j = 4619
	d = mF
	e = mF
	f = mF
	g = mF
	h = mF
	i = bm
	k = l
	goto a
wn:
	bje = m.Env.PyObject_SetItem(m, Hq, alV, bm)
	a = m.M
	alW = bje
	goto wo
wp:
	alX = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < alX {
		goto je
	}
	alY = alX + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = alY
	if alY != 0 {
		goto je
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
je:
	mG = m.G1
	bjf = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[639])))
	bjg = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[72])))
	bjh = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[1])))
	bji = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[640])))
	bn = Fn391(m, mG+659360, 0, bjf, bjg, bjh, bji)
	a = m.M
	if bn == 0 {
		gt = 0
		c = n
		j = 4635
		d = gt
		e = gt
		f = gt
		g = gt
		h = gt
		i = gt
		k = l
		goto a
	}
	bjj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	Hr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bjk = *(*int32)(unsafe.Add(a, uint32(Hr)+4))
	bjl = m.G9
	bjm = m.G1
	alZ = *(*int32)(unsafe.Add(a, uint32(bjm)+uint32(_consts[421])))
	if bjk != bjl {
		goto wq
	}
	bjn = m.Env.PyDict_SetItem(m, Hr, alZ, bn)
	a = m.M
	al0 = bjn
wr:
	if 0 <= al0 {
		goto ws
	}
	mH = 0
	c = n
	j = 4635
	d = mH
	e = mH
	f = mH
	g = mH
	h = mH
	i = bn
	k = l
	goto a
wq:
	bjo = m.Env.PyObject_SetItem(m, Hr, alZ, bn)
	a = m.M
	al0 = bjo
	goto wr
ws:
	al1 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < al1 {
		goto jf
	}
	al2 = al1 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = al2
	if al2 != 0 {
		goto jf
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
jf:
	mI = m.G1
	bjp = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[641])))
	bjq = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[72])))
	bjr = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[1])))
	bjs = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[642])))
	bo = Fn391(m, mI+659376, 0, bjp, bjq, bjr, bjs)
	a = m.M
	if bo == 0 {
		gu = 0
		c = n
		j = 4658
		d = gu
		e = gu
		f = gu
		g = gu
		h = gu
		i = gu
		k = l
		goto a
	}
	bjt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	Hs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bju = *(*int32)(unsafe.Add(a, uint32(Hs)+4))
	bjv = m.G9
	bjw = m.G1
	al3 = *(*int32)(unsafe.Add(a, uint32(bjw)+uint32(_consts[424])))
	if bju != bjv {
		goto wt
	}
	bjx = m.Env.PyDict_SetItem(m, Hs, al3, bo)
	a = m.M
	al4 = bjx
wu:
	if 0 <= al4 {
		goto wv
	}
	mJ = 0
	c = n
	j = 4658
	d = mJ
	e = mJ
	f = mJ
	g = mJ
	h = mJ
	i = bo
	k = l
	goto a
wt:
	bjy = m.Env.PyObject_SetItem(m, Hs, al3, bo)
	a = m.M
	al4 = bjy
	goto wu
wv:
	al5 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < al5 {
		goto jg
	}
	al6 = al5 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = al6
	if al6 != 0 {
		goto jg
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
jg:
	mK = m.G1
	bjz = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[643])))
	bjA = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[72])))
	bjB = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[1])))
	bjC = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[644])))
	bp = Fn391(m, mK+659392, 0, bjz, bjA, bjB, bjC)
	a = m.M
	if bp == 0 {
		gv = 0
		c = n
		j = 4673
		d = gv
		e = gv
		f = gv
		g = gv
		h = gv
		i = gv
		k = l
		goto a
	}
	bjD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	Ht = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bjE = *(*int32)(unsafe.Add(a, uint32(Ht)+4))
	bjF = m.G9
	bjG = m.G1
	al7 = *(*int32)(unsafe.Add(a, uint32(bjG)+uint32(_consts[427])))
	if bjE != bjF {
		goto ww
	}
	bjH = m.Env.PyDict_SetItem(m, Ht, al7, bp)
	a = m.M
	al8 = bjH
wx:
	if 0 <= al8 {
		goto wy
	}
	mL = 0
	c = n
	j = 4673
	d = mL
	e = mL
	f = mL
	g = mL
	h = mL
	i = bp
	k = l
	goto a
ww:
	bjI = m.Env.PyObject_SetItem(m, Ht, al7, bp)
	a = m.M
	al8 = bjI
	goto wx
wy:
	al9 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < al9 {
		goto jh
	}
	ama = al9 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ama
	if ama != 0 {
		goto jh
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
jh:
	mM = m.G1
	bjJ = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[645])))
	bjK = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[72])))
	bjL = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[1])))
	bjM = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[646])))
	bq = Fn391(m, mM+659408, 0, bjJ, bjK, bjL, bjM)
	a = m.M
	if bq == 0 {
		gw = 0
		c = n
		j = 4690
		d = gw
		e = gw
		f = gw
		g = gw
		h = gw
		i = gw
		k = l
		goto a
	}
	bjN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	Hu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bjO = *(*int32)(unsafe.Add(a, uint32(Hu)+4))
	bjP = m.G9
	bjQ = m.G1
	amb = *(*int32)(unsafe.Add(a, uint32(bjQ)+uint32(_consts[430])))
	if bjO != bjP {
		goto wz
	}
	bjR = m.Env.PyDict_SetItem(m, Hu, amb, bq)
	a = m.M
	amc = bjR
wA:
	if 0 <= amc {
		goto wB
	}
	mN = 0
	c = n
	j = 4690
	d = mN
	e = mN
	f = mN
	g = mN
	h = mN
	i = bq
	k = l
	goto a
wz:
	bjS = m.Env.PyObject_SetItem(m, Hu, amb, bq)
	a = m.M
	amc = bjS
	goto wA
wB:
	amd = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < amd {
		goto ji
	}
	ame = amd + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ame
	if ame != 0 {
		goto ji
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ji:
	mO = m.G1
	bjT = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[647])))
	bjU = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[72])))
	bjV = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[1])))
	bjW = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[648])))
	br = Fn391(m, mO+659424, 0, bjT, bjU, bjV, bjW)
	a = m.M
	if br == 0 {
		gx = 0
		c = n
		j = 4706
		d = gx
		e = gx
		f = gx
		g = gx
		h = gx
		i = gx
		k = l
		goto a
	}
	bjX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	Hv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bjY = *(*int32)(unsafe.Add(a, uint32(Hv)+4))
	bjZ = m.G9
	bj0 = m.G1
	amf = *(*int32)(unsafe.Add(a, uint32(bj0)+uint32(_consts[433])))
	if bjY != bjZ {
		goto wC
	}
	bj1 = m.Env.PyDict_SetItem(m, Hv, amf, br)
	a = m.M
	amg = bj1
wD:
	if 0 <= amg {
		goto wE
	}
	mP = 0
	c = n
	j = 4706
	d = mP
	e = mP
	f = mP
	g = mP
	h = mP
	i = br
	k = l
	goto a
wC:
	bj2 = m.Env.PyObject_SetItem(m, Hv, amf, br)
	a = m.M
	amg = bj2
	goto wD
wE:
	amh = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < amh {
		goto jj
	}
	ami = amh + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ami
	if ami != 0 {
		goto jj
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
jj:
	mQ = m.G1
	bj3 = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[649])))
	bj4 = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[72])))
	bj5 = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[1])))
	bj6 = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[650])))
	bs = Fn391(m, mQ+659440, 0, bj3, bj4, bj5, bj6)
	a = m.M
	if bs == 0 {
		gy = 0
		c = n
		j = 4728
		d = gy
		e = gy
		f = gy
		g = gy
		h = gy
		i = gy
		k = l
		goto a
	}
	bj7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	Hw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bj8 = *(*int32)(unsafe.Add(a, uint32(Hw)+4))
	bj9 = m.G9
	bka = m.G1
	amj = *(*int32)(unsafe.Add(a, uint32(bka)+uint32(_consts[436])))
	if bj8 != bj9 {
		goto wF
	}
	bkb = m.Env.PyDict_SetItem(m, Hw, amj, bs)
	a = m.M
	amk = bkb
wG:
	if 0 <= amk {
		goto wH
	}
	mR = 0
	c = n
	j = 4728
	d = mR
	e = mR
	f = mR
	g = mR
	h = mR
	i = bs
	k = l
	goto a
wF:
	bkc = m.Env.PyObject_SetItem(m, Hw, amj, bs)
	a = m.M
	amk = bkc
	goto wG
wH:
	aml = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < aml {
		goto jk
	}
	amm = aml + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = amm
	if amm != 0 {
		goto jk
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
jk:
	mS = m.G1
	bkd = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[651])))
	bke = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[72])))
	bkf = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[1])))
	bkg = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[652])))
	bt = Fn391(m, mS+659456, 0, bkd, bke, bkf, bkg)
	a = m.M
	if bt == 0 {
		gz = 0
		c = n
		j = 4745
		d = gz
		e = gz
		f = gz
		g = gz
		h = gz
		i = gz
		k = l
		goto a
	}
	bkh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	Hx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bki = *(*int32)(unsafe.Add(a, uint32(Hx)+4))
	bkj = m.G9
	bkk = m.G1
	amn = *(*int32)(unsafe.Add(a, uint32(bkk)+uint32(_consts[442])))
	if bki != bkj {
		goto wI
	}
	bkl = m.Env.PyDict_SetItem(m, Hx, amn, bt)
	a = m.M
	amo = bkl
wJ:
	if 0 <= amo {
		goto wK
	}
	mT = 0
	c = n
	j = 4745
	d = mT
	e = mT
	f = mT
	g = mT
	h = mT
	i = bt
	k = l
	goto a
wI:
	bkm = m.Env.PyObject_SetItem(m, Hx, amn, bt)
	a = m.M
	amo = bkm
	goto wJ
wK:
	amp = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < amp {
		goto jl
	}
	amq = amp + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = amq
	if amq != 0 {
		goto jl
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
jl:
	mU = m.G1
	bkn = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[653])))
	bko = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[72])))
	bkp = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[1])))
	bkq = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[654])))
	bu = Fn391(m, mU+659472, 0, bkn, bko, bkp, bkq)
	a = m.M
	if bu == 0 {
		gA = 0
		c = n
		j = 4767
		d = gA
		e = gA
		f = gA
		g = gA
		h = gA
		i = gA
		k = l
		goto a
	}
	bkr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	Hy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bks = *(*int32)(unsafe.Add(a, uint32(Hy)+4))
	bkt = m.G9
	bku = m.G1
	amr = *(*int32)(unsafe.Add(a, uint32(bku)+uint32(_consts[448])))
	if bks != bkt {
		goto wL
	}
	bkv = m.Env.PyDict_SetItem(m, Hy, amr, bu)
	a = m.M
	ams = bkv
wM:
	if 0 <= ams {
		goto wN
	}
	mV = 0
	c = n
	j = 4767
	d = mV
	e = mV
	f = mV
	g = mV
	h = mV
	i = bu
	k = l
	goto a
wL:
	bkw = m.Env.PyObject_SetItem(m, Hy, amr, bu)
	a = m.M
	ams = bkw
	goto wM
wN:
	amt = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < amt {
		goto jm
	}
	amu = amt + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = amu
	if amu != 0 {
		goto jm
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
jm:
	mW = m.G1
	bkx = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[655])))
	bky = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[72])))
	bkz = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[1])))
	bkA = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[656])))
	bv = Fn391(m, mW+659488, 0, bkx, bky, bkz, bkA)
	a = m.M
	if bv == 0 {
		gB = 0
		c = n
		j = 4795
		d = gB
		e = gB
		f = gB
		g = gB
		h = gB
		i = gB
		k = l
		goto a
	}
	bkB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	Hz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bkC = *(*int32)(unsafe.Add(a, uint32(Hz)+4))
	bkD = m.G9
	bkE = m.G1
	amv = *(*int32)(unsafe.Add(a, uint32(bkE)+uint32(_consts[451])))
	if bkC != bkD {
		goto wO
	}
	bkF = m.Env.PyDict_SetItem(m, Hz, amv, bv)
	a = m.M
	amw = bkF
wP:
	if 0 <= amw {
		goto wQ
	}
	mX = 0
	c = n
	j = 4795
	d = mX
	e = mX
	f = mX
	g = mX
	h = mX
	i = bv
	k = l
	goto a
wO:
	bkG = m.Env.PyObject_SetItem(m, Hz, amv, bv)
	a = m.M
	amw = bkG
	goto wP
wQ:
	amx = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < amx {
		goto jn
	}
	amy = amx + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = amy
	if amy != 0 {
		goto jn
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
jn:
	mY = m.G1
	bkH = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[657])))
	bkI = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[72])))
	bkJ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[1])))
	bkK = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[658])))
	bw = Fn391(m, mY+659504, 0, bkH, bkI, bkJ, bkK)
	a = m.M
	if bw == 0 {
		gC = 0
		c = n
		j = 4821
		d = gC
		e = gC
		f = gC
		g = gC
		h = gC
		i = gC
		k = l
		goto a
	}
	bkL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	HA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bkM = *(*int32)(unsafe.Add(a, uint32(HA)+4))
	bkN = m.G9
	bkO = m.G1
	amz = *(*int32)(unsafe.Add(a, uint32(bkO)+uint32(_consts[460])))
	if bkM != bkN {
		goto wR
	}
	bkP = m.Env.PyDict_SetItem(m, HA, amz, bw)
	a = m.M
	amA = bkP
wS:
	if 0 <= amA {
		goto wT
	}
	mZ = 0
	c = n
	j = 4821
	d = mZ
	e = mZ
	f = mZ
	g = mZ
	h = mZ
	i = bw
	k = l
	goto a
wR:
	bkQ = m.Env.PyObject_SetItem(m, HA, amz, bw)
	a = m.M
	amA = bkQ
	goto wS
wT:
	amB = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < amB {
		goto jo
	}
	amC = amB + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = amC
	if amC != 0 {
		goto jo
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
jo:
	m0 = m.G1
	bkR = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[659])))
	bkS = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[72])))
	bkT = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[1])))
	bkU = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[660])))
	bx = Fn391(m, m0+659520, 0, bkR, bkS, bkT, bkU)
	a = m.M
	if bx == 0 {
		gD = 0
		c = n
		j = 4848
		d = gD
		e = gD
		f = gD
		g = gD
		h = gD
		i = gD
		k = l
		goto a
	}
	bkV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	HB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bkW = *(*int32)(unsafe.Add(a, uint32(HB)+4))
	bkX = m.G9
	bkY = m.G1
	amD = *(*int32)(unsafe.Add(a, uint32(bkY)+uint32(_consts[463])))
	if bkW != bkX {
		goto wU
	}
	bkZ = m.Env.PyDict_SetItem(m, HB, amD, bx)
	a = m.M
	amE = bkZ
wV:
	if 0 <= amE {
		goto wW
	}
	m1 = 0
	c = n
	j = 4848
	d = m1
	e = m1
	f = m1
	g = m1
	h = m1
	i = bx
	k = l
	goto a
wU:
	bk0 = m.Env.PyObject_SetItem(m, HB, amD, bx)
	a = m.M
	amE = bk0
	goto wV
wW:
	amF = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < amF {
		goto jp
	}
	amG = amF + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = amG
	if amG != 0 {
		goto jp
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
jp:
	m2 = m.G1
	bk1 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[661])))
	bk2 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[72])))
	bk3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[1])))
	bk4 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[662])))
	by = Fn391(m, m2+659536, 0, bk1, bk2, bk3, bk4)
	a = m.M
	if by == 0 {
		gE = 0
		c = n
		j = 4867
		d = gE
		e = gE
		f = gE
		g = gE
		h = gE
		i = gE
		k = l
		goto a
	}
	bk5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	HC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bk6 = *(*int32)(unsafe.Add(a, uint32(HC)+4))
	bk7 = m.G9
	bk8 = m.G1
	amH = *(*int32)(unsafe.Add(a, uint32(bk8)+uint32(_consts[466])))
	if bk6 != bk7 {
		goto wX
	}
	bk9 = m.Env.PyDict_SetItem(m, HC, amH, by)
	a = m.M
	amI = bk9
wY:
	if 0 <= amI {
		goto wZ
	}
	m3 = 0
	c = n
	j = 4867
	d = m3
	e = m3
	f = m3
	g = m3
	h = m3
	i = by
	k = l
	goto a
wX:
	bla = m.Env.PyObject_SetItem(m, HC, amH, by)
	a = m.M
	amI = bla
	goto wY
wZ:
	amJ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < amJ {
		goto jq
	}
	amK = amJ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = amK
	if amK != 0 {
		goto jq
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
jq:
	m4 = m.G1
	blb = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[663])))
	blc = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[72])))
	bld = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[1])))
	ble = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[664])))
	bz = Fn391(m, m4+659552, 0, blb, blc, bld, ble)
	a = m.M
	if bz == 0 {
		gF = 0
		c = n
		j = 4894
		d = gF
		e = gF
		f = gF
		g = gF
		h = gF
		i = gF
		k = l
		goto a
	}
	blf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	HD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	blg = *(*int32)(unsafe.Add(a, uint32(HD)+4))
	blh = m.G9
	bli = m.G1
	amL = *(*int32)(unsafe.Add(a, uint32(bli)+uint32(_consts[469])))
	if blg != blh {
		goto w0
	}
	blj = m.Env.PyDict_SetItem(m, HD, amL, bz)
	a = m.M
	amM = blj
w1:
	if 0 <= amM {
		goto w2
	}
	m5 = 0
	c = n
	j = 4894
	d = m5
	e = m5
	f = m5
	g = m5
	h = m5
	i = bz
	k = l
	goto a
w0:
	blk = m.Env.PyObject_SetItem(m, HD, amL, bz)
	a = m.M
	amM = blk
	goto w1
w2:
	amN = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < amN {
		goto jr
	}
	amO = amN + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = amO
	if amO != 0 {
		goto jr
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
jr:
	m6 = m.G1
	bll = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[665])))
	blm = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[72])))
	bln = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[1])))
	blo = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[666])))
	bA = Fn391(m, m6+659568, 0, bll, blm, bln, blo)
	a = m.M
	if bA == 0 {
		gG = 0
		c = n
		j = 4921
		d = gG
		e = gG
		f = gG
		g = gG
		h = gG
		i = gG
		k = l
		goto a
	}
	blp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	HE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	blq = *(*int32)(unsafe.Add(a, uint32(HE)+4))
	blr = m.G9
	bls = m.G1
	amP = *(*int32)(unsafe.Add(a, uint32(bls)+uint32(_consts[370])))
	if blq != blr {
		goto w3
	}
	blt = m.Env.PyDict_SetItem(m, HE, amP, bA)
	a = m.M
	amQ = blt
w4:
	if 0 <= amQ {
		goto w5
	}
	m7 = 0
	c = n
	j = 4921
	d = m7
	e = m7
	f = m7
	g = m7
	h = m7
	i = bA
	k = l
	goto a
w3:
	blu = m.Env.PyObject_SetItem(m, HE, amP, bA)
	a = m.M
	amQ = blu
	goto w4
w5:
	amR = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < amR {
		goto js
	}
	amS = amR + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = amS
	if amS != 0 {
		goto js
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
js:
	m8 = m.G1
	blv = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[667])))
	blw = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[72])))
	blx = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[1])))
	bly = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[668])))
	bB = Fn391(m, m8+659584, 0, blv, blw, blx, bly)
	a = m.M
	if bB == 0 {
		gH = 0
		c = n
		j = 4948
		d = gH
		e = gH
		f = gH
		g = gH
		h = gH
		i = gH
		k = l
		goto a
	}
	blz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	HF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	blA = *(*int32)(unsafe.Add(a, uint32(HF)+4))
	blB = m.G9
	blC = m.G1
	amT = *(*int32)(unsafe.Add(a, uint32(blC)+uint32(_consts[472])))
	if blA != blB {
		goto w6
	}
	blD = m.Env.PyDict_SetItem(m, HF, amT, bB)
	a = m.M
	amU = blD
w7:
	if 0 <= amU {
		goto w8
	}
	m9 = 0
	c = n
	j = 4948
	d = m9
	e = m9
	f = m9
	g = m9
	h = m9
	i = bB
	k = l
	goto a
w6:
	blE = m.Env.PyObject_SetItem(m, HF, amT, bB)
	a = m.M
	amU = blE
	goto w7
w8:
	amV = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < amV {
		goto jt
	}
	amW = amV + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = amW
	if amW != 0 {
		goto jt
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
jt:
	na = m.G1
	blF = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[669])))
	blG = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[72])))
	blH = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[1])))
	blI = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[670])))
	bC = Fn391(m, na+659600, 0, blF, blG, blH, blI)
	a = m.M
	if bC == 0 {
		gI = 0
		c = n
		j = 4965
		d = gI
		e = gI
		f = gI
		g = gI
		h = gI
		i = gI
		k = l
		goto a
	}
	blJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	HG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	blK = *(*int32)(unsafe.Add(a, uint32(HG)+4))
	blL = m.G9
	blM = m.G1
	amX = *(*int32)(unsafe.Add(a, uint32(blM)+uint32(_consts[373])))
	if blK != blL {
		goto w9
	}
	blN = m.Env.PyDict_SetItem(m, HG, amX, bC)
	a = m.M
	amY = blN
xa:
	if 0 <= amY {
		goto xb
	}
	nb = 0
	c = n
	j = 4965
	d = nb
	e = nb
	f = nb
	g = nb
	h = nb
	i = bC
	k = l
	goto a
w9:
	blO = m.Env.PyObject_SetItem(m, HG, amX, bC)
	a = m.M
	amY = blO
	goto xa
xb:
	amZ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < amZ {
		goto ju
	}
	am0 = amZ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = am0
	if am0 != 0 {
		goto ju
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ju:
	nc = m.G1
	blP = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[671])))
	blQ = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[72])))
	blR = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[1])))
	blS = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[672])))
	bD = Fn391(m, nc+659616, 0, blP, blQ, blR, blS)
	a = m.M
	if bD == 0 {
		gJ = 0
		c = n
		j = 4992
		d = gJ
		e = gJ
		f = gJ
		g = gJ
		h = gJ
		i = gJ
		k = l
		goto a
	}
	blT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	HH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	blU = *(*int32)(unsafe.Add(a, uint32(HH)+4))
	blV = m.G9
	blW = m.G1
	am1 = *(*int32)(unsafe.Add(a, uint32(blW)+uint32(_consts[475])))
	if blU != blV {
		goto xc
	}
	blX = m.Env.PyDict_SetItem(m, HH, am1, bD)
	a = m.M
	am2 = blX
xd:
	if 0 <= am2 {
		goto xe
	}
	nd = 0
	c = n
	j = 4992
	d = nd
	e = nd
	f = nd
	g = nd
	h = nd
	i = bD
	k = l
	goto a
xc:
	blY = m.Env.PyObject_SetItem(m, HH, am1, bD)
	a = m.M
	am2 = blY
	goto xd
xe:
	am3 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < am3 {
		goto jv
	}
	am4 = am3 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = am4
	if am4 != 0 {
		goto jv
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
jv:
	ne = m.G1
	blZ = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[673])))
	bl0 = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[72])))
	bl1 = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[1])))
	bl2 = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[674])))
	bE = Fn391(m, ne+659632, 0, blZ, bl0, bl1, bl2)
	a = m.M
	if bE == 0 {
		gK = 0
		c = n
		j = 5009
		d = gK
		e = gK
		f = gK
		g = gK
		h = gK
		i = gK
		k = l
		goto a
	}
	bl3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	HI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bl4 = *(*int32)(unsafe.Add(a, uint32(HI)+4))
	bl5 = m.G9
	bl6 = m.G1
	am5 = *(*int32)(unsafe.Add(a, uint32(bl6)+uint32(_consts[675])))
	if bl4 != bl5 {
		goto xf
	}
	bl7 = m.Env.PyDict_SetItem(m, HI, am5, bE)
	a = m.M
	am6 = bl7
xg:
	if 0 <= am6 {
		goto xh
	}
	nf = 0
	c = n
	j = 5009
	d = nf
	e = nf
	f = nf
	g = nf
	h = nf
	i = bE
	k = l
	goto a
xf:
	bl8 = m.Env.PyObject_SetItem(m, HI, am5, bE)
	a = m.M
	am6 = bl8
	goto xg
xh:
	am7 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < am7 {
		goto jw
	}
	am8 = am7 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = am8
	if am8 != 0 {
		goto jw
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
jw:
	ng = m.G1
	bl9 = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[676])))
	bma = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[72])))
	bmb = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[1])))
	bmc = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[677])))
	bF = Fn391(m, ng+659648, 0, bl9, bma, bmb, bmc)
	a = m.M
	if bF == 0 {
		gL = 0
		c = n
		j = 5026
		d = gL
		e = gL
		f = gL
		g = gL
		h = gL
		i = gL
		k = l
		goto a
	}
	bmd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	HJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bme = *(*int32)(unsafe.Add(a, uint32(HJ)+4))
	bmf = m.G9
	bmg = m.G1
	am9 = *(*int32)(unsafe.Add(a, uint32(bmg)+uint32(_consts[678])))
	if bme != bmf {
		goto xi
	}
	bmh = m.Env.PyDict_SetItem(m, HJ, am9, bF)
	a = m.M
	ana = bmh
xj:
	if 0 <= ana {
		goto xk
	}
	nh = 0
	c = n
	j = 5026
	d = nh
	e = nh
	f = nh
	g = nh
	h = nh
	i = bF
	k = l
	goto a
xi:
	bmi = m.Env.PyObject_SetItem(m, HJ, am9, bF)
	a = m.M
	ana = bmi
	goto xj
xk:
	anb = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < anb {
		goto jx
	}
	anc = anb + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = anc
	if anc != 0 {
		goto jx
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
jx:
	ni = m.G1
	bmj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[679])))
	bmk = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[72])))
	bml = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[1])))
	bmm = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[680])))
	bG = Fn391(m, ni+659664, 0, bmj, bmk, bml, bmm)
	a = m.M
	if bG == 0 {
		gM = 0
		c = n
		j = 5058
		d = gM
		e = gM
		f = gM
		g = gM
		h = gM
		i = gM
		k = l
		goto a
	}
	bmn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	HK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bmo = *(*int32)(unsafe.Add(a, uint32(HK)+4))
	bmp = m.G9
	bmq = m.G1
	and = *(*int32)(unsafe.Add(a, uint32(bmq)+uint32(_consts[478])))
	if bmo != bmp {
		goto xl
	}
	bmr = m.Env.PyDict_SetItem(m, HK, and, bG)
	a = m.M
	ane = bmr
xm:
	if 0 <= ane {
		goto xn
	}
	nj = 0
	c = n
	j = 5058
	d = nj
	e = nj
	f = nj
	g = nj
	h = nj
	i = bG
	k = l
	goto a
xl:
	bms = m.Env.PyObject_SetItem(m, HK, and, bG)
	a = m.M
	ane = bms
	goto xm
xn:
	anf = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < anf {
		goto jy
	}
	ang = anf + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ang
	if ang != 0 {
		goto jy
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
jy:
	nk = m.G1
	bmt = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[681])))
	bmu = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[72])))
	bmv = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[1])))
	bmw = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[682])))
	bH = Fn391(m, nk+659680, 0, bmt, bmu, bmv, bmw)
	a = m.M
	if bH == 0 {
		gN = 0
		c = n
		j = 5078
		d = gN
		e = gN
		f = gN
		g = gN
		h = gN
		i = gN
		k = l
		goto a
	}
	bmx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	HL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bmy = *(*int32)(unsafe.Add(a, uint32(HL)+4))
	bmz = m.G9
	bmA = m.G1
	anh = *(*int32)(unsafe.Add(a, uint32(bmA)+uint32(_consts[481])))
	if bmy != bmz {
		goto xo
	}
	bmB = m.Env.PyDict_SetItem(m, HL, anh, bH)
	a = m.M
	ani = bmB
xp:
	if 0 <= ani {
		goto xq
	}
	nl = 0
	c = n
	j = 5078
	d = nl
	e = nl
	f = nl
	g = nl
	h = nl
	i = bH
	k = l
	goto a
xo:
	bmC = m.Env.PyObject_SetItem(m, HL, anh, bH)
	a = m.M
	ani = bmC
	goto xp
xq:
	anj = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < anj {
		goto jz
	}
	ank = anj + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ank
	if ank != 0 {
		goto jz
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
jz:
	nm = m.G1
	bmD = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[683])))
	bmE = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[72])))
	bmF = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[1])))
	bmG = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[684])))
	bI = Fn391(m, nm+659696, 0, bmD, bmE, bmF, bmG)
	a = m.M
	if bI == 0 {
		gO = 0
		c = n
		j = 5098
		d = gO
		e = gO
		f = gO
		g = gO
		h = gO
		i = gO
		k = l
		goto a
	}
	bmH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	HM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bmI = *(*int32)(unsafe.Add(a, uint32(HM)+4))
	bmJ = m.G9
	bmK = m.G1
	anl = *(*int32)(unsafe.Add(a, uint32(bmK)+uint32(_consts[484])))
	if bmI != bmJ {
		goto xr
	}
	bmL = m.Env.PyDict_SetItem(m, HM, anl, bI)
	a = m.M
	anm = bmL
xs:
	if 0 <= anm {
		goto xt
	}
	nn = 0
	c = n
	j = 5098
	d = nn
	e = nn
	f = nn
	g = nn
	h = nn
	i = bI
	k = l
	goto a
xr:
	bmM = m.Env.PyObject_SetItem(m, HM, anl, bI)
	a = m.M
	anm = bmM
	goto xs
xt:
	ann = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ann {
		goto jA
	}
	ano = ann + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ano
	if ano != 0 {
		goto jA
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
jA:
	no = m.G1
	bmN = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[685])))
	bmO = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[72])))
	bmP = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[1])))
	bmQ = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[686])))
	bJ = Fn391(m, no+659712, 0, bmN, bmO, bmP, bmQ)
	a = m.M
	if bJ == 0 {
		gP = 0
		c = n
		j = 5133
		d = gP
		e = gP
		f = gP
		g = gP
		h = gP
		i = gP
		k = l
		goto a
	}
	bmR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	HN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bmS = *(*int32)(unsafe.Add(a, uint32(HN)+4))
	bmT = m.G9
	bmU = m.G1
	anp = *(*int32)(unsafe.Add(a, uint32(bmU)+uint32(_consts[345])))
	if bmS != bmT {
		goto xu
	}
	bmV = m.Env.PyDict_SetItem(m, HN, anp, bJ)
	a = m.M
	anq = bmV
xv:
	if 0 <= anq {
		goto xw
	}
	np = 0
	c = n
	j = 5133
	d = np
	e = np
	f = np
	g = np
	h = np
	i = bJ
	k = l
	goto a
xu:
	bmW = m.Env.PyObject_SetItem(m, HN, anp, bJ)
	a = m.M
	anq = bmW
	goto xv
xw:
	anr = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < anr {
		goto jB
	}
	ans = anr + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ans
	if ans != 0 {
		goto jB
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
jB:
	nq = m.G1
	bmX = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[687])))
	bmY = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[72])))
	bmZ = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[1])))
	bm0 = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[688])))
	bK = Fn391(m, nq+659728, 0, bmX, bmY, bmZ, bm0)
	a = m.M
	if bK == 0 {
		gQ = 0
		c = n
		j = 5157
		d = gQ
		e = gQ
		f = gQ
		g = gQ
		h = gQ
		i = gQ
		k = l
		goto a
	}
	bm1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	HO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bm2 = *(*int32)(unsafe.Add(a, uint32(HO)+4))
	bm3 = m.G9
	bm4 = m.G1
	ant = *(*int32)(unsafe.Add(a, uint32(bm4)+uint32(_consts[487])))
	if bm2 != bm3 {
		goto xx
	}
	bm5 = m.Env.PyDict_SetItem(m, HO, ant, bK)
	a = m.M
	anu = bm5
xy:
	if 0 <= anu {
		goto xz
	}
	nr = 0
	c = n
	j = 5157
	d = nr
	e = nr
	f = nr
	g = nr
	h = nr
	i = bK
	k = l
	goto a
xx:
	bm6 = m.Env.PyObject_SetItem(m, HO, ant, bK)
	a = m.M
	anu = bm6
	goto xy
xz:
	anv = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < anv {
		goto jC
	}
	anw = anv + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = anw
	if anw != 0 {
		goto jC
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
jC:
	ns = m.G1
	bm7 = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[689])))
	bm8 = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[72])))
	bm9 = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[1])))
	bna = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[690])))
	bL = Fn391(m, ns+659744, 0, bm7, bm8, bm9, bna)
	a = m.M
	if bL == 0 {
		gR = 0
		c = n
		j = 5207
		d = gR
		e = gR
		f = gR
		g = gR
		h = gR
		i = gR
		k = l
		goto a
	}
	bnb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bL)
	a = m.M
	HP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bnc = *(*int32)(unsafe.Add(a, uint32(HP)+4))
	bnd = m.G9
	bne = m.G1
	anx = *(*int32)(unsafe.Add(a, uint32(bne)+uint32(_consts[691])))
	if bnc != bnd {
		goto xA
	}
	bnf = m.Env.PyDict_SetItem(m, HP, anx, bL)
	a = m.M
	anz = bnf
xB:
	if 0 <= anz {
		goto xC
	}
	nt = 0
	c = n
	j = 5207
	d = nt
	e = nt
	f = nt
	g = nt
	h = nt
	i = bL
	k = l
	goto a
xA:
	bng = m.Env.PyObject_SetItem(m, HP, anx, bL)
	a = m.M
	anz = bng
	goto xB
xC:
	anA = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < anA {
		goto jD
	}
	anB = anA + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = anB
	if anB != 0 {
		goto jD
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
jD:
	nu = m.G1
	bnh = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[692])))
	bni = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[72])))
	bnj = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[1])))
	bnk = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[693])))
	ai = Fn391(m, nu+659760, 0, bnh, bni, bnj, bnk)
	a = m.M
	if ai == 0 {
		gS = 0
		c = n
		j = 5224
		d = gS
		e = gS
		f = gS
		g = gS
		h = gS
		i = gS
		k = l
		goto a
	}
	bnl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	bnm = m.G1
	HQ = *(*int32)(unsafe.Add(a, uint32(bnm)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(ai)+64)) = HQ
	anC = *(*int32)(unsafe.Add(a, uint32(HQ)))
	if 1073741823 < anC {
		goto xD
	}
	*(*int32)(unsafe.Add(a, uint32(HQ))) = anC + 1
xD:
	HR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bnn = *(*int32)(unsafe.Add(a, uint32(HR)+4))
	bno = m.G9
	bnp = m.G1
	anD = *(*int32)(unsafe.Add(a, uint32(bnp)+uint32(_consts[694])))
	if bnn != bno {
		goto xE
	}
	bnq = m.Env.PyDict_SetItem(m, HR, anD, ai)
	a = m.M
	anE = bnq
xF:
	if 0 <= anE {
		goto xG
	}
	nv = 0
	c = n
	j = 5224
	d = nv
	e = nv
	f = nv
	g = nv
	h = nv
	i = ai
	k = l
	goto a
xE:
	bnr = m.Env.PyObject_SetItem(m, HR, anD, ai)
	a = m.M
	anE = bnr
	goto xF
xG:
	anF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < anF {
		goto jE
	}
	anG = anF + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = anG
	if anG != 0 {
		goto jE
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
jE:
	nw = m.G1
	bns = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[695])))
	bnt = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[72])))
	bnu = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[1])))
	bnv = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[696])))
	bM = Fn391(m, nw+659776, 0, bns, bnt, bnu, bnv)
	a = m.M
	if bM == 0 {
		gT = 0
		c = n
		j = 5304
		d = gT
		e = gT
		f = gT
		g = gT
		h = gT
		i = gT
		k = l
		goto a
	}
	bnw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	HS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bnx = *(*int32)(unsafe.Add(a, uint32(HS)+4))
	bny = m.G9
	bnz = m.G1
	anH = *(*int32)(unsafe.Add(a, uint32(bnz)+uint32(_consts[348])))
	if bnx != bny {
		goto xH
	}
	bnA = m.Env.PyDict_SetItem(m, HS, anH, bM)
	a = m.M
	anI = bnA
xI:
	if 0 <= anI {
		goto xJ
	}
	nx = 0
	c = n
	j = 5304
	d = nx
	e = nx
	f = nx
	g = nx
	h = nx
	i = bM
	k = l
	goto a
xH:
	bnB = m.Env.PyObject_SetItem(m, HS, anH, bM)
	a = m.M
	anI = bnB
	goto xI
xJ:
	anJ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < anJ {
		goto jF
	}
	anK = anJ + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = anK
	if anK != 0 {
		goto jF
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
jF:
	ny = m.G1
	bnC = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[697])))
	bnD = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[72])))
	bnE = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[1])))
	bnF = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[698])))
	bN = Fn391(m, ny+659792, 0, bnC, bnD, bnE, bnF)
	a = m.M
	if bN == 0 {
		gU = 0
		c = n
		j = 5362
		d = gU
		e = gU
		f = gU
		g = gU
		h = gU
		i = gU
		k = l
		goto a
	}
	bnG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	HT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bnH = *(*int32)(unsafe.Add(a, uint32(HT)+4))
	bnI = m.G9
	bnJ = m.G1
	anL = *(*int32)(unsafe.Add(a, uint32(bnJ)+uint32(_consts[490])))
	if bnH != bnI {
		goto xK
	}
	bnK = m.Env.PyDict_SetItem(m, HT, anL, bN)
	a = m.M
	anM = bnK
xL:
	if 0 <= anM {
		goto xM
	}
	nz = 0
	c = n
	j = 5362
	d = nz
	e = nz
	f = nz
	g = nz
	h = nz
	i = bN
	k = l
	goto a
xK:
	bnL = m.Env.PyObject_SetItem(m, HT, anL, bN)
	a = m.M
	anM = bnL
	goto xL
xM:
	anN = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < anN {
		goto jG
	}
	anO = anN + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = anO
	if anO != 0 {
		goto jG
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
jG:
	nA = m.G1
	bnM = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[699])))
	bnN = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[72])))
	bnO = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[1])))
	bnP = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[700])))
	bO = Fn391(m, nA+659808, 0, bnM, bnN, bnO, bnP)
	a = m.M
	if bO == 0 {
		gV = 0
		c = n
		j = 5370
		d = gV
		e = gV
		f = gV
		g = gV
		h = gV
		i = gV
		k = l
		goto a
	}
	bnQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	HU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bnR = *(*int32)(unsafe.Add(a, uint32(HU)+4))
	bnS = m.G9
	bnT = m.G1
	anP = *(*int32)(unsafe.Add(a, uint32(bnT)+uint32(_consts[701])))
	if bnR != bnS {
		goto xN
	}
	bnU = m.Env.PyDict_SetItem(m, HU, anP, bO)
	a = m.M
	anQ = bnU
xO:
	if 0 <= anQ {
		goto xP
	}
	nB = 0
	c = n
	j = 5370
	d = nB
	e = nB
	f = nB
	g = nB
	h = nB
	i = bO
	k = l
	goto a
xN:
	bnV = m.Env.PyObject_SetItem(m, HU, anP, bO)
	a = m.M
	anQ = bnV
	goto xO
xP:
	anR = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < anR {
		goto jH
	}
	anS = anR + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = anS
	if anS != 0 {
		goto jH
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
jH:
	nC = m.G1
	bnW = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[702])))
	bnX = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[72])))
	bnY = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[1])))
	bnZ = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[703])))
	bP = Fn391(m, nC+659824, 0, bnW, bnX, bnY, bnZ)
	a = m.M
	if bP == 0 {
		gW = 0
		c = n
		j = 5408
		d = gW
		e = gW
		f = gW
		g = gW
		h = gW
		i = gW
		k = l
		goto a
	}
	bn0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	HV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bn1 = *(*int32)(unsafe.Add(a, uint32(HV)+4))
	bn2 = m.G9
	bn3 = m.G1
	anT = *(*int32)(unsafe.Add(a, uint32(bn3)+uint32(_consts[261])))
	if bn1 != bn2 {
		goto xQ
	}
	bn4 = m.Env.PyDict_SetItem(m, HV, anT, bP)
	a = m.M
	anU = bn4
xR:
	if 0 <= anU {
		goto xS
	}
	nD = 0
	c = n
	j = 5408
	d = nD
	e = nD
	f = nD
	g = nD
	h = nD
	i = bP
	k = l
	goto a
xQ:
	bn5 = m.Env.PyObject_SetItem(m, HV, anT, bP)
	a = m.M
	anU = bn5
	goto xR
xS:
	anV = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < anV {
		goto jI
	}
	anW = anV + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = anW
	if anW != 0 {
		goto jI
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
jI:
	nE = m.G1
	bn6 = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[704])))
	bn7 = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[72])))
	bn8 = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[1])))
	bn9 = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[705])))
	bQ = Fn391(m, nE+659840, 0, bn6, bn7, bn8, bn9)
	a = m.M
	if bQ == 0 {
		gX = 0
		c = n
		j = 5442
		d = gX
		e = gX
		f = gX
		g = gX
		h = gX
		i = gX
		k = l
		goto a
	}
	boa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	HW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bob = *(*int32)(unsafe.Add(a, uint32(HW)+4))
	boc = m.G9
	bod = m.G1
	anX = *(*int32)(unsafe.Add(a, uint32(bod)+uint32(_consts[493])))
	if bob != boc {
		goto xT
	}
	boe = m.Env.PyDict_SetItem(m, HW, anX, bQ)
	a = m.M
	anY = boe
xU:
	if 0 <= anY {
		goto xV
	}
	nF = 0
	c = n
	j = 5442
	d = nF
	e = nF
	f = nF
	g = nF
	h = nF
	i = bQ
	k = l
	goto a
xT:
	bof = m.Env.PyObject_SetItem(m, HW, anX, bQ)
	a = m.M
	anY = bof
	goto xU
xV:
	anZ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < anZ {
		goto jJ
	}
	an0 = anZ + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = an0
	if an0 != 0 {
		goto jJ
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
jJ:
	nG = m.G1
	bog = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[706])))
	boh = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[72])))
	boi = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[1])))
	boj = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[707])))
	bR = Fn391(m, nG+659856, 0, bog, boh, boi, boj)
	a = m.M
	if bR == 0 {
		gY = 0
		c = n
		j = 5471
		d = gY
		e = gY
		f = gY
		g = gY
		h = gY
		i = gY
		k = l
		goto a
	}
	bok = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	HX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bol = *(*int32)(unsafe.Add(a, uint32(HX)+4))
	bom = m.G9
	bon = m.G1
	an1 = *(*int32)(unsafe.Add(a, uint32(bon)+uint32(_consts[351])))
	if bol != bom {
		goto xW
	}
	boo = m.Env.PyDict_SetItem(m, HX, an1, bR)
	a = m.M
	an2 = boo
xX:
	if 0 <= an2 {
		goto xY
	}
	nH = 0
	c = n
	j = 5471
	d = nH
	e = nH
	f = nH
	g = nH
	h = nH
	i = bR
	k = l
	goto a
xW:
	bop = m.Env.PyObject_SetItem(m, HX, an1, bR)
	a = m.M
	an2 = bop
	goto xX
xY:
	an3 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < an3 {
		goto jK
	}
	an4 = an3 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = an4
	if an4 != 0 {
		goto jK
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
jK:
	nI = m.G1
	boq = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[708])))
	bor = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[72])))
	bos = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[1])))
	bot = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[709])))
	bS = Fn391(m, nI+659872, 0, boq, bor, bos, bot)
	a = m.M
	if bS == 0 {
		gZ = 0
		c = n
		j = 5495
		d = gZ
		e = gZ
		f = gZ
		g = gZ
		h = gZ
		i = gZ
		k = l
		goto a
	}
	bou = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bS)
	a = m.M
	HY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bov = *(*int32)(unsafe.Add(a, uint32(HY)+4))
	bow = m.G9
	box = m.G1
	an5 = *(*int32)(unsafe.Add(a, uint32(box)+uint32(_consts[496])))
	if bov != bow {
		goto xZ
	}
	boy = m.Env.PyDict_SetItem(m, HY, an5, bS)
	a = m.M
	an6 = boy
x0:
	if 0 <= an6 {
		goto x1
	}
	nJ = 0
	c = n
	j = 5495
	d = nJ
	e = nJ
	f = nJ
	g = nJ
	h = nJ
	i = bS
	k = l
	goto a
xZ:
	boz = m.Env.PyObject_SetItem(m, HY, an5, bS)
	a = m.M
	an6 = boz
	goto x0
x1:
	an7 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < an7 {
		goto jL
	}
	an8 = an7 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = an8
	if an8 != 0 {
		goto jL
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
jL:
	nK = m.G1
	boA = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[710])))
	boB = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[72])))
	boC = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[1])))
	boD = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[711])))
	bT = Fn391(m, nK+659888, 0, boA, boB, boC, boD)
	a = m.M
	if bT == 0 {
		g0 = 0
		c = n
		j = 5514
		d = g0
		e = g0
		f = g0
		g = g0
		h = g0
		i = g0
		k = l
		goto a
	}
	boE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	HZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	boF = *(*int32)(unsafe.Add(a, uint32(HZ)+4))
	boG = m.G9
	boH = m.G1
	an9 = *(*int32)(unsafe.Add(a, uint32(boH)+uint32(_consts[499])))
	if boF != boG {
		goto x2
	}
	boI = m.Env.PyDict_SetItem(m, HZ, an9, bT)
	a = m.M
	aoa = boI
x3:
	if 0 <= aoa {
		goto x4
	}
	nL = 0
	c = n
	j = 5514
	d = nL
	e = nL
	f = nL
	g = nL
	h = nL
	i = bT
	k = l
	goto a
x2:
	boJ = m.Env.PyObject_SetItem(m, HZ, an9, bT)
	a = m.M
	aoa = boJ
	goto x3
x4:
	aob = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < aob {
		goto jM
	}
	aoc = aob + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = aoc
	if aoc != 0 {
		goto jM
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
jM:
	nM = m.G1
	boK = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[712])))
	boL = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[72])))
	boM = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[1])))
	boN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[713])))
	bU = Fn391(m, nM+659904, 0, boK, boL, boM, boN)
	a = m.M
	if bU == 0 {
		g1 = 0
		c = n
		j = 5544
		d = g1
		e = g1
		f = g1
		g = g1
		h = g1
		i = g1
		k = l
		goto a
	}
	boO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	H0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	boP = *(*int32)(unsafe.Add(a, uint32(H0)+4))
	boQ = m.G9
	boR = m.G1
	aod = *(*int32)(unsafe.Add(a, uint32(boR)+uint32(_consts[367])))
	if boP != boQ {
		goto x5
	}
	boS = m.Env.PyDict_SetItem(m, H0, aod, bU)
	a = m.M
	aoe = boS
x6:
	if 0 <= aoe {
		goto x7
	}
	nN = 0
	c = n
	j = 5544
	d = nN
	e = nN
	f = nN
	g = nN
	h = nN
	i = bU
	k = l
	goto a
x5:
	boT = m.Env.PyObject_SetItem(m, H0, aod, bU)
	a = m.M
	aoe = boT
	goto x6
x7:
	aof = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aof {
		goto jN
	}
	aog = aof + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = aog
	if aog != 0 {
		goto jN
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
jN:
	nO = m.G1
	boU = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[714])))
	boV = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[72])))
	boW = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[1])))
	boX = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[715])))
	bV = Fn391(m, nO+659920, 0, boU, boV, boW, boX)
	a = m.M
	if bV == 0 {
		g2 = 0
		c = n
		j = 5576
		d = g2
		e = g2
		f = g2
		g = g2
		h = g2
		i = g2
		k = l
		goto a
	}
	boY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	H1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	boZ = *(*int32)(unsafe.Add(a, uint32(H1)+4))
	bo0 = m.G9
	bo1 = m.G1
	aoh = *(*int32)(unsafe.Add(a, uint32(bo1)+uint32(_consts[716])))
	if boZ != bo0 {
		goto x8
	}
	bo2 = m.Env.PyDict_SetItem(m, H1, aoh, bV)
	a = m.M
	aoi = bo2
x9:
	if 0 <= aoi {
		goto ya
	}
	nP = 0
	c = n
	j = 5576
	d = nP
	e = nP
	f = nP
	g = nP
	h = nP
	i = bV
	k = l
	goto a
x8:
	bo3 = m.Env.PyObject_SetItem(m, H1, aoh, bV)
	a = m.M
	aoi = bo3
	goto x9
ya:
	aoj = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < aoj {
		goto jO
	}
	aok = aoj + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = aok
	if aok != 0 {
		goto jO
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
jO:
	nQ = m.G1
	bo4 = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[717])))
	bo5 = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[72])))
	bo6 = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[1])))
	bo7 = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[718])))
	bW = Fn391(m, nQ+659936, 0, bo4, bo5, bo6, bo7)
	a = m.M
	if bW == 0 {
		g3 = 0
		c = n
		j = 5599
		d = g3
		e = g3
		f = g3
		g = g3
		h = g3
		i = g3
		k = l
		goto a
	}
	bo8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	H2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bo9 = *(*int32)(unsafe.Add(a, uint32(H2)+4))
	bpa = m.G9
	bpb = m.G1
	aol = *(*int32)(unsafe.Add(a, uint32(bpb)+uint32(_consts[213])))
	if bo9 != bpa {
		goto yb
	}
	bpc = m.Env.PyDict_SetItem(m, H2, aol, bW)
	a = m.M
	aom = bpc
yc:
	if 0 <= aom {
		goto yd
	}
	nR = 0
	c = n
	j = 5599
	d = nR
	e = nR
	f = nR
	g = nR
	h = nR
	i = bW
	k = l
	goto a
yb:
	bpd = m.Env.PyObject_SetItem(m, H2, aol, bW)
	a = m.M
	aom = bpd
	goto yc
yd:
	aon = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aon {
		goto jP
	}
	aoo = aon + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = aoo
	if aoo != 0 {
		goto jP
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
jP:
	nS = m.G1
	bpe = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[719])))
	bpf = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[72])))
	bpg = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[1])))
	bph = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[720])))
	bX = Fn391(m, nS+659952, 0, bpe, bpf, bpg, bph)
	a = m.M
	if bX == 0 {
		g4 = 0
		c = n
		j = 5627
		d = g4
		e = g4
		f = g4
		g = g4
		h = g4
		i = g4
		k = l
		goto a
	}
	bpi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	H3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bpj = *(*int32)(unsafe.Add(a, uint32(H3)+4))
	bpk = m.G9
	bpl = m.G1
	aop = *(*int32)(unsafe.Add(a, uint32(bpl)+uint32(_consts[721])))
	if bpj != bpk {
		goto ye
	}
	bpm = m.Env.PyDict_SetItem(m, H3, aop, bX)
	a = m.M
	aoq = bpm
yf:
	if 0 <= aoq {
		goto yg
	}
	nT = 0
	c = n
	j = 5627
	d = nT
	e = nT
	f = nT
	g = nT
	h = nT
	i = bX
	k = l
	goto a
ye:
	bpn = m.Env.PyObject_SetItem(m, H3, aop, bX)
	a = m.M
	aoq = bpn
	goto yf
yg:
	aor = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aor {
		goto jQ
	}
	aos = aor + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = aos
	if aos != 0 {
		goto jQ
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
jQ:
	nU = m.G1
	bpo = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[722])))
	bpp = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[72])))
	bpq = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[1])))
	bpr = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[723])))
	bY = Fn391(m, nU+659968, 0, bpo, bpp, bpq, bpr)
	a = m.M
	if bY == 0 {
		g5 = 0
		c = n
		j = 5635
		d = g5
		e = g5
		f = g5
		g = g5
		h = g5
		i = g5
		k = l
		goto a
	}
	bps = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	H4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bpt = *(*int32)(unsafe.Add(a, uint32(H4)+4))
	bpu = m.G9
	bpv = m.G1
	aot = *(*int32)(unsafe.Add(a, uint32(bpv)+uint32(_consts[360])))
	if bpt != bpu {
		goto yh
	}
	bpw = m.Env.PyDict_SetItem(m, H4, aot, bY)
	a = m.M
	aou = bpw
yi:
	if 0 <= aou {
		goto yj
	}
	nV = 0
	c = n
	j = 5635
	d = nV
	e = nV
	f = nV
	g = nV
	h = nV
	i = bY
	k = l
	goto a
yh:
	bpx = m.Env.PyObject_SetItem(m, H4, aot, bY)
	a = m.M
	aou = bpx
	goto yi
yj:
	aov = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aov {
		goto jR
	}
	aow = aov + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = aow
	if aow != 0 {
		goto jR
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
jR:
	nW = m.G1
	bpy = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[724])))
	bpz = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[72])))
	bpA = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[1])))
	bpB = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[725])))
	bZ = Fn391(m, nW+659984, 0, bpy, bpz, bpA, bpB)
	a = m.M
	if bZ == 0 {
		g6 = 0
		c = n
		j = 5665
		d = g6
		e = g6
		f = g6
		g = g6
		h = g6
		i = g6
		k = l
		goto a
	}
	bpC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	H5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bpD = *(*int32)(unsafe.Add(a, uint32(H5)+4))
	bpE = m.G9
	bpF = m.G1
	aox = *(*int32)(unsafe.Add(a, uint32(bpF)+uint32(_consts[363])))
	if bpD != bpE {
		goto yk
	}
	bpG = m.Env.PyDict_SetItem(m, H5, aox, bZ)
	a = m.M
	aoy = bpG
yl:
	if 0 <= aoy {
		goto ym
	}
	nX = 0
	c = n
	j = 5665
	d = nX
	e = nX
	f = nX
	g = nX
	h = nX
	i = bZ
	k = l
	goto a
yk:
	bpH = m.Env.PyObject_SetItem(m, H5, aox, bZ)
	a = m.M
	aoy = bpH
	goto yl
ym:
	aoz = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aoz {
		goto jS
	}
	aoA = aoz + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aoA
	if aoA != 0 {
		goto jS
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
jS:
	bpI = m.G1
	bpJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bpK = *(*int32)(unsafe.Add(a, uint32(bpI)+uint32(_consts[363])))
	aoB = m.Env.PyObject_GetItem(m, bpJ, bpK)
	a = m.M
	if aoB != 0 {
		dj = aoB
		goto jT
	}
	bpL = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bpM = *(*int32)(unsafe.Add(a, uint32(bpL)+uint32(_consts[363])))
	aoC = Fn383(m, bpM)
	a = m.M
	if aoC != 0 {
		dj = aoC
		goto jT
	}
	H7 = 5695
	goto iI
jT:
	H6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bpN = *(*int32)(unsafe.Add(a, uint32(H6)+4))
	bpO = m.G9
	bpP = m.G1
	aoD = *(*int32)(unsafe.Add(a, uint32(bpP)+uint32(_consts[364])))
	if bpN != bpO {
		goto yn
	}
	bpQ = m.Env.PyDict_SetItem(m, H6, aoD, dj)
	a = m.M
	aoE = bpQ
yo:
	aoF = 0
	if aoF <= aoE {
		goto yp
	}
	aza = 5695
	azb = aoF
	azc = dj
	goto iJ
yn:
	bpR = m.Env.PyObject_SetItem(m, H6, aoD, dj)
	a = m.M
	aoE = bpR
	goto yo
yp:
	aoG = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < aoG {
		goto jU
	}
	aoH = aoG + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = aoH
	if aoH != 0 {
		goto jU
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
jU:
	bpS = m.G1
	bpT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bpU = *(*int32)(unsafe.Add(a, uint32(bpS)+uint32(_consts[17])))
	bpV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dk = Fn399(m, bpT, bpU, n, bpV)
	a = m.M
	if dk != 0 {
		goto uO
	}
	H7 = r5
	goto iI
uP:
	aoJ = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < aoJ {
		goto jV
	}
	aoK = aoJ + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = aoK
	if aoK != 0 {
		goto jV
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
jV:
	H8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aoL = *(*int32)(unsafe.Add(a, uint32(H8)))
	if 1073741823 < aoL {
		goto jW
	}
	aoM = aoL + -1
	*(*int32)(unsafe.Add(a, uint32(H8))) = aoM
	if aoM != 0 {
		goto jW
	}
	m.Env.X_Py_Dealloc(m, H8)
	a = m.M
jW:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	H9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aoN = *(*int32)(unsafe.Add(a, uint32(H9)))
	if 1073741823 < aoN {
		goto jX
	}
	aoO = aoN + -1
	*(*int32)(unsafe.Add(a, uint32(H9))) = aoO
	if aoO != 0 {
		goto jX
	}
	m.Env.X_Py_Dealloc(m, H9)
	a = m.M
jX:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aoP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aoP {
		goto jY
	}
	aoQ = aoP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aoQ
	if aoQ != 0 {
		goto jY
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
jY:
	r7 = 5697
	bp0 = m.G1
	bp1 = *(*int32)(unsafe.Add(a, uint32(bp0)+uint32(_consts[726])))
	B = Fn396(m, bp1)
	a = m.M
	if B == 0 {
		ay8 = r7
		goto jZ
	}
	Ia = Fn397(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ia
	if Ia == 0 {
		goto ah
	}
	aoR = m.G1
	aoS = *(*int32)(unsafe.Add(a, uint32(aoR)+uint32(_consts[727])))
	bp2 = *(*int32)(unsafe.Add(a, uint32(aoR)+uint32(_consts[72])))
	aoT = 0
	r8 = Fn398(m, Ia, B, aoS, aoS, bp2, aoT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r8
	if r8 == aoT {
		goto ah
	}
	bp3 = m.G1
	aoU = *(*int32)(unsafe.Add(a, uint32(bp3)+uint32(_consts[726])))
	if B == aoU {
		r9 = r8
		goto yq
	}
	bp4 = m.G1
	bp5 = m.Env.PyDict_SetItemString(m, r8, bp4+106098, aoU)
	a = m.M
	if bp5 < 0 {
		goto ah
	}
	bp6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	r9 = bp6
yq:
	bp7 = *(*int32)(unsafe.Add(a, uint32(r9)+4))
	bp8 = m.G9
	aoV = m.G1
	aoW = *(*int32)(unsafe.Add(a, uint32(aoV)+uint32(_consts[728])))
	aoX = *(*int32)(unsafe.Add(a, uint32(aoV)+uint32(_consts[147])))
	if bp7 != bp8 {
		goto yr
	}
	bp9 = m.Env.PyDict_SetItem(m, r9, aoX, aoW)
	a = m.M
	aoY = bp9
ys:
	aoZ = 0
	if aoZ <= aoY {
		goto yt
	}
	em = B
	en = 5698
	eo = aoZ
	ep = l
	goto p
F:
	ay9 = 0
	ci = sO
	cj = sP
	ck = ay9
	cl = ay9
	cm = l
	goto k
jZ:
	sO = 0
	sP = ay8
	goto F
ah:
	sO = B
	sP = r7
	goto F
yr:
	bqa = m.Env.PyObject_SetItem(m, r9, aoX, aoW)
	a = m.M
	aoY = bqa
	goto ys
yt:
	nZ = m.G1
	bqb = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[729])))
	bqc = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[72])))
	bqd = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[1])))
	bqe = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[730])))
	aj = Fn391(m, nZ+660000, 0, bqb, bqc, bqd, bqe)
	a = m.M
	if aj == 0 {
		g7 = 0
		c = B
		j = 5703
		d = g7
		e = g7
		f = g7
		g = g7
		h = g7
		i = g7
		k = l
		goto a
	}
	bqf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	bqg = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(bqg)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aj)+64)) = Ib
	ao0 = *(*int32)(unsafe.Add(a, uint32(Ib)))
	if 1073741823 < ao0 {
		goto yu
	}
	*(*int32)(unsafe.Add(a, uint32(Ib))) = ao0 + 1
yu:
	Ic = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bqh = *(*int32)(unsafe.Add(a, uint32(Ic)+4))
	bqi = m.G9
	bqj = m.G1
	ao1 = *(*int32)(unsafe.Add(a, uint32(bqj)+uint32(_consts[522])))
	if bqh != bqi {
		goto yv
	}
	bqk = m.Env.PyDict_SetItem(m, Ic, ao1, aj)
	a = m.M
	ao2 = bqk
yw:
	if 0 <= ao2 {
		goto yx
	}
	n0 = 0
	c = B
	j = 5703
	d = n0
	e = n0
	f = n0
	g = n0
	h = n0
	i = aj
	k = l
	goto a
yv:
	bql = m.Env.PyObject_SetItem(m, Ic, ao1, aj)
	a = m.M
	ao2 = bql
	goto yw
yx:
	ao3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ao3 {
		goto j0
	}
	ao4 = ao3 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ao4
	if ao4 != 0 {
		goto j0
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
j0:
	n1 = m.G1
	bqm = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[731])))
	bqn = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[72])))
	bqo = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[1])))
	bqp = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[732])))
	b0 = Fn391(m, n1+660016, 0, bqm, bqn, bqo, bqp)
	a = m.M
	if b0 == 0 {
		g8 = 0
		c = B
		j = 5718
		d = g8
		e = g8
		f = g8
		g = g8
		h = g8
		i = g8
		k = l
		goto a
	}
	bqq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	Id = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bqr = *(*int32)(unsafe.Add(a, uint32(Id)+4))
	bqs = m.G9
	bqt = m.G1
	ao5 = *(*int32)(unsafe.Add(a, uint32(bqt)+uint32(_consts[206])))
	if bqr != bqs {
		goto yy
	}
	bqu = m.Env.PyDict_SetItem(m, Id, ao5, b0)
	a = m.M
	ao6 = bqu
yz:
	if 0 <= ao6 {
		goto yA
	}
	n2 = 0
	c = B
	j = 5718
	d = n2
	e = n2
	f = n2
	g = n2
	h = n2
	i = b0
	k = l
	goto a
yy:
	bqv = m.Env.PyObject_SetItem(m, Id, ao5, b0)
	a = m.M
	ao6 = bqv
	goto yz
yA:
	ao7 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ao7 {
		goto j1
	}
	ao8 = ao7 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ao8
	if ao8 != 0 {
		goto j1
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
j1:
	bqw = m.G1
	bqx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bqy = *(*int32)(unsafe.Add(a, uint32(bqw)+uint32(_consts[727])))
	bqz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dl = Fn399(m, bqx, bqy, B, bqz)
	a = m.M
	if dl == 0 {
		em = B
		en = r7
		eo = 0
		ep = l
		goto p
	}
	bqA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dl)
	a = m.M
	ao9 = m.G1
	bqB = *(*int32)(unsafe.Add(a, uint32(ao9)+uint32(_consts[1])))
	bqC = *(*int32)(unsafe.Add(a, uint32(ao9)+uint32(_consts[727])))
	bqD = m.Env.PyDict_SetItem(m, bqB, bqC, dl)
	a = m.M
	if !(0 <= bqD) {
		n3 = 0
		c = B
		j = r7
		d = n3
		e = n3
		f = n3
		g = n3
		h = n3
		i = dl
		k = l
		goto a
	}
	apa = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < apa {
		goto j2
	}
	apb = apa + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = apb
	if apb != 0 {
		goto j2
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
j2:
	Ie = *(*int32)(unsafe.Add(a, uint32(b)+40))
	apc = *(*int32)(unsafe.Add(a, uint32(Ie)))
	if 1073741823 < apc {
		goto j3
	}
	apd = apc + -1
	*(*int32)(unsafe.Add(a, uint32(Ie))) = apd
	if apd != 0 {
		goto j3
	}
	m.Env.X_Py_Dealloc(m, Ie)
	a = m.M
j3:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	If = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ape = *(*int32)(unsafe.Add(a, uint32(If)))
	if 1073741823 < ape {
		goto j4
	}
	apf = ape + -1
	*(*int32)(unsafe.Add(a, uint32(If))) = apf
	if apf != 0 {
		goto j4
	}
	m.Env.X_Py_Dealloc(m, If)
	a = m.M
j4:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	apg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < apg {
		goto j5
	}
	aph = apg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aph
	if aph != 0 {
		goto j5
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j5:
	n4 = m.G1
	bqE = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[733])))
	bqF = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[72])))
	bqG = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[1])))
	bqH = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[734])))
	b1 = Fn391(m, n4+660032, 0, bqE, bqF, bqG, bqH)
	a = m.M
	if b1 == 0 {
		dm = 0
		c = dm
		j = 5723
		d = dm
		e = dm
		f = dm
		g = dm
		h = dm
		i = dm
		k = l
		goto a
	}
	bqI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	bqJ = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(bqJ)+uint32(_consts[735])))
	*(*int32)(unsafe.Add(a, uint32(b1)+64)) = Ig
	api = *(*int32)(unsafe.Add(a, uint32(Ig)))
	if 1073741823 < api {
		goto yB
	}
	*(*int32)(unsafe.Add(a, uint32(Ig))) = api + 1
yB:
	apj = m.G1
	bqK = *(*int32)(unsafe.Add(a, uint32(apj)+uint32(_consts[1])))
	bqL = *(*int32)(unsafe.Add(a, uint32(apj)+uint32(_consts[733])))
	bqM = m.Env.PyDict_SetItem(m, bqK, bqL, b1)
	a = m.M
	if !(0 <= bqM) {
		g9 = 0
		c = b1
		j = 5723
		d = g9
		e = g9
		f = g9
		g = g9
		h = g9
		i = g9
		k = l
		goto a
	}
	apk = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < apk {
		goto j6
	}
	apl = apk + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = apl
	if apl != 0 {
		goto j6
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
j6:
	bqN = m.G1
	apm = *(*int32)(unsafe.Add(a, uint32(bqN)+uint32(_consts[736])))
	bqO = m.G36
	bqP = *(*int32)(unsafe.Add(a, uint32(bqO)+4))
	apn = *(*int32)(unsafe.Add(a, uint32(bqP)+72))
	if apn == 0 {
		goto yC
	}
	bqQ = m.G36
	bqR = m.T0[apn].(func(*base.Module, int32, int32) int32)(m, bqQ, apm)
	a = m.M
	dn = bqR
yD:
	apo = 5753
	if dn == 0 {
		ay7 = apo
		goto j7
	}
	app = m.G1
	bqU = *(*int32)(unsafe.Add(a, uint32(app)+uint32(_consts[1])))
	bqV = *(*int32)(unsafe.Add(a, uint32(app)+uint32(_consts[737])))
	bqW = m.Env.PyDict_SetItem(m, bqU, bqV, dn)
	a = m.M
	if 0 <= bqW {
		goto yE
	}
	sO = dn
	sP = apo
	goto F
yC:
	bqS = m.G36
	bqT = m.Env.PyObject_GetAttr(m, bqS, apm)
	a = m.M
	dn = bqT
	goto yD
j7:
	S = ay7
	T = 0
	U = l
	goto f
yE:
	apq = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < apq {
		goto j8
	}
	apr = apq + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = apr
	if apr != 0 {
		goto j8
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
j8:
	n5 = m.G1
	bqX = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[738])))
	bqY = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[72])))
	bqZ = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[1])))
	bq0 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[739])))
	do = Fn391(m, n5+660048, 0, bqX, bqY, bqZ, bq0)
	a = m.M
	if do == 0 {
		dp = 0
		c = dp
		j = 5755
		d = dp
		e = dp
		f = dp
		g = dp
		h = dp
		i = dp
		k = l
		goto a
	}
	bq1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, do)
	a = m.M
	aps = m.G1
	bq2 = *(*int32)(unsafe.Add(a, uint32(aps)+uint32(_consts[1])))
	bq3 = *(*int32)(unsafe.Add(a, uint32(aps)+uint32(_consts[738])))
	bq4 = m.Env.PyDict_SetItem(m, bq2, bq3, do)
	a = m.M
	if !(0 <= bq4) {
		ha = 0
		c = do
		j = 5755
		d = ha
		e = ha
		f = ha
		g = ha
		h = ha
		i = ha
		k = l
		goto a
	}
	apt = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < apt {
		goto j9
	}
	apu = apt + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = apu
	if apu != 0 {
		goto j9
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
j9:
	n6 = m.G1
	bq5 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[740])))
	bq6 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[72])))
	bq7 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[1])))
	bq8 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[741])))
	dq = Fn391(m, n6+660064, 0, bq5, bq6, bq7, bq8)
	a = m.M
	if dq == 0 {
		dr = 0
		c = dr
		j = 5776
		d = dr
		e = dr
		f = dr
		g = dr
		h = dr
		i = dr
		k = l
		goto a
	}
	bq9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dq)
	a = m.M
	apv = m.G1
	bra = *(*int32)(unsafe.Add(a, uint32(apv)+uint32(_consts[1])))
	brb = *(*int32)(unsafe.Add(a, uint32(apv)+uint32(_consts[740])))
	brc = m.Env.PyDict_SetItem(m, bra, brb, dq)
	a = m.M
	if !(0 <= brc) {
		hb = 0
		c = dq
		j = 5776
		d = hb
		e = hb
		f = hb
		g = hb
		h = hb
		i = hb
		k = l
		goto a
	}
	apw = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < apw {
		goto ka
	}
	apx = apw + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = apx
	if apx != 0 {
		goto ka
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
ka:
	n7 = m.G1
	brd = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[742])))
	bre = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[72])))
	brf = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[1])))
	brg = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[743])))
	ds = Fn391(m, n7+660080, 0, brd, bre, brf, brg)
	a = m.M
	if ds == 0 {
		dt = 0
		c = dt
		j = 5791
		d = dt
		e = dt
		f = dt
		g = dt
		h = dt
		i = dt
		k = l
		goto a
	}
	brh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ds)
	a = m.M
	apy = m.G1
	bri = *(*int32)(unsafe.Add(a, uint32(apy)+uint32(_consts[1])))
	brj = *(*int32)(unsafe.Add(a, uint32(apy)+uint32(_consts[742])))
	brk = m.Env.PyDict_SetItem(m, bri, brj, ds)
	a = m.M
	if !(0 <= brk) {
		hc = 0
		c = ds
		j = 5791
		d = hc
		e = hc
		f = hc
		g = hc
		h = hc
		i = hc
		k = l
		goto a
	}
	apz = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < apz {
		goto kb
	}
	apA = apz + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = apA
	if apA != 0 {
		goto kb
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
kb:
	n8 = m.G1
	brl = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[744])))
	brm = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[72])))
	brn = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[1])))
	bro = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[745])))
	du = Fn391(m, n8+660096, 0, brl, brm, brn, bro)
	a = m.M
	if du == 0 {
		dv = 0
		c = dv
		j = 5799
		d = dv
		e = dv
		f = dv
		g = dv
		h = dv
		i = dv
		k = l
		goto a
	}
	brp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, du)
	a = m.M
	apB = m.G1
	brq = *(*int32)(unsafe.Add(a, uint32(apB)+uint32(_consts[1])))
	brr = *(*int32)(unsafe.Add(a, uint32(apB)+uint32(_consts[744])))
	brs = m.Env.PyDict_SetItem(m, brq, brr, du)
	a = m.M
	if !(0 <= brs) {
		hd = 0
		c = du
		j = 5799
		d = hd
		e = hd
		f = hd
		g = hd
		h = hd
		i = hd
		k = l
		goto a
	}
	apC = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < apC {
		goto kc
	}
	apD = apC + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = apD
	if apD != 0 {
		goto kc
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
kc:
	n9 = m.G1
	brt = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[746])))
	bru = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[72])))
	brv = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[1])))
	brw = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[747])))
	b2 = Fn391(m, n9+660112, 0, brt, bru, brv, brw)
	a = m.M
	if b2 == 0 {
		dw = 0
		c = dw
		j = 5807
		d = dw
		e = dw
		f = dw
		g = dw
		h = dw
		i = dw
		k = l
		goto a
	}
	brx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	bry = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(bry)+uint32(_consts[748])))
	*(*int32)(unsafe.Add(a, uint32(b2)+64)) = Ih
	apE = *(*int32)(unsafe.Add(a, uint32(Ih)))
	if 1073741823 < apE {
		goto yF
	}
	*(*int32)(unsafe.Add(a, uint32(Ih))) = apE + 1
yF:
	apF = m.G1
	brz = *(*int32)(unsafe.Add(a, uint32(apF)+uint32(_consts[1])))
	brA = *(*int32)(unsafe.Add(a, uint32(apF)+uint32(_consts[746])))
	brB = m.Env.PyDict_SetItem(m, brz, brA, b2)
	a = m.M
	if !(0 <= brB) {
		he = 0
		c = b2
		j = 5807
		d = he
		e = he
		f = he
		g = he
		h = he
		i = he
		k = l
		goto a
	}
	apG = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < apG {
		goto kd
	}
	apH = apG + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = apH
	if apH != 0 {
		goto kd
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
kd:
	oa = m.G1
	brC = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[749])))
	brD = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[72])))
	brE = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[1])))
	brF = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[750])))
	dx = Fn391(m, oa+660128, 0, brC, brD, brE, brF)
	a = m.M
	if dx == 0 {
		dy = 0
		c = dy
		j = 5855
		d = dy
		e = dy
		f = dy
		g = dy
		h = dy
		i = dy
		k = l
		goto a
	}
	brG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dx)
	a = m.M
	apI = m.G1
	brH = *(*int32)(unsafe.Add(a, uint32(apI)+uint32(_consts[1])))
	brI = *(*int32)(unsafe.Add(a, uint32(apI)+uint32(_consts[749])))
	brJ = m.Env.PyDict_SetItem(m, brH, brI, dx)
	a = m.M
	if !(0 <= brJ) {
		hf = 0
		c = dx
		j = 5855
		d = hf
		e = hf
		f = hf
		g = hf
		h = hf
		i = hf
		k = l
		goto a
	}
	apJ = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < apJ {
		goto ke
	}
	apK = apJ + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = apK
	if apK != 0 {
		goto ke
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
ke:
	ob = m.G1
	brK = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[751])))
	brL = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[72])))
	brM = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[1])))
	brN = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[752])))
	dz = Fn391(m, ob+660144, 0, brK, brL, brM, brN)
	a = m.M
	if dz == 0 {
		dA = 0
		c = dA
		j = 5889
		d = dA
		e = dA
		f = dA
		g = dA
		h = dA
		i = dA
		k = l
		goto a
	}
	brO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dz)
	a = m.M
	apL = m.G1
	brP = *(*int32)(unsafe.Add(a, uint32(apL)+uint32(_consts[1])))
	brQ = *(*int32)(unsafe.Add(a, uint32(apL)+uint32(_consts[751])))
	brR = m.Env.PyDict_SetItem(m, brP, brQ, dz)
	a = m.M
	if !(0 <= brR) {
		hg = 0
		c = dz
		j = 5889
		d = hg
		e = hg
		f = hg
		g = hg
		h = hg
		i = hg
		k = l
		goto a
	}
	apM = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < apM {
		goto kf
	}
	apN = apM + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = apN
	if apN != 0 {
		goto kf
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
kf:
	sa = 5933
	brS = m.G1
	brT = *(*int32)(unsafe.Add(a, uint32(brS)+uint32(_consts[753])))
	D = Fn396(m, brT)
	a = m.M
	if D == 0 {
		ay8 = sa
		goto jZ
	}
	Ii = Fn397(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ii
	if Ii == 0 {
		goto ai
	}
	Ij = m.G1
	apO = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[754])))
	brU = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[72])))
	brV = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[755])))
	Ik = Fn398(m, Ii, D, apO, apO, brU, brV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Ik
	if Ik == 0 {
		goto ai
	}
	brW = m.G1
	apP = *(*int32)(unsafe.Add(a, uint32(brW)+uint32(_consts[753])))
	if D == apP {
		goto yG
	}
	brX = m.G1
	brY = m.Env.PyDict_SetItemString(m, Ik, brX+106098, apP)
	a = m.M
	if brY < 0 {
		goto ai
	}
yG:
	oc = m.G1
	brZ = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[756])))
	br0 = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[72])))
	br1 = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[1])))
	br2 = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[757])))
	b3 = Fn391(m, oc+660160, 0, brZ, br0, br1, br2)
	a = m.M
	if b3 != 0 {
		goto yH
	}
	hh = 0
	c = D
	j = 5937
	d = hh
	e = hh
	f = hh
	g = hh
	h = hh
	i = hh
	k = l
	goto a
ai:
	sO = D
	sP = sa
	goto F
yH:
	br3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	Il = *(*int32)(unsafe.Add(a, uint32(b)+40))
	br4 = *(*int32)(unsafe.Add(a, uint32(Il)+4))
	br5 = m.G9
	br6 = m.G1
	apQ = *(*int32)(unsafe.Add(a, uint32(br6)+uint32(_consts[522])))
	if br4 != br5 {
		goto yI
	}
	br7 = m.Env.PyDict_SetItem(m, Il, apQ, b3)
	a = m.M
	apR = br7
yJ:
	if 0 <= apR {
		goto yK
	}
	od = 0
	c = D
	j = 5937
	d = od
	e = od
	f = od
	g = od
	h = od
	i = b3
	k = l
	goto a
yI:
	br8 = m.Env.PyObject_SetItem(m, Il, apQ, b3)
	a = m.M
	apR = br8
	goto yJ
yK:
	apS = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < apS {
		goto kg
	}
	apT = apS + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = apT
	if apT != 0 {
		goto kg
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
kg:
	oe = m.G1
	br9 = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[758])))
	bsa = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[72])))
	bsb = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[1])))
	bsc = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[759])))
	b4 = Fn391(m, oe+660176, 0, br9, bsa, bsb, bsc)
	a = m.M
	if b4 == 0 {
		hi = 0
		c = D
		j = 5940
		d = hi
		e = hi
		f = hi
		g = hi
		h = hi
		i = hi
		k = l
		goto a
	}
	bsd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
	a = m.M
	Im = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bse = *(*int32)(unsafe.Add(a, uint32(Im)+4))
	bsf = m.G9
	bsg = m.G1
	apU = *(*int32)(unsafe.Add(a, uint32(bsg)+uint32(_consts[760])))
	if bse != bsf {
		goto yL
	}
	bsh = m.Env.PyDict_SetItem(m, Im, apU, b4)
	a = m.M
	apV = bsh
yM:
	if 0 <= apV {
		goto yN
	}
	of = 0
	c = D
	j = 5940
	d = of
	e = of
	f = of
	g = of
	h = of
	i = b4
	k = l
	goto a
yL:
	bsi = m.Env.PyObject_SetItem(m, Im, apU, b4)
	a = m.M
	apV = bsi
	goto yM
yN:
	apW = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < apW {
		goto kh
	}
	apX = apW + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = apX
	if apX != 0 {
		goto kh
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
kh:
	bsj = m.G1
	bsk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bsl = *(*int32)(unsafe.Add(a, uint32(bsj)+uint32(_consts[754])))
	bsm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dB = Fn399(m, bsk, bsl, D, bsm)
	a = m.M
	if dB == 0 {
		em = D
		en = sa
		eo = 0
		ep = l
		goto p
	}
	bsn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dB)
	a = m.M
	apY = m.G1
	bso = *(*int32)(unsafe.Add(a, uint32(apY)+uint32(_consts[1])))
	bsp = *(*int32)(unsafe.Add(a, uint32(apY)+uint32(_consts[754])))
	bsq = m.Env.PyDict_SetItem(m, bso, bsp, dB)
	a = m.M
	if !(0 <= bsq) {
		og = 0
		c = D
		j = sa
		d = og
		e = og
		f = og
		g = og
		h = og
		i = dB
		k = l
		goto a
	}
	apZ = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < apZ {
		goto ki
	}
	ap0 = apZ + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = ap0
	if ap0 != 0 {
		goto ki
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
ki:
	In = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ap1 = *(*int32)(unsafe.Add(a, uint32(In)))
	if 1073741823 < ap1 {
		goto kj
	}
	ap2 = ap1 + -1
	*(*int32)(unsafe.Add(a, uint32(In))) = ap2
	if ap2 != 0 {
		goto kj
	}
	m.Env.X_Py_Dealloc(m, In)
	a = m.M
kj:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Io = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ap3 = *(*int32)(unsafe.Add(a, uint32(Io)))
	if 1073741823 < ap3 {
		goto kk
	}
	ap4 = ap3 + -1
	*(*int32)(unsafe.Add(a, uint32(Io))) = ap4
	if ap4 != 0 {
		goto kk
	}
	m.Env.X_Py_Dealloc(m, Io)
	a = m.M
kk:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ap5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ap5 {
		goto kl
	}
	ap6 = ap5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ap6
	if ap6 != 0 {
		goto kl
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
kl:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bsr = m.G1
	bss = *(*int32)(unsafe.Add(a, uint32(bsr)+uint32(_consts[754])))
	Ip = Fn383(m, bss)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Ip
	if Ip == 0 {
		dC = 0
		c = dC
		j = 5968
		d = dC
		e = dC
		f = dC
		g = dC
		h = dC
		i = dC
		k = l
		goto a
	}
	ap7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap7
	bst = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bst
	b5 = Fn400(m, Ip, b+68, -2147483648)
	a = m.M
	bsu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn369(m, bsu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap7
	Iq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ap8 = *(*int32)(unsafe.Add(a, uint32(Iq)))
	if 1073741823 < ap8 {
		goto km
	}
	ap9 = ap8 + -1
	*(*int32)(unsafe.Add(a, uint32(Iq))) = ap9
	if ap9 != 0 {
		goto km
	}
	m.Env.X_Py_Dealloc(m, Iq)
	a = m.M
km:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if b5 != 0 {
		goto yO
	}
	KT = 0
kn:
	hA = 0
	c = KT
	j = 5968
	d = hA
	e = hA
	f = hA
	g = hA
	h = hA
	i = hA
	k = l
	goto a
yO:
	bsv = m.G1
	aqa = *(*int32)(unsafe.Add(a, uint32(bsv)+uint32(_consts[760])))
	bsw = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	aqb = *(*int32)(unsafe.Add(a, uint32(bsw)+72))
	if aqb == 0 {
		goto yP
	}
	bsx = m.T0[aqb].(func(*base.Module, int32, int32) int32)(m, b5, aqa)
	a = m.M
	Ir = bsx
yQ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Ir
	if Ir != 0 {
		goto yR
	}
	KT = b5
	goto kn
yP:
	bsy = m.Env.PyObject_GetAttr(m, b5, aqa)
	a = m.M
	Ir = bsy
	goto yQ
yR:
	aqc = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aqc {
		goto ko
	}
	aqd = aqc + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = aqd
	if aqd != 0 {
		goto ko
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
ko:
	aqe = m.G1
	bsz = *(*int32)(unsafe.Add(a, uint32(aqe)+uint32(_consts[1])))
	bsA = *(*int32)(unsafe.Add(a, uint32(aqe)+uint32(_consts[761])))
	bsB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bsC = m.Env.PyDict_SetItem(m, bsz, bsA, bsB)
	a = m.M
	if !(0 <= bsC) {
		KT = 0
		goto kn
	}
	Is = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aqf = *(*int32)(unsafe.Add(a, uint32(Is)))
	if 1073741823 < aqf {
		goto kp
	}
	aqg = aqf + -1
	*(*int32)(unsafe.Add(a, uint32(Is))) = aqg
	if aqg != 0 {
		goto kp
	}
	m.Env.X_Py_Dealloc(m, Is)
	a = m.M
kp:
	aqh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aqh
	oh = m.G1
	bsD = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[762])))
	bsE = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[72])))
	bsF = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[1])))
	bsG = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[763])))
	It = Fn391(m, oh+660192, aqh, bsD, bsE, bsF, bsG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = It
	if It == 0 {
		dD = 0
		c = dD
		j = 5970
		d = dD
		e = dD
		f = dD
		g = dD
		h = dD
		i = dD
		k = l
		goto a
	}
	bsH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, It)
	a = m.M
	bsI = m.G1
	aqi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Iu = *(*int32)(unsafe.Add(a, uint32(bsI)+uint32(_consts[748])))
	*(*int32)(unsafe.Add(a, uint32(aqi)+64)) = Iu
	aqj = *(*int32)(unsafe.Add(a, uint32(Iu)))
	if 1073741823 < aqj {
		aqk = aqi
		goto yS
	}
	*(*int32)(unsafe.Add(a, uint32(Iu))) = aqj + 1
	bsJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aqk = bsJ
yS:
	aql = m.G1
	bsK = *(*int32)(unsafe.Add(a, uint32(aql)+uint32(_consts[1])))
	bsL = *(*int32)(unsafe.Add(a, uint32(aql)+uint32(_consts[762])))
	bsM = m.Env.PyDict_SetItem(m, bsK, bsL, aqk)
	a = m.M
	if !(0 <= bsM) {
		dE = 0
		c = dE
		j = 5970
		d = dE
		e = dE
		f = dE
		g = dE
		h = dE
		i = dE
		k = l
		goto a
	}
	Iv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aqm = *(*int32)(unsafe.Add(a, uint32(Iv)))
	if 1073741823 < aqm {
		goto kq
	}
	aqn = aqm + -1
	*(*int32)(unsafe.Add(a, uint32(Iv))) = aqn
	if aqn != 0 {
		goto kq
	}
	m.Env.X_Py_Dealloc(m, Iv)
	a = m.M
kq:
	aqo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aqo
	oi = m.G1
	bsN = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[764])))
	bsO = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[72])))
	bsP = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[1])))
	bsQ = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[765])))
	Iw = Fn391(m, oi+660208, aqo, bsN, bsO, bsP, bsQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Iw
	if Iw == 0 {
		dF = 0
		c = dF
		j = 6007
		d = dF
		e = dF
		f = dF
		g = dF
		h = dF
		i = dF
		k = l
		goto a
	}
	bsR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Iw)
	a = m.M
	aqp = m.G1
	bsS = *(*int32)(unsafe.Add(a, uint32(aqp)+uint32(_consts[1])))
	bsT = *(*int32)(unsafe.Add(a, uint32(aqp)+uint32(_consts[764])))
	bsU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bsV = m.Env.PyDict_SetItem(m, bsS, bsT, bsU)
	a = m.M
	if !(0 <= bsV) {
		dG = 0
		c = dG
		j = 6007
		d = dG
		e = dG
		f = dG
		g = dG
		h = dG
		i = dG
		k = l
		goto a
	}
	Ix = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aqq = *(*int32)(unsafe.Add(a, uint32(Ix)))
	if 1073741823 < aqq {
		goto kr
	}
	aqr = aqq + -1
	*(*int32)(unsafe.Add(a, uint32(Ix))) = aqr
	if aqr != 0 {
		goto kr
	}
	m.Env.X_Py_Dealloc(m, Ix)
	a = m.M
kr:
	aqs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aqs
	oj = m.G1
	bsW = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[766])))
	bsX = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[72])))
	bsY = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[1])))
	bsZ = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[767])))
	Iy = Fn391(m, oj+660224, aqs, bsW, bsX, bsY, bsZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Iy
	if Iy == 0 {
		dH = 0
		c = dH
		j = 6043
		d = dH
		e = dH
		f = dH
		g = dH
		h = dH
		i = dH
		k = l
		goto a
	}
	bs0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Iy)
	a = m.M
	aqt = m.G1
	bs1 = *(*int32)(unsafe.Add(a, uint32(aqt)+uint32(_consts[1])))
	bs2 = *(*int32)(unsafe.Add(a, uint32(aqt)+uint32(_consts[766])))
	bs3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bs4 = m.Env.PyDict_SetItem(m, bs1, bs2, bs3)
	a = m.M
	if !(0 <= bs4) {
		dI = 0
		c = dI
		j = 6043
		d = dI
		e = dI
		f = dI
		g = dI
		h = dI
		i = dI
		k = l
		goto a
	}
	Iz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aqu = *(*int32)(unsafe.Add(a, uint32(Iz)))
	if 1073741823 < aqu {
		goto ks
	}
	aqv = aqu + -1
	*(*int32)(unsafe.Add(a, uint32(Iz))) = aqv
	if aqv != 0 {
		goto ks
	}
	m.Env.X_Py_Dealloc(m, Iz)
	a = m.M
ks:
	aqw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aqw
	ok = m.G1
	bs5 = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[768])))
	bs6 = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[72])))
	bs7 = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[1])))
	bs8 = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[769])))
	IA = Fn391(m, ok+660240, aqw, bs5, bs6, bs7, bs8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = IA
	if IA == 0 {
		dJ = 0
		c = dJ
		j = 6085
		d = dJ
		e = dJ
		f = dJ
		g = dJ
		h = dJ
		i = dJ
		k = l
		goto a
	}
	bs9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, IA)
	a = m.M
	bta = m.G1
	btb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	btc = *(*int32)(unsafe.Add(a, uint32(bta)+uint32(_consts[770])))
	aqx = m.Env.PyObject_CallObject(m, btc, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(btb)+56)) = aqx
	if aqx == 0 {
		dK = 0
		c = dK
		j = 6085
		d = dK
		e = dK
		f = dK
		g = dK
		h = dK
		i = dK
		k = l
		goto a
	}
	P = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if P == 0 {
		dL = 0
		c = dL
		j = 6086
		d = dL
		e = dL
		f = dL
		g = dL
		h = dL
		i = dL
		k = l
		goto a
	}
	aqy = m.G1
	btd = *(*int32)(unsafe.Add(a, uint32(aqy)+uint32(_consts[771])))
	bte = *(*int32)(unsafe.Add(a, uint32(aqy)+uint32(_consts[772])))
	btf = m.Env.PyDict_SetItem(m, P, btd, bte)
	a = m.M
	if btf < 0 {
		goto h
	}
	aqz = m.G1
	btg = *(*int32)(unsafe.Add(a, uint32(aqz)+uint32(_consts[773])))
	bth = *(*int32)(unsafe.Add(a, uint32(aqz)+uint32(_consts[774])))
	bti = m.Env.PyDict_SetItem(m, P, btg, bth)
	a = m.M
	if bti < 0 {
		goto h
	}
	aqA = m.G1
	btj = *(*int32)(unsafe.Add(a, uint32(aqA)+uint32(_consts[775])))
	btk = *(*int32)(unsafe.Add(a, uint32(aqA)+uint32(_consts[776])))
	btl = m.Env.PyDict_SetItem(m, P, btj, btk)
	a = m.M
	if btl < 0 {
		goto h
	}
	aqB = m.G1
	btm = *(*int32)(unsafe.Add(a, uint32(aqB)+uint32(_consts[777])))
	btn = *(*int32)(unsafe.Add(a, uint32(aqB)+uint32(_consts[778])))
	bto = m.Env.PyDict_SetItem(m, P, btm, btn)
	a = m.M
	if bto < 0 {
		goto h
	}
	aqC = m.G1
	btp = *(*int32)(unsafe.Add(a, uint32(aqC)+uint32(_consts[779])))
	btq = *(*int32)(unsafe.Add(a, uint32(aqC)+uint32(_consts[780])))
	btr = m.Env.PyDict_SetItem(m, P, btp, btq)
	a = m.M
	if btr < 0 {
		goto h
	}
	aqD = m.G1
	bts = *(*int32)(unsafe.Add(a, uint32(aqD)+uint32(_consts[781])))
	btt = *(*int32)(unsafe.Add(a, uint32(aqD)+uint32(_consts[782])))
	btu = m.Env.PyDict_SetItem(m, P, bts, btt)
	a = m.M
	if btu < 0 {
		goto h
	}
	aqE = m.G1
	btv = *(*int32)(unsafe.Add(a, uint32(aqE)+uint32(_consts[783])))
	btw = *(*int32)(unsafe.Add(a, uint32(aqE)+uint32(_consts[784])))
	btx = m.Env.PyDict_SetItem(m, P, btv, btw)
	a = m.M
	if btx < 0 {
		goto h
	}
	aqF = m.G1
	bty = *(*int32)(unsafe.Add(a, uint32(aqF)+uint32(_consts[785])))
	btz = *(*int32)(unsafe.Add(a, uint32(aqF)+uint32(_consts[133])))
	btA = m.Env.PyDict_SetItem(m, P, bty, btz)
	a = m.M
	if btA < 0 {
		goto h
	}
	aqG = m.G1
	btB = *(*int32)(unsafe.Add(a, uint32(aqG)+uint32(_consts[786])))
	btC = *(*int32)(unsafe.Add(a, uint32(aqG)+uint32(_consts[787])))
	btD = m.Env.PyDict_SetItem(m, P, btB, btC)
	a = m.M
	if btD < 0 {
		goto h
	}
	IB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	btE = *(*int32)(unsafe.Add(a, uint32(IB)+56))
	*(*int32)(unsafe.Add(a, uint32(btE)+8)) = P
	btF = m.G2
	*(*int32)(unsafe.Add(a, uint32(IB)+72)) = btF + 69
	aqH = m.G1
	btG = *(*int32)(unsafe.Add(a, uint32(aqH)+uint32(_consts[1])))
	btH = *(*int32)(unsafe.Add(a, uint32(aqH)+uint32(_consts[768])))
	btI = m.Env.PyDict_SetItem(m, btG, btH, IB)
	a = m.M
	if 0 <= btI {
		goto yT
	}
	dM = 0
	c = dM
	j = 6085
	d = dM
	e = dM
	f = dM
	g = dM
	h = dM
	i = dM
	k = l
	goto a
h:
	hz = 0
	c = P
	j = 6086
	d = hz
	e = hz
	f = hz
	g = hz
	h = hz
	i = hz
	k = l
	goto a
yT:
	IC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aqI = *(*int32)(unsafe.Add(a, uint32(IC)))
	if 1073741823 < aqI {
		goto kt
	}
	aqJ = aqI + -1
	*(*int32)(unsafe.Add(a, uint32(IC))) = aqJ
	if aqJ != 0 {
		goto kt
	}
	m.Env.X_Py_Dealloc(m, IC)
	a = m.M
kt:
	aqK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aqK
	ol = m.G1
	btJ = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[788])))
	btK = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[72])))
	btL = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[1])))
	btM = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[789])))
	ID = Fn391(m, ol+660256, aqK, btJ, btK, btL, btM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ID
	if ID == 0 {
		dN = 0
		c = dN
		j = 6096
		d = dN
		e = dN
		f = dN
		g = dN
		h = dN
		i = dN
		k = l
		goto a
	}
	btN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ID)
	a = m.M
	btO = m.G1
	aqL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	IE = *(*int32)(unsafe.Add(a, uint32(btO)+uint32(_consts[790])))
	*(*int32)(unsafe.Add(a, uint32(aqL)+64)) = IE
	aqM = *(*int32)(unsafe.Add(a, uint32(IE)))
	if 1073741823 < aqM {
		aqN = aqL
		goto yU
	}
	*(*int32)(unsafe.Add(a, uint32(IE))) = aqM + 1
	btP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aqN = btP
yU:
	aqO = m.G1
	btQ = *(*int32)(unsafe.Add(a, uint32(aqO)+uint32(_consts[1])))
	btR = *(*int32)(unsafe.Add(a, uint32(aqO)+uint32(_consts[788])))
	btS = m.Env.PyDict_SetItem(m, btQ, btR, aqN)
	a = m.M
	if !(0 <= btS) {
		dO = 0
		c = dO
		j = 6096
		d = dO
		e = dO
		f = dO
		g = dO
		h = dO
		i = dO
		k = l
		goto a
	}
	IF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aqP = *(*int32)(unsafe.Add(a, uint32(IF)))
	if 1073741823 < aqP {
		goto ku
	}
	aqQ = aqP + -1
	*(*int32)(unsafe.Add(a, uint32(IF))) = aqQ
	if aqQ != 0 {
		goto ku
	}
	m.Env.X_Py_Dealloc(m, IF)
	a = m.M
ku:
	aqR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aqR
	om = m.G1
	btT = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[791])))
	btU = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[72])))
	btV = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[1])))
	btW = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[792])))
	IG = Fn391(m, om+660272, aqR, btT, btU, btV, btW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = IG
	if IG == 0 {
		dP = 0
		c = dP
		j = 6115
		d = dP
		e = dP
		f = dP
		g = dP
		h = dP
		i = dP
		k = l
		goto a
	}
	btX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, IG)
	a = m.M
	btY = m.G1
	aqS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	IH = *(*int32)(unsafe.Add(a, uint32(btY)+uint32(_consts[514])))
	*(*int32)(unsafe.Add(a, uint32(aqS)+64)) = IH
	aqT = *(*int32)(unsafe.Add(a, uint32(IH)))
	if 1073741823 < aqT {
		aqU = aqS
		goto yV
	}
	*(*int32)(unsafe.Add(a, uint32(IH))) = aqT + 1
	btZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aqU = btZ
yV:
	aqV = m.G1
	bt0 = *(*int32)(unsafe.Add(a, uint32(aqV)+uint32(_consts[1])))
	bt1 = *(*int32)(unsafe.Add(a, uint32(aqV)+uint32(_consts[791])))
	bt2 = m.Env.PyDict_SetItem(m, bt0, bt1, aqU)
	a = m.M
	if !(0 <= bt2) {
		dQ = 0
		c = dQ
		j = 6115
		d = dQ
		e = dQ
		f = dQ
		g = dQ
		h = dQ
		i = dQ
		k = l
		goto a
	}
	II = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aqW = *(*int32)(unsafe.Add(a, uint32(II)))
	if 1073741823 < aqW {
		goto kv
	}
	aqX = aqW + -1
	*(*int32)(unsafe.Add(a, uint32(II))) = aqX
	if aqX != 0 {
		goto kv
	}
	m.Env.X_Py_Dealloc(m, II)
	a = m.M
kv:
	on = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = on
	bt3 = m.G1
	bt4 = *(*int32)(unsafe.Add(a, uint32(bt3)+uint32(_consts[17])))
	aqY = Fn383(m, bt4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aqY
	IJ = 6157
	if aqY == 0 {
		sb = 0
		qT = sb
		qU = IJ
		qV = sb
		qW = sb
		qX = sb
		qY = on
		qZ = l
		goto v
	}
	bt5 = m.G1
	bt6 = *(*int32)(unsafe.Add(a, uint32(bt5)+uint32(_consts[37])))
	ak = Fn383(m, bt6)
	a = m.M
	if ak == 0 {
		sc = 0
		qT = sc
		qU = 6158
		qV = sc
		qW = sc
		qX = sc
		qY = on
		qZ = l
		goto v
	}
	bt7 = m.G1
	bt8 = *(*int32)(unsafe.Add(a, uint32(bt7)+uint32(_consts[24])))
	b6 = Fn383(m, bt8)
	a = m.M
	if b6 != 0 {
		goto yW
	}
	aqZ = 0
	ay1 = aqZ
	ay2 = aqZ
yX:
	ay3 = ay1
	ay4 = ay2
	ay5 = 0
yY:
	ay6 = 0
	c = ay3
	j = 6159
	d = ay4
	e = ay5
	f = ay6
	g = on
	h = ay6
	i = ak
	k = l
	goto a
yW:
	bt9 = m.G1
	bua = *(*int32)(unsafe.Add(a, uint32(bt9)+uint32(_consts[28])))
	dR = Fn383(m, bua)
	a = m.M
	if dR == 0 {
		ay1 = 0
		ay2 = b6
		goto yX
	}
	bub = m.G1
	buc = *(*int32)(unsafe.Add(a, uint32(bub)+uint32(_consts[23])))
	hj = Fn383(m, buc)
	a = m.M
	if hj == 0 {
		ay3 = 0
		ay4 = b6
		ay5 = dR
		goto yY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b6
	dS = Fn382(m, b+64, 3)
	a = m.M
	if dS == 0 {
		aq0 = 0
		c = aq0
		j = 6159
		d = b6
		e = dR
		f = hj
		g = on
		h = aq0
		i = ak
		k = l
		goto a
	}
	aq1 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aq1 {
		goto kw
	}
	aq2 = aq1 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = aq2
	if aq2 != 0 {
		goto kw
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
kw:
	aq3 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < aq3 {
		goto kx
	}
	aq4 = aq3 + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = aq4
	if aq4 != 0 {
		goto kx
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
kx:
	aq5 = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < aq5 {
		goto ky
	}
	aq6 = aq5 + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = aq6
	if aq6 != 0 {
		goto ky
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
ky:
	aq7 = 0
	hk = m.Env.PyList_New(m, aq7)
	a = m.M
	if hk == 0 {
		sd = 0
		c = sd
		j = 6160
		d = sd
		e = aq7
		f = sd
		g = dS
		h = sd
		i = ak
		k = l
		goto a
	}
	aq8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hk
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	hl = m.G1
	bud = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[793])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bud
	bue = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[794])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bue
	buf = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[795])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = buf
	bug = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bug
	buh = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[796])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = buh
	dT = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[797])))
	if dT != 0 {
		goto yZ
	}
	arl = hk
	arm = dS
	arn = ak
y0:
	IL = 0
	c = aq8
	j = IJ
	d = IL
	e = IL
	f = arl
	g = arm
	h = IL
	i = arn
	k = l
	goto a
y1:
	aro = m.G1
	buk = *(*int32)(unsafe.Add(a, uint32(aro)+uint32(_consts[1])))
	bul = *(*int32)(unsafe.Add(a, uint32(aro)+uint32(_consts[798])))
	bum = m.Env.PyDict_SetItem(m, buk, bul, ark)
	a = m.M
	if bum < 0 {
		ev = IJ
		ew = l
		goto s
	}
	IM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	arp = *(*int32)(unsafe.Add(a, uint32(IM)))
	if 1073741823 < arp {
		goto kz
	}
	arq = arp + -1
	*(*int32)(unsafe.Add(a, uint32(IM))) = arq
	if arq != 0 {
		goto kz
	}
	m.Env.X_Py_Dealloc(m, IM)
	a = m.M
kz:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hm
	IN = 6172
	bun = m.G1
	buo = *(*int32)(unsafe.Add(a, uint32(bun)+uint32(_consts[17])))
	X = Fn383(m, buo)
	a = m.M
	if X != 0 {
		goto y2
	}
	hn = 0
	c = hn
	j = IN
	d = hn
	e = hn
	f = hn
	g = hn
	h = hm
	i = hn
	k = l
	goto a
yZ:
	aq9 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < aq9 {
		goto y3
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = aq9 + 1
y3:
	bui = *(*int32)(unsafe.Add(a, uint32(b)+44))
	buj = m.Env.PyObject_Vectorcall(m, bui, b+64|4, int32(-2147483648), dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = buj
	ara = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ara {
		goto kA
	}
	arb = ara + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = arb
	if arb != 0 {
		goto kA
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
kA:
	arc = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < arc {
		goto kB
	}
	ard = arc + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = ard
	if ard != 0 {
		goto kB
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
kB:
	are = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < are {
		goto kC
	}
	arf = are + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = arf
	if arf != 0 {
		goto kC
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
kC:
	arg = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < arg {
		goto kD
	}
	arh = arg + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = arh
	if arh != 0 {
		goto kD
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
kD:
	IK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ari = *(*int32)(unsafe.Add(a, uint32(IK)))
	if 1073741823 < ari {
		goto kE
	}
	arj = ari + -1
	*(*int32)(unsafe.Add(a, uint32(IK))) = arj
	if arj != 0 {
		goto kE
	}
	m.Env.X_Py_Dealloc(m, IK)
	a = m.M
kE:
	se = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = se
	ark = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ark != 0 {
		goto y1
	}
	arl = se
	arm = se
	arn = se
	goto y0
y2:
	bup = m.G1
	buq = *(*int32)(unsafe.Add(a, uint32(bup)+uint32(_consts[36])))
	al = Fn383(m, buq)
	a = m.M
	if al == 0 {
		IO = 0
		hP = IO
		hQ = 6173
		hR = IO
		hS = X
		hT = IO
		hU = hm
		hV = l
		goto t
	}
	bur = m.G1
	bus = *(*int32)(unsafe.Add(a, uint32(bur)+uint32(_consts[24])))
	dU = Fn383(m, bus)
	a = m.M
	if dU != 0 {
		goto y4
	}
	IP = 0
	ayY = IP
	ayZ = IP
	ay0 = IP
y5:
	c = ayY
	j = 6174
	d = ayZ
	e = X
	f = al
	g = ay0
	h = hm
	i = 0
	k = l
	goto a
y4:
	but = m.G1
	buu = *(*int32)(unsafe.Add(a, uint32(but)+uint32(_consts[28])))
	ho = Fn383(m, buu)
	a = m.M
	if ho == 0 {
		arr = 0
		ayY = arr
		ayZ = arr
		ay0 = dU
		goto y5
	}
	buv = m.G1
	buw = *(*int32)(unsafe.Add(a, uint32(buv)+uint32(_consts[23])))
	b7 = Fn383(m, buw)
	a = m.M
	if b7 != 0 {
		goto y6
	}
	ayS = 0
y7:
	ayT = ayS
	ayU = 0
y8:
	ayV = ayT
	ayW = ayU
	ayX = hm
y9:
	c = ayV
	j = 6174
	d = ayW
	e = X
	f = al
	g = dU
	h = ayX
	i = ho
	k = l
	goto a
y6:
	bux = m.G1
	buy = *(*int32)(unsafe.Add(a, uint32(bux)+uint32(_consts[22])))
	dV = Fn383(m, buy)
	a = m.M
	if dV == 0 {
		ayS = b7
		goto y7
	}
	buz = m.G1
	buA = *(*int32)(unsafe.Add(a, uint32(buz)+uint32(_consts[29])))
	hp = Fn383(m, buA)
	a = m.M
	if hp == 0 {
		ayT = b7
		ayU = dV
		goto y8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hp
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ho
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dU
	ars = Fn382(m, b+64, 5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ars
	if ars == 0 {
		ayV = b7
		ayW = dV
		ayX = hp
		goto y9
	}
	art = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < art {
		goto kF
	}
	aru = art + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = aru
	if aru != 0 {
		goto kF
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
kF:
	arv = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < arv {
		goto kG
	}
	arw = arv + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = arw
	if arw != 0 {
		goto kG
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
kG:
	arx = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < arx {
		goto kH
	}
	ary = arx + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ary
	if ary != 0 {
		goto kH
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
kH:
	arz = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < arz {
		goto kI
	}
	arA = arz + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = arA
	if arA != 0 {
		goto kI
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
kI:
	arB = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < arB {
		goto kJ
	}
	arC = arB + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = arC
	if arC != 0 {
		goto kJ
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
kJ:
	IQ = 0
	hq = m.Env.PyList_New(m, IQ)
	a = m.M
	if hq == 0 {
		th = IQ
		ti = 6175
		tj = 0
		tk = X
		tl = al
		tm = l
		goto x
	}
	buB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = buB
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hq
	buC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = buC
	arD = m.G1
	buD = *(*int32)(unsafe.Add(a, uint32(arD)+uint32(_consts[799])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = buD
	dW = *(*int32)(unsafe.Add(a, uint32(arD)+uint32(_consts[800])))
	if dW == 0 {
		arQ = X
		arR = al
		arS = hq
		goto za
	}
	arE = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < arE {
		goto zb
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = arE + 1
zb:
	buE = m.Env.PyObject_Vectorcall(m, X, b+64|4, int32(-2147483648), dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = buE
	buF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn369(m, buF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	arF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < arF {
		goto kK
	}
	arG = arF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = arG
	if arG != 0 {
		goto kK
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
kK:
	IR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	arH = *(*int32)(unsafe.Add(a, uint32(IR)))
	if 1073741823 < arH {
		goto kL
	}
	arI = arH + -1
	*(*int32)(unsafe.Add(a, uint32(IR))) = arI
	if arI != 0 {
		goto kL
	}
	m.Env.X_Py_Dealloc(m, IR)
	a = m.M
kL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	arJ = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < arJ {
		goto kM
	}
	arK = arJ + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = arK
	if arK != 0 {
		goto kM
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
kM:
	arL = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < arL {
		goto kN
	}
	arM = arL + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = arM
	if arM != 0 {
		goto kN
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
kN:
	arN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < arN {
		goto kO
	}
	arO = arN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = arO
	if arO != 0 {
		goto kO
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
kO:
	arP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if arP != 0 {
		goto zc
	}
	IS = 0
	arQ = IS
	arR = IS
	arS = IS
za:
	hP = IQ
	hQ = IN
	hR = 0
	hS = arQ
	hT = arR
	hU = arS
	hV = l
	goto t
zc:
	arT = m.G1
	buG = *(*int32)(unsafe.Add(a, uint32(arT)+uint32(_consts[1])))
	buH = *(*int32)(unsafe.Add(a, uint32(arT)+uint32(_consts[19])))
	buI = m.Env.PyDict_SetItem(m, buG, buH, arP)
	a = m.M
	if buI < 0 {
		ev = IN
		ew = l
		goto s
	}
	IT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	arU = *(*int32)(unsafe.Add(a, uint32(IT)))
	if 1073741823 < arU {
		goto kP
	}
	arV = arU + -1
	*(*int32)(unsafe.Add(a, uint32(IT))) = arV
	if arV != 0 {
		goto kP
	}
	m.Env.X_Py_Dealloc(m, IT)
	a = m.M
kP:
	IU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = IU
	sf = 6178
	buJ = m.G1
	buK = *(*int32)(unsafe.Add(a, uint32(buJ)+uint32(_consts[17])))
	b8 = Fn383(m, buK)
	a = m.M
	if b8 == 0 {
		arW = 0
		ci = arW
		cj = sf
		ck = arW
		cl = IU
		cm = l
		goto k
	}
	buL = m.G1
	buM = *(*int32)(unsafe.Add(a, uint32(buL)+uint32(_consts[37])))
	dX = Fn383(m, buM)
	a = m.M
	if dX == 0 {
		ci = 0
		cj = 6179
		ck = b8
		cl = IU
		cm = l
		goto k
	}
	arX = 0
	arY = m.Env.PyList_New(m, arX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = arY
	if arY != 0 {
		goto zd
	}
	ayP = 6180
	ayQ = arX
ze:
	ayR = 0
	hP = ayR
	hQ = ayP
	hR = b8
	hS = ayQ
	hT = ayR
	hU = dX
	hV = l
	goto t
zd:
	arZ = 0
	hr = m.Env.PyList_New(m, arZ)
	a = m.M
	if hr == 0 {
		ayP = 6181
		ayQ = arZ
		goto ze
	}
	IV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = IV
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hr
	buN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = buN
	ar0 = m.G1
	buO = *(*int32)(unsafe.Add(a, uint32(ar0)+uint32(_consts[799])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = buO
	oo = *(*int32)(unsafe.Add(a, uint32(ar0)+uint32(_consts[800])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = oo
	if oo == 0 {
		hP = IV
		hQ = sf
		hR = b8
		hS = 0
		hT = hr
		hU = dX
		hV = l
		goto t
	}
	ar1 = *(*int32)(unsafe.Add(a, uint32(oo)))
	if 1073741823 < ar1 {
		ar2 = oo
		goto zf
	}
	*(*int32)(unsafe.Add(a, uint32(oo))) = ar1 + 1
	buP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ar2 = buP
zf:
	buQ = m.Env.PyObject_Vectorcall(m, b8, b+64|4, int32(-2147483648), ar2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = buQ
	ar3 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < ar3 {
		goto kQ
	}
	ar4 = ar3 + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = ar4
	if ar4 != 0 {
		goto kQ
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
kQ:
	IW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ar5 = *(*int32)(unsafe.Add(a, uint32(IW)))
	if 1073741823 < ar5 {
		goto kR
	}
	ar6 = ar5 + -1
	*(*int32)(unsafe.Add(a, uint32(IW))) = ar6
	if ar6 != 0 {
		goto kR
	}
	m.Env.X_Py_Dealloc(m, IW)
	a = m.M
kR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ar7 = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < ar7 {
		goto kS
	}
	ar8 = ar7 + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = ar8
	if ar8 != 0 {
		goto kS
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
kS:
	IX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ar9 = *(*int32)(unsafe.Add(a, uint32(IX)))
	if 1073741823 < ar9 {
		goto kT
	}
	asa = ar9 + -1
	*(*int32)(unsafe.Add(a, uint32(IX))) = asa
	if asa != 0 {
		goto kT
	}
	m.Env.X_Py_Dealloc(m, IX)
	a = m.M
kT:
	asb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = asb
	asc = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < asc {
		goto kU
	}
	asd = asc + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = asd
	if asd != 0 {
		goto kU
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
kU:
	ase = 0
	asf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if asf == 0 {
		hP = IV
		hQ = sf
		hR = asb
		hS = 0
		hT = ase
		hU = ase
		hV = l
		goto t
	}
	asg = m.G1
	buR = *(*int32)(unsafe.Add(a, uint32(asg)+uint32(_consts[1])))
	buS = *(*int32)(unsafe.Add(a, uint32(asg)+uint32(_consts[20])))
	buT = m.Env.PyDict_SetItem(m, buR, buS, asf)
	a = m.M
	if buT < 0 {
		ev = sf
		ew = l
		goto s
	}
	IY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ash = *(*int32)(unsafe.Add(a, uint32(IY)))
	if 1073741823 < ash {
		goto kV
	}
	asi = ash + -1
	*(*int32)(unsafe.Add(a, uint32(IY))) = asi
	if asi != 0 {
		goto kV
	}
	m.Env.X_Py_Dealloc(m, IY)
	a = m.M
kV:
	IZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = IZ
	buU = m.G1
	buV = *(*int32)(unsafe.Add(a, uint32(buU)+uint32(_consts[801])))
	sg = Fn384(m, buV, IZ, IZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sg
	if sg == 0 {
		dY = 0
		c = dY
		j = 6199
		d = dY
		e = dY
		f = dY
		g = dY
		h = dY
		i = dY
		k = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sg
	asj = m.G1
	buW = *(*int32)(unsafe.Add(a, uint32(asj)+uint32(_consts[1])))
	buX = *(*int32)(unsafe.Add(a, uint32(asj)+uint32(_consts[801])))
	buY = m.Env.PyDict_SetItem(m, buW, buX, sg)
	a = m.M
	if !(0 <= buY) {
		dZ = 0
		c = dZ
		j = 6199
		d = dZ
		e = dZ
		f = dZ
		g = dZ
		h = dZ
		i = dZ
		k = l
		goto a
	}
	I0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ask = *(*int32)(unsafe.Add(a, uint32(I0)))
	if 1073741823 < ask {
		goto kW
	}
	asl = ask + -1
	*(*int32)(unsafe.Add(a, uint32(I0))) = asl
	if asl != 0 {
		goto kW
	}
	m.Env.X_Py_Dealloc(m, I0)
	a = m.M
kW:
	asm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = asm
	buZ = m.G1
	bu0 = *(*int32)(unsafe.Add(a, uint32(buZ)+uint32(_consts[801])))
	op = Fn383(m, bu0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = op
	if op == asm {
		goto kX
	}
	bu1 = m.G1
	asn = *(*int32)(unsafe.Add(a, uint32(bu1)+uint32(_consts[802])))
	bu2 = *(*int32)(unsafe.Add(a, uint32(op)+4))
	aso = *(*int32)(unsafe.Add(a, uint32(bu2)+72))
	if aso == 0 {
		goto zg
	}
	bu3 = m.T0[aso].(func(*base.Module, int32, int32) int32)(m, op, asn)
	a = m.M
	am = bu3
zh:
	if am != 0 {
		goto zi
	}
	sh = 0
	ayL = sh
	ayM = sh
	ayN = sh
	ayO = sh
zj:
	KS = 0
	c = ayL
	j = 6200
	d = ayM
	e = ayN
	f = ayO
	g = KS
	h = KS
	i = KS
	k = l
	goto a
kX:
	el = 0
	c = el
	j = 6200
	d = el
	e = el
	f = el
	g = el
	h = el
	i = el
	k = l
	goto a
zg:
	bu4 = m.Env.PyObject_GetAttr(m, op, asn)
	a = m.M
	am = bu4
	goto zh
zi:
	I1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	asp = *(*int32)(unsafe.Add(a, uint32(I1)))
	if 1073741823 < asp {
		goto kY
	}
	asq = asp + -1
	*(*int32)(unsafe.Add(a, uint32(I1))) = asq
	if asq != 0 {
		goto kY
	}
	m.Env.X_Py_Dealloc(m, I1)
	a = m.M
kY:
	asr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = asr
	bu5 = m.G1
	bu6 = *(*int32)(unsafe.Add(a, uint32(bu5)+uint32(_consts[801])))
	oq = Fn383(m, bu6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = oq
	if oq == asr {
		goto kZ
	}
	bu7 = m.G1
	ass = *(*int32)(unsafe.Add(a, uint32(bu7)+uint32(_consts[803])))
	bu8 = *(*int32)(unsafe.Add(a, uint32(oq)+4))
	ast = *(*int32)(unsafe.Add(a, uint32(bu8)+72))
	if ast == 0 {
		goto zk
	}
	bu9 = m.T0[ast].(func(*base.Module, int32, int32) int32)(m, oq, ass)
	a = m.M
	I2 = bu9
zl:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I2
	if I2 == 0 {
		goto k0
	}
	I3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	asu = *(*int32)(unsafe.Add(a, uint32(I3)))
	if 1073741823 < asu {
		goto k1
	}
	asv = asu + -1
	*(*int32)(unsafe.Add(a, uint32(I3))) = asv
	if asv != 0 {
		goto k1
	}
	m.Env.X_Py_Dealloc(m, I3)
	a = m.M
k1:
	asw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = asw
	bvb = m.G1
	bvc = *(*int32)(unsafe.Add(a, uint32(bvb)+uint32(_consts[801])))
	or = Fn383(m, bvc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = or
	if or == asw {
		goto kZ
	}
	bvd = m.G1
	asx = *(*int32)(unsafe.Add(a, uint32(bvd)+uint32(_consts[804])))
	bve = *(*int32)(unsafe.Add(a, uint32(or)+4))
	asy = *(*int32)(unsafe.Add(a, uint32(bve)+72))
	if asy == 0 {
		goto zm
	}
	bvf = m.T0[asy].(func(*base.Module, int32, int32) int32)(m, or, asx)
	a = m.M
	d0 = bvf
zn:
	if d0 == 0 {
		goto k0
	}
	I4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	asz = *(*int32)(unsafe.Add(a, uint32(I4)))
	if 1073741823 < asz {
		goto k2
	}
	asA = asz + -1
	*(*int32)(unsafe.Add(a, uint32(I4))) = asA
	if asA != 0 {
		goto k2
	}
	m.Env.X_Py_Dealloc(m, I4)
	a = m.M
k2:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bvh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	asB = Fn407(m, bvh, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = asB
	if asB != 0 {
		goto zo
	}
	si = 0
	KM = si
	KN = si
	KO = si
	KP = am
	KQ = si
	KR = d0
k3:
	c = KM
	j = 6217
	d = KN
	e = KO
	f = KP
	g = KQ
	h = KR
	i = 0
	k = l
	goto a
kZ:
	hy = 0
	c = hy
	j = 6217
	d = hy
	e = hy
	f = am
	g = hy
	h = hy
	i = hy
	k = l
	goto a
zk:
	bva = m.Env.PyObject_GetAttr(m, oq, ass)
	a = m.M
	I2 = bva
	goto zl
k0:
	oH = 0
	KM = oH
	KN = oH
	KO = oH
	KP = am
	KQ = oH
	KR = oH
	goto k3
zm:
	bvg = m.Env.PyObject_GetAttr(m, or, asx)
	a = m.M
	d0 = bvg
	goto zn
zo:
	I5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	asC = *(*int32)(unsafe.Add(a, uint32(I5)))
	if 1073741823 < asC {
		goto k4
	}
	asD = asC + -1
	*(*int32)(unsafe.Add(a, uint32(I5))) = asD
	if asD != 0 {
		goto k4
	}
	m.Env.X_Py_Dealloc(m, I5)
	a = m.M
k4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	asE = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < asE {
		goto k5
	}
	asF = asE + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = asF
	if asF != 0 {
		goto k5
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
k5:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bvi = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bvi
	bvj = m.G1
	bvk = *(*int32)(unsafe.Add(a, uint32(bvj)+uint32(_consts[805])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bvk
	bvl = Fn400(m, am, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bvl
	I6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	asG = *(*int32)(unsafe.Add(a, uint32(I6)))
	if 1073741823 < asG {
		goto k6
	}
	asH = asG + -1
	*(*int32)(unsafe.Add(a, uint32(I6))) = asH
	if asH != 0 {
		goto k6
	}
	m.Env.X_Py_Dealloc(m, I6)
	a = m.M
k6:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	asI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < asI {
		goto k7
	}
	asJ = asI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = asJ
	if asJ != 0 {
		goto k7
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
k7:
	sj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if sj == 0 {
		goto kX
	}
	bvm = m.G1
	asK = *(*int32)(unsafe.Add(a, uint32(bvm)+uint32(_consts[806])))
	bvn = *(*int32)(unsafe.Add(a, uint32(sj)+4))
	asL = *(*int32)(unsafe.Add(a, uint32(bvn)+72))
	if asL == 0 {
		goto zp
	}
	bvo = m.T0[asL].(func(*base.Module, int32, int32) int32)(m, sj, asK)
	a = m.M
	d1 = bvo
zq:
	if d1 != 0 {
		goto zr
	}
	hs = 0
	KM = hs
	KN = hs
	KO = hs
	KP = hs
	KQ = hs
	KR = hs
	goto k3
zp:
	bvp = m.Env.PyObject_GetAttr(m, sj, asK)
	a = m.M
	d1 = bvp
	goto zq
zr:
	I7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	asM = *(*int32)(unsafe.Add(a, uint32(I7)))
	if 1073741823 < asM {
		goto k8
	}
	asN = asM + -1
	*(*int32)(unsafe.Add(a, uint32(I7))) = asN
	if asN != 0 {
		goto k8
	}
	m.Env.X_Py_Dealloc(m, I7)
	a = m.M
k8:
	asO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = asO
	asP = m.G1
	bvq = *(*int32)(unsafe.Add(a, uint32(asP)+uint32(_consts[1])))
	bvr = *(*int32)(unsafe.Add(a, uint32(asP)+uint32(_consts[807])))
	bvs = m.Env.PyDict_SetItem(m, bvq, bvr, d1)
	a = m.M
	if !(asO <= bvs) {
		I8 = 0
		ayL = I8
		ayM = I8
		ayN = I8
		ayO = d1
		goto zj
	}
	asQ = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < asQ {
		goto k9
	}
	asR = asQ + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = asR
	if asR != 0 {
		goto k9
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
k9:
	asS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = asS
	bvt = m.G1
	bvu = *(*int32)(unsafe.Add(a, uint32(bvt)+uint32(_consts[801])))
	os = Fn383(m, bvu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = os
	if os == asS {
		goto la
	}
	bvv = m.G1
	asT = *(*int32)(unsafe.Add(a, uint32(bvv)+uint32(_consts[802])))
	bvw = *(*int32)(unsafe.Add(a, uint32(os)+4))
	asU = *(*int32)(unsafe.Add(a, uint32(bvw)+72))
	if asU == 0 {
		goto zs
	}
	bvx = m.T0[asU].(func(*base.Module, int32, int32) int32)(m, os, asT)
	a = m.M
	ht = bvx
zt:
	if ht != 0 {
		goto zu
	}
	asV = 0
	ayE = asV
	ayF = asV
zv:
	ayG = 0
	ayH = ayE
	ayI = ayF
	ayJ = ayG
	ayK = ayG
zw:
	KL = 0
	c = ayH
	j = 6219
	d = ayI
	e = ayJ
	f = ayK
	g = KL
	h = KL
	i = KL
	k = l
	goto a
la:
	ek = 0
	c = ek
	j = 6219
	d = ek
	e = ek
	f = ek
	g = ek
	h = ek
	i = ek
	k = l
	goto a
zs:
	bvy = m.Env.PyObject_GetAttr(m, os, asT)
	a = m.M
	ht = bvy
	goto zt
zu:
	I9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	asW = *(*int32)(unsafe.Add(a, uint32(I9)))
	if 1073741823 < asW {
		goto lb
	}
	asX = asW + -1
	*(*int32)(unsafe.Add(a, uint32(I9))) = asX
	if asX != 0 {
		goto lb
	}
	m.Env.X_Py_Dealloc(m, I9)
	a = m.M
lb:
	asY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = asY
	bvz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bvz
	bvA = m.G1
	bvB = *(*int32)(unsafe.Add(a, uint32(bvA)+uint32(_consts[808])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bvB
	b9 = Fn400(m, ht, b+68, -2147483647)
	a = m.M
	bvC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn369(m, bvC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = asY
	asZ = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < asZ {
		goto lc
	}
	as0 = asZ + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = as0
	if as0 != 0 {
		goto lc
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
lc:
	if b9 == 0 {
		goto la
	}
	bvD = m.G1
	as1 = *(*int32)(unsafe.Add(a, uint32(bvD)+uint32(_consts[806])))
	bvE = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	as2 = *(*int32)(unsafe.Add(a, uint32(bvE)+72))
	if as2 == 0 {
		goto zx
	}
	bvF = m.T0[as2].(func(*base.Module, int32, int32) int32)(m, b9, as1)
	a = m.M
	d2 = bvF
zy:
	if d2 != 0 {
		goto zz
	}
	Ja = 0
	ayH = Ja
	ayI = Ja
	ayJ = Ja
	ayK = b9
	goto zw
zx:
	bvG = m.Env.PyObject_GetAttr(m, b9, as1)
	a = m.M
	d2 = bvG
	goto zy
zz:
	as3 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < as3 {
		goto ld
	}
	as4 = as3 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = as4
	if as4 != 0 {
		goto ld
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ld:
	as5 = m.G1
	bvH = *(*int32)(unsafe.Add(a, uint32(as5)+uint32(_consts[1])))
	bvI = *(*int32)(unsafe.Add(a, uint32(as5)+uint32(_consts[809])))
	bvJ = m.Env.PyDict_SetItem(m, bvH, bvI, d2)
	a = m.M
	if !(0 <= bvJ) {
		ayE = 0
		ayF = d2
		goto zv
	}
	as6 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < as6 {
		goto le
	}
	as7 = as6 + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = as7
	if as7 != 0 {
		goto le
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
le:
	bvK = m.G1
	bvL = *(*int32)(unsafe.Add(a, uint32(bvK)+uint32(_consts[801])))
	ot = Fn383(m, bvL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ot
	if ot == 0 {
		goto aj
	}
	bvM = m.G1
	as8 = *(*int32)(unsafe.Add(a, uint32(bvM)+uint32(_consts[802])))
	bvN = *(*int32)(unsafe.Add(a, uint32(ot)+4))
	as9 = *(*int32)(unsafe.Add(a, uint32(bvN)+72))
	if as9 == 0 {
		goto zA
	}
	bvO = m.T0[as9].(func(*base.Module, int32, int32) int32)(m, ot, as8)
	a = m.M
	Jb = bvO
zB:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Jb
	if Jb == 0 {
		goto aj
	}
	Jc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ata = *(*int32)(unsafe.Add(a, uint32(Jc)))
	if 1073741823 < ata {
		goto lf
	}
	atb = ata + -1
	*(*int32)(unsafe.Add(a, uint32(Jc))) = atb
	if atb != 0 {
		goto lf
	}
	m.Env.X_Py_Dealloc(m, Jc)
	a = m.M
lf:
	atc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = atc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = atc
	bvQ = m.G1
	bvR = *(*int32)(unsafe.Add(a, uint32(bvQ)+uint32(_consts[810])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bvR
	bvS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ca = Fn400(m, bvS, b+68, -2147483647)
	a = m.M
	Jd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	atd = *(*int32)(unsafe.Add(a, uint32(Jd)))
	if 1073741823 < atd {
		goto lg
	}
	ate = atd + -1
	*(*int32)(unsafe.Add(a, uint32(Jd))) = ate
	if ate != 0 {
		goto lg
	}
	m.Env.X_Py_Dealloc(m, Jd)
	a = m.M
lg:
	atf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = atf
	if ca == atf {
		goto aj
	}
	bvT = m.G1
	atg = *(*int32)(unsafe.Add(a, uint32(bvT)+uint32(_consts[806])))
	bvU = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	ath = *(*int32)(unsafe.Add(a, uint32(bvU)+72))
	if ath == 0 {
		goto zC
	}
	bvV = m.T0[ath].(func(*base.Module, int32, int32) int32)(m, ca, atg)
	a = m.M
	Je = bvV
zD:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Je
	if Je != 0 {
		goto zE
	}
	KJ = 0
	KK = ca
lh:
	oG = 0
	c = KJ
	j = 6220
	d = KK
	e = oG
	f = oG
	g = oG
	h = oG
	i = oG
	k = l
	goto a
aj:
	ayD = 0
	KJ = ayD
	KK = ayD
	goto lh
zA:
	bvP = m.Env.PyObject_GetAttr(m, ot, as8)
	a = m.M
	Jb = bvP
	goto zB
zC:
	bvW = m.Env.PyObject_GetAttr(m, ca, atg)
	a = m.M
	Je = bvW
	goto zD
zE:
	ati = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ati {
		goto li
	}
	atj = ati + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = atj
	if atj != 0 {
		goto li
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
li:
	atk = m.G1
	bvX = *(*int32)(unsafe.Add(a, uint32(atk)+uint32(_consts[1])))
	bvY = *(*int32)(unsafe.Add(a, uint32(atk)+uint32(_consts[811])))
	bvZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bv0 = m.Env.PyDict_SetItem(m, bvX, bvY, bvZ)
	a = m.M
	if !(0 <= bv0) {
		atl = 0
		KJ = atl
		KK = atl
		goto lh
	}
	Jf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	atm = *(*int32)(unsafe.Add(a, uint32(Jf)))
	if 1073741823 < atm {
		goto lj
	}
	atn = atm + -1
	*(*int32)(unsafe.Add(a, uint32(Jf))) = atn
	if atn != 0 {
		goto lj
	}
	m.Env.X_Py_Dealloc(m, Jf)
	a = m.M
lj:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bv1 = m.G1
	bv2 = *(*int32)(unsafe.Add(a, uint32(bv1)+uint32(_consts[801])))
	cb = Fn383(m, bv2)
	a = m.M
	if cb != 0 {
		goto zF
	}
	sk = 0
	KE = sk
	KF = sk
	KG = sk
	KH = sk
lk:
	KI = 0
	c = KE
	j = 6231
	d = KF
	e = KG
	f = KH
	g = KI
	h = KI
	i = KI
	k = l
	goto a
zF:
	bv3 = m.G1
	ato = *(*int32)(unsafe.Add(a, uint32(bv3)+uint32(_consts[802])))
	bv4 = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	atp = *(*int32)(unsafe.Add(a, uint32(bv4)+72))
	if atp == 0 {
		goto zG
	}
	bv5 = m.T0[atp].(func(*base.Module, int32, int32) int32)(m, cb, ato)
	a = m.M
	Jg = bv5
zH:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Jg
	if Jg != 0 {
		goto zI
	}
	Jh = 0
	KE = Jh
	KF = Jh
	KG = Jh
	KH = cb
	goto lk
zG:
	bv6 = m.Env.PyObject_GetAttr(m, cb, ato)
	a = m.M
	Jg = bv6
	goto zH
zI:
	atq = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < atq {
		goto ll
	}
	atr = atq + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = atr
	if atr != 0 {
		goto ll
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ll:
	bv7 = m.G1
	bv8 = *(*int32)(unsafe.Add(a, uint32(bv7)+uint32(_consts[801])))
	cc = Fn383(m, bv8)
	a = m.M
	if cc != 0 {
		goto zJ
	}
	sl = 0
	ays = sl
	ayt = sl
	ayu = sl
	ayv = sl
zK:
	ayw = 0
	ayx = ays
	ayy = ayt
	ayz = ayu
	ayA = ayv
	ayB = ayw
	ayC = ayw
zL:
	c = ayx
	j = 6249
	d = ayy
	e = ayz
	f = ayA
	g = ayB
	h = ayC
	i = 0
	k = l
	goto a
zJ:
	bv9 = m.G1
	ats = *(*int32)(unsafe.Add(a, uint32(bv9)+uint32(_consts[803])))
	bwa = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	att = *(*int32)(unsafe.Add(a, uint32(bwa)+72))
	if att == 0 {
		goto zM
	}
	bwb = m.T0[att].(func(*base.Module, int32, int32) int32)(m, cc, ats)
	a = m.M
	d3 = bwb
zN:
	if d3 != 0 {
		goto zO
	}
	Ji = 0
	ays = Ji
	ayt = Ji
	ayu = Ji
	ayv = cc
	goto zK
zM:
	bwc = m.Env.PyObject_GetAttr(m, cc, ats)
	a = m.M
	d3 = bwc
	goto zN
zO:
	atu = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < atu {
		goto lm
	}
	atv = atu + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = atv
	if atv != 0 {
		goto lm
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
lm:
	bwd = m.G1
	bwe = *(*int32)(unsafe.Add(a, uint32(bwd)+uint32(_consts[801])))
	cd = Fn383(m, bwe)
	a = m.M
	if cd == 0 {
		goto ln
	}
	bwf = m.G1
	atw = *(*int32)(unsafe.Add(a, uint32(bwf)+uint32(_consts[812])))
	bwg = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	atx = *(*int32)(unsafe.Add(a, uint32(bwg)+72))
	if atx == 0 {
		goto zP
	}
	bwh = m.T0[atx].(func(*base.Module, int32, int32) int32)(m, cd, atw)
	a = m.M
	Jj = bwh
zQ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Jj
	if Jj != 0 {
		goto zR
	}
	Jk = 0
	ayo = Jk
	ayp = Jk
	ayq = Jk
	ayr = cd
zS:
	ayx = ayo
	ayy = ayp
	ayz = ayq
	ayA = ayr
	ayB = 0
	ayC = d3
	goto zL
ln:
	sN = 0
	ayo = sN
	ayp = sN
	ayq = sN
	ayr = sN
	goto zS
zP:
	bwi = m.Env.PyObject_GetAttr(m, cd, atw)
	a = m.M
	Jj = bwi
	goto zQ
zR:
	aty = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aty {
		goto lo
	}
	atz = aty + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = atz
	if atz != 0 {
		goto lo
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
lo:
	bwj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ou = Fn407(m, d3, bwj)
	a = m.M
	if ou == 0 {
		goto ln
	}
	atA = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < atA {
		goto lp
	}
	atB = atA + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = atB
	if atB != 0 {
		goto lp
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
lp:
	Jl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	atC = *(*int32)(unsafe.Add(a, uint32(Jl)))
	if 1073741823 < atC {
		goto lq
	}
	atD = atC + -1
	*(*int32)(unsafe.Add(a, uint32(Jl))) = atD
	if atD != 0 {
		goto lq
	}
	m.Env.X_Py_Dealloc(m, Jl)
	a = m.M
lq:
	atE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = atE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = atE
	bwk = m.G1
	bwl = *(*int32)(unsafe.Add(a, uint32(bwk)+uint32(_consts[813])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bwl
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ou
	bwm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bwn = Fn400(m, bwm, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bwn
	atF = *(*int32)(unsafe.Add(a, uint32(ou)))
	if 1073741823 < atF {
		goto lr
	}
	atG = atF + -1
	*(*int32)(unsafe.Add(a, uint32(ou))) = atG
	if atG != 0 {
		goto lr
	}
	m.Env.X_Py_Dealloc(m, ou)
	a = m.M
lr:
	Jm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	atH = *(*int32)(unsafe.Add(a, uint32(Jm)))
	if 1073741823 < atH {
		goto ls
	}
	atI = atH + -1
	*(*int32)(unsafe.Add(a, uint32(Jm))) = atI
	if atI != 0 {
		goto ls
	}
	m.Env.X_Py_Dealloc(m, Jm)
	a = m.M
ls:
	atJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = atJ
	atK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if atK == atJ {
		goto lt
	}
	atL = m.G1
	bwo = *(*int32)(unsafe.Add(a, uint32(atL)+uint32(_consts[1])))
	bwp = *(*int32)(unsafe.Add(a, uint32(atL)+uint32(_consts[814])))
	bwq = m.Env.PyDict_SetItem(m, bwo, bwp, atK)
	a = m.M
	if bwq < 0 {
		goto lt
	}
	Jn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	atM = *(*int32)(unsafe.Add(a, uint32(Jn)))
	if 1073741823 < atM {
		goto lu
	}
	atN = atM + -1
	*(*int32)(unsafe.Add(a, uint32(Jn))) = atN
	if atN != 0 {
		goto lu
	}
	m.Env.X_Py_Dealloc(m, Jn)
	a = m.M
lu:
	atO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = atO
	atP = m.G1
	atQ = *(*int32)(unsafe.Add(a, uint32(atP)+uint32(_consts[801])))
	Jo = *(*int32)(unsafe.Add(a, uint32(atP)+uint32(_consts[0])))
	bwr = *(*int32)(unsafe.Add(a, uint32(Jo)+4))
	atR = *(*int32)(unsafe.Add(a, uint32(bwr)+76))
	if atR == atO {
		goto zT
	}
	bws = m.T0[atR].(func(*base.Module, int32, int32, int32) int32)(m, Jo, atQ, 0)
	a = m.M
	atS = bws
zU:
	atT = 0
	if atT <= atS {
		goto zV
	}
	S = 6251
	T = atT
	U = l
	goto f
lt:
	sM = 0
	KE = sM
	KF = sM
	KG = sM
	KH = sM
	goto lk
zT:
	bwt = m.Env.PyObject_SetAttr(m, Jo, atQ, int32(0))
	a = m.M
	atS = bwt
	goto zU
zV:
	hu = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn385(m, hu, b+48, b+52, b+60)
	a = m.M
	bwu = m.G1
	bwv = *(*int32)(unsafe.Add(a, uint32(bwu)+uint32(_consts[815])))
	Jp = 0
	Jq = Fn384(m, bwv, Jp, Jp)
	a = m.M
	if Jq == Jp {
		goto lv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Jq
	atU = m.G1
	bww = *(*int32)(unsafe.Add(a, uint32(atU)+uint32(_consts[1])))
	bwx = *(*int32)(unsafe.Add(a, uint32(atU)+uint32(_consts[816])))
	bwy = m.Env.PyDict_SetItem(m, bww, bwx, Jq)
	a = m.M
	if bwy < 0 {
		goto lv
	}
	Jr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	atV = *(*int32)(unsafe.Add(a, uint32(Jr)))
	if 1073741823 < atV {
		goto lw
	}
	atW = atV + -1
	*(*int32)(unsafe.Add(a, uint32(Jr))) = atW
	if atW != 0 {
		goto lw
	}
	m.Env.X_Py_Dealloc(m, Jr)
	a = m.M
lw:
	sm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = sm
	bwz = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn369(m, bwz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sm
	bwA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn369(m, bwA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sm
	bwB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn369(m, bwB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = sm
zW:
	ov = m.G1
	at0 = 0
	bwL = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[817])))
	bwM = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[72])))
	bwN = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[1])))
	bwO = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[818])))
	Js = Fn391(m, ov+660288, at0, bwL, bwM, bwN, bwO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Js
	if Js == at0 {
		goto lx
	}
	bwP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Js)
	a = m.M
	bwQ = m.G1
	at1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Jt = *(*int32)(unsafe.Add(a, uint32(bwQ)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(at1)+64)) = Jt
	at2 = *(*int32)(unsafe.Add(a, uint32(Jt)))
	if 1073741823 < at2 {
		at3 = at1
		goto zX
	}
	*(*int32)(unsafe.Add(a, uint32(Jt))) = at2 + 1
	bwR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	at3 = bwR
zX:
	at4 = m.G1
	bwS = *(*int32)(unsafe.Add(a, uint32(at4)+uint32(_consts[1])))
	bwT = *(*int32)(unsafe.Add(a, uint32(at4)+uint32(_consts[817])))
	bwU = m.Env.PyDict_SetItem(m, bwS, bwT, at3)
	a = m.M
	if bwU < 0 {
		goto lx
	}
	Ju = *(*int32)(unsafe.Add(a, uint32(b)+44))
	at5 = *(*int32)(unsafe.Add(a, uint32(Ju)))
	if 1073741823 < at5 {
		goto ly
	}
	at6 = at5 + -1
	*(*int32)(unsafe.Add(a, uint32(Ju))) = at6
	if at6 != 0 {
		goto ly
	}
	m.Env.X_Py_Dealloc(m, Ju)
	a = m.M
ly:
	Jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Jv
	ow = m.G1
	bwV = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[819])))
	bwW = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[72])))
	bwX = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[1])))
	bwY = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[820])))
	Jw = Fn391(m, ow+660304, Jv, bwV, bwW, bwX, bwY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Jw
	if Jw == Jv {
		goto lz
	}
	bwZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Jw)
	a = m.M
	at7 = m.G1
	bw0 = *(*int32)(unsafe.Add(a, uint32(at7)+uint32(_consts[1])))
	bw1 = *(*int32)(unsafe.Add(a, uint32(at7)+uint32(_consts[819])))
	bw2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bw3 = m.Env.PyDict_SetItem(m, bw0, bw1, bw2)
	a = m.M
	if bw3 < 0 {
		goto lz
	}
	Jx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	at8 = *(*int32)(unsafe.Add(a, uint32(Jx)))
	if 1073741823 < at8 {
		goto lA
	}
	at9 = at8 + -1
	*(*int32)(unsafe.Add(a, uint32(Jx))) = at9
	if at9 != 0 {
		goto lA
	}
	m.Env.X_Py_Dealloc(m, Jx)
	a = m.M
lA:
	Jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Jy
	ox = m.G1
	bw4 = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[821])))
	bw5 = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[72])))
	bw6 = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[1])))
	bw7 = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[822])))
	Jz = Fn391(m, ox+660320, Jy, bw4, bw5, bw6, bw7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Jz
	if Jz == Jy {
		goto lB
	}
	bw8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Jz)
	a = m.M
	aua = m.G1
	bw9 = *(*int32)(unsafe.Add(a, uint32(aua)+uint32(_consts[1])))
	bxa = *(*int32)(unsafe.Add(a, uint32(aua)+uint32(_consts[821])))
	bxb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bxc = m.Env.PyDict_SetItem(m, bw9, bxa, bxb)
	a = m.M
	if bxc < 0 {
		goto lB
	}
	JA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aub = *(*int32)(unsafe.Add(a, uint32(JA)))
	if 1073741823 < aub {
		goto lC
	}
	auc = aub + -1
	*(*int32)(unsafe.Add(a, uint32(JA))) = auc
	if auc != 0 {
		goto lC
	}
	m.Env.X_Py_Dealloc(m, JA)
	a = m.M
lC:
	JB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = JB
	oy = m.G1
	bxd = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[823])))
	bxe = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[72])))
	bxf = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[1])))
	bxg = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[824])))
	JC = Fn391(m, oy+660336, JB, bxd, bxe, bxf, bxg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = JC
	if JC == JB {
		goto lD
	}
	bxh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, JC)
	a = m.M
	bxi = m.G1
	aud = *(*int32)(unsafe.Add(a, uint32(b)+44))
	JD = *(*int32)(unsafe.Add(a, uint32(bxi)+uint32(_consts[825])))
	*(*int32)(unsafe.Add(a, uint32(aud)+64)) = JD
	aue = *(*int32)(unsafe.Add(a, uint32(JD)))
	if 1073741823 < aue {
		auf = aud
		goto zY
	}
	*(*int32)(unsafe.Add(a, uint32(JD))) = aue + 1
	bxj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	auf = bxj
zY:
	aug = m.G1
	bxk = *(*int32)(unsafe.Add(a, uint32(aug)+uint32(_consts[1])))
	bxl = *(*int32)(unsafe.Add(a, uint32(aug)+uint32(_consts[823])))
	bxm = m.Env.PyDict_SetItem(m, bxk, bxl, auf)
	a = m.M
	if bxm < 0 {
		goto lD
	}
	JE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	auh = *(*int32)(unsafe.Add(a, uint32(JE)))
	if 1073741823 < auh {
		goto lE
	}
	aui = auh + -1
	*(*int32)(unsafe.Add(a, uint32(JE))) = aui
	if aui != 0 {
		goto lE
	}
	m.Env.X_Py_Dealloc(m, JE)
	a = m.M
lE:
	JF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = JF
	oz = m.G1
	bxn = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[826])))
	bxo = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[72])))
	bxp = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[1])))
	bxq = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[827])))
	JG = Fn391(m, oz+660352, JF, bxn, bxo, bxp, bxq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = JG
	if JG == JF {
		goto lF
	}
	bxr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, JG)
	a = m.M
	auj = m.G1
	bxs = *(*int32)(unsafe.Add(a, uint32(auj)+uint32(_consts[1])))
	bxt = *(*int32)(unsafe.Add(a, uint32(auj)+uint32(_consts[826])))
	bxu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bxv = m.Env.PyDict_SetItem(m, bxs, bxt, bxu)
	a = m.M
	if bxv < 0 {
		goto lF
	}
	JH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	auk = *(*int32)(unsafe.Add(a, uint32(JH)))
	if 1073741823 < auk {
		goto lG
	}
	aul = auk + -1
	*(*int32)(unsafe.Add(a, uint32(JH))) = aul
	if aul != 0 {
		goto lG
	}
	m.Env.X_Py_Dealloc(m, JH)
	a = m.M
lG:
	JI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = JI
	oA = m.G1
	bxw = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[828])))
	bxx = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[72])))
	bxy = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[1])))
	bxz = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[829])))
	JJ = Fn391(m, oA+660368, JI, bxw, bxx, bxy, bxz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = JJ
	if JJ == JI {
		goto lH
	}
	bxA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, JJ)
	a = m.M
	aum = m.G1
	bxB = *(*int32)(unsafe.Add(a, uint32(aum)+uint32(_consts[1])))
	bxC = *(*int32)(unsafe.Add(a, uint32(aum)+uint32(_consts[828])))
	bxD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bxE = m.Env.PyDict_SetItem(m, bxB, bxC, bxD)
	a = m.M
	if bxE < 0 {
		goto lH
	}
	JK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aun = *(*int32)(unsafe.Add(a, uint32(JK)))
	if 1073741823 < aun {
		goto lI
	}
	auo = aun + -1
	*(*int32)(unsafe.Add(a, uint32(JK))) = auo
	if auo != 0 {
		goto lI
	}
	m.Env.X_Py_Dealloc(m, JK)
	a = m.M
lI:
	JL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = JL
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = JL
	bxF = m.G1
	bxG = *(*int32)(unsafe.Add(a, uint32(bxF)+uint32(_consts[16])))
	oB = Fn383(m, bxG)
	a = m.M
	if oB == JL {
		goto ak
	}
	bxH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bxH
	bxI = m.G1
	bxJ = *(*int32)(unsafe.Add(a, uint32(bxI)+uint32(_consts[830])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bxJ
	bxK = Fn400(m, oB, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bxK
	bxL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn369(m, bxL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	aup = *(*int32)(unsafe.Add(a, uint32(oB)))
	if 1073741823 < aup {
		goto lJ
	}
	auq = aup + -1
	*(*int32)(unsafe.Add(a, uint32(oB))) = auq
	if auq != 0 {
		goto lJ
	}
	m.Env.X_Py_Dealloc(m, oB)
	a = m.M
lJ:
	aur = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aur == 0 {
		goto ak
	}
	aus = m.G1
	bxM = *(*int32)(unsafe.Add(a, uint32(aus)+uint32(_consts[1])))
	bxN = *(*int32)(unsafe.Add(a, uint32(aus)+uint32(_consts[831])))
	bxO = m.Env.PyDict_SetItem(m, bxM, bxN, aur)
	a = m.M
	if bxO < 0 {
		goto ak
	}
	JM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aut = *(*int32)(unsafe.Add(a, uint32(JM)))
	if 1073741823 < aut {
		goto lK
	}
	auu = aut + -1
	*(*int32)(unsafe.Add(a, uint32(JM))) = auu
	if auu != 0 {
		goto lK
	}
	m.Env.X_Py_Dealloc(m, JM)
	a = m.M
lK:
	auv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = auv
	bxP = m.G1
	bxQ = *(*int32)(unsafe.Add(a, uint32(bxP)+uint32(_consts[16])))
	JN = Fn383(m, bxQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = JN
	if JN == auv {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bxR = m.G1
	bxS = *(*int32)(unsafe.Add(a, uint32(bxR)+uint32(_consts[832])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bxS
	auw = Fn400(m, JN, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = auw
	JO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aux = *(*int32)(unsafe.Add(a, uint32(JO)))
	if 1073741823 < aux {
		JP = auw
		goto zZ
	}
	auy = aux + -1
	*(*int32)(unsafe.Add(a, uint32(JO))) = auy
	if auy != 0 {
		goto z0
	}
	m.Env.X_Py_Dealloc(m, JO)
	a = m.M
z0:
	bxT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	JP = bxT
zZ:
	auz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = auz
	if JP == auz {
		goto al
	}
	auA = m.G1
	bxU = *(*int32)(unsafe.Add(a, uint32(auA)+uint32(_consts[1])))
	bxV = *(*int32)(unsafe.Add(a, uint32(auA)+uint32(_consts[833])))
	bxW = m.Env.PyDict_SetItem(m, bxU, bxV, JP)
	a = m.M
	if bxW < 0 {
		goto al
	}
	JQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	auB = *(*int32)(unsafe.Add(a, uint32(JQ)))
	if 1073741823 < auB {
		goto lL
	}
	auC = auB + -1
	*(*int32)(unsafe.Add(a, uint32(JQ))) = auC
	if auC != 0 {
		goto lL
	}
	m.Env.X_Py_Dealloc(m, JQ)
	a = m.M
lL:
	JR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = JR
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = JR
	bxX = m.G1
	bxY = *(*int32)(unsafe.Add(a, uint32(bxX)+uint32(_consts[16])))
	oC = Fn383(m, bxY)
	a = m.M
	if oC == JR {
		goto am
	}
	bxZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bxZ
	bx0 = m.G1
	bx1 = *(*int32)(unsafe.Add(a, uint32(bx0)+uint32(_consts[834])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx1
	bx2 = Fn400(m, oC, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bx2
	bx3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn369(m, bx3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	auD = *(*int32)(unsafe.Add(a, uint32(oC)))
	if 1073741823 < auD {
		goto lM
	}
	auE = auD + -1
	*(*int32)(unsafe.Add(a, uint32(oC))) = auE
	if auE != 0 {
		goto lM
	}
	m.Env.X_Py_Dealloc(m, oC)
	a = m.M
lM:
	auF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if auF == 0 {
		goto am
	}
	auG = m.G1
	bx4 = *(*int32)(unsafe.Add(a, uint32(auG)+uint32(_consts[1])))
	bx5 = *(*int32)(unsafe.Add(a, uint32(auG)+uint32(_consts[835])))
	bx6 = m.Env.PyDict_SetItem(m, bx4, bx5, auF)
	a = m.M
	if bx6 < 0 {
		goto am
	}
	JS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	auH = *(*int32)(unsafe.Add(a, uint32(JS)))
	if 1073741823 < auH {
		goto lN
	}
	auI = auH + -1
	*(*int32)(unsafe.Add(a, uint32(JS))) = auI
	if auI != 0 {
		goto lN
	}
	m.Env.X_Py_Dealloc(m, JS)
	a = m.M
lN:
	auJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = auJ
	bx7 = m.G1
	bx8 = *(*int32)(unsafe.Add(a, uint32(bx7)+uint32(_consts[16])))
	JT = Fn383(m, bx8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = JT
	if JT == auJ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bx9 = m.G1
	bya = *(*int32)(unsafe.Add(a, uint32(bx9)+uint32(_consts[796])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bya
	auK = Fn400(m, JT, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = auK
	JU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	auL = *(*int32)(unsafe.Add(a, uint32(JU)))
	if 1073741823 < auL {
		JV = auK
		goto z1
	}
	auM = auL + -1
	*(*int32)(unsafe.Add(a, uint32(JU))) = auM
	if auM != 0 {
		goto z2
	}
	m.Env.X_Py_Dealloc(m, JU)
	a = m.M
z2:
	byb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	JV = byb
z1:
	auN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = auN
	if JV == auN {
		goto an
	}
	auO = m.G1
	byc = *(*int32)(unsafe.Add(a, uint32(auO)+uint32(_consts[1])))
	byd = *(*int32)(unsafe.Add(a, uint32(auO)+uint32(_consts[836])))
	bye = m.Env.PyDict_SetItem(m, byc, byd, JV)
	a = m.M
	if bye < 0 {
		goto an
	}
	JW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	auP = *(*int32)(unsafe.Add(a, uint32(JW)))
	if 1073741823 < auP {
		goto lO
	}
	auQ = auP + -1
	*(*int32)(unsafe.Add(a, uint32(JW))) = auQ
	if auQ != 0 {
		goto lO
	}
	m.Env.X_Py_Dealloc(m, JW)
	a = m.M
lO:
	JX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = JX
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = JX
	byf = m.G1
	byg = *(*int32)(unsafe.Add(a, uint32(byf)+uint32(_consts[16])))
	oD = Fn383(m, byg)
	a = m.M
	if oD == JX {
		goto ao
	}
	byh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = byh
	byi = m.G1
	byj = *(*int32)(unsafe.Add(a, uint32(byi)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = byj
	byk = Fn400(m, oD, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = byk
	byl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn369(m, byl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	auR = *(*int32)(unsafe.Add(a, uint32(oD)))
	if 1073741823 < auR {
		goto lP
	}
	auS = auR + -1
	*(*int32)(unsafe.Add(a, uint32(oD))) = auS
	if auS != 0 {
		goto lP
	}
	m.Env.X_Py_Dealloc(m, oD)
	a = m.M
lP:
	auT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if auT == 0 {
		goto ao
	}
	auU = m.G1
	bym = *(*int32)(unsafe.Add(a, uint32(auU)+uint32(_consts[1])))
	byn = *(*int32)(unsafe.Add(a, uint32(auU)+uint32(_consts[837])))
	byo = m.Env.PyDict_SetItem(m, bym, byn, auT)
	a = m.M
	if byo < 0 {
		goto ao
	}
	JY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	auV = *(*int32)(unsafe.Add(a, uint32(JY)))
	if 1073741823 < auV {
		goto lQ
	}
	auW = auV + -1
	*(*int32)(unsafe.Add(a, uint32(JY))) = auW
	if auW != 0 {
		goto lQ
	}
	m.Env.X_Py_Dealloc(m, JY)
	a = m.M
lQ:
	auX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = auX
	byp = m.G1
	byq = *(*int32)(unsafe.Add(a, uint32(byp)+uint32(_consts[16])))
	JZ = Fn383(m, byq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = JZ
	if JZ == auX {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	byr = m.G1
	bys = *(*int32)(unsafe.Add(a, uint32(byr)+uint32(_consts[838])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bys
	auY = Fn400(m, JZ, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = auY
	J0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	auZ = *(*int32)(unsafe.Add(a, uint32(J0)))
	if 1073741823 < auZ {
		J1 = auY
		goto z3
	}
	au0 = auZ + -1
	*(*int32)(unsafe.Add(a, uint32(J0))) = au0
	if au0 != 0 {
		goto z4
	}
	m.Env.X_Py_Dealloc(m, J0)
	a = m.M
z4:
	byt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	J1 = byt
z3:
	au1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au1
	if J1 == au1 {
		goto ap
	}
	au2 = m.G1
	byu = *(*int32)(unsafe.Add(a, uint32(au2)+uint32(_consts[1])))
	byv = *(*int32)(unsafe.Add(a, uint32(au2)+uint32(_consts[839])))
	byw = m.Env.PyDict_SetItem(m, byu, byv, J1)
	a = m.M
	if byw < 0 {
		goto ap
	}
	J2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	au3 = *(*int32)(unsafe.Add(a, uint32(J2)))
	if 1073741823 < au3 {
		goto lR
	}
	au4 = au3 + -1
	*(*int32)(unsafe.Add(a, uint32(J2))) = au4
	if au4 != 0 {
		goto lR
	}
	m.Env.X_Py_Dealloc(m, J2)
	a = m.M
lR:
	au5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au5
	byx = m.G1
	byy = *(*int32)(unsafe.Add(a, uint32(byx)+uint32(_consts[831])))
	au6 = Fn383(m, byy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au6
	if au6 == au5 {
		goto lS
	}
	byz = m.G1
	byA = *(*int32)(unsafe.Add(a, uint32(byz)+uint32(_consts[833])))
	J3 = Fn383(m, byA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J3
	if J3 == 0 {
		goto lS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J3
	byB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = byB
	hv = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if hv != 0 {
		goto z5
	}
	sp = 0
	Kz = sp
	KA = sp
	KB = sp
	KC = sp
lT:
	KD = 0
	c = Kz
	j = 6495
	d = KA
	e = KB
	f = KC
	g = KD
	h = KD
	i = KD
	k = l
	goto a
lx:
	ej = 0
	c = ej
	j = 6261
	d = ej
	e = ej
	f = ej
	g = ej
	h = ej
	i = ej
	k = l
	goto a
lz:
	ei = 0
	c = ei
	j = 6344
	d = ei
	e = ei
	f = ei
	g = ei
	h = ei
	i = ei
	k = l
	goto a
lB:
	eh = 0
	c = eh
	j = 6371
	d = eh
	e = eh
	f = eh
	g = eh
	h = eh
	i = eh
	k = l
	goto a
lD:
	eg = 0
	c = eg
	j = 6394
	d = eg
	e = eg
	f = eg
	g = eg
	h = eg
	i = eg
	k = l
	goto a
lF:
	ef = 0
	c = ef
	j = 6431
	d = ef
	e = ef
	f = ef
	g = ef
	h = ef
	i = ef
	k = l
	goto a
lH:
	ee = 0
	c = ee
	j = 6441
	d = ee
	e = ee
	f = ee
	g = ee
	h = ee
	i = ee
	k = l
	goto a
ak:
	ed = 0
	c = ed
	j = 6487
	d = ed
	e = ed
	f = ed
	g = ed
	h = ed
	i = ed
	k = l
	goto a
al:
	ec = 0
	c = ec
	j = 6488
	d = ec
	e = ec
	f = ec
	g = ec
	h = ec
	i = ec
	k = l
	goto a
am:
	eb = 0
	c = eb
	j = 6489
	d = eb
	e = eb
	f = eb
	g = eb
	h = eb
	i = eb
	k = l
	goto a
an:
	ea = 0
	c = ea
	j = 6490
	d = ea
	e = ea
	f = ea
	g = ea
	h = ea
	i = ea
	k = l
	goto a
ao:
	d9 = 0
	c = d9
	j = 6491
	d = d9
	e = d9
	f = d9
	g = d9
	h = d9
	i = d9
	k = l
	goto a
ap:
	d8 = 0
	c = d8
	j = 6492
	d = d8
	e = d8
	f = d8
	g = d8
	h = d8
	i = d8
	k = l
	goto a
lS:
	sL = 0
	Kz = sL
	KA = sL
	KB = sL
	KC = sL
	goto lT
G:
	Ky = 0
	c = sH
	j = 6499
	d = sI
	e = sJ
	f = sK
	g = Ky
	h = Ky
	i = Ky
	k = l
	goto a
H:
	Kx = 0
	c = sD
	j = 6501
	d = sE
	e = sF
	f = sG
	g = Kx
	h = Kx
	i = Kx
	k = l
	goto a
I:
	Kw = 0
	c = sz
	j = 6502
	d = sA
	e = sB
	f = sC
	g = Kw
	h = Kw
	i = Kw
	k = l
	goto a
q:
	ayn = 0
	az7 = ayn
	az8 = 1
	az9 = ayn
	aAa = d7
	goto mJ
b:
	sy = 0
	tb = sy
	tc = 1
	td = sy
	te = sy
	tf = s
	tg = sy
	goto W
c:
	sx = 0
	tb = sx
	tc = 1
	td = sx
	te = sx
	tf = sx
	tg = t
	goto W
z6:
	bD0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bD1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bD2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn392(m, hu, bD0, bD1, bD2)
	a = m.M
	S = 6257
	T = 0
	U = l
	goto f
lv:
	bwC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn369(m, bwC)
	a = m.M
	sn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sn
	bwD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn369(m, bwD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = sn
	bwE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn369(m, bwE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sn
	bwF = m.G3
	bwG = *(*int32)(unsafe.Add(a, uint32(bwF)))
	bwH = Fn388(m, hu, bwG)
	a = m.M
	if bwH == sn {
		goto z6
	}
	so = *(*int32)(unsafe.Add(a, uint32(hu)+88))
	atX = 0
	*(*int32)(unsafe.Add(a, uint32(hu)+88)) = atX
	if so == atX {
		goto aq
	}
	atY = *(*int32)(unsafe.Add(a, uint32(so)))
	if 1073741823 < atY {
		goto aq
	}
	atZ = atY + -1
	*(*int32)(unsafe.Add(a, uint32(so))) = atZ
	if atZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, so)
	a = m.M
aq:
	bwI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bwJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bwK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn392(m, hu, bwI, bwJ, bwK)
	a = m.M
	goto zW
z5:
	J4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	au7 = *(*int32)(unsafe.Add(a, uint32(J4)))
	if 1073741823 < au7 {
		goto lU
	}
	au8 = au7 + -1
	*(*int32)(unsafe.Add(a, uint32(J4))) = au8
	if au8 != 0 {
		goto lU
	}
	m.Env.X_Py_Dealloc(m, J4)
	a = m.M
lU:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	J5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	au9 = *(*int32)(unsafe.Add(a, uint32(J5)))
	if 1073741823 < au9 {
		goto lV
	}
	ava = au9 + -1
	*(*int32)(unsafe.Add(a, uint32(J5))) = ava
	if ava != 0 {
		goto lV
	}
	m.Env.X_Py_Dealloc(m, J5)
	a = m.M
lV:
	avb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = avb
	avc = m.G1
	byC = *(*int32)(unsafe.Add(a, uint32(avc)+uint32(_consts[1])))
	byD = *(*int32)(unsafe.Add(a, uint32(avc)+uint32(_consts[840])))
	byE = m.Env.PyDict_SetItem(m, byC, byD, hv)
	a = m.M
	if !(avb <= byE) {
		J6 = 0
		Kz = J6
		KA = J6
		KB = J6
		KC = hv
		goto lT
	}
	avd = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < avd {
		goto lW
	}
	ave = avd + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = ave
	if ave != 0 {
		goto lW
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
lW:
	byF = m.G1
	byG = *(*int32)(unsafe.Add(a, uint32(byF)+uint32(_consts[65])))
	ce = Fn383(m, byG)
	a = m.M
	if ce == 0 {
		sq = 0
		sH = sq
		sI = sq
		sJ = sq
		sK = sq
		goto G
	}
	byH = m.G1
	avf = *(*int32)(unsafe.Add(a, uint32(byH)+uint32(_consts[841])))
	byI = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	avg = *(*int32)(unsafe.Add(a, uint32(byI)+72))
	if avg == 0 {
		goto z7
	}
	byJ = m.T0[avg].(func(*base.Module, int32, int32) int32)(m, ce, avf)
	a = m.M
	J7 = byJ
z8:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J7
	if J7 != 0 {
		goto z9
	}
	J8 = 0
	sH = J8
	sI = J8
	sJ = J8
	sK = ce
	goto G
z7:
	byK = m.Env.PyObject_GetAttr(m, ce, avf)
	a = m.M
	J7 = byK
	goto z8
z9:
	avh = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < avh {
		goto lX
	}
	avi = avh + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = avi
	if avi != 0 {
		goto lX
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
lX:
	byL = m.G1
	avj = *(*int32)(unsafe.Add(a, uint32(byL)+uint32(_consts[842])))
	J9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	byM = *(*int32)(unsafe.Add(a, uint32(J9)+4))
	avk = *(*int32)(unsafe.Add(a, uint32(byM)+72))
	if avk == 0 {
		goto Aa
	}
	byN = m.T0[avk].(func(*base.Module, int32, int32) int32)(m, J9, avj)
	a = m.M
	d4 = byN
Ab:
	if d4 != 0 {
		goto Ac
	}
	sr = 0
	sH = sr
	sI = sr
	sJ = sr
	sK = sr
	goto G
Aa:
	byO = m.Env.PyObject_GetAttr(m, J9, avj)
	a = m.M
	d4 = byO
	goto Ab
Ac:
	Ka = *(*int32)(unsafe.Add(a, uint32(b)+40))
	avl = *(*int32)(unsafe.Add(a, uint32(Ka)))
	if 1073741823 < avl {
		goto lY
	}
	avm = avl + -1
	*(*int32)(unsafe.Add(a, uint32(Ka))) = avm
	if avm != 0 {
		goto lY
	}
	m.Env.X_Py_Dealloc(m, Ka)
	a = m.M
lY:
	avn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = avn
	avo = m.G1
	byP = *(*int32)(unsafe.Add(a, uint32(avo)+uint32(_consts[1])))
	byQ = *(*int32)(unsafe.Add(a, uint32(avo)+uint32(_consts[843])))
	byR = m.Env.PyDict_SetItem(m, byP, byQ, d4)
	a = m.M
	if !(avn <= byR) {
		Kb = 0
		sH = Kb
		sI = Kb
		sJ = Kb
		sK = d4
		goto G
	}
	avp = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < avp {
		goto lZ
	}
	avq = avp + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = avq
	if avq != 0 {
		goto lZ
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
lZ:
	byS = m.G1
	byT = *(*int32)(unsafe.Add(a, uint32(byS)+uint32(_consts[65])))
	cf = Fn383(m, byT)
	a = m.M
	if cf == 0 {
		ss = 0
		sD = ss
		sE = ss
		sF = ss
		sG = ss
		goto H
	}
	byU = m.G1
	avr = *(*int32)(unsafe.Add(a, uint32(byU)+uint32(_consts[841])))
	byV = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	avs = *(*int32)(unsafe.Add(a, uint32(byV)+72))
	if avs == 0 {
		goto Ad
	}
	byW = m.T0[avs].(func(*base.Module, int32, int32) int32)(m, cf, avr)
	a = m.M
	Kc = byW
Ae:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Kc
	if Kc != 0 {
		goto Af
	}
	Kd = 0
	sD = Kd
	sE = Kd
	sF = Kd
	sG = cf
	goto H
Ad:
	byX = m.Env.PyObject_GetAttr(m, cf, avr)
	a = m.M
	Kc = byX
	goto Ae
Af:
	avt = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < avt {
		goto l0
	}
	avu = avt + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = avu
	if avu != 0 {
		goto l0
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
l0:
	byY = m.G1
	avv = *(*int32)(unsafe.Add(a, uint32(byY)+uint32(_consts[844])))
	Ke = *(*int32)(unsafe.Add(a, uint32(b)+40))
	byZ = *(*int32)(unsafe.Add(a, uint32(Ke)+4))
	avw = *(*int32)(unsafe.Add(a, uint32(byZ)+72))
	if avw == 0 {
		goto Ag
	}
	by0 = m.T0[avw].(func(*base.Module, int32, int32) int32)(m, Ke, avv)
	a = m.M
	d5 = by0
Ah:
	if d5 != 0 {
		goto Ai
	}
	st = 0
	sD = st
	sE = st
	sF = st
	sG = st
	goto H
Ag:
	by1 = m.Env.PyObject_GetAttr(m, Ke, avv)
	a = m.M
	d5 = by1
	goto Ah
Ai:
	Kf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	avx = *(*int32)(unsafe.Add(a, uint32(Kf)))
	if 1073741823 < avx {
		goto l1
	}
	avy = avx + -1
	*(*int32)(unsafe.Add(a, uint32(Kf))) = avy
	if avy != 0 {
		goto l1
	}
	m.Env.X_Py_Dealloc(m, Kf)
	a = m.M
l1:
	avz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = avz
	avA = m.G1
	by2 = *(*int32)(unsafe.Add(a, uint32(avA)+uint32(_consts[1])))
	by3 = *(*int32)(unsafe.Add(a, uint32(avA)+uint32(_consts[845])))
	by4 = m.Env.PyDict_SetItem(m, by2, by3, d5)
	a = m.M
	if !(avz <= by4) {
		Kg = 0
		sD = Kg
		sE = Kg
		sF = Kg
		sG = d5
		goto H
	}
	avB = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < avB {
		goto l2
	}
	avC = avB + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = avC
	if avC != 0 {
		goto l2
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
l2:
	by5 = m.G1
	by6 = *(*int32)(unsafe.Add(a, uint32(by5)+uint32(_consts[65])))
	cg = Fn383(m, by6)
	a = m.M
	if cg == 0 {
		su = 0
		sz = su
		sA = su
		sB = su
		sC = su
		goto I
	}
	by7 = m.G1
	avD = *(*int32)(unsafe.Add(a, uint32(by7)+uint32(_consts[841])))
	by8 = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	avE = *(*int32)(unsafe.Add(a, uint32(by8)+72))
	if avE == 0 {
		goto Aj
	}
	by9 = m.T0[avE].(func(*base.Module, int32, int32) int32)(m, cg, avD)
	a = m.M
	Kh = by9
Ak:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Kh
	if Kh != 0 {
		goto Al
	}
	Ki = 0
	sz = Ki
	sA = Ki
	sB = Ki
	sC = cg
	goto I
Aj:
	bza = m.Env.PyObject_GetAttr(m, cg, avD)
	a = m.M
	Kh = bza
	goto Ak
Al:
	avF = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < avF {
		goto l3
	}
	avG = avF + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = avG
	if avG != 0 {
		goto l3
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
l3:
	bzb = m.G1
	avH = *(*int32)(unsafe.Add(a, uint32(bzb)+uint32(_consts[846])))
	Kj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bzc = *(*int32)(unsafe.Add(a, uint32(Kj)+4))
	avI = *(*int32)(unsafe.Add(a, uint32(bzc)+72))
	if avI == 0 {
		goto Am
	}
	bzd = m.T0[avI].(func(*base.Module, int32, int32) int32)(m, Kj, avH)
	a = m.M
	d6 = bzd
An:
	if d6 != 0 {
		goto Ao
	}
	sv = 0
	sz = sv
	sA = sv
	sB = sv
	sC = sv
	goto I
Am:
	bze = m.Env.PyObject_GetAttr(m, Kj, avH)
	a = m.M
	d6 = bze
	goto An
Ao:
	Kk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	avJ = *(*int32)(unsafe.Add(a, uint32(Kk)))
	if 1073741823 < avJ {
		goto l4
	}
	avK = avJ + -1
	*(*int32)(unsafe.Add(a, uint32(Kk))) = avK
	if avK != 0 {
		goto l4
	}
	m.Env.X_Py_Dealloc(m, Kk)
	a = m.M
l4:
	avL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = avL
	avM = m.G1
	bzf = *(*int32)(unsafe.Add(a, uint32(avM)+uint32(_consts[1])))
	bzg = *(*int32)(unsafe.Add(a, uint32(avM)+uint32(_consts[847])))
	bzh = m.Env.PyDict_SetItem(m, bzf, bzg, d6)
	a = m.M
	if !(avL <= bzh) {
		Kl = 0
		sz = Kl
		sA = Kl
		sB = Kl
		sC = d6
		goto I
	}
	avN = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < avN {
		goto l5
	}
	avO = avN + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = avO
	if avO != 0 {
		goto l5
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
l5:
	oE = 6505
	bzi = m.G1
	bzj = *(*int32)(unsafe.Add(a, uint32(bzi)+uint32(_consts[843])))
	hw = Fn383(m, bzj)
	a = m.M
	if hw == 0 {
		ay7 = oE
		goto j7
	}
	bzk = m.G1
	bzl = *(*int32)(unsafe.Add(a, uint32(bzk)+uint32(_consts[131])))
	avP = Fn394(m, hw, bzl, 2, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = avP
	if avP == 0 {
		Km = 0
		th = Km
		ti = oE
		tj = Km
		tk = Km
		tl = hw
		tm = l
		goto x
	}
	avQ = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < avQ {
		goto l6
	}
	avR = avQ + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = avR
	if avR != 0 {
		goto l6
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
l6:
	bzm = m.G1
	bzn = *(*int32)(unsafe.Add(a, uint32(bzm)+uint32(_consts[843])))
	hx = Fn383(m, bzn)
	a = m.M
	if hx == 0 {
		h9 = oE
		ia = l
		goto r
	}
	bzo = m.G1
	bzp = *(*int32)(unsafe.Add(a, uint32(bzo)+uint32(_consts[133])))
	bzq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	avS = m.Env.PyNumber_Power(m, bzp, bzq, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = avS
	if avS == 0 {
		Kn = 0
		th = Kn
		ti = oE
		tj = Kn
		tk = Kn
		tl = hx
		tm = l
		goto x
	}
	Ko = *(*int32)(unsafe.Add(a, uint32(b)+40))
	avT = *(*int32)(unsafe.Add(a, uint32(Ko)))
	if 1073741823 < avT {
		goto l7
	}
	avU = avT + -1
	*(*int32)(unsafe.Add(a, uint32(Ko))) = avU
	if avU != 0 {
		goto l7
	}
	m.Env.X_Py_Dealloc(m, Ko)
	a = m.M
l7:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	avV = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < avV {
		goto l8
	}
	avW = avV + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = avW
	if avW != 0 {
		goto l8
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
l8:
	avX = m.G1
	bzr = *(*int32)(unsafe.Add(a, uint32(avX)+uint32(_consts[1])))
	bzs = *(*int32)(unsafe.Add(a, uint32(avX)+uint32(_consts[848])))
	bzt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bzu = m.Env.PyDict_SetItem(m, bzr, bzs, bzt)
	a = m.M
	if bzu < 0 {
		ev = oE
		ew = l
		goto s
	}
	Kp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	avY = *(*int32)(unsafe.Add(a, uint32(Kp)))
	if 1073741823 < avY {
		goto l9
	}
	avZ = avY + -1
	*(*int32)(unsafe.Add(a, uint32(Kp))) = avZ
	if avZ != 0 {
		goto l9
	}
	m.Env.X_Py_Dealloc(m, Kp)
	a = m.M
l9:
	av0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av0
	av1 = m.G1
	av2 = *(*int32)(unsafe.Add(a, uint32(av1)+uint32(_consts[65])))
	Kq = *(*int32)(unsafe.Add(a, uint32(av1)+uint32(_consts[0])))
	bzv = *(*int32)(unsafe.Add(a, uint32(Kq)+4))
	av3 = *(*int32)(unsafe.Add(a, uint32(bzv)+76))
	if av3 == av0 {
		goto Ap
	}
	bzw = m.T0[av3].(func(*base.Module, int32, int32, int32) int32)(m, Kq, av2, 0)
	a = m.M
	av4 = bzw
Aq:
	av5 = 0
	if av5 <= av4 {
		goto Ar
	}
	S = 6506
	T = av5
	U = l
	goto f
Ap:
	bzx = m.Env.PyObject_SetAttr(m, Kq, av2, int32(0))
	a = m.M
	av4 = bzx
	goto Aq
Ar:
	oF = m.G1
	av6 = 0
	bzy = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[849])))
	bzz = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[72])))
	bzA = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[1])))
	bzB = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[850])))
	Kr = Fn391(m, oF+660384, av6, bzy, bzz, bzA, bzB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Kr
	av7 = 6508
	if Kr == av6 {
		ev = av7
		ew = l
		goto s
	}
	bzC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Kr)
	a = m.M
	ch = 0
	av8 = m.G1
	bzD = *(*int32)(unsafe.Add(a, uint32(av8)+uint32(_consts[1])))
	bzE = *(*int32)(unsafe.Add(a, uint32(av8)+uint32(_consts[849])))
	bzF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bzG = m.Env.PyDict_SetItem(m, bzD, bzE, bzF)
	a = m.M
	if bzG < ch {
		c = ch
		j = av7
		d = ch
		e = ch
		f = ch
		g = ch
		h = ch
		i = ch
		k = l
		goto a
	}
	Ks = *(*int32)(unsafe.Add(a, uint32(b)+44))
	av9 = *(*int32)(unsafe.Add(a, uint32(Ks)))
	if 1073741823 < av9 {
		goto ma
	}
	awa = av9 + -1
	*(*int32)(unsafe.Add(a, uint32(Ks))) = awa
	if awa != 0 {
		goto ma
	}
	m.Env.X_Py_Dealloc(m, Ks)
	a = m.M
ma:
	Kt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Kt
	Ku = m.Env.X_PyDict_NewPresized(m, int32(66))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ku
	if Ku == Kt {
		d7 = Kt
		goto q
	}
	awb = 0
	awc = m.G1
	bzH = *(*int32)(unsafe.Add(a, uint32(awc)+uint32(_consts[851])))
	bzI = *(*int32)(unsafe.Add(a, uint32(awc)+uint32(_consts[852])))
	bzJ = m.Env.PyDict_SetItem(m, Ku, bzH, bzI)
	a = m.M
	if bzJ < awb {
		d7 = awb
		goto q
	}
	awd = m.G1
	awe = 0
	bzK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bzL = *(*int32)(unsafe.Add(a, uint32(awd)+uint32(_consts[853])))
	bzM = *(*int32)(unsafe.Add(a, uint32(awd)+uint32(_consts[854])))
	bzN = m.Env.PyDict_SetItem(m, bzK, bzL, bzM)
	a = m.M
	if bzN < awe {
		d7 = awe
		goto q
	}
	awf = m.G1
	awg = 0
	bzO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bzP = *(*int32)(unsafe.Add(a, uint32(awf)+uint32(_consts[855])))
	bzQ = *(*int32)(unsafe.Add(a, uint32(awf)+uint32(_consts[856])))
	bzR = m.Env.PyDict_SetItem(m, bzO, bzP, bzQ)
	a = m.M
	if bzR < awg {
		d7 = awg
		goto q
	}
	awh = m.G1
	awi = 0
	bzS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bzT = *(*int32)(unsafe.Add(a, uint32(awh)+uint32(_consts[857])))
	bzU = *(*int32)(unsafe.Add(a, uint32(awh)+uint32(_consts[858])))
	bzV = m.Env.PyDict_SetItem(m, bzS, bzT, bzU)
	a = m.M
	if bzV < awi {
		d7 = awi
		goto q
	}
	awj = m.G1
	awk = 0
	bzW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bzX = *(*int32)(unsafe.Add(a, uint32(awj)+uint32(_consts[859])))
	bzY = *(*int32)(unsafe.Add(a, uint32(awj)+uint32(_consts[860])))
	bzZ = m.Env.PyDict_SetItem(m, bzW, bzX, bzY)
	a = m.M
	if bzZ < awk {
		d7 = awk
		goto q
	}
	awl = m.G1
	awm = 0
	bz0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bz1 = *(*int32)(unsafe.Add(a, uint32(awl)+uint32(_consts[861])))
	bz2 = *(*int32)(unsafe.Add(a, uint32(awl)+uint32(_consts[862])))
	bz3 = m.Env.PyDict_SetItem(m, bz0, bz1, bz2)
	a = m.M
	if bz3 < awm {
		d7 = awm
		goto q
	}
	awn = m.G1
	awo = 0
	bz4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bz5 = *(*int32)(unsafe.Add(a, uint32(awn)+uint32(_consts[863])))
	bz6 = *(*int32)(unsafe.Add(a, uint32(awn)+uint32(_consts[864])))
	bz7 = m.Env.PyDict_SetItem(m, bz4, bz5, bz6)
	a = m.M
	if bz7 < awo {
		s = awo
		goto b
	}
	awp = m.G1
	awq = 0
	bz8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bz9 = *(*int32)(unsafe.Add(a, uint32(awp)+uint32(_consts[865])))
	bAa = *(*int32)(unsafe.Add(a, uint32(awp)+uint32(_consts[866])))
	bAb = m.Env.PyDict_SetItem(m, bz8, bz9, bAa)
	a = m.M
	if bAb < awq {
		s = awq
		goto b
	}
	awr = m.G1
	aws = 0
	bAc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bAd = *(*int32)(unsafe.Add(a, uint32(awr)+uint32(_consts[867])))
	bAe = *(*int32)(unsafe.Add(a, uint32(awr)+uint32(_consts[868])))
	bAf = m.Env.PyDict_SetItem(m, bAc, bAd, bAe)
	a = m.M
	if bAf < aws {
		s = aws
		goto b
	}
	awt = m.G1
	awu = 0
	bAg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bAh = *(*int32)(unsafe.Add(a, uint32(awt)+uint32(_consts[869])))
	bAi = *(*int32)(unsafe.Add(a, uint32(awt)+uint32(_consts[870])))
	bAj = m.Env.PyDict_SetItem(m, bAg, bAh, bAi)
	a = m.M
	if bAj < awu {
		s = awu
		goto b
	}
	awv = m.G1
	aww = 0
	bAk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bAl = *(*int32)(unsafe.Add(a, uint32(awv)+uint32(_consts[871])))
	bAm = *(*int32)(unsafe.Add(a, uint32(awv)+uint32(_consts[872])))
	bAn = m.Env.PyDict_SetItem(m, bAk, bAl, bAm)
	a = m.M
	if bAn < aww {
		s = aww
		goto b
	}
	awx = m.G1
	awy = 0
	bAo = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bAp = *(*int32)(unsafe.Add(a, uint32(awx)+uint32(_consts[873])))
	bAq = *(*int32)(unsafe.Add(a, uint32(awx)+uint32(_consts[874])))
	bAr = m.Env.PyDict_SetItem(m, bAo, bAp, bAq)
	a = m.M
	if bAr < awy {
		s = awy
		goto b
	}
	awz = m.G1
	awA = 0
	bAs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bAt = *(*int32)(unsafe.Add(a, uint32(awz)+uint32(_consts[875])))
	bAu = *(*int32)(unsafe.Add(a, uint32(awz)+uint32(_consts[876])))
	bAv = m.Env.PyDict_SetItem(m, bAs, bAt, bAu)
	a = m.M
	if bAv < awA {
		s = awA
		goto b
	}
	awB = m.G1
	awC = 0
	bAw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bAx = *(*int32)(unsafe.Add(a, uint32(awB)+uint32(_consts[877])))
	bAy = *(*int32)(unsafe.Add(a, uint32(awB)+uint32(_consts[878])))
	bAz = m.Env.PyDict_SetItem(m, bAw, bAx, bAy)
	a = m.M
	if bAz < awC {
		s = awC
		goto b
	}
	awD = m.G1
	awE = 0
	bAA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bAB = *(*int32)(unsafe.Add(a, uint32(awD)+uint32(_consts[879])))
	bAC = *(*int32)(unsafe.Add(a, uint32(awD)+uint32(_consts[880])))
	bAD = m.Env.PyDict_SetItem(m, bAA, bAB, bAC)
	a = m.M
	if bAD < awE {
		s = awE
		goto b
	}
	awF = m.G1
	awG = 0
	bAE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bAF = *(*int32)(unsafe.Add(a, uint32(awF)+uint32(_consts[881])))
	bAG = *(*int32)(unsafe.Add(a, uint32(awF)+uint32(_consts[882])))
	bAH = m.Env.PyDict_SetItem(m, bAE, bAF, bAG)
	a = m.M
	if bAH < awG {
		s = awG
		goto b
	}
	awH = m.G1
	awI = 0
	bAI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bAJ = *(*int32)(unsafe.Add(a, uint32(awH)+uint32(_consts[883])))
	bAK = *(*int32)(unsafe.Add(a, uint32(awH)+uint32(_consts[884])))
	bAL = m.Env.PyDict_SetItem(m, bAI, bAJ, bAK)
	a = m.M
	if bAL < awI {
		s = awI
		goto b
	}
	awJ = m.G1
	awK = 0
	bAM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bAN = *(*int32)(unsafe.Add(a, uint32(awJ)+uint32(_consts[885])))
	bAO = *(*int32)(unsafe.Add(a, uint32(awJ)+uint32(_consts[886])))
	bAP = m.Env.PyDict_SetItem(m, bAM, bAN, bAO)
	a = m.M
	if bAP < awK {
		s = awK
		goto b
	}
	awL = m.G1
	awM = 0
	bAQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bAR = *(*int32)(unsafe.Add(a, uint32(awL)+uint32(_consts[887])))
	bAS = *(*int32)(unsafe.Add(a, uint32(awL)+uint32(_consts[888])))
	bAT = m.Env.PyDict_SetItem(m, bAQ, bAR, bAS)
	a = m.M
	if bAT < awM {
		s = awM
		goto b
	}
	awN = m.G1
	awO = 0
	bAU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bAV = *(*int32)(unsafe.Add(a, uint32(awN)+uint32(_consts[889])))
	bAW = *(*int32)(unsafe.Add(a, uint32(awN)+uint32(_consts[890])))
	bAX = m.Env.PyDict_SetItem(m, bAU, bAV, bAW)
	a = m.M
	if bAX < awO {
		s = awO
		goto b
	}
	awP = m.G1
	awQ = 0
	bAY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bAZ = *(*int32)(unsafe.Add(a, uint32(awP)+uint32(_consts[891])))
	bA0 = *(*int32)(unsafe.Add(a, uint32(awP)+uint32(_consts[892])))
	bA1 = m.Env.PyDict_SetItem(m, bAY, bAZ, bA0)
	a = m.M
	if bA1 < awQ {
		s = awQ
		goto b
	}
	awR = m.G1
	awS = 0
	bA2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bA3 = *(*int32)(unsafe.Add(a, uint32(awR)+uint32(_consts[893])))
	bA4 = *(*int32)(unsafe.Add(a, uint32(awR)+uint32(_consts[894])))
	bA5 = m.Env.PyDict_SetItem(m, bA2, bA3, bA4)
	a = m.M
	if bA5 < awS {
		s = awS
		goto b
	}
	awT = m.G1
	awU = 0
	bA6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bA7 = *(*int32)(unsafe.Add(a, uint32(awT)+uint32(_consts[895])))
	bA8 = *(*int32)(unsafe.Add(a, uint32(awT)+uint32(_consts[896])))
	bA9 = m.Env.PyDict_SetItem(m, bA6, bA7, bA8)
	a = m.M
	if bA9 < awU {
		s = awU
		goto b
	}
	awV = m.G1
	awW = 0
	bBa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bBb = *(*int32)(unsafe.Add(a, uint32(awV)+uint32(_consts[897])))
	bBc = *(*int32)(unsafe.Add(a, uint32(awV)+uint32(_consts[898])))
	bBd = m.Env.PyDict_SetItem(m, bBa, bBb, bBc)
	a = m.M
	if bBd < awW {
		s = awW
		goto b
	}
	awX = m.G1
	awY = 0
	bBe = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bBf = *(*int32)(unsafe.Add(a, uint32(awX)+uint32(_consts[899])))
	bBg = *(*int32)(unsafe.Add(a, uint32(awX)+uint32(_consts[900])))
	bBh = m.Env.PyDict_SetItem(m, bBe, bBf, bBg)
	a = m.M
	if bBh < awY {
		s = awY
		goto b
	}
	awZ = m.G1
	aw0 = 0
	bBi = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bBj = *(*int32)(unsafe.Add(a, uint32(awZ)+uint32(_consts[901])))
	bBk = *(*int32)(unsafe.Add(a, uint32(awZ)+uint32(_consts[902])))
	bBl = m.Env.PyDict_SetItem(m, bBi, bBj, bBk)
	a = m.M
	if bBl < aw0 {
		s = aw0
		goto b
	}
	aw1 = m.G1
	aw2 = 0
	bBm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bBn = *(*int32)(unsafe.Add(a, uint32(aw1)+uint32(_consts[903])))
	bBo = *(*int32)(unsafe.Add(a, uint32(aw1)+uint32(_consts[904])))
	bBp = m.Env.PyDict_SetItem(m, bBm, bBn, bBo)
	a = m.M
	if bBp < aw2 {
		s = aw2
		goto b
	}
	aw3 = m.G1
	aw4 = 0
	bBq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bBr = *(*int32)(unsafe.Add(a, uint32(aw3)+uint32(_consts[905])))
	bBs = *(*int32)(unsafe.Add(a, uint32(aw3)+uint32(_consts[906])))
	bBt = m.Env.PyDict_SetItem(m, bBq, bBr, bBs)
	a = m.M
	if bBt < aw4 {
		s = aw4
		goto b
	}
	aw5 = m.G1
	aw6 = 0
	bBu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bBv = *(*int32)(unsafe.Add(a, uint32(aw5)+uint32(_consts[907])))
	bBw = *(*int32)(unsafe.Add(a, uint32(aw5)+uint32(_consts[908])))
	bBx = m.Env.PyDict_SetItem(m, bBu, bBv, bBw)
	a = m.M
	if bBx < aw6 {
		s = aw6
		goto b
	}
	aw7 = m.G1
	aw8 = 0
	bBy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bBz = *(*int32)(unsafe.Add(a, uint32(aw7)+uint32(_consts[909])))
	bBA = *(*int32)(unsafe.Add(a, uint32(aw7)+uint32(_consts[910])))
	bBB = m.Env.PyDict_SetItem(m, bBy, bBz, bBA)
	a = m.M
	if bBB < aw8 {
		s = aw8
		goto b
	}
	aw9 = m.G1
	axa = 0
	bBC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bBD = *(*int32)(unsafe.Add(a, uint32(aw9)+uint32(_consts[911])))
	bBE = *(*int32)(unsafe.Add(a, uint32(aw9)+uint32(_consts[912])))
	bBF = m.Env.PyDict_SetItem(m, bBC, bBD, bBE)
	a = m.M
	if bBF < axa {
		s = axa
		goto b
	}
	axb = m.G1
	axc = 0
	bBG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bBH = *(*int32)(unsafe.Add(a, uint32(axb)+uint32(_consts[913])))
	bBI = *(*int32)(unsafe.Add(a, uint32(axb)+uint32(_consts[914])))
	bBJ = m.Env.PyDict_SetItem(m, bBG, bBH, bBI)
	a = m.M
	if bBJ < axc {
		s = axc
		goto b
	}
	axd = m.G1
	axe = 0
	bBK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bBL = *(*int32)(unsafe.Add(a, uint32(axd)+uint32(_consts[915])))
	bBM = *(*int32)(unsafe.Add(a, uint32(axd)+uint32(_consts[916])))
	bBN = m.Env.PyDict_SetItem(m, bBK, bBL, bBM)
	a = m.M
	if bBN < axe {
		s = axe
		goto b
	}
	axf = m.G1
	axg = 0
	bBO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bBP = *(*int32)(unsafe.Add(a, uint32(axf)+uint32(_consts[917])))
	bBQ = *(*int32)(unsafe.Add(a, uint32(axf)+uint32(_consts[918])))
	bBR = m.Env.PyDict_SetItem(m, bBO, bBP, bBQ)
	a = m.M
	if bBR < axg {
		s = axg
		goto b
	}
	axh = m.G1
	axi = 0
	bBS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bBT = *(*int32)(unsafe.Add(a, uint32(axh)+uint32(_consts[919])))
	bBU = *(*int32)(unsafe.Add(a, uint32(axh)+uint32(_consts[920])))
	bBV = m.Env.PyDict_SetItem(m, bBS, bBT, bBU)
	a = m.M
	if bBV < axi {
		s = axi
		goto b
	}
	axj = m.G1
	axk = 0
	bBW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bBX = *(*int32)(unsafe.Add(a, uint32(axj)+uint32(_consts[921])))
	bBY = *(*int32)(unsafe.Add(a, uint32(axj)+uint32(_consts[922])))
	bBZ = m.Env.PyDict_SetItem(m, bBW, bBX, bBY)
	a = m.M
	if bBZ < axk {
		s = axk
		goto b
	}
	axl = m.G1
	axm = 0
	bB0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bB1 = *(*int32)(unsafe.Add(a, uint32(axl)+uint32(_consts[923])))
	bB2 = *(*int32)(unsafe.Add(a, uint32(axl)+uint32(_consts[924])))
	bB3 = m.Env.PyDict_SetItem(m, bB0, bB1, bB2)
	a = m.M
	if bB3 < axm {
		s = axm
		goto b
	}
	axn = m.G1
	axo = 0
	bB4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bB5 = *(*int32)(unsafe.Add(a, uint32(axn)+uint32(_consts[925])))
	bB6 = *(*int32)(unsafe.Add(a, uint32(axn)+uint32(_consts[926])))
	bB7 = m.Env.PyDict_SetItem(m, bB4, bB5, bB6)
	a = m.M
	if bB7 < axo {
		s = axo
		goto b
	}
	axp = m.G1
	axq = 0
	bB8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bB9 = *(*int32)(unsafe.Add(a, uint32(axp)+uint32(_consts[927])))
	bCa = *(*int32)(unsafe.Add(a, uint32(axp)+uint32(_consts[928])))
	bCb = m.Env.PyDict_SetItem(m, bB8, bB9, bCa)
	a = m.M
	if bCb < axq {
		s = axq
		goto b
	}
	axr = m.G1
	axs = 0
	bCc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bCd = *(*int32)(unsafe.Add(a, uint32(axr)+uint32(_consts[929])))
	bCe = *(*int32)(unsafe.Add(a, uint32(axr)+uint32(_consts[930])))
	bCf = m.Env.PyDict_SetItem(m, bCc, bCd, bCe)
	a = m.M
	if bCf < axs {
		s = axs
		goto b
	}
	axt = m.G1
	axu = 0
	bCg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bCh = *(*int32)(unsafe.Add(a, uint32(axt)+uint32(_consts[931])))
	bCi = *(*int32)(unsafe.Add(a, uint32(axt)+uint32(_consts[932])))
	bCj = m.Env.PyDict_SetItem(m, bCg, bCh, bCi)
	a = m.M
	if !(axu <= bCj) {
		sw = 0
		tb = sw
		tc = 1
		td = sw
		te = sw
		tf = axu
		tg = sw
		goto W
	}
	axv = m.G1
	axw = 0
	bCk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bCl = *(*int32)(unsafe.Add(a, uint32(axv)+uint32(_consts[933])))
	bCm = *(*int32)(unsafe.Add(a, uint32(axv)+uint32(_consts[934])))
	bCn = m.Env.PyDict_SetItem(m, bCk, bCl, bCm)
	a = m.M
	if bCn < axw {
		t = axw
		goto c
	}
	axx = m.G1
	axy = 0
	bCo = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bCp = *(*int32)(unsafe.Add(a, uint32(axx)+uint32(_consts[935])))
	bCq = *(*int32)(unsafe.Add(a, uint32(axx)+uint32(_consts[936])))
	bCr = m.Env.PyDict_SetItem(m, bCo, bCp, bCq)
	a = m.M
	if bCr < axy {
		t = axy
		goto c
	}
	axz = m.G1
	axA = 0
	bCs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bCt = *(*int32)(unsafe.Add(a, uint32(axz)+uint32(_consts[937])))
	bCu = *(*int32)(unsafe.Add(a, uint32(axz)+uint32(_consts[938])))
	bCv = m.Env.PyDict_SetItem(m, bCs, bCt, bCu)
	a = m.M
	if bCv < axA {
		t = axA
		goto c
	}
	axB = m.G1
	axC = 0
	bCw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bCx = *(*int32)(unsafe.Add(a, uint32(axB)+uint32(_consts[939])))
	bCy = *(*int32)(unsafe.Add(a, uint32(axB)+uint32(_consts[940])))
	bCz = m.Env.PyDict_SetItem(m, bCw, bCx, bCy)
	a = m.M
	if bCz < axC {
		t = axC
		goto c
	}
	axD = m.G1
	axE = 0
	bCA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bCB = *(*int32)(unsafe.Add(a, uint32(axD)+uint32(_consts[941])))
	bCC = *(*int32)(unsafe.Add(a, uint32(axD)+uint32(_consts[942])))
	bCD = m.Env.PyDict_SetItem(m, bCA, bCB, bCC)
	a = m.M
	if bCD < axE {
		t = axE
		goto c
	}
	axF = m.G1
	axG = 0
	bCE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bCF = *(*int32)(unsafe.Add(a, uint32(axF)+uint32(_consts[943])))
	bCG = *(*int32)(unsafe.Add(a, uint32(axF)+uint32(_consts[944])))
	bCH = m.Env.PyDict_SetItem(m, bCE, bCF, bCG)
	a = m.M
	if bCH < axG {
		t = axG
		goto c
	}
	axH = m.G1
	axI = 0
	bCI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bCJ = *(*int32)(unsafe.Add(a, uint32(axH)+uint32(_consts[945])))
	bCK = *(*int32)(unsafe.Add(a, uint32(axH)+uint32(_consts[946])))
	bCL = m.Env.PyDict_SetItem(m, bCI, bCJ, bCK)
	a = m.M
	if bCL < axI {
		t = axI
		goto c
	}
	axJ = m.G1
	axK = 0
	bCM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bCN = *(*int32)(unsafe.Add(a, uint32(axJ)+uint32(_consts[947])))
	bCO = *(*int32)(unsafe.Add(a, uint32(axJ)+uint32(_consts[948])))
	bCP = m.Env.PyDict_SetItem(m, bCM, bCN, bCO)
	a = m.M
	if bCP < axK {
		t = axK
		goto c
	}
	axL = m.G1
	axM = 0
	bCQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bCR = *(*int32)(unsafe.Add(a, uint32(axL)+uint32(_consts[949])))
	bCS = *(*int32)(unsafe.Add(a, uint32(axL)+uint32(_consts[950])))
	bCT = m.Env.PyDict_SetItem(m, bCQ, bCR, bCS)
	a = m.M
	if bCT < axM {
		t = axM
		goto c
	}
	axN = m.G1
	axO = 0
	bCU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bCV = *(*int32)(unsafe.Add(a, uint32(axN)+uint32(_consts[951])))
	bCW = *(*int32)(unsafe.Add(a, uint32(axN)+uint32(_consts[952])))
	bCX = m.Env.PyDict_SetItem(m, bCU, bCV, bCW)
	a = m.M
	if bCX < axO {
		t = axO
		goto c
	}
	axP = m.G1
	axQ = 0
	bCY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bCZ = *(*int32)(unsafe.Add(a, uint32(axP)+uint32(_consts[953])))
	bC0 = *(*int32)(unsafe.Add(a, uint32(axP)+uint32(_consts[954])))
	bC1 = m.Env.PyDict_SetItem(m, bCY, bCZ, bC0)
	a = m.M
	if bC1 < axQ {
		t = axQ
		goto c
	}
	axR = m.G1
	axS = 0
	bC2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bC3 = *(*int32)(unsafe.Add(a, uint32(axR)+uint32(_consts[955])))
	bC4 = *(*int32)(unsafe.Add(a, uint32(axR)+uint32(_consts[956])))
	bC5 = m.Env.PyDict_SetItem(m, bC2, bC3, bC4)
	a = m.M
	if bC5 < axS {
		t = axS
		goto c
	}
	axT = m.G1
	axU = 0
	bC6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bC7 = *(*int32)(unsafe.Add(a, uint32(axT)+uint32(_consts[957])))
	bC8 = *(*int32)(unsafe.Add(a, uint32(axT)+uint32(_consts[958])))
	bC9 = m.Env.PyDict_SetItem(m, bC6, bC7, bC8)
	a = m.M
	if bC9 < axU {
		t = axU
		goto c
	}
	axV = m.G1
	axW = 0
	bDa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bDb = *(*int32)(unsafe.Add(a, uint32(axV)+uint32(_consts[959])))
	bDc = *(*int32)(unsafe.Add(a, uint32(axV)+uint32(_consts[960])))
	bDd = m.Env.PyDict_SetItem(m, bDa, bDb, bDc)
	a = m.M
	if bDd < axW {
		t = axW
		goto c
	}
	axX = m.G1
	axY = 0
	bDe = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bDf = *(*int32)(unsafe.Add(a, uint32(axX)+uint32(_consts[961])))
	bDg = *(*int32)(unsafe.Add(a, uint32(axX)+uint32(_consts[962])))
	bDh = m.Env.PyDict_SetItem(m, bDe, bDf, bDg)
	a = m.M
	if bDh < axY {
		t = axY
		goto c
	}
	axZ = m.G1
	ax0 = 0
	bDi = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bDj = *(*int32)(unsafe.Add(a, uint32(axZ)+uint32(_consts[963])))
	bDk = *(*int32)(unsafe.Add(a, uint32(axZ)+uint32(_consts[964])))
	bDl = m.Env.PyDict_SetItem(m, bDi, bDj, bDk)
	a = m.M
	if bDl < ax0 {
		t = ax0
		goto c
	}
	ax1 = m.G1
	ax2 = 0
	bDm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bDn = *(*int32)(unsafe.Add(a, uint32(ax1)+uint32(_consts[965])))
	bDo = *(*int32)(unsafe.Add(a, uint32(ax1)+uint32(_consts[966])))
	bDp = m.Env.PyDict_SetItem(m, bDm, bDn, bDo)
	a = m.M
	if bDp < ax2 {
		t = ax2
		goto c
	}
	ax3 = m.G1
	ax4 = 0
	bDq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bDr = *(*int32)(unsafe.Add(a, uint32(ax3)+uint32(_consts[967])))
	bDs = *(*int32)(unsafe.Add(a, uint32(ax3)+uint32(_consts[968])))
	bDt = m.Env.PyDict_SetItem(m, bDq, bDr, bDs)
	a = m.M
	if bDt < ax4 {
		t = ax4
		goto c
	}
	ax5 = m.G1
	ax6 = 0
	bDu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bDv = *(*int32)(unsafe.Add(a, uint32(ax5)+uint32(_consts[969])))
	bDw = *(*int32)(unsafe.Add(a, uint32(ax5)+uint32(_consts[970])))
	bDx = m.Env.PyDict_SetItem(m, bDu, bDv, bDw)
	a = m.M
	if bDx < ax6 {
		t = ax6
		goto c
	}
	ax7 = m.G1
	ax8 = 0
	bDy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bDz = *(*int32)(unsafe.Add(a, uint32(ax7)+uint32(_consts[971])))
	bDA = *(*int32)(unsafe.Add(a, uint32(ax7)+uint32(_consts[972])))
	bDB = m.Env.PyDict_SetItem(m, bDy, bDz, bDA)
	a = m.M
	if bDB < ax8 {
		t = ax8
		goto c
	}
	ax9 = m.G1
	aya = 0
	bDC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bDD = *(*int32)(unsafe.Add(a, uint32(ax9)+uint32(_consts[973])))
	bDE = *(*int32)(unsafe.Add(a, uint32(ax9)+uint32(_consts[974])))
	bDF = m.Env.PyDict_SetItem(m, bDC, bDD, bDE)
	a = m.M
	if bDF < aya {
		t = aya
		goto c
	}
	ayb = m.G1
	ayc = 0
	bDG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bDH = *(*int32)(unsafe.Add(a, uint32(ayb)+uint32(_consts[975])))
	bDI = *(*int32)(unsafe.Add(a, uint32(ayb)+uint32(_consts[976])))
	bDJ = m.Env.PyDict_SetItem(m, bDG, bDH, bDI)
	a = m.M
	if bDJ < ayc {
		t = ayc
		goto c
	}
	ayd = m.G1
	aye = 0
	bDK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bDL = *(*int32)(unsafe.Add(a, uint32(ayd)+uint32(_consts[977])))
	bDM = *(*int32)(unsafe.Add(a, uint32(ayd)+uint32(_consts[978])))
	bDN = m.Env.PyDict_SetItem(m, bDK, bDL, bDM)
	a = m.M
	if bDN < aye {
		t = aye
		goto c
	}
	ayf = m.G1
	ayg = 0
	bDO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bDP = *(*int32)(unsafe.Add(a, uint32(ayf)+uint32(_consts[979])))
	bDQ = *(*int32)(unsafe.Add(a, uint32(ayf)+uint32(_consts[980])))
	bDR = m.Env.PyDict_SetItem(m, bDO, bDP, bDQ)
	a = m.M
	if bDR < ayg {
		t = ayg
		goto c
	}
	ayh = m.G1
	ayi = 0
	bDS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bDT = *(*int32)(unsafe.Add(a, uint32(ayh)+uint32(_consts[981])))
	bDU = *(*int32)(unsafe.Add(a, uint32(ayh)+uint32(_consts[982])))
	bDV = m.Env.PyDict_SetItem(m, bDS, bDT, bDU)
	a = m.M
	if bDV < ayi {
		t = ayi
		goto c
	}
	ayj = 0
	ayk = m.G1
	bDW = *(*int32)(unsafe.Add(a, uint32(ayk)+uint32(_consts[1])))
	bDX = *(*int32)(unsafe.Add(a, uint32(ayk)+uint32(_consts[983])))
	bDY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bDZ = m.Env.PyDict_SetItem(m, bDW, bDX, bDY)
	a = m.M
	if bDZ < ayj {
		t = ayj
		goto c
	}
	Kv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ayl = *(*int32)(unsafe.Add(a, uint32(Kv)))
	if 1073741823 < ayl {
		goto j
	}
	aym = ayl + -1
	*(*int32)(unsafe.Add(a, uint32(Kv))) = aym
	if aym != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Kv)
	a = m.M
	goto j
mf:
	bEd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bEd != 0 {
		goto j
	}
	bEe = m.G1
	bEf = m.G3
	bEg = *(*int32)(unsafe.Add(a, uint32(bEf)))
	m.Env.PyErr_SetString(m, bEg, bEe+57945)
	a = m.M
	goto j
mh:
	aAN = 0
	goto mi
}
