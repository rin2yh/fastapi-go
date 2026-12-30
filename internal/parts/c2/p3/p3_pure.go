//go:build !arm64 && !amd64

package p3

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p2"
	"unsafe"
)

func Fn11337(m *base.Module, l0 int32) int32 {
	a := m.M
	var arx, b, ary, sO, arz, arA, arB, sP, sQ, nK, oK, sR, sS, sT, sU, sV int32
	var sW, oL, arC, arD, arE, arF, oM, sX, oN, sY, arG, sZ, oO, arH, s0, arI int32
	var s1, s2, s3, s4, s5, s6, s7, oP, di, mj, s8, s9, oQ, arJ, arK, kb int32
	var nL, iH, arL, arM, ta, tb, arN, tc, td, oR, mk, arO, arP, oS, nM, oT int32
	var oU, nN, nO, oV, oW, nP, oX, arQ, arR, te, tf, nQ, arS, nR, tg, th int32
	var arT, ti, tj, oY, nS, tk, arU, tl, tm, oZ, o0, tn, to, tp, tq, tr int32
	var o1, arV, arW, arX, ts, arY, arZ, tt, ml, tu, tv, tw, tx, ar0, ar1, ty int32
	var ar2, ar3, o2, ar4, tz, ar5, ar6, ar7, o3, ar8, ar9, asa, asb, o4, asc, asd int32
	var tA, ase, asf, asg, ash, asi, asj, ask, asl, tB, asm, tC, asn, iI, tD, aso int32
	var tE, kc, asp, asq, asr, tF, tG, tH, tI, tJ, ass, o5, ast, iJ, tK, asu int32
	var tL, kd, asv, asw, asx, tM, tN, tO, tP, hm, asy, asz, asA, asB, asC, asD int32
	var asE, asF, asG, ke, h9, asH, asI, asJ, asK, asL, asM, asN, asO, o6, tQ, kf int32
	var asP, asQ, asR, tR, tS, tT, tU, tV, tW, asS, ia, asT, iK, tX, asU, tY int32
	var kg, asV, asW, asX, nT, tZ, t0, t1, t2, asY, asZ, gA, as0, as1, as2, as3 int32
	var t3, t4, t5, t6, t7, t8, as4, as5, iL, t9, as6, ua, kh, as7, as8, as9 int32
	var nU, ub, uc, ud, ue, o7, ata, atb, atc, atd, eX, uf, ug, ate, atf, atg int32
	var uh, ui, ath, ati, atj, uj, atk, atl, atm, mm, atn, ato, atp, atq, ib, atr int32
	var mn, uk, ul, ats, att, atu, um, un, uo, o8, atv, up, atw, D, gB, uq int32
	var atx, aty, atz, ur, atA, atB, atC, atD, atE, atF, us, atG, atH, ut, uu, uv int32
	var gC, uw, atI, atJ, atK, ux, atL, atM, atN, mo, atO, atP, atQ, atR, hn, atS int32
	var mp, atT, atU, atV, uy, atW, atX, uz, uA, uB, uC, uD, ic, uE, atY, atZ int32
	var at0, mq, at1, at2, at3, at4, ho, at5, mr, at6, at7, at8, uF, at9, aua, uG int32
	var uH, uI, uJ, hp, uK, aub, auc, aud, ms, aue, auf, aug, auh, hq, aui, mt int32
	var auj, auk, aul, uL, aum, aun, uM, uN, uO, uP, uQ, auo, aup, uR, auq, iM int32
	var aur, uS, aus, aut, auu, uT, uU, uV, uW, auv, auw, ki, aux, auy, as, uX int32
	var uY, uZ, d5, u0, u1, mu, gD, nV, u2, u3, auz, hr, o9, auA, auB, u4 int32
	var u5, u6, auC, auD, iN, auE, u7, auF, auG, auH, u8, u9, va, vb, vc, vd int32
	var ve, vf, vg, auI, auJ, kj, auK, auL, at, vh, vi, vj, d6, nW, vk, vl int32
	var gE, nX, vm, vn, auM, hs, auN, auO, vo, vp, auP, auQ, iO, auR, vq, auS int32
	var auT, auU, vr, vs, vt, vu, vv, vw, vx, vy, auV, auW, pa, au, vz, d7 int32
	var nY, vA, vB, gF, vC, nZ, vD, vE, auX, ht, auY, auZ, vF, vG, au0, au1 int32
	var iP, au2, vH, au3, au4, au5, vI, vJ, vK, vL, vM, vN, vO, vP, vQ, au6 int32
	var au7, kk, bt, vR, vS, vT, n0, dj, vU, vV, fC, vW, vX, au8, d8, au9 int32
	var ava, vY, vZ, avb, avc, v0, v1, v2, avd, ave, v3, pb, avf, avg, iQ, avh int32
	var v4, v5, avi, avj, avk, v6, v7, v8, v9, wa, wb, wc, wd, avl, avm, kl int32
	var av, we, wf, wg, dk, wh, wi, pc, wj, wk, fD, wl, wm, wn, avn, d9 int32
	var wo, avo, avp, wp, wq, avq, avr, wr, ws, wt, avs, avt, wu, pd, avu, avv int32
	var iR, avw, wv, avx, avy, avz, ww, wx, wy, wz, wA, wB, wC, wD, wE, avA int32
	var avB, km, bu, wF, wG, wH, cK, wI, wJ, eY, wK, wL, avC, aw, avD, avE int32
	var wM, wN, avF, avG, wO, wP, wQ, avH, avI, wR, wS, avJ, avK, wT, wU, wV int32
	var avL, avM, wW, pe, avN, avO, iS, avP, wX, avQ, avR, avS, wY, wZ, w0, w1 int32
	var w2, w3, w4, w5, avT, avU, kn, w6, ax, w7, w8, w9, cL, pf, xa, xb int32
	var eZ, xc, n1, xd, xe, avV, ay, avW, avX, xf, xg, avY, avZ, xh, xi, xj int32
	var av0, av1, xk, xl, av2, av3, xm, xn, xo, av4, av5, xp, pg, av6, av7, iT int32
	var av8, xq, av9, awa, awb, xr, xs, xt, xu, xv, xw, xx, xy, xz, awc, awd int32
	var ko, bv, xA, xB, xC, n2, an, xD, xE, cM, xF, xG, awe, ae, awf, awg int32
	var xH, xI, awh, awi, xJ, xK, xL, awj, awk, xM, ph, hu, xN, awl, awm, awn int32
	var mv, awo, awp, awq, awr, hv, aws, mw, awt, awu, awv, xO, aww, awx, xP, xQ int32
	var xR, xS, xT, awy, awz, iU, awA, xU, awB, awC, awD, xV, xW, xX, xY, xZ int32
	var x0, x1, x2, awE, awF, kp, az, x3, x4, x5, cN, x6, x7, pi, x8, x9 int32
	var e0, ya, n3, yb, yc, awG, aA, awH, awI, yd, ye, awJ, awK, yf, yg, yh int32
	var awL, awM, yi, yj, awN, awO, yk, yl, ym, awP, awQ, yn, pj, awR, awS, iV int32
	var awT, yo, awU, awV, awW, yp, yq, yr, ys, yt, yu, yv, yw, awX, awY, kq int32
	var bw, yx, yy, yz, n4, dl, yA, yB, fE, yC, yD, awZ, ea, aw0, aw1, yE int32
	var yF, aw2, aw3, yG, yH, yI, aw4, aw5, yJ, pk, aw6, aw7, iW, aw8, yK, yL int32
	var aw9, axa, axb, yM, yN, yO, yP, yQ, yR, yS, yT, axc, axd, kr, bx, yU int32
	var yV, yW, eb, yX, yY, gG, yZ, y0, axe, e1, y1, axf, axg, y2, y3, axh int32
	var axi, y4, y5, y6, axj, axk, y7, pl, axl, axm, iX, axn, y8, axo, axp, axq int32
	var y9, za, zb, zc, zd, ze, zf, zg, axr, axs, ks, aB, pm, zh, zi, zj int32
	var gH, zk, zl, zm, fF, zn, zo, zp, axt, ec, axu, axv, zq, zr, axw, axx int32
	var zs, zt, zu, axy, axz, zv, pn, axA, axB, iY, axC, zw, axD, axE, axF, zx int32
	var zy, zz, zA, zB, zC, zD, zE, axG, axH, kt, aC, zF, zG, zH, dm, zI int32
	var zJ, po, zK, zL, fG, zM, n5, zN, zO, axI, ed, axJ, axK, zP, zQ, axL int32
	var axM, zR, zS, zT, axN, axO, zU, pp, axP, axQ, iZ, axR, zV, axS, axT, axU int32
	var zW, zX, zY, zZ, z0, z1, z2, z3, axV, axW, ku, by, z4, z5, z6, n6 int32
	var dn, z7, z8, fH, z9, Aa, axX, ee, axY, axZ, Ab, Ac, ax0, ax1, Ad, Ae int32
	var Af, ax2, ax3, Ag, pq, ax4, ax5, i0, ax6, Ah, Ai, ax7, ax8, ax9, Aj, Ak int32
	var Al, Am, An, Ao, Ap, Aq, aya, ayb, kv, bz, Ar, As, At, do, Au, Av int32
	var fI, Aw, Ax, ayc, bA, Ay, ayd, aye, Az, AA, ayf, ayg, AB, AC, AD, ayh int32
	var ayi, AE, AF, ayj, ayk, AG, AH, AI, ayl, aym, AJ, pr, ayn, ayo, i1, ayp int32
	var AK, ayq, ayr, ays, AL, AM, AN, AO, AP, AQ, AR, AS, ayt, ayu, kw, cO int32
	var ps, AT, AU, AV, ao, AW, AX, AY, n7, aD, AZ, A0, A1, ayv, I, ayw int32
	var ayx, pt, pu, A2, A3, A4, ef, ayy, ayz, A5, A6, A7, ayA, ayB, A8, A9 int32
	var ayC, ayD, Ba, Bb, Bc, ayE, ayF, Bd, pv, hw, Be, ayG, ayH, ayI, mx, ayJ int32
	var ayK, ayL, ayM, gI, ayN, ayO, my, ayP, ayQ, ayR, Bf, ayS, ayT, Bg, Bh, Bi int32
	var ayU, ayV, id, ayW, Bj, Bk, Bl, ayX, ayY, ayZ, Bm, Bn, Bo, Bp, Bq, Br int32
	var Bs, Bt, ay0, ay1, kx, aE, Bu, Bv, Bw, cP, Bx, By, pw, Bz, BA, e2 int32
	var BB, n8, BC, BD, ay2, aF, ay3, ay4, BE, BF, ay5, ay6, BG, BH, BI, ay7 int32
	var ay8, BJ, BK, ay9, aza, BL, BM, BN, azb, azc, BO, px, azd, aze, i2, azf int32
	var BP, azg, azh, azi, BQ, BR, BS, BT, BU, BV, BW, BX, azj, azk, ky, bB int32
	var BY, BZ, B0, n9, cQ, B1, B2, e3, B3, B4, azl, aG, azm, azn, B5, B6 int32
	var azo, azp, B7, B8, B9, azq, azr, Ca, Cb, azs, azt, Cc, Cd, Ce, azu, azv int32
	var Cf, py, azw, azx, i3, azy, Cg, Ch, azz, azA, azB, Ci, Cj, Ck, Cl, Cm int32
	var Cn, Co, Cp, azC, azD, kz, bC, Cq, Cr, Cs, dp, Ct, Cu, fJ, Cv, Cw int32
	var azE, bD, Cx, azF, azG, Cy, Cz, azH, azI, CA, CB, CC, azJ, azK, CD, CE int32
	var azL, azM, CF, CG, CH, azN, azO, CI, pz, azP, azQ, i4, azR, CJ, azS, azT int32
	var azU, CK, CL, CM, CN, CO, CP, CQ, CR, azV, azW, kA, cR, pA, CS, CT int32
	var CU, eg, CV, CW, CX, e4, CY, CZ, C0, azX, aH, azY, azZ, pB, pC, C1 int32
	var C2, az0, az1, C3, C4, C5, az2, az3, C6, C7, az4, az5, C8, C9, Da, az6 int32
	var az7, Db, pD, az8, az9, i5, aAa, Dc, aAb, aAc, aAd, Dd, De, Df, Dg, Dh int32
	var Di, Dj, Dk, aAe, aAf, kB, aI, Dl, Dm, Dn, cS, Do, Dp, pE, Dq, Dr int32
	var e5, Ds, oa, Dt, Du, aAg, aJ, aAh, aAi, Dv, Dw, aAj, aAk, Dx, Dy, Dz int32
	var aAl, aAm, DA, DB, aAn, aAo, DC, DD, DE, aAp, aAq, DF, pF, aAr, aAs, i6 int32
	var aAt, DG, aAu, aAv, aAw, DH, DI, DJ, DK, DL, DM, DN, DO, aAx, aAy, kC int32
	var bE, DP, DQ, DR, ob, aK, DS, DT, dq, DU, DV, aAz, ag, aAA, aAB, DW int32
	var DX, aAC, aAD, DY, DZ, D0, aAE, aAF, D1, pG, ie, D2, aAG, aAH, aAI, mz int32
	var aAJ, aAK, aAL, aAM, hx, aAN, mA, aAO, aAP, aAQ, D3, aAR, aAS, D4, D5, D6 int32
	var D7, aAT, aAU, i7, aAV, D8, aAW, aAX, aAY, D9, Ea, Eb, Ec, Ed, Ee, Ef int32
	var Eg, aAZ, aA0, kD, bF, Eh, Ei, Ej, dr, Ek, El, fK, Em, En, aA1, eh int32
	var aA2, aA3, Eo, Ep, aA4, aA5, Eq, Er, Es, aA6, aA7, Et, pH, aA8, aA9, i8 int32
	var aBa, Eu, aBb, aBc, aBd, Ev, Ew, Ex, Ey, Ez, EA, EB, EC, aBe, aBf, kE int32
	var aL, pI, ED, EE, EF, ds, EG, EH, EI, fL, EJ, EK, aBg, ei, aBh, aBi int32
	var EL, EM, aBj, aBk, EN, EO, EP, aBl, aBm, EQ, pJ, aBn, aBo, i9, aBp, ER int32
	var aBq, aBr, aBs, ES, ET, EU, EV, EW, EX, EY, EZ, aBt, aBu, kF, aM, E0 int32
	var E1, E2, oc, dt, E3, E4, E5, fM, E6, E7, aBv, ej, aBw, aBx, E8, E9 int32
	var aBy, aBz, Fa, Fb, Fc, aBA, aBB, Fd, aBC, aBD, ja, aBE, Fe, aBF, aBG, aBH int32
	var Ff, Fg, Fh, Fi, Fj, Fk, Fl, Fm, aBI, aBJ, kG, aN, Fn, Fo, Fp, aO int32
	var Fq, Fr, Fs, Ft, du, Fu, Fv, aBK, bG, aBL, aBM, Fw, Fx, gJ, hy, Fy int32
	var aBN, aBO, aBP, Fz, aBQ, aBR, aBS, mB, aBT, aBU, aBV, aBW, gK, aBX, aBY, mC int32
	var aBZ, aB0, aB1, FA, aB2, aB3, FB, FC, FD, FE, aB4, aB5, ig, aB6, FF, FG int32
	var FH, FI, aB7, aB8, aB9, FJ, FK, FL, FM, FN, FO, FP, FQ, aCa, aCb, kH int32
	var bH, FR, FS, FT, cT, FU, FV, e6, FW, FX, aCc, aP, FY, aCd, aCe, FZ int32
	var F0, aCf, aCg, F1, F2, F3, aCh, aCi, F4, F5, aCj, aCk, F6, F7, F8, aCl int32
	var aCm, F9, pK, aCn, aCo, jb, aCp, Ga, Gb, aCq, aCr, aCs, Gc, Gd, Ge, Gf int32
	var Gg, Gh, Gi, Gj, aCt, aCu, kI, aQ, pL, Gk, Gl, Gm, cU, Gn, Go, Gp int32
	var Gq, e7, Gr, Gs, aCv, aR, Gt, aCw, aCx, Gu, Gv, aCy, aCz, Gw, Gx, Gy int32
	var aCA, aCB, Gz, GA, aCC, aCD, GB, GC, GD, aCE, aCF, GE, pM, aCG, aCH, jc int32
	var aCI, GF, GG, aCJ, aCK, aCL, GH, GI, GJ, GK, GL, GM, GN, GO, aCM, aCN int32
	var kJ, GP, bI, GQ, GR, GS, cV, GT, GU, e8, GV, od, GW, GX, aCO, aS int32
	var GY, aCP, aCQ, GZ, G2, aCR, aCS, G4, Ha, Hb, aCT, aCU, Hc, Hd, aCV, aCW int32
	var He, Hf, Hg, aCX, aCY, Hh, pN, aCZ, aC0, jd, aC1, Hi, Hj, aC2, aC3, aC4 int32
	var Hk, Hl, Hm, Hn, Ho, Hp, Hq, Hr, aC5, aC6, kK, bJ, Hs, Ht, Hu, oe int32
	var dv, Hv, Hw, pO, fN, Hx, Hy, aC7, ek, Hz, aC8, aC9, HA, HB, aDa, aDb int32
	var HC, HD, HE, aDc, aDd, HF, pP, aDe, aDf, je, aDg, HG, HH, aDh, aDi, aDj int32
	var HI, HJ, HK, HL, HM, HN, HO, HP, aDk, aDl, kL, bK, HQ, HR, HS, dw int32
	var HT, HU, fO, HV, HW, aDm, el, HX, aDn, aDo, HY, HZ, aDp, aDq, H0, H1 int32
	var H2, aDr, aDs, H3, pQ, aDt, aDu, jf, aDv, H4, H5, aDw, aDx, aDy, H6, H7 int32
	var H8, H9, Ia, Ib, Ic, Id, aDz, aDA, kM, aT, pR, Ie, If, Ig, dx, Ih int32
	var Ii, Ij, Ik, fP, Il, Im, aDB, em, In, aDC, aDD, Io, Ip, aDE, aDF, Iq int32
	var Ir, Is, aDG, aDH, It, pS, aDI, aDJ, jg, aDK, Iu, Iv, aDL, aDM, aDN, Iw int32
	var Ix, Iy, Iz, IA, IB, IC, ID, aDO, aDP, kN, IE, bL, IF, IG, IH, dy int32
	var II, IJ, fQ, IK, of, IL, IM, aDQ, en, IN, aDR, aDS, IO, IP, aDT, aDU int32
	var IQ, IR, IS, aDV, aDW, IT, pT, aDX, aDY, jh, aDZ, IU, IV, aD0, aD1, aD2 int32
	var IW, IX, IY, IZ, I0, I1, I2, I3, aD3, aD4, kO, bM, I4, I5, I6, og int32
	var dz, I7, I8, pU, fR, I9, Ja, aD5, eo, Jb, aD6, aD7, Jc, Jd, aD8, aD9 int32
	var Je, Jf, Jg, aEa, aEb, Jh, pV, aEc, aEd, ji, aEe, Ji, Jj, aEf, aEg, aEh int32
	var Jk, Jl, Jm, Jn, Jo, Jp, Jq, Jr, aEi, aEj, kP, bN, Js, Jt, Ju, dA int32
	var Jv, Jw, fS, Jx, Jy, aEk, ep, Jz, aEl, aEm, JA, JB, aEn, aEo, JC, JD int32
	var JE, aEp, aEq, JF, pW, aEr, aEs, jj, aEt, JG, JH, aEu, aEv, aEw, JI, JJ int32
	var JK, JL, JM, JN, JO, JP, aEx, aEy, kQ, aU, pX, JQ, JR, JS, dB, JT int32
	var JU, JV, JW, fT, JX, JY, aEz, eq, JZ, aEA, aEB, J0, J1, aEC, aED, J2 int32
	var J3, J4, aEE, aEF, J5, pY, aEG, aEH, jk, aEI, J6, J7, aEJ, aEK, aEL, J8 int32
	var J9, Ka, Kb, Kc, Kd, Ke, Kf, aEM, aEN, kR, Kg, bO, Kh, Ki, Kj, dC int32
	var Kk, Kl, fU, Km, oh, Kn, Ko, aEO, er, Kp, aEP, aEQ, Kq, Kr, aER, aES int32
	var Ks, Kt, Ku, aET, aEU, Kv, pZ, aEV, aEW, jl, aEX, Kw, Kx, aEY, aEZ, aE0 int32
	var Ky, Kz, KA, KB, KC, KD, KE, KF, aE1, aE2, kS, bP, KG, KH, KI, oi int32
	var ah, KJ, KK, p0, bQ, KL, KM, aE3, J, KN, aE4, aE5, KO, KP, KQ, e9 int32
	var aE6, aE7, KR, KS, KT, aE8, aE9, KU, KV, aFa, aFb, KW, KX, KY, aFc, aFd int32
	var KZ, p1, gL, K0, K1, aFe, aFf, aFg, K2, K3, aFh, aFi, aFj, p2, K4, aFk int32
	var aFl, aFm, mD, aFn, aFo, aFp, aFq, gM, aFr, aFs, mE, aFt, aFu, aFv, K5, aFw int32
	var aFx, K6, K7, K8, aFy, aFz, ih, K9, aFA, La, Lb, Lc, Ld, aFB, aFC, aFD int32
	var Le, Lf, Lg, Lh, Li, Lj, Lk, Ll, aFE, aFF, kT, bR, Lm, Ln, Lo, ai int32
	var Lp, Lq, bS, Lr, Ls, aFG, K, Lt, aFH, aFI, Lu, Lv, p3, Lw, fa, aFJ int32
	var aFK, Lx, Ly, Lz, aFL, aFM, LA, LB, aFN, aFO, LC, LD, LE, aFP, aFQ, LF int32
	var p4, hz, LG, aFR, aFS, aFT, LH, aFU, aFV, aFW, mF, aFX, aFY, aFZ, aF0, gN int32
	var aF1, aF2, mG, aF3, aF4, aF5, LI, aF6, aF7, LJ, LK, LL, aF8, aF9, ii, aGa int32
	var LM, LN, LO, aGb, aGc, aGd, LP, LQ, LR, LS, LT, LU, LV, LW, aGe, aGf int32
	var kU, bT, p5, LX, LY, LZ, ap, L0, L3, L5, oj, bU, L7, Ma, aGg, L int32
	var Mb, Mc, aGh, aGi, Md, Me, Mf, fb, aGj, aGk, Mg, Mh, Mi, aGl, aGm, Mj int32
	var Mk, aGn, aGo, Ml, Mm, Mn, aGp, aGq, Mo, p6, hA, Mp, aGr, aGs, aGt, Mq int32
	var aGu, aGv, aGw, mH, aGx, aGy, aGz, aGA, gO, aGB, aGC, mI, aGD, aGE, aGF, Mr int32
	var aGG, aGH, Ms, Mt, Mu, Mv, aGI, aGJ, ij, aGK, Mw, Mx, My, Mz, aGL, aGM int32
	var aGN, MA, MB, MC, MD, ME, MF, MG, MH, aGO, aGP, kV, aV, MI, MJ, MK int32
	var cW, ML, MM, p7, MN, MO, fc, MP, MQ, MR, aGQ, aW, MS, MT, aGR, aGS int32
	var MU, MV, aGT, aGU, MW, MX, MY, aGV, aGW, MZ, M0, aGX, aGY, M1, M2, M3 int32
	var aGZ, aG0, M4, p8, aG1, aG2, jm, aG3, M5, aG4, aG5, aG6, M6, M7, M8, M9 int32
	var Na, Nb, Nc, Nd, Ne, aG7, aG8, kW, bV, Nf, Ng, Nh, aj, Ni, Nj, kX int32
	var bW, Nk, Nl, aG9, N, aHa, aHb, Nm, Nn, fd, aHc, aHd, No, Np, Nq, aHe int32
	var aHf, Nr, Ns, aHg, aHh, Nt, Nu, Nv, aHi, aHj, Nw, p9, hB, Nx, aHk, aHl int32
	var aHm, Ny, aHn, aHo, aHp, mJ, aHq, aHr, aHs, aHt, gP, aHu, aHv, mK, aHw, aHx int32
	var aHy, Nz, aHz, aHA, NA, NB, NC, aHB, aHC, ik, ND, aHD, NE, NF, NG, NH int32
	var aHE, aHF, aHG, NI, NJ, NK, NL, NM, NN, NO, NP, aHH, aHI, kY, NQ, bX int32
	var NR, NS, NT, ak, NU, NV, bY, NW, mL, NX, NY, aHJ, O, NZ, aHK, aHL int32
	var N0, N1, qa, fe, aHM, aHN, N2, N3, N4, aHO, aHP, N5, N6, aHQ, aHR, N7 int32
	var N8, N9, aHS, aHT, Oa, qb, hC, Ob, aHU, aHV, aHW, Oc, aHX, aHY, aHZ, mM int32
	var aH0, aH1, aH2, aH3, gQ, aH4, aH5, mN, aH6, aH7, aH8, Od, aH9, aIa, Oe, Of int32
	var Og, Oh, aIb, aIc, il, Oi, aId, Oj, Ok, Ol, Om, aIe, aIf, aIg, On, Oo int32
	var Op, Oq, Or, Os, Ot, Ou, aIh, aIi, kZ, bZ, Ov, Ow, Ox, ok, aX, Oy int32
	var Oz, OA, dD, OB, OC, aIj, T, OD, aIk, aIl, OE, OF, OG, gR, aIm, aIn int32
	var OH, OI, OJ, aIo, aIp, OK, OL, aIq, aIr, OM, ON, OO, aIs, aIt, OP, qc int32
	var hD, OQ, OR, aIu, aIv, aIw, qd, OS, aIx, aIy, aIz, mO, aIA, aIB, aIC, aID int32
	var gS, aIE, aIF, mP, aIG, aIH, aII, OT, aIJ, aIK, OU, OV, OW, aIL, aIM, im int32
	var aIN, OX, OY, OZ, O0, aIO, aIP, aIQ, O1, O2, O3, O4, O5, O6, O7, O8 int32
	var aIR, aIS, k0, aY, O9, Pa, Pb, qe, aq, Pc, Pd, Pe, cX, qf, qg, qh int32
	var Pf, Pg, Ph, aIT, R, Pi, aIU, aIV, Pj, Pk, qi, fV, Pl, aIW, aIX, Pm int32
	var Pn, Po, aIY, aIZ, Pp, Pq, aI0, aI1, Pr, Ps, Pt, aI2, aI3, Pu, qj, hE int32
	var Pv, aI4, aI5, aI6, Pw, aI7, aI8, aI9, mQ, aJa, aJb, aJc, aJd, gT, aJe, aJf int32
	var mR, aJg, aJh, aJi, Px, aJj, aJk, Py, Pz, PA, aJl, aJm, in, aJn, PB, PC int32
	var PD, aJo, aJp, aJq, PE, PF, PG, PH, PI, PJ, PK, PL, aJr, aJs, k1, b0 int32
	var PM, PN, PO, ar, PP, PQ, mS, cY, PR, PS, aJt, S, PT, aJu, aJv, PU int32
	var PV, fW, PW, aJw, aJx, PX, PY, PZ, aJy, aJz, P0, P1, aJA, aJB, P2, P3 int32
	var P4, aJC, aJD, P5, qk, hF, P6, aJE, aJF, aJG, P7, aJH, aJI, aJJ, mT, aJK int32
	var aJL, aJM, aJN, gU, aJO, aJP, mU, aJQ, aJR, aJS, P8, aJT, aJU, P9, Qa, Qb int32
	var Qc, aJV, aJW, io, aJX, Qd, Qe, Qf, Qg, aJY, aJZ, aJ0, Qh, Qi, Qj, Qk int32
	var Ql, Qm, Qn, Qo, aJ1, aJ2, k2, ql, aZ, qm, Qp, Qq, Qr, a0, Qs, Qt int32
	var Qu, dE, Qv, Qw, aJ3, U, Qx, aJ4, aJ5, Qy, Qz, qn, QA, gV, aJ6, aJ7 int32
	var QB, QC, QD, aJ8, aJ9, QE, QF, aKa, aKb, QG, QH, QI, aKc, aKd, QJ, qo int32
	var hG, QK, aKe, aKf, aKg, QL, aKh, aKi, aKj, mV, aKk, aKl, aKm, aKn, gW, aKo int32
	var aKp, mW, aKq, aKr, aKs, QM, aKt, aKu, QN, QO, QP, aKv, aKw, ip, aKx, QQ int32
	var QR, QS, aKy, aKz, aKA, QT, QU, QV, QW, QX, QY, QZ, Q0, Q1, aKB, aKC int32
	var k3, b1, Q2, Q3, Q4, dF, Q5, Q6, fX, Q7, Q8, aKD, es, aKE, aKF, Q9 int32
	var Ra, aKG, aKH, Rb, Rc, Rd, aKI, aKJ, Re, qp, aKK, aKL, jn, Rf, aKM, Rg int32
	var aKN, aKO, aKP, Rh, Ri, Rj, Rk, Rl, Rm, Rn, Ro, Rp, aKQ, aKR, k4, Rq int32
	var b2, Rr, Rs, Rt, al, Ru, Rv, b3, Rw, mX, Rx, Ry, aKS, P, aKT, aKU int32
	var Rz, RA, RB, ff, aKV, aKW, RC, RD, RE, aKX, aKY, RF, RG, aKZ, aK0, RH int32
	var RI, RJ, aK1, aK2, RK, qq, hH, RL, aK3, aK4, aK5, RM, aK6, aK7, aK8, mY int32
	var aK9, aLa, aLb, aLc, gX, aLd, aLe, mZ, aLf, aLg, aLh, RN, aLi, aLj, RO, RP int32
	var RQ, aLk, aLl, iq, RR, aLm, RS, RT, RU, aLn, aLo, aLp, RV, RW, RX, RY int32
	var RZ, R0, R1, R2, R3, aLq, aLr, k5, b4, R4, R5, R6, ol, a1, R7, R8 int32
	var dG, R9, Sa, aLs, b5, aLt, aLu, Sb, Sc, Sd, gY, qr, hI, Se, Sf, aLv int32
	var aLw, aLx, Sg, aLy, aLz, aLA, m0, aLB, aLC, aLD, aLE, gZ, aLF, aLG, m1, aLH int32
	var aLI, aLJ, Sh, aLK, aLL, Si, Sj, Sk, aLM, aLN, ir, Sl, aLO, Sm, Sn, So int32
	var Sp, aLP, aLQ, aLR, Sq, Sr, Ss, St, Su, Sv, Sw, Sx, aLS, aLT, k6, a2 int32
	var Sy, Sz, SA, fg, SB, SC, qs, SD, SE, hJ, SF, SG, SH, SI, aLU, dH int32
	var aLV, aLW, SJ, SK, aLX, aLY, SL, SM, SN, aLZ, aL0, SO, SP, aL1, aL2, SQ int32
	var SR, SS, aL3, aL4, ST, qt, aL5, aL6, jo, aL7, SU, aL8, aL9, aMa, SV, SW int32
	var SX, SY, SZ, S0, S1, S2, aMb, aMc, k7, dI, S3, S4, S5, S6, et, S7 int32
	var S8, fh, S9, Ta, Tb, aMd, a3, aMe, aMf, qu, qv, Tc, Td, aMg, aMh, Te int32
	var Tf, Tg, aMi, aMj, Th, Ti, aMk, aMl, Tj, Tk, Tl, aMm, aMn, Tm, qw, aMo int32
	var aMp, jp, aMq, Tn, To, aMr, aMs, aMt, Tp, Tq, Tr, Ts, Tt, Tu, Tv, Tw int32
	var aMu, aMv, k8, b6, Tx, Ty, Tz, eu, TA, TB, g0, TC, TD, aMw, cZ, TE int32
	var aMx, aMy, TF, TG, aMz, aMA, TH, TI, TJ, aMB, aMC, TK, TL, aMD, aME, TM int32
	var TN, TO, aMF, aMG, TP, qx, aMH, aMI, jq, aMJ, TQ, aMK, aML, aMM, TR, TS int32
	var TT, TU, TV, TW, TX, TY, aMN, aMO, k9, c0, qy, TZ, T0, T1, ev, T2 int32
	var T3, T4, fi, T5, T6, T7, aMP, a4, aMQ, aMR, qz, qA, T8, T9, aMS, aMT int32
	var Ua, Ub, Uc, aMU, aMV, Ud, Ue, aMW, aMX, Uf, Ug, Uh, aMY, aMZ, Ui, qB int32
	var aM0, aM1, jr, aM2, Uj, aM3, aM4, aM5, Uk, Ul, Um, Un, Uo, Up, Uq, Ur int32
	var aM6, aM7, la, a5, Us, Ut, Uu, fj, Uv, Uw, qC, Ux, Uy, hK, Uz, UA int32
	var UB, UC, aM8, dJ, aM9, aNa, UD, UE, aNb, aNc, UF, UG, UH, aNd, aNe, UI int32
	var UJ, aNf, aNg, UK, UL, UM, aNh, aNi, UN, qD, aNj, aNk, js, aNl, UO, aNm int32
	var aNn, aNo, UP, UQ, UR, US, UT, UU, UV, UW, aNp, aNq, lb, dK, UX, UY int32
	var UZ, U0, dL, U1, U2, ew, U3, U4, U5, aNr, X, aNs, aNt, qE, qF, U6 int32
	var U7, hL, aNu, aNv, U8, U9, Va, aNw, aNx, Vb, aNy, aNz, Vc, Vd, Ve, aNA int32
	var aNB, Vf, hM, Vg, aNC, aND, aNE, Vh, aNF, aNG, aNH, m2, aNI, aNJ, aNK, aNL int32
	var g1, aNM, aNN, m3, aNO, aNP, aNQ, Vi, aNR, aNS, Vj, Vk, Vl, aNT, aNU, is int32
	var aNV, Vm, Vn, Vo, aNW, aNX, aNY, Vp, Vq, Vr, Vs, Vt, Vu, Vv, Vw, aNZ int32
	var aN0, lc, a6, Vx, Vy, Vz, fk, VA, VB, hN, VC, VD, aN1, fY, aN2, aN3 int32
	var VE, VF, aN4, aN5, VG, VH, VI, aN6, aN7, VJ, qG, aN8, aN9, jt, aOa, VK int32
	var aOb, aOc, aOd, VL, VM, VN, VO, VP, VQ, VR, VS, aOe, aOf, ld, a7, qH int32
	var VT, VU, VV, ex, VW, VX, VY, g2, VZ, V0, aOg, c1, aOh, aOi, V1, V2 int32
	var aOj, aOk, V3, V4, V5, aOl, aOm, V6, aOn, aOo, V7, V8, V9, aOp, aOq, Wa int32
	var aOr, aOs, ju, aOt, Wb, aOu, aOv, aOw, Wc, Wd, We, Wf, Wg, Wh, Wi, Wj int32
	var aOx, aOy, le, b7, Wk, Wl, Wm, c2, Wn, Wo, fl, Wp, Wq, aOz, af, aOA int32
	var aOB, Wr, Ws, fm, aOC, aOD, Wt, Wu, Wv, aOE, aOF, Ww, aOG, aOH, Wx, Wy int32
	var Wz, aOI, aOJ, WA, hO, WB, aOK, aOL, aOM, WC, aON, aOO, aOP, m4, aOQ, aOR int32
	var aOS, aOT, g3, aOU, aOV, m5, aOW, aOX, aOY, WD, aOZ, aO0, WE, WF, WG, WH int32
	var aO1, aO2, it, WI, aO3, WJ, WK, WL, WM, aO4, aO5, aO6, WN, WO, WP, WQ int32
	var WR, WS, WT, WU, aO7, aO8, lf, a8, WV, WW, WX, b8, WY, WZ, ey, W0 int32
	var W1, aO9, Y, W2, aPa, aPb, W3, W4, qI, g4, aPc, aPd, W5, W6, W7, aPe int32
	var aPf, W8, W9, aPg, aPh, Xa, Xb, Xc, aPi, aPj, Xd, qJ, hP, Xe, Xf, aPk int32
	var aPl, aPm, qK, Xg, aPn, aPo, aPp, m6, aPq, aPr, aPs, aPt, g5, aPu, aPv, m7 int32
	var aPw, aPx, aPy, Xh, aPz, aPA, Xi, Xj, Xk, aPB, aPC, iu, aPD, Xl, Xm, Xn int32
	var aPE, aPF, aPG, Xo, Xp, Xq, Xr, Xs, Xt, Xu, Xv, aPH, aPI, lg, a9, Xw int32
	var Xx, Xy, ba, Xz, XA, dM, XB, XC, XD, aPJ, V, aPK, aPL, XE, XF, g6 int32
	var aPM, aPN, XG, XH, XI, aPO, aPP, XJ, XK, aPQ, aPR, XL, XM, XN, aPS, aPT int32
	var XO, qL, hQ, XP, aPU, aPV, aPW, XQ, aPX, aPY, aPZ, m8, aP0, aP1, aP2, aP3 int32
	var g7, aP4, aP5, m9, aP6, aP7, aP8, XR, aP9, aQa, XS, XT, XU, aQb, aQc, iv int32
	var aQd, XV, XW, XX, aQe, aQf, aQg, XY, XZ, X0, X1, X2, X3, X4, X5, X6 int32
	var aQh, aQi, lh, bb, X7, X8, X9, dN, om, Ya, Yb, fZ, qM, Yc, Yd, aQj int32
	var ez, aQk, aQl, Ye, Yf, aQm, aQn, Yg, Yh, Yi, aQo, aQp, Yj, qN, aQq, aQr int32
	var jv, aQs, Yk, aQt, aQu, aQv, Yl, Ym, Yn, Yo, Yp, Yq, Yr, Ys, aQw, aQx int32
	var li, b9, on, Yt, Yu, Yv, dO, Yw, Yx, f0, Yy, Yz, aQy, eA, aQz, aQA int32
	var YA, YB, aQB, aQC, YC, YD, YE, aQD, aQE, YF, qO, aQF, aQG, jw, aQH, YG int32
	var YH, aQI, aQJ, aQK, YI, YJ, YK, YL, YM, YN, YO, YP, aQL, aQM, lj, ca int32
	var YQ, YR, YS, dP, qP, YT, YU, fn, YV, YW, aQN, bc, YX, YY, YZ, aQO int32
	var aQP, Y0, Y1, aQQ, aQR, Y2, Y3, Y4, aQS, aQT, Y5, Y6, aQU, aQV, Y7, Y8 int32
	var Y9, aQW, aQX, Za, qQ, aQY, aQZ, jx, aQ0, Zb, aQ1, aQ2, aQ3, Zc, Zd, Ze int32
	var Zf, Zg, Zh, Zi, Zj, aQ4, aQ5, lk, cb, Zk, Zl, Zm, c3, Zn, Zo, fo int32
	var Zp, Zq, aQ6, bd, aQ7, aQ8, Zr, Zs, aQ9, aRa, Zt, Zu, Zv, aRb, aRc, Zw int32
	var Zx, aRd, aRe, Zy, Zz, ZA, aRf, aRg, ZB, qR, aRh, aRi, jy, aRj, ZC, aRk int32
	var aRl, aRm, ZD, ZE, ZF, ZG, ZH, ZI, ZJ, ZK, ZL, aRn, aRo, ll, be, ZM int32
	var ZN, ZO, dQ, oo, ZP, ZQ, f1, qS, ZR, ZS, aRp, eB, aRq, aRr, ZT, ZU int32
	var aRs, aRt, ZV, ZW, ZX, aRu, aRv, ZY, qT, aRw, aRx, jz, aRy, ZZ, aRz, aRA int32
	var aRB, Z0, Z1, Z2, Z3, Z4, Z5, Z6, Z7, aRC, aRD, lm, cc, op, Z8, Z9 int32
	var aaa, dR, aab, aac, f2, aad, aae, aRE, eC, aRF, aRG, aaf, aag, aRH, aRI, aah int32
	var aai, aaj, aRJ, aRK, aak, qU, aRL, aRM, jA, aRN, aal, aam, aRO, aRP, aRQ, aan int32
	var aao, aap, aaq, aar, aas, aat, aau, aRR, aRS, ln, cd, aav, aaw, aax, eD, qV int32
	var aay, aaz, f3, aaA, aaB, aRT, eE, aaC, aaD, aaE, aRU, aRV, aaF, aaG, aRW, aRX int32
	var aaH, aaI, aaJ, aRY, aRZ, aaK, qW, aR0, aR1, jB, aR2, aaL, aR3, aR4, aR5, aaM int32
	var aaN, aaO, aaP, aaQ, aaR, aaS, aaT, aR6, aR7, lo, ce, aaU, aaV, aaW, dS, aaX int32
	var aaY, f4, aaZ, aa0, aR8, eF, aR9, aSa, aa1, aa2, aSb, aSc, aa3, aa4, aa5, aSd int32
	var aSe, aa6, qX, aSf, aSg, jC, aSh, aa7, aSi, aSj, aSk, aa8, aa9, aba, abb, abc int32
	var abd, abe, abf, abg, aSl, aSm, lp, bf, abh, abi, abj, bg, oq, abk, abl, dT int32
	var qY, abm, abn, aSn, W, aSo, aSp, abo, abp, g8, aSq, aSr, abq, abr, abs, aSs int32
	var aSt, abt, abu, aSu, aSv, abv, abw, abx, aSw, aSx, aby, qZ, hR, abz, aSy, aSz int32
	var aSA, abA, aSB, aSC, aSD, na, aSE, aSF, aSG, aSH, g9, aSI, aSJ, nb, aSK, aSL int32
	var aSM, abB, aSN, aSO, abC, abD, abE, aSP, aSQ, iw, aSR, abF, abG, abH, aSS, aST int32
	var aSU, abI, abJ, abK, abL, abM, abN, abO, abP, abQ, aSV, aSW, lq, cf, q0, abR int32
	var abS, abT, cg, abU, abV, eG, abW, abX, aSX, Z, aSY, aSZ, abY, abZ, ab0, q1 int32
	var ha, aS0, aS1, ab1, ab2, ab3, aS2, aS3, ab4, ab5, aS4, aS5, ab6, ab7, ab8, aS6 int32
	var aS7, ab9, q2, hS, aca, aS8, aS9, aTa, acb, aTb, aTc, aTd, nc, aTe, aTf, aTg int32
	var aTh, hb, aTi, aTj, nd, aTk, aTl, aTm, acc, aTn, aTo, acd, ace, acf, aTp, aTq int32
	var ix, aTr, acg, ach, aci, aTs, aTt, aTu, acj, ack, acl, acm, acn, aco, acp, acq int32
	var aTv, aTw, lr, c4, acr, acs, act, f5, acu, acv, acw, hc, acx, acy, acz, aTx int32
	var c5, aTy, aTz, q3, q4, acA, acB, aTA, aTB, acC, acD, acE, aTC, aTD, acF, aTE int32
	var aTF, acG, acH, acI, aTG, aTH, acJ, aTI, aTJ, jD, aTK, acK, aTL, aTM, aTN, acL int32
	var acM, acN, acO, acP, acQ, acR, acS, acT, acU, acV, acW, aTO, aTP, ls, ch, acX int32
	var acY, acZ, am, ac0, ac1, ci, ac2, ac3, aTQ, Q, aTR, aTS, ac4, ac5, eH, ac6 int32
	var aTT, aTU, ac7, ac8, ac9, aTV, aTW, ada, aTX, aTY, adb, adc, add, aTZ, aT0, ade int32
	var hd, adf, aT1, aT2, aT3, adg, aT4, aT5, aT6, ne, aT7, aT8, aT9, aUa, he, aUb int32
	var aUc, nf, aUd, aUe, aUf, adh, aUg, aUh, adi, adj, adk, aUi, aUj, iy, aUk, adl int32
	var adm, adn, aUl, aUm, aUn, ado, adp, adq, adr, ads, adt, adu, adv, aUo, aUp, lt int32
	var cj, adw, adx, ady, f6, adz, adA, hT, adB, adC, adD, aUq, f7, adE, adF, aUr int32
	var aUs, adG, adH, aUt, aUu, adI, adJ, adK, aUv, aUw, adL, q5, aUx, aUy, jE, aUz int32
	var adM, aUA, aUB, aUC, adN, adO, adP, adQ, adR, adS, adT, adU, aUD, aUE, lu, bh int32
	var adV, adW, adX, adY, eI, adZ, ad0, ad1, ad2, ad3, ad4, hf, ad5, ad6, aUF, c6 int32
	var ad7, aUG, aUH, ad8, ad9, aUI, aUJ, aea, aeb, aec, aUK, aUL, aed, aee, aUM, aUN int32
	var aef, aeg, aeh, aUO, aUP, aei, q6, aUQ, aUR, jF, aUS, aej, aUT, aUU, aUV, aek int32
	var ael, aem, aen, aeo, aep, aeq, aer, aUW, aUX, lv, ck, aes, aet, aeu, dU, q7 int32
	var aev, aew, f8, q8, aex, aey, aUY, bi, aez, aUZ, aU0, aeA, aeB, aeC, aeD, aU1 int32
	var aU2, aeE, aeF, aeG, aU3, aU4, aeH, aU5, aU6, aeI, aeJ, aeK, aU7, aU8, aeL, aU9 int32
	var aVa, jG, aVb, aeM, aeN, aVc, aVd, aVe, aeO, aeP, aeQ, aeR, aeS, aeT, aeU, aeV int32
	var aVf, aVg, lw, cl, aeW, aeX, aeY, dV, aeZ, ae0, fp, ae1, ae2, aVh, bj, ae3 int32
	var aVi, aVj, ae4, ae5, aVk, aVl, ae6, ae7, ae8, aVm, aVn, ae9, afa, aVo, aVp, afb int32
	var afc, afd, aVq, aVr, afe, q9, aVs, aVt, jH, aVu, aff, aVv, aVw, aVx, afg, afh int32
	var afi, afj, afk, afl, afm, afn, aVy, aVz, lx, cm, afo, afp, afq, f9, afr, afs int32
	var hU, aft, afu, afv, aVA, ga, afw, afx, aVB, aVC, afy, afz, aVD, aVE, afA, afB int32
	var afC, aVF, aVG, afD, ra, aVH, aVI, jI, aVJ, afE, aVK, aVL, aVM, afF, afG, afH int32
	var afI, afJ, afK, afL, afM, aVN, aVO, ly, bk, afN, afO, afP, afQ, eJ, afR, afS int32
	var afT, afU, afV, afW, hg, afX, afY, aVP, c7, afZ, aVQ, aVR, af0, af1, aVS, aVT int32
	var af2, af3, af4, aVU, aVV, af5, af6, aVW, aVX, af7, af8, af9, aVY, aVZ, aga, rb int32
	var aV0, aV1, jJ, aV2, agb, aV3, aV4, aV5, agc, agd, age, agf, agg, agh, agi, agj int32
	var aV6, aV7, lz, cn, agk, agl, agm, dW, rc, agn, ago, gb, rd, agp, agq, aV8 int32
	var bl, agr, aV9, aWa, ags, agt, agu, agv, aWb, aWc, agw, agx, agy, aWd, aWe, agz int32
	var aWf, aWg, agA, agB, agC, aWh, aWi, agD, aWj, aWk, jK, aWl, agE, agF, aWm, aWn int32
	var aWo, agG, agH, agI, agJ, agK, agL, agM, agN, aWp, aWq, lA, co, agO, agP, agQ int32
	var eK, agR, agS, gc, agT, agU, aWr, eL, agV, aWs, aWt, agW, agX, aWu, aWv, agY int32
	var agZ, ag0, aWw, aWx, ag1, re, aWy, aWz, jL, aWA, ag2, aWB, aWC, aWD, ag3, ag4 int32
	var ag5, ag6, ag7, ag8, ag9, aha, aWE, aWF, lB, cp, ahb, ahc, ahd, gd, ahe, ahf int32
	var hV, ahg, ahh, ahi, aWG, ge, ahj, ahk, aWH, aWI, ahl, ahm, aWJ, aWK, ahn, aho int32
	var ahp, aWL, aWM, ahq, rf, aWN, aWO, jM, aWP, ahr, aWQ, aWR, aWS, ahs, aht, ahu int32
	var ahv, ahw, ahx, ahy, ahz, aWT, aWU, lC, bm, ahA, ahB, ahC, ahD, fq, ahE, ahF int32
	var ahG, ahH, ahI, ahJ, hW, ahK, ahL, aWV, gf, ahM, aWW, aWX, ahN, ahO, aWY, aWZ int32
	var ahP, ahQ, ahR, aW0, aW1, ahS, rg, aW2, aW3, jN, aW4, ahT, aW5, aW6, aW7, ahU int32
	var ahV, ahW, ahX, ahY, ahZ, ah0, ah1, aW8, aW9, lD, cq, ah2, ah3, ah4, eM, rh int32
	var ah5, ah6, hh, ri, ah7, ah8, aXa, eN, ah9, aXb, aXc, aia, aib, aXd, aXe, aic int32
	var aid, aie, aXf, aXg, aif, aXh, aXi, jO, aXj, aig, aXk, aXl, aXm, aih, aii, aij int32
	var aik, ail, aim, ain, aio, aXn, aXo, lE, cr, aip, aiq, air, eO, ais, ait, gg int32
	var aiu, aiv, aXp, eP, aXq, aXr, aiw, aix, aXs, aXt, aiy, aiz, aiA, aXu, aXv, aiB int32
	var aiC, aXw, aXx, jP, aiD, aXy, aiE, aXz, aXA, aXB, aiF, aiG, aiH, aiI, aiJ, aiK int32
	var aiL, aiM, aXC, aXD, lF, cs, aiN, aiO, aiP, gh, aiQ, aiR, hX, aiS, aiT, aiU int32
	var aXE, gi, aXF, aXG, aiV, aiW, aXH, aXI, aiX, aiY, aiZ, aXJ, aXK, ai0, ai1, aXL int32
	var aXM, jQ, ai2, aXN, ai3, aXO, aXP, aXQ, ai4, ai5, ai6, ai7, ai8, ai9, aja, ajb int32
	var aXR, aXS, lG, bn, ajc, ajd, aje, ajf, fr, ajg, ajh, hY, aji, ajj, aXT, gj int32
	var ajk, aXU, aXV, ajl, ajm, aXW, aXX, ajn, ajo, ajp, aXY, aXZ, ajq, ajr, aX0, aX1 int32
	var jR, ajs, aX2, ajt, aX3, aX4, aX5, aju, ajv, ajw, ajx, ajy, ajz, ajA, ajB, aX6 int32
	var aX7, lH, ct, ajC, ajD, ajE, eQ, rj, ajF, ajG, hi, rk, ajH, ajI, aX8, eR int32
	var ajJ, aX9, aYa, ajK, ajL, aYb, aYc, ajM, ajN, ajO, aYd, aYe, ajP, aYf, aYg, jS int32
	var aYh, ajQ, aYi, aYj, aYk, ajR, ajS, ajT, ajU, ajV, ajW, ajX, ajY, aYl, aYm, lI int32
	var cu, ajZ, aj0, aj1, eS, aj2, aj3, gk, aj4, aj5, aYn, eT, aYo, aYp, aj6, aj7 int32
	var aYq, aYr, aj8, aj9, aka, aYs, aYt, akb, akc, aYu, aYv, jT, akd, aYw, ake, aYx int32
	var aYy, aYz, akf, akg, akh, aki, akj, akk, akl, akm, aYA, aYB, lJ, cv, akn, ako int32
	var akp, gl, akq, akr, hZ, aks, akt, aku, aYC, gm, aYD, aYE, akv, akw, aYF, aYG int32
	var akx, aky, akz, aYH, aYI, akA, akB, aYJ, aYK, jU, akC, aYL, akD, aYM, aYN, aYO int32
	var akE, akF, akG, akH, akI, akJ, akK, akL, aYP, aYQ, lK, bo, akM, akN, akO, akP int32
	var fs, akQ, akR, h0, akS, akT, aYR, gn, akU, aYS, aYT, akV, akW, aYU, aYV, akX int32
	var akY, akZ, aYW, aYX, ak0, ak1, aYY, aYZ, jV, ak2, aY0, ak3, aY1, aY2, aY3, ak4 int32
	var ak5, ak6, ak7, ak8, ak9, ala, alb, aY4, aY5, lL, cw, alc, ald, ale, dX, rl int32
	var alf, alg, gp, rm, alh, ali, aY6, bp, alj, aY7, aY8, alk, all, aY9, aZa, alm int32
	var aln, alo, aZb, aZc, alp, aZd, aZe, alq, alr, als, aZf, aZg, alt, aZh, aZi, jW int32
	var aZj, alu, aZk, aZl, aZm, alv, alw, alx, aly, alz, alA, alB, alC, aZn, aZo, lM int32
	var cx, alD, alE, alF, dY, alG, alH, ft, alI, alJ, aZp, bq, aZq, aZr, alK, alL int32
	var aZs, aZt, alM, alN, alO, aZu, aZv, alP, alQ, aZw, aZx, alR, alS, alT, aZy, aZz int32
	var alU, alV, aZA, aZB, jX, alW, aZC, alX, aZD, aZE, aZF, alY, alZ, al0, al1, al2 int32
	var al3, al4, al5, aZG, aZH, lN, cy, al6, al7, al8, fu, al9, ama, hj, amb, amc int32
	var amd, aZI, c8, aZJ, aZK, ame, amf, aZL, aZM, amg, amh, ami, aZN, aZO, amj, amk int32
	var aZP, aZQ, aml, amm, amn, aZR, aZS, amo, amp, aZT, aZU, jY, amq, aZV, amr, aZW int32
	var aZX, aZY, ams, amt, amu, amv, amw, amx, amy, amz, aZZ, aZ0, lO, br, amA, amB int32
	var amC, amD, fv, amE, amF, h1, amG, amH, aZ1, gq, amI, aZ2, aZ3, amJ, amK, aZ4 int32
	var aZ5, amL, amM, amN, aZ6, aZ7, amO, amP, aZ8, aZ9, jZ, amQ, a0a, amR, a0b, a0c int32
	var a0d, amS, amT, amU, amV, amW, amX, amY, amZ, a0e, a0f, lP, cz, am0, am1, am2 int32
	var eU, rn, am3, am4, hk, ro, am5, am6, a0g, eV, am7, a0h, a0i, am8, am9, a0j int32
	var a0k, ana, anb, anc, a0l, a0m, and, a0n, a0o, j0, a0p, ane, a0q, a0r, a0s, anf int32
	var ang, anh, ani, anj, ank, anl, anm, a0t, a0u, lQ, cA, ann, ano, anp, dZ, anq int32
	var anr, fw, ans, ant, a0v, bs, a0w, a0x, anu, anv, a0y, a0z, anw, anx, anz, a0A int32
	var a0B, anA, anB, a0C, a0D, anC, anD, anE, a0E, a0F, anF, anG, a0G, a0H, j1, anH int32
	var a0I, anI, a0J, a0K, a0L, anJ, anK, anL, anM, anN, anO, anP, anQ, a0M, a0N, lR int32
	var cB, anR, anS, anT, c9, anU, anV, eW, anW, anX, anY, a0O, aa, a0P, a0Q, anZ int32
	var an0, gr, an1, a0R, a0S, an2, an3, an4, a0T, a0U, an5, a0V, a0W, an6, an7, an8 int32
	var a0X, a0Y, an9, gs, aoa, a0Z, a00, a01, aob, a02, a03, a04, aoc, a05, a06, a07 int32
	var aod, a08, a09, a1a, ng, a1b, a1c, a1d, a1e, hl, a1f, a1g, nh, a1h, a1i, a1j int32
	var aoe, a1k, a1l, aof, aog, aoh, a1m, a1n, iz, a1o, aoi, aoj, aok, a1p, a1q, a1r int32
	var aol, aom, aon, aoo, aop, aoq, aor, aos, lS, aot, a1s, a1t, a1u, or, aou, aov int32
	var aow, aox, aoy, aoz, aoA, aoB, aoC, aoD, aoE, aoF, aoG, aoH, aoI, rp, rq, aoJ int32
	var aoK, aoL, aoM, rr, rs, aoN, aoO, aoP, aoQ, aoR, aoS, aoT, rt, ru, aoU, aoV int32
	var aoW, aoX, rv, rw, aoY, aoZ, ao0, ao1, ao2, ao3, ao4, rx, ry, ao5, ao6, ao7 int32
	var ao8, rz, rA, ao9, apa, apb, apc, apd, ape, apf, rB, rC, rD, rE, apg, aph int32
	var api, rF, rG, rH, rI, apj, apk, apl, rJ, rK, rL, rM, apm, apn, apo, rN int32
	var rO, rP, app, apq, apr, aps, apt, rQ, rR, apu, rS, apv, ni, nj, nk, apw int32
	var os, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, apx, apy, apz, ot int32
	var ou, apA, r4, apB, r5, apC, apD, apE, ov, apF, apG, r6, apH, apI, apJ, apK int32
	var apL, r7, lT, lU, lV, lW, d0, d1, d2, d3, d4, apM, apN, apO, apP, apQ int32
	var apR, apS, r8, r9, apT, apU, sa, sb, sc, apV, apW, apX, apY, apZ, ap0, ap1 int32
	var ow, ox, oy, oz, oA, ap2, sd, ap3, ap4, se, sf, sg, sh, si, sj, ap5 int32
	var ap6, ap7, ap8, ap9, j2, j3, j4, aqa, sk, aqb, sl, oB, iA, iB, iC, iD int32
	var iE, aqc, sm, sn, so, sp, oC, sq, aqd, lX, lY, lZ, l1, l2, aqe, sr int32
	var ss, oD, st, fx, fy, fz, fA, fB, aqf, cC, cD, cE, aqg, aqh, iF, h2 int32
	var aqi, aqj, aqk, aql, aqm, aqn, aqo, aqp, aqq, aqr, aqs, aqt, aqu, aqv, nl, nm int32
	var nn, aqw, aqx, su, aqy, aqz, aqA, aqB, aqC, aqD, aqE, aqF, aqG, aqH, aqI, aqJ int32
	var aqK, iG, j5, gt, gu, aqL, aqM, aqN, aqO, aqP, aqQ, aqR, aqS, sv, aqT, aqU int32
	var aqV, sw, sx, sy, sz, no, np, nq, nr, ns, aqW, l3, l4, l5, l6, l7 int32
	var aqX, l8, l9, ma, mb, cF, cG, cH, cI, cJ, aqY, j6, j7, j8, j9, ka int32
	var aqZ, sA, sB, sC, sD, h3, h4, h5, h6, h7, aq0, aq1, aq2, sE, oE, oF int32
	var oG, oH, aq3, oI, aq4, da, db, dc, dd, aq5, aq6, aq7, aq8, aq9, de, df int32
	var dg, dh, gv, gw, gx, gy, gz, ara, mc, md, sF, sG, sH, arb, me, mf int32
	var mg, mh, mi, arc, j, k, i, l, n, o, p, ard, are, c, d, e int32
	var f, g, h, arf, arg, nt, nu, nv, nw, nx, t, u, v, w, x, arh int32
	var ari, ny, nz, nA, nB, nC, y, z, A, B, C, arj, ark, nD, nE, nF int32
	var nG, E, F, G, H, arl, arm, nH, nI, nJ, ab, ac, ad, sI, arn, aro int32
	var arp, a1v, a1w, a1x, sJ, sK, arq, arr, r, q, s, a1y, ars, a1z, a1A, sL int32
	var art, oJ, a1B, aru, arv, a1C, a1D, a1E, a1F, h8, a1G, a1H, arw, sM, sN int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = arG, atr, atS, at5, aui, aur, auE, auR, au2, avh, avw, avP, av8, aws, awA, awT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aw8, axn, axC, axR, ax6, ayp, ayN, ayO, ayW, azf, azy, azR, aAa, aAt, aAN, aAV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aBa, aBp, aBE, aBX, aBY, aB6, aCp, aCI, aC1, aDg, aDv, aDK, aDZ, aEe, aEt, aEI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aEX, aFr, aFs, aFA, aF1, aF2, aGa, aGB, aGC, aGK, aG3, aHu, aHv, aHD, aH4, aH5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aId, aIE, aIF, aIN, aJe, aJf, aJn, aJO, aJP, aJX, aKo, aKp, aKx, aKM, aLd, aLe
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aLm, aLF, aLG, aLO, aL7, aMq, aMJ, aM2, aNl, aNM, aNN, aNV, aOa, aOt, aOU, aOV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aO3, aPu, aPv, aPD, aP4, aP5, aQd, aQs, aQH, aQ0, aRj, aRy, aRN, aR2, aSh, aSI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aSJ, aSR, aTi, aTj, aTr, aTK, aUb, aUc, aUk, aUz, aUS, aVb, aVu, aVJ, aV2, aWl
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aWA, aWP, aW4, aXj, aXy, aXN, aX2, aYh, aYw, aYL, aY0, aZj, aZC, aZV, a0a, a0p
	_, _, _, _ = a0I, a1f, a1g, a1o
	arx = m.G0
	b = arx - 256
	m.G0 = b
	ary = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(ary)+uint32(_consts[0])))
	if sO == 0 {
		goto ov
	}
	if sO != l0 {
		goto ow
	}
	sM = 0
	sN = b
aX:
	m.G0 = sN + 256
	return sM
ov:
	sP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < sP {
		goto ox
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = sP + 1
ox:
	sQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[0]))) = l0
	nK = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[1]))) = nK
	oK = 0
	if nK != 0 {
		goto oy
	}
	r = oK
	q = b
	s = 1
c:
	a1y = m.G1
	ars = *(*int32)(unsafe.Add(a, uint32(a1y)+uint32(_consts[0])))
	if ars == 0 {
		goto oz
	}
	a1z = m.G1
	a1A = *(*int32)(unsafe.Add(a, uint32(a1z)+uint32(_consts[1])))
	if r^1|base.B2i32(a1A == 0) != 0 {
		oJ = ars
		goto oA
	}
	sL = m.G1
	Fn11354(m, sL+17916, s, sL+1743)
	a = m.M
	art = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[0])))
	if art == 0 {
		h8 = q
		goto r
	}
	oJ = art
oA:
	a1B = m.G1
	*(*int32)(unsafe.Add(a, uint32(a1B)+uint32(_consts[0]))) = 0
	aru = *(*int32)(unsafe.Add(a, uint32(oJ)))
	if 1073741823 < aru {
		h8 = q
		goto r
	}
	arv = aru + -1
	*(*int32)(unsafe.Add(a, uint32(oJ))) = arv
	if arv != 0 {
		h8 = q
		goto r
	}
	m.Env.X_Py_Dealloc(m, oJ)
	a = m.M
	h8 = q
r:
	a1G = m.G1
	a1H = *(*int32)(unsafe.Add(a, uint32(a1G)+uint32(_consts[0])))
	if a1H != 0 {
		goto oB
	}
	arw = -1
oC:
	sM = arw
	sN = h8
	goto aX
ow:
	arz = m.G1
	arA = m.G6
	arB = *(*int32)(unsafe.Add(a, uint32(arA)))
	m.Env.PyErr_SetString(m, arB, arz+118781)
	a = m.M
	sM = -1
	sN = b
	goto aX
oy:
	sR = *(*int32)(unsafe.Add(a, uint32(nK)))
	if 1073741823 < sR {
		goto oD
	}
	*(*int32)(unsafe.Add(a, uint32(nK))) = sR + 1
oD:
	sS = m.G1
	sT = m.Env.PyImport_AddModuleRef(m, sS+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[2]))) = sT
	if sT == 0 {
		r = oK
		q = b
		s = 1
		goto c
	}
	sU = m.G1
	sV = m.Env.PyImport_AddModuleRef(m, sU+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[3]))) = sV
	if sV == 0 {
		r = oK
		q = b
		s = 1
		goto c
	}
	sW = 0
	oL = m.G1
	arC = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[0])))
	arD = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[2])))
	arE = m.Env.PyObject_SetAttrString(m, arC, oL+95542, arD)
	a = m.M
	if !(sW <= arE) {
		r = sW
		q = b
		s = 1
		goto c
	}
	arF = m.G7
	oM = *(*int32)(unsafe.Add(a, uint32(arF)))
	if oM&-65536 == 51314688 {
		goto oE
	}
	sX = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(oM) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(oM)>>(uint(sX)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	oN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = oN + 17921
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = oN + 54148
	sY = b + 48
	arG = m.Env.PyOS_snprintf(m, sY, int32(200), oN+72410, b+sX)
	a = m.M
	sZ = 1
	oO = 0
	arH = m.Env.PyErr_WarnEx(m, oO, sY, sZ)
	a = m.M
	if arH < oO {
		r = oO
		q = b
		s = sZ
		goto c
	}
oE:
	s0 = 0
	arI = m.G1
	s1 = m.Env.PyTuple_New(m, s0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(arI)+uint32(_consts[4]))) = s1
	if s1 == 0 {
		r = s0
		q = b
		s = 1
		goto c
	}
	s2 = 0
	s3 = m.G1
	s4 = m.Env.PyBytes_FromStringAndSize(m, s3+124857, s2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[5]))) = s4
	if s4 == 0 {
		r = s2
		q = b
		s = 1
		goto c
	}
	s5 = 0
	s6 = m.G1
	s7 = m.Env.PyUnicode_FromStringAndSize(m, s6+124857, s5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[6]))) = s7
	if s7 == 0 {
		r = s5
		q = b
		s = 1
		goto c
	}
	oP = 0
	di = m.Env.PyBytes_FromStringAndSize(m, oP, int32(7778))
	a = m.M
	if di == oP {
		r = oP
		q = b
		s = 1
		goto c
	}
	mj = di + 16
	s8 = 0
	s9 = s8
	oQ = s8
oF:
	arJ = m.G1
	arK = int32(*(*uint8)(unsafe.Add(a, uint32(arJ+746656+oQ))))
	kb = s9
	nL = arK | 65280
	iH = oQ + 1
oG:
	if nL&1 == 0 {
		goto oH
	}
	arL = m.G1
	arM = int32(*(*uint8)(unsafe.Add(a, uint32(arL+746656+iH))))
	*(*uint8)(unsafe.Add(a, uint32(mj+kb))) = uint8(arM)
	ta = 1
	nN = kb + ta
	nO = iH + ta
oI:
	if 7778 <= uint32(nN) {
		goto oJ
	}
	if nL&512 == 0 {
		s9 = nN
		oQ = nO
		goto oF
	}
	kb = nN
	nL = int32(uint32(nL) >> 1)
	iH = nO
	goto oG
oJ:
	if nO != 3663 {
		goto oK
	}
	oV = 0
	oW = oV
	nP = oV
	oX = oV
oL:
	arQ = m.G1
	arR = int32(*(*uint8)(unsafe.Add(a, uint32(arQ+745120+nP))))
	te = arR & 127
	tf = 0
	nQ = m.Env.PyUnicode_DecodeUTF8(m, mj+oW, te, tf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nQ
	if nQ == tf {
		nR = nQ
		goto aY
	}
	if uint32(oX) < 143 {
		nR = nQ
		goto aY
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	arS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	nR = arS
aY:
	if nR != 0 {
		goto oM
	}
	tg = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < tg {
		goto Q
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = th
	if th != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
Q:
	r = 0
	q = b
	s = 1
	goto c
oH:
	tb = iH + 2
	arN = m.G1
	tc = arN + 746656 + iH
	td = int32(*(*int8)(unsafe.Add(a, uint32(tc))))
	oR = td & 255
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(tc+1))))
	if td <= -1 {
		goto oN
	}
	oS = tb
	nM = mk
	oT = oR
aZ:
	oU = nM + 3
	if oU == 0 {
		goto oO
	}
	base.MemoryCopy(m, mj+kb, mj+(kb-(oT+nM))+-3, oU)
oO:
	nN = oU + kb
	nO = oS
	goto oI
oN:
	if !(base.I32_extend8_s(mk) < 0) {
		oS = tb
		nM = mk & 31
		oT = mk<<2&384 + oR
		goto aZ
	}
	arO = m.G1
	arP = int32(*(*uint8)(unsafe.Add(a, uint32(arO+746656+iH+2))))
	oS = iH + 3
	nM = arP
	oT = mk<<7&16256 + oR
	goto aZ
oK:
	a1v = m.G1
	a1w = m.G6
	a1x = *(*int32)(unsafe.Add(a, uint32(a1w)))
	m.Env.PyErr_SetString(m, a1x, a1v+71391)
	a = m.M
	sJ = 0
	sK = 1
	arq = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < arq {
		r = sJ
		q = b
		s = sK
		goto c
	}
	arr = arq + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = arr
	if arr != 0 {
		r = sJ
		q = b
		s = sK
		goto c
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	r = sJ
	q = b
	s = sK
	goto c
oP:
	oY = ti
	nS = -80
oQ:
	tk = m.G1
	arU = int32(*(*uint8)(unsafe.Add(a, uint32(tk+746576+nS+80))))
	tl = arU & 63
	tm = m.Env.PyBytes_FromStringAndSize(m, mj+oY, tl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(tk+1057140+nS+1808))) = tm
	if tm != 0 {
		goto oR
	}
	oZ = 0
	o0 = 1
	tn = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < tn {
		r = oZ
		q = b
		s = o0
		goto c
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = to
	if to != 0 {
		r = oZ
		q = b
		s = o0
		goto c
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	r = oZ
	q = b
	s = o0
	goto c
oM:
	arT = m.G1
	*(*int32)(unsafe.Add(a, uint32(arT+1057140+nP+272))) = nR
	ti = oW + te
	tj = oX + 1
	if tj != 364 {
		oW = ti
		nP = nP + 4
		oX = tj
		goto oL
	}
	goto oP
oS:
	tq = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < tq {
		goto a0
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = tr
	if tr != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
a0:
	o1 = 272
oT:
	arV = m.G1
	arW = *(*int32)(unsafe.Add(a, uint32(arV+1057140+o1)))
	arX = m.Env.PyObject_Hash(m, arW)
	a = m.M
	if arX == -1 {
		goto Q
	}
	ts = o1 + 4
	if ts != 1808 {
		o1 = ts
		goto oT
	}
	arY = m.Env.PyErr_Occurred(m)
	a = m.M
	if arY != 0 {
		goto m
	}
	arZ = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = arZ
	tt = 1
	ml = m.Env.PyTuple_Pack(m, tt, b)
	a = m.M
	if ml == 0 {
		goto oU
	}
	tu = m.G1
	tv = Fn11338(m, 0, tu+934304, ml)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[7]))) = tv
	tw = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 1073741823 < tw {
		ty = tv
		goto oV
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(ml))) = tx
	if tx != 0 {
		goto oW
	}
	m.Env.X_Py_Dealloc(m, ml)
	a = m.M
oW:
	ar0 = m.G1
	ar1 = *(*int32)(unsafe.Add(a, uint32(ar0)+uint32(_consts[7])))
	ty = ar1
oV:
	if ty != 0 {
		goto a1
	}
oU:
	ar2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar2 == 0 {
		goto a1
	}
	r = 1
	q = b
	s = tt
	goto c
oR:
	tp = nS + 4
	if tp != 0 {
		oY = oY + tl
		nS = tp
		goto oQ
	}
	goto oS
m:
	arp = 1
	r = arp
	q = b
	s = arp
	goto c
a1:
	ar3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar3 != 0 {
		goto m
	}
	o2 = m.G1
	ar4 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[7])))
	tz = Fn11338(m, ar4, o2+934392, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[8]))) = tz
	if tz != 0 {
		goto oX
	}
	ar5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar5 != 0 {
		goto m
	}
oX:
	ar6 = m.G1
	ar7 = *(*int32)(unsafe.Add(a, uint32(ar6)+uint32(_consts[9])))
	if ar7 == 0 {
		goto oY
	}
	o3 = m.G1
	ar8 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[0])))
	ar9 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[10])))
	asa = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[11])))
	asb = m.Env.PyObject_SetAttr(m, ar8, ar9, asa)
	a = m.M
	if asb < 0 {
		goto m
	}
oY:
	o4 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if o4 == 0 {
		goto m
	}
	asc = m.G1
	asd = m.Env.PyDict_GetItemString(m, o4, asc+17921)
	a = m.M
	if asd != 0 {
		goto oZ
	}
	tA = m.G1
	ase = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[0])))
	asf = m.Env.PyDict_SetItemString(m, o4, tA+17921, ase)
	a = m.M
	if asf < 0 {
		goto m
	}
oZ:
	asg = Fn11339(m)
	a = m.M
	if asg < 0 {
		goto m
	}
	ash = Fn11340(m)
	a = m.M
	if ash < 0 {
		goto m
	}
	asi = Fn11341(m)
	a = m.M
	if asi < 0 {
		goto m
	}
	asj = Fn11342(m)
	a = m.M
	if asj < 0 {
		goto m
	}
	ask = Fn11343(m)
	a = m.M
	if ask < 0 {
		goto m
	}
	asl = Fn11344(m)
	a = m.M
	if asl < 0 {
		goto m
	}
	tB = m.G1
	asm = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = asm
	tC = 1
	asn = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[13])))
	iI = Fn11345(m, asn, b+48, tC)
	a = m.M
	if iI == 0 {
		r = 1
		q = b
		s = tC
		goto c
	}
	tD = 1
	aso = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(aso)+uint32(_consts[12])))
	kc = Fn11346(m, iI, tE)
	a = m.M
	if kc == 0 {
		mc = iI
		md = tD
		goto x
	}
	asp = m.G1
	asq = *(*int32)(unsafe.Add(a, uint32(asp)+uint32(_consts[1])))
	asr = m.Env.PyDict_SetItem(m, asq, tE, kc)
	a = m.M
	if asr < 0 {
		aq7 = kc
		aq8 = iI
		aq9 = tD
		goto a2
	}
	tF = *(*int32)(unsafe.Add(a, uint32(kc)))
	if 1073741823 < tF {
		goto a3
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(kc))) = tG
	if tG != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, kc)
	a = m.M
a3:
	tH = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < tH {
		goto a4
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = tI
	if tI != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
a4:
	tJ = m.G1
	ass = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ass
	o5 = 1
	ast = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[15])))
	iJ = Fn11345(m, ast, b+48, o5)
	a = m.M
	if iJ != 0 {
		goto o0
	}
	r = o5
	q = b
	s = 2
	goto c
o1:
	r = 1
	q = nH
	s = nI
	goto c
g:
	sI = 1
	arn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < arn {
		r = sI
		q = ab
		s = ac
		goto c
	}
	aro = arn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aro
	if aro != 0 {
		r = sI
		q = ab
		s = ac
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	r = sI
	q = ab
	s = ac
	goto c
G:
	if nJ == 0 {
		goto o1
	}
	ab = nH
	ac = nI
	ad = nJ
	goto g
f:
	arl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < arl {
		nH = F
		nI = G
		nJ = H
		goto G
	}
	arm = arl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = arm
	if arm != 0 {
		nH = F
		nI = G
		nJ = H
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	nH = F
	nI = G
	nJ = H
	goto G
H:
	if nD == 0 {
		nH = nE
		nI = nF
		nJ = nG
		goto G
	}
	E = nD
	F = nE
	G = nF
	H = nG
	goto f
e:
	arj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < arj {
		nD = y
		nE = z
		nF = A
		nG = C
		goto H
	}
	ark = arj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ark
	if ark != 0 {
		nD = y
		nE = z
		nF = A
		nG = C
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	nD = y
	nE = z
	nF = A
	nG = C
	goto H
I:
	if nB == 0 {
		nD = ny
		nE = nz
		nF = nA
		nG = nC
		goto H
	}
	y = ny
	z = nz
	A = nA
	B = nB
	C = nC
	goto e
d:
	arh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < arh {
		ny = t
		nz = b
		nA = u
		nB = w
		nC = x
		goto I
	}
	ari = arh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ari
	if ari != 0 {
		ny = t
		nz = b
		nA = u
		nB = w
		nC = x
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ny = t
	nz = b
	nA = u
	nB = w
	nC = x
	goto I
J:
	if nv == 0 {
		ny = nt
		nz = b
		nA = nu
		nB = nw
		nC = nx
		goto I
	}
	t = nt
	u = nu
	v = nv
	w = nw
	x = nx
	goto d
a:
	arf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < arf {
		nt = c
		nu = e
		nv = f
		nw = g
		nx = h
		goto J
	}
	arg = arf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = arg
	if arg != 0 {
		nt = c
		nu = e
		nv = f
		nw = g
		nx = h
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	nt = c
	nu = e
	nv = f
	nw = g
	nx = h
	goto J
b:
	ard = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ard {
		goto a5
	}
	are = ard + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = are
	if are != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a5:
	if k == 0 {
		nt = j
		nu = l
		nv = n
		nw = o
		nx = p
		goto J
	}
	c = j
	d = k
	e = l
	f = n
	g = o
	h = p
	goto a
y:
	arc = 0
	j = me
	k = arc
	i = mf
	l = mg
	n = arc
	o = mh
	p = mi
	goto b
R:
	arb = 0
	me = arb
	mf = sF
	mg = sG
	mh = arb
	mi = sH
	goto y
x:
	sF = mc
	sG = md
	sH = 0
	goto R
o:
	ara = 0
	j = gv
	k = gw
	i = gx
	l = gy
	n = ara
	o = ara
	p = gz
	goto b
j:
	gv = 0
	gw = de
	gx = df
	gy = dg
	gz = dh
	goto o
a2:
	de = aq7
	df = aq8
	dg = aq9
	dh = 0
	goto j
o0:
	tK = 2
	asu = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(asu)+uint32(_consts[14])))
	kd = Fn11346(m, iJ, tL)
	a = m.M
	if kd == 0 {
		mc = iJ
		md = tK
		goto x
	}
	asv = m.G1
	asw = *(*int32)(unsafe.Add(a, uint32(asv)+uint32(_consts[1])))
	asx = m.Env.PyDict_SetItem(m, asw, tL, kd)
	a = m.M
	if asx < 0 {
		aq7 = kd
		aq8 = iJ
		aq9 = tK
		goto a2
	}
	tM = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < tM {
		goto a6
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(kd))) = tN
	if tN != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, kd)
	a = m.M
a6:
	tO = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < tO {
		goto a7
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = tP
	if tP != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
a7:
	hm = m.G1
	asy = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = asy
	asz = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = asz
	asA = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = asA
	asB = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = asB
	asC = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = asC
	asD = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = asD
	asE = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = asE
	asF = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = asF
	asG = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[24])))
	ke = Fn11345(m, asG, b+48, 8)
	a = m.M
	if ke == 0 {
		r = o5
		q = b
		s = 3
		goto c
	}
	h9 = m.G1
	asH = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = asH
	asI = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = asI
	asJ = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = asJ
	asK = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = asK
	asL = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = asL
	asM = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = asM
	asN = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = asN
	asO = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = asO
	o6 = 0
o2:
	tQ = *(*int32)(unsafe.Add(a, uint32(b+48+o6)))
	kf = Fn11346(m, ke, tQ)
	a = m.M
	if kf == 0 {
		goto a8
	}
	asP = m.G1
	asQ = *(*int32)(unsafe.Add(a, uint32(asP)+uint32(_consts[1])))
	asR = m.Env.PyDict_SetItem(m, asQ, tQ, kf)
	a = m.M
	if asR < 0 {
		goto a8
	}
	tR = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < tR {
		goto a9
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = tS
	if tS != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, kf)
	a = m.M
a9:
	tT = o6 + 4
	if tT != 32 {
		o6 = tT
		goto o2
	}
	tU = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < tU {
		goto ba
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(ke))) = tV
	if tV != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ke)
	a = m.M
ba:
	tW = m.G1
	asS = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = asS
	ia = 1
	asT = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[26])))
	iK = Fn11345(m, asT, b+48, ia)
	a = m.M
	if iK != 0 {
		goto o3
	}
	r = ia
	q = b
	s = 5
	goto c
bb:
	t6 = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < t6 {
		goto bc
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = t7
	if t7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
bc:
	if t5 == 0 {
		goto K
	}
	t8 = m.G1
	as4 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as4
	as5 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[26])))
	iL = Fn11345(m, as5, b+48, 1)
	a = m.M
	if iL != 0 {
		goto o4
	}
	r = 1
	q = b
	s = 8
	goto c
a8:
	de = kf
	df = ke
	dg = 3
	dh = 0
	goto j
o3:
	tX = 5
	asU = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(asU)+uint32(_consts[25])))
	kg = Fn11346(m, iK, tY)
	a = m.M
	if kg == 0 {
		mc = iK
		md = tX
		goto x
	}
	asV = m.G1
	asW = *(*int32)(unsafe.Add(a, uint32(asV)+uint32(_consts[1])))
	asX = m.Env.PyDict_SetItem(m, asW, tY, kg)
	a = m.M
	if !(0 <= asX) {
		nT = 0
		j = nT
		k = kg
		i = iK
		l = tX
		n = nT
		o = nT
		p = nT
		goto b
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < tZ {
		goto bd
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(kg))) = t0
	if t0 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
bd:
	t1 = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < t1 {
		goto be
	}
	t2 = t1 + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = t2
	if t2 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
be:
	asY = m.G1
	asZ = *(*int32)(unsafe.Add(a, uint32(asY)+uint32(_consts[16])))
	gA = Fn11347(m, asZ)
	a = m.M
	if gA == 0 {
		r = ia
		q = b
		s = 7
		goto c
	}
	as0 = m.G18
	if gA == as0 {
		goto bf
	}
	as1 = m.G17
	if gA == as1 {
		goto bf
	}
	as2 = m.G5
	if gA != as2 {
		goto o5
	}
bf:
	as3 = m.G18
	t5 = base.B2i32(gA == as3)
	goto bb
o5:
	t3 = 0
	t4 = m.Env.PyObject_IsTrue(m, gA)
	a = m.M
	if t3 <= t4 {
		t5 = t4
		goto bb
	}
	sF = gA
	sG = 7
	sH = t3
	goto R
K:
	o7 = m.G1
	ata = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[1])))
	atb = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[28])))
	atc = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[29])))
	atd = m.Env.PyDict_SetItem(m, ata, atb, atc)
	a = m.M
	if 0 <= atd {
		goto o6
	}
	r = ia
	q = b
	s = 11
	goto c
o4:
	t9 = 8
	as6 = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(as6)+uint32(_consts[27])))
	kh = Fn11346(m, iL, ua)
	a = m.M
	if kh == 0 {
		mc = iL
		md = t9
		goto x
	}
	as7 = m.G1
	as8 = *(*int32)(unsafe.Add(a, uint32(as7)+uint32(_consts[1])))
	as9 = m.Env.PyDict_SetItem(m, as8, ua, kh)
	a = m.M
	if !(0 <= as9) {
		nU = 0
		j = nU
		k = kh
		i = iL
		l = t9
		n = nU
		o = nU
		p = nU
		goto b
	}
	ub = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < ub {
		goto bg
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(kh))) = uc
	if uc != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, kh)
	a = m.M
bg:
	ud = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < ud {
		goto K
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = ue
	if ue != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
	goto K
o6:
	eX = m.Env.PyDict_New(m)
	a = m.M
	if eX == 0 {
		r = ia
		q = b
		s = 108
		goto c
	}
	uf = 0
	ug = m.G1
	ate = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[30])))
	atf = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[31])))
	atg = m.Env.PyDict_SetItem(m, eX, ate, atf)
	a = m.M
	if atg < uf {
		aq6 = uf
		goto bh
	}
	uh = 0
	ui = m.G1
	ath = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[32])))
	ati = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[33])))
	atj = m.Env.PyDict_SetItem(m, eX, ath, ati)
	a = m.M
	if atj < uh {
		aq6 = uh
		goto bh
	}
	uj = m.G1
	atk = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[34])))
	atl = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[35])))
	atm = m.Env.PyDict_SetItem(m, eX, atk, atl)
	a = m.M
	if 0 <= atm {
		goto o7
	}
	mc = eX
	md = 108
	goto x
bh:
	de = aq6
	df = eX
	dg = 108
	dh = 0
	goto j
o7:
	mm = m.G1
	atn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[36])))
	ato = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[37])))
	atp = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[1])))
	atq = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[38])))
	ib = Fn11348(m, mm+933872, atn, ato, atp, atq)
	a = m.M
	if ib == 0 {
		sF = eX
		sG = 108
		sH = 0
		goto R
	}
	atr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ib)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ib)+76)) = eX
	mn = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < mn {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = mn + 1
	if mn == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = mn
	if mn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
S:
	uk = 0
	ul = m.G1
	ats = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[1])))
	att = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[36])))
	atu = m.Env.PyDict_SetItem(m, ats, att, ib)
	a = m.M
	if uk <= atu {
		goto o8
	}
	da = ib
	db = 108
	dc = uk
	dd = 0
k:
	aq5 = 0
	c = aq5
	d = da
	e = db
	f = dc
	g = dd
	h = aq5
	goto a
bi:
	de = D
	df = gB
	dg = 119
	dh = 0
	goto j
bj:
	de = D
	df = gC
	dg = 123
	dh = 0
	goto j
o8:
	um = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < um {
		goto bk
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = un
	if un != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
bk:
	uo = 0
	o8 = m.G1
	atv = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[4])))
	up = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[39])))
	atw = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[37])))
	D = Fn11349(m, uo, atv, up, up, atw)
	a = m.M
	if D == 0 {
		r = ia
		q = b
		s = 119
		goto c
	}
	gB = m.Env.PyDict_New(m)
	a = m.M
	if gB == 0 {
		da = D
		db = 119
		dc = uo
		dd = 0
		goto k
	}
	uq = m.G1
	atx = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[40])))
	aty = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[41])))
	atz = m.Env.PyDict_SetItem(m, gB, atx, aty)
	a = m.M
	if atz < 0 {
		goto bi
	}
	ur = m.G1
	atA = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[42])))
	atB = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[41])))
	atC = m.Env.PyDict_SetItem(m, gB, atA, atB)
	a = m.M
	if atC < 0 {
		goto bi
	}
	atD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	atE = m.G16
	atF = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(atF)+uint32(_consts[43])))
	if atD != atE {
		goto o9
	}
	atG = m.Env.PyDict_SetItem(m, D, us, gB)
	a = m.M
	ut = atG
pa:
	if 0 <= ut {
		goto pb
	}
	de = D
	df = gB
	dg = 119
	dh = 0
	goto j
o9:
	atH = m.Env.PyObject_SetItem(m, D, us, gB)
	a = m.M
	ut = atH
	goto pa
pb:
	uu = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < uu {
		goto bl
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = uv
	if uv != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
bl:
	gC = m.Env.PyDict_New(m)
	a = m.M
	if gC != 0 {
		goto pc
	}
	oI = 123
T:
	aq4 = 0
	da = D
	db = oI
	dc = aq4
	dd = aq4
	goto k
pc:
	uw = m.G1
	atI = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[32])))
	atJ = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[17])))
	atK = m.Env.PyDict_SetItem(m, gC, atI, atJ)
	a = m.M
	if atK < 0 {
		goto bj
	}
	ux = m.G1
	atL = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[34])))
	atM = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[44])))
	atN = m.Env.PyDict_SetItem(m, gC, atL, atM)
	a = m.M
	if atN < 0 {
		goto bj
	}
	mo = m.G1
	atO = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[45])))
	atP = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[37])))
	atQ = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[1])))
	atR = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[46])))
	hn = Fn11348(m, mo+933888, atO, atP, atQ, atR)
	a = m.M
	if hn == 0 {
		de = D
		df = gC
		dg = 123
		dh = 0
		goto j
	}
	atS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hn)+76)) = gC
	mp = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < mp {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(gC))) = mp + 1
	if mp == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(gC))) = mp
	if mp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
U:
	atT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	atU = m.G16
	atV = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(atV)+uint32(_consts[47])))
	if atT != atU {
		goto pd
	}
	atW = m.Env.PyDict_SetItem(m, D, uy, hn)
	a = m.M
	uz = atW
pe:
	uA = 0
	if uA <= uz {
		goto pf
	}
	da = D
	db = 123
	dc = hn
	dd = uA
	goto k
pd:
	atX = m.Env.PyObject_SetItem(m, D, uy, hn)
	a = m.M
	uz = atX
	goto pe
pf:
	uB = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < uB {
		goto bm
	}
	uC = uB + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = uC
	if uC != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
bm:
	uD = 126
	ic = m.Env.PyDict_New(m)
	a = m.M
	if ic == 0 {
		oI = uD
		goto T
	}
	uE = m.G1
	atY = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[34])))
	atZ = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[41])))
	at0 = m.Env.PyDict_SetItem(m, ic, atY, atZ)
	a = m.M
	if at0 < 0 {
		goto bn
	}
	mq = m.G1
	at1 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[48])))
	at2 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[37])))
	at3 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[1])))
	at4 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[49])))
	ho = Fn11348(m, mq+933904, at1, at2, at3, at4)
	a = m.M
	if ho == 0 {
		goto bn
	}
	at5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ho)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ho)+76)) = ic
	mr = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < mr {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ic))) = mr + 1
	if mr == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ic))) = mr
	if mr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
V:
	at6 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	at7 = m.G16
	at8 = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(at8)+uint32(_consts[50])))
	if at6 != at7 {
		goto pg
	}
	at9 = m.Env.PyDict_SetItem(m, D, uF, ho)
	a = m.M
	uG = at9
ph:
	uH = 0
	if uH <= uG {
		goto pi
	}
	de = D
	df = ho
	dg = 126
	dh = uH
	goto j
L:
	aq3 = 0
	c = aq3
	d = oE
	e = oF
	f = oG
	g = oH
	h = aq3
	goto a
bn:
	oE = D
	oF = uD
	oG = ic
	oH = 0
	goto L
pg:
	aua = m.Env.PyObject_SetItem(m, D, uF, ho)
	a = m.M
	uG = aua
	goto ph
pi:
	uI = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < uI {
		goto bo
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = uJ
	if uJ != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
bo:
	hp = m.Env.PyDict_New(m)
	a = m.M
	if hp == 0 {
		oI = 129
		goto T
	}
	uK = m.G1
	aub = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[34])))
	auc = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[51])))
	aud = m.Env.PyDict_SetItem(m, hp, aub, auc)
	a = m.M
	if !(0 <= aud) {
		de = D
		df = hp
		dg = 129
		dh = 0
		goto j
	}
	ms = m.G1
	aue = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[52])))
	auf = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[37])))
	aug = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[1])))
	auh = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[53])))
	hq = Fn11348(m, ms+933920, aue, auf, aug, auh)
	a = m.M
	if hq == 0 {
		de = D
		df = hp
		dg = 129
		dh = 0
		goto j
	}
	aui = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hq)+76)) = hp
	mt = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < mt {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(hp))) = mt + 1
	if mt == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(hp))) = mt
	if mt != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
W:
	auj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	auk = m.G16
	aul = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(aul)+uint32(_consts[54])))
	if auj != auk {
		goto pj
	}
	aum = m.Env.PyDict_SetItem(m, D, uL, hq)
	a = m.M
	uM = aum
pk:
	uN = 0
	if uN <= uM {
		goto pl
	}
	da = D
	db = 129
	dc = hq
	dd = uN
	goto k
pj:
	aun = m.Env.PyObject_SetItem(m, D, uL, hq)
	a = m.M
	uM = aun
	goto pk
pl:
	uO = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < uO {
		goto bp
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = uP
	if uP != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
bp:
	uQ = m.G1
	auo = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[4])))
	aup = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[39])))
	uR = 119
	auq = m.G8
	iM = Fn11350(m, auq, aup, auo, D)
	a = m.M
	if iM == 0 {
		oI = uR
		goto T
	}
	aur = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iM)
	a = m.M
	uS = m.G1
	aus = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[1])))
	aut = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[39])))
	auu = m.Env.PyDict_SetItem(m, aus, aut, iM)
	a = m.M
	if !(0 <= auu) {
		oE = D
		oF = uR
		oG = iM
		oH = 0
		goto L
	}
	uT = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < uT {
		goto bq
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(iM))) = uU
	if uU != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, iM)
	a = m.M
bq:
	uV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < uV {
		goto br
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = uW
	if uW != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
br:
	auv = m.G1
	auw = *(*int32)(unsafe.Add(a, uint32(auv)+uint32(_consts[39])))
	ki = Fn11347(m, auw)
	a = m.M
	if ki == 0 {
		r = ia
		q = b
		s = 133
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ki
	aux = m.G15
	auy = *(*int32)(unsafe.Add(a, uint32(aux)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = auy
	as = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if as != 0 {
		goto pm
	}
	aq1 = ki
	aq2 = 0
pn:
	sE = 0
	c = sE
	d = aq1
	e = 133
	f = aq2
	g = sE
	h = sE
	goto a
pm:
	uX = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < uX {
		goto bs
	}
	uY = uX + -1
	*(*int32)(unsafe.Add(a, uint32(ki))) = uY
	if uY != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ki)
	a = m.M
bs:
	uZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < uZ {
		goto po
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = uZ + 1
po:
	d5 = Fn11351(m, as)
	a = m.M
	if d5 == 0 {
		aq1 = as
		aq2 = as
		goto pn
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < u0 {
		goto bt
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = u1
	if u1 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bt:
	mu = 133
	gD = Fn11352(m, d5)
	a = m.M
	if gD == 0 {
		nV = 0
		j = nV
		k = nV
		i = d5
		l = mu
		n = as
		o = nV
		p = nV
		goto b
	}
	u2 = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[55])))
	auz = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[37])))
	hr = Fn11349(m, gD, d5, u3, u3, auz)
	a = m.M
	if hr == 0 {
		o9 = 0
		j = o9
		k = gD
		i = d5
		l = mu
		n = as
		o = o9
		p = o9
		goto b
	}
	if d5 == as {
		goto pp
	}
	auA = m.G1
	auB = m.Env.PyDict_SetItemString(m, hr, auA+96495, as)
	a = m.M
	if !(0 <= auB) {
		u4 = 0
		j = u4
		k = gD
		i = d5
		l = mu
		n = as
		o = hr
		p = u4
		goto b
	}
pp:
	u5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < u5 {
		goto bu
	}
	u6 = u5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = u6
	if u6 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bu:
	auC = m.G1
	auD = *(*int32)(unsafe.Add(a, uint32(auC)+uint32(_consts[55])))
	iN = Fn11350(m, gD, auD, d5, hr)
	a = m.M
	if iN == 0 {
		sA = gD
		sB = d5
		sC = mu
		sD = hr
		goto X
	}
	auE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iN)
	a = m.M
	u7 = m.G1
	auF = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[1])))
	auG = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[55])))
	auH = m.Env.PyDict_SetItem(m, auF, auG, iN)
	a = m.M
	if 0 <= auH {
		goto pq
	}
	u8 = 0
	j = u8
	k = gD
	i = d5
	l = mu
	n = iN
	o = hr
	p = u8
	goto b
q:
	aq0 = 0
	j = aq0
	k = h3
	i = h4
	l = h5
	n = aq0
	o = h6
	p = h7
	goto b
X:
	h3 = sA
	h4 = sB
	h5 = sC
	h6 = sD
	h7 = 0
	goto q
pq:
	u9 = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < u9 {
		goto bv
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = va
	if va != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
bv:
	vb = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < vb {
		goto bw
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = vc
	if vc != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
bw:
	vd = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < vd {
		goto bx
	}
	ve = vd + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = ve
	if ve != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
bx:
	vf = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < vf {
		goto by
	}
	vg = vf + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = vg
	if vg != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
by:
	auI = m.G1
	auJ = *(*int32)(unsafe.Add(a, uint32(auI)+uint32(_consts[39])))
	kj = Fn11347(m, auJ)
	a = m.M
	if kj == 0 {
		r = ia
		q = b
		s = 137
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kj
	auK = m.G9
	auL = *(*int32)(unsafe.Add(a, uint32(auK)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = auL
	at = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if at == 0 {
		mc = kj
		md = 137
		goto x
	}
	vh = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741823 < vh {
		goto bz
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(kj))) = vi
	if vi != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, kj)
	a = m.M
bz:
	vj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < vj {
		goto pr
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = vj + 1
pr:
	d6 = Fn11351(m, at)
	a = m.M
	if d6 == 0 {
		nW = 0
		j = nW
		k = at
		i = at
		l = 137
		n = nW
		o = nW
		p = nW
		goto b
	}
	vk = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < vk {
		goto bA
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = vl
	if vl != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bA:
	gE = Fn11352(m, d6)
	a = m.M
	if gE == 0 {
		da = at
		db = 137
		dc = 0
		dd = d6
		goto k
	}
	nX = 137
	vm = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[56])))
	auM = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[37])))
	hs = Fn11349(m, gE, d6, vn, vn, auM)
	a = m.M
	if hs == 0 {
		sA = at
		sB = gE
		sC = nX
		sD = d6
		goto X
	}
	if d6 == at {
		goto ps
	}
	auN = m.G1
	auO = m.Env.PyDict_SetItemString(m, hs, auN+96495, at)
	a = m.M
	if auO < 0 {
		j6 = at
		j7 = gE
		j8 = nX
		j9 = hs
		ka = d6
		goto u
	}
ps:
	vo = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < vo {
		goto bB
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = vp
	if vp != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bB:
	auP = m.G1
	auQ = *(*int32)(unsafe.Add(a, uint32(auP)+uint32(_consts[56])))
	iO = Fn11350(m, gE, auQ, d6, hs)
	a = m.M
	if iO == 0 {
		l8 = gE
		l9 = nX
		ma = hs
		mb = d6
		goto z
	}
	auR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iO)
	a = m.M
	vq = m.G1
	auS = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[1])))
	auT = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[56])))
	auU = m.Env.PyDict_SetItem(m, auS, auT, iO)
	a = m.M
	if auU < 0 {
		l3 = iO
		l4 = gE
		l5 = nX
		l6 = hs
		l7 = d6
		goto A
	}
	vr = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < vr {
		goto bC
	}
	vs = vr + -1
	*(*int32)(unsafe.Add(a, uint32(iO))) = vs
	if vs != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, iO)
	a = m.M
bC:
	vt = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < vt {
		goto bD
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = vu
	if vu != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
bD:
	vv = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < vv {
		goto bE
	}
	vw = vv + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = vw
	if vw != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
bE:
	vx = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < vx {
		goto bF
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = vy
	if vy != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
bF:
	auV = m.G6
	auW = *(*int32)(unsafe.Add(a, uint32(auV)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = auW
	pa = 1
	au = m.Env.PyTuple_FromArray(m, b+48, pa)
	a = m.M
	if au != 0 {
		goto pt
	}
	r = pa
	q = b
	s = 141
	goto c
u:
	aqZ = 0
	j = aqZ
	k = j6
	i = j7
	l = j8
	n = j9
	o = ka
	p = aqZ
	goto b
h:
	aqY = 0
	j = aqY
	k = aqY
	i = cF
	l = cG
	n = cH
	o = cI
	p = cJ
	goto b
z:
	cF = l8
	cG = l9
	cH = ma
	cI = mb
	cJ = 0
	goto h
A:
	aqX = 0
	j = aqX
	k = l3
	i = l4
	l = l5
	n = l6
	o = l7
	p = aqX
	goto b
pt:
	vz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < vz {
		goto pu
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = vz + 1
pu:
	d7 = Fn11351(m, au)
	a = m.M
	if d7 == 0 {
		nY = 0
		j = nY
		k = nY
		i = au
		l = 141
		n = nY
		o = au
		p = nY
		goto b
	}
	vA = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < vA {
		goto bG
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = vB
	if vB != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bG:
	gF = Fn11352(m, d7)
	a = m.M
	if gF == 0 {
		vC = 0
		t = vC
		u = 141
		v = d7
		w = au
		x = vC
		goto d
	}
	nZ = 141
	vD = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[57])))
	auX = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[37])))
	ht = Fn11349(m, gF, d7, vE, vE, auX)
	a = m.M
	if ht == 0 {
		l8 = gF
		l9 = nZ
		ma = d7
		mb = au
		goto z
	}
	if d7 == au {
		goto pv
	}
	auY = m.G1
	auZ = m.Env.PyDict_SetItemString(m, ht, auY+96495, au)
	a = m.M
	if auZ < 0 {
		j6 = ht
		j7 = gF
		j8 = nZ
		j9 = d7
		ka = au
		goto u
	}
pv:
	vF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < vF {
		goto bH
	}
	vG = vF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = vG
	if vG != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bH:
	au0 = m.G1
	au1 = *(*int32)(unsafe.Add(a, uint32(au0)+uint32(_consts[57])))
	iP = Fn11350(m, gF, au1, d7, ht)
	a = m.M
	if iP == 0 {
		sw = ht
		sx = gF
		sy = nZ
		sz = d7
		goto Y
	}
	au2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iP)
	a = m.M
	vH = m.G1
	au3 = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[1])))
	au4 = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[57])))
	au5 = m.Env.PyDict_SetItem(m, au3, au4, iP)
	a = m.M
	if 0 <= au5 {
		goto pw
	}
	vI = 0
	j = vI
	k = ht
	i = gF
	l = nZ
	n = d7
	o = iP
	p = vI
	goto b
D:
	aqW = 0
	j = aqW
	k = no
	i = np
	l = nq
	n = nr
	o = aqW
	p = ns
	goto b
Y:
	no = sw
	np = sx
	nq = sy
	nr = sz
	ns = 0
	goto D
pw:
	vJ = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < vJ {
		goto bI
	}
	vK = vJ + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = vK
	if vK != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
bI:
	vL = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < vL {
		goto bJ
	}
	vM = vL + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = vM
	if vM != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
bJ:
	vN = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < vN {
		goto bK
	}
	vO = vN + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = vO
	if vO != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
bK:
	vP = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < vP {
		goto bL
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = vQ
	if vQ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
bL:
	au6 = m.G1
	au7 = *(*int32)(unsafe.Add(a, uint32(au6)+uint32(_consts[56])))
	kk = Fn11347(m, au7)
	a = m.M
	if kk == 0 {
		r = pa
		q = b
		s = 145
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kk
	bt = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bt != 0 {
		goto px
	}
	qf = 145
	qg = kk
	qh = 0
bM:
	Pf = 0
	t = Pf
	u = qf
	v = qg
	w = Pf
	x = qh
	goto d
bN:
	aqV = 0
	j = aqS
	k = aqV
	i = sv
	l = aqT
	n = sv
	o = aqV
	p = aqU
	goto b
bO:
	aqR = 0
	aqS = aqR
	sv = aqP
	aqT = aqQ
	aqU = aqR
	goto bN
bP:
	de = aqM
	df = aqN
	dg = aqO
	dh = 0
	goto j
p:
	aqL = 0
	y = aqL
	z = b
	A = gt
	B = gu
	C = aqL
	goto e
v:
	da = iG
	db = j5
	dc = 0
	dd = iG
	goto k
bQ:
	aqK = 0
	c = aqG
	d = aqH
	e = aqI
	f = aqJ
	g = aqK
	h = aqK
	goto a
bR:
	aqG = aqD
	aqH = aqE
	aqI = aqF
	aqJ = 0
	goto bQ
bS:
	aqC = 0
	c = aqy
	d = aqz
	e = aqA
	f = aqC
	g = aqB
	h = aqC
	goto a
bT:
	y = su
	z = b
	A = aqx
	B = su
	C = 0
	goto e
bU:
	c = gG
	d = e1
	e = 180
	f = eb
	g = aqw
	h = 0
	goto a
E:
	c = nl
	d = gH
	e = 184
	f = nm
	g = nn
	h = 0
	goto a
bV:
	c = fI
	d = bA
	e = 196
	f = do
	g = aqv
	h = 0
	goto a
bW:
	aqu = 0
	c = aqu
	d = aqq
	e = aqr
	f = aqs
	g = aqu
	h = aqt
	goto a
bX:
	aqq = aqn
	aqr = aqo
	aqs = 0
	aqt = aqp
	goto bW
bY:
	aqm = 0
	c = aqm
	d = aqi
	e = aqj
	f = aqm
	g = aqk
	h = aql
	goto a
s:
	y = 0
	z = b
	A = iF
	B = h2
	C = h2
	goto e
bZ:
	c = 0
	d = bD
	e = 219
	f = dp
	g = aqh
	h = fJ
	goto a
b0:
	c = 0
	d = ie
	e = 237
	f = ag
	g = dq
	h = aK
	goto a
i:
	aqg = 0
	t = aqg
	u = cC
	v = cD
	w = cE
	x = aqg
	goto d
Z:
	c = gJ
	d = hy
	e = 255
	f = bG
	g = du
	h = aO
	goto a
n:
	aqf = 0
	j = fx
	k = aqf
	i = fy
	l = fz
	n = fA
	o = aqf
	p = fB
	goto b
aa:
	st = 0
	j = st
	k = sr
	i = oD
	l = ss
	n = oD
	o = st
	p = st
	goto b
B:
	aqe = 0
	j = lX
	k = aqe
	i = lY
	l = lZ
	n = aqe
	o = l1
	p = l2
	goto b
ab:
	aqd = 0
	me = aqd
	mf = oC
	mg = sq
	mh = oC
	mi = aqd
	goto y
ac:
	gv = 0
	gw = sm
	gx = sn
	gy = so
	gz = sp
	goto o
t:
	aqc = 0
	j = aqc
	k = iA
	i = iB
	l = iC
	n = aqc
	o = iD
	p = iE
	goto b
M:
	j = gL
	k = oB
	i = e9
	l = 310
	n = J
	o = bQ
	p = ah
	goto b
ad:
	j = 0
	k = K
	i = hz
	l = 318
	n = ai
	o = fa
	p = bS
	goto b
ae:
	c = L
	d = ap
	e = 326
	f = bU
	g = hA
	h = fb
	goto a
b1:
	sl = 0
	c = sk
	d = sk
	e = aqb
	f = sl
	g = sl
	h = sl
	goto a
w:
	aqa = 0
	gv = aqa
	gw = j2
	gx = j3
	gy = j4
	gz = aqa
	goto o
b2:
	gv = ap6
	gw = ap7
	gx = ap8
	gy = ap9
	gz = 0
	goto o
af:
	ap5 = 0
	j = sf
	k = sg
	i = sh
	l = si
	n = sj
	o = ap5
	p = ap5
	goto b
ag:
	j = bW
	k = fd
	i = aj
	l = 339
	n = N
	o = 0
	p = hB
	goto b
b3:
	se = 0
	j = sd
	k = ap3
	i = sd
	l = ap4
	n = se
	o = se
	p = se
	goto b
N:
	ap2 = 0
	j = ap2
	k = ow
	i = ox
	l = oy
	n = oz
	o = oA
	p = ap2
	goto b
ah:
	j = fe
	k = hC
	i = bY
	l = 347
	n = ak
	o = O
	p = 0
	goto b
b4:
	ap1 = 0
	t = apY
	u = apZ
	v = ap0
	w = ap1
	x = ap1
	goto d
b5:
	apX = 0
	aqS = apX
	sv = apV
	aqT = apW
	aqU = apX
	goto bN
ai:
	j = sb
	k = 0
	i = gR
	l = sc
	n = dD
	o = aX
	p = T
	goto b
aj:
	j = hD
	k = sa
	i = gR
	l = 355
	n = dD
	o = aX
	p = T
	goto b
b6:
	c = apU
	d = R
	e = 363
	f = fV
	g = cX
	h = aq
	goto a
ak:
	j = 0
	k = R
	i = hE
	l = 363
	n = fV
	o = cX
	p = aq
	goto b
b7:
	c = S
	d = ar
	e = 371
	f = apT
	g = fW
	h = cY
	goto a
al:
	apT = hF
	goto b7
am:
	j = a0
	k = dE
	i = U
	l = r8
	n = 0
	o = r9
	p = gV
	goto b
an:
	j = a0
	k = dE
	i = U
	l = 379
	n = 0
	o = hG
	p = gV
	goto b
b8:
	apS = 0
	j = apN
	k = apS
	i = apO
	l = apP
	n = apQ
	o = apR
	p = apS
	goto b
l:
	apM = 0
	j = apM
	k = d0
	i = d1
	l = d2
	n = d3
	o = apM
	p = d4
	goto b
py:
	Pg = m.G1
	Ph = *(*int32)(unsafe.Add(a, uint32(Pg)+uint32(_consts[58])))
	aIT = *(*int32)(unsafe.Add(a, uint32(Pg)+uint32(_consts[37])))
	R = Fn11349(m, cX, aq, Ph, Ph, aIT)
	a = m.M
	if R != 0 {
		goto pz
	}
	t = 0
	u = qe
	v = aY
	w = cX
	x = aq
	goto d
px:
	vR = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < vR {
		goto b9
	}
	vS = vR + -1
	*(*int32)(unsafe.Add(a, uint32(kk))) = vS
	if vS != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, kk)
	a = m.M
b9:
	vT = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < vT {
		goto pA
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = vT + 1
pA:
	n0 = 145
	dj = Fn11351(m, bt)
	a = m.M
	if dj == 0 {
		aqP = bt
		aqQ = n0
		goto bO
	}
	vU = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < vU {
		goto ca
	}
	vV = vU + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = vV
	if vV != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ca:
	fC = Fn11352(m, dj)
	a = m.M
	if fC == 0 {
		aqM = dj
		aqN = bt
		aqO = n0
		goto bP
	}
	vW = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[59])))
	au8 = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[37])))
	d8 = Fn11349(m, fC, dj, vX, vX, au8)
	a = m.M
	if d8 == 0 {
		sw = dj
		sx = bt
		sy = n0
		sz = fC
		goto Y
	}
	if dj == bt {
		goto pB
	}
	au9 = m.G1
	ava = m.Env.PyDict_SetItemString(m, d8, au9+96495, bt)
	a = m.M
	if ava < 0 {
		l3 = dj
		l4 = bt
		l5 = n0
		l6 = fC
		l7 = d8
		goto A
	}
pB:
	vY = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < vY {
		goto cb
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = vZ
	if vZ != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cb:
	avb = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	avc = m.G16
	v0 = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[60])))
	v2 = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[42])))
	if avb != avc {
		goto pC
	}
	avd = m.Env.PyDict_SetItem(m, d8, v2, v1)
	a = m.M
	v3 = avd
pD:
	pb = 0
	if pb <= v3 {
		goto pE
	}
	c = pb
	d = dj
	e = 146
	f = fC
	g = d8
	h = 0
	goto a
pC:
	ave = m.Env.PyObject_SetItem(m, d8, v2, v1)
	a = m.M
	v3 = ave
	goto pD
pE:
	avf = m.G1
	avg = *(*int32)(unsafe.Add(a, uint32(avf)+uint32(_consts[59])))
	iQ = Fn11350(m, fC, avg, dj, d8)
	a = m.M
	if iQ == 0 {
		c = pb
		d = dj
		e = 145
		f = fC
		g = d8
		h = 0
		goto a
	}
	avh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iQ)
	a = m.M
	v4 = 0
	v5 = m.G1
	avi = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[1])))
	avj = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[59])))
	avk = m.Env.PyDict_SetItem(m, avi, avj, iQ)
	a = m.M
	if !(v4 <= avk) {
		j = 0
		k = dj
		i = iQ
		l = 145
		n = fC
		o = d8
		p = v4
		goto b
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < v6 {
		goto cc
	}
	v7 = v6 + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = v7
	if v7 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
cc:
	v8 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < v8 {
		goto cd
	}
	v9 = v8 + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = v9
	if v9 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
cd:
	wa = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < wa {
		goto ce
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = wb
	if wb != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
ce:
	wc = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < wc {
		goto cf
	}
	wd = wc + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = wd
	if wd != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
cf:
	avl = m.G1
	avm = *(*int32)(unsafe.Add(a, uint32(avl)+uint32(_consts[56])))
	kl = Fn11347(m, avm)
	a = m.M
	if kl == 0 {
		r = 1
		q = b
		s = 149
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kl
	av = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if av != 0 {
		goto pF
	}
	wh = kl
	wi = 0
pG:
	pc = 0
	c = pc
	d = wh
	e = 149
	f = wi
	g = pc
	h = pc
	goto a
pH:
	wj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < wj {
		goto cg
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = wk
	if wk != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cg:
	fD = Fn11352(m, dk)
	a = m.M
	if fD != 0 {
		goto pI
	}
	wl = 0
	t = wl
	u = 149
	v = av
	w = dk
	x = wl
	goto d
pF:
	we = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < we {
		goto ch
	}
	wf = we + -1
	*(*int32)(unsafe.Add(a, uint32(kl))) = wf
	if wf != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, kl)
	a = m.M
ch:
	wg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < wg {
		goto pJ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = wg + 1
pJ:
	dk = Fn11351(m, av)
	a = m.M
	if dk != 0 {
		goto pH
	}
	wh = av
	wi = av
	goto pG
pI:
	wm = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[61])))
	avn = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[37])))
	d9 = Fn11349(m, fD, dk, wn, wn, avn)
	a = m.M
	if d9 == 0 {
		da = fD
		db = 149
		dc = av
		dd = dk
		goto k
	}
	if dk == av {
		goto pK
	}
	wo = 0
	avo = m.G1
	avp = m.Env.PyDict_SetItemString(m, d9, avo+96495, av)
	a = m.M
	if !(wo <= avp) {
		j = 0
		k = fD
		i = d9
		l = 149
		n = av
		o = dk
		p = wo
		goto b
	}
pK:
	wp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < wp {
		goto ci
	}
	wq = wp + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = wq
	if wq != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ci:
	avq = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	avr = m.G16
	wr = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[62])))
	wt = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[42])))
	if avq != avr {
		goto pL
	}
	avs = m.Env.PyDict_SetItem(m, d9, wt, ws)
	a = m.M
	wu = avs
pM:
	pd = 0
	if pd <= wu {
		goto pN
	}
	h3 = fD
	h4 = d9
	h5 = 150
	h6 = dk
	h7 = pd
	goto q
pL:
	avt = m.Env.PyObject_SetItem(m, d9, wt, ws)
	a = m.M
	wu = avt
	goto pM
pN:
	avu = m.G1
	avv = *(*int32)(unsafe.Add(a, uint32(avu)+uint32(_consts[61])))
	iR = Fn11350(m, fD, avv, dk, d9)
	a = m.M
	if iR == 0 {
		h3 = fD
		h4 = d9
		h5 = 149
		h6 = dk
		h7 = pd
		goto q
	}
	avw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iR)
	a = m.M
	wv = m.G1
	avx = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[1])))
	avy = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[61])))
	avz = m.Env.PyDict_SetItem(m, avx, avy, iR)
	a = m.M
	if !(0 <= avz) {
		ww = 0
		j = ww
		k = fD
		i = d9
		l = 149
		n = iR
		o = dk
		p = ww
		goto b
	}
	wx = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < wx {
		goto cj
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = wy
	if wy != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
cj:
	wz = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < wz {
		goto ck
	}
	wA = wz + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = wA
	if wA != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
ck:
	wB = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < wB {
		goto cl
	}
	wC = wB + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = wC
	if wC != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
cl:
	wD = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < wD {
		goto cm
	}
	wE = wD + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = wE
	if wE != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
cm:
	avA = m.G1
	avB = *(*int32)(unsafe.Add(a, uint32(avA)+uint32(_consts[55])))
	km = Fn11347(m, avB)
	a = m.M
	if km == 0 {
		r = 1
		q = b
		s = 153
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = km
	bu = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bu == 0 {
		gt = 153
		gu = km
		goto p
	}
	wF = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < wF {
		goto cn
	}
	wG = wF + -1
	*(*int32)(unsafe.Add(a, uint32(km))) = wG
	if wG != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, km)
	a = m.M
cn:
	wH = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < wH {
		goto pO
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = wH + 1
pO:
	cK = Fn11351(m, bu)
	a = m.M
	if cK == 0 {
		iG = bu
		j5 = 153
		goto v
	}
	wI = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < wI {
		goto co
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = wJ
	if wJ != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
co:
	eY = Fn11352(m, cK)
	a = m.M
	if eY == 0 {
		de = bu
		df = cK
		dg = 153
		dh = 0
		goto j
	}
	wK = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[63])))
	avC = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[37])))
	aw = Fn11349(m, eY, cK, wL, wL, avC)
	a = m.M
	if aw == 0 {
		sA = bu
		sB = cK
		sC = 153
		sD = eY
		goto X
	}
	if cK == bu {
		goto pP
	}
	avD = m.G1
	avE = m.Env.PyDict_SetItemString(m, aw, avD+96495, bu)
	a = m.M
	if !(0 <= avE) {
		j6 = bu
		j7 = cK
		j8 = 153
		j9 = aw
		ka = eY
		goto u
	}
pP:
	wM = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < wM {
		goto cp
	}
	wN = wM + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = wN
	if wN != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cp:
	avF = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	avG = m.G16
	wO = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[64])))
	wQ = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[40])))
	if avF != avG {
		goto pQ
	}
	avH = m.Env.PyDict_SetItem(m, aw, wQ, wP)
	a = m.M
	wR = avH
pR:
	wS = 0
	if wS <= wR {
		goto pS
	}
	cF = cK
	cG = 154
	cH = aw
	cI = eY
	cJ = wS
	goto h
pQ:
	avI = m.Env.PyObject_SetItem(m, aw, wQ, wP)
	a = m.M
	wR = avI
	goto pR
pS:
	avJ = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	avK = m.G16
	wT = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[65])))
	wV = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[42])))
	if avJ != avK {
		goto pT
	}
	avL = m.Env.PyDict_SetItem(m, aw, wV, wU)
	a = m.M
	wW = avL
pU:
	pe = 0
	if pe <= wW {
		goto pV
	}
	cF = cK
	cG = 155
	cH = aw
	cI = eY
	cJ = pe
	goto h
pT:
	avM = m.Env.PyObject_SetItem(m, aw, wV, wU)
	a = m.M
	wW = avM
	goto pU
pV:
	avN = m.G1
	avO = *(*int32)(unsafe.Add(a, uint32(avN)+uint32(_consts[63])))
	iS = Fn11350(m, eY, avO, cK, aw)
	a = m.M
	if iS == 0 {
		cF = cK
		cG = 153
		cH = aw
		cI = eY
		cJ = pe
		goto h
	}
	avP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iS)
	a = m.M
	wX = m.G1
	avQ = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[1])))
	avR = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[63])))
	avS = m.Env.PyDict_SetItem(m, avQ, avR, iS)
	a = m.M
	if !(0 <= avS) {
		l3 = iS
		l4 = cK
		l5 = 153
		l6 = aw
		l7 = eY
		goto A
	}
	wY = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < wY {
		goto cq
	}
	wZ = wY + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = wZ
	if wZ != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
cq:
	w0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < w0 {
		goto cr
	}
	w1 = w0 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = w1
	if w1 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cr:
	w2 = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < w2 {
		goto cs
	}
	w3 = w2 + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = w3
	if w3 != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
cs:
	w4 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < w4 {
		goto ct
	}
	w5 = w4 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = w5
	if w5 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ct:
	avT = m.G1
	avU = *(*int32)(unsafe.Add(a, uint32(avT)+uint32(_consts[55])))
	kn = Fn11347(m, avU)
	a = m.M
	if kn == 0 {
		r = 1
		q = b
		s = 158
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kn
	w6 = 0
	ax = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ax == 0 {
		de = w6
		df = kn
		dg = 158
		dh = 0
		goto j
	}
	w7 = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < w7 {
		goto cu
	}
	w8 = w7 + -1
	*(*int32)(unsafe.Add(a, uint32(kn))) = w8
	if w8 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, kn)
	a = m.M
cu:
	w9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < w9 {
		goto pW
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = w9 + 1
pW:
	cL = Fn11351(m, ax)
	a = m.M
	if cL == 0 {
		pf = 0
		j = pf
		k = w6
		i = ax
		l = 158
		n = pf
		o = ax
		p = pf
		goto b
	}
	xa = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < xa {
		goto cv
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = xb
	if xb != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
cv:
	eZ = Fn11352(m, cL)
	a = m.M
	if eZ == 0 {
		xc = 0
		t = xc
		u = 158
		v = cL
		w = ax
		x = xc
		goto d
	}
	n1 = 158
	xd = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[66])))
	avV = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[37])))
	ay = Fn11349(m, eZ, cL, xe, xe, avV)
	a = m.M
	if ay == 0 {
		l8 = eZ
		l9 = n1
		ma = cL
		mb = ax
		goto z
	}
	if cL == ax {
		goto pX
	}
	avW = m.G1
	avX = m.Env.PyDict_SetItemString(m, ay, avW+96495, ax)
	a = m.M
	if avX < 0 {
		j6 = ay
		j7 = eZ
		j8 = n1
		j9 = cL
		ka = ax
		goto u
	}
pX:
	xf = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < xf {
		goto cw
	}
	xg = xf + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = xg
	if xg != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
cw:
	avY = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	avZ = m.G16
	xh = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[67])))
	xj = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[40])))
	if avY != avZ {
		goto pY
	}
	av0 = m.Env.PyDict_SetItem(m, ay, xj, xi)
	a = m.M
	xk = av0
pZ:
	xl = 0
	if xl <= xk {
		goto p0
	}
	no = ay
	np = eZ
	nq = 159
	nr = cL
	ns = xl
	goto D
pY:
	av1 = m.Env.PyObject_SetItem(m, ay, xj, xi)
	a = m.M
	xk = av1
	goto pZ
p0:
	av2 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	av3 = m.G16
	xm = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[68])))
	xo = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[42])))
	if av2 != av3 {
		goto p1
	}
	av4 = m.Env.PyDict_SetItem(m, ay, xo, xn)
	a = m.M
	xp = av4
p2:
	pg = 0
	if pg <= xp {
		goto p3
	}
	no = ay
	np = eZ
	nq = 160
	nr = cL
	ns = pg
	goto D
p1:
	av5 = m.Env.PyObject_SetItem(m, ay, xo, xn)
	a = m.M
	xp = av5
	goto p2
p3:
	av6 = m.G1
	av7 = *(*int32)(unsafe.Add(a, uint32(av6)+uint32(_consts[66])))
	iT = Fn11350(m, eZ, av7, cL, ay)
	a = m.M
	if iT == 0 {
		no = ay
		np = eZ
		nq = n1
		nr = cL
		ns = pg
		goto D
	}
	av8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iT)
	a = m.M
	xq = m.G1
	av9 = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[1])))
	awa = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[66])))
	awb = m.Env.PyDict_SetItem(m, av9, awa, iT)
	a = m.M
	if !(0 <= awb) {
		xr = 0
		j = xr
		k = ay
		i = eZ
		l = n1
		n = cL
		o = iT
		p = xr
		goto b
	}
	xs = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < xs {
		goto cx
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = xt
	if xt != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
cx:
	xu = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < xu {
		goto cy
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = xv
	if xv != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cy:
	xw = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < xw {
		goto cz
	}
	xx = xw + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = xx
	if xx != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
cz:
	xy = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < xy {
		goto cA
	}
	xz = xy + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = xz
	if xz != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
cA:
	awc = m.G1
	awd = *(*int32)(unsafe.Add(a, uint32(awc)+uint32(_consts[56])))
	ko = Fn11347(m, awd)
	a = m.M
	if ko == 0 {
		r = 1
		q = b
		s = 163
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ko
	bv = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bv == 0 {
		qf = 163
		qg = ko
		qh = 0
		goto bM
	}
	xA = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < xA {
		goto cB
	}
	xB = xA + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = xB
	if xB != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, ko)
	a = m.M
cB:
	xC = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < xC {
		goto p4
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = xC + 1
p4:
	n2 = 163
	an = Fn11351(m, bv)
	a = m.M
	if an == 0 {
		aqP = bv
		aqQ = n2
		goto bO
	}
	xD = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < xD {
		goto cC
	}
	xE = xD + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = xE
	if xE != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cC:
	cM = Fn11352(m, an)
	a = m.M
	if cM == 0 {
		aqM = an
		aqN = bv
		aqO = n2
		goto bP
	}
	xF = m.G1
	xG = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[69])))
	awe = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[37])))
	ae = Fn11349(m, cM, an, xG, xG, awe)
	a = m.M
	if ae == 0 {
		sw = an
		sx = bv
		sy = n2
		sz = cM
		goto Y
	}
	if an == bv {
		goto p5
	}
	awf = m.G1
	awg = m.Env.PyDict_SetItemString(m, ae, awf+96495, bv)
	a = m.M
	if awg < 0 {
		l3 = an
		l4 = bv
		l5 = n2
		l6 = cM
		l7 = ae
		goto A
	}
p5:
	xH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < xH {
		goto cD
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = xI
	if xI != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cD:
	awh = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	awi = m.G16
	xJ = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[70])))
	xL = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[40])))
	if awh != awi {
		goto p6
	}
	awj = m.Env.PyDict_SetItem(m, ae, xL, xK)
	a = m.M
	xM = awj
p7:
	ph = 0
	if ph <= xM {
		goto p8
	}
	c = ph
	d = an
	e = 164
	f = cM
	g = ae
	h = 0
	goto a
p6:
	awk = m.Env.PyObject_SetItem(m, ae, xL, xK)
	a = m.M
	xM = awk
	goto p7
p8:
	hu = m.Env.PyDict_New(m)
	a = m.M
	if hu == 0 {
		c = ph
		d = an
		e = 166
		f = cM
		g = ae
		h = 0
		goto a
	}
	xN = m.G1
	awl = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[34])))
	awm = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[41])))
	awn = m.Env.PyDict_SetItem(m, hu, awl, awm)
	a = m.M
	if !(0 <= awn) {
		j6 = an
		j7 = hu
		j8 = 166
		j9 = cM
		ka = ae
		goto u
	}
	mv = m.G1
	awo = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[71])))
	awp = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[37])))
	awq = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[1])))
	awr = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[72])))
	hv = Fn11348(m, mv+933936, awo, awp, awq, awr)
	a = m.M
	if hv == 0 {
		l3 = an
		l4 = hu
		l5 = 166
		l6 = cM
		l7 = ae
		goto A
	}
	aws = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hv)+76)) = hu
	mw = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < mw {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(hu))) = mw + 1
	if mw == 1073741823 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(hu))) = mw
	if mw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
ao:
	awt = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	awu = m.G16
	awv = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(awv)+uint32(_consts[50])))
	if awt != awu {
		goto p9
	}
	aww = m.Env.PyDict_SetItem(m, ae, xO, hv)
	a = m.M
	xP = aww
qa:
	xQ = 0
	if xQ <= xP {
		goto qb
	}
	c = hv
	d = an
	e = 166
	f = cM
	g = ae
	h = xQ
	goto a
p9:
	awx = m.Env.PyObject_SetItem(m, ae, xO, hv)
	a = m.M
	xP = awx
	goto qa
qb:
	xR = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < xR {
		goto cE
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = xS
	if xS != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
cE:
	xT = 163
	awy = m.G1
	awz = *(*int32)(unsafe.Add(a, uint32(awy)+uint32(_consts[69])))
	iU = Fn11350(m, cM, awz, an, ae)
	a = m.M
	if iU == 0 {
		da = an
		db = xT
		dc = cM
		dd = ae
		goto k
	}
	awA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iU)
	a = m.M
	xU = m.G1
	awB = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[1])))
	awC = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[69])))
	awD = m.Env.PyDict_SetItem(m, awB, awC, iU)
	a = m.M
	if !(0 <= awD) {
		c = iU
		d = an
		e = xT
		f = cM
		g = ae
		h = 0
		goto a
	}
	xV = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < xV {
		goto cF
	}
	xW = xV + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = xW
	if xW != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
cF:
	xX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < xX {
		goto cG
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = xY
	if xY != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cG:
	xZ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < xZ {
		goto cH
	}
	x0 = xZ + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = x0
	if x0 != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
cH:
	x1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < x1 {
		goto cI
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = x2
	if x2 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cI:
	awE = m.G1
	awF = *(*int32)(unsafe.Add(a, uint32(awE)+uint32(_consts[55])))
	kp = Fn11347(m, awF)
	a = m.M
	if kp == 0 {
		r = 1
		q = b
		s = 171
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kp
	az = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if az != 0 {
		goto qc
	}
	x6 = kp
	x7 = 0
qd:
	pi = 0
	c = pi
	d = x6
	e = 171
	f = x7
	g = pi
	h = pi
	goto a
qe:
	x8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < x8 {
		goto cJ
	}
	x9 = x8 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = x9
	if x9 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cJ:
	e0 = Fn11352(m, cN)
	a = m.M
	if e0 != 0 {
		goto qf
	}
	ya = 0
	t = ya
	u = 171
	v = az
	w = cN
	x = ya
	goto d
qc:
	x3 = *(*int32)(unsafe.Add(a, uint32(kp)))
	if 1073741823 < x3 {
		goto cK
	}
	x4 = x3 + -1
	*(*int32)(unsafe.Add(a, uint32(kp))) = x4
	if x4 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, kp)
	a = m.M
cK:
	x5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < x5 {
		goto qg
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = x5 + 1
qg:
	cN = Fn11351(m, az)
	a = m.M
	if cN != 0 {
		goto qe
	}
	x6 = az
	x7 = az
	goto qd
qf:
	n3 = 171
	yb = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[73])))
	awG = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[37])))
	aA = Fn11349(m, e0, cN, yc, yc, awG)
	a = m.M
	if aA == 0 {
		da = e0
		db = n3
		dc = az
		dd = cN
		goto k
	}
	if cN == az {
		goto qh
	}
	awH = m.G1
	awI = m.Env.PyDict_SetItemString(m, aA, awH+96495, az)
	a = m.M
	if !(0 <= awI) {
		c = aA
		d = e0
		e = n3
		f = az
		g = cN
		h = 0
		goto a
	}
qh:
	yd = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < yd {
		goto cL
	}
	ye = yd + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ye
	if ye != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cL:
	awJ = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	awK = m.G16
	yf = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[74])))
	yh = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[40])))
	if awJ != awK {
		goto qi
	}
	awL = m.Env.PyDict_SetItem(m, aA, yh, yg)
	a = m.M
	yi = awL
qj:
	yj = 0
	if yj <= yi {
		goto qk
	}
	c = aA
	d = e0
	e = 172
	f = yj
	g = cN
	h = 0
	goto a
qi:
	awM = m.Env.PyObject_SetItem(m, aA, yh, yg)
	a = m.M
	yi = awM
	goto qj
qk:
	awN = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	awO = m.G16
	yk = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[75])))
	ym = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[42])))
	if awN != awO {
		goto ql
	}
	awP = m.Env.PyDict_SetItem(m, aA, ym, yl)
	a = m.M
	yn = awP
qm:
	pj = 0
	if pj <= yn {
		goto qn
	}
	c = aA
	d = e0
	e = 173
	f = pj
	g = cN
	h = 0
	goto a
ql:
	awQ = m.Env.PyObject_SetItem(m, aA, ym, yl)
	a = m.M
	yn = awQ
	goto qm
qn:
	awR = m.G1
	awS = *(*int32)(unsafe.Add(a, uint32(awR)+uint32(_consts[73])))
	iV = Fn11350(m, e0, awS, cN, aA)
	a = m.M
	if iV == 0 {
		c = aA
		d = e0
		e = n3
		f = pj
		g = cN
		h = 0
		goto a
	}
	awT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iV)
	a = m.M
	yo = m.G1
	awU = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[1])))
	awV = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[73])))
	awW = m.Env.PyDict_SetItem(m, awU, awV, iV)
	a = m.M
	if !(0 <= awW) {
		c = aA
		d = e0
		e = n3
		f = iV
		g = cN
		h = 0
		goto a
	}
	yp = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < yp {
		goto cM
	}
	yq = yp + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = yq
	if yq != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
cM:
	yr = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < yr {
		goto cN
	}
	ys = yr + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ys
	if ys != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cN:
	yt = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < yt {
		goto cO
	}
	yu = yt + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = yu
	if yu != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
cO:
	yv = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < yv {
		goto cP
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = yw
	if yw != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
cP:
	awX = m.G1
	awY = *(*int32)(unsafe.Add(a, uint32(awX)+uint32(_consts[55])))
	kq = Fn11347(m, awY)
	a = m.M
	if kq == 0 {
		r = 1
		q = b
		s = 176
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kq
	bw = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bw == 0 {
		gt = 176
		gu = kq
		goto p
	}
	yx = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < yx {
		goto cQ
	}
	yy = yx + -1
	*(*int32)(unsafe.Add(a, uint32(kq))) = yy
	if yy != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, kq)
	a = m.M
cQ:
	yz = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < yz {
		goto qo
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = yz + 1
qo:
	n4 = 176
	dl = Fn11351(m, bw)
	a = m.M
	if dl == 0 {
		iG = bw
		j5 = n4
		goto v
	}
	yA = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < yA {
		goto cR
	}
	yB = yA + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = yB
	if yB != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cR:
	fE = Fn11352(m, dl)
	a = m.M
	if fE == 0 {
		aqD = dl
		aqE = bw
		aqF = n4
		goto bR
	}
	yC = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[76])))
	awZ = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[37])))
	ea = Fn11349(m, fE, dl, yD, yD, awZ)
	a = m.M
	if ea == 0 {
		aqy = dl
		aqz = bw
		aqA = n4
		aqB = fE
		goto bS
	}
	if dl == bw {
		goto qp
	}
	aw0 = m.G1
	aw1 = m.Env.PyDict_SetItemString(m, ea, aw0+96495, bw)
	a = m.M
	if !(0 <= aw1) {
		c = dl
		d = bw
		e = n4
		f = ea
		g = fE
		h = 0
		goto a
	}
qp:
	yE = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < yE {
		goto cS
	}
	yF = yE + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = yF
	if yF != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cS:
	aw2 = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	aw3 = m.G16
	yG = m.G1
	yH = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[77])))
	yI = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[42])))
	if aw2 != aw3 {
		goto qq
	}
	aw4 = m.Env.PyDict_SetItem(m, ea, yI, yH)
	a = m.M
	yJ = aw4
qr:
	pk = 0
	if pk <= yJ {
		goto qs
	}
	t = dl
	u = 177
	v = ea
	w = fE
	x = pk
	goto d
qq:
	aw5 = m.Env.PyObject_SetItem(m, ea, yI, yH)
	a = m.M
	yJ = aw5
	goto qr
qs:
	aw6 = m.G1
	aw7 = *(*int32)(unsafe.Add(a, uint32(aw6)+uint32(_consts[76])))
	iW = Fn11350(m, fE, aw7, dl, ea)
	a = m.M
	if iW == 0 {
		t = dl
		u = 176
		v = ea
		w = fE
		x = pk
		goto d
	}
	aw8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iW)
	a = m.M
	yK = 0
	yL = m.G1
	aw9 = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[1])))
	axa = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[76])))
	axb = m.Env.PyDict_SetItem(m, aw9, axa, iW)
	a = m.M
	if !(yK <= axb) {
		c = dl
		d = iW
		e = 176
		f = ea
		g = fE
		h = yK
		goto a
	}
	yM = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < yM {
		goto cT
	}
	yN = yM + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = yN
	if yN != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
cT:
	yO = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < yO {
		goto cU
	}
	yP = yO + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = yP
	if yP != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
cU:
	yQ = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < yQ {
		goto cV
	}
	yR = yQ + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = yR
	if yR != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
cV:
	yS = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < yS {
		goto cW
	}
	yT = yS + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = yT
	if yT != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
cW:
	axc = m.G1
	axd = *(*int32)(unsafe.Add(a, uint32(axc)+uint32(_consts[55])))
	kr = Fn11347(m, axd)
	a = m.M
	if kr == 0 {
		r = 1
		q = b
		s = 180
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kr
	bx = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bx == 0 {
		E = kr
		F = b
		G = 180
		H = 0
		goto f
	}
	yU = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < yU {
		goto cX
	}
	yV = yU + -1
	*(*int32)(unsafe.Add(a, uint32(kr))) = yV
	if yV != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, kr)
	a = m.M
cX:
	yW = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < yW {
		goto qt
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = yW + 1
qt:
	eb = Fn11351(m, bx)
	a = m.M
	if eb == 0 {
		aqx = 180
		su = bx
		goto bT
	}
	yX = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < yX {
		goto cY
	}
	yY = yX + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = yY
	if yY != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cY:
	gG = Fn11352(m, eb)
	a = m.M
	if gG == 0 {
		cC = 180
		cD = eb
		cE = bx
		goto i
	}
	yZ = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[78])))
	axe = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[37])))
	e1 = Fn11349(m, gG, eb, y0, y0, axe)
	a = m.M
	if e1 == 0 {
		t = gG
		u = 180
		v = eb
		w = bx
		x = 0
		goto d
	}
	if eb == bx {
		goto qu
	}
	y1 = 0
	axf = m.G1
	axg = m.Env.PyDict_SetItemString(m, e1, axf+96495, bx)
	a = m.M
	if !(y1 <= axg) {
		c = gG
		d = e1
		e = 180
		f = eb
		g = bx
		h = y1
		goto a
	}
qu:
	y2 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < y2 {
		goto cZ
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = y3
	if y3 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cZ:
	axh = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	axi = m.G16
	y4 = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[79])))
	y6 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[42])))
	if axh != axi {
		goto qv
	}
	axj = m.Env.PyDict_SetItem(m, e1, y6, y5)
	a = m.M
	y7 = axj
qw:
	pl = 0
	if pl <= y7 {
		goto qx
	}
	c = gG
	d = e1
	e = 181
	f = eb
	g = pl
	h = 0
	goto a
qv:
	axk = m.Env.PyObject_SetItem(m, e1, y6, y5)
	a = m.M
	y7 = axk
	goto qw
qx:
	axl = m.G1
	axm = *(*int32)(unsafe.Add(a, uint32(axl)+uint32(_consts[78])))
	iX = Fn11350(m, gG, axm, eb, e1)
	a = m.M
	if iX == 0 {
		aqw = pl
		goto bU
	}
	axn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iX)
	a = m.M
	y8 = m.G1
	axo = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[1])))
	axp = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[78])))
	axq = m.Env.PyDict_SetItem(m, axo, axp, iX)
	a = m.M
	if !(0 <= axq) {
		aqw = iX
		goto bU
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < y9 {
		goto c0
	}
	za = y9 + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = za
	if za != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
c0:
	zb = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < zb {
		goto c1
	}
	zc = zb + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = zc
	if zc != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
c1:
	zd = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < zd {
		goto c2
	}
	ze = zd + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = ze
	if ze != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
c2:
	zf = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < zf {
		goto c3
	}
	zg = zf + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = zg
	if zg != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
c3:
	axr = m.G1
	axs = *(*int32)(unsafe.Add(a, uint32(axr)+uint32(_consts[55])))
	ks = Fn11347(m, axs)
	a = m.M
	if ks == 0 {
		r = 1
		q = b
		s = 184
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ks
	aB = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aB == 0 {
		pm = 0
		t = pm
		u = 184
		v = ks
		w = pm
		x = pm
		goto d
	}
	zh = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < zh {
		goto c4
	}
	zi = zh + -1
	*(*int32)(unsafe.Add(a, uint32(ks))) = zi
	if zi != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, ks)
	a = m.M
c4:
	zj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < zj {
		goto qy
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = zj + 1
qy:
	gH = Fn11351(m, aB)
	a = m.M
	if gH == 0 {
		zk = 0
		t = aB
		u = 184
		v = aB
		w = zk
		x = zk
		goto d
	}
	zl = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < zl {
		goto c5
	}
	zm = zl + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = zm
	if zm != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
c5:
	fF = Fn11352(m, gH)
	a = m.M
	if fF == 0 {
		zn = 0
		nl = aB
		nm = zn
		nn = zn
		goto E
	}
	zo = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[80])))
	axt = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[37])))
	ec = Fn11349(m, fF, gH, zp, zp, axt)
	a = m.M
	if ec == 0 {
		nl = aB
		nm = fF
		nn = 0
		goto E
	}
	if gH == aB {
		goto qz
	}
	axu = m.G1
	axv = m.Env.PyDict_SetItemString(m, ec, axu+96495, aB)
	a = m.M
	if !(0 <= axv) {
		nl = aB
		nm = fF
		nn = ec
		goto E
	}
qz:
	zq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < zq {
		goto c6
	}
	zr = zq + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = zr
	if zr != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
c6:
	axw = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	axx = m.G16
	zs = m.G1
	zt = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[81])))
	zu = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[42])))
	if axw != axx {
		goto qA
	}
	axy = m.Env.PyDict_SetItem(m, ec, zu, zt)
	a = m.M
	zv = axy
qB:
	pn = 0
	if pn <= zv {
		goto qC
	}
	c = pn
	d = gH
	e = 185
	f = fF
	g = ec
	h = 0
	goto a
qA:
	axz = m.Env.PyObject_SetItem(m, ec, zu, zt)
	a = m.M
	zv = axz
	goto qB
qC:
	axA = m.G1
	axB = *(*int32)(unsafe.Add(a, uint32(axA)+uint32(_consts[80])))
	iY = Fn11350(m, fF, axB, gH, ec)
	a = m.M
	if iY == 0 {
		nl = pn
		nm = fF
		nn = ec
		goto E
	}
	axC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iY)
	a = m.M
	zw = m.G1
	axD = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[1])))
	axE = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[80])))
	axF = m.Env.PyDict_SetItem(m, axD, axE, iY)
	a = m.M
	if !(0 <= axF) {
		nl = iY
		nm = fF
		nn = ec
		goto E
	}
	zx = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < zx {
		goto c7
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = zy
	if zy != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
c7:
	zz = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < zz {
		goto c8
	}
	zA = zz + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = zA
	if zA != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
c8:
	zB = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < zB {
		goto c9
	}
	zC = zB + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = zC
	if zC != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
c9:
	zD = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < zD {
		goto da
	}
	zE = zD + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = zE
	if zE != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
da:
	axG = m.G1
	axH = *(*int32)(unsafe.Add(a, uint32(axG)+uint32(_consts[56])))
	kt = Fn11347(m, axH)
	a = m.M
	if kt == 0 {
		r = 1
		q = b
		s = 188
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kt
	aC = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aC != 0 {
		goto qD
	}
	zI = kt
	zJ = 0
qE:
	po = 0
	c = po
	d = zI
	e = 188
	f = zJ
	g = po
	h = po
	goto a
qF:
	zK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < zK {
		goto db
	}
	zL = zK + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = zL
	if zL != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
db:
	fG = Fn11352(m, dm)
	a = m.M
	if fG != 0 {
		goto qG
	}
	zM = 0
	t = zM
	u = 188
	v = aC
	w = dm
	x = zM
	goto d
qD:
	zF = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < zF {
		goto dc
	}
	zG = zF + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = zG
	if zG != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
dc:
	zH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < zH {
		goto qH
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = zH + 1
qH:
	dm = Fn11351(m, aC)
	a = m.M
	if dm != 0 {
		goto qF
	}
	zI = aC
	zJ = aC
	goto qE
qG:
	n5 = 188
	zN = m.G1
	zO = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[82])))
	axI = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[37])))
	ed = Fn11349(m, fG, dm, zO, zO, axI)
	a = m.M
	if ed == 0 {
		da = fG
		db = n5
		dc = aC
		dd = dm
		goto k
	}
	if dm == aC {
		goto qI
	}
	axJ = m.G1
	axK = m.Env.PyDict_SetItemString(m, ed, axJ+96495, aC)
	a = m.M
	if !(0 <= axK) {
		c = ed
		d = fG
		e = n5
		f = aC
		g = dm
		h = 0
		goto a
	}
qI:
	zP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < zP {
		goto dd
	}
	zQ = zP + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = zQ
	if zQ != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
dd:
	axL = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	axM = m.G16
	zR = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[83])))
	zT = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[42])))
	if axL != axM {
		goto qJ
	}
	axN = m.Env.PyDict_SetItem(m, ed, zT, zS)
	a = m.M
	zU = axN
qK:
	pp = 0
	if pp <= zU {
		goto qL
	}
	c = ed
	d = fG
	e = 189
	f = pp
	g = dm
	h = 0
	goto a
qJ:
	axO = m.Env.PyObject_SetItem(m, ed, zT, zS)
	a = m.M
	zU = axO
	goto qK
qL:
	axP = m.G1
	axQ = *(*int32)(unsafe.Add(a, uint32(axP)+uint32(_consts[82])))
	iZ = Fn11350(m, fG, axQ, dm, ed)
	a = m.M
	if iZ == 0 {
		c = ed
		d = fG
		e = n5
		f = pp
		g = dm
		h = 0
		goto a
	}
	axR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iZ)
	a = m.M
	zV = m.G1
	axS = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[1])))
	axT = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[82])))
	axU = m.Env.PyDict_SetItem(m, axS, axT, iZ)
	a = m.M
	if !(0 <= axU) {
		c = ed
		d = fG
		e = n5
		f = iZ
		g = dm
		h = 0
		goto a
	}
	zW = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < zW {
		goto de
	}
	zX = zW + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = zX
	if zX != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
de:
	zY = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < zY {
		goto df
	}
	zZ = zY + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = zZ
	if zZ != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
df:
	z0 = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < z0 {
		goto dg
	}
	z1 = z0 + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = z1
	if z1 != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
dg:
	z2 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < z2 {
		goto dh
	}
	z3 = z2 + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = z3
	if z3 != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
dh:
	axV = m.G1
	axW = *(*int32)(unsafe.Add(a, uint32(axV)+uint32(_consts[56])))
	ku = Fn11347(m, axW)
	a = m.M
	if ku == 0 {
		r = 1
		q = b
		s = 192
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ku
	by = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if by == 0 {
		gt = 192
		gu = ku
		goto p
	}
	z4 = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < z4 {
		goto di
	}
	z5 = z4 + -1
	*(*int32)(unsafe.Add(a, uint32(ku))) = z5
	if z5 != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, ku)
	a = m.M
di:
	z6 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < z6 {
		goto qM
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = z6 + 1
qM:
	n6 = 192
	dn = Fn11351(m, by)
	a = m.M
	if dn == 0 {
		iG = by
		j5 = n6
		goto v
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < z7 {
		goto dj
	}
	z8 = z7 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = z8
	if z8 != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
dj:
	fH = Fn11352(m, dn)
	a = m.M
	if fH == 0 {
		aqD = dn
		aqE = by
		aqF = n6
		goto bR
	}
	z9 = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[84])))
	axX = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[37])))
	ee = Fn11349(m, fH, dn, Aa, Aa, axX)
	a = m.M
	if ee == 0 {
		aqy = dn
		aqz = by
		aqA = n6
		aqB = fH
		goto bS
	}
	if dn == by {
		goto qN
	}
	axY = m.G1
	axZ = m.Env.PyDict_SetItemString(m, ee, axY+96495, by)
	a = m.M
	if !(0 <= axZ) {
		c = dn
		d = by
		e = n6
		f = ee
		g = fH
		h = 0
		goto a
	}
qN:
	Ab = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < Ab {
		goto dk
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = Ac
	if Ac != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
dk:
	ax0 = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	ax1 = m.G16
	Ad = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[85])))
	Af = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[40])))
	if ax0 != ax1 {
		goto qO
	}
	ax2 = m.Env.PyDict_SetItem(m, ee, Af, Ae)
	a = m.M
	Ag = ax2
qP:
	pq = 0
	if pq <= Ag {
		goto qQ
	}
	t = dn
	u = 193
	v = ee
	w = fH
	x = pq
	goto d
qO:
	ax3 = m.Env.PyObject_SetItem(m, ee, Af, Ae)
	a = m.M
	Ag = ax3
	goto qP
qQ:
	ax4 = m.G1
	ax5 = *(*int32)(unsafe.Add(a, uint32(ax4)+uint32(_consts[84])))
	i0 = Fn11350(m, fH, ax5, dn, ee)
	a = m.M
	if i0 == 0 {
		t = dn
		u = 192
		v = ee
		w = fH
		x = pq
		goto d
	}
	ax6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i0)
	a = m.M
	Ah = 0
	Ai = m.G1
	ax7 = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[1])))
	ax8 = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[84])))
	ax9 = m.Env.PyDict_SetItem(m, ax7, ax8, i0)
	a = m.M
	if !(Ah <= ax9) {
		c = dn
		d = i0
		e = 192
		f = ee
		g = fH
		h = Ah
		goto a
	}
	Aj = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < Aj {
		goto dl
	}
	Ak = Aj + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = Ak
	if Ak != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
dl:
	Al = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < Al {
		goto dm
	}
	Am = Al + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = Am
	if Am != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
dm:
	An = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < An {
		goto dn
	}
	Ao = An + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = Ao
	if Ao != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
dn:
	Ap = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < Ap {
		goto do
	}
	Aq = Ap + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = Aq
	if Aq != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
do:
	aya = m.G1
	ayb = *(*int32)(unsafe.Add(a, uint32(aya)+uint32(_consts[84])))
	kv = Fn11347(m, ayb)
	a = m.M
	if kv == 0 {
		r = 1
		q = b
		s = 196
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kv
	bz = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bz == 0 {
		E = kv
		F = b
		G = 196
		H = 0
		goto f
	}
	Ar = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < Ar {
		goto dp
	}
	As = Ar + -1
	*(*int32)(unsafe.Add(a, uint32(kv))) = As
	if As != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, kv)
	a = m.M
dp:
	At = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < At {
		goto qR
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = At + 1
qR:
	do = Fn11351(m, bz)
	a = m.M
	if do == 0 {
		aqx = 196
		su = bz
		goto bT
	}
	Au = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < Au {
		goto dq
	}
	Av = Au + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = Av
	if Av != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
dq:
	fI = Fn11352(m, do)
	a = m.M
	if fI == 0 {
		cC = 196
		cD = do
		cE = bz
		goto i
	}
	Aw = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[86])))
	ayc = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[37])))
	bA = Fn11349(m, fI, do, Ax, Ax, ayc)
	a = m.M
	if bA == 0 {
		t = fI
		u = 196
		v = do
		w = bz
		x = 0
		goto d
	}
	if do == bz {
		goto qS
	}
	Ay = 0
	ayd = m.G1
	aye = m.Env.PyDict_SetItemString(m, bA, ayd+96495, bz)
	a = m.M
	if !(Ay <= aye) {
		c = fI
		d = bA
		e = 196
		f = do
		g = bz
		h = Ay
		goto a
	}
qS:
	Az = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < Az {
		goto dr
	}
	AA = Az + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = AA
	if AA != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
dr:
	ayf = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	ayg = m.G16
	AB = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[87])))
	AD = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[40])))
	if ayf != ayg {
		goto qT
	}
	ayh = m.Env.PyDict_SetItem(m, bA, AD, AC)
	a = m.M
	AE = ayh
qU:
	AF = 0
	if AF <= AE {
		goto qV
	}
	c = fI
	d = bA
	e = 197
	f = do
	g = AF
	h = 0
	goto a
qT:
	ayi = m.Env.PyObject_SetItem(m, bA, AD, AC)
	a = m.M
	AE = ayi
	goto qU
qV:
	ayj = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	ayk = m.G16
	AG = m.G1
	AH = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[88])))
	AI = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[42])))
	if ayj != ayk {
		goto qW
	}
	ayl = m.Env.PyDict_SetItem(m, bA, AI, AH)
	a = m.M
	AJ = ayl
qX:
	pr = 0
	if pr <= AJ {
		goto qY
	}
	c = fI
	d = bA
	e = 198
	f = do
	g = pr
	h = 0
	goto a
qW:
	aym = m.Env.PyObject_SetItem(m, bA, AI, AH)
	a = m.M
	AJ = aym
	goto qX
qY:
	ayn = m.G1
	ayo = *(*int32)(unsafe.Add(a, uint32(ayn)+uint32(_consts[86])))
	i1 = Fn11350(m, fI, ayo, do, bA)
	a = m.M
	if i1 == 0 {
		aqv = pr
		goto bV
	}
	ayp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i1)
	a = m.M
	AK = m.G1
	ayq = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[1])))
	ayr = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[86])))
	ays = m.Env.PyDict_SetItem(m, ayq, ayr, i1)
	a = m.M
	if !(0 <= ays) {
		aqv = i1
		goto bV
	}
	AL = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < AL {
		goto ds
	}
	AM = AL + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = AM
	if AM != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
ds:
	AN = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < AN {
		goto dt
	}
	AO = AN + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = AO
	if AO != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
dt:
	AP = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < AP {
		goto du
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = AQ
	if AQ != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
du:
	AR = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < AR {
		goto dv
	}
	AS = AR + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = AS
	if AS != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
dv:
	ayt = m.G1
	ayu = *(*int32)(unsafe.Add(a, uint32(ayt)+uint32(_consts[84])))
	kw = Fn11347(m, ayu)
	a = m.M
	if kw == 0 {
		r = 1
		q = b
		s = 201
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kw
	cO = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if cO == 0 {
		ps = 0
		t = ps
		u = 201
		v = kw
		w = ps
		x = ps
		goto d
	}
	AT = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < AT {
		goto dw
	}
	AU = AT + -1
	*(*int32)(unsafe.Add(a, uint32(kw))) = AU
	if AU != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, kw)
	a = m.M
dw:
	AV = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < AV {
		goto qZ
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = AV + 1
qZ:
	ao = Fn11351(m, cO)
	a = m.M
	if ao == 0 {
		AW = 0
		t = cO
		u = 201
		v = cO
		w = AW
		x = AW
		goto d
	}
	AX = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < AX {
		goto dx
	}
	AY = AX + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = AY
	if AY != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
dx:
	n7 = 201
	aD = Fn11352(m, ao)
	a = m.M
	if aD != 0 {
		goto q0
	}
	AZ = 0
	pt = AZ
	pu = AZ
dy:
	c = cO
	d = ao
	e = n7
	f = pt
	g = pu
	h = 0
	goto a
dz:
	A2 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < A2 {
		goto dA
	}
	A3 = A2 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = A3
	if A3 != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
dA:
	A4 = 0
	ef = m.Env.PyList_New(m, A4)
	a = m.M
	if ef == A4 {
		oE = ao
		oF = n7
		oG = aD
		oH = I
		goto L
	}
	ayy = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ayz = m.G16
	A5 = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[87])))
	A7 = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[40])))
	if ayy != ayz {
		goto q1
	}
	ayA = m.Env.PyDict_SetItem(m, I, A7, A6)
	a = m.M
	A8 = ayA
q2:
	A9 = 0
	if A9 <= A8 {
		goto q3
	}
	c = ef
	d = ao
	e = 202
	f = aD
	g = I
	h = A9
	goto a
q0:
	A0 = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[89])))
	ayv = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[37])))
	I = Fn11349(m, aD, ao, A1, A1, ayv)
	a = m.M
	if I == 0 {
		pt = aD
		pu = 0
		goto dy
	}
	if ao == cO {
		goto dz
	}
	ayw = m.G1
	ayx = m.Env.PyDict_SetItemString(m, I, ayw+96495, cO)
	a = m.M
	if 0 <= ayx {
		goto dz
	}
	pt = aD
	pu = I
	goto dy
q1:
	ayB = m.Env.PyObject_SetItem(m, I, A7, A6)
	a = m.M
	A8 = ayB
	goto q2
q3:
	ayC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ayD = m.G16
	Ba = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[90])))
	Bc = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[42])))
	if ayC != ayD {
		goto q4
	}
	ayE = m.Env.PyDict_SetItem(m, I, Bc, Bb)
	a = m.M
	Bd = ayE
q5:
	pv = 0
	if pv <= Bd {
		goto q6
	}
	c = ef
	d = ao
	e = 203
	f = aD
	g = I
	h = pv
	goto a
q4:
	ayF = m.Env.PyObject_SetItem(m, I, Bc, Bb)
	a = m.M
	Bd = ayF
	goto q5
q6:
	hw = m.Env.PyDict_New(m)
	a = m.M
	if hw == 0 {
		c = ef
		d = ao
		e = 205
		f = aD
		g = I
		h = pv
		goto a
	}
	Be = m.G1
	ayG = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[91])))
	ayH = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[92])))
	ayI = m.Env.PyDict_SetItem(m, hw, ayG, ayH)
	a = m.M
	if !(0 <= ayI) {
		j = ef
		k = ao
		i = hw
		l = 205
		n = aD
		o = I
		p = 0
		goto b
	}
	mx = m.G1
	ayJ = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[93])))
	ayK = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[37])))
	ayL = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[1])))
	ayM = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[94])))
	gI = Fn11348(m, mx+933952, ayJ, ayK, ayL, ayM)
	a = m.M
	if gI == 0 {
		j = ef
		k = ao
		i = hw
		l = 205
		n = aD
		o = I
		p = 0
		goto b
	}
	ayN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gI)
	a = m.M
	ayO = m.Env.PyList_Append(m, ef, gI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gI)+76)) = hw
	my = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < my {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(hw))) = my + 1
	if my == 1073741823 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(hw))) = my
	if my != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
ap:
	ayP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ayQ = m.G16
	ayR = m.G1
	Bf = *(*int32)(unsafe.Add(a, uint32(ayR)+uint32(_consts[47])))
	if ayP != ayQ {
		goto q7
	}
	ayS = m.Env.PyDict_SetItem(m, I, Bf, gI)
	a = m.M
	Bg = ayS
q8:
	if 0 <= Bg {
		goto q9
	}
	c = ef
	d = ao
	e = 205
	f = aD
	g = I
	h = gI
	goto a
q7:
	ayT = m.Env.PyObject_SetItem(m, I, Bf, gI)
	a = m.M
	Bg = ayT
	goto q8
q9:
	Bh = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < Bh {
		goto dB
	}
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = Bi
	if Bi != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
dB:
	ayU = m.G1
	ayV = *(*int32)(unsafe.Add(a, uint32(ayU)+uint32(_consts[89])))
	id = Fn11350(m, aD, ayV, ao, I)
	a = m.M
	if id == 0 {
		c = ef
		d = ao
		e = n7
		f = aD
		g = I
		h = 0
		goto a
	}
	ayW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, id)
	a = m.M
	Fn11353(m, ef, id)
	a = m.M
	Bj = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < Bj {
		goto dC
	}
	Bk = Bj + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = Bk
	if Bk != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
dC:
	Bl = m.G1
	ayX = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[1])))
	ayY = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[89])))
	ayZ = m.Env.PyDict_SetItem(m, ayX, ayY, id)
	a = m.M
	if !(0 <= ayZ) {
		c = 0
		d = ao
		e = n7
		f = aD
		g = I
		h = id
		goto a
	}
	Bm = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < Bm {
		goto dD
	}
	Bn = Bm + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = Bn
	if Bn != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
dD:
	Bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Bo {
		goto dE
	}
	Bp = Bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = Bp
	if Bp != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
dE:
	Bq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < Bq {
		goto dF
	}
	Br = Bq + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = Br
	if Br != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
dF:
	Bs = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < Bs {
		goto dG
	}
	Bt = Bs + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = Bt
	if Bt != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
dG:
	ay0 = m.G1
	ay1 = *(*int32)(unsafe.Add(a, uint32(ay0)+uint32(_consts[84])))
	kx = Fn11347(m, ay1)
	a = m.M
	if kx == 0 {
		r = 1
		q = b
		s = 209
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kx
	aE = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aE != 0 {
		goto ra
	}
	Bx = kx
	By = 0
rb:
	pw = 0
	c = pw
	d = Bx
	e = 209
	f = By
	g = pw
	h = pw
	goto a
rc:
	Bz = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < Bz {
		goto dH
	}
	BA = Bz + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = BA
	if BA != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
dH:
	e2 = Fn11352(m, cP)
	a = m.M
	if e2 != 0 {
		goto rd
	}
	BB = 0
	t = BB
	u = 209
	v = aE
	w = cP
	x = BB
	goto d
ra:
	Bu = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < Bu {
		goto dI
	}
	Bv = Bu + -1
	*(*int32)(unsafe.Add(a, uint32(kx))) = Bv
	if Bv != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, kx)
	a = m.M
dI:
	Bw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < Bw {
		goto re
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = Bw + 1
re:
	cP = Fn11351(m, aE)
	a = m.M
	if cP != 0 {
		goto rc
	}
	Bx = aE
	By = aE
	goto rb
rd:
	n8 = 209
	BC = m.G1
	BD = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[95])))
	ay2 = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[37])))
	aF = Fn11349(m, e2, cP, BD, BD, ay2)
	a = m.M
	if aF == 0 {
		da = e2
		db = n8
		dc = aE
		dd = cP
		goto k
	}
	if cP == aE {
		goto rf
	}
	ay3 = m.G1
	ay4 = m.Env.PyDict_SetItemString(m, aF, ay3+96495, aE)
	a = m.M
	if !(0 <= ay4) {
		c = 0
		d = e2
		e = n8
		f = aE
		g = cP
		h = aF
		goto a
	}
rf:
	BE = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < BE {
		goto dJ
	}
	BF = BE + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = BF
	if BF != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
dJ:
	ay5 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ay6 = m.G16
	BG = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[96])))
	BI = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[40])))
	if ay5 != ay6 {
		goto rg
	}
	ay7 = m.Env.PyDict_SetItem(m, aF, BI, BH)
	a = m.M
	BJ = ay7
rh:
	BK = 0
	if BK <= BJ {
		goto ri
	}
	c = 0
	d = e2
	e = 210
	f = BK
	g = cP
	h = aF
	goto a
rg:
	ay8 = m.Env.PyObject_SetItem(m, aF, BI, BH)
	a = m.M
	BJ = ay8
	goto rh
ri:
	ay9 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aza = m.G16
	BL = m.G1
	BM = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[97])))
	BN = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[42])))
	if ay9 != aza {
		goto rj
	}
	azb = m.Env.PyDict_SetItem(m, aF, BN, BM)
	a = m.M
	BO = azb
rk:
	px = 0
	if px <= BO {
		goto rl
	}
	c = 0
	d = e2
	e = 211
	f = px
	g = cP
	h = aF
	goto a
rj:
	azc = m.Env.PyObject_SetItem(m, aF, BN, BM)
	a = m.M
	BO = azc
	goto rk
rl:
	azd = m.G1
	aze = *(*int32)(unsafe.Add(a, uint32(azd)+uint32(_consts[95])))
	i2 = Fn11350(m, e2, aze, cP, aF)
	a = m.M
	if i2 == 0 {
		c = 0
		d = e2
		e = n8
		f = px
		g = cP
		h = aF
		goto a
	}
	azf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i2)
	a = m.M
	BP = m.G1
	azg = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[1])))
	azh = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[95])))
	azi = m.Env.PyDict_SetItem(m, azg, azh, i2)
	a = m.M
	if !(0 <= azi) {
		c = 0
		d = e2
		e = n8
		f = i2
		g = cP
		h = aF
		goto a
	}
	BQ = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < BQ {
		goto dK
	}
	BR = BQ + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = BR
	if BR != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
dK:
	BS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < BS {
		goto dL
	}
	BT = BS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = BT
	if BT != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
dL:
	BU = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < BU {
		goto dM
	}
	BV = BU + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = BV
	if BV != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
dM:
	BW = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < BW {
		goto dN
	}
	BX = BW + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = BX
	if BX != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
dN:
	azj = m.G1
	azk = *(*int32)(unsafe.Add(a, uint32(azj)+uint32(_consts[84])))
	ky = Fn11347(m, azk)
	a = m.M
	if ky == 0 {
		r = 1
		q = b
		s = 214
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ky
	bB = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bB == 0 {
		gt = 214
		gu = ky
		goto p
	}
	BY = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < BY {
		goto dO
	}
	BZ = BY + -1
	*(*int32)(unsafe.Add(a, uint32(ky))) = BZ
	if BZ != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, ky)
	a = m.M
dO:
	B0 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < B0 {
		goto rm
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = B0 + 1
rm:
	n9 = 214
	cQ = Fn11351(m, bB)
	a = m.M
	if cQ == 0 {
		iG = bB
		j5 = n9
		goto v
	}
	B1 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < B1 {
		goto dP
	}
	B2 = B1 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = B2
	if B2 != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
dP:
	e3 = Fn11352(m, cQ)
	a = m.M
	if e3 == 0 {
		aqn = bB
		aqo = n9
		aqp = cQ
		goto bX
	}
	B3 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[98])))
	azl = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[37])))
	aG = Fn11349(m, e3, cQ, B4, B4, azl)
	a = m.M
	if aG == 0 {
		aqi = bB
		aqj = n9
		aqk = e3
		aql = cQ
		goto bY
	}
	if cQ == bB {
		goto rn
	}
	azm = m.G1
	azn = m.Env.PyDict_SetItemString(m, aG, azm+96495, bB)
	a = m.M
	if !(0 <= azn) {
		c = 0
		d = bB
		e = n9
		f = aG
		g = e3
		h = cQ
		goto a
	}
rn:
	B5 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < B5 {
		goto dQ
	}
	B6 = B5 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = B6
	if B6 != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
dQ:
	azo = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	azp = m.G16
	B7 = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[99])))
	B9 = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[40])))
	if azo != azp {
		goto ro
	}
	azq = m.Env.PyDict_SetItem(m, aG, B9, B8)
	a = m.M
	Ca = azq
rp:
	Cb = 0
	if Cb <= Ca {
		goto rq
	}
	t = Cb
	u = 215
	v = aG
	w = e3
	x = cQ
	goto d
ro:
	azr = m.Env.PyObject_SetItem(m, aG, B9, B8)
	a = m.M
	Ca = azr
	goto rp
rq:
	azs = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	azt = m.G16
	Cc = m.G1
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[100])))
	Ce = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[42])))
	if azs != azt {
		goto rr
	}
	azu = m.Env.PyDict_SetItem(m, aG, Ce, Cd)
	a = m.M
	Cf = azu
rs:
	py = 0
	if py <= Cf {
		goto rt
	}
	t = py
	u = 216
	v = aG
	w = e3
	x = cQ
	goto d
rr:
	azv = m.Env.PyObject_SetItem(m, aG, Ce, Cd)
	a = m.M
	Cf = azv
	goto rs
rt:
	azw = m.G1
	azx = *(*int32)(unsafe.Add(a, uint32(azw)+uint32(_consts[98])))
	i3 = Fn11350(m, e3, azx, cQ, aG)
	a = m.M
	if i3 == 0 {
		t = py
		u = 214
		v = aG
		w = e3
		x = cQ
		goto d
	}
	azy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i3)
	a = m.M
	Cg = 0
	Ch = m.G1
	azz = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[1])))
	azA = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[98])))
	azB = m.Env.PyDict_SetItem(m, azz, azA, i3)
	a = m.M
	if !(Cg <= azB) {
		c = Cg
		d = i3
		e = 214
		f = aG
		g = e3
		h = cQ
		goto a
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < Ci {
		goto dR
	}
	Cj = Ci + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = Cj
	if Cj != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
dR:
	Ck = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < Ck {
		goto dS
	}
	Cl = Ck + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = Cl
	if Cl != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
dS:
	Cm = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < Cm {
		goto dT
	}
	Cn = Cm + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = Cn
	if Cn != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
dT:
	Co = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < Co {
		goto dU
	}
	Cp = Co + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = Cp
	if Cp != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
dU:
	azC = m.G1
	azD = *(*int32)(unsafe.Add(a, uint32(azC)+uint32(_consts[84])))
	kz = Fn11347(m, azD)
	a = m.M
	if kz == 0 {
		r = 1
		q = b
		s = 219
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kz
	bC = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bC == 0 {
		ab = b
		ac = 219
		ad = kz
		goto g
	}
	Cq = *(*int32)(unsafe.Add(a, uint32(kz)))
	if 1073741823 < Cq {
		goto dV
	}
	Cr = Cq + -1
	*(*int32)(unsafe.Add(a, uint32(kz))) = Cr
	if Cr != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, kz)
	a = m.M
dV:
	Cs = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < Cs {
		goto ru
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = Cs + 1
ru:
	dp = Fn11351(m, bC)
	a = m.M
	if dp == 0 {
		iF = 219
		h2 = bC
		goto s
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < Ct {
		goto dW
	}
	Cu = Ct + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = Cu
	if Cu != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
dW:
	fJ = Fn11352(m, dp)
	a = m.M
	if fJ == 0 {
		cC = 219
		cD = dp
		cE = bC
		goto i
	}
	Cv = m.G1
	Cw = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[101])))
	azE = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[37])))
	bD = Fn11349(m, fJ, dp, Cw, Cw, azE)
	a = m.M
	if bD == 0 {
		t = 0
		u = 219
		v = dp
		w = bC
		x = fJ
		goto d
	}
	if dp == bC {
		goto rv
	}
	Cx = 0
	azF = m.G1
	azG = m.Env.PyDict_SetItemString(m, bD, azF+96495, bC)
	a = m.M
	if !(Cx <= azG) {
		c = Cx
		d = bD
		e = 219
		f = dp
		g = bC
		h = fJ
		goto a
	}
rv:
	Cy = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < Cy {
		goto dX
	}
	Cz = Cy + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = Cz
	if Cz != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
dX:
	azH = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	azI = m.G16
	CA = m.G1
	CB = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[99])))
	CC = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[40])))
	if azH != azI {
		goto rw
	}
	azJ = m.Env.PyDict_SetItem(m, bD, CC, CB)
	a = m.M
	CD = azJ
rx:
	CE = 0
	if CE <= CD {
		goto ry
	}
	c = 0
	d = bD
	e = 220
	f = dp
	g = CE
	h = fJ
	goto a
rw:
	azK = m.Env.PyObject_SetItem(m, bD, CC, CB)
	a = m.M
	CD = azK
	goto rx
ry:
	azL = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	azM = m.G16
	CF = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[102])))
	CH = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[42])))
	if azL != azM {
		goto rz
	}
	azN = m.Env.PyDict_SetItem(m, bD, CH, CG)
	a = m.M
	CI = azN
rA:
	pz = 0
	if pz <= CI {
		goto rB
	}
	c = 0
	d = bD
	e = 221
	f = dp
	g = pz
	h = fJ
	goto a
rz:
	azO = m.Env.PyObject_SetItem(m, bD, CH, CG)
	a = m.M
	CI = azO
	goto rA
rB:
	azP = m.G1
	azQ = *(*int32)(unsafe.Add(a, uint32(azP)+uint32(_consts[101])))
	i4 = Fn11350(m, fJ, azQ, dp, bD)
	a = m.M
	if i4 == 0 {
		aqh = pz
		goto bZ
	}
	azR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i4)
	a = m.M
	CJ = m.G1
	azS = *(*int32)(unsafe.Add(a, uint32(CJ)+uint32(_consts[1])))
	azT = *(*int32)(unsafe.Add(a, uint32(CJ)+uint32(_consts[101])))
	azU = m.Env.PyDict_SetItem(m, azS, azT, i4)
	a = m.M
	if !(0 <= azU) {
		aqh = i4
		goto bZ
	}
	CK = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < CK {
		goto dY
	}
	CL = CK + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = CL
	if CL != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
dY:
	CM = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < CM {
		goto dZ
	}
	CN = CM + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = CN
	if CN != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
dZ:
	CO = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < CO {
		goto d0
	}
	CP = CO + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = CP
	if CP != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
d0:
	CQ = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < CQ {
		goto d1
	}
	CR = CQ + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = CR
	if CR != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
d1:
	azV = m.G1
	azW = *(*int32)(unsafe.Add(a, uint32(azV)+uint32(_consts[84])))
	kA = Fn11347(m, azW)
	a = m.M
	if kA == 0 {
		r = 1
		q = b
		s = 224
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kA
	cR = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if cR == 0 {
		pA = 0
		t = pA
		u = 224
		v = kA
		w = pA
		x = pA
		goto d
	}
	CS = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < CS {
		goto d2
	}
	CT = CS + -1
	*(*int32)(unsafe.Add(a, uint32(kA))) = CT
	if CT != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, kA)
	a = m.M
d2:
	CU = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < CU {
		goto rC
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = CU + 1
rC:
	eg = Fn11351(m, cR)
	a = m.M
	if eg == 0 {
		CV = 0
		t = CV
		u = 224
		v = cR
		w = CV
		x = cR
		goto d
	}
	CW = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < CW {
		goto d3
	}
	CX = CW + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = CX
	if CX != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
d3:
	e4 = Fn11352(m, eg)
	a = m.M
	if e4 != 0 {
		goto rD
	}
	CY = 0
	pB = CY
	pC = CY
d4:
	c = 0
	d = eg
	e = 224
	f = pB
	g = pC
	h = cR
	goto a
d5:
	C1 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < C1 {
		goto d6
	}
	C2 = C1 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = C2
	if C2 != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
d6:
	az0 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	az1 = m.G16
	C3 = m.G1
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[103])))
	C5 = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[40])))
	if az0 != az1 {
		goto rE
	}
	az2 = m.Env.PyDict_SetItem(m, aH, C5, C4)
	a = m.M
	C6 = az2
rF:
	C7 = 0
	if C7 <= C6 {
		goto rG
	}
	c = C7
	d = eg
	e = 225
	f = e4
	g = aH
	h = 0
	goto a
rD:
	CZ = m.G1
	C0 = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[104])))
	azX = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[37])))
	aH = Fn11349(m, e4, eg, C0, C0, azX)
	a = m.M
	if aH == 0 {
		pB = e4
		pC = 0
		goto d4
	}
	if eg == cR {
		goto d5
	}
	azY = m.G1
	azZ = m.Env.PyDict_SetItemString(m, aH, azY+96495, cR)
	a = m.M
	if 0 <= azZ {
		goto d5
	}
	pB = e4
	pC = aH
	goto d4
rE:
	az3 = m.Env.PyObject_SetItem(m, aH, C5, C4)
	a = m.M
	C6 = az3
	goto rF
rG:
	az4 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	az5 = m.G16
	C8 = m.G1
	C9 = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[105])))
	Da = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[42])))
	if az4 != az5 {
		goto rH
	}
	az6 = m.Env.PyDict_SetItem(m, aH, Da, C9)
	a = m.M
	Db = az6
rI:
	pD = 0
	if pD <= Db {
		goto rJ
	}
	c = pD
	d = eg
	e = 226
	f = e4
	g = aH
	h = 0
	goto a
rH:
	az7 = m.Env.PyObject_SetItem(m, aH, Da, C9)
	a = m.M
	Db = az7
	goto rI
rJ:
	az8 = m.G1
	az9 = *(*int32)(unsafe.Add(a, uint32(az8)+uint32(_consts[104])))
	i5 = Fn11350(m, e4, az9, eg, aH)
	a = m.M
	if i5 == 0 {
		c = pD
		d = eg
		e = 224
		f = e4
		g = aH
		h = 0
		goto a
	}
	aAa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i5)
	a = m.M
	Dc = m.G1
	aAb = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[1])))
	aAc = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[104])))
	aAd = m.Env.PyDict_SetItem(m, aAb, aAc, i5)
	a = m.M
	if !(0 <= aAd) {
		c = 0
		d = eg
		e = 224
		f = e4
		g = aH
		h = i5
		goto a
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < Dd {
		goto d7
	}
	De = Dd + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = De
	if De != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
d7:
	Df = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < Df {
		goto d8
	}
	Dg = Df + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = Dg
	if Dg != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
d8:
	Dh = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < Dh {
		goto d9
	}
	Di = Dh + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = Di
	if Di != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
d9:
	Dj = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < Dj {
		goto ea
	}
	Dk = Dj + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = Dk
	if Dk != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
ea:
	aAe = m.G1
	aAf = *(*int32)(unsafe.Add(a, uint32(aAe)+uint32(_consts[84])))
	kB = Fn11347(m, aAf)
	a = m.M
	if kB == 0 {
		r = 1
		q = b
		s = 229
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kB
	aI = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aI != 0 {
		goto rK
	}
	Do = kB
	Dp = 0
rL:
	pE = 0
	c = pE
	d = Do
	e = 229
	f = Dp
	g = pE
	h = pE
	goto a
rM:
	Dq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < Dq {
		goto eb
	}
	Dr = Dq + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = Dr
	if Dr != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
eb:
	e5 = Fn11352(m, cS)
	a = m.M
	if e5 != 0 {
		goto rN
	}
	Ds = 0
	t = Ds
	u = 229
	v = aI
	w = cS
	x = Ds
	goto d
rK:
	Dl = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < Dl {
		goto ec
	}
	Dm = Dl + -1
	*(*int32)(unsafe.Add(a, uint32(kB))) = Dm
	if Dm != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, kB)
	a = m.M
ec:
	Dn = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < Dn {
		goto rO
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = Dn + 1
rO:
	cS = Fn11351(m, aI)
	a = m.M
	if cS != 0 {
		goto rM
	}
	Do = aI
	Dp = aI
	goto rL
rN:
	oa = 229
	Dt = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[106])))
	aAg = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[37])))
	aJ = Fn11349(m, e5, cS, Du, Du, aAg)
	a = m.M
	if aJ == 0 {
		da = e5
		db = oa
		dc = aI
		dd = cS
		goto k
	}
	if cS == aI {
		goto rP
	}
	aAh = m.G1
	aAi = m.Env.PyDict_SetItemString(m, aJ, aAh+96495, aI)
	a = m.M
	if !(0 <= aAi) {
		c = 0
		d = e5
		e = oa
		f = aI
		g = cS
		h = aJ
		goto a
	}
rP:
	Dv = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < Dv {
		goto ed
	}
	Dw = Dv + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = Dw
	if Dw != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ed:
	aAj = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aAk = m.G16
	Dx = m.G1
	Dy = *(*int32)(unsafe.Add(a, uint32(Dx)+uint32(_consts[107])))
	Dz = *(*int32)(unsafe.Add(a, uint32(Dx)+uint32(_consts[40])))
	if aAj != aAk {
		goto rQ
	}
	aAl = m.Env.PyDict_SetItem(m, aJ, Dz, Dy)
	a = m.M
	DA = aAl
rR:
	DB = 0
	if DB <= DA {
		goto rS
	}
	c = 0
	d = e5
	e = 230
	f = DB
	g = cS
	h = aJ
	goto a
rQ:
	aAm = m.Env.PyObject_SetItem(m, aJ, Dz, Dy)
	a = m.M
	DA = aAm
	goto rR
rS:
	aAn = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aAo = m.G16
	DC = m.G1
	DD = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[108])))
	DE = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[42])))
	if aAn != aAo {
		goto rT
	}
	aAp = m.Env.PyDict_SetItem(m, aJ, DE, DD)
	a = m.M
	DF = aAp
rU:
	pF = 0
	if pF <= DF {
		goto rV
	}
	c = 0
	d = e5
	e = 231
	f = pF
	g = cS
	h = aJ
	goto a
rT:
	aAq = m.Env.PyObject_SetItem(m, aJ, DE, DD)
	a = m.M
	DF = aAq
	goto rU
rV:
	aAr = m.G1
	aAs = *(*int32)(unsafe.Add(a, uint32(aAr)+uint32(_consts[106])))
	i6 = Fn11350(m, e5, aAs, cS, aJ)
	a = m.M
	if i6 == 0 {
		c = 0
		d = e5
		e = oa
		f = pF
		g = cS
		h = aJ
		goto a
	}
	aAt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i6)
	a = m.M
	DG = m.G1
	aAu = *(*int32)(unsafe.Add(a, uint32(DG)+uint32(_consts[1])))
	aAv = *(*int32)(unsafe.Add(a, uint32(DG)+uint32(_consts[106])))
	aAw = m.Env.PyDict_SetItem(m, aAu, aAv, i6)
	a = m.M
	if !(0 <= aAw) {
		c = 0
		d = e5
		e = oa
		f = i6
		g = cS
		h = aJ
		goto a
	}
	DH = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < DH {
		goto ee
	}
	DI = DH + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = DI
	if DI != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
ee:
	DJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < DJ {
		goto ef
	}
	DK = DJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = DK
	if DK != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ef:
	DL = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < DL {
		goto eg
	}
	DM = DL + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = DM
	if DM != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
eg:
	DN = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < DN {
		goto eh
	}
	DO = DN + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = DO
	if DO != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
eh:
	aAx = m.G1
	aAy = *(*int32)(unsafe.Add(a, uint32(aAx)+uint32(_consts[55])))
	kC = Fn11347(m, aAy)
	a = m.M
	if kC == 0 {
		r = 1
		q = b
		s = 234
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kC
	bE = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bE == 0 {
		gt = 234
		gu = kC
		goto p
	}
	DP = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < DP {
		goto ei
	}
	DQ = DP + -1
	*(*int32)(unsafe.Add(a, uint32(kC))) = DQ
	if DQ != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, kC)
	a = m.M
ei:
	DR = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < DR {
		goto rW
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = DR + 1
rW:
	ob = 234
	aK = Fn11351(m, bE)
	a = m.M
	if aK == 0 {
		iG = bE
		j5 = ob
		goto v
	}
	DS = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < DS {
		goto ej
	}
	DT = DS + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = DT
	if DT != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ej:
	dq = Fn11352(m, aK)
	a = m.M
	if dq == 0 {
		aqn = bE
		aqo = ob
		aqp = aK
		goto bX
	}
	DU = m.G1
	DV = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[109])))
	aAz = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[37])))
	ag = Fn11349(m, dq, aK, DV, DV, aAz)
	a = m.M
	if ag == 0 {
		aqi = bE
		aqj = ob
		aqk = dq
		aql = aK
		goto bY
	}
	if aK == bE {
		goto rX
	}
	aAA = m.G1
	aAB = m.Env.PyDict_SetItemString(m, ag, aAA+96495, bE)
	a = m.M
	if !(0 <= aAB) {
		c = 0
		d = bE
		e = ob
		f = ag
		g = dq
		h = aK
		goto a
	}
rX:
	DW = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < DW {
		goto ek
	}
	DX = DW + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = DX
	if DX != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ek:
	aAC = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aAD = m.G16
	DY = m.G1
	DZ = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[110])))
	D0 = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[40])))
	if aAC != aAD {
		goto rY
	}
	aAE = m.Env.PyDict_SetItem(m, ag, D0, DZ)
	a = m.M
	D1 = aAE
rZ:
	pG = 0
	if pG <= D1 {
		goto r0
	}
	t = pG
	u = 235
	v = ag
	w = dq
	x = aK
	goto d
rY:
	aAF = m.Env.PyObject_SetItem(m, ag, D0, DZ)
	a = m.M
	D1 = aAF
	goto rZ
r0:
	ie = m.Env.PyDict_New(m)
	a = m.M
	if ie == 0 {
		t = pG
		u = 237
		v = ag
		w = dq
		x = aK
		goto d
	}
	D2 = m.G1
	aAG = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[34])))
	aAH = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[41])))
	aAI = m.Env.PyDict_SetItem(m, ie, aAG, aAH)
	a = m.M
	if aAI < 0 {
		goto b0
	}
	mz = m.G1
	aAJ = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[111])))
	aAK = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[37])))
	aAL = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[1])))
	aAM = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[112])))
	hx = Fn11348(m, mz+933968, aAJ, aAK, aAL, aAM)
	a = m.M
	if hx == 0 {
		goto b0
	}
	aAN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hx)+76)) = ie
	mA = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < mA {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ie))) = mA + 1
	if mA == 1073741823 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ie))) = mA
	if mA != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
aq:
	aAO = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aAP = m.G16
	aAQ = m.G1
	D3 = *(*int32)(unsafe.Add(a, uint32(aAQ)+uint32(_consts[50])))
	if aAO != aAP {
		goto r1
	}
	aAR = m.Env.PyDict_SetItem(m, ag, D3, hx)
	a = m.M
	D4 = aAR
r2:
	if 0 <= D4 {
		goto r3
	}
	t = hx
	u = 237
	v = ag
	w = dq
	x = aK
	goto d
r1:
	aAS = m.Env.PyObject_SetItem(m, ag, D3, hx)
	a = m.M
	D4 = aAS
	goto r2
r3:
	D5 = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < D5 {
		goto el
	}
	D6 = D5 + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = D6
	if D6 != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
el:
	D7 = 234
	aAT = m.G1
	aAU = *(*int32)(unsafe.Add(a, uint32(aAT)+uint32(_consts[109])))
	i7 = Fn11350(m, dq, aAU, aK, ag)
	a = m.M
	if i7 == 0 {
		t = 0
		u = D7
		v = ag
		w = dq
		x = aK
		goto d
	}
	aAV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i7)
	a = m.M
	D8 = m.G1
	aAW = *(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[1])))
	aAX = *(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[109])))
	aAY = m.Env.PyDict_SetItem(m, aAW, aAX, i7)
	a = m.M
	if !(0 <= aAY) {
		t = i7
		u = D7
		v = ag
		w = dq
		x = aK
		goto d
	}
	D9 = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < D9 {
		goto em
	}
	Ea = D9 + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = Ea
	if Ea != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
em:
	Eb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < Eb {
		goto en
	}
	Ec = Eb + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = Ec
	if Ec != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
en:
	Ed = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < Ed {
		goto eo
	}
	Ee = Ed + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = Ee
	if Ee != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
eo:
	Ef = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < Ef {
		goto ep
	}
	Eg = Ef + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = Eg
	if Eg != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ep:
	aAZ = m.G1
	aA0 = *(*int32)(unsafe.Add(a, uint32(aAZ)+uint32(_consts[55])))
	kD = Fn11347(m, aA0)
	a = m.M
	if kD == 0 {
		r = 1
		q = b
		s = 242
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kD
	bF = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bF == 0 {
		ab = b
		ac = 242
		ad = kD
		goto g
	}
	Eh = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < Eh {
		goto eq
	}
	Ei = Eh + -1
	*(*int32)(unsafe.Add(a, uint32(kD))) = Ei
	if Ei != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, kD)
	a = m.M
eq:
	Ej = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < Ej {
		goto r4
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = Ej + 1
r4:
	dr = Fn11351(m, bF)
	a = m.M
	if dr == 0 {
		iF = 242
		h2 = bF
		goto s
	}
	Ek = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < Ek {
		goto er
	}
	El = Ek + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = El
	if El != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
er:
	fK = Fn11352(m, dr)
	a = m.M
	if fK == 0 {
		cC = 242
		cD = dr
		cE = bF
		goto i
	}
	Em = m.G1
	En = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[113])))
	aA1 = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[37])))
	eh = Fn11349(m, fK, dr, En, En, aA1)
	a = m.M
	if eh == 0 {
		t = 0
		u = 242
		v = dr
		w = bF
		x = fK
		goto d
	}
	if dr == bF {
		goto r5
	}
	aA2 = m.G1
	aA3 = m.Env.PyDict_SetItemString(m, eh, aA2+96495, bF)
	a = m.M
	if !(0 <= aA3) {
		t = eh
		u = 242
		v = dr
		w = bF
		x = fK
		goto d
	}
r5:
	Eo = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < Eo {
		goto es
	}
	Ep = Eo + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = Ep
	if Ep != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
es:
	aA4 = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	aA5 = m.G16
	Eq = m.G1
	Er = *(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[114])))
	Es = *(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[42])))
	if aA4 != aA5 {
		goto r6
	}
	aA6 = m.Env.PyDict_SetItem(m, eh, Es, Er)
	a = m.M
	Et = aA6
r7:
	pH = 0
	if pH <= Et {
		goto r8
	}
	t = eh
	u = 243
	v = dr
	w = pH
	x = fK
	goto d
r6:
	aA7 = m.Env.PyObject_SetItem(m, eh, Es, Er)
	a = m.M
	Et = aA7
	goto r7
r8:
	aA8 = m.G1
	aA9 = *(*int32)(unsafe.Add(a, uint32(aA8)+uint32(_consts[113])))
	i8 = Fn11350(m, fK, aA9, dr, eh)
	a = m.M
	if i8 == 0 {
		t = eh
		u = 242
		v = dr
		w = pH
		x = fK
		goto d
	}
	aBa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i8)
	a = m.M
	Eu = m.G1
	aBb = *(*int32)(unsafe.Add(a, uint32(Eu)+uint32(_consts[1])))
	aBc = *(*int32)(unsafe.Add(a, uint32(Eu)+uint32(_consts[113])))
	aBd = m.Env.PyDict_SetItem(m, aBb, aBc, i8)
	a = m.M
	if !(0 <= aBd) {
		t = eh
		u = 242
		v = dr
		w = i8
		x = fK
		goto d
	}
	Ev = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < Ev {
		goto et
	}
	Ew = Ev + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = Ew
	if Ew != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
et:
	Ex = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < Ex {
		goto eu
	}
	Ey = Ex + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = Ey
	if Ey != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
eu:
	Ez = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < Ez {
		goto ev
	}
	EA = Ez + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = EA
	if EA != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
ev:
	EB = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < EB {
		goto ew
	}
	EC = EB + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = EC
	if EC != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
ew:
	aBe = m.G1
	aBf = *(*int32)(unsafe.Add(a, uint32(aBe)+uint32(_consts[55])))
	kE = Fn11347(m, aBf)
	a = m.M
	if kE == 0 {
		r = 1
		q = b
		s = 246
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kE
	aL = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aL == 0 {
		pI = 0
		t = pI
		u = 246
		v = kE
		w = pI
		x = pI
		goto d
	}
	ED = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < ED {
		goto ex
	}
	EE = ED + -1
	*(*int32)(unsafe.Add(a, uint32(kE))) = EE
	if EE != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, kE)
	a = m.M
ex:
	EF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < EF {
		goto r9
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = EF + 1
r9:
	ds = Fn11351(m, aL)
	a = m.M
	if ds == 0 {
		EG = 0
		t = EG
		u = 246
		v = aL
		w = EG
		x = aL
		goto d
	}
	EH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < EH {
		goto ey
	}
	EI = EH + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = EI
	if EI != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ey:
	fL = Fn11352(m, ds)
	a = m.M
	if fL == 0 {
		E = ds
		F = b
		G = 246
		H = aL
		goto f
	}
	EJ = m.G1
	EK = *(*int32)(unsafe.Add(a, uint32(EJ)+uint32(_consts[115])))
	aBg = *(*int32)(unsafe.Add(a, uint32(EJ)+uint32(_consts[37])))
	ei = Fn11349(m, fL, ds, EK, EK, aBg)
	a = m.M
	if ei == 0 {
		t = ds
		u = 246
		v = fL
		w = 0
		x = aL
		goto d
	}
	if ds == aL {
		goto sa
	}
	aBh = m.G1
	aBi = m.Env.PyDict_SetItemString(m, ei, aBh+96495, aL)
	a = m.M
	if !(0 <= aBi) {
		t = ds
		u = 246
		v = fL
		w = ei
		x = aL
		goto d
	}
sa:
	EL = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < EL {
		goto ez
	}
	EM = EL + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = EM
	if EM != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ez:
	aBj = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	aBk = m.G16
	EN = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[116])))
	EP = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[42])))
	if aBj != aBk {
		goto sb
	}
	aBl = m.Env.PyDict_SetItem(m, ei, EP, EO)
	a = m.M
	EQ = aBl
sc:
	pJ = 0
	if pJ <= EQ {
		goto sd
	}
	t = ds
	u = 247
	v = fL
	w = ei
	x = pJ
	goto d
sb:
	aBm = m.Env.PyObject_SetItem(m, ei, EP, EO)
	a = m.M
	EQ = aBm
	goto sc
sd:
	aBn = m.G1
	aBo = *(*int32)(unsafe.Add(a, uint32(aBn)+uint32(_consts[115])))
	i9 = Fn11350(m, fL, aBo, ds, ei)
	a = m.M
	if i9 == 0 {
		t = ds
		u = 246
		v = fL
		w = ei
		x = pJ
		goto d
	}
	aBp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i9)
	a = m.M
	ER = m.G1
	aBq = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[1])))
	aBr = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[115])))
	aBs = m.Env.PyDict_SetItem(m, aBq, aBr, i9)
	a = m.M
	if !(0 <= aBs) {
		t = ds
		u = 246
		v = fL
		w = ei
		x = i9
		goto d
	}
	ES = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < ES {
		goto eA
	}
	ET = ES + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = ET
	if ET != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
eA:
	EU = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < EU {
		goto eB
	}
	EV = EU + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = EV
	if EV != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
eB:
	EW = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < EW {
		goto eC
	}
	EX = EW + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = EX
	if EX != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
eC:
	EY = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < EY {
		goto eD
	}
	EZ = EY + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = EZ
	if EZ != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
eD:
	aBt = m.G1
	aBu = *(*int32)(unsafe.Add(a, uint32(aBt)+uint32(_consts[55])))
	kF = Fn11347(m, aBu)
	a = m.M
	if kF == 0 {
		r = 1
		q = b
		s = 250
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kF
	aM = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aM == 0 {
		E = kF
		F = b
		G = 250
		H = 0
		goto f
	}
	E0 = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < E0 {
		goto eE
	}
	E1 = E0 + -1
	*(*int32)(unsafe.Add(a, uint32(kF))) = E1
	if E1 != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, kF)
	a = m.M
eE:
	E2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < E2 {
		goto se
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = E2 + 1
se:
	oc = 250
	dt = Fn11351(m, aM)
	a = m.M
	if dt == 0 {
		E3 = 0
		t = aM
		u = oc
		v = aM
		w = E3
		x = E3
		goto d
	}
	E4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < E4 {
		goto eF
	}
	E5 = E4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = E5
	if E5 != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
eF:
	fM = Fn11352(m, dt)
	a = m.M
	if fM == 0 {
		cC = oc
		cD = aM
		cE = dt
		goto i
	}
	E6 = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[117])))
	aBv = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[37])))
	ej = Fn11349(m, fM, dt, E7, E7, aBv)
	a = m.M
	if ej == 0 {
		t = fM
		u = oc
		v = aM
		w = dt
		x = 0
		goto d
	}
	if dt == aM {
		goto sf
	}
	aBw = m.G1
	aBx = m.Env.PyDict_SetItemString(m, ej, aBw+96495, aM)
	a = m.M
	if aBx < 0 {
		t = fM
		u = oc
		v = aM
		w = dt
		x = ej
		goto d
	}
sf:
	E8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < E8 {
		goto eG
	}
	E9 = E8 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = E9
	if E9 != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
eG:
	aBy = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	aBz = m.G16
	Fa = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(Fa)+uint32(_consts[118])))
	Fc = *(*int32)(unsafe.Add(a, uint32(Fa)+uint32(_consts[42])))
	if aBy != aBz {
		goto sg
	}
	aBA = m.Env.PyDict_SetItem(m, ej, Fc, Fb)
	a = m.M
	Fd = aBA
sh:
	if 0 <= Fd {
		goto si
	}
	y = fM
	z = b
	A = 251
	B = dt
	C = ej
	goto e
sg:
	aBB = m.Env.PyObject_SetItem(m, ej, Fc, Fb)
	a = m.M
	Fd = aBB
	goto sh
si:
	aBC = m.G1
	aBD = *(*int32)(unsafe.Add(a, uint32(aBC)+uint32(_consts[117])))
	ja = Fn11350(m, fM, aBD, dt, ej)
	a = m.M
	if ja == 0 {
		y = fM
		z = b
		A = 250
		B = dt
		C = ej
		goto e
	}
	aBE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ja)
	a = m.M
	Fe = m.G1
	aBF = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[1])))
	aBG = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[117])))
	aBH = m.Env.PyDict_SetItem(m, aBF, aBG, ja)
	a = m.M
	if !(0 <= aBH) {
		t = fM
		u = 250
		v = ja
		w = dt
		x = ej
		goto d
	}
	Ff = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < Ff {
		goto eH
	}
	Fg = Ff + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = Fg
	if Fg != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
eH:
	Fh = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < Fh {
		goto eI
	}
	Fi = Fh + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = Fi
	if Fi != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
eI:
	Fj = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < Fj {
		goto eJ
	}
	Fk = Fj + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = Fk
	if Fk != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
eJ:
	Fl = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < Fl {
		goto eK
	}
	Fm = Fl + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = Fm
	if Fm != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
eK:
	aBI = m.G1
	aBJ = *(*int32)(unsafe.Add(a, uint32(aBI)+uint32(_consts[56])))
	kG = Fn11347(m, aBJ)
	a = m.M
	if kG == 0 {
		r = 1
		q = b
		s = 254
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kG
	aN = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aN != 0 {
		goto sj
	}
	Fq = 0
	Fr = kG
sk:
	y = Fq
	z = b
	A = 254
	B = Fr
	C = 0
	goto e
sl:
	Fs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < Fs {
		goto eL
	}
	Ft = Fs + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = Ft
	if Ft != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
eL:
	du = Fn11352(m, aO)
	a = m.M
	if du != 0 {
		goto sm
	}
	E = aN
	F = b
	G = 254
	H = aO
	goto f
sj:
	Fn = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < Fn {
		goto eM
	}
	Fo = Fn + -1
	*(*int32)(unsafe.Add(a, uint32(kG))) = Fo
	if Fo != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, kG)
	a = m.M
eM:
	Fp = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < Fp {
		goto sn
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = Fp + 1
sn:
	aO = Fn11351(m, aN)
	a = m.M
	if aO != 0 {
		goto sl
	}
	Fq = aN
	Fr = aN
	goto sk
sm:
	Fu = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[119])))
	aBK = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[37])))
	bG = Fn11349(m, du, aO, Fv, Fv, aBK)
	a = m.M
	if bG == 0 {
		y = aN
		z = b
		A = 254
		B = du
		C = aO
		goto e
	}
	if aO == aN {
		goto so
	}
	aBL = m.G1
	aBM = m.Env.PyDict_SetItemString(m, bG, aBL+96495, aN)
	a = m.M
	if !(0 <= aBM) {
		t = aN
		u = 254
		v = bG
		w = du
		x = aO
		goto d
	}
so:
	Fw = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < Fw {
		goto eN
	}
	Fx = Fw + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = Fx
	if Fx != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
eN:
	gJ = m.Env.PyList_New(m, int32(0))
	a = m.M
	if gJ == 0 {
		t = 0
		u = 254
		v = bG
		w = du
		x = aO
		goto d
	}
	hy = m.Env.PyDict_New(m)
	a = m.M
	if hy == 0 {
		t = gJ
		u = 255
		v = bG
		w = du
		x = aO
		goto d
	}
	Fy = m.G1
	aBN = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[120])))
	aBO = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[14])))
	aBP = m.Env.PyDict_SetItem(m, hy, aBN, aBO)
	a = m.M
	if aBP < 0 {
		goto Z
	}
	Fz = m.G1
	aBQ = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[34])))
	aBR = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[44])))
	aBS = m.Env.PyDict_SetItem(m, hy, aBQ, aBR)
	a = m.M
	if aBS < 0 {
		goto Z
	}
	mB = m.G1
	aBT = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[121])))
	aBU = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[37])))
	aBV = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[1])))
	aBW = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[122])))
	gK = Fn11348(m, mB+933984, aBT, aBU, aBV, aBW)
	a = m.M
	if gK == 0 {
		goto Z
	}
	aBX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gK)
	a = m.M
	aBY = m.Env.PyList_Append(m, gJ, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gK)+76)) = hy
	mC = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < mC {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(hy))) = mC + 1
	if mC == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(hy))) = mC
	if mC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
ar:
	aBZ = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	aB0 = m.G16
	aB1 = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(aB1)+uint32(_consts[47])))
	if aBZ != aB0 {
		goto sp
	}
	aB2 = m.Env.PyDict_SetItem(m, bG, FA, gK)
	a = m.M
	FB = aB2
sq:
	FC = 0
	if FC <= FB {
		goto sr
	}
	j = gJ
	k = FC
	i = gK
	l = 255
	n = bG
	o = du
	p = aO
	goto b
sp:
	aB3 = m.Env.PyObject_SetItem(m, bG, FA, gK)
	a = m.M
	FB = aB3
	goto sq
sr:
	FD = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < FD {
		goto eO
	}
	FE = FD + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = FE
	if FE != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
eO:
	aB4 = m.G1
	aB5 = *(*int32)(unsafe.Add(a, uint32(aB4)+uint32(_consts[119])))
	ig = Fn11350(m, du, aB5, aO, bG)
	a = m.M
	if ig == 0 {
		t = gJ
		u = 254
		v = bG
		w = du
		x = aO
		goto d
	}
	aB6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ig)
	a = m.M
	Fn11353(m, gJ, ig)
	a = m.M
	FF = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < FF {
		goto eP
	}
	FG = FF + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = FG
	if FG != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
eP:
	FH = 0
	FI = m.G1
	aB7 = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[1])))
	aB8 = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[119])))
	aB9 = m.Env.PyDict_SetItem(m, aB7, aB8, ig)
	a = m.M
	if !(FH <= aB9) {
		j = FH
		k = 0
		i = ig
		l = 254
		n = bG
		o = du
		p = aO
		goto b
	}
	FJ = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < FJ {
		goto eQ
	}
	FK = FJ + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = FK
	if FK != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
eQ:
	FL = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < FL {
		goto eR
	}
	FM = FL + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = FM
	if FM != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
eR:
	FN = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < FN {
		goto eS
	}
	FO = FN + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = FO
	if FO != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
eS:
	FP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < FP {
		goto eT
	}
	FQ = FP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = FQ
	if FQ != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
eT:
	aCa = m.G1
	aCb = *(*int32)(unsafe.Add(a, uint32(aCa)+uint32(_consts[119])))
	kH = Fn11347(m, aCb)
	a = m.M
	if kH == 0 {
		r = 1
		q = b
		s = 259
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kH
	bH = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bH == 0 {
		ab = b
		ac = 259
		ad = kH
		goto g
	}
	FR = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < FR {
		goto eU
	}
	FS = FR + -1
	*(*int32)(unsafe.Add(a, uint32(kH))) = FS
	if FS != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, kH)
	a = m.M
eU:
	FT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < FT {
		goto ss
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = FT + 1
ss:
	cT = Fn11351(m, bH)
	a = m.M
	if cT == 0 {
		iF = 259
		h2 = bH
		goto s
	}
	FU = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < FU {
		goto eV
	}
	FV = FU + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = FV
	if FV != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
eV:
	e6 = Fn11352(m, cT)
	a = m.M
	if e6 == 0 {
		cC = 259
		cD = cT
		cE = bH
		goto i
	}
	FW = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[123])))
	aCc = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[37])))
	aP = Fn11349(m, e6, cT, FX, FX, aCc)
	a = m.M
	if aP == 0 {
		t = 0
		u = 259
		v = cT
		w = bH
		x = e6
		goto d
	}
	if cT == bH {
		goto st
	}
	FY = 0
	aCd = m.G1
	aCe = m.Env.PyDict_SetItemString(m, aP, aCd+96495, bH)
	a = m.M
	if !(FY <= aCe) {
		j = FY
		k = 0
		i = aP
		l = 259
		n = cT
		o = bH
		p = e6
		goto b
	}
st:
	FZ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < FZ {
		goto eW
	}
	F0 = FZ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = F0
	if F0 != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
eW:
	aCf = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	aCg = m.G16
	F1 = m.G1
	F2 = *(*int32)(unsafe.Add(a, uint32(F1)+uint32(_consts[124])))
	F3 = *(*int32)(unsafe.Add(a, uint32(F1)+uint32(_consts[40])))
	if aCf != aCg {
		goto su
	}
	aCh = m.Env.PyDict_SetItem(m, aP, F3, F2)
	a = m.M
	F4 = aCh
sv:
	F5 = 0
	if F5 <= F4 {
		goto sw
	}
	fx = F5
	fy = aP
	fz = 260
	fA = cT
	fB = e6
	goto n
su:
	aCi = m.Env.PyObject_SetItem(m, aP, F3, F2)
	a = m.M
	F4 = aCi
	goto sv
sw:
	aCj = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	aCk = m.G16
	F6 = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(F6)+uint32(_consts[125])))
	F8 = *(*int32)(unsafe.Add(a, uint32(F6)+uint32(_consts[42])))
	if aCj != aCk {
		goto sx
	}
	aCl = m.Env.PyDict_SetItem(m, aP, F8, F7)
	a = m.M
	F9 = aCl
sy:
	pK = 0
	if pK <= F9 {
		goto sz
	}
	fx = pK
	fy = aP
	fz = 261
	fA = cT
	fB = e6
	goto n
sx:
	aCm = m.Env.PyObject_SetItem(m, aP, F8, F7)
	a = m.M
	F9 = aCm
	goto sy
sz:
	aCn = m.G1
	aCo = *(*int32)(unsafe.Add(a, uint32(aCn)+uint32(_consts[123])))
	jb = Fn11350(m, e6, aCo, cT, aP)
	a = m.M
	if jb == 0 {
		fx = pK
		fy = aP
		fz = 259
		fA = cT
		fB = e6
		goto n
	}
	aCp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jb)
	a = m.M
	Ga = 0
	Gb = m.G1
	aCq = *(*int32)(unsafe.Add(a, uint32(Gb)+uint32(_consts[1])))
	aCr = *(*int32)(unsafe.Add(a, uint32(Gb)+uint32(_consts[123])))
	aCs = m.Env.PyDict_SetItem(m, aCq, aCr, jb)
	a = m.M
	if !(Ga <= aCs) {
		j = 0
		k = Ga
		i = aP
		l = 259
		n = cT
		o = jb
		p = e6
		goto b
	}
	Gc = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < Gc {
		goto eX
	}
	Gd = Gc + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = Gd
	if Gd != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, jb)
	a = m.M
eX:
	Ge = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < Ge {
		goto eY
	}
	Gf = Ge + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = Gf
	if Gf != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
eY:
	Gg = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < Gg {
		goto eZ
	}
	Gh = Gg + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = Gh
	if Gh != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
eZ:
	Gi = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < Gi {
		goto e0
	}
	Gj = Gi + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = Gj
	if Gj != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
e0:
	aCt = m.G1
	aCu = *(*int32)(unsafe.Add(a, uint32(aCt)+uint32(_consts[119])))
	kI = Fn11347(m, aCu)
	a = m.M
	if kI == 0 {
		r = 1
		q = b
		s = 264
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kI
	aQ = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aQ == 0 {
		pL = 0
		t = pL
		u = 264
		v = kI
		w = pL
		x = pL
		goto d
	}
	Gk = *(*int32)(unsafe.Add(a, uint32(kI)))
	if 1073741823 < Gk {
		goto e1
	}
	Gl = Gk + -1
	*(*int32)(unsafe.Add(a, uint32(kI))) = Gl
	if Gl != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, kI)
	a = m.M
e1:
	Gm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Gm {
		goto sA
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Gm + 1
sA:
	cU = Fn11351(m, aQ)
	a = m.M
	if cU == 0 {
		Gn = 0
		t = Gn
		u = 264
		v = aQ
		w = Gn
		x = aQ
		goto d
	}
	Go = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Go {
		goto e2
	}
	Gp = Go + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Gp
	if Gp != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
e2:
	Gq = 0
	e7 = Fn11352(m, cU)
	a = m.M
	if e7 == 0 {
		de = Gq
		df = cU
		dg = 264
		dh = aQ
		goto j
	}
	Gr = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(Gr)+uint32(_consts[126])))
	aCv = *(*int32)(unsafe.Add(a, uint32(Gr)+uint32(_consts[37])))
	aR = Fn11349(m, e7, cU, Gs, Gs, aCv)
	a = m.M
	if aR == 0 {
		no = Gq
		np = cU
		nq = 264
		nr = e7
		ns = aQ
		goto D
	}
	if cU == aQ {
		goto sB
	}
	Gt = 0
	aCw = m.G1
	aCx = m.Env.PyDict_SetItemString(m, aR, aCw+96495, aQ)
	a = m.M
	if !(Gt <= aCx) {
		j = 0
		k = Gt
		i = cU
		l = 264
		n = e7
		o = aR
		p = aQ
		goto b
	}
sB:
	Gu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Gu {
		goto e3
	}
	Gv = Gu + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Gv
	if Gv != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
e3:
	aCy = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aCz = m.G16
	Gw = m.G1
	Gx = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[127])))
	Gy = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[40])))
	if aCy != aCz {
		goto sC
	}
	aCA = m.Env.PyDict_SetItem(m, aR, Gy, Gx)
	a = m.M
	Gz = aCA
sD:
	GA = 0
	if GA <= Gz {
		goto sE
	}
	cF = cU
	cG = 265
	cH = e7
	cI = aR
	cJ = GA
	goto h
sC:
	aCB = m.Env.PyObject_SetItem(m, aR, Gy, Gx)
	a = m.M
	Gz = aCB
	goto sD
sE:
	aCC = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aCD = m.G16
	GB = m.G1
	GC = *(*int32)(unsafe.Add(a, uint32(GB)+uint32(_consts[128])))
	GD = *(*int32)(unsafe.Add(a, uint32(GB)+uint32(_consts[42])))
	if aCC != aCD {
		goto sF
	}
	aCE = m.Env.PyDict_SetItem(m, aR, GD, GC)
	a = m.M
	GE = aCE
sG:
	pM = 0
	if pM <= GE {
		goto sH
	}
	cF = cU
	cG = 266
	cH = e7
	cI = aR
	cJ = pM
	goto h
sF:
	aCF = m.Env.PyObject_SetItem(m, aR, GD, GC)
	a = m.M
	GE = aCF
	goto sG
sH:
	aCG = m.G1
	aCH = *(*int32)(unsafe.Add(a, uint32(aCG)+uint32(_consts[126])))
	jc = Fn11350(m, e7, aCH, cU, aR)
	a = m.M
	if jc == 0 {
		cF = cU
		cG = 264
		cH = e7
		cI = aR
		cJ = pM
		goto h
	}
	aCI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jc)
	a = m.M
	GF = 0
	GG = m.G1
	aCJ = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[1])))
	aCK = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[126])))
	aCL = m.Env.PyDict_SetItem(m, aCJ, aCK, jc)
	a = m.M
	if !(GF <= aCL) {
		j = 0
		k = GF
		i = cU
		l = 264
		n = e7
		o = aR
		p = jc
		goto b
	}
	GH = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < GH {
		goto e4
	}
	GI = GH + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = GI
	if GI != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
e4:
	GJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < GJ {
		goto e5
	}
	GK = GJ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = GK
	if GK != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
e5:
	GL = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < GL {
		goto e6
	}
	GM = GL + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = GM
	if GM != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
e6:
	GN = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < GN {
		goto e7
	}
	GO = GN + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = GO
	if GO != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
e7:
	aCM = m.G1
	aCN = *(*int32)(unsafe.Add(a, uint32(aCM)+uint32(_consts[119])))
	kJ = Fn11347(m, aCN)
	a = m.M
	if kJ == 0 {
		r = 1
		q = b
		s = 269
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kJ
	GP = 0
	bI = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bI == 0 {
		de = GP
		df = kJ
		dg = 269
		dh = 0
		goto j
	}
	GQ = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < GQ {
		goto e8
	}
	GR = GQ + -1
	*(*int32)(unsafe.Add(a, uint32(kJ))) = GR
	if GR != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, kJ)
	a = m.M
e8:
	GS = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < GS {
		goto sI
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = GS + 1
sI:
	cV = Fn11351(m, bI)
	a = m.M
	if cV == 0 {
		sr = GP
		ss = 269
		oD = bI
		goto aa
	}
	GT = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < GT {
		goto e9
	}
	GU = GT + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = GU
	if GU != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
e9:
	e8 = Fn11352(m, cV)
	a = m.M
	if e8 == 0 {
		GV = 0
		t = GV
		u = 269
		v = bI
		w = cV
		x = GV
		goto d
	}
	od = 269
	GW = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[129])))
	aCO = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[37])))
	aS = Fn11349(m, e8, cV, GX, GX, aCO)
	a = m.M
	if aS == 0 {
		l8 = e8
		l9 = od
		ma = bI
		mb = cV
		goto z
	}
	if cV == bI {
		goto sJ
	}
	GY = 0
	aCP = m.G1
	aCQ = m.Env.PyDict_SetItemString(m, aS, aCP+96495, bI)
	a = m.M
	if !(GY <= aCQ) {
		j = 0
		k = GY
		i = e8
		l = od
		n = bI
		o = cV
		p = aS
		goto b
	}
sJ:
	GZ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < GZ {
		goto fa
	}
	G2 = GZ + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = G2
	if G2 != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
fa:
	aCR = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aCS = m.G16
	G4 = m.G1
	Ha = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[130])))
	Hb = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[40])))
	if aCR != aCS {
		goto sK
	}
	aCT = m.Env.PyDict_SetItem(m, aS, Hb, Ha)
	a = m.M
	Hc = aCT
sL:
	Hd = 0
	if Hd <= Hc {
		goto sM
	}
	me = Hd
	mf = e8
	mg = 270
	mh = cV
	mi = aS
	goto y
sK:
	aCU = m.Env.PyObject_SetItem(m, aS, Hb, Ha)
	a = m.M
	Hc = aCU
	goto sL
sM:
	aCV = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aCW = m.G16
	He = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(He)+uint32(_consts[131])))
	Hg = *(*int32)(unsafe.Add(a, uint32(He)+uint32(_consts[42])))
	if aCV != aCW {
		goto sN
	}
	aCX = m.Env.PyDict_SetItem(m, aS, Hg, Hf)
	a = m.M
	Hh = aCX
sO:
	pN = 0
	if pN <= Hh {
		goto sP
	}
	me = pN
	mf = e8
	mg = 271
	mh = cV
	mi = aS
	goto y
sN:
	aCY = m.Env.PyObject_SetItem(m, aS, Hg, Hf)
	a = m.M
	Hh = aCY
	goto sO
sP:
	aCZ = m.G1
	aC0 = *(*int32)(unsafe.Add(a, uint32(aCZ)+uint32(_consts[129])))
	jd = Fn11350(m, e8, aC0, cV, aS)
	a = m.M
	if jd == 0 {
		lX = pN
		lY = e8
		lZ = od
		l1 = cV
		l2 = aS
		goto B
	}
	aC1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jd)
	a = m.M
	Hi = 0
	Hj = m.G1
	aC2 = *(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[1])))
	aC3 = *(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[129])))
	aC4 = m.Env.PyDict_SetItem(m, aC2, aC3, jd)
	a = m.M
	if !(Hi <= aC4) {
		j = 0
		k = Hi
		i = e8
		l = od
		n = jd
		o = cV
		p = aS
		goto b
	}
	Hk = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < Hk {
		goto fb
	}
	Hl = Hk + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = Hl
	if Hl != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
fb:
	Hm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Hm {
		goto fc
	}
	Hn = Hm + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = Hn
	if Hn != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
fc:
	Ho = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < Ho {
		goto fd
	}
	Hp = Ho + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = Hp
	if Hp != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
fd:
	Hq = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < Hq {
		goto fe
	}
	Hr = Hq + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = Hr
	if Hr != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
fe:
	aC5 = m.G1
	aC6 = *(*int32)(unsafe.Add(a, uint32(aC5)+uint32(_consts[55])))
	kK = Fn11347(m, aC6)
	a = m.M
	if kK == 0 {
		r = 1
		q = b
		s = 274
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kK
	bJ = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bJ == 0 {
		gt = 274
		gu = kK
		goto p
	}
	Hs = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < Hs {
		goto ff
	}
	Ht = Hs + -1
	*(*int32)(unsafe.Add(a, uint32(kK))) = Ht
	if Ht != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, kK)
	a = m.M
ff:
	Hu = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < Hu {
		goto sQ
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Hu + 1
sQ:
	oe = 274
	dv = Fn11351(m, bJ)
	a = m.M
	if dv == 0 {
		oC = bJ
		sq = oe
		goto ab
	}
	Hv = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < Hv {
		goto fg
	}
	Hw = Hv + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Hw
	if Hw != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
fg:
	pO = 0
	fN = Fn11352(m, dv)
	a = m.M
	if fN == pO {
		sm = pO
		sn = bJ
		so = oe
		sp = dv
		goto ac
	}
	Hx = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(Hx)+uint32(_consts[132])))
	aC7 = *(*int32)(unsafe.Add(a, uint32(Hx)+uint32(_consts[37])))
	ek = Fn11349(m, fN, dv, Hy, Hy, aC7)
	a = m.M
	if ek == 0 {
		iA = pO
		iB = bJ
		iC = oe
		iD = fN
		iE = dv
		goto t
	}
	if dv == bJ {
		goto sR
	}
	Hz = 0
	aC8 = m.G1
	aC9 = m.Env.PyDict_SetItemString(m, ek, aC8+96495, bJ)
	a = m.M
	if !(Hz <= aC9) {
		j = 0
		k = Hz
		i = bJ
		l = oe
		n = ek
		o = fN
		p = dv
		goto b
	}
sR:
	HA = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < HA {
		goto fh
	}
	HB = HA + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = HB
	if HB != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
fh:
	aDa = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	aDb = m.G16
	HC = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(HC)+uint32(_consts[133])))
	HE = *(*int32)(unsafe.Add(a, uint32(HC)+uint32(_consts[42])))
	if aDa != aDb {
		goto sS
	}
	aDc = m.Env.PyDict_SetItem(m, ek, HE, HD)
	a = m.M
	HF = aDc
sT:
	pP = 0
	if pP <= HF {
		goto sU
	}
	t = pP
	u = 275
	v = ek
	w = fN
	x = dv
	goto d
sS:
	aDd = m.Env.PyObject_SetItem(m, ek, HE, HD)
	a = m.M
	HF = aDd
	goto sT
sU:
	aDe = m.G1
	aDf = *(*int32)(unsafe.Add(a, uint32(aDe)+uint32(_consts[132])))
	je = Fn11350(m, fN, aDf, dv, ek)
	a = m.M
	if je == 0 {
		t = pP
		u = 274
		v = ek
		w = fN
		x = dv
		goto d
	}
	aDg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, je)
	a = m.M
	HG = 0
	HH = m.G1
	aDh = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[1])))
	aDi = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[132])))
	aDj = m.Env.PyDict_SetItem(m, aDh, aDi, je)
	a = m.M
	if !(HG <= aDj) {
		j = HG
		k = 0
		i = je
		l = 274
		n = ek
		o = fN
		p = dv
		goto b
	}
	HI = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < HI {
		goto fi
	}
	HJ = HI + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = HJ
	if HJ != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
fi:
	HK = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < HK {
		goto fj
	}
	HL = HK + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = HL
	if HL != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
fj:
	HM = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < HM {
		goto fk
	}
	HN = HM + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = HN
	if HN != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
fk:
	HO = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < HO {
		goto fl
	}
	HP = HO + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = HP
	if HP != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
fl:
	aDk = m.G1
	aDl = *(*int32)(unsafe.Add(a, uint32(aDk)+uint32(_consts[55])))
	kL = Fn11347(m, aDl)
	a = m.M
	if kL == 0 {
		r = 1
		q = b
		s = 278
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kL
	bK = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bK == 0 {
		ab = b
		ac = 278
		ad = kL
		goto g
	}
	HQ = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < HQ {
		goto fm
	}
	HR = HQ + -1
	*(*int32)(unsafe.Add(a, uint32(kL))) = HR
	if HR != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, kL)
	a = m.M
fm:
	HS = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < HS {
		goto sV
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = HS + 1
sV:
	dw = Fn11351(m, bK)
	a = m.M
	if dw == 0 {
		iF = 278
		h2 = bK
		goto s
	}
	HT = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < HT {
		goto fn
	}
	HU = HT + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = HU
	if HU != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
fn:
	fO = Fn11352(m, dw)
	a = m.M
	if fO == 0 {
		cC = 278
		cD = dw
		cE = bK
		goto i
	}
	HV = m.G1
	HW = *(*int32)(unsafe.Add(a, uint32(HV)+uint32(_consts[134])))
	aDm = *(*int32)(unsafe.Add(a, uint32(HV)+uint32(_consts[37])))
	el = Fn11349(m, fO, dw, HW, HW, aDm)
	a = m.M
	if el == 0 {
		t = 0
		u = 278
		v = dw
		w = bK
		x = fO
		goto d
	}
	if dw == bK {
		goto sW
	}
	HX = 0
	aDn = m.G1
	aDo = m.Env.PyDict_SetItemString(m, el, aDn+96495, bK)
	a = m.M
	if !(HX <= aDo) {
		j = HX
		k = 0
		i = el
		l = 278
		n = dw
		o = bK
		p = fO
		goto b
	}
sW:
	HY = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < HY {
		goto fo
	}
	HZ = HY + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = HZ
	if HZ != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
fo:
	aDp = *(*int32)(unsafe.Add(a, uint32(el)+4))
	aDq = m.G16
	H0 = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[135])))
	H2 = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[42])))
	if aDp != aDq {
		goto sX
	}
	aDr = m.Env.PyDict_SetItem(m, el, H2, H1)
	a = m.M
	H3 = aDr
sY:
	pQ = 0
	if pQ <= H3 {
		goto sZ
	}
	fx = pQ
	fy = el
	fz = 279
	fA = dw
	fB = fO
	goto n
sX:
	aDs = m.Env.PyObject_SetItem(m, el, H2, H1)
	a = m.M
	H3 = aDs
	goto sY
sZ:
	aDt = m.G1
	aDu = *(*int32)(unsafe.Add(a, uint32(aDt)+uint32(_consts[134])))
	jf = Fn11350(m, fO, aDu, dw, el)
	a = m.M
	if jf == 0 {
		fx = pQ
		fy = el
		fz = 278
		fA = dw
		fB = fO
		goto n
	}
	aDv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jf)
	a = m.M
	H4 = 0
	H5 = m.G1
	aDw = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[1])))
	aDx = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[134])))
	aDy = m.Env.PyDict_SetItem(m, aDw, aDx, jf)
	a = m.M
	if !(H4 <= aDy) {
		j = 0
		k = H4
		i = el
		l = 278
		n = dw
		o = jf
		p = fO
		goto b
	}
	H6 = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < H6 {
		goto fp
	}
	H7 = H6 + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = H7
	if H7 != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
fp:
	H8 = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < H8 {
		goto fq
	}
	H9 = H8 + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = H9
	if H9 != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
fq:
	Ia = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < Ia {
		goto fr
	}
	Ib = Ia + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = Ib
	if Ib != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
fr:
	Ic = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < Ic {
		goto fs
	}
	Id = Ic + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = Id
	if Id != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
fs:
	aDz = m.G1
	aDA = *(*int32)(unsafe.Add(a, uint32(aDz)+uint32(_consts[55])))
	kM = Fn11347(m, aDA)
	a = m.M
	if kM == 0 {
		r = 1
		q = b
		s = 282
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kM
	aT = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aT == 0 {
		pR = 0
		t = pR
		u = 282
		v = kM
		w = pR
		x = pR
		goto d
	}
	Ie = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < Ie {
		goto ft
	}
	If = Ie + -1
	*(*int32)(unsafe.Add(a, uint32(kM))) = If
	if If != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, kM)
	a = m.M
ft:
	Ig = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Ig {
		goto s0
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = Ig + 1
s0:
	dx = Fn11351(m, aT)
	a = m.M
	if dx == 0 {
		Ih = 0
		t = Ih
		u = 282
		v = aT
		w = Ih
		x = aT
		goto d
	}
	Ii = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Ii {
		goto fu
	}
	Ij = Ii + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = Ij
	if Ij != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
fu:
	Ik = 0
	fP = Fn11352(m, dx)
	a = m.M
	if fP == 0 {
		gv = 0
		gw = Ik
		gx = dx
		gy = 282
		gz = aT
		goto o
	}
	Il = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[136])))
	aDB = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[37])))
	em = Fn11349(m, fP, dx, Im, Im, aDB)
	a = m.M
	if em == 0 {
		d0 = Ik
		d1 = dx
		d2 = 282
		d3 = fP
		d4 = aT
		goto l
	}
	if dx == aT {
		goto s1
	}
	In = 0
	aDC = m.G1
	aDD = m.Env.PyDict_SetItemString(m, em, aDC+96495, aT)
	a = m.M
	if !(In <= aDD) {
		j = 0
		k = In
		i = dx
		l = 282
		n = fP
		o = em
		p = aT
		goto b
	}
s1:
	Io = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Io {
		goto fv
	}
	Ip = Io + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = Ip
	if Ip != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
fv:
	aDE = *(*int32)(unsafe.Add(a, uint32(em)+4))
	aDF = m.G16
	Iq = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[137])))
	Is = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[42])))
	if aDE != aDF {
		goto s2
	}
	aDG = m.Env.PyDict_SetItem(m, em, Is, Ir)
	a = m.M
	It = aDG
s3:
	pS = 0
	if pS <= It {
		goto s4
	}
	cF = dx
	cG = 283
	cH = fP
	cI = em
	cJ = pS
	goto h
s2:
	aDH = m.Env.PyObject_SetItem(m, em, Is, Ir)
	a = m.M
	It = aDH
	goto s3
s4:
	aDI = m.G1
	aDJ = *(*int32)(unsafe.Add(a, uint32(aDI)+uint32(_consts[136])))
	jg = Fn11350(m, fP, aDJ, dx, em)
	a = m.M
	if jg == 0 {
		cF = dx
		cG = 282
		cH = fP
		cI = em
		cJ = pS
		goto h
	}
	aDK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jg)
	a = m.M
	Iu = 0
	Iv = m.G1
	aDL = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[1])))
	aDM = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[136])))
	aDN = m.Env.PyDict_SetItem(m, aDL, aDM, jg)
	a = m.M
	if !(Iu <= aDN) {
		j = 0
		k = Iu
		i = dx
		l = 282
		n = fP
		o = em
		p = jg
		goto b
	}
	Iw = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < Iw {
		goto fw
	}
	Ix = Iw + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = Ix
	if Ix != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
fw:
	Iy = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < Iy {
		goto fx
	}
	Iz = Iy + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = Iz
	if Iz != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
fx:
	IA = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < IA {
		goto fy
	}
	IB = IA + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = IB
	if IB != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
fy:
	IC = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < IC {
		goto fz
	}
	ID = IC + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = ID
	if ID != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
fz:
	aDO = m.G1
	aDP = *(*int32)(unsafe.Add(a, uint32(aDO)+uint32(_consts[55])))
	kN = Fn11347(m, aDP)
	a = m.M
	if kN == 0 {
		r = 1
		q = b
		s = 286
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kN
	IE = 0
	bL = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bL == 0 {
		j2 = IE
		j3 = kN
		j4 = 286
		goto w
	}
	IF = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < IF {
		goto fA
	}
	IG = IF + -1
	*(*int32)(unsafe.Add(a, uint32(kN))) = IG
	if IG != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, kN)
	a = m.M
fA:
	IH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < IH {
		goto s5
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = IH + 1
s5:
	dy = Fn11351(m, bL)
	a = m.M
	if dy == 0 {
		sr = IE
		ss = 286
		oD = bL
		goto aa
	}
	II = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < II {
		goto fB
	}
	IJ = II + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = IJ
	if IJ != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
fB:
	fQ = Fn11352(m, dy)
	a = m.M
	if fQ == 0 {
		IK = 0
		t = IK
		u = 286
		v = bL
		w = dy
		x = IK
		goto d
	}
	of = 286
	IL = m.G1
	IM = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[138])))
	aDQ = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[37])))
	en = Fn11349(m, fQ, dy, IM, IM, aDQ)
	a = m.M
	if en == 0 {
		l8 = fQ
		l9 = of
		ma = bL
		mb = dy
		goto z
	}
	if dy == bL {
		goto s6
	}
	IN = 0
	aDR = m.G1
	aDS = m.Env.PyDict_SetItemString(m, en, aDR+96495, bL)
	a = m.M
	if !(IN <= aDS) {
		j = 0
		k = IN
		i = fQ
		l = of
		n = bL
		o = dy
		p = en
		goto b
	}
s6:
	IO = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < IO {
		goto fC
	}
	IP = IO + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = IP
	if IP != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
fC:
	aDT = *(*int32)(unsafe.Add(a, uint32(en)+4))
	aDU = m.G16
	IQ = m.G1
	IR = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[139])))
	IS = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[42])))
	if aDT != aDU {
		goto s7
	}
	aDV = m.Env.PyDict_SetItem(m, en, IS, IR)
	a = m.M
	IT = aDV
s8:
	pT = 0
	if pT <= IT {
		goto s9
	}
	me = pT
	mf = fQ
	mg = 287
	mh = dy
	mi = en
	goto y
s7:
	aDW = m.Env.PyObject_SetItem(m, en, IS, IR)
	a = m.M
	IT = aDW
	goto s8
s9:
	aDX = m.G1
	aDY = *(*int32)(unsafe.Add(a, uint32(aDX)+uint32(_consts[138])))
	jh = Fn11350(m, fQ, aDY, dy, en)
	a = m.M
	if jh == 0 {
		lX = pT
		lY = fQ
		lZ = of
		l1 = dy
		l2 = en
		goto B
	}
	aDZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jh)
	a = m.M
	IU = 0
	IV = m.G1
	aD0 = *(*int32)(unsafe.Add(a, uint32(IV)+uint32(_consts[1])))
	aD1 = *(*int32)(unsafe.Add(a, uint32(IV)+uint32(_consts[138])))
	aD2 = m.Env.PyDict_SetItem(m, aD0, aD1, jh)
	a = m.M
	if !(IU <= aD2) {
		j = 0
		k = IU
		i = fQ
		l = of
		n = jh
		o = dy
		p = en
		goto b
	}
	IW = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < IW {
		goto fD
	}
	IX = IW + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = IX
	if IX != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
fD:
	IY = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < IY {
		goto fE
	}
	IZ = IY + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = IZ
	if IZ != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
fE:
	I0 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < I0 {
		goto fF
	}
	I1 = I0 + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = I1
	if I1 != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
fF:
	I2 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < I2 {
		goto fG
	}
	I3 = I2 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = I3
	if I3 != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
fG:
	aD3 = m.G1
	aD4 = *(*int32)(unsafe.Add(a, uint32(aD3)+uint32(_consts[55])))
	kO = Fn11347(m, aD4)
	a = m.M
	if kO == 0 {
		r = 1
		q = b
		s = 290
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kO
	bM = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bM == 0 {
		gt = 290
		gu = kO
		goto p
	}
	I4 = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < I4 {
		goto fH
	}
	I5 = I4 + -1
	*(*int32)(unsafe.Add(a, uint32(kO))) = I5
	if I5 != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, kO)
	a = m.M
fH:
	I6 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < I6 {
		goto ta
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = I6 + 1
ta:
	og = 290
	dz = Fn11351(m, bM)
	a = m.M
	if dz == 0 {
		oC = bM
		sq = og
		goto ab
	}
	I7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < I7 {
		goto fI
	}
	I8 = I7 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = I8
	if I8 != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
fI:
	pU = 0
	fR = Fn11352(m, dz)
	a = m.M
	if fR == pU {
		sm = pU
		sn = bM
		so = og
		sp = dz
		goto ac
	}
	I9 = m.G1
	Ja = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[140])))
	aD5 = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[37])))
	eo = Fn11349(m, fR, dz, Ja, Ja, aD5)
	a = m.M
	if eo == 0 {
		iA = pU
		iB = bM
		iC = og
		iD = fR
		iE = dz
		goto t
	}
	if dz == bM {
		goto tb
	}
	Jb = 0
	aD6 = m.G1
	aD7 = m.Env.PyDict_SetItemString(m, eo, aD6+96495, bM)
	a = m.M
	if !(Jb <= aD7) {
		j = 0
		k = Jb
		i = bM
		l = og
		n = eo
		o = fR
		p = dz
		goto b
	}
tb:
	Jc = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < Jc {
		goto fJ
	}
	Jd = Jc + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = Jd
	if Jd != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
fJ:
	aD8 = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	aD9 = m.G16
	Je = m.G1
	Jf = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[141])))
	Jg = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[42])))
	if aD8 != aD9 {
		goto tc
	}
	aEa = m.Env.PyDict_SetItem(m, eo, Jg, Jf)
	a = m.M
	Jh = aEa
td:
	pV = 0
	if pV <= Jh {
		goto te
	}
	t = pV
	u = 291
	v = eo
	w = fR
	x = dz
	goto d
tc:
	aEb = m.Env.PyObject_SetItem(m, eo, Jg, Jf)
	a = m.M
	Jh = aEb
	goto td
te:
	aEc = m.G1
	aEd = *(*int32)(unsafe.Add(a, uint32(aEc)+uint32(_consts[140])))
	ji = Fn11350(m, fR, aEd, dz, eo)
	a = m.M
	if ji == 0 {
		t = pV
		u = 290
		v = eo
		w = fR
		x = dz
		goto d
	}
	aEe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ji)
	a = m.M
	Ji = 0
	Jj = m.G1
	aEf = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[1])))
	aEg = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[140])))
	aEh = m.Env.PyDict_SetItem(m, aEf, aEg, ji)
	a = m.M
	if !(Ji <= aEh) {
		j = Ji
		k = 0
		i = ji
		l = 290
		n = eo
		o = fR
		p = dz
		goto b
	}
	Jk = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < Jk {
		goto fK
	}
	Jl = Jk + -1
	*(*int32)(unsafe.Add(a, uint32(ji))) = Jl
	if Jl != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, ji)
	a = m.M
fK:
	Jm = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < Jm {
		goto fL
	}
	Jn = Jm + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = Jn
	if Jn != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
fL:
	Jo = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < Jo {
		goto fM
	}
	Jp = Jo + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = Jp
	if Jp != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
fM:
	Jq = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < Jq {
		goto fN
	}
	Jr = Jq + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = Jr
	if Jr != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
fN:
	aEi = m.G1
	aEj = *(*int32)(unsafe.Add(a, uint32(aEi)+uint32(_consts[55])))
	kP = Fn11347(m, aEj)
	a = m.M
	if kP == 0 {
		r = 1
		q = b
		s = 294
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kP
	bN = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bN == 0 {
		ab = b
		ac = 294
		ad = kP
		goto g
	}
	Js = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < Js {
		goto fO
	}
	Jt = Js + -1
	*(*int32)(unsafe.Add(a, uint32(kP))) = Jt
	if Jt != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, kP)
	a = m.M
fO:
	Ju = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < Ju {
		goto tf
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = Ju + 1
tf:
	dA = Fn11351(m, bN)
	a = m.M
	if dA == 0 {
		iF = 294
		h2 = bN
		goto s
	}
	Jv = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < Jv {
		goto fP
	}
	Jw = Jv + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = Jw
	if Jw != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
fP:
	fS = Fn11352(m, dA)
	a = m.M
	if fS == 0 {
		cC = 294
		cD = dA
		cE = bN
		goto i
	}
	Jx = m.G1
	Jy = *(*int32)(unsafe.Add(a, uint32(Jx)+uint32(_consts[142])))
	aEk = *(*int32)(unsafe.Add(a, uint32(Jx)+uint32(_consts[37])))
	ep = Fn11349(m, fS, dA, Jy, Jy, aEk)
	a = m.M
	if ep == 0 {
		t = 0
		u = 294
		v = dA
		w = bN
		x = fS
		goto d
	}
	if dA == bN {
		goto tg
	}
	Jz = 0
	aEl = m.G1
	aEm = m.Env.PyDict_SetItemString(m, ep, aEl+96495, bN)
	a = m.M
	if !(Jz <= aEm) {
		j = Jz
		k = 0
		i = ep
		l = 294
		n = dA
		o = bN
		p = fS
		goto b
	}
tg:
	JA = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < JA {
		goto fQ
	}
	JB = JA + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = JB
	if JB != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
fQ:
	aEn = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	aEo = m.G16
	JC = m.G1
	JD = *(*int32)(unsafe.Add(a, uint32(JC)+uint32(_consts[143])))
	JE = *(*int32)(unsafe.Add(a, uint32(JC)+uint32(_consts[42])))
	if aEn != aEo {
		goto th
	}
	aEp = m.Env.PyDict_SetItem(m, ep, JE, JD)
	a = m.M
	JF = aEp
ti:
	pW = 0
	if pW <= JF {
		goto tj
	}
	fx = pW
	fy = ep
	fz = 295
	fA = dA
	fB = fS
	goto n
th:
	aEq = m.Env.PyObject_SetItem(m, ep, JE, JD)
	a = m.M
	JF = aEq
	goto ti
tj:
	aEr = m.G1
	aEs = *(*int32)(unsafe.Add(a, uint32(aEr)+uint32(_consts[142])))
	jj = Fn11350(m, fS, aEs, dA, ep)
	a = m.M
	if jj == 0 {
		fx = pW
		fy = ep
		fz = 294
		fA = dA
		fB = fS
		goto n
	}
	aEt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jj)
	a = m.M
	JG = 0
	JH = m.G1
	aEu = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[1])))
	aEv = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[142])))
	aEw = m.Env.PyDict_SetItem(m, aEu, aEv, jj)
	a = m.M
	if !(JG <= aEw) {
		j = 0
		k = JG
		i = ep
		l = 294
		n = dA
		o = jj
		p = fS
		goto b
	}
	JI = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < JI {
		goto fR
	}
	JJ = JI + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = JJ
	if JJ != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
fR:
	JK = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < JK {
		goto fS
	}
	JL = JK + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = JL
	if JL != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
fS:
	JM = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < JM {
		goto fT
	}
	JN = JM + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = JN
	if JN != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
fT:
	JO = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < JO {
		goto fU
	}
	JP = JO + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = JP
	if JP != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
fU:
	aEx = m.G1
	aEy = *(*int32)(unsafe.Add(a, uint32(aEx)+uint32(_consts[55])))
	kQ = Fn11347(m, aEy)
	a = m.M
	if kQ == 0 {
		r = 1
		q = b
		s = 298
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kQ
	aU = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aU == 0 {
		pX = 0
		t = pX
		u = 298
		v = kQ
		w = pX
		x = pX
		goto d
	}
	JQ = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < JQ {
		goto fV
	}
	JR = JQ + -1
	*(*int32)(unsafe.Add(a, uint32(kQ))) = JR
	if JR != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, kQ)
	a = m.M
fV:
	JS = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < JS {
		goto tk
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = JS + 1
tk:
	dB = Fn11351(m, aU)
	a = m.M
	if dB == 0 {
		JT = 0
		t = JT
		u = 298
		v = aU
		w = JT
		x = aU
		goto d
	}
	JU = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < JU {
		goto fW
	}
	JV = JU + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = JV
	if JV != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
fW:
	JW = 0
	fT = Fn11352(m, dB)
	a = m.M
	if fT == 0 {
		gv = 0
		gw = JW
		gx = dB
		gy = 298
		gz = aU
		goto o
	}
	JX = m.G1
	JY = *(*int32)(unsafe.Add(a, uint32(JX)+uint32(_consts[144])))
	aEz = *(*int32)(unsafe.Add(a, uint32(JX)+uint32(_consts[37])))
	eq = Fn11349(m, fT, dB, JY, JY, aEz)
	a = m.M
	if eq == 0 {
		d0 = JW
		d1 = dB
		d2 = 298
		d3 = fT
		d4 = aU
		goto l
	}
	if dB == aU {
		goto tl
	}
	JZ = 0
	aEA = m.G1
	aEB = m.Env.PyDict_SetItemString(m, eq, aEA+96495, aU)
	a = m.M
	if !(JZ <= aEB) {
		j = 0
		k = JZ
		i = dB
		l = 298
		n = fT
		o = eq
		p = aU
		goto b
	}
tl:
	J0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < J0 {
		goto fX
	}
	J1 = J0 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = J1
	if J1 != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
fX:
	aEC = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	aED = m.G16
	J2 = m.G1
	J3 = *(*int32)(unsafe.Add(a, uint32(J2)+uint32(_consts[145])))
	J4 = *(*int32)(unsafe.Add(a, uint32(J2)+uint32(_consts[42])))
	if aEC != aED {
		goto tm
	}
	aEE = m.Env.PyDict_SetItem(m, eq, J4, J3)
	a = m.M
	J5 = aEE
tn:
	pY = 0
	if pY <= J5 {
		goto to
	}
	cF = dB
	cG = 299
	cH = fT
	cI = eq
	cJ = pY
	goto h
tm:
	aEF = m.Env.PyObject_SetItem(m, eq, J4, J3)
	a = m.M
	J5 = aEF
	goto tn
to:
	aEG = m.G1
	aEH = *(*int32)(unsafe.Add(a, uint32(aEG)+uint32(_consts[144])))
	jk = Fn11350(m, fT, aEH, dB, eq)
	a = m.M
	if jk == 0 {
		cF = dB
		cG = 298
		cH = fT
		cI = eq
		cJ = pY
		goto h
	}
	aEI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jk)
	a = m.M
	J6 = 0
	J7 = m.G1
	aEJ = *(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[1])))
	aEK = *(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[144])))
	aEL = m.Env.PyDict_SetItem(m, aEJ, aEK, jk)
	a = m.M
	if !(J6 <= aEL) {
		j = 0
		k = J6
		i = dB
		l = 298
		n = fT
		o = eq
		p = jk
		goto b
	}
	J8 = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < J8 {
		goto fY
	}
	J9 = J8 + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = J9
	if J9 != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, jk)
	a = m.M
fY:
	Ka = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < Ka {
		goto fZ
	}
	Kb = Ka + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = Kb
	if Kb != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
fZ:
	Kc = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < Kc {
		goto f0
	}
	Kd = Kc + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = Kd
	if Kd != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
f0:
	Ke = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < Ke {
		goto f1
	}
	Kf = Ke + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = Kf
	if Kf != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
f1:
	aEM = m.G1
	aEN = *(*int32)(unsafe.Add(a, uint32(aEM)+uint32(_consts[55])))
	kR = Fn11347(m, aEN)
	a = m.M
	if kR == 0 {
		r = 1
		q = b
		s = 302
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kR
	Kg = 0
	bO = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bO == 0 {
		j2 = Kg
		j3 = kR
		j4 = 302
		goto w
	}
	Kh = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < Kh {
		goto f2
	}
	Ki = Kh + -1
	*(*int32)(unsafe.Add(a, uint32(kR))) = Ki
	if Ki != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, kR)
	a = m.M
f2:
	Kj = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < Kj {
		goto tp
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = Kj + 1
tp:
	dC = Fn11351(m, bO)
	a = m.M
	if dC == 0 {
		sr = Kg
		ss = 302
		oD = bO
		goto aa
	}
	Kk = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < Kk {
		goto f3
	}
	Kl = Kk + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = Kl
	if Kl != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
f3:
	fU = Fn11352(m, dC)
	a = m.M
	if fU == 0 {
		Km = 0
		t = Km
		u = 302
		v = bO
		w = dC
		x = Km
		goto d
	}
	oh = 302
	Kn = m.G1
	Ko = *(*int32)(unsafe.Add(a, uint32(Kn)+uint32(_consts[146])))
	aEO = *(*int32)(unsafe.Add(a, uint32(Kn)+uint32(_consts[37])))
	er = Fn11349(m, fU, dC, Ko, Ko, aEO)
	a = m.M
	if er == 0 {
		l8 = fU
		l9 = oh
		ma = bO
		mb = dC
		goto z
	}
	if dC == bO {
		goto tq
	}
	Kp = 0
	aEP = m.G1
	aEQ = m.Env.PyDict_SetItemString(m, er, aEP+96495, bO)
	a = m.M
	if !(Kp <= aEQ) {
		j = 0
		k = Kp
		i = fU
		l = oh
		n = bO
		o = dC
		p = er
		goto b
	}
tq:
	Kq = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < Kq {
		goto f4
	}
	Kr = Kq + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = Kr
	if Kr != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
f4:
	aER = *(*int32)(unsafe.Add(a, uint32(er)+4))
	aES = m.G16
	Ks = m.G1
	Kt = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[147])))
	Ku = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[42])))
	if aER != aES {
		goto tr
	}
	aET = m.Env.PyDict_SetItem(m, er, Ku, Kt)
	a = m.M
	Kv = aET
ts:
	pZ = 0
	if pZ <= Kv {
		goto tt
	}
	me = pZ
	mf = fU
	mg = 303
	mh = dC
	mi = er
	goto y
tr:
	aEU = m.Env.PyObject_SetItem(m, er, Ku, Kt)
	a = m.M
	Kv = aEU
	goto ts
tt:
	aEV = m.G1
	aEW = *(*int32)(unsafe.Add(a, uint32(aEV)+uint32(_consts[146])))
	jl = Fn11350(m, fU, aEW, dC, er)
	a = m.M
	if jl == 0 {
		lX = pZ
		lY = fU
		lZ = oh
		l1 = dC
		l2 = er
		goto B
	}
	aEX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jl)
	a = m.M
	Kw = 0
	Kx = m.G1
	aEY = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[1])))
	aEZ = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[146])))
	aE0 = m.Env.PyDict_SetItem(m, aEY, aEZ, jl)
	a = m.M
	if !(Kw <= aE0) {
		j = 0
		k = Kw
		i = fU
		l = oh
		n = jl
		o = dC
		p = er
		goto b
	}
	Ky = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < Ky {
		goto f5
	}
	Kz = Ky + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = Kz
	if Kz != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, jl)
	a = m.M
f5:
	KA = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < KA {
		goto f6
	}
	KB = KA + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = KB
	if KB != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
f6:
	KC = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < KC {
		goto f7
	}
	KD = KC + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = KD
	if KD != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
f7:
	KE = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < KE {
		goto f8
	}
	KF = KE + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = KF
	if KF != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
f8:
	aE1 = m.G1
	aE2 = *(*int32)(unsafe.Add(a, uint32(aE1)+uint32(_consts[56])))
	kS = Fn11347(m, aE2)
	a = m.M
	if kS == 0 {
		r = 1
		q = b
		s = 306
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kS
	bP = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bP == 0 {
		gt = 306
		gu = kS
		goto p
	}
	KG = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < KG {
		goto f9
	}
	KH = KG + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = KH
	if KH != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, kS)
	a = m.M
f9:
	KI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < KI {
		goto tu
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = KI + 1
tu:
	oi = 306
	ah = Fn11351(m, bP)
	a = m.M
	if ah == 0 {
		oC = bP
		sq = oi
		goto ab
	}
	KJ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < KJ {
		goto ga
	}
	KK = KJ + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = KK
	if KK != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ga:
	p0 = 0
	bQ = Fn11352(m, ah)
	a = m.M
	if bQ == p0 {
		sm = p0
		sn = bP
		so = oi
		sp = ah
		goto ac
	}
	KL = m.G1
	KM = *(*int32)(unsafe.Add(a, uint32(KL)+uint32(_consts[148])))
	aE3 = *(*int32)(unsafe.Add(a, uint32(KL)+uint32(_consts[37])))
	J = Fn11349(m, bQ, ah, KM, KM, aE3)
	a = m.M
	if J == 0 {
		iA = p0
		iB = bP
		iC = oi
		iD = bQ
		iE = ah
		goto t
	}
	if ah == bP {
		goto tv
	}
	KN = 0
	aE4 = m.G1
	aE5 = m.Env.PyDict_SetItemString(m, J, aE4+96495, bP)
	a = m.M
	if !(KN <= aE5) {
		j = 0
		k = KN
		i = bP
		l = oi
		n = J
		o = bQ
		p = ah
		goto b
	}
tv:
	KO = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < KO {
		goto gb
	}
	KP = KO + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = KP
	if KP != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
gb:
	KQ = 0
	e9 = m.Env.PyList_New(m, KQ)
	a = m.M
	if e9 == 0 {
		t = KQ
		u = 306
		v = J
		w = bQ
		x = ah
		goto d
	}
	aE6 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aE7 = m.G16
	KR = m.G1
	KS = *(*int32)(unsafe.Add(a, uint32(KR)+uint32(_consts[149])))
	KT = *(*int32)(unsafe.Add(a, uint32(KR)+uint32(_consts[40])))
	if aE6 != aE7 {
		goto tw
	}
	aE8 = m.Env.PyDict_SetItem(m, J, KT, KS)
	a = m.M
	KU = aE8
tx:
	KV = 0
	if KV <= KU {
		goto ty
	}
	j = KV
	k = 0
	i = e9
	l = 307
	n = J
	o = bQ
	p = ah
	goto b
tw:
	aE9 = m.Env.PyObject_SetItem(m, J, KT, KS)
	a = m.M
	KU = aE9
	goto tx
ty:
	aFa = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aFb = m.G16
	KW = m.G1
	KX = *(*int32)(unsafe.Add(a, uint32(KW)+uint32(_consts[150])))
	KY = *(*int32)(unsafe.Add(a, uint32(KW)+uint32(_consts[42])))
	if aFa != aFb {
		goto tz
	}
	aFc = m.Env.PyDict_SetItem(m, J, KY, KX)
	a = m.M
	KZ = aFc
tA:
	p1 = 0
	if p1 <= KZ {
		goto tB
	}
	j = p1
	k = 0
	i = e9
	l = 308
	n = J
	o = bQ
	p = ah
	goto b
tz:
	aFd = m.Env.PyObject_SetItem(m, J, KY, KX)
	a = m.M
	KZ = aFd
	goto tA
tB:
	gL = m.Env.PyDict_New(m)
	a = m.M
	if gL == 0 {
		j = p1
		k = 0
		i = e9
		l = 310
		n = J
		o = bQ
		p = ah
		goto b
	}
	K0 = 0
	K1 = m.G1
	aFe = *(*int32)(unsafe.Add(a, uint32(K1)+uint32(_consts[151])))
	aFf = *(*int32)(unsafe.Add(a, uint32(K1)+uint32(_consts[152])))
	aFg = m.Env.PyDict_SetItem(m, gL, aFe, aFf)
	a = m.M
	if aFg < K0 {
		oB = K0
		goto M
	}
	K2 = 0
	K3 = m.G1
	aFh = *(*int32)(unsafe.Add(a, uint32(K3)+uint32(_consts[153])))
	aFi = *(*int32)(unsafe.Add(a, uint32(K3)+uint32(_consts[152])))
	aFj = m.Env.PyDict_SetItem(m, gL, aFh, aFi)
	a = m.M
	if aFj < K2 {
		oB = K2
		goto M
	}
	p2 = 0
	K4 = m.G1
	aFk = *(*int32)(unsafe.Add(a, uint32(K4)+uint32(_consts[34])))
	aFl = *(*int32)(unsafe.Add(a, uint32(K4)+uint32(_consts[44])))
	aFm = m.Env.PyDict_SetItem(m, gL, aFk, aFl)
	a = m.M
	if aFm < p2 {
		oB = p2
		goto M
	}
	mD = m.G1
	aFn = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[154])))
	aFo = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[37])))
	aFp = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[1])))
	aFq = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[155])))
	gM = Fn11348(m, mD+934000, aFn, aFo, aFp, aFq)
	a = m.M
	if gM == 0 {
		oB = p2
		goto M
	}
	aFr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gM)
	a = m.M
	aFs = m.Env.PyList_Append(m, e9, gM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gM)+76)) = gL
	mE = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < mE {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = mE + 1
	if mE == 1073741823 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = mE
	if mE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
as:
	aFt = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aFu = m.G16
	aFv = m.G1
	K5 = *(*int32)(unsafe.Add(a, uint32(aFv)+uint32(_consts[47])))
	if aFt != aFu {
		goto tC
	}
	aFw = m.Env.PyDict_SetItem(m, J, K5, gM)
	a = m.M
	K6 = aFw
tD:
	if 0 <= K6 {
		goto tE
	}
	j = 0
	k = gM
	i = e9
	l = 310
	n = J
	o = bQ
	p = ah
	goto b
tC:
	aFx = m.Env.PyObject_SetItem(m, J, K5, gM)
	a = m.M
	K6 = aFx
	goto tD
tE:
	K7 = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < K7 {
		goto gc
	}
	K8 = K7 + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = K8
	if K8 != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
gc:
	aFy = m.G1
	aFz = *(*int32)(unsafe.Add(a, uint32(aFy)+uint32(_consts[148])))
	ih = Fn11350(m, bQ, aFz, ah, J)
	a = m.M
	if ih == 0 {
		K9 = 0
		j = K9
		k = K9
		i = e9
		l = 306
		n = J
		o = bQ
		p = ah
		goto b
	}
	aFA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ih)
	a = m.M
	Fn11353(m, e9, ih)
	a = m.M
	La = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < La {
		goto gd
	}
	Lb = La + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = Lb
	if Lb != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
gd:
	Lc = 0
	Ld = m.G1
	aFB = *(*int32)(unsafe.Add(a, uint32(Ld)+uint32(_consts[1])))
	aFC = *(*int32)(unsafe.Add(a, uint32(Ld)+uint32(_consts[148])))
	aFD = m.Env.PyDict_SetItem(m, aFB, aFC, ih)
	a = m.M
	if !(Lc <= aFD) {
		c = Lc
		d = ih
		e = 306
		f = J
		g = bQ
		h = ah
		goto a
	}
	Le = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < Le {
		goto ge
	}
	Lf = Le + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = Lf
	if Lf != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
ge:
	Lg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Lg {
		goto gf
	}
	Lh = Lg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = Lh
	if Lh != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
gf:
	Li = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Li {
		goto gg
	}
	Lj = Li + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = Lj
	if Lj != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
gg:
	Lk = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < Lk {
		goto gh
	}
	Ll = Lk + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = Ll
	if Ll != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
gh:
	aFE = m.G1
	aFF = *(*int32)(unsafe.Add(a, uint32(aFE)+uint32(_consts[56])))
	kT = Fn11347(m, aFF)
	a = m.M
	if kT == 0 {
		r = 1
		q = b
		s = 314
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kT
	bR = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bR == 0 {
		ab = b
		ac = 314
		ad = kT
		goto g
	}
	Lm = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < Lm {
		goto gi
	}
	Ln = Lm + -1
	*(*int32)(unsafe.Add(a, uint32(kT))) = Ln
	if Ln != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
gi:
	Lo = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Lo {
		goto tF
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = Lo + 1
tF:
	ai = Fn11351(m, bR)
	a = m.M
	if ai == 0 {
		iF = 314
		h2 = bR
		goto s
	}
	Lp = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Lp {
		goto gj
	}
	Lq = Lp + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = Lq
	if Lq != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
gj:
	bS = Fn11352(m, ai)
	a = m.M
	if bS == 0 {
		cC = 314
		cD = ai
		cE = bR
		goto i
	}
	Lr = m.G1
	Ls = *(*int32)(unsafe.Add(a, uint32(Lr)+uint32(_consts[156])))
	aFG = *(*int32)(unsafe.Add(a, uint32(Lr)+uint32(_consts[37])))
	K = Fn11349(m, bS, ai, Ls, Ls, aFG)
	a = m.M
	if K == 0 {
		t = 0
		u = 314
		v = ai
		w = bR
		x = bS
		goto d
	}
	if ai == bR {
		goto tG
	}
	Lt = 0
	aFH = m.G1
	aFI = m.Env.PyDict_SetItemString(m, K, aFH+96495, bR)
	a = m.M
	if !(Lt <= aFI) {
		c = Lt
		d = K
		e = 314
		f = ai
		g = bR
		h = bS
		goto a
	}
tG:
	Lu = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Lu {
		goto gk
	}
	Lv = Lu + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = Lv
	if Lv != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
gk:
	p3 = 314
	Lw = 0
	fa = m.Env.PyList_New(m, Lw)
	a = m.M
	if fa == Lw {
		aqq = K
		aqr = p3
		aqs = ai
		aqt = bS
		goto bW
	}
	aFJ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aFK = m.G16
	Lx = m.G1
	Ly = *(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[157])))
	Lz = *(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[40])))
	if aFJ != aFK {
		goto tH
	}
	aFL = m.Env.PyDict_SetItem(m, K, Lz, Ly)
	a = m.M
	LA = aFL
tI:
	LB = 0
	if LB <= LA {
		goto tJ
	}
	c = LB
	d = K
	e = 315
	f = ai
	g = fa
	h = bS
	goto a
tH:
	aFM = m.Env.PyObject_SetItem(m, K, Lz, Ly)
	a = m.M
	LA = aFM
	goto tI
tJ:
	aFN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aFO = m.G16
	LC = m.G1
	LD = *(*int32)(unsafe.Add(a, uint32(LC)+uint32(_consts[158])))
	LE = *(*int32)(unsafe.Add(a, uint32(LC)+uint32(_consts[42])))
	if aFN != aFO {
		goto tK
	}
	aFP = m.Env.PyDict_SetItem(m, K, LE, LD)
	a = m.M
	LF = aFP
tL:
	p4 = 0
	if p4 <= LF {
		goto tM
	}
	c = p4
	d = K
	e = 316
	f = ai
	g = fa
	h = bS
	goto a
tK:
	aFQ = m.Env.PyObject_SetItem(m, K, LE, LD)
	a = m.M
	LF = aFQ
	goto tL
tM:
	hz = m.Env.PyDict_New(m)
	a = m.M
	if hz == 0 {
		c = p4
		d = K
		e = 318
		f = ai
		g = fa
		h = bS
		goto a
	}
	LG = m.G1
	aFR = *(*int32)(unsafe.Add(a, uint32(LG)+uint32(_consts[159])))
	aFS = *(*int32)(unsafe.Add(a, uint32(LG)+uint32(_consts[152])))
	aFT = m.Env.PyDict_SetItem(m, hz, aFR, aFS)
	a = m.M
	if aFT < 0 {
		goto ad
	}
	LH = m.G1
	aFU = *(*int32)(unsafe.Add(a, uint32(LH)+uint32(_consts[34])))
	aFV = *(*int32)(unsafe.Add(a, uint32(LH)+uint32(_consts[44])))
	aFW = m.Env.PyDict_SetItem(m, hz, aFU, aFV)
	a = m.M
	if aFW < 0 {
		goto ad
	}
	mF = m.G1
	aFX = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[160])))
	aFY = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[37])))
	aFZ = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[1])))
	aF0 = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[161])))
	gN = Fn11348(m, mF+934016, aFX, aFY, aFZ, aF0)
	a = m.M
	if gN == 0 {
		goto ad
	}
	aF1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gN)
	a = m.M
	aF2 = m.Env.PyList_Append(m, fa, gN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gN)+76)) = hz
	mG = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < mG {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(hz))) = mG + 1
	if mG == 1073741823 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(hz))) = mG
	if mG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
at:
	aF3 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aF4 = m.G16
	aF5 = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(aF5)+uint32(_consts[47])))
	if aF3 != aF4 {
		goto tN
	}
	aF6 = m.Env.PyDict_SetItem(m, K, LI, gN)
	a = m.M
	LJ = aF6
tO:
	if 0 <= LJ {
		goto tP
	}
	c = gN
	d = K
	e = 318
	f = ai
	g = fa
	h = bS
	goto a
tN:
	aF7 = m.Env.PyObject_SetItem(m, K, LI, gN)
	a = m.M
	LJ = aF7
	goto tO
tP:
	LK = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < LK {
		goto gl
	}
	LL = LK + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = LL
	if LL != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
gl:
	aF8 = m.G1
	aF9 = *(*int32)(unsafe.Add(a, uint32(aF8)+uint32(_consts[156])))
	ii = Fn11350(m, bS, aF9, ai, K)
	a = m.M
	if ii == 0 {
		c = 0
		d = K
		e = p3
		f = ai
		g = fa
		h = bS
		goto a
	}
	aGa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ii)
	a = m.M
	Fn11353(m, fa, ii)
	a = m.M
	LM = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < LM {
		goto gm
	}
	LN = LM + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = LN
	if LN != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
gm:
	LO = m.G1
	aGb = *(*int32)(unsafe.Add(a, uint32(LO)+uint32(_consts[1])))
	aGc = *(*int32)(unsafe.Add(a, uint32(LO)+uint32(_consts[156])))
	aGd = m.Env.PyDict_SetItem(m, aGb, aGc, ii)
	a = m.M
	if !(0 <= aGd) {
		c = ii
		d = K
		e = p3
		f = ai
		g = 0
		h = bS
		goto a
	}
	LP = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < LP {
		goto gn
	}
	LQ = LP + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = LQ
	if LQ != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
gn:
	LR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < LR {
		goto gp
	}
	LS = LR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = LS
	if LS != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
gp:
	LT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < LT {
		goto gq
	}
	LU = LT + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = LU
	if LU != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
gq:
	LV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < LV {
		goto gr
	}
	LW = LV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = LW
	if LW != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
gr:
	aGe = m.G1
	aGf = *(*int32)(unsafe.Add(a, uint32(aGe)+uint32(_consts[56])))
	kU = Fn11347(m, aGf)
	a = m.M
	if kU == 0 {
		r = 1
		q = b
		s = 322
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kU
	bT = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bT == 0 {
		p5 = 0
		t = p5
		u = 322
		v = kU
		w = p5
		x = p5
		goto d
	}
	LX = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < LX {
		goto gs
	}
	LY = LX + -1
	*(*int32)(unsafe.Add(a, uint32(kU))) = LY
	if LY != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, kU)
	a = m.M
gs:
	LZ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < LZ {
		goto tQ
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = LZ + 1
tQ:
	ap = Fn11351(m, bT)
	a = m.M
	if ap == 0 {
		L0 = 0
		t = L0
		u = 322
		v = bT
		w = L0
		x = bT
		goto d
	}
	L3 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < L3 {
		goto gt
	}
	L5 = L3 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = L5
	if L5 != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
gt:
	oj = 322
	bU = Fn11352(m, ap)
	a = m.M
	if bU != 0 {
		goto tR
	}
	Mb = 0
tS:
	Mc = 0
	c = Mc
	d = ap
	e = oj
	f = Mb
	g = Mc
	h = bT
	goto a
tT:
	if ap == bT {
		goto gu
	}
	aGh = m.G1
	aGi = m.Env.PyDict_SetItemString(m, L, aGh+96495, bT)
	a = m.M
	if 0 <= aGi {
		goto gu
	}
	c = L
	d = ap
	e = oj
	f = bU
	g = 0
	h = bT
	goto a
tR:
	L7 = m.G1
	Ma = *(*int32)(unsafe.Add(a, uint32(L7)+uint32(_consts[162])))
	aGg = *(*int32)(unsafe.Add(a, uint32(L7)+uint32(_consts[37])))
	L = Fn11349(m, bU, ap, Ma, Ma, aGg)
	a = m.M
	if L != 0 {
		goto tT
	}
	Mb = bU
	goto tS
gu:
	Md = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < Md {
		goto gv
	}
	Me = Md + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = Me
	if Me != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
gv:
	Mf = 0
	fb = m.Env.PyList_New(m, Mf)
	a = m.M
	if fb == Mf {
		aqG = L
		aqH = ap
		aqI = oj
		aqJ = bU
		goto bQ
	}
	aGj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aGk = m.G16
	Mg = m.G1
	Mh = *(*int32)(unsafe.Add(a, uint32(Mg)+uint32(_consts[163])))
	Mi = *(*int32)(unsafe.Add(a, uint32(Mg)+uint32(_consts[40])))
	if aGj != aGk {
		goto tU
	}
	aGl = m.Env.PyDict_SetItem(m, L, Mi, Mh)
	a = m.M
	Mj = aGl
tV:
	Mk = 0
	if Mk <= Mj {
		goto tW
	}
	c = L
	d = ap
	e = 323
	f = bU
	g = Mk
	h = fb
	goto a
tU:
	aGm = m.Env.PyObject_SetItem(m, L, Mi, Mh)
	a = m.M
	Mj = aGm
	goto tV
tW:
	aGn = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aGo = m.G16
	Ml = m.G1
	Mm = *(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[164])))
	Mn = *(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[42])))
	if aGn != aGo {
		goto tX
	}
	aGp = m.Env.PyDict_SetItem(m, L, Mn, Mm)
	a = m.M
	Mo = aGp
tY:
	p6 = 0
	if p6 <= Mo {
		goto tZ
	}
	c = L
	d = ap
	e = 324
	f = bU
	g = p6
	h = fb
	goto a
tX:
	aGq = m.Env.PyObject_SetItem(m, L, Mn, Mm)
	a = m.M
	Mo = aGq
	goto tY
tZ:
	hA = m.Env.PyDict_New(m)
	a = m.M
	if hA == 0 {
		c = L
		d = ap
		e = 326
		f = bU
		g = p6
		h = fb
		goto a
	}
	Mp = m.G1
	aGr = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[159])))
	aGs = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[152])))
	aGt = m.Env.PyDict_SetItem(m, hA, aGr, aGs)
	a = m.M
	if aGt < 0 {
		goto ae
	}
	Mq = m.G1
	aGu = *(*int32)(unsafe.Add(a, uint32(Mq)+uint32(_consts[34])))
	aGv = *(*int32)(unsafe.Add(a, uint32(Mq)+uint32(_consts[44])))
	aGw = m.Env.PyDict_SetItem(m, hA, aGu, aGv)
	a = m.M
	if aGw < 0 {
		goto ae
	}
	mH = m.G1
	aGx = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[165])))
	aGy = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[37])))
	aGz = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[1])))
	aGA = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[166])))
	gO = Fn11348(m, mH+934032, aGx, aGy, aGz, aGA)
	a = m.M
	if gO == 0 {
		goto ae
	}
	aGB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gO)
	a = m.M
	aGC = m.Env.PyList_Append(m, fb, gO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gO)+76)) = hA
	mI = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < mI {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(hA))) = mI + 1
	if mI == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(hA))) = mI
	if mI != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
au:
	aGD = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aGE = m.G16
	aGF = m.G1
	Mr = *(*int32)(unsafe.Add(a, uint32(aGF)+uint32(_consts[47])))
	if aGD != aGE {
		goto t0
	}
	aGG = m.Env.PyDict_SetItem(m, L, Mr, gO)
	a = m.M
	Ms = aGG
t1:
	Mt = 0
	if Mt <= Ms {
		goto t2
	}
	j = L
	k = ap
	i = gO
	l = 326
	n = bU
	o = Mt
	p = fb
	goto b
t0:
	aGH = m.Env.PyObject_SetItem(m, L, Mr, gO)
	a = m.M
	Ms = aGH
	goto t1
t2:
	Mu = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < Mu {
		goto gw
	}
	Mv = Mu + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = Mv
	if Mv != 0 {
		goto gw
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
gw:
	aGI = m.G1
	aGJ = *(*int32)(unsafe.Add(a, uint32(aGI)+uint32(_consts[162])))
	ij = Fn11350(m, bU, aGJ, ap, L)
	a = m.M
	if ij == 0 {
		c = L
		d = ap
		e = oj
		f = bU
		g = 0
		h = fb
		goto a
	}
	aGK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ij)
	a = m.M
	Fn11353(m, fb, ij)
	a = m.M
	Mw = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < Mw {
		goto gx
	}
	Mx = Mw + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = Mx
	if Mx != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
gx:
	My = 0
	Mz = m.G1
	aGL = *(*int32)(unsafe.Add(a, uint32(Mz)+uint32(_consts[1])))
	aGM = *(*int32)(unsafe.Add(a, uint32(Mz)+uint32(_consts[162])))
	aGN = m.Env.PyDict_SetItem(m, aGL, aGM, ij)
	a = m.M
	if !(My <= aGN) {
		j = L
		k = ap
		i = ij
		l = 322
		n = bU
		o = 0
		p = My
		goto b
	}
	MA = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < MA {
		goto gy
	}
	MB = MA + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = MB
	if MB != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
gy:
	MC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < MC {
		goto gz
	}
	MD = MC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = MD
	if MD != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
gz:
	ME = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ME {
		goto gA
	}
	MF = ME + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = MF
	if MF != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
gA:
	MG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < MG {
		goto gB
	}
	MH = MG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = MH
	if MH != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
gB:
	aGO = m.G1
	aGP = *(*int32)(unsafe.Add(a, uint32(aGO)+uint32(_consts[56])))
	kV = Fn11347(m, aGP)
	a = m.M
	if kV == 0 {
		r = 1
		q = b
		s = 330
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kV
	aV = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aV != 0 {
		goto t3
	}
	ML = kV
	MM = 0
t4:
	p7 = 0
	c = p7
	d = ML
	e = 330
	f = MM
	g = p7
	h = p7
	goto a
t5:
	MN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < MN {
		goto gC
	}
	MO = MN + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = MO
	if MO != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
gC:
	fc = Fn11352(m, cW)
	a = m.M
	if fc != 0 {
		goto t6
	}
	MP = 0
	t = cW
	u = 330
	v = aV
	w = MP
	x = MP
	goto d
t3:
	MI = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < MI {
		goto gD
	}
	MJ = MI + -1
	*(*int32)(unsafe.Add(a, uint32(kV))) = MJ
	if MJ != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, kV)
	a = m.M
gD:
	MK = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < MK {
		goto t7
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = MK + 1
t7:
	cW = Fn11351(m, aV)
	a = m.M
	if cW != 0 {
		goto t5
	}
	ML = aV
	MM = aV
	goto t4
t6:
	MQ = m.G1
	MR = *(*int32)(unsafe.Add(a, uint32(MQ)+uint32(_consts[167])))
	aGQ = *(*int32)(unsafe.Add(a, uint32(MQ)+uint32(_consts[37])))
	aW = Fn11349(m, fc, cW, MR, MR, aGQ)
	a = m.M
	if aW == 0 {
		MS = 0
		c = cW
		d = fc
		e = 330
		f = aV
		g = MS
		h = MS
		goto a
	}
	if cW == aV {
		goto t8
	}
	MT = 0
	aGR = m.G1
	aGS = m.Env.PyDict_SetItemString(m, aW, aGR+96495, aV)
	a = m.M
	if !(MT <= aGS) {
		j = cW
		k = fc
		i = aW
		l = 330
		n = aV
		o = 0
		p = MT
		goto b
	}
t8:
	MU = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < MU {
		goto gE
	}
	MV = MU + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = MV
	if MV != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
gE:
	aGT = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aGU = m.G16
	MW = m.G1
	MX = *(*int32)(unsafe.Add(a, uint32(MW)+uint32(_consts[168])))
	MY = *(*int32)(unsafe.Add(a, uint32(MW)+uint32(_consts[40])))
	if aGT != aGU {
		goto t9
	}
	aGV = m.Env.PyDict_SetItem(m, aW, MY, MX)
	a = m.M
	MZ = aGV
ua:
	M0 = 0
	if M0 <= MZ {
		goto ub
	}
	gv = cW
	gw = fc
	gx = aW
	gy = 331
	gz = M0
	goto o
t9:
	aGW = m.Env.PyObject_SetItem(m, aW, MY, MX)
	a = m.M
	MZ = aGW
	goto ua
ub:
	aGX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aGY = m.G16
	M1 = m.G1
	M2 = *(*int32)(unsafe.Add(a, uint32(M1)+uint32(_consts[169])))
	M3 = *(*int32)(unsafe.Add(a, uint32(M1)+uint32(_consts[42])))
	if aGX != aGY {
		goto uc
	}
	aGZ = m.Env.PyDict_SetItem(m, aW, M3, M2)
	a = m.M
	M4 = aGZ
ud:
	p8 = 0
	if p8 <= M4 {
		goto ue
	}
	gv = cW
	gw = fc
	gx = aW
	gy = 332
	gz = p8
	goto o
uc:
	aG0 = m.Env.PyObject_SetItem(m, aW, M3, M2)
	a = m.M
	M4 = aG0
	goto ud
ue:
	aG1 = m.G1
	aG2 = *(*int32)(unsafe.Add(a, uint32(aG1)+uint32(_consts[167])))
	jm = Fn11350(m, fc, aG2, cW, aW)
	a = m.M
	if jm == 0 {
		gv = cW
		gw = fc
		gx = aW
		gy = 330
		gz = p8
		goto o
	}
	aG3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jm)
	a = m.M
	M5 = m.G1
	aG4 = *(*int32)(unsafe.Add(a, uint32(M5)+uint32(_consts[1])))
	aG5 = *(*int32)(unsafe.Add(a, uint32(M5)+uint32(_consts[167])))
	aG6 = m.Env.PyDict_SetItem(m, aG4, aG5, jm)
	a = m.M
	if !(0 <= aG6) {
		M6 = 0
		j = cW
		k = fc
		i = aW
		l = 330
		n = jm
		o = M6
		p = M6
		goto b
	}
	M7 = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < M7 {
		goto gF
	}
	M8 = M7 + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = M8
	if M8 != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
gF:
	M9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < M9 {
		goto gG
	}
	Na = M9 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = Na
	if Na != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
gG:
	Nb = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < Nb {
		goto gH
	}
	Nc = Nb + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = Nc
	if Nc != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
gH:
	Nd = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < Nd {
		goto gI
	}
	Ne = Nd + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = Ne
	if Ne != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
gI:
	aG7 = m.G1
	aG8 = *(*int32)(unsafe.Add(a, uint32(aG7)+uint32(_consts[56])))
	kW = Fn11347(m, aG8)
	a = m.M
	if kW == 0 {
		r = 1
		q = b
		s = 335
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kW
	bV = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bV == 0 {
		E = kW
		F = b
		G = 335
		H = 0
		goto f
	}
	Nf = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < Nf {
		goto gJ
	}
	Ng = Nf + -1
	*(*int32)(unsafe.Add(a, uint32(kW))) = Ng
	if Ng != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, kW)
	a = m.M
gJ:
	Nh = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < Nh {
		goto uf
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = Nh + 1
uf:
	aj = Fn11351(m, bV)
	a = m.M
	if aj == 0 {
		sk = bV
		aqb = 335
		goto b1
	}
	Ni = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < Ni {
		goto gK
	}
	Nj = Ni + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = Nj
	if Nj != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
gK:
	kX = 335
	bW = Fn11352(m, aj)
	a = m.M
	if bW == 0 {
		j2 = bV
		j3 = aj
		j4 = kX
		goto w
	}
	Nk = m.G1
	Nl = *(*int32)(unsafe.Add(a, uint32(Nk)+uint32(_consts[170])))
	aG9 = *(*int32)(unsafe.Add(a, uint32(Nk)+uint32(_consts[37])))
	N = Fn11349(m, bW, aj, Nl, Nl, aG9)
	a = m.M
	if N == 0 {
		ap6 = bW
		ap7 = bV
		ap8 = aj
		ap9 = kX
		goto b2
	}
	if aj == bV {
		goto ug
	}
	aHa = m.G1
	aHb = m.Env.PyDict_SetItemString(m, N, aHa+96495, bV)
	a = m.M
	if aHb < 0 {
		sf = bW
		sg = bV
		sh = aj
		si = kX
		sj = N
		goto af
	}
ug:
	Nm = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < Nm {
		goto gL
	}
	Nn = Nm + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = Nn
	if Nn != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
gL:
	fd = m.Env.PyList_New(m, int32(0))
	a = m.M
	if fd == 0 {
		fx = bW
		fy = aj
		fz = kX
		fA = N
		fB = 0
		goto n
	}
	aHc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aHd = m.G16
	No = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(No)+uint32(_consts[171])))
	Nq = *(*int32)(unsafe.Add(a, uint32(No)+uint32(_consts[40])))
	if aHc != aHd {
		goto uh
	}
	aHe = m.Env.PyDict_SetItem(m, N, Nq, Np)
	a = m.M
	Nr = aHe
ui:
	Ns = 0
	if Ns <= Nr {
		goto uj
	}
	j = bW
	k = fd
	i = aj
	l = 336
	n = N
	o = 0
	p = Ns
	goto b
uh:
	aHf = m.Env.PyObject_SetItem(m, N, Nq, Np)
	a = m.M
	Nr = aHf
	goto ui
uj:
	aHg = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aHh = m.G16
	Nt = m.G1
	Nu = *(*int32)(unsafe.Add(a, uint32(Nt)+uint32(_consts[158])))
	Nv = *(*int32)(unsafe.Add(a, uint32(Nt)+uint32(_consts[42])))
	if aHg != aHh {
		goto uk
	}
	aHi = m.Env.PyDict_SetItem(m, N, Nv, Nu)
	a = m.M
	Nw = aHi
ul:
	p9 = 0
	if p9 <= Nw {
		goto um
	}
	j = bW
	k = fd
	i = aj
	l = 337
	n = N
	o = 0
	p = p9
	goto b
uk:
	aHj = m.Env.PyObject_SetItem(m, N, Nv, Nu)
	a = m.M
	Nw = aHj
	goto ul
um:
	hB = m.Env.PyDict_New(m)
	a = m.M
	if hB == 0 {
		j = bW
		k = fd
		i = aj
		l = 339
		n = N
		o = 0
		p = p9
		goto b
	}
	Nx = m.G1
	aHk = *(*int32)(unsafe.Add(a, uint32(Nx)+uint32(_consts[159])))
	aHl = *(*int32)(unsafe.Add(a, uint32(Nx)+uint32(_consts[152])))
	aHm = m.Env.PyDict_SetItem(m, hB, aHk, aHl)
	a = m.M
	if aHm < 0 {
		goto ag
	}
	Ny = m.G1
	aHn = *(*int32)(unsafe.Add(a, uint32(Ny)+uint32(_consts[34])))
	aHo = *(*int32)(unsafe.Add(a, uint32(Ny)+uint32(_consts[44])))
	aHp = m.Env.PyDict_SetItem(m, hB, aHn, aHo)
	a = m.M
	if aHp < 0 {
		goto ag
	}
	mJ = m.G1
	aHq = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[172])))
	aHr = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[37])))
	aHs = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[1])))
	aHt = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[173])))
	gP = Fn11348(m, mJ+934048, aHq, aHr, aHs, aHt)
	a = m.M
	if gP == 0 {
		goto ag
	}
	aHu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gP)
	a = m.M
	aHv = m.Env.PyList_Append(m, fd, gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gP)+76)) = hB
	mK = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < mK {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(hB))) = mK + 1
	if mK == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(hB))) = mK
	if mK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
av:
	aHw = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aHx = m.G16
	aHy = m.G1
	Nz = *(*int32)(unsafe.Add(a, uint32(aHy)+uint32(_consts[47])))
	if aHw != aHx {
		goto un
	}
	aHz = m.Env.PyDict_SetItem(m, N, Nz, gP)
	a = m.M
	NA = aHz
uo:
	if 0 <= NA {
		goto up
	}
	j = bW
	k = fd
	i = aj
	l = 339
	n = N
	o = gP
	p = 0
	goto b
un:
	aHA = m.Env.PyObject_SetItem(m, N, Nz, gP)
	a = m.M
	NA = aHA
	goto uo
up:
	NB = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < NB {
		goto gM
	}
	NC = NB + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = NC
	if NC != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
gM:
	aHB = m.G1
	aHC = *(*int32)(unsafe.Add(a, uint32(aHB)+uint32(_consts[170])))
	ik = Fn11350(m, bW, aHC, aj, N)
	a = m.M
	if ik == 0 {
		ND = 0
		j = bW
		k = fd
		i = aj
		l = kX
		n = N
		o = ND
		p = ND
		goto b
	}
	aHD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ik)
	a = m.M
	Fn11353(m, fd, ik)
	a = m.M
	NE = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < NE {
		goto gN
	}
	NF = NE + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = NF
	if NF != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
gN:
	NG = 0
	NH = m.G1
	aHE = *(*int32)(unsafe.Add(a, uint32(NH)+uint32(_consts[1])))
	aHF = *(*int32)(unsafe.Add(a, uint32(NH)+uint32(_consts[170])))
	aHG = m.Env.PyDict_SetItem(m, aHE, aHF, ik)
	a = m.M
	if !(NG <= aHG) {
		j = bW
		k = NG
		i = aj
		l = kX
		n = N
		o = ik
		p = 0
		goto b
	}
	NI = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < NI {
		goto gO
	}
	NJ = NI + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = NJ
	if NJ != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
gO:
	NK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < NK {
		goto gP
	}
	NL = NK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = NL
	if NL != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
gP:
	NM = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < NM {
		goto gQ
	}
	NN = NM + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = NN
	if NN != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
gQ:
	NO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < NO {
		goto gR
	}
	NP = NO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = NP
	if NP != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
gR:
	aHH = m.G1
	aHI = *(*int32)(unsafe.Add(a, uint32(aHH)+uint32(_consts[56])))
	kY = Fn11347(m, aHI)
	a = m.M
	if kY == 0 {
		r = 1
		q = b
		s = 343
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kY
	NQ = 0
	bX = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bX == 0 {
		j2 = NQ
		j3 = kY
		j4 = 343
		goto w
	}
	NR = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < NR {
		goto gS
	}
	NS = NR + -1
	*(*int32)(unsafe.Add(a, uint32(kY))) = NS
	if NS != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, kY)
	a = m.M
gS:
	NT = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < NT {
		goto uq
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = NT + 1
uq:
	ak = Fn11351(m, bX)
	a = m.M
	if ak == 0 {
		sd = bX
		ap3 = NQ
		ap4 = 343
		goto b3
	}
	NU = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < NU {
		goto gT
	}
	NV = NU + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = NV
	if NV != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
gT:
	bY = Fn11352(m, ak)
	a = m.M
	if bY == 0 {
		NW = 0
		t = bX
		u = 343
		v = ak
		w = NW
		x = NW
		goto d
	}
	mL = 343
	NX = m.G1
	NY = *(*int32)(unsafe.Add(a, uint32(NX)+uint32(_consts[174])))
	aHJ = *(*int32)(unsafe.Add(a, uint32(NX)+uint32(_consts[37])))
	O = Fn11349(m, bY, ak, NY, NY, aHJ)
	a = m.M
	if O == 0 {
		fx = bX
		fy = bY
		fz = mL
		fA = ak
		fB = 0
		goto n
	}
	if ak == bX {
		goto ur
	}
	NZ = 0
	aHK = m.G1
	aHL = m.Env.PyDict_SetItemString(m, O, aHK+96495, bX)
	a = m.M
	if !(NZ <= aHL) {
		j = bX
		k = NZ
		i = bY
		l = mL
		n = ak
		o = O
		p = 0
		goto b
	}
ur:
	N0 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < N0 {
		goto gU
	}
	N1 = N0 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = N1
	if N1 != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
gU:
	qa = 0
	fe = m.Env.PyList_New(m, qa)
	a = m.M
	if fe == qa {
		ow = qa
		ox = bY
		oy = mL
		oz = ak
		oA = O
		goto N
	}
	aHM = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aHN = m.G16
	N2 = m.G1
	N3 = *(*int32)(unsafe.Add(a, uint32(N2)+uint32(_consts[175])))
	N4 = *(*int32)(unsafe.Add(a, uint32(N2)+uint32(_consts[40])))
	if aHM != aHN {
		goto us
	}
	aHO = m.Env.PyDict_SetItem(m, O, N4, N3)
	a = m.M
	N5 = aHO
ut:
	N6 = 0
	if N6 <= N5 {
		goto uu
	}
	j = fe
	k = N6
	i = bY
	l = 344
	n = ak
	o = O
	p = 0
	goto b
us:
	aHP = m.Env.PyObject_SetItem(m, O, N4, N3)
	a = m.M
	N5 = aHP
	goto ut
uu:
	aHQ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aHR = m.G16
	N7 = m.G1
	N8 = *(*int32)(unsafe.Add(a, uint32(N7)+uint32(_consts[164])))
	N9 = *(*int32)(unsafe.Add(a, uint32(N7)+uint32(_consts[42])))
	if aHQ != aHR {
		goto uv
	}
	aHS = m.Env.PyDict_SetItem(m, O, N9, N8)
	a = m.M
	Oa = aHS
uw:
	qb = 0
	if qb <= Oa {
		goto ux
	}
	j = fe
	k = qb
	i = bY
	l = 345
	n = ak
	o = O
	p = 0
	goto b
uv:
	aHT = m.Env.PyObject_SetItem(m, O, N9, N8)
	a = m.M
	Oa = aHT
	goto uw
ux:
	hC = m.Env.PyDict_New(m)
	a = m.M
	if hC == 0 {
		j = fe
		k = qb
		i = bY
		l = 347
		n = ak
		o = O
		p = 0
		goto b
	}
	Ob = m.G1
	aHU = *(*int32)(unsafe.Add(a, uint32(Ob)+uint32(_consts[159])))
	aHV = *(*int32)(unsafe.Add(a, uint32(Ob)+uint32(_consts[152])))
	aHW = m.Env.PyDict_SetItem(m, hC, aHU, aHV)
	a = m.M
	if aHW < 0 {
		goto ah
	}
	Oc = m.G1
	aHX = *(*int32)(unsafe.Add(a, uint32(Oc)+uint32(_consts[34])))
	aHY = *(*int32)(unsafe.Add(a, uint32(Oc)+uint32(_consts[44])))
	aHZ = m.Env.PyDict_SetItem(m, hC, aHX, aHY)
	a = m.M
	if aHZ < 0 {
		goto ah
	}
	mM = m.G1
	aH0 = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[176])))
	aH1 = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[37])))
	aH2 = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[1])))
	aH3 = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[177])))
	gQ = Fn11348(m, mM+934064, aH0, aH1, aH2, aH3)
	a = m.M
	if gQ == 0 {
		goto ah
	}
	aH4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gQ)
	a = m.M
	aH5 = m.Env.PyList_Append(m, fe, gQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gQ)+76)) = hC
	mN = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < mN {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(hC))) = mN + 1
	if mN == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(hC))) = mN
	if mN != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
aw:
	aH6 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aH7 = m.G16
	aH8 = m.G1
	Od = *(*int32)(unsafe.Add(a, uint32(aH8)+uint32(_consts[47])))
	if aH6 != aH7 {
		goto uy
	}
	aH9 = m.Env.PyDict_SetItem(m, O, Od, gQ)
	a = m.M
	Oe = aH9
uz:
	Of = 0
	if Of <= Oe {
		goto uA
	}
	j = fe
	k = Of
	i = bY
	l = 347
	n = ak
	o = O
	p = gQ
	goto b
uy:
	aIa = m.Env.PyObject_SetItem(m, O, Od, gQ)
	a = m.M
	Oe = aIa
	goto uz
uA:
	Og = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < Og {
		goto gV
	}
	Oh = Og + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = Oh
	if Oh != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
gV:
	aIb = m.G1
	aIc = *(*int32)(unsafe.Add(a, uint32(aIb)+uint32(_consts[174])))
	il = Fn11350(m, bY, aIc, ak, O)
	a = m.M
	if il == 0 {
		Oi = 0
		j = fe
		k = Oi
		i = bY
		l = mL
		n = ak
		o = O
		p = Oi
		goto b
	}
	aId = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, il)
	a = m.M
	Fn11353(m, fe, il)
	a = m.M
	Oj = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < Oj {
		goto gW
	}
	Ok = Oj + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = Ok
	if Ok != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
gW:
	Ol = 0
	Om = m.G1
	aIe = *(*int32)(unsafe.Add(a, uint32(Om)+uint32(_consts[1])))
	aIf = *(*int32)(unsafe.Add(a, uint32(Om)+uint32(_consts[174])))
	aIg = m.Env.PyDict_SetItem(m, aIe, aIf, il)
	a = m.M
	if !(Ol <= aIg) {
		j = 0
		k = Ol
		i = bY
		l = mL
		n = ak
		o = O
		p = il
		goto b
	}
	On = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < On {
		goto gX
	}
	Oo = On + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = Oo
	if Oo != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
gX:
	Op = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < Op {
		goto gY
	}
	Oq = Op + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = Oq
	if Oq != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
gY:
	Or = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < Or {
		goto gZ
	}
	Os = Or + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = Os
	if Os != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
gZ:
	Ot = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < Ot {
		goto g0
	}
	Ou = Ot + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = Ou
	if Ou != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
g0:
	aIh = m.G1
	aIi = *(*int32)(unsafe.Add(a, uint32(aIh)+uint32(_consts[56])))
	kZ = Fn11347(m, aIi)
	a = m.M
	if kZ == 0 {
		r = 1
		q = b
		s = 351
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kZ
	bZ = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bZ == 0 {
		apY = 0
		apZ = 351
		ap0 = kZ
		goto b4
	}
	Ov = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < Ov {
		goto g1
	}
	Ow = Ov + -1
	*(*int32)(unsafe.Add(a, uint32(kZ))) = Ow
	if Ow != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, kZ)
	a = m.M
g1:
	Ox = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < Ox {
		goto uB
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = Ox + 1
uB:
	ok = 351
	aX = Fn11351(m, bZ)
	a = m.M
	if aX == 0 {
		apV = bZ
		apW = ok
		goto b5
	}
	Oy = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < Oy {
		goto g2
	}
	Oz = Oy + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = Oz
	if Oz != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
g2:
	OA = 0
	dD = Fn11352(m, aX)
	a = m.M
	if dD == 0 {
		iA = OA
		iB = bZ
		iC = ok
		iD = aX
		iE = 0
		goto t
	}
	OB = m.G1
	OC = *(*int32)(unsafe.Add(a, uint32(OB)+uint32(_consts[178])))
	aIj = *(*int32)(unsafe.Add(a, uint32(OB)+uint32(_consts[37])))
	T = Fn11349(m, dD, aX, OC, OC, aIj)
	a = m.M
	if T == 0 {
		ow = OA
		ox = bZ
		oy = ok
		oz = dD
		oA = aX
		goto N
	}
	if aX == bZ {
		goto uC
	}
	OD = 0
	aIk = m.G1
	aIl = m.Env.PyDict_SetItemString(m, T, aIk+96495, bZ)
	a = m.M
	if !(OD <= aIl) {
		j = 0
		k = OD
		i = bZ
		l = ok
		n = dD
		o = aX
		p = T
		goto b
	}
uC:
	OE = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < OE {
		goto g3
	}
	OF = OE + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = OF
	if OF != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
g3:
	OG = 0
	gR = m.Env.PyList_New(m, OG)
	a = m.M
	if gR == 0 {
		t = OG
		u = 351
		v = dD
		w = aX
		x = T
		goto d
	}
	aIm = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aIn = m.G16
	OH = m.G1
	OI = *(*int32)(unsafe.Add(a, uint32(OH)+uint32(_consts[179])))
	OJ = *(*int32)(unsafe.Add(a, uint32(OH)+uint32(_consts[40])))
	if aIm != aIn {
		goto uD
	}
	aIo = m.Env.PyDict_SetItem(m, T, OJ, OI)
	a = m.M
	OK = aIo
uE:
	OL = 0
	if OL <= OK {
		goto uF
	}
	sb = OL
	sc = 352
	goto ai
uD:
	aIp = m.Env.PyObject_SetItem(m, T, OJ, OI)
	a = m.M
	OK = aIp
	goto uE
uF:
	aIq = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aIr = m.G16
	OM = m.G1
	ON = *(*int32)(unsafe.Add(a, uint32(OM)+uint32(_consts[158])))
	OO = *(*int32)(unsafe.Add(a, uint32(OM)+uint32(_consts[42])))
	if aIq != aIr {
		goto uG
	}
	aIs = m.Env.PyDict_SetItem(m, T, OO, ON)
	a = m.M
	OP = aIs
uH:
	qc = 0
	if qc <= OP {
		goto uI
	}
	sb = qc
	sc = 353
	goto ai
uG:
	aIt = m.Env.PyObject_SetItem(m, T, OO, ON)
	a = m.M
	OP = aIt
	goto uH
uI:
	hD = m.Env.PyDict_New(m)
	a = m.M
	if hD == 0 {
		j = qc
		k = 0
		i = gR
		l = 355
		n = dD
		o = aX
		p = T
		goto b
	}
	OQ = 0
	OR = m.G1
	aIu = *(*int32)(unsafe.Add(a, uint32(OR)+uint32(_consts[159])))
	aIv = *(*int32)(unsafe.Add(a, uint32(OR)+uint32(_consts[152])))
	aIw = m.Env.PyDict_SetItem(m, hD, aIu, aIv)
	a = m.M
	if aIw < OQ {
		sa = OQ
		goto aj
	}
	qd = 0
	OS = m.G1
	aIx = *(*int32)(unsafe.Add(a, uint32(OS)+uint32(_consts[34])))
	aIy = *(*int32)(unsafe.Add(a, uint32(OS)+uint32(_consts[44])))
	aIz = m.Env.PyDict_SetItem(m, hD, aIx, aIy)
	a = m.M
	if aIz < qd {
		sa = qd
		goto aj
	}
	mO = m.G1
	aIA = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[180])))
	aIB = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[37])))
	aIC = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[1])))
	aID = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[181])))
	gS = Fn11348(m, mO+934080, aIA, aIB, aIC, aID)
	a = m.M
	if gS == 0 {
		sa = qd
		goto aj
	}
	aIE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gS)
	a = m.M
	aIF = m.Env.PyList_Append(m, gR, gS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gS)+76)) = hD
	mP = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < mP {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(hD))) = mP + 1
	if mP == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(hD))) = mP
	if mP != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
ax:
	aIG = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aIH = m.G16
	aII = m.G1
	OT = *(*int32)(unsafe.Add(a, uint32(aII)+uint32(_consts[47])))
	if aIG != aIH {
		goto uJ
	}
	aIJ = m.Env.PyDict_SetItem(m, T, OT, gS)
	a = m.M
	OU = aIJ
uK:
	if 0 <= OU {
		goto uL
	}
	j = 0
	k = gS
	i = gR
	l = 355
	n = dD
	o = aX
	p = T
	goto b
uJ:
	aIK = m.Env.PyObject_SetItem(m, T, OT, gS)
	a = m.M
	OU = aIK
	goto uK
uL:
	OV = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < OV {
		goto g4
	}
	OW = OV + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = OW
	if OW != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
g4:
	aIL = m.G1
	aIM = *(*int32)(unsafe.Add(a, uint32(aIL)+uint32(_consts[178])))
	im = Fn11350(m, dD, aIM, aX, T)
	a = m.M
	if im == 0 {
		sb = 0
		sc = 351
		goto ai
	}
	aIN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, im)
	a = m.M
	Fn11353(m, gR, im)
	a = m.M
	OX = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < OX {
		goto g5
	}
	OY = OX + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = OY
	if OY != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
g5:
	OZ = 0
	O0 = m.G1
	aIO = *(*int32)(unsafe.Add(a, uint32(O0)+uint32(_consts[1])))
	aIP = *(*int32)(unsafe.Add(a, uint32(O0)+uint32(_consts[178])))
	aIQ = m.Env.PyDict_SetItem(m, aIO, aIP, im)
	a = m.M
	if !(OZ <= aIQ) {
		c = OZ
		d = im
		e = 351
		f = dD
		g = aX
		h = T
		goto a
	}
	O1 = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < O1 {
		goto g6
	}
	O2 = O1 + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = O2
	if O2 != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
g6:
	O3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < O3 {
		goto g7
	}
	O4 = O3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = O4
	if O4 != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
g7:
	O5 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < O5 {
		goto g8
	}
	O6 = O5 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = O6
	if O6 != 0 {
		goto g8
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
g8:
	O7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < O7 {
		goto g9
	}
	O8 = O7 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = O8
	if O8 != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
g9:
	aIR = m.G1
	aIS = *(*int32)(unsafe.Add(a, uint32(aIR)+uint32(_consts[56])))
	k0 = Fn11347(m, aIS)
	a = m.M
	if k0 == 0 {
		r = 1
		q = b
		s = 359
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k0
	aY = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aY == 0 {
		gt = 359
		gu = k0
		goto p
	}
	O9 = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < O9 {
		goto ha
	}
	Pa = O9 + -1
	*(*int32)(unsafe.Add(a, uint32(k0))) = Pa
	if Pa != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, k0)
	a = m.M
ha:
	Pb = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Pb {
		goto uM
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = Pb + 1
uM:
	qe = 359
	aq = Fn11351(m, aY)
	a = m.M
	if aq == 0 {
		Pc = 0
		t = Pc
		u = qe
		v = aY
		w = aY
		x = Pc
		goto d
	}
	Pd = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Pd {
		goto hb
	}
	Pe = Pd + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = Pe
	if Pe != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
hb:
	cX = Fn11352(m, aq)
	a = m.M
	if cX != 0 {
		goto py
	}
	qf = qe
	qg = aY
	qh = aq
	goto bM
pz:
	if aq == aY {
		goto uN
	}
	Pi = 0
	aIU = m.G1
	aIV = m.Env.PyDict_SetItemString(m, R, aIU+96495, aY)
	a = m.M
	if !(Pi <= aIV) {
		c = Pi
		d = R
		e = 359
		f = aY
		g = cX
		h = aq
		goto a
	}
uN:
	Pj = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Pj {
		goto hc
	}
	Pk = Pj + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = Pk
	if Pk != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
hc:
	qi = 359
	fV = m.Env.PyList_New(m, int32(0))
	a = m.M
	if fV == 0 {
		Pl = 0
		c = Pl
		d = R
		e = qi
		f = Pl
		g = cX
		h = aq
		goto a
	}
	aIW = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aIX = m.G16
	Pm = m.G1
	Pn = *(*int32)(unsafe.Add(a, uint32(Pm)+uint32(_consts[182])))
	Po = *(*int32)(unsafe.Add(a, uint32(Pm)+uint32(_consts[40])))
	if aIW != aIX {
		goto uO
	}
	aIY = m.Env.PyDict_SetItem(m, R, Po, Pn)
	a = m.M
	Pp = aIY
uP:
	Pq = 0
	if Pq <= Pp {
		goto uQ
	}
	c = Pq
	d = R
	e = 360
	f = fV
	g = cX
	h = aq
	goto a
uO:
	aIZ = m.Env.PyObject_SetItem(m, R, Po, Pn)
	a = m.M
	Pp = aIZ
	goto uP
uQ:
	aI0 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aI1 = m.G16
	Pr = m.G1
	Ps = *(*int32)(unsafe.Add(a, uint32(Pr)+uint32(_consts[164])))
	Pt = *(*int32)(unsafe.Add(a, uint32(Pr)+uint32(_consts[42])))
	if aI0 != aI1 {
		goto uR
	}
	aI2 = m.Env.PyDict_SetItem(m, R, Pt, Ps)
	a = m.M
	Pu = aI2
uS:
	qj = 0
	if qj <= Pu {
		goto uT
	}
	c = qj
	d = R
	e = 361
	f = fV
	g = cX
	h = aq
	goto a
uR:
	aI3 = m.Env.PyObject_SetItem(m, R, Pt, Ps)
	a = m.M
	Pu = aI3
	goto uS
uT:
	hE = m.Env.PyDict_New(m)
	a = m.M
	if hE == 0 {
		apU = qj
		goto b6
	}
	Pv = m.G1
	aI4 = *(*int32)(unsafe.Add(a, uint32(Pv)+uint32(_consts[159])))
	aI5 = *(*int32)(unsafe.Add(a, uint32(Pv)+uint32(_consts[152])))
	aI6 = m.Env.PyDict_SetItem(m, hE, aI4, aI5)
	a = m.M
	if aI6 < 0 {
		goto ak
	}
	Pw = m.G1
	aI7 = *(*int32)(unsafe.Add(a, uint32(Pw)+uint32(_consts[34])))
	aI8 = *(*int32)(unsafe.Add(a, uint32(Pw)+uint32(_consts[44])))
	aI9 = m.Env.PyDict_SetItem(m, hE, aI7, aI8)
	a = m.M
	if aI9 < 0 {
		goto ak
	}
	mQ = m.G1
	aJa = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[183])))
	aJb = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[37])))
	aJc = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[1])))
	aJd = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[184])))
	gT = Fn11348(m, mQ+934096, aJa, aJb, aJc, aJd)
	a = m.M
	if gT == 0 {
		goto ak
	}
	aJe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gT)
	a = m.M
	aJf = m.Env.PyList_Append(m, fV, gT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gT)+76)) = hE
	mR = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < mR {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(hE))) = mR + 1
	if mR == 1073741823 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(hE))) = mR
	if mR != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
ay:
	aJg = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aJh = m.G16
	aJi = m.G1
	Px = *(*int32)(unsafe.Add(a, uint32(aJi)+uint32(_consts[47])))
	if aJg != aJh {
		goto uU
	}
	aJj = m.Env.PyDict_SetItem(m, R, Px, gT)
	a = m.M
	Py = aJj
uV:
	if Py < 0 {
		apU = gT
		goto b6
	}
	Pz = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < Pz {
		goto hd
	}
	PA = Pz + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = PA
	if PA != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
hd:
	aJl = m.G1
	aJm = *(*int32)(unsafe.Add(a, uint32(aJl)+uint32(_consts[58])))
	in = Fn11350(m, cX, aJm, aq, R)
	a = m.M
	if in != 0 {
		goto uW
	}
	c = 0
	d = R
	e = qi
	f = fV
	g = cX
	h = aq
	goto a
uU:
	aJk = m.Env.PyObject_SetItem(m, R, Px, gT)
	a = m.M
	Py = aJk
	goto uV
uW:
	aJn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, in)
	a = m.M
	Fn11353(m, fV, in)
	a = m.M
	PB = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < PB {
		goto he
	}
	PC = PB + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = PC
	if PC != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
he:
	PD = m.G1
	aJo = *(*int32)(unsafe.Add(a, uint32(PD)+uint32(_consts[1])))
	aJp = *(*int32)(unsafe.Add(a, uint32(PD)+uint32(_consts[58])))
	aJq = m.Env.PyDict_SetItem(m, aJo, aJp, in)
	a = m.M
	if !(0 <= aJq) {
		c = in
		d = R
		e = qi
		f = 0
		g = cX
		h = aq
		goto a
	}
	PE = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < PE {
		goto hf
	}
	PF = PE + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = PF
	if PF != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
hf:
	PG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < PG {
		goto hg
	}
	PH = PG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = PH
	if PH != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
hg:
	PI = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < PI {
		goto hh
	}
	PJ = PI + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = PJ
	if PJ != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
hh:
	PK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < PK {
		goto hi
	}
	PL = PK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = PL
	if PL != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
hi:
	aJr = m.G1
	aJs = *(*int32)(unsafe.Add(a, uint32(aJr)+uint32(_consts[56])))
	k1 = Fn11347(m, aJs)
	a = m.M
	if k1 == 0 {
		r = 1
		q = b
		s = 367
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k1
	b0 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if b0 == 0 {
		ab = b
		ac = 367
		ad = k1
		goto g
	}
	PM = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < PM {
		goto hj
	}
	PN = PM + -1
	*(*int32)(unsafe.Add(a, uint32(k1))) = PN
	if PN != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, k1)
	a = m.M
hj:
	PO = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < PO {
		goto uX
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = PO + 1
uX:
	ar = Fn11351(m, b0)
	a = m.M
	if ar == 0 {
		iF = 367
		h2 = b0
		goto s
	}
	PP = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < PP {
		goto hk
	}
	PQ = PP + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = PQ
	if PQ != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
hk:
	mS = 367
	cY = Fn11352(m, ar)
	a = m.M
	if cY == 0 {
		oE = ar
		oF = mS
		oG = 0
		oH = b0
		goto L
	}
	PR = m.G1
	PS = *(*int32)(unsafe.Add(a, uint32(PR)+uint32(_consts[185])))
	aJt = *(*int32)(unsafe.Add(a, uint32(PR)+uint32(_consts[37])))
	S = Fn11349(m, cY, ar, PS, PS, aJt)
	a = m.M
	if S == 0 {
		PT = 0
		c = PT
		d = ar
		e = mS
		f = PT
		g = b0
		h = cY
		goto a
	}
	if ar == b0 {
		goto uY
	}
	aJu = m.G1
	aJv = m.Env.PyDict_SetItemString(m, S, aJu+96495, b0)
	a = m.M
	if !(0 <= aJv) {
		c = S
		d = ar
		e = mS
		f = 0
		g = b0
		h = cY
		goto a
	}
uY:
	PU = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < PU {
		goto hl
	}
	PV = PU + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = PV
	if PV != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
hl:
	fW = m.Env.PyList_New(m, int32(0))
	a = m.M
	if fW == 0 {
		PW = 0
		c = S
		d = ar
		e = mS
		f = PW
		g = PW
		h = cY
		goto a
	}
	aJw = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aJx = m.G16
	PX = m.G1
	PY = *(*int32)(unsafe.Add(a, uint32(PX)+uint32(_consts[186])))
	PZ = *(*int32)(unsafe.Add(a, uint32(PX)+uint32(_consts[40])))
	if aJw != aJx {
		goto uZ
	}
	aJy = m.Env.PyDict_SetItem(m, S, PZ, PY)
	a = m.M
	P0 = aJy
u0:
	P1 = 0
	if P1 <= P0 {
		goto u1
	}
	c = S
	d = ar
	e = 368
	f = P1
	g = fW
	h = cY
	goto a
uZ:
	aJz = m.Env.PyObject_SetItem(m, S, PZ, PY)
	a = m.M
	P0 = aJz
	goto u0
u1:
	aJA = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aJB = m.G16
	P2 = m.G1
	P3 = *(*int32)(unsafe.Add(a, uint32(P2)+uint32(_consts[187])))
	P4 = *(*int32)(unsafe.Add(a, uint32(P2)+uint32(_consts[42])))
	if aJA != aJB {
		goto u2
	}
	aJC = m.Env.PyDict_SetItem(m, S, P4, P3)
	a = m.M
	P5 = aJC
u3:
	qk = 0
	if qk <= P5 {
		goto u4
	}
	c = S
	d = ar
	e = 369
	f = qk
	g = fW
	h = cY
	goto a
u2:
	aJD = m.Env.PyObject_SetItem(m, S, P4, P3)
	a = m.M
	P5 = aJD
	goto u3
u4:
	hF = m.Env.PyDict_New(m)
	a = m.M
	if hF == 0 {
		apT = qk
		goto b7
	}
	P6 = m.G1
	aJE = *(*int32)(unsafe.Add(a, uint32(P6)+uint32(_consts[159])))
	aJF = *(*int32)(unsafe.Add(a, uint32(P6)+uint32(_consts[152])))
	aJG = m.Env.PyDict_SetItem(m, hF, aJE, aJF)
	a = m.M
	if aJG < 0 {
		goto al
	}
	P7 = m.G1
	aJH = *(*int32)(unsafe.Add(a, uint32(P7)+uint32(_consts[34])))
	aJI = *(*int32)(unsafe.Add(a, uint32(P7)+uint32(_consts[44])))
	aJJ = m.Env.PyDict_SetItem(m, hF, aJH, aJI)
	a = m.M
	if aJJ < 0 {
		goto al
	}
	mT = m.G1
	aJK = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[188])))
	aJL = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[37])))
	aJM = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[1])))
	aJN = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[189])))
	gU = Fn11348(m, mT+934112, aJK, aJL, aJM, aJN)
	a = m.M
	if gU == 0 {
		goto al
	}
	aJO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gU)
	a = m.M
	aJP = m.Env.PyList_Append(m, fW, gU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gU)+76)) = hF
	mU = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < mU {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(hF))) = mU + 1
	if mU == 1073741823 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(hF))) = mU
	if mU != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
az:
	aJQ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aJR = m.G16
	aJS = m.G1
	P8 = *(*int32)(unsafe.Add(a, uint32(aJS)+uint32(_consts[47])))
	if aJQ != aJR {
		goto u5
	}
	aJT = m.Env.PyDict_SetItem(m, S, P8, gU)
	a = m.M
	P9 = aJT
u6:
	Qa = 0
	if Qa <= P9 {
		goto u7
	}
	j = S
	k = ar
	i = gU
	l = 371
	n = Qa
	o = fW
	p = cY
	goto b
u5:
	aJU = m.Env.PyObject_SetItem(m, S, P8, gU)
	a = m.M
	P9 = aJU
	goto u6
u7:
	Qb = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < Qb {
		goto hm
	}
	Qc = Qb + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = Qc
	if Qc != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
hm:
	aJV = m.G1
	aJW = *(*int32)(unsafe.Add(a, uint32(aJV)+uint32(_consts[185])))
	io = Fn11350(m, cY, aJW, ar, S)
	a = m.M
	if io == 0 {
		c = S
		d = ar
		e = mS
		f = 0
		g = fW
		h = cY
		goto a
	}
	aJX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, io)
	a = m.M
	Fn11353(m, fW, io)
	a = m.M
	Qd = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < Qd {
		goto hn
	}
	Qe = Qd + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = Qe
	if Qe != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
hn:
	Qf = 0
	Qg = m.G1
	aJY = *(*int32)(unsafe.Add(a, uint32(Qg)+uint32(_consts[1])))
	aJZ = *(*int32)(unsafe.Add(a, uint32(Qg)+uint32(_consts[185])))
	aJ0 = m.Env.PyDict_SetItem(m, aJY, aJZ, io)
	a = m.M
	if !(Qf <= aJ0) {
		j = S
		k = ar
		i = io
		l = 367
		n = 0
		o = Qf
		p = cY
		goto b
	}
	Qh = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < Qh {
		goto ho
	}
	Qi = Qh + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = Qi
	if Qi != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
ho:
	Qj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < Qj {
		goto hp
	}
	Qk = Qj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = Qk
	if Qk != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
hp:
	Ql = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < Ql {
		goto hq
	}
	Qm = Ql + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = Qm
	if Qm != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
hq:
	Qn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < Qn {
		goto hr
	}
	Qo = Qn + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = Qo
	if Qo != 0 {
		goto hr
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
hr:
	aJ1 = m.G1
	aJ2 = *(*int32)(unsafe.Add(a, uint32(aJ1)+uint32(_consts[56])))
	k2 = Fn11347(m, aJ2)
	a = m.M
	if k2 == 0 {
		r = 1
		q = b
		s = 375
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k2
	ql = 0
	aZ = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aZ == 0 {
		qm = 0
		c = qm
		d = k2
		e = 375
		f = ql
		g = qm
		h = qm
		goto a
	}
	Qp = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < Qp {
		goto hs
	}
	Qq = Qp + -1
	*(*int32)(unsafe.Add(a, uint32(k2))) = Qq
	if Qq != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, k2)
	a = m.M
hs:
	Qr = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Qr {
		goto u8
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Qr + 1
u8:
	a0 = Fn11351(m, aZ)
	a = m.M
	if a0 == 0 {
		Qs = 0
		c = Qs
		d = aZ
		e = 375
		f = ql
		g = Qs
		h = aZ
		goto a
	}
	Qt = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Qt {
		goto ht
	}
	Qu = Qt + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Qu
	if Qu != 0 {
		goto ht
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ht:
	dE = Fn11352(m, a0)
	a = m.M
	if dE == 0 {
		E = a0
		F = b
		G = 375
		H = aZ
		goto f
	}
	Qv = m.G1
	Qw = *(*int32)(unsafe.Add(a, uint32(Qv)+uint32(_consts[190])))
	aJ3 = *(*int32)(unsafe.Add(a, uint32(Qv)+uint32(_consts[37])))
	U = Fn11349(m, dE, a0, Qw, Qw, aJ3)
	a = m.M
	if U == 0 {
		c = a0
		d = dE
		e = 375
		f = ql
		g = 0
		h = aZ
		goto a
	}
	if a0 == aZ {
		goto u9
	}
	Qx = 0
	aJ4 = m.G1
	aJ5 = m.Env.PyDict_SetItemString(m, U, aJ4+96495, aZ)
	a = m.M
	if !(Qx <= aJ5) {
		j = a0
		k = dE
		i = U
		l = 375
		n = 0
		o = Qx
		p = aZ
		goto b
	}
u9:
	Qy = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Qy {
		goto hu
	}
	Qz = Qy + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Qz
	if Qz != 0 {
		goto hu
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
hu:
	qn = 375
	QA = 0
	gV = m.Env.PyList_New(m, QA)
	a = m.M
	if gV == QA {
		ap6 = a0
		ap7 = dE
		ap8 = U
		ap9 = qn
		goto b2
	}
	aJ6 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aJ7 = m.G16
	QB = m.G1
	QC = *(*int32)(unsafe.Add(a, uint32(QB)+uint32(_consts[191])))
	QD = *(*int32)(unsafe.Add(a, uint32(QB)+uint32(_consts[40])))
	if aJ6 != aJ7 {
		goto va
	}
	aJ8 = m.Env.PyDict_SetItem(m, U, QD, QC)
	a = m.M
	QE = aJ8
vb:
	QF = 0
	if QF <= QE {
		goto vc
	}
	r8 = 376
	r9 = QF
	goto am
va:
	aJ9 = m.Env.PyObject_SetItem(m, U, QD, QC)
	a = m.M
	QE = aJ9
	goto vb
vc:
	aKa = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aKb = m.G16
	QG = m.G1
	QH = *(*int32)(unsafe.Add(a, uint32(QG)+uint32(_consts[192])))
	QI = *(*int32)(unsafe.Add(a, uint32(QG)+uint32(_consts[42])))
	if aKa != aKb {
		goto vd
	}
	aKc = m.Env.PyDict_SetItem(m, U, QI, QH)
	a = m.M
	QJ = aKc
ve:
	qo = 0
	if qo <= QJ {
		goto vf
	}
	r8 = 377
	r9 = qo
	goto am
vd:
	aKd = m.Env.PyObject_SetItem(m, U, QI, QH)
	a = m.M
	QJ = aKd
	goto ve
vf:
	hG = m.Env.PyDict_New(m)
	a = m.M
	if hG == 0 {
		j = a0
		k = dE
		i = U
		l = 379
		n = 0
		o = qo
		p = gV
		goto b
	}
	QK = m.G1
	aKe = *(*int32)(unsafe.Add(a, uint32(QK)+uint32(_consts[159])))
	aKf = *(*int32)(unsafe.Add(a, uint32(QK)+uint32(_consts[152])))
	aKg = m.Env.PyDict_SetItem(m, hG, aKe, aKf)
	a = m.M
	if aKg < 0 {
		goto an
	}
	QL = m.G1
	aKh = *(*int32)(unsafe.Add(a, uint32(QL)+uint32(_consts[34])))
	aKi = *(*int32)(unsafe.Add(a, uint32(QL)+uint32(_consts[44])))
	aKj = m.Env.PyDict_SetItem(m, hG, aKh, aKi)
	a = m.M
	if aKj < 0 {
		goto an
	}
	mV = m.G1
	aKk = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[193])))
	aKl = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[37])))
	aKm = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[1])))
	aKn = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[194])))
	gW = Fn11348(m, mV+934128, aKk, aKl, aKm, aKn)
	a = m.M
	if gW == 0 {
		goto an
	}
	aKo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gW)
	a = m.M
	aKp = m.Env.PyList_Append(m, gV, gW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gW)+76)) = hG
	mW = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < mW {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(hG))) = mW + 1
	if mW == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(hG))) = mW
	if mW != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
aA:
	aKq = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aKr = m.G16
	aKs = m.G1
	QM = *(*int32)(unsafe.Add(a, uint32(aKs)+uint32(_consts[47])))
	if aKq != aKr {
		goto vg
	}
	aKt = m.Env.PyDict_SetItem(m, U, QM, gW)
	a = m.M
	QN = aKt
vh:
	if 0 <= QN {
		goto vi
	}
	j = a0
	k = dE
	i = U
	l = 379
	n = gW
	o = 0
	p = gV
	goto b
vg:
	aKu = m.Env.PyObject_SetItem(m, U, QM, gW)
	a = m.M
	QN = aKu
	goto vh
vi:
	QO = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < QO {
		goto hv
	}
	QP = QO + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = QP
	if QP != 0 {
		goto hv
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
hv:
	aKv = m.G1
	aKw = *(*int32)(unsafe.Add(a, uint32(aKv)+uint32(_consts[190])))
	ip = Fn11350(m, dE, aKw, a0, U)
	a = m.M
	if ip == 0 {
		r8 = qn
		r9 = 0
		goto am
	}
	aKx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ip)
	a = m.M
	Fn11353(m, gV, ip)
	a = m.M
	QQ = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < QQ {
		goto hw
	}
	QR = QQ + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = QR
	if QR != 0 {
		goto hw
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
hw:
	QS = m.G1
	aKy = *(*int32)(unsafe.Add(a, uint32(QS)+uint32(_consts[1])))
	aKz = *(*int32)(unsafe.Add(a, uint32(QS)+uint32(_consts[190])))
	aKA = m.Env.PyDict_SetItem(m, aKy, aKz, ip)
	a = m.M
	if !(0 <= aKA) {
		QT = 0
		j = a0
		k = dE
		i = U
		l = qn
		n = ip
		o = QT
		p = QT
		goto b
	}
	QU = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < QU {
		goto hx
	}
	QV = QU + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = QV
	if QV != 0 {
		goto hx
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
hx:
	QW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < QW {
		goto hy
	}
	QX = QW + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = QX
	if QX != 0 {
		goto hy
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
hy:
	QY = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < QY {
		goto hz
	}
	QZ = QY + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = QZ
	if QZ != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
hz:
	Q0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Q0 {
		goto hA
	}
	Q1 = Q0 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = Q1
	if Q1 != 0 {
		goto hA
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
hA:
	aKB = m.G1
	aKC = *(*int32)(unsafe.Add(a, uint32(aKB)+uint32(_consts[55])))
	k3 = Fn11347(m, aKC)
	a = m.M
	if k3 == 0 {
		r = 1
		q = b
		s = 383
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k3
	b1 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if b1 == 0 {
		E = k3
		F = b
		G = 383
		H = 0
		goto f
	}
	Q2 = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < Q2 {
		goto hB
	}
	Q3 = Q2 + -1
	*(*int32)(unsafe.Add(a, uint32(k3))) = Q3
	if Q3 != 0 {
		goto hB
	}
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
hB:
	Q4 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < Q4 {
		goto vj
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = Q4 + 1
vj:
	dF = Fn11351(m, b1)
	a = m.M
	if dF == 0 {
		sk = b1
		aqb = 383
		goto b1
	}
	Q5 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < Q5 {
		goto hC
	}
	Q6 = Q5 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = Q6
	if Q6 != 0 {
		goto hC
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
hC:
	fX = Fn11352(m, dF)
	a = m.M
	if fX == 0 {
		j2 = b1
		j3 = dF
		j4 = 383
		goto w
	}
	Q7 = m.G1
	Q8 = *(*int32)(unsafe.Add(a, uint32(Q7)+uint32(_consts[195])))
	aKD = *(*int32)(unsafe.Add(a, uint32(Q7)+uint32(_consts[37])))
	es = Fn11349(m, fX, dF, Q8, Q8, aKD)
	a = m.M
	if es == 0 {
		gv = fX
		gw = b1
		gx = dF
		gy = 383
		gz = 0
		goto o
	}
	if dF == b1 {
		goto vk
	}
	aKE = m.G1
	aKF = m.Env.PyDict_SetItemString(m, es, aKE+96495, b1)
	a = m.M
	if !(0 <= aKF) {
		sf = fX
		sg = b1
		sh = dF
		si = 383
		sj = es
		goto af
	}
vk:
	Q9 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < Q9 {
		goto hD
	}
	Ra = Q9 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = Ra
	if Ra != 0 {
		goto hD
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
hD:
	aKG = *(*int32)(unsafe.Add(a, uint32(es)+4))
	aKH = m.G16
	Rb = m.G1
	Rc = *(*int32)(unsafe.Add(a, uint32(Rb)+uint32(_consts[196])))
	Rd = *(*int32)(unsafe.Add(a, uint32(Rb)+uint32(_consts[42])))
	if aKG != aKH {
		goto vl
	}
	aKI = m.Env.PyDict_SetItem(m, es, Rd, Rc)
	a = m.M
	Re = aKI
vm:
	qp = 0
	if qp <= Re {
		goto vn
	}
	apN = fX
	apO = dF
	apP = 384
	apQ = es
	apR = qp
	goto b8
vl:
	aKJ = m.Env.PyObject_SetItem(m, es, Rd, Rc)
	a = m.M
	Re = aKJ
	goto vm
vn:
	aKK = m.G1
	aKL = *(*int32)(unsafe.Add(a, uint32(aKK)+uint32(_consts[195])))
	jn = Fn11350(m, fX, aKL, dF, es)
	a = m.M
	if jn == 0 {
		Rf = 0
		j = fX
		k = Rf
		i = dF
		l = 383
		n = es
		o = qp
		p = Rf
		goto b
	}
	aKM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jn)
	a = m.M
	Rg = m.G1
	aKN = *(*int32)(unsafe.Add(a, uint32(Rg)+uint32(_consts[1])))
	aKO = *(*int32)(unsafe.Add(a, uint32(Rg)+uint32(_consts[195])))
	aKP = m.Env.PyDict_SetItem(m, aKN, aKO, jn)
	a = m.M
	if !(0 <= aKP) {
		Rh = 0
		j = fX
		k = jn
		i = dF
		l = 383
		n = es
		o = Rh
		p = Rh
		goto b
	}
	Ri = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < Ri {
		goto hE
	}
	Rj = Ri + -1
	*(*int32)(unsafe.Add(a, uint32(jn))) = Rj
	if Rj != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
hE:
	Rk = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < Rk {
		goto hF
	}
	Rl = Rk + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = Rl
	if Rl != 0 {
		goto hF
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
hF:
	Rm = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < Rm {
		goto hG
	}
	Rn = Rm + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = Rn
	if Rn != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
hG:
	Ro = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < Ro {
		goto hH
	}
	Rp = Ro + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = Rp
	if Rp != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
hH:
	aKQ = m.G1
	aKR = *(*int32)(unsafe.Add(a, uint32(aKQ)+uint32(_consts[56])))
	k4 = Fn11347(m, aKR)
	a = m.M
	if k4 == 0 {
		r = 1
		q = b
		s = 387
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k4
	Rq = 0
	b2 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if b2 == 0 {
		j2 = Rq
		j3 = k4
		j4 = 387
		goto w
	}
	Rr = *(*int32)(unsafe.Add(a, uint32(k4)))
	if 1073741823 < Rr {
		goto hI
	}
	Rs = Rr + -1
	*(*int32)(unsafe.Add(a, uint32(k4))) = Rs
	if Rs != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, k4)
	a = m.M
hI:
	Rt = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < Rt {
		goto vo
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = Rt + 1
vo:
	al = Fn11351(m, b2)
	a = m.M
	if al == 0 {
		sd = b2
		ap3 = Rq
		ap4 = 387
		goto b3
	}
	Ru = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < Ru {
		goto hJ
	}
	Rv = Ru + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = Rv
	if Rv != 0 {
		goto hJ
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
hJ:
	b3 = Fn11352(m, al)
	a = m.M
	if b3 == 0 {
		Rw = 0
		t = b2
		u = 387
		v = al
		w = Rw
		x = Rw
		goto d
	}
	mX = 387
	Rx = m.G1
	Ry = *(*int32)(unsafe.Add(a, uint32(Rx)+uint32(_consts[197])))
	aKS = *(*int32)(unsafe.Add(a, uint32(Rx)+uint32(_consts[37])))
	P = Fn11349(m, b3, al, Ry, Ry, aKS)
	a = m.M
	if P == 0 {
		apN = b2
		apO = b3
		apP = mX
		apQ = al
		apR = 0
		goto b8
	}
	if al == b2 {
		goto vp
	}
	aKT = m.G1
	aKU = m.Env.PyDict_SetItemString(m, P, aKT+96495, b2)
	a = m.M
	if aKU < 0 {
		sf = b2
		sg = P
		sh = b3
		si = mX
		sj = al
		goto af
	}
vp:
	Rz = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < Rz {
		goto hK
	}
	RA = Rz + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = RA
	if RA != 0 {
		goto hK
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
hK:
	RB = 0
	ff = m.Env.PyList_New(m, RB)
	a = m.M
	if ff == RB {
		lT = P
		lU = b3
		lV = mX
		lW = al
		goto C
	}
	aKV = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aKW = m.G16
	RC = m.G1
	RD = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[198])))
	RE = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[40])))
	if aKV != aKW {
		goto vq
	}
	aKX = m.Env.PyDict_SetItem(m, P, RE, RD)
	a = m.M
	RF = aKX
vr:
	RG = 0
	if RG <= RF {
		goto vs
	}
	j = ff
	k = P
	i = b3
	l = 388
	n = al
	o = RG
	p = 0
	goto b
C:
	d0 = lT
	d1 = lU
	d2 = lV
	d3 = lW
	d4 = 0
	goto l
vq:
	aKY = m.Env.PyObject_SetItem(m, P, RE, RD)
	a = m.M
	RF = aKY
	goto vr
vs:
	aKZ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aK0 = m.G16
	RH = m.G1
	RI = *(*int32)(unsafe.Add(a, uint32(RH)+uint32(_consts[199])))
	RJ = *(*int32)(unsafe.Add(a, uint32(RH)+uint32(_consts[42])))
	if aKZ != aK0 {
		goto vt
	}
	aK1 = m.Env.PyDict_SetItem(m, P, RJ, RI)
	a = m.M
	RK = aK1
vu:
	qq = 0
	if qq <= RK {
		goto vv
	}
	j = ff
	k = P
	i = b3
	l = 389
	n = al
	o = qq
	p = 0
	goto b
vt:
	aK2 = m.Env.PyObject_SetItem(m, P, RJ, RI)
	a = m.M
	RK = aK2
	goto vu
vv:
	hH = m.Env.PyDict_New(m)
	a = m.M
	if hH == 0 {
		j = ff
		k = P
		i = b3
		l = 391
		n = al
		o = qq
		p = 0
		goto b
	}
	RL = m.G1
	aK3 = *(*int32)(unsafe.Add(a, uint32(RL)+uint32(_consts[200])))
	aK4 = *(*int32)(unsafe.Add(a, uint32(RL)+uint32(_consts[41])))
	aK5 = m.Env.PyDict_SetItem(m, hH, aK3, aK4)
	a = m.M
	if aK5 < 0 {
		goto aB
	}
	RM = m.G1
	aK6 = *(*int32)(unsafe.Add(a, uint32(RM)+uint32(_consts[34])))
	aK7 = *(*int32)(unsafe.Add(a, uint32(RM)+uint32(_consts[44])))
	aK8 = m.Env.PyDict_SetItem(m, hH, aK6, aK7)
	a = m.M
	if aK8 < 0 {
		goto aB
	}
	mY = m.G1
	aK9 = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[201])))
	aLa = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[37])))
	aLb = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[1])))
	aLc = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[202])))
	gX = Fn11348(m, mY+934144, aK9, aLa, aLb, aLc)
	a = m.M
	if gX == 0 {
		goto aB
	}
	aLd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gX)
	a = m.M
	aLe = m.Env.PyList_Append(m, ff, gX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gX)+76)) = hH
	mZ = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < mZ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(hH))) = mZ + 1
	if mZ == 1073741823 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(hH))) = mZ
	if mZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
aC:
	aLf = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aLg = m.G16
	aLh = m.G1
	RN = *(*int32)(unsafe.Add(a, uint32(aLh)+uint32(_consts[47])))
	if aLf != aLg {
		goto vw
	}
	aLi = m.Env.PyDict_SetItem(m, P, RN, gX)
	a = m.M
	RO = aLi
vx:
	if 0 <= RO {
		goto vy
	}
	j = ff
	k = P
	i = b3
	l = 391
	n = al
	o = gX
	p = 0
	goto b
aB:
	j = ff
	k = P
	i = b3
	l = 391
	n = al
	o = 0
	p = hH
	goto b
vw:
	aLj = m.Env.PyObject_SetItem(m, P, RN, gX)
	a = m.M
	RO = aLj
	goto vx
vy:
	RP = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < RP {
		goto hL
	}
	RQ = RP + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = RQ
	if RQ != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
hL:
	aLk = m.G1
	aLl = *(*int32)(unsafe.Add(a, uint32(aLk)+uint32(_consts[197])))
	iq = Fn11350(m, b3, aLl, al, P)
	a = m.M
	if iq == 0 {
		RR = 0
		j = ff
		k = P
		i = b3
		l = mX
		n = al
		o = RR
		p = RR
		goto b
	}
	aLm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iq)
	a = m.M
	Fn11353(m, ff, iq)
	a = m.M
	RS = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < RS {
		goto hM
	}
	RT = RS + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = RT
	if RT != 0 {
		goto hM
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
hM:
	RU = m.G1
	aLn = *(*int32)(unsafe.Add(a, uint32(RU)+uint32(_consts[1])))
	aLo = *(*int32)(unsafe.Add(a, uint32(RU)+uint32(_consts[197])))
	aLp = m.Env.PyDict_SetItem(m, aLn, aLo, iq)
	a = m.M
	if !(0 <= aLp) {
		RV = 0
		j = RV
		k = P
		i = b3
		l = mX
		n = al
		o = iq
		p = RV
		goto b
	}
	RW = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < RW {
		goto hN
	}
	RX = RW + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = RX
	if RX != 0 {
		goto hN
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
hN:
	RY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < RY {
		goto hO
	}
	RZ = RY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = RZ
	if RZ != 0 {
		goto hO
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
hO:
	R0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < R0 {
		goto hP
	}
	R1 = R0 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = R1
	if R1 != 0 {
		goto hP
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
hP:
	R2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < R2 {
		goto hQ
	}
	R3 = R2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = R3
	if R3 != 0 {
		goto hQ
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
hQ:
	aLq = m.G1
	aLr = *(*int32)(unsafe.Add(a, uint32(aLq)+uint32(_consts[56])))
	k5 = Fn11347(m, aLr)
	a = m.M
	if k5 == 0 {
		r = 1
		q = b
		s = 395
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k5
	b4 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if b4 == 0 {
		apY = 0
		apZ = 395
		ap0 = k5
		goto b4
	}
	R4 = *(*int32)(unsafe.Add(a, uint32(k5)))
	if 1073741823 < R4 {
		goto hR
	}
	R5 = R4 + -1
	*(*int32)(unsafe.Add(a, uint32(k5))) = R5
	if R5 != 0 {
		goto hR
	}
	m.Env.X_Py_Dealloc(m, k5)
	a = m.M
hR:
	R6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < R6 {
		goto vz
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = R6 + 1
vz:
	ol = 395
	a1 = Fn11351(m, b4)
	a = m.M
	if a1 == 0 {
		apV = b4
		apW = ol
		goto b5
	}
	R7 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < R7 {
		goto hS
	}
	R8 = R7 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = R8
	if R8 != 0 {
		goto hS
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
hS:
	dG = Fn11352(m, a1)
	a = m.M
	if dG == 0 {
		j2 = a1
		j3 = b4
		j4 = ol
		goto w
	}
	R9 = m.G1
	Sa = *(*int32)(unsafe.Add(a, uint32(R9)+uint32(_consts[203])))
	aLs = *(*int32)(unsafe.Add(a, uint32(R9)+uint32(_consts[37])))
	b5 = Fn11349(m, dG, a1, Sa, Sa, aLs)
	a = m.M
	if b5 == 0 {
		lT = a1
		lU = b4
		lV = ol
		lW = dG
		goto C
	}
	if a1 == b4 {
		goto vA
	}
	aLt = m.G1
	aLu = m.Env.PyDict_SetItemString(m, b5, aLt+96495, b4)
	a = m.M
	if aLu < 0 {
		l3 = a1
		l4 = b4
		l5 = ol
		l6 = dG
		l7 = b5
		goto A
	}
vA:
	Sb = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < Sb {
		goto hT
	}
	Sc = Sb + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = Sc
	if Sc != 0 {
		goto hT
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
hT:
	Sd = 0
	gY = m.Env.PyList_New(m, Sd)
	a = m.M
	if gY == 0 {
		c = Sd
		d = a1
		e = 395
		f = dG
		g = b5
		h = 0
		goto a
	}
	qr = 396
	hI = m.Env.PyDict_New(m)
	a = m.M
	if hI == 0 {
		Se = 0
		j = Se
		k = a1
		i = gY
		l = qr
		n = dG
		o = b5
		p = Se
		goto b
	}
	Sf = m.G1
	aLv = *(*int32)(unsafe.Add(a, uint32(Sf)+uint32(_consts[159])))
	aLw = *(*int32)(unsafe.Add(a, uint32(Sf)+uint32(_consts[204])))
	aLx = m.Env.PyDict_SetItem(m, hI, aLv, aLw)
	a = m.M
	if aLx < 0 {
		goto aD
	}
	Sg = m.G1
	aLy = *(*int32)(unsafe.Add(a, uint32(Sg)+uint32(_consts[34])))
	aLz = *(*int32)(unsafe.Add(a, uint32(Sg)+uint32(_consts[44])))
	aLA = m.Env.PyDict_SetItem(m, hI, aLy, aLz)
	a = m.M
	if aLA < 0 {
		goto aD
	}
	m0 = m.G1
	aLB = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[205])))
	aLC = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[37])))
	aLD = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[1])))
	aLE = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[206])))
	gZ = Fn11348(m, m0+934160, aLB, aLC, aLD, aLE)
	a = m.M
	if gZ == 0 {
		goto aD
	}
	aLF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gZ)
	a = m.M
	aLG = m.Env.PyList_Append(m, gY, gZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gZ)+76)) = hI
	m1 = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < m1 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(hI))) = m1 + 1
	if m1 == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(hI))) = m1
	if m1 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
aE:
	aLH = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	aLI = m.G16
	aLJ = m.G1
	Sh = *(*int32)(unsafe.Add(a, uint32(aLJ)+uint32(_consts[47])))
	if aLH != aLI {
		goto vB
	}
	aLK = m.Env.PyDict_SetItem(m, b5, Sh, gZ)
	a = m.M
	Si = aLK
vC:
	if 0 <= Si {
		goto vD
	}
	j = 0
	k = a1
	i = gY
	l = qr
	n = dG
	o = b5
	p = gZ
	goto b
aD:
	j = hI
	k = a1
	i = gY
	l = qr
	n = dG
	o = b5
	p = 0
	goto b
vB:
	aLL = m.Env.PyObject_SetItem(m, b5, Sh, gZ)
	a = m.M
	Si = aLL
	goto vC
vD:
	Sj = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < Sj {
		goto hU
	}
	Sk = Sj + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = Sk
	if Sk != 0 {
		goto hU
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
hU:
	aLM = m.G1
	aLN = *(*int32)(unsafe.Add(a, uint32(aLM)+uint32(_consts[203])))
	ir = Fn11350(m, dG, aLN, a1, b5)
	a = m.M
	if ir == 0 {
		Sl = 0
		j = Sl
		k = a1
		i = gY
		l = 395
		n = dG
		o = b5
		p = Sl
		goto b
	}
	aLO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ir)
	a = m.M
	Fn11353(m, gY, ir)
	a = m.M
	Sm = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < Sm {
		goto hV
	}
	Sn = Sm + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = Sn
	if Sn != 0 {
		goto hV
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
hV:
	So = 0
	Sp = m.G1
	aLP = *(*int32)(unsafe.Add(a, uint32(Sp)+uint32(_consts[1])))
	aLQ = *(*int32)(unsafe.Add(a, uint32(Sp)+uint32(_consts[203])))
	aLR = m.Env.PyDict_SetItem(m, aLP, aLQ, ir)
	a = m.M
	if !(So <= aLR) {
		c = So
		d = a1
		e = 395
		f = dG
		g = b5
		h = ir
		goto a
	}
	Sq = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < Sq {
		goto hW
	}
	Sr = Sq + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = Sr
	if Sr != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
hW:
	Ss = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < Ss {
		goto hX
	}
	St = Ss + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = St
	if St != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
hX:
	Su = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < Su {
		goto hY
	}
	Sv = Su + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = Sv
	if Sv != 0 {
		goto hY
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
hY:
	Sw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < Sw {
		goto hZ
	}
	Sx = Sw + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = Sx
	if Sx != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
hZ:
	aLS = m.G1
	aLT = *(*int32)(unsafe.Add(a, uint32(aLS)+uint32(_consts[203])))
	k6 = Fn11347(m, aLT)
	a = m.M
	if k6 == 0 {
		r = 1
		q = b
		s = 400
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k6
	a2 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a2 != 0 {
		goto vE
	}
	SB = k6
	SC = 0
vF:
	qs = 0
	c = qs
	d = SB
	e = 400
	f = SC
	g = qs
	h = qs
	goto a
vG:
	SD = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < SD {
		goto h0
	}
	SE = SD + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = SE
	if SE != 0 {
		goto h0
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
h0:
	hJ = Fn11352(m, fg)
	a = m.M
	if hJ != 0 {
		goto vH
	}
	SF = 0
	t = SF
	u = 400
	v = a2
	w = fg
	x = SF
	goto d
vE:
	Sy = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < Sy {
		goto h1
	}
	Sz = Sy + -1
	*(*int32)(unsafe.Add(a, uint32(k6))) = Sz
	if Sz != 0 {
		goto h1
	}
	m.Env.X_Py_Dealloc(m, k6)
	a = m.M
h1:
	SA = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < SA {
		goto vI
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = SA + 1
vI:
	fg = Fn11351(m, a2)
	a = m.M
	if fg != 0 {
		goto vG
	}
	SB = a2
	SC = a2
	goto vF
vH:
	SG = 400
	SH = m.G1
	SI = *(*int32)(unsafe.Add(a, uint32(SH)+uint32(_consts[207])))
	aLU = *(*int32)(unsafe.Add(a, uint32(SH)+uint32(_consts[37])))
	dH = Fn11349(m, hJ, fg, SI, SI, aLU)
	a = m.M
	if dH == 0 {
		da = hJ
		db = SG
		dc = a2
		dd = fg
		goto k
	}
	if fg == a2 {
		goto vJ
	}
	aLV = m.G1
	aLW = m.Env.PyDict_SetItemString(m, dH, aLV+96495, a2)
	a = m.M
	if aLW < 0 {
		r7 = a2
		goto aF
	}
vJ:
	SJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < SJ {
		goto h2
	}
	SK = SJ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = SK
	if SK != 0 {
		goto h2
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
h2:
	aLX = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	aLY = m.G16
	SL = m.G1
	SM = *(*int32)(unsafe.Add(a, uint32(SL)+uint32(_consts[208])))
	SN = *(*int32)(unsafe.Add(a, uint32(SL)+uint32(_consts[40])))
	if aLX != aLY {
		goto vK
	}
	aLZ = m.Env.PyDict_SetItem(m, dH, SN, SM)
	a = m.M
	SO = aLZ
vL:
	SP = 0
	if SP <= SO {
		goto vM
	}
	apK = 401
	apL = SP
vN:
	c = 0
	d = hJ
	e = apK
	f = apL
	g = fg
	h = dH
	goto a
aF:
	c = 0
	d = hJ
	e = SG
	f = r7
	g = fg
	h = dH
	goto a
vK:
	aL0 = m.Env.PyObject_SetItem(m, dH, SN, SM)
	a = m.M
	SO = aL0
	goto vL
vM:
	aL1 = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	aL2 = m.G16
	SQ = m.G1
	SR = *(*int32)(unsafe.Add(a, uint32(SQ)+uint32(_consts[209])))
	SS = *(*int32)(unsafe.Add(a, uint32(SQ)+uint32(_consts[42])))
	if aL1 != aL2 {
		goto vO
	}
	aL3 = m.Env.PyDict_SetItem(m, dH, SS, SR)
	a = m.M
	ST = aL3
vP:
	qt = 0
	if qt <= ST {
		goto vQ
	}
	apK = 402
	apL = qt
	goto vN
vO:
	aL4 = m.Env.PyObject_SetItem(m, dH, SS, SR)
	a = m.M
	ST = aL4
	goto vP
vQ:
	aL5 = m.G1
	aL6 = *(*int32)(unsafe.Add(a, uint32(aL5)+uint32(_consts[207])))
	jo = Fn11350(m, hJ, aL6, fg, dH)
	a = m.M
	if jo == 0 {
		r7 = qt
		goto aF
	}
	aL7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jo)
	a = m.M
	SU = m.G1
	aL8 = *(*int32)(unsafe.Add(a, uint32(SU)+uint32(_consts[1])))
	aL9 = *(*int32)(unsafe.Add(a, uint32(SU)+uint32(_consts[207])))
	aMa = m.Env.PyDict_SetItem(m, aL8, aL9, jo)
	a = m.M
	if !(0 <= aMa) {
		r7 = jo
		goto aF
	}
	SV = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < SV {
		goto h3
	}
	SW = SV + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = SW
	if SW != 0 {
		goto h3
	}
	m.Env.X_Py_Dealloc(m, jo)
	a = m.M
h3:
	SX = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < SX {
		goto h4
	}
	SY = SX + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = SY
	if SY != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
h4:
	SZ = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < SZ {
		goto h5
	}
	S0 = SZ + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = S0
	if S0 != 0 {
		goto h5
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
h5:
	S1 = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < S1 {
		goto h6
	}
	S2 = S1 + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = S2
	if S2 != 0 {
		goto h6
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
h6:
	aMb = m.G1
	aMc = *(*int32)(unsafe.Add(a, uint32(aMb)+uint32(_consts[203])))
	k7 = Fn11347(m, aMc)
	a = m.M
	if k7 == 0 {
		r = 1
		q = b
		s = 405
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k7
	dI = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if dI == 0 {
		gt = 405
		gu = k7
		goto p
	}
	S3 = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < S3 {
		goto h7
	}
	S4 = S3 + -1
	*(*int32)(unsafe.Add(a, uint32(k7))) = S4
	if S4 != 0 {
		goto h7
	}
	m.Env.X_Py_Dealloc(m, k7)
	a = m.M
h7:
	S5 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < S5 {
		goto vR
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = S5 + 1
vR:
	S6 = 405
	et = Fn11351(m, dI)
	a = m.M
	if et == 0 {
		iG = dI
		j5 = S6
		goto v
	}
	S7 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < S7 {
		goto h8
	}
	S8 = S7 + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = S8
	if S8 != 0 {
		goto h8
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
h8:
	fh = Fn11352(m, et)
	a = m.M
	if fh != 0 {
		goto vS
	}
	S9 = 0
	qu = S9
	qv = S9
h9:
	c = 0
	d = dI
	e = S6
	f = qu
	g = qv
	h = et
	goto a
ia:
	Tc = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < Tc {
		goto ib
	}
	Td = Tc + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = Td
	if Td != 0 {
		goto ib
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
ib:
	aMg = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	aMh = m.G16
	Te = m.G1
	Tf = *(*int32)(unsafe.Add(a, uint32(Te)+uint32(_consts[210])))
	Tg = *(*int32)(unsafe.Add(a, uint32(Te)+uint32(_consts[40])))
	if aMg != aMh {
		goto vT
	}
	aMi = m.Env.PyDict_SetItem(m, a3, Tg, Tf)
	a = m.M
	Th = aMi
vU:
	Ti = 0
	if Ti <= Th {
		goto vV
	}
	t = Ti
	u = 406
	v = a3
	w = fh
	x = et
	goto d
vS:
	Ta = m.G1
	Tb = *(*int32)(unsafe.Add(a, uint32(Ta)+uint32(_consts[211])))
	aMd = *(*int32)(unsafe.Add(a, uint32(Ta)+uint32(_consts[37])))
	a3 = Fn11349(m, fh, et, Tb, Tb, aMd)
	a = m.M
	if a3 == 0 {
		qu = 0
		qv = fh
		goto h9
	}
	if et == dI {
		goto ia
	}
	aMe = m.G1
	aMf = m.Env.PyDict_SetItemString(m, a3, aMe+96495, dI)
	a = m.M
	if 0 <= aMf {
		goto ia
	}
	qu = a3
	qv = fh
	goto h9
vT:
	aMj = m.Env.PyObject_SetItem(m, a3, Tg, Tf)
	a = m.M
	Th = aMj
	goto vU
vV:
	aMk = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	aMl = m.G16
	Tj = m.G1
	Tk = *(*int32)(unsafe.Add(a, uint32(Tj)+uint32(_consts[212])))
	Tl = *(*int32)(unsafe.Add(a, uint32(Tj)+uint32(_consts[42])))
	if aMk != aMl {
		goto vW
	}
	aMm = m.Env.PyDict_SetItem(m, a3, Tl, Tk)
	a = m.M
	Tm = aMm
vX:
	qw = 0
	if qw <= Tm {
		goto vY
	}
	t = qw
	u = 407
	v = a3
	w = fh
	x = et
	goto d
vW:
	aMn = m.Env.PyObject_SetItem(m, a3, Tl, Tk)
	a = m.M
	Tm = aMn
	goto vX
vY:
	aMo = m.G1
	aMp = *(*int32)(unsafe.Add(a, uint32(aMo)+uint32(_consts[211])))
	jp = Fn11350(m, fh, aMp, et, a3)
	a = m.M
	if jp == 0 {
		t = qw
		u = 405
		v = a3
		w = fh
		x = et
		goto d
	}
	aMq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jp)
	a = m.M
	Tn = 0
	To = m.G1
	aMr = *(*int32)(unsafe.Add(a, uint32(To)+uint32(_consts[1])))
	aMs = *(*int32)(unsafe.Add(a, uint32(To)+uint32(_consts[211])))
	aMt = m.Env.PyDict_SetItem(m, aMr, aMs, jp)
	a = m.M
	if !(Tn <= aMt) {
		c = Tn
		d = jp
		e = 405
		f = a3
		g = fh
		h = et
		goto a
	}
	Tp = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < Tp {
		goto ic
	}
	Tq = Tp + -1
	*(*int32)(unsafe.Add(a, uint32(jp))) = Tq
	if Tq != 0 {
		goto ic
	}
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
ic:
	Tr = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < Tr {
		goto id
	}
	Ts = Tr + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = Ts
	if Ts != 0 {
		goto id
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
id:
	Tt = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < Tt {
		goto ie
	}
	Tu = Tt + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = Tu
	if Tu != 0 {
		goto ie
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
ie:
	Tv = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < Tv {
		goto ig
	}
	Tw = Tv + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = Tw
	if Tw != 0 {
		goto ig
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
ig:
	aMu = m.G1
	aMv = *(*int32)(unsafe.Add(a, uint32(aMu)+uint32(_consts[203])))
	k8 = Fn11347(m, aMv)
	a = m.M
	if k8 == 0 {
		r = 1
		q = b
		s = 410
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k8
	b6 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if b6 == 0 {
		ab = b
		ac = 410
		ad = k8
		goto g
	}
	Tx = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < Tx {
		goto ih
	}
	Ty = Tx + -1
	*(*int32)(unsafe.Add(a, uint32(k8))) = Ty
	if Ty != 0 {
		goto ih
	}
	m.Env.X_Py_Dealloc(m, k8)
	a = m.M
ih:
	Tz = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Tz {
		goto vZ
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = Tz + 1
vZ:
	eu = Fn11351(m, b6)
	a = m.M
	if eu == 0 {
		iF = 410
		h2 = b6
		goto s
	}
	TA = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < TA {
		goto ii
	}
	TB = TA + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = TB
	if TB != 0 {
		goto ii
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ii:
	g0 = Fn11352(m, eu)
	a = m.M
	if g0 == 0 {
		cC = 410
		cD = eu
		cE = b6
		goto i
	}
	TC = m.G1
	TD = *(*int32)(unsafe.Add(a, uint32(TC)+uint32(_consts[213])))
	aMw = *(*int32)(unsafe.Add(a, uint32(TC)+uint32(_consts[37])))
	cZ = Fn11349(m, g0, eu, TD, TD, aMw)
	a = m.M
	if cZ == 0 {
		t = 0
		u = 410
		v = eu
		w = b6
		x = g0
		goto d
	}
	if eu == b6 {
		goto v0
	}
	TE = 0
	aMx = m.G1
	aMy = m.Env.PyDict_SetItemString(m, cZ, aMx+96495, b6)
	a = m.M
	if !(TE <= aMy) {
		c = TE
		d = cZ
		e = 410
		f = eu
		g = b6
		h = g0
		goto a
	}
v0:
	TF = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < TF {
		goto ij
	}
	TG = TF + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = TG
	if TG != 0 {
		goto ij
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ij:
	aMz = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	aMA = m.G16
	TH = m.G1
	TI = *(*int32)(unsafe.Add(a, uint32(TH)+uint32(_consts[214])))
	TJ = *(*int32)(unsafe.Add(a, uint32(TH)+uint32(_consts[40])))
	if aMz != aMA {
		goto v1
	}
	aMB = m.Env.PyDict_SetItem(m, cZ, TJ, TI)
	a = m.M
	TK = aMB
v2:
	TL = 0
	if TL <= TK {
		goto v3
	}
	apI = 411
	apJ = TL
v4:
	c = 0
	d = cZ
	e = apI
	f = eu
	g = apJ
	h = g0
	goto a
v1:
	aMC = m.Env.PyObject_SetItem(m, cZ, TJ, TI)
	a = m.M
	TK = aMC
	goto v2
v3:
	aMD = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	aME = m.G16
	TM = m.G1
	TN = *(*int32)(unsafe.Add(a, uint32(TM)+uint32(_consts[215])))
	TO = *(*int32)(unsafe.Add(a, uint32(TM)+uint32(_consts[42])))
	if aMD != aME {
		goto v5
	}
	aMF = m.Env.PyDict_SetItem(m, cZ, TO, TN)
	a = m.M
	TP = aMF
v6:
	qx = 0
	if qx <= TP {
		goto v7
	}
	apI = 412
	apJ = qx
	goto v4
v5:
	aMG = m.Env.PyObject_SetItem(m, cZ, TO, TN)
	a = m.M
	TP = aMG
	goto v6
v7:
	aMH = m.G1
	aMI = *(*int32)(unsafe.Add(a, uint32(aMH)+uint32(_consts[213])))
	jq = Fn11350(m, g0, aMI, eu, cZ)
	a = m.M
	if jq == 0 {
		apH = qx
		goto v8
	}
	aMJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jq)
	a = m.M
	TQ = m.G1
	aMK = *(*int32)(unsafe.Add(a, uint32(TQ)+uint32(_consts[1])))
	aML = *(*int32)(unsafe.Add(a, uint32(TQ)+uint32(_consts[213])))
	aMM = m.Env.PyDict_SetItem(m, aMK, aML, jq)
	a = m.M
	if 0 <= aMM {
		goto v9
	}
	apH = jq
v8:
	c = 0
	d = cZ
	e = 410
	f = eu
	g = apH
	h = g0
	goto a
v9:
	TR = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < TR {
		goto ik
	}
	TS = TR + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = TS
	if TS != 0 {
		goto ik
	}
	m.Env.X_Py_Dealloc(m, jq)
	a = m.M
ik:
	TT = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < TT {
		goto il
	}
	TU = TT + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = TU
	if TU != 0 {
		goto il
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
il:
	TV = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < TV {
		goto im
	}
	TW = TV + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = TW
	if TW != 0 {
		goto im
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
im:
	TX = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < TX {
		goto in
	}
	TY = TX + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = TY
	if TY != 0 {
		goto in
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
in:
	aMN = m.G1
	aMO = *(*int32)(unsafe.Add(a, uint32(aMN)+uint32(_consts[203])))
	k9 = Fn11347(m, aMO)
	a = m.M
	if k9 == 0 {
		r = 1
		q = b
		s = 415
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k9
	c0 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if c0 == 0 {
		qy = 0
		t = qy
		u = 415
		v = k9
		w = qy
		x = qy
		goto d
	}
	TZ = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < TZ {
		goto io
	}
	T0 = TZ + -1
	*(*int32)(unsafe.Add(a, uint32(k9))) = T0
	if T0 != 0 {
		goto io
	}
	m.Env.X_Py_Dealloc(m, k9)
	a = m.M
io:
	T1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < T1 {
		goto wa
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = T1 + 1
wa:
	ev = Fn11351(m, c0)
	a = m.M
	if ev == 0 {
		T2 = 0
		t = T2
		u = 415
		v = c0
		w = T2
		x = c0
		goto d
	}
	T3 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < T3 {
		goto ip
	}
	T4 = T3 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = T4
	if T4 != 0 {
		goto ip
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
ip:
	fi = Fn11352(m, ev)
	a = m.M
	if fi != 0 {
		goto wb
	}
	T5 = 0
	qz = T5
	qA = T5
iq:
	c = 0
	d = ev
	e = 415
	f = qz
	g = qA
	h = c0
	goto a
ir:
	T8 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < T8 {
		goto is
	}
	T9 = T8 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = T9
	if T9 != 0 {
		goto is
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
is:
	aMS = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	aMT = m.G16
	Ua = m.G1
	Ub = *(*int32)(unsafe.Add(a, uint32(Ua)+uint32(_consts[216])))
	Uc = *(*int32)(unsafe.Add(a, uint32(Ua)+uint32(_consts[40])))
	if aMS != aMT {
		goto wc
	}
	aMU = m.Env.PyDict_SetItem(m, a4, Uc, Ub)
	a = m.M
	Ud = aMU
wd:
	Ue = 0
	if Ue <= Ud {
		goto we
	}
	c = Ue
	d = ev
	e = 416
	f = fi
	g = a4
	h = 0
	goto a
wb:
	T6 = m.G1
	T7 = *(*int32)(unsafe.Add(a, uint32(T6)+uint32(_consts[217])))
	aMP = *(*int32)(unsafe.Add(a, uint32(T6)+uint32(_consts[37])))
	a4 = Fn11349(m, fi, ev, T7, T7, aMP)
	a = m.M
	if a4 == 0 {
		qz = fi
		qA = 0
		goto iq
	}
	if ev == c0 {
		goto ir
	}
	aMQ = m.G1
	aMR = m.Env.PyDict_SetItemString(m, a4, aMQ+96495, c0)
	a = m.M
	if 0 <= aMR {
		goto ir
	}
	qz = fi
	qA = a4
	goto iq
wc:
	aMV = m.Env.PyObject_SetItem(m, a4, Uc, Ub)
	a = m.M
	Ud = aMV
	goto wd
we:
	aMW = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	aMX = m.G16
	Uf = m.G1
	Ug = *(*int32)(unsafe.Add(a, uint32(Uf)+uint32(_consts[218])))
	Uh = *(*int32)(unsafe.Add(a, uint32(Uf)+uint32(_consts[42])))
	if aMW != aMX {
		goto wf
	}
	aMY = m.Env.PyDict_SetItem(m, a4, Uh, Ug)
	a = m.M
	Ui = aMY
wg:
	qB = 0
	if qB <= Ui {
		goto wh
	}
	c = qB
	d = ev
	e = 417
	f = fi
	g = a4
	h = 0
	goto a
wf:
	aMZ = m.Env.PyObject_SetItem(m, a4, Uh, Ug)
	a = m.M
	Ui = aMZ
	goto wg
wh:
	aM0 = m.G1
	aM1 = *(*int32)(unsafe.Add(a, uint32(aM0)+uint32(_consts[217])))
	jr = Fn11350(m, fi, aM1, ev, a4)
	a = m.M
	if jr == 0 {
		c = qB
		d = ev
		e = 415
		f = fi
		g = a4
		h = 0
		goto a
	}
	aM2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jr)
	a = m.M
	Uj = m.G1
	aM3 = *(*int32)(unsafe.Add(a, uint32(Uj)+uint32(_consts[1])))
	aM4 = *(*int32)(unsafe.Add(a, uint32(Uj)+uint32(_consts[217])))
	aM5 = m.Env.PyDict_SetItem(m, aM3, aM4, jr)
	a = m.M
	if !(0 <= aM5) {
		c = 0
		d = ev
		e = 415
		f = fi
		g = a4
		h = jr
		goto a
	}
	Uk = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < Uk {
		goto it
	}
	Ul = Uk + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = Ul
	if Ul != 0 {
		goto it
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
it:
	Um = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Um {
		goto iu
	}
	Un = Um + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = Un
	if Un != 0 {
		goto iu
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
iu:
	Uo = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < Uo {
		goto iv
	}
	Up = Uo + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = Up
	if Up != 0 {
		goto iv
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
iv:
	Uq = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < Uq {
		goto iw
	}
	Ur = Uq + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = Ur
	if Ur != 0 {
		goto iw
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
iw:
	aM6 = m.G1
	aM7 = *(*int32)(unsafe.Add(a, uint32(aM6)+uint32(_consts[56])))
	la = Fn11347(m, aM7)
	a = m.M
	if la == 0 {
		r = 1
		q = b
		s = 420
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = la
	a5 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a5 != 0 {
		goto wi
	}
	Uv = la
	Uw = 0
wj:
	qC = 0
	c = qC
	d = Uv
	e = 420
	f = Uw
	g = qC
	h = qC
	goto a
wk:
	Ux = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Ux {
		goto ix
	}
	Uy = Ux + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = Uy
	if Uy != 0 {
		goto ix
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ix:
	hK = Fn11352(m, fj)
	a = m.M
	if hK != 0 {
		goto wl
	}
	Uz = 0
	t = Uz
	u = 420
	v = a5
	w = fj
	x = Uz
	goto d
wi:
	Us = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < Us {
		goto iy
	}
	Ut = Us + -1
	*(*int32)(unsafe.Add(a, uint32(la))) = Ut
	if Ut != 0 {
		goto iy
	}
	m.Env.X_Py_Dealloc(m, la)
	a = m.M
iy:
	Uu = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Uu {
		goto wm
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = Uu + 1
wm:
	fj = Fn11351(m, a5)
	a = m.M
	if fj != 0 {
		goto wk
	}
	Uv = a5
	Uw = a5
	goto wj
wl:
	UA = 420
	UB = m.G1
	UC = *(*int32)(unsafe.Add(a, uint32(UB)+uint32(_consts[219])))
	aM8 = *(*int32)(unsafe.Add(a, uint32(UB)+uint32(_consts[37])))
	dJ = Fn11349(m, hK, fj, UC, UC, aM8)
	a = m.M
	if dJ == 0 {
		da = hK
		db = UA
		dc = a5
		dd = fj
		goto k
	}
	if fj == a5 {
		goto wn
	}
	aM9 = m.G1
	aNa = m.Env.PyDict_SetItemString(m, dJ, aM9+96495, a5)
	a = m.M
	if aNa < 0 {
		r6 = a5
		goto aG
	}
wn:
	UD = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < UD {
		goto iz
	}
	UE = UD + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = UE
	if UE != 0 {
		goto iz
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
iz:
	aNb = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	aNc = m.G16
	UF = m.G1
	UG = *(*int32)(unsafe.Add(a, uint32(UF)+uint32(_consts[220])))
	UH = *(*int32)(unsafe.Add(a, uint32(UF)+uint32(_consts[40])))
	if aNb != aNc {
		goto wo
	}
	aNd = m.Env.PyDict_SetItem(m, dJ, UH, UG)
	a = m.M
	UI = aNd
wp:
	UJ = 0
	if UJ <= UI {
		goto wq
	}
	apF = 421
	apG = UJ
wr:
	c = 0
	d = hK
	e = apF
	f = apG
	g = fj
	h = dJ
	goto a
aG:
	c = 0
	d = hK
	e = UA
	f = r6
	g = fj
	h = dJ
	goto a
wo:
	aNe = m.Env.PyObject_SetItem(m, dJ, UH, UG)
	a = m.M
	UI = aNe
	goto wp
wq:
	aNf = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	aNg = m.G16
	UK = m.G1
	UL = *(*int32)(unsafe.Add(a, uint32(UK)+uint32(_consts[221])))
	UM = *(*int32)(unsafe.Add(a, uint32(UK)+uint32(_consts[42])))
	if aNf != aNg {
		goto ws
	}
	aNh = m.Env.PyDict_SetItem(m, dJ, UM, UL)
	a = m.M
	UN = aNh
wt:
	qD = 0
	if qD <= UN {
		goto wu
	}
	apF = 422
	apG = qD
	goto wr
ws:
	aNi = m.Env.PyObject_SetItem(m, dJ, UM, UL)
	a = m.M
	UN = aNi
	goto wt
wu:
	aNj = m.G1
	aNk = *(*int32)(unsafe.Add(a, uint32(aNj)+uint32(_consts[219])))
	js = Fn11350(m, hK, aNk, fj, dJ)
	a = m.M
	if js == 0 {
		r6 = qD
		goto aG
	}
	aNl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, js)
	a = m.M
	UO = m.G1
	aNm = *(*int32)(unsafe.Add(a, uint32(UO)+uint32(_consts[1])))
	aNn = *(*int32)(unsafe.Add(a, uint32(UO)+uint32(_consts[219])))
	aNo = m.Env.PyDict_SetItem(m, aNm, aNn, js)
	a = m.M
	if !(0 <= aNo) {
		r6 = js
		goto aG
	}
	UP = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < UP {
		goto iA
	}
	UQ = UP + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = UQ
	if UQ != 0 {
		goto iA
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
iA:
	UR = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < UR {
		goto iB
	}
	US = UR + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = US
	if US != 0 {
		goto iB
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
iB:
	UT = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < UT {
		goto iC
	}
	UU = UT + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = UU
	if UU != 0 {
		goto iC
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
iC:
	UV = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < UV {
		goto iD
	}
	UW = UV + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = UW
	if UW != 0 {
		goto iD
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
iD:
	aNp = m.G1
	aNq = *(*int32)(unsafe.Add(a, uint32(aNp)+uint32(_consts[56])))
	lb = Fn11347(m, aNq)
	a = m.M
	if lb == 0 {
		r = 1
		q = b
		s = 425
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lb
	dK = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if dK == 0 {
		gt = 425
		gu = lb
		goto p
	}
	UX = *(*int32)(unsafe.Add(a, uint32(lb)))
	if 1073741823 < UX {
		goto iE
	}
	UY = UX + -1
	*(*int32)(unsafe.Add(a, uint32(lb))) = UY
	if UY != 0 {
		goto iE
	}
	m.Env.X_Py_Dealloc(m, lb)
	a = m.M
iE:
	UZ = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < UZ {
		goto wv
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = UZ + 1
wv:
	U0 = 425
	dL = Fn11351(m, dK)
	a = m.M
	if dL == 0 {
		iG = dK
		j5 = U0
		goto v
	}
	U1 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < U1 {
		goto iF
	}
	U2 = U1 + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = U2
	if U2 != 0 {
		goto iF
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
iF:
	ew = Fn11352(m, dL)
	a = m.M
	if ew != 0 {
		goto ww
	}
	U3 = 0
	qE = U3
	qF = U3
iG:
	c = 0
	d = dK
	e = U0
	f = qE
	g = qF
	h = dL
	goto a
iH:
	U6 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < U6 {
		goto iI
	}
	U7 = U6 + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = U7
	if U7 != 0 {
		goto iI
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
iI:
	hL = m.Env.PyList_New(m, int32(0))
	a = m.M
	if hL != 0 {
		goto wx
	}
	t = 0
	u = 425
	v = X
	w = ew
	x = dL
	goto d
ww:
	U4 = m.G1
	U5 = *(*int32)(unsafe.Add(a, uint32(U4)+uint32(_consts[222])))
	aNr = *(*int32)(unsafe.Add(a, uint32(U4)+uint32(_consts[37])))
	X = Fn11349(m, ew, dL, U5, U5, aNr)
	a = m.M
	if X == 0 {
		qE = 0
		qF = ew
		goto iG
	}
	if dL == dK {
		goto iH
	}
	aNs = m.G1
	aNt = m.Env.PyDict_SetItemString(m, X, aNs+96495, dK)
	a = m.M
	if 0 <= aNt {
		goto iH
	}
	qE = X
	qF = ew
	goto iG
wx:
	aNu = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aNv = m.G16
	U8 = m.G1
	U9 = *(*int32)(unsafe.Add(a, uint32(U8)+uint32(_consts[223])))
	Va = *(*int32)(unsafe.Add(a, uint32(U8)+uint32(_consts[40])))
	if aNu != aNv {
		goto wy
	}
	aNw = m.Env.PyDict_SetItem(m, X, Va, U9)
	a = m.M
	Vb = aNw
wz:
	if 0 <= Vb {
		goto wA
	}
	ov = 426
aH:
	c = 0
	d = hL
	e = ov
	f = X
	g = ew
	h = dL
	goto a
wy:
	aNx = m.Env.PyObject_SetItem(m, X, Va, U9)
	a = m.M
	Vb = aNx
	goto wz
wA:
	aNy = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aNz = m.G16
	Vc = m.G1
	Vd = *(*int32)(unsafe.Add(a, uint32(Vc)+uint32(_consts[224])))
	Ve = *(*int32)(unsafe.Add(a, uint32(Vc)+uint32(_consts[42])))
	if aNy != aNz {
		goto wB
	}
	aNA = m.Env.PyDict_SetItem(m, X, Ve, Vd)
	a = m.M
	Vf = aNA
wC:
	if 0 <= Vf {
		goto wD
	}
	ov = 427
	goto aH
wB:
	aNB = m.Env.PyObject_SetItem(m, X, Ve, Vd)
	a = m.M
	Vf = aNB
	goto wC
wD:
	hM = m.Env.PyDict_New(m)
	a = m.M
	if hM == 0 {
		ov = 429
		goto aH
	}
	Vg = m.G1
	aNC = *(*int32)(unsafe.Add(a, uint32(Vg)+uint32(_consts[225])))
	aND = *(*int32)(unsafe.Add(a, uint32(Vg)+uint32(_consts[204])))
	aNE = m.Env.PyDict_SetItem(m, hM, aNC, aND)
	a = m.M
	if aNE < 0 {
		goto aI
	}
	Vh = m.G1
	aNF = *(*int32)(unsafe.Add(a, uint32(Vh)+uint32(_consts[34])))
	aNG = *(*int32)(unsafe.Add(a, uint32(Vh)+uint32(_consts[44])))
	aNH = m.Env.PyDict_SetItem(m, hM, aNF, aNG)
	a = m.M
	if aNH < 0 {
		goto aI
	}
	m2 = m.G1
	aNI = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[226])))
	aNJ = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[37])))
	aNK = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[1])))
	aNL = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[227])))
	g1 = Fn11348(m, m2+934176, aNI, aNJ, aNK, aNL)
	a = m.M
	if g1 == 0 {
		goto aI
	}
	aNM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g1)
	a = m.M
	aNN = m.Env.PyList_Append(m, hL, g1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g1)+76)) = hM
	m3 = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < m3 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(hM))) = m3 + 1
	if m3 == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(hM))) = m3
	if m3 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
aJ:
	aNO = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aNP = m.G16
	aNQ = m.G1
	Vi = *(*int32)(unsafe.Add(a, uint32(aNQ)+uint32(_consts[47])))
	if aNO != aNP {
		goto wE
	}
	aNR = m.Env.PyDict_SetItem(m, X, Vi, g1)
	a = m.M
	Vj = aNR
wF:
	if 0 <= Vj {
		goto wG
	}
	c = g1
	d = hL
	e = 429
	f = X
	g = ew
	h = dL
	goto a
aI:
	j = 0
	k = hL
	i = hM
	l = 429
	n = X
	o = ew
	p = dL
	goto b
wE:
	aNS = m.Env.PyObject_SetItem(m, X, Vi, g1)
	a = m.M
	Vj = aNS
	goto wF
wG:
	Vk = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < Vk {
		goto iJ
	}
	Vl = Vk + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = Vl
	if Vl != 0 {
		goto iJ
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
iJ:
	aNT = m.G1
	aNU = *(*int32)(unsafe.Add(a, uint32(aNT)+uint32(_consts[222])))
	is = Fn11350(m, ew, aNU, dL, X)
	a = m.M
	if is == 0 {
		ov = 425
		goto aH
	}
	aNV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, is)
	a = m.M
	Fn11353(m, hL, is)
	a = m.M
	Vm = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < Vm {
		goto iK
	}
	Vn = Vm + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = Vn
	if Vn != 0 {
		goto iK
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
iK:
	Vo = m.G1
	aNW = *(*int32)(unsafe.Add(a, uint32(Vo)+uint32(_consts[1])))
	aNX = *(*int32)(unsafe.Add(a, uint32(Vo)+uint32(_consts[222])))
	aNY = m.Env.PyDict_SetItem(m, aNW, aNX, is)
	a = m.M
	if !(0 <= aNY) {
		t = is
		u = 425
		v = X
		w = ew
		x = dL
		goto d
	}
	Vp = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < Vp {
		goto iL
	}
	Vq = Vp + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = Vq
	if Vq != 0 {
		goto iL
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
iL:
	Vr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Vr {
		goto iM
	}
	Vs = Vr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = Vs
	if Vs != 0 {
		goto iM
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
iM:
	Vt = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < Vt {
		goto iN
	}
	Vu = Vt + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = Vu
	if Vu != 0 {
		goto iN
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
iN:
	Vv = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < Vv {
		goto iO
	}
	Vw = Vv + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = Vw
	if Vw != 0 {
		goto iO
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
iO:
	aNZ = m.G1
	aN0 = *(*int32)(unsafe.Add(a, uint32(aNZ)+uint32(_consts[55])))
	lc = Fn11347(m, aN0)
	a = m.M
	if lc == 0 {
		r = 1
		q = b
		s = 433
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lc
	a6 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a6 == 0 {
		ab = b
		ac = 433
		ad = lc
		goto g
	}
	Vx = *(*int32)(unsafe.Add(a, uint32(lc)))
	if 1073741823 < Vx {
		goto iP
	}
	Vy = Vx + -1
	*(*int32)(unsafe.Add(a, uint32(lc))) = Vy
	if Vy != 0 {
		goto iP
	}
	m.Env.X_Py_Dealloc(m, lc)
	a = m.M
iP:
	Vz = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < Vz {
		goto wH
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = Vz + 1
wH:
	fk = Fn11351(m, a6)
	a = m.M
	if fk == 0 {
		y = 0
		z = b
		A = 433
		B = a6
		C = a6
		goto e
	}
	VA = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < VA {
		goto iQ
	}
	VB = VA + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = VB
	if VB != 0 {
		goto iQ
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
iQ:
	hN = Fn11352(m, fk)
	a = m.M
	if hN == 0 {
		cC = 433
		cD = fk
		cE = a6
		goto i
	}
	VC = m.G1
	VD = *(*int32)(unsafe.Add(a, uint32(VC)+uint32(_consts[228])))
	aN1 = *(*int32)(unsafe.Add(a, uint32(VC)+uint32(_consts[37])))
	fY = Fn11349(m, hN, fk, VD, VD, aN1)
	a = m.M
	if fY == 0 {
		t = 0
		u = 433
		v = fk
		w = a6
		x = hN
		goto d
	}
	if fk == a6 {
		goto wI
	}
	aN2 = m.G1
	aN3 = m.Env.PyDict_SetItemString(m, fY, aN2+96495, a6)
	a = m.M
	if aN3 < 0 {
		apC = a6
		goto iR
	}
wI:
	VE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < VE {
		goto iS
	}
	VF = VE + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = VF
	if VF != 0 {
		goto iS
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
iS:
	aN4 = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	aN5 = m.G16
	VG = m.G1
	VH = *(*int32)(unsafe.Add(a, uint32(VG)+uint32(_consts[229])))
	VI = *(*int32)(unsafe.Add(a, uint32(VG)+uint32(_consts[42])))
	if aN4 != aN5 {
		goto wJ
	}
	aN6 = m.Env.PyDict_SetItem(m, fY, VI, VH)
	a = m.M
	VJ = aN6
wK:
	qG = 0
	if qG <= VJ {
		goto wL
	}
	apD = 434
	apE = qG
wM:
	t = fY
	u = apD
	v = fk
	w = apE
	x = hN
	goto d
iR:
	apD = 433
	apE = apC
	goto wM
wJ:
	aN7 = m.Env.PyObject_SetItem(m, fY, VI, VH)
	a = m.M
	VJ = aN7
	goto wK
wL:
	aN8 = m.G1
	aN9 = *(*int32)(unsafe.Add(a, uint32(aN8)+uint32(_consts[228])))
	jt = Fn11350(m, hN, aN9, fk, fY)
	a = m.M
	if jt == 0 {
		apC = qG
		goto iR
	}
	aOa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jt)
	a = m.M
	VK = m.G1
	aOb = *(*int32)(unsafe.Add(a, uint32(VK)+uint32(_consts[1])))
	aOc = *(*int32)(unsafe.Add(a, uint32(VK)+uint32(_consts[228])))
	aOd = m.Env.PyDict_SetItem(m, aOb, aOc, jt)
	a = m.M
	if !(0 <= aOd) {
		t = fY
		u = 433
		v = fk
		w = jt
		x = hN
		goto d
	}
	VL = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < VL {
		goto iT
	}
	VM = VL + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = VM
	if VM != 0 {
		goto iT
	}
	m.Env.X_Py_Dealloc(m, jt)
	a = m.M
iT:
	VN = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < VN {
		goto iU
	}
	VO = VN + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = VO
	if VO != 0 {
		goto iU
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
iU:
	VP = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < VP {
		goto iV
	}
	VQ = VP + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = VQ
	if VQ != 0 {
		goto iV
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
iV:
	VR = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < VR {
		goto iW
	}
	VS = VR + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = VS
	if VS != 0 {
		goto iW
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
iW:
	aOe = m.G1
	aOf = *(*int32)(unsafe.Add(a, uint32(aOe)+uint32(_consts[56])))
	ld = Fn11347(m, aOf)
	a = m.M
	if ld == 0 {
		r = 1
		q = b
		s = 437
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ld
	a7 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a7 == 0 {
		qH = 0
		t = qH
		u = 437
		v = ld
		w = qH
		x = qH
		goto d
	}
	VT = *(*int32)(unsafe.Add(a, uint32(ld)))
	if 1073741823 < VT {
		goto iX
	}
	VU = VT + -1
	*(*int32)(unsafe.Add(a, uint32(ld))) = VU
	if VU != 0 {
		goto iX
	}
	m.Env.X_Py_Dealloc(m, ld)
	a = m.M
iX:
	VV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < VV {
		goto wN
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = VV + 1
wN:
	ex = Fn11351(m, a7)
	a = m.M
	if ex == 0 {
		VW = 0
		t = VW
		u = 437
		v = a7
		w = VW
		x = a7
		goto d
	}
	VX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < VX {
		goto iY
	}
	VY = VX + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = VY
	if VY != 0 {
		goto iY
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
iY:
	g2 = Fn11352(m, ex)
	a = m.M
	if g2 == 0 {
		E = ex
		F = b
		G = 437
		H = a7
		goto f
	}
	VZ = m.G1
	V0 = *(*int32)(unsafe.Add(a, uint32(VZ)+uint32(_consts[230])))
	aOg = *(*int32)(unsafe.Add(a, uint32(VZ)+uint32(_consts[37])))
	c1 = Fn11349(m, g2, ex, V0, V0, aOg)
	a = m.M
	if c1 == 0 {
		t = ex
		u = 437
		v = g2
		w = 0
		x = a7
		goto d
	}
	if ex == a7 {
		goto wO
	}
	aOh = m.G1
	aOi = m.Env.PyDict_SetItemString(m, c1, aOh+96495, a7)
	a = m.M
	if !(0 <= aOi) {
		t = ex
		u = 437
		v = g2
		w = c1
		x = a7
		goto d
	}
wO:
	V1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < V1 {
		goto iZ
	}
	V2 = V1 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = V2
	if V2 != 0 {
		goto iZ
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
iZ:
	aOj = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	aOk = m.G16
	V3 = m.G1
	V4 = *(*int32)(unsafe.Add(a, uint32(V3)+uint32(_consts[231])))
	V5 = *(*int32)(unsafe.Add(a, uint32(V3)+uint32(_consts[40])))
	if aOj != aOk {
		goto wP
	}
	aOl = m.Env.PyDict_SetItem(m, c1, V5, V4)
	a = m.M
	V6 = aOl
wQ:
	if 0 <= V6 {
		goto wR
	}
	r5 = 438
i0:
	t = ex
	u = r5
	v = g2
	w = c1
	x = 0
	goto d
wP:
	aOm = m.Env.PyObject_SetItem(m, c1, V5, V4)
	a = m.M
	V6 = aOm
	goto wQ
wR:
	aOn = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	aOo = m.G16
	V7 = m.G1
	V8 = *(*int32)(unsafe.Add(a, uint32(V7)+uint32(_consts[229])))
	V9 = *(*int32)(unsafe.Add(a, uint32(V7)+uint32(_consts[42])))
	if aOn != aOo {
		goto wS
	}
	aOp = m.Env.PyDict_SetItem(m, c1, V9, V8)
	a = m.M
	Wa = aOp
wT:
	if 0 <= Wa {
		goto wU
	}
	r5 = 439
	goto i0
wS:
	aOq = m.Env.PyObject_SetItem(m, c1, V9, V8)
	a = m.M
	Wa = aOq
	goto wT
wU:
	aOr = m.G1
	aOs = *(*int32)(unsafe.Add(a, uint32(aOr)+uint32(_consts[230])))
	ju = Fn11350(m, g2, aOs, ex, c1)
	a = m.M
	if ju == 0 {
		r5 = 437
		goto i0
	}
	aOt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ju)
	a = m.M
	Wb = m.G1
	aOu = *(*int32)(unsafe.Add(a, uint32(Wb)+uint32(_consts[1])))
	aOv = *(*int32)(unsafe.Add(a, uint32(Wb)+uint32(_consts[230])))
	aOw = m.Env.PyDict_SetItem(m, aOu, aOv, ju)
	a = m.M
	if !(0 <= aOw) {
		t = ex
		u = 437
		v = g2
		w = c1
		x = ju
		goto d
	}
	Wc = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < Wc {
		goto i1
	}
	Wd = Wc + -1
	*(*int32)(unsafe.Add(a, uint32(ju))) = Wd
	if Wd != 0 {
		goto i1
	}
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
i1:
	We = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < We {
		goto i2
	}
	Wf = We + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = Wf
	if Wf != 0 {
		goto i2
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
i2:
	Wg = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < Wg {
		goto i3
	}
	Wh = Wg + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = Wh
	if Wh != 0 {
		goto i3
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
i3:
	Wi = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < Wi {
		goto i4
	}
	Wj = Wi + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = Wj
	if Wj != 0 {
		goto i4
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
i4:
	aOx = m.G1
	aOy = *(*int32)(unsafe.Add(a, uint32(aOx)+uint32(_consts[56])))
	le = Fn11347(m, aOy)
	a = m.M
	if le == 0 {
		r = 1
		q = b
		s = 442
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = le
	b7 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if b7 == 0 {
		E = le
		F = b
		G = 442
		H = 0
		goto f
	}
	Wk = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < Wk {
		goto i5
	}
	Wl = Wk + -1
	*(*int32)(unsafe.Add(a, uint32(le))) = Wl
	if Wl != 0 {
		goto i5
	}
	m.Env.X_Py_Dealloc(m, le)
	a = m.M
i5:
	Wm = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < Wm {
		goto wV
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = Wm + 1
wV:
	c2 = Fn11351(m, b7)
	a = m.M
	if c2 != 0 {
		goto wW
	}
	apA = 442
	r4 = b7
	apB = 0
wX:
	t = r4
	u = apA
	v = r4
	w = apB
	x = 0
	goto d
wW:
	Wn = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < Wn {
		goto i6
	}
	Wo = Wn + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = Wo
	if Wo != 0 {
		goto i6
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
i6:
	fl = Fn11352(m, c2)
	a = m.M
	if fl == 0 {
		cC = 442
		cD = b7
		cE = c2
		goto i
	}
	Wp = m.G1
	Wq = *(*int32)(unsafe.Add(a, uint32(Wp)+uint32(_consts[232])))
	aOz = *(*int32)(unsafe.Add(a, uint32(Wp)+uint32(_consts[37])))
	af = Fn11349(m, fl, c2, Wq, Wq, aOz)
	a = m.M
	if af == 0 {
		t = fl
		u = 442
		v = b7
		w = c2
		x = 0
		goto d
	}
	if c2 == b7 {
		goto wY
	}
	aOA = m.G1
	aOB = m.Env.PyDict_SetItemString(m, af, aOA+96495, b7)
	a = m.M
	if aOB < 0 {
		WI = b7
		goto i7
	}
wY:
	Wr = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < Wr {
		goto i8
	}
	Ws = Wr + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = Ws
	if Ws != 0 {
		goto i8
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
i8:
	fm = m.Env.PyList_New(m, int32(0))
	a = m.M
	if fm != 0 {
		goto wZ
	}
	y = fl
	z = b
	A = 442
	B = c2
	C = af
	goto e
O:
	t = fl
	u = ot
	v = ou
	w = c2
	x = af
	goto d
aK:
	c = fl
	d = hO
	e = 446
	f = fm
	g = c2
	h = af
	goto a
w0:
	aO3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, it)
	a = m.M
	Fn11353(m, fm, it)
	a = m.M
	WJ = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < WJ {
		goto i9
	}
	WK = WJ + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = WK
	if WK != 0 {
		goto i9
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
i9:
	WL = 0
	WM = m.G1
	aO4 = *(*int32)(unsafe.Add(a, uint32(WM)+uint32(_consts[1])))
	aO5 = *(*int32)(unsafe.Add(a, uint32(WM)+uint32(_consts[232])))
	aO6 = m.Env.PyDict_SetItem(m, aO4, aO5, it)
	a = m.M
	if WL <= aO6 {
		goto w1
	}
	j = fl
	k = 0
	i = it
	l = 442
	n = WL
	o = c2
	p = af
	goto b
i7:
	ot = 442
	ou = WI
	goto O
wZ:
	aOC = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aOD = m.G16
	Wt = m.G1
	Wu = *(*int32)(unsafe.Add(a, uint32(Wt)+uint32(_consts[233])))
	Wv = *(*int32)(unsafe.Add(a, uint32(Wt)+uint32(_consts[40])))
	if aOC != aOD {
		goto w2
	}
	aOE = m.Env.PyDict_SetItem(m, af, Wv, Wu)
	a = m.M
	Ww = aOE
w3:
	if 0 <= Ww {
		goto w4
	}
	ot = 443
	ou = fm
	goto O
w2:
	aOF = m.Env.PyObject_SetItem(m, af, Wv, Wu)
	a = m.M
	Ww = aOF
	goto w3
w4:
	aOG = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aOH = m.G16
	Wx = m.G1
	Wy = *(*int32)(unsafe.Add(a, uint32(Wx)+uint32(_consts[234])))
	Wz = *(*int32)(unsafe.Add(a, uint32(Wx)+uint32(_consts[42])))
	if aOG != aOH {
		goto w5
	}
	aOI = m.Env.PyDict_SetItem(m, af, Wz, Wy)
	a = m.M
	WA = aOI
w6:
	if 0 <= WA {
		goto w7
	}
	ot = 444
	ou = fm
	goto O
w5:
	aOJ = m.Env.PyObject_SetItem(m, af, Wz, Wy)
	a = m.M
	WA = aOJ
	goto w6
w7:
	hO = m.Env.PyDict_New(m)
	a = m.M
	if hO == 0 {
		ot = 446
		ou = fm
		goto O
	}
	WB = m.G1
	aOK = *(*int32)(unsafe.Add(a, uint32(WB)+uint32(_consts[235])))
	aOL = *(*int32)(unsafe.Add(a, uint32(WB)+uint32(_consts[152])))
	aOM = m.Env.PyDict_SetItem(m, hO, aOK, aOL)
	a = m.M
	if aOM < 0 {
		goto aK
	}
	WC = m.G1
	aON = *(*int32)(unsafe.Add(a, uint32(WC)+uint32(_consts[34])))
	aOO = *(*int32)(unsafe.Add(a, uint32(WC)+uint32(_consts[44])))
	aOP = m.Env.PyDict_SetItem(m, hO, aON, aOO)
	a = m.M
	if aOP < 0 {
		goto aK
	}
	m4 = m.G1
	aOQ = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[236])))
	aOR = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[37])))
	aOS = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[1])))
	aOT = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[237])))
	g3 = Fn11348(m, m4+934192, aOQ, aOR, aOS, aOT)
	a = m.M
	if g3 == 0 {
		goto aK
	}
	aOU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g3)
	a = m.M
	aOV = m.Env.PyList_Append(m, fm, g3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g3)+76)) = hO
	m5 = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < m5 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(hO))) = m5 + 1
	if m5 == 1073741823 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(hO))) = m5
	if m5 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
aL:
	aOW = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aOX = m.G16
	aOY = m.G1
	WD = *(*int32)(unsafe.Add(a, uint32(aOY)+uint32(_consts[47])))
	if aOW != aOX {
		goto w8
	}
	aOZ = m.Env.PyDict_SetItem(m, af, WD, g3)
	a = m.M
	WE = aOZ
w9:
	WF = 0
	if WF <= WE {
		goto xa
	}
	j = fl
	k = WF
	i = g3
	l = 446
	n = fm
	o = c2
	p = af
	goto b
w8:
	aO0 = m.Env.PyObject_SetItem(m, af, WD, g3)
	a = m.M
	WE = aO0
	goto w9
xa:
	WG = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < WG {
		goto ja
	}
	WH = WG + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = WH
	if WH != 0 {
		goto ja
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
ja:
	aO1 = m.G1
	aO2 = *(*int32)(unsafe.Add(a, uint32(aO1)+uint32(_consts[232])))
	it = Fn11350(m, fl, aO2, c2, af)
	a = m.M
	if it != 0 {
		goto w0
	}
	WI = fm
	goto i7
w1:
	WN = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < WN {
		goto jb
	}
	WO = WN + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = WO
	if WO != 0 {
		goto jb
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
jb:
	WP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < WP {
		goto jc
	}
	WQ = WP + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = WQ
	if WQ != 0 {
		goto jc
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
jc:
	WR = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < WR {
		goto jd
	}
	WS = WR + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = WS
	if WS != 0 {
		goto jd
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
jd:
	WT = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < WT {
		goto je
	}
	WU = WT + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = WU
	if WU != 0 {
		goto je
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
je:
	aO7 = m.G1
	aO8 = *(*int32)(unsafe.Add(a, uint32(aO7)+uint32(_consts[56])))
	lf = Fn11347(m, aO8)
	a = m.M
	if lf == 0 {
		r = 1
		q = b
		s = 450
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lf
	a8 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a8 != 0 {
		goto xb
	}
	apy = 0
	apz = lf
xc:
	y = apy
	z = b
	A = 450
	B = apz
	C = 0
	goto e
xb:
	WV = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < WV {
		goto jf
	}
	WW = WV + -1
	*(*int32)(unsafe.Add(a, uint32(lf))) = WW
	if WW != 0 {
		goto jf
	}
	m.Env.X_Py_Dealloc(m, lf)
	a = m.M
jf:
	WX = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < WX {
		goto xd
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = WX + 1
xd:
	b8 = Fn11351(m, a8)
	a = m.M
	if b8 == 0 {
		apy = a8
		apz = a8
		goto xc
	}
	WY = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < WY {
		goto jg
	}
	WZ = WY + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = WZ
	if WZ != 0 {
		goto jg
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
jg:
	ey = Fn11352(m, b8)
	a = m.M
	if ey == 0 {
		E = a8
		F = b
		G = 450
		H = b8
		goto f
	}
	W0 = m.G1
	W1 = *(*int32)(unsafe.Add(a, uint32(W0)+uint32(_consts[238])))
	aO9 = *(*int32)(unsafe.Add(a, uint32(W0)+uint32(_consts[37])))
	Y = Fn11349(m, ey, b8, W1, W1, aO9)
	a = m.M
	if Y == 0 {
		y = a8
		z = b
		A = 450
		B = ey
		C = b8
		goto e
	}
	if b8 == a8 {
		goto xe
	}
	W2 = 0
	aPa = m.G1
	aPb = m.Env.PyDict_SetItemString(m, Y, aPa+96495, a8)
	a = m.M
	if !(W2 <= aPb) {
		j = a8
		k = 0
		i = Y
		l = 450
		n = W2
		o = ey
		p = b8
		goto b
	}
xe:
	W3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < W3 {
		goto jh
	}
	W4 = W3 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = W4
	if W4 != 0 {
		goto jh
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
jh:
	qI = 0
	g4 = m.Env.PyList_New(m, qI)
	a = m.M
	if g4 == qI {
		apx = qI
		goto ji
	}
	aPc = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aPd = m.G16
	W5 = m.G1
	W6 = *(*int32)(unsafe.Add(a, uint32(W5)+uint32(_consts[239])))
	W7 = *(*int32)(unsafe.Add(a, uint32(W5)+uint32(_consts[40])))
	if aPc != aPd {
		goto xf
	}
	aPe = m.Env.PyDict_SetItem(m, Y, W7, W6)
	a = m.M
	W8 = aPe
xg:
	W9 = 0
	if W9 <= W8 {
		goto xh
	}
	r2 = 451
	r3 = W9
jj:
	j = g4
	k = 0
	i = Y
	l = r2
	n = r3
	o = ey
	p = b8
	goto b
ji:
	iA = apx
	iB = Y
	iC = 450
	iD = ey
	iE = b8
	goto t
xf:
	aPf = m.Env.PyObject_SetItem(m, Y, W7, W6)
	a = m.M
	W8 = aPf
	goto xg
xh:
	aPg = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aPh = m.G16
	Xa = m.G1
	Xb = *(*int32)(unsafe.Add(a, uint32(Xa)+uint32(_consts[240])))
	Xc = *(*int32)(unsafe.Add(a, uint32(Xa)+uint32(_consts[42])))
	if aPg != aPh {
		goto xi
	}
	aPi = m.Env.PyDict_SetItem(m, Y, Xc, Xb)
	a = m.M
	Xd = aPi
xj:
	qJ = 0
	if qJ <= Xd {
		goto xk
	}
	r2 = 452
	r3 = qJ
	goto jj
xi:
	aPj = m.Env.PyObject_SetItem(m, Y, Xc, Xb)
	a = m.M
	Xd = aPj
	goto xj
xk:
	hP = m.Env.PyDict_New(m)
	a = m.M
	if hP == 0 {
		j = g4
		k = 0
		i = Y
		l = 454
		n = qJ
		o = ey
		p = b8
		goto b
	}
	Xe = 0
	Xf = m.G1
	aPk = *(*int32)(unsafe.Add(a, uint32(Xf)+uint32(_consts[241])))
	aPl = *(*int32)(unsafe.Add(a, uint32(Xf)+uint32(_consts[152])))
	aPm = m.Env.PyDict_SetItem(m, hP, aPk, aPl)
	a = m.M
	if aPm < Xe {
		r1 = Xe
		goto aM
	}
	qK = 0
	Xg = m.G1
	aPn = *(*int32)(unsafe.Add(a, uint32(Xg)+uint32(_consts[34])))
	aPo = *(*int32)(unsafe.Add(a, uint32(Xg)+uint32(_consts[44])))
	aPp = m.Env.PyDict_SetItem(m, hP, aPn, aPo)
	a = m.M
	if aPp < qK {
		r1 = qK
		goto aM
	}
	m6 = m.G1
	aPq = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[242])))
	aPr = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[37])))
	aPs = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[1])))
	aPt = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[243])))
	g5 = Fn11348(m, m6+934208, aPq, aPr, aPs, aPt)
	a = m.M
	if g5 == 0 {
		r1 = qK
		goto aM
	}
	aPu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g5)
	a = m.M
	aPv = m.Env.PyList_Append(m, g4, g5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g5)+76)) = hP
	m7 = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < m7 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(hP))) = m7 + 1
	if m7 == 1073741823 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(hP))) = m7
	if m7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
aN:
	aPw = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aPx = m.G16
	aPy = m.G1
	Xh = *(*int32)(unsafe.Add(a, uint32(aPy)+uint32(_consts[47])))
	if aPw != aPx {
		goto xl
	}
	aPz = m.Env.PyDict_SetItem(m, Y, Xh, g5)
	a = m.M
	Xi = aPz
xm:
	if 0 <= Xi {
		goto xn
	}
	j = g4
	k = g5
	i = Y
	l = 454
	n = 0
	o = ey
	p = b8
	goto b
aM:
	j = g4
	k = r1
	i = Y
	l = 454
	n = hP
	o = ey
	p = b8
	goto b
xl:
	aPA = m.Env.PyObject_SetItem(m, Y, Xh, g5)
	a = m.M
	Xi = aPA
	goto xm
xn:
	Xj = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < Xj {
		goto jk
	}
	Xk = Xj + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = Xk
	if Xk != 0 {
		goto jk
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
jk:
	aPB = m.G1
	aPC = *(*int32)(unsafe.Add(a, uint32(aPB)+uint32(_consts[238])))
	iu = Fn11350(m, ey, aPC, b8, Y)
	a = m.M
	if iu == 0 {
		r2 = 450
		r3 = 0
		goto jj
	}
	aPD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iu)
	a = m.M
	Fn11353(m, g4, iu)
	a = m.M
	Xl = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < Xl {
		goto jl
	}
	Xm = Xl + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = Xm
	if Xm != 0 {
		goto jl
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
jl:
	Xn = m.G1
	aPE = *(*int32)(unsafe.Add(a, uint32(Xn)+uint32(_consts[1])))
	aPF = *(*int32)(unsafe.Add(a, uint32(Xn)+uint32(_consts[238])))
	aPG = m.Env.PyDict_SetItem(m, aPE, aPF, iu)
	a = m.M
	if aPG < 0 {
		apx = iu
		goto ji
	}
	Xo = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < Xo {
		goto jm
	}
	Xp = Xo + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = Xp
	if Xp != 0 {
		goto jm
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
jm:
	Xq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Xq {
		goto jn
	}
	Xr = Xq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Xr
	if Xr != 0 {
		goto jn
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
jn:
	Xs = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < Xs {
		goto jo
	}
	Xt = Xs + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = Xt
	if Xt != 0 {
		goto jo
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
jo:
	Xu = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < Xu {
		goto jp
	}
	Xv = Xu + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = Xv
	if Xv != 0 {
		goto jp
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
jp:
	aPH = m.G1
	aPI = *(*int32)(unsafe.Add(a, uint32(aPH)+uint32(_consts[56])))
	lg = Fn11347(m, aPI)
	a = m.M
	if lg == 0 {
		r = 1
		q = b
		s = 458
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lg
	a9 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a9 == 0 {
		ab = b
		ac = 458
		ad = lg
		goto g
	}
	Xw = *(*int32)(unsafe.Add(a, uint32(lg)))
	if 1073741823 < Xw {
		goto jq
	}
	Xx = Xw + -1
	*(*int32)(unsafe.Add(a, uint32(lg))) = Xx
	if Xx != 0 {
		goto jq
	}
	m.Env.X_Py_Dealloc(m, lg)
	a = m.M
jq:
	Xy = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Xy {
		goto xo
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = Xy + 1
xo:
	ba = Fn11351(m, a9)
	a = m.M
	if ba == 0 {
		y = 0
		z = b
		A = 458
		B = a9
		C = a9
		goto e
	}
	Xz = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Xz {
		goto jr
	}
	XA = Xz + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = XA
	if XA != 0 {
		goto jr
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
jr:
	dM = Fn11352(m, ba)
	a = m.M
	if dM == 0 {
		XB = 0
		lX = XB
		lY = ba
		lZ = 458
		l1 = a9
		l2 = XB
		goto B
	}
	XC = m.G1
	XD = *(*int32)(unsafe.Add(a, uint32(XC)+uint32(_consts[244])))
	aPJ = *(*int32)(unsafe.Add(a, uint32(XC)+uint32(_consts[37])))
	V = Fn11349(m, dM, ba, XD, XD, aPJ)
	a = m.M
	if V == 0 {
		lX = 0
		lY = ba
		lZ = 458
		l1 = a9
		l2 = dM
		goto B
	}
	if ba == a9 {
		goto xp
	}
	aPK = m.G1
	aPL = m.Env.PyDict_SetItemString(m, V, aPK+96495, a9)
	a = m.M
	if !(0 <= aPL) {
		iA = V
		iB = ba
		iC = 458
		iD = a9
		iE = dM
		goto t
	}
xp:
	XE = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < XE {
		goto js
	}
	XF = XE + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = XF
	if XF != 0 {
		goto js
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
js:
	g6 = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g6 == 0 {
		gv = 0
		gw = V
		gx = ba
		gy = 458
		gz = dM
		goto o
	}
	aPM = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aPN = m.G16
	XG = m.G1
	XH = *(*int32)(unsafe.Add(a, uint32(XG)+uint32(_consts[245])))
	XI = *(*int32)(unsafe.Add(a, uint32(XG)+uint32(_consts[40])))
	if aPM != aPN {
		goto xq
	}
	aPO = m.Env.PyDict_SetItem(m, V, XI, XH)
	a = m.M
	XJ = aPO
xr:
	XK = 0
	if XK <= XJ {
		goto xs
	}
	rZ = 459
	r0 = XK
jt:
	j = 0
	k = V
	i = ba
	l = rZ
	n = r0
	o = g6
	p = dM
	goto b
xq:
	aPP = m.Env.PyObject_SetItem(m, V, XI, XH)
	a = m.M
	XJ = aPP
	goto xr
xs:
	aPQ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aPR = m.G16
	XL = m.G1
	XM = *(*int32)(unsafe.Add(a, uint32(XL)+uint32(_consts[246])))
	XN = *(*int32)(unsafe.Add(a, uint32(XL)+uint32(_consts[42])))
	if aPQ != aPR {
		goto xt
	}
	aPS = m.Env.PyDict_SetItem(m, V, XN, XM)
	a = m.M
	XO = aPS
xu:
	qL = 0
	if qL <= XO {
		goto xv
	}
	rZ = 460
	r0 = qL
	goto jt
xt:
	aPT = m.Env.PyObject_SetItem(m, V, XN, XM)
	a = m.M
	XO = aPT
	goto xu
xv:
	hQ = m.Env.PyDict_New(m)
	a = m.M
	if hQ == 0 {
		j = 0
		k = V
		i = ba
		l = 462
		n = qL
		o = g6
		p = dM
		goto b
	}
	XP = m.G1
	aPU = *(*int32)(unsafe.Add(a, uint32(XP)+uint32(_consts[247])))
	aPV = *(*int32)(unsafe.Add(a, uint32(XP)+uint32(_consts[152])))
	aPW = m.Env.PyDict_SetItem(m, hQ, aPU, aPV)
	a = m.M
	if aPW < 0 {
		goto aO
	}
	XQ = m.G1
	aPX = *(*int32)(unsafe.Add(a, uint32(XQ)+uint32(_consts[34])))
	aPY = *(*int32)(unsafe.Add(a, uint32(XQ)+uint32(_consts[44])))
	aPZ = m.Env.PyDict_SetItem(m, hQ, aPX, aPY)
	a = m.M
	if aPZ < 0 {
		goto aO
	}
	m8 = m.G1
	aP0 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[248])))
	aP1 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[37])))
	aP2 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[1])))
	aP3 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[249])))
	g7 = Fn11348(m, m8+934224, aP0, aP1, aP2, aP3)
	a = m.M
	if g7 == 0 {
		goto aO
	}
	aP4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g7)
	a = m.M
	aP5 = m.Env.PyList_Append(m, g6, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g7)+76)) = hQ
	m9 = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < m9 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(hQ))) = m9 + 1
	if m9 == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(hQ))) = m9
	if m9 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
aP:
	aP6 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aP7 = m.G16
	aP8 = m.G1
	XR = *(*int32)(unsafe.Add(a, uint32(aP8)+uint32(_consts[47])))
	if aP6 != aP7 {
		goto xw
	}
	aP9 = m.Env.PyDict_SetItem(m, V, XR, g7)
	a = m.M
	XS = aP9
xx:
	if 0 <= XS {
		goto xy
	}
	j = 0
	k = V
	i = ba
	l = 462
	n = g7
	o = g6
	p = dM
	goto b
aO:
	j = hQ
	k = V
	i = ba
	l = 462
	n = 0
	o = g6
	p = dM
	goto b
xw:
	aQa = m.Env.PyObject_SetItem(m, V, XR, g7)
	a = m.M
	XS = aQa
	goto xx
xy:
	XT = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < XT {
		goto ju
	}
	XU = XT + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = XU
	if XU != 0 {
		goto ju
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
ju:
	aQb = m.G1
	aQc = *(*int32)(unsafe.Add(a, uint32(aQb)+uint32(_consts[244])))
	iv = Fn11350(m, dM, aQc, ba, V)
	a = m.M
	if iv == 0 {
		rZ = 458
		r0 = 0
		goto jt
	}
	aQd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iv)
	a = m.M
	Fn11353(m, g6, iv)
	a = m.M
	XV = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < XV {
		goto jv
	}
	XW = XV + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = XW
	if XW != 0 {
		goto jv
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
jv:
	XX = m.G1
	aQe = *(*int32)(unsafe.Add(a, uint32(XX)+uint32(_consts[1])))
	aQf = *(*int32)(unsafe.Add(a, uint32(XX)+uint32(_consts[244])))
	aQg = m.Env.PyDict_SetItem(m, aQe, aQf, iv)
	a = m.M
	if !(0 <= aQg) {
		XY = 0
		j = XY
		k = V
		i = ba
		l = 458
		n = iv
		o = XY
		p = dM
		goto b
	}
	XZ = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < XZ {
		goto jw
	}
	X0 = XZ + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = X0
	if X0 != 0 {
		goto jw
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
jw:
	X1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < X1 {
		goto jx
	}
	X2 = X1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = X2
	if X2 != 0 {
		goto jx
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
jx:
	X3 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < X3 {
		goto jy
	}
	X4 = X3 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = X4
	if X4 != 0 {
		goto jy
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
jy:
	X5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < X5 {
		goto jz
	}
	X6 = X5 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = X6
	if X6 != 0 {
		goto jz
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
jz:
	aQh = m.G1
	aQi = *(*int32)(unsafe.Add(a, uint32(aQh)+uint32(_consts[56])))
	lh = Fn11347(m, aQi)
	a = m.M
	if lh == 0 {
		r = 1
		q = b
		s = 466
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lh
	bb = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bb != 0 {
		goto xz
	}
	rW = lh
	rX = 466
jA:
	rY = 0
	lX = rY
	lY = rW
	lZ = rX
	l1 = rY
	l2 = rY
	goto B
xz:
	X7 = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < X7 {
		goto jB
	}
	X8 = X7 + -1
	*(*int32)(unsafe.Add(a, uint32(lh))) = X8
	if X8 != 0 {
		goto jB
	}
	m.Env.X_Py_Dealloc(m, lh)
	a = m.M
jB:
	X9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < X9 {
		goto xA
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = X9 + 1
xA:
	dN = Fn11351(m, bb)
	a = m.M
	if dN == 0 {
		om = 0
		j = om
		k = om
		i = bb
		l = 466
		n = om
		o = om
		p = bb
		goto b
	}
	Ya = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < Ya {
		goto jC
	}
	Yb = Ya + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = Yb
	if Yb != 0 {
		goto jC
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
jC:
	fZ = Fn11352(m, dN)
	a = m.M
	if fZ == 0 {
		qM = 0
		c = qM
		d = dN
		e = 466
		f = qM
		g = qM
		h = bb
		goto a
	}
	Yc = m.G1
	Yd = *(*int32)(unsafe.Add(a, uint32(Yc)+uint32(_consts[250])))
	aQj = *(*int32)(unsafe.Add(a, uint32(Yc)+uint32(_consts[37])))
	ez = Fn11349(m, fZ, dN, Yd, Yd, aQj)
	a = m.M
	if ez == 0 {
		h3 = dN
		h4 = fZ
		h5 = 466
		h6 = 0
		h7 = bb
		goto q
	}
	if dN == bb {
		goto xB
	}
	aQk = m.G1
	aQl = m.Env.PyDict_SetItemString(m, ez, aQk+96495, bb)
	a = m.M
	if !(0 <= aQl) {
		d0 = dN
		d1 = fZ
		d2 = 466
		d3 = ez
		d4 = bb
		goto l
	}
xB:
	Ye = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < Ye {
		goto jD
	}
	Yf = Ye + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = Yf
	if Yf != 0 {
		goto jD
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
jD:
	aQm = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	aQn = m.G16
	Yg = m.G1
	Yh = *(*int32)(unsafe.Add(a, uint32(Yg)+uint32(_consts[251])))
	Yi = *(*int32)(unsafe.Add(a, uint32(Yg)+uint32(_consts[42])))
	if aQm != aQn {
		goto xC
	}
	aQo = m.Env.PyDict_SetItem(m, ez, Yi, Yh)
	a = m.M
	Yj = aQo
xD:
	qN = 0
	if qN <= Yj {
		goto xE
	}
	j6 = dN
	j7 = fZ
	j8 = 467
	j9 = ez
	ka = qN
	goto u
xC:
	aQp = m.Env.PyObject_SetItem(m, ez, Yi, Yh)
	a = m.M
	Yj = aQp
	goto xD
xE:
	aQq = m.G1
	aQr = *(*int32)(unsafe.Add(a, uint32(aQq)+uint32(_consts[250])))
	jv = Fn11350(m, fZ, aQr, dN, ez)
	a = m.M
	if jv == 0 {
		ow = dN
		ox = fZ
		oy = 466
		oz = ez
		oA = qN
		goto N
	}
	aQs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jv)
	a = m.M
	Yk = m.G1
	aQt = *(*int32)(unsafe.Add(a, uint32(Yk)+uint32(_consts[1])))
	aQu = *(*int32)(unsafe.Add(a, uint32(Yk)+uint32(_consts[250])))
	aQv = m.Env.PyDict_SetItem(m, aQt, aQu, jv)
	a = m.M
	if !(0 <= aQv) {
		d0 = dN
		d1 = fZ
		d2 = 466
		d3 = ez
		d4 = jv
		goto l
	}
	Yl = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < Yl {
		goto jE
	}
	Ym = Yl + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = Ym
	if Ym != 0 {
		goto jE
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
jE:
	Yn = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < Yn {
		goto jF
	}
	Yo = Yn + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = Yo
	if Yo != 0 {
		goto jF
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
jF:
	Yp = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < Yp {
		goto jG
	}
	Yq = Yp + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = Yq
	if Yq != 0 {
		goto jG
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
jG:
	Yr = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < Yr {
		goto jH
	}
	Ys = Yr + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = Ys
	if Ys != 0 {
		goto jH
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
jH:
	aQw = m.G1
	aQx = *(*int32)(unsafe.Add(a, uint32(aQw)+uint32(_consts[56])))
	li = Fn11347(m, aQx)
	a = m.M
	if li == 0 {
		r = 1
		q = b
		s = 470
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = li
	b9 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if b9 == 0 {
		on = 0
		c = on
		d = li
		e = 470
		f = on
		g = on
		h = on
		goto a
	}
	Yt = *(*int32)(unsafe.Add(a, uint32(li)))
	if 1073741823 < Yt {
		goto jI
	}
	Yu = Yt + -1
	*(*int32)(unsafe.Add(a, uint32(li))) = Yu
	if Yu != 0 {
		goto jI
	}
	m.Env.X_Py_Dealloc(m, li)
	a = m.M
jI:
	Yv = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < Yv {
		goto xF
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = Yv + 1
xF:
	dO = Fn11351(m, b9)
	a = m.M
	if dO != 0 {
		goto xG
	}
	os = b9
	rT = 470
	rU = 0
jJ:
	rV = 0
	j = rV
	k = os
	i = os
	l = rT
	n = rV
	o = rU
	p = rV
	goto b
xG:
	Yw = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < Yw {
		goto jK
	}
	Yx = Yw + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = Yx
	if Yx != 0 {
		goto jK
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
jK:
	f0 = Fn11352(m, dO)
	a = m.M
	if f0 != 0 {
		goto xH
	}
	ni = b9
	nj = 470
	nk = dO
P:
	apw = 0
	fx = apw
	fy = ni
	fz = nj
	fA = nk
	fB = apw
	goto n
xH:
	Yy = m.G1
	Yz = *(*int32)(unsafe.Add(a, uint32(Yy)+uint32(_consts[252])))
	aQy = *(*int32)(unsafe.Add(a, uint32(Yy)+uint32(_consts[37])))
	eA = Fn11349(m, f0, dO, Yz, Yz, aQy)
	a = m.M
	if eA == 0 {
		lT = f0
		lU = b9
		lV = 470
		lW = dO
		goto C
	}
	if dO == b9 {
		goto xI
	}
	aQz = m.G1
	aQA = m.Env.PyDict_SetItemString(m, eA, aQz+96495, b9)
	a = m.M
	if !(0 <= aQA) {
		d0 = f0
		d1 = b9
		d2 = 470
		d3 = dO
		d4 = eA
		goto l
	}
xI:
	YA = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < YA {
		goto jL
	}
	YB = YA + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = YB
	if YB != 0 {
		goto jL
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
jL:
	aQB = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	aQC = m.G16
	YC = m.G1
	YD = *(*int32)(unsafe.Add(a, uint32(YC)+uint32(_consts[253])))
	YE = *(*int32)(unsafe.Add(a, uint32(YC)+uint32(_consts[42])))
	if aQB != aQC {
		goto xJ
	}
	aQD = m.Env.PyDict_SetItem(m, eA, YE, YD)
	a = m.M
	YF = aQD
xK:
	qO = 0
	if qO <= YF {
		goto xL
	}
	c = 0
	d = f0
	e = 471
	f = dO
	g = qO
	h = eA
	goto a
xJ:
	aQE = m.Env.PyObject_SetItem(m, eA, YE, YD)
	a = m.M
	YF = aQE
	goto xK
xL:
	aQF = m.G1
	aQG = *(*int32)(unsafe.Add(a, uint32(aQF)+uint32(_consts[252])))
	jw = Fn11350(m, f0, aQG, dO, eA)
	a = m.M
	if jw == 0 {
		c = 0
		d = f0
		e = 470
		f = dO
		g = qO
		h = eA
		goto a
	}
	aQH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jw)
	a = m.M
	YG = 0
	YH = m.G1
	aQI = *(*int32)(unsafe.Add(a, uint32(YH)+uint32(_consts[1])))
	aQJ = *(*int32)(unsafe.Add(a, uint32(YH)+uint32(_consts[252])))
	aQK = m.Env.PyDict_SetItem(m, aQI, aQJ, jw)
	a = m.M
	if !(YG <= aQK) {
		j = 0
		k = f0
		i = jw
		l = 470
		n = dO
		o = YG
		p = eA
		goto b
	}
	YI = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < YI {
		goto jM
	}
	YJ = YI + -1
	*(*int32)(unsafe.Add(a, uint32(jw))) = YJ
	if YJ != 0 {
		goto jM
	}
	m.Env.X_Py_Dealloc(m, jw)
	a = m.M
jM:
	YK = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < YK {
		goto jN
	}
	YL = YK + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = YL
	if YL != 0 {
		goto jN
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
jN:
	YM = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < YM {
		goto jO
	}
	YN = YM + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = YN
	if YN != 0 {
		goto jO
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
jO:
	YO = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < YO {
		goto jP
	}
	YP = YO + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = YP
	if YP != 0 {
		goto jP
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
jP:
	aQL = m.G1
	aQM = *(*int32)(unsafe.Add(a, uint32(aQL)+uint32(_consts[56])))
	lj = Fn11347(m, aQM)
	a = m.M
	if lj == 0 {
		r = 1
		q = b
		s = 474
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lj
	ca = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ca == 0 {
		cC = 474
		cD = lj
		cE = 0
		goto i
	}
	YQ = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < YQ {
		goto jQ
	}
	YR = YQ + -1
	*(*int32)(unsafe.Add(a, uint32(lj))) = YR
	if YR != 0 {
		goto jQ
	}
	m.Env.X_Py_Dealloc(m, lj)
	a = m.M
jQ:
	YS = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < YS {
		goto xM
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = YS + 1
xM:
	dP = Fn11351(m, ca)
	a = m.M
	if dP == 0 {
		qP = 0
		c = qP
		d = ca
		e = 474
		f = ca
		g = qP
		h = qP
		goto a
	}
	YT = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < YT {
		goto jR
	}
	YU = YT + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = YU
	if YU != 0 {
		goto jR
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
jR:
	fn = Fn11352(m, dP)
	a = m.M
	if fn != 0 {
		goto xN
	}
	YX = 0
xO:
	YY = 0
	c = YY
	d = ca
	e = 474
	f = YX
	g = YY
	h = dP
	goto a
xP:
	if dP == ca {
		goto jS
	}
	YZ = 0
	aQO = m.G1
	aQP = m.Env.PyDict_SetItemString(m, bc, aQO+96495, ca)
	a = m.M
	if YZ <= aQP {
		goto jS
	}
	j = 0
	k = ca
	i = bc
	l = 474
	n = fn
	o = YZ
	p = dP
	goto b
xN:
	YV = m.G1
	YW = *(*int32)(unsafe.Add(a, uint32(YV)+uint32(_consts[254])))
	aQN = *(*int32)(unsafe.Add(a, uint32(YV)+uint32(_consts[37])))
	bc = Fn11349(m, fn, dP, YW, YW, aQN)
	a = m.M
	if bc != 0 {
		goto xP
	}
	YX = fn
	goto xO
jS:
	Y0 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < Y0 {
		goto jT
	}
	Y1 = Y0 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = Y1
	if Y1 != 0 {
		goto jT
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
jT:
	aQQ = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	aQR = m.G16
	Y2 = m.G1
	Y3 = *(*int32)(unsafe.Add(a, uint32(Y2)+uint32(_consts[255])))
	Y4 = *(*int32)(unsafe.Add(a, uint32(Y2)+uint32(_consts[40])))
	if aQQ != aQR {
		goto xQ
	}
	aQS = m.Env.PyDict_SetItem(m, bc, Y4, Y3)
	a = m.M
	Y5 = aQS
xR:
	Y6 = 0
	if Y6 <= Y5 {
		goto xS
	}
	cF = bc
	cG = 475
	cH = fn
	cI = Y6
	cJ = dP
	goto h
xQ:
	aQT = m.Env.PyObject_SetItem(m, bc, Y4, Y3)
	a = m.M
	Y5 = aQT
	goto xR
xS:
	aQU = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	aQV = m.G16
	Y7 = m.G1
	Y8 = *(*int32)(unsafe.Add(a, uint32(Y7)+uint32(_consts[256])))
	Y9 = *(*int32)(unsafe.Add(a, uint32(Y7)+uint32(_consts[42])))
	if aQU != aQV {
		goto xT
	}
	aQW = m.Env.PyDict_SetItem(m, bc, Y9, Y8)
	a = m.M
	Za = aQW
xU:
	qQ = 0
	if qQ <= Za {
		goto xV
	}
	cF = bc
	cG = 476
	cH = fn
	cI = qQ
	cJ = dP
	goto h
xT:
	aQX = m.Env.PyObject_SetItem(m, bc, Y9, Y8)
	a = m.M
	Za = aQX
	goto xU
xV:
	aQY = m.G1
	aQZ = *(*int32)(unsafe.Add(a, uint32(aQY)+uint32(_consts[254])))
	jx = Fn11350(m, fn, aQZ, dP, bc)
	a = m.M
	if jx == 0 {
		cF = bc
		cG = 474
		cH = fn
		cI = qQ
		cJ = dP
		goto h
	}
	aQ0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jx)
	a = m.M
	Zb = m.G1
	aQ1 = *(*int32)(unsafe.Add(a, uint32(Zb)+uint32(_consts[1])))
	aQ2 = *(*int32)(unsafe.Add(a, uint32(Zb)+uint32(_consts[254])))
	aQ3 = m.Env.PyDict_SetItem(m, aQ1, aQ2, jx)
	a = m.M
	if !(0 <= aQ3) {
		d0 = jx
		d1 = bc
		d2 = 474
		d3 = fn
		d4 = dP
		goto l
	}
	Zc = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < Zc {
		goto jU
	}
	Zd = Zc + -1
	*(*int32)(unsafe.Add(a, uint32(jx))) = Zd
	if Zd != 0 {
		goto jU
	}
	m.Env.X_Py_Dealloc(m, jx)
	a = m.M
jU:
	Ze = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < Ze {
		goto jV
	}
	Zf = Ze + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = Zf
	if Zf != 0 {
		goto jV
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
jV:
	Zg = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < Zg {
		goto jW
	}
	Zh = Zg + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = Zh
	if Zh != 0 {
		goto jW
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
jW:
	Zi = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < Zi {
		goto jX
	}
	Zj = Zi + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = Zj
	if Zj != 0 {
		goto jX
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
jX:
	aQ4 = m.G1
	aQ5 = *(*int32)(unsafe.Add(a, uint32(aQ4)+uint32(_consts[56])))
	lk = Fn11347(m, aQ5)
	a = m.M
	if lk == 0 {
		r = 1
		q = b
		s = 479
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lk
	cb = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if cb == 0 {
		ab = b
		ac = 479
		ad = lk
		goto g
	}
	Zk = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < Zk {
		goto jY
	}
	Zl = Zk + -1
	*(*int32)(unsafe.Add(a, uint32(lk))) = Zl
	if Zl != 0 {
		goto jY
	}
	m.Env.X_Py_Dealloc(m, lk)
	a = m.M
jY:
	Zm = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < Zm {
		goto xW
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = Zm + 1
xW:
	c3 = Fn11351(m, cb)
	a = m.M
	if c3 != 0 {
		goto xX
	}
	apu = 479
	rS = cb
	apv = 0
xY:
	t = 0
	u = apu
	v = rS
	w = apv
	x = rS
	goto d
xX:
	Zn = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < Zn {
		goto jZ
	}
	Zo = Zn + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = Zo
	if Zo != 0 {
		goto jZ
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
jZ:
	fo = Fn11352(m, c3)
	a = m.M
	if fo == 0 {
		ni = c3
		nj = 479
		nk = cb
		goto P
	}
	Zp = m.G1
	Zq = *(*int32)(unsafe.Add(a, uint32(Zp)+uint32(_consts[257])))
	aQ6 = *(*int32)(unsafe.Add(a, uint32(Zp)+uint32(_consts[37])))
	bd = Fn11349(m, fo, c3, Zq, Zq, aQ6)
	a = m.M
	if bd == 0 {
		fx = 0
		fy = c3
		fz = 479
		fA = cb
		fB = fo
		goto n
	}
	if c3 == cb {
		goto xZ
	}
	aQ7 = m.G1
	aQ8 = m.Env.PyDict_SetItemString(m, bd, aQ7+96495, cb)
	a = m.M
	if !(0 <= aQ8) {
		d0 = bd
		d1 = c3
		d2 = 479
		d3 = cb
		d4 = fo
		goto l
	}
xZ:
	Zr = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < Zr {
		goto j0
	}
	Zs = Zr + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = Zs
	if Zs != 0 {
		goto j0
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
j0:
	aQ9 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	aRa = m.G16
	Zt = m.G1
	Zu = *(*int32)(unsafe.Add(a, uint32(Zt)+uint32(_consts[258])))
	Zv = *(*int32)(unsafe.Add(a, uint32(Zt)+uint32(_consts[40])))
	if aQ9 != aRa {
		goto x0
	}
	aRb = m.Env.PyDict_SetItem(m, bd, Zv, Zu)
	a = m.M
	Zw = aRb
x1:
	Zx = 0
	if Zx <= Zw {
		goto x2
	}
	h3 = bd
	h4 = c3
	h5 = 480
	h6 = Zx
	h7 = fo
	goto q
x0:
	aRc = m.Env.PyObject_SetItem(m, bd, Zv, Zu)
	a = m.M
	Zw = aRc
	goto x1
x2:
	aRd = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	aRe = m.G16
	Zy = m.G1
	Zz = *(*int32)(unsafe.Add(a, uint32(Zy)+uint32(_consts[259])))
	ZA = *(*int32)(unsafe.Add(a, uint32(Zy)+uint32(_consts[42])))
	if aRd != aRe {
		goto x3
	}
	aRf = m.Env.PyDict_SetItem(m, bd, ZA, Zz)
	a = m.M
	ZB = aRf
x4:
	qR = 0
	if qR <= ZB {
		goto x5
	}
	h3 = bd
	h4 = c3
	h5 = 481
	h6 = qR
	h7 = fo
	goto q
x3:
	aRg = m.Env.PyObject_SetItem(m, bd, ZA, Zz)
	a = m.M
	ZB = aRg
	goto x4
x5:
	aRh = m.G1
	aRi = *(*int32)(unsafe.Add(a, uint32(aRh)+uint32(_consts[257])))
	jy = Fn11350(m, fo, aRi, c3, bd)
	a = m.M
	if jy == 0 {
		iA = bd
		iB = c3
		iC = 479
		iD = qR
		iE = fo
		goto t
	}
	aRj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jy)
	a = m.M
	ZC = m.G1
	aRk = *(*int32)(unsafe.Add(a, uint32(ZC)+uint32(_consts[1])))
	aRl = *(*int32)(unsafe.Add(a, uint32(ZC)+uint32(_consts[257])))
	aRm = m.Env.PyDict_SetItem(m, aRk, aRl, jy)
	a = m.M
	if !(0 <= aRm) {
		ZD = 0
		j = ZD
		k = bd
		i = c3
		l = 479
		n = jy
		o = ZD
		p = fo
		goto b
	}
	ZE = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < ZE {
		goto j1
	}
	ZF = ZE + -1
	*(*int32)(unsafe.Add(a, uint32(jy))) = ZF
	if ZF != 0 {
		goto j1
	}
	m.Env.X_Py_Dealloc(m, jy)
	a = m.M
j1:
	ZG = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ZG {
		goto j2
	}
	ZH = ZG + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ZH
	if ZH != 0 {
		goto j2
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
j2:
	ZI = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < ZI {
		goto j3
	}
	ZJ = ZI + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = ZJ
	if ZJ != 0 {
		goto j3
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
j3:
	ZK = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < ZK {
		goto j4
	}
	ZL = ZK + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = ZL
	if ZL != 0 {
		goto j4
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
j4:
	aRn = m.G1
	aRo = *(*int32)(unsafe.Add(a, uint32(aRn)+uint32(_consts[56])))
	ll = Fn11347(m, aRo)
	a = m.M
	if ll == 0 {
		r = 1
		q = b
		s = 484
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ll
	be = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if be == 0 {
		rW = ll
		rX = 484
		goto jA
	}
	ZM = *(*int32)(unsafe.Add(a, uint32(ll)))
	if 1073741823 < ZM {
		goto j5
	}
	ZN = ZM + -1
	*(*int32)(unsafe.Add(a, uint32(ll))) = ZN
	if ZN != 0 {
		goto j5
	}
	m.Env.X_Py_Dealloc(m, ll)
	a = m.M
j5:
	ZO = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ZO {
		goto x6
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ZO + 1
x6:
	dQ = Fn11351(m, be)
	a = m.M
	if dQ == 0 {
		oo = 0
		j = oo
		k = oo
		i = be
		l = 484
		n = oo
		o = oo
		p = be
		goto b
	}
	ZP = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ZP {
		goto j6
	}
	ZQ = ZP + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ZQ
	if ZQ != 0 {
		goto j6
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
j6:
	f1 = Fn11352(m, dQ)
	a = m.M
	if f1 == 0 {
		qS = 0
		c = qS
		d = dQ
		e = 484
		f = qS
		g = qS
		h = be
		goto a
	}
	ZR = m.G1
	ZS = *(*int32)(unsafe.Add(a, uint32(ZR)+uint32(_consts[260])))
	aRp = *(*int32)(unsafe.Add(a, uint32(ZR)+uint32(_consts[37])))
	eB = Fn11349(m, f1, dQ, ZS, ZS, aRp)
	a = m.M
	if eB == 0 {
		h3 = dQ
		h4 = f1
		h5 = 484
		h6 = 0
		h7 = be
		goto q
	}
	if dQ == be {
		goto x7
	}
	aRq = m.G1
	aRr = m.Env.PyDict_SetItemString(m, eB, aRq+96495, be)
	a = m.M
	if !(0 <= aRr) {
		d0 = dQ
		d1 = f1
		d2 = 484
		d3 = eB
		d4 = be
		goto l
	}
x7:
	ZT = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ZT {
		goto j7
	}
	ZU = ZT + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ZU
	if ZU != 0 {
		goto j7
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
j7:
	aRs = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	aRt = m.G16
	ZV = m.G1
	ZW = *(*int32)(unsafe.Add(a, uint32(ZV)+uint32(_consts[261])))
	ZX = *(*int32)(unsafe.Add(a, uint32(ZV)+uint32(_consts[42])))
	if aRs != aRt {
		goto x8
	}
	aRu = m.Env.PyDict_SetItem(m, eB, ZX, ZW)
	a = m.M
	ZY = aRu
x9:
	qT = 0
	if qT <= ZY {
		goto ya
	}
	j6 = dQ
	j7 = f1
	j8 = 485
	j9 = eB
	ka = qT
	goto u
x8:
	aRv = m.Env.PyObject_SetItem(m, eB, ZX, ZW)
	a = m.M
	ZY = aRv
	goto x9
ya:
	aRw = m.G1
	aRx = *(*int32)(unsafe.Add(a, uint32(aRw)+uint32(_consts[260])))
	jz = Fn11350(m, f1, aRx, dQ, eB)
	a = m.M
	if jz == 0 {
		ow = dQ
		ox = f1
		oy = 484
		oz = eB
		oA = qT
		goto N
	}
	aRy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jz)
	a = m.M
	ZZ = m.G1
	aRz = *(*int32)(unsafe.Add(a, uint32(ZZ)+uint32(_consts[1])))
	aRA = *(*int32)(unsafe.Add(a, uint32(ZZ)+uint32(_consts[260])))
	aRB = m.Env.PyDict_SetItem(m, aRz, aRA, jz)
	a = m.M
	if !(0 <= aRB) {
		d0 = dQ
		d1 = f1
		d2 = 484
		d3 = eB
		d4 = jz
		goto l
	}
	Z0 = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < Z0 {
		goto j8
	}
	Z1 = Z0 + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = Z1
	if Z1 != 0 {
		goto j8
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
j8:
	Z2 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < Z2 {
		goto j9
	}
	Z3 = Z2 + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = Z3
	if Z3 != 0 {
		goto j9
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
j9:
	Z4 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < Z4 {
		goto ka
	}
	Z5 = Z4 + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = Z5
	if Z5 != 0 {
		goto ka
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
ka:
	Z6 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < Z6 {
		goto kb
	}
	Z7 = Z6 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = Z7
	if Z7 != 0 {
		goto kb
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
kb:
	aRC = m.G1
	aRD = *(*int32)(unsafe.Add(a, uint32(aRC)+uint32(_consts[56])))
	lm = Fn11347(m, aRD)
	a = m.M
	if lm == 0 {
		r = 1
		q = b
		s = 488
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lm
	cc = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if cc == 0 {
		op = 0
		c = op
		d = lm
		e = 488
		f = op
		g = op
		h = op
		goto a
	}
	Z8 = *(*int32)(unsafe.Add(a, uint32(lm)))
	if 1073741823 < Z8 {
		goto kc
	}
	Z9 = Z8 + -1
	*(*int32)(unsafe.Add(a, uint32(lm))) = Z9
	if Z9 != 0 {
		goto kc
	}
	m.Env.X_Py_Dealloc(m, lm)
	a = m.M
kc:
	aaa = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aaa {
		goto yb
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = aaa + 1
yb:
	dR = Fn11351(m, cc)
	a = m.M
	if dR == 0 {
		os = cc
		rT = 488
		rU = 0
		goto jJ
	}
	aab = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aab {
		goto kd
	}
	aac = aab + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = aac
	if aac != 0 {
		goto kd
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
kd:
	f2 = Fn11352(m, dR)
	a = m.M
	if f2 == 0 {
		ni = cc
		nj = 488
		nk = dR
		goto P
	}
	aad = m.G1
	aae = *(*int32)(unsafe.Add(a, uint32(aad)+uint32(_consts[262])))
	aRE = *(*int32)(unsafe.Add(a, uint32(aad)+uint32(_consts[37])))
	eC = Fn11349(m, f2, dR, aae, aae, aRE)
	a = m.M
	if eC == 0 {
		lT = f2
		lU = cc
		lV = 488
		lW = dR
		goto C
	}
	if dR == cc {
		goto yc
	}
	aRF = m.G1
	aRG = m.Env.PyDict_SetItemString(m, eC, aRF+96495, cc)
	a = m.M
	if !(0 <= aRG) {
		d0 = f2
		d1 = cc
		d2 = 488
		d3 = dR
		d4 = eC
		goto l
	}
yc:
	aaf = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aaf {
		goto ke
	}
	aag = aaf + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = aag
	if aag != 0 {
		goto ke
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
ke:
	aRH = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	aRI = m.G16
	aah = m.G1
	aai = *(*int32)(unsafe.Add(a, uint32(aah)+uint32(_consts[263])))
	aaj = *(*int32)(unsafe.Add(a, uint32(aah)+uint32(_consts[42])))
	if aRH != aRI {
		goto yd
	}
	aRJ = m.Env.PyDict_SetItem(m, eC, aaj, aai)
	a = m.M
	aak = aRJ
ye:
	qU = 0
	if qU <= aak {
		goto yf
	}
	c = 0
	d = f2
	e = 489
	f = dR
	g = qU
	h = eC
	goto a
yd:
	aRK = m.Env.PyObject_SetItem(m, eC, aaj, aai)
	a = m.M
	aak = aRK
	goto ye
yf:
	aRL = m.G1
	aRM = *(*int32)(unsafe.Add(a, uint32(aRL)+uint32(_consts[262])))
	jA = Fn11350(m, f2, aRM, dR, eC)
	a = m.M
	if jA == 0 {
		c = 0
		d = f2
		e = 488
		f = dR
		g = qU
		h = eC
		goto a
	}
	aRN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jA)
	a = m.M
	aal = 0
	aam = m.G1
	aRO = *(*int32)(unsafe.Add(a, uint32(aam)+uint32(_consts[1])))
	aRP = *(*int32)(unsafe.Add(a, uint32(aam)+uint32(_consts[262])))
	aRQ = m.Env.PyDict_SetItem(m, aRO, aRP, jA)
	a = m.M
	if !(aal <= aRQ) {
		j = 0
		k = f2
		i = jA
		l = 488
		n = dR
		o = aal
		p = eC
		goto b
	}
	aan = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < aan {
		goto kf
	}
	aao = aan + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = aao
	if aao != 0 {
		goto kf
	}
	m.Env.X_Py_Dealloc(m, jA)
	a = m.M
kf:
	aap = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < aap {
		goto kg
	}
	aaq = aap + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = aaq
	if aaq != 0 {
		goto kg
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
kg:
	aar = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < aar {
		goto kh
	}
	aas = aar + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = aas
	if aas != 0 {
		goto kh
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
kh:
	aat = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < aat {
		goto ki
	}
	aau = aat + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = aau
	if aau != 0 {
		goto ki
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
ki:
	aRR = m.G1
	aRS = *(*int32)(unsafe.Add(a, uint32(aRR)+uint32(_consts[55])))
	ln = Fn11347(m, aRS)
	a = m.M
	if ln == 0 {
		r = 1
		q = b
		s = 492
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ln
	cd = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if cd == 0 {
		cC = 492
		cD = ln
		cE = 0
		goto i
	}
	aav = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < aav {
		goto kj
	}
	aaw = aav + -1
	*(*int32)(unsafe.Add(a, uint32(ln))) = aaw
	if aaw != 0 {
		goto kj
	}
	m.Env.X_Py_Dealloc(m, ln)
	a = m.M
kj:
	aax = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aax {
		goto yg
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = aax + 1
yg:
	eD = Fn11351(m, cd)
	a = m.M
	if eD == 0 {
		qV = 0
		c = qV
		d = cd
		e = 492
		f = cd
		g = qV
		h = qV
		goto a
	}
	aay = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aay {
		goto kk
	}
	aaz = aay + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = aaz
	if aaz != 0 {
		goto kk
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
kk:
	f3 = Fn11352(m, eD)
	a = m.M
	if f3 != 0 {
		goto yh
	}
	aaC = 0
yi:
	aaD = 0
	c = aaD
	d = cd
	e = 492
	f = aaC
	g = aaD
	h = eD
	goto a
yj:
	if eD == cd {
		goto kl
	}
	aaE = 0
	aRU = m.G1
	aRV = m.Env.PyDict_SetItemString(m, eE, aRU+96495, cd)
	a = m.M
	if aaE <= aRV {
		goto kl
	}
	j = 0
	k = cd
	i = eE
	l = 492
	n = f3
	o = aaE
	p = eD
	goto b
yh:
	aaA = m.G1
	aaB = *(*int32)(unsafe.Add(a, uint32(aaA)+uint32(_consts[264])))
	aRT = *(*int32)(unsafe.Add(a, uint32(aaA)+uint32(_consts[37])))
	eE = Fn11349(m, f3, eD, aaB, aaB, aRT)
	a = m.M
	if eE != 0 {
		goto yj
	}
	aaC = f3
	goto yi
kl:
	aaF = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aaF {
		goto km
	}
	aaG = aaF + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = aaG
	if aaG != 0 {
		goto km
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
km:
	aRW = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	aRX = m.G16
	aaH = m.G1
	aaI = *(*int32)(unsafe.Add(a, uint32(aaH)+uint32(_consts[265])))
	aaJ = *(*int32)(unsafe.Add(a, uint32(aaH)+uint32(_consts[42])))
	if aRW != aRX {
		goto yk
	}
	aRY = m.Env.PyDict_SetItem(m, eE, aaJ, aaI)
	a = m.M
	aaK = aRY
yl:
	qW = 0
	if qW <= aaK {
		goto ym
	}
	cF = eE
	cG = 493
	cH = f3
	cI = qW
	cJ = eD
	goto h
yk:
	aRZ = m.Env.PyObject_SetItem(m, eE, aaJ, aaI)
	a = m.M
	aaK = aRZ
	goto yl
ym:
	aR0 = m.G1
	aR1 = *(*int32)(unsafe.Add(a, uint32(aR0)+uint32(_consts[264])))
	jB = Fn11350(m, f3, aR1, eD, eE)
	a = m.M
	if jB == 0 {
		cF = eE
		cG = 492
		cH = f3
		cI = qW
		cJ = eD
		goto h
	}
	aR2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jB)
	a = m.M
	aaL = m.G1
	aR3 = *(*int32)(unsafe.Add(a, uint32(aaL)+uint32(_consts[1])))
	aR4 = *(*int32)(unsafe.Add(a, uint32(aaL)+uint32(_consts[264])))
	aR5 = m.Env.PyDict_SetItem(m, aR3, aR4, jB)
	a = m.M
	if !(0 <= aR5) {
		d0 = jB
		d1 = eE
		d2 = 492
		d3 = f3
		d4 = eD
		goto l
	}
	aaM = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < aaM {
		goto kn
	}
	aaN = aaM + -1
	*(*int32)(unsafe.Add(a, uint32(jB))) = aaN
	if aaN != 0 {
		goto kn
	}
	m.Env.X_Py_Dealloc(m, jB)
	a = m.M
kn:
	aaO = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < aaO {
		goto ko
	}
	aaP = aaO + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = aaP
	if aaP != 0 {
		goto ko
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
ko:
	aaQ = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < aaQ {
		goto kp
	}
	aaR = aaQ + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = aaR
	if aaR != 0 {
		goto kp
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
kp:
	aaS = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < aaS {
		goto kq
	}
	aaT = aaS + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = aaT
	if aaT != 0 {
		goto kq
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
kq:
	aR6 = m.G1
	aR7 = *(*int32)(unsafe.Add(a, uint32(aR6)+uint32(_consts[55])))
	lo = Fn11347(m, aR7)
	a = m.M
	if lo == 0 {
		r = 1
		q = b
		s = 496
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lo
	ce = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ce == 0 {
		ab = b
		ac = 496
		ad = lo
		goto g
	}
	aaU = *(*int32)(unsafe.Add(a, uint32(lo)))
	if 1073741823 < aaU {
		goto kr
	}
	aaV = aaU + -1
	*(*int32)(unsafe.Add(a, uint32(lo))) = aaV
	if aaV != 0 {
		goto kr
	}
	m.Env.X_Py_Dealloc(m, lo)
	a = m.M
kr:
	aaW = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aaW {
		goto yn
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = aaW + 1
yn:
	dS = Fn11351(m, ce)
	a = m.M
	if dS == 0 {
		apu = 496
		rS = ce
		apv = 0
		goto xY
	}
	aaX = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aaX {
		goto ks
	}
	aaY = aaX + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = aaY
	if aaY != 0 {
		goto ks
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
ks:
	f4 = Fn11352(m, dS)
	a = m.M
	if f4 == 0 {
		ni = dS
		nj = 496
		nk = ce
		goto P
	}
	aaZ = m.G1
	aa0 = *(*int32)(unsafe.Add(a, uint32(aaZ)+uint32(_consts[266])))
	aR8 = *(*int32)(unsafe.Add(a, uint32(aaZ)+uint32(_consts[37])))
	eF = Fn11349(m, f4, dS, aa0, aa0, aR8)
	a = m.M
	if eF == 0 {
		fx = 0
		fy = dS
		fz = 496
		fA = ce
		fB = f4
		goto n
	}
	if dS == ce {
		goto yo
	}
	aR9 = m.G1
	aSa = m.Env.PyDict_SetItemString(m, eF, aR9+96495, ce)
	a = m.M
	if !(0 <= aSa) {
		d0 = eF
		d1 = dS
		d2 = 496
		d3 = ce
		d4 = f4
		goto l
	}
yo:
	aa1 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aa1 {
		goto kt
	}
	aa2 = aa1 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = aa2
	if aa2 != 0 {
		goto kt
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
kt:
	aSb = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	aSc = m.G16
	aa3 = m.G1
	aa4 = *(*int32)(unsafe.Add(a, uint32(aa3)+uint32(_consts[267])))
	aa5 = *(*int32)(unsafe.Add(a, uint32(aa3)+uint32(_consts[42])))
	if aSb != aSc {
		goto yp
	}
	aSd = m.Env.PyDict_SetItem(m, eF, aa5, aa4)
	a = m.M
	aa6 = aSd
yq:
	qX = 0
	if qX <= aa6 {
		goto yr
	}
	h3 = eF
	h4 = dS
	h5 = 497
	h6 = qX
	h7 = f4
	goto q
yp:
	aSe = m.Env.PyObject_SetItem(m, eF, aa5, aa4)
	a = m.M
	aa6 = aSe
	goto yq
yr:
	aSf = m.G1
	aSg = *(*int32)(unsafe.Add(a, uint32(aSf)+uint32(_consts[266])))
	jC = Fn11350(m, f4, aSg, dS, eF)
	a = m.M
	if jC == 0 {
		iA = eF
		iB = dS
		iC = 496
		iD = qX
		iE = f4
		goto t
	}
	aSh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jC)
	a = m.M
	aa7 = m.G1
	aSi = *(*int32)(unsafe.Add(a, uint32(aa7)+uint32(_consts[1])))
	aSj = *(*int32)(unsafe.Add(a, uint32(aa7)+uint32(_consts[266])))
	aSk = m.Env.PyDict_SetItem(m, aSi, aSj, jC)
	a = m.M
	if !(0 <= aSk) {
		aa8 = 0
		j = aa8
		k = eF
		i = dS
		l = 496
		n = jC
		o = aa8
		p = f4
		goto b
	}
	aa9 = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < aa9 {
		goto ku
	}
	aba = aa9 + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = aba
	if aba != 0 {
		goto ku
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
ku:
	abb = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < abb {
		goto kv
	}
	abc = abb + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = abc
	if abc != 0 {
		goto kv
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
kv:
	abd = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < abd {
		goto kw
	}
	abe = abd + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = abe
	if abe != 0 {
		goto kw
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
kw:
	abf = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < abf {
		goto kx
	}
	abg = abf + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = abg
	if abg != 0 {
		goto kx
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
kx:
	aSl = m.G1
	aSm = *(*int32)(unsafe.Add(a, uint32(aSl)+uint32(_consts[56])))
	lp = Fn11347(m, aSm)
	a = m.M
	if lp == 0 {
		r = 1
		q = b
		s = 500
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lp
	bf = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bf == 0 {
		rW = lp
		rX = 500
		goto jA
	}
	abh = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < abh {
		goto ky
	}
	abi = abh + -1
	*(*int32)(unsafe.Add(a, uint32(lp))) = abi
	if abi != 0 {
		goto ky
	}
	m.Env.X_Py_Dealloc(m, lp)
	a = m.M
ky:
	abj = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < abj {
		goto ys
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = abj + 1
ys:
	bg = Fn11351(m, bf)
	a = m.M
	if bg == 0 {
		oq = 0
		j = oq
		k = oq
		i = bf
		l = 500
		n = oq
		o = oq
		p = bf
		goto b
	}
	abk = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < abk {
		goto kz
	}
	abl = abk + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = abl
	if abl != 0 {
		goto kz
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
kz:
	dT = Fn11352(m, bg)
	a = m.M
	if dT == 0 {
		qY = 0
		c = qY
		d = bg
		e = 500
		f = qY
		g = qY
		h = bf
		goto a
	}
	abm = m.G1
	abn = *(*int32)(unsafe.Add(a, uint32(abm)+uint32(_consts[268])))
	aSn = *(*int32)(unsafe.Add(a, uint32(abm)+uint32(_consts[37])))
	W = Fn11349(m, dT, bg, abn, abn, aSn)
	a = m.M
	if W == 0 {
		h3 = bg
		h4 = dT
		h5 = 500
		h6 = 0
		h7 = bf
		goto q
	}
	if bg == bf {
		goto yt
	}
	aSo = m.G1
	aSp = m.Env.PyDict_SetItemString(m, W, aSo+96495, bf)
	a = m.M
	if !(0 <= aSp) {
		d0 = bg
		d1 = dT
		d2 = 500
		d3 = W
		d4 = bf
		goto l
	}
yt:
	abo = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < abo {
		goto kA
	}
	abp = abo + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = abp
	if abp != 0 {
		goto kA
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
kA:
	g8 = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g8 == 0 {
		lT = bg
		lU = dT
		lV = 500
		lW = W
		goto C
	}
	aSq = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aSr = m.G16
	abq = m.G1
	abr = *(*int32)(unsafe.Add(a, uint32(abq)+uint32(_consts[269])))
	abs = *(*int32)(unsafe.Add(a, uint32(abq)+uint32(_consts[40])))
	if aSq != aSr {
		goto yu
	}
	aSs = m.Env.PyDict_SetItem(m, W, abs, abr)
	a = m.M
	abt = aSs
yv:
	abu = 0
	if abu <= abt {
		goto yw
	}
	rQ = 501
	rR = abu
kB:
	j = 0
	k = bg
	i = dT
	l = rQ
	n = W
	o = rR
	p = g8
	goto b
yu:
	aSt = m.Env.PyObject_SetItem(m, W, abs, abr)
	a = m.M
	abt = aSt
	goto yv
yw:
	aSu = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aSv = m.G16
	abv = m.G1
	abw = *(*int32)(unsafe.Add(a, uint32(abv)+uint32(_consts[270])))
	abx = *(*int32)(unsafe.Add(a, uint32(abv)+uint32(_consts[42])))
	if aSu != aSv {
		goto yx
	}
	aSw = m.Env.PyDict_SetItem(m, W, abx, abw)
	a = m.M
	aby = aSw
yy:
	qZ = 0
	if qZ <= aby {
		goto yz
	}
	rQ = 502
	rR = qZ
	goto kB
yx:
	aSx = m.Env.PyObject_SetItem(m, W, abx, abw)
	a = m.M
	aby = aSx
	goto yy
yz:
	hR = m.Env.PyDict_New(m)
	a = m.M
	if hR == 0 {
		j = 0
		k = bg
		i = dT
		l = 504
		n = W
		o = qZ
		p = g8
		goto b
	}
	abz = m.G1
	aSy = *(*int32)(unsafe.Add(a, uint32(abz)+uint32(_consts[271])))
	aSz = *(*int32)(unsafe.Add(a, uint32(abz)+uint32(_consts[152])))
	aSA = m.Env.PyDict_SetItem(m, hR, aSy, aSz)
	a = m.M
	if aSA < 0 {
		goto aQ
	}
	abA = m.G1
	aSB = *(*int32)(unsafe.Add(a, uint32(abA)+uint32(_consts[34])))
	aSC = *(*int32)(unsafe.Add(a, uint32(abA)+uint32(_consts[44])))
	aSD = m.Env.PyDict_SetItem(m, hR, aSB, aSC)
	a = m.M
	if aSD < 0 {
		goto aQ
	}
	na = m.G1
	aSE = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[272])))
	aSF = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[37])))
	aSG = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[1])))
	aSH = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[273])))
	g9 = Fn11348(m, na+934240, aSE, aSF, aSG, aSH)
	a = m.M
	if g9 == 0 {
		goto aQ
	}
	aSI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g9)
	a = m.M
	aSJ = m.Env.PyList_Append(m, g8, g9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g9)+76)) = hR
	nb = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < nb {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(hR))) = nb + 1
	if nb == 1073741823 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(hR))) = nb
	if nb != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
aR:
	aSK = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aSL = m.G16
	aSM = m.G1
	abB = *(*int32)(unsafe.Add(a, uint32(aSM)+uint32(_consts[47])))
	if aSK != aSL {
		goto yA
	}
	aSN = m.Env.PyDict_SetItem(m, W, abB, g9)
	a = m.M
	abC = aSN
yB:
	if 0 <= abC {
		goto yC
	}
	j = g9
	k = bg
	i = dT
	l = 504
	n = W
	o = 0
	p = g8
	goto b
aQ:
	j = 0
	k = bg
	i = dT
	l = 504
	n = W
	o = hR
	p = g8
	goto b
yA:
	aSO = m.Env.PyObject_SetItem(m, W, abB, g9)
	a = m.M
	abC = aSO
	goto yB
yC:
	abD = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < abD {
		goto kC
	}
	abE = abD + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = abE
	if abE != 0 {
		goto kC
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
kC:
	aSP = m.G1
	aSQ = *(*int32)(unsafe.Add(a, uint32(aSP)+uint32(_consts[268])))
	iw = Fn11350(m, dT, aSQ, bg, W)
	a = m.M
	if iw == 0 {
		rQ = 500
		rR = 0
		goto kB
	}
	aSR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iw)
	a = m.M
	Fn11353(m, g8, iw)
	a = m.M
	abF = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < abF {
		goto kD
	}
	abG = abF + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = abG
	if abG != 0 {
		goto kD
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
kD:
	abH = m.G1
	aSS = *(*int32)(unsafe.Add(a, uint32(abH)+uint32(_consts[1])))
	aST = *(*int32)(unsafe.Add(a, uint32(abH)+uint32(_consts[268])))
	aSU = m.Env.PyDict_SetItem(m, aSS, aST, iw)
	a = m.M
	if !(0 <= aSU) {
		abI = 0
		j = iw
		k = bg
		i = dT
		l = 500
		n = W
		o = abI
		p = abI
		goto b
	}
	abJ = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < abJ {
		goto kE
	}
	abK = abJ + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = abK
	if abK != 0 {
		goto kE
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
kE:
	abL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < abL {
		goto kF
	}
	abM = abL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = abM
	if abM != 0 {
		goto kF
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
kF:
	abN = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < abN {
		goto kG
	}
	abO = abN + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = abO
	if abO != 0 {
		goto kG
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
kG:
	abP = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < abP {
		goto kH
	}
	abQ = abP + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = abQ
	if abQ != 0 {
		goto kH
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
kH:
	aSV = m.G1
	aSW = *(*int32)(unsafe.Add(a, uint32(aSV)+uint32(_consts[55])))
	lq = Fn11347(m, aSW)
	a = m.M
	if lq == 0 {
		r = 1
		q = b
		s = 508
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lq
	cf = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if cf != 0 {
		goto yD
	}
	q0 = 0
	apq = q0
	apr = lq
	aps = q0
	apt = q0
yE:
	c = apq
	d = apr
	e = 508
	f = aps
	g = apt
	h = 0
	goto a
yD:
	abR = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < abR {
		goto kI
	}
	abS = abR + -1
	*(*int32)(unsafe.Add(a, uint32(lq))) = abS
	if abS != 0 {
		goto kI
	}
	m.Env.X_Py_Dealloc(m, lq)
	a = m.M
kI:
	abT = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < abT {
		goto yF
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = abT + 1
yF:
	cg = Fn11351(m, cf)
	a = m.M
	if cg == 0 {
		os = cf
		rT = 508
		rU = 0
		goto jJ
	}
	abU = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < abU {
		goto kJ
	}
	abV = abU + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = abV
	if abV != 0 {
		goto kJ
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
kJ:
	eG = Fn11352(m, cg)
	a = m.M
	if eG == 0 {
		ni = cf
		nj = 508
		nk = cg
		goto P
	}
	abW = m.G1
	abX = *(*int32)(unsafe.Add(a, uint32(abW)+uint32(_consts[274])))
	aSX = *(*int32)(unsafe.Add(a, uint32(abW)+uint32(_consts[37])))
	Z = Fn11349(m, eG, cg, abX, abX, aSX)
	a = m.M
	if Z == 0 {
		lT = eG
		lU = cf
		lV = 508
		lW = cg
		goto C
	}
	if cg == cf {
		goto yG
	}
	aSY = m.G1
	aSZ = m.Env.PyDict_SetItemString(m, Z, aSY+96495, cf)
	a = m.M
	if !(0 <= aSZ) {
		abY = 0
		j = Z
		k = eG
		i = cf
		l = 508
		n = cg
		o = abY
		p = abY
		goto b
	}
yG:
	abZ = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < abZ {
		goto kK
	}
	ab0 = abZ + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = ab0
	if ab0 != 0 {
		goto kK
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
kK:
	q1 = 0
	ha = m.Env.PyList_New(m, q1)
	a = m.M
	if ha == q1 {
		app = q1
		goto kL
	}
	aS0 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aS1 = m.G16
	ab1 = m.G1
	ab2 = *(*int32)(unsafe.Add(a, uint32(ab1)+uint32(_consts[275])))
	ab3 = *(*int32)(unsafe.Add(a, uint32(ab1)+uint32(_consts[40])))
	if aS0 != aS1 {
		goto yH
	}
	aS2 = m.Env.PyDict_SetItem(m, Z, ab3, ab2)
	a = m.M
	ab4 = aS2
yI:
	ab5 = 0
	if ab5 <= ab4 {
		goto yJ
	}
	rO = 509
	rP = ab5
kM:
	j = Z
	k = eG
	i = ha
	l = rO
	n = cg
	o = rP
	p = 0
	goto b
kL:
	apq = Z
	apr = eG
	aps = cg
	apt = app
	goto yE
yH:
	aS3 = m.Env.PyObject_SetItem(m, Z, ab3, ab2)
	a = m.M
	ab4 = aS3
	goto yI
yJ:
	aS4 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aS5 = m.G16
	ab6 = m.G1
	ab7 = *(*int32)(unsafe.Add(a, uint32(ab6)+uint32(_consts[276])))
	ab8 = *(*int32)(unsafe.Add(a, uint32(ab6)+uint32(_consts[42])))
	if aS4 != aS5 {
		goto yK
	}
	aS6 = m.Env.PyDict_SetItem(m, Z, ab8, ab7)
	a = m.M
	ab9 = aS6
yL:
	q2 = 0
	if q2 <= ab9 {
		goto yM
	}
	rO = 510
	rP = q2
	goto kM
yK:
	aS7 = m.Env.PyObject_SetItem(m, Z, ab8, ab7)
	a = m.M
	ab9 = aS7
	goto yL
yM:
	hS = m.Env.PyDict_New(m)
	a = m.M
	if hS == 0 {
		j = Z
		k = eG
		i = ha
		l = 512
		n = cg
		o = q2
		p = 0
		goto b
	}
	aca = m.G1
	aS8 = *(*int32)(unsafe.Add(a, uint32(aca)+uint32(_consts[277])))
	aS9 = *(*int32)(unsafe.Add(a, uint32(aca)+uint32(_consts[278])))
	aTa = m.Env.PyDict_SetItem(m, hS, aS8, aS9)
	a = m.M
	if aTa < 0 {
		goto aS
	}
	acb = m.G1
	aTb = *(*int32)(unsafe.Add(a, uint32(acb)+uint32(_consts[34])))
	aTc = *(*int32)(unsafe.Add(a, uint32(acb)+uint32(_consts[44])))
	aTd = m.Env.PyDict_SetItem(m, hS, aTb, aTc)
	a = m.M
	if aTd < 0 {
		goto aS
	}
	nc = m.G1
	aTe = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[279])))
	aTf = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[37])))
	aTg = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[1])))
	aTh = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[280])))
	hb = Fn11348(m, nc+934256, aTe, aTf, aTg, aTh)
	a = m.M
	if hb == 0 {
		goto aS
	}
	aTi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hb)
	a = m.M
	aTj = m.Env.PyList_Append(m, ha, hb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hb)+76)) = hS
	nd = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < nd {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(hS))) = nd + 1
	if nd == 1073741823 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(hS))) = nd
	if nd != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
aT:
	aTk = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aTl = m.G16
	aTm = m.G1
	acc = *(*int32)(unsafe.Add(a, uint32(aTm)+uint32(_consts[47])))
	if aTk != aTl {
		goto yN
	}
	aTn = m.Env.PyDict_SetItem(m, Z, acc, hb)
	a = m.M
	acd = aTn
yO:
	if 0 <= acd {
		goto yP
	}
	j = Z
	k = eG
	i = ha
	l = 512
	n = cg
	o = hb
	p = 0
	goto b
aS:
	j = Z
	k = eG
	i = ha
	l = 512
	n = cg
	o = 0
	p = hS
	goto b
yN:
	aTo = m.Env.PyObject_SetItem(m, Z, acc, hb)
	a = m.M
	acd = aTo
	goto yO
yP:
	ace = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < ace {
		goto kN
	}
	acf = ace + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = acf
	if acf != 0 {
		goto kN
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
kN:
	aTp = m.G1
	aTq = *(*int32)(unsafe.Add(a, uint32(aTp)+uint32(_consts[274])))
	ix = Fn11350(m, eG, aTq, cg, Z)
	a = m.M
	if ix == 0 {
		rO = 508
		rP = 0
		goto kM
	}
	aTr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ix)
	a = m.M
	Fn11353(m, ha, ix)
	a = m.M
	acg = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < acg {
		goto kO
	}
	ach = acg + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = ach
	if ach != 0 {
		goto kO
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
kO:
	aci = m.G1
	aTs = *(*int32)(unsafe.Add(a, uint32(aci)+uint32(_consts[1])))
	aTt = *(*int32)(unsafe.Add(a, uint32(aci)+uint32(_consts[274])))
	aTu = m.Env.PyDict_SetItem(m, aTs, aTt, ix)
	a = m.M
	if aTu < 0 {
		app = ix
		goto kL
	}
	acj = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < acj {
		goto kP
	}
	ack = acj + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = ack
	if ack != 0 {
		goto kP
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
kP:
	acl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < acl {
		goto kQ
	}
	acm = acl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = acm
	if acm != 0 {
		goto kQ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
kQ:
	acn = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < acn {
		goto kR
	}
	aco = acn + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = aco
	if aco != 0 {
		goto kR
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
kR:
	acp = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < acp {
		goto kS
	}
	acq = acp + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = acq
	if acq != 0 {
		goto kS
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
kS:
	aTv = m.G1
	aTw = *(*int32)(unsafe.Add(a, uint32(aTv)+uint32(_consts[55])))
	lr = Fn11347(m, aTw)
	a = m.M
	if lr == 0 {
		r = 1
		q = b
		s = 516
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lr
	c4 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if c4 == 0 {
		cC = 516
		cD = lr
		cE = 0
		goto i
	}
	acr = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < acr {
		goto kT
	}
	acs = acr + -1
	*(*int32)(unsafe.Add(a, uint32(lr))) = acs
	if acs != 0 {
		goto kT
	}
	m.Env.X_Py_Dealloc(m, lr)
	a = m.M
kT:
	act = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < act {
		goto yQ
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = act + 1
yQ:
	f5 = Fn11351(m, c4)
	a = m.M
	if f5 != 0 {
		goto yR
	}
	acu = 0
	acL = acu
	acM = c4
	acN = c4
	acO = acu
yS:
	c = acL
	d = acM
	e = 516
	f = acN
	g = acO
	h = 0
	goto a
aU:
	t = f5
	u = rN
	v = hc
	w = c5
	x = 0
	goto d
yT:
	acP = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < acP {
		goto kU
	}
	acQ = acP + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = acQ
	if acQ != 0 {
		goto kU
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
kU:
	acR = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < acR {
		goto kV
	}
	acS = acR + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = acS
	if acS != 0 {
		goto kV
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
kV:
	acT = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < acT {
		goto kW
	}
	acU = acT + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = acU
	if acU != 0 {
		goto kW
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
kW:
	acV = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < acV {
		goto kX
	}
	acW = acV + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = acW
	if acW != 0 {
		goto kX
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
kX:
	aTO = m.G1
	aTP = *(*int32)(unsafe.Add(a, uint32(aTO)+uint32(_consts[55])))
	ls = Fn11347(m, aTP)
	a = m.M
	if ls != 0 {
		goto yU
	}
	r = 1
	q = b
	s = 521
	goto c
yR:
	acv = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < acv {
		goto kY
	}
	acw = acv + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = acw
	if acw != 0 {
		goto kY
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
kY:
	hc = Fn11352(m, f5)
	a = m.M
	if hc != 0 {
		goto yV
	}
	acx = 0
	q3 = acx
	q4 = acx
kZ:
	c = f5
	d = c4
	e = 516
	f = q3
	g = q4
	h = 0
	goto a
k0:
	acA = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < acA {
		goto k1
	}
	acB = acA + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = acB
	if acB != 0 {
		goto k1
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
k1:
	aTA = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	aTB = m.G16
	acC = m.G1
	acD = *(*int32)(unsafe.Add(a, uint32(acC)+uint32(_consts[281])))
	acE = *(*int32)(unsafe.Add(a, uint32(acC)+uint32(_consts[40])))
	if aTA != aTB {
		goto yW
	}
	aTC = m.Env.PyDict_SetItem(m, c5, acE, acD)
	a = m.M
	acF = aTC
yX:
	if 0 <= acF {
		goto yY
	}
	rN = 517
	goto aU
yV:
	acy = m.G1
	acz = *(*int32)(unsafe.Add(a, uint32(acy)+uint32(_consts[282])))
	aTx = *(*int32)(unsafe.Add(a, uint32(acy)+uint32(_consts[37])))
	c5 = Fn11349(m, hc, f5, acz, acz, aTx)
	a = m.M
	if c5 == 0 {
		q3 = hc
		q4 = 0
		goto kZ
	}
	if f5 == c4 {
		goto k0
	}
	aTy = m.G1
	aTz = m.Env.PyDict_SetItemString(m, c5, aTy+96495, c4)
	a = m.M
	if 0 <= aTz {
		goto k0
	}
	q3 = hc
	q4 = c5
	goto kZ
yW:
	aTD = m.Env.PyObject_SetItem(m, c5, acE, acD)
	a = m.M
	acF = aTD
	goto yX
yY:
	aTE = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	aTF = m.G16
	acG = m.G1
	acH = *(*int32)(unsafe.Add(a, uint32(acG)+uint32(_consts[283])))
	acI = *(*int32)(unsafe.Add(a, uint32(acG)+uint32(_consts[42])))
	if aTE != aTF {
		goto yZ
	}
	aTG = m.Env.PyDict_SetItem(m, c5, acI, acH)
	a = m.M
	acJ = aTG
y0:
	if 0 <= acJ {
		goto y1
	}
	rN = 518
	goto aU
yZ:
	aTH = m.Env.PyObject_SetItem(m, c5, acI, acH)
	a = m.M
	acJ = aTH
	goto y0
y1:
	aTI = m.G1
	aTJ = *(*int32)(unsafe.Add(a, uint32(aTI)+uint32(_consts[282])))
	jD = Fn11350(m, hc, aTJ, f5, c5)
	a = m.M
	if jD == 0 {
		rN = 516
		goto aU
	}
	aTK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jD)
	a = m.M
	acK = m.G1
	aTL = *(*int32)(unsafe.Add(a, uint32(acK)+uint32(_consts[1])))
	aTM = *(*int32)(unsafe.Add(a, uint32(acK)+uint32(_consts[282])))
	aTN = m.Env.PyDict_SetItem(m, aTL, aTM, jD)
	a = m.M
	if 0 <= aTN {
		goto yT
	}
	acL = f5
	acM = jD
	acN = hc
	acO = c5
	goto yS
yU:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ls
	ch = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ch == 0 {
		E = ls
		F = b
		G = 521
		H = 0
		goto f
	}
	acX = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < acX {
		goto k2
	}
	acY = acX + -1
	*(*int32)(unsafe.Add(a, uint32(ls))) = acY
	if acY != 0 {
		goto k2
	}
	m.Env.X_Py_Dealloc(m, ls)
	a = m.M
k2:
	acZ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < acZ {
		goto y2
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = acZ + 1
y2:
	am = Fn11351(m, ch)
	a = m.M
	if am == 0 {
		apA = 521
		r4 = ch
		apB = 0
		goto wX
	}
	ac0 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ac0 {
		goto k3
	}
	ac1 = ac0 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ac1
	if ac1 != 0 {
		goto k3
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
k3:
	ci = Fn11352(m, am)
	a = m.M
	if ci == 0 {
		cC = 521
		cD = ch
		cE = am
		goto i
	}
	ac2 = m.G1
	ac3 = *(*int32)(unsafe.Add(a, uint32(ac2)+uint32(_consts[284])))
	aTQ = *(*int32)(unsafe.Add(a, uint32(ac2)+uint32(_consts[37])))
	Q = Fn11349(m, ci, am, ac3, ac3, aTQ)
	a = m.M
	if Q == 0 {
		t = ci
		u = 521
		v = ch
		w = am
		x = 0
		goto d
	}
	if am == ch {
		goto y3
	}
	aTR = m.G1
	aTS = m.Env.PyDict_SetItemString(m, Q, aTR+96495, ch)
	a = m.M
	if aTS < 0 {
		apo = ch
		goto k4
	}
y3:
	ac4 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ac4 {
		goto k5
	}
	ac5 = ac4 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ac5
	if ac5 != 0 {
		goto k5
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
k5:
	eH = m.Env.PyList_New(m, int32(0))
	a = m.M
	if eH != 0 {
		goto y4
	}
	ac6 = 0
	c = ci
	d = Q
	e = 521
	f = ac6
	g = am
	h = ac6
	goto a
k4:
	c = ci
	d = Q
	e = 521
	f = apo
	g = am
	h = 0
	goto a
y4:
	aTT = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aTU = m.G16
	ac7 = m.G1
	ac8 = *(*int32)(unsafe.Add(a, uint32(ac7)+uint32(_consts[285])))
	ac9 = *(*int32)(unsafe.Add(a, uint32(ac7)+uint32(_consts[40])))
	if aTT != aTU {
		goto y5
	}
	aTV = m.Env.PyDict_SetItem(m, Q, ac9, ac8)
	a = m.M
	ada = aTV
y6:
	if 0 <= ada {
		goto y7
	}
	c = ci
	d = Q
	e = 522
	f = eH
	g = am
	h = 0
	goto a
y5:
	aTW = m.Env.PyObject_SetItem(m, Q, ac9, ac8)
	a = m.M
	ada = aTW
	goto y6
y7:
	aTX = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aTY = m.G16
	adb = m.G1
	adc = *(*int32)(unsafe.Add(a, uint32(adb)+uint32(_consts[286])))
	add = *(*int32)(unsafe.Add(a, uint32(adb)+uint32(_consts[42])))
	if aTX != aTY {
		goto y8
	}
	aTZ = m.Env.PyDict_SetItem(m, Q, add, adc)
	a = m.M
	ade = aTZ
y9:
	if 0 <= ade {
		goto za
	}
	c = ci
	d = Q
	e = 523
	f = eH
	g = am
	h = 0
	goto a
y8:
	aT0 = m.Env.PyObject_SetItem(m, Q, add, adc)
	a = m.M
	ade = aT0
	goto y9
za:
	hd = m.Env.PyDict_New(m)
	a = m.M
	if hd == 0 {
		c = ci
		d = Q
		e = 525
		f = eH
		g = am
		h = 0
		goto a
	}
	adf = m.G1
	aT1 = *(*int32)(unsafe.Add(a, uint32(adf)+uint32(_consts[287])))
	aT2 = *(*int32)(unsafe.Add(a, uint32(adf)+uint32(_consts[278])))
	aT3 = m.Env.PyDict_SetItem(m, hd, aT1, aT2)
	a = m.M
	if aT3 < 0 {
		goto k6
	}
	adg = m.G1
	aT4 = *(*int32)(unsafe.Add(a, uint32(adg)+uint32(_consts[34])))
	aT5 = *(*int32)(unsafe.Add(a, uint32(adg)+uint32(_consts[44])))
	aT6 = m.Env.PyDict_SetItem(m, hd, aT4, aT5)
	a = m.M
	if aT6 < 0 {
		goto k6
	}
	ne = m.G1
	aT7 = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[288])))
	aT8 = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[37])))
	aT9 = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[1])))
	aUa = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[289])))
	he = Fn11348(m, ne+934272, aT7, aT8, aT9, aUa)
	a = m.M
	if he != 0 {
		goto zb
	}
	j = ci
	k = Q
	i = hd
	l = 525
	n = eH
	o = am
	p = 0
	goto b
k6:
	j = ci
	k = Q
	i = hd
	l = 525
	n = eH
	o = am
	p = 0
	goto b
zb:
	aUb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, he)
	a = m.M
	aUc = m.Env.PyList_Append(m, eH, he)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(he)+76)) = hd
	nf = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < nf {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(hd))) = nf + 1
	if nf == 1073741823 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(hd))) = nf
	if nf != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
aV:
	aUd = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aUe = m.G16
	aUf = m.G1
	adh = *(*int32)(unsafe.Add(a, uint32(aUf)+uint32(_consts[47])))
	if aUd != aUe {
		goto zc
	}
	aUg = m.Env.PyDict_SetItem(m, Q, adh, he)
	a = m.M
	adi = aUg
zd:
	if 0 <= adi {
		goto ze
	}
	c = ci
	d = Q
	e = 525
	f = eH
	g = am
	h = he
	goto a
zc:
	aUh = m.Env.PyObject_SetItem(m, Q, adh, he)
	a = m.M
	adi = aUh
	goto zd
ze:
	adj = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < adj {
		goto k7
	}
	adk = adj + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = adk
	if adk != 0 {
		goto k7
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
k7:
	aUi = m.G1
	aUj = *(*int32)(unsafe.Add(a, uint32(aUi)+uint32(_consts[284])))
	iy = Fn11350(m, ci, aUj, am, Q)
	a = m.M
	if iy == 0 {
		apo = eH
		goto k4
	}
	aUk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iy)
	a = m.M
	Fn11353(m, eH, iy)
	a = m.M
	adl = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < adl {
		goto k8
	}
	adm = adl + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = adm
	if adm != 0 {
		goto k8
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
k8:
	adn = m.G1
	aUl = *(*int32)(unsafe.Add(a, uint32(adn)+uint32(_consts[1])))
	aUm = *(*int32)(unsafe.Add(a, uint32(adn)+uint32(_consts[284])))
	aUn = m.Env.PyDict_SetItem(m, aUl, aUm, iy)
	a = m.M
	if !(0 <= aUn) {
		c = ci
		d = Q
		e = 521
		f = 0
		g = am
		h = iy
		goto a
	}
	ado = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < ado {
		goto k9
	}
	adp = ado + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = adp
	if adp != 0 {
		goto k9
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
k9:
	adq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < adq {
		goto la
	}
	adr = adq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = adr
	if adr != 0 {
		goto la
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
la:
	ads = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ads {
		goto lb
	}
	adt = ads + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = adt
	if adt != 0 {
		goto lb
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
lb:
	adu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < adu {
		goto lc
	}
	adv = adu + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = adv
	if adv != 0 {
		goto lc
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
lc:
	aUo = m.G1
	aUp = *(*int32)(unsafe.Add(a, uint32(aUo)+uint32(_consts[56])))
	lt = Fn11347(m, aUp)
	a = m.M
	if lt == 0 {
		r = 1
		q = b
		s = 529
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lt
	cj = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if cj != 0 {
		goto zf
	}
	apm = 0
	apn = lt
zg:
	y = apm
	z = b
	A = 529
	B = apn
	C = 0
	goto e
zf:
	adw = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < adw {
		goto ld
	}
	adx = adw + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = adx
	if adx != 0 {
		goto ld
	}
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
ld:
	ady = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ady {
		goto zh
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ady + 1
zh:
	f6 = Fn11351(m, cj)
	a = m.M
	if f6 == 0 {
		apm = cj
		apn = cj
		goto zg
	}
	adz = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < adz {
		goto le
	}
	adA = adz + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = adA
	if adA != 0 {
		goto le
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
le:
	hT = Fn11352(m, f6)
	a = m.M
	if hT != 0 {
		goto zi
	}
	adB = 0
	adE = adB
	adF = adB
zj:
	c = cj
	d = f6
	e = 529
	f = adE
	g = adF
	h = 0
	goto a
zk:
	if f6 == cj {
		goto lf
	}
	aUr = m.G1
	aUs = m.Env.PyDict_SetItemString(m, f7, aUr+96495, cj)
	a = m.M
	if 0 <= aUs {
		goto lf
	}
	rL = cj
	rM = 0
lg:
	c = rL
	d = f6
	e = 529
	f = rM
	g = hT
	h = f7
	goto a
zi:
	adC = m.G1
	adD = *(*int32)(unsafe.Add(a, uint32(adC)+uint32(_consts[290])))
	aUq = *(*int32)(unsafe.Add(a, uint32(adC)+uint32(_consts[37])))
	f7 = Fn11349(m, hT, f6, adD, adD, aUq)
	a = m.M
	if f7 != 0 {
		goto zk
	}
	adE = 0
	adF = hT
	goto zj
lf:
	adG = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < adG {
		goto lh
	}
	adH = adG + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = adH
	if adH != 0 {
		goto lh
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
lh:
	aUt = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	aUu = m.G16
	adI = m.G1
	adJ = *(*int32)(unsafe.Add(a, uint32(adI)+uint32(_consts[291])))
	adK = *(*int32)(unsafe.Add(a, uint32(adI)+uint32(_consts[42])))
	if aUt != aUu {
		goto zl
	}
	aUv = m.Env.PyDict_SetItem(m, f7, adK, adJ)
	a = m.M
	adL = aUv
zm:
	q5 = 0
	if q5 <= adL {
		goto zn
	}
	c = 0
	d = f6
	e = 530
	f = q5
	g = hT
	h = f7
	goto a
zl:
	aUw = m.Env.PyObject_SetItem(m, f7, adK, adJ)
	a = m.M
	adL = aUw
	goto zm
zn:
	aUx = m.G1
	aUy = *(*int32)(unsafe.Add(a, uint32(aUx)+uint32(_consts[290])))
	jE = Fn11350(m, hT, aUy, f6, f7)
	a = m.M
	if jE == 0 {
		rL = 0
		rM = q5
		goto lg
	}
	aUz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jE)
	a = m.M
	adM = m.G1
	aUA = *(*int32)(unsafe.Add(a, uint32(adM)+uint32(_consts[1])))
	aUB = *(*int32)(unsafe.Add(a, uint32(adM)+uint32(_consts[290])))
	aUC = m.Env.PyDict_SetItem(m, aUA, aUB, jE)
	a = m.M
	if !(0 <= aUC) {
		rL = jE
		rM = 0
		goto lg
	}
	adN = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < adN {
		goto li
	}
	adO = adN + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = adO
	if adO != 0 {
		goto li
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
li:
	adP = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < adP {
		goto lj
	}
	adQ = adP + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = adQ
	if adQ != 0 {
		goto lj
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
lj:
	adR = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < adR {
		goto lk
	}
	adS = adR + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = adS
	if adS != 0 {
		goto lk
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
lk:
	adT = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < adT {
		goto ll
	}
	adU = adT + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = adU
	if adU != 0 {
		goto ll
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
ll:
	aUD = m.G1
	aUE = *(*int32)(unsafe.Add(a, uint32(aUD)+uint32(_consts[55])))
	lu = Fn11347(m, aUE)
	a = m.M
	if lu == 0 {
		r = 1
		q = b
		s = 533
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lu
	bh = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bh != 0 {
		goto zo
	}
	adV = 0
	adZ = lu
	ad0 = adV
	ad1 = adV
zp:
	ad2 = 0
	c = ad2
	d = adZ
	e = 533
	f = ad0
	g = ad1
	h = ad2
	goto a
zq:
	ad3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ad3 {
		goto lm
	}
	ad4 = ad3 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad4
	if ad4 != 0 {
		goto lm
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
lm:
	hf = Fn11352(m, eI)
	a = m.M
	if hf != 0 {
		goto zr
	}
	y = 0
	z = b
	A = 533
	B = bh
	C = eI
	goto e
zo:
	adW = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < adW {
		goto ln
	}
	adX = adW + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = adX
	if adX != 0 {
		goto ln
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
ln:
	adY = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < adY {
		goto zs
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = adY + 1
zs:
	eI = Fn11351(m, bh)
	a = m.M
	if eI != 0 {
		goto zq
	}
	adZ = bh
	ad0 = 0
	ad1 = bh
	goto zp
zr:
	ad5 = m.G1
	ad6 = *(*int32)(unsafe.Add(a, uint32(ad5)+uint32(_consts[292])))
	aUF = *(*int32)(unsafe.Add(a, uint32(ad5)+uint32(_consts[37])))
	c6 = Fn11349(m, hf, eI, ad6, ad6, aUF)
	a = m.M
	if c6 == 0 {
		ad7 = 0
		c = ad7
		d = hf
		e = 533
		f = ad7
		g = bh
		h = eI
		goto a
	}
	if eI == bh {
		goto lo
	}
	aUG = m.G1
	aUH = m.Env.PyDict_SetItemString(m, c6, aUG+96495, bh)
	a = m.M
	if 0 <= aUH {
		goto lo
	}
	rJ = 0
	rK = bh
lp:
	c = c6
	d = hf
	e = 533
	f = rJ
	g = rK
	h = eI
	goto a
lo:
	ad8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ad8 {
		goto lq
	}
	ad9 = ad8 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad9
	if ad9 != 0 {
		goto lq
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
lq:
	aUI = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	aUJ = m.G16
	aea = m.G1
	aeb = *(*int32)(unsafe.Add(a, uint32(aea)+uint32(_consts[293])))
	aec = *(*int32)(unsafe.Add(a, uint32(aea)+uint32(_consts[40])))
	if aUI != aUJ {
		goto zt
	}
	aUK = m.Env.PyDict_SetItem(m, c6, aec, aeb)
	a = m.M
	aed = aUK
zu:
	aee = 0
	if aee <= aed {
		goto zv
	}
	c = c6
	d = hf
	e = 534
	f = aee
	g = 0
	h = eI
	goto a
zt:
	aUL = m.Env.PyObject_SetItem(m, c6, aec, aeb)
	a = m.M
	aed = aUL
	goto zu
zv:
	aUM = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	aUN = m.G16
	aef = m.G1
	aeg = *(*int32)(unsafe.Add(a, uint32(aef)+uint32(_consts[294])))
	aeh = *(*int32)(unsafe.Add(a, uint32(aef)+uint32(_consts[42])))
	if aUM != aUN {
		goto zw
	}
	aUO = m.Env.PyDict_SetItem(m, c6, aeh, aeg)
	a = m.M
	aei = aUO
zx:
	q6 = 0
	if q6 <= aei {
		goto zy
	}
	c = c6
	d = hf
	e = 535
	f = q6
	g = 0
	h = eI
	goto a
zw:
	aUP = m.Env.PyObject_SetItem(m, c6, aeh, aeg)
	a = m.M
	aei = aUP
	goto zx
zy:
	aUQ = m.G1
	aUR = *(*int32)(unsafe.Add(a, uint32(aUQ)+uint32(_consts[292])))
	jF = Fn11350(m, hf, aUR, eI, c6)
	a = m.M
	if jF == 0 {
		rJ = q6
		rK = 0
		goto lp
	}
	aUS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jF)
	a = m.M
	aej = m.G1
	aUT = *(*int32)(unsafe.Add(a, uint32(aej)+uint32(_consts[1])))
	aUU = *(*int32)(unsafe.Add(a, uint32(aej)+uint32(_consts[292])))
	aUV = m.Env.PyDict_SetItem(m, aUT, aUU, jF)
	a = m.M
	if !(0 <= aUV) {
		rJ = 0
		rK = jF
		goto lp
	}
	aek = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < aek {
		goto lr
	}
	ael = aek + -1
	*(*int32)(unsafe.Add(a, uint32(jF))) = ael
	if ael != 0 {
		goto lr
	}
	m.Env.X_Py_Dealloc(m, jF)
	a = m.M
lr:
	aem = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < aem {
		goto ls
	}
	aen = aem + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = aen
	if aen != 0 {
		goto ls
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
ls:
	aeo = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < aeo {
		goto lt
	}
	aep = aeo + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = aep
	if aep != 0 {
		goto lt
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
lt:
	aeq = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < aeq {
		goto lu
	}
	aer = aeq + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = aer
	if aer != 0 {
		goto lu
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
lu:
	aUW = m.G1
	aUX = *(*int32)(unsafe.Add(a, uint32(aUW)+uint32(_consts[56])))
	lv = Fn11347(m, aUX)
	a = m.M
	if lv == 0 {
		r = 1
		q = b
		s = 538
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lv
	ck = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ck == 0 {
		ab = b
		ac = 538
		ad = lv
		goto g
	}
	aes = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < aes {
		goto lv
	}
	aet = aes + -1
	*(*int32)(unsafe.Add(a, uint32(lv))) = aet
	if aet != 0 {
		goto lv
	}
	m.Env.X_Py_Dealloc(m, lv)
	a = m.M
lv:
	aeu = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aeu {
		goto zz
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = aeu + 1
zz:
	dU = Fn11351(m, ck)
	a = m.M
	if dU == 0 {
		q7 = 0
		c = q7
		d = ck
		e = 538
		f = q7
		g = q7
		h = ck
		goto a
	}
	aev = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aev {
		goto lw
	}
	aew = aev + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = aew
	if aew != 0 {
		goto lw
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
lw:
	f8 = Fn11352(m, dU)
	a = m.M
	if f8 == 0 {
		q8 = 0
		c = dU
		d = ck
		e = 538
		f = q8
		g = q8
		h = q8
		goto a
	}
	aex = m.G1
	aey = *(*int32)(unsafe.Add(a, uint32(aex)+uint32(_consts[295])))
	aUY = *(*int32)(unsafe.Add(a, uint32(aex)+uint32(_consts[37])))
	bi = Fn11349(m, f8, dU, aey, aey, aUY)
	a = m.M
	if bi != 0 {
		goto zA
	}
	aez = 0
	aeA = aez
	aeB = aez
zB:
	c = dU
	d = ck
	e = 538
	f = aeA
	g = aeB
	h = f8
	goto a
lx:
	aeC = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aeC {
		goto ly
	}
	aeD = aeC + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = aeD
	if aeD != 0 {
		goto ly
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ly:
	aU1 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	aU2 = m.G16
	aeE = m.G1
	aeF = *(*int32)(unsafe.Add(a, uint32(aeE)+uint32(_consts[296])))
	aeG = *(*int32)(unsafe.Add(a, uint32(aeE)+uint32(_consts[40])))
	if aU1 != aU2 {
		goto zC
	}
	aU3 = m.Env.PyDict_SetItem(m, bi, aeG, aeF)
	a = m.M
	aeH = aU3
zD:
	if 0 <= aeH {
		goto zE
	}
	y = dU
	z = b
	A = 539
	B = bi
	C = f8
	goto e
zA:
	if dU == ck {
		goto lx
	}
	aUZ = m.G1
	aU0 = m.Env.PyDict_SetItemString(m, bi, aUZ+96495, ck)
	a = m.M
	if 0 <= aU0 {
		goto lx
	}
	aeA = 0
	aeB = bi
	goto zB
zC:
	aU4 = m.Env.PyObject_SetItem(m, bi, aeG, aeF)
	a = m.M
	aeH = aU4
	goto zD
zE:
	aU5 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	aU6 = m.G16
	aeI = m.G1
	aeJ = *(*int32)(unsafe.Add(a, uint32(aeI)+uint32(_consts[297])))
	aeK = *(*int32)(unsafe.Add(a, uint32(aeI)+uint32(_consts[42])))
	if aU5 != aU6 {
		goto zF
	}
	aU7 = m.Env.PyDict_SetItem(m, bi, aeK, aeJ)
	a = m.M
	aeL = aU7
zG:
	if 0 <= aeL {
		goto zH
	}
	y = dU
	z = b
	A = 540
	B = bi
	C = f8
	goto e
zF:
	aU8 = m.Env.PyObject_SetItem(m, bi, aeK, aeJ)
	a = m.M
	aeL = aU8
	goto zG
zH:
	aU9 = m.G1
	aVa = *(*int32)(unsafe.Add(a, uint32(aU9)+uint32(_consts[295])))
	jG = Fn11350(m, f8, aVa, dU, bi)
	a = m.M
	if jG == 0 {
		y = dU
		z = b
		A = 538
		B = bi
		C = f8
		goto e
	}
	aVb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jG)
	a = m.M
	aeM = 0
	aeN = m.G1
	aVc = *(*int32)(unsafe.Add(a, uint32(aeN)+uint32(_consts[1])))
	aVd = *(*int32)(unsafe.Add(a, uint32(aeN)+uint32(_consts[295])))
	aVe = m.Env.PyDict_SetItem(m, aVc, aVd, jG)
	a = m.M
	if !(aeM <= aVe) {
		c = dU
		d = jG
		e = 538
		f = aeM
		g = bi
		h = f8
		goto a
	}
	aeO = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < aeO {
		goto lz
	}
	aeP = aeO + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = aeP
	if aeP != 0 {
		goto lz
	}
	m.Env.X_Py_Dealloc(m, jG)
	a = m.M
lz:
	aeQ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < aeQ {
		goto lA
	}
	aeR = aeQ + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = aeR
	if aeR != 0 {
		goto lA
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
lA:
	aeS = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < aeS {
		goto lB
	}
	aeT = aeS + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = aeT
	if aeT != 0 {
		goto lB
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
lB:
	aeU = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < aeU {
		goto lC
	}
	aeV = aeU + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = aeV
	if aeV != 0 {
		goto lC
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
lC:
	aVf = m.G1
	aVg = *(*int32)(unsafe.Add(a, uint32(aVf)+uint32(_consts[55])))
	lw = Fn11347(m, aVg)
	a = m.M
	if lw == 0 {
		r = 1
		q = b
		s = 543
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lw
	cl = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if cl == 0 {
		E = lw
		F = b
		G = 543
		H = 0
		goto f
	}
	aeW = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < aeW {
		goto lD
	}
	aeX = aeW + -1
	*(*int32)(unsafe.Add(a, uint32(lw))) = aeX
	if aeX != 0 {
		goto lD
	}
	m.Env.X_Py_Dealloc(m, lw)
	a = m.M
lD:
	aeY = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aeY {
		goto zI
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = aeY + 1
zI:
	dV = Fn11351(m, cl)
	a = m.M
	if dV == 0 {
		E = cl
		F = b
		G = 543
		H = cl
		goto f
	}
	aeZ = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aeZ {
		goto lE
	}
	ae0 = aeZ + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ae0
	if ae0 != 0 {
		goto lE
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
lE:
	fp = Fn11352(m, dV)
	a = m.M
	if fp != 0 {
		goto zJ
	}
	apl = 0
zK:
	y = apl
	z = b
	A = 543
	B = dV
	C = cl
	goto e
zJ:
	ae1 = m.G1
	ae2 = *(*int32)(unsafe.Add(a, uint32(ae1)+uint32(_consts[298])))
	aVh = *(*int32)(unsafe.Add(a, uint32(ae1)+uint32(_consts[37])))
	bj = Fn11349(m, fp, dV, ae2, ae2, aVh)
	a = m.M
	if bj == 0 {
		apl = fp
		goto zK
	}
	if dV == cl {
		goto zL
	}
	ae3 = 0
	aVi = m.G1
	aVj = m.Env.PyDict_SetItemString(m, bj, aVi+96495, cl)
	a = m.M
	if !(ae3 <= aVj) {
		c = fp
		d = bj
		e = 543
		f = ae3
		g = dV
		h = cl
		goto a
	}
zL:
	ae4 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ae4 {
		goto lF
	}
	ae5 = ae4 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ae5
	if ae5 != 0 {
		goto lF
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
lF:
	aVk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	aVl = m.G16
	ae6 = m.G1
	ae7 = *(*int32)(unsafe.Add(a, uint32(ae6)+uint32(_consts[299])))
	ae8 = *(*int32)(unsafe.Add(a, uint32(ae6)+uint32(_consts[40])))
	if aVk != aVl {
		goto zM
	}
	aVm = m.Env.PyDict_SetItem(m, bj, ae8, ae7)
	a = m.M
	ae9 = aVm
zN:
	afa = 0
	if afa <= ae9 {
		goto zO
	}
	c = fp
	d = bj
	e = 544
	f = afa
	g = dV
	h = 0
	goto a
zM:
	aVn = m.Env.PyObject_SetItem(m, bj, ae8, ae7)
	a = m.M
	ae9 = aVn
	goto zN
zO:
	aVo = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	aVp = m.G16
	afb = m.G1
	afc = *(*int32)(unsafe.Add(a, uint32(afb)+uint32(_consts[300])))
	afd = *(*int32)(unsafe.Add(a, uint32(afb)+uint32(_consts[42])))
	if aVo != aVp {
		goto zP
	}
	aVq = m.Env.PyDict_SetItem(m, bj, afd, afc)
	a = m.M
	afe = aVq
zQ:
	q9 = 0
	if q9 <= afe {
		goto zR
	}
	c = fp
	d = bj
	e = 545
	f = q9
	g = dV
	h = 0
	goto a
zP:
	aVr = m.Env.PyObject_SetItem(m, bj, afd, afc)
	a = m.M
	afe = aVr
	goto zQ
zR:
	aVs = m.G1
	aVt = *(*int32)(unsafe.Add(a, uint32(aVs)+uint32(_consts[298])))
	jH = Fn11350(m, fp, aVt, dV, bj)
	a = m.M
	if jH == 0 {
		c = fp
		d = bj
		e = 543
		f = q9
		g = dV
		h = 0
		goto a
	}
	aVu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jH)
	a = m.M
	aff = m.G1
	aVv = *(*int32)(unsafe.Add(a, uint32(aff)+uint32(_consts[1])))
	aVw = *(*int32)(unsafe.Add(a, uint32(aff)+uint32(_consts[298])))
	aVx = m.Env.PyDict_SetItem(m, aVv, aVw, jH)
	a = m.M
	if !(0 <= aVx) {
		c = fp
		d = bj
		e = 543
		f = 0
		g = dV
		h = jH
		goto a
	}
	afg = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < afg {
		goto lG
	}
	afh = afg + -1
	*(*int32)(unsafe.Add(a, uint32(jH))) = afh
	if afh != 0 {
		goto lG
	}
	m.Env.X_Py_Dealloc(m, jH)
	a = m.M
lG:
	afi = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < afi {
		goto lH
	}
	afj = afi + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = afj
	if afj != 0 {
		goto lH
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
lH:
	afk = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < afk {
		goto lI
	}
	afl = afk + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = afl
	if afl != 0 {
		goto lI
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
lI:
	afm = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < afm {
		goto lJ
	}
	afn = afm + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = afn
	if afn != 0 {
		goto lJ
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
lJ:
	aVy = m.G1
	aVz = *(*int32)(unsafe.Add(a, uint32(aVy)+uint32(_consts[55])))
	lx = Fn11347(m, aVz)
	a = m.M
	if lx == 0 {
		r = 1
		q = b
		s = 548
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lx
	cm = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if cm != 0 {
		goto zS
	}
	apj = 0
	apk = lx
zT:
	y = apj
	z = b
	A = 548
	B = apk
	C = 0
	goto e
zS:
	afo = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < afo {
		goto lK
	}
	afp = afo + -1
	*(*int32)(unsafe.Add(a, uint32(lx))) = afp
	if afp != 0 {
		goto lK
	}
	m.Env.X_Py_Dealloc(m, lx)
	a = m.M
lK:
	afq = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < afq {
		goto zU
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = afq + 1
zU:
	f9 = Fn11351(m, cm)
	a = m.M
	if f9 == 0 {
		apj = cm
		apk = cm
		goto zT
	}
	afr = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < afr {
		goto lL
	}
	afs = afr + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = afs
	if afs != 0 {
		goto lL
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
lL:
	hU = Fn11352(m, f9)
	a = m.M
	if hU != 0 {
		goto zV
	}
	aft = 0
	afw = aft
	afx = aft
zW:
	c = cm
	d = f9
	e = 548
	f = afw
	g = afx
	h = 0
	goto a
zX:
	if f9 == cm {
		goto lM
	}
	aVB = m.G1
	aVC = m.Env.PyDict_SetItemString(m, ga, aVB+96495, cm)
	a = m.M
	if 0 <= aVC {
		goto lM
	}
	rH = cm
	rI = 0
lN:
	c = rH
	d = f9
	e = 548
	f = rI
	g = hU
	h = ga
	goto a
zV:
	afu = m.G1
	afv = *(*int32)(unsafe.Add(a, uint32(afu)+uint32(_consts[301])))
	aVA = *(*int32)(unsafe.Add(a, uint32(afu)+uint32(_consts[37])))
	ga = Fn11349(m, hU, f9, afv, afv, aVA)
	a = m.M
	if ga != 0 {
		goto zX
	}
	afw = 0
	afx = hU
	goto zW
lM:
	afy = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < afy {
		goto lO
	}
	afz = afy + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = afz
	if afz != 0 {
		goto lO
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
lO:
	aVD = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	aVE = m.G16
	afA = m.G1
	afB = *(*int32)(unsafe.Add(a, uint32(afA)+uint32(_consts[302])))
	afC = *(*int32)(unsafe.Add(a, uint32(afA)+uint32(_consts[42])))
	if aVD != aVE {
		goto zY
	}
	aVF = m.Env.PyDict_SetItem(m, ga, afC, afB)
	a = m.M
	afD = aVF
zZ:
	ra = 0
	if ra <= afD {
		goto z0
	}
	c = 0
	d = f9
	e = 549
	f = ra
	g = hU
	h = ga
	goto a
zY:
	aVG = m.Env.PyObject_SetItem(m, ga, afC, afB)
	a = m.M
	afD = aVG
	goto zZ
z0:
	aVH = m.G1
	aVI = *(*int32)(unsafe.Add(a, uint32(aVH)+uint32(_consts[301])))
	jI = Fn11350(m, hU, aVI, f9, ga)
	a = m.M
	if jI == 0 {
		rH = 0
		rI = ra
		goto lN
	}
	aVJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jI)
	a = m.M
	afE = m.G1
	aVK = *(*int32)(unsafe.Add(a, uint32(afE)+uint32(_consts[1])))
	aVL = *(*int32)(unsafe.Add(a, uint32(afE)+uint32(_consts[301])))
	aVM = m.Env.PyDict_SetItem(m, aVK, aVL, jI)
	a = m.M
	if !(0 <= aVM) {
		rH = jI
		rI = 0
		goto lN
	}
	afF = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < afF {
		goto lP
	}
	afG = afF + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = afG
	if afG != 0 {
		goto lP
	}
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
lP:
	afH = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < afH {
		goto lQ
	}
	afI = afH + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = afI
	if afI != 0 {
		goto lQ
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
lQ:
	afJ = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < afJ {
		goto lR
	}
	afK = afJ + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = afK
	if afK != 0 {
		goto lR
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
lR:
	afL = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < afL {
		goto lS
	}
	afM = afL + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = afM
	if afM != 0 {
		goto lS
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
lS:
	aVN = m.G1
	aVO = *(*int32)(unsafe.Add(a, uint32(aVN)+uint32(_consts[55])))
	ly = Fn11347(m, aVO)
	a = m.M
	if ly == 0 {
		r = 1
		q = b
		s = 552
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ly
	bk = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bk != 0 {
		goto z1
	}
	afN = 0
	afR = ly
	afS = afN
	afT = afN
z2:
	afU = 0
	c = afU
	d = afR
	e = 552
	f = afS
	g = afT
	h = afU
	goto a
z3:
	afV = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < afV {
		goto lT
	}
	afW = afV + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = afW
	if afW != 0 {
		goto lT
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
lT:
	hg = Fn11352(m, eJ)
	a = m.M
	if hg != 0 {
		goto z4
	}
	y = 0
	z = b
	A = 552
	B = bk
	C = eJ
	goto e
z1:
	afO = *(*int32)(unsafe.Add(a, uint32(ly)))
	if 1073741823 < afO {
		goto lU
	}
	afP = afO + -1
	*(*int32)(unsafe.Add(a, uint32(ly))) = afP
	if afP != 0 {
		goto lU
	}
	m.Env.X_Py_Dealloc(m, ly)
	a = m.M
lU:
	afQ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < afQ {
		goto z5
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = afQ + 1
z5:
	eJ = Fn11351(m, bk)
	a = m.M
	if eJ != 0 {
		goto z3
	}
	afR = bk
	afS = 0
	afT = bk
	goto z2
z4:
	afX = m.G1
	afY = *(*int32)(unsafe.Add(a, uint32(afX)+uint32(_consts[303])))
	aVP = *(*int32)(unsafe.Add(a, uint32(afX)+uint32(_consts[37])))
	c7 = Fn11349(m, hg, eJ, afY, afY, aVP)
	a = m.M
	if c7 == 0 {
		afZ = 0
		c = afZ
		d = hg
		e = 552
		f = afZ
		g = bk
		h = eJ
		goto a
	}
	if eJ == bk {
		goto lV
	}
	aVQ = m.G1
	aVR = m.Env.PyDict_SetItemString(m, c7, aVQ+96495, bk)
	a = m.M
	if 0 <= aVR {
		goto lV
	}
	rF = 0
	rG = bk
lW:
	c = c7
	d = hg
	e = 552
	f = rF
	g = rG
	h = eJ
	goto a
lV:
	af0 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < af0 {
		goto lX
	}
	af1 = af0 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = af1
	if af1 != 0 {
		goto lX
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
lX:
	aVS = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	aVT = m.G16
	af2 = m.G1
	af3 = *(*int32)(unsafe.Add(a, uint32(af2)+uint32(_consts[304])))
	af4 = *(*int32)(unsafe.Add(a, uint32(af2)+uint32(_consts[40])))
	if aVS != aVT {
		goto z6
	}
	aVU = m.Env.PyDict_SetItem(m, c7, af4, af3)
	a = m.M
	af5 = aVU
z7:
	af6 = 0
	if af6 <= af5 {
		goto z8
	}
	c = c7
	d = hg
	e = 553
	f = af6
	g = 0
	h = eJ
	goto a
z6:
	aVV = m.Env.PyObject_SetItem(m, c7, af4, af3)
	a = m.M
	af5 = aVV
	goto z7
z8:
	aVW = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	aVX = m.G16
	af7 = m.G1
	af8 = *(*int32)(unsafe.Add(a, uint32(af7)+uint32(_consts[305])))
	af9 = *(*int32)(unsafe.Add(a, uint32(af7)+uint32(_consts[42])))
	if aVW != aVX {
		goto z9
	}
	aVY = m.Env.PyDict_SetItem(m, c7, af9, af8)
	a = m.M
	aga = aVY
Aa:
	rb = 0
	if rb <= aga {
		goto Ab
	}
	c = c7
	d = hg
	e = 554
	f = rb
	g = 0
	h = eJ
	goto a
z9:
	aVZ = m.Env.PyObject_SetItem(m, c7, af9, af8)
	a = m.M
	aga = aVZ
	goto Aa
Ab:
	aV0 = m.G1
	aV1 = *(*int32)(unsafe.Add(a, uint32(aV0)+uint32(_consts[303])))
	jJ = Fn11350(m, hg, aV1, eJ, c7)
	a = m.M
	if jJ == 0 {
		rF = rb
		rG = 0
		goto lW
	}
	aV2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jJ)
	a = m.M
	agb = m.G1
	aV3 = *(*int32)(unsafe.Add(a, uint32(agb)+uint32(_consts[1])))
	aV4 = *(*int32)(unsafe.Add(a, uint32(agb)+uint32(_consts[303])))
	aV5 = m.Env.PyDict_SetItem(m, aV3, aV4, jJ)
	a = m.M
	if !(0 <= aV5) {
		rF = 0
		rG = jJ
		goto lW
	}
	agc = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < agc {
		goto lY
	}
	agd = agc + -1
	*(*int32)(unsafe.Add(a, uint32(jJ))) = agd
	if agd != 0 {
		goto lY
	}
	m.Env.X_Py_Dealloc(m, jJ)
	a = m.M
lY:
	age = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < age {
		goto lZ
	}
	agf = age + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = agf
	if agf != 0 {
		goto lZ
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
lZ:
	agg = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < agg {
		goto l0
	}
	agh = agg + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = agh
	if agh != 0 {
		goto l0
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
l0:
	agi = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < agi {
		goto l1
	}
	agj = agi + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = agj
	if agj != 0 {
		goto l1
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
l1:
	aV6 = m.G1
	aV7 = *(*int32)(unsafe.Add(a, uint32(aV6)+uint32(_consts[55])))
	lz = Fn11347(m, aV7)
	a = m.M
	if lz == 0 {
		r = 1
		q = b
		s = 557
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lz
	cn = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if cn == 0 {
		ab = b
		ac = 557
		ad = lz
		goto g
	}
	agk = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < agk {
		goto l2
	}
	agl = agk + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = agl
	if agl != 0 {
		goto l2
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
l2:
	agm = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < agm {
		goto Ac
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = agm + 1
Ac:
	dW = Fn11351(m, cn)
	a = m.M
	if dW == 0 {
		rc = 0
		c = rc
		d = cn
		e = 557
		f = rc
		g = rc
		h = cn
		goto a
	}
	agn = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < agn {
		goto l3
	}
	ago = agn + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = ago
	if ago != 0 {
		goto l3
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
l3:
	gb = Fn11352(m, dW)
	a = m.M
	if gb == 0 {
		rd = 0
		c = dW
		d = cn
		e = 557
		f = rd
		g = rd
		h = rd
		goto a
	}
	agp = m.G1
	agq = *(*int32)(unsafe.Add(a, uint32(agp)+uint32(_consts[306])))
	aV8 = *(*int32)(unsafe.Add(a, uint32(agp)+uint32(_consts[37])))
	bl = Fn11349(m, gb, dW, agq, agq, aV8)
	a = m.M
	if bl != 0 {
		goto Ad
	}
	agr = 0
	ags = agr
	agt = agr
Ae:
	c = dW
	d = cn
	e = 557
	f = ags
	g = agt
	h = gb
	goto a
l4:
	agu = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < agu {
		goto l5
	}
	agv = agu + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = agv
	if agv != 0 {
		goto l5
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
l5:
	aWb = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	aWc = m.G16
	agw = m.G1
	agx = *(*int32)(unsafe.Add(a, uint32(agw)+uint32(_consts[307])))
	agy = *(*int32)(unsafe.Add(a, uint32(agw)+uint32(_consts[40])))
	if aWb != aWc {
		goto Af
	}
	aWd = m.Env.PyDict_SetItem(m, bl, agy, agx)
	a = m.M
	agz = aWd
Ag:
	if 0 <= agz {
		goto Ah
	}
	y = dW
	z = b
	A = 558
	B = bl
	C = gb
	goto e
Ad:
	if dW == cn {
		goto l4
	}
	aV9 = m.G1
	aWa = m.Env.PyDict_SetItemString(m, bl, aV9+96495, cn)
	a = m.M
	if 0 <= aWa {
		goto l4
	}
	ags = 0
	agt = bl
	goto Ae
Af:
	aWe = m.Env.PyObject_SetItem(m, bl, agy, agx)
	a = m.M
	agz = aWe
	goto Ag
Ah:
	aWf = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	aWg = m.G16
	agA = m.G1
	agB = *(*int32)(unsafe.Add(a, uint32(agA)+uint32(_consts[308])))
	agC = *(*int32)(unsafe.Add(a, uint32(agA)+uint32(_consts[42])))
	if aWf != aWg {
		goto Ai
	}
	aWh = m.Env.PyDict_SetItem(m, bl, agC, agB)
	a = m.M
	agD = aWh
Aj:
	if 0 <= agD {
		goto Ak
	}
	y = dW
	z = b
	A = 559
	B = bl
	C = gb
	goto e
Ai:
	aWi = m.Env.PyObject_SetItem(m, bl, agC, agB)
	a = m.M
	agD = aWi
	goto Aj
Ak:
	aWj = m.G1
	aWk = *(*int32)(unsafe.Add(a, uint32(aWj)+uint32(_consts[306])))
	jK = Fn11350(m, gb, aWk, dW, bl)
	a = m.M
	if jK == 0 {
		y = dW
		z = b
		A = 557
		B = bl
		C = gb
		goto e
	}
	aWl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jK)
	a = m.M
	agE = 0
	agF = m.G1
	aWm = *(*int32)(unsafe.Add(a, uint32(agF)+uint32(_consts[1])))
	aWn = *(*int32)(unsafe.Add(a, uint32(agF)+uint32(_consts[306])))
	aWo = m.Env.PyDict_SetItem(m, aWm, aWn, jK)
	a = m.M
	if !(agE <= aWo) {
		c = dW
		d = jK
		e = 557
		f = agE
		g = bl
		h = gb
		goto a
	}
	agG = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < agG {
		goto l6
	}
	agH = agG + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = agH
	if agH != 0 {
		goto l6
	}
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
l6:
	agI = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < agI {
		goto l7
	}
	agJ = agI + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = agJ
	if agJ != 0 {
		goto l7
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
l7:
	agK = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < agK {
		goto l8
	}
	agL = agK + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = agL
	if agL != 0 {
		goto l8
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
l8:
	agM = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < agM {
		goto l9
	}
	agN = agM + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = agN
	if agN != 0 {
		goto l9
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
l9:
	aWp = m.G1
	aWq = *(*int32)(unsafe.Add(a, uint32(aWp)+uint32(_consts[56])))
	lA = Fn11347(m, aWq)
	a = m.M
	if lA == 0 {
		r = 1
		q = b
		s = 562
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lA
	co = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if co == 0 {
		E = lA
		F = b
		G = 562
		H = 0
		goto f
	}
	agO = *(*int32)(unsafe.Add(a, uint32(lA)))
	if 1073741823 < agO {
		goto ma
	}
	agP = agO + -1
	*(*int32)(unsafe.Add(a, uint32(lA))) = agP
	if agP != 0 {
		goto ma
	}
	m.Env.X_Py_Dealloc(m, lA)
	a = m.M
ma:
	agQ = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < agQ {
		goto Al
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = agQ + 1
Al:
	eK = Fn11351(m, co)
	a = m.M
	if eK == 0 {
		E = co
		F = b
		G = 562
		H = co
		goto f
	}
	agR = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < agR {
		goto mb
	}
	agS = agR + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = agS
	if agS != 0 {
		goto mb
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
mb:
	gc = Fn11352(m, eK)
	a = m.M
	if gc != 0 {
		goto Am
	}
	api = 0
An:
	y = api
	z = b
	A = 562
	B = eK
	C = co
	goto e
Am:
	agT = m.G1
	agU = *(*int32)(unsafe.Add(a, uint32(agT)+uint32(_consts[309])))
	aWr = *(*int32)(unsafe.Add(a, uint32(agT)+uint32(_consts[37])))
	eL = Fn11349(m, gc, eK, agU, agU, aWr)
	a = m.M
	if eL == 0 {
		api = gc
		goto An
	}
	if eK == co {
		goto Ao
	}
	agV = 0
	aWs = m.G1
	aWt = m.Env.PyDict_SetItemString(m, eL, aWs+96495, co)
	a = m.M
	if !(agV <= aWt) {
		c = gc
		d = eL
		e = 562
		f = agV
		g = eK
		h = co
		goto a
	}
Ao:
	agW = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < agW {
		goto mc
	}
	agX = agW + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = agX
	if agX != 0 {
		goto mc
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
mc:
	aWu = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	aWv = m.G16
	agY = m.G1
	agZ = *(*int32)(unsafe.Add(a, uint32(agY)+uint32(_consts[310])))
	ag0 = *(*int32)(unsafe.Add(a, uint32(agY)+uint32(_consts[42])))
	if aWu != aWv {
		goto Ap
	}
	aWw = m.Env.PyDict_SetItem(m, eL, ag0, agZ)
	a = m.M
	ag1 = aWw
Aq:
	re = 0
	if re <= ag1 {
		goto Ar
	}
	c = gc
	d = eL
	e = 563
	f = re
	g = eK
	h = 0
	goto a
Ap:
	aWx = m.Env.PyObject_SetItem(m, eL, ag0, agZ)
	a = m.M
	ag1 = aWx
	goto Aq
Ar:
	aWy = m.G1
	aWz = *(*int32)(unsafe.Add(a, uint32(aWy)+uint32(_consts[309])))
	jL = Fn11350(m, gc, aWz, eK, eL)
	a = m.M
	if jL == 0 {
		c = gc
		d = eL
		e = 562
		f = re
		g = eK
		h = 0
		goto a
	}
	aWA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jL)
	a = m.M
	ag2 = m.G1
	aWB = *(*int32)(unsafe.Add(a, uint32(ag2)+uint32(_consts[1])))
	aWC = *(*int32)(unsafe.Add(a, uint32(ag2)+uint32(_consts[309])))
	aWD = m.Env.PyDict_SetItem(m, aWB, aWC, jL)
	a = m.M
	if !(0 <= aWD) {
		c = gc
		d = eL
		e = 562
		f = 0
		g = eK
		h = jL
		goto a
	}
	ag3 = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < ag3 {
		goto md
	}
	ag4 = ag3 + -1
	*(*int32)(unsafe.Add(a, uint32(jL))) = ag4
	if ag4 != 0 {
		goto md
	}
	m.Env.X_Py_Dealloc(m, jL)
	a = m.M
md:
	ag5 = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < ag5 {
		goto me
	}
	ag6 = ag5 + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = ag6
	if ag6 != 0 {
		goto me
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
me:
	ag7 = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < ag7 {
		goto mf
	}
	ag8 = ag7 + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = ag8
	if ag8 != 0 {
		goto mf
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
mf:
	ag9 = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < ag9 {
		goto mg
	}
	aha = ag9 + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = aha
	if aha != 0 {
		goto mg
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
mg:
	aWE = m.G1
	aWF = *(*int32)(unsafe.Add(a, uint32(aWE)+uint32(_consts[56])))
	lB = Fn11347(m, aWF)
	a = m.M
	if lB == 0 {
		r = 1
		q = b
		s = 566
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lB
	cp = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if cp != 0 {
		goto As
	}
	apg = 0
	aph = lB
At:
	y = apg
	z = b
	A = 566
	B = aph
	C = 0
	goto e
As:
	ahb = *(*int32)(unsafe.Add(a, uint32(lB)))
	if 1073741823 < ahb {
		goto mh
	}
	ahc = ahb + -1
	*(*int32)(unsafe.Add(a, uint32(lB))) = ahc
	if ahc != 0 {
		goto mh
	}
	m.Env.X_Py_Dealloc(m, lB)
	a = m.M
mh:
	ahd = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ahd {
		goto Au
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = ahd + 1
Au:
	gd = Fn11351(m, cp)
	a = m.M
	if gd == 0 {
		apg = cp
		aph = cp
		goto At
	}
	ahe = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ahe {
		goto mi
	}
	ahf = ahe + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ahf
	if ahf != 0 {
		goto mi
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
mi:
	hV = Fn11352(m, gd)
	a = m.M
	if hV != 0 {
		goto Av
	}
	ahg = 0
	ahj = ahg
	ahk = ahg
Aw:
	c = cp
	d = gd
	e = 566
	f = ahj
	g = ahk
	h = 0
	goto a
Ax:
	if gd == cp {
		goto mj
	}
	aWH = m.G1
	aWI = m.Env.PyDict_SetItemString(m, ge, aWH+96495, cp)
	a = m.M
	if 0 <= aWI {
		goto mj
	}
	rD = cp
	rE = 0
mk:
	c = rD
	d = gd
	e = 566
	f = rE
	g = hV
	h = ge
	goto a
Av:
	ahh = m.G1
	ahi = *(*int32)(unsafe.Add(a, uint32(ahh)+uint32(_consts[311])))
	aWG = *(*int32)(unsafe.Add(a, uint32(ahh)+uint32(_consts[37])))
	ge = Fn11349(m, hV, gd, ahi, ahi, aWG)
	a = m.M
	if ge != 0 {
		goto Ax
	}
	ahj = 0
	ahk = hV
	goto Aw
mj:
	ahl = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ahl {
		goto ml
	}
	ahm = ahl + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ahm
	if ahm != 0 {
		goto ml
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
ml:
	aWJ = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	aWK = m.G16
	ahn = m.G1
	aho = *(*int32)(unsafe.Add(a, uint32(ahn)+uint32(_consts[312])))
	ahp = *(*int32)(unsafe.Add(a, uint32(ahn)+uint32(_consts[42])))
	if aWJ != aWK {
		goto Ay
	}
	aWL = m.Env.PyDict_SetItem(m, ge, ahp, aho)
	a = m.M
	ahq = aWL
Az:
	rf = 0
	if rf <= ahq {
		goto AA
	}
	c = 0
	d = gd
	e = 567
	f = rf
	g = hV
	h = ge
	goto a
Ay:
	aWM = m.Env.PyObject_SetItem(m, ge, ahp, aho)
	a = m.M
	ahq = aWM
	goto Az
AA:
	aWN = m.G1
	aWO = *(*int32)(unsafe.Add(a, uint32(aWN)+uint32(_consts[311])))
	jM = Fn11350(m, hV, aWO, gd, ge)
	a = m.M
	if jM == 0 {
		rD = 0
		rE = rf
		goto mk
	}
	aWP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jM)
	a = m.M
	ahr = m.G1
	aWQ = *(*int32)(unsafe.Add(a, uint32(ahr)+uint32(_consts[1])))
	aWR = *(*int32)(unsafe.Add(a, uint32(ahr)+uint32(_consts[311])))
	aWS = m.Env.PyDict_SetItem(m, aWQ, aWR, jM)
	a = m.M
	if !(0 <= aWS) {
		rD = jM
		rE = 0
		goto mk
	}
	ahs = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < ahs {
		goto mm
	}
	aht = ahs + -1
	*(*int32)(unsafe.Add(a, uint32(jM))) = aht
	if aht != 0 {
		goto mm
	}
	m.Env.X_Py_Dealloc(m, jM)
	a = m.M
mm:
	ahu = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < ahu {
		goto mn
	}
	ahv = ahu + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = ahv
	if ahv != 0 {
		goto mn
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
mn:
	ahw = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < ahw {
		goto mo
	}
	ahx = ahw + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = ahx
	if ahx != 0 {
		goto mo
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
mo:
	ahy = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < ahy {
		goto mp
	}
	ahz = ahy + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = ahz
	if ahz != 0 {
		goto mp
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
mp:
	aWT = m.G1
	aWU = *(*int32)(unsafe.Add(a, uint32(aWT)+uint32(_consts[56])))
	lC = Fn11347(m, aWU)
	a = m.M
	if lC == 0 {
		r = 1
		q = b
		s = 570
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lC
	bm = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bm != 0 {
		goto AB
	}
	ahA = 0
	ahE = lC
	ahF = ahA
	ahG = ahA
AC:
	ahH = 0
	c = ahH
	d = ahE
	e = 570
	f = ahF
	g = ahG
	h = ahH
	goto a
AD:
	ahI = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ahI {
		goto mq
	}
	ahJ = ahI + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ahJ
	if ahJ != 0 {
		goto mq
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
mq:
	hW = Fn11352(m, fq)
	a = m.M
	if hW != 0 {
		goto AE
	}
	y = 0
	z = b
	A = 570
	B = bm
	C = fq
	goto e
AB:
	ahB = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < ahB {
		goto mr
	}
	ahC = ahB + -1
	*(*int32)(unsafe.Add(a, uint32(lC))) = ahC
	if ahC != 0 {
		goto mr
	}
	m.Env.X_Py_Dealloc(m, lC)
	a = m.M
mr:
	ahD = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ahD {
		goto AF
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ahD + 1
AF:
	fq = Fn11351(m, bm)
	a = m.M
	if fq != 0 {
		goto AD
	}
	ahE = bm
	ahF = 0
	ahG = bm
	goto AC
AE:
	ahK = m.G1
	ahL = *(*int32)(unsafe.Add(a, uint32(ahK)+uint32(_consts[313])))
	aWV = *(*int32)(unsafe.Add(a, uint32(ahK)+uint32(_consts[37])))
	gf = Fn11349(m, hW, fq, ahL, ahL, aWV)
	a = m.M
	if gf == 0 {
		ahM = 0
		c = ahM
		d = hW
		e = 570
		f = ahM
		g = bm
		h = fq
		goto a
	}
	if fq == bm {
		goto ms
	}
	aWW = m.G1
	aWX = m.Env.PyDict_SetItemString(m, gf, aWW+96495, bm)
	a = m.M
	if 0 <= aWX {
		goto ms
	}
	rB = 0
	rC = bm
mt:
	c = gf
	d = hW
	e = 570
	f = rB
	g = rC
	h = fq
	goto a
ms:
	ahN = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ahN {
		goto mu
	}
	ahO = ahN + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ahO
	if ahO != 0 {
		goto mu
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
mu:
	aWY = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	aWZ = m.G16
	ahP = m.G1
	ahQ = *(*int32)(unsafe.Add(a, uint32(ahP)+uint32(_consts[314])))
	ahR = *(*int32)(unsafe.Add(a, uint32(ahP)+uint32(_consts[42])))
	if aWY != aWZ {
		goto AG
	}
	aW0 = m.Env.PyDict_SetItem(m, gf, ahR, ahQ)
	a = m.M
	ahS = aW0
AH:
	rg = 0
	if rg <= ahS {
		goto AI
	}
	c = gf
	d = hW
	e = 571
	f = rg
	g = 0
	h = fq
	goto a
AG:
	aW1 = m.Env.PyObject_SetItem(m, gf, ahR, ahQ)
	a = m.M
	ahS = aW1
	goto AH
AI:
	aW2 = m.G1
	aW3 = *(*int32)(unsafe.Add(a, uint32(aW2)+uint32(_consts[313])))
	jN = Fn11350(m, hW, aW3, fq, gf)
	a = m.M
	if jN == 0 {
		rB = rg
		rC = 0
		goto mt
	}
	aW4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jN)
	a = m.M
	ahT = m.G1
	aW5 = *(*int32)(unsafe.Add(a, uint32(ahT)+uint32(_consts[1])))
	aW6 = *(*int32)(unsafe.Add(a, uint32(ahT)+uint32(_consts[313])))
	aW7 = m.Env.PyDict_SetItem(m, aW5, aW6, jN)
	a = m.M
	if !(0 <= aW7) {
		rB = 0
		rC = jN
		goto mt
	}
	ahU = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < ahU {
		goto mv
	}
	ahV = ahU + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = ahV
	if ahV != 0 {
		goto mv
	}
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
mv:
	ahW = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < ahW {
		goto mw
	}
	ahX = ahW + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = ahX
	if ahX != 0 {
		goto mw
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
mw:
	ahY = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < ahY {
		goto mx
	}
	ahZ = ahY + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = ahZ
	if ahZ != 0 {
		goto mx
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
mx:
	ah0 = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < ah0 {
		goto my
	}
	ah1 = ah0 + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = ah1
	if ah1 != 0 {
		goto my
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
my:
	aW8 = m.G1
	aW9 = *(*int32)(unsafe.Add(a, uint32(aW8)+uint32(_consts[56])))
	lD = Fn11347(m, aW9)
	a = m.M
	if lD == 0 {
		r = 1
		q = b
		s = 574
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lD
	cq = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if cq == 0 {
		ab = b
		ac = 574
		ad = lD
		goto g
	}
	ah2 = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < ah2 {
		goto mz
	}
	ah3 = ah2 + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = ah3
	if ah3 != 0 {
		goto mz
	}
	m.Env.X_Py_Dealloc(m, lD)
	a = m.M
mz:
	ah4 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ah4 {
		goto AJ
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = ah4 + 1
AJ:
	eM = Fn11351(m, cq)
	a = m.M
	if eM == 0 {
		rh = 0
		c = rh
		d = cq
		e = 574
		f = rh
		g = rh
		h = cq
		goto a
	}
	ah5 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ah5 {
		goto mA
	}
	ah6 = ah5 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ah6
	if ah6 != 0 {
		goto mA
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
mA:
	hh = Fn11352(m, eM)
	a = m.M
	if hh == 0 {
		ri = 0
		c = eM
		d = cq
		e = 574
		f = ri
		g = ri
		h = ri
		goto a
	}
	ah7 = m.G1
	ah8 = *(*int32)(unsafe.Add(a, uint32(ah7)+uint32(_consts[315])))
	aXa = *(*int32)(unsafe.Add(a, uint32(ah7)+uint32(_consts[37])))
	eN = Fn11349(m, hh, eM, ah8, ah8, aXa)
	a = m.M
	if eN != 0 {
		goto AK
	}
	ah9 = 0
	ape = ah9
	apf = ah9
AL:
	c = eM
	d = cq
	e = 574
	f = ape
	g = apf
	h = hh
	goto a
AK:
	if eM == cq {
		goto AM
	}
	aXb = m.G1
	aXc = m.Env.PyDict_SetItemString(m, eN, aXb+96495, cq)
	a = m.M
	if !(0 <= aXc) {
		ape = 0
		apf = eN
		goto AL
	}
AM:
	aia = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aia {
		goto mB
	}
	aib = aia + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = aib
	if aib != 0 {
		goto mB
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
mB:
	aXd = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	aXe = m.G16
	aic = m.G1
	aid = *(*int32)(unsafe.Add(a, uint32(aic)+uint32(_consts[316])))
	aie = *(*int32)(unsafe.Add(a, uint32(aic)+uint32(_consts[42])))
	if aXd != aXe {
		goto AN
	}
	aXf = m.Env.PyDict_SetItem(m, eN, aie, aid)
	a = m.M
	aif = aXf
AO:
	if 0 <= aif {
		goto AP
	}
	y = eM
	z = b
	A = 575
	B = eN
	C = hh
	goto e
AN:
	aXg = m.Env.PyObject_SetItem(m, eN, aie, aid)
	a = m.M
	aif = aXg
	goto AO
AP:
	aXh = m.G1
	aXi = *(*int32)(unsafe.Add(a, uint32(aXh)+uint32(_consts[315])))
	jO = Fn11350(m, hh, aXi, eM, eN)
	a = m.M
	if jO == 0 {
		y = eM
		z = b
		A = 574
		B = eN
		C = hh
		goto e
	}
	aXj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jO)
	a = m.M
	aig = m.G1
	aXk = *(*int32)(unsafe.Add(a, uint32(aig)+uint32(_consts[1])))
	aXl = *(*int32)(unsafe.Add(a, uint32(aig)+uint32(_consts[315])))
	aXm = m.Env.PyDict_SetItem(m, aXk, aXl, jO)
	a = m.M
	if !(0 <= aXm) {
		c = eM
		d = jO
		e = 574
		f = 0
		g = eN
		h = hh
		goto a
	}
	aih = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < aih {
		goto mC
	}
	aii = aih + -1
	*(*int32)(unsafe.Add(a, uint32(jO))) = aii
	if aii != 0 {
		goto mC
	}
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
mC:
	aij = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < aij {
		goto mD
	}
	aik = aij + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = aik
	if aik != 0 {
		goto mD
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
mD:
	ail = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < ail {
		goto mE
	}
	aim = ail + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = aim
	if aim != 0 {
		goto mE
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
mE:
	ain = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < ain {
		goto mF
	}
	aio = ain + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = aio
	if aio != 0 {
		goto mF
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
mF:
	aXn = m.G1
	aXo = *(*int32)(unsafe.Add(a, uint32(aXn)+uint32(_consts[56])))
	lE = Fn11347(m, aXo)
	a = m.M
	if lE == 0 {
		r = 1
		q = b
		s = 578
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lE
	cr = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if cr == 0 {
		E = lE
		F = b
		G = 578
		H = 0
		goto f
	}
	aip = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < aip {
		goto mG
	}
	aiq = aip + -1
	*(*int32)(unsafe.Add(a, uint32(lE))) = aiq
	if aiq != 0 {
		goto mG
	}
	m.Env.X_Py_Dealloc(m, lE)
	a = m.M
mG:
	air = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < air {
		goto AQ
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = air + 1
AQ:
	eO = Fn11351(m, cr)
	a = m.M
	if eO == 0 {
		E = cr
		F = b
		G = 578
		H = cr
		goto f
	}
	ais = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ais {
		goto mH
	}
	ait = ais + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = ait
	if ait != 0 {
		goto mH
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
mH:
	gg = Fn11352(m, eO)
	a = m.M
	if gg != 0 {
		goto AR
	}
	apd = 0
AS:
	y = apd
	z = b
	A = 578
	B = eO
	C = cr
	goto e
AR:
	aiu = m.G1
	aiv = *(*int32)(unsafe.Add(a, uint32(aiu)+uint32(_consts[317])))
	aXp = *(*int32)(unsafe.Add(a, uint32(aiu)+uint32(_consts[37])))
	eP = Fn11349(m, gg, eO, aiv, aiv, aXp)
	a = m.M
	if eP == 0 {
		apd = gg
		goto AS
	}
	if eO == cr {
		goto AT
	}
	aXq = m.G1
	aXr = m.Env.PyDict_SetItemString(m, eP, aXq+96495, cr)
	a = m.M
	if !(0 <= aXr) {
		c = gg
		d = eP
		e = 578
		f = 0
		g = eO
		h = cr
		goto a
	}
AT:
	aiw = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aiw {
		goto mI
	}
	aix = aiw + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = aix
	if aix != 0 {
		goto mI
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
mI:
	aXs = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	aXt = m.G16
	aiy = m.G1
	aiz = *(*int32)(unsafe.Add(a, uint32(aiy)+uint32(_consts[318])))
	aiA = *(*int32)(unsafe.Add(a, uint32(aiy)+uint32(_consts[42])))
	if aXs != aXt {
		goto AU
	}
	aXu = m.Env.PyDict_SetItem(m, eP, aiA, aiz)
	a = m.M
	aiB = aXu
AV:
	if 0 <= aiB {
		goto AW
	}
	aiC = 0
	c = gg
	d = eP
	e = 579
	f = aiC
	g = eO
	h = aiC
	goto a
AU:
	aXv = m.Env.PyObject_SetItem(m, eP, aiA, aiz)
	a = m.M
	aiB = aXv
	goto AV
AW:
	aXw = m.G1
	aXx = *(*int32)(unsafe.Add(a, uint32(aXw)+uint32(_consts[317])))
	jP = Fn11350(m, gg, aXx, eO, eP)
	a = m.M
	if jP == 0 {
		aiD = 0
		c = gg
		d = eP
		e = 578
		f = aiD
		g = eO
		h = aiD
		goto a
	}
	aXy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jP)
	a = m.M
	aiE = m.G1
	aXz = *(*int32)(unsafe.Add(a, uint32(aiE)+uint32(_consts[1])))
	aXA = *(*int32)(unsafe.Add(a, uint32(aiE)+uint32(_consts[317])))
	aXB = m.Env.PyDict_SetItem(m, aXz, aXA, jP)
	a = m.M
	if !(0 <= aXB) {
		c = gg
		d = eP
		e = 578
		f = 0
		g = eO
		h = jP
		goto a
	}
	aiF = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < aiF {
		goto mJ
	}
	aiG = aiF + -1
	*(*int32)(unsafe.Add(a, uint32(jP))) = aiG
	if aiG != 0 {
		goto mJ
	}
	m.Env.X_Py_Dealloc(m, jP)
	a = m.M
mJ:
	aiH = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < aiH {
		goto mK
	}
	aiI = aiH + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = aiI
	if aiI != 0 {
		goto mK
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
mK:
	aiJ = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < aiJ {
		goto mL
	}
	aiK = aiJ + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = aiK
	if aiK != 0 {
		goto mL
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
mL:
	aiL = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < aiL {
		goto mM
	}
	aiM = aiL + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = aiM
	if aiM != 0 {
		goto mM
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
mM:
	aXC = m.G1
	aXD = *(*int32)(unsafe.Add(a, uint32(aXC)+uint32(_consts[56])))
	lF = Fn11347(m, aXD)
	a = m.M
	if lF == 0 {
		r = 1
		q = b
		s = 582
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lF
	cs = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if cs != 0 {
		goto AX
	}
	apb = 0
	apc = lF
AY:
	y = apb
	z = b
	A = 582
	B = apc
	C = 0
	goto e
AX:
	aiN = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < aiN {
		goto mN
	}
	aiO = aiN + -1
	*(*int32)(unsafe.Add(a, uint32(lF))) = aiO
	if aiO != 0 {
		goto mN
	}
	m.Env.X_Py_Dealloc(m, lF)
	a = m.M
mN:
	aiP = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aiP {
		goto AZ
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = aiP + 1
AZ:
	gh = Fn11351(m, cs)
	a = m.M
	if gh == 0 {
		apb = cs
		apc = cs
		goto AY
	}
	aiQ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aiQ {
		goto mO
	}
	aiR = aiQ + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = aiR
	if aiR != 0 {
		goto mO
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
mO:
	hX = Fn11352(m, gh)
	a = m.M
	if hX != 0 {
		goto A0
	}
	aiS = 0
	ao9 = aiS
	apa = aiS
A1:
	c = cs
	d = gh
	e = 582
	f = ao9
	g = apa
	h = 0
	goto a
A0:
	aiT = m.G1
	aiU = *(*int32)(unsafe.Add(a, uint32(aiT)+uint32(_consts[319])))
	aXE = *(*int32)(unsafe.Add(a, uint32(aiT)+uint32(_consts[37])))
	gi = Fn11349(m, hX, gh, aiU, aiU, aXE)
	a = m.M
	if gi == 0 {
		ao9 = 0
		apa = hX
		goto A1
	}
	if gh == cs {
		goto mP
	}
	aXF = m.G1
	aXG = m.Env.PyDict_SetItemString(m, gi, aXF+96495, cs)
	a = m.M
	if 0 <= aXG {
		goto mP
	}
	rz = cs
	rA = 0
mQ:
	c = rz
	d = gh
	e = 582
	f = rA
	g = hX
	h = gi
	goto a
mP:
	aiV = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aiV {
		goto mR
	}
	aiW = aiV + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = aiW
	if aiW != 0 {
		goto mR
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
mR:
	aXH = *(*int32)(unsafe.Add(a, uint32(gi)+4))
	aXI = m.G16
	aiX = m.G1
	aiY = *(*int32)(unsafe.Add(a, uint32(aiX)+uint32(_consts[320])))
	aiZ = *(*int32)(unsafe.Add(a, uint32(aiX)+uint32(_consts[42])))
	if aXH != aXI {
		goto A2
	}
	aXJ = m.Env.PyDict_SetItem(m, gi, aiZ, aiY)
	a = m.M
	ai0 = aXJ
A3:
	if 0 <= ai0 {
		goto A4
	}
	ai1 = 0
	c = ai1
	d = gh
	e = 583
	f = ai1
	g = hX
	h = gi
	goto a
A2:
	aXK = m.Env.PyObject_SetItem(m, gi, aiZ, aiY)
	a = m.M
	ai0 = aXK
	goto A3
A4:
	aXL = m.G1
	aXM = *(*int32)(unsafe.Add(a, uint32(aXL)+uint32(_consts[319])))
	jQ = Fn11350(m, hX, aXM, gh, gi)
	a = m.M
	if jQ == 0 {
		ai2 = 0
		rz = ai2
		rA = ai2
		goto mQ
	}
	aXN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jQ)
	a = m.M
	ai3 = m.G1
	aXO = *(*int32)(unsafe.Add(a, uint32(ai3)+uint32(_consts[1])))
	aXP = *(*int32)(unsafe.Add(a, uint32(ai3)+uint32(_consts[319])))
	aXQ = m.Env.PyDict_SetItem(m, aXO, aXP, jQ)
	a = m.M
	if !(0 <= aXQ) {
		rz = jQ
		rA = 0
		goto mQ
	}
	ai4 = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < ai4 {
		goto mS
	}
	ai5 = ai4 + -1
	*(*int32)(unsafe.Add(a, uint32(jQ))) = ai5
	if ai5 != 0 {
		goto mS
	}
	m.Env.X_Py_Dealloc(m, jQ)
	a = m.M
mS:
	ai6 = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < ai6 {
		goto mT
	}
	ai7 = ai6 + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = ai7
	if ai7 != 0 {
		goto mT
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
mT:
	ai8 = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < ai8 {
		goto mU
	}
	ai9 = ai8 + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = ai9
	if ai9 != 0 {
		goto mU
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
mU:
	aja = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < aja {
		goto mV
	}
	ajb = aja + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = ajb
	if ajb != 0 {
		goto mV
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
mV:
	aXR = m.G1
	aXS = *(*int32)(unsafe.Add(a, uint32(aXR)+uint32(_consts[56])))
	lG = Fn11347(m, aXS)
	a = m.M
	if lG == 0 {
		r = 1
		q = b
		s = 586
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lG
	bn = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bn != 0 {
		goto A5
	}
	ajc = 0
	ao5 = lG
	ao6 = ajc
	ao7 = ajc
A6:
	ao8 = 0
	c = ao8
	d = ao5
	e = 586
	f = ao6
	g = ao7
	h = ao8
	goto a
A5:
	ajd = *(*int32)(unsafe.Add(a, uint32(lG)))
	if 1073741823 < ajd {
		goto mW
	}
	aje = ajd + -1
	*(*int32)(unsafe.Add(a, uint32(lG))) = aje
	if aje != 0 {
		goto mW
	}
	m.Env.X_Py_Dealloc(m, lG)
	a = m.M
mW:
	ajf = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ajf {
		goto A7
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ajf + 1
A7:
	fr = Fn11351(m, bn)
	a = m.M
	if fr == 0 {
		ao5 = bn
		ao6 = 0
		ao7 = bn
		goto A6
	}
	ajg = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ajg {
		goto mX
	}
	ajh = ajg + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ajh
	if ajh != 0 {
		goto mX
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
mX:
	hY = Fn11352(m, fr)
	a = m.M
	if hY == 0 {
		y = 0
		z = b
		A = 586
		B = bn
		C = fr
		goto e
	}
	aji = m.G1
	ajj = *(*int32)(unsafe.Add(a, uint32(aji)+uint32(_consts[321])))
	aXT = *(*int32)(unsafe.Add(a, uint32(aji)+uint32(_consts[37])))
	gj = Fn11349(m, hY, fr, ajj, ajj, aXT)
	a = m.M
	if gj == 0 {
		ajk = 0
		c = ajk
		d = hY
		e = 586
		f = ajk
		g = bn
		h = fr
		goto a
	}
	if fr == bn {
		goto mY
	}
	aXU = m.G1
	aXV = m.Env.PyDict_SetItemString(m, gj, aXU+96495, bn)
	a = m.M
	if 0 <= aXV {
		goto mY
	}
	rx = 0
	ry = bn
mZ:
	c = gj
	d = hY
	e = 586
	f = rx
	g = ry
	h = fr
	goto a
mY:
	ajl = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ajl {
		goto m0
	}
	ajm = ajl + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ajm
	if ajm != 0 {
		goto m0
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
m0:
	aXW = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	aXX = m.G16
	ajn = m.G1
	ajo = *(*int32)(unsafe.Add(a, uint32(ajn)+uint32(_consts[322])))
	ajp = *(*int32)(unsafe.Add(a, uint32(ajn)+uint32(_consts[42])))
	if aXW != aXX {
		goto A8
	}
	aXY = m.Env.PyDict_SetItem(m, gj, ajp, ajo)
	a = m.M
	ajq = aXY
A9:
	if 0 <= ajq {
		goto Ba
	}
	ajr = 0
	c = gj
	d = hY
	e = 587
	f = ajr
	g = ajr
	h = fr
	goto a
A8:
	aXZ = m.Env.PyObject_SetItem(m, gj, ajp, ajo)
	a = m.M
	ajq = aXZ
	goto A9
Ba:
	aX0 = m.G1
	aX1 = *(*int32)(unsafe.Add(a, uint32(aX0)+uint32(_consts[321])))
	jR = Fn11350(m, hY, aX1, fr, gj)
	a = m.M
	if jR == 0 {
		ajs = 0
		rx = ajs
		ry = ajs
		goto mZ
	}
	aX2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jR)
	a = m.M
	ajt = m.G1
	aX3 = *(*int32)(unsafe.Add(a, uint32(ajt)+uint32(_consts[1])))
	aX4 = *(*int32)(unsafe.Add(a, uint32(ajt)+uint32(_consts[321])))
	aX5 = m.Env.PyDict_SetItem(m, aX3, aX4, jR)
	a = m.M
	if !(0 <= aX5) {
		rx = 0
		ry = jR
		goto mZ
	}
	aju = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < aju {
		goto m1
	}
	ajv = aju + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = ajv
	if ajv != 0 {
		goto m1
	}
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
m1:
	ajw = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < ajw {
		goto m2
	}
	ajx = ajw + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = ajx
	if ajx != 0 {
		goto m2
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
m2:
	ajy = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < ajy {
		goto m3
	}
	ajz = ajy + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = ajz
	if ajz != 0 {
		goto m3
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
m3:
	ajA = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < ajA {
		goto m4
	}
	ajB = ajA + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = ajB
	if ajB != 0 {
		goto m4
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
m4:
	aX6 = m.G1
	aX7 = *(*int32)(unsafe.Add(a, uint32(aX6)+uint32(_consts[56])))
	lH = Fn11347(m, aX7)
	a = m.M
	if lH == 0 {
		r = 1
		q = b
		s = 590
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lH
	ct = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ct == 0 {
		ab = b
		ac = 590
		ad = lH
		goto g
	}
	ajC = *(*int32)(unsafe.Add(a, uint32(lH)))
	if 1073741823 < ajC {
		goto m5
	}
	ajD = ajC + -1
	*(*int32)(unsafe.Add(a, uint32(lH))) = ajD
	if ajD != 0 {
		goto m5
	}
	m.Env.X_Py_Dealloc(m, lH)
	a = m.M
m5:
	ajE = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ajE {
		goto Bb
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = ajE + 1
Bb:
	eQ = Fn11351(m, ct)
	a = m.M
	if eQ == 0 {
		rj = 0
		c = rj
		d = ct
		e = 590
		f = rj
		g = rj
		h = ct
		goto a
	}
	ajF = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ajF {
		goto m6
	}
	ajG = ajF + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ajG
	if ajG != 0 {
		goto m6
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
m6:
	hi = Fn11352(m, eQ)
	a = m.M
	if hi == 0 {
		rk = 0
		c = eQ
		d = ct
		e = 590
		f = rk
		g = rk
		h = rk
		goto a
	}
	ajH = m.G1
	ajI = *(*int32)(unsafe.Add(a, uint32(ajH)+uint32(_consts[323])))
	aX8 = *(*int32)(unsafe.Add(a, uint32(ajH)+uint32(_consts[37])))
	eR = Fn11349(m, hi, eQ, ajI, ajI, aX8)
	a = m.M
	if eR != 0 {
		goto Bc
	}
	ajJ = 0
	ao3 = ajJ
	ao4 = ajJ
Bd:
	c = eQ
	d = ct
	e = 590
	f = ao3
	g = ao4
	h = hi
	goto a
Bc:
	if eQ == ct {
		goto Be
	}
	aX9 = m.G1
	aYa = m.Env.PyDict_SetItemString(m, eR, aX9+96495, ct)
	a = m.M
	if !(0 <= aYa) {
		ao3 = 0
		ao4 = eR
		goto Bd
	}
Be:
	ajK = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ajK {
		goto m7
	}
	ajL = ajK + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ajL
	if ajL != 0 {
		goto m7
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
m7:
	aYb = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	aYc = m.G16
	ajM = m.G1
	ajN = *(*int32)(unsafe.Add(a, uint32(ajM)+uint32(_consts[324])))
	ajO = *(*int32)(unsafe.Add(a, uint32(ajM)+uint32(_consts[42])))
	if aYb != aYc {
		goto Bf
	}
	aYd = m.Env.PyDict_SetItem(m, eR, ajO, ajN)
	a = m.M
	ajP = aYd
Bg:
	if 0 <= ajP {
		goto Bh
	}
	y = eQ
	z = b
	A = 591
	B = eR
	C = hi
	goto e
Bf:
	aYe = m.Env.PyObject_SetItem(m, eR, ajO, ajN)
	a = m.M
	ajP = aYe
	goto Bg
Bh:
	aYf = m.G1
	aYg = *(*int32)(unsafe.Add(a, uint32(aYf)+uint32(_consts[323])))
	jS = Fn11350(m, hi, aYg, eQ, eR)
	a = m.M
	if jS == 0 {
		y = eQ
		z = b
		A = 590
		B = eR
		C = hi
		goto e
	}
	aYh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jS)
	a = m.M
	ajQ = m.G1
	aYi = *(*int32)(unsafe.Add(a, uint32(ajQ)+uint32(_consts[1])))
	aYj = *(*int32)(unsafe.Add(a, uint32(ajQ)+uint32(_consts[323])))
	aYk = m.Env.PyDict_SetItem(m, aYi, aYj, jS)
	a = m.M
	if !(0 <= aYk) {
		c = eQ
		d = jS
		e = 590
		f = 0
		g = eR
		h = hi
		goto a
	}
	ajR = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < ajR {
		goto m8
	}
	ajS = ajR + -1
	*(*int32)(unsafe.Add(a, uint32(jS))) = ajS
	if ajS != 0 {
		goto m8
	}
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
m8:
	ajT = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < ajT {
		goto m9
	}
	ajU = ajT + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = ajU
	if ajU != 0 {
		goto m9
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
m9:
	ajV = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < ajV {
		goto na
	}
	ajW = ajV + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = ajW
	if ajW != 0 {
		goto na
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
na:
	ajX = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < ajX {
		goto nb
	}
	ajY = ajX + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = ajY
	if ajY != 0 {
		goto nb
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
nb:
	aYl = m.G1
	aYm = *(*int32)(unsafe.Add(a, uint32(aYl)+uint32(_consts[56])))
	lI = Fn11347(m, aYm)
	a = m.M
	if lI == 0 {
		r = 1
		q = b
		s = 594
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lI
	cu = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if cu == 0 {
		E = lI
		F = b
		G = 594
		H = 0
		goto f
	}
	ajZ = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < ajZ {
		goto nc
	}
	aj0 = ajZ + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = aj0
	if aj0 != 0 {
		goto nc
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
nc:
	aj1 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aj1 {
		goto Bi
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = aj1 + 1
Bi:
	eS = Fn11351(m, cu)
	a = m.M
	if eS == 0 {
		E = cu
		F = b
		G = 594
		H = cu
		goto f
	}
	aj2 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aj2 {
		goto nd
	}
	aj3 = aj2 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = aj3
	if aj3 != 0 {
		goto nd
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
nd:
	gk = Fn11352(m, eS)
	a = m.M
	if gk != 0 {
		goto Bj
	}
	ao2 = 0
Bk:
	y = ao2
	z = b
	A = 594
	B = eS
	C = cu
	goto e
Bj:
	aj4 = m.G1
	aj5 = *(*int32)(unsafe.Add(a, uint32(aj4)+uint32(_consts[325])))
	aYn = *(*int32)(unsafe.Add(a, uint32(aj4)+uint32(_consts[37])))
	eT = Fn11349(m, gk, eS, aj5, aj5, aYn)
	a = m.M
	if eT == 0 {
		ao2 = gk
		goto Bk
	}
	if eS == cu {
		goto Bl
	}
	aYo = m.G1
	aYp = m.Env.PyDict_SetItemString(m, eT, aYo+96495, cu)
	a = m.M
	if !(0 <= aYp) {
		c = gk
		d = eT
		e = 594
		f = 0
		g = eS
		h = cu
		goto a
	}
Bl:
	aj6 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aj6 {
		goto ne
	}
	aj7 = aj6 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = aj7
	if aj7 != 0 {
		goto ne
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
ne:
	aYq = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	aYr = m.G16
	aj8 = m.G1
	aj9 = *(*int32)(unsafe.Add(a, uint32(aj8)+uint32(_consts[326])))
	aka = *(*int32)(unsafe.Add(a, uint32(aj8)+uint32(_consts[42])))
	if aYq != aYr {
		goto Bm
	}
	aYs = m.Env.PyDict_SetItem(m, eT, aka, aj9)
	a = m.M
	akb = aYs
Bn:
	if 0 <= akb {
		goto Bo
	}
	akc = 0
	c = gk
	d = eT
	e = 595
	f = akc
	g = eS
	h = akc
	goto a
Bm:
	aYt = m.Env.PyObject_SetItem(m, eT, aka, aj9)
	a = m.M
	akb = aYt
	goto Bn
Bo:
	aYu = m.G1
	aYv = *(*int32)(unsafe.Add(a, uint32(aYu)+uint32(_consts[325])))
	jT = Fn11350(m, gk, aYv, eS, eT)
	a = m.M
	if jT == 0 {
		akd = 0
		c = gk
		d = eT
		e = 594
		f = akd
		g = eS
		h = akd
		goto a
	}
	aYw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jT)
	a = m.M
	ake = m.G1
	aYx = *(*int32)(unsafe.Add(a, uint32(ake)+uint32(_consts[1])))
	aYy = *(*int32)(unsafe.Add(a, uint32(ake)+uint32(_consts[325])))
	aYz = m.Env.PyDict_SetItem(m, aYx, aYy, jT)
	a = m.M
	if !(0 <= aYz) {
		c = gk
		d = eT
		e = 594
		f = 0
		g = eS
		h = jT
		goto a
	}
	akf = *(*int32)(unsafe.Add(a, uint32(jT)))
	if 1073741823 < akf {
		goto nf
	}
	akg = akf + -1
	*(*int32)(unsafe.Add(a, uint32(jT))) = akg
	if akg != 0 {
		goto nf
	}
	m.Env.X_Py_Dealloc(m, jT)
	a = m.M
nf:
	akh = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < akh {
		goto ng
	}
	aki = akh + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = aki
	if aki != 0 {
		goto ng
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
ng:
	akj = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < akj {
		goto nh
	}
	akk = akj + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = akk
	if akk != 0 {
		goto nh
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
nh:
	akl = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < akl {
		goto ni
	}
	akm = akl + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = akm
	if akm != 0 {
		goto ni
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
ni:
	aYA = m.G1
	aYB = *(*int32)(unsafe.Add(a, uint32(aYA)+uint32(_consts[56])))
	lJ = Fn11347(m, aYB)
	a = m.M
	if lJ == 0 {
		r = 1
		q = b
		s = 598
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lJ
	cv = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if cv != 0 {
		goto Bp
	}
	ao0 = 0
	ao1 = lJ
Bq:
	y = ao0
	z = b
	A = 598
	B = ao1
	C = 0
	goto e
Bp:
	akn = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < akn {
		goto nj
	}
	ako = akn + -1
	*(*int32)(unsafe.Add(a, uint32(lJ))) = ako
	if ako != 0 {
		goto nj
	}
	m.Env.X_Py_Dealloc(m, lJ)
	a = m.M
nj:
	akp = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < akp {
		goto Br
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = akp + 1
Br:
	gl = Fn11351(m, cv)
	a = m.M
	if gl == 0 {
		ao0 = cv
		ao1 = cv
		goto Bq
	}
	akq = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < akq {
		goto nk
	}
	akr = akq + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = akr
	if akr != 0 {
		goto nk
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
nk:
	hZ = Fn11352(m, gl)
	a = m.M
	if hZ != 0 {
		goto Bs
	}
	aks = 0
	aoY = aks
	aoZ = aks
Bt:
	c = cv
	d = gl
	e = 598
	f = aoY
	g = aoZ
	h = 0
	goto a
Bs:
	akt = m.G1
	aku = *(*int32)(unsafe.Add(a, uint32(akt)+uint32(_consts[327])))
	aYC = *(*int32)(unsafe.Add(a, uint32(akt)+uint32(_consts[37])))
	gm = Fn11349(m, hZ, gl, aku, aku, aYC)
	a = m.M
	if gm == 0 {
		aoY = 0
		aoZ = hZ
		goto Bt
	}
	if gl == cv {
		goto nl
	}
	aYD = m.G1
	aYE = m.Env.PyDict_SetItemString(m, gm, aYD+96495, cv)
	a = m.M
	if 0 <= aYE {
		goto nl
	}
	rv = cv
	rw = 0
nm:
	c = rv
	d = gl
	e = 598
	f = rw
	g = hZ
	h = gm
	goto a
nl:
	akv = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < akv {
		goto nn
	}
	akw = akv + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = akw
	if akw != 0 {
		goto nn
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
nn:
	aYF = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	aYG = m.G16
	akx = m.G1
	aky = *(*int32)(unsafe.Add(a, uint32(akx)+uint32(_consts[328])))
	akz = *(*int32)(unsafe.Add(a, uint32(akx)+uint32(_consts[42])))
	if aYF != aYG {
		goto Bu
	}
	aYH = m.Env.PyDict_SetItem(m, gm, akz, aky)
	a = m.M
	akA = aYH
Bv:
	if 0 <= akA {
		goto Bw
	}
	akB = 0
	c = akB
	d = gl
	e = 599
	f = akB
	g = hZ
	h = gm
	goto a
Bu:
	aYI = m.Env.PyObject_SetItem(m, gm, akz, aky)
	a = m.M
	akA = aYI
	goto Bv
Bw:
	aYJ = m.G1
	aYK = *(*int32)(unsafe.Add(a, uint32(aYJ)+uint32(_consts[327])))
	jU = Fn11350(m, hZ, aYK, gl, gm)
	a = m.M
	if jU == 0 {
		akC = 0
		rv = akC
		rw = akC
		goto nm
	}
	aYL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jU)
	a = m.M
	akD = m.G1
	aYM = *(*int32)(unsafe.Add(a, uint32(akD)+uint32(_consts[1])))
	aYN = *(*int32)(unsafe.Add(a, uint32(akD)+uint32(_consts[327])))
	aYO = m.Env.PyDict_SetItem(m, aYM, aYN, jU)
	a = m.M
	if !(0 <= aYO) {
		rv = jU
		rw = 0
		goto nm
	}
	akE = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < akE {
		goto no
	}
	akF = akE + -1
	*(*int32)(unsafe.Add(a, uint32(jU))) = akF
	if akF != 0 {
		goto no
	}
	m.Env.X_Py_Dealloc(m, jU)
	a = m.M
no:
	akG = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < akG {
		goto np
	}
	akH = akG + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = akH
	if akH != 0 {
		goto np
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
np:
	akI = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < akI {
		goto nq
	}
	akJ = akI + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = akJ
	if akJ != 0 {
		goto nq
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
nq:
	akK = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < akK {
		goto nr
	}
	akL = akK + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = akL
	if akL != 0 {
		goto nr
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
nr:
	aYP = m.G1
	aYQ = *(*int32)(unsafe.Add(a, uint32(aYP)+uint32(_consts[56])))
	lK = Fn11347(m, aYQ)
	a = m.M
	if lK == 0 {
		r = 1
		q = b
		s = 602
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lK
	bo = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bo != 0 {
		goto Bx
	}
	akM = 0
	aoU = lK
	aoV = akM
	aoW = akM
By:
	aoX = 0
	c = aoX
	d = aoU
	e = 602
	f = aoV
	g = aoW
	h = aoX
	goto a
Bx:
	akN = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < akN {
		goto ns
	}
	akO = akN + -1
	*(*int32)(unsafe.Add(a, uint32(lK))) = akO
	if akO != 0 {
		goto ns
	}
	m.Env.X_Py_Dealloc(m, lK)
	a = m.M
ns:
	akP = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < akP {
		goto Bz
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = akP + 1
Bz:
	fs = Fn11351(m, bo)
	a = m.M
	if fs == 0 {
		aoU = bo
		aoV = 0
		aoW = bo
		goto By
	}
	akQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < akQ {
		goto nt
	}
	akR = akQ + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = akR
	if akR != 0 {
		goto nt
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
nt:
	h0 = Fn11352(m, fs)
	a = m.M
	if h0 == 0 {
		y = 0
		z = b
		A = 602
		B = bo
		C = fs
		goto e
	}
	akS = m.G1
	akT = *(*int32)(unsafe.Add(a, uint32(akS)+uint32(_consts[329])))
	aYR = *(*int32)(unsafe.Add(a, uint32(akS)+uint32(_consts[37])))
	gn = Fn11349(m, h0, fs, akT, akT, aYR)
	a = m.M
	if gn == 0 {
		akU = 0
		c = akU
		d = h0
		e = 602
		f = akU
		g = bo
		h = fs
		goto a
	}
	if fs == bo {
		goto nu
	}
	aYS = m.G1
	aYT = m.Env.PyDict_SetItemString(m, gn, aYS+96495, bo)
	a = m.M
	if 0 <= aYT {
		goto nu
	}
	rt = 0
	ru = bo
nv:
	c = gn
	d = h0
	e = 602
	f = rt
	g = ru
	h = fs
	goto a
nu:
	akV = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < akV {
		goto nw
	}
	akW = akV + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = akW
	if akW != 0 {
		goto nw
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
nw:
	aYU = *(*int32)(unsafe.Add(a, uint32(gn)+4))
	aYV = m.G16
	akX = m.G1
	akY = *(*int32)(unsafe.Add(a, uint32(akX)+uint32(_consts[330])))
	akZ = *(*int32)(unsafe.Add(a, uint32(akX)+uint32(_consts[42])))
	if aYU != aYV {
		goto BA
	}
	aYW = m.Env.PyDict_SetItem(m, gn, akZ, akY)
	a = m.M
	ak0 = aYW
BB:
	if 0 <= ak0 {
		goto BC
	}
	ak1 = 0
	c = gn
	d = h0
	e = 603
	f = ak1
	g = ak1
	h = fs
	goto a
BA:
	aYX = m.Env.PyObject_SetItem(m, gn, akZ, akY)
	a = m.M
	ak0 = aYX
	goto BB
BC:
	aYY = m.G1
	aYZ = *(*int32)(unsafe.Add(a, uint32(aYY)+uint32(_consts[329])))
	jV = Fn11350(m, h0, aYZ, fs, gn)
	a = m.M
	if jV == 0 {
		ak2 = 0
		rt = ak2
		ru = ak2
		goto nv
	}
	aY0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jV)
	a = m.M
	ak3 = m.G1
	aY1 = *(*int32)(unsafe.Add(a, uint32(ak3)+uint32(_consts[1])))
	aY2 = *(*int32)(unsafe.Add(a, uint32(ak3)+uint32(_consts[329])))
	aY3 = m.Env.PyDict_SetItem(m, aY1, aY2, jV)
	a = m.M
	if !(0 <= aY3) {
		rt = 0
		ru = jV
		goto nv
	}
	ak4 = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < ak4 {
		goto nx
	}
	ak5 = ak4 + -1
	*(*int32)(unsafe.Add(a, uint32(jV))) = ak5
	if ak5 != 0 {
		goto nx
	}
	m.Env.X_Py_Dealloc(m, jV)
	a = m.M
nx:
	ak6 = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < ak6 {
		goto ny
	}
	ak7 = ak6 + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = ak7
	if ak7 != 0 {
		goto ny
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
ny:
	ak8 = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < ak8 {
		goto nz
	}
	ak9 = ak8 + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = ak9
	if ak9 != 0 {
		goto nz
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
nz:
	ala = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < ala {
		goto nA
	}
	alb = ala + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = alb
	if alb != 0 {
		goto nA
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
nA:
	aY4 = m.G1
	aY5 = *(*int32)(unsafe.Add(a, uint32(aY4)+uint32(_consts[56])))
	lL = Fn11347(m, aY5)
	a = m.M
	if lL == 0 {
		r = 1
		q = b
		s = 606
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lL
	cw = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if cw == 0 {
		ab = b
		ac = 606
		ad = lL
		goto g
	}
	alc = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < alc {
		goto nB
	}
	ald = alc + -1
	*(*int32)(unsafe.Add(a, uint32(lL))) = ald
	if ald != 0 {
		goto nB
	}
	m.Env.X_Py_Dealloc(m, lL)
	a = m.M
nB:
	ale = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ale {
		goto BD
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = ale + 1
BD:
	dX = Fn11351(m, cw)
	a = m.M
	if dX == 0 {
		rl = 0
		c = rl
		d = cw
		e = 606
		f = rl
		g = rl
		h = cw
		goto a
	}
	alf = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < alf {
		goto nC
	}
	alg = alf + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = alg
	if alg != 0 {
		goto nC
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
nC:
	gp = Fn11352(m, dX)
	a = m.M
	if gp == 0 {
		rm = 0
		c = dX
		d = cw
		e = 606
		f = rm
		g = rm
		h = rm
		goto a
	}
	alh = m.G1
	ali = *(*int32)(unsafe.Add(a, uint32(alh)+uint32(_consts[331])))
	aY6 = *(*int32)(unsafe.Add(a, uint32(alh)+uint32(_consts[37])))
	bp = Fn11349(m, gp, dX, ali, ali, aY6)
	a = m.M
	if bp != 0 {
		goto BE
	}
	alj = 0
	aoS = alj
	aoT = alj
BF:
	c = dX
	d = cw
	e = 606
	f = aoS
	g = aoT
	h = gp
	goto a
BE:
	if dX == cw {
		goto BG
	}
	aY7 = m.G1
	aY8 = m.Env.PyDict_SetItemString(m, bp, aY7+96495, cw)
	a = m.M
	if !(0 <= aY8) {
		aoS = 0
		aoT = bp
		goto BF
	}
BG:
	alk = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < alk {
		goto nD
	}
	all = alk + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = all
	if all != 0 {
		goto nD
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
nD:
	aY9 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	aZa = m.G16
	alm = m.G1
	aln = *(*int32)(unsafe.Add(a, uint32(alm)+uint32(_consts[332])))
	alo = *(*int32)(unsafe.Add(a, uint32(alm)+uint32(_consts[40])))
	if aY9 != aZa {
		goto BH
	}
	aZb = m.Env.PyDict_SetItem(m, bp, alo, aln)
	a = m.M
	alp = aZb
BI:
	if 0 <= alp {
		goto BJ
	}
	y = dX
	z = b
	A = 607
	B = bp
	C = gp
	goto e
BH:
	aZc = m.Env.PyObject_SetItem(m, bp, alo, aln)
	a = m.M
	alp = aZc
	goto BI
BJ:
	aZd = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	aZe = m.G16
	alq = m.G1
	alr = *(*int32)(unsafe.Add(a, uint32(alq)+uint32(_consts[333])))
	als = *(*int32)(unsafe.Add(a, uint32(alq)+uint32(_consts[42])))
	if aZd != aZe {
		goto BK
	}
	aZf = m.Env.PyDict_SetItem(m, bp, als, alr)
	a = m.M
	alt = aZf
BL:
	if 0 <= alt {
		goto BM
	}
	y = dX
	z = b
	A = 608
	B = bp
	C = gp
	goto e
BK:
	aZg = m.Env.PyObject_SetItem(m, bp, als, alr)
	a = m.M
	alt = aZg
	goto BL
BM:
	aZh = m.G1
	aZi = *(*int32)(unsafe.Add(a, uint32(aZh)+uint32(_consts[331])))
	jW = Fn11350(m, gp, aZi, dX, bp)
	a = m.M
	if jW == 0 {
		y = dX
		z = b
		A = 606
		B = bp
		C = gp
		goto e
	}
	aZj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jW)
	a = m.M
	alu = m.G1
	aZk = *(*int32)(unsafe.Add(a, uint32(alu)+uint32(_consts[1])))
	aZl = *(*int32)(unsafe.Add(a, uint32(alu)+uint32(_consts[331])))
	aZm = m.Env.PyDict_SetItem(m, aZk, aZl, jW)
	a = m.M
	if !(0 <= aZm) {
		c = dX
		d = jW
		e = 606
		f = 0
		g = bp
		h = gp
		goto a
	}
	alv = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < alv {
		goto nE
	}
	alw = alv + -1
	*(*int32)(unsafe.Add(a, uint32(jW))) = alw
	if alw != 0 {
		goto nE
	}
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
nE:
	alx = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < alx {
		goto nF
	}
	aly = alx + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = aly
	if aly != 0 {
		goto nF
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
nF:
	alz = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < alz {
		goto nG
	}
	alA = alz + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = alA
	if alA != 0 {
		goto nG
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
nG:
	alB = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < alB {
		goto nH
	}
	alC = alB + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = alC
	if alC != 0 {
		goto nH
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
nH:
	aZn = m.G1
	aZo = *(*int32)(unsafe.Add(a, uint32(aZn)+uint32(_consts[56])))
	lM = Fn11347(m, aZo)
	a = m.M
	if lM == 0 {
		r = 1
		q = b
		s = 611
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lM
	cx = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if cx == 0 {
		E = lM
		F = b
		G = 611
		H = 0
		goto f
	}
	alD = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < alD {
		goto nI
	}
	alE = alD + -1
	*(*int32)(unsafe.Add(a, uint32(lM))) = alE
	if alE != 0 {
		goto nI
	}
	m.Env.X_Py_Dealloc(m, lM)
	a = m.M
nI:
	alF = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < alF {
		goto BN
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = alF + 1
BN:
	dY = Fn11351(m, cx)
	a = m.M
	if dY == 0 {
		E = cx
		F = b
		G = 611
		H = cx
		goto f
	}
	alG = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < alG {
		goto nJ
	}
	alH = alG + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = alH
	if alH != 0 {
		goto nJ
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
nJ:
	ft = Fn11352(m, dY)
	a = m.M
	if ft != 0 {
		goto BO
	}
	aoR = 0
BP:
	y = aoR
	z = b
	A = 611
	B = dY
	C = cx
	goto e
BO:
	alI = m.G1
	alJ = *(*int32)(unsafe.Add(a, uint32(alI)+uint32(_consts[334])))
	aZp = *(*int32)(unsafe.Add(a, uint32(alI)+uint32(_consts[37])))
	bq = Fn11349(m, ft, dY, alJ, alJ, aZp)
	a = m.M
	if bq == 0 {
		aoR = ft
		goto BP
	}
	if dY == cx {
		goto BQ
	}
	aZq = m.G1
	aZr = m.Env.PyDict_SetItemString(m, bq, aZq+96495, cx)
	a = m.M
	if !(0 <= aZr) {
		c = ft
		d = bq
		e = 611
		f = 0
		g = dY
		h = cx
		goto a
	}
BQ:
	alK = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < alK {
		goto nK
	}
	alL = alK + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = alL
	if alL != 0 {
		goto nK
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
nK:
	aZs = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	aZt = m.G16
	alM = m.G1
	alN = *(*int32)(unsafe.Add(a, uint32(alM)+uint32(_consts[335])))
	alO = *(*int32)(unsafe.Add(a, uint32(alM)+uint32(_consts[40])))
	if aZs != aZt {
		goto BR
	}
	aZu = m.Env.PyDict_SetItem(m, bq, alO, alN)
	a = m.M
	alP = aZu
BS:
	if 0 <= alP {
		goto BT
	}
	alQ = 0
	c = ft
	d = bq
	e = 612
	f = alQ
	g = dY
	h = alQ
	goto a
BR:
	aZv = m.Env.PyObject_SetItem(m, bq, alO, alN)
	a = m.M
	alP = aZv
	goto BS
BT:
	aZw = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	aZx = m.G16
	alR = m.G1
	alS = *(*int32)(unsafe.Add(a, uint32(alR)+uint32(_consts[336])))
	alT = *(*int32)(unsafe.Add(a, uint32(alR)+uint32(_consts[42])))
	if aZw != aZx {
		goto BU
	}
	aZy = m.Env.PyDict_SetItem(m, bq, alT, alS)
	a = m.M
	alU = aZy
BV:
	if 0 <= alU {
		goto BW
	}
	alV = 0
	c = ft
	d = bq
	e = 613
	f = alV
	g = dY
	h = alV
	goto a
BU:
	aZz = m.Env.PyObject_SetItem(m, bq, alT, alS)
	a = m.M
	alU = aZz
	goto BV
BW:
	aZA = m.G1
	aZB = *(*int32)(unsafe.Add(a, uint32(aZA)+uint32(_consts[334])))
	jX = Fn11350(m, ft, aZB, dY, bq)
	a = m.M
	if jX == 0 {
		alW = 0
		c = ft
		d = bq
		e = 611
		f = alW
		g = dY
		h = alW
		goto a
	}
	aZC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jX)
	a = m.M
	alX = m.G1
	aZD = *(*int32)(unsafe.Add(a, uint32(alX)+uint32(_consts[1])))
	aZE = *(*int32)(unsafe.Add(a, uint32(alX)+uint32(_consts[334])))
	aZF = m.Env.PyDict_SetItem(m, aZD, aZE, jX)
	a = m.M
	if !(0 <= aZF) {
		c = ft
		d = bq
		e = 611
		f = 0
		g = dY
		h = jX
		goto a
	}
	alY = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < alY {
		goto nL
	}
	alZ = alY + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = alZ
	if alZ != 0 {
		goto nL
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
nL:
	al0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < al0 {
		goto nM
	}
	al1 = al0 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = al1
	if al1 != 0 {
		goto nM
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
nM:
	al2 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < al2 {
		goto nN
	}
	al3 = al2 + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = al3
	if al3 != 0 {
		goto nN
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
nN:
	al4 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < al4 {
		goto nO
	}
	al5 = al4 + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = al5
	if al5 != 0 {
		goto nO
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
nO:
	aZG = m.G1
	aZH = *(*int32)(unsafe.Add(a, uint32(aZG)+uint32(_consts[56])))
	lN = Fn11347(m, aZH)
	a = m.M
	if lN == 0 {
		r = 1
		q = b
		s = 616
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lN
	cy = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if cy != 0 {
		goto BX
	}
	aoP = 0
	aoQ = lN
BY:
	y = aoP
	z = b
	A = 616
	B = aoQ
	C = 0
	goto e
BX:
	al6 = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < al6 {
		goto nP
	}
	al7 = al6 + -1
	*(*int32)(unsafe.Add(a, uint32(lN))) = al7
	if al7 != 0 {
		goto nP
	}
	m.Env.X_Py_Dealloc(m, lN)
	a = m.M
nP:
	al8 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < al8 {
		goto BZ
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = al8 + 1
BZ:
	fu = Fn11351(m, cy)
	a = m.M
	if fu == 0 {
		aoP = cy
		aoQ = cy
		goto BY
	}
	al9 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < al9 {
		goto nQ
	}
	ama = al9 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ama
	if ama != 0 {
		goto nQ
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
nQ:
	hj = Fn11352(m, fu)
	a = m.M
	if hj != 0 {
		goto B0
	}
	amb = 0
	aoN = amb
	aoO = amb
B1:
	c = cy
	d = fu
	e = 616
	f = aoN
	g = aoO
	h = 0
	goto a
B0:
	amc = m.G1
	amd = *(*int32)(unsafe.Add(a, uint32(amc)+uint32(_consts[337])))
	aZI = *(*int32)(unsafe.Add(a, uint32(amc)+uint32(_consts[37])))
	c8 = Fn11349(m, hj, fu, amd, amd, aZI)
	a = m.M
	if c8 == 0 {
		aoN = 0
		aoO = hj
		goto B1
	}
	if fu == cy {
		goto nR
	}
	aZJ = m.G1
	aZK = m.Env.PyDict_SetItemString(m, c8, aZJ+96495, cy)
	a = m.M
	if 0 <= aZK {
		goto nR
	}
	rr = cy
	rs = 0
nS:
	c = rr
	d = fu
	e = 616
	f = rs
	g = hj
	h = c8
	goto a
nR:
	ame = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ame {
		goto nT
	}
	amf = ame + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = amf
	if amf != 0 {
		goto nT
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
nT:
	aZL = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	aZM = m.G16
	amg = m.G1
	amh = *(*int32)(unsafe.Add(a, uint32(amg)+uint32(_consts[338])))
	ami = *(*int32)(unsafe.Add(a, uint32(amg)+uint32(_consts[40])))
	if aZL != aZM {
		goto B2
	}
	aZN = m.Env.PyDict_SetItem(m, c8, ami, amh)
	a = m.M
	amj = aZN
B3:
	if 0 <= amj {
		goto B4
	}
	amk = 0
	c = amk
	d = fu
	e = 617
	f = amk
	g = hj
	h = c8
	goto a
B2:
	aZO = m.Env.PyObject_SetItem(m, c8, ami, amh)
	a = m.M
	amj = aZO
	goto B3
B4:
	aZP = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	aZQ = m.G16
	aml = m.G1
	amm = *(*int32)(unsafe.Add(a, uint32(aml)+uint32(_consts[339])))
	amn = *(*int32)(unsafe.Add(a, uint32(aml)+uint32(_consts[42])))
	if aZP != aZQ {
		goto B5
	}
	aZR = m.Env.PyDict_SetItem(m, c8, amn, amm)
	a = m.M
	amo = aZR
B6:
	if 0 <= amo {
		goto B7
	}
	amp = 0
	c = amp
	d = fu
	e = 618
	f = amp
	g = hj
	h = c8
	goto a
B5:
	aZS = m.Env.PyObject_SetItem(m, c8, amn, amm)
	a = m.M
	amo = aZS
	goto B6
B7:
	aZT = m.G1
	aZU = *(*int32)(unsafe.Add(a, uint32(aZT)+uint32(_consts[337])))
	jY = Fn11350(m, hj, aZU, fu, c8)
	a = m.M
	if jY == 0 {
		amq = 0
		rr = amq
		rs = amq
		goto nS
	}
	aZV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jY)
	a = m.M
	amr = m.G1
	aZW = *(*int32)(unsafe.Add(a, uint32(amr)+uint32(_consts[1])))
	aZX = *(*int32)(unsafe.Add(a, uint32(amr)+uint32(_consts[337])))
	aZY = m.Env.PyDict_SetItem(m, aZW, aZX, jY)
	a = m.M
	if !(0 <= aZY) {
		rr = jY
		rs = 0
		goto nS
	}
	ams = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < ams {
		goto nU
	}
	amt = ams + -1
	*(*int32)(unsafe.Add(a, uint32(jY))) = amt
	if amt != 0 {
		goto nU
	}
	m.Env.X_Py_Dealloc(m, jY)
	a = m.M
nU:
	amu = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < amu {
		goto nV
	}
	amv = amu + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = amv
	if amv != 0 {
		goto nV
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
nV:
	amw = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < amw {
		goto nW
	}
	amx = amw + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = amx
	if amx != 0 {
		goto nW
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
nW:
	amy = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < amy {
		goto nX
	}
	amz = amy + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = amz
	if amz != 0 {
		goto nX
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
nX:
	aZZ = m.G1
	aZ0 = *(*int32)(unsafe.Add(a, uint32(aZZ)+uint32(_consts[56])))
	lO = Fn11347(m, aZ0)
	a = m.M
	if lO == 0 {
		r = 1
		q = b
		s = 621
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lO
	br = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if br != 0 {
		goto B8
	}
	amA = 0
	aoJ = lO
	aoK = amA
	aoL = amA
B9:
	aoM = 0
	c = aoM
	d = aoJ
	e = 621
	f = aoK
	g = aoL
	h = aoM
	goto a
B8:
	amB = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < amB {
		goto nY
	}
	amC = amB + -1
	*(*int32)(unsafe.Add(a, uint32(lO))) = amC
	if amC != 0 {
		goto nY
	}
	m.Env.X_Py_Dealloc(m, lO)
	a = m.M
nY:
	amD = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < amD {
		goto Ca
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = amD + 1
Ca:
	fv = Fn11351(m, br)
	a = m.M
	if fv == 0 {
		aoJ = br
		aoK = 0
		aoL = br
		goto B9
	}
	amE = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < amE {
		goto nZ
	}
	amF = amE + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = amF
	if amF != 0 {
		goto nZ
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
nZ:
	h1 = Fn11352(m, fv)
	a = m.M
	if h1 == 0 {
		y = 0
		z = b
		A = 621
		B = br
		C = fv
		goto e
	}
	amG = m.G1
	amH = *(*int32)(unsafe.Add(a, uint32(amG)+uint32(_consts[340])))
	aZ1 = *(*int32)(unsafe.Add(a, uint32(amG)+uint32(_consts[37])))
	gq = Fn11349(m, h1, fv, amH, amH, aZ1)
	a = m.M
	if gq == 0 {
		amI = 0
		c = amI
		d = h1
		e = 621
		f = amI
		g = br
		h = fv
		goto a
	}
	if fv == br {
		goto n0
	}
	aZ2 = m.G1
	aZ3 = m.Env.PyDict_SetItemString(m, gq, aZ2+96495, br)
	a = m.M
	if 0 <= aZ3 {
		goto n0
	}
	rp = 0
	rq = br
n1:
	c = gq
	d = h1
	e = 621
	f = rp
	g = rq
	h = fv
	goto a
n0:
	amJ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < amJ {
		goto n2
	}
	amK = amJ + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = amK
	if amK != 0 {
		goto n2
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
n2:
	aZ4 = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	aZ5 = m.G16
	amL = m.G1
	amM = *(*int32)(unsafe.Add(a, uint32(amL)+uint32(_consts[341])))
	amN = *(*int32)(unsafe.Add(a, uint32(amL)+uint32(_consts[42])))
	if aZ4 != aZ5 {
		goto Cb
	}
	aZ6 = m.Env.PyDict_SetItem(m, gq, amN, amM)
	a = m.M
	amO = aZ6
Cc:
	if 0 <= amO {
		goto Cd
	}
	amP = 0
	c = gq
	d = h1
	e = 622
	f = amP
	g = amP
	h = fv
	goto a
Cb:
	aZ7 = m.Env.PyObject_SetItem(m, gq, amN, amM)
	a = m.M
	amO = aZ7
	goto Cc
Cd:
	aZ8 = m.G1
	aZ9 = *(*int32)(unsafe.Add(a, uint32(aZ8)+uint32(_consts[340])))
	jZ = Fn11350(m, h1, aZ9, fv, gq)
	a = m.M
	if jZ == 0 {
		amQ = 0
		rp = amQ
		rq = amQ
		goto n1
	}
	a0a = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jZ)
	a = m.M
	amR = m.G1
	a0b = *(*int32)(unsafe.Add(a, uint32(amR)+uint32(_consts[1])))
	a0c = *(*int32)(unsafe.Add(a, uint32(amR)+uint32(_consts[340])))
	a0d = m.Env.PyDict_SetItem(m, a0b, a0c, jZ)
	a = m.M
	if !(0 <= a0d) {
		rp = 0
		rq = jZ
		goto n1
	}
	amS = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < amS {
		goto n3
	}
	amT = amS + -1
	*(*int32)(unsafe.Add(a, uint32(jZ))) = amT
	if amT != 0 {
		goto n3
	}
	m.Env.X_Py_Dealloc(m, jZ)
	a = m.M
n3:
	amU = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < amU {
		goto n4
	}
	amV = amU + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = amV
	if amV != 0 {
		goto n4
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
n4:
	amW = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < amW {
		goto n5
	}
	amX = amW + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = amX
	if amX != 0 {
		goto n5
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
n5:
	amY = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < amY {
		goto n6
	}
	amZ = amY + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = amZ
	if amZ != 0 {
		goto n6
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
n6:
	a0e = m.G1
	a0f = *(*int32)(unsafe.Add(a, uint32(a0e)+uint32(_consts[56])))
	lP = Fn11347(m, a0f)
	a = m.M
	if lP == 0 {
		r = 1
		q = b
		s = 625
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lP
	cz = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if cz == 0 {
		ab = b
		ac = 625
		ad = lP
		goto g
	}
	am0 = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < am0 {
		goto n7
	}
	am1 = am0 + -1
	*(*int32)(unsafe.Add(a, uint32(lP))) = am1
	if am1 != 0 {
		goto n7
	}
	m.Env.X_Py_Dealloc(m, lP)
	a = m.M
n7:
	am2 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < am2 {
		goto Ce
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = am2 + 1
Ce:
	eU = Fn11351(m, cz)
	a = m.M
	if eU == 0 {
		rn = 0
		c = rn
		d = cz
		e = 625
		f = rn
		g = rn
		h = cz
		goto a
	}
	am3 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < am3 {
		goto n8
	}
	am4 = am3 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = am4
	if am4 != 0 {
		goto n8
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
n8:
	hk = Fn11352(m, eU)
	a = m.M
	if hk == 0 {
		ro = 0
		c = eU
		d = cz
		e = 625
		f = ro
		g = ro
		h = ro
		goto a
	}
	am5 = m.G1
	am6 = *(*int32)(unsafe.Add(a, uint32(am5)+uint32(_consts[342])))
	a0g = *(*int32)(unsafe.Add(a, uint32(am5)+uint32(_consts[37])))
	eV = Fn11349(m, hk, eU, am6, am6, a0g)
	a = m.M
	if eV != 0 {
		goto Cf
	}
	am7 = 0
	aoH = am7
	aoI = am7
Cg:
	c = eU
	d = cz
	e = 625
	f = aoH
	g = aoI
	h = hk
	goto a
Cf:
	if eU == cz {
		goto Ch
	}
	a0h = m.G1
	a0i = m.Env.PyDict_SetItemString(m, eV, a0h+96495, cz)
	a = m.M
	if !(0 <= a0i) {
		aoH = 0
		aoI = eV
		goto Cg
	}
Ch:
	am8 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < am8 {
		goto n9
	}
	am9 = am8 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = am9
	if am9 != 0 {
		goto n9
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
n9:
	a0j = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	a0k = m.G16
	ana = m.G1
	anb = *(*int32)(unsafe.Add(a, uint32(ana)+uint32(_consts[343])))
	anc = *(*int32)(unsafe.Add(a, uint32(ana)+uint32(_consts[42])))
	if a0j != a0k {
		goto Ci
	}
	a0l = m.Env.PyDict_SetItem(m, eV, anc, anb)
	a = m.M
	and = a0l
Cj:
	if 0 <= and {
		goto Ck
	}
	y = eU
	z = b
	A = 626
	B = eV
	C = hk
	goto e
Ci:
	a0m = m.Env.PyObject_SetItem(m, eV, anc, anb)
	a = m.M
	and = a0m
	goto Cj
Ck:
	a0n = m.G1
	a0o = *(*int32)(unsafe.Add(a, uint32(a0n)+uint32(_consts[342])))
	j0 = Fn11350(m, hk, a0o, eU, eV)
	a = m.M
	if j0 == 0 {
		y = eU
		z = b
		A = 625
		B = eV
		C = hk
		goto e
	}
	a0p = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j0)
	a = m.M
	ane = m.G1
	a0q = *(*int32)(unsafe.Add(a, uint32(ane)+uint32(_consts[1])))
	a0r = *(*int32)(unsafe.Add(a, uint32(ane)+uint32(_consts[342])))
	a0s = m.Env.PyDict_SetItem(m, a0q, a0r, j0)
	a = m.M
	if !(0 <= a0s) {
		c = eU
		d = j0
		e = 625
		f = 0
		g = eV
		h = hk
		goto a
	}
	anf = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < anf {
		goto oa
	}
	ang = anf + -1
	*(*int32)(unsafe.Add(a, uint32(j0))) = ang
	if ang != 0 {
		goto oa
	}
	m.Env.X_Py_Dealloc(m, j0)
	a = m.M
oa:
	anh = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < anh {
		goto ob
	}
	ani = anh + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = ani
	if ani != 0 {
		goto ob
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
ob:
	anj = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < anj {
		goto oc
	}
	ank = anj + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = ank
	if ank != 0 {
		goto oc
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
oc:
	anl = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < anl {
		goto od
	}
	anm = anl + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = anm
	if anm != 0 {
		goto od
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
od:
	a0t = m.G1
	a0u = *(*int32)(unsafe.Add(a, uint32(a0t)+uint32(_consts[56])))
	lQ = Fn11347(m, a0u)
	a = m.M
	if lQ == 0 {
		r = 1
		q = b
		s = 629
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lQ
	cA = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if cA == 0 {
		E = lQ
		F = b
		G = 629
		H = 0
		goto f
	}
	ann = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if 1073741823 < ann {
		goto oe
	}
	ano = ann + -1
	*(*int32)(unsafe.Add(a, uint32(lQ))) = ano
	if ano != 0 {
		goto oe
	}
	m.Env.X_Py_Dealloc(m, lQ)
	a = m.M
oe:
	anp = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < anp {
		goto Cl
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = anp + 1
Cl:
	dZ = Fn11351(m, cA)
	a = m.M
	if dZ == 0 {
		E = cA
		F = b
		G = 629
		H = cA
		goto f
	}
	anq = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < anq {
		goto of
	}
	anr = anq + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = anr
	if anr != 0 {
		goto of
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
of:
	fw = Fn11352(m, dZ)
	a = m.M
	if fw != 0 {
		goto Cm
	}
	aoG = 0
Cn:
	y = aoG
	z = b
	A = 629
	B = dZ
	C = cA
	goto e
Cm:
	ans = m.G1
	ant = *(*int32)(unsafe.Add(a, uint32(ans)+uint32(_consts[344])))
	a0v = *(*int32)(unsafe.Add(a, uint32(ans)+uint32(_consts[37])))
	bs = Fn11349(m, fw, dZ, ant, ant, a0v)
	a = m.M
	if bs == 0 {
		aoG = fw
		goto Cn
	}
	if dZ == cA {
		goto Co
	}
	a0w = m.G1
	a0x = m.Env.PyDict_SetItemString(m, bs, a0w+96495, cA)
	a = m.M
	if !(0 <= a0x) {
		c = fw
		d = bs
		e = 629
		f = 0
		g = dZ
		h = cA
		goto a
	}
Co:
	anu = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < anu {
		goto og
	}
	anv = anu + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = anv
	if anv != 0 {
		goto og
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
og:
	a0y = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	a0z = m.G16
	anw = m.G1
	anx = *(*int32)(unsafe.Add(a, uint32(anw)+uint32(_consts[345])))
	anz = *(*int32)(unsafe.Add(a, uint32(anw)+uint32(_consts[40])))
	if a0y != a0z {
		goto Cp
	}
	a0A = m.Env.PyDict_SetItem(m, bs, anz, anx)
	a = m.M
	anA = a0A
Cq:
	if 0 <= anA {
		goto Cr
	}
	anB = 0
	c = fw
	d = bs
	e = 630
	f = anB
	g = dZ
	h = anB
	goto a
Cp:
	a0B = m.Env.PyObject_SetItem(m, bs, anz, anx)
	a = m.M
	anA = a0B
	goto Cq
Cr:
	a0C = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	a0D = m.G16
	anC = m.G1
	anD = *(*int32)(unsafe.Add(a, uint32(anC)+uint32(_consts[346])))
	anE = *(*int32)(unsafe.Add(a, uint32(anC)+uint32(_consts[42])))
	if a0C != a0D {
		goto Cs
	}
	a0E = m.Env.PyDict_SetItem(m, bs, anE, anD)
	a = m.M
	anF = a0E
Ct:
	if 0 <= anF {
		goto Cu
	}
	anG = 0
	c = fw
	d = bs
	e = 631
	f = anG
	g = dZ
	h = anG
	goto a
Cs:
	a0F = m.Env.PyObject_SetItem(m, bs, anE, anD)
	a = m.M
	anF = a0F
	goto Ct
Cu:
	a0G = m.G1
	a0H = *(*int32)(unsafe.Add(a, uint32(a0G)+uint32(_consts[344])))
	j1 = Fn11350(m, fw, a0H, dZ, bs)
	a = m.M
	if j1 == 0 {
		anH = 0
		c = fw
		d = bs
		e = 629
		f = anH
		g = dZ
		h = anH
		goto a
	}
	a0I = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j1)
	a = m.M
	anI = m.G1
	a0J = *(*int32)(unsafe.Add(a, uint32(anI)+uint32(_consts[1])))
	a0K = *(*int32)(unsafe.Add(a, uint32(anI)+uint32(_consts[344])))
	a0L = m.Env.PyDict_SetItem(m, a0J, a0K, j1)
	a = m.M
	if !(0 <= a0L) {
		c = fw
		d = bs
		e = 629
		f = 0
		g = dZ
		h = j1
		goto a
	}
	anJ = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < anJ {
		goto oh
	}
	anK = anJ + -1
	*(*int32)(unsafe.Add(a, uint32(j1))) = anK
	if anK != 0 {
		goto oh
	}
	m.Env.X_Py_Dealloc(m, j1)
	a = m.M
oh:
	anL = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < anL {
		goto oi
	}
	anM = anL + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = anM
	if anM != 0 {
		goto oi
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
oi:
	anN = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < anN {
		goto oj
	}
	anO = anN + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = anO
	if anO != 0 {
		goto oj
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
oj:
	anP = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < anP {
		goto ok
	}
	anQ = anP + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = anQ
	if anQ != 0 {
		goto ok
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
ok:
	a0M = m.G1
	a0N = *(*int32)(unsafe.Add(a, uint32(a0M)+uint32(_consts[56])))
	lR = Fn11347(m, a0N)
	a = m.M
	if lR == 0 {
		r = 1
		q = b
		s = 634
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lR
	cB = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if cB != 0 {
		goto Cv
	}
	aoE = 0
	aoF = lR
Cw:
	y = aoE
	z = b
	A = 634
	B = aoF
	C = 0
	goto e
Cv:
	anR = *(*int32)(unsafe.Add(a, uint32(lR)))
	if 1073741823 < anR {
		goto ol
	}
	anS = anR + -1
	*(*int32)(unsafe.Add(a, uint32(lR))) = anS
	if anS != 0 {
		goto ol
	}
	m.Env.X_Py_Dealloc(m, lR)
	a = m.M
ol:
	anT = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < anT {
		goto Cx
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = anT + 1
Cx:
	c9 = Fn11351(m, cB)
	a = m.M
	if c9 == 0 {
		aoE = cB
		aoF = cB
		goto Cw
	}
	anU = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < anU {
		goto om
	}
	anV = anU + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = anV
	if anV != 0 {
		goto om
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
om:
	eW = Fn11352(m, c9)
	a = m.M
	if eW != 0 {
		goto Cy
	}
	anW = 0
	aoC = anW
	aoD = anW
Cz:
	c = cB
	d = c9
	e = 634
	f = aoC
	g = aoD
	h = 0
	goto a
Cy:
	anX = m.G1
	anY = *(*int32)(unsafe.Add(a, uint32(anX)+uint32(_consts[347])))
	a0O = *(*int32)(unsafe.Add(a, uint32(anX)+uint32(_consts[37])))
	aa = Fn11349(m, eW, c9, anY, anY, a0O)
	a = m.M
	if aa == 0 {
		aoC = 0
		aoD = eW
		goto Cz
	}
	if c9 == cB {
		goto on
	}
	a0P = m.G1
	a0Q = m.Env.PyDict_SetItemString(m, aa, a0P+96495, cB)
	a = m.M
	if 0 <= a0Q {
		goto on
	}
	aoA = cB
	aoB = 0
CA:
	c = aoA
	d = c9
	e = 634
	f = aoB
	g = eW
	h = aa
	goto a
on:
	anZ = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < anZ {
		goto oo
	}
	an0 = anZ + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = an0
	if an0 != 0 {
		goto oo
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
oo:
	gr = m.Env.PyList_New(m, int32(0))
	a = m.M
	if gr == 0 {
		an1 = 0
		aoA = an1
		aoB = an1
		goto CA
	}
	a0R = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	a0S = m.G16
	an2 = m.G1
	an3 = *(*int32)(unsafe.Add(a, uint32(an2)+uint32(_consts[348])))
	an4 = *(*int32)(unsafe.Add(a, uint32(an2)+uint32(_consts[40])))
	if a0R != a0S {
		goto CB
	}
	a0T = m.Env.PyDict_SetItem(m, aa, an4, an3)
	a = m.M
	an5 = a0T
CC:
	if 0 <= an5 {
		goto CD
	}
	c = gr
	d = c9
	e = 635
	f = 0
	g = eW
	h = aa
	goto a
CB:
	a0U = m.Env.PyObject_SetItem(m, aa, an4, an3)
	a = m.M
	an5 = a0U
	goto CC
CD:
	a0V = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	a0W = m.G16
	an6 = m.G1
	an7 = *(*int32)(unsafe.Add(a, uint32(an6)+uint32(_consts[349])))
	an8 = *(*int32)(unsafe.Add(a, uint32(an6)+uint32(_consts[42])))
	if a0V != a0W {
		goto CE
	}
	a0X = m.Env.PyDict_SetItem(m, aa, an8, an7)
	a = m.M
	an9 = a0X
CF:
	if 0 <= an9 {
		goto CG
	}
	c = gr
	d = c9
	e = 636
	f = 0
	g = eW
	h = aa
	goto a
CE:
	a0Y = m.Env.PyObject_SetItem(m, aa, an8, an7)
	a = m.M
	an9 = a0Y
	goto CF
CG:
	gs = m.Env.PyDict_New(m)
	a = m.M
	if gs != 0 {
		goto CH
	}
	aoz = 0
CI:
	c = gr
	d = c9
	e = 641
	f = aoz
	g = eW
	h = aa
	goto a
CH:
	aoa = m.G1
	a0Z = *(*int32)(unsafe.Add(a, uint32(aoa)+uint32(_consts[350])))
	a00 = *(*int32)(unsafe.Add(a, uint32(aoa)+uint32(_consts[41])))
	a01 = m.Env.PyDict_SetItem(m, gs, a0Z, a00)
	a = m.M
	if a01 < 0 {
		goto F
	}
	aob = m.G1
	a02 = *(*int32)(unsafe.Add(a, uint32(aob)+uint32(_consts[351])))
	a03 = *(*int32)(unsafe.Add(a, uint32(aob)+uint32(_consts[17])))
	a04 = m.Env.PyDict_SetItem(m, gs, a02, a03)
	a = m.M
	if a04 < 0 {
		goto F
	}
	aoc = m.G1
	a05 = *(*int32)(unsafe.Add(a, uint32(aoc)+uint32(_consts[352])))
	a06 = *(*int32)(unsafe.Add(a, uint32(aoc)+uint32(_consts[353])))
	a07 = m.Env.PyDict_SetItem(m, gs, a05, a06)
	a = m.M
	if a07 < 0 {
		goto F
	}
	aod = m.G1
	a08 = *(*int32)(unsafe.Add(a, uint32(aod)+uint32(_consts[34])))
	a09 = *(*int32)(unsafe.Add(a, uint32(aod)+uint32(_consts[44])))
	a1a = m.Env.PyDict_SetItem(m, gs, a08, a09)
	a = m.M
	if a1a < 0 {
		goto F
	}
	ng = m.G1
	a1b = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[354])))
	a1c = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[37])))
	a1d = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[1])))
	a1e = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[355])))
	hl = Fn11348(m, ng+934288, a1b, a1c, a1d, a1e)
	a = m.M
	if hl == 0 {
		goto F
	}
	a1f = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hl)
	a = m.M
	a1g = m.Env.PyList_Append(m, gr, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hl)+76)) = gs
	nh = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < nh {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(gs))) = nh + 1
	if nh == 1073741823 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(gs))) = nh
	if nh != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
aW:
	a1h = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	a1i = m.G16
	a1j = m.G1
	aoe = *(*int32)(unsafe.Add(a, uint32(a1j)+uint32(_consts[47])))
	if a1h != a1i {
		goto CJ
	}
	a1k = m.Env.PyDict_SetItem(m, aa, aoe, hl)
	a = m.M
	aof = a1k
CK:
	if 0 <= aof {
		goto CL
	}
	aow = gr
	aox = hl
	aoy = 641
CM:
	j = aow
	k = c9
	i = aox
	l = aoy
	n = 0
	o = eW
	p = aa
	goto b
F:
	aoz = gs
	goto CI
CJ:
	a1l = m.Env.PyObject_SetItem(m, aa, aoe, hl)
	a = m.M
	aof = a1l
	goto CK
CL:
	aog = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < aog {
		goto op
	}
	aoh = aog + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = aoh
	if aoh != 0 {
		goto op
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
op:
	a1m = m.G1
	a1n = *(*int32)(unsafe.Add(a, uint32(a1m)+uint32(_consts[347])))
	iz = Fn11350(m, eW, a1n, c9, aa)
	a = m.M
	if iz == 0 {
		c = gr
		d = c9
		e = 634
		f = 0
		g = eW
		h = aa
		goto a
	}
	a1o = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iz)
	a = m.M
	Fn11353(m, gr, iz)
	a = m.M
	aoi = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < aoi {
		goto oq
	}
	aoj = aoi + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = aoj
	if aoj != 0 {
		goto oq
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
oq:
	aok = m.G1
	a1p = *(*int32)(unsafe.Add(a, uint32(aok)+uint32(_consts[1])))
	a1q = *(*int32)(unsafe.Add(a, uint32(aok)+uint32(_consts[347])))
	a1r = m.Env.PyDict_SetItem(m, a1p, a1q, iz)
	a = m.M
	if !(0 <= a1r) {
		aow = 0
		aox = iz
		aoy = 634
		goto CM
	}
	aol = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < aol {
		goto or
	}
	aom = aol + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = aom
	if aom != 0 {
		goto or
	}
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
or:
	aon = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aon {
		goto os
	}
	aoo = aon + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aoo
	if aoo != 0 {
		goto os
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
os:
	aop = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < aop {
		goto ot
	}
	aoq = aop + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = aoq
	if aoq != 0 {
		goto ot
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
ot:
	aor = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < aor {
		goto ou
	}
	aos = aor + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = aos
	if aos != 0 {
		goto ou
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
ou:
	lS = m.Env.PyDict_New(m)
	a = m.M
	if lS == 0 {
		goto m
	}
	aot = m.G1
	a1s = *(*int32)(unsafe.Add(a, uint32(aot)+uint32(_consts[1])))
	a1t = *(*int32)(unsafe.Add(a, uint32(aot)+uint32(_consts[356])))
	a1u = m.Env.PyDict_SetItem(m, a1s, a1t, lS)
	a = m.M
	if !(0 <= a1u) {
		or = 0
		c = or
		d = lS
		e = 1
		f = or
		g = or
		h = or
		goto a
	}
	aou = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < aou {
		h8 = b
		goto r
	}
	aov = aou + -1
	*(*int32)(unsafe.Add(a, uint32(lS))) = aov
	if aov != 0 {
		h8 = b
		goto r
	}
	m.Env.X_Py_Dealloc(m, lS)
	a = m.M
	h8 = b
	goto r
oz:
	a1C = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1C != 0 {
		h8 = q
		goto r
	}
	a1D = m.G1
	a1E = m.G3
	a1F = *(*int32)(unsafe.Add(a, uint32(a1E)))
	m.Env.PyErr_SetString(m, a1F, a1D+17916)
	a = m.M
	h8 = q
	goto r
oB:
	arw = 0
	goto oC
}
