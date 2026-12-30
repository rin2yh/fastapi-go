//go:build !arm64 && !amd64

package p3

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p2"
	"unsafe"
)

func Fn3021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ri, aqC, b, BJ, mZ, BK, aqD, BL, BM, dj, aqE, aqF, BN, BO, BP, BQ int32
	var BR, BS, c, BT, BU, BV, aqG, BW, rj, aqH, BX, aqI, aqJ, eR, dk, BY int32
	var aqK, iU, rk, BZ, B0, B1, m0, aqL, aqM, B2, aqN, aqO, B3, aqP, B4, rl int32
	var aqQ, B5, aqR, aqS, bD, aqT, B6, rm, aqU, B7, aqV, aqW, bZ, ak, aqX, B8 int32
	var rn, aqY, B9, aqZ, aq0, cH, an, aq1, Ca, ro, aq2, Cb, aq3, aq4, dl, aq int32
	var aq5, Cc, rp, aq6, Cd, aq7, aq8, m1, av, Ce, aq9, rq, Cf, ara, arb, Cg int32
	var iV, Ch, Ci, arc, ard, are, Cj, Ck, arf, arg, arh, rr, iW, ari, arj, ark int32
	var arl, D, arm, rs, Cl, arn, m2, Cm, rt, Cn, Co, Cp, bE, eS, Cq, Cr int32
	var aro, arp, arq, Cs, Ct, arr, ars, art, Cu, Cv, aru, arv, arw, Cw, Cx, arx int32
	var ary, arz, ru, iX, arA, arB, arC, arD, m3, arE, rv, Cy, arF, Cz, ac, j int32
	var iY, B, rw, arG, arH, CA, ay, m4, dm, dn, by, f, r, d, CB, p int32
	var i, s, q, n, o, k, l, t, u, g, h, eT, rx, m5, CC, CD int32
	var CE, CF, arI, arJ, arK, arL, e, CG, do, CH, CI, CJ, CK, arM, ry, arN int32
	var iZ, CL, CM, arO, arP, arQ, CN, rz, CO, CP, i0, CQ, rA, CR, CS, CT int32
	var arR, CU, arS, rB, arT, i1, CV, CW, arU, arV, arW, CX, rC, arX, rD, arY int32
	var i2, CY, CZ, arZ, ar0, ar1, C0, rE, C1, cI, C2, rF, C3, C4, C5, ar2 int32
	var C6, C7, ar3, ar4, ar5, C8, ar6, C9, Da, ar7, rG, ar8, i3, Db, Dc, ar9 int32
	var asa, asb, Dd, eU, De, Df, Dg, Dh, Di, asc, Dj, Dk, asd, ase, asf, Dl int32
	var asg, Dm, Dn, ash, rH, asi, i4, Do, Dp, asj, ask, asl, Dq, eV, Dr, Ds int32
	var rI, Dt, Du, m6, Dv, asm, asn, Dw, aso, asp, b0, asq, asr, ass, ast, Dx int32
	var rJ, Dy, asu, asv, gH, Dz, rK, DA, DB, rL, asw, asx, gI, DC, rM, DD int32
	var DE, asy, asz, DF, DG, asA, DH, rN, asB, DI, asC, asD, cJ, asE, DJ, asF int32
	var DK, asG, asH, rO, rP, DL, DM, asI, m7, asJ, asK, m8, rQ, rR, DN, DO int32
	var DP, DQ, asL, asM, rS, DR, DS, asN, asO, asP, DT, DU, dp, rT, DV, DW int32
	var m9, DX, asQ, DY, asR, asS, DZ, asT, rU, asU, ax, asV, D0, asW, asX, D1 int32
	var D2, rV, D3, asY, a0, asZ, as0, D4, as1, i5, as2, as3, D5, na, rW, D6 int32
	var D7, dq, nb, rX, D8, D9, Ea, Eb, eW, as4, az, Ec, as5, as6, rY, rZ int32
	var as7, as8, as9, b1, r0, Ed, Ee, ata, atb, atc, atd, Ef, Eg, ate, atf, r1 int32
	var Eh, Ei, r2, Ej, Ek, El, atg, ath, r3, Em, r4, En, Eo, Ep, Eq, i6 int32
	var Er, Es, Et, ati, atj, atk, Eu, r5, r6, Ev, Ew, atl, Ex, r7, atm, Ey int32
	var atn, ato, nc, atp, atq, atr, ats, r8, Ez, EA, EB, att, atu, gJ, EC, ED int32
	var EE, atv, atw, atx, EF, r9, nd, sa, EG, EH, aty, atz, sb, EI, sc, EJ int32
	var EK, EL, ne, EM, atA, atB, EN, atC, EO, atD, atE, aG, sd, atF, atG, EP int32
	var EQ, se, ER, atH, a1, ES, atI, sf, nf, sg, ET, EU, EV, EW, ng, EX int32
	var atJ, EY, atK, EZ, atL, sh, atM, aH, atN, nh, atO, atP, E0, i7, si, atQ int32
	var E1, atR, atS, atT, atU, atV, atW, atX, atY, atZ, at0, at1, ni, sj, at2, at3 int32
	var E2, E3, sk, E4, E5, sl, at4, sm, E6, at5, at6, at7, sn, E7, so, E8 int32
	var at8, at9, sp, E9, nj, nk, sq, Fa, Fb, Fc, Fd, nl, Fe, aua, Ff, Fg int32
	var aub, sr, auc, nm, aud, Fh, Fi, aue, ss, Fj, auf, aug, Fk, st, Fl, Fm int32
	var nn, Fn, auh, Fo, aui, Fp, auj, gK, auk, b2, aul, aum, aun, auo, aup, Fq int32
	var su, sv, Fr, auq, Fs, sw, Ft, Fu, aur, aus, gL, Fv, sx, Fw, Fx, Fy int32
	var aut, auu, gM, i8, Fz, sy, FA, FB, auv, no, auw, aux, auy, FC, dr, FD int32
	var auz, auA, auB, FE, FF, sz, FG, FH, b3, FI, auC, FJ, sA, auD, FK, auE int32
	var auF, bF, FL, i9, FM, auG, auH, FN, FO, sB, FP, FQ, FR, auI, ja, FS int32
	var FT, FU, gN, auJ, auK, ds, auL, auM, sC, sD, FV, FW, FX, FY, np, FZ int32
	var gO, F0, auN, auO, eX, F1, auP, F2, F3, F4, F5, F6, F7, jb, sE, F8 int32
	var F9, Ga, auQ, auR, jc, Gb, Gc, auS, auT, sF, Gd, Ge, sG, Gf, Gg, Gh int32
	var auU, auV, sH, sI, Gi, sJ, Gj, Gk, Gl, auW, jd, nq, auX, auY, auZ, sK int32
	var nr, Gm, au0, Gn, Go, au1, ns, au2, nt, au3, Gp, Gq, au4, sL, Gr, au5 int32
	var au6, sM, Gs, Gt, au7, sN, Gu, au8, au9, sO, Gv, Gw, ava, avb, Gx, dt int32
	var Gy, Gz, avc, avd, gP, GA, sP, GB, GC, ave, avf, GD, avg, avh, gQ, GE int32
	var sQ, GF, GG, avi, GH, sR, avj, GI, avk, avl, eY, GJ, avm, avn, avo, avp int32
	var sS, GK, GL, avq, sT, GM, avr, avs, gR, GN, GO, GP, avt, avu, je, GQ int32
	var GR, avv, avw, avx, GS, GT, sU, GU, GV, sV, avy, GW, avz, gS, GX, sW int32
	var GY, GZ, avA, avB, G2, nu, G3, G4, nv, G6, avC, G7, avD, sX, avE, avF int32
	var nw, avG, nx, avH, G8, Ha, avI, Hb, sY, avJ, Hc, avK, avL, eZ, avM, avN int32
	var avO, avP, sZ, Hd, He, avQ, s0, Hf, avR, avS, gT, Hg, Hh, Hi, avT, avU int32
	var jf, Hj, Hk, avV, avW, avX, Hl, Hm, s1, Hn, Ho, ny, avY, Hp, avZ, av0 int32
	var gU, Hq, s2, Hr, Hs, Ht, av1, av2, s3, Hu, Hv, av3, av4, Hw, Hx, du int32
	var Hy, Hz, HA, av5, av6, gV, HB, s4, HC, HD, HE, av7, av8, s5, HF, HG int32
	var av9, awa, HH, HI, dv, HJ, HK, nz, awb, awc, HL, awd, awe, s6, HM, HN int32
	var awf, s7, HO, awg, awh, s8, HP, HQ, awi, awj, HR, dw, HS, HT, nA, HU int32
	var awk, HV, awl, s9, awm, awn, nB, awo, nC, awp, HW, HX, awq, HY, ta, awr int32
	var HZ, aws, awt, e0, awu, awv, aww, awx, tb, H0, H1, awy, tc, H2, awz, awA int32
	var gW, H3, H4, H5, awB, awC, jg, H6, H7, awD, awE, awF, H8, H9, td, Ia int32
	var Ib, jh, awG, awH, gX, gY, gZ, ji, Ic, te, Id, Ie, awI, g0, awJ, awK int32
	var awL, If, awM, nD, Ig, Ih, Ii, awN, awO, tf, Ij, tg, Ik, Il, Im, awP int32
	var th, In, awQ, awR, nE, Io, Ip, nF, Iq, Ir, awS, Is, awT, awU, nG, It int32
	var Iu, nH, Iv, Iw, awV, ti, awW, awX, nI, Ix, Iy, awY, tj, Iz, awZ, aw0 int32
	var tk, IA, IB, aw1, tl, IC, aw2, aw3, ID, tm, IE, IF, aw4, tn, IG, aw5 int32
	var aw6, to, IH, II, aw7, aw8, tp, dx, IJ, IK, aw9, axa, tq, jj, IL, b4 int32
	var tr, IM, IN, axb, axc, axd, axe, IO, ts, IP, axf, axg, g1, IQ, tt, IR int32
	var IS, IT, tu, axh, axi, IU, nJ, IV, axj, IW, axk, tv, axl, axm, a4, axn int32
	var IX, axo, axp, IY, IZ, axq, aY, nK, I0, axr, I1, axs, I2, axt, axu, I3 int32
	var b5, axv, axw, axx, axy, axz, I4, tw, I5, axA, axB, g2, I6, I7, I8, I9 int32
	var e1, axC, axD, Ja, axE, axF, dy, axG, Jb, axH, Jc, axI, axJ, tx, jk, Jd int32
	var Je, ty, axK, axL, tz, jl, Jf, Jg, tA, tB, tC, Jh, Ji, nL, jm, nM int32
	var axM, axN, bz, tD, Jj, Jk, axO, Jl, axP, Jm, nN, axQ, axR, Jn, axS, tE int32
	var Jo, Jp, tF, axT, axU, Jq, axV, axW, nO, Jr, Js, dz, axX, axY, g3, tG int32
	var Jt, Ju, Jv, Jw, axZ, tH, Jx, ax0, ax1, tI, Jy, Jz, ax2, ax3, ax4, JA int32
	var JB, cK, tJ, JC, JD, ax5, ax6, g4, JE, JF, JG, JH, tK, ax7, ax8, g5 int32
	var JI, JJ, JK, JL, ax9, g6, aya, ayb, ayc, JM, ayd, nP, JN, JO, JP, JQ int32
	var aye, ayf, tL, g7, tM, JR, JS, JT, JU, JV, JW, JX, JY, JZ, nQ, J0 int32
	var J1, ayg, J2, ayh, ayi, nR, J3, J4, jn, nS, J5, J6, ayj, tN, ayk, ayl int32
	var nT, J7, J8, aym, tO, J9, ayn, ayo, nU, Ka, Kb, ayp, tP, Kc, ayq, ayr int32
	var Kd, tQ, Ke, Kf, ays, tR, Kg, ayt, ayu, nV, Kh, Ki, ayv, ayw, nW, dA int32
	var Kj, Kk, Kl, ayx, ayy, ayz, Km, tS, dB, tT, Kn, Ko, Kp, ayA, ayB, g8 int32
	var Kq, Kr, Ks, Kt, ayC, ayD, ayE, g9, Ku, Kv, Kw, Kx, Ky, ayF, ayG, ha int32
	var Kz, KA, KB, KC, ayH, ayI, ayJ, ayK, dC, KD, ayL, ayM, ayN, KE, KF, KG int32
	var KH, KI, cL, KJ, ayO, KK, tU, ayP, KL, ayQ, ayR, bG, KM, KN, ayS, ayT int32
	var KO, KP, tV, KQ, KR, KS, ayU, jo, KT, KU, KV, jp, ayV, ayW, dD, ayX int32
	var ayY, tW, tX, KW, KX, KY, KZ, nX, K0, hb, K1, ayZ, ay0, e2, K2, ay1 int32
	var K3, K4, K5, K6, K7, K8, K9, La, Lb, jq, tY, Lc, Ld, Le, ay2, ay3 int32
	var Lf, nY, Lg, Lh, nZ, Li, Lj, ay4, Lk, ay5, ay6, n0, Ll, Lm, Ln, ay7 int32
	var ay8, tZ, Lo, Lp, ay9, aza, t0, Lq, Lr, t1, Ls, Lt, Lu, t2, Lv, azb int32
	var Lw, t3, Lx, Ly, azc, azd, aze, Lz, azf, azg, azh, azi, dE, t4, LA, azj int32
	var azk, LB, azl, azm, LC, LD, LE, LF, LG, bH, LH, t5, LI, LJ, LK, LL int32
	var azn, LM, t6, azo, LN, azp, azq, cM, LO, LP, azr, azs, n1, LQ, LR, t7 int32
	var LS, LT, LU, LV, LW, jr, hc, azt, azu, dF, azv, azw, t8, js, LX, LY int32
	var t9, ua, LZ, L0, dG, n2, n3, azx, azy, azz, e3, L8, jt, azA, L9, Ma int32
	var Mb, Mc, Md, Me, Mf, Mg, Mh, Mi, dH, ub, Mj, Mk, Ml, dI, b6, b7 int32
	var azB, azC, azD, azE, uc, azF, azG, bI, ud, Mm, Mn, Mo, azH, Mp, ue, azI int32
	var Mq, azJ, azK, cN, Mr, Ms, azL, Mt, azM, azN, Mu, n4, azO, Mv, Mw, Mx int32
	var My, azP, azQ, ju, hd, azR, azS, uf, jv, Mz, MA, ug, uh, ui, MB, MC int32
	var n5, he, n6, azT, azU, e4, MD, azV, jw, ME, MF, uj, MG, MH, uk, MI int32
	var MJ, MK, ML, MM, MN, MO, MP, cO, cP, cQ, cR, MQ, MR, MS, MT, MU int32
	var jx, MV, MW, MX, MY, hf, ul, um, dJ, MZ, jy, jz, jA, jB, hg, M0 int32
	var M1, M2, M3, M4, M5, M6, M7, M8, M9, Na, Nb, Nc, Nd, dK, azW, un int32
	var Ne, azX, azY, Nf, Ng, Nh, uo, Ni, Nj, up, Nk, Nl, n7, Nm, Nn, azZ int32
	var No, az0, az1, n8, Np, Nq, n9, Nr, Ns, az2, uq, az3, az4, oa, Nt, Nu int32
	var az5, ur, Nv, az6, az7, ob, Nw, Nx, az8, us, Ny, az9, aAa, Nz, ut, NA int32
	var NB, aAb, aAc, oc, dL, NC, ND, uu, aAd, aAe, uv, dM, uw, NE, NF, NG int32
	var aAf, NH, od, NI, aAg, NJ, aAh, aAi, NK, aAj, e5, aAk, aAl, aAm, aAn, NL int32
	var aAo, oe, NM, NN, NO, NP, aAp, aAq, NQ, ux, e6, hh, aAr, NR, uy, NS int32
	var NT, NU, aAs, NV, aAt, aAu, hi, aAv, NW, uz, NX, NY, aAw, aAx, hj, aAy int32
	var NZ, uA, N0, N1, N2, uB, N3, N4, N5, aAz, N6, uC, aAA, N7, aAB, aAC int32
	var e7, N8, N9, aAD, e8, aAE, aAF, dN, aAG, Oa, aAH, Ob, aAI, aAJ, bA, Oc int32
	var Od, aAK, aAL, dO, Oe, aAM, Of, aAN, Og, aAO, aAP, cS, uD, Oh, Oi, aAQ int32
	var aAR, uE, uF, Oj, Ok, Ol, Om, jC, On, Oo, uG, aAS, hk, Op, Oq, aAT int32
	var aAU, jD, Or, Os, aAV, aAW, uH, uI, Ot, Ou, Ov, Ow, uJ, jE, Ox, Oy int32
	var aAX, Oz, OA, OB, OC, uK, aAY, OD, uL, aAZ, OE, aA0, aA1, OF, uM, OG int32
	var OH, aA2, OI, uN, aA3, OJ, aA4, aA5, bJ, OK, aA6, aA7, aA8, aA9, OL, OM int32
	var uO, ON, OO, OP, aBa, cT, aBb, OQ, uP, aBc, aBd, OR, e9, aBe, uQ, OS int32
	var aBf, aBg, of, OT, OU, OV, OW, OX, jF, fa, fb, fc, OY, OZ, O0, O1 int32
	var O2, O3, O4, O5, O6, O7, O8, O9, Pa, Pb, jG, uR, Pc, Pd, Pe, Pf int32
	var jH, jI, jJ, jK, jL, uS, Pg, Ph, Pi, Pj, Pk, Pl, Pm, Pn, og, a5 int32
	var bB, bC, jM, aBh, aBi, Po, hl, aBj, Pp, aBk, aBl, fd, Pq, Pr, Ps, aBm int32
	var uT, fe, uU, aBn, aBo, Pt, hm, Pu, Pv, Pw, Px, Py, Pz, PA, PB, PC int32
	var uV, PD, PE, uW, PF, PG, aBp, aBq, oh, dP, PH, PI, bK, aZ, bL, ad int32
	var bM, uX, aBr, PJ, uY, PK, PL, PM, PN, PO, aBs, aBt, aBu, aBv, aBw, ff int32
	var jN, aBx, aBy, dQ, aBz, aBA, hn, aBB, aBC, cU, PP, PQ, PR, uZ, PS, aBD int32
	var b8, PT, PU, aBE, PV, PW, oi, u0, PX, fg, PY, PZ, aBF, aBG, aBH, aBI int32
	var P0, b9, aBJ, P1, P2, P3, P4, aBK, aBL, P5, jO, P6, aBM, jP, jQ, jR int32
	var aBN, aBO, ca, P7, P8, P9, fh, aBP, aBQ, aBR, aBS, Qa, aBT, ho, fi, Qb int32
	var Qc, Qd, aBU, aBV, Qe, oj, Qf, Qg, aBW, u1, Qh, aBX, aBY, ok, Qi, Qj int32
	var ol, aBZ, Qk, aB0, aB1, Ql, ae, Qm, Qn, aB2, aB3, hp, Qo, Qp, Qq, aB4 int32
	var aB5, hq, om, Qr, Qs, Qt, Qu, Qv, aB6, aB7, hr, Qw, Qx, Qy, Qz, aB8 int32
	var aB9, hs, on, QA, QB, QC, QD, QE, oo, aCa, aCb, QF, aCc, aCd, u2, dR int32
	var aCe, u3, QG, aCf, aCg, QH, op, QI, QJ, QK, QL, QM, aCh, QN, u4, aCi int32
	var QO, aCj, aCk, cV, aCl, QP, aCm, QQ, aCn, aCo, fj, QR, QS, aCp, aCq, oq int32
	var QT, QU, QV, QW, QX, u5, aCr, aCs, ht, jS, QY, QZ, Q0, Q1, aCt, u6 int32
	var Q2, aCu, aCv, jT, Q3, Q4, aCw, aCx, or, dS, Q5, Q6, aCy, u7, Q7, aCz int32
	var aCA, os, Q8, Q9, aCB, aCC, aCD, hu, Ra, Rb, Rc, Rd, u8, aCE, aCF, hv int32
	var cb, Re, Rf, Rg, aCG, aCH, aCI, aCJ, Rh, Ri, Rj, Rk, Rl, aCK, aCL, hw int32
	var Rm, Rn, Ro, aCM, aCN, hx, hy, Rp, Rq, jU, Rr, Rs, Rt, Ru, Rv, aCO int32
	var u9, Rw, dT, aCP, va, Rx, aCQ, aCR, Ry, ot, Rz, RA, RB, RC, RD, ou int32
	var RE, RF, aCS, RG, aCT, ov, RH, RI, ow, RJ, RK, aCU, ox, aCV, oy, RL int32
	var RM, aCW, vb, RN, aCX, aCY, oz, RO, RP, aCZ, vc, RQ, aC0, aC1, RR, vd int32
	var RS, RT, aC2, ve, RU, aC3, aC4, oA, RV, RW, aC5, aC6, vf, dU, RX, RY int32
	var aC7, aC8, aC9, RZ, R0, dV, vg, R1, R2, aDa, vh, R3, aDb, aDc, fk, R4 int32
	var R5, aDd, aDe, hz, hA, R6, R7, oB, R8, R9, Sa, Sb, Sc, vi, aDf, aDg int32
	var hB, cc, Sd, Se, aDh, aDi, aDj, aDk, Sf, Sg, Sh, Si, Sj, Sk, aDl, aDm int32
	var hC, Sl, Sm, Sn, So, aDn, vj, dW, Sp, aDo, vk, Sq, aDp, aDq, Sr, oC int32
	var Ss, St, Su, Sv, oD, Sw, Sx, aDr, Sy, aDs, oE, Sz, SA, oF, SB, SC int32
	var aDt, vl, aDu, oG, SD, SE, aDv, aDw, oH, SF, SG, aDx, vm, SH, aDy, aDz int32
	var fl, SI, SJ, aDA, aDB, hD, hE, SK, SL, SM, oI, SN, SO, SP, SQ, cW int32
	var cX, cY, cZ, ao, ap, al, aDC, aDD, SR, SS, vn, aDE, aDF, ST, aDG, vo int32
	var SU, aDH, aDI, jV, SV, SW, aDJ, aDK, aDL, SX, SY, hF, vp, SZ, S0, oJ int32
	var S1, S2, fm, S3, S4, S5, S6, S7, S8, S9, jW, Ta, Tb, Tc, Td, Te int32
	var Tf, Tg, Th, Ti, oK, vq, Tj, fn, fo, fp, fq, fr, fs, ft, jX, hG int32
	var hH, hI, hJ, hK, Tk, vr, vs, vt, vu, vv, vw, vx, oL, Tl, Tm, Tn int32
	var To, Tp, Tq, Tr, Ts, Tt, Tu, Tv, Tw, hL, hM, hN, hO, Tx, hP, hQ int32
	var hR, hS, hT, hU, fu, fv, fw, fx, fy, fz, fA, jY, Ty, Tz, TA, TB int32
	var TC, TD, TE, TF, TG, TH, TI, TJ, TK, TL, TM, TN, aDM, oM, fB, TO int32
	var TP, jZ, vy, TQ, aDN, TR, vz, TS, TT, TU, TV, TW, TX, TY, TZ, T1 int32
	var T2, T3, T4, T5, T6, vA, vB, vC, vD, vE, vF, T7, T8, T9, Ua, Ub int32
	var Uc, Ud, Ue, Uf, Ug, dX, dY, fC, vG, vH, vI, vJ, vK, vL, vM, vN int32
	var vO, Uh, Ui, hV, Uj, Uk, Ul, Um, Un, Uo, Up, Uq, Ur, Us, fD, Ut int32
	var Uu, Uv, Uw, Ux, Uy, Uz, UA, UB, UC, UD, UE, hW, UF, UG, UH, aDO int32
	var aDP, hX, UI, vP, UJ, UK, aDQ, vQ, UL, aDR, aDS, vR, UM, UN, oN, UO int32
	var aDT, UP, UQ, aDU, vS, aDV, oO, aDW, UR, US, oP, UT, aDX, UU, UV, aDY int32
	var oQ, aDZ, oR, aD0, UW, UX, aD1, aD2, UY, UZ, U0, aD3, aD4, vT, U1, cd int32
	var vU, U2, U3, aD5, aD6, aD7, aD8, U4, U5, U6, U7, U8, U9, Va, Vb, Vc int32
	var Vd, Ve, Vf, Vg, Vh, Vi, vV, fE, j0, Vj, aD9, vW, j1, vX, aEa, aEb int32
	var aEc, oS, vY, Vk, Vl, fF, Vm, Vn, aEd, vZ, Vo, aEe, aEf, j2, Vp, Vq int32
	var aEg, Vr, v0, aEh, Vs, aEi, aEj, fG, oT, aEk, aEl, aEm, aEn, v1, Vt, Vu int32
	var aEo, v2, Vv, aEp, aEq, oU, Vw, Vx, Vy, aEr, aEs, v3, dZ, Vz, VA, aEt int32
	var aEu, aEv, VB, VC, d0, v4, VD, VE, VF, VG, VH, VI, VJ, j3, v5, v6 int32
	var d1, VK, VL, d2, v7, fH, v8, v9, wa, wb, d3, wc, wd, we, fI, oV int32
	var VM, aEw, aEx, aEy, VN, ce, wf, VO, VP, VQ, aEz, VR, wg, aEA, VS, aEB int32
	var aEC, c0, VT, hY, VU, aED, VV, aEE, aEF, VW, oW, aEG, VX, VY, VZ, V0 int32
	var aEH, aEI, j4, j5, aEJ, aEK, wh, j6, V1, V2, wi, wj, wk, V3, V4, oX int32
	var hZ, oY, aEL, aEM, fJ, V5, V6, aEN, j7, V7, V8, wl, V9, Wa, Wb, Wc int32
	var oZ, Wd, We, wm, Wf, Wg, Wh, Wi, Wj, Wk, Wl, j8, wn, Wm, Wn, Wo int32
	var Wp, Wq, Wr, aEO, aEP, aEQ, Ws, Wt, wo, Wu, Wv, aER, aES, o0, Ww, Wx int32
	var aET, aEU, o1, Wy, Wz, WA, j9, WB, WC, WD, WE, WF, WG, WH, o2, WI int32
	var WJ, WK, WL, WM, WN, h0, h1, o3, fK, aEV, aEW, WO, wp, WP, WQ, WR int32
	var WS, WT, WU, WV, WW, ka, WX, aEX, WY, wq, aEY, WZ, aEZ, aE0, bN, W0 int32
	var h2, W1, aE1, aE2, W2, W3, wr, W4, W5, W6, aE3, kb, W7, W8, W9, Xa int32
	var aE4, aE5, d4, aE6, aE7, ws, wt, Xb, Xc, Xd, Xe, Xf, o4, h3, Xg, aE8 int32
	var fL, Xh, aE9, Xi, Xj, Xk, Xl, Xm, Xn, Xo, Xp, Xq, wu, wv, Xr, Xs int32
	var o5, Xt, Xu, Xv, Xw, Xx, Xy, h4, h5, Xz, XA, XB, XC, XD, XE, XF int32
	var XG, XH, XI, XJ, kc, XK, XL, XM, XN, XO, XP, XQ, XR, XS, kd, XT int32
	var XU, XV, h6, XW, XX, XY, XZ, h7, X0, aFa, aFb, X1, aFc, X2, aFd, X3 int32
	var h8, ww, X4, X5, X6, aFe, o6, aFf, aFg, aFh, X7, d5, aFi, aFj, aFk, ke int32
	var X8, aFl, aFm, X9, aFn, aFo, Ya, Yb, Yc, Yd, Ye, kf, Yf, Yg, wx, Yh int32
	var Yi, Yj, aFp, Yk, wy, aFq, Yl, aFr, aFs, c1, Ym, Yn, aFt, Yo, aFu, aFv int32
	var Yp, o7, aFw, Yq, Yr, Ys, Yt, aFx, aFy, kg, o8, aFz, aFA, wz, kh, Yu int32
	var Yv, wA, wB, wC, Yw, Yx, h9, o9, pa, aFB, fM, Yy, aFC, ki, Yz, YA int32
	var wD, YB, YC, YD, YE, pb, pc, YF, YG, aFD, ia, YH, wE, YI, YJ, fN int32
	var YK, YL, wF, aFE, aFF, YM, wG, YN, aFG, YO, wH, YP, YQ, pd, aFH, aFI int32
	var YR, aFJ, aFK, aFL, aFM, wI, aFN, aFO, kj, wJ, YS, YT, YU, aFP, YV, wK int32
	var aFQ, YW, aFR, aFS, c2, YX, YY, aFT, YZ, aFU, aFV, Y0, pe, aFW, Y1, Y2 int32
	var Y3, Y4, aFX, aFY, kk, pf, aFZ, aF0, wL, kl, Y5, Y6, wM, wN, wO, Y7 int32
	var Y8, ib, pg, ph, aF1, aF2, fO, Y9, aF3, km, Za, Zb, wP, Zc, Zd, Ze int32
	var Zf, pi, pj, Zg, Zh, Zi, wQ, Zj, Zk, d6, aF4, wR, Zl, aF5, aF6, Zm int32
	var wS, Zn, aF7, Zo, Zp, pk, Zq, Zr, wT, Zs, Zt, Zu, aF8, aF9, wU, Zv int32
	var Zw, pl, Zx, kn, Zy, Zz, ZA, ZB, ZC, ZD, wV, ZE, ZF, pm, ZG, ZH int32
	var ZI, ZJ, ZK, ZL, wW, ZM, pn, ZN, ZO, ZP, ZQ, ZR, ZS, wX, wY, wZ int32
	var fP, po, ZT, ko, ZU, ZV, ZW, ZX, ZY, ZZ, Z0, Z1, pp, Z2, Z3, Z4 int32
	var Z5, Z6, Z7, Z8, w0, Z9, aaa, aab, aac, w1, fQ, w2, w3, w4, w5, w6 int32
	var w7, aad, aae, aaf, aag, aah, aai, aaj, aak, aal, aam, aan, w8, w9, xa, xb int32
	var xc, xd, xe, xf, xg, xh, pq, aao, aap, aaq, aar, aas, pr, aat, aau, aav int32
	var aaw, aax, aay, aaz, aaA, aaB, aaC, aaD, aaE, aaF, d7, ic, id, ps, aaG, aaH int32
	var aaI, pt, aaJ, aaK, aGa, pu, aGb, pv, aaL, aaM, aGc, xi, aaN, aGd, aGe, pw int32
	var aaO, aaP, aGf, xj, aaQ, aGg, aGh, px, aaR, aaS, aGi, aGj, xk, d8, aaT, aaU int32
	var aGk, aGl, aGm, aaV, d9, xl, aaW, aaX, aGn, xm, aaY, aGo, aGp, fR, aaZ, aa0 int32
	var aGq, aGr, ie, py, aa1, xn, aa2, aa3, aa4, aGs, aGt, aa5, cf, aa6, aa7, aGu int32
	var aa8, xo, aGv, aa9, aGw, aGx, fS, aba, xp, abb, abc, aGy, aGz, kp, kq, aGA int32
	var aGB, xq, kr, abd, abe, xr, xs, xt, abf, abg, pz, ig, pA, aGC, abh, aGD int32
	var fT, abi, aGE, ks, abj, abk, xu, abl, abm, abn, abo, xv, kt, abp, abq, aGF int32
	var xw, abr, aGG, aGH, abs, xx, abt, abu, bO, aGI, abv, xy, aGJ, abw, aGK, aGL int32
	var fU, abx, aGM, aGN, aGO, aGP, xz, aby, abz, abA, aGQ, aGR, ih, abB, xA, abC int32
	var abD, pB, abE, aGS, abF, abG, aGT, xB, aGU, pC, aGV, abH, abI, abJ, aGW, aGX int32
	var xC, abK, abL, aGY, aGZ, aG0, abM, abN, ea, xD, abO, abP, xE, xF, xG, pD int32
	var pE, pF, pG, pH, pI, ku, xH, xI, pJ, pK, pL, xJ, abQ, abR, abS, abT int32
	var abU, abV, kv, abW, abX, abY, abZ, ab0, pM, ab1, ab2, ab3, ab4, ab5, ab6, ab7 int32
	var ab8, ab9, aca, acb, acc, acd, xK, ii, ace, aG1, aG2, aG3, bP, acf, acg, ach int32
	var aci, acj, ack, aG4, aG5, acl, acm, aG6, a6, acn, aG7, aco, acp, pN, acq, aG8 int32
	var acr, aG9, aHa, cg, aHb, aHc, aHd, aHe, acs, xL, xM, aHf, act, aHg, ij, acu int32
	var acv, xN, acw, acx, aHh, aHi, acy, pO, acz, acA, aHj, xO, acB, aHk, aHl, kw int32
	var acC, acD, aHm, aHn, aHo, acE, acF, xP, acG, acH, xQ, aHp, acI, aHq, aHr, ik int32
	var acJ, acK, xR, acL, acM, aHs, acN, aHt, aHu, pP, acO, acP, acQ, aHv, aHw, il int32
	var acR, acS, xS, acT, acU, aHx, acV, aHy, aHz, pQ, acW, acX, xT, aHA, aHB, acY int32
	var aHC, acZ, aHD, aHE, pR, ac0, ac1, aHF, xU, ac2, aHG, aHH, kx, ac3, ac4, aHI int32
	var aHJ, aHK, ac5, ac6, xV, ac7, ac8, aHL, ac9, aHM, aHN, im, ada, adb, adc, xW int32
	var add, ade, adf, aHO, aHP, in, adg, adh, xX, adi, adj, pS, adk, aHQ, adl, adm int32
	var aHR, pT, aHS, pU, aHT, adn, ado, aHU, xY, adp, aHV, aHW, xZ, adq, adr, aHX int32
	var x0, ads, aHY, aHZ, adt, x1, adu, adv, aH0, x2, adw, aH1, aH2, x3, adx, ady int32
	var aH3, aH4, adz, eb, adA, adB, aH5, x4, adC, aH6, aH7, ky, adD, adE, aH8, aH9 int32
	var aIa, adF, adG, x5, adH, adI, aIb, adJ, aIc, aId, io, adK, adL, adM, x6, adN int32
	var adO, adP, aIe, aIf, ip, x7, adQ, adR, x8, adS, adT, pV, adU, aIg, adV, adW int32
	var aIh, pW, aIi, pX, aIj, adX, adY, aIk, aIl, pY, adZ, ad0, aIm, x9, ad1, aIn int32
	var aIo, kz, ad2, ad3, aIp, aIq, aIr, ad4, ad5, ya, ad6, ad7, ad8, aIs, aIt, ec int32
	var aIu, ad9, aIv, aea, aIw, aIx, c3, aeb, aec, aed, aIy, aIz, yb, kA, aee, aef int32
	var yc, yd, aeg, aeh, pZ, p0, fV, aIA, aIB, aei, bv, aIC, aej, aek, aID, ael int32
	var ye, aIE, aIF, aem, yf, aen, aeo, yg, aIG, aIH, aep, aII, aIJ, p1, aeq, aer int32
	var c4, aIK, aIL, iq, p2, aes, yh, aet, aeu, aIM, aev, aIN, aIO, p3, ed, aew int32
	var aex, aIP, yi, aey, aIQ, aIR, kB, aez, aeA, aIS, aIT, aIU, aeB, aeC, p4, yj int32
	var aeD, aeE, yk, yl, ym, yn, kC, aeF, aeG, aeH, aeI, aeJ, kD, yo, yp, yq int32
	var aI, aeK, aeL, aeM, ir, is, it, iu, aeN, aeO, aeP, aeQ, yr, ys, yt, yu int32
	var aA, aB, aC, aD, aE, aeR, aeS, aeT, aeU, fW, aIV, aIW, aeV, iv, aIX, aeW int32
	var yv, aeX, aeY, aIY, ch, aIZ, aI0, iw, yw, aeZ, yx, ae0, ae1, aI1, aI2, ix int32
	var yy, ae2, yz, ae3, ae4, ae5, ae6, ae7, aI3, ae8, yA, aI4, ae9, aI5, aI6, iy int32
	var p5, afa, afb, afc, aI7, aI8, aI9, ee, aJa, afd, aJb, afe, aJc, aJd, yB, p6 int32
	var aff, afg, aJe, aJf, ef, aJg, afh, aJh, afi, aJi, aJj, c5, afj, afk, aJk, aJl int32
	var yC, yD, afl, afm, afn, afo, afp, kE, afq, yE, aJm, iz, afr, afs, aJn, aJo int32
	var kF, kG, aft, afu, yF, aJp, aJq, yG, kH, afv, afw, yH, yI, yJ, afx, afy int32
	var kI, p7, p8, aJr, fX, afz, afA, yK, afB, afC, aJs, afD, yL, aJt, afE, aJu int32
	var aJv, afF, yM, afG, afH, aJw, afI, yN, aJx, afJ, aJy, aJz, c6, afK, aJA, afL int32
	var aJB, aJC, aJD, aJE, afM, ci, aJF, afN, afO, aJG, afP, aJH, afQ, p9, aJI, aJJ int32
	var afR, aJK, fY, aJL, yO, afS, aJM, aJN, kJ, afT, afU, yP, afV, kK, yQ, yR int32
	var yS, yT, yU, kL, kM, kN, kO, kP, yV, yW, yX, yY, yZ, y0, y1, y2 int32
	var y3, y4, y5, y6, y7, y8, qa, c7, fZ, f0, qb, aJO, aJP, afW, afX, aJQ int32
	var afY, y9, afZ, af0, za, af1, aJR, af2, af3, af4, c8, af5, af6, af7, af8, af9 int32
	var aJS, aJT, aJU, aJV, aJW, aga, aJX, aJY, agb, kQ, aJZ, aJ0, iA, aJ1, aJ2, c9 int32
	var zb, agc, agd, zc, age, aJ3, cj, agf, zd, agg, aJ4, agh, agi, ze, qc, agj int32
	var f1, agk, agl, aJ5, aJ6, aJ7, aJ8, ck, zf, agm, agn, ago, agp, aJ9, aKa, agq int32
	var agr, kR, ags, aKb, kS, zg, agt, aKc, aKd, cl, zh, agu, agv, zi, agw, aKe int32
	var aKf, aKg, aKh, agx, zj, agy, agz, agA, aKi, qd, agB, agC, kT, zk, agD, aKj int32
	var agE, zl, agF, agG, agH, agI, agJ, agK, zm, zn, zo, zp, zq, zr, zs, zt int32
	var zu, agL, agM, agN, agO, agP, agQ, agR, agS, agT, agU, agV, agW, agX, agY, agZ int32
	var ag0, ag1, ag2, ag3, ag4, ag5, zv, ag6, ag7, ag8, ag9, aha, ahb, ahc, ahd, ahe int32
	var ahf, kU, ahg, ahh, ahi, ahj, ahk, ahl, ahm, ahn, aho, ahp, ahq, ahr, ahs, aht int32
	var ahu, ahv, ahw, ahx, ahy, ahz, ahA, ahB, qe, ahC, ahD, f2, ahE, ahF, ahG, ahH int32
	var ahI, ahJ, ahK, ahL, ahM, ahN, zw, eg, ahO, ahP, ahQ, ahR, ahS, aKk, aKl, aKm int32
	var aKn, aKo, zx, aKp, aKq, kV, aKr, aKs, aKt, aKu, aKv, ahT, ahU, ahV, ahW, f3 int32
	var aKw, aKx, aKy, aKz, ahX, ahY, aKA, ahZ, qf, ah0, ah1, eh, ah2, aKB, aKC, ah3 int32
	var zy, aKD, ah4, ah5, aKE, aKF, aKG, aKH, aKI, aKJ, aKK, aKL, ei, ah6, aKM, aKN int32
	var ah7, zz, aKO, ah8, ah9, aKP, aKQ, aKR, aKS, aKT, aKU, aKV, aKW, aia, aib, aKX int32
	var aic, aid, aKY, aF, aie, aKZ, aif, aig, aih, aK0, aK1, aK2, qg, zA, aii, aij int32
	var aik, ail, aim, aK3, aK4, zB, ain, aK5, kW, aio, aip, zC, zD, zE, aK6, aK7 int32
	var aiq, air, aK8, aK9, ej, cm, ais, ait, aiu, aLa, zF, aLb, kX, aiv, aiw, aLc int32
	var aLd, aLe, zG, zH, aLf, aix, aLg, aLh, iB, aiy, aiz, kY, aiA, aiB, aiC, aLi int32
	var aLj, iC, aiD, aiE, aiF, kZ, aiG, aiH, aLk, aiI, aLl, aLm, aLn, ek, aiJ, aLo int32
	var aLp, aLq, aiK, aiL, k0, aiM, aiN, da, aiO, aLr, aiP, zI, aLs, aiQ, aLt, aLu int32
	var bQ, aiR, aiS, aLv, aLw, aiT, aiU, zJ, aiV, aiW, aiX, aLx, k1, aiY, aiZ, ai0 int32
	var k2, aLy, aLz, el, aLA, aLB, zK, zL, ai1, ai2, ai3, ai4, qh, ai5, iD, ai6 int32
	var aLC, aLD, f4, ai7, aLE, ai8, ai9, aja, ajb, ajc, ajd, aje, ajf, qi, k3, zM int32
	var ajg, ajh, f5, em, f6, aLF, zN, aji, aLG, aLH, qj, ajj, ajk, qk, ajl, ajm int32
	var aLI, zO, aLJ, aLK, ql, zP, zQ, zR, zS, ajn, ajo, ajp, ajq, ajr, ajs, qm int32
	var zT, zU, zV, zW, zX, zY, zZ, z0, z1, z2, z3, z4, z5, ajt, aju, aLL int32
	var z6, ajv, aLM, aLN, z7, ajw, ajx, aLO, z8, ajy, aLP, aLQ, ajz, z9, ajA, ajB int32
	var aLR, aLS, Aa, en, ajC, ajD, Ab, aLT, aLU, Ac, aLV, iE, Ad, ajE, ajF, Ae int32
	var ajG, k4, ajH, ajI, iF, eo, aLW, aLX, iG, aLY, ajJ, k5, ajK, ajL, aLZ, aL0 int32
	var qn, aL1, aL2, aL3, ajM, aL4, aL5, ajN, qo, ajO, ajP, ajQ, iH, af, ag, ah int32
	var ai, bR, Af, ajR, ajS, ajT, aL6, qp, aL7, aL8, aL9, ajU, ajV, ajW, ajX, ajY int32
	var ajZ, qq, aMa, aMb, iI, a7, a8, k6, aMc, aMd, aMe, ep, qr, aj0, aj1, Ag int32
	var Ah, aMf, aMg, aMh, aj2, aj3, aMi, aMj, aMk, Ai, Aj, Ak, Al, aj4, db, qs int32
	var aj5, aj6, Am, aj7, aj8, aj9, aka, aMl, akb, An, aMm, akc, aMn, aMo, dc, akd int32
	var ake, aMp, aMq, qt, akf, akg, Ao, akh, aki, k7, k8, akj, akk, akl, Ap, qu int32
	var aMr, aMs, eq, aMt, aMu, Aq, k9, akm, akn, Ar, As, ako, akp, er, qv, qw int32
	var aMv, aMw, aMx, f7, akq, la, aMy, akr, aks, akt, aku, akv, At, qx, akw, akx int32
	var lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, Au, aky, qy, akz, Av int32
	var akA, akB, akC, aMz, aMA, Aw, akD, akE, qz, aMB, aMC, akF, f8, f9, akG, akH int32
	var akI, akJ, aMD, Ax, akK, aME, aMF, qA, akL, akM, aMG, aMH, qB, es, akN, akO int32
	var akP, aMI, aMJ, aMK, akQ, Ay, et, Az, akR, akS, aML, aMM, AA, akT, akU, AB int32
	var akV, akW, aMN, aMO, aMP, aMQ, lm, akX, akY, aMR, aMS, aMT, akZ, cn, AC, ak0 int32
	var ak1, ak2, aMU, ak3, AD, aMV, ak4, aMW, aMX, dd, ak5, AE, AF, ak6, aMY, ak7 int32
	var aMZ, aM0, ak8, qC, aM1, ak9, ala, alb, alc, aM2, aM3, ln, lo, aM4, aM5, AG int32
	var lp, ald, ale, AH, AI, AJ, alf, alg, qD, iJ, qE, aM6, aM7, ga, alh, aM8 int32
	var lq, ali, alj, AK, alk, all, alm, qF, aln, alo, qG, qH, qI, qJ, alp, lr int32
	var ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH int32
	var lI, alq, alr, als, alt, alu, alv, alw, alx, aly, alz, alA, alB, alC, alD, alE int32
	var alF, alG, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, alH int32
	var AL, lW, alI, aM9, aNa, iK, AM, alJ, alK, alL, aNb, aNc, aNd, aNe, aNf, aNg int32
	var aNh, aNi, alM, alN, aNj, iL, qK, alO, alP, alQ, alR, alS, alT, alU, qL, lX int32
	var alV, alW, a9, ba, bb, bc, bd, co, alX, alY, alZ, aNk, AN, eu, AO, al0 int32
	var al1, al2, al3, al4, al5, bw, bx, al6, al7, iM, qM, al8, AP, al9, ama, amb int32
	var aNl, AQ, aNm, lY, amc, amd, aNn, aNo, aNp, ame, AR, amf, amg, amh, AS, ami int32
	var amj, amk, aNq, AT, aNr, lZ, aml, amm, aNs, aNt, aNu, amn, de, aNv, amo, aNw int32
	var amp, aNx, aNy, df, amq, AU, amr, ams, aNz, aNA, AV, AW, amt, amu, amv, amw int32
	var iN, l3, amx, amy, aNB, amz, aNC, amA, amB, amC, amD, amE, bS, amF, amG, amH int32
	var amI, amJ, amK, aND, aNE, amL, amM, amN, aNF, AX, AY, amO, amP, qN, aNG, aNH int32
	var amQ, AZ, qO, amR, amS, amT, amU, aNI, aNJ, aNK, aNL, l4, amV, amW, iO, l5 int32
	var aNM, A0, amX, aNN, aNO, qP, amY, amZ, am0, aNP, A1, aNQ, l6, am1, am2, aNR int32
	var aNS, aNT, am3, A2, a2, a3, gb, am4, aNU, aNV, aNW, qQ, am5, am6, am7, am8 int32
	var am9, gc, ana, aNX, aNY, aNZ, qR, A3, anb, anc, and, ane, aN0, iP, aN1, aN2 int32
	var aN3, qS, anf, ang, anh, ani, aN4, anj, A4, aN5, ank, aN6, aN7, anl, anm, aN8 int32
	var ann, A5, aN9, ano, aOa, aOb, anp, anq, aOc, anr, A6, aOd, ans, aOe, aOf, ant int32
	var anu, aOg, anv, A7, aOh, anw, aOi, aOj, anx, anz, aOk, anA, anB, A8, aOl, anC int32
	var aOm, aOn, anD, anE, A9, anF, aOo, anG, anH, ev, ew, ex, anI, anJ, l7, anK int32
	var Ba, anL, anM, anN, aOp, anO, aOq, Bb, aOr, l8, anP, Bc, anQ, aOs, aOt, aOu int32
	var anR, Bd, aOv, Be, aOw, l9, anS, anT, aOx, aOy, aOz, anU, Bf, qT, anV, anW int32
	var ma, mb, Bg, anX, anY, anZ, an0, an1, an2, an3, an4, qU, an5, an6, an7, an8 int32
	var an9, aoa, aob, aoc, aod, aoe, aof, aog, aoh, aoi, aoj, aok, aol, qV, aom, aon int32
	var aoo, iQ, ey, aop, aOA, aOB, aoq, Bh, aOC, aor, aos, aOD, aOE, aOF, aOG, aOH int32
	var aOI, aOJ, aOK, aot, aou, aOL, ez, eA, Bi, aov, aow, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, eB, aox, aOM, aON, iR, Bj int32
	var aoy, aoz, aoA, aOO, aOP, aOQ, aOR, aOS, aOT, aOU, aOV, aoB, aoC, aOW, iS, eC int32
	var mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr int32
	var ms, mt, mu, mv, mw, mx, my, mz, mA, Bk, Bl, aoD, aoE, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, aOX, aOY, aoF int32
	var dg, Bm, Bn, Bo, aoG, aoH, aoI, aoJ, aoK, aoL, qW, gd, ge, gf, gg, gh int32
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, ar, as, at, au, aoM, eD, eE int32
	var eF, eG, eH, eI, aoN, aoO, aoP, aoQ, aoR, aoS, aoT, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, aoU, aoV, aoW, aoX, aoY, aoZ, ao0, ao1, ao2, cp, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, ao3, mB, mC, ao4, ao5, ao6, ao7 int32
	var ao8, ao9, apa, apb, apc, apd, Bp, Bq, Br, Bs, Bt, Bu, qX, qY, qZ, q0 int32
	var q1, q2, q3, q4, q5, q6, dh, di, cC, cD, cE, cF, cG, bT, bU, bV int32
	var bW, bX, bY, q7, q8, q9, ra, rb, rc, rd, Bv, Bw, Bx, By, Bz, BA int32
	var BB, BC, ape, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE int32
	var gF, gG, apf, mD, iT, apg, aph, api, apj, apk, apl, apm, apn, apo, bu, re int32
	var aw, BD, BE, BF, app, apq, apr, aps, am, BG, BH, BI, aj, E, F, G int32
	var C, H, I, J, K, L, v, w, x, y, z, A, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, rf, apt, apu, apv, apw int32
	var apx, apy, apz, apA, apB, apC, apD, apE, apF, apG, apH, mE, mF, mG, apI, rg int32
	var mH, mI, mJ, apJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV int32
	var mW, mX, mY, apK, apL, apM, apN, apO, apP, apQ, apR, apS, apT, apU, apV, apW int32
	var apX, apY, apZ, ap0, ap1, ap2, ap3, ap4, ap5, ap6, ap7, ap8, ap9, aqa, aqb, aqc int32
	var aqd, aqe, aqf, aqg, aqh, aqi, aqj, aqk, aql, aqm, aqn, aqo, aqp, aqq, aqr int32
	var rh, aOZ, aO0, aO1, aO2, aO3, aO4, aqs, aqt, aO5, aO6, aqu, aqv, aO7, aO8, aqw int64
	var aqx, aO9, aPa, aPb, aqy, aqz, aPc, aPd, aqA, aqB int64
	var aPe, aPf, aPg, aPh, aPi, aPj, aPk float64
	_, _, _, _ = aqE, aBw, aJW, aKo
	ri = 0
	aqC = m.G0
	b = aqC - 96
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
	aqD = *(*int32)(unsafe.Add(a, uint32(mZ)+16))
	if aqD != 36 {
		goto cj
	}
	BL = m.G1
	BM = BK + -1
	*(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[1]))) = BM
	dj = *(*int32)(unsafe.Add(a, uint32(BL+860340+BM<<2)+3388))
	*(*int32)(unsafe.Add(a, uint32(dj)+32)) = 0
	rh = 0
	*(*int64)(unsafe.Add(a, uint32(dj)+24)) = rh
	*(*int64)(unsafe.Add(a, uint32(dj)+16)) = rh
	*(*int64)(unsafe.Add(a, uint32(dj)+8)) = rh
	*(*int64)(unsafe.Add(a, uint32(dj))) = rh
	aqE = m.Env.PyObject_Init(m, dj, mZ)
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
	aqG = m.G1
	BW = *(*int32)(unsafe.Add(a, uint32(aqG)+uint32(_consts[2])))
	rj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aqH = *(*int32)(unsafe.Add(a, uint32(rj)+4))
	BX = *(*int32)(unsafe.Add(a, uint32(aqH)+72))
	if BX == 0 {
		goto la
	}
	aqI = m.T0[BX].(func(*base.Module, int32, int32) int32)(m, rj, BW)
	a = m.M
	eR = aqI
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
	app = BD
	apq = BE
	apr = BF
	aps = 0
ld:
	am = 0
	E = am
	F = app
	G = am
	C = b
	H = apq
	I = am
	J = am
	K = apr
	L = aps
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
	apt = *(*int32)(unsafe.Add(a, uint32(rf)))
	if 1073741823 < apt {
		goto aC
	}
	apu = apt + -1
	*(*int32)(unsafe.Add(a, uint32(rf))) = apu
	if apu != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, rf)
	a = m.M
aC:
	if A == 0 {
		goto aD
	}
	apv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < apv {
		goto aD
	}
	apw = apv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = apw
	if apw != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aD:
	if z == 0 {
		goto aE
	}
	apx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < apx {
		goto aE
	}
	apy = apx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = apy
	if apy != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aE:
	if y == 0 {
		goto aF
	}
	apz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < apz {
		goto aF
	}
	apA = apz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = apA
	if apA != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aF:
	if x == 0 {
		goto aG
	}
	apB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < apB {
		goto aG
	}
	apC = apB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = apC
	if apC != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aG:
	if w == 0 {
		goto aH
	}
	apD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < apD {
		goto aH
	}
	apE = apD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = apE
	if apE != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aH:
	if v == 0 {
		goto aI
	}
	apF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < apF {
		goto aI
	}
	apG = apF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = apG
	if apG != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aI:
	apH = m.G1
	Fn2794(m, apH+47825, K, apH+779)
	a = m.M
	mE = E
	mF = F
	mG = G
	apI = C
	rg = H
	mH = I
	mI = J
	mJ = L
	apJ = 0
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
	apK = *(*int32)(unsafe.Add(a, uint32(mE)))
	if 1073741823 < apK {
		goto aJ
	}
	apL = apK + -1
	*(*int32)(unsafe.Add(a, uint32(mE))) = apL
	if apL != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, mE)
	a = m.M
aJ:
	if mG == 0 {
		goto aK
	}
	apM = *(*int32)(unsafe.Add(a, uint32(mG)))
	if 1073741823 < apM {
		goto aK
	}
	apN = apM + -1
	*(*int32)(unsafe.Add(a, uint32(mG))) = apN
	if apN != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, mG)
	a = m.M
aK:
	if mY == 0 {
		goto aL
	}
	apO = *(*int32)(unsafe.Add(a, uint32(mY)))
	if 1073741823 < apO {
		goto aL
	}
	apP = apO + -1
	*(*int32)(unsafe.Add(a, uint32(mY))) = apP
	if apP != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, mY)
	a = m.M
aL:
	if mI == 0 {
		goto aM
	}
	apQ = *(*int32)(unsafe.Add(a, uint32(mI)))
	if 1073741823 < apQ {
		goto aM
	}
	apR = apQ + -1
	*(*int32)(unsafe.Add(a, uint32(mI))) = apR
	if apR != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, mI)
	a = m.M
aM:
	if mX == 0 {
		goto aN
	}
	apS = *(*int32)(unsafe.Add(a, uint32(mX)))
	if 1073741823 < apS {
		goto aN
	}
	apT = apS + -1
	*(*int32)(unsafe.Add(a, uint32(mX))) = apT
	if apT != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, mX)
	a = m.M
aN:
	if mW == 0 {
		goto aO
	}
	apU = *(*int32)(unsafe.Add(a, uint32(mW)))
	if 1073741823 < apU {
		goto aO
	}
	apV = apU + -1
	*(*int32)(unsafe.Add(a, uint32(mW))) = apV
	if apV != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, mW)
	a = m.M
aO:
	if mH == 0 {
		goto aP
	}
	apW = *(*int32)(unsafe.Add(a, uint32(mH)))
	if 1073741823 < apW {
		goto aP
	}
	apX = apW + -1
	*(*int32)(unsafe.Add(a, uint32(mH))) = apX
	if apX != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, mH)
	a = m.M
aP:
	if mV == 0 {
		goto aQ
	}
	apY = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 1073741823 < apY {
		goto aQ
	}
	apZ = apY + -1
	*(*int32)(unsafe.Add(a, uint32(mV))) = apZ
	if apZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, mV)
	a = m.M
aQ:
	if mU == 0 {
		goto aR
	}
	ap0 = *(*int32)(unsafe.Add(a, uint32(mU)))
	if 1073741823 < ap0 {
		goto aR
	}
	ap1 = ap0 + -1
	*(*int32)(unsafe.Add(a, uint32(mU))) = ap1
	if ap1 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, mU)
	a = m.M
aR:
	if mT == 0 {
		goto aS
	}
	ap2 = *(*int32)(unsafe.Add(a, uint32(mT)))
	if 1073741823 < ap2 {
		goto aS
	}
	ap3 = ap2 + -1
	*(*int32)(unsafe.Add(a, uint32(mT))) = ap3
	if ap3 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, mT)
	a = m.M
aS:
	if mS == 0 {
		goto aT
	}
	ap4 = *(*int32)(unsafe.Add(a, uint32(mS)))
	if 1073741823 < ap4 {
		goto aT
	}
	ap5 = ap4 + -1
	*(*int32)(unsafe.Add(a, uint32(mS))) = ap5
	if ap5 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, mS)
	a = m.M
aT:
	if mF == 0 {
		goto aU
	}
	ap6 = *(*int32)(unsafe.Add(a, uint32(mF)))
	if 1073741823 < ap6 {
		goto aU
	}
	ap7 = ap6 + -1
	*(*int32)(unsafe.Add(a, uint32(mF))) = ap7
	if ap7 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, mF)
	a = m.M
aU:
	if mR == 0 {
		goto aV
	}
	ap8 = *(*int32)(unsafe.Add(a, uint32(mR)))
	if 1073741823 < ap8 {
		goto aV
	}
	ap9 = ap8 + -1
	*(*int32)(unsafe.Add(a, uint32(mR))) = ap9
	if ap9 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, mR)
	a = m.M
aV:
	if mJ == 0 {
		goto aW
	}
	aqa = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 1073741823 < aqa {
		goto aW
	}
	aqb = aqa + -1
	*(*int32)(unsafe.Add(a, uint32(mJ))) = aqb
	if aqb != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, mJ)
	a = m.M
aW:
	if mQ == 0 {
		goto aX
	}
	aqc = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if 1073741823 < aqc {
		goto aX
	}
	aqd = aqc + -1
	*(*int32)(unsafe.Add(a, uint32(mQ))) = aqd
	if aqd != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, mQ)
	a = m.M
aX:
	if mP == 0 {
		goto aY
	}
	aqe = *(*int32)(unsafe.Add(a, uint32(mP)))
	if 1073741823 < aqe {
		goto aY
	}
	aqf = aqe + -1
	*(*int32)(unsafe.Add(a, uint32(mP))) = aqf
	if aqf != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, mP)
	a = m.M
aY:
	if mO == 0 {
		goto aZ
	}
	aqg = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < aqg {
		goto aZ
	}
	aqh = aqg + -1
	*(*int32)(unsafe.Add(a, uint32(mO))) = aqh
	if aqh != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, mO)
	a = m.M
aZ:
	if mN == 0 {
		goto a0
	}
	aqi = *(*int32)(unsafe.Add(a, uint32(mN)))
	if 1073741823 < aqi {
		goto a0
	}
	aqj = aqi + -1
	*(*int32)(unsafe.Add(a, uint32(mN))) = aqj
	if aqj != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, mN)
	a = m.M
a0:
	if mM == 0 {
		goto a1
	}
	aqk = *(*int32)(unsafe.Add(a, uint32(mM)))
	if 1073741823 < aqk {
		goto a1
	}
	aql = aqk + -1
	*(*int32)(unsafe.Add(a, uint32(mM))) = aql
	if aql != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, mM)
	a = m.M
a1:
	if mL == 0 {
		goto a2
	}
	aqm = *(*int32)(unsafe.Add(a, uint32(mL)))
	if 1073741823 < aqm {
		goto a2
	}
	aqn = aqm + -1
	*(*int32)(unsafe.Add(a, uint32(mL))) = aqn
	if aqn != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, mL)
	a = m.M
a2:
	if mK == 0 {
		goto a3
	}
	aqo = *(*int32)(unsafe.Add(a, uint32(mK)))
	if 1073741823 < aqo {
		goto a3
	}
	aqp = aqo + -1
	*(*int32)(unsafe.Add(a, uint32(mK))) = aqp
	if aqp != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, mK)
	a = m.M
a3:
	aqq = *(*int32)(unsafe.Add(a, uint32(rg)))
	if 1073741823 < aqq {
		goto cl
	}
	aqr = aqq + -1
	*(*int32)(unsafe.Add(a, uint32(rg))) = aqr
	if aqr != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, rg)
	a = m.M
cl:
	m.G0 = apI + 96
	return apJ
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
	aqF = *(*int32)(unsafe.Add(a, uint32(mZ)+152))
	BN = m.T0[aqF].(func(*base.Module, int32, int32) int32)(m, mZ, 0)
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
	aqJ = m.Env.PyObject_GetAttr(m, rj, BW)
	a = m.M
	eR = aqJ
	goto lb
lc:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eR
	BY = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < BY {
		iU = eR
		goto lf
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = BY + 1
	aqK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	iU = aqK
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
	aqL = *(*int32)(unsafe.Add(a, uint32(m0)+4))
	aqM = m.G12
	if aqL == aqM {
		B3 = m0
		goto cn
	}
	B2 = 0
	aqN = Fn2991(m, b+84)
	a = m.M
	if B2 <= aqN {
		goto lg
	}
	app = 0
	apq = c
	apr = rk
	aps = B2
	goto ld
cn:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B3
	aqP = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(aqP)+uint32(_consts[3])))
	rl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aqQ = *(*int32)(unsafe.Add(a, uint32(rl)+4))
	B5 = *(*int32)(unsafe.Add(a, uint32(aqQ)+72))
	if B5 == 0 {
		goto lh
	}
	aqR = m.T0[B5].(func(*base.Module, int32, int32) int32)(m, rl, B4)
	a = m.M
	bD = aqR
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
	aqO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	B3 = aqO
	goto cn
lh:
	aqS = m.Env.PyObject_GetAttr(m, rl, B4)
	a = m.M
	bD = aqS
	goto li
lj:
	aqT = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(aqT)+uint32(_consts[4])))
	rm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aqU = *(*int32)(unsafe.Add(a, uint32(rm)+4))
	B7 = *(*int32)(unsafe.Add(a, uint32(aqU)+72))
	if B7 == 0 {
		goto lk
	}
	aqV = m.T0[B7].(func(*base.Module, int32, int32) int32)(m, rm, B6)
	a = m.M
	bZ = aqV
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
	aqW = m.Env.PyObject_GetAttr(m, rm, B6)
	a = m.M
	bZ = aqW
	goto ll
lm:
	aqX = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(aqX)+uint32(_consts[5])))
	rn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aqY = *(*int32)(unsafe.Add(a, uint32(rn)+4))
	B9 = *(*int32)(unsafe.Add(a, uint32(aqY)+72))
	if B9 == 0 {
		goto ln
	}
	aqZ = m.T0[B9].(func(*base.Module, int32, int32) int32)(m, rn, B8)
	a = m.M
	cH = aqZ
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
	aq0 = m.Env.PyObject_GetAttr(m, rn, B8)
	a = m.M
	cH = aq0
	goto lo
lp:
	aq1 = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(aq1)+uint32(_consts[6])))
	ro = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aq2 = *(*int32)(unsafe.Add(a, uint32(ro)+4))
	Cb = *(*int32)(unsafe.Add(a, uint32(aq2)+72))
	if Cb == 0 {
		goto lq
	}
	aq3 = m.T0[Cb].(func(*base.Module, int32, int32) int32)(m, ro, Ca)
	a = m.M
	dl = aq3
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
	aq4 = m.Env.PyObject_GetAttr(m, ro, Ca)
	a = m.M
	dl = aq4
	goto lr
ls:
	aq5 = m.G1
	Cc = *(*int32)(unsafe.Add(a, uint32(aq5)+uint32(_consts[7])))
	rp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aq6 = *(*int32)(unsafe.Add(a, uint32(rp)+4))
	Cd = *(*int32)(unsafe.Add(a, uint32(aq6)+72))
	if Cd == 0 {
		goto lt
	}
	aq7 = m.T0[Cd].(func(*base.Module, int32, int32) int32)(m, rp, Cc)
	a = m.M
	m1 = aq7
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
	aq8 = m.Env.PyObject_GetAttr(m, rp, Cc)
	a = m.M
	m1 = aq8
	goto lu
lv:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = m1
	Ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ce
	aq9 = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(aq9)+uint32(_consts[8])))
	Cf = *(*int32)(unsafe.Add(a, uint32(rq)))
	if 1073741823 < Cf {
		Cg = rq
		goto lw
	}
	*(*int32)(unsafe.Add(a, uint32(rq))) = Cf + 1
	ara = m.G1
	arb = *(*int32)(unsafe.Add(a, uint32(ara)+uint32(_consts[8])))
	Cg = arb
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
	arc = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[9])))
	ard = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[10])))
	are = m.Env.PyDict_SetItem(m, iV, arc, ard)
	a = m.M
	if are < Ch {
		re = Ch
		goto an
	}
	Cj = 0
	Ck = m.G1
	arf = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[11])))
	arg = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[12])))
	arh = m.Env.PyDict_SetItem(m, iV, arf, arg)
	a = m.M
	if arh < Cj {
		re = Cj
		goto an
	}
	rr = 0
	iW = m.G1
	ari = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[13])))
	arj = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[14])))
	ark = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[15])))
	arl = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[16])))
	D = Fn2780(m, iW+697984, rr, ari, c, arj, ark, arl)
	a = m.M
	if D == rr {
		re = rr
		goto an
	}
	arm = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(arm)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = rs
	Cl = *(*int32)(unsafe.Add(a, uint32(rs)))
	if 1073741823 < Cl {
		m2 = iV
		goto lx
	}
	*(*int32)(unsafe.Add(a, uint32(rs))) = Cl + 1
	arn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	m2 = arn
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
	apg = Cp
	aph = 1178
	api = eS
	apj = eS
	apk = eS
	apl = eS
	apm = eS
	apn = eS
	apo = eS
lz:
	bu = 0
	E = bD
	F = apg
	G = bZ
	C = b
	H = c
	I = bu
	J = dl
	K = aph
	L = api
	v = apj
	w = apk
	x = apl
	y = apm
	z = apn
	A = apo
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
	aro = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[18])))
	arp = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[19])))
	arq = m.Env.PyDict_SetItem(m, bE, aro, arp)
	a = m.M
	if arq < Cq {
		mD = Cq
		goto P
	}
	Cs = 0
	Ct = m.G1
	arr = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[20])))
	ars = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[10])))
	art = m.Env.PyDict_SetItem(m, bE, arr, ars)
	a = m.M
	if art < Cs {
		mD = Cs
		goto P
	}
	Cu = 0
	Cv = m.G1
	aru = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[21])))
	arv = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[22])))
	arw = m.Env.PyDict_SetItem(m, bE, aru, arv)
	a = m.M
	if arw < Cu {
		mD = Cu
		goto P
	}
	Cw = 0
	Cx = m.G1
	arx = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[11])))
	ary = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[12])))
	arz = m.Env.PyDict_SetItem(m, bE, arx, ary)
	a = m.M
	if arz < Cw {
		mD = Cw
		goto P
	}
	ru = 0
	iX = m.G1
	arA = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[23])))
	arB = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[14])))
	arC = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[15])))
	arD = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[24])))
	m3 = Fn2780(m, iX+698000, ru, arA, c, arB, arC, arD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = m3
	if m3 == ru {
		mD = ru
		goto P
	}
	arE = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(arE)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(m3)+64)) = rv
	Cy = *(*int32)(unsafe.Add(a, uint32(rv)))
	if 1073741823 < Cy {
		Cz = m3
		goto lA
	}
	*(*int32)(unsafe.Add(a, uint32(rv))) = Cy + 1
	arF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Cz = arF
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
	arG = *(*int32)(unsafe.Add(a, uint32(j)))
	arH = *(*int32)(unsafe.Add(a, uint32(ac)))
	CA = Fn3000(m, arG, arH)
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
	apg = mD
	aph = 1178
	api = iT
	apj = iT
	apk = iT
	apl = iT
	apm = iT
	apn = iT
	apo = bE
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
	am4 = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < am4 {
		goto lE
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = am4 + 1
lE:
	aNU = m.G1
	aNV = *(*int32)(unsafe.Add(a, uint32(aNU)+uint32(_consts[26])))
	aNW = m.G9
	qQ = Fn3031(m, B, aNV, gb, aNW)
	a = m.M
	if qQ != 0 {
		goto lF
	}
	am5 = 0
	eD = a2
	eE = 1777
	eF = am5
	eG = gb
	eH = am5
	eI = a3
t:
	aoN = eD
	aoO = eE
	aoP = eF
	aoQ = eG
	aoR = 0
	aoS = eH
	aoT = eI
lG:
	eJ = aoN
	eK = aoO
	eL = aoP
	eM = aoQ
	eN = aoR
	eO = 0
	eP = aoS
	eQ = aoT
u:
	aoU = eJ
	aoV = eK
	aoW = eL
	aoX = eM
	aoY = eN
	aoZ = eO
	ao0 = 0
	ao1 = eP
	ao2 = eQ
lH:
	cp = aoU
	cq = aoV
	cr = i
	cs = aoW
	ct = aoX
	cu = aoY
	cv = aoZ
	cw = ao0
	cx = 0
	cy = n
	cz = o
	cA = ao1
	cB = ao2
n:
	ao3 = 0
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
	R = ao3
	S = ao3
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
	apf = 0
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
	S = apf
	T = k
	U = l
	V = t
	W = u
	X = apf
	Y = gG
	Z = B
	aa = D
	ab = h
	goto a
a7:
	ape = 0
	gs = Bv
	gt = Bw
	gu = i
	gv = Bx
	gw = By
	gx = Bz
	gy = BA
	gz = BB
	gA = ape
	gB = s
	gC = q
	gD = n
	gE = o
	gF = ape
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
	Bp = ao9
	Bq = apa
	Br = apb
	Bs = apc
	Bt = apd
	Bu = 0
	goto a8
cp:
	ao9 = ao5
	apa = ao6
	apb = ao7
	apc = ao8
	apd = 0
	goto co
Q:
	ao4 = 0
	ao5 = mB
	ao6 = mC
	ao7 = ao4
	ao8 = ao4
	goto cp
c:
	aoM = 0
	eD = ar
	eE = as
	eF = aoM
	eG = aoM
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
	ge = aoG
	gf = aoH
	gg = aoI
	gh = aoJ
	gi = aoK
	gj = qW
	gk = qW
	gl = s
	gm = qW
	gn = qW
	gp = t
	gq = u
	gr = aoL
	goto w
a9:
	Bo = 0
	aoG = Bm
	aoH = Bo
	aoI = Bo
	aoJ = Bn
	aoK = Bo
	aoL = bS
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
	aOX = *(*int32)(unsafe.Add(a, uint32(j)))
	aOY = *(*int32)(unsafe.Add(a, uint32(ac)))
	aoF = Fn3000(m, aOX, aOY)
	a = m.M
	if 0 <= aoF {
		f = be
		r = bf
		d = bg
		CB = aoF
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
	aoD = *(*int32)(unsafe.Add(a, uint32(Bl)))
	if 1073741823 < aoD {
		goto cs
	}
	aoE = aoD + -1
	*(*int32)(unsafe.Add(a, uint32(Bl))) = aoE
	if aoE != 0 {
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
	aox = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	aOM = m.G12
	aON = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(aON)+uint32(_consts[27])))
	if aox != aOM {
		goto lJ
	}
	Bj = *(*int32)(unsafe.Add(a, uint32(eB)+8))
	if Bj&1 == 0 {
		goto lK
	}
	aoy = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < aoy {
		Bk = iR
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(iR))) = aoy + 1
	Bk = iR
	goto ba
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(j)))
	aop = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	aOA = m.G12
	aOB = m.G1
	aoq = *(*int32)(unsafe.Add(a, uint32(aOB)+uint32(_consts[27])))
	if aop != aOA {
		goto lL
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	if Bh&1 == 0 {
		goto lM
	}
	aOC = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	ez = aOC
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
	iQ = aoo
	goto S
cu:
	aom = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aom {
		iQ = qV
		goto S
	}
	aon = aom + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aon
	if aon != 0 {
		iQ = qV
		goto S
	}
	aoo = qV
	goto ct
cv:
	E = an5
	F = r
	G = aol
	C = b
	H = c
	I = aoj
	J = p
	K = an6
	L = i
	v = an7
	w = an8
	x = an9
	y = aoa
	z = aob
	A = aoc
	N = aod
	O = q
	P = n
	Q = o
	R = aoe
	S = aof
	T = k
	U = l
	V = aog
	W = aoh
	X = 0
	Y = aok
	Z = B
	aa = D
	ab = aoi
	goto a
cw:
	qU = 0
	an5 = f
	an6 = anX
	an7 = anY
	an8 = anZ
	an9 = an0
	aoa = an1
	aob = qU
	aoc = qU
	aod = s
	aoe = qU
	aof = qU
	aog = t
	aoh = u
	aoi = h
	aoj = an2
	aok = an3
	aol = an4
	goto cv
U:
	Bg = 0
	anX = ma
	anY = mb
	anZ = Bg
	an0 = Bg
	an1 = Bg
	an2 = iO
	an3 = l5
	an4 = qP
	goto cw
lO:
	aOv = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(aOv)+uint32(_consts[28])))
	aOw = *(*int32)(unsafe.Add(a, uint32(Be)+12))
	l9 = m.Env.X_PyDict_GetItem_KnownHash(m, anO, Be, aOw)
	a = m.M
	if l9 == 0 {
		goto lP
	}
	anS = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 1073741823 < anS {
		goto lQ
	}
	*(*int32)(unsafe.Add(a, uint32(l9))) = anS + 1
lQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l9
	qT = l9
lR:
	anV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < anV {
		iQ = qT
		goto S
	}
	anW = anV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = anW
	if anW == 0 {
		aoo = qT
		goto ct
	}
	iQ = qT
	goto S
lS:
	anQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if anQ == 0 {
		goto cx
	}
	aOs = m.G18
	aOt = *(*int32)(unsafe.Add(a, uint32(aOs)))
	aOu = m.Env.PyErr_GivenExceptionMatches(m, anQ, aOt)
	a = m.M
	if aOu != 0 {
		goto lT
	}
	anR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = anR
	ma = 1235
	mb = anR
	goto U
bb:
	ma = 1234
	mb = Bc
	goto U
cy:
	l7 = 0
	anK = Fn2976(m, iO, anJ)
	a = m.M
	if anK < l7 {
		Bc = l7
		goto bb
	}
	Ba = *(*int32)(unsafe.Add(a, uint32(b)+84))
	anL = *(*int32)(unsafe.Add(a, uint32(Ba)))
	if 1073741823 < anL {
		goto cz
	}
	anM = anL + -1
	*(*int32)(unsafe.Add(a, uint32(Ba))) = anM
	if anM != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, Ba)
	a = m.M
cz:
	anN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = anN
	aOp = m.G1
	anO = *(*int32)(unsafe.Add(a, uint32(aOp)+uint32(_consts[15])))
	if anK == anN {
		goto lO
	}
	aOq = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(aOq)+uint32(_consts[29])))
	aOr = *(*int32)(unsafe.Add(a, uint32(Bb)+12))
	l8 = m.Env.X_PyDict_GetItem_KnownHash(m, anO, Bb, aOr)
	a = m.M
	if l8 == 0 {
		goto lS
	}
	anP = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < anP {
		goto lU
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = anP + 1
lU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l8
	qV = l8
	goto cu
r:
	anI = 0
	cC = ev
	cD = ew
	cE = anI
	cF = anI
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
	arI = m.T0[CF].(func(*base.Module, int32, int32) int32)(m, m5, rx)
	a = m.M
	e = arI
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
	arJ = *(*int32)(unsafe.Add(a, uint32(CD)+12))
	if arJ != 0 {
		arK = Fn2802(m, m5, rx)
		a = m.M
		e = arK
		goto cB
	}
lW:
	arL = Fn2803(m, m5, rx)
	a = m.M
	e = arL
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
	arM = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[15])))
	ry = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[30])))
	arN = *(*int32)(unsafe.Add(a, uint32(ry)+12))
	iZ = m.Env.X_PyDict_GetItem_KnownHash(m, arM, ry, arN)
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
	CQ = Fn2976(m, f, CP)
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
	arO = m.G18
	arP = *(*int32)(unsafe.Add(a, uint32(arO)))
	arQ = m.Env.PyErr_GivenExceptionMatches(m, CM, arP)
	a = m.M
	if arQ != 0 {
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
	rz = Fn2797(m, ry)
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
	arR = m.G1
	CU = *(*int32)(unsafe.Add(a, uint32(arR)+uint32(_consts[15])))
	if CQ == CT {
		goto l3
	}
	arS = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(arS)+uint32(_consts[31])))
	arT = *(*int32)(unsafe.Add(a, uint32(rB)+12))
	i1 = m.Env.X_PyDict_GetItem_KnownHash(m, CU, rB, arT)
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
	al7 = i1
l6:
	iM = 0
	qM = 1223
	al8 = Fn2976(m, e, al7)
	a = m.M
	if al8 < iM {
		mB = qM
		mC = iM
		goto Q
	}
	AP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	al9 = *(*int32)(unsafe.Add(a, uint32(AP)))
	if 1073741823 < al9 {
		goto cE
	}
	ama = al9 + -1
	*(*int32)(unsafe.Add(a, uint32(AP))) = ama
	if ama != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, AP)
	a = m.M
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if al8 != 0 {
		goto cF
	}
	amb = m.G1
	aNl = *(*int32)(unsafe.Add(a, uint32(amb)+uint32(_consts[15])))
	AQ = *(*int32)(unsafe.Add(a, uint32(amb)+uint32(_consts[32])))
	aNm = *(*int32)(unsafe.Add(a, uint32(AQ)+12))
	lY = m.Env.X_PyDict_GetItem_KnownHash(m, aNl, AQ, aNm)
	a = m.M
	if lY == 0 {
		goto l7
	}
	amc = *(*int32)(unsafe.Add(a, uint32(lY)))
	if 1073741823 < amc {
		goto l8
	}
	*(*int32)(unsafe.Add(a, uint32(lY))) = amc + 1
l8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lY
	amf = lY
l9:
	amg = 0
	amh = Fn2976(m, e, amf)
	a = m.M
	if amh < amg {
		ar = e
		as = qM
		at = amg
		au = g
		goto c
	}
	AS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ami = *(*int32)(unsafe.Add(a, uint32(AS)))
	if 1073741823 < ami {
		goto cG
	}
	amj = ami + -1
	*(*int32)(unsafe.Add(a, uint32(AS))) = amj
	if amj != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, AS)
	a = m.M
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if amh != 0 {
		goto cF
	}
	iO = e
	l5 = g
cH:
	aNM = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(aNM)+uint32(_consts[8])))
	amX = *(*int32)(unsafe.Add(a, uint32(A0)))
	if 1073741823 < amX {
		qP = A0
		goto ma
	}
	*(*int32)(unsafe.Add(a, uint32(A0))) = amX + 1
	aNN = m.G1
	aNO = *(*int32)(unsafe.Add(a, uint32(aNN)+uint32(_consts[8])))
	qP = aNO
ma:
	amY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < amY {
		goto cI
	}
	amZ = amY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = amZ
	if amZ != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cI:
	am0 = m.G1
	aNP = *(*int32)(unsafe.Add(a, uint32(am0)+uint32(_consts[15])))
	A1 = *(*int32)(unsafe.Add(a, uint32(am0)+uint32(_consts[33])))
	aNQ = *(*int32)(unsafe.Add(a, uint32(A1)+12))
	l6 = m.Env.X_PyDict_GetItem_KnownHash(m, aNP, A1, aNQ)
	a = m.M
	if l6 == 0 {
		goto mb
	}
	am1 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < am1 {
		goto mc
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = am1 + 1
mc:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l6
	anJ = l6
	goto cy
l3:
	arX = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(arX)+uint32(_consts[29])))
	arY = *(*int32)(unsafe.Add(a, uint32(rD)+12))
	i2 = m.Env.X_PyDict_GetItem_KnownHash(m, CU, rD, arY)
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
	C2 = Fn2976(m, f, C1)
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
	arU = m.G18
	arV = *(*int32)(unsafe.Add(a, uint32(arU)))
	arW = m.Env.PyErr_GivenExceptionMatches(m, CW, arV)
	a = m.M
	if arW != 0 {
		goto mh
	}
	CX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = CX
	dh = 1223
	di = CX
	goto o
cJ:
	rC = Fn2797(m, rB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rC
	if rC != 0 {
		al7 = rC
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
	arZ = m.G18
	ar0 = *(*int32)(unsafe.Add(a, uint32(arZ)))
	ar1 = m.Env.PyErr_GivenExceptionMatches(m, CZ, ar0)
	a = m.M
	if ar1 != 0 {
		goto mi
	}
	C0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C0
	dh = 1241
	di = C0
	goto o
cK:
	rE = Fn2797(m, rD)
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
	ar2 = m.G1
	C6 = *(*int32)(unsafe.Add(a, uint32(ar2)+uint32(_consts[8])))
	if d == C6 {
		goto mk
	}
	C7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar3 = m.G12
	if C7 != ar3 {
		goto ml
	}
	ar4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	zw = ar4 & 1
cM:
	if zw == 0 {
		goto cN
	}
mk:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ahO = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < ahO {
		goto mm
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = ahO + 1
mm:
	ahP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ahQ = *(*int32)(unsafe.Add(a, uint32(ahP)+4))
	ahR = *(*int32)(unsafe.Add(a, uint32(ahQ)+56))
	if ahR == 0 {
		goto mn
	}
	ahS = *(*int32)(unsafe.Add(a, uint32(ahR)+4))
	if ahS != 0 {
		goto mo
	}
mn:
	aKk = *(*int32)(unsafe.Add(a, uint32(ahQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aKk
	aKl = m.G1
	aKm = m.G15
	aKn = *(*int32)(unsafe.Add(a, uint32(aKm)))
	aKo = m.Env.PyErr_Format(m, aKn, aKl+58385, b+32)
	a = m.M
	akG = 1242
	akH = cI
	akI = eg
mp:
	akJ = 0
	q7 = e
	q8 = akG
	q9 = akH
	ra = akJ
	rb = akJ
	rc = akI
	rd = g
	goto ao
k:
	al6 = 0
	bT = e
	bU = bw
	bV = al6
	bW = al6
	bX = bx
	bY = g
	goto l
cO:
	al5 = 0
	ao9 = al2
	apa = al3
	apb = al5
	apc = al5
	apd = al4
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
	alV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < alV {
		a9 = i
		ba = k
		bb = l
		bc = lW
		bd = lX
		goto h
	}
	alW = alV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = alW
	if alW != 0 {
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
	E = alU
	F = r
	G = d
	C = b
	H = c
	I = e
	J = p
	K = alO
	L = i
	v = alP
	w = alQ
	x = alR
	y = alS
	z = alT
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
	alI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM9 = m.G12
	aNa = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(aNa)+uint32(_consts[27])))
	if alI != aM9 {
		goto mr
	}
	AM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if AM&1 == 0 {
		goto ms
	}
	alJ = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < alJ {
		lX = iK
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(iK))) = alJ + 1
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
	alH = 0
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
	R = alH
	S = alH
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
	lJ = aly
	lK = alz
	lL = i
	lM = alA
	lN = alB
	lO = alC
	lP = alD
	lQ = alE
	lR = 0
	lS = n
	lT = o
	lU = alF
	lV = alG
	goto V
cT:
	aly = alq
	alz = alr
	alA = als
	alB = alt
	alC = alu
	alD = alv
	alE = 0
	alF = alw
	alG = alx
	goto cS
W:
	alq = lC
	alr = lD
	als = lE
	alt = lF
	alu = lG
	alv = 0
	alw = lH
	alx = lI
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
	alp = 0
	alq = e
	alr = qG
	als = qH
	alt = alp
	alu = alp
	alv = qI
	alw = qJ
	alx = g
	goto cT
mt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dd
	ak6 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < ak6 {
		ak7 = dd
		goto mu
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = ak6 + 1
	aMY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ak7 = aMY
mu:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak7
	aMZ = m.G1
	aM0 = *(*int32)(unsafe.Add(a, uint32(aMZ)+uint32(_consts[34])))
	ak8 = 0
	qC = m.Env.PyObject_VectorcallMethod(m, aM0, b+36, int32(-2147483646), ak8)
	a = m.M
	aM1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2762(m, aM1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak8
	ak9 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < ak9 {
		goto cU
	}
	ala = ak9 + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = ala
	if ala != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
cU:
	if qC == 0 {
		ar = e
		as = ak5
		at = cn
		au = g
		goto c
	}
	alb = *(*int32)(unsafe.Add(a, uint32(qC)))
	if 1073741823 < alb {
		goto cV
	}
	alc = alb + -1
	*(*int32)(unsafe.Add(a, uint32(qC))) = alc
	if alc != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, qC)
	a = m.M
cV:
	aM2 = m.G1
	aM3 = *(*int32)(unsafe.Add(a, uint32(aM2)+uint32(_consts[35])))
	ln = Fn2776(m, aM3)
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
	aM4 = *(*int32)(unsafe.Add(a, uint32(ln)+4))
	aM5 = m.G23
	if aM4 == aM5 {
		goto mv
	}
	qD = -2147483647
	iJ = 0
	qE = dm
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iJ
	aM6 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM6
	aM7 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(aM7)+uint32(_consts[36])))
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
	if akF != 1 {
		goto my
	}
	aMD = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(aMD)+uint32(_consts[8])))
	akK = *(*int32)(unsafe.Add(a, uint32(Ax)))
	if 1073741823 < akK {
		qA = Ax
		goto mz
	}
	*(*int32)(unsafe.Add(a, uint32(Ax))) = akK + 1
	aME = m.G1
	aMF = *(*int32)(unsafe.Add(a, uint32(aME)+uint32(_consts[8])))
	qA = aMF
mz:
	akL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < akL {
		goto cW
	}
	akM = akL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = akM
	if akM != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cW:
	aMG = m.G1
	aMH = *(*int32)(unsafe.Add(a, uint32(aMG)+uint32(_consts[37])))
	qB = Fn2776(m, aMH)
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
	akG = f8
	akH = 0
	akI = f9
	goto mp
cX:
	qy = 0
	akz = Fn2976(m, e, aky)
	a = m.M
	if qy <= akz {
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
	akk = *(*int32)(unsafe.Add(a, uint32(qt)))
	if 1073741823 < akk {
		goto c0
	}
	akl = akk + -1
	*(*int32)(unsafe.Add(a, uint32(qt))) = akl
	if akl != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, qt)
	a = m.M
c0:
	Ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ap
	qu = 1288
	aMr = m.G1
	aMs = *(*int32)(unsafe.Add(a, uint32(aMr)+uint32(_consts[35])))
	eq = Fn2776(m, aMs)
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
	akj = 0
	eD = e
	eE = k7
	eF = akj
	eG = akj
	eH = k8
	eI = g
	goto t
mE:
	aMc = m.G1
	aMd = Fn3001(m, iI)
	a = m.M
	aMe = *(*int32)(unsafe.Add(a, uint32(aMc)+uint32(_consts[38])))
	ep = Fn2941(m, aMd, aMe)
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
	aMa = m.G1
	aMb = *(*int32)(unsafe.Add(a, uint32(aMa)+uint32(_consts[39])))
	iI = Fn2918(m, d, aMb, 2, 0)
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
	gt = ajW
	gu = i
	gv = ajX
	gw = ajY
	gx = qq
	gy = qq
	gz = qq
	gA = ajZ
	gB = s
	gC = q
	gD = n
	gE = o
	gF = qq
	gG = g
	goto v
c3:
	Af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ajR = *(*int32)(unsafe.Add(a, uint32(Af)))
	if 1073741823 < ajR {
		goto c4
	}
	ajS = ajR + -1
	*(*int32)(unsafe.Add(a, uint32(Af))) = ajS
	if ajS != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, Af)
	a = m.M
c4:
	ajT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ajT
	aL6 = m.G1
	qp = m.Env.PyObject_Repr(m, e)
	a = m.M
	if qp != 0 {
		goto mG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ajV = ajT
mH:
	ajW = eo
	ajX = 0
	ajY = ajV
	ajZ = bR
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
	aLT = m.G1
	aLU = *(*int32)(unsafe.Add(a, uint32(aLT)+uint32(_consts[39])))
	Ac = Fn2918(m, d, aLU, 2, Ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ac
	if Ac == Ab {
		goto cY
	}
	aLV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iE = Fn2783(m, aLV, Ac)
	a = m.M
	if iE == 0 {
		goto cY
	}
	Ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ajE = *(*int32)(unsafe.Add(a, uint32(Ad)))
	if 1073741823 < ajE {
		goto c5
	}
	ajF = ajE + -1
	*(*int32)(unsafe.Add(a, uint32(Ad))) = ajF
	if ajF != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, Ad)
	a = m.M
c5:
	Ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ae
	ajG = Fn3002(m, e, iE)
	a = m.M
	if Ae <= ajG {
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
	ajt = *(*int32)(unsafe.Add(a, uint32(ql)))
	if 1073741823 < ajt {
		goto c6
	}
	aju = ajt + -1
	*(*int32)(unsafe.Add(a, uint32(ql))) = aju
	if aju != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, ql)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aLL = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(aLL)+uint32(_consts[8])))
	ajv = *(*int32)(unsafe.Add(a, uint32(z6)))
	if 1073741823 < ajv {
		z7 = z6
		goto mL
	}
	*(*int32)(unsafe.Add(a, uint32(z6))) = ajv + 1
	aLM = m.G1
	aLN = *(*int32)(unsafe.Add(a, uint32(aLM)+uint32(_consts[8])))
	z7 = aLN
mL:
	ajw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ajw {
		goto c7
	}
	ajx = ajw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ajx
	if ajx != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c7:
	aLO = m.G1
	z8 = *(*int32)(unsafe.Add(a, uint32(aLO)+uint32(_consts[8])))
	ajy = *(*int32)(unsafe.Add(a, uint32(z8)))
	if 1073741823 < ajy {
		ajz = z8
		goto mM
	}
	*(*int32)(unsafe.Add(a, uint32(z8))) = ajy + 1
	aLP = m.G1
	aLQ = *(*int32)(unsafe.Add(a, uint32(aLP)+uint32(_consts[8])))
	ajz = aLQ
mM:
	z9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ajz
	ajA = *(*int32)(unsafe.Add(a, uint32(z9)))
	if 1073741823 < ajA {
		goto c8
	}
	ajB = ajA + -1
	*(*int32)(unsafe.Add(a, uint32(z9))) = ajB
	if ajB != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, z9)
	a = m.M
c8:
	aLR = m.G1
	aLS = *(*int32)(unsafe.Add(a, uint32(aLR)+uint32(_consts[40])))
	Aa = Fn2776(m, aLS)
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
	zT = ajn
	zU = i
	zV = ajo
	zW = ajp
	zX = ajq
	zY = ajr
	zZ = qm
	z0 = qm
	z1 = qm
	z2 = qm
	z3 = k
	z4 = l
	z5 = ajs
	goto bh
bi:
	zS = 0
	ajn = zP
	ajo = zS
	ajp = zS
	ajq = zQ
	ajr = zS
	ajs = zR
	goto c9
mO:
	aLF = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(aLF)+uint32(_consts[8])))
	aji = *(*int32)(unsafe.Add(a, uint32(zN)))
	if 1073741823 < aji {
		qj = zN
		goto mP
	}
	*(*int32)(unsafe.Add(a, uint32(zN))) = aji + 1
	aLG = m.G1
	aLH = *(*int32)(unsafe.Add(a, uint32(aLG)+uint32(_consts[8])))
	qj = aLH
mP:
	ajj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ajj {
		goto da
	}
	ajk = ajj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ajk
	if ajk != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
da:
	qk = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ajl = *(*int32)(unsafe.Add(a, uint32(qk)))
	if 1073741823 < ajl {
		goto mQ
	}
	*(*int32)(unsafe.Add(a, uint32(qk))) = ajl + 1
mQ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qk
	ajm = m.G1
	aLI = *(*int32)(unsafe.Add(a, uint32(ajm)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aLI
	zO = 0
	aLJ = *(*int32)(unsafe.Add(a, uint32(ajm)+uint32(_consts[42])))
	aLK = m.Env.PyObject_VectorcallMethod(m, aLJ, b+48, int32(-2147483646), zO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aLK
	Fn2762(m, qk)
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
	aie = 1249
	if aF == 0 {
		mB = aie
		mC = cI
		goto Q
	}
	aKZ = m.G5
	if aF != aKZ {
		goto mR
	}
	aif = m.G5
	if d != aif {
		goto db
	}
	ej = 0
	cm = aif
z:
	ais = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ais {
		goto dc
	}
	ait = ais + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ait
	if ait != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if ej != 0 {
		goto mS
	}
	aiu = m.G1
	aLa = *(*int32)(unsafe.Add(a, uint32(aiu)+uint32(_consts[15])))
	zF = *(*int32)(unsafe.Add(a, uint32(aiu)+uint32(_consts[33])))
	aLb = *(*int32)(unsafe.Add(a, uint32(zF)+12))
	kX = m.Env.X_PyDict_GetItem_KnownHash(m, aLa, zF, aLb)
	a = m.M
	if kX == 0 {
		goto mT
	}
	aiv = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < aiv {
		goto mU
	}
	*(*int32)(unsafe.Add(a, uint32(kX))) = aiv + 1
mU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kX
	aky = kX
	goto cX
mV:
	aic = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	if ah8 != 0 {
		goto mW
	}
	aid = aic
mX:
	aKY = m.Env.PyLong_FromLong(m, aid+-2)
	a = m.M
	aF = aKY
	goto H
mY:
	aia = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	if ah4 != 0 {
		goto mZ
	}
	aib = aia
m0:
	aKX = m.Env.PyLong_FromLong(m, aib+-2)
	a = m.M
	co = aKX
	goto F
cN:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah6 = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	aKM = m.G12
	aKN = m.G1
	ah7 = *(*int32)(unsafe.Add(a, uint32(aKN)+uint32(_consts[39])))
	if ah6 != aKM {
		goto m1
	}
	zz = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	if zz&1 == 0 {
		goto m2
	}
	aKO = m.Env.PyLong_FromLong(m, int32(-2))
	a = m.M
	aF = aKO
	goto H
mj:
	Da = m.G1
	ar7 = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[15])))
	rG = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[28])))
	ar8 = *(*int32)(unsafe.Add(a, uint32(rG)+12))
	i3 = m.Env.X_PyDict_GetItem_KnownHash(m, ar7, rG, ar8)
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
	Df = Fn2976(m, f, eU)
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
	ar5 = m.G34
	if C7 == ar5 {
		aPe = *(*float64)(unsafe.Add(a, uint32(d)+8))
		zw = base.F64_eq(aPe, float64(0))
		goto cM
	}
	C8 = 0
	ar6 = m.Env.PyObject_RichCompare(m, d, C6, int32(2))
	a = m.M
	C9 = Fn2917(m, ar6)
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
	ar9 = m.G18
	asa = *(*int32)(unsafe.Add(a, uint32(ar9)))
	asb = m.Env.PyErr_GivenExceptionMatches(m, Dc, asa)
	a = m.M
	if asb == 0 {
		goto de
	}
	m.Env.PyErr_Clear(m)
	a = m.M
m5:
	Dd = Fn2797(m, rG)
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
	asc = m.G1
	Dj = *(*int32)(unsafe.Add(a, uint32(asc)+uint32(_consts[8])))
	if d == Dj {
		goto m7
	}
	Dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	asd = m.G12
	if Dk != asd {
		goto m8
	}
	ase = *(*int32)(unsafe.Add(a, uint32(d)+8))
	xK = ase & 1
dg:
	if xK == 0 {
		goto m9
	}
m7:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ace = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < ace {
		goto na
	}
	*(*int32)(unsafe.Add(a, uint32(ii))) = ace + 1
na:
	aG1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO1 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG1
	aG2 = m.G1
	aG3 = *(*int32)(unsafe.Add(a, uint32(aG2)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ii
	bP = m.Env.PyObject_VectorcallMethod(m, aG3, b+48, int32(-2147483644), int32(0))
	a = m.M
	acf = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < acf {
		goto dh
	}
	acg = acf + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = acg
	if acg != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
dh:
	if bP != 0 {
		goto nb
	}
	ach = 0
	cC = e
	cD = 1296
	cE = ach
	cF = ach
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
	K = ahE
	L = i
	v = ahF
	w = ahG
	x = ahH
	y = ahI
	z = ahJ
	A = ahK
	N = s
	O = q
	P = n
	Q = o
	R = ahL
	S = ahM
	T = k
	U = l
	V = ahN
	W = bP
	X = 0
	Y = g
	Z = B
	aa = D
	ab = h
	goto a
dj:
	f2 = 0
	ahE = ahC
	ahF = f2
	ahG = ahD
	ahH = f2
	ahI = f2
	ahJ = f2
	ahK = f2
	ahL = f2
	ahM = f2
	ahN = t
	goto di
dk:
	qe = 0
	ahE = ahx
	ahF = ahy
	ahG = ahz
	ahH = ahA
	ahI = ahB
	ahJ = qe
	ahK = qe
	ahL = qe
	ahM = qe
	ahN = a6
	goto di
dl:
	ahx = aht
	ahy = ahu
	ahz = ahv
	ahA = ahw
	ahB = 0
	goto dk
dm:
	E = f
	F = ahg
	G = d
	C = b
	H = c
	I = e
	J = p
	K = ahh
	L = i
	v = ahi
	w = ahj
	x = ahk
	y = ahl
	z = ahm
	A = ahn
	N = s
	O = q
	P = n
	Q = o
	R = aho
	S = ahp
	T = k
	U = l
	V = ahq
	W = ahr
	X = 0
	Y = ahs
	Z = B
	aa = D
	ab = h
	goto a
ar:
	qb = 0
	aJO = m.G1
	aJP = *(*int32)(unsafe.Add(a, uint32(aJO)+uint32(_consts[8])))
	afW = Fn3025(m, c7, aJP)
	a = m.M
	if qb <= afW {
		goto nc
	}
	ag6 = 1311
	ag7 = qb
nd:
	ag8 = ag6
	ag9 = 0
	aha = ag7
ne:
	ahb = r
	ahc = ag8
	ahd = ag9
	ahe = aha
	ahf = 0
nf:
	kU = 0
	ahg = ahb
	ahh = ahc
	ahi = ahd
	ahj = ahe
	ahk = ahf
	ahl = kU
	ahm = kU
	ahn = kU
	aho = kU
	ahp = kU
	ahq = fZ
	ahr = c7
	ahs = f0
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
	aeT = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aeT {
		goto do
	}
	aeU = aeT + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = aeU
	if aeU != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
do:
	if aeS != 0 {
		qa = a6
		goto as
	}
	fW = 1302
	aIV = m.G1
	aIW = *(*int32)(unsafe.Add(a, uint32(aIV)+uint32(_consts[27])))
	aeV = 0
	iv = Fn2918(m, a6, aIW, 1, aeV)
	a = m.M
	if iv == aeV {
		kK = fW
		goto ac
	}
	aIX = *(*int32)(unsafe.Add(a, uint32(ac)))
	aeW = Fn2976(m, iv, aIX)
	a = m.M
	if 0 <= aeW {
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
	aeR = 0
	lb = aA
	lc = i
	ld = aB
	le = aC
	lf = aD
	lg = aE
	lh = aeR
	li = aeR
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
	aeQ = 0
	yr = aeO
	ys = aeQ
	yt = aeQ
	yu = aeP
	goto bm
dq:
	bw = aeN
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
	aW = adz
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
	aeM = 0
	yr = aeK
	ys = aeL
	yt = aeM
	yu = aeM
	goto bm
f:
	aeK = aI
	aeL = 0
	goto dr
ds:
	aI = 1357
	goto f
bo:
	yq = 0
	aoG = yo
	aoH = yq
	aoI = yq
	aoJ = yq
	aoK = yp
	aoL = bv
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
	K = aeF
	L = i
	v = aeG
	w = aeH
	x = aeI
	y = aeJ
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
	ajn = yk
	ajo = yn
	ajp = yn
	ajq = yn
	ajr = yl
	ajs = ym
	goto c9
nh:
	ad8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad8
	aIs = m.G1
	aIt = *(*int32)(unsafe.Add(a, uint32(aIs)+uint32(_consts[44])))
	ec = Fn2776(m, aIt)
	a = m.M
	if ec == ad8 {
		goto ds
	}
	aIu = m.G1
	ad9 = *(*int32)(unsafe.Add(a, uint32(aIu)+uint32(_consts[45])))
	aIv = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	aea = *(*int32)(unsafe.Add(a, uint32(aIv)+72))
	if aea == 0 {
		goto ni
	}
	aIw = m.T0[aea].(func(*base.Module, int32, int32) int32)(m, ec, ad9)
	a = m.M
	c3 = aIw
nj:
	if c3 != 0 {
		goto nk
	}
	aeb = 0
	yr = 1357
	ys = aeb
	yt = aeb
	yu = ec
	goto bm
nl:
	adQ = 0
	adR = Fn2976(m, e, ip)
	a = m.M
	if adQ <= adR {
		goto nm
	}
	x8 = 0
	eJ = e
	eK = adP
	eL = x8
	eM = x8
	eN = x8
	eO = ip
	eP = adQ
	eQ = g
	goto u
bq:
	f8 = x7
	f9 = 0
	goto x
m9:
	xM = 0
	aHf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	act = Fn2988(m, d, aHf)
	a = m.M
	if xM <= act {
		goto nn
	}
	bw = 1323
	bx = xM
	goto k
m6:
	Dn = m.G1
	ash = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[15])))
	rH = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[40])))
	asi = *(*int32)(unsafe.Add(a, uint32(rH)+12))
	i4 = m.Env.X_PyDict_GetItem_KnownHash(m, ash, rH, asi)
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
	Ds = Fn2976(m, f, eV)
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
	asf = m.G34
	if Dk == asf {
		aPf = *(*float64)(unsafe.Add(a, uint32(d)+8))
		xK = base.F64_eq(aPf, float64(0))
		goto dg
	}
	Dl = 0
	asg = m.Env.PyObject_RichCompare(m, d, Dj, int32(2))
	a = m.M
	Dm = Fn2917(m, asg)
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
	asj = m.G18
	ask = *(*int32)(unsafe.Add(a, uint32(asj)))
	asl = m.Env.PyErr_GivenExceptionMatches(m, Dp, ask)
	a = m.M
	if asl == 0 {
		goto dv
	}
	m.Env.PyErr_Clear(m)
	a = m.M
nq:
	Dq = Fn2797(m, rH)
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
	asm = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = asm
	asn = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = asn
	Dw = m.G1
	aso = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aso
	asp = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[47])))
	b0 = m.Env.PyObject_VectorcallMethod(m, asp, b+48, int32(-2147483644), int32(0))
	a = m.M
	Fn2762(m, m6)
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
	G = acd
	C = b
	H = c
	I = e
	J = p
	K = ab1
	L = ab2
	v = ab3
	w = ab4
	x = ab5
	y = ab6
	z = ab7
	A = ab8
	N = s
	O = q
	P = n
	Q = o
	R = ab9
	S = aca
	T = acb
	U = acc
	V = t
	W = u
	X = 0
	Y = g
	Z = B
	aa = D
	ab = h
	goto a
dy:
	aaH = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < aaH {
		goto dz
	}
	aaI = aaH + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = aaI
	if aaI != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
dz:
	if aaG == 0 {
		goto nu
	}
	pt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aaJ = *(*int32)(unsafe.Add(a, uint32(pt)))
	if 1073741823 < aaJ {
		goto nv
	}
	*(*int32)(unsafe.Add(a, uint32(pt))) = aaJ + 1
nv:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pt
	aaK = m.G1
	aGa = *(*int32)(unsafe.Add(a, uint32(aaK)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aGa
	pu = 0
	aGb = *(*int32)(unsafe.Add(a, uint32(aaK)+uint32(_consts[42])))
	pv = m.Env.PyObject_VectorcallMethod(m, aGb, b+48, int32(-2147483646), pu)
	a = m.M
	Fn2762(m, pt)
	a = m.M
	if pv != 0 {
		goto nw
	}
	f8 = 1372
	f9 = pu
	goto x
nr:
	Dy = 1403
	asu = m.G1
	asv = *(*int32)(unsafe.Add(a, uint32(asu)+uint32(_consts[49])))
	gH = Fn2776(m, asv)
	a = m.M
	if gH == 0 {
		x7 = Dy
		goto bq
	}
	Dz = Fn2976(m, f, gH)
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
	asq = m.G9
	if b0 == asq {
		goto dA
	}
	asr = m.G10
	if b0 == asr {
		goto dA
	}
	ass = m.G5
	if b0 != ass {
		goto ny
	}
dA:
	ast = m.G9
	aaG = base.B2i32(b0 == ast)
	goto dy
ny:
	Dx = m.Env.PyObject_IsTrue(m, b0)
	a = m.M
	if 0 <= Dx {
		aaG = Dx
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
	asw = m.G1
	asx = *(*int32)(unsafe.Add(a, uint32(asw)+uint32(_consts[31])))
	gI = Fn2776(m, asx)
	a = m.M
	if gI == 0 {
		x7 = rL
		goto bq
	}
	DC = Fn2976(m, e, gI)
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
	K = aaD
	L = aaE
	v = d7
	w = d7
	x = d7
	y = d7
	z = aaF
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
	K = aat
	L = a0
	v = aau
	w = aav
	x = aaw
	y = aax
	z = aay
	A = aaz
	N = s
	O = q
	P = n
	Q = o
	R = aaA
	S = aaB
	T = aaC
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
	aat = aao
	aau = aap
	aav = aaq
	aaw = aar
	aax = aas
	aay = pr
	aaz = pr
	aaA = pr
	aaB = pr
	aaC = k
	goto dD
at:
	pq = 0
	aao = 1420
	aap = pq
	aaq = pq
	aar = pq
	aas = pq
	goto dE
bt:
	aat = w9
	aau = xa
	aav = xb
	aaw = xc
	aax = xd
	aay = xe
	aaz = xf
	aaA = xg
	aaB = xh
	aaC = az
	goto dD
dF:
	w8 = 0
	w9 = aai
	xa = aaj
	xb = aak
	xc = aal
	xd = aam
	xe = aan
	xf = w8
	xg = w8
	xh = w8
	goto bt
dG:
	aai = aad
	aaj = aae
	aak = aaf
	aal = aag
	aam = aah
	aan = 0
	goto dF
bu:
	aad = w4
	aae = w5
	aaf = w6
	aag = w7
	aah = 0
	goto dG
bv:
	w3 = 0
	w4 = w2
	w5 = w3
	w6 = w3
	w7 = w3
	goto bu
dH:
	XU = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < XU {
		goto dI
	}
	XV = XU + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = XV
	if XV != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
dI:
	if XT == 0 {
		goto nB
	}
	h6 = Fn3029(m, az)
	a = m.M
	if h6 != 0 {
		goto nC
	}
	w2 = 1424
	goto bv
nz:
	ate = m.G1
	atf = *(*int32)(unsafe.Add(a, uint32(ate)+uint32(_consts[50])))
	r1 = Fn2776(m, atf)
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
	asy = m.G1
	asz = *(*int32)(unsafe.Add(a, uint32(asy)+uint32(_consts[8])))
	DF = 0
	DG = Fn2945(m, d, asz, DF)
	a = m.M
	if DG < DF {
		aI = rL
		goto f
	}
	if DG == 0 {
		goto dK
	}
	asA = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(asA)+uint32(_consts[51])))
	rN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	asB = *(*int32)(unsafe.Add(a, uint32(rN)+4))
	DI = *(*int32)(unsafe.Add(a, uint32(asB)+72))
	if DI == 0 {
		goto nE
	}
	asC = m.T0[DI].(func(*base.Module, int32, int32) int32)(m, rN, DH)
	a = m.M
	cJ = asC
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
	asQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	DY = asQ
nH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = DY
	asR = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = asR
	asS = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = asS
	DZ = m.G1
	asT = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = asT
	rU = 0
	asU = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[43])))
	ax = m.Env.PyObject_VectorcallMethod(m, asU, b+48, int32(-2147483644), rU)
	a = m.M
	asV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2762(m, asV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rU
	if ax != 0 {
		goto nI
	}
	ic = 1415
	id = rU
	goto J
nE:
	asD = m.Env.PyObject_GetAttr(m, rN, DH)
	a = m.M
	cJ = asD
	goto nF
nG:
	asE = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(asE)+uint32(_consts[53])))
	asF = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	DK = *(*int32)(unsafe.Add(a, uint32(asF)+72))
	if DK == 0 {
		goto nJ
	}
	asG = m.T0[DK].(func(*base.Module, int32, int32) int32)(m, cJ, DJ)
	a = m.M
	rO = asG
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
	asH = m.Env.PyObject_GetAttr(m, cJ, DJ)
	a = m.M
	rO = asH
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
	asI = m.G1
	m7 = 0
	asJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	asK = *(*int32)(unsafe.Add(a, uint32(asI)+uint32(_consts[54])))
	m8 = Fn2832(m, asJ, asK, m7)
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
	asL = m.G1
	asM = *(*int32)(unsafe.Add(a, uint32(asL)+uint32(_consts[55])))
	rS = Fn2776(m, asM)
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
	asN = m.G1
	asO = *(*int32)(unsafe.Add(a, uint32(j)))
	asP = *(*int32)(unsafe.Add(a, uint32(asN)+uint32(_consts[27])))
	DT = 1
	DU = Fn2918(m, asO, asP, DT, DT)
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
	Fn2762(m, l)
	a = m.M
	D0 = 0
	asW = m.G1
	asX = *(*int32)(unsafe.Add(a, uint32(asW)+uint32(_consts[56])))
	D1 = Fn3008(m, ax, asX)
	a = m.M
	if !(D0 <= D1) {
		aaD = 1416
		aaE = i
		aaF = D0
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
	Fn2762(m, i)
	a = m.M
	asZ = m.G1
	as0 = *(*int32)(unsafe.Add(a, uint32(asZ)+uint32(_consts[56])))
	D4 = Fn2945(m, ax, as0, -1)
	a = m.M
	if D4 < 0 {
		goto at
	}
	as1 = *(*int32)(unsafe.Add(a, uint32(j)))
	i5 = Fn2993(m, a0, as1)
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
	nb = Fn3022(m, D, dq)
	a = m.M
	if nb != 0 {
		goto nO
	}
	rX = 0
	aao = 1420
	aap = rX
	aaq = rX
	aar = rX
	aas = dq
	goto dE
nM:
	rV = *(*int32)(unsafe.Add(a, uint32(ac)))
	D3 = *(*int32)(unsafe.Add(a, uint32(rV)))
	if 1073741823 < D3 {
		a0 = rV
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(rV))) = D3 + 1
	asY = *(*int32)(unsafe.Add(a, uint32(ac)))
	a0 = asY
	goto bw
nN:
	if i5 == 0 {
		goto at
	}
	as2 = m.G1
	as3 = *(*int32)(unsafe.Add(a, uint32(as2)+uint32(_consts[27])))
	D5 = 0
	na = Fn2918(m, i5, as3, 1, D5)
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
	as4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = Fn2919(m, as4, eW, eW, j, b+88, eW, eW, eW)
	a = m.M
	if az == 0 {
		aaD = 1422
		aaE = a0
		aaF = eW
		goto dC
	}
	Fn2762(m, k)
	a = m.M
	Ec = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < Ec {
		goto nP
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = Ec + 1
nP:
	as5 = m.G1
	as6 = *(*int32)(unsafe.Add(a, uint32(as5)+uint32(_consts[57])))
	rY = Fn2776(m, as6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rY
	if rY == 0 {
		rZ = 0
		aai = 1423
		aaj = rZ
		aak = rZ
		aal = rZ
		aam = az
		aan = eW
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rY
	as7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	as8 = m.G1
	as9 = *(*int32)(unsafe.Add(a, uint32(as8)+uint32(_consts[58])))
	b1 = m.Env.PyObject_VectorcallMethod(m, as9, b+48, int32(-2147483645), int32(0))
	a = m.M
	Fn2762(m, az)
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
	ata = m.G9
	if b1 == ata {
		goto dS
	}
	atb = m.G10
	if b1 == atb {
		goto dS
	}
	atc = m.G5
	if b1 != atc {
		goto nQ
	}
dS:
	atd = m.G9
	XT = base.B2i32(b1 == atd)
	goto dH
nQ:
	Ef = m.Env.PyObject_IsTrue(m, b1)
	a = m.M
	if 0 <= Ef {
		XT = Ef
		goto dH
	}
	Eg = 0
	w4 = 1423
	w5 = Eg
	w6 = Eg
	w7 = b1
	goto bu
nD:
	Ei = Fn2976(m, f, r1)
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
	atg = m.G1
	ath = *(*int32)(unsafe.Add(a, uint32(atg)+uint32(_consts[59])))
	r3 = Fn2776(m, ath)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r3
	if r3 == 0 {
		goto dU
	}
	Em = Fn2976(m, e, r3)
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
	i6 = Fn2784(m, D, m4, -2147483648, Eq)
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
	aty = m.G1
	atz = *(*int32)(unsafe.Add(a, uint32(aty)+uint32(_consts[60])))
	sb = Fn2776(m, atz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sb
	if sb == 0 {
		goto dX
	}
	EI = Fn2976(m, f, sb)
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
	atA = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = atA
	atB = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = atB
	EN = m.G1
	atC = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = atC
	EO = 0
	atD = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[43])))
	atE = m.Env.PyObject_VectorcallMethod(m, atD, b+48, int32(-2147483644), EO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = atE
	Fn2762(m, ne)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aG != 0 {
		goto nW
	}
	ic = 1465
	id = EO
	goto J
nS:
	atl = m.G1
	Ex = *(*int32)(unsafe.Add(a, uint32(atl)+uint32(_consts[51])))
	r7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	atm = *(*int32)(unsafe.Add(a, uint32(r7)+4))
	Ey = *(*int32)(unsafe.Add(a, uint32(atm)+72))
	if Ey == 0 {
		goto nX
	}
	atn = m.T0[Ey].(func(*base.Module, int32, int32) int32)(m, r7, Ex)
	a = m.M
	nc = atn
nY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nc
	if nc == 0 {
		goto dW
	}
	atp = m.G1
	atq = *(*int32)(unsafe.Add(a, uint32(atp)+uint32(_consts[62])))
	atr = *(*int32)(unsafe.Add(a, uint32(j)))
	ats = m.Env.PyObject_SetItem(m, nc, atq, atr)
	a = m.M
	if ats < 0 {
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
	att = m.G1
	atu = *(*int32)(unsafe.Add(a, uint32(att)+uint32(_consts[60])))
	gJ = Fn2776(m, atu)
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
	ati = m.G1
	atj = *(*int32)(unsafe.Add(a, uint32(j)))
	atk = *(*int32)(unsafe.Add(a, uint32(ati)+uint32(_consts[27])))
	Eu = 1
	r5 = Fn2918(m, atj, atk, Eu, Eu)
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
	ato = m.Env.PyObject_GetAttr(m, r7, Ex)
	a = m.M
	nc = ato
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
	atv = m.G1
	atw = *(*int32)(unsafe.Add(a, uint32(j)))
	atx = *(*int32)(unsafe.Add(a, uint32(atv)+uint32(_consts[27])))
	EF = 1
	r9 = Fn3007(m, atw, atx, EF, EF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r9
	if r9 == 0 {
		nd = 0
		alO = 1460
		alP = nd
		alQ = nd
		alR = nd
		alS = nd
		alT = EE
		alU = gJ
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
	gt = XK
	gu = XL
	gv = XM
	gw = XN
	gx = XO
	gy = XP
	gz = XQ
	gA = XR
	gB = s
	gC = q
	gD = XS
	gE = aG
	gF = 0
	gG = g
	goto v
d4:
	kc = 0
	XK = XH
	XL = XI
	XM = kc
	XN = kc
	XO = kc
	XP = kc
	XQ = XJ
	XR = kc
	XS = n
	goto d3
d5:
	lb = Xz
	lc = a1
	ld = XA
	le = XB
	lf = XC
	lg = XD
	lh = XE
	li = XF
	lj = q
	lk = XG
	ll = aG
	goto Z
d6:
	h5 = 0
	Xz = 1467
	XA = h5
	XB = h5
	XC = h5
	XD = h5
	XE = h5
	XF = h5
	XG = n
	goto d5
n0:
	WV = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < WV {
		goto d7
	}
	WW = WV + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = WW
	if WW != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
d7:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+84))
	WX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = WX
	aEX = m.G1
	WY = *(*int32)(unsafe.Add(a, uint32(aEX)+uint32(_consts[63])))
	wq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aEY = *(*int32)(unsafe.Add(a, uint32(wq)+4))
	WZ = *(*int32)(unsafe.Add(a, uint32(aEY)+72))
	if WZ == WX {
		goto n1
	}
	aEZ = m.T0[WZ].(func(*base.Module, int32, int32) int32)(m, wq, WY)
	a = m.M
	bN = aEZ
n2:
	W0 = 1471
	if bN != 0 {
		goto n3
	}
	h2 = 0
	cp = e
	cq = W0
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
	qX = WP
	qY = a1
	qZ = WQ
	q0 = WR
	q1 = WS
	q2 = WT
	q3 = WU
	q4 = 0
	q5 = aH
	q6 = aG
	goto ap
by:
	aEV = m.G1
	aEW = *(*int32)(unsafe.Add(a, uint32(aEV)+uint32(_consts[64])))
	WO = m.Env.PyUnicode_Concat(m, aEW, fK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = WO
	if WO != 0 {
		goto n0
	}
	wp = 0
	WP = 1470
	WQ = wp
	WR = wp
	WS = wp
	WT = fK
	WU = nh
	goto d8
K:
	o3 = 0
	WP = h0
	WQ = o3
	WR = o3
	WS = o3
	WT = o3
	WU = h1
	goto d8
d9:
	Xz = WI
	XA = WJ
	XB = WK
	XC = WL
	XD = WM
	XE = WN
	XF = 0
	XG = aH
	goto d5
ea:
	o2 = 0
	WI = WG
	WJ = o2
	WK = o2
	WL = o2
	WM = o2
	WN = WH
	goto d9
eb:
	WI = WB
	WJ = WC
	WK = WD
	WL = WE
	WM = WF
	WN = 0
	goto d9
ec:
	Wq = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < Wq {
		goto ed
	}
	Wr = Wq + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = Wr
	if Wr != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ed:
	if Wp == 0 {
		goto n4
	}
	aEO = m.G1
	aEP = *(*int32)(unsafe.Add(a, uint32(j)))
	aEQ = *(*int32)(unsafe.Add(a, uint32(aEO)+uint32(_consts[27])))
	Ws = 1
	Wt = Fn2918(m, aEP, aEQ, Ws, Ws)
	a = m.M
	if Wt != 0 {
		goto n5
	}
	h0 = 1480
	h1 = gK
	goto K
ee:
	aJ = p
	aK = Wm
	aL = s
	aM = q
	aN = Wn
	aO = Wo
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
	Wm = a1
	Wn = aH
	Wo = aG
	goto ee
nU:
	aur = m.G1
	aus = *(*int32)(unsafe.Add(a, uint32(aur)+uint32(_consts[65])))
	gL = Fn2776(m, aus)
	a = m.M
	if gL != 0 {
		goto n6
	}
	aI = 1487
	goto f
nW:
	Fn2762(m, o)
	a = m.M
	sd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sd
	atF = m.G1
	atG = *(*int32)(unsafe.Add(a, uint32(atF)+uint32(_consts[56])))
	EP = Fn3008(m, aG, atG)
	a = m.M
	if !(sd <= EP) {
		XH = 1466
		XI = i
		XJ = sd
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
	Fn2762(m, i)
	a = m.M
	ES = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ES
	atI = *(*int32)(unsafe.Add(a, uint32(j)))
	sf = Fn2993(m, a1, atI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sf
	if sf == ES {
		goto d6
	}
	nf = Fn3022(m, D, sf)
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
	atJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	EY = atJ
n8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = EY
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	atK = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = atK
	EZ = m.G1
	atL = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = atL
	sh = 0
	atM = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[43])))
	aH = m.Env.PyObject_VectorcallMethod(m, atM, b+48, int32(-2147483644), sh)
	a = m.M
	atN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2762(m, atN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sh
	if aH != 0 {
		goto n9
	}
	XH = 1468
	XI = a1
	XJ = sh
	goto d4
n7:
	se = *(*int32)(unsafe.Add(a, uint32(ac)))
	ER = *(*int32)(unsafe.Add(a, uint32(se)))
	if 1073741823 < ER {
		a1 = se
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(se))) = ER + 1
	atH = *(*int32)(unsafe.Add(a, uint32(ac)))
	a1 = atH
	goto bA
n9:
	Fn2762(m, n)
	a = m.M
	nh = 0
	atO = m.G1
	atP = *(*int32)(unsafe.Add(a, uint32(atO)+uint32(_consts[56])))
	E0 = Fn3008(m, aH, atP)
	a = m.M
	if !(nh <= E0) {
		i7 = 0
		XK = 1469
		XL = a1
		XM = i7
		XN = i7
		XO = i7
		XP = i7
		XQ = nh
		XR = i7
		XS = aH
		goto d3
	}
	if E0 == 0 {
		goto oa
	}
	si = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	atQ = m.G14
	if si != atQ {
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
	at2 = m.G1
	at3 = *(*int32)(unsafe.Add(a, uint32(at2)+uint32(_consts[56])))
	E2 = Fn3008(m, aG, at3)
	a = m.M
	if sj <= E2 {
		goto oc
	}
	h0 = 1473
	h1 = sj
	goto K
ob:
	atR = m.G12
	if si != atR {
		goto od
	}
	atS = m.G12
	atT = *(*int32)(unsafe.Add(a, uint32(atS)+44))
	atU = m.T0[atT].(func(*base.Module, int32) int32)(m, aH)
	a = m.M
	ni = atU
eh:
	if ni != 0 {
		fK = ni
		goto by
	}
	h0 = 1470
	h1 = nh
	goto K
od:
	atV = m.G34
	if si == atV {
		atW = m.G34
		atX = *(*int32)(unsafe.Add(a, uint32(atW)+44))
		atY = m.T0[atX].(func(*base.Module, int32) int32)(m, aH)
		a = m.M
		ni = atY
		goto eh
	}
	atZ = m.G1
	at0 = *(*int32)(unsafe.Add(a, uint32(atZ)+uint32(_consts[67])))
	at1 = m.Env.PyObject_Format(m, aH, at0)
	a = m.M
	ni = at1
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
	WG = 1475
	WH = sj
	goto ea
oe:
	sv = *(*int32)(unsafe.Add(a, uint32(ac)))
	Fr = *(*int32)(unsafe.Add(a, uint32(sv)))
	if 1073741823 < Fr {
		Fs = sv
		goto oh
	}
	*(*int32)(unsafe.Add(a, uint32(sv))) = Fr + 1
	auq = *(*int32)(unsafe.Add(a, uint32(ac)))
	Fs = auq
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
	at4 = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(at4)+uint32(_consts[62])))
	E6 = *(*int32)(unsafe.Add(a, uint32(sm)))
	if 1073741823 < E6 {
		sn = sl
		E7 = sm
		goto oi
	}
	*(*int32)(unsafe.Add(a, uint32(sm))) = E6 + 1
	at5 = m.G1
	at6 = *(*int32)(unsafe.Add(a, uint32(at5)+uint32(_consts[62])))
	at7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	sn = at7
	E7 = at6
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
	at8 = *(*int32)(unsafe.Add(a, uint32(j)))
	at9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	sp = at9
	E9 = at8
oj:
	*(*int32)(unsafe.Add(a, uint32(sp)+20)) = E9
	nj = Fn2832(m, B, sp, 0)
	a = m.M
	if nj == 0 {
		nk = 0
		WB = 1475
		WC = nk
		WD = nk
		WE = nk
		WF = nk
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
	aua = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Ff = aua
ok:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ff
	Fg = m.G1
	aub = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aub
	sr = 0
	auc = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[42])))
	nm = m.Env.PyObject_VectorcallMethod(m, auc, b+48, int32(-2147483646), sr)
	a = m.M
	aud = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2762(m, aud)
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
	aue = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(aue)+uint32(_consts[8])))
	Fj = *(*int32)(unsafe.Add(a, uint32(ss)))
	if 1073741823 < Fj {
		Fk = ss
		goto ol
	}
	*(*int32)(unsafe.Add(a, uint32(ss))) = Fj + 1
	auf = m.G1
	aug = *(*int32)(unsafe.Add(a, uint32(auf)+uint32(_consts[8])))
	Fk = aug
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
	auh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fo = auh
om:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Fo
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	aui = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aui
	Fp = m.G1
	auj = *(*int32)(unsafe.Add(a, uint32(Fp)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = auj
	gK = 0
	auk = *(*int32)(unsafe.Add(a, uint32(Fp)+uint32(_consts[47])))
	b2 = m.Env.PyObject_VectorcallMethod(m, auk, b+48, int32(-2147483644), gK)
	a = m.M
	aul = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2762(m, aul)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gK
	if b2 == 0 {
		WG = 1478
		WH = gK
		goto ea
	}
	aum = m.G9
	if b2 == aum {
		goto en
	}
	aun = m.G10
	if b2 == aun {
		goto en
	}
	auo = m.G5
	if b2 != auo {
		goto on
	}
en:
	aup = m.G9
	Wp = base.B2i32(b2 == aup)
	goto ec
on:
	Fq = m.Env.PyObject_IsTrue(m, b2)
	a = m.M
	if 0 <= Fq {
		Wp = Fq
		goto ec
	}
	su = 0
	WB = 1478
	WC = su
	WD = su
	WE = su
	WF = b2
	goto eb
n6:
	Fv = Fn2976(m, f, gL)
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
	aut = m.G1
	auu = *(*int32)(unsafe.Add(a, uint32(aut)+uint32(_consts[32])))
	gM = Fn2776(m, auu)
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
	auS = m.G1
	auT = *(*int32)(unsafe.Add(a, uint32(auS)+uint32(_consts[55])))
	sF = Fn2776(m, auT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sF
	Gd = 1499
	if sF == 0 {
		wn = Gd
		goto bB
	}
	Ge = Fn2976(m, f, sF)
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
	auU = m.G1
	auV = *(*int32)(unsafe.Add(a, uint32(auU)+uint32(_consts[32])))
	sH = Fn2776(m, auV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sH
	if sH != 0 {
		goto or
	}
	aI = 1503
	goto f
op:
	Fz = Fn3002(m, e, gM)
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
	auv = m.G1
	no = m.Env.PyObject_Repr(m, e)
	a = m.M
	if no == 0 {
		goto ep
	}
	auw = *(*int32)(unsafe.Add(a, uint32(auv)+uint32(_consts[67])))
	aux = *(*int32)(unsafe.Add(a, uint32(no)+4))
	auy = m.G14
	if aux == auy {
		dr = no
		goto ot
	}
	FC = Fn2941(m, no, auw)
	a = m.M
	if FC == 0 {
		goto ep
	}
	dr = FC
ot:
	FD = m.G1
	auz = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = auz
	auA = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = auA
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dr
	auB = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	FE = *(*int32)(unsafe.Add(a, uint32(dr)+16))
	FF = Fn2942(m, b+48, 3, auB+51, FE<<25>>31+int32(uint32(FE)>>2)&7)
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
	auQ = m.G1
	auR = *(*int32)(unsafe.Add(a, uint32(auQ)+uint32(_consts[40])))
	jc = Fn2776(m, auR)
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
	auC = m.G1
	FJ = *(*int32)(unsafe.Add(a, uint32(auC)+uint32(_consts[63])))
	sA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	auD = *(*int32)(unsafe.Add(a, uint32(sA)+4))
	FK = *(*int32)(unsafe.Add(a, uint32(auD)+72))
	if FK == FI {
		goto ow
	}
	auE = m.T0[FK].(func(*base.Module, int32, int32) int32)(m, sA, FJ)
	a = m.M
	bF = auE
ox:
	FL = 1491
	if bF != 0 {
		goto oy
	}
	i9 = 0
	aoU = e
	aoV = FL
	aoW = i9
	aoX = i9
	aoY = i9
	aoZ = i9
	ao0 = i9
	ao1 = b3
	ao2 = g
	goto lH
ow:
	auF = m.Env.PyObject_GetAttr(m, sA, FJ)
	a = m.M
	bF = auF
	goto ox
oy:
	FM = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < FM {
		goto oz
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = FM + 1
oz:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b3
	auG = m.G1
	auH = *(*int32)(unsafe.Add(a, uint32(auG)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bF
	FN = m.Env.PyObject_VectorcallMethod(m, auH, b+36, int32(-2147483646), int32(0))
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
	auI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ja = auI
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
	auJ = m.G1
	auK = *(*int32)(unsafe.Add(a, uint32(auJ)+uint32(_consts[35])))
	ds = Fn2776(m, auK)
	a = m.M
	if ds == FU {
		k7 = gN
		k8 = b3
		goto aa
	}
	auL = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	auM = m.G23
	if auL == auM {
		goto oC
	}
	np = 0
	FZ = -2147483647
	gO = ds
	F0 = dm
oD:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = np
	auN = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = auN
	auO = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(auO)+uint32(_consts[36])))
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
	auP = m.Env.PyObject_Vectorcall(m, gO, F0, FZ, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = auP
	Fn2762(m, np)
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
	Fn2831(m, F6, jb, jb)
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
	Wl = 0
	lJ = e
	lK = Wf
	lL = i
	lM = Wg
	lN = Wh
	lO = Wi
	lP = Wl
	lQ = Wl
	lR = Wj
	lS = n
	lT = o
	lU = Wk
	lV = g
	goto V
eA:
	VT = 1505
	if c0 != 0 {
		goto oI
	}
	hY = 0
	cp = e
	cq = VT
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
	aEC = m.Env.PyObject_GetAttr(m, wg, VR)
	a = m.M
	c0 = aEC
	goto eA
eB:
	a7 = 1504
	a8 = sI
	goto i
eC:
	VM = m.G1
	aEw = *(*int32)(unsafe.Add(a, uint32(VM)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aEw
	aEx = *(*int32)(unsafe.Add(a, uint32(VM)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aEx
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oV
	aEy = *(*int32)(unsafe.Add(a, uint32(oV)+8))
	VN = *(*int32)(unsafe.Add(a, uint32(oV)+16))
	ce = Fn2942(m, b+48, 3, aEy+42, VN<<25>>31+int32(uint32(VN)>>2)&7)
	a = m.M
	if ce == 0 {
		goto eB
	}
	wf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	VO = *(*int32)(unsafe.Add(a, uint32(wf)))
	if 1073741823 < VO {
		goto eD
	}
	VP = VO + -1
	*(*int32)(unsafe.Add(a, uint32(wf))) = VP
	if VP != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, wf)
	a = m.M
eD:
	VQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = VQ
	aEz = m.G1
	VR = *(*int32)(unsafe.Add(a, uint32(aEz)+uint32(_consts[63])))
	wg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aEA = *(*int32)(unsafe.Add(a, uint32(wg)+4))
	VS = *(*int32)(unsafe.Add(a, uint32(aEA)+72))
	if VS == VQ {
		goto oJ
	}
	aEB = m.T0[VS].(func(*base.Module, int32, int32) int32)(m, wg, VR)
	a = m.M
	c0 = aEB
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
	aX = Hx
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
	aX = HI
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
	aW = HR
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
	K = VK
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
	R = VL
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
	UG = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < UG {
		goto eH
	}
	UH = UG + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = UH
	if UH != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
eH:
	if UF == 0 {
		goto eI
	}
	aDO = m.G1
	aDP = *(*int32)(unsafe.Add(a, uint32(aDO)+uint32(_consts[33])))
	hX = Fn2776(m, aDP)
	a = m.M
	if hX == 0 {
		aI = jj
		goto f
	}
	UI = Fn2976(m, e, hX)
	a = m.M
	if 0 <= UI {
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
	IP = 1571
	axf = m.G1
	axg = *(*int32)(unsafe.Add(a, uint32(axf)+uint32(_consts[72])))
	g1 = Fn2776(m, axg)
	a = m.M
	if g1 == 0 {
		v7 = IP
		goto bI
	}
	IQ = Fn2976(m, f, g1)
	a = m.M
	if 0 <= IQ {
		goto oM
	}
	tt = 0
	q7 = e
	q8 = IP
	q9 = tt
	ra = tt
	rb = tt
	rc = g1
	rd = g
	goto ao
oN:
	Ic = Fn3024(m, h, gX, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ic
	if Ic != 0 {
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
	avc = m.G1
	avd = *(*int32)(unsafe.Add(a, uint32(avc)+uint32(_consts[73])))
	gP = Fn2776(m, avd)
	a = m.M
	if gP != 0 {
		goto oP
	}
	aI = 1514
	goto f
or:
	sI = 0
	Gi = Fn3002(m, e, sH)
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
	auW = m.G1
	jd = m.Env.PyObject_Repr(m, e)
	a = m.M
	if jd != 0 {
		goto oR
	}
	nq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nq
	ajW = 1504
	ajX = nq
	ajY = nq
	ajZ = nq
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
	au0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Gn = au0
oS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Gn
	Go = m.G1
	au1 = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au1
	ns = 0
	au2 = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[42])))
	nt = m.Env.PyObject_VectorcallMethod(m, au2, b+48, int32(-2147483646), ns)
	a = m.M
	au3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2762(m, au3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ns
	if nt != 0 {
		goto oT
	}
	a7 = 1508
	a8 = ns
	goto i
oR:
	auX = *(*int32)(unsafe.Add(a, uint32(auW)+uint32(_consts[67])))
	auY = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	auZ = m.G14
	if auY == auZ {
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = jd
		oV = jd
		goto eC
	}
	sK = Fn2941(m, jd, auX)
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
	au4 = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(au4)+uint32(_consts[39])))
	Gr = *(*int32)(unsafe.Add(a, uint32(sL)))
	if 1073741823 < Gr {
		sM = sL
		goto oU
	}
	*(*int32)(unsafe.Add(a, uint32(sL))) = Gr + 1
	au5 = m.G1
	au6 = *(*int32)(unsafe.Add(a, uint32(au5)+uint32(_consts[39])))
	sM = au6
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
	au7 = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(au7)+uint32(_consts[8])))
	Gu = *(*int32)(unsafe.Add(a, uint32(sN)))
	if 1073741823 < Gu {
		sO = sN
		goto oV
	}
	*(*int32)(unsafe.Add(a, uint32(sN))) = Gu + 1
	au8 = m.G1
	au9 = *(*int32)(unsafe.Add(a, uint32(au8)+uint32(_consts[8])))
	sO = au9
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
	ava = m.G1
	avb = *(*int32)(unsafe.Add(a, uint32(ava)+uint32(_consts[73])))
	Gx = Fn2776(m, avb)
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
	GA = Fn2976(m, f, gP)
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
	ave = m.G1
	avf = *(*int32)(unsafe.Add(a, uint32(ave)+uint32(_consts[39])))
	GD = Fn2945(m, d, avf, 2)
	a = m.M
	if GD < 0 {
		goto eE
	}
	if GD == 0 {
		goto eO
	}
	avg = m.G1
	avh = *(*int32)(unsafe.Add(a, uint32(avg)+uint32(_consts[33])))
	gQ = Fn2776(m, avh)
	a = m.M
	if gQ == 0 {
		goto eE
	}
	GE = Fn3002(m, e, gQ)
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
	avy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	GW = Fn2988(m, d, avy)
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
	avi = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(avi)+uint32(_consts[51])))
	sR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	avj = *(*int32)(unsafe.Add(a, uint32(sR)+4))
	GI = *(*int32)(unsafe.Add(a, uint32(avj)+72))
	if GI == 0 {
		goto oY
	}
	avk = m.T0[GI].(func(*base.Module, int32, int32) int32)(m, sR, GH)
	a = m.M
	eY = avk
oZ:
	GJ = 1518
	if eY == 0 {
		wn = GJ
		goto bB
	}
	avm = m.G1
	avn = *(*int32)(unsafe.Add(a, uint32(avm)+uint32(_consts[74])))
	avo = *(*int32)(unsafe.Add(a, uint32(j)))
	avp = m.Env.PyObject_SetItem(m, eY, avn, avo)
	a = m.M
	if 0 <= avp {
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
	avl = m.Env.PyObject_GetAttr(m, sR, GH)
	a = m.M
	eY = avl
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
	avq = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(avq)+uint32(_consts[8])))
	GM = *(*int32)(unsafe.Add(a, uint32(sT)))
	if 1073741823 < GM {
		gR = sT
		goto o1
	}
	*(*int32)(unsafe.Add(a, uint32(sT))) = GM + 1
	avr = m.G1
	avs = *(*int32)(unsafe.Add(a, uint32(avr)+uint32(_consts[8])))
	gR = avs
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
	avt = m.G1
	avu = *(*int32)(unsafe.Add(a, uint32(avt)+uint32(_consts[72])))
	je = Fn2776(m, avu)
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
	avv = m.G1
	avw = *(*int32)(unsafe.Add(a, uint32(j)))
	avx = *(*int32)(unsafe.Add(a, uint32(avv)+uint32(_consts[27])))
	GS = 1
	GT = Fn3007(m, avw, avx, GS, GS)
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
	avz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gS = Fn2783(m, avz, d)
	a = m.M
	if gS != 0 {
		goto o3
	}
	gY = 1523
	gZ = sV
	goto L
o2:
	ny = 0
	avY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Hp = Fn3023(m, d, avY)
	a = m.M
	if ny <= Hp {
		goto o4
	}
	a7 = 1531
	a8 = ny
	goto i
o3:
	GX = Fn2976(m, gS, e)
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
	avA = m.G1
	avB = *(*int32)(unsafe.Add(a, uint32(avA)+uint32(_consts[27])))
	G2 = 1
	nu = Fn2918(m, d, avB, G2, G2)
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
	avC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	G7 = avC
o7:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G7
	avD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = avD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	sX = m.G1
	avE = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = avE
	avF = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = avF
	nw = 0
	avG = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[42])))
	nx = m.Env.PyObject_VectorcallMethod(m, avG, b+48, int32(-2147483643), nw)
	a = m.M
	avH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2762(m, avH)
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
	Ha = G8 + -1
	*(*int32)(unsafe.Add(a, uint32(nx))) = Ha
	if Ha != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, nx)
	a = m.M
eU:
	avI = m.G1
	Hb = *(*int32)(unsafe.Add(a, uint32(avI)+uint32(_consts[51])))
	sY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	avJ = *(*int32)(unsafe.Add(a, uint32(sY)+4))
	Hc = *(*int32)(unsafe.Add(a, uint32(avJ)+72))
	if Hc == 0 {
		goto o9
	}
	avK = m.T0[Hc].(func(*base.Module, int32, int32) int32)(m, sY, Hb)
	a = m.M
	eZ = avK
pa:
	if eZ != 0 {
		goto pb
	}
	gY = 1527
	gZ = nw
	goto L
o9:
	avL = m.Env.PyObject_GetAttr(m, sY, Hb)
	a = m.M
	eZ = avL
	goto pa
pb:
	avM = m.G1
	avN = *(*int32)(unsafe.Add(a, uint32(avM)+uint32(_consts[74])))
	avO = *(*int32)(unsafe.Add(a, uint32(j)))
	avP = m.Env.PyObject_SetItem(m, eZ, avN, avO)
	a = m.M
	if !(0 <= avP) {
		sZ = 0
		aA = 1527
		aB = sZ
		aC = sZ
		aD = sZ
		aE = eZ
		goto e
	}
	Hd = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < Hd {
		goto eV
	}
	He = Hd + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = He
	if He != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
eV:
	avQ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(avQ)+uint32(_consts[8])))
	Hf = *(*int32)(unsafe.Add(a, uint32(s0)))
	if 1073741823 < Hf {
		gT = s0
		goto pc
	}
	*(*int32)(unsafe.Add(a, uint32(s0))) = Hf + 1
	avR = m.G1
	avS = *(*int32)(unsafe.Add(a, uint32(avR)+uint32(_consts[8])))
	gT = avS
pc:
	Hg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Hg {
		goto eW
	}
	Hh = Hg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Hh
	if Hh != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
eW:
	Hi = 0
	avT = m.G1
	avU = *(*int32)(unsafe.Add(a, uint32(avT)+uint32(_consts[72])))
	jf = Fn2776(m, avU)
	a = m.M
	if jf == 0 {
		wc = 1529
		wd = Hi
		we = gT
		goto bD
	}
	Hj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Hj {
		goto eX
	}
	Hk = Hj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Hk
	if Hk != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
eX:
	avV = m.G1
	avW = *(*int32)(unsafe.Add(a, uint32(j)))
	avX = *(*int32)(unsafe.Add(a, uint32(avV)+uint32(_consts[27])))
	Hl = 1
	Hm = Fn3007(m, avW, avX, Hl, Hl)
	a = m.M
	if Hm == 0 {
		v8 = 1530
		v9 = Hi
		wa = jf
		wb = gT
		goto bE
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Hm
	Hn = *(*int32)(unsafe.Add(a, uint32(s1)))
	if 1073741823 < Hn {
		a9 = i
		ba = k
		bb = l
		bc = jf
		bd = gT
		goto h
	}
	Ho = Hn + -1
	*(*int32)(unsafe.Add(a, uint32(s1))) = Ho
	if Ho != 0 {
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
	if Hp == 0 {
		goto pd
	}
	avZ = m.G1
	av0 = *(*int32)(unsafe.Add(a, uint32(avZ)+uint32(_consts[31])))
	gU = Fn2776(m, av0)
	a = m.M
	if gU != 0 {
		goto pe
	}
	gY = 1532
	gZ = ny
	goto L
pd:
	jh = 1549
	awG = m.G1
	awH = *(*int32)(unsafe.Add(a, uint32(awG)+uint32(_consts[75])))
	gX = Fn2776(m, awH)
	a = m.M
	if gX != 0 {
		goto oN
	}
	gY = jh
	gZ = ny
	goto L
pe:
	Hq = Fn2976(m, e, gU)
	a = m.M
	if !(0 <= Hq) {
		s2 = 0
		aA = 1532
		aB = s2
		aC = s2
		aD = s2
		aE = gU
		goto e
	}
	Hr = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < Hr {
		goto eY
	}
	Hs = Hr + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = Hs
	if Hs != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
eY:
	if Hq == 0 {
		goto pf
	}
	Ht = 0
	av1 = m.G1
	av2 = *(*int32)(unsafe.Add(a, uint32(av1)+uint32(_consts[75])))
	s3 = Fn2776(m, av2)
	a = m.M
	if s3 != 0 {
		goto pg
	}
	a7 = 1533
	a8 = Ht
	goto i
pf:
	HA = 1535
	av5 = m.G1
	av6 = *(*int32)(unsafe.Add(a, uint32(av5)+uint32(_consts[33])))
	gV = Fn2776(m, av6)
	a = m.M
	if gV == 0 {
		wn = HA
		goto bB
	}
	HB = Fn2976(m, e, gV)
	a = m.M
	if 0 <= HB {
		goto ph
	}
	s4 = 0
	aA = HA
	aB = s4
	aC = s4
	aD = s4
	aE = gV
	goto e
pg:
	Hu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Hu {
		goto eZ
	}
	Hv = Hu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Hv
	if Hv != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
eZ:
	av3 = m.G1
	av4 = *(*int32)(unsafe.Add(a, uint32(av3)+uint32(_consts[27])))
	Hw = 1
	Hx = Fn2918(m, d, av4, Hw, Hw)
	a = m.M
	if Hx == 0 {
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
		A = Ht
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
	Hy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Hy {
		goto bF
	}
	Hz = Hy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Hz
	if Hz != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto bF
ph:
	HC = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < HC {
		goto e0
	}
	HD = HC + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = HD
	if HD != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
e0:
	if HB == 0 {
		goto pi
	}
	HE = 0
	av7 = m.G1
	av8 = *(*int32)(unsafe.Add(a, uint32(av7)+uint32(_consts[76])))
	s5 = Fn2776(m, av8)
	a = m.M
	if s5 != 0 {
		goto pj
	}
	a7 = 1536
	a8 = HE
	goto i
pi:
	nz = 0
	awb = m.G1
	awc = *(*int32)(unsafe.Add(a, uint32(awb)+uint32(_consts[77])))
	HL = m.Env.PySequence_Contains(m, awc, e)
	a = m.M
	if nz <= HL {
		goto pk
	}
	a7 = 1538
	a8 = nz
	goto i
pj:
	HF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < HF {
		goto e1
	}
	HG = HF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = HG
	if HG != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e1:
	av9 = m.G1
	awa = *(*int32)(unsafe.Add(a, uint32(av9)+uint32(_consts[27])))
	HH = 1
	HI = Fn2918(m, d, awa, HH, HH)
	a = m.M
	if HI == 0 {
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
		A = HE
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
	HJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < HJ {
		goto bG
	}
	HK = HJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = HK
	if HK != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto bG
pk:
	if HL != 1 {
		goto pl
	}
	awd = m.G1
	awe = *(*int32)(unsafe.Add(a, uint32(awd)+uint32(_consts[75])))
	s6 = Fn2776(m, awe)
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
	HU = *(*int32)(unsafe.Add(a, uint32(nA)))
	if 1073741823 < HU {
		HV = nA
		goto pn
	}
	*(*int32)(unsafe.Add(a, uint32(nA))) = HU + 1
	awk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	HV = awk
pn:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HV
	awl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = awl
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	s9 = m.G1
	awm = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = awm
	awn = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = awn
	nB = 0
	awo = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[42])))
	nC = m.Env.PyObject_VectorcallMethod(m, awo, b+48, int32(-2147483643), nB)
	a = m.M
	awp = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2762(m, awp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nB
	if nC != 0 {
		goto po
	}
	a7 = 1543
	a8 = nB
	goto i
pm:
	HM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < HM {
		goto e2
	}
	HN = HM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = HN
	if HN != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e2:
	awf = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(awf)+uint32(_consts[8])))
	HO = *(*int32)(unsafe.Add(a, uint32(s7)))
	if 1073741823 < HO {
		s8 = s7
		goto pp
	}
	*(*int32)(unsafe.Add(a, uint32(s7))) = HO + 1
	awg = m.G1
	awh = *(*int32)(unsafe.Add(a, uint32(awg)+uint32(_consts[8])))
	s8 = awh
pp:
	HP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < HP {
		goto e3
	}
	HQ = HP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = HQ
	if HQ != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e3:
	awi = m.G1
	awj = *(*int32)(unsafe.Add(a, uint32(awi)+uint32(_consts[37])))
	HR = Fn2776(m, awj)
	a = m.M
	if HR == 0 {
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
	HS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < HS {
		goto bH
	}
	HT = HS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = HT
	if HT != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto bH
po:
	HW = *(*int32)(unsafe.Add(a, uint32(nC)))
	if 1073741823 < HW {
		goto e4
	}
	HX = HW + -1
	*(*int32)(unsafe.Add(a, uint32(nC))) = HX
	if HX != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, nC)
	a = m.M
e4:
	awq = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(awq)+uint32(_consts[51])))
	ta = *(*int32)(unsafe.Add(a, uint32(c)+32))
	awr = *(*int32)(unsafe.Add(a, uint32(ta)+4))
	HZ = *(*int32)(unsafe.Add(a, uint32(awr)+72))
	if HZ == 0 {
		goto pq
	}
	aws = m.T0[HZ].(func(*base.Module, int32, int32) int32)(m, ta, HY)
	a = m.M
	e0 = aws
pr:
	if e0 != 0 {
		goto ps
	}
	gY = 1544
	gZ = nB
	goto L
pq:
	awt = m.Env.PyObject_GetAttr(m, ta, HY)
	a = m.M
	e0 = awt
	goto pr
ps:
	awu = m.G1
	awv = *(*int32)(unsafe.Add(a, uint32(awu)+uint32(_consts[74])))
	aww = *(*int32)(unsafe.Add(a, uint32(j)))
	awx = m.Env.PyObject_SetItem(m, e0, awv, aww)
	a = m.M
	if !(0 <= awx) {
		tb = 0
		aA = 1544
		aB = tb
		aC = tb
		aD = tb
		aE = e0
		goto e
	}
	H0 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < H0 {
		goto e5
	}
	H1 = H0 + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = H1
	if H1 != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
e5:
	awy = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(awy)+uint32(_consts[8])))
	H2 = *(*int32)(unsafe.Add(a, uint32(tc)))
	if 1073741823 < H2 {
		gW = tc
		goto pt
	}
	*(*int32)(unsafe.Add(a, uint32(tc))) = H2 + 1
	awz = m.G1
	awA = *(*int32)(unsafe.Add(a, uint32(awz)+uint32(_consts[8])))
	gW = awA
pt:
	H3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H3 {
		goto e6
	}
	H4 = H3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H4
	if H4 != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e6:
	H5 = 0
	awB = m.G1
	awC = *(*int32)(unsafe.Add(a, uint32(awB)+uint32(_consts[72])))
	jg = Fn2776(m, awC)
	a = m.M
	if jg == 0 {
		wc = 1546
		wd = H5
		we = gW
		goto bD
	}
	H6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H6 {
		goto e7
	}
	H7 = H6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H7
	if H7 != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e7:
	awD = m.G1
	awE = *(*int32)(unsafe.Add(a, uint32(j)))
	awF = *(*int32)(unsafe.Add(a, uint32(awD)+uint32(_consts[27])))
	H8 = 1
	H9 = Fn3007(m, awE, awF, H8, H8)
	a = m.M
	if H9 == 0 {
		v8 = 1547
		v9 = H5
		wa = jg
		wb = gW
		goto bE
	}
	td = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = H9
	Ia = *(*int32)(unsafe.Add(a, uint32(td)))
	if 1073741823 < Ia {
		a9 = i
		ba = k
		bb = l
		bc = jg
		bd = gW
		goto h
	}
	Ib = Ia + -1
	*(*int32)(unsafe.Add(a, uint32(td))) = Ib
	if Ib != 0 {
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
	Id = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < Id {
		goto e8
	}
	Ie = Id + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = Ie
	if Ie != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
e8:
	awI = m.G9
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if awI == g0 {
		goto e9
	}
	awJ = m.G10
	if g0 == awJ {
		goto e9
	}
	awK = m.G5
	if g0 != awK {
		goto pu
	}
e9:
	awL = m.G9
	nD = g0
	Ig = base.B2i32(g0 != awL)
pv:
	Ih = *(*int32)(unsafe.Add(a, uint32(nD)))
	if 1073741823 < Ih {
		goto fa
	}
	Ii = Ih + -1
	*(*int32)(unsafe.Add(a, uint32(nD))) = Ii
	if Ii != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, nD)
	a = m.M
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if Ig != 0 {
		goto fb
	}
	awN = m.G1
	awO = *(*int32)(unsafe.Add(a, uint32(awN)+uint32(_consts[32])))
	tf = Fn2776(m, awO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tf
	if tf == 0 {
		v7 = jh
		goto bI
	}
	Ij = Fn2976(m, e, tf)
	a = m.M
	if Ij < 0 {
		aI = jh
		goto f
	}
	tg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Ik = *(*int32)(unsafe.Add(a, uint32(tg)))
	if 1073741823 < Ik {
		goto fc
	}
	Il = Ik + -1
	*(*int32)(unsafe.Add(a, uint32(tg))) = Il
	if Il != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, tg)
	a = m.M
fc:
	Im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Im
	if Ij == Im {
		goto fb
	}
	awP = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(awP)+uint32(_consts[8])))
	In = *(*int32)(unsafe.Add(a, uint32(th)))
	if 1073741823 < In {
		nE = th
		goto pw
	}
	*(*int32)(unsafe.Add(a, uint32(th))) = In + 1
	awQ = m.G1
	awR = *(*int32)(unsafe.Add(a, uint32(awQ)+uint32(_consts[8])))
	nE = awR
pw:
	Io = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Io {
		goto fd
	}
	Ip = Io + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Ip
	if Ip != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
fd:
	nF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Iq = *(*int32)(unsafe.Add(a, uint32(nF)))
	if 1073741823 < Iq {
		goto px
	}
	*(*int32)(unsafe.Add(a, uint32(nF))) = Iq + 1
px:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nF
	Ir = m.G1
	awS = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = awS
	Is = 0
	awT = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[42])))
	awU = m.Env.PyObject_VectorcallMethod(m, awT, b+48, int32(-2147483646), Is)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = awU
	Fn2762(m, nF)
	a = m.M
	nG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if nG != 0 {
		goto py
	}
	VK = 1551
	VL = Is
	goto eF
pu:
	If = m.Env.PyObject_IsTrue(m, g0)
	a = m.M
	if If < 0 {
		aI = jh
		goto f
	}
	awM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	nD = awM
	Ig = base.B2i32(If == 0)
	goto pv
fb:
	aw9 = m.G1
	axa = *(*int32)(unsafe.Add(a, uint32(aw9)+uint32(_consts[76])))
	tq = Fn2776(m, axa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tq
	jj = 1557
	if tq == 0 {
		v7 = jj
		goto bI
	}
	IL = 0
	b4 = Fn3024(m, h, tq, IL)
	a = m.M
	if b4 == IL {
		aI = jj
		goto f
	}
	tr = *(*int32)(unsafe.Add(a, uint32(b)+84))
	IM = *(*int32)(unsafe.Add(a, uint32(tr)))
	if 1073741823 < IM {
		goto fe
	}
	IN = IM + -1
	*(*int32)(unsafe.Add(a, uint32(tr))) = IN
	if IN != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, tr)
	a = m.M
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	axb = m.G9
	if b4 == axb {
		goto ff
	}
	axc = m.G10
	if b4 == axc {
		goto ff
	}
	axd = m.G5
	if b4 != axd {
		goto pz
	}
ff:
	axe = m.G9
	UF = base.B2i32(b4 == axe)
	goto eG
py:
	It = *(*int32)(unsafe.Add(a, uint32(nG)))
	if 1073741823 < It {
		goto fg
	}
	Iu = It + -1
	*(*int32)(unsafe.Add(a, uint32(nG))) = Iu
	if Iu != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, nG)
	a = m.M
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	nH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Iv = *(*int32)(unsafe.Add(a, uint32(nH)))
	if 1073741823 < Iv {
		goto pA
	}
	*(*int32)(unsafe.Add(a, uint32(nH))) = Iv + 1
pA:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nH
	Iw = m.G1
	awV = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = awV
	ti = 0
	awW = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[42])))
	awX = m.Env.PyObject_VectorcallMethod(m, awW, b+48, int32(-2147483646), ti)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = awX
	Fn2762(m, nH)
	a = m.M
	nI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if nI == 0 {
		VK = 1552
		VL = ti
		goto eF
	}
	Ix = *(*int32)(unsafe.Add(a, uint32(nI)))
	if 1073741823 < Ix {
		goto fh
	}
	Iy = Ix + -1
	*(*int32)(unsafe.Add(a, uint32(nI))) = Iy
	if Iy != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, nI)
	a = m.M
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	awY = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(awY)+uint32(_consts[8])))
	Iz = *(*int32)(unsafe.Add(a, uint32(tj)))
	if 1073741823 < Iz {
		tk = tj
		goto pB
	}
	*(*int32)(unsafe.Add(a, uint32(tj))) = Iz + 1
	awZ = m.G1
	aw0 = *(*int32)(unsafe.Add(a, uint32(awZ)+uint32(_consts[8])))
	tk = aw0
pB:
	IA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < IA {
		goto fi
	}
	IB = IA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = IB
	if IB != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
fi:
	aw1 = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(aw1)+uint32(_consts[8])))
	IC = *(*int32)(unsafe.Add(a, uint32(tl)))
	if 1073741823 < IC {
		ID = tl
		goto pC
	}
	*(*int32)(unsafe.Add(a, uint32(tl))) = IC + 1
	aw2 = m.G1
	aw3 = *(*int32)(unsafe.Add(a, uint32(aw2)+uint32(_consts[8])))
	ID = aw3
pC:
	tm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ID
	IE = *(*int32)(unsafe.Add(a, uint32(tm)))
	if 1073741823 < IE {
		goto fj
	}
	IF = IE + -1
	*(*int32)(unsafe.Add(a, uint32(tm))) = IF
	if IF != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, tm)
	a = m.M
fj:
	aw4 = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(aw4)+uint32(_consts[8])))
	IG = *(*int32)(unsafe.Add(a, uint32(tn)))
	if 1073741823 < IG {
		to = tn
		goto pD
	}
	*(*int32)(unsafe.Add(a, uint32(tn))) = IG + 1
	aw5 = m.G1
	aw6 = *(*int32)(unsafe.Add(a, uint32(aw5)+uint32(_consts[8])))
	to = aw6
pD:
	IH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < IH {
		goto fk
	}
	II = IH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = II
	if II != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
fk:
	aw7 = m.G1
	aw8 = *(*int32)(unsafe.Add(a, uint32(aw7)+uint32(_consts[40])))
	tp = Fn2776(m, aw8)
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
	IJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < IJ {
		goto fl
	}
	IK = IJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = IK
	if IK != 0 {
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
	IO = m.Env.PyObject_IsTrue(m, b4)
	a = m.M
	if 0 <= IO {
		UF = IO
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
	IR = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < IR {
		goto fm
	}
	IS = IR + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = IS
	if IS != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
fm:
	if IQ == 0 {
		goto pE
	}
	IT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < IT {
		goto pF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = IT + 1
pF:
	Fn2762(m, s)
	a = m.M
	tu = 0
	axh = m.G1
	axi = *(*int32)(unsafe.Add(a, uint32(axh)+uint32(_consts[8])))
	IU = Fn2945(m, d, axi, tu)
	a = m.M
	if tu <= IU {
		goto pG
	}
	UD = 1582
	UE = tu
pH:
	hW = 0
	gs = e
	gt = UD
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
	gF = UE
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
	K = Ut
	L = i
	v = Uu
	w = Uv
	x = Uw
	y = Ux
	z = Uy
	A = Uz
	N = d
	O = q
	P = n
	Q = o
	R = UA
	S = UB
	T = k
	U = l
	V = UC
	W = a4
	X = 0
	Y = g
	Z = B
	aa = D
	ab = h
	goto a
fo:
	fD = 0
	Ut = Ur
	Uu = fD
	Uv = fD
	Uw = fD
	Ux = fD
	Uy = fD
	Uz = fD
	UA = Us
	UB = fD
	UC = t
	goto fn
fp:
	gd = r
	ge = Uj
	gf = Uk
	gg = Ul
	gh = Um
	gi = Un
	gj = Uo
	gk = Up
	gl = d
	gm = Uq
	gn = 0
	gp = bC
	gq = a5
	gr = bB
	goto w
fq:
	hV = 0
	Uj = Uh
	Uk = hV
	Ul = hV
	Um = hV
	Un = hV
	Uo = hV
	Up = hV
	Uq = Ui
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
	Ug = 0
	gd = T8
	ge = T9
	gf = Ua
	gg = Ub
	gh = Uc
	gi = Ud
	gj = Ue
	gk = Uf
	gl = d
	gm = Ug
	gn = Ug
	gp = bC
	gq = a5
	gr = bB
	goto w
bK:
	T7 = 0
	T8 = vA
	T9 = vB
	Ua = vC
	Ub = vD
	Uc = vE
	Ud = vF
	Ue = T7
	Uf = T7
	goto fr
fs:
	vA = T2
	vB = T3
	vC = T4
	vD = T5
	vE = T6
	vF = 0
	goto bK
ft:
	T2 = TX
	T3 = TY
	T4 = TZ
	T5 = T1
	T6 = 0
	goto fs
fu:
	TX = TU
	TY = TV
	TZ = TW
	T1 = 0
	goto ft
af:
	vy = *(*int32)(unsafe.Add(a, uint32(ac)))
	TQ = *(*int32)(unsafe.Add(a, uint32(vy)))
	if 1073741823 < TQ {
		TR = vy
		goto pI
	}
	*(*int32)(unsafe.Add(a, uint32(vy))) = TQ + 1
	aDN = *(*int32)(unsafe.Add(a, uint32(ac)))
	TR = aDN
pI:
	vz = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = TR
	TS = *(*int32)(unsafe.Add(a, uint32(vz)))
	if 1073741823 < TS {
		goto fv
	}
	TT = TS + -1
	*(*int32)(unsafe.Add(a, uint32(vz))) = TT
	if TT != 0 {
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
	TM = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < TM {
		goto fx
	}
	TN = TM + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = TN
	if TN != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
fx:
	if TL == 0 {
		jZ = d
		goto af
	}
	aDM = *(*int32)(unsafe.Add(a, uint32(ac)))
	oM = Fn2993(m, aDM, b9)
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
	gn = P9
	gp = bC
	gq = a5
	gr = bB
	goto w
pK:
	if PJ == 0 {
		goto pL
	}
	aBT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ho = Fn2783(m, aBT, ad)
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
	PK = *(*int32)(unsafe.Add(a, uint32(uY)))
	if 1073741823 < PK {
		goto pO
	}
	*(*int32)(unsafe.Add(a, uint32(uY))) = PK + 1
pO:
	PL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	PM = *(*int32)(unsafe.Add(a, uint32(PL)+4))
	PN = *(*int32)(unsafe.Add(a, uint32(PM)+56))
	if PN == 0 {
		goto pP
	}
	PO = *(*int32)(unsafe.Add(a, uint32(PN)+4))
	if PO != 0 {
		goto pQ
	}
pP:
	aBs = *(*int32)(unsafe.Add(a, uint32(PM)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aBs
	aBt = m.G1
	aBu = m.G15
	aBv = *(*int32)(unsafe.Add(a, uint32(aBu)))
	aBw = m.Env.PyErr_Format(m, aBv, aBt+58385, b)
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
	aBr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	PJ = Fn2988(m, ad, aBr)
	a = m.M
	if uX <= PJ {
		goto pK
	}
	dX = 1620
	dY = uX
	goto s
fy:
	jM = 0
	aBh = m.G1
	aBi = *(*int32)(unsafe.Add(a, uint32(aBh)+uint32(_consts[8])))
	Po = Fn3025(m, a5, aBi)
	a = m.M
	if jM <= Po {
		goto pR
	}
	hl = 0
	Uj = 1606
	Uk = jM
	Ul = hl
	Um = hl
	Un = hl
	Uo = hl
	Up = hl
	Uq = hl
	goto fp
av:
	a5 = a4
	bB = g
	bC = og
	goto fy
fz:
	Ut = Pg
	Uu = Ph
	Uv = Pi
	Uw = Pj
	Ux = Pk
	Uy = Pl
	Uz = Pm
	UA = Pn
	UB = 0
	UC = aY
	goto fn
ag:
	uS = 0
	Pg = jH
	Ph = jI
	Pi = jJ
	Pj = jK
	Pk = jL
	Pl = uS
	Pm = uS
	Pn = uS
	goto fz
fA:
	jH = Pc
	jI = Pd
	jJ = Pe
	jK = Pf
	jL = 0
	goto ag
ah:
	uR = 0
	Pc = jG
	Pd = uR
	Pe = uR
	Pf = uR
	goto fA
fB:
	Nc = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < Nc {
		goto fC
	}
	Nd = Nc + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = Nd
	if Nd != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
fC:
	if Nb == 0 {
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
	I5 = 1716
	axA = m.G1
	axB = *(*int32)(unsafe.Add(a, uint32(axA)+uint32(_consts[37])))
	g2 = Fn2776(m, axB)
	a = m.M
	if g2 == 0 {
		MZ = I5
		goto fD
	}
	I6 = Fn2976(m, f, g2)
	a = m.M
	if 0 <= I6 {
		goto pU
	}
	I7 = 0
	bT = e
	bU = I5
	bV = I7
	bW = I7
	bX = g2
	bY = g
	goto l
pG:
	if IU == 0 {
		bK = u
		aZ = e
		bL = g
		ad = d
		bM = t
		goto au
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nJ
	IV = *(*int32)(unsafe.Add(a, uint32(nJ)))
	if 1073741823 < IV {
		IW = nJ
		goto pV
	}
	*(*int32)(unsafe.Add(a, uint32(nJ))) = IV + 1
	axj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	IW = axj
pV:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IW
	axk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aOZ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aOZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = axk
	tv = 0
	axl = m.G1
	axm = *(*int32)(unsafe.Add(a, uint32(axl)+uint32(_consts[43])))
	a4 = m.Env.PyObject_VectorcallMethod(m, axm, b+48, int32(-2147483644), tv)
	a = m.M
	axn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2762(m, axn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tv
	if a4 == 0 {
		UD = 1583
		UE = tv
		goto pH
	}
	Fn2762(m, u)
	a = m.M
	IX = 0
	axo = m.G1
	axp = *(*int32)(unsafe.Add(a, uint32(axo)+uint32(_consts[8])))
	IY = Fn3025(m, a4, axp)
	a = m.M
	if !(IX <= IY) {
		Ur = 1584
		Us = IX
		goto fo
	}
	if IY == 0 {
		og = t
		goto av
	}
	IZ = 0
	axq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = Fn2992(m, a4, axq, IZ)
	a = m.M
	if aY == 0 {
		Ur = 1585
		Us = IZ
		goto fo
	}
	Fn2762(m, t)
	a = m.M
	nK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nK
	I0 = *(*int32)(unsafe.Add(a, uint32(nK)))
	if 1073741823 < I0 {
		I1 = nK
		goto pW
	}
	*(*int32)(unsafe.Add(a, uint32(nK))) = I0 + 1
	axr = *(*int32)(unsafe.Add(a, uint32(b)+84))
	I1 = axr
pW:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aY
	axs = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = axs
	I2 = m.G1
	axt = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = axt
	axu = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[47])))
	I3 = 0
	b5 = m.Env.PyObject_VectorcallMethod(m, axu, b+48, int32(-2147483644), I3)
	a = m.M
	axv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2762(m, axv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I3
	if b5 == 0 {
		jG = 1586
		goto ah
	}
	axw = m.G9
	if b5 == axw {
		goto fE
	}
	axx = m.G10
	if b5 == axx {
		goto fE
	}
	axy = m.G5
	if b5 != axy {
		goto pX
	}
fE:
	axz = m.G9
	Nb = base.B2i32(b5 == axz)
	goto fB
pX:
	I4 = m.Env.PyObject_IsTrue(m, b5)
	a = m.M
	if 0 <= I4 {
		Nb = I4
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
	Na = 0
	E = f
	F = r
	G = d
	C = b
	H = c
	I = M0
	J = p
	K = M1
	L = i
	v = M2
	w = M3
	x = M4
	y = M5
	z = M6
	A = M7
	N = s
	O = q
	P = n
	Q = o
	R = Na
	S = M8
	T = k
	U = l
	V = t
	W = u
	X = Na
	Y = M9
	Z = B
	aa = D
	ab = h
	goto a
ai:
	hg = 0
	M0 = jy
	M1 = jz
	M2 = hg
	M3 = hg
	M4 = hg
	M5 = hg
	M6 = hg
	M7 = hg
	M8 = jA
	M9 = jB
	goto fF
fD:
	jy = e
	jz = MZ
	jA = 0
	jB = g
	goto ai
pU:
	I8 = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < I8 {
		goto fG
	}
	I9 = I8 + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = I9
	if I9 != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
fG:
	if I6 == 0 {
		goto pY
	}
	e1 = 0
	axC = m.G1
	axD = *(*int32)(unsafe.Add(a, uint32(axC)+uint32(_consts[8])))
	Ja = Fn2945(m, d, axD, e1)
	a = m.M
	if e1 <= Ja {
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
	K = MV
	L = i
	v = MW
	w = MX
	x = MY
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
	lJ = MQ
	lK = MR
	lL = i
	lM = MS
	lN = jx
	lO = jx
	lP = jx
	lQ = jx
	lR = jx
	lS = n
	lT = o
	lU = MT
	lV = MU
	goto V
p:
	MQ = cO
	MR = cP
	MS = 0
	MT = cQ
	MU = cR
	goto fJ
fK:
	MP = 0
	lw = ML
	lx = MM
	ly = MP
	lz = MP
	lA = MN
	lB = MO
	goto X
fL:
	azB = m.G1
	azC = *(*int32)(unsafe.Add(a, uint32(j)))
	azD = Fn3001(m, azC)
	a = m.M
	azE = *(*int32)(unsafe.Add(a, uint32(azB)+uint32(_consts[38])))
	uc = Fn2941(m, azD, azE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = uc
	if uc == 0 {
		goto fI
	}
	azF = m.G1
	azG = *(*int32)(unsafe.Add(a, uint32(azF)+uint32(_consts[79])))
	bI = m.Env.PyUnicode_Concat(m, azG, uc)
	a = m.M
	if bI == 0 {
		goto fI
	}
	ud = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Mm = *(*int32)(unsafe.Add(a, uint32(ud)))
	if 1073741823 < Mm {
		goto fM
	}
	Mn = Mm + -1
	*(*int32)(unsafe.Add(a, uint32(ud))) = Mn
	if Mn != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, ud)
	a = m.M
fM:
	Mo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Mo
	azH = m.G1
	Mp = *(*int32)(unsafe.Add(a, uint32(azH)+uint32(_consts[63])))
	ue = *(*int32)(unsafe.Add(a, uint32(c)+32))
	azI = *(*int32)(unsafe.Add(a, uint32(ue)+4))
	Mq = *(*int32)(unsafe.Add(a, uint32(azI)+72))
	if Mq == Mo {
		goto p0
	}
	azJ = m.T0[Mq].(func(*base.Module, int32, int32) int32)(m, ue, Mp)
	a = m.M
	cN = azJ
p1:
	Mr = 1741
	if cN == 0 {
		ar = b6
		as = Mr
		at = bI
		au = b7
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
	Ms = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < Ms {
		Mt = cN
		goto p2
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = Ms + 1
	azL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Mt = azL
p2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Mt
	azM = m.G1
	azN = *(*int32)(unsafe.Add(a, uint32(azM)+uint32(_consts[34])))
	Mu = 0
	n4 = m.Env.PyObject_VectorcallMethod(m, azN, b+48, int32(-2147483646), Mu)
	a = m.M
	azO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2762(m, azO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Mu
	Mv = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < Mv {
		goto fN
	}
	Mw = Mv + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = Mw
	if Mw != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
fN:
	if n4 == 0 {
		cO = b6
		cP = Mr
		cQ = bI
		cR = b7
		goto p
	}
	Mx = *(*int32)(unsafe.Add(a, uint32(n4)))
	if 1073741823 < Mx {
		goto fO
	}
	My = Mx + -1
	*(*int32)(unsafe.Add(a, uint32(n4))) = My
	if My != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, n4)
	a = m.M
fO:
	azP = m.G1
	azQ = *(*int32)(unsafe.Add(a, uint32(azP)+uint32(_consts[35])))
	ju = Fn2776(m, azQ)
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
	azR = *(*int32)(unsafe.Add(a, uint32(ju)+4))
	azS = m.G23
	if azR == azS {
		goto p3
	}
	n5 = -2147483647
	he = 0
	n6 = dn
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = he
	azT = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = azT
	azU = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(azU)+uint32(_consts[36])))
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
	K = Mj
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
	S = Mk
	T = k
	U = l
	V = t
	W = u
	X = dI
	Y = g
	Z = B
	aa = D
	ab = Ml
	goto a
pY:
	Kp = 1744
	ayA = m.G1
	ayB = *(*int32)(unsafe.Add(a, uint32(ayA)+uint32(_consts[80])))
	g8 = Fn2776(m, ayB)
	a = m.M
	if g8 == 0 {
		ub = Kp
		goto bO
	}
	Kq = Fn2976(m, f, g8)
	a = m.M
	if 0 <= Kq {
		goto p5
	}
	Kr = 0
	bT = e
	bU = Kp
	bV = Kr
	bW = Kr
	bX = g8
	bY = g
	goto l
pZ:
	if Ja == 0 {
		goto p6
	}
	axE = m.G1
	axF = *(*int32)(unsafe.Add(a, uint32(axE)+uint32(_consts[44])))
	dy = Fn2776(m, axF)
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
	ax5 = m.G1
	ax6 = *(*int32)(unsafe.Add(a, uint32(ax5)+uint32(_consts[32])))
	g4 = Fn2776(m, ax6)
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
	axG = m.G1
	Jb = *(*int32)(unsafe.Add(a, uint32(axG)+uint32(_consts[45])))
	axH = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	Jc = *(*int32)(unsafe.Add(a, uint32(axH)+72))
	if Jc == 0 {
		goto p9
	}
	axI = m.T0[Jc].(func(*base.Module, int32, int32) int32)(m, dy, Jb)
	a = m.M
	tx = axI
qa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tx
	if tx != 0 {
		goto qb
	}
	jk = 0
	M0 = e
	M1 = 1718
	M2 = jk
	M3 = jk
	M4 = jk
	M5 = jk
	M6 = jk
	M7 = dy
	M8 = e1
	M9 = g
	goto fF
p9:
	axJ = m.Env.PyObject_GetAttr(m, dy, Jb)
	a = m.M
	tx = axJ
	goto qa
qb:
	Jd = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < Jd {
		goto fR
	}
	Je = Jd + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = Je
	if Je != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
fR:
	ty = *(*int32)(unsafe.Add(a, uint32(b)+84))
	axK = *(*int32)(unsafe.Add(a, uint32(ty)+4))
	axL = m.G23
	if axK == axL {
		goto qc
	}
	nL = m4
	jm = 0
	nM = -2147483645
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jm
	axM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = axM
	aO0 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO0
	axN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bz = Fn2784(m, axN, nL, nM, 0)
	a = m.M
	Fn2762(m, jm)
	a = m.M
	tD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Jj = *(*int32)(unsafe.Add(a, uint32(tD)))
	if 1073741823 < Jj {
		goto fS
	}
	Jk = Jj + -1
	*(*int32)(unsafe.Add(a, uint32(tD))) = Jk
	if Jk != 0 {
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
	Jf = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < Jf {
		goto qe
	}
	*(*int32)(unsafe.Add(a, uint32(jl))) = Jf + 1
qe:
	Jg = *(*int32)(unsafe.Add(a, uint32(tz)))
	if 1073741823 < Jg {
		goto qf
	}
	*(*int32)(unsafe.Add(a, uint32(tz))) = Jg + 1
qf:
	tA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tz
	tB = 4
	tC = b + 48
	Jh = *(*int32)(unsafe.Add(a, uint32(tA)))
	if 1073741823 < Jh {
		nL = tC
		jm = jl
		nM = tB
		goto bP
	}
	Ji = Jh + -1
	*(*int32)(unsafe.Add(a, uint32(tA))) = Ji
	if Ji != 0 {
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
	Fn2762(m, g)
	a = m.M
	axO = m.G5
	if bz != axO {
		goto qg
	}
	dz = e
bQ:
	axX = m.G1
	axY = *(*int32)(unsafe.Add(a, uint32(axX)+uint32(_consts[31])))
	g3 = Fn2776(m, axY)
	a = m.M
	if g3 != 0 {
		goto qh
	}
	tG = 0
	MV = 1724
	MW = tG
	MX = tG
	MY = tG
	goto fH
qg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bz
	Jl = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < Jl {
		Jm = bz
		goto qi
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = Jl + 1
	axP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Jm = axP
qi:
	nN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nN
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Jm
	axQ = m.G1
	axR = *(*int32)(unsafe.Add(a, uint32(axQ)+uint32(_consts[81])))
	Jn = m.Env.PyObject_VectorcallMethod(m, axR, b+48, int32(-2147483647), nN)
	a = m.M
	axS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2762(m, axS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nN
	if Jn == 0 {
		ul = 1720
		um = nN
		goto bL
	}
	tE = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Jn
	Jo = *(*int32)(unsafe.Add(a, uint32(tE)))
	if 1073741823 < Jo {
		goto fT
	}
	Jp = Jo + -1
	*(*int32)(unsafe.Add(a, uint32(tE))) = Jp
	if Jp != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, tE)
	a = m.M
fT:
	tF = 0
	axT = *(*int32)(unsafe.Add(a, uint32(j)))
	axU = *(*int32)(unsafe.Add(a, uint32(ac)))
	Jq = Fn2976(m, axT, axU)
	a = m.M
	if !(tF <= Jq) {
		ul = 1721
		um = tF
		goto bL
	}
	if Jq != 0 {
		a2 = e
		a3 = bz
		goto E
	}
	axV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	axW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	nO = Fn2783(m, axV, axW)
	a = m.M
	if nO == 0 {
		ul = 1723
		um = tF
		goto bL
	}
	Jr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Jr {
		dz = nO
		goto bQ
	}
	Js = Jr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Js
	if Js != 0 {
		dz = nO
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	dz = nO
	goto bQ
qh:
	Jt = Fn2976(m, dz, g3)
	a = m.M
	if !(0 <= Jt) {
		Ju = 0
		MV = 1724
		MW = Ju
		MX = Ju
		MY = g3
		goto fH
	}
	Jv = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < Jv {
		goto fU
	}
	Jw = Jv + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = Jw
	if Jw != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
fU:
	if Jt == 0 {
		b6 = dz
		b7 = bz
		goto fL
	}
	axZ = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(axZ)+uint32(_consts[27])))
	Jx = *(*int32)(unsafe.Add(a, uint32(tH)))
	if 1073741823 < Jx {
		tI = tH
		goto qj
	}
	*(*int32)(unsafe.Add(a, uint32(tH))) = Jx + 1
	ax0 = m.G1
	ax1 = *(*int32)(unsafe.Add(a, uint32(ax0)+uint32(_consts[27])))
	tI = ax1
qj:
	Jy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Jy {
		goto fV
	}
	Jz = Jy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Jz
	if Jz != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
fV:
	ax2 = m.G1
	ax3 = *(*int32)(unsafe.Add(a, uint32(j)))
	ax4 = *(*int32)(unsafe.Add(a, uint32(ax2)+uint32(_consts[27])))
	JA = 1
	JB = Fn2918(m, ax3, ax4, JA, JA)
	a = m.M
	if JB == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(j))) = JB
	JC = *(*int32)(unsafe.Add(a, uint32(tJ)))
	if 1073741823 < JC {
		goto bN
	}
	JD = JC + -1
	*(*int32)(unsafe.Add(a, uint32(tJ))) = JD
	if JD != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, tJ)
	a = m.M
	goto bN
p8:
	JE = Fn2976(m, e, g4)
	a = m.M
	if !(0 <= JE) {
		JF = 0
		bT = e
		bU = 1728
		bV = JF
		bW = JF
		bX = g4
		bY = g
		goto l
	}
	JG = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < JG {
		goto fW
	}
	JH = JG + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = JH
	if JH != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
fW:
	if JE == 0 {
		b6 = e
		b7 = g
		goto fL
	}
	tK = 1729
	ax7 = m.G1
	ax8 = *(*int32)(unsafe.Add(a, uint32(ax7)+uint32(_consts[75])))
	g5 = Fn2776(m, ax8)
	a = m.M
	if g5 == 0 {
		MZ = tK
		goto fD
	}
	JI = Fn3024(m, h, g5, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = JI
	if JI == 0 {
		JJ = 0
		bT = e
		bU = tK
		bV = JJ
		bW = JJ
		bX = g5
		bY = g
		goto l
	}
	JK = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < JK {
		goto fX
	}
	JL = JK + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = JL
	if JL != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
fX:
	ax9 = m.G9
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax9 == g6 {
		goto fY
	}
	aya = m.G10
	if g6 == aya {
		goto fY
	}
	ayb = m.G5
	if g6 != ayb {
		goto qk
	}
fY:
	ayc = m.G9
	nP = g6
	JN = base.B2i32(g6 != ayc)
ql:
	JO = *(*int32)(unsafe.Add(a, uint32(nP)))
	if 1073741823 < JO {
		goto fZ
	}
	JP = JO + -1
	*(*int32)(unsafe.Add(a, uint32(nP))) = JP
	if JP != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, nP)
	a = m.M
fZ:
	JQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = JQ
	if JN == JQ {
		goto qm
	}
	jn = h
qn:
	nS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	J5 = *(*int32)(unsafe.Add(a, uint32(nS)))
	if 1073741823 < J5 {
		goto qo
	}
	*(*int32)(unsafe.Add(a, uint32(nS))) = J5 + 1
qo:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nS
	J6 = m.G1
	ayj = *(*int32)(unsafe.Add(a, uint32(J6)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ayj
	tN = 0
	ayk = *(*int32)(unsafe.Add(a, uint32(J6)+uint32(_consts[42])))
	ayl = m.Env.PyObject_VectorcallMethod(m, ayk, b+48, int32(-2147483646), tN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ayl
	Fn2762(m, nS)
	a = m.M
	nT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if nT != 0 {
		goto qp
	}
	Mj = 1732
	Mk = tN
	Ml = jn
	goto fQ
qk:
	JM = m.Env.PyObject_IsTrue(m, g6)
	a = m.M
	if JM < 0 {
		ev = e
		ew = tK
		ex = g
		goto r
	}
	ayd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	nP = ayd
	JN = base.B2i32(JM == 0)
	goto ql
qm:
	aye = m.G1
	ayf = *(*int32)(unsafe.Add(a, uint32(aye)+uint32(_consts[75])))
	tL = Fn2776(m, ayf)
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
	JR = *(*int32)(unsafe.Add(a, uint32(tM)))
	if 1073741823 < JR {
		goto f0
	}
	JS = JR + -1
	*(*int32)(unsafe.Add(a, uint32(tM))) = JS
	if JS != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, tM)
	a = m.M
f0:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	JT = Fn3024(m, h, g7, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = JT
	if JT == 0 {
		JU = 0
		bT = e
		bU = 1730
		bV = JU
		bW = JU
		bX = g7
		bY = g
		goto l
	}
	JV = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < JV {
		goto f1
	}
	JW = JV + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = JW
	if JW != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
f1:
	JX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	JY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < JY {
		goto f2
	}
	JZ = JY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = JZ
	if JZ != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	J0 = *(*int32)(unsafe.Add(a, uint32(nQ)))
	if 1073741823 < J0 {
		goto qq
	}
	*(*int32)(unsafe.Add(a, uint32(nQ))) = J0 + 1
qq:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nQ
	J1 = m.G1
	ayg = *(*int32)(unsafe.Add(a, uint32(J1)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ayg
	J2 = 0
	ayh = *(*int32)(unsafe.Add(a, uint32(J1)+uint32(_consts[42])))
	ayi = m.Env.PyObject_VectorcallMethod(m, ayh, b+48, int32(-2147483646), J2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ayi
	Fn2762(m, nQ)
	a = m.M
	nR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if nR == 0 {
		Mj = 1731
		Mk = J2
		Ml = JX
		goto fQ
	}
	J3 = *(*int32)(unsafe.Add(a, uint32(nR)))
	if 1073741823 < J3 {
		goto f3
	}
	J4 = J3 + -1
	*(*int32)(unsafe.Add(a, uint32(nR))) = J4
	if J4 != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, nR)
	a = m.M
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	jn = JX
	goto qn
qp:
	J7 = *(*int32)(unsafe.Add(a, uint32(nT)))
	if 1073741823 < J7 {
		goto f4
	}
	J8 = J7 + -1
	*(*int32)(unsafe.Add(a, uint32(nT))) = J8
	if J8 != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, nT)
	a = m.M
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aym = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(aym)+uint32(_consts[8])))
	J9 = *(*int32)(unsafe.Add(a, uint32(tO)))
	if 1073741823 < J9 {
		nU = tO
		goto qr
	}
	*(*int32)(unsafe.Add(a, uint32(tO))) = J9 + 1
	ayn = m.G1
	ayo = *(*int32)(unsafe.Add(a, uint32(ayn)+uint32(_consts[8])))
	nU = ayo
qr:
	Ka = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Ka {
		goto f5
	}
	Kb = Ka + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Kb
	if Kb != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f5:
	ayp = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(ayp)+uint32(_consts[8])))
	Kc = *(*int32)(unsafe.Add(a, uint32(tP)))
	if 1073741823 < Kc {
		Kd = tP
		goto qs
	}
	*(*int32)(unsafe.Add(a, uint32(tP))) = Kc + 1
	ayq = m.G1
	ayr = *(*int32)(unsafe.Add(a, uint32(ayq)+uint32(_consts[8])))
	Kd = ayr
qs:
	tQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Kd
	Ke = *(*int32)(unsafe.Add(a, uint32(tQ)))
	if 1073741823 < Ke {
		goto f6
	}
	Kf = Ke + -1
	*(*int32)(unsafe.Add(a, uint32(tQ))) = Kf
	if Kf != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, tQ)
	a = m.M
f6:
	ays = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(ays)+uint32(_consts[8])))
	Kg = *(*int32)(unsafe.Add(a, uint32(tR)))
	if 1073741823 < Kg {
		nV = tR
		goto qt
	}
	*(*int32)(unsafe.Add(a, uint32(tR))) = Kg + 1
	ayt = m.G1
	ayu = *(*int32)(unsafe.Add(a, uint32(ayt)+uint32(_consts[8])))
	nV = ayu
qt:
	Kh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Kh {
		goto f7
	}
	Ki = Kh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Ki
	if Ki != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f7:
	ayv = m.G1
	ayw = *(*int32)(unsafe.Add(a, uint32(ayv)+uint32(_consts[40])))
	nW = Fn2776(m, ayw)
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
	Kj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Kj {
		goto f8
	}
	Kk = Kj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Kk
	if Kk != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f8:
	Kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Kl
	ayx = m.G1
	ayy = *(*int32)(unsafe.Add(a, uint32(j)))
	ayz = *(*int32)(unsafe.Add(a, uint32(ayx)+uint32(_consts[27])))
	Km = 1
	tS = Fn2918(m, ayy, ayz, Km, Km)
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
		S = Kl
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
	Kn = *(*int32)(unsafe.Add(a, uint32(tT)))
	if 1073741823 < Kn {
		goto f9
	}
	Ko = Kn + -1
	*(*int32)(unsafe.Add(a, uint32(tT))) = Ko
	if Ko != 0 {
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
	Ks = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < Ks {
		goto ga
	}
	Kt = Ks + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = Kt
	if Kt != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
ga:
	if Kq == 0 {
		goto qu
	}
	ayC = m.G1
	ayD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ayE = *(*int32)(unsafe.Add(a, uint32(ayC)+uint32(_consts[27])))
	g9 = Fn3007(m, ayD, ayE, 1, 0)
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
	K = Mh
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
	X = Mi
	Y = g
	Z = B
	aa = D
	ab = h
	goto a
qu:
	ay9 = m.G1
	aza = *(*int32)(unsafe.Add(a, uint32(ay9)+uint32(_consts[82])))
	t0 = Fn2776(m, aza)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t0
	Lq = 1754
	if t0 == 0 {
		ub = Lq
		goto bO
	}
	Lr = Fn2976(m, f, t0)
	a = m.M
	if Lr < 0 {
		ev = e
		ew = Lq
		ex = g
		goto r
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Ls = *(*int32)(unsafe.Add(a, uint32(t1)))
	if 1073741823 < Ls {
		goto gc
	}
	Lt = Ls + -1
	*(*int32)(unsafe.Add(a, uint32(t1))) = Lt
	if Lt != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, t1)
	a = m.M
gc:
	Lu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Lu
	if Lr == Lu {
		goto qw
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	Lv = *(*int32)(unsafe.Add(a, uint32(t2)))
	if 1073741823 < Lv {
		Lw = t2
		goto qx
	}
	*(*int32)(unsafe.Add(a, uint32(t2))) = Lv + 1
	azb = *(*int32)(unsafe.Add(a, uint32(ac)))
	Lw = azb
qx:
	t3 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Lw
	Lx = *(*int32)(unsafe.Add(a, uint32(t3)))
	if 1073741823 < Lx {
		a2 = e
		a3 = g
		goto E
	}
	Ly = Lx + -1
	*(*int32)(unsafe.Add(a, uint32(t3))) = Ly
	if Ly != 0 {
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
	Ku = Fn3023(m, d, g9)
	a = m.M
	if !(0 <= Ku) {
		Kv = 0
		bT = e
		bU = 1745
		bV = Kv
		bW = Kv
		bX = g9
		bY = g
		goto l
	}
	Kw = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < Kw {
		goto gd
	}
	Kx = Kw + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = Kx
	if Kx != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
gd:
	if Ku == 0 {
		Wm = i
		Wn = n
		Wo = o
		goto ee
	}
	Ky = 1746
	ayF = m.G1
	ayG = *(*int32)(unsafe.Add(a, uint32(ayF)+uint32(_consts[33])))
	ha = Fn2776(m, ayG)
	a = m.M
	if ha == 0 {
		ub = Ky
		goto bO
	}
	Kz = Fn3002(m, e, ha)
	a = m.M
	if !(0 <= Kz) {
		KA = 0
		bT = e
		bU = Ky
		bV = KA
		bW = KA
		bX = ha
		bY = g
		goto l
	}
	KB = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < KB {
		goto ge
	}
	KC = KB + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = KC
	if KC != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
ge:
	if Kz == 0 {
		goto qy
	}
	ayH = m.G1
	ayI = *(*int32)(unsafe.Add(a, uint32(j)))
	ayJ = Fn3001(m, ayI)
	a = m.M
	ayK = *(*int32)(unsafe.Add(a, uint32(ayH)+uint32(_consts[38])))
	dC = Fn2941(m, ayJ, ayK)
	a = m.M
	if dC != 0 {
		goto qz
	}
	ev = e
	ew = 1747
	ex = g
	goto r
qy:
	ay2 = m.G1
	ay3 = *(*int32)(unsafe.Add(a, uint32(ay2)+uint32(_consts[27])))
	Lf = 1
	nY = Fn2918(m, d, ay3, Lf, Lf)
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
	KD = m.G1
	ayL = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ayL
	ayM = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ayM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dC
	ayN = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	KE = *(*int32)(unsafe.Add(a, uint32(dC)+16))
	KF = Fn2942(m, b+48, 3, ayN+36, KE<<25>>31+int32(uint32(KE)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = KF
	if KF == 0 {
		KG = 0
		bT = e
		bU = 1747
		bV = KG
		bW = KG
		bX = dC
		bY = g
		goto l
	}
	KH = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < KH {
		goto gf
	}
	KI = KH + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = KI
	if KI != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
gf:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	KJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = KJ
	ayO = m.G1
	KK = *(*int32)(unsafe.Add(a, uint32(ayO)+uint32(_consts[63])))
	tU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ayP = *(*int32)(unsafe.Add(a, uint32(tU)+4))
	KL = *(*int32)(unsafe.Add(a, uint32(ayP)+72))
	if KL == KJ {
		goto qB
	}
	ayQ = m.T0[KL].(func(*base.Module, int32, int32) int32)(m, tU, KK)
	a = m.M
	bG = ayQ
qC:
	KM = 1748
	if bG == 0 {
		ar = e
		as = KM
		at = cL
		au = g
		goto c
	}
	KN = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < KN {
		goto qD
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = KN + 1
qD:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cL
	ayS = m.G1
	ayT = *(*int32)(unsafe.Add(a, uint32(ayS)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bG
	KO = m.Env.PyObject_VectorcallMethod(m, ayT, b+36, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = KO
	KP = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < KP {
		jo = KO
		goto qE
	}
	tV = KP + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = tV
	if tV != 0 {
		KR = tV
		goto qF
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	KQ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < KQ {
		goto gg
	}
	KR = KQ
qF:
	KS = KR + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = KS
	if KS != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
gg:
	ayU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	jo = ayU
qE:
	if jo == 0 {
		cO = e
		cP = KM
		cQ = cL
		cR = g
		goto p
	}
	KT = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < KT {
		goto gh
	}
	KU = KT + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = KU
	if KU != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, jo)
	a = m.M
gh:
	KV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = KV
	jp = 1749
	ayV = m.G1
	ayW = *(*int32)(unsafe.Add(a, uint32(ayV)+uint32(_consts[35])))
	dD = Fn2776(m, ayW)
	a = m.M
	if dD == KV {
		cO = e
		cP = jp
		cQ = cL
		cR = g
		goto p
	}
	ayX = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	ayY = m.G23
	if ayX == ayY {
		goto qG
	}
	nX = 0
	K0 = -2147483647
	hb = dD
	K1 = dm
qH:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nX
	ayZ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ayZ
	ay0 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(ay0)+uint32(_consts[36])))
	if e2 != 0 {
		goto qI
	}
	K9 = hb
	La = nX
qJ:
	Lb = 0
	Wf = jp
	Wg = Lb
	Wh = Lb
	Wi = K9
	Wj = La
	Wk = cL
	goto ez
qB:
	ayR = m.Env.PyObject_GetAttr(m, tU, KK)
	a = m.M
	bG = ayR
	goto qC
qG:
	tW = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	tX = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	KW = *(*int32)(unsafe.Add(a, uint32(tX)))
	if 1073741823 < KW {
		goto qK
	}
	*(*int32)(unsafe.Add(a, uint32(tX))) = KW + 1
qK:
	KX = *(*int32)(unsafe.Add(a, uint32(tW)))
	if 1073741823 < KX {
		goto qL
	}
	*(*int32)(unsafe.Add(a, uint32(tW))) = KX + 1
qL:
	KY = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < KY {
		goto gi
	}
	KZ = KY + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = KZ
	if KZ != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
gi:
	nX = tX
	K0 = 2
	hb = tW
	K1 = b + 36
	goto qH
qM:
	jq = 0
	Fn2831(m, K7, jq, jq)
	a = m.M
	tY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Lc = *(*int32)(unsafe.Add(a, uint32(tY)))
	if 1073741823 < Lc {
		f5 = jp
		em = jq
		f6 = cL
		goto y
	}
	Ld = Lc + -1
	*(*int32)(unsafe.Add(a, uint32(tY))) = Ld
	if Ld != 0 {
		f5 = jp
		em = jq
		f6 = cL
		goto y
	}
	m.Env.X_Py_Dealloc(m, tY)
	a = m.M
	Le = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Le
	lw = e
	lx = jp
	ly = jq
	lz = Le
	lA = cL
	lB = g
	goto X
qI:
	K2 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < K2 {
		goto qN
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = K2 + 1
qN:
	ay1 = m.Env.PyObject_Vectorcall(m, hb, K1, K0, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay1
	Fn2762(m, nX)
	a = m.M
	K3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < K3 {
		goto gj
	}
	K4 = K3 + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = K4
	if K4 != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
gj:
	K5 = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < K5 {
		goto gk
	}
	K6 = K5 + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = K6
	if K6 != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
gk:
	K7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K7 != 0 {
		goto qM
	}
	K8 = 0
	K9 = K8
	La = K8
	goto qJ
qA:
	Lg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Lg {
		goto gl
	}
	Lh = Lg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Lh
	if Lh != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Li = *(*int32)(unsafe.Add(a, uint32(nZ)))
	if 1073741823 < Li {
		goto qO
	}
	*(*int32)(unsafe.Add(a, uint32(nZ))) = Li + 1
qO:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nZ
	Lj = m.G1
	ay4 = *(*int32)(unsafe.Add(a, uint32(Lj)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay4
	Lk = 0
	ay5 = *(*int32)(unsafe.Add(a, uint32(Lj)+uint32(_consts[42])))
	ay6 = m.Env.PyObject_VectorcallMethod(m, ay5, b+48, int32(-2147483646), Lk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay6
	Fn2762(m, nZ)
	a = m.M
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n0 == 0 {
		Mh = 1751
		Mi = Lk
		goto gb
	}
	Ll = *(*int32)(unsafe.Add(a, uint32(n0)))
	if 1073741823 < Ll {
		goto gm
	}
	Lm = Ll + -1
	*(*int32)(unsafe.Add(a, uint32(n0))) = Lm
	if Lm != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, n0)
	a = m.M
gm:
	Ln = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ln
	ay7 = m.G1
	ay8 = *(*int32)(unsafe.Add(a, uint32(ay7)+uint32(_consts[82])))
	tZ = Fn2776(m, ay8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tZ
	if tZ == 0 {
		Mh = 1752
		Mi = Ln
		goto gb
	}
	Lo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Lo {
		goto gn
	}
	Lp = Lo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Lp
	if Lp != 0 {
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
	azc = m.G1
	azd = Fn3001(m, f)
	a = m.M
	aze = *(*int32)(unsafe.Add(a, uint32(azc)+uint32(_consts[38])))
	Lz = Fn2941(m, azd, aze)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Lz
	if Lz == 0 {
		goto gp
	}
	azf = m.G1
	azg = *(*int32)(unsafe.Add(a, uint32(j)))
	azh = Fn3001(m, azg)
	a = m.M
	azi = *(*int32)(unsafe.Add(a, uint32(azf)+uint32(_consts[38])))
	dE = Fn2941(m, azh, azi)
	a = m.M
	if dE == 0 {
		goto gp
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t4
	LA = m.G1
	azj = *(*int32)(unsafe.Add(a, uint32(LA)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = azj
	azk = *(*int32)(unsafe.Add(a, uint32(LA)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = azk
	LB = *(*int32)(unsafe.Add(a, uint32(t4)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dE
	azl = *(*int32)(unsafe.Add(a, uint32(t4)+8))
	azm = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	LC = *(*int32)(unsafe.Add(a, uint32(dE)+16))
	LD = 25
	LE = 31
	LF = 2
	LG = 7
	bH = Fn2942(m, b+48, 4, azl+azm+29, LC<<(uint(LD)%32)>>(uint(LE)%32)+int32(uint32(LC)>>(uint(LF)%32))&LG|(LB<<(uint(LD)%32)>>(uint(LE)%32)+int32(uint32(LB)>>(uint(LF)%32))&LG))
	a = m.M
	if bH != 0 {
		goto qP
	}
	LH = 0
	bT = e
	bU = 1762
	bV = LH
	bW = LH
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
	LI = *(*int32)(unsafe.Add(a, uint32(t5)))
	if 1073741823 < LI {
		goto gq
	}
	LJ = LI + -1
	*(*int32)(unsafe.Add(a, uint32(t5))) = LJ
	if LJ != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, t5)
	a = m.M
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	LK = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < LK {
		goto gr
	}
	LL = LK + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = LL
	if LL != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
gr:
	azn = m.G1
	LM = *(*int32)(unsafe.Add(a, uint32(azn)+uint32(_consts[63])))
	t6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	azo = *(*int32)(unsafe.Add(a, uint32(t6)+4))
	LN = *(*int32)(unsafe.Add(a, uint32(azo)+72))
	if LN == 0 {
		goto qQ
	}
	azp = m.T0[LN].(func(*base.Module, int32, int32) int32)(m, t6, LM)
	a = m.M
	cM = azp
qR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM
	LO = 1763
	if cM == 0 {
		ar = e
		as = LO
		at = bH
		au = g
		goto c
	}
	LP = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < LP {
		goto qS
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = LP + 1
qS:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bH
	azr = m.G1
	azs = *(*int32)(unsafe.Add(a, uint32(azr)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cM
	n1 = m.Env.PyObject_VectorcallMethod(m, azs, b+36, int32(-2147483646), int32(0))
	a = m.M
	LQ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < LQ {
		goto gs
	}
	LR = LQ + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = LR
	if LR != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
gs:
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	LS = *(*int32)(unsafe.Add(a, uint32(t7)))
	if 1073741823 < LS {
		goto gt
	}
	LT = LS + -1
	*(*int32)(unsafe.Add(a, uint32(t7))) = LT
	if LT != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, t7)
	a = m.M
gt:
	LU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = LU
	if n1 == LU {
		cO = e
		cP = LO
		cQ = bH
		cR = g
		goto p
	}
	LV = *(*int32)(unsafe.Add(a, uint32(n1)))
	if 1073741823 < LV {
		goto gu
	}
	LW = LV + -1
	*(*int32)(unsafe.Add(a, uint32(n1))) = LW
	if LW != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, n1)
	a = m.M
gu:
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jr
	hc = 1764
	azt = m.G1
	azu = *(*int32)(unsafe.Add(a, uint32(azt)+uint32(_consts[35])))
	dF = Fn2776(m, azu)
	a = m.M
	if dF == jr {
		MQ = e
		MR = hc
		MS = jr
		MT = bH
		MU = g
		goto fJ
	}
	azv = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	azw = m.G23
	if azv == azw {
		goto qT
	}
	dG = dF
	n2 = -2147483647
	n3 = dm
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bH
	azx = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = azx
	azy = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = azy
	azz = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(azz)+uint32(_consts[36])))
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
	azq = m.Env.PyObject_GetAttr(m, t6, LM)
	a = m.M
	cM = azq
	goto qR
qT:
	t8 = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t8
	js = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	LX = *(*int32)(unsafe.Add(a, uint32(t8)))
	if 1073741823 < LX {
		goto qV
	}
	*(*int32)(unsafe.Add(a, uint32(t8))) = LX + 1
qV:
	LY = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < LY {
		goto qW
	}
	*(*int32)(unsafe.Add(a, uint32(js))) = LY + 1
qW:
	t9 = 2
	ua = b + 36
	LZ = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < LZ {
		dG = js
		n2 = t9
		n3 = ua
		goto bR
	}
	L0 = LZ + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = L0
	if L0 != 0 {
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
	L8 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < L8 {
		goto qX
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = L8 + 1
qX:
	jt = m.Env.PyObject_Vectorcall(m, dG, n3, n2, e3)
	a = m.M
	azA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2762(m, azA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	L9 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < L9 {
		goto gv
	}
	Ma = L9 + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = Ma
	if Ma != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
gv:
	Mb = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < Mb {
		goto gw
	}
	Mc = Mb + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = Mc
	if Mc != 0 {
		goto gw
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
gw:
	if jt == 0 {
		Md = 0
		lC = e
		lD = hc
		lE = jr
		lF = Md
		lG = Md
		lH = bH
		lI = g
		goto W
	}
	Me = 0
	Fn2831(m, jt, Me, Me)
	a = m.M
	Mf = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < Mf {
		cO = e
		cP = hc
		cQ = bH
		cR = g
		goto p
	}
	Mg = Mf + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = Mg
	if Mg != 0 {
		cO = e
		cP = hc
		cQ = bH
		cR = g
		goto p
	}
	m.Env.X_Py_Dealloc(m, jt)
	a = m.M
	ML = e
	MM = hc
	MN = bH
	MO = g
	goto fK
p0:
	azK = m.Env.PyObject_GetAttr(m, ue, Mp)
	a = m.M
	cN = azK
	goto p1
p3:
	uf = *(*int32)(unsafe.Add(a, uint32(ju)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+12))
	Mz = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < Mz {
		goto qY
	}
	*(*int32)(unsafe.Add(a, uint32(jv))) = Mz + 1
qY:
	MA = *(*int32)(unsafe.Add(a, uint32(uf)))
	if 1073741823 < MA {
		goto qZ
	}
	*(*int32)(unsafe.Add(a, uint32(uf))) = MA + 1
qZ:
	ug = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = uf
	uh = 2
	ui = b + 48
	MB = *(*int32)(unsafe.Add(a, uint32(ug)))
	if 1073741823 < MB {
		n5 = uh
		he = jv
		n6 = ui
		goto bM
	}
	MC = MB + -1
	*(*int32)(unsafe.Add(a, uint32(ug))) = MC
	if MC != 0 {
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
	MD = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < MD {
		goto q0
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = MD + 1
q0:
	azV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	jw = m.Env.PyObject_Vectorcall(m, azV, n6, n5, e4)
	a = m.M
	Fn2762(m, he)
	a = m.M
	ME = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < ME {
		goto gx
	}
	MF = ME + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = MF
	if MF != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
gx:
	uj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	MG = *(*int32)(unsafe.Add(a, uint32(uj)))
	if 1073741823 < MG {
		goto gy
	}
	MH = MG + -1
	*(*int32)(unsafe.Add(a, uint32(uj))) = MH
	if MH != 0 {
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
	MI = 0
	Fn2831(m, jw, MI, MI)
	a = m.M
	MJ = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < MJ {
		cO = b6
		cP = hd
		cQ = bI
		cR = b7
		goto p
	}
	MK = MJ + -1
	*(*int32)(unsafe.Add(a, uint32(jw))) = MK
	if MK != 0 {
		cO = b6
		cP = hd
		cQ = bI
		cR = b7
		goto p
	}
	m.Env.X_Py_Dealloc(m, jw)
	a = m.M
	ML = b6
	MM = hd
	MN = bI
	MO = b7
	goto fK
gz:
	jG = 1598
	goto ah
gA:
	Pg = O5
	Ph = O6
	Pi = O7
	Pj = O8
	Pk = O9
	Pl = Pa
	Pm = 0
	Pn = Pb
	goto fz
gB:
	O4 = 0
	O5 = OZ
	O6 = O0
	O7 = O1
	O8 = O2
	O9 = O4
	Pa = O4
	Pb = O3
	goto gA
A:
	OY = 0
	OZ = fa
	O0 = fb
	O1 = OY
	O2 = OY
	O3 = fc
	goto gB
pS:
	NG = 0
	aAf = *(*int32)(unsafe.Add(a, uint32(ac)))
	NH = Fn2976(m, aY, aAf)
	a = m.M
	if NG <= NH {
		goto q1
	}
	fa = 1597
	fb = 0
	fc = NG
	goto A
pT:
	azW = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(azW)+uint32(_consts[74])))
	Ne = *(*int32)(unsafe.Add(a, uint32(un)))
	if 1073741823 < Ne {
		Nf = un
		goto q2
	}
	*(*int32)(unsafe.Add(a, uint32(un))) = Ne + 1
	azX = m.G1
	azY = *(*int32)(unsafe.Add(a, uint32(azX)+uint32(_consts[74])))
	Nf = azY
q2:
	*(*int32)(unsafe.Add(a, uint32(dK)+16)) = Nf
	Ng = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Ng {
		goto q3
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = Ng + 1
q3:
	*(*int32)(unsafe.Add(a, uint32(dK)+20)) = a4
	Nh = Fn2832(m, B, dK, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Nh
	if Nh == 0 {
		uo = 0
		jH = 1587
		jI = uo
		jJ = uo
		jK = uo
		jL = dK
		goto ag
	}
	Ni = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < Ni {
		goto gC
	}
	Nj = Ni + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = Nj
	if Nj != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
gC:
	up = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Nk = *(*int32)(unsafe.Add(a, uint32(up)))
	if 1073741823 < Nk {
		goto gD
	}
	Nl = Nk + -1
	*(*int32)(unsafe.Add(a, uint32(up))) = Nl
	if Nl != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, up)
	a = m.M
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Nm = *(*int32)(unsafe.Add(a, uint32(n7)))
	if 1073741823 < Nm {
		goto q4
	}
	*(*int32)(unsafe.Add(a, uint32(n7))) = Nm + 1
q4:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n7
	Nn = m.G1
	azZ = *(*int32)(unsafe.Add(a, uint32(Nn)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = azZ
	No = 0
	az0 = *(*int32)(unsafe.Add(a, uint32(Nn)+uint32(_consts[42])))
	az1 = m.Env.PyObject_VectorcallMethod(m, az0, b+48, int32(-2147483646), No)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az1
	Fn2762(m, n7)
	a = m.M
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n8 == 0 {
		fa = 1588
		fb = 0
		fc = No
		goto A
	}
	Np = *(*int32)(unsafe.Add(a, uint32(n8)))
	if 1073741823 < Np {
		goto gE
	}
	Nq = Np + -1
	*(*int32)(unsafe.Add(a, uint32(n8))) = Nq
	if Nq != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, n8)
	a = m.M
gE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Nr = *(*int32)(unsafe.Add(a, uint32(n9)))
	if 1073741823 < Nr {
		goto q5
	}
	*(*int32)(unsafe.Add(a, uint32(n9))) = Nr + 1
q5:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n9
	Ns = m.G1
	az2 = *(*int32)(unsafe.Add(a, uint32(Ns)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az2
	uq = 0
	az3 = *(*int32)(unsafe.Add(a, uint32(Ns)+uint32(_consts[42])))
	az4 = m.Env.PyObject_VectorcallMethod(m, az3, b+48, int32(-2147483646), uq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az4
	Fn2762(m, n9)
	a = m.M
	oa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if oa == 0 {
		fa = 1589
		fb = 0
		fc = uq
		goto A
	}
	Nt = *(*int32)(unsafe.Add(a, uint32(oa)))
	if 1073741823 < Nt {
		goto gF
	}
	Nu = Nt + -1
	*(*int32)(unsafe.Add(a, uint32(oa))) = Nu
	if Nu != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, oa)
	a = m.M
gF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	az5 = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(az5)+uint32(_consts[8])))
	Nv = *(*int32)(unsafe.Add(a, uint32(ur)))
	if 1073741823 < Nv {
		ob = ur
		goto q6
	}
	*(*int32)(unsafe.Add(a, uint32(ur))) = Nv + 1
	az6 = m.G1
	az7 = *(*int32)(unsafe.Add(a, uint32(az6)+uint32(_consts[8])))
	ob = az7
q6:
	Nw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Nw {
		goto gG
	}
	Nx = Nw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Nx
	if Nx != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
gG:
	az8 = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(az8)+uint32(_consts[8])))
	Ny = *(*int32)(unsafe.Add(a, uint32(us)))
	if 1073741823 < Ny {
		Nz = us
		goto q7
	}
	*(*int32)(unsafe.Add(a, uint32(us))) = Ny + 1
	az9 = m.G1
	aAa = *(*int32)(unsafe.Add(a, uint32(az9)+uint32(_consts[8])))
	Nz = aAa
q7:
	ut = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Nz
	NA = *(*int32)(unsafe.Add(a, uint32(ut)))
	if 1073741823 < NA {
		goto gH
	}
	NB = NA + -1
	*(*int32)(unsafe.Add(a, uint32(ut))) = NB
	if NB != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, ut)
	a = m.M
gH:
	aAb = m.G1
	aAc = *(*int32)(unsafe.Add(a, uint32(aAb)+uint32(_consts[40])))
	oc = Fn2776(m, aAc)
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
	NC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < NC {
		goto gI
	}
	ND = NC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ND
	if ND != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
gI:
	uu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = uu
	aAd = m.G1
	aAe = *(*int32)(unsafe.Add(a, uint32(aAd)+uint32(_consts[39])))
	uv = Fn2918(m, aY, aAe, 2, uu)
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
	NE = *(*int32)(unsafe.Add(a, uint32(uw)))
	if 1073741823 < NE {
		goto gJ
	}
	NF = NE + -1
	*(*int32)(unsafe.Add(a, uint32(uw))) = NF
	if NF != 0 {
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
	if NH != 0 {
		og = aY
		goto av
	}
	od = *(*int32)(unsafe.Add(a, uint32(c)+20))
	NI = *(*int32)(unsafe.Add(a, uint32(od)))
	if 1073741823 < NI {
		goto q8
	}
	*(*int32)(unsafe.Add(a, uint32(od))) = NI + 1
q8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = od
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aY
	aAg = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aAg
	NJ = m.G1
	aAh = *(*int32)(unsafe.Add(a, uint32(NJ)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aAh
	aAi = *(*int32)(unsafe.Add(a, uint32(NJ)+uint32(_consts[47])))
	NK = 0
	aAj = m.Env.PyObject_VectorcallMethod(m, aAi, b+48, int32(-2147483644), NK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aAj
	Fn2762(m, od)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if e5 == NK {
		goto gz
	}
	aAk = m.G9
	if e5 == aAk {
		goto gK
	}
	aAl = m.G10
	if e5 == aAl {
		goto gK
	}
	aAm = m.G5
	if e5 != aAm {
		goto q9
	}
gK:
	aAn = m.G9
	oe = e5
	NM = base.B2i32(e5 != aAn)
ra:
	NN = *(*int32)(unsafe.Add(a, uint32(oe)))
	if 1073741823 < NN {
		goto gL
	}
	NO = NN + -1
	*(*int32)(unsafe.Add(a, uint32(oe))) = NO
	if NO != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, oe)
	a = m.M
gL:
	NP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = NP
	if NM == NP {
		og = aY
		goto av
	}
	aAp = m.G1
	aAq = *(*int32)(unsafe.Add(a, uint32(aAp)+uint32(_consts[27])))
	NQ = 0
	ux = Fn2918(m, aY, aAq, 1, NQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ux
	e6 = 1599
	if ux == NQ {
		jG = e6
		goto ah
	}
	hh = 0
	aAr = *(*int32)(unsafe.Add(a, uint32(ac)))
	NR = Fn2976(m, ux, aAr)
	a = m.M
	if NR < hh {
		jF = e6
		goto aj
	}
	uy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	NS = *(*int32)(unsafe.Add(a, uint32(uy)))
	if 1073741823 < NS {
		goto gM
	}
	NT = NS + -1
	*(*int32)(unsafe.Add(a, uint32(uy))) = NT
	if NT != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, uy)
	a = m.M
gM:
	NU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = NU
	if NR == NU {
		goto gN
	}
	aAs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	NV = Fn2783(m, aAs, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = NV
	if NV == 0 {
		jF = e6
		goto aj
	}
	aAt = m.G1
	aAu = *(*int32)(unsafe.Add(a, uint32(aAt)+uint32(_consts[31])))
	hi = Fn2776(m, aAu)
	a = m.M
	if hi == 0 {
		jF = e6
		goto aj
	}
	aAv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	NW = Fn2976(m, aAv, hi)
	a = m.M
	if 0 <= NW {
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
	NL = m.Env.PyObject_IsTrue(m, e5)
	a = m.M
	if NL < 0 {
		goto gz
	}
	aAo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	oe = aAo
	NM = base.B2i32(NL == 0)
	goto ra
aj:
	fa = jF
	fb = 0
	fc = hh
	goto A
gO:
	OX = 0
	fa = OW
	fb = OX
	fc = OX
	goto A
gN:
	aAz = m.G1
	N6 = *(*int32)(unsafe.Add(a, uint32(aAz)+uint32(_consts[87])))
	uC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aAA = *(*int32)(unsafe.Add(a, uint32(uC)+4))
	N7 = *(*int32)(unsafe.Add(a, uint32(aAA)+72))
	if N7 == 0 {
		goto rc
	}
	aAB = m.T0[N7].(func(*base.Module, int32, int32) int32)(m, uC, N6)
	a = m.M
	e7 = aAB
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
	NX = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < NX {
		goto gP
	}
	NY = NX + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = NY
	if NY != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
gP:
	if NW != 0 {
		N2 = 0
		goto gQ
	}
	aAw = m.G1
	aAx = *(*int32)(unsafe.Add(a, uint32(aAw)+uint32(_consts[33])))
	hj = Fn2776(m, aAx)
	a = m.M
	if hj == 0 {
		OW = e6
		goto gO
	}
	aAy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	NZ = Fn2976(m, aAy, hj)
	a = m.M
	if 0 <= NZ {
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
	N3 = *(*int32)(unsafe.Add(a, uint32(uB)))
	if 1073741823 < N3 {
		goto gR
	}
	N4 = N3 + -1
	*(*int32)(unsafe.Add(a, uint32(uB))) = N4
	if N4 != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, uB)
	a = m.M
gR:
	N5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N5
	if N2 == N5 {
		og = aY
		goto av
	}
	goto gN
rf:
	N0 = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < N0 {
		goto gS
	}
	N1 = N0 + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = N1
	if N1 != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
gS:
	N2 = base.B2i32(NZ == 0)
	goto gQ
rc:
	aAC = m.Env.PyObject_GetAttr(m, uC, N6)
	a = m.M
	e7 = aAC
	goto rd
re:
	N8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < N8 {
		goto gT
	}
	N9 = N8 + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = N9
	if N9 != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
gT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aAD = m.G5
	if e7 != aAD {
		goto gU
	}
	e8 = 1602
	aAE = m.G1
	aAF = *(*int32)(unsafe.Add(a, uint32(aAE)+uint32(_consts[88])))
	dN = Fn2776(m, aAF)
	a = m.M
	if dN == 0 {
		jF = e8
		goto aj
	}
	aAG = m.G1
	Oa = *(*int32)(unsafe.Add(a, uint32(aAG)+uint32(_consts[89])))
	aAH = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	Ob = *(*int32)(unsafe.Add(a, uint32(aAH)+72))
	if Ob == 0 {
		goto rg
	}
	aAI = m.T0[Ob].(func(*base.Module, int32, int32) int32)(m, dN, Oa)
	a = m.M
	bA = aAI
rh:
	if bA != 0 {
		goto ri
	}
	fa = e8
	fb = dN
	fc = hh
	goto A
gV:
	Pc = e8
	Pd = OV
	Pe = 0
	Pf = bA
	goto fA
gU:
	aA2 = m.G1
	OI = *(*int32)(unsafe.Add(a, uint32(aA2)+uint32(_consts[87])))
	uN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aA3 = *(*int32)(unsafe.Add(a, uint32(uN)+4))
	OJ = *(*int32)(unsafe.Add(a, uint32(aA3)+72))
	if OJ == 0 {
		goto rj
	}
	aA4 = m.T0[OJ].(func(*base.Module, int32, int32) int32)(m, uN, OI)
	a = m.M
	bJ = aA4
rk:
	if bJ == 0 {
		goto gW
	}
	OK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < OK {
		goto rl
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = OK + 1
rl:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aY
	aA6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA6
	aA7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA7
	aA8 = m.G1
	aA9 = *(*int32)(unsafe.Add(a, uint32(aA8)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bJ
	OL = m.Env.PyObject_VectorcallMethod(m, aA9, b+48, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = OL
	OM = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < OM {
		cT = OL
		goto rm
	}
	uO = OM + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = uO
	if uO != 0 {
		OO = uO
		goto rn
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	ON = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ON {
		goto gX
	}
	OO = ON
rn:
	OP = OO + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = OP
	if OP != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
gX:
	aBa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cT = aBa
rm:
	if cT == 0 {
		goto gW
	}
	Fn2762(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aBb = m.G5
	if cT == aBb {
		goto ro
	}
	OQ = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < OQ {
		goto rp
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = OQ + 1
rp:
	uP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uP
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cT
	aBc = m.G1
	aBd = *(*int32)(unsafe.Add(a, uint32(aBc)+uint32(_consts[91])))
	OR = m.Env.PyObject_VectorcallMethod(m, aBd, b+48, int32(-2147483647), uP)
	a = m.M
	Fn2762(m, cT)
	a = m.M
	if OR != 0 {
		of = OR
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
	aAJ = m.Env.PyObject_GetAttr(m, dN, Oa)
	a = m.M
	bA = aAJ
	goto rh
ri:
	Oc = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < Oc {
		goto gY
	}
	Od = Oc + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = Od
	if Od != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
gY:
	aAK = m.G1
	aAL = *(*int32)(unsafe.Add(a, uint32(aAK)+uint32(_consts[88])))
	dO = Fn2776(m, aAL)
	a = m.M
	if dO == 0 {
		Oe = 0
		OZ = e8
		O0 = Oe
		O1 = Oe
		O2 = bA
		O3 = hh
		goto gB
	}
	aAM = m.G1
	Of = *(*int32)(unsafe.Add(a, uint32(aAM)+uint32(_consts[92])))
	aAN = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	Og = *(*int32)(unsafe.Add(a, uint32(aAN)+72))
	if Og == 0 {
		goto rq
	}
	aAO = m.T0[Og].(func(*base.Module, int32, int32) int32)(m, dO, Of)
	a = m.M
	cS = aAO
rr:
	if cS != 0 {
		goto rs
	}
	uD = 0
	O5 = e8
	O6 = uD
	O7 = uD
	O8 = bA
	O9 = uD
	Pa = dO
	Pb = hh
	goto gA
rq:
	aAP = m.Env.PyObject_GetAttr(m, dO, Of)
	a = m.M
	cS = aAP
	goto rr
rs:
	Oh = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < Oh {
		goto gZ
	}
	Oi = Oh + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = Oi
	if Oi != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
gZ:
	aAQ = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	aAR = m.G23
	if aAQ == aAR {
		goto rt
	}
	jC = cS
	On = -2147483647
	Oo = dn
	uG = 0
ru:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uG
	aAS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aAS
	hk = Fn2784(m, jC, Oo, On, 0)
	a = m.M
	Fn2762(m, uG)
	a = m.M
	Op = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < Op {
		goto g0
	}
	Oq = Op + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = Oq
	if Oq != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
g0:
	if hk != 0 {
		goto rv
	}
	OV = 0
	goto gV
rt:
	uE = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	uF = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	Oj = *(*int32)(unsafe.Add(a, uint32(uF)))
	if 1073741823 < Oj {
		goto rw
	}
	*(*int32)(unsafe.Add(a, uint32(uF))) = Oj + 1
rw:
	Ok = *(*int32)(unsafe.Add(a, uint32(uE)))
	if 1073741823 < Ok {
		goto rx
	}
	*(*int32)(unsafe.Add(a, uint32(uE))) = Ok + 1
rx:
	Ol = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < Ol {
		goto g1
	}
	Om = Ol + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = Om
	if Om != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
g1:
	jC = uE
	On = 2
	Oo = b + 48
	uG = uF
	goto ru
rv:
	aAT = m.G1
	aAU = *(*int32)(unsafe.Add(a, uint32(aAT)+uint32(_consts[93])))
	jD = m.Env.PyNumber_Add(m, hk, aAU)
	a = m.M
	if jD == 0 {
		OV = hk
		goto gV
	}
	Or = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < Or {
		goto g2
	}
	Os = Or + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = Os
	if Os != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
g2:
	aAV = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	aAW = m.G23
	if aAV == aAW {
		goto ry
	}
	uJ = 0
	jE = bA
	Ox = dn
	Oy = -2147483647
rz:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uJ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jD
	aAX = Fn2784(m, jE, Ox, Oy, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aAX
	Fn2762(m, uJ)
	a = m.M
	Oz = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < Oz {
		goto g3
	}
	OA = Oz + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = OA
	if OA != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
g3:
	OB = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < OB {
		goto g4
	}
	OC = OB + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = OC
	if OC != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
g4:
	uK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uK == 0 {
		OW = e8
		goto gO
	}
	aAY = m.G1
	OD = *(*int32)(unsafe.Add(a, uint32(aAY)+uint32(_consts[87])))
	uL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aAZ = *(*int32)(unsafe.Add(a, uint32(uL)+4))
	OE = *(*int32)(unsafe.Add(a, uint32(aAZ)+76))
	if OE == 0 {
		goto rA
	}
	aA0 = m.T0[OE].(func(*base.Module, int32, int32, int32) int32)(m, uL, OD, uK)
	a = m.M
	OF = aA0
rB:
	if OF < 0 {
		jG = e8
		goto ah
	}
	uM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	OG = *(*int32)(unsafe.Add(a, uint32(uM)))
	if 1073741823 < OG {
		goto g5
	}
	OH = OG + -1
	*(*int32)(unsafe.Add(a, uint32(uM))) = OH
	if OH != 0 {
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
	Ot = *(*int32)(unsafe.Add(a, uint32(uI)))
	if 1073741823 < Ot {
		goto rC
	}
	*(*int32)(unsafe.Add(a, uint32(uI))) = Ot + 1
rC:
	Ou = *(*int32)(unsafe.Add(a, uint32(uH)))
	if 1073741823 < Ou {
		goto rD
	}
	*(*int32)(unsafe.Add(a, uint32(uH))) = Ou + 1
rD:
	Ov = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < Ov {
		goto g6
	}
	Ow = Ov + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = Ow
	if Ow != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
g6:
	uJ = uI
	jE = uH
	Ox = b + 48
	Oy = 2
	goto rz
rA:
	aA1 = m.Env.PyObject_SetAttr(m, uL, OD, uK)
	a = m.M
	OF = aA1
	goto rB
rj:
	aA5 = m.Env.PyObject_GetAttr(m, uN, OI)
	a = m.M
	bJ = aA5
	goto rk
gW:
	jF = 1603
	goto aj
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = of
	OT = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < OT {
		goto g7
	}
	OU = OT + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = OU
	if OU != 0 {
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
	aBe = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(aBe)+uint32(_consts[56])))
	OS = *(*int32)(unsafe.Add(a, uint32(uQ)))
	if 1073741823 < OS {
		of = uQ
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(uQ))) = OS + 1
	aBf = m.G1
	aBg = *(*int32)(unsafe.Add(a, uint32(aBf)+uint32(_consts[56])))
	of = aBg
	goto bS
pR:
	if Po == 0 {
		goto pN
	}
	aBj = m.G1
	Pp = 0
	aBk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aBl = *(*int32)(unsafe.Add(a, uint32(aBj)+uint32(_consts[27])))
	fd = Fn3007(m, aBk, aBl, 1, Pp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fd
	if fd == 0 {
		Uh = 1607
		Ui = Pp
		goto fq
	}
	Pq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Pq {
		goto g8
	}
	Pr = Pq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Pr
	if Pr != 0 {
		goto g8
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g8:
	Ps = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ps
	aBm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	uT = Fn2992(m, a5, aBm, Ps)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = uT
	if uT != 0 {
		goto rE
	}
	fe = 0
	Pu = 1608
	Pv = fe
	Pw = fe
	Px = fe
	Py = fe
	Pz = fe
	PA = fe
	PB = fe
rF:
	PC = 0
	E = f
	F = r
	G = fd
	C = b
	H = c
	I = e
	J = p
	K = Pu
	L = i
	v = Pv
	w = Pw
	x = Px
	y = Py
	z = Pz
	A = PA
	N = d
	O = q
	P = n
	Q = o
	R = PB
	S = PC
	T = k
	U = l
	V = bC
	W = a5
	X = PC
	Y = bB
	Z = B
	aa = D
	ab = h
	goto a
rG:
	uV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	PD = *(*int32)(unsafe.Add(a, uint32(uV)))
	if 1073741823 < PD {
		goto g9
	}
	PE = PD + -1
	*(*int32)(unsafe.Add(a, uint32(uV))) = PE
	if PE != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, uV)
	a = m.M
g9:
	uW = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Pt
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	PF = *(*int32)(unsafe.Add(a, uint32(uW)))
	if 1073741823 < PF {
		goto ha
	}
	PG = PF + -1
	*(*int32)(unsafe.Add(a, uint32(uW))) = PG
	if PG != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, uW)
	a = m.M
ha:
	aBp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aBq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	oh = Fn2783(m, aBp, aBq)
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
	aBn = m.G1
	aBo = *(*int32)(unsafe.Add(a, uint32(aBn)+uint32(_consts[27])))
	Pt = Fn3007(m, uT, aBo, 1, uU)
	a = m.M
	if Pt != 0 {
		goto rG
	}
	hm = 0
	Pu = 1608
	Pv = hm
	Pw = hm
	Px = hm
	Py = hm
	Pz = hm
	PA = hm
	PB = uU
	goto rF
rH:
	PH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < PH {
		bK = a5
		aZ = oh
		bL = bB
		ad = fd
		bM = bC
		goto au
	}
	PI = PH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = PI
	if PI != 0 {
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
	aBx = m.G1
	aBy = *(*int32)(unsafe.Add(a, uint32(aBx)+uint32(_consts[94])))
	dQ = m.T0[PO].(func(*base.Module, int32, int32) int32)(m, PL, aBy)
	a = m.M
	if dQ == 0 {
		TU = r
		TV = jN
		TW = jM
		goto fu
	}
	aBz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aBA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hn = Fn3026(m, aBz, aBA)
	a = m.M
	if hn == 0 {
		T2 = r
		T3 = jN
		T4 = jM
		T5 = 0
		T6 = dQ
		goto fs
	}
	aBB = m.G1
	aBC = *(*int32)(unsafe.Add(a, uint32(aBB)+uint32(_consts[27])))
	cU = Fn2918(m, hn, aBC, 1, 0)
	a = m.M
	if cU == 0 {
		PP = 0
		vA = r
		vB = jN
		vC = PP
		vD = PP
		vE = dQ
		vF = hn
		goto bK
	}
	PQ = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < PQ {
		goto hb
	}
	PR = PQ + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = PR
	if PR != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
hb:
	uZ = *(*int32)(unsafe.Add(a, uint32(j)))
	PS = *(*int32)(unsafe.Add(a, uint32(uZ)))
	if 1073741823 < PS {
		b8 = uZ
		goto rI
	}
	*(*int32)(unsafe.Add(a, uint32(uZ))) = PS + 1
	aBD = *(*int32)(unsafe.Add(a, uint32(j)))
	b8 = aBD
rI:
	PT = Fn2963(m, cU, b8)
	a = m.M
	if !(0 <= PT) {
		vA = r
		vB = jN
		vC = cU
		vD = 0
		vE = dQ
		vF = b8
		goto bK
	}
	if PT == 0 {
		goto rJ
	}
	PU = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < PU {
		goto rK
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = PU + 1
rK:
	aBE = *(*int32)(unsafe.Add(a, uint32(b8)))
	oi = cU
	u0 = aBE
rL:
	if 1073741823 < u0 {
		fg = oi
		goto bT
	}
	PX = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = PX
	if PX != 0 {
		fg = oi
		goto bT
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	fg = oi
bT:
	PY = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < PY {
		goto hc
	}
	PZ = PY + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = PZ
	if PZ != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
hc:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fg
	aBF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aBF
	aBG = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aBG
	aBH = m.G1
	aBI = *(*int32)(unsafe.Add(a, uint32(aBH)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dQ
	P0 = 0
	b9 = m.Env.PyObject_VectorcallMethod(m, aBI, b+48, int32(-2147483644), P0)
	a = m.M
	aBJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2762(m, aBJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P0
	P1 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < P1 {
		goto hd
	}
	P2 = P1 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = P2
	if P2 != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
hd:
	P3 = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < P3 {
		goto he
	}
	P4 = P3 + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = P4
	if P4 != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
he:
	if b9 != 0 {
		goto rM
	}
	Uh = jN
	Ui = 0
	goto fq
rJ:
	PV = *(*int32)(unsafe.Add(a, uint32(b8)))
	if !(PV <= 1073741823) {
		fg = b8
		goto bT
	}
	PW = PV + 1
	*(*int32)(unsafe.Add(a, uint32(b8))) = PW
	oi = b8
	u0 = PW
	goto rL
rM:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b9
	Fn2762(m, r)
	a = m.M
	aBK = m.G1
	aBL = *(*int32)(unsafe.Add(a, uint32(aBK)+uint32(_consts[56])))
	P5 = Fn3008(m, b9, aBL)
	a = m.M
	if !(0 <= P5) {
		TU = b9
		TV = 1613
		TW = 0
		goto fu
	}
	if P5 == 0 {
		jZ = d
		goto af
	}
	jO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P6 = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < P6 {
		goto rN
	}
	*(*int32)(unsafe.Add(a, uint32(jO))) = P6 + 1
rN:
	aBM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jP = 0
	jQ = Fn2919(m, aBM, jP, jP, b+92, ac, jP, jP, jP)
	a = m.M
	if jQ == 0 {
		jR = 0
		T8 = b9
		T9 = 1613
		Ua = jR
		Ub = jR
		Uc = jR
		Ud = jR
		Ue = jR
		Uf = jO
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jO
	aBN = m.G1
	aBO = *(*int32)(unsafe.Add(a, uint32(aBN)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jQ
	ca = m.Env.PyObject_VectorcallMethod(m, aBO, b+48, int32(-2147483646), int32(0))
	a = m.M
	Fn2762(m, jO)
	a = m.M
	P7 = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < P7 {
		goto hf
	}
	P8 = P7 + -1
	*(*int32)(unsafe.Add(a, uint32(jQ))) = P8
	if P8 != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, jQ)
	a = m.M
hf:
	P9 = 0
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
		gn = P9
		gp = bC
		gq = a5
		gr = bB
		goto w
	}
	aBP = m.G9
	if ca == aBP {
		goto hg
	}
	aBQ = m.G10
	if ca == aBQ {
		goto hg
	}
	aBR = m.G5
	if ca != aBR {
		goto rO
	}
hg:
	aBS = m.G9
	TL = base.B2i32(ca == aBS)
	goto fw
rO:
	Qa = m.Env.PyObject_IsTrue(m, ca)
	a = m.M
	if 0 <= Qa {
		TL = Qa
		goto fw
	}
	TX = b9
	TY = 1613
	TZ = 0
	T1 = ca
	goto ft
hh:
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
	aof = TI
	aog = bM
	aoh = bK
	aoi = TJ
	aoj = aZ
	aok = bL
	aol = TK
	goto cv
B:
	jY = 0
	Ty = fu
	Tz = fv
	TA = fw
	TB = fx
	TC = fy
	TD = jY
	TE = jY
	TF = jY
	TG = d
	TH = jY
	TI = jY
	TJ = fz
	TK = fA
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
	Tx = 0
	hP = hL
	hQ = hM
	hR = Tx
	hS = Tx
	hT = hN
	hU = hO
	goto M
hi:
	Ty = Tl
	Tz = Tm
	TA = Tn
	TB = To
	TC = Tp
	TD = Tq
	TE = Tr
	TF = Ts
	TG = Tt
	TH = 0
	TI = Tu
	TJ = Tv
	TK = Tw
	goto hh
bU:
	oL = 0
	Tl = vr
	Tm = vs
	Tn = vt
	To = vu
	Tp = oL
	Tq = oL
	Tr = oL
	Ts = oL
	Tt = d
	Tu = vv
	Tv = vw
	Tw = vx
	goto hi
O:
	Tk = 0
	vr = hG
	vs = hH
	vt = Tk
	vu = Tk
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
	Tj = 0
	fn = vq
	fo = Tj
	fp = Tj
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
	K = Ta
	L = i
	v = Tb
	w = Tc
	x = Td
	y = Te
	z = Tf
	A = Tg
	N = d
	O = q
	P = n
	Q = o
	R = Th
	S = Ti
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
	Ta = S6
	Tb = S7
	Tc = S8
	Td = S9
	Te = jW
	Tf = jW
	Tg = jW
	Th = jW
	Ti = jW
	goto hj
hl:
	S6 = S3
	S7 = S4
	S8 = S5
	S9 = 0
	goto hk
hm:
	fm = 0
	Ta = S1
	Tb = fm
	Tc = fm
	Td = fm
	Te = fm
	Tf = fm
	Tg = fm
	Th = fm
	Ti = S2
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
	aDC = m.G1
	aDD = *(*int32)(unsafe.Add(a, uint32(aDC)+uint32(_consts[8])))
	SR = 0
	SS = Fn2945(m, al, aDD, SR)
	a = m.M
	if SR <= SS {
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
	aBZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Qk = Fn3023(m, ad, aBZ)
	a = m.M
	if ol <= Qk {
		goto rQ
	}
	dX = 1629
	dY = ol
	goto s
pM:
	Qb = Fn2976(m, ho, aZ)
	a = m.M
	if !(0 <= Qb) {
		fn = 1622
		fo = 0
		fp = ho
		goto D
	}
	Qc = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < Qc {
		goto hn
	}
	Qd = Qc + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = Qd
	if Qd != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
hn:
	if Qb == 0 {
		goto rR
	}
	aBU = m.G1
	aBV = *(*int32)(unsafe.Add(a, uint32(aBU)+uint32(_consts[27])))
	Qe = 1
	oj = Fn2918(m, ad, aBV, Qe, Qe)
	a = m.M
	if oj != 0 {
		goto rS
	}
	dX = 1624
	dY = 0
	goto s
rR:
	aBW = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(aBW)+uint32(_consts[8])))
	Qh = *(*int32)(unsafe.Add(a, uint32(u1)))
	if 1073741823 < Qh {
		ok = u1
		goto rT
	}
	*(*int32)(unsafe.Add(a, uint32(u1))) = Qh + 1
	aBX = m.G1
	aBY = *(*int32)(unsafe.Add(a, uint32(aBX)+uint32(_consts[8])))
	ok = aBY
rT:
	Qi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < Qi {
		ao = f
		ap = h
		al = ok
		goto d
	}
	Qj = Qi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = Qj
	if Qj == 0 {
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
	Qf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < Qf {
		ao = f
		ap = h
		al = oj
		goto d
	}
	Qg = Qf + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = Qg
	if Qg == 0 {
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
	if Qk == 0 {
		goto rU
	}
	aB0 = m.G1
	aB1 = *(*int32)(unsafe.Add(a, uint32(aB0)+uint32(_consts[27])))
	Ql = 1
	ae = Fn2918(m, ad, aB1, Ql, Ql)
	a = m.M
	if ae != 0 {
		goto rV
	}
	dX = 1631
	dY = ol
	goto s
rU:
	aCB = m.G1
	aCC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aCD = *(*int32)(unsafe.Add(a, uint32(aCB)+uint32(_consts[27])))
	hu = Fn2918(m, aCC, aCD, 1, 0)
	a = m.M
	if hu != 0 {
		goto rW
	}
	vq = 1658
	goto bV
rV:
	Qm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < Qm {
		goto ho
	}
	Qn = Qm + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = Qn
	if Qn != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ho:
	aB2 = m.G1
	aB3 = *(*int32)(unsafe.Add(a, uint32(aB2)+uint32(_consts[31])))
	hp = Fn2776(m, aB3)
	a = m.M
	if hp == 0 {
		hG = f
		hH = 1635
		hI = ol
		hJ = h
		hK = ae
		goto O
	}
	Qo = Fn2976(m, aZ, hp)
	a = m.M
	if !(0 <= Qo) {
		hP = f
		hQ = 1635
		hR = 0
		hS = hp
		hT = h
		hU = ae
		goto M
	}
	Qp = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < Qp {
		goto hp
	}
	Qq = Qp + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = Qq
	if Qq != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
hp:
	if Qo == 0 {
		goto rX
	}
	aB4 = m.G1
	aB5 = *(*int32)(unsafe.Add(a, uint32(aB4)+uint32(_consts[75])))
	hq = Fn2776(m, aB5)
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
	Qv = 1640
	aB6 = m.G1
	aB7 = *(*int32)(unsafe.Add(a, uint32(aB6)+uint32(_consts[33])))
	hr = Fn2776(m, aB7)
	a = m.M
	if hr != 0 {
		goto rZ
	}
	hG = f
	hH = Qv
	hI = 0
	hJ = h
	hK = ae
	goto O
rY:
	om = Fn3027(m, h, hq)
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
	Qr = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < Qr {
		goto hq
	}
	Qs = Qr + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = Qs
	if Qs != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
hq:
	Qt = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(Qt <= 1073741823) {
		ao = f
		ap = om
		al = ae
		goto d
	}
	Qu = Qt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Qu
	if Qu == 0 {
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
	Qw = Fn2976(m, aZ, hr)
	a = m.M
	if !(0 <= Qw) {
		Qx = 0
		fu = f
		fv = Qv
		fw = Qx
		fx = Qx
		fy = hr
		fz = h
		fA = ae
		goto B
	}
	Qy = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < Qy {
		goto hr
	}
	Qz = Qy + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = Qz
	if Qz != 0 {
		goto hr
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
hr:
	if Qw == 0 {
		goto r0
	}
	aB8 = m.G1
	aB9 = *(*int32)(unsafe.Add(a, uint32(aB8)+uint32(_consts[76])))
	hs = Fn2776(m, aB9)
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
	aCa = m.G1
	aCb = *(*int32)(unsafe.Add(a, uint32(aCa)+uint32(_consts[77])))
	QF = m.Env.PySequence_Contains(m, aCb, aZ)
	a = m.M
	if oo <= QF {
		goto r2
	}
	hG = f
	hH = 1644
	hI = oo
	hJ = h
	hK = ae
	goto O
r1:
	on = Fn3027(m, h, hs)
	a = m.M
	if on == 0 {
		QA = 0
		fu = f
		fv = 1641
		fw = QA
		fx = QA
		fy = hs
		fz = h
		fA = ae
		goto B
	}
	QB = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < QB {
		goto hs
	}
	QC = QB + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = QC
	if QC != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
hs:
	QD = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(QD <= 1073741823) {
		ao = f
		ap = on
		al = ae
		goto d
	}
	QE = QD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = QE
	if QE == 0 {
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
	if QF != 1 {
		goto r3
	}
	aCc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aCd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u2 = Fn3026(m, aCc, aCd)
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
	aCy = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(aCy)+uint32(_consts[8])))
	Q7 = *(*int32)(unsafe.Add(a, uint32(u7)))
	if 1073741823 < Q7 {
		os = u7
		goto r5
	}
	*(*int32)(unsafe.Add(a, uint32(u7))) = Q7 + 1
	aCz = m.G1
	aCA = *(*int32)(unsafe.Add(a, uint32(aCz)+uint32(_consts[8])))
	os = aCA
r5:
	Q8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if Q8 <= 1073741823 {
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
	aCe = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(aCe)+uint32(_consts[74])))
	QG = *(*int32)(unsafe.Add(a, uint32(u3)))
	if 1073741823 < QG {
		QH = u3
		goto r7
	}
	*(*int32)(unsafe.Add(a, uint32(u3))) = QG + 1
	aCf = m.G1
	aCg = *(*int32)(unsafe.Add(a, uint32(aCf)+uint32(_consts[74])))
	QH = aCg
r7:
	*(*int32)(unsafe.Add(a, uint32(dR)+20)) = u2
	*(*int32)(unsafe.Add(a, uint32(dR)+16)) = QH
	op = Fn2832(m, B, dR, 0)
	a = m.M
	if op == 0 {
		QI = 0
		fu = f
		fv = 1645
		fw = QI
		fx = QI
		fy = dR
		fz = h
		fA = ae
		goto B
	}
	QJ = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < QJ {
		goto ht
	}
	QK = QJ + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = QK
	if QK != 0 {
		goto ht
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
ht:
	QL = *(*int32)(unsafe.Add(a, uint32(op)))
	if 1073741823 < QL {
		goto hu
	}
	QM = QL + -1
	*(*int32)(unsafe.Add(a, uint32(op))) = QM
	if QM != 0 {
		goto hu
	}
	m.Env.X_Py_Dealloc(m, op)
	a = m.M
hu:
	aCh = m.G1
	QN = *(*int32)(unsafe.Add(a, uint32(aCh)+uint32(_consts[51])))
	u4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aCi = *(*int32)(unsafe.Add(a, uint32(u4)+4))
	QO = *(*int32)(unsafe.Add(a, uint32(aCi)+72))
	if QO == 0 {
		goto r8
	}
	aCj = m.T0[QO].(func(*base.Module, int32, int32) int32)(m, u4, QN)
	a = m.M
	cV = aCj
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
	aCk = m.Env.PyObject_GetAttr(m, u4, QN)
	a = m.M
	cV = aCk
	goto r9
sa:
	aCl = m.G1
	QP = *(*int32)(unsafe.Add(a, uint32(aCl)+uint32(_consts[53])))
	aCm = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	QQ = *(*int32)(unsafe.Add(a, uint32(aCm)+72))
	if QQ == 0 {
		goto sb
	}
	aCn = m.T0[QQ].(func(*base.Module, int32, int32) int32)(m, cV, QP)
	a = m.M
	fj = aCn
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
	aCo = m.Env.PyObject_GetAttr(m, cV, QP)
	a = m.M
	fj = aCo
	goto sc
sd:
	QR = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < QR {
		goto hv
	}
	QS = QR + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = QS
	if QS != 0 {
		goto hv
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
hv:
	aCp = m.G1
	aCq = *(*int32)(unsafe.Add(a, uint32(aCp)+uint32(_consts[96])))
	oq = Fn2832(m, fj, aCq, 0)
	a = m.M
	if oq == 0 {
		QT = 0
		fu = f
		fv = 1646
		fw = QT
		fx = QT
		fy = fj
		fz = h
		fA = ae
		goto B
	}
	QU = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < QU {
		goto hw
	}
	QV = QU + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = QV
	if QV != 0 {
		goto hw
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
hw:
	QW = *(*int32)(unsafe.Add(a, uint32(oq)))
	if 1073741823 < QW {
		goto hx
	}
	QX = QW + -1
	*(*int32)(unsafe.Add(a, uint32(oq))) = QX
	if QX != 0 {
		goto hx
	}
	m.Env.X_Py_Dealloc(m, oq)
	a = m.M
hx:
	u5 = 0
	aCr = m.G1
	aCs = *(*int32)(unsafe.Add(a, uint32(aCr)+uint32(_consts[75])))
	ht = Fn2776(m, aCs)
	a = m.M
	if ht == 0 {
		hG = f
		hH = 1647
		hI = u5
		hJ = h
		hK = ae
		goto O
	}
	jS = Fn3027(m, h, ht)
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
	QY = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < QY {
		goto hy
	}
	QZ = QY + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = QZ
	if QZ != 0 {
		goto hy
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
hy:
	Q0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q0 {
		goto hz
	}
	Q1 = Q0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q1
	if Q1 != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
hz:
	aCt = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(aCt)+uint32(_consts[8])))
	Q2 = *(*int32)(unsafe.Add(a, uint32(u6)))
	if 1073741823 < Q2 {
		jT = u6
		goto se
	}
	*(*int32)(unsafe.Add(a, uint32(u6))) = Q2 + 1
	aCu = m.G1
	aCv = *(*int32)(unsafe.Add(a, uint32(aCu)+uint32(_consts[8])))
	jT = aCv
se:
	Q3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < Q3 {
		goto hA
	}
	Q4 = Q3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = Q4
	if Q4 != 0 {
		goto hA
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
hA:
	aCw = m.G1
	aCx = *(*int32)(unsafe.Add(a, uint32(aCw)+uint32(_consts[37])))
	or = Fn2776(m, aCx)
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
	Q5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(Q5 <= 1073741823) {
		ao = or
		ap = jS
		al = jT
		goto d
	}
	Q6 = Q5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q6
	if Q6 == 0 {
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
	Q9 = Q8 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = Q9
	if Q9 == 0 {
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
	Ra = Fn3023(m, ad, hu)
	a = m.M
	if !(0 <= Ra) {
		Rb = 0
		fq = 1658
		fr = Rb
		fs = Rb
		ft = hu
		goto C
	}
	Rc = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < Rc {
		goto hB
	}
	Rd = Rc + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = Rd
	if Rd != 0 {
		goto hB
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
hB:
	if Ra == 0 {
		ao = f
		ap = h
		al = ad
		goto d
	}
	u8 = 1661
	aCE = m.G1
	aCF = *(*int32)(unsafe.Add(a, uint32(aCE)+uint32(_consts[75])))
	hv = Fn2776(m, aCF)
	a = m.M
	if hv == 0 {
		oK = u8
		goto aw
	}
	cb = Fn3024(m, h, hv, 0)
	a = m.M
	if cb == 0 {
		Re = 0
		fq = u8
		fr = Re
		fs = Re
		ft = hv
		goto C
	}
	Rf = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < Rf {
		goto hC
	}
	Rg = Rf + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = Rg
	if Rg != 0 {
		goto hC
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
hC:
	aCG = m.G9
	if cb == aCG {
		goto hD
	}
	aCH = m.G10
	if cb == aCH {
		goto hD
	}
	aCI = m.G5
	if cb != aCI {
		goto sf
	}
hD:
	aCJ = m.G9
	Ri = base.B2i32(cb == aCJ)
sg:
	Rj = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < Rj {
		goto hE
	}
	Rk = Rj + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = Rk
	if Rk != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
hE:
	if Ri == 0 {
		goto sh
	}
	Rl = 1663
	aCK = m.G1
	aCL = *(*int32)(unsafe.Add(a, uint32(aCK)+uint32(_consts[32])))
	hw = Fn2776(m, aCL)
	a = m.M
	if hw == 0 {
		oK = Rl
		goto aw
	}
	Rm = Fn2976(m, aZ, hw)
	a = m.M
	if 0 <= Rm {
		goto si
	}
	fn = Rl
	fo = 0
	fp = hw
	goto D
sf:
	Rh = m.Env.PyObject_IsTrue(m, cb)
	a = m.M
	if 0 <= Rh {
		Ri = Rh
		goto sg
	}
	fn = u8
	fo = 0
	fp = cb
	goto D
sh:
	vi = 1689
	aDf = m.G1
	aDg = *(*int32)(unsafe.Add(a, uint32(aDf)+uint32(_consts[76])))
	hB = Fn2776(m, aDg)
	a = m.M
	if hB == 0 {
		oK = vi
		goto aw
	}
	cc = Fn3024(m, h, hB, 0)
	a = m.M
	if cc != 0 {
		goto sj
	}
	fn = vi
	fo = 0
	fp = hB
	goto D
si:
	Rn = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < Rn {
		goto hF
	}
	Ro = Rn + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = Ro
	if Ro != 0 {
		goto hF
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
hF:
	if Rm == 0 {
		goto sk
	}
	aCM = m.G1
	aCN = *(*int32)(unsafe.Add(a, uint32(aCM)+uint32(_consts[75])))
	hx = Fn2776(m, aCN)
	a = m.M
	if hx != 0 {
		goto sl
	}
	vq = 1665
	goto bV
sk:
	aDa = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(aDa)+uint32(_consts[8])))
	R3 = *(*int32)(unsafe.Add(a, uint32(vh)))
	if 1073741823 < R3 {
		fk = vh
		goto sm
	}
	*(*int32)(unsafe.Add(a, uint32(vh))) = R3 + 1
	aDb = m.G1
	aDc = *(*int32)(unsafe.Add(a, uint32(aDb)+uint32(_consts[8])))
	fk = aDc
sm:
	R4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < R4 {
		goto hG
	}
	R5 = R4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = R5
	if R5 != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
hG:
	aDd = m.G1
	aDe = *(*int32)(unsafe.Add(a, uint32(aDd)+uint32(_consts[75])))
	hz = Fn2776(m, aDe)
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
	Rp = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < Rp {
		goto hH
	}
	Rq = Rp + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = Rq
	if Rq != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
hH:
	jU = Fn3024(m, h, hy, 1)
	a = m.M
	if jU == 0 {
		Rr = 0
		fq = 1665
		fr = Rr
		fs = Rr
		ft = hy
		goto C
	}
	Rs = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < Rs {
		goto hI
	}
	Rt = Rs + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = Rt
	if Rt != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
hI:
	Ru = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Ru {
		goto hJ
	}
	Rv = Ru + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Rv
	if Rv != 0 {
		goto hJ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
hJ:
	aCO = *(*int32)(unsafe.Add(a, uint32(j)))
	u9 = Fn2993(m, aCO, ad)
	a = m.M
	if u9 == 0 {
		Rw = 0
		S3 = 1668
		S4 = Rw
		S5 = Rw
		goto hl
	}
	dT = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dT == 0 {
		S3 = 1668
		S4 = 0
		S5 = u9
		goto hl
	}
	aCP = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(aCP)+uint32(_consts[74])))
	Rx = *(*int32)(unsafe.Add(a, uint32(va)))
	if 1073741823 < Rx {
		Ry = va
		goto so
	}
	*(*int32)(unsafe.Add(a, uint32(va))) = Rx + 1
	aCQ = m.G1
	aCR = *(*int32)(unsafe.Add(a, uint32(aCQ)+uint32(_consts[74])))
	Ry = aCR
so:
	*(*int32)(unsafe.Add(a, uint32(dT)+20)) = u9
	*(*int32)(unsafe.Add(a, uint32(dT)+16)) = Ry
	ot = Fn2832(m, B, dT, 0)
	a = m.M
	if ot == 0 {
		Rz = 0
		S6 = 1668
		S7 = Rz
		S8 = Rz
		S9 = dT
		goto hk
	}
	RA = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < RA {
		goto hK
	}
	RB = RA + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = RB
	if RB != 0 {
		goto hK
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
hK:
	RC = *(*int32)(unsafe.Add(a, uint32(ot)))
	if 1073741823 < RC {
		goto hL
	}
	RD = RC + -1
	*(*int32)(unsafe.Add(a, uint32(ot))) = RD
	if RD != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, ot)
	a = m.M
hL:
	ou = *(*int32)(unsafe.Add(a, uint32(c)+32))
	RE = *(*int32)(unsafe.Add(a, uint32(ou)))
	if 1073741823 < RE {
		goto sp
	}
	*(*int32)(unsafe.Add(a, uint32(ou))) = RE + 1
sp:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ou
	RF = m.G1
	aCS = *(*int32)(unsafe.Add(a, uint32(RF)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aCS
	RG = 0
	aCT = *(*int32)(unsafe.Add(a, uint32(RF)+uint32(_consts[42])))
	ov = m.Env.PyObject_VectorcallMethod(m, aCT, b+48, int32(-2147483646), RG)
	a = m.M
	Fn2762(m, ou)
	a = m.M
	if ov == 0 {
		S1 = 1671
		S2 = RG
		goto hm
	}
	RH = *(*int32)(unsafe.Add(a, uint32(ov)))
	if 1073741823 < RH {
		goto hM
	}
	RI = RH + -1
	*(*int32)(unsafe.Add(a, uint32(ov))) = RI
	if RI != 0 {
		goto hM
	}
	m.Env.X_Py_Dealloc(m, ov)
	a = m.M
hM:
	ow = *(*int32)(unsafe.Add(a, uint32(c)+32))
	RJ = *(*int32)(unsafe.Add(a, uint32(ow)))
	if 1073741823 < RJ {
		goto sq
	}
	*(*int32)(unsafe.Add(a, uint32(ow))) = RJ + 1
sq:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ow
	RK = m.G1
	aCU = *(*int32)(unsafe.Add(a, uint32(RK)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aCU
	ox = 0
	aCV = *(*int32)(unsafe.Add(a, uint32(RK)+uint32(_consts[42])))
	oy = m.Env.PyObject_VectorcallMethod(m, aCV, b+48, int32(-2147483646), ox)
	a = m.M
	Fn2762(m, ow)
	a = m.M
	if oy == 0 {
		S1 = 1672
		S2 = ox
		goto hm
	}
	RL = *(*int32)(unsafe.Add(a, uint32(oy)))
	if 1073741823 < RL {
		goto hN
	}
	RM = RL + -1
	*(*int32)(unsafe.Add(a, uint32(oy))) = RM
	if RM != 0 {
		goto hN
	}
	m.Env.X_Py_Dealloc(m, oy)
	a = m.M
hN:
	aCW = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(aCW)+uint32(_consts[8])))
	RN = *(*int32)(unsafe.Add(a, uint32(vb)))
	if 1073741823 < RN {
		oz = vb
		goto sr
	}
	*(*int32)(unsafe.Add(a, uint32(vb))) = RN + 1
	aCX = m.G1
	aCY = *(*int32)(unsafe.Add(a, uint32(aCX)+uint32(_consts[8])))
	oz = aCY
sr:
	RO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < RO {
		goto hO
	}
	RP = RO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = RP
	if RP != 0 {
		goto hO
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
hO:
	aCZ = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(aCZ)+uint32(_consts[8])))
	RQ = *(*int32)(unsafe.Add(a, uint32(vc)))
	if 1073741823 < RQ {
		RR = vc
		goto ss
	}
	*(*int32)(unsafe.Add(a, uint32(vc))) = RQ + 1
	aC0 = m.G1
	aC1 = *(*int32)(unsafe.Add(a, uint32(aC0)+uint32(_consts[8])))
	RR = aC1
ss:
	vd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = RR
	RS = *(*int32)(unsafe.Add(a, uint32(vd)))
	if 1073741823 < RS {
		goto hP
	}
	RT = RS + -1
	*(*int32)(unsafe.Add(a, uint32(vd))) = RT
	if RT != 0 {
		goto hP
	}
	m.Env.X_Py_Dealloc(m, vd)
	a = m.M
hP:
	aC2 = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(aC2)+uint32(_consts[8])))
	RU = *(*int32)(unsafe.Add(a, uint32(ve)))
	if 1073741823 < RU {
		oA = ve
		goto st
	}
	*(*int32)(unsafe.Add(a, uint32(ve))) = RU + 1
	aC3 = m.G1
	aC4 = *(*int32)(unsafe.Add(a, uint32(aC3)+uint32(_consts[8])))
	oA = aC4
st:
	RV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < RV {
		goto hQ
	}
	RW = RV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = RW
	if RW != 0 {
		goto hQ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
hQ:
	aC5 = m.G1
	aC6 = *(*int32)(unsafe.Add(a, uint32(aC5)+uint32(_consts[40])))
	vf = Fn2776(m, aC6)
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
	RX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < RX {
		goto hR
	}
	RY = RX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = RY
	if RY != 0 {
		goto hR
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
hR:
	aC7 = m.G1
	aC8 = *(*int32)(unsafe.Add(a, uint32(j)))
	aC9 = *(*int32)(unsafe.Add(a, uint32(aC7)+uint32(_consts[27])))
	RZ = 1
	R0 = Fn2918(m, aC8, aC9, RZ, RZ)
	a = m.M
	if R0 == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(j))) = R0
	R1 = *(*int32)(unsafe.Add(a, uint32(vg)))
	if 1073741823 < R1 {
		goto bW
	}
	R2 = R1 + -1
	*(*int32)(unsafe.Add(a, uint32(vg))) = R2
	if R2 != 0 {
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
	R6 = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < R6 {
		goto hS
	}
	R7 = R6 + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = R7
	if R7 != 0 {
		goto hS
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
hS:
	oB = Fn3024(m, h, hA, 1)
	a = m.M
	if oB == 0 {
		R8 = 0
		fu = f
		fv = 1685
		fw = R8
		fx = R8
		fy = hA
		fz = h
		fA = fk
		goto B
	}
	R9 = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < R9 {
		goto hT
	}
	Sa = R9 + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = Sa
	if Sa != 0 {
		goto hT
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
hT:
	Sb = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(Sb <= 1073741823) {
		ao = f
		ap = oB
		al = fk
		goto d
	}
	Sc = Sb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Sc
	if Sc == 0 {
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
	Sd = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < Sd {
		goto hU
	}
	Se = Sd + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = Se
	if Se != 0 {
		goto hU
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
hU:
	aDh = m.G9
	if cc == aDh {
		goto hV
	}
	aDi = m.G10
	if cc == aDi {
		goto hV
	}
	aDj = m.G5
	if cc != aDj {
		goto su
	}
hV:
	aDk = m.G9
	Sh = base.B2i32(cc == aDk)
sv:
	Si = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < Si {
		goto hW
	}
	Sj = Si + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = Sj
	if Sj != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
hW:
	if Sh != 0 {
		goto sw
	}
	ao = f
	ap = h
	al = ad
	goto d
su:
	Sf = m.Env.PyObject_IsTrue(m, cc)
	a = m.M
	if 0 <= Sf {
		Sh = Sf
		goto sv
	}
	Sg = 0
	fq = vi
	fr = Sg
	fs = Sg
	ft = cc
	goto C
sw:
	Sk = 1691
	aDl = m.G1
	aDm = *(*int32)(unsafe.Add(a, uint32(aDl)+uint32(_consts[33])))
	hC = Fn2776(m, aDm)
	a = m.M
	if hC == 0 {
		oK = Sk
		goto aw
	}
	Sl = Fn2976(m, aZ, hC)
	a = m.M
	if !(0 <= Sl) {
		Sm = 0
		fq = Sk
		fr = Sm
		fs = Sm
		ft = hC
		goto C
	}
	Sn = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < Sn {
		goto hX
	}
	So = Sn + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = So
	if So != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
hX:
	if Sl == 0 {
		goto sx
	}
	aDn = *(*int32)(unsafe.Add(a, uint32(j)))
	vj = Fn2993(m, aDn, ad)
	a = m.M
	if vj != 0 {
		goto sy
	}
	vq = 1693
	goto bV
sx:
	aDx = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(aDx)+uint32(_consts[8])))
	SH = *(*int32)(unsafe.Add(a, uint32(vm)))
	if 1073741823 < SH {
		fl = vm
		goto sz
	}
	*(*int32)(unsafe.Add(a, uint32(vm))) = SH + 1
	aDy = m.G1
	aDz = *(*int32)(unsafe.Add(a, uint32(aDy)+uint32(_consts[8])))
	fl = aDz
sz:
	SI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < SI {
		goto hY
	}
	SJ = SI + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = SJ
	if SJ != 0 {
		goto hY
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
hY:
	aDA = m.G1
	aDB = *(*int32)(unsafe.Add(a, uint32(aDA)+uint32(_consts[76])))
	hD = Fn2776(m, aDB)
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
		Sp = 0
		fq = 1693
		fr = Sp
		fs = Sp
		ft = vj
		goto C
	}
	aDo = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(aDo)+uint32(_consts[74])))
	Sq = *(*int32)(unsafe.Add(a, uint32(vk)))
	if 1073741823 < Sq {
		Sr = vk
		goto sB
	}
	*(*int32)(unsafe.Add(a, uint32(vk))) = Sq + 1
	aDp = m.G1
	aDq = *(*int32)(unsafe.Add(a, uint32(aDp)+uint32(_consts[74])))
	Sr = aDq
sB:
	*(*int32)(unsafe.Add(a, uint32(dW)+20)) = vj
	*(*int32)(unsafe.Add(a, uint32(dW)+16)) = Sr
	oC = Fn2832(m, B, dW, 0)
	a = m.M
	if oC == 0 {
		fn = 1693
		fo = 0
		fp = dW
		goto D
	}
	Ss = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < Ss {
		goto hZ
	}
	St = Ss + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = St
	if St != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
hZ:
	Su = *(*int32)(unsafe.Add(a, uint32(oC)))
	if 1073741823 < Su {
		goto h0
	}
	Sv = Su + -1
	*(*int32)(unsafe.Add(a, uint32(oC))) = Sv
	if Sv != 0 {
		goto h0
	}
	m.Env.X_Py_Dealloc(m, oC)
	a = m.M
h0:
	oD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Sw = *(*int32)(unsafe.Add(a, uint32(oD)))
	if 1073741823 < Sw {
		goto sC
	}
	*(*int32)(unsafe.Add(a, uint32(oD))) = Sw + 1
sC:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oD
	Sx = m.G1
	aDr = *(*int32)(unsafe.Add(a, uint32(Sx)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aDr
	Sy = 0
	aDs = *(*int32)(unsafe.Add(a, uint32(Sx)+uint32(_consts[42])))
	oE = m.Env.PyObject_VectorcallMethod(m, aDs, b+48, int32(-2147483646), Sy)
	a = m.M
	Fn2762(m, oD)
	a = m.M
	if oE == 0 {
		dX = 1696
		dY = Sy
		goto s
	}
	Sz = *(*int32)(unsafe.Add(a, uint32(oE)))
	if 1073741823 < Sz {
		goto h1
	}
	SA = Sz + -1
	*(*int32)(unsafe.Add(a, uint32(oE))) = SA
	if SA != 0 {
		goto h1
	}
	m.Env.X_Py_Dealloc(m, oE)
	a = m.M
h1:
	oF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	SB = *(*int32)(unsafe.Add(a, uint32(oF)))
	if 1073741823 < SB {
		goto sD
	}
	*(*int32)(unsafe.Add(a, uint32(oF))) = SB + 1
sD:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oF
	SC = m.G1
	aDt = *(*int32)(unsafe.Add(a, uint32(SC)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aDt
	vl = 0
	aDu = *(*int32)(unsafe.Add(a, uint32(SC)+uint32(_consts[42])))
	oG = m.Env.PyObject_VectorcallMethod(m, aDu, b+48, int32(-2147483646), vl)
	a = m.M
	Fn2762(m, oF)
	a = m.M
	if oG == 0 {
		dX = 1697
		dY = vl
		goto s
	}
	SD = *(*int32)(unsafe.Add(a, uint32(oG)))
	if 1073741823 < SD {
		goto h2
	}
	SE = SD + -1
	*(*int32)(unsafe.Add(a, uint32(oG))) = SE
	if SE != 0 {
		goto h2
	}
	m.Env.X_Py_Dealloc(m, oG)
	a = m.M
h2:
	aDv = m.G1
	aDw = *(*int32)(unsafe.Add(a, uint32(aDv)+uint32(_consts[82])))
	oH = Fn2776(m, aDw)
	a = m.M
	if oH == 0 {
		dX = 1698
		dY = vl
		goto s
	}
	SF = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(SF <= 1073741823) {
		ao = oH
		ap = h
		al = ad
		goto d
	}
	SG = SF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = SG
	if SG == 0 {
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
		SK = 0
		fu = f
		fv = 1702
		fw = SK
		fx = SK
		fy = hD
		fz = h
		fA = fl
		goto B
	}
	SL = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < SL {
		goto h3
	}
	SM = SL + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = SM
	if SM != 0 {
		goto h3
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
h3:
	oI = Fn3024(m, h, hE, 1)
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
	SN = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < SN {
		goto h4
	}
	SO = SN + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = SO
	if SO != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
h4:
	SP = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(SP <= 1073741823) {
		ao = f
		ap = oI
		al = fl
		goto d
	}
	SQ = SP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = SQ
	if SQ != 0 {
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
	if SS == 0 {
		goto h5
	}
	vn = 0
	aDE = m.G1
	aDF = *(*int32)(unsafe.Add(a, uint32(aDE)+uint32(_consts[8])))
	ST = Fn3028(m, d, aDF)
	a = m.M
	if vn <= ST {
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
	if ST == 0 {
		goto h5
	}
	aDG = m.G1
	vo = *(*int32)(unsafe.Add(a, uint32(aDG)+uint32(_consts[8])))
	SU = *(*int32)(unsafe.Add(a, uint32(vo)))
	if 1073741823 < SU {
		jV = vo
		goto sF
	}
	*(*int32)(unsafe.Add(a, uint32(vo))) = SU + 1
	aDH = m.G1
	aDI = *(*int32)(unsafe.Add(a, uint32(aDH)+uint32(_consts[8])))
	jV = aDI
sF:
	SV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < SV {
		goto h6
	}
	SW = SV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = SW
	if SW != 0 {
		goto h6
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h6:
	aDJ = m.G1
	aDK = *(*int32)(unsafe.Add(a, uint32(j)))
	aDL = *(*int32)(unsafe.Add(a, uint32(aDJ)+uint32(_consts[27])))
	SX = 1
	SY = Fn3007(m, aDK, aDL, SX, SX)
	a = m.M
	if SY == 0 {
		hF = 0
		Tl = ao
		Tm = 1714
		Tn = hF
		To = hF
		Tp = hF
		Tq = hF
		Tr = hF
		Ts = hF
		Tt = jV
		Tu = vn
		Tv = ap
		Tw = al
		goto hi
	}
	vp = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = SY
	SZ = *(*int32)(unsafe.Add(a, uint32(vp)))
	if 1073741823 < SZ {
		oJ = jV
		goto ax
	}
	S0 = SZ + -1
	*(*int32)(unsafe.Add(a, uint32(vp))) = S0
	if S0 != 0 {
		oJ = jV
		goto ax
	}
	m.Env.X_Py_Dealloc(m, vp)
	a = m.M
	oJ = jV
	goto ax
pJ:
	TO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < TO {
		jZ = oM
		goto af
	}
	TP = TO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = TP
	if TP != 0 {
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
	aW = UY
	aX = d
	goto g
eI:
	aD3 = m.G1
	aD4 = *(*int32)(unsafe.Add(a, uint32(aD3)+uint32(_consts[75])))
	vT = Fn2776(m, aD4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = vT
	if vT == 0 {
		goto h7
	}
	U1 = 0
	cd = Fn3024(m, h, vT, U1)
	a = m.M
	if cd == U1 {
		goto h7
	}
	vU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	U2 = *(*int32)(unsafe.Add(a, uint32(vU)))
	if 1073741823 < U2 {
		goto h8
	}
	U3 = U2 + -1
	*(*int32)(unsafe.Add(a, uint32(vU))) = U3
	if U3 != 0 {
		goto h8
	}
	m.Env.X_Py_Dealloc(m, vU)
	a = m.M
h8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aD5 = m.G9
	if cd == aD5 {
		goto h9
	}
	aD6 = m.G10
	if cd == aD6 {
		goto h9
	}
	aD7 = m.G5
	if cd != aD7 {
		goto sG
	}
h9:
	aD8 = m.G9
	U5 = base.B2i32(cd == aD8)
sH:
	U6 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < U6 {
		goto ia
	}
	U7 = U6 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = U7
	if U7 != 0 {
		goto ia
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
ia:
	if U5 == 0 {
		goto sI
	}
	U8 = m.G1
	U9 = U8 + 863212
	Va = *(*int32)(unsafe.Add(a, uint32(U8)+uint32(_consts[61])))
	Vb = *(*int32)(unsafe.Add(a, uint32(Va)))
	if Vb < 1073741824 {
		Vg = Vb
		Vh = U9
		Vi = Va
		goto ib
	}
	vV = U9
ic:
	fE = *(*int32)(unsafe.Add(a, uint32(vV)))
	Fn2762(m, q)
	a = m.M
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Vj = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < Vj {
		goto sJ
	}
	*(*int32)(unsafe.Add(a, uint32(j0))) = Vj + 1
sJ:
	aD9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	vW = m.Env.PyNumber_Add(m, aD9, fE)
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
	UJ = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < UJ {
		goto id
	}
	UK = UJ + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = UK
	if UK != 0 {
		goto id
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
id:
	if UI == 0 {
		goto eI
	}
	aDQ = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(aDQ)+uint32(_consts[8])))
	UL = *(*int32)(unsafe.Add(a, uint32(vQ)))
	if 1073741823 < UL {
		vR = vQ
		goto sL
	}
	*(*int32)(unsafe.Add(a, uint32(vQ))) = UL + 1
	aDR = m.G1
	aDS = *(*int32)(unsafe.Add(a, uint32(aDR)+uint32(_consts[8])))
	vR = aDS
sL:
	UM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < UM {
		goto ie
	}
	UN = UM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = UN
	if UN != 0 {
		goto ie
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ie:
	oN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oN
	UO = *(*int32)(unsafe.Add(a, uint32(oN)))
	if 1073741823 < UO {
		UP = oN
		goto sM
	}
	*(*int32)(unsafe.Add(a, uint32(oN))) = UO + 1
	aDT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	UP = aDT
sM:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = UP
	UQ = m.G1
	aDU = *(*int32)(unsafe.Add(a, uint32(UQ)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aDU
	vS = 0
	aDV = *(*int32)(unsafe.Add(a, uint32(UQ)+uint32(_consts[42])))
	oO = m.Env.PyObject_VectorcallMethod(m, aDV, b+48, int32(-2147483646), vS)
	a = m.M
	aDW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2762(m, aDW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = vS
	if oO == 0 {
		v5 = 1559
		v6 = vS
		goto bX
	}
	UR = *(*int32)(unsafe.Add(a, uint32(oO)))
	if 1073741823 < UR {
		goto ig
	}
	US = UR + -1
	*(*int32)(unsafe.Add(a, uint32(oO))) = US
	if US != 0 {
		goto ig
	}
	m.Env.X_Py_Dealloc(m, oO)
	a = m.M
ig:
	oP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oP
	UT = *(*int32)(unsafe.Add(a, uint32(oP)))
	if 1073741823 < UT {
		UU = oP
		goto sN
	}
	*(*int32)(unsafe.Add(a, uint32(oP))) = UT + 1
	aDX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	UU = aDX
sN:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = UU
	UV = m.G1
	aDY = *(*int32)(unsafe.Add(a, uint32(UV)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aDY
	oQ = 0
	aDZ = *(*int32)(unsafe.Add(a, uint32(UV)+uint32(_consts[42])))
	oR = m.Env.PyObject_VectorcallMethod(m, aDZ, b+48, int32(-2147483646), oQ)
	a = m.M
	aD0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2762(m, aD0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oQ
	if oR == 0 {
		v5 = 1560
		v6 = oQ
		goto bX
	}
	UW = *(*int32)(unsafe.Add(a, uint32(oR)))
	if 1073741823 < UW {
		goto ih
	}
	UX = UW + -1
	*(*int32)(unsafe.Add(a, uint32(oR))) = UX
	if UX != 0 {
		goto ih
	}
	m.Env.X_Py_Dealloc(m, oR)
	a = m.M
ih:
	aD1 = m.G1
	aD2 = *(*int32)(unsafe.Add(a, uint32(aD1)+uint32(_consts[82])))
	UY = Fn2776(m, aD2)
	a = m.M
	if UY == 0 {
		v5 = 1561
		v6 = oQ
		goto bX
	}
	UZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < UZ {
		goto bY
	}
	U0 = UZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U0
	if U0 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto bY
h7:
	aI = 1563
	goto f
sG:
	U4 = m.Env.PyObject_IsTrue(m, cd)
	a = m.M
	if 0 <= U4 {
		U5 = U4
		goto sH
	}
	aeK = 1563
	aeL = cd
	goto dr
ib:
	*(*int32)(unsafe.Add(a, uint32(Vi))) = Vg + 1
	vV = Vh
	goto ic
sI:
	Vc = m.G1
	Vd = Vc + 863248
	Ve = *(*int32)(unsafe.Add(a, uint32(Vc)+uint32(_consts[97])))
	Vf = *(*int32)(unsafe.Add(a, uint32(Ve)))
	if 1073741823 < Vf {
		vV = Vd
		goto ic
	}
	Vg = Vf
	Vh = Vd
	Vi = Ve
	goto ib
sK:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	vX = m.G1
	aEa = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aEa
	aEb = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aEb
	aEc = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[42])))
	oS = m.Env.PyObject_VectorcallMethod(m, aEc, b+48, int32(-2147483643), int32(0))
	a = m.M
	Fn2762(m, j0)
	a = m.M
	vY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Vk = *(*int32)(unsafe.Add(a, uint32(vY)))
	if 1073741823 < Vk {
		goto ii
	}
	Vl = Vk + -1
	*(*int32)(unsafe.Add(a, uint32(vY))) = Vl
	if Vl != 0 {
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
	Vm = *(*int32)(unsafe.Add(a, uint32(oS)))
	if 1073741823 < Vm {
		goto ij
	}
	Vn = Vm + -1
	*(*int32)(unsafe.Add(a, uint32(oS))) = Vn
	if Vn != 0 {
		goto ij
	}
	m.Env.X_Py_Dealloc(m, oS)
	a = m.M
ij:
	aEd = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(aEd)+uint32(_consts[8])))
	Vo = *(*int32)(unsafe.Add(a, uint32(vZ)))
	if 1073741823 < Vo {
		j2 = vZ
		goto sO
	}
	*(*int32)(unsafe.Add(a, uint32(vZ))) = Vo + 1
	aEe = m.G1
	aEf = *(*int32)(unsafe.Add(a, uint32(aEe)+uint32(_consts[8])))
	j2 = aEf
sO:
	Vp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Vp {
		goto ik
	}
	Vq = Vp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Vq
	if Vq != 0 {
		goto ik
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ik:
	aEg = m.G1
	Vr = *(*int32)(unsafe.Add(a, uint32(aEg)+uint32(_consts[51])))
	v0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aEh = *(*int32)(unsafe.Add(a, uint32(v0)+4))
	Vs = *(*int32)(unsafe.Add(a, uint32(aEh)+72))
	if Vs == 0 {
		goto sP
	}
	aEi = m.T0[Vs].(func(*base.Module, int32, int32) int32)(m, v0, Vr)
	a = m.M
	fG = aEi
sQ:
	if fG != 0 {
		goto sR
	}
	oT = 0
	VF = 1566
	VG = oT
	VH = oT
	VI = oT
	VJ = oT
sS:
	j3 = 0
	E = f
	F = r
	G = d
	C = b
	H = c
	I = e
	J = p
	K = VF
	L = i
	v = VG
	w = VH
	x = VI
	y = VJ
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
	aEj = m.Env.PyObject_GetAttr(m, v0, Vr)
	a = m.M
	fG = aEj
	goto sQ
sR:
	aEk = m.G1
	aEl = *(*int32)(unsafe.Add(a, uint32(aEk)+uint32(_consts[74])))
	aEm = *(*int32)(unsafe.Add(a, uint32(j)))
	aEn = m.Env.PyObject_SetItem(m, fG, aEl, aEm)
	a = m.M
	if !(0 <= aEn) {
		v1 = 0
		VF = 1566
		VG = v1
		VH = v1
		VI = v1
		VJ = fG
		goto sS
	}
	Vt = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < Vt {
		goto il
	}
	Vu = Vt + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = Vu
	if Vu != 0 {
		goto il
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
il:
	aEo = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(aEo)+uint32(_consts[8])))
	Vv = *(*int32)(unsafe.Add(a, uint32(v2)))
	if 1073741823 < Vv {
		oU = v2
		goto sT
	}
	*(*int32)(unsafe.Add(a, uint32(v2))) = Vv + 1
	aEp = m.G1
	aEq = *(*int32)(unsafe.Add(a, uint32(aEp)+uint32(_consts[8])))
	oU = aEq
sT:
	Vw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Vw {
		goto im
	}
	Vx = Vw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Vx
	if Vx != 0 {
		goto im
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
im:
	Vy = 0
	aEr = m.G1
	aEs = *(*int32)(unsafe.Add(a, uint32(aEr)+uint32(_consts[72])))
	v3 = Fn2776(m, aEs)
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
		R = Vy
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
	Vz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Vz {
		goto in
	}
	VA = Vz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = VA
	if VA != 0 {
		goto in
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
in:
	aEt = m.G1
	aEu = *(*int32)(unsafe.Add(a, uint32(j)))
	aEv = *(*int32)(unsafe.Add(a, uint32(aEt)+uint32(_consts[27])))
	VB = 1
	VC = Fn3007(m, aEu, aEv, VB, VB)
	a = m.M
	if VC == 0 {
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
		mq = Vy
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
	*(*int32)(unsafe.Add(a, uint32(j))) = VC
	VD = *(*int32)(unsafe.Add(a, uint32(v4)))
	if 1073741823 < VD {
		goto io
	}
	VE = VD + -1
	*(*int32)(unsafe.Add(a, uint32(v4))) = VE
	if VE != 0 {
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
	VU = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < VU {
		VV = c0
		goto sU
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = VU + 1
	aED = *(*int32)(unsafe.Add(a, uint32(b)+84))
	VV = aED
sU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = VV
	aEE = m.G1
	aEF = *(*int32)(unsafe.Add(a, uint32(aEE)+uint32(_consts[34])))
	VW = 0
	oW = m.Env.PyObject_VectorcallMethod(m, aEF, b+36, int32(-2147483646), VW)
	a = m.M
	aEG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2762(m, aEG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = VW
	VX = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < VX {
		goto ip
	}
	VY = VX + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = VY
	if VY != 0 {
		goto ip
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
ip:
	if oW == 0 {
		k7 = VT
		k8 = ce
		goto aa
	}
	VZ = *(*int32)(unsafe.Add(a, uint32(oW)))
	if 1073741823 < VZ {
		goto iq
	}
	V0 = VZ + -1
	*(*int32)(unsafe.Add(a, uint32(oW))) = V0
	if V0 != 0 {
		goto iq
	}
	m.Env.X_Py_Dealloc(m, oW)
	a = m.M
iq:
	aEH = m.G1
	aEI = *(*int32)(unsafe.Add(a, uint32(aEH)+uint32(_consts[35])))
	j4 = Fn2776(m, aEI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j4
	j5 = 1506
	if j4 == 0 {
		k7 = j5
		k8 = ce
		goto aa
	}
	aEJ = *(*int32)(unsafe.Add(a, uint32(j4)+4))
	aEK = m.G23
	if aEJ == aEK {
		goto sV
	}
	oX = -2147483647
	hZ = 0
	oY = dm
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hZ
	aEL = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aEL
	aEM = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(aEM)+uint32(_consts[36])))
	if fJ != 0 {
		goto sW
	}
	V5 = 0
	lC = e
	lD = j5
	lE = V5
	lF = V5
	lG = hZ
	lH = ce
	lI = g
	goto W
sV:
	wh = *(*int32)(unsafe.Add(a, uint32(j4)+8))
	j6 = *(*int32)(unsafe.Add(a, uint32(j4)+12))
	V1 = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < V1 {
		goto sX
	}
	*(*int32)(unsafe.Add(a, uint32(j6))) = V1 + 1
sX:
	V2 = *(*int32)(unsafe.Add(a, uint32(wh)))
	if 1073741823 < V2 {
		goto sY
	}
	*(*int32)(unsafe.Add(a, uint32(wh))) = V2 + 1
sY:
	wi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = wh
	wj = 2
	wk = b + 36
	V3 = *(*int32)(unsafe.Add(a, uint32(wi)))
	if 1073741823 < V3 {
		oX = wj
		hZ = j6
		oY = wk
		goto bZ
	}
	V4 = V3 + -1
	*(*int32)(unsafe.Add(a, uint32(wi))) = V4
	if V4 != 0 {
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
	V6 = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < V6 {
		goto sZ
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = V6 + 1
sZ:
	aEN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	j7 = m.Env.PyObject_Vectorcall(m, aEN, oY, oX, fJ)
	a = m.M
	Fn2762(m, hZ)
	a = m.M
	V7 = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < V7 {
		goto ir
	}
	V8 = V7 + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = V8
	if V8 != 0 {
		goto ir
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
ir:
	wl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	V9 = *(*int32)(unsafe.Add(a, uint32(wl)))
	if 1073741823 < V9 {
		goto is
	}
	Wa = V9 + -1
	*(*int32)(unsafe.Add(a, uint32(wl))) = Wa
	if Wa != 0 {
		goto is
	}
	m.Env.X_Py_Dealloc(m, wl)
	a = m.M
is:
	Wb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Wb
	if j7 == 0 {
		Wc = 0
		lC = e
		lD = j5
		lE = Wc
		lF = Wc
		lG = Wb
		lH = ce
		lI = g
		goto W
	}
	oZ = 0
	Fn2831(m, j7, oZ, oZ)
	a = m.M
	Wd = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < Wd {
		goto ey
	}
	We = Wd + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = We
	if We != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
	wm = 0
	Wf = j5
	Wg = wm
	Wh = wm
	Wi = wm
	Wj = oZ
	Wk = ce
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
	j9 = WA
	goto ak
n4:
	aET = m.G1
	aEU = *(*int32)(unsafe.Add(a, uint32(aET)+uint32(_consts[65])))
	o1 = Fn2776(m, aEU)
	a = m.M
	if o1 != 0 {
		goto s0
	}
	h0 = 1483
	h1 = gK
	goto K
n5:
	wo = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Wt
	Wu = *(*int32)(unsafe.Add(a, uint32(wo)))
	if 1073741823 < Wu {
		goto iu
	}
	Wv = Wu + -1
	*(*int32)(unsafe.Add(a, uint32(wo))) = Wv
	if Wv != 0 {
		goto iu
	}
	m.Env.X_Py_Dealloc(m, wo)
	a = m.M
iu:
	aER = m.G1
	aES = *(*int32)(unsafe.Add(a, uint32(aER)+uint32(_consts[40])))
	o0 = Fn2776(m, aES)
	a = m.M
	if o0 == 0 {
		h0 = 1481
		h1 = gK
		goto K
	}
	Ww = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Ww {
		j9 = o0
		goto ak
	}
	Wx = Ww + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Wx
	if Wx != 0 {
		j9 = o0
		goto ak
	}
	WA = o0
	goto it
s0:
	Wy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Wy {
		j9 = o1
		goto ak
	}
	Wz = Wy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Wz
	if Wz != 0 {
		j9 = o1
		goto ak
	}
	WA = o1
	goto it
n1:
	aE0 = m.Env.PyObject_GetAttr(m, wq, WY)
	a = m.M
	bN = aE0
	goto n2
n3:
	W1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < W1 {
		goto s1
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = W1 + 1
s1:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ka
	aE1 = m.G1
	aE2 = *(*int32)(unsafe.Add(a, uint32(aE1)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bN
	W2 = m.Env.PyObject_VectorcallMethod(m, aE2, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W2
	W3 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < W3 {
		kb = W2
		goto s2
	}
	wr = W3 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = wr
	if wr != 0 {
		W5 = wr
		goto s3
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	W4 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < W4 {
		goto iv
	}
	W5 = W4
s3:
	W6 = W5 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = W6
	if W6 != 0 {
		goto iv
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
iv:
	aE3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	kb = aE3
s2:
	if kb == 0 {
		Xy = W0
		goto iw
	}
	W7 = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < W7 {
		goto ix
	}
	W8 = W7 + -1
	*(*int32)(unsafe.Add(a, uint32(kb))) = W8
	if W8 != 0 {
		goto ix
	}
	m.Env.X_Py_Dealloc(m, kb)
	a = m.M
ix:
	W9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W9
	Xa = 1472
	aE4 = m.G1
	aE5 = *(*int32)(unsafe.Add(a, uint32(aE4)+uint32(_consts[35])))
	d4 = Fn2776(m, aE5)
	a = m.M
	if d4 == W9 {
		Xy = Xa
		goto iw
	}
	aE6 = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	aE7 = m.G23
	if aE6 == aE7 {
		goto s4
	}
	Xf = -2147483647
	o4 = 0
	h3 = d4
	Xg = dn
s5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ka
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o4
	aE8 = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(aE8)+uint32(_consts[36])))
	if fL != 0 {
		goto s6
	}
	Xo = o4
	Xp = h3
s7:
	Xq = 0
	Xt = Xq
	Xu = Xq
	Xv = Xo
	Xw = Xp
s8:
	Xx = 0
	lJ = e
	lK = Xa
	lL = a1
	lM = Xt
	lN = Xu
	lO = Xv
	lP = Xw
	lQ = Xx
	lR = Xx
	lS = aH
	lT = aG
	lU = ka
	lV = g
	goto V
iw:
	h4 = 0
	cp = e
	cq = Xy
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
	Xb = *(*int32)(unsafe.Add(a, uint32(wt)))
	if 1073741823 < Xb {
		goto s9
	}
	*(*int32)(unsafe.Add(a, uint32(wt))) = Xb + 1
s9:
	Xc = *(*int32)(unsafe.Add(a, uint32(ws)))
	if 1073741823 < Xc {
		goto ta
	}
	*(*int32)(unsafe.Add(a, uint32(ws))) = Xc + 1
ta:
	Xd = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < Xd {
		goto iy
	}
	Xe = Xd + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = Xe
	if Xe != 0 {
		goto iy
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
iy:
	Xf = 2
	o4 = wt
	h3 = ws
	Xg = b + 48
	goto s5
tb:
	wu = 0
	Fn2831(m, Xm, wu, wu)
	a = m.M
	wv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Xr = *(*int32)(unsafe.Add(a, uint32(wv)))
	if 1073741823 < Xr {
		goto iz
	}
	Xs = Xr + -1
	*(*int32)(unsafe.Add(a, uint32(wv))) = Xs
	if Xs != 0 {
		goto iz
	}
	m.Env.X_Py_Dealloc(m, wv)
	a = m.M
iz:
	o5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o5
	Xt = wu
	Xu = o5
	Xv = o5
	Xw = o5
	goto s8
s6:
	Xh = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < Xh {
		goto tc
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = Xh + 1
tc:
	aE9 = m.Env.PyObject_Vectorcall(m, h3, Xg, Xf, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE9
	Fn2762(m, o4)
	a = m.M
	Xi = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < Xi {
		goto iA
	}
	Xj = Xi + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = Xj
	if Xj != 0 {
		goto iA
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
iA:
	Xk = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < Xk {
		goto iB
	}
	Xl = Xk + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = Xl
	if Xl != 0 {
		goto iB
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
iB:
	Xm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Xm != 0 {
		goto tb
	}
	Xn = 0
	Xo = Xn
	Xp = Xn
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
	w9 = Z9
	xa = aaa
	xb = aab
	xc = aac
	xd = w1
	xe = w1
	xf = w1
	xg = h8
	xh = h7
	goto bt
iE:
	w0 = 0
	Z9 = 1426
	aaa = w0
	aab = w0
	aac = w0
	goto iD
iF:
	Z8 = 0
	Z9 = 1426
	aaa = Z8
	aab = Z8
	aac = d5
	goto iD
iG:
	E = f
	F = r
	G = d
	C = b
	H = c
	I = e
	J = p
	K = Z2
	L = a0
	v = Z3
	w = Z4
	x = Z5
	y = Z6
	z = Z7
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
	Z2 = Z0
	Z3 = pp
	Z4 = pp
	Z5 = pp
	Z6 = pp
	Z7 = Z1
	goto iG
iI:
	E = f
	F = r
	G = d
	C = b
	H = c
	I = e
	J = p
	K = ZU
	L = a0
	v = ZV
	w = ZW
	x = ZX
	y = ZY
	z = ZZ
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
	ZU = ZT
	ZV = ko
	ZW = ko
	ZX = ko
	ZY = ko
	ZZ = ko
	goto iI
iK:
	po = 0
	ZU = o8
	ZV = po
	ZW = po
	ZX = po
	ZY = po
	ZZ = pc
	goto iI
nB:
	aFD = *(*int32)(unsafe.Add(a, uint32(j)))
	ia = Fn2993(m, a0, aFD)
	a = m.M
	if ia != 0 {
		goto td
	}
	w2 = 1430
	goto bv
nC:
	XW = Fn3030(m, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = XW
	if XW == 0 {
		XX = 0
		w4 = 1424
		w5 = XX
		w6 = XX
		w7 = h6
		goto bu
	}
	XY = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < XY {
		goto iL
	}
	XZ = XY + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = XZ
	if XZ != 0 {
		goto iL
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
iL:
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	X0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < X0 {
		goto te
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = X0 + 1
te:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	aFa = m.G1
	aFb = *(*int32)(unsafe.Add(a, uint32(aFa)+uint32(_consts[4])))
	X1 = 0
	aFc = m.Env.PyObject_VectorcallMethod(m, aFb, b+48, int32(-2147483646), X1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aFc
	Fn2762(m, az)
	a = m.M
	X2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if X2 == X1 {
		goto iC
	}
	aFd = *(*int32)(unsafe.Add(a, uint32(j)))
	X3 = 0
	h8 = Fn2915(m, aFd, X2, X3)
	a = m.M
	if h8 == X3 {
		goto iC
	}
	ww = *(*int32)(unsafe.Add(a, uint32(b)+84))
	X4 = *(*int32)(unsafe.Add(a, uint32(ww)))
	if 1073741823 < X4 {
		goto iM
	}
	X5 = X4 + -1
	*(*int32)(unsafe.Add(a, uint32(ww))) = X5
	if X5 != 0 {
		goto iM
	}
	m.Env.X_Py_Dealloc(m, ww)
	a = m.M
iM:
	X6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X6
	aFe = m.G1
	o6 = m.Env.PyObject_Repr(m, h7)
	a = m.M
	if o6 == X6 {
		goto iE
	}
	aFf = *(*int32)(unsafe.Add(a, uint32(aFe)+uint32(_consts[67])))
	aFg = *(*int32)(unsafe.Add(a, uint32(o6)+4))
	aFh = m.G14
	if aFg == aFh {
		d5 = o6
		goto tf
	}
	X7 = Fn2941(m, o6, aFf)
	a = m.M
	if X7 == 0 {
		goto iE
	}
	d5 = X7
tf:
	aFi = m.G1
	aFj = Fn3001(m, h8)
	a = m.M
	aFk = *(*int32)(unsafe.Add(a, uint32(aFi)+uint32(_consts[38])))
	ke = Fn2941(m, aFj, aFk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ke
	if ke == 0 {
		goto iF
	}
	X8 = m.G1
	aFl = *(*int32)(unsafe.Add(a, uint32(X8)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aFl
	aFm = *(*int32)(unsafe.Add(a, uint32(X8)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aFm
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d5
	X9 = *(*int32)(unsafe.Add(a, uint32(d5)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ke
	aFn = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	aFo = *(*int32)(unsafe.Add(a, uint32(ke)+8))
	Ya = *(*int32)(unsafe.Add(a, uint32(ke)+16))
	Yb = 25
	Yc = 31
	Yd = 2
	Ye = 7
	kf = Fn2942(m, b+48, 4, aFn+aFo+38, Ya<<(uint(Yb)%32)>>(uint(Yc)%32)+int32(uint32(Ya)>>(uint(Yd)%32))&Ye|(X9<<(uint(Yb)%32)>>(uint(Yc)%32)+int32(uint32(X9)>>(uint(Yd)%32))&Ye))
	a = m.M
	if kf == 0 {
		goto iF
	}
	Yf = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < Yf {
		goto iN
	}
	Yg = Yf + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = Yg
	if Yg != 0 {
		goto iN
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
iN:
	wx = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Yh = *(*int32)(unsafe.Add(a, uint32(wx)))
	if 1073741823 < Yh {
		goto iO
	}
	Yi = Yh + -1
	*(*int32)(unsafe.Add(a, uint32(wx))) = Yi
	if Yi != 0 {
		goto iO
	}
	m.Env.X_Py_Dealloc(m, wx)
	a = m.M
iO:
	Yj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Yj
	aFp = m.G1
	Yk = *(*int32)(unsafe.Add(a, uint32(aFp)+uint32(_consts[63])))
	wy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aFq = *(*int32)(unsafe.Add(a, uint32(wy)+4))
	Yl = *(*int32)(unsafe.Add(a, uint32(aFq)+72))
	if Yl == Yj {
		goto tg
	}
	aFr = m.T0[Yl].(func(*base.Module, int32, int32) int32)(m, wy, Yk)
	a = m.M
	c1 = aFr
th:
	Ym = 1427
	if c1 != 0 {
		goto ti
	}
	Z0 = Ym
	Z1 = 0
	goto iH
tg:
	aFs = m.Env.PyObject_GetAttr(m, wy, Yk)
	a = m.M
	c1 = aFs
	goto th
ti:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c1
	Yn = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < Yn {
		Yo = c1
		goto tj
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = Yn + 1
	aFt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Yo = aFt
tj:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kf
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Yo
	aFu = m.G1
	aFv = *(*int32)(unsafe.Add(a, uint32(aFu)+uint32(_consts[34])))
	Yp = 0
	o7 = m.Env.PyObject_VectorcallMethod(m, aFv, b+36, int32(-2147483646), Yp)
	a = m.M
	aFw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2762(m, aFw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Yp
	Yq = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < Yq {
		goto iP
	}
	Yr = Yq + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = Yr
	if Yr != 0 {
		goto iP
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
iP:
	if o7 == 0 {
		ZT = Ym
		goto iJ
	}
	Ys = *(*int32)(unsafe.Add(a, uint32(o7)))
	if 1073741823 < Ys {
		goto iQ
	}
	Yt = Ys + -1
	*(*int32)(unsafe.Add(a, uint32(o7))) = Yt
	if Yt != 0 {
		goto iQ
	}
	m.Env.X_Py_Dealloc(m, o7)
	a = m.M
iQ:
	aFx = m.G1
	aFy = *(*int32)(unsafe.Add(a, uint32(aFx)+uint32(_consts[35])))
	kg = Fn2776(m, aFy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kg
	o8 = 1428
	if kg == 0 {
		ZT = o8
		goto iJ
	}
	aFz = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	aFA = m.G23
	if aFz == aFA {
		goto tk
	}
	h9 = 0
	o9 = -2147483647
	pa = dm
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kf
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h9
	aFB = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(aFB)+uint32(_consts[36])))
	if fM != 0 {
		goto tl
	}
	YE = h9
tm:
	pb = 0
	Z2 = o8
	Z3 = pb
	Z4 = pb
	Z5 = YE
	Z6 = pb
	Z7 = pb
	goto iG
tk:
	wz = *(*int32)(unsafe.Add(a, uint32(kg)+8))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+12))
	Yu = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < Yu {
		goto tn
	}
	*(*int32)(unsafe.Add(a, uint32(kh))) = Yu + 1
tn:
	Yv = *(*int32)(unsafe.Add(a, uint32(wz)))
	if 1073741823 < Yv {
		goto to
	}
	*(*int32)(unsafe.Add(a, uint32(wz))) = Yv + 1
to:
	wA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = wz
	wB = 2
	wC = b + 36
	Yw = *(*int32)(unsafe.Add(a, uint32(wA)))
	if 1073741823 < Yw {
		h9 = kh
		o9 = wB
		pa = wC
		goto b0
	}
	Yx = Yw + -1
	*(*int32)(unsafe.Add(a, uint32(wA))) = Yx
	if Yx != 0 {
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
	Fn2831(m, ki, pc, pc)
	a = m.M
	YF = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < YF {
		goto iK
	}
	YG = YF + -1
	*(*int32)(unsafe.Add(a, uint32(ki))) = YG
	if YG != 0 {
		goto iK
	}
	m.Env.X_Py_Dealloc(m, ki)
	a = m.M
	Z0 = o8
	Z1 = pc
	goto iH
tl:
	Yy = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < Yy {
		goto tq
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = Yy + 1
tq:
	aFC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ki = m.Env.PyObject_Vectorcall(m, aFC, pa, o9, fM)
	a = m.M
	Fn2762(m, h9)
	a = m.M
	Yz = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < Yz {
		goto iR
	}
	YA = Yz + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = YA
	if YA != 0 {
		goto iR
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
iR:
	wD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	YB = *(*int32)(unsafe.Add(a, uint32(wD)))
	if 1073741823 < YB {
		goto iS
	}
	YC = YB + -1
	*(*int32)(unsafe.Add(a, uint32(wD))) = YC
	if YC != 0 {
		goto iS
	}
	m.Env.X_Py_Dealloc(m, wD)
	a = m.M
iS:
	YD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = YD
	if ki != 0 {
		goto tp
	}
	YE = YD
	goto tm
td:
	YH = Fn2915(m, d, ia, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = YH
	if YH == 0 {
		wE = 0
		aad = 1430
		aae = wE
		aaf = wE
		aag = wE
		aah = ia
		goto dG
	}
	YI = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < YI {
		goto iT
	}
	YJ = YI + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = YJ
	if YJ != 0 {
		goto iT
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
iT:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	YK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < YK {
		goto iU
	}
	YL = YK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = YL
	if YL != 0 {
		goto iU
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
iU:
	wF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = wF
	aFE = m.G1
	aFF = *(*int32)(unsafe.Add(a, uint32(aFE)+uint32(_consts[56])))
	YM = Fn2945(m, ax, aFF, -1)
	a = m.M
	if wF <= YM {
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
	if YM == 0 {
		goto ts
	}
	wG = *(*int32)(unsafe.Add(a, uint32(ac)))
	YN = *(*int32)(unsafe.Add(a, uint32(wG)))
	if 1073741823 < YN {
		YO = wG
		goto tt
	}
	*(*int32)(unsafe.Add(a, uint32(wG))) = YN + 1
	aFG = *(*int32)(unsafe.Add(a, uint32(ac)))
	YO = aFG
tt:
	wH = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = YO
	YP = *(*int32)(unsafe.Add(a, uint32(wH)))
	if 1073741823 < YP {
		goto iW
	}
	YQ = YP + -1
	*(*int32)(unsafe.Add(a, uint32(wH))) = YQ
	if YQ != 0 {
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
	aFH = m.G1
	aFI = *(*int32)(unsafe.Add(a, uint32(aFH)+uint32(_consts[8])))
	YR = Fn2945(m, fN, aFI, pd)
	a = m.M
	if !(pd <= YR) {
		wY = 1436
		wZ = pd
		goto iV
	}
	if YR == 0 {
		goto tu
	}
	aFJ = m.G1
	aFK = *(*int32)(unsafe.Add(a, uint32(j)))
	aFL = Fn3001(m, aFK)
	a = m.M
	aFM = *(*int32)(unsafe.Add(a, uint32(aFJ)+uint32(_consts[38])))
	wI = Fn2941(m, aFL, aFM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = wI
	if wI == 0 {
		goto iX
	}
	aFN = m.G1
	aFO = *(*int32)(unsafe.Add(a, uint32(aFN)+uint32(_consts[100])))
	kj = m.Env.PyUnicode_Concat(m, aFO, wI)
	a = m.M
	if kj == 0 {
		goto iX
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	YS = *(*int32)(unsafe.Add(a, uint32(wJ)))
	if 1073741823 < YS {
		goto iY
	}
	YT = YS + -1
	*(*int32)(unsafe.Add(a, uint32(wJ))) = YT
	if YT != 0 {
		goto iY
	}
	m.Env.X_Py_Dealloc(m, wJ)
	a = m.M
iY:
	YU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = YU
	aFP = m.G1
	YV = *(*int32)(unsafe.Add(a, uint32(aFP)+uint32(_consts[63])))
	wK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aFQ = *(*int32)(unsafe.Add(a, uint32(wK)+4))
	YW = *(*int32)(unsafe.Add(a, uint32(aFQ)+72))
	if YW == YU {
		goto tv
	}
	aFR = m.T0[YW].(func(*base.Module, int32, int32) int32)(m, wK, YV)
	a = m.M
	c2 = aFR
tw:
	YX = 1438
	if c2 != 0 {
		goto tx
	}
	ZE = YX
	ZF = 0
ty:
	pm = 0
	ZG = ZE
	ZH = pm
	ZI = pm
	ZJ = pm
	ZK = pm
	ZL = ZF
tz:
	wW = 0
	E = f
	F = r
	G = fN
	C = b
	H = c
	I = e
	J = p
	K = ZG
	L = a0
	v = ZH
	w = ZI
	x = ZJ
	y = ZK
	z = ZL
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
	ab1 = ZN
	ab2 = a0
	ab3 = ZO
	ab4 = ZP
	ab5 = ZQ
	ab6 = ZR
	ab7 = ZS
	ab8 = wX
	ab9 = wX
	aca = wX
	acb = az
	acc = ax
	acd = fN
	goto dx
i0:
	pn = 0
	ZN = ZM
	ZO = pn
	ZP = pn
	ZQ = pn
	ZR = pn
	ZS = pd
	goto iZ
iX:
	ZM = 1437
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
	K = Zy
	L = a0
	v = Zz
	w = ZA
	x = ZB
	y = ZC
	z = ZD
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
	Zy = Zx
	Zz = kn
	ZA = kn
	ZB = kn
	ZC = kn
	ZD = kn
	goto i1
i3:
	pl = 0
	Zy = pf
	Zz = pl
	ZA = pl
	ZB = pl
	ZC = pl
	ZD = pj
	goto i1
tu:
	Zi = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < Zi {
		goto tA
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = Zi + 1
tA:
	wQ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	Zj = *(*int32)(unsafe.Add(a, uint32(wQ)))
	if 1073741823 < Zj {
		goto i4
	}
	Zk = Zj + -1
	*(*int32)(unsafe.Add(a, uint32(wQ))) = Zk
	if Zk != 0 {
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
	ZM = 1443
	goto i0
tv:
	aFS = m.Env.PyObject_GetAttr(m, wK, YV)
	a = m.M
	c2 = aFS
	goto tw
tx:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c2
	YY = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < YY {
		YZ = c2
		goto tC
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = YY + 1
	aFT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	YZ = aFT
tC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kj
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = YZ
	aFU = m.G1
	aFV = *(*int32)(unsafe.Add(a, uint32(aFU)+uint32(_consts[34])))
	Y0 = 0
	pe = m.Env.PyObject_VectorcallMethod(m, aFV, b+48, int32(-2147483646), Y0)
	a = m.M
	aFW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2762(m, aFW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y0
	Y1 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < Y1 {
		goto i5
	}
	Y2 = Y1 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = Y2
	if Y2 != 0 {
		goto i5
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
i5:
	if pe == 0 {
		Zx = YX
		goto i2
	}
	Y3 = *(*int32)(unsafe.Add(a, uint32(pe)))
	if 1073741823 < Y3 {
		goto i6
	}
	Y4 = Y3 + -1
	*(*int32)(unsafe.Add(a, uint32(pe))) = Y4
	if Y4 != 0 {
		goto i6
	}
	m.Env.X_Py_Dealloc(m, pe)
	a = m.M
i6:
	aFX = m.G1
	aFY = *(*int32)(unsafe.Add(a, uint32(aFX)+uint32(_consts[35])))
	kk = Fn2776(m, aFY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kk
	pf = 1439
	if kk == 0 {
		Zx = pf
		goto i2
	}
	aFZ = *(*int32)(unsafe.Add(a, uint32(kk)+4))
	aF0 = m.G23
	if aFZ == aF0 {
		goto tD
	}
	ib = 0
	pg = -2147483647
	ph = dn
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kj
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ib
	aF1 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF1
	aF2 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(aF2)+uint32(_consts[36])))
	if fO != 0 {
		goto tE
	}
	Zf = ib
tF:
	pi = 0
	ZG = pf
	ZH = Zf
	ZI = pi
	ZJ = pi
	ZK = pi
	ZL = pi
	goto tz
tD:
	wL = *(*int32)(unsafe.Add(a, uint32(kk)+8))
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+12))
	Y5 = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < Y5 {
		goto tG
	}
	*(*int32)(unsafe.Add(a, uint32(kl))) = Y5 + 1
tG:
	Y6 = *(*int32)(unsafe.Add(a, uint32(wL)))
	if 1073741823 < Y6 {
		goto tH
	}
	*(*int32)(unsafe.Add(a, uint32(wL))) = Y6 + 1
tH:
	wM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = wL
	wN = 2
	wO = b + 48
	Y7 = *(*int32)(unsafe.Add(a, uint32(wM)))
	if 1073741823 < Y7 {
		ib = kl
		pg = wN
		ph = wO
		goto b1
	}
	Y8 = Y7 + -1
	*(*int32)(unsafe.Add(a, uint32(wM))) = Y8
	if Y8 != 0 {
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
	Fn2831(m, km, pj, pj)
	a = m.M
	Zg = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < Zg {
		goto i3
	}
	Zh = Zg + -1
	*(*int32)(unsafe.Add(a, uint32(km))) = Zh
	if Zh != 0 {
		goto i3
	}
	m.Env.X_Py_Dealloc(m, km)
	a = m.M
	ZE = pf
	ZF = pj
	goto ty
tE:
	Y9 = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < Y9 {
		goto tJ
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = Y9 + 1
tJ:
	aF3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	km = m.Env.PyObject_Vectorcall(m, aF3, ph, pg, fO)
	a = m.M
	Fn2762(m, ib)
	a = m.M
	Za = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < Za {
		goto i7
	}
	Zb = Za + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = Zb
	if Zb != 0 {
		goto i7
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
i7:
	wP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Zc = *(*int32)(unsafe.Add(a, uint32(wP)))
	if 1073741823 < Zc {
		goto i8
	}
	Zd = Zc + -1
	*(*int32)(unsafe.Add(a, uint32(wP))) = Zd
	if Zd != 0 {
		goto i8
	}
	m.Env.X_Py_Dealloc(m, wP)
	a = m.M
i8:
	Ze = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ze
	if km != 0 {
		goto tI
	}
	Zf = Ze
	goto tF
tB:
	aF4 = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(aF4)+uint32(_consts[26])))
	Zl = *(*int32)(unsafe.Add(a, uint32(wR)))
	if 1073741823 < Zl {
		Zm = wR
		goto tK
	}
	*(*int32)(unsafe.Add(a, uint32(wR))) = Zl + 1
	aF5 = m.G1
	aF6 = *(*int32)(unsafe.Add(a, uint32(aF5)+uint32(_consts[26])))
	Zm = aF6
tK:
	*(*int32)(unsafe.Add(a, uint32(d6)+16)) = Zm
	wS = *(*int32)(unsafe.Add(a, uint32(j)))
	Zn = *(*int32)(unsafe.Add(a, uint32(wS)))
	if 1073741823 < Zn {
		Zo = wS
		goto tL
	}
	*(*int32)(unsafe.Add(a, uint32(wS))) = Zn + 1
	aF7 = *(*int32)(unsafe.Add(a, uint32(j)))
	Zo = aF7
tL:
	*(*int32)(unsafe.Add(a, uint32(d6)+20)) = Zo
	Zp = Fn2832(m, B, d6, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Zp
	if Zp == 0 {
		pk = 0
		ZN = 1443
		ZO = pk
		ZP = pk
		ZQ = pk
		ZR = d6
		ZS = pk
		goto iZ
	}
	Zq = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < Zq {
		goto i9
	}
	Zr = Zq + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = Zr
	if Zr != 0 {
		goto i9
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
i9:
	wT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Zs = *(*int32)(unsafe.Add(a, uint32(wT)))
	if 1073741823 < Zs {
		goto ja
	}
	Zt = Zs + -1
	*(*int32)(unsafe.Add(a, uint32(wT))) = Zt
	if Zt != 0 {
		goto ja
	}
	m.Env.X_Py_Dealloc(m, wT)
	a = m.M
ja:
	Zu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Zu
	aF8 = m.G1
	aF9 = *(*int32)(unsafe.Add(a, uint32(aF8)+uint32(_consts[50])))
	wU = Fn2776(m, aF9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = wU
	if wU == 0 {
		wY = 1446
		wZ = Zu
		goto iV
	}
	Zv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Zv {
		goto jb
	}
	Zw = Zv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Zw
	if Zw != 0 {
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
	aGn = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(aGn)+uint32(_consts[8])))
	aaY = *(*int32)(unsafe.Add(a, uint32(xm)))
	if 1073741823 < aaY {
		fR = xm
		goto tM
	}
	*(*int32)(unsafe.Add(a, uint32(xm))) = aaY + 1
	aGo = m.G1
	aGp = *(*int32)(unsafe.Add(a, uint32(aGo)+uint32(_consts[8])))
	fR = aGp
tM:
	aaZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aaZ {
		goto jc
	}
	aa0 = aaZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa0
	if aa0 != 0 {
		goto jc
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
jc:
	aGq = m.G1
	aGr = *(*int32)(unsafe.Add(a, uint32(aGq)+uint32(_consts[31])))
	ie = Fn2776(m, aGr)
	a = m.M
	if ie != 0 {
		goto tN
	}
	py = 0
	abW = 1383
	abX = py
	abY = py
	abZ = py
	ab0 = py
tO:
	pM = 0
	ab1 = abW
	ab2 = i
	ab3 = abX
	ab4 = abY
	ab5 = abZ
	ab6 = ab0
	ab7 = pM
	ab8 = pM
	ab9 = pM
	aca = pM
	acb = k
	acc = l
	acd = fR
	goto dx
nw:
	aaL = *(*int32)(unsafe.Add(a, uint32(pv)))
	if 1073741823 < aaL {
		goto jd
	}
	aaM = aaL + -1
	*(*int32)(unsafe.Add(a, uint32(pv))) = aaM
	if aaM != 0 {
		goto jd
	}
	m.Env.X_Py_Dealloc(m, pv)
	a = m.M
jd:
	aGc = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(aGc)+uint32(_consts[39])))
	aaN = *(*int32)(unsafe.Add(a, uint32(xi)))
	if 1073741823 < aaN {
		pw = xi
		goto tP
	}
	*(*int32)(unsafe.Add(a, uint32(xi))) = aaN + 1
	aGd = m.G1
	aGe = *(*int32)(unsafe.Add(a, uint32(aGd)+uint32(_consts[39])))
	pw = aGe
tP:
	aaO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aaO {
		goto je
	}
	aaP = aaO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aaP
	if aaP != 0 {
		goto je
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
je:
	aGf = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(aGf)+uint32(_consts[8])))
	aaQ = *(*int32)(unsafe.Add(a, uint32(xj)))
	if 1073741823 < aaQ {
		px = xj
		goto tQ
	}
	*(*int32)(unsafe.Add(a, uint32(xj))) = aaQ + 1
	aGg = m.G1
	aGh = *(*int32)(unsafe.Add(a, uint32(aGg)+uint32(_consts[8])))
	px = aGh
tQ:
	aaR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aaR {
		goto jf
	}
	aaS = aaR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aaS
	if aaS != 0 {
		goto jf
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
jf:
	aGi = m.G1
	aGj = *(*int32)(unsafe.Add(a, uint32(aGi)+uint32(_consts[73])))
	xk = Fn2776(m, aGj)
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
	aaT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aaT {
		goto jg
	}
	aaU = aaT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aaU
	if aaU != 0 {
		goto jg
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
jg:
	aGk = m.G1
	aGl = *(*int32)(unsafe.Add(a, uint32(j)))
	aGm = *(*int32)(unsafe.Add(a, uint32(aGk)+uint32(_consts[39])))
	aaV = Fn2918(m, aGl, aGm, 2, 1)
	a = m.M
	if aaV == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(j))) = aaV
	aaW = *(*int32)(unsafe.Add(a, uint32(xl)))
	if 1073741823 < aaW {
		goto br
	}
	aaX = aaW + -1
	*(*int32)(unsafe.Add(a, uint32(xl))) = aaX
	if aaX != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, xl)
	a = m.M
	goto br
tN:
	aa1 = Fn3002(m, e, ie)
	a = m.M
	if !(0 <= aa1) {
		xn = 0
		abW = 1383
		abX = xn
		abY = xn
		abZ = xn
		ab0 = ie
		goto tO
	}
	aa2 = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < aa2 {
		goto jh
	}
	aa3 = aa2 + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = aa3
	if aa3 != 0 {
		goto jh
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
jh:
	if aa1 != 0 {
		goto tR
	}
	bO = p
b2:
	aGI = m.G1
	abv = *(*int32)(unsafe.Add(a, uint32(aGI)+uint32(_consts[51])))
	xy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aGJ = *(*int32)(unsafe.Add(a, uint32(xy)+4))
	abw = *(*int32)(unsafe.Add(a, uint32(aGJ)+72))
	if abw == 0 {
		goto tS
	}
	aGK = m.T0[abw].(func(*base.Module, int32, int32) int32)(m, xy, abv)
	a = m.M
	fU = aGK
tT:
	abx = 1390
	if fU == 0 {
		xH = abx
		xI = bO
		goto b3
	}
	aGM = m.G1
	aGN = *(*int32)(unsafe.Add(a, uint32(aGM)+uint32(_consts[26])))
	aGO = *(*int32)(unsafe.Add(a, uint32(j)))
	aGP = m.Env.PyObject_SetItem(m, fU, aGN, aGO)
	a = m.M
	if 0 <= aGP {
		goto tU
	}
	xz = 0
	pD = abx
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
	J = abV
	K = abQ
	L = i
	v = abR
	w = abS
	x = abT
	y = abU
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
	abQ = pJ
	abR = xJ
	abS = xJ
	abT = xJ
	abU = pK
	abV = pL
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
	aa4 = 0
	aGs = m.G1
	aGt = *(*int32)(unsafe.Add(a, uint32(aGs)+uint32(_consts[27])))
	aa5 = 1
	cf = Fn2918(m, p, aGt, aa5, aa5)
	a = m.M
	if cf == 0 {
		yk = 1384
		yl = aa4
		ym = fR
		goto bp
	}
	aa6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa6 {
		goto jj
	}
	aa7 = aa6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa7
	if aa7 != 0 {
		goto jj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
jj:
	aGu = m.G1
	aa8 = *(*int32)(unsafe.Add(a, uint32(aGu)+uint32(_consts[101])))
	xo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aGv = *(*int32)(unsafe.Add(a, uint32(xo)+4))
	aa9 = *(*int32)(unsafe.Add(a, uint32(aGv)+72))
	if aa9 == 0 {
		goto tV
	}
	aGw = m.T0[aa9].(func(*base.Module, int32, int32) int32)(m, xo, aa8)
	a = m.M
	fS = aGw
tW:
	if fS != 0 {
		goto tX
	}
	xE = 1385
	xF = aa4
	goto b5
tV:
	aGx = m.Env.PyObject_GetAttr(m, xo, aa8)
	a = m.M
	fS = aGx
	goto tW
tX:
	aba = Fn2963(m, cf, fS)
	a = m.M
	if !(0 <= aba) {
		xp = 0
		pD = 1385
		pE = xp
		pF = xp
		pG = xp
		pH = fS
		pI = cf
		goto b4
	}
	abb = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < abb {
		goto jk
	}
	abc = abb + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = abc
	if abc != 0 {
		goto jk
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
jk:
	if aba == 0 {
		goto tY
	}
	aGy = m.G1
	aGz = *(*int32)(unsafe.Add(a, uint32(aGy)+uint32(_consts[35])))
	kp = Fn2776(m, aGz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kp
	kq = 1386
	if kp == 0 {
		xH = kq
		xI = cf
		goto b3
	}
	aGA = *(*int32)(unsafe.Add(a, uint32(kp)+4))
	aGB = m.G23
	if aGA == aGB {
		goto tZ
	}
	pz = -2147483647
	ig = 0
	pA = dn
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ig
	aGC = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aGC
	abh = m.G1
	aGD = *(*int32)(unsafe.Add(a, uint32(abh)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aGD
	fT = *(*int32)(unsafe.Add(a, uint32(abh)+uint32(_consts[36])))
	if fT != 0 {
		goto t0
	}
	abo = ig
t1:
	xv = 0
	abQ = kq
	abR = abo
	abS = xv
	abT = xv
	abU = xv
	abV = cf
	goto ji
tY:
	aGF = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(aGF)+uint32(_consts[8])))
	abr = *(*int32)(unsafe.Add(a, uint32(xw)))
	if 1073741823 < abr {
		abs = xw
		goto t2
	}
	*(*int32)(unsafe.Add(a, uint32(xw))) = abr + 1
	aGG = m.G1
	aGH = *(*int32)(unsafe.Add(a, uint32(aGG)+uint32(_consts[8])))
	abs = aGH
t2:
	xx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = abs
	abt = *(*int32)(unsafe.Add(a, uint32(xx)))
	if 1073741823 < abt {
		bO = cf
		goto b2
	}
	abu = abt + -1
	*(*int32)(unsafe.Add(a, uint32(xx))) = abu
	if abu != 0 {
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
	abd = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < abd {
		goto t3
	}
	*(*int32)(unsafe.Add(a, uint32(kr))) = abd + 1
t3:
	abe = *(*int32)(unsafe.Add(a, uint32(xq)))
	if 1073741823 < abe {
		goto t4
	}
	*(*int32)(unsafe.Add(a, uint32(xq))) = abe + 1
t4:
	xr = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = xq
	xs = 2
	xt = b + 48
	abf = *(*int32)(unsafe.Add(a, uint32(xr)))
	if 1073741823 < abf {
		pz = xs
		ig = kr
		pA = xt
		goto b6
	}
	abg = abf + -1
	*(*int32)(unsafe.Add(a, uint32(xr))) = abg
	if abg != 0 {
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
	Fn2831(m, ks, kt, kt)
	a = m.M
	abp = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < abp {
		xE = kq
		xF = kt
		goto b5
	}
	abq = abp + -1
	*(*int32)(unsafe.Add(a, uint32(ks))) = abq
	if abq != 0 {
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
	abi = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < abi {
		goto t6
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = abi + 1
t6:
	aGE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ks = m.Env.PyObject_Vectorcall(m, aGE, pA, pz, fT)
	a = m.M
	Fn2762(m, ig)
	a = m.M
	abj = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < abj {
		goto jl
	}
	abk = abj + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = abk
	if abk != 0 {
		goto jl
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
jl:
	xu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	abl = *(*int32)(unsafe.Add(a, uint32(xu)))
	if 1073741823 < abl {
		goto jm
	}
	abm = abl + -1
	*(*int32)(unsafe.Add(a, uint32(xu))) = abm
	if abm != 0 {
		goto jm
	}
	m.Env.X_Py_Dealloc(m, xu)
	a = m.M
jm:
	abn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = abn
	if ks != 0 {
		goto t5
	}
	abo = abn
	goto t1
tS:
	aGL = m.Env.PyObject_GetAttr(m, xy, abv)
	a = m.M
	fU = aGL
	goto tT
tU:
	aby = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < aby {
		goto jn
	}
	abz = aby + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = abz
	if abz != 0 {
		goto jn
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
jn:
	abA = 1396
	aGQ = m.G1
	aGR = *(*int32)(unsafe.Add(a, uint32(aGQ)+uint32(_consts[31])))
	ih = Fn2776(m, aGR)
	a = m.M
	if ih == 0 {
		xH = abA
		xI = bO
		goto b3
	}
	abB = Fn3002(m, e, ih)
	a = m.M
	if !(0 <= abB) {
		xA = 0
		pD = abA
		pE = xA
		pF = xA
		pG = xA
		pH = ih
		pI = bO
		goto b4
	}
	abC = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < abC {
		goto jo
	}
	abD = abC + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = abD
	if abD != 0 {
		goto jo
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
jo:
	if abB == 0 {
		goto az
	}
	pB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pB
	abE = *(*int32)(unsafe.Add(a, uint32(pB)))
	if 1073741823 < abE {
		abF = pB
		goto t7
	}
	*(*int32)(unsafe.Add(a, uint32(pB))) = abE + 1
	aGS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	abF = aGS
t7:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = abF
	abG = m.G1
	aGT = *(*int32)(unsafe.Add(a, uint32(abG)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aGT
	xB = 0
	aGU = *(*int32)(unsafe.Add(a, uint32(abG)+uint32(_consts[42])))
	pC = m.Env.PyObject_VectorcallMethod(m, aGU, b+48, int32(-2147483646), xB)
	a = m.M
	aGV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2762(m, aGV)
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
	abJ = 0
	aGW = m.G1
	aGX = *(*int32)(unsafe.Add(a, uint32(aGW)+uint32(_consts[49])))
	xC = Fn2776(m, aGX)
	a = m.M
	if xC != 0 {
		goto t9
	}
	pJ = 1400
	pK = abJ
	pL = bO
	goto ay
t8:
	abH = *(*int32)(unsafe.Add(a, uint32(pC)))
	if 1073741823 < abH {
		goto az
	}
	abI = abH + -1
	*(*int32)(unsafe.Add(a, uint32(pC))) = abI
	if abI != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, pC)
	a = m.M
	goto az
t9:
	abK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < abK {
		goto jp
	}
	abL = abK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = abL
	if abL != 0 {
		goto jp
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
jp:
	aGY = m.G1
	aGZ = *(*int32)(unsafe.Add(a, uint32(j)))
	aG0 = *(*int32)(unsafe.Add(a, uint32(aGY)+uint32(_consts[27])))
	abM = 1
	abN = Fn3007(m, aGZ, aG0, abM, abM)
	a = m.M
	if abN == 0 {
		ea = 0
		mc = e
		md = bO
		me = 1401
		mf = i
		mg = ea
		mh = ea
		mi = ea
		mj = abJ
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
	*(*int32)(unsafe.Add(a, uint32(j))) = abN
	abO = *(*int32)(unsafe.Add(a, uint32(xD)))
	if 1073741823 < abO {
		goto jq
	}
	abP = abO + -1
	*(*int32)(unsafe.Add(a, uint32(xD))) = abP
	if abP != 0 {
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
	aci = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aci {
		goto b7
	}
	acj = aci + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = acj
	if acj != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
b7:
	ack = 0
	aG4 = m.G1
	aG5 = *(*int32)(unsafe.Add(a, uint32(aG4)+uint32(_consts[8])))
	acl = Fn3025(m, bP, aG5)
	a = m.M
	if !(ack <= acl) {
		ahC = 1297
		ahD = ack
		goto dj
	}
	if acl == 0 {
		qa = t
		goto as
	}
	acm = 0
	aG6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = Fn2992(m, bP, aG6, acm)
	a = m.M
	if a6 == 0 {
		ahC = 1298
		ahD = acm
		goto dj
	}
	Fn2762(m, t)
	a = m.M
	acn = 0
	aG7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	aco = Fn2976(m, a6, aG7)
	a = m.M
	if !(acn <= aco) {
		acp = 0
		aht = 1300
		ahu = acp
		ahv = acn
		ahw = acp
		goto dl
	}
	if aco != 0 {
		qa = a6
		goto as
	}
	pN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	acq = *(*int32)(unsafe.Add(a, uint32(pN)))
	if 1073741823 < acq {
		goto ua
	}
	*(*int32)(unsafe.Add(a, uint32(pN))) = acq + 1
ua:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pN
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a6
	aG8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG8
	acr = m.G1
	aG9 = *(*int32)(unsafe.Add(a, uint32(acr)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG9
	aHa = *(*int32)(unsafe.Add(a, uint32(acr)+uint32(_consts[47])))
	cg = m.Env.PyObject_VectorcallMethod(m, aHa, b+48, int32(-2147483644), int32(0))
	a = m.M
	Fn2762(m, pN)
	a = m.M
	if cg == 0 {
		kK = 1301
		goto ac
	}
	aHb = m.G9
	if cg == aHb {
		goto jr
	}
	aHc = m.G10
	if cg == aHc {
		goto jr
	}
	aHd = m.G5
	if cg != aHd {
		goto ub
	}
jr:
	aHe = m.G9
	aeS = base.B2i32(cg == aHe)
	goto dn
ub:
	acs = m.Env.PyObject_IsTrue(m, cg)
	a = m.M
	if 0 <= acs {
		aeS = acs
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
	if act == 0 {
		goto uc
	}
	aHg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ij = Fn2783(m, aHg, d)
	a = m.M
	if ij != 0 {
		goto ud
	}
	aeO = 1324
	aeP = xM
	goto dp
uc:
	xQ = 0
	aHp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	acI = Fn3023(m, d, aHp)
	a = m.M
	if xQ <= acI {
		goto ue
	}
	bw = 1329
	bx = xQ
	goto k
ud:
	acu = 0
	acv = Fn2976(m, ij, e)
	a = m.M
	if !(acu <= acv) {
		xN = 0
		eJ = e
		eK = 1324
		eL = xN
		eM = xN
		eN = xN
		eO = ij
		eP = acu
		eQ = g
		goto u
	}
	acw = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < acw {
		goto js
	}
	acx = acw + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = acx
	if acx != 0 {
		goto js
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
js:
	if acv == 0 {
		goto uf
	}
	aHh = m.G1
	aHi = *(*int32)(unsafe.Add(a, uint32(aHh)+uint32(_consts[27])))
	acy = 1
	pO = Fn2918(m, d, aHi, acy, acy)
	a = m.M
	if pO != 0 {
		goto ug
	}
	bw = 1325
	bx = 0
	goto k
uf:
	aHj = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(aHj)+uint32(_consts[8])))
	acB = *(*int32)(unsafe.Add(a, uint32(xO)))
	if 1073741823 < acB {
		kw = xO
		goto uh
	}
	*(*int32)(unsafe.Add(a, uint32(xO))) = acB + 1
	aHk = m.G1
	aHl = *(*int32)(unsafe.Add(a, uint32(aHk)+uint32(_consts[8])))
	kw = aHl
uh:
	acC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < acC {
		goto jt
	}
	acD = acC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = acD
	if acD != 0 {
		goto jt
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
jt:
	aHm = m.G1
	aHn = *(*int32)(unsafe.Add(a, uint32(j)))
	aHo = *(*int32)(unsafe.Add(a, uint32(aHm)+uint32(_consts[27])))
	acE = 1
	acF = Fn3007(m, aHn, aHo, acE, acE)
	a = m.M
	if acF != 0 {
		goto ui
	}
	zP = 1328
	zQ = 0
	zR = kw
	goto bi
ug:
	acz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < acz {
		af = i
		ag = k
		ah = l
		ai = pO
		goto b
	}
	acA = acz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = acA
	if acA != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(j))) = acF
	acG = *(*int32)(unsafe.Add(a, uint32(xP)))
	if 1073741823 < acG {
		af = i
		ag = k
		ah = l
		ai = kw
		goto b
	}
	acH = acG + -1
	*(*int32)(unsafe.Add(a, uint32(xP))) = acH
	if acH != 0 {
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
	if acI == 0 {
		goto uj
	}
	aHq = m.G1
	aHr = *(*int32)(unsafe.Add(a, uint32(aHq)+uint32(_consts[31])))
	ik = Fn2776(m, aHr)
	a = m.M
	if ik != 0 {
		goto uk
	}
	aeO = 1330
	aeP = xQ
	goto dp
uj:
	aHL = m.G1
	ac9 = 0
	aHM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aHN = *(*int32)(unsafe.Add(a, uint32(aHL)+uint32(_consts[27])))
	im = Fn2918(m, aHM, aHN, 1, ac9)
	a = m.M
	if im != 0 {
		goto ul
	}
	ada = 0
	eD = e
	eE = 1339
	eF = ada
	eG = ada
	eH = ac9
	eI = g
	goto t
uk:
	acJ = 0
	acK = Fn2976(m, e, ik)
	a = m.M
	if !(acJ <= acK) {
		xR = 0
		eJ = e
		eK = 1330
		eL = xR
		eM = xR
		eN = xR
		eO = ik
		eP = acJ
		eQ = g
		goto u
	}
	acL = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < acL {
		goto ju
	}
	acM = acL + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = acM
	if acM != 0 {
		goto ju
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
ju:
	if acK == 0 {
		goto um
	}
	aHs = m.G1
	acN = 0
	aHt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aHu = *(*int32)(unsafe.Add(a, uint32(aHs)+uint32(_consts[27])))
	pP = Fn2918(m, aHt, aHu, 1, acN)
	a = m.M
	if pP != 0 {
		goto un
	}
	bw = 1331
	bx = acN
	goto k
um:
	acQ = 1332
	aHv = m.G1
	aHw = *(*int32)(unsafe.Add(a, uint32(aHv)+uint32(_consts[33])))
	il = Fn2776(m, aHw)
	a = m.M
	if il == 0 {
		aeN = acQ
		goto dq
	}
	acR = 0
	acS = Fn2976(m, e, il)
	a = m.M
	if acR <= acS {
		goto uo
	}
	xS = 0
	eJ = e
	eK = acQ
	eL = xS
	eM = xS
	eN = xS
	eO = il
	eP = acR
	eQ = g
	goto u
un:
	acO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < acO {
		af = i
		ag = k
		ah = l
		ai = pP
		goto b
	}
	acP = acO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = acP
	if acP != 0 {
		af = i
		ag = k
		ah = l
		ai = pP
		goto b
	}
	iH = pP
	goto G
uo:
	acT = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < acT {
		goto jv
	}
	acU = acT + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = acU
	if acU != 0 {
		goto jv
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
jv:
	if acS == 0 {
		goto up
	}
	aHx = m.G1
	acV = 0
	aHy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aHz = *(*int32)(unsafe.Add(a, uint32(aHx)+uint32(_consts[39])))
	pQ = Fn2918(m, aHy, aHz, 2, acV)
	a = m.M
	if pQ != 0 {
		goto uq
	}
	bw = 1333
	bx = acV
	goto k
up:
	xT = 0
	aHA = m.G1
	aHB = *(*int32)(unsafe.Add(a, uint32(aHA)+uint32(_consts[77])))
	acY = m.Env.PySequence_Contains(m, aHB, e)
	a = m.M
	if xT <= acY {
		goto ur
	}
	bw = 1334
	bx = xT
	goto k
uq:
	acW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < acW {
		af = i
		ag = k
		ah = l
		ai = pQ
		goto b
	}
	acX = acW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = acX
	if acX != 0 {
		af = i
		ag = k
		ah = l
		ai = pQ
		goto b
	}
	iH = pQ
	goto G
ur:
	if acY != 1 {
		goto us
	}
	aHC = m.G1
	acZ = 0
	aHD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aHE = *(*int32)(unsafe.Add(a, uint32(aHC)+uint32(_consts[105])))
	pR = Fn2918(m, aHD, aHE, 3, acZ)
	a = m.M
	if pR != 0 {
		goto ut
	}
	bw = 1335
	bx = acZ
	goto k
us:
	aHF = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(aHF)+uint32(_consts[8])))
	ac2 = *(*int32)(unsafe.Add(a, uint32(xU)))
	if 1073741823 < ac2 {
		kx = xU
		goto uu
	}
	*(*int32)(unsafe.Add(a, uint32(xU))) = ac2 + 1
	aHG = m.G1
	aHH = *(*int32)(unsafe.Add(a, uint32(aHG)+uint32(_consts[8])))
	kx = aHH
uu:
	ac3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac3 {
		goto jw
	}
	ac4 = ac3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac4
	if ac4 != 0 {
		goto jw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
jw:
	aHI = m.G1
	aHJ = *(*int32)(unsafe.Add(a, uint32(j)))
	aHK = *(*int32)(unsafe.Add(a, uint32(aHI)+uint32(_consts[27])))
	ac5 = 1
	ac6 = Fn3007(m, aHJ, aHK, ac5, ac5)
	a = m.M
	if ac6 != 0 {
		goto uv
	}
	zP = 1338
	zQ = xT
	zR = kx
	goto bi
ut:
	ac0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac0 {
		af = i
		ag = k
		ah = l
		ai = pR
		goto b
	}
	ac1 = ac0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac1
	if ac1 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(j))) = ac6
	ac7 = *(*int32)(unsafe.Add(a, uint32(xV)))
	if 1073741823 < ac7 {
		af = i
		ag = k
		ah = l
		ai = kx
		goto b
	}
	ac8 = ac7 + -1
	*(*int32)(unsafe.Add(a, uint32(xV))) = ac8
	if ac8 != 0 {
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
	adb = 0
	adc = Fn3023(m, d, im)
	a = m.M
	if !(adb <= adc) {
		xW = 0
		eJ = e
		eK = 1339
		eL = xW
		eM = xW
		eN = xW
		eO = im
		eP = adb
		eQ = g
		goto u
	}
	add = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < add {
		goto jx
	}
	ade = add + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = ade
	if ade != 0 {
		goto jx
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
jx:
	if adc == 0 {
		goto uw
	}
	adf = 1340
	aHO = m.G1
	aHP = *(*int32)(unsafe.Add(a, uint32(aHO)+uint32(_consts[32])))
	in = Fn2776(m, aHP)
	a = m.M
	if in == 0 {
		aeN = adf
		goto dq
	}
	adg = 0
	adh = Fn2976(m, e, in)
	a = m.M
	if adg <= adh {
		goto ux
	}
	xX = 0
	eJ = e
	eK = adf
	eL = xX
	eM = xX
	eN = xX
	eO = in
	eP = adg
	eQ = g
	goto u
uw:
	aIb = m.G1
	adJ = 0
	aIc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aId = *(*int32)(unsafe.Add(a, uint32(aIb)+uint32(_consts[39])))
	io = Fn2918(m, aIc, aId, 2, adJ)
	a = m.M
	if io != 0 {
		goto uy
	}
	adK = 0
	eD = e
	eE = 1349
	eF = adK
	eG = adK
	eH = adJ
	eI = g
	goto t
ux:
	adi = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < adi {
		goto jy
	}
	adj = adi + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = adj
	if adj != 0 {
		goto jy
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
jy:
	if adh == 0 {
		goto uz
	}
	pS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pS
	adk = *(*int32)(unsafe.Add(a, uint32(pS)))
	if 1073741823 < adk {
		adl = pS
		goto uA
	}
	*(*int32)(unsafe.Add(a, uint32(pS))) = adk + 1
	aHQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	adl = aHQ
uA:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = adl
	adm = m.G1
	aHR = *(*int32)(unsafe.Add(a, uint32(adm)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aHR
	pT = 0
	aHS = *(*int32)(unsafe.Add(a, uint32(adm)+uint32(_consts[42])))
	pU = m.Env.PyObject_VectorcallMethod(m, aHS, b+48, int32(-2147483646), pT)
	a = m.M
	aHT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2762(m, aHT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pT
	if pU != 0 {
		goto uB
	}
	bw = 1341
	bx = pT
	goto k
uz:
	aH5 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(aH5)+uint32(_consts[8])))
	adC = *(*int32)(unsafe.Add(a, uint32(x4)))
	if 1073741823 < adC {
		ky = x4
		goto uC
	}
	*(*int32)(unsafe.Add(a, uint32(x4))) = adC + 1
	aH6 = m.G1
	aH7 = *(*int32)(unsafe.Add(a, uint32(aH6)+uint32(_consts[8])))
	ky = aH7
uC:
	adD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < adD {
		goto jz
	}
	adE = adD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = adE
	if adE != 0 {
		goto jz
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
jz:
	aH8 = m.G1
	aH9 = *(*int32)(unsafe.Add(a, uint32(j)))
	aIa = *(*int32)(unsafe.Add(a, uint32(aH8)+uint32(_consts[27])))
	adF = 1
	adG = Fn3007(m, aH9, aIa, adF, adF)
	a = m.M
	if adG != 0 {
		goto uD
	}
	yk = 1348
	yl = 0
	ym = ky
	goto bp
uB:
	adn = *(*int32)(unsafe.Add(a, uint32(pU)))
	if 1073741823 < adn {
		goto jA
	}
	ado = adn + -1
	*(*int32)(unsafe.Add(a, uint32(pU))) = ado
	if ado != 0 {
		goto jA
	}
	m.Env.X_Py_Dealloc(m, pU)
	a = m.M
jA:
	aHU = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(aHU)+uint32(_consts[8])))
	adp = *(*int32)(unsafe.Add(a, uint32(xY)))
	if 1073741823 < adp {
		xZ = xY
		goto uE
	}
	*(*int32)(unsafe.Add(a, uint32(xY))) = adp + 1
	aHV = m.G1
	aHW = *(*int32)(unsafe.Add(a, uint32(aHV)+uint32(_consts[8])))
	xZ = aHW
uE:
	adq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < adq {
		goto jB
	}
	adr = adq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = adr
	if adr != 0 {
		goto jB
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
jB:
	aHX = m.G1
	x0 = *(*int32)(unsafe.Add(a, uint32(aHX)+uint32(_consts[8])))
	ads = *(*int32)(unsafe.Add(a, uint32(x0)))
	if 1073741823 < ads {
		adt = x0
		goto uF
	}
	*(*int32)(unsafe.Add(a, uint32(x0))) = ads + 1
	aHY = m.G1
	aHZ = *(*int32)(unsafe.Add(a, uint32(aHY)+uint32(_consts[8])))
	adt = aHZ
uF:
	x1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = adt
	adu = *(*int32)(unsafe.Add(a, uint32(x1)))
	if 1073741823 < adu {
		goto jC
	}
	adv = adu + -1
	*(*int32)(unsafe.Add(a, uint32(x1))) = adv
	if adv != 0 {
		goto jC
	}
	m.Env.X_Py_Dealloc(m, x1)
	a = m.M
jC:
	aH0 = m.G1
	x2 = *(*int32)(unsafe.Add(a, uint32(aH0)+uint32(_consts[8])))
	adw = *(*int32)(unsafe.Add(a, uint32(x2)))
	if 1073741823 < adw {
		x3 = x2
		goto uG
	}
	*(*int32)(unsafe.Add(a, uint32(x2))) = adw + 1
	aH1 = m.G1
	aH2 = *(*int32)(unsafe.Add(a, uint32(aH1)+uint32(_consts[8])))
	x3 = aH2
uG:
	adx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < adx {
		goto jD
	}
	ady = adx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ady
	if ady != 0 {
		goto jD
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
jD:
	aH3 = m.G1
	aH4 = *(*int32)(unsafe.Add(a, uint32(aH3)+uint32(_consts[40])))
	adz = Fn2776(m, aH4)
	a = m.M
	if adz == 0 {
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
	adA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < adA {
		goto bn
	}
	adB = adA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = adB
	if adB != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto bn
uD:
	x5 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = adG
	adH = *(*int32)(unsafe.Add(a, uint32(x5)))
	if 1073741823 < adH {
		af = i
		ag = k
		ah = l
		ai = ky
		goto b
	}
	adI = adH + -1
	*(*int32)(unsafe.Add(a, uint32(x5))) = adI
	if adI != 0 {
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
	adL = 0
	adM = Fn3023(m, d, io)
	a = m.M
	if !(adL <= adM) {
		x6 = 0
		eJ = e
		eK = 1349
		eL = x6
		eM = x6
		eN = x6
		eO = io
		eP = adL
		eQ = g
		goto u
	}
	adN = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < adN {
		goto jE
	}
	adO = adN + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = adO
	if adO != 0 {
		goto jE
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
jE:
	if adM == 0 {
		goto nh
	}
	adP = 1350
	aIe = m.G1
	aIf = *(*int32)(unsafe.Add(a, uint32(aIe)+uint32(_consts[33])))
	ip = Fn2776(m, aIf)
	a = m.M
	if ip != 0 {
		goto nl
	}
	x7 = adP
	goto bq
nm:
	adS = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < adS {
		goto jF
	}
	adT = adS + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = adT
	if adT != 0 {
		goto jF
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
jF:
	if adR == 0 {
		goto uH
	}
	pV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pV
	adU = *(*int32)(unsafe.Add(a, uint32(pV)))
	if 1073741823 < adU {
		adV = pV
		goto uI
	}
	*(*int32)(unsafe.Add(a, uint32(pV))) = adU + 1
	aIg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	adV = aIg
uI:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = adV
	adW = m.G1
	aIh = *(*int32)(unsafe.Add(a, uint32(adW)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aIh
	pW = 0
	aIi = *(*int32)(unsafe.Add(a, uint32(adW)+uint32(_consts[42])))
	pX = m.Env.PyObject_VectorcallMethod(m, aIi, b+48, int32(-2147483646), pW)
	a = m.M
	aIj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2762(m, aIj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pW
	if pX != 0 {
		goto uJ
	}
	f8 = 1351
	f9 = pW
	goto x
uH:
	aIm = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(aIm)+uint32(_consts[8])))
	ad1 = *(*int32)(unsafe.Add(a, uint32(x9)))
	if 1073741823 < ad1 {
		kz = x9
		goto uK
	}
	*(*int32)(unsafe.Add(a, uint32(x9))) = ad1 + 1
	aIn = m.G1
	aIo = *(*int32)(unsafe.Add(a, uint32(aIn)+uint32(_consts[8])))
	kz = aIo
uK:
	ad2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad2 {
		goto jG
	}
	ad3 = ad2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad3
	if ad3 != 0 {
		goto jG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
jG:
	aIp = m.G1
	aIq = *(*int32)(unsafe.Add(a, uint32(j)))
	aIr = *(*int32)(unsafe.Add(a, uint32(aIp)+uint32(_consts[27])))
	ad4 = 1
	ad5 = Fn3007(m, aIq, aIr, ad4, ad4)
	a = m.M
	if ad5 != 0 {
		goto uL
	}
	yk = 1355
	yl = 0
	ym = kz
	goto bp
uJ:
	adX = *(*int32)(unsafe.Add(a, uint32(pX)))
	if 1073741823 < adX {
		goto jH
	}
	adY = adX + -1
	*(*int32)(unsafe.Add(a, uint32(pX))) = adY
	if adY != 0 {
		goto jH
	}
	m.Env.X_Py_Dealloc(m, pX)
	a = m.M
jH:
	aIk = m.G1
	aIl = *(*int32)(unsafe.Add(a, uint32(aIk)+uint32(_consts[82])))
	pY = Fn2776(m, aIl)
	a = m.M
	if pY == 0 {
		f8 = 1352
		f9 = pW
		goto x
	}
	adZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < adZ {
		ir = i
		is = n
		it = o
		iu = pY
		goto I
	}
	ad0 = adZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad0
	if ad0 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(j))) = ad5
	ad6 = *(*int32)(unsafe.Add(a, uint32(ya)))
	if 1073741823 < ad6 {
		af = i
		ag = k
		ah = l
		ai = kz
		goto b
	}
	ad7 = ad6 + -1
	*(*int32)(unsafe.Add(a, uint32(ya))) = ad7
	if ad7 != 0 {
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
	aIx = m.Env.PyObject_GetAttr(m, ec, ad9)
	a = m.M
	c3 = aIx
	goto nj
nk:
	aec = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < aec {
		goto jI
	}
	aed = aec + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = aed
	if aed != 0 {
		goto jI
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
jI:
	aIy = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	aIz = m.G23
	if aIy == aIz {
		goto uM
	}
	pZ = -2147483645
	p0 = m4
	fV = c3
b8:
	aIA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aIA
	aIB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aIB
	aO2 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO2
	aei = 0
	bv = Fn2784(m, fV, p0, pZ, aei)
	a = m.M
	aIC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2762(m, aIC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aei
	aej = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < aej {
		goto jJ
	}
	aek = aej + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = aek
	if aek != 0 {
		goto jJ
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
jJ:
	if bv == 0 {
		goto ds
	}
	Fn2762(m, g)
	a = m.M
	aID = m.G5
	if bv != aID {
		goto uN
	}
	c4 = e
b9:
	aIK = m.G1
	aIL = *(*int32)(unsafe.Add(a, uint32(aIK)+uint32(_consts[31])))
	iq = Fn2776(m, aIL)
	a = m.M
	if iq != 0 {
		goto uO
	}
	p2 = 0
	aeF = 1363
	aeG = p2
	aeH = p2
	aeI = p2
	aeJ = p2
	goto dt
uM:
	yb = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = yb
	kA = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	aee = *(*int32)(unsafe.Add(a, uint32(yb)))
	if 1073741823 < aee {
		goto uP
	}
	*(*int32)(unsafe.Add(a, uint32(yb))) = aee + 1
uP:
	aef = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < aef {
		goto uQ
	}
	*(*int32)(unsafe.Add(a, uint32(kA))) = aef + 1
uQ:
	yc = 4
	yd = b + 48
	aeg = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aeg {
		pZ = yc
		p0 = yd
		fV = kA
		goto b8
	}
	aeh = aeg + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = aeh
	if aeh != 0 {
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
	ael = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ael {
		goto uR
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ael + 1
uR:
	ye = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ye
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bv
	aIE = m.G1
	aIF = *(*int32)(unsafe.Add(a, uint32(aIE)+uint32(_consts[81])))
	aem = m.Env.PyObject_VectorcallMethod(m, aIF, b+48, int32(-2147483647), ye)
	a = m.M
	Fn2762(m, bv)
	a = m.M
	if aem == 0 {
		yo = 1359
		yp = ye
		goto bo
	}
	yf = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aem
	aen = *(*int32)(unsafe.Add(a, uint32(yf)))
	if 1073741823 < aen {
		goto jK
	}
	aeo = aen + -1
	*(*int32)(unsafe.Add(a, uint32(yf))) = aeo
	if aeo != 0 {
		goto jK
	}
	m.Env.X_Py_Dealloc(m, yf)
	a = m.M
jK:
	yg = 0
	aIG = *(*int32)(unsafe.Add(a, uint32(j)))
	aIH = *(*int32)(unsafe.Add(a, uint32(ac)))
	aep = Fn2976(m, aIG, aIH)
	a = m.M
	if !(yg <= aep) {
		yo = 1360
		yp = yg
		goto bo
	}
	if aep != 0 {
		a2 = e
		a3 = bv
		goto E
	}
	aII = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aIJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p1 = Fn2783(m, aII, aIJ)
	a = m.M
	if p1 == 0 {
		yo = 1362
		yp = yg
		goto bo
	}
	aeq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aeq {
		c4 = p1
		goto b9
	}
	aer = aeq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aer
	if aer != 0 {
		c4 = p1
		goto b9
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c4 = p1
	goto b9
uO:
	aes = Fn2976(m, c4, iq)
	a = m.M
	if !(0 <= aes) {
		yh = 0
		aeF = 1363
		aeG = yh
		aeH = yh
		aeI = yh
		aeJ = iq
		goto dt
	}
	aet = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < aet {
		goto jL
	}
	aeu = aet + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = aeu
	if aeu != 0 {
		goto jL
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
jL:
	if aes == 0 {
		goto uS
	}
	aIM = m.G1
	aev = 0
	aIN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aIO = *(*int32)(unsafe.Add(a, uint32(aIM)+uint32(_consts[27])))
	p3 = Fn2918(m, aIN, aIO, 1, aev)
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
	y = aev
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
	aIP = m.G1
	yi = *(*int32)(unsafe.Add(a, uint32(aIP)+uint32(_consts[8])))
	aey = *(*int32)(unsafe.Add(a, uint32(yi)))
	if 1073741823 < aey {
		kB = yi
		goto uU
	}
	*(*int32)(unsafe.Add(a, uint32(yi))) = aey + 1
	aIQ = m.G1
	aIR = *(*int32)(unsafe.Add(a, uint32(aIQ)+uint32(_consts[8])))
	kB = aIR
uU:
	aez = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aez {
		goto jM
	}
	aeA = aez + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aeA
	if aeA != 0 {
		goto jM
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
jM:
	aIS = m.G1
	aIT = *(*int32)(unsafe.Add(a, uint32(j)))
	aIU = *(*int32)(unsafe.Add(a, uint32(aIS)+uint32(_consts[27])))
	aeB = 1
	aeC = Fn3007(m, aIT, aIU, aeB, aeB)
	a = m.M
	if aeC != 0 {
		goto uV
	}
	p4 = 0
	anX = 1367
	anY = p4
	anZ = p4
	an0 = p4
	an1 = p4
	an2 = c4
	an3 = bv
	an4 = kB
	goto cw
uT:
	aew = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aew {
		kC = p3
		goto ad
	}
	aex = aew + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aex
	if aex != 0 {
		kC = p3
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	kC = p3
	goto ad
uV:
	yj = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aeC
	aeD = *(*int32)(unsafe.Add(a, uint32(yj)))
	if 1073741823 < aeD {
		kC = kB
		goto ad
	}
	aeE = aeD + -1
	*(*int32)(unsafe.Add(a, uint32(yj))) = aeE
	if aeE != 0 {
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
	aeX = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < aeX {
		goto jN
	}
	aeY = aeX + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = aeY
	if aeY != 0 {
		goto jN
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
jN:
	if aeW == 0 {
		goto jO
	}
	aIY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ch = Fn2783(m, aIY, a6)
	a = m.M
	if ch == 0 {
		kK = fW
		goto ac
	}
	aIZ = m.G1
	aI0 = *(*int32)(unsafe.Add(a, uint32(aIZ)+uint32(_consts[31])))
	iw = Fn2776(m, aI0)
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
	aI3 = m.G1
	ae8 = *(*int32)(unsafe.Add(a, uint32(aI3)+uint32(_consts[106])))
	yA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aI4 = *(*int32)(unsafe.Add(a, uint32(yA)+4))
	ae9 = *(*int32)(unsafe.Add(a, uint32(aI4)+72))
	if ae9 == 0 {
		goto uX
	}
	aI5 = m.T0[ae9].(func(*base.Module, int32, int32) int32)(m, yA, ae8)
	a = m.M
	iy = aI5
uY:
	p5 = 0
	if iy != 0 {
		goto uZ
	}
	afa = 0
	aht = 1304
	ahu = afa
	ahv = afa
	ahw = p5
	goto dl
uW:
	aeZ = Fn2976(m, ch, iw)
	a = m.M
	if !(0 <= aeZ) {
		yx = 0
		yV = fW
		yW = yx
		yX = yx
		yY = yx
		yZ = ch
		y0 = iw
		goto bk
	}
	ae0 = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < ae0 {
		goto jP
	}
	ae1 = ae0 + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = ae1
	if ae1 != 0 {
		goto jP
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
jP:
	if aeZ != 0 {
		ae5 = 0
		goto jQ
	}
	aI1 = m.G1
	aI2 = *(*int32)(unsafe.Add(a, uint32(aI1)+uint32(_consts[33])))
	ix = Fn2776(m, aI2)
	a = m.M
	if ix != 0 {
		goto u0
	}
	yy = 0
	ahx = fW
	ahy = yy
	ahz = yy
	ahA = yy
	ahB = ch
	goto dk
jQ:
	ae6 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ae6 {
		goto jR
	}
	ae7 = ae6 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ae7
	if ae7 != 0 {
		goto jR
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
jR:
	if ae5 == 0 {
		qa = a6
		goto as
	}
	goto jO
u0:
	ae2 = Fn2976(m, ch, ix)
	a = m.M
	if !(0 <= ae2) {
		yz = 0
		yV = fW
		yW = yz
		yX = yz
		yY = yz
		yZ = ch
		y0 = ix
		goto bk
	}
	ae3 = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < ae3 {
		goto jS
	}
	ae4 = ae3 + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = ae4
	if ae4 != 0 {
		goto jS
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
jS:
	ae5 = base.B2i32(ae2 == 0)
	goto jQ
uX:
	aI6 = m.Env.PyObject_GetAttr(m, yA, ae8)
	a = m.M
	iy = aI6
	goto uY
uZ:
	afb = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < afb {
		goto jT
	}
	afc = afb + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = afc
	if afc != 0 {
		goto jT
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
jT:
	aI7 = m.G5
	if iy != aI7 {
		goto aA
	}
	aI8 = m.G1
	aI9 = *(*int32)(unsafe.Add(a, uint32(aI8)+uint32(_consts[88])))
	ee = Fn2776(m, aI9)
	a = m.M
	if ee != 0 {
		goto u1
	}
	yP = 1305
jU:
	afV = 0
	yR = yP
	yS = afV
	yT = afV
	yU = p5
	goto bl
aA:
	aJw = m.G1
	afI = *(*int32)(unsafe.Add(a, uint32(aJw)+uint32(_consts[106])))
	yN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aJx = *(*int32)(unsafe.Add(a, uint32(yN)+4))
	afJ = *(*int32)(unsafe.Add(a, uint32(aJx)+72))
	if afJ == 0 {
		goto u2
	}
	aJy = m.T0[afJ].(func(*base.Module, int32, int32) int32)(m, yN, afI)
	a = m.M
	c6 = aJy
u3:
	if c6 == 0 {
		goto jV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c6
	afK = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < afK {
		afL = c6
		goto u4
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = afK + 1
	aJA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	afL = aJA
u4:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = afL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bP
	aJB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJB
	aJC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJC
	aJD = m.G1
	aJE = *(*int32)(unsafe.Add(a, uint32(aJD)+uint32(_consts[90])))
	afM = 0
	ci = m.Env.PyObject_VectorcallMethod(m, aJE, b+48, int32(-2147483644), afM)
	a = m.M
	aJF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2762(m, aJF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = afM
	afN = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < afN {
		goto jW
	}
	afO = afN + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = afO
	if afO != 0 {
		goto jW
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
jW:
	if ci == 0 {
		goto jV
	}
	Fn2762(m, g)
	a = m.M
	aJG = m.G5
	if ci == aJG {
		goto u5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ci
	afP = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < afP {
		afQ = ci
		goto u6
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = afP + 1
	aJH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	afQ = aJH
u6:
	p9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = afQ
	aJI = m.G1
	aJJ = *(*int32)(unsafe.Add(a, uint32(aJI)+uint32(_consts[91])))
	afR = m.Env.PyObject_VectorcallMethod(m, aJJ, b+48, int32(-2147483647), p9)
	a = m.M
	aJK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2762(m, aJK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p9
	if afR != 0 {
		kJ = afR
		goto ca
	}
	fY = 0
	ahg = r
	ahh = 1309
	ahi = fY
	ahj = p9
	ahk = fY
	ahl = fY
	ahm = fY
	ahn = fY
	aho = fY
	ahp = fY
	ahq = a6
	ahr = bP
	ahs = ci
	goto dm
u1:
	aJa = m.G1
	afd = *(*int32)(unsafe.Add(a, uint32(aJa)+uint32(_consts[89])))
	aJb = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	afe = *(*int32)(unsafe.Add(a, uint32(aJb)+72))
	if afe == 0 {
		goto u7
	}
	aJc = m.T0[afe].(func(*base.Module, int32, int32) int32)(m, ee, afd)
	a = m.M
	yB = aJc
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
	aJd = m.Env.PyObject_GetAttr(m, ee, afd)
	a = m.M
	yB = aJd
	goto u8
u9:
	aff = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < aff {
		goto jX
	}
	afg = aff + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = afg
	if afg != 0 {
		goto jX
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
jX:
	aJe = m.G1
	aJf = *(*int32)(unsafe.Add(a, uint32(aJe)+uint32(_consts[88])))
	ef = Fn2776(m, aJf)
	a = m.M
	if ef == 0 {
		yP = 1306
		goto jU
	}
	aJg = m.G1
	afh = *(*int32)(unsafe.Add(a, uint32(aJg)+uint32(_consts[92])))
	aJh = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	afi = *(*int32)(unsafe.Add(a, uint32(aJh)+72))
	if afi == 0 {
		goto va
	}
	aJi = m.T0[afi].(func(*base.Module, int32, int32) int32)(m, ef, afh)
	a = m.M
	c5 = aJi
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
	aJj = m.Env.PyObject_GetAttr(m, ef, afh)
	a = m.M
	c5 = aJj
	goto vb
vc:
	afj = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < afj {
		goto jY
	}
	afk = afj + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = afk
	if afk != 0 {
		goto jY
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
jY:
	aJk = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	aJl = m.G23
	if aJk == aJl {
		goto vd
	}
	afp = -2147483647
	kE = c5
	afq = dn
	yE = 0
ve:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yE
	aJm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJm
	iz = Fn2784(m, kE, afq, afp, 0)
	a = m.M
	Fn2762(m, yE)
	a = m.M
	afr = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < afr {
		goto jZ
	}
	afs = afr + -1
	*(*int32)(unsafe.Add(a, uint32(kE))) = afs
	if afs != 0 {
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
	afl = *(*int32)(unsafe.Add(a, uint32(yD)))
	if 1073741823 < afl {
		goto vg
	}
	*(*int32)(unsafe.Add(a, uint32(yD))) = afl + 1
vg:
	afm = *(*int32)(unsafe.Add(a, uint32(yC)))
	if 1073741823 < afm {
		goto vh
	}
	*(*int32)(unsafe.Add(a, uint32(yC))) = afm + 1
vh:
	afn = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < afn {
		goto j0
	}
	afo = afn + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = afo
	if afo != 0 {
		goto j0
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
j0:
	afp = 2
	kE = yC
	afq = b + 48
	yE = yD
	goto ve
vf:
	aJn = m.G1
	aJo = *(*int32)(unsafe.Add(a, uint32(aJn)+uint32(_consts[107])))
	kF = m.Env.PyNumber_Add(m, iz, aJo)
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
	aft = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < aft {
		goto j1
	}
	afu = aft + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = afu
	if afu != 0 {
		goto j1
	}
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
j1:
	yF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aJp = *(*int32)(unsafe.Add(a, uint32(yF)+4))
	aJq = m.G23
	if aJp == aJq {
		goto vi
	}
	kI = 0
	p7 = dn
	p8 = -2147483647
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kF
	aJr = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fX = Fn2784(m, aJr, p7, p8, 0)
	a = m.M
	Fn2762(m, kI)
	a = m.M
	afz = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < afz {
		goto j2
	}
	afA = afz + -1
	*(*int32)(unsafe.Add(a, uint32(kF))) = afA
	if afA != 0 {
		goto j2
	}
	m.Env.X_Py_Dealloc(m, kF)
	a = m.M
j2:
	yK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	afB = *(*int32)(unsafe.Add(a, uint32(yK)))
	if 1073741823 < afB {
		goto j3
	}
	afC = afB + -1
	*(*int32)(unsafe.Add(a, uint32(yK))) = afC
	if afC != 0 {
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
	afv = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < afv {
		goto vk
	}
	*(*int32)(unsafe.Add(a, uint32(kH))) = afv + 1
vk:
	afw = *(*int32)(unsafe.Add(a, uint32(yG)))
	if 1073741823 < afw {
		goto vl
	}
	*(*int32)(unsafe.Add(a, uint32(yG))) = afw + 1
vl:
	yH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = yG
	yI = 2
	yJ = b + 48
	afx = *(*int32)(unsafe.Add(a, uint32(yH)))
	if 1073741823 < afx {
		kI = kH
		p7 = yJ
		p8 = yI
		goto cb
	}
	afy = afx + -1
	*(*int32)(unsafe.Add(a, uint32(yH))) = afy
	if afy != 0 {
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
	aJs = m.G1
	afD = *(*int32)(unsafe.Add(a, uint32(aJs)+uint32(_consts[106])))
	yL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aJt = *(*int32)(unsafe.Add(a, uint32(yL)+4))
	afE = *(*int32)(unsafe.Add(a, uint32(aJt)+76))
	if afE == 0 {
		goto vm
	}
	aJu = m.T0[afE].(func(*base.Module, int32, int32, int32) int32)(m, yL, afD, fX)
	a = m.M
	afF = aJu
vn:
	if 0 <= afF {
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
	aJv = m.Env.PyObject_SetAttr(m, yL, afD, fX)
	a = m.M
	afF = aJv
	goto vn
vo:
	afG = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < afG {
		goto aA
	}
	afH = afG + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = afH
	if afH != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
	goto aA
u2:
	aJz = m.Env.PyObject_GetAttr(m, yN, afI)
	a = m.M
	c6 = aJz
	goto u3
jV:
	yP = 1308
	goto jU
ca:
	afT = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < afT {
		c7 = kJ
		fZ = a6
		f0 = ci
		goto ar
	}
	afU = afT + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = afU
	if afU != 0 {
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
	aJL = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(aJL)+uint32(_consts[56])))
	afS = *(*int32)(unsafe.Add(a, uint32(yO)))
	if 1073741823 < afS {
		kJ = yO
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(yO))) = afS + 1
	aJM = m.G1
	aJN = *(*int32)(unsafe.Add(a, uint32(aJM)+uint32(_consts[56])))
	kJ = aJN
	goto ca
nc:
	if afW == 0 {
		goto vp
	}
	afX = 0
	aJQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	afY = Fn2992(m, c7, aJQ, afX)
	a = m.M
	if afY != 0 {
		goto vq
	}
	ag6 = 1312
	ag7 = afX
	goto nd
cc:
	be = f
	bf = r
	bg = af2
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
	af5 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < af5 {
		goto vr
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = af5 + 1
vr:
	af6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af7 = *(*int32)(unsafe.Add(a, uint32(af6)+4))
	af8 = *(*int32)(unsafe.Add(a, uint32(af7)+56))
	if af8 == 0 {
		goto vs
	}
	af9 = *(*int32)(unsafe.Add(a, uint32(af8)+4))
	if af9 != 0 {
		goto vt
	}
vs:
	aJS = *(*int32)(unsafe.Add(a, uint32(af7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJS
	aJT = m.G1
	aJU = m.G15
	aJV = *(*int32)(unsafe.Add(a, uint32(aJU)))
	aJW = m.Env.PyErr_Format(m, aJV, aJT+58385, b+16)
	a = m.M
	aga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aga
	ag8 = 1317
	ag9 = c8
	aha = aga
	goto ne
vq:
	y9 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = afY
	afZ = *(*int32)(unsafe.Add(a, uint32(y9)))
	if 1073741823 < afZ {
		goto j4
	}
	af0 = afZ + -1
	*(*int32)(unsafe.Add(a, uint32(y9))) = af0
	if af0 != 0 {
		goto j4
	}
	m.Env.X_Py_Dealloc(m, y9)
	a = m.M
j4:
	za = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af1 = *(*int32)(unsafe.Add(a, uint32(za)))
	if 1073741823 < af1 {
		af2 = za
		goto vu
	}
	*(*int32)(unsafe.Add(a, uint32(za))) = af1 + 1
	aJR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af2 = aJR
vu:
	af3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af3 {
		goto cc
	}
	af4 = af3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af4
	if af4 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto cc
vt:
	aJX = m.G1
	aJY = *(*int32)(unsafe.Add(a, uint32(aJX)+uint32(_consts[94])))
	agb = m.T0[af9].(func(*base.Module, int32, int32) int32)(m, af6, aJY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = agb
	kQ = 1317
	if agb == 0 {
		zm = r
		zn = kQ
		zo = c8
		zp = qb
		goto cd
	}
	aJZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aJ0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iA = Fn3026(m, aJZ, aJ0)
	a = m.M
	if iA == 0 {
		zm = r
		zn = kQ
		zo = c8
		zp = qb
		goto cd
	}
	aJ1 = m.G1
	aJ2 = *(*int32)(unsafe.Add(a, uint32(aJ1)+uint32(_consts[27])))
	c9 = Fn2918(m, iA, aJ2, 1, 0)
	a = m.M
	if c9 != 0 {
		goto vv
	}
	zb = 0
	agR = r
	agS = kQ
	agT = c8
	agU = zb
	agV = zb
	agW = zb
	agX = iA
vw:
	agY = agR
	agZ = agS
	ag0 = agT
	ag1 = agU
	ag2 = agV
	ag3 = agW
	ag4 = agX
	ag5 = 0
vx:
	zv = 0
	E = f
	F = agY
	G = d
	C = b
	H = c
	I = e
	J = p
	K = agZ
	L = i
	v = ag0
	w = ag1
	x = ag2
	y = ag3
	z = ag4
	A = ag5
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
	agR = agL
	agS = agM
	agT = agN
	agU = agO
	agV = agP
	agW = agQ
	agX = 0
	goto vw
ce:
	agL = zq
	agM = zr
	agN = zs
	agO = zt
	agP = zu
	agQ = 0
	goto j5
cd:
	zq = zm
	zr = zn
	zs = zo
	zt = zp
	zu = 0
	goto ce
vv:
	agc = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < agc {
		goto j6
	}
	agd = agc + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = agd
	if agd != 0 {
		goto j6
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
j6:
	zc = *(*int32)(unsafe.Add(a, uint32(j)))
	age = *(*int32)(unsafe.Add(a, uint32(zc)))
	if 1073741823 < age {
		cj = zc
		goto vy
	}
	*(*int32)(unsafe.Add(a, uint32(zc))) = age + 1
	aJ3 = *(*int32)(unsafe.Add(a, uint32(j)))
	cj = aJ3
vy:
	agf = Fn2963(m, c9, cj)
	a = m.M
	if !(0 <= agf) {
		zd = 0
		agY = r
		agZ = kQ
		ag0 = c8
		ag1 = zd
		ag2 = zd
		ag3 = zd
		ag4 = cj
		ag5 = c9
		goto vx
	}
	if agf == 0 {
		goto vz
	}
	agg = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < agg {
		goto vA
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = agg + 1
vA:
	aJ4 = *(*int32)(unsafe.Add(a, uint32(cj)))
	ze = aJ4
	qc = c9
vB:
	if 1073741823 < ze {
		f1 = qc
		goto cf
	}
	agj = ze + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = agj
	if agj != 0 {
		f1 = qc
		goto cf
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	f1 = qc
cf:
	agk = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < agk {
		goto j7
	}
	agl = agk + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = agl
	if agl != 0 {
		goto j7
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
j7:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f1
	aJ5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ5
	aJ6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ6
	aJ7 = m.G1
	aJ8 = *(*int32)(unsafe.Add(a, uint32(aJ7)+uint32(_consts[95])))
	ck = m.Env.PyObject_VectorcallMethod(m, aJ8, b+48, int32(-2147483644), int32(0))
	a = m.M
	Fn2762(m, c8)
	a = m.M
	zf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	agm = *(*int32)(unsafe.Add(a, uint32(zf)))
	if 1073741823 < agm {
		goto j8
	}
	agn = agm + -1
	*(*int32)(unsafe.Add(a, uint32(zf))) = agn
	if agn != 0 {
		goto j8
	}
	m.Env.X_Py_Dealloc(m, zf)
	a = m.M
j8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ago = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < ago {
		goto j9
	}
	agp = ago + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = agp
	if agp != 0 {
		goto j9
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
j9:
	if ck != 0 {
		goto vC
	}
	agH = r
	agI = kQ
	agJ = 0
vD:
	agK = 0
	ahb = agH
	ahc = agI
	ahd = agK
	ahe = agK
	ahf = agJ
	goto nf
vz:
	agh = *(*int32)(unsafe.Add(a, uint32(cj)))
	if !(agh <= 1073741823) {
		f1 = cj
		goto cf
	}
	agi = agh + 1
	*(*int32)(unsafe.Add(a, uint32(cj))) = agi
	ze = agi
	qc = cj
	goto vB
vC:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ck
	Fn2762(m, r)
	a = m.M
	aJ9 = m.G1
	aKa = *(*int32)(unsafe.Add(a, uint32(aJ9)+uint32(_consts[56])))
	agq = Fn3008(m, ck, aKa)
	a = m.M
	if !(0 <= agq) {
		agr = 0
		zm = ck
		zn = 1318
		zo = agr
		zp = agr
		goto cd
	}
	if agq != 0 {
		goto vE
	}
	kT = d
aB:
	zk = *(*int32)(unsafe.Add(a, uint32(ac)))
	agD = *(*int32)(unsafe.Add(a, uint32(zk)))
	if 1073741823 < agD {
		agE = zk
		goto vF
	}
	*(*int32)(unsafe.Add(a, uint32(zk))) = agD + 1
	aKj = *(*int32)(unsafe.Add(a, uint32(ac)))
	agE = aKj
vF:
	zl = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = agE
	agF = *(*int32)(unsafe.Add(a, uint32(zl)))
	if 1073741823 < agF {
		goto ka
	}
	agG = agF + -1
	*(*int32)(unsafe.Add(a, uint32(zl))) = agG
	if agG != 0 {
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
	ags = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < ags {
		goto vG
	}
	*(*int32)(unsafe.Add(a, uint32(kR))) = ags + 1
vG:
	aKb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kS = 0
	zg = Fn2919(m, aKb, kS, kS, b+92, ac, kS, kS, kS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zg
	if zg == 0 {
		agt = 0
		zq = ck
		zr = 1318
		zs = agt
		zt = agt
		zu = kR
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zg
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kR
	aKc = m.G1
	aKd = *(*int32)(unsafe.Add(a, uint32(aKc)+uint32(_consts[47])))
	cl = m.Env.PyObject_VectorcallMethod(m, aKd, b+48, int32(-2147483646), int32(0))
	a = m.M
	Fn2762(m, kR)
	a = m.M
	zh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	agu = *(*int32)(unsafe.Add(a, uint32(zh)))
	if 1073741823 < agu {
		goto kb
	}
	agv = agu + -1
	*(*int32)(unsafe.Add(a, uint32(zh))) = agv
	if agv != 0 {
		goto kb
	}
	m.Env.X_Py_Dealloc(m, zh)
	a = m.M
kb:
	zi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zi
	if cl == 0 {
		agw = 0
		zq = ck
		zr = 1318
		zs = agw
		zt = agw
		zu = zi
		goto ce
	}
	aKe = m.G9
	if cl == aKe {
		goto kc
	}
	aKf = m.G10
	if cl == aKf {
		goto kc
	}
	aKg = m.G5
	if cl != aKg {
		goto vH
	}
kc:
	aKh = m.G9
	agy = base.B2i32(cl == aKh)
vI:
	agz = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < agz {
		goto kd
	}
	agA = agz + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = agA
	if agA != 0 {
		goto kd
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
kd:
	if agy != 0 {
		goto vJ
	}
	kT = d
	goto aB
vH:
	agx = m.Env.PyObject_IsTrue(m, cl)
	a = m.M
	if 0 <= agx {
		agy = agx
		goto vI
	}
	zj = 0
	agL = ck
	agM = 1318
	agN = zj
	agO = zj
	agP = zj
	agQ = cl
	goto j5
vJ:
	aKi = *(*int32)(unsafe.Add(a, uint32(ac)))
	qd = Fn2993(m, aKi, ck)
	a = m.M
	if qd == 0 {
		agH = ck
		agI = 1319
		agJ = zi
		goto vD
	}
	agB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < agB {
		kT = qd
		goto aB
	}
	agC = agB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = agC
	if agC != 0 {
		kT = qd
		goto aB
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	kT = qd
	goto aB
mo:
	zx = 1242
	aKp = m.G1
	aKq = *(*int32)(unsafe.Add(a, uint32(aKp)+uint32(_consts[108])))
	kV = m.T0[ahS].(func(*base.Module, int32, int32) int32)(m, ahP, aKq)
	a = m.M
	if kV == 0 {
		al2 = zx
		al3 = cI
		al4 = eg
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kV
	aKr = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aKr
	aKs = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aKs
	aKt = m.G1
	aKu = *(*int32)(unsafe.Add(a, uint32(aKt)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eg
	aKv = m.Env.PyObject_VectorcallMethod(m, aKu, b+48, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aKv
	ahT = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < ahT {
		goto ke
	}
	ahU = ahT + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = ahU
	if ahU != 0 {
		goto ke
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
ke:
	ahV = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < ahV {
		goto kf
	}
	ahW = ahV + -1
	*(*int32)(unsafe.Add(a, uint32(kV))) = ahW
	if ahW != 0 {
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
	aKw = m.G9
	if f3 == aKw {
		goto kg
	}
	aKx = m.G10
	if f3 == aKx {
		goto kg
	}
	aKy = m.G5
	if f3 != aKy {
		goto vK
	}
kg:
	aKz = m.G9
	ahZ = base.B2i32(f3 != aKz)
	qf = f3
vL:
	ah0 = *(*int32)(unsafe.Add(a, uint32(qf)))
	if 1073741823 < ah0 {
		goto kh
	}
	ah1 = ah0 + -1
	*(*int32)(unsafe.Add(a, uint32(qf))) = ah1
	if ah1 != 0 {
		goto kh
	}
	m.Env.X_Py_Dealloc(m, qf)
	a = m.M
kh:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if ahZ != 0 {
		goto cN
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah2 = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	aKB = m.G12
	aKC = m.G1
	ah3 = *(*int32)(unsafe.Add(a, uint32(aKC)+uint32(_consts[39])))
	if ah2 != aKB {
		goto vM
	}
	zy = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	if zy&1 == 0 {
		goto vN
	}
	aKD = m.Env.PyLong_FromLong(m, int32(-2))
	a = m.M
	co = aKD
	goto F
vK:
	ahX = 0
	ahY = m.Env.PyObject_IsTrue(m, f3)
	a = m.M
	if ahY < ahX {
		ar = e
		as = zx
		at = ahX
		au = g
		goto c
	}
	aKA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ahZ = base.B2i32(ahY == 0)
	qf = aKA
	goto vL
vM:
	aKJ = m.G34
	if ah2 != aKJ {
		goto vO
	}
	aPg = *(*float64)(unsafe.Add(a, uint32(eh)+8))
	aKK = m.Env.PyFloat_FromDouble(m, base.F64_add(aPg, float64(-2)))
	a = m.M
	co = aKK
	goto F
vN:
	ah4 = zy & 2
	ah5 = int32(uint32(zy) >> 3)
	if ah5 == 1 {
		goto mY
	}
	if ah5 != 2 {
		goto vP
	}
	aO3 = int64(*(*uint32)(unsafe.Add(a, uint32(eh)+16)))
	aO4 = int64(*(*uint32)(unsafe.Add(a, uint32(eh)+12)))
	aqs = aO3<<30 | aO4
	if ah4 != 0 {
		goto vQ
	}
	aqt = aqs
vR:
	aKE = m.Env.PyLong_FromLongLong(m, aqt+-2)
	a = m.M
	co = aKE
	goto F
vP:
	aKF = m.G12
	aKG = *(*int32)(unsafe.Add(a, uint32(aKF)+48))
	aKH = *(*int32)(unsafe.Add(a, uint32(aKG)+4))
	aKI = m.T0[aKH].(func(*base.Module, int32, int32) int32)(m, eh, ah3)
	a = m.M
	co = aKI
	goto F
vQ:
	aqt = 0 - aqs
	goto vR
vO:
	aKL = m.Env.PyNumber_Subtract(m, eh, ah3)
	a = m.M
	co = aKL
	goto F
m1:
	aKU = m.G34
	if ah6 != aKU {
		goto vS
	}
	aPh = *(*float64)(unsafe.Add(a, uint32(ei)+8))
	aKV = m.Env.PyFloat_FromDouble(m, base.F64_add(aPh, float64(-2)))
	a = m.M
	aF = aKV
	goto H
m2:
	ah8 = zz & 2
	ah9 = int32(uint32(zz) >> 3)
	if ah9 == 1 {
		goto mV
	}
	if ah9 != 2 {
		goto vT
	}
	aO5 = int64(*(*uint32)(unsafe.Add(a, uint32(ei)+16)))
	aO6 = int64(*(*uint32)(unsafe.Add(a, uint32(ei)+12)))
	aqu = aO5<<30 | aO6
	if ah8 != 0 {
		goto vU
	}
	aqv = aqu
vV:
	aKP = m.Env.PyLong_FromLongLong(m, aqv+-2)
	a = m.M
	aF = aKP
	goto H
vT:
	aKQ = m.G12
	aKR = *(*int32)(unsafe.Add(a, uint32(aKQ)+48))
	aKS = *(*int32)(unsafe.Add(a, uint32(aKR)+4))
	aKT = m.T0[aKS].(func(*base.Module, int32, int32) int32)(m, ei, ah7)
	a = m.M
	aF = aKT
	goto H
vU:
	aqv = 0 - aqu
	goto vV
vS:
	aKW = m.Env.PyNumber_Subtract(m, ei, ah7)
	a = m.M
	aF = aKW
	goto H
mZ:
	aib = 0 - aia
	goto m0
mW:
	aid = 0 - aic
	goto mX
ki:
	if kW == 0 {
		ej = aig
		cm = aF
		goto z
	}
	if kW == 1 {
		goto vW
	}
	aio = kW << 2
	aip = 8
	zC = kW
	zD = d + aio + aip
	zE = aF + aio + aip
vX:
	aK6 = *(*int32)(unsafe.Add(a, uint32(zD)))
	aK7 = *(*int32)(unsafe.Add(a, uint32(zE)))
	aiq = aK6 - aK7
	if uint32(zC) < 2 {
		goto vY
	}
	air = -4
	if aiq == 0 {
		zC = zC + -1
		zD = zD + air
		zE = zE + air
		goto vX
	}
vY:
	ej = base.B2i32(aiq != 0)
	cm = aF
	goto z
kj:
	ain = 0
	if zB < ain {
		ar = e
		as = aie
		at = ain
		au = g
		goto c
	}
	aK5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ej = base.B2i32(zB == 0)
	cm = aK5
	goto z
db:
	aK3 = m.Env.PyObject_RichCompare(m, d, aF, int32(2))
	a = m.M
	aK4 = Fn2917(m, aK3)
	a = m.M
	zB = aK4
	goto kj
mR:
	aig = 0
	if d == aF {
		ej = aig
		cm = aF
		goto z
	}
	aih = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK0 = m.G34
	if aih == aK0 {
		aK1 = Fn2977(m, d, aF)
		a = m.M
		zB = aK1
		goto kj
	}
	aK2 = m.G12
	if aih != aK2 {
		goto db
	}
	qg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	zA = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if qg == zA {
		kW = int32(uint32(qg) >> 3)
		goto ki
	}
	aii = 3
	aij = qg & aii
	if aij != zA&aii {
		ej = 1
		cm = aF
		goto z
	}
	aik = 3
	ail = int32(uint32(qg) >> (uint(aik) % 32))
	aim = 0
	if base.B2i32(ail-int32(uint32(zA)>>(uint(aik)%32)) != aim)&base.B2i32(aij != 1) == aim {
		kW = ail
		goto ki
	}
	ej = 1
	cm = aF
	goto z
vW:
	aK8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK9 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	ej = base.B2i32(aK8-aK9 != 0)
	cm = aF
	goto z
mS:
	aLf = m.G1
	aix = 0
	aLg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aLh = *(*int32)(unsafe.Add(a, uint32(aLf)+uint32(_consts[27])))
	iB = Fn3007(m, aLg, aLh, 1, aix)
	a = m.M
	if iB != 0 {
		goto vZ
	}
	ar = e
	as = 1266
	at = aix
	au = g
	goto c
mT:
	aiw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aiw == 0 {
		goto kk
	}
	aLc = m.G18
	aLd = *(*int32)(unsafe.Add(a, uint32(aLc)))
	aLe = m.Env.PyErr_GivenExceptionMatches(m, aiw, aLd)
	a = m.M
	if aLe != 0 {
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
	zH = Fn2797(m, zF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zH
	if zH != 0 {
		aky = zH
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
	aiy = 0
	aiz = Fn3023(m, d, iB)
	a = m.M
	if !(aiy <= aiz) {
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
		cA = aiy
		cB = g
		goto n
	}
	aiA = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < aiA {
		goto kl
	}
	aiB = aiA + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = aiB
	if aiB != 0 {
		goto kl
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
kl:
	if aiz == 0 {
		goto mI
	}
	aiC = 1267
	aLi = m.G1
	aLj = *(*int32)(unsafe.Add(a, uint32(aLi)+uint32(_consts[32])))
	iC = Fn2776(m, aLj)
	a = m.M
	if iC == 0 {
		aiD = 0
		cC = e
		cD = aiC
		cE = aiD
		cF = aiD
		cG = g
		goto m
	}
	aiE = 0
	aiF = Fn3002(m, e, iC)
	a = m.M
	if !(aiE <= aiF) {
		kZ = 0
		cp = e
		cq = aiC
		cr = i
		cs = kZ
		ct = kZ
		cu = kZ
		cv = kZ
		cw = kZ
		cx = iC
		cy = n
		cz = o
		cA = aiE
		cB = g
		goto n
	}
	aiG = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < aiG {
		goto km
	}
	aiH = aiG + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = aiH
	if aiH != 0 {
		goto km
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
km:
	if aiF == 0 {
		goto mO
	}
	aLk = m.G1
	aiI = 0
	aLl = *(*int32)(unsafe.Add(a, uint32(j)))
	aLm = Fn3001(m, aLl)
	a = m.M
	aLn = *(*int32)(unsafe.Add(a, uint32(aLk)+uint32(_consts[38])))
	ek = Fn2941(m, aLm, aLn)
	a = m.M
	if ek == 0 {
		ar = e
		as = 1268
		at = aiI
		au = g
		goto c
	}
	aiJ = m.G1
	aLo = *(*int32)(unsafe.Add(a, uint32(aiJ)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aLo
	aLp = *(*int32)(unsafe.Add(a, uint32(aiJ)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aLp
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ek
	aLq = *(*int32)(unsafe.Add(a, uint32(ek)+8))
	aiK = *(*int32)(unsafe.Add(a, uint32(ek)+16))
	aiL = Fn2942(m, b+48, 3, aLq+37, aiK<<25>>31+int32(uint32(aiK)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aiL
	if aiL == 0 {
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
		cA = aiI
		cB = g
		goto n
	}
	aiM = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < aiM {
		goto kn
	}
	aiN = aiM + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = aiN
	if aiN != 0 {
		goto kn
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
kn:
	da = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aiO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aiO
	aLr = m.G1
	aiP = *(*int32)(unsafe.Add(a, uint32(aLr)+uint32(_consts[63])))
	zI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aLs = *(*int32)(unsafe.Add(a, uint32(zI)+4))
	aiQ = *(*int32)(unsafe.Add(a, uint32(aLs)+72))
	if aiQ == aiO {
		goto v1
	}
	aLt = m.T0[aiQ].(func(*base.Module, int32, int32) int32)(m, zI, aiP)
	a = m.M
	bQ = aLt
v2:
	aiR = 1269
	if bQ == 0 {
		AE = aiR
		AF = da
		goto bg
	}
	aiS = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aiS {
		goto v3
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aiS + 1
v3:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = da
	aLv = m.G1
	aLw = *(*int32)(unsafe.Add(a, uint32(aLv)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bQ
	aiT = m.Env.PyObject_VectorcallMethod(m, aLw, b+36, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aiT
	aiU = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aiU {
		k1 = aiT
		goto v4
	}
	zJ = aiU + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = zJ
	if zJ != 0 {
		aiW = zJ
		goto v5
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	aiV = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aiV {
		goto ko
	}
	aiW = aiV
v5:
	aiX = aiW + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aiX
	if aiX != 0 {
		goto ko
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ko:
	aLx = *(*int32)(unsafe.Add(a, uint32(b)+84))
	k1 = aLx
v4:
	if k1 == 0 {
		ar = e
		as = aiR
		at = da
		au = g
		goto c
	}
	aiY = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < aiY {
		goto kp
	}
	aiZ = aiY + -1
	*(*int32)(unsafe.Add(a, uint32(k1))) = aiZ
	if aiZ != 0 {
		goto kp
	}
	m.Env.X_Py_Dealloc(m, k1)
	a = m.M
kp:
	ai0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai0
	k2 = 1270
	aLy = m.G1
	aLz = *(*int32)(unsafe.Add(a, uint32(aLy)+uint32(_consts[35])))
	el = Fn2776(m, aLz)
	a = m.M
	if el == ai0 {
		ar = e
		as = k2
		at = da
		au = g
		goto c
	}
	aLA = *(*int32)(unsafe.Add(a, uint32(el)+4))
	aLB = m.G23
	if aLA == aLB {
		goto v6
	}
	qh = 0
	ai5 = -2147483647
	iD = el
	ai6 = dm
v7:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = qh
	aLC = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aLC
	aLD = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(aLD)+uint32(_consts[36])))
	if f4 != 0 {
		goto v8
	}
	aje = qh
	ajf = iD
v9:
	qi = 0
	lJ = e
	lK = k2
	lL = i
	lM = qi
	lN = qi
	lO = qi
	lP = qi
	lQ = aje
	lR = ajf
	lS = n
	lT = o
	lU = da
	lV = g
	goto V
v1:
	aLu = m.Env.PyObject_GetAttr(m, zI, aiP)
	a = m.M
	bQ = aLu
	goto v2
v6:
	zK = *(*int32)(unsafe.Add(a, uint32(el)+8))
	zL = *(*int32)(unsafe.Add(a, uint32(el)+12))
	ai1 = *(*int32)(unsafe.Add(a, uint32(zL)))
	if 1073741823 < ai1 {
		goto wa
	}
	*(*int32)(unsafe.Add(a, uint32(zL))) = ai1 + 1
wa:
	ai2 = *(*int32)(unsafe.Add(a, uint32(zK)))
	if 1073741823 < ai2 {
		goto wb
	}
	*(*int32)(unsafe.Add(a, uint32(zK))) = ai2 + 1
wb:
	ai3 = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < ai3 {
		goto kq
	}
	ai4 = ai3 + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = ai4
	if ai4 != 0 {
		goto kq
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
kq:
	qh = zL
	ai5 = 2
	iD = zK
	ai6 = b + 36
	goto v7
wc:
	k3 = 0
	Fn2831(m, ajc, k3, k3)
	a = m.M
	zM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ajg = *(*int32)(unsafe.Add(a, uint32(zM)))
	if 1073741823 < ajg {
		f5 = k2
		em = k3
		f6 = da
		goto y
	}
	ajh = ajg + -1
	*(*int32)(unsafe.Add(a, uint32(zM))) = ajh
	if ajh != 0 {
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
	ai7 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < ai7 {
		goto wd
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = ai7 + 1
wd:
	aLE = m.Env.PyObject_Vectorcall(m, iD, ai6, ai5, f4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aLE
	Fn2762(m, qh)
	a = m.M
	ai8 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < ai8 {
		goto kr
	}
	ai9 = ai8 + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = ai9
	if ai9 != 0 {
		goto kr
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
kr:
	aja = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < aja {
		goto ks
	}
	ajb = aja + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = ajb
	if ajb != 0 {
		goto ks
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
ks:
	ajc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ajc != 0 {
		goto wc
	}
	ajd = 0
	aje = ajd
	ajf = ajd
	goto v9
mN:
	ajC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ajC {
		goto kt
	}
	ajD = ajC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ajD
	if ajD != 0 {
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
	ajH = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < ajH {
		goto ku
	}
	ajI = ajH + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = ajI
	if ajI != 0 {
		goto ku
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
ku:
	if ajG == 0 {
		goto we
	}
	iF = 0
	eo = 1286
	aLW = m.G1
	aLX = *(*int32)(unsafe.Add(a, uint32(aLW)+uint32(_consts[39])))
	iG = Fn2918(m, d, aLX, 2, iF)
	a = m.M
	if iG == iF {
		ar = e
		as = eo
		at = iF
		au = g
		goto c
	}
	aLY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ajJ = Fn2783(m, aLY, iG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ajJ
	if ajJ != 0 {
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
	aL4 = m.G1
	aL5 = *(*int32)(unsafe.Add(a, uint32(aL4)+uint32(_consts[27])))
	ajN = 1
	qo = Fn2918(m, d, aL5, ajN, ajN)
	a = m.M
	if qo != 0 {
		goto wg
	}
	ajO = 0
	cC = e
	cD = 1291
	cE = ajO
	cF = ajO
	cG = g
	goto m
wf:
	ajK = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < ajK {
		goto kv
	}
	ajL = ajK + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = ajL
	if ajL != 0 {
		goto kv
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
kv:
	aLZ = m.G1
	aL0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	qn = m.Env.PyObject_Repr(m, aL0)
	a = m.M
	if qn == 0 {
		ar = e
		as = eo
		at = iF
		au = g
		goto c
	}
	aL1 = *(*int32)(unsafe.Add(a, uint32(aLZ)+uint32(_consts[67])))
	aL2 = *(*int32)(unsafe.Add(a, uint32(qn)+4))
	aL3 = m.G14
	if aL2 == aL3 {
		bR = qn
		goto c3
	}
	ajM = Fn2941(m, qn, aL1)
	a = m.M
	if ajM == 0 {
		ar = e
		as = eo
		at = iF
		au = g
		goto c
	}
	bR = ajM
	goto c3
wg:
	ajP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ajP {
		af = i
		ag = k
		ah = l
		ai = qo
		goto b
	}
	ajQ = ajP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ajQ
	if ajQ != 0 {
		af = i
		ag = k
		ah = l
		ai = qo
		goto b
	}
	iH = qo
	goto G
mG:
	aL7 = *(*int32)(unsafe.Add(a, uint32(aL6)+uint32(_consts[67])))
	aL8 = *(*int32)(unsafe.Add(a, uint32(qp)+4))
	aL9 = m.G14
	if aL8 == aL9 {
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = qp
		goto c1
	}
	ajU = Fn2941(m, qp, aL7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ajU
	if ajU != 0 {
		goto c1
	}
	ajV = 0
	goto mH
mF:
	aj0 = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < aj0 {
		goto kw
	}
	aj1 = aj0 + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = aj1
	if aj1 != 0 {
		goto kw
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
kw:
	Ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Ag
	Ah = m.G1
	aMf = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aMf
	aMg = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aMg
	aMh = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aMh
	aj2 = *(*int32)(unsafe.Add(a, uint32(Ag)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bR
	aj3 = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ep
	aMi = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	aMj = *(*int32)(unsafe.Add(a, uint32(Ag)+8))
	aMk = *(*int32)(unsafe.Add(a, uint32(ep)+8))
	Ai = 25
	Aj = 31
	Ak = 2
	Al = 7
	aj4 = *(*int32)(unsafe.Add(a, uint32(ep)+16))
	db = Fn2942(m, b+48, 6, aMi+aMj+aMk+44, aj2<<(uint(Ai)%32)>>(uint(Aj)%32)+int32(uint32(aj2)>>(uint(Ak)%32))&Al|(aj3<<(uint(Ai)%32)>>(uint(Aj)%32)+int32(uint32(aj3)>>(uint(Ak)%32))&Al)|(aj4<<(uint(Ai)%32)>>(uint(Aj)%32)+int32(uint32(aj4)>>(uint(Ak)%32))&Al))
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
	aj5 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aj5 {
		goto kx
	}
	aj6 = aj5 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = aj6
	if aj6 != 0 {
		goto kx
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
kx:
	Am = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj7 = *(*int32)(unsafe.Add(a, uint32(Am)))
	if 1073741823 < aj7 {
		goto ky
	}
	aj8 = aj7 + -1
	*(*int32)(unsafe.Add(a, uint32(Am))) = aj8
	if aj8 != 0 {
		goto ky
	}
	m.Env.X_Py_Dealloc(m, Am)
	a = m.M
ky:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aj9 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < aj9 {
		goto kz
	}
	aka = aj9 + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = aka
	if aka != 0 {
		goto kz
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
kz:
	aMl = m.G1
	akb = *(*int32)(unsafe.Add(a, uint32(aMl)+uint32(_consts[63])))
	An = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aMm = *(*int32)(unsafe.Add(a, uint32(An)+4))
	akc = *(*int32)(unsafe.Add(a, uint32(aMm)+72))
	if akc == 0 {
		goto wh
	}
	aMn = m.T0[akc].(func(*base.Module, int32, int32) int32)(m, An, akb)
	a = m.M
	dc = aMn
wi:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dc
	akd = 1287
	if dc == 0 {
		AE = akd
		AF = db
		goto bg
	}
	ake = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < ake {
		goto wj
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = ake + 1
wj:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = db
	aMp = m.G1
	aMq = *(*int32)(unsafe.Add(a, uint32(aMp)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dc
	qt = m.Env.PyObject_VectorcallMethod(m, aMq, b+36, int32(-2147483646), int32(0))
	a = m.M
	akf = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < akf {
		goto kA
	}
	akg = akf + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = akg
	if akg != 0 {
		goto kA
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
kA:
	Ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	akh = *(*int32)(unsafe.Add(a, uint32(Ao)))
	if 1073741823 < akh {
		goto kB
	}
	aki = akh + -1
	*(*int32)(unsafe.Add(a, uint32(Ao))) = aki
	if aki != 0 {
		goto kB
	}
	m.Env.X_Py_Dealloc(m, Ao)
	a = m.M
kB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if qt != 0 {
		goto mC
	}
	k7 = akd
	k8 = db
	goto aa
wh:
	aMo = m.Env.PyObject_GetAttr(m, An, akb)
	a = m.M
	dc = aMo
	goto wi
mD:
	aMt = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	aMu = m.G23
	if aMt == aMu {
		goto wk
	}
	er = eq
	qv = -2147483647
	qw = dm
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = db
	aMv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aMv
	aMw = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aMw
	aMx = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(aMx)+uint32(_consts[36])))
	if f7 != 0 {
		goto wl
	}
	akv = er
wm:
	At = 0
	aly = e
	alz = qu
	alA = Ap
	alB = At
	alC = At
	alD = At
	alE = akv
	alF = db
	alG = g
	goto cS
wk:
	Aq = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Aq
	k9 = *(*int32)(unsafe.Add(a, uint32(eq)+8))
	akm = *(*int32)(unsafe.Add(a, uint32(Aq)))
	if 1073741823 < akm {
		goto wn
	}
	*(*int32)(unsafe.Add(a, uint32(Aq))) = akm + 1
wn:
	akn = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < akn {
		goto wo
	}
	*(*int32)(unsafe.Add(a, uint32(k9))) = akn + 1
wo:
	Ar = 2
	As = b + 36
	ako = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < ako {
		er = k9
		qv = Ar
		qw = As
		goto cg
	}
	akp = ako + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = akp
	if akp != 0 {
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
	Fn2831(m, la, qx, qx)
	a = m.M
	akw = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < akw {
		goto cZ
	}
	akx = akw + -1
	*(*int32)(unsafe.Add(a, uint32(la))) = akx
	if akx != 0 {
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
	akq = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < akq {
		goto wq
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = akq + 1
wq:
	la = m.Env.PyObject_Vectorcall(m, er, qw, qv, f7)
	a = m.M
	aMy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2762(m, aMy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	akr = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < akr {
		goto kC
	}
	aks = akr + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = aks
	if aks != 0 {
		goto kC
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
kC:
	akt = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < akt {
		goto kD
	}
	aku = akt + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = aku
	if aku != 0 {
		goto kD
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
kD:
	if la != 0 {
		goto wp
	}
	akv = 0
	goto wm
mB:
	Av = *(*int32)(unsafe.Add(a, uint32(b)+84))
	akA = *(*int32)(unsafe.Add(a, uint32(Av)))
	if 1073741823 < akA {
		goto kE
	}
	akB = akA + -1
	*(*int32)(unsafe.Add(a, uint32(Av))) = akB
	if akB != 0 {
		goto kE
	}
	m.Env.X_Py_Dealloc(m, Av)
	a = m.M
kE:
	akC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = akC
	if akz == akC {
		goto wr
	}
	aMz = m.G1
	aMA = *(*int32)(unsafe.Add(a, uint32(aMz)+uint32(_consts[80])))
	Aw = Fn2776(m, aMA)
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
	aMB = m.G1
	aMC = *(*int32)(unsafe.Add(a, uint32(aMB)+uint32(_consts[77])))
	akF = m.Env.PySequence_Contains(m, aMC, e)
	a = m.M
	if qz <= akF {
		goto mx
	}
	f8 = 1253
	f9 = qz
	goto x
ws:
	akD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < akD {
		goto kF
	}
	akE = akD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = akE
	if akE != 0 {
		goto kF
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
kF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	lW = Aw
	goto cQ
my:
	aML = m.G1
	aMM = *(*int32)(unsafe.Add(a, uint32(aML)+uint32(_consts[31])))
	AA = Fn2776(m, aMM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = AA
	akT = 1258
	if AA != 0 {
		goto wt
	}
	al2 = akT
	al3 = 0
	al4 = qz
	goto cO
mA:
	akN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < akN {
		goto kG
	}
	akO = akN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = akO
	if akO != 0 {
		goto kG
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
kG:
	akP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = akP
	aMI = m.G1
	aMJ = *(*int32)(unsafe.Add(a, uint32(j)))
	aMK = *(*int32)(unsafe.Add(a, uint32(aMI)+uint32(_consts[27])))
	akQ = 1
	Ay = Fn2918(m, aMJ, aMK, akQ, akQ)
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
		w = akP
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
	akR = *(*int32)(unsafe.Add(a, uint32(Az)))
	if 1073741823 < akR {
		goto kH
	}
	akS = akR + -1
	*(*int32)(unsafe.Add(a, uint32(Az))) = akS
	if akS != 0 {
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
	akU = Fn3002(m, e, AA)
	a = m.M
	if akU < 0 {
		AL = akT
		goto be
	}
	AB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	akV = *(*int32)(unsafe.Add(a, uint32(AB)))
	if 1073741823 < akV {
		goto kI
	}
	akW = akV + -1
	*(*int32)(unsafe.Add(a, uint32(AB))) = akW
	if akW != 0 {
		goto kI
	}
	m.Env.X_Py_Dealloc(m, AB)
	a = m.M
kI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if akU == 0 {
		lW = f
		goto cQ
	}
	aMN = m.G1
	aMO = *(*int32)(unsafe.Add(a, uint32(j)))
	aMP = Fn3001(m, aMO)
	a = m.M
	aMQ = *(*int32)(unsafe.Add(a, uint32(aMN)+uint32(_consts[38])))
	lm = Fn2941(m, aMP, aMQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lm
	akX = 1260
	if lm == 0 {
		AL = akX
		goto be
	}
	akY = m.G1
	aMR = *(*int32)(unsafe.Add(a, uint32(akY)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aMR
	aMS = *(*int32)(unsafe.Add(a, uint32(akY)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aMS
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lm
	aMT = *(*int32)(unsafe.Add(a, uint32(lm)+8))
	akZ = *(*int32)(unsafe.Add(a, uint32(lm)+16))
	cn = Fn2942(m, b+48, 3, aMT+37, akZ<<25>>31+int32(uint32(akZ)>>2)&7)
	a = m.M
	if cn == 0 {
		AL = akX
		goto be
	}
	AC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ak0 = *(*int32)(unsafe.Add(a, uint32(AC)))
	if 1073741823 < ak0 {
		goto kJ
	}
	ak1 = ak0 + -1
	*(*int32)(unsafe.Add(a, uint32(AC))) = ak1
	if ak1 != 0 {
		goto kJ
	}
	m.Env.X_Py_Dealloc(m, AC)
	a = m.M
kJ:
	ak2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak2
	aMU = m.G1
	ak3 = *(*int32)(unsafe.Add(a, uint32(aMU)+uint32(_consts[63])))
	AD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aMV = *(*int32)(unsafe.Add(a, uint32(AD)+4))
	ak4 = *(*int32)(unsafe.Add(a, uint32(aMV)+72))
	if ak4 == ak2 {
		goto wu
	}
	aMW = m.T0[ak4].(func(*base.Module, int32, int32) int32)(m, AD, ak3)
	a = m.M
	dd = aMW
wv:
	ak5 = 1261
	if dd != 0 {
		goto mt
	}
	AE = ak5
	AF = cn
	goto bg
wu:
	aMX = m.Env.PyObject_GetAttr(m, AD, ak3)
	a = m.M
	dd = aMX
	goto wv
mv:
	AG = *(*int32)(unsafe.Add(a, uint32(ln)+8))
	lp = *(*int32)(unsafe.Add(a, uint32(ln)+12))
	ald = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < ald {
		goto ww
	}
	*(*int32)(unsafe.Add(a, uint32(lp))) = ald + 1
ww:
	ale = *(*int32)(unsafe.Add(a, uint32(AG)))
	if 1073741823 < ale {
		goto wx
	}
	*(*int32)(unsafe.Add(a, uint32(AG))) = ale + 1
wx:
	AH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = AG
	AI = 2
	AJ = b + 36
	alf = *(*int32)(unsafe.Add(a, uint32(AH)))
	if 1073741823 < alf {
		qD = AI
		iJ = lp
		qE = AJ
		goto bf
	}
	alg = alf + -1
	*(*int32)(unsafe.Add(a, uint32(AH))) = alg
	if alg != 0 {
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
	alh = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < alh {
		goto wy
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = alh + 1
wy:
	aM8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	lq = m.Env.PyObject_Vectorcall(m, aM8, qE, qD, ga)
	a = m.M
	Fn2762(m, iJ)
	a = m.M
	ali = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < ali {
		goto kK
	}
	alj = ali + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = alj
	if alj != 0 {
		goto kK
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
kK:
	AK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	alk = *(*int32)(unsafe.Add(a, uint32(AK)))
	if 1073741823 < alk {
		goto kL
	}
	all = alk + -1
	*(*int32)(unsafe.Add(a, uint32(AK))) = all
	if all != 0 {
		goto kL
	}
	m.Env.X_Py_Dealloc(m, AK)
	a = m.M
kL:
	alm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = alm
	if lq == 0 {
		qG = lo
		qH = 0
		qI = alm
		qJ = cn
		goto aq
	}
	qF = 0
	Fn2831(m, lq, qF, qF)
	a = m.M
	aln = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < aln {
		goto cR
	}
	alo = aln + -1
	*(*int32)(unsafe.Add(a, uint32(lq))) = alo
	if alo != 0 {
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
	alO = 1264
	alP = qK
	alQ = qK
	alR = qy
	alS = qK
	alT = qK
	alU = lW
	goto cP
wz:
	alM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if alK != 0 {
		goto wA
	}
	alN = alM
wB:
	aNj = m.Env.PyLong_FromLong(m, alN+1)
	a = m.M
	iL = aNj
	goto al
mr:
	aNg = m.G34
	if alI != aNg {
		goto wC
	}
	aPi = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aNh = m.Env.PyFloat_FromDouble(m, base.F64_add(aPi, float64(1)))
	a = m.M
	iL = aNh
	goto al
ms:
	alK = AM & 2
	alL = int32(uint32(AM) >> 3)
	if alL == 1 {
		goto wz
	}
	if alL != 2 {
		goto wD
	}
	aO7 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	aO8 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	aqw = aO7<<30 | aO8
	if alK != 0 {
		goto wE
	}
	aqx = aqw
wF:
	aNb = m.Env.PyLong_FromLongLong(m, aqx+1)
	a = m.M
	iL = aNb
	goto al
wD:
	aNc = m.G12
	aNd = *(*int32)(unsafe.Add(a, uint32(aNc)+48))
	aNe = *(*int32)(unsafe.Add(a, uint32(aNd)))
	aNf = m.T0[aNe].(func(*base.Module, int32, int32) int32)(m, d, iK)
	a = m.M
	iL = aNf
	goto al
wE:
	aqx = 0 - aqw
	goto wF
wC:
	aNi = m.Env.PyNumber_InPlaceAdd(m, d, iK)
	a = m.M
	iL = aNi
	goto al
wA:
	alN = 0 - alM
	goto wB
mq:
	alX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < alX {
		goto kM
	}
	alY = alX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = alY
	if alY != 0 {
		goto kM
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
kM:
	alZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = alZ
	aNk = *(*int32)(unsafe.Add(a, uint32(j)))
	AN = Fn2992(m, aNk, co, 1)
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
		w = alZ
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
	al0 = *(*int32)(unsafe.Add(a, uint32(AO)))
	if 1073741823 < al0 {
		goto kN
	}
	al1 = al0 + -1
	*(*int32)(unsafe.Add(a, uint32(AO))) = al1
	if al1 != 0 {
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
	amk = m.G1
	aNq = *(*int32)(unsafe.Add(a, uint32(amk)+uint32(_consts[15])))
	AT = *(*int32)(unsafe.Add(a, uint32(amk)+uint32(_consts[114])))
	aNr = *(*int32)(unsafe.Add(a, uint32(AT)+12))
	lZ = m.Env.X_PyDict_GetItem_KnownHash(m, aNq, AT, aNr)
	a = m.M
	if lZ == 0 {
		goto wG
	}
	aml = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if 1073741823 < aml {
		de = lZ
		goto kO
	}
	*(*int32)(unsafe.Add(a, uint32(lZ))) = aml + 1
	de = lZ
kO:
	aNv = m.G1
	amo = *(*int32)(unsafe.Add(a, uint32(aNv)+uint32(_consts[45])))
	aNw = *(*int32)(unsafe.Add(a, uint32(de)+4))
	amp = *(*int32)(unsafe.Add(a, uint32(aNw)+72))
	if amp == 0 {
		goto wH
	}
	aNx = m.T0[amp].(func(*base.Module, int32, int32) int32)(m, de, amo)
	a = m.M
	df = aNx
wI:
	amq = 1224
	if df != 0 {
		goto wJ
	}
	AU = 0
	Bp = amq
	Bq = iM
	Br = AU
	Bs = AU
	Bt = AU
	Bu = de
	goto a8
l7:
	amd = m.Env.PyErr_Occurred(m)
	a = m.M
	if amd == 0 {
		goto kP
	}
	aNn = m.G18
	aNo = *(*int32)(unsafe.Add(a, uint32(aNn)))
	aNp = m.Env.PyErr_GivenExceptionMatches(m, amd, aNo)
	a = m.M
	if aNp != 0 {
		goto wK
	}
	ame = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ame
	dh = qM
	di = ame
	goto o
kP:
	AR = Fn2797(m, AQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = AR
	if AR == 0 {
		mB = qM
		mC = iM
		goto Q
	}
	amf = AR
	goto l9
wK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto kP
wG:
	amm = m.Env.PyErr_Occurred(m)
	a = m.M
	if amm == 0 {
		goto wL
	}
	aNs = m.G18
	aNt = *(*int32)(unsafe.Add(a, uint32(aNs)))
	aNu = m.Env.PyErr_GivenExceptionMatches(m, amm, aNt)
	a = m.M
	if aNu == 0 {
		goto cq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
wL:
	amn = Fn2797(m, AT)
	a = m.M
	if amn == 0 {
		goto cq
	}
	de = amn
	goto kO
wH:
	aNy = m.Env.PyObject_GetAttr(m, de, amo)
	a = m.M
	df = aNy
	goto wI
wJ:
	amr = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < amr {
		goto kQ
	}
	ams = amr + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = ams
	if ams != 0 {
		goto kQ
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
kQ:
	aNz = *(*int32)(unsafe.Add(a, uint32(df)+4))
	aNA = m.G23
	if aNz == aNA {
		goto wM
	}
	iN = 0
	l3 = df
	amx = m4
	amy = -2147483645
wN:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iN
	aNB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aNB
	aO9 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO9
	amz = 0
	aNC = Fn2784(m, l3, amx, amy, amz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aNC
	if iN == amz {
		goto ch
	}
	amA = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < amA {
		goto ch
	}
	amB = amA + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = amB
	if amB != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
ch:
	amC = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < amC {
		goto kR
	}
	amD = amC + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = amD
	if amD != 0 {
		goto kR
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
kR:
	amE = 0
	bS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bS != 0 {
		goto wO
	}
	amF = 0
	ao5 = amq
	ao6 = amF
	ao7 = amF
	ao8 = amE
	goto cp
wM:
	AV = *(*int32)(unsafe.Add(a, uint32(df)+8))
	AW = *(*int32)(unsafe.Add(a, uint32(df)+12))
	amt = *(*int32)(unsafe.Add(a, uint32(AW)))
	if 1073741823 < amt {
		goto wP
	}
	*(*int32)(unsafe.Add(a, uint32(AW))) = amt + 1
wP:
	amu = *(*int32)(unsafe.Add(a, uint32(AV)))
	if 1073741823 < amu {
		goto wQ
	}
	*(*int32)(unsafe.Add(a, uint32(AV))) = amu + 1
wQ:
	amv = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < amv {
		goto kS
	}
	amw = amv + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = amw
	if amw != 0 {
		goto kS
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
kS:
	iN = AW
	l3 = AV
	amx = b + 48
	amy = 4
	goto wN
wO:
	if g == 0 {
		goto ci
	}
	amG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < amG {
		goto ci
	}
	amH = amG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = amH
	if amH != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	amI = m.G5
	if bS == amI {
		iO = e
		l5 = amI
		goto cH
	}
	amJ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < amJ {
		goto wR
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = amJ + 1
wR:
	amK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = amK
	aND = m.G1
	aNE = *(*int32)(unsafe.Add(a, uint32(aND)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bS
	amL = m.Env.PyObject_VectorcallMethod(m, aNE, b+48, int32(-2147483647), amK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = amL
	amM = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < amM {
		AX = amL
		goto wS
	}
	amN = amM + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = amN
	if amN != 0 {
		goto wT
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
wT:
	aNF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	AX = aNF
wS:
	if AX == 0 {
		Bm = 1226
		Bn = amE
		goto a9
	}
	AY = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = AX
	amO = *(*int32)(unsafe.Add(a, uint32(AY)))
	if 1073741823 < amO {
		goto kT
	}
	amP = amO + -1
	*(*int32)(unsafe.Add(a, uint32(AY))) = amP
	if amP != 0 {
		goto kT
	}
	m.Env.X_Py_Dealloc(m, AY)
	a = m.M
kT:
	qN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qN
	aNG = *(*int32)(unsafe.Add(a, uint32(j)))
	aNH = *(*int32)(unsafe.Add(a, uint32(ac)))
	amQ = Fn2976(m, aNG, aNH)
	a = m.M
	if !(qN <= amQ) {
		Bm = 1227
		Bn = qN
		goto a9
	}
	if amQ != 0 {
		a2 = e
		a3 = bS
		goto E
	}
	AZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	qO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	amR = *(*int32)(unsafe.Add(a, uint32(qO)+4))
	amS = *(*int32)(unsafe.Add(a, uint32(amR)+52))
	amT = *(*int32)(unsafe.Add(a, uint32(amR)+56))
	if amT == 0 {
		goto kU
	}
	amU = *(*int32)(unsafe.Add(a, uint32(amT)+4))
	if amU == 0 {
		goto kU
	}
	aNI = m.T0[amU].(func(*base.Module, int32, int32) int32)(m, qO, AZ)
	a = m.M
	l4 = aNI
kV:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l4
	if l4 != 0 {
		goto wU
	}
	Bm = 1229
	Bn = qN
	goto a9
kU:
	if amS == 0 {
		goto wV
	}
	aNJ = *(*int32)(unsafe.Add(a, uint32(amS)+12))
	if aNJ != 0 {
		aNK = Fn2802(m, qO, AZ)
		a = m.M
		l4 = aNK
		goto kV
	}
wV:
	aNL = Fn2803(m, qO, AZ)
	a = m.M
	l4 = aNL
	goto kV
wU:
	amV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < amV {
		goto kW
	}
	amW = amV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = amW
	if amW != 0 {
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
	am2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if am2 == 0 {
		goto kX
	}
	aNR = m.G18
	aNS = *(*int32)(unsafe.Add(a, uint32(aNR)))
	aNT = m.Env.PyErr_GivenExceptionMatches(m, am2, aNS)
	a = m.M
	if aNT != 0 {
		goto wW
	}
	am3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am3
	Bc = am3
	goto bb
kX:
	A2 = Fn2797(m, A1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A2
	if A2 != 0 {
		anJ = A2
		goto cy
	}
	Bc = iM
	goto bb
wW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto kX
lF:
	am6 = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < am6 {
		goto kY
	}
	am7 = am6 + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = am7
	if am7 != 0 {
		goto kY
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
kY:
	am8 = *(*int32)(unsafe.Add(a, uint32(qQ)))
	if 1073741823 < am8 {
		goto kZ
	}
	am9 = am8 + -1
	*(*int32)(unsafe.Add(a, uint32(qQ))) = am9
	if am9 != 0 {
		goto kZ
	}
	m.Env.X_Py_Dealloc(m, qQ)
	a = m.M
kZ:
	gc = *(*int32)(unsafe.Add(a, uint32(ac)))
	ana = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < ana {
		goto wX
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = ana + 1
wX:
	aNX = m.G1
	aNY = *(*int32)(unsafe.Add(a, uint32(aNX)+uint32(_consts[62])))
	aNZ = m.G9
	qR = Fn3031(m, B, aNY, gc, aNZ)
	a = m.M
	if qR == 0 {
		A3 = 0
		aoN = a2
		aoO = 1778
		aoP = A3
		aoQ = A3
		aoR = gc
		aoS = A3
		aoT = a3
		goto lG
	}
	anb = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < anb {
		goto k0
	}
	anc = anb + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = anc
	if anc != 0 {
		goto k0
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
k0:
	and = *(*int32)(unsafe.Add(a, uint32(qR)))
	if 1073741823 < and {
		goto k1
	}
	ane = and + -1
	*(*int32)(unsafe.Add(a, uint32(qR))) = ane
	if ane != 0 {
		goto k1
	}
	m.Env.X_Py_Dealloc(m, qR)
	a = m.M
k1:
	aN0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	iP = Fn2993(m, aN0, d)
	a = m.M
	if iP == 0 {
		ev = a2
		ew = 1779
		ex = a3
		goto r
	}
	aN1 = m.G1
	aN2 = *(*int32)(unsafe.Add(a, uint32(aN1)+uint32(_consts[74])))
	aN3 = m.G9
	qS = Fn3031(m, B, aN2, iP, aN3)
	a = m.M
	if qS == 0 {
		cC = a2
		cD = 1779
		cE = 0
		cF = iP
		cG = a3
		goto m
	}
	anf = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < anf {
		goto k2
	}
	ang = anf + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = ang
	if ang != 0 {
		goto k2
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
k2:
	anh = *(*int32)(unsafe.Add(a, uint32(qS)))
	if 1073741823 < anh {
		goto k3
	}
	ani = anh + -1
	*(*int32)(unsafe.Add(a, uint32(qS))) = ani
	if ani != 0 {
		goto k3
	}
	m.Env.X_Py_Dealloc(m, qS)
	a = m.M
k3:
	aN4 = m.G1
	anj = *(*int32)(unsafe.Add(a, uint32(aN4)+uint32(_consts[3])))
	A4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aN5 = *(*int32)(unsafe.Add(a, uint32(A4)+4))
	ank = *(*int32)(unsafe.Add(a, uint32(aN5)+76))
	if ank == 0 {
		goto wY
	}
	aN6 = m.T0[ank].(func(*base.Module, int32, int32, int32) int32)(m, A4, anj, f)
	a = m.M
	anl = aN6
wZ:
	anm = 0
	if anm <= anl {
		goto w0
	}
	ar = a2
	as = 1782
	at = anm
	au = a3
	goto c
wY:
	aN7 = m.Env.PyObject_SetAttr(m, A4, anj, f)
	a = m.M
	anl = aN7
	goto wZ
w0:
	aN8 = m.G1
	ann = *(*int32)(unsafe.Add(a, uint32(aN8)+uint32(_consts[4])))
	A5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aN9 = *(*int32)(unsafe.Add(a, uint32(A5)+4))
	ano = *(*int32)(unsafe.Add(a, uint32(aN9)+76))
	if ano == 0 {
		goto w1
	}
	aOa = m.T0[ano].(func(*base.Module, int32, int32, int32) int32)(m, A5, ann, d)
	a = m.M
	anp = aOa
w2:
	anq = 0
	if anq <= anp {
		goto w3
	}
	ar = a2
	as = 1783
	at = anq
	au = a3
	goto c
w1:
	aOb = m.Env.PyObject_SetAttr(m, A5, ann, d)
	a = m.M
	anp = aOb
	goto w2
w3:
	aOc = m.G1
	anr = *(*int32)(unsafe.Add(a, uint32(aOc)+uint32(_consts[5])))
	A6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aOd = *(*int32)(unsafe.Add(a, uint32(A6)+4))
	ans = *(*int32)(unsafe.Add(a, uint32(aOd)+76))
	if ans == 0 {
		goto w4
	}
	aOe = m.T0[ans].(func(*base.Module, int32, int32, int32) int32)(m, A6, anr, h)
	a = m.M
	ant = aOe
w5:
	anu = 0
	if anu <= ant {
		goto w6
	}
	ar = a2
	as = 1784
	at = anu
	au = a3
	goto c
w4:
	aOf = m.Env.PyObject_SetAttr(m, A6, anr, h)
	a = m.M
	ant = aOf
	goto w5
w6:
	aOg = m.G1
	anv = *(*int32)(unsafe.Add(a, uint32(aOg)+uint32(_consts[6])))
	A7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aOh = *(*int32)(unsafe.Add(a, uint32(A7)+4))
	anw = *(*int32)(unsafe.Add(a, uint32(aOh)+76))
	if anw == 0 {
		goto w7
	}
	aOi = m.T0[anw].(func(*base.Module, int32, int32, int32) int32)(m, A7, anv, p)
	a = m.M
	anx = aOi
w8:
	anz = 0
	if anz <= anx {
		goto w9
	}
	ar = a2
	as = 1785
	at = anz
	au = a3
	goto c
w7:
	aOj = m.Env.PyObject_SetAttr(m, A7, anv, p)
	a = m.M
	anx = aOj
	goto w8
w9:
	aOk = m.G1
	anA = *(*int32)(unsafe.Add(a, uint32(aOk)+uint32(_consts[7])))
	anB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aOl = *(*int32)(unsafe.Add(a, uint32(A8)+4))
	anC = *(*int32)(unsafe.Add(a, uint32(aOl)+76))
	if anC == 0 {
		goto xa
	}
	aOm = m.T0[anC].(func(*base.Module, int32, int32, int32) int32)(m, A8, anA, anB)
	a = m.M
	anD = aOm
xb:
	anE = 0
	if anE <= anD {
		goto xc
	}
	ar = a2
	as = 1786
	at = anE
	au = a3
	goto c
xa:
	aOn = m.Env.PyObject_SetAttr(m, A8, anA, anB)
	a = m.M
	anD = aOn
	goto xb
xc:
	A9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	anF = *(*int32)(unsafe.Add(a, uint32(A9)))
	if 1073741823 < anF {
		anG = A9
		goto xd
	}
	*(*int32)(unsafe.Add(a, uint32(A9))) = anF + 1
	aOo = *(*int32)(unsafe.Add(a, uint32(ac)))
	anG = aOo
xd:
	anH = 0
	mE = f
	mF = r
	mG = d
	apI = b
	rg = c
	mH = a2
	mI = p
	mJ = i
	apJ = anG
	mK = s
	mL = q
	mM = n
	mN = o
	mO = anH
	mP = anH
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
	Bd = Fn2797(m, Bb)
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
	anT = m.Env.PyErr_Occurred(m)
	a = m.M
	if anT == 0 {
		goto k4
	}
	aOx = m.G18
	aOy = *(*int32)(unsafe.Add(a, uint32(aOx)))
	aOz = m.Env.PyErr_GivenExceptionMatches(m, anT, aOy)
	a = m.M
	if aOz != 0 {
		goto xe
	}
	anU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = anU
	ma = 1237
	mb = anU
	goto U
k4:
	Bf = Fn2797(m, Be)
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
	aot = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	if aor != 0 {
		goto xg
	}
	aou = aot
xh:
	aOL = m.Env.PyLong_FromLong(m, aou+-1)
	a = m.M
	ez = aOL
	goto T
lL:
	aOI = m.G34
	if aop != aOI {
		goto xi
	}
	aPj = *(*float64)(unsafe.Add(a, uint32(ey)+8))
	aOJ = m.Env.PyFloat_FromDouble(m, base.F64_add(aPj, float64(-1)))
	a = m.M
	ez = aOJ
	goto T
lM:
	aor = Bh & 2
	aos = int32(uint32(Bh) >> 3)
	if aos == 1 {
		goto xf
	}
	if aos != 2 {
		goto xj
	}
	aPa = int64(*(*uint32)(unsafe.Add(a, uint32(ey)+16)))
	aPb = int64(*(*uint32)(unsafe.Add(a, uint32(ey)+12)))
	aqy = aPa<<30 | aPb
	if aor != 0 {
		goto xk
	}
	aqz = aqy
xl:
	aOD = m.Env.PyLong_FromLongLong(m, aqz+-1)
	a = m.M
	ez = aOD
	goto T
xj:
	aOE = m.G12
	aOF = *(*int32)(unsafe.Add(a, uint32(aOE)+48))
	aOG = *(*int32)(unsafe.Add(a, uint32(aOF)+4))
	aOH = m.T0[aOG].(func(*base.Module, int32, int32) int32)(m, ey, aoq)
	a = m.M
	ez = aOH
	goto T
xk:
	aqz = 0 - aqy
	goto xl
xi:
	aOK = m.Env.PyNumber_InPlaceSubtract(m, ey, aoq)
	a = m.M
	ez = aOK
	goto T
xg:
	aou = 0 - aot
	goto xh
lN:
	Bi = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ez
	aov = *(*int32)(unsafe.Add(a, uint32(Bi)))
	if 1073741823 < aov {
		goto k5
	}
	aow = aov + -1
	*(*int32)(unsafe.Add(a, uint32(Bi))) = aow
	if aow != 0 {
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
	aoB = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	if aoz != 0 {
		goto xn
	}
	aoC = aoB
xo:
	aOW = m.Env.PyLong_FromLong(m, aoC+1)
	a = m.M
	iS = aOW
	goto am
lJ:
	aOT = m.G34
	if aox != aOT {
		goto xp
	}
	aPk = *(*float64)(unsafe.Add(a, uint32(eB)+8))
	aOU = m.Env.PyFloat_FromDouble(m, base.F64_add(aPk, float64(1)))
	a = m.M
	iS = aOU
	goto am
lK:
	aoz = Bj & 2
	aoA = int32(uint32(Bj) >> 3)
	if aoA == 1 {
		goto xm
	}
	if aoA != 2 {
		goto xq
	}
	aPc = int64(*(*uint32)(unsafe.Add(a, uint32(eB)+16)))
	aPd = int64(*(*uint32)(unsafe.Add(a, uint32(eB)+12)))
	aqA = aPc<<30 | aPd
	if aoz != 0 {
		goto xr
	}
	aqB = aqA
xs:
	aOO = m.Env.PyLong_FromLongLong(m, aqB+1)
	a = m.M
	iS = aOO
	goto am
xq:
	aOP = m.G12
	aOQ = *(*int32)(unsafe.Add(a, uint32(aOP)+48))
	aOR = *(*int32)(unsafe.Add(a, uint32(aOQ)))
	aOS = m.T0[aOR].(func(*base.Module, int32, int32) int32)(m, eB, iR)
	a = m.M
	iS = aOS
	goto am
xr:
	aqB = 0 - aqA
	goto xs
xp:
	aOV = m.Env.PyNumber_InPlaceAdd(m, eB, iR)
	a = m.M
	iS = aOV
	goto am
xn:
	aoC = 0 - aoB
	goto xo
}
