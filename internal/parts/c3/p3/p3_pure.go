//go:build !arm64 && !amd64

package p3

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p2"
	"unsafe"
)

func Fn3388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ri, aqB, b, BJ, mZ, BK, aqC, BL, BM, dj, aqD, aqE, BN, BO, BP, BQ int32
	var BR, BS, c, BT, BU, BV, aqF, BW, rj, aqG, BX, aqH, aqI, eR, dk, BY int32
	var aqJ, iU, rk, BZ, B0, B1, m0, aqK, aqL, B2, aqM, aqN, B3, aqO, B4, rl int32
	var aqP, B5, aqQ, aqR, bD, aqS, B6, rm, aqT, B7, aqU, aqV, bZ, ak, aqW, B8 int32
	var rn, aqX, B9, aqY, aqZ, cH, an, aq0, Ca, ro, aq1, Cb, aq2, aq3, dl, aq int32
	var aq4, Cc, rp, aq5, Cd, aq6, aq7, m1, av, Ce, aq8, rq, Cf, aq9, ara, Cg int32
	var iV, Ch, Ci, arb, arc, ard, Cj, Ck, are, arf, arg, rr, iW, arh, ari, arj int32
	var ark, D, arl, rs, Cl, arm, m2, Cm, rt, Cn, Co, Cp, bE, eS, Cq, Cr int32
	var arn, aro, arp, Cs, Ct, arq, arr, ars, Cu, Cv, art, aru, arv, Cw, Cx, arw int32
	var arx, ary, ru, iX, arz, arA, arB, arC, m3, arD, rv, Cy, arE, Cz, ac, j int32
	var iY, B, rw, arF, arG, CA, ay, m4, dm, dn, by, f, r, d, CB, p int32
	var i, s, q, n, o, k, l, t, u, g, h, eT, rx, m5, CC, CD int32
	var CE, CF, arH, arI, arJ, arK, e, CG, do, CH, CI, CJ, CK, arL, ry, arM int32
	var iZ, CL, CM, arN, arO, arP, CN, rz, CO, CP, i0, CQ, rA, CR, CS, CT int32
	var arQ, CU, arR, rB, arS, i1, CV, CW, arT, arU, arV, CX, rC, arW, rD, arX int32
	var i2, CY, CZ, arY, arZ, ar0, C0, rE, C1, cI, C2, rF, C3, C4, C5, ar1 int32
	var C6, C7, ar2, ar3, ar4, C8, ar5, C9, Da, ar6, rG, ar7, i3, Db, Dc, ar8 int32
	var ar9, asa, Dd, eU, De, Df, Dg, Dh, Di, asb, Dj, Dk, asc, asd, ase, Dl int32
	var asf, Dm, Dn, asg, rH, ash, i4, Do, Dp, asi, asj, ask, Dq, eV, Dr, Ds int32
	var rI, Dt, Du, m6, Dv, asl, asm, Dw, asn, aso, b0, asp, asq, asr, ass, Dx int32
	var rJ, Dy, ast, asu, gH, Dz, rK, DA, DB, rL, asv, asw, gI, DC, rM, DD int32
	var DE, asx, asy, DF, DG, asz, DH, rN, asA, DI, asB, asC, cJ, asD, DJ, asE int32
	var DK, asF, asG, rO, rP, DL, DM, asH, m7, asI, asJ, m8, rQ, rR, DN, DO int32
	var DP, DQ, asK, asL, rS, DR, DS, asM, asN, asO, DT, DU, dp, rT, DV, DW int32
	var m9, DX, asP, DY, asQ, asR, DZ, asS, rU, asT, ax, asU, D0, asV, asW, D1 int32
	var D2, rV, D3, asX, a0, asY, asZ, D4, as0, i5, as1, as2, D5, na, rW, D6 int32
	var D7, dq, nb, rX, D8, D9, Ea, Eb, eW, as3, az, Ec, as4, as5, rY, rZ int32
	var as6, as7, as8, b1, r0, Ed, Ee, as9, ata, atb, atc, Ef, Eg, atd, ate, r1 int32
	var Eh, Ei, r2, Ej, Ek, El, atf, atg, r3, Em, r4, En, Eo, Ep, Eq, i6 int32
	var Er, Es, Et, ath, ati, atj, Eu, r5, r6, Ev, Ew, atk, Ex, r7, atl, Ey int32
	var atm, atn, nc, ato, atp, atq, atr, r8, Ez, EA, EB, ats, att, gJ, EC, ED int32
	var EE, atu, atv, atw, EF, r9, nd, sa, EG, EH, atx, aty, sb, EI, sc, EJ int32
	var EK, EL, ne, EM, atz, atA, EN, atB, EO, atC, atD, aG, sd, atE, atF, EP int32
	var EQ, se, ER, atG, a1, ES, atH, sf, nf, sg, ET, EU, EV, EW, ng, EX int32
	var atI, EY, atJ, EZ, atK, sh, atL, aH, atM, nh, atN, atO, E0, i7, si, atP int32
	var E1, atQ, atR, atS, atT, atU, atV, atW, atX, atY, atZ, at0, ni, sj, at1, at2 int32
	var E2, E3, sk, E4, E5, sl, at3, sm, E6, at4, at5, at6, sn, E7, so, E8 int32
	var at7, at8, sp, E9, nj, nk, sq, Fa, Fb, Fc, Fd, nl, Fe, at9, Ff, Fg int32
	var aua, sr, aub, nm, auc, Fh, Fi, aud, ss, Fj, aue, auf, Fk, st, Fl, Fm int32
	var nn, Fn, aug, Fo, auh, Fp, aui, gK, auj, b2, auk, aul, aum, aun, auo, Fq int32
	var su, sv, Fr, aup, Fs, sw, Ft, Fu, auq, aur, gL, Fv, sx, Fw, Fx, Fy int32
	var aus, aut, gM, i8, Fz, sy, FA, FB, auu, no, auv, auw, aux, FC, dr, FD int32
	var auy, auz, auA, FE, FF, sz, FG, FH, b3, FI, auB, FJ, sA, auC, FK, auD int32
	var auE, bF, FL, i9, FM, auF, auG, FN, FO, sB, FP, FQ, FR, auH, ja, FS int32
	var FT, FU, gN, auI, auJ, ds, auK, auL, sC, sD, FV, FW, FX, FY, np, FZ int32
	var gO, F0, auM, auN, eX, F1, auO, F2, F3, F4, F5, F6, F7, jb, sE, F8 int32
	var F9, Ga, auP, auQ, jc, Gb, Gc, auR, auS, sF, Gd, Ge, sG, Gf, Gg, Gh int32
	var auT, auU, sH, sI, Gi, sJ, Gj, Gk, Gl, auV, jd, nq, auW, auX, auY, sK int32
	var nr, Gm, auZ, Gn, Go, au0, ns, au1, nt, au2, Gp, Gq, au3, sL, Gr, au4 int32
	var au5, sM, Gs, Gt, au6, sN, Gu, au7, au8, sO, Gv, Gw, au9, ava, Gx, dt int32
	var Gy, Gz, avb, avc, gP, GA, sP, GB, GC, avd, ave, GD, avf, avg, gQ, GE int32
	var sQ, GF, GG, avh, GH, sR, avi, GI, avj, avk, eY, GJ, avl, avm, avn, avo int32
	var sS, GK, GL, avp, sT, GM, avq, avr, gR, GN, GO, GP, avs, avt, je, GQ int32
	var GR, avu, avv, avw, GS, GT, sU, GU, GV, sV, avx, GW, avy, gS, GX, sW int32
	var GY, GZ, avz, avA, G2, nu, G3, G4, nv, G6, avB, G7, avC, sX, avD, avE int32
	var nw, avF, nx, avG, G8, G9, avH, Ha, sY, avI, Hb, avJ, avK, eZ, avL, avM int32
	var avN, avO, sZ, Hc, Hd, avP, s0, He, avQ, avR, gT, Hf, Hg, Hh, avS, avT int32
	var jf, Hi, Hj, avU, avV, avW, Hk, Hl, s1, Hm, Hn, ny, avX, Ho, avY, avZ int32
	var gU, Hp, s2, Hq, Hr, Hs, av0, av1, s3, Ht, Hu, av2, av3, Hv, Hw, du int32
	var Hx, Hy, Hz, av4, av5, gV, HA, s4, HB, HC, HD, av6, av7, s5, HE, HF int32
	var av8, av9, HG, HH, dv, HI, HJ, nz, awa, awb, HK, awc, awd, s6, HL, HM int32
	var awe, s7, HN, awf, awg, s8, HO, HP, awh, awi, HQ, dw, HR, HS, nA, HT int32
	var awj, HU, awk, s9, awl, awm, nB, awn, nC, awo, HV, HW, awp, HX, ta, awq int32
	var HY, awr, aws, e0, awt, awu, awv, aww, tb, HZ, H0, awx, tc, H1, awy, awz int32
	var gW, H2, H3, H4, awA, awB, jg, H5, H6, awC, awD, awE, H7, H8, td, H9 int32
	var Ia, jh, awF, awG, gX, gY, gZ, ji, Ib, te, Ic, Id, awH, g0, awI, awJ int32
	var awK, Ie, awL, nD, If, Ig, Ih, awM, awN, tf, Ii, tg, Ij, Ik, Il, awO int32
	var th, Im, awP, awQ, nE, In, Io, nF, Ip, Iq, awR, Ir, awS, awT, nG, Is int32
	var It, nH, Iu, Iv, awU, ti, awV, awW, nI, Iw, Ix, awX, tj, Iy, awY, awZ int32
	var tk, Iz, IA, aw0, tl, IB, aw1, aw2, IC, tm, ID, IE, aw3, tn, IF, aw4 int32
	var aw5, to, IG, IH, aw6, aw7, tp, dx, II, IJ, aw8, aw9, tq, jj, IK, b4 int32
	var tr, IL, IM, axa, axb, axc, axd, IN, ts, IO, axe, axf, g1, IP, tt, IQ int32
	var IR, IS, tu, axg, axh, IT, nJ, IU, axi, IV, axj, tv, axk, axl, a4, axm int32
	var IW, axn, axo, IX, IY, axp, aY, nK, IZ, axq, I0, axr, I1, axs, axt, I2 int32
	var b5, axu, axv, axw, axx, axy, I3, tw, I4, axz, axA, g2, I5, I6, I7, I8 int32
	var e1, axB, axC, I9, axD, axE, dy, axF, Ja, axG, Jb, axH, axI, tx, jk, Jc int32
	var Jd, ty, axJ, axK, tz, jl, Je, Jf, tA, tB, tC, Jg, Jh, nL, jm, nM int32
	var axL, axM, bz, tD, Ji, Jj, axN, Jk, axO, Jl, nN, axP, axQ, Jm, axR, tE int32
	var Jn, Jo, tF, axS, axT, Jp, axU, axV, nO, Jq, Jr, dz, axW, axX, g3, tG int32
	var Js, Jt, Ju, Jv, axY, tH, Jw, axZ, ax0, tI, Jx, Jy, ax1, ax2, ax3, Jz int32
	var JA, cK, tJ, JB, JC, ax4, ax5, g4, JD, JE, JF, JG, tK, ax6, ax7, g5 int32
	var JH, JI, JJ, JK, ax8, g6, ax9, aya, ayb, JL, ayc, nP, JM, JN, JO, JP int32
	var ayd, aye, tL, g7, tM, JQ, JR, JS, JT, JU, JV, JW, JX, JY, nQ, JZ int32
	var J0, ayf, J1, ayg, ayh, nR, J2, J3, jn, nS, J4, J5, ayi, tN, ayj, ayk int32
	var nT, J6, J7, ayl, tO, J8, aym, ayn, nU, J9, Ka, ayo, tP, Kb, ayp, ayq int32
	var Kc, tQ, Kd, Ke, ayr, tR, Kf, ays, ayt, nV, Kg, Kh, ayu, ayv, nW, dA int32
	var Ki, Kj, Kk, ayw, ayx, ayy, Kl, tS, dB, tT, Km, Kn, Ko, ayz, ayA, g8 int32
	var Kp, Kq, Kr, Ks, ayB, ayC, ayD, g9, Kt, Ku, Kv, Kw, Kx, ayE, ayF, ha int32
	var Ky, Kz, KA, KB, ayG, ayH, ayI, ayJ, dC, KC, ayK, ayL, ayM, KD, KE, KF int32
	var KG, KH, cL, KI, ayN, KJ, tU, ayO, KK, ayP, ayQ, bG, KL, KM, ayR, ayS int32
	var KN, KO, tV, KP, KQ, KR, ayT, jo, KS, KT, KU, jp, ayU, ayV, dD, ayW int32
	var ayX, tW, tX, KV, KW, KX, KY, nX, KZ, hb, K0, ayY, ayZ, e2, K1, ay0 int32
	var K2, K3, K4, K5, K6, K7, K8, K9, La, jq, tY, Lb, Lc, Ld, ay1, ay2 int32
	var Le, nY, Lf, Lg, nZ, Lh, Li, ay3, Lj, ay4, ay5, n0, Lk, Ll, Lm, ay6 int32
	var ay7, tZ, Ln, Lo, ay8, ay9, t0, Lp, Lq, t1, Lr, Ls, Lt, t2, Lu, aza int32
	var Lv, t3, Lw, Lx, azb, azc, azd, Ly, aze, azf, azg, azh, dE, t4, Lz, azi int32
	var azj, LA, azk, azl, LB, LC, LD, LE, LF, bH, LG, t5, LH, LI, LJ, LK int32
	var azm, LL, t6, azn, LM, azo, azp, cM, LN, LO, azq, azr, n1, LP, LQ, t7 int32
	var LR, LS, LT, LU, LV, jr, hc, azs, azt, dF, azu, azv, t8, js, LW, LX int32
	var t9, ua, LY, LZ, dG, n2, n3, azw, azx, azy, e3, L0, jt, azz, L8, L9 int32
	var Ma, Mb, Mc, Md, Me, Mf, Mg, Mh, dH, ub, Mi, Mj, Mk, dI, b6, b7 int32
	var azA, azB, azC, azD, uc, azE, azF, bI, ud, Ml, Mm, Mn, azG, Mo, ue, azH int32
	var Mp, azI, azJ, cN, Mq, Mr, azK, Ms, azL, azM, Mt, n4, azN, Mu, Mv, Mw int32
	var Mx, azO, azP, ju, hd, azQ, azR, uf, jv, My, Mz, ug, uh, ui, MA, MB int32
	var n5, he, n6, azS, azT, e4, MC, azU, jw, MD, ME, uj, MF, MG, uk, MH int32
	var MI, MJ, MK, ML, MM, MN, MO, cO, cP, cQ, cR, MP, MQ, MR, MS, MT int32
	var jx, MU, MV, MW, MX, hf, ul, um, dJ, MY, jy, jz, jA, jB, hg, MZ int32
	var M0, M1, M2, M3, M4, M5, M6, M7, M8, M9, Na, Nb, Nc, dK, azV, un int32
	var Nd, azW, azX, Ne, Nf, Ng, uo, Nh, Ni, up, Nj, Nk, n7, Nl, Nm, azY int32
	var Nn, azZ, az0, n8, No, Np, n9, Nq, Nr, az1, uq, az2, az3, oa, Ns, Nt int32
	var az4, ur, Nu, az5, az6, ob, Nv, Nw, az7, us, Nx, az8, az9, Ny, ut, Nz int32
	var NA, aAa, aAb, oc, dL, NB, NC, uu, aAc, aAd, uv, dM, uw, ND, NE, NF int32
	var aAe, NG, od, NH, aAf, NI, aAg, aAh, NJ, aAi, e5, aAj, aAk, aAl, aAm, NK int32
	var aAn, oe, NL, NM, NN, NO, aAo, aAp, NP, ux, e6, hh, aAq, NQ, uy, NR int32
	var NS, NT, aAr, NU, aAs, aAt, hi, aAu, NV, uz, NW, NX, aAv, aAw, hj, aAx int32
	var NY, uA, NZ, N0, N1, uB, N2, N3, N4, aAy, N5, uC, aAz, N6, aAA, aAB int32
	var e7, N7, N8, aAC, e8, aAD, aAE, dN, aAF, N9, aAG, Oa, aAH, aAI, bA, Ob int32
	var Oc, aAJ, aAK, dO, Od, aAL, Oe, aAM, Of, aAN, aAO, cS, uD, Og, Oh, aAP int32
	var aAQ, uE, uF, Oi, Oj, Ok, Ol, jC, Om, On, uG, aAR, hk, Oo, Op, aAS int32
	var aAT, jD, Oq, Or, aAU, aAV, uH, uI, Os, Ot, Ou, Ov, uJ, jE, Ow, Ox int32
	var aAW, Oy, Oz, OA, OB, uK, aAX, OC, uL, aAY, OD, aAZ, aA0, OE, uM, OF int32
	var OG, aA1, OH, uN, aA2, OI, aA3, aA4, bJ, OJ, aA5, aA6, aA7, aA8, OK, OL int32
	var uO, OM, ON, OO, aA9, cT, aBa, OP, uP, aBb, aBc, OQ, e9, aBd, uQ, OR int32
	var aBe, aBf, of, OS, OT, OU, OV, OW, jF, fa, fb, fc, OX, OY, OZ, O0 int32
	var O1, O2, O3, O4, O5, O6, O7, O8, O9, Pa, jG, uR, Pb, Pc, Pd, Pe int32
	var jH, jI, jJ, jK, jL, uS, Pf, Pg, Ph, Pi, Pj, Pk, Pl, Pm, og, a5 int32
	var bB, bC, jM, aBg, aBh, Pn, hl, aBi, Po, aBj, aBk, fd, Pp, Pq, Pr, aBl int32
	var uT, fe, uU, aBm, aBn, Ps, hm, Pt, Pu, Pv, Pw, Px, Py, Pz, PA, PB int32
	var uV, PC, PD, uW, PE, PF, aBo, aBp, oh, dP, PG, PH, bK, aZ, bL, ad int32
	var bM, uX, aBq, PI, uY, PJ, PK, PL, PM, PN, aBr, aBs, aBt, aBu, aBv, ff int32
	var jN, aBw, aBx, dQ, aBy, aBz, hn, aBA, aBB, cU, PO, PP, PQ, uZ, PR, aBC int32
	var b8, PS, PT, aBD, PU, PV, oi, u0, PW, fg, PX, PY, aBE, aBF, aBG, aBH int32
	var PZ, b9, aBI, P0, P1, P2, P3, aBJ, aBK, P4, jO, P5, aBL, jP, jQ, jR int32
	var aBM, aBN, ca, P6, P7, P8, fh, aBO, aBP, aBQ, aBR, P9, aBS, ho, fi, Qa int32
	var Qb, Qc, aBT, aBU, Qd, oj, Qe, Qf, aBV, u1, Qg, aBW, aBX, ok, Qh, Qi int32
	var ol, aBY, Qj, aBZ, aB0, Qk, ae, Ql, Qm, aB1, aB2, hp, Qn, Qo, Qp, aB3 int32
	var aB4, hq, om, Qq, Qr, Qs, Qt, Qu, aB5, aB6, hr, Qv, Qw, Qx, Qy, aB7 int32
	var aB8, hs, on, Qz, QA, QB, QC, QD, oo, aB9, aCa, QE, aCb, aCc, u2, dR int32
	var aCd, u3, QF, aCe, aCf, QG, op, QH, QI, QJ, QK, QL, aCg, QM, u4, aCh int32
	var QN, aCi, aCj, cV, aCk, QO, aCl, QP, aCm, aCn, fj, QQ, QR, aCo, aCp, oq int32
	var QS, QT, QU, QV, QW, u5, aCq, aCr, ht, jS, QX, QY, QZ, Q0, aCs, u6 int32
	var Q1, aCt, aCu, jT, Q2, Q3, aCv, aCw, or, dS, Q4, Q5, aCx, u7, Q6, aCy int32
	var aCz, os, Q7, Q8, aCA, aCB, aCC, hu, Q9, Ra, Rb, Rc, u8, aCD, aCE, hv int32
	var cb, Rd, Re, Rf, aCF, aCG, aCH, aCI, Rg, Rh, Ri, Rj, Rk, aCJ, aCK, hw int32
	var Rl, Rm, Rn, aCL, aCM, hx, hy, Ro, Rp, jU, Rq, Rr, Rs, Rt, Ru, aCN int32
	var u9, Rv, dT, aCO, va, Rw, aCP, aCQ, Rx, ot, Ry, Rz, RA, RB, RC, ou int32
	var RD, RE, aCR, RF, aCS, ov, RG, RH, ow, RI, RJ, aCT, ox, aCU, oy, RK int32
	var RL, aCV, vb, RM, aCW, aCX, oz, RN, RO, aCY, vc, RP, aCZ, aC0, RQ, vd int32
	var RR, RS, aC1, ve, RT, aC2, aC3, oA, RU, RV, aC4, aC5, vf, dU, RW, RX int32
	var aC6, aC7, aC8, RY, RZ, dV, vg, R0, R1, aC9, vh, R2, aDa, aDb, fk, R3 int32
	var R4, aDc, aDd, hz, hA, R5, R6, oB, R7, R8, R9, Sa, Sb, vi, aDe, aDf int32
	var hB, cc, Sc, Sd, aDg, aDh, aDi, aDj, Se, Sf, Sg, Sh, Si, Sj, aDk, aDl int32
	var hC, Sk, Sl, Sm, Sn, aDm, vj, dW, So, aDn, vk, Sp, aDo, aDp, Sq, oC int32
	var Sr, Ss, St, Su, oD, Sv, Sw, aDq, Sx, aDr, oE, Sy, Sz, oF, SA, SB int32
	var aDs, vl, aDt, oG, SC, SD, aDu, aDv, oH, SE, SF, aDw, vm, SG, aDx, aDy int32
	var fl, SH, SI, aDz, aDA, hD, hE, SJ, SK, SL, oI, SM, SN, SO, SP, cW int32
	var cX, cY, cZ, ao, ap, al, aDB, aDC, SQ, SR, vn, aDD, aDE, SS, aDF, vo int32
	var ST, aDG, aDH, jV, SU, SV, aDI, aDJ, aDK, SW, SX, hF, vp, SY, SZ, oJ int32
	var S0, S1, fm, S2, S3, S4, S5, S6, S7, S8, jW, S9, Ta, Tb, Tc, Td int32
	var Te, Tf, Tg, Th, oK, vq, Ti, fn, fo, fp, fq, fr, fs, ft, jX, hG int32
	var hH, hI, hJ, hK, Tj, vr, vs, vt, vu, vv, vw, vx, oL, Tk, Tl, Tm int32
	var Tn, To, Tp, Tq, Tr, Ts, Tt, Tu, Tv, hL, hM, hN, hO, Tw, hP, hQ int32
	var hR, hS, hT, hU, fu, fv, fw, fx, fy, fz, fA, jY, Tx, Ty, Tz, TA int32
	var TB, TC, TD, TE, TF, TG, TH, TI, TJ, TK, TL, TM, aDL, oM, fB, TN int32
	var TO, jZ, vy, TP, aDM, TQ, vz, TR, TS, TT, TU, TV, TW, TX, TY, TZ int32
	var T1, T2, T3, T4, T5, vA, vB, vC, vD, vE, vF, T6, T7, T8, T9, Ua int32
	var Ub, Uc, Ud, Ue, Uf, dX, dY, fC, vG, vH, vI, vJ, vK, vL, vM, vN int32
	var vO, Ug, Uh, hV, Ui, Uj, Uk, Ul, Um, Un, Uo, Up, Uq, Ur, fD, Us int32
	var Ut, Uu, Uv, Uw, Ux, Uy, Uz, UA, UB, UC, UD, hW, UE, UF, UG, aDN int32
	var aDO, hX, UH, vP, UI, UJ, aDP, vQ, UK, aDQ, aDR, vR, UL, UM, oN, UN int32
	var aDS, UO, UP, aDT, vS, aDU, oO, aDV, UQ, UR, oP, US, aDW, UT, UU, aDX int32
	var oQ, aDY, oR, aDZ, UV, UW, aD0, aD1, UX, UY, UZ, aD2, aD3, vT, U0, cd int32
	var vU, U1, U2, aD4, aD5, aD6, aD7, U3, U4, U5, U6, U7, U8, U9, Va, Vb int32
	var Vc, Vd, Ve, Vf, Vg, Vh, vV, fE, j0, Vi, aD8, vW, j1, vX, aD9, aEa int32
	var aEb, oS, vY, Vj, Vk, fF, Vl, Vm, aEc, vZ, Vn, aEd, aEe, j2, Vo, Vp int32
	var aEf, Vq, v0, aEg, Vr, aEh, aEi, fG, oT, aEj, aEk, aEl, aEm, v1, Vs, Vt int32
	var aEn, v2, Vu, aEo, aEp, oU, Vv, Vw, Vx, aEq, aEr, v3, dZ, Vy, Vz, aEs int32
	var aEt, aEu, VA, VB, d0, v4, VC, VD, VE, VF, VG, VH, VI, j3, v5, v6 int32
	var d1, VJ, VK, d2, v7, fH, v8, v9, wa, wb, d3, wc, wd, we, fI, oV int32
	var VL, aEv, aEw, aEx, VM, ce, wf, VN, VO, VP, aEy, VQ, wg, aEz, VR, aEA int32
	var aEB, c0, VS, hY, VT, aEC, VU, aED, aEE, VV, oW, aEF, VW, VX, VY, VZ int32
	var aEG, aEH, j4, j5, aEI, aEJ, wh, j6, V0, V1, wi, wj, wk, V2, V3, oX int32
	var hZ, oY, aEK, aEL, fJ, V4, V5, aEM, j7, V6, V7, wl, V8, V9, Wa, Wb int32
	var oZ, Wc, Wd, wm, We, Wf, Wg, Wh, Wi, Wj, Wk, j8, wn, Wl, Wm, Wn int32
	var Wo, Wp, Wq, aEN, aEO, aEP, Wr, Ws, wo, Wt, Wu, aEQ, aER, o0, Wv, Ww int32
	var aES, aET, o1, Wx, Wy, Wz, j9, WA, WB, WC, WD, WE, WF, WG, o2, WH int32
	var WI, WJ, WK, WL, WM, h0, h1, o3, fK, aEU, aEV, WN, wp, WO, WP, WQ int32
	var WR, WS, WT, WU, WV, ka, WW, aEW, WX, wq, aEX, WY, aEY, aEZ, bN, WZ int32
	var h2, W0, aE0, aE1, W1, W2, wr, W3, W4, W5, aE2, kb, W6, W7, W8, W9 int32
	var aE3, aE4, d4, aE5, aE6, ws, wt, Xa, Xb, Xc, Xd, Xe, o4, h3, Xf, aE7 int32
	var fL, Xg, aE8, Xh, Xi, Xj, Xk, Xl, Xm, Xn, Xo, Xp, wu, wv, Xq, Xr int32
	var o5, Xs, Xt, Xu, Xv, Xw, Xx, h4, h5, Xy, Xz, XA, XB, XC, XD, XE int32
	var XF, XG, XH, XI, kc, XJ, XK, XL, XM, XN, XO, XP, XQ, XR, kd, XS int32
	var XT, XU, h6, XV, XW, XX, XY, h7, XZ, aE9, aFa, X0, aFb, X1, aFc, X2 int32
	var h8, ww, X3, X4, X5, aFd, o6, aFe, aFf, aFg, X6, d5, aFh, aFi, aFj, ke int32
	var X7, aFk, aFl, X8, aFm, aFn, X9, Ya, Yb, Yc, Yd, kf, Ye, Yf, wx, Yg int32
	var Yh, Yi, aFo, Yj, wy, aFp, Yk, aFq, aFr, c1, Yl, Ym, aFs, Yn, aFt, aFu int32
	var Yo, o7, aFv, Yp, Yq, Yr, Ys, aFw, aFx, kg, o8, aFy, aFz, wz, kh, Yt int32
	var Yu, wA, wB, wC, Yv, Yw, h9, o9, pa, aFA, fM, Yx, aFB, ki, Yy, Yz int32
	var wD, YA, YB, YC, YD, pb, pc, YE, YF, aFC, ia, YG, wE, YH, YI, fN int32
	var YJ, YK, wF, aFD, aFE, YL, wG, YM, aFF, YN, wH, YO, YP, pd, aFG, aFH int32
	var YQ, aFI, aFJ, aFK, aFL, wI, aFM, aFN, kj, wJ, YR, YS, YT, aFO, YU, wK int32
	var aFP, YV, aFQ, aFR, c2, YW, YX, aFS, YY, aFT, aFU, YZ, pe, aFV, Y0, Y1 int32
	var Y2, Y3, aFW, aFX, kk, pf, aFY, aFZ, wL, kl, Y4, Y5, wM, wN, wO, Y6 int32
	var Y7, ib, pg, ph, aF0, aF1, fO, Y8, aF2, km, Y9, Za, wP, Zb, Zc, Zd int32
	var Ze, pi, pj, Zf, Zg, Zh, wQ, Zi, Zj, d6, aF3, wR, Zk, aF4, aF5, Zl int32
	var wS, Zm, aF6, Zn, Zo, pk, Zp, Zq, wT, Zr, Zs, Zt, aF7, aF8, wU, Zu int32
	var Zv, pl, Zw, kn, Zx, Zy, Zz, ZA, ZB, ZC, wV, ZD, ZE, pm, ZF, ZG int32
	var ZH, ZI, ZJ, ZK, wW, ZL, pn, ZM, ZN, ZO, ZP, ZQ, ZR, wX, wY, wZ int32
	var fP, po, ZS, ko, ZT, ZU, ZV, ZW, ZX, ZY, ZZ, Z0, pp, Z1, Z2, Z3 int32
	var Z4, Z5, Z6, Z7, w0, Z8, Z9, aaa, aab, w1, fQ, w2, w3, w4, w5, w6 int32
	var w7, aac, aad, aae, aaf, aag, aah, aai, aaj, aak, aal, aam, w8, w9, xa, xb int32
	var xc, xd, xe, xf, xg, xh, pq, aan, aao, aap, aaq, aar, pr, aas, aat, aau int32
	var aav, aaw, aax, aay, aaz, aaA, aaB, aaC, aaD, aaE, d7, ic, id, ps, aaF, aaG int32
	var aaH, pt, aaI, aaJ, aF9, pu, aGa, pv, aaK, aaL, aGb, xi, aaM, aGc, aGd, pw int32
	var aaN, aaO, aGe, xj, aaP, aGf, aGg, px, aaQ, aaR, aGh, aGi, xk, d8, aaS, aaT int32
	var aGj, aGk, aGl, aaU, d9, xl, aaV, aaW, aGm, xm, aaX, aGn, aGo, fR, aaY, aaZ int32
	var aGp, aGq, ie, py, aa0, xn, aa1, aa2, aa3, aGr, aGs, aa4, cf, aa5, aa6, aGt int32
	var aa7, xo, aGu, aa8, aGv, aGw, fS, aa9, xp, aba, abb, aGx, aGy, kp, kq, aGz int32
	var aGA, xq, kr, abc, abd, xr, xs, xt, abe, abf, pz, ig, pA, aGB, abg, aGC int32
	var fT, abh, aGD, ks, abi, abj, xu, abk, abl, abm, abn, xv, kt, abo, abp, aGE int32
	var xw, abq, aGF, aGG, abr, xx, abs, abt, bO, aGH, abu, xy, aGI, abv, aGJ, aGK int32
	var fU, abw, aGL, aGM, aGN, aGO, xz, abx, aby, abz, aGP, aGQ, ih, abA, xA, abB int32
	var abC, pB, abD, aGR, abE, abF, aGS, xB, aGT, pC, aGU, abG, abH, abI, aGV, aGW int32
	var xC, abJ, abK, aGX, aGY, aGZ, abL, abM, ea, xD, abN, abO, xE, xF, xG, pD int32
	var pE, pF, pG, pH, pI, ku, xH, xI, pJ, pK, pL, xJ, abP, abQ, abR, abS int32
	var abT, abU, kv, abV, abW, abX, abY, abZ, pM, ab0, ab1, ab2, ab3, ab4, ab5, ab6 int32
	var ab7, ab8, ab9, aca, acb, acc, xK, ii, acd, aG0, aG1, aG2, bP, ace, acf, acg int32
	var ach, aci, acj, aG3, aG4, ack, acl, aG5, a6, acm, aG6, acn, aco, pN, acp, aG7 int32
	var acq, aG8, aG9, cg, aHa, aHb, aHc, aHd, acr, xL, xM, aHe, acs, aHf, ij, act int32
	var acu, xN, acv, acw, aHg, aHh, acx, pO, acy, acz, aHi, xO, acA, aHj, aHk, kw int32
	var acB, acC, aHl, aHm, aHn, acD, acE, xP, acF, acG, xQ, aHo, acH, aHp, aHq, ik int32
	var acI, acJ, xR, acK, acL, aHr, acM, aHs, aHt, pP, acN, acO, acP, aHu, aHv, il int32
	var acQ, acR, xS, acS, acT, aHw, acU, aHx, aHy, pQ, acV, acW, xT, aHz, aHA, acX int32
	var aHB, acY, aHC, aHD, pR, acZ, ac0, aHE, xU, ac1, aHF, aHG, kx, ac2, ac3, aHH int32
	var aHI, aHJ, ac4, ac5, xV, ac6, ac7, aHK, ac8, aHL, aHM, im, ac9, ada, adb, xW int32
	var adc, add, ade, aHN, aHO, in, adf, adg, xX, adh, adi, pS, adj, aHP, adk, adl int32
	var aHQ, pT, aHR, pU, aHS, adm, adn, aHT, xY, ado, aHU, aHV, xZ, adp, adq, aHW int32
	var x0, adr, aHX, aHY, ads, x1, adt, adu, aHZ, x2, adv, aH0, aH1, x3, adw, adx int32
	var aH2, aH3, ady, eb, adz, adA, aH4, x4, adB, aH5, aH6, ky, adC, adD, aH7, aH8 int32
	var aH9, adE, adF, x5, adG, adH, aIa, adI, aIb, aIc, io, adJ, adK, adL, x6, adM int32
	var adN, adO, aId, aIe, ip, x7, adP, adQ, x8, adR, adS, pV, adT, aIf, adU, adV int32
	var aIg, pW, aIh, pX, aIi, adW, adX, aIj, aIk, pY, adY, adZ, aIl, x9, ad0, aIm int32
	var aIn, kz, ad1, ad2, aIo, aIp, aIq, ad3, ad4, ya, ad5, ad6, ad7, aIr, aIs, ec int32
	var aIt, ad8, aIu, ad9, aIv, aIw, c3, aea, aeb, aec, aIx, aIy, yb, kA, aed, aee int32
	var yc, yd, aef, aeg, pZ, p0, fV, aIz, aIA, aeh, bv, aIB, aei, aej, aIC, aek int32
	var ye, aID, aIE, ael, yf, aem, aen, yg, aIF, aIG, aeo, aIH, aII, p1, aep, aeq int32
	var c4, aIJ, aIK, iq, p2, aer, yh, aes, aet, aIL, aeu, aIM, aIN, p3, ed, aev int32
	var aew, aIO, yi, aex, aIP, aIQ, kB, aey, aez, aIR, aIS, aIT, aeA, aeB, p4, yj int32
	var aeC, aeD, yk, yl, ym, yn, kC, aeE, aeF, aeG, aeH, aeI, kD, yo, yp, yq int32
	var aI, aeJ, aeK, aeL, ir, is, it, iu, aeM, aeN, aeO, aeP, yr, ys, yt, yu int32
	var aA, aB, aC, aD, aE, aeQ, aeR, aeS, aeT, fW, aIU, aIV, aeU, iv, aIW, aeV int32
	var yv, aeW, aeX, aIX, ch, aIY, aIZ, iw, yw, aeY, yx, aeZ, ae0, aI0, aI1, ix int32
	var yy, ae1, yz, ae2, ae3, ae4, ae5, ae6, aI2, ae7, yA, aI3, ae8, aI4, aI5, iy int32
	var p5, ae9, afa, afb, aI6, aI7, aI8, ee, aI9, afc, aJa, afd, aJb, aJc, yB, p6 int32
	var afe, aff, aJd, aJe, ef, aJf, afg, aJg, afh, aJh, aJi, c5, afi, afj, aJj, aJk int32
	var yC, yD, afk, afl, afm, afn, afo, kE, afp, yE, aJl, iz, afq, afr, aJm, aJn int32
	var kF, kG, afs, aft, yF, aJo, aJp, yG, kH, afu, afv, yH, yI, yJ, afw, afx int32
	var kI, p7, p8, aJq, fX, afy, afz, yK, afA, afB, aJr, afC, yL, aJs, afD, aJt int32
	var aJu, afE, yM, afF, afG, aJv, afH, yN, aJw, afI, aJx, aJy, c6, afJ, aJz, afK int32
	var aJA, aJB, aJC, aJD, afL, ci, aJE, afM, afN, aJF, afO, aJG, afP, p9, aJH, aJI int32
	var afQ, aJJ, fY, aJK, yO, afR, aJL, aJM, kJ, afS, afT, yP, afU, kK, yQ, yR int32
	var yS, yT, yU, kL, kM, kN, kO, kP, yV, yW, yX, yY, yZ, y0, y1, y2 int32
	var y3, y4, y5, y6, y7, y8, qa, c7, fZ, f0, qb, aJN, aJO, afV, afW, aJP int32
	var afX, y9, afY, afZ, za, af0, aJQ, af1, af2, af3, c8, af4, af5, af6, af7, af8 int32
	var aJR, aJS, aJT, aJU, aJV, af9, aJW, aJX, aga, kQ, aJY, aJZ, iA, aJ0, aJ1, c9 int32
	var zb, agb, agc, zc, agd, aJ2, cj, age, zd, agf, aJ3, agg, agh, ze, qc, agi int32
	var f1, agj, agk, aJ4, aJ5, aJ6, aJ7, ck, zf, agl, agm, agn, ago, aJ8, aJ9, agp int32
	var agq, kR, agr, aKa, kS, zg, ags, aKb, aKc, cl, zh, agt, agu, zi, agv, aKd int32
	var aKe, aKf, aKg, agw, zj, agx, agy, agz, aKh, qd, agA, agB, kT, zk, agC, aKi int32
	var agD, zl, agE, agF, agG, agH, agI, agJ, zm, zn, zo, zp, zq, zr, zs, zt int32
	var zu, agK, agL, agM, agN, agO, agP, agQ, agR, agS, agT, agU, agV, agW, agX, agY int32
	var agZ, ag0, ag1, ag2, ag3, ag4, zv, ag5, ag6, ag7, ag8, ag9, aha, ahb, ahc, ahd int32
	var ahe, kU, ahf, ahg, ahh, ahi, ahj, ahk, ahl, ahm, ahn, aho, ahp, ahq, ahr, ahs int32
	var aht, ahu, ahv, ahw, ahx, ahy, ahz, ahA, qe, ahB, ahC, f2, ahD, ahE, ahF, ahG int32
	var ahH, ahI, ahJ, ahK, ahL, ahM, zw, eg, ahN, ahO, ahP, ahQ, ahR, aKj, aKk, aKl int32
	var aKm, aKn, zx, aKo, aKp, kV, aKq, aKr, aKs, aKt, aKu, ahS, ahT, ahU, ahV, f3 int32
	var aKv, aKw, aKx, aKy, ahW, ahX, aKz, ahY, qf, ahZ, ah0, eh, ah1, aKA, aKB, ah2 int32
	var zy, aKC, ah3, ah4, aKD, aKE, aKF, aKG, aKH, aKI, aKJ, aKK, ei, ah5, aKL, aKM int32
	var ah6, zz, aKN, ah7, ah8, aKO, aKP, aKQ, aKR, aKS, aKT, aKU, aKV, ah9, aia, aKW int32
	var aib, aic, aKX, aF, aid, aKY, aie, aif, aig, aKZ, aK0, aK1, qg, zA, aih, aii int32
	var aij, aik, ail, aK2, aK3, zB, aim, aK4, kW, ain, aio, zC, zD, zE, aK5, aK6 int32
	var aip, aiq, aK7, aK8, ej, cm, air, ais, ait, aK9, zF, aLa, kX, aiu, aiv, aLb int32
	var aLc, aLd, zG, zH, aLe, aiw, aLf, aLg, iB, aix, aiy, kY, aiz, aiA, aiB, aLh int32
	var aLi, iC, aiC, aiD, aiE, kZ, aiF, aiG, aLj, aiH, aLk, aLl, aLm, ek, aiI, aLn int32
	var aLo, aLp, aiJ, aiK, k0, aiL, aiM, da, aiN, aLq, aiO, zI, aLr, aiP, aLs, aLt int32
	var bQ, aiQ, aiR, aLu, aLv, aiS, aiT, zJ, aiU, aiV, aiW, aLw, k1, aiX, aiY, aiZ int32
	var k2, aLx, aLy, el, aLz, aLA, zK, zL, ai0, ai1, ai2, ai3, qh, ai4, iD, ai5 int32
	var aLB, aLC, f4, ai6, aLD, ai7, ai8, ai9, aja, ajb, ajc, ajd, aje, qi, k3, zM int32
	var ajf, ajg, f5, em, f6, aLE, zN, ajh, aLF, aLG, qj, aji, ajj, qk, ajk, ajl int32
	var aLH, zO, aLI, aLJ, ql, zP, zQ, zR, zS, ajm, ajn, ajo, ajp, ajq, ajr, qm int32
	var zT, zU, zV, zW, zX, zY, zZ, z0, z1, z2, z3, z4, z5, ajs, ajt, aLK int32
	var z6, aju, aLL, aLM, z7, ajv, ajw, aLN, z8, ajx, aLO, aLP, ajy, z9, ajz, ajA int32
	var aLQ, aLR, Aa, en, ajB, ajC, Ab, aLS, aLT, Ac, aLU, iE, Ad, ajD, ajE, Ae int32
	var ajF, k4, ajG, ajH, iF, eo, aLV, aLW, iG, aLX, ajI, k5, ajJ, ajK, aLY, aLZ int32
	var qn, aL0, aL1, aL2, ajL, aL3, aL4, ajM, qo, ajN, ajO, ajP, iH, af, ag, ah int32
	var ai, bR, Af, ajQ, ajR, ajS, aL5, qp, aL6, aL7, aL8, ajT, ajU, ajV, ajW, ajX int32
	var ajY, qq, aL9, aMa, iI, a7, a8, k6, aMb, aMc, aMd, ep, qr, ajZ, aj0, Ag int32
	var Ah, aMe, aMf, aMg, aj1, aj2, aMh, aMi, aMj, Ai, Aj, Ak, Al, aj3, db, qs int32
	var aj4, aj5, Am, aj6, aj7, aj8, aj9, aMk, aka, An, aMl, akb, aMm, aMn, dc, akc int32
	var akd, aMo, aMp, qt, ake, akf, Ao, akg, akh, k7, k8, aki, akj, akk, Ap, qu int32
	var aMq, aMr, eq, aMs, aMt, Aq, k9, akl, akm, Ar, As, akn, ako, er, qv, qw int32
	var aMu, aMv, aMw, f7, akp, la, aMx, akq, akr, aks, akt, aku, At, qx, akv, akw int32
	var lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, Au, akx, qy, aky, Av int32
	var akz, akA, akB, aMy, aMz, Aw, akC, akD, qz, aMA, aMB, akE, f8, f9, akF, akG int32
	var akH, akI, aMC, Ax, akJ, aMD, aME, qA, akK, akL, aMF, aMG, qB, es, akM, akN int32
	var akO, aMH, aMI, aMJ, akP, Ay, et, Az, akQ, akR, aMK, aML, AA, akS, akT, AB int32
	var akU, akV, aMM, aMN, aMO, aMP, lm, akW, akX, aMQ, aMR, aMS, akY, cn, AC, akZ int32
	var ak0, ak1, aMT, ak2, AD, aMU, ak3, aMV, aMW, dd, ak4, AE, AF, ak5, aMX, ak6 int32
	var aMY, aMZ, ak7, qC, aM0, ak8, ak9, ala, alb, aM1, aM2, ln, lo, aM3, aM4, AG int32
	var lp, alc, ald, AH, AI, AJ, ale, alf, qD, iJ, qE, aM5, aM6, ga, alg, aM7 int32
	var lq, alh, ali, AK, alj, alk, all, qF, alm, aln, qG, qH, qI, qJ, alo, lr int32
	var ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH int32
	var lI, alp, alq, alr, als, alt, alu, alv, alw, alx, aly, alz, alA, alB, alC, alD int32
	var alE, alF, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, alG int32
	var AL, lW, alH, aM8, aM9, iK, AM, alI, alJ, alK, aNa, aNb, aNc, aNd, aNe, aNf int32
	var aNg, aNh, alL, alM, aNi, iL, qK, alN, alO, alP, alQ, alR, alS, alT, qL, lX int32
	var alU, alV, a9, ba, bb, bc, bd, co, alW, alX, alY, aNj, AN, eu, AO, alZ int32
	var al0, al1, al2, al3, al4, bw, bx, al5, al6, iM, qM, al7, AP, al8, al9, ama int32
	var aNk, AQ, aNl, lY, amb, amc, aNm, aNn, aNo, amd, AR, ame, amf, amg, AS, amh int32
	var ami, amj, aNp, AT, aNq, lZ, amk, aml, aNr, aNs, aNt, amm, de, aNu, amn, aNv int32
	var amo, aNw, aNx, df, amp, AU, amq, amr, aNy, aNz, AV, AW, ams, amt, amu, amv int32
	var iN, l3, amw, amx, aNA, amy, aNB, amz, amA, amB, amC, amD, bS, amE, amF, amG int32
	var amH, amI, amJ, aNC, aND, amK, amL, amM, aNE, AX, AY, amN, amO, qN, aNF, aNG int32
	var amP, AZ, qO, amQ, amR, amS, amT, aNH, aNI, aNJ, aNK, l4, amU, amV, iO, l5 int32
	var aNL, A0, amW, aNM, aNN, qP, amX, amY, amZ, aNO, A1, aNP, l6, am0, am1, aNQ int32
	var aNR, aNS, am2, A2, a2, a3, gb, am3, aNT, aNU, aNV, qQ, am4, am5, am6, am7 int32
	var am8, gc, am9, aNW, aNX, aNY, qR, A3, ana, anb, anc, and, aNZ, iP, aN0, aN1 int32
	var aN2, qS, ane, anf, ang, anh, aN3, ani, A4, aN4, anj, aN5, aN6, ank, anl, aN7 int32
	var anm, A5, aN8, ann, aN9, aOa, ano, anp, aOb, anq, A6, aOc, anr, aOd, aOe, ans int32
	var ant, aOf, anu, A7, aOg, anv, aOh, aOi, anw, anx, aOj, anz, anA, A8, aOk, anB int32
	var aOl, aOm, anC, anD, A9, anE, aOn, anF, anG, ev, ew, ex, anH, anI, l7, anJ int32
	var Ba, anK, anL, anM, aOo, anN, aOp, Bb, aOq, l8, anO, Bc, anP, aOr, aOs, aOt int32
	var anQ, Bd, aOu, Be, aOv, l9, anR, anS, aOw, aOx, aOy, anT, Bf, qT, anU, anV int32
	var ma, mb, Bg, anW, anX, anY, anZ, an0, an1, an2, an3, qU, an4, an5, an6, an7 int32
	var an8, an9, aoa, aob, aoc, aod, aoe, aof, aog, aoh, aoi, aoj, aok, qV, aol, aom int32
	var aon, iQ, ey, aoo, aOz, aOA, aop, Bh, aOB, aoq, aor, aOC, aOD, aOE, aOF, aOG int32
	var aOH, aOI, aOJ, aos, aot, aOK, ez, eA, Bi, aou, aov, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, eB, aow, aOL, aOM, iR, Bj int32
	var aox, aoy, aoz, aON, aOO, aOP, aOQ, aOR, aOS, aOT, aOU, aoA, aoB, aOV, iS, eC int32
	var mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr int32
	var ms, mt, mu, mv, mw, mx, my, mz, mA, Bk, Bl, aoC, aoD, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, aOW, aOX, aoE int32
	var dg, Bm, Bn, Bo, aoF, aoG, aoH, aoI, aoJ, aoK, qW, gd, ge, gf, gg, gh int32
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, ar, as, at, au, aoL, eD, eE int32
	var eF, eG, eH, eI, aoM, aoN, aoO, aoP, aoQ, aoR, aoS, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, aoT, aoU, aoV, aoW, aoX, aoY, aoZ, ao0, ao1, cp, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, ao2, mB, mC, ao3, ao4, ao5, ao6 int32
	var ao7, ao8, ao9, apa, apb, apc, Bp, Bq, Br, Bs, Bt, Bu, qX, qY, qZ, q0 int32
	var q1, q2, q3, q4, q5, q6, dh, di, cC, cD, cE, cF, cG, bT, bU, bV int32
	var bW, bX, bY, q7, q8, q9, ra, rb, rc, rd, Bv, Bw, Bx, By, Bz, BA int32
	var BB, BC, apd, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE int32
	var gF, gG, ape, mD, iT, apf, apg, aph, api, apj, apk, apl, apm, apn, bu, re int32
	var aw, BD, BE, BF, apo, app, apq, apr, am, BG, BH, BI, aj, E, F, G int32
	var C, H, I, J, K, L, v, w, x, y, z, A, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, rf, aps, apt, apu, apv int32
	var apw, apx, apy, apz, apA, apB, apC, apD, apE, apF, apG, mE, mF, mG, apH, rg int32
	var mH, mI, mJ, apI, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV int32
	var mW, mX, mY, apJ, apK, apL, apM, apN, apO, apP, apQ, apR, apS, apT, apU, apV int32
	var apW, apX, apY, apZ, ap0, ap1, ap2, ap3, ap4, ap5, ap6, ap7, ap8, ap9, aqa, aqb int32
	var aqc, aqd, aqe, aqf, aqg, aqh, aqi, aqj, aqk, aql, aqm, aqn, aqo, aqp, aqq int32
	var rh, aOY, aOZ, aO0, aO1, aO2, aO3, aqr, aqs, aO4, aO5, aqt, aqu, aO6, aO7, aqv int64
	var aqw, aO8, aO9, aPa, aqx, aqy, aPb, aPc, aqz, aqA int64
	var aPd, aPe, aPf, aPg, aPh, aPi, aPj float64
	_, _, _, _ = aqD, aBv, aJV, aKn
	ri = 0
	aqB = m.G0
	b = aqB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ri
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ri
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ri
	BJ = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[0])))
	BK = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[1])))
	if BK < 1 {
		goto cj
	}
	aqC = *(*int32)(unsafe.Add(a, uint32(mZ)+16))
	if aqC != 36 {
		goto cj
	}
	BL = m.G1
	BM = BK + -1
	*(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[1]))) = BM
	dj = *(*int32)(unsafe.Add(a, uint32(BL+889956+BM<<2)+3388))
	*(*int32)(unsafe.Add(a, uint32(dj)+32)) = 0
	rh = 0
	*(*int64)(unsafe.Add(a, uint32(dj)+24)) = rh
	*(*int64)(unsafe.Add(a, uint32(dj)+16)) = rh
	*(*int64)(unsafe.Add(a, uint32(dj)+8)) = rh
	*(*int64)(unsafe.Add(a, uint32(dj))) = rh
	aqD = m.Env.PyObject_Init(m, dj, mZ)
	a = m.M
	m.Env.PyObject_GC_Track(m, dj)
	a = m.M
	c = dj
k6:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	BT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < BT {
		goto k7
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = BT + 1
k7:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	BU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < BU {
		goto k8
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = BU + 1
k8:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	BV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < BV {
		goto k9
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = BV + 1
k9:
	aqF = m.G1
	BW = *(*int32)(unsafe.Add(a, uint32(aqF)+uint32(_consts[2])))
	rj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aqG = *(*int32)(unsafe.Add(a, uint32(rj)+4))
	BX = *(*int32)(unsafe.Add(a, uint32(aqG)+72))
	if BX == 0 {
		goto la
	}
	aqH = m.T0[BX].(func(*base.Module, int32, int32) int32)(m, rj, BW)
	a = m.M
	eR = aqH
lb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eR
	dk = 0
	if eR != 0 {
		goto lc
	}
	BD = dk
	BE = c
	BF = 1153
ck:
	apo = BD
	app = BE
	apq = BF
	apr = 0
ld:
	am = 0
	E = am
	F = apo
	G = am
	C = b
	H = app
	I = am
	J = am
	K = apq
	L = apr
	v = am
	w = am
	x = am
	y = am
	z = am
	A = am
	N = am
	O = am
	P = am
	Q = am
	R = am
	S = am
	T = am
	U = am
	V = am
	W = am
	X = am
	Y = am
	Z = am
	aa = am
	ab = am
a:
	rf = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if rf == 0 {
		goto aC
	}
	aps = *(*int32)(unsafe.Add(a, uint32(rf)))
	if 1073741823 < aps {
		goto aC
	}
	apt = aps + -1
	*(*int32)(unsafe.Add(a, uint32(rf))) = apt
	if apt != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, rf)
	a = m.M
aC:
	if A == 0 {
		goto aD
	}
	apu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < apu {
		goto aD
	}
	apv = apu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = apv
	if apv != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aD:
	if z == 0 {
		goto aE
	}
	apw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < apw {
		goto aE
	}
	apx = apw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = apx
	if apx != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aE:
	if y == 0 {
		goto aF
	}
	apy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < apy {
		goto aF
	}
	apz = apy + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = apz
	if apz != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aF:
	if x == 0 {
		goto aG
	}
	apA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < apA {
		goto aG
	}
	apB = apA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = apB
	if apB != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aG:
	if w == 0 {
		goto aH
	}
	apC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < apC {
		goto aH
	}
	apD = apC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = apD
	if apD != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aH:
	if v == 0 {
		goto aI
	}
	apE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < apE {
		goto aI
	}
	apF = apE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = apF
	if apF != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aI:
	apG = m.G1
	Fn3161(m, apG+49341, K, apG+811)
	a = m.M
	mE = E
	mF = F
	mG = G
	apH = C
	rg = H
	mH = I
	mI = J
	mJ = L
	apI = 0
	mK = N
	mL = O
	mM = P
	mN = Q
	mO = R
	mP = S
	mQ = T
	mR = U
	mS = V
	mT = W
	mU = X
	mV = Y
	mW = Z
	mX = aa
	mY = ab
le:
	if mE == 0 {
		goto aJ
	}
	apJ = *(*int32)(unsafe.Add(a, uint32(mE)))
	if 1073741823 < apJ {
		goto aJ
	}
	apK = apJ + -1
	*(*int32)(unsafe.Add(a, uint32(mE))) = apK
	if apK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, mE)
	a = m.M
aJ:
	if mG == 0 {
		goto aK
	}
	apL = *(*int32)(unsafe.Add(a, uint32(mG)))
	if 1073741823 < apL {
		goto aK
	}
	apM = apL + -1
	*(*int32)(unsafe.Add(a, uint32(mG))) = apM
	if apM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, mG)
	a = m.M
aK:
	if mY == 0 {
		goto aL
	}
	apN = *(*int32)(unsafe.Add(a, uint32(mY)))
	if 1073741823 < apN {
		goto aL
	}
	apO = apN + -1
	*(*int32)(unsafe.Add(a, uint32(mY))) = apO
	if apO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, mY)
	a = m.M
aL:
	if mI == 0 {
		goto aM
	}
	apP = *(*int32)(unsafe.Add(a, uint32(mI)))
	if 1073741823 < apP {
		goto aM
	}
	apQ = apP + -1
	*(*int32)(unsafe.Add(a, uint32(mI))) = apQ
	if apQ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, mI)
	a = m.M
aM:
	if mX == 0 {
		goto aN
	}
	apR = *(*int32)(unsafe.Add(a, uint32(mX)))
	if 1073741823 < apR {
		goto aN
	}
	apS = apR + -1
	*(*int32)(unsafe.Add(a, uint32(mX))) = apS
	if apS != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, mX)
	a = m.M
aN:
	if mW == 0 {
		goto aO
	}
	apT = *(*int32)(unsafe.Add(a, uint32(mW)))
	if 1073741823 < apT {
		goto aO
	}
	apU = apT + -1
	*(*int32)(unsafe.Add(a, uint32(mW))) = apU
	if apU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, mW)
	a = m.M
aO:
	if mH == 0 {
		goto aP
	}
	apV = *(*int32)(unsafe.Add(a, uint32(mH)))
	if 1073741823 < apV {
		goto aP
	}
	apW = apV + -1
	*(*int32)(unsafe.Add(a, uint32(mH))) = apW
	if apW != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, mH)
	a = m.M
aP:
	if mV == 0 {
		goto aQ
	}
	apX = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 1073741823 < apX {
		goto aQ
	}
	apY = apX + -1
	*(*int32)(unsafe.Add(a, uint32(mV))) = apY
	if apY != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, mV)
	a = m.M
aQ:
	if mU == 0 {
		goto aR
	}
	apZ = *(*int32)(unsafe.Add(a, uint32(mU)))
	if 1073741823 < apZ {
		goto aR
	}
	ap0 = apZ + -1
	*(*int32)(unsafe.Add(a, uint32(mU))) = ap0
	if ap0 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, mU)
	a = m.M
aR:
	if mT == 0 {
		goto aS
	}
	ap1 = *(*int32)(unsafe.Add(a, uint32(mT)))
	if 1073741823 < ap1 {
		goto aS
	}
	ap2 = ap1 + -1
	*(*int32)(unsafe.Add(a, uint32(mT))) = ap2
	if ap2 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, mT)
	a = m.M
aS:
	if mS == 0 {
		goto aT
	}
	ap3 = *(*int32)(unsafe.Add(a, uint32(mS)))
	if 1073741823 < ap3 {
		goto aT
	}
	ap4 = ap3 + -1
	*(*int32)(unsafe.Add(a, uint32(mS))) = ap4
	if ap4 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, mS)
	a = m.M
aT:
	if mF == 0 {
		goto aU
	}
	ap5 = *(*int32)(unsafe.Add(a, uint32(mF)))
	if 1073741823 < ap5 {
		goto aU
	}
	ap6 = ap5 + -1
	*(*int32)(unsafe.Add(a, uint32(mF))) = ap6
	if ap6 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, mF)
	a = m.M
aU:
	if mR == 0 {
		goto aV
	}
	ap7 = *(*int32)(unsafe.Add(a, uint32(mR)))
	if 1073741823 < ap7 {
		goto aV
	}
	ap8 = ap7 + -1
	*(*int32)(unsafe.Add(a, uint32(mR))) = ap8
	if ap8 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, mR)
	a = m.M
aV:
	if mJ == 0 {
		goto aW
	}
	ap9 = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 1073741823 < ap9 {
		goto aW
	}
	aqa = ap9 + -1
	*(*int32)(unsafe.Add(a, uint32(mJ))) = aqa
	if aqa != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, mJ)
	a = m.M
aW:
	if mQ == 0 {
		goto aX
	}
	aqb = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if 1073741823 < aqb {
		goto aX
	}
	aqc = aqb + -1
	*(*int32)(unsafe.Add(a, uint32(mQ))) = aqc
	if aqc != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, mQ)
	a = m.M
aX:
	if mP == 0 {
		goto aY
	}
	aqd = *(*int32)(unsafe.Add(a, uint32(mP)))
	if 1073741823 < aqd {
		goto aY
	}
	aqe = aqd + -1
	*(*int32)(unsafe.Add(a, uint32(mP))) = aqe
	if aqe != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, mP)
	a = m.M
aY:
	if mO == 0 {
		goto aZ
	}
	aqf = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < aqf {
		goto aZ
	}
	aqg = aqf + -1
	*(*int32)(unsafe.Add(a, uint32(mO))) = aqg
	if aqg != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, mO)
	a = m.M
aZ:
	if mN == 0 {
		goto a0
	}
	aqh = *(*int32)(unsafe.Add(a, uint32(mN)))
	if 1073741823 < aqh {
		goto a0
	}
	aqi = aqh + -1
	*(*int32)(unsafe.Add(a, uint32(mN))) = aqi
	if aqi != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, mN)
	a = m.M
a0:
	if mM == 0 {
		goto a1
	}
	aqj = *(*int32)(unsafe.Add(a, uint32(mM)))
	if 1073741823 < aqj {
		goto a1
	}
	aqk = aqj + -1
	*(*int32)(unsafe.Add(a, uint32(mM))) = aqk
	if aqk != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, mM)
	a = m.M
a1:
	if mL == 0 {
		goto a2
	}
	aql = *(*int32)(unsafe.Add(a, uint32(mL)))
	if 1073741823 < aql {
		goto a2
	}
	aqm = aql + -1
	*(*int32)(unsafe.Add(a, uint32(mL))) = aqm
	if aqm != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, mL)
	a = m.M
a2:
	if mK == 0 {
		goto a3
	}
	aqn = *(*int32)(unsafe.Add(a, uint32(mK)))
	if 1073741823 < aqn {
		goto a3
	}
	aqo = aqn + -1
	*(*int32)(unsafe.Add(a, uint32(mK))) = aqo
	if aqo != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, mK)
	a = m.M
a3:
	aqp = *(*int32)(unsafe.Add(a, uint32(rg)))
	if 1073741823 < aqp {
		goto cl
	}
	aqq = aqp + -1
	*(*int32)(unsafe.Add(a, uint32(rg))) = aqq
	if aqq != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, rg)
	a = m.M
cl:
	m.G0 = apH + 96
	return apI
a4:
	aj = 0
	E = aj
	F = BG
	G = aj
	C = b
	H = BH
	I = aj
	J = aj
	K = BI
	L = aj
	v = aj
	w = aj
	x = aj
	y = aj
	z = aj
	A = aj
	N = aj
	O = aj
	P = aj
	Q = aj
	R = aj
	S = aj
	T = aj
	U = aj
	V = aj
	W = aj
	X = aj
	Y = aj
	Z = aj
	aa = aj
	ab = aj
	goto a
cj:
	aqE = *(*int32)(unsafe.Add(a, uint32(mZ)+152))
	BN = m.T0[aqE].(func(*base.Module, int32, int32) int32)(m, mZ, 0)
	a = m.M
	if BN != 0 {
		c = BN
		goto k6
	}
	BO = 1151
	BP = 0
	BQ = m.G5
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)))
	if 1073741823 < BR {
		BG = BP
		BH = BQ
		BI = BO
		goto a4
	}
	BS = m.G5
	*(*int32)(unsafe.Add(a, uint32(BS))) = BR + 1
	BD = BP
	BE = BS
	BF = BO
	goto ck
la:
	aqI = m.Env.PyObject_GetAttr(m, rj, BW)
	a = m.M
	eR = aqI
	goto lb
lc:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eR
	BY = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < BY {
		iU = eR
		goto lf
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = BY + 1
	aqJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	iU = aqJ
lf:
	rk = 1154
	BZ = m.Env.PyObject_Size(m, iU)
	a = m.M
	if BZ == -1 {
		BG = dk
		BH = c
		BI = rk
		goto a4
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < B0 {
		goto cm
	}
	B1 = B0 + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = B1
	if B1 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
cm:
	m0 = m.Env.PyLong_FromSsize_t(m, BZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = m0
	if m0 == 0 {
		BG = dk
		BH = c
		BI = rk
		goto a4
	}
	aqK = *(*int32)(unsafe.Add(a, uint32(m0)+4))
	aqL = m.G25
	if aqK == aqL {
		B3 = m0
		goto cn
	}
	B2 = 0
	aqM = Fn3358(m, b+84)
	a = m.M
	if B2 <= aqM {
		goto lg
	}
	apo = 0
	app = c
	apq = rk
	apr = B2
	goto ld
cn:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B3
	aqO = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(aqO)+uint32(_consts[3])))
	rl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aqP = *(*int32)(unsafe.Add(a, uint32(rl)+4))
	B5 = *(*int32)(unsafe.Add(a, uint32(aqP)+72))
	if B5 == 0 {
		goto lh
	}
	aqQ = m.T0[B5].(func(*base.Module, int32, int32) int32)(m, rl, B4)
	a = m.M
	bD = aqQ
li:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bD
	if bD != 0 {
		goto lj
	}
	BD = dk
	BE = c
	BF = 1158
	goto ck
lg:
	aqN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	B3 = aqN
	goto cn
lh:
	aqR = m.Env.PyObject_GetAttr(m, rl, B4)
	a = m.M
	bD = aqR
	goto li
lj:
	aqS = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(aqS)+uint32(_consts[4])))
	rm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aqT = *(*int32)(unsafe.Add(a, uint32(rm)+4))
	B7 = *(*int32)(unsafe.Add(a, uint32(aqT)+72))
	if B7 == 0 {
		goto lk
	}
	aqU = m.T0[B7].(func(*base.Module, int32, int32) int32)(m, rm, B6)
	a = m.M
	bZ = aqU
ll:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bZ
	if bZ != 0 {
		goto lm
	}
	ak = 0
	E = bD
	F = dk
	G = ak
	C = b
	H = c
	I = ak
	J = ak
	K = 1159
	L = ak
	v = ak
	w = ak
	x = ak
	y = ak
	z = ak
	A = ak
	N = ak
	O = ak
	P = ak
	Q = ak
	R = ak
	S = ak
	T = ak
	U = ak
	V = ak
	W = ak
	X = ak
	Y = ak
	Z = ak
	aa = ak
	ab = ak
	goto a
lk:
	aqV = m.Env.PyObject_GetAttr(m, rm, B6)
	a = m.M
	bZ = aqV
	goto ll
lm:
	aqW = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(aqW)+uint32(_consts[5])))
	rn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aqX = *(*int32)(unsafe.Add(a, uint32(rn)+4))
	B9 = *(*int32)(unsafe.Add(a, uint32(aqX)+72))
	if B9 == 0 {
		goto ln
	}
	aqY = m.T0[B9].(func(*base.Module, int32, int32) int32)(m, rn, B8)
	a = m.M
	cH = aqY
lo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cH
	if cH != 0 {
		goto lp
	}
	an = 0
	E = bD
	F = dk
	G = bZ
	C = b
	H = c
	I = an
	J = an
	K = 1160
	L = an
	v = an
	w = an
	x = an
	y = an
	z = an
	A = an
	N = an
	O = an
	P = an
	Q = an
	R = an
	S = an
	T = an
	U = an
	V = an
	W = an
	X = an
	Y = an
	Z = an
	aa = an
	ab = an
	goto a
ln:
	aqZ = m.Env.PyObject_GetAttr(m, rn, B8)
	a = m.M
	cH = aqZ
	goto lo
lp:
	aq0 = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(aq0)+uint32(_consts[6])))
	ro = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aq1 = *(*int32)(unsafe.Add(a, uint32(ro)+4))
	Cb = *(*int32)(unsafe.Add(a, uint32(aq1)+72))
	if Cb == 0 {
		goto lq
	}
	aq2 = m.T0[Cb].(func(*base.Module, int32, int32) int32)(m, ro, Ca)
	a = m.M
	dl = aq2
lr:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dl
	if dl != 0 {
		goto ls
	}
	aq = 0
	E = bD
	F = dk
	G = bZ
	C = b
	H = c
	I = aq
	J = aq
	K = 1161
	L = aq
	v = aq
	w = aq
	x = aq
	y = aq
	z = aq
	A = aq
	N = aq
	O = aq
	P = aq
	Q = aq
	R = aq
	S = aq
	T = aq
	U = aq
	V = aq
	W = aq
	X = aq
	Y = aq
	Z = aq
	aa = aq
	ab = cH
	goto a
lq:
	aq3 = m.Env.PyObject_GetAttr(m, ro, Ca)
	a = m.M
	dl = aq3
	goto lr
ls:
	aq4 = m.G1
	Cc = *(*int32)(unsafe.Add(a, uint32(aq4)+uint32(_consts[7])))
	rp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aq5 = *(*int32)(unsafe.Add(a, uint32(rp)+4))
	Cd = *(*int32)(unsafe.Add(a, uint32(aq5)+72))
	if Cd == 0 {
		goto lt
	}
	aq6 = m.T0[Cd].(func(*base.Module, int32, int32) int32)(m, rp, Cc)
	a = m.M
	m1 = aq6
lu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = m1
	if m1 != 0 {
		goto lv
	}
	av = 0
	E = bD
	F = dk
	G = bZ
	C = b
	H = c
	I = av
	J = dl
	K = 1162
	L = av
	v = av
	w = av
	x = av
	y = av
	z = av
	A = av
	N = av
	O = av
	P = av
	Q = av
	R = av
	S = av
	T = av
	U = av
	V = av
	W = av
	X = av
	Y = av
	Z = av
	aa = av
	ab = cH
	goto a
lt:
	aq7 = m.Env.PyObject_GetAttr(m, rp, Cc)
	a = m.M
	m1 = aq7
	goto lu
lv:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = m1
	Ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ce
	aq8 = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(aq8)+uint32(_consts[8])))
	Cf = *(*int32)(unsafe.Add(a, uint32(rq)))
	if 1073741823 < Cf {
		Cg = rq
		goto lw
	}
	*(*int32)(unsafe.Add(a, uint32(rq))) = Cf + 1
	aq9 = m.G1
	ara = *(*int32)(unsafe.Add(a, uint32(aq9)+uint32(_consts[8])))
	Cg = ara
lw:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Cg
	iV = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iV
	if iV == 0 {
		re = Ce
		goto an
	}
	Ch = 0
	Ci = m.G1
	arb = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[9])))
	arc = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[10])))
	ard = m.Env.PyDict_SetItem(m, iV, arb, arc)
	a = m.M
	if ard < Ch {
		re = Ch
		goto an
	}
	Cj = 0
	Ck = m.G1
	are = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[11])))
	arf = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[12])))
	arg = m.Env.PyDict_SetItem(m, iV, are, arf)
	a = m.M
	if arg < Cj {
		re = Cj
		goto an
	}
	rr = 0
	iW = m.G1
	arh = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[13])))
	ari = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[14])))
	arj = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[15])))
	ark = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[16])))
	D = Fn3147(m, iW+723728, rr, arh, c, ari, arj, ark)
	a = m.M
	if D == rr {
		re = rr
		goto an
	}
	arl = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(arl)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = rs
	Cl = *(*int32)(unsafe.Add(a, uint32(rs)))
	if 1073741823 < Cl {
		m2 = iV
		goto lx
	}
	*(*int32)(unsafe.Add(a, uint32(rs))) = Cl + 1
	arm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	m2 = arm
lx:
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = m2
	Cm = *(*int32)(unsafe.Add(a, uint32(m2)))
	if 1073741823 < Cm {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(m2))) = Cm + 1
	rt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Cn = *(*int32)(unsafe.Add(a, uint32(rt)))
	if 1073741823 < Cn {
		goto a5
	}
	Co = Cn + -1
	*(*int32)(unsafe.Add(a, uint32(rt))) = Co
	if Co != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, rt)
	a = m.M
a5:
	Cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Cp
	bE = m.Env.PyDict_New(m)
	a = m.M
	if bE != 0 {
		goto ly
	}
	eS = 0
	apf = Cp
	apg = 1178
	aph = eS
	api = eS
	apj = eS
	apk = eS
	apl = eS
	apm = eS
	apn = eS
lz:
	bu = 0
	E = bD
	F = apf
	G = bZ
	C = b
	H = c
	I = bu
	J = dl
	K = apg
	L = aph
	v = api
	w = apj
	x = apk
	y = apl
	z = apm
	A = apn
	N = bu
	O = bu
	P = bu
	Q = bu
	R = bu
	S = bu
	T = bu
	U = bu
	V = bu
	W = bu
	X = bu
	Y = bu
	Z = bu
	aa = D
	ab = cH
	goto a
an:
	aw = 0
	E = bD
	F = re
	G = bZ
	C = b
	H = c
	I = aw
	J = dl
	K = 1167
	L = aw
	v = aw
	w = aw
	x = aw
	y = aw
	z = aw
	A = aw
	N = aw
	O = aw
	P = aw
	Q = aw
	R = aw
	S = aw
	T = aw
	U = aw
	V = aw
	W = aw
	X = aw
	Y = aw
	Z = aw
	aa = aw
	ab = cH
	goto a
ly:
	Cq = 0
	Cr = m.G1
	arn = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[18])))
	aro = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[19])))
	arp = m.Env.PyDict_SetItem(m, bE, arn, aro)
	a = m.M
	if arp < Cq {
		mD = Cq
		goto P
	}
	Cs = 0
	Ct = m.G1
	arq = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[20])))
	arr = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[10])))
	ars = m.Env.PyDict_SetItem(m, bE, arq, arr)
	a = m.M
	if ars < Cs {
		mD = Cs
		goto P
	}
	Cu = 0
	Cv = m.G1
	art = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[21])))
	aru = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[22])))
	arv = m.Env.PyDict_SetItem(m, bE, art, aru)
	a = m.M
	if arv < Cu {
		mD = Cu
		goto P
	}
	Cw = 0
	Cx = m.G1
	arw = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[11])))
	arx = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[12])))
	ary = m.Env.PyDict_SetItem(m, bE, arw, arx)
	a = m.M
	if ary < Cw {
		mD = Cw
		goto P
	}
	ru = 0
	iX = m.G1
	arz = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[23])))
	arA = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[14])))
	arB = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[15])))
	arC = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[24])))
	m3 = Fn3147(m, iX+723744, ru, arz, c, arA, arB, arC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = m3
	if m3 == ru {
		mD = ru
		goto P
	}
	arD = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(arD)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(m3)+64)) = rv
	Cy = *(*int32)(unsafe.Add(a, uint32(rv)))
	if 1073741823 < Cy {
		Cz = m3
		goto lA
	}
	*(*int32)(unsafe.Add(a, uint32(rv))) = Cy + 1
	arE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Cz = arE
lA:
	ac = c + 28
	j = c + 24
	*(*int32)(unsafe.Add(a, uint32(Cz)+76)) = bE
	iY = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iY {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = iY + 1
	if iY == 1073741823 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = iY
	if iY != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
a6:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	rw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rw
	arF = *(*int32)(unsafe.Add(a, uint32(j)))
	arG = *(*int32)(unsafe.Add(a, uint32(ac)))
	CA = Fn3367(m, arF, arG)
	a = m.M
	if rw <= CA {
		goto lB
	}
	ay = 0
	E = bD
	F = rw
	G = bZ
	C = b
	H = c
	I = ay
	J = dl
	K = 1218
	L = ay
	v = ay
	w = ay
	x = ay
	y = ay
	z = ay
	A = ay
	N = ay
	O = ay
	P = ay
	Q = ay
	R = ay
	S = ay
	T = ay
	U = ay
	V = ay
	W = ay
	X = ay
	Y = ay
	Z = B
	aa = D
	ab = cH
	goto a
P:
	iT = 0
	apf = mD
	apg = 1178
	aph = iT
	api = iT
	apj = iT
	apk = iT
	apl = iT
	apm = iT
	apn = bE
	goto lz
lB:
	m4 = b + 48 | 4
	dm = b + 40
	dn = b + 52
	by = 0
	f = bD
	r = by
	d = bZ
	CB = CA
	p = dl
	i = by
	s = by
	q = by
	n = by
	o = by
	k = by
	l = by
	t = by
	u = by
	g = by
	h = cH
	eT = by
lC:
	if CB != 0 {
		goto lD
	}
	a2 = eT
	a3 = g
E:
	gb = *(*int32)(unsafe.Add(a, uint32(ac)))
	am3 = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < am3 {
		goto lE
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = am3 + 1
lE:
	aNT = m.G1
	aNU = *(*int32)(unsafe.Add(a, uint32(aNT)+uint32(_consts[26])))
	aNV = m.G23
	qQ = Fn3398(m, B, aNU, gb, aNV)
	a = m.M
	if qQ != 0 {
		goto lF
	}
	am4 = 0
	eD = a2
	eE = 1777
	eF = am4
	eG = gb
	eH = am4
	eI = a3
t:
	aoM = eD
	aoN = eE
	aoO = eF
	aoP = eG
	aoQ = 0
	aoR = eH
	aoS = eI
lG:
	eJ = aoM
	eK = aoN
	eL = aoO
	eM = aoP
	eN = aoQ
	eO = 0
	eP = aoR
	eQ = aoS
u:
	aoT = eJ
	aoU = eK
	aoV = eL
	aoW = eM
	aoX = eN
	aoY = eO
	aoZ = 0
	ao0 = eP
	ao1 = eQ
lH:
	cp = aoT
	cq = aoU
	cr = i
	cs = aoV
	ct = aoW
	cu = aoX
	cv = aoY
	cw = aoZ
	cx = 0
	cy = n
	cz = o
	cA = ao0
	cB = ao1
n:
	ao2 = 0
	E = f
	F = r
	G = d
	C = b
	H = c
	I = cp
	J = p
	K = cq
	L = cr
	v = cs
	w = ct
	x = cu
	y = cv
	z = cw
	A = cx
	N = s
	O = q
	P = cy
	Q = cz
	R = ao2
	S = ao2
	T = k
	U = l
	V = t
	W = u
	X = cA
	Y = cB
	Z = B
	aa = D
	ab = h
	goto a
v:
	ape = 0
	E = f
	F = r
	G = d
	C = b
	H = c
	I = gs
	J = p
	K = gt
	L = gu
	v = gv
	w = gw
	x = gx
	y = gy
	z = gz
	A = gA
	N = gB
	O = gC
	P = gD
	Q = gE
	R = gF
	S = ape
	T = k
	U = l
	V = t
	W = u
	X = ape
	Y = gG
	Z = B
	aa = D
	ab = h
	goto a
a7:
	apd = 0
	gs = Bv
	gt = Bw
	gu = i
	gv = Bx
	gw = By
	gx = Bz
	gy = BA
	gz = BB
	gA = apd
	gB = s
	gC = q
	gD = n
	gE = o
	gF = apd
	gG = BC
	goto v
ao:
	Bv = q7
	Bw = q8
	Bx = q9
	By = ra
	Bz = rb
	BA = rc
	BB = 0
	BC = rd
	goto a7
l:
	q7 = bT
	q8 = bU
	q9 = bV
	ra = bW
	rb = bX
	rc = 0
	rd = bY
	goto ao
m:
	bT = cC
	bU = cD
	bV = cE
	bW = cF
	bX = 0
	bY = cG
	goto l
o:
	cC = e
	cD = dh
	cE = di
	cF = 0
	cG = g
	goto m
ap:
	gs = e
	gt = qX
	gu = qY
	gv = qZ
	gw = q0
	gx = q1
	gy = q2
	gz = q3
	gA = q4
	gB = s
	gC = q
	gD = q5
	gE = q6
	gF = 0
	gG = g
	goto v
a8:
	qX = Bp
	qY = i
	qZ = Bq
	q0 = Br
	q1 = Bs
	q2 = Bt
	q3 = Bu
	q4 = 0
	q5 = n
	q6 = o
	goto ap
co:
	Bp = ao8
	Bq = ao9
	Br = apa
	Bs = apb
	Bt = apc
	Bu = 0
	goto a8
cp:
	ao8 = ao4
	ao9 = ao5
	apa = ao6
	apb = ao7
	apc = 0
	goto co
Q:
	ao3 = 0
	ao4 = mB
	ao5 = mC
	ao6 = ao3
	ao7 = ao3
	goto cp
c:
	aoL = 0
	eD = ar
	eE = as
	eF = aoL
	eG = aoL
	eH = at
	eI = au
	goto t
cq:
	dh = 1224
	di = iM
	goto o
w:
	E = f
	F = gd
	G = d
	C = b
	H = c
	I = e
	J = p
	K = ge
	L = i
	v = gf
	w = gg
	x = gh
	y = gi
	z = gj
	A = gk
	N = gl
	O = q
	P = n
	Q = o
	R = gm
	S = gn
	T = k
	U = l
	V = gp
	W = gq
	X = 0
	Y = gr
	Z = B
	aa = D
	ab = h
	goto a
cr:
	qW = 0
	gd = r
	ge = aoF
	gf = aoG
	gg = aoH
	gh = aoI
	gi = aoJ
	gj = qW
	gk = qW
	gl = s
	gm = qW
	gn = qW
	gp = t
	gq = u
	gr = aoK
	goto w
a9:
	Bo = 0
	aoF = Bm
	aoG = Bo
	aoH = Bo
	aoI = Bn
	aoJ = Bo
	aoK = bS
	goto cr
lI:
	dg = 0
	E = be
	F = bf
	G = bg
	C = b
	H = c
	I = bt
	J = bh
	K = 1218
	L = bi
	v = dg
	w = dg
	x = dg
	y = dg
	z = dg
	A = dg
	N = bj
	O = bk
	P = bl
	Q = bm
	R = dg
	S = dg
	T = bn
	U = bo
	V = bp
	W = bq
	X = dg
	Y = br
	Z = B
	aa = D
	ab = bs
	goto a
j:
	aOW = *(*int32)(unsafe.Add(a, uint32(j)))
	aOX = *(*int32)(unsafe.Add(a, uint32(ac)))
	aoE = Fn3367(m, aOW, aOX)
	a = m.M
	if 0 <= aoE {
		f = be
		r = bf
		d = bg
		CB = aoE
		p = bh
		i = bi
		s = bj
		q = bk
		n = bl
		o = bm
		k = bn
		l = bo
		t = bp
		u = bq
		g = br
		h = bs
		eT = bt
		goto lC
	}
	goto lI
ba:
	Bl = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Bk
	aoC = *(*int32)(unsafe.Add(a, uint32(Bl)))
	if 1073741823 < aoC {
		goto cs
	}
	aoD = aoC + -1
	*(*int32)(unsafe.Add(a, uint32(Bl))) = aoD
	if aoD != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, Bl)
	a = m.M
cs:
	be = aW
	bf = r
	bg = aX
	bh = aJ
	bi = aK
	bj = aL
	bk = aM
	bl = aN
	bm = aO
	bn = aP
	bo = aQ
	bp = aR
	bq = aS
	br = aV
	bs = aT
	bt = aU
	goto j
R:
	E = mz
	F = r
	G = mA
	C = b
	H = c
	I = mc
	J = md
	K = me
	L = mf
	v = mg
	w = mh
	x = mi
	y = mj
	z = mk
	A = ml
	N = mm
	O = mn
	P = mo
	Q = mp
	R = mq
	S = mr
	T = ms
	U = mt
	V = mu
	W = mv
	X = mw
	Y = mx
	Z = B
	aa = D
	ab = my
	goto a
g:
	eB = *(*int32)(unsafe.Add(a, uint32(j)))
	aow = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	aOL = m.G25
	aOM = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(aOM)+uint32(_consts[27])))
	if aow != aOL {
		goto lJ
	}
	Bj = *(*int32)(unsafe.Add(a, uint32(eB)+8))
	if Bj&1 == 0 {
		goto lK
	}
	aox = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < aox {
		Bk = iR
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(iR))) = aox + 1
	Bk = iR
	goto ba
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(j)))
	aoo = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	aOz = m.G25
	aOA = m.G1
	aop = *(*int32)(unsafe.Add(a, uint32(aOA)+uint32(_consts[27])))
	if aoo != aOz {
		goto lL
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	if Bh&1 == 0 {
		goto lM
	}
	aOB = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	ez = aOB
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ez
	if ez != 0 {
		goto lN
	}
	eA = 0
	mc = iO
	md = p
	me = 1239
	mf = i
	mg = l7
	mh = eA
	mi = eA
	mj = eA
	mk = eA
	ml = eA
	mm = s
	mn = q
	mo = n
	mp = o
	mq = eA
	mr = eA
	ms = k
	mt = l
	mu = t
	mv = u
	mw = eA
	mx = l5
	my = h
	mz = iQ
	mA = qP
	goto R
ct:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	iQ = aon
	goto S
cu:
	aol = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aol {
		iQ = qV
		goto S
	}
	aom = aol + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aom
	if aom != 0 {
		iQ = qV
		goto S
	}
	aon = qV
	goto ct
cv:
	E = an4
	F = r
	G = aok
	C = b
	H = c
	I = aoi
	J = p
	K = an5
	L = i
	v = an6
	w = an7
	x = an8
	y = an9
	z = aoa
	A = aob
	N = aoc
	O = q
	P = n
	Q = o
	R = aod
	S = aoe
	T = k
	U = l
	V = aof
	W = aog
	X = 0
	Y = aoj
	Z = B
	aa = D
	ab = aoh
	goto a
cw:
	qU = 0
	an4 = f
	an5 = anW
	an6 = anX
	an7 = anY
	an8 = anZ
	an9 = an0
	aoa = qU
	aob = qU
	aoc = s
	aod = qU
	aoe = qU
	aof = t
	aog = u
	aoh = h
	aoi = an1
	aoj = an2
	aok = an3
	goto cv
U:
	Bg = 0
	anW = ma
	anX = mb
	anY = Bg
	anZ = Bg
	an0 = Bg
	an1 = iO
	an2 = l5
	an3 = qP
	goto cw
lO:
	aOu = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(aOu)+uint32(_consts[28])))
	aOv = *(*int32)(unsafe.Add(a, uint32(Be)+12))
	l9 = m.Env.X_PyDict_GetItem_KnownHash(m, anN, Be, aOv)
	a = m.M
	if l9 == 0 {
		goto lP
	}
	anR = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 1073741823 < anR {
		goto lQ
	}
	*(*int32)(unsafe.Add(a, uint32(l9))) = anR + 1
lQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l9
	qT = l9
lR:
	anU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < anU {
		iQ = qT
		goto S
	}
	anV = anU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = anV
	if anV == 0 {
		aon = qT
		goto ct
	}
	iQ = qT
	goto S
lS:
	anP = m.Env.PyErr_Occurred(m)
	a = m.M
	if anP == 0 {
		goto cx
	}
	aOr = m.G17
	aOs = *(*int32)(unsafe.Add(a, uint32(aOr)))
	aOt = m.Env.PyErr_GivenExceptionMatches(m, anP, aOs)
	a = m.M
	if aOt != 0 {
		goto lT
	}
	anQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = anQ
	ma = 1235
	mb = anQ
	goto U
bb:
	ma = 1234
	mb = Bc
	goto U
cy:
	l7 = 0
	anJ = Fn3343(m, iO, anI)
	a = m.M
	if anJ < l7 {
		Bc = l7
		goto bb
	}
	Ba = *(*int32)(unsafe.Add(a, uint32(b)+84))
	anK = *(*int32)(unsafe.Add(a, uint32(Ba)))
	if 1073741823 < anK {
		goto cz
	}
	anL = anK + -1
	*(*int32)(unsafe.Add(a, uint32(Ba))) = anL
	if anL != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, Ba)
	a = m.M
cz:
	anM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = anM
	aOo = m.G1
	anN = *(*int32)(unsafe.Add(a, uint32(aOo)+uint32(_consts[15])))
	if anJ == anM {
		goto lO
	}
	aOp = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(aOp)+uint32(_consts[29])))
	aOq = *(*int32)(unsafe.Add(a, uint32(Bb)+12))
	l8 = m.Env.X_PyDict_GetItem_KnownHash(m, anN, Bb, aOq)
	a = m.M
	if l8 == 0 {
		goto lS
	}
	anO = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < anO {
		goto lU
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = anO + 1
lU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l8
	qV = l8
	goto cu
r:
	anH = 0
	cC = ev
	cD = ew
	cE = anH
	cF = anH
	cG = ex
	goto m
lD:
	rx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	CC = *(*int32)(unsafe.Add(a, uint32(m5)+4))
	CD = *(*int32)(unsafe.Add(a, uint32(CC)+52))
	CE = *(*int32)(unsafe.Add(a, uint32(CC)+56))
	if CE == 0 {
		goto cA
	}
	CF = *(*int32)(unsafe.Add(a, uint32(CE)+4))
	if CF == 0 {
		goto cA
	}
	arH = m.T0[CF].(func(*base.Module, int32, int32) int32)(m, m5, rx)
	a = m.M
	e = arH
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	CG = 0
	if e != 0 {
		goto lV
	}
	do = 0
	E = f
	F = r
	G = d
	C = b
	H = c
	I = eT
	J = p
	K = 1219
	L = i
	v = CG
	w = do
	x = do
	y = do
	z = do
	A = do
	N = s
	O = q
	P = n
	Q = o
	R = do
	S = do
	T = k
	U = l
	V = t
	W = u
	X = do
	Y = g
	Z = B
	aa = D
	ab = h
	goto a
cA:
	if CD == 0 {
		goto lW
	}
	arI = *(*int32)(unsafe.Add(a, uint32(CD)+12))
	if arI != 0 {
		arJ = Fn3169(m, m5, rx)
		a = m.M
		e = arJ
		goto cB
	}
lW:
	arK = Fn3170(m, m5, rx)
	a = m.M
	e = arK
	goto cB
lV:
	if eT == 0 {
		goto bc
	}
	CH = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < CH {
		goto bc
	}
	CI = CH + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = CI
	if CI != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
bc:
	CJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = CJ
	CK = m.G1
	arL = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[15])))
	ry = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[30])))
	arM = *(*int32)(unsafe.Add(a, uint32(ry)+12))
	iZ = m.Env.X_PyDict_GetItem_KnownHash(m, arL, ry, arM)
	a = m.M
	if iZ == CJ {
		goto lX
	}
	CL = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < CL {
		goto lY
	}
	*(*int32)(unsafe.Add(a, uint32(iZ))) = CL + 1
lY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iZ
	CP = iZ
lZ:
	i0 = 0
	CQ = Fn3343(m, f, CP)
	a = m.M
	if i0 <= CQ {
		goto l0
	}
	cC = e
	cD = 1221
	cE = 0
	cF = i0
	cG = g
	goto m
lX:
	CM = m.Env.PyErr_Occurred(m)
	a = m.M
	if CM == 0 {
		goto cC
	}
	arN = m.G17
	arO = *(*int32)(unsafe.Add(a, uint32(arN)))
	arP = m.Env.PyErr_GivenExceptionMatches(m, CM, arO)
	a = m.M
	if arP != 0 {
		goto l1
	}
	CN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = CN
	CO = CN
l2:
	dh = 1221
	di = CO
	goto o
cC:
	rz = Fn3164(m, ry)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rz
	if rz != 0 {
		CP = rz
		goto lZ
	}
	CO = CG
	goto l2
l1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cC
l0:
	rA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	CR = *(*int32)(unsafe.Add(a, uint32(rA)))
	if 1073741823 < CR {
		goto cD
	}
	CS = CR + -1
	*(*int32)(unsafe.Add(a, uint32(rA))) = CS
	if CS != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, rA)
	a = m.M
cD:
	CT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = CT
	arQ = m.G1
	CU = *(*int32)(unsafe.Add(a, uint32(arQ)+uint32(_consts[15])))
	if CQ == CT {
		goto l3
	}
	arR = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(arR)+uint32(_consts[31])))
	arS = *(*int32)(unsafe.Add(a, uint32(rB)+12))
	i1 = m.Env.X_PyDict_GetItem_KnownHash(m, CU, rB, arS)
	a = m.M
	if i1 == 0 {
		goto l4
	}
	CV = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < CV {
		goto l5
	}
	*(*int32)(unsafe.Add(a, uint32(i1))) = CV + 1
l5:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i1
	al6 = i1
l6:
	iM = 0
	qM = 1223
	al7 = Fn3343(m, e, al6)
	a = m.M
	if al7 < iM {
		mB = qM
		mC = iM
		goto Q
	}
	AP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	al8 = *(*int32)(unsafe.Add(a, uint32(AP)))
	if 1073741823 < al8 {
		goto cE
	}
	al9 = al8 + -1
	*(*int32)(unsafe.Add(a, uint32(AP))) = al9
	if al9 != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, AP)
	a = m.M
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if al7 != 0 {
		goto cF
	}
	ama = m.G1
	aNk = *(*int32)(unsafe.Add(a, uint32(ama)+uint32(_consts[15])))
	AQ = *(*int32)(unsafe.Add(a, uint32(ama)+uint32(_consts[32])))
	aNl = *(*int32)(unsafe.Add(a, uint32(AQ)+12))
	lY = m.Env.X_PyDict_GetItem_KnownHash(m, aNk, AQ, aNl)
	a = m.M
	if lY == 0 {
		goto l7
	}
	amb = *(*int32)(unsafe.Add(a, uint32(lY)))
	if 1073741823 < amb {
		goto l8
	}
	*(*int32)(unsafe.Add(a, uint32(lY))) = amb + 1
l8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lY
	ame = lY
l9:
	amf = 0
	amg = Fn3343(m, e, ame)
	a = m.M
	if amg < amf {
		ar = e
		as = qM
		at = amf
		au = g
		goto c
	}
	AS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	amh = *(*int32)(unsafe.Add(a, uint32(AS)))
	if 1073741823 < amh {
		goto cG
	}
	ami = amh + -1
	*(*int32)(unsafe.Add(a, uint32(AS))) = ami
	if ami != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, AS)
	a = m.M
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if amg != 0 {
		goto cF
	}
	iO = e
	l5 = g
cH:
	aNL = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(aNL)+uint32(_consts[8])))
	amW = *(*int32)(unsafe.Add(a, uint32(A0)))
	if 1073741823 < amW {
		qP = A0
		goto ma
	}
	*(*int32)(unsafe.Add(a, uint32(A0))) = amW + 1
	aNM = m.G1
	aNN = *(*int32)(unsafe.Add(a, uint32(aNM)+uint32(_consts[8])))
	qP = aNN
ma:
	amX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < amX {
		goto cI
	}
	amY = amX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = amY
	if amY != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cI:
	amZ = m.G1
	aNO = *(*int32)(unsafe.Add(a, uint32(amZ)+uint32(_consts[15])))
	A1 = *(*int32)(unsafe.Add(a, uint32(amZ)+uint32(_consts[33])))
	aNP = *(*int32)(unsafe.Add(a, uint32(A1)+12))
	l6 = m.Env.X_PyDict_GetItem_KnownHash(m, aNO, A1, aNP)
	a = m.M
	if l6 == 0 {
		goto mb
	}
	am0 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < am0 {
		goto mc
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = am0 + 1
mc:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l6
	anI = l6
	goto cy
l3:
	arW = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(arW)+uint32(_consts[29])))
	arX = *(*int32)(unsafe.Add(a, uint32(rD)+12))
	i2 = m.Env.X_PyDict_GetItem_KnownHash(m, CU, rD, arX)
	a = m.M
	if i2 == 0 {
		goto md
	}
	CY = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < CY {
		goto me
	}
	*(*int32)(unsafe.Add(a, uint32(i2))) = CY + 1
me:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i2
	C1 = i2
mf:
	cI = 0
	C2 = Fn3343(m, f, C1)
	a = m.M
	if cI <= C2 {
		goto mg
	}
	dh = 1241
	di = cI
	goto o
l4:
	CW = m.Env.PyErr_Occurred(m)
	a = m.M
	if CW == 0 {
		goto cJ
	}
	arT = m.G17
	arU = *(*int32)(unsafe.Add(a, uint32(arT)))
	arV = m.Env.PyErr_GivenExceptionMatches(m, CW, arU)
	a = m.M
	if arV != 0 {
		goto mh
	}
	CX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = CX
	dh = 1223
	di = CX
	goto o
cJ:
	rC = Fn3164(m, rB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rC
	if rC != 0 {
		al6 = rC
		goto l6
	}
	cC = e
	cD = 1223
	cE = 0
	cF = i0
	cG = g
	goto m
mh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cJ
md:
	CZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if CZ == 0 {
		goto cK
	}
	arY = m.G17
	arZ = *(*int32)(unsafe.Add(a, uint32(arY)))
	ar0 = m.Env.PyErr_GivenExceptionMatches(m, CZ, arZ)
	a = m.M
	if ar0 != 0 {
		goto mi
	}
	C0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C0
	dh = 1241
	di = C0
	goto o
cK:
	rE = Fn3164(m, rD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rE
	if rE != 0 {
		C1 = rE
		goto mf
	}
	cC = e
	cD = 1241
	cE = 0
	cF = i0
	cG = g
	goto m
mi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cK
mg:
	rF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	C3 = *(*int32)(unsafe.Add(a, uint32(rF)))
	if 1073741823 < C3 {
		goto cL
	}
	C4 = C3 + -1
	*(*int32)(unsafe.Add(a, uint32(rF))) = C4
	if C4 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, rF)
	a = m.M
cL:
	C5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C5
	if C2 == C5 {
		goto mj
	}
	ar1 = m.G1
	C6 = *(*int32)(unsafe.Add(a, uint32(ar1)+uint32(_consts[8])))
	if d == C6 {
		goto mk
	}
	C7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar2 = m.G25
	if C7 != ar2 {
		goto ml
	}
	ar3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	zw = ar3 & 1
cM:
	if zw == 0 {
		goto cN
	}
mk:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ahN = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < ahN {
		goto mm
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = ahN + 1
mm:
	ahO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ahP = *(*int32)(unsafe.Add(a, uint32(ahO)+4))
	ahQ = *(*int32)(unsafe.Add(a, uint32(ahP)+56))
	if ahQ == 0 {
		goto mn
	}
	ahR = *(*int32)(unsafe.Add(a, uint32(ahQ)+4))
	if ahR != 0 {
		goto mo
	}
mn:
	aKj = *(*int32)(unsafe.Add(a, uint32(ahP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aKj
	aKk = m.G1
	aKl = m.G15
	aKm = *(*int32)(unsafe.Add(a, uint32(aKl)))
	aKn = m.Env.PyErr_Format(m, aKm, aKk+60018, b+32)
	a = m.M
	akF = 1242
	akG = cI
	akH = eg
mp:
	akI = 0
	q7 = e
	q8 = akF
	q9 = akG
	ra = akI
	rb = akI
	rc = akH
	rd = g
	goto ao
k:
	al5 = 0
	bT = e
	bU = bw
	bV = al5
	bW = al5
	bX = bx
	bY = g
	goto l
cO:
	al4 = 0
	ao8 = al1
	ao9 = al2
	apa = al4
	apb = al4
	apc = al3
	goto co
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = co
	if co != 0 {
		goto mq
	}
	dh = 1243
	di = cI
	goto o
h:
	aJ = p
	aK = a9
	aL = s
	aM = q
	aN = n
	aO = o
	aP = ba
	aQ = bb
	aR = t
	aS = u
	aT = h
	aU = e
	aV = g
	aW = bc
	aX = bd
	goto g
bd:
	alU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < alU {
		a9 = i
		ba = k
		bb = l
		bc = lW
		bd = lX
		goto h
	}
	alV = alU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = alV
	if alV != 0 {
		a9 = i
		ba = k
		bb = l
		bc = lW
		bd = lX
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a9 = i
	ba = k
	bb = l
	bc = lW
	bd = lX
	goto h
cP:
	qL = 0
	E = alT
	F = r
	G = d
	C = b
	H = c
	I = e
	J = p
	K = alN
	L = i
	v = alO
	w = alP
	x = alQ
	y = alR
	z = alS
	A = qL
	N = s
	O = q
	P = n
	Q = o
	R = qL
	S = qL
	T = k
	U = l
	V = t
	W = u
	X = qL
	Y = g
	Z = B
	aa = D
	ab = h
	goto a
cQ:
	alH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM8 = m.G25
	aM9 = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(aM9)+uint32(_consts[27])))
	if alH != aM8 {
		goto mr
	}
	AM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if AM&1 == 0 {
		goto ms
	}
	alI = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < alI {
		lX = iK
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(iK))) = alI + 1
	lX = iK
	goto bd
be:
	mB = AL
	mC = 0
	goto Q
cR:
	eD = e
	eE = lo
	eF = 0
	eG = qF
	eH = cn
	eI = g
	goto t
V:
	alG = 0
	E = f
	F = r
	G = d
	C = b
	H = c
	I = lJ
	J = p
	K = lK
	L = lL
	v = lM
	w = lN
	x = lO
	y = lP
	z = lQ
	A = lR
	N = s
	O = q
	P = lS
	Q = lT
	R = alG
	S = alG
	T = k
	U = l
	V = t
	W = u
	X = lU
	Y = lV
	Z = B
	aa = D
	ab = h
	goto a
cS:
	lJ = alx
	lK = aly
	lL = i
	lM = alz
	lN = alA
	lO = alB
	lP = alC
	lQ = alD
	lR = 0
	lS = n
	lT = o
	lU = alE
	lV = alF
	goto V
cT:
	alx = alp
	aly = alq
	alz = alr
	alA = als
	alB = alt
	alC = alu
	alD = 0
	alE = alv
	alF = alw
	goto cS
W:
	alp = lC
	alq = lD
	alr = lE
	als = lF
	alt = lG
	alu = 0
	alv = lH
	alw = lI
	goto cT
X:
	lC = lw
	lD = lx
	lE = ly
	lF = lz
	lG = 0
	lH = lA
	lI = lB
	goto W
Y:
	lw = lr
	lx = ls
	ly = 0
	lz = lt
	lA = lu
	lB = lv
	goto X
aq:
	alo = 0
	alp = e
	alq = qG
	alr = qH
	als = alo
	alt = alo
	alu = qI
	alv = qJ
	alw = g
	goto cT
mt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dd
	ak5 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < ak5 {
		ak6 = dd
		goto mu
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = ak5 + 1
	aMX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ak6 = aMX
mu:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak6
	aMY = m.G1
	aMZ = *(*int32)(unsafe.Add(a, uint32(aMY)+uint32(_consts[34])))
	ak7 = 0
	qC = m.Env.PyObject_VectorcallMethod(m, aMZ, b+36, int32(-2147483646), ak7)
	a = m.M
	aM0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3129(m, aM0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak7
	ak8 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < ak8 {
		goto cU
	}
	ak9 = ak8 + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = ak9
	if ak9 != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
cU:
	if qC == 0 {
		ar = e
		as = ak4
		at = cn
		au = g
		goto c
	}
	ala = *(*int32)(unsafe.Add(a, uint32(qC)))
	if 1073741823 < ala {
		goto cV
	}
	alb = ala + -1
	*(*int32)(unsafe.Add(a, uint32(qC))) = alb
	if alb != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, qC)
	a = m.M
cV:
	aM1 = m.G1
	aM2 = *(*int32)(unsafe.Add(a, uint32(aM1)+uint32(_consts[35])))
	ln = Fn3143(m, aM2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ln
	lo = 1262
	if ln == 0 {
		ar = e
		as = lo
		at = cn
		au = g
		goto c
	}
	aM3 = *(*int32)(unsafe.Add(a, uint32(ln)+4))
	aM4 = m.G28
	if aM3 == aM4 {
		goto mv
	}
	qD = -2147483647
	iJ = 0
	qE = dm
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iJ
	aM5 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM5
	aM6 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(aM6)+uint32(_consts[36])))
	if ga != 0 {
		goto mw
	}
	qG = lo
	qH = 0
	qI = iJ
	qJ = cn
	goto aq
bg:
	lr = e
	ls = AE
	lt = 0
	lu = AF
	lv = g
	goto Y
mx:
	if akE != 1 {
		goto my
	}
	aMC = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(aMC)+uint32(_consts[8])))
	akJ = *(*int32)(unsafe.Add(a, uint32(Ax)))
	if 1073741823 < akJ {
		qA = Ax
		goto mz
	}
	*(*int32)(unsafe.Add(a, uint32(Ax))) = akJ + 1
	aMD = m.G1
	aME = *(*int32)(unsafe.Add(a, uint32(aMD)+uint32(_consts[8])))
	qA = aME
mz:
	akK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < akK {
		goto cW
	}
	akL = akK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = akL
	if akL != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cW:
	aMF = m.G1
	aMG = *(*int32)(unsafe.Add(a, uint32(aMF)+uint32(_consts[37])))
	qB = Fn3143(m, aMG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qB
	if qB != 0 {
		goto mA
	}
	es = 0
	E = f
	F = r
	G = qA
	C = b
	H = c
	I = e
	J = p
	K = 1255
	L = i
	v = es
	w = es
	x = es
	y = qz
	z = es
	A = es
	N = s
	O = q
	P = n
	Q = o
	R = es
	S = es
	T = k
	U = l
	V = t
	W = u
	X = es
	Y = g
	Z = B
	aa = D
	ab = h
	goto a
x:
	akF = f8
	akG = 0
	akH = f9
	goto mp
cX:
	qy = 0
	aky = Fn3343(m, e, akx)
	a = m.M
	if qy <= aky {
		goto mB
	}
	bw = 1250
	bx = qy
	goto k
cY:
	ar = e
	as = 1285
	at = Ab
	au = g
	goto c
cZ:
	eD = e
	eE = qu
	eF = 0
	eG = qx
	eH = db
	eI = g
	goto t
Z:
	Au = 0
	E = f
	F = r
	G = d
	C = b
	H = c
	I = e
	J = p
	K = lb
	L = lc
	v = ld
	w = le
	x = lf
	y = lg
	z = lh
	A = li
	N = s
	O = lj
	P = lk
	Q = ll
	R = Au
	S = Au
	T = k
	U = l
	V = t
	W = u
	X = Au
	Y = g
	Z = B
	aa = D
	ab = h
	goto a
mC:
	akj = *(*int32)(unsafe.Add(a, uint32(qt)))
	if 1073741823 < akj {
		goto c0
	}
	akk = akj + -1
	*(*int32)(unsafe.Add(a, uint32(qt))) = akk
	if akk != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, qt)
	a = m.M
c0:
	Ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ap
	qu = 1288
	aMq = m.G1
	aMr = *(*int32)(unsafe.Add(a, uint32(aMq)+uint32(_consts[35])))
	eq = Fn3143(m, aMr)
	a = m.M
	if eq != 0 {
		goto mD
	}
	eD = e
	eE = qu
	eF = Ap
	eG = 0
	eH = db
	eI = g
	goto t
aa:
	aki = 0
	eD = e
	eE = k7
	eF = aki
	eG = aki
	eH = k8
	eI = g
	goto t
mE:
	aMb = m.G1
	aMc = Fn3368(m, iI)
	a = m.M
	aMd = *(*int32)(unsafe.Add(a, uint32(aMb)+uint32(_consts[38])))
	ep = Fn3308(m, aMc, aMd)
	a = m.M
	if ep != 0 {
		goto mF
	}
	qr = 0
	qX = eo
	qY = i
	qZ = qr
	q0 = qr
	q1 = qr
	q2 = iI
	q3 = qr
	q4 = bR
	q5 = n
	q6 = o
	goto ap
i:
	k6 = 0
	qX = a7
	qY = i
	qZ = k6
	q0 = k6
	q1 = k6
	q2 = k6
	q3 = k6
	q4 = a8
	q5 = n
	q6 = o
	goto ap
c1:
	aL9 = m.G1
	aMa = *(*int32)(unsafe.Add(a, uint32(aL9)+uint32(_consts[39])))
	iI = Fn3285(m, d, aMa, 2, 0)
	a = m.M
	if iI != 0 {
		goto mE
	}
	a7 = eo
	a8 = bR
	goto i
c2:
	qq = 0
	gs = e
	gt = ajV
	gu = i
	gv = ajW
	gw = ajX
	gx = qq
	gy = qq
	gz = qq
	gA = ajY
	gB = s
	gC = q
	gD = n
	gE = o
	gF = qq
	gG = g
	goto v
c3:
	Af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ajQ = *(*int32)(unsafe.Add(a, uint32(Af)))
	if 1073741823 < ajQ {
		goto c4
	}
	ajR = ajQ + -1
	*(*int32)(unsafe.Add(a, uint32(Af))) = ajR
	if ajR != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, Af)
	a = m.M
c4:
	ajS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ajS
	aL5 = m.G1
	qp = m.Env.PyObject_Repr(m, e)
	a = m.M
	if qp != 0 {
		goto mG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ajU = ajS
mH:
	ajV = eo
	ajW = 0
	ajX = ajU
	ajY = bR
	goto c2
b:
	aJ = p
	aK = af
	aL = s
	aM = q
	aN = n
	aO = o
	aP = ag
	aQ = ah
	aR = t
	aS = u
	aT = h
	aU = e
	aV = g
	aW = f
	aX = ai
	goto g
G:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	af = i
	ag = k
	ah = l
	ai = iH
	goto b
mI:
	Ab = 0
	aLS = m.G1
	aLT = *(*int32)(unsafe.Add(a, uint32(aLS)+uint32(_consts[39])))
	Ac = Fn3285(m, d, aLT, 2, Ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ac
	if Ac == Ab {
		goto cY
	}
	aLU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iE = Fn3150(m, aLU, Ac)
	a = m.M
	if iE == 0 {
		goto cY
	}
	Ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ajD = *(*int32)(unsafe.Add(a, uint32(Ad)))
	if 1073741823 < ajD {
		goto c5
	}
	ajE = ajD + -1
	*(*int32)(unsafe.Add(a, uint32(Ad))) = ajE
	if ajE != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, Ad)
	a = m.M
c5:
	Ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ae
	ajF = Fn3369(m, e, iE)
	a = m.M
	if Ae <= ajF {
		goto mJ
	}
	k4 = 0
	cp = e
	cq = 1285
	cr = i
	cs = k4
	ct = k4
	cu = k4
	cv = k4
	cw = k4
	cx = iE
	cy = n
	cz = o
	cA = Ae
	cB = g
	goto n
mK:
	ajs = *(*int32)(unsafe.Add(a, uint32(ql)))
	if 1073741823 < ajs {
		goto c6
	}
	ajt = ajs + -1
	*(*int32)(unsafe.Add(a, uint32(ql))) = ajt
	if ajt != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, ql)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aLK = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(aLK)+uint32(_consts[8])))
	aju = *(*int32)(unsafe.Add(a, uint32(z6)))
	if 1073741823 < aju {
		z7 = z6
		goto mL
	}
	*(*int32)(unsafe.Add(a, uint32(z6))) = aju + 1
	aLL = m.G1
	aLM = *(*int32)(unsafe.Add(a, uint32(aLL)+uint32(_consts[8])))
	z7 = aLM
mL:
	ajv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ajv {
		goto c7
	}
	ajw = ajv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ajw
	if ajw != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c7:
	aLN = m.G1
	z8 = *(*int32)(unsafe.Add(a, uint32(aLN)+uint32(_consts[8])))
	ajx = *(*int32)(unsafe.Add(a, uint32(z8)))
	if 1073741823 < ajx {
		ajy = z8
		goto mM
	}
	*(*int32)(unsafe.Add(a, uint32(z8))) = ajx + 1
	aLO = m.G1
	aLP = *(*int32)(unsafe.Add(a, uint32(aLO)+uint32(_consts[8])))
	ajy = aLP
mM:
	z9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ajy
	ajz = *(*int32)(unsafe.Add(a, uint32(z9)))
	if 1073741823 < ajz {
		goto c8
	}
	ajA = ajz + -1
	*(*int32)(unsafe.Add(a, uint32(z9))) = ajA
	if ajA != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, z9)
	a = m.M
c8:
	aLQ = m.G1
	aLR = *(*int32)(unsafe.Add(a, uint32(aLQ)+uint32(_consts[40])))
	Aa = Fn3143(m, aLR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Aa
	if Aa != 0 {
		goto mN
	}
	en = 0
	E = f
	F = r
	G = qj
	C = b
	H = c
	I = e
	J = z7
	K = 1281
	L = i
	v = en
	w = en
	x = zO
	y = en
	z = en
	A = en
	N = s
	O = q
	P = n
	Q = o
	R = en
	S = en
	T = k
	U = l
	V = t
	W = u
	X = en
	Y = g
	Z = B
	aa = D
	ab = h
	goto a
bh:
	E = f
	F = r
	G = z5
	C = b
	H = c
	I = e
	J = p
	K = zT
	L = zU
	v = zV
	w = zW
	x = zX
	y = zY
	z = zZ
	A = z0
	N = s
	O = q
	P = n
	Q = o
	R = z1
	S = z2
	T = z3
	U = z4
	V = t
	W = u
	X = 0
	Y = g
	Z = B
	aa = D
	ab = h
	goto a
c9:
	qm = 0
	zT = ajm
	zU = i
	zV = ajn
	zW = ajo
	zX = ajp
	zY = ajq
	zZ = qm
	z0 = qm
	z1 = qm
	z2 = qm
	z3 = k
	z4 = l
	z5 = ajr
	goto bh
bi:
	zS = 0
	ajm = zP
	ajn = zS
	ajo = zS
	ajp = zQ
	ajq = zS
	ajr = zR
	goto c9
mO:
	aLE = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(aLE)+uint32(_consts[8])))
	ajh = *(*int32)(unsafe.Add(a, uint32(zN)))
	if 1073741823 < ajh {
		qj = zN
		goto mP
	}
	*(*int32)(unsafe.Add(a, uint32(zN))) = ajh + 1
	aLF = m.G1
	aLG = *(*int32)(unsafe.Add(a, uint32(aLF)+uint32(_consts[8])))
	qj = aLG
mP:
	aji = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aji {
		goto da
	}
	ajj = aji + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ajj
	if ajj != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
da:
	qk = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ajk = *(*int32)(unsafe.Add(a, uint32(qk)))
	if 1073741823 < ajk {
		goto mQ
	}
	*(*int32)(unsafe.Add(a, uint32(qk))) = ajk + 1
mQ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qk
	ajl = m.G1
	aLH = *(*int32)(unsafe.Add(a, uint32(ajl)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aLH
	zO = 0
	aLI = *(*int32)(unsafe.Add(a, uint32(ajl)+uint32(_consts[42])))
	aLJ = m.Env.PyObject_VectorcallMethod(m, aLI, b+48, int32(-2147483646), zO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aLJ
	Fn3129(m, qk)
	a = m.M
	ql = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ql != 0 {
		goto mK
	}
	zP = 1276
	zQ = zO
	zR = qj
	goto bi
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = em
	lw = e
	lx = f5
	ly = em
	lz = 0
	lA = f6
	lB = g
	goto X
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF
	aid = 1249
	if aF == 0 {
		mB = aid
		mC = cI
		goto Q
	}
	aKY = m.G5
	if aF != aKY {
		goto mR
	}
	aie = m.G5
	if d != aie {
		goto db
	}
	ej = 0
	cm = aie
z:
	air = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < air {
		goto dc
	}
	ais = air + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ais
	if ais != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if ej != 0 {
		goto mS
	}
	ait = m.G1
	aK9 = *(*int32)(unsafe.Add(a, uint32(ait)+uint32(_consts[15])))
	zF = *(*int32)(unsafe.Add(a, uint32(ait)+uint32(_consts[33])))
	aLa = *(*int32)(unsafe.Add(a, uint32(zF)+12))
	kX = m.Env.X_PyDict_GetItem_KnownHash(m, aK9, zF, aLa)
	a = m.M
	if kX == 0 {
		goto mT
	}
	aiu = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < aiu {
		goto mU
	}
	*(*int32)(unsafe.Add(a, uint32(kX))) = aiu + 1
mU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kX
	akx = kX
	goto cX
mV:
	aib = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	if ah7 != 0 {
		goto mW
	}
	aic = aib
mX:
	aKX = m.Env.PyLong_FromLong(m, aic+-2)
	a = m.M
	aF = aKX
	goto H
mY:
	ah9 = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	if ah3 != 0 {
		goto mZ
	}
	aia = ah9
m0:
	aKW = m.Env.PyLong_FromLong(m, aia+-2)
	a = m.M
	co = aKW
	goto F
cN:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah5 = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	aKL = m.G25
	aKM = m.G1
	ah6 = *(*int32)(unsafe.Add(a, uint32(aKM)+uint32(_consts[39])))
	if ah5 != aKL {
		goto m1
	}
	zz = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	if zz&1 == 0 {
		goto m2
	}
	aKN = m.Env.PyLong_FromLong(m, int32(-2))
	a = m.M
	aF = aKN
	goto H
mj:
	Da = m.G1
	ar6 = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[15])))
	rG = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[28])))
	ar7 = *(*int32)(unsafe.Add(a, uint32(rG)+12))
	i3 = m.Env.X_PyDict_GetItem_KnownHash(m, ar6, rG, ar7)
	a = m.M
	if i3 == 0 {
		goto m3
	}
	Db = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < Db {
		eU = i3
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(i3))) = Db + 1
	eU = i3
dd:
	De = 0
	Df = Fn3343(m, f, eU)
	a = m.M
	if De <= Df {
		goto m4
	}
	Dg = 0
	q7 = e
	q8 = 1293
	q9 = Dg
	ra = Dg
	rb = De
	rc = eU
	rd = g
	goto ao
ml:
	ar4 = m.G22
	if C7 == ar4 {
		aPd = *(*float64)(unsafe.Add(a, uint32(d)+8))
		zw = base.F64_eq(aPd, float64(0))
		goto cM
	}
	C8 = 0
	ar5 = m.Env.PyObject_RichCompare(m, d, C6, int32(2))
	a = m.M
	C9 = Fn3284(m, ar5)
	a = m.M
	if C8 <= C9 {
		zw = C9
		goto cM
	}
	bw = 1242
	bx = C8
	goto k
de:
	dh = 1293
	di = cI
	goto o
m3:
	Dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dc == 0 {
		goto m5
	}
	ar8 = m.G17
	ar9 = *(*int32)(unsafe.Add(a, uint32(ar8)))
	asa = m.Env.PyErr_GivenExceptionMatches(m, Dc, ar9)
	a = m.M
	if asa == 0 {
		goto de
	}
	m.Env.PyErr_Clear(m)
	a = m.M
m5:
	Dd = Fn3164(m, rG)
	a = m.M
	if Dd == 0 {
		goto de
	}
	eU = Dd
	goto dd
m4:
	Dh = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < Dh {
		goto df
	}
	Di = Dh + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = Di
	if Di != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
df:
	if Df == 0 {
		goto m6
	}
	asb = m.G1
	Dj = *(*int32)(unsafe.Add(a, uint32(asb)+uint32(_consts[8])))
	if d == Dj {
		goto m7
	}
	Dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	asc = m.G25
	if Dk != asc {
		goto m8
	}
	asd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	xK = asd & 1
dg:
	if xK == 0 {
		goto m9
	}
m7:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+20))
	acd = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < acd {
		goto na
	}
	*(*int32)(unsafe.Add(a, uint32(ii))) = acd + 1
na:
	aG0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO0 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG0
	aG1 = m.G1
	aG2 = *(*int32)(unsafe.Add(a, uint32(aG1)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ii
	bP = m.Env.PyObject_VectorcallMethod(m, aG2, b+48, int32(-2147483644), int32(0))
	a = m.M
	ace = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < ace {
		goto dh
	}
	acf = ace + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = acf
	if acf != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
dh:
	if bP != 0 {
		goto nb
	}
	acg = 0
	cC = e
	cD = 1296
	cE = acg
	cF = acg
	cG = g
	goto m
di:
	E = f
	F = r
	G = d
	C = b
	H = c
	I = e
	J = p
	K = ahD
	L = i
	v = ahE
	w = ahF
	x = ahG
	y = ahH
	z = ahI
	A = ahJ
	N = s
	O = q
	P = n
	Q = o
	R = ahK
	S = ahL
	T = k
	U = l
	V = ahM
	W = bP
	X = 0
	Y = g
	Z = B
	aa = D
	ab = h
	goto a
dj:
	f2 = 0
	ahD = ahB
	ahE = f2
	ahF = ahC
	ahG = f2
	ahH = f2
	ahI = f2
	ahJ = f2
	ahK = f2
	ahL = f2
	ahM = t
	goto di
dk:
	qe = 0
	ahD = ahw
	ahE = ahx
	ahF = ahy
	ahG = ahz
	ahH = ahA
	ahI = qe
	ahJ = qe
	ahK = qe
	ahL = qe
	ahM = a6
	goto di
dl:
	ahw = ahs
	ahx = aht
	ahy = ahu
	ahz = ahv
	ahA = 0
	goto dk
dm:
	E = f
	F = ahf
	G = d
	C = b
	H = c
	I = e
	J = p
	K = ahg
	L = i
	v = ahh
	w = ahi
	x = ahj
	y = ahk
	z = ahl
	A = ahm
	N = s
	O = q
	P = n
	Q = o
	R = ahn
	S = aho
	T = k
	U = l
	V = ahp
	W = ahq
	X = 0
	Y = ahr
	Z = B
	aa = D
	ab = h
	goto a
ar:
	qb = 0
	aJN = m.G1
	aJO = *(*int32)(unsafe.Add(a, uint32(aJN)+uint32(_consts[8])))
	afV = Fn3392(m, c7, aJO)
	a = m.M
	if qb <= afV {
		goto nc
	}
	ag5 = 1311
	ag6 = qb
nd:
	ag7 = ag5
	ag8 = 0
	ag9 = ag6
ne:
	aha = r
	ahb = ag7
	ahc = ag8
	ahd = ag9
	ahe = 0
nf:
	kU = 0
	ahf = aha
	ahg = ahb
	ahh = ahc
	ahi = ahd
	ahj = ahe
	ahk = kU
	ahl = kU
	ahm = kU
	ahn = kU
	aho = kU
	ahp = fZ
	ahq = c7
	ahr = f0
	goto dm
as:
	c7 = bP
	fZ = qa
	f0 = g
	goto ar
bj:
	y8 = 0
	E = f
	F = r
	G = d
	C = b
	H = c
	I = e
	J = p
	K = y1
	L = i
	v = y2
	w = y3
	x = y4
	y = y5
	z = y6
	A = y7
	N = s
	O = q
	P = n
	Q = o
	R = y8
	S = y8
	T = k
	U = l
	V = a6
	W = bP
	X = y8
	Y = g
	Z = B
	aa = D
	ab = h
	goto a
bk:
	y1 = yV
	y2 = yW
	y3 = yX
	y4 = yY
	y5 = yZ
	y6 = y0
	y7 = 0
	goto bj
ab:
	yV = kL
	yW = kM
	yX = kN
	yY = kO
	yZ = kP
	y0 = 0
	goto bk
bl:
	kL = yR
	kM = yS
	kN = yT
	kO = yU
	kP = 0
	goto ab
ac:
	yQ = 0
	yR = kK
	yS = yQ
	yT = yQ
	yU = yQ
	goto bl
dn:
	aeS = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aeS {
		goto do
	}
	aeT = aeS + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = aeT
	if aeT != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
do:
	if aeR != 0 {
		qa = a6
		goto as
	}
	fW = 1302
	aIU = m.G1
	aIV = *(*int32)(unsafe.Add(a, uint32(aIU)+uint32(_consts[27])))
	aeU = 0
	iv = Fn3285(m, a6, aIV, 1, aeU)
	a = m.M
	if iv == aeU {
		kK = fW
		goto ac
	}
	aIW = *(*int32)(unsafe.Add(a, uint32(ac)))
	aeV = Fn3343(m, iv, aIW)
	a = m.M
	if 0 <= aeV {
		goto ng
	}
	yv = 0
	kL = fW
	kM = yv
	kN = yv
	kO = yv
	kP = iv
	goto ab
e:
	aeQ = 0
	lb = aA
	lc = i
	ld = aB
	le = aC
	lf = aD
	lg = aE
	lh = aeQ
	li = aeQ
	lj = q
	lk = n
	ll = o
	goto Z
bm:
	aA = yr
	aB = ys
	aC = yt
	aD = yu
	aE = 0
	goto e
dp:
	aeP = 0
	yr = aeN
	ys = aeP
	yt = aeP
	yu = aeO
	goto bm
dq:
	bw = aeM
	bx = 0
	goto k
bn:
	aJ = xZ
	aK = i
	aL = s
	aM = q
	aN = n
	aO = o
	aP = k
	aQ = l
	aR = t
	aS = u
	aT = h
	aU = e
	aV = g
	aW = ady
	aX = x3
	goto g
I:
	aJ = p
	aK = ir
	aL = s
	aM = q
	aN = is
	aO = it
	aP = k
	aQ = l
	aR = t
	aS = u
	aT = h
	aU = e
	aV = g
	aW = iu
	aX = d
	goto g
dr:
	aeL = 0
	yr = aeJ
	ys = aeK
	yt = aeL
	yu = aeL
	goto bm
f:
	aeJ = aI
	aeK = 0
	goto dr
ds:
	aI = 1357
	goto f
bo:
	yq = 0
	aoF = yo
	aoG = yq
	aoH = yq
	aoI = yq
	aoJ = yp
	aoK = bv
	goto cr
dt:
	kD = 0
	E = f
	F = r
	G = d
	C = b
	H = c
	I = c4
	J = p
	K = aeE
	L = i
	v = aeF
	w = aeG
	x = aeH
	y = aeI
	z = kD
	A = kD
	N = s
	O = q
	P = n
	Q = o
	R = kD
	S = kD
	T = k
	U = l
	V = t
	W = u
	X = kD
	Y = bv
	Z = B
	aa = D
	ab = h
	goto a
ad:
	aJ = p
	aK = i
	aL = s
	aM = q
	aN = n
	aO = o
	aP = k
	aQ = l
	aR = t
	aS = u
	aT = h
	aU = c4
	aV = bv
	aW = f
	aX = kC
	goto g
bp:
	yn = 0
	ajm = yk
	ajn = yn
	ajo = yn
	ajp = yn
	ajq = yl
	ajr = ym
	goto c9
nh:
	ad7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad7
	aIr = m.G1
	aIs = *(*int32)(unsafe.Add(a, uint32(aIr)+uint32(_consts[44])))
	ec = Fn3143(m, aIs)
	a = m.M
	if ec == ad7 {
		goto ds
	}
	aIt = m.G1
	ad8 = *(*int32)(unsafe.Add(a, uint32(aIt)+uint32(_consts[45])))
	aIu = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	ad9 = *(*int32)(unsafe.Add(a, uint32(aIu)+72))
	if ad9 == 0 {
		goto ni
	}
	aIv = m.T0[ad9].(func(*base.Module, int32, int32) int32)(m, ec, ad8)
	a = m.M
	c3 = aIv
nj:
	if c3 != 0 {
		goto nk
	}
	aea = 0
	yr = 1357
	ys = aea
	yt = aea
	yu = ec
	goto bm
nl:
	adP = 0
	adQ = Fn3343(m, e, ip)
	a = m.M
	if adP <= adQ {
		goto nm
	}
	x8 = 0
	eJ = e
	eK = adO
	eL = x8
	eM = x8
	eN = x8
	eO = ip
	eP = adP
	eQ = g
	goto u
bq:
	f8 = x7
	f9 = 0
	goto x
m9:
	xM = 0
	aHe = *(*int32)(unsafe.Add(a, uint32(c)+12))
	acs = Fn3355(m, d, aHe)
	a = m.M
	if xM <= acs {
		goto nn
	}
	bw = 1323
	bx = xM
	goto k
m6:
	Dn = m.G1
	asg = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[15])))
	rH = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[40])))
	ash = *(*int32)(unsafe.Add(a, uint32(rH)+12))
	i4 = m.Env.X_PyDict_GetItem_KnownHash(m, asg, rH, ash)
	a = m.M
	if i4 == 0 {
		goto no
	}
	Do = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < Do {
		eV = i4
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(i4))) = Do + 1
	eV = i4
du:
	Dr = 0
	Ds = Fn3343(m, f, eV)
	a = m.M
	if Dr <= Ds {
		goto np
	}
	rI = 0
	Bv = e
	Bw = 1369
	Bx = rI
	By = rI
	Bz = rI
	BA = eV
	BB = Dr
	BC = g
	goto a7
m8:
	ase = m.G22
	if Dk == ase {
		aPe = *(*float64)(unsafe.Add(a, uint32(d)+8))
		xK = base.F64_eq(aPe, float64(0))
		goto dg
	}
	Dl = 0
	asf = m.Env.PyObject_RichCompare(m, d, Dj, int32(2))
	a = m.M
	Dm = Fn3284(m, asf)
	a = m.M
	if Dl <= Dm {
		xK = Dm
		goto dg
	}
	bw = 1295
	bx = Dl
	goto k
dv:
	f8 = 1369
	f9 = 0
	goto x
no:
	Dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dp == 0 {
		goto nq
	}
	asi = m.G17
	asj = *(*int32)(unsafe.Add(a, uint32(asi)))
	ask = m.Env.PyErr_GivenExceptionMatches(m, Dp, asj)
	a = m.M
	if ask == 0 {
		goto dv
	}
	m.Env.PyErr_Clear(m)
	a = m.M
nq:
	Dq = Fn3164(m, rH)
	a = m.M
	if Dq == 0 {
		goto dv
	}
	eV = Dq
	goto du
np:
	Dt = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < Dt {
		goto dw
	}
	Du = Dt + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = Du
	if Du != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
dw:
	if Ds == 0 {
		goto nr
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Dv = *(*int32)(unsafe.Add(a, uint32(m6)))
	if 1073741823 < Dv {
		goto ns
	}
	*(*int32)(unsafe.Add(a, uint32(m6))) = Dv + 1
ns:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m6
	asl = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = asl
	asm = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = asm
	Dw = m.G1
	asn = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = asn
	aso = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[47])))
	b0 = m.Env.PyObject_VectorcallMethod(m, aso, b+48, int32(-2147483644), int32(0))
	a = m.M
	Fn3129(m, m6)
	a = m.M
	if b0 != 0 {
		goto nt
	}
	aI = 1370
	goto f
br:
	be = xk
	bf = r
	bg = pw
	bh = p
	bi = i
	bj = s
	bk = q
	bl = n
	bm = o
	bn = k
	bo = l
	bp = t
	bq = u
	br = g
	bs = px
	bt = e
	goto j
dx:
	E = f
	F = r
	G = acc
	C = b
	H = c
	I = e
	J = p
	K = ab0
	L = ab1
	v = ab2
	w = ab3
	x = ab4
	y = ab5
	z = ab6
	A = ab7
	N = s
	O = q
	P = n
	Q = o
	R = ab8
	S = ab9
	T = aca
	U = acb
	V = t
	W = u
	X = 0
	Y = g
	Z = B
	aa = D
	ab = h
	goto a
dy:
	aaG = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < aaG {
		goto dz
	}
	aaH = aaG + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = aaH
	if aaH != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
dz:
	if aaF == 0 {
		goto nu
	}
	pt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aaI = *(*int32)(unsafe.Add(a, uint32(pt)))
	if 1073741823 < aaI {
		goto nv
	}
	*(*int32)(unsafe.Add(a, uint32(pt))) = aaI + 1
nv:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pt
	aaJ = m.G1
	aF9 = *(*int32)(unsafe.Add(a, uint32(aaJ)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF9
	pu = 0
	aGa = *(*int32)(unsafe.Add(a, uint32(aaJ)+uint32(_consts[42])))
	pv = m.Env.PyObject_VectorcallMethod(m, aGa, b+48, int32(-2147483646), pu)
	a = m.M
	Fn3129(m, pt)
	a = m.M
	if pv != 0 {
		goto nw
	}
	f8 = 1372
	f9 = pu
	goto x
nr:
	Dy = 1403
	ast = m.G1
	asu = *(*int32)(unsafe.Add(a, uint32(ast)+uint32(_consts[49])))
	gH = Fn3143(m, asu)
	a = m.M
	if gH == 0 {
		x7 = Dy
		goto bq
	}
	Dz = Fn3343(m, f, gH)
	a = m.M
	if 0 <= Dz {
		goto nx
	}
	rK = 0
	aA = Dy
	aB = rK
	aC = rK
	aD = rK
	aE = gH
	goto e
nt:
	asp = m.G23
	if b0 == asp {
		goto dA
	}
	asq = m.G24
	if b0 == asq {
		goto dA
	}
	asr = m.G5
	if b0 != asr {
		goto ny
	}
dA:
	ass = m.G23
	aaF = base.B2i32(b0 == ass)
	goto dy
ny:
	Dx = m.Env.PyObject_IsTrue(m, b0)
	a = m.M
	if 0 <= Dx {
		aaF = Dx
		goto dy
	}
	rJ = 0
	aA = 1370
	aB = rJ
	aC = rJ
	aD = rJ
	aE = b0
	goto e
nx:
	DA = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < DA {
		goto dB
	}
	DB = DA + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = DB
	if DB != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
dB:
	if Dz == 0 {
		goto nz
	}
	rL = 1407
	asv = m.G1
	asw = *(*int32)(unsafe.Add(a, uint32(asv)+uint32(_consts[31])))
	gI = Fn3143(m, asw)
	a = m.M
	if gI == 0 {
		x7 = rL
		goto bq
	}
	DC = Fn3343(m, e, gI)
	a = m.M
	if 0 <= DC {
		goto nA
	}
	rM = 0
	aA = rL
	aB = rM
	aC = rM
	aD = rM
	aE = gI
	goto e
bs:
	be = rS
	bf = r
	bg = d
	bh = p
	bi = i
	bj = s
	bk = q
	bl = n
	bm = o
	bn = k
	bo = l
	bp = t
	bq = u
	br = g
	bs = h
	bt = e
	goto j
J:
	ps = 0
	Bv = e
	Bw = ic
	Bx = ps
	By = ps
	Bz = ps
	BA = ps
	BB = id
	BC = g
	goto a7
dC:
	d7 = 0
	E = f
	F = r
	G = d
	C = b
	H = c
	I = e
	J = p
	K = aaC
	L = aaD
	v = d7
	w = d7
	x = d7
	y = d7
	z = aaE
	A = d7
	N = s
	O = q
	P = n
	Q = o
	R = d7
	S = d7
	T = k
	U = ax
	V = t
	W = u
	X = d7
	Y = g
	Z = B
	aa = D
	ab = h
	goto a
dD:
	E = f
	F = r
	G = d
	C = b
	H = c
	I = e
	J = p
	K = aas
	L = a0
	v = aat
	w = aau
	x = aav
	y = aaw
	z = aax
	A = aay
	N = s
	O = q
	P = n
	Q = o
	R = aaz
	S = aaA
	T = aaB
	U = ax
	V = t
	W = u
	X = 0
	Y = g
	Z = B
	aa = D
	ab = h
	goto a
dE:
	pr = 0
	aas = aan
	aat = aao
	aau = aap
	aav = aaq
	aaw = aar
	aax = pr
	aay = pr
	aaz = pr
	aaA = pr
	aaB = k
	goto dD
at:
	pq = 0
	aan = 1420
	aao = pq
	aap = pq
	aaq = pq
	aar = pq
	goto dE
bt:
	aas = w9
	aat = xa
	aau = xb
	aav = xc
	aaw = xd
	aax = xe
	aay = xf
	aaz = xg
	aaA = xh
	aaB = az
	goto dD
dF:
	w8 = 0
	w9 = aah
	xa = aai
	xb = aaj
	xc = aak
	xd = aal
	xe = aam
	xf = w8
	xg = w8
	xh = w8
	goto bt
dG:
	aah = aac
	aai = aad
	aaj = aae
	aak = aaf
	aal = aag
	aam = 0
	goto dF
bu:
	aac = w4
	aad = w5
	aae = w6
	aaf = w7
	aag = 0
	goto dG
bv:
	w3 = 0
	w4 = w2
	w5 = w3
	w6 = w3
	w7 = w3
	goto bu
dH:
	XT = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < XT {
		goto dI
	}
	XU = XT + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = XU
	if XU != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
dI:
	if XS == 0 {
		goto nB
	}
	h6 = Fn3396(m, az)
	a = m.M
	if h6 != 0 {
		goto nC
	}
	w2 = 1424
	goto bv
nz:
	atd = m.G1
	ate = *(*int32)(unsafe.Add(a, uint32(atd)+uint32(_consts[50])))
	r1 = Fn3143(m, ate)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r1
	Eh = 1448
	if r1 != 0 {
		goto nD
	}
	ic = Eh
	id = 0
	goto J
nA:
	DD = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < DD {
		goto dJ
	}
	DE = DD + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = DE
	if DE != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
dJ:
	if DC == 0 {
		goto dK
	}
	asx = m.G1
	asy = *(*int32)(unsafe.Add(a, uint32(asx)+uint32(_consts[8])))
	DF = 0
	DG = Fn3312(m, d, asy, DF)
	a = m.M
	if DG < DF {
		aI = rL
		goto f
	}
	if DG == 0 {
		goto dK
	}
	asz = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(asz)+uint32(_consts[51])))
	rN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	asA = *(*int32)(unsafe.Add(a, uint32(rN)+4))
	DI = *(*int32)(unsafe.Add(a, uint32(asA)+72))
	if DI == 0 {
		goto nE
	}
	asB = m.T0[DI].(func(*base.Module, int32, int32) int32)(m, rN, DH)
	a = m.M
	cJ = asB
nF:
	if cJ != 0 {
		goto nG
	}
	aI = 1408
	goto f
dK:
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = m9
	DX = *(*int32)(unsafe.Add(a, uint32(m9)))
	if 1073741823 < DX {
		DY = m9
		goto nH
	}
	*(*int32)(unsafe.Add(a, uint32(m9))) = DX + 1
	asP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	DY = asP
nH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = DY
	asQ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = asQ
	asR = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = asR
	DZ = m.G1
	asS = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = asS
	rU = 0
	asT = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[43])))
	ax = m.Env.PyObject_VectorcallMethod(m, asT, b+48, int32(-2147483644), rU)
	a = m.M
	asU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3129(m, asU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rU
	if ax != 0 {
		goto nI
	}
	ic = 1415
	id = rU
	goto J
nE:
	asC = m.Env.PyObject_GetAttr(m, rN, DH)
	a = m.M
	cJ = asC
	goto nF
nG:
	asD = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(asD)+uint32(_consts[53])))
	asE = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	DK = *(*int32)(unsafe.Add(a, uint32(asE)+72))
	if DK == 0 {
		goto nJ
	}
	asF = m.T0[DK].(func(*base.Module, int32, int32) int32)(m, cJ, DJ)
	a = m.M
	rO = asF
nK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rO
	if rO != 0 {
		goto nL
	}
	rP = 0
	aA = 1408
	aB = rP
	aC = rP
	aD = rP
	aE = cJ
	goto e
nJ:
	asG = m.Env.PyObject_GetAttr(m, cJ, DJ)
	a = m.M
	rO = asG
	goto nK
nL:
	DL = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < DL {
		goto dL
	}
	DM = DL + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = DM
	if DM != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
dL:
	asH = m.G1
	m7 = 0
	asI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	asJ = *(*int32)(unsafe.Add(a, uint32(asH)+uint32(_consts[54])))
	m8 = Fn3199(m, asI, asJ, m7)
	a = m.M
	if m8 == 0 {
		rQ = 0
		aA = 1408
		aB = rQ
		aC = rQ
		aD = rQ
		aE = m7
		goto e
	}
	rR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	DN = *(*int32)(unsafe.Add(a, uint32(rR)))
	if 1073741823 < DN {
		goto dM
	}
	DO = DN + -1
	*(*int32)(unsafe.Add(a, uint32(rR))) = DO
	if DO != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, rR)
	a = m.M
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	DP = *(*int32)(unsafe.Add(a, uint32(m8)))
	if 1073741823 < DP {
		goto dN
	}
	DQ = DP + -1
	*(*int32)(unsafe.Add(a, uint32(m8))) = DQ
	if DQ != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, m8)
	a = m.M
dN:
	asK = m.G1
	asL = *(*int32)(unsafe.Add(a, uint32(asK)+uint32(_consts[55])))
	rS = Fn3143(m, asL)
	a = m.M
	if rS == 0 {
		f8 = 1409
		f9 = m7
		goto x
	}
	DR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < DR {
		goto dO
	}
	DS = DR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = DS
	if DS != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
dO:
	asM = m.G1
	asN = *(*int32)(unsafe.Add(a, uint32(j)))
	asO = *(*int32)(unsafe.Add(a, uint32(asM)+uint32(_consts[27])))
	DT = 1
	DU = Fn3285(m, asN, asO, DT, DT)
	a = m.M
	if DU == 0 {
		dp = 0
		E = rS
		F = r
		G = d
		C = b
		H = c
		I = e
		J = p
		K = 1410
		L = i
		v = dp
		w = dp
		x = dp
		y = m7
		z = dp
		A = dp
		N = s
		O = q
		P = n
		Q = o
		R = dp
		S = dp
		T = k
		U = l
		V = t
		W = u
		X = dp
		Y = g
		Z = B
		aa = D
		ab = h
		goto a
	}
	rT = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = DU
	DV = *(*int32)(unsafe.Add(a, uint32(rT)))
	if 1073741823 < DV {
		goto bs
	}
	DW = DV + -1
	*(*int32)(unsafe.Add(a, uint32(rT))) = DW
	if DW != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, rT)
	a = m.M
	goto bs
nI:
	Fn3129(m, l)
	a = m.M
	D0 = 0
	asV = m.G1
	asW = *(*int32)(unsafe.Add(a, uint32(asV)+uint32(_consts[56])))
	D1 = Fn3375(m, ax, asW)
	a = m.M
	if !(D0 <= D1) {
		aaC = 1416
		aaD = i
		aaE = D0
		goto dC
	}
	if D1 == 0 {
		goto nM
	}
	D2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < D2 {
		a0 = ax
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = D2 + 1
	a0 = ax
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	Fn3129(m, i)
	a = m.M
	asY = m.G1
	asZ = *(*int32)(unsafe.Add(a, uint32(asY)+uint32(_consts[56])))
	D4 = Fn3312(m, ax, asZ, -1)
	a = m.M
	if D4 < 0 {
		goto at
	}
	as0 = *(*int32)(unsafe.Add(a, uint32(j)))
	i5 = Fn3360(m, a0, as0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i5
	if D4 == 0 {
		goto nN
	}
	if i5 == 0 {
		goto at
	}
	dq = i5
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	nb = Fn3389(m, D, dq)
	a = m.M
	if nb != 0 {
		goto nO
	}
	rX = 0
	aan = 1420
	aao = rX
	aap = rX
	aaq = rX
	aar = dq
	goto dE
nM:
	rV = *(*int32)(unsafe.Add(a, uint32(ac)))
	D3 = *(*int32)(unsafe.Add(a, uint32(rV)))
	if 1073741823 < D3 {
		a0 = rV
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(rV))) = D3 + 1
	asX = *(*int32)(unsafe.Add(a, uint32(ac)))
	a0 = asX
	goto bw
nN:
	if i5 == 0 {
		goto at
	}
	as1 = m.G1
	as2 = *(*int32)(unsafe.Add(a, uint32(as1)+uint32(_consts[27])))
	D5 = 0
	na = Fn3285(m, i5, as2, 1, D5)
	a = m.M
	if na == D5 {
		goto at
	}
	rW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	D6 = *(*int32)(unsafe.Add(a, uint32(rW)))
	if 1073741823 < D6 {
		dq = na
		goto bx
	}
	D7 = D6 + -1
	*(*int32)(unsafe.Add(a, uint32(rW))) = D7
	if D7 != 0 {
		dq = na
		goto bx
	}
	m.Env.X_Py_Dealloc(m, rW)
	a = m.M
	dq = na
	goto bx
nO:
	D8 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < D8 {
		goto dP
	}
	D9 = D8 + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = D9
	if D9 != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
dP:
	Ea = *(*int32)(unsafe.Add(a, uint32(nb)))
	if 1073741823 < Ea {
		goto dQ
	}
	Eb = Ea + -1
	*(*int32)(unsafe.Add(a, uint32(nb))) = Eb
	if Eb != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, nb)
	a = m.M
dQ:
	eW = 0
	as3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = Fn3286(m, as3, eW, eW, j, b+88, eW, eW, eW)
	a = m.M
	if az == 0 {
		aaC = 1422
		aaD = a0
		aaE = eW
		goto dC
	}
	Fn3129(m, k)
	a = m.M
	Ec = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < Ec {
		goto nP
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = Ec + 1
nP:
	as4 = m.G1
	as5 = *(*int32)(unsafe.Add(a, uint32(as4)+uint32(_consts[57])))
	rY = Fn3143(m, as5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rY
	if rY == 0 {
		rZ = 0
		aah = 1423
		aai = rZ
		aaj = rZ
		aak = rZ
		aal = az
		aam = eW
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rY
	as6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as6
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	as7 = m.G1
	as8 = *(*int32)(unsafe.Add(a, uint32(as7)+uint32(_consts[58])))
	b1 = m.Env.PyObject_VectorcallMethod(m, as8, b+48, int32(-2147483645), int32(0))
	a = m.M
	Fn3129(m, az)
	a = m.M
	r0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Ed = *(*int32)(unsafe.Add(a, uint32(r0)))
	if 1073741823 < Ed {
		goto dR
	}
	Ee = Ed + -1
	*(*int32)(unsafe.Add(a, uint32(r0))) = Ee
	if Ee != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, r0)
	a = m.M
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if b1 == 0 {
		w2 = 1423
		goto bv
	}
	as9 = m.G23
	if b1 == as9 {
		goto dS
	}
	ata = m.G24
	if b1 == ata {
		goto dS
	}
	atb = m.G5
	if b1 != atb {
		goto nQ
	}
dS:
	atc = m.G23
	XS = base.B2i32(b1 == atc)
	goto dH
nQ:
	Ef = m.Env.PyObject_IsTrue(m, b1)
	a = m.M
	if 0 <= Ef {
		XS = Ef
		goto dH
	}
	Eg = 0
	w4 = 1423
	w5 = Eg
	w6 = Eg
	w7 = b1
	goto bu
nD:
	Ei = Fn3343(m, f, r1)
	a = m.M
	if Ei < 0 {
		aI = Eh
		goto f
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Ej = *(*int32)(unsafe.Add(a, uint32(r2)))
	if 1073741823 < Ej {
		goto dT
	}
	Ek = Ej + -1
	*(*int32)(unsafe.Add(a, uint32(r2))) = Ek
	if Ek != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, r2)
	a = m.M
dT:
	El = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = El
	if Ei == El {
		goto nR
	}
	atf = m.G1
	atg = *(*int32)(unsafe.Add(a, uint32(atf)+uint32(_consts[59])))
	r3 = Fn3143(m, atg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r3
	if r3 == 0 {
		goto dU
	}
	Em = Fn3343(m, e, r3)
	a = m.M
	if Em < 0 {
		goto dU
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	En = *(*int32)(unsafe.Add(a, uint32(r4)))
	if 1073741823 < En {
		goto dV
	}
	Eo = En + -1
	*(*int32)(unsafe.Add(a, uint32(r4))) = Eo
	if Eo != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, r4)
	a = m.M
dV:
	Ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ep
	if Em == Ep {
		goto nS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	Eq = 0
	i6 = Fn3151(m, D, m4, -2147483648, Eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i6
	if i6 != 0 {
		goto nT
	}
	ic = 1451
	id = Eq
	goto J
dU:
	aI = 1450
	goto f
dW:
	aI = 1456
	goto f
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ir = i
	is = n
	it = o
	iu = kd
	goto I
nR:
	atx = m.G1
	aty = *(*int32)(unsafe.Add(a, uint32(atx)+uint32(_consts[60])))
	sb = Fn3143(m, aty)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sb
	if sb == 0 {
		goto dX
	}
	EI = Fn3343(m, f, sb)
	a = m.M
	if EI < 0 {
		goto dX
	}
	sc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	EJ = *(*int32)(unsafe.Add(a, uint32(sc)))
	if 1073741823 < EJ {
		goto dY
	}
	EK = EJ + -1
	*(*int32)(unsafe.Add(a, uint32(sc))) = EK
	if EK != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, sc)
	a = m.M
dY:
	EL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = EL
	if EI == EL {
		goto nU
	}
	ne = *(*int32)(unsafe.Add(a, uint32(c)+20))
	EM = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < EM {
		goto nV
	}
	*(*int32)(unsafe.Add(a, uint32(ne))) = EM + 1
nV:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ne
	atz = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = atz
	atA = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = atA
	EN = m.G1
	atB = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = atB
	EO = 0
	atC = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[43])))
	atD = m.Env.PyObject_VectorcallMethod(m, atC, b+48, int32(-2147483644), EO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = atD
	Fn3129(m, ne)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aG != 0 {
		goto nW
	}
	ic = 1465
	id = EO
	goto J
nS:
	atk = m.G1
	Ex = *(*int32)(unsafe.Add(a, uint32(atk)+uint32(_consts[51])))
	r7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	atl = *(*int32)(unsafe.Add(a, uint32(r7)+4))
	Ey = *(*int32)(unsafe.Add(a, uint32(atl)+72))
	if Ey == 0 {
		goto nX
	}
	atm = m.T0[Ey].(func(*base.Module, int32, int32) int32)(m, r7, Ex)
	a = m.M
	nc = atm
nY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nc
	if nc == 0 {
		goto dW
	}
	ato = m.G1
	atp = *(*int32)(unsafe.Add(a, uint32(ato)+uint32(_consts[62])))
	atq = *(*int32)(unsafe.Add(a, uint32(j)))
	atr = m.Env.PyObject_SetItem(m, nc, atp, atq)
	a = m.M
	if atr < 0 {
		goto dW
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Ez = *(*int32)(unsafe.Add(a, uint32(r8)))
	if 1073741823 < Ez {
		goto dZ
	}
	EA = Ez + -1
	*(*int32)(unsafe.Add(a, uint32(r8))) = EA
	if EA != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, r8)
	a = m.M
dZ:
	EB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = EB
	ats = m.G1
	att = *(*int32)(unsafe.Add(a, uint32(ats)+uint32(_consts[60])))
	gJ = Fn3143(m, att)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gJ
	if gJ != 0 {
		goto nZ
	}
	ic = 1459
	id = EB
	goto J
nT:
	Er = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < Er {
		goto d0
	}
	Es = Er + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = Es
	if Es != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
d0:
	Et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Et
	ath = m.G1
	ati = *(*int32)(unsafe.Add(a, uint32(j)))
	atj = *(*int32)(unsafe.Add(a, uint32(ath)+uint32(_consts[27])))
	Eu = 1
	r5 = Fn3285(m, ati, atj, Eu, Eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r5
	if r5 == 0 {
		ic = 1452
		id = Et
		goto J
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r5
	Ev = *(*int32)(unsafe.Add(a, uint32(r6)))
	if 1073741823 < Ev {
		goto d1
	}
	Ew = Ev + -1
	*(*int32)(unsafe.Add(a, uint32(r6))) = Ew
	if Ew != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, r6)
	a = m.M
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	be = f
	bf = r
	bg = d
	bh = p
	bi = i
	bj = s
	bk = q
	bl = n
	bm = o
	bn = k
	bo = l
	bp = t
	bq = u
	br = g
	bs = h
	bt = e
	goto j
nX:
	atn = m.Env.PyObject_GetAttr(m, r7, Ex)
	a = m.M
	nc = atn
	goto nY
nZ:
	EC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < EC {
		goto d2
	}
	ED = EC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ED
	if ED != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d2:
	EE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = EE
	atu = m.G1
	atv = *(*int32)(unsafe.Add(a, uint32(j)))
	atw = *(*int32)(unsafe.Add(a, uint32(atu)+uint32(_consts[27])))
	EF = 1
	r9 = Fn3374(m, atv, atw, EF, EF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r9
	if r9 == 0 {
		nd = 0
		alN = 1460
		alO = nd
		alP = nd
		alQ = nd
		alR = nd
		alS = EE
		alT = gJ
		goto cP
	}
	sa = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r9
	EG = *(*int32)(unsafe.Add(a, uint32(sa)))
	if 1073741823 < EG {
		kd = gJ
		goto ae
	}
	EH = EG + -1
	*(*int32)(unsafe.Add(a, uint32(sa))) = EH
	if EH != 0 {
		kd = gJ
		goto ae
	}
	m.Env.X_Py_Dealloc(m, sa)
	a = m.M
	kd = gJ
	goto ae
dX:
	aI = 1462
	goto f
d3:
	gs = e
	gt = XJ
	gu = XK
	gv = XL
	gw = XM
	gx = XN
	gy = XO
	gz = XP
	gA = XQ
	gB = s
	gC = q
	gD = XR
	gE = aG
	gF = 0
	gG = g
	goto v
d4:
	kc = 0
	XJ = XG
	XK = XH
	XL = kc
	XM = kc
	XN = kc
	XO = kc
	XP = XI
	XQ = kc
	XR = n
	goto d3
d5:
	lb = Xy
	lc = a1
	ld = Xz
	le = XA
	lf = XB
	lg = XC
	lh = XD
	li = XE
	lj = q
	lk = XF
	ll = aG
	goto Z
d6:
	h5 = 0
	Xy = 1467
	Xz = h5
	XA = h5
	XB = h5
	XC = h5
	XD = h5
	XE = h5
	XF = n
	goto d5
n0:
	WU = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < WU {
		goto d7
	}
	WV = WU + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = WV
	if WV != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
d7:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+84))
	WW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = WW
	aEW = m.G1
	WX = *(*int32)(unsafe.Add(a, uint32(aEW)+uint32(_consts[63])))
	wq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aEX = *(*int32)(unsafe.Add(a, uint32(wq)+4))
	WY = *(*int32)(unsafe.Add(a, uint32(aEX)+72))
	if WY == WW {
		goto n1
	}
	aEY = m.T0[WY].(func(*base.Module, int32, int32) int32)(m, wq, WX)
	a = m.M
	bN = aEY
n2:
	WZ = 1471
	if bN != 0 {
		goto n3
	}
	h2 = 0
	cp = e
	cq = WZ
	cr = a1
	cs = h2
	ct = h2
	cu = h2
	cv = h2
	cw = h2
	cx = h2
	cy = aH
	cz = aG
	cA = ka
	cB = g
	goto n
d8:
	qX = WO
	qY = a1
	qZ = WP
	q0 = WQ
	q1 = WR
	q2 = WS
	q3 = WT
	q4 = 0
	q5 = aH
	q6 = aG
	goto ap
by:
	aEU = m.G1
	aEV = *(*int32)(unsafe.Add(a, uint32(aEU)+uint32(_consts[64])))
	WN = m.Env.PyUnicode_Concat(m, aEV, fK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = WN
	if WN != 0 {
		goto n0
	}
	wp = 0
	WO = 1470
	WP = wp
	WQ = wp
	WR = wp
	WS = fK
	WT = nh
	goto d8
K:
	o3 = 0
	WO = h0
	WP = o3
	WQ = o3
	WR = o3
	WS = o3
	WT = h1
	goto d8
d9:
	Xy = WH
	Xz = WI
	XA = WJ
	XB = WK
	XC = WL
	XD = WM
	XE = 0
	XF = aH
	goto d5
ea:
	o2 = 0
	WH = WF
	WI = o2
	WJ = o2
	WK = o2
	WL = o2
	WM = WG
	goto d9
eb:
	WH = WA
	WI = WB
	WJ = WC
	WK = WD
	WL = WE
	WM = 0
	goto d9
ec:
	Wp = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < Wp {
		goto ed
	}
	Wq = Wp + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = Wq
	if Wq != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ed:
	if Wo == 0 {
		goto n4
	}
	aEN = m.G1
	aEO = *(*int32)(unsafe.Add(a, uint32(j)))
	aEP = *(*int32)(unsafe.Add(a, uint32(aEN)+uint32(_consts[27])))
	Wr = 1
	Ws = Fn3285(m, aEO, aEP, Wr, Wr)
	a = m.M
	if Ws != 0 {
		goto n5
	}
	h0 = 1480
	h1 = gK
	goto K
ee:
	aJ = p
	aK = Wl
	aL = s
	aM = q
	aN = Wm
	aO = Wn
	aP = k
	aQ = l
	aR = t
	aS = u
	aT = h
	aU = e
	aV = g
	aW = f
	aX = d
	goto g
bz:
	Wl = a1
	Wm = aH
	Wn = aG
	goto ee
nU:
	auq = m.G1
	aur = *(*int32)(unsafe.Add(a, uint32(auq)+uint32(_consts[65])))
	gL = Fn3143(m, aur)
	a = m.M
	if gL != 0 {
		goto n6
	}
	aI = 1487
	goto f
nW:
	Fn3129(m, o)
	a = m.M
	sd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sd
	atE = m.G1
	atF = *(*int32)(unsafe.Add(a, uint32(atE)+uint32(_consts[56])))
	EP = Fn3375(m, aG, atF)
	a = m.M
	if !(sd <= EP) {
		XG = 1466
		XH = i
		XI = sd
		goto d4
	}
	if EP == 0 {
		goto n7
	}
	EQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < EQ {
		a1 = aG
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = EQ + 1
	a1 = aG
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	Fn3129(m, i)
	a = m.M
	ES = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ES
	atH = *(*int32)(unsafe.Add(a, uint32(j)))
	sf = Fn3360(m, a1, atH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sf
	if sf == ES {
		goto d6
	}
	nf = Fn3389(m, D, sf)
	a = m.M
	if nf == 0 {
		goto d6
	}
	sg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ET = *(*int32)(unsafe.Add(a, uint32(sg)))
	if 1073741823 < ET {
		goto ef
	}
	EU = ET + -1
	*(*int32)(unsafe.Add(a, uint32(sg))) = EU
	if EU != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, sg)
	a = m.M
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	EV = *(*int32)(unsafe.Add(a, uint32(nf)))
	if 1073741823 < EV {
		goto eg
	}
	EW = EV + -1
	*(*int32)(unsafe.Add(a, uint32(nf))) = EW
	if EW != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, nf)
	a = m.M
eg:
	ng = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ng
	EX = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < EX {
		EY = ng
		goto n8
	}
	*(*int32)(unsafe.Add(a, uint32(ng))) = EX + 1
	atI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	EY = atI
n8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = EY
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	atJ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = atJ
	EZ = m.G1
	atK = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = atK
	sh = 0
	atL = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[43])))
	aH = m.Env.PyObject_VectorcallMethod(m, atL, b+48, int32(-2147483644), sh)
	a = m.M
	atM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3129(m, atM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sh
	if aH != 0 {
		goto n9
	}
	XG = 1468
	XH = a1
	XI = sh
	goto d4
n7:
	se = *(*int32)(unsafe.Add(a, uint32(ac)))
	ER = *(*int32)(unsafe.Add(a, uint32(se)))
	if 1073741823 < ER {
		a1 = se
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(se))) = ER + 1
	atG = *(*int32)(unsafe.Add(a, uint32(ac)))
	a1 = atG
	goto bA
n9:
	Fn3129(m, n)
	a = m.M
	nh = 0
	atN = m.G1
	atO = *(*int32)(unsafe.Add(a, uint32(atN)+uint32(_consts[56])))
	E0 = Fn3375(m, aH, atO)
	a = m.M
	if !(nh <= E0) {
		i7 = 0
		XJ = 1469
		XK = a1
		XL = i7
		XM = i7
		XN = i7
		XO = i7
		XP = nh
		XQ = i7
		XR = aH
		goto d3
	}
	if E0 == 0 {
		goto oa
	}
	si = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	atP = m.G11
	if si != atP {
		goto ob
	}
	E1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < E1 {
		fK = aH
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = E1 + 1
	fK = aH
	goto by
oa:
	sj = 0
	at1 = m.G1
	at2 = *(*int32)(unsafe.Add(a, uint32(at1)+uint32(_consts[56])))
	E2 = Fn3375(m, aG, at2)
	a = m.M
	if sj <= E2 {
		goto oc
	}
	h0 = 1473
	h1 = sj
	goto K
ob:
	atQ = m.G25
	if si != atQ {
		goto od
	}
	atR = m.G25
	atS = *(*int32)(unsafe.Add(a, uint32(atR)+44))
	atT = m.T0[atS].(func(*base.Module, int32) int32)(m, aH)
	a = m.M
	ni = atT
eh:
	if ni != 0 {
		fK = ni
		goto by
	}
	h0 = 1470
	h1 = nh
	goto K
od:
	atU = m.G22
	if si == atU {
		atV = m.G22
		atW = *(*int32)(unsafe.Add(a, uint32(atV)+44))
		atX = m.T0[atW].(func(*base.Module, int32) int32)(m, aH)
		a = m.M
		ni = atX
		goto eh
	}
	atY = m.G1
	atZ = *(*int32)(unsafe.Add(a, uint32(atY)+uint32(_consts[67])))
	at0 = m.Env.PyObject_Format(m, aH, atZ)
	a = m.M
	ni = at0
	goto eh
oc:
	if E2 == 0 {
		goto oe
	}
	E3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < E3 {
		goto of
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = E3 + 1
of:
	sk = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	E4 = *(*int32)(unsafe.Add(a, uint32(sk)))
	if 1073741823 < E4 {
		goto ei
	}
	E5 = E4 + -1
	*(*int32)(unsafe.Add(a, uint32(sk))) = E5
	if E5 != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, sk)
	a = m.M
ei:
	sl = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sl
	if sl != 0 {
		goto og
	}
	WF = 1475
	WG = sj
	goto ea
oe:
	sv = *(*int32)(unsafe.Add(a, uint32(ac)))
	Fr = *(*int32)(unsafe.Add(a, uint32(sv)))
	if 1073741823 < Fr {
		Fs = sv
		goto oh
	}
	*(*int32)(unsafe.Add(a, uint32(sv))) = Fr + 1
	aup = *(*int32)(unsafe.Add(a, uint32(ac)))
	Fs = aup
oh:
	sw = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Fs
	Ft = *(*int32)(unsafe.Add(a, uint32(sw)))
	if 1073741823 < Ft {
		goto bz
	}
	Fu = Ft + -1
	*(*int32)(unsafe.Add(a, uint32(sw))) = Fu
	if Fu != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, sw)
	a = m.M
	goto bz
og:
	at3 = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(at3)+uint32(_consts[62])))
	E6 = *(*int32)(unsafe.Add(a, uint32(sm)))
	if 1073741823 < E6 {
		sn = sl
		E7 = sm
		goto oi
	}
	*(*int32)(unsafe.Add(a, uint32(sm))) = E6 + 1
	at4 = m.G1
	at5 = *(*int32)(unsafe.Add(a, uint32(at4)+uint32(_consts[62])))
	at6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	sn = at6
	E7 = at5
oi:
	*(*int32)(unsafe.Add(a, uint32(sn)+16)) = E7
	so = *(*int32)(unsafe.Add(a, uint32(j)))
	E8 = *(*int32)(unsafe.Add(a, uint32(so)))
	if 1073741823 < E8 {
		sp = sn
		E9 = so
		goto oj
	}
	*(*int32)(unsafe.Add(a, uint32(so))) = E8 + 1
	at7 = *(*int32)(unsafe.Add(a, uint32(j)))
	at8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	sp = at8
	E9 = at7
oj:
	*(*int32)(unsafe.Add(a, uint32(sp)+20)) = E9
	nj = Fn3199(m, B, sp, 0)
	a = m.M
	if nj == 0 {
		nk = 0
		WA = 1475
		WB = nk
		WC = nk
		WD = nk
		WE = nk
		goto eb
	}
	sq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fa = *(*int32)(unsafe.Add(a, uint32(sq)))
	if 1073741823 < Fa {
		goto ej
	}
	Fb = Fa + -1
	*(*int32)(unsafe.Add(a, uint32(sq))) = Fb
	if Fb != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, sq)
	a = m.M
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	Fc = *(*int32)(unsafe.Add(a, uint32(nj)))
	if 1073741823 < Fc {
		goto ek
	}
	Fd = Fc + -1
	*(*int32)(unsafe.Add(a, uint32(nj))) = Fd
	if Fd != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, nj)
	a = m.M
ek:
	nl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nl
	Fe = *(*int32)(unsafe.Add(a, uint32(nl)))
	if 1073741823 < Fe {
		Ff = nl
		goto ok
	}
	*(*int32)(unsafe.Add(a, uint32(nl))) = Fe + 1
	at9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Ff = at9
ok:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ff
	Fg = m.G1
	aua = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aua
	sr = 0
	aub = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[42])))
	nm = m.Env.PyObject_VectorcallMethod(m, aub, b+48, int32(-2147483646), sr)
	a = m.M
	auc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3129(m, auc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sr
	if nm == 0 {
		h0 = 1476
		h1 = sr
		goto K
	}
	Fh = *(*int32)(unsafe.Add(a, uint32(nm)))
	if 1073741823 < Fh {
		goto el
	}
	Fi = Fh + -1
	*(*int32)(unsafe.Add(a, uint32(nm))) = Fi
	if Fi != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, nm)
	a = m.M
el:
	aud = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(aud)+uint32(_consts[8])))
	Fj = *(*int32)(unsafe.Add(a, uint32(ss)))
	if 1073741823 < Fj {
		Fk = ss
		goto ol
	}
	*(*int32)(unsafe.Add(a, uint32(ss))) = Fj + 1
	aue = m.G1
	auf = *(*int32)(unsafe.Add(a, uint32(aue)+uint32(_consts[8])))
	Fk = auf
ol:
	st = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Fk
	Fl = *(*int32)(unsafe.Add(a, uint32(st)))
	if 1073741823 < Fl {
		goto em
	}
	Fm = Fl + -1
	*(*int32)(unsafe.Add(a, uint32(st))) = Fm
	if Fm != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, st)
	a = m.M
em:
	nn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nn
	Fn = *(*int32)(unsafe.Add(a, uint32(nn)))
	if 1073741823 < Fn {
		Fo = nn
		goto om
	}
	*(*int32)(unsafe.Add(a, uint32(nn))) = Fn + 1
	aug = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fo = aug
om:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Fo
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	auh = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = auh
	Fp = m.G1
	aui = *(*int32)(unsafe.Add(a, uint32(Fp)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aui
	gK = 0
	auj = *(*int32)(unsafe.Add(a, uint32(Fp)+uint32(_consts[47])))
	b2 = m.Env.PyObject_VectorcallMethod(m, auj, b+48, int32(-2147483644), gK)
	a = m.M
	auk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3129(m, auk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gK
	if b2 == 0 {
		WF = 1478
		WG = gK
		goto ea
	}
	aul = m.G23
	if b2 == aul {
		goto en
	}
	aum = m.G24
	if b2 == aum {
		goto en
	}
	aun = m.G5
	if b2 != aun {
		goto on
	}
en:
	auo = m.G23
	Wo = base.B2i32(b2 == auo)
	goto ec
on:
	Fq = m.Env.PyObject_IsTrue(m, b2)
	a = m.M
	if 0 <= Fq {
		Wo = Fq
		goto ec
	}
	su = 0
	WA = 1478
	WB = su
	WC = su
	WD = su
	WE = b2
	goto eb
n6:
	Fv = Fn3343(m, f, gL)
	a = m.M
	if !(0 <= Fv) {
		sx = 0
		aA = 1487
		aB = sx
		aC = sx
		aD = sx
		aE = gL
		goto e
	}
	Fw = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < Fw {
		goto eo
	}
	Fx = Fw + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = Fx
	if Fx != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
eo:
	if Fv == 0 {
		goto oo
	}
	Fy = 1489
	aus = m.G1
	aut = *(*int32)(unsafe.Add(a, uint32(aus)+uint32(_consts[32])))
	gM = Fn3143(m, aut)
	a = m.M
	if gM != 0 {
		goto op
	}
	i8 = 0
	Bp = Fy
	Bq = i8
	Br = i8
	Bs = i8
	Bt = i8
	Bu = i8
	goto a8
ep:
	aI = 1490
	goto f
oo:
	auR = m.G1
	auS = *(*int32)(unsafe.Add(a, uint32(auR)+uint32(_consts[55])))
	sF = Fn3143(m, auS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sF
	Gd = 1499
	if sF == 0 {
		wn = Gd
		goto bB
	}
	Ge = Fn3343(m, f, sF)
	a = m.M
	if Ge < 0 {
		aI = Gd
		goto f
	}
	sG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Gf = *(*int32)(unsafe.Add(a, uint32(sG)))
	if 1073741823 < Gf {
		goto eq
	}
	Gg = Gf + -1
	*(*int32)(unsafe.Add(a, uint32(sG))) = Gg
	if Gg != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, sG)
	a = m.M
eq:
	Gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Gh
	if Ge == Gh {
		goto oq
	}
	auT = m.G1
	auU = *(*int32)(unsafe.Add(a, uint32(auT)+uint32(_consts[32])))
	sH = Fn3143(m, auU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sH
	if sH != 0 {
		goto or
	}
	aI = 1503
	goto f
op:
	Fz = Fn3369(m, e, gM)
	a = m.M
	if !(0 <= Fz) {
		sy = 0
		aA = Fy
		aB = sy
		aC = sy
		aD = sy
		aE = gM
		goto e
	}
	FA = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < FA {
		goto er
	}
	FB = FA + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = FB
	if FB != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
er:
	if Fz == 0 {
		goto os
	}
	auu = m.G1
	no = m.Env.PyObject_Repr(m, e)
	a = m.M
	if no == 0 {
		goto ep
	}
	auv = *(*int32)(unsafe.Add(a, uint32(auu)+uint32(_consts[67])))
	auw = *(*int32)(unsafe.Add(a, uint32(no)+4))
	aux = m.G11
	if auw == aux {
		dr = no
		goto ot
	}
	FC = Fn3308(m, no, auv)
	a = m.M
	if FC == 0 {
		goto ep
	}
	dr = FC
ot:
	FD = m.G1
	auy = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = auy
	auz = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = auz
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dr
	auA = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	FE = *(*int32)(unsafe.Add(a, uint32(dr)+16))
	FF = Fn3309(m, b+48, 3, auA+51, FE<<25>>31+int32(uint32(FE)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = FF
	if FF != 0 {
		goto ou
	}
	sz = 0
	aA = 1490
	aB = sz
	aC = sz
	aD = sz
	aE = dr
	goto e
os:
	auP = m.G1
	auQ = *(*int32)(unsafe.Add(a, uint32(auP)+uint32(_consts[40])))
	jc = Fn3143(m, auQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jc
	if jc != 0 {
		goto ov
	}
	a7 = 1497
	a8 = 0
	goto i
ou:
	FG = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < FG {
		goto es
	}
	FH = FG + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = FH
	if FH != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
es:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	FI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = FI
	auB = m.G1
	FJ = *(*int32)(unsafe.Add(a, uint32(auB)+uint32(_consts[63])))
	sA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	auC = *(*int32)(unsafe.Add(a, uint32(sA)+4))
	FK = *(*int32)(unsafe.Add(a, uint32(auC)+72))
	if FK == FI {
		goto ow
	}
	auD = m.T0[FK].(func(*base.Module, int32, int32) int32)(m, sA, FJ)
	a = m.M
	bF = auD
ox:
	FL = 1491
	if bF != 0 {
		goto oy
	}
	i9 = 0
	aoT = e
	aoU = FL
	aoV = i9
	aoW = i9
	aoX = i9
	aoY = i9
	aoZ = i9
	ao0 = b3
	ao1 = g
	goto lH
ow:
	auE = m.Env.PyObject_GetAttr(m, sA, FJ)
	a = m.M
	bF = auE
	goto ox
oy:
	FM = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < FM {
		goto oz
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = FM + 1
oz:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b3
	auF = m.G1
	auG = *(*int32)(unsafe.Add(a, uint32(auF)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bF
	FN = m.Env.PyObject_VectorcallMethod(m, auG, b+36, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = FN
	FO = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < FO {
		ja = FN
		goto oA
	}
	sB = FO + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = sB
	if sB != 0 {
		FQ = sB
		goto oB
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	FP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < FP {
		goto et
	}
	FQ = FP
oB:
	FR = FQ + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = FR
	if FR != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
et:
	auH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ja = auH
oA:
	if ja == 0 {
		k7 = FL
		k8 = b3
		goto aa
	}
	FS = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < FS {
		goto eu
	}
	FT = FS + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = FT
	if FT != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
eu:
	FU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = FU
	gN = 1492
	auI = m.G1
	auJ = *(*int32)(unsafe.Add(a, uint32(auI)+uint32(_consts[35])))
	ds = Fn3143(m, auJ)
	a = m.M
	if ds == FU {
		k7 = gN
		k8 = b3
		goto aa
	}
	auK = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	auL = m.G28
	if auK == auL {
		goto oC
	}
	np = 0
	FZ = -2147483647
	gO = ds
	F0 = dm
oD:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = np
	auM = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = auM
	auN = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(auN)+uint32(_consts[36])))
	if eX != 0 {
		goto oE
	}
	qG = gN
	qH = np
	qI = gO
	qJ = b3
	goto aq
oC:
	sC = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	sD = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	FV = *(*int32)(unsafe.Add(a, uint32(sD)))
	if 1073741823 < FV {
		goto oF
	}
	*(*int32)(unsafe.Add(a, uint32(sD))) = FV + 1
oF:
	FW = *(*int32)(unsafe.Add(a, uint32(sC)))
	if 1073741823 < FW {
		goto oG
	}
	*(*int32)(unsafe.Add(a, uint32(sC))) = FW + 1
oG:
	FX = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < FX {
		goto ev
	}
	FY = FX + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = FY
	if FY != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
ev:
	np = sD
	FZ = 2
	gO = sC
	F0 = b + 36
	goto oD
oE:
	F1 = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < F1 {
		goto oH
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = F1 + 1
oH:
	auO = m.Env.PyObject_Vectorcall(m, gO, F0, FZ, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = auO
	Fn3129(m, np)
	a = m.M
	F2 = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < F2 {
		goto ew
	}
	F3 = F2 + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = F3
	if F3 != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
ew:
	F4 = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < F4 {
		goto ex
	}
	F5 = F4 + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = F5
	if F5 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
ex:
	F6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F6 == 0 {
		F7 = 0
		qG = gN
		qH = F7
		qI = F7
		qJ = b3
		goto aq
	}
	jb = 0
	Fn3198(m, F6, jb, jb)
	a = m.M
	sE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	F8 = *(*int32)(unsafe.Add(a, uint32(sE)))
	if 1073741823 < F8 {
		f5 = gN
		em = jb
		f6 = b3
		goto y
	}
	F9 = F8 + -1
	*(*int32)(unsafe.Add(a, uint32(sE))) = F9
	if F9 != 0 {
		f5 = gN
		em = jb
		f6 = b3
		goto y
	}
	m.Env.X_Py_Dealloc(m, sE)
	a = m.M
	Ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ga
	lw = e
	lx = gN
	ly = jb
	lz = Ga
	lA = b3
	lB = g
	goto X
ov:
	Gb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Gb {
		kd = jc
		goto ae
	}
	Gc = Gb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Gc
	if Gc != 0 {
		kd = jc
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ir = i
	is = n
	it = o
	iu = jc
	goto I
bB:
	a7 = wn
	a8 = 0
	goto i
ey:
	j8 = 0
	cp = e
	cq = j5
	cr = i
	cs = j8
	ct = j8
	cu = j8
	cv = j8
	cw = j8
	cx = oZ
	cy = n
	cz = o
	cA = ce
	cB = g
	goto n
ez:
	Wk = 0
	lJ = e
	lK = We
	lL = i
	lM = Wf
	lN = Wg
	lO = Wh
	lP = Wk
	lQ = Wk
	lR = Wi
	lS = n
	lT = o
	lU = Wj
	lV = g
	goto V
eA:
	VS = 1505
	if c0 != 0 {
		goto oI
	}
	hY = 0
	cp = e
	cq = VS
	cr = i
	cs = hY
	ct = hY
	cu = hY
	cv = hY
	cw = hY
	cx = hY
	cy = n
	cz = o
	cA = ce
	cB = g
	goto n
oJ:
	aEB = m.Env.PyObject_GetAttr(m, wg, VQ)
	a = m.M
	c0 = aEB
	goto eA
eB:
	a7 = 1504
	a8 = sI
	goto i
eC:
	VL = m.G1
	aEv = *(*int32)(unsafe.Add(a, uint32(VL)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aEv
	aEw = *(*int32)(unsafe.Add(a, uint32(VL)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aEw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oV
	aEx = *(*int32)(unsafe.Add(a, uint32(oV)+8))
	VM = *(*int32)(unsafe.Add(a, uint32(oV)+16))
	ce = Fn3309(m, b+48, 3, aEx+42, VM<<25>>31+int32(uint32(VM)>>2)&7)
	a = m.M
	if ce == 0 {
		goto eB
	}
	wf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	VN = *(*int32)(unsafe.Add(a, uint32(wf)))
	if 1073741823 < VN {
		goto eD
	}
	VO = VN + -1
	*(*int32)(unsafe.Add(a, uint32(wf))) = VO
	if VO != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, wf)
	a = m.M
eD:
	VP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = VP
	aEy = m.G1
	VQ = *(*int32)(unsafe.Add(a, uint32(aEy)+uint32(_consts[63])))
	wg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aEz = *(*int32)(unsafe.Add(a, uint32(wg)+4))
	VR = *(*int32)(unsafe.Add(a, uint32(aEz)+72))
	if VR == VP {
		goto oJ
	}
	aEA = m.T0[VR].(func(*base.Module, int32, int32) int32)(m, wg, VQ)
	a = m.M
	c0 = aEA
	goto eA
bC:
	aJ = p
	aK = i
	aL = s
	aM = q
	aN = n
	aO = o
	aP = k
	aQ = l
	aR = t
	aS = u
	aT = sO
	aU = e
	aV = g
	aW = Gx
	aX = sM
	goto g
eE:
	aI = 1517
	goto f
bD:
	fI = 0
	zT = wc
	zU = i
	zV = fI
	zW = fI
	zX = fI
	zY = fI
	zZ = fI
	z0 = wd
	z1 = fI
	z2 = fI
	z3 = k
	z4 = l
	z5 = we
	goto bh
bE:
	d3 = 0
	mc = e
	md = p
	me = v8
	mf = i
	mg = d3
	mh = d3
	mi = d3
	mj = d3
	mk = d3
	ml = v9
	mm = s
	mn = q
	mo = n
	mp = o
	mq = d3
	mr = d3
	ms = k
	mt = l
	mu = t
	mv = u
	mw = d3
	mx = g
	my = h
	mz = wa
	mA = wb
	goto R
bF:
	aJ = p
	aK = i
	aL = s
	aM = q
	aN = n
	aO = o
	aP = k
	aQ = l
	aR = t
	aS = u
	aT = s3
	aU = e
	aV = g
	aW = f
	aX = Hw
	goto g
bG:
	aJ = p
	aK = i
	aL = s
	aM = q
	aN = n
	aO = o
	aP = k
	aQ = l
	aR = t
	aS = u
	aT = s5
	aU = e
	aV = g
	aW = f
	aX = HH
	goto g
bH:
	aJ = p
	aK = i
	aL = s
	aM = q
	aN = n
	aO = o
	aP = k
	aQ = l
	aR = t
	aS = u
	aT = s6
	aU = e
	aV = g
	aW = HQ
	aX = s8
	goto g
bI:
	fH = 0
	gs = e
	gt = v7
	gu = i
	gv = fH
	gw = fH
	gx = fH
	gy = fH
	gz = fH
	gA = fH
	gB = s
	gC = q
	gD = n
	gE = o
	gF = fH
	gG = g
	goto v
eF:
	d2 = 0
	E = f
	F = r
	G = d
	C = b
	H = c
	I = e
	J = p
	K = VJ
	L = i
	v = d2
	w = d2
	x = d2
	y = d2
	z = d2
	A = d2
	N = s
	O = q
	P = n
	Q = o
	R = VK
	S = d2
	T = k
	U = l
	V = t
	W = u
	X = d2
	Y = g
	Z = B
	aa = D
	ab = nE
	goto a
eG:
	UF = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < UF {
		goto eH
	}
	UG = UF + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = UG
	if UG != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
eH:
	if UE == 0 {
		goto eI
	}
	aDN = m.G1
	aDO = *(*int32)(unsafe.Add(a, uint32(aDN)+uint32(_consts[33])))
	hX = Fn3143(m, aDO)
	a = m.M
	if hX == 0 {
		aI = jj
		goto f
	}
	UH = Fn3343(m, e, hX)
	a = m.M
	if 0 <= UH {
		goto oK
	}
	vP = 0
	aA = jj
	aB = vP
	aC = vP
	aD = vP
	aE = hX
	goto e
oL:
	IO = 1571
	axe = m.G1
	axf = *(*int32)(unsafe.Add(a, uint32(axe)+uint32(_consts[72])))
	g1 = Fn3143(m, axf)
	a = m.M
	if g1 == 0 {
		v7 = IO
		goto bI
	}
	IP = Fn3343(m, f, g1)
	a = m.M
	if 0 <= IP {
		goto oM
	}
	tt = 0
	q7 = e
	q8 = IO
	q9 = tt
	ra = tt
	rb = tt
	rc = g1
	rd = g
	goto ao
oN:
	Ib = Fn3391(m, h, gX, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ib
	if Ib != 0 {
		goto oO
	}
	te = 0
	aA = jh
	aB = te
	aC = te
	aD = te
	aE = gX
	goto e
L:
	ji = 0
	lb = gY
	lc = i
	ld = ji
	le = ji
	lf = ji
	lg = ji
	lh = ji
	li = gZ
	lj = q
	lk = n
	ll = o
	goto Z
oq:
	avb = m.G1
	avc = *(*int32)(unsafe.Add(a, uint32(avb)+uint32(_consts[73])))
	gP = Fn3143(m, avc)
	a = m.M
	if gP != 0 {
		goto oP
	}
	aI = 1514
	goto f
or:
	sI = 0
	Gi = Fn3369(m, e, sH)
	a = m.M
	if !(sI <= Gi) {
		gY = 1503
		gZ = sI
		goto L
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Gj = *(*int32)(unsafe.Add(a, uint32(sJ)))
	if 1073741823 < Gj {
		goto eJ
	}
	Gk = Gj + -1
	*(*int32)(unsafe.Add(a, uint32(sJ))) = Gk
	if Gk != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, sJ)
	a = m.M
eJ:
	Gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Gl
	if Gi == Gl {
		goto oQ
	}
	auV = m.G1
	jd = m.Env.PyObject_Repr(m, e)
	a = m.M
	if jd != 0 {
		goto oR
	}
	nq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nq
	ajV = 1504
	ajW = nq
	ajX = nq
	ajY = nq
	goto c2
oQ:
	nr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nr
	Gm = *(*int32)(unsafe.Add(a, uint32(nr)))
	if 1073741823 < Gm {
		Gn = nr
		goto oS
	}
	*(*int32)(unsafe.Add(a, uint32(nr))) = Gm + 1
	auZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Gn = auZ
oS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Gn
	Go = m.G1
	au0 = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au0
	ns = 0
	au1 = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[42])))
	nt = m.Env.PyObject_VectorcallMethod(m, au1, b+48, int32(-2147483646), ns)
	a = m.M
	au2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3129(m, au2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ns
	if nt != 0 {
		goto oT
	}
	a7 = 1508
	a8 = ns
	goto i
oR:
	auW = *(*int32)(unsafe.Add(a, uint32(auV)+uint32(_consts[67])))
	auX = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	auY = m.G11
	if auX == auY {
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = jd
		oV = jd
		goto eC
	}
	sK = Fn3308(m, jd, auW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sK
	if sK != 0 {
		oV = sK
		goto eC
	}
	goto eB
oT:
	Gp = *(*int32)(unsafe.Add(a, uint32(nt)))
	if 1073741823 < Gp {
		goto eK
	}
	Gq = Gp + -1
	*(*int32)(unsafe.Add(a, uint32(nt))) = Gq
	if Gq != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, nt)
	a = m.M
eK:
	au3 = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(au3)+uint32(_consts[39])))
	Gr = *(*int32)(unsafe.Add(a, uint32(sL)))
	if 1073741823 < Gr {
		sM = sL
		goto oU
	}
	*(*int32)(unsafe.Add(a, uint32(sL))) = Gr + 1
	au4 = m.G1
	au5 = *(*int32)(unsafe.Add(a, uint32(au4)+uint32(_consts[39])))
	sM = au5
oU:
	Gs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Gs {
		goto eL
	}
	Gt = Gs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Gt
	if Gt != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
eL:
	au6 = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(au6)+uint32(_consts[8])))
	Gu = *(*int32)(unsafe.Add(a, uint32(sN)))
	if 1073741823 < Gu {
		sO = sN
		goto oV
	}
	*(*int32)(unsafe.Add(a, uint32(sN))) = Gu + 1
	au7 = m.G1
	au8 = *(*int32)(unsafe.Add(a, uint32(au7)+uint32(_consts[8])))
	sO = au8
oV:
	Gv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Gv {
		goto eM
	}
	Gw = Gv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Gw
	if Gw != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
eM:
	au9 = m.G1
	ava = *(*int32)(unsafe.Add(a, uint32(au9)+uint32(_consts[73])))
	Gx = Fn3143(m, ava)
	a = m.M
	if Gx == 0 {
		dt = 0
		E = f
		F = r
		G = sM
		C = b
		H = c
		I = e
		J = p
		K = 1512
		L = i
		v = dt
		w = dt
		x = dt
		y = dt
		z = dt
		A = ns
		N = s
		O = q
		P = n
		Q = o
		R = dt
		S = dt
		T = k
		U = l
		V = t
		W = u
		X = dt
		Y = g
		Z = B
		aa = D
		ab = sO
		goto a
	}
	Gy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Gy {
		goto bC
	}
	Gz = Gy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Gz
	if Gz != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto bC
oP:
	GA = Fn3343(m, f, gP)
	a = m.M
	if !(0 <= GA) {
		sP = 0
		aA = 1514
		aB = sP
		aC = sP
		aD = sP
		aE = gP
		goto e
	}
	GB = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < GB {
		goto eN
	}
	GC = GB + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = GC
	if GC != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
eN:
	if GA == 0 {
		goto oL
	}
	avd = m.G1
	ave = *(*int32)(unsafe.Add(a, uint32(avd)+uint32(_consts[39])))
	GD = Fn3312(m, d, ave, 2)
	a = m.M
	if GD < 0 {
		goto eE
	}
	if GD == 0 {
		goto eO
	}
	avf = m.G1
	avg = *(*int32)(unsafe.Add(a, uint32(avf)+uint32(_consts[33])))
	gQ = Fn3143(m, avg)
	a = m.M
	if gQ == 0 {
		goto eE
	}
	GE = Fn3369(m, e, gQ)
	a = m.M
	if 0 <= GE {
		goto oW
	}
	sQ = 0
	aA = 1517
	aB = sQ
	aC = sQ
	aD = sQ
	aE = gQ
	goto e
eO:
	sV = 0
	avx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	GW = Fn3355(m, d, avx)
	a = m.M
	if sV <= GW {
		goto oX
	}
	a7 = 1522
	a8 = sV
	goto i
oW:
	GF = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < GF {
		goto eP
	}
	GG = GF + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = GG
	if GG != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
eP:
	if GE == 0 {
		goto eO
	}
	avh = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(avh)+uint32(_consts[51])))
	sR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	avi = *(*int32)(unsafe.Add(a, uint32(sR)+4))
	GI = *(*int32)(unsafe.Add(a, uint32(avi)+72))
	if GI == 0 {
		goto oY
	}
	avj = m.T0[GI].(func(*base.Module, int32, int32) int32)(m, sR, GH)
	a = m.M
	eY = avj
oZ:
	GJ = 1518
	if eY == 0 {
		wn = GJ
		goto bB
	}
	avl = m.G1
	avm = *(*int32)(unsafe.Add(a, uint32(avl)+uint32(_consts[74])))
	avn = *(*int32)(unsafe.Add(a, uint32(j)))
	avo = m.Env.PyObject_SetItem(m, eY, avm, avn)
	a = m.M
	if 0 <= avo {
		goto o0
	}
	sS = 0
	aA = GJ
	aB = sS
	aC = sS
	aD = sS
	aE = eY
	goto e
oY:
	avk = m.Env.PyObject_GetAttr(m, sR, GH)
	a = m.M
	eY = avk
	goto oZ
o0:
	GK = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < GK {
		goto eQ
	}
	GL = GK + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = GL
	if GL != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
eQ:
	avp = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(avp)+uint32(_consts[8])))
	GM = *(*int32)(unsafe.Add(a, uint32(sT)))
	if 1073741823 < GM {
		gR = sT
		goto o1
	}
	*(*int32)(unsafe.Add(a, uint32(sT))) = GM + 1
	avq = m.G1
	avr = *(*int32)(unsafe.Add(a, uint32(avq)+uint32(_consts[8])))
	gR = avr
o1:
	GN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < GN {
		goto eR
	}
	GO = GN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = GO
	if GO != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
eR:
	GP = 0
	avs = m.G1
	avt = *(*int32)(unsafe.Add(a, uint32(avs)+uint32(_consts[72])))
	je = Fn3143(m, avt)
	a = m.M
	if je == 0 {
		wc = 1520
		wd = GP
		we = gR
		goto bD
	}
	GQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < GQ {
		goto eS
	}
	GR = GQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = GR
	if GR != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
eS:
	avu = m.G1
	avv = *(*int32)(unsafe.Add(a, uint32(j)))
	avw = *(*int32)(unsafe.Add(a, uint32(avu)+uint32(_consts[27])))
	GS = 1
	GT = Fn3374(m, avv, avw, GS, GS)
	a = m.M
	if GT == 0 {
		v8 = 1521
		v9 = GP
		wa = je
		wb = gR
		goto bE
	}
	sU = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = GT
	GU = *(*int32)(unsafe.Add(a, uint32(sU)))
	if 1073741823 < GU {
		a9 = i
		ba = k
		bb = l
		bc = je
		bd = gR
		goto h
	}
	GV = GU + -1
	*(*int32)(unsafe.Add(a, uint32(sU))) = GV
	if GV != 0 {
		a9 = i
		ba = k
		bb = l
		bc = je
		bd = gR
		goto h
	}
	m.Env.X_Py_Dealloc(m, sU)
	a = m.M
	a9 = i
	ba = k
	bb = l
	bc = je
	bd = gR
	goto h
oX:
	if GW == 0 {
		goto o2
	}
	avy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gS = Fn3150(m, avy, d)
	a = m.M
	if gS != 0 {
		goto o3
	}
	gY = 1523
	gZ = sV
	goto L
o2:
	ny = 0
	avX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Ho = Fn3390(m, d, avX)
	a = m.M
	if ny <= Ho {
		goto o4
	}
	a7 = 1531
	a8 = ny
	goto i
o3:
	GX = Fn3343(m, gS, e)
	a = m.M
	if !(0 <= GX) {
		sW = 0
		aA = 1523
		aB = sW
		aC = sW
		aD = sW
		aE = gS
		goto e
	}
	GY = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < GY {
		goto eT
	}
	GZ = GY + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = GZ
	if GZ != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
eT:
	if GX == 0 {
		goto o5
	}
	avz = m.G1
	avA = *(*int32)(unsafe.Add(a, uint32(avz)+uint32(_consts[27])))
	G2 = 1
	nu = Fn3285(m, d, avA, G2, G2)
	a = m.M
	if nu != 0 {
		goto o6
	}
	a7 = 1524
	a8 = 0
	goto i
o5:
	nv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nv
	G6 = *(*int32)(unsafe.Add(a, uint32(nv)))
	if 1073741823 < G6 {
		G7 = nv
		goto o7
	}
	*(*int32)(unsafe.Add(a, uint32(nv))) = G6 + 1
	avB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	G7 = avB
o7:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G7
	avC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = avC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	sX = m.G1
	avD = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = avD
	avE = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = avE
	nw = 0
	avF = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[42])))
	nx = m.Env.PyObject_VectorcallMethod(m, avF, b+48, int32(-2147483643), nw)
	a = m.M
	avG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3129(m, avG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nw
	if nx != 0 {
		goto o8
	}
	a7 = 1526
	a8 = nw
	goto i
o6:
	G3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G3 {
		af = i
		ag = k
		ah = l
		ai = nu
		goto b
	}
	G4 = G3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G4
	if G4 != 0 {
		af = i
		ag = k
		ah = l
		ai = nu
		goto b
	}
	iH = nu
	goto G
o8:
	G8 = *(*int32)(unsafe.Add(a, uint32(nx)))
	if 1073741823 < G8 {
		goto eU
	}
	G9 = G8 + -1
	*(*int32)(unsafe.Add(a, uint32(nx))) = G9
	if G9 != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, nx)
	a = m.M
eU:
	avH = m.G1
	Ha = *(*int32)(unsafe.Add(a, uint32(avH)+uint32(_consts[51])))
	sY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	avI = *(*int32)(unsafe.Add(a, uint32(sY)+4))
	Hb = *(*int32)(unsafe.Add(a, uint32(avI)+72))
	if Hb == 0 {
		goto o9
	}
	avJ = m.T0[Hb].(func(*base.Module, int32, int32) int32)(m, sY, Ha)
	a = m.M
	eZ = avJ
pa:
	if eZ != 0 {
		goto pb
	}
	gY = 1527
	gZ = nw
	goto L
o9:
	avK = m.Env.PyObject_GetAttr(m, sY, Ha)
	a = m.M
	eZ = avK
	goto pa
pb:
	avL = m.G1
	avM = *(*int32)(unsafe.Add(a, uint32(avL)+uint32(_consts[74])))
	avN = *(*int32)(unsafe.Add(a, uint32(j)))
	avO = m.Env.PyObject_SetItem(m, eZ, avM, avN)
	a = m.M
	if !(0 <= avO) {
		sZ = 0
		aA = 1527
		aB = sZ
		aC = sZ
		aD = sZ
		aE = eZ
		goto e
	}
	Hc = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < Hc {
		goto eV
	}
	Hd = Hc + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = Hd
	if Hd != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
eV:
	avP = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(avP)+uint32(_consts[8])))
	He = *(*int32)(unsafe.Add(a, uint32(s0)))
	if 1073741823 < He {
		gT = s0
		goto pc
	}
	*(*int32)(unsafe.Add(a, uint32(s0))) = He + 1
	avQ = m.G1
	avR = *(*int32)(unsafe.Add(a, uint32(avQ)+uint32(_consts[8])))
	gT = avR
pc:
	Hf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Hf {
		goto eW
	}
	Hg = Hf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Hg
	if Hg != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
eW:
	Hh = 0
	avS = m.G1
	avT = *(*int32)(unsafe.Add(a, uint32(avS)+uint32(_consts[72])))
	jf = Fn3143(m, avT)
	a = m.M
	if jf == 0 {
		wc = 1529
		wd = Hh
		we = gT
		goto bD
	}
	Hi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Hi {
		goto eX
	}
	Hj = Hi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Hj
	if Hj != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
eX:
	avU = m.G1
	avV = *(*int32)(unsafe.Add(a, uint32(j)))
	avW = *(*int32)(unsafe.Add(a, uint32(avU)+uint32(_consts[27])))
	Hk = 1
	Hl = Fn3374(m, avV, avW, Hk, Hk)
	a = m.M
	if Hl == 0 {
		v8 = 1530
		v9 = Hh
		wa = jf
		wb = gT
		goto bE
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Hl
	Hm = *(*int32)(unsafe.Add(a, uint32(s1)))
	if 1073741823 < Hm {
		a9 = i
		ba = k
		bb = l
		bc = jf
		bd = gT
		goto h
	}
	Hn = Hm + -1
	*(*int32)(unsafe.Add(a, uint32(s1))) = Hn
	if Hn != 0 {
		a9 = i
		ba = k
		bb = l
		bc = jf
		bd = gT
		goto h
	}
	m.Env.X_Py_Dealloc(m, s1)
	a = m.M
	a9 = i
	ba = k
	bb = l
	bc = jf
	bd = gT
	goto h
o4:
	if Ho == 0 {
		goto pd
	}
	avY = m.G1
	avZ = *(*int32)(unsafe.Add(a, uint32(avY)+uint32(_consts[31])))
	gU = Fn3143(m, avZ)
	a = m.M
	if gU != 0 {
		goto pe
	}
	gY = 1532
	gZ = ny
	goto L
pd:
	jh = 1549
	awF = m.G1
	awG = *(*int32)(unsafe.Add(a, uint32(awF)+uint32(_consts[75])))
	gX = Fn3143(m, awG)
	a = m.M
	if gX != 0 {
		goto oN
	}
	gY = jh
	gZ = ny
	goto L
pe:
	Hp = Fn3343(m, e, gU)
	a = m.M
	if !(0 <= Hp) {
		s2 = 0
		aA = 1532
		aB = s2
		aC = s2
		aD = s2
		aE = gU
		goto e
	}
	Hq = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < Hq {
		goto eY
	}
	Hr = Hq + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = Hr
	if Hr != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
eY:
	if Hp == 0 {
		goto pf
	}
	Hs = 0
	av0 = m.G1
	av1 = *(*int32)(unsafe.Add(a, uint32(av0)+uint32(_consts[75])))
	s3 = Fn3143(m, av1)
	a = m.M
	if s3 != 0 {
		goto pg
	}
	a7 = 1533
	a8 = Hs
	goto i
pf:
	Hz = 1535
	av4 = m.G1
	av5 = *(*int32)(unsafe.Add(a, uint32(av4)+uint32(_consts[33])))
	gV = Fn3143(m, av5)
	a = m.M
	if gV == 0 {
		wn = Hz
		goto bB
	}
	HA = Fn3343(m, e, gV)
	a = m.M
	if 0 <= HA {
		goto ph
	}
	s4 = 0
	aA = Hz
	aB = s4
	aC = s4
	aD = s4
	aE = gV
	goto e
pg:
	Ht = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Ht {
		goto eZ
	}
	Hu = Ht + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Hu
	if Hu != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
eZ:
	av2 = m.G1
	av3 = *(*int32)(unsafe.Add(a, uint32(av2)+uint32(_consts[27])))
	Hv = 1
	Hw = Fn3285(m, d, av3, Hv, Hv)
	a = m.M
	if Hw == 0 {
		du = 0
		E = f
		F = r
		G = d
		C = b
		H = c
		I = e
		J = p
		K = 1534
		L = i
		v = du
		w = du
		x = du
		y = du
		z = du
		A = Hs
		N = s
		O = q
		P = n
		Q = o
		R = du
		S = du
		T = k
		U = l
		V = t
		W = u
		X = du
		Y = g
		Z = B
		aa = D
		ab = s3
		goto a
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Hx {
		goto bF
	}
	Hy = Hx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Hy
	if Hy != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto bF
ph:
	HB = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < HB {
		goto e0
	}
	HC = HB + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = HC
	if HC != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
e0:
	if HA == 0 {
		goto pi
	}
	HD = 0
	av6 = m.G1
	av7 = *(*int32)(unsafe.Add(a, uint32(av6)+uint32(_consts[76])))
	s5 = Fn3143(m, av7)
	a = m.M
	if s5 != 0 {
		goto pj
	}
	a7 = 1536
	a8 = HD
	goto i
pi:
	nz = 0
	awa = m.G1
	awb = *(*int32)(unsafe.Add(a, uint32(awa)+uint32(_consts[77])))
	HK = m.Env.PySequence_Contains(m, awb, e)
	a = m.M
	if nz <= HK {
		goto pk
	}
	a7 = 1538
	a8 = nz
	goto i
pj:
	HE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < HE {
		goto e1
	}
	HF = HE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = HF
	if HF != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e1:
	av8 = m.G1
	av9 = *(*int32)(unsafe.Add(a, uint32(av8)+uint32(_consts[27])))
	HG = 1
	HH = Fn3285(m, d, av9, HG, HG)
	a = m.M
	if HH == 0 {
		dv = 0
		E = f
		F = r
		G = d
		C = b
		H = c
		I = e
		J = p
		K = 1537
		L = i
		v = dv
		w = dv
		x = dv
		y = dv
		z = dv
		A = HD
		N = s
		O = q
		P = n
		Q = o
		R = dv
		S = dv
		T = k
		U = l
		V = t
		W = u
		X = dv
		Y = g
		Z = B
		aa = D
		ab = s5
		goto a
	}
	HI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < HI {
		goto bG
	}
	HJ = HI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = HJ
	if HJ != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto bG
pk:
	if HK != 1 {
		goto pl
	}
	awc = m.G1
	awd = *(*int32)(unsafe.Add(a, uint32(awc)+uint32(_consts[75])))
	s6 = Fn3143(m, awd)
	a = m.M
	if s6 != 0 {
		goto pm
	}
	a7 = 1539
	a8 = nz
	goto i
pl:
	nA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nA
	HT = *(*int32)(unsafe.Add(a, uint32(nA)))
	if 1073741823 < HT {
		HU = nA
		goto pn
	}
	*(*int32)(unsafe.Add(a, uint32(nA))) = HT + 1
	awj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	HU = awj
pn:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HU
	awk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = awk
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	s9 = m.G1
	awl = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = awl
	awm = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = awm
	nB = 0
	awn = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[42])))
	nC = m.Env.PyObject_VectorcallMethod(m, awn, b+48, int32(-2147483643), nB)
	a = m.M
	awo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3129(m, awo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nB
	if nC != 0 {
		goto po
	}
	a7 = 1543
	a8 = nB
	goto i
pm:
	HL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < HL {
		goto e2
	}
	HM = HL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = HM
	if HM != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e2:
	awe = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(awe)+uint32(_consts[8])))
	HN = *(*int32)(unsafe.Add(a, uint32(s7)))
	if 1073741823 < HN {
		s8 = s7
		goto pp
	}
	*(*int32)(unsafe.Add(a, uint32(s7))) = HN + 1
	awf = m.G1
	awg = *(*int32)(unsafe.Add(a, uint32(awf)+uint32(_consts[8])))
	s8 = awg
pp:
	HO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < HO {
		goto e3
	}
	HP = HO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = HP
	if HP != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e3:
	awh = m.G1
	awi = *(*int32)(unsafe.Add(a, uint32(awh)+uint32(_consts[37])))
	HQ = Fn3143(m, awi)
	a = m.M
	if HQ == 0 {
		dw = 0
		E = f
		F = r
		G = s8
		C = b
		H = c
		I = e
		J = p
		K = 1541
		L = i
		v = dw
		w = dw
		x = dw
		y = dw
		z = dw
		A = nz
		N = s
		O = q
		P = n
		Q = o
		R = dw
		S = dw
		T = k
		U = l
		V = t
		W = u
		X = dw
		Y = g
		Z = B
		aa = D
		ab = s6
		goto a
	}
	HR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < HR {
		goto bH
	}
	HS = HR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = HS
	if HS != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto bH
po:
	HV = *(*int32)(unsafe.Add(a, uint32(nC)))
	if 1073741823 < HV {
		goto e4
	}
	HW = HV + -1
	*(*int32)(unsafe.Add(a, uint32(nC))) = HW
	if HW != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, nC)
	a = m.M
e4:
	awp = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(awp)+uint32(_consts[51])))
	ta = *(*int32)(unsafe.Add(a, uint32(c)+32))
	awq = *(*int32)(unsafe.Add(a, uint32(ta)+4))
	HY = *(*int32)(unsafe.Add(a, uint32(awq)+72))
	if HY == 0 {
		goto pq
	}
	awr = m.T0[HY].(func(*base.Module, int32, int32) int32)(m, ta, HX)
	a = m.M
	e0 = awr
pr:
	if e0 != 0 {
		goto ps
	}
	gY = 1544
	gZ = nB
	goto L
pq:
	aws = m.Env.PyObject_GetAttr(m, ta, HX)
	a = m.M
	e0 = aws
	goto pr
ps:
	awt = m.G1
	awu = *(*int32)(unsafe.Add(a, uint32(awt)+uint32(_consts[74])))
	awv = *(*int32)(unsafe.Add(a, uint32(j)))
	aww = m.Env.PyObject_SetItem(m, e0, awu, awv)
	a = m.M
	if !(0 <= aww) {
		tb = 0
		aA = 1544
		aB = tb
		aC = tb
		aD = tb
		aE = e0
		goto e
	}
	HZ = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < HZ {
		goto e5
	}
	H0 = HZ + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = H0
	if H0 != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
e5:
	awx = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(awx)+uint32(_consts[8])))
	H1 = *(*int32)(unsafe.Add(a, uint32(tc)))
	if 1073741823 < H1 {
		gW = tc
		goto pt
	}
	*(*int32)(unsafe.Add(a, uint32(tc))) = H1 + 1
	awy = m.G1
	awz = *(*int32)(unsafe.Add(a, uint32(awy)+uint32(_consts[8])))
	gW = awz
pt:
	H2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H2 {
		goto e6
	}
	H3 = H2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H3
	if H3 != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e6:
	H4 = 0
	awA = m.G1
	awB = *(*int32)(unsafe.Add(a, uint32(awA)+uint32(_consts[72])))
	jg = Fn3143(m, awB)
	a = m.M
	if jg == 0 {
		wc = 1546
		wd = H4
		we = gW
		goto bD
	}
	H5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H5 {
		goto e7
	}
	H6 = H5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H6
	if H6 != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e7:
	awC = m.G1
	awD = *(*int32)(unsafe.Add(a, uint32(j)))
	awE = *(*int32)(unsafe.Add(a, uint32(awC)+uint32(_consts[27])))
	H7 = 1
	H8 = Fn3374(m, awD, awE, H7, H7)
	a = m.M
	if H8 == 0 {
		v8 = 1547
		v9 = H4
		wa = jg
		wb = gW
		goto bE
	}
	td = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = H8
	H9 = *(*int32)(unsafe.Add(a, uint32(td)))
	if 1073741823 < H9 {
		a9 = i
		ba = k
		bb = l
		bc = jg
		bd = gW
		goto h
	}
	Ia = H9 + -1
	*(*int32)(unsafe.Add(a, uint32(td))) = Ia
	if Ia != 0 {
		a9 = i
		ba = k
		bb = l
		bc = jg
		bd = gW
		goto h
	}
	m.Env.X_Py_Dealloc(m, td)
	a = m.M
	a9 = i
	ba = k
	bb = l
	bc = jg
	bd = gW
	goto h
oO:
	Ic = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < Ic {
		goto e8
	}
	Id = Ic + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = Id
	if Id != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
e8:
	awH = m.G23
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if awH == g0 {
		goto e9
	}
	awI = m.G24
	if g0 == awI {
		goto e9
	}
	awJ = m.G5
	if g0 != awJ {
		goto pu
	}
e9:
	awK = m.G23
	nD = g0
	If = base.B2i32(g0 != awK)
pv:
	Ig = *(*int32)(unsafe.Add(a, uint32(nD)))
	if 1073741823 < Ig {
		goto fa
	}
	Ih = Ig + -1
	*(*int32)(unsafe.Add(a, uint32(nD))) = Ih
	if Ih != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, nD)
	a = m.M
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if If != 0 {
		goto fb
	}
	awM = m.G1
	awN = *(*int32)(unsafe.Add(a, uint32(awM)+uint32(_consts[32])))
	tf = Fn3143(m, awN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tf
	if tf == 0 {
		v7 = jh
		goto bI
	}
	Ii = Fn3343(m, e, tf)
	a = m.M
	if Ii < 0 {
		aI = jh
		goto f
	}
	tg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Ij = *(*int32)(unsafe.Add(a, uint32(tg)))
	if 1073741823 < Ij {
		goto fc
	}
	Ik = Ij + -1
	*(*int32)(unsafe.Add(a, uint32(tg))) = Ik
	if Ik != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, tg)
	a = m.M
fc:
	Il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Il
	if Ii == Il {
		goto fb
	}
	awO = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(awO)+uint32(_consts[8])))
	Im = *(*int32)(unsafe.Add(a, uint32(th)))
	if 1073741823 < Im {
		nE = th
		goto pw
	}
	*(*int32)(unsafe.Add(a, uint32(th))) = Im + 1
	awP = m.G1
	awQ = *(*int32)(unsafe.Add(a, uint32(awP)+uint32(_consts[8])))
	nE = awQ
pw:
	In = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < In {
		goto fd
	}
	Io = In + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Io
	if Io != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
fd:
	nF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Ip = *(*int32)(unsafe.Add(a, uint32(nF)))
	if 1073741823 < Ip {
		goto px
	}
	*(*int32)(unsafe.Add(a, uint32(nF))) = Ip + 1
px:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nF
	Iq = m.G1
	awR = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = awR
	Ir = 0
	awS = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[42])))
	awT = m.Env.PyObject_VectorcallMethod(m, awS, b+48, int32(-2147483646), Ir)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = awT
	Fn3129(m, nF)
	a = m.M
	nG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if nG != 0 {
		goto py
	}
	VJ = 1551
	VK = Ir
	goto eF
pu:
	Ie = m.Env.PyObject_IsTrue(m, g0)
	a = m.M
	if Ie < 0 {
		aI = jh
		goto f
	}
	awL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	nD = awL
	If = base.B2i32(Ie == 0)
	goto pv
fb:
	aw8 = m.G1
	aw9 = *(*int32)(unsafe.Add(a, uint32(aw8)+uint32(_consts[76])))
	tq = Fn3143(m, aw9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tq
	jj = 1557
	if tq == 0 {
		v7 = jj
		goto bI
	}
	IK = 0
	b4 = Fn3391(m, h, tq, IK)
	a = m.M
	if b4 == IK {
		aI = jj
		goto f
	}
	tr = *(*int32)(unsafe.Add(a, uint32(b)+84))
	IL = *(*int32)(unsafe.Add(a, uint32(tr)))
	if 1073741823 < IL {
		goto fe
	}
	IM = IL + -1
	*(*int32)(unsafe.Add(a, uint32(tr))) = IM
	if IM != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, tr)
	a = m.M
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	axa = m.G23
	if b4 == axa {
		goto ff
	}
	axb = m.G24
	if b4 == axb {
		goto ff
	}
	axc = m.G5
	if b4 != axc {
		goto pz
	}
ff:
	axd = m.G23
	UE = base.B2i32(b4 == axd)
	goto eG
py:
	Is = *(*int32)(unsafe.Add(a, uint32(nG)))
	if 1073741823 < Is {
		goto fg
	}
	It = Is + -1
	*(*int32)(unsafe.Add(a, uint32(nG))) = It
	if It != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, nG)
	a = m.M
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	nH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Iu = *(*int32)(unsafe.Add(a, uint32(nH)))
	if 1073741823 < Iu {
		goto pA
	}
	*(*int32)(unsafe.Add(a, uint32(nH))) = Iu + 1
pA:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nH
	Iv = m.G1
	awU = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = awU
	ti = 0
	awV = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[42])))
	awW = m.Env.PyObject_VectorcallMethod(m, awV, b+48, int32(-2147483646), ti)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = awW
	Fn3129(m, nH)
	a = m.M
	nI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if nI == 0 {
		VJ = 1552
		VK = ti
		goto eF
	}
	Iw = *(*int32)(unsafe.Add(a, uint32(nI)))
	if 1073741823 < Iw {
		goto fh
	}
	Ix = Iw + -1
	*(*int32)(unsafe.Add(a, uint32(nI))) = Ix
	if Ix != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, nI)
	a = m.M
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	awX = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(awX)+uint32(_consts[8])))
	Iy = *(*int32)(unsafe.Add(a, uint32(tj)))
	if 1073741823 < Iy {
		tk = tj
		goto pB
	}
	*(*int32)(unsafe.Add(a, uint32(tj))) = Iy + 1
	awY = m.G1
	awZ = *(*int32)(unsafe.Add(a, uint32(awY)+uint32(_consts[8])))
	tk = awZ
pB:
	Iz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Iz {
		goto fi
	}
	IA = Iz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = IA
	if IA != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
fi:
	aw0 = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(aw0)+uint32(_consts[8])))
	IB = *(*int32)(unsafe.Add(a, uint32(tl)))
	if 1073741823 < IB {
		IC = tl
		goto pC
	}
	*(*int32)(unsafe.Add(a, uint32(tl))) = IB + 1
	aw1 = m.G1
	aw2 = *(*int32)(unsafe.Add(a, uint32(aw1)+uint32(_consts[8])))
	IC = aw2
pC:
	tm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = IC
	ID = *(*int32)(unsafe.Add(a, uint32(tm)))
	if 1073741823 < ID {
		goto fj
	}
	IE = ID + -1
	*(*int32)(unsafe.Add(a, uint32(tm))) = IE
	if IE != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, tm)
	a = m.M
fj:
	aw3 = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(aw3)+uint32(_consts[8])))
	IF = *(*int32)(unsafe.Add(a, uint32(tn)))
	if 1073741823 < IF {
		to = tn
		goto pD
	}
	*(*int32)(unsafe.Add(a, uint32(tn))) = IF + 1
	aw4 = m.G1
	aw5 = *(*int32)(unsafe.Add(a, uint32(aw4)+uint32(_consts[8])))
	to = aw5
pD:
	IG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < IG {
		goto fk
	}
	IH = IG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = IH
	if IH != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
fk:
	aw6 = m.G1
	aw7 = *(*int32)(unsafe.Add(a, uint32(aw6)+uint32(_consts[40])))
	tp = Fn3143(m, aw7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tp
	if tp == 0 {
		dx = 0
		E = f
		F = r
		G = to
		C = b
		H = c
		I = e
		J = tk
		K = 1556
		L = i
		v = dx
		w = dx
		x = dx
		y = dx
		z = dx
		A = dx
		N = s
		O = q
		P = n
		Q = o
		R = ti
		S = dx
		T = k
		U = l
		V = t
		W = u
		X = dx
		Y = g
		Z = B
		aa = D
		ab = nE
		goto a
	}
	II = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < II {
		goto fl
	}
	IJ = II + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = IJ
	if IJ != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aJ = tk
	aK = i
	aL = s
	aM = q
	aN = n
	aO = o
	aP = k
	aQ = l
	aR = t
	aS = u
	aT = nE
	aU = e
	aV = g
	aW = tp
	aX = to
	goto g
pz:
	IN = m.Env.PyObject_IsTrue(m, b4)
	a = m.M
	if 0 <= IN {
		UE = IN
		goto eG
	}
	ts = 0
	aA = jj
	aB = ts
	aC = ts
	aD = ts
	aE = b4
	goto e
oM:
	IQ = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < IQ {
		goto fm
	}
	IR = IQ + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = IR
	if IR != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
fm:
	if IP == 0 {
		goto pE
	}
	IS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < IS {
		goto pF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = IS + 1
pF:
	Fn3129(m, s)
	a = m.M
	tu = 0
	axg = m.G1
	axh = *(*int32)(unsafe.Add(a, uint32(axg)+uint32(_consts[8])))
	IT = Fn3312(m, d, axh, tu)
	a = m.M
	if tu <= IT {
		goto pG
	}
	UC = 1582
	UD = tu
pH:
	hW = 0
	gs = e
	gt = UC
	gu = i
	gv = hW
	gw = hW
	gx = hW
	gy = hW
	gz = hW
	gA = hW
	gB = d
	gC = q
	gD = n
	gE = o
	gF = UD
	gG = g
	goto v
fn:
	E = f
	F = r
	G = d
	C = b
	H = c
	I = e
	J = p
	K = Us
	L = i
	v = Ut
	w = Uu
	x = Uv
	y = Uw
	z = Ux
	A = Uy
	N = d
	O = q
	P = n
	Q = o
	R = Uz
	S = UA
	T = k
	U = l
	V = UB
	W = a4
	X = 0
	Y = g
	Z = B
	aa = D
	ab = h
	goto a
fo:
	fD = 0
	Us = Uq
	Ut = fD
	Uu = fD
	Uv = fD
	Uw = fD
	Ux = fD
	Uy = fD
	Uz = Ur
	UA = fD
	UB = t
	goto fn
fp:
	gd = r
	ge = Ui
	gf = Uj
	gg = Uk
	gh = Ul
	gi = Um
	gj = Un
	gk = Uo
	gl = d
	gm = Up
	gn = 0
	gp = bC
	gq = a5
	gr = bB
	goto w
fq:
	hV = 0
	Ui = Ug
	Uj = hV
	Uk = hV
	Ul = hV
	Um = hV
	Un = hV
	Uo = hV
	Up = Uh
	goto fp
bJ:
	E = f
	F = r
	G = ad
	C = b
	H = c
	I = aZ
	J = p
	K = vG
	L = i
	v = vH
	w = vI
	x = vJ
	y = vK
	z = vL
	A = vM
	N = d
	O = q
	P = n
	Q = o
	R = vN
	S = vO
	T = k
	U = l
	V = bM
	W = bK
	X = 0
	Y = bL
	Z = B
	aa = D
	ab = h
	goto a
s:
	fC = 0
	vG = dX
	vH = fC
	vI = fC
	vJ = fC
	vK = fC
	vL = fC
	vM = fC
	vN = fC
	vO = dY
	goto bJ
fr:
	Uf = 0
	gd = T7
	ge = T8
	gf = T9
	gg = Ua
	gh = Ub
	gi = Uc
	gj = Ud
	gk = Ue
	gl = d
	gm = Uf
	gn = Uf
	gp = bC
	gq = a5
	gr = bB
	goto w
bK:
	T6 = 0
	T7 = vA
	T8 = vB
	T9 = vC
	Ua = vD
	Ub = vE
	Uc = vF
	Ud = T6
	Ue = T6
	goto fr
fs:
	vA = T1
	vB = T2
	vC = T3
	vD = T4
	vE = T5
	vF = 0
	goto bK
ft:
	T1 = TW
	T2 = TX
	T3 = TY
	T4 = TZ
	T5 = 0
	goto fs
fu:
	TW = TT
	TX = TU
	TY = TV
	TZ = 0
	goto ft
af:
	vy = *(*int32)(unsafe.Add(a, uint32(ac)))
	TP = *(*int32)(unsafe.Add(a, uint32(vy)))
	if 1073741823 < TP {
		TQ = vy
		goto pI
	}
	*(*int32)(unsafe.Add(a, uint32(vy))) = TP + 1
	aDM = *(*int32)(unsafe.Add(a, uint32(ac)))
	TQ = aDM
pI:
	vz = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = TQ
	TR = *(*int32)(unsafe.Add(a, uint32(vz)))
	if 1073741823 < TR {
		goto fv
	}
	TS = TR + -1
	*(*int32)(unsafe.Add(a, uint32(vz))) = TS
	if TS != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, vz)
	a = m.M
fv:
	be = f
	bf = b9
	bg = jZ
	bh = p
	bi = i
	bj = d
	bk = q
	bl = n
	bm = o
	bn = k
	bo = l
	bp = bC
	bq = a5
	br = bB
	bs = h
	bt = e
	goto j
fw:
	TL = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < TL {
		goto fx
	}
	TM = TL + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = TM
	if TM != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
fx:
	if TK == 0 {
		jZ = d
		goto af
	}
	aDL = *(*int32)(unsafe.Add(a, uint32(ac)))
	oM = Fn3360(m, aDL, b9)
	a = m.M
	if oM != 0 {
		goto pJ
	}
	fB = 0
	gd = b9
	ge = 1614
	gf = fB
	gg = fB
	gh = fB
	gi = fB
	gj = fB
	gk = fB
	gl = d
	gm = fB
	gn = P8
	gp = bC
	gq = a5
	gr = bB
	goto w
pK:
	if PI == 0 {
		goto pL
	}
	aBS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ho = Fn3150(m, aBS, ad)
	a = m.M
	if ho != 0 {
		goto pM
	}
	fi = 0
	vG = 1622
	vH = fi
	vI = fi
	vJ = fi
	vK = fi
	vL = fi
	vM = fi
	vN = fi
	vO = uX
	goto bJ
pN:
	uY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = uY
	PJ = *(*int32)(unsafe.Add(a, uint32(uY)))
	if 1073741823 < PJ {
		goto pO
	}
	*(*int32)(unsafe.Add(a, uint32(uY))) = PJ + 1
pO:
	PK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	PL = *(*int32)(unsafe.Add(a, uint32(PK)+4))
	PM = *(*int32)(unsafe.Add(a, uint32(PL)+56))
	if PM == 0 {
		goto pP
	}
	PN = *(*int32)(unsafe.Add(a, uint32(PM)+4))
	if PN != 0 {
		goto pQ
	}
pP:
	aBr = *(*int32)(unsafe.Add(a, uint32(PL)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aBr
	aBs = m.G1
	aBt = m.G15
	aBu = *(*int32)(unsafe.Add(a, uint32(aBt)))
	aBv = m.Env.PyErr_Format(m, aBu, aBs+60018, b)
	a = m.M
	ff = 0
	gd = r
	ge = 1612
	gf = jM
	gg = ff
	gh = ff
	gi = ff
	gj = ff
	gk = ff
	gl = d
	gm = ff
	gn = ff
	gp = bC
	gq = a5
	gr = bB
	goto w
au:
	uX = 0
	aBq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	PI = Fn3355(m, ad, aBq)
	a = m.M
	if uX <= PI {
		goto pK
	}
	dX = 1620
	dY = uX
	goto s
fy:
	jM = 0
	aBg = m.G1
	aBh = *(*int32)(unsafe.Add(a, uint32(aBg)+uint32(_consts[8])))
	Pn = Fn3392(m, a5, aBh)
	a = m.M
	if jM <= Pn {
		goto pR
	}
	hl = 0
	Ui = 1606
	Uj = jM
	Uk = hl
	Ul = hl
	Um = hl
	Un = hl
	Uo = hl
	Up = hl
	goto fp
av:
	a5 = a4
	bB = g
	bC = og
	goto fy
fz:
	Us = Pf
	Ut = Pg
	Uu = Ph
	Uv = Pi
	Uw = Pj
	Ux = Pk
	Uy = Pl
	Uz = Pm
	UA = 0
	UB = aY
	goto fn
ag:
	uS = 0
	Pf = jH
	Pg = jI
	Ph = jJ
	Pi = jK
	Pj = jL
	Pk = uS
	Pl = uS
	Pm = uS
	goto fz
fA:
	jH = Pb
	jI = Pc
	jJ = Pd
	jK = Pe
	jL = 0
	goto ag
ah:
	uR = 0
	Pb = jG
	Pc = uR
	Pd = uR
	Pe = uR
	goto fA
fB:
	Nb = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < Nb {
		goto fC
	}
	Nc = Nb + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = Nc
	if Nc != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
fC:
	if Na == 0 {
		goto pS
	}
	dK = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dK != 0 {
		goto pT
	}
	jG = 1587
	goto ah
pE:
	I4 = 1716
	axz = m.G1
	axA = *(*int32)(unsafe.Add(a, uint32(axz)+uint32(_consts[37])))
	g2 = Fn3143(m, axA)
	a = m.M
	if g2 == 0 {
		MY = I4
		goto fD
	}
	I5 = Fn3343(m, f, g2)
	a = m.M
	if 0 <= I5 {
		goto pU
	}
	I6 = 0
	bT = e
	bU = I4
	bV = I6
	bW = I6
	bX = g2
	bY = g
	goto l
pG:
	if IT == 0 {
		bK = u
		aZ = e
		bL = g
		ad = d
		bM = t
		goto au
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nJ
	IU = *(*int32)(unsafe.Add(a, uint32(nJ)))
	if 1073741823 < IU {
		IV = nJ
		goto pV
	}
	*(*int32)(unsafe.Add(a, uint32(nJ))) = IU + 1
	axi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	IV = axi
pV:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IV
	axj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aOY = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aOY
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = axj
	tv = 0
	axk = m.G1
	axl = *(*int32)(unsafe.Add(a, uint32(axk)+uint32(_consts[43])))
	a4 = m.Env.PyObject_VectorcallMethod(m, axl, b+48, int32(-2147483644), tv)
	a = m.M
	axm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3129(m, axm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tv
	if a4 == 0 {
		UC = 1583
		UD = tv
		goto pH
	}
	Fn3129(m, u)
	a = m.M
	IW = 0
	axn = m.G1
	axo = *(*int32)(unsafe.Add(a, uint32(axn)+uint32(_consts[8])))
	IX = Fn3392(m, a4, axo)
	a = m.M
	if !(IW <= IX) {
		Uq = 1584
		Ur = IW
		goto fo
	}
	if IX == 0 {
		og = t
		goto av
	}
	IY = 0
	axp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = Fn3359(m, a4, axp, IY)
	a = m.M
	if aY == 0 {
		Uq = 1585
		Ur = IY
		goto fo
	}
	Fn3129(m, t)
	a = m.M
	nK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nK
	IZ = *(*int32)(unsafe.Add(a, uint32(nK)))
	if 1073741823 < IZ {
		I0 = nK
		goto pW
	}
	*(*int32)(unsafe.Add(a, uint32(nK))) = IZ + 1
	axq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	I0 = axq
pW:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aY
	axr = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = axr
	I1 = m.G1
	axs = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = axs
	axt = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[47])))
	I2 = 0
	b5 = m.Env.PyObject_VectorcallMethod(m, axt, b+48, int32(-2147483644), I2)
	a = m.M
	axu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3129(m, axu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I2
	if b5 == 0 {
		jG = 1586
		goto ah
	}
	axv = m.G23
	if b5 == axv {
		goto fE
	}
	axw = m.G24
	if b5 == axw {
		goto fE
	}
	axx = m.G5
	if b5 != axx {
		goto pX
	}
fE:
	axy = m.G23
	Na = base.B2i32(b5 == axy)
	goto fB
pX:
	I3 = m.Env.PyObject_IsTrue(m, b5)
	a = m.M
	if 0 <= I3 {
		Na = I3
		goto fB
	}
	tw = 0
	jH = 1586
	jI = tw
	jJ = tw
	jK = tw
	jL = b5
	goto ag
fF:
	M9 = 0
	E = f
	F = r
	G = d
	C = b
	H = c
	I = MZ
	J = p
	K = M0
	L = i
	v = M1
	w = M2
	x = M3
	y = M4
	z = M5
	A = M6
	N = s
	O = q
	P = n
	Q = o
	R = M9
	S = M7
	T = k
	U = l
	V = t
	W = u
	X = M9
	Y = M8
	Z = B
	aa = D
	ab = h
	goto a
ai:
	hg = 0
	MZ = jy
	M0 = jz
	M1 = hg
	M2 = hg
	M3 = hg
	M4 = hg
	M5 = hg
	M6 = hg
	M7 = jA
	M8 = jB
	goto fF
fD:
	jy = e
	jz = MY
	jA = 0
	jB = g
	goto ai
pU:
	I7 = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < I7 {
		goto fG
	}
	I8 = I7 + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = I8
	if I8 != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
fG:
	if I5 == 0 {
		goto pY
	}
	e1 = 0
	axB = m.G1
	axC = *(*int32)(unsafe.Add(a, uint32(axB)+uint32(_consts[8])))
	I9 = Fn3312(m, d, axC, e1)
	a = m.M
	if e1 <= I9 {
		goto pZ
	}
	jy = e
	jz = 1717
	jA = e1
	jB = g
	goto ai
bL:
	dJ = 0
	E = f
	F = r
	G = d
	C = b
	H = c
	I = e
	J = p
	K = ul
	L = i
	v = dJ
	w = dJ
	x = dJ
	y = dJ
	z = dJ
	A = dJ
	N = s
	O = q
	P = n
	Q = o
	R = dJ
	S = dJ
	T = k
	U = l
	V = t
	W = u
	X = um
	Y = bz
	Z = B
	aa = D
	ab = h
	goto a
fH:
	hf = 0
	E = f
	F = r
	G = d
	C = b
	H = c
	I = dz
	J = p
	K = MU
	L = i
	v = MV
	w = MW
	x = MX
	y = hf
	z = hf
	A = hf
	N = s
	O = q
	P = n
	Q = o
	R = hf
	S = hf
	T = k
	U = l
	V = t
	W = u
	X = hf
	Y = bz
	Z = B
	aa = D
	ab = h
	goto a
fI:
	jy = b6
	jz = 1740
	jA = e1
	jB = b7
	goto ai
fJ:
	jx = 0
	lJ = MP
	lK = MQ
	lL = i
	lM = MR
	lN = jx
	lO = jx
	lP = jx
	lQ = jx
	lR = jx
	lS = n
	lT = o
	lU = MS
	lV = MT
	goto V
p:
	MP = cO
	MQ = cP
	MR = 0
	MS = cQ
	MT = cR
	goto fJ
fK:
	MO = 0
	lw = MK
	lx = ML
	ly = MO
	lz = MO
	lA = MM
	lB = MN
	goto X
fL:
	azA = m.G1
	azB = *(*int32)(unsafe.Add(a, uint32(j)))
	azC = Fn3368(m, azB)
	a = m.M
	azD = *(*int32)(unsafe.Add(a, uint32(azA)+uint32(_consts[38])))
	uc = Fn3308(m, azC, azD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = uc
	if uc == 0 {
		goto fI
	}
	azE = m.G1
	azF = *(*int32)(unsafe.Add(a, uint32(azE)+uint32(_consts[79])))
	bI = m.Env.PyUnicode_Concat(m, azF, uc)
	a = m.M
	if bI == 0 {
		goto fI
	}
	ud = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Ml = *(*int32)(unsafe.Add(a, uint32(ud)))
	if 1073741823 < Ml {
		goto fM
	}
	Mm = Ml + -1
	*(*int32)(unsafe.Add(a, uint32(ud))) = Mm
	if Mm != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, ud)
	a = m.M
fM:
	Mn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Mn
	azG = m.G1
	Mo = *(*int32)(unsafe.Add(a, uint32(azG)+uint32(_consts[63])))
	ue = *(*int32)(unsafe.Add(a, uint32(c)+32))
	azH = *(*int32)(unsafe.Add(a, uint32(ue)+4))
	Mp = *(*int32)(unsafe.Add(a, uint32(azH)+72))
	if Mp == Mn {
		goto p0
	}
	azI = m.T0[Mp].(func(*base.Module, int32, int32) int32)(m, ue, Mo)
	a = m.M
	cN = azI
p1:
	Mq = 1741
	if cN == 0 {
		ar = b6
		as = Mq
		at = bI
		au = b7
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
	Mr = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < Mr {
		Ms = cN
		goto p2
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = Mr + 1
	azK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Ms = azK
p2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ms
	azL = m.G1
	azM = *(*int32)(unsafe.Add(a, uint32(azL)+uint32(_consts[34])))
	Mt = 0
	n4 = m.Env.PyObject_VectorcallMethod(m, azM, b+48, int32(-2147483646), Mt)
	a = m.M
	azN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3129(m, azN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Mt
	Mu = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < Mu {
		goto fN
	}
	Mv = Mu + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = Mv
	if Mv != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
fN:
	if n4 == 0 {
		cO = b6
		cP = Mq
		cQ = bI
		cR = b7
		goto p
	}
	Mw = *(*int32)(unsafe.Add(a, uint32(n4)))
	if 1073741823 < Mw {
		goto fO
	}
	Mx = Mw + -1
	*(*int32)(unsafe.Add(a, uint32(n4))) = Mx
	if Mx != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, n4)
	a = m.M
fO:
	azO = m.G1
	azP = *(*int32)(unsafe.Add(a, uint32(azO)+uint32(_consts[35])))
	ju = Fn3143(m, azP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ju
	hd = 1742
	if ju == 0 {
		cO = b6
		cP = hd
		cQ = bI
		cR = b7
		goto p
	}
	azQ = *(*int32)(unsafe.Add(a, uint32(ju)+4))
	azR = m.G28
	if azQ == azR {
		goto p3
	}
	n5 = -2147483647
	he = 0
	n6 = dn
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = he
	azS = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = azS
	azT = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(azT)+uint32(_consts[36])))
	if e4 != 0 {
		goto p4
	}
	lr = b6
	ls = hd
	lt = he
	lu = bI
	lv = b7
	goto Y
bN:
	be = f
	bf = r
	bg = tI
	bh = p
	bi = i
	bj = s
	bk = q
	bl = n
	bm = o
	bn = k
	bo = l
	bp = t
	bq = u
	br = bz
	bs = h
	bt = dz
	goto j
fP:
	ev = e
	ew = 1730
	ex = g
	goto r
fQ:
	dI = 0
	E = f
	F = r
	G = d
	C = b
	H = c
	I = e
	J = p
	K = Mi
	L = i
	v = dI
	w = dI
	x = dI
	y = dI
	z = dI
	A = dI
	N = s
	O = q
	P = n
	Q = o
	R = dI
	S = Mj
	T = k
	U = l
	V = t
	W = u
	X = dI
	Y = g
	Z = B
	aa = D
	ab = Mk
	goto a
pY:
	Ko = 1744
	ayz = m.G1
	ayA = *(*int32)(unsafe.Add(a, uint32(ayz)+uint32(_consts[80])))
	g8 = Fn3143(m, ayA)
	a = m.M
	if g8 == 0 {
		ub = Ko
		goto bO
	}
	Kp = Fn3343(m, f, g8)
	a = m.M
	if 0 <= Kp {
		goto p5
	}
	Kq = 0
	bT = e
	bU = Ko
	bV = Kq
	bW = Kq
	bX = g8
	bY = g
	goto l
pZ:
	if I9 == 0 {
		goto p6
	}
	axD = m.G1
	axE = *(*int32)(unsafe.Add(a, uint32(axD)+uint32(_consts[44])))
	dy = Fn3143(m, axE)
	a = m.M
	if dy != 0 {
		goto p7
	}
	jy = e
	jz = 1718
	jA = e1
	jB = g
	goto ai
p6:
	ax4 = m.G1
	ax5 = *(*int32)(unsafe.Add(a, uint32(ax4)+uint32(_consts[32])))
	g4 = Fn3143(m, ax5)
	a = m.M
	if g4 != 0 {
		goto p8
	}
	jy = e
	jz = 1728
	jA = e1
	jB = g
	goto ai
p7:
	axF = m.G1
	Ja = *(*int32)(unsafe.Add(a, uint32(axF)+uint32(_consts[45])))
	axG = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	Jb = *(*int32)(unsafe.Add(a, uint32(axG)+72))
	if Jb == 0 {
		goto p9
	}
	axH = m.T0[Jb].(func(*base.Module, int32, int32) int32)(m, dy, Ja)
	a = m.M
	tx = axH
qa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tx
	if tx != 0 {
		goto qb
	}
	jk = 0
	MZ = e
	M0 = 1718
	M1 = jk
	M2 = jk
	M3 = jk
	M4 = jk
	M5 = jk
	M6 = dy
	M7 = e1
	M8 = g
	goto fF
p9:
	axI = m.Env.PyObject_GetAttr(m, dy, Ja)
	a = m.M
	tx = axI
	goto qa
qb:
	Jc = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < Jc {
		goto fR
	}
	Jd = Jc + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = Jd
	if Jd != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
fR:
	ty = *(*int32)(unsafe.Add(a, uint32(b)+84))
	axJ = *(*int32)(unsafe.Add(a, uint32(ty)+4))
	axK = m.G28
	if axJ == axK {
		goto qc
	}
	nL = m4
	jm = 0
	nM = -2147483645
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jm
	axL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = axL
	aOZ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aOZ
	axM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bz = Fn3151(m, axM, nL, nM, 0)
	a = m.M
	Fn3129(m, jm)
	a = m.M
	tD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Ji = *(*int32)(unsafe.Add(a, uint32(tD)))
	if 1073741823 < Ji {
		goto fS
	}
	Jj = Ji + -1
	*(*int32)(unsafe.Add(a, uint32(tD))) = Jj
	if Jj != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, tD)
	a = m.M
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if bz != 0 {
		goto qd
	}
	ev = e
	ew = 1718
	ex = g
	goto r
qc:
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+8))
	jl = *(*int32)(unsafe.Add(a, uint32(ty)+12))
	Je = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < Je {
		goto qe
	}
	*(*int32)(unsafe.Add(a, uint32(jl))) = Je + 1
qe:
	Jf = *(*int32)(unsafe.Add(a, uint32(tz)))
	if 1073741823 < Jf {
		goto qf
	}
	*(*int32)(unsafe.Add(a, uint32(tz))) = Jf + 1
qf:
	tA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tz
	tB = 4
	tC = b + 48
	Jg = *(*int32)(unsafe.Add(a, uint32(tA)))
	if 1073741823 < Jg {
		nL = tC
		jm = jl
		nM = tB
		goto bP
	}
	Jh = Jg + -1
	*(*int32)(unsafe.Add(a, uint32(tA))) = Jh
	if Jh != 0 {
		nL = tC
		jm = jl
		nM = tB
		goto bP
	}
	m.Env.X_Py_Dealloc(m, tA)
	a = m.M
	nL = tC
	jm = jl
	nM = tB
	goto bP
qd:
	Fn3129(m, g)
	a = m.M
	axN = m.G5
	if bz != axN {
		goto qg
	}
	dz = e
bQ:
	axW = m.G1
	axX = *(*int32)(unsafe.Add(a, uint32(axW)+uint32(_consts[31])))
	g3 = Fn3143(m, axX)
	a = m.M
	if g3 != 0 {
		goto qh
	}
	tG = 0
	MU = 1724
	MV = tG
	MW = tG
	MX = tG
	goto fH
qg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bz
	Jk = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < Jk {
		Jl = bz
		goto qi
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = Jk + 1
	axO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Jl = axO
qi:
	nN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nN
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Jl
	axP = m.G1
	axQ = *(*int32)(unsafe.Add(a, uint32(axP)+uint32(_consts[81])))
	Jm = m.Env.PyObject_VectorcallMethod(m, axQ, b+48, int32(-2147483647), nN)
	a = m.M
	axR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3129(m, axR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nN
	if Jm == 0 {
		ul = 1720
		um = nN
		goto bL
	}
	tE = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Jm
	Jn = *(*int32)(unsafe.Add(a, uint32(tE)))
	if 1073741823 < Jn {
		goto fT
	}
	Jo = Jn + -1
	*(*int32)(unsafe.Add(a, uint32(tE))) = Jo
	if Jo != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, tE)
	a = m.M
fT:
	tF = 0
	axS = *(*int32)(unsafe.Add(a, uint32(j)))
	axT = *(*int32)(unsafe.Add(a, uint32(ac)))
	Jp = Fn3343(m, axS, axT)
	a = m.M
	if !(tF <= Jp) {
		ul = 1721
		um = tF
		goto bL
	}
	if Jp != 0 {
		a2 = e
		a3 = bz
		goto E
	}
	axU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	axV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	nO = Fn3150(m, axU, axV)
	a = m.M
	if nO == 0 {
		ul = 1723
		um = tF
		goto bL
	}
	Jq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Jq {
		dz = nO
		goto bQ
	}
	Jr = Jq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Jr
	if Jr != 0 {
		dz = nO
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	dz = nO
	goto bQ
qh:
	Js = Fn3343(m, dz, g3)
	a = m.M
	if !(0 <= Js) {
		Jt = 0
		MU = 1724
		MV = Jt
		MW = Jt
		MX = g3
		goto fH
	}
	Ju = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < Ju {
		goto fU
	}
	Jv = Ju + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = Jv
	if Jv != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
fU:
	if Js == 0 {
		b6 = dz
		b7 = bz
		goto fL
	}
	axY = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(axY)+uint32(_consts[27])))
	Jw = *(*int32)(unsafe.Add(a, uint32(tH)))
	if 1073741823 < Jw {
		tI = tH
		goto qj
	}
	*(*int32)(unsafe.Add(a, uint32(tH))) = Jw + 1
	axZ = m.G1
	ax0 = *(*int32)(unsafe.Add(a, uint32(axZ)+uint32(_consts[27])))
	tI = ax0
qj:
	Jx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Jx {
		goto fV
	}
	Jy = Jx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Jy
	if Jy != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
fV:
	ax1 = m.G1
	ax2 = *(*int32)(unsafe.Add(a, uint32(j)))
	ax3 = *(*int32)(unsafe.Add(a, uint32(ax1)+uint32(_consts[27])))
	Jz = 1
	JA = Fn3285(m, ax2, ax3, Jz, Jz)
	a = m.M
	if JA == 0 {
		cK = 0
		E = f
		F = r
		G = tI
		C = b
		H = c
		I = dz
		J = p
		K = 1726
		L = i
		v = cK
		w = cK
		x = cK
		y = cK
		z = cK
		A = cK
		N = s
		O = q
		P = n
		Q = o
		R = cK
		S = cK
		T = k
		U = l
		V = t
		W = u
		X = cK
		Y = bz
		Z = B
		aa = D
		ab = h
		goto a
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = JA
	JB = *(*int32)(unsafe.Add(a, uint32(tJ)))
	if 1073741823 < JB {
		goto bN
	}
	JC = JB + -1
	*(*int32)(unsafe.Add(a, uint32(tJ))) = JC
	if JC != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, tJ)
	a = m.M
	goto bN
p8:
	JD = Fn3343(m, e, g4)
	a = m.M
	if !(0 <= JD) {
		JE = 0
		bT = e
		bU = 1728
		bV = JE
		bW = JE
		bX = g4
		bY = g
		goto l
	}
	JF = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < JF {
		goto fW
	}
	JG = JF + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = JG
	if JG != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
fW:
	if JD == 0 {
		b6 = e
		b7 = g
		goto fL
	}
	tK = 1729
	ax6 = m.G1
	ax7 = *(*int32)(unsafe.Add(a, uint32(ax6)+uint32(_consts[75])))
	g5 = Fn3143(m, ax7)
	a = m.M
	if g5 == 0 {
		MY = tK
		goto fD
	}
	JH = Fn3391(m, h, g5, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = JH
	if JH == 0 {
		JI = 0
		bT = e
		bU = tK
		bV = JI
		bW = JI
		bX = g5
		bY = g
		goto l
	}
	JJ = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < JJ {
		goto fX
	}
	JK = JJ + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = JK
	if JK != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
fX:
	ax8 = m.G23
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax8 == g6 {
		goto fY
	}
	ax9 = m.G24
	if g6 == ax9 {
		goto fY
	}
	aya = m.G5
	if g6 != aya {
		goto qk
	}
fY:
	ayb = m.G23
	nP = g6
	JM = base.B2i32(g6 != ayb)
ql:
	JN = *(*int32)(unsafe.Add(a, uint32(nP)))
	if 1073741823 < JN {
		goto fZ
	}
	JO = JN + -1
	*(*int32)(unsafe.Add(a, uint32(nP))) = JO
	if JO != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, nP)
	a = m.M
fZ:
	JP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = JP
	if JM == JP {
		goto qm
	}
	jn = h
qn:
	nS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	J4 = *(*int32)(unsafe.Add(a, uint32(nS)))
	if 1073741823 < J4 {
		goto qo
	}
	*(*int32)(unsafe.Add(a, uint32(nS))) = J4 + 1
qo:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nS
	J5 = m.G1
	ayi = *(*int32)(unsafe.Add(a, uint32(J5)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ayi
	tN = 0
	ayj = *(*int32)(unsafe.Add(a, uint32(J5)+uint32(_consts[42])))
	ayk = m.Env.PyObject_VectorcallMethod(m, ayj, b+48, int32(-2147483646), tN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ayk
	Fn3129(m, nS)
	a = m.M
	nT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if nT != 0 {
		goto qp
	}
	Mi = 1732
	Mj = tN
	Mk = jn
	goto fQ
qk:
	JL = m.Env.PyObject_IsTrue(m, g6)
	a = m.M
	if JL < 0 {
		ev = e
		ew = tK
		ex = g
		goto r
	}
	ayc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	nP = ayc
	JM = base.B2i32(JL == 0)
	goto ql
qm:
	ayd = m.G1
	aye = *(*int32)(unsafe.Add(a, uint32(ayd)+uint32(_consts[75])))
	tL = Fn3143(m, aye)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tL
	if tL == 0 {
		goto fP
	}
	g7 = m.Env.PyNumber_Invert(m, tL)
	a = m.M
	if g7 == 0 {
		goto fP
	}
	tM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	JQ = *(*int32)(unsafe.Add(a, uint32(tM)))
	if 1073741823 < JQ {
		goto f0
	}
	JR = JQ + -1
	*(*int32)(unsafe.Add(a, uint32(tM))) = JR
	if JR != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, tM)
	a = m.M
f0:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	JS = Fn3391(m, h, g7, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = JS
	if JS == 0 {
		JT = 0
		bT = e
		bU = 1730
		bV = JT
		bW = JT
		bX = g7
		bY = g
		goto l
	}
	JU = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < JU {
		goto f1
	}
	JV = JU + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = JV
	if JV != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
f1:
	JW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	JX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < JX {
		goto f2
	}
	JY = JX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = JY
	if JY != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	JZ = *(*int32)(unsafe.Add(a, uint32(nQ)))
	if 1073741823 < JZ {
		goto qq
	}
	*(*int32)(unsafe.Add(a, uint32(nQ))) = JZ + 1
qq:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nQ
	J0 = m.G1
	ayf = *(*int32)(unsafe.Add(a, uint32(J0)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ayf
	J1 = 0
	ayg = *(*int32)(unsafe.Add(a, uint32(J0)+uint32(_consts[42])))
	ayh = m.Env.PyObject_VectorcallMethod(m, ayg, b+48, int32(-2147483646), J1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ayh
	Fn3129(m, nQ)
	a = m.M
	nR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if nR == 0 {
		Mi = 1731
		Mj = J1
		Mk = JW
		goto fQ
	}
	J2 = *(*int32)(unsafe.Add(a, uint32(nR)))
	if 1073741823 < J2 {
		goto f3
	}
	J3 = J2 + -1
	*(*int32)(unsafe.Add(a, uint32(nR))) = J3
	if J3 != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, nR)
	a = m.M
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	jn = JW
	goto qn
qp:
	J6 = *(*int32)(unsafe.Add(a, uint32(nT)))
	if 1073741823 < J6 {
		goto f4
	}
	J7 = J6 + -1
	*(*int32)(unsafe.Add(a, uint32(nT))) = J7
	if J7 != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, nT)
	a = m.M
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ayl = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(ayl)+uint32(_consts[8])))
	J8 = *(*int32)(unsafe.Add(a, uint32(tO)))
	if 1073741823 < J8 {
		nU = tO
		goto qr
	}
	*(*int32)(unsafe.Add(a, uint32(tO))) = J8 + 1
	aym = m.G1
	ayn = *(*int32)(unsafe.Add(a, uint32(aym)+uint32(_consts[8])))
	nU = ayn
qr:
	J9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < J9 {
		goto f5
	}
	Ka = J9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Ka
	if Ka != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f5:
	ayo = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(ayo)+uint32(_consts[8])))
	Kb = *(*int32)(unsafe.Add(a, uint32(tP)))
	if 1073741823 < Kb {
		Kc = tP
		goto qs
	}
	*(*int32)(unsafe.Add(a, uint32(tP))) = Kb + 1
	ayp = m.G1
	ayq = *(*int32)(unsafe.Add(a, uint32(ayp)+uint32(_consts[8])))
	Kc = ayq
qs:
	tQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Kc
	Kd = *(*int32)(unsafe.Add(a, uint32(tQ)))
	if 1073741823 < Kd {
		goto f6
	}
	Ke = Kd + -1
	*(*int32)(unsafe.Add(a, uint32(tQ))) = Ke
	if Ke != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, tQ)
	a = m.M
f6:
	ayr = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(ayr)+uint32(_consts[8])))
	Kf = *(*int32)(unsafe.Add(a, uint32(tR)))
	if 1073741823 < Kf {
		nV = tR
		goto qt
	}
	*(*int32)(unsafe.Add(a, uint32(tR))) = Kf + 1
	ays = m.G1
	ayt = *(*int32)(unsafe.Add(a, uint32(ays)+uint32(_consts[8])))
	nV = ayt
qt:
	Kg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Kg {
		goto f7
	}
	Kh = Kg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Kh
	if Kh != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f7:
	ayu = m.G1
	ayv = *(*int32)(unsafe.Add(a, uint32(ayu)+uint32(_consts[40])))
	nW = Fn3143(m, ayv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nW
	if nW == 0 {
		dA = 0
		E = f
		F = r
		G = nV
		C = b
		H = c
		I = e
		J = nU
		K = 1736
		L = i
		v = dA
		w = dA
		x = dA
		y = dA
		z = dA
		A = dA
		N = s
		O = q
		P = n
		Q = o
		R = dA
		S = tN
		T = k
		U = l
		V = t
		W = u
		X = dA
		Y = g
		Z = B
		aa = D
		ab = jn
		goto a
	}
	Ki = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Ki {
		goto f8
	}
	Kj = Ki + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Kj
	if Kj != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f8:
	Kk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Kk
	ayw = m.G1
	ayx = *(*int32)(unsafe.Add(a, uint32(j)))
	ayy = *(*int32)(unsafe.Add(a, uint32(ayw)+uint32(_consts[27])))
	Kl = 1
	tS = Fn3285(m, ayx, ayy, Kl, Kl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tS
	if tS == 0 {
		dB = 0
		E = nW
		F = r
		G = nV
		C = b
		H = c
		I = e
		J = nU
		K = 1737
		L = i
		v = dB
		w = dB
		x = dB
		y = dB
		z = dB
		A = dB
		N = s
		O = q
		P = n
		Q = o
		R = dB
		S = Kk
		T = k
		U = l
		V = t
		W = u
		X = dB
		Y = g
		Z = B
		aa = D
		ab = jn
		goto a
	}
	tT = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = tS
	Km = *(*int32)(unsafe.Add(a, uint32(tT)))
	if 1073741823 < Km {
		goto f9
	}
	Kn = Km + -1
	*(*int32)(unsafe.Add(a, uint32(tT))) = Kn
	if Kn != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, tT)
	a = m.M
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	be = nW
	bf = r
	bg = nV
	bh = nU
	bi = i
	bj = s
	bk = q
	bl = n
	bm = o
	bn = k
	bo = l
	bp = t
	bq = u
	br = g
	bs = jn
	bt = e
	goto j
bO:
	ar = e
	as = ub
	at = 0
	au = g
	goto c
p5:
	Kr = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < Kr {
		goto ga
	}
	Ks = Kr + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = Ks
	if Ks != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
ga:
	if Kp == 0 {
		goto qu
	}
	ayB = m.G1
	ayC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ayD = *(*int32)(unsafe.Add(a, uint32(ayB)+uint32(_consts[27])))
	g9 = Fn3374(m, ayC, ayD, 1, 0)
	a = m.M
	if g9 != 0 {
		goto qv
	}
	ev = e
	ew = 1745
	ex = g
	goto r
gb:
	dH = 0
	E = f
	F = r
	G = nY
	C = b
	H = c
	I = e
	J = p
	K = Mg
	L = i
	v = dH
	w = dH
	x = dH
	y = dH
	z = dH
	A = dH
	N = s
	O = q
	P = n
	Q = o
	R = dH
	S = dH
	T = k
	U = l
	V = t
	W = u
	X = Mh
	Y = g
	Z = B
	aa = D
	ab = h
	goto a
qu:
	ay8 = m.G1
	ay9 = *(*int32)(unsafe.Add(a, uint32(ay8)+uint32(_consts[82])))
	t0 = Fn3143(m, ay9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t0
	Lp = 1754
	if t0 == 0 {
		ub = Lp
		goto bO
	}
	Lq = Fn3343(m, f, t0)
	a = m.M
	if Lq < 0 {
		ev = e
		ew = Lp
		ex = g
		goto r
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Lr = *(*int32)(unsafe.Add(a, uint32(t1)))
	if 1073741823 < Lr {
		goto gc
	}
	Ls = Lr + -1
	*(*int32)(unsafe.Add(a, uint32(t1))) = Ls
	if Ls != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, t1)
	a = m.M
gc:
	Lt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Lt
	if Lq == Lt {
		goto qw
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	Lu = *(*int32)(unsafe.Add(a, uint32(t2)))
	if 1073741823 < Lu {
		Lv = t2
		goto qx
	}
	*(*int32)(unsafe.Add(a, uint32(t2))) = Lu + 1
	aza = *(*int32)(unsafe.Add(a, uint32(ac)))
	Lv = aza
qx:
	t3 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Lv
	Lw = *(*int32)(unsafe.Add(a, uint32(t3)))
	if 1073741823 < Lw {
		a2 = e
		a3 = g
		goto E
	}
	Lx = Lw + -1
	*(*int32)(unsafe.Add(a, uint32(t3))) = Lx
	if Lx != 0 {
		a2 = e
		a3 = g
		goto E
	}
	m.Env.X_Py_Dealloc(m, t3)
	a = m.M
	a2 = e
	a3 = g
	goto E
qv:
	Kt = Fn3390(m, d, g9)
	a = m.M
	if !(0 <= Kt) {
		Ku = 0
		bT = e
		bU = 1745
		bV = Ku
		bW = Ku
		bX = g9
		bY = g
		goto l
	}
	Kv = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < Kv {
		goto gd
	}
	Kw = Kv + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = Kw
	if Kw != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
gd:
	if Kt == 0 {
		Wl = i
		Wm = n
		Wn = o
		goto ee
	}
	Kx = 1746
	ayE = m.G1
	ayF = *(*int32)(unsafe.Add(a, uint32(ayE)+uint32(_consts[33])))
	ha = Fn3143(m, ayF)
	a = m.M
	if ha == 0 {
		ub = Kx
		goto bO
	}
	Ky = Fn3369(m, e, ha)
	a = m.M
	if !(0 <= Ky) {
		Kz = 0
		bT = e
		bU = Kx
		bV = Kz
		bW = Kz
		bX = ha
		bY = g
		goto l
	}
	KA = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < KA {
		goto ge
	}
	KB = KA + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = KB
	if KB != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
ge:
	if Ky == 0 {
		goto qy
	}
	ayG = m.G1
	ayH = *(*int32)(unsafe.Add(a, uint32(j)))
	ayI = Fn3368(m, ayH)
	a = m.M
	ayJ = *(*int32)(unsafe.Add(a, uint32(ayG)+uint32(_consts[38])))
	dC = Fn3308(m, ayI, ayJ)
	a = m.M
	if dC != 0 {
		goto qz
	}
	ev = e
	ew = 1747
	ex = g
	goto r
qy:
	ay1 = m.G1
	ay2 = *(*int32)(unsafe.Add(a, uint32(ay1)+uint32(_consts[27])))
	Le = 1
	nY = Fn3285(m, d, ay2, Le, Le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nY
	if nY != 0 {
		goto qA
	}
	ar = e
	as = 1750
	at = 0
	au = g
	goto c
qz:
	KC = m.G1
	ayK = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ayK
	ayL = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ayL
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dC
	ayM = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	KD = *(*int32)(unsafe.Add(a, uint32(dC)+16))
	KE = Fn3309(m, b+48, 3, ayM+36, KD<<25>>31+int32(uint32(KD)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = KE
	if KE == 0 {
		KF = 0
		bT = e
		bU = 1747
		bV = KF
		bW = KF
		bX = dC
		bY = g
		goto l
	}
	KG = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < KG {
		goto gf
	}
	KH = KG + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = KH
	if KH != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
gf:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	KI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = KI
	ayN = m.G1
	KJ = *(*int32)(unsafe.Add(a, uint32(ayN)+uint32(_consts[63])))
	tU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ayO = *(*int32)(unsafe.Add(a, uint32(tU)+4))
	KK = *(*int32)(unsafe.Add(a, uint32(ayO)+72))
	if KK == KI {
		goto qB
	}
	ayP = m.T0[KK].(func(*base.Module, int32, int32) int32)(m, tU, KJ)
	a = m.M
	bG = ayP
qC:
	KL = 1748
	if bG == 0 {
		ar = e
		as = KL
		at = cL
		au = g
		goto c
	}
	KM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < KM {
		goto qD
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = KM + 1
qD:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cL
	ayR = m.G1
	ayS = *(*int32)(unsafe.Add(a, uint32(ayR)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bG
	KN = m.Env.PyObject_VectorcallMethod(m, ayS, b+36, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = KN
	KO = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < KO {
		jo = KN
		goto qE
	}
	tV = KO + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = tV
	if tV != 0 {
		KQ = tV
		goto qF
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	KP = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < KP {
		goto gg
	}
	KQ = KP
qF:
	KR = KQ + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = KR
	if KR != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
gg:
	ayT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	jo = ayT
qE:
	if jo == 0 {
		cO = e
		cP = KL
		cQ = cL
		cR = g
		goto p
	}
	KS = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < KS {
		goto gh
	}
	KT = KS + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = KT
	if KT != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, jo)
	a = m.M
gh:
	KU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = KU
	jp = 1749
	ayU = m.G1
	ayV = *(*int32)(unsafe.Add(a, uint32(ayU)+uint32(_consts[35])))
	dD = Fn3143(m, ayV)
	a = m.M
	if dD == KU {
		cO = e
		cP = jp
		cQ = cL
		cR = g
		goto p
	}
	ayW = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	ayX = m.G28
	if ayW == ayX {
		goto qG
	}
	nX = 0
	KZ = -2147483647
	hb = dD
	K0 = dm
qH:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nX
	ayY = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ayY
	ayZ = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(ayZ)+uint32(_consts[36])))
	if e2 != 0 {
		goto qI
	}
	K8 = hb
	K9 = nX
qJ:
	La = 0
	We = jp
	Wf = La
	Wg = La
	Wh = K8
	Wi = K9
	Wj = cL
	goto ez
qB:
	ayQ = m.Env.PyObject_GetAttr(m, tU, KJ)
	a = m.M
	bG = ayQ
	goto qC
qG:
	tW = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	tX = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	KV = *(*int32)(unsafe.Add(a, uint32(tX)))
	if 1073741823 < KV {
		goto qK
	}
	*(*int32)(unsafe.Add(a, uint32(tX))) = KV + 1
qK:
	KW = *(*int32)(unsafe.Add(a, uint32(tW)))
	if 1073741823 < KW {
		goto qL
	}
	*(*int32)(unsafe.Add(a, uint32(tW))) = KW + 1
qL:
	KX = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < KX {
		goto gi
	}
	KY = KX + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = KY
	if KY != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
gi:
	nX = tX
	KZ = 2
	hb = tW
	K0 = b + 36
	goto qH
qM:
	jq = 0
	Fn3198(m, K6, jq, jq)
	a = m.M
	tY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Lb = *(*int32)(unsafe.Add(a, uint32(tY)))
	if 1073741823 < Lb {
		f5 = jp
		em = jq
		f6 = cL
		goto y
	}
	Lc = Lb + -1
	*(*int32)(unsafe.Add(a, uint32(tY))) = Lc
	if Lc != 0 {
		f5 = jp
		em = jq
		f6 = cL
		goto y
	}
	m.Env.X_Py_Dealloc(m, tY)
	a = m.M
	Ld = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ld
	lw = e
	lx = jp
	ly = jq
	lz = Ld
	lA = cL
	lB = g
	goto X
qI:
	K1 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < K1 {
		goto qN
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = K1 + 1
qN:
	ay0 = m.Env.PyObject_Vectorcall(m, hb, K0, KZ, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay0
	Fn3129(m, nX)
	a = m.M
	K2 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < K2 {
		goto gj
	}
	K3 = K2 + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = K3
	if K3 != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
gj:
	K4 = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < K4 {
		goto gk
	}
	K5 = K4 + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = K5
	if K5 != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
gk:
	K6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K6 != 0 {
		goto qM
	}
	K7 = 0
	K8 = K7
	K9 = K7
	goto qJ
qA:
	Lf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Lf {
		goto gl
	}
	Lg = Lf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Lg
	if Lg != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Lh = *(*int32)(unsafe.Add(a, uint32(nZ)))
	if 1073741823 < Lh {
		goto qO
	}
	*(*int32)(unsafe.Add(a, uint32(nZ))) = Lh + 1
qO:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nZ
	Li = m.G1
	ay3 = *(*int32)(unsafe.Add(a, uint32(Li)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay3
	Lj = 0
	ay4 = *(*int32)(unsafe.Add(a, uint32(Li)+uint32(_consts[42])))
	ay5 = m.Env.PyObject_VectorcallMethod(m, ay4, b+48, int32(-2147483646), Lj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay5
	Fn3129(m, nZ)
	a = m.M
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n0 == 0 {
		Mg = 1751
		Mh = Lj
		goto gb
	}
	Lk = *(*int32)(unsafe.Add(a, uint32(n0)))
	if 1073741823 < Lk {
		goto gm
	}
	Ll = Lk + -1
	*(*int32)(unsafe.Add(a, uint32(n0))) = Ll
	if Ll != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, n0)
	a = m.M
gm:
	Lm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Lm
	ay6 = m.G1
	ay7 = *(*int32)(unsafe.Add(a, uint32(ay6)+uint32(_consts[82])))
	tZ = Fn3143(m, ay7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tZ
	if tZ == 0 {
		Mg = 1752
		Mh = Lm
		goto gb
	}
	Ln = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Ln {
		goto gn
	}
	Lo = Ln + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Lo
	if Lo != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	a9 = i
	ba = k
	bb = l
	bc = tZ
	bd = nY
	goto h
qw:
	azb = m.G1
	azc = Fn3368(m, f)
	a = m.M
	azd = *(*int32)(unsafe.Add(a, uint32(azb)+uint32(_consts[38])))
	Ly = Fn3308(m, azc, azd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ly
	if Ly == 0 {
		goto gp
	}
	aze = m.G1
	azf = *(*int32)(unsafe.Add(a, uint32(j)))
	azg = Fn3368(m, azf)
	a = m.M
	azh = *(*int32)(unsafe.Add(a, uint32(aze)+uint32(_consts[38])))
	dE = Fn3308(m, azg, azh)
	a = m.M
	if dE == 0 {
		goto gp
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t4
	Lz = m.G1
	azi = *(*int32)(unsafe.Add(a, uint32(Lz)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = azi
	azj = *(*int32)(unsafe.Add(a, uint32(Lz)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = azj
	LA = *(*int32)(unsafe.Add(a, uint32(t4)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dE
	azk = *(*int32)(unsafe.Add(a, uint32(t4)+8))
	azl = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	LB = *(*int32)(unsafe.Add(a, uint32(dE)+16))
	LC = 25
	LD = 31
	LE = 2
	LF = 7
	bH = Fn3309(m, b+48, 4, azk+azl+29, LB<<(uint(LC)%32)>>(uint(LD)%32)+int32(uint32(LB)>>(uint(LE)%32))&LF|(LA<<(uint(LC)%32)>>(uint(LD)%32)+int32(uint32(LA)>>(uint(LE)%32))&LF))
	a = m.M
	if bH != 0 {
		goto qP
	}
	LG = 0
	bT = e
	bU = 1762
	bV = LG
	bW = LG
	bX = dE
	bY = g
	goto l
gp:
	ev = e
	ew = 1762
	ex = g
	goto r
qP:
	t5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	LH = *(*int32)(unsafe.Add(a, uint32(t5)))
	if 1073741823 < LH {
		goto gq
	}
	LI = LH + -1
	*(*int32)(unsafe.Add(a, uint32(t5))) = LI
	if LI != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, t5)
	a = m.M
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	LJ = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < LJ {
		goto gr
	}
	LK = LJ + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = LK
	if LK != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
gr:
	azm = m.G1
	LL = *(*int32)(unsafe.Add(a, uint32(azm)+uint32(_consts[63])))
	t6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	azn = *(*int32)(unsafe.Add(a, uint32(t6)+4))
	LM = *(*int32)(unsafe.Add(a, uint32(azn)+72))
	if LM == 0 {
		goto qQ
	}
	azo = m.T0[LM].(func(*base.Module, int32, int32) int32)(m, t6, LL)
	a = m.M
	cM = azo
qR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM
	LN = 1763
	if cM == 0 {
		ar = e
		as = LN
		at = bH
		au = g
		goto c
	}
	LO = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < LO {
		goto qS
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = LO + 1
qS:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bH
	azq = m.G1
	azr = *(*int32)(unsafe.Add(a, uint32(azq)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cM
	n1 = m.Env.PyObject_VectorcallMethod(m, azr, b+36, int32(-2147483646), int32(0))
	a = m.M
	LP = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < LP {
		goto gs
	}
	LQ = LP + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = LQ
	if LQ != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
gs:
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	LR = *(*int32)(unsafe.Add(a, uint32(t7)))
	if 1073741823 < LR {
		goto gt
	}
	LS = LR + -1
	*(*int32)(unsafe.Add(a, uint32(t7))) = LS
	if LS != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, t7)
	a = m.M
gt:
	LT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = LT
	if n1 == LT {
		cO = e
		cP = LN
		cQ = bH
		cR = g
		goto p
	}
	LU = *(*int32)(unsafe.Add(a, uint32(n1)))
	if 1073741823 < LU {
		goto gu
	}
	LV = LU + -1
	*(*int32)(unsafe.Add(a, uint32(n1))) = LV
	if LV != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, n1)
	a = m.M
gu:
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jr
	hc = 1764
	azs = m.G1
	azt = *(*int32)(unsafe.Add(a, uint32(azs)+uint32(_consts[35])))
	dF = Fn3143(m, azt)
	a = m.M
	if dF == jr {
		MP = e
		MQ = hc
		MR = jr
		MS = bH
		MT = g
		goto fJ
	}
	azu = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	azv = m.G28
	if azu == azv {
		goto qT
	}
	dG = dF
	n2 = -2147483647
	n3 = dm
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bH
	azw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = azw
	azx = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = azx
	azy = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(azy)+uint32(_consts[36])))
	if e3 != 0 {
		goto qU
	}
	lC = e
	lD = hc
	lE = jr
	lF = 0
	lG = dG
	lH = bH
	lI = g
	goto W
qQ:
	azp = m.Env.PyObject_GetAttr(m, t6, LL)
	a = m.M
	cM = azp
	goto qR
qT:
	t8 = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t8
	js = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	LW = *(*int32)(unsafe.Add(a, uint32(t8)))
	if 1073741823 < LW {
		goto qV
	}
	*(*int32)(unsafe.Add(a, uint32(t8))) = LW + 1
qV:
	LX = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < LX {
		goto qW
	}
	*(*int32)(unsafe.Add(a, uint32(js))) = LX + 1
qW:
	t9 = 2
	ua = b + 36
	LY = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < LY {
		dG = js
		n2 = t9
		n3 = ua
		goto bR
	}
	LZ = LY + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = LZ
	if LZ != 0 {
		dG = js
		n2 = t9
		n3 = ua
		goto bR
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
	dG = js
	n2 = t9
	n3 = ua
	goto bR
qU:
	L0 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < L0 {
		goto qX
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = L0 + 1
qX:
	jt = m.Env.PyObject_Vectorcall(m, dG, n3, n2, e3)
	a = m.M
	azz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3129(m, azz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	L8 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < L8 {
		goto gv
	}
	L9 = L8 + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = L9
	if L9 != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
gv:
	Ma = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < Ma {
		goto gw
	}
	Mb = Ma + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = Mb
	if Mb != 0 {
		goto gw
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
gw:
	if jt == 0 {
		Mc = 0
		lC = e
		lD = hc
		lE = jr
		lF = Mc
		lG = Mc
		lH = bH
		lI = g
		goto W
	}
	Md = 0
	Fn3198(m, jt, Md, Md)
	a = m.M
	Me = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < Me {
		cO = e
		cP = hc
		cQ = bH
		cR = g
		goto p
	}
	Mf = Me + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = Mf
	if Mf != 0 {
		cO = e
		cP = hc
		cQ = bH
		cR = g
		goto p
	}
	m.Env.X_Py_Dealloc(m, jt)
	a = m.M
	MK = e
	ML = hc
	MM = bH
	MN = g
	goto fK
p0:
	azJ = m.Env.PyObject_GetAttr(m, ue, Mo)
	a = m.M
	cN = azJ
	goto p1
p3:
	uf = *(*int32)(unsafe.Add(a, uint32(ju)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+12))
	My = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < My {
		goto qY
	}
	*(*int32)(unsafe.Add(a, uint32(jv))) = My + 1
qY:
	Mz = *(*int32)(unsafe.Add(a, uint32(uf)))
	if 1073741823 < Mz {
		goto qZ
	}
	*(*int32)(unsafe.Add(a, uint32(uf))) = Mz + 1
qZ:
	ug = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = uf
	uh = 2
	ui = b + 48
	MA = *(*int32)(unsafe.Add(a, uint32(ug)))
	if 1073741823 < MA {
		n5 = uh
		he = jv
		n6 = ui
		goto bM
	}
	MB = MA + -1
	*(*int32)(unsafe.Add(a, uint32(ug))) = MB
	if MB != 0 {
		n5 = uh
		he = jv
		n6 = ui
		goto bM
	}
	m.Env.X_Py_Dealloc(m, ug)
	a = m.M
	n5 = uh
	he = jv
	n6 = ui
	goto bM
p4:
	MC = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < MC {
		goto q0
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = MC + 1
q0:
	azU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	jw = m.Env.PyObject_Vectorcall(m, azU, n6, n5, e4)
	a = m.M
	Fn3129(m, he)
	a = m.M
	MD = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < MD {
		goto gx
	}
	ME = MD + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = ME
	if ME != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
gx:
	uj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	MF = *(*int32)(unsafe.Add(a, uint32(uj)))
	if 1073741823 < MF {
		goto gy
	}
	MG = MF + -1
	*(*int32)(unsafe.Add(a, uint32(uj))) = MG
	if MG != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, uj)
	a = m.M
gy:
	uk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = uk
	if jw == uk {
		lr = b6
		ls = hd
		lt = uk
		lu = bI
		lv = b7
		goto Y
	}
	MH = 0
	Fn3198(m, jw, MH, MH)
	a = m.M
	MI = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < MI {
		cO = b6
		cP = hd
		cQ = bI
		cR = b7
		goto p
	}
	MJ = MI + -1
	*(*int32)(unsafe.Add(a, uint32(jw))) = MJ
	if MJ != 0 {
		cO = b6
		cP = hd
		cQ = bI
		cR = b7
		goto p
	}
	m.Env.X_Py_Dealloc(m, jw)
	a = m.M
	MK = b6
	ML = hd
	MM = bI
	MN = b7
	goto fK
gz:
	jG = 1598
	goto ah
gA:
	Pf = O4
	Pg = O5
	Ph = O6
	Pi = O7
	Pj = O8
	Pk = O9
	Pl = 0
	Pm = Pa
	goto fz
gB:
	O3 = 0
	O4 = OY
	O5 = OZ
	O6 = O0
	O7 = O1
	O8 = O3
	O9 = O3
	Pa = O2
	goto gA
A:
	OX = 0
	OY = fa
	OZ = fb
	O0 = OX
	O1 = OX
	O2 = fc
	goto gB
pS:
	NF = 0
	aAe = *(*int32)(unsafe.Add(a, uint32(ac)))
	NG = Fn3343(m, aY, aAe)
	a = m.M
	if NF <= NG {
		goto q1
	}
	fa = 1597
	fb = 0
	fc = NF
	goto A
pT:
	azV = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(azV)+uint32(_consts[74])))
	Nd = *(*int32)(unsafe.Add(a, uint32(un)))
	if 1073741823 < Nd {
		Ne = un
		goto q2
	}
	*(*int32)(unsafe.Add(a, uint32(un))) = Nd + 1
	azW = m.G1
	azX = *(*int32)(unsafe.Add(a, uint32(azW)+uint32(_consts[74])))
	Ne = azX
q2:
	*(*int32)(unsafe.Add(a, uint32(dK)+16)) = Ne
	Nf = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Nf {
		goto q3
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = Nf + 1
q3:
	*(*int32)(unsafe.Add(a, uint32(dK)+20)) = a4
	Ng = Fn3199(m, B, dK, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ng
	if Ng == 0 {
		uo = 0
		jH = 1587
		jI = uo
		jJ = uo
		jK = uo
		jL = dK
		goto ag
	}
	Nh = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < Nh {
		goto gC
	}
	Ni = Nh + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = Ni
	if Ni != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
gC:
	up = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Nj = *(*int32)(unsafe.Add(a, uint32(up)))
	if 1073741823 < Nj {
		goto gD
	}
	Nk = Nj + -1
	*(*int32)(unsafe.Add(a, uint32(up))) = Nk
	if Nk != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, up)
	a = m.M
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Nl = *(*int32)(unsafe.Add(a, uint32(n7)))
	if 1073741823 < Nl {
		goto q4
	}
	*(*int32)(unsafe.Add(a, uint32(n7))) = Nl + 1
q4:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n7
	Nm = m.G1
	azY = *(*int32)(unsafe.Add(a, uint32(Nm)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = azY
	Nn = 0
	azZ = *(*int32)(unsafe.Add(a, uint32(Nm)+uint32(_consts[42])))
	az0 = m.Env.PyObject_VectorcallMethod(m, azZ, b+48, int32(-2147483646), Nn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az0
	Fn3129(m, n7)
	a = m.M
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n8 == 0 {
		fa = 1588
		fb = 0
		fc = Nn
		goto A
	}
	No = *(*int32)(unsafe.Add(a, uint32(n8)))
	if 1073741823 < No {
		goto gE
	}
	Np = No + -1
	*(*int32)(unsafe.Add(a, uint32(n8))) = Np
	if Np != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, n8)
	a = m.M
gE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Nq = *(*int32)(unsafe.Add(a, uint32(n9)))
	if 1073741823 < Nq {
		goto q5
	}
	*(*int32)(unsafe.Add(a, uint32(n9))) = Nq + 1
q5:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n9
	Nr = m.G1
	az1 = *(*int32)(unsafe.Add(a, uint32(Nr)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az1
	uq = 0
	az2 = *(*int32)(unsafe.Add(a, uint32(Nr)+uint32(_consts[42])))
	az3 = m.Env.PyObject_VectorcallMethod(m, az2, b+48, int32(-2147483646), uq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az3
	Fn3129(m, n9)
	a = m.M
	oa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if oa == 0 {
		fa = 1589
		fb = 0
		fc = uq
		goto A
	}
	Ns = *(*int32)(unsafe.Add(a, uint32(oa)))
	if 1073741823 < Ns {
		goto gF
	}
	Nt = Ns + -1
	*(*int32)(unsafe.Add(a, uint32(oa))) = Nt
	if Nt != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, oa)
	a = m.M
gF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	az4 = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(az4)+uint32(_consts[8])))
	Nu = *(*int32)(unsafe.Add(a, uint32(ur)))
	if 1073741823 < Nu {
		ob = ur
		goto q6
	}
	*(*int32)(unsafe.Add(a, uint32(ur))) = Nu + 1
	az5 = m.G1
	az6 = *(*int32)(unsafe.Add(a, uint32(az5)+uint32(_consts[8])))
	ob = az6
q6:
	Nv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Nv {
		goto gG
	}
	Nw = Nv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Nw
	if Nw != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
gG:
	az7 = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(az7)+uint32(_consts[8])))
	Nx = *(*int32)(unsafe.Add(a, uint32(us)))
	if 1073741823 < Nx {
		Ny = us
		goto q7
	}
	*(*int32)(unsafe.Add(a, uint32(us))) = Nx + 1
	az8 = m.G1
	az9 = *(*int32)(unsafe.Add(a, uint32(az8)+uint32(_consts[8])))
	Ny = az9
q7:
	ut = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Ny
	Nz = *(*int32)(unsafe.Add(a, uint32(ut)))
	if 1073741823 < Nz {
		goto gH
	}
	NA = Nz + -1
	*(*int32)(unsafe.Add(a, uint32(ut))) = NA
	if NA != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, ut)
	a = m.M
gH:
	aAa = m.G1
	aAb = *(*int32)(unsafe.Add(a, uint32(aAa)+uint32(_consts[40])))
	oc = Fn3143(m, aAb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oc
	if oc == 0 {
		dL = 0
		E = f
		F = r
		G = d
		C = b
		H = c
		I = e
		J = ob
		K = 1592
		L = i
		v = dL
		w = dL
		x = dL
		y = dL
		z = dL
		A = dL
		N = d
		O = q
		P = n
		Q = o
		R = uq
		S = dL
		T = k
		U = l
		V = aY
		W = a4
		X = dL
		Y = g
		Z = B
		aa = D
		ab = h
		goto a
	}
	NB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < NB {
		goto gI
	}
	NC = NB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = NC
	if NC != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
gI:
	uu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = uu
	aAc = m.G1
	aAd = *(*int32)(unsafe.Add(a, uint32(aAc)+uint32(_consts[39])))
	uv = Fn3285(m, aY, aAd, 2, uu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = uv
	if uv == 0 {
		dM = 0
		E = oc
		F = r
		G = d
		C = b
		H = c
		I = e
		J = ob
		K = 1593
		L = i
		v = dM
		w = dM
		x = dM
		y = dM
		z = dM
		A = dM
		N = d
		O = q
		P = n
		Q = o
		R = uu
		S = dM
		T = k
		U = l
		V = aY
		W = a4
		X = dM
		Y = g
		Z = B
		aa = D
		ab = h
		goto a
	}
	uw = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = uv
	ND = *(*int32)(unsafe.Add(a, uint32(uw)))
	if 1073741823 < ND {
		goto gJ
	}
	NE = ND + -1
	*(*int32)(unsafe.Add(a, uint32(uw))) = NE
	if NE != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, uw)
	a = m.M
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	be = oc
	bf = r
	bg = d
	bh = ob
	bi = i
	bj = d
	bk = q
	bl = n
	bm = o
	bn = k
	bo = l
	bp = aY
	bq = a4
	br = g
	bs = h
	bt = e
	goto j
q1:
	if NG != 0 {
		og = aY
		goto av
	}
	od = *(*int32)(unsafe.Add(a, uint32(c)+20))
	NH = *(*int32)(unsafe.Add(a, uint32(od)))
	if 1073741823 < NH {
		goto q8
	}
	*(*int32)(unsafe.Add(a, uint32(od))) = NH + 1
q8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = od
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aY
	aAf = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aAf
	NI = m.G1
	aAg = *(*int32)(unsafe.Add(a, uint32(NI)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aAg
	aAh = *(*int32)(unsafe.Add(a, uint32(NI)+uint32(_consts[47])))
	NJ = 0
	aAi = m.Env.PyObject_VectorcallMethod(m, aAh, b+48, int32(-2147483644), NJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aAi
	Fn3129(m, od)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if e5 == NJ {
		goto gz
	}
	aAj = m.G23
	if e5 == aAj {
		goto gK
	}
	aAk = m.G24
	if e5 == aAk {
		goto gK
	}
	aAl = m.G5
	if e5 != aAl {
		goto q9
	}
gK:
	aAm = m.G23
	oe = e5
	NL = base.B2i32(e5 != aAm)
ra:
	NM = *(*int32)(unsafe.Add(a, uint32(oe)))
	if 1073741823 < NM {
		goto gL
	}
	NN = NM + -1
	*(*int32)(unsafe.Add(a, uint32(oe))) = NN
	if NN != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, oe)
	a = m.M
gL:
	NO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = NO
	if NL == NO {
		og = aY
		goto av
	}
	aAo = m.G1
	aAp = *(*int32)(unsafe.Add(a, uint32(aAo)+uint32(_consts[27])))
	NP = 0
	ux = Fn3285(m, aY, aAp, 1, NP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ux
	e6 = 1599
	if ux == NP {
		jG = e6
		goto ah
	}
	hh = 0
	aAq = *(*int32)(unsafe.Add(a, uint32(ac)))
	NQ = Fn3343(m, ux, aAq)
	a = m.M
	if NQ < hh {
		jF = e6
		goto aj
	}
	uy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	NR = *(*int32)(unsafe.Add(a, uint32(uy)))
	if 1073741823 < NR {
		goto gM
	}
	NS = NR + -1
	*(*int32)(unsafe.Add(a, uint32(uy))) = NS
	if NS != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, uy)
	a = m.M
gM:
	NT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = NT
	if NQ == NT {
		goto gN
	}
	aAr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	NU = Fn3150(m, aAr, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = NU
	if NU == 0 {
		jF = e6
		goto aj
	}
	aAs = m.G1
	aAt = *(*int32)(unsafe.Add(a, uint32(aAs)+uint32(_consts[31])))
	hi = Fn3143(m, aAt)
	a = m.M
	if hi == 0 {
		jF = e6
		goto aj
	}
	aAu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	NV = Fn3343(m, aAu, hi)
	a = m.M
	if 0 <= NV {
		goto rb
	}
	uz = 0
	jH = e6
	jI = uz
	jJ = uz
	jK = uz
	jL = hi
	goto ag
q9:
	NK = m.Env.PyObject_IsTrue(m, e5)
	a = m.M
	if NK < 0 {
		goto gz
	}
	aAn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	oe = aAn
	NL = base.B2i32(NK == 0)
	goto ra
aj:
	fa = jF
	fb = 0
	fc = hh
	goto A
gO:
	OW = 0
	fa = OV
	fb = OW
	fc = OW
	goto A
gN:
	aAy = m.G1
	N5 = *(*int32)(unsafe.Add(a, uint32(aAy)+uint32(_consts[87])))
	uC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aAz = *(*int32)(unsafe.Add(a, uint32(uC)+4))
	N6 = *(*int32)(unsafe.Add(a, uint32(aAz)+72))
	if N6 == 0 {
		goto rc
	}
	aAA = m.T0[N6].(func(*base.Module, int32, int32) int32)(m, uC, N5)
	a = m.M
	e7 = aAA
rd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e7
	if e7 != 0 {
		goto re
	}
	fa = 1601
	fb = 0
	fc = hh
	goto A
rb:
	NW = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < NW {
		goto gP
	}
	NX = NW + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = NX
	if NX != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
gP:
	if NV != 0 {
		N1 = 0
		goto gQ
	}
	aAv = m.G1
	aAw = *(*int32)(unsafe.Add(a, uint32(aAv)+uint32(_consts[33])))
	hj = Fn3143(m, aAw)
	a = m.M
	if hj == 0 {
		OV = e6
		goto gO
	}
	aAx = *(*int32)(unsafe.Add(a, uint32(b)+84))
	NY = Fn3343(m, aAx, hj)
	a = m.M
	if 0 <= NY {
		goto rf
	}
	uA = 0
	jH = e6
	jI = uA
	jJ = uA
	jK = uA
	jL = hj
	goto ag
gQ:
	uB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N2 = *(*int32)(unsafe.Add(a, uint32(uB)))
	if 1073741823 < N2 {
		goto gR
	}
	N3 = N2 + -1
	*(*int32)(unsafe.Add(a, uint32(uB))) = N3
	if N3 != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, uB)
	a = m.M
gR:
	N4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N4
	if N1 == N4 {
		og = aY
		goto av
	}
	goto gN
rf:
	NZ = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < NZ {
		goto gS
	}
	N0 = NZ + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = N0
	if N0 != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
gS:
	N1 = base.B2i32(NY == 0)
	goto gQ
rc:
	aAB = m.Env.PyObject_GetAttr(m, uC, N5)
	a = m.M
	e7 = aAB
	goto rd
re:
	N7 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < N7 {
		goto gT
	}
	N8 = N7 + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = N8
	if N8 != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
gT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aAC = m.G5
	if e7 != aAC {
		goto gU
	}
	e8 = 1602
	aAD = m.G1
	aAE = *(*int32)(unsafe.Add(a, uint32(aAD)+uint32(_consts[88])))
	dN = Fn3143(m, aAE)
	a = m.M
	if dN == 0 {
		jF = e8
		goto aj
	}
	aAF = m.G1
	N9 = *(*int32)(unsafe.Add(a, uint32(aAF)+uint32(_consts[89])))
	aAG = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	Oa = *(*int32)(unsafe.Add(a, uint32(aAG)+72))
	if Oa == 0 {
		goto rg
	}
	aAH = m.T0[Oa].(func(*base.Module, int32, int32) int32)(m, dN, N9)
	a = m.M
	bA = aAH
rh:
	if bA != 0 {
		goto ri
	}
	fa = e8
	fb = dN
	fc = hh
	goto A
gV:
	Pb = e8
	Pc = OU
	Pd = 0
	Pe = bA
	goto fA
gU:
	aA1 = m.G1
	OH = *(*int32)(unsafe.Add(a, uint32(aA1)+uint32(_consts[87])))
	uN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aA2 = *(*int32)(unsafe.Add(a, uint32(uN)+4))
	OI = *(*int32)(unsafe.Add(a, uint32(aA2)+72))
	if OI == 0 {
		goto rj
	}
	aA3 = m.T0[OI].(func(*base.Module, int32, int32) int32)(m, uN, OH)
	a = m.M
	bJ = aA3
rk:
	if bJ == 0 {
		goto gW
	}
	OJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < OJ {
		goto rl
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = OJ + 1
rl:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aY
	aA5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA5
	aA6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA6
	aA7 = m.G1
	aA8 = *(*int32)(unsafe.Add(a, uint32(aA7)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bJ
	OK = m.Env.PyObject_VectorcallMethod(m, aA8, b+48, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = OK
	OL = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < OL {
		cT = OK
		goto rm
	}
	uO = OL + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = uO
	if uO != 0 {
		ON = uO
		goto rn
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	OM = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < OM {
		goto gX
	}
	ON = OM
rn:
	OO = ON + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = OO
	if OO != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
gX:
	aA9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cT = aA9
rm:
	if cT == 0 {
		goto gW
	}
	Fn3129(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aBa = m.G5
	if cT == aBa {
		goto ro
	}
	OP = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < OP {
		goto rp
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = OP + 1
rp:
	uP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uP
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cT
	aBb = m.G1
	aBc = *(*int32)(unsafe.Add(a, uint32(aBb)+uint32(_consts[91])))
	OQ = m.Env.PyObject_VectorcallMethod(m, aBc, b+48, int32(-2147483647), uP)
	a = m.M
	Fn3129(m, cT)
	a = m.M
	if OQ != 0 {
		of = OQ
		goto bS
	}
	e9 = 0
	gd = r
	ge = 1604
	gf = e9
	gg = e9
	gh = e9
	gi = e9
	gj = e9
	gk = e9
	gl = d
	gm = uP
	gn = e9
	gp = aY
	gq = a4
	gr = cT
	goto w
rg:
	aAI = m.Env.PyObject_GetAttr(m, dN, N9)
	a = m.M
	bA = aAI
	goto rh
ri:
	Ob = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < Ob {
		goto gY
	}
	Oc = Ob + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = Oc
	if Oc != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
gY:
	aAJ = m.G1
	aAK = *(*int32)(unsafe.Add(a, uint32(aAJ)+uint32(_consts[88])))
	dO = Fn3143(m, aAK)
	a = m.M
	if dO == 0 {
		Od = 0
		OY = e8
		OZ = Od
		O0 = Od
		O1 = bA
		O2 = hh
		goto gB
	}
	aAL = m.G1
	Oe = *(*int32)(unsafe.Add(a, uint32(aAL)+uint32(_consts[92])))
	aAM = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	Of = *(*int32)(unsafe.Add(a, uint32(aAM)+72))
	if Of == 0 {
		goto rq
	}
	aAN = m.T0[Of].(func(*base.Module, int32, int32) int32)(m, dO, Oe)
	a = m.M
	cS = aAN
rr:
	if cS != 0 {
		goto rs
	}
	uD = 0
	O4 = e8
	O5 = uD
	O6 = uD
	O7 = bA
	O8 = uD
	O9 = dO
	Pa = hh
	goto gA
rq:
	aAO = m.Env.PyObject_GetAttr(m, dO, Oe)
	a = m.M
	cS = aAO
	goto rr
rs:
	Og = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < Og {
		goto gZ
	}
	Oh = Og + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = Oh
	if Oh != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
gZ:
	aAP = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	aAQ = m.G28
	if aAP == aAQ {
		goto rt
	}
	jC = cS
	Om = -2147483647
	On = dn
	uG = 0
ru:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uG
	aAR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aAR
	hk = Fn3151(m, jC, On, Om, 0)
	a = m.M
	Fn3129(m, uG)
	a = m.M
	Oo = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < Oo {
		goto g0
	}
	Op = Oo + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = Op
	if Op != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
g0:
	if hk != 0 {
		goto rv
	}
	OU = 0
	goto gV
rt:
	uE = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	uF = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	Oi = *(*int32)(unsafe.Add(a, uint32(uF)))
	if 1073741823 < Oi {
		goto rw
	}
	*(*int32)(unsafe.Add(a, uint32(uF))) = Oi + 1
rw:
	Oj = *(*int32)(unsafe.Add(a, uint32(uE)))
	if 1073741823 < Oj {
		goto rx
	}
	*(*int32)(unsafe.Add(a, uint32(uE))) = Oj + 1
rx:
	Ok = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < Ok {
		goto g1
	}
	Ol = Ok + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = Ol
	if Ol != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
g1:
	jC = uE
	Om = 2
	On = b + 48
	uG = uF
	goto ru
rv:
	aAS = m.G1
	aAT = *(*int32)(unsafe.Add(a, uint32(aAS)+uint32(_consts[93])))
	jD = m.Env.PyNumber_Add(m, hk, aAT)
	a = m.M
	if jD == 0 {
		OU = hk
		goto gV
	}
	Oq = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < Oq {
		goto g2
	}
	Or = Oq + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = Or
	if Or != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
g2:
	aAU = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	aAV = m.G28
	if aAU == aAV {
		goto ry
	}
	uJ = 0
	jE = bA
	Ow = dn
	Ox = -2147483647
rz:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uJ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jD
	aAW = Fn3151(m, jE, Ow, Ox, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aAW
	Fn3129(m, uJ)
	a = m.M
	Oy = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < Oy {
		goto g3
	}
	Oz = Oy + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = Oz
	if Oz != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
g3:
	OA = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < OA {
		goto g4
	}
	OB = OA + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = OB
	if OB != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
g4:
	uK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uK == 0 {
		OV = e8
		goto gO
	}
	aAX = m.G1
	OC = *(*int32)(unsafe.Add(a, uint32(aAX)+uint32(_consts[87])))
	uL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aAY = *(*int32)(unsafe.Add(a, uint32(uL)+4))
	OD = *(*int32)(unsafe.Add(a, uint32(aAY)+76))
	if OD == 0 {
		goto rA
	}
	aAZ = m.T0[OD].(func(*base.Module, int32, int32, int32) int32)(m, uL, OC, uK)
	a = m.M
	OE = aAZ
rB:
	if OE < 0 {
		jG = e8
		goto ah
	}
	uM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	OF = *(*int32)(unsafe.Add(a, uint32(uM)))
	if 1073741823 < OF {
		goto g5
	}
	OG = OF + -1
	*(*int32)(unsafe.Add(a, uint32(uM))) = OG
	if OG != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, uM)
	a = m.M
g5:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto gU
ry:
	uH = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	uI = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	Os = *(*int32)(unsafe.Add(a, uint32(uI)))
	if 1073741823 < Os {
		goto rC
	}
	*(*int32)(unsafe.Add(a, uint32(uI))) = Os + 1
rC:
	Ot = *(*int32)(unsafe.Add(a, uint32(uH)))
	if 1073741823 < Ot {
		goto rD
	}
	*(*int32)(unsafe.Add(a, uint32(uH))) = Ot + 1
rD:
	Ou = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < Ou {
		goto g6
	}
	Ov = Ou + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = Ov
	if Ov != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
g6:
	uJ = uI
	jE = uH
	Ow = b + 48
	Ox = 2
	goto rz
rA:
	aA0 = m.Env.PyObject_SetAttr(m, uL, OC, uK)
	a = m.M
	OE = aA0
	goto rB
rj:
	aA4 = m.Env.PyObject_GetAttr(m, uN, OH)
	a = m.M
	bJ = aA4
	goto rk
gW:
	jF = 1603
	goto aj
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = of
	OS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < OS {
		goto g7
	}
	OT = OS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = OT
	if OT != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
g7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	a5 = of
	bB = cT
	bC = aY
	goto fy
ro:
	aBd = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(aBd)+uint32(_consts[56])))
	OR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	if 1073741823 < OR {
		of = uQ
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(uQ))) = OR + 1
	aBe = m.G1
	aBf = *(*int32)(unsafe.Add(a, uint32(aBe)+uint32(_consts[56])))
	of = aBf
	goto bS
pR:
	if Pn == 0 {
		goto pN
	}
	aBi = m.G1
	Po = 0
	aBj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aBk = *(*int32)(unsafe.Add(a, uint32(aBi)+uint32(_consts[27])))
	fd = Fn3374(m, aBj, aBk, 1, Po)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fd
	if fd == 0 {
		Ug = 1607
		Uh = Po
		goto fq
	}
	Pp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Pp {
		goto g8
	}
	Pq = Pp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Pq
	if Pq != 0 {
		goto g8
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g8:
	Pr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Pr
	aBl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	uT = Fn3359(m, a5, aBl, Pr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = uT
	if uT != 0 {
		goto rE
	}
	fe = 0
	Pt = 1608
	Pu = fe
	Pv = fe
	Pw = fe
	Px = fe
	Py = fe
	Pz = fe
	PA = fe
rF:
	PB = 0
	E = f
	F = r
	G = fd
	C = b
	H = c
	I = e
	J = p
	K = Pt
	L = i
	v = Pu
	w = Pv
	x = Pw
	y = Px
	z = Py
	A = Pz
	N = d
	O = q
	P = n
	Q = o
	R = PA
	S = PB
	T = k
	U = l
	V = bC
	W = a5
	X = PB
	Y = bB
	Z = B
	aa = D
	ab = h
	goto a
rG:
	uV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	PC = *(*int32)(unsafe.Add(a, uint32(uV)))
	if 1073741823 < PC {
		goto g9
	}
	PD = PC + -1
	*(*int32)(unsafe.Add(a, uint32(uV))) = PD
	if PD != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, uV)
	a = m.M
g9:
	uW = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Ps
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	PE = *(*int32)(unsafe.Add(a, uint32(uW)))
	if 1073741823 < PE {
		goto ha
	}
	PF = PE + -1
	*(*int32)(unsafe.Add(a, uint32(uW))) = PF
	if PF != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, uW)
	a = m.M
ha:
	aBo = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aBp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	oh = Fn3150(m, aBo, aBp)
	a = m.M
	if oh != 0 {
		goto rH
	}
	dP = 0
	E = f
	F = r
	G = fd
	C = b
	H = c
	I = e
	J = p
	K = 1609
	L = i
	v = dP
	w = dP
	x = dP
	y = dP
	z = dP
	A = dP
	N = d
	O = q
	P = n
	Q = o
	R = uU
	S = dP
	T = k
	U = l
	V = bC
	W = a5
	X = dP
	Y = bB
	Z = B
	aa = D
	ab = h
	goto a
rE:
	uU = 0
	aBm = m.G1
	aBn = *(*int32)(unsafe.Add(a, uint32(aBm)+uint32(_consts[27])))
	Ps = Fn3374(m, uT, aBn, 1, uU)
	a = m.M
	if Ps != 0 {
		goto rG
	}
	hm = 0
	Pt = 1608
	Pu = hm
	Pv = hm
	Pw = hm
	Px = hm
	Py = hm
	Pz = hm
	PA = uU
	goto rF
rH:
	PG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < PG {
		bK = a5
		aZ = oh
		bL = bB
		ad = fd
		bM = bC
		goto au
	}
	PH = PG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = PH
	if PH != 0 {
		bK = a5
		aZ = oh
		bL = bB
		ad = fd
		bM = bC
		goto au
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bK = a5
	aZ = oh
	bL = bB
	ad = fd
	bM = bC
	goto au
pQ:
	jN = 1612
	aBw = m.G1
	aBx = *(*int32)(unsafe.Add(a, uint32(aBw)+uint32(_consts[94])))
	dQ = m.T0[PN].(func(*base.Module, int32, int32) int32)(m, PK, aBx)
	a = m.M
	if dQ == 0 {
		TT = r
		TU = jN
		TV = jM
		goto fu
	}
	aBy = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aBz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hn = Fn3393(m, aBy, aBz)
	a = m.M
	if hn == 0 {
		T1 = r
		T2 = jN
		T3 = jM
		T4 = 0
		T5 = dQ
		goto fs
	}
	aBA = m.G1
	aBB = *(*int32)(unsafe.Add(a, uint32(aBA)+uint32(_consts[27])))
	cU = Fn3285(m, hn, aBB, 1, 0)
	a = m.M
	if cU == 0 {
		PO = 0
		vA = r
		vB = jN
		vC = PO
		vD = PO
		vE = dQ
		vF = hn
		goto bK
	}
	PP = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < PP {
		goto hb
	}
	PQ = PP + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = PQ
	if PQ != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
hb:
	uZ = *(*int32)(unsafe.Add(a, uint32(j)))
	PR = *(*int32)(unsafe.Add(a, uint32(uZ)))
	if 1073741823 < PR {
		b8 = uZ
		goto rI
	}
	*(*int32)(unsafe.Add(a, uint32(uZ))) = PR + 1
	aBC = *(*int32)(unsafe.Add(a, uint32(j)))
	b8 = aBC
rI:
	PS = Fn3330(m, cU, b8)
	a = m.M
	if !(0 <= PS) {
		vA = r
		vB = jN
		vC = cU
		vD = 0
		vE = dQ
		vF = b8
		goto bK
	}
	if PS == 0 {
		goto rJ
	}
	PT = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < PT {
		goto rK
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = PT + 1
rK:
	aBD = *(*int32)(unsafe.Add(a, uint32(b8)))
	oi = cU
	u0 = aBD
rL:
	if 1073741823 < u0 {
		fg = oi
		goto bT
	}
	PW = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = PW
	if PW != 0 {
		fg = oi
		goto bT
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	fg = oi
bT:
	PX = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < PX {
		goto hc
	}
	PY = PX + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = PY
	if PY != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
hc:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fg
	aBE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aBE
	aBF = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aBF
	aBG = m.G1
	aBH = *(*int32)(unsafe.Add(a, uint32(aBG)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dQ
	PZ = 0
	b9 = m.Env.PyObject_VectorcallMethod(m, aBH, b+48, int32(-2147483644), PZ)
	a = m.M
	aBI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3129(m, aBI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = PZ
	P0 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < P0 {
		goto hd
	}
	P1 = P0 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = P1
	if P1 != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
hd:
	P2 = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < P2 {
		goto he
	}
	P3 = P2 + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = P3
	if P3 != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
he:
	if b9 != 0 {
		goto rM
	}
	Ug = jN
	Uh = 0
	goto fq
rJ:
	PU = *(*int32)(unsafe.Add(a, uint32(b8)))
	if !(PU <= 1073741823) {
		fg = b8
		goto bT
	}
	PV = PU + 1
	*(*int32)(unsafe.Add(a, uint32(b8))) = PV
	oi = b8
	u0 = PV
	goto rL
rM:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b9
	Fn3129(m, r)
	a = m.M
	aBJ = m.G1
	aBK = *(*int32)(unsafe.Add(a, uint32(aBJ)+uint32(_consts[56])))
	P4 = Fn3375(m, b9, aBK)
	a = m.M
	if !(0 <= P4) {
		TT = b9
		TU = 1613
		TV = 0
		goto fu
	}
	if P4 == 0 {
		jZ = d
		goto af
	}
	jO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P5 = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < P5 {
		goto rN
	}
	*(*int32)(unsafe.Add(a, uint32(jO))) = P5 + 1
rN:
	aBL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jP = 0
	jQ = Fn3286(m, aBL, jP, jP, b+92, ac, jP, jP, jP)
	a = m.M
	if jQ == 0 {
		jR = 0
		T7 = b9
		T8 = 1613
		T9 = jR
		Ua = jR
		Ub = jR
		Uc = jR
		Ud = jR
		Ue = jO
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jO
	aBM = m.G1
	aBN = *(*int32)(unsafe.Add(a, uint32(aBM)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jQ
	ca = m.Env.PyObject_VectorcallMethod(m, aBN, b+48, int32(-2147483646), int32(0))
	a = m.M
	Fn3129(m, jO)
	a = m.M
	P6 = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < P6 {
		goto hf
	}
	P7 = P6 + -1
	*(*int32)(unsafe.Add(a, uint32(jQ))) = P7
	if P7 != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, jQ)
	a = m.M
hf:
	P8 = 0
	if ca == 0 {
		fh = 0
		gd = b9
		ge = 1613
		gf = fh
		gg = fh
		gh = fh
		gi = fh
		gj = fh
		gk = fh
		gl = d
		gm = fh
		gn = P8
		gp = bC
		gq = a5
		gr = bB
		goto w
	}
	aBO = m.G23
	if ca == aBO {
		goto hg
	}
	aBP = m.G24
	if ca == aBP {
		goto hg
	}
	aBQ = m.G5
	if ca != aBQ {
		goto rO
	}
hg:
	aBR = m.G23
	TK = base.B2i32(ca == aBR)
	goto fw
rO:
	P9 = m.Env.PyObject_IsTrue(m, ca)
	a = m.M
	if 0 <= P9 {
		TK = P9
		goto fw
	}
	TW = b9
	TX = 1613
	TY = 0
	TZ = ca
	goto ft
hh:
	an4 = Tx
	an5 = Ty
	an6 = Tz
	an7 = TA
	an8 = TB
	an9 = TC
	aoa = TD
	aob = TE
	aoc = TF
	aod = TG
	aoe = TH
	aof = bM
	aog = bK
	aoh = TI
	aoi = aZ
	aoj = bL
	aok = TJ
	goto cv
B:
	jY = 0
	Tx = fu
	Ty = fv
	Tz = fw
	TA = fx
	TB = fy
	TC = jY
	TD = jY
	TE = jY
	TF = d
	TG = jY
	TH = jY
	TI = fz
	TJ = fA
	goto hh
M:
	fu = hP
	fv = hQ
	fw = hR
	fx = hS
	fy = 0
	fz = hT
	fA = hU
	goto B
N:
	Tw = 0
	hP = hL
	hQ = hM
	hR = Tw
	hS = Tw
	hT = hN
	hU = hO
	goto M
hi:
	Tx = Tk
	Ty = Tl
	Tz = Tm
	TA = Tn
	TB = To
	TC = Tp
	TD = Tq
	TE = Tr
	TF = Ts
	TG = 0
	TH = Tt
	TI = Tu
	TJ = Tv
	goto hh
bU:
	oL = 0
	Tk = vr
	Tl = vs
	Tm = vt
	Tn = vu
	To = oL
	Tp = oL
	Tq = oL
	Tr = oL
	Ts = d
	Tt = vv
	Tu = vw
	Tv = vx
	goto hi
O:
	Tj = 0
	vr = hG
	vs = hH
	vt = Tj
	vu = Tj
	vv = hI
	vw = hJ
	vx = hK
	goto bU
C:
	jX = 0
	vG = fq
	vH = fr
	vI = fs
	vJ = ft
	vK = jX
	vL = jX
	vM = jX
	vN = jX
	vO = jX
	goto bJ
D:
	fq = fn
	fr = fo
	fs = fp
	ft = 0
	goto C
bV:
	Ti = 0
	fn = vq
	fo = Ti
	fp = Ti
	goto D
aw:
	dX = oK
	dY = 0
	goto s
hj:
	E = f
	F = r
	G = ad
	C = b
	H = c
	I = aZ
	J = p
	K = S9
	L = i
	v = Ta
	w = Tb
	x = Tc
	y = Td
	z = Te
	A = Tf
	N = d
	O = q
	P = n
	Q = o
	R = Tg
	S = Th
	T = k
	U = l
	V = bM
	W = bK
	X = 0
	Y = bL
	Z = B
	aa = D
	ab = jU
	goto a
hk:
	jW = 0
	S9 = S5
	Ta = S6
	Tb = S7
	Tc = S8
	Td = jW
	Te = jW
	Tf = jW
	Tg = jW
	Th = jW
	goto hj
hl:
	S5 = S2
	S6 = S3
	S7 = S4
	S8 = 0
	goto hk
hm:
	fm = 0
	S9 = S0
	Ta = fm
	Tb = fm
	Tc = fm
	Td = fm
	Te = fm
	Tf = fm
	Tg = fm
	Th = S1
	goto hj
bW:
	be = vf
	bf = r
	bg = oA
	bh = oz
	bi = i
	bj = d
	bk = q
	bl = n
	bm = o
	bn = k
	bo = l
	bp = bM
	bq = bK
	br = bL
	bs = jU
	bt = aZ
	goto j
d:
	aDB = m.G1
	aDC = *(*int32)(unsafe.Add(a, uint32(aDB)+uint32(_consts[8])))
	SQ = 0
	SR = Fn3312(m, al, aDC, SQ)
	a = m.M
	if SQ <= SR {
		goto rP
	}
	hL = ao
	hM = 1708
	hN = ap
	hO = al
	goto N
q:
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	ao = cW
	ap = cY
	al = cZ
	goto d
pL:
	ol = 0
	aBY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Qj = Fn3390(m, ad, aBY)
	a = m.M
	if ol <= Qj {
		goto rQ
	}
	dX = 1629
	dY = ol
	goto s
pM:
	Qa = Fn3343(m, ho, aZ)
	a = m.M
	if !(0 <= Qa) {
		fn = 1622
		fo = 0
		fp = ho
		goto D
	}
	Qb = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < Qb {
		goto hn
	}
	Qc = Qb + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = Qc
	if Qc != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
hn:
	if Qa == 0 {
		goto rR
	}
	aBT = m.G1
	aBU = *(*int32)(unsafe.Add(a, uint32(aBT)+uint32(_consts[27])))
	Qd = 1
	oj = Fn3285(m, ad, aBU, Qd, Qd)
	a = m.M
	if oj != 0 {
		goto rS
	}
	dX = 1624
	dY = 0
	goto s
rR:
	aBV = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(aBV)+uint32(_consts[8])))
	Qg = *(*int32)(unsafe.Add(a, uint32(u1)))
	if 1073741823 < Qg {
		ok = u1
		goto rT
	}
	*(*int32)(unsafe.Add(a, uint32(u1))) = Qg + 1
	aBW = m.G1
	aBX = *(*int32)(unsafe.Add(a, uint32(aBW)+uint32(_consts[8])))
	ok = aBX
rT:
	Qh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < Qh {
		ao = f
		ap = h
		al = ok
		goto d
	}
	Qi = Qh + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = Qi
	if Qi == 0 {
		cW = f
		cX = ad
		cY = h
		cZ = ok
		goto q
	}
	ao = f
	ap = h
	al = ok
	goto d
rS:
	Qe = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < Qe {
		ao = f
		ap = h
		al = oj
		goto d
	}
	Qf = Qe + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = Qf
	if Qf == 0 {
		cW = f
		cX = ad
		cY = h
		cZ = oj
		goto q
	}
	ao = f
	ap = h
	al = oj
	goto d
rQ:
	if Qj == 0 {
		goto rU
	}
	aBZ = m.G1
	aB0 = *(*int32)(unsafe.Add(a, uint32(aBZ)+uint32(_consts[27])))
	Qk = 1
	ae = Fn3285(m, ad, aB0, Qk, Qk)
	a = m.M
	if ae != 0 {
		goto rV
	}
	dX = 1631
	dY = ol
	goto s
rU:
	aCA = m.G1
	aCB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aCC = *(*int32)(unsafe.Add(a, uint32(aCA)+uint32(_consts[27])))
	hu = Fn3285(m, aCB, aCC, 1, 0)
	a = m.M
	if hu != 0 {
		goto rW
	}
	vq = 1658
	goto bV
rV:
	Ql = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < Ql {
		goto ho
	}
	Qm = Ql + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = Qm
	if Qm != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ho:
	aB1 = m.G1
	aB2 = *(*int32)(unsafe.Add(a, uint32(aB1)+uint32(_consts[31])))
	hp = Fn3143(m, aB2)
	a = m.M
	if hp == 0 {
		hG = f
		hH = 1635
		hI = ol
		hJ = h
		hK = ae
		goto O
	}
	Qn = Fn3343(m, aZ, hp)
	a = m.M
	if !(0 <= Qn) {
		hP = f
		hQ = 1635
		hR = 0
		hS = hp
		hT = h
		hU = ae
		goto M
	}
	Qo = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < Qo {
		goto hp
	}
	Qp = Qo + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = Qp
	if Qp != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
hp:
	if Qn == 0 {
		goto rX
	}
	aB3 = m.G1
	aB4 = *(*int32)(unsafe.Add(a, uint32(aB3)+uint32(_consts[75])))
	hq = Fn3143(m, aB4)
	a = m.M
	if hq != 0 {
		goto rY
	}
	hL = f
	hM = 1636
	hN = h
	hO = ae
	goto N
rX:
	Qu = 1640
	aB5 = m.G1
	aB6 = *(*int32)(unsafe.Add(a, uint32(aB5)+uint32(_consts[33])))
	hr = Fn3143(m, aB6)
	a = m.M
	if hr != 0 {
		goto rZ
	}
	hG = f
	hH = Qu
	hI = 0
	hJ = h
	hK = ae
	goto O
rY:
	om = Fn3394(m, h, hq)
	a = m.M
	if om == 0 {
		hP = f
		hQ = 1636
		hR = 0
		hS = hq
		hT = h
		hU = ae
		goto M
	}
	Qq = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < Qq {
		goto hq
	}
	Qr = Qq + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = Qr
	if Qr != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
hq:
	Qs = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(Qs <= 1073741823) {
		ao = f
		ap = om
		al = ae
		goto d
	}
	Qt = Qs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Qt
	if Qt == 0 {
		cW = f
		cX = h
		cY = om
		cZ = ae
		goto q
	}
	ao = f
	ap = om
	al = ae
	goto d
rZ:
	Qv = Fn3343(m, aZ, hr)
	a = m.M
	if !(0 <= Qv) {
		Qw = 0
		fu = f
		fv = Qu
		fw = Qw
		fx = Qw
		fy = hr
		fz = h
		fA = ae
		goto B
	}
	Qx = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < Qx {
		goto hr
	}
	Qy = Qx + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = Qy
	if Qy != 0 {
		goto hr
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
hr:
	if Qv == 0 {
		goto r0
	}
	aB7 = m.G1
	aB8 = *(*int32)(unsafe.Add(a, uint32(aB7)+uint32(_consts[76])))
	hs = Fn3143(m, aB8)
	a = m.M
	if hs != 0 {
		goto r1
	}
	hL = f
	hM = 1641
	hN = h
	hO = ae
	goto N
r0:
	oo = 0
	aB9 = m.G1
	aCa = *(*int32)(unsafe.Add(a, uint32(aB9)+uint32(_consts[77])))
	QE = m.Env.PySequence_Contains(m, aCa, aZ)
	a = m.M
	if oo <= QE {
		goto r2
	}
	hG = f
	hH = 1644
	hI = oo
	hJ = h
	hK = ae
	goto O
r1:
	on = Fn3394(m, h, hs)
	a = m.M
	if on == 0 {
		Qz = 0
		fu = f
		fv = 1641
		fw = Qz
		fx = Qz
		fy = hs
		fz = h
		fA = ae
		goto B
	}
	QA = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < QA {
		goto hs
	}
	QB = QA + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = QB
	if QB != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
hs:
	QC = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(QC <= 1073741823) {
		ao = f
		ap = on
		al = ae
		goto d
	}
	QD = QC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = QD
	if QD == 0 {
		cW = f
		cX = h
		cY = on
		cZ = ae
		goto q
	}
	ao = f
	ap = on
	al = ae
	goto d
r2:
	if QE != 1 {
		goto r3
	}
	aCb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aCc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u2 = Fn3393(m, aCb, aCc)
	a = m.M
	if u2 != 0 {
		goto r4
	}
	hG = f
	hH = 1645
	hI = oo
	hJ = h
	hK = ae
	goto O
r3:
	aCx = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(aCx)+uint32(_consts[8])))
	Q6 = *(*int32)(unsafe.Add(a, uint32(u7)))
	if 1073741823 < Q6 {
		os = u7
		goto r5
	}
	*(*int32)(unsafe.Add(a, uint32(u7))) = Q6 + 1
	aCy = m.G1
	aCz = *(*int32)(unsafe.Add(a, uint32(aCy)+uint32(_consts[8])))
	os = aCz
r5:
	Q7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if Q7 <= 1073741823 {
		goto r6
	}
	ao = f
	ap = h
	al = os
	goto d
r4:
	dR = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dR == 0 {
		vr = f
		vs = 1645
		vt = 0
		vu = u2
		vv = oo
		vw = h
		vx = ae
		goto bU
	}
	aCd = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(aCd)+uint32(_consts[74])))
	QF = *(*int32)(unsafe.Add(a, uint32(u3)))
	if 1073741823 < QF {
		QG = u3
		goto r7
	}
	*(*int32)(unsafe.Add(a, uint32(u3))) = QF + 1
	aCe = m.G1
	aCf = *(*int32)(unsafe.Add(a, uint32(aCe)+uint32(_consts[74])))
	QG = aCf
r7:
	*(*int32)(unsafe.Add(a, uint32(dR)+20)) = u2
	*(*int32)(unsafe.Add(a, uint32(dR)+16)) = QG
	op = Fn3199(m, B, dR, 0)
	a = m.M
	if op == 0 {
		QH = 0
		fu = f
		fv = 1645
		fw = QH
		fx = QH
		fy = dR
		fz = h
		fA = ae
		goto B
	}
	QI = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < QI {
		goto ht
	}
	QJ = QI + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = QJ
	if QJ != 0 {
		goto ht
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
ht:
	QK = *(*int32)(unsafe.Add(a, uint32(op)))
	if 1073741823 < QK {
		goto hu
	}
	QL = QK + -1
	*(*int32)(unsafe.Add(a, uint32(op))) = QL
	if QL != 0 {
		goto hu
	}
	m.Env.X_Py_Dealloc(m, op)
	a = m.M
hu:
	aCg = m.G1
	QM = *(*int32)(unsafe.Add(a, uint32(aCg)+uint32(_consts[51])))
	u4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aCh = *(*int32)(unsafe.Add(a, uint32(u4)+4))
	QN = *(*int32)(unsafe.Add(a, uint32(aCh)+72))
	if QN == 0 {
		goto r8
	}
	aCi = m.T0[QN].(func(*base.Module, int32, int32) int32)(m, u4, QM)
	a = m.M
	cV = aCi
r9:
	if cV != 0 {
		goto sa
	}
	hL = f
	hM = 1646
	hN = h
	hO = ae
	goto N
r8:
	aCj = m.Env.PyObject_GetAttr(m, u4, QM)
	a = m.M
	cV = aCj
	goto r9
sa:
	aCk = m.G1
	QO = *(*int32)(unsafe.Add(a, uint32(aCk)+uint32(_consts[53])))
	aCl = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	QP = *(*int32)(unsafe.Add(a, uint32(aCl)+72))
	if QP == 0 {
		goto sb
	}
	aCm = m.T0[QP].(func(*base.Module, int32, int32) int32)(m, cV, QO)
	a = m.M
	fj = aCm
sc:
	if fj != 0 {
		goto sd
	}
	hP = f
	hQ = 1646
	hR = 0
	hS = cV
	hT = h
	hU = ae
	goto M
sb:
	aCn = m.Env.PyObject_GetAttr(m, cV, QO)
	a = m.M
	fj = aCn
	goto sc
sd:
	QQ = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < QQ {
		goto hv
	}
	QR = QQ + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = QR
	if QR != 0 {
		goto hv
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
hv:
	aCo = m.G1
	aCp = *(*int32)(unsafe.Add(a, uint32(aCo)+uint32(_consts[96])))
	oq = Fn3199(m, fj, aCp, 0)
	a = m.M
	if oq == 0 {
		QS = 0
		fu = f
		fv = 1646
		fw = QS
		fx = QS
		fy = fj
		fz = h
		fA = ae
		goto B
	}
	QT = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < QT {
		goto hw
	}
	QU = QT + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = QU
	if QU != 0 {
		goto hw
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
hw:
	QV = *(*int32)(unsafe.Add(a, uint32(oq)))
	if 1073741823 < QV {
		goto hx
	}
	QW = QV + -1
	*(*int32)(unsafe.Add(a, uint32(oq))) = QW
	if QW != 0 {
		goto hx
	}
	m.Env.X_Py_Dealloc(m, oq)
	a = m.M
hx:
	u5 = 0
	aCq = m.G1
	aCr = *(*int32)(unsafe.Add(a, uint32(aCq)+uint32(_consts[75])))
	ht = Fn3143(m, aCr)
	a = m.M
	if ht == 0 {
		hG = f
		hH = 1647
		hI = u5
		hJ = h
		hK = ae
		goto O
	}
	jS = Fn3394(m, h, ht)
	a = m.M
	if jS == 0 {
		vr = f
		vs = 1647
		vt = 0
		vu = ht
		vv = u5
		vw = h
		vx = ae
		goto bU
	}
	QX = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < QX {
		goto hy
	}
	QY = QX + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = QY
	if QY != 0 {
		goto hy
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
hy:
	QZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < QZ {
		goto hz
	}
	Q0 = QZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q0
	if Q0 != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
hz:
	aCs = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(aCs)+uint32(_consts[8])))
	Q1 = *(*int32)(unsafe.Add(a, uint32(u6)))
	if 1073741823 < Q1 {
		jT = u6
		goto se
	}
	*(*int32)(unsafe.Add(a, uint32(u6))) = Q1 + 1
	aCt = m.G1
	aCu = *(*int32)(unsafe.Add(a, uint32(aCt)+uint32(_consts[8])))
	jT = aCu
se:
	Q2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < Q2 {
		goto hA
	}
	Q3 = Q2 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = Q3
	if Q3 != 0 {
		goto hA
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
hA:
	aCv = m.G1
	aCw = *(*int32)(unsafe.Add(a, uint32(aCv)+uint32(_consts[37])))
	or = Fn3143(m, aCw)
	a = m.M
	if or == 0 {
		dS = 0
		E = f
		F = r
		G = jT
		C = b
		H = c
		I = aZ
		J = p
		K = 1649
		L = i
		v = dS
		w = dS
		x = dS
		y = dS
		z = dS
		A = dS
		N = d
		O = q
		P = n
		Q = o
		R = dS
		S = u5
		T = k
		U = l
		V = bM
		W = bK
		X = dS
		Y = bL
		Z = B
		aa = D
		ab = jS
		goto a
	}
	Q4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(Q4 <= 1073741823) {
		ao = or
		ap = jS
		al = jT
		goto d
	}
	Q5 = Q4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q5
	if Q5 == 0 {
		cW = or
		cX = f
		cY = jS
		cZ = jT
		goto q
	}
	ao = or
	ap = jS
	al = jT
	goto d
r6:
	Q8 = Q7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = Q8
	if Q8 == 0 {
		cW = f
		cX = ae
		cY = h
		cZ = os
		goto q
	}
	ao = f
	ap = h
	al = os
	goto d
rW:
	Q9 = Fn3390(m, ad, hu)
	a = m.M
	if !(0 <= Q9) {
		Ra = 0
		fq = 1658
		fr = Ra
		fs = Ra
		ft = hu
		goto C
	}
	Rb = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < Rb {
		goto hB
	}
	Rc = Rb + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = Rc
	if Rc != 0 {
		goto hB
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
hB:
	if Q9 == 0 {
		ao = f
		ap = h
		al = ad
		goto d
	}
	u8 = 1661
	aCD = m.G1
	aCE = *(*int32)(unsafe.Add(a, uint32(aCD)+uint32(_consts[75])))
	hv = Fn3143(m, aCE)
	a = m.M
	if hv == 0 {
		oK = u8
		goto aw
	}
	cb = Fn3391(m, h, hv, 0)
	a = m.M
	if cb == 0 {
		Rd = 0
		fq = u8
		fr = Rd
		fs = Rd
		ft = hv
		goto C
	}
	Re = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < Re {
		goto hC
	}
	Rf = Re + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = Rf
	if Rf != 0 {
		goto hC
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
hC:
	aCF = m.G23
	if cb == aCF {
		goto hD
	}
	aCG = m.G24
	if cb == aCG {
		goto hD
	}
	aCH = m.G5
	if cb != aCH {
		goto sf
	}
hD:
	aCI = m.G23
	Rh = base.B2i32(cb == aCI)
sg:
	Ri = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < Ri {
		goto hE
	}
	Rj = Ri + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = Rj
	if Rj != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
hE:
	if Rh == 0 {
		goto sh
	}
	Rk = 1663
	aCJ = m.G1
	aCK = *(*int32)(unsafe.Add(a, uint32(aCJ)+uint32(_consts[32])))
	hw = Fn3143(m, aCK)
	a = m.M
	if hw == 0 {
		oK = Rk
		goto aw
	}
	Rl = Fn3343(m, aZ, hw)
	a = m.M
	if 0 <= Rl {
		goto si
	}
	fn = Rk
	fo = 0
	fp = hw
	goto D
sf:
	Rg = m.Env.PyObject_IsTrue(m, cb)
	a = m.M
	if 0 <= Rg {
		Rh = Rg
		goto sg
	}
	fn = u8
	fo = 0
	fp = cb
	goto D
sh:
	vi = 1689
	aDe = m.G1
	aDf = *(*int32)(unsafe.Add(a, uint32(aDe)+uint32(_consts[76])))
	hB = Fn3143(m, aDf)
	a = m.M
	if hB == 0 {
		oK = vi
		goto aw
	}
	cc = Fn3391(m, h, hB, 0)
	a = m.M
	if cc != 0 {
		goto sj
	}
	fn = vi
	fo = 0
	fp = hB
	goto D
si:
	Rm = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < Rm {
		goto hF
	}
	Rn = Rm + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = Rn
	if Rn != 0 {
		goto hF
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
hF:
	if Rl == 0 {
		goto sk
	}
	aCL = m.G1
	aCM = *(*int32)(unsafe.Add(a, uint32(aCL)+uint32(_consts[75])))
	hx = Fn3143(m, aCM)
	a = m.M
	if hx != 0 {
		goto sl
	}
	vq = 1665
	goto bV
sk:
	aC9 = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(aC9)+uint32(_consts[8])))
	R2 = *(*int32)(unsafe.Add(a, uint32(vh)))
	if 1073741823 < R2 {
		fk = vh
		goto sm
	}
	*(*int32)(unsafe.Add(a, uint32(vh))) = R2 + 1
	aDa = m.G1
	aDb = *(*int32)(unsafe.Add(a, uint32(aDa)+uint32(_consts[8])))
	fk = aDb
sm:
	R3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < R3 {
		goto hG
	}
	R4 = R3 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = R4
	if R4 != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
hG:
	aDc = m.G1
	aDd = *(*int32)(unsafe.Add(a, uint32(aDc)+uint32(_consts[75])))
	hz = Fn3143(m, aDd)
	a = m.M
	if hz != 0 {
		goto sn
	}
	hL = f
	hM = 1685
	hN = h
	hO = fk
	goto N
sl:
	hy = m.Env.PyNumber_Invert(m, hx)
	a = m.M
	if hy == 0 {
		fn = 1665
		fo = 0
		fp = hx
		goto D
	}
	Ro = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < Ro {
		goto hH
	}
	Rp = Ro + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = Rp
	if Rp != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
hH:
	jU = Fn3391(m, h, hy, 1)
	a = m.M
	if jU == 0 {
		Rq = 0
		fq = 1665
		fr = Rq
		fs = Rq
		ft = hy
		goto C
	}
	Rr = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < Rr {
		goto hI
	}
	Rs = Rr + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = Rs
	if Rs != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
hI:
	Rt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Rt {
		goto hJ
	}
	Ru = Rt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Ru
	if Ru != 0 {
		goto hJ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
hJ:
	aCN = *(*int32)(unsafe.Add(a, uint32(j)))
	u9 = Fn3360(m, aCN, ad)
	a = m.M
	if u9 == 0 {
		Rv = 0
		S2 = 1668
		S3 = Rv
		S4 = Rv
		goto hl
	}
	dT = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dT == 0 {
		S2 = 1668
		S3 = 0
		S4 = u9
		goto hl
	}
	aCO = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(aCO)+uint32(_consts[74])))
	Rw = *(*int32)(unsafe.Add(a, uint32(va)))
	if 1073741823 < Rw {
		Rx = va
		goto so
	}
	*(*int32)(unsafe.Add(a, uint32(va))) = Rw + 1
	aCP = m.G1
	aCQ = *(*int32)(unsafe.Add(a, uint32(aCP)+uint32(_consts[74])))
	Rx = aCQ
so:
	*(*int32)(unsafe.Add(a, uint32(dT)+20)) = u9
	*(*int32)(unsafe.Add(a, uint32(dT)+16)) = Rx
	ot = Fn3199(m, B, dT, 0)
	a = m.M
	if ot == 0 {
		Ry = 0
		S5 = 1668
		S6 = Ry
		S7 = Ry
		S8 = dT
		goto hk
	}
	Rz = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < Rz {
		goto hK
	}
	RA = Rz + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = RA
	if RA != 0 {
		goto hK
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
hK:
	RB = *(*int32)(unsafe.Add(a, uint32(ot)))
	if 1073741823 < RB {
		goto hL
	}
	RC = RB + -1
	*(*int32)(unsafe.Add(a, uint32(ot))) = RC
	if RC != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, ot)
	a = m.M
hL:
	ou = *(*int32)(unsafe.Add(a, uint32(c)+32))
	RD = *(*int32)(unsafe.Add(a, uint32(ou)))
	if 1073741823 < RD {
		goto sp
	}
	*(*int32)(unsafe.Add(a, uint32(ou))) = RD + 1
sp:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ou
	RE = m.G1
	aCR = *(*int32)(unsafe.Add(a, uint32(RE)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aCR
	RF = 0
	aCS = *(*int32)(unsafe.Add(a, uint32(RE)+uint32(_consts[42])))
	ov = m.Env.PyObject_VectorcallMethod(m, aCS, b+48, int32(-2147483646), RF)
	a = m.M
	Fn3129(m, ou)
	a = m.M
	if ov == 0 {
		S0 = 1671
		S1 = RF
		goto hm
	}
	RG = *(*int32)(unsafe.Add(a, uint32(ov)))
	if 1073741823 < RG {
		goto hM
	}
	RH = RG + -1
	*(*int32)(unsafe.Add(a, uint32(ov))) = RH
	if RH != 0 {
		goto hM
	}
	m.Env.X_Py_Dealloc(m, ov)
	a = m.M
hM:
	ow = *(*int32)(unsafe.Add(a, uint32(c)+32))
	RI = *(*int32)(unsafe.Add(a, uint32(ow)))
	if 1073741823 < RI {
		goto sq
	}
	*(*int32)(unsafe.Add(a, uint32(ow))) = RI + 1
sq:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ow
	RJ = m.G1
	aCT = *(*int32)(unsafe.Add(a, uint32(RJ)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aCT
	ox = 0
	aCU = *(*int32)(unsafe.Add(a, uint32(RJ)+uint32(_consts[42])))
	oy = m.Env.PyObject_VectorcallMethod(m, aCU, b+48, int32(-2147483646), ox)
	a = m.M
	Fn3129(m, ow)
	a = m.M
	if oy == 0 {
		S0 = 1672
		S1 = ox
		goto hm
	}
	RK = *(*int32)(unsafe.Add(a, uint32(oy)))
	if 1073741823 < RK {
		goto hN
	}
	RL = RK + -1
	*(*int32)(unsafe.Add(a, uint32(oy))) = RL
	if RL != 0 {
		goto hN
	}
	m.Env.X_Py_Dealloc(m, oy)
	a = m.M
hN:
	aCV = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(aCV)+uint32(_consts[8])))
	RM = *(*int32)(unsafe.Add(a, uint32(vb)))
	if 1073741823 < RM {
		oz = vb
		goto sr
	}
	*(*int32)(unsafe.Add(a, uint32(vb))) = RM + 1
	aCW = m.G1
	aCX = *(*int32)(unsafe.Add(a, uint32(aCW)+uint32(_consts[8])))
	oz = aCX
sr:
	RN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < RN {
		goto hO
	}
	RO = RN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = RO
	if RO != 0 {
		goto hO
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
hO:
	aCY = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(aCY)+uint32(_consts[8])))
	RP = *(*int32)(unsafe.Add(a, uint32(vc)))
	if 1073741823 < RP {
		RQ = vc
		goto ss
	}
	*(*int32)(unsafe.Add(a, uint32(vc))) = RP + 1
	aCZ = m.G1
	aC0 = *(*int32)(unsafe.Add(a, uint32(aCZ)+uint32(_consts[8])))
	RQ = aC0
ss:
	vd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = RQ
	RR = *(*int32)(unsafe.Add(a, uint32(vd)))
	if 1073741823 < RR {
		goto hP
	}
	RS = RR + -1
	*(*int32)(unsafe.Add(a, uint32(vd))) = RS
	if RS != 0 {
		goto hP
	}
	m.Env.X_Py_Dealloc(m, vd)
	a = m.M
hP:
	aC1 = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(aC1)+uint32(_consts[8])))
	RT = *(*int32)(unsafe.Add(a, uint32(ve)))
	if 1073741823 < RT {
		oA = ve
		goto st
	}
	*(*int32)(unsafe.Add(a, uint32(ve))) = RT + 1
	aC2 = m.G1
	aC3 = *(*int32)(unsafe.Add(a, uint32(aC2)+uint32(_consts[8])))
	oA = aC3
st:
	RU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < RU {
		goto hQ
	}
	RV = RU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = RV
	if RV != 0 {
		goto hQ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
hQ:
	aC4 = m.G1
	aC5 = *(*int32)(unsafe.Add(a, uint32(aC4)+uint32(_consts[40])))
	vf = Fn3143(m, aC5)
	a = m.M
	if vf == 0 {
		dU = 0
		E = f
		F = r
		G = oA
		C = b
		H = c
		I = aZ
		J = oz
		K = 1678
		L = i
		v = dU
		w = dU
		x = dU
		y = dU
		z = dU
		A = dU
		N = d
		O = q
		P = n
		Q = o
		R = dU
		S = ox
		T = k
		U = l
		V = bM
		W = bK
		X = dU
		Y = bL
		Z = B
		aa = D
		ab = jU
		goto a
	}
	RW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < RW {
		goto hR
	}
	RX = RW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = RX
	if RX != 0 {
		goto hR
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
hR:
	aC6 = m.G1
	aC7 = *(*int32)(unsafe.Add(a, uint32(j)))
	aC8 = *(*int32)(unsafe.Add(a, uint32(aC6)+uint32(_consts[27])))
	RY = 1
	RZ = Fn3285(m, aC7, aC8, RY, RY)
	a = m.M
	if RZ == 0 {
		dV = 0
		E = vf
		F = r
		G = oA
		C = b
		H = c
		I = aZ
		J = oz
		K = 1679
		L = i
		v = dV
		w = dV
		x = dV
		y = dV
		z = dV
		A = dV
		N = d
		O = q
		P = n
		Q = o
		R = dV
		S = ox
		T = k
		U = l
		V = bM
		W = bK
		X = dV
		Y = bL
		Z = B
		aa = D
		ab = jU
		goto a
	}
	vg = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = RZ
	R0 = *(*int32)(unsafe.Add(a, uint32(vg)))
	if 1073741823 < R0 {
		goto bW
	}
	R1 = R0 + -1
	*(*int32)(unsafe.Add(a, uint32(vg))) = R1
	if R1 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, vg)
	a = m.M
	goto bW
sn:
	hA = m.Env.PyNumber_Invert(m, hz)
	a = m.M
	if hA == 0 {
		hP = f
		hQ = 1685
		hR = 0
		hS = hz
		hT = h
		hU = fk
		goto M
	}
	R5 = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < R5 {
		goto hS
	}
	R6 = R5 + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = R6
	if R6 != 0 {
		goto hS
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
hS:
	oB = Fn3391(m, h, hA, 1)
	a = m.M
	if oB == 0 {
		R7 = 0
		fu = f
		fv = 1685
		fw = R7
		fx = R7
		fy = hA
		fz = h
		fA = fk
		goto B
	}
	R8 = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < R8 {
		goto hT
	}
	R9 = R8 + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = R9
	if R9 != 0 {
		goto hT
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
hT:
	Sa = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(Sa <= 1073741823) {
		ao = f
		ap = oB
		al = fk
		goto d
	}
	Sb = Sa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Sb
	if Sb == 0 {
		cW = f
		cX = h
		cY = oB
		cZ = fk
		goto q
	}
	ao = f
	ap = oB
	al = fk
	goto d
sj:
	Sc = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < Sc {
		goto hU
	}
	Sd = Sc + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = Sd
	if Sd != 0 {
		goto hU
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
hU:
	aDg = m.G23
	if cc == aDg {
		goto hV
	}
	aDh = m.G24
	if cc == aDh {
		goto hV
	}
	aDi = m.G5
	if cc != aDi {
		goto su
	}
hV:
	aDj = m.G23
	Sg = base.B2i32(cc == aDj)
sv:
	Sh = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < Sh {
		goto hW
	}
	Si = Sh + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = Si
	if Si != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
hW:
	if Sg != 0 {
		goto sw
	}
	ao = f
	ap = h
	al = ad
	goto d
su:
	Se = m.Env.PyObject_IsTrue(m, cc)
	a = m.M
	if 0 <= Se {
		Sg = Se
		goto sv
	}
	Sf = 0
	fq = vi
	fr = Sf
	fs = Sf
	ft = cc
	goto C
sw:
	Sj = 1691
	aDk = m.G1
	aDl = *(*int32)(unsafe.Add(a, uint32(aDk)+uint32(_consts[33])))
	hC = Fn3143(m, aDl)
	a = m.M
	if hC == 0 {
		oK = Sj
		goto aw
	}
	Sk = Fn3343(m, aZ, hC)
	a = m.M
	if !(0 <= Sk) {
		Sl = 0
		fq = Sj
		fr = Sl
		fs = Sl
		ft = hC
		goto C
	}
	Sm = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < Sm {
		goto hX
	}
	Sn = Sm + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = Sn
	if Sn != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
hX:
	if Sk == 0 {
		goto sx
	}
	aDm = *(*int32)(unsafe.Add(a, uint32(j)))
	vj = Fn3360(m, aDm, ad)
	a = m.M
	if vj != 0 {
		goto sy
	}
	vq = 1693
	goto bV
sx:
	aDw = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(aDw)+uint32(_consts[8])))
	SG = *(*int32)(unsafe.Add(a, uint32(vm)))
	if 1073741823 < SG {
		fl = vm
		goto sz
	}
	*(*int32)(unsafe.Add(a, uint32(vm))) = SG + 1
	aDx = m.G1
	aDy = *(*int32)(unsafe.Add(a, uint32(aDx)+uint32(_consts[8])))
	fl = aDy
sz:
	SH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < SH {
		goto hY
	}
	SI = SH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = SI
	if SI != 0 {
		goto hY
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
hY:
	aDz = m.G1
	aDA = *(*int32)(unsafe.Add(a, uint32(aDz)+uint32(_consts[76])))
	hD = Fn3143(m, aDA)
	a = m.M
	if hD != 0 {
		goto sA
	}
	hL = f
	hM = 1702
	hN = h
	hO = fl
	goto N
sy:
	dW = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dW == 0 {
		So = 0
		fq = 1693
		fr = So
		fs = So
		ft = vj
		goto C
	}
	aDn = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(aDn)+uint32(_consts[74])))
	Sp = *(*int32)(unsafe.Add(a, uint32(vk)))
	if 1073741823 < Sp {
		Sq = vk
		goto sB
	}
	*(*int32)(unsafe.Add(a, uint32(vk))) = Sp + 1
	aDo = m.G1
	aDp = *(*int32)(unsafe.Add(a, uint32(aDo)+uint32(_consts[74])))
	Sq = aDp
sB:
	*(*int32)(unsafe.Add(a, uint32(dW)+20)) = vj
	*(*int32)(unsafe.Add(a, uint32(dW)+16)) = Sq
	oC = Fn3199(m, B, dW, 0)
	a = m.M
	if oC == 0 {
		fn = 1693
		fo = 0
		fp = dW
		goto D
	}
	Sr = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < Sr {
		goto hZ
	}
	Ss = Sr + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = Ss
	if Ss != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
hZ:
	St = *(*int32)(unsafe.Add(a, uint32(oC)))
	if 1073741823 < St {
		goto h0
	}
	Su = St + -1
	*(*int32)(unsafe.Add(a, uint32(oC))) = Su
	if Su != 0 {
		goto h0
	}
	m.Env.X_Py_Dealloc(m, oC)
	a = m.M
h0:
	oD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Sv = *(*int32)(unsafe.Add(a, uint32(oD)))
	if 1073741823 < Sv {
		goto sC
	}
	*(*int32)(unsafe.Add(a, uint32(oD))) = Sv + 1
sC:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oD
	Sw = m.G1
	aDq = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aDq
	Sx = 0
	aDr = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[42])))
	oE = m.Env.PyObject_VectorcallMethod(m, aDr, b+48, int32(-2147483646), Sx)
	a = m.M
	Fn3129(m, oD)
	a = m.M
	if oE == 0 {
		dX = 1696
		dY = Sx
		goto s
	}
	Sy = *(*int32)(unsafe.Add(a, uint32(oE)))
	if 1073741823 < Sy {
		goto h1
	}
	Sz = Sy + -1
	*(*int32)(unsafe.Add(a, uint32(oE))) = Sz
	if Sz != 0 {
		goto h1
	}
	m.Env.X_Py_Dealloc(m, oE)
	a = m.M
h1:
	oF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	SA = *(*int32)(unsafe.Add(a, uint32(oF)))
	if 1073741823 < SA {
		goto sD
	}
	*(*int32)(unsafe.Add(a, uint32(oF))) = SA + 1
sD:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oF
	SB = m.G1
	aDs = *(*int32)(unsafe.Add(a, uint32(SB)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aDs
	vl = 0
	aDt = *(*int32)(unsafe.Add(a, uint32(SB)+uint32(_consts[42])))
	oG = m.Env.PyObject_VectorcallMethod(m, aDt, b+48, int32(-2147483646), vl)
	a = m.M
	Fn3129(m, oF)
	a = m.M
	if oG == 0 {
		dX = 1697
		dY = vl
		goto s
	}
	SC = *(*int32)(unsafe.Add(a, uint32(oG)))
	if 1073741823 < SC {
		goto h2
	}
	SD = SC + -1
	*(*int32)(unsafe.Add(a, uint32(oG))) = SD
	if SD != 0 {
		goto h2
	}
	m.Env.X_Py_Dealloc(m, oG)
	a = m.M
h2:
	aDu = m.G1
	aDv = *(*int32)(unsafe.Add(a, uint32(aDu)+uint32(_consts[82])))
	oH = Fn3143(m, aDv)
	a = m.M
	if oH == 0 {
		dX = 1698
		dY = vl
		goto s
	}
	SE = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(SE <= 1073741823) {
		ao = oH
		ap = h
		al = ad
		goto d
	}
	SF = SE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = SF
	if SF == 0 {
		cW = oH
		cX = f
		cY = h
		cZ = ad
		goto q
	}
	ao = oH
	ap = h
	al = ad
	goto d
sA:
	hE = m.Env.PyNumber_Invert(m, hD)
	a = m.M
	if hE == 0 {
		SJ = 0
		fu = f
		fv = 1702
		fw = SJ
		fx = SJ
		fy = hD
		fz = h
		fA = fl
		goto B
	}
	SK = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < SK {
		goto h3
	}
	SL = SK + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = SL
	if SL != 0 {
		goto h3
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
h3:
	oI = Fn3391(m, h, hE, 1)
	a = m.M
	if oI == 0 {
		hP = f
		hQ = 1702
		hR = 0
		hS = hE
		hT = h
		hU = fl
		goto M
	}
	SM = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < SM {
		goto h4
	}
	SN = SM + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = SN
	if SN != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
h4:
	SO = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(SO <= 1073741823) {
		ao = f
		ap = oI
		al = fl
		goto d
	}
	SP = SO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = SP
	if SP != 0 {
		ao = f
		ap = oI
		al = fl
		goto d
	}
	cW = f
	cX = h
	cY = oI
	cZ = fl
	goto q
rP:
	if SR == 0 {
		goto h5
	}
	vn = 0
	aDD = m.G1
	aDE = *(*int32)(unsafe.Add(a, uint32(aDD)+uint32(_consts[8])))
	SS = Fn3395(m, d, aDE)
	a = m.M
	if vn <= SS {
		goto sE
	}
	hG = ao
	hH = 1708
	hI = vn
	hJ = ap
	hK = al
	goto O
ax:
	aJ = p
	aK = i
	aL = oJ
	aM = q
	aN = n
	aO = o
	aP = k
	aQ = l
	aR = bM
	aS = bK
	aT = ap
	aU = aZ
	aV = bL
	aW = ao
	aX = al
	goto g
h5:
	oJ = d
	goto ax
sE:
	if SS == 0 {
		goto h5
	}
	aDF = m.G1
	vo = *(*int32)(unsafe.Add(a, uint32(aDF)+uint32(_consts[8])))
	ST = *(*int32)(unsafe.Add(a, uint32(vo)))
	if 1073741823 < ST {
		jV = vo
		goto sF
	}
	*(*int32)(unsafe.Add(a, uint32(vo))) = ST + 1
	aDG = m.G1
	aDH = *(*int32)(unsafe.Add(a, uint32(aDG)+uint32(_consts[8])))
	jV = aDH
sF:
	SU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < SU {
		goto h6
	}
	SV = SU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = SV
	if SV != 0 {
		goto h6
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h6:
	aDI = m.G1
	aDJ = *(*int32)(unsafe.Add(a, uint32(j)))
	aDK = *(*int32)(unsafe.Add(a, uint32(aDI)+uint32(_consts[27])))
	SW = 1
	SX = Fn3374(m, aDJ, aDK, SW, SW)
	a = m.M
	if SX == 0 {
		hF = 0
		Tk = ao
		Tl = 1714
		Tm = hF
		Tn = hF
		To = hF
		Tp = hF
		Tq = hF
		Tr = hF
		Ts = jV
		Tt = vn
		Tu = ap
		Tv = al
		goto hi
	}
	vp = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = SX
	SY = *(*int32)(unsafe.Add(a, uint32(vp)))
	if 1073741823 < SY {
		oJ = jV
		goto ax
	}
	SZ = SY + -1
	*(*int32)(unsafe.Add(a, uint32(vp))) = SZ
	if SZ != 0 {
		oJ = jV
		goto ax
	}
	m.Env.X_Py_Dealloc(m, vp)
	a = m.M
	oJ = jV
	goto ax
pJ:
	TN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < TN {
		jZ = oM
		goto af
	}
	TO = TN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = TO
	if TO != 0 {
		jZ = oM
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	jZ = oM
	goto af
bX:
	d1 = 0
	E = f
	F = r
	G = d
	C = b
	H = c
	I = e
	J = p
	K = v5
	L = i
	v = d1
	w = d1
	x = d1
	y = d1
	z = d1
	A = d1
	N = s
	O = q
	P = n
	Q = o
	R = v6
	S = d1
	T = k
	U = l
	V = t
	W = u
	X = d1
	Y = g
	Z = B
	aa = D
	ab = vR
	goto a
bY:
	aJ = p
	aK = i
	aL = s
	aM = q
	aN = n
	aO = o
	aP = k
	aQ = l
	aR = t
	aS = u
	aT = vR
	aU = e
	aV = g
	aW = UX
	aX = d
	goto g
eI:
	aD2 = m.G1
	aD3 = *(*int32)(unsafe.Add(a, uint32(aD2)+uint32(_consts[75])))
	vT = Fn3143(m, aD3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = vT
	if vT == 0 {
		goto h7
	}
	U0 = 0
	cd = Fn3391(m, h, vT, U0)
	a = m.M
	if cd == U0 {
		goto h7
	}
	vU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	U1 = *(*int32)(unsafe.Add(a, uint32(vU)))
	if 1073741823 < U1 {
		goto h8
	}
	U2 = U1 + -1
	*(*int32)(unsafe.Add(a, uint32(vU))) = U2
	if U2 != 0 {
		goto h8
	}
	m.Env.X_Py_Dealloc(m, vU)
	a = m.M
h8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aD4 = m.G23
	if cd == aD4 {
		goto h9
	}
	aD5 = m.G24
	if cd == aD5 {
		goto h9
	}
	aD6 = m.G5
	if cd != aD6 {
		goto sG
	}
h9:
	aD7 = m.G23
	U4 = base.B2i32(cd == aD7)
sH:
	U5 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < U5 {
		goto ia
	}
	U6 = U5 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = U6
	if U6 != 0 {
		goto ia
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
ia:
	if U4 == 0 {
		goto sI
	}
	U7 = m.G1
	U8 = U7 + 892828
	U9 = *(*int32)(unsafe.Add(a, uint32(U7)+uint32(_consts[61])))
	Va = *(*int32)(unsafe.Add(a, uint32(U9)))
	if Va < 1073741824 {
		Vf = Va
		Vg = U8
		Vh = U9
		goto ib
	}
	vV = U8
ic:
	fE = *(*int32)(unsafe.Add(a, uint32(vV)))
	Fn3129(m, q)
	a = m.M
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Vi = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < Vi {
		goto sJ
	}
	*(*int32)(unsafe.Add(a, uint32(j0))) = Vi + 1
sJ:
	aD8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	vW = m.Env.PyNumber_Add(m, aD8, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = vW
	if vW != 0 {
		goto sK
	}
	j1 = 0
	lb = 1564
	lc = i
	ld = j0
	le = j1
	lf = j1
	lg = j1
	lh = j1
	li = j1
	lj = fE
	lk = n
	ll = o
	goto Z
oK:
	UI = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < UI {
		goto id
	}
	UJ = UI + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = UJ
	if UJ != 0 {
		goto id
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
id:
	if UH == 0 {
		goto eI
	}
	aDP = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(aDP)+uint32(_consts[8])))
	UK = *(*int32)(unsafe.Add(a, uint32(vQ)))
	if 1073741823 < UK {
		vR = vQ
		goto sL
	}
	*(*int32)(unsafe.Add(a, uint32(vQ))) = UK + 1
	aDQ = m.G1
	aDR = *(*int32)(unsafe.Add(a, uint32(aDQ)+uint32(_consts[8])))
	vR = aDR
sL:
	UL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < UL {
		goto ie
	}
	UM = UL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = UM
	if UM != 0 {
		goto ie
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ie:
	oN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oN
	UN = *(*int32)(unsafe.Add(a, uint32(oN)))
	if 1073741823 < UN {
		UO = oN
		goto sM
	}
	*(*int32)(unsafe.Add(a, uint32(oN))) = UN + 1
	aDS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	UO = aDS
sM:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = UO
	UP = m.G1
	aDT = *(*int32)(unsafe.Add(a, uint32(UP)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aDT
	vS = 0
	aDU = *(*int32)(unsafe.Add(a, uint32(UP)+uint32(_consts[42])))
	oO = m.Env.PyObject_VectorcallMethod(m, aDU, b+48, int32(-2147483646), vS)
	a = m.M
	aDV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3129(m, aDV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = vS
	if oO == 0 {
		v5 = 1559
		v6 = vS
		goto bX
	}
	UQ = *(*int32)(unsafe.Add(a, uint32(oO)))
	if 1073741823 < UQ {
		goto ig
	}
	UR = UQ + -1
	*(*int32)(unsafe.Add(a, uint32(oO))) = UR
	if UR != 0 {
		goto ig
	}
	m.Env.X_Py_Dealloc(m, oO)
	a = m.M
ig:
	oP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oP
	US = *(*int32)(unsafe.Add(a, uint32(oP)))
	if 1073741823 < US {
		UT = oP
		goto sN
	}
	*(*int32)(unsafe.Add(a, uint32(oP))) = US + 1
	aDW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	UT = aDW
sN:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = UT
	UU = m.G1
	aDX = *(*int32)(unsafe.Add(a, uint32(UU)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aDX
	oQ = 0
	aDY = *(*int32)(unsafe.Add(a, uint32(UU)+uint32(_consts[42])))
	oR = m.Env.PyObject_VectorcallMethod(m, aDY, b+48, int32(-2147483646), oQ)
	a = m.M
	aDZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3129(m, aDZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oQ
	if oR == 0 {
		v5 = 1560
		v6 = oQ
		goto bX
	}
	UV = *(*int32)(unsafe.Add(a, uint32(oR)))
	if 1073741823 < UV {
		goto ih
	}
	UW = UV + -1
	*(*int32)(unsafe.Add(a, uint32(oR))) = UW
	if UW != 0 {
		goto ih
	}
	m.Env.X_Py_Dealloc(m, oR)
	a = m.M
ih:
	aD0 = m.G1
	aD1 = *(*int32)(unsafe.Add(a, uint32(aD0)+uint32(_consts[82])))
	UX = Fn3143(m, aD1)
	a = m.M
	if UX == 0 {
		v5 = 1561
		v6 = oQ
		goto bX
	}
	UY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < UY {
		goto bY
	}
	UZ = UY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = UZ
	if UZ != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto bY
h7:
	aI = 1563
	goto f
sG:
	U3 = m.Env.PyObject_IsTrue(m, cd)
	a = m.M
	if 0 <= U3 {
		U4 = U3
		goto sH
	}
	aeJ = 1563
	aeK = cd
	goto dr
ib:
	*(*int32)(unsafe.Add(a, uint32(Vh))) = Vf + 1
	vV = Vg
	goto ic
sI:
	Vb = m.G1
	Vc = Vb + 892864
	Vd = *(*int32)(unsafe.Add(a, uint32(Vb)+uint32(_consts[97])))
	Ve = *(*int32)(unsafe.Add(a, uint32(Vd)))
	if 1073741823 < Ve {
		vV = Vc
		goto ic
	}
	Vf = Ve
	Vg = Vc
	Vh = Vd
	goto ib
sK:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	vX = m.G1
	aD9 = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD9
	aEa = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aEa
	aEb = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[42])))
	oS = m.Env.PyObject_VectorcallMethod(m, aEb, b+48, int32(-2147483643), int32(0))
	a = m.M
	Fn3129(m, j0)
	a = m.M
	vY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Vj = *(*int32)(unsafe.Add(a, uint32(vY)))
	if 1073741823 < Vj {
		goto ii
	}
	Vk = Vj + -1
	*(*int32)(unsafe.Add(a, uint32(vY))) = Vk
	if Vk != 0 {
		goto ii
	}
	m.Env.X_Py_Dealloc(m, vY)
	a = m.M
ii:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if oS == 0 {
		fF = 0
		gs = e
		gt = 1564
		gu = i
		gv = fF
		gw = fF
		gx = fF
		gy = fF
		gz = fF
		gA = fF
		gB = s
		gC = fE
		gD = n
		gE = o
		gF = fF
		gG = g
		goto v
	}
	Vl = *(*int32)(unsafe.Add(a, uint32(oS)))
	if 1073741823 < Vl {
		goto ij
	}
	Vm = Vl + -1
	*(*int32)(unsafe.Add(a, uint32(oS))) = Vm
	if Vm != 0 {
		goto ij
	}
	m.Env.X_Py_Dealloc(m, oS)
	a = m.M
ij:
	aEc = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(aEc)+uint32(_consts[8])))
	Vn = *(*int32)(unsafe.Add(a, uint32(vZ)))
	if 1073741823 < Vn {
		j2 = vZ
		goto sO
	}
	*(*int32)(unsafe.Add(a, uint32(vZ))) = Vn + 1
	aEd = m.G1
	aEe = *(*int32)(unsafe.Add(a, uint32(aEd)+uint32(_consts[8])))
	j2 = aEe
sO:
	Vo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Vo {
		goto ik
	}
	Vp = Vo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Vp
	if Vp != 0 {
		goto ik
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ik:
	aEf = m.G1
	Vq = *(*int32)(unsafe.Add(a, uint32(aEf)+uint32(_consts[51])))
	v0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aEg = *(*int32)(unsafe.Add(a, uint32(v0)+4))
	Vr = *(*int32)(unsafe.Add(a, uint32(aEg)+72))
	if Vr == 0 {
		goto sP
	}
	aEh = m.T0[Vr].(func(*base.Module, int32, int32) int32)(m, v0, Vq)
	a = m.M
	fG = aEh
sQ:
	if fG != 0 {
		goto sR
	}
	oT = 0
	VE = 1566
	VF = oT
	VG = oT
	VH = oT
	VI = oT
sS:
	j3 = 0
	E = f
	F = r
	G = d
	C = b
	H = c
	I = e
	J = p
	K = VE
	L = i
	v = VF
	w = VG
	x = VH
	y = VI
	z = j3
	A = j3
	N = s
	O = fE
	P = n
	Q = o
	R = j3
	S = j3
	T = k
	U = l
	V = t
	W = u
	X = j3
	Y = g
	Z = B
	aa = D
	ab = j2
	goto a
sP:
	aEi = m.Env.PyObject_GetAttr(m, v0, Vq)
	a = m.M
	fG = aEi
	goto sQ
sR:
	aEj = m.G1
	aEk = *(*int32)(unsafe.Add(a, uint32(aEj)+uint32(_consts[74])))
	aEl = *(*int32)(unsafe.Add(a, uint32(j)))
	aEm = m.Env.PyObject_SetItem(m, fG, aEk, aEl)
	a = m.M
	if !(0 <= aEm) {
		v1 = 0
		VE = 1566
		VF = v1
		VG = v1
		VH = v1
		VI = fG
		goto sS
	}
	Vs = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < Vs {
		goto il
	}
	Vt = Vs + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = Vt
	if Vt != 0 {
		goto il
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
il:
	aEn = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(aEn)+uint32(_consts[8])))
	Vu = *(*int32)(unsafe.Add(a, uint32(v2)))
	if 1073741823 < Vu {
		oU = v2
		goto sT
	}
	*(*int32)(unsafe.Add(a, uint32(v2))) = Vu + 1
	aEo = m.G1
	aEp = *(*int32)(unsafe.Add(a, uint32(aEo)+uint32(_consts[8])))
	oU = aEp
sT:
	Vv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Vv {
		goto im
	}
	Vw = Vv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Vw
	if Vw != 0 {
		goto im
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
im:
	Vx = 0
	aEq = m.G1
	aEr = *(*int32)(unsafe.Add(a, uint32(aEq)+uint32(_consts[72])))
	v3 = Fn3143(m, aEr)
	a = m.M
	if v3 == 0 {
		dZ = 0
		E = f
		F = r
		G = oU
		C = b
		H = c
		I = e
		J = p
		K = 1568
		L = i
		v = dZ
		w = dZ
		x = dZ
		y = dZ
		z = dZ
		A = dZ
		N = s
		O = fE
		P = n
		Q = o
		R = Vx
		S = dZ
		T = k
		U = l
		V = t
		W = u
		X = dZ
		Y = g
		Z = B
		aa = D
		ab = j2
		goto a
	}
	Vy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Vy {
		goto in
	}
	Vz = Vy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Vz
	if Vz != 0 {
		goto in
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
in:
	aEs = m.G1
	aEt = *(*int32)(unsafe.Add(a, uint32(j)))
	aEu = *(*int32)(unsafe.Add(a, uint32(aEs)+uint32(_consts[27])))
	VA = 1
	VB = Fn3374(m, aEt, aEu, VA, VA)
	a = m.M
	if VB == 0 {
		d0 = 0
		mc = e
		md = p
		me = 1569
		mf = i
		mg = d0
		mh = d0
		mi = d0
		mj = d0
		mk = d0
		ml = d0
		mm = s
		mn = fE
		mo = n
		mp = o
		mq = Vx
		mr = d0
		ms = k
		mt = l
		mu = t
		mv = u
		mw = d0
		mx = g
		my = j2
		mz = v3
		mA = oU
		goto R
	}
	v4 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = VB
	VC = *(*int32)(unsafe.Add(a, uint32(v4)))
	if 1073741823 < VC {
		goto io
	}
	VD = VC + -1
	*(*int32)(unsafe.Add(a, uint32(v4))) = VD
	if VD != 0 {
		goto io
	}
	m.Env.X_Py_Dealloc(m, v4)
	a = m.M
io:
	aJ = p
	aK = i
	aL = s
	aM = fE
	aN = n
	aO = o
	aP = k
	aQ = l
	aR = t
	aS = u
	aT = j2
	aU = e
	aV = g
	aW = v3
	aX = oU
	goto g
oI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c0
	VT = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < VT {
		VU = c0
		goto sU
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = VT + 1
	aEC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	VU = aEC
sU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = VU
	aED = m.G1
	aEE = *(*int32)(unsafe.Add(a, uint32(aED)+uint32(_consts[34])))
	VV = 0
	oW = m.Env.PyObject_VectorcallMethod(m, aEE, b+36, int32(-2147483646), VV)
	a = m.M
	aEF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3129(m, aEF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = VV
	VW = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < VW {
		goto ip
	}
	VX = VW + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = VX
	if VX != 0 {
		goto ip
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
ip:
	if oW == 0 {
		k7 = VS
		k8 = ce
		goto aa
	}
	VY = *(*int32)(unsafe.Add(a, uint32(oW)))
	if 1073741823 < VY {
		goto iq
	}
	VZ = VY + -1
	*(*int32)(unsafe.Add(a, uint32(oW))) = VZ
	if VZ != 0 {
		goto iq
	}
	m.Env.X_Py_Dealloc(m, oW)
	a = m.M
iq:
	aEG = m.G1
	aEH = *(*int32)(unsafe.Add(a, uint32(aEG)+uint32(_consts[35])))
	j4 = Fn3143(m, aEH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j4
	j5 = 1506
	if j4 == 0 {
		k7 = j5
		k8 = ce
		goto aa
	}
	aEI = *(*int32)(unsafe.Add(a, uint32(j4)+4))
	aEJ = m.G28
	if aEI == aEJ {
		goto sV
	}
	oX = -2147483647
	hZ = 0
	oY = dm
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hZ
	aEK = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aEK
	aEL = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(aEL)+uint32(_consts[36])))
	if fJ != 0 {
		goto sW
	}
	V4 = 0
	lC = e
	lD = j5
	lE = V4
	lF = V4
	lG = hZ
	lH = ce
	lI = g
	goto W
sV:
	wh = *(*int32)(unsafe.Add(a, uint32(j4)+8))
	j6 = *(*int32)(unsafe.Add(a, uint32(j4)+12))
	V0 = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < V0 {
		goto sX
	}
	*(*int32)(unsafe.Add(a, uint32(j6))) = V0 + 1
sX:
	V1 = *(*int32)(unsafe.Add(a, uint32(wh)))
	if 1073741823 < V1 {
		goto sY
	}
	*(*int32)(unsafe.Add(a, uint32(wh))) = V1 + 1
sY:
	wi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = wh
	wj = 2
	wk = b + 36
	V2 = *(*int32)(unsafe.Add(a, uint32(wi)))
	if 1073741823 < V2 {
		oX = wj
		hZ = j6
		oY = wk
		goto bZ
	}
	V3 = V2 + -1
	*(*int32)(unsafe.Add(a, uint32(wi))) = V3
	if V3 != 0 {
		oX = wj
		hZ = j6
		oY = wk
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, wi)
	a = m.M
	oX = wj
	hZ = j6
	oY = wk
	goto bZ
sW:
	V5 = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < V5 {
		goto sZ
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = V5 + 1
sZ:
	aEM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	j7 = m.Env.PyObject_Vectorcall(m, aEM, oY, oX, fJ)
	a = m.M
	Fn3129(m, hZ)
	a = m.M
	V6 = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < V6 {
		goto ir
	}
	V7 = V6 + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = V7
	if V7 != 0 {
		goto ir
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
ir:
	wl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	V8 = *(*int32)(unsafe.Add(a, uint32(wl)))
	if 1073741823 < V8 {
		goto is
	}
	V9 = V8 + -1
	*(*int32)(unsafe.Add(a, uint32(wl))) = V9
	if V9 != 0 {
		goto is
	}
	m.Env.X_Py_Dealloc(m, wl)
	a = m.M
is:
	Wa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Wa
	if j7 == 0 {
		Wb = 0
		lC = e
		lD = j5
		lE = Wb
		lF = Wb
		lG = Wa
		lH = ce
		lI = g
		goto W
	}
	oZ = 0
	Fn3198(m, j7, oZ, oZ)
	a = m.M
	Wc = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < Wc {
		goto ey
	}
	Wd = Wc + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = Wd
	if Wd != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
	wm = 0
	We = j5
	Wf = wm
	Wg = wm
	Wh = wm
	Wi = oZ
	Wj = ce
	goto ez
ak:
	ir = a1
	is = aH
	it = aG
	iu = j9
	goto I
it:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j9 = Wz
	goto ak
n4:
	aES = m.G1
	aET = *(*int32)(unsafe.Add(a, uint32(aES)+uint32(_consts[65])))
	o1 = Fn3143(m, aET)
	a = m.M
	if o1 != 0 {
		goto s0
	}
	h0 = 1483
	h1 = gK
	goto K
n5:
	wo = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Ws
	Wt = *(*int32)(unsafe.Add(a, uint32(wo)))
	if 1073741823 < Wt {
		goto iu
	}
	Wu = Wt + -1
	*(*int32)(unsafe.Add(a, uint32(wo))) = Wu
	if Wu != 0 {
		goto iu
	}
	m.Env.X_Py_Dealloc(m, wo)
	a = m.M
iu:
	aEQ = m.G1
	aER = *(*int32)(unsafe.Add(a, uint32(aEQ)+uint32(_consts[40])))
	o0 = Fn3143(m, aER)
	a = m.M
	if o0 == 0 {
		h0 = 1481
		h1 = gK
		goto K
	}
	Wv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Wv {
		j9 = o0
		goto ak
	}
	Ww = Wv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Ww
	if Ww != 0 {
		j9 = o0
		goto ak
	}
	Wz = o0
	goto it
s0:
	Wx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Wx {
		j9 = o1
		goto ak
	}
	Wy = Wx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Wy
	if Wy != 0 {
		j9 = o1
		goto ak
	}
	Wz = o1
	goto it
n1:
	aEZ = m.Env.PyObject_GetAttr(m, wq, WX)
	a = m.M
	bN = aEZ
	goto n2
n3:
	W0 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < W0 {
		goto s1
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = W0 + 1
s1:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ka
	aE0 = m.G1
	aE1 = *(*int32)(unsafe.Add(a, uint32(aE0)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bN
	W1 = m.Env.PyObject_VectorcallMethod(m, aE1, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W1
	W2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < W2 {
		kb = W1
		goto s2
	}
	wr = W2 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = wr
	if wr != 0 {
		W4 = wr
		goto s3
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	W3 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < W3 {
		goto iv
	}
	W4 = W3
s3:
	W5 = W4 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = W5
	if W5 != 0 {
		goto iv
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
iv:
	aE2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	kb = aE2
s2:
	if kb == 0 {
		Xx = WZ
		goto iw
	}
	W6 = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < W6 {
		goto ix
	}
	W7 = W6 + -1
	*(*int32)(unsafe.Add(a, uint32(kb))) = W7
	if W7 != 0 {
		goto ix
	}
	m.Env.X_Py_Dealloc(m, kb)
	a = m.M
ix:
	W8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W8
	W9 = 1472
	aE3 = m.G1
	aE4 = *(*int32)(unsafe.Add(a, uint32(aE3)+uint32(_consts[35])))
	d4 = Fn3143(m, aE4)
	a = m.M
	if d4 == W8 {
		Xx = W9
		goto iw
	}
	aE5 = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	aE6 = m.G28
	if aE5 == aE6 {
		goto s4
	}
	Xe = -2147483647
	o4 = 0
	h3 = d4
	Xf = dn
s5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ka
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o4
	aE7 = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(aE7)+uint32(_consts[36])))
	if fL != 0 {
		goto s6
	}
	Xn = o4
	Xo = h3
s7:
	Xp = 0
	Xs = Xp
	Xt = Xp
	Xu = Xn
	Xv = Xo
s8:
	Xw = 0
	lJ = e
	lK = W9
	lL = a1
	lM = Xs
	lN = Xt
	lO = Xu
	lP = Xv
	lQ = Xw
	lR = Xw
	lS = aH
	lT = aG
	lU = ka
	lV = g
	goto V
iw:
	h4 = 0
	cp = e
	cq = Xx
	cr = a1
	cs = h4
	ct = h4
	cu = h4
	cv = h4
	cw = h4
	cx = h4
	cy = aH
	cz = aG
	cA = ka
	cB = g
	goto n
s4:
	ws = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	wt = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	Xa = *(*int32)(unsafe.Add(a, uint32(wt)))
	if 1073741823 < Xa {
		goto s9
	}
	*(*int32)(unsafe.Add(a, uint32(wt))) = Xa + 1
s9:
	Xb = *(*int32)(unsafe.Add(a, uint32(ws)))
	if 1073741823 < Xb {
		goto ta
	}
	*(*int32)(unsafe.Add(a, uint32(ws))) = Xb + 1
ta:
	Xc = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < Xc {
		goto iy
	}
	Xd = Xc + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = Xd
	if Xd != 0 {
		goto iy
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
iy:
	Xe = 2
	o4 = wt
	h3 = ws
	Xf = b + 48
	goto s5
tb:
	wu = 0
	Fn3198(m, Xl, wu, wu)
	a = m.M
	wv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Xq = *(*int32)(unsafe.Add(a, uint32(wv)))
	if 1073741823 < Xq {
		goto iz
	}
	Xr = Xq + -1
	*(*int32)(unsafe.Add(a, uint32(wv))) = Xr
	if Xr != 0 {
		goto iz
	}
	m.Env.X_Py_Dealloc(m, wv)
	a = m.M
iz:
	o5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o5
	Xs = wu
	Xt = o5
	Xu = o5
	Xv = o5
	goto s8
s6:
	Xg = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < Xg {
		goto tc
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = Xg + 1
tc:
	aE8 = m.Env.PyObject_Vectorcall(m, h3, Xf, Xe, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE8
	Fn3129(m, o4)
	a = m.M
	Xh = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < Xh {
		goto iA
	}
	Xi = Xh + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = Xi
	if Xi != 0 {
		goto iA
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
iA:
	Xj = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < Xj {
		goto iB
	}
	Xk = Xj + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = Xk
	if Xk != 0 {
		goto iB
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
iB:
	Xl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Xl != 0 {
		goto tb
	}
	Xm = 0
	Xn = Xm
	Xo = Xm
	goto s7
iC:
	fQ = 0
	w9 = 1425
	xa = fQ
	xb = fQ
	xc = fQ
	xd = fQ
	xe = fQ
	xf = fQ
	xg = fQ
	xh = h7
	goto bt
iD:
	w1 = 0
	w9 = Z8
	xa = Z9
	xb = aaa
	xc = aab
	xd = w1
	xe = w1
	xf = w1
	xg = h8
	xh = h7
	goto bt
iE:
	w0 = 0
	Z8 = 1426
	Z9 = w0
	aaa = w0
	aab = w0
	goto iD
iF:
	Z7 = 0
	Z8 = 1426
	Z9 = Z7
	aaa = Z7
	aab = d5
	goto iD
iG:
	E = f
	F = r
	G = d
	C = b
	H = c
	I = e
	J = p
	K = Z1
	L = a0
	v = Z2
	w = Z3
	x = Z4
	y = Z5
	z = Z6
	A = 0
	N = s
	O = q
	P = n
	Q = o
	R = h8
	S = h7
	T = az
	U = ax
	V = t
	W = u
	X = kf
	Y = g
	Z = B
	aa = D
	ab = h
	goto a
iH:
	pp = 0
	Z1 = ZZ
	Z2 = pp
	Z3 = pp
	Z4 = pp
	Z5 = pp
	Z6 = Z0
	goto iG
iI:
	E = f
	F = r
	G = d
	C = b
	H = c
	I = e
	J = p
	K = ZT
	L = a0
	v = ZU
	w = ZV
	x = ZW
	y = ZX
	z = ZY
	A = 0
	N = s
	O = q
	P = n
	Q = o
	R = h8
	S = h7
	T = az
	U = ax
	V = t
	W = u
	X = kf
	Y = g
	Z = B
	aa = D
	ab = h
	goto a
iJ:
	ko = 0
	ZT = ZS
	ZU = ko
	ZV = ko
	ZW = ko
	ZX = ko
	ZY = ko
	goto iI
iK:
	po = 0
	ZT = o8
	ZU = po
	ZV = po
	ZW = po
	ZX = po
	ZY = pc
	goto iI
nB:
	aFC = *(*int32)(unsafe.Add(a, uint32(j)))
	ia = Fn3360(m, a0, aFC)
	a = m.M
	if ia != 0 {
		goto td
	}
	w2 = 1430
	goto bv
nC:
	XV = Fn3397(m, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = XV
	if XV == 0 {
		XW = 0
		w4 = 1424
		w5 = XW
		w6 = XW
		w7 = h6
		goto bu
	}
	XX = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < XX {
		goto iL
	}
	XY = XX + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = XY
	if XY != 0 {
		goto iL
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
iL:
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	XZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < XZ {
		goto te
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = XZ + 1
te:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	aE9 = m.G1
	aFa = *(*int32)(unsafe.Add(a, uint32(aE9)+uint32(_consts[4])))
	X0 = 0
	aFb = m.Env.PyObject_VectorcallMethod(m, aFa, b+48, int32(-2147483646), X0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aFb
	Fn3129(m, az)
	a = m.M
	X1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if X1 == X0 {
		goto iC
	}
	aFc = *(*int32)(unsafe.Add(a, uint32(j)))
	X2 = 0
	h8 = Fn3282(m, aFc, X1, X2)
	a = m.M
	if h8 == X2 {
		goto iC
	}
	ww = *(*int32)(unsafe.Add(a, uint32(b)+84))
	X3 = *(*int32)(unsafe.Add(a, uint32(ww)))
	if 1073741823 < X3 {
		goto iM
	}
	X4 = X3 + -1
	*(*int32)(unsafe.Add(a, uint32(ww))) = X4
	if X4 != 0 {
		goto iM
	}
	m.Env.X_Py_Dealloc(m, ww)
	a = m.M
iM:
	X5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X5
	aFd = m.G1
	o6 = m.Env.PyObject_Repr(m, h7)
	a = m.M
	if o6 == X5 {
		goto iE
	}
	aFe = *(*int32)(unsafe.Add(a, uint32(aFd)+uint32(_consts[67])))
	aFf = *(*int32)(unsafe.Add(a, uint32(o6)+4))
	aFg = m.G11
	if aFf == aFg {
		d5 = o6
		goto tf
	}
	X6 = Fn3308(m, o6, aFe)
	a = m.M
	if X6 == 0 {
		goto iE
	}
	d5 = X6
tf:
	aFh = m.G1
	aFi = Fn3368(m, h8)
	a = m.M
	aFj = *(*int32)(unsafe.Add(a, uint32(aFh)+uint32(_consts[38])))
	ke = Fn3308(m, aFi, aFj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ke
	if ke == 0 {
		goto iF
	}
	X7 = m.G1
	aFk = *(*int32)(unsafe.Add(a, uint32(X7)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aFk
	aFl = *(*int32)(unsafe.Add(a, uint32(X7)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aFl
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d5
	X8 = *(*int32)(unsafe.Add(a, uint32(d5)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ke
	aFm = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	aFn = *(*int32)(unsafe.Add(a, uint32(ke)+8))
	X9 = *(*int32)(unsafe.Add(a, uint32(ke)+16))
	Ya = 25
	Yb = 31
	Yc = 2
	Yd = 7
	kf = Fn3309(m, b+48, 4, aFm+aFn+38, X9<<(uint(Ya)%32)>>(uint(Yb)%32)+int32(uint32(X9)>>(uint(Yc)%32))&Yd|(X8<<(uint(Ya)%32)>>(uint(Yb)%32)+int32(uint32(X8)>>(uint(Yc)%32))&Yd))
	a = m.M
	if kf == 0 {
		goto iF
	}
	Ye = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < Ye {
		goto iN
	}
	Yf = Ye + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = Yf
	if Yf != 0 {
		goto iN
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
iN:
	wx = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Yg = *(*int32)(unsafe.Add(a, uint32(wx)))
	if 1073741823 < Yg {
		goto iO
	}
	Yh = Yg + -1
	*(*int32)(unsafe.Add(a, uint32(wx))) = Yh
	if Yh != 0 {
		goto iO
	}
	m.Env.X_Py_Dealloc(m, wx)
	a = m.M
iO:
	Yi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Yi
	aFo = m.G1
	Yj = *(*int32)(unsafe.Add(a, uint32(aFo)+uint32(_consts[63])))
	wy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aFp = *(*int32)(unsafe.Add(a, uint32(wy)+4))
	Yk = *(*int32)(unsafe.Add(a, uint32(aFp)+72))
	if Yk == Yi {
		goto tg
	}
	aFq = m.T0[Yk].(func(*base.Module, int32, int32) int32)(m, wy, Yj)
	a = m.M
	c1 = aFq
th:
	Yl = 1427
	if c1 != 0 {
		goto ti
	}
	ZZ = Yl
	Z0 = 0
	goto iH
tg:
	aFr = m.Env.PyObject_GetAttr(m, wy, Yj)
	a = m.M
	c1 = aFr
	goto th
ti:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c1
	Ym = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < Ym {
		Yn = c1
		goto tj
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = Ym + 1
	aFs = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Yn = aFs
tj:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kf
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Yn
	aFt = m.G1
	aFu = *(*int32)(unsafe.Add(a, uint32(aFt)+uint32(_consts[34])))
	Yo = 0
	o7 = m.Env.PyObject_VectorcallMethod(m, aFu, b+36, int32(-2147483646), Yo)
	a = m.M
	aFv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3129(m, aFv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Yo
	Yp = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < Yp {
		goto iP
	}
	Yq = Yp + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = Yq
	if Yq != 0 {
		goto iP
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
iP:
	if o7 == 0 {
		ZS = Yl
		goto iJ
	}
	Yr = *(*int32)(unsafe.Add(a, uint32(o7)))
	if 1073741823 < Yr {
		goto iQ
	}
	Ys = Yr + -1
	*(*int32)(unsafe.Add(a, uint32(o7))) = Ys
	if Ys != 0 {
		goto iQ
	}
	m.Env.X_Py_Dealloc(m, o7)
	a = m.M
iQ:
	aFw = m.G1
	aFx = *(*int32)(unsafe.Add(a, uint32(aFw)+uint32(_consts[35])))
	kg = Fn3143(m, aFx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kg
	o8 = 1428
	if kg == 0 {
		ZS = o8
		goto iJ
	}
	aFy = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	aFz = m.G28
	if aFy == aFz {
		goto tk
	}
	h9 = 0
	o9 = -2147483647
	pa = dm
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kf
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h9
	aFA = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(aFA)+uint32(_consts[36])))
	if fM != 0 {
		goto tl
	}
	YD = h9
tm:
	pb = 0
	Z1 = o8
	Z2 = pb
	Z3 = pb
	Z4 = YD
	Z5 = pb
	Z6 = pb
	goto iG
tk:
	wz = *(*int32)(unsafe.Add(a, uint32(kg)+8))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+12))
	Yt = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < Yt {
		goto tn
	}
	*(*int32)(unsafe.Add(a, uint32(kh))) = Yt + 1
tn:
	Yu = *(*int32)(unsafe.Add(a, uint32(wz)))
	if 1073741823 < Yu {
		goto to
	}
	*(*int32)(unsafe.Add(a, uint32(wz))) = Yu + 1
to:
	wA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = wz
	wB = 2
	wC = b + 36
	Yv = *(*int32)(unsafe.Add(a, uint32(wA)))
	if 1073741823 < Yv {
		h9 = kh
		o9 = wB
		pa = wC
		goto b0
	}
	Yw = Yv + -1
	*(*int32)(unsafe.Add(a, uint32(wA))) = Yw
	if Yw != 0 {
		h9 = kh
		o9 = wB
		pa = wC
		goto b0
	}
	m.Env.X_Py_Dealloc(m, wA)
	a = m.M
	h9 = kh
	o9 = wB
	pa = wC
	goto b0
tp:
	pc = 0
	Fn3198(m, ki, pc, pc)
	a = m.M
	YE = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < YE {
		goto iK
	}
	YF = YE + -1
	*(*int32)(unsafe.Add(a, uint32(ki))) = YF
	if YF != 0 {
		goto iK
	}
	m.Env.X_Py_Dealloc(m, ki)
	a = m.M
	ZZ = o8
	Z0 = pc
	goto iH
tl:
	Yx = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < Yx {
		goto tq
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = Yx + 1
tq:
	aFB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ki = m.Env.PyObject_Vectorcall(m, aFB, pa, o9, fM)
	a = m.M
	Fn3129(m, h9)
	a = m.M
	Yy = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < Yy {
		goto iR
	}
	Yz = Yy + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = Yz
	if Yz != 0 {
		goto iR
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
iR:
	wD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	YA = *(*int32)(unsafe.Add(a, uint32(wD)))
	if 1073741823 < YA {
		goto iS
	}
	YB = YA + -1
	*(*int32)(unsafe.Add(a, uint32(wD))) = YB
	if YB != 0 {
		goto iS
	}
	m.Env.X_Py_Dealloc(m, wD)
	a = m.M
iS:
	YC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = YC
	if ki != 0 {
		goto tp
	}
	YD = YC
	goto tm
td:
	YG = Fn3282(m, d, ia, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = YG
	if YG == 0 {
		wE = 0
		aac = 1430
		aad = wE
		aae = wE
		aaf = wE
		aag = ia
		goto dG
	}
	YH = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < YH {
		goto iT
	}
	YI = YH + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = YI
	if YI != 0 {
		goto iT
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
iT:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	YJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < YJ {
		goto iU
	}
	YK = YJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = YK
	if YK != 0 {
		goto iU
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
iU:
	wF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = wF
	aFD = m.G1
	aFE = *(*int32)(unsafe.Add(a, uint32(aFD)+uint32(_consts[56])))
	YL = Fn3312(m, ax, aFE, -1)
	a = m.M
	if wF <= YL {
		goto tr
	}
	wY = 1431
	wZ = wF
iV:
	fP = 0
	zT = wY
	zU = a0
	zV = fP
	zW = fP
	zX = fP
	zY = fP
	zZ = wZ
	z0 = fP
	z1 = fP
	z2 = fP
	z3 = az
	z4 = ax
	z5 = fN
	goto bh
tr:
	if YL == 0 {
		goto ts
	}
	wG = *(*int32)(unsafe.Add(a, uint32(ac)))
	YM = *(*int32)(unsafe.Add(a, uint32(wG)))
	if 1073741823 < YM {
		YN = wG
		goto tt
	}
	*(*int32)(unsafe.Add(a, uint32(wG))) = YM + 1
	aFF = *(*int32)(unsafe.Add(a, uint32(ac)))
	YN = aFF
tt:
	wH = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = YN
	YO = *(*int32)(unsafe.Add(a, uint32(wH)))
	if 1073741823 < YO {
		goto iW
	}
	YP = YO + -1
	*(*int32)(unsafe.Add(a, uint32(wH))) = YP
	if YP != 0 {
		goto iW
	}
	m.Env.X_Py_Dealloc(m, wH)
	a = m.M
iW:
	af = a0
	ag = az
	ah = ax
	ai = fN
	goto b
ts:
	pd = 0
	aFG = m.G1
	aFH = *(*int32)(unsafe.Add(a, uint32(aFG)+uint32(_consts[8])))
	YQ = Fn3312(m, fN, aFH, pd)
	a = m.M
	if !(pd <= YQ) {
		wY = 1436
		wZ = pd
		goto iV
	}
	if YQ == 0 {
		goto tu
	}
	aFI = m.G1
	aFJ = *(*int32)(unsafe.Add(a, uint32(j)))
	aFK = Fn3368(m, aFJ)
	a = m.M
	aFL = *(*int32)(unsafe.Add(a, uint32(aFI)+uint32(_consts[38])))
	wI = Fn3308(m, aFK, aFL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = wI
	if wI == 0 {
		goto iX
	}
	aFM = m.G1
	aFN = *(*int32)(unsafe.Add(a, uint32(aFM)+uint32(_consts[100])))
	kj = m.Env.PyUnicode_Concat(m, aFN, wI)
	a = m.M
	if kj == 0 {
		goto iX
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	YR = *(*int32)(unsafe.Add(a, uint32(wJ)))
	if 1073741823 < YR {
		goto iY
	}
	YS = YR + -1
	*(*int32)(unsafe.Add(a, uint32(wJ))) = YS
	if YS != 0 {
		goto iY
	}
	m.Env.X_Py_Dealloc(m, wJ)
	a = m.M
iY:
	YT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = YT
	aFO = m.G1
	YU = *(*int32)(unsafe.Add(a, uint32(aFO)+uint32(_consts[63])))
	wK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aFP = *(*int32)(unsafe.Add(a, uint32(wK)+4))
	YV = *(*int32)(unsafe.Add(a, uint32(aFP)+72))
	if YV == YT {
		goto tv
	}
	aFQ = m.T0[YV].(func(*base.Module, int32, int32) int32)(m, wK, YU)
	a = m.M
	c2 = aFQ
tw:
	YW = 1438
	if c2 != 0 {
		goto tx
	}
	ZD = YW
	ZE = 0
ty:
	pm = 0
	ZF = ZD
	ZG = pm
	ZH = pm
	ZI = pm
	ZJ = pm
	ZK = ZE
tz:
	wW = 0
	E = f
	F = r
	G = fN
	C = b
	H = c
	I = e
	J = p
	K = ZF
	L = a0
	v = ZG
	w = ZH
	x = ZI
	y = ZJ
	z = ZK
	A = wW
	N = s
	O = q
	P = n
	Q = o
	R = wW
	S = wW
	T = az
	U = ax
	V = t
	W = u
	X = kj
	Y = g
	Z = B
	aa = D
	ab = h
	goto a
iZ:
	wX = 0
	ab0 = ZM
	ab1 = a0
	ab2 = ZN
	ab3 = ZO
	ab4 = ZP
	ab5 = ZQ
	ab6 = ZR
	ab7 = wX
	ab8 = wX
	ab9 = wX
	aca = az
	acb = ax
	acc = fN
	goto dx
i0:
	pn = 0
	ZM = ZL
	ZN = pn
	ZO = pn
	ZP = pn
	ZQ = pn
	ZR = pd
	goto iZ
iX:
	ZL = 1437
	goto i0
i1:
	wV = 0
	E = f
	F = r
	G = fN
	C = b
	H = c
	I = e
	J = p
	K = Zx
	L = a0
	v = Zy
	w = Zz
	x = ZA
	y = ZB
	z = ZC
	A = wV
	N = s
	O = q
	P = n
	Q = o
	R = wV
	S = wV
	T = az
	U = ax
	V = t
	W = u
	X = kj
	Y = g
	Z = B
	aa = D
	ab = h
	goto a
i2:
	kn = 0
	Zx = Zw
	Zy = kn
	Zz = kn
	ZA = kn
	ZB = kn
	ZC = kn
	goto i1
i3:
	pl = 0
	Zx = pf
	Zy = pl
	Zz = pl
	ZA = pl
	ZB = pl
	ZC = pj
	goto i1
tu:
	Zh = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < Zh {
		goto tA
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = Zh + 1
tA:
	wQ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	Zi = *(*int32)(unsafe.Add(a, uint32(wQ)))
	if 1073741823 < Zi {
		goto i4
	}
	Zj = Zi + -1
	*(*int32)(unsafe.Add(a, uint32(wQ))) = Zj
	if Zj != 0 {
		goto i4
	}
	m.Env.X_Py_Dealloc(m, wQ)
	a = m.M
i4:
	d6 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d6 != 0 {
		goto tB
	}
	ZL = 1443
	goto i0
tv:
	aFR = m.Env.PyObject_GetAttr(m, wK, YU)
	a = m.M
	c2 = aFR
	goto tw
tx:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c2
	YX = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < YX {
		YY = c2
		goto tC
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = YX + 1
	aFS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	YY = aFS
tC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kj
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = YY
	aFT = m.G1
	aFU = *(*int32)(unsafe.Add(a, uint32(aFT)+uint32(_consts[34])))
	YZ = 0
	pe = m.Env.PyObject_VectorcallMethod(m, aFU, b+48, int32(-2147483646), YZ)
	a = m.M
	aFV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3129(m, aFV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = YZ
	Y0 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < Y0 {
		goto i5
	}
	Y1 = Y0 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = Y1
	if Y1 != 0 {
		goto i5
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
i5:
	if pe == 0 {
		Zw = YW
		goto i2
	}
	Y2 = *(*int32)(unsafe.Add(a, uint32(pe)))
	if 1073741823 < Y2 {
		goto i6
	}
	Y3 = Y2 + -1
	*(*int32)(unsafe.Add(a, uint32(pe))) = Y3
	if Y3 != 0 {
		goto i6
	}
	m.Env.X_Py_Dealloc(m, pe)
	a = m.M
i6:
	aFW = m.G1
	aFX = *(*int32)(unsafe.Add(a, uint32(aFW)+uint32(_consts[35])))
	kk = Fn3143(m, aFX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kk
	pf = 1439
	if kk == 0 {
		Zw = pf
		goto i2
	}
	aFY = *(*int32)(unsafe.Add(a, uint32(kk)+4))
	aFZ = m.G28
	if aFY == aFZ {
		goto tD
	}
	ib = 0
	pg = -2147483647
	ph = dn
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kj
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ib
	aF0 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF0
	aF1 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(aF1)+uint32(_consts[36])))
	if fO != 0 {
		goto tE
	}
	Ze = ib
tF:
	pi = 0
	ZF = pf
	ZG = Ze
	ZH = pi
	ZI = pi
	ZJ = pi
	ZK = pi
	goto tz
tD:
	wL = *(*int32)(unsafe.Add(a, uint32(kk)+8))
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+12))
	Y4 = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < Y4 {
		goto tG
	}
	*(*int32)(unsafe.Add(a, uint32(kl))) = Y4 + 1
tG:
	Y5 = *(*int32)(unsafe.Add(a, uint32(wL)))
	if 1073741823 < Y5 {
		goto tH
	}
	*(*int32)(unsafe.Add(a, uint32(wL))) = Y5 + 1
tH:
	wM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = wL
	wN = 2
	wO = b + 48
	Y6 = *(*int32)(unsafe.Add(a, uint32(wM)))
	if 1073741823 < Y6 {
		ib = kl
		pg = wN
		ph = wO
		goto b1
	}
	Y7 = Y6 + -1
	*(*int32)(unsafe.Add(a, uint32(wM))) = Y7
	if Y7 != 0 {
		ib = kl
		pg = wN
		ph = wO
		goto b1
	}
	m.Env.X_Py_Dealloc(m, wM)
	a = m.M
	ib = kl
	pg = wN
	ph = wO
	goto b1
tI:
	pj = 0
	Fn3198(m, km, pj, pj)
	a = m.M
	Zf = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < Zf {
		goto i3
	}
	Zg = Zf + -1
	*(*int32)(unsafe.Add(a, uint32(km))) = Zg
	if Zg != 0 {
		goto i3
	}
	m.Env.X_Py_Dealloc(m, km)
	a = m.M
	ZD = pf
	ZE = pj
	goto ty
tE:
	Y8 = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < Y8 {
		goto tJ
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = Y8 + 1
tJ:
	aF2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	km = m.Env.PyObject_Vectorcall(m, aF2, ph, pg, fO)
	a = m.M
	Fn3129(m, ib)
	a = m.M
	Y9 = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < Y9 {
		goto i7
	}
	Za = Y9 + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = Za
	if Za != 0 {
		goto i7
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
i7:
	wP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Zb = *(*int32)(unsafe.Add(a, uint32(wP)))
	if 1073741823 < Zb {
		goto i8
	}
	Zc = Zb + -1
	*(*int32)(unsafe.Add(a, uint32(wP))) = Zc
	if Zc != 0 {
		goto i8
	}
	m.Env.X_Py_Dealloc(m, wP)
	a = m.M
i8:
	Zd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Zd
	if km != 0 {
		goto tI
	}
	Ze = Zd
	goto tF
tB:
	aF3 = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(aF3)+uint32(_consts[26])))
	Zk = *(*int32)(unsafe.Add(a, uint32(wR)))
	if 1073741823 < Zk {
		Zl = wR
		goto tK
	}
	*(*int32)(unsafe.Add(a, uint32(wR))) = Zk + 1
	aF4 = m.G1
	aF5 = *(*int32)(unsafe.Add(a, uint32(aF4)+uint32(_consts[26])))
	Zl = aF5
tK:
	*(*int32)(unsafe.Add(a, uint32(d6)+16)) = Zl
	wS = *(*int32)(unsafe.Add(a, uint32(j)))
	Zm = *(*int32)(unsafe.Add(a, uint32(wS)))
	if 1073741823 < Zm {
		Zn = wS
		goto tL
	}
	*(*int32)(unsafe.Add(a, uint32(wS))) = Zm + 1
	aF6 = *(*int32)(unsafe.Add(a, uint32(j)))
	Zn = aF6
tL:
	*(*int32)(unsafe.Add(a, uint32(d6)+20)) = Zn
	Zo = Fn3199(m, B, d6, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Zo
	if Zo == 0 {
		pk = 0
		ZM = 1443
		ZN = pk
		ZO = pk
		ZP = pk
		ZQ = d6
		ZR = pk
		goto iZ
	}
	Zp = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < Zp {
		goto i9
	}
	Zq = Zp + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = Zq
	if Zq != 0 {
		goto i9
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
i9:
	wT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Zr = *(*int32)(unsafe.Add(a, uint32(wT)))
	if 1073741823 < Zr {
		goto ja
	}
	Zs = Zr + -1
	*(*int32)(unsafe.Add(a, uint32(wT))) = Zs
	if Zs != 0 {
		goto ja
	}
	m.Env.X_Py_Dealloc(m, wT)
	a = m.M
ja:
	Zt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Zt
	aF7 = m.G1
	aF8 = *(*int32)(unsafe.Add(a, uint32(aF7)+uint32(_consts[50])))
	wU = Fn3143(m, aF8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = wU
	if wU == 0 {
		wY = 1446
		wZ = Zt
		goto iV
	}
	Zu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Zu {
		goto jb
	}
	Zv = Zu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Zv
	if Zv != 0 {
		goto jb
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
jb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	a9 = a0
	ba = az
	bb = ax
	bc = wU
	bd = fN
	goto h
nu:
	aGm = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(aGm)+uint32(_consts[8])))
	aaX = *(*int32)(unsafe.Add(a, uint32(xm)))
	if 1073741823 < aaX {
		fR = xm
		goto tM
	}
	*(*int32)(unsafe.Add(a, uint32(xm))) = aaX + 1
	aGn = m.G1
	aGo = *(*int32)(unsafe.Add(a, uint32(aGn)+uint32(_consts[8])))
	fR = aGo
tM:
	aaY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aaY {
		goto jc
	}
	aaZ = aaY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aaZ
	if aaZ != 0 {
		goto jc
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
jc:
	aGp = m.G1
	aGq = *(*int32)(unsafe.Add(a, uint32(aGp)+uint32(_consts[31])))
	ie = Fn3143(m, aGq)
	a = m.M
	if ie != 0 {
		goto tN
	}
	py = 0
	abV = 1383
	abW = py
	abX = py
	abY = py
	abZ = py
tO:
	pM = 0
	ab0 = abV
	ab1 = i
	ab2 = abW
	ab3 = abX
	ab4 = abY
	ab5 = abZ
	ab6 = pM
	ab7 = pM
	ab8 = pM
	ab9 = pM
	aca = k
	acb = l
	acc = fR
	goto dx
nw:
	aaK = *(*int32)(unsafe.Add(a, uint32(pv)))
	if 1073741823 < aaK {
		goto jd
	}
	aaL = aaK + -1
	*(*int32)(unsafe.Add(a, uint32(pv))) = aaL
	if aaL != 0 {
		goto jd
	}
	m.Env.X_Py_Dealloc(m, pv)
	a = m.M
jd:
	aGb = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(aGb)+uint32(_consts[39])))
	aaM = *(*int32)(unsafe.Add(a, uint32(xi)))
	if 1073741823 < aaM {
		pw = xi
		goto tP
	}
	*(*int32)(unsafe.Add(a, uint32(xi))) = aaM + 1
	aGc = m.G1
	aGd = *(*int32)(unsafe.Add(a, uint32(aGc)+uint32(_consts[39])))
	pw = aGd
tP:
	aaN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aaN {
		goto je
	}
	aaO = aaN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aaO
	if aaO != 0 {
		goto je
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
je:
	aGe = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(aGe)+uint32(_consts[8])))
	aaP = *(*int32)(unsafe.Add(a, uint32(xj)))
	if 1073741823 < aaP {
		px = xj
		goto tQ
	}
	*(*int32)(unsafe.Add(a, uint32(xj))) = aaP + 1
	aGf = m.G1
	aGg = *(*int32)(unsafe.Add(a, uint32(aGf)+uint32(_consts[8])))
	px = aGg
tQ:
	aaQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aaQ {
		goto jf
	}
	aaR = aaQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aaR
	if aaR != 0 {
		goto jf
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
jf:
	aGh = m.G1
	aGi = *(*int32)(unsafe.Add(a, uint32(aGh)+uint32(_consts[73])))
	xk = Fn3143(m, aGi)
	a = m.M
	if xk == 0 {
		d8 = 0
		E = f
		F = r
		G = pw
		C = b
		H = c
		I = e
		J = p
		K = 1375
		L = i
		v = d8
		w = d8
		x = d8
		y = pu
		z = d8
		A = d8
		N = s
		O = q
		P = n
		Q = o
		R = d8
		S = d8
		T = k
		U = l
		V = t
		W = u
		X = d8
		Y = g
		Z = B
		aa = D
		ab = px
		goto a
	}
	aaS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aaS {
		goto jg
	}
	aaT = aaS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aaT
	if aaT != 0 {
		goto jg
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
jg:
	aGj = m.G1
	aGk = *(*int32)(unsafe.Add(a, uint32(j)))
	aGl = *(*int32)(unsafe.Add(a, uint32(aGj)+uint32(_consts[39])))
	aaU = Fn3285(m, aGk, aGl, 2, 1)
	a = m.M
	if aaU == 0 {
		d9 = 0
		E = xk
		F = r
		G = pw
		C = b
		H = c
		I = e
		J = p
		K = 1376
		L = i
		v = d9
		w = d9
		x = d9
		y = pu
		z = d9
		A = d9
		N = s
		O = q
		P = n
		Q = o
		R = d9
		S = d9
		T = k
		U = l
		V = t
		W = u
		X = d9
		Y = g
		Z = B
		aa = D
		ab = px
		goto a
	}
	xl = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aaU
	aaV = *(*int32)(unsafe.Add(a, uint32(xl)))
	if 1073741823 < aaV {
		goto br
	}
	aaW = aaV + -1
	*(*int32)(unsafe.Add(a, uint32(xl))) = aaW
	if aaW != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, xl)
	a = m.M
	goto br
tN:
	aa0 = Fn3369(m, e, ie)
	a = m.M
	if !(0 <= aa0) {
		xn = 0
		abV = 1383
		abW = xn
		abX = xn
		abY = xn
		abZ = ie
		goto tO
	}
	aa1 = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < aa1 {
		goto jh
	}
	aa2 = aa1 + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = aa2
	if aa2 != 0 {
		goto jh
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
jh:
	if aa0 != 0 {
		goto tR
	}
	bO = p
b2:
	aGH = m.G1
	abu = *(*int32)(unsafe.Add(a, uint32(aGH)+uint32(_consts[51])))
	xy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aGI = *(*int32)(unsafe.Add(a, uint32(xy)+4))
	abv = *(*int32)(unsafe.Add(a, uint32(aGI)+72))
	if abv == 0 {
		goto tS
	}
	aGJ = m.T0[abv].(func(*base.Module, int32, int32) int32)(m, xy, abu)
	a = m.M
	fU = aGJ
tT:
	abw = 1390
	if fU == 0 {
		xH = abw
		xI = bO
		goto b3
	}
	aGL = m.G1
	aGM = *(*int32)(unsafe.Add(a, uint32(aGL)+uint32(_consts[26])))
	aGN = *(*int32)(unsafe.Add(a, uint32(j)))
	aGO = m.Env.PyObject_SetItem(m, fU, aGM, aGN)
	a = m.M
	if 0 <= aGO {
		goto tU
	}
	xz = 0
	pD = abw
	pE = xz
	pF = xz
	pG = xz
	pH = fU
	pI = bO
b4:
	ku = 0
	E = f
	F = r
	G = fR
	C = b
	H = c
	I = e
	J = pI
	K = pD
	L = i
	v = pE
	w = pF
	x = pG
	y = pH
	z = ku
	A = ku
	N = s
	O = q
	P = n
	Q = o
	R = ku
	S = ku
	T = k
	U = l
	V = t
	W = u
	X = ku
	Y = g
	Z = B
	aa = D
	ab = h
	goto a
ji:
	kv = 0
	E = f
	F = r
	G = fR
	C = b
	H = c
	I = e
	J = abU
	K = abP
	L = i
	v = abQ
	w = abR
	x = abS
	y = abT
	z = kv
	A = kv
	N = s
	O = q
	P = n
	Q = o
	R = kv
	S = kv
	T = k
	U = l
	V = t
	W = u
	X = kv
	Y = g
	Z = B
	aa = D
	ab = h
	goto a
ay:
	xJ = 0
	abP = pJ
	abQ = xJ
	abR = xJ
	abS = xJ
	abT = pK
	abU = pL
	goto ji
b3:
	pJ = xH
	pK = 0
	pL = xI
	goto ay
b5:
	xG = 0
	pD = xE
	pE = xG
	pF = xG
	pG = xG
	pH = xF
	pI = cf
	goto b4
tR:
	aa3 = 0
	aGr = m.G1
	aGs = *(*int32)(unsafe.Add(a, uint32(aGr)+uint32(_consts[27])))
	aa4 = 1
	cf = Fn3285(m, p, aGs, aa4, aa4)
	a = m.M
	if cf == 0 {
		yk = 1384
		yl = aa3
		ym = fR
		goto bp
	}
	aa5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa5 {
		goto jj
	}
	aa6 = aa5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa6
	if aa6 != 0 {
		goto jj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
jj:
	aGt = m.G1
	aa7 = *(*int32)(unsafe.Add(a, uint32(aGt)+uint32(_consts[101])))
	xo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aGu = *(*int32)(unsafe.Add(a, uint32(xo)+4))
	aa8 = *(*int32)(unsafe.Add(a, uint32(aGu)+72))
	if aa8 == 0 {
		goto tV
	}
	aGv = m.T0[aa8].(func(*base.Module, int32, int32) int32)(m, xo, aa7)
	a = m.M
	fS = aGv
tW:
	if fS != 0 {
		goto tX
	}
	xE = 1385
	xF = aa3
	goto b5
tV:
	aGw = m.Env.PyObject_GetAttr(m, xo, aa7)
	a = m.M
	fS = aGw
	goto tW
tX:
	aa9 = Fn3330(m, cf, fS)
	a = m.M
	if !(0 <= aa9) {
		xp = 0
		pD = 1385
		pE = xp
		pF = xp
		pG = xp
		pH = fS
		pI = cf
		goto b4
	}
	aba = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < aba {
		goto jk
	}
	abb = aba + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = abb
	if abb != 0 {
		goto jk
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
jk:
	if aa9 == 0 {
		goto tY
	}
	aGx = m.G1
	aGy = *(*int32)(unsafe.Add(a, uint32(aGx)+uint32(_consts[35])))
	kp = Fn3143(m, aGy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kp
	kq = 1386
	if kp == 0 {
		xH = kq
		xI = cf
		goto b3
	}
	aGz = *(*int32)(unsafe.Add(a, uint32(kp)+4))
	aGA = m.G28
	if aGz == aGA {
		goto tZ
	}
	pz = -2147483647
	ig = 0
	pA = dn
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ig
	aGB = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aGB
	abg = m.G1
	aGC = *(*int32)(unsafe.Add(a, uint32(abg)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aGC
	fT = *(*int32)(unsafe.Add(a, uint32(abg)+uint32(_consts[36])))
	if fT != 0 {
		goto t0
	}
	abn = ig
t1:
	xv = 0
	abP = kq
	abQ = abn
	abR = xv
	abS = xv
	abT = xv
	abU = cf
	goto ji
tY:
	aGE = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(aGE)+uint32(_consts[8])))
	abq = *(*int32)(unsafe.Add(a, uint32(xw)))
	if 1073741823 < abq {
		abr = xw
		goto t2
	}
	*(*int32)(unsafe.Add(a, uint32(xw))) = abq + 1
	aGF = m.G1
	aGG = *(*int32)(unsafe.Add(a, uint32(aGF)+uint32(_consts[8])))
	abr = aGG
t2:
	xx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = abr
	abs = *(*int32)(unsafe.Add(a, uint32(xx)))
	if 1073741823 < abs {
		bO = cf
		goto b2
	}
	abt = abs + -1
	*(*int32)(unsafe.Add(a, uint32(xx))) = abt
	if abt != 0 {
		bO = cf
		goto b2
	}
	m.Env.X_Py_Dealloc(m, xx)
	a = m.M
	bO = cf
	goto b2
tZ:
	xq = *(*int32)(unsafe.Add(a, uint32(kp)+8))
	kr = *(*int32)(unsafe.Add(a, uint32(kp)+12))
	abc = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < abc {
		goto t3
	}
	*(*int32)(unsafe.Add(a, uint32(kr))) = abc + 1
t3:
	abd = *(*int32)(unsafe.Add(a, uint32(xq)))
	if 1073741823 < abd {
		goto t4
	}
	*(*int32)(unsafe.Add(a, uint32(xq))) = abd + 1
t4:
	xr = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = xq
	xs = 2
	xt = b + 48
	abe = *(*int32)(unsafe.Add(a, uint32(xr)))
	if 1073741823 < abe {
		pz = xs
		ig = kr
		pA = xt
		goto b6
	}
	abf = abe + -1
	*(*int32)(unsafe.Add(a, uint32(xr))) = abf
	if abf != 0 {
		pz = xs
		ig = kr
		pA = xt
		goto b6
	}
	m.Env.X_Py_Dealloc(m, xr)
	a = m.M
	pz = xs
	ig = kr
	pA = xt
	goto b6
t5:
	kt = 0
	Fn3198(m, ks, kt, kt)
	a = m.M
	abo = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < abo {
		xE = kq
		xF = kt
		goto b5
	}
	abp = abo + -1
	*(*int32)(unsafe.Add(a, uint32(ks))) = abp
	if abp != 0 {
		xE = kq
		xF = kt
		goto b5
	}
	m.Env.X_Py_Dealloc(m, ks)
	a = m.M
	pJ = kq
	pK = kt
	pL = cf
	goto ay
t0:
	abh = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < abh {
		goto t6
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = abh + 1
t6:
	aGD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ks = m.Env.PyObject_Vectorcall(m, aGD, pA, pz, fT)
	a = m.M
	Fn3129(m, ig)
	a = m.M
	abi = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < abi {
		goto jl
	}
	abj = abi + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = abj
	if abj != 0 {
		goto jl
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
jl:
	xu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	abk = *(*int32)(unsafe.Add(a, uint32(xu)))
	if 1073741823 < abk {
		goto jm
	}
	abl = abk + -1
	*(*int32)(unsafe.Add(a, uint32(xu))) = abl
	if abl != 0 {
		goto jm
	}
	m.Env.X_Py_Dealloc(m, xu)
	a = m.M
jm:
	abm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = abm
	if ks != 0 {
		goto t5
	}
	abn = abm
	goto t1
tS:
	aGK = m.Env.PyObject_GetAttr(m, xy, abu)
	a = m.M
	fU = aGK
	goto tT
tU:
	abx = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < abx {
		goto jn
	}
	aby = abx + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = aby
	if aby != 0 {
		goto jn
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
jn:
	abz = 1396
	aGP = m.G1
	aGQ = *(*int32)(unsafe.Add(a, uint32(aGP)+uint32(_consts[31])))
	ih = Fn3143(m, aGQ)
	a = m.M
	if ih == 0 {
		xH = abz
		xI = bO
		goto b3
	}
	abA = Fn3369(m, e, ih)
	a = m.M
	if !(0 <= abA) {
		xA = 0
		pD = abz
		pE = xA
		pF = xA
		pG = xA
		pH = ih
		pI = bO
		goto b4
	}
	abB = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < abB {
		goto jo
	}
	abC = abB + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = abC
	if abC != 0 {
		goto jo
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
jo:
	if abA == 0 {
		goto az
	}
	pB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pB
	abD = *(*int32)(unsafe.Add(a, uint32(pB)))
	if 1073741823 < abD {
		abE = pB
		goto t7
	}
	*(*int32)(unsafe.Add(a, uint32(pB))) = abD + 1
	aGR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	abE = aGR
t7:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = abE
	abF = m.G1
	aGS = *(*int32)(unsafe.Add(a, uint32(abF)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aGS
	xB = 0
	aGT = *(*int32)(unsafe.Add(a, uint32(abF)+uint32(_consts[42])))
	pC = m.Env.PyObject_VectorcallMethod(m, aGT, b+48, int32(-2147483646), xB)
	a = m.M
	aGU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3129(m, aGU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = xB
	if pC != 0 {
		goto t8
	}
	pJ = 1397
	pK = xB
	pL = bO
	goto ay
az:
	abI = 0
	aGV = m.G1
	aGW = *(*int32)(unsafe.Add(a, uint32(aGV)+uint32(_consts[49])))
	xC = Fn3143(m, aGW)
	a = m.M
	if xC != 0 {
		goto t9
	}
	pJ = 1400
	pK = abI
	pL = bO
	goto ay
t8:
	abG = *(*int32)(unsafe.Add(a, uint32(pC)))
	if 1073741823 < abG {
		goto az
	}
	abH = abG + -1
	*(*int32)(unsafe.Add(a, uint32(pC))) = abH
	if abH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, pC)
	a = m.M
	goto az
t9:
	abJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < abJ {
		goto jp
	}
	abK = abJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = abK
	if abK != 0 {
		goto jp
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
jp:
	aGX = m.G1
	aGY = *(*int32)(unsafe.Add(a, uint32(j)))
	aGZ = *(*int32)(unsafe.Add(a, uint32(aGX)+uint32(_consts[27])))
	abL = 1
	abM = Fn3374(m, aGY, aGZ, abL, abL)
	a = m.M
	if abM == 0 {
		ea = 0
		mc = e
		md = bO
		me = 1401
		mf = i
		mg = ea
		mh = ea
		mi = ea
		mj = abI
		mk = ea
		ml = ea
		mm = s
		mn = q
		mo = n
		mp = o
		mq = ea
		mr = ea
		ms = k
		mt = l
		mu = t
		mv = u
		mw = ea
		mx = g
		my = h
		mz = xC
		mA = fR
		goto R
	}
	xD = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = abM
	abN = *(*int32)(unsafe.Add(a, uint32(xD)))
	if 1073741823 < abN {
		goto jq
	}
	abO = abN + -1
	*(*int32)(unsafe.Add(a, uint32(xD))) = abO
	if abO != 0 {
		goto jq
	}
	m.Env.X_Py_Dealloc(m, xD)
	a = m.M
jq:
	aJ = bO
	aK = i
	aL = s
	aM = q
	aN = n
	aO = o
	aP = k
	aQ = l
	aR = t
	aS = u
	aT = h
	aU = e
	aV = g
	aW = xC
	aX = fR
	goto g
nb:
	if u == 0 {
		goto b7
	}
	ach = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ach {
		goto b7
	}
	aci = ach + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aci
	if aci != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
b7:
	acj = 0
	aG3 = m.G1
	aG4 = *(*int32)(unsafe.Add(a, uint32(aG3)+uint32(_consts[8])))
	ack = Fn3392(m, bP, aG4)
	a = m.M
	if !(acj <= ack) {
		ahB = 1297
		ahC = acj
		goto dj
	}
	if ack == 0 {
		qa = t
		goto as
	}
	acl = 0
	aG5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = Fn3359(m, bP, aG5, acl)
	a = m.M
	if a6 == 0 {
		ahB = 1298
		ahC = acl
		goto dj
	}
	Fn3129(m, t)
	a = m.M
	acm = 0
	aG6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	acn = Fn3343(m, a6, aG6)
	a = m.M
	if !(acm <= acn) {
		aco = 0
		ahs = 1300
		aht = aco
		ahu = acm
		ahv = aco
		goto dl
	}
	if acn != 0 {
		qa = a6
		goto as
	}
	pN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	acp = *(*int32)(unsafe.Add(a, uint32(pN)))
	if 1073741823 < acp {
		goto ua
	}
	*(*int32)(unsafe.Add(a, uint32(pN))) = acp + 1
ua:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pN
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a6
	aG7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG7
	acq = m.G1
	aG8 = *(*int32)(unsafe.Add(a, uint32(acq)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG8
	aG9 = *(*int32)(unsafe.Add(a, uint32(acq)+uint32(_consts[47])))
	cg = m.Env.PyObject_VectorcallMethod(m, aG9, b+48, int32(-2147483644), int32(0))
	a = m.M
	Fn3129(m, pN)
	a = m.M
	if cg == 0 {
		kK = 1301
		goto ac
	}
	aHa = m.G23
	if cg == aHa {
		goto jr
	}
	aHb = m.G24
	if cg == aHb {
		goto jr
	}
	aHc = m.G5
	if cg != aHc {
		goto ub
	}
jr:
	aHd = m.G23
	aeR = base.B2i32(cg == aHd)
	goto dn
ub:
	acr = m.Env.PyObject_IsTrue(m, cg)
	a = m.M
	if 0 <= acr {
		aeR = acr
		goto dn
	}
	xL = 0
	kL = 1301
	kM = xL
	kN = xL
	kO = xL
	kP = cg
	goto ab
nn:
	if acs == 0 {
		goto uc
	}
	aHf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ij = Fn3150(m, aHf, d)
	a = m.M
	if ij != 0 {
		goto ud
	}
	aeN = 1324
	aeO = xM
	goto dp
uc:
	xQ = 0
	aHo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	acH = Fn3390(m, d, aHo)
	a = m.M
	if xQ <= acH {
		goto ue
	}
	bw = 1329
	bx = xQ
	goto k
ud:
	act = 0
	acu = Fn3343(m, ij, e)
	a = m.M
	if !(act <= acu) {
		xN = 0
		eJ = e
		eK = 1324
		eL = xN
		eM = xN
		eN = xN
		eO = ij
		eP = act
		eQ = g
		goto u
	}
	acv = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < acv {
		goto js
	}
	acw = acv + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = acw
	if acw != 0 {
		goto js
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
js:
	if acu == 0 {
		goto uf
	}
	aHg = m.G1
	aHh = *(*int32)(unsafe.Add(a, uint32(aHg)+uint32(_consts[27])))
	acx = 1
	pO = Fn3285(m, d, aHh, acx, acx)
	a = m.M
	if pO != 0 {
		goto ug
	}
	bw = 1325
	bx = 0
	goto k
uf:
	aHi = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(aHi)+uint32(_consts[8])))
	acA = *(*int32)(unsafe.Add(a, uint32(xO)))
	if 1073741823 < acA {
		kw = xO
		goto uh
	}
	*(*int32)(unsafe.Add(a, uint32(xO))) = acA + 1
	aHj = m.G1
	aHk = *(*int32)(unsafe.Add(a, uint32(aHj)+uint32(_consts[8])))
	kw = aHk
uh:
	acB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < acB {
		goto jt
	}
	acC = acB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = acC
	if acC != 0 {
		goto jt
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
jt:
	aHl = m.G1
	aHm = *(*int32)(unsafe.Add(a, uint32(j)))
	aHn = *(*int32)(unsafe.Add(a, uint32(aHl)+uint32(_consts[27])))
	acD = 1
	acE = Fn3374(m, aHm, aHn, acD, acD)
	a = m.M
	if acE != 0 {
		goto ui
	}
	zP = 1328
	zQ = 0
	zR = kw
	goto bi
ug:
	acy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < acy {
		af = i
		ag = k
		ah = l
		ai = pO
		goto b
	}
	acz = acy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = acz
	if acz != 0 {
		af = i
		ag = k
		ah = l
		ai = pO
		goto b
	}
	iH = pO
	goto G
ui:
	xP = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = acE
	acF = *(*int32)(unsafe.Add(a, uint32(xP)))
	if 1073741823 < acF {
		af = i
		ag = k
		ah = l
		ai = kw
		goto b
	}
	acG = acF + -1
	*(*int32)(unsafe.Add(a, uint32(xP))) = acG
	if acG != 0 {
		af = i
		ag = k
		ah = l
		ai = kw
		goto b
	}
	m.Env.X_Py_Dealloc(m, xP)
	a = m.M
	af = i
	ag = k
	ah = l
	ai = kw
	goto b
ue:
	if acH == 0 {
		goto uj
	}
	aHp = m.G1
	aHq = *(*int32)(unsafe.Add(a, uint32(aHp)+uint32(_consts[31])))
	ik = Fn3143(m, aHq)
	a = m.M
	if ik != 0 {
		goto uk
	}
	aeN = 1330
	aeO = xQ
	goto dp
uj:
	aHK = m.G1
	ac8 = 0
	aHL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aHM = *(*int32)(unsafe.Add(a, uint32(aHK)+uint32(_consts[27])))
	im = Fn3285(m, aHL, aHM, 1, ac8)
	a = m.M
	if im != 0 {
		goto ul
	}
	ac9 = 0
	eD = e
	eE = 1339
	eF = ac9
	eG = ac9
	eH = ac8
	eI = g
	goto t
uk:
	acI = 0
	acJ = Fn3343(m, e, ik)
	a = m.M
	if !(acI <= acJ) {
		xR = 0
		eJ = e
		eK = 1330
		eL = xR
		eM = xR
		eN = xR
		eO = ik
		eP = acI
		eQ = g
		goto u
	}
	acK = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < acK {
		goto ju
	}
	acL = acK + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = acL
	if acL != 0 {
		goto ju
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
ju:
	if acJ == 0 {
		goto um
	}
	aHr = m.G1
	acM = 0
	aHs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aHt = *(*int32)(unsafe.Add(a, uint32(aHr)+uint32(_consts[27])))
	pP = Fn3285(m, aHs, aHt, 1, acM)
	a = m.M
	if pP != 0 {
		goto un
	}
	bw = 1331
	bx = acM
	goto k
um:
	acP = 1332
	aHu = m.G1
	aHv = *(*int32)(unsafe.Add(a, uint32(aHu)+uint32(_consts[33])))
	il = Fn3143(m, aHv)
	a = m.M
	if il == 0 {
		aeM = acP
		goto dq
	}
	acQ = 0
	acR = Fn3343(m, e, il)
	a = m.M
	if acQ <= acR {
		goto uo
	}
	xS = 0
	eJ = e
	eK = acP
	eL = xS
	eM = xS
	eN = xS
	eO = il
	eP = acQ
	eQ = g
	goto u
un:
	acN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < acN {
		af = i
		ag = k
		ah = l
		ai = pP
		goto b
	}
	acO = acN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = acO
	if acO != 0 {
		af = i
		ag = k
		ah = l
		ai = pP
		goto b
	}
	iH = pP
	goto G
uo:
	acS = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < acS {
		goto jv
	}
	acT = acS + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = acT
	if acT != 0 {
		goto jv
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
jv:
	if acR == 0 {
		goto up
	}
	aHw = m.G1
	acU = 0
	aHx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aHy = *(*int32)(unsafe.Add(a, uint32(aHw)+uint32(_consts[39])))
	pQ = Fn3285(m, aHx, aHy, 2, acU)
	a = m.M
	if pQ != 0 {
		goto uq
	}
	bw = 1333
	bx = acU
	goto k
up:
	xT = 0
	aHz = m.G1
	aHA = *(*int32)(unsafe.Add(a, uint32(aHz)+uint32(_consts[77])))
	acX = m.Env.PySequence_Contains(m, aHA, e)
	a = m.M
	if xT <= acX {
		goto ur
	}
	bw = 1334
	bx = xT
	goto k
uq:
	acV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < acV {
		af = i
		ag = k
		ah = l
		ai = pQ
		goto b
	}
	acW = acV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = acW
	if acW != 0 {
		af = i
		ag = k
		ah = l
		ai = pQ
		goto b
	}
	iH = pQ
	goto G
ur:
	if acX != 1 {
		goto us
	}
	aHB = m.G1
	acY = 0
	aHC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aHD = *(*int32)(unsafe.Add(a, uint32(aHB)+uint32(_consts[105])))
	pR = Fn3285(m, aHC, aHD, 3, acY)
	a = m.M
	if pR != 0 {
		goto ut
	}
	bw = 1335
	bx = acY
	goto k
us:
	aHE = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(aHE)+uint32(_consts[8])))
	ac1 = *(*int32)(unsafe.Add(a, uint32(xU)))
	if 1073741823 < ac1 {
		kx = xU
		goto uu
	}
	*(*int32)(unsafe.Add(a, uint32(xU))) = ac1 + 1
	aHF = m.G1
	aHG = *(*int32)(unsafe.Add(a, uint32(aHF)+uint32(_consts[8])))
	kx = aHG
uu:
	ac2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac2 {
		goto jw
	}
	ac3 = ac2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac3
	if ac3 != 0 {
		goto jw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
jw:
	aHH = m.G1
	aHI = *(*int32)(unsafe.Add(a, uint32(j)))
	aHJ = *(*int32)(unsafe.Add(a, uint32(aHH)+uint32(_consts[27])))
	ac4 = 1
	ac5 = Fn3374(m, aHI, aHJ, ac4, ac4)
	a = m.M
	if ac5 != 0 {
		goto uv
	}
	zP = 1338
	zQ = xT
	zR = kx
	goto bi
ut:
	acZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < acZ {
		af = i
		ag = k
		ah = l
		ai = pR
		goto b
	}
	ac0 = acZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac0
	if ac0 != 0 {
		af = i
		ag = k
		ah = l
		ai = pR
		goto b
	}
	iH = pR
	goto G
uv:
	xV = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ac5
	ac6 = *(*int32)(unsafe.Add(a, uint32(xV)))
	if 1073741823 < ac6 {
		af = i
		ag = k
		ah = l
		ai = kx
		goto b
	}
	ac7 = ac6 + -1
	*(*int32)(unsafe.Add(a, uint32(xV))) = ac7
	if ac7 != 0 {
		af = i
		ag = k
		ah = l
		ai = kx
		goto b
	}
	m.Env.X_Py_Dealloc(m, xV)
	a = m.M
	af = i
	ag = k
	ah = l
	ai = kx
	goto b
ul:
	ada = 0
	adb = Fn3390(m, d, im)
	a = m.M
	if !(ada <= adb) {
		xW = 0
		eJ = e
		eK = 1339
		eL = xW
		eM = xW
		eN = xW
		eO = im
		eP = ada
		eQ = g
		goto u
	}
	adc = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < adc {
		goto jx
	}
	add = adc + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = add
	if add != 0 {
		goto jx
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
jx:
	if adb == 0 {
		goto uw
	}
	ade = 1340
	aHN = m.G1
	aHO = *(*int32)(unsafe.Add(a, uint32(aHN)+uint32(_consts[32])))
	in = Fn3143(m, aHO)
	a = m.M
	if in == 0 {
		aeM = ade
		goto dq
	}
	adf = 0
	adg = Fn3343(m, e, in)
	a = m.M
	if adf <= adg {
		goto ux
	}
	xX = 0
	eJ = e
	eK = ade
	eL = xX
	eM = xX
	eN = xX
	eO = in
	eP = adf
	eQ = g
	goto u
uw:
	aIa = m.G1
	adI = 0
	aIb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aIc = *(*int32)(unsafe.Add(a, uint32(aIa)+uint32(_consts[39])))
	io = Fn3285(m, aIb, aIc, 2, adI)
	a = m.M
	if io != 0 {
		goto uy
	}
	adJ = 0
	eD = e
	eE = 1349
	eF = adJ
	eG = adJ
	eH = adI
	eI = g
	goto t
ux:
	adh = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < adh {
		goto jy
	}
	adi = adh + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = adi
	if adi != 0 {
		goto jy
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
jy:
	if adg == 0 {
		goto uz
	}
	pS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pS
	adj = *(*int32)(unsafe.Add(a, uint32(pS)))
	if 1073741823 < adj {
		adk = pS
		goto uA
	}
	*(*int32)(unsafe.Add(a, uint32(pS))) = adj + 1
	aHP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	adk = aHP
uA:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = adk
	adl = m.G1
	aHQ = *(*int32)(unsafe.Add(a, uint32(adl)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aHQ
	pT = 0
	aHR = *(*int32)(unsafe.Add(a, uint32(adl)+uint32(_consts[42])))
	pU = m.Env.PyObject_VectorcallMethod(m, aHR, b+48, int32(-2147483646), pT)
	a = m.M
	aHS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3129(m, aHS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pT
	if pU != 0 {
		goto uB
	}
	bw = 1341
	bx = pT
	goto k
uz:
	aH4 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(aH4)+uint32(_consts[8])))
	adB = *(*int32)(unsafe.Add(a, uint32(x4)))
	if 1073741823 < adB {
		ky = x4
		goto uC
	}
	*(*int32)(unsafe.Add(a, uint32(x4))) = adB + 1
	aH5 = m.G1
	aH6 = *(*int32)(unsafe.Add(a, uint32(aH5)+uint32(_consts[8])))
	ky = aH6
uC:
	adC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < adC {
		goto jz
	}
	adD = adC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = adD
	if adD != 0 {
		goto jz
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
jz:
	aH7 = m.G1
	aH8 = *(*int32)(unsafe.Add(a, uint32(j)))
	aH9 = *(*int32)(unsafe.Add(a, uint32(aH7)+uint32(_consts[27])))
	adE = 1
	adF = Fn3374(m, aH8, aH9, adE, adE)
	a = m.M
	if adF != 0 {
		goto uD
	}
	yk = 1348
	yl = 0
	ym = ky
	goto bp
uB:
	adm = *(*int32)(unsafe.Add(a, uint32(pU)))
	if 1073741823 < adm {
		goto jA
	}
	adn = adm + -1
	*(*int32)(unsafe.Add(a, uint32(pU))) = adn
	if adn != 0 {
		goto jA
	}
	m.Env.X_Py_Dealloc(m, pU)
	a = m.M
jA:
	aHT = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(aHT)+uint32(_consts[8])))
	ado = *(*int32)(unsafe.Add(a, uint32(xY)))
	if 1073741823 < ado {
		xZ = xY
		goto uE
	}
	*(*int32)(unsafe.Add(a, uint32(xY))) = ado + 1
	aHU = m.G1
	aHV = *(*int32)(unsafe.Add(a, uint32(aHU)+uint32(_consts[8])))
	xZ = aHV
uE:
	adp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < adp {
		goto jB
	}
	adq = adp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = adq
	if adq != 0 {
		goto jB
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
jB:
	aHW = m.G1
	x0 = *(*int32)(unsafe.Add(a, uint32(aHW)+uint32(_consts[8])))
	adr = *(*int32)(unsafe.Add(a, uint32(x0)))
	if 1073741823 < adr {
		ads = x0
		goto uF
	}
	*(*int32)(unsafe.Add(a, uint32(x0))) = adr + 1
	aHX = m.G1
	aHY = *(*int32)(unsafe.Add(a, uint32(aHX)+uint32(_consts[8])))
	ads = aHY
uF:
	x1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ads
	adt = *(*int32)(unsafe.Add(a, uint32(x1)))
	if 1073741823 < adt {
		goto jC
	}
	adu = adt + -1
	*(*int32)(unsafe.Add(a, uint32(x1))) = adu
	if adu != 0 {
		goto jC
	}
	m.Env.X_Py_Dealloc(m, x1)
	a = m.M
jC:
	aHZ = m.G1
	x2 = *(*int32)(unsafe.Add(a, uint32(aHZ)+uint32(_consts[8])))
	adv = *(*int32)(unsafe.Add(a, uint32(x2)))
	if 1073741823 < adv {
		x3 = x2
		goto uG
	}
	*(*int32)(unsafe.Add(a, uint32(x2))) = adv + 1
	aH0 = m.G1
	aH1 = *(*int32)(unsafe.Add(a, uint32(aH0)+uint32(_consts[8])))
	x3 = aH1
uG:
	adw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < adw {
		goto jD
	}
	adx = adw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = adx
	if adx != 0 {
		goto jD
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
jD:
	aH2 = m.G1
	aH3 = *(*int32)(unsafe.Add(a, uint32(aH2)+uint32(_consts[40])))
	ady = Fn3143(m, aH3)
	a = m.M
	if ady == 0 {
		eb = 0
		E = f
		F = r
		G = x3
		C = b
		H = c
		I = e
		J = xZ
		K = 1345
		L = i
		v = eb
		w = eb
		x = pT
		y = eb
		z = eb
		A = eb
		N = s
		O = q
		P = n
		Q = o
		R = eb
		S = eb
		T = k
		U = l
		V = t
		W = u
		X = eb
		Y = g
		Z = B
		aa = D
		ab = h
		goto a
	}
	adz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < adz {
		goto bn
	}
	adA = adz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = adA
	if adA != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto bn
uD:
	x5 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = adF
	adG = *(*int32)(unsafe.Add(a, uint32(x5)))
	if 1073741823 < adG {
		af = i
		ag = k
		ah = l
		ai = ky
		goto b
	}
	adH = adG + -1
	*(*int32)(unsafe.Add(a, uint32(x5))) = adH
	if adH != 0 {
		af = i
		ag = k
		ah = l
		ai = ky
		goto b
	}
	m.Env.X_Py_Dealloc(m, x5)
	a = m.M
	af = i
	ag = k
	ah = l
	ai = ky
	goto b
uy:
	adK = 0
	adL = Fn3390(m, d, io)
	a = m.M
	if !(adK <= adL) {
		x6 = 0
		eJ = e
		eK = 1349
		eL = x6
		eM = x6
		eN = x6
		eO = io
		eP = adK
		eQ = g
		goto u
	}
	adM = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < adM {
		goto jE
	}
	adN = adM + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = adN
	if adN != 0 {
		goto jE
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
jE:
	if adL == 0 {
		goto nh
	}
	adO = 1350
	aId = m.G1
	aIe = *(*int32)(unsafe.Add(a, uint32(aId)+uint32(_consts[33])))
	ip = Fn3143(m, aIe)
	a = m.M
	if ip != 0 {
		goto nl
	}
	x7 = adO
	goto bq
nm:
	adR = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < adR {
		goto jF
	}
	adS = adR + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = adS
	if adS != 0 {
		goto jF
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
jF:
	if adQ == 0 {
		goto uH
	}
	pV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pV
	adT = *(*int32)(unsafe.Add(a, uint32(pV)))
	if 1073741823 < adT {
		adU = pV
		goto uI
	}
	*(*int32)(unsafe.Add(a, uint32(pV))) = adT + 1
	aIf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	adU = aIf
uI:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = adU
	adV = m.G1
	aIg = *(*int32)(unsafe.Add(a, uint32(adV)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aIg
	pW = 0
	aIh = *(*int32)(unsafe.Add(a, uint32(adV)+uint32(_consts[42])))
	pX = m.Env.PyObject_VectorcallMethod(m, aIh, b+48, int32(-2147483646), pW)
	a = m.M
	aIi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3129(m, aIi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pW
	if pX != 0 {
		goto uJ
	}
	f8 = 1351
	f9 = pW
	goto x
uH:
	aIl = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(aIl)+uint32(_consts[8])))
	ad0 = *(*int32)(unsafe.Add(a, uint32(x9)))
	if 1073741823 < ad0 {
		kz = x9
		goto uK
	}
	*(*int32)(unsafe.Add(a, uint32(x9))) = ad0 + 1
	aIm = m.G1
	aIn = *(*int32)(unsafe.Add(a, uint32(aIm)+uint32(_consts[8])))
	kz = aIn
uK:
	ad1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad1 {
		goto jG
	}
	ad2 = ad1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad2
	if ad2 != 0 {
		goto jG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
jG:
	aIo = m.G1
	aIp = *(*int32)(unsafe.Add(a, uint32(j)))
	aIq = *(*int32)(unsafe.Add(a, uint32(aIo)+uint32(_consts[27])))
	ad3 = 1
	ad4 = Fn3374(m, aIp, aIq, ad3, ad3)
	a = m.M
	if ad4 != 0 {
		goto uL
	}
	yk = 1355
	yl = 0
	ym = kz
	goto bp
uJ:
	adW = *(*int32)(unsafe.Add(a, uint32(pX)))
	if 1073741823 < adW {
		goto jH
	}
	adX = adW + -1
	*(*int32)(unsafe.Add(a, uint32(pX))) = adX
	if adX != 0 {
		goto jH
	}
	m.Env.X_Py_Dealloc(m, pX)
	a = m.M
jH:
	aIj = m.G1
	aIk = *(*int32)(unsafe.Add(a, uint32(aIj)+uint32(_consts[82])))
	pY = Fn3143(m, aIk)
	a = m.M
	if pY == 0 {
		f8 = 1352
		f9 = pW
		goto x
	}
	adY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < adY {
		ir = i
		is = n
		it = o
		iu = pY
		goto I
	}
	adZ = adY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = adZ
	if adZ != 0 {
		ir = i
		is = n
		it = o
		iu = pY
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ir = i
	is = n
	it = o
	iu = pY
	goto I
uL:
	ya = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ad4
	ad5 = *(*int32)(unsafe.Add(a, uint32(ya)))
	if 1073741823 < ad5 {
		af = i
		ag = k
		ah = l
		ai = kz
		goto b
	}
	ad6 = ad5 + -1
	*(*int32)(unsafe.Add(a, uint32(ya))) = ad6
	if ad6 != 0 {
		af = i
		ag = k
		ah = l
		ai = kz
		goto b
	}
	m.Env.X_Py_Dealloc(m, ya)
	a = m.M
	af = i
	ag = k
	ah = l
	ai = kz
	goto b
ni:
	aIw = m.Env.PyObject_GetAttr(m, ec, ad8)
	a = m.M
	c3 = aIw
	goto nj
nk:
	aeb = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < aeb {
		goto jI
	}
	aec = aeb + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = aec
	if aec != 0 {
		goto jI
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
jI:
	aIx = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	aIy = m.G28
	if aIx == aIy {
		goto uM
	}
	pZ = -2147483645
	p0 = m4
	fV = c3
b8:
	aIz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aIz
	aIA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aIA
	aO1 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO1
	aeh = 0
	bv = Fn3151(m, fV, p0, pZ, aeh)
	a = m.M
	aIB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3129(m, aIB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aeh
	aei = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < aei {
		goto jJ
	}
	aej = aei + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = aej
	if aej != 0 {
		goto jJ
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
jJ:
	if bv == 0 {
		goto ds
	}
	Fn3129(m, g)
	a = m.M
	aIC = m.G5
	if bv != aIC {
		goto uN
	}
	c4 = e
b9:
	aIJ = m.G1
	aIK = *(*int32)(unsafe.Add(a, uint32(aIJ)+uint32(_consts[31])))
	iq = Fn3143(m, aIK)
	a = m.M
	if iq != 0 {
		goto uO
	}
	p2 = 0
	aeE = 1363
	aeF = p2
	aeG = p2
	aeH = p2
	aeI = p2
	goto dt
uM:
	yb = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = yb
	kA = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	aed = *(*int32)(unsafe.Add(a, uint32(yb)))
	if 1073741823 < aed {
		goto uP
	}
	*(*int32)(unsafe.Add(a, uint32(yb))) = aed + 1
uP:
	aee = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < aee {
		goto uQ
	}
	*(*int32)(unsafe.Add(a, uint32(kA))) = aee + 1
uQ:
	yc = 4
	yd = b + 48
	aef = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aef {
		pZ = yc
		p0 = yd
		fV = kA
		goto b8
	}
	aeg = aef + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = aeg
	if aeg != 0 {
		pZ = yc
		p0 = yd
		fV = kA
		goto b8
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	pZ = yc
	p0 = yd
	fV = kA
	goto b8
uN:
	aek = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aek {
		goto uR
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = aek + 1
uR:
	ye = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ye
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bv
	aID = m.G1
	aIE = *(*int32)(unsafe.Add(a, uint32(aID)+uint32(_consts[81])))
	ael = m.Env.PyObject_VectorcallMethod(m, aIE, b+48, int32(-2147483647), ye)
	a = m.M
	Fn3129(m, bv)
	a = m.M
	if ael == 0 {
		yo = 1359
		yp = ye
		goto bo
	}
	yf = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ael
	aem = *(*int32)(unsafe.Add(a, uint32(yf)))
	if 1073741823 < aem {
		goto jK
	}
	aen = aem + -1
	*(*int32)(unsafe.Add(a, uint32(yf))) = aen
	if aen != 0 {
		goto jK
	}
	m.Env.X_Py_Dealloc(m, yf)
	a = m.M
jK:
	yg = 0
	aIF = *(*int32)(unsafe.Add(a, uint32(j)))
	aIG = *(*int32)(unsafe.Add(a, uint32(ac)))
	aeo = Fn3343(m, aIF, aIG)
	a = m.M
	if !(yg <= aeo) {
		yo = 1360
		yp = yg
		goto bo
	}
	if aeo != 0 {
		a2 = e
		a3 = bv
		goto E
	}
	aIH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aII = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p1 = Fn3150(m, aIH, aII)
	a = m.M
	if p1 == 0 {
		yo = 1362
		yp = yg
		goto bo
	}
	aep = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aep {
		c4 = p1
		goto b9
	}
	aeq = aep + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aeq
	if aeq != 0 {
		c4 = p1
		goto b9
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c4 = p1
	goto b9
uO:
	aer = Fn3343(m, c4, iq)
	a = m.M
	if !(0 <= aer) {
		yh = 0
		aeE = 1363
		aeF = yh
		aeG = yh
		aeH = yh
		aeI = iq
		goto dt
	}
	aes = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < aes {
		goto jL
	}
	aet = aes + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = aet
	if aet != 0 {
		goto jL
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
jL:
	if aer == 0 {
		goto uS
	}
	aIL = m.G1
	aeu = 0
	aIM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aIN = *(*int32)(unsafe.Add(a, uint32(aIL)+uint32(_consts[27])))
	p3 = Fn3285(m, aIM, aIN, 1, aeu)
	a = m.M
	if p3 != 0 {
		goto uT
	}
	ed = 0
	E = f
	F = r
	G = d
	C = b
	H = c
	I = c4
	J = p
	K = 1364
	L = i
	v = ed
	w = ed
	x = ed
	y = aeu
	z = ed
	A = ed
	N = s
	O = q
	P = n
	Q = o
	R = ed
	S = ed
	T = k
	U = l
	V = t
	W = u
	X = ed
	Y = bv
	Z = B
	aa = D
	ab = h
	goto a
uS:
	aIO = m.G1
	yi = *(*int32)(unsafe.Add(a, uint32(aIO)+uint32(_consts[8])))
	aex = *(*int32)(unsafe.Add(a, uint32(yi)))
	if 1073741823 < aex {
		kB = yi
		goto uU
	}
	*(*int32)(unsafe.Add(a, uint32(yi))) = aex + 1
	aIP = m.G1
	aIQ = *(*int32)(unsafe.Add(a, uint32(aIP)+uint32(_consts[8])))
	kB = aIQ
uU:
	aey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aey {
		goto jM
	}
	aez = aey + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aez
	if aez != 0 {
		goto jM
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
jM:
	aIR = m.G1
	aIS = *(*int32)(unsafe.Add(a, uint32(j)))
	aIT = *(*int32)(unsafe.Add(a, uint32(aIR)+uint32(_consts[27])))
	aeA = 1
	aeB = Fn3374(m, aIS, aIT, aeA, aeA)
	a = m.M
	if aeB != 0 {
		goto uV
	}
	p4 = 0
	anW = 1367
	anX = p4
	anY = p4
	anZ = p4
	an0 = p4
	an1 = c4
	an2 = bv
	an3 = kB
	goto cw
uT:
	aev = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aev {
		kC = p3
		goto ad
	}
	aew = aev + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aew
	if aew != 0 {
		kC = p3
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	kC = p3
	goto ad
uV:
	yj = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aeB
	aeC = *(*int32)(unsafe.Add(a, uint32(yj)))
	if 1073741823 < aeC {
		kC = kB
		goto ad
	}
	aeD = aeC + -1
	*(*int32)(unsafe.Add(a, uint32(yj))) = aeD
	if aeD != 0 {
		kC = kB
		goto ad
	}
	m.Env.X_Py_Dealloc(m, yj)
	a = m.M
	aJ = p
	aK = i
	aL = s
	aM = q
	aN = n
	aO = o
	aP = k
	aQ = l
	aR = t
	aS = u
	aT = h
	aU = c4
	aV = bv
	aW = f
	aX = kB
	goto g
ng:
	aeW = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < aeW {
		goto jN
	}
	aeX = aeW + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = aeX
	if aeX != 0 {
		goto jN
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
jN:
	if aeV == 0 {
		goto jO
	}
	aIX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ch = Fn3150(m, aIX, a6)
	a = m.M
	if ch == 0 {
		kK = fW
		goto ac
	}
	aIY = m.G1
	aIZ = *(*int32)(unsafe.Add(a, uint32(aIY)+uint32(_consts[31])))
	iw = Fn3143(m, aIZ)
	a = m.M
	if iw != 0 {
		goto uW
	}
	yw = 0
	kL = fW
	kM = yw
	kN = yw
	kO = yw
	kP = ch
	goto ab
jO:
	aI2 = m.G1
	ae7 = *(*int32)(unsafe.Add(a, uint32(aI2)+uint32(_consts[106])))
	yA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aI3 = *(*int32)(unsafe.Add(a, uint32(yA)+4))
	ae8 = *(*int32)(unsafe.Add(a, uint32(aI3)+72))
	if ae8 == 0 {
		goto uX
	}
	aI4 = m.T0[ae8].(func(*base.Module, int32, int32) int32)(m, yA, ae7)
	a = m.M
	iy = aI4
uY:
	p5 = 0
	if iy != 0 {
		goto uZ
	}
	ae9 = 0
	ahs = 1304
	aht = ae9
	ahu = ae9
	ahv = p5
	goto dl
uW:
	aeY = Fn3343(m, ch, iw)
	a = m.M
	if !(0 <= aeY) {
		yx = 0
		yV = fW
		yW = yx
		yX = yx
		yY = yx
		yZ = ch
		y0 = iw
		goto bk
	}
	aeZ = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < aeZ {
		goto jP
	}
	ae0 = aeZ + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = ae0
	if ae0 != 0 {
		goto jP
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
jP:
	if aeY != 0 {
		ae4 = 0
		goto jQ
	}
	aI0 = m.G1
	aI1 = *(*int32)(unsafe.Add(a, uint32(aI0)+uint32(_consts[33])))
	ix = Fn3143(m, aI1)
	a = m.M
	if ix != 0 {
		goto u0
	}
	yy = 0
	ahw = fW
	ahx = yy
	ahy = yy
	ahz = yy
	ahA = ch
	goto dk
jQ:
	ae5 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ae5 {
		goto jR
	}
	ae6 = ae5 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ae6
	if ae6 != 0 {
		goto jR
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
jR:
	if ae4 == 0 {
		qa = a6
		goto as
	}
	goto jO
u0:
	ae1 = Fn3343(m, ch, ix)
	a = m.M
	if !(0 <= ae1) {
		yz = 0
		yV = fW
		yW = yz
		yX = yz
		yY = yz
		yZ = ch
		y0 = ix
		goto bk
	}
	ae2 = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < ae2 {
		goto jS
	}
	ae3 = ae2 + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = ae3
	if ae3 != 0 {
		goto jS
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
jS:
	ae4 = base.B2i32(ae1 == 0)
	goto jQ
uX:
	aI5 = m.Env.PyObject_GetAttr(m, yA, ae7)
	a = m.M
	iy = aI5
	goto uY
uZ:
	afa = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < afa {
		goto jT
	}
	afb = afa + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = afb
	if afb != 0 {
		goto jT
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
jT:
	aI6 = m.G5
	if iy != aI6 {
		goto aA
	}
	aI7 = m.G1
	aI8 = *(*int32)(unsafe.Add(a, uint32(aI7)+uint32(_consts[88])))
	ee = Fn3143(m, aI8)
	a = m.M
	if ee != 0 {
		goto u1
	}
	yP = 1305
jU:
	afU = 0
	yR = yP
	yS = afU
	yT = afU
	yU = p5
	goto bl
aA:
	aJv = m.G1
	afH = *(*int32)(unsafe.Add(a, uint32(aJv)+uint32(_consts[106])))
	yN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aJw = *(*int32)(unsafe.Add(a, uint32(yN)+4))
	afI = *(*int32)(unsafe.Add(a, uint32(aJw)+72))
	if afI == 0 {
		goto u2
	}
	aJx = m.T0[afI].(func(*base.Module, int32, int32) int32)(m, yN, afH)
	a = m.M
	c6 = aJx
u3:
	if c6 == 0 {
		goto jV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c6
	afJ = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < afJ {
		afK = c6
		goto u4
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = afJ + 1
	aJz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	afK = aJz
u4:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = afK
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bP
	aJA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJA
	aJB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJB
	aJC = m.G1
	aJD = *(*int32)(unsafe.Add(a, uint32(aJC)+uint32(_consts[90])))
	afL = 0
	ci = m.Env.PyObject_VectorcallMethod(m, aJD, b+48, int32(-2147483644), afL)
	a = m.M
	aJE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3129(m, aJE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = afL
	afM = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < afM {
		goto jW
	}
	afN = afM + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = afN
	if afN != 0 {
		goto jW
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
jW:
	if ci == 0 {
		goto jV
	}
	Fn3129(m, g)
	a = m.M
	aJF = m.G5
	if ci == aJF {
		goto u5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ci
	afO = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < afO {
		afP = ci
		goto u6
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = afO + 1
	aJG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	afP = aJG
u6:
	p9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = afP
	aJH = m.G1
	aJI = *(*int32)(unsafe.Add(a, uint32(aJH)+uint32(_consts[91])))
	afQ = m.Env.PyObject_VectorcallMethod(m, aJI, b+48, int32(-2147483647), p9)
	a = m.M
	aJJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3129(m, aJJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p9
	if afQ != 0 {
		kJ = afQ
		goto ca
	}
	fY = 0
	ahf = r
	ahg = 1309
	ahh = fY
	ahi = p9
	ahj = fY
	ahk = fY
	ahl = fY
	ahm = fY
	ahn = fY
	aho = fY
	ahp = a6
	ahq = bP
	ahr = ci
	goto dm
u1:
	aI9 = m.G1
	afc = *(*int32)(unsafe.Add(a, uint32(aI9)+uint32(_consts[89])))
	aJa = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	afd = *(*int32)(unsafe.Add(a, uint32(aJa)+72))
	if afd == 0 {
		goto u7
	}
	aJb = m.T0[afd].(func(*base.Module, int32, int32) int32)(m, ee, afc)
	a = m.M
	yB = aJb
u8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = yB
	if yB != 0 {
		goto u9
	}
	p6 = 0
	y1 = 1305
	y2 = p6
	y3 = p6
	y4 = p5
	y5 = p6
	y6 = p6
	y7 = ee
	goto bj
u7:
	aJc = m.Env.PyObject_GetAttr(m, ee, afc)
	a = m.M
	yB = aJc
	goto u8
u9:
	afe = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < afe {
		goto jX
	}
	aff = afe + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = aff
	if aff != 0 {
		goto jX
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
jX:
	aJd = m.G1
	aJe = *(*int32)(unsafe.Add(a, uint32(aJd)+uint32(_consts[88])))
	ef = Fn3143(m, aJe)
	a = m.M
	if ef == 0 {
		yP = 1306
		goto jU
	}
	aJf = m.G1
	afg = *(*int32)(unsafe.Add(a, uint32(aJf)+uint32(_consts[92])))
	aJg = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	afh = *(*int32)(unsafe.Add(a, uint32(aJg)+72))
	if afh == 0 {
		goto va
	}
	aJh = m.T0[afh].(func(*base.Module, int32, int32) int32)(m, ef, afg)
	a = m.M
	c5 = aJh
vb:
	if c5 != 0 {
		goto vc
	}
	yR = 1306
	yS = 0
	yT = ef
	yU = p5
	goto bl
va:
	aJi = m.Env.PyObject_GetAttr(m, ef, afg)
	a = m.M
	c5 = aJi
	goto vb
vc:
	afi = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < afi {
		goto jY
	}
	afj = afi + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = afj
	if afj != 0 {
		goto jY
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
jY:
	aJj = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	aJk = m.G28
	if aJj == aJk {
		goto vd
	}
	afo = -2147483647
	kE = c5
	afp = dn
	yE = 0
ve:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yE
	aJl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJl
	iz = Fn3151(m, kE, afp, afo, 0)
	a = m.M
	Fn3129(m, yE)
	a = m.M
	afq = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < afq {
		goto jZ
	}
	afr = afq + -1
	*(*int32)(unsafe.Add(a, uint32(kE))) = afr
	if afr != 0 {
		goto jZ
	}
	m.Env.X_Py_Dealloc(m, kE)
	a = m.M
jZ:
	if iz != 0 {
		goto vf
	}
	kK = 1306
	goto ac
vd:
	yC = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	yD = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	afk = *(*int32)(unsafe.Add(a, uint32(yD)))
	if 1073741823 < afk {
		goto vg
	}
	*(*int32)(unsafe.Add(a, uint32(yD))) = afk + 1
vg:
	afl = *(*int32)(unsafe.Add(a, uint32(yC)))
	if 1073741823 < afl {
		goto vh
	}
	*(*int32)(unsafe.Add(a, uint32(yC))) = afl + 1
vh:
	afm = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < afm {
		goto j0
	}
	afn = afm + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = afn
	if afn != 0 {
		goto j0
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
j0:
	afo = 2
	kE = yC
	afp = b + 48
	yE = yD
	goto ve
vf:
	aJm = m.G1
	aJn = *(*int32)(unsafe.Add(a, uint32(aJm)+uint32(_consts[107])))
	kF = m.Env.PyNumber_Add(m, iz, aJn)
	a = m.M
	if kF == 0 {
		kG = 0
		y1 = 1306
		y2 = kG
		y3 = kG
		y4 = kG
		y5 = kG
		y6 = kG
		y7 = iz
		goto bj
	}
	afs = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < afs {
		goto j1
	}
	aft = afs + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = aft
	if aft != 0 {
		goto j1
	}
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
j1:
	yF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aJo = *(*int32)(unsafe.Add(a, uint32(yF)+4))
	aJp = m.G28
	if aJo == aJp {
		goto vi
	}
	kI = 0
	p7 = dn
	p8 = -2147483647
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kF
	aJq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fX = Fn3151(m, aJq, p7, p8, 0)
	a = m.M
	Fn3129(m, kI)
	a = m.M
	afy = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < afy {
		goto j2
	}
	afz = afy + -1
	*(*int32)(unsafe.Add(a, uint32(kF))) = afz
	if afz != 0 {
		goto j2
	}
	m.Env.X_Py_Dealloc(m, kF)
	a = m.M
j2:
	yK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	afA = *(*int32)(unsafe.Add(a, uint32(yK)))
	if 1073741823 < afA {
		goto j3
	}
	afB = afA + -1
	*(*int32)(unsafe.Add(a, uint32(yK))) = afB
	if afB != 0 {
		goto j3
	}
	m.Env.X_Py_Dealloc(m, yK)
	a = m.M
j3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if fX != 0 {
		goto vj
	}
	kK = 1305
	goto ac
vi:
	yG = *(*int32)(unsafe.Add(a, uint32(yF)+8))
	kH = *(*int32)(unsafe.Add(a, uint32(yF)+12))
	afu = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < afu {
		goto vk
	}
	*(*int32)(unsafe.Add(a, uint32(kH))) = afu + 1
vk:
	afv = *(*int32)(unsafe.Add(a, uint32(yG)))
	if 1073741823 < afv {
		goto vl
	}
	*(*int32)(unsafe.Add(a, uint32(yG))) = afv + 1
vl:
	yH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = yG
	yI = 2
	yJ = b + 48
	afw = *(*int32)(unsafe.Add(a, uint32(yH)))
	if 1073741823 < afw {
		kI = kH
		p7 = yJ
		p8 = yI
		goto cb
	}
	afx = afw + -1
	*(*int32)(unsafe.Add(a, uint32(yH))) = afx
	if afx != 0 {
		kI = kH
		p7 = yJ
		p8 = yI
		goto cb
	}
	m.Env.X_Py_Dealloc(m, yH)
	a = m.M
	kI = kH
	p7 = yJ
	p8 = yI
	goto cb
vj:
	aJr = m.G1
	afC = *(*int32)(unsafe.Add(a, uint32(aJr)+uint32(_consts[106])))
	yL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aJs = *(*int32)(unsafe.Add(a, uint32(yL)+4))
	afD = *(*int32)(unsafe.Add(a, uint32(aJs)+76))
	if afD == 0 {
		goto vm
	}
	aJt = m.T0[afD].(func(*base.Module, int32, int32, int32) int32)(m, yL, afC, fX)
	a = m.M
	afE = aJt
vn:
	if 0 <= afE {
		goto vo
	}
	yM = 0
	kL = 1305
	kM = yM
	kN = yM
	kO = yM
	kP = fX
	goto ab
vm:
	aJu = m.Env.PyObject_SetAttr(m, yL, afC, fX)
	a = m.M
	afE = aJu
	goto vn
vo:
	afF = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < afF {
		goto aA
	}
	afG = afF + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = afG
	if afG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
	goto aA
u2:
	aJy = m.Env.PyObject_GetAttr(m, yN, afH)
	a = m.M
	c6 = aJy
	goto u3
jV:
	yP = 1308
	goto jU
ca:
	afS = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < afS {
		c7 = kJ
		fZ = a6
		f0 = ci
		goto ar
	}
	afT = afS + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = afT
	if afT != 0 {
		c7 = kJ
		fZ = a6
		f0 = ci
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	c7 = kJ
	fZ = a6
	f0 = ci
	goto ar
u5:
	aJK = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(aJK)+uint32(_consts[56])))
	afR = *(*int32)(unsafe.Add(a, uint32(yO)))
	if 1073741823 < afR {
		kJ = yO
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(yO))) = afR + 1
	aJL = m.G1
	aJM = *(*int32)(unsafe.Add(a, uint32(aJL)+uint32(_consts[56])))
	kJ = aJM
	goto ca
nc:
	if afV == 0 {
		goto vp
	}
	afW = 0
	aJP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	afX = Fn3359(m, c7, aJP, afW)
	a = m.M
	if afX != 0 {
		goto vq
	}
	ag5 = 1312
	ag6 = afW
	goto nd
cc:
	be = f
	bf = r
	bg = af1
	bh = p
	bi = i
	bj = s
	bk = q
	bl = n
	bm = o
	bn = k
	bo = l
	bp = fZ
	bq = c7
	br = f0
	bs = h
	bt = e
	goto j
vp:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	af4 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < af4 {
		goto vr
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = af4 + 1
vr:
	af5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af6 = *(*int32)(unsafe.Add(a, uint32(af5)+4))
	af7 = *(*int32)(unsafe.Add(a, uint32(af6)+56))
	if af7 == 0 {
		goto vs
	}
	af8 = *(*int32)(unsafe.Add(a, uint32(af7)+4))
	if af8 != 0 {
		goto vt
	}
vs:
	aJR = *(*int32)(unsafe.Add(a, uint32(af6)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJR
	aJS = m.G1
	aJT = m.G15
	aJU = *(*int32)(unsafe.Add(a, uint32(aJT)))
	aJV = m.Env.PyErr_Format(m, aJU, aJS+60018, b+16)
	a = m.M
	af9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af9
	ag7 = 1317
	ag8 = c8
	ag9 = af9
	goto ne
vq:
	y9 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = afX
	afY = *(*int32)(unsafe.Add(a, uint32(y9)))
	if 1073741823 < afY {
		goto j4
	}
	afZ = afY + -1
	*(*int32)(unsafe.Add(a, uint32(y9))) = afZ
	if afZ != 0 {
		goto j4
	}
	m.Env.X_Py_Dealloc(m, y9)
	a = m.M
j4:
	za = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af0 = *(*int32)(unsafe.Add(a, uint32(za)))
	if 1073741823 < af0 {
		af1 = za
		goto vu
	}
	*(*int32)(unsafe.Add(a, uint32(za))) = af0 + 1
	aJQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af1 = aJQ
vu:
	af2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af2 {
		goto cc
	}
	af3 = af2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af3
	if af3 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto cc
vt:
	aJW = m.G1
	aJX = *(*int32)(unsafe.Add(a, uint32(aJW)+uint32(_consts[94])))
	aga = m.T0[af8].(func(*base.Module, int32, int32) int32)(m, af5, aJX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aga
	kQ = 1317
	if aga == 0 {
		zm = r
		zn = kQ
		zo = c8
		zp = qb
		goto cd
	}
	aJY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aJZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iA = Fn3393(m, aJY, aJZ)
	a = m.M
	if iA == 0 {
		zm = r
		zn = kQ
		zo = c8
		zp = qb
		goto cd
	}
	aJ0 = m.G1
	aJ1 = *(*int32)(unsafe.Add(a, uint32(aJ0)+uint32(_consts[27])))
	c9 = Fn3285(m, iA, aJ1, 1, 0)
	a = m.M
	if c9 != 0 {
		goto vv
	}
	zb = 0
	agQ = r
	agR = kQ
	agS = c8
	agT = zb
	agU = zb
	agV = zb
	agW = iA
vw:
	agX = agQ
	agY = agR
	agZ = agS
	ag0 = agT
	ag1 = agU
	ag2 = agV
	ag3 = agW
	ag4 = 0
vx:
	zv = 0
	E = f
	F = agX
	G = d
	C = b
	H = c
	I = e
	J = p
	K = agY
	L = i
	v = agZ
	w = ag0
	x = ag1
	y = ag2
	z = ag3
	A = ag4
	N = s
	O = q
	P = n
	Q = o
	R = zv
	S = zv
	T = k
	U = l
	V = fZ
	W = c7
	X = zv
	Y = f0
	Z = B
	aa = D
	ab = h
	goto a
j5:
	agQ = agK
	agR = agL
	agS = agM
	agT = agN
	agU = agO
	agV = agP
	agW = 0
	goto vw
ce:
	agK = zq
	agL = zr
	agM = zs
	agN = zt
	agO = zu
	agP = 0
	goto j5
cd:
	zq = zm
	zr = zn
	zs = zo
	zt = zp
	zu = 0
	goto ce
vv:
	agb = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < agb {
		goto j6
	}
	agc = agb + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = agc
	if agc != 0 {
		goto j6
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
j6:
	zc = *(*int32)(unsafe.Add(a, uint32(j)))
	agd = *(*int32)(unsafe.Add(a, uint32(zc)))
	if 1073741823 < agd {
		cj = zc
		goto vy
	}
	*(*int32)(unsafe.Add(a, uint32(zc))) = agd + 1
	aJ2 = *(*int32)(unsafe.Add(a, uint32(j)))
	cj = aJ2
vy:
	age = Fn3330(m, c9, cj)
	a = m.M
	if !(0 <= age) {
		zd = 0
		agX = r
		agY = kQ
		agZ = c8
		ag0 = zd
		ag1 = zd
		ag2 = zd
		ag3 = cj
		ag4 = c9
		goto vx
	}
	if age == 0 {
		goto vz
	}
	agf = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < agf {
		goto vA
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = agf + 1
vA:
	aJ3 = *(*int32)(unsafe.Add(a, uint32(cj)))
	ze = aJ3
	qc = c9
vB:
	if 1073741823 < ze {
		f1 = qc
		goto cf
	}
	agi = ze + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = agi
	if agi != 0 {
		f1 = qc
		goto cf
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	f1 = qc
cf:
	agj = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < agj {
		goto j7
	}
	agk = agj + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = agk
	if agk != 0 {
		goto j7
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
j7:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f1
	aJ4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ4
	aJ5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ5
	aJ6 = m.G1
	aJ7 = *(*int32)(unsafe.Add(a, uint32(aJ6)+uint32(_consts[95])))
	ck = m.Env.PyObject_VectorcallMethod(m, aJ7, b+48, int32(-2147483644), int32(0))
	a = m.M
	Fn3129(m, c8)
	a = m.M
	zf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	agl = *(*int32)(unsafe.Add(a, uint32(zf)))
	if 1073741823 < agl {
		goto j8
	}
	agm = agl + -1
	*(*int32)(unsafe.Add(a, uint32(zf))) = agm
	if agm != 0 {
		goto j8
	}
	m.Env.X_Py_Dealloc(m, zf)
	a = m.M
j8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	agn = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < agn {
		goto j9
	}
	ago = agn + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = ago
	if ago != 0 {
		goto j9
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
j9:
	if ck != 0 {
		goto vC
	}
	agG = r
	agH = kQ
	agI = 0
vD:
	agJ = 0
	aha = agG
	ahb = agH
	ahc = agJ
	ahd = agJ
	ahe = agI
	goto nf
vz:
	agg = *(*int32)(unsafe.Add(a, uint32(cj)))
	if !(agg <= 1073741823) {
		f1 = cj
		goto cf
	}
	agh = agg + 1
	*(*int32)(unsafe.Add(a, uint32(cj))) = agh
	ze = agh
	qc = cj
	goto vB
vC:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ck
	Fn3129(m, r)
	a = m.M
	aJ8 = m.G1
	aJ9 = *(*int32)(unsafe.Add(a, uint32(aJ8)+uint32(_consts[56])))
	agp = Fn3375(m, ck, aJ9)
	a = m.M
	if !(0 <= agp) {
		agq = 0
		zm = ck
		zn = 1318
		zo = agq
		zp = agq
		goto cd
	}
	if agp != 0 {
		goto vE
	}
	kT = d
aB:
	zk = *(*int32)(unsafe.Add(a, uint32(ac)))
	agC = *(*int32)(unsafe.Add(a, uint32(zk)))
	if 1073741823 < agC {
		agD = zk
		goto vF
	}
	*(*int32)(unsafe.Add(a, uint32(zk))) = agC + 1
	aKi = *(*int32)(unsafe.Add(a, uint32(ac)))
	agD = aKi
vF:
	zl = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = agD
	agE = *(*int32)(unsafe.Add(a, uint32(zl)))
	if 1073741823 < agE {
		goto ka
	}
	agF = agE + -1
	*(*int32)(unsafe.Add(a, uint32(zl))) = agF
	if agF != 0 {
		goto ka
	}
	m.Env.X_Py_Dealloc(m, zl)
	a = m.M
ka:
	be = f
	bf = ck
	bg = kT
	bh = p
	bi = i
	bj = s
	bk = q
	bl = n
	bm = o
	bn = k
	bo = l
	bp = fZ
	bq = c7
	br = f0
	bs = h
	bt = e
	goto j
vE:
	kR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	agr = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < agr {
		goto vG
	}
	*(*int32)(unsafe.Add(a, uint32(kR))) = agr + 1
vG:
	aKa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kS = 0
	zg = Fn3286(m, aKa, kS, kS, b+92, ac, kS, kS, kS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zg
	if zg == 0 {
		ags = 0
		zq = ck
		zr = 1318
		zs = ags
		zt = ags
		zu = kR
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zg
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kR
	aKb = m.G1
	aKc = *(*int32)(unsafe.Add(a, uint32(aKb)+uint32(_consts[47])))
	cl = m.Env.PyObject_VectorcallMethod(m, aKc, b+48, int32(-2147483646), int32(0))
	a = m.M
	Fn3129(m, kR)
	a = m.M
	zh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	agt = *(*int32)(unsafe.Add(a, uint32(zh)))
	if 1073741823 < agt {
		goto kb
	}
	agu = agt + -1
	*(*int32)(unsafe.Add(a, uint32(zh))) = agu
	if agu != 0 {
		goto kb
	}
	m.Env.X_Py_Dealloc(m, zh)
	a = m.M
kb:
	zi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zi
	if cl == 0 {
		agv = 0
		zq = ck
		zr = 1318
		zs = agv
		zt = agv
		zu = zi
		goto ce
	}
	aKd = m.G23
	if cl == aKd {
		goto kc
	}
	aKe = m.G24
	if cl == aKe {
		goto kc
	}
	aKf = m.G5
	if cl != aKf {
		goto vH
	}
kc:
	aKg = m.G23
	agx = base.B2i32(cl == aKg)
vI:
	agy = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < agy {
		goto kd
	}
	agz = agy + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = agz
	if agz != 0 {
		goto kd
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
kd:
	if agx != 0 {
		goto vJ
	}
	kT = d
	goto aB
vH:
	agw = m.Env.PyObject_IsTrue(m, cl)
	a = m.M
	if 0 <= agw {
		agx = agw
		goto vI
	}
	zj = 0
	agK = ck
	agL = 1318
	agM = zj
	agN = zj
	agO = zj
	agP = cl
	goto j5
vJ:
	aKh = *(*int32)(unsafe.Add(a, uint32(ac)))
	qd = Fn3360(m, aKh, ck)
	a = m.M
	if qd == 0 {
		agG = ck
		agH = 1319
		agI = zi
		goto vD
	}
	agA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < agA {
		kT = qd
		goto aB
	}
	agB = agA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = agB
	if agB != 0 {
		kT = qd
		goto aB
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	kT = qd
	goto aB
mo:
	zx = 1242
	aKo = m.G1
	aKp = *(*int32)(unsafe.Add(a, uint32(aKo)+uint32(_consts[108])))
	kV = m.T0[ahR].(func(*base.Module, int32, int32) int32)(m, ahO, aKp)
	a = m.M
	if kV == 0 {
		al1 = zx
		al2 = cI
		al3 = eg
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kV
	aKq = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aKq
	aKr = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aKr
	aKs = m.G1
	aKt = *(*int32)(unsafe.Add(a, uint32(aKs)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eg
	aKu = m.Env.PyObject_VectorcallMethod(m, aKt, b+48, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aKu
	ahS = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < ahS {
		goto ke
	}
	ahT = ahS + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = ahT
	if ahT != 0 {
		goto ke
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
ke:
	ahU = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < ahU {
		goto kf
	}
	ahV = ahU + -1
	*(*int32)(unsafe.Add(a, uint32(kV))) = ahV
	if ahV != 0 {
		goto kf
	}
	m.Env.X_Py_Dealloc(m, kV)
	a = m.M
kf:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if f3 == 0 {
		mB = zx
		mC = cI
		goto Q
	}
	aKv = m.G23
	if f3 == aKv {
		goto kg
	}
	aKw = m.G24
	if f3 == aKw {
		goto kg
	}
	aKx = m.G5
	if f3 != aKx {
		goto vK
	}
kg:
	aKy = m.G23
	ahY = base.B2i32(f3 != aKy)
	qf = f3
vL:
	ahZ = *(*int32)(unsafe.Add(a, uint32(qf)))
	if 1073741823 < ahZ {
		goto kh
	}
	ah0 = ahZ + -1
	*(*int32)(unsafe.Add(a, uint32(qf))) = ah0
	if ah0 != 0 {
		goto kh
	}
	m.Env.X_Py_Dealloc(m, qf)
	a = m.M
kh:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if ahY != 0 {
		goto cN
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah1 = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	aKA = m.G25
	aKB = m.G1
	ah2 = *(*int32)(unsafe.Add(a, uint32(aKB)+uint32(_consts[39])))
	if ah1 != aKA {
		goto vM
	}
	zy = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	if zy&1 == 0 {
		goto vN
	}
	aKC = m.Env.PyLong_FromLong(m, int32(-2))
	a = m.M
	co = aKC
	goto F
vK:
	ahW = 0
	ahX = m.Env.PyObject_IsTrue(m, f3)
	a = m.M
	if ahX < ahW {
		ar = e
		as = zx
		at = ahW
		au = g
		goto c
	}
	aKz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ahY = base.B2i32(ahX == 0)
	qf = aKz
	goto vL
vM:
	aKI = m.G22
	if ah1 != aKI {
		goto vO
	}
	aPf = *(*float64)(unsafe.Add(a, uint32(eh)+8))
	aKJ = m.Env.PyFloat_FromDouble(m, base.F64_add(aPf, float64(-2)))
	a = m.M
	co = aKJ
	goto F
vN:
	ah3 = zy & 2
	ah4 = int32(uint32(zy) >> 3)
	if ah4 == 1 {
		goto mY
	}
	if ah4 != 2 {
		goto vP
	}
	aO2 = int64(*(*uint32)(unsafe.Add(a, uint32(eh)+16)))
	aO3 = int64(*(*uint32)(unsafe.Add(a, uint32(eh)+12)))
	aqr = aO2<<30 | aO3
	if ah3 != 0 {
		goto vQ
	}
	aqs = aqr
vR:
	aKD = m.Env.PyLong_FromLongLong(m, aqs+-2)
	a = m.M
	co = aKD
	goto F
vP:
	aKE = m.G25
	aKF = *(*int32)(unsafe.Add(a, uint32(aKE)+48))
	aKG = *(*int32)(unsafe.Add(a, uint32(aKF)+4))
	aKH = m.T0[aKG].(func(*base.Module, int32, int32) int32)(m, eh, ah2)
	a = m.M
	co = aKH
	goto F
vQ:
	aqs = 0 - aqr
	goto vR
vO:
	aKK = m.Env.PyNumber_Subtract(m, eh, ah2)
	a = m.M
	co = aKK
	goto F
m1:
	aKT = m.G22
	if ah5 != aKT {
		goto vS
	}
	aPg = *(*float64)(unsafe.Add(a, uint32(ei)+8))
	aKU = m.Env.PyFloat_FromDouble(m, base.F64_add(aPg, float64(-2)))
	a = m.M
	aF = aKU
	goto H
m2:
	ah7 = zz & 2
	ah8 = int32(uint32(zz) >> 3)
	if ah8 == 1 {
		goto mV
	}
	if ah8 != 2 {
		goto vT
	}
	aO4 = int64(*(*uint32)(unsafe.Add(a, uint32(ei)+16)))
	aO5 = int64(*(*uint32)(unsafe.Add(a, uint32(ei)+12)))
	aqt = aO4<<30 | aO5
	if ah7 != 0 {
		goto vU
	}
	aqu = aqt
vV:
	aKO = m.Env.PyLong_FromLongLong(m, aqu+-2)
	a = m.M
	aF = aKO
	goto H
vT:
	aKP = m.G25
	aKQ = *(*int32)(unsafe.Add(a, uint32(aKP)+48))
	aKR = *(*int32)(unsafe.Add(a, uint32(aKQ)+4))
	aKS = m.T0[aKR].(func(*base.Module, int32, int32) int32)(m, ei, ah6)
	a = m.M
	aF = aKS
	goto H
vU:
	aqu = 0 - aqt
	goto vV
vS:
	aKV = m.Env.PyNumber_Subtract(m, ei, ah6)
	a = m.M
	aF = aKV
	goto H
mZ:
	aia = 0 - ah9
	goto m0
mW:
	aic = 0 - aib
	goto mX
ki:
	if kW == 0 {
		ej = aif
		cm = aF
		goto z
	}
	if kW == 1 {
		goto vW
	}
	ain = kW << 2
	aio = 8
	zC = kW
	zD = d + ain + aio
	zE = aF + ain + aio
vX:
	aK5 = *(*int32)(unsafe.Add(a, uint32(zD)))
	aK6 = *(*int32)(unsafe.Add(a, uint32(zE)))
	aip = aK5 - aK6
	if uint32(zC) < 2 {
		goto vY
	}
	aiq = -4
	if aip == 0 {
		zC = zC + -1
		zD = zD + aiq
		zE = zE + aiq
		goto vX
	}
vY:
	ej = base.B2i32(aip != 0)
	cm = aF
	goto z
kj:
	aim = 0
	if zB < aim {
		ar = e
		as = aid
		at = aim
		au = g
		goto c
	}
	aK4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ej = base.B2i32(zB == 0)
	cm = aK4
	goto z
db:
	aK2 = m.Env.PyObject_RichCompare(m, d, aF, int32(2))
	a = m.M
	aK3 = Fn3284(m, aK2)
	a = m.M
	zB = aK3
	goto kj
mR:
	aif = 0
	if d == aF {
		ej = aif
		cm = aF
		goto z
	}
	aig = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aKZ = m.G22
	if aig == aKZ {
		aK0 = Fn3344(m, d, aF)
		a = m.M
		zB = aK0
		goto kj
	}
	aK1 = m.G25
	if aig != aK1 {
		goto db
	}
	qg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	zA = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if qg == zA {
		kW = int32(uint32(qg) >> 3)
		goto ki
	}
	aih = 3
	aii = qg & aih
	if aii != zA&aih {
		ej = 1
		cm = aF
		goto z
	}
	aij = 3
	aik = int32(uint32(qg) >> (uint(aij) % 32))
	ail = 0
	if base.B2i32(aik-int32(uint32(zA)>>(uint(aij)%32)) != ail)&base.B2i32(aii != 1) == ail {
		kW = aik
		goto ki
	}
	ej = 1
	cm = aF
	goto z
vW:
	aK7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK8 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	ej = base.B2i32(aK7-aK8 != 0)
	cm = aF
	goto z
mS:
	aLe = m.G1
	aiw = 0
	aLf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aLg = *(*int32)(unsafe.Add(a, uint32(aLe)+uint32(_consts[27])))
	iB = Fn3374(m, aLf, aLg, 1, aiw)
	a = m.M
	if iB != 0 {
		goto vZ
	}
	ar = e
	as = 1266
	at = aiw
	au = g
	goto c
mT:
	aiv = m.Env.PyErr_Occurred(m)
	a = m.M
	if aiv == 0 {
		goto kk
	}
	aLb = m.G17
	aLc = *(*int32)(unsafe.Add(a, uint32(aLb)))
	aLd = m.Env.PyErr_GivenExceptionMatches(m, aiv, aLc)
	a = m.M
	if aLd != 0 {
		goto v0
	}
	zG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zG
	cC = e
	cD = 1250
	cE = zG
	cF = zG
	cG = g
	goto m
kk:
	zH = Fn3164(m, zF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zH
	if zH != 0 {
		akx = zH
		goto cX
	}
	dh = 1250
	di = cI
	goto o
v0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto kk
vZ:
	aix = 0
	aiy = Fn3390(m, d, iB)
	a = m.M
	if !(aix <= aiy) {
		kY = 0
		cp = e
		cq = 1266
		cr = i
		cs = kY
		ct = kY
		cu = kY
		cv = kY
		cw = kY
		cx = iB
		cy = n
		cz = o
		cA = aix
		cB = g
		goto n
	}
	aiz = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < aiz {
		goto kl
	}
	aiA = aiz + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = aiA
	if aiA != 0 {
		goto kl
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
kl:
	if aiy == 0 {
		goto mI
	}
	aiB = 1267
	aLh = m.G1
	aLi = *(*int32)(unsafe.Add(a, uint32(aLh)+uint32(_consts[32])))
	iC = Fn3143(m, aLi)
	a = m.M
	if iC == 0 {
		aiC = 0
		cC = e
		cD = aiB
		cE = aiC
		cF = aiC
		cG = g
		goto m
	}
	aiD = 0
	aiE = Fn3369(m, e, iC)
	a = m.M
	if !(aiD <= aiE) {
		kZ = 0
		cp = e
		cq = aiB
		cr = i
		cs = kZ
		ct = kZ
		cu = kZ
		cv = kZ
		cw = kZ
		cx = iC
		cy = n
		cz = o
		cA = aiD
		cB = g
		goto n
	}
	aiF = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < aiF {
		goto km
	}
	aiG = aiF + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = aiG
	if aiG != 0 {
		goto km
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
km:
	if aiE == 0 {
		goto mO
	}
	aLj = m.G1
	aiH = 0
	aLk = *(*int32)(unsafe.Add(a, uint32(j)))
	aLl = Fn3368(m, aLk)
	a = m.M
	aLm = *(*int32)(unsafe.Add(a, uint32(aLj)+uint32(_consts[38])))
	ek = Fn3308(m, aLl, aLm)
	a = m.M
	if ek == 0 {
		ar = e
		as = 1268
		at = aiH
		au = g
		goto c
	}
	aiI = m.G1
	aLn = *(*int32)(unsafe.Add(a, uint32(aiI)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aLn
	aLo = *(*int32)(unsafe.Add(a, uint32(aiI)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aLo
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ek
	aLp = *(*int32)(unsafe.Add(a, uint32(ek)+8))
	aiJ = *(*int32)(unsafe.Add(a, uint32(ek)+16))
	aiK = Fn3309(m, b+48, 3, aLp+37, aiJ<<25>>31+int32(uint32(aiJ)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aiK
	if aiK == 0 {
		k0 = 0
		cp = e
		cq = 1268
		cr = i
		cs = k0
		ct = k0
		cu = k0
		cv = k0
		cw = k0
		cx = ek
		cy = n
		cz = o
		cA = aiH
		cB = g
		goto n
	}
	aiL = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < aiL {
		goto kn
	}
	aiM = aiL + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = aiM
	if aiM != 0 {
		goto kn
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
kn:
	da = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aiN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aiN
	aLq = m.G1
	aiO = *(*int32)(unsafe.Add(a, uint32(aLq)+uint32(_consts[63])))
	zI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aLr = *(*int32)(unsafe.Add(a, uint32(zI)+4))
	aiP = *(*int32)(unsafe.Add(a, uint32(aLr)+72))
	if aiP == aiN {
		goto v1
	}
	aLs = m.T0[aiP].(func(*base.Module, int32, int32) int32)(m, zI, aiO)
	a = m.M
	bQ = aLs
v2:
	aiQ = 1269
	if bQ == 0 {
		AE = aiQ
		AF = da
		goto bg
	}
	aiR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aiR {
		goto v3
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aiR + 1
v3:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = da
	aLu = m.G1
	aLv = *(*int32)(unsafe.Add(a, uint32(aLu)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bQ
	aiS = m.Env.PyObject_VectorcallMethod(m, aLv, b+36, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aiS
	aiT = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aiT {
		k1 = aiS
		goto v4
	}
	zJ = aiT + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = zJ
	if zJ != 0 {
		aiV = zJ
		goto v5
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	aiU = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aiU {
		goto ko
	}
	aiV = aiU
v5:
	aiW = aiV + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aiW
	if aiW != 0 {
		goto ko
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ko:
	aLw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	k1 = aLw
v4:
	if k1 == 0 {
		ar = e
		as = aiQ
		at = da
		au = g
		goto c
	}
	aiX = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < aiX {
		goto kp
	}
	aiY = aiX + -1
	*(*int32)(unsafe.Add(a, uint32(k1))) = aiY
	if aiY != 0 {
		goto kp
	}
	m.Env.X_Py_Dealloc(m, k1)
	a = m.M
kp:
	aiZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aiZ
	k2 = 1270
	aLx = m.G1
	aLy = *(*int32)(unsafe.Add(a, uint32(aLx)+uint32(_consts[35])))
	el = Fn3143(m, aLy)
	a = m.M
	if el == aiZ {
		ar = e
		as = k2
		at = da
		au = g
		goto c
	}
	aLz = *(*int32)(unsafe.Add(a, uint32(el)+4))
	aLA = m.G28
	if aLz == aLA {
		goto v6
	}
	qh = 0
	ai4 = -2147483647
	iD = el
	ai5 = dm
v7:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = qh
	aLB = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aLB
	aLC = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(aLC)+uint32(_consts[36])))
	if f4 != 0 {
		goto v8
	}
	ajd = qh
	aje = iD
v9:
	qi = 0
	lJ = e
	lK = k2
	lL = i
	lM = qi
	lN = qi
	lO = qi
	lP = qi
	lQ = ajd
	lR = aje
	lS = n
	lT = o
	lU = da
	lV = g
	goto V
v1:
	aLt = m.Env.PyObject_GetAttr(m, zI, aiO)
	a = m.M
	bQ = aLt
	goto v2
v6:
	zK = *(*int32)(unsafe.Add(a, uint32(el)+8))
	zL = *(*int32)(unsafe.Add(a, uint32(el)+12))
	ai0 = *(*int32)(unsafe.Add(a, uint32(zL)))
	if 1073741823 < ai0 {
		goto wa
	}
	*(*int32)(unsafe.Add(a, uint32(zL))) = ai0 + 1
wa:
	ai1 = *(*int32)(unsafe.Add(a, uint32(zK)))
	if 1073741823 < ai1 {
		goto wb
	}
	*(*int32)(unsafe.Add(a, uint32(zK))) = ai1 + 1
wb:
	ai2 = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < ai2 {
		goto kq
	}
	ai3 = ai2 + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = ai3
	if ai3 != 0 {
		goto kq
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
kq:
	qh = zL
	ai4 = 2
	iD = zK
	ai5 = b + 36
	goto v7
wc:
	k3 = 0
	Fn3198(m, ajb, k3, k3)
	a = m.M
	zM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ajf = *(*int32)(unsafe.Add(a, uint32(zM)))
	if 1073741823 < ajf {
		f5 = k2
		em = k3
		f6 = da
		goto y
	}
	ajg = ajf + -1
	*(*int32)(unsafe.Add(a, uint32(zM))) = ajg
	if ajg != 0 {
		f5 = k2
		em = k3
		f6 = da
		goto y
	}
	m.Env.X_Py_Dealloc(m, zM)
	a = m.M
	f5 = k2
	em = k3
	f6 = da
	goto y
v8:
	ai6 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < ai6 {
		goto wd
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = ai6 + 1
wd:
	aLD = m.Env.PyObject_Vectorcall(m, iD, ai5, ai4, f4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aLD
	Fn3129(m, qh)
	a = m.M
	ai7 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < ai7 {
		goto kr
	}
	ai8 = ai7 + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = ai8
	if ai8 != 0 {
		goto kr
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
kr:
	ai9 = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < ai9 {
		goto ks
	}
	aja = ai9 + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = aja
	if aja != 0 {
		goto ks
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
ks:
	ajb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ajb != 0 {
		goto wc
	}
	ajc = 0
	ajd = ajc
	aje = ajc
	goto v9
mN:
	ajB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ajB {
		goto kt
	}
	ajC = ajB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ajC
	if ajC != 0 {
		goto kt
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
kt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aJ = z7
	aK = i
	aL = s
	aM = q
	aN = n
	aO = o
	aP = k
	aQ = l
	aR = t
	aS = u
	aT = h
	aU = e
	aV = g
	aW = Aa
	aX = qj
	goto g
mJ:
	ajG = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < ajG {
		goto ku
	}
	ajH = ajG + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = ajH
	if ajH != 0 {
		goto ku
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
ku:
	if ajF == 0 {
		goto we
	}
	iF = 0
	eo = 1286
	aLV = m.G1
	aLW = *(*int32)(unsafe.Add(a, uint32(aLV)+uint32(_consts[39])))
	iG = Fn3285(m, d, aLW, 2, iF)
	a = m.M
	if iG == iF {
		ar = e
		as = eo
		at = iF
		au = g
		goto c
	}
	aLX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ajI = Fn3150(m, aLX, iG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ajI
	if ajI != 0 {
		goto wf
	}
	k5 = 0
	cp = e
	cq = eo
	cr = i
	cs = k5
	ct = k5
	cu = k5
	cv = k5
	cw = k5
	cx = iG
	cy = n
	cz = o
	cA = iF
	cB = g
	goto n
we:
	aL3 = m.G1
	aL4 = *(*int32)(unsafe.Add(a, uint32(aL3)+uint32(_consts[27])))
	ajM = 1
	qo = Fn3285(m, d, aL4, ajM, ajM)
	a = m.M
	if qo != 0 {
		goto wg
	}
	ajN = 0
	cC = e
	cD = 1291
	cE = ajN
	cF = ajN
	cG = g
	goto m
wf:
	ajJ = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < ajJ {
		goto kv
	}
	ajK = ajJ + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = ajK
	if ajK != 0 {
		goto kv
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
kv:
	aLY = m.G1
	aLZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	qn = m.Env.PyObject_Repr(m, aLZ)
	a = m.M
	if qn == 0 {
		ar = e
		as = eo
		at = iF
		au = g
		goto c
	}
	aL0 = *(*int32)(unsafe.Add(a, uint32(aLY)+uint32(_consts[67])))
	aL1 = *(*int32)(unsafe.Add(a, uint32(qn)+4))
	aL2 = m.G11
	if aL1 == aL2 {
		bR = qn
		goto c3
	}
	ajL = Fn3308(m, qn, aL0)
	a = m.M
	if ajL == 0 {
		ar = e
		as = eo
		at = iF
		au = g
		goto c
	}
	bR = ajL
	goto c3
wg:
	ajO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ajO {
		af = i
		ag = k
		ah = l
		ai = qo
		goto b
	}
	ajP = ajO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ajP
	if ajP != 0 {
		af = i
		ag = k
		ah = l
		ai = qo
		goto b
	}
	iH = qo
	goto G
mG:
	aL6 = *(*int32)(unsafe.Add(a, uint32(aL5)+uint32(_consts[67])))
	aL7 = *(*int32)(unsafe.Add(a, uint32(qp)+4))
	aL8 = m.G11
	if aL7 == aL8 {
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = qp
		goto c1
	}
	ajT = Fn3308(m, qp, aL6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ajT
	if ajT != 0 {
		goto c1
	}
	ajU = 0
	goto mH
mF:
	ajZ = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < ajZ {
		goto kw
	}
	aj0 = ajZ + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = aj0
	if aj0 != 0 {
		goto kw
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
kw:
	Ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Ag
	Ah = m.G1
	aMe = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aMe
	aMf = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aMf
	aMg = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aMg
	aj1 = *(*int32)(unsafe.Add(a, uint32(Ag)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bR
	aj2 = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ep
	aMh = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	aMi = *(*int32)(unsafe.Add(a, uint32(Ag)+8))
	aMj = *(*int32)(unsafe.Add(a, uint32(ep)+8))
	Ai = 25
	Aj = 31
	Ak = 2
	Al = 7
	aj3 = *(*int32)(unsafe.Add(a, uint32(ep)+16))
	db = Fn3309(m, b+48, 6, aMh+aMi+aMj+44, aj1<<(uint(Ai)%32)>>(uint(Aj)%32)+int32(uint32(aj1)>>(uint(Ak)%32))&Al|(aj2<<(uint(Ai)%32)>>(uint(Aj)%32)+int32(uint32(aj2)>>(uint(Ak)%32))&Al)|(aj3<<(uint(Ai)%32)>>(uint(Aj)%32)+int32(uint32(aj3)>>(uint(Ak)%32))&Al))
	a = m.M
	if db == 0 {
		qs = 0
		lb = eo
		lc = i
		ld = qs
		le = qs
		lf = qs
		lg = qs
		lh = ep
		li = bR
		lj = q
		lk = n
		ll = o
		goto Z
	}
	aj4 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aj4 {
		goto kx
	}
	aj5 = aj4 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = aj5
	if aj5 != 0 {
		goto kx
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
kx:
	Am = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj6 = *(*int32)(unsafe.Add(a, uint32(Am)))
	if 1073741823 < aj6 {
		goto ky
	}
	aj7 = aj6 + -1
	*(*int32)(unsafe.Add(a, uint32(Am))) = aj7
	if aj7 != 0 {
		goto ky
	}
	m.Env.X_Py_Dealloc(m, Am)
	a = m.M
ky:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aj8 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < aj8 {
		goto kz
	}
	aj9 = aj8 + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = aj9
	if aj9 != 0 {
		goto kz
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
kz:
	aMk = m.G1
	aka = *(*int32)(unsafe.Add(a, uint32(aMk)+uint32(_consts[63])))
	An = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aMl = *(*int32)(unsafe.Add(a, uint32(An)+4))
	akb = *(*int32)(unsafe.Add(a, uint32(aMl)+72))
	if akb == 0 {
		goto wh
	}
	aMm = m.T0[akb].(func(*base.Module, int32, int32) int32)(m, An, aka)
	a = m.M
	dc = aMm
wi:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dc
	akc = 1287
	if dc == 0 {
		AE = akc
		AF = db
		goto bg
	}
	akd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < akd {
		goto wj
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = akd + 1
wj:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = db
	aMo = m.G1
	aMp = *(*int32)(unsafe.Add(a, uint32(aMo)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dc
	qt = m.Env.PyObject_VectorcallMethod(m, aMp, b+36, int32(-2147483646), int32(0))
	a = m.M
	ake = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < ake {
		goto kA
	}
	akf = ake + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = akf
	if akf != 0 {
		goto kA
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
kA:
	Ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	akg = *(*int32)(unsafe.Add(a, uint32(Ao)))
	if 1073741823 < akg {
		goto kB
	}
	akh = akg + -1
	*(*int32)(unsafe.Add(a, uint32(Ao))) = akh
	if akh != 0 {
		goto kB
	}
	m.Env.X_Py_Dealloc(m, Ao)
	a = m.M
kB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if qt != 0 {
		goto mC
	}
	k7 = akc
	k8 = db
	goto aa
wh:
	aMn = m.Env.PyObject_GetAttr(m, An, aka)
	a = m.M
	dc = aMn
	goto wi
mD:
	aMs = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	aMt = m.G28
	if aMs == aMt {
		goto wk
	}
	er = eq
	qv = -2147483647
	qw = dm
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = db
	aMu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aMu
	aMv = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aMv
	aMw = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(aMw)+uint32(_consts[36])))
	if f7 != 0 {
		goto wl
	}
	aku = er
wm:
	At = 0
	alx = e
	aly = qu
	alz = Ap
	alA = At
	alB = At
	alC = At
	alD = aku
	alE = db
	alF = g
	goto cS
wk:
	Aq = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Aq
	k9 = *(*int32)(unsafe.Add(a, uint32(eq)+8))
	akl = *(*int32)(unsafe.Add(a, uint32(Aq)))
	if 1073741823 < akl {
		goto wn
	}
	*(*int32)(unsafe.Add(a, uint32(Aq))) = akl + 1
wn:
	akm = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < akm {
		goto wo
	}
	*(*int32)(unsafe.Add(a, uint32(k9))) = akm + 1
wo:
	Ar = 2
	As = b + 36
	akn = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < akn {
		er = k9
		qv = Ar
		qw = As
		goto cg
	}
	ako = akn + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = ako
	if ako != 0 {
		er = k9
		qv = Ar
		qw = As
		goto cg
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
	er = k9
	qv = Ar
	qw = As
	goto cg
wp:
	qx = 0
	Fn3198(m, la, qx, qx)
	a = m.M
	akv = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < akv {
		goto cZ
	}
	akw = akv + -1
	*(*int32)(unsafe.Add(a, uint32(la))) = akw
	if akw != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, la)
	a = m.M
	lr = e
	ls = qu
	lt = qx
	lu = db
	lv = g
	goto Y
wl:
	akp = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < akp {
		goto wq
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = akp + 1
wq:
	la = m.Env.PyObject_Vectorcall(m, er, qw, qv, f7)
	a = m.M
	aMx = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3129(m, aMx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	akq = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < akq {
		goto kC
	}
	akr = akq + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = akr
	if akr != 0 {
		goto kC
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
kC:
	aks = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < aks {
		goto kD
	}
	akt = aks + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = akt
	if akt != 0 {
		goto kD
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
kD:
	if la != 0 {
		goto wp
	}
	aku = 0
	goto wm
mB:
	Av = *(*int32)(unsafe.Add(a, uint32(b)+84))
	akz = *(*int32)(unsafe.Add(a, uint32(Av)))
	if 1073741823 < akz {
		goto kE
	}
	akA = akz + -1
	*(*int32)(unsafe.Add(a, uint32(Av))) = akA
	if akA != 0 {
		goto kE
	}
	m.Env.X_Py_Dealloc(m, Av)
	a = m.M
kE:
	akB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = akB
	if aky == akB {
		goto wr
	}
	aMy = m.G1
	aMz = *(*int32)(unsafe.Add(a, uint32(aMy)+uint32(_consts[80])))
	Aw = Fn3143(m, aMz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Aw
	if Aw != 0 {
		goto ws
	}
	bw = 1252
	bx = qy
	goto k
wr:
	qz = 0
	aMA = m.G1
	aMB = *(*int32)(unsafe.Add(a, uint32(aMA)+uint32(_consts[77])))
	akE = m.Env.PySequence_Contains(m, aMB, e)
	a = m.M
	if qz <= akE {
		goto mx
	}
	f8 = 1253
	f9 = qz
	goto x
ws:
	akC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < akC {
		goto kF
	}
	akD = akC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = akD
	if akD != 0 {
		goto kF
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
kF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	lW = Aw
	goto cQ
my:
	aMK = m.G1
	aML = *(*int32)(unsafe.Add(a, uint32(aMK)+uint32(_consts[31])))
	AA = Fn3143(m, aML)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = AA
	akS = 1258
	if AA != 0 {
		goto wt
	}
	al1 = akS
	al2 = 0
	al3 = qz
	goto cO
mA:
	akM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < akM {
		goto kG
	}
	akN = akM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = akN
	if akN != 0 {
		goto kG
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
kG:
	akO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = akO
	aMH = m.G1
	aMI = *(*int32)(unsafe.Add(a, uint32(j)))
	aMJ = *(*int32)(unsafe.Add(a, uint32(aMH)+uint32(_consts[27])))
	akP = 1
	Ay = Fn3285(m, aMI, aMJ, akP, akP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ay
	if Ay == 0 {
		et = 0
		E = qB
		F = r
		G = qA
		C = b
		H = c
		I = e
		J = p
		K = 1256
		L = i
		v = et
		w = akO
		x = et
		y = et
		z = et
		A = et
		N = s
		O = q
		P = n
		Q = o
		R = et
		S = et
		T = k
		U = l
		V = t
		W = u
		X = et
		Y = g
		Z = B
		aa = D
		ab = h
		goto a
	}
	Az = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Ay
	akQ = *(*int32)(unsafe.Add(a, uint32(Az)))
	if 1073741823 < akQ {
		goto kH
	}
	akR = akQ + -1
	*(*int32)(unsafe.Add(a, uint32(Az))) = akR
	if akR != 0 {
		goto kH
	}
	m.Env.X_Py_Dealloc(m, Az)
	a = m.M
kH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	be = qB
	bf = r
	bg = qA
	bh = p
	bi = i
	bj = s
	bk = q
	bl = n
	bm = o
	bn = k
	bo = l
	bp = t
	bq = u
	br = g
	bs = h
	bt = e
	goto j
wt:
	akT = Fn3369(m, e, AA)
	a = m.M
	if akT < 0 {
		AL = akS
		goto be
	}
	AB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	akU = *(*int32)(unsafe.Add(a, uint32(AB)))
	if 1073741823 < akU {
		goto kI
	}
	akV = akU + -1
	*(*int32)(unsafe.Add(a, uint32(AB))) = akV
	if akV != 0 {
		goto kI
	}
	m.Env.X_Py_Dealloc(m, AB)
	a = m.M
kI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if akT == 0 {
		lW = f
		goto cQ
	}
	aMM = m.G1
	aMN = *(*int32)(unsafe.Add(a, uint32(j)))
	aMO = Fn3368(m, aMN)
	a = m.M
	aMP = *(*int32)(unsafe.Add(a, uint32(aMM)+uint32(_consts[38])))
	lm = Fn3308(m, aMO, aMP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lm
	akW = 1260
	if lm == 0 {
		AL = akW
		goto be
	}
	akX = m.G1
	aMQ = *(*int32)(unsafe.Add(a, uint32(akX)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aMQ
	aMR = *(*int32)(unsafe.Add(a, uint32(akX)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aMR
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lm
	aMS = *(*int32)(unsafe.Add(a, uint32(lm)+8))
	akY = *(*int32)(unsafe.Add(a, uint32(lm)+16))
	cn = Fn3309(m, b+48, 3, aMS+37, akY<<25>>31+int32(uint32(akY)>>2)&7)
	a = m.M
	if cn == 0 {
		AL = akW
		goto be
	}
	AC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	akZ = *(*int32)(unsafe.Add(a, uint32(AC)))
	if 1073741823 < akZ {
		goto kJ
	}
	ak0 = akZ + -1
	*(*int32)(unsafe.Add(a, uint32(AC))) = ak0
	if ak0 != 0 {
		goto kJ
	}
	m.Env.X_Py_Dealloc(m, AC)
	a = m.M
kJ:
	ak1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak1
	aMT = m.G1
	ak2 = *(*int32)(unsafe.Add(a, uint32(aMT)+uint32(_consts[63])))
	AD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aMU = *(*int32)(unsafe.Add(a, uint32(AD)+4))
	ak3 = *(*int32)(unsafe.Add(a, uint32(aMU)+72))
	if ak3 == ak1 {
		goto wu
	}
	aMV = m.T0[ak3].(func(*base.Module, int32, int32) int32)(m, AD, ak2)
	a = m.M
	dd = aMV
wv:
	ak4 = 1261
	if dd != 0 {
		goto mt
	}
	AE = ak4
	AF = cn
	goto bg
wu:
	aMW = m.Env.PyObject_GetAttr(m, AD, ak2)
	a = m.M
	dd = aMW
	goto wv
mv:
	AG = *(*int32)(unsafe.Add(a, uint32(ln)+8))
	lp = *(*int32)(unsafe.Add(a, uint32(ln)+12))
	alc = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < alc {
		goto ww
	}
	*(*int32)(unsafe.Add(a, uint32(lp))) = alc + 1
ww:
	ald = *(*int32)(unsafe.Add(a, uint32(AG)))
	if 1073741823 < ald {
		goto wx
	}
	*(*int32)(unsafe.Add(a, uint32(AG))) = ald + 1
wx:
	AH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = AG
	AI = 2
	AJ = b + 36
	ale = *(*int32)(unsafe.Add(a, uint32(AH)))
	if 1073741823 < ale {
		qD = AI
		iJ = lp
		qE = AJ
		goto bf
	}
	alf = ale + -1
	*(*int32)(unsafe.Add(a, uint32(AH))) = alf
	if alf != 0 {
		qD = AI
		iJ = lp
		qE = AJ
		goto bf
	}
	m.Env.X_Py_Dealloc(m, AH)
	a = m.M
	qD = AI
	iJ = lp
	qE = AJ
	goto bf
mw:
	alg = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < alg {
		goto wy
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = alg + 1
wy:
	aM7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	lq = m.Env.PyObject_Vectorcall(m, aM7, qE, qD, ga)
	a = m.M
	Fn3129(m, iJ)
	a = m.M
	alh = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < alh {
		goto kK
	}
	ali = alh + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = ali
	if ali != 0 {
		goto kK
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
kK:
	AK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	alj = *(*int32)(unsafe.Add(a, uint32(AK)))
	if 1073741823 < alj {
		goto kL
	}
	alk = alj + -1
	*(*int32)(unsafe.Add(a, uint32(AK))) = alk
	if alk != 0 {
		goto kL
	}
	m.Env.X_Py_Dealloc(m, AK)
	a = m.M
kL:
	all = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = all
	if lq == 0 {
		qG = lo
		qH = 0
		qI = all
		qJ = cn
		goto aq
	}
	qF = 0
	Fn3198(m, lq, qF, qF)
	a = m.M
	alm = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < alm {
		goto cR
	}
	aln = alm + -1
	*(*int32)(unsafe.Add(a, uint32(lq))) = aln
	if aln != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, lq)
	a = m.M
	lr = e
	ls = lo
	lt = qF
	lu = cn
	lv = g
	goto Y
al:
	if iL != 0 {
		lX = iL
		goto bd
	}
	qK = 0
	alN = 1264
	alO = qK
	alP = qK
	alQ = qy
	alR = qK
	alS = qK
	alT = lW
	goto cP
wz:
	alL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if alJ != 0 {
		goto wA
	}
	alM = alL
wB:
	aNi = m.Env.PyLong_FromLong(m, alM+1)
	a = m.M
	iL = aNi
	goto al
mr:
	aNf = m.G22
	if alH != aNf {
		goto wC
	}
	aPh = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aNg = m.Env.PyFloat_FromDouble(m, base.F64_add(aPh, float64(1)))
	a = m.M
	iL = aNg
	goto al
ms:
	alJ = AM & 2
	alK = int32(uint32(AM) >> 3)
	if alK == 1 {
		goto wz
	}
	if alK != 2 {
		goto wD
	}
	aO6 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	aO7 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	aqv = aO6<<30 | aO7
	if alJ != 0 {
		goto wE
	}
	aqw = aqv
wF:
	aNa = m.Env.PyLong_FromLongLong(m, aqw+1)
	a = m.M
	iL = aNa
	goto al
wD:
	aNb = m.G25
	aNc = *(*int32)(unsafe.Add(a, uint32(aNb)+48))
	aNd = *(*int32)(unsafe.Add(a, uint32(aNc)))
	aNe = m.T0[aNd].(func(*base.Module, int32, int32) int32)(m, d, iK)
	a = m.M
	iL = aNe
	goto al
wE:
	aqw = 0 - aqv
	goto wF
wC:
	aNh = m.Env.PyNumber_InPlaceAdd(m, d, iK)
	a = m.M
	iL = aNh
	goto al
wA:
	alM = 0 - alL
	goto wB
mq:
	alW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < alW {
		goto kM
	}
	alX = alW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = alX
	if alX != 0 {
		goto kM
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
kM:
	alY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = alY
	aNj = *(*int32)(unsafe.Add(a, uint32(j)))
	AN = Fn3359(m, aNj, co, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = AN
	if AN == 0 {
		eu = 0
		E = f
		F = r
		G = co
		C = b
		H = c
		I = e
		J = p
		K = 1244
		L = i
		v = eu
		w = alY
		x = eu
		y = eu
		z = eu
		A = eu
		N = s
		O = q
		P = n
		Q = o
		R = eu
		S = eu
		T = k
		U = l
		V = t
		W = u
		X = eu
		Y = g
		Z = B
		aa = D
		ab = h
		goto a
	}
	AO = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = AN
	alZ = *(*int32)(unsafe.Add(a, uint32(AO)))
	if 1073741823 < alZ {
		goto kN
	}
	al0 = alZ + -1
	*(*int32)(unsafe.Add(a, uint32(AO))) = al0
	if al0 != 0 {
		goto kN
	}
	m.Env.X_Py_Dealloc(m, AO)
	a = m.M
kN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	be = f
	bf = r
	bg = co
	bh = p
	bi = i
	bj = s
	bk = q
	bl = n
	bm = o
	bn = k
	bo = l
	bp = t
	bq = u
	br = g
	bs = h
	bt = e
	goto j
cF:
	amj = m.G1
	aNp = *(*int32)(unsafe.Add(a, uint32(amj)+uint32(_consts[15])))
	AT = *(*int32)(unsafe.Add(a, uint32(amj)+uint32(_consts[114])))
	aNq = *(*int32)(unsafe.Add(a, uint32(AT)+12))
	lZ = m.Env.X_PyDict_GetItem_KnownHash(m, aNp, AT, aNq)
	a = m.M
	if lZ == 0 {
		goto wG
	}
	amk = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if 1073741823 < amk {
		de = lZ
		goto kO
	}
	*(*int32)(unsafe.Add(a, uint32(lZ))) = amk + 1
	de = lZ
kO:
	aNu = m.G1
	amn = *(*int32)(unsafe.Add(a, uint32(aNu)+uint32(_consts[45])))
	aNv = *(*int32)(unsafe.Add(a, uint32(de)+4))
	amo = *(*int32)(unsafe.Add(a, uint32(aNv)+72))
	if amo == 0 {
		goto wH
	}
	aNw = m.T0[amo].(func(*base.Module, int32, int32) int32)(m, de, amn)
	a = m.M
	df = aNw
wI:
	amp = 1224
	if df != 0 {
		goto wJ
	}
	AU = 0
	Bp = amp
	Bq = iM
	Br = AU
	Bs = AU
	Bt = AU
	Bu = de
	goto a8
l7:
	amc = m.Env.PyErr_Occurred(m)
	a = m.M
	if amc == 0 {
		goto kP
	}
	aNm = m.G17
	aNn = *(*int32)(unsafe.Add(a, uint32(aNm)))
	aNo = m.Env.PyErr_GivenExceptionMatches(m, amc, aNn)
	a = m.M
	if aNo != 0 {
		goto wK
	}
	amd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = amd
	dh = qM
	di = amd
	goto o
kP:
	AR = Fn3164(m, AQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = AR
	if AR == 0 {
		mB = qM
		mC = iM
		goto Q
	}
	ame = AR
	goto l9
wK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto kP
wG:
	aml = m.Env.PyErr_Occurred(m)
	a = m.M
	if aml == 0 {
		goto wL
	}
	aNr = m.G17
	aNs = *(*int32)(unsafe.Add(a, uint32(aNr)))
	aNt = m.Env.PyErr_GivenExceptionMatches(m, aml, aNs)
	a = m.M
	if aNt == 0 {
		goto cq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
wL:
	amm = Fn3164(m, AT)
	a = m.M
	if amm == 0 {
		goto cq
	}
	de = amm
	goto kO
wH:
	aNx = m.Env.PyObject_GetAttr(m, de, amn)
	a = m.M
	df = aNx
	goto wI
wJ:
	amq = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < amq {
		goto kQ
	}
	amr = amq + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = amr
	if amr != 0 {
		goto kQ
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
kQ:
	aNy = *(*int32)(unsafe.Add(a, uint32(df)+4))
	aNz = m.G28
	if aNy == aNz {
		goto wM
	}
	iN = 0
	l3 = df
	amw = m4
	amx = -2147483645
wN:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iN
	aNA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aNA
	aO8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO8
	amy = 0
	aNB = Fn3151(m, l3, amw, amx, amy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aNB
	if iN == amy {
		goto ch
	}
	amz = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < amz {
		goto ch
	}
	amA = amz + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = amA
	if amA != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
ch:
	amB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < amB {
		goto kR
	}
	amC = amB + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = amC
	if amC != 0 {
		goto kR
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
kR:
	amD = 0
	bS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bS != 0 {
		goto wO
	}
	amE = 0
	ao4 = amp
	ao5 = amE
	ao6 = amE
	ao7 = amD
	goto cp
wM:
	AV = *(*int32)(unsafe.Add(a, uint32(df)+8))
	AW = *(*int32)(unsafe.Add(a, uint32(df)+12))
	ams = *(*int32)(unsafe.Add(a, uint32(AW)))
	if 1073741823 < ams {
		goto wP
	}
	*(*int32)(unsafe.Add(a, uint32(AW))) = ams + 1
wP:
	amt = *(*int32)(unsafe.Add(a, uint32(AV)))
	if 1073741823 < amt {
		goto wQ
	}
	*(*int32)(unsafe.Add(a, uint32(AV))) = amt + 1
wQ:
	amu = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < amu {
		goto kS
	}
	amv = amu + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = amv
	if amv != 0 {
		goto kS
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
kS:
	iN = AW
	l3 = AV
	amw = b + 48
	amx = 4
	goto wN
wO:
	if g == 0 {
		goto ci
	}
	amF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < amF {
		goto ci
	}
	amG = amF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = amG
	if amG != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	amH = m.G5
	if bS == amH {
		iO = e
		l5 = amH
		goto cH
	}
	amI = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < amI {
		goto wR
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = amI + 1
wR:
	amJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = amJ
	aNC = m.G1
	aND = *(*int32)(unsafe.Add(a, uint32(aNC)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bS
	amK = m.Env.PyObject_VectorcallMethod(m, aND, b+48, int32(-2147483647), amJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = amK
	amL = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < amL {
		AX = amK
		goto wS
	}
	amM = amL + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = amM
	if amM != 0 {
		goto wT
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
wT:
	aNE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	AX = aNE
wS:
	if AX == 0 {
		Bm = 1226
		Bn = amD
		goto a9
	}
	AY = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = AX
	amN = *(*int32)(unsafe.Add(a, uint32(AY)))
	if 1073741823 < amN {
		goto kT
	}
	amO = amN + -1
	*(*int32)(unsafe.Add(a, uint32(AY))) = amO
	if amO != 0 {
		goto kT
	}
	m.Env.X_Py_Dealloc(m, AY)
	a = m.M
kT:
	qN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qN
	aNF = *(*int32)(unsafe.Add(a, uint32(j)))
	aNG = *(*int32)(unsafe.Add(a, uint32(ac)))
	amP = Fn3343(m, aNF, aNG)
	a = m.M
	if !(qN <= amP) {
		Bm = 1227
		Bn = qN
		goto a9
	}
	if amP != 0 {
		a2 = e
		a3 = bS
		goto E
	}
	AZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	qO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	amQ = *(*int32)(unsafe.Add(a, uint32(qO)+4))
	amR = *(*int32)(unsafe.Add(a, uint32(amQ)+52))
	amS = *(*int32)(unsafe.Add(a, uint32(amQ)+56))
	if amS == 0 {
		goto kU
	}
	amT = *(*int32)(unsafe.Add(a, uint32(amS)+4))
	if amT == 0 {
		goto kU
	}
	aNH = m.T0[amT].(func(*base.Module, int32, int32) int32)(m, qO, AZ)
	a = m.M
	l4 = aNH
kV:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l4
	if l4 != 0 {
		goto wU
	}
	Bm = 1229
	Bn = qN
	goto a9
kU:
	if amR == 0 {
		goto wV
	}
	aNI = *(*int32)(unsafe.Add(a, uint32(amR)+12))
	if aNI != 0 {
		aNJ = Fn3169(m, qO, AZ)
		a = m.M
		l4 = aNJ
		goto kV
	}
wV:
	aNK = Fn3170(m, qO, AZ)
	a = m.M
	l4 = aNK
	goto kV
wU:
	amU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < amU {
		goto kW
	}
	amV = amU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = amV
	if amV != 0 {
		goto kW
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
kW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	iO = l4
	l5 = bS
	goto cH
mb:
	am1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if am1 == 0 {
		goto kX
	}
	aNQ = m.G17
	aNR = *(*int32)(unsafe.Add(a, uint32(aNQ)))
	aNS = m.Env.PyErr_GivenExceptionMatches(m, am1, aNR)
	a = m.M
	if aNS != 0 {
		goto wW
	}
	am2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am2
	Bc = am2
	goto bb
kX:
	A2 = Fn3164(m, A1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A2
	if A2 != 0 {
		anI = A2
		goto cy
	}
	Bc = iM
	goto bb
wW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto kX
lF:
	am5 = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < am5 {
		goto kY
	}
	am6 = am5 + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = am6
	if am6 != 0 {
		goto kY
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
kY:
	am7 = *(*int32)(unsafe.Add(a, uint32(qQ)))
	if 1073741823 < am7 {
		goto kZ
	}
	am8 = am7 + -1
	*(*int32)(unsafe.Add(a, uint32(qQ))) = am8
	if am8 != 0 {
		goto kZ
	}
	m.Env.X_Py_Dealloc(m, qQ)
	a = m.M
kZ:
	gc = *(*int32)(unsafe.Add(a, uint32(ac)))
	am9 = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < am9 {
		goto wX
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = am9 + 1
wX:
	aNW = m.G1
	aNX = *(*int32)(unsafe.Add(a, uint32(aNW)+uint32(_consts[62])))
	aNY = m.G23
	qR = Fn3398(m, B, aNX, gc, aNY)
	a = m.M
	if qR == 0 {
		A3 = 0
		aoM = a2
		aoN = 1778
		aoO = A3
		aoP = A3
		aoQ = gc
		aoR = A3
		aoS = a3
		goto lG
	}
	ana = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < ana {
		goto k0
	}
	anb = ana + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = anb
	if anb != 0 {
		goto k0
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
k0:
	anc = *(*int32)(unsafe.Add(a, uint32(qR)))
	if 1073741823 < anc {
		goto k1
	}
	and = anc + -1
	*(*int32)(unsafe.Add(a, uint32(qR))) = and
	if and != 0 {
		goto k1
	}
	m.Env.X_Py_Dealloc(m, qR)
	a = m.M
k1:
	aNZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	iP = Fn3360(m, aNZ, d)
	a = m.M
	if iP == 0 {
		ev = a2
		ew = 1779
		ex = a3
		goto r
	}
	aN0 = m.G1
	aN1 = *(*int32)(unsafe.Add(a, uint32(aN0)+uint32(_consts[74])))
	aN2 = m.G23
	qS = Fn3398(m, B, aN1, iP, aN2)
	a = m.M
	if qS == 0 {
		cC = a2
		cD = 1779
		cE = 0
		cF = iP
		cG = a3
		goto m
	}
	ane = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < ane {
		goto k2
	}
	anf = ane + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = anf
	if anf != 0 {
		goto k2
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
k2:
	ang = *(*int32)(unsafe.Add(a, uint32(qS)))
	if 1073741823 < ang {
		goto k3
	}
	anh = ang + -1
	*(*int32)(unsafe.Add(a, uint32(qS))) = anh
	if anh != 0 {
		goto k3
	}
	m.Env.X_Py_Dealloc(m, qS)
	a = m.M
k3:
	aN3 = m.G1
	ani = *(*int32)(unsafe.Add(a, uint32(aN3)+uint32(_consts[3])))
	A4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aN4 = *(*int32)(unsafe.Add(a, uint32(A4)+4))
	anj = *(*int32)(unsafe.Add(a, uint32(aN4)+76))
	if anj == 0 {
		goto wY
	}
	aN5 = m.T0[anj].(func(*base.Module, int32, int32, int32) int32)(m, A4, ani, f)
	a = m.M
	ank = aN5
wZ:
	anl = 0
	if anl <= ank {
		goto w0
	}
	ar = a2
	as = 1782
	at = anl
	au = a3
	goto c
wY:
	aN6 = m.Env.PyObject_SetAttr(m, A4, ani, f)
	a = m.M
	ank = aN6
	goto wZ
w0:
	aN7 = m.G1
	anm = *(*int32)(unsafe.Add(a, uint32(aN7)+uint32(_consts[4])))
	A5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aN8 = *(*int32)(unsafe.Add(a, uint32(A5)+4))
	ann = *(*int32)(unsafe.Add(a, uint32(aN8)+76))
	if ann == 0 {
		goto w1
	}
	aN9 = m.T0[ann].(func(*base.Module, int32, int32, int32) int32)(m, A5, anm, d)
	a = m.M
	ano = aN9
w2:
	anp = 0
	if anp <= ano {
		goto w3
	}
	ar = a2
	as = 1783
	at = anp
	au = a3
	goto c
w1:
	aOa = m.Env.PyObject_SetAttr(m, A5, anm, d)
	a = m.M
	ano = aOa
	goto w2
w3:
	aOb = m.G1
	anq = *(*int32)(unsafe.Add(a, uint32(aOb)+uint32(_consts[5])))
	A6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aOc = *(*int32)(unsafe.Add(a, uint32(A6)+4))
	anr = *(*int32)(unsafe.Add(a, uint32(aOc)+76))
	if anr == 0 {
		goto w4
	}
	aOd = m.T0[anr].(func(*base.Module, int32, int32, int32) int32)(m, A6, anq, h)
	a = m.M
	ans = aOd
w5:
	ant = 0
	if ant <= ans {
		goto w6
	}
	ar = a2
	as = 1784
	at = ant
	au = a3
	goto c
w4:
	aOe = m.Env.PyObject_SetAttr(m, A6, anq, h)
	a = m.M
	ans = aOe
	goto w5
w6:
	aOf = m.G1
	anu = *(*int32)(unsafe.Add(a, uint32(aOf)+uint32(_consts[6])))
	A7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aOg = *(*int32)(unsafe.Add(a, uint32(A7)+4))
	anv = *(*int32)(unsafe.Add(a, uint32(aOg)+76))
	if anv == 0 {
		goto w7
	}
	aOh = m.T0[anv].(func(*base.Module, int32, int32, int32) int32)(m, A7, anu, p)
	a = m.M
	anw = aOh
w8:
	anx = 0
	if anx <= anw {
		goto w9
	}
	ar = a2
	as = 1785
	at = anx
	au = a3
	goto c
w7:
	aOi = m.Env.PyObject_SetAttr(m, A7, anu, p)
	a = m.M
	anw = aOi
	goto w8
w9:
	aOj = m.G1
	anz = *(*int32)(unsafe.Add(a, uint32(aOj)+uint32(_consts[7])))
	anA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aOk = *(*int32)(unsafe.Add(a, uint32(A8)+4))
	anB = *(*int32)(unsafe.Add(a, uint32(aOk)+76))
	if anB == 0 {
		goto xa
	}
	aOl = m.T0[anB].(func(*base.Module, int32, int32, int32) int32)(m, A8, anz, anA)
	a = m.M
	anC = aOl
xb:
	anD = 0
	if anD <= anC {
		goto xc
	}
	ar = a2
	as = 1786
	at = anD
	au = a3
	goto c
xa:
	aOm = m.Env.PyObject_SetAttr(m, A8, anz, anA)
	a = m.M
	anC = aOm
	goto xb
xc:
	A9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	anE = *(*int32)(unsafe.Add(a, uint32(A9)))
	if 1073741823 < anE {
		anF = A9
		goto xd
	}
	*(*int32)(unsafe.Add(a, uint32(A9))) = anE + 1
	aOn = *(*int32)(unsafe.Add(a, uint32(ac)))
	anF = aOn
xd:
	anG = 0
	mE = f
	mF = r
	mG = d
	apH = b
	rg = c
	mH = a2
	mI = p
	mJ = i
	apI = anF
	mK = s
	mL = q
	mM = n
	mN = o
	mO = anG
	mP = anG
	mQ = k
	mR = l
	mS = t
	mT = u
	mU = 0
	mV = a3
	mW = B
	mX = D
	mY = h
	goto le
cx:
	Bd = Fn3164(m, Bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Bd
	if Bd != 0 {
		qV = Bd
		goto cu
	}
	ma = 1235
	mb = l7
	goto U
lT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cx
lP:
	anS = m.Env.PyErr_Occurred(m)
	a = m.M
	if anS == 0 {
		goto k4
	}
	aOw = m.G17
	aOx = *(*int32)(unsafe.Add(a, uint32(aOw)))
	aOy = m.Env.PyErr_GivenExceptionMatches(m, anS, aOx)
	a = m.M
	if aOy != 0 {
		goto xe
	}
	anT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = anT
	ma = 1237
	mb = anT
	goto U
k4:
	Bf = Fn3164(m, Be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Bf
	if Bf != 0 {
		qT = Bf
		goto lR
	}
	ma = 1237
	mb = l7
	goto U
xe:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k4
xf:
	aos = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	if aoq != 0 {
		goto xg
	}
	aot = aos
xh:
	aOK = m.Env.PyLong_FromLong(m, aot+-1)
	a = m.M
	ez = aOK
	goto T
lL:
	aOH = m.G22
	if aoo != aOH {
		goto xi
	}
	aPi = *(*float64)(unsafe.Add(a, uint32(ey)+8))
	aOI = m.Env.PyFloat_FromDouble(m, base.F64_add(aPi, float64(-1)))
	a = m.M
	ez = aOI
	goto T
lM:
	aoq = Bh & 2
	aor = int32(uint32(Bh) >> 3)
	if aor == 1 {
		goto xf
	}
	if aor != 2 {
		goto xj
	}
	aO9 = int64(*(*uint32)(unsafe.Add(a, uint32(ey)+16)))
	aPa = int64(*(*uint32)(unsafe.Add(a, uint32(ey)+12)))
	aqx = aO9<<30 | aPa
	if aoq != 0 {
		goto xk
	}
	aqy = aqx
xl:
	aOC = m.Env.PyLong_FromLongLong(m, aqy+-1)
	a = m.M
	ez = aOC
	goto T
xj:
	aOD = m.G25
	aOE = *(*int32)(unsafe.Add(a, uint32(aOD)+48))
	aOF = *(*int32)(unsafe.Add(a, uint32(aOE)+4))
	aOG = m.T0[aOF].(func(*base.Module, int32, int32) int32)(m, ey, aop)
	a = m.M
	ez = aOG
	goto T
xk:
	aqy = 0 - aqx
	goto xl
xi:
	aOJ = m.Env.PyNumber_InPlaceSubtract(m, ey, aop)
	a = m.M
	ez = aOJ
	goto T
xg:
	aot = 0 - aos
	goto xh
lN:
	Bi = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ez
	aou = *(*int32)(unsafe.Add(a, uint32(Bi)))
	if 1073741823 < aou {
		goto k5
	}
	aov = aou + -1
	*(*int32)(unsafe.Add(a, uint32(Bi))) = aov
	if aov != 0 {
		goto k5
	}
	m.Env.X_Py_Dealloc(m, Bi)
	a = m.M
k5:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aJ = p
	aK = i
	aL = s
	aM = q
	aN = n
	aO = o
	aP = k
	aQ = l
	aR = t
	aS = u
	aT = h
	aU = iO
	aV = l5
	aW = iQ
	aX = qP
	goto g
am:
	if iS != 0 {
		Bk = iS
		goto ba
	}
	eC = 0
	mc = aU
	md = aJ
	me = 1767
	mf = aK
	mg = eC
	mh = i0
	mi = eC
	mj = eC
	mk = eC
	ml = eC
	mm = aL
	mn = aM
	mo = aN
	mp = aO
	mq = eC
	mr = eC
	ms = aP
	mt = aQ
	mu = aR
	mv = aS
	mw = eC
	mx = aV
	my = aT
	mz = aW
	mA = aX
	goto R
xm:
	aoA = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	if aoy != 0 {
		goto xn
	}
	aoB = aoA
xo:
	aOV = m.Env.PyLong_FromLong(m, aoB+1)
	a = m.M
	iS = aOV
	goto am
lJ:
	aOS = m.G22
	if aow != aOS {
		goto xp
	}
	aPj = *(*float64)(unsafe.Add(a, uint32(eB)+8))
	aOT = m.Env.PyFloat_FromDouble(m, base.F64_add(aPj, float64(1)))
	a = m.M
	iS = aOT
	goto am
lK:
	aoy = Bj & 2
	aoz = int32(uint32(Bj) >> 3)
	if aoz == 1 {
		goto xm
	}
	if aoz != 2 {
		goto xq
	}
	aPb = int64(*(*uint32)(unsafe.Add(a, uint32(eB)+16)))
	aPc = int64(*(*uint32)(unsafe.Add(a, uint32(eB)+12)))
	aqz = aPb<<30 | aPc
	if aoy != 0 {
		goto xr
	}
	aqA = aqz
xs:
	aON = m.Env.PyLong_FromLongLong(m, aqA+1)
	a = m.M
	iS = aON
	goto am
xq:
	aOO = m.G25
	aOP = *(*int32)(unsafe.Add(a, uint32(aOO)+48))
	aOQ = *(*int32)(unsafe.Add(a, uint32(aOP)))
	aOR = m.T0[aOQ].(func(*base.Module, int32, int32) int32)(m, eB, iR)
	a = m.M
	iS = aOR
	goto am
xr:
	aqA = 0 - aqz
	goto xs
xp:
	aOU = m.Env.PyNumber_InPlaceAdd(m, eB, iR)
	a = m.M
	iS = aOU
	goto am
xn:
	aoB = 0 - aoA
	goto xo
}
