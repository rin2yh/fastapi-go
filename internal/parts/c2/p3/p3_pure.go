//go:build !arm64 && !amd64

package p3

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p2"
	"unsafe"
)

func Fn8117(m *base.Module, l0 int32) int32 {
	a := m.M
	var arw, b, arx, sO, ary, arz, arA, sP, sQ, nK, oK, sR, sS, sT, sU, sV int32
	var sW, oL, arB, arC, arD, arE, oM, sX, oN, sY, arF, sZ, oO, arG, s0, arH int32
	var s1, s2, s3, s4, s5, s6, s7, oP, di, mj, s8, s9, oQ, arI, arJ, kb int32
	var nL, iH, arK, arL, ta, tb, arM, tc, td, oR, mk, arN, arO, oS, nM, oT int32
	var oU, nN, nO, oV, oW, nP, oX, arP, arQ, te, tf, nQ, arR, nR, tg, th int32
	var arS, ti, tj, oY, nS, tk, arT, tl, tm, oZ, o0, tn, to, tp, tq, tr int32
	var o1, arU, arV, arW, ts, arX, arY, tt, ml, tu, tv, tw, tx, arZ, ar0, ty int32
	var ar1, ar2, o2, ar3, tz, ar4, ar5, ar6, o3, ar7, ar8, ar9, asa, o4, asb, asc int32
	var tA, asd, ase, asf, asg, ash, asi, asj, ask, tB, asl, tC, asm, iI, tD, asn int32
	var tE, kc, aso, asp, asq, tF, tG, tH, tI, tJ, asr, o5, ass, iJ, tK, ast int32
	var tL, kd, asu, asv, asw, tM, tN, tO, tP, hm, asx, asy, asz, asA, asB, asC int32
	var asD, asE, asF, ke, h9, asG, asH, asI, asJ, asK, asL, asM, asN, o6, tQ, kf int32
	var asO, asP, asQ, tR, tS, tT, tU, tV, tW, asR, ia, asS, iK, tX, asT, tY int32
	var kg, asU, asV, asW, nT, tZ, t0, t1, t2, asX, asY, gA, asZ, as0, as1, as2 int32
	var t3, t4, t5, t6, t7, t8, as3, as4, iL, t9, as5, ua, kh, as6, as7, as8 int32
	var nU, ub, uc, ud, ue, o7, as9, ata, atb, atc, eX, uf, ug, atd, ate, atf int32
	var uh, ui, atg, ath, ati, uj, atj, atk, atl, mm, atm, atn, ato, atp, ib, atq int32
	var mn, uk, ul, atr, ats, att, um, un, uo, o8, atu, up, atv, D, gB, uq int32
	var atw, atx, aty, ur, atz, atA, atB, atC, atD, atE, us, atF, atG, ut, uu, uv int32
	var gC, uw, atH, atI, atJ, ux, atK, atL, atM, mo, atN, atO, atP, atQ, hn, atR int32
	var mp, atS, atT, atU, uy, atV, atW, uz, uA, uB, uC, uD, ic, uE, atX, atY int32
	var atZ, mq, at0, at1, at2, at3, ho, at4, mr, at5, at6, at7, uF, at8, at9, uG int32
	var uH, uI, uJ, hp, uK, aua, aub, auc, ms, aud, aue, auf, aug, hq, auh, mt int32
	var aui, auj, auk, uL, aul, aum, uM, uN, uO, uP, uQ, aun, auo, uR, aup, iM int32
	var auq, uS, aur, aus, aut, uT, uU, uV, uW, auu, auv, ki, auw, aux, as, uX int32
	var uY, uZ, d5, u0, u1, mu, gD, nV, u2, u3, auy, hr, o9, auz, auA, u4 int32
	var u5, u6, auB, auC, iN, auD, u7, auE, auF, auG, u8, u9, va, vb, vc, vd int32
	var ve, vf, vg, auH, auI, kj, auJ, auK, at, vh, vi, vj, d6, nW, vk, vl int32
	var gE, nX, vm, vn, auL, hs, auM, auN, vo, vp, auO, auP, iO, auQ, vq, auR int32
	var auS, auT, vr, vs, vt, vu, vv, vw, vx, vy, auU, auV, pa, au, vz, d7 int32
	var nY, vA, vB, gF, vC, nZ, vD, vE, auW, ht, auX, auY, vF, vG, auZ, au0 int32
	var iP, au1, vH, au2, au3, au4, vI, vJ, vK, vL, vM, vN, vO, vP, vQ, au5 int32
	var au6, kk, bt, vR, vS, vT, n0, dj, vU, vV, fC, vW, vX, au7, d8, au8 int32
	var au9, vY, vZ, ava, avb, v0, v1, v2, avc, avd, v3, pb, ave, avf, iQ, avg int32
	var v4, v5, avh, avi, avj, v6, v7, v8, v9, wa, wb, wc, wd, avk, avl, kl int32
	var av, we, wf, wg, dk, wh, wi, pc, wj, wk, fD, wl, wm, wn, avm, d9 int32
	var wo, avn, avo, wp, wq, avp, avq, wr, ws, wt, avr, avs, wu, pd, avt, avu int32
	var iR, avv, wv, avw, avx, avy, ww, wx, wy, wz, wA, wB, wC, wD, wE, avz int32
	var avA, km, bu, wF, wG, wH, cK, wI, wJ, eY, wK, wL, avB, aw, avC, avD int32
	var wM, wN, avE, avF, wO, wP, wQ, avG, avH, wR, wS, avI, avJ, wT, wU, wV int32
	var avK, avL, wW, pe, avM, avN, iS, avO, wX, avP, avQ, avR, wY, wZ, w0, w1 int32
	var w2, w3, w4, w5, avS, avT, kn, w6, ax, w7, w8, w9, cL, pf, xa, xb int32
	var eZ, xc, n1, xd, xe, avU, ay, avV, avW, xf, xg, avX, avY, xh, xi, xj int32
	var avZ, av0, xk, xl, av1, av2, xm, xn, xo, av3, av4, xp, pg, av5, av6, iT int32
	var av7, xq, av8, av9, awa, xr, xs, xt, xu, xv, xw, xx, xy, xz, awb, awc int32
	var ko, bv, xA, xB, xC, n2, an, xD, xE, cM, xF, xG, awd, ae, awe, awf int32
	var xH, xI, awg, awh, xJ, xK, xL, awi, awj, xM, ph, hu, xN, awk, awl, awm int32
	var mv, awn, awo, awp, awq, hv, awr, mw, aws, awt, awu, xO, awv, aww, xP, xQ int32
	var xR, xS, xT, awx, awy, iU, awz, xU, awA, awB, awC, xV, xW, xX, xY, xZ int32
	var x0, x1, x2, awD, awE, kp, az, x3, x4, x5, cN, x6, x7, pi, x8, x9 int32
	var e0, ya, n3, yb, yc, awF, aA, awG, awH, yd, ye, awI, awJ, yf, yg, yh int32
	var awK, awL, yi, yj, awM, awN, yk, yl, ym, awO, awP, yn, pj, awQ, awR, iV int32
	var awS, yo, awT, awU, awV, yp, yq, yr, ys, yt, yu, yv, yw, awW, awX, kq int32
	var bw, yx, yy, yz, n4, dl, yA, yB, fE, yC, yD, awY, ea, awZ, aw0, yE int32
	var yF, aw1, aw2, yG, yH, yI, aw3, aw4, yJ, pk, aw5, aw6, iW, aw7, yK, yL int32
	var aw8, aw9, axa, yM, yN, yO, yP, yQ, yR, yS, yT, axb, axc, kr, bx, yU int32
	var yV, yW, eb, yX, yY, gG, yZ, y0, axd, e1, y1, axe, axf, y2, y3, axg int32
	var axh, y4, y5, y6, axi, axj, y7, pl, axk, axl, iX, axm, y8, axn, axo, axp int32
	var y9, za, zb, zc, zd, ze, zf, zg, axq, axr, ks, aB, pm, zh, zi, zj int32
	var gH, zk, zl, zm, fF, zn, zo, zp, axs, ec, axt, axu, zq, zr, axv, axw int32
	var zs, zt, zu, axx, axy, zv, pn, axz, axA, iY, axB, zw, axC, axD, axE, zx int32
	var zy, zz, zA, zB, zC, zD, zE, axF, axG, kt, aC, zF, zG, zH, dm, zI int32
	var zJ, po, zK, zL, fG, zM, n5, zN, zO, axH, ed, axI, axJ, zP, zQ, axK int32
	var axL, zR, zS, zT, axM, axN, zU, pp, axO, axP, iZ, axQ, zV, axR, axS, axT int32
	var zW, zX, zY, zZ, z0, z1, z2, z3, axU, axV, ku, by, z4, z5, z6, n6 int32
	var dn, z7, z8, fH, z9, Aa, axW, ee, axX, axY, Ab, Ac, axZ, ax0, Ad, Ae int32
	var Af, ax1, ax2, Ag, pq, ax3, ax4, i0, ax5, Ah, Ai, ax6, ax7, ax8, Aj, Ak int32
	var Al, Am, An, Ao, Ap, Aq, ax9, aya, kv, bz, Ar, As, At, do, Au, Av int32
	var fI, Aw, Ax, ayb, bA, Ay, ayc, ayd, Az, AA, aye, ayf, AB, AC, AD, ayg int32
	var ayh, AE, AF, ayi, ayj, AG, AH, AI, ayk, ayl, AJ, pr, aym, ayn, i1, ayo int32
	var AK, ayp, ayq, ayr, AL, AM, AN, AO, AP, AQ, AR, AS, ays, ayt, kw, cO int32
	var ps, AT, AU, AV, ao, AW, AX, AY, n7, aD, AZ, A0, A1, ayu, I, ayv int32
	var ayw, pt, pu, A2, A3, A4, ef, ayx, ayy, A5, A6, A7, ayz, ayA, A8, A9 int32
	var ayB, ayC, Ba, Bb, Bc, ayD, ayE, Bd, pv, hw, Be, ayF, ayG, ayH, mx, ayI int32
	var ayJ, ayK, ayL, gI, ayM, ayN, my, ayO, ayP, ayQ, Bf, ayR, ayS, Bg, Bh, Bi int32
	var ayT, ayU, id, ayV, Bj, Bk, Bl, ayW, ayX, ayY, Bm, Bn, Bo, Bp, Bq, Br int32
	var Bs, Bt, ayZ, ay0, kx, aE, Bu, Bv, Bw, cP, Bx, By, pw, Bz, BA, e2 int32
	var BB, n8, BC, BD, ay1, aF, ay2, ay3, BE, BF, ay4, ay5, BG, BH, BI, ay6 int32
	var ay7, BJ, BK, ay8, ay9, BL, BM, BN, aza, azb, BO, px, azc, azd, i2, aze int32
	var BP, azf, azg, azh, BQ, BR, BS, BT, BU, BV, BW, BX, azi, azj, ky, bB int32
	var BY, BZ, B0, n9, cQ, B1, B2, e3, B3, B4, azk, aG, azl, azm, B5, B6 int32
	var azn, azo, B7, B8, B9, azp, azq, Ca, Cb, azr, azs, Cc, Cd, Ce, azt, azu int32
	var Cf, py, azv, azw, i3, azx, Cg, Ch, azy, azz, azA, Ci, Cj, Ck, Cl, Cm int32
	var Cn, Co, Cp, azB, azC, kz, bC, Cq, Cr, Cs, dp, Ct, Cu, fJ, Cv, Cw int32
	var azD, bD, Cx, azE, azF, Cy, Cz, azG, azH, CA, CB, CC, azI, azJ, CD, CE int32
	var azK, azL, CF, CG, CH, azM, azN, CI, pz, azO, azP, i4, azQ, CJ, azR, azS int32
	var azT, CK, CL, CM, CN, CO, CP, CQ, CR, azU, azV, kA, cR, pA, CS, CT int32
	var CU, eg, CV, CW, CX, e4, CY, CZ, C0, azW, aH, azX, azY, pB, pC, C1 int32
	var C2, azZ, az0, C3, C4, C5, az1, az2, C6, C7, az3, az4, C8, C9, Da, az5 int32
	var az6, Db, pD, az7, az8, i5, az9, Dc, aAa, aAb, aAc, Dd, De, Df, Dg, Dh int32
	var Di, Dj, Dk, aAd, aAe, kB, aI, Dl, Dm, Dn, cS, Do, Dp, pE, Dq, Dr int32
	var e5, Ds, oa, Dt, Du, aAf, aJ, aAg, aAh, Dv, Dw, aAi, aAj, Dx, Dy, Dz int32
	var aAk, aAl, DA, DB, aAm, aAn, DC, DD, DE, aAo, aAp, DF, pF, aAq, aAr, i6 int32
	var aAs, DG, aAt, aAu, aAv, DH, DI, DJ, DK, DL, DM, DN, DO, aAw, aAx, kC int32
	var bE, DP, DQ, DR, ob, aK, DS, DT, dq, DU, DV, aAy, ag, aAz, aAA, DW int32
	var DX, aAB, aAC, DY, DZ, D0, aAD, aAE, D1, pG, ie, D2, aAF, aAG, aAH, mz int32
	var aAI, aAJ, aAK, aAL, hx, aAM, mA, aAN, aAO, aAP, D3, aAQ, aAR, D4, D5, D6 int32
	var D7, aAS, aAT, i7, aAU, D8, aAV, aAW, aAX, D9, Ea, Eb, Ec, Ed, Ee, Ef int32
	var Eg, aAY, aAZ, kD, bF, Eh, Ei, Ej, dr, Ek, El, fK, Em, En, aA0, eh int32
	var aA1, aA2, Eo, Ep, aA3, aA4, Eq, Er, Es, aA5, aA6, Et, pH, aA7, aA8, i8 int32
	var aA9, Eu, aBa, aBb, aBc, Ev, Ew, Ex, Ey, Ez, EA, EB, EC, aBd, aBe, kE int32
	var aL, pI, ED, EE, EF, ds, EG, EH, EI, fL, EJ, EK, aBf, ei, aBg, aBh int32
	var EL, EM, aBi, aBj, EN, EO, EP, aBk, aBl, EQ, pJ, aBm, aBn, i9, aBo, ER int32
	var aBp, aBq, aBr, ES, ET, EU, EV, EW, EX, EY, EZ, aBs, aBt, kF, aM, E0 int32
	var E1, E2, oc, dt, E3, E4, E5, fM, E6, E7, aBu, ej, aBv, aBw, E8, E9 int32
	var aBx, aBy, Fa, Fb, Fc, aBz, aBA, Fd, aBB, aBC, ja, aBD, Fe, aBE, aBF, aBG int32
	var Ff, Fg, Fh, Fi, Fj, Fk, Fl, Fm, aBH, aBI, kG, aN, Fn, Fo, Fp, aO int32
	var Fq, Fr, Fs, Ft, du, Fu, Fv, aBJ, bG, aBK, aBL, Fw, Fx, gJ, hy, Fy int32
	var aBM, aBN, aBO, Fz, aBP, aBQ, aBR, mB, aBS, aBT, aBU, aBV, gK, aBW, aBX, mC int32
	var aBY, aBZ, aB0, FA, aB1, aB2, FB, FC, FD, FE, aB3, aB4, ig, aB5, FF, FG int32
	var FH, FI, aB6, aB7, aB8, FJ, FK, FL, FM, FN, FO, FP, FQ, aB9, aCa, kH int32
	var bH, FR, FS, FT, cT, FU, FV, e6, FW, FX, aCb, aP, FY, aCc, aCd, FZ int32
	var F0, aCe, aCf, F1, F2, F3, aCg, aCh, F4, F5, aCi, aCj, F6, F7, F8, aCk int32
	var aCl, F9, pK, aCm, aCn, jb, aCo, Ga, Gb, aCp, aCq, aCr, Gc, Gd, Ge, Gf int32
	var Gg, Gh, Gi, Gj, aCs, aCt, kI, aQ, pL, Gk, Gl, Gm, cU, Gn, Go, Gp int32
	var Gq, e7, Gr, Gs, aCu, aR, Gt, aCv, aCw, Gu, Gv, aCx, aCy, Gw, Gx, Gy int32
	var aCz, aCA, Gz, GA, aCB, aCC, GB, GC, GD, aCD, aCE, GE, pM, aCF, aCG, jc int32
	var aCH, GF, GG, aCI, aCJ, aCK, GH, GI, GJ, GK, GL, GM, GN, GO, aCL, aCM int32
	var kJ, GP, bI, GQ, GR, GS, cV, GT, GU, e8, GV, od, GW, GX, aCN, aS int32
	var GY, aCO, aCP, GZ, G2, aCQ, aCR, G4, G9, Ha, aCS, aCT, Hb, Hc, aCU, aCV int32
	var Hd, He, Hf, aCW, aCX, Hg, pN, aCY, aCZ, jd, aC0, Hh, Hi, aC1, aC2, aC3 int32
	var Hj, Hk, Hl, Hm, Hn, Ho, Hp, Hq, aC4, aC5, kK, bJ, Hr, Hs, Ht, oe int32
	var dv, Hu, Hv, pO, fN, Hw, Hx, aC6, ek, Hy, aC7, aC8, Hz, HA, aC9, aDa int32
	var HB, HC, HD, aDb, aDc, HE, pP, aDd, aDe, je, aDf, HF, HG, aDg, aDh, aDi int32
	var HH, HI, HJ, HK, HL, HM, HN, HO, aDj, aDk, kL, bK, HP, HQ, HR, dw int32
	var HS, HT, fO, HU, HV, aDl, el, HW, aDm, aDn, HX, HY, aDo, aDp, HZ, H0 int32
	var H1, aDq, aDr, H2, pQ, aDs, aDt, jf, aDu, H3, H4, aDv, aDw, aDx, H5, H6 int32
	var H7, H8, H9, Ia, Ib, Ic, aDy, aDz, kM, aT, pR, Id, Ie, If, dx, Ig int32
	var Ih, Ii, Ij, fP, Ik, Il, aDA, em, Im, aDB, aDC, In, Io, aDD, aDE, Ip int32
	var Iq, Ir, aDF, aDG, Is, pS, aDH, aDI, jg, aDJ, It, Iu, aDK, aDL, aDM, Iv int32
	var Iw, Ix, Iy, Iz, IA, IB, IC, aDN, aDO, kN, ID, bL, IE, IF, IG, dy int32
	var IH, II, fQ, IJ, of, IK, IL, aDP, en, IM, aDQ, aDR, IN, IO, aDS, aDT int32
	var IP, IQ, IR, aDU, aDV, IS, pT, aDW, aDX, jh, aDY, IT, IU, aDZ, aD0, aD1 int32
	var IV, IW, IX, IY, IZ, I0, I1, I2, aD2, aD3, kO, bM, I3, I4, I5, og int32
	var dz, I6, I7, pU, fR, I8, I9, aD4, eo, Ja, aD5, aD6, Jb, Jc, aD7, aD8 int32
	var Jd, Je, Jf, aD9, aEa, Jg, pV, aEb, aEc, ji, aEd, Jh, Ji, aEe, aEf, aEg int32
	var Jj, Jk, Jl, Jm, Jn, Jo, Jp, Jq, aEh, aEi, kP, bN, Jr, Js, Jt, dA int32
	var Ju, Jv, fS, Jw, Jx, aEj, ep, Jy, aEk, aEl, Jz, JA, aEm, aEn, JB, JC int32
	var JD, aEo, aEp, JE, pW, aEq, aEr, jj, aEs, JF, JG, aEt, aEu, aEv, JH, JI int32
	var JJ, JK, JL, JM, JN, JO, aEw, aEx, kQ, aU, pX, JP, JQ, JR, dB, JS int32
	var JT, JU, JV, fT, JW, JX, aEy, eq, JY, aEz, aEA, JZ, J0, aEB, aEC, J1 int32
	var J2, J3, aED, aEE, J4, pY, aEF, aEG, jk, aEH, J5, J6, aEI, aEJ, aEK, J7 int32
	var J8, J9, Ka, Kb, Kc, Kd, Ke, aEL, aEM, kR, Kf, bO, Kg, Kh, Ki, dC int32
	var Kj, Kk, fU, Kl, oh, Km, Kn, aEN, er, Ko, aEO, aEP, Kp, Kq, aEQ, aER int32
	var Kr, Ks, Kt, aES, aET, Ku, pZ, aEU, aEV, jl, aEW, Kv, Kw, aEX, aEY, aEZ int32
	var Kx, Ky, Kz, KA, KB, KC, KD, KE, aE0, aE1, kS, bP, KF, KG, KH, oi int32
	var ah, KI, KJ, p0, bQ, KK, KL, aE2, J, KM, aE3, aE4, KN, KO, KP, e9 int32
	var aE5, aE6, KQ, KR, KS, aE7, aE8, KT, KU, aE9, aFa, KV, KW, KX, aFb, aFc int32
	var KY, p1, gL, KZ, K0, aFd, aFe, aFf, K1, K2, aFg, aFh, aFi, p2, K3, aFj int32
	var aFk, aFl, mD, aFm, aFn, aFo, aFp, gM, aFq, aFr, mE, aFs, aFt, aFu, K4, aFv int32
	var aFw, K5, K6, K7, aFx, aFy, ih, K8, aFz, K9, La, Lb, Lc, aFA, aFB, aFC int32
	var Ld, Le, Lf, Lg, Lh, Li, Lj, Lk, aFD, aFE, kT, bR, Ll, Lm, Ln, ai int32
	var Lo, Lp, bS, Lq, Lr, aFF, K, Ls, aFG, aFH, Lt, Lu, p3, Lv, fa, aFI int32
	var aFJ, Lw, Lx, Ly, aFK, aFL, Lz, LA, aFM, aFN, LB, LC, LD, aFO, aFP, LE int32
	var p4, hz, LF, aFQ, aFR, aFS, LG, aFT, aFU, aFV, mF, aFW, aFX, aFY, aFZ, gN int32
	var aF0, aF1, mG, aF2, aF3, aF4, LH, aF5, aF6, LI, LJ, LK, aF7, aF8, ii, aF9 int32
	var LL, LM, LN, aGa, aGb, aGc, LO, LP, LQ, LR, LS, LT, LU, LV, aGd, aGe int32
	var kU, bT, p5, LW, LX, LY, ap, LZ, L0, L3, oj, bU, L5, L7, aGf, L int32
	var Ma, Mb, aGg, aGh, Mc, Md, Me, fb, aGi, aGj, Mf, Mg, Mh, aGk, aGl, Mi int32
	var Mj, aGm, aGn, Mk, Ml, Mm, aGo, aGp, Mn, p6, hA, Mo, aGq, aGr, aGs, Mp int32
	var aGt, aGu, aGv, mH, aGw, aGx, aGy, aGz, gO, aGA, aGB, mI, aGC, aGD, aGE, Mq int32
	var aGF, aGG, Mr, Ms, Mt, Mu, aGH, aGI, ij, aGJ, Mv, Mw, Mx, My, aGK, aGL int32
	var aGM, Mz, MA, MB, MC, MD, ME, MF, MG, aGN, aGO, kV, aV, MH, MI, MJ int32
	var cW, MK, ML, p7, MM, MN, fc, MO, MP, MQ, aGP, aW, MR, MS, aGQ, aGR int32
	var MT, MU, aGS, aGT, MV, MW, MX, aGU, aGV, MY, MZ, aGW, aGX, M0, M1, M2 int32
	var aGY, aGZ, M3, p8, aG0, aG1, jm, aG2, M4, aG3, aG4, aG5, M5, M6, M7, M8 int32
	var M9, Na, Nb, Nc, Nd, aG6, aG7, kW, bV, Ne, Nf, Ng, aj, Nh, Ni, kX int32
	var bW, Nj, Nk, aG8, N, aG9, aHa, Nl, Nm, fd, aHb, aHc, Nn, No, Np, aHd int32
	var aHe, Nq, Nr, aHf, aHg, Ns, Nt, Nu, aHh, aHi, Nv, p9, hB, Nw, aHj, aHk int32
	var aHl, Nx, aHm, aHn, aHo, mJ, aHp, aHq, aHr, aHs, gP, aHt, aHu, mK, aHv, aHw int32
	var aHx, Ny, aHy, aHz, Nz, NA, NB, aHA, aHB, ik, NC, aHC, ND, NE, NF, NG int32
	var aHD, aHE, aHF, NH, NI, NJ, NK, NL, NM, NN, NO, aHG, aHH, kY, NP, bX int32
	var NQ, NR, NS, ak, NT, NU, bY, NV, mL, NW, NX, aHI, O, NY, aHJ, aHK int32
	var NZ, N0, qa, fe, aHL, aHM, N1, N2, N3, aHN, aHO, N4, N5, aHP, aHQ, N6 int32
	var N7, N8, aHR, aHS, N9, qb, hC, Oa, aHT, aHU, aHV, Ob, aHW, aHX, aHY, mM int32
	var aHZ, aH0, aH1, aH2, gQ, aH3, aH4, mN, aH5, aH6, aH7, Oc, aH8, aH9, Od, Oe int32
	var Of, Og, aIa, aIb, il, Oh, aIc, Oi, Oj, Ok, Ol, aId, aIe, aIf, Om, On int32
	var Oo, Op, Oq, Or, Os, Ot, aIg, aIh, kZ, bZ, Ou, Ov, Ow, ok, aX, Ox int32
	var Oy, Oz, dD, OA, OB, aIi, T, OC, aIj, aIk, OD, OE, OF, gR, aIl, aIm int32
	var OG, OH, OI, aIn, aIo, OJ, OK, aIp, aIq, OL, OM, ON, aIr, aIs, OO, qc int32
	var hD, OP, OQ, aIt, aIu, aIv, qd, OR, aIw, aIx, aIy, mO, aIz, aIA, aIB, aIC int32
	var gS, aID, aIE, mP, aIF, aIG, aIH, OS, aII, aIJ, OT, OU, OV, aIK, aIL, im int32
	var aIM, OW, OX, OY, OZ, aIN, aIO, aIP, O0, O1, O2, O3, O4, O5, O6, O7 int32
	var aIQ, aIR, k0, aY, O8, O9, Pa, qe, aq, Pb, Pc, Pd, cX, qf, qg, qh int32
	var Pe, Pf, Pg, aIS, R, Ph, aIT, aIU, Pi, Pj, qi, fV, Pk, aIV, aIW, Pl int32
	var Pm, Pn, aIX, aIY, Po, Pp, aIZ, aI0, Pq, Pr, Ps, aI1, aI2, Pt, qj, hE int32
	var Pu, aI3, aI4, aI5, Pv, aI6, aI7, aI8, mQ, aI9, aJa, aJb, aJc, gT, aJd, aJe int32
	var mR, aJf, aJg, aJh, Pw, aJi, aJj, Px, Py, Pz, aJk, aJl, in, aJm, PA, PB int32
	var PC, aJn, aJo, aJp, PD, PE, PF, PG, PH, PI, PJ, PK, aJq, aJr, k1, b0 int32
	var PL, PM, PN, ar, PO, PP, mS, cY, PQ, PR, aJs, S, PS, aJt, aJu, PT int32
	var PU, fW, PV, aJv, aJw, PW, PX, PY, aJx, aJy, PZ, P0, aJz, aJA, P1, P2 int32
	var P3, aJB, aJC, P4, qk, hF, P5, aJD, aJE, aJF, P6, aJG, aJH, aJI, mT, aJJ int32
	var aJK, aJL, aJM, gU, aJN, aJO, mU, aJP, aJQ, aJR, P7, aJS, aJT, P8, P9, Qa int32
	var Qb, aJU, aJV, io, aJW, Qc, Qd, Qe, Qf, aJX, aJY, aJZ, Qg, Qh, Qi, Qj int32
	var Qk, Ql, Qm, Qn, aJ0, aJ1, k2, ql, aZ, qm, Qo, Qp, Qq, a0, Qr, Qs int32
	var Qt, dE, Qu, Qv, aJ2, U, Qw, aJ3, aJ4, Qx, Qy, qn, Qz, gV, aJ5, aJ6 int32
	var QA, QB, QC, aJ7, aJ8, QD, QE, aJ9, aKa, QF, QG, QH, aKb, aKc, QI, qo int32
	var hG, QJ, aKd, aKe, aKf, QK, aKg, aKh, aKi, mV, aKj, aKk, aKl, aKm, gW, aKn int32
	var aKo, mW, aKp, aKq, aKr, QL, aKs, aKt, QM, QN, QO, aKu, aKv, ip, aKw, QP int32
	var QQ, QR, aKx, aKy, aKz, QS, QT, QU, QV, QW, QX, QY, QZ, Q0, aKA, aKB int32
	var k3, b1, Q1, Q2, Q3, dF, Q4, Q5, fX, Q6, Q7, aKC, es, aKD, aKE, Q8 int32
	var Q9, aKF, aKG, Ra, Rb, Rc, aKH, aKI, Rd, qp, aKJ, aKK, jn, Re, aKL, Rf int32
	var aKM, aKN, aKO, Rg, Rh, Ri, Rj, Rk, Rl, Rm, Rn, Ro, aKP, aKQ, k4, Rp int32
	var b2, Rq, Rr, Rs, al, Rt, Ru, b3, Rv, mX, Rw, Rx, aKR, P, aKS, aKT int32
	var Ry, Rz, RA, ff, aKU, aKV, RB, RC, RD, aKW, aKX, RE, RF, aKY, aKZ, RG int32
	var RH, RI, aK0, aK1, RJ, qq, hH, RK, aK2, aK3, aK4, RL, aK5, aK6, aK7, mY int32
	var aK8, aK9, aLa, aLb, gX, aLc, aLd, mZ, aLe, aLf, aLg, RM, aLh, aLi, RN, RO int32
	var RP, aLj, aLk, iq, RQ, aLl, RR, RS, RT, aLm, aLn, aLo, RU, RV, RW, RX int32
	var RY, RZ, R0, R1, R2, aLp, aLq, k5, b4, R3, R4, R5, ol, a1, R6, R7 int32
	var dG, R8, R9, aLr, b5, aLs, aLt, Sa, Sb, Sc, gY, qr, hI, Sd, Se, aLu int32
	var aLv, aLw, Sf, aLx, aLy, aLz, m0, aLA, aLB, aLC, aLD, gZ, aLE, aLF, m1, aLG int32
	var aLH, aLI, Sg, aLJ, aLK, Sh, Si, Sj, aLL, aLM, ir, Sk, aLN, Sl, Sm, Sn int32
	var So, aLO, aLP, aLQ, Sp, Sq, Sr, Ss, St, Su, Sv, Sw, aLR, aLS, k6, a2 int32
	var Sx, Sy, Sz, fg, SA, SB, qs, SC, SD, hJ, SE, SF, SG, SH, aLT, dH int32
	var aLU, aLV, SI, SJ, aLW, aLX, SK, SL, SM, aLY, aLZ, SN, SO, aL0, aL1, SP int32
	var SQ, SR, aL2, aL3, SS, qt, aL4, aL5, jo, aL6, ST, aL7, aL8, aL9, SU, SV int32
	var SW, SX, SY, SZ, S0, S1, aMa, aMb, k7, dI, S2, S3, S4, S5, et, S6 int32
	var S7, fh, S8, S9, Ta, aMc, a3, aMd, aMe, qu, qv, Tb, Tc, aMf, aMg, Td int32
	var Te, Tf, aMh, aMi, Tg, Th, aMj, aMk, Ti, Tj, Tk, aMl, aMm, Tl, qw, aMn int32
	var aMo, jp, aMp, Tm, Tn, aMq, aMr, aMs, To, Tp, Tq, Tr, Ts, Tt, Tu, Tv int32
	var aMt, aMu, k8, b6, Tw, Tx, Ty, eu, Tz, TA, g0, TB, TC, aMv, cZ, TD int32
	var aMw, aMx, TE, TF, aMy, aMz, TG, TH, TI, aMA, aMB, TJ, TK, aMC, aMD, TL int32
	var TM, TN, aME, aMF, TO, qx, aMG, aMH, jq, aMI, TP, aMJ, aMK, aML, TQ, TR int32
	var TS, TT, TU, TV, TW, TX, aMM, aMN, k9, c0, qy, TY, TZ, T0, ev, T1 int32
	var T2, T3, fi, T4, T5, T6, aMO, a4, aMP, aMQ, qz, qA, T7, T8, aMR, aMS int32
	var T9, Ua, Ub, aMT, aMU, Uc, Ud, aMV, aMW, Ue, Uf, Ug, aMX, aMY, Uh, qB int32
	var aMZ, aM0, jr, aM1, Ui, aM2, aM3, aM4, Uj, Uk, Ul, Um, Un, Uo, Up, Uq int32
	var aM5, aM6, la, a5, Ur, Us, Ut, fj, Uu, Uv, qC, Uw, Ux, hK, Uy, Uz int32
	var UA, UB, aM7, dJ, aM8, aM9, UC, UD, aNa, aNb, UE, UF, UG, aNc, aNd, UH int32
	var UI, aNe, aNf, UJ, UK, UL, aNg, aNh, UM, qD, aNi, aNj, js, aNk, UN, aNl int32
	var aNm, aNn, UO, UP, UQ, UR, US, UT, UU, UV, aNo, aNp, lb, dK, UW, UX int32
	var UY, UZ, dL, U0, U1, ew, U2, U3, U4, aNq, X, aNr, aNs, qE, qF, U5 int32
	var U6, hL, aNt, aNu, U7, U8, U9, aNv, aNw, Va, aNx, aNy, Vb, Vc, Vd, aNz int32
	var aNA, Ve, hM, Vf, aNB, aNC, aND, Vg, aNE, aNF, aNG, m2, aNH, aNI, aNJ, aNK int32
	var g1, aNL, aNM, m3, aNN, aNO, aNP, Vh, aNQ, aNR, Vi, Vj, Vk, aNS, aNT, is int32
	var aNU, Vl, Vm, Vn, aNV, aNW, aNX, Vo, Vp, Vq, Vr, Vs, Vt, Vu, Vv, aNY int32
	var aNZ, lc, a6, Vw, Vx, Vy, fk, Vz, VA, hN, VB, VC, aN0, fY, aN1, aN2 int32
	var VD, VE, aN3, aN4, VF, VG, VH, aN5, aN6, VI, qG, aN7, aN8, jt, aN9, VJ int32
	var aOa, aOb, aOc, VK, VL, VM, VN, VO, VP, VQ, VR, aOd, aOe, ld, a7, qH int32
	var VS, VT, VU, ex, VV, VW, VX, g2, VY, VZ, aOf, c1, aOg, aOh, V0, V1 int32
	var aOi, aOj, V2, V3, V4, aOk, aOl, V5, aOm, aOn, V6, V7, V8, aOo, aOp, V9 int32
	var aOq, aOr, ju, aOs, Wa, aOt, aOu, aOv, Wb, Wc, Wd, We, Wf, Wg, Wh, Wi int32
	var aOw, aOx, le, b7, Wj, Wk, Wl, c2, Wm, Wn, fl, Wo, Wp, aOy, af, aOz int32
	var aOA, Wq, Wr, fm, aOB, aOC, Ws, Wt, Wu, aOD, aOE, Wv, aOF, aOG, Ww, Wx int32
	var Wy, aOH, aOI, Wz, hO, WA, aOJ, aOK, aOL, WB, aOM, aON, aOO, m4, aOP, aOQ int32
	var aOR, aOS, g3, aOT, aOU, m5, aOV, aOW, aOX, WC, aOY, aOZ, WD, WE, WF, WG int32
	var aO0, aO1, it, WH, aO2, WI, WJ, WK, WL, aO3, aO4, aO5, WM, WN, WO, WP int32
	var WQ, WR, WS, WT, aO6, aO7, lf, a8, WU, WV, WW, b8, WX, WY, ey, WZ int32
	var W0, aO8, Y, W1, aO9, aPa, W2, W3, qI, g4, aPb, aPc, W4, W5, W6, aPd int32
	var aPe, W7, W8, aPf, aPg, W9, Xa, Xb, aPh, aPi, Xc, qJ, hP, Xd, Xe, aPj int32
	var aPk, aPl, qK, Xf, aPm, aPn, aPo, m6, aPp, aPq, aPr, aPs, g5, aPt, aPu, m7 int32
	var aPv, aPw, aPx, Xg, aPy, aPz, Xh, Xi, Xj, aPA, aPB, iu, aPC, Xk, Xl, Xm int32
	var aPD, aPE, aPF, Xn, Xo, Xp, Xq, Xr, Xs, Xt, Xu, aPG, aPH, lg, a9, Xv int32
	var Xw, Xx, ba, Xy, Xz, dM, XA, XB, XC, aPI, V, aPJ, aPK, XD, XE, g6 int32
	var aPL, aPM, XF, XG, XH, aPN, aPO, XI, XJ, aPP, aPQ, XK, XL, XM, aPR, aPS int32
	var XN, qL, hQ, XO, aPT, aPU, aPV, XP, aPW, aPX, aPY, m8, aPZ, aP0, aP1, aP2 int32
	var g7, aP3, aP4, m9, aP5, aP6, aP7, XQ, aP8, aP9, XR, XS, XT, aQa, aQb, iv int32
	var aQc, XU, XV, XW, aQd, aQe, aQf, XX, XY, XZ, X0, X1, X2, X3, X4, X5 int32
	var aQg, aQh, lh, bb, X6, X7, X8, dN, om, X9, Ya, fZ, qM, Yb, Yc, aQi int32
	var ez, aQj, aQk, Yd, Ye, aQl, aQm, Yf, Yg, Yh, aQn, aQo, Yi, qN, aQp, aQq int32
	var jv, aQr, Yj, aQs, aQt, aQu, Yk, Yl, Ym, Yn, Yo, Yp, Yq, Yr, aQv, aQw int32
	var li, b9, on, Ys, Yt, Yu, dO, Yv, Yw, f0, Yx, Yy, aQx, eA, aQy, aQz int32
	var Yz, YA, aQA, aQB, YB, YC, YD, aQC, aQD, YE, qO, aQE, aQF, jw, aQG, YF int32
	var YG, aQH, aQI, aQJ, YH, YI, YJ, YK, YL, YM, YN, YO, aQK, aQL, lj, ca int32
	var YP, YQ, YR, dP, qP, YS, YT, fn, YU, YV, aQM, bc, YW, YX, YY, aQN int32
	var aQO, YZ, Y0, aQP, aQQ, Y1, Y2, Y3, aQR, aQS, Y4, Y5, aQT, aQU, Y6, Y7 int32
	var Y8, aQV, aQW, Y9, qQ, aQX, aQY, jx, aQZ, Za, aQ0, aQ1, aQ2, Zb, Zc, Zd int32
	var Ze, Zf, Zg, Zh, Zi, aQ3, aQ4, lk, cb, Zj, Zk, Zl, c3, Zm, Zn, fo int32
	var Zo, Zp, aQ5, bd, aQ6, aQ7, Zq, Zr, aQ8, aQ9, Zs, Zt, Zu, aRa, aRb, Zv int32
	var Zw, aRc, aRd, Zx, Zy, Zz, aRe, aRf, ZA, qR, aRg, aRh, jy, aRi, ZB, aRj int32
	var aRk, aRl, ZC, ZD, ZE, ZF, ZG, ZH, ZI, ZJ, ZK, aRm, aRn, ll, be, ZL int32
	var ZM, ZN, dQ, oo, ZO, ZP, f1, qS, ZQ, ZR, aRo, eB, aRp, aRq, ZS, ZT int32
	var aRr, aRs, ZU, ZV, ZW, aRt, aRu, ZX, qT, aRv, aRw, jz, aRx, ZY, aRy, aRz int32
	var aRA, ZZ, Z0, Z1, Z2, Z3, Z4, Z5, Z6, aRB, aRC, lm, cc, op, Z7, Z8 int32
	var Z9, dR, aaa, aab, f2, aac, aad, aRD, eC, aRE, aRF, aae, aaf, aRG, aRH, aag int32
	var aah, aai, aRI, aRJ, aaj, qU, aRK, aRL, jA, aRM, aak, aal, aRN, aRO, aRP, aam int32
	var aan, aao, aap, aaq, aar, aas, aat, aRQ, aRR, ln, cd, aau, aav, aaw, eD, qV int32
	var aax, aay, f3, aaz, aaA, aRS, eE, aaB, aaC, aaD, aRT, aRU, aaE, aaF, aRV, aRW int32
	var aaG, aaH, aaI, aRX, aRY, aaJ, qW, aRZ, aR0, jB, aR1, aaK, aR2, aR3, aR4, aaL int32
	var aaM, aaN, aaO, aaP, aaQ, aaR, aaS, aR5, aR6, lo, ce, aaT, aaU, aaV, dS, aaW int32
	var aaX, f4, aaY, aaZ, aR7, eF, aR8, aR9, aa0, aa1, aSa, aSb, aa2, aa3, aa4, aSc int32
	var aSd, aa5, qX, aSe, aSf, jC, aSg, aa6, aSh, aSi, aSj, aa7, aa8, aa9, aba, abb int32
	var abc, abd, abe, abf, aSk, aSl, lp, bf, abg, abh, abi, bg, oq, abj, abk, dT int32
	var qY, abl, abm, aSm, W, aSn, aSo, abn, abo, g8, aSp, aSq, abp, abq, abr, aSr int32
	var aSs, abs, abt, aSt, aSu, abu, abv, abw, aSv, aSw, abx, qZ, hR, aby, aSx, aSy int32
	var aSz, abz, aSA, aSB, aSC, na, aSD, aSE, aSF, aSG, g9, aSH, aSI, nb, aSJ, aSK int32
	var aSL, abA, aSM, aSN, abB, abC, abD, aSO, aSP, iw, aSQ, abE, abF, abG, aSR, aSS int32
	var aST, abH, abI, abJ, abK, abL, abM, abN, abO, abP, aSU, aSV, lq, cf, q0, abQ int32
	var abR, abS, cg, abT, abU, eG, abV, abW, aSW, Z, aSX, aSY, abX, abY, abZ, q1 int32
	var ha, aSZ, aS0, ab0, ab1, ab2, aS1, aS2, ab3, ab4, aS3, aS4, ab5, ab6, ab7, aS5 int32
	var aS6, ab8, q2, hS, ab9, aS7, aS8, aS9, aca, aTa, aTb, aTc, nc, aTd, aTe, aTf int32
	var aTg, hb, aTh, aTi, nd, aTj, aTk, aTl, acb, aTm, aTn, acc, acd, ace, aTo, aTp int32
	var ix, aTq, acf, acg, ach, aTr, aTs, aTt, aci, acj, ack, acl, acm, acn, aco, acp int32
	var aTu, aTv, lr, c4, acq, acr, acs, f5, act, acu, acv, hc, acw, acx, acy, aTw int32
	var c5, aTx, aTy, q3, q4, acz, acA, aTz, aTA, acB, acC, acD, aTB, aTC, acE, aTD int32
	var aTE, acF, acG, acH, aTF, aTG, acI, aTH, aTI, jD, aTJ, acJ, aTK, aTL, aTM, acK int32
	var acL, acM, acN, acO, acP, acQ, acR, acS, acT, acU, acV, aTN, aTO, ls, ch, acW int32
	var acX, acY, am, acZ, ac0, ci, ac1, ac2, aTP, Q, aTQ, aTR, ac3, ac4, eH, ac5 int32
	var aTS, aTT, ac6, ac7, ac8, aTU, aTV, ac9, aTW, aTX, ada, adb, adc, aTY, aTZ, add int32
	var hd, ade, aT0, aT1, aT2, adf, aT3, aT4, aT5, ne, aT6, aT7, aT8, aT9, he, aUa int32
	var aUb, nf, aUc, aUd, aUe, adg, aUf, aUg, adh, adi, adj, aUh, aUi, iy, aUj, adk int32
	var adl, adm, aUk, aUl, aUm, adn, ado, adp, adq, adr, ads, adt, adu, aUn, aUo, lt int32
	var cj, adv, adw, adx, f6, ady, adz, hT, adA, adB, adC, aUp, f7, adD, adE, aUq int32
	var aUr, adF, adG, aUs, aUt, adH, adI, adJ, aUu, aUv, adK, q5, aUw, aUx, jE, aUy int32
	var adL, aUz, aUA, aUB, adM, adN, adO, adP, adQ, adR, adS, adT, aUC, aUD, lu, bh int32
	var adU, adV, adW, adX, eI, adY, adZ, ad0, ad1, ad2, ad3, hf, ad4, ad5, aUE, c6 int32
	var ad6, aUF, aUG, ad7, ad8, aUH, aUI, ad9, aea, aeb, aUJ, aUK, aec, aed, aUL, aUM int32
	var aee, aef, aeg, aUN, aUO, aeh, q6, aUP, aUQ, jF, aUR, aei, aUS, aUT, aUU, aej int32
	var aek, ael, aem, aen, aeo, aep, aeq, aUV, aUW, lv, ck, aer, aes, aet, dU, q7 int32
	var aeu, aev, f8, q8, aew, aex, aUX, bi, aey, aUY, aUZ, aez, aeA, aeB, aeC, aU0 int32
	var aU1, aeD, aeE, aeF, aU2, aU3, aeG, aU4, aU5, aeH, aeI, aeJ, aU6, aU7, aeK, aU8 int32
	var aU9, jG, aVa, aeL, aeM, aVb, aVc, aVd, aeN, aeO, aeP, aeQ, aeR, aeS, aeT, aeU int32
	var aVe, aVf, lw, cl, aeV, aeW, aeX, dV, aeY, aeZ, fp, ae0, ae1, aVg, bj, ae2 int32
	var aVh, aVi, ae3, ae4, aVj, aVk, ae5, ae6, ae7, aVl, aVm, ae8, ae9, aVn, aVo, afa int32
	var afb, afc, aVp, aVq, afd, q9, aVr, aVs, jH, aVt, afe, aVu, aVv, aVw, aff, afg int32
	var afh, afi, afj, afk, afl, afm, aVx, aVy, lx, cm, afn, afo, afp, f9, afq, afr int32
	var hU, afs, aft, afu, aVz, ga, afv, afw, aVA, aVB, afx, afy, aVC, aVD, afz, afA int32
	var afB, aVE, aVF, afC, ra, aVG, aVH, jI, aVI, afD, aVJ, aVK, aVL, afE, afF, afG int32
	var afH, afI, afJ, afK, afL, aVM, aVN, ly, bk, afM, afN, afO, afP, eJ, afQ, afR int32
	var afS, afT, afU, afV, hg, afW, afX, aVO, c7, afY, aVP, aVQ, afZ, af0, aVR, aVS int32
	var af1, af2, af3, aVT, aVU, af4, af5, aVV, aVW, af6, af7, af8, aVX, aVY, af9, rb int32
	var aVZ, aV0, jJ, aV1, aga, aV2, aV3, aV4, agb, agc, agd, age, agf, agg, agh, agi int32
	var aV5, aV6, lz, cn, agj, agk, agl, dW, rc, agm, agn, gb, rd, ago, agp, aV7 int32
	var bl, agq, aV8, aV9, agr, ags, agt, agu, aWa, aWb, agv, agw, agx, aWc, aWd, agy int32
	var aWe, aWf, agz, agA, agB, aWg, aWh, agC, aWi, aWj, jK, aWk, agD, agE, aWl, aWm int32
	var aWn, agF, agG, agH, agI, agJ, agK, agL, agM, aWo, aWp, lA, co, agN, agO, agP int32
	var eK, agQ, agR, gc, agS, agT, aWq, eL, agU, aWr, aWs, agV, agW, aWt, aWu, agX int32
	var agY, agZ, aWv, aWw, ag0, re, aWx, aWy, jL, aWz, ag1, aWA, aWB, aWC, ag2, ag3 int32
	var ag4, ag5, ag6, ag7, ag8, ag9, aWD, aWE, lB, cp, aha, ahb, ahc, gd, ahd, ahe int32
	var hV, ahf, ahg, ahh, aWF, ge, ahi, ahj, aWG, aWH, ahk, ahl, aWI, aWJ, ahm, ahn int32
	var aho, aWK, aWL, ahp, rf, aWM, aWN, jM, aWO, ahq, aWP, aWQ, aWR, ahr, ahs, aht int32
	var ahu, ahv, ahw, ahx, ahy, aWS, aWT, lC, bm, ahz, ahA, ahB, ahC, fq, ahD, ahE int32
	var ahF, ahG, ahH, ahI, hW, ahJ, ahK, aWU, gf, ahL, aWV, aWW, ahM, ahN, aWX, aWY int32
	var ahO, ahP, ahQ, aWZ, aW0, ahR, rg, aW1, aW2, jN, aW3, ahS, aW4, aW5, aW6, ahT int32
	var ahU, ahV, ahW, ahX, ahY, ahZ, ah0, aW7, aW8, lD, cq, ah1, ah2, ah3, eM, rh int32
	var ah4, ah5, hh, ri, ah6, ah7, aW9, eN, ah8, aXa, aXb, ah9, aia, aXc, aXd, aib int32
	var aic, aid, aXe, aXf, aie, aXg, aXh, jO, aXi, aif, aXj, aXk, aXl, aig, aih, aii int32
	var aij, aik, ail, aim, ain, aXm, aXn, lE, cr, aio, aip, aiq, eO, air, ais, gg int32
	var ait, aiu, aXo, eP, aXp, aXq, aiv, aiw, aXr, aXs, aix, aiy, aiz, aXt, aXu, aiA int32
	var aiB, aXv, aXw, jP, aiC, aXx, aiD, aXy, aXz, aXA, aiE, aiF, aiG, aiH, aiI, aiJ int32
	var aiK, aiL, aXB, aXC, lF, cs, aiM, aiN, aiO, gh, aiP, aiQ, hX, aiR, aiS, aiT int32
	var aXD, gi, aXE, aXF, aiU, aiV, aXG, aXH, aiW, aiX, aiY, aXI, aXJ, aiZ, ai0, aXK int32
	var aXL, jQ, ai1, aXM, ai2, aXN, aXO, aXP, ai3, ai4, ai5, ai6, ai7, ai8, ai9, aja int32
	var aXQ, aXR, lG, bn, ajb, ajc, ajd, aje, fr, ajf, ajg, hY, ajh, aji, aXS, gj int32
	var ajj, aXT, aXU, ajk, ajl, aXV, aXW, ajm, ajn, ajo, aXX, aXY, ajp, ajq, aXZ, aX0 int32
	var jR, ajr, aX1, ajs, aX2, aX3, aX4, ajt, aju, ajv, ajw, ajx, ajy, ajz, ajA, aX5 int32
	var aX6, lH, ct, ajB, ajC, ajD, eQ, rj, ajE, ajF, hi, rk, ajG, ajH, aX7, eR int32
	var ajI, aX8, aX9, ajJ, ajK, aYa, aYb, ajL, ajM, ajN, aYc, aYd, ajO, aYe, aYf, jS int32
	var aYg, ajP, aYh, aYi, aYj, ajQ, ajR, ajS, ajT, ajU, ajV, ajW, ajX, aYk, aYl, lI int32
	var cu, ajY, ajZ, aj0, eS, aj1, aj2, gk, aj3, aj4, aYm, eT, aYn, aYo, aj5, aj6 int32
	var aYp, aYq, aj7, aj8, aj9, aYr, aYs, aka, akb, aYt, aYu, jT, akc, aYv, akd, aYw int32
	var aYx, aYy, ake, akf, akg, akh, aki, akj, akk, akl, aYz, aYA, lJ, cv, akm, akn int32
	var ako, gl, akp, akq, hZ, akr, aks, akt, aYB, gm, aYC, aYD, aku, akv, aYE, aYF int32
	var akw, akx, aky, aYG, aYH, akz, akA, aYI, aYJ, jU, akB, aYK, akC, aYL, aYM, aYN int32
	var akD, akE, akF, akG, akH, akI, akJ, akK, aYO, aYP, lK, bo, akL, akM, akN, akO int32
	var fs, akP, akQ, h0, akR, akS, aYQ, gn, akT, aYR, aYS, akU, akV, aYT, aYU, akW int32
	var akX, akY, aYV, aYW, akZ, ak0, aYX, aYY, jV, ak1, aYZ, ak2, aY0, aY1, aY2, ak3 int32
	var ak4, ak5, ak6, ak7, ak8, ak9, ala, aY3, aY4, lL, cw, alb, alc, ald, dX, rl int32
	var ale, alf, gp, rm, alg, alh, aY5, bp, ali, aY6, aY7, alj, alk, aY8, aY9, all int32
	var alm, aln, aZa, aZb, alo, aZc, aZd, alp, alq, alr, aZe, aZf, als, aZg, aZh, jW int32
	var aZi, alt, aZj, aZk, aZl, alu, alv, alw, alx, aly, alz, alA, alB, aZm, aZn, lM int32
	var cx, alC, alD, alE, dY, alF, alG, ft, alH, alI, aZo, bq, aZp, aZq, alJ, alK int32
	var aZr, aZs, alL, alM, alN, aZt, aZu, alO, alP, aZv, aZw, alQ, alR, alS, aZx, aZy int32
	var alT, alU, aZz, aZA, jX, alV, aZB, alW, aZC, aZD, aZE, alX, alY, alZ, al0, al1 int32
	var al2, al3, al4, aZF, aZG, lN, cy, al5, al6, al7, fu, al8, al9, hj, ama, amb int32
	var amc, aZH, c8, aZI, aZJ, amd, ame, aZK, aZL, amf, amg, amh, aZM, aZN, ami, amj int32
	var aZO, aZP, amk, aml, amm, aZQ, aZR, amn, amo, aZS, aZT, jY, amp, aZU, amq, aZV int32
	var aZW, aZX, amr, ams, amt, amu, amv, amw, amx, amy, aZY, aZZ, lO, br, amz, amA int32
	var amB, amC, fv, amD, amE, h1, amF, amG, aZ0, gq, amH, aZ1, aZ2, amI, amJ, aZ3 int32
	var aZ4, amK, amL, amM, aZ5, aZ6, amN, amO, aZ7, aZ8, jZ, amP, aZ9, amQ, a0a, a0b int32
	var a0c, amR, amS, amT, amU, amV, amW, amX, amY, a0d, a0e, lP, cz, amZ, am0, am1 int32
	var eU, rn, am2, am3, hk, ro, am4, am5, a0f, eV, am6, a0g, a0h, am7, am8, a0i int32
	var a0j, am9, ana, anb, a0k, a0l, anc, a0m, a0n, j0, a0o, and, a0p, a0q, a0r, ane int32
	var anf, ang, anh, ani, anj, ank, anl, a0s, a0t, lQ, cA, anm, ann, ano, dZ, anp int32
	var anq, fw, anr, ans, a0u, bs, a0v, a0w, ant, anu, a0x, a0y, anv, anw, anx, a0z int32
	var a0A, anz, anA, a0B, a0C, anB, anC, anD, a0D, a0E, anE, anF, a0F, a0G, j1, anG int32
	var a0H, anH, a0I, a0J, a0K, anI, anJ, anK, anL, anM, anN, anO, anP, a0L, a0M, lR int32
	var cB, anQ, anR, anS, c9, anT, anU, eW, anV, anW, anX, a0N, aa, a0O, a0P, anY int32
	var anZ, gr, an0, a0Q, a0R, an1, an2, an3, a0S, a0T, an4, a0U, a0V, an5, an6, an7 int32
	var a0W, a0X, an8, gs, an9, a0Y, a0Z, a00, aoa, a01, a02, a03, aob, a04, a05, a06 int32
	var aoc, a07, a08, a09, ng, a1a, a1b, a1c, a1d, hl, a1e, a1f, nh, a1g, a1h, a1i int32
	var aod, a1j, a1k, aoe, aof, aog, a1l, a1m, iz, a1n, aoh, aoi, aoj, a1o, a1p, a1q int32
	var aok, aol, aom, aon, aoo, aop, aoq, aor, lS, aos, a1r, a1s, a1t, or, aot, aou int32
	var aov, aow, aox, aoy, aoz, aoA, aoB, aoC, aoD, aoE, aoF, aoG, aoH, rp, rq, aoI int32
	var aoJ, aoK, aoL, rr, rs, aoM, aoN, aoO, aoP, aoQ, aoR, aoS, rt, ru, aoT, aoU int32
	var aoV, aoW, rv, rw, aoX, aoY, aoZ, ao0, ao1, ao2, ao3, rx, ry, ao4, ao5, ao6 int32
	var ao7, rz, rA, ao8, ao9, apa, apb, apc, apd, ape, rB, rC, rD, rE, apf, apg int32
	var aph, rF, rG, rH, rI, api, apj, apk, rJ, rK, rL, rM, apl, apm, apn, rN int32
	var rO, rP, apo, app, apq, apr, aps, rQ, rR, apt, rS, apu, ni, nj, nk, apv int32
	var os, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, apw, apx, apy, ot int32
	var ou, apz, r4, apA, r5, apB, apC, apD, ov, apE, apF, r6, apG, apH, apI, apJ int32
	var apK, r7, lT, lU, lV, lW, d0, d1, d2, d3, d4, apL, apM, apN, apO, apP int32
	var apQ, apR, r8, r9, apS, apT, sa, sb, sc, apU, apV, apW, apX, apY, apZ, ap0 int32
	var ow, ox, oy, oz, oA, ap1, sd, ap2, ap3, se, sf, sg, sh, si, sj, ap4 int32
	var ap5, ap6, ap7, ap8, j2, j3, j4, ap9, sk, aqa, sl, oB, iA, iB, iC, iD int32
	var iE, aqb, sm, sn, so, sp, oC, sq, aqc, lX, lY, lZ, l1, l2, aqd, sr int32
	var ss, oD, st, fx, fy, fz, fA, fB, aqe, cC, cD, cE, aqf, aqg, iF, h2 int32
	var aqh, aqi, aqj, aqk, aql, aqm, aqn, aqo, aqp, aqq, aqr, aqs, aqt, aqu, nl, nm int32
	var nn, aqv, aqw, su, aqx, aqy, aqz, aqA, aqB, aqC, aqD, aqE, aqF, aqG, aqH, aqI int32
	var aqJ, iG, j5, gt, gu, aqK, aqL, aqM, aqN, aqO, aqP, aqQ, aqR, sv, aqS, aqT int32
	var aqU, sw, sx, sy, sz, no, np, nq, nr, ns, aqV, l3, l4, l5, l6, l7 int32
	var aqW, l8, l9, ma, mb, cF, cG, cH, cI, cJ, aqX, j6, j7, j8, j9, ka int32
	var aqY, sA, sB, sC, sD, h3, h4, h5, h6, h7, aqZ, aq0, aq1, sE, oE, oF int32
	var oG, oH, aq2, oI, aq3, da, db, dc, dd, aq4, aq5, aq6, aq7, aq8, de, df int32
	var dg, dh, gv, gw, gx, gy, gz, aq9, mc, md, sF, sG, sH, ara, me, mf int32
	var mg, mh, mi, arb, j, k, i, l, n, o, p, arc, ard, c, d, e int32
	var f, g, h, are, arf, nt, nu, nv, nw, nx, t, u, v, w, x, arg int32
	var arh, ny, nz, nA, nB, nC, y, z, A, B, C, ari, arj, nD, nE, nF int32
	var nG, E, F, G, H, ark, arl, nH, nI, nJ, ab, ac, ad, sI, arm, arn int32
	var aro, a1u, a1v, a1w, sJ, sK, arp, arq, r, q, s, a1x, arr, a1y, a1z, sL int32
	var ars, oJ, a1A, art, aru, a1B, a1C, a1D, a1E, h8, a1F, a1G, arv, sM, sN int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = arF, atq, atR, at4, auh, auq, auD, auQ, au1, avg, avv, avO, av7, awr, awz, awS
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aw7, axm, axB, axQ, ax5, ayo, ayM, ayN, ayV, aze, azx, azQ, az9, aAs, aAM, aAU
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aA9, aBo, aBD, aBW, aBX, aB5, aCo, aCH, aC0, aDf, aDu, aDJ, aDY, aEd, aEs, aEH
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aEW, aFq, aFr, aFz, aF0, aF1, aF9, aGA, aGB, aGJ, aG2, aHt, aHu, aHC, aH3, aH4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aIc, aID, aIE, aIM, aJd, aJe, aJm, aJN, aJO, aJW, aKn, aKo, aKw, aKL, aLc, aLd
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aLl, aLE, aLF, aLN, aL6, aMp, aMI, aM1, aNk, aNL, aNM, aNU, aN9, aOs, aOT, aOU
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aO2, aPt, aPu, aPC, aP3, aP4, aQc, aQr, aQG, aQZ, aRi, aRx, aRM, aR1, aSg, aSH
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aSI, aSQ, aTh, aTi, aTq, aTJ, aUa, aUb, aUj, aUy, aUR, aVa, aVt, aVI, aV1, aWk
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aWz, aWO, aW3, aXi, aXx, aXM, aX1, aYg, aYv, aYK, aYZ, aZi, aZB, aZU, aZ9, a0o
	_, _, _, _ = a0H, a1e, a1f, a1n
	arw = m.G0
	b = arw - 256
	m.G0 = b
	arx = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(arx)+uint32(_consts[0])))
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
	a1x = m.G1
	arr = *(*int32)(unsafe.Add(a, uint32(a1x)+uint32(_consts[0])))
	if arr == 0 {
		goto oz
	}
	a1y = m.G1
	a1z = *(*int32)(unsafe.Add(a, uint32(a1y)+uint32(_consts[1])))
	if r^1|base.B2i32(a1z == 0) != 0 {
		oJ = arr
		goto oA
	}
	sL = m.G1
	Fn8134(m, sL+13180, s, sL+986)
	a = m.M
	ars = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[0])))
	if ars == 0 {
		h8 = q
		goto r
	}
	oJ = ars
oA:
	a1A = m.G1
	*(*int32)(unsafe.Add(a, uint32(a1A)+uint32(_consts[0]))) = 0
	art = *(*int32)(unsafe.Add(a, uint32(oJ)))
	if 1073741823 < art {
		h8 = q
		goto r
	}
	aru = art + -1
	*(*int32)(unsafe.Add(a, uint32(oJ))) = aru
	if aru != 0 {
		h8 = q
		goto r
	}
	m.Env.X_Py_Dealloc(m, oJ)
	a = m.M
	h8 = q
r:
	a1F = m.G1
	a1G = *(*int32)(unsafe.Add(a, uint32(a1F)+uint32(_consts[0])))
	if a1G != 0 {
		goto oB
	}
	arv = -1
oC:
	sM = arv
	sN = h8
	goto aX
ow:
	ary = m.G1
	arz = m.G6
	arA = *(*int32)(unsafe.Add(a, uint32(arz)))
	m.Env.PyErr_SetString(m, arA, ary+100247)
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
	sT = m.Env.PyImport_AddModuleRef(m, sS+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[2]))) = sT
	if sT == 0 {
		r = oK
		q = b
		s = 1
		goto c
	}
	sU = m.G1
	sV = m.Env.PyImport_AddModuleRef(m, sU+50455)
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
	arB = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[0])))
	arC = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[2])))
	arD = m.Env.PyObject_SetAttrString(m, arB, oL+79008, arC)
	a = m.M
	if !(sW <= arD) {
		r = sW
		q = b
		s = 1
		goto c
	}
	arE = m.G7
	oM = *(*int32)(unsafe.Add(a, uint32(arE)))
	if oM&-65536 == 51314688 {
		goto oE
	}
	sX = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(oM) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(oM)>>(uint(sX)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	oN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = oN + 13185
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = oN + 43003
	sY = b + 48
	arF = m.Env.PyOS_snprintf(m, sY, int32(200), oN+57353, b+sX)
	a = m.M
	sZ = 1
	oO = 0
	arG = m.Env.PyErr_WarnEx(m, oO, sY, sZ)
	a = m.M
	if arG < oO {
		r = oO
		q = b
		s = sZ
		goto c
	}
oE:
	s0 = 0
	arH = m.G1
	s1 = m.Env.PyTuple_New(m, s0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(arH)+uint32(_consts[4]))) = s1
	if s1 == 0 {
		r = s0
		q = b
		s = 1
		goto c
	}
	s2 = 0
	s3 = m.G1
	s4 = m.Env.PyBytes_FromStringAndSize(m, s3+104795, s2)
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
	s7 = m.Env.PyUnicode_FromStringAndSize(m, s6+104795, s5)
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
	arI = m.G1
	arJ = int32(*(*uint8)(unsafe.Add(a, uint32(arI+575152+oQ))))
	kb = s9
	nL = arJ | 65280
	iH = oQ + 1
oG:
	if nL&1 == 0 {
		goto oH
	}
	arK = m.G1
	arL = int32(*(*uint8)(unsafe.Add(a, uint32(arK+575152+iH))))
	*(*uint8)(unsafe.Add(a, uint32(mj+kb))) = uint8(arL)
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
	arP = m.G1
	arQ = int32(*(*uint8)(unsafe.Add(a, uint32(arP+573616+nP))))
	te = arQ & 127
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
	arR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	nR = arR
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
	arM = m.G1
	tc = arM + 575152 + iH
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
	arN = m.G1
	arO = int32(*(*uint8)(unsafe.Add(a, uint32(arN+575152+iH+2))))
	oS = iH + 3
	nM = arO
	oT = mk<<7&16256 + oR
	goto aZ
oK:
	a1u = m.G1
	a1v = m.G6
	a1w = *(*int32)(unsafe.Add(a, uint32(a1v)))
	m.Env.PyErr_SetString(m, a1w, a1u+56996)
	a = m.M
	sJ = 0
	sK = 1
	arp = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < arp {
		r = sJ
		q = b
		s = sK
		goto c
	}
	arq = arp + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = arq
	if arq != 0 {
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
	arT = int32(*(*uint8)(unsafe.Add(a, uint32(tk+575072+nS+80))))
	tl = arT & 63
	tm = m.Env.PyBytes_FromStringAndSize(m, mj+oY, tl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(tk+867652+nS+1808))) = tm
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
	arS = m.G1
	*(*int32)(unsafe.Add(a, uint32(arS+867652+nP+272))) = nR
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
	arU = m.G1
	arV = *(*int32)(unsafe.Add(a, uint32(arU+867652+o1)))
	arW = m.Env.PyObject_Hash(m, arV)
	a = m.M
	if arW == -1 {
		goto Q
	}
	ts = o1 + 4
	if ts != 1808 {
		o1 = ts
		goto oT
	}
	arX = m.Env.PyErr_Occurred(m)
	a = m.M
	if arX != 0 {
		goto m
	}
	arY = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = arY
	tt = 1
	ml = m.Env.PyTuple_Pack(m, tt, b)
	a = m.M
	if ml == 0 {
		goto oU
	}
	tu = m.G1
	tv = Fn8118(m, 0, tu+762160, ml)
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
	arZ = m.G1
	ar0 = *(*int32)(unsafe.Add(a, uint32(arZ)+uint32(_consts[7])))
	ty = ar0
oV:
	if ty != 0 {
		goto a1
	}
oU:
	ar1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar1 == 0 {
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
	aro = 1
	r = aro
	q = b
	s = aro
	goto c
a1:
	ar2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar2 != 0 {
		goto m
	}
	o2 = m.G1
	ar3 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[7])))
	tz = Fn8118(m, ar3, o2+762248, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[8]))) = tz
	if tz != 0 {
		goto oX
	}
	ar4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar4 != 0 {
		goto m
	}
oX:
	ar5 = m.G1
	ar6 = *(*int32)(unsafe.Add(a, uint32(ar5)+uint32(_consts[9])))
	if ar6 == 0 {
		goto oY
	}
	o3 = m.G1
	ar7 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[0])))
	ar8 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[10])))
	ar9 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[11])))
	asa = m.Env.PyObject_SetAttr(m, ar7, ar8, ar9)
	a = m.M
	if asa < 0 {
		goto m
	}
oY:
	o4 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if o4 == 0 {
		goto m
	}
	asb = m.G1
	asc = m.Env.PyDict_GetItemString(m, o4, asb+13185)
	a = m.M
	if asc != 0 {
		goto oZ
	}
	tA = m.G1
	asd = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[0])))
	ase = m.Env.PyDict_SetItemString(m, o4, tA+13185, asd)
	a = m.M
	if ase < 0 {
		goto m
	}
oZ:
	asf = Fn8119(m)
	a = m.M
	if asf < 0 {
		goto m
	}
	asg = Fn8120(m)
	a = m.M
	if asg < 0 {
		goto m
	}
	ash = Fn8121(m)
	a = m.M
	if ash < 0 {
		goto m
	}
	asi = Fn8122(m)
	a = m.M
	if asi < 0 {
		goto m
	}
	asj = Fn8123(m)
	a = m.M
	if asj < 0 {
		goto m
	}
	ask = Fn8124(m)
	a = m.M
	if ask < 0 {
		goto m
	}
	tB = m.G1
	asl = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = asl
	tC = 1
	asm = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[13])))
	iI = Fn8125(m, asm, b+48, tC)
	a = m.M
	if iI == 0 {
		r = 1
		q = b
		s = tC
		goto c
	}
	tD = 1
	asn = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(asn)+uint32(_consts[12])))
	kc = Fn8126(m, iI, tE)
	a = m.M
	if kc == 0 {
		mc = iI
		md = tD
		goto x
	}
	aso = m.G1
	asp = *(*int32)(unsafe.Add(a, uint32(aso)+uint32(_consts[1])))
	asq = m.Env.PyDict_SetItem(m, asp, tE, kc)
	a = m.M
	if asq < 0 {
		aq6 = kc
		aq7 = iI
		aq8 = tD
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
	asr = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = asr
	o5 = 1
	ass = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[15])))
	iJ = Fn8125(m, ass, b+48, o5)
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
	arm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < arm {
		r = sI
		q = ab
		s = ac
		goto c
	}
	arn = arm + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = arn
	if arn != 0 {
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
	ark = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ark {
		nH = F
		nI = G
		nJ = H
		goto G
	}
	arl = ark + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = arl
	if arl != 0 {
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
	ari = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ari {
		nD = y
		nE = z
		nF = A
		nG = C
		goto H
	}
	arj = ari + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = arj
	if arj != 0 {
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
	arg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < arg {
		ny = t
		nz = b
		nA = u
		nB = w
		nC = x
		goto I
	}
	arh = arg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = arh
	if arh != 0 {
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
	are = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < are {
		nt = c
		nu = e
		nv = f
		nw = g
		nx = h
		goto J
	}
	arf = are + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = arf
	if arf != 0 {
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
	arc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < arc {
		goto a5
	}
	ard = arc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ard
	if ard != 0 {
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
	arb = 0
	j = me
	k = arb
	i = mf
	l = mg
	n = arb
	o = mh
	p = mi
	goto b
R:
	ara = 0
	me = ara
	mf = sF
	mg = sG
	mh = ara
	mi = sH
	goto y
x:
	sF = mc
	sG = md
	sH = 0
	goto R
o:
	aq9 = 0
	j = gv
	k = gw
	i = gx
	l = gy
	n = aq9
	o = aq9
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
	de = aq6
	df = aq7
	dg = aq8
	dh = 0
	goto j
o0:
	tK = 2
	ast = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(ast)+uint32(_consts[14])))
	kd = Fn8126(m, iJ, tL)
	a = m.M
	if kd == 0 {
		mc = iJ
		md = tK
		goto x
	}
	asu = m.G1
	asv = *(*int32)(unsafe.Add(a, uint32(asu)+uint32(_consts[1])))
	asw = m.Env.PyDict_SetItem(m, asv, tL, kd)
	a = m.M
	if asw < 0 {
		aq6 = kd
		aq7 = iJ
		aq8 = tK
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
	asx = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = asx
	asy = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = asy
	asz = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = asz
	asA = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = asA
	asB = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = asB
	asC = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = asC
	asD = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = asD
	asE = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = asE
	asF = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[24])))
	ke = Fn8125(m, asF, b+48, 8)
	a = m.M
	if ke == 0 {
		r = o5
		q = b
		s = 3
		goto c
	}
	h9 = m.G1
	asG = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = asG
	asH = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = asH
	asI = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = asI
	asJ = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = asJ
	asK = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = asK
	asL = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = asL
	asM = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = asM
	asN = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = asN
	o6 = 0
o2:
	tQ = *(*int32)(unsafe.Add(a, uint32(b+48+o6)))
	kf = Fn8126(m, ke, tQ)
	a = m.M
	if kf == 0 {
		goto a8
	}
	asO = m.G1
	asP = *(*int32)(unsafe.Add(a, uint32(asO)+uint32(_consts[1])))
	asQ = m.Env.PyDict_SetItem(m, asP, tQ, kf)
	a = m.M
	if asQ < 0 {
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
	asR = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = asR
	ia = 1
	asS = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[26])))
	iK = Fn8125(m, asS, b+48, ia)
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
	as3 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as3
	as4 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[26])))
	iL = Fn8125(m, as4, b+48, 1)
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
	asT = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(asT)+uint32(_consts[25])))
	kg = Fn8126(m, iK, tY)
	a = m.M
	if kg == 0 {
		mc = iK
		md = tX
		goto x
	}
	asU = m.G1
	asV = *(*int32)(unsafe.Add(a, uint32(asU)+uint32(_consts[1])))
	asW = m.Env.PyDict_SetItem(m, asV, tY, kg)
	a = m.M
	if !(0 <= asW) {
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
	asX = m.G1
	asY = *(*int32)(unsafe.Add(a, uint32(asX)+uint32(_consts[16])))
	gA = Fn8127(m, asY)
	a = m.M
	if gA == 0 {
		r = ia
		q = b
		s = 7
		goto c
	}
	asZ = m.G12
	if gA == asZ {
		goto bf
	}
	as0 = m.G11
	if gA == as0 {
		goto bf
	}
	as1 = m.G5
	if gA != as1 {
		goto o5
	}
bf:
	as2 = m.G12
	t5 = base.B2i32(gA == as2)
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
	as9 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[1])))
	ata = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[28])))
	atb = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[29])))
	atc = m.Env.PyDict_SetItem(m, as9, ata, atb)
	a = m.M
	if 0 <= atc {
		goto o6
	}
	r = ia
	q = b
	s = 11
	goto c
o4:
	t9 = 8
	as5 = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(as5)+uint32(_consts[27])))
	kh = Fn8126(m, iL, ua)
	a = m.M
	if kh == 0 {
		mc = iL
		md = t9
		goto x
	}
	as6 = m.G1
	as7 = *(*int32)(unsafe.Add(a, uint32(as6)+uint32(_consts[1])))
	as8 = m.Env.PyDict_SetItem(m, as7, ua, kh)
	a = m.M
	if !(0 <= as8) {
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
	atd = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[30])))
	ate = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[31])))
	atf = m.Env.PyDict_SetItem(m, eX, atd, ate)
	a = m.M
	if atf < uf {
		aq5 = uf
		goto bh
	}
	uh = 0
	ui = m.G1
	atg = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[32])))
	ath = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[33])))
	ati = m.Env.PyDict_SetItem(m, eX, atg, ath)
	a = m.M
	if ati < uh {
		aq5 = uh
		goto bh
	}
	uj = m.G1
	atj = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[34])))
	atk = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[35])))
	atl = m.Env.PyDict_SetItem(m, eX, atj, atk)
	a = m.M
	if 0 <= atl {
		goto o7
	}
	mc = eX
	md = 108
	goto x
bh:
	de = aq5
	df = eX
	dg = 108
	dh = 0
	goto j
o7:
	mm = m.G1
	atm = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[36])))
	atn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[37])))
	ato = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[1])))
	atp = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[38])))
	ib = Fn8128(m, mm+761728, atm, atn, ato, atp)
	a = m.M
	if ib == 0 {
		sF = eX
		sG = 108
		sH = 0
		goto R
	}
	atq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ib)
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
	atr = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[1])))
	ats = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[36])))
	att = m.Env.PyDict_SetItem(m, atr, ats, ib)
	a = m.M
	if uk <= att {
		goto o8
	}
	da = ib
	db = 108
	dc = uk
	dd = 0
k:
	aq4 = 0
	c = aq4
	d = da
	e = db
	f = dc
	g = dd
	h = aq4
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
	atu = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[4])))
	up = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[39])))
	atv = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[37])))
	D = Fn8129(m, uo, atu, up, up, atv)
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
	atw = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[40])))
	atx = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[41])))
	aty = m.Env.PyDict_SetItem(m, gB, atw, atx)
	a = m.M
	if aty < 0 {
		goto bi
	}
	ur = m.G1
	atz = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[42])))
	atA = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[41])))
	atB = m.Env.PyDict_SetItem(m, gB, atz, atA)
	a = m.M
	if atB < 0 {
		goto bi
	}
	atC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	atD = m.G10
	atE = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(atE)+uint32(_consts[43])))
	if atC != atD {
		goto o9
	}
	atF = m.Env.PyDict_SetItem(m, D, us, gB)
	a = m.M
	ut = atF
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
	atG = m.Env.PyObject_SetItem(m, D, us, gB)
	a = m.M
	ut = atG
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
	aq3 = 0
	da = D
	db = oI
	dc = aq3
	dd = aq3
	goto k
pc:
	uw = m.G1
	atH = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[32])))
	atI = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[17])))
	atJ = m.Env.PyDict_SetItem(m, gC, atH, atI)
	a = m.M
	if atJ < 0 {
		goto bj
	}
	ux = m.G1
	atK = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[34])))
	atL = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[44])))
	atM = m.Env.PyDict_SetItem(m, gC, atK, atL)
	a = m.M
	if atM < 0 {
		goto bj
	}
	mo = m.G1
	atN = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[45])))
	atO = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[37])))
	atP = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[1])))
	atQ = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[46])))
	hn = Fn8128(m, mo+761744, atN, atO, atP, atQ)
	a = m.M
	if hn == 0 {
		de = D
		df = gC
		dg = 123
		dh = 0
		goto j
	}
	atR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hn)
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
	atS = *(*int32)(unsafe.Add(a, uint32(D)+4))
	atT = m.G10
	atU = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(atU)+uint32(_consts[47])))
	if atS != atT {
		goto pd
	}
	atV = m.Env.PyDict_SetItem(m, D, uy, hn)
	a = m.M
	uz = atV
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
	atW = m.Env.PyObject_SetItem(m, D, uy, hn)
	a = m.M
	uz = atW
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
	atX = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[34])))
	atY = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[41])))
	atZ = m.Env.PyDict_SetItem(m, ic, atX, atY)
	a = m.M
	if atZ < 0 {
		goto bn
	}
	mq = m.G1
	at0 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[48])))
	at1 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[37])))
	at2 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[1])))
	at3 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[49])))
	ho = Fn8128(m, mq+761760, at0, at1, at2, at3)
	a = m.M
	if ho == 0 {
		goto bn
	}
	at4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ho)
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
	at5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	at6 = m.G10
	at7 = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(at7)+uint32(_consts[50])))
	if at5 != at6 {
		goto pg
	}
	at8 = m.Env.PyDict_SetItem(m, D, uF, ho)
	a = m.M
	uG = at8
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
	aq2 = 0
	c = aq2
	d = oE
	e = oF
	f = oG
	g = oH
	h = aq2
	goto a
bn:
	oE = D
	oF = uD
	oG = ic
	oH = 0
	goto L
pg:
	at9 = m.Env.PyObject_SetItem(m, D, uF, ho)
	a = m.M
	uG = at9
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
	aua = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[34])))
	aub = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[51])))
	auc = m.Env.PyDict_SetItem(m, hp, aua, aub)
	a = m.M
	if !(0 <= auc) {
		de = D
		df = hp
		dg = 129
		dh = 0
		goto j
	}
	ms = m.G1
	aud = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[52])))
	aue = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[37])))
	auf = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[1])))
	aug = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[53])))
	hq = Fn8128(m, ms+761776, aud, aue, auf, aug)
	a = m.M
	if hq == 0 {
		de = D
		df = hp
		dg = 129
		dh = 0
		goto j
	}
	auh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hq)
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
	aui = *(*int32)(unsafe.Add(a, uint32(D)+4))
	auj = m.G10
	auk = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(auk)+uint32(_consts[54])))
	if aui != auj {
		goto pj
	}
	aul = m.Env.PyDict_SetItem(m, D, uL, hq)
	a = m.M
	uM = aul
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
	aum = m.Env.PyObject_SetItem(m, D, uL, hq)
	a = m.M
	uM = aum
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
	aun = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[4])))
	auo = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[39])))
	uR = 119
	aup = m.G8
	iM = Fn8130(m, aup, auo, aun, D)
	a = m.M
	if iM == 0 {
		oI = uR
		goto T
	}
	auq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iM)
	a = m.M
	uS = m.G1
	aur = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[1])))
	aus = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[39])))
	aut = m.Env.PyDict_SetItem(m, aur, aus, iM)
	a = m.M
	if !(0 <= aut) {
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
	auu = m.G1
	auv = *(*int32)(unsafe.Add(a, uint32(auu)+uint32(_consts[39])))
	ki = Fn8127(m, auv)
	a = m.M
	if ki == 0 {
		r = ia
		q = b
		s = 133
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ki
	auw = m.G13
	aux = *(*int32)(unsafe.Add(a, uint32(auw)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aux
	as = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if as != 0 {
		goto pm
	}
	aq0 = ki
	aq1 = 0
pn:
	sE = 0
	c = sE
	d = aq0
	e = 133
	f = aq1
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
	d5 = Fn8131(m, as)
	a = m.M
	if d5 == 0 {
		aq0 = as
		aq1 = as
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
	gD = Fn8132(m, d5)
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
	auy = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[37])))
	hr = Fn8129(m, gD, d5, u3, u3, auy)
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
	auz = m.G1
	auA = m.Env.PyDict_SetItemString(m, hr, auz+79956, as)
	a = m.M
	if !(0 <= auA) {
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
	auB = m.G1
	auC = *(*int32)(unsafe.Add(a, uint32(auB)+uint32(_consts[55])))
	iN = Fn8130(m, gD, auC, d5, hr)
	a = m.M
	if iN == 0 {
		sA = gD
		sB = d5
		sC = mu
		sD = hr
		goto X
	}
	auD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iN)
	a = m.M
	u7 = m.G1
	auE = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[1])))
	auF = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[55])))
	auG = m.Env.PyDict_SetItem(m, auE, auF, iN)
	a = m.M
	if 0 <= auG {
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
	aqZ = 0
	j = aqZ
	k = h3
	i = h4
	l = h5
	n = aqZ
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
	auH = m.G1
	auI = *(*int32)(unsafe.Add(a, uint32(auH)+uint32(_consts[39])))
	kj = Fn8127(m, auI)
	a = m.M
	if kj == 0 {
		r = ia
		q = b
		s = 137
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kj
	auJ = m.G26
	auK = *(*int32)(unsafe.Add(a, uint32(auJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = auK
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
	d6 = Fn8131(m, at)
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
	gE = Fn8132(m, d6)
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
	auL = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[37])))
	hs = Fn8129(m, gE, d6, vn, vn, auL)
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
	auM = m.G1
	auN = m.Env.PyDict_SetItemString(m, hs, auM+79956, at)
	a = m.M
	if auN < 0 {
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
	auO = m.G1
	auP = *(*int32)(unsafe.Add(a, uint32(auO)+uint32(_consts[56])))
	iO = Fn8130(m, gE, auP, d6, hs)
	a = m.M
	if iO == 0 {
		l8 = gE
		l9 = nX
		ma = hs
		mb = d6
		goto z
	}
	auQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iO)
	a = m.M
	vq = m.G1
	auR = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[1])))
	auS = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[56])))
	auT = m.Env.PyDict_SetItem(m, auR, auS, iO)
	a = m.M
	if auT < 0 {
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
	auU = m.G6
	auV = *(*int32)(unsafe.Add(a, uint32(auU)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = auV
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
	aqY = 0
	j = aqY
	k = j6
	i = j7
	l = j8
	n = j9
	o = ka
	p = aqY
	goto b
h:
	aqX = 0
	j = aqX
	k = aqX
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
	aqW = 0
	j = aqW
	k = l3
	i = l4
	l = l5
	n = l6
	o = l7
	p = aqW
	goto b
pt:
	vz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < vz {
		goto pu
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = vz + 1
pu:
	d7 = Fn8131(m, au)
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
	gF = Fn8132(m, d7)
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
	auW = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[37])))
	ht = Fn8129(m, gF, d7, vE, vE, auW)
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
	auX = m.G1
	auY = m.Env.PyDict_SetItemString(m, ht, auX+79956, au)
	a = m.M
	if auY < 0 {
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
	auZ = m.G1
	au0 = *(*int32)(unsafe.Add(a, uint32(auZ)+uint32(_consts[57])))
	iP = Fn8130(m, gF, au0, d7, ht)
	a = m.M
	if iP == 0 {
		sw = ht
		sx = gF
		sy = nZ
		sz = d7
		goto Y
	}
	au1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iP)
	a = m.M
	vH = m.G1
	au2 = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[1])))
	au3 = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[57])))
	au4 = m.Env.PyDict_SetItem(m, au2, au3, iP)
	a = m.M
	if 0 <= au4 {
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
	aqV = 0
	j = aqV
	k = no
	i = np
	l = nq
	n = nr
	o = aqV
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
	au5 = m.G1
	au6 = *(*int32)(unsafe.Add(a, uint32(au5)+uint32(_consts[56])))
	kk = Fn8127(m, au6)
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
	Pe = 0
	t = Pe
	u = qf
	v = qg
	w = Pe
	x = qh
	goto d
bN:
	aqU = 0
	j = aqR
	k = aqU
	i = sv
	l = aqS
	n = sv
	o = aqU
	p = aqT
	goto b
bO:
	aqQ = 0
	aqR = aqQ
	sv = aqO
	aqS = aqP
	aqT = aqQ
	goto bN
bP:
	de = aqL
	df = aqM
	dg = aqN
	dh = 0
	goto j
p:
	aqK = 0
	y = aqK
	z = b
	A = gt
	B = gu
	C = aqK
	goto e
v:
	da = iG
	db = j5
	dc = 0
	dd = iG
	goto k
bQ:
	aqJ = 0
	c = aqF
	d = aqG
	e = aqH
	f = aqI
	g = aqJ
	h = aqJ
	goto a
bR:
	aqF = aqC
	aqG = aqD
	aqH = aqE
	aqI = 0
	goto bQ
bS:
	aqB = 0
	c = aqx
	d = aqy
	e = aqz
	f = aqB
	g = aqA
	h = aqB
	goto a
bT:
	y = su
	z = b
	A = aqw
	B = su
	C = 0
	goto e
bU:
	c = gG
	d = e1
	e = 180
	f = eb
	g = aqv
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
	g = aqu
	h = 0
	goto a
bW:
	aqt = 0
	c = aqt
	d = aqp
	e = aqq
	f = aqr
	g = aqt
	h = aqs
	goto a
bX:
	aqp = aqm
	aqq = aqn
	aqr = 0
	aqs = aqo
	goto bW
bY:
	aql = 0
	c = aql
	d = aqh
	e = aqi
	f = aql
	g = aqj
	h = aqk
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
	g = aqg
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
	aqf = 0
	t = aqf
	u = cC
	v = cD
	w = cE
	x = aqf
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
	aqe = 0
	j = fx
	k = aqe
	i = fy
	l = fz
	n = fA
	o = aqe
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
	aqd = 0
	j = lX
	k = aqd
	i = lY
	l = lZ
	n = aqd
	o = l1
	p = l2
	goto b
ab:
	aqc = 0
	me = aqc
	mf = oC
	mg = sq
	mh = oC
	mi = aqc
	goto y
ac:
	gv = 0
	gw = sm
	gx = sn
	gy = so
	gz = sp
	goto o
t:
	aqb = 0
	j = aqb
	k = iA
	i = iB
	l = iC
	n = aqb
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
	e = aqa
	f = sl
	g = sl
	h = sl
	goto a
w:
	ap9 = 0
	gv = ap9
	gw = j2
	gx = j3
	gy = j4
	gz = ap9
	goto o
b2:
	gv = ap5
	gw = ap6
	gx = ap7
	gy = ap8
	gz = 0
	goto o
af:
	ap4 = 0
	j = sf
	k = sg
	i = sh
	l = si
	n = sj
	o = ap4
	p = ap4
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
	k = ap2
	i = sd
	l = ap3
	n = se
	o = se
	p = se
	goto b
N:
	ap1 = 0
	j = ap1
	k = ow
	i = ox
	l = oy
	n = oz
	o = oA
	p = ap1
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
	ap0 = 0
	t = apX
	u = apY
	v = apZ
	w = ap0
	x = ap0
	goto d
b5:
	apW = 0
	aqR = apW
	sv = apU
	aqS = apV
	aqT = apW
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
	c = apT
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
	f = apS
	g = fW
	h = cY
	goto a
al:
	apS = hF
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
	apR = 0
	j = apM
	k = apR
	i = apN
	l = apO
	n = apP
	o = apQ
	p = apR
	goto b
l:
	apL = 0
	j = apL
	k = d0
	i = d1
	l = d2
	n = d3
	o = apL
	p = d4
	goto b
py:
	Pf = m.G1
	Pg = *(*int32)(unsafe.Add(a, uint32(Pf)+uint32(_consts[58])))
	aIS = *(*int32)(unsafe.Add(a, uint32(Pf)+uint32(_consts[37])))
	R = Fn8129(m, cX, aq, Pg, Pg, aIS)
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
	dj = Fn8131(m, bt)
	a = m.M
	if dj == 0 {
		aqO = bt
		aqP = n0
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
	fC = Fn8132(m, dj)
	a = m.M
	if fC == 0 {
		aqL = dj
		aqM = bt
		aqN = n0
		goto bP
	}
	vW = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[59])))
	au7 = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[37])))
	d8 = Fn8129(m, fC, dj, vX, vX, au7)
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
	au8 = m.G1
	au9 = m.Env.PyDict_SetItemString(m, d8, au8+79956, bt)
	a = m.M
	if au9 < 0 {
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
	ava = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	avb = m.G10
	v0 = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[60])))
	v2 = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[42])))
	if ava != avb {
		goto pC
	}
	avc = m.Env.PyDict_SetItem(m, d8, v2, v1)
	a = m.M
	v3 = avc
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
	avd = m.Env.PyObject_SetItem(m, d8, v2, v1)
	a = m.M
	v3 = avd
	goto pD
pE:
	ave = m.G1
	avf = *(*int32)(unsafe.Add(a, uint32(ave)+uint32(_consts[59])))
	iQ = Fn8130(m, fC, avf, dj, d8)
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
	avg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iQ)
	a = m.M
	v4 = 0
	v5 = m.G1
	avh = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[1])))
	avi = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[59])))
	avj = m.Env.PyDict_SetItem(m, avh, avi, iQ)
	a = m.M
	if !(v4 <= avj) {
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
	avk = m.G1
	avl = *(*int32)(unsafe.Add(a, uint32(avk)+uint32(_consts[56])))
	kl = Fn8127(m, avl)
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
	fD = Fn8132(m, dk)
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
	dk = Fn8131(m, av)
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
	avm = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[37])))
	d9 = Fn8129(m, fD, dk, wn, wn, avm)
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
	avn = m.G1
	avo = m.Env.PyDict_SetItemString(m, d9, avn+79956, av)
	a = m.M
	if !(wo <= avo) {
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
	avp = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	avq = m.G10
	wr = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[62])))
	wt = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[42])))
	if avp != avq {
		goto pL
	}
	avr = m.Env.PyDict_SetItem(m, d9, wt, ws)
	a = m.M
	wu = avr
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
	avs = m.Env.PyObject_SetItem(m, d9, wt, ws)
	a = m.M
	wu = avs
	goto pM
pN:
	avt = m.G1
	avu = *(*int32)(unsafe.Add(a, uint32(avt)+uint32(_consts[61])))
	iR = Fn8130(m, fD, avu, dk, d9)
	a = m.M
	if iR == 0 {
		h3 = fD
		h4 = d9
		h5 = 149
		h6 = dk
		h7 = pd
		goto q
	}
	avv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iR)
	a = m.M
	wv = m.G1
	avw = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[1])))
	avx = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[61])))
	avy = m.Env.PyDict_SetItem(m, avw, avx, iR)
	a = m.M
	if !(0 <= avy) {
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
	avz = m.G1
	avA = *(*int32)(unsafe.Add(a, uint32(avz)+uint32(_consts[55])))
	km = Fn8127(m, avA)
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
	cK = Fn8131(m, bu)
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
	eY = Fn8132(m, cK)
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
	avB = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[37])))
	aw = Fn8129(m, eY, cK, wL, wL, avB)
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
	avC = m.G1
	avD = m.Env.PyDict_SetItemString(m, aw, avC+79956, bu)
	a = m.M
	if !(0 <= avD) {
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
	avE = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	avF = m.G10
	wO = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[64])))
	wQ = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[40])))
	if avE != avF {
		goto pQ
	}
	avG = m.Env.PyDict_SetItem(m, aw, wQ, wP)
	a = m.M
	wR = avG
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
	avH = m.Env.PyObject_SetItem(m, aw, wQ, wP)
	a = m.M
	wR = avH
	goto pR
pS:
	avI = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	avJ = m.G10
	wT = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[65])))
	wV = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[42])))
	if avI != avJ {
		goto pT
	}
	avK = m.Env.PyDict_SetItem(m, aw, wV, wU)
	a = m.M
	wW = avK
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
	avL = m.Env.PyObject_SetItem(m, aw, wV, wU)
	a = m.M
	wW = avL
	goto pU
pV:
	avM = m.G1
	avN = *(*int32)(unsafe.Add(a, uint32(avM)+uint32(_consts[63])))
	iS = Fn8130(m, eY, avN, cK, aw)
	a = m.M
	if iS == 0 {
		cF = cK
		cG = 153
		cH = aw
		cI = eY
		cJ = pe
		goto h
	}
	avO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iS)
	a = m.M
	wX = m.G1
	avP = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[1])))
	avQ = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[63])))
	avR = m.Env.PyDict_SetItem(m, avP, avQ, iS)
	a = m.M
	if !(0 <= avR) {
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
	avS = m.G1
	avT = *(*int32)(unsafe.Add(a, uint32(avS)+uint32(_consts[55])))
	kn = Fn8127(m, avT)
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
	cL = Fn8131(m, ax)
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
	eZ = Fn8132(m, cL)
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
	avU = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[37])))
	ay = Fn8129(m, eZ, cL, xe, xe, avU)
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
	avV = m.G1
	avW = m.Env.PyDict_SetItemString(m, ay, avV+79956, ax)
	a = m.M
	if avW < 0 {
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
	avX = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	avY = m.G10
	xh = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[67])))
	xj = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[40])))
	if avX != avY {
		goto pY
	}
	avZ = m.Env.PyDict_SetItem(m, ay, xj, xi)
	a = m.M
	xk = avZ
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
	av0 = m.Env.PyObject_SetItem(m, ay, xj, xi)
	a = m.M
	xk = av0
	goto pZ
p0:
	av1 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	av2 = m.G10
	xm = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[68])))
	xo = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[42])))
	if av1 != av2 {
		goto p1
	}
	av3 = m.Env.PyDict_SetItem(m, ay, xo, xn)
	a = m.M
	xp = av3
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
	av4 = m.Env.PyObject_SetItem(m, ay, xo, xn)
	a = m.M
	xp = av4
	goto p2
p3:
	av5 = m.G1
	av6 = *(*int32)(unsafe.Add(a, uint32(av5)+uint32(_consts[66])))
	iT = Fn8130(m, eZ, av6, cL, ay)
	a = m.M
	if iT == 0 {
		no = ay
		np = eZ
		nq = n1
		nr = cL
		ns = pg
		goto D
	}
	av7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iT)
	a = m.M
	xq = m.G1
	av8 = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[1])))
	av9 = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[66])))
	awa = m.Env.PyDict_SetItem(m, av8, av9, iT)
	a = m.M
	if !(0 <= awa) {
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
	awb = m.G1
	awc = *(*int32)(unsafe.Add(a, uint32(awb)+uint32(_consts[56])))
	ko = Fn8127(m, awc)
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
	an = Fn8131(m, bv)
	a = m.M
	if an == 0 {
		aqO = bv
		aqP = n2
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
	cM = Fn8132(m, an)
	a = m.M
	if cM == 0 {
		aqL = an
		aqM = bv
		aqN = n2
		goto bP
	}
	xF = m.G1
	xG = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[69])))
	awd = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[37])))
	ae = Fn8129(m, cM, an, xG, xG, awd)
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
	awe = m.G1
	awf = m.Env.PyDict_SetItemString(m, ae, awe+79956, bv)
	a = m.M
	if awf < 0 {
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
	awg = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	awh = m.G10
	xJ = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[70])))
	xL = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[40])))
	if awg != awh {
		goto p6
	}
	awi = m.Env.PyDict_SetItem(m, ae, xL, xK)
	a = m.M
	xM = awi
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
	awj = m.Env.PyObject_SetItem(m, ae, xL, xK)
	a = m.M
	xM = awj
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
	awk = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[34])))
	awl = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[41])))
	awm = m.Env.PyDict_SetItem(m, hu, awk, awl)
	a = m.M
	if !(0 <= awm) {
		j6 = an
		j7 = hu
		j8 = 166
		j9 = cM
		ka = ae
		goto u
	}
	mv = m.G1
	awn = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[71])))
	awo = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[37])))
	awp = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[1])))
	awq = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[72])))
	hv = Fn8128(m, mv+761792, awn, awo, awp, awq)
	a = m.M
	if hv == 0 {
		l3 = an
		l4 = hu
		l5 = 166
		l6 = cM
		l7 = ae
		goto A
	}
	awr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hv)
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
	aws = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	awt = m.G10
	awu = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(awu)+uint32(_consts[50])))
	if aws != awt {
		goto p9
	}
	awv = m.Env.PyDict_SetItem(m, ae, xO, hv)
	a = m.M
	xP = awv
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
	aww = m.Env.PyObject_SetItem(m, ae, xO, hv)
	a = m.M
	xP = aww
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
	awx = m.G1
	awy = *(*int32)(unsafe.Add(a, uint32(awx)+uint32(_consts[69])))
	iU = Fn8130(m, cM, awy, an, ae)
	a = m.M
	if iU == 0 {
		da = an
		db = xT
		dc = cM
		dd = ae
		goto k
	}
	awz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iU)
	a = m.M
	xU = m.G1
	awA = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[1])))
	awB = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[69])))
	awC = m.Env.PyDict_SetItem(m, awA, awB, iU)
	a = m.M
	if !(0 <= awC) {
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
	awD = m.G1
	awE = *(*int32)(unsafe.Add(a, uint32(awD)+uint32(_consts[55])))
	kp = Fn8127(m, awE)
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
	e0 = Fn8132(m, cN)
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
	cN = Fn8131(m, az)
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
	awF = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[37])))
	aA = Fn8129(m, e0, cN, yc, yc, awF)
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
	awG = m.G1
	awH = m.Env.PyDict_SetItemString(m, aA, awG+79956, az)
	a = m.M
	if !(0 <= awH) {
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
	awI = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	awJ = m.G10
	yf = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[74])))
	yh = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[40])))
	if awI != awJ {
		goto qi
	}
	awK = m.Env.PyDict_SetItem(m, aA, yh, yg)
	a = m.M
	yi = awK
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
	awL = m.Env.PyObject_SetItem(m, aA, yh, yg)
	a = m.M
	yi = awL
	goto qj
qk:
	awM = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	awN = m.G10
	yk = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[75])))
	ym = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[42])))
	if awM != awN {
		goto ql
	}
	awO = m.Env.PyDict_SetItem(m, aA, ym, yl)
	a = m.M
	yn = awO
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
	awP = m.Env.PyObject_SetItem(m, aA, ym, yl)
	a = m.M
	yn = awP
	goto qm
qn:
	awQ = m.G1
	awR = *(*int32)(unsafe.Add(a, uint32(awQ)+uint32(_consts[73])))
	iV = Fn8130(m, e0, awR, cN, aA)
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
	awS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iV)
	a = m.M
	yo = m.G1
	awT = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[1])))
	awU = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[73])))
	awV = m.Env.PyDict_SetItem(m, awT, awU, iV)
	a = m.M
	if !(0 <= awV) {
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
	awW = m.G1
	awX = *(*int32)(unsafe.Add(a, uint32(awW)+uint32(_consts[55])))
	kq = Fn8127(m, awX)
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
	dl = Fn8131(m, bw)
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
	fE = Fn8132(m, dl)
	a = m.M
	if fE == 0 {
		aqC = dl
		aqD = bw
		aqE = n4
		goto bR
	}
	yC = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[76])))
	awY = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[37])))
	ea = Fn8129(m, fE, dl, yD, yD, awY)
	a = m.M
	if ea == 0 {
		aqx = dl
		aqy = bw
		aqz = n4
		aqA = fE
		goto bS
	}
	if dl == bw {
		goto qp
	}
	awZ = m.G1
	aw0 = m.Env.PyDict_SetItemString(m, ea, awZ+79956, bw)
	a = m.M
	if !(0 <= aw0) {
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
	aw1 = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	aw2 = m.G10
	yG = m.G1
	yH = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[77])))
	yI = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[42])))
	if aw1 != aw2 {
		goto qq
	}
	aw3 = m.Env.PyDict_SetItem(m, ea, yI, yH)
	a = m.M
	yJ = aw3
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
	aw4 = m.Env.PyObject_SetItem(m, ea, yI, yH)
	a = m.M
	yJ = aw4
	goto qr
qs:
	aw5 = m.G1
	aw6 = *(*int32)(unsafe.Add(a, uint32(aw5)+uint32(_consts[76])))
	iW = Fn8130(m, fE, aw6, dl, ea)
	a = m.M
	if iW == 0 {
		t = dl
		u = 176
		v = ea
		w = fE
		x = pk
		goto d
	}
	aw7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iW)
	a = m.M
	yK = 0
	yL = m.G1
	aw8 = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[1])))
	aw9 = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[76])))
	axa = m.Env.PyDict_SetItem(m, aw8, aw9, iW)
	a = m.M
	if !(yK <= axa) {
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
	axb = m.G1
	axc = *(*int32)(unsafe.Add(a, uint32(axb)+uint32(_consts[55])))
	kr = Fn8127(m, axc)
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
	eb = Fn8131(m, bx)
	a = m.M
	if eb == 0 {
		aqw = 180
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
	gG = Fn8132(m, eb)
	a = m.M
	if gG == 0 {
		cC = 180
		cD = eb
		cE = bx
		goto i
	}
	yZ = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[78])))
	axd = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[37])))
	e1 = Fn8129(m, gG, eb, y0, y0, axd)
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
	axe = m.G1
	axf = m.Env.PyDict_SetItemString(m, e1, axe+79956, bx)
	a = m.M
	if !(y1 <= axf) {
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
	axg = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	axh = m.G10
	y4 = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[79])))
	y6 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[42])))
	if axg != axh {
		goto qv
	}
	axi = m.Env.PyDict_SetItem(m, e1, y6, y5)
	a = m.M
	y7 = axi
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
	axj = m.Env.PyObject_SetItem(m, e1, y6, y5)
	a = m.M
	y7 = axj
	goto qw
qx:
	axk = m.G1
	axl = *(*int32)(unsafe.Add(a, uint32(axk)+uint32(_consts[78])))
	iX = Fn8130(m, gG, axl, eb, e1)
	a = m.M
	if iX == 0 {
		aqv = pl
		goto bU
	}
	axm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iX)
	a = m.M
	y8 = m.G1
	axn = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[1])))
	axo = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[78])))
	axp = m.Env.PyDict_SetItem(m, axn, axo, iX)
	a = m.M
	if !(0 <= axp) {
		aqv = iX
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
	axq = m.G1
	axr = *(*int32)(unsafe.Add(a, uint32(axq)+uint32(_consts[55])))
	ks = Fn8127(m, axr)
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
	gH = Fn8131(m, aB)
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
	fF = Fn8132(m, gH)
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
	axs = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[37])))
	ec = Fn8129(m, fF, gH, zp, zp, axs)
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
	axt = m.G1
	axu = m.Env.PyDict_SetItemString(m, ec, axt+79956, aB)
	a = m.M
	if !(0 <= axu) {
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
	axv = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	axw = m.G10
	zs = m.G1
	zt = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[81])))
	zu = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[42])))
	if axv != axw {
		goto qA
	}
	axx = m.Env.PyDict_SetItem(m, ec, zu, zt)
	a = m.M
	zv = axx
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
	axy = m.Env.PyObject_SetItem(m, ec, zu, zt)
	a = m.M
	zv = axy
	goto qB
qC:
	axz = m.G1
	axA = *(*int32)(unsafe.Add(a, uint32(axz)+uint32(_consts[80])))
	iY = Fn8130(m, fF, axA, gH, ec)
	a = m.M
	if iY == 0 {
		nl = pn
		nm = fF
		nn = ec
		goto E
	}
	axB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iY)
	a = m.M
	zw = m.G1
	axC = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[1])))
	axD = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[80])))
	axE = m.Env.PyDict_SetItem(m, axC, axD, iY)
	a = m.M
	if !(0 <= axE) {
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
	axF = m.G1
	axG = *(*int32)(unsafe.Add(a, uint32(axF)+uint32(_consts[56])))
	kt = Fn8127(m, axG)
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
	fG = Fn8132(m, dm)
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
	dm = Fn8131(m, aC)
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
	axH = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[37])))
	ed = Fn8129(m, fG, dm, zO, zO, axH)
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
	axI = m.G1
	axJ = m.Env.PyDict_SetItemString(m, ed, axI+79956, aC)
	a = m.M
	if !(0 <= axJ) {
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
	axK = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	axL = m.G10
	zR = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[83])))
	zT = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[42])))
	if axK != axL {
		goto qJ
	}
	axM = m.Env.PyDict_SetItem(m, ed, zT, zS)
	a = m.M
	zU = axM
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
	axN = m.Env.PyObject_SetItem(m, ed, zT, zS)
	a = m.M
	zU = axN
	goto qK
qL:
	axO = m.G1
	axP = *(*int32)(unsafe.Add(a, uint32(axO)+uint32(_consts[82])))
	iZ = Fn8130(m, fG, axP, dm, ed)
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
	axQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iZ)
	a = m.M
	zV = m.G1
	axR = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[1])))
	axS = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[82])))
	axT = m.Env.PyDict_SetItem(m, axR, axS, iZ)
	a = m.M
	if !(0 <= axT) {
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
	axU = m.G1
	axV = *(*int32)(unsafe.Add(a, uint32(axU)+uint32(_consts[56])))
	ku = Fn8127(m, axV)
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
	dn = Fn8131(m, by)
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
	fH = Fn8132(m, dn)
	a = m.M
	if fH == 0 {
		aqC = dn
		aqD = by
		aqE = n6
		goto bR
	}
	z9 = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[84])))
	axW = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[37])))
	ee = Fn8129(m, fH, dn, Aa, Aa, axW)
	a = m.M
	if ee == 0 {
		aqx = dn
		aqy = by
		aqz = n6
		aqA = fH
		goto bS
	}
	if dn == by {
		goto qN
	}
	axX = m.G1
	axY = m.Env.PyDict_SetItemString(m, ee, axX+79956, by)
	a = m.M
	if !(0 <= axY) {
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
	axZ = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	ax0 = m.G10
	Ad = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[85])))
	Af = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[40])))
	if axZ != ax0 {
		goto qO
	}
	ax1 = m.Env.PyDict_SetItem(m, ee, Af, Ae)
	a = m.M
	Ag = ax1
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
	ax2 = m.Env.PyObject_SetItem(m, ee, Af, Ae)
	a = m.M
	Ag = ax2
	goto qP
qQ:
	ax3 = m.G1
	ax4 = *(*int32)(unsafe.Add(a, uint32(ax3)+uint32(_consts[84])))
	i0 = Fn8130(m, fH, ax4, dn, ee)
	a = m.M
	if i0 == 0 {
		t = dn
		u = 192
		v = ee
		w = fH
		x = pq
		goto d
	}
	ax5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i0)
	a = m.M
	Ah = 0
	Ai = m.G1
	ax6 = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[1])))
	ax7 = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[84])))
	ax8 = m.Env.PyDict_SetItem(m, ax6, ax7, i0)
	a = m.M
	if !(Ah <= ax8) {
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
	ax9 = m.G1
	aya = *(*int32)(unsafe.Add(a, uint32(ax9)+uint32(_consts[84])))
	kv = Fn8127(m, aya)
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
	do = Fn8131(m, bz)
	a = m.M
	if do == 0 {
		aqw = 196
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
	fI = Fn8132(m, do)
	a = m.M
	if fI == 0 {
		cC = 196
		cD = do
		cE = bz
		goto i
	}
	Aw = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[86])))
	ayb = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[37])))
	bA = Fn8129(m, fI, do, Ax, Ax, ayb)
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
	ayc = m.G1
	ayd = m.Env.PyDict_SetItemString(m, bA, ayc+79956, bz)
	a = m.M
	if !(Ay <= ayd) {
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
	aye = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	ayf = m.G10
	AB = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[87])))
	AD = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[40])))
	if aye != ayf {
		goto qT
	}
	ayg = m.Env.PyDict_SetItem(m, bA, AD, AC)
	a = m.M
	AE = ayg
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
	ayh = m.Env.PyObject_SetItem(m, bA, AD, AC)
	a = m.M
	AE = ayh
	goto qU
qV:
	ayi = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	ayj = m.G10
	AG = m.G1
	AH = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[88])))
	AI = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[42])))
	if ayi != ayj {
		goto qW
	}
	ayk = m.Env.PyDict_SetItem(m, bA, AI, AH)
	a = m.M
	AJ = ayk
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
	ayl = m.Env.PyObject_SetItem(m, bA, AI, AH)
	a = m.M
	AJ = ayl
	goto qX
qY:
	aym = m.G1
	ayn = *(*int32)(unsafe.Add(a, uint32(aym)+uint32(_consts[86])))
	i1 = Fn8130(m, fI, ayn, do, bA)
	a = m.M
	if i1 == 0 {
		aqu = pr
		goto bV
	}
	ayo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i1)
	a = m.M
	AK = m.G1
	ayp = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[1])))
	ayq = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[86])))
	ayr = m.Env.PyDict_SetItem(m, ayp, ayq, i1)
	a = m.M
	if !(0 <= ayr) {
		aqu = i1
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
	ays = m.G1
	ayt = *(*int32)(unsafe.Add(a, uint32(ays)+uint32(_consts[84])))
	kw = Fn8127(m, ayt)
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
	ao = Fn8131(m, cO)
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
	aD = Fn8132(m, ao)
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
	ayx = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ayy = m.G10
	A5 = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[87])))
	A7 = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[40])))
	if ayx != ayy {
		goto q1
	}
	ayz = m.Env.PyDict_SetItem(m, I, A7, A6)
	a = m.M
	A8 = ayz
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
	ayu = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[37])))
	I = Fn8129(m, aD, ao, A1, A1, ayu)
	a = m.M
	if I == 0 {
		pt = aD
		pu = 0
		goto dy
	}
	if ao == cO {
		goto dz
	}
	ayv = m.G1
	ayw = m.Env.PyDict_SetItemString(m, I, ayv+79956, cO)
	a = m.M
	if 0 <= ayw {
		goto dz
	}
	pt = aD
	pu = I
	goto dy
q1:
	ayA = m.Env.PyObject_SetItem(m, I, A7, A6)
	a = m.M
	A8 = ayA
	goto q2
q3:
	ayB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ayC = m.G10
	Ba = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[90])))
	Bc = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[42])))
	if ayB != ayC {
		goto q4
	}
	ayD = m.Env.PyDict_SetItem(m, I, Bc, Bb)
	a = m.M
	Bd = ayD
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
	ayE = m.Env.PyObject_SetItem(m, I, Bc, Bb)
	a = m.M
	Bd = ayE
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
	ayF = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[91])))
	ayG = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[92])))
	ayH = m.Env.PyDict_SetItem(m, hw, ayF, ayG)
	a = m.M
	if !(0 <= ayH) {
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
	ayI = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[93])))
	ayJ = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[37])))
	ayK = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[1])))
	ayL = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[94])))
	gI = Fn8128(m, mx+761808, ayI, ayJ, ayK, ayL)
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
	ayM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gI)
	a = m.M
	ayN = m.Env.PyList_Append(m, ef, gI)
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
	ayO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ayP = m.G10
	ayQ = m.G1
	Bf = *(*int32)(unsafe.Add(a, uint32(ayQ)+uint32(_consts[47])))
	if ayO != ayP {
		goto q7
	}
	ayR = m.Env.PyDict_SetItem(m, I, Bf, gI)
	a = m.M
	Bg = ayR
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
	ayS = m.Env.PyObject_SetItem(m, I, Bf, gI)
	a = m.M
	Bg = ayS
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
	ayT = m.G1
	ayU = *(*int32)(unsafe.Add(a, uint32(ayT)+uint32(_consts[89])))
	id = Fn8130(m, aD, ayU, ao, I)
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
	ayV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, id)
	a = m.M
	Fn8133(m, ef, id)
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
	ayW = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[1])))
	ayX = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[89])))
	ayY = m.Env.PyDict_SetItem(m, ayW, ayX, id)
	a = m.M
	if !(0 <= ayY) {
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
	ayZ = m.G1
	ay0 = *(*int32)(unsafe.Add(a, uint32(ayZ)+uint32(_consts[84])))
	kx = Fn8127(m, ay0)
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
	e2 = Fn8132(m, cP)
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
	cP = Fn8131(m, aE)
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
	ay1 = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[37])))
	aF = Fn8129(m, e2, cP, BD, BD, ay1)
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
	ay2 = m.G1
	ay3 = m.Env.PyDict_SetItemString(m, aF, ay2+79956, aE)
	a = m.M
	if !(0 <= ay3) {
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
	ay4 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ay5 = m.G10
	BG = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[96])))
	BI = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[40])))
	if ay4 != ay5 {
		goto rg
	}
	ay6 = m.Env.PyDict_SetItem(m, aF, BI, BH)
	a = m.M
	BJ = ay6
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
	ay7 = m.Env.PyObject_SetItem(m, aF, BI, BH)
	a = m.M
	BJ = ay7
	goto rh
ri:
	ay8 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ay9 = m.G10
	BL = m.G1
	BM = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[97])))
	BN = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[42])))
	if ay8 != ay9 {
		goto rj
	}
	aza = m.Env.PyDict_SetItem(m, aF, BN, BM)
	a = m.M
	BO = aza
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
	azb = m.Env.PyObject_SetItem(m, aF, BN, BM)
	a = m.M
	BO = azb
	goto rk
rl:
	azc = m.G1
	azd = *(*int32)(unsafe.Add(a, uint32(azc)+uint32(_consts[95])))
	i2 = Fn8130(m, e2, azd, cP, aF)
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
	aze = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i2)
	a = m.M
	BP = m.G1
	azf = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[1])))
	azg = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[95])))
	azh = m.Env.PyDict_SetItem(m, azf, azg, i2)
	a = m.M
	if !(0 <= azh) {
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
	azi = m.G1
	azj = *(*int32)(unsafe.Add(a, uint32(azi)+uint32(_consts[84])))
	ky = Fn8127(m, azj)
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
	cQ = Fn8131(m, bB)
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
	e3 = Fn8132(m, cQ)
	a = m.M
	if e3 == 0 {
		aqm = bB
		aqn = n9
		aqo = cQ
		goto bX
	}
	B3 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[98])))
	azk = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[37])))
	aG = Fn8129(m, e3, cQ, B4, B4, azk)
	a = m.M
	if aG == 0 {
		aqh = bB
		aqi = n9
		aqj = e3
		aqk = cQ
		goto bY
	}
	if cQ == bB {
		goto rn
	}
	azl = m.G1
	azm = m.Env.PyDict_SetItemString(m, aG, azl+79956, bB)
	a = m.M
	if !(0 <= azm) {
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
	azn = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	azo = m.G10
	B7 = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[99])))
	B9 = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[40])))
	if azn != azo {
		goto ro
	}
	azp = m.Env.PyDict_SetItem(m, aG, B9, B8)
	a = m.M
	Ca = azp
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
	azq = m.Env.PyObject_SetItem(m, aG, B9, B8)
	a = m.M
	Ca = azq
	goto rp
rq:
	azr = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	azs = m.G10
	Cc = m.G1
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[100])))
	Ce = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[42])))
	if azr != azs {
		goto rr
	}
	azt = m.Env.PyDict_SetItem(m, aG, Ce, Cd)
	a = m.M
	Cf = azt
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
	azu = m.Env.PyObject_SetItem(m, aG, Ce, Cd)
	a = m.M
	Cf = azu
	goto rs
rt:
	azv = m.G1
	azw = *(*int32)(unsafe.Add(a, uint32(azv)+uint32(_consts[98])))
	i3 = Fn8130(m, e3, azw, cQ, aG)
	a = m.M
	if i3 == 0 {
		t = py
		u = 214
		v = aG
		w = e3
		x = cQ
		goto d
	}
	azx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i3)
	a = m.M
	Cg = 0
	Ch = m.G1
	azy = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[1])))
	azz = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[98])))
	azA = m.Env.PyDict_SetItem(m, azy, azz, i3)
	a = m.M
	if !(Cg <= azA) {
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
	azB = m.G1
	azC = *(*int32)(unsafe.Add(a, uint32(azB)+uint32(_consts[84])))
	kz = Fn8127(m, azC)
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
	dp = Fn8131(m, bC)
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
	fJ = Fn8132(m, dp)
	a = m.M
	if fJ == 0 {
		cC = 219
		cD = dp
		cE = bC
		goto i
	}
	Cv = m.G1
	Cw = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[101])))
	azD = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[37])))
	bD = Fn8129(m, fJ, dp, Cw, Cw, azD)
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
	azE = m.G1
	azF = m.Env.PyDict_SetItemString(m, bD, azE+79956, bC)
	a = m.M
	if !(Cx <= azF) {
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
	azG = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	azH = m.G10
	CA = m.G1
	CB = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[99])))
	CC = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[40])))
	if azG != azH {
		goto rw
	}
	azI = m.Env.PyDict_SetItem(m, bD, CC, CB)
	a = m.M
	CD = azI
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
	azJ = m.Env.PyObject_SetItem(m, bD, CC, CB)
	a = m.M
	CD = azJ
	goto rx
ry:
	azK = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	azL = m.G10
	CF = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[102])))
	CH = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[42])))
	if azK != azL {
		goto rz
	}
	azM = m.Env.PyDict_SetItem(m, bD, CH, CG)
	a = m.M
	CI = azM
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
	azN = m.Env.PyObject_SetItem(m, bD, CH, CG)
	a = m.M
	CI = azN
	goto rA
rB:
	azO = m.G1
	azP = *(*int32)(unsafe.Add(a, uint32(azO)+uint32(_consts[101])))
	i4 = Fn8130(m, fJ, azP, dp, bD)
	a = m.M
	if i4 == 0 {
		aqg = pz
		goto bZ
	}
	azQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i4)
	a = m.M
	CJ = m.G1
	azR = *(*int32)(unsafe.Add(a, uint32(CJ)+uint32(_consts[1])))
	azS = *(*int32)(unsafe.Add(a, uint32(CJ)+uint32(_consts[101])))
	azT = m.Env.PyDict_SetItem(m, azR, azS, i4)
	a = m.M
	if !(0 <= azT) {
		aqg = i4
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
	azU = m.G1
	azV = *(*int32)(unsafe.Add(a, uint32(azU)+uint32(_consts[84])))
	kA = Fn8127(m, azV)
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
	eg = Fn8131(m, cR)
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
	e4 = Fn8132(m, eg)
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
	azZ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	az0 = m.G10
	C3 = m.G1
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[103])))
	C5 = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[40])))
	if azZ != az0 {
		goto rE
	}
	az1 = m.Env.PyDict_SetItem(m, aH, C5, C4)
	a = m.M
	C6 = az1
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
	azW = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[37])))
	aH = Fn8129(m, e4, eg, C0, C0, azW)
	a = m.M
	if aH == 0 {
		pB = e4
		pC = 0
		goto d4
	}
	if eg == cR {
		goto d5
	}
	azX = m.G1
	azY = m.Env.PyDict_SetItemString(m, aH, azX+79956, cR)
	a = m.M
	if 0 <= azY {
		goto d5
	}
	pB = e4
	pC = aH
	goto d4
rE:
	az2 = m.Env.PyObject_SetItem(m, aH, C5, C4)
	a = m.M
	C6 = az2
	goto rF
rG:
	az3 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	az4 = m.G10
	C8 = m.G1
	C9 = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[105])))
	Da = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[42])))
	if az3 != az4 {
		goto rH
	}
	az5 = m.Env.PyDict_SetItem(m, aH, Da, C9)
	a = m.M
	Db = az5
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
	az6 = m.Env.PyObject_SetItem(m, aH, Da, C9)
	a = m.M
	Db = az6
	goto rI
rJ:
	az7 = m.G1
	az8 = *(*int32)(unsafe.Add(a, uint32(az7)+uint32(_consts[104])))
	i5 = Fn8130(m, e4, az8, eg, aH)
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
	az9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i5)
	a = m.M
	Dc = m.G1
	aAa = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[1])))
	aAb = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[104])))
	aAc = m.Env.PyDict_SetItem(m, aAa, aAb, i5)
	a = m.M
	if !(0 <= aAc) {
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
	aAd = m.G1
	aAe = *(*int32)(unsafe.Add(a, uint32(aAd)+uint32(_consts[84])))
	kB = Fn8127(m, aAe)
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
	e5 = Fn8132(m, cS)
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
	cS = Fn8131(m, aI)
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
	aAf = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[37])))
	aJ = Fn8129(m, e5, cS, Du, Du, aAf)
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
	aAg = m.G1
	aAh = m.Env.PyDict_SetItemString(m, aJ, aAg+79956, aI)
	a = m.M
	if !(0 <= aAh) {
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
	aAi = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aAj = m.G10
	Dx = m.G1
	Dy = *(*int32)(unsafe.Add(a, uint32(Dx)+uint32(_consts[107])))
	Dz = *(*int32)(unsafe.Add(a, uint32(Dx)+uint32(_consts[40])))
	if aAi != aAj {
		goto rQ
	}
	aAk = m.Env.PyDict_SetItem(m, aJ, Dz, Dy)
	a = m.M
	DA = aAk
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
	aAl = m.Env.PyObject_SetItem(m, aJ, Dz, Dy)
	a = m.M
	DA = aAl
	goto rR
rS:
	aAm = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aAn = m.G10
	DC = m.G1
	DD = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[108])))
	DE = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[42])))
	if aAm != aAn {
		goto rT
	}
	aAo = m.Env.PyDict_SetItem(m, aJ, DE, DD)
	a = m.M
	DF = aAo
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
	aAp = m.Env.PyObject_SetItem(m, aJ, DE, DD)
	a = m.M
	DF = aAp
	goto rU
rV:
	aAq = m.G1
	aAr = *(*int32)(unsafe.Add(a, uint32(aAq)+uint32(_consts[106])))
	i6 = Fn8130(m, e5, aAr, cS, aJ)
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
	aAs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i6)
	a = m.M
	DG = m.G1
	aAt = *(*int32)(unsafe.Add(a, uint32(DG)+uint32(_consts[1])))
	aAu = *(*int32)(unsafe.Add(a, uint32(DG)+uint32(_consts[106])))
	aAv = m.Env.PyDict_SetItem(m, aAt, aAu, i6)
	a = m.M
	if !(0 <= aAv) {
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
	aAw = m.G1
	aAx = *(*int32)(unsafe.Add(a, uint32(aAw)+uint32(_consts[55])))
	kC = Fn8127(m, aAx)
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
	aK = Fn8131(m, bE)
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
	dq = Fn8132(m, aK)
	a = m.M
	if dq == 0 {
		aqm = bE
		aqn = ob
		aqo = aK
		goto bX
	}
	DU = m.G1
	DV = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[109])))
	aAy = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[37])))
	ag = Fn8129(m, dq, aK, DV, DV, aAy)
	a = m.M
	if ag == 0 {
		aqh = bE
		aqi = ob
		aqj = dq
		aqk = aK
		goto bY
	}
	if aK == bE {
		goto rX
	}
	aAz = m.G1
	aAA = m.Env.PyDict_SetItemString(m, ag, aAz+79956, bE)
	a = m.M
	if !(0 <= aAA) {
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
	aAB = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aAC = m.G10
	DY = m.G1
	DZ = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[110])))
	D0 = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[40])))
	if aAB != aAC {
		goto rY
	}
	aAD = m.Env.PyDict_SetItem(m, ag, D0, DZ)
	a = m.M
	D1 = aAD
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
	aAE = m.Env.PyObject_SetItem(m, ag, D0, DZ)
	a = m.M
	D1 = aAE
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
	aAF = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[34])))
	aAG = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[41])))
	aAH = m.Env.PyDict_SetItem(m, ie, aAF, aAG)
	a = m.M
	if aAH < 0 {
		goto b0
	}
	mz = m.G1
	aAI = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[111])))
	aAJ = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[37])))
	aAK = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[1])))
	aAL = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[112])))
	hx = Fn8128(m, mz+761824, aAI, aAJ, aAK, aAL)
	a = m.M
	if hx == 0 {
		goto b0
	}
	aAM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hx)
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
	aAN = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aAO = m.G10
	aAP = m.G1
	D3 = *(*int32)(unsafe.Add(a, uint32(aAP)+uint32(_consts[50])))
	if aAN != aAO {
		goto r1
	}
	aAQ = m.Env.PyDict_SetItem(m, ag, D3, hx)
	a = m.M
	D4 = aAQ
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
	aAR = m.Env.PyObject_SetItem(m, ag, D3, hx)
	a = m.M
	D4 = aAR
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
	aAS = m.G1
	aAT = *(*int32)(unsafe.Add(a, uint32(aAS)+uint32(_consts[109])))
	i7 = Fn8130(m, dq, aAT, aK, ag)
	a = m.M
	if i7 == 0 {
		t = 0
		u = D7
		v = ag
		w = dq
		x = aK
		goto d
	}
	aAU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i7)
	a = m.M
	D8 = m.G1
	aAV = *(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[1])))
	aAW = *(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[109])))
	aAX = m.Env.PyDict_SetItem(m, aAV, aAW, i7)
	a = m.M
	if !(0 <= aAX) {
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
	aAY = m.G1
	aAZ = *(*int32)(unsafe.Add(a, uint32(aAY)+uint32(_consts[55])))
	kD = Fn8127(m, aAZ)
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
	dr = Fn8131(m, bF)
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
	fK = Fn8132(m, dr)
	a = m.M
	if fK == 0 {
		cC = 242
		cD = dr
		cE = bF
		goto i
	}
	Em = m.G1
	En = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[113])))
	aA0 = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[37])))
	eh = Fn8129(m, fK, dr, En, En, aA0)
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
	aA1 = m.G1
	aA2 = m.Env.PyDict_SetItemString(m, eh, aA1+79956, bF)
	a = m.M
	if !(0 <= aA2) {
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
	aA3 = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	aA4 = m.G10
	Eq = m.G1
	Er = *(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[114])))
	Es = *(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[42])))
	if aA3 != aA4 {
		goto r6
	}
	aA5 = m.Env.PyDict_SetItem(m, eh, Es, Er)
	a = m.M
	Et = aA5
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
	aA6 = m.Env.PyObject_SetItem(m, eh, Es, Er)
	a = m.M
	Et = aA6
	goto r7
r8:
	aA7 = m.G1
	aA8 = *(*int32)(unsafe.Add(a, uint32(aA7)+uint32(_consts[113])))
	i8 = Fn8130(m, fK, aA8, dr, eh)
	a = m.M
	if i8 == 0 {
		t = eh
		u = 242
		v = dr
		w = pH
		x = fK
		goto d
	}
	aA9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i8)
	a = m.M
	Eu = m.G1
	aBa = *(*int32)(unsafe.Add(a, uint32(Eu)+uint32(_consts[1])))
	aBb = *(*int32)(unsafe.Add(a, uint32(Eu)+uint32(_consts[113])))
	aBc = m.Env.PyDict_SetItem(m, aBa, aBb, i8)
	a = m.M
	if !(0 <= aBc) {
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
	aBd = m.G1
	aBe = *(*int32)(unsafe.Add(a, uint32(aBd)+uint32(_consts[55])))
	kE = Fn8127(m, aBe)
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
	ds = Fn8131(m, aL)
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
	fL = Fn8132(m, ds)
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
	aBf = *(*int32)(unsafe.Add(a, uint32(EJ)+uint32(_consts[37])))
	ei = Fn8129(m, fL, ds, EK, EK, aBf)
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
	aBg = m.G1
	aBh = m.Env.PyDict_SetItemString(m, ei, aBg+79956, aL)
	a = m.M
	if !(0 <= aBh) {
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
	aBi = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	aBj = m.G10
	EN = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[116])))
	EP = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[42])))
	if aBi != aBj {
		goto sb
	}
	aBk = m.Env.PyDict_SetItem(m, ei, EP, EO)
	a = m.M
	EQ = aBk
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
	aBl = m.Env.PyObject_SetItem(m, ei, EP, EO)
	a = m.M
	EQ = aBl
	goto sc
sd:
	aBm = m.G1
	aBn = *(*int32)(unsafe.Add(a, uint32(aBm)+uint32(_consts[115])))
	i9 = Fn8130(m, fL, aBn, ds, ei)
	a = m.M
	if i9 == 0 {
		t = ds
		u = 246
		v = fL
		w = ei
		x = pJ
		goto d
	}
	aBo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i9)
	a = m.M
	ER = m.G1
	aBp = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[1])))
	aBq = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[115])))
	aBr = m.Env.PyDict_SetItem(m, aBp, aBq, i9)
	a = m.M
	if !(0 <= aBr) {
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
	aBs = m.G1
	aBt = *(*int32)(unsafe.Add(a, uint32(aBs)+uint32(_consts[55])))
	kF = Fn8127(m, aBt)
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
	dt = Fn8131(m, aM)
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
	fM = Fn8132(m, dt)
	a = m.M
	if fM == 0 {
		cC = oc
		cD = aM
		cE = dt
		goto i
	}
	E6 = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[117])))
	aBu = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[37])))
	ej = Fn8129(m, fM, dt, E7, E7, aBu)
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
	aBv = m.G1
	aBw = m.Env.PyDict_SetItemString(m, ej, aBv+79956, aM)
	a = m.M
	if aBw < 0 {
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
	aBx = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	aBy = m.G10
	Fa = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(Fa)+uint32(_consts[118])))
	Fc = *(*int32)(unsafe.Add(a, uint32(Fa)+uint32(_consts[42])))
	if aBx != aBy {
		goto sg
	}
	aBz = m.Env.PyDict_SetItem(m, ej, Fc, Fb)
	a = m.M
	Fd = aBz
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
	aBA = m.Env.PyObject_SetItem(m, ej, Fc, Fb)
	a = m.M
	Fd = aBA
	goto sh
si:
	aBB = m.G1
	aBC = *(*int32)(unsafe.Add(a, uint32(aBB)+uint32(_consts[117])))
	ja = Fn8130(m, fM, aBC, dt, ej)
	a = m.M
	if ja == 0 {
		y = fM
		z = b
		A = 250
		B = dt
		C = ej
		goto e
	}
	aBD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ja)
	a = m.M
	Fe = m.G1
	aBE = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[1])))
	aBF = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[117])))
	aBG = m.Env.PyDict_SetItem(m, aBE, aBF, ja)
	a = m.M
	if !(0 <= aBG) {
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
	aBH = m.G1
	aBI = *(*int32)(unsafe.Add(a, uint32(aBH)+uint32(_consts[56])))
	kG = Fn8127(m, aBI)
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
	du = Fn8132(m, aO)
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
	aO = Fn8131(m, aN)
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
	aBJ = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[37])))
	bG = Fn8129(m, du, aO, Fv, Fv, aBJ)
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
	aBK = m.G1
	aBL = m.Env.PyDict_SetItemString(m, bG, aBK+79956, aN)
	a = m.M
	if !(0 <= aBL) {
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
	aBM = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[120])))
	aBN = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[14])))
	aBO = m.Env.PyDict_SetItem(m, hy, aBM, aBN)
	a = m.M
	if aBO < 0 {
		goto Z
	}
	Fz = m.G1
	aBP = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[34])))
	aBQ = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[44])))
	aBR = m.Env.PyDict_SetItem(m, hy, aBP, aBQ)
	a = m.M
	if aBR < 0 {
		goto Z
	}
	mB = m.G1
	aBS = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[121])))
	aBT = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[37])))
	aBU = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[1])))
	aBV = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[122])))
	gK = Fn8128(m, mB+761840, aBS, aBT, aBU, aBV)
	a = m.M
	if gK == 0 {
		goto Z
	}
	aBW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gK)
	a = m.M
	aBX = m.Env.PyList_Append(m, gJ, gK)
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
	aBY = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	aBZ = m.G10
	aB0 = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(aB0)+uint32(_consts[47])))
	if aBY != aBZ {
		goto sp
	}
	aB1 = m.Env.PyDict_SetItem(m, bG, FA, gK)
	a = m.M
	FB = aB1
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
	aB2 = m.Env.PyObject_SetItem(m, bG, FA, gK)
	a = m.M
	FB = aB2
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
	aB3 = m.G1
	aB4 = *(*int32)(unsafe.Add(a, uint32(aB3)+uint32(_consts[119])))
	ig = Fn8130(m, du, aB4, aO, bG)
	a = m.M
	if ig == 0 {
		t = gJ
		u = 254
		v = bG
		w = du
		x = aO
		goto d
	}
	aB5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ig)
	a = m.M
	Fn8133(m, gJ, ig)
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
	aB6 = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[1])))
	aB7 = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[119])))
	aB8 = m.Env.PyDict_SetItem(m, aB6, aB7, ig)
	a = m.M
	if !(FH <= aB8) {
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
	aB9 = m.G1
	aCa = *(*int32)(unsafe.Add(a, uint32(aB9)+uint32(_consts[119])))
	kH = Fn8127(m, aCa)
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
	cT = Fn8131(m, bH)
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
	e6 = Fn8132(m, cT)
	a = m.M
	if e6 == 0 {
		cC = 259
		cD = cT
		cE = bH
		goto i
	}
	FW = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[123])))
	aCb = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[37])))
	aP = Fn8129(m, e6, cT, FX, FX, aCb)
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
	aCc = m.G1
	aCd = m.Env.PyDict_SetItemString(m, aP, aCc+79956, bH)
	a = m.M
	if !(FY <= aCd) {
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
	aCe = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	aCf = m.G10
	F1 = m.G1
	F2 = *(*int32)(unsafe.Add(a, uint32(F1)+uint32(_consts[124])))
	F3 = *(*int32)(unsafe.Add(a, uint32(F1)+uint32(_consts[40])))
	if aCe != aCf {
		goto su
	}
	aCg = m.Env.PyDict_SetItem(m, aP, F3, F2)
	a = m.M
	F4 = aCg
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
	aCh = m.Env.PyObject_SetItem(m, aP, F3, F2)
	a = m.M
	F4 = aCh
	goto sv
sw:
	aCi = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	aCj = m.G10
	F6 = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(F6)+uint32(_consts[125])))
	F8 = *(*int32)(unsafe.Add(a, uint32(F6)+uint32(_consts[42])))
	if aCi != aCj {
		goto sx
	}
	aCk = m.Env.PyDict_SetItem(m, aP, F8, F7)
	a = m.M
	F9 = aCk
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
	aCl = m.Env.PyObject_SetItem(m, aP, F8, F7)
	a = m.M
	F9 = aCl
	goto sy
sz:
	aCm = m.G1
	aCn = *(*int32)(unsafe.Add(a, uint32(aCm)+uint32(_consts[123])))
	jb = Fn8130(m, e6, aCn, cT, aP)
	a = m.M
	if jb == 0 {
		fx = pK
		fy = aP
		fz = 259
		fA = cT
		fB = e6
		goto n
	}
	aCo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jb)
	a = m.M
	Ga = 0
	Gb = m.G1
	aCp = *(*int32)(unsafe.Add(a, uint32(Gb)+uint32(_consts[1])))
	aCq = *(*int32)(unsafe.Add(a, uint32(Gb)+uint32(_consts[123])))
	aCr = m.Env.PyDict_SetItem(m, aCp, aCq, jb)
	a = m.M
	if !(Ga <= aCr) {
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
	aCs = m.G1
	aCt = *(*int32)(unsafe.Add(a, uint32(aCs)+uint32(_consts[119])))
	kI = Fn8127(m, aCt)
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
	cU = Fn8131(m, aQ)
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
	e7 = Fn8132(m, cU)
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
	aCu = *(*int32)(unsafe.Add(a, uint32(Gr)+uint32(_consts[37])))
	aR = Fn8129(m, e7, cU, Gs, Gs, aCu)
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
	aCv = m.G1
	aCw = m.Env.PyDict_SetItemString(m, aR, aCv+79956, aQ)
	a = m.M
	if !(Gt <= aCw) {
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
	aCx = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aCy = m.G10
	Gw = m.G1
	Gx = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[127])))
	Gy = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[40])))
	if aCx != aCy {
		goto sC
	}
	aCz = m.Env.PyDict_SetItem(m, aR, Gy, Gx)
	a = m.M
	Gz = aCz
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
	aCA = m.Env.PyObject_SetItem(m, aR, Gy, Gx)
	a = m.M
	Gz = aCA
	goto sD
sE:
	aCB = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aCC = m.G10
	GB = m.G1
	GC = *(*int32)(unsafe.Add(a, uint32(GB)+uint32(_consts[128])))
	GD = *(*int32)(unsafe.Add(a, uint32(GB)+uint32(_consts[42])))
	if aCB != aCC {
		goto sF
	}
	aCD = m.Env.PyDict_SetItem(m, aR, GD, GC)
	a = m.M
	GE = aCD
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
	aCE = m.Env.PyObject_SetItem(m, aR, GD, GC)
	a = m.M
	GE = aCE
	goto sG
sH:
	aCF = m.G1
	aCG = *(*int32)(unsafe.Add(a, uint32(aCF)+uint32(_consts[126])))
	jc = Fn8130(m, e7, aCG, cU, aR)
	a = m.M
	if jc == 0 {
		cF = cU
		cG = 264
		cH = e7
		cI = aR
		cJ = pM
		goto h
	}
	aCH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jc)
	a = m.M
	GF = 0
	GG = m.G1
	aCI = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[1])))
	aCJ = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[126])))
	aCK = m.Env.PyDict_SetItem(m, aCI, aCJ, jc)
	a = m.M
	if !(GF <= aCK) {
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
	aCL = m.G1
	aCM = *(*int32)(unsafe.Add(a, uint32(aCL)+uint32(_consts[119])))
	kJ = Fn8127(m, aCM)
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
	cV = Fn8131(m, bI)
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
	e8 = Fn8132(m, cV)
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
	aCN = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[37])))
	aS = Fn8129(m, e8, cV, GX, GX, aCN)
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
	aCO = m.G1
	aCP = m.Env.PyDict_SetItemString(m, aS, aCO+79956, bI)
	a = m.M
	if !(GY <= aCP) {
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
	aCQ = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aCR = m.G10
	G4 = m.G1
	G9 = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[130])))
	Ha = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[40])))
	if aCQ != aCR {
		goto sK
	}
	aCS = m.Env.PyDict_SetItem(m, aS, Ha, G9)
	a = m.M
	Hb = aCS
sL:
	Hc = 0
	if Hc <= Hb {
		goto sM
	}
	me = Hc
	mf = e8
	mg = 270
	mh = cV
	mi = aS
	goto y
sK:
	aCT = m.Env.PyObject_SetItem(m, aS, Ha, G9)
	a = m.M
	Hb = aCT
	goto sL
sM:
	aCU = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aCV = m.G10
	Hd = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[131])))
	Hf = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[42])))
	if aCU != aCV {
		goto sN
	}
	aCW = m.Env.PyDict_SetItem(m, aS, Hf, He)
	a = m.M
	Hg = aCW
sO:
	pN = 0
	if pN <= Hg {
		goto sP
	}
	me = pN
	mf = e8
	mg = 271
	mh = cV
	mi = aS
	goto y
sN:
	aCX = m.Env.PyObject_SetItem(m, aS, Hf, He)
	a = m.M
	Hg = aCX
	goto sO
sP:
	aCY = m.G1
	aCZ = *(*int32)(unsafe.Add(a, uint32(aCY)+uint32(_consts[129])))
	jd = Fn8130(m, e8, aCZ, cV, aS)
	a = m.M
	if jd == 0 {
		lX = pN
		lY = e8
		lZ = od
		l1 = cV
		l2 = aS
		goto B
	}
	aC0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jd)
	a = m.M
	Hh = 0
	Hi = m.G1
	aC1 = *(*int32)(unsafe.Add(a, uint32(Hi)+uint32(_consts[1])))
	aC2 = *(*int32)(unsafe.Add(a, uint32(Hi)+uint32(_consts[129])))
	aC3 = m.Env.PyDict_SetItem(m, aC1, aC2, jd)
	a = m.M
	if !(Hh <= aC3) {
		j = 0
		k = Hh
		i = e8
		l = od
		n = jd
		o = cV
		p = aS
		goto b
	}
	Hj = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < Hj {
		goto fb
	}
	Hk = Hj + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = Hk
	if Hk != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
fb:
	Hl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Hl {
		goto fc
	}
	Hm = Hl + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = Hm
	if Hm != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
fc:
	Hn = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < Hn {
		goto fd
	}
	Ho = Hn + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = Ho
	if Ho != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
fd:
	Hp = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < Hp {
		goto fe
	}
	Hq = Hp + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = Hq
	if Hq != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
fe:
	aC4 = m.G1
	aC5 = *(*int32)(unsafe.Add(a, uint32(aC4)+uint32(_consts[55])))
	kK = Fn8127(m, aC5)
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
	Hr = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < Hr {
		goto ff
	}
	Hs = Hr + -1
	*(*int32)(unsafe.Add(a, uint32(kK))) = Hs
	if Hs != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, kK)
	a = m.M
ff:
	Ht = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < Ht {
		goto sQ
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Ht + 1
sQ:
	oe = 274
	dv = Fn8131(m, bJ)
	a = m.M
	if dv == 0 {
		oC = bJ
		sq = oe
		goto ab
	}
	Hu = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < Hu {
		goto fg
	}
	Hv = Hu + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Hv
	if Hv != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
fg:
	pO = 0
	fN = Fn8132(m, dv)
	a = m.M
	if fN == pO {
		sm = pO
		sn = bJ
		so = oe
		sp = dv
		goto ac
	}
	Hw = m.G1
	Hx = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[132])))
	aC6 = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[37])))
	ek = Fn8129(m, fN, dv, Hx, Hx, aC6)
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
	Hy = 0
	aC7 = m.G1
	aC8 = m.Env.PyDict_SetItemString(m, ek, aC7+79956, bJ)
	a = m.M
	if !(Hy <= aC8) {
		j = 0
		k = Hy
		i = bJ
		l = oe
		n = ek
		o = fN
		p = dv
		goto b
	}
sR:
	Hz = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < Hz {
		goto fh
	}
	HA = Hz + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = HA
	if HA != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
fh:
	aC9 = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	aDa = m.G10
	HB = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[133])))
	HD = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[42])))
	if aC9 != aDa {
		goto sS
	}
	aDb = m.Env.PyDict_SetItem(m, ek, HD, HC)
	a = m.M
	HE = aDb
sT:
	pP = 0
	if pP <= HE {
		goto sU
	}
	t = pP
	u = 275
	v = ek
	w = fN
	x = dv
	goto d
sS:
	aDc = m.Env.PyObject_SetItem(m, ek, HD, HC)
	a = m.M
	HE = aDc
	goto sT
sU:
	aDd = m.G1
	aDe = *(*int32)(unsafe.Add(a, uint32(aDd)+uint32(_consts[132])))
	je = Fn8130(m, fN, aDe, dv, ek)
	a = m.M
	if je == 0 {
		t = pP
		u = 274
		v = ek
		w = fN
		x = dv
		goto d
	}
	aDf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, je)
	a = m.M
	HF = 0
	HG = m.G1
	aDg = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[1])))
	aDh = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[132])))
	aDi = m.Env.PyDict_SetItem(m, aDg, aDh, je)
	a = m.M
	if !(HF <= aDi) {
		j = HF
		k = 0
		i = je
		l = 274
		n = ek
		o = fN
		p = dv
		goto b
	}
	HH = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < HH {
		goto fi
	}
	HI = HH + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = HI
	if HI != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
fi:
	HJ = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < HJ {
		goto fj
	}
	HK = HJ + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = HK
	if HK != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
fj:
	HL = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < HL {
		goto fk
	}
	HM = HL + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = HM
	if HM != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
fk:
	HN = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < HN {
		goto fl
	}
	HO = HN + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = HO
	if HO != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
fl:
	aDj = m.G1
	aDk = *(*int32)(unsafe.Add(a, uint32(aDj)+uint32(_consts[55])))
	kL = Fn8127(m, aDk)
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
	HP = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < HP {
		goto fm
	}
	HQ = HP + -1
	*(*int32)(unsafe.Add(a, uint32(kL))) = HQ
	if HQ != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, kL)
	a = m.M
fm:
	HR = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < HR {
		goto sV
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = HR + 1
sV:
	dw = Fn8131(m, bK)
	a = m.M
	if dw == 0 {
		iF = 278
		h2 = bK
		goto s
	}
	HS = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < HS {
		goto fn
	}
	HT = HS + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = HT
	if HT != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
fn:
	fO = Fn8132(m, dw)
	a = m.M
	if fO == 0 {
		cC = 278
		cD = dw
		cE = bK
		goto i
	}
	HU = m.G1
	HV = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[134])))
	aDl = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[37])))
	el = Fn8129(m, fO, dw, HV, HV, aDl)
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
	HW = 0
	aDm = m.G1
	aDn = m.Env.PyDict_SetItemString(m, el, aDm+79956, bK)
	a = m.M
	if !(HW <= aDn) {
		j = HW
		k = 0
		i = el
		l = 278
		n = dw
		o = bK
		p = fO
		goto b
	}
sW:
	HX = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < HX {
		goto fo
	}
	HY = HX + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = HY
	if HY != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
fo:
	aDo = *(*int32)(unsafe.Add(a, uint32(el)+4))
	aDp = m.G10
	HZ = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[135])))
	H1 = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[42])))
	if aDo != aDp {
		goto sX
	}
	aDq = m.Env.PyDict_SetItem(m, el, H1, H0)
	a = m.M
	H2 = aDq
sY:
	pQ = 0
	if pQ <= H2 {
		goto sZ
	}
	fx = pQ
	fy = el
	fz = 279
	fA = dw
	fB = fO
	goto n
sX:
	aDr = m.Env.PyObject_SetItem(m, el, H1, H0)
	a = m.M
	H2 = aDr
	goto sY
sZ:
	aDs = m.G1
	aDt = *(*int32)(unsafe.Add(a, uint32(aDs)+uint32(_consts[134])))
	jf = Fn8130(m, fO, aDt, dw, el)
	a = m.M
	if jf == 0 {
		fx = pQ
		fy = el
		fz = 278
		fA = dw
		fB = fO
		goto n
	}
	aDu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jf)
	a = m.M
	H3 = 0
	H4 = m.G1
	aDv = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[1])))
	aDw = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[134])))
	aDx = m.Env.PyDict_SetItem(m, aDv, aDw, jf)
	a = m.M
	if !(H3 <= aDx) {
		j = 0
		k = H3
		i = el
		l = 278
		n = dw
		o = jf
		p = fO
		goto b
	}
	H5 = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < H5 {
		goto fp
	}
	H6 = H5 + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = H6
	if H6 != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
fp:
	H7 = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < H7 {
		goto fq
	}
	H8 = H7 + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = H8
	if H8 != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
fq:
	H9 = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < H9 {
		goto fr
	}
	Ia = H9 + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = Ia
	if Ia != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
fr:
	Ib = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < Ib {
		goto fs
	}
	Ic = Ib + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = Ic
	if Ic != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
fs:
	aDy = m.G1
	aDz = *(*int32)(unsafe.Add(a, uint32(aDy)+uint32(_consts[55])))
	kM = Fn8127(m, aDz)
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
	Id = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < Id {
		goto ft
	}
	Ie = Id + -1
	*(*int32)(unsafe.Add(a, uint32(kM))) = Ie
	if Ie != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, kM)
	a = m.M
ft:
	If = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < If {
		goto s0
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = If + 1
s0:
	dx = Fn8131(m, aT)
	a = m.M
	if dx == 0 {
		Ig = 0
		t = Ig
		u = 282
		v = aT
		w = Ig
		x = aT
		goto d
	}
	Ih = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Ih {
		goto fu
	}
	Ii = Ih + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = Ii
	if Ii != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
fu:
	Ij = 0
	fP = Fn8132(m, dx)
	a = m.M
	if fP == 0 {
		gv = 0
		gw = Ij
		gx = dx
		gy = 282
		gz = aT
		goto o
	}
	Ik = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[136])))
	aDA = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[37])))
	em = Fn8129(m, fP, dx, Il, Il, aDA)
	a = m.M
	if em == 0 {
		d0 = Ij
		d1 = dx
		d2 = 282
		d3 = fP
		d4 = aT
		goto l
	}
	if dx == aT {
		goto s1
	}
	Im = 0
	aDB = m.G1
	aDC = m.Env.PyDict_SetItemString(m, em, aDB+79956, aT)
	a = m.M
	if !(Im <= aDC) {
		j = 0
		k = Im
		i = dx
		l = 282
		n = fP
		o = em
		p = aT
		goto b
	}
s1:
	In = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < In {
		goto fv
	}
	Io = In + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = Io
	if Io != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
fv:
	aDD = *(*int32)(unsafe.Add(a, uint32(em)+4))
	aDE = m.G10
	Ip = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[137])))
	Ir = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[42])))
	if aDD != aDE {
		goto s2
	}
	aDF = m.Env.PyDict_SetItem(m, em, Ir, Iq)
	a = m.M
	Is = aDF
s3:
	pS = 0
	if pS <= Is {
		goto s4
	}
	cF = dx
	cG = 283
	cH = fP
	cI = em
	cJ = pS
	goto h
s2:
	aDG = m.Env.PyObject_SetItem(m, em, Ir, Iq)
	a = m.M
	Is = aDG
	goto s3
s4:
	aDH = m.G1
	aDI = *(*int32)(unsafe.Add(a, uint32(aDH)+uint32(_consts[136])))
	jg = Fn8130(m, fP, aDI, dx, em)
	a = m.M
	if jg == 0 {
		cF = dx
		cG = 282
		cH = fP
		cI = em
		cJ = pS
		goto h
	}
	aDJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jg)
	a = m.M
	It = 0
	Iu = m.G1
	aDK = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[1])))
	aDL = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[136])))
	aDM = m.Env.PyDict_SetItem(m, aDK, aDL, jg)
	a = m.M
	if !(It <= aDM) {
		j = 0
		k = It
		i = dx
		l = 282
		n = fP
		o = em
		p = jg
		goto b
	}
	Iv = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < Iv {
		goto fw
	}
	Iw = Iv + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = Iw
	if Iw != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
fw:
	Ix = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < Ix {
		goto fx
	}
	Iy = Ix + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = Iy
	if Iy != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
fx:
	Iz = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < Iz {
		goto fy
	}
	IA = Iz + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = IA
	if IA != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
fy:
	IB = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < IB {
		goto fz
	}
	IC = IB + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = IC
	if IC != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
fz:
	aDN = m.G1
	aDO = *(*int32)(unsafe.Add(a, uint32(aDN)+uint32(_consts[55])))
	kN = Fn8127(m, aDO)
	a = m.M
	if kN == 0 {
		r = 1
		q = b
		s = 286
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kN
	ID = 0
	bL = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bL == 0 {
		j2 = ID
		j3 = kN
		j4 = 286
		goto w
	}
	IE = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < IE {
		goto fA
	}
	IF = IE + -1
	*(*int32)(unsafe.Add(a, uint32(kN))) = IF
	if IF != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, kN)
	a = m.M
fA:
	IG = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < IG {
		goto s5
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = IG + 1
s5:
	dy = Fn8131(m, bL)
	a = m.M
	if dy == 0 {
		sr = ID
		ss = 286
		oD = bL
		goto aa
	}
	IH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < IH {
		goto fB
	}
	II = IH + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = II
	if II != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
fB:
	fQ = Fn8132(m, dy)
	a = m.M
	if fQ == 0 {
		IJ = 0
		t = IJ
		u = 286
		v = bL
		w = dy
		x = IJ
		goto d
	}
	of = 286
	IK = m.G1
	IL = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[138])))
	aDP = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[37])))
	en = Fn8129(m, fQ, dy, IL, IL, aDP)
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
	IM = 0
	aDQ = m.G1
	aDR = m.Env.PyDict_SetItemString(m, en, aDQ+79956, bL)
	a = m.M
	if !(IM <= aDR) {
		j = 0
		k = IM
		i = fQ
		l = of
		n = bL
		o = dy
		p = en
		goto b
	}
s6:
	IN = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < IN {
		goto fC
	}
	IO = IN + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = IO
	if IO != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
fC:
	aDS = *(*int32)(unsafe.Add(a, uint32(en)+4))
	aDT = m.G10
	IP = m.G1
	IQ = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[139])))
	IR = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[42])))
	if aDS != aDT {
		goto s7
	}
	aDU = m.Env.PyDict_SetItem(m, en, IR, IQ)
	a = m.M
	IS = aDU
s8:
	pT = 0
	if pT <= IS {
		goto s9
	}
	me = pT
	mf = fQ
	mg = 287
	mh = dy
	mi = en
	goto y
s7:
	aDV = m.Env.PyObject_SetItem(m, en, IR, IQ)
	a = m.M
	IS = aDV
	goto s8
s9:
	aDW = m.G1
	aDX = *(*int32)(unsafe.Add(a, uint32(aDW)+uint32(_consts[138])))
	jh = Fn8130(m, fQ, aDX, dy, en)
	a = m.M
	if jh == 0 {
		lX = pT
		lY = fQ
		lZ = of
		l1 = dy
		l2 = en
		goto B
	}
	aDY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jh)
	a = m.M
	IT = 0
	IU = m.G1
	aDZ = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[1])))
	aD0 = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[138])))
	aD1 = m.Env.PyDict_SetItem(m, aDZ, aD0, jh)
	a = m.M
	if !(IT <= aD1) {
		j = 0
		k = IT
		i = fQ
		l = of
		n = jh
		o = dy
		p = en
		goto b
	}
	IV = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < IV {
		goto fD
	}
	IW = IV + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = IW
	if IW != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
fD:
	IX = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < IX {
		goto fE
	}
	IY = IX + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = IY
	if IY != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
fE:
	IZ = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < IZ {
		goto fF
	}
	I0 = IZ + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = I0
	if I0 != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
fF:
	I1 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < I1 {
		goto fG
	}
	I2 = I1 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = I2
	if I2 != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
fG:
	aD2 = m.G1
	aD3 = *(*int32)(unsafe.Add(a, uint32(aD2)+uint32(_consts[55])))
	kO = Fn8127(m, aD3)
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
	I3 = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < I3 {
		goto fH
	}
	I4 = I3 + -1
	*(*int32)(unsafe.Add(a, uint32(kO))) = I4
	if I4 != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, kO)
	a = m.M
fH:
	I5 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < I5 {
		goto ta
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = I5 + 1
ta:
	og = 290
	dz = Fn8131(m, bM)
	a = m.M
	if dz == 0 {
		oC = bM
		sq = og
		goto ab
	}
	I6 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < I6 {
		goto fI
	}
	I7 = I6 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = I7
	if I7 != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
fI:
	pU = 0
	fR = Fn8132(m, dz)
	a = m.M
	if fR == pU {
		sm = pU
		sn = bM
		so = og
		sp = dz
		goto ac
	}
	I8 = m.G1
	I9 = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[140])))
	aD4 = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[37])))
	eo = Fn8129(m, fR, dz, I9, I9, aD4)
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
	Ja = 0
	aD5 = m.G1
	aD6 = m.Env.PyDict_SetItemString(m, eo, aD5+79956, bM)
	a = m.M
	if !(Ja <= aD6) {
		j = 0
		k = Ja
		i = bM
		l = og
		n = eo
		o = fR
		p = dz
		goto b
	}
tb:
	Jb = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < Jb {
		goto fJ
	}
	Jc = Jb + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = Jc
	if Jc != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
fJ:
	aD7 = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	aD8 = m.G10
	Jd = m.G1
	Je = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[141])))
	Jf = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[42])))
	if aD7 != aD8 {
		goto tc
	}
	aD9 = m.Env.PyDict_SetItem(m, eo, Jf, Je)
	a = m.M
	Jg = aD9
td:
	pV = 0
	if pV <= Jg {
		goto te
	}
	t = pV
	u = 291
	v = eo
	w = fR
	x = dz
	goto d
tc:
	aEa = m.Env.PyObject_SetItem(m, eo, Jf, Je)
	a = m.M
	Jg = aEa
	goto td
te:
	aEb = m.G1
	aEc = *(*int32)(unsafe.Add(a, uint32(aEb)+uint32(_consts[140])))
	ji = Fn8130(m, fR, aEc, dz, eo)
	a = m.M
	if ji == 0 {
		t = pV
		u = 290
		v = eo
		w = fR
		x = dz
		goto d
	}
	aEd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ji)
	a = m.M
	Jh = 0
	Ji = m.G1
	aEe = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[1])))
	aEf = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[140])))
	aEg = m.Env.PyDict_SetItem(m, aEe, aEf, ji)
	a = m.M
	if !(Jh <= aEg) {
		j = Jh
		k = 0
		i = ji
		l = 290
		n = eo
		o = fR
		p = dz
		goto b
	}
	Jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < Jj {
		goto fK
	}
	Jk = Jj + -1
	*(*int32)(unsafe.Add(a, uint32(ji))) = Jk
	if Jk != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, ji)
	a = m.M
fK:
	Jl = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < Jl {
		goto fL
	}
	Jm = Jl + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = Jm
	if Jm != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
fL:
	Jn = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < Jn {
		goto fM
	}
	Jo = Jn + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = Jo
	if Jo != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
fM:
	Jp = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < Jp {
		goto fN
	}
	Jq = Jp + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = Jq
	if Jq != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
fN:
	aEh = m.G1
	aEi = *(*int32)(unsafe.Add(a, uint32(aEh)+uint32(_consts[55])))
	kP = Fn8127(m, aEi)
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
	Jr = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < Jr {
		goto fO
	}
	Js = Jr + -1
	*(*int32)(unsafe.Add(a, uint32(kP))) = Js
	if Js != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, kP)
	a = m.M
fO:
	Jt = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < Jt {
		goto tf
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = Jt + 1
tf:
	dA = Fn8131(m, bN)
	a = m.M
	if dA == 0 {
		iF = 294
		h2 = bN
		goto s
	}
	Ju = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < Ju {
		goto fP
	}
	Jv = Ju + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = Jv
	if Jv != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
fP:
	fS = Fn8132(m, dA)
	a = m.M
	if fS == 0 {
		cC = 294
		cD = dA
		cE = bN
		goto i
	}
	Jw = m.G1
	Jx = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[142])))
	aEj = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[37])))
	ep = Fn8129(m, fS, dA, Jx, Jx, aEj)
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
	Jy = 0
	aEk = m.G1
	aEl = m.Env.PyDict_SetItemString(m, ep, aEk+79956, bN)
	a = m.M
	if !(Jy <= aEl) {
		j = Jy
		k = 0
		i = ep
		l = 294
		n = dA
		o = bN
		p = fS
		goto b
	}
tg:
	Jz = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < Jz {
		goto fQ
	}
	JA = Jz + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = JA
	if JA != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
fQ:
	aEm = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	aEn = m.G10
	JB = m.G1
	JC = *(*int32)(unsafe.Add(a, uint32(JB)+uint32(_consts[143])))
	JD = *(*int32)(unsafe.Add(a, uint32(JB)+uint32(_consts[42])))
	if aEm != aEn {
		goto th
	}
	aEo = m.Env.PyDict_SetItem(m, ep, JD, JC)
	a = m.M
	JE = aEo
ti:
	pW = 0
	if pW <= JE {
		goto tj
	}
	fx = pW
	fy = ep
	fz = 295
	fA = dA
	fB = fS
	goto n
th:
	aEp = m.Env.PyObject_SetItem(m, ep, JD, JC)
	a = m.M
	JE = aEp
	goto ti
tj:
	aEq = m.G1
	aEr = *(*int32)(unsafe.Add(a, uint32(aEq)+uint32(_consts[142])))
	jj = Fn8130(m, fS, aEr, dA, ep)
	a = m.M
	if jj == 0 {
		fx = pW
		fy = ep
		fz = 294
		fA = dA
		fB = fS
		goto n
	}
	aEs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jj)
	a = m.M
	JF = 0
	JG = m.G1
	aEt = *(*int32)(unsafe.Add(a, uint32(JG)+uint32(_consts[1])))
	aEu = *(*int32)(unsafe.Add(a, uint32(JG)+uint32(_consts[142])))
	aEv = m.Env.PyDict_SetItem(m, aEt, aEu, jj)
	a = m.M
	if !(JF <= aEv) {
		j = 0
		k = JF
		i = ep
		l = 294
		n = dA
		o = jj
		p = fS
		goto b
	}
	JH = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < JH {
		goto fR
	}
	JI = JH + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = JI
	if JI != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
fR:
	JJ = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < JJ {
		goto fS
	}
	JK = JJ + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = JK
	if JK != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
fS:
	JL = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < JL {
		goto fT
	}
	JM = JL + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = JM
	if JM != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
fT:
	JN = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < JN {
		goto fU
	}
	JO = JN + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = JO
	if JO != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
fU:
	aEw = m.G1
	aEx = *(*int32)(unsafe.Add(a, uint32(aEw)+uint32(_consts[55])))
	kQ = Fn8127(m, aEx)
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
	JP = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < JP {
		goto fV
	}
	JQ = JP + -1
	*(*int32)(unsafe.Add(a, uint32(kQ))) = JQ
	if JQ != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, kQ)
	a = m.M
fV:
	JR = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < JR {
		goto tk
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = JR + 1
tk:
	dB = Fn8131(m, aU)
	a = m.M
	if dB == 0 {
		JS = 0
		t = JS
		u = 298
		v = aU
		w = JS
		x = aU
		goto d
	}
	JT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < JT {
		goto fW
	}
	JU = JT + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = JU
	if JU != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
fW:
	JV = 0
	fT = Fn8132(m, dB)
	a = m.M
	if fT == 0 {
		gv = 0
		gw = JV
		gx = dB
		gy = 298
		gz = aU
		goto o
	}
	JW = m.G1
	JX = *(*int32)(unsafe.Add(a, uint32(JW)+uint32(_consts[144])))
	aEy = *(*int32)(unsafe.Add(a, uint32(JW)+uint32(_consts[37])))
	eq = Fn8129(m, fT, dB, JX, JX, aEy)
	a = m.M
	if eq == 0 {
		d0 = JV
		d1 = dB
		d2 = 298
		d3 = fT
		d4 = aU
		goto l
	}
	if dB == aU {
		goto tl
	}
	JY = 0
	aEz = m.G1
	aEA = m.Env.PyDict_SetItemString(m, eq, aEz+79956, aU)
	a = m.M
	if !(JY <= aEA) {
		j = 0
		k = JY
		i = dB
		l = 298
		n = fT
		o = eq
		p = aU
		goto b
	}
tl:
	JZ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < JZ {
		goto fX
	}
	J0 = JZ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = J0
	if J0 != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
fX:
	aEB = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	aEC = m.G10
	J1 = m.G1
	J2 = *(*int32)(unsafe.Add(a, uint32(J1)+uint32(_consts[145])))
	J3 = *(*int32)(unsafe.Add(a, uint32(J1)+uint32(_consts[42])))
	if aEB != aEC {
		goto tm
	}
	aED = m.Env.PyDict_SetItem(m, eq, J3, J2)
	a = m.M
	J4 = aED
tn:
	pY = 0
	if pY <= J4 {
		goto to
	}
	cF = dB
	cG = 299
	cH = fT
	cI = eq
	cJ = pY
	goto h
tm:
	aEE = m.Env.PyObject_SetItem(m, eq, J3, J2)
	a = m.M
	J4 = aEE
	goto tn
to:
	aEF = m.G1
	aEG = *(*int32)(unsafe.Add(a, uint32(aEF)+uint32(_consts[144])))
	jk = Fn8130(m, fT, aEG, dB, eq)
	a = m.M
	if jk == 0 {
		cF = dB
		cG = 298
		cH = fT
		cI = eq
		cJ = pY
		goto h
	}
	aEH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jk)
	a = m.M
	J5 = 0
	J6 = m.G1
	aEI = *(*int32)(unsafe.Add(a, uint32(J6)+uint32(_consts[1])))
	aEJ = *(*int32)(unsafe.Add(a, uint32(J6)+uint32(_consts[144])))
	aEK = m.Env.PyDict_SetItem(m, aEI, aEJ, jk)
	a = m.M
	if !(J5 <= aEK) {
		j = 0
		k = J5
		i = dB
		l = 298
		n = fT
		o = eq
		p = jk
		goto b
	}
	J7 = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < J7 {
		goto fY
	}
	J8 = J7 + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = J8
	if J8 != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, jk)
	a = m.M
fY:
	J9 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < J9 {
		goto fZ
	}
	Ka = J9 + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = Ka
	if Ka != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
fZ:
	Kb = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < Kb {
		goto f0
	}
	Kc = Kb + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = Kc
	if Kc != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
f0:
	Kd = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < Kd {
		goto f1
	}
	Ke = Kd + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = Ke
	if Ke != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
f1:
	aEL = m.G1
	aEM = *(*int32)(unsafe.Add(a, uint32(aEL)+uint32(_consts[55])))
	kR = Fn8127(m, aEM)
	a = m.M
	if kR == 0 {
		r = 1
		q = b
		s = 302
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kR
	Kf = 0
	bO = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bO == 0 {
		j2 = Kf
		j3 = kR
		j4 = 302
		goto w
	}
	Kg = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < Kg {
		goto f2
	}
	Kh = Kg + -1
	*(*int32)(unsafe.Add(a, uint32(kR))) = Kh
	if Kh != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, kR)
	a = m.M
f2:
	Ki = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < Ki {
		goto tp
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = Ki + 1
tp:
	dC = Fn8131(m, bO)
	a = m.M
	if dC == 0 {
		sr = Kf
		ss = 302
		oD = bO
		goto aa
	}
	Kj = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < Kj {
		goto f3
	}
	Kk = Kj + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = Kk
	if Kk != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
f3:
	fU = Fn8132(m, dC)
	a = m.M
	if fU == 0 {
		Kl = 0
		t = Kl
		u = 302
		v = bO
		w = dC
		x = Kl
		goto d
	}
	oh = 302
	Km = m.G1
	Kn = *(*int32)(unsafe.Add(a, uint32(Km)+uint32(_consts[146])))
	aEN = *(*int32)(unsafe.Add(a, uint32(Km)+uint32(_consts[37])))
	er = Fn8129(m, fU, dC, Kn, Kn, aEN)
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
	Ko = 0
	aEO = m.G1
	aEP = m.Env.PyDict_SetItemString(m, er, aEO+79956, bO)
	a = m.M
	if !(Ko <= aEP) {
		j = 0
		k = Ko
		i = fU
		l = oh
		n = bO
		o = dC
		p = er
		goto b
	}
tq:
	Kp = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < Kp {
		goto f4
	}
	Kq = Kp + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = Kq
	if Kq != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
f4:
	aEQ = *(*int32)(unsafe.Add(a, uint32(er)+4))
	aER = m.G10
	Kr = m.G1
	Ks = *(*int32)(unsafe.Add(a, uint32(Kr)+uint32(_consts[147])))
	Kt = *(*int32)(unsafe.Add(a, uint32(Kr)+uint32(_consts[42])))
	if aEQ != aER {
		goto tr
	}
	aES = m.Env.PyDict_SetItem(m, er, Kt, Ks)
	a = m.M
	Ku = aES
ts:
	pZ = 0
	if pZ <= Ku {
		goto tt
	}
	me = pZ
	mf = fU
	mg = 303
	mh = dC
	mi = er
	goto y
tr:
	aET = m.Env.PyObject_SetItem(m, er, Kt, Ks)
	a = m.M
	Ku = aET
	goto ts
tt:
	aEU = m.G1
	aEV = *(*int32)(unsafe.Add(a, uint32(aEU)+uint32(_consts[146])))
	jl = Fn8130(m, fU, aEV, dC, er)
	a = m.M
	if jl == 0 {
		lX = pZ
		lY = fU
		lZ = oh
		l1 = dC
		l2 = er
		goto B
	}
	aEW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jl)
	a = m.M
	Kv = 0
	Kw = m.G1
	aEX = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[1])))
	aEY = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[146])))
	aEZ = m.Env.PyDict_SetItem(m, aEX, aEY, jl)
	a = m.M
	if !(Kv <= aEZ) {
		j = 0
		k = Kv
		i = fU
		l = oh
		n = jl
		o = dC
		p = er
		goto b
	}
	Kx = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < Kx {
		goto f5
	}
	Ky = Kx + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = Ky
	if Ky != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, jl)
	a = m.M
f5:
	Kz = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < Kz {
		goto f6
	}
	KA = Kz + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = KA
	if KA != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
f6:
	KB = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < KB {
		goto f7
	}
	KC = KB + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = KC
	if KC != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
f7:
	KD = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < KD {
		goto f8
	}
	KE = KD + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = KE
	if KE != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
f8:
	aE0 = m.G1
	aE1 = *(*int32)(unsafe.Add(a, uint32(aE0)+uint32(_consts[56])))
	kS = Fn8127(m, aE1)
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
	KF = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < KF {
		goto f9
	}
	KG = KF + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = KG
	if KG != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, kS)
	a = m.M
f9:
	KH = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < KH {
		goto tu
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = KH + 1
tu:
	oi = 306
	ah = Fn8131(m, bP)
	a = m.M
	if ah == 0 {
		oC = bP
		sq = oi
		goto ab
	}
	KI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < KI {
		goto ga
	}
	KJ = KI + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = KJ
	if KJ != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ga:
	p0 = 0
	bQ = Fn8132(m, ah)
	a = m.M
	if bQ == p0 {
		sm = p0
		sn = bP
		so = oi
		sp = ah
		goto ac
	}
	KK = m.G1
	KL = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[148])))
	aE2 = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[37])))
	J = Fn8129(m, bQ, ah, KL, KL, aE2)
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
	KM = 0
	aE3 = m.G1
	aE4 = m.Env.PyDict_SetItemString(m, J, aE3+79956, bP)
	a = m.M
	if !(KM <= aE4) {
		j = 0
		k = KM
		i = bP
		l = oi
		n = J
		o = bQ
		p = ah
		goto b
	}
tv:
	KN = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < KN {
		goto gb
	}
	KO = KN + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = KO
	if KO != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
gb:
	KP = 0
	e9 = m.Env.PyList_New(m, KP)
	a = m.M
	if e9 == 0 {
		t = KP
		u = 306
		v = J
		w = bQ
		x = ah
		goto d
	}
	aE5 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aE6 = m.G10
	KQ = m.G1
	KR = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[149])))
	KS = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[40])))
	if aE5 != aE6 {
		goto tw
	}
	aE7 = m.Env.PyDict_SetItem(m, J, KS, KR)
	a = m.M
	KT = aE7
tx:
	KU = 0
	if KU <= KT {
		goto ty
	}
	j = KU
	k = 0
	i = e9
	l = 307
	n = J
	o = bQ
	p = ah
	goto b
tw:
	aE8 = m.Env.PyObject_SetItem(m, J, KS, KR)
	a = m.M
	KT = aE8
	goto tx
ty:
	aE9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aFa = m.G10
	KV = m.G1
	KW = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[150])))
	KX = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[42])))
	if aE9 != aFa {
		goto tz
	}
	aFb = m.Env.PyDict_SetItem(m, J, KX, KW)
	a = m.M
	KY = aFb
tA:
	p1 = 0
	if p1 <= KY {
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
	aFc = m.Env.PyObject_SetItem(m, J, KX, KW)
	a = m.M
	KY = aFc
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
	KZ = 0
	K0 = m.G1
	aFd = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[151])))
	aFe = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[152])))
	aFf = m.Env.PyDict_SetItem(m, gL, aFd, aFe)
	a = m.M
	if aFf < KZ {
		oB = KZ
		goto M
	}
	K1 = 0
	K2 = m.G1
	aFg = *(*int32)(unsafe.Add(a, uint32(K2)+uint32(_consts[153])))
	aFh = *(*int32)(unsafe.Add(a, uint32(K2)+uint32(_consts[152])))
	aFi = m.Env.PyDict_SetItem(m, gL, aFg, aFh)
	a = m.M
	if aFi < K1 {
		oB = K1
		goto M
	}
	p2 = 0
	K3 = m.G1
	aFj = *(*int32)(unsafe.Add(a, uint32(K3)+uint32(_consts[34])))
	aFk = *(*int32)(unsafe.Add(a, uint32(K3)+uint32(_consts[44])))
	aFl = m.Env.PyDict_SetItem(m, gL, aFj, aFk)
	a = m.M
	if aFl < p2 {
		oB = p2
		goto M
	}
	mD = m.G1
	aFm = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[154])))
	aFn = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[37])))
	aFo = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[1])))
	aFp = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[155])))
	gM = Fn8128(m, mD+761856, aFm, aFn, aFo, aFp)
	a = m.M
	if gM == 0 {
		oB = p2
		goto M
	}
	aFq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gM)
	a = m.M
	aFr = m.Env.PyList_Append(m, e9, gM)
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
	aFs = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aFt = m.G10
	aFu = m.G1
	K4 = *(*int32)(unsafe.Add(a, uint32(aFu)+uint32(_consts[47])))
	if aFs != aFt {
		goto tC
	}
	aFv = m.Env.PyDict_SetItem(m, J, K4, gM)
	a = m.M
	K5 = aFv
tD:
	if 0 <= K5 {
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
	aFw = m.Env.PyObject_SetItem(m, J, K4, gM)
	a = m.M
	K5 = aFw
	goto tD
tE:
	K6 = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < K6 {
		goto gc
	}
	K7 = K6 + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = K7
	if K7 != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
gc:
	aFx = m.G1
	aFy = *(*int32)(unsafe.Add(a, uint32(aFx)+uint32(_consts[148])))
	ih = Fn8130(m, bQ, aFy, ah, J)
	a = m.M
	if ih == 0 {
		K8 = 0
		j = K8
		k = K8
		i = e9
		l = 306
		n = J
		o = bQ
		p = ah
		goto b
	}
	aFz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ih)
	a = m.M
	Fn8133(m, e9, ih)
	a = m.M
	K9 = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < K9 {
		goto gd
	}
	La = K9 + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = La
	if La != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
gd:
	Lb = 0
	Lc = m.G1
	aFA = *(*int32)(unsafe.Add(a, uint32(Lc)+uint32(_consts[1])))
	aFB = *(*int32)(unsafe.Add(a, uint32(Lc)+uint32(_consts[148])))
	aFC = m.Env.PyDict_SetItem(m, aFA, aFB, ih)
	a = m.M
	if !(Lb <= aFC) {
		c = Lb
		d = ih
		e = 306
		f = J
		g = bQ
		h = ah
		goto a
	}
	Ld = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < Ld {
		goto ge
	}
	Le = Ld + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = Le
	if Le != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
ge:
	Lf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Lf {
		goto gf
	}
	Lg = Lf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = Lg
	if Lg != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
gf:
	Lh = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Lh {
		goto gg
	}
	Li = Lh + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = Li
	if Li != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
gg:
	Lj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < Lj {
		goto gh
	}
	Lk = Lj + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = Lk
	if Lk != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
gh:
	aFD = m.G1
	aFE = *(*int32)(unsafe.Add(a, uint32(aFD)+uint32(_consts[56])))
	kT = Fn8127(m, aFE)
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
	Ll = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < Ll {
		goto gi
	}
	Lm = Ll + -1
	*(*int32)(unsafe.Add(a, uint32(kT))) = Lm
	if Lm != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
gi:
	Ln = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Ln {
		goto tF
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = Ln + 1
tF:
	ai = Fn8131(m, bR)
	a = m.M
	if ai == 0 {
		iF = 314
		h2 = bR
		goto s
	}
	Lo = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Lo {
		goto gj
	}
	Lp = Lo + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = Lp
	if Lp != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
gj:
	bS = Fn8132(m, ai)
	a = m.M
	if bS == 0 {
		cC = 314
		cD = ai
		cE = bR
		goto i
	}
	Lq = m.G1
	Lr = *(*int32)(unsafe.Add(a, uint32(Lq)+uint32(_consts[156])))
	aFF = *(*int32)(unsafe.Add(a, uint32(Lq)+uint32(_consts[37])))
	K = Fn8129(m, bS, ai, Lr, Lr, aFF)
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
	Ls = 0
	aFG = m.G1
	aFH = m.Env.PyDict_SetItemString(m, K, aFG+79956, bR)
	a = m.M
	if !(Ls <= aFH) {
		c = Ls
		d = K
		e = 314
		f = ai
		g = bR
		h = bS
		goto a
	}
tG:
	Lt = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Lt {
		goto gk
	}
	Lu = Lt + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = Lu
	if Lu != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
gk:
	p3 = 314
	Lv = 0
	fa = m.Env.PyList_New(m, Lv)
	a = m.M
	if fa == Lv {
		aqp = K
		aqq = p3
		aqr = ai
		aqs = bS
		goto bW
	}
	aFI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aFJ = m.G10
	Lw = m.G1
	Lx = *(*int32)(unsafe.Add(a, uint32(Lw)+uint32(_consts[157])))
	Ly = *(*int32)(unsafe.Add(a, uint32(Lw)+uint32(_consts[40])))
	if aFI != aFJ {
		goto tH
	}
	aFK = m.Env.PyDict_SetItem(m, K, Ly, Lx)
	a = m.M
	Lz = aFK
tI:
	LA = 0
	if LA <= Lz {
		goto tJ
	}
	c = LA
	d = K
	e = 315
	f = ai
	g = fa
	h = bS
	goto a
tH:
	aFL = m.Env.PyObject_SetItem(m, K, Ly, Lx)
	a = m.M
	Lz = aFL
	goto tI
tJ:
	aFM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aFN = m.G10
	LB = m.G1
	LC = *(*int32)(unsafe.Add(a, uint32(LB)+uint32(_consts[158])))
	LD = *(*int32)(unsafe.Add(a, uint32(LB)+uint32(_consts[42])))
	if aFM != aFN {
		goto tK
	}
	aFO = m.Env.PyDict_SetItem(m, K, LD, LC)
	a = m.M
	LE = aFO
tL:
	p4 = 0
	if p4 <= LE {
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
	aFP = m.Env.PyObject_SetItem(m, K, LD, LC)
	a = m.M
	LE = aFP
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
	LF = m.G1
	aFQ = *(*int32)(unsafe.Add(a, uint32(LF)+uint32(_consts[159])))
	aFR = *(*int32)(unsafe.Add(a, uint32(LF)+uint32(_consts[152])))
	aFS = m.Env.PyDict_SetItem(m, hz, aFQ, aFR)
	a = m.M
	if aFS < 0 {
		goto ad
	}
	LG = m.G1
	aFT = *(*int32)(unsafe.Add(a, uint32(LG)+uint32(_consts[34])))
	aFU = *(*int32)(unsafe.Add(a, uint32(LG)+uint32(_consts[44])))
	aFV = m.Env.PyDict_SetItem(m, hz, aFT, aFU)
	a = m.M
	if aFV < 0 {
		goto ad
	}
	mF = m.G1
	aFW = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[160])))
	aFX = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[37])))
	aFY = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[1])))
	aFZ = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[161])))
	gN = Fn8128(m, mF+761872, aFW, aFX, aFY, aFZ)
	a = m.M
	if gN == 0 {
		goto ad
	}
	aF0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gN)
	a = m.M
	aF1 = m.Env.PyList_Append(m, fa, gN)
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
	aF2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aF3 = m.G10
	aF4 = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(aF4)+uint32(_consts[47])))
	if aF2 != aF3 {
		goto tN
	}
	aF5 = m.Env.PyDict_SetItem(m, K, LH, gN)
	a = m.M
	LI = aF5
tO:
	if 0 <= LI {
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
	aF6 = m.Env.PyObject_SetItem(m, K, LH, gN)
	a = m.M
	LI = aF6
	goto tO
tP:
	LJ = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < LJ {
		goto gl
	}
	LK = LJ + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = LK
	if LK != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
gl:
	aF7 = m.G1
	aF8 = *(*int32)(unsafe.Add(a, uint32(aF7)+uint32(_consts[156])))
	ii = Fn8130(m, bS, aF8, ai, K)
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
	aF9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ii)
	a = m.M
	Fn8133(m, fa, ii)
	a = m.M
	LL = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < LL {
		goto gm
	}
	LM = LL + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = LM
	if LM != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
gm:
	LN = m.G1
	aGa = *(*int32)(unsafe.Add(a, uint32(LN)+uint32(_consts[1])))
	aGb = *(*int32)(unsafe.Add(a, uint32(LN)+uint32(_consts[156])))
	aGc = m.Env.PyDict_SetItem(m, aGa, aGb, ii)
	a = m.M
	if !(0 <= aGc) {
		c = ii
		d = K
		e = p3
		f = ai
		g = 0
		h = bS
		goto a
	}
	LO = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < LO {
		goto gn
	}
	LP = LO + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = LP
	if LP != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
gn:
	LQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < LQ {
		goto gp
	}
	LR = LQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = LR
	if LR != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
gp:
	LS = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < LS {
		goto gq
	}
	LT = LS + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = LT
	if LT != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
gq:
	LU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < LU {
		goto gr
	}
	LV = LU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = LV
	if LV != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
gr:
	aGd = m.G1
	aGe = *(*int32)(unsafe.Add(a, uint32(aGd)+uint32(_consts[56])))
	kU = Fn8127(m, aGe)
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
	LW = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < LW {
		goto gs
	}
	LX = LW + -1
	*(*int32)(unsafe.Add(a, uint32(kU))) = LX
	if LX != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, kU)
	a = m.M
gs:
	LY = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < LY {
		goto tQ
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = LY + 1
tQ:
	ap = Fn8131(m, bT)
	a = m.M
	if ap == 0 {
		LZ = 0
		t = LZ
		u = 322
		v = bT
		w = LZ
		x = bT
		goto d
	}
	L0 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < L0 {
		goto gt
	}
	L3 = L0 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = L3
	if L3 != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
gt:
	oj = 322
	bU = Fn8132(m, ap)
	a = m.M
	if bU != 0 {
		goto tR
	}
	Ma = 0
tS:
	Mb = 0
	c = Mb
	d = ap
	e = oj
	f = Ma
	g = Mb
	h = bT
	goto a
tT:
	if ap == bT {
		goto gu
	}
	aGg = m.G1
	aGh = m.Env.PyDict_SetItemString(m, L, aGg+79956, bT)
	a = m.M
	if 0 <= aGh {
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
	L5 = m.G1
	L7 = *(*int32)(unsafe.Add(a, uint32(L5)+uint32(_consts[162])))
	aGf = *(*int32)(unsafe.Add(a, uint32(L5)+uint32(_consts[37])))
	L = Fn8129(m, bU, ap, L7, L7, aGf)
	a = m.M
	if L != 0 {
		goto tT
	}
	Ma = bU
	goto tS
gu:
	Mc = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < Mc {
		goto gv
	}
	Md = Mc + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = Md
	if Md != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
gv:
	Me = 0
	fb = m.Env.PyList_New(m, Me)
	a = m.M
	if fb == Me {
		aqF = L
		aqG = ap
		aqH = oj
		aqI = bU
		goto bQ
	}
	aGi = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aGj = m.G10
	Mf = m.G1
	Mg = *(*int32)(unsafe.Add(a, uint32(Mf)+uint32(_consts[163])))
	Mh = *(*int32)(unsafe.Add(a, uint32(Mf)+uint32(_consts[40])))
	if aGi != aGj {
		goto tU
	}
	aGk = m.Env.PyDict_SetItem(m, L, Mh, Mg)
	a = m.M
	Mi = aGk
tV:
	Mj = 0
	if Mj <= Mi {
		goto tW
	}
	c = L
	d = ap
	e = 323
	f = bU
	g = Mj
	h = fb
	goto a
tU:
	aGl = m.Env.PyObject_SetItem(m, L, Mh, Mg)
	a = m.M
	Mi = aGl
	goto tV
tW:
	aGm = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aGn = m.G10
	Mk = m.G1
	Ml = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[164])))
	Mm = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[42])))
	if aGm != aGn {
		goto tX
	}
	aGo = m.Env.PyDict_SetItem(m, L, Mm, Ml)
	a = m.M
	Mn = aGo
tY:
	p6 = 0
	if p6 <= Mn {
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
	aGp = m.Env.PyObject_SetItem(m, L, Mm, Ml)
	a = m.M
	Mn = aGp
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
	Mo = m.G1
	aGq = *(*int32)(unsafe.Add(a, uint32(Mo)+uint32(_consts[159])))
	aGr = *(*int32)(unsafe.Add(a, uint32(Mo)+uint32(_consts[152])))
	aGs = m.Env.PyDict_SetItem(m, hA, aGq, aGr)
	a = m.M
	if aGs < 0 {
		goto ae
	}
	Mp = m.G1
	aGt = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[34])))
	aGu = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[44])))
	aGv = m.Env.PyDict_SetItem(m, hA, aGt, aGu)
	a = m.M
	if aGv < 0 {
		goto ae
	}
	mH = m.G1
	aGw = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[165])))
	aGx = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[37])))
	aGy = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[1])))
	aGz = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[166])))
	gO = Fn8128(m, mH+761888, aGw, aGx, aGy, aGz)
	a = m.M
	if gO == 0 {
		goto ae
	}
	aGA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gO)
	a = m.M
	aGB = m.Env.PyList_Append(m, fb, gO)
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
	aGC = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aGD = m.G10
	aGE = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(aGE)+uint32(_consts[47])))
	if aGC != aGD {
		goto t0
	}
	aGF = m.Env.PyDict_SetItem(m, L, Mq, gO)
	a = m.M
	Mr = aGF
t1:
	Ms = 0
	if Ms <= Mr {
		goto t2
	}
	j = L
	k = ap
	i = gO
	l = 326
	n = bU
	o = Ms
	p = fb
	goto b
t0:
	aGG = m.Env.PyObject_SetItem(m, L, Mq, gO)
	a = m.M
	Mr = aGG
	goto t1
t2:
	Mt = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < Mt {
		goto gw
	}
	Mu = Mt + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = Mu
	if Mu != 0 {
		goto gw
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
gw:
	aGH = m.G1
	aGI = *(*int32)(unsafe.Add(a, uint32(aGH)+uint32(_consts[162])))
	ij = Fn8130(m, bU, aGI, ap, L)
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
	aGJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ij)
	a = m.M
	Fn8133(m, fb, ij)
	a = m.M
	Mv = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < Mv {
		goto gx
	}
	Mw = Mv + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = Mw
	if Mw != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
gx:
	Mx = 0
	My = m.G1
	aGK = *(*int32)(unsafe.Add(a, uint32(My)+uint32(_consts[1])))
	aGL = *(*int32)(unsafe.Add(a, uint32(My)+uint32(_consts[162])))
	aGM = m.Env.PyDict_SetItem(m, aGK, aGL, ij)
	a = m.M
	if !(Mx <= aGM) {
		j = L
		k = ap
		i = ij
		l = 322
		n = bU
		o = 0
		p = Mx
		goto b
	}
	Mz = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < Mz {
		goto gy
	}
	MA = Mz + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = MA
	if MA != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
gy:
	MB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < MB {
		goto gz
	}
	MC = MB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = MC
	if MC != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
gz:
	MD = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < MD {
		goto gA
	}
	ME = MD + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ME
	if ME != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
gA:
	MF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < MF {
		goto gB
	}
	MG = MF + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = MG
	if MG != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
gB:
	aGN = m.G1
	aGO = *(*int32)(unsafe.Add(a, uint32(aGN)+uint32(_consts[56])))
	kV = Fn8127(m, aGO)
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
	MK = kV
	ML = 0
t4:
	p7 = 0
	c = p7
	d = MK
	e = 330
	f = ML
	g = p7
	h = p7
	goto a
t5:
	MM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < MM {
		goto gC
	}
	MN = MM + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = MN
	if MN != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
gC:
	fc = Fn8132(m, cW)
	a = m.M
	if fc != 0 {
		goto t6
	}
	MO = 0
	t = cW
	u = 330
	v = aV
	w = MO
	x = MO
	goto d
t3:
	MH = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < MH {
		goto gD
	}
	MI = MH + -1
	*(*int32)(unsafe.Add(a, uint32(kV))) = MI
	if MI != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, kV)
	a = m.M
gD:
	MJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < MJ {
		goto t7
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = MJ + 1
t7:
	cW = Fn8131(m, aV)
	a = m.M
	if cW != 0 {
		goto t5
	}
	MK = aV
	ML = aV
	goto t4
t6:
	MP = m.G1
	MQ = *(*int32)(unsafe.Add(a, uint32(MP)+uint32(_consts[167])))
	aGP = *(*int32)(unsafe.Add(a, uint32(MP)+uint32(_consts[37])))
	aW = Fn8129(m, fc, cW, MQ, MQ, aGP)
	a = m.M
	if aW == 0 {
		MR = 0
		c = cW
		d = fc
		e = 330
		f = aV
		g = MR
		h = MR
		goto a
	}
	if cW == aV {
		goto t8
	}
	MS = 0
	aGQ = m.G1
	aGR = m.Env.PyDict_SetItemString(m, aW, aGQ+79956, aV)
	a = m.M
	if !(MS <= aGR) {
		j = cW
		k = fc
		i = aW
		l = 330
		n = aV
		o = 0
		p = MS
		goto b
	}
t8:
	MT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < MT {
		goto gE
	}
	MU = MT + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = MU
	if MU != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
gE:
	aGS = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aGT = m.G10
	MV = m.G1
	MW = *(*int32)(unsafe.Add(a, uint32(MV)+uint32(_consts[168])))
	MX = *(*int32)(unsafe.Add(a, uint32(MV)+uint32(_consts[40])))
	if aGS != aGT {
		goto t9
	}
	aGU = m.Env.PyDict_SetItem(m, aW, MX, MW)
	a = m.M
	MY = aGU
ua:
	MZ = 0
	if MZ <= MY {
		goto ub
	}
	gv = cW
	gw = fc
	gx = aW
	gy = 331
	gz = MZ
	goto o
t9:
	aGV = m.Env.PyObject_SetItem(m, aW, MX, MW)
	a = m.M
	MY = aGV
	goto ua
ub:
	aGW = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aGX = m.G10
	M0 = m.G1
	M1 = *(*int32)(unsafe.Add(a, uint32(M0)+uint32(_consts[169])))
	M2 = *(*int32)(unsafe.Add(a, uint32(M0)+uint32(_consts[42])))
	if aGW != aGX {
		goto uc
	}
	aGY = m.Env.PyDict_SetItem(m, aW, M2, M1)
	a = m.M
	M3 = aGY
ud:
	p8 = 0
	if p8 <= M3 {
		goto ue
	}
	gv = cW
	gw = fc
	gx = aW
	gy = 332
	gz = p8
	goto o
uc:
	aGZ = m.Env.PyObject_SetItem(m, aW, M2, M1)
	a = m.M
	M3 = aGZ
	goto ud
ue:
	aG0 = m.G1
	aG1 = *(*int32)(unsafe.Add(a, uint32(aG0)+uint32(_consts[167])))
	jm = Fn8130(m, fc, aG1, cW, aW)
	a = m.M
	if jm == 0 {
		gv = cW
		gw = fc
		gx = aW
		gy = 330
		gz = p8
		goto o
	}
	aG2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jm)
	a = m.M
	M4 = m.G1
	aG3 = *(*int32)(unsafe.Add(a, uint32(M4)+uint32(_consts[1])))
	aG4 = *(*int32)(unsafe.Add(a, uint32(M4)+uint32(_consts[167])))
	aG5 = m.Env.PyDict_SetItem(m, aG3, aG4, jm)
	a = m.M
	if !(0 <= aG5) {
		M5 = 0
		j = cW
		k = fc
		i = aW
		l = 330
		n = jm
		o = M5
		p = M5
		goto b
	}
	M6 = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < M6 {
		goto gF
	}
	M7 = M6 + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = M7
	if M7 != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
gF:
	M8 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < M8 {
		goto gG
	}
	M9 = M8 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = M9
	if M9 != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
gG:
	Na = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < Na {
		goto gH
	}
	Nb = Na + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = Nb
	if Nb != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
gH:
	Nc = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < Nc {
		goto gI
	}
	Nd = Nc + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = Nd
	if Nd != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
gI:
	aG6 = m.G1
	aG7 = *(*int32)(unsafe.Add(a, uint32(aG6)+uint32(_consts[56])))
	kW = Fn8127(m, aG7)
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
	Ne = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < Ne {
		goto gJ
	}
	Nf = Ne + -1
	*(*int32)(unsafe.Add(a, uint32(kW))) = Nf
	if Nf != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, kW)
	a = m.M
gJ:
	Ng = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < Ng {
		goto uf
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = Ng + 1
uf:
	aj = Fn8131(m, bV)
	a = m.M
	if aj == 0 {
		sk = bV
		aqa = 335
		goto b1
	}
	Nh = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < Nh {
		goto gK
	}
	Ni = Nh + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = Ni
	if Ni != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
gK:
	kX = 335
	bW = Fn8132(m, aj)
	a = m.M
	if bW == 0 {
		j2 = bV
		j3 = aj
		j4 = kX
		goto w
	}
	Nj = m.G1
	Nk = *(*int32)(unsafe.Add(a, uint32(Nj)+uint32(_consts[170])))
	aG8 = *(*int32)(unsafe.Add(a, uint32(Nj)+uint32(_consts[37])))
	N = Fn8129(m, bW, aj, Nk, Nk, aG8)
	a = m.M
	if N == 0 {
		ap5 = bW
		ap6 = bV
		ap7 = aj
		ap8 = kX
		goto b2
	}
	if aj == bV {
		goto ug
	}
	aG9 = m.G1
	aHa = m.Env.PyDict_SetItemString(m, N, aG9+79956, bV)
	a = m.M
	if aHa < 0 {
		sf = bW
		sg = bV
		sh = aj
		si = kX
		sj = N
		goto af
	}
ug:
	Nl = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < Nl {
		goto gL
	}
	Nm = Nl + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = Nm
	if Nm != 0 {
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
	aHb = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aHc = m.G10
	Nn = m.G1
	No = *(*int32)(unsafe.Add(a, uint32(Nn)+uint32(_consts[171])))
	Np = *(*int32)(unsafe.Add(a, uint32(Nn)+uint32(_consts[40])))
	if aHb != aHc {
		goto uh
	}
	aHd = m.Env.PyDict_SetItem(m, N, Np, No)
	a = m.M
	Nq = aHd
ui:
	Nr = 0
	if Nr <= Nq {
		goto uj
	}
	j = bW
	k = fd
	i = aj
	l = 336
	n = N
	o = 0
	p = Nr
	goto b
uh:
	aHe = m.Env.PyObject_SetItem(m, N, Np, No)
	a = m.M
	Nq = aHe
	goto ui
uj:
	aHf = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aHg = m.G10
	Ns = m.G1
	Nt = *(*int32)(unsafe.Add(a, uint32(Ns)+uint32(_consts[158])))
	Nu = *(*int32)(unsafe.Add(a, uint32(Ns)+uint32(_consts[42])))
	if aHf != aHg {
		goto uk
	}
	aHh = m.Env.PyDict_SetItem(m, N, Nu, Nt)
	a = m.M
	Nv = aHh
ul:
	p9 = 0
	if p9 <= Nv {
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
	aHi = m.Env.PyObject_SetItem(m, N, Nu, Nt)
	a = m.M
	Nv = aHi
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
	Nw = m.G1
	aHj = *(*int32)(unsafe.Add(a, uint32(Nw)+uint32(_consts[159])))
	aHk = *(*int32)(unsafe.Add(a, uint32(Nw)+uint32(_consts[152])))
	aHl = m.Env.PyDict_SetItem(m, hB, aHj, aHk)
	a = m.M
	if aHl < 0 {
		goto ag
	}
	Nx = m.G1
	aHm = *(*int32)(unsafe.Add(a, uint32(Nx)+uint32(_consts[34])))
	aHn = *(*int32)(unsafe.Add(a, uint32(Nx)+uint32(_consts[44])))
	aHo = m.Env.PyDict_SetItem(m, hB, aHm, aHn)
	a = m.M
	if aHo < 0 {
		goto ag
	}
	mJ = m.G1
	aHp = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[172])))
	aHq = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[37])))
	aHr = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[1])))
	aHs = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[173])))
	gP = Fn8128(m, mJ+761904, aHp, aHq, aHr, aHs)
	a = m.M
	if gP == 0 {
		goto ag
	}
	aHt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gP)
	a = m.M
	aHu = m.Env.PyList_Append(m, fd, gP)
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
	aHv = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aHw = m.G10
	aHx = m.G1
	Ny = *(*int32)(unsafe.Add(a, uint32(aHx)+uint32(_consts[47])))
	if aHv != aHw {
		goto un
	}
	aHy = m.Env.PyDict_SetItem(m, N, Ny, gP)
	a = m.M
	Nz = aHy
uo:
	if 0 <= Nz {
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
	aHz = m.Env.PyObject_SetItem(m, N, Ny, gP)
	a = m.M
	Nz = aHz
	goto uo
up:
	NA = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < NA {
		goto gM
	}
	NB = NA + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = NB
	if NB != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
gM:
	aHA = m.G1
	aHB = *(*int32)(unsafe.Add(a, uint32(aHA)+uint32(_consts[170])))
	ik = Fn8130(m, bW, aHB, aj, N)
	a = m.M
	if ik == 0 {
		NC = 0
		j = bW
		k = fd
		i = aj
		l = kX
		n = N
		o = NC
		p = NC
		goto b
	}
	aHC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ik)
	a = m.M
	Fn8133(m, fd, ik)
	a = m.M
	ND = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < ND {
		goto gN
	}
	NE = ND + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = NE
	if NE != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
gN:
	NF = 0
	NG = m.G1
	aHD = *(*int32)(unsafe.Add(a, uint32(NG)+uint32(_consts[1])))
	aHE = *(*int32)(unsafe.Add(a, uint32(NG)+uint32(_consts[170])))
	aHF = m.Env.PyDict_SetItem(m, aHD, aHE, ik)
	a = m.M
	if !(NF <= aHF) {
		j = bW
		k = NF
		i = aj
		l = kX
		n = N
		o = ik
		p = 0
		goto b
	}
	NH = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < NH {
		goto gO
	}
	NI = NH + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = NI
	if NI != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
gO:
	NJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < NJ {
		goto gP
	}
	NK = NJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = NK
	if NK != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
gP:
	NL = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < NL {
		goto gQ
	}
	NM = NL + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = NM
	if NM != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
gQ:
	NN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < NN {
		goto gR
	}
	NO = NN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = NO
	if NO != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
gR:
	aHG = m.G1
	aHH = *(*int32)(unsafe.Add(a, uint32(aHG)+uint32(_consts[56])))
	kY = Fn8127(m, aHH)
	a = m.M
	if kY == 0 {
		r = 1
		q = b
		s = 343
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kY
	NP = 0
	bX = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bX == 0 {
		j2 = NP
		j3 = kY
		j4 = 343
		goto w
	}
	NQ = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < NQ {
		goto gS
	}
	NR = NQ + -1
	*(*int32)(unsafe.Add(a, uint32(kY))) = NR
	if NR != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, kY)
	a = m.M
gS:
	NS = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < NS {
		goto uq
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = NS + 1
uq:
	ak = Fn8131(m, bX)
	a = m.M
	if ak == 0 {
		sd = bX
		ap2 = NP
		ap3 = 343
		goto b3
	}
	NT = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < NT {
		goto gT
	}
	NU = NT + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = NU
	if NU != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
gT:
	bY = Fn8132(m, ak)
	a = m.M
	if bY == 0 {
		NV = 0
		t = bX
		u = 343
		v = ak
		w = NV
		x = NV
		goto d
	}
	mL = 343
	NW = m.G1
	NX = *(*int32)(unsafe.Add(a, uint32(NW)+uint32(_consts[174])))
	aHI = *(*int32)(unsafe.Add(a, uint32(NW)+uint32(_consts[37])))
	O = Fn8129(m, bY, ak, NX, NX, aHI)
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
	NY = 0
	aHJ = m.G1
	aHK = m.Env.PyDict_SetItemString(m, O, aHJ+79956, bX)
	a = m.M
	if !(NY <= aHK) {
		j = bX
		k = NY
		i = bY
		l = mL
		n = ak
		o = O
		p = 0
		goto b
	}
ur:
	NZ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < NZ {
		goto gU
	}
	N0 = NZ + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = N0
	if N0 != 0 {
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
	aHL = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aHM = m.G10
	N1 = m.G1
	N2 = *(*int32)(unsafe.Add(a, uint32(N1)+uint32(_consts[175])))
	N3 = *(*int32)(unsafe.Add(a, uint32(N1)+uint32(_consts[40])))
	if aHL != aHM {
		goto us
	}
	aHN = m.Env.PyDict_SetItem(m, O, N3, N2)
	a = m.M
	N4 = aHN
ut:
	N5 = 0
	if N5 <= N4 {
		goto uu
	}
	j = fe
	k = N5
	i = bY
	l = 344
	n = ak
	o = O
	p = 0
	goto b
us:
	aHO = m.Env.PyObject_SetItem(m, O, N3, N2)
	a = m.M
	N4 = aHO
	goto ut
uu:
	aHP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aHQ = m.G10
	N6 = m.G1
	N7 = *(*int32)(unsafe.Add(a, uint32(N6)+uint32(_consts[164])))
	N8 = *(*int32)(unsafe.Add(a, uint32(N6)+uint32(_consts[42])))
	if aHP != aHQ {
		goto uv
	}
	aHR = m.Env.PyDict_SetItem(m, O, N8, N7)
	a = m.M
	N9 = aHR
uw:
	qb = 0
	if qb <= N9 {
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
	aHS = m.Env.PyObject_SetItem(m, O, N8, N7)
	a = m.M
	N9 = aHS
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
	Oa = m.G1
	aHT = *(*int32)(unsafe.Add(a, uint32(Oa)+uint32(_consts[159])))
	aHU = *(*int32)(unsafe.Add(a, uint32(Oa)+uint32(_consts[152])))
	aHV = m.Env.PyDict_SetItem(m, hC, aHT, aHU)
	a = m.M
	if aHV < 0 {
		goto ah
	}
	Ob = m.G1
	aHW = *(*int32)(unsafe.Add(a, uint32(Ob)+uint32(_consts[34])))
	aHX = *(*int32)(unsafe.Add(a, uint32(Ob)+uint32(_consts[44])))
	aHY = m.Env.PyDict_SetItem(m, hC, aHW, aHX)
	a = m.M
	if aHY < 0 {
		goto ah
	}
	mM = m.G1
	aHZ = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[176])))
	aH0 = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[37])))
	aH1 = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[1])))
	aH2 = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[177])))
	gQ = Fn8128(m, mM+761920, aHZ, aH0, aH1, aH2)
	a = m.M
	if gQ == 0 {
		goto ah
	}
	aH3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gQ)
	a = m.M
	aH4 = m.Env.PyList_Append(m, fe, gQ)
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
	aH5 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aH6 = m.G10
	aH7 = m.G1
	Oc = *(*int32)(unsafe.Add(a, uint32(aH7)+uint32(_consts[47])))
	if aH5 != aH6 {
		goto uy
	}
	aH8 = m.Env.PyDict_SetItem(m, O, Oc, gQ)
	a = m.M
	Od = aH8
uz:
	Oe = 0
	if Oe <= Od {
		goto uA
	}
	j = fe
	k = Oe
	i = bY
	l = 347
	n = ak
	o = O
	p = gQ
	goto b
uy:
	aH9 = m.Env.PyObject_SetItem(m, O, Oc, gQ)
	a = m.M
	Od = aH9
	goto uz
uA:
	Of = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < Of {
		goto gV
	}
	Og = Of + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = Og
	if Og != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
gV:
	aIa = m.G1
	aIb = *(*int32)(unsafe.Add(a, uint32(aIa)+uint32(_consts[174])))
	il = Fn8130(m, bY, aIb, ak, O)
	a = m.M
	if il == 0 {
		Oh = 0
		j = fe
		k = Oh
		i = bY
		l = mL
		n = ak
		o = O
		p = Oh
		goto b
	}
	aIc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, il)
	a = m.M
	Fn8133(m, fe, il)
	a = m.M
	Oi = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < Oi {
		goto gW
	}
	Oj = Oi + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = Oj
	if Oj != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
gW:
	Ok = 0
	Ol = m.G1
	aId = *(*int32)(unsafe.Add(a, uint32(Ol)+uint32(_consts[1])))
	aIe = *(*int32)(unsafe.Add(a, uint32(Ol)+uint32(_consts[174])))
	aIf = m.Env.PyDict_SetItem(m, aId, aIe, il)
	a = m.M
	if !(Ok <= aIf) {
		j = 0
		k = Ok
		i = bY
		l = mL
		n = ak
		o = O
		p = il
		goto b
	}
	Om = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < Om {
		goto gX
	}
	On = Om + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = On
	if On != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
gX:
	Oo = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < Oo {
		goto gY
	}
	Op = Oo + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = Op
	if Op != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
gY:
	Oq = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < Oq {
		goto gZ
	}
	Or = Oq + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = Or
	if Or != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
gZ:
	Os = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < Os {
		goto g0
	}
	Ot = Os + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = Ot
	if Ot != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
g0:
	aIg = m.G1
	aIh = *(*int32)(unsafe.Add(a, uint32(aIg)+uint32(_consts[56])))
	kZ = Fn8127(m, aIh)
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
		apX = 0
		apY = 351
		apZ = kZ
		goto b4
	}
	Ou = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < Ou {
		goto g1
	}
	Ov = Ou + -1
	*(*int32)(unsafe.Add(a, uint32(kZ))) = Ov
	if Ov != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, kZ)
	a = m.M
g1:
	Ow = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < Ow {
		goto uB
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = Ow + 1
uB:
	ok = 351
	aX = Fn8131(m, bZ)
	a = m.M
	if aX == 0 {
		apU = bZ
		apV = ok
		goto b5
	}
	Ox = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < Ox {
		goto g2
	}
	Oy = Ox + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = Oy
	if Oy != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
g2:
	Oz = 0
	dD = Fn8132(m, aX)
	a = m.M
	if dD == 0 {
		iA = Oz
		iB = bZ
		iC = ok
		iD = aX
		iE = 0
		goto t
	}
	OA = m.G1
	OB = *(*int32)(unsafe.Add(a, uint32(OA)+uint32(_consts[178])))
	aIi = *(*int32)(unsafe.Add(a, uint32(OA)+uint32(_consts[37])))
	T = Fn8129(m, dD, aX, OB, OB, aIi)
	a = m.M
	if T == 0 {
		ow = Oz
		ox = bZ
		oy = ok
		oz = dD
		oA = aX
		goto N
	}
	if aX == bZ {
		goto uC
	}
	OC = 0
	aIj = m.G1
	aIk = m.Env.PyDict_SetItemString(m, T, aIj+79956, bZ)
	a = m.M
	if !(OC <= aIk) {
		j = 0
		k = OC
		i = bZ
		l = ok
		n = dD
		o = aX
		p = T
		goto b
	}
uC:
	OD = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < OD {
		goto g3
	}
	OE = OD + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = OE
	if OE != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
g3:
	OF = 0
	gR = m.Env.PyList_New(m, OF)
	a = m.M
	if gR == 0 {
		t = OF
		u = 351
		v = dD
		w = aX
		x = T
		goto d
	}
	aIl = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aIm = m.G10
	OG = m.G1
	OH = *(*int32)(unsafe.Add(a, uint32(OG)+uint32(_consts[179])))
	OI = *(*int32)(unsafe.Add(a, uint32(OG)+uint32(_consts[40])))
	if aIl != aIm {
		goto uD
	}
	aIn = m.Env.PyDict_SetItem(m, T, OI, OH)
	a = m.M
	OJ = aIn
uE:
	OK = 0
	if OK <= OJ {
		goto uF
	}
	sb = OK
	sc = 352
	goto ai
uD:
	aIo = m.Env.PyObject_SetItem(m, T, OI, OH)
	a = m.M
	OJ = aIo
	goto uE
uF:
	aIp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aIq = m.G10
	OL = m.G1
	OM = *(*int32)(unsafe.Add(a, uint32(OL)+uint32(_consts[158])))
	ON = *(*int32)(unsafe.Add(a, uint32(OL)+uint32(_consts[42])))
	if aIp != aIq {
		goto uG
	}
	aIr = m.Env.PyDict_SetItem(m, T, ON, OM)
	a = m.M
	OO = aIr
uH:
	qc = 0
	if qc <= OO {
		goto uI
	}
	sb = qc
	sc = 353
	goto ai
uG:
	aIs = m.Env.PyObject_SetItem(m, T, ON, OM)
	a = m.M
	OO = aIs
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
	OP = 0
	OQ = m.G1
	aIt = *(*int32)(unsafe.Add(a, uint32(OQ)+uint32(_consts[159])))
	aIu = *(*int32)(unsafe.Add(a, uint32(OQ)+uint32(_consts[152])))
	aIv = m.Env.PyDict_SetItem(m, hD, aIt, aIu)
	a = m.M
	if aIv < OP {
		sa = OP
		goto aj
	}
	qd = 0
	OR = m.G1
	aIw = *(*int32)(unsafe.Add(a, uint32(OR)+uint32(_consts[34])))
	aIx = *(*int32)(unsafe.Add(a, uint32(OR)+uint32(_consts[44])))
	aIy = m.Env.PyDict_SetItem(m, hD, aIw, aIx)
	a = m.M
	if aIy < qd {
		sa = qd
		goto aj
	}
	mO = m.G1
	aIz = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[180])))
	aIA = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[37])))
	aIB = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[1])))
	aIC = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[181])))
	gS = Fn8128(m, mO+761936, aIz, aIA, aIB, aIC)
	a = m.M
	if gS == 0 {
		sa = qd
		goto aj
	}
	aID = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gS)
	a = m.M
	aIE = m.Env.PyList_Append(m, gR, gS)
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
	aIF = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aIG = m.G10
	aIH = m.G1
	OS = *(*int32)(unsafe.Add(a, uint32(aIH)+uint32(_consts[47])))
	if aIF != aIG {
		goto uJ
	}
	aII = m.Env.PyDict_SetItem(m, T, OS, gS)
	a = m.M
	OT = aII
uK:
	if 0 <= OT {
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
	aIJ = m.Env.PyObject_SetItem(m, T, OS, gS)
	a = m.M
	OT = aIJ
	goto uK
uL:
	OU = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < OU {
		goto g4
	}
	OV = OU + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = OV
	if OV != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
g4:
	aIK = m.G1
	aIL = *(*int32)(unsafe.Add(a, uint32(aIK)+uint32(_consts[178])))
	im = Fn8130(m, dD, aIL, aX, T)
	a = m.M
	if im == 0 {
		sb = 0
		sc = 351
		goto ai
	}
	aIM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, im)
	a = m.M
	Fn8133(m, gR, im)
	a = m.M
	OW = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < OW {
		goto g5
	}
	OX = OW + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = OX
	if OX != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
g5:
	OY = 0
	OZ = m.G1
	aIN = *(*int32)(unsafe.Add(a, uint32(OZ)+uint32(_consts[1])))
	aIO = *(*int32)(unsafe.Add(a, uint32(OZ)+uint32(_consts[178])))
	aIP = m.Env.PyDict_SetItem(m, aIN, aIO, im)
	a = m.M
	if !(OY <= aIP) {
		c = OY
		d = im
		e = 351
		f = dD
		g = aX
		h = T
		goto a
	}
	O0 = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < O0 {
		goto g6
	}
	O1 = O0 + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = O1
	if O1 != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
g6:
	O2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < O2 {
		goto g7
	}
	O3 = O2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = O3
	if O3 != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
g7:
	O4 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < O4 {
		goto g8
	}
	O5 = O4 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = O5
	if O5 != 0 {
		goto g8
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
g8:
	O6 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < O6 {
		goto g9
	}
	O7 = O6 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = O7
	if O7 != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
g9:
	aIQ = m.G1
	aIR = *(*int32)(unsafe.Add(a, uint32(aIQ)+uint32(_consts[56])))
	k0 = Fn8127(m, aIR)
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
	O8 = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < O8 {
		goto ha
	}
	O9 = O8 + -1
	*(*int32)(unsafe.Add(a, uint32(k0))) = O9
	if O9 != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, k0)
	a = m.M
ha:
	Pa = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Pa {
		goto uM
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = Pa + 1
uM:
	qe = 359
	aq = Fn8131(m, aY)
	a = m.M
	if aq == 0 {
		Pb = 0
		t = Pb
		u = qe
		v = aY
		w = aY
		x = Pb
		goto d
	}
	Pc = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Pc {
		goto hb
	}
	Pd = Pc + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = Pd
	if Pd != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
hb:
	cX = Fn8132(m, aq)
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
	Ph = 0
	aIT = m.G1
	aIU = m.Env.PyDict_SetItemString(m, R, aIT+79956, aY)
	a = m.M
	if !(Ph <= aIU) {
		c = Ph
		d = R
		e = 359
		f = aY
		g = cX
		h = aq
		goto a
	}
uN:
	Pi = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Pi {
		goto hc
	}
	Pj = Pi + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = Pj
	if Pj != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
hc:
	qi = 359
	fV = m.Env.PyList_New(m, int32(0))
	a = m.M
	if fV == 0 {
		Pk = 0
		c = Pk
		d = R
		e = qi
		f = Pk
		g = cX
		h = aq
		goto a
	}
	aIV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aIW = m.G10
	Pl = m.G1
	Pm = *(*int32)(unsafe.Add(a, uint32(Pl)+uint32(_consts[182])))
	Pn = *(*int32)(unsafe.Add(a, uint32(Pl)+uint32(_consts[40])))
	if aIV != aIW {
		goto uO
	}
	aIX = m.Env.PyDict_SetItem(m, R, Pn, Pm)
	a = m.M
	Po = aIX
uP:
	Pp = 0
	if Pp <= Po {
		goto uQ
	}
	c = Pp
	d = R
	e = 360
	f = fV
	g = cX
	h = aq
	goto a
uO:
	aIY = m.Env.PyObject_SetItem(m, R, Pn, Pm)
	a = m.M
	Po = aIY
	goto uP
uQ:
	aIZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aI0 = m.G10
	Pq = m.G1
	Pr = *(*int32)(unsafe.Add(a, uint32(Pq)+uint32(_consts[164])))
	Ps = *(*int32)(unsafe.Add(a, uint32(Pq)+uint32(_consts[42])))
	if aIZ != aI0 {
		goto uR
	}
	aI1 = m.Env.PyDict_SetItem(m, R, Ps, Pr)
	a = m.M
	Pt = aI1
uS:
	qj = 0
	if qj <= Pt {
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
	aI2 = m.Env.PyObject_SetItem(m, R, Ps, Pr)
	a = m.M
	Pt = aI2
	goto uS
uT:
	hE = m.Env.PyDict_New(m)
	a = m.M
	if hE == 0 {
		apT = qj
		goto b6
	}
	Pu = m.G1
	aI3 = *(*int32)(unsafe.Add(a, uint32(Pu)+uint32(_consts[159])))
	aI4 = *(*int32)(unsafe.Add(a, uint32(Pu)+uint32(_consts[152])))
	aI5 = m.Env.PyDict_SetItem(m, hE, aI3, aI4)
	a = m.M
	if aI5 < 0 {
		goto ak
	}
	Pv = m.G1
	aI6 = *(*int32)(unsafe.Add(a, uint32(Pv)+uint32(_consts[34])))
	aI7 = *(*int32)(unsafe.Add(a, uint32(Pv)+uint32(_consts[44])))
	aI8 = m.Env.PyDict_SetItem(m, hE, aI6, aI7)
	a = m.M
	if aI8 < 0 {
		goto ak
	}
	mQ = m.G1
	aI9 = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[183])))
	aJa = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[37])))
	aJb = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[1])))
	aJc = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[184])))
	gT = Fn8128(m, mQ+761952, aI9, aJa, aJb, aJc)
	a = m.M
	if gT == 0 {
		goto ak
	}
	aJd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gT)
	a = m.M
	aJe = m.Env.PyList_Append(m, fV, gT)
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
	aJf = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aJg = m.G10
	aJh = m.G1
	Pw = *(*int32)(unsafe.Add(a, uint32(aJh)+uint32(_consts[47])))
	if aJf != aJg {
		goto uU
	}
	aJi = m.Env.PyDict_SetItem(m, R, Pw, gT)
	a = m.M
	Px = aJi
uV:
	if Px < 0 {
		apT = gT
		goto b6
	}
	Py = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < Py {
		goto hd
	}
	Pz = Py + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = Pz
	if Pz != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
hd:
	aJk = m.G1
	aJl = *(*int32)(unsafe.Add(a, uint32(aJk)+uint32(_consts[58])))
	in = Fn8130(m, cX, aJl, aq, R)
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
	aJj = m.Env.PyObject_SetItem(m, R, Pw, gT)
	a = m.M
	Px = aJj
	goto uV
uW:
	aJm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, in)
	a = m.M
	Fn8133(m, fV, in)
	a = m.M
	PA = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < PA {
		goto he
	}
	PB = PA + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = PB
	if PB != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
he:
	PC = m.G1
	aJn = *(*int32)(unsafe.Add(a, uint32(PC)+uint32(_consts[1])))
	aJo = *(*int32)(unsafe.Add(a, uint32(PC)+uint32(_consts[58])))
	aJp = m.Env.PyDict_SetItem(m, aJn, aJo, in)
	a = m.M
	if !(0 <= aJp) {
		c = in
		d = R
		e = qi
		f = 0
		g = cX
		h = aq
		goto a
	}
	PD = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < PD {
		goto hf
	}
	PE = PD + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = PE
	if PE != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
hf:
	PF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < PF {
		goto hg
	}
	PG = PF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = PG
	if PG != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
hg:
	PH = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < PH {
		goto hh
	}
	PI = PH + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = PI
	if PI != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
hh:
	PJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < PJ {
		goto hi
	}
	PK = PJ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = PK
	if PK != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
hi:
	aJq = m.G1
	aJr = *(*int32)(unsafe.Add(a, uint32(aJq)+uint32(_consts[56])))
	k1 = Fn8127(m, aJr)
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
	PL = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < PL {
		goto hj
	}
	PM = PL + -1
	*(*int32)(unsafe.Add(a, uint32(k1))) = PM
	if PM != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, k1)
	a = m.M
hj:
	PN = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < PN {
		goto uX
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = PN + 1
uX:
	ar = Fn8131(m, b0)
	a = m.M
	if ar == 0 {
		iF = 367
		h2 = b0
		goto s
	}
	PO = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < PO {
		goto hk
	}
	PP = PO + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = PP
	if PP != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
hk:
	mS = 367
	cY = Fn8132(m, ar)
	a = m.M
	if cY == 0 {
		oE = ar
		oF = mS
		oG = 0
		oH = b0
		goto L
	}
	PQ = m.G1
	PR = *(*int32)(unsafe.Add(a, uint32(PQ)+uint32(_consts[185])))
	aJs = *(*int32)(unsafe.Add(a, uint32(PQ)+uint32(_consts[37])))
	S = Fn8129(m, cY, ar, PR, PR, aJs)
	a = m.M
	if S == 0 {
		PS = 0
		c = PS
		d = ar
		e = mS
		f = PS
		g = b0
		h = cY
		goto a
	}
	if ar == b0 {
		goto uY
	}
	aJt = m.G1
	aJu = m.Env.PyDict_SetItemString(m, S, aJt+79956, b0)
	a = m.M
	if !(0 <= aJu) {
		c = S
		d = ar
		e = mS
		f = 0
		g = b0
		h = cY
		goto a
	}
uY:
	PT = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < PT {
		goto hl
	}
	PU = PT + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = PU
	if PU != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
hl:
	fW = m.Env.PyList_New(m, int32(0))
	a = m.M
	if fW == 0 {
		PV = 0
		c = S
		d = ar
		e = mS
		f = PV
		g = PV
		h = cY
		goto a
	}
	aJv = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aJw = m.G10
	PW = m.G1
	PX = *(*int32)(unsafe.Add(a, uint32(PW)+uint32(_consts[186])))
	PY = *(*int32)(unsafe.Add(a, uint32(PW)+uint32(_consts[40])))
	if aJv != aJw {
		goto uZ
	}
	aJx = m.Env.PyDict_SetItem(m, S, PY, PX)
	a = m.M
	PZ = aJx
u0:
	P0 = 0
	if P0 <= PZ {
		goto u1
	}
	c = S
	d = ar
	e = 368
	f = P0
	g = fW
	h = cY
	goto a
uZ:
	aJy = m.Env.PyObject_SetItem(m, S, PY, PX)
	a = m.M
	PZ = aJy
	goto u0
u1:
	aJz = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aJA = m.G10
	P1 = m.G1
	P2 = *(*int32)(unsafe.Add(a, uint32(P1)+uint32(_consts[187])))
	P3 = *(*int32)(unsafe.Add(a, uint32(P1)+uint32(_consts[42])))
	if aJz != aJA {
		goto u2
	}
	aJB = m.Env.PyDict_SetItem(m, S, P3, P2)
	a = m.M
	P4 = aJB
u3:
	qk = 0
	if qk <= P4 {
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
	aJC = m.Env.PyObject_SetItem(m, S, P3, P2)
	a = m.M
	P4 = aJC
	goto u3
u4:
	hF = m.Env.PyDict_New(m)
	a = m.M
	if hF == 0 {
		apS = qk
		goto b7
	}
	P5 = m.G1
	aJD = *(*int32)(unsafe.Add(a, uint32(P5)+uint32(_consts[159])))
	aJE = *(*int32)(unsafe.Add(a, uint32(P5)+uint32(_consts[152])))
	aJF = m.Env.PyDict_SetItem(m, hF, aJD, aJE)
	a = m.M
	if aJF < 0 {
		goto al
	}
	P6 = m.G1
	aJG = *(*int32)(unsafe.Add(a, uint32(P6)+uint32(_consts[34])))
	aJH = *(*int32)(unsafe.Add(a, uint32(P6)+uint32(_consts[44])))
	aJI = m.Env.PyDict_SetItem(m, hF, aJG, aJH)
	a = m.M
	if aJI < 0 {
		goto al
	}
	mT = m.G1
	aJJ = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[188])))
	aJK = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[37])))
	aJL = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[1])))
	aJM = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[189])))
	gU = Fn8128(m, mT+761968, aJJ, aJK, aJL, aJM)
	a = m.M
	if gU == 0 {
		goto al
	}
	aJN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gU)
	a = m.M
	aJO = m.Env.PyList_Append(m, fW, gU)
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
	aJP = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aJQ = m.G10
	aJR = m.G1
	P7 = *(*int32)(unsafe.Add(a, uint32(aJR)+uint32(_consts[47])))
	if aJP != aJQ {
		goto u5
	}
	aJS = m.Env.PyDict_SetItem(m, S, P7, gU)
	a = m.M
	P8 = aJS
u6:
	P9 = 0
	if P9 <= P8 {
		goto u7
	}
	j = S
	k = ar
	i = gU
	l = 371
	n = P9
	o = fW
	p = cY
	goto b
u5:
	aJT = m.Env.PyObject_SetItem(m, S, P7, gU)
	a = m.M
	P8 = aJT
	goto u6
u7:
	Qa = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < Qa {
		goto hm
	}
	Qb = Qa + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = Qb
	if Qb != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
hm:
	aJU = m.G1
	aJV = *(*int32)(unsafe.Add(a, uint32(aJU)+uint32(_consts[185])))
	io = Fn8130(m, cY, aJV, ar, S)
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
	aJW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, io)
	a = m.M
	Fn8133(m, fW, io)
	a = m.M
	Qc = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < Qc {
		goto hn
	}
	Qd = Qc + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = Qd
	if Qd != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
hn:
	Qe = 0
	Qf = m.G1
	aJX = *(*int32)(unsafe.Add(a, uint32(Qf)+uint32(_consts[1])))
	aJY = *(*int32)(unsafe.Add(a, uint32(Qf)+uint32(_consts[185])))
	aJZ = m.Env.PyDict_SetItem(m, aJX, aJY, io)
	a = m.M
	if !(Qe <= aJZ) {
		j = S
		k = ar
		i = io
		l = 367
		n = 0
		o = Qe
		p = cY
		goto b
	}
	Qg = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < Qg {
		goto ho
	}
	Qh = Qg + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = Qh
	if Qh != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
ho:
	Qi = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < Qi {
		goto hp
	}
	Qj = Qi + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = Qj
	if Qj != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
hp:
	Qk = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < Qk {
		goto hq
	}
	Ql = Qk + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = Ql
	if Ql != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
hq:
	Qm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < Qm {
		goto hr
	}
	Qn = Qm + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = Qn
	if Qn != 0 {
		goto hr
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
hr:
	aJ0 = m.G1
	aJ1 = *(*int32)(unsafe.Add(a, uint32(aJ0)+uint32(_consts[56])))
	k2 = Fn8127(m, aJ1)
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
	Qo = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < Qo {
		goto hs
	}
	Qp = Qo + -1
	*(*int32)(unsafe.Add(a, uint32(k2))) = Qp
	if Qp != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, k2)
	a = m.M
hs:
	Qq = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Qq {
		goto u8
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Qq + 1
u8:
	a0 = Fn8131(m, aZ)
	a = m.M
	if a0 == 0 {
		Qr = 0
		c = Qr
		d = aZ
		e = 375
		f = ql
		g = Qr
		h = aZ
		goto a
	}
	Qs = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Qs {
		goto ht
	}
	Qt = Qs + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Qt
	if Qt != 0 {
		goto ht
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ht:
	dE = Fn8132(m, a0)
	a = m.M
	if dE == 0 {
		E = a0
		F = b
		G = 375
		H = aZ
		goto f
	}
	Qu = m.G1
	Qv = *(*int32)(unsafe.Add(a, uint32(Qu)+uint32(_consts[190])))
	aJ2 = *(*int32)(unsafe.Add(a, uint32(Qu)+uint32(_consts[37])))
	U = Fn8129(m, dE, a0, Qv, Qv, aJ2)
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
	Qw = 0
	aJ3 = m.G1
	aJ4 = m.Env.PyDict_SetItemString(m, U, aJ3+79956, aZ)
	a = m.M
	if !(Qw <= aJ4) {
		j = a0
		k = dE
		i = U
		l = 375
		n = 0
		o = Qw
		p = aZ
		goto b
	}
u9:
	Qx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Qx {
		goto hu
	}
	Qy = Qx + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Qy
	if Qy != 0 {
		goto hu
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
hu:
	qn = 375
	Qz = 0
	gV = m.Env.PyList_New(m, Qz)
	a = m.M
	if gV == Qz {
		ap5 = a0
		ap6 = dE
		ap7 = U
		ap8 = qn
		goto b2
	}
	aJ5 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aJ6 = m.G10
	QA = m.G1
	QB = *(*int32)(unsafe.Add(a, uint32(QA)+uint32(_consts[191])))
	QC = *(*int32)(unsafe.Add(a, uint32(QA)+uint32(_consts[40])))
	if aJ5 != aJ6 {
		goto va
	}
	aJ7 = m.Env.PyDict_SetItem(m, U, QC, QB)
	a = m.M
	QD = aJ7
vb:
	QE = 0
	if QE <= QD {
		goto vc
	}
	r8 = 376
	r9 = QE
	goto am
va:
	aJ8 = m.Env.PyObject_SetItem(m, U, QC, QB)
	a = m.M
	QD = aJ8
	goto vb
vc:
	aJ9 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aKa = m.G10
	QF = m.G1
	QG = *(*int32)(unsafe.Add(a, uint32(QF)+uint32(_consts[192])))
	QH = *(*int32)(unsafe.Add(a, uint32(QF)+uint32(_consts[42])))
	if aJ9 != aKa {
		goto vd
	}
	aKb = m.Env.PyDict_SetItem(m, U, QH, QG)
	a = m.M
	QI = aKb
ve:
	qo = 0
	if qo <= QI {
		goto vf
	}
	r8 = 377
	r9 = qo
	goto am
vd:
	aKc = m.Env.PyObject_SetItem(m, U, QH, QG)
	a = m.M
	QI = aKc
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
	QJ = m.G1
	aKd = *(*int32)(unsafe.Add(a, uint32(QJ)+uint32(_consts[159])))
	aKe = *(*int32)(unsafe.Add(a, uint32(QJ)+uint32(_consts[152])))
	aKf = m.Env.PyDict_SetItem(m, hG, aKd, aKe)
	a = m.M
	if aKf < 0 {
		goto an
	}
	QK = m.G1
	aKg = *(*int32)(unsafe.Add(a, uint32(QK)+uint32(_consts[34])))
	aKh = *(*int32)(unsafe.Add(a, uint32(QK)+uint32(_consts[44])))
	aKi = m.Env.PyDict_SetItem(m, hG, aKg, aKh)
	a = m.M
	if aKi < 0 {
		goto an
	}
	mV = m.G1
	aKj = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[193])))
	aKk = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[37])))
	aKl = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[1])))
	aKm = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[194])))
	gW = Fn8128(m, mV+761984, aKj, aKk, aKl, aKm)
	a = m.M
	if gW == 0 {
		goto an
	}
	aKn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gW)
	a = m.M
	aKo = m.Env.PyList_Append(m, gV, gW)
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
	aKp = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aKq = m.G10
	aKr = m.G1
	QL = *(*int32)(unsafe.Add(a, uint32(aKr)+uint32(_consts[47])))
	if aKp != aKq {
		goto vg
	}
	aKs = m.Env.PyDict_SetItem(m, U, QL, gW)
	a = m.M
	QM = aKs
vh:
	if 0 <= QM {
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
	aKt = m.Env.PyObject_SetItem(m, U, QL, gW)
	a = m.M
	QM = aKt
	goto vh
vi:
	QN = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < QN {
		goto hv
	}
	QO = QN + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = QO
	if QO != 0 {
		goto hv
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
hv:
	aKu = m.G1
	aKv = *(*int32)(unsafe.Add(a, uint32(aKu)+uint32(_consts[190])))
	ip = Fn8130(m, dE, aKv, a0, U)
	a = m.M
	if ip == 0 {
		r8 = qn
		r9 = 0
		goto am
	}
	aKw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ip)
	a = m.M
	Fn8133(m, gV, ip)
	a = m.M
	QP = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < QP {
		goto hw
	}
	QQ = QP + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = QQ
	if QQ != 0 {
		goto hw
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
hw:
	QR = m.G1
	aKx = *(*int32)(unsafe.Add(a, uint32(QR)+uint32(_consts[1])))
	aKy = *(*int32)(unsafe.Add(a, uint32(QR)+uint32(_consts[190])))
	aKz = m.Env.PyDict_SetItem(m, aKx, aKy, ip)
	a = m.M
	if !(0 <= aKz) {
		QS = 0
		j = a0
		k = dE
		i = U
		l = qn
		n = ip
		o = QS
		p = QS
		goto b
	}
	QT = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < QT {
		goto hx
	}
	QU = QT + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = QU
	if QU != 0 {
		goto hx
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
hx:
	QV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < QV {
		goto hy
	}
	QW = QV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = QW
	if QW != 0 {
		goto hy
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
hy:
	QX = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < QX {
		goto hz
	}
	QY = QX + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = QY
	if QY != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
hz:
	QZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < QZ {
		goto hA
	}
	Q0 = QZ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = Q0
	if Q0 != 0 {
		goto hA
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
hA:
	aKA = m.G1
	aKB = *(*int32)(unsafe.Add(a, uint32(aKA)+uint32(_consts[55])))
	k3 = Fn8127(m, aKB)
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
	Q1 = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < Q1 {
		goto hB
	}
	Q2 = Q1 + -1
	*(*int32)(unsafe.Add(a, uint32(k3))) = Q2
	if Q2 != 0 {
		goto hB
	}
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
hB:
	Q3 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < Q3 {
		goto vj
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = Q3 + 1
vj:
	dF = Fn8131(m, b1)
	a = m.M
	if dF == 0 {
		sk = b1
		aqa = 383
		goto b1
	}
	Q4 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < Q4 {
		goto hC
	}
	Q5 = Q4 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = Q5
	if Q5 != 0 {
		goto hC
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
hC:
	fX = Fn8132(m, dF)
	a = m.M
	if fX == 0 {
		j2 = b1
		j3 = dF
		j4 = 383
		goto w
	}
	Q6 = m.G1
	Q7 = *(*int32)(unsafe.Add(a, uint32(Q6)+uint32(_consts[195])))
	aKC = *(*int32)(unsafe.Add(a, uint32(Q6)+uint32(_consts[37])))
	es = Fn8129(m, fX, dF, Q7, Q7, aKC)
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
	aKD = m.G1
	aKE = m.Env.PyDict_SetItemString(m, es, aKD+79956, b1)
	a = m.M
	if !(0 <= aKE) {
		sf = fX
		sg = b1
		sh = dF
		si = 383
		sj = es
		goto af
	}
vk:
	Q8 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < Q8 {
		goto hD
	}
	Q9 = Q8 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = Q9
	if Q9 != 0 {
		goto hD
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
hD:
	aKF = *(*int32)(unsafe.Add(a, uint32(es)+4))
	aKG = m.G10
	Ra = m.G1
	Rb = *(*int32)(unsafe.Add(a, uint32(Ra)+uint32(_consts[196])))
	Rc = *(*int32)(unsafe.Add(a, uint32(Ra)+uint32(_consts[42])))
	if aKF != aKG {
		goto vl
	}
	aKH = m.Env.PyDict_SetItem(m, es, Rc, Rb)
	a = m.M
	Rd = aKH
vm:
	qp = 0
	if qp <= Rd {
		goto vn
	}
	apM = fX
	apN = dF
	apO = 384
	apP = es
	apQ = qp
	goto b8
vl:
	aKI = m.Env.PyObject_SetItem(m, es, Rc, Rb)
	a = m.M
	Rd = aKI
	goto vm
vn:
	aKJ = m.G1
	aKK = *(*int32)(unsafe.Add(a, uint32(aKJ)+uint32(_consts[195])))
	jn = Fn8130(m, fX, aKK, dF, es)
	a = m.M
	if jn == 0 {
		Re = 0
		j = fX
		k = Re
		i = dF
		l = 383
		n = es
		o = qp
		p = Re
		goto b
	}
	aKL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jn)
	a = m.M
	Rf = m.G1
	aKM = *(*int32)(unsafe.Add(a, uint32(Rf)+uint32(_consts[1])))
	aKN = *(*int32)(unsafe.Add(a, uint32(Rf)+uint32(_consts[195])))
	aKO = m.Env.PyDict_SetItem(m, aKM, aKN, jn)
	a = m.M
	if !(0 <= aKO) {
		Rg = 0
		j = fX
		k = jn
		i = dF
		l = 383
		n = es
		o = Rg
		p = Rg
		goto b
	}
	Rh = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < Rh {
		goto hE
	}
	Ri = Rh + -1
	*(*int32)(unsafe.Add(a, uint32(jn))) = Ri
	if Ri != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
hE:
	Rj = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < Rj {
		goto hF
	}
	Rk = Rj + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = Rk
	if Rk != 0 {
		goto hF
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
hF:
	Rl = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < Rl {
		goto hG
	}
	Rm = Rl + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = Rm
	if Rm != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
hG:
	Rn = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < Rn {
		goto hH
	}
	Ro = Rn + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = Ro
	if Ro != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
hH:
	aKP = m.G1
	aKQ = *(*int32)(unsafe.Add(a, uint32(aKP)+uint32(_consts[56])))
	k4 = Fn8127(m, aKQ)
	a = m.M
	if k4 == 0 {
		r = 1
		q = b
		s = 387
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k4
	Rp = 0
	b2 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if b2 == 0 {
		j2 = Rp
		j3 = k4
		j4 = 387
		goto w
	}
	Rq = *(*int32)(unsafe.Add(a, uint32(k4)))
	if 1073741823 < Rq {
		goto hI
	}
	Rr = Rq + -1
	*(*int32)(unsafe.Add(a, uint32(k4))) = Rr
	if Rr != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, k4)
	a = m.M
hI:
	Rs = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < Rs {
		goto vo
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = Rs + 1
vo:
	al = Fn8131(m, b2)
	a = m.M
	if al == 0 {
		sd = b2
		ap2 = Rp
		ap3 = 387
		goto b3
	}
	Rt = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < Rt {
		goto hJ
	}
	Ru = Rt + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = Ru
	if Ru != 0 {
		goto hJ
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
hJ:
	b3 = Fn8132(m, al)
	a = m.M
	if b3 == 0 {
		Rv = 0
		t = b2
		u = 387
		v = al
		w = Rv
		x = Rv
		goto d
	}
	mX = 387
	Rw = m.G1
	Rx = *(*int32)(unsafe.Add(a, uint32(Rw)+uint32(_consts[197])))
	aKR = *(*int32)(unsafe.Add(a, uint32(Rw)+uint32(_consts[37])))
	P = Fn8129(m, b3, al, Rx, Rx, aKR)
	a = m.M
	if P == 0 {
		apM = b2
		apN = b3
		apO = mX
		apP = al
		apQ = 0
		goto b8
	}
	if al == b2 {
		goto vp
	}
	aKS = m.G1
	aKT = m.Env.PyDict_SetItemString(m, P, aKS+79956, b2)
	a = m.M
	if aKT < 0 {
		sf = b2
		sg = P
		sh = b3
		si = mX
		sj = al
		goto af
	}
vp:
	Ry = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < Ry {
		goto hK
	}
	Rz = Ry + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = Rz
	if Rz != 0 {
		goto hK
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
hK:
	RA = 0
	ff = m.Env.PyList_New(m, RA)
	a = m.M
	if ff == RA {
		lT = P
		lU = b3
		lV = mX
		lW = al
		goto C
	}
	aKU = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aKV = m.G10
	RB = m.G1
	RC = *(*int32)(unsafe.Add(a, uint32(RB)+uint32(_consts[198])))
	RD = *(*int32)(unsafe.Add(a, uint32(RB)+uint32(_consts[40])))
	if aKU != aKV {
		goto vq
	}
	aKW = m.Env.PyDict_SetItem(m, P, RD, RC)
	a = m.M
	RE = aKW
vr:
	RF = 0
	if RF <= RE {
		goto vs
	}
	j = ff
	k = P
	i = b3
	l = 388
	n = al
	o = RF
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
	aKX = m.Env.PyObject_SetItem(m, P, RD, RC)
	a = m.M
	RE = aKX
	goto vr
vs:
	aKY = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aKZ = m.G10
	RG = m.G1
	RH = *(*int32)(unsafe.Add(a, uint32(RG)+uint32(_consts[199])))
	RI = *(*int32)(unsafe.Add(a, uint32(RG)+uint32(_consts[42])))
	if aKY != aKZ {
		goto vt
	}
	aK0 = m.Env.PyDict_SetItem(m, P, RI, RH)
	a = m.M
	RJ = aK0
vu:
	qq = 0
	if qq <= RJ {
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
	aK1 = m.Env.PyObject_SetItem(m, P, RI, RH)
	a = m.M
	RJ = aK1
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
	RK = m.G1
	aK2 = *(*int32)(unsafe.Add(a, uint32(RK)+uint32(_consts[200])))
	aK3 = *(*int32)(unsafe.Add(a, uint32(RK)+uint32(_consts[41])))
	aK4 = m.Env.PyDict_SetItem(m, hH, aK2, aK3)
	a = m.M
	if aK4 < 0 {
		goto aB
	}
	RL = m.G1
	aK5 = *(*int32)(unsafe.Add(a, uint32(RL)+uint32(_consts[34])))
	aK6 = *(*int32)(unsafe.Add(a, uint32(RL)+uint32(_consts[44])))
	aK7 = m.Env.PyDict_SetItem(m, hH, aK5, aK6)
	a = m.M
	if aK7 < 0 {
		goto aB
	}
	mY = m.G1
	aK8 = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[201])))
	aK9 = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[37])))
	aLa = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[1])))
	aLb = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[202])))
	gX = Fn8128(m, mY+762000, aK8, aK9, aLa, aLb)
	a = m.M
	if gX == 0 {
		goto aB
	}
	aLc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gX)
	a = m.M
	aLd = m.Env.PyList_Append(m, ff, gX)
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
	aLe = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aLf = m.G10
	aLg = m.G1
	RM = *(*int32)(unsafe.Add(a, uint32(aLg)+uint32(_consts[47])))
	if aLe != aLf {
		goto vw
	}
	aLh = m.Env.PyDict_SetItem(m, P, RM, gX)
	a = m.M
	RN = aLh
vx:
	if 0 <= RN {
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
	aLi = m.Env.PyObject_SetItem(m, P, RM, gX)
	a = m.M
	RN = aLi
	goto vx
vy:
	RO = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < RO {
		goto hL
	}
	RP = RO + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = RP
	if RP != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
hL:
	aLj = m.G1
	aLk = *(*int32)(unsafe.Add(a, uint32(aLj)+uint32(_consts[197])))
	iq = Fn8130(m, b3, aLk, al, P)
	a = m.M
	if iq == 0 {
		RQ = 0
		j = ff
		k = P
		i = b3
		l = mX
		n = al
		o = RQ
		p = RQ
		goto b
	}
	aLl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iq)
	a = m.M
	Fn8133(m, ff, iq)
	a = m.M
	RR = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < RR {
		goto hM
	}
	RS = RR + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = RS
	if RS != 0 {
		goto hM
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
hM:
	RT = m.G1
	aLm = *(*int32)(unsafe.Add(a, uint32(RT)+uint32(_consts[1])))
	aLn = *(*int32)(unsafe.Add(a, uint32(RT)+uint32(_consts[197])))
	aLo = m.Env.PyDict_SetItem(m, aLm, aLn, iq)
	a = m.M
	if !(0 <= aLo) {
		RU = 0
		j = RU
		k = P
		i = b3
		l = mX
		n = al
		o = iq
		p = RU
		goto b
	}
	RV = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < RV {
		goto hN
	}
	RW = RV + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = RW
	if RW != 0 {
		goto hN
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
hN:
	RX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < RX {
		goto hO
	}
	RY = RX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = RY
	if RY != 0 {
		goto hO
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
hO:
	RZ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < RZ {
		goto hP
	}
	R0 = RZ + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = R0
	if R0 != 0 {
		goto hP
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
hP:
	R1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < R1 {
		goto hQ
	}
	R2 = R1 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = R2
	if R2 != 0 {
		goto hQ
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
hQ:
	aLp = m.G1
	aLq = *(*int32)(unsafe.Add(a, uint32(aLp)+uint32(_consts[56])))
	k5 = Fn8127(m, aLq)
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
		apX = 0
		apY = 395
		apZ = k5
		goto b4
	}
	R3 = *(*int32)(unsafe.Add(a, uint32(k5)))
	if 1073741823 < R3 {
		goto hR
	}
	R4 = R3 + -1
	*(*int32)(unsafe.Add(a, uint32(k5))) = R4
	if R4 != 0 {
		goto hR
	}
	m.Env.X_Py_Dealloc(m, k5)
	a = m.M
hR:
	R5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < R5 {
		goto vz
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = R5 + 1
vz:
	ol = 395
	a1 = Fn8131(m, b4)
	a = m.M
	if a1 == 0 {
		apU = b4
		apV = ol
		goto b5
	}
	R6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < R6 {
		goto hS
	}
	R7 = R6 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = R7
	if R7 != 0 {
		goto hS
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
hS:
	dG = Fn8132(m, a1)
	a = m.M
	if dG == 0 {
		j2 = a1
		j3 = b4
		j4 = ol
		goto w
	}
	R8 = m.G1
	R9 = *(*int32)(unsafe.Add(a, uint32(R8)+uint32(_consts[203])))
	aLr = *(*int32)(unsafe.Add(a, uint32(R8)+uint32(_consts[37])))
	b5 = Fn8129(m, dG, a1, R9, R9, aLr)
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
	aLs = m.G1
	aLt = m.Env.PyDict_SetItemString(m, b5, aLs+79956, b4)
	a = m.M
	if aLt < 0 {
		l3 = a1
		l4 = b4
		l5 = ol
		l6 = dG
		l7 = b5
		goto A
	}
vA:
	Sa = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < Sa {
		goto hT
	}
	Sb = Sa + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = Sb
	if Sb != 0 {
		goto hT
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
hT:
	Sc = 0
	gY = m.Env.PyList_New(m, Sc)
	a = m.M
	if gY == 0 {
		c = Sc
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
		Sd = 0
		j = Sd
		k = a1
		i = gY
		l = qr
		n = dG
		o = b5
		p = Sd
		goto b
	}
	Se = m.G1
	aLu = *(*int32)(unsafe.Add(a, uint32(Se)+uint32(_consts[159])))
	aLv = *(*int32)(unsafe.Add(a, uint32(Se)+uint32(_consts[204])))
	aLw = m.Env.PyDict_SetItem(m, hI, aLu, aLv)
	a = m.M
	if aLw < 0 {
		goto aD
	}
	Sf = m.G1
	aLx = *(*int32)(unsafe.Add(a, uint32(Sf)+uint32(_consts[34])))
	aLy = *(*int32)(unsafe.Add(a, uint32(Sf)+uint32(_consts[44])))
	aLz = m.Env.PyDict_SetItem(m, hI, aLx, aLy)
	a = m.M
	if aLz < 0 {
		goto aD
	}
	m0 = m.G1
	aLA = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[205])))
	aLB = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[37])))
	aLC = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[1])))
	aLD = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[206])))
	gZ = Fn8128(m, m0+762016, aLA, aLB, aLC, aLD)
	a = m.M
	if gZ == 0 {
		goto aD
	}
	aLE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gZ)
	a = m.M
	aLF = m.Env.PyList_Append(m, gY, gZ)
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
	aLG = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	aLH = m.G10
	aLI = m.G1
	Sg = *(*int32)(unsafe.Add(a, uint32(aLI)+uint32(_consts[47])))
	if aLG != aLH {
		goto vB
	}
	aLJ = m.Env.PyDict_SetItem(m, b5, Sg, gZ)
	a = m.M
	Sh = aLJ
vC:
	if 0 <= Sh {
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
	aLK = m.Env.PyObject_SetItem(m, b5, Sg, gZ)
	a = m.M
	Sh = aLK
	goto vC
vD:
	Si = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < Si {
		goto hU
	}
	Sj = Si + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = Sj
	if Sj != 0 {
		goto hU
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
hU:
	aLL = m.G1
	aLM = *(*int32)(unsafe.Add(a, uint32(aLL)+uint32(_consts[203])))
	ir = Fn8130(m, dG, aLM, a1, b5)
	a = m.M
	if ir == 0 {
		Sk = 0
		j = Sk
		k = a1
		i = gY
		l = 395
		n = dG
		o = b5
		p = Sk
		goto b
	}
	aLN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ir)
	a = m.M
	Fn8133(m, gY, ir)
	a = m.M
	Sl = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < Sl {
		goto hV
	}
	Sm = Sl + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = Sm
	if Sm != 0 {
		goto hV
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
hV:
	Sn = 0
	So = m.G1
	aLO = *(*int32)(unsafe.Add(a, uint32(So)+uint32(_consts[1])))
	aLP = *(*int32)(unsafe.Add(a, uint32(So)+uint32(_consts[203])))
	aLQ = m.Env.PyDict_SetItem(m, aLO, aLP, ir)
	a = m.M
	if !(Sn <= aLQ) {
		c = Sn
		d = a1
		e = 395
		f = dG
		g = b5
		h = ir
		goto a
	}
	Sp = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < Sp {
		goto hW
	}
	Sq = Sp + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = Sq
	if Sq != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
hW:
	Sr = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < Sr {
		goto hX
	}
	Ss = Sr + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = Ss
	if Ss != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
hX:
	St = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < St {
		goto hY
	}
	Su = St + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = Su
	if Su != 0 {
		goto hY
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
hY:
	Sv = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < Sv {
		goto hZ
	}
	Sw = Sv + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = Sw
	if Sw != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
hZ:
	aLR = m.G1
	aLS = *(*int32)(unsafe.Add(a, uint32(aLR)+uint32(_consts[203])))
	k6 = Fn8127(m, aLS)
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
	SA = k6
	SB = 0
vF:
	qs = 0
	c = qs
	d = SA
	e = 400
	f = SB
	g = qs
	h = qs
	goto a
vG:
	SC = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < SC {
		goto h0
	}
	SD = SC + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = SD
	if SD != 0 {
		goto h0
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
h0:
	hJ = Fn8132(m, fg)
	a = m.M
	if hJ != 0 {
		goto vH
	}
	SE = 0
	t = SE
	u = 400
	v = a2
	w = fg
	x = SE
	goto d
vE:
	Sx = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < Sx {
		goto h1
	}
	Sy = Sx + -1
	*(*int32)(unsafe.Add(a, uint32(k6))) = Sy
	if Sy != 0 {
		goto h1
	}
	m.Env.X_Py_Dealloc(m, k6)
	a = m.M
h1:
	Sz = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < Sz {
		goto vI
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = Sz + 1
vI:
	fg = Fn8131(m, a2)
	a = m.M
	if fg != 0 {
		goto vG
	}
	SA = a2
	SB = a2
	goto vF
vH:
	SF = 400
	SG = m.G1
	SH = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[207])))
	aLT = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[37])))
	dH = Fn8129(m, hJ, fg, SH, SH, aLT)
	a = m.M
	if dH == 0 {
		da = hJ
		db = SF
		dc = a2
		dd = fg
		goto k
	}
	if fg == a2 {
		goto vJ
	}
	aLU = m.G1
	aLV = m.Env.PyDict_SetItemString(m, dH, aLU+79956, a2)
	a = m.M
	if aLV < 0 {
		r7 = a2
		goto aF
	}
vJ:
	SI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < SI {
		goto h2
	}
	SJ = SI + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = SJ
	if SJ != 0 {
		goto h2
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
h2:
	aLW = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	aLX = m.G10
	SK = m.G1
	SL = *(*int32)(unsafe.Add(a, uint32(SK)+uint32(_consts[208])))
	SM = *(*int32)(unsafe.Add(a, uint32(SK)+uint32(_consts[40])))
	if aLW != aLX {
		goto vK
	}
	aLY = m.Env.PyDict_SetItem(m, dH, SM, SL)
	a = m.M
	SN = aLY
vL:
	SO = 0
	if SO <= SN {
		goto vM
	}
	apJ = 401
	apK = SO
vN:
	c = 0
	d = hJ
	e = apJ
	f = apK
	g = fg
	h = dH
	goto a
aF:
	c = 0
	d = hJ
	e = SF
	f = r7
	g = fg
	h = dH
	goto a
vK:
	aLZ = m.Env.PyObject_SetItem(m, dH, SM, SL)
	a = m.M
	SN = aLZ
	goto vL
vM:
	aL0 = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	aL1 = m.G10
	SP = m.G1
	SQ = *(*int32)(unsafe.Add(a, uint32(SP)+uint32(_consts[209])))
	SR = *(*int32)(unsafe.Add(a, uint32(SP)+uint32(_consts[42])))
	if aL0 != aL1 {
		goto vO
	}
	aL2 = m.Env.PyDict_SetItem(m, dH, SR, SQ)
	a = m.M
	SS = aL2
vP:
	qt = 0
	if qt <= SS {
		goto vQ
	}
	apJ = 402
	apK = qt
	goto vN
vO:
	aL3 = m.Env.PyObject_SetItem(m, dH, SR, SQ)
	a = m.M
	SS = aL3
	goto vP
vQ:
	aL4 = m.G1
	aL5 = *(*int32)(unsafe.Add(a, uint32(aL4)+uint32(_consts[207])))
	jo = Fn8130(m, hJ, aL5, fg, dH)
	a = m.M
	if jo == 0 {
		r7 = qt
		goto aF
	}
	aL6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jo)
	a = m.M
	ST = m.G1
	aL7 = *(*int32)(unsafe.Add(a, uint32(ST)+uint32(_consts[1])))
	aL8 = *(*int32)(unsafe.Add(a, uint32(ST)+uint32(_consts[207])))
	aL9 = m.Env.PyDict_SetItem(m, aL7, aL8, jo)
	a = m.M
	if !(0 <= aL9) {
		r7 = jo
		goto aF
	}
	SU = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < SU {
		goto h3
	}
	SV = SU + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = SV
	if SV != 0 {
		goto h3
	}
	m.Env.X_Py_Dealloc(m, jo)
	a = m.M
h3:
	SW = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < SW {
		goto h4
	}
	SX = SW + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = SX
	if SX != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
h4:
	SY = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < SY {
		goto h5
	}
	SZ = SY + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = SZ
	if SZ != 0 {
		goto h5
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
h5:
	S0 = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < S0 {
		goto h6
	}
	S1 = S0 + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = S1
	if S1 != 0 {
		goto h6
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
h6:
	aMa = m.G1
	aMb = *(*int32)(unsafe.Add(a, uint32(aMa)+uint32(_consts[203])))
	k7 = Fn8127(m, aMb)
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
	S2 = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < S2 {
		goto h7
	}
	S3 = S2 + -1
	*(*int32)(unsafe.Add(a, uint32(k7))) = S3
	if S3 != 0 {
		goto h7
	}
	m.Env.X_Py_Dealloc(m, k7)
	a = m.M
h7:
	S4 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < S4 {
		goto vR
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = S4 + 1
vR:
	S5 = 405
	et = Fn8131(m, dI)
	a = m.M
	if et == 0 {
		iG = dI
		j5 = S5
		goto v
	}
	S6 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < S6 {
		goto h8
	}
	S7 = S6 + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = S7
	if S7 != 0 {
		goto h8
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
h8:
	fh = Fn8132(m, et)
	a = m.M
	if fh != 0 {
		goto vS
	}
	S8 = 0
	qu = S8
	qv = S8
h9:
	c = 0
	d = dI
	e = S5
	f = qu
	g = qv
	h = et
	goto a
ia:
	Tb = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < Tb {
		goto ib
	}
	Tc = Tb + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = Tc
	if Tc != 0 {
		goto ib
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
ib:
	aMf = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	aMg = m.G10
	Td = m.G1
	Te = *(*int32)(unsafe.Add(a, uint32(Td)+uint32(_consts[210])))
	Tf = *(*int32)(unsafe.Add(a, uint32(Td)+uint32(_consts[40])))
	if aMf != aMg {
		goto vT
	}
	aMh = m.Env.PyDict_SetItem(m, a3, Tf, Te)
	a = m.M
	Tg = aMh
vU:
	Th = 0
	if Th <= Tg {
		goto vV
	}
	t = Th
	u = 406
	v = a3
	w = fh
	x = et
	goto d
vS:
	S9 = m.G1
	Ta = *(*int32)(unsafe.Add(a, uint32(S9)+uint32(_consts[211])))
	aMc = *(*int32)(unsafe.Add(a, uint32(S9)+uint32(_consts[37])))
	a3 = Fn8129(m, fh, et, Ta, Ta, aMc)
	a = m.M
	if a3 == 0 {
		qu = 0
		qv = fh
		goto h9
	}
	if et == dI {
		goto ia
	}
	aMd = m.G1
	aMe = m.Env.PyDict_SetItemString(m, a3, aMd+79956, dI)
	a = m.M
	if 0 <= aMe {
		goto ia
	}
	qu = a3
	qv = fh
	goto h9
vT:
	aMi = m.Env.PyObject_SetItem(m, a3, Tf, Te)
	a = m.M
	Tg = aMi
	goto vU
vV:
	aMj = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	aMk = m.G10
	Ti = m.G1
	Tj = *(*int32)(unsafe.Add(a, uint32(Ti)+uint32(_consts[212])))
	Tk = *(*int32)(unsafe.Add(a, uint32(Ti)+uint32(_consts[42])))
	if aMj != aMk {
		goto vW
	}
	aMl = m.Env.PyDict_SetItem(m, a3, Tk, Tj)
	a = m.M
	Tl = aMl
vX:
	qw = 0
	if qw <= Tl {
		goto vY
	}
	t = qw
	u = 407
	v = a3
	w = fh
	x = et
	goto d
vW:
	aMm = m.Env.PyObject_SetItem(m, a3, Tk, Tj)
	a = m.M
	Tl = aMm
	goto vX
vY:
	aMn = m.G1
	aMo = *(*int32)(unsafe.Add(a, uint32(aMn)+uint32(_consts[211])))
	jp = Fn8130(m, fh, aMo, et, a3)
	a = m.M
	if jp == 0 {
		t = qw
		u = 405
		v = a3
		w = fh
		x = et
		goto d
	}
	aMp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jp)
	a = m.M
	Tm = 0
	Tn = m.G1
	aMq = *(*int32)(unsafe.Add(a, uint32(Tn)+uint32(_consts[1])))
	aMr = *(*int32)(unsafe.Add(a, uint32(Tn)+uint32(_consts[211])))
	aMs = m.Env.PyDict_SetItem(m, aMq, aMr, jp)
	a = m.M
	if !(Tm <= aMs) {
		c = Tm
		d = jp
		e = 405
		f = a3
		g = fh
		h = et
		goto a
	}
	To = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < To {
		goto ic
	}
	Tp = To + -1
	*(*int32)(unsafe.Add(a, uint32(jp))) = Tp
	if Tp != 0 {
		goto ic
	}
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
ic:
	Tq = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < Tq {
		goto id
	}
	Tr = Tq + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = Tr
	if Tr != 0 {
		goto id
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
id:
	Ts = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < Ts {
		goto ie
	}
	Tt = Ts + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = Tt
	if Tt != 0 {
		goto ie
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
ie:
	Tu = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < Tu {
		goto ig
	}
	Tv = Tu + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = Tv
	if Tv != 0 {
		goto ig
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
ig:
	aMt = m.G1
	aMu = *(*int32)(unsafe.Add(a, uint32(aMt)+uint32(_consts[203])))
	k8 = Fn8127(m, aMu)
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
	Tw = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < Tw {
		goto ih
	}
	Tx = Tw + -1
	*(*int32)(unsafe.Add(a, uint32(k8))) = Tx
	if Tx != 0 {
		goto ih
	}
	m.Env.X_Py_Dealloc(m, k8)
	a = m.M
ih:
	Ty = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Ty {
		goto vZ
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = Ty + 1
vZ:
	eu = Fn8131(m, b6)
	a = m.M
	if eu == 0 {
		iF = 410
		h2 = b6
		goto s
	}
	Tz = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Tz {
		goto ii
	}
	TA = Tz + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = TA
	if TA != 0 {
		goto ii
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ii:
	g0 = Fn8132(m, eu)
	a = m.M
	if g0 == 0 {
		cC = 410
		cD = eu
		cE = b6
		goto i
	}
	TB = m.G1
	TC = *(*int32)(unsafe.Add(a, uint32(TB)+uint32(_consts[213])))
	aMv = *(*int32)(unsafe.Add(a, uint32(TB)+uint32(_consts[37])))
	cZ = Fn8129(m, g0, eu, TC, TC, aMv)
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
	TD = 0
	aMw = m.G1
	aMx = m.Env.PyDict_SetItemString(m, cZ, aMw+79956, b6)
	a = m.M
	if !(TD <= aMx) {
		c = TD
		d = cZ
		e = 410
		f = eu
		g = b6
		h = g0
		goto a
	}
v0:
	TE = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < TE {
		goto ij
	}
	TF = TE + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = TF
	if TF != 0 {
		goto ij
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ij:
	aMy = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	aMz = m.G10
	TG = m.G1
	TH = *(*int32)(unsafe.Add(a, uint32(TG)+uint32(_consts[214])))
	TI = *(*int32)(unsafe.Add(a, uint32(TG)+uint32(_consts[40])))
	if aMy != aMz {
		goto v1
	}
	aMA = m.Env.PyDict_SetItem(m, cZ, TI, TH)
	a = m.M
	TJ = aMA
v2:
	TK = 0
	if TK <= TJ {
		goto v3
	}
	apH = 411
	apI = TK
v4:
	c = 0
	d = cZ
	e = apH
	f = eu
	g = apI
	h = g0
	goto a
v1:
	aMB = m.Env.PyObject_SetItem(m, cZ, TI, TH)
	a = m.M
	TJ = aMB
	goto v2
v3:
	aMC = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	aMD = m.G10
	TL = m.G1
	TM = *(*int32)(unsafe.Add(a, uint32(TL)+uint32(_consts[215])))
	TN = *(*int32)(unsafe.Add(a, uint32(TL)+uint32(_consts[42])))
	if aMC != aMD {
		goto v5
	}
	aME = m.Env.PyDict_SetItem(m, cZ, TN, TM)
	a = m.M
	TO = aME
v6:
	qx = 0
	if qx <= TO {
		goto v7
	}
	apH = 412
	apI = qx
	goto v4
v5:
	aMF = m.Env.PyObject_SetItem(m, cZ, TN, TM)
	a = m.M
	TO = aMF
	goto v6
v7:
	aMG = m.G1
	aMH = *(*int32)(unsafe.Add(a, uint32(aMG)+uint32(_consts[213])))
	jq = Fn8130(m, g0, aMH, eu, cZ)
	a = m.M
	if jq == 0 {
		apG = qx
		goto v8
	}
	aMI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jq)
	a = m.M
	TP = m.G1
	aMJ = *(*int32)(unsafe.Add(a, uint32(TP)+uint32(_consts[1])))
	aMK = *(*int32)(unsafe.Add(a, uint32(TP)+uint32(_consts[213])))
	aML = m.Env.PyDict_SetItem(m, aMJ, aMK, jq)
	a = m.M
	if 0 <= aML {
		goto v9
	}
	apG = jq
v8:
	c = 0
	d = cZ
	e = 410
	f = eu
	g = apG
	h = g0
	goto a
v9:
	TQ = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < TQ {
		goto ik
	}
	TR = TQ + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = TR
	if TR != 0 {
		goto ik
	}
	m.Env.X_Py_Dealloc(m, jq)
	a = m.M
ik:
	TS = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < TS {
		goto il
	}
	TT = TS + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = TT
	if TT != 0 {
		goto il
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
il:
	TU = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < TU {
		goto im
	}
	TV = TU + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = TV
	if TV != 0 {
		goto im
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
im:
	TW = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < TW {
		goto in
	}
	TX = TW + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = TX
	if TX != 0 {
		goto in
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
in:
	aMM = m.G1
	aMN = *(*int32)(unsafe.Add(a, uint32(aMM)+uint32(_consts[203])))
	k9 = Fn8127(m, aMN)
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
	TY = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < TY {
		goto io
	}
	TZ = TY + -1
	*(*int32)(unsafe.Add(a, uint32(k9))) = TZ
	if TZ != 0 {
		goto io
	}
	m.Env.X_Py_Dealloc(m, k9)
	a = m.M
io:
	T0 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < T0 {
		goto wa
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = T0 + 1
wa:
	ev = Fn8131(m, c0)
	a = m.M
	if ev == 0 {
		T1 = 0
		t = T1
		u = 415
		v = c0
		w = T1
		x = c0
		goto d
	}
	T2 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < T2 {
		goto ip
	}
	T3 = T2 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = T3
	if T3 != 0 {
		goto ip
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
ip:
	fi = Fn8132(m, ev)
	a = m.M
	if fi != 0 {
		goto wb
	}
	T4 = 0
	qz = T4
	qA = T4
iq:
	c = 0
	d = ev
	e = 415
	f = qz
	g = qA
	h = c0
	goto a
ir:
	T7 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < T7 {
		goto is
	}
	T8 = T7 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = T8
	if T8 != 0 {
		goto is
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
is:
	aMR = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	aMS = m.G10
	T9 = m.G1
	Ua = *(*int32)(unsafe.Add(a, uint32(T9)+uint32(_consts[216])))
	Ub = *(*int32)(unsafe.Add(a, uint32(T9)+uint32(_consts[40])))
	if aMR != aMS {
		goto wc
	}
	aMT = m.Env.PyDict_SetItem(m, a4, Ub, Ua)
	a = m.M
	Uc = aMT
wd:
	Ud = 0
	if Ud <= Uc {
		goto we
	}
	c = Ud
	d = ev
	e = 416
	f = fi
	g = a4
	h = 0
	goto a
wb:
	T5 = m.G1
	T6 = *(*int32)(unsafe.Add(a, uint32(T5)+uint32(_consts[217])))
	aMO = *(*int32)(unsafe.Add(a, uint32(T5)+uint32(_consts[37])))
	a4 = Fn8129(m, fi, ev, T6, T6, aMO)
	a = m.M
	if a4 == 0 {
		qz = fi
		qA = 0
		goto iq
	}
	if ev == c0 {
		goto ir
	}
	aMP = m.G1
	aMQ = m.Env.PyDict_SetItemString(m, a4, aMP+79956, c0)
	a = m.M
	if 0 <= aMQ {
		goto ir
	}
	qz = fi
	qA = a4
	goto iq
wc:
	aMU = m.Env.PyObject_SetItem(m, a4, Ub, Ua)
	a = m.M
	Uc = aMU
	goto wd
we:
	aMV = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	aMW = m.G10
	Ue = m.G1
	Uf = *(*int32)(unsafe.Add(a, uint32(Ue)+uint32(_consts[218])))
	Ug = *(*int32)(unsafe.Add(a, uint32(Ue)+uint32(_consts[42])))
	if aMV != aMW {
		goto wf
	}
	aMX = m.Env.PyDict_SetItem(m, a4, Ug, Uf)
	a = m.M
	Uh = aMX
wg:
	qB = 0
	if qB <= Uh {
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
	aMY = m.Env.PyObject_SetItem(m, a4, Ug, Uf)
	a = m.M
	Uh = aMY
	goto wg
wh:
	aMZ = m.G1
	aM0 = *(*int32)(unsafe.Add(a, uint32(aMZ)+uint32(_consts[217])))
	jr = Fn8130(m, fi, aM0, ev, a4)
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
	aM1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jr)
	a = m.M
	Ui = m.G1
	aM2 = *(*int32)(unsafe.Add(a, uint32(Ui)+uint32(_consts[1])))
	aM3 = *(*int32)(unsafe.Add(a, uint32(Ui)+uint32(_consts[217])))
	aM4 = m.Env.PyDict_SetItem(m, aM2, aM3, jr)
	a = m.M
	if !(0 <= aM4) {
		c = 0
		d = ev
		e = 415
		f = fi
		g = a4
		h = jr
		goto a
	}
	Uj = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < Uj {
		goto it
	}
	Uk = Uj + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = Uk
	if Uk != 0 {
		goto it
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
it:
	Ul = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Ul {
		goto iu
	}
	Um = Ul + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = Um
	if Um != 0 {
		goto iu
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
iu:
	Un = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < Un {
		goto iv
	}
	Uo = Un + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = Uo
	if Uo != 0 {
		goto iv
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
iv:
	Up = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < Up {
		goto iw
	}
	Uq = Up + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = Uq
	if Uq != 0 {
		goto iw
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
iw:
	aM5 = m.G1
	aM6 = *(*int32)(unsafe.Add(a, uint32(aM5)+uint32(_consts[56])))
	la = Fn8127(m, aM6)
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
	Uu = la
	Uv = 0
wj:
	qC = 0
	c = qC
	d = Uu
	e = 420
	f = Uv
	g = qC
	h = qC
	goto a
wk:
	Uw = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Uw {
		goto ix
	}
	Ux = Uw + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = Ux
	if Ux != 0 {
		goto ix
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ix:
	hK = Fn8132(m, fj)
	a = m.M
	if hK != 0 {
		goto wl
	}
	Uy = 0
	t = Uy
	u = 420
	v = a5
	w = fj
	x = Uy
	goto d
wi:
	Ur = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < Ur {
		goto iy
	}
	Us = Ur + -1
	*(*int32)(unsafe.Add(a, uint32(la))) = Us
	if Us != 0 {
		goto iy
	}
	m.Env.X_Py_Dealloc(m, la)
	a = m.M
iy:
	Ut = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Ut {
		goto wm
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = Ut + 1
wm:
	fj = Fn8131(m, a5)
	a = m.M
	if fj != 0 {
		goto wk
	}
	Uu = a5
	Uv = a5
	goto wj
wl:
	Uz = 420
	UA = m.G1
	UB = *(*int32)(unsafe.Add(a, uint32(UA)+uint32(_consts[219])))
	aM7 = *(*int32)(unsafe.Add(a, uint32(UA)+uint32(_consts[37])))
	dJ = Fn8129(m, hK, fj, UB, UB, aM7)
	a = m.M
	if dJ == 0 {
		da = hK
		db = Uz
		dc = a5
		dd = fj
		goto k
	}
	if fj == a5 {
		goto wn
	}
	aM8 = m.G1
	aM9 = m.Env.PyDict_SetItemString(m, dJ, aM8+79956, a5)
	a = m.M
	if aM9 < 0 {
		r6 = a5
		goto aG
	}
wn:
	UC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < UC {
		goto iz
	}
	UD = UC + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = UD
	if UD != 0 {
		goto iz
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
iz:
	aNa = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	aNb = m.G10
	UE = m.G1
	UF = *(*int32)(unsafe.Add(a, uint32(UE)+uint32(_consts[220])))
	UG = *(*int32)(unsafe.Add(a, uint32(UE)+uint32(_consts[40])))
	if aNa != aNb {
		goto wo
	}
	aNc = m.Env.PyDict_SetItem(m, dJ, UG, UF)
	a = m.M
	UH = aNc
wp:
	UI = 0
	if UI <= UH {
		goto wq
	}
	apE = 421
	apF = UI
wr:
	c = 0
	d = hK
	e = apE
	f = apF
	g = fj
	h = dJ
	goto a
aG:
	c = 0
	d = hK
	e = Uz
	f = r6
	g = fj
	h = dJ
	goto a
wo:
	aNd = m.Env.PyObject_SetItem(m, dJ, UG, UF)
	a = m.M
	UH = aNd
	goto wp
wq:
	aNe = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	aNf = m.G10
	UJ = m.G1
	UK = *(*int32)(unsafe.Add(a, uint32(UJ)+uint32(_consts[221])))
	UL = *(*int32)(unsafe.Add(a, uint32(UJ)+uint32(_consts[42])))
	if aNe != aNf {
		goto ws
	}
	aNg = m.Env.PyDict_SetItem(m, dJ, UL, UK)
	a = m.M
	UM = aNg
wt:
	qD = 0
	if qD <= UM {
		goto wu
	}
	apE = 422
	apF = qD
	goto wr
ws:
	aNh = m.Env.PyObject_SetItem(m, dJ, UL, UK)
	a = m.M
	UM = aNh
	goto wt
wu:
	aNi = m.G1
	aNj = *(*int32)(unsafe.Add(a, uint32(aNi)+uint32(_consts[219])))
	js = Fn8130(m, hK, aNj, fj, dJ)
	a = m.M
	if js == 0 {
		r6 = qD
		goto aG
	}
	aNk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, js)
	a = m.M
	UN = m.G1
	aNl = *(*int32)(unsafe.Add(a, uint32(UN)+uint32(_consts[1])))
	aNm = *(*int32)(unsafe.Add(a, uint32(UN)+uint32(_consts[219])))
	aNn = m.Env.PyDict_SetItem(m, aNl, aNm, js)
	a = m.M
	if !(0 <= aNn) {
		r6 = js
		goto aG
	}
	UO = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < UO {
		goto iA
	}
	UP = UO + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = UP
	if UP != 0 {
		goto iA
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
iA:
	UQ = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < UQ {
		goto iB
	}
	UR = UQ + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = UR
	if UR != 0 {
		goto iB
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
iB:
	US = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < US {
		goto iC
	}
	UT = US + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = UT
	if UT != 0 {
		goto iC
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
iC:
	UU = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < UU {
		goto iD
	}
	UV = UU + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = UV
	if UV != 0 {
		goto iD
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
iD:
	aNo = m.G1
	aNp = *(*int32)(unsafe.Add(a, uint32(aNo)+uint32(_consts[56])))
	lb = Fn8127(m, aNp)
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
	UW = *(*int32)(unsafe.Add(a, uint32(lb)))
	if 1073741823 < UW {
		goto iE
	}
	UX = UW + -1
	*(*int32)(unsafe.Add(a, uint32(lb))) = UX
	if UX != 0 {
		goto iE
	}
	m.Env.X_Py_Dealloc(m, lb)
	a = m.M
iE:
	UY = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < UY {
		goto wv
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = UY + 1
wv:
	UZ = 425
	dL = Fn8131(m, dK)
	a = m.M
	if dL == 0 {
		iG = dK
		j5 = UZ
		goto v
	}
	U0 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < U0 {
		goto iF
	}
	U1 = U0 + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = U1
	if U1 != 0 {
		goto iF
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
iF:
	ew = Fn8132(m, dL)
	a = m.M
	if ew != 0 {
		goto ww
	}
	U2 = 0
	qE = U2
	qF = U2
iG:
	c = 0
	d = dK
	e = UZ
	f = qE
	g = qF
	h = dL
	goto a
iH:
	U5 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < U5 {
		goto iI
	}
	U6 = U5 + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = U6
	if U6 != 0 {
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
	U3 = m.G1
	U4 = *(*int32)(unsafe.Add(a, uint32(U3)+uint32(_consts[222])))
	aNq = *(*int32)(unsafe.Add(a, uint32(U3)+uint32(_consts[37])))
	X = Fn8129(m, ew, dL, U4, U4, aNq)
	a = m.M
	if X == 0 {
		qE = 0
		qF = ew
		goto iG
	}
	if dL == dK {
		goto iH
	}
	aNr = m.G1
	aNs = m.Env.PyDict_SetItemString(m, X, aNr+79956, dK)
	a = m.M
	if 0 <= aNs {
		goto iH
	}
	qE = X
	qF = ew
	goto iG
wx:
	aNt = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aNu = m.G10
	U7 = m.G1
	U8 = *(*int32)(unsafe.Add(a, uint32(U7)+uint32(_consts[223])))
	U9 = *(*int32)(unsafe.Add(a, uint32(U7)+uint32(_consts[40])))
	if aNt != aNu {
		goto wy
	}
	aNv = m.Env.PyDict_SetItem(m, X, U9, U8)
	a = m.M
	Va = aNv
wz:
	if 0 <= Va {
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
	aNw = m.Env.PyObject_SetItem(m, X, U9, U8)
	a = m.M
	Va = aNw
	goto wz
wA:
	aNx = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aNy = m.G10
	Vb = m.G1
	Vc = *(*int32)(unsafe.Add(a, uint32(Vb)+uint32(_consts[224])))
	Vd = *(*int32)(unsafe.Add(a, uint32(Vb)+uint32(_consts[42])))
	if aNx != aNy {
		goto wB
	}
	aNz = m.Env.PyDict_SetItem(m, X, Vd, Vc)
	a = m.M
	Ve = aNz
wC:
	if 0 <= Ve {
		goto wD
	}
	ov = 427
	goto aH
wB:
	aNA = m.Env.PyObject_SetItem(m, X, Vd, Vc)
	a = m.M
	Ve = aNA
	goto wC
wD:
	hM = m.Env.PyDict_New(m)
	a = m.M
	if hM == 0 {
		ov = 429
		goto aH
	}
	Vf = m.G1
	aNB = *(*int32)(unsafe.Add(a, uint32(Vf)+uint32(_consts[225])))
	aNC = *(*int32)(unsafe.Add(a, uint32(Vf)+uint32(_consts[204])))
	aND = m.Env.PyDict_SetItem(m, hM, aNB, aNC)
	a = m.M
	if aND < 0 {
		goto aI
	}
	Vg = m.G1
	aNE = *(*int32)(unsafe.Add(a, uint32(Vg)+uint32(_consts[34])))
	aNF = *(*int32)(unsafe.Add(a, uint32(Vg)+uint32(_consts[44])))
	aNG = m.Env.PyDict_SetItem(m, hM, aNE, aNF)
	a = m.M
	if aNG < 0 {
		goto aI
	}
	m2 = m.G1
	aNH = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[226])))
	aNI = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[37])))
	aNJ = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[1])))
	aNK = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[227])))
	g1 = Fn8128(m, m2+762032, aNH, aNI, aNJ, aNK)
	a = m.M
	if g1 == 0 {
		goto aI
	}
	aNL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g1)
	a = m.M
	aNM = m.Env.PyList_Append(m, hL, g1)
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
	aNN = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aNO = m.G10
	aNP = m.G1
	Vh = *(*int32)(unsafe.Add(a, uint32(aNP)+uint32(_consts[47])))
	if aNN != aNO {
		goto wE
	}
	aNQ = m.Env.PyDict_SetItem(m, X, Vh, g1)
	a = m.M
	Vi = aNQ
wF:
	if 0 <= Vi {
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
	aNR = m.Env.PyObject_SetItem(m, X, Vh, g1)
	a = m.M
	Vi = aNR
	goto wF
wG:
	Vj = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < Vj {
		goto iJ
	}
	Vk = Vj + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = Vk
	if Vk != 0 {
		goto iJ
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
iJ:
	aNS = m.G1
	aNT = *(*int32)(unsafe.Add(a, uint32(aNS)+uint32(_consts[222])))
	is = Fn8130(m, ew, aNT, dL, X)
	a = m.M
	if is == 0 {
		ov = 425
		goto aH
	}
	aNU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, is)
	a = m.M
	Fn8133(m, hL, is)
	a = m.M
	Vl = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < Vl {
		goto iK
	}
	Vm = Vl + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = Vm
	if Vm != 0 {
		goto iK
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
iK:
	Vn = m.G1
	aNV = *(*int32)(unsafe.Add(a, uint32(Vn)+uint32(_consts[1])))
	aNW = *(*int32)(unsafe.Add(a, uint32(Vn)+uint32(_consts[222])))
	aNX = m.Env.PyDict_SetItem(m, aNV, aNW, is)
	a = m.M
	if !(0 <= aNX) {
		t = is
		u = 425
		v = X
		w = ew
		x = dL
		goto d
	}
	Vo = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < Vo {
		goto iL
	}
	Vp = Vo + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = Vp
	if Vp != 0 {
		goto iL
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
iL:
	Vq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Vq {
		goto iM
	}
	Vr = Vq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = Vr
	if Vr != 0 {
		goto iM
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
iM:
	Vs = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < Vs {
		goto iN
	}
	Vt = Vs + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = Vt
	if Vt != 0 {
		goto iN
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
iN:
	Vu = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < Vu {
		goto iO
	}
	Vv = Vu + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = Vv
	if Vv != 0 {
		goto iO
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
iO:
	aNY = m.G1
	aNZ = *(*int32)(unsafe.Add(a, uint32(aNY)+uint32(_consts[55])))
	lc = Fn8127(m, aNZ)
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
	Vw = *(*int32)(unsafe.Add(a, uint32(lc)))
	if 1073741823 < Vw {
		goto iP
	}
	Vx = Vw + -1
	*(*int32)(unsafe.Add(a, uint32(lc))) = Vx
	if Vx != 0 {
		goto iP
	}
	m.Env.X_Py_Dealloc(m, lc)
	a = m.M
iP:
	Vy = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < Vy {
		goto wH
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = Vy + 1
wH:
	fk = Fn8131(m, a6)
	a = m.M
	if fk == 0 {
		y = 0
		z = b
		A = 433
		B = a6
		C = a6
		goto e
	}
	Vz = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < Vz {
		goto iQ
	}
	VA = Vz + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = VA
	if VA != 0 {
		goto iQ
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
iQ:
	hN = Fn8132(m, fk)
	a = m.M
	if hN == 0 {
		cC = 433
		cD = fk
		cE = a6
		goto i
	}
	VB = m.G1
	VC = *(*int32)(unsafe.Add(a, uint32(VB)+uint32(_consts[228])))
	aN0 = *(*int32)(unsafe.Add(a, uint32(VB)+uint32(_consts[37])))
	fY = Fn8129(m, hN, fk, VC, VC, aN0)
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
	aN1 = m.G1
	aN2 = m.Env.PyDict_SetItemString(m, fY, aN1+79956, a6)
	a = m.M
	if aN2 < 0 {
		apB = a6
		goto iR
	}
wI:
	VD = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < VD {
		goto iS
	}
	VE = VD + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = VE
	if VE != 0 {
		goto iS
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
iS:
	aN3 = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	aN4 = m.G10
	VF = m.G1
	VG = *(*int32)(unsafe.Add(a, uint32(VF)+uint32(_consts[229])))
	VH = *(*int32)(unsafe.Add(a, uint32(VF)+uint32(_consts[42])))
	if aN3 != aN4 {
		goto wJ
	}
	aN5 = m.Env.PyDict_SetItem(m, fY, VH, VG)
	a = m.M
	VI = aN5
wK:
	qG = 0
	if qG <= VI {
		goto wL
	}
	apC = 434
	apD = qG
wM:
	t = fY
	u = apC
	v = fk
	w = apD
	x = hN
	goto d
iR:
	apC = 433
	apD = apB
	goto wM
wJ:
	aN6 = m.Env.PyObject_SetItem(m, fY, VH, VG)
	a = m.M
	VI = aN6
	goto wK
wL:
	aN7 = m.G1
	aN8 = *(*int32)(unsafe.Add(a, uint32(aN7)+uint32(_consts[228])))
	jt = Fn8130(m, hN, aN8, fk, fY)
	a = m.M
	if jt == 0 {
		apB = qG
		goto iR
	}
	aN9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jt)
	a = m.M
	VJ = m.G1
	aOa = *(*int32)(unsafe.Add(a, uint32(VJ)+uint32(_consts[1])))
	aOb = *(*int32)(unsafe.Add(a, uint32(VJ)+uint32(_consts[228])))
	aOc = m.Env.PyDict_SetItem(m, aOa, aOb, jt)
	a = m.M
	if !(0 <= aOc) {
		t = fY
		u = 433
		v = fk
		w = jt
		x = hN
		goto d
	}
	VK = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < VK {
		goto iT
	}
	VL = VK + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = VL
	if VL != 0 {
		goto iT
	}
	m.Env.X_Py_Dealloc(m, jt)
	a = m.M
iT:
	VM = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < VM {
		goto iU
	}
	VN = VM + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = VN
	if VN != 0 {
		goto iU
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
iU:
	VO = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < VO {
		goto iV
	}
	VP = VO + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = VP
	if VP != 0 {
		goto iV
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
iV:
	VQ = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < VQ {
		goto iW
	}
	VR = VQ + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = VR
	if VR != 0 {
		goto iW
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
iW:
	aOd = m.G1
	aOe = *(*int32)(unsafe.Add(a, uint32(aOd)+uint32(_consts[56])))
	ld = Fn8127(m, aOe)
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
	VS = *(*int32)(unsafe.Add(a, uint32(ld)))
	if 1073741823 < VS {
		goto iX
	}
	VT = VS + -1
	*(*int32)(unsafe.Add(a, uint32(ld))) = VT
	if VT != 0 {
		goto iX
	}
	m.Env.X_Py_Dealloc(m, ld)
	a = m.M
iX:
	VU = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < VU {
		goto wN
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = VU + 1
wN:
	ex = Fn8131(m, a7)
	a = m.M
	if ex == 0 {
		VV = 0
		t = VV
		u = 437
		v = a7
		w = VV
		x = a7
		goto d
	}
	VW = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < VW {
		goto iY
	}
	VX = VW + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = VX
	if VX != 0 {
		goto iY
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
iY:
	g2 = Fn8132(m, ex)
	a = m.M
	if g2 == 0 {
		E = ex
		F = b
		G = 437
		H = a7
		goto f
	}
	VY = m.G1
	VZ = *(*int32)(unsafe.Add(a, uint32(VY)+uint32(_consts[230])))
	aOf = *(*int32)(unsafe.Add(a, uint32(VY)+uint32(_consts[37])))
	c1 = Fn8129(m, g2, ex, VZ, VZ, aOf)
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
	aOg = m.G1
	aOh = m.Env.PyDict_SetItemString(m, c1, aOg+79956, a7)
	a = m.M
	if !(0 <= aOh) {
		t = ex
		u = 437
		v = g2
		w = c1
		x = a7
		goto d
	}
wO:
	V0 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < V0 {
		goto iZ
	}
	V1 = V0 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = V1
	if V1 != 0 {
		goto iZ
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
iZ:
	aOi = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	aOj = m.G10
	V2 = m.G1
	V3 = *(*int32)(unsafe.Add(a, uint32(V2)+uint32(_consts[231])))
	V4 = *(*int32)(unsafe.Add(a, uint32(V2)+uint32(_consts[40])))
	if aOi != aOj {
		goto wP
	}
	aOk = m.Env.PyDict_SetItem(m, c1, V4, V3)
	a = m.M
	V5 = aOk
wQ:
	if 0 <= V5 {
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
	aOl = m.Env.PyObject_SetItem(m, c1, V4, V3)
	a = m.M
	V5 = aOl
	goto wQ
wR:
	aOm = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	aOn = m.G10
	V6 = m.G1
	V7 = *(*int32)(unsafe.Add(a, uint32(V6)+uint32(_consts[229])))
	V8 = *(*int32)(unsafe.Add(a, uint32(V6)+uint32(_consts[42])))
	if aOm != aOn {
		goto wS
	}
	aOo = m.Env.PyDict_SetItem(m, c1, V8, V7)
	a = m.M
	V9 = aOo
wT:
	if 0 <= V9 {
		goto wU
	}
	r5 = 439
	goto i0
wS:
	aOp = m.Env.PyObject_SetItem(m, c1, V8, V7)
	a = m.M
	V9 = aOp
	goto wT
wU:
	aOq = m.G1
	aOr = *(*int32)(unsafe.Add(a, uint32(aOq)+uint32(_consts[230])))
	ju = Fn8130(m, g2, aOr, ex, c1)
	a = m.M
	if ju == 0 {
		r5 = 437
		goto i0
	}
	aOs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ju)
	a = m.M
	Wa = m.G1
	aOt = *(*int32)(unsafe.Add(a, uint32(Wa)+uint32(_consts[1])))
	aOu = *(*int32)(unsafe.Add(a, uint32(Wa)+uint32(_consts[230])))
	aOv = m.Env.PyDict_SetItem(m, aOt, aOu, ju)
	a = m.M
	if !(0 <= aOv) {
		t = ex
		u = 437
		v = g2
		w = c1
		x = ju
		goto d
	}
	Wb = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < Wb {
		goto i1
	}
	Wc = Wb + -1
	*(*int32)(unsafe.Add(a, uint32(ju))) = Wc
	if Wc != 0 {
		goto i1
	}
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
i1:
	Wd = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < Wd {
		goto i2
	}
	We = Wd + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = We
	if We != 0 {
		goto i2
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
i2:
	Wf = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < Wf {
		goto i3
	}
	Wg = Wf + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = Wg
	if Wg != 0 {
		goto i3
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
i3:
	Wh = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < Wh {
		goto i4
	}
	Wi = Wh + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = Wi
	if Wi != 0 {
		goto i4
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
i4:
	aOw = m.G1
	aOx = *(*int32)(unsafe.Add(a, uint32(aOw)+uint32(_consts[56])))
	le = Fn8127(m, aOx)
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
	Wj = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < Wj {
		goto i5
	}
	Wk = Wj + -1
	*(*int32)(unsafe.Add(a, uint32(le))) = Wk
	if Wk != 0 {
		goto i5
	}
	m.Env.X_Py_Dealloc(m, le)
	a = m.M
i5:
	Wl = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < Wl {
		goto wV
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = Wl + 1
wV:
	c2 = Fn8131(m, b7)
	a = m.M
	if c2 != 0 {
		goto wW
	}
	apz = 442
	r4 = b7
	apA = 0
wX:
	t = r4
	u = apz
	v = r4
	w = apA
	x = 0
	goto d
wW:
	Wm = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < Wm {
		goto i6
	}
	Wn = Wm + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = Wn
	if Wn != 0 {
		goto i6
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
i6:
	fl = Fn8132(m, c2)
	a = m.M
	if fl == 0 {
		cC = 442
		cD = b7
		cE = c2
		goto i
	}
	Wo = m.G1
	Wp = *(*int32)(unsafe.Add(a, uint32(Wo)+uint32(_consts[232])))
	aOy = *(*int32)(unsafe.Add(a, uint32(Wo)+uint32(_consts[37])))
	af = Fn8129(m, fl, c2, Wp, Wp, aOy)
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
	aOz = m.G1
	aOA = m.Env.PyDict_SetItemString(m, af, aOz+79956, b7)
	a = m.M
	if aOA < 0 {
		WH = b7
		goto i7
	}
wY:
	Wq = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < Wq {
		goto i8
	}
	Wr = Wq + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = Wr
	if Wr != 0 {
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
	aO2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, it)
	a = m.M
	Fn8133(m, fm, it)
	a = m.M
	WI = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < WI {
		goto i9
	}
	WJ = WI + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = WJ
	if WJ != 0 {
		goto i9
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
i9:
	WK = 0
	WL = m.G1
	aO3 = *(*int32)(unsafe.Add(a, uint32(WL)+uint32(_consts[1])))
	aO4 = *(*int32)(unsafe.Add(a, uint32(WL)+uint32(_consts[232])))
	aO5 = m.Env.PyDict_SetItem(m, aO3, aO4, it)
	a = m.M
	if WK <= aO5 {
		goto w1
	}
	j = fl
	k = 0
	i = it
	l = 442
	n = WK
	o = c2
	p = af
	goto b
i7:
	ot = 442
	ou = WH
	goto O
wZ:
	aOB = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aOC = m.G10
	Ws = m.G1
	Wt = *(*int32)(unsafe.Add(a, uint32(Ws)+uint32(_consts[233])))
	Wu = *(*int32)(unsafe.Add(a, uint32(Ws)+uint32(_consts[40])))
	if aOB != aOC {
		goto w2
	}
	aOD = m.Env.PyDict_SetItem(m, af, Wu, Wt)
	a = m.M
	Wv = aOD
w3:
	if 0 <= Wv {
		goto w4
	}
	ot = 443
	ou = fm
	goto O
w2:
	aOE = m.Env.PyObject_SetItem(m, af, Wu, Wt)
	a = m.M
	Wv = aOE
	goto w3
w4:
	aOF = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aOG = m.G10
	Ww = m.G1
	Wx = *(*int32)(unsafe.Add(a, uint32(Ww)+uint32(_consts[234])))
	Wy = *(*int32)(unsafe.Add(a, uint32(Ww)+uint32(_consts[42])))
	if aOF != aOG {
		goto w5
	}
	aOH = m.Env.PyDict_SetItem(m, af, Wy, Wx)
	a = m.M
	Wz = aOH
w6:
	if 0 <= Wz {
		goto w7
	}
	ot = 444
	ou = fm
	goto O
w5:
	aOI = m.Env.PyObject_SetItem(m, af, Wy, Wx)
	a = m.M
	Wz = aOI
	goto w6
w7:
	hO = m.Env.PyDict_New(m)
	a = m.M
	if hO == 0 {
		ot = 446
		ou = fm
		goto O
	}
	WA = m.G1
	aOJ = *(*int32)(unsafe.Add(a, uint32(WA)+uint32(_consts[235])))
	aOK = *(*int32)(unsafe.Add(a, uint32(WA)+uint32(_consts[152])))
	aOL = m.Env.PyDict_SetItem(m, hO, aOJ, aOK)
	a = m.M
	if aOL < 0 {
		goto aK
	}
	WB = m.G1
	aOM = *(*int32)(unsafe.Add(a, uint32(WB)+uint32(_consts[34])))
	aON = *(*int32)(unsafe.Add(a, uint32(WB)+uint32(_consts[44])))
	aOO = m.Env.PyDict_SetItem(m, hO, aOM, aON)
	a = m.M
	if aOO < 0 {
		goto aK
	}
	m4 = m.G1
	aOP = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[236])))
	aOQ = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[37])))
	aOR = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[1])))
	aOS = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[237])))
	g3 = Fn8128(m, m4+762048, aOP, aOQ, aOR, aOS)
	a = m.M
	if g3 == 0 {
		goto aK
	}
	aOT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g3)
	a = m.M
	aOU = m.Env.PyList_Append(m, fm, g3)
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
	aOV = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aOW = m.G10
	aOX = m.G1
	WC = *(*int32)(unsafe.Add(a, uint32(aOX)+uint32(_consts[47])))
	if aOV != aOW {
		goto w8
	}
	aOY = m.Env.PyDict_SetItem(m, af, WC, g3)
	a = m.M
	WD = aOY
w9:
	WE = 0
	if WE <= WD {
		goto xa
	}
	j = fl
	k = WE
	i = g3
	l = 446
	n = fm
	o = c2
	p = af
	goto b
w8:
	aOZ = m.Env.PyObject_SetItem(m, af, WC, g3)
	a = m.M
	WD = aOZ
	goto w9
xa:
	WF = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < WF {
		goto ja
	}
	WG = WF + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = WG
	if WG != 0 {
		goto ja
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
ja:
	aO0 = m.G1
	aO1 = *(*int32)(unsafe.Add(a, uint32(aO0)+uint32(_consts[232])))
	it = Fn8130(m, fl, aO1, c2, af)
	a = m.M
	if it != 0 {
		goto w0
	}
	WH = fm
	goto i7
w1:
	WM = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < WM {
		goto jb
	}
	WN = WM + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = WN
	if WN != 0 {
		goto jb
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
jb:
	WO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < WO {
		goto jc
	}
	WP = WO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = WP
	if WP != 0 {
		goto jc
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
jc:
	WQ = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < WQ {
		goto jd
	}
	WR = WQ + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = WR
	if WR != 0 {
		goto jd
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
jd:
	WS = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < WS {
		goto je
	}
	WT = WS + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = WT
	if WT != 0 {
		goto je
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
je:
	aO6 = m.G1
	aO7 = *(*int32)(unsafe.Add(a, uint32(aO6)+uint32(_consts[56])))
	lf = Fn8127(m, aO7)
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
	apx = 0
	apy = lf
xc:
	y = apx
	z = b
	A = 450
	B = apy
	C = 0
	goto e
xb:
	WU = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < WU {
		goto jf
	}
	WV = WU + -1
	*(*int32)(unsafe.Add(a, uint32(lf))) = WV
	if WV != 0 {
		goto jf
	}
	m.Env.X_Py_Dealloc(m, lf)
	a = m.M
jf:
	WW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < WW {
		goto xd
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = WW + 1
xd:
	b8 = Fn8131(m, a8)
	a = m.M
	if b8 == 0 {
		apx = a8
		apy = a8
		goto xc
	}
	WX = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < WX {
		goto jg
	}
	WY = WX + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = WY
	if WY != 0 {
		goto jg
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
jg:
	ey = Fn8132(m, b8)
	a = m.M
	if ey == 0 {
		E = a8
		F = b
		G = 450
		H = b8
		goto f
	}
	WZ = m.G1
	W0 = *(*int32)(unsafe.Add(a, uint32(WZ)+uint32(_consts[238])))
	aO8 = *(*int32)(unsafe.Add(a, uint32(WZ)+uint32(_consts[37])))
	Y = Fn8129(m, ey, b8, W0, W0, aO8)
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
	W1 = 0
	aO9 = m.G1
	aPa = m.Env.PyDict_SetItemString(m, Y, aO9+79956, a8)
	a = m.M
	if !(W1 <= aPa) {
		j = a8
		k = 0
		i = Y
		l = 450
		n = W1
		o = ey
		p = b8
		goto b
	}
xe:
	W2 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < W2 {
		goto jh
	}
	W3 = W2 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = W3
	if W3 != 0 {
		goto jh
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
jh:
	qI = 0
	g4 = m.Env.PyList_New(m, qI)
	a = m.M
	if g4 == qI {
		apw = qI
		goto ji
	}
	aPb = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aPc = m.G10
	W4 = m.G1
	W5 = *(*int32)(unsafe.Add(a, uint32(W4)+uint32(_consts[239])))
	W6 = *(*int32)(unsafe.Add(a, uint32(W4)+uint32(_consts[40])))
	if aPb != aPc {
		goto xf
	}
	aPd = m.Env.PyDict_SetItem(m, Y, W6, W5)
	a = m.M
	W7 = aPd
xg:
	W8 = 0
	if W8 <= W7 {
		goto xh
	}
	r2 = 451
	r3 = W8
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
	iA = apw
	iB = Y
	iC = 450
	iD = ey
	iE = b8
	goto t
xf:
	aPe = m.Env.PyObject_SetItem(m, Y, W6, W5)
	a = m.M
	W7 = aPe
	goto xg
xh:
	aPf = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aPg = m.G10
	W9 = m.G1
	Xa = *(*int32)(unsafe.Add(a, uint32(W9)+uint32(_consts[240])))
	Xb = *(*int32)(unsafe.Add(a, uint32(W9)+uint32(_consts[42])))
	if aPf != aPg {
		goto xi
	}
	aPh = m.Env.PyDict_SetItem(m, Y, Xb, Xa)
	a = m.M
	Xc = aPh
xj:
	qJ = 0
	if qJ <= Xc {
		goto xk
	}
	r2 = 452
	r3 = qJ
	goto jj
xi:
	aPi = m.Env.PyObject_SetItem(m, Y, Xb, Xa)
	a = m.M
	Xc = aPi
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
	Xd = 0
	Xe = m.G1
	aPj = *(*int32)(unsafe.Add(a, uint32(Xe)+uint32(_consts[241])))
	aPk = *(*int32)(unsafe.Add(a, uint32(Xe)+uint32(_consts[152])))
	aPl = m.Env.PyDict_SetItem(m, hP, aPj, aPk)
	a = m.M
	if aPl < Xd {
		r1 = Xd
		goto aM
	}
	qK = 0
	Xf = m.G1
	aPm = *(*int32)(unsafe.Add(a, uint32(Xf)+uint32(_consts[34])))
	aPn = *(*int32)(unsafe.Add(a, uint32(Xf)+uint32(_consts[44])))
	aPo = m.Env.PyDict_SetItem(m, hP, aPm, aPn)
	a = m.M
	if aPo < qK {
		r1 = qK
		goto aM
	}
	m6 = m.G1
	aPp = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[242])))
	aPq = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[37])))
	aPr = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[1])))
	aPs = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[243])))
	g5 = Fn8128(m, m6+762064, aPp, aPq, aPr, aPs)
	a = m.M
	if g5 == 0 {
		r1 = qK
		goto aM
	}
	aPt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g5)
	a = m.M
	aPu = m.Env.PyList_Append(m, g4, g5)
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
	aPv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aPw = m.G10
	aPx = m.G1
	Xg = *(*int32)(unsafe.Add(a, uint32(aPx)+uint32(_consts[47])))
	if aPv != aPw {
		goto xl
	}
	aPy = m.Env.PyDict_SetItem(m, Y, Xg, g5)
	a = m.M
	Xh = aPy
xm:
	if 0 <= Xh {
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
	aPz = m.Env.PyObject_SetItem(m, Y, Xg, g5)
	a = m.M
	Xh = aPz
	goto xm
xn:
	Xi = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < Xi {
		goto jk
	}
	Xj = Xi + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = Xj
	if Xj != 0 {
		goto jk
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
jk:
	aPA = m.G1
	aPB = *(*int32)(unsafe.Add(a, uint32(aPA)+uint32(_consts[238])))
	iu = Fn8130(m, ey, aPB, b8, Y)
	a = m.M
	if iu == 0 {
		r2 = 450
		r3 = 0
		goto jj
	}
	aPC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iu)
	a = m.M
	Fn8133(m, g4, iu)
	a = m.M
	Xk = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < Xk {
		goto jl
	}
	Xl = Xk + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = Xl
	if Xl != 0 {
		goto jl
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
jl:
	Xm = m.G1
	aPD = *(*int32)(unsafe.Add(a, uint32(Xm)+uint32(_consts[1])))
	aPE = *(*int32)(unsafe.Add(a, uint32(Xm)+uint32(_consts[238])))
	aPF = m.Env.PyDict_SetItem(m, aPD, aPE, iu)
	a = m.M
	if aPF < 0 {
		apw = iu
		goto ji
	}
	Xn = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < Xn {
		goto jm
	}
	Xo = Xn + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = Xo
	if Xo != 0 {
		goto jm
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
jm:
	Xp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Xp {
		goto jn
	}
	Xq = Xp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Xq
	if Xq != 0 {
		goto jn
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
jn:
	Xr = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < Xr {
		goto jo
	}
	Xs = Xr + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = Xs
	if Xs != 0 {
		goto jo
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
jo:
	Xt = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < Xt {
		goto jp
	}
	Xu = Xt + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = Xu
	if Xu != 0 {
		goto jp
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
jp:
	aPG = m.G1
	aPH = *(*int32)(unsafe.Add(a, uint32(aPG)+uint32(_consts[56])))
	lg = Fn8127(m, aPH)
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
	Xv = *(*int32)(unsafe.Add(a, uint32(lg)))
	if 1073741823 < Xv {
		goto jq
	}
	Xw = Xv + -1
	*(*int32)(unsafe.Add(a, uint32(lg))) = Xw
	if Xw != 0 {
		goto jq
	}
	m.Env.X_Py_Dealloc(m, lg)
	a = m.M
jq:
	Xx = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Xx {
		goto xo
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = Xx + 1
xo:
	ba = Fn8131(m, a9)
	a = m.M
	if ba == 0 {
		y = 0
		z = b
		A = 458
		B = a9
		C = a9
		goto e
	}
	Xy = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Xy {
		goto jr
	}
	Xz = Xy + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = Xz
	if Xz != 0 {
		goto jr
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
jr:
	dM = Fn8132(m, ba)
	a = m.M
	if dM == 0 {
		XA = 0
		lX = XA
		lY = ba
		lZ = 458
		l1 = a9
		l2 = XA
		goto B
	}
	XB = m.G1
	XC = *(*int32)(unsafe.Add(a, uint32(XB)+uint32(_consts[244])))
	aPI = *(*int32)(unsafe.Add(a, uint32(XB)+uint32(_consts[37])))
	V = Fn8129(m, dM, ba, XC, XC, aPI)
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
	aPJ = m.G1
	aPK = m.Env.PyDict_SetItemString(m, V, aPJ+79956, a9)
	a = m.M
	if !(0 <= aPK) {
		iA = V
		iB = ba
		iC = 458
		iD = a9
		iE = dM
		goto t
	}
xp:
	XD = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < XD {
		goto js
	}
	XE = XD + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = XE
	if XE != 0 {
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
	aPL = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aPM = m.G10
	XF = m.G1
	XG = *(*int32)(unsafe.Add(a, uint32(XF)+uint32(_consts[245])))
	XH = *(*int32)(unsafe.Add(a, uint32(XF)+uint32(_consts[40])))
	if aPL != aPM {
		goto xq
	}
	aPN = m.Env.PyDict_SetItem(m, V, XH, XG)
	a = m.M
	XI = aPN
xr:
	XJ = 0
	if XJ <= XI {
		goto xs
	}
	rZ = 459
	r0 = XJ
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
	aPO = m.Env.PyObject_SetItem(m, V, XH, XG)
	a = m.M
	XI = aPO
	goto xr
xs:
	aPP = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aPQ = m.G10
	XK = m.G1
	XL = *(*int32)(unsafe.Add(a, uint32(XK)+uint32(_consts[246])))
	XM = *(*int32)(unsafe.Add(a, uint32(XK)+uint32(_consts[42])))
	if aPP != aPQ {
		goto xt
	}
	aPR = m.Env.PyDict_SetItem(m, V, XM, XL)
	a = m.M
	XN = aPR
xu:
	qL = 0
	if qL <= XN {
		goto xv
	}
	rZ = 460
	r0 = qL
	goto jt
xt:
	aPS = m.Env.PyObject_SetItem(m, V, XM, XL)
	a = m.M
	XN = aPS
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
	XO = m.G1
	aPT = *(*int32)(unsafe.Add(a, uint32(XO)+uint32(_consts[247])))
	aPU = *(*int32)(unsafe.Add(a, uint32(XO)+uint32(_consts[152])))
	aPV = m.Env.PyDict_SetItem(m, hQ, aPT, aPU)
	a = m.M
	if aPV < 0 {
		goto aO
	}
	XP = m.G1
	aPW = *(*int32)(unsafe.Add(a, uint32(XP)+uint32(_consts[34])))
	aPX = *(*int32)(unsafe.Add(a, uint32(XP)+uint32(_consts[44])))
	aPY = m.Env.PyDict_SetItem(m, hQ, aPW, aPX)
	a = m.M
	if aPY < 0 {
		goto aO
	}
	m8 = m.G1
	aPZ = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[248])))
	aP0 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[37])))
	aP1 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[1])))
	aP2 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[249])))
	g7 = Fn8128(m, m8+762080, aPZ, aP0, aP1, aP2)
	a = m.M
	if g7 == 0 {
		goto aO
	}
	aP3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g7)
	a = m.M
	aP4 = m.Env.PyList_Append(m, g6, g7)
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
	aP5 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aP6 = m.G10
	aP7 = m.G1
	XQ = *(*int32)(unsafe.Add(a, uint32(aP7)+uint32(_consts[47])))
	if aP5 != aP6 {
		goto xw
	}
	aP8 = m.Env.PyDict_SetItem(m, V, XQ, g7)
	a = m.M
	XR = aP8
xx:
	if 0 <= XR {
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
	aP9 = m.Env.PyObject_SetItem(m, V, XQ, g7)
	a = m.M
	XR = aP9
	goto xx
xy:
	XS = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < XS {
		goto ju
	}
	XT = XS + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = XT
	if XT != 0 {
		goto ju
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
ju:
	aQa = m.G1
	aQb = *(*int32)(unsafe.Add(a, uint32(aQa)+uint32(_consts[244])))
	iv = Fn8130(m, dM, aQb, ba, V)
	a = m.M
	if iv == 0 {
		rZ = 458
		r0 = 0
		goto jt
	}
	aQc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iv)
	a = m.M
	Fn8133(m, g6, iv)
	a = m.M
	XU = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < XU {
		goto jv
	}
	XV = XU + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = XV
	if XV != 0 {
		goto jv
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
jv:
	XW = m.G1
	aQd = *(*int32)(unsafe.Add(a, uint32(XW)+uint32(_consts[1])))
	aQe = *(*int32)(unsafe.Add(a, uint32(XW)+uint32(_consts[244])))
	aQf = m.Env.PyDict_SetItem(m, aQd, aQe, iv)
	a = m.M
	if !(0 <= aQf) {
		XX = 0
		j = XX
		k = V
		i = ba
		l = 458
		n = iv
		o = XX
		p = dM
		goto b
	}
	XY = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < XY {
		goto jw
	}
	XZ = XY + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = XZ
	if XZ != 0 {
		goto jw
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
jw:
	X0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < X0 {
		goto jx
	}
	X1 = X0 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = X1
	if X1 != 0 {
		goto jx
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
jx:
	X2 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < X2 {
		goto jy
	}
	X3 = X2 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = X3
	if X3 != 0 {
		goto jy
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
jy:
	X4 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < X4 {
		goto jz
	}
	X5 = X4 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = X5
	if X5 != 0 {
		goto jz
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
jz:
	aQg = m.G1
	aQh = *(*int32)(unsafe.Add(a, uint32(aQg)+uint32(_consts[56])))
	lh = Fn8127(m, aQh)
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
	X6 = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < X6 {
		goto jB
	}
	X7 = X6 + -1
	*(*int32)(unsafe.Add(a, uint32(lh))) = X7
	if X7 != 0 {
		goto jB
	}
	m.Env.X_Py_Dealloc(m, lh)
	a = m.M
jB:
	X8 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < X8 {
		goto xA
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = X8 + 1
xA:
	dN = Fn8131(m, bb)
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
	X9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < X9 {
		goto jC
	}
	Ya = X9 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = Ya
	if Ya != 0 {
		goto jC
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
jC:
	fZ = Fn8132(m, dN)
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
	Yb = m.G1
	Yc = *(*int32)(unsafe.Add(a, uint32(Yb)+uint32(_consts[250])))
	aQi = *(*int32)(unsafe.Add(a, uint32(Yb)+uint32(_consts[37])))
	ez = Fn8129(m, fZ, dN, Yc, Yc, aQi)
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
	aQj = m.G1
	aQk = m.Env.PyDict_SetItemString(m, ez, aQj+79956, bb)
	a = m.M
	if !(0 <= aQk) {
		d0 = dN
		d1 = fZ
		d2 = 466
		d3 = ez
		d4 = bb
		goto l
	}
xB:
	Yd = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < Yd {
		goto jD
	}
	Ye = Yd + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = Ye
	if Ye != 0 {
		goto jD
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
jD:
	aQl = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	aQm = m.G10
	Yf = m.G1
	Yg = *(*int32)(unsafe.Add(a, uint32(Yf)+uint32(_consts[251])))
	Yh = *(*int32)(unsafe.Add(a, uint32(Yf)+uint32(_consts[42])))
	if aQl != aQm {
		goto xC
	}
	aQn = m.Env.PyDict_SetItem(m, ez, Yh, Yg)
	a = m.M
	Yi = aQn
xD:
	qN = 0
	if qN <= Yi {
		goto xE
	}
	j6 = dN
	j7 = fZ
	j8 = 467
	j9 = ez
	ka = qN
	goto u
xC:
	aQo = m.Env.PyObject_SetItem(m, ez, Yh, Yg)
	a = m.M
	Yi = aQo
	goto xD
xE:
	aQp = m.G1
	aQq = *(*int32)(unsafe.Add(a, uint32(aQp)+uint32(_consts[250])))
	jv = Fn8130(m, fZ, aQq, dN, ez)
	a = m.M
	if jv == 0 {
		ow = dN
		ox = fZ
		oy = 466
		oz = ez
		oA = qN
		goto N
	}
	aQr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jv)
	a = m.M
	Yj = m.G1
	aQs = *(*int32)(unsafe.Add(a, uint32(Yj)+uint32(_consts[1])))
	aQt = *(*int32)(unsafe.Add(a, uint32(Yj)+uint32(_consts[250])))
	aQu = m.Env.PyDict_SetItem(m, aQs, aQt, jv)
	a = m.M
	if !(0 <= aQu) {
		d0 = dN
		d1 = fZ
		d2 = 466
		d3 = ez
		d4 = jv
		goto l
	}
	Yk = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < Yk {
		goto jE
	}
	Yl = Yk + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = Yl
	if Yl != 0 {
		goto jE
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
jE:
	Ym = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < Ym {
		goto jF
	}
	Yn = Ym + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = Yn
	if Yn != 0 {
		goto jF
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
jF:
	Yo = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < Yo {
		goto jG
	}
	Yp = Yo + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = Yp
	if Yp != 0 {
		goto jG
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
jG:
	Yq = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < Yq {
		goto jH
	}
	Yr = Yq + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = Yr
	if Yr != 0 {
		goto jH
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
jH:
	aQv = m.G1
	aQw = *(*int32)(unsafe.Add(a, uint32(aQv)+uint32(_consts[56])))
	li = Fn8127(m, aQw)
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
	Ys = *(*int32)(unsafe.Add(a, uint32(li)))
	if 1073741823 < Ys {
		goto jI
	}
	Yt = Ys + -1
	*(*int32)(unsafe.Add(a, uint32(li))) = Yt
	if Yt != 0 {
		goto jI
	}
	m.Env.X_Py_Dealloc(m, li)
	a = m.M
jI:
	Yu = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < Yu {
		goto xF
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = Yu + 1
xF:
	dO = Fn8131(m, b9)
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
	Yv = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < Yv {
		goto jK
	}
	Yw = Yv + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = Yw
	if Yw != 0 {
		goto jK
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
jK:
	f0 = Fn8132(m, dO)
	a = m.M
	if f0 != 0 {
		goto xH
	}
	ni = b9
	nj = 470
	nk = dO
P:
	apv = 0
	fx = apv
	fy = ni
	fz = nj
	fA = nk
	fB = apv
	goto n
xH:
	Yx = m.G1
	Yy = *(*int32)(unsafe.Add(a, uint32(Yx)+uint32(_consts[252])))
	aQx = *(*int32)(unsafe.Add(a, uint32(Yx)+uint32(_consts[37])))
	eA = Fn8129(m, f0, dO, Yy, Yy, aQx)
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
	aQy = m.G1
	aQz = m.Env.PyDict_SetItemString(m, eA, aQy+79956, b9)
	a = m.M
	if !(0 <= aQz) {
		d0 = f0
		d1 = b9
		d2 = 470
		d3 = dO
		d4 = eA
		goto l
	}
xI:
	Yz = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < Yz {
		goto jL
	}
	YA = Yz + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = YA
	if YA != 0 {
		goto jL
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
jL:
	aQA = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	aQB = m.G10
	YB = m.G1
	YC = *(*int32)(unsafe.Add(a, uint32(YB)+uint32(_consts[253])))
	YD = *(*int32)(unsafe.Add(a, uint32(YB)+uint32(_consts[42])))
	if aQA != aQB {
		goto xJ
	}
	aQC = m.Env.PyDict_SetItem(m, eA, YD, YC)
	a = m.M
	YE = aQC
xK:
	qO = 0
	if qO <= YE {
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
	aQD = m.Env.PyObject_SetItem(m, eA, YD, YC)
	a = m.M
	YE = aQD
	goto xK
xL:
	aQE = m.G1
	aQF = *(*int32)(unsafe.Add(a, uint32(aQE)+uint32(_consts[252])))
	jw = Fn8130(m, f0, aQF, dO, eA)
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
	aQG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jw)
	a = m.M
	YF = 0
	YG = m.G1
	aQH = *(*int32)(unsafe.Add(a, uint32(YG)+uint32(_consts[1])))
	aQI = *(*int32)(unsafe.Add(a, uint32(YG)+uint32(_consts[252])))
	aQJ = m.Env.PyDict_SetItem(m, aQH, aQI, jw)
	a = m.M
	if !(YF <= aQJ) {
		j = 0
		k = f0
		i = jw
		l = 470
		n = dO
		o = YF
		p = eA
		goto b
	}
	YH = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < YH {
		goto jM
	}
	YI = YH + -1
	*(*int32)(unsafe.Add(a, uint32(jw))) = YI
	if YI != 0 {
		goto jM
	}
	m.Env.X_Py_Dealloc(m, jw)
	a = m.M
jM:
	YJ = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < YJ {
		goto jN
	}
	YK = YJ + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = YK
	if YK != 0 {
		goto jN
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
jN:
	YL = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < YL {
		goto jO
	}
	YM = YL + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = YM
	if YM != 0 {
		goto jO
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
jO:
	YN = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < YN {
		goto jP
	}
	YO = YN + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = YO
	if YO != 0 {
		goto jP
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
jP:
	aQK = m.G1
	aQL = *(*int32)(unsafe.Add(a, uint32(aQK)+uint32(_consts[56])))
	lj = Fn8127(m, aQL)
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
	YP = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < YP {
		goto jQ
	}
	YQ = YP + -1
	*(*int32)(unsafe.Add(a, uint32(lj))) = YQ
	if YQ != 0 {
		goto jQ
	}
	m.Env.X_Py_Dealloc(m, lj)
	a = m.M
jQ:
	YR = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < YR {
		goto xM
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = YR + 1
xM:
	dP = Fn8131(m, ca)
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
	YS = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < YS {
		goto jR
	}
	YT = YS + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = YT
	if YT != 0 {
		goto jR
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
jR:
	fn = Fn8132(m, dP)
	a = m.M
	if fn != 0 {
		goto xN
	}
	YW = 0
xO:
	YX = 0
	c = YX
	d = ca
	e = 474
	f = YW
	g = YX
	h = dP
	goto a
xP:
	if dP == ca {
		goto jS
	}
	YY = 0
	aQN = m.G1
	aQO = m.Env.PyDict_SetItemString(m, bc, aQN+79956, ca)
	a = m.M
	if YY <= aQO {
		goto jS
	}
	j = 0
	k = ca
	i = bc
	l = 474
	n = fn
	o = YY
	p = dP
	goto b
xN:
	YU = m.G1
	YV = *(*int32)(unsafe.Add(a, uint32(YU)+uint32(_consts[254])))
	aQM = *(*int32)(unsafe.Add(a, uint32(YU)+uint32(_consts[37])))
	bc = Fn8129(m, fn, dP, YV, YV, aQM)
	a = m.M
	if bc != 0 {
		goto xP
	}
	YW = fn
	goto xO
jS:
	YZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < YZ {
		goto jT
	}
	Y0 = YZ + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = Y0
	if Y0 != 0 {
		goto jT
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
jT:
	aQP = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	aQQ = m.G10
	Y1 = m.G1
	Y2 = *(*int32)(unsafe.Add(a, uint32(Y1)+uint32(_consts[255])))
	Y3 = *(*int32)(unsafe.Add(a, uint32(Y1)+uint32(_consts[40])))
	if aQP != aQQ {
		goto xQ
	}
	aQR = m.Env.PyDict_SetItem(m, bc, Y3, Y2)
	a = m.M
	Y4 = aQR
xR:
	Y5 = 0
	if Y5 <= Y4 {
		goto xS
	}
	cF = bc
	cG = 475
	cH = fn
	cI = Y5
	cJ = dP
	goto h
xQ:
	aQS = m.Env.PyObject_SetItem(m, bc, Y3, Y2)
	a = m.M
	Y4 = aQS
	goto xR
xS:
	aQT = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	aQU = m.G10
	Y6 = m.G1
	Y7 = *(*int32)(unsafe.Add(a, uint32(Y6)+uint32(_consts[256])))
	Y8 = *(*int32)(unsafe.Add(a, uint32(Y6)+uint32(_consts[42])))
	if aQT != aQU {
		goto xT
	}
	aQV = m.Env.PyDict_SetItem(m, bc, Y8, Y7)
	a = m.M
	Y9 = aQV
xU:
	qQ = 0
	if qQ <= Y9 {
		goto xV
	}
	cF = bc
	cG = 476
	cH = fn
	cI = qQ
	cJ = dP
	goto h
xT:
	aQW = m.Env.PyObject_SetItem(m, bc, Y8, Y7)
	a = m.M
	Y9 = aQW
	goto xU
xV:
	aQX = m.G1
	aQY = *(*int32)(unsafe.Add(a, uint32(aQX)+uint32(_consts[254])))
	jx = Fn8130(m, fn, aQY, dP, bc)
	a = m.M
	if jx == 0 {
		cF = bc
		cG = 474
		cH = fn
		cI = qQ
		cJ = dP
		goto h
	}
	aQZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jx)
	a = m.M
	Za = m.G1
	aQ0 = *(*int32)(unsafe.Add(a, uint32(Za)+uint32(_consts[1])))
	aQ1 = *(*int32)(unsafe.Add(a, uint32(Za)+uint32(_consts[254])))
	aQ2 = m.Env.PyDict_SetItem(m, aQ0, aQ1, jx)
	a = m.M
	if !(0 <= aQ2) {
		d0 = jx
		d1 = bc
		d2 = 474
		d3 = fn
		d4 = dP
		goto l
	}
	Zb = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < Zb {
		goto jU
	}
	Zc = Zb + -1
	*(*int32)(unsafe.Add(a, uint32(jx))) = Zc
	if Zc != 0 {
		goto jU
	}
	m.Env.X_Py_Dealloc(m, jx)
	a = m.M
jU:
	Zd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < Zd {
		goto jV
	}
	Ze = Zd + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = Ze
	if Ze != 0 {
		goto jV
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
jV:
	Zf = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < Zf {
		goto jW
	}
	Zg = Zf + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = Zg
	if Zg != 0 {
		goto jW
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
jW:
	Zh = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < Zh {
		goto jX
	}
	Zi = Zh + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = Zi
	if Zi != 0 {
		goto jX
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
jX:
	aQ3 = m.G1
	aQ4 = *(*int32)(unsafe.Add(a, uint32(aQ3)+uint32(_consts[56])))
	lk = Fn8127(m, aQ4)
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
	Zj = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < Zj {
		goto jY
	}
	Zk = Zj + -1
	*(*int32)(unsafe.Add(a, uint32(lk))) = Zk
	if Zk != 0 {
		goto jY
	}
	m.Env.X_Py_Dealloc(m, lk)
	a = m.M
jY:
	Zl = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < Zl {
		goto xW
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = Zl + 1
xW:
	c3 = Fn8131(m, cb)
	a = m.M
	if c3 != 0 {
		goto xX
	}
	apt = 479
	rS = cb
	apu = 0
xY:
	t = 0
	u = apt
	v = rS
	w = apu
	x = rS
	goto d
xX:
	Zm = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < Zm {
		goto jZ
	}
	Zn = Zm + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = Zn
	if Zn != 0 {
		goto jZ
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
jZ:
	fo = Fn8132(m, c3)
	a = m.M
	if fo == 0 {
		ni = c3
		nj = 479
		nk = cb
		goto P
	}
	Zo = m.G1
	Zp = *(*int32)(unsafe.Add(a, uint32(Zo)+uint32(_consts[257])))
	aQ5 = *(*int32)(unsafe.Add(a, uint32(Zo)+uint32(_consts[37])))
	bd = Fn8129(m, fo, c3, Zp, Zp, aQ5)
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
	aQ6 = m.G1
	aQ7 = m.Env.PyDict_SetItemString(m, bd, aQ6+79956, cb)
	a = m.M
	if !(0 <= aQ7) {
		d0 = bd
		d1 = c3
		d2 = 479
		d3 = cb
		d4 = fo
		goto l
	}
xZ:
	Zq = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < Zq {
		goto j0
	}
	Zr = Zq + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = Zr
	if Zr != 0 {
		goto j0
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
j0:
	aQ8 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	aQ9 = m.G10
	Zs = m.G1
	Zt = *(*int32)(unsafe.Add(a, uint32(Zs)+uint32(_consts[258])))
	Zu = *(*int32)(unsafe.Add(a, uint32(Zs)+uint32(_consts[40])))
	if aQ8 != aQ9 {
		goto x0
	}
	aRa = m.Env.PyDict_SetItem(m, bd, Zu, Zt)
	a = m.M
	Zv = aRa
x1:
	Zw = 0
	if Zw <= Zv {
		goto x2
	}
	h3 = bd
	h4 = c3
	h5 = 480
	h6 = Zw
	h7 = fo
	goto q
x0:
	aRb = m.Env.PyObject_SetItem(m, bd, Zu, Zt)
	a = m.M
	Zv = aRb
	goto x1
x2:
	aRc = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	aRd = m.G10
	Zx = m.G1
	Zy = *(*int32)(unsafe.Add(a, uint32(Zx)+uint32(_consts[259])))
	Zz = *(*int32)(unsafe.Add(a, uint32(Zx)+uint32(_consts[42])))
	if aRc != aRd {
		goto x3
	}
	aRe = m.Env.PyDict_SetItem(m, bd, Zz, Zy)
	a = m.M
	ZA = aRe
x4:
	qR = 0
	if qR <= ZA {
		goto x5
	}
	h3 = bd
	h4 = c3
	h5 = 481
	h6 = qR
	h7 = fo
	goto q
x3:
	aRf = m.Env.PyObject_SetItem(m, bd, Zz, Zy)
	a = m.M
	ZA = aRf
	goto x4
x5:
	aRg = m.G1
	aRh = *(*int32)(unsafe.Add(a, uint32(aRg)+uint32(_consts[257])))
	jy = Fn8130(m, fo, aRh, c3, bd)
	a = m.M
	if jy == 0 {
		iA = bd
		iB = c3
		iC = 479
		iD = qR
		iE = fo
		goto t
	}
	aRi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jy)
	a = m.M
	ZB = m.G1
	aRj = *(*int32)(unsafe.Add(a, uint32(ZB)+uint32(_consts[1])))
	aRk = *(*int32)(unsafe.Add(a, uint32(ZB)+uint32(_consts[257])))
	aRl = m.Env.PyDict_SetItem(m, aRj, aRk, jy)
	a = m.M
	if !(0 <= aRl) {
		ZC = 0
		j = ZC
		k = bd
		i = c3
		l = 479
		n = jy
		o = ZC
		p = fo
		goto b
	}
	ZD = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < ZD {
		goto j1
	}
	ZE = ZD + -1
	*(*int32)(unsafe.Add(a, uint32(jy))) = ZE
	if ZE != 0 {
		goto j1
	}
	m.Env.X_Py_Dealloc(m, jy)
	a = m.M
j1:
	ZF = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ZF {
		goto j2
	}
	ZG = ZF + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ZG
	if ZG != 0 {
		goto j2
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
j2:
	ZH = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < ZH {
		goto j3
	}
	ZI = ZH + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = ZI
	if ZI != 0 {
		goto j3
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
j3:
	ZJ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < ZJ {
		goto j4
	}
	ZK = ZJ + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = ZK
	if ZK != 0 {
		goto j4
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
j4:
	aRm = m.G1
	aRn = *(*int32)(unsafe.Add(a, uint32(aRm)+uint32(_consts[56])))
	ll = Fn8127(m, aRn)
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
	ZL = *(*int32)(unsafe.Add(a, uint32(ll)))
	if 1073741823 < ZL {
		goto j5
	}
	ZM = ZL + -1
	*(*int32)(unsafe.Add(a, uint32(ll))) = ZM
	if ZM != 0 {
		goto j5
	}
	m.Env.X_Py_Dealloc(m, ll)
	a = m.M
j5:
	ZN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ZN {
		goto x6
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ZN + 1
x6:
	dQ = Fn8131(m, be)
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
	ZO = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ZO {
		goto j6
	}
	ZP = ZO + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ZP
	if ZP != 0 {
		goto j6
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
j6:
	f1 = Fn8132(m, dQ)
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
	ZQ = m.G1
	ZR = *(*int32)(unsafe.Add(a, uint32(ZQ)+uint32(_consts[260])))
	aRo = *(*int32)(unsafe.Add(a, uint32(ZQ)+uint32(_consts[37])))
	eB = Fn8129(m, f1, dQ, ZR, ZR, aRo)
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
	aRp = m.G1
	aRq = m.Env.PyDict_SetItemString(m, eB, aRp+79956, be)
	a = m.M
	if !(0 <= aRq) {
		d0 = dQ
		d1 = f1
		d2 = 484
		d3 = eB
		d4 = be
		goto l
	}
x7:
	ZS = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ZS {
		goto j7
	}
	ZT = ZS + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ZT
	if ZT != 0 {
		goto j7
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
j7:
	aRr = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	aRs = m.G10
	ZU = m.G1
	ZV = *(*int32)(unsafe.Add(a, uint32(ZU)+uint32(_consts[261])))
	ZW = *(*int32)(unsafe.Add(a, uint32(ZU)+uint32(_consts[42])))
	if aRr != aRs {
		goto x8
	}
	aRt = m.Env.PyDict_SetItem(m, eB, ZW, ZV)
	a = m.M
	ZX = aRt
x9:
	qT = 0
	if qT <= ZX {
		goto ya
	}
	j6 = dQ
	j7 = f1
	j8 = 485
	j9 = eB
	ka = qT
	goto u
x8:
	aRu = m.Env.PyObject_SetItem(m, eB, ZW, ZV)
	a = m.M
	ZX = aRu
	goto x9
ya:
	aRv = m.G1
	aRw = *(*int32)(unsafe.Add(a, uint32(aRv)+uint32(_consts[260])))
	jz = Fn8130(m, f1, aRw, dQ, eB)
	a = m.M
	if jz == 0 {
		ow = dQ
		ox = f1
		oy = 484
		oz = eB
		oA = qT
		goto N
	}
	aRx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jz)
	a = m.M
	ZY = m.G1
	aRy = *(*int32)(unsafe.Add(a, uint32(ZY)+uint32(_consts[1])))
	aRz = *(*int32)(unsafe.Add(a, uint32(ZY)+uint32(_consts[260])))
	aRA = m.Env.PyDict_SetItem(m, aRy, aRz, jz)
	a = m.M
	if !(0 <= aRA) {
		d0 = dQ
		d1 = f1
		d2 = 484
		d3 = eB
		d4 = jz
		goto l
	}
	ZZ = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < ZZ {
		goto j8
	}
	Z0 = ZZ + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = Z0
	if Z0 != 0 {
		goto j8
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
j8:
	Z1 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < Z1 {
		goto j9
	}
	Z2 = Z1 + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = Z2
	if Z2 != 0 {
		goto j9
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
j9:
	Z3 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < Z3 {
		goto ka
	}
	Z4 = Z3 + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = Z4
	if Z4 != 0 {
		goto ka
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
ka:
	Z5 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < Z5 {
		goto kb
	}
	Z6 = Z5 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = Z6
	if Z6 != 0 {
		goto kb
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
kb:
	aRB = m.G1
	aRC = *(*int32)(unsafe.Add(a, uint32(aRB)+uint32(_consts[56])))
	lm = Fn8127(m, aRC)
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
	Z7 = *(*int32)(unsafe.Add(a, uint32(lm)))
	if 1073741823 < Z7 {
		goto kc
	}
	Z8 = Z7 + -1
	*(*int32)(unsafe.Add(a, uint32(lm))) = Z8
	if Z8 != 0 {
		goto kc
	}
	m.Env.X_Py_Dealloc(m, lm)
	a = m.M
kc:
	Z9 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < Z9 {
		goto yb
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = Z9 + 1
yb:
	dR = Fn8131(m, cc)
	a = m.M
	if dR == 0 {
		os = cc
		rT = 488
		rU = 0
		goto jJ
	}
	aaa = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aaa {
		goto kd
	}
	aab = aaa + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = aab
	if aab != 0 {
		goto kd
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
kd:
	f2 = Fn8132(m, dR)
	a = m.M
	if f2 == 0 {
		ni = cc
		nj = 488
		nk = dR
		goto P
	}
	aac = m.G1
	aad = *(*int32)(unsafe.Add(a, uint32(aac)+uint32(_consts[262])))
	aRD = *(*int32)(unsafe.Add(a, uint32(aac)+uint32(_consts[37])))
	eC = Fn8129(m, f2, dR, aad, aad, aRD)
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
	aRE = m.G1
	aRF = m.Env.PyDict_SetItemString(m, eC, aRE+79956, cc)
	a = m.M
	if !(0 <= aRF) {
		d0 = f2
		d1 = cc
		d2 = 488
		d3 = dR
		d4 = eC
		goto l
	}
yc:
	aae = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aae {
		goto ke
	}
	aaf = aae + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = aaf
	if aaf != 0 {
		goto ke
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
ke:
	aRG = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	aRH = m.G10
	aag = m.G1
	aah = *(*int32)(unsafe.Add(a, uint32(aag)+uint32(_consts[263])))
	aai = *(*int32)(unsafe.Add(a, uint32(aag)+uint32(_consts[42])))
	if aRG != aRH {
		goto yd
	}
	aRI = m.Env.PyDict_SetItem(m, eC, aai, aah)
	a = m.M
	aaj = aRI
ye:
	qU = 0
	if qU <= aaj {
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
	aRJ = m.Env.PyObject_SetItem(m, eC, aai, aah)
	a = m.M
	aaj = aRJ
	goto ye
yf:
	aRK = m.G1
	aRL = *(*int32)(unsafe.Add(a, uint32(aRK)+uint32(_consts[262])))
	jA = Fn8130(m, f2, aRL, dR, eC)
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
	aRM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jA)
	a = m.M
	aak = 0
	aal = m.G1
	aRN = *(*int32)(unsafe.Add(a, uint32(aal)+uint32(_consts[1])))
	aRO = *(*int32)(unsafe.Add(a, uint32(aal)+uint32(_consts[262])))
	aRP = m.Env.PyDict_SetItem(m, aRN, aRO, jA)
	a = m.M
	if !(aak <= aRP) {
		j = 0
		k = f2
		i = jA
		l = 488
		n = dR
		o = aak
		p = eC
		goto b
	}
	aam = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < aam {
		goto kf
	}
	aan = aam + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = aan
	if aan != 0 {
		goto kf
	}
	m.Env.X_Py_Dealloc(m, jA)
	a = m.M
kf:
	aao = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < aao {
		goto kg
	}
	aap = aao + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = aap
	if aap != 0 {
		goto kg
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
kg:
	aaq = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < aaq {
		goto kh
	}
	aar = aaq + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = aar
	if aar != 0 {
		goto kh
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
kh:
	aas = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < aas {
		goto ki
	}
	aat = aas + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = aat
	if aat != 0 {
		goto ki
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
ki:
	aRQ = m.G1
	aRR = *(*int32)(unsafe.Add(a, uint32(aRQ)+uint32(_consts[55])))
	ln = Fn8127(m, aRR)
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
	aau = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < aau {
		goto kj
	}
	aav = aau + -1
	*(*int32)(unsafe.Add(a, uint32(ln))) = aav
	if aav != 0 {
		goto kj
	}
	m.Env.X_Py_Dealloc(m, ln)
	a = m.M
kj:
	aaw = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aaw {
		goto yg
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = aaw + 1
yg:
	eD = Fn8131(m, cd)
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
	aax = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aax {
		goto kk
	}
	aay = aax + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = aay
	if aay != 0 {
		goto kk
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
kk:
	f3 = Fn8132(m, eD)
	a = m.M
	if f3 != 0 {
		goto yh
	}
	aaB = 0
yi:
	aaC = 0
	c = aaC
	d = cd
	e = 492
	f = aaB
	g = aaC
	h = eD
	goto a
yj:
	if eD == cd {
		goto kl
	}
	aaD = 0
	aRT = m.G1
	aRU = m.Env.PyDict_SetItemString(m, eE, aRT+79956, cd)
	a = m.M
	if aaD <= aRU {
		goto kl
	}
	j = 0
	k = cd
	i = eE
	l = 492
	n = f3
	o = aaD
	p = eD
	goto b
yh:
	aaz = m.G1
	aaA = *(*int32)(unsafe.Add(a, uint32(aaz)+uint32(_consts[264])))
	aRS = *(*int32)(unsafe.Add(a, uint32(aaz)+uint32(_consts[37])))
	eE = Fn8129(m, f3, eD, aaA, aaA, aRS)
	a = m.M
	if eE != 0 {
		goto yj
	}
	aaB = f3
	goto yi
kl:
	aaE = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aaE {
		goto km
	}
	aaF = aaE + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = aaF
	if aaF != 0 {
		goto km
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
km:
	aRV = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	aRW = m.G10
	aaG = m.G1
	aaH = *(*int32)(unsafe.Add(a, uint32(aaG)+uint32(_consts[265])))
	aaI = *(*int32)(unsafe.Add(a, uint32(aaG)+uint32(_consts[42])))
	if aRV != aRW {
		goto yk
	}
	aRX = m.Env.PyDict_SetItem(m, eE, aaI, aaH)
	a = m.M
	aaJ = aRX
yl:
	qW = 0
	if qW <= aaJ {
		goto ym
	}
	cF = eE
	cG = 493
	cH = f3
	cI = qW
	cJ = eD
	goto h
yk:
	aRY = m.Env.PyObject_SetItem(m, eE, aaI, aaH)
	a = m.M
	aaJ = aRY
	goto yl
ym:
	aRZ = m.G1
	aR0 = *(*int32)(unsafe.Add(a, uint32(aRZ)+uint32(_consts[264])))
	jB = Fn8130(m, f3, aR0, eD, eE)
	a = m.M
	if jB == 0 {
		cF = eE
		cG = 492
		cH = f3
		cI = qW
		cJ = eD
		goto h
	}
	aR1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jB)
	a = m.M
	aaK = m.G1
	aR2 = *(*int32)(unsafe.Add(a, uint32(aaK)+uint32(_consts[1])))
	aR3 = *(*int32)(unsafe.Add(a, uint32(aaK)+uint32(_consts[264])))
	aR4 = m.Env.PyDict_SetItem(m, aR2, aR3, jB)
	a = m.M
	if !(0 <= aR4) {
		d0 = jB
		d1 = eE
		d2 = 492
		d3 = f3
		d4 = eD
		goto l
	}
	aaL = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < aaL {
		goto kn
	}
	aaM = aaL + -1
	*(*int32)(unsafe.Add(a, uint32(jB))) = aaM
	if aaM != 0 {
		goto kn
	}
	m.Env.X_Py_Dealloc(m, jB)
	a = m.M
kn:
	aaN = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < aaN {
		goto ko
	}
	aaO = aaN + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = aaO
	if aaO != 0 {
		goto ko
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
ko:
	aaP = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < aaP {
		goto kp
	}
	aaQ = aaP + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = aaQ
	if aaQ != 0 {
		goto kp
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
kp:
	aaR = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < aaR {
		goto kq
	}
	aaS = aaR + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = aaS
	if aaS != 0 {
		goto kq
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
kq:
	aR5 = m.G1
	aR6 = *(*int32)(unsafe.Add(a, uint32(aR5)+uint32(_consts[55])))
	lo = Fn8127(m, aR6)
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
	aaT = *(*int32)(unsafe.Add(a, uint32(lo)))
	if 1073741823 < aaT {
		goto kr
	}
	aaU = aaT + -1
	*(*int32)(unsafe.Add(a, uint32(lo))) = aaU
	if aaU != 0 {
		goto kr
	}
	m.Env.X_Py_Dealloc(m, lo)
	a = m.M
kr:
	aaV = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aaV {
		goto yn
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = aaV + 1
yn:
	dS = Fn8131(m, ce)
	a = m.M
	if dS == 0 {
		apt = 496
		rS = ce
		apu = 0
		goto xY
	}
	aaW = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aaW {
		goto ks
	}
	aaX = aaW + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = aaX
	if aaX != 0 {
		goto ks
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
ks:
	f4 = Fn8132(m, dS)
	a = m.M
	if f4 == 0 {
		ni = dS
		nj = 496
		nk = ce
		goto P
	}
	aaY = m.G1
	aaZ = *(*int32)(unsafe.Add(a, uint32(aaY)+uint32(_consts[266])))
	aR7 = *(*int32)(unsafe.Add(a, uint32(aaY)+uint32(_consts[37])))
	eF = Fn8129(m, f4, dS, aaZ, aaZ, aR7)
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
	aR8 = m.G1
	aR9 = m.Env.PyDict_SetItemString(m, eF, aR8+79956, ce)
	a = m.M
	if !(0 <= aR9) {
		d0 = eF
		d1 = dS
		d2 = 496
		d3 = ce
		d4 = f4
		goto l
	}
yo:
	aa0 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aa0 {
		goto kt
	}
	aa1 = aa0 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = aa1
	if aa1 != 0 {
		goto kt
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
kt:
	aSa = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	aSb = m.G10
	aa2 = m.G1
	aa3 = *(*int32)(unsafe.Add(a, uint32(aa2)+uint32(_consts[267])))
	aa4 = *(*int32)(unsafe.Add(a, uint32(aa2)+uint32(_consts[42])))
	if aSa != aSb {
		goto yp
	}
	aSc = m.Env.PyDict_SetItem(m, eF, aa4, aa3)
	a = m.M
	aa5 = aSc
yq:
	qX = 0
	if qX <= aa5 {
		goto yr
	}
	h3 = eF
	h4 = dS
	h5 = 497
	h6 = qX
	h7 = f4
	goto q
yp:
	aSd = m.Env.PyObject_SetItem(m, eF, aa4, aa3)
	a = m.M
	aa5 = aSd
	goto yq
yr:
	aSe = m.G1
	aSf = *(*int32)(unsafe.Add(a, uint32(aSe)+uint32(_consts[266])))
	jC = Fn8130(m, f4, aSf, dS, eF)
	a = m.M
	if jC == 0 {
		iA = eF
		iB = dS
		iC = 496
		iD = qX
		iE = f4
		goto t
	}
	aSg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jC)
	a = m.M
	aa6 = m.G1
	aSh = *(*int32)(unsafe.Add(a, uint32(aa6)+uint32(_consts[1])))
	aSi = *(*int32)(unsafe.Add(a, uint32(aa6)+uint32(_consts[266])))
	aSj = m.Env.PyDict_SetItem(m, aSh, aSi, jC)
	a = m.M
	if !(0 <= aSj) {
		aa7 = 0
		j = aa7
		k = eF
		i = dS
		l = 496
		n = jC
		o = aa7
		p = f4
		goto b
	}
	aa8 = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < aa8 {
		goto ku
	}
	aa9 = aa8 + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = aa9
	if aa9 != 0 {
		goto ku
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
ku:
	aba = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < aba {
		goto kv
	}
	abb = aba + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = abb
	if abb != 0 {
		goto kv
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
kv:
	abc = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < abc {
		goto kw
	}
	abd = abc + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = abd
	if abd != 0 {
		goto kw
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
kw:
	abe = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < abe {
		goto kx
	}
	abf = abe + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = abf
	if abf != 0 {
		goto kx
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
kx:
	aSk = m.G1
	aSl = *(*int32)(unsafe.Add(a, uint32(aSk)+uint32(_consts[56])))
	lp = Fn8127(m, aSl)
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
	abg = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < abg {
		goto ky
	}
	abh = abg + -1
	*(*int32)(unsafe.Add(a, uint32(lp))) = abh
	if abh != 0 {
		goto ky
	}
	m.Env.X_Py_Dealloc(m, lp)
	a = m.M
ky:
	abi = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < abi {
		goto ys
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = abi + 1
ys:
	bg = Fn8131(m, bf)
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
	abj = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < abj {
		goto kz
	}
	abk = abj + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = abk
	if abk != 0 {
		goto kz
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
kz:
	dT = Fn8132(m, bg)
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
	abl = m.G1
	abm = *(*int32)(unsafe.Add(a, uint32(abl)+uint32(_consts[268])))
	aSm = *(*int32)(unsafe.Add(a, uint32(abl)+uint32(_consts[37])))
	W = Fn8129(m, dT, bg, abm, abm, aSm)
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
	aSn = m.G1
	aSo = m.Env.PyDict_SetItemString(m, W, aSn+79956, bf)
	a = m.M
	if !(0 <= aSo) {
		d0 = bg
		d1 = dT
		d2 = 500
		d3 = W
		d4 = bf
		goto l
	}
yt:
	abn = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < abn {
		goto kA
	}
	abo = abn + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = abo
	if abo != 0 {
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
	aSp = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aSq = m.G10
	abp = m.G1
	abq = *(*int32)(unsafe.Add(a, uint32(abp)+uint32(_consts[269])))
	abr = *(*int32)(unsafe.Add(a, uint32(abp)+uint32(_consts[40])))
	if aSp != aSq {
		goto yu
	}
	aSr = m.Env.PyDict_SetItem(m, W, abr, abq)
	a = m.M
	abs = aSr
yv:
	abt = 0
	if abt <= abs {
		goto yw
	}
	rQ = 501
	rR = abt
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
	aSs = m.Env.PyObject_SetItem(m, W, abr, abq)
	a = m.M
	abs = aSs
	goto yv
yw:
	aSt = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aSu = m.G10
	abu = m.G1
	abv = *(*int32)(unsafe.Add(a, uint32(abu)+uint32(_consts[270])))
	abw = *(*int32)(unsafe.Add(a, uint32(abu)+uint32(_consts[42])))
	if aSt != aSu {
		goto yx
	}
	aSv = m.Env.PyDict_SetItem(m, W, abw, abv)
	a = m.M
	abx = aSv
yy:
	qZ = 0
	if qZ <= abx {
		goto yz
	}
	rQ = 502
	rR = qZ
	goto kB
yx:
	aSw = m.Env.PyObject_SetItem(m, W, abw, abv)
	a = m.M
	abx = aSw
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
	aby = m.G1
	aSx = *(*int32)(unsafe.Add(a, uint32(aby)+uint32(_consts[271])))
	aSy = *(*int32)(unsafe.Add(a, uint32(aby)+uint32(_consts[152])))
	aSz = m.Env.PyDict_SetItem(m, hR, aSx, aSy)
	a = m.M
	if aSz < 0 {
		goto aQ
	}
	abz = m.G1
	aSA = *(*int32)(unsafe.Add(a, uint32(abz)+uint32(_consts[34])))
	aSB = *(*int32)(unsafe.Add(a, uint32(abz)+uint32(_consts[44])))
	aSC = m.Env.PyDict_SetItem(m, hR, aSA, aSB)
	a = m.M
	if aSC < 0 {
		goto aQ
	}
	na = m.G1
	aSD = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[272])))
	aSE = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[37])))
	aSF = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[1])))
	aSG = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[273])))
	g9 = Fn8128(m, na+762096, aSD, aSE, aSF, aSG)
	a = m.M
	if g9 == 0 {
		goto aQ
	}
	aSH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g9)
	a = m.M
	aSI = m.Env.PyList_Append(m, g8, g9)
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
	aSJ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aSK = m.G10
	aSL = m.G1
	abA = *(*int32)(unsafe.Add(a, uint32(aSL)+uint32(_consts[47])))
	if aSJ != aSK {
		goto yA
	}
	aSM = m.Env.PyDict_SetItem(m, W, abA, g9)
	a = m.M
	abB = aSM
yB:
	if 0 <= abB {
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
	aSN = m.Env.PyObject_SetItem(m, W, abA, g9)
	a = m.M
	abB = aSN
	goto yB
yC:
	abC = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < abC {
		goto kC
	}
	abD = abC + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = abD
	if abD != 0 {
		goto kC
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
kC:
	aSO = m.G1
	aSP = *(*int32)(unsafe.Add(a, uint32(aSO)+uint32(_consts[268])))
	iw = Fn8130(m, dT, aSP, bg, W)
	a = m.M
	if iw == 0 {
		rQ = 500
		rR = 0
		goto kB
	}
	aSQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iw)
	a = m.M
	Fn8133(m, g8, iw)
	a = m.M
	abE = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < abE {
		goto kD
	}
	abF = abE + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = abF
	if abF != 0 {
		goto kD
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
kD:
	abG = m.G1
	aSR = *(*int32)(unsafe.Add(a, uint32(abG)+uint32(_consts[1])))
	aSS = *(*int32)(unsafe.Add(a, uint32(abG)+uint32(_consts[268])))
	aST = m.Env.PyDict_SetItem(m, aSR, aSS, iw)
	a = m.M
	if !(0 <= aST) {
		abH = 0
		j = iw
		k = bg
		i = dT
		l = 500
		n = W
		o = abH
		p = abH
		goto b
	}
	abI = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < abI {
		goto kE
	}
	abJ = abI + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = abJ
	if abJ != 0 {
		goto kE
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
kE:
	abK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < abK {
		goto kF
	}
	abL = abK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = abL
	if abL != 0 {
		goto kF
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
kF:
	abM = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < abM {
		goto kG
	}
	abN = abM + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = abN
	if abN != 0 {
		goto kG
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
kG:
	abO = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < abO {
		goto kH
	}
	abP = abO + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = abP
	if abP != 0 {
		goto kH
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
kH:
	aSU = m.G1
	aSV = *(*int32)(unsafe.Add(a, uint32(aSU)+uint32(_consts[55])))
	lq = Fn8127(m, aSV)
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
	app = q0
	apq = lq
	apr = q0
	aps = q0
yE:
	c = app
	d = apq
	e = 508
	f = apr
	g = aps
	h = 0
	goto a
yD:
	abQ = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < abQ {
		goto kI
	}
	abR = abQ + -1
	*(*int32)(unsafe.Add(a, uint32(lq))) = abR
	if abR != 0 {
		goto kI
	}
	m.Env.X_Py_Dealloc(m, lq)
	a = m.M
kI:
	abS = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < abS {
		goto yF
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = abS + 1
yF:
	cg = Fn8131(m, cf)
	a = m.M
	if cg == 0 {
		os = cf
		rT = 508
		rU = 0
		goto jJ
	}
	abT = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < abT {
		goto kJ
	}
	abU = abT + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = abU
	if abU != 0 {
		goto kJ
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
kJ:
	eG = Fn8132(m, cg)
	a = m.M
	if eG == 0 {
		ni = cf
		nj = 508
		nk = cg
		goto P
	}
	abV = m.G1
	abW = *(*int32)(unsafe.Add(a, uint32(abV)+uint32(_consts[274])))
	aSW = *(*int32)(unsafe.Add(a, uint32(abV)+uint32(_consts[37])))
	Z = Fn8129(m, eG, cg, abW, abW, aSW)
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
	aSX = m.G1
	aSY = m.Env.PyDict_SetItemString(m, Z, aSX+79956, cf)
	a = m.M
	if !(0 <= aSY) {
		abX = 0
		j = Z
		k = eG
		i = cf
		l = 508
		n = cg
		o = abX
		p = abX
		goto b
	}
yG:
	abY = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < abY {
		goto kK
	}
	abZ = abY + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = abZ
	if abZ != 0 {
		goto kK
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
kK:
	q1 = 0
	ha = m.Env.PyList_New(m, q1)
	a = m.M
	if ha == q1 {
		apo = q1
		goto kL
	}
	aSZ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aS0 = m.G10
	ab0 = m.G1
	ab1 = *(*int32)(unsafe.Add(a, uint32(ab0)+uint32(_consts[275])))
	ab2 = *(*int32)(unsafe.Add(a, uint32(ab0)+uint32(_consts[40])))
	if aSZ != aS0 {
		goto yH
	}
	aS1 = m.Env.PyDict_SetItem(m, Z, ab2, ab1)
	a = m.M
	ab3 = aS1
yI:
	ab4 = 0
	if ab4 <= ab3 {
		goto yJ
	}
	rO = 509
	rP = ab4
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
	app = Z
	apq = eG
	apr = cg
	aps = apo
	goto yE
yH:
	aS2 = m.Env.PyObject_SetItem(m, Z, ab2, ab1)
	a = m.M
	ab3 = aS2
	goto yI
yJ:
	aS3 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aS4 = m.G10
	ab5 = m.G1
	ab6 = *(*int32)(unsafe.Add(a, uint32(ab5)+uint32(_consts[276])))
	ab7 = *(*int32)(unsafe.Add(a, uint32(ab5)+uint32(_consts[42])))
	if aS3 != aS4 {
		goto yK
	}
	aS5 = m.Env.PyDict_SetItem(m, Z, ab7, ab6)
	a = m.M
	ab8 = aS5
yL:
	q2 = 0
	if q2 <= ab8 {
		goto yM
	}
	rO = 510
	rP = q2
	goto kM
yK:
	aS6 = m.Env.PyObject_SetItem(m, Z, ab7, ab6)
	a = m.M
	ab8 = aS6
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
	ab9 = m.G1
	aS7 = *(*int32)(unsafe.Add(a, uint32(ab9)+uint32(_consts[277])))
	aS8 = *(*int32)(unsafe.Add(a, uint32(ab9)+uint32(_consts[278])))
	aS9 = m.Env.PyDict_SetItem(m, hS, aS7, aS8)
	a = m.M
	if aS9 < 0 {
		goto aS
	}
	aca = m.G1
	aTa = *(*int32)(unsafe.Add(a, uint32(aca)+uint32(_consts[34])))
	aTb = *(*int32)(unsafe.Add(a, uint32(aca)+uint32(_consts[44])))
	aTc = m.Env.PyDict_SetItem(m, hS, aTa, aTb)
	a = m.M
	if aTc < 0 {
		goto aS
	}
	nc = m.G1
	aTd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[279])))
	aTe = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[37])))
	aTf = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[1])))
	aTg = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[280])))
	hb = Fn8128(m, nc+762112, aTd, aTe, aTf, aTg)
	a = m.M
	if hb == 0 {
		goto aS
	}
	aTh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hb)
	a = m.M
	aTi = m.Env.PyList_Append(m, ha, hb)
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
	aTj = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aTk = m.G10
	aTl = m.G1
	acb = *(*int32)(unsafe.Add(a, uint32(aTl)+uint32(_consts[47])))
	if aTj != aTk {
		goto yN
	}
	aTm = m.Env.PyDict_SetItem(m, Z, acb, hb)
	a = m.M
	acc = aTm
yO:
	if 0 <= acc {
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
	aTn = m.Env.PyObject_SetItem(m, Z, acb, hb)
	a = m.M
	acc = aTn
	goto yO
yP:
	acd = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < acd {
		goto kN
	}
	ace = acd + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = ace
	if ace != 0 {
		goto kN
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
kN:
	aTo = m.G1
	aTp = *(*int32)(unsafe.Add(a, uint32(aTo)+uint32(_consts[274])))
	ix = Fn8130(m, eG, aTp, cg, Z)
	a = m.M
	if ix == 0 {
		rO = 508
		rP = 0
		goto kM
	}
	aTq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ix)
	a = m.M
	Fn8133(m, ha, ix)
	a = m.M
	acf = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < acf {
		goto kO
	}
	acg = acf + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = acg
	if acg != 0 {
		goto kO
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
kO:
	ach = m.G1
	aTr = *(*int32)(unsafe.Add(a, uint32(ach)+uint32(_consts[1])))
	aTs = *(*int32)(unsafe.Add(a, uint32(ach)+uint32(_consts[274])))
	aTt = m.Env.PyDict_SetItem(m, aTr, aTs, ix)
	a = m.M
	if aTt < 0 {
		apo = ix
		goto kL
	}
	aci = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < aci {
		goto kP
	}
	acj = aci + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = acj
	if acj != 0 {
		goto kP
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
kP:
	ack = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ack {
		goto kQ
	}
	acl = ack + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = acl
	if acl != 0 {
		goto kQ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
kQ:
	acm = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < acm {
		goto kR
	}
	acn = acm + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = acn
	if acn != 0 {
		goto kR
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
kR:
	aco = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aco {
		goto kS
	}
	acp = aco + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = acp
	if acp != 0 {
		goto kS
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
kS:
	aTu = m.G1
	aTv = *(*int32)(unsafe.Add(a, uint32(aTu)+uint32(_consts[55])))
	lr = Fn8127(m, aTv)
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
	acq = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < acq {
		goto kT
	}
	acr = acq + -1
	*(*int32)(unsafe.Add(a, uint32(lr))) = acr
	if acr != 0 {
		goto kT
	}
	m.Env.X_Py_Dealloc(m, lr)
	a = m.M
kT:
	acs = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < acs {
		goto yQ
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = acs + 1
yQ:
	f5 = Fn8131(m, c4)
	a = m.M
	if f5 != 0 {
		goto yR
	}
	act = 0
	acK = act
	acL = c4
	acM = c4
	acN = act
yS:
	c = acK
	d = acL
	e = 516
	f = acM
	g = acN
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
	acO = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < acO {
		goto kU
	}
	acP = acO + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = acP
	if acP != 0 {
		goto kU
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
kU:
	acQ = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < acQ {
		goto kV
	}
	acR = acQ + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = acR
	if acR != 0 {
		goto kV
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
kV:
	acS = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < acS {
		goto kW
	}
	acT = acS + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = acT
	if acT != 0 {
		goto kW
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
kW:
	acU = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < acU {
		goto kX
	}
	acV = acU + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = acV
	if acV != 0 {
		goto kX
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
kX:
	aTN = m.G1
	aTO = *(*int32)(unsafe.Add(a, uint32(aTN)+uint32(_consts[55])))
	ls = Fn8127(m, aTO)
	a = m.M
	if ls != 0 {
		goto yU
	}
	r = 1
	q = b
	s = 521
	goto c
yR:
	acu = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < acu {
		goto kY
	}
	acv = acu + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = acv
	if acv != 0 {
		goto kY
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
kY:
	hc = Fn8132(m, f5)
	a = m.M
	if hc != 0 {
		goto yV
	}
	acw = 0
	q3 = acw
	q4 = acw
kZ:
	c = f5
	d = c4
	e = 516
	f = q3
	g = q4
	h = 0
	goto a
k0:
	acz = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < acz {
		goto k1
	}
	acA = acz + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = acA
	if acA != 0 {
		goto k1
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
k1:
	aTz = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	aTA = m.G10
	acB = m.G1
	acC = *(*int32)(unsafe.Add(a, uint32(acB)+uint32(_consts[281])))
	acD = *(*int32)(unsafe.Add(a, uint32(acB)+uint32(_consts[40])))
	if aTz != aTA {
		goto yW
	}
	aTB = m.Env.PyDict_SetItem(m, c5, acD, acC)
	a = m.M
	acE = aTB
yX:
	if 0 <= acE {
		goto yY
	}
	rN = 517
	goto aU
yV:
	acx = m.G1
	acy = *(*int32)(unsafe.Add(a, uint32(acx)+uint32(_consts[282])))
	aTw = *(*int32)(unsafe.Add(a, uint32(acx)+uint32(_consts[37])))
	c5 = Fn8129(m, hc, f5, acy, acy, aTw)
	a = m.M
	if c5 == 0 {
		q3 = hc
		q4 = 0
		goto kZ
	}
	if f5 == c4 {
		goto k0
	}
	aTx = m.G1
	aTy = m.Env.PyDict_SetItemString(m, c5, aTx+79956, c4)
	a = m.M
	if 0 <= aTy {
		goto k0
	}
	q3 = hc
	q4 = c5
	goto kZ
yW:
	aTC = m.Env.PyObject_SetItem(m, c5, acD, acC)
	a = m.M
	acE = aTC
	goto yX
yY:
	aTD = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	aTE = m.G10
	acF = m.G1
	acG = *(*int32)(unsafe.Add(a, uint32(acF)+uint32(_consts[283])))
	acH = *(*int32)(unsafe.Add(a, uint32(acF)+uint32(_consts[42])))
	if aTD != aTE {
		goto yZ
	}
	aTF = m.Env.PyDict_SetItem(m, c5, acH, acG)
	a = m.M
	acI = aTF
y0:
	if 0 <= acI {
		goto y1
	}
	rN = 518
	goto aU
yZ:
	aTG = m.Env.PyObject_SetItem(m, c5, acH, acG)
	a = m.M
	acI = aTG
	goto y0
y1:
	aTH = m.G1
	aTI = *(*int32)(unsafe.Add(a, uint32(aTH)+uint32(_consts[282])))
	jD = Fn8130(m, hc, aTI, f5, c5)
	a = m.M
	if jD == 0 {
		rN = 516
		goto aU
	}
	aTJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jD)
	a = m.M
	acJ = m.G1
	aTK = *(*int32)(unsafe.Add(a, uint32(acJ)+uint32(_consts[1])))
	aTL = *(*int32)(unsafe.Add(a, uint32(acJ)+uint32(_consts[282])))
	aTM = m.Env.PyDict_SetItem(m, aTK, aTL, jD)
	a = m.M
	if 0 <= aTM {
		goto yT
	}
	acK = f5
	acL = jD
	acM = hc
	acN = c5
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
	acW = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < acW {
		goto k2
	}
	acX = acW + -1
	*(*int32)(unsafe.Add(a, uint32(ls))) = acX
	if acX != 0 {
		goto k2
	}
	m.Env.X_Py_Dealloc(m, ls)
	a = m.M
k2:
	acY = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < acY {
		goto y2
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = acY + 1
y2:
	am = Fn8131(m, ch)
	a = m.M
	if am == 0 {
		apz = 521
		r4 = ch
		apA = 0
		goto wX
	}
	acZ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < acZ {
		goto k3
	}
	ac0 = acZ + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ac0
	if ac0 != 0 {
		goto k3
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
k3:
	ci = Fn8132(m, am)
	a = m.M
	if ci == 0 {
		cC = 521
		cD = ch
		cE = am
		goto i
	}
	ac1 = m.G1
	ac2 = *(*int32)(unsafe.Add(a, uint32(ac1)+uint32(_consts[284])))
	aTP = *(*int32)(unsafe.Add(a, uint32(ac1)+uint32(_consts[37])))
	Q = Fn8129(m, ci, am, ac2, ac2, aTP)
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
	aTQ = m.G1
	aTR = m.Env.PyDict_SetItemString(m, Q, aTQ+79956, ch)
	a = m.M
	if aTR < 0 {
		apn = ch
		goto k4
	}
y3:
	ac3 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ac3 {
		goto k5
	}
	ac4 = ac3 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ac4
	if ac4 != 0 {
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
	ac5 = 0
	c = ci
	d = Q
	e = 521
	f = ac5
	g = am
	h = ac5
	goto a
k4:
	c = ci
	d = Q
	e = 521
	f = apn
	g = am
	h = 0
	goto a
y4:
	aTS = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aTT = m.G10
	ac6 = m.G1
	ac7 = *(*int32)(unsafe.Add(a, uint32(ac6)+uint32(_consts[285])))
	ac8 = *(*int32)(unsafe.Add(a, uint32(ac6)+uint32(_consts[40])))
	if aTS != aTT {
		goto y5
	}
	aTU = m.Env.PyDict_SetItem(m, Q, ac8, ac7)
	a = m.M
	ac9 = aTU
y6:
	if 0 <= ac9 {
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
	aTV = m.Env.PyObject_SetItem(m, Q, ac8, ac7)
	a = m.M
	ac9 = aTV
	goto y6
y7:
	aTW = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aTX = m.G10
	ada = m.G1
	adb = *(*int32)(unsafe.Add(a, uint32(ada)+uint32(_consts[286])))
	adc = *(*int32)(unsafe.Add(a, uint32(ada)+uint32(_consts[42])))
	if aTW != aTX {
		goto y8
	}
	aTY = m.Env.PyDict_SetItem(m, Q, adc, adb)
	a = m.M
	add = aTY
y9:
	if 0 <= add {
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
	aTZ = m.Env.PyObject_SetItem(m, Q, adc, adb)
	a = m.M
	add = aTZ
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
	ade = m.G1
	aT0 = *(*int32)(unsafe.Add(a, uint32(ade)+uint32(_consts[287])))
	aT1 = *(*int32)(unsafe.Add(a, uint32(ade)+uint32(_consts[278])))
	aT2 = m.Env.PyDict_SetItem(m, hd, aT0, aT1)
	a = m.M
	if aT2 < 0 {
		goto k6
	}
	adf = m.G1
	aT3 = *(*int32)(unsafe.Add(a, uint32(adf)+uint32(_consts[34])))
	aT4 = *(*int32)(unsafe.Add(a, uint32(adf)+uint32(_consts[44])))
	aT5 = m.Env.PyDict_SetItem(m, hd, aT3, aT4)
	a = m.M
	if aT5 < 0 {
		goto k6
	}
	ne = m.G1
	aT6 = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[288])))
	aT7 = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[37])))
	aT8 = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[1])))
	aT9 = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[289])))
	he = Fn8128(m, ne+762128, aT6, aT7, aT8, aT9)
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
	aUa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, he)
	a = m.M
	aUb = m.Env.PyList_Append(m, eH, he)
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
	aUc = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aUd = m.G10
	aUe = m.G1
	adg = *(*int32)(unsafe.Add(a, uint32(aUe)+uint32(_consts[47])))
	if aUc != aUd {
		goto zc
	}
	aUf = m.Env.PyDict_SetItem(m, Q, adg, he)
	a = m.M
	adh = aUf
zd:
	if 0 <= adh {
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
	aUg = m.Env.PyObject_SetItem(m, Q, adg, he)
	a = m.M
	adh = aUg
	goto zd
ze:
	adi = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < adi {
		goto k7
	}
	adj = adi + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = adj
	if adj != 0 {
		goto k7
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
k7:
	aUh = m.G1
	aUi = *(*int32)(unsafe.Add(a, uint32(aUh)+uint32(_consts[284])))
	iy = Fn8130(m, ci, aUi, am, Q)
	a = m.M
	if iy == 0 {
		apn = eH
		goto k4
	}
	aUj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iy)
	a = m.M
	Fn8133(m, eH, iy)
	a = m.M
	adk = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < adk {
		goto k8
	}
	adl = adk + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = adl
	if adl != 0 {
		goto k8
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
k8:
	adm = m.G1
	aUk = *(*int32)(unsafe.Add(a, uint32(adm)+uint32(_consts[1])))
	aUl = *(*int32)(unsafe.Add(a, uint32(adm)+uint32(_consts[284])))
	aUm = m.Env.PyDict_SetItem(m, aUk, aUl, iy)
	a = m.M
	if !(0 <= aUm) {
		c = ci
		d = Q
		e = 521
		f = 0
		g = am
		h = iy
		goto a
	}
	adn = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < adn {
		goto k9
	}
	ado = adn + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = ado
	if ado != 0 {
		goto k9
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
k9:
	adp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < adp {
		goto la
	}
	adq = adp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = adq
	if adq != 0 {
		goto la
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
la:
	adr = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < adr {
		goto lb
	}
	ads = adr + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ads
	if ads != 0 {
		goto lb
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
lb:
	adt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < adt {
		goto lc
	}
	adu = adt + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = adu
	if adu != 0 {
		goto lc
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
lc:
	aUn = m.G1
	aUo = *(*int32)(unsafe.Add(a, uint32(aUn)+uint32(_consts[56])))
	lt = Fn8127(m, aUo)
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
	apl = 0
	apm = lt
zg:
	y = apl
	z = b
	A = 529
	B = apm
	C = 0
	goto e
zf:
	adv = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < adv {
		goto ld
	}
	adw = adv + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = adw
	if adw != 0 {
		goto ld
	}
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
ld:
	adx = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < adx {
		goto zh
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = adx + 1
zh:
	f6 = Fn8131(m, cj)
	a = m.M
	if f6 == 0 {
		apl = cj
		apm = cj
		goto zg
	}
	ady = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ady {
		goto le
	}
	adz = ady + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = adz
	if adz != 0 {
		goto le
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
le:
	hT = Fn8132(m, f6)
	a = m.M
	if hT != 0 {
		goto zi
	}
	adA = 0
	adD = adA
	adE = adA
zj:
	c = cj
	d = f6
	e = 529
	f = adD
	g = adE
	h = 0
	goto a
zk:
	if f6 == cj {
		goto lf
	}
	aUq = m.G1
	aUr = m.Env.PyDict_SetItemString(m, f7, aUq+79956, cj)
	a = m.M
	if 0 <= aUr {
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
	adB = m.G1
	adC = *(*int32)(unsafe.Add(a, uint32(adB)+uint32(_consts[290])))
	aUp = *(*int32)(unsafe.Add(a, uint32(adB)+uint32(_consts[37])))
	f7 = Fn8129(m, hT, f6, adC, adC, aUp)
	a = m.M
	if f7 != 0 {
		goto zk
	}
	adD = 0
	adE = hT
	goto zj
lf:
	adF = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < adF {
		goto lh
	}
	adG = adF + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = adG
	if adG != 0 {
		goto lh
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
lh:
	aUs = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	aUt = m.G10
	adH = m.G1
	adI = *(*int32)(unsafe.Add(a, uint32(adH)+uint32(_consts[291])))
	adJ = *(*int32)(unsafe.Add(a, uint32(adH)+uint32(_consts[42])))
	if aUs != aUt {
		goto zl
	}
	aUu = m.Env.PyDict_SetItem(m, f7, adJ, adI)
	a = m.M
	adK = aUu
zm:
	q5 = 0
	if q5 <= adK {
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
	aUv = m.Env.PyObject_SetItem(m, f7, adJ, adI)
	a = m.M
	adK = aUv
	goto zm
zn:
	aUw = m.G1
	aUx = *(*int32)(unsafe.Add(a, uint32(aUw)+uint32(_consts[290])))
	jE = Fn8130(m, hT, aUx, f6, f7)
	a = m.M
	if jE == 0 {
		rL = 0
		rM = q5
		goto lg
	}
	aUy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jE)
	a = m.M
	adL = m.G1
	aUz = *(*int32)(unsafe.Add(a, uint32(adL)+uint32(_consts[1])))
	aUA = *(*int32)(unsafe.Add(a, uint32(adL)+uint32(_consts[290])))
	aUB = m.Env.PyDict_SetItem(m, aUz, aUA, jE)
	a = m.M
	if !(0 <= aUB) {
		rL = jE
		rM = 0
		goto lg
	}
	adM = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < adM {
		goto li
	}
	adN = adM + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = adN
	if adN != 0 {
		goto li
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
li:
	adO = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < adO {
		goto lj
	}
	adP = adO + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = adP
	if adP != 0 {
		goto lj
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
lj:
	adQ = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < adQ {
		goto lk
	}
	adR = adQ + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = adR
	if adR != 0 {
		goto lk
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
lk:
	adS = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < adS {
		goto ll
	}
	adT = adS + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = adT
	if adT != 0 {
		goto ll
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
ll:
	aUC = m.G1
	aUD = *(*int32)(unsafe.Add(a, uint32(aUC)+uint32(_consts[55])))
	lu = Fn8127(m, aUD)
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
	adU = 0
	adY = lu
	adZ = adU
	ad0 = adU
zp:
	ad1 = 0
	c = ad1
	d = adY
	e = 533
	f = adZ
	g = ad0
	h = ad1
	goto a
zq:
	ad2 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ad2 {
		goto lm
	}
	ad3 = ad2 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad3
	if ad3 != 0 {
		goto lm
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
lm:
	hf = Fn8132(m, eI)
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
	adV = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < adV {
		goto ln
	}
	adW = adV + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = adW
	if adW != 0 {
		goto ln
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
ln:
	adX = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < adX {
		goto zs
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = adX + 1
zs:
	eI = Fn8131(m, bh)
	a = m.M
	if eI != 0 {
		goto zq
	}
	adY = bh
	adZ = 0
	ad0 = bh
	goto zp
zr:
	ad4 = m.G1
	ad5 = *(*int32)(unsafe.Add(a, uint32(ad4)+uint32(_consts[292])))
	aUE = *(*int32)(unsafe.Add(a, uint32(ad4)+uint32(_consts[37])))
	c6 = Fn8129(m, hf, eI, ad5, ad5, aUE)
	a = m.M
	if c6 == 0 {
		ad6 = 0
		c = ad6
		d = hf
		e = 533
		f = ad6
		g = bh
		h = eI
		goto a
	}
	if eI == bh {
		goto lo
	}
	aUF = m.G1
	aUG = m.Env.PyDict_SetItemString(m, c6, aUF+79956, bh)
	a = m.M
	if 0 <= aUG {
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
	ad7 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ad7 {
		goto lq
	}
	ad8 = ad7 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad8
	if ad8 != 0 {
		goto lq
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
lq:
	aUH = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	aUI = m.G10
	ad9 = m.G1
	aea = *(*int32)(unsafe.Add(a, uint32(ad9)+uint32(_consts[293])))
	aeb = *(*int32)(unsafe.Add(a, uint32(ad9)+uint32(_consts[40])))
	if aUH != aUI {
		goto zt
	}
	aUJ = m.Env.PyDict_SetItem(m, c6, aeb, aea)
	a = m.M
	aec = aUJ
zu:
	aed = 0
	if aed <= aec {
		goto zv
	}
	c = c6
	d = hf
	e = 534
	f = aed
	g = 0
	h = eI
	goto a
zt:
	aUK = m.Env.PyObject_SetItem(m, c6, aeb, aea)
	a = m.M
	aec = aUK
	goto zu
zv:
	aUL = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	aUM = m.G10
	aee = m.G1
	aef = *(*int32)(unsafe.Add(a, uint32(aee)+uint32(_consts[294])))
	aeg = *(*int32)(unsafe.Add(a, uint32(aee)+uint32(_consts[42])))
	if aUL != aUM {
		goto zw
	}
	aUN = m.Env.PyDict_SetItem(m, c6, aeg, aef)
	a = m.M
	aeh = aUN
zx:
	q6 = 0
	if q6 <= aeh {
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
	aUO = m.Env.PyObject_SetItem(m, c6, aeg, aef)
	a = m.M
	aeh = aUO
	goto zx
zy:
	aUP = m.G1
	aUQ = *(*int32)(unsafe.Add(a, uint32(aUP)+uint32(_consts[292])))
	jF = Fn8130(m, hf, aUQ, eI, c6)
	a = m.M
	if jF == 0 {
		rJ = q6
		rK = 0
		goto lp
	}
	aUR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jF)
	a = m.M
	aei = m.G1
	aUS = *(*int32)(unsafe.Add(a, uint32(aei)+uint32(_consts[1])))
	aUT = *(*int32)(unsafe.Add(a, uint32(aei)+uint32(_consts[292])))
	aUU = m.Env.PyDict_SetItem(m, aUS, aUT, jF)
	a = m.M
	if !(0 <= aUU) {
		rJ = 0
		rK = jF
		goto lp
	}
	aej = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < aej {
		goto lr
	}
	aek = aej + -1
	*(*int32)(unsafe.Add(a, uint32(jF))) = aek
	if aek != 0 {
		goto lr
	}
	m.Env.X_Py_Dealloc(m, jF)
	a = m.M
lr:
	ael = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ael {
		goto ls
	}
	aem = ael + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = aem
	if aem != 0 {
		goto ls
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
ls:
	aen = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < aen {
		goto lt
	}
	aeo = aen + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = aeo
	if aeo != 0 {
		goto lt
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
lt:
	aep = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < aep {
		goto lu
	}
	aeq = aep + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = aeq
	if aeq != 0 {
		goto lu
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
lu:
	aUV = m.G1
	aUW = *(*int32)(unsafe.Add(a, uint32(aUV)+uint32(_consts[56])))
	lv = Fn8127(m, aUW)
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
	aer = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < aer {
		goto lv
	}
	aes = aer + -1
	*(*int32)(unsafe.Add(a, uint32(lv))) = aes
	if aes != 0 {
		goto lv
	}
	m.Env.X_Py_Dealloc(m, lv)
	a = m.M
lv:
	aet = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aet {
		goto zz
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = aet + 1
zz:
	dU = Fn8131(m, ck)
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
	aeu = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aeu {
		goto lw
	}
	aev = aeu + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = aev
	if aev != 0 {
		goto lw
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
lw:
	f8 = Fn8132(m, dU)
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
	aew = m.G1
	aex = *(*int32)(unsafe.Add(a, uint32(aew)+uint32(_consts[295])))
	aUX = *(*int32)(unsafe.Add(a, uint32(aew)+uint32(_consts[37])))
	bi = Fn8129(m, f8, dU, aex, aex, aUX)
	a = m.M
	if bi != 0 {
		goto zA
	}
	aey = 0
	aez = aey
	aeA = aey
zB:
	c = dU
	d = ck
	e = 538
	f = aez
	g = aeA
	h = f8
	goto a
lx:
	aeB = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aeB {
		goto ly
	}
	aeC = aeB + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = aeC
	if aeC != 0 {
		goto ly
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ly:
	aU0 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	aU1 = m.G10
	aeD = m.G1
	aeE = *(*int32)(unsafe.Add(a, uint32(aeD)+uint32(_consts[296])))
	aeF = *(*int32)(unsafe.Add(a, uint32(aeD)+uint32(_consts[40])))
	if aU0 != aU1 {
		goto zC
	}
	aU2 = m.Env.PyDict_SetItem(m, bi, aeF, aeE)
	a = m.M
	aeG = aU2
zD:
	if 0 <= aeG {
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
	aUY = m.G1
	aUZ = m.Env.PyDict_SetItemString(m, bi, aUY+79956, ck)
	a = m.M
	if 0 <= aUZ {
		goto lx
	}
	aez = 0
	aeA = bi
	goto zB
zC:
	aU3 = m.Env.PyObject_SetItem(m, bi, aeF, aeE)
	a = m.M
	aeG = aU3
	goto zD
zE:
	aU4 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	aU5 = m.G10
	aeH = m.G1
	aeI = *(*int32)(unsafe.Add(a, uint32(aeH)+uint32(_consts[297])))
	aeJ = *(*int32)(unsafe.Add(a, uint32(aeH)+uint32(_consts[42])))
	if aU4 != aU5 {
		goto zF
	}
	aU6 = m.Env.PyDict_SetItem(m, bi, aeJ, aeI)
	a = m.M
	aeK = aU6
zG:
	if 0 <= aeK {
		goto zH
	}
	y = dU
	z = b
	A = 540
	B = bi
	C = f8
	goto e
zF:
	aU7 = m.Env.PyObject_SetItem(m, bi, aeJ, aeI)
	a = m.M
	aeK = aU7
	goto zG
zH:
	aU8 = m.G1
	aU9 = *(*int32)(unsafe.Add(a, uint32(aU8)+uint32(_consts[295])))
	jG = Fn8130(m, f8, aU9, dU, bi)
	a = m.M
	if jG == 0 {
		y = dU
		z = b
		A = 538
		B = bi
		C = f8
		goto e
	}
	aVa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jG)
	a = m.M
	aeL = 0
	aeM = m.G1
	aVb = *(*int32)(unsafe.Add(a, uint32(aeM)+uint32(_consts[1])))
	aVc = *(*int32)(unsafe.Add(a, uint32(aeM)+uint32(_consts[295])))
	aVd = m.Env.PyDict_SetItem(m, aVb, aVc, jG)
	a = m.M
	if !(aeL <= aVd) {
		c = dU
		d = jG
		e = 538
		f = aeL
		g = bi
		h = f8
		goto a
	}
	aeN = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < aeN {
		goto lz
	}
	aeO = aeN + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = aeO
	if aeO != 0 {
		goto lz
	}
	m.Env.X_Py_Dealloc(m, jG)
	a = m.M
lz:
	aeP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < aeP {
		goto lA
	}
	aeQ = aeP + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = aeQ
	if aeQ != 0 {
		goto lA
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
lA:
	aeR = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < aeR {
		goto lB
	}
	aeS = aeR + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = aeS
	if aeS != 0 {
		goto lB
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
lB:
	aeT = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < aeT {
		goto lC
	}
	aeU = aeT + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = aeU
	if aeU != 0 {
		goto lC
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
lC:
	aVe = m.G1
	aVf = *(*int32)(unsafe.Add(a, uint32(aVe)+uint32(_consts[55])))
	lw = Fn8127(m, aVf)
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
	aeV = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < aeV {
		goto lD
	}
	aeW = aeV + -1
	*(*int32)(unsafe.Add(a, uint32(lw))) = aeW
	if aeW != 0 {
		goto lD
	}
	m.Env.X_Py_Dealloc(m, lw)
	a = m.M
lD:
	aeX = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aeX {
		goto zI
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = aeX + 1
zI:
	dV = Fn8131(m, cl)
	a = m.M
	if dV == 0 {
		E = cl
		F = b
		G = 543
		H = cl
		goto f
	}
	aeY = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aeY {
		goto lE
	}
	aeZ = aeY + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = aeZ
	if aeZ != 0 {
		goto lE
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
lE:
	fp = Fn8132(m, dV)
	a = m.M
	if fp != 0 {
		goto zJ
	}
	apk = 0
zK:
	y = apk
	z = b
	A = 543
	B = dV
	C = cl
	goto e
zJ:
	ae0 = m.G1
	ae1 = *(*int32)(unsafe.Add(a, uint32(ae0)+uint32(_consts[298])))
	aVg = *(*int32)(unsafe.Add(a, uint32(ae0)+uint32(_consts[37])))
	bj = Fn8129(m, fp, dV, ae1, ae1, aVg)
	a = m.M
	if bj == 0 {
		apk = fp
		goto zK
	}
	if dV == cl {
		goto zL
	}
	ae2 = 0
	aVh = m.G1
	aVi = m.Env.PyDict_SetItemString(m, bj, aVh+79956, cl)
	a = m.M
	if !(ae2 <= aVi) {
		c = fp
		d = bj
		e = 543
		f = ae2
		g = dV
		h = cl
		goto a
	}
zL:
	ae3 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ae3 {
		goto lF
	}
	ae4 = ae3 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ae4
	if ae4 != 0 {
		goto lF
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
lF:
	aVj = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	aVk = m.G10
	ae5 = m.G1
	ae6 = *(*int32)(unsafe.Add(a, uint32(ae5)+uint32(_consts[299])))
	ae7 = *(*int32)(unsafe.Add(a, uint32(ae5)+uint32(_consts[40])))
	if aVj != aVk {
		goto zM
	}
	aVl = m.Env.PyDict_SetItem(m, bj, ae7, ae6)
	a = m.M
	ae8 = aVl
zN:
	ae9 = 0
	if ae9 <= ae8 {
		goto zO
	}
	c = fp
	d = bj
	e = 544
	f = ae9
	g = dV
	h = 0
	goto a
zM:
	aVm = m.Env.PyObject_SetItem(m, bj, ae7, ae6)
	a = m.M
	ae8 = aVm
	goto zN
zO:
	aVn = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	aVo = m.G10
	afa = m.G1
	afb = *(*int32)(unsafe.Add(a, uint32(afa)+uint32(_consts[300])))
	afc = *(*int32)(unsafe.Add(a, uint32(afa)+uint32(_consts[42])))
	if aVn != aVo {
		goto zP
	}
	aVp = m.Env.PyDict_SetItem(m, bj, afc, afb)
	a = m.M
	afd = aVp
zQ:
	q9 = 0
	if q9 <= afd {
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
	aVq = m.Env.PyObject_SetItem(m, bj, afc, afb)
	a = m.M
	afd = aVq
	goto zQ
zR:
	aVr = m.G1
	aVs = *(*int32)(unsafe.Add(a, uint32(aVr)+uint32(_consts[298])))
	jH = Fn8130(m, fp, aVs, dV, bj)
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
	aVt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jH)
	a = m.M
	afe = m.G1
	aVu = *(*int32)(unsafe.Add(a, uint32(afe)+uint32(_consts[1])))
	aVv = *(*int32)(unsafe.Add(a, uint32(afe)+uint32(_consts[298])))
	aVw = m.Env.PyDict_SetItem(m, aVu, aVv, jH)
	a = m.M
	if !(0 <= aVw) {
		c = fp
		d = bj
		e = 543
		f = 0
		g = dV
		h = jH
		goto a
	}
	aff = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < aff {
		goto lG
	}
	afg = aff + -1
	*(*int32)(unsafe.Add(a, uint32(jH))) = afg
	if afg != 0 {
		goto lG
	}
	m.Env.X_Py_Dealloc(m, jH)
	a = m.M
lG:
	afh = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < afh {
		goto lH
	}
	afi = afh + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = afi
	if afi != 0 {
		goto lH
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
lH:
	afj = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < afj {
		goto lI
	}
	afk = afj + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = afk
	if afk != 0 {
		goto lI
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
lI:
	afl = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < afl {
		goto lJ
	}
	afm = afl + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = afm
	if afm != 0 {
		goto lJ
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
lJ:
	aVx = m.G1
	aVy = *(*int32)(unsafe.Add(a, uint32(aVx)+uint32(_consts[55])))
	lx = Fn8127(m, aVy)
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
	api = 0
	apj = lx
zT:
	y = api
	z = b
	A = 548
	B = apj
	C = 0
	goto e
zS:
	afn = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < afn {
		goto lK
	}
	afo = afn + -1
	*(*int32)(unsafe.Add(a, uint32(lx))) = afo
	if afo != 0 {
		goto lK
	}
	m.Env.X_Py_Dealloc(m, lx)
	a = m.M
lK:
	afp = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < afp {
		goto zU
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = afp + 1
zU:
	f9 = Fn8131(m, cm)
	a = m.M
	if f9 == 0 {
		api = cm
		apj = cm
		goto zT
	}
	afq = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < afq {
		goto lL
	}
	afr = afq + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = afr
	if afr != 0 {
		goto lL
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
lL:
	hU = Fn8132(m, f9)
	a = m.M
	if hU != 0 {
		goto zV
	}
	afs = 0
	afv = afs
	afw = afs
zW:
	c = cm
	d = f9
	e = 548
	f = afv
	g = afw
	h = 0
	goto a
zX:
	if f9 == cm {
		goto lM
	}
	aVA = m.G1
	aVB = m.Env.PyDict_SetItemString(m, ga, aVA+79956, cm)
	a = m.M
	if 0 <= aVB {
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
	aft = m.G1
	afu = *(*int32)(unsafe.Add(a, uint32(aft)+uint32(_consts[301])))
	aVz = *(*int32)(unsafe.Add(a, uint32(aft)+uint32(_consts[37])))
	ga = Fn8129(m, hU, f9, afu, afu, aVz)
	a = m.M
	if ga != 0 {
		goto zX
	}
	afv = 0
	afw = hU
	goto zW
lM:
	afx = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < afx {
		goto lO
	}
	afy = afx + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = afy
	if afy != 0 {
		goto lO
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
lO:
	aVC = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	aVD = m.G10
	afz = m.G1
	afA = *(*int32)(unsafe.Add(a, uint32(afz)+uint32(_consts[302])))
	afB = *(*int32)(unsafe.Add(a, uint32(afz)+uint32(_consts[42])))
	if aVC != aVD {
		goto zY
	}
	aVE = m.Env.PyDict_SetItem(m, ga, afB, afA)
	a = m.M
	afC = aVE
zZ:
	ra = 0
	if ra <= afC {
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
	aVF = m.Env.PyObject_SetItem(m, ga, afB, afA)
	a = m.M
	afC = aVF
	goto zZ
z0:
	aVG = m.G1
	aVH = *(*int32)(unsafe.Add(a, uint32(aVG)+uint32(_consts[301])))
	jI = Fn8130(m, hU, aVH, f9, ga)
	a = m.M
	if jI == 0 {
		rH = 0
		rI = ra
		goto lN
	}
	aVI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jI)
	a = m.M
	afD = m.G1
	aVJ = *(*int32)(unsafe.Add(a, uint32(afD)+uint32(_consts[1])))
	aVK = *(*int32)(unsafe.Add(a, uint32(afD)+uint32(_consts[301])))
	aVL = m.Env.PyDict_SetItem(m, aVJ, aVK, jI)
	a = m.M
	if !(0 <= aVL) {
		rH = jI
		rI = 0
		goto lN
	}
	afE = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < afE {
		goto lP
	}
	afF = afE + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = afF
	if afF != 0 {
		goto lP
	}
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
lP:
	afG = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < afG {
		goto lQ
	}
	afH = afG + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = afH
	if afH != 0 {
		goto lQ
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
lQ:
	afI = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < afI {
		goto lR
	}
	afJ = afI + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = afJ
	if afJ != 0 {
		goto lR
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
lR:
	afK = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < afK {
		goto lS
	}
	afL = afK + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = afL
	if afL != 0 {
		goto lS
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
lS:
	aVM = m.G1
	aVN = *(*int32)(unsafe.Add(a, uint32(aVM)+uint32(_consts[55])))
	ly = Fn8127(m, aVN)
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
	afM = 0
	afQ = ly
	afR = afM
	afS = afM
z2:
	afT = 0
	c = afT
	d = afQ
	e = 552
	f = afR
	g = afS
	h = afT
	goto a
z3:
	afU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < afU {
		goto lT
	}
	afV = afU + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = afV
	if afV != 0 {
		goto lT
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
lT:
	hg = Fn8132(m, eJ)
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
	afN = *(*int32)(unsafe.Add(a, uint32(ly)))
	if 1073741823 < afN {
		goto lU
	}
	afO = afN + -1
	*(*int32)(unsafe.Add(a, uint32(ly))) = afO
	if afO != 0 {
		goto lU
	}
	m.Env.X_Py_Dealloc(m, ly)
	a = m.M
lU:
	afP = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < afP {
		goto z5
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = afP + 1
z5:
	eJ = Fn8131(m, bk)
	a = m.M
	if eJ != 0 {
		goto z3
	}
	afQ = bk
	afR = 0
	afS = bk
	goto z2
z4:
	afW = m.G1
	afX = *(*int32)(unsafe.Add(a, uint32(afW)+uint32(_consts[303])))
	aVO = *(*int32)(unsafe.Add(a, uint32(afW)+uint32(_consts[37])))
	c7 = Fn8129(m, hg, eJ, afX, afX, aVO)
	a = m.M
	if c7 == 0 {
		afY = 0
		c = afY
		d = hg
		e = 552
		f = afY
		g = bk
		h = eJ
		goto a
	}
	if eJ == bk {
		goto lV
	}
	aVP = m.G1
	aVQ = m.Env.PyDict_SetItemString(m, c7, aVP+79956, bk)
	a = m.M
	if 0 <= aVQ {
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
	afZ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < afZ {
		goto lX
	}
	af0 = afZ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = af0
	if af0 != 0 {
		goto lX
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
lX:
	aVR = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	aVS = m.G10
	af1 = m.G1
	af2 = *(*int32)(unsafe.Add(a, uint32(af1)+uint32(_consts[304])))
	af3 = *(*int32)(unsafe.Add(a, uint32(af1)+uint32(_consts[40])))
	if aVR != aVS {
		goto z6
	}
	aVT = m.Env.PyDict_SetItem(m, c7, af3, af2)
	a = m.M
	af4 = aVT
z7:
	af5 = 0
	if af5 <= af4 {
		goto z8
	}
	c = c7
	d = hg
	e = 553
	f = af5
	g = 0
	h = eJ
	goto a
z6:
	aVU = m.Env.PyObject_SetItem(m, c7, af3, af2)
	a = m.M
	af4 = aVU
	goto z7
z8:
	aVV = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	aVW = m.G10
	af6 = m.G1
	af7 = *(*int32)(unsafe.Add(a, uint32(af6)+uint32(_consts[305])))
	af8 = *(*int32)(unsafe.Add(a, uint32(af6)+uint32(_consts[42])))
	if aVV != aVW {
		goto z9
	}
	aVX = m.Env.PyDict_SetItem(m, c7, af8, af7)
	a = m.M
	af9 = aVX
Aa:
	rb = 0
	if rb <= af9 {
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
	aVY = m.Env.PyObject_SetItem(m, c7, af8, af7)
	a = m.M
	af9 = aVY
	goto Aa
Ab:
	aVZ = m.G1
	aV0 = *(*int32)(unsafe.Add(a, uint32(aVZ)+uint32(_consts[303])))
	jJ = Fn8130(m, hg, aV0, eJ, c7)
	a = m.M
	if jJ == 0 {
		rF = rb
		rG = 0
		goto lW
	}
	aV1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jJ)
	a = m.M
	aga = m.G1
	aV2 = *(*int32)(unsafe.Add(a, uint32(aga)+uint32(_consts[1])))
	aV3 = *(*int32)(unsafe.Add(a, uint32(aga)+uint32(_consts[303])))
	aV4 = m.Env.PyDict_SetItem(m, aV2, aV3, jJ)
	a = m.M
	if !(0 <= aV4) {
		rF = 0
		rG = jJ
		goto lW
	}
	agb = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < agb {
		goto lY
	}
	agc = agb + -1
	*(*int32)(unsafe.Add(a, uint32(jJ))) = agc
	if agc != 0 {
		goto lY
	}
	m.Env.X_Py_Dealloc(m, jJ)
	a = m.M
lY:
	agd = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < agd {
		goto lZ
	}
	age = agd + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = age
	if age != 0 {
		goto lZ
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
lZ:
	agf = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < agf {
		goto l0
	}
	agg = agf + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = agg
	if agg != 0 {
		goto l0
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
l0:
	agh = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < agh {
		goto l1
	}
	agi = agh + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = agi
	if agi != 0 {
		goto l1
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
l1:
	aV5 = m.G1
	aV6 = *(*int32)(unsafe.Add(a, uint32(aV5)+uint32(_consts[55])))
	lz = Fn8127(m, aV6)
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
	agj = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < agj {
		goto l2
	}
	agk = agj + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = agk
	if agk != 0 {
		goto l2
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
l2:
	agl = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < agl {
		goto Ac
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = agl + 1
Ac:
	dW = Fn8131(m, cn)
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
	agm = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < agm {
		goto l3
	}
	agn = agm + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = agn
	if agn != 0 {
		goto l3
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
l3:
	gb = Fn8132(m, dW)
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
	ago = m.G1
	agp = *(*int32)(unsafe.Add(a, uint32(ago)+uint32(_consts[306])))
	aV7 = *(*int32)(unsafe.Add(a, uint32(ago)+uint32(_consts[37])))
	bl = Fn8129(m, gb, dW, agp, agp, aV7)
	a = m.M
	if bl != 0 {
		goto Ad
	}
	agq = 0
	agr = agq
	ags = agq
Ae:
	c = dW
	d = cn
	e = 557
	f = agr
	g = ags
	h = gb
	goto a
l4:
	agt = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < agt {
		goto l5
	}
	agu = agt + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = agu
	if agu != 0 {
		goto l5
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
l5:
	aWa = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	aWb = m.G10
	agv = m.G1
	agw = *(*int32)(unsafe.Add(a, uint32(agv)+uint32(_consts[307])))
	agx = *(*int32)(unsafe.Add(a, uint32(agv)+uint32(_consts[40])))
	if aWa != aWb {
		goto Af
	}
	aWc = m.Env.PyDict_SetItem(m, bl, agx, agw)
	a = m.M
	agy = aWc
Ag:
	if 0 <= agy {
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
	aV8 = m.G1
	aV9 = m.Env.PyDict_SetItemString(m, bl, aV8+79956, cn)
	a = m.M
	if 0 <= aV9 {
		goto l4
	}
	agr = 0
	ags = bl
	goto Ae
Af:
	aWd = m.Env.PyObject_SetItem(m, bl, agx, agw)
	a = m.M
	agy = aWd
	goto Ag
Ah:
	aWe = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	aWf = m.G10
	agz = m.G1
	agA = *(*int32)(unsafe.Add(a, uint32(agz)+uint32(_consts[308])))
	agB = *(*int32)(unsafe.Add(a, uint32(agz)+uint32(_consts[42])))
	if aWe != aWf {
		goto Ai
	}
	aWg = m.Env.PyDict_SetItem(m, bl, agB, agA)
	a = m.M
	agC = aWg
Aj:
	if 0 <= agC {
		goto Ak
	}
	y = dW
	z = b
	A = 559
	B = bl
	C = gb
	goto e
Ai:
	aWh = m.Env.PyObject_SetItem(m, bl, agB, agA)
	a = m.M
	agC = aWh
	goto Aj
Ak:
	aWi = m.G1
	aWj = *(*int32)(unsafe.Add(a, uint32(aWi)+uint32(_consts[306])))
	jK = Fn8130(m, gb, aWj, dW, bl)
	a = m.M
	if jK == 0 {
		y = dW
		z = b
		A = 557
		B = bl
		C = gb
		goto e
	}
	aWk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jK)
	a = m.M
	agD = 0
	agE = m.G1
	aWl = *(*int32)(unsafe.Add(a, uint32(agE)+uint32(_consts[1])))
	aWm = *(*int32)(unsafe.Add(a, uint32(agE)+uint32(_consts[306])))
	aWn = m.Env.PyDict_SetItem(m, aWl, aWm, jK)
	a = m.M
	if !(agD <= aWn) {
		c = dW
		d = jK
		e = 557
		f = agD
		g = bl
		h = gb
		goto a
	}
	agF = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < agF {
		goto l6
	}
	agG = agF + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = agG
	if agG != 0 {
		goto l6
	}
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
l6:
	agH = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < agH {
		goto l7
	}
	agI = agH + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = agI
	if agI != 0 {
		goto l7
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
l7:
	agJ = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < agJ {
		goto l8
	}
	agK = agJ + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = agK
	if agK != 0 {
		goto l8
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
l8:
	agL = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < agL {
		goto l9
	}
	agM = agL + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = agM
	if agM != 0 {
		goto l9
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
l9:
	aWo = m.G1
	aWp = *(*int32)(unsafe.Add(a, uint32(aWo)+uint32(_consts[56])))
	lA = Fn8127(m, aWp)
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
	agN = *(*int32)(unsafe.Add(a, uint32(lA)))
	if 1073741823 < agN {
		goto ma
	}
	agO = agN + -1
	*(*int32)(unsafe.Add(a, uint32(lA))) = agO
	if agO != 0 {
		goto ma
	}
	m.Env.X_Py_Dealloc(m, lA)
	a = m.M
ma:
	agP = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < agP {
		goto Al
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = agP + 1
Al:
	eK = Fn8131(m, co)
	a = m.M
	if eK == 0 {
		E = co
		F = b
		G = 562
		H = co
		goto f
	}
	agQ = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < agQ {
		goto mb
	}
	agR = agQ + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = agR
	if agR != 0 {
		goto mb
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
mb:
	gc = Fn8132(m, eK)
	a = m.M
	if gc != 0 {
		goto Am
	}
	aph = 0
An:
	y = aph
	z = b
	A = 562
	B = eK
	C = co
	goto e
Am:
	agS = m.G1
	agT = *(*int32)(unsafe.Add(a, uint32(agS)+uint32(_consts[309])))
	aWq = *(*int32)(unsafe.Add(a, uint32(agS)+uint32(_consts[37])))
	eL = Fn8129(m, gc, eK, agT, agT, aWq)
	a = m.M
	if eL == 0 {
		aph = gc
		goto An
	}
	if eK == co {
		goto Ao
	}
	agU = 0
	aWr = m.G1
	aWs = m.Env.PyDict_SetItemString(m, eL, aWr+79956, co)
	a = m.M
	if !(agU <= aWs) {
		c = gc
		d = eL
		e = 562
		f = agU
		g = eK
		h = co
		goto a
	}
Ao:
	agV = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < agV {
		goto mc
	}
	agW = agV + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = agW
	if agW != 0 {
		goto mc
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
mc:
	aWt = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	aWu = m.G10
	agX = m.G1
	agY = *(*int32)(unsafe.Add(a, uint32(agX)+uint32(_consts[310])))
	agZ = *(*int32)(unsafe.Add(a, uint32(agX)+uint32(_consts[42])))
	if aWt != aWu {
		goto Ap
	}
	aWv = m.Env.PyDict_SetItem(m, eL, agZ, agY)
	a = m.M
	ag0 = aWv
Aq:
	re = 0
	if re <= ag0 {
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
	aWw = m.Env.PyObject_SetItem(m, eL, agZ, agY)
	a = m.M
	ag0 = aWw
	goto Aq
Ar:
	aWx = m.G1
	aWy = *(*int32)(unsafe.Add(a, uint32(aWx)+uint32(_consts[309])))
	jL = Fn8130(m, gc, aWy, eK, eL)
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
	aWz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jL)
	a = m.M
	ag1 = m.G1
	aWA = *(*int32)(unsafe.Add(a, uint32(ag1)+uint32(_consts[1])))
	aWB = *(*int32)(unsafe.Add(a, uint32(ag1)+uint32(_consts[309])))
	aWC = m.Env.PyDict_SetItem(m, aWA, aWB, jL)
	a = m.M
	if !(0 <= aWC) {
		c = gc
		d = eL
		e = 562
		f = 0
		g = eK
		h = jL
		goto a
	}
	ag2 = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < ag2 {
		goto md
	}
	ag3 = ag2 + -1
	*(*int32)(unsafe.Add(a, uint32(jL))) = ag3
	if ag3 != 0 {
		goto md
	}
	m.Env.X_Py_Dealloc(m, jL)
	a = m.M
md:
	ag4 = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < ag4 {
		goto me
	}
	ag5 = ag4 + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = ag5
	if ag5 != 0 {
		goto me
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
me:
	ag6 = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < ag6 {
		goto mf
	}
	ag7 = ag6 + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = ag7
	if ag7 != 0 {
		goto mf
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
mf:
	ag8 = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < ag8 {
		goto mg
	}
	ag9 = ag8 + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = ag9
	if ag9 != 0 {
		goto mg
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
mg:
	aWD = m.G1
	aWE = *(*int32)(unsafe.Add(a, uint32(aWD)+uint32(_consts[56])))
	lB = Fn8127(m, aWE)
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
	apf = 0
	apg = lB
At:
	y = apf
	z = b
	A = 566
	B = apg
	C = 0
	goto e
As:
	aha = *(*int32)(unsafe.Add(a, uint32(lB)))
	if 1073741823 < aha {
		goto mh
	}
	ahb = aha + -1
	*(*int32)(unsafe.Add(a, uint32(lB))) = ahb
	if ahb != 0 {
		goto mh
	}
	m.Env.X_Py_Dealloc(m, lB)
	a = m.M
mh:
	ahc = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ahc {
		goto Au
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = ahc + 1
Au:
	gd = Fn8131(m, cp)
	a = m.M
	if gd == 0 {
		apf = cp
		apg = cp
		goto At
	}
	ahd = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ahd {
		goto mi
	}
	ahe = ahd + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ahe
	if ahe != 0 {
		goto mi
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
mi:
	hV = Fn8132(m, gd)
	a = m.M
	if hV != 0 {
		goto Av
	}
	ahf = 0
	ahi = ahf
	ahj = ahf
Aw:
	c = cp
	d = gd
	e = 566
	f = ahi
	g = ahj
	h = 0
	goto a
Ax:
	if gd == cp {
		goto mj
	}
	aWG = m.G1
	aWH = m.Env.PyDict_SetItemString(m, ge, aWG+79956, cp)
	a = m.M
	if 0 <= aWH {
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
	ahg = m.G1
	ahh = *(*int32)(unsafe.Add(a, uint32(ahg)+uint32(_consts[311])))
	aWF = *(*int32)(unsafe.Add(a, uint32(ahg)+uint32(_consts[37])))
	ge = Fn8129(m, hV, gd, ahh, ahh, aWF)
	a = m.M
	if ge != 0 {
		goto Ax
	}
	ahi = 0
	ahj = hV
	goto Aw
mj:
	ahk = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ahk {
		goto ml
	}
	ahl = ahk + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ahl
	if ahl != 0 {
		goto ml
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
ml:
	aWI = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	aWJ = m.G10
	ahm = m.G1
	ahn = *(*int32)(unsafe.Add(a, uint32(ahm)+uint32(_consts[312])))
	aho = *(*int32)(unsafe.Add(a, uint32(ahm)+uint32(_consts[42])))
	if aWI != aWJ {
		goto Ay
	}
	aWK = m.Env.PyDict_SetItem(m, ge, aho, ahn)
	a = m.M
	ahp = aWK
Az:
	rf = 0
	if rf <= ahp {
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
	aWL = m.Env.PyObject_SetItem(m, ge, aho, ahn)
	a = m.M
	ahp = aWL
	goto Az
AA:
	aWM = m.G1
	aWN = *(*int32)(unsafe.Add(a, uint32(aWM)+uint32(_consts[311])))
	jM = Fn8130(m, hV, aWN, gd, ge)
	a = m.M
	if jM == 0 {
		rD = 0
		rE = rf
		goto mk
	}
	aWO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jM)
	a = m.M
	ahq = m.G1
	aWP = *(*int32)(unsafe.Add(a, uint32(ahq)+uint32(_consts[1])))
	aWQ = *(*int32)(unsafe.Add(a, uint32(ahq)+uint32(_consts[311])))
	aWR = m.Env.PyDict_SetItem(m, aWP, aWQ, jM)
	a = m.M
	if !(0 <= aWR) {
		rD = jM
		rE = 0
		goto mk
	}
	ahr = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < ahr {
		goto mm
	}
	ahs = ahr + -1
	*(*int32)(unsafe.Add(a, uint32(jM))) = ahs
	if ahs != 0 {
		goto mm
	}
	m.Env.X_Py_Dealloc(m, jM)
	a = m.M
mm:
	aht = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < aht {
		goto mn
	}
	ahu = aht + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = ahu
	if ahu != 0 {
		goto mn
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
mn:
	ahv = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < ahv {
		goto mo
	}
	ahw = ahv + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = ahw
	if ahw != 0 {
		goto mo
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
mo:
	ahx = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < ahx {
		goto mp
	}
	ahy = ahx + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = ahy
	if ahy != 0 {
		goto mp
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
mp:
	aWS = m.G1
	aWT = *(*int32)(unsafe.Add(a, uint32(aWS)+uint32(_consts[56])))
	lC = Fn8127(m, aWT)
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
	ahz = 0
	ahD = lC
	ahE = ahz
	ahF = ahz
AC:
	ahG = 0
	c = ahG
	d = ahD
	e = 570
	f = ahE
	g = ahF
	h = ahG
	goto a
AD:
	ahH = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ahH {
		goto mq
	}
	ahI = ahH + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ahI
	if ahI != 0 {
		goto mq
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
mq:
	hW = Fn8132(m, fq)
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
	ahA = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < ahA {
		goto mr
	}
	ahB = ahA + -1
	*(*int32)(unsafe.Add(a, uint32(lC))) = ahB
	if ahB != 0 {
		goto mr
	}
	m.Env.X_Py_Dealloc(m, lC)
	a = m.M
mr:
	ahC = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ahC {
		goto AF
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ahC + 1
AF:
	fq = Fn8131(m, bm)
	a = m.M
	if fq != 0 {
		goto AD
	}
	ahD = bm
	ahE = 0
	ahF = bm
	goto AC
AE:
	ahJ = m.G1
	ahK = *(*int32)(unsafe.Add(a, uint32(ahJ)+uint32(_consts[313])))
	aWU = *(*int32)(unsafe.Add(a, uint32(ahJ)+uint32(_consts[37])))
	gf = Fn8129(m, hW, fq, ahK, ahK, aWU)
	a = m.M
	if gf == 0 {
		ahL = 0
		c = ahL
		d = hW
		e = 570
		f = ahL
		g = bm
		h = fq
		goto a
	}
	if fq == bm {
		goto ms
	}
	aWV = m.G1
	aWW = m.Env.PyDict_SetItemString(m, gf, aWV+79956, bm)
	a = m.M
	if 0 <= aWW {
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
	ahM = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ahM {
		goto mu
	}
	ahN = ahM + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ahN
	if ahN != 0 {
		goto mu
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
mu:
	aWX = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	aWY = m.G10
	ahO = m.G1
	ahP = *(*int32)(unsafe.Add(a, uint32(ahO)+uint32(_consts[314])))
	ahQ = *(*int32)(unsafe.Add(a, uint32(ahO)+uint32(_consts[42])))
	if aWX != aWY {
		goto AG
	}
	aWZ = m.Env.PyDict_SetItem(m, gf, ahQ, ahP)
	a = m.M
	ahR = aWZ
AH:
	rg = 0
	if rg <= ahR {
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
	aW0 = m.Env.PyObject_SetItem(m, gf, ahQ, ahP)
	a = m.M
	ahR = aW0
	goto AH
AI:
	aW1 = m.G1
	aW2 = *(*int32)(unsafe.Add(a, uint32(aW1)+uint32(_consts[313])))
	jN = Fn8130(m, hW, aW2, fq, gf)
	a = m.M
	if jN == 0 {
		rB = rg
		rC = 0
		goto mt
	}
	aW3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jN)
	a = m.M
	ahS = m.G1
	aW4 = *(*int32)(unsafe.Add(a, uint32(ahS)+uint32(_consts[1])))
	aW5 = *(*int32)(unsafe.Add(a, uint32(ahS)+uint32(_consts[313])))
	aW6 = m.Env.PyDict_SetItem(m, aW4, aW5, jN)
	a = m.M
	if !(0 <= aW6) {
		rB = 0
		rC = jN
		goto mt
	}
	ahT = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < ahT {
		goto mv
	}
	ahU = ahT + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = ahU
	if ahU != 0 {
		goto mv
	}
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
mv:
	ahV = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < ahV {
		goto mw
	}
	ahW = ahV + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = ahW
	if ahW != 0 {
		goto mw
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
mw:
	ahX = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < ahX {
		goto mx
	}
	ahY = ahX + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = ahY
	if ahY != 0 {
		goto mx
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
mx:
	ahZ = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < ahZ {
		goto my
	}
	ah0 = ahZ + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = ah0
	if ah0 != 0 {
		goto my
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
my:
	aW7 = m.G1
	aW8 = *(*int32)(unsafe.Add(a, uint32(aW7)+uint32(_consts[56])))
	lD = Fn8127(m, aW8)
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
	ah1 = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < ah1 {
		goto mz
	}
	ah2 = ah1 + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = ah2
	if ah2 != 0 {
		goto mz
	}
	m.Env.X_Py_Dealloc(m, lD)
	a = m.M
mz:
	ah3 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ah3 {
		goto AJ
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = ah3 + 1
AJ:
	eM = Fn8131(m, cq)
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
	ah4 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ah4 {
		goto mA
	}
	ah5 = ah4 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ah5
	if ah5 != 0 {
		goto mA
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
mA:
	hh = Fn8132(m, eM)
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
	ah6 = m.G1
	ah7 = *(*int32)(unsafe.Add(a, uint32(ah6)+uint32(_consts[315])))
	aW9 = *(*int32)(unsafe.Add(a, uint32(ah6)+uint32(_consts[37])))
	eN = Fn8129(m, hh, eM, ah7, ah7, aW9)
	a = m.M
	if eN != 0 {
		goto AK
	}
	ah8 = 0
	apd = ah8
	ape = ah8
AL:
	c = eM
	d = cq
	e = 574
	f = apd
	g = ape
	h = hh
	goto a
AK:
	if eM == cq {
		goto AM
	}
	aXa = m.G1
	aXb = m.Env.PyDict_SetItemString(m, eN, aXa+79956, cq)
	a = m.M
	if !(0 <= aXb) {
		apd = 0
		ape = eN
		goto AL
	}
AM:
	ah9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ah9 {
		goto mB
	}
	aia = ah9 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = aia
	if aia != 0 {
		goto mB
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
mB:
	aXc = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	aXd = m.G10
	aib = m.G1
	aic = *(*int32)(unsafe.Add(a, uint32(aib)+uint32(_consts[316])))
	aid = *(*int32)(unsafe.Add(a, uint32(aib)+uint32(_consts[42])))
	if aXc != aXd {
		goto AN
	}
	aXe = m.Env.PyDict_SetItem(m, eN, aid, aic)
	a = m.M
	aie = aXe
AO:
	if 0 <= aie {
		goto AP
	}
	y = eM
	z = b
	A = 575
	B = eN
	C = hh
	goto e
AN:
	aXf = m.Env.PyObject_SetItem(m, eN, aid, aic)
	a = m.M
	aie = aXf
	goto AO
AP:
	aXg = m.G1
	aXh = *(*int32)(unsafe.Add(a, uint32(aXg)+uint32(_consts[315])))
	jO = Fn8130(m, hh, aXh, eM, eN)
	a = m.M
	if jO == 0 {
		y = eM
		z = b
		A = 574
		B = eN
		C = hh
		goto e
	}
	aXi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jO)
	a = m.M
	aif = m.G1
	aXj = *(*int32)(unsafe.Add(a, uint32(aif)+uint32(_consts[1])))
	aXk = *(*int32)(unsafe.Add(a, uint32(aif)+uint32(_consts[315])))
	aXl = m.Env.PyDict_SetItem(m, aXj, aXk, jO)
	a = m.M
	if !(0 <= aXl) {
		c = eM
		d = jO
		e = 574
		f = 0
		g = eN
		h = hh
		goto a
	}
	aig = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < aig {
		goto mC
	}
	aih = aig + -1
	*(*int32)(unsafe.Add(a, uint32(jO))) = aih
	if aih != 0 {
		goto mC
	}
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
mC:
	aii = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < aii {
		goto mD
	}
	aij = aii + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = aij
	if aij != 0 {
		goto mD
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
mD:
	aik = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < aik {
		goto mE
	}
	ail = aik + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = ail
	if ail != 0 {
		goto mE
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
mE:
	aim = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < aim {
		goto mF
	}
	ain = aim + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = ain
	if ain != 0 {
		goto mF
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
mF:
	aXm = m.G1
	aXn = *(*int32)(unsafe.Add(a, uint32(aXm)+uint32(_consts[56])))
	lE = Fn8127(m, aXn)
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
	aio = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < aio {
		goto mG
	}
	aip = aio + -1
	*(*int32)(unsafe.Add(a, uint32(lE))) = aip
	if aip != 0 {
		goto mG
	}
	m.Env.X_Py_Dealloc(m, lE)
	a = m.M
mG:
	aiq = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aiq {
		goto AQ
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = aiq + 1
AQ:
	eO = Fn8131(m, cr)
	a = m.M
	if eO == 0 {
		E = cr
		F = b
		G = 578
		H = cr
		goto f
	}
	air = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < air {
		goto mH
	}
	ais = air + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = ais
	if ais != 0 {
		goto mH
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
mH:
	gg = Fn8132(m, eO)
	a = m.M
	if gg != 0 {
		goto AR
	}
	apc = 0
AS:
	y = apc
	z = b
	A = 578
	B = eO
	C = cr
	goto e
AR:
	ait = m.G1
	aiu = *(*int32)(unsafe.Add(a, uint32(ait)+uint32(_consts[317])))
	aXo = *(*int32)(unsafe.Add(a, uint32(ait)+uint32(_consts[37])))
	eP = Fn8129(m, gg, eO, aiu, aiu, aXo)
	a = m.M
	if eP == 0 {
		apc = gg
		goto AS
	}
	if eO == cr {
		goto AT
	}
	aXp = m.G1
	aXq = m.Env.PyDict_SetItemString(m, eP, aXp+79956, cr)
	a = m.M
	if !(0 <= aXq) {
		c = gg
		d = eP
		e = 578
		f = 0
		g = eO
		h = cr
		goto a
	}
AT:
	aiv = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aiv {
		goto mI
	}
	aiw = aiv + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = aiw
	if aiw != 0 {
		goto mI
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
mI:
	aXr = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	aXs = m.G10
	aix = m.G1
	aiy = *(*int32)(unsafe.Add(a, uint32(aix)+uint32(_consts[318])))
	aiz = *(*int32)(unsafe.Add(a, uint32(aix)+uint32(_consts[42])))
	if aXr != aXs {
		goto AU
	}
	aXt = m.Env.PyDict_SetItem(m, eP, aiz, aiy)
	a = m.M
	aiA = aXt
AV:
	if 0 <= aiA {
		goto AW
	}
	aiB = 0
	c = gg
	d = eP
	e = 579
	f = aiB
	g = eO
	h = aiB
	goto a
AU:
	aXu = m.Env.PyObject_SetItem(m, eP, aiz, aiy)
	a = m.M
	aiA = aXu
	goto AV
AW:
	aXv = m.G1
	aXw = *(*int32)(unsafe.Add(a, uint32(aXv)+uint32(_consts[317])))
	jP = Fn8130(m, gg, aXw, eO, eP)
	a = m.M
	if jP == 0 {
		aiC = 0
		c = gg
		d = eP
		e = 578
		f = aiC
		g = eO
		h = aiC
		goto a
	}
	aXx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jP)
	a = m.M
	aiD = m.G1
	aXy = *(*int32)(unsafe.Add(a, uint32(aiD)+uint32(_consts[1])))
	aXz = *(*int32)(unsafe.Add(a, uint32(aiD)+uint32(_consts[317])))
	aXA = m.Env.PyDict_SetItem(m, aXy, aXz, jP)
	a = m.M
	if !(0 <= aXA) {
		c = gg
		d = eP
		e = 578
		f = 0
		g = eO
		h = jP
		goto a
	}
	aiE = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < aiE {
		goto mJ
	}
	aiF = aiE + -1
	*(*int32)(unsafe.Add(a, uint32(jP))) = aiF
	if aiF != 0 {
		goto mJ
	}
	m.Env.X_Py_Dealloc(m, jP)
	a = m.M
mJ:
	aiG = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < aiG {
		goto mK
	}
	aiH = aiG + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = aiH
	if aiH != 0 {
		goto mK
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
mK:
	aiI = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < aiI {
		goto mL
	}
	aiJ = aiI + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = aiJ
	if aiJ != 0 {
		goto mL
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
mL:
	aiK = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < aiK {
		goto mM
	}
	aiL = aiK + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = aiL
	if aiL != 0 {
		goto mM
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
mM:
	aXB = m.G1
	aXC = *(*int32)(unsafe.Add(a, uint32(aXB)+uint32(_consts[56])))
	lF = Fn8127(m, aXC)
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
	apa = 0
	apb = lF
AY:
	y = apa
	z = b
	A = 582
	B = apb
	C = 0
	goto e
AX:
	aiM = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < aiM {
		goto mN
	}
	aiN = aiM + -1
	*(*int32)(unsafe.Add(a, uint32(lF))) = aiN
	if aiN != 0 {
		goto mN
	}
	m.Env.X_Py_Dealloc(m, lF)
	a = m.M
mN:
	aiO = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aiO {
		goto AZ
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = aiO + 1
AZ:
	gh = Fn8131(m, cs)
	a = m.M
	if gh == 0 {
		apa = cs
		apb = cs
		goto AY
	}
	aiP = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aiP {
		goto mO
	}
	aiQ = aiP + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = aiQ
	if aiQ != 0 {
		goto mO
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
mO:
	hX = Fn8132(m, gh)
	a = m.M
	if hX != 0 {
		goto A0
	}
	aiR = 0
	ao8 = aiR
	ao9 = aiR
A1:
	c = cs
	d = gh
	e = 582
	f = ao8
	g = ao9
	h = 0
	goto a
A0:
	aiS = m.G1
	aiT = *(*int32)(unsafe.Add(a, uint32(aiS)+uint32(_consts[319])))
	aXD = *(*int32)(unsafe.Add(a, uint32(aiS)+uint32(_consts[37])))
	gi = Fn8129(m, hX, gh, aiT, aiT, aXD)
	a = m.M
	if gi == 0 {
		ao8 = 0
		ao9 = hX
		goto A1
	}
	if gh == cs {
		goto mP
	}
	aXE = m.G1
	aXF = m.Env.PyDict_SetItemString(m, gi, aXE+79956, cs)
	a = m.M
	if 0 <= aXF {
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
	aiU = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aiU {
		goto mR
	}
	aiV = aiU + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = aiV
	if aiV != 0 {
		goto mR
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
mR:
	aXG = *(*int32)(unsafe.Add(a, uint32(gi)+4))
	aXH = m.G10
	aiW = m.G1
	aiX = *(*int32)(unsafe.Add(a, uint32(aiW)+uint32(_consts[320])))
	aiY = *(*int32)(unsafe.Add(a, uint32(aiW)+uint32(_consts[42])))
	if aXG != aXH {
		goto A2
	}
	aXI = m.Env.PyDict_SetItem(m, gi, aiY, aiX)
	a = m.M
	aiZ = aXI
A3:
	if 0 <= aiZ {
		goto A4
	}
	ai0 = 0
	c = ai0
	d = gh
	e = 583
	f = ai0
	g = hX
	h = gi
	goto a
A2:
	aXJ = m.Env.PyObject_SetItem(m, gi, aiY, aiX)
	a = m.M
	aiZ = aXJ
	goto A3
A4:
	aXK = m.G1
	aXL = *(*int32)(unsafe.Add(a, uint32(aXK)+uint32(_consts[319])))
	jQ = Fn8130(m, hX, aXL, gh, gi)
	a = m.M
	if jQ == 0 {
		ai1 = 0
		rz = ai1
		rA = ai1
		goto mQ
	}
	aXM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jQ)
	a = m.M
	ai2 = m.G1
	aXN = *(*int32)(unsafe.Add(a, uint32(ai2)+uint32(_consts[1])))
	aXO = *(*int32)(unsafe.Add(a, uint32(ai2)+uint32(_consts[319])))
	aXP = m.Env.PyDict_SetItem(m, aXN, aXO, jQ)
	a = m.M
	if !(0 <= aXP) {
		rz = jQ
		rA = 0
		goto mQ
	}
	ai3 = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < ai3 {
		goto mS
	}
	ai4 = ai3 + -1
	*(*int32)(unsafe.Add(a, uint32(jQ))) = ai4
	if ai4 != 0 {
		goto mS
	}
	m.Env.X_Py_Dealloc(m, jQ)
	a = m.M
mS:
	ai5 = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < ai5 {
		goto mT
	}
	ai6 = ai5 + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = ai6
	if ai6 != 0 {
		goto mT
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
mT:
	ai7 = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < ai7 {
		goto mU
	}
	ai8 = ai7 + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = ai8
	if ai8 != 0 {
		goto mU
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
mU:
	ai9 = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < ai9 {
		goto mV
	}
	aja = ai9 + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = aja
	if aja != 0 {
		goto mV
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
mV:
	aXQ = m.G1
	aXR = *(*int32)(unsafe.Add(a, uint32(aXQ)+uint32(_consts[56])))
	lG = Fn8127(m, aXR)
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
	ajb = 0
	ao4 = lG
	ao5 = ajb
	ao6 = ajb
A6:
	ao7 = 0
	c = ao7
	d = ao4
	e = 586
	f = ao5
	g = ao6
	h = ao7
	goto a
A5:
	ajc = *(*int32)(unsafe.Add(a, uint32(lG)))
	if 1073741823 < ajc {
		goto mW
	}
	ajd = ajc + -1
	*(*int32)(unsafe.Add(a, uint32(lG))) = ajd
	if ajd != 0 {
		goto mW
	}
	m.Env.X_Py_Dealloc(m, lG)
	a = m.M
mW:
	aje = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < aje {
		goto A7
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = aje + 1
A7:
	fr = Fn8131(m, bn)
	a = m.M
	if fr == 0 {
		ao4 = bn
		ao5 = 0
		ao6 = bn
		goto A6
	}
	ajf = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ajf {
		goto mX
	}
	ajg = ajf + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ajg
	if ajg != 0 {
		goto mX
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
mX:
	hY = Fn8132(m, fr)
	a = m.M
	if hY == 0 {
		y = 0
		z = b
		A = 586
		B = bn
		C = fr
		goto e
	}
	ajh = m.G1
	aji = *(*int32)(unsafe.Add(a, uint32(ajh)+uint32(_consts[321])))
	aXS = *(*int32)(unsafe.Add(a, uint32(ajh)+uint32(_consts[37])))
	gj = Fn8129(m, hY, fr, aji, aji, aXS)
	a = m.M
	if gj == 0 {
		ajj = 0
		c = ajj
		d = hY
		e = 586
		f = ajj
		g = bn
		h = fr
		goto a
	}
	if fr == bn {
		goto mY
	}
	aXT = m.G1
	aXU = m.Env.PyDict_SetItemString(m, gj, aXT+79956, bn)
	a = m.M
	if 0 <= aXU {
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
	ajk = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ajk {
		goto m0
	}
	ajl = ajk + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ajl
	if ajl != 0 {
		goto m0
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
m0:
	aXV = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	aXW = m.G10
	ajm = m.G1
	ajn = *(*int32)(unsafe.Add(a, uint32(ajm)+uint32(_consts[322])))
	ajo = *(*int32)(unsafe.Add(a, uint32(ajm)+uint32(_consts[42])))
	if aXV != aXW {
		goto A8
	}
	aXX = m.Env.PyDict_SetItem(m, gj, ajo, ajn)
	a = m.M
	ajp = aXX
A9:
	if 0 <= ajp {
		goto Ba
	}
	ajq = 0
	c = gj
	d = hY
	e = 587
	f = ajq
	g = ajq
	h = fr
	goto a
A8:
	aXY = m.Env.PyObject_SetItem(m, gj, ajo, ajn)
	a = m.M
	ajp = aXY
	goto A9
Ba:
	aXZ = m.G1
	aX0 = *(*int32)(unsafe.Add(a, uint32(aXZ)+uint32(_consts[321])))
	jR = Fn8130(m, hY, aX0, fr, gj)
	a = m.M
	if jR == 0 {
		ajr = 0
		rx = ajr
		ry = ajr
		goto mZ
	}
	aX1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jR)
	a = m.M
	ajs = m.G1
	aX2 = *(*int32)(unsafe.Add(a, uint32(ajs)+uint32(_consts[1])))
	aX3 = *(*int32)(unsafe.Add(a, uint32(ajs)+uint32(_consts[321])))
	aX4 = m.Env.PyDict_SetItem(m, aX2, aX3, jR)
	a = m.M
	if !(0 <= aX4) {
		rx = 0
		ry = jR
		goto mZ
	}
	ajt = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < ajt {
		goto m1
	}
	aju = ajt + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = aju
	if aju != 0 {
		goto m1
	}
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
m1:
	ajv = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < ajv {
		goto m2
	}
	ajw = ajv + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = ajw
	if ajw != 0 {
		goto m2
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
m2:
	ajx = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < ajx {
		goto m3
	}
	ajy = ajx + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = ajy
	if ajy != 0 {
		goto m3
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
m3:
	ajz = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < ajz {
		goto m4
	}
	ajA = ajz + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = ajA
	if ajA != 0 {
		goto m4
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
m4:
	aX5 = m.G1
	aX6 = *(*int32)(unsafe.Add(a, uint32(aX5)+uint32(_consts[56])))
	lH = Fn8127(m, aX6)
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
	ajB = *(*int32)(unsafe.Add(a, uint32(lH)))
	if 1073741823 < ajB {
		goto m5
	}
	ajC = ajB + -1
	*(*int32)(unsafe.Add(a, uint32(lH))) = ajC
	if ajC != 0 {
		goto m5
	}
	m.Env.X_Py_Dealloc(m, lH)
	a = m.M
m5:
	ajD = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ajD {
		goto Bb
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = ajD + 1
Bb:
	eQ = Fn8131(m, ct)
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
	ajE = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ajE {
		goto m6
	}
	ajF = ajE + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ajF
	if ajF != 0 {
		goto m6
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
m6:
	hi = Fn8132(m, eQ)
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
	ajG = m.G1
	ajH = *(*int32)(unsafe.Add(a, uint32(ajG)+uint32(_consts[323])))
	aX7 = *(*int32)(unsafe.Add(a, uint32(ajG)+uint32(_consts[37])))
	eR = Fn8129(m, hi, eQ, ajH, ajH, aX7)
	a = m.M
	if eR != 0 {
		goto Bc
	}
	ajI = 0
	ao2 = ajI
	ao3 = ajI
Bd:
	c = eQ
	d = ct
	e = 590
	f = ao2
	g = ao3
	h = hi
	goto a
Bc:
	if eQ == ct {
		goto Be
	}
	aX8 = m.G1
	aX9 = m.Env.PyDict_SetItemString(m, eR, aX8+79956, ct)
	a = m.M
	if !(0 <= aX9) {
		ao2 = 0
		ao3 = eR
		goto Bd
	}
Be:
	ajJ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ajJ {
		goto m7
	}
	ajK = ajJ + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ajK
	if ajK != 0 {
		goto m7
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
m7:
	aYa = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	aYb = m.G10
	ajL = m.G1
	ajM = *(*int32)(unsafe.Add(a, uint32(ajL)+uint32(_consts[324])))
	ajN = *(*int32)(unsafe.Add(a, uint32(ajL)+uint32(_consts[42])))
	if aYa != aYb {
		goto Bf
	}
	aYc = m.Env.PyDict_SetItem(m, eR, ajN, ajM)
	a = m.M
	ajO = aYc
Bg:
	if 0 <= ajO {
		goto Bh
	}
	y = eQ
	z = b
	A = 591
	B = eR
	C = hi
	goto e
Bf:
	aYd = m.Env.PyObject_SetItem(m, eR, ajN, ajM)
	a = m.M
	ajO = aYd
	goto Bg
Bh:
	aYe = m.G1
	aYf = *(*int32)(unsafe.Add(a, uint32(aYe)+uint32(_consts[323])))
	jS = Fn8130(m, hi, aYf, eQ, eR)
	a = m.M
	if jS == 0 {
		y = eQ
		z = b
		A = 590
		B = eR
		C = hi
		goto e
	}
	aYg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jS)
	a = m.M
	ajP = m.G1
	aYh = *(*int32)(unsafe.Add(a, uint32(ajP)+uint32(_consts[1])))
	aYi = *(*int32)(unsafe.Add(a, uint32(ajP)+uint32(_consts[323])))
	aYj = m.Env.PyDict_SetItem(m, aYh, aYi, jS)
	a = m.M
	if !(0 <= aYj) {
		c = eQ
		d = jS
		e = 590
		f = 0
		g = eR
		h = hi
		goto a
	}
	ajQ = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < ajQ {
		goto m8
	}
	ajR = ajQ + -1
	*(*int32)(unsafe.Add(a, uint32(jS))) = ajR
	if ajR != 0 {
		goto m8
	}
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
m8:
	ajS = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < ajS {
		goto m9
	}
	ajT = ajS + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = ajT
	if ajT != 0 {
		goto m9
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
m9:
	ajU = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < ajU {
		goto na
	}
	ajV = ajU + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = ajV
	if ajV != 0 {
		goto na
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
na:
	ajW = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < ajW {
		goto nb
	}
	ajX = ajW + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = ajX
	if ajX != 0 {
		goto nb
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
nb:
	aYk = m.G1
	aYl = *(*int32)(unsafe.Add(a, uint32(aYk)+uint32(_consts[56])))
	lI = Fn8127(m, aYl)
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
	ajY = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < ajY {
		goto nc
	}
	ajZ = ajY + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = ajZ
	if ajZ != 0 {
		goto nc
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
nc:
	aj0 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aj0 {
		goto Bi
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = aj0 + 1
Bi:
	eS = Fn8131(m, cu)
	a = m.M
	if eS == 0 {
		E = cu
		F = b
		G = 594
		H = cu
		goto f
	}
	aj1 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aj1 {
		goto nd
	}
	aj2 = aj1 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = aj2
	if aj2 != 0 {
		goto nd
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
nd:
	gk = Fn8132(m, eS)
	a = m.M
	if gk != 0 {
		goto Bj
	}
	ao1 = 0
Bk:
	y = ao1
	z = b
	A = 594
	B = eS
	C = cu
	goto e
Bj:
	aj3 = m.G1
	aj4 = *(*int32)(unsafe.Add(a, uint32(aj3)+uint32(_consts[325])))
	aYm = *(*int32)(unsafe.Add(a, uint32(aj3)+uint32(_consts[37])))
	eT = Fn8129(m, gk, eS, aj4, aj4, aYm)
	a = m.M
	if eT == 0 {
		ao1 = gk
		goto Bk
	}
	if eS == cu {
		goto Bl
	}
	aYn = m.G1
	aYo = m.Env.PyDict_SetItemString(m, eT, aYn+79956, cu)
	a = m.M
	if !(0 <= aYo) {
		c = gk
		d = eT
		e = 594
		f = 0
		g = eS
		h = cu
		goto a
	}
Bl:
	aj5 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aj5 {
		goto ne
	}
	aj6 = aj5 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = aj6
	if aj6 != 0 {
		goto ne
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
ne:
	aYp = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	aYq = m.G10
	aj7 = m.G1
	aj8 = *(*int32)(unsafe.Add(a, uint32(aj7)+uint32(_consts[326])))
	aj9 = *(*int32)(unsafe.Add(a, uint32(aj7)+uint32(_consts[42])))
	if aYp != aYq {
		goto Bm
	}
	aYr = m.Env.PyDict_SetItem(m, eT, aj9, aj8)
	a = m.M
	aka = aYr
Bn:
	if 0 <= aka {
		goto Bo
	}
	akb = 0
	c = gk
	d = eT
	e = 595
	f = akb
	g = eS
	h = akb
	goto a
Bm:
	aYs = m.Env.PyObject_SetItem(m, eT, aj9, aj8)
	a = m.M
	aka = aYs
	goto Bn
Bo:
	aYt = m.G1
	aYu = *(*int32)(unsafe.Add(a, uint32(aYt)+uint32(_consts[325])))
	jT = Fn8130(m, gk, aYu, eS, eT)
	a = m.M
	if jT == 0 {
		akc = 0
		c = gk
		d = eT
		e = 594
		f = akc
		g = eS
		h = akc
		goto a
	}
	aYv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jT)
	a = m.M
	akd = m.G1
	aYw = *(*int32)(unsafe.Add(a, uint32(akd)+uint32(_consts[1])))
	aYx = *(*int32)(unsafe.Add(a, uint32(akd)+uint32(_consts[325])))
	aYy = m.Env.PyDict_SetItem(m, aYw, aYx, jT)
	a = m.M
	if !(0 <= aYy) {
		c = gk
		d = eT
		e = 594
		f = 0
		g = eS
		h = jT
		goto a
	}
	ake = *(*int32)(unsafe.Add(a, uint32(jT)))
	if 1073741823 < ake {
		goto nf
	}
	akf = ake + -1
	*(*int32)(unsafe.Add(a, uint32(jT))) = akf
	if akf != 0 {
		goto nf
	}
	m.Env.X_Py_Dealloc(m, jT)
	a = m.M
nf:
	akg = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < akg {
		goto ng
	}
	akh = akg + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = akh
	if akh != 0 {
		goto ng
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
ng:
	aki = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < aki {
		goto nh
	}
	akj = aki + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = akj
	if akj != 0 {
		goto nh
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
nh:
	akk = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < akk {
		goto ni
	}
	akl = akk + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = akl
	if akl != 0 {
		goto ni
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
ni:
	aYz = m.G1
	aYA = *(*int32)(unsafe.Add(a, uint32(aYz)+uint32(_consts[56])))
	lJ = Fn8127(m, aYA)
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
	aoZ = 0
	ao0 = lJ
Bq:
	y = aoZ
	z = b
	A = 598
	B = ao0
	C = 0
	goto e
Bp:
	akm = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < akm {
		goto nj
	}
	akn = akm + -1
	*(*int32)(unsafe.Add(a, uint32(lJ))) = akn
	if akn != 0 {
		goto nj
	}
	m.Env.X_Py_Dealloc(m, lJ)
	a = m.M
nj:
	ako = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < ako {
		goto Br
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = ako + 1
Br:
	gl = Fn8131(m, cv)
	a = m.M
	if gl == 0 {
		aoZ = cv
		ao0 = cv
		goto Bq
	}
	akp = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < akp {
		goto nk
	}
	akq = akp + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = akq
	if akq != 0 {
		goto nk
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
nk:
	hZ = Fn8132(m, gl)
	a = m.M
	if hZ != 0 {
		goto Bs
	}
	akr = 0
	aoX = akr
	aoY = akr
Bt:
	c = cv
	d = gl
	e = 598
	f = aoX
	g = aoY
	h = 0
	goto a
Bs:
	aks = m.G1
	akt = *(*int32)(unsafe.Add(a, uint32(aks)+uint32(_consts[327])))
	aYB = *(*int32)(unsafe.Add(a, uint32(aks)+uint32(_consts[37])))
	gm = Fn8129(m, hZ, gl, akt, akt, aYB)
	a = m.M
	if gm == 0 {
		aoX = 0
		aoY = hZ
		goto Bt
	}
	if gl == cv {
		goto nl
	}
	aYC = m.G1
	aYD = m.Env.PyDict_SetItemString(m, gm, aYC+79956, cv)
	a = m.M
	if 0 <= aYD {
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
	aku = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aku {
		goto nn
	}
	akv = aku + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = akv
	if akv != 0 {
		goto nn
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
nn:
	aYE = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	aYF = m.G10
	akw = m.G1
	akx = *(*int32)(unsafe.Add(a, uint32(akw)+uint32(_consts[328])))
	aky = *(*int32)(unsafe.Add(a, uint32(akw)+uint32(_consts[42])))
	if aYE != aYF {
		goto Bu
	}
	aYG = m.Env.PyDict_SetItem(m, gm, aky, akx)
	a = m.M
	akz = aYG
Bv:
	if 0 <= akz {
		goto Bw
	}
	akA = 0
	c = akA
	d = gl
	e = 599
	f = akA
	g = hZ
	h = gm
	goto a
Bu:
	aYH = m.Env.PyObject_SetItem(m, gm, aky, akx)
	a = m.M
	akz = aYH
	goto Bv
Bw:
	aYI = m.G1
	aYJ = *(*int32)(unsafe.Add(a, uint32(aYI)+uint32(_consts[327])))
	jU = Fn8130(m, hZ, aYJ, gl, gm)
	a = m.M
	if jU == 0 {
		akB = 0
		rv = akB
		rw = akB
		goto nm
	}
	aYK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jU)
	a = m.M
	akC = m.G1
	aYL = *(*int32)(unsafe.Add(a, uint32(akC)+uint32(_consts[1])))
	aYM = *(*int32)(unsafe.Add(a, uint32(akC)+uint32(_consts[327])))
	aYN = m.Env.PyDict_SetItem(m, aYL, aYM, jU)
	a = m.M
	if !(0 <= aYN) {
		rv = jU
		rw = 0
		goto nm
	}
	akD = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < akD {
		goto no
	}
	akE = akD + -1
	*(*int32)(unsafe.Add(a, uint32(jU))) = akE
	if akE != 0 {
		goto no
	}
	m.Env.X_Py_Dealloc(m, jU)
	a = m.M
no:
	akF = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < akF {
		goto np
	}
	akG = akF + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = akG
	if akG != 0 {
		goto np
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
np:
	akH = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < akH {
		goto nq
	}
	akI = akH + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = akI
	if akI != 0 {
		goto nq
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
nq:
	akJ = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < akJ {
		goto nr
	}
	akK = akJ + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = akK
	if akK != 0 {
		goto nr
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
nr:
	aYO = m.G1
	aYP = *(*int32)(unsafe.Add(a, uint32(aYO)+uint32(_consts[56])))
	lK = Fn8127(m, aYP)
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
	akL = 0
	aoT = lK
	aoU = akL
	aoV = akL
By:
	aoW = 0
	c = aoW
	d = aoT
	e = 602
	f = aoU
	g = aoV
	h = aoW
	goto a
Bx:
	akM = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < akM {
		goto ns
	}
	akN = akM + -1
	*(*int32)(unsafe.Add(a, uint32(lK))) = akN
	if akN != 0 {
		goto ns
	}
	m.Env.X_Py_Dealloc(m, lK)
	a = m.M
ns:
	akO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < akO {
		goto Bz
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = akO + 1
Bz:
	fs = Fn8131(m, bo)
	a = m.M
	if fs == 0 {
		aoT = bo
		aoU = 0
		aoV = bo
		goto By
	}
	akP = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < akP {
		goto nt
	}
	akQ = akP + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = akQ
	if akQ != 0 {
		goto nt
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
nt:
	h0 = Fn8132(m, fs)
	a = m.M
	if h0 == 0 {
		y = 0
		z = b
		A = 602
		B = bo
		C = fs
		goto e
	}
	akR = m.G1
	akS = *(*int32)(unsafe.Add(a, uint32(akR)+uint32(_consts[329])))
	aYQ = *(*int32)(unsafe.Add(a, uint32(akR)+uint32(_consts[37])))
	gn = Fn8129(m, h0, fs, akS, akS, aYQ)
	a = m.M
	if gn == 0 {
		akT = 0
		c = akT
		d = h0
		e = 602
		f = akT
		g = bo
		h = fs
		goto a
	}
	if fs == bo {
		goto nu
	}
	aYR = m.G1
	aYS = m.Env.PyDict_SetItemString(m, gn, aYR+79956, bo)
	a = m.M
	if 0 <= aYS {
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
	akU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < akU {
		goto nw
	}
	akV = akU + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = akV
	if akV != 0 {
		goto nw
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
nw:
	aYT = *(*int32)(unsafe.Add(a, uint32(gn)+4))
	aYU = m.G10
	akW = m.G1
	akX = *(*int32)(unsafe.Add(a, uint32(akW)+uint32(_consts[330])))
	akY = *(*int32)(unsafe.Add(a, uint32(akW)+uint32(_consts[42])))
	if aYT != aYU {
		goto BA
	}
	aYV = m.Env.PyDict_SetItem(m, gn, akY, akX)
	a = m.M
	akZ = aYV
BB:
	if 0 <= akZ {
		goto BC
	}
	ak0 = 0
	c = gn
	d = h0
	e = 603
	f = ak0
	g = ak0
	h = fs
	goto a
BA:
	aYW = m.Env.PyObject_SetItem(m, gn, akY, akX)
	a = m.M
	akZ = aYW
	goto BB
BC:
	aYX = m.G1
	aYY = *(*int32)(unsafe.Add(a, uint32(aYX)+uint32(_consts[329])))
	jV = Fn8130(m, h0, aYY, fs, gn)
	a = m.M
	if jV == 0 {
		ak1 = 0
		rt = ak1
		ru = ak1
		goto nv
	}
	aYZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jV)
	a = m.M
	ak2 = m.G1
	aY0 = *(*int32)(unsafe.Add(a, uint32(ak2)+uint32(_consts[1])))
	aY1 = *(*int32)(unsafe.Add(a, uint32(ak2)+uint32(_consts[329])))
	aY2 = m.Env.PyDict_SetItem(m, aY0, aY1, jV)
	a = m.M
	if !(0 <= aY2) {
		rt = 0
		ru = jV
		goto nv
	}
	ak3 = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < ak3 {
		goto nx
	}
	ak4 = ak3 + -1
	*(*int32)(unsafe.Add(a, uint32(jV))) = ak4
	if ak4 != 0 {
		goto nx
	}
	m.Env.X_Py_Dealloc(m, jV)
	a = m.M
nx:
	ak5 = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < ak5 {
		goto ny
	}
	ak6 = ak5 + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = ak6
	if ak6 != 0 {
		goto ny
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
ny:
	ak7 = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < ak7 {
		goto nz
	}
	ak8 = ak7 + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = ak8
	if ak8 != 0 {
		goto nz
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
nz:
	ak9 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < ak9 {
		goto nA
	}
	ala = ak9 + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = ala
	if ala != 0 {
		goto nA
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
nA:
	aY3 = m.G1
	aY4 = *(*int32)(unsafe.Add(a, uint32(aY3)+uint32(_consts[56])))
	lL = Fn8127(m, aY4)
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
	alb = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < alb {
		goto nB
	}
	alc = alb + -1
	*(*int32)(unsafe.Add(a, uint32(lL))) = alc
	if alc != 0 {
		goto nB
	}
	m.Env.X_Py_Dealloc(m, lL)
	a = m.M
nB:
	ald = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ald {
		goto BD
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = ald + 1
BD:
	dX = Fn8131(m, cw)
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
	ale = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ale {
		goto nC
	}
	alf = ale + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = alf
	if alf != 0 {
		goto nC
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
nC:
	gp = Fn8132(m, dX)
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
	alg = m.G1
	alh = *(*int32)(unsafe.Add(a, uint32(alg)+uint32(_consts[331])))
	aY5 = *(*int32)(unsafe.Add(a, uint32(alg)+uint32(_consts[37])))
	bp = Fn8129(m, gp, dX, alh, alh, aY5)
	a = m.M
	if bp != 0 {
		goto BE
	}
	ali = 0
	aoR = ali
	aoS = ali
BF:
	c = dX
	d = cw
	e = 606
	f = aoR
	g = aoS
	h = gp
	goto a
BE:
	if dX == cw {
		goto BG
	}
	aY6 = m.G1
	aY7 = m.Env.PyDict_SetItemString(m, bp, aY6+79956, cw)
	a = m.M
	if !(0 <= aY7) {
		aoR = 0
		aoS = bp
		goto BF
	}
BG:
	alj = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < alj {
		goto nD
	}
	alk = alj + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = alk
	if alk != 0 {
		goto nD
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
nD:
	aY8 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	aY9 = m.G10
	all = m.G1
	alm = *(*int32)(unsafe.Add(a, uint32(all)+uint32(_consts[332])))
	aln = *(*int32)(unsafe.Add(a, uint32(all)+uint32(_consts[40])))
	if aY8 != aY9 {
		goto BH
	}
	aZa = m.Env.PyDict_SetItem(m, bp, aln, alm)
	a = m.M
	alo = aZa
BI:
	if 0 <= alo {
		goto BJ
	}
	y = dX
	z = b
	A = 607
	B = bp
	C = gp
	goto e
BH:
	aZb = m.Env.PyObject_SetItem(m, bp, aln, alm)
	a = m.M
	alo = aZb
	goto BI
BJ:
	aZc = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	aZd = m.G10
	alp = m.G1
	alq = *(*int32)(unsafe.Add(a, uint32(alp)+uint32(_consts[333])))
	alr = *(*int32)(unsafe.Add(a, uint32(alp)+uint32(_consts[42])))
	if aZc != aZd {
		goto BK
	}
	aZe = m.Env.PyDict_SetItem(m, bp, alr, alq)
	a = m.M
	als = aZe
BL:
	if 0 <= als {
		goto BM
	}
	y = dX
	z = b
	A = 608
	B = bp
	C = gp
	goto e
BK:
	aZf = m.Env.PyObject_SetItem(m, bp, alr, alq)
	a = m.M
	als = aZf
	goto BL
BM:
	aZg = m.G1
	aZh = *(*int32)(unsafe.Add(a, uint32(aZg)+uint32(_consts[331])))
	jW = Fn8130(m, gp, aZh, dX, bp)
	a = m.M
	if jW == 0 {
		y = dX
		z = b
		A = 606
		B = bp
		C = gp
		goto e
	}
	aZi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jW)
	a = m.M
	alt = m.G1
	aZj = *(*int32)(unsafe.Add(a, uint32(alt)+uint32(_consts[1])))
	aZk = *(*int32)(unsafe.Add(a, uint32(alt)+uint32(_consts[331])))
	aZl = m.Env.PyDict_SetItem(m, aZj, aZk, jW)
	a = m.M
	if !(0 <= aZl) {
		c = dX
		d = jW
		e = 606
		f = 0
		g = bp
		h = gp
		goto a
	}
	alu = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < alu {
		goto nE
	}
	alv = alu + -1
	*(*int32)(unsafe.Add(a, uint32(jW))) = alv
	if alv != 0 {
		goto nE
	}
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
nE:
	alw = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < alw {
		goto nF
	}
	alx = alw + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = alx
	if alx != 0 {
		goto nF
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
nF:
	aly = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < aly {
		goto nG
	}
	alz = aly + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = alz
	if alz != 0 {
		goto nG
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
nG:
	alA = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < alA {
		goto nH
	}
	alB = alA + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = alB
	if alB != 0 {
		goto nH
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
nH:
	aZm = m.G1
	aZn = *(*int32)(unsafe.Add(a, uint32(aZm)+uint32(_consts[56])))
	lM = Fn8127(m, aZn)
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
	alC = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < alC {
		goto nI
	}
	alD = alC + -1
	*(*int32)(unsafe.Add(a, uint32(lM))) = alD
	if alD != 0 {
		goto nI
	}
	m.Env.X_Py_Dealloc(m, lM)
	a = m.M
nI:
	alE = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < alE {
		goto BN
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = alE + 1
BN:
	dY = Fn8131(m, cx)
	a = m.M
	if dY == 0 {
		E = cx
		F = b
		G = 611
		H = cx
		goto f
	}
	alF = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < alF {
		goto nJ
	}
	alG = alF + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = alG
	if alG != 0 {
		goto nJ
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
nJ:
	ft = Fn8132(m, dY)
	a = m.M
	if ft != 0 {
		goto BO
	}
	aoQ = 0
BP:
	y = aoQ
	z = b
	A = 611
	B = dY
	C = cx
	goto e
BO:
	alH = m.G1
	alI = *(*int32)(unsafe.Add(a, uint32(alH)+uint32(_consts[334])))
	aZo = *(*int32)(unsafe.Add(a, uint32(alH)+uint32(_consts[37])))
	bq = Fn8129(m, ft, dY, alI, alI, aZo)
	a = m.M
	if bq == 0 {
		aoQ = ft
		goto BP
	}
	if dY == cx {
		goto BQ
	}
	aZp = m.G1
	aZq = m.Env.PyDict_SetItemString(m, bq, aZp+79956, cx)
	a = m.M
	if !(0 <= aZq) {
		c = ft
		d = bq
		e = 611
		f = 0
		g = dY
		h = cx
		goto a
	}
BQ:
	alJ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < alJ {
		goto nK
	}
	alK = alJ + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = alK
	if alK != 0 {
		goto nK
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
nK:
	aZr = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	aZs = m.G10
	alL = m.G1
	alM = *(*int32)(unsafe.Add(a, uint32(alL)+uint32(_consts[335])))
	alN = *(*int32)(unsafe.Add(a, uint32(alL)+uint32(_consts[40])))
	if aZr != aZs {
		goto BR
	}
	aZt = m.Env.PyDict_SetItem(m, bq, alN, alM)
	a = m.M
	alO = aZt
BS:
	if 0 <= alO {
		goto BT
	}
	alP = 0
	c = ft
	d = bq
	e = 612
	f = alP
	g = dY
	h = alP
	goto a
BR:
	aZu = m.Env.PyObject_SetItem(m, bq, alN, alM)
	a = m.M
	alO = aZu
	goto BS
BT:
	aZv = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	aZw = m.G10
	alQ = m.G1
	alR = *(*int32)(unsafe.Add(a, uint32(alQ)+uint32(_consts[336])))
	alS = *(*int32)(unsafe.Add(a, uint32(alQ)+uint32(_consts[42])))
	if aZv != aZw {
		goto BU
	}
	aZx = m.Env.PyDict_SetItem(m, bq, alS, alR)
	a = m.M
	alT = aZx
BV:
	if 0 <= alT {
		goto BW
	}
	alU = 0
	c = ft
	d = bq
	e = 613
	f = alU
	g = dY
	h = alU
	goto a
BU:
	aZy = m.Env.PyObject_SetItem(m, bq, alS, alR)
	a = m.M
	alT = aZy
	goto BV
BW:
	aZz = m.G1
	aZA = *(*int32)(unsafe.Add(a, uint32(aZz)+uint32(_consts[334])))
	jX = Fn8130(m, ft, aZA, dY, bq)
	a = m.M
	if jX == 0 {
		alV = 0
		c = ft
		d = bq
		e = 611
		f = alV
		g = dY
		h = alV
		goto a
	}
	aZB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jX)
	a = m.M
	alW = m.G1
	aZC = *(*int32)(unsafe.Add(a, uint32(alW)+uint32(_consts[1])))
	aZD = *(*int32)(unsafe.Add(a, uint32(alW)+uint32(_consts[334])))
	aZE = m.Env.PyDict_SetItem(m, aZC, aZD, jX)
	a = m.M
	if !(0 <= aZE) {
		c = ft
		d = bq
		e = 611
		f = 0
		g = dY
		h = jX
		goto a
	}
	alX = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < alX {
		goto nL
	}
	alY = alX + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = alY
	if alY != 0 {
		goto nL
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
nL:
	alZ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < alZ {
		goto nM
	}
	al0 = alZ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = al0
	if al0 != 0 {
		goto nM
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
nM:
	al1 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < al1 {
		goto nN
	}
	al2 = al1 + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = al2
	if al2 != 0 {
		goto nN
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
nN:
	al3 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < al3 {
		goto nO
	}
	al4 = al3 + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = al4
	if al4 != 0 {
		goto nO
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
nO:
	aZF = m.G1
	aZG = *(*int32)(unsafe.Add(a, uint32(aZF)+uint32(_consts[56])))
	lN = Fn8127(m, aZG)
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
	aoO = 0
	aoP = lN
BY:
	y = aoO
	z = b
	A = 616
	B = aoP
	C = 0
	goto e
BX:
	al5 = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < al5 {
		goto nP
	}
	al6 = al5 + -1
	*(*int32)(unsafe.Add(a, uint32(lN))) = al6
	if al6 != 0 {
		goto nP
	}
	m.Env.X_Py_Dealloc(m, lN)
	a = m.M
nP:
	al7 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < al7 {
		goto BZ
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = al7 + 1
BZ:
	fu = Fn8131(m, cy)
	a = m.M
	if fu == 0 {
		aoO = cy
		aoP = cy
		goto BY
	}
	al8 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < al8 {
		goto nQ
	}
	al9 = al8 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = al9
	if al9 != 0 {
		goto nQ
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
nQ:
	hj = Fn8132(m, fu)
	a = m.M
	if hj != 0 {
		goto B0
	}
	ama = 0
	aoM = ama
	aoN = ama
B1:
	c = cy
	d = fu
	e = 616
	f = aoM
	g = aoN
	h = 0
	goto a
B0:
	amb = m.G1
	amc = *(*int32)(unsafe.Add(a, uint32(amb)+uint32(_consts[337])))
	aZH = *(*int32)(unsafe.Add(a, uint32(amb)+uint32(_consts[37])))
	c8 = Fn8129(m, hj, fu, amc, amc, aZH)
	a = m.M
	if c8 == 0 {
		aoM = 0
		aoN = hj
		goto B1
	}
	if fu == cy {
		goto nR
	}
	aZI = m.G1
	aZJ = m.Env.PyDict_SetItemString(m, c8, aZI+79956, cy)
	a = m.M
	if 0 <= aZJ {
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
	amd = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < amd {
		goto nT
	}
	ame = amd + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ame
	if ame != 0 {
		goto nT
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
nT:
	aZK = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	aZL = m.G10
	amf = m.G1
	amg = *(*int32)(unsafe.Add(a, uint32(amf)+uint32(_consts[338])))
	amh = *(*int32)(unsafe.Add(a, uint32(amf)+uint32(_consts[40])))
	if aZK != aZL {
		goto B2
	}
	aZM = m.Env.PyDict_SetItem(m, c8, amh, amg)
	a = m.M
	ami = aZM
B3:
	if 0 <= ami {
		goto B4
	}
	amj = 0
	c = amj
	d = fu
	e = 617
	f = amj
	g = hj
	h = c8
	goto a
B2:
	aZN = m.Env.PyObject_SetItem(m, c8, amh, amg)
	a = m.M
	ami = aZN
	goto B3
B4:
	aZO = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	aZP = m.G10
	amk = m.G1
	aml = *(*int32)(unsafe.Add(a, uint32(amk)+uint32(_consts[339])))
	amm = *(*int32)(unsafe.Add(a, uint32(amk)+uint32(_consts[42])))
	if aZO != aZP {
		goto B5
	}
	aZQ = m.Env.PyDict_SetItem(m, c8, amm, aml)
	a = m.M
	amn = aZQ
B6:
	if 0 <= amn {
		goto B7
	}
	amo = 0
	c = amo
	d = fu
	e = 618
	f = amo
	g = hj
	h = c8
	goto a
B5:
	aZR = m.Env.PyObject_SetItem(m, c8, amm, aml)
	a = m.M
	amn = aZR
	goto B6
B7:
	aZS = m.G1
	aZT = *(*int32)(unsafe.Add(a, uint32(aZS)+uint32(_consts[337])))
	jY = Fn8130(m, hj, aZT, fu, c8)
	a = m.M
	if jY == 0 {
		amp = 0
		rr = amp
		rs = amp
		goto nS
	}
	aZU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jY)
	a = m.M
	amq = m.G1
	aZV = *(*int32)(unsafe.Add(a, uint32(amq)+uint32(_consts[1])))
	aZW = *(*int32)(unsafe.Add(a, uint32(amq)+uint32(_consts[337])))
	aZX = m.Env.PyDict_SetItem(m, aZV, aZW, jY)
	a = m.M
	if !(0 <= aZX) {
		rr = jY
		rs = 0
		goto nS
	}
	amr = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < amr {
		goto nU
	}
	ams = amr + -1
	*(*int32)(unsafe.Add(a, uint32(jY))) = ams
	if ams != 0 {
		goto nU
	}
	m.Env.X_Py_Dealloc(m, jY)
	a = m.M
nU:
	amt = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < amt {
		goto nV
	}
	amu = amt + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = amu
	if amu != 0 {
		goto nV
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
nV:
	amv = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < amv {
		goto nW
	}
	amw = amv + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = amw
	if amw != 0 {
		goto nW
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
nW:
	amx = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < amx {
		goto nX
	}
	amy = amx + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = amy
	if amy != 0 {
		goto nX
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
nX:
	aZY = m.G1
	aZZ = *(*int32)(unsafe.Add(a, uint32(aZY)+uint32(_consts[56])))
	lO = Fn8127(m, aZZ)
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
	amz = 0
	aoI = lO
	aoJ = amz
	aoK = amz
B9:
	aoL = 0
	c = aoL
	d = aoI
	e = 621
	f = aoJ
	g = aoK
	h = aoL
	goto a
B8:
	amA = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < amA {
		goto nY
	}
	amB = amA + -1
	*(*int32)(unsafe.Add(a, uint32(lO))) = amB
	if amB != 0 {
		goto nY
	}
	m.Env.X_Py_Dealloc(m, lO)
	a = m.M
nY:
	amC = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < amC {
		goto Ca
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = amC + 1
Ca:
	fv = Fn8131(m, br)
	a = m.M
	if fv == 0 {
		aoI = br
		aoJ = 0
		aoK = br
		goto B9
	}
	amD = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < amD {
		goto nZ
	}
	amE = amD + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = amE
	if amE != 0 {
		goto nZ
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
nZ:
	h1 = Fn8132(m, fv)
	a = m.M
	if h1 == 0 {
		y = 0
		z = b
		A = 621
		B = br
		C = fv
		goto e
	}
	amF = m.G1
	amG = *(*int32)(unsafe.Add(a, uint32(amF)+uint32(_consts[340])))
	aZ0 = *(*int32)(unsafe.Add(a, uint32(amF)+uint32(_consts[37])))
	gq = Fn8129(m, h1, fv, amG, amG, aZ0)
	a = m.M
	if gq == 0 {
		amH = 0
		c = amH
		d = h1
		e = 621
		f = amH
		g = br
		h = fv
		goto a
	}
	if fv == br {
		goto n0
	}
	aZ1 = m.G1
	aZ2 = m.Env.PyDict_SetItemString(m, gq, aZ1+79956, br)
	a = m.M
	if 0 <= aZ2 {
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
	amI = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < amI {
		goto n2
	}
	amJ = amI + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = amJ
	if amJ != 0 {
		goto n2
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
n2:
	aZ3 = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	aZ4 = m.G10
	amK = m.G1
	amL = *(*int32)(unsafe.Add(a, uint32(amK)+uint32(_consts[341])))
	amM = *(*int32)(unsafe.Add(a, uint32(amK)+uint32(_consts[42])))
	if aZ3 != aZ4 {
		goto Cb
	}
	aZ5 = m.Env.PyDict_SetItem(m, gq, amM, amL)
	a = m.M
	amN = aZ5
Cc:
	if 0 <= amN {
		goto Cd
	}
	amO = 0
	c = gq
	d = h1
	e = 622
	f = amO
	g = amO
	h = fv
	goto a
Cb:
	aZ6 = m.Env.PyObject_SetItem(m, gq, amM, amL)
	a = m.M
	amN = aZ6
	goto Cc
Cd:
	aZ7 = m.G1
	aZ8 = *(*int32)(unsafe.Add(a, uint32(aZ7)+uint32(_consts[340])))
	jZ = Fn8130(m, h1, aZ8, fv, gq)
	a = m.M
	if jZ == 0 {
		amP = 0
		rp = amP
		rq = amP
		goto n1
	}
	aZ9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jZ)
	a = m.M
	amQ = m.G1
	a0a = *(*int32)(unsafe.Add(a, uint32(amQ)+uint32(_consts[1])))
	a0b = *(*int32)(unsafe.Add(a, uint32(amQ)+uint32(_consts[340])))
	a0c = m.Env.PyDict_SetItem(m, a0a, a0b, jZ)
	a = m.M
	if !(0 <= a0c) {
		rp = 0
		rq = jZ
		goto n1
	}
	amR = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < amR {
		goto n3
	}
	amS = amR + -1
	*(*int32)(unsafe.Add(a, uint32(jZ))) = amS
	if amS != 0 {
		goto n3
	}
	m.Env.X_Py_Dealloc(m, jZ)
	a = m.M
n3:
	amT = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < amT {
		goto n4
	}
	amU = amT + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = amU
	if amU != 0 {
		goto n4
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
n4:
	amV = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < amV {
		goto n5
	}
	amW = amV + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = amW
	if amW != 0 {
		goto n5
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
n5:
	amX = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < amX {
		goto n6
	}
	amY = amX + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = amY
	if amY != 0 {
		goto n6
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
n6:
	a0d = m.G1
	a0e = *(*int32)(unsafe.Add(a, uint32(a0d)+uint32(_consts[56])))
	lP = Fn8127(m, a0e)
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
	amZ = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < amZ {
		goto n7
	}
	am0 = amZ + -1
	*(*int32)(unsafe.Add(a, uint32(lP))) = am0
	if am0 != 0 {
		goto n7
	}
	m.Env.X_Py_Dealloc(m, lP)
	a = m.M
n7:
	am1 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < am1 {
		goto Ce
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = am1 + 1
Ce:
	eU = Fn8131(m, cz)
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
	am2 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < am2 {
		goto n8
	}
	am3 = am2 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = am3
	if am3 != 0 {
		goto n8
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
n8:
	hk = Fn8132(m, eU)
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
	am4 = m.G1
	am5 = *(*int32)(unsafe.Add(a, uint32(am4)+uint32(_consts[342])))
	a0f = *(*int32)(unsafe.Add(a, uint32(am4)+uint32(_consts[37])))
	eV = Fn8129(m, hk, eU, am5, am5, a0f)
	a = m.M
	if eV != 0 {
		goto Cf
	}
	am6 = 0
	aoG = am6
	aoH = am6
Cg:
	c = eU
	d = cz
	e = 625
	f = aoG
	g = aoH
	h = hk
	goto a
Cf:
	if eU == cz {
		goto Ch
	}
	a0g = m.G1
	a0h = m.Env.PyDict_SetItemString(m, eV, a0g+79956, cz)
	a = m.M
	if !(0 <= a0h) {
		aoG = 0
		aoH = eV
		goto Cg
	}
Ch:
	am7 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < am7 {
		goto n9
	}
	am8 = am7 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = am8
	if am8 != 0 {
		goto n9
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
n9:
	a0i = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	a0j = m.G10
	am9 = m.G1
	ana = *(*int32)(unsafe.Add(a, uint32(am9)+uint32(_consts[343])))
	anb = *(*int32)(unsafe.Add(a, uint32(am9)+uint32(_consts[42])))
	if a0i != a0j {
		goto Ci
	}
	a0k = m.Env.PyDict_SetItem(m, eV, anb, ana)
	a = m.M
	anc = a0k
Cj:
	if 0 <= anc {
		goto Ck
	}
	y = eU
	z = b
	A = 626
	B = eV
	C = hk
	goto e
Ci:
	a0l = m.Env.PyObject_SetItem(m, eV, anb, ana)
	a = m.M
	anc = a0l
	goto Cj
Ck:
	a0m = m.G1
	a0n = *(*int32)(unsafe.Add(a, uint32(a0m)+uint32(_consts[342])))
	j0 = Fn8130(m, hk, a0n, eU, eV)
	a = m.M
	if j0 == 0 {
		y = eU
		z = b
		A = 625
		B = eV
		C = hk
		goto e
	}
	a0o = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j0)
	a = m.M
	and = m.G1
	a0p = *(*int32)(unsafe.Add(a, uint32(and)+uint32(_consts[1])))
	a0q = *(*int32)(unsafe.Add(a, uint32(and)+uint32(_consts[342])))
	a0r = m.Env.PyDict_SetItem(m, a0p, a0q, j0)
	a = m.M
	if !(0 <= a0r) {
		c = eU
		d = j0
		e = 625
		f = 0
		g = eV
		h = hk
		goto a
	}
	ane = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < ane {
		goto oa
	}
	anf = ane + -1
	*(*int32)(unsafe.Add(a, uint32(j0))) = anf
	if anf != 0 {
		goto oa
	}
	m.Env.X_Py_Dealloc(m, j0)
	a = m.M
oa:
	ang = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < ang {
		goto ob
	}
	anh = ang + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = anh
	if anh != 0 {
		goto ob
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
ob:
	ani = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < ani {
		goto oc
	}
	anj = ani + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = anj
	if anj != 0 {
		goto oc
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
oc:
	ank = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < ank {
		goto od
	}
	anl = ank + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = anl
	if anl != 0 {
		goto od
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
od:
	a0s = m.G1
	a0t = *(*int32)(unsafe.Add(a, uint32(a0s)+uint32(_consts[56])))
	lQ = Fn8127(m, a0t)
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
	anm = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if 1073741823 < anm {
		goto oe
	}
	ann = anm + -1
	*(*int32)(unsafe.Add(a, uint32(lQ))) = ann
	if ann != 0 {
		goto oe
	}
	m.Env.X_Py_Dealloc(m, lQ)
	a = m.M
oe:
	ano = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ano {
		goto Cl
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ano + 1
Cl:
	dZ = Fn8131(m, cA)
	a = m.M
	if dZ == 0 {
		E = cA
		F = b
		G = 629
		H = cA
		goto f
	}
	anp = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < anp {
		goto of
	}
	anq = anp + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = anq
	if anq != 0 {
		goto of
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
of:
	fw = Fn8132(m, dZ)
	a = m.M
	if fw != 0 {
		goto Cm
	}
	aoF = 0
Cn:
	y = aoF
	z = b
	A = 629
	B = dZ
	C = cA
	goto e
Cm:
	anr = m.G1
	ans = *(*int32)(unsafe.Add(a, uint32(anr)+uint32(_consts[344])))
	a0u = *(*int32)(unsafe.Add(a, uint32(anr)+uint32(_consts[37])))
	bs = Fn8129(m, fw, dZ, ans, ans, a0u)
	a = m.M
	if bs == 0 {
		aoF = fw
		goto Cn
	}
	if dZ == cA {
		goto Co
	}
	a0v = m.G1
	a0w = m.Env.PyDict_SetItemString(m, bs, a0v+79956, cA)
	a = m.M
	if !(0 <= a0w) {
		c = fw
		d = bs
		e = 629
		f = 0
		g = dZ
		h = cA
		goto a
	}
Co:
	ant = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ant {
		goto og
	}
	anu = ant + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = anu
	if anu != 0 {
		goto og
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
og:
	a0x = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	a0y = m.G10
	anv = m.G1
	anw = *(*int32)(unsafe.Add(a, uint32(anv)+uint32(_consts[345])))
	anx = *(*int32)(unsafe.Add(a, uint32(anv)+uint32(_consts[40])))
	if a0x != a0y {
		goto Cp
	}
	a0z = m.Env.PyDict_SetItem(m, bs, anx, anw)
	a = m.M
	anz = a0z
Cq:
	if 0 <= anz {
		goto Cr
	}
	anA = 0
	c = fw
	d = bs
	e = 630
	f = anA
	g = dZ
	h = anA
	goto a
Cp:
	a0A = m.Env.PyObject_SetItem(m, bs, anx, anw)
	a = m.M
	anz = a0A
	goto Cq
Cr:
	a0B = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	a0C = m.G10
	anB = m.G1
	anC = *(*int32)(unsafe.Add(a, uint32(anB)+uint32(_consts[346])))
	anD = *(*int32)(unsafe.Add(a, uint32(anB)+uint32(_consts[42])))
	if a0B != a0C {
		goto Cs
	}
	a0D = m.Env.PyDict_SetItem(m, bs, anD, anC)
	a = m.M
	anE = a0D
Ct:
	if 0 <= anE {
		goto Cu
	}
	anF = 0
	c = fw
	d = bs
	e = 631
	f = anF
	g = dZ
	h = anF
	goto a
Cs:
	a0E = m.Env.PyObject_SetItem(m, bs, anD, anC)
	a = m.M
	anE = a0E
	goto Ct
Cu:
	a0F = m.G1
	a0G = *(*int32)(unsafe.Add(a, uint32(a0F)+uint32(_consts[344])))
	j1 = Fn8130(m, fw, a0G, dZ, bs)
	a = m.M
	if j1 == 0 {
		anG = 0
		c = fw
		d = bs
		e = 629
		f = anG
		g = dZ
		h = anG
		goto a
	}
	a0H = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j1)
	a = m.M
	anH = m.G1
	a0I = *(*int32)(unsafe.Add(a, uint32(anH)+uint32(_consts[1])))
	a0J = *(*int32)(unsafe.Add(a, uint32(anH)+uint32(_consts[344])))
	a0K = m.Env.PyDict_SetItem(m, a0I, a0J, j1)
	a = m.M
	if !(0 <= a0K) {
		c = fw
		d = bs
		e = 629
		f = 0
		g = dZ
		h = j1
		goto a
	}
	anI = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < anI {
		goto oh
	}
	anJ = anI + -1
	*(*int32)(unsafe.Add(a, uint32(j1))) = anJ
	if anJ != 0 {
		goto oh
	}
	m.Env.X_Py_Dealloc(m, j1)
	a = m.M
oh:
	anK = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < anK {
		goto oi
	}
	anL = anK + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = anL
	if anL != 0 {
		goto oi
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
oi:
	anM = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < anM {
		goto oj
	}
	anN = anM + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = anN
	if anN != 0 {
		goto oj
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
oj:
	anO = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < anO {
		goto ok
	}
	anP = anO + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = anP
	if anP != 0 {
		goto ok
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
ok:
	a0L = m.G1
	a0M = *(*int32)(unsafe.Add(a, uint32(a0L)+uint32(_consts[56])))
	lR = Fn8127(m, a0M)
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
	aoD = 0
	aoE = lR
Cw:
	y = aoD
	z = b
	A = 634
	B = aoE
	C = 0
	goto e
Cv:
	anQ = *(*int32)(unsafe.Add(a, uint32(lR)))
	if 1073741823 < anQ {
		goto ol
	}
	anR = anQ + -1
	*(*int32)(unsafe.Add(a, uint32(lR))) = anR
	if anR != 0 {
		goto ol
	}
	m.Env.X_Py_Dealloc(m, lR)
	a = m.M
ol:
	anS = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < anS {
		goto Cx
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = anS + 1
Cx:
	c9 = Fn8131(m, cB)
	a = m.M
	if c9 == 0 {
		aoD = cB
		aoE = cB
		goto Cw
	}
	anT = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < anT {
		goto om
	}
	anU = anT + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = anU
	if anU != 0 {
		goto om
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
om:
	eW = Fn8132(m, c9)
	a = m.M
	if eW != 0 {
		goto Cy
	}
	anV = 0
	aoB = anV
	aoC = anV
Cz:
	c = cB
	d = c9
	e = 634
	f = aoB
	g = aoC
	h = 0
	goto a
Cy:
	anW = m.G1
	anX = *(*int32)(unsafe.Add(a, uint32(anW)+uint32(_consts[347])))
	a0N = *(*int32)(unsafe.Add(a, uint32(anW)+uint32(_consts[37])))
	aa = Fn8129(m, eW, c9, anX, anX, a0N)
	a = m.M
	if aa == 0 {
		aoB = 0
		aoC = eW
		goto Cz
	}
	if c9 == cB {
		goto on
	}
	a0O = m.G1
	a0P = m.Env.PyDict_SetItemString(m, aa, a0O+79956, cB)
	a = m.M
	if 0 <= a0P {
		goto on
	}
	aoz = cB
	aoA = 0
CA:
	c = aoz
	d = c9
	e = 634
	f = aoA
	g = eW
	h = aa
	goto a
on:
	anY = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < anY {
		goto oo
	}
	anZ = anY + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = anZ
	if anZ != 0 {
		goto oo
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
oo:
	gr = m.Env.PyList_New(m, int32(0))
	a = m.M
	if gr == 0 {
		an0 = 0
		aoz = an0
		aoA = an0
		goto CA
	}
	a0Q = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	a0R = m.G10
	an1 = m.G1
	an2 = *(*int32)(unsafe.Add(a, uint32(an1)+uint32(_consts[348])))
	an3 = *(*int32)(unsafe.Add(a, uint32(an1)+uint32(_consts[40])))
	if a0Q != a0R {
		goto CB
	}
	a0S = m.Env.PyDict_SetItem(m, aa, an3, an2)
	a = m.M
	an4 = a0S
CC:
	if 0 <= an4 {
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
	a0T = m.Env.PyObject_SetItem(m, aa, an3, an2)
	a = m.M
	an4 = a0T
	goto CC
CD:
	a0U = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	a0V = m.G10
	an5 = m.G1
	an6 = *(*int32)(unsafe.Add(a, uint32(an5)+uint32(_consts[349])))
	an7 = *(*int32)(unsafe.Add(a, uint32(an5)+uint32(_consts[42])))
	if a0U != a0V {
		goto CE
	}
	a0W = m.Env.PyDict_SetItem(m, aa, an7, an6)
	a = m.M
	an8 = a0W
CF:
	if 0 <= an8 {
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
	a0X = m.Env.PyObject_SetItem(m, aa, an7, an6)
	a = m.M
	an8 = a0X
	goto CF
CG:
	gs = m.Env.PyDict_New(m)
	a = m.M
	if gs != 0 {
		goto CH
	}
	aoy = 0
CI:
	c = gr
	d = c9
	e = 641
	f = aoy
	g = eW
	h = aa
	goto a
CH:
	an9 = m.G1
	a0Y = *(*int32)(unsafe.Add(a, uint32(an9)+uint32(_consts[350])))
	a0Z = *(*int32)(unsafe.Add(a, uint32(an9)+uint32(_consts[41])))
	a00 = m.Env.PyDict_SetItem(m, gs, a0Y, a0Z)
	a = m.M
	if a00 < 0 {
		goto F
	}
	aoa = m.G1
	a01 = *(*int32)(unsafe.Add(a, uint32(aoa)+uint32(_consts[351])))
	a02 = *(*int32)(unsafe.Add(a, uint32(aoa)+uint32(_consts[17])))
	a03 = m.Env.PyDict_SetItem(m, gs, a01, a02)
	a = m.M
	if a03 < 0 {
		goto F
	}
	aob = m.G1
	a04 = *(*int32)(unsafe.Add(a, uint32(aob)+uint32(_consts[352])))
	a05 = *(*int32)(unsafe.Add(a, uint32(aob)+uint32(_consts[353])))
	a06 = m.Env.PyDict_SetItem(m, gs, a04, a05)
	a = m.M
	if a06 < 0 {
		goto F
	}
	aoc = m.G1
	a07 = *(*int32)(unsafe.Add(a, uint32(aoc)+uint32(_consts[34])))
	a08 = *(*int32)(unsafe.Add(a, uint32(aoc)+uint32(_consts[44])))
	a09 = m.Env.PyDict_SetItem(m, gs, a07, a08)
	a = m.M
	if a09 < 0 {
		goto F
	}
	ng = m.G1
	a1a = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[354])))
	a1b = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[37])))
	a1c = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[1])))
	a1d = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[355])))
	hl = Fn8128(m, ng+762144, a1a, a1b, a1c, a1d)
	a = m.M
	if hl == 0 {
		goto F
	}
	a1e = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hl)
	a = m.M
	a1f = m.Env.PyList_Append(m, gr, hl)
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
	a1g = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	a1h = m.G10
	a1i = m.G1
	aod = *(*int32)(unsafe.Add(a, uint32(a1i)+uint32(_consts[47])))
	if a1g != a1h {
		goto CJ
	}
	a1j = m.Env.PyDict_SetItem(m, aa, aod, hl)
	a = m.M
	aoe = a1j
CK:
	if 0 <= aoe {
		goto CL
	}
	aov = gr
	aow = hl
	aox = 641
CM:
	j = aov
	k = c9
	i = aow
	l = aox
	n = 0
	o = eW
	p = aa
	goto b
F:
	aoy = gs
	goto CI
CJ:
	a1k = m.Env.PyObject_SetItem(m, aa, aod, hl)
	a = m.M
	aoe = a1k
	goto CK
CL:
	aof = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < aof {
		goto op
	}
	aog = aof + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = aog
	if aog != 0 {
		goto op
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
op:
	a1l = m.G1
	a1m = *(*int32)(unsafe.Add(a, uint32(a1l)+uint32(_consts[347])))
	iz = Fn8130(m, eW, a1m, c9, aa)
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
	a1n = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iz)
	a = m.M
	Fn8133(m, gr, iz)
	a = m.M
	aoh = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < aoh {
		goto oq
	}
	aoi = aoh + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = aoi
	if aoi != 0 {
		goto oq
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
oq:
	aoj = m.G1
	a1o = *(*int32)(unsafe.Add(a, uint32(aoj)+uint32(_consts[1])))
	a1p = *(*int32)(unsafe.Add(a, uint32(aoj)+uint32(_consts[347])))
	a1q = m.Env.PyDict_SetItem(m, a1o, a1p, iz)
	a = m.M
	if !(0 <= a1q) {
		aov = 0
		aow = iz
		aox = 634
		goto CM
	}
	aok = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < aok {
		goto or
	}
	aol = aok + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = aol
	if aol != 0 {
		goto or
	}
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
or:
	aom = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aom {
		goto os
	}
	aon = aom + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aon
	if aon != 0 {
		goto os
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
os:
	aoo = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < aoo {
		goto ot
	}
	aop = aoo + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = aop
	if aop != 0 {
		goto ot
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
ot:
	aoq = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < aoq {
		goto ou
	}
	aor = aoq + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = aor
	if aor != 0 {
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
	aos = m.G1
	a1r = *(*int32)(unsafe.Add(a, uint32(aos)+uint32(_consts[1])))
	a1s = *(*int32)(unsafe.Add(a, uint32(aos)+uint32(_consts[356])))
	a1t = m.Env.PyDict_SetItem(m, a1r, a1s, lS)
	a = m.M
	if !(0 <= a1t) {
		or = 0
		c = or
		d = lS
		e = 1
		f = or
		g = or
		h = or
		goto a
	}
	aot = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < aot {
		h8 = b
		goto r
	}
	aou = aot + -1
	*(*int32)(unsafe.Add(a, uint32(lS))) = aou
	if aou != 0 {
		h8 = b
		goto r
	}
	m.Env.X_Py_Dealloc(m, lS)
	a = m.M
	h8 = b
	goto r
oz:
	a1B = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1B != 0 {
		h8 = q
		goto r
	}
	a1C = m.G1
	a1D = m.G3
	a1E = *(*int32)(unsafe.Add(a, uint32(a1D)))
	m.Env.PyErr_SetString(m, a1E, a1C+13180)
	a = m.M
	h8 = q
	goto r
oB:
	arv = 0
	goto oC
}
