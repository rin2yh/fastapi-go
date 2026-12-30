//go:build !arm64 && !amd64

package p6

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p5"
	"unsafe"
)

func Fn9134(m *base.Module, l0 int32) int32 {
	a := m.M
	var aeT, b, aeU, yc, aeV, aeW, aeX, yd, ye, q1, t4, yf, yg, yh, yi, yj int32
	var yk, t5, aeY, aeZ, ae0, ae1, t6, yl, t7, ym, ae2, yn, t8, ae3, yo, ae4 int32
	var yp, yq, yr, ys, yt, yu, yv, t9, cc, mE, yw, yx, ua, ae5, ae6, kh int32
	var q2, gU, ae7, ae8, yy, yz, ae9, yA, yB, ub, mF, afa, afb, uc, q3, ud int32
	var ue, q4, q5, uf, ug, q6, uh, afc, afd, yC, yD, q7, afe, q8, yE, yF int32
	var aff, yG, yH, ui, q9, yI, yJ, yK, uj, uk, yL, yM, yN, yO, yP, ul int32
	var cV, cW, afg, afh, afi, yQ, afj, yR, afk, yS, afl, yT, afm, yU, afn, yV int32
	var afo, yW, afp, yX, afq, yY, afr, afs, yZ, mG, y0, y1, y2, y3, aft, afu int32
	var y4, afv, afw, y5, afx, mH, mI, y6, y7, y8, y9, za, afy, zb, afz, afA int32
	var afB, afC, um, afD, afE, afF, afG, un, afH, afI, zc, afJ, afK, afL, afM, afN int32
	var afO, afP, afQ, e, mJ, afR, afS, ki, zd, afT, afU, afV, ze, zf, mK, afW int32
	var afX, kj, zg, afY, afZ, af0, zh, zi, zj, af1, uo, af2, gV, zk, af3, zl int32
	var kk, af4, af5, af6, cX, zm, zn, zo, zp, zq, af7, up, af8, gW, zr, af9 int32
	var zs, kl, aga, agb, agc, cY, zt, zu, zv, zw, zx, agd, uq, age, gX, zy int32
	var agf, zz, km, agg, agh, agi, cZ, zA, zB, zC, zD, ra, agj, zE, kn, ur int32
	var us, zF, ko, agk, agl, agm, zG, zH, zI, zJ, zK, kp, agn, ago, agp, agq int32
	var agr, zL, kq, mL, ags, agt, agu, agv, ut, zM, kr, agw, agx, agy, zN, zO int32
	var zP, zQ, zR, mM, agz, agA, agB, uu, agC, aD, mN, zS, zT, zU, zV, cv int32
	var zW, ks, zX, agD, agE, agF, zY, zZ, kt, z0, agG, agH, agI, z1, z2, ku int32
	var z3, agJ, agK, agL, z4, z5, kv, z6, agM, agN, agO, z7, z8, kw, agP, agQ int32
	var agR, c0, z9, Aa, Ab, Ac, Ad, agS, uv, agT, gY, Ae, agU, agV, kx, Af int32
	var agW, agX, agY, c1, Ag, Ah, Ai, Aj, Ak, agZ, uw, ag0, gZ, Al, ag1, ag2 int32
	var ky, Am, ag3, ag4, ag5, c2, An, Ao, Ap, Aq, Ar, ag6, ux, ag7, g0, As int32
	var ag8, At, kz, ag9, aha, ahb, c3, Au, Av, Aw, Ax, Ay, ahc, uy, ahd, g1 int32
	var Az, ahe, AA, kA, ahf, ahg, ahh, c4, AB, AC, AD, AE, uz, ahi, ahj, cw int32
	var AF, AG, rb, AH, kB, AI, ahk, ahl, ahm, AJ, AK, kC, ahn, aho, ahp, c5 int32
	var AL, AM, AN, AO, uA, ahq, ahr, AP, ahs, g2, AQ, aht, AR, kD, ahu, ahv int32
	var ahw, c6, AS, AT, AU, AV, uB, ahx, ahy, AW, ahz, g3, AX, ahA, AY, kE int32
	var ahB, ahC, ahD, c7, AZ, A0, A1, A2, uC, ahE, ahF, A3, ahG, g4, A4, ahH int32
	var A5, kF, ahI, ahJ, ahK, c8, A6, A7, A8, A9, uD, ahL, ahM, Ba, ahN, g5 int32
	var Bb, ahO, Bc, kG, ahP, ahQ, ahR, c9, Bd, Be, Bf, Bg, ahS, ahT, cx, ahU int32
	var ahV, ahW, ahX, Bh, Bi, Bj, Bk, Bl, mO, ahY, ahZ, kH, Bm, ah0, ah1, ah2 int32
	var Bn, Bo, uE, ah3, ah4, ah5, ah6, Bp, ah7, ah8, ah9, aia, al, aib, aic, aid int32
	var aie, aif, aig, aih, aii, aij, aik, ail, aim, ain, aio, aip, aiq, air, ais, ait int32
	var aiu, aiv, kI, Bq, Br, aiw, aix, aiy, Bs, Bt, Bu, rc, aiz, Bv, aiA, aiB int32
	var x, bW, Bw, Bx, aiC, aiD, aiE, By, Bz, aiF, aiG, aiH, BA, BB, aiI, aiJ int32
	var aiK, BC, BD, aiL, aiM, aiN, BE, BF, aiO, aiP, aiQ, BG, BH, aiR, aiS, aiT int32
	var BI, BJ, aiU, aiV, aiW, aiX, aiY, aiZ, BK, ai0, ai1, BL, BM, BN, BO, ai2 int32
	var ai3, ai4, BP, ai5, ai6, ai7, ai8, BQ, BR, ai9, aja, ajb, BS, ajc, ajd, aje int32
	var ajf, BT, BU, ajg, ajh, aji, BV, ajj, ajk, ajl, ajm, BW, BX, ajn, ajo, ajp int32
	var BY, ajq, ajr, ajs, ajt, BZ, B0, aju, ajv, ajw, B1, ajx, ajy, ajz, ajA, B2 int32
	var B3, ajB, ajC, ajD, B4, ajE, ajF, ajG, ajH, B5, B6, ajI, ajJ, ajK, B7, ajL int32
	var ajM, ajN, ajO, B8, uF, rd, da, mP, B9, Ca, ajP, ajQ, ajR, uG, mQ, ajS int32
	var ajT, ajU, ajV, db, kJ, ajW, mR, ajX, ajY, ajZ, Cb, aj0, aj1, Cc, dc, Cd int32
	var Ce, re, fm, Cf, Cg, aj2, aj3, aj4, rf, mS, aj5, aj6, aj7, aj8, g6, aj9 int32
	var mT, Ch, aka, akb, g7, Ci, Cj, akc, akd, ake, Ck, akf, akg, Cl, dd, Cm int32
	var Cn, kK, cd, Co, Cp, akh, aki, akj, Cq, Cr, akk, akl, akm, Cs, Ct, akn int32
	var ako, akp, rg, mU, akq, akr, aks, akt, de, aku, mV, akv, akw, akx, Cu, aky int32
	var akz, Cv, kL, Cw, Cx, Cy, akA, akB, uH, akC, cy, g8, akD, uI, akE, akF int32
	var fn, akG, Cz, akH, CA, akI, akJ, kM, g9, CB, CC, kN, CD, CE, kO, CF int32
	var akK, akL, akM, fo, CG, CH, CI, CJ, CK, CL, uJ, uK, akN, CM, akO, c int32
	var df, CN, CO, akP, akQ, akR, CP, CQ, akS, akT, akU, akV, akW, akX, CR, akY int32
	var akZ, CS, CT, CU, CV, CW, CX, ak0, ak1, mW, ha, CY, CZ, ak2, ak3, ak4 int32
	var C0, ak5, ak6, C1, kP, C2, C3, rh, cz, C4, C5, ak7, ak8, ak9, C6, C7 int32
	var ala, alb, alc, uL, mX, ald, ale, alf, alg, dg, kQ, alh, mY, ali, alj, alk int32
	var C8, all, alm, C9, mZ, Da, Db, ri, fp, Dc, Dd, aln, alo, alp, rj, m0 int32
	var alq, alr, als, alt, hb, alu, m1, De, alv, alw, hc, Df, Dg, alx, aly, alz int32
	var Dh, alA, alB, Di, m2, Dj, Dk, rk, fq, Dl, Dm, alC, alD, alE, rl, m3 int32
	var alF, alG, alH, alI, hd, alJ, m4, Dn, alK, alL, he, Do, Dp, alM, alN, alO int32
	var Dq, alP, alQ, Dr, m5, Ds, Dt, m6, dh, Du, alR, alS, alT, m7, uM, alU int32
	var alV, alW, alX, hf, alY, m8, Dv, alZ, al0, hg, Dw, Dx, al1, al2, al3, Dy int32
	var al4, al5, Dz, m9, DA, DB, rm, fr, DC, DD, al6, al7, al8, rn, na, al9 int32
	var ama, amb, amc, hh, amd, nb, DE, ame, amf, hi, DF, DG, amg, amh, ami, DH int32
	var amj, amk, DI, nc, DJ, DK, uN, fs, DL, DM, aml, amm, amn, ro, nd, amo int32
	var amp, amq, amr, di, ams, ne, amt, amu, amv, DN, amw, amx, DO, dj, DP, DQ int32
	var rp, ft, DR, DS, amy, amz, amA, rq, nf, amB, amC, amD, amE, hj, amF, ng int32
	var DT, amG, amH, hk, DU, DV, amI, amJ, amK, DW, amL, amM, DX, dk, DY, DZ int32
	var rr, fu, D0, D1, amN, amO, amP, rs, nh, amQ, amR, amS, amT, hl, amU, ni int32
	var D2, amV, amW, hm, D3, D4, amX, amY, amZ, D5, am0, am1, D6, dl, D7, D8 int32
	var rt, fv, D9, Ea, am2, am3, am4, ru, nj, am5, am6, am7, am8, hn, am9, nk int32
	var Eb, ana, anb, ho, Ec, Ed, anc, and, ane, Ee, anf, ang, Ef, dm, Eg, Eh int32
	var rv, dn, Ei, anh, ani, anj, nl, uO, ank, anl, anm, ann, do, ano, nm, anp int32
	var anq, anr, Ej, ans, ant, Ek, nn, El, Em, rw, fw, En, Eo, anu, anv, anw int32
	var rx, no, anx, anz, anA, anB, hp, anC, np, Ep, anD, anE, hq, Eq, Er, anF int32
	var anG, anH, Es, anI, anJ, Et, nq, Eu, Ev, uP, fx, Ew, Ex, anK, anL, anM int32
	var ry, nr, anN, anO, anP, anQ, dp, anR, ns, anS, anT, anU, Ey, anV, anW, Ez int32
	var dq, EA, EB, uQ, fy, EC, ED, anX, anY, anZ, rz, nt, an0, an1, an2, an3 int32
	var dr, an4, nu, an5, an6, an7, EE, an8, an9, EF, nv, EG, EH, uR, fz, EI int32
	var EJ, aoa, aob, aoc, rA, nw, aod, aoe, aof, aog, ds, aoh, nx, aoi, aoj, aok int32
	var EK, aol, aom, EL, dt, EM, EN, uS, fA, EO, EP, aon, aoo, aop, rB, ny int32
	var aoq, aor, aos, aot, du, aou, nz, aov, aow, aox, EQ, aoy, aoz, ER, nA, ES int32
	var ET, uT, dv, EU, EV, aoA, aoB, aoC, EW, EX, aoD, aoE, aoF, rC, nB, aoG int32
	var aoH, aoI, aoJ, dw, aoK, nC, aoL, aoM, aoN, EY, aoO, aoP, EZ, dx, E0, E1 int32
	var rD, cA, E2, E3, aoQ, aoR, aoS, fB, E4, aoT, aoU, aoV, nD, uU, aoW, aoX int32
	var aoY, aoZ, dy, ao0, nE, ao1, ao2, ao3, E5, ao4, ao5, E6, nF, E7, E8, uV int32
	var dz, E9, ao6, ao7, ao8, Fa, ao9, apa, apb, nG, uW, apc, apd, ape, apf, dA int32
	var apg, nH, aph, api, apj, Fb, apk, apl, Fc, dB, Fd, Fe, uX, dC, Ff, apm int32
	var apn, apo, Fg, app, apq, apr, nI, uY, aps, apt, apu, apv, dD, apw, nJ, apx int32
	var apy, apz, Fh, apA, apB, Fi, nK, Fj, Fk, uZ, dE, Fl, apC, apD, apE, Fm int32
	var apF, apG, apH, nL, u0, apI, apJ, apK, apL, dF, apM, nM, apN, apO, apP, Fn int32
	var apQ, apR, Fo, dG, Fp, Fq, u1, dH, Fr, apS, apT, apU, Fs, apV, apW, apX int32
	var nN, u2, apY, apZ, ap0, ap1, dI, ap2, nO, ap3, ap4, ap5, Ft, ap6, ap7, Fu int32
	var nP, Fv, Fw, u3, fC, Fx, ap8, ap9, aqa, nQ, u4, aqb, aqc, aqd, aqe, dJ int32
	var aqf, nR, aqg, aqh, aqi, Fy, aqj, aqk, Fz, dK, FA, FB, u5, fD, FC, aql int32
	var aqm, aqn, nS, u6, aqo, aqp, aqq, aqr, dL, aqs, nT, aqt, aqu, aqv, FD, aqw int32
	var aqx, FE, nU, FF, FG, nV, bL, aqy, aqz, aqA, aqB, aqC, aqD, aqE, aqF, aqG int32
	var aqH, aqI, aqJ, aqK, aqL, aqM, aqN, aqO, aqP, aqQ, aqR, aqS, aqT, aqU, aqV, aS int32
	var FH, aqW, aqX, aqY, FI, aqZ, aq0, aq1, FJ, aq2, aq3, aq4, FK, aq5, aq6, aq7 int32
	var FL, aq8, aq9, ara, FM, arb, arc, ard, FN, are, arf, arg, FO, arh, ari, arj int32
	var FP, ark, arl, arm, nW, arn, FQ, aro, arp, arq, dM, arr, FR, FS, FT, FU int32
	var FV, FW, hr, FX, FY, ars, art, aru, FZ, arv, arw, F0, dN, F1, F2, rE int32
	var cB, F3, arx, ary, arz, F4, arA, arB, arC, F5, arD, arE, arF, nX, arG, F6 int32
	var arH, arI, arJ, fE, arK, nY, hs, F7, F8, arL, arM, arN, F9, arO, arP, Ga int32
	var dO, Gb, Gc, rF, cC, Gd, arQ, arR, arS, Ge, arT, arU, arV, Gf, arW, arX int32
	var arY, nZ, arZ, Gg, ar0, ar1, ar2, fF, ar3, n0, ht, Gh, Gi, ar4, ar5, ar6 int32
	var Gj, ar7, ar8, Gk, dP, Gl, Gm, n1, cn, Gn, ar9, asa, asb, dQ, Go, asc int32
	var asd, ase, Gp, asf, asg, ash, n2, asi, Gq, asj, ask, asl, fG, asm, n3, hu int32
	var Gr, Gs, asn, aso, asp, Gt, asq, asr, Gu, dR, Gv, Gw, hv, ass, ast, dS int32
	var asu, asv, fH, asw, Gx, asx, Gy, asy, asz, fI, rG, Gz, GA, asA, asB, fJ int32
	var asC, GB, asD, GC, asE, asF, kR, GD, GE, kS, GF, GG, GH, asG, hw, GI int32
	var n4, GJ, GK, GL, GM, GN, GO, GP, GQ, GR, GS, hx, GT, GU, GV, GW int32
	var asH, asI, asJ, GX, asK, asL, GY, dT, GZ, G2, G4, asM, asN, asO, hy, asP int32
	var G9, asQ, asR, asS, dU, Ha, Hb, Hc, Hd, He, u7, asT, Hf, asU, d, dV int32
	var Hg, asV, asW, asX, Hh, asY, asZ, as0, as1, as2, as3, Hi, as4, as5, Hj, Hk int32
	var Hl, u8, as6, as7, n5, hz, Hm, Hn, as8, as9, ata, Ho, atb, atc, Hp, dW int32
	var Hq, Hr, u9, dX, Hs, atd, ate, atf, Ht, atg, ath, ati, n6, va, atj, atk int32
	var atl, atm, dY, atn, n7, ato, atp, atq, Hu, atr, ats, Hv, kT, Hw, Hx, rH int32
	var fK, Hy, att, atu, atv, n8, vb, atw, atx, aty, atz, hA, atA, n9, atB, atC int32
	var hB, Hz, HA, atD, atE, atF, HB, atG, atH, HC, kU, HD, HE, rI, fL, HF int32
	var atI, atJ, atK, oa, vc, atL, atM, atN, atO, hC, atP, ob, atQ, atR, hD, HG int32
	var HH, atS, atT, atU, HI, atV, atW, HJ, kV, HK, HL, rJ, fM, HM, atX, atY int32
	var atZ, oc, vd, at0, at1, at2, at3, hE, at4, od, at5, at6, hF, HN, HO, at7 int32
	var at8, at9, HP, aua, aub, HQ, kW, HR, HS, ve, fN, HT, auc, aud, aue, oe int32
	var vf, auf, aug, auh, aui, dZ, auj, of, auk, aul, aum, HU, aun, auo, HV, d0 int32
	var HW, HX, rK, fO, HY, aup, auq, aur, og, vg, aus, aut, auu, auv, hG, auw int32
	var oh, aux, auy, hH, HZ, H0, auz, auA, auB, H1, auC, auD, H2, d1, H3, H4 int32
	var vh, fP, H5, auE, auF, auG, oi, vi, auH, auI, auJ, auK, d2, auL, oj, auM int32
	var auN, auO, H6, auP, auQ, H7, d3, H8, H9, vj, fQ, Ia, auR, auS, auT, ok int32
	var vk, auU, auV, auW, auX, d4, auY, ol, auZ, au0, au1, Ib, au2, au3, Ic, d5 int32
	var Id, Ie, vl, fR, If, au4, au5, au6, om, vm, au7, au8, au9, ava, d6, avb int32
	var on, avc, avd, ave, Ig, avf, avg, Ih, d7, Ii, Ij, vn, fS, Ik, avh, avi int32
	var avj, oo, vo, avk, avl, avm, avn, d8, avo, op, avp, avq, avr, Il, avs, avt int32
	var Im, d9, In, Io, vp, fT, Ip, avu, avv, avw, oq, vq, avx, avy, avz, avA int32
	var ea, avB, or, avC, avD, avE, Iq, avF, avG, Ir, eb, Is, It, vr, ec, Iu int32
	var avH, avI, avJ, Iv, avK, avL, avM, os, vs, avN, avO, avP, avQ, ed, avR, ot int32
	var avS, avT, avU, Iw, avV, avW, Ix, ee, Iy, Iz, vt, ef, IA, avX, avY, avZ int32
	var IB, av0, av1, av2, ou, vu, av3, av4, av5, av6, eg, av7, ov, av8, av9, awa int32
	var IC, awb, awc, ID, eh, IE, IF, vv, fU, IG, awd, awe, awf, ow, vw, awg int32
	var awh, awi, awj, ei, awk, ox, awl, awm, awn, IH, awo, awp, II, ej, IJ, IK int32
	var vx, fV, IL, awq, awr, aws, oy, vy, awt, awu, awv, aww, ek, awx, oz, awy int32
	var awz, awA, IM, awB, awC, IN, el, IO, IP, IQ, awD, awE, hI, bM, kX, awF int32
	var awG, awH, awI, awJ, awK, awL, awM, awN, awO, awP, awQ, awR, awS, awT, awU, awV int32
	var awW, awX, awY, awZ, aw0, aw1, aw2, aw3, aw4, aw5, aw6, aH, IR, aw7, aw8, aw9 int32
	var IS, axa, axb, axc, IT, axd, axe, axf, IU, axg, axh, axi, IV, axj, axk, axl int32
	var IW, axm, axn, axo, IX, axp, axq, axr, IY, axs, axt, axu, IZ, axv, axw, axx int32
	var I0, axy, axz, axA, oA, axB, I1, axC, axD, axE, fW, axF, I2, I3, I4, I5 int32
	var I6, I7, kY, I8, I9, Ja, Jb, hJ, em, Jc, Jd, axG, axH, axI, Je, axJ int32
	var axK, Jf, kZ, Jg, Jh, Ji, axL, axM, hK, bN, axN, axO, axP, axQ, axR, axS int32
	var axT, axU, axV, axW, axX, axY, axZ, ax0, ax1, ax2, ax3, ax4, ax5, ax6, ax7, ax8 int32
	var ax9, aya, ayb, ayc, ayd, aye, aI, Jj, ayf, ayg, ayh, Jk, ayi, ayj, ayk, Jl int32
	var ayl, aym, ayn, Jm, ayo, ayp, ayq, Jn, ayr, ays, ayt, Jo, ayu, ayv, ayw, Jp int32
	var ayx, ayy, ayz, Jq, ayA, ayB, ayC, Jr, ayD, ayE, ayF, Js, ayG, ayH, ayI, oB int32
	var ayJ, Jt, ayK, ayL, ayM, fX, ayN, Ju, Jv, Jw, Jx, Jy, Jz, k0, JA, JB int32
	var JC, JD, hL, k1, JE, JF, ayO, ayP, ayQ, JG, ayR, ayS, JH, JI, JJ, oC int32
	var aT, ayT, ayU, ayV, ayW, ayX, ayY, ayZ, ay0, ay1, ay2, ay3, ay4, ay5, ay6, ay7 int32
	var ay8, ay9, aza, azb, azc, azd, aze, azf, azg, azh, azi, azj, azk, azl, azm, azn int32
	var azo, aJ, JK, azp, azq, azr, JL, azs, azt, azu, JM, azv, azw, azx, JN, azy int32
	var azz, azA, JO, azB, azC, azD, JP, azE, azF, azG, JQ, azH, azI, azJ, JR, azK int32
	var azL, azM, JS, azN, azO, azP, JT, azQ, azR, azS, oD, azT, JU, azU, azV, azW int32
	var en, azX, JV, JW, JX, JY, JZ, J0, hM, J1, J2, azY, azZ, az0, J3, az1 int32
	var az2, J4, k2, J5, J6, rL, cD, J7, az3, az4, az5, J8, az6, az7, az8, J9 int32
	var az9, aAa, aAb, oE, aAc, Ka, aAd, aAe, aAf, fY, aAg, oF, hN, Kb, Kc, aAh int32
	var aAi, aAj, Kd, aAk, aAl, Ke, k3, Kf, Kg, rM, cE, Kh, aAm, aAn, aAo, Ki int32
	var aAp, aAq, aAr, Kj, aAs, aAt, aAu, oG, aAv, Kk, aAw, aAx, aAy, fZ, aAz, oH int32
	var hO, Kl, Km, aAA, aAB, aAC, Kn, aAD, aAE, Ko, k4, Kp, Kq, rN, cF, Kr int32
	var aAF, aAG, aAH, Ks, aAI, aAJ, aAK, Kt, aAL, aAM, aAN, oI, aAO, Ku, aAP, aAQ int32
	var aAR, f0, aAS, oJ, hP, Kv, Kw, aAT, aAU, aAV, Kx, aAW, aAX, Ky, k5, Kz int32
	var KA, hQ, aAY, aAZ, eo, aA0, aA1, f1, aA2, KB, aA3, KC, aA4, aA5, f2, f3 int32
	var KD, KE, aA6, aA7, f4, aA8, KF, aA9, KG, aBa, aBb, k6, KH, KI, k7, KJ int32
	var KK, KL, aBc, hR, KM, oK, KN, KO, KP, KQ, KR, KS, KT, KU, KV, rO int32
	var hS, KW, KX, KY, KZ, aBd, aBe, aBf, K0, aBg, aBh, K1, k8, K2, K3, K4 int32
	var aBi, aBj, aBk, hT, aBl, K5, aBm, aBn, aBo, k9, K6, K7, K8, K9, aBp, aBq int32
	var hU, ep, La, Lb, aBr, aBs, aBt, Lc, Ld, aBu, aBv, aBw, vz, oL, aBx, aBy int32
	var aBz, aBA, hV, oM, aBB, oN, la, Le, Lf, Lg, Lh, rP, Li, aBC, aBD, aBE int32
	var Lj, Lk, aBF, aBG, lb, Ll, aU, vA, Lm, Ln, Lo, ce, Lp, Lq, Lr, cG int32
	var rQ, vB, Ls, aBH, aBI, eq, aBJ, aBK, Lt, Lu, aBL, aBM, hW, aBN, Lv, aBO int32
	var aBP, aBQ, Lw, Lx, Ly, Lz, LA, LB, LC, LD, aBR, aBS, lc, aV, LE, LF int32
	var LG, rR, aW, oO, LH, LI, bX, vC, LJ, aBT, aBU, ba, aBV, aBW, LK, LL int32
	var LM, vD, aBX, aBY, hX, aBZ, ld, rS, aB0, hY, LN, hZ, LO, LP, LQ, LR int32
	var LS, LT, LU, LV, aB1, aB2, aB3, LW, aB4, aB5, LX, LY, LZ, L0, aB6, aB7 int32
	var h0, L3, aB8, L5, L7, aB9, aCa, aCb, Ma, Mb, Mc, Md, Me, Mf, Mg, Mh int32
	var aCc, aCd, le, Mi, bb, oP, Mj, Mk, Ml, aK, Mm, Mn, bO, vE, Mo, aCe int32
	var aCf, aX, Mp, Mq, aCg, aCh, Mr, Ms, oQ, aCi, aCj, h1, aCk, lf, h2, vF int32
	var Mt, aCl, h3, Mu, h4, Mv, Mw, Mx, My, Mz, MA, aCm, aCn, aCo, MB, aCp int32
	var aCq, MC, rT, MD, ME, MF, aCr, aCs, h5, oR, aCt, MG, aCu, aCv, aCw, rU int32
	var MH, MI, MJ, MK, ML, MM, MN, MO, aCx, aCy, lg, bc, MP, MQ, MR, aY int32
	var MS, MT, bY, vG, MU, aCz, aCA, bd, aCB, aCC, MV, MW, rV, aCD, aCE, h6 int32
	var MX, MY, MZ, M0, rW, aCF, lh, h7, M1, aCG, h8, M2, h9, M3, M4, M5 int32
	var M6, M7, M8, M9, Na, Nb, Nc, aCH, aCI, aCJ, Nd, aCK, aCL, Ne, rX, Nf int32
	var Ng, aCM, aCN, ia, aCO, Nh, aCP, aCQ, aCR, rY, Ni, Nj, Nk, Nl, Nm, Nn int32
	var No, Np, aCS, aCT, li, Nq, be, Nr, Ns, Nt, aL, Nu, Nv, bP, vH, Nw int32
	var aCU, aCV, aZ, aCW, aCX, Nx, Ny, oS, aCY, aCZ, ib, aC0, lj, rZ, vI, Nz int32
	var aC1, ic, NA, id, NB, NC, ND, NE, NF, NG, aC2, aC3, aC4, NH, aC5, aC6 int32
	var NI, NJ, NK, aC7, aC8, ie, aC9, NL, aDa, aDb, aDc, NM, NN, NO, NP, NQ int32
	var NR, NS, NT, aDd, aDe, lk, bf, NU, NV, NW, r0, a0, NX, NY, bZ, vJ int32
	var NZ, aDf, aDg, bg, aDh, aDi, N0, N1, aDj, aDk, ig, N2, aDl, aDm, ll, oT int32
	var vK, aDn, ih, N3, ii, N4, N5, N6, N7, N8, N9, Oa, Ob, Oc, aDo, aDp int32
	var aDq, Od, aDr, aDs, Oe, Of, Og, Oh, aDt, aDu, ij, Oi, aDv, Oj, Ok, aDw int32
	var aDx, aDy, Ol, Om, On, Oo, Op, Oq, Or, Os, aDz, aDA, lm, Ot, bh, oU int32
	var Ou, Ov, Ow, aM, Ox, Oy, bQ, vL, Oz, aDB, aDC, a1, OA, OB, aDD, aDE int32
	var OC, OD, oV, aDF, aDG, ik, aDH, aDI, ln, il, vM, aDJ, im, OE, in, OF int32
	var OG, OH, OI, OJ, OK, aDK, aDL, aDM, OL, aDN, aDO, OM, r1, ON, OO, OP int32
	var aDP, aDQ, io, aDR, OQ, aDS, aDT, aDU, r2, OR, OS, OT, OU, OV, OW, OX int32
	var OY, aDV, aDW, lo, bi, OZ, O0, O1, ax, O2, O3, aE, vN, O4, aDX, aDY int32
	var ai, aDZ, aD0, O5, O6, vO, r3, aD1, aD2, ip, oW, aD3, lp, aD4, vP, aD5 int32
	var iq, O7, ir, O8, O9, Pa, Pb, Pc, Pd, vQ, aD6, aD7, aD8, Pe, aD9, aEa int32
	var Pf, r4, Pg, Ph, r5, f5, Pi, aEb, aEc, aEd, oX, vR, aEe, aEf, aEg, aEh int32
	var is, aEi, oY, aEj, aEk, it, Pj, Pk, aEl, aEm, aEn, Pl, aEo, aEp, Pm, r6 int32
	var Pn, Po, aEq, aEr, iu, aEs, Pp, aEt, aEu, aEv, r7, Pq, Pr, Ps, Pt, Pu int32
	var Pv, Pw, Px, aEw, aEx, lq, Py, bj, Pz, PA, PB, ay, PC, PD, aF, vS int32
	var PE, aEy, aEz, aj, aEA, aEB, PF, PG, vT, r8, aEC, aED, iv, PH, aEE, lr int32
	var r9, aEF, sa, aEG, iw, PI, ix, PJ, PK, PL, PM, PN, PO, aEH, aEI, aEJ int32
	var PP, aEK, aEL, PQ, PR, PS, sb, f6, PT, PU, aEM, aEN, aEO, oZ, vU, aEP int32
	var aEQ, aER, aES, iy, aET, o0, aEU, aEV, iz, PV, PW, aEW, aEX, aEY, PX, aEZ int32
	var aE0, PY, PZ, P0, aE1, aE2, iA, P1, aE3, P2, aE4, aE5, aE6, P3, P4, P5 int32
	var P6, P7, P8, P9, Qa, aE7, aE8, ls, bk, Qb, Qc, Qd, sc, a2, Qe, Qf int32
	var b0, vV, Qg, aE9, aFa, bl, aFb, aFc, Qh, Qi, Qj, aFd, aFe, iB, aFf, lt int32
	var vW, aFg, iC, Qk, iD, Ql, Qm, Qn, Qo, Qp, Qq, Qr, Qs, Qt, sd, aFh int32
	var aFi, aFj, Qu, aFk, aFl, Qv, Qw, Qx, Qy, aFm, aFn, iE, Qz, aFo, QA, QB int32
	var aFp, aFq, aFr, QC, QD, QE, QF, QG, QH, QI, QJ, aFs, aFt, lu, QK, bm int32
	var o1, QL, QM, QN, az, QO, QP, aG, vX, QQ, aFu, aFv, ak, QR, QS, aFw int32
	var aFx, QT, QU, vY, se, aFy, aFz, iF, aFA, lv, vZ, aFB, sf, aFC, aFD, aFE int32
	var iG, QV, iH, QW, QX, QY, QZ, Q0, Q1, aFF, aFG, aFH, Q2, aFI, aFJ, Q3 int32
	var sg, Q4, Q5, sh, f7, Q6, aFK, aFL, aFM, o2, v0, aFN, aFO, aFP, aFQ, iI int32
	var aFR, o3, aFS, aFT, iJ, Q7, Q8, aFU, aFV, aFW, Q9, aFX, aFY, Ra, si, Rb int32
	var Rc, Rd, aFZ, aF0, iK, aF1, Re, aF2, aF3, aF4, sj, Rf, Rg, Rh, Ri, Rj int32
	var Rk, Rl, Rm, aF5, aF6, lw, bn, Rn, Ro, Rp, a3, Rq, Rr, b1, v1, Rs int32
	var aF7, aF8, bo, aF9, aGa, Rt, Ru, sk, aGb, aGc, iL, Rv, aGd, aGe, lx, Rw int32
	var Rx, aGf, iM, Ry, iN, Rz, RA, RB, RC, RD, RE, RF, RG, RH, v2, aGg int32
	var aGh, aGi, RI, aGj, aGk, RJ, sl, RK, RL, aGl, aGm, iO, aGn, RM, aGo, aGp int32
	var aGq, sm, RN, RO, RP, RQ, RR, RS, RT, RU, aGr, aGs, ly, RV, bp, RW int32
	var RX, RY, aN, RZ, R0, bR, v3, R1, aGt, aGu, a4, aGv, aGw, R2, R3, o4 int32
	var aGx, aGy, iP, aGz, aGA, lz, sn, v4, v5, aGB, aGC, iQ, R4, iR, R5, R6 int32
	var R7, R8, R9, Sa, aGD, aGE, aGF, Sb, aGG, aGH, Sc, Sd, Se, aGI, aGJ, iS int32
	var Sf, aGK, Sg, aGL, aGM, aGN, Sh, Si, Sj, Sk, Sl, Sm, Sn, So, aGO, aGP int32
	var lA, bq, Sp, Sq, Sr, so, a5, Ss, St, b2, v6, Su, aGQ, aGR, br, aGS int32
	var aGT, Sv, Sw, aGU, aGV, iT, Sx, v7, aGW, aGX, lB, lC, v8, v9, aGY, aGZ int32
	var iU, Sy, iV, Sz, SA, SB, SC, SD, SE, SF, SG, SH, sp, aG0, aG1, aG2 int32
	var SI, aG3, aG4, SJ, SK, SL, SM, aG5, aG6, iW, SN, aG7, SO, SP, aG8, aG9 int32
	var aHa, SQ, SR, SS, ST, SU, SV, SW, SX, aHb, aHc, lD, SY, bs, o5, SZ int32
	var S0, S1, aO, S2, S3, bS, wa, S4, aHd, aHe, a6, S5, S6, aHf, aHg, S7 int32
	var S8, wb, sq, aHh, aHi, iX, lE, aHj, aHk, aHl, aHm, lF, wc, aHn, S9, aHo int32
	var iY, Ta, iZ, Tb, Tc, Td, Te, Tf, Tg, aHp, aHq, aHr, Th, aHs, aHt, Ti int32
	var sr, Tj, Tk, Tl, aHu, aHv, i0, aHw, Tm, aHx, aHy, aHz, ss, Tn, To, Tp int32
	var Tq, Tr, Ts, Tt, Tu, aHA, aHB, lG, bt, Tv, Tw, Tx, a7, Ty, Tz, b3 int32
	var wd, TA, aHC, aHD, bu, aHE, aHF, TB, TC, we, wf, aHG, aHH, i1, TD, aHI int32
	var lH, wg, TE, aHJ, i2, TF, i3, TG, TH, TI, TJ, TK, TL, TM, TN, TO int32
	var wh, aHK, aHL, aHM, TP, aHN, aHO, TQ, st, TR, TS, aHP, aHQ, i4, aHR, TT int32
	var aHS, aHT, aHU, su, TU, TV, TW, TX, TY, TZ, T1, T2, aHV, aHW, lI, T3 int32
	var bv, T4, T5, T6, a8, T7, T8, b4, wi, T9, aHX, aHY, bw, aHZ, aH0, Ua int32
	var Ub, Uc, wj, aH1, aH2, i5, sv, sw, aH3, aH4, lJ, sx, wk, wl, aH5, aH6 int32
	var i6, Ud, i7, Ue, Uf, Ug, Uh, Ui, Uj, Uk, Ul, Um, o6, aH7, aH8, aH9 int32
	var Un, aIa, aIb, Uo, Up, Uq, aIc, aId, i8, Ur, aIe, Us, aIf, aIg, aIh, Ut int32
	var Uu, Uv, Uw, Ux, Uy, Uz, UA, aIi, aIj, lK, bx, UB, UC, UD, sy, aC int32
	var UE, UF, aP, wm, UG, aIk, aIl, am, aIm, aIn, UH, UI, UJ, aIo, aIp, i9 int32
	var aIq, aIr, lL, aIs, wn, aIt, ja, UK, jb, UL, UM, UN, UO, UP, UQ, UR int32
	var US, UT, aIu, aIv, aIw, UU, aIx, aIy, UV, UW, UX, UY, wo, f8, UZ, U0 int32
	var U1, aIz, aIA, aIB, sz, o7, aIC, aID, aIE, aIF, jc, aIG, o8, U2, aIH, aII int32
	var jd, U3, U4, aIJ, aIK, aIL, U5, aIM, aIN, U6, U7, U8, U9, aIO, aIP, je int32
	var Va, aIQ, Vb, Vc, aIR, aIS, aIT, Vd, Ve, Vf, Vg, Vh, Vi, Vj, Vk, f9 int32
	var Vl, Vm, aIU, aIV, aIW, Vn, wp, o9, aIX, aIY, aIZ, aI0, ga, Vo, aI1, pa int32
	var wq, Vp, aI2, aI3, aI4, Vq, Vr, aI5, aI6, cH, aI7, aI8, aI9, aJa, Vs, Vt int32
	var Vu, Vv, Vw, aJb, aJc, jf, aJd, lM, lN, wr, Vx, Vy, Vz, VA, VB, aJe int32
	var aJf, aJg, VC, VD, sA, aJh, VE, aJi, aJj, ag, cI, VF, VG, aJk, aJl, aJm int32
	var VH, VI, aJn, aJo, aJp, VJ, VK, aJq, aJr, aJs, ws, pb, aJt, aJu, aJv, aJw int32
	var gb, aJx, pc, jg, VL, VM, aJy, aJz, aJA, VN, aJB, aJC, VO, VP, VQ, VR int32
	var cJ, VS, VT, aJD, aJE, aJF, VU, VV, aJG, aJH, aJI, VW, VX, aJJ, aJK, aJL int32
	var VY, pd, aJM, aJN, aJO, aJP, gc, aJQ, pe, jh, VZ, V0, aJR, aJS, aJT, V1 int32
	var aJU, aJV, V2, V3, V4, V5, er, V6, V7, aJW, aJX, aJY, V8, V9, aJZ, aJ0 int32
	var aJ1, Wa, pf, aJ2, aJ3, aJ4, aJ5, gd, aJ6, pg, ji, Wb, Wc, aJ7, aJ8, aJ9 int32
	var Wd, aKa, aKb, We, Wf, Wg, Wh, Wi, aKc, aKd, aKe, jj, aKf, Wj, Wk, aKg int32
	var aKh, aKi, Wl, Wm, Wn, Wo, Wp, aKj, aKk, ge, aKl, Wq, aKm, Wr, aKn, aKo int32
	var jk, Ws, Wt, Wu, a9, ph, Wv, Ww, Wx, aa, sB, Wy, Wz, ah, wt, WA int32
	var aKp, aKq, H, WB, WC, aKr, aKs, WD, WE, aKt, aKu, WF, WG, WH, aKv, aKw int32
	var WI, wu, wv, es, WJ, aKx, aKy, aKz, WK, aKA, aKB, aKC, pi, ww, aKD, aKE int32
	var aKF, aKG, et, aKH, pj, aKI, aKJ, aKK, WL, aKL, aKM, WM, jl, WN, WO, wx int32
	var eu, WP, aKN, aKO, aKP, WQ, aKQ, aKR, aKS, pk, wy, aKT, aKU, aKV, aKW, ev int32
	var aKX, pl, aKY, aKZ, aK0, WR, aK1, aK2, WS, WT, WU, sC, cK, WV, aK3, aK4 int32
	var aK5, WW, aK6, aK7, aK8, WX, aK9, aLa, aLb, pm, aLc, WY, aLd, aLe, aLf, gf int32
	var aLg, pn, jm, WZ, W0, aLh, aLi, aLj, W1, aLk, aLl, W2, W3, W4, sD, cL int32
	var W5, aLm, aLn, aLo, W6, aLp, aLq, aLr, W7, aLs, aLt, aLu, po, aLv, W8, aLw int32
	var aLx, aLy, gg, aLz, pp, jn, W9, Xa, aLA, aLB, aLC, Xb, aLD, aLE, Xc, Xd int32
	var Xe, sE, ew, Xf, aLF, aLG, aLH, Xg, aLI, aLJ, aLK, pq, aLL, Xh, aLM, aLN int32
	var aLO, gh, aLP, pr, jo, Xi, Xj, aLQ, aLR, aLS, Xk, aLT, aLU, Xl, Xm, Xn int32
	var wz, gi, Xo, aLV, aLW, aLX, ps, wA, aLY, aLZ, aL0, aL1, ex, aL2, pt, aL3 int32
	var aL4, aL5, Xp, aL6, aL7, Xq, jp, Xr, Xs, Xt, aL8, aL9, jq, aMa, Xu, aMb int32
	var aMc, aMd, jr, Xv, Xw, Xx, Xy, Xz, XA, XB, XC, wB, aMe, aMf, aMg, aMh int32
	var wC, aMi, aMj, aMk, aMl, wD, aMm, aMn, aMo, aMp, aMq, aMr, cM, aMs, aMt, aMu int32
	var aMv, XD, XE, XF, XG, XH, aMw, aMx, lO, XI, XJ, aMy, aMz, aMA, XK, XL int32
	var aMB, aMC, lP, XM, XN, aMD, aME, aMF, XO, XP, aMG, aMH, lQ, XQ, XR, aMI int32
	var aMJ, aMK, XS, XT, sF, aML, XU, aMM, aMN, I, aMO, aMP, XV, XW, XX, aMQ int32
	var aMR, XY, wE, ey, XZ, X0, aMS, aMT, aMU, X1, X2, aMV, aMW, aMX, wF, pu int32
	var aMY, aMZ, aM0, aM1, gj, aM2, pv, X3, aM3, aM4, aM5, X4, X5, cf, sG, X6 int32
	var aM6, aM7, aM8, X7, aM9, aNa, aNb, X8, aNc, aNd, aNe, pw, aNf, X9, aNg, aNh int32
	var aNi, gk, aNj, px, js, wG, Ya, Yb, aNk, aNl, aNm, Yc, aNn, aNo, Yd, Ye int32
	var Yf, Yg, cg, sH, Yh, aNp, aNq, aNr, Yi, aNs, aNt, aNu, Yj, aNv, aNw, aNx int32
	var py, aNy, Yk, aNz, aNA, aNB, gl, aNC, pz, jt, wH, Yl, Ym, aND, aNE, aNF int32
	var Yn, aNG, aNH, Yo, Yp, Yq, Yr, co, wI, Ys, aNI, aNJ, aNK, Yt, aNL, aNM int32
	var aNN, pA, aNO, Yu, aNP, aNQ, aNR, gm, aNS, pB, ju, wJ, Yv, Yw, aNT, aNU int32
	var aNV, Yx, aNW, aNX, Yy, Yz, YA, YB, YC, aNY, aNZ, aN0, jv, aN1, YD, YE int32
	var aN2, aN3, aN4, YF, YG, YH, YI, sI, aN5, YJ, aN6, aN7, J, aN8, aN9, YK int32
	var YL, YM, aOa, aOb, YN, wK, cp, wL, YO, aOc, aOd, aOe, YP, aOf, aOg, aOh int32
	var pC, aOi, YQ, aOj, aOk, aOl, gn, aOm, pD, YR, aOn, aOo, aOp, YS, YT, YU int32
	var cN, YV, YW, aOq, aOr, aOs, YX, YY, aOt, aOu, aOv, YZ, Y0, aOw, aOx, aOy int32
	var wM, pE, aOz, aOA, aOB, aOC, gp, aOD, pF, jw, Y1, Y2, Y3, aOE, aOF, aOG int32
	var Y4, aOH, aOI, Y5, Y6, Y7, Y8, Y9, cO, Za, Zb, aOJ, aOK, aOL, Zc, Zd int32
	var aOM, aON, aOO, Ze, Zf, aOP, aOQ, aOR, Zg, pG, aOS, aOT, aOU, aOV, gq, Zh int32
	var aOW, pH, jx, Zi, Zj, Zk, aOX, aOY, aOZ, Zl, aO0, aO1, Zm, Zn, Zo, Zp int32
	var Zq, ez, Zr, Zs, aO2, aO3, aO4, Zt, Zu, aO5, aO6, aO7, Zv, pI, aO8, aO9 int32
	var aPa, aPb, gr, Zw, aPc, pJ, jy, Zx, Zy, Zz, aPd, aPe, aPf, ZA, aPg, aPh int32
	var ZB, ZC, ZD, ZE, ZF, ZG, aPi, aPj, aPk, jz, aPl, ZH, ZI, aPm, aPn, aPo int32
	var ZJ, ZK, ZL, ZM, ZN, sJ, aPp, ZO, aPq, aPr, K, aPs, aPt, ZP, ZQ, ZR int32
	var aPu, aPv, ZS, wN, eA, ZT, ZU, aPw, aPx, aPy, ZV, ZW, aPz, aPA, aPB, ZX int32
	var pK, aPC, aPD, aPE, aPF, gs, ZY, aPG, pL, ZZ, aPH, aPI, aPJ, Z0, Z1, cP int32
	var Z2, aPK, aPL, aPM, Z3, aPN, aPO, aPP, Z4, aPQ, aPR, aPS, pM, aPT, Z5, aPU int32
	var aPV, aPW, gt, aPX, pN, jA, wO, Z6, Z7, aPY, aPZ, aP0, Z8, aP1, aP2, Z9 int32
	var aaa, aab, aac, cQ, aad, aP3, aP4, aP5, aae, aP6, aP7, aP8, aaf, aP9, aQa, aQb int32
	var pO, aQc, aag, aQd, aQe, aQf, gu, aQg, pP, jB, wP, aah, aai, aQh, aQi, aQj int32
	var aaj, aQk, aQl, aak, aal, aam, aan, cR, aao, aQm, aQn, aQo, aap, aQp, aQq, aQr int32
	var pQ, aQs, aQt, aQu, aQv, gv, pR, aQw, pS, jC, wQ, aaq, aar, aQx, aQy, aQz int32
	var aas, aQA, aQB, aat, aau, aav, aaw, aax, aQC, aQD, aQE, jD, aQF, aay, aaz, aQG int32
	var aQH, aQI, aaA, aaB, aaC, aaD, aaE, gw, aaF, aaG, aQJ, aQK, aQL, sK, pT, aQM int32
	var aQN, aQO, aQP, gx, aQQ, pU, aaH, aaI, aQR, aQS, aQT, aaJ, aaK, aQU, aQV, pV int32
	var lR, aaL, aaM, aaN, aaO, aQW, aQX, aQY, aaP, aaQ, wR, aQZ, aQ0, aQ1, aQ2, cS int32
	var aaR, aQ3, aQ4, aQ5, aaS, aQ6, aQ7, aQ8, pW, aaT, aQ9, aRa, aRb, aRc, gy, aRd int32
	var pX, aaU, aaV, aRe, aRf, aRg, aaW, aaX, aRh, aRi, lS, aRj, aRk, pY, lT, aaY int32
	var aaZ, aa0, aa1, aa2, aa3, aRl, aRm, aRn, aa4, aa5, lU, aa6, aa7, aRo, aRp, aRq int32
	var aa8, aa9, aba, sL, abb, abc, abd, abe, abf, abg, abh, abi, abj, abk, abl, abm int32
	var abn, abo, wS, abp, abq, abr, abs, abt, abu, sM, sN, b5, b6, b7, wT, sO int32
	var sP, lV, wU, wV, jE, jF, abv, abw, abx, aby, abz, abA, wW, wX, abB, abC int32
	var abD, wY, sQ, sR, abE, abF, abG, sS, abH, abI, abJ, abK, wZ, abL, abM, sT int32
	var sU, sV, sW, sX, sY, w0, w1, w2, w3, w4, w5, sZ, U, V, W, X int32
	var Y, Z, abN, jG, abO, abP, abQ, abR, abS, s0, w6, w7, w8, jH, abT, abU int32
	var abV, abW, abX, abY, w9, xa, xb, xc, xd, xe, xf, xg, abZ, ab0, ab1, ab2 int32
	var ab3, pZ, lW, lX, lY, lZ, ab4, ab5, ab6, ab7, ab8, xh, jI, jJ, jK, jL int32
	var jM, jN, xi, s1, s2, s3, s4, ab9, xj, xk, xl, xm, xn, xo, xp, aca int32
	var acb, acc, acd, ace, acf, xq, xr, xs, xt, xu, xv, xw, xx, eB, eC, eD int32
	var eE, p0, acg, ach, aci, acj, ack, acl, acm, xy, l1, l2, l3, l4, p1, s5 int32
	var p2, by, bz, bA, bB, bC, bD, acn, aco, acp, acq, acr, acs, act, acu, s6 int32
	var p3, xz, s7, p4, s8, gz, gA, gB, gC, s9, acv, acw, acx, acy, acz, acA int32
	var xA, xB, xC, xD, xE, xF, xG, xH, ta, tb, tc, td, te, p5, tf, tg int32
	var xI, xJ, xK, xL, xM, xN, xO, p6, p7, p8, p9, qa, ab, ac, ad, ae int32
	var af, th, acB, acC, acD, acE, acF, acG, acH, ti, tj, tk, tl, qb, aQ, aR int32
	var ch, ci, cj, tm, acI, acJ, acK, acL, acM, tn, to, tp, tq, tr, ts, xP int32
	var acN, acO, acP, acQ, acR, bE, bF, bG, bH, bI, tt, acS, acT, acU, acV, acW int32
	var eF, eG, eH, tu, acX, acY, acZ, ac0, ac1, ac2, l5, ac3, qc, ac4, ac5, ac6 int32
	var ac7, ac8, ac9, ada, adb, adc, add, ade, l6, l7, l8, tv, tw, adf, xQ, xR int32
	var xS, xT, xU, xV, qd, adg, xW, adh, adi, adj, adk, qe, qf, qg, xX, tx int32
	var adl, adm, adn, ado, adp, eI, eJ, eK, eL, eM, eN, eO, ck, xY, xZ, x0 int32
	var x1, eP, eQ, qh, l9, eR, eS, qi, eT, eU, adq, adr, ads, adt, cq, cr int32
	var qj, qk, ql, x2, adu, adv, adw, adx, ady, adz, adA, eV, eW, eX, ty, tz int32
	var x3, gD, qm, eY, qn, eZ, bJ, bK, adB, adC, adD, adE, qo, e0, qp, e1 int32
	var x4, qq, adF, gE, adG, qr, adH, gF, adI, qs, adJ, ma, adK, gG, adL, qt int32
	var adM, mb, adN, qu, adO, gH, adP, mc, cl, cm, md, adQ, gI, adR, me, jO int32
	var x5, mf, qv, qw, qx, mg, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS int32
	var adS, adT, adU, adV, mh, adW, mi, aA, aB, adX, gT, cT, cU, jP, jQ, jR int32
	var jS, qy, adY, adZ, ad0, ad1, ad2, ad3, ad4, ad5, ad6, ad7, ad8, x6, e2, e3 int32
	var e4, e5, e6, e7, e8, e9, fa, jT, jU, jV, jW, jX, jY, jZ, j0, j1 int32
	var j2, ad9, cs, ct, cu, qz, bT, bU, bV, tA, tB, tC, tD, aea, aeb, aec int32
	var aed, aee, aef, aeg, aeh, aei, aej, aek, ael, L, N, O, P, Q, R, S int32
	var T, y, z, A, B, C, D, E, F, G, fb, fc, fd, fe, ff, fg int32
	var fh, fi, fj, fk, aem, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, aen, aeo, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO int32
	var tP, tQ, qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, aep int32
	var aeq, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, tR, tS, tT int32
	var tU, tV, tW, tX, tY, tZ, t0, t1, t2, aer, aes, qN, qO, qP, j3, qQ int32
	var qR, qS, qT, qU, qV, qW, aet, aeu, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, aev, aew, mv, mw, mx, my, mz, mA, mB, mC, mD, j4, j5, j6 int32
	var j7, j8, j9, ka, kb, kc, aex, aey, qX, qY, qZ, kd, ke, q0, kf, kg int32
	var aez, aeA, aeB, aeC, aeD, aeE, aeF, aeG, b8, b9, ca, cb, aeH, aeI, aeJ, aRr int32
	var aRs, aRt, x7, x8, aeK, aeL, aeM, aeN, f, g, h, aRu, aeO, aRv, aRw, x9 int32
	var aeP, t3, aRx, aeQ, aeR, aRy, aRz, aRA, aRB, fl, aRC, aRD, aeS, ya, yb int32
	var aRE, aRF, aRG, aRH, aRI, aRJ, aRK, aRL, aRM, aRN, aRO, aRP, aRQ, aRR, aRS, aRT int64
	var aRU, aRV, aRW, aRX, aRY, aRZ, aR0, aR1, aR2, aR3, aR4, aR5, aR6, aR7 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ae2, ajW, aj9, aku, akD, alh, alu, alJ, alY, amd, ams, amF, amU, am9, ano, anC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = anR, an4, aoh, aou, aoK, ao0, apg, apw, apM, ap2, aqf, aqs, arr, arK, ar3, asm
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = asP, atn, atA, atP, at4, auj, auw, auL, auY, avb, avo, avB, avR, av7, awk, awx
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = axF, ayN, azX, aAg, aAz, aAS, aBl, aBB, aBN, aB8, aCt, aCO, aC9, aDv, aDR, aEi
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aEs, aET, aE3, aFo, aFR, aF1, aGn, aGK, aG7, aHw, aHR, aIe, aIG, aIQ, aI1, aJx
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aJQ, aJ6, aKf, aKH, aKX, aLg, aLz, aLP, aL2, aMa, aM2, aNj, aNC, aNS, aN1, aOm
	_, _, _, _, _, _, _, _, _, _, _ = aOD, aOW, aPc, aPl, aPG, aPX, aQg, aQw, aQF, aQQ, aRd
	aeT = m.G0
	b = aeT - 256
	m.G0 = b
	aeU = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(aeU)+uint32(_consts[0])))
	if yc == 0 {
		goto kT
	}
	if yc != l0 {
		goto kU
	}
	ya = 0
	yb = b
ck:
	m.G0 = yb + 256
	return ya
kT:
	yd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < yd {
		goto kV
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = yd + 1
kV:
	ye = m.G1
	*(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[0]))) = l0
	q1 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[1]))) = q1
	t4 = 0
	if q1 != 0 {
		goto kW
	}
	f = b
	g = t4
	h = 1
a:
	aRu = m.G1
	aeO = *(*int32)(unsafe.Add(a, uint32(aRu)+uint32(_consts[0])))
	if aeO == 0 {
		goto kX
	}
	aRv = m.G1
	aRw = *(*int32)(unsafe.Add(a, uint32(aRv)+uint32(_consts[1])))
	if g^1|base.B2i32(aRw == 0) != 0 {
		t3 = aeO
		goto kY
	}
	x9 = m.G1
	Fn9155(m, x9+21062, h, x9+2093)
	a = m.M
	aeP = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[0])))
	if aeP == 0 {
		fl = f
		goto E
	}
	t3 = aeP
kY:
	aRx = m.G1
	*(*int32)(unsafe.Add(a, uint32(aRx)+uint32(_consts[0]))) = 0
	aeQ = *(*int32)(unsafe.Add(a, uint32(t3)))
	if 1073741823 < aeQ {
		fl = f
		goto E
	}
	aeR = aeQ + -1
	*(*int32)(unsafe.Add(a, uint32(t3))) = aeR
	if aeR != 0 {
		fl = f
		goto E
	}
	m.Env.X_Py_Dealloc(m, t3)
	a = m.M
	fl = f
E:
	aRC = m.G1
	aRD = *(*int32)(unsafe.Add(a, uint32(aRC)+uint32(_consts[0])))
	if aRD != 0 {
		goto kZ
	}
	aeS = -1
k0:
	ya = aeS
	yb = fl
	goto ck
kU:
	aeV = m.G1
	aeW = m.G6
	aeX = *(*int32)(unsafe.Add(a, uint32(aeW)))
	m.Env.PyErr_SetString(m, aeX, aeV+120001)
	a = m.M
	ya = -1
	yb = b
	goto ck
kW:
	yf = *(*int32)(unsafe.Add(a, uint32(q1)))
	if 1073741823 < yf {
		goto k1
	}
	*(*int32)(unsafe.Add(a, uint32(q1))) = yf + 1
k1:
	yg = m.G1
	yh = m.Env.PyImport_AddModuleRef(m, yg+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[2]))) = yh
	if yh == 0 {
		f = b
		g = t4
		h = 1
		goto a
	}
	yi = m.G1
	yj = m.Env.PyImport_AddModuleRef(m, yi+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[3]))) = yj
	if yj == 0 {
		f = b
		g = t4
		h = 1
		goto a
	}
	yk = 0
	t5 = m.G1
	aeY = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[0])))
	aeZ = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[2])))
	ae0 = m.Env.PyObject_SetAttrString(m, aeY, t5+95811, aeZ)
	a = m.M
	if !(yk <= ae0) {
		f = b
		g = yk
		h = 1
		goto a
	}
	ae1 = m.G7
	t6 = *(*int32)(unsafe.Add(a, uint32(ae1)))
	if t6&-65536 == 51314688 {
		goto k2
	}
	yl = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(t6) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(t6)>>(uint(yl)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	t7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t7 + 21067
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t7 + 54375
	ym = b + 48
	ae2 = m.Env.PyOS_snprintf(m, ym, int32(200), t7+72655, b+yl)
	a = m.M
	yn = 1
	t8 = 0
	ae3 = m.Env.PyErr_WarnEx(m, t8, ym, yn)
	a = m.M
	if ae3 < t8 {
		f = b
		g = t8
		h = yn
		goto a
	}
k2:
	yo = 0
	ae4 = m.G1
	yp = m.Env.PyTuple_New(m, yo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae4)+uint32(_consts[4]))) = yp
	if yp == 0 {
		f = b
		g = yo
		h = 1
		goto a
	}
	yq = 0
	yr = m.G1
	ys = m.Env.PyBytes_FromStringAndSize(m, yr+125320, yq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[5]))) = ys
	if ys == 0 {
		f = b
		g = yq
		h = 1
		goto a
	}
	yt = 0
	yu = m.G1
	yv = m.Env.PyUnicode_FromStringAndSize(m, yu+125320, yt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[6]))) = yv
	if yv == 0 {
		f = b
		g = yt
		h = 1
		goto a
	}
	t9 = 0
	cc = m.Env.PyBytes_FromStringAndSize(m, t9, int32(19325))
	a = m.M
	if cc == t9 {
		f = b
		g = t9
		h = 1
		goto a
	}
	mE = cc + 16
	yw = 0
	yx = yw
	ua = yw
k3:
	ae5 = m.G1
	ae6 = int32(*(*uint8)(unsafe.Add(a, uint32(ae5+637888+ua))))
	kh = yx
	q2 = ae6 | 65280
	gU = ua + 1
k4:
	if q2&1 == 0 {
		goto k5
	}
	ae7 = m.G1
	ae8 = int32(*(*uint8)(unsafe.Add(a, uint32(ae7+637888+gU))))
	*(*uint8)(unsafe.Add(a, uint32(mE+kh))) = uint8(ae8)
	yy = 1
	q4 = kh + yy
	q5 = gU + yy
k6:
	if 19325 <= uint32(q4) {
		goto k7
	}
	if q2&512 == 0 {
		yx = q4
		ua = q5
		goto k3
	}
	kh = q4
	q2 = int32(uint32(q2) >> 1)
	gU = q5
	goto k4
k7:
	if q5 != 8919 {
		goto k8
	}
	uf = 0
	ug = uf
	q6 = uf
	uh = uf
k9:
	afc = m.G1
	afd = int32(*(*uint16)(unsafe.Add(a, uint32(afc+635776+q6))))
	yC = afd & 4095
	yD = 0
	q7 = m.Env.PyUnicode_DecodeUTF8(m, mE+ug, yC, yD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q7
	if q7 == yD {
		q8 = q7
		goto cl
	}
	if uint32(uh) < 126 {
		q8 = q7
		goto cl
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	afe = *(*int32)(unsafe.Add(a, uint32(b)+48))
	q8 = afe
cl:
	if q8 != 0 {
		goto la
	}
	yE = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < yE {
		goto cm
	}
	yF = yE + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = yF
	if yF != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
cm:
	f = b
	g = 0
	h = 1
	goto a
k5:
	yz = gU + 2
	ae9 = m.G1
	yA = ae9 + 637888 + gU
	yB = int32(*(*int8)(unsafe.Add(a, uint32(yA))))
	ub = yB & 255
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(yA+1))))
	if yB <= -1 {
		goto lb
	}
	uc = yz
	q3 = mF
	ud = ub
cn:
	ue = q3 + 3
	if ue == 0 {
		goto lc
	}
	base.MemoryCopy(m, mE+kh, mE+(kh-(ud+q3))+-3, ue)
lc:
	q4 = ue + kh
	q5 = uc
	goto k6
lb:
	if !(base.I32_extend8_s(mF) < 0) {
		uc = yz
		q3 = mF & 31
		ud = mF<<2&384 + ub
		goto cn
	}
	afa = m.G1
	afb = int32(*(*uint8)(unsafe.Add(a, uint32(afa+637888+gU+2))))
	uc = gU + 3
	q3 = afb
	ud = mF<<7&16256 + ub
	goto cn
co:
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	f = b
	g = aeM
	h = aeN
	goto a
k8:
	aRr = m.G1
	aRs = m.G6
	aRt = *(*int32)(unsafe.Add(a, uint32(aRs)))
	m.Env.PyErr_SetString(m, aRt, aRr+71636)
	a = m.M
	x7 = 1
	x8 = 0
	aeK = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aeK {
		f = b
		g = x8
		h = x7
		goto a
	}
	aeL = aeK + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = aeL
	if aeL != 0 {
		f = b
		g = x8
		h = x7
		goto a
	}
	aeM = x8
	aeN = x7
	goto co
ld:
	ui = yG
	q9 = -212
le:
	yI = m.G1
	yJ = int32(*(*uint8)(unsafe.Add(a, uint32(yI+637664+q9+212))))
	yK = m.Env.PyBytes_FromStringAndSize(m, mE+ui, yJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yI+1039108+q9+2604))) = yK
	if yK != 0 {
		goto lf
	}
	uj = 1
	uk = 0
	yL = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < yL {
		f = b
		g = uk
		h = uj
		goto a
	}
	yM = yL + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = yM
	if yM == 0 {
		aeM = uk
		aeN = uj
		goto co
	}
	f = b
	g = uk
	h = uj
	goto a
la:
	aff = m.G1
	*(*int32)(unsafe.Add(a, uint32(aff+1039108+q6+516))) = q8
	yG = ug + yC
	yH = uh + 1
	if yH != 469 {
		ug = yG
		q6 = q6 + 4
		uh = yH
		goto k9
	}
	goto ld
lg:
	yO = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < yO {
		goto cp
	}
	yP = yO + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = yP
	if yP != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
cp:
	ul = 516
lh:
	cV = 1
	cW = 0
	afg = m.G1
	afh = *(*int32)(unsafe.Add(a, uint32(afg+1039108+ul)))
	afi = m.Env.PyObject_Hash(m, afh)
	a = m.M
	if afi == -1 {
		f = b
		g = cW
		h = cV
		goto a
	}
	yQ = ul + 4
	if yQ != 2604 {
		ul = yQ
		goto lh
	}
	afj = m.G1
	yR = m.Env.PyLong_FromLong(m, int32(2048))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(afj)+uint32(_consts[7]))) = yR
	if yR == 0 {
		f = b
		g = cW
		h = cV
		goto a
	}
	afk = m.G1
	yS = m.Env.PyLong_FromLong(m, int32(2083))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(afk)+uint32(_consts[8]))) = yS
	if yS == 0 {
		f = b
		g = cW
		h = cV
		goto a
	}
	afl = m.G1
	yT = m.Env.PyLong_FromLong(m, int32(3306))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(afl)+uint32(_consts[9]))) = yT
	if yT == 0 {
		f = b
		g = cW
		h = cV
		goto a
	}
	afm = m.G1
	yU = m.Env.PyLong_FromLong(m, int32(4222))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(afm)+uint32(_consts[10]))) = yU
	if yU == 0 {
		f = b
		g = cW
		h = cV
		goto a
	}
	afn = m.G1
	yV = m.Env.PyLong_FromLong(m, int32(6379))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(afn)+uint32(_consts[11]))) = yV
	if yV == 0 {
		f = b
		g = cW
		h = cV
		goto a
	}
	afo = m.G1
	yW = m.Env.PyLong_FromLong(m, int32(9000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(afo)+uint32(_consts[12]))) = yW
	if yW == 0 {
		f = b
		g = cW
		h = cV
		goto a
	}
	afp = m.G1
	yX = m.Env.PyLong_FromLong(m, int32(9092))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(afp)+uint32(_consts[13]))) = yX
	if yX == 0 {
		f = b
		g = cW
		h = cV
		goto a
	}
	afq = m.G1
	yY = m.Env.PyLong_FromLong(m, int32(27017))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(afq)+uint32(_consts[14]))) = yY
	if yY == 0 {
		f = b
		g = cW
		h = cV
		goto a
	}
	afr = m.Env.PyErr_Occurred(m)
	a = m.M
	if afr != 0 {
		goto o
	}
	afs = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = afs
	yZ = 1
	mG = m.Env.PyTuple_Pack(m, yZ, b)
	a = m.M
	if mG == 0 {
		goto li
	}
	y0 = m.G1
	y1 = Fn9135(m, 0, y0+905032, mG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[15]))) = y1
	y2 = *(*int32)(unsafe.Add(a, uint32(mG)))
	if 1073741823 < y2 {
		y4 = y1
		goto lj
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(mG))) = y3
	if y3 != 0 {
		goto lk
	}
	m.Env.X_Py_Dealloc(m, mG)
	a = m.M
lk:
	aft = m.G1
	afu = *(*int32)(unsafe.Add(a, uint32(aft)+uint32(_consts[15])))
	y4 = afu
lj:
	if y4 != 0 {
		goto cq
	}
li:
	afv = m.Env.PyErr_Occurred(m)
	a = m.M
	if afv == 0 {
		goto cq
	}
	f = b
	g = yZ
	h = 1
	goto a
lf:
	yN = q9 + 4
	if yN != 0 {
		ui = ui + yJ
		q9 = yN
		goto le
	}
	goto lg
o:
	aeJ = 1
	f = b
	g = aeJ
	h = aeJ
	goto a
cq:
	afw = m.Env.PyErr_Occurred(m)
	a = m.M
	if afw != 0 {
		goto o
	}
	y5 = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if y5 == 0 {
		goto X
	}
	afx = m.G1
	mH = m.Env.PyUnicode_FromStringAndSize(m, afx+105021, int32(9))
	a = m.M
	if mH == 0 {
		goto X
	}
	mI = m.Env.PyObject_GetItem(m, y5, mH)
	a = m.M
	y6 = *(*int32)(unsafe.Add(a, uint32(mH)))
	if 1073741823 < y6 {
		goto cr
	}
	y7 = y6 + -1
	*(*int32)(unsafe.Add(a, uint32(mH))) = y7
	if y7 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, mH)
	a = m.M
cr:
	if mI == 0 {
		goto X
	}
	y8 = m.Env.PyObject_IsTrue(m, mI)
	a = m.M
	y9 = *(*int32)(unsafe.Add(a, uint32(mI)))
	if 1073741823 < y9 {
		goto cs
	}
	za = y9 + -1
	*(*int32)(unsafe.Add(a, uint32(mI))) = za
	if za != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, mI)
	a = m.M
cs:
	if y8 == -1 {
		goto X
	}
	afy = m.G1
	*(*int32)(unsafe.Add(a, uint32(afy)+uint32(_consts[16]))) = y8
ll:
	afB = m.G1
	afC = *(*int32)(unsafe.Add(a, uint32(afB)+uint32(_consts[17])))
	if afC == 0 {
		goto lm
	}
	um = m.G1
	afD = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[0])))
	afE = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[18])))
	afF = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[19])))
	afG = m.Env.PyObject_SetAttr(m, afD, afE, afF)
	a = m.M
	if afG < 0 {
		goto o
	}
lm:
	un = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if un == 0 {
		goto o
	}
	afH = m.G1
	afI = m.Env.PyDict_GetItemString(m, un, afH+21067)
	a = m.M
	if afI != 0 {
		goto ln
	}
	zc = m.G1
	afJ = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[0])))
	afK = m.Env.PyDict_SetItemString(m, un, zc+21067, afJ)
	a = m.M
	if afK < 0 {
		goto o
	}
ln:
	afL = Fn9136(m)
	a = m.M
	if afL < 0 {
		goto o
	}
	afM = Fn9137(m)
	a = m.M
	if afM < 0 {
		goto o
	}
	afN = Fn9138(m)
	a = m.M
	if afN < 0 {
		goto o
	}
	afO = Fn9139(m)
	a = m.M
	if afO < 0 {
		goto o
	}
	afP = Fn9140(m)
	a = m.M
	if afP < 0 {
		goto o
	}
	afQ = Fn9141(m)
	a = m.M
	if afQ < 0 {
		goto o
	}
	e = 1
	mJ = 0
	afR = m.G1
	afS = *(*int32)(unsafe.Add(a, uint32(afR)+uint32(_consts[20])))
	ki = Fn9142(m, afS, mJ, mJ, mJ, mJ)
	a = m.M
	if ki != 0 {
		goto lo
	}
	f = b
	g = e
	h = 37
	goto a
X:
	zb = 1
	afz = m.G1
	*(*int32)(unsafe.Add(a, uint32(afz)+uint32(_consts[16]))) = zb
	afA = m.Env.PyErr_Occurred(m)
	a = m.M
	if afA == 0 {
		goto ll
	}
	f = b
	g = zb
	h = 1
	goto a
lo:
	zd = m.G1
	afT = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[1])))
	afU = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[21])))
	afV = m.Env.PyDict_SetItem(m, afT, afU, ki)
	a = m.M
	if 0 <= afV {
		goto lp
	}
	bT = ki
	bU = 37
	bV = mJ
m:
	tA = bT
	tB = bU
	tC = bV
	tD = 0
ax:
	aea = tA
	aeb = tB
	aec = tC
	aed = tD
	aee = 0
lq:
	aef = aea
	aeg = aeb
	aeh = aec
	aei = aed
	aej = aee
	aek = 0
lr:
	ael = 0
	L = aef
	N = aeg
	O = ael
	P = aeh
	Q = aei
	R = aej
	S = aek
	T = ael
d:
	y = L
	z = N
	A = O
	B = P
	C = 0
	D = Q
	E = R
	F = S
	G = T
c:
	fb = y
	fc = z
	fd = 0
	fe = A
	ff = B
	fg = C
	fh = D
	fi = E
	fj = F
	fk = G
F:
	aem = 0
	i = fb
	j = b
	k = e
	l = fc
	n = aem
	o = aem
	p = fd
	q = fe
	r = ff
	s = fg
	t = fh
	u = fi
	v = fj
	w = fk
b:
	aen = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aen {
		goto ct
	}
	aeo = aen + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aeo
	if aeo != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ct:
	tE = j
	tF = k
	tG = l
	tH = n
	tI = o
	tJ = p
	tK = q
	tL = s
	tM = w
	tN = v
	tO = r
	tP = u
	tQ = t
cu:
	if tI == 0 {
		mj = tE
		mk = tF
		ml = tG
		mm = tH
		mn = tJ
		mo = tK
		mp = tL
		mq = tM
		mr = tN
		ms = tO
		mt = tP
		mu = tQ
		goto Y
	}
	qA = tE
	qB = tF
	qC = tG
	qD = tH
	qE = tI
	qF = tJ
	qG = tK
	qH = tL
	qI = tM
	qJ = tN
	qK = tO
	qL = tP
	qM = tQ
cv:
	aep = *(*int32)(unsafe.Add(a, uint32(qE)))
	if 1073741823 < aep {
		mj = qA
		mk = qB
		ml = qC
		mm = qD
		mn = qF
		mo = qG
		mp = qH
		mq = qI
		mr = qJ
		ms = qK
		mt = qL
		mu = qM
		goto Y
	}
	aeq = aep + -1
	*(*int32)(unsafe.Add(a, uint32(qE))) = aeq
	if aeq != 0 {
		mj = qA
		mk = qB
		ml = qC
		mm = qD
		mn = qF
		mo = qG
		mp = qH
		mq = qI
		mr = qJ
		ms = qK
		mt = qL
		mu = qM
		goto Y
	}
	m.Env.X_Py_Dealloc(m, qE)
	a = m.M
	mj = qA
	mk = qB
	ml = qC
	mm = qD
	mn = qF
	mo = qG
	mp = qH
	mq = qI
	mr = qJ
	ms = qK
	mt = qL
	mu = qM
Y:
	if mm == 0 {
		qN = mj
		qO = mk
		qP = ml
		j3 = mn
		qQ = mo
		qR = mp
		qS = mq
		qT = mr
		qU = ms
		qV = mt
		qW = mu
		goto ay
	}
	tR = mj
	tS = mk
	tT = ml
	tU = mm
	tV = mn
	tW = mo
	tX = mp
	tY = mq
	tZ = mr
	t0 = ms
	t1 = mt
	t2 = mu
ls:
	aer = *(*int32)(unsafe.Add(a, uint32(tU)))
	if 1073741823 < aer {
		qN = tR
		qO = tS
		qP = tT
		j3 = tV
		qQ = tW
		qR = tX
		qS = tY
		qT = tZ
		qU = t0
		qV = t1
		qW = t2
		goto ay
	}
	aes = aer + -1
	*(*int32)(unsafe.Add(a, uint32(tU))) = aes
	if aes != 0 {
		qN = tR
		qO = tS
		qP = tT
		j3 = tV
		qQ = tW
		qR = tX
		qS = tY
		qT = tZ
		qU = t0
		qV = t1
		qW = t2
		goto ay
	}
	m.Env.X_Py_Dealloc(m, tU)
	a = m.M
	qN = tR
	qO = tS
	qP = tT
	j3 = tV
	qQ = tW
	qR = tX
	qS = tY
	qT = tZ
	qU = t0
	qV = t1
	qW = t2
ay:
	if j3 == 0 {
		goto az
	}
	aet = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < aet {
		goto az
	}
	aeu = aet + -1
	*(*int32)(unsafe.Add(a, uint32(j3))) = aeu
	if aeu != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, j3)
	a = m.M
az:
	if qR == 0 {
		mv = qN
		mw = qO
		mx = qP
		my = qQ
		mz = qS
		mA = qT
		mB = qU
		mC = qV
		mD = qW
		goto Z
	}
	an = qN
	ao = qO
	ap = qP
	aq = qQ
	ar = qR
	as = qS
	at = qT
	au = qU
	av = qV
	aw = qW
h:
	aev = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aev {
		mv = an
		mw = ao
		mx = ap
		my = aq
		mz = as
		mA = at
		mB = au
		mC = av
		mD = aw
		goto Z
	}
	aew = aev + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = aew
	if aew != 0 {
		mv = an
		mw = ao
		mx = ap
		my = aq
		mz = as
		mA = at
		mB = au
		mC = av
		mD = aw
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	mv = an
	mw = ao
	mx = ap
	my = aq
	mz = as
	mA = at
	mB = au
	mC = av
	mD = aw
Z:
	if my == 0 {
		qX = mv
		qY = mw
		qZ = mx
		kd = mz
		ke = mA
		q0 = mB
		kf = mC
		kg = mD
		goto aA
	}
	j4 = mv
	j5 = mw
	j6 = mx
	j7 = my
	j8 = mz
	j9 = mA
	ka = mB
	kb = mC
	kc = mD
aa:
	aex = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < aex {
		qX = j4
		qY = j5
		qZ = j6
		kd = j8
		ke = j9
		q0 = ka
		kf = kb
		kg = kc
		goto aA
	}
	aey = aex + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = aey
	if aey != 0 {
		qX = j4
		qY = j5
		qZ = j6
		kd = j8
		ke = j9
		q0 = ka
		kf = kb
		kg = kc
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
	qX = j4
	qY = j5
	qZ = j6
	kd = j8
	ke = j9
	q0 = ka
	kf = kb
	kg = kc
aA:
	if kd == 0 {
		goto aB
	}
	aez = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < aez {
		goto aB
	}
	aeA = aez + -1
	*(*int32)(unsafe.Add(a, uint32(kd))) = aeA
	if aeA != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, kd)
	a = m.M
aB:
	if ke == 0 {
		goto aC
	}
	aeB = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < aeB {
		goto aC
	}
	aeC = aeB + -1
	*(*int32)(unsafe.Add(a, uint32(ke))) = aeC
	if aeC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ke)
	a = m.M
aC:
	if kf == 0 {
		goto aD
	}
	aeD = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < aeD {
		goto aD
	}
	aeE = aeD + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = aeE
	if aeE != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, kf)
	a = m.M
aD:
	if kg == 0 {
		goto aE
	}
	aeF = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < aeF {
		goto aE
	}
	aeG = aeF + -1
	*(*int32)(unsafe.Add(a, uint32(kg))) = aeG
	if aeG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
aE:
	if q0 == 0 {
		f = qX
		g = qY
		h = qZ
		goto a
	}
	b8 = qX
	b9 = qY
	ca = qZ
	cb = q0
s:
	aeH = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < aeH {
		f = b8
		g = b9
		h = ca
		goto a
	}
	aeI = aeH + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = aeI
	if aeI != 0 {
		f = b8
		g = b9
		h = ca
		goto a
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	f = b8
	g = b9
	h = ca
	goto a
lp:
	ze = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < ze {
		goto cw
	}
	zf = ze + -1
	*(*int32)(unsafe.Add(a, uint32(ki))) = zf
	if zf != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ki)
	a = m.M
cw:
	mK = 0
	afW = m.G1
	afX = *(*int32)(unsafe.Add(a, uint32(afW)+uint32(_consts[22])))
	kj = Fn9142(m, afX, mK, mK, mK, mK)
	a = m.M
	if kj == 0 {
		f = b
		g = e
		h = 38
		goto a
	}
	zg = m.G1
	afY = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[1])))
	afZ = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[22])))
	af0 = m.Env.PyDict_SetItem(m, afY, afZ, kj)
	a = m.M
	if !(0 <= af0) {
		bT = kj
		bU = 38
		bV = mK
		goto m
	}
	zh = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741823 < zh {
		goto cx
	}
	zi = zh + -1
	*(*int32)(unsafe.Add(a, uint32(kj))) = zi
	if zi != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, kj)
	a = m.M
cx:
	zj = m.G1
	af1 = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af1
	uo = 0
	af2 = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[20])))
	gV = Fn9142(m, af2, b+48, 1, uo, uo)
	a = m.M
	if gV == 0 {
		f = b
		g = 1
		h = 39
		goto a
	}
	zk = 39
	af3 = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(af3)+uint32(_consts[23])))
	kk = Fn9143(m, gV, zl)
	a = m.M
	if kk == 0 {
		cs = gV
		ct = zk
		cu = uo
		goto t
	}
	af4 = m.G1
	af5 = *(*int32)(unsafe.Add(a, uint32(af4)+uint32(_consts[1])))
	af6 = m.Env.PyDict_SetItem(m, af5, zl, kk)
	a = m.M
	if 0 <= af6 {
		goto lt
	}
	cX = 0
	i = gV
	j = b
	k = e
	l = zk
	n = cX
	o = kk
	p = cX
	q = cX
	r = cX
	s = cX
	t = cX
	u = cX
	v = cX
	w = cX
	goto b
t:
	qz = 0
	L = cs
	N = ct
	O = cu
	P = qz
	Q = qz
	R = qz
	S = qz
	T = qz
	goto d
lt:
	zm = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < zm {
		goto cy
	}
	zn = zm + -1
	*(*int32)(unsafe.Add(a, uint32(kk))) = zn
	if zn != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, kk)
	a = m.M
cy:
	zo = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < zo {
		goto cz
	}
	zp = zo + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = zp
	if zp != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
cz:
	zq = m.G1
	af7 = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af7
	up = 0
	af8 = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[25])))
	gW = Fn9142(m, af8, b+48, 1, up, up)
	a = m.M
	if gW == 0 {
		f = b
		g = 1
		h = 40
		goto a
	}
	zr = 40
	af9 = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(af9)+uint32(_consts[24])))
	kl = Fn9143(m, gW, zs)
	a = m.M
	if kl == 0 {
		cs = gW
		ct = zr
		cu = up
		goto t
	}
	aga = m.G1
	agb = *(*int32)(unsafe.Add(a, uint32(aga)+uint32(_consts[1])))
	agc = m.Env.PyDict_SetItem(m, agb, zs, kl)
	a = m.M
	if !(0 <= agc) {
		cY = 0
		i = gW
		j = b
		k = e
		l = zr
		n = cY
		o = kl
		p = cY
		q = cY
		r = cY
		s = cY
		t = cY
		u = cY
		v = cY
		w = cY
		goto b
	}
	zt = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < zt {
		goto cA
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(kl))) = zu
	if zu != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, kl)
	a = m.M
cA:
	zv = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < zv {
		goto cB
	}
	zw = zv + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = zw
	if zw != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
cB:
	zx = m.G1
	agd = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = agd
	uq = 0
	age = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[27])))
	gX = Fn9142(m, age, b+48, 1, uq, uq)
	a = m.M
	if gX == 0 {
		f = b
		g = 1
		h = 41
		goto a
	}
	zy = 41
	agf = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(agf)+uint32(_consts[26])))
	km = Fn9143(m, gX, zz)
	a = m.M
	if km == 0 {
		cs = gX
		ct = zy
		cu = uq
		goto t
	}
	agg = m.G1
	agh = *(*int32)(unsafe.Add(a, uint32(agg)+uint32(_consts[1])))
	agi = m.Env.PyDict_SetItem(m, agh, zz, km)
	a = m.M
	if !(0 <= agi) {
		cZ = 0
		i = gX
		j = b
		k = e
		l = zy
		n = cZ
		o = km
		p = cZ
		q = cZ
		r = cZ
		s = cZ
		t = cZ
		u = cZ
		v = cZ
		w = cZ
		goto b
	}
	zA = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < zA {
		goto cC
	}
	zB = zA + -1
	*(*int32)(unsafe.Add(a, uint32(km))) = zB
	if zB != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, km)
	a = m.M
cC:
	zC = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < zC {
		goto cD
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = zD
	if zD != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
cD:
	ra = m.G1
	aRE = *(*int64)(unsafe.Add(a, uint32(ra)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aRE
	aRF = *(*int64)(unsafe.Add(a, uint32(ra)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aRF
	aRG = *(*int64)(unsafe.Add(a, uint32(ra)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aRG
	agj = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[31])))
	zE = 0
	kn = Fn9142(m, agj, b+48, 6, zE, zE)
	a = m.M
	if kn == 0 {
		f = b
		g = 1
		h = 42
		goto a
	}
	ur = m.G1
	aRH = *(*int64)(unsafe.Add(a, uint32(ur)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aRH
	aRI = *(*int64)(unsafe.Add(a, uint32(ur)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aRI
	aRJ = *(*int64)(unsafe.Add(a, uint32(ur)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aRJ
	us = 0
lu:
	zF = *(*int32)(unsafe.Add(a, uint32(b+48+us)))
	ko = Fn9143(m, kn, zF)
	a = m.M
	if ko == 0 {
		goto cE
	}
	agk = m.G1
	agl = *(*int32)(unsafe.Add(a, uint32(agk)+uint32(_consts[1])))
	agm = m.Env.PyDict_SetItem(m, agl, zF, ko)
	a = m.M
	if agm < 0 {
		goto cE
	}
	zG = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < zG {
		goto cF
	}
	zH = zG + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = zH
	if zH != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, ko)
	a = m.M
cF:
	zI = us + 4
	if zI != 24 {
		us = zI
		goto lu
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < zJ {
		goto cG
	}
	zK = zJ + -1
	*(*int32)(unsafe.Add(a, uint32(kn))) = zK
	if zK != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, kn)
	a = m.M
cG:
	kp = m.G1
	agn = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = agn
	aRK = *(*int64)(unsafe.Add(a, uint32(kp)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aRK
	ago = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ago
	agp = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = agp
	agq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = agq
	agr = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[37])))
	zL = 0
	kq = Fn9142(m, agr, b+48, 6, zL, zL)
	a = m.M
	if kq != 0 {
		goto lv
	}
	f = b
	g = 1
	h = 43
	goto a
L:
	ad9 = 0
	i = jT
	j = b
	k = e
	l = jU
	n = ad9
	o = jV
	p = ad9
	q = jW
	r = jX
	s = jY
	t = jZ
	u = j0
	v = j1
	w = j2
	goto b
A:
	jT = e2
	jU = e3
	jV = e4
	jW = e5
	jX = e6
	jY = 0
	jZ = e7
	j0 = e8
	j1 = e9
	j2 = fa
	goto L
cH:
	x6 = 0
	e2 = ad3
	e3 = ad4
	e4 = ad5
	e5 = x6
	e6 = ad6
	e7 = ad7
	e8 = ad8
	e9 = x6
	fa = x6
	goto A
cI:
	ad2 = 0
	ad3 = adY
	ad4 = adZ
	ad5 = ad0
	ad6 = ad1
	ad7 = ad2
	ad8 = ad2
	goto cH
lv:
	mL = m.G1
	ags = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ags
	aRL = *(*int64)(unsafe.Add(a, uint32(mL)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aRL
	agt = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = agt
	agu = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = agu
	agv = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = agv
	ut = 0
lw:
	zM = *(*int32)(unsafe.Add(a, uint32(b+48+ut)))
	kr = Fn9143(m, kq, zM)
	a = m.M
	if kr == 0 {
		goto cJ
	}
	agw = m.G1
	agx = *(*int32)(unsafe.Add(a, uint32(agw)+uint32(_consts[1])))
	agy = m.Env.PyDict_SetItem(m, agx, zM, kr)
	a = m.M
	if agy < 0 {
		goto cJ
	}
	zN = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < zN {
		goto cK
	}
	zO = zN + -1
	*(*int32)(unsafe.Add(a, uint32(kr))) = zO
	if zO != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, kr)
	a = m.M
cK:
	zP = ut + 4
	if zP != 24 {
		ut = zP
		goto lw
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < zQ {
		goto cL
	}
	zR = zQ + -1
	*(*int32)(unsafe.Add(a, uint32(kq))) = zR
	if zR != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, kq)
	a = m.M
cL:
	mM = m.G1
	agz = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = agz
	aRM = *(*int64)(unsafe.Add(a, uint32(mM)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aRM
	agA = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = agA
	agB = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = agB
	uu = 0
	agC = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[42])))
	aD = Fn9142(m, agC, b+48, 5, uu, uu)
	a = m.M
	if aD != 0 {
		goto lx
	}
	f = b
	g = 1
	h = 45
	goto a
cE:
	adY = kn
	adZ = 42
	ad0 = ko
	ad1 = 0
	goto cI
M:
	qy = 0
	e2 = jP
	e3 = jQ
	e4 = jR
	e5 = jS
	e6 = qy
	e7 = qy
	e8 = qy
	e9 = qy
	fa = qy
	goto A
y:
	bT = cT
	bU = cU
	bV = 0
	goto m
cM:
	Bk = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < Bk {
		goto cN
	}
	Bl = Bk + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = Bl
	if Bl != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
cN:
	if Bj == 0 {
		goto ly
	}
	mO = 0
	ahY = m.G1
	ahZ = *(*int32)(unsafe.Add(a, uint32(ahY)+uint32(_consts[43])))
	kH = Fn9142(m, ahZ, mO, mO, mO, mO)
	a = m.M
	if kH != 0 {
		goto lz
	}
	f = b
	g = 1
	h = 65
	goto a
cJ:
	adY = kq
	adZ = 43
	ad0 = kr
	ad1 = 0
	goto cI
lx:
	mN = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[41])))
	zT = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[40])))
	zU = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[44])))
	zV = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[39])))
	cv = 45
	zW = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[38])))
	ks = Fn9143(m, aD, zW)
	a = m.M
	if ks == 0 {
		cs = aD
		ct = cv
		cu = uu
		goto t
	}
	zX = 0
	agD = m.G1
	agE = *(*int32)(unsafe.Add(a, uint32(agD)+uint32(_consts[1])))
	agF = m.Env.PyDict_SetItem(m, agE, zW, ks)
	a = m.M
	if agF < zX {
		jP = aD
		jQ = cv
		jR = ks
		jS = zX
		goto M
	}
	zY = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < zY {
		goto cO
	}
	zZ = zY + -1
	*(*int32)(unsafe.Add(a, uint32(ks))) = zZ
	if zZ != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, ks)
	a = m.M
cO:
	kt = Fn9143(m, aD, zV)
	a = m.M
	if kt == 0 {
		cT = aD
		cU = cv
		goto y
	}
	z0 = 0
	agG = m.G1
	agH = *(*int32)(unsafe.Add(a, uint32(agG)+uint32(_consts[1])))
	agI = m.Env.PyDict_SetItem(m, agH, zV, kt)
	a = m.M
	if agI < z0 {
		jP = aD
		jQ = cv
		jR = kt
		jS = z0
		goto M
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < z1 {
		goto cP
	}
	z2 = z1 + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = z2
	if z2 != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
cP:
	ku = Fn9143(m, aD, zU)
	a = m.M
	if ku == 0 {
		cT = aD
		cU = cv
		goto y
	}
	z3 = 0
	agJ = m.G1
	agK = *(*int32)(unsafe.Add(a, uint32(agJ)+uint32(_consts[1])))
	agL = m.Env.PyDict_SetItem(m, agK, zU, ku)
	a = m.M
	if agL < z3 {
		jP = aD
		jQ = cv
		jR = ku
		jS = z3
		goto M
	}
	z4 = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < z4 {
		goto cQ
	}
	z5 = z4 + -1
	*(*int32)(unsafe.Add(a, uint32(ku))) = z5
	if z5 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, ku)
	a = m.M
cQ:
	kv = Fn9143(m, aD, zT)
	a = m.M
	if kv == 0 {
		cT = aD
		cU = cv
		goto y
	}
	z6 = 0
	agM = m.G1
	agN = *(*int32)(unsafe.Add(a, uint32(agM)+uint32(_consts[1])))
	agO = m.Env.PyDict_SetItem(m, agN, zT, kv)
	a = m.M
	if agO < z6 {
		jP = aD
		jQ = cv
		jR = kv
		jS = z6
		goto M
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < z7 {
		goto cR
	}
	z8 = z7 + -1
	*(*int32)(unsafe.Add(a, uint32(kv))) = z8
	if z8 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, kv)
	a = m.M
cR:
	kw = Fn9143(m, aD, zS)
	a = m.M
	if kw == 0 {
		cT = aD
		cU = cv
		goto y
	}
	agP = m.G1
	agQ = *(*int32)(unsafe.Add(a, uint32(agP)+uint32(_consts[1])))
	agR = m.Env.PyDict_SetItem(m, agQ, zS, kw)
	a = m.M
	if !(0 <= agR) {
		c0 = 0
		i = aD
		j = b
		k = e
		l = cv
		n = c0
		o = kw
		p = c0
		q = c0
		r = c0
		s = c0
		t = c0
		u = c0
		v = c0
		w = c0
		goto b
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < z9 {
		goto cS
	}
	Aa = z9 + -1
	*(*int32)(unsafe.Add(a, uint32(kw))) = Aa
	if Aa != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, kw)
	a = m.M
cS:
	Ab = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < Ab {
		goto cT
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = Ac
	if Ac != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
cT:
	Ad = m.G1
	agS = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = agS
	uv = 0
	agT = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[42])))
	gY = Fn9142(m, agT, b+48, 1, uv, uv)
	a = m.M
	if gY == 0 {
		f = b
		g = 1
		h = 52
		goto a
	}
	Ae = 52
	agU = m.G1
	agV = *(*int32)(unsafe.Add(a, uint32(agU)+uint32(_consts[45])))
	kx = Fn9143(m, gY, agV)
	a = m.M
	if kx == 0 {
		cs = gY
		ct = Ae
		cu = uv
		goto t
	}
	Af = m.G1
	agW = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[1])))
	agX = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[46])))
	agY = m.Env.PyDict_SetItem(m, agW, agX, kx)
	a = m.M
	if !(0 <= agY) {
		c1 = 0
		i = gY
		j = b
		k = e
		l = Ae
		n = c1
		o = kx
		p = c1
		q = c1
		r = c1
		s = c1
		t = c1
		u = c1
		v = c1
		w = c1
		goto b
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < Ag {
		goto cU
	}
	Ah = Ag + -1
	*(*int32)(unsafe.Add(a, uint32(kx))) = Ah
	if Ah != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, kx)
	a = m.M
cU:
	Ai = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < Ai {
		goto cV
	}
	Aj = Ai + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = Aj
	if Aj != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
cV:
	Ak = m.G1
	agZ = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = agZ
	uw = 0
	ag0 = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[42])))
	gZ = Fn9142(m, ag0, b+48, 1, uw, uw)
	a = m.M
	if gZ == 0 {
		f = b
		g = 1
		h = 53
		goto a
	}
	Al = 53
	ag1 = m.G1
	ag2 = *(*int32)(unsafe.Add(a, uint32(ag1)+uint32(_consts[47])))
	ky = Fn9143(m, gZ, ag2)
	a = m.M
	if ky == 0 {
		cs = gZ
		ct = Al
		cu = uw
		goto t
	}
	Am = m.G1
	ag3 = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[1])))
	ag4 = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[48])))
	ag5 = m.Env.PyDict_SetItem(m, ag3, ag4, ky)
	a = m.M
	if !(0 <= ag5) {
		c2 = 0
		i = gZ
		j = b
		k = e
		l = Al
		n = c2
		o = ky
		p = c2
		q = c2
		r = c2
		s = c2
		t = c2
		u = c2
		v = c2
		w = c2
		goto b
	}
	An = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < An {
		goto cW
	}
	Ao = An + -1
	*(*int32)(unsafe.Add(a, uint32(ky))) = Ao
	if Ao != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, ky)
	a = m.M
cW:
	Ap = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < Ap {
		goto cX
	}
	Aq = Ap + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = Aq
	if Aq != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
cX:
	Ar = m.G1
	ag6 = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag6
	ux = 0
	ag7 = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[50])))
	g0 = Fn9142(m, ag7, b+48, 1, ux, ux)
	a = m.M
	if g0 == 0 {
		f = b
		g = 1
		h = 54
		goto a
	}
	As = 54
	ag8 = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(ag8)+uint32(_consts[49])))
	kz = Fn9143(m, g0, At)
	a = m.M
	if kz == 0 {
		cs = g0
		ct = As
		cu = ux
		goto t
	}
	ag9 = m.G1
	aha = *(*int32)(unsafe.Add(a, uint32(ag9)+uint32(_consts[1])))
	ahb = m.Env.PyDict_SetItem(m, aha, At, kz)
	a = m.M
	if !(0 <= ahb) {
		c3 = 0
		i = g0
		j = b
		k = e
		l = As
		n = c3
		o = kz
		p = c3
		q = c3
		r = c3
		s = c3
		t = c3
		u = c3
		v = c3
		w = c3
		goto b
	}
	Au = *(*int32)(unsafe.Add(a, uint32(kz)))
	if 1073741823 < Au {
		goto cY
	}
	Av = Au + -1
	*(*int32)(unsafe.Add(a, uint32(kz))) = Av
	if Av != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, kz)
	a = m.M
cY:
	Aw = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < Aw {
		goto cZ
	}
	Ax = Aw + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = Ax
	if Ax != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
cZ:
	Ay = m.G1
	ahc = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ahc
	uy = 0
	ahd = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[52])))
	g1 = Fn9142(m, ahd, b+48, 1, uy, uy)
	a = m.M
	if g1 == 0 {
		f = b
		g = 1
		h = 56
		goto a
	}
	Az = 56
	ahe = m.G1
	AA = *(*int32)(unsafe.Add(a, uint32(ahe)+uint32(_consts[51])))
	kA = Fn9143(m, g1, AA)
	a = m.M
	if kA == 0 {
		cs = g1
		ct = Az
		cu = uy
		goto t
	}
	ahf = m.G1
	ahg = *(*int32)(unsafe.Add(a, uint32(ahf)+uint32(_consts[1])))
	ahh = m.Env.PyDict_SetItem(m, ahg, AA, kA)
	a = m.M
	if !(0 <= ahh) {
		c4 = 0
		i = g1
		j = b
		k = e
		l = Az
		n = c4
		o = kA
		p = c4
		q = c4
		r = c4
		s = c4
		t = c4
		u = c4
		v = c4
		w = c4
		goto b
	}
	AB = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < AB {
		goto c0
	}
	AC = AB + -1
	*(*int32)(unsafe.Add(a, uint32(kA))) = AC
	if AC != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, kA)
	a = m.M
c0:
	AD = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < AD {
		goto c1
	}
	AE = AD + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = AE
	if AE != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
c1:
	uz = m.G1
	aRN = *(*int64)(unsafe.Add(a, uint32(uz)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aRN
	ahi = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[54])))
	ahj = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[55])))
	cw = Fn9142(m, ahi, b+48, 2, ahj, 1)
	a = m.M
	if cw == 0 {
		f = b
		g = 1
		h = 58
		goto a
	}
	AF = m.G1
	AG = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[56])))
	rb = 58
	AH = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[53])))
	kB = Fn9143(m, cw, AH)
	a = m.M
	if kB == 0 {
		cT = cw
		cU = rb
		goto y
	}
	AI = 0
	ahk = m.G1
	ahl = *(*int32)(unsafe.Add(a, uint32(ahk)+uint32(_consts[1])))
	ahm = m.Env.PyDict_SetItem(m, ahl, AH, kB)
	a = m.M
	if ahm < AI {
		jP = cw
		jQ = rb
		jR = kB
		jS = AI
		goto M
	}
	AJ = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < AJ {
		goto c2
	}
	AK = AJ + -1
	*(*int32)(unsafe.Add(a, uint32(kB))) = AK
	if AK != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, kB)
	a = m.M
c2:
	kC = Fn9143(m, cw, AG)
	a = m.M
	if kC == 0 {
		cT = cw
		cU = rb
		goto y
	}
	ahn = m.G1
	aho = *(*int32)(unsafe.Add(a, uint32(ahn)+uint32(_consts[1])))
	ahp = m.Env.PyDict_SetItem(m, aho, AG, kC)
	a = m.M
	if !(0 <= ahp) {
		c5 = 0
		i = cw
		j = b
		k = e
		l = rb
		n = c5
		o = kC
		p = c5
		q = c5
		r = c5
		s = c5
		t = c5
		u = c5
		v = c5
		w = c5
		goto b
	}
	AL = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < AL {
		goto c3
	}
	AM = AL + -1
	*(*int32)(unsafe.Add(a, uint32(kC))) = AM
	if AM != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, kC)
	a = m.M
c3:
	AN = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < AN {
		goto c4
	}
	AO = AN + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = AO
	if AO != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
c4:
	uA = m.G1
	ahq = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ahq
	ahr = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[58])))
	AP = 1
	ahs = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[59])))
	g2 = Fn9142(m, ahr, b+48, AP, ahs, AP)
	a = m.M
	if g2 == 0 {
		f = b
		g = 1
		h = 59
		goto a
	}
	AQ = 59
	aht = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(aht)+uint32(_consts[57])))
	kD = Fn9143(m, g2, AR)
	a = m.M
	if kD == 0 {
		cT = g2
		cU = AQ
		goto y
	}
	ahu = m.G1
	ahv = *(*int32)(unsafe.Add(a, uint32(ahu)+uint32(_consts[1])))
	ahw = m.Env.PyDict_SetItem(m, ahv, AR, kD)
	a = m.M
	if !(0 <= ahw) {
		c6 = 0
		i = g2
		j = b
		k = e
		l = AQ
		n = c6
		o = kD
		p = c6
		q = c6
		r = c6
		s = c6
		t = c6
		u = c6
		v = c6
		w = c6
		goto b
	}
	AS = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < AS {
		goto c5
	}
	AT = AS + -1
	*(*int32)(unsafe.Add(a, uint32(kD))) = AT
	if AT != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, kD)
	a = m.M
c5:
	AU = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < AU {
		goto c6
	}
	AV = AU + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = AV
	if AV != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
c6:
	uB = m.G1
	ahx = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ahx
	ahy = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[61])))
	AW = 1
	ahz = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[62])))
	g3 = Fn9142(m, ahy, b+48, AW, ahz, AW)
	a = m.M
	if g3 == 0 {
		f = b
		g = 1
		h = 60
		goto a
	}
	AX = 60
	ahA = m.G1
	AY = *(*int32)(unsafe.Add(a, uint32(ahA)+uint32(_consts[60])))
	kE = Fn9143(m, g3, AY)
	a = m.M
	if kE == 0 {
		cT = g3
		cU = AX
		goto y
	}
	ahB = m.G1
	ahC = *(*int32)(unsafe.Add(a, uint32(ahB)+uint32(_consts[1])))
	ahD = m.Env.PyDict_SetItem(m, ahC, AY, kE)
	a = m.M
	if !(0 <= ahD) {
		c7 = 0
		i = g3
		j = b
		k = e
		l = AX
		n = c7
		o = kE
		p = c7
		q = c7
		r = c7
		s = c7
		t = c7
		u = c7
		v = c7
		w = c7
		goto b
	}
	AZ = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < AZ {
		goto c7
	}
	A0 = AZ + -1
	*(*int32)(unsafe.Add(a, uint32(kE))) = A0
	if A0 != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, kE)
	a = m.M
c7:
	A1 = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < A1 {
		goto c8
	}
	A2 = A1 + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = A2
	if A2 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
c8:
	uC = m.G1
	ahE = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ahE
	ahF = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[64])))
	A3 = 1
	ahG = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[65])))
	g4 = Fn9142(m, ahF, b+48, A3, ahG, A3)
	a = m.M
	if g4 == 0 {
		f = b
		g = 1
		h = 61
		goto a
	}
	A4 = 61
	ahH = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(ahH)+uint32(_consts[63])))
	kF = Fn9143(m, g4, A5)
	a = m.M
	if kF == 0 {
		cT = g4
		cU = A4
		goto y
	}
	ahI = m.G1
	ahJ = *(*int32)(unsafe.Add(a, uint32(ahI)+uint32(_consts[1])))
	ahK = m.Env.PyDict_SetItem(m, ahJ, A5, kF)
	a = m.M
	if !(0 <= ahK) {
		c8 = 0
		i = g4
		j = b
		k = e
		l = A4
		n = c8
		o = kF
		p = c8
		q = c8
		r = c8
		s = c8
		t = c8
		u = c8
		v = c8
		w = c8
		goto b
	}
	A6 = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < A6 {
		goto c9
	}
	A7 = A6 + -1
	*(*int32)(unsafe.Add(a, uint32(kF))) = A7
	if A7 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, kF)
	a = m.M
c9:
	A8 = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < A8 {
		goto da
	}
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = A9
	if A9 != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
da:
	uD = m.G1
	ahL = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ahL
	ahM = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[67])))
	Ba = 1
	ahN = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[68])))
	g5 = Fn9142(m, ahM, b+48, Ba, ahN, Ba)
	a = m.M
	if g5 == 0 {
		f = b
		g = 1
		h = 62
		goto a
	}
	Bb = 62
	ahO = m.G1
	Bc = *(*int32)(unsafe.Add(a, uint32(ahO)+uint32(_consts[66])))
	kG = Fn9143(m, g5, Bc)
	a = m.M
	if kG == 0 {
		cT = g5
		cU = Bb
		goto y
	}
	ahP = m.G1
	ahQ = *(*int32)(unsafe.Add(a, uint32(ahP)+uint32(_consts[1])))
	ahR = m.Env.PyDict_SetItem(m, ahQ, Bc, kG)
	a = m.M
	if !(0 <= ahR) {
		c9 = 0
		i = g5
		j = b
		k = e
		l = Bb
		n = c9
		o = kG
		p = c9
		q = c9
		r = c9
		s = c9
		t = c9
		u = c9
		v = c9
		w = c9
		goto b
	}
	Bd = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < Bd {
		goto db
	}
	Be = Bd + -1
	*(*int32)(unsafe.Add(a, uint32(kG))) = Be
	if Be != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, kG)
	a = m.M
db:
	Bf = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < Bf {
		goto dc
	}
	Bg = Bf + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = Bg
	if Bg != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
dc:
	ahS = m.G1
	ahT = *(*int32)(unsafe.Add(a, uint32(ahS)+uint32(_consts[32])))
	cx = Fn9144(m, ahT)
	a = m.M
	if cx == 0 {
		f = b
		g = 1
		h = 64
		goto a
	}
	ahU = m.G18
	if cx == ahU {
		goto dd
	}
	ahV = m.G17
	if cx == ahV {
		goto dd
	}
	ahW = m.G5
	if cx != ahW {
		goto lA
	}
dd:
	ahX = m.G18
	Bj = base.B2i32(cx == ahX)
	goto cM
lA:
	Bh = 0
	Bi = m.Env.PyObject_IsTrue(m, cx)
	a = m.M
	if Bh <= Bi {
		Bj = Bi
		goto cM
	}
	bT = cx
	bU = 64
	bV = Bh
	goto m
de:
	al = m.G1
	aRO = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aRO
	aib = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aib
	aic = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aic
	aid = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aid
	aie = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aie
	aif = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aif
	aig = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aig
	aRP = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_rotl(aRP, int64(32))
	aih = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aih
	aii = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aii
	aij = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aij
	aik = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aik
	ail = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ail
	aim = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aim
	ain = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ain
	aio = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aio
	aip = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aip
	aiq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aiq
	air = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = air
	ais = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ais
	ait = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ait
	aiu = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aiu
	aiv = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aiv
	kI = Fn9145(m, b+48, 25)
	a = m.M
	if kI != 0 {
		goto lB
	}
	f = b
	g = 1
	h = 73
	goto a
ly:
	Bp = m.G1
	ah7 = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[1])))
	ah8 = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[43])))
	ah9 = m.G5
	aia = m.Env.PyDict_SetItem(m, ah7, ah8, ah9)
	a = m.M
	if 0 <= aia {
		goto de
	}
	f = b
	g = 1
	h = 70
	goto a
lz:
	Bm = m.G1
	ah0 = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[1])))
	ah1 = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[43])))
	ah2 = m.Env.PyDict_SetItem(m, ah0, ah1, kH)
	a = m.M
	if !(0 <= ah2) {
		bT = kH
		bU = 65
		bV = mO
		goto m
	}
	Bn = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < Bn {
		goto df
	}
	Bo = Bn + -1
	*(*int32)(unsafe.Add(a, uint32(kH))) = Bo
	if Bo != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, kH)
	a = m.M
df:
	uE = m.G1
	ah3 = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[1])))
	ah4 = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[92])))
	ah5 = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[93])))
	ah6 = m.Env.PyDict_SetItem(m, ah3, ah4, ah5)
	a = m.M
	if 0 <= ah6 {
		goto de
	}
	f = b
	g = 1
	h = 67
	goto a
lB:
	Bq = 0
	Br = m.G1
	aiw = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[1])))
	aix = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[94])))
	aiy = m.Env.PyDict_SetItem(m, aiw, aix, kI)
	a = m.M
	if !(Bq <= aiy) {
		bT = kI
		bU = 73
		bV = Bq
		goto m
	}
	Bs = *(*int32)(unsafe.Add(a, uint32(kI)))
	if 1073741823 < Bs {
		goto dg
	}
	Bt = Bs + -1
	*(*int32)(unsafe.Add(a, uint32(kI))) = Bt
	if Bt != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, kI)
	a = m.M
dg:
	Bu = 0
	rc = m.G1
	aiz = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[4])))
	Bv = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[73])))
	aiA = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[95])))
	aiB = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[96])))
	x = Fn9146(m, Bu, aiz, Bv, Bv, aiA, aiB)
	a = m.M
	if x == 0 {
		f = b
		g = 1
		h = 103
		goto a
	}
	bW = m.Env.PyDict_New(m)
	a = m.M
	if bW == 0 {
		cs = x
		ct = 103
		cu = Bu
		goto t
	}
	Bw = 0
	Bx = m.G1
	aiC = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[97])))
	aiD = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[98])))
	aiE = m.Env.PyDict_SetItem(m, bW, aiC, aiD)
	a = m.M
	if aiE < Bw {
		gT = Bw
		goto G
	}
	By = 0
	Bz = m.G1
	aiF = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[99])))
	aiG = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[100])))
	aiH = m.Env.PyDict_SetItem(m, bW, aiF, aiG)
	a = m.M
	if aiH < By {
		gT = By
		goto G
	}
	BA = 0
	BB = m.G1
	aiI = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[101])))
	aiJ = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[102])))
	aiK = m.Env.PyDict_SetItem(m, bW, aiI, aiJ)
	a = m.M
	if aiK < BA {
		gT = BA
		goto G
	}
	BC = 0
	BD = m.G1
	aiL = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[103])))
	aiM = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[104])))
	aiN = m.Env.PyDict_SetItem(m, bW, aiL, aiM)
	a = m.M
	if aiN < BC {
		gT = BC
		goto G
	}
	BE = 0
	BF = m.G1
	aiO = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[105])))
	aiP = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[98])))
	aiQ = m.Env.PyDict_SetItem(m, bW, aiO, aiP)
	a = m.M
	if aiQ < BE {
		gT = BE
		goto G
	}
	BG = 0
	BH = m.G1
	aiR = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[106])))
	aiS = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[104])))
	aiT = m.Env.PyDict_SetItem(m, bW, aiR, aiS)
	a = m.M
	if aiT < BG {
		gT = BG
		goto G
	}
	BI = 0
	BJ = m.G1
	aiU = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[107])))
	aiV = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[102])))
	aiW = m.Env.PyDict_SetItem(m, bW, aiU, aiV)
	a = m.M
	if aiW < BI {
		gT = BI
		goto G
	}
	aiX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aiY = m.G16
	aiZ = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(aiZ)+uint32(_consts[108])))
	if aiX != aiY {
		goto lC
	}
	ai0 = m.Env.PyDict_SetItem(m, x, BK, bW)
	a = m.M
	BL = ai0
lD:
	BM = 0
	if BL < BM {
		gT = BM
		goto G
	}
	BN = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < BN {
		goto dh
	}
	BO = BN + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = BO
	if BO != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
dh:
	ai2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ai3 = m.G16
	ai4 = m.G1
	BP = *(*int32)(unsafe.Add(a, uint32(ai4)+uint32(_consts[97])))
	if ai2 != ai3 {
		goto lE
	}
	ai5 = m.G5
	ai6 = m.Env.PyDict_SetItem(m, x, BP, ai5)
	a = m.M
	BQ = ai6
lF:
	BR = 0
	if BR <= BQ {
		goto lG
	}
	bT = x
	bU = 116
	bV = BR
	goto m
G:
	jP = x
	jQ = 103
	jR = bW
	jS = gT
	goto M
lC:
	ai1 = m.Env.PyObject_SetItem(m, x, BK, bW)
	a = m.M
	BL = ai1
	goto lD
lE:
	ai7 = m.G5
	ai8 = m.Env.PyObject_SetItem(m, x, BP, ai7)
	a = m.M
	BQ = ai8
	goto lF
lG:
	ai9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aja = m.G16
	ajb = m.G1
	BS = *(*int32)(unsafe.Add(a, uint32(ajb)+uint32(_consts[99])))
	if ai9 != aja {
		goto lH
	}
	ajc = m.G5
	ajd = m.Env.PyDict_SetItem(m, x, BS, ajc)
	a = m.M
	BT = ajd
lI:
	BU = 0
	if BU <= BT {
		goto lJ
	}
	bT = x
	bU = 117
	bV = BU
	goto m
lH:
	aje = m.G5
	ajf = m.Env.PyObject_SetItem(m, x, BS, aje)
	a = m.M
	BT = ajf
	goto lI
lJ:
	ajg = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ajh = m.G16
	aji = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(aji)+uint32(_consts[101])))
	if ajg != ajh {
		goto lK
	}
	ajj = m.G5
	ajk = m.Env.PyDict_SetItem(m, x, BV, ajj)
	a = m.M
	BW = ajk
lL:
	BX = 0
	if BX <= BW {
		goto lM
	}
	bT = x
	bU = 118
	bV = BX
	goto m
lK:
	ajl = m.G5
	ajm = m.Env.PyObject_SetItem(m, x, BV, ajl)
	a = m.M
	BW = ajm
	goto lL
lM:
	ajn = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ajo = m.G16
	ajp = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(ajp)+uint32(_consts[103])))
	if ajn != ajo {
		goto lN
	}
	ajq = m.G5
	ajr = m.Env.PyDict_SetItem(m, x, BY, ajq)
	a = m.M
	BZ = ajr
lO:
	B0 = 0
	if B0 <= BZ {
		goto lP
	}
	bT = x
	bU = 119
	bV = B0
	goto m
lN:
	ajs = m.G5
	ajt = m.Env.PyObject_SetItem(m, x, BY, ajs)
	a = m.M
	BZ = ajt
	goto lO
lP:
	aju = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ajv = m.G16
	ajw = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(ajw)+uint32(_consts[105])))
	if aju != ajv {
		goto lQ
	}
	ajx = m.G5
	ajy = m.Env.PyDict_SetItem(m, x, B1, ajx)
	a = m.M
	B2 = ajy
lR:
	B3 = 0
	if B3 <= B2 {
		goto lS
	}
	bT = x
	bU = 120
	bV = B3
	goto m
lQ:
	ajz = m.G5
	ajA = m.Env.PyObject_SetItem(m, x, B1, ajz)
	a = m.M
	B2 = ajA
	goto lR
lS:
	ajB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ajC = m.G16
	ajD = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(ajD)+uint32(_consts[106])))
	if ajB != ajC {
		goto lT
	}
	ajE = m.G5
	ajF = m.Env.PyDict_SetItem(m, x, B4, ajE)
	a = m.M
	B5 = ajF
lU:
	B6 = 0
	if B6 <= B5 {
		goto lV
	}
	tA = x
	tB = 121
	tC = 0
	tD = B6
	goto ax
lT:
	ajG = m.G5
	ajH = m.Env.PyObject_SetItem(m, x, B4, ajG)
	a = m.M
	B5 = ajH
	goto lU
lV:
	ajI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ajJ = m.G16
	ajK = m.G1
	B7 = *(*int32)(unsafe.Add(a, uint32(ajK)+uint32(_consts[107])))
	if ajI != ajJ {
		goto lW
	}
	ajL = m.G5
	ajM = m.Env.PyDict_SetItem(m, x, B7, ajL)
	a = m.M
	B8 = ajM
lX:
	uF = 0
	if uF <= B8 {
		goto lY
	}
	tA = x
	tB = 122
	tC = 0
	tD = uF
	goto ax
lW:
	ajN = m.G5
	ajO = m.Env.PyObject_SetItem(m, x, B7, ajN)
	a = m.M
	B8 = ajO
	goto lX
lY:
	rd = 124
	da = m.Env.PyDict_New(m)
	a = m.M
	if da == 0 {
		mP = 0
		L = x
		N = rd
		O = mP
		P = mP
		Q = uF
		R = mP
		S = mP
		T = mP
		goto d
	}
	B9 = 0
	Ca = m.G1
	ajP = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[109])))
	ajQ = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[110])))
	ajR = m.Env.PyDict_SetItem(m, da, ajP, ajQ)
	a = m.M
	if ajR < B9 {
		jP = x
		jQ = rd
		jR = da
		jS = B9
		goto M
	}
	uG = 0
	mQ = m.G1
	ajS = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[111])))
	ajT = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[95])))
	ajU = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[1])))
	ajV = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[112])))
	db = Fn9147(m, mQ+903744, uG, ajS, uG, ajT, ajU, ajV)
	a = m.M
	if db == 0 {
		kJ = 0
		jT = x
		jU = rd
		jV = da
		jW = kJ
		jX = kJ
		jY = uG
		jZ = kJ
		j0 = kJ
		j1 = kJ
		j2 = kJ
		goto L
	}
	ajW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+76)) = da
	mR = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < mR {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = mR + 1
	if mR == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = mR
	if mR != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aF:
	ajX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ajY = m.G16
	ajZ = m.G1
	Cb = *(*int32)(unsafe.Add(a, uint32(ajZ)+uint32(_consts[113])))
	if ajX != ajY {
		goto lZ
	}
	aj0 = m.Env.PyDict_SetItem(m, x, Cb, db)
	a = m.M
	Cc = aj0
l0:
	if 0 <= Cc {
		goto l1
	}
	dc = 0
	i = x
	j = b
	k = e
	l = rd
	n = db
	o = dc
	p = dc
	q = dc
	r = dc
	s = dc
	t = dc
	u = dc
	v = dc
	w = dc
	goto b
lZ:
	aj1 = m.Env.PyObject_SetItem(m, x, Cb, db)
	a = m.M
	Cc = aj1
	goto l0
l1:
	Cd = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < Cd {
		goto di
	}
	Ce = Cd + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = Ce
	if Ce != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
di:
	re = 137
	fm = m.Env.PyDict_New(m)
	a = m.M
	if fm == 0 {
		aA = x
		aB = re
		goto g
	}
	Cf = 0
	Cg = m.G1
	aj2 = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[109])))
	aj3 = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[114])))
	aj4 = m.Env.PyDict_SetItem(m, fm, aj2, aj3)
	a = m.M
	if aj4 < Cf {
		adW = Cf
		goto dj
	}
	rf = 0
	mS = m.G1
	aj5 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[115])))
	aj6 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[95])))
	aj7 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[1])))
	aj8 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[116])))
	g6 = Fn9147(m, mS+903760, rf, aj5, rf, aj6, aj7, aj8)
	a = m.M
	if g6 == rf {
		adW = rf
		goto dj
	}
	aj9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g6)+76)) = fm
	mT = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < mT {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = mT + 1
	if mT == 1073741823 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = mT
	if mT != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
aG:
	Ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ch
	aka = m.G1
	akb = *(*int32)(unsafe.Add(a, uint32(aka)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g6
	g7 = Fn9148(m, akb, b+52, -2147483647)
	a = m.M
	Ci = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < Ci {
		goto dk
	}
	Cj = Ci + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = Cj
	if Cj != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
dk:
	if g7 == 0 {
		adT = x
		adU = re
		adV = Ch
		goto dl
	}
	akc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	akd = m.G16
	ake = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(ake)+uint32(_consts[118])))
	if akc != akd {
		goto l2
	}
	akf = m.Env.PyDict_SetItem(m, x, Ck, g7)
	a = m.M
	Cl = akf
l3:
	if 0 <= Cl {
		goto l4
	}
	dd = 0
	i = x
	j = b
	k = e
	l = re
	n = g7
	o = dd
	p = dd
	q = dd
	r = dd
	s = dd
	t = dd
	u = dd
	v = dd
	w = dd
	goto b
g:
	adX = 0
	tA = aA
	tB = aB
	tC = adX
	tD = adX
	goto ax
dj:
	mi = 0
	fb = x
	fc = re
	fd = fm
	fe = mi
	ff = mi
	fg = adW
	fh = mi
	fi = mi
	fj = mi
	fk = mi
	goto F
dl:
	mh = 0
	y = adT
	z = adU
	A = mh
	B = mh
	C = adV
	D = mh
	E = mh
	F = mh
	G = mh
	goto c
l2:
	akg = m.Env.PyObject_SetItem(m, x, Ck, g7)
	a = m.M
	Cl = akg
	goto l3
l4:
	Cm = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < Cm {
		goto dm
	}
	Cn = Cm + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = Cn
	if Cn != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
dm:
	kK = 142
	cd = m.Env.PyDict_New(m)
	a = m.M
	if cd == 0 {
		aA = x
		aB = kK
		goto g
	}
	Co = 0
	Cp = m.G1
	akh = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[119])))
	aki = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[120])))
	akj = m.Env.PyDict_SetItem(m, cd, akh, aki)
	a = m.M
	if akj < Co {
		qv = kK
		qw = cd
		qx = Co
		goto R
	}
	Cq = 0
	Cr = m.G1
	akk = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[121])))
	akl = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[60])))
	akm = m.Env.PyDict_SetItem(m, cd, akk, akl)
	a = m.M
	if akm < Cq {
		qv = kK
		qw = cd
		qx = Cq
		goto R
	}
	Cs = 0
	Ct = m.G1
	akn = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[109])))
	ako = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[122])))
	akp = m.Env.PyDict_SetItem(m, cd, akn, ako)
	a = m.M
	if akp < Cs {
		qv = kK
		qw = cd
		qx = Cs
		goto R
	}
	rg = 0
	mU = m.G1
	akq = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[123])))
	akr = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[95])))
	aks = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[1])))
	akt = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[124])))
	de = Fn9147(m, mU+903776, rg, akq, rg, akr, aks, akt)
	a = m.M
	if de == rg {
		qv = kK
		qw = cd
		qx = rg
		goto R
	}
	aku = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(de)+76)) = cd
	mV = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < mV {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = mV + 1
	if mV == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = mV
	if mV != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aH:
	akv = *(*int32)(unsafe.Add(a, uint32(x)+4))
	akw = m.G16
	akx = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(akx)+uint32(_consts[125])))
	if akv != akw {
		goto l5
	}
	aky = m.Env.PyDict_SetItem(m, x, Cu, de)
	a = m.M
	Cv = aky
l6:
	if 0 <= Cv {
		goto l7
	}
	kL = 0
	y = x
	z = kK
	A = kL
	B = kL
	C = de
	D = kL
	E = kL
	F = kL
	G = kL
	goto c
H:
	adS = 0
	i = gJ
	j = b
	k = e
	l = gK
	n = gL
	o = adS
	p = adS
	q = gM
	r = gN
	s = gO
	t = gP
	u = gQ
	v = gR
	w = gS
	goto b
R:
	mg = 0
	gJ = x
	gK = qv
	gL = qw
	gM = mg
	gN = mg
	gO = qx
	gP = mg
	gQ = mg
	gR = mg
	gS = mg
	goto H
l5:
	akz = m.Env.PyObject_SetItem(m, x, Cu, de)
	a = m.M
	Cv = akz
	goto l6
l7:
	Cw = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < Cw {
		goto dn
	}
	Cx = Cw + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = Cx
	if Cx != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
dn:
	Cy = m.G1
	akA = *(*int32)(unsafe.Add(a, uint32(Cy)+uint32(_consts[4])))
	akB = *(*int32)(unsafe.Add(a, uint32(Cy)+uint32(_consts[73])))
	uH = 0
	akC = m.G8
	cy = Fn9149(m, akC, akB, akA, x)
	a = m.M
	if cy == 0 {
		g8 = 0
		gJ = x
		gK = 103
		gL = uH
		gM = g8
		gN = g8
		gO = g8
		gP = g8
		gQ = g8
		gR = g8
		gS = g8
		goto H
	}
	akD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	uI = 102
	akE = m.G1
	akF = *(*int32)(unsafe.Add(a, uint32(akE)+uint32(_consts[21])))
	fn = Fn9144(m, akF)
	a = m.M
	if fn == 0 {
		qv = uI
		qw = uH
		qx = cy
		goto R
	}
	akG = m.G1
	Cz = *(*int32)(unsafe.Add(a, uint32(akG)+uint32(_consts[126])))
	akH = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	CA = *(*int32)(unsafe.Add(a, uint32(akH)+72))
	if CA == 0 {
		goto l8
	}
	akI = m.T0[CA].(func(*base.Module, int32, int32) int32)(m, fn, Cz)
	a = m.M
	kM = akI
l9:
	if kM != 0 {
		goto ma
	}
	g9 = 0
	i = x
	j = b
	k = e
	l = uI
	n = uH
	o = g9
	p = fn
	q = g9
	r = g9
	s = cy
	t = g9
	u = g9
	v = g9
	w = g9
	goto b
l8:
	akJ = m.Env.PyObject_GetAttr(m, fn, Cz)
	a = m.M
	kM = akJ
	goto l9
ma:
	CB = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < CB {
		goto do
	}
	CC = CB + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = CC
	if CC != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
do:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	kN = Fn9148(m, kM, b+52, -2147483647)
	a = m.M
	CD = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < CD {
		goto dp
	}
	CE = CD + -1
	*(*int32)(unsafe.Add(a, uint32(kM))) = CE
	if CE != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, kM)
	a = m.M
dp:
	if kN == 0 {
		kO = 0
		y = x
		z = uI
		A = kO
		B = kO
		C = cy
		D = kO
		E = kO
		F = kO
		G = kO
		goto c
	}
	CF = m.G1
	akK = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[1])))
	akL = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[73])))
	akM = m.Env.PyDict_SetItem(m, akK, akL, kN)
	a = m.M
	if !(0 <= akM) {
		fo = 0
		i = x
		j = b
		k = e
		l = 103
		n = kN
		o = fo
		p = fo
		q = fo
		r = fo
		s = cy
		t = fo
		u = fo
		v = fo
		w = fo
		goto b
	}
	CG = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < CG {
		goto dq
	}
	CH = CG + -1
	*(*int32)(unsafe.Add(a, uint32(kN))) = CH
	if CH != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, kN)
	a = m.M
dq:
	CI = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < CI {
		goto dr
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = CJ
	if CJ != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
dr:
	CK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < CK {
		goto ds
	}
	CL = CK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = CL
	if CL != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ds:
	uJ = 0
	uK = m.G1
	akN = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[4])))
	CM = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[127])))
	akO = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[95])))
	c = Fn9146(m, uJ, akN, CM, CM, akO, uJ)
	a = m.M
	if c == 0 {
		f = b
		g = 1
		h = 158
		goto a
	}
	df = m.Env.PyDict_New(m)
	a = m.M
	if df == 0 {
		adT = c
		adU = 158
		adV = uJ
		goto dl
	}
	CN = 0
	CO = m.G1
	akP = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[128])))
	akQ = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[129])))
	akR = m.Env.PyDict_SetItem(m, df, akP, akQ)
	a = m.M
	if akR < CN {
		x5 = CN
		goto aI
	}
	CP = 0
	CQ = m.G1
	akS = *(*int32)(unsafe.Add(a, uint32(CQ)+uint32(_consts[130])))
	akT = *(*int32)(unsafe.Add(a, uint32(CQ)+uint32(_consts[48])))
	akU = m.Env.PyDict_SetItem(m, df, akS, akT)
	a = m.M
	if akU < CP {
		x5 = CP
		goto aI
	}
	akV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	akW = m.G16
	akX = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(akX)+uint32(_consts[108])))
	if akV != akW {
		goto mb
	}
	akY = m.Env.PyDict_SetItem(m, c, CR, df)
	a = m.M
	CS = akY
mc:
	CT = 0
	if CS < CT {
		x5 = CT
		goto aI
	}
	CU = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < CU {
		goto dt
	}
	CV = CU + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = CV
	if CV != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
dt:
	CW = 0
	CX = 159
	ak0 = m.G1
	ak1 = *(*int32)(unsafe.Add(a, uint32(ak0)+uint32(_consts[73])))
	mW = Fn9144(m, ak1)
	a = m.M
	if mW == CW {
		goto du
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	ha = Fn9148(m, mW, b+52, -2147483648)
	a = m.M
	CY = *(*int32)(unsafe.Add(a, uint32(mW)))
	if 1073741823 < CY {
		goto dv
	}
	CZ = CY + -1
	*(*int32)(unsafe.Add(a, uint32(mW))) = CZ
	if CZ != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, mW)
	a = m.M
dv:
	if ha == 0 {
		goto du
	}
	ak2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak3 = m.G16
	ak4 = m.G1
	C0 = *(*int32)(unsafe.Add(a, uint32(ak4)+uint32(_consts[128])))
	if ak2 != ak3 {
		goto md
	}
	ak5 = m.Env.PyDict_SetItem(m, c, C0, ha)
	a = m.M
	C1 = ak5
me:
	if 0 <= C1 {
		goto mf
	}
	kP = 0
	y = c
	z = CX
	A = kP
	B = kP
	C = ha
	D = kP
	E = kP
	F = kP
	G = kP
	goto c
aI:
	mf = 0
	fb = c
	fc = 158
	fd = x5
	fe = mf
	ff = mf
	fg = df
	fh = mf
	fi = mf
	fj = mf
	fk = mf
	goto F
mb:
	akZ = m.Env.PyObject_SetItem(m, c, CR, df)
	a = m.M
	CS = akZ
	goto mc
du:
	jO = 0
	fb = c
	fc = CX
	fd = CW
	fe = jO
	ff = jO
	fg = jO
	fh = jO
	fi = jO
	fj = jO
	fk = jO
	goto F
md:
	ak6 = m.Env.PyObject_SetItem(m, c, C0, ha)
	a = m.M
	C1 = ak6
	goto me
mf:
	C2 = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < C2 {
		goto dw
	}
	C3 = C2 + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = C3
	if C3 != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
dw:
	rh = 162
	cz = m.Env.PyDict_New(m)
	a = m.M
	if cz == 0 {
		aA = c
		aB = rh
		goto g
	}
	C4 = 0
	C5 = m.G1
	ak7 = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[131])))
	ak8 = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[132])))
	ak9 = m.Env.PyDict_SetItem(m, cz, ak7, ak8)
	a = m.M
	if ak9 < C4 {
		adR = C4
		goto dx
	}
	C6 = 0
	C7 = m.G1
	ala = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[109])))
	alb = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[133])))
	alc = m.Env.PyDict_SetItem(m, cz, ala, alb)
	a = m.M
	if alc < C6 {
		adR = C6
		goto dx
	}
	uL = 0
	mX = m.G1
	ald = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[134])))
	ale = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[95])))
	alf = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[1])))
	alg = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[135])))
	dg = Fn9147(m, mX+903792, uL, ald, uL, ale, alf, alg)
	a = m.M
	if dg != 0 {
		goto mg
	}
	kQ = 0
	gJ = c
	gK = rh
	gL = uL
	gM = kQ
	gN = kQ
	gO = cz
	gP = kQ
	gQ = kQ
	gR = kQ
	gS = kQ
	goto H
dx:
	me = 0
	fb = c
	fc = rh
	fd = adR
	fe = me
	ff = me
	fg = cz
	fh = me
	fi = me
	fj = me
	fk = me
	goto F
mg:
	alh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dg)+76)) = cz
	mY = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < mY {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = mY + 1
	if mY == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = mY
	if mY != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aJ:
	ali = *(*int32)(unsafe.Add(a, uint32(c)+4))
	alj = m.G16
	alk = m.G1
	C8 = *(*int32)(unsafe.Add(a, uint32(alk)+uint32(_consts[136])))
	if ali != alj {
		goto mh
	}
	all = m.Env.PyDict_SetItem(m, c, C8, dg)
	a = m.M
	C9 = all
mi:
	if 0 <= C9 {
		goto mj
	}
	mZ = 0
	L = c
	N = rh
	O = dg
	P = mZ
	Q = mZ
	R = mZ
	S = mZ
	T = mZ
	goto d
mh:
	alm = m.Env.PyObject_SetItem(m, c, C8, dg)
	a = m.M
	C9 = alm
	goto mi
mj:
	Da = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < Da {
		goto dy
	}
	Db = Da + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = Db
	if Db != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
dy:
	ri = 165
	fp = m.Env.PyDict_New(m)
	a = m.M
	if fp == 0 {
		aA = c
		aB = ri
		goto g
	}
	Dc = 0
	Dd = m.G1
	aln = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[109])))
	alo = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[137])))
	alp = m.Env.PyDict_SetItem(m, fp, aln, alo)
	a = m.M
	if alp < Dc {
		adQ = Dc
		goto dz
	}
	rj = 0
	m0 = m.G1
	alq = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[138])))
	alr = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[95])))
	als = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[1])))
	alt = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[139])))
	hb = Fn9147(m, m0+903808, rj, alq, rj, alr, als, alt)
	a = m.M
	if hb == rj {
		adQ = rj
		goto dz
	}
	alu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hb)+76)) = fp
	m1 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < m1 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = m1 + 1
	if m1 == 1073741823 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = m1
	if m1 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
aK:
	De = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = De
	alv = m.G1
	alw = *(*int32)(unsafe.Add(a, uint32(alv)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hb
	hc = Fn9148(m, alw, b+52, -2147483647)
	a = m.M
	Df = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < Df {
		goto dA
	}
	Dg = Df + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = Dg
	if Dg != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
dA:
	if hc == 0 {
		cl = ri
		cm = De
		goto p
	}
	alx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aly = m.G16
	alz = m.G1
	Dh = *(*int32)(unsafe.Add(a, uint32(alz)+uint32(_consts[140])))
	if alx != aly {
		goto mk
	}
	alA = m.Env.PyDict_SetItem(m, c, Dh, hc)
	a = m.M
	Di = alA
ml:
	if 0 <= Di {
		goto mm
	}
	m2 = 0
	L = c
	N = ri
	O = hc
	P = m2
	Q = m2
	R = m2
	S = m2
	T = m2
	goto d
dz:
	gI = 0
	i = c
	j = b
	k = e
	l = ri
	n = fp
	o = adQ
	p = gI
	q = gI
	r = gI
	s = gI
	t = gI
	u = gI
	v = gI
	w = gI
	goto b
p:
	md = 0
	e2 = c
	e3 = cl
	e4 = cm
	e5 = md
	e6 = md
	e7 = md
	e8 = md
	e9 = md
	fa = md
	goto A
mk:
	alB = m.Env.PyObject_SetItem(m, c, Dh, hc)
	a = m.M
	Di = alB
	goto ml
mm:
	Dj = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < Dj {
		goto dB
	}
	Dk = Dj + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = Dk
	if Dk != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
dB:
	rk = 173
	fq = m.Env.PyDict_New(m)
	a = m.M
	if fq == 0 {
		aA = c
		aB = rk
		goto g
	}
	Dl = 0
	Dm = m.G1
	alC = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[109])))
	alD = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[104])))
	alE = m.Env.PyDict_SetItem(m, fq, alC, alD)
	a = m.M
	if alE < Dl {
		adP = Dl
		goto dC
	}
	rl = 0
	m3 = m.G1
	alF = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[141])))
	alG = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[95])))
	alH = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[1])))
	alI = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[142])))
	hd = Fn9147(m, m3+903824, rl, alF, rl, alG, alH, alI)
	a = m.M
	if hd == rl {
		adP = rl
		goto dC
	}
	alJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hd)+76)) = fq
	m4 = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < m4 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = m4 + 1
	if m4 == 1073741823 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = m4
	if m4 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
aL:
	Dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Dn
	alK = m.G1
	alL = *(*int32)(unsafe.Add(a, uint32(alK)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hd
	he = Fn9148(m, alL, b+52, -2147483647)
	a = m.M
	Do = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < Do {
		goto dD
	}
	Dp = Do + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = Dp
	if Dp != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
dD:
	if he == 0 {
		cl = rk
		cm = Dn
		goto p
	}
	alM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	alN = m.G16
	alO = m.G1
	Dq = *(*int32)(unsafe.Add(a, uint32(alO)+uint32(_consts[143])))
	if alM != alN {
		goto mn
	}
	alP = m.Env.PyDict_SetItem(m, c, Dq, he)
	a = m.M
	Dr = alP
mo:
	if 0 <= Dr {
		goto mp
	}
	m5 = 0
	L = c
	N = rk
	O = he
	P = m5
	Q = m5
	R = m5
	S = m5
	T = m5
	goto d
dC:
	mc = 0
	jT = c
	jU = rk
	jV = adP
	jW = mc
	jX = mc
	jY = fq
	jZ = mc
	j0 = mc
	j1 = mc
	j2 = mc
	goto L
mn:
	alQ = m.Env.PyObject_SetItem(m, c, Dq, he)
	a = m.M
	Dr = alQ
	goto mo
mp:
	Ds = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < Ds {
		goto dE
	}
	Dt = Ds + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = Dt
	if Dt != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
dE:
	m6 = 181
	dh = m.Env.PyDict_New(m)
	a = m.M
	if dh == 0 {
		aA = c
		aB = m6
		goto g
	}
	Du = m.G1
	alR = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[109])))
	alS = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[104])))
	alT = m.Env.PyDict_SetItem(m, dh, alR, alS)
	a = m.M
	if alT < 0 {
		cl = m6
		cm = dh
		goto p
	}
	m7 = m.G1
	uM = 0
	alU = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[144])))
	alV = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[95])))
	alW = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[1])))
	alX = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[145])))
	hf = Fn9147(m, m7+903840, uM, alU, uM, alV, alW, alX)
	a = m.M
	if hf == uM {
		cl = m6
		cm = dh
		goto p
	}
	alY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hf)+76)) = dh
	m8 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < m8 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = m8 + 1
	if m8 == 1073741823 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = m8
	if m8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
aM:
	Dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Dv
	alZ = m.G1
	al0 = *(*int32)(unsafe.Add(a, uint32(alZ)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hf
	hg = Fn9148(m, al0, b+52, -2147483647)
	a = m.M
	Dw = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < Dw {
		goto dF
	}
	Dx = Dw + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = Dx
	if Dx != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
dF:
	if hg == 0 {
		cl = m6
		cm = Dv
		goto p
	}
	al1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al2 = m.G16
	al3 = m.G1
	Dy = *(*int32)(unsafe.Add(a, uint32(al3)+uint32(_consts[146])))
	if al1 != al2 {
		goto mq
	}
	al4 = m.Env.PyDict_SetItem(m, c, Dy, hg)
	a = m.M
	Dz = al4
mr:
	if 0 <= Dz {
		goto ms
	}
	m9 = 0
	L = c
	N = m6
	O = hg
	P = m9
	Q = m9
	R = m9
	S = m9
	T = m9
	goto d
mq:
	al5 = m.Env.PyObject_SetItem(m, c, Dy, hg)
	a = m.M
	Dz = al5
	goto mr
ms:
	DA = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < DA {
		goto dG
	}
	DB = DA + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = DB
	if DB != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
dG:
	rm = 189
	fr = m.Env.PyDict_New(m)
	a = m.M
	if fr == 0 {
		aA = c
		aB = rm
		goto g
	}
	DC = 0
	DD = m.G1
	al6 = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[109])))
	al7 = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[104])))
	al8 = m.Env.PyDict_SetItem(m, fr, al6, al7)
	a = m.M
	if al8 < DC {
		adO = DC
		goto dH
	}
	rn = 0
	na = m.G1
	al9 = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[147])))
	ama = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[95])))
	amb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[1])))
	amc = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[148])))
	hh = Fn9147(m, na+903856, rn, al9, rn, ama, amb, amc)
	a = m.M
	if hh == rn {
		adO = rn
		goto dH
	}
	amd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hh)+76)) = fr
	nb = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < nb {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = nb + 1
	if nb == 1073741823 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = nb
	if nb != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
aN:
	DE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = DE
	ame = m.G1
	amf = *(*int32)(unsafe.Add(a, uint32(ame)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hh
	hi = Fn9148(m, amf, b+52, -2147483647)
	a = m.M
	DF = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < DF {
		goto dI
	}
	DG = DF + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = DG
	if DG != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
dI:
	if hi == 0 {
		cl = rm
		cm = DE
		goto p
	}
	amg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	amh = m.G16
	ami = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(ami)+uint32(_consts[149])))
	if amg != amh {
		goto mt
	}
	amj = m.Env.PyDict_SetItem(m, c, DH, hi)
	a = m.M
	DI = amj
mu:
	if 0 <= DI {
		goto mv
	}
	nc = 0
	L = c
	N = rm
	O = hi
	P = nc
	Q = nc
	R = nc
	S = nc
	T = nc
	goto d
dH:
	gH = 0
	i = c
	j = b
	k = e
	l = rm
	n = fr
	o = adO
	p = gH
	q = gH
	r = gH
	s = gH
	t = gH
	u = gH
	v = gH
	w = gH
	goto b
mt:
	amk = m.Env.PyObject_SetItem(m, c, DH, hi)
	a = m.M
	DI = amk
	goto mu
mv:
	DJ = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < DJ {
		goto dJ
	}
	DK = DJ + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = DK
	if DK != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
dJ:
	uN = 198
	fs = m.Env.PyDict_New(m)
	a = m.M
	if fs == 0 {
		aA = c
		aB = uN
		goto g
	}
	DL = 0
	DM = m.G1
	aml = *(*int32)(unsafe.Add(a, uint32(DM)+uint32(_consts[109])))
	amm = *(*int32)(unsafe.Add(a, uint32(DM)+uint32(_consts[104])))
	amn = m.Env.PyDict_SetItem(m, fs, aml, amm)
	a = m.M
	if amn < DL {
		adN = DL
		goto dK
	}
	ro = 0
	nd = m.G1
	amo = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[150])))
	amp = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[95])))
	amq = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[1])))
	amr = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[151])))
	di = Fn9147(m, nd+903872, ro, amo, ro, amp, amq, amr)
	a = m.M
	if di == ro {
		adN = ro
		goto dK
	}
	ams = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di)+76)) = fs
	ne = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < ne {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = ne + 1
	if ne == 1073741823 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = ne
	if ne != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
aO:
	amt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	amu = m.G16
	amv = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(amv)+uint32(_consts[152])))
	if amt != amu {
		goto mw
	}
	amw = m.Env.PyDict_SetItem(m, c, DN, di)
	a = m.M
	DO = amw
mx:
	if 0 <= DO {
		goto my
	}
	dj = 0
	i = c
	j = b
	k = e
	l = uN
	n = dj
	o = di
	p = dj
	q = dj
	r = dj
	s = dj
	t = dj
	u = dj
	v = dj
	w = dj
	goto b
dK:
	qu = 0
	e2 = c
	e3 = uN
	e4 = adN
	e5 = fs
	e6 = qu
	e7 = qu
	e8 = qu
	e9 = qu
	fa = qu
	goto A
mw:
	amx = m.Env.PyObject_SetItem(m, c, DN, di)
	a = m.M
	DO = amx
	goto mx
my:
	DP = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < DP {
		goto dL
	}
	DQ = DP + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = DQ
	if DQ != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
dL:
	rp = 208
	ft = m.Env.PyDict_New(m)
	a = m.M
	if ft == 0 {
		aA = c
		aB = rp
		goto g
	}
	DR = 0
	DS = m.G1
	amy = *(*int32)(unsafe.Add(a, uint32(DS)+uint32(_consts[109])))
	amz = *(*int32)(unsafe.Add(a, uint32(DS)+uint32(_consts[98])))
	amA = m.Env.PyDict_SetItem(m, ft, amy, amz)
	a = m.M
	if amA < DR {
		adM = DR
		goto dM
	}
	rq = 0
	nf = m.G1
	amB = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[153])))
	amC = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[95])))
	amD = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[1])))
	amE = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[154])))
	hj = Fn9147(m, nf+903888, rq, amB, rq, amC, amD, amE)
	a = m.M
	if hj == rq {
		adM = rq
		goto dM
	}
	amF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hj)+76)) = ft
	ng = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < ng {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = ng + 1
	if ng == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = ng
	if ng != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
aP:
	DT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = DT
	amG = m.G1
	amH = *(*int32)(unsafe.Add(a, uint32(amG)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hj
	hk = Fn9148(m, amH, b+52, -2147483647)
	a = m.M
	DU = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < DU {
		goto dN
	}
	DV = DU + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = DV
	if DV != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
dN:
	if hk == 0 {
		cl = rp
		cm = DT
		goto p
	}
	amI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	amJ = m.G16
	amK = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(amK)+uint32(_consts[155])))
	if amI != amJ {
		goto mz
	}
	amL = m.Env.PyDict_SetItem(m, c, DW, hk)
	a = m.M
	DX = amL
mA:
	if 0 <= DX {
		goto mB
	}
	dk = 0
	i = c
	j = b
	k = e
	l = rp
	n = dk
	o = hk
	p = dk
	q = dk
	r = dk
	s = dk
	t = dk
	u = dk
	v = dk
	w = dk
	goto b
dM:
	mb = 0
	jT = c
	jU = rp
	jV = adM
	jW = mb
	jX = mb
	jY = ft
	jZ = mb
	j0 = mb
	j1 = mb
	j2 = mb
	goto L
mz:
	amM = m.Env.PyObject_SetItem(m, c, DW, hk)
	a = m.M
	DX = amM
	goto mA
mB:
	DY = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < DY {
		goto dO
	}
	DZ = DY + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = DZ
	if DZ != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
dO:
	rr = 216
	fu = m.Env.PyDict_New(m)
	a = m.M
	if fu == 0 {
		aA = c
		aB = rr
		goto g
	}
	D0 = 0
	D1 = m.G1
	amN = *(*int32)(unsafe.Add(a, uint32(D1)+uint32(_consts[109])))
	amO = *(*int32)(unsafe.Add(a, uint32(D1)+uint32(_consts[104])))
	amP = m.Env.PyDict_SetItem(m, fu, amN, amO)
	a = m.M
	if amP < D0 {
		adL = D0
		goto dP
	}
	rs = 0
	nh = m.G1
	amQ = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[156])))
	amR = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[95])))
	amS = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[1])))
	amT = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[157])))
	hl = Fn9147(m, nh+903904, rs, amQ, rs, amR, amS, amT)
	a = m.M
	if hl == rs {
		adL = rs
		goto dP
	}
	amU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hl)+76)) = fu
	ni = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < ni {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = ni + 1
	if ni == 1073741823 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = ni
	if ni != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
aQ:
	D2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D2
	amV = m.G1
	amW = *(*int32)(unsafe.Add(a, uint32(amV)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hl
	hm = Fn9148(m, amW, b+52, -2147483647)
	a = m.M
	D3 = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < D3 {
		goto dQ
	}
	D4 = D3 + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = D4
	if D4 != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
dQ:
	if hm == 0 {
		cl = rr
		cm = D2
		goto p
	}
	amX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	amY = m.G16
	amZ = m.G1
	D5 = *(*int32)(unsafe.Add(a, uint32(amZ)+uint32(_consts[158])))
	if amX != amY {
		goto mC
	}
	am0 = m.Env.PyDict_SetItem(m, c, D5, hm)
	a = m.M
	D6 = am0
mD:
	if 0 <= D6 {
		goto mE
	}
	dl = 0
	i = c
	j = b
	k = e
	l = rr
	n = dl
	o = hm
	p = dl
	q = dl
	r = dl
	s = dl
	t = dl
	u = dl
	v = dl
	w = dl
	goto b
dP:
	qt = 0
	e2 = c
	e3 = rr
	e4 = adL
	e5 = fu
	e6 = qt
	e7 = qt
	e8 = qt
	e9 = qt
	fa = qt
	goto A
mC:
	am1 = m.Env.PyObject_SetItem(m, c, D5, hm)
	a = m.M
	D6 = am1
	goto mD
mE:
	D7 = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < D7 {
		goto dR
	}
	D8 = D7 + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = D8
	if D8 != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
dR:
	rt = 224
	fv = m.Env.PyDict_New(m)
	a = m.M
	if fv == 0 {
		aA = c
		aB = rt
		goto g
	}
	D9 = 0
	Ea = m.G1
	am2 = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[109])))
	am3 = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[104])))
	am4 = m.Env.PyDict_SetItem(m, fv, am2, am3)
	a = m.M
	if am4 < D9 {
		adK = D9
		goto dS
	}
	ru = 0
	nj = m.G1
	am5 = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[159])))
	am6 = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[95])))
	am7 = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[1])))
	am8 = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[160])))
	hn = Fn9147(m, nj+903920, ru, am5, ru, am6, am7, am8)
	a = m.M
	if hn == ru {
		adK = ru
		goto dS
	}
	am9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hn)+76)) = fv
	nk = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < nk {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = nk + 1
	if nk == 1073741823 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = nk
	if nk != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
aR:
	Eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Eb
	ana = m.G1
	anb = *(*int32)(unsafe.Add(a, uint32(ana)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hn
	ho = Fn9148(m, anb, b+52, -2147483647)
	a = m.M
	Ec = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < Ec {
		goto dT
	}
	Ed = Ec + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = Ed
	if Ed != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
dT:
	if ho == 0 {
		cl = rt
		cm = Eb
		goto p
	}
	anc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	and = m.G16
	ane = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(ane)+uint32(_consts[161])))
	if anc != and {
		goto mF
	}
	anf = m.Env.PyDict_SetItem(m, c, Ee, ho)
	a = m.M
	Ef = anf
mG:
	if 0 <= Ef {
		goto mH
	}
	dm = 0
	i = c
	j = b
	k = e
	l = rt
	n = dm
	o = ho
	p = dm
	q = dm
	r = dm
	s = dm
	t = dm
	u = dm
	v = dm
	w = dm
	goto b
dS:
	gG = 0
	i = c
	j = b
	k = e
	l = rt
	n = fv
	o = adK
	p = gG
	q = gG
	r = gG
	s = gG
	t = gG
	u = gG
	v = gG
	w = gG
	goto b
mF:
	ang = m.Env.PyObject_SetItem(m, c, Ee, ho)
	a = m.M
	Ef = ang
	goto mG
mH:
	Eg = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < Eg {
		goto dU
	}
	Eh = Eg + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = Eh
	if Eh != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
dU:
	rv = 232
	dn = m.Env.PyDict_New(m)
	a = m.M
	if dn == 0 {
		aA = c
		aB = rv
		goto g
	}
	Ei = m.G1
	anh = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[109])))
	ani = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[162])))
	anj = m.Env.PyDict_SetItem(m, dn, anh, ani)
	a = m.M
	if anj < 0 {
		cl = rv
		cm = dn
		goto p
	}
	nl = m.G1
	uO = 0
	ank = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[163])))
	anl = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[95])))
	anm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[1])))
	ann = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[164])))
	do = Fn9147(m, nl+903936, uO, ank, uO, anl, anm, ann)
	a = m.M
	if do == uO {
		cl = rv
		cm = dn
		goto p
	}
	ano = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(do)+76)) = dn
	nm = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < nm {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = nm + 1
	if nm == 1073741823 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = nm
	if nm != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
aS:
	anp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	anq = m.G16
	anr = m.G1
	Ej = *(*int32)(unsafe.Add(a, uint32(anr)+uint32(_consts[165])))
	if anp != anq {
		goto mI
	}
	ans = m.Env.PyDict_SetItem(m, c, Ej, do)
	a = m.M
	Ek = ans
mJ:
	if 0 <= Ek {
		goto mK
	}
	nn = 0
	L = c
	N = rv
	O = do
	P = nn
	Q = nn
	R = nn
	S = nn
	T = nn
	goto d
mI:
	ant = m.Env.PyObject_SetItem(m, c, Ej, do)
	a = m.M
	Ek = ant
	goto mJ
mK:
	El = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < El {
		goto dV
	}
	Em = El + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = Em
	if Em != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
dV:
	rw = 239
	fw = m.Env.PyDict_New(m)
	a = m.M
	if fw == 0 {
		aA = c
		aB = rw
		goto g
	}
	En = 0
	Eo = m.G1
	anu = *(*int32)(unsafe.Add(a, uint32(Eo)+uint32(_consts[109])))
	anv = *(*int32)(unsafe.Add(a, uint32(Eo)+uint32(_consts[104])))
	anw = m.Env.PyDict_SetItem(m, fw, anu, anv)
	a = m.M
	if anw < En {
		adJ = En
		goto dW
	}
	rx = 0
	no = m.G1
	anx = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[166])))
	anz = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[95])))
	anA = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[1])))
	anB = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[167])))
	hp = Fn9147(m, no+903952, rx, anx, rx, anz, anA, anB)
	a = m.M
	if hp == rx {
		adJ = rx
		goto dW
	}
	anC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hp)+76)) = fw
	np = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < np {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = np + 1
	if np == 1073741823 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = np
	if np != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
aT:
	Ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ep
	anD = m.G1
	anE = *(*int32)(unsafe.Add(a, uint32(anD)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hp
	hq = Fn9148(m, anE, b+52, -2147483647)
	a = m.M
	Eq = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < Eq {
		goto dX
	}
	Er = Eq + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = Er
	if Er != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
dX:
	if hq == 0 {
		cl = rw
		cm = Ep
		goto p
	}
	anF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	anG = m.G16
	anH = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(anH)+uint32(_consts[168])))
	if anF != anG {
		goto mL
	}
	anI = m.Env.PyDict_SetItem(m, c, Es, hq)
	a = m.M
	Et = anI
mM:
	if 0 <= Et {
		goto mN
	}
	nq = 0
	L = c
	N = rw
	O = hq
	P = nq
	Q = nq
	R = nq
	S = nq
	T = nq
	goto d
dW:
	ma = 0
	jT = c
	jU = rw
	jV = adJ
	jW = ma
	jX = ma
	jY = fw
	jZ = ma
	j0 = ma
	j1 = ma
	j2 = ma
	goto L
mL:
	anJ = m.Env.PyObject_SetItem(m, c, Es, hq)
	a = m.M
	Et = anJ
	goto mM
mN:
	Eu = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < Eu {
		goto dY
	}
	Ev = Eu + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = Ev
	if Ev != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
dY:
	uP = 247
	fx = m.Env.PyDict_New(m)
	a = m.M
	if fx == 0 {
		aA = c
		aB = uP
		goto g
	}
	Ew = 0
	Ex = m.G1
	anK = *(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[109])))
	anL = *(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[137])))
	anM = m.Env.PyDict_SetItem(m, fx, anK, anL)
	a = m.M
	if anM < Ew {
		adI = Ew
		goto dZ
	}
	ry = 0
	nr = m.G1
	anN = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[169])))
	anO = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[95])))
	anP = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[1])))
	anQ = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[170])))
	dp = Fn9147(m, nr+903968, ry, anN, ry, anO, anP, anQ)
	a = m.M
	if dp == ry {
		adI = ry
		goto dZ
	}
	anR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dp)+76)) = fx
	ns = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < ns {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = ns + 1
	if ns == 1073741823 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = ns
	if ns != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
aU:
	anS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	anT = m.G16
	anU = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(anU)+uint32(_consts[171])))
	if anS != anT {
		goto mO
	}
	anV = m.Env.PyDict_SetItem(m, c, Ey, dp)
	a = m.M
	Ez = anV
mP:
	if 0 <= Ez {
		goto mQ
	}
	dq = 0
	i = c
	j = b
	k = e
	l = uP
	n = dp
	o = dq
	p = dq
	q = dq
	r = dq
	s = dq
	t = dq
	u = dq
	v = dq
	w = dq
	goto b
dZ:
	qs = 0
	e2 = c
	e3 = uP
	e4 = adI
	e5 = fx
	e6 = qs
	e7 = qs
	e8 = qs
	e9 = qs
	fa = qs
	goto A
mO:
	anW = m.Env.PyObject_SetItem(m, c, Ey, dp)
	a = m.M
	Ez = anW
	goto mP
mQ:
	EA = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < EA {
		goto d0
	}
	EB = EA + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = EB
	if EB != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
d0:
	uQ = 255
	fy = m.Env.PyDict_New(m)
	a = m.M
	if fy == 0 {
		aA = c
		aB = uQ
		goto g
	}
	EC = 0
	ED = m.G1
	anX = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[109])))
	anY = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[137])))
	anZ = m.Env.PyDict_SetItem(m, fy, anX, anY)
	a = m.M
	if anZ < EC {
		adH = EC
		goto d1
	}
	rz = 0
	nt = m.G1
	an0 = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[172])))
	an1 = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[95])))
	an2 = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[1])))
	an3 = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[173])))
	dr = Fn9147(m, nt+903984, rz, an0, rz, an1, an2, an3)
	a = m.M
	if dr == rz {
		adH = rz
		goto d1
	}
	an4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dr)+76)) = fy
	nu = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < nu {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = nu + 1
	if nu == 1073741823 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = nu
	if nu != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
aV:
	an5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an6 = m.G16
	an7 = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(an7)+uint32(_consts[174])))
	if an5 != an6 {
		goto mR
	}
	an8 = m.Env.PyDict_SetItem(m, c, EE, dr)
	a = m.M
	EF = an8
mS:
	if 0 <= EF {
		goto mT
	}
	nv = 0
	L = c
	N = uQ
	O = dr
	P = nv
	Q = nv
	R = nv
	S = nv
	T = nv
	goto d
d1:
	gF = 0
	i = c
	j = b
	k = e
	l = uQ
	n = fy
	o = adH
	p = gF
	q = gF
	r = gF
	s = gF
	t = gF
	u = gF
	v = gF
	w = gF
	goto b
mR:
	an9 = m.Env.PyObject_SetItem(m, c, EE, dr)
	a = m.M
	EF = an9
	goto mS
mT:
	EG = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < EG {
		goto d2
	}
	EH = EG + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = EH
	if EH != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
d2:
	uR = 262
	fz = m.Env.PyDict_New(m)
	a = m.M
	if fz == 0 {
		aA = c
		aB = uR
		goto g
	}
	EI = 0
	EJ = m.G1
	aoa = *(*int32)(unsafe.Add(a, uint32(EJ)+uint32(_consts[109])))
	aob = *(*int32)(unsafe.Add(a, uint32(EJ)+uint32(_consts[137])))
	aoc = m.Env.PyDict_SetItem(m, fz, aoa, aob)
	a = m.M
	if aoc < EI {
		adG = EI
		goto d3
	}
	rA = 0
	nw = m.G1
	aod = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[175])))
	aoe = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[95])))
	aof = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[1])))
	aog = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[176])))
	ds = Fn9147(m, nw+904000, rA, aod, rA, aoe, aof, aog)
	a = m.M
	if ds == rA {
		adG = rA
		goto d3
	}
	aoh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+76)) = fz
	nx = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < nx {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = nx + 1
	if nx == 1073741823 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = nx
	if nx != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
aW:
	aoi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aoj = m.G16
	aok = m.G1
	EK = *(*int32)(unsafe.Add(a, uint32(aok)+uint32(_consts[177])))
	if aoi != aoj {
		goto mU
	}
	aol = m.Env.PyDict_SetItem(m, c, EK, ds)
	a = m.M
	EL = aol
mV:
	if 0 <= EL {
		goto mW
	}
	dt = 0
	i = c
	j = b
	k = e
	l = uR
	n = ds
	o = dt
	p = dt
	q = dt
	r = dt
	s = dt
	t = dt
	u = dt
	v = dt
	w = dt
	goto b
d3:
	qr = 0
	e2 = c
	e3 = uR
	e4 = adG
	e5 = fz
	e6 = qr
	e7 = qr
	e8 = qr
	e9 = qr
	fa = qr
	goto A
mU:
	aom = m.Env.PyObject_SetItem(m, c, EK, ds)
	a = m.M
	EL = aom
	goto mV
mW:
	EM = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < EM {
		goto d4
	}
	EN = EM + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = EN
	if EN != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
d4:
	uS = 266
	fA = m.Env.PyDict_New(m)
	a = m.M
	if fA == 0 {
		aA = c
		aB = uS
		goto g
	}
	EO = 0
	EP = m.G1
	aon = *(*int32)(unsafe.Add(a, uint32(EP)+uint32(_consts[109])))
	aoo = *(*int32)(unsafe.Add(a, uint32(EP)+uint32(_consts[137])))
	aop = m.Env.PyDict_SetItem(m, fA, aon, aoo)
	a = m.M
	if aop < EO {
		adF = EO
		goto d5
	}
	rB = 0
	ny = m.G1
	aoq = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[178])))
	aor = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[95])))
	aos = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[1])))
	aot = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[179])))
	du = Fn9147(m, ny+904016, rB, aoq, rB, aor, aos, aot)
	a = m.M
	if du == rB {
		adF = rB
		goto d5
	}
	aou = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(du)+76)) = fA
	nz = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < nz {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = nz + 1
	if nz == 1073741823 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = nz
	if nz != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
aX:
	aov = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aow = m.G16
	aox = m.G1
	EQ = *(*int32)(unsafe.Add(a, uint32(aox)+uint32(_consts[180])))
	if aov != aow {
		goto mX
	}
	aoy = m.Env.PyDict_SetItem(m, c, EQ, du)
	a = m.M
	ER = aoy
mY:
	if 0 <= ER {
		goto mZ
	}
	nA = 0
	L = c
	N = uS
	O = du
	P = nA
	Q = nA
	R = nA
	S = nA
	T = nA
	goto d
d5:
	gE = 0
	i = c
	j = b
	k = e
	l = uS
	n = fA
	o = adF
	p = gE
	q = gE
	r = gE
	s = gE
	t = gE
	u = gE
	v = gE
	w = gE
	goto b
mX:
	aoz = m.Env.PyObject_SetItem(m, c, EQ, du)
	a = m.M
	ER = aoz
	goto mY
mZ:
	ES = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < ES {
		goto d6
	}
	ET = ES + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = ET
	if ET != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
d6:
	uT = 269
	dv = m.Env.PyDict_New(m)
	a = m.M
	if dv == 0 {
		aA = c
		aB = uT
		goto g
	}
	EU = 0
	EV = m.G1
	aoA = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[181])))
	aoB = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[182])))
	aoC = m.Env.PyDict_SetItem(m, dv, aoA, aoB)
	a = m.M
	if aoC < EU {
		x4 = EU
		goto aY
	}
	EW = 0
	EX = m.G1
	aoD = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[109])))
	aoE = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[49])))
	aoF = m.Env.PyDict_SetItem(m, dv, aoD, aoE)
	a = m.M
	if aoF < EW {
		x4 = EW
		goto aY
	}
	rC = 0
	nB = m.G1
	aoG = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[183])))
	aoH = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[95])))
	aoI = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[1])))
	aoJ = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[184])))
	dw = Fn9147(m, nB+904032, rC, aoG, rC, aoH, aoI, aoJ)
	a = m.M
	if dw == rC {
		x4 = rC
		goto aY
	}
	aoK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dw)+76)) = dv
	nC = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < nC {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = nC + 1
	if nC == 1073741823 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = nC
	if nC != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
aZ:
	aoL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aoM = m.G16
	aoN = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(aoN)+uint32(_consts[185])))
	if aoL != aoM {
		goto m0
	}
	aoO = m.Env.PyDict_SetItem(m, c, EY, dw)
	a = m.M
	EZ = aoO
m1:
	if 0 <= EZ {
		goto m2
	}
	dx = 0
	i = c
	j = b
	k = e
	l = uT
	n = dw
	o = dx
	p = dx
	q = dx
	r = dx
	s = dx
	t = dx
	u = dx
	v = dx
	w = dx
	goto b
aY:
	qq = 0
	e2 = c
	e3 = uT
	e4 = x4
	e5 = dv
	e6 = qq
	e7 = qq
	e8 = qq
	e9 = qq
	fa = qq
	goto A
m0:
	aoP = m.Env.PyObject_SetItem(m, c, EY, dw)
	a = m.M
	EZ = aoP
	goto m1
m2:
	E0 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < E0 {
		goto d7
	}
	E1 = E0 + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = E1
	if E1 != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
d7:
	rD = 272
	cA = m.Env.PyDict_New(m)
	a = m.M
	if cA == 0 {
		aA = c
		aB = rD
		goto g
	}
	E2 = 0
	E3 = m.G1
	aoQ = *(*int32)(unsafe.Add(a, uint32(E3)+uint32(_consts[186])))
	aoR = *(*int32)(unsafe.Add(a, uint32(E3)+uint32(_consts[120])))
	aoS = m.Env.PyDict_SetItem(m, cA, aoQ, aoR)
	a = m.M
	if !(E2 <= aoS) {
		fB = 0
		i = c
		j = b
		k = e
		l = rD
		n = cA
		o = E2
		p = fB
		q = fB
		r = fB
		s = fB
		t = fB
		u = fB
		v = fB
		w = fB
		goto b
	}
	E4 = m.G1
	aoT = *(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[109])))
	aoU = *(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[187])))
	aoV = m.Env.PyDict_SetItem(m, cA, aoT, aoU)
	a = m.M
	if aoV < 0 {
		goto d8
	}
	nD = m.G1
	uU = 0
	aoW = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[188])))
	aoX = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[95])))
	aoY = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[1])))
	aoZ = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[189])))
	dy = Fn9147(m, nD+904048, uU, aoW, uU, aoX, aoY, aoZ)
	a = m.M
	if dy == uU {
		goto d8
	}
	ao0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+76)) = cA
	nE = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < nE {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = nE + 1
	if nE == 1073741823 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = nE
	if nE != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
a0:
	ao1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao2 = m.G16
	ao3 = m.G1
	E5 = *(*int32)(unsafe.Add(a, uint32(ao3)+uint32(_consts[190])))
	if ao1 != ao2 {
		goto m3
	}
	ao4 = m.Env.PyDict_SetItem(m, c, E5, dy)
	a = m.M
	E6 = ao4
m4:
	if 0 <= E6 {
		goto m5
	}
	nF = 0
	L = c
	N = rD
	O = dy
	P = nF
	Q = nF
	R = nF
	S = nF
	T = nF
	goto d
d8:
	e1 = 0
	i = c
	j = b
	k = e
	l = rD
	n = cA
	o = e1
	p = e1
	q = e1
	r = e1
	s = e1
	t = e1
	u = e1
	v = e1
	w = e1
	goto b
m3:
	ao5 = m.Env.PyObject_SetItem(m, c, E5, dy)
	a = m.M
	E6 = ao5
	goto m4
m5:
	E7 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < E7 {
		goto d9
	}
	E8 = E7 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = E8
	if E8 != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
d9:
	uV = 277
	dz = m.Env.PyDict_New(m)
	a = m.M
	if dz == 0 {
		aA = c
		aB = uV
		goto g
	}
	E9 = m.G1
	ao6 = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[186])))
	ao7 = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[120])))
	ao8 = m.Env.PyDict_SetItem(m, dz, ao6, ao7)
	a = m.M
	if ao8 < 0 {
		goto a1
	}
	Fa = m.G1
	ao9 = *(*int32)(unsafe.Add(a, uint32(Fa)+uint32(_consts[109])))
	apa = *(*int32)(unsafe.Add(a, uint32(Fa)+uint32(_consts[187])))
	apb = m.Env.PyDict_SetItem(m, dz, ao9, apa)
	a = m.M
	if apb < 0 {
		goto a1
	}
	nG = m.G1
	uW = 0
	apc = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[191])))
	apd = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[95])))
	ape = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[1])))
	apf = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[192])))
	dA = Fn9147(m, nG+904064, uW, apc, uW, apd, ape, apf)
	a = m.M
	if dA == uW {
		goto a1
	}
	apg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA)+76)) = dz
	nH = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < nH {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = nH + 1
	if nH == 1073741823 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = nH
	if nH != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
a2:
	aph = *(*int32)(unsafe.Add(a, uint32(c)+4))
	api = m.G16
	apj = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(apj)+uint32(_consts[193])))
	if aph != api {
		goto m6
	}
	apk = m.Env.PyDict_SetItem(m, c, Fb, dA)
	a = m.M
	Fc = apk
m7:
	if 0 <= Fc {
		goto m8
	}
	dB = 0
	i = c
	j = b
	k = e
	l = uV
	n = dA
	o = dB
	p = dB
	q = dB
	r = dB
	s = dB
	t = dB
	u = dB
	v = dB
	w = dB
	goto b
a1:
	qp = 0
	L = c
	N = uV
	O = dz
	P = qp
	Q = qp
	R = qp
	S = qp
	T = qp
	goto d
m6:
	apl = m.Env.PyObject_SetItem(m, c, Fb, dA)
	a = m.M
	Fc = apl
	goto m7
m8:
	Fd = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < Fd {
		goto ea
	}
	Fe = Fd + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = Fe
	if Fe != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
ea:
	uX = 282
	dC = m.Env.PyDict_New(m)
	a = m.M
	if dC == 0 {
		aA = c
		aB = uX
		goto g
	}
	Ff = m.G1
	apm = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[186])))
	apn = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[120])))
	apo = m.Env.PyDict_SetItem(m, dC, apm, apn)
	a = m.M
	if apo < 0 {
		goto a3
	}
	Fg = m.G1
	app = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[109])))
	apq = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[187])))
	apr = m.Env.PyDict_SetItem(m, dC, app, apq)
	a = m.M
	if apr < 0 {
		goto a3
	}
	nI = m.G1
	uY = 0
	aps = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[194])))
	apt = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[95])))
	apu = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[1])))
	apv = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[195])))
	dD = Fn9147(m, nI+904080, uY, aps, uY, apt, apu, apv)
	a = m.M
	if dD == uY {
		goto a3
	}
	apw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD)+76)) = dC
	nJ = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < nJ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = nJ + 1
	if nJ == 1073741823 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = nJ
	if nJ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
a4:
	apx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	apy = m.G16
	apz = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(apz)+uint32(_consts[196])))
	if apx != apy {
		goto m9
	}
	apA = m.Env.PyDict_SetItem(m, c, Fh, dD)
	a = m.M
	Fi = apA
na:
	if 0 <= Fi {
		goto nb
	}
	nK = 0
	L = c
	N = uX
	O = dD
	P = nK
	Q = nK
	R = nK
	S = nK
	T = nK
	goto d
a3:
	e0 = 0
	i = c
	j = b
	k = e
	l = uX
	n = dC
	o = e0
	p = e0
	q = e0
	r = e0
	s = e0
	t = e0
	u = e0
	v = e0
	w = e0
	goto b
m9:
	apB = m.Env.PyObject_SetItem(m, c, Fh, dD)
	a = m.M
	Fi = apB
	goto na
nb:
	Fj = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < Fj {
		goto eb
	}
	Fk = Fj + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = Fk
	if Fk != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
eb:
	uZ = 287
	dE = m.Env.PyDict_New(m)
	a = m.M
	if dE == 0 {
		aA = c
		aB = uZ
		goto g
	}
	Fl = m.G1
	apC = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[186])))
	apD = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[120])))
	apE = m.Env.PyDict_SetItem(m, dE, apC, apD)
	a = m.M
	if apE < 0 {
		goto a5
	}
	Fm = m.G1
	apF = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[109])))
	apG = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[187])))
	apH = m.Env.PyDict_SetItem(m, dE, apF, apG)
	a = m.M
	if apH < 0 {
		goto a5
	}
	nL = m.G1
	u0 = 0
	apI = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[197])))
	apJ = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[95])))
	apK = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[1])))
	apL = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[198])))
	dF = Fn9147(m, nL+904096, u0, apI, u0, apJ, apK, apL)
	a = m.M
	if dF == u0 {
		goto a5
	}
	apM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dF)+76)) = dE
	nM = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < nM {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = nM + 1
	if nM == 1073741823 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = nM
	if nM != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
a6:
	apN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	apO = m.G16
	apP = m.G1
	Fn = *(*int32)(unsafe.Add(a, uint32(apP)+uint32(_consts[199])))
	if apN != apO {
		goto nc
	}
	apQ = m.Env.PyDict_SetItem(m, c, Fn, dF)
	a = m.M
	Fo = apQ
nd:
	if 0 <= Fo {
		goto ne
	}
	dG = 0
	i = c
	j = b
	k = e
	l = uZ
	n = dF
	o = dG
	p = dG
	q = dG
	r = dG
	s = dG
	t = dG
	u = dG
	v = dG
	w = dG
	goto b
a5:
	qo = 0
	L = c
	N = uZ
	O = dE
	P = qo
	Q = qo
	R = qo
	S = qo
	T = qo
	goto d
nc:
	apR = m.Env.PyObject_SetItem(m, c, Fn, dF)
	a = m.M
	Fo = apR
	goto nd
ne:
	Fp = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < Fp {
		goto ec
	}
	Fq = Fp + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = Fq
	if Fq != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
ec:
	u1 = 292
	dH = m.Env.PyDict_New(m)
	a = m.M
	if dH == 0 {
		bJ = c
		bK = u1
		goto j
	}
	Fr = m.G1
	apS = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[186])))
	apT = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[120])))
	apU = m.Env.PyDict_SetItem(m, dH, apS, apT)
	a = m.M
	if apU < 0 {
		goto a7
	}
	Fs = m.G1
	apV = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[109])))
	apW = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[187])))
	apX = m.Env.PyDict_SetItem(m, dH, apV, apW)
	a = m.M
	if apX < 0 {
		goto a7
	}
	nN = m.G1
	u2 = 0
	apY = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[200])))
	apZ = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[95])))
	ap0 = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[1])))
	ap1 = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[201])))
	dI = Fn9147(m, nN+904112, u2, apY, u2, apZ, ap0, ap1)
	a = m.M
	if dI == u2 {
		goto a7
	}
	ap2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dI)+76)) = dH
	nO = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < nO {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = nO + 1
	if nO == 1073741823 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = nO
	if nO != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
a8:
	ap3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap4 = m.G16
	ap5 = m.G1
	Ft = *(*int32)(unsafe.Add(a, uint32(ap5)+uint32(_consts[202])))
	if ap3 != ap4 {
		goto nf
	}
	ap6 = m.Env.PyDict_SetItem(m, c, Ft, dI)
	a = m.M
	Fu = ap6
ng:
	if 0 <= Fu {
		goto nh
	}
	nP = 0
	L = c
	N = u1
	O = dI
	P = nP
	Q = nP
	R = nP
	S = nP
	T = nP
	goto d
ed:
	adE = 0
	aea = adB
	aeb = adC
	aec = adE
	aed = adE
	aee = adD
	goto lq
j:
	adB = bJ
	adC = bK
	adD = 0
	goto ed
a7:
	eZ = 0
	i = c
	j = b
	k = e
	l = u1
	n = dH
	o = eZ
	p = eZ
	q = eZ
	r = eZ
	s = eZ
	t = eZ
	u = eZ
	v = eZ
	w = eZ
	goto b
nf:
	ap7 = m.Env.PyObject_SetItem(m, c, Ft, dI)
	a = m.M
	Fu = ap7
	goto ng
nh:
	Fv = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < Fv {
		goto ee
	}
	Fw = Fv + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = Fw
	if Fw != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
ee:
	u3 = 297
	fC = m.Env.PyDict_New(m)
	a = m.M
	if fC == 0 {
		bJ = c
		bK = u3
		goto j
	}
	Fx = m.G1
	ap8 = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[109])))
	ap9 = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[110])))
	aqa = m.Env.PyDict_SetItem(m, fC, ap8, ap9)
	a = m.M
	if aqa < 0 {
		goto ef
	}
	nQ = m.G1
	u4 = 0
	aqb = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[203])))
	aqc = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[95])))
	aqd = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[1])))
	aqe = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[204])))
	dJ = Fn9147(m, nQ+904128, u4, aqb, u4, aqc, aqd, aqe)
	a = m.M
	if dJ == u4 {
		goto ef
	}
	aqf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ)+76)) = fC
	nR = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < nR {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = nR + 1
	if nR == 1073741823 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = nR
	if nR != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
a9:
	aqg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aqh = m.G16
	aqi = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(aqi)+uint32(_consts[113])))
	if aqg != aqh {
		goto ni
	}
	aqj = m.Env.PyDict_SetItem(m, c, Fy, dJ)
	a = m.M
	Fz = aqj
nj:
	if 0 <= Fz {
		goto nk
	}
	dK = 0
	i = c
	j = b
	k = e
	l = u3
	n = dJ
	o = dK
	p = dK
	q = dK
	r = dK
	s = dK
	t = dK
	u = dK
	v = dK
	w = dK
	goto b
ef:
	qn = 0
	L = c
	N = u3
	O = fC
	P = qn
	Q = qn
	R = qn
	S = qn
	T = qn
	goto d
ni:
	aqk = m.Env.PyObject_SetItem(m, c, Fy, dJ)
	a = m.M
	Fz = aqk
	goto nj
nk:
	FA = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < FA {
		goto eg
	}
	FB = FA + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = FB
	if FB != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
eg:
	u5 = 300
	fD = m.Env.PyDict_New(m)
	a = m.M
	if fD == 0 {
		bJ = c
		bK = u5
		goto j
	}
	FC = m.G1
	aql = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[109])))
	aqm = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[110])))
	aqn = m.Env.PyDict_SetItem(m, fD, aql, aqm)
	a = m.M
	if aqn < 0 {
		goto eh
	}
	nS = m.G1
	u6 = 0
	aqo = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[205])))
	aqp = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[95])))
	aqq = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[1])))
	aqr = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[206])))
	dL = Fn9147(m, nS+904144, u6, aqo, u6, aqp, aqq, aqr)
	a = m.M
	if dL == u6 {
		goto eh
	}
	aqs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+76)) = fD
	nT = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < nT {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = nT + 1
	if nT == 1073741823 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = nT
	if nT != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
ba:
	aqt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aqu = m.G16
	aqv = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(aqv)+uint32(_consts[207])))
	if aqt != aqu {
		goto nl
	}
	aqw = m.Env.PyDict_SetItem(m, c, FD, dL)
	a = m.M
	FE = aqw
nm:
	if 0 <= FE {
		goto nn
	}
	nU = 0
	L = c
	N = u5
	O = dL
	P = nU
	Q = nU
	R = nU
	S = nU
	T = nU
	goto d
eh:
	eY = 0
	i = c
	j = b
	k = e
	l = u5
	n = fD
	o = eY
	p = eY
	q = eY
	r = eY
	s = eY
	t = eY
	u = eY
	v = eY
	w = eY
	goto b
nl:
	aqx = m.Env.PyObject_SetItem(m, c, FD, dL)
	a = m.M
	FE = aqx
	goto nm
nn:
	FF = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < FF {
		goto ei
	}
	FG = FF + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = FG
	if FG != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
ei:
	nV = 303
	bL = m.Env.PyDict_New(m)
	a = m.M
	if bL == 0 {
		bJ = c
		bK = nV
		goto j
	}
	aqy = m.G1
	aqz = *(*int32)(unsafe.Add(a, uint32(aqy)+uint32(_consts[143])))
	aqA = m.G5
	aqB = m.Env.PyDict_SetItem(m, bL, aqz, aqA)
	a = m.M
	if aqB < 0 {
		goto N
	}
	aqC = m.G1
	aqD = *(*int32)(unsafe.Add(a, uint32(aqC)+uint32(_consts[146])))
	aqE = m.G5
	aqF = m.Env.PyDict_SetItem(m, bL, aqD, aqE)
	a = m.M
	if aqF < 0 {
		goto N
	}
	aqG = m.G1
	aqH = *(*int32)(unsafe.Add(a, uint32(aqG)+uint32(_consts[155])))
	aqI = m.G5
	aqJ = m.Env.PyDict_SetItem(m, bL, aqH, aqI)
	a = m.M
	if aqJ < 0 {
		goto N
	}
	aqK = m.G1
	aqL = *(*int32)(unsafe.Add(a, uint32(aqK)+uint32(_consts[158])))
	aqM = m.G5
	aqN = m.Env.PyDict_SetItem(m, bL, aqL, aqM)
	a = m.M
	if aqN < 0 {
		goto N
	}
	aqO = m.G1
	aqP = *(*int32)(unsafe.Add(a, uint32(aqO)+uint32(_consts[161])))
	aqQ = m.G5
	aqR = m.Env.PyDict_SetItem(m, bL, aqP, aqQ)
	a = m.M
	if aqR < 0 {
		goto N
	}
	aqS = m.G1
	aqT = *(*int32)(unsafe.Add(a, uint32(aqS)+uint32(_consts[168])))
	aqU = m.G5
	aqV = m.Env.PyDict_SetItem(m, bL, aqT, aqU)
	a = m.M
	if aqV < 0 {
		goto N
	}
	aS = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if aS == 0 {
		goto N
	}
	FH = m.G1
	aqW = *(*int32)(unsafe.Add(a, uint32(FH)+uint32(_consts[140])))
	aqX = *(*int32)(unsafe.Add(a, uint32(FH)+uint32(_consts[137])))
	aqY = m.Env.PyDict_SetItem(m, aS, aqW, aqX)
	a = m.M
	if aqY < 0 {
		goto z
	}
	FI = m.G1
	aqZ = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[143])))
	aq0 = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[104])))
	aq1 = m.Env.PyDict_SetItem(m, aS, aqZ, aq0)
	a = m.M
	if aq1 < 0 {
		goto z
	}
	FJ = m.G1
	aq2 = *(*int32)(unsafe.Add(a, uint32(FJ)+uint32(_consts[146])))
	aq3 = *(*int32)(unsafe.Add(a, uint32(FJ)+uint32(_consts[104])))
	aq4 = m.Env.PyDict_SetItem(m, aS, aq2, aq3)
	a = m.M
	if aq4 < 0 {
		goto z
	}
	FK = m.G1
	aq5 = *(*int32)(unsafe.Add(a, uint32(FK)+uint32(_consts[149])))
	aq6 = *(*int32)(unsafe.Add(a, uint32(FK)+uint32(_consts[137])))
	aq7 = m.Env.PyDict_SetItem(m, aS, aq5, aq6)
	a = m.M
	if aq7 < 0 {
		goto z
	}
	FL = m.G1
	aq8 = *(*int32)(unsafe.Add(a, uint32(FL)+uint32(_consts[155])))
	aq9 = *(*int32)(unsafe.Add(a, uint32(FL)+uint32(_consts[98])))
	ara = m.Env.PyDict_SetItem(m, aS, aq8, aq9)
	a = m.M
	if ara < 0 {
		goto z
	}
	FM = m.G1
	arb = *(*int32)(unsafe.Add(a, uint32(FM)+uint32(_consts[158])))
	arc = *(*int32)(unsafe.Add(a, uint32(FM)+uint32(_consts[104])))
	ard = m.Env.PyDict_SetItem(m, aS, arb, arc)
	a = m.M
	if ard < 0 {
		goto z
	}
	FN = m.G1
	are = *(*int32)(unsafe.Add(a, uint32(FN)+uint32(_consts[161])))
	arf = *(*int32)(unsafe.Add(a, uint32(FN)+uint32(_consts[104])))
	arg = m.Env.PyDict_SetItem(m, aS, are, arf)
	a = m.M
	if arg < 0 {
		goto z
	}
	FO = m.G1
	arh = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[168])))
	ari = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[104])))
	arj = m.Env.PyDict_SetItem(m, aS, arh, ari)
	a = m.M
	if arj < 0 {
		goto z
	}
	FP = m.G1
	ark = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[109])))
	arl = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[49])))
	arm = m.Env.PyDict_SetItem(m, aS, ark, arl)
	a = m.M
	if arm < 0 {
		goto z
	}
	nW = m.G1
	arn = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[208])))
	FQ = 0
	aro = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[95])))
	arp = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[1])))
	arq = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[209])))
	dM = Fn9147(m, nW+904160, 2, arn, FQ, aro, arp, arq)
	a = m.M
	if dM == FQ {
		goto z
	}
	arr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dM)+68)) = bL
	FR = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < FR {
		goto no
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = FR + 1
no:
	*(*int32)(unsafe.Add(a, uint32(dM)+76)) = aS
	FS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < FS {
		goto np
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = FS + 1
np:
	FT = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < FT {
		goto ej
	}
	FU = FT + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = FU
	if FU != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ej:
	FV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < FV {
		goto ek
	}
	FW = FV + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = FW
	if FW != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ek:
	hr = Fn9150(m, dM)
	a = m.M
	if hr == 0 {
		ty = nV
		tz = dM
		goto ab
	}
	FX = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < FX {
		goto el
	}
	FY = FX + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = FY
	if FY != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
el:
	ars = *(*int32)(unsafe.Add(a, uint32(c)+4))
	art = m.G16
	aru = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(aru)+uint32(_consts[210])))
	if ars != art {
		goto nq
	}
	arv = m.Env.PyDict_SetItem(m, c, FZ, hr)
	a = m.M
	F0 = arv
nr:
	if 0 <= F0 {
		goto ns
	}
	dN = 0
	i = c
	j = b
	k = e
	l = nV
	n = hr
	o = dN
	p = dN
	q = dN
	r = dN
	s = dN
	t = dN
	u = dN
	v = dN
	w = dN
	goto b
N:
	qm = 0
	L = c
	N = nV
	O = bL
	P = qm
	Q = qm
	R = qm
	S = qm
	T = qm
	goto d
z:
	gD = 0
	i = c
	j = b
	k = e
	l = nV
	n = aS
	o = gD
	p = gD
	q = bL
	r = gD
	s = gD
	t = gD
	u = gD
	v = gD
	w = gD
	goto b
ab:
	x3 = 0
	ad3 = c
	ad4 = ty
	ad5 = tz
	ad6 = x3
	ad7 = x3
	ad8 = x3
	goto cH
nq:
	arw = m.Env.PyObject_SetItem(m, c, FZ, hr)
	a = m.M
	F0 = arw
	goto nr
ns:
	F1 = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < F1 {
		goto em
	}
	F2 = F1 + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = F2
	if F2 != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
em:
	rE = 344
	cB = m.Env.PyDict_New(m)
	a = m.M
	if cB == 0 {
		bJ = c
		bK = rE
		goto j
	}
	F3 = m.G1
	arx = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[131])))
	ary = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[120])))
	arz = m.Env.PyDict_SetItem(m, cB, arx, ary)
	a = m.M
	if arz < 0 {
		goto ac
	}
	F4 = m.G1
	arA = *(*int32)(unsafe.Add(a, uint32(F4)+uint32(_consts[211])))
	arB = *(*int32)(unsafe.Add(a, uint32(F4)+uint32(_consts[212])))
	arC = m.Env.PyDict_SetItem(m, cB, arA, arB)
	a = m.M
	if arC < 0 {
		goto ac
	}
	F5 = m.G1
	arD = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[109])))
	arE = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[213])))
	arF = m.Env.PyDict_SetItem(m, cB, arD, arE)
	a = m.M
	if arF < 0 {
		goto ac
	}
	nX = m.G1
	arG = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[214])))
	F6 = 0
	arH = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[95])))
	arI = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[1])))
	arJ = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[215])))
	fE = Fn9147(m, nX+904176, 2, arG, F6, arH, arI, arJ)
	a = m.M
	if fE == F6 {
		goto ac
	}
	arK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fE)+76)) = cB
	nY = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < nY {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = nY + 1
	if nY == 1073741823 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = nY
	if nY != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bb:
	hs = Fn9150(m, fE)
	a = m.M
	if hs == 0 {
		ty = rE
		tz = fE
		goto ab
	}
	F7 = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < F7 {
		goto en
	}
	F8 = F7 + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = F8
	if F8 != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
en:
	arL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	arM = m.G16
	arN = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(arN)+uint32(_consts[216])))
	if arL != arM {
		goto nt
	}
	arO = m.Env.PyDict_SetItem(m, c, F9, hs)
	a = m.M
	Ga = arO
nu:
	if 0 <= Ga {
		goto nv
	}
	dO = 0
	i = c
	j = b
	k = e
	l = rE
	n = hs
	o = dO
	p = dO
	q = dO
	r = dO
	s = dO
	t = dO
	u = dO
	v = dO
	w = dO
	goto b
ac:
	eX = 0
	i = c
	j = b
	k = e
	l = rE
	n = cB
	o = eX
	p = eX
	q = eX
	r = eX
	s = eX
	t = eX
	u = eX
	v = eX
	w = eX
	goto b
nt:
	arP = m.Env.PyObject_SetItem(m, c, F9, hs)
	a = m.M
	Ga = arP
	goto nu
nv:
	Gb = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < Gb {
		goto eo
	}
	Gc = Gb + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = Gc
	if Gc != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
eo:
	rF = 354
	cC = m.Env.PyDict_New(m)
	a = m.M
	if cC == 0 {
		bJ = c
		bK = rF
		goto j
	}
	Gd = m.G1
	arQ = *(*int32)(unsafe.Add(a, uint32(Gd)+uint32(_consts[119])))
	arR = *(*int32)(unsafe.Add(a, uint32(Gd)+uint32(_consts[217])))
	arS = m.Env.PyDict_SetItem(m, cC, arQ, arR)
	a = m.M
	if arS < 0 {
		goto ad
	}
	Ge = m.G1
	arT = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[121])))
	arU = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[60])))
	arV = m.Env.PyDict_SetItem(m, cC, arT, arU)
	a = m.M
	if arV < 0 {
		goto ad
	}
	Gf = m.G1
	arW = *(*int32)(unsafe.Add(a, uint32(Gf)+uint32(_consts[109])))
	arX = *(*int32)(unsafe.Add(a, uint32(Gf)+uint32(_consts[122])))
	arY = m.Env.PyDict_SetItem(m, cC, arW, arX)
	a = m.M
	if arY < 0 {
		goto ad
	}
	nZ = m.G1
	arZ = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[218])))
	Gg = 0
	ar0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[95])))
	ar1 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[1])))
	ar2 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[219])))
	fF = Fn9147(m, nZ+904192, 2, arZ, Gg, ar0, ar1, ar2)
	a = m.M
	if fF == Gg {
		goto ad
	}
	ar3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fF)+76)) = cC
	n0 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < n0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = n0 + 1
	if n0 == 1073741823 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = n0
	if n0 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
bc:
	ht = Fn9150(m, fF)
	a = m.M
	if ht == 0 {
		ty = rF
		tz = fF
		goto ab
	}
	Gh = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < Gh {
		goto ep
	}
	Gi = Gh + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = Gi
	if Gi != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
ep:
	ar4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar5 = m.G16
	ar6 = m.G1
	Gj = *(*int32)(unsafe.Add(a, uint32(ar6)+uint32(_consts[125])))
	if ar4 != ar5 {
		goto nw
	}
	ar7 = m.Env.PyDict_SetItem(m, c, Gj, ht)
	a = m.M
	Gk = ar7
nx:
	if 0 <= Gk {
		goto ny
	}
	dP = 0
	i = c
	j = b
	k = e
	l = rF
	n = ht
	o = dP
	p = dP
	q = dP
	r = dP
	s = dP
	t = dP
	u = dP
	v = dP
	w = dP
	goto b
ad:
	eW = 0
	i = c
	j = b
	k = e
	l = rF
	n = cC
	o = eW
	p = eW
	q = eW
	r = eW
	s = eW
	t = eW
	u = eW
	v = eW
	w = eW
	goto b
nw:
	ar8 = m.Env.PyObject_SetItem(m, c, Gj, ht)
	a = m.M
	Gk = ar8
	goto nx
ny:
	Gl = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < Gl {
		goto eq
	}
	Gm = Gl + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = Gm
	if Gm != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
eq:
	n1 = 376
	cn = m.Env.PyDict_New(m)
	a = m.M
	if cn == 0 {
		bJ = c
		bK = n1
		goto j
	}
	Gn = m.G1
	ar9 = *(*int32)(unsafe.Add(a, uint32(Gn)+uint32(_consts[41])))
	asa = *(*int32)(unsafe.Add(a, uint32(Gn)+uint32(_consts[122])))
	asb = m.Env.PyDict_SetItem(m, cn, ar9, asa)
	a = m.M
	if !(0 <= asb) {
		dQ = 0
		i = c
		j = b
		k = e
		l = n1
		n = cn
		o = dQ
		p = dQ
		q = dQ
		r = dQ
		s = dQ
		t = dQ
		u = dQ
		v = dQ
		w = dQ
		goto b
	}
	Go = m.G1
	asc = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[121])))
	asd = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[220])))
	ase = m.Env.PyDict_SetItem(m, cn, asc, asd)
	a = m.M
	if ase < 0 {
		goto bd
	}
	Gp = m.G1
	asf = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[109])))
	asg = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[63])))
	ash = m.Env.PyDict_SetItem(m, cn, asf, asg)
	a = m.M
	if ash < 0 {
		goto bd
	}
	n2 = m.G1
	asi = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[221])))
	Gq = 0
	asj = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[95])))
	ask = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[1])))
	asl = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[222])))
	fG = Fn9147(m, n2+904208, 2, asi, Gq, asj, ask, asl)
	a = m.M
	if fG == Gq {
		goto bd
	}
	asm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fG)+76)) = cn
	n3 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < n3 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = n3 + 1
	if n3 == 1073741823 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = n3
	if n3 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
be:
	hu = Fn9150(m, fG)
	a = m.M
	if hu == 0 {
		ty = n1
		tz = fG
		goto ab
	}
	Gr = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < Gr {
		goto er
	}
	Gs = Gr + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = Gs
	if Gs != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
er:
	asn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aso = m.G16
	asp = m.G1
	Gt = *(*int32)(unsafe.Add(a, uint32(asp)+uint32(_consts[223])))
	if asn != aso {
		goto nz
	}
	asq = m.Env.PyDict_SetItem(m, c, Gt, hu)
	a = m.M
	Gu = asq
nA:
	if 0 <= Gu {
		goto nB
	}
	dR = 0
	i = c
	j = b
	k = e
	l = n1
	n = hu
	o = dR
	p = dR
	q = dR
	r = dR
	s = dR
	t = dR
	u = dR
	v = dR
	w = dR
	goto b
bd:
	eV = 0
	i = c
	j = b
	k = e
	l = n1
	n = cn
	o = eV
	p = eV
	q = eV
	r = eV
	s = eV
	t = eV
	u = eV
	v = eV
	w = eV
	goto b
nz:
	asr = m.Env.PyObject_SetItem(m, c, Gt, hu)
	a = m.M
	Gu = asr
	goto nA
nB:
	Gv = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < Gv {
		goto es
	}
	Gw = Gv + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = Gw
	if Gw != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
es:
	hv = 385
	ass = m.G1
	ast = *(*int32)(unsafe.Add(a, uint32(ass)+uint32(_consts[40])))
	dS = Fn9144(m, ast)
	a = m.M
	if dS == 0 {
		cq = c
		cr = hv
		goto u
	}
	asu = m.G1
	asv = *(*int32)(unsafe.Add(a, uint32(asu)+uint32(_consts[41])))
	fH = Fn9144(m, asv)
	a = m.M
	if fH != 0 {
		goto nC
	}
	MX = c
	MY = hv
	MZ = dS
	M0 = 0
nD:
	rW = 0
	L = MX
	N = MY
	O = MZ
	P = M0
	Q = rW
	R = rW
	S = rW
	T = rW
	goto d
et:
	adA = 0
	L = adu
	N = adv
	O = adA
	P = adw
	Q = adx
	R = ady
	S = adz
	T = adA
	goto d
S:
	x2 = 0
	adu = qj
	adv = qk
	adw = ql
	adx = x2
	ady = x2
	adz = x2
	goto et
u:
	qj = cq
	qk = cr
	ql = 0
	goto S
eu:
	adt = 0
	L = c
	N = hv
	O = dS
	P = adr
	Q = ads
	R = adt
	S = fI
	T = adt
	goto d
ev:
	adq = 0
	adr = adq
	ads = adq
	goto eu
bf:
	eU = 0
	i = d
	j = b
	k = e
	l = 388
	n = dV
	o = eU
	p = eU
	q = eU
	r = eU
	s = eU
	t = eU
	u = eU
	v = eU
	w = eU
	goto b
bg:
	eT = 0
	i = d
	j = b
	k = e
	l = u9
	n = dX
	o = eT
	p = eT
	q = eT
	r = eT
	s = eT
	t = eT
	u = eT
	v = eT
	w = eT
	goto b
ew:
	qi = 0
	L = d
	N = rH
	O = fK
	P = qi
	Q = qi
	R = qi
	S = qi
	T = qi
	goto d
ex:
	eS = 0
	i = d
	j = b
	k = e
	l = rI
	n = fL
	o = eS
	p = eS
	q = eS
	r = eS
	s = eS
	t = eS
	u = eS
	v = eS
	w = eS
	goto b
ey:
	eR = 0
	i = d
	j = b
	k = e
	l = rJ
	n = eR
	o = fM
	p = eR
	q = eR
	r = eR
	s = eR
	t = eR
	u = eR
	v = eR
	w = eR
	goto b
ez:
	l9 = 0
	y = d
	z = ve
	A = l9
	B = l9
	C = fN
	D = l9
	E = l9
	F = l9
	G = l9
	goto c
eA:
	qh = 0
	L = d
	N = rK
	O = fO
	P = qh
	Q = qh
	R = qh
	S = qh
	T = qh
	goto d
eB:
	eQ = 0
	i = d
	j = b
	k = e
	l = vh
	n = fP
	o = eQ
	p = eQ
	q = eQ
	r = eQ
	s = eQ
	t = eQ
	u = eQ
	v = eQ
	w = eQ
	goto b
eC:
	eP = 0
	i = d
	j = b
	k = e
	l = vj
	n = eP
	o = fQ
	p = eP
	q = eP
	r = eP
	s = eP
	t = eP
	u = eP
	v = eP
	w = eP
	goto b
bh:
	x1 = 0
	aef = xY
	aeg = xZ
	aeh = x1
	aei = x1
	aej = x1
	aek = x0
	goto lr
q:
	xY = d
	xZ = ck
	x0 = 0
	goto bh
eD:
	eO = 0
	i = d
	j = b
	k = e
	l = vl
	n = fR
	o = eO
	p = eO
	q = eO
	r = eO
	s = eO
	t = eO
	u = eO
	v = eO
	w = eO
	goto b
eE:
	eN = 0
	i = d
	j = b
	k = e
	l = vn
	n = eN
	o = fS
	p = eN
	q = eN
	r = eN
	s = eN
	t = eN
	u = eN
	v = eN
	w = eN
	goto b
eF:
	eM = 0
	i = d
	j = b
	k = e
	l = vp
	n = fT
	o = eM
	p = eM
	q = eM
	r = eM
	s = eM
	t = eM
	u = eM
	v = eM
	w = eM
	goto b
bi:
	eL = 0
	i = d
	j = b
	k = e
	l = vr
	n = eL
	o = ec
	p = eL
	q = eL
	r = eL
	s = eL
	t = eL
	u = eL
	v = eL
	w = eL
	goto b
bj:
	eK = 0
	i = d
	j = b
	k = e
	l = vt
	n = ef
	o = eK
	p = eK
	q = eK
	r = eK
	s = eK
	t = eK
	u = eK
	v = eK
	w = eK
	goto b
eG:
	eJ = 0
	i = d
	j = b
	k = e
	l = vv
	n = eJ
	o = fU
	p = eJ
	q = eJ
	r = eJ
	s = eJ
	t = eJ
	u = eJ
	v = eJ
	w = eJ
	goto b
eH:
	eI = 0
	i = d
	j = b
	k = e
	l = vx
	n = fV
	o = eI
	p = eI
	q = eI
	r = eI
	s = eI
	t = eI
	u = eI
	v = eI
	w = eI
	goto b
eI:
	y = d
	z = adl
	A = bM
	B = adm
	C = hI
	D = adn
	E = ado
	F = adp
	G = 0
	goto c
I:
	tx = 0
	adl = 485
	adm = tx
	adn = tx
	ado = tx
	adp = tx
	goto eI
v:
	xX = 0
	adl = 485
	adm = xX
	adn = xX
	ado = xX
	adp = aH
	goto eI
T:
	bT = qf
	bU = qg
	bV = 0
	goto m
eJ:
	qe = 0
	i = d
	j = b
	k = e
	l = adh
	n = bN
	o = qe
	p = qe
	q = qe
	r = hK
	s = qe
	t = adi
	u = adj
	v = adk
	w = qe
	goto b
J:
	xW = 0
	adh = 500
	adi = xW
	adj = xW
	adk = xW
	goto eJ
w:
	adg = 0
	adh = 500
	adi = adg
	adj = adg
	adk = aI
	goto eJ
B:
	qj = d
	qk = oC
	ql = aT
	goto S
x:
	qd = 0
	y = d
	z = oC
	A = qd
	B = aT
	C = aJ
	D = qd
	E = qd
	F = qd
	G = qd
	goto c
bk:
	xV = 0
	L = xQ
	N = xR
	O = xS
	P = xT
	Q = xV
	R = xV
	S = xU
	T = xV
	goto d
ae:
	adf = 0
	xQ = d
	xR = tv
	xS = tw
	xT = adf
	xU = adf
	goto bk
af:
	l8 = 0
	y = d
	z = rL
	A = l8
	B = l8
	C = cD
	D = l8
	E = l8
	F = l8
	G = l8
	goto c
ag:
	l7 = 0
	y = d
	z = rM
	A = l7
	B = l7
	C = cE
	D = l7
	E = l7
	F = l7
	G = l7
	goto c
ah:
	l6 = 0
	y = d
	z = rN
	A = l6
	B = l6
	C = cF
	D = l6
	E = l6
	F = l6
	G = l6
	goto c
eK:
	ade = 0
	L = d
	N = hQ
	O = ade
	P = eo
	Q = adc
	R = add
	S = ade
	T = f2
	goto d
eL:
	adb = 0
	adc = adb
	add = adb
	goto eK
eM:
	f = b
	g = 1
	h = 606
	goto a
eN:
	ada = 0
	qA = b
	qB = e
	qC = 606
	qD = ac4
	qE = ep
	qF = ac5
	qG = ac6
	qH = ac7
	qI = ac8
	qJ = ac9
	qK = hU
	qL = ada
	qM = ada
	goto cv
eO:
	qc = 0
	ac4 = qc
	ac5 = qc
	ac6 = qc
	ac7 = qc
	ac8 = ac3
	ac9 = qc
	goto eN
eP:
	l5 = 0
	i = ac2
	j = b
	k = e
	l = acX
	n = l5
	o = l5
	p = l5
	q = l5
	r = acY
	s = l5
	t = acZ
	u = ac0
	v = ac1
	w = l5
	goto b
C:
	tu = 0
	j4 = b
	j5 = e
	j6 = eF
	j7 = eG
	j8 = tu
	j9 = tu
	ka = eH
	kb = tu
	kc = tu
	goto aa
eQ:
	xQ = acS
	xR = acT
	xS = acU
	xT = acW
	xU = acV
	goto bk
k:
	tt = 0
	y = bE
	z = bF
	A = bG
	B = bH
	C = bI
	D = tt
	E = tt
	F = tt
	G = tt
	goto c
eR:
	bE = acN
	bF = acO
	bG = acP
	bH = acR
	bI = acQ
	goto k
ai:
	xP = 0
	y = tn
	z = to
	A = tp
	B = tq
	C = tr
	D = xP
	E = xP
	F = ts
	G = xP
	goto c
eS:
	tn = acI
	to = acJ
	tp = acK
	tq = 0
	tr = acL
	ts = acM
	goto ai
r:
	tm = 0
	j4 = b
	j5 = e
	j6 = ch
	j7 = ci
	j8 = cj
	j9 = tm
	ka = tm
	kb = tm
	kc = tm
	goto aa
i:
	ch = aQ
	ci = aR
	cj = 0
	goto r
aj:
	qb = 0
	y = ti
	z = tj
	A = qb
	B = tk
	C = tl
	D = qb
	E = qb
	F = qb
	G = qb
	goto c
eT:
	ti = acF
	tj = acG
	tk = 0
	tl = acH
	goto aj
eU:
	bE = acB
	bF = acC
	bG = acD
	bH = 0
	bI = acE
	goto k
f:
	th = 0
	y = ab
	z = ac
	A = ad
	B = ae
	C = af
	D = th
	E = th
	F = th
	G = th
	goto c
U:
	ab = p6
	ac = p7
	ad = p8
	ae = qa
	af = p9
	goto f
bl:
	an = b
	ao = e
	ap = xI
	aq = xJ
	ar = xK
	as = xL
	at = 0
	au = xM
	av = xN
	aw = xO
	goto h
ak:
	tg = 0
	an = b
	ao = e
	ap = te
	aq = p5
	ar = p5
	as = tg
	at = tg
	au = tf
	av = tg
	aw = tg
	goto h
al:
	td = 0
	j4 = b
	j5 = e
	j6 = ta
	j7 = tb
	j8 = td
	j9 = td
	ka = tc
	kb = td
	kc = td
	goto aa
bm:
	xH = 0
	gJ = xA
	gK = xB
	gL = xC
	gM = xH
	gN = xD
	gO = xE
	gP = xF
	gQ = xG
	gR = xH
	gS = xH
	goto H
eV:
	acA = 0
	xA = acv
	xB = acw
	xC = acA
	xD = acx
	xE = acy
	xF = acA
	xG = acz
	goto bm
K:
	s9 = 0
	an = b
	ao = e
	ap = gz
	aq = s9
	ar = gA
	as = s9
	at = s9
	au = gB
	av = s9
	aw = gC
	goto h
am:
	gz = s7
	gA = p4
	gB = p4
	gC = s8
	goto K
an:
	xz = 0
	acX = s6
	acY = p3
	acZ = xz
	ac0 = xz
	ac1 = xz
	ac2 = p3
	goto eP
eW:
	acu = 0
	y = acn
	z = aco
	A = acp
	B = acq
	C = acr
	D = acs
	E = acu
	F = acu
	G = act
	goto c
l:
	acn = by
	aco = bz
	acp = bA
	acq = bB
	acr = bC
	acs = 0
	act = bD
	goto eW
ao:
	p2 = 0
	L = p1
	N = s5
	O = p1
	P = p2
	Q = p2
	R = p2
	S = p2
	T = p2
	goto d
P:
	ab = l1
	ac = l2
	ad = l3
	ae = 0
	af = l4
	goto f
eX:
	xy = 0
	mj = b
	mk = e
	ml = acg
	mm = ach
	mn = aci
	mo = acj
	mp = ack
	mq = xy
	mr = xy
	ms = acl
	mt = xy
	mu = acm
	goto Y
D:
	p0 = 0
	y = eB
	z = eC
	A = p0
	B = eD
	C = eE
	D = p0
	E = p0
	F = p0
	G = p0
	goto c
bn:
	xx = 0
	jT = xq
	jU = xr
	jV = xs
	jW = xx
	jX = xt
	jY = xu
	jZ = xv
	j0 = xw
	j1 = xx
	j2 = xx
	goto L
eY:
	acf = 0
	xq = aca
	xr = acb
	xs = acf
	xt = acc
	xu = acd
	xv = acf
	xw = ace
	goto bn
bo:
	xp = 0
	y = xj
	z = xk
	A = xp
	B = xl
	C = xm
	D = xn
	E = xp
	F = xp
	G = xo
	goto c
ap:
	ab9 = 0
	xj = s1
	xk = s2
	xl = s3
	xm = s4
	xn = ab9
	xo = ab9
	goto bo
O:
	xi = 0
	L = jJ
	N = jK
	O = jL
	P = jM
	Q = xi
	R = xi
	S = xi
	T = jN
	goto d
eZ:
	jI = 0
	i = ax
	j = b
	k = e
	l = r5
	n = f5
	o = jI
	p = jI
	q = ai
	r = aE
	s = jI
	t = jI
	u = jI
	v = jI
	w = jI
	goto b
e0:
	xh = 0
	L = ab4
	N = ab5
	O = ab6
	P = ab7
	Q = ab8
	R = xh
	S = xh
	T = xh
	goto d
Q:
	ab4 = lW
	ab5 = lX
	ab6 = lY
	ab7 = lZ
	ab8 = 0
	goto e0
e1:
	pZ = 0
	fb = abZ
	fc = ab0
	fd = ab1
	fe = ab2
	ff = pZ
	fg = ab3
	fh = pZ
	fi = pZ
	fj = pZ
	fk = pZ
	goto F
bp:
	xg = 0
	gJ = w9
	gK = xa
	gL = xb
	gM = xc
	gN = xd
	gO = xe
	gP = xg
	gQ = xg
	gR = xg
	gS = xf
	goto H
e2:
	abY = 0
	w9 = abT
	xa = abU
	xb = abY
	xc = abV
	xd = abW
	xe = abX
	xf = abY
	goto bp
e3:
	jH = 0
	i = aF
	j = b
	k = e
	l = sb
	n = jH
	o = f6
	p = jH
	q = ay
	r = jH
	s = aj
	t = jH
	u = jH
	v = jH
	w = jH
	goto b
bq:
	eB = w6
	eC = w7
	eD = 0
	eE = w8
	goto D
e4:
	s0 = 0
	y = abO
	z = abP
	A = s0
	B = abQ
	C = abR
	D = s0
	E = s0
	F = s0
	G = abS
	goto c
e5:
	jG = 0
	i = ak
	j = b
	k = e
	l = sh
	n = f7
	o = jG
	p = jG
	q = jG
	r = az
	s = aG
	t = jG
	u = jG
	v = jG
	w = jG
	goto b
e:
	abN = 0
	an = b
	ao = e
	ap = U
	aq = V
	ar = W
	as = abN
	at = abN
	au = X
	av = Y
	aw = Z
	goto h
nE:
	aCF = m.G1
	aRS = *(*int64)(unsafe.Add(a, uint32(aCF)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aRS
	lh = Fn9145(m, b+48, 2)
	a = m.M
	if lh != 0 {
		goto nF
	}
	h7 = 0
	i = aY
	j = b
	k = e
	l = rV
	n = h7
	o = h6
	p = h7
	q = bd
	r = bY
	s = h7
	t = h7
	u = h7
	v = h7
	w = h7
	goto b
nC:
	asw = m.G1
	Gx = *(*int32)(unsafe.Add(a, uint32(asw)+uint32(_consts[225])))
	asx = *(*int32)(unsafe.Add(a, uint32(fH)+4))
	Gy = *(*int32)(unsafe.Add(a, uint32(asx)+72))
	if Gy == 0 {
		goto nG
	}
	asy = m.T0[Gy].(func(*base.Module, int32, int32) int32)(m, fH, Gx)
	a = m.M
	fI = asy
nH:
	if fI != 0 {
		goto nI
	}
	rG = 0
	L = c
	N = hv
	O = dS
	P = rG
	Q = rG
	R = rG
	S = rG
	T = fH
	goto d
nG:
	asz = m.Env.PyObject_GetAttr(m, fH, Gx)
	a = m.M
	fI = asz
	goto nH
nI:
	Gz = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < Gz {
		goto e6
	}
	GA = Gz + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = GA
	if GA != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
e6:
	asA = m.G1
	asB = *(*int32)(unsafe.Add(a, uint32(asA)+uint32(_consts[41])))
	fJ = Fn9144(m, asB)
	a = m.M
	if fJ == 0 {
		goto ev
	}
	asC = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(asC)+uint32(_consts[226])))
	asD = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	GC = *(*int32)(unsafe.Add(a, uint32(asD)+72))
	if GC == 0 {
		goto nJ
	}
	asE = m.T0[GC].(func(*base.Module, int32, int32) int32)(m, fJ, GB)
	a = m.M
	kR = asE
nK:
	if kR != 0 {
		goto nL
	}
	adr = 0
	ads = fJ
	goto eu
nJ:
	asF = m.Env.PyObject_GetAttr(m, fJ, GB)
	a = m.M
	kR = asF
	goto nK
nL:
	GD = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < GD {
		goto e7
	}
	GE = GD + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = GE
	if GE != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
e7:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	kS = Fn9148(m, kR, b+52, -2147483648)
	a = m.M
	GF = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < GF {
		goto e8
	}
	GG = GF + -1
	*(*int32)(unsafe.Add(a, uint32(kR))) = GG
	if GG != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, kR)
	a = m.M
e8:
	if kS == 0 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kS
	GH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GH
	asG = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(asG)+uint32(_consts[227])))
	if hw != 0 {
		goto nM
	}
	GQ = fI
	GR = kS
nN:
	GS = 0
	L = c
	N = hv
	O = dS
	P = GH
	Q = GS
	R = GS
	S = GQ
	T = GR
	goto d
nO:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n4
	hx = Fn9148(m, dS, b+52, -2147483647)
	a = m.M
	GT = *(*int32)(unsafe.Add(a, uint32(n4)))
	if 1073741823 < GT {
		goto e9
	}
	GU = GT + -1
	*(*int32)(unsafe.Add(a, uint32(n4))) = GU
	if GU != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, n4)
	a = m.M
e9:
	GV = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < GV {
		goto fa
	}
	GW = GV + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = GW
	if GW != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
fa:
	if hx == 0 {
		bJ = c
		bK = hv
		goto j
	}
	asH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	asI = m.G16
	asJ = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(asJ)+uint32(_consts[228])))
	if asH != asI {
		goto nP
	}
	asK = m.Env.PyDict_SetItem(m, c, GX, hx)
	a = m.M
	GY = asK
nQ:
	if 0 <= GY {
		goto nR
	}
	dT = 0
	i = c
	j = b
	k = e
	l = hv
	n = hx
	o = dT
	p = dT
	q = dT
	r = dT
	s = dT
	t = dT
	u = dT
	v = dT
	w = dT
	goto b
nM:
	GI = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < GI {
		goto nS
	}
	*(*int32)(unsafe.Add(a, uint32(hw))) = GI + 1
nS:
	n4 = m.Env.PyObject_Vectorcall(m, fI, b+52, int32(-2147483648), hw)
	a = m.M
	GJ = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < GJ {
		goto fb
	}
	GK = GJ + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = GK
	if GK != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, kS)
	a = m.M
fb:
	GL = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < GL {
		goto fc
	}
	GM = GL + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = GM
	if GM != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
fc:
	GN = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < GN {
		goto fd
	}
	GO = GN + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = GO
	if GO != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
fd:
	if n4 != 0 {
		goto nO
	}
	GP = 0
	GQ = GP
	GR = GP
	goto nN
nP:
	asL = m.Env.PyObject_SetItem(m, c, GX, hx)
	a = m.M
	GY = asL
	goto nQ
nR:
	GZ = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < GZ {
		goto fe
	}
	G2 = GZ + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = G2
	if G2 != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
fe:
	G4 = m.G1
	asM = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[4])))
	asN = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[127])))
	asO = m.G8
	hy = Fn9149(m, asO, asN, asM, c)
	a = m.M
	if hy == 0 {
		adB = c
		adC = 158
		adD = 0
		goto ed
	}
	asP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hy)
	a = m.M
	G9 = m.G1
	asQ = *(*int32)(unsafe.Add(a, uint32(G9)+uint32(_consts[1])))
	asR = *(*int32)(unsafe.Add(a, uint32(G9)+uint32(_consts[127])))
	asS = m.Env.PyDict_SetItem(m, asQ, asR, hy)
	a = m.M
	if !(0 <= asS) {
		dU = 0
		i = c
		j = b
		k = e
		l = 158
		n = hy
		o = dU
		p = dU
		q = dU
		r = dU
		s = dU
		t = dU
		u = dU
		v = dU
		w = dU
		goto b
	}
	Ha = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < Ha {
		goto ff
	}
	Hb = Ha + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = Hb
	if Hb != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
ff:
	Hc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Hc {
		goto fg
	}
	Hd = Hc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Hd
	if Hd != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
fg:
	He = 0
	u7 = m.G1
	asT = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[4])))
	Hf = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[229])))
	asU = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[95])))
	d = Fn9146(m, He, asT, Hf, Hf, asU, He)
	a = m.M
	if d == 0 {
		f = b
		g = 1
		h = 388
		goto a
	}
	dV = m.Env.PyDict_New(m)
	a = m.M
	if dV == 0 {
		qj = d
		qk = 388
		ql = 0
		goto S
	}
	Hg = m.G1
	asV = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[128])))
	asW = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[129])))
	asX = m.Env.PyDict_SetItem(m, dV, asV, asW)
	a = m.M
	if asX < 0 {
		goto bf
	}
	Hh = m.G1
	asY = *(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[130])))
	asZ = *(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[46])))
	as0 = m.Env.PyDict_SetItem(m, dV, asY, asZ)
	a = m.M
	if as0 < 0 {
		goto bf
	}
	as1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as2 = m.G16
	as3 = m.G1
	Hi = *(*int32)(unsafe.Add(a, uint32(as3)+uint32(_consts[108])))
	if as1 != as2 {
		goto nT
	}
	as4 = m.Env.PyDict_SetItem(m, d, Hi, dV)
	a = m.M
	Hj = as4
nU:
	if Hj < 0 {
		goto bf
	}
	Hk = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < Hk {
		goto fh
	}
	Hl = Hk + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = Hl
	if Hl != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
fh:
	u8 = 389
	as6 = m.G1
	as7 = *(*int32)(unsafe.Add(a, uint32(as6)+uint32(_consts[73])))
	n5 = Fn9144(m, as7)
	a = m.M
	if n5 == 0 {
		cq = d
		cr = u8
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	hz = Fn9148(m, n5, b+52, -2147483648)
	a = m.M
	Hm = *(*int32)(unsafe.Add(a, uint32(n5)))
	if 1073741823 < Hm {
		goto fi
	}
	Hn = Hm + -1
	*(*int32)(unsafe.Add(a, uint32(n5))) = Hn
	if Hn != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, n5)
	a = m.M
fi:
	if hz == 0 {
		cq = d
		cr = u8
		goto u
	}
	as8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as9 = m.G16
	ata = m.G1
	Ho = *(*int32)(unsafe.Add(a, uint32(ata)+uint32(_consts[128])))
	if as8 != as9 {
		goto nV
	}
	atb = m.Env.PyDict_SetItem(m, d, Ho, hz)
	a = m.M
	Hp = atb
nW:
	if 0 <= Hp {
		goto nX
	}
	dW = 0
	i = d
	j = b
	k = e
	l = u8
	n = hz
	o = dW
	p = dW
	q = dW
	r = dW
	s = dW
	t = dW
	u = dW
	v = dW
	w = dW
	goto b
nT:
	as5 = m.Env.PyObject_SetItem(m, d, Hi, dV)
	a = m.M
	Hj = as5
	goto nU
nV:
	atc = m.Env.PyObject_SetItem(m, d, Ho, hz)
	a = m.M
	Hp = atc
	goto nW
nX:
	Hq = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < Hq {
		goto fj
	}
	Hr = Hq + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = Hr
	if Hr != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
fj:
	u9 = 392
	dX = m.Env.PyDict_New(m)
	a = m.M
	if dX == 0 {
		bJ = d
		bK = u9
		goto j
	}
	Hs = m.G1
	atd = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[131])))
	ate = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[230])))
	atf = m.Env.PyDict_SetItem(m, dX, atd, ate)
	a = m.M
	if atf < 0 {
		goto bg
	}
	Ht = m.G1
	atg = *(*int32)(unsafe.Add(a, uint32(Ht)+uint32(_consts[109])))
	ath = *(*int32)(unsafe.Add(a, uint32(Ht)+uint32(_consts[133])))
	ati = m.Env.PyDict_SetItem(m, dX, atg, ath)
	a = m.M
	if ati < 0 {
		goto bg
	}
	n6 = m.G1
	va = 0
	atj = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[231])))
	atk = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[95])))
	atl = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[1])))
	atm = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[232])))
	dY = Fn9147(m, n6+904224, va, atj, va, atk, atl, atm)
	a = m.M
	if dY == va {
		goto bg
	}
	atn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY)+76)) = dX
	n7 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < n7 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = n7 + 1
	if n7 == 1073741823 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = n7
	if n7 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
br:
	ato = *(*int32)(unsafe.Add(a, uint32(d)+4))
	atp = m.G16
	atq = m.G1
	Hu = *(*int32)(unsafe.Add(a, uint32(atq)+uint32(_consts[136])))
	if ato != atp {
		goto nY
	}
	atr = m.Env.PyDict_SetItem(m, d, Hu, dY)
	a = m.M
	Hv = atr
nZ:
	if 0 <= Hv {
		goto n0
	}
	kT = 0
	y = d
	z = u9
	A = kT
	B = kT
	C = dY
	D = kT
	E = kT
	F = kT
	G = kT
	goto c
nY:
	ats = m.Env.PyObject_SetItem(m, d, Hu, dY)
	a = m.M
	Hv = ats
	goto nZ
n0:
	Hw = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < Hw {
		goto fk
	}
	Hx = Hw + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = Hx
	if Hx != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
fk:
	rH = 395
	fK = m.Env.PyDict_New(m)
	a = m.M
	if fK == 0 {
		bJ = d
		bK = rH
		goto j
	}
	Hy = m.G1
	att = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[109])))
	atu = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[137])))
	atv = m.Env.PyDict_SetItem(m, fK, att, atu)
	a = m.M
	if atv < 0 {
		goto ew
	}
	n8 = m.G1
	vb = 0
	atw = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[233])))
	atx = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[95])))
	aty = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[1])))
	atz = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[234])))
	hA = Fn9147(m, n8+904240, vb, atw, vb, atx, aty, atz)
	a = m.M
	if hA == vb {
		goto ew
	}
	atA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hA)+76)) = fK
	n9 = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < n9 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = n9 + 1
	if n9 == 1073741823 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = n9
	if n9 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	atB = m.G1
	atC = *(*int32)(unsafe.Add(a, uint32(atB)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hA
	hB = Fn9148(m, atC, b+52, -2147483647)
	a = m.M
	Hz = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < Hz {
		goto fl
	}
	HA = Hz + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = HA
	if HA != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
fl:
	if hB == 0 {
		cq = d
		cr = rH
		goto u
	}
	atD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	atE = m.G16
	atF = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(atF)+uint32(_consts[140])))
	if atD != atE {
		goto n1
	}
	atG = m.Env.PyDict_SetItem(m, d, HB, hB)
	a = m.M
	HC = atG
n2:
	if 0 <= HC {
		goto n3
	}
	kU = 0
	y = d
	z = rH
	A = kU
	B = kU
	C = hB
	D = kU
	E = kU
	F = kU
	G = kU
	goto c
n1:
	atH = m.Env.PyObject_SetItem(m, d, HB, hB)
	a = m.M
	HC = atH
	goto n2
n3:
	HD = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < HD {
		goto fm
	}
	HE = HD + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = HE
	if HE != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
fm:
	rI = 403
	fL = m.Env.PyDict_New(m)
	a = m.M
	if fL == 0 {
		bJ = d
		bK = rI
		goto j
	}
	HF = m.G1
	atI = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[109])))
	atJ = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[104])))
	atK = m.Env.PyDict_SetItem(m, fL, atI, atJ)
	a = m.M
	if atK < 0 {
		goto ex
	}
	oa = m.G1
	vc = 0
	atL = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[235])))
	atM = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[95])))
	atN = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[1])))
	atO = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[236])))
	hC = Fn9147(m, oa+904256, vc, atL, vc, atM, atN, atO)
	a = m.M
	if hC == vc {
		goto ex
	}
	atP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hC)+76)) = fL
	ob = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < ob {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = ob + 1
	if ob == 1073741823 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = ob
	if ob != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	atQ = m.G1
	atR = *(*int32)(unsafe.Add(a, uint32(atQ)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hC
	hD = Fn9148(m, atR, b+52, -2147483647)
	a = m.M
	HG = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < HG {
		goto fn
	}
	HH = HG + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = HH
	if HH != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
fn:
	if hD == 0 {
		cq = d
		cr = rI
		goto u
	}
	atS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	atT = m.G16
	atU = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(atU)+uint32(_consts[158])))
	if atS != atT {
		goto n4
	}
	atV = m.Env.PyDict_SetItem(m, d, HI, hD)
	a = m.M
	HJ = atV
n5:
	if 0 <= HJ {
		goto n6
	}
	kV = 0
	y = d
	z = rI
	A = kV
	B = kV
	C = hD
	D = kV
	E = kV
	F = kV
	G = kV
	goto c
n4:
	atW = m.Env.PyObject_SetItem(m, d, HI, hD)
	a = m.M
	HJ = atW
	goto n5
n6:
	HK = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < HK {
		goto fo
	}
	HL = HK + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = HL
	if HL != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
fo:
	rJ = 411
	fM = m.Env.PyDict_New(m)
	a = m.M
	if fM == 0 {
		bJ = d
		bK = rJ
		goto j
	}
	HM = m.G1
	atX = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[109])))
	atY = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[104])))
	atZ = m.Env.PyDict_SetItem(m, fM, atX, atY)
	a = m.M
	if atZ < 0 {
		goto ey
	}
	oc = m.G1
	vd = 0
	at0 = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[237])))
	at1 = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[95])))
	at2 = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[1])))
	at3 = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[238])))
	hE = Fn9147(m, oc+904272, vd, at0, vd, at1, at2, at3)
	a = m.M
	if hE == vd {
		goto ey
	}
	at4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hE)+76)) = fM
	od = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < od {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = od + 1
	if od == 1073741823 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = od
	if od != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	at5 = m.G1
	at6 = *(*int32)(unsafe.Add(a, uint32(at5)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hE
	hF = Fn9148(m, at6, b+52, -2147483647)
	a = m.M
	HN = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < HN {
		goto fp
	}
	HO = HN + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = HO
	if HO != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
fp:
	if hF == 0 {
		cq = d
		cr = rJ
		goto u
	}
	at7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at8 = m.G16
	at9 = m.G1
	HP = *(*int32)(unsafe.Add(a, uint32(at9)+uint32(_consts[161])))
	if at7 != at8 {
		goto n7
	}
	aua = m.Env.PyDict_SetItem(m, d, HP, hF)
	a = m.M
	HQ = aua
n8:
	if 0 <= HQ {
		goto n9
	}
	kW = 0
	y = d
	z = rJ
	A = kW
	B = kW
	C = hF
	D = kW
	E = kW
	F = kW
	G = kW
	goto c
n7:
	aub = m.Env.PyObject_SetItem(m, d, HP, hF)
	a = m.M
	HQ = aub
	goto n8
n9:
	HR = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < HR {
		goto fq
	}
	HS = HR + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = HS
	if HS != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
fq:
	ve = 419
	fN = m.Env.PyDict_New(m)
	a = m.M
	if fN == 0 {
		bJ = d
		bK = ve
		goto j
	}
	HT = m.G1
	auc = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[109])))
	aud = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[162])))
	aue = m.Env.PyDict_SetItem(m, fN, auc, aud)
	a = m.M
	if aue < 0 {
		goto ez
	}
	oe = m.G1
	vf = 0
	auf = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[239])))
	aug = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[95])))
	auh = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[1])))
	aui = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[240])))
	dZ = Fn9147(m, oe+904288, vf, auf, vf, aug, auh, aui)
	a = m.M
	if dZ == vf {
		goto ez
	}
	auj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dZ)+76)) = fN
	of = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < of {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = of + 1
	if of == 1073741823 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = of
	if of != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
bv:
	auk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aul = m.G16
	aum = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(aum)+uint32(_consts[165])))
	if auk != aul {
		goto oa
	}
	aun = m.Env.PyDict_SetItem(m, d, HU, dZ)
	a = m.M
	HV = aun
ob:
	if 0 <= HV {
		goto oc
	}
	d0 = 0
	i = d
	j = b
	k = e
	l = ve
	n = dZ
	o = d0
	p = d0
	q = d0
	r = d0
	s = d0
	t = d0
	u = d0
	v = d0
	w = d0
	goto b
oa:
	auo = m.Env.PyObject_SetItem(m, d, HU, dZ)
	a = m.M
	HV = auo
	goto ob
oc:
	HW = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < HW {
		goto fr
	}
	HX = HW + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = HX
	if HX != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
fr:
	rK = 426
	fO = m.Env.PyDict_New(m)
	a = m.M
	if fO == 0 {
		bJ = d
		bK = rK
		goto j
	}
	HY = m.G1
	aup = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[109])))
	auq = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[104])))
	aur = m.Env.PyDict_SetItem(m, fO, aup, auq)
	a = m.M
	if aur < 0 {
		goto eA
	}
	og = m.G1
	vg = 0
	aus = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[241])))
	aut = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[95])))
	auu = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[1])))
	auv = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[242])))
	hG = Fn9147(m, og+904304, vg, aus, vg, aut, auu, auv)
	a = m.M
	if hG == vg {
		goto eA
	}
	auw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hG)+76)) = fO
	oh = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < oh {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = oh + 1
	if oh == 1073741823 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = oh
	if oh != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aux = m.G1
	auy = *(*int32)(unsafe.Add(a, uint32(aux)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hG
	hH = Fn9148(m, auy, b+52, -2147483647)
	a = m.M
	HZ = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < HZ {
		goto fs
	}
	H0 = HZ + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = H0
	if H0 != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
fs:
	if hH == 0 {
		cq = d
		cr = rK
		goto u
	}
	auz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	auA = m.G16
	auB = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(auB)+uint32(_consts[168])))
	if auz != auA {
		goto od
	}
	auC = m.Env.PyDict_SetItem(m, d, H1, hH)
	a = m.M
	H2 = auC
oe:
	if 0 <= H2 {
		goto of
	}
	d1 = 0
	i = d
	j = b
	k = e
	l = rK
	n = hH
	o = d1
	p = d1
	q = d1
	r = d1
	s = d1
	t = d1
	u = d1
	v = d1
	w = d1
	goto b
od:
	auD = m.Env.PyObject_SetItem(m, d, H1, hH)
	a = m.M
	H2 = auD
	goto oe
of:
	H3 = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < H3 {
		goto ft
	}
	H4 = H3 + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = H4
	if H4 != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
ft:
	vh = 434
	fP = m.Env.PyDict_New(m)
	a = m.M
	if fP == 0 {
		bJ = d
		bK = vh
		goto j
	}
	H5 = m.G1
	auE = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[109])))
	auF = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[243])))
	auG = m.Env.PyDict_SetItem(m, fP, auE, auF)
	a = m.M
	if auG < 0 {
		goto eB
	}
	oi = m.G1
	vi = 0
	auH = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[244])))
	auI = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[95])))
	auJ = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[1])))
	auK = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[245])))
	d2 = Fn9147(m, oi+904320, vi, auH, vi, auI, auJ, auK)
	a = m.M
	if d2 == vi {
		goto eB
	}
	auL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2)+76)) = fP
	oj = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < oj {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = oj + 1
	if oj == 1073741823 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = oj
	if oj != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
bx:
	auM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	auN = m.G16
	auO = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(auO)+uint32(_consts[246])))
	if auM != auN {
		goto og
	}
	auP = m.Env.PyDict_SetItem(m, d, H6, d2)
	a = m.M
	H7 = auP
oh:
	if 0 <= H7 {
		goto oi
	}
	d3 = 0
	i = d
	j = b
	k = e
	l = vh
	n = d3
	o = d2
	p = d3
	q = d3
	r = d3
	s = d3
	t = d3
	u = d3
	v = d3
	w = d3
	goto b
og:
	auQ = m.Env.PyObject_SetItem(m, d, H6, d2)
	a = m.M
	H7 = auQ
	goto oh
oi:
	H8 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < H8 {
		goto fu
	}
	H9 = H8 + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = H9
	if H9 != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
fu:
	vj = 453
	fQ = m.Env.PyDict_New(m)
	a = m.M
	if fQ == 0 {
		bJ = d
		bK = vj
		goto j
	}
	Ia = m.G1
	auR = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[109])))
	auS = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[137])))
	auT = m.Env.PyDict_SetItem(m, fQ, auR, auS)
	a = m.M
	if auT < 0 {
		goto eC
	}
	ok = m.G1
	vk = 0
	auU = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[247])))
	auV = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[95])))
	auW = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[1])))
	auX = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[248])))
	d4 = Fn9147(m, ok+904336, vk, auU, vk, auV, auW, auX)
	a = m.M
	if d4 == vk {
		goto eC
	}
	auY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+76)) = fQ
	ol = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < ol {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = ol + 1
	if ol == 1073741823 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = ol
	if ol != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
by:
	auZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au0 = m.G16
	au1 = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(au1)+uint32(_consts[174])))
	if auZ != au0 {
		goto oj
	}
	au2 = m.Env.PyDict_SetItem(m, d, Ib, d4)
	a = m.M
	Ic = au2
ok:
	if 0 <= Ic {
		goto ol
	}
	d5 = 0
	i = d
	j = b
	k = e
	l = vj
	n = d4
	o = d5
	p = d5
	q = d5
	r = d5
	s = d5
	t = d5
	u = d5
	v = d5
	w = d5
	goto b
oj:
	au3 = m.Env.PyObject_SetItem(m, d, Ib, d4)
	a = m.M
	Ic = au3
	goto ok
ol:
	Id = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < Id {
		goto fv
	}
	Ie = Id + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = Ie
	if Ie != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
fv:
	vl = 460
	fR = m.Env.PyDict_New(m)
	a = m.M
	if fR == 0 {
		ck = vl
		goto q
	}
	If = m.G1
	au4 = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[109])))
	au5 = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[137])))
	au6 = m.Env.PyDict_SetItem(m, fR, au4, au5)
	a = m.M
	if au6 < 0 {
		goto eD
	}
	om = m.G1
	vm = 0
	au7 = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[249])))
	au8 = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[95])))
	au9 = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[1])))
	ava = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[250])))
	d6 = Fn9147(m, om+904352, vm, au7, vm, au8, au9, ava)
	a = m.M
	if d6 == vm {
		goto eD
	}
	avb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d6)+76)) = fR
	on = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < on {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = on + 1
	if on == 1073741823 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = on
	if on != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
bz:
	avc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	avd = m.G16
	ave = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(ave)+uint32(_consts[171])))
	if avc != avd {
		goto om
	}
	avf = m.Env.PyDict_SetItem(m, d, Ig, d6)
	a = m.M
	Ih = avf
on:
	if 0 <= Ih {
		goto oo
	}
	d7 = 0
	i = d
	j = b
	k = e
	l = vl
	n = d7
	o = d6
	p = d7
	q = d7
	r = d7
	s = d7
	t = d7
	u = d7
	v = d7
	w = d7
	goto b
om:
	avg = m.Env.PyObject_SetItem(m, d, Ig, d6)
	a = m.M
	Ih = avg
	goto on
oo:
	Ii = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < Ii {
		goto fw
	}
	Ij = Ii + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = Ij
	if Ij != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
fw:
	vn = 464
	fS = m.Env.PyDict_New(m)
	a = m.M
	if fS == 0 {
		ck = vn
		goto q
	}
	Ik = m.G1
	avh = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[109])))
	avi = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[137])))
	avj = m.Env.PyDict_SetItem(m, fS, avh, avi)
	a = m.M
	if avj < 0 {
		goto eE
	}
	oo = m.G1
	vo = 0
	avk = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[251])))
	avl = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[95])))
	avm = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[1])))
	avn = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[252])))
	d8 = Fn9147(m, oo+904368, vo, avk, vo, avl, avm, avn)
	a = m.M
	if d8 == vo {
		goto eE
	}
	avo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d8)+76)) = fS
	op = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < op {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = op + 1
	if op == 1073741823 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = op
	if op != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
bA:
	avp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	avq = m.G16
	avr = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(avr)+uint32(_consts[177])))
	if avp != avq {
		goto op
	}
	avs = m.Env.PyDict_SetItem(m, d, Il, d8)
	a = m.M
	Im = avs
oq:
	if 0 <= Im {
		goto or
	}
	d9 = 0
	i = d
	j = b
	k = e
	l = vn
	n = d8
	o = d9
	p = d9
	q = d9
	r = d9
	s = d9
	t = d9
	u = d9
	v = d9
	w = d9
	goto b
op:
	avt = m.Env.PyObject_SetItem(m, d, Il, d8)
	a = m.M
	Im = avt
	goto oq
or:
	In = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < In {
		goto fx
	}
	Io = In + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = Io
	if Io != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
fx:
	vp = 468
	fT = m.Env.PyDict_New(m)
	a = m.M
	if fT == 0 {
		ck = vp
		goto q
	}
	Ip = m.G1
	avu = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[109])))
	avv = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[137])))
	avw = m.Env.PyDict_SetItem(m, fT, avu, avv)
	a = m.M
	if avw < 0 {
		goto eF
	}
	oq = m.G1
	vq = 0
	avx = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[253])))
	avy = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[95])))
	avz = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[1])))
	avA = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[254])))
	ea = Fn9147(m, oq+904384, vq, avx, vq, avy, avz, avA)
	a = m.M
	if ea == vq {
		goto eF
	}
	avB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ea)+76)) = fT
	or = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < or {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = or + 1
	if or == 1073741823 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = or
	if or != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
bB:
	avC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	avD = m.G16
	avE = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(avE)+uint32(_consts[180])))
	if avC != avD {
		goto os
	}
	avF = m.Env.PyDict_SetItem(m, d, Iq, ea)
	a = m.M
	Ir = avF
ot:
	if 0 <= Ir {
		goto ou
	}
	eb = 0
	i = d
	j = b
	k = e
	l = vp
	n = eb
	o = ea
	p = eb
	q = eb
	r = eb
	s = eb
	t = eb
	u = eb
	v = eb
	w = eb
	goto b
os:
	avG = m.Env.PyObject_SetItem(m, d, Iq, ea)
	a = m.M
	Ir = avG
	goto ot
ou:
	Is = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < Is {
		goto fy
	}
	It = Is + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = It
	if It != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
fy:
	vr = 471
	ec = m.Env.PyDict_New(m)
	a = m.M
	if ec == 0 {
		ck = vr
		goto q
	}
	Iu = m.G1
	avH = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[181])))
	avI = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[182])))
	avJ = m.Env.PyDict_SetItem(m, ec, avH, avI)
	a = m.M
	if avJ < 0 {
		goto bi
	}
	Iv = m.G1
	avK = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[109])))
	avL = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[49])))
	avM = m.Env.PyDict_SetItem(m, ec, avK, avL)
	a = m.M
	if avM < 0 {
		goto bi
	}
	os = m.G1
	vs = 0
	avN = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[255])))
	avO = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[95])))
	avP = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[1])))
	avQ = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[256])))
	ed = Fn9147(m, os+904400, vs, avN, vs, avO, avP, avQ)
	a = m.M
	if ed == vs {
		goto bi
	}
	avR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ed)+76)) = ec
	ot = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < ot {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = ot + 1
	if ot == 1073741823 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = ot
	if ot != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
bC:
	avS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	avT = m.G16
	avU = m.G1
	Iw = *(*int32)(unsafe.Add(a, uint32(avU)+uint32(_consts[185])))
	if avS != avT {
		goto ov
	}
	avV = m.Env.PyDict_SetItem(m, d, Iw, ed)
	a = m.M
	Ix = avV
ow:
	if 0 <= Ix {
		goto ox
	}
	ee = 0
	i = d
	j = b
	k = e
	l = vr
	n = ed
	o = ee
	p = ee
	q = ee
	r = ee
	s = ee
	t = ee
	u = ee
	v = ee
	w = ee
	goto b
ov:
	avW = m.Env.PyObject_SetItem(m, d, Iw, ed)
	a = m.M
	Ix = avW
	goto ow
ox:
	Iy = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < Iy {
		goto fz
	}
	Iz = Iy + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = Iz
	if Iz != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
fz:
	vt = 474
	ef = m.Env.PyDict_New(m)
	a = m.M
	if ef == 0 {
		ck = vt
		goto q
	}
	IA = m.G1
	avX = *(*int32)(unsafe.Add(a, uint32(IA)+uint32(_consts[186])))
	avY = *(*int32)(unsafe.Add(a, uint32(IA)+uint32(_consts[120])))
	avZ = m.Env.PyDict_SetItem(m, ef, avX, avY)
	a = m.M
	if avZ < 0 {
		goto bj
	}
	IB = m.G1
	av0 = *(*int32)(unsafe.Add(a, uint32(IB)+uint32(_consts[109])))
	av1 = *(*int32)(unsafe.Add(a, uint32(IB)+uint32(_consts[187])))
	av2 = m.Env.PyDict_SetItem(m, ef, av0, av1)
	a = m.M
	if av2 < 0 {
		goto bj
	}
	ou = m.G1
	vu = 0
	av3 = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[257])))
	av4 = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[95])))
	av5 = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[1])))
	av6 = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[258])))
	eg = Fn9147(m, ou+904416, vu, av3, vu, av4, av5, av6)
	a = m.M
	if eg == vu {
		goto bj
	}
	av7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eg)+76)) = ef
	ov = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < ov {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = ov + 1
	if ov == 1073741823 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = ov
	if ov != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
bD:
	av8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av9 = m.G16
	awa = m.G1
	IC = *(*int32)(unsafe.Add(a, uint32(awa)+uint32(_consts[190])))
	if av8 != av9 {
		goto oy
	}
	awb = m.Env.PyDict_SetItem(m, d, IC, eg)
	a = m.M
	ID = awb
oz:
	if 0 <= ID {
		goto oA
	}
	eh = 0
	i = d
	j = b
	k = e
	l = vt
	n = eh
	o = eg
	p = eh
	q = eh
	r = eh
	s = eh
	t = eh
	u = eh
	v = eh
	w = eh
	goto b
oy:
	awc = m.Env.PyObject_SetItem(m, d, IC, eg)
	a = m.M
	ID = awc
	goto oz
oA:
	IE = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < IE {
		goto fA
	}
	IF = IE + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = IF
	if IF != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
fA:
	vv = 479
	fU = m.Env.PyDict_New(m)
	a = m.M
	if fU == 0 {
		ck = vv
		goto q
	}
	IG = m.G1
	awd = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[109])))
	awe = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[110])))
	awf = m.Env.PyDict_SetItem(m, fU, awd, awe)
	a = m.M
	if awf < 0 {
		goto eG
	}
	ow = m.G1
	vw = 0
	awg = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[259])))
	awh = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[95])))
	awi = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[1])))
	awj = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[260])))
	ei = Fn9147(m, ow+904432, vw, awg, vw, awh, awi, awj)
	a = m.M
	if ei == vw {
		goto eG
	}
	awk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ei)+76)) = fU
	ox = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < ox {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = ox + 1
	if ox == 1073741823 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = ox
	if ox != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
bE:
	awl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	awm = m.G16
	awn = m.G1
	IH = *(*int32)(unsafe.Add(a, uint32(awn)+uint32(_consts[113])))
	if awl != awm {
		goto oB
	}
	awo = m.Env.PyDict_SetItem(m, d, IH, ei)
	a = m.M
	II = awo
oC:
	if 0 <= II {
		goto oD
	}
	ej = 0
	i = d
	j = b
	k = e
	l = vv
	n = ei
	o = ej
	p = ej
	q = ej
	r = ej
	s = ej
	t = ej
	u = ej
	v = ej
	w = ej
	goto b
oB:
	awp = m.Env.PyObject_SetItem(m, d, IH, ei)
	a = m.M
	II = awp
	goto oC
oD:
	IJ = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < IJ {
		goto fB
	}
	IK = IJ + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = IK
	if IK != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
fB:
	vx = 482
	fV = m.Env.PyDict_New(m)
	a = m.M
	if fV == 0 {
		ck = vx
		goto q
	}
	IL = m.G1
	awq = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[109])))
	awr = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[110])))
	aws = m.Env.PyDict_SetItem(m, fV, awq, awr)
	a = m.M
	if aws < 0 {
		goto eH
	}
	oy = m.G1
	vy = 0
	awt = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[261])))
	awu = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[95])))
	awv = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[1])))
	aww = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[262])))
	ek = Fn9147(m, oy+904448, vy, awt, vy, awu, awv, aww)
	a = m.M
	if ek == vy {
		goto eH
	}
	awx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ek)+76)) = fV
	oz = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < oz {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = oz + 1
	if oz == 1073741823 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = oz
	if oz != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
bF:
	awy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	awz = m.G16
	awA = m.G1
	IM = *(*int32)(unsafe.Add(a, uint32(awA)+uint32(_consts[207])))
	if awy != awz {
		goto oE
	}
	awB = m.Env.PyDict_SetItem(m, d, IM, ek)
	a = m.M
	IN = awB
oF:
	if 0 <= IN {
		goto oG
	}
	el = 0
	i = d
	j = b
	k = e
	l = vx
	n = el
	o = ek
	p = el
	q = el
	r = el
	s = el
	t = el
	u = el
	v = el
	w = el
	goto b
oE:
	awC = m.Env.PyObject_SetItem(m, d, IM, ek)
	a = m.M
	IN = awC
	goto oF
oG:
	IO = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < IO {
		goto fC
	}
	IP = IO + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = IP
	if IP != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
fC:
	IQ = 486
	awD = m.G1
	awE = *(*int32)(unsafe.Add(a, uint32(awD)+uint32(_consts[36])))
	hI = Fn9144(m, awE)
	a = m.M
	if hI == 0 {
		cq = d
		cr = IQ
		goto u
	}
	bM = m.Env.PyDict_New(m)
	a = m.M
	if bM == 0 {
		kX = 0
		y = d
		z = 485
		A = kX
		B = kX
		C = hI
		D = kX
		E = kX
		F = kX
		G = kX
		goto c
	}
	awF = m.G1
	awG = *(*int32)(unsafe.Add(a, uint32(awF)+uint32(_consts[143])))
	awH = m.G5
	awI = m.Env.PyDict_SetItem(m, bM, awG, awH)
	a = m.M
	if awI < 0 {
		goto I
	}
	awJ = m.G1
	awK = *(*int32)(unsafe.Add(a, uint32(awJ)+uint32(_consts[146])))
	awL = m.G5
	awM = m.Env.PyDict_SetItem(m, bM, awK, awL)
	a = m.M
	if awM < 0 {
		goto I
	}
	awN = m.G1
	awO = *(*int32)(unsafe.Add(a, uint32(awN)+uint32(_consts[149])))
	awP = m.G5
	awQ = m.Env.PyDict_SetItem(m, bM, awO, awP)
	a = m.M
	if awQ < 0 {
		goto I
	}
	awR = m.G1
	awS = *(*int32)(unsafe.Add(a, uint32(awR)+uint32(_consts[155])))
	awT = m.G5
	awU = m.Env.PyDict_SetItem(m, bM, awS, awT)
	a = m.M
	if awU < 0 {
		goto I
	}
	awV = m.G1
	awW = *(*int32)(unsafe.Add(a, uint32(awV)+uint32(_consts[158])))
	awX = m.G5
	awY = m.Env.PyDict_SetItem(m, bM, awW, awX)
	a = m.M
	if awY < 0 {
		goto I
	}
	awZ = m.G1
	aw0 = *(*int32)(unsafe.Add(a, uint32(awZ)+uint32(_consts[161])))
	aw1 = m.G5
	aw2 = m.Env.PyDict_SetItem(m, bM, aw0, aw1)
	a = m.M
	if aw2 < 0 {
		goto I
	}
	aw3 = m.G1
	aw4 = *(*int32)(unsafe.Add(a, uint32(aw3)+uint32(_consts[168])))
	aw5 = m.G5
	aw6 = m.Env.PyDict_SetItem(m, bM, aw4, aw5)
	a = m.M
	if aw6 < 0 {
		goto I
	}
	aH = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if aH == 0 {
		goto I
	}
	IR = m.G1
	aw7 = *(*int32)(unsafe.Add(a, uint32(IR)+uint32(_consts[140])))
	aw8 = *(*int32)(unsafe.Add(a, uint32(IR)+uint32(_consts[137])))
	aw9 = m.Env.PyDict_SetItem(m, aH, aw7, aw8)
	a = m.M
	if aw9 < 0 {
		goto v
	}
	IS = m.G1
	axa = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[246])))
	axb = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[243])))
	axc = m.Env.PyDict_SetItem(m, aH, axa, axb)
	a = m.M
	if axc < 0 {
		goto v
	}
	IT = m.G1
	axd = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[143])))
	axe = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[133])))
	axf = m.Env.PyDict_SetItem(m, aH, axd, axe)
	a = m.M
	if axf < 0 {
		goto v
	}
	IU = m.G1
	axg = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[146])))
	axh = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[133])))
	axi = m.Env.PyDict_SetItem(m, aH, axg, axh)
	a = m.M
	if axi < 0 {
		goto v
	}
	IV = m.G1
	axj = *(*int32)(unsafe.Add(a, uint32(IV)+uint32(_consts[149])))
	axk = *(*int32)(unsafe.Add(a, uint32(IV)+uint32(_consts[133])))
	axl = m.Env.PyDict_SetItem(m, aH, axj, axk)
	a = m.M
	if axl < 0 {
		goto v
	}
	IW = m.G1
	axm = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[155])))
	axn = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[133])))
	axo = m.Env.PyDict_SetItem(m, aH, axm, axn)
	a = m.M
	if axo < 0 {
		goto v
	}
	IX = m.G1
	axp = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[158])))
	axq = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[104])))
	axr = m.Env.PyDict_SetItem(m, aH, axp, axq)
	a = m.M
	if axr < 0 {
		goto v
	}
	IY = m.G1
	axs = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[161])))
	axt = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[104])))
	axu = m.Env.PyDict_SetItem(m, aH, axs, axt)
	a = m.M
	if axu < 0 {
		goto v
	}
	IZ = m.G1
	axv = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[168])))
	axw = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[104])))
	axx = m.Env.PyDict_SetItem(m, aH, axv, axw)
	a = m.M
	if axx < 0 {
		goto v
	}
	I0 = m.G1
	axy = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[109])))
	axz = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[49])))
	axA = m.Env.PyDict_SetItem(m, aH, axy, axz)
	a = m.M
	if axA < 0 {
		goto v
	}
	oA = m.G1
	axB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[263])))
	I1 = 0
	axC = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[95])))
	axD = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[1])))
	axE = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[264])))
	fW = Fn9147(m, oA+904464, 2, axB, I1, axC, axD, axE)
	a = m.M
	if fW == I1 {
		goto v
	}
	axF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fW)+68)) = bM
	I2 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < I2 {
		goto oH
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = I2 + 1
oH:
	*(*int32)(unsafe.Add(a, uint32(fW)+76)) = aH
	I3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < I3 {
		goto oI
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = I3 + 1
oI:
	I4 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < I4 {
		goto fD
	}
	I5 = I4 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = I5
	if I5 != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
fD:
	I6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < I6 {
		goto fE
	}
	I7 = I6 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = I7
	if I7 != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fW
	kY = Fn9148(m, hI, b+52, -2147483647)
	a = m.M
	I8 = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < I8 {
		goto fF
	}
	I9 = I8 + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = I9
	if I9 != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
fF:
	Ja = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < Ja {
		goto fG
	}
	Jb = Ja + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = Jb
	if Jb != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
fG:
	if kY == 0 {
		qf = d
		qg = IQ
		goto T
	}
	hJ = Fn9150(m, kY)
	a = m.M
	if hJ == 0 {
		em = 0
		i = d
		j = b
		k = e
		l = 485
		n = em
		o = kY
		p = em
		q = em
		r = em
		s = em
		t = em
		u = em
		v = em
		w = em
		goto b
	}
	Jc = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < Jc {
		goto fH
	}
	Jd = Jc + -1
	*(*int32)(unsafe.Add(a, uint32(kY))) = Jd
	if Jd != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, kY)
	a = m.M
fH:
	axG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	axH = m.G16
	axI = m.G1
	Je = *(*int32)(unsafe.Add(a, uint32(axI)+uint32(_consts[210])))
	if axG != axH {
		goto oJ
	}
	axJ = m.Env.PyDict_SetItem(m, d, Je, hJ)
	a = m.M
	Jf = axJ
oK:
	if 0 <= Jf {
		goto oL
	}
	kZ = 0
	y = d
	z = 485
	A = kZ
	B = kZ
	C = hJ
	D = kZ
	E = kZ
	F = kZ
	G = kZ
	goto c
oJ:
	axK = m.Env.PyObject_SetItem(m, d, Je, hJ)
	a = m.M
	Jf = axK
	goto oK
oL:
	Jg = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < Jg {
		goto fI
	}
	Jh = Jg + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = Jh
	if Jh != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
fI:
	Ji = 501
	axL = m.G1
	axM = *(*int32)(unsafe.Add(a, uint32(axL)+uint32(_consts[36])))
	hK = Fn9144(m, axM)
	a = m.M
	if hK == 0 {
		cq = d
		cr = Ji
		goto u
	}
	bN = m.Env.PyDict_New(m)
	a = m.M
	if bN == 0 {
		qj = d
		qk = 500
		ql = hK
		goto S
	}
	axN = m.G1
	axO = *(*int32)(unsafe.Add(a, uint32(axN)+uint32(_consts[246])))
	axP = m.G5
	axQ = m.Env.PyDict_SetItem(m, bN, axO, axP)
	a = m.M
	if axQ < 0 {
		goto J
	}
	axR = m.G1
	axS = *(*int32)(unsafe.Add(a, uint32(axR)+uint32(_consts[143])))
	axT = m.G5
	axU = m.Env.PyDict_SetItem(m, bN, axS, axT)
	a = m.M
	if axU < 0 {
		goto J
	}
	axV = m.G1
	axW = *(*int32)(unsafe.Add(a, uint32(axV)+uint32(_consts[146])))
	axX = m.G5
	axY = m.Env.PyDict_SetItem(m, bN, axW, axX)
	a = m.M
	if axY < 0 {
		goto J
	}
	axZ = m.G1
	ax0 = *(*int32)(unsafe.Add(a, uint32(axZ)+uint32(_consts[155])))
	ax1 = m.G5
	ax2 = m.Env.PyDict_SetItem(m, bN, ax0, ax1)
	a = m.M
	if ax2 < 0 {
		goto J
	}
	ax3 = m.G1
	ax4 = *(*int32)(unsafe.Add(a, uint32(ax3)+uint32(_consts[158])))
	ax5 = m.G5
	ax6 = m.Env.PyDict_SetItem(m, bN, ax4, ax5)
	a = m.M
	if ax6 < 0 {
		goto J
	}
	ax7 = m.G1
	ax8 = *(*int32)(unsafe.Add(a, uint32(ax7)+uint32(_consts[161])))
	ax9 = m.G5
	aya = m.Env.PyDict_SetItem(m, bN, ax8, ax9)
	a = m.M
	if aya < 0 {
		goto J
	}
	ayb = m.G1
	ayc = *(*int32)(unsafe.Add(a, uint32(ayb)+uint32(_consts[168])))
	ayd = m.G5
	aye = m.Env.PyDict_SetItem(m, bN, ayc, ayd)
	a = m.M
	if aye < 0 {
		goto J
	}
	aI = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if aI == 0 {
		goto J
	}
	Jj = m.G1
	ayf = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[140])))
	ayg = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[137])))
	ayh = m.Env.PyDict_SetItem(m, aI, ayf, ayg)
	a = m.M
	if ayh < 0 {
		goto w
	}
	Jk = m.G1
	ayi = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[246])))
	ayj = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[133])))
	ayk = m.Env.PyDict_SetItem(m, aI, ayi, ayj)
	a = m.M
	if ayk < 0 {
		goto w
	}
	Jl = m.G1
	ayl = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[149])))
	aym = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[137])))
	ayn = m.Env.PyDict_SetItem(m, aI, ayl, aym)
	a = m.M
	if ayn < 0 {
		goto w
	}
	Jm = m.G1
	ayo = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[143])))
	ayp = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[104])))
	ayq = m.Env.PyDict_SetItem(m, aI, ayo, ayp)
	a = m.M
	if ayq < 0 {
		goto w
	}
	Jn = m.G1
	ayr = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[146])))
	ays = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[104])))
	ayt = m.Env.PyDict_SetItem(m, aI, ayr, ays)
	a = m.M
	if ayt < 0 {
		goto w
	}
	Jo = m.G1
	ayu = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[155])))
	ayv = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[98])))
	ayw = m.Env.PyDict_SetItem(m, aI, ayu, ayv)
	a = m.M
	if ayw < 0 {
		goto w
	}
	Jp = m.G1
	ayx = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[158])))
	ayy = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[104])))
	ayz = m.Env.PyDict_SetItem(m, aI, ayx, ayy)
	a = m.M
	if ayz < 0 {
		goto w
	}
	Jq = m.G1
	ayA = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[161])))
	ayB = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[104])))
	ayC = m.Env.PyDict_SetItem(m, aI, ayA, ayB)
	a = m.M
	if ayC < 0 {
		goto w
	}
	Jr = m.G1
	ayD = *(*int32)(unsafe.Add(a, uint32(Jr)+uint32(_consts[168])))
	ayE = *(*int32)(unsafe.Add(a, uint32(Jr)+uint32(_consts[104])))
	ayF = m.Env.PyDict_SetItem(m, aI, ayD, ayE)
	a = m.M
	if ayF < 0 {
		goto w
	}
	Js = m.G1
	ayG = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[109])))
	ayH = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[49])))
	ayI = m.Env.PyDict_SetItem(m, aI, ayG, ayH)
	a = m.M
	if ayI < 0 {
		goto w
	}
	oB = m.G1
	ayJ = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[263])))
	Jt = 0
	ayK = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[95])))
	ayL = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[1])))
	ayM = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[265])))
	fX = Fn9147(m, oB+904480, 2, ayJ, Jt, ayK, ayL, ayM)
	a = m.M
	if fX == Jt {
		goto w
	}
	ayN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fX)+68)) = bN
	Ju = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < Ju {
		goto oM
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = Ju + 1
oM:
	*(*int32)(unsafe.Add(a, uint32(fX)+76)) = aI
	Jv = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < Jv {
		goto oN
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = Jv + 1
oN:
	Jw = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < Jw {
		goto fJ
	}
	Jx = Jw + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = Jx
	if Jx != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
fJ:
	Jy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < Jy {
		goto fK
	}
	Jz = Jy + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = Jz
	if Jz != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fX
	k0 = Fn9148(m, hK, b+52, -2147483647)
	a = m.M
	JA = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < JA {
		goto fL
	}
	JB = JA + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = JB
	if JB != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
fL:
	JC = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < JC {
		goto fM
	}
	JD = JC + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = JD
	if JD != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
fM:
	if k0 == 0 {
		qf = d
		qg = Ji
		goto T
	}
	hL = Fn9150(m, k0)
	a = m.M
	if hL == 0 {
		k1 = 0
		y = d
		z = 500
		A = k1
		B = k1
		C = k0
		D = k1
		E = k1
		F = k1
		G = k1
		goto c
	}
	JE = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < JE {
		goto fN
	}
	JF = JE + -1
	*(*int32)(unsafe.Add(a, uint32(k0))) = JF
	if JF != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, k0)
	a = m.M
fN:
	ayO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ayP = m.G16
	ayQ = m.G1
	JG = *(*int32)(unsafe.Add(a, uint32(ayQ)+uint32(_consts[210])))
	if ayO != ayP {
		goto oO
	}
	ayR = m.Env.PyDict_SetItem(m, d, JG, hL)
	a = m.M
	JH = ayR
oP:
	if 0 <= JH {
		goto oQ
	}
	bT = d
	bU = 500
	bV = hL
	goto m
oO:
	ayS = m.Env.PyObject_SetItem(m, d, JG, hL)
	a = m.M
	JH = ayS
	goto oP
oQ:
	JI = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < JI {
		goto fO
	}
	JJ = JI + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = JJ
	if JJ != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
fO:
	oC = 515
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		ck = oC
		goto q
	}
	ayT = m.G1
	ayU = *(*int32)(unsafe.Add(a, uint32(ayT)+uint32(_consts[246])))
	ayV = m.G5
	ayW = m.Env.PyDict_SetItem(m, aT, ayU, ayV)
	a = m.M
	if ayW < 0 {
		goto B
	}
	ayX = m.G1
	ayY = *(*int32)(unsafe.Add(a, uint32(ayX)+uint32(_consts[143])))
	ayZ = m.G5
	ay0 = m.Env.PyDict_SetItem(m, aT, ayY, ayZ)
	a = m.M
	if ay0 < 0 {
		goto B
	}
	ay1 = m.G1
	ay2 = *(*int32)(unsafe.Add(a, uint32(ay1)+uint32(_consts[146])))
	ay3 = m.G5
	ay4 = m.Env.PyDict_SetItem(m, aT, ay2, ay3)
	a = m.M
	if ay4 < 0 {
		goto B
	}
	ay5 = m.G1
	ay6 = *(*int32)(unsafe.Add(a, uint32(ay5)+uint32(_consts[149])))
	ay7 = m.G5
	ay8 = m.Env.PyDict_SetItem(m, aT, ay6, ay7)
	a = m.M
	if ay8 < 0 {
		goto B
	}
	ay9 = m.G1
	aza = *(*int32)(unsafe.Add(a, uint32(ay9)+uint32(_consts[155])))
	azb = m.G5
	azc = m.Env.PyDict_SetItem(m, aT, aza, azb)
	a = m.M
	if azc < 0 {
		goto B
	}
	azd = m.G1
	aze = *(*int32)(unsafe.Add(a, uint32(azd)+uint32(_consts[158])))
	azf = m.G5
	azg = m.Env.PyDict_SetItem(m, aT, aze, azf)
	a = m.M
	if azg < 0 {
		goto B
	}
	azh = m.G1
	azi = *(*int32)(unsafe.Add(a, uint32(azh)+uint32(_consts[161])))
	azj = m.G5
	azk = m.Env.PyDict_SetItem(m, aT, azi, azj)
	a = m.M
	if azk < 0 {
		goto B
	}
	azl = m.G1
	azm = *(*int32)(unsafe.Add(a, uint32(azl)+uint32(_consts[168])))
	azn = m.G5
	azo = m.Env.PyDict_SetItem(m, aT, azm, azn)
	a = m.M
	if azo < 0 {
		goto B
	}
	aJ = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if aJ == 0 {
		goto B
	}
	JK = m.G1
	azp = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[140])))
	azq = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[137])))
	azr = m.Env.PyDict_SetItem(m, aJ, azp, azq)
	a = m.M
	if azr < 0 {
		goto x
	}
	JL = m.G1
	azs = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[246])))
	azt = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[266])))
	azu = m.Env.PyDict_SetItem(m, aJ, azs, azt)
	a = m.M
	if azu < 0 {
		goto x
	}
	JM = m.G1
	azv = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[143])))
	azw = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[104])))
	azx = m.Env.PyDict_SetItem(m, aJ, azv, azw)
	a = m.M
	if azx < 0 {
		goto x
	}
	JN = m.G1
	azy = *(*int32)(unsafe.Add(a, uint32(JN)+uint32(_consts[146])))
	azz = *(*int32)(unsafe.Add(a, uint32(JN)+uint32(_consts[104])))
	azA = m.Env.PyDict_SetItem(m, aJ, azy, azz)
	a = m.M
	if azA < 0 {
		goto x
	}
	JO = m.G1
	azB = *(*int32)(unsafe.Add(a, uint32(JO)+uint32(_consts[149])))
	azC = *(*int32)(unsafe.Add(a, uint32(JO)+uint32(_consts[104])))
	azD = m.Env.PyDict_SetItem(m, aJ, azB, azC)
	a = m.M
	if azD < 0 {
		goto x
	}
	JP = m.G1
	azE = *(*int32)(unsafe.Add(a, uint32(JP)+uint32(_consts[155])))
	azF = *(*int32)(unsafe.Add(a, uint32(JP)+uint32(_consts[98])))
	azG = m.Env.PyDict_SetItem(m, aJ, azE, azF)
	a = m.M
	if azG < 0 {
		goto x
	}
	JQ = m.G1
	azH = *(*int32)(unsafe.Add(a, uint32(JQ)+uint32(_consts[158])))
	azI = *(*int32)(unsafe.Add(a, uint32(JQ)+uint32(_consts[104])))
	azJ = m.Env.PyDict_SetItem(m, aJ, azH, azI)
	a = m.M
	if azJ < 0 {
		goto x
	}
	JR = m.G1
	azK = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[161])))
	azL = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[104])))
	azM = m.Env.PyDict_SetItem(m, aJ, azK, azL)
	a = m.M
	if azM < 0 {
		goto x
	}
	JS = m.G1
	azN = *(*int32)(unsafe.Add(a, uint32(JS)+uint32(_consts[168])))
	azO = *(*int32)(unsafe.Add(a, uint32(JS)+uint32(_consts[104])))
	azP = m.Env.PyDict_SetItem(m, aJ, azN, azO)
	a = m.M
	if azP < 0 {
		goto x
	}
	JT = m.G1
	azQ = *(*int32)(unsafe.Add(a, uint32(JT)+uint32(_consts[109])))
	azR = *(*int32)(unsafe.Add(a, uint32(JT)+uint32(_consts[49])))
	azS = m.Env.PyDict_SetItem(m, aJ, azQ, azR)
	a = m.M
	if azS < 0 {
		goto x
	}
	oD = m.G1
	azT = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[263])))
	JU = 0
	azU = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[95])))
	azV = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[1])))
	azW = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[267])))
	en = Fn9147(m, oD+904496, 2, azT, JU, azU, azV, azW)
	a = m.M
	if en == JU {
		goto x
	}
	azX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(en)+68)) = aT
	JV = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < JV {
		goto oR
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = JV + 1
oR:
	*(*int32)(unsafe.Add(a, uint32(en)+76)) = aJ
	JW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < JW {
		goto oS
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = JW + 1
oS:
	JX = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < JX {
		goto fP
	}
	JY = JX + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = JY
	if JY != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
fP:
	JZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < JZ {
		goto fQ
	}
	J0 = JZ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = J0
	if J0 != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
fQ:
	hM = Fn9150(m, en)
	a = m.M
	if hM == 0 {
		tv = oC
		tw = en
		goto ae
	}
	J1 = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < J1 {
		goto fR
	}
	J2 = J1 + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = J2
	if J2 != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
fR:
	azY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	azZ = m.G16
	az0 = m.G1
	J3 = *(*int32)(unsafe.Add(a, uint32(az0)+uint32(_consts[210])))
	if azY != azZ {
		goto oT
	}
	az1 = m.Env.PyDict_SetItem(m, d, J3, hM)
	a = m.M
	J4 = az1
oU:
	if 0 <= J4 {
		goto oV
	}
	k2 = 0
	y = d
	z = oC
	A = k2
	B = k2
	C = hM
	D = k2
	E = k2
	F = k2
	G = k2
	goto c
oT:
	az2 = m.Env.PyObject_SetItem(m, d, J3, hM)
	a = m.M
	J4 = az2
	goto oU
oV:
	J5 = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < J5 {
		goto fS
	}
	J6 = J5 + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = J6
	if J6 != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
fS:
	rL = 562
	cD = m.Env.PyDict_New(m)
	a = m.M
	if cD == 0 {
		ck = rL
		goto q
	}
	J7 = m.G1
	az3 = *(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[131])))
	az4 = *(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[120])))
	az5 = m.Env.PyDict_SetItem(m, cD, az3, az4)
	a = m.M
	if az5 < 0 {
		goto af
	}
	J8 = m.G1
	az6 = *(*int32)(unsafe.Add(a, uint32(J8)+uint32(_consts[211])))
	az7 = *(*int32)(unsafe.Add(a, uint32(J8)+uint32(_consts[212])))
	az8 = m.Env.PyDict_SetItem(m, cD, az6, az7)
	a = m.M
	if az8 < 0 {
		goto af
	}
	J9 = m.G1
	az9 = *(*int32)(unsafe.Add(a, uint32(J9)+uint32(_consts[109])))
	aAa = *(*int32)(unsafe.Add(a, uint32(J9)+uint32(_consts[213])))
	aAb = m.Env.PyDict_SetItem(m, cD, az9, aAa)
	a = m.M
	if aAb < 0 {
		goto af
	}
	oE = m.G1
	aAc = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[268])))
	Ka = 0
	aAd = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[95])))
	aAe = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[1])))
	aAf = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[269])))
	fY = Fn9147(m, oE+904512, 2, aAc, Ka, aAd, aAe, aAf)
	a = m.M
	if fY == Ka {
		goto af
	}
	aAg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fY)+76)) = cD
	oF = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < oF {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = oF + 1
	if oF == 1073741823 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = oF
	if oF != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
bG:
	hN = Fn9150(m, fY)
	a = m.M
	if hN == 0 {
		tv = rL
		tw = fY
		goto ae
	}
	Kb = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < Kb {
		goto fT
	}
	Kc = Kb + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = Kc
	if Kc != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
fT:
	aAh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aAi = m.G16
	aAj = m.G1
	Kd = *(*int32)(unsafe.Add(a, uint32(aAj)+uint32(_consts[216])))
	if aAh != aAi {
		goto oW
	}
	aAk = m.Env.PyDict_SetItem(m, d, Kd, hN)
	a = m.M
	Ke = aAk
oX:
	if 0 <= Ke {
		goto oY
	}
	k3 = 0
	y = d
	z = rL
	A = k3
	B = k3
	C = hN
	D = k3
	E = k3
	F = k3
	G = k3
	goto c
oW:
	aAl = m.Env.PyObject_SetItem(m, d, Kd, hN)
	a = m.M
	Ke = aAl
	goto oX
oY:
	Kf = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < Kf {
		goto fU
	}
	Kg = Kf + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = Kg
	if Kg != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
fU:
	rM = 572
	cE = m.Env.PyDict_New(m)
	a = m.M
	if cE == 0 {
		ck = rM
		goto q
	}
	Kh = m.G1
	aAm = *(*int32)(unsafe.Add(a, uint32(Kh)+uint32(_consts[119])))
	aAn = *(*int32)(unsafe.Add(a, uint32(Kh)+uint32(_consts[270])))
	aAo = m.Env.PyDict_SetItem(m, cE, aAm, aAn)
	a = m.M
	if aAo < 0 {
		goto ag
	}
	Ki = m.G1
	aAp = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[121])))
	aAq = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[60])))
	aAr = m.Env.PyDict_SetItem(m, cE, aAp, aAq)
	a = m.M
	if aAr < 0 {
		goto ag
	}
	Kj = m.G1
	aAs = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[109])))
	aAt = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[122])))
	aAu = m.Env.PyDict_SetItem(m, cE, aAs, aAt)
	a = m.M
	if aAu < 0 {
		goto ag
	}
	oG = m.G1
	aAv = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[271])))
	Kk = 0
	aAw = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[95])))
	aAx = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[1])))
	aAy = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[272])))
	fZ = Fn9147(m, oG+904528, 2, aAv, Kk, aAw, aAx, aAy)
	a = m.M
	if fZ == Kk {
		goto ag
	}
	aAz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fZ)+76)) = cE
	oH = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < oH {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = oH + 1
	if oH == 1073741823 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = oH
	if oH != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
bH:
	hO = Fn9150(m, fZ)
	a = m.M
	if hO == 0 {
		tv = rM
		tw = fZ
		goto ae
	}
	Kl = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < Kl {
		goto fV
	}
	Km = Kl + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = Km
	if Km != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
fV:
	aAA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aAB = m.G16
	aAC = m.G1
	Kn = *(*int32)(unsafe.Add(a, uint32(aAC)+uint32(_consts[125])))
	if aAA != aAB {
		goto oZ
	}
	aAD = m.Env.PyDict_SetItem(m, d, Kn, hO)
	a = m.M
	Ko = aAD
o0:
	if 0 <= Ko {
		goto o1
	}
	k4 = 0
	y = d
	z = rM
	A = k4
	B = k4
	C = hO
	D = k4
	E = k4
	F = k4
	G = k4
	goto c
oZ:
	aAE = m.Env.PyObject_SetItem(m, d, Kn, hO)
	a = m.M
	Ko = aAE
	goto o0
o1:
	Kp = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < Kp {
		goto fW
	}
	Kq = Kp + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = Kq
	if Kq != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
fW:
	rN = 594
	cF = m.Env.PyDict_New(m)
	a = m.M
	if cF == 0 {
		ck = rN
		goto q
	}
	Kr = m.G1
	aAF = *(*int32)(unsafe.Add(a, uint32(Kr)+uint32(_consts[41])))
	aAG = *(*int32)(unsafe.Add(a, uint32(Kr)+uint32(_consts[122])))
	aAH = m.Env.PyDict_SetItem(m, cF, aAF, aAG)
	a = m.M
	if aAH < 0 {
		goto ah
	}
	Ks = m.G1
	aAI = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[121])))
	aAJ = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[220])))
	aAK = m.Env.PyDict_SetItem(m, cF, aAI, aAJ)
	a = m.M
	if aAK < 0 {
		goto ah
	}
	Kt = m.G1
	aAL = *(*int32)(unsafe.Add(a, uint32(Kt)+uint32(_consts[109])))
	aAM = *(*int32)(unsafe.Add(a, uint32(Kt)+uint32(_consts[63])))
	aAN = m.Env.PyDict_SetItem(m, cF, aAL, aAM)
	a = m.M
	if aAN < 0 {
		goto ah
	}
	oI = m.G1
	aAO = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[273])))
	Ku = 0
	aAP = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[95])))
	aAQ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[1])))
	aAR = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[274])))
	f0 = Fn9147(m, oI+904544, 2, aAO, Ku, aAP, aAQ, aAR)
	a = m.M
	if f0 == Ku {
		goto ah
	}
	aAS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f0)+76)) = cF
	oJ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < oJ {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = oJ + 1
	if oJ == 1073741823 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = oJ
	if oJ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
bI:
	hP = Fn9150(m, f0)
	a = m.M
	if hP == 0 {
		tv = rN
		tw = f0
		goto ae
	}
	Kv = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < Kv {
		goto fX
	}
	Kw = Kv + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = Kw
	if Kw != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
fX:
	aAT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aAU = m.G16
	aAV = m.G1
	Kx = *(*int32)(unsafe.Add(a, uint32(aAV)+uint32(_consts[223])))
	if aAT != aAU {
		goto o2
	}
	aAW = m.Env.PyDict_SetItem(m, d, Kx, hP)
	a = m.M
	Ky = aAW
o3:
	if 0 <= Ky {
		goto o4
	}
	k5 = 0
	y = d
	z = rN
	A = k5
	B = k5
	C = hP
	D = k5
	E = k5
	F = k5
	G = k5
	goto c
o2:
	aAX = m.Env.PyObject_SetItem(m, d, Kx, hP)
	a = m.M
	Ky = aAX
	goto o3
o4:
	Kz = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < Kz {
		goto fY
	}
	KA = Kz + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = KA
	if KA != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
fY:
	hQ = 603
	aAY = m.G1
	aAZ = *(*int32)(unsafe.Add(a, uint32(aAY)+uint32(_consts[40])))
	eo = Fn9144(m, aAZ)
	a = m.M
	if eo == 0 {
		cq = d
		cr = hQ
		goto u
	}
	aA0 = m.G1
	aA1 = *(*int32)(unsafe.Add(a, uint32(aA0)+uint32(_consts[41])))
	f1 = Fn9144(m, aA1)
	a = m.M
	if f1 == 0 {
		qj = d
		qk = hQ
		ql = eo
		goto S
	}
	aA2 = m.G1
	KB = *(*int32)(unsafe.Add(a, uint32(aA2)+uint32(_consts[225])))
	aA3 = *(*int32)(unsafe.Add(a, uint32(f1)+4))
	KC = *(*int32)(unsafe.Add(a, uint32(aA3)+72))
	if KC == 0 {
		goto o5
	}
	aA4 = m.T0[KC].(func(*base.Module, int32, int32) int32)(m, f1, KB)
	a = m.M
	f2 = aA4
o6:
	if f2 != 0 {
		goto o7
	}
	f3 = 0
	i = d
	j = b
	k = e
	l = hQ
	n = f1
	o = f3
	p = f3
	q = f3
	r = eo
	s = f3
	t = f3
	u = f3
	v = f3
	w = f3
	goto b
o5:
	aA5 = m.Env.PyObject_GetAttr(m, f1, KB)
	a = m.M
	f2 = aA5
	goto o6
o7:
	KD = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < KD {
		goto fZ
	}
	KE = KD + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = KE
	if KE != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
fZ:
	aA6 = m.G1
	aA7 = *(*int32)(unsafe.Add(a, uint32(aA6)+uint32(_consts[41])))
	f4 = Fn9144(m, aA7)
	a = m.M
	if f4 == 0 {
		goto eL
	}
	aA8 = m.G1
	KF = *(*int32)(unsafe.Add(a, uint32(aA8)+uint32(_consts[226])))
	aA9 = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	KG = *(*int32)(unsafe.Add(a, uint32(aA9)+72))
	if KG == 0 {
		goto o8
	}
	aBa = m.T0[KG].(func(*base.Module, int32, int32) int32)(m, f4, KF)
	a = m.M
	k6 = aBa
o9:
	if k6 != 0 {
		goto pa
	}
	adc = 0
	add = f4
	goto eK
o8:
	aBb = m.Env.PyObject_GetAttr(m, f4, KF)
	a = m.M
	k6 = aBb
	goto o9
pa:
	KH = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < KH {
		goto f0
	}
	KI = KH + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = KI
	if KI != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
f0:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	k7 = Fn9148(m, k6, b+52, -2147483648)
	a = m.M
	KJ = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < KJ {
		goto f1
	}
	KK = KJ + -1
	*(*int32)(unsafe.Add(a, uint32(k6))) = KK
	if KK != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, k6)
	a = m.M
f1:
	if k7 == 0 {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k7
	KL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = KL
	aBc = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(aBc)+uint32(_consts[227])))
	if hR != 0 {
		goto pb
	}
	KU = k7
	KV = f2
pc:
	rO = 0
	gJ = d
	gK = hQ
	gL = KU
	gM = rO
	gN = eo
	gO = rO
	gP = KL
	gQ = rO
	gR = rO
	gS = KV
	goto H
pd:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oK
	hS = Fn9148(m, eo, b+52, -2147483647)
	a = m.M
	KW = *(*int32)(unsafe.Add(a, uint32(oK)))
	if 1073741823 < KW {
		goto f2
	}
	KX = KW + -1
	*(*int32)(unsafe.Add(a, uint32(oK))) = KX
	if KX != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, oK)
	a = m.M
f2:
	KY = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < KY {
		goto f3
	}
	KZ = KY + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = KZ
	if KZ != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
f3:
	if hS == 0 {
		ck = hQ
		goto q
	}
	aBd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aBe = m.G16
	aBf = m.G1
	K0 = *(*int32)(unsafe.Add(a, uint32(aBf)+uint32(_consts[228])))
	if aBd != aBe {
		goto pe
	}
	aBg = m.Env.PyDict_SetItem(m, d, K0, hS)
	a = m.M
	K1 = aBg
pf:
	if 0 <= K1 {
		goto pg
	}
	k8 = 0
	y = d
	z = hQ
	A = k8
	B = k8
	C = hS
	D = k8
	E = k8
	F = k8
	G = k8
	goto c
pb:
	KM = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < KM {
		goto ph
	}
	*(*int32)(unsafe.Add(a, uint32(hR))) = KM + 1
ph:
	oK = m.Env.PyObject_Vectorcall(m, f2, b+52, int32(-2147483648), hR)
	a = m.M
	KN = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < KN {
		goto f4
	}
	KO = KN + -1
	*(*int32)(unsafe.Add(a, uint32(k7))) = KO
	if KO != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, k7)
	a = m.M
f4:
	KP = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < KP {
		goto f5
	}
	KQ = KP + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = KQ
	if KQ != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
f5:
	KR = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < KR {
		goto f6
	}
	KS = KR + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = KS
	if KS != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
f6:
	if oK != 0 {
		goto pd
	}
	KT = 0
	KU = KT
	KV = KT
	goto pc
pe:
	aBh = m.Env.PyObject_SetItem(m, d, K0, hS)
	a = m.M
	K1 = aBh
	goto pf
pg:
	K2 = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < K2 {
		goto f7
	}
	K3 = K2 + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = K3
	if K3 != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
f7:
	K4 = m.G1
	aBi = *(*int32)(unsafe.Add(a, uint32(K4)+uint32(_consts[4])))
	aBj = *(*int32)(unsafe.Add(a, uint32(K4)+uint32(_consts[229])))
	aBk = m.G8
	hT = Fn9149(m, aBk, aBj, aBi, d)
	a = m.M
	if hT == 0 {
		xY = d
		xZ = 388
		x0 = 0
		goto bh
	}
	aBl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hT)
	a = m.M
	K5 = m.G1
	aBm = *(*int32)(unsafe.Add(a, uint32(K5)+uint32(_consts[1])))
	aBn = *(*int32)(unsafe.Add(a, uint32(K5)+uint32(_consts[229])))
	aBo = m.Env.PyDict_SetItem(m, aBm, aBn, hT)
	a = m.M
	if !(0 <= aBo) {
		k9 = 0
		y = d
		z = 388
		A = k9
		B = k9
		C = hT
		D = k9
		E = k9
		F = k9
		G = k9
		goto c
	}
	K6 = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < K6 {
		goto f8
	}
	K7 = K6 + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = K7
	if K7 != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
f8:
	K8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K8 {
		goto f9
	}
	K9 = K8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K9
	if K9 != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f9:
	aBp = m.G1
	aBq = *(*int32)(unsafe.Add(a, uint32(aBp)+uint32(_consts[24])))
	hU = Fn9144(m, aBq)
	a = m.M
	if hU == 0 {
		goto eM
	}
	ep = m.Env.PyDict_New(m)
	a = m.M
	if ep == 0 {
		b8 = b
		b9 = e
		ca = 606
		cb = hU
		goto s
	}
	La = 0
	Lb = m.G1
	aBr = *(*int32)(unsafe.Add(a, uint32(Lb)+uint32(_consts[275])))
	aBs = *(*int32)(unsafe.Add(a, uint32(Lb)+uint32(_consts[276])))
	aBt = m.Env.PyDict_SetItem(m, ep, aBr, aBs)
	a = m.M
	if aBt < La {
		ac3 = La
		goto eO
	}
	Lc = 0
	Ld = m.G1
	aBu = *(*int32)(unsafe.Add(a, uint32(Ld)+uint32(_consts[109])))
	aBv = *(*int32)(unsafe.Add(a, uint32(Ld)+uint32(_consts[66])))
	aBw = m.Env.PyDict_SetItem(m, ep, aBu, aBv)
	a = m.M
	if aBw < Lc {
		ac3 = Lc
		goto eO
	}
	vz = 0
	oL = m.G1
	aBx = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[277])))
	aBy = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[95])))
	aBz = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[1])))
	aBA = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[278])))
	hV = Fn9147(m, oL+904560, vz, aBx, vz, aBy, aBz, aBA)
	a = m.M
	if hV == 0 {
		oM = 0
		ac4 = oM
		ac5 = oM
		ac6 = oM
		ac7 = oM
		ac8 = oM
		ac9 = vz
		goto eN
	}
	aBB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hV)+76)) = ep
	oN = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < oN {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = oN + 1
	if oN == 1073741823 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = oN
	if oN != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hV
	la = Fn9148(m, hU, b+52, -2147483647)
	a = m.M
	Le = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < Le {
		goto ga
	}
	Lf = Le + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = Lf
	if Lf != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
ga:
	Lg = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < Lg {
		goto gb
	}
	Lh = Lg + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = Lh
	if Lh != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
gb:
	if la == 0 {
		goto eM
	}
	rP = 0
	Li = m.G1
	aBC = *(*int32)(unsafe.Add(a, uint32(Li)+uint32(_consts[1])))
	aBD = *(*int32)(unsafe.Add(a, uint32(Li)+uint32(_consts[277])))
	aBE = m.Env.PyDict_SetItem(m, aBC, aBD, la)
	a = m.M
	if !(rP <= aBE) {
		xY = la
		xZ = 606
		x0 = rP
		goto bh
	}
	Lj = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < Lj {
		goto gc
	}
	Lk = Lj + -1
	*(*int32)(unsafe.Add(a, uint32(la))) = Lk
	if Lk != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, la)
	a = m.M
gc:
	aBF = m.G1
	aBG = *(*int32)(unsafe.Add(a, uint32(aBF)+uint32(_consts[127])))
	lb = Fn9144(m, aBG)
	a = m.M
	if lb == 0 {
		f = b
		g = 1
		h = 611
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lb
	Ll = 611
	aU = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aU == 0 {
		vA = 0
		adu = lb
		adv = Ll
		adw = vA
		adx = vA
		ady = vA
		adz = rP
		goto et
	}
	Lm = *(*int32)(unsafe.Add(a, uint32(lb)))
	if 1073741823 < Lm {
		goto gd
	}
	Ln = Lm + -1
	*(*int32)(unsafe.Add(a, uint32(lb))) = Ln
	if Ln != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, lb)
	a = m.M
gd:
	Lo = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < Lo {
		goto pi
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = Lo + 1
pi:
	ce = Fn9151(m, aU)
	a = m.M
	if ce == 0 {
		Lp = 0
		acX = Ll
		acY = aU
		acZ = Lp
		ac0 = Lp
		ac1 = rP
		ac2 = aU
		goto eP
	}
	Lq = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < Lq {
		goto ge
	}
	Lr = Lq + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = Lr
	if Lr != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ge:
	cG = Fn9152(m, ce)
	a = m.M
	if cG == 0 {
		eF = 611
		eG = ce
		eH = aU
		goto C
	}
	rQ = 611
	vB = m.G1
	Ls = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[279])))
	aBH = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[95])))
	aBI = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[280])))
	eq = Fn9146(m, cG, ce, Ls, Ls, aBH, aBI)
	a = m.M
	if eq == 0 {
		acS = cG
		acT = rQ
		acU = ce
		acV = 0
		acW = aU
		goto eQ
	}
	if ce == aU {
		goto pj
	}
	aBJ = m.G1
	aBK = m.Env.PyDict_SetItemString(m, eq, aBJ+96764, aU)
	a = m.M
	if aBK < 0 {
		acN = cG
		acO = rQ
		acP = ce
		acQ = eq
		acR = aU
		goto eR
	}
pj:
	Lt = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < Lt {
		goto gf
	}
	Lu = Lt + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = Lu
	if Lu != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
gf:
	aBL = m.G1
	aBM = *(*int32)(unsafe.Add(a, uint32(aBL)+uint32(_consts[279])))
	hW = Fn9149(m, cG, aBM, ce, eq)
	a = m.M
	if hW == 0 {
		acI = cG
		acJ = rQ
		acK = ce
		acL = eq
		acM = 0
		goto eS
	}
	aBN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hW)
	a = m.M
	Lv = m.G1
	aBO = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[1])))
	aBP = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[279])))
	aBQ = m.Env.PyDict_SetItem(m, aBO, aBP, hW)
	a = m.M
	if !(0 <= aBQ) {
		ab = cG
		ac = rQ
		ad = ce
		ae = hW
		af = eq
		goto f
	}
	Lw = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < Lw {
		goto gg
	}
	Lx = Lw + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = Lx
	if Lx != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
gg:
	Ly = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < Ly {
		goto gh
	}
	Lz = Ly + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = Lz
	if Lz != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
gh:
	LA = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < LA {
		goto gi
	}
	LB = LA + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = LB
	if LB != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
gi:
	LC = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < LC {
		goto gj
	}
	LD = LC + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = LD
	if LD != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
gj:
	aBR = m.G1
	aBS = *(*int32)(unsafe.Add(a, uint32(aBR)+uint32(_consts[279])))
	lc = Fn9144(m, aBS)
	a = m.M
	if lc == 0 {
		f = b
		g = 1
		h = 636
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lc
	aV = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aV == 0 {
		aQ = 636
		aR = lc
		goto i
	}
	LE = *(*int32)(unsafe.Add(a, uint32(lc)))
	if 1073741823 < LE {
		goto gk
	}
	LF = LE + -1
	*(*int32)(unsafe.Add(a, uint32(lc))) = LF
	if LF != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, lc)
	a = m.M
gk:
	LG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < LG {
		goto pk
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = LG + 1
pk:
	rR = 636
	aW = Fn9151(m, aV)
	a = m.M
	if aW == 0 {
		oO = 0
		L = aV
		N = rR
		O = aV
		P = oO
		Q = oO
		R = oO
		S = oO
		T = oO
		goto d
	}
	LH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < LH {
		goto gl
	}
	LI = LH + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = LI
	if LI != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
gl:
	bX = Fn9152(m, aW)
	a = m.M
	if bX == 0 {
		acF = aV
		acG = rR
		acH = aW
		goto eT
	}
	vC = m.G1
	LJ = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[76])))
	aBT = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[95])))
	aBU = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[281])))
	ba = Fn9146(m, bX, aW, LJ, LJ, aBT, aBU)
	a = m.M
	if ba == 0 {
		acB = aV
		acC = rR
		acD = bX
		acE = aW
		goto eU
	}
	if aW == aV {
		goto pl
	}
	aBV = m.G1
	aBW = m.Env.PyDict_SetItemString(m, ba, aBV+96764, aV)
	a = m.M
	if aBW < 0 {
		p6 = aV
		p7 = rR
		p8 = bX
		p9 = aW
		qa = ba
		goto U
	}
pl:
	LK = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < LK {
		goto gm
	}
	LL = LK + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = LL
	if LL != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
gm:
	LM = 0
	vD = 643
	aBX = m.G1
	aBY = *(*int32)(unsafe.Add(a, uint32(aBX)+uint32(_consts[73])))
	hX = Fn9144(m, aBY)
	a = m.M
	if hX == 0 {
		U = vD
		V = bX
		W = aW
		X = ba
		Y = LM
		Z = 0
		goto e
	}
	aBZ = m.G1
	aRQ = *(*int64)(unsafe.Add(a, uint32(aBZ)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aRQ
	ld = Fn9145(m, b+48, 2)
	a = m.M
	if ld == 0 {
		LU = hX
		LV = LM
		goto pm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ld
	rS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rS
	aB0 = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(aB0)+uint32(_consts[283])))
	if hY == rS {
		xI = vD
		xJ = bX
		xK = aW
		xL = hX
		xM = ba
		xN = rS
		xO = ld
		goto bl
	}
	LN = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < LN {
		goto pn
	}
	*(*int32)(unsafe.Add(a, uint32(hY))) = LN + 1
pn:
	hZ = m.Env.PyObject_Vectorcall(m, hX, b+52, int32(-2147483648), hY)
	a = m.M
	LO = *(*int32)(unsafe.Add(a, uint32(ld)))
	if 1073741823 < LO {
		goto gn
	}
	LP = LO + -1
	*(*int32)(unsafe.Add(a, uint32(ld))) = LP
	if LP != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, ld)
	a = m.M
gn:
	LQ = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < LQ {
		goto gp
	}
	LR = LQ + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = LR
	if LR != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
gp:
	LS = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < LS {
		goto gq
	}
	LT = LS + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = LT
	if LT != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
gq:
	if hZ != 0 {
		goto po
	}
	LU = 0
	LV = rS
pm:
	xI = vD
	xJ = bX
	xK = aW
	xL = LU
	xM = ba
	xN = LV
	xO = 0
	goto bl
po:
	aB1 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	aB2 = m.G16
	aB3 = m.G1
	LW = *(*int32)(unsafe.Add(a, uint32(aB3)+uint32(_consts[128])))
	if aB1 != aB2 {
		goto pp
	}
	aB4 = m.Env.PyDict_SetItem(m, ba, LW, hZ)
	a = m.M
	LX = aB4
pq:
	LY = 0
	if LY <= LX {
		goto pr
	}
	tn = hZ
	to = 643
	tp = bX
	tq = ba
	tr = aW
	ts = LY
	goto ai
pp:
	aB5 = m.Env.PyObject_SetItem(m, ba, LW, hZ)
	a = m.M
	LX = aB5
	goto pq
pr:
	LZ = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < LZ {
		goto gr
	}
	L0 = LZ + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = L0
	if L0 != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
gr:
	aB6 = m.G1
	aB7 = *(*int32)(unsafe.Add(a, uint32(aB6)+uint32(_consts[76])))
	h0 = Fn9149(m, bX, aB7, aW, ba)
	a = m.M
	if h0 == 0 {
		L3 = 0
		U = 636
		V = bX
		W = aW
		X = ba
		Y = L3
		Z = L3
		goto e
	}
	aB8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h0)
	a = m.M
	L5 = 0
	L7 = m.G1
	aB9 = *(*int32)(unsafe.Add(a, uint32(L7)+uint32(_consts[1])))
	aCa = *(*int32)(unsafe.Add(a, uint32(L7)+uint32(_consts[76])))
	aCb = m.Env.PyDict_SetItem(m, aB9, aCa, h0)
	a = m.M
	if !(L5 <= aCb) {
		tn = h0
		to = 636
		tp = bX
		tq = ba
		tr = aW
		ts = L5
		goto ai
	}
	Ma = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < Ma {
		goto gs
	}
	Mb = Ma + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = Mb
	if Mb != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
gs:
	Mc = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Mc {
		goto gt
	}
	Md = Mc + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = Md
	if Md != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
gt:
	Me = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < Me {
		goto gu
	}
	Mf = Me + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = Mf
	if Mf != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
gu:
	Mg = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Mg {
		goto gv
	}
	Mh = Mg + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = Mh
	if Mh != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
gv:
	aCc = m.G1
	aCd = *(*int32)(unsafe.Add(a, uint32(aCc)+uint32(_consts[279])))
	le = Fn9144(m, aCd)
	a = m.M
	if le == 0 {
		f = b
		g = 1
		h = 646
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = le
	Mi = 0
	bb = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bb == 0 {
		oP = 0
		an = b
		ao = e
		ap = 646
		aq = oP
		ar = le
		as = oP
		at = oP
		au = Mi
		av = oP
		aw = oP
		goto h
	}
	Mj = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < Mj {
		goto gw
	}
	Mk = Mj + -1
	*(*int32)(unsafe.Add(a, uint32(le))) = Mk
	if Mk != 0 {
		goto gw
	}
	m.Env.X_Py_Dealloc(m, le)
	a = m.M
gw:
	Ml = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < Ml {
		goto ps
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = Ml + 1
ps:
	aK = Fn9151(m, bb)
	a = m.M
	if aK == 0 {
		te = 646
		p5 = bb
		tf = Mi
		goto ak
	}
	Mm = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < Mm {
		goto gx
	}
	Mn = Mm + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = Mn
	if Mn != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
gx:
	bO = Fn9152(m, aK)
	a = m.M
	if bO == 0 {
		ta = 646
		tb = bb
		tc = aK
		goto al
	}
	vE = m.G1
	Mo = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[70])))
	aCe = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[95])))
	aCf = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[284])))
	aX = Fn9146(m, bO, aK, Mo, Mo, aCe, aCf)
	a = m.M
	if aX == 0 {
		Mp = 0
		U = 646
		V = bb
		W = bO
		X = aK
		Y = Mp
		Z = Mp
		goto e
	}
	if aK == bb {
		goto pt
	}
	Mq = 0
	aCg = m.G1
	aCh = m.Env.PyDict_SetItemString(m, aX, aCg+96764, bb)
	a = m.M
	if !(Mq <= aCh) {
		tn = aX
		to = 646
		tp = bb
		tq = aK
		tr = bO
		ts = Mq
		goto ai
	}
pt:
	Mr = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < Mr {
		goto gy
	}
	Ms = Mr + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = Ms
	if Ms != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
gy:
	oQ = 724
	aCi = m.G1
	aCj = *(*int32)(unsafe.Add(a, uint32(aCi)+uint32(_consts[73])))
	h1 = Fn9144(m, aCj)
	a = m.M
	if h1 == 0 {
		ti = aX
		tj = oQ
		tk = aK
		tl = bO
		goto aj
	}
	aCk = m.G1
	aRR = *(*int64)(unsafe.Add(a, uint32(aCk)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aRR
	lf = Fn9145(m, b+48, 2)
	a = m.M
	if lf == 0 {
		h2 = 0
		i = aX
		j = b
		k = e
		l = oQ
		n = h1
		o = h2
		p = h2
		q = h2
		r = aK
		s = bO
		t = h2
		u = h2
		v = h2
		w = h2
		goto b
	}
	vF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lf
	Mt = m.G1
	aCl = *(*int32)(unsafe.Add(a, uint32(Mt)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aCl
	h3 = *(*int32)(unsafe.Add(a, uint32(Mt)+uint32(_consts[285])))
	if h3 == 0 {
		xA = aX
		xB = oQ
		xC = h1
		xD = aK
		xE = bO
		xF = lf
		xG = vF
		goto bm
	}
	Mu = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < Mu {
		goto pu
	}
	*(*int32)(unsafe.Add(a, uint32(h3))) = Mu + 1
pu:
	h4 = m.Env.PyObject_Vectorcall(m, h1, b+52, int32(-2147483648), h3)
	a = m.M
	Mv = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < Mv {
		goto gz
	}
	Mw = Mv + -1
	*(*int32)(unsafe.Add(a, uint32(lf))) = Mw
	if Mw != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, lf)
	a = m.M
gz:
	Mx = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < Mx {
		goto gA
	}
	My = Mx + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = My
	if My != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
gA:
	Mz = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < Mz {
		goto gB
	}
	MA = Mz + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = MA
	if MA != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
gB:
	if h4 == 0 {
		acv = aX
		acw = oQ
		acx = aK
		acy = bO
		acz = vF
		goto eV
	}
	aCm = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	aCn = m.G16
	aCo = m.G1
	MB = *(*int32)(unsafe.Add(a, uint32(aCo)+uint32(_consts[128])))
	if aCm != aCn {
		goto pv
	}
	aCp = m.Env.PyDict_SetItem(m, aX, MB, h4)
	a = m.M
	MC = aCp
pw:
	if 0 <= MC {
		goto px
	}
	rT = 0
	y = aX
	z = oQ
	A = h4
	B = aK
	C = bO
	D = rT
	E = rT
	F = rT
	G = rT
	goto c
pv:
	aCq = m.Env.PyObject_SetItem(m, aX, MB, h4)
	a = m.M
	MC = aCq
	goto pw
px:
	MD = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < MD {
		goto gC
	}
	ME = MD + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = ME
	if ME != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
gC:
	MF = 646
	aCr = m.G1
	aCs = *(*int32)(unsafe.Add(a, uint32(aCr)+uint32(_consts[70])))
	h5 = Fn9149(m, bO, aCs, aK, aX)
	a = m.M
	if h5 == 0 {
		oR = 0
		y = aX
		z = MF
		A = oR
		B = aK
		C = bO
		D = oR
		E = oR
		F = oR
		G = oR
		goto c
	}
	aCt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h5)
	a = m.M
	MG = m.G1
	aCu = *(*int32)(unsafe.Add(a, uint32(MG)+uint32(_consts[1])))
	aCv = *(*int32)(unsafe.Add(a, uint32(MG)+uint32(_consts[70])))
	aCw = m.Env.PyDict_SetItem(m, aCu, aCv, h5)
	a = m.M
	if !(0 <= aCw) {
		rU = 0
		y = aX
		z = MF
		A = h5
		B = aK
		C = bO
		D = rU
		E = rU
		F = rU
		G = rU
		goto c
	}
	MH = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < MH {
		goto gD
	}
	MI = MH + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = MI
	if MI != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
gD:
	MJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < MJ {
		goto gE
	}
	MK = MJ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = MK
	if MK != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
gE:
	ML = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ML {
		goto gF
	}
	MM = ML + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = MM
	if MM != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
gF:
	MN = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < MN {
		goto gG
	}
	MO = MN + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = MO
	if MO != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
gG:
	aCx = m.G1
	aCy = *(*int32)(unsafe.Add(a, uint32(aCx)+uint32(_consts[279])))
	lg = Fn9144(m, aCy)
	a = m.M
	if lg == 0 {
		f = b
		g = 1
		h = 727
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lg
	bc = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bc == 0 {
		b8 = b
		b9 = e
		ca = 727
		cb = lg
		goto s
	}
	MP = *(*int32)(unsafe.Add(a, uint32(lg)))
	if 1073741823 < MP {
		goto gH
	}
	MQ = MP + -1
	*(*int32)(unsafe.Add(a, uint32(lg))) = MQ
	if MQ != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, lg)
	a = m.M
gH:
	MR = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < MR {
		goto py
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = MR + 1
py:
	aY = Fn9151(m, bc)
	a = m.M
	if aY == 0 {
		s7 = 727
		p4 = bc
		s8 = 0
		goto am
	}
	MS = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < MS {
		goto gI
	}
	MT = MS + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = MT
	if MT != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
gI:
	bY = Fn9152(m, aY)
	a = m.M
	if bY == 0 {
		ti = aY
		tj = 727
		tk = 0
		tl = bc
		goto aj
	}
	vG = m.G1
	MU = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[72])))
	aCz = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[95])))
	aCA = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[286])))
	bd = Fn9146(m, bY, aY, MU, MU, aCz, aCA)
	a = m.M
	if bd == 0 {
		ti = aY
		tj = 727
		tk = bY
		tl = bc
		goto aj
	}
	if aY == bc {
		goto pz
	}
	aCB = m.G1
	aCC = m.Env.PyDict_SetItemString(m, bd, aCB+96764, bc)
	a = m.M
	if !(0 <= aCC) {
		bE = aY
		bF = 727
		bG = bd
		bH = bY
		bI = bc
		goto k
	}
pz:
	MV = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < MV {
		goto gJ
	}
	MW = MV + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = MW
	if MW != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
gJ:
	rV = 734
	aCD = m.G1
	aCE = *(*int32)(unsafe.Add(a, uint32(aCD)+uint32(_consts[73])))
	h6 = Fn9144(m, aCE)
	a = m.M
	if h6 != 0 {
		goto nE
	}
	MX = aY
	MY = rV
	MZ = bd
	M0 = bY
	goto nD
nF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lh
	M1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = M1
	aCG = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(aCG)+uint32(_consts[283])))
	if h8 != 0 {
		goto pA
	}
	Na = h6
	Nb = lh
pB:
	Nc = 0
	e2 = aY
	e3 = rV
	e4 = Na
	e5 = bd
	e6 = bY
	e7 = Nb
	e8 = M1
	e9 = Nc
	fa = Nc
	goto A
pC:
	aCH = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	aCI = m.G16
	aCJ = m.G1
	Nd = *(*int32)(unsafe.Add(a, uint32(aCJ)+uint32(_consts[128])))
	if aCH != aCI {
		goto pD
	}
	aCK = m.Env.PyDict_SetItem(m, bd, Nd, h9)
	a = m.M
	Ne = aCK
pE:
	if 0 <= Ne {
		goto pF
	}
	rX = 0
	y = aY
	z = rV
	A = bd
	B = bY
	C = h9
	D = rX
	E = rX
	F = rX
	G = rX
	goto c
pA:
	M2 = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < M2 {
		goto pG
	}
	*(*int32)(unsafe.Add(a, uint32(h8))) = M2 + 1
pG:
	h9 = m.Env.PyObject_Vectorcall(m, h6, b+52, int32(-2147483648), h8)
	a = m.M
	M3 = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < M3 {
		goto gK
	}
	M4 = M3 + -1
	*(*int32)(unsafe.Add(a, uint32(lh))) = M4
	if M4 != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, lh)
	a = m.M
gK:
	M5 = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < M5 {
		goto gL
	}
	M6 = M5 + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = M6
	if M6 != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
gL:
	M7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < M7 {
		goto gM
	}
	M8 = M7 + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = M8
	if M8 != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
gM:
	if h9 != 0 {
		goto pC
	}
	M9 = 0
	Na = M9
	Nb = M9
	goto pB
pD:
	aCL = m.Env.PyObject_SetItem(m, bd, Nd, h9)
	a = m.M
	Ne = aCL
	goto pE
pF:
	Nf = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < Nf {
		goto gN
	}
	Ng = Nf + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = Ng
	if Ng != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
gN:
	aCM = m.G1
	aCN = *(*int32)(unsafe.Add(a, uint32(aCM)+uint32(_consts[72])))
	ia = Fn9149(m, bY, aCN, aY, bd)
	a = m.M
	if ia == 0 {
		xQ = aY
		xR = 727
		xS = bd
		xT = bY
		xU = 0
		goto bk
	}
	aCO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ia)
	a = m.M
	Nh = m.G1
	aCP = *(*int32)(unsafe.Add(a, uint32(Nh)+uint32(_consts[1])))
	aCQ = *(*int32)(unsafe.Add(a, uint32(Nh)+uint32(_consts[72])))
	aCR = m.Env.PyDict_SetItem(m, aCP, aCQ, ia)
	a = m.M
	if !(0 <= aCR) {
		rY = 0
		y = aY
		z = 727
		A = bd
		B = bY
		C = ia
		D = rY
		E = rY
		F = rY
		G = rY
		goto c
	}
	Ni = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < Ni {
		goto gO
	}
	Nj = Ni + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = Nj
	if Nj != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
gO:
	Nk = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < Nk {
		goto gP
	}
	Nl = Nk + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = Nl
	if Nl != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
gP:
	Nm = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < Nm {
		goto gQ
	}
	Nn = Nm + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = Nn
	if Nn != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
gQ:
	No = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < No {
		goto gR
	}
	Np = No + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = Np
	if Np != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
gR:
	aCS = m.G1
	aCT = *(*int32)(unsafe.Add(a, uint32(aCS)+uint32(_consts[279])))
	li = Fn9144(m, aCT)
	a = m.M
	if li == 0 {
		f = b
		g = 1
		h = 737
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = li
	Nq = 737
	be = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if be == 0 {
		cq = li
		cr = Nq
		goto u
	}
	Nr = *(*int32)(unsafe.Add(a, uint32(li)))
	if 1073741823 < Nr {
		goto gS
	}
	Ns = Nr + -1
	*(*int32)(unsafe.Add(a, uint32(li))) = Ns
	if Ns != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, li)
	a = m.M
gS:
	Nt = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Nt {
		goto pH
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = Nt + 1
pH:
	aL = Fn9151(m, be)
	a = m.M
	if aL == 0 {
		s6 = Nq
		p3 = be
		goto an
	}
	Nu = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Nu {
		goto gT
	}
	Nv = Nu + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = Nv
	if Nv != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
gT:
	bP = Fn9152(m, aL)
	a = m.M
	if bP == 0 {
		eF = 737
		eG = aL
		eH = be
		goto C
	}
	vH = m.G1
	Nw = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[71])))
	aCU = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[95])))
	aCV = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[287])))
	aZ = Fn9146(m, bP, aL, Nw, Nw, aCU, aCV)
	a = m.M
	if aZ == 0 {
		acS = bP
		acT = 737
		acU = aL
		acV = 0
		acW = be
		goto eQ
	}
	if aL == be {
		goto pI
	}
	aCW = m.G1
	aCX = m.Env.PyDict_SetItemString(m, aZ, aCW+96764, be)
	a = m.M
	if !(0 <= aCX) {
		acN = bP
		acO = 737
		acP = aL
		acQ = aZ
		acR = be
		goto eR
	}
pI:
	Nx = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Nx {
		goto gU
	}
	Ny = Nx + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = Ny
	if Ny != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
gU:
	oS = 745
	aCY = m.G1
	aCZ = *(*int32)(unsafe.Add(a, uint32(aCY)+uint32(_consts[73])))
	ib = Fn9144(m, aCZ)
	a = m.M
	if ib == 0 {
		acB = bP
		acC = oS
		acD = aL
		acE = aZ
		goto eU
	}
	aC0 = m.G1
	aRT = *(*int64)(unsafe.Add(a, uint32(aC0)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aRT
	lj = Fn9145(m, b+48, 2)
	a = m.M
	if lj == 0 {
		rZ = 0
		y = bP
		z = oS
		A = aL
		B = rZ
		C = aZ
		D = rZ
		E = rZ
		F = rZ
		G = ib
		goto c
	}
	vI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vI
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lj
	Nz = m.G1
	aC1 = *(*int32)(unsafe.Add(a, uint32(Nz)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC1
	ic = *(*int32)(unsafe.Add(a, uint32(Nz)+uint32(_consts[285])))
	if ic == 0 {
		acn = bP
		aco = oS
		acp = aL
		acq = vI
		acr = aZ
		acs = lj
		act = ib
		goto eW
	}
	NA = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < NA {
		goto pJ
	}
	*(*int32)(unsafe.Add(a, uint32(ic))) = NA + 1
pJ:
	id = m.Env.PyObject_Vectorcall(m, ib, b+52, int32(-2147483648), ic)
	a = m.M
	NB = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < NB {
		goto gV
	}
	NC = NB + -1
	*(*int32)(unsafe.Add(a, uint32(lj))) = NC
	if NC != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, lj)
	a = m.M
gV:
	ND = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < ND {
		goto gW
	}
	NE = ND + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = NE
	if NE != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
gW:
	NF = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < NF {
		goto gX
	}
	NG = NF + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = NG
	if NG != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
gX:
	if id == 0 {
		by = bP
		bz = oS
		bA = aL
		bB = vI
		bC = aZ
		bD = 0
		goto l
	}
	aC2 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	aC3 = m.G16
	aC4 = m.G1
	NH = *(*int32)(unsafe.Add(a, uint32(aC4)+uint32(_consts[128])))
	if aC2 != aC3 {
		goto pK
	}
	aC5 = m.Env.PyDict_SetItem(m, aZ, NH, id)
	a = m.M
	NI = aC5
pL:
	if 0 <= NI {
		goto pM
	}
	ab = bP
	ac = oS
	ad = aL
	ae = id
	af = aZ
	goto f
pK:
	aC6 = m.Env.PyObject_SetItem(m, aZ, NH, id)
	a = m.M
	NI = aC6
	goto pL
pM:
	NJ = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < NJ {
		goto gY
	}
	NK = NJ + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = NK
	if NK != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
gY:
	aC7 = m.G1
	aC8 = *(*int32)(unsafe.Add(a, uint32(aC7)+uint32(_consts[71])))
	ie = Fn9149(m, bP, aC8, aL, aZ)
	a = m.M
	if ie == 0 {
		acI = bP
		acJ = 737
		acK = aL
		acL = aZ
		acM = 0
		goto eS
	}
	aC9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ie)
	a = m.M
	NL = m.G1
	aDa = *(*int32)(unsafe.Add(a, uint32(NL)+uint32(_consts[1])))
	aDb = *(*int32)(unsafe.Add(a, uint32(NL)+uint32(_consts[71])))
	aDc = m.Env.PyDict_SetItem(m, aDa, aDb, ie)
	a = m.M
	if !(0 <= aDc) {
		ab = bP
		ac = 737
		ad = aL
		ae = ie
		af = aZ
		goto f
	}
	NM = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < NM {
		goto gZ
	}
	NN = NM + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = NN
	if NN != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
gZ:
	NO = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < NO {
		goto g0
	}
	NP = NO + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = NP
	if NP != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
g0:
	NQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < NQ {
		goto g1
	}
	NR = NQ + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = NR
	if NR != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
g1:
	NS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < NS {
		goto g2
	}
	NT = NS + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = NT
	if NT != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
g2:
	aDd = m.G1
	aDe = *(*int32)(unsafe.Add(a, uint32(aDd)+uint32(_consts[279])))
	lk = Fn9144(m, aDe)
	a = m.M
	if lk == 0 {
		f = b
		g = 1
		h = 748
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lk
	bf = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bf == 0 {
		aQ = 748
		aR = lk
		goto i
	}
	NU = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < NU {
		goto g3
	}
	NV = NU + -1
	*(*int32)(unsafe.Add(a, uint32(lk))) = NV
	if NV != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, lk)
	a = m.M
g3:
	NW = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < NW {
		goto pN
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = NW + 1
pN:
	r0 = 748
	a0 = Fn9151(m, bf)
	a = m.M
	if a0 == 0 {
		p1 = bf
		s5 = r0
		goto ao
	}
	NX = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < NX {
		goto g4
	}
	NY = NX + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = NY
	if NY != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
g4:
	bZ = Fn9152(m, a0)
	a = m.M
	if bZ == 0 {
		acF = bf
		acG = r0
		acH = a0
		goto eT
	}
	vJ = m.G1
	NZ = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[69])))
	aDf = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[95])))
	aDg = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[288])))
	bg = Fn9146(m, bZ, a0, NZ, NZ, aDf, aDg)
	a = m.M
	if bg == 0 {
		l1 = bf
		l2 = r0
		l3 = bZ
		l4 = a0
		goto P
	}
	if a0 == bf {
		goto pO
	}
	aDh = m.G1
	aDi = m.Env.PyDict_SetItemString(m, bg, aDh+96764, bf)
	a = m.M
	if aDi < 0 {
		p6 = bf
		p7 = r0
		p8 = bZ
		p9 = a0
		qa = bg
		goto U
	}
pO:
	N0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < N0 {
		goto g5
	}
	N1 = N0 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = N1
	if N1 != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
g5:
	aDj = m.G1
	aDk = *(*int32)(unsafe.Add(a, uint32(aDj)+uint32(_consts[73])))
	ig = Fn9144(m, aDk)
	a = m.M
	if ig == 0 {
		N2 = 0
		U = 754
		V = bZ
		W = a0
		X = bg
		Y = N2
		Z = N2
		goto e
	}
	aDl = m.G1
	aDm = *(*int32)(unsafe.Add(a, uint32(aDl)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aDm
	ll = Fn9145(m, b+48, 1)
	a = m.M
	if ll == 0 {
		oT = 0
		tR = b
		tS = e
		tT = 754
		tU = ig
		tV = oT
		tW = bZ
		tX = a0
		tY = oT
		tZ = oT
		t0 = bg
		t1 = oT
		t2 = oT
		goto ls
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ll
	vK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vK
	aDn = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(aDn)+uint32(_consts[283])))
	if ih == vK {
		Ob = ig
		Oc = ll
		goto pP
	}
	N3 = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < N3 {
		goto pQ
	}
	*(*int32)(unsafe.Add(a, uint32(ih))) = N3 + 1
pQ:
	ii = m.Env.PyObject_Vectorcall(m, ig, b+52, int32(-2147483648), ih)
	a = m.M
	N4 = *(*int32)(unsafe.Add(a, uint32(ll)))
	if 1073741823 < N4 {
		goto g6
	}
	N5 = N4 + -1
	*(*int32)(unsafe.Add(a, uint32(ll))) = N5
	if N5 != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, ll)
	a = m.M
g6:
	N6 = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < N6 {
		goto g7
	}
	N7 = N6 + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = N7
	if N7 != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
g7:
	N8 = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < N8 {
		goto g8
	}
	N9 = N8 + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = N9
	if N9 != 0 {
		goto g8
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
g8:
	if ii != 0 {
		goto pR
	}
	Oa = 0
	Ob = Oa
	Oc = Oa
pP:
	acg = 754
	ach = Ob
	aci = vK
	acj = bZ
	ack = a0
	acl = bg
	acm = Oc
	goto eX
pR:
	aDo = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	aDp = m.G16
	aDq = m.G1
	Od = *(*int32)(unsafe.Add(a, uint32(aDq)+uint32(_consts[128])))
	if aDo != aDp {
		goto pS
	}
	aDr = m.Env.PyDict_SetItem(m, bg, Od, ii)
	a = m.M
	Oe = aDr
pT:
	Of = 0
	if Of <= Oe {
		goto pU
	}
	by = ii
	bz = 754
	bA = bZ
	bB = bg
	bC = a0
	bD = Of
	goto l
pS:
	aDs = m.Env.PyObject_SetItem(m, bg, Od, ii)
	a = m.M
	Oe = aDs
	goto pT
pU:
	Og = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < Og {
		goto g9
	}
	Oh = Og + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = Oh
	if Oh != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
g9:
	aDt = m.G1
	aDu = *(*int32)(unsafe.Add(a, uint32(aDt)+uint32(_consts[69])))
	ij = Fn9149(m, bZ, aDu, a0, bg)
	a = m.M
	if ij == 0 {
		Oi = 0
		U = 748
		V = bZ
		W = a0
		X = bg
		Y = Oi
		Z = Oi
		goto e
	}
	aDv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ij)
	a = m.M
	Oj = 0
	Ok = m.G1
	aDw = *(*int32)(unsafe.Add(a, uint32(Ok)+uint32(_consts[1])))
	aDx = *(*int32)(unsafe.Add(a, uint32(Ok)+uint32(_consts[69])))
	aDy = m.Env.PyDict_SetItem(m, aDw, aDx, ij)
	a = m.M
	if !(Oj <= aDy) {
		by = ij
		bz = 748
		bA = bZ
		bB = bg
		bC = a0
		bD = Oj
		goto l
	}
	Ol = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < Ol {
		goto ha
	}
	Om = Ol + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = Om
	if Om != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
ha:
	On = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < On {
		goto hb
	}
	Oo = On + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = Oo
	if Oo != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
hb:
	Op = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < Op {
		goto hc
	}
	Oq = Op + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = Oq
	if Oq != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
hc:
	Or = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Or {
		goto hd
	}
	Os = Or + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = Os
	if Os != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
hd:
	aDz = m.G1
	aDA = *(*int32)(unsafe.Add(a, uint32(aDz)+uint32(_consts[279])))
	lm = Fn9144(m, aDA)
	a = m.M
	if lm == 0 {
		f = b
		g = 1
		h = 757
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lm
	Ot = 0
	bh = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bh == 0 {
		oU = 0
		an = b
		ao = e
		ap = 757
		aq = oU
		ar = lm
		as = oU
		at = oU
		au = Ot
		av = oU
		aw = oU
		goto h
	}
	Ou = *(*int32)(unsafe.Add(a, uint32(lm)))
	if 1073741823 < Ou {
		goto he
	}
	Ov = Ou + -1
	*(*int32)(unsafe.Add(a, uint32(lm))) = Ov
	if Ov != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, lm)
	a = m.M
he:
	Ow = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Ow {
		goto pV
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = Ow + 1
pV:
	aM = Fn9151(m, bh)
	a = m.M
	if aM == 0 {
		te = 757
		p5 = bh
		tf = Ot
		goto ak
	}
	Ox = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Ox {
		goto hf
	}
	Oy = Ox + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = Oy
	if Oy != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
hf:
	bQ = Fn9152(m, aM)
	a = m.M
	if bQ == 0 {
		ta = 757
		tb = bh
		tc = aM
		goto al
	}
	vL = m.G1
	Oz = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[290])))
	aDB = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[95])))
	aDC = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[291])))
	a1 = Fn9146(m, bQ, aM, Oz, Oz, aDB, aDC)
	a = m.M
	if a1 == 0 {
		OA = 0
		U = 757
		V = bh
		W = bQ
		X = aM
		Y = OA
		Z = OA
		goto e
	}
	if aM == bh {
		goto pW
	}
	OB = 0
	aDD = m.G1
	aDE = m.Env.PyDict_SetItemString(m, a1, aDD+96764, bh)
	a = m.M
	if !(OB <= aDE) {
		by = a1
		bz = 757
		bA = bh
		bB = aM
		bC = bQ
		bD = OB
		goto l
	}
pW:
	OC = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < OC {
		goto hg
	}
	OD = OC + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = OD
	if OD != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
hg:
	oV = 764
	aDF = m.G1
	aDG = *(*int32)(unsafe.Add(a, uint32(aDF)+uint32(_consts[73])))
	ik = Fn9144(m, aDG)
	a = m.M
	if ik == 0 {
		eB = a1
		eC = oV
		eD = aM
		eE = bQ
		goto D
	}
	aDH = m.G1
	aDI = *(*int32)(unsafe.Add(a, uint32(aDH)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aDI
	ln = Fn9145(m, b+48, 1)
	a = m.M
	if ln == 0 {
		il = 0
		i = a1
		j = b
		k = e
		l = oV
		n = il
		o = ik
		p = il
		q = il
		r = aM
		s = bQ
		t = il
		u = il
		v = il
		w = il
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ln
	vM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vM
	aDJ = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(aDJ)+uint32(_consts[283])))
	if im == 0 {
		xq = a1
		xr = oV
		xs = ik
		xt = aM
		xu = bQ
		xv = ln
		xw = vM
		goto bn
	}
	OE = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < OE {
		goto pX
	}
	*(*int32)(unsafe.Add(a, uint32(im))) = OE + 1
pX:
	in = m.Env.PyObject_Vectorcall(m, ik, b+52, int32(-2147483648), im)
	a = m.M
	OF = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < OF {
		goto hh
	}
	OG = OF + -1
	*(*int32)(unsafe.Add(a, uint32(ln))) = OG
	if OG != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, ln)
	a = m.M
hh:
	OH = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < OH {
		goto hi
	}
	OI = OH + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = OI
	if OI != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
hi:
	OJ = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < OJ {
		goto hj
	}
	OK = OJ + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = OK
	if OK != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
hj:
	if in == 0 {
		aca = a1
		acb = oV
		acc = aM
		acd = bQ
		ace = vM
		goto eY
	}
	aDK = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	aDL = m.G16
	aDM = m.G1
	OL = *(*int32)(unsafe.Add(a, uint32(aDM)+uint32(_consts[128])))
	if aDK != aDL {
		goto pY
	}
	aDN = m.Env.PyDict_SetItem(m, a1, OL, in)
	a = m.M
	OM = aDN
pZ:
	if 0 <= OM {
		goto p0
	}
	r1 = 0
	y = a1
	z = oV
	A = in
	B = aM
	C = bQ
	D = r1
	E = r1
	F = r1
	G = r1
	goto c
pY:
	aDO = m.Env.PyObject_SetItem(m, a1, OL, in)
	a = m.M
	OM = aDO
	goto pZ
p0:
	ON = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < ON {
		goto hk
	}
	OO = ON + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = OO
	if OO != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
hk:
	OP = 757
	aDP = m.G1
	aDQ = *(*int32)(unsafe.Add(a, uint32(aDP)+uint32(_consts[290])))
	io = Fn9149(m, bQ, aDQ, aM, a1)
	a = m.M
	if io == 0 {
		s1 = a1
		s2 = OP
		s3 = aM
		s4 = bQ
		goto ap
	}
	aDR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, io)
	a = m.M
	OQ = m.G1
	aDS = *(*int32)(unsafe.Add(a, uint32(OQ)+uint32(_consts[1])))
	aDT = *(*int32)(unsafe.Add(a, uint32(OQ)+uint32(_consts[290])))
	aDU = m.Env.PyDict_SetItem(m, aDS, aDT, io)
	a = m.M
	if !(0 <= aDU) {
		r2 = 0
		y = a1
		z = OP
		A = io
		B = aM
		C = bQ
		D = r2
		E = r2
		F = r2
		G = r2
		goto c
	}
	OR = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < OR {
		goto hl
	}
	OS = OR + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = OS
	if OS != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
hl:
	OT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < OT {
		goto hm
	}
	OU = OT + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = OU
	if OU != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
hm:
	OV = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < OV {
		goto hn
	}
	OW = OV + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = OW
	if OW != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
hn:
	OX = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < OX {
		goto ho
	}
	OY = OX + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = OY
	if OY != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ho:
	aDV = m.G1
	aDW = *(*int32)(unsafe.Add(a, uint32(aDV)+uint32(_consts[229])))
	lo = Fn9144(m, aDW)
	a = m.M
	if lo == 0 {
		f = b
		g = 1
		h = 767
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lo
	bi = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bi == 0 {
		b8 = b
		b9 = e
		ca = 767
		cb = lo
		goto s
	}
	OZ = *(*int32)(unsafe.Add(a, uint32(lo)))
	if 1073741823 < OZ {
		goto hp
	}
	O0 = OZ + -1
	*(*int32)(unsafe.Add(a, uint32(lo))) = O0
	if O0 != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, lo)
	a = m.M
hp:
	O1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < O1 {
		goto p1
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = O1 + 1
p1:
	ax = Fn9151(m, bi)
	a = m.M
	if ax == 0 {
		s7 = 767
		p4 = bi
		s8 = 0
		goto am
	}
	O2 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < O2 {
		goto hq
	}
	O3 = O2 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = O3
	if O3 != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
hq:
	aE = Fn9152(m, ax)
	a = m.M
	if aE == 0 {
		eB = ax
		eC = 767
		eD = 0
		eE = bi
		goto D
	}
	vN = m.G1
	O4 = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[80])))
	aDX = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[95])))
	aDY = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[293])))
	ai = Fn9146(m, aE, ax, O4, O4, aDX, aDY)
	a = m.M
	if ai == 0 {
		eB = ax
		eC = 767
		eD = aE
		eE = bi
		goto D
	}
	if ax == bi {
		goto p2
	}
	aDZ = m.G1
	aD0 = m.Env.PyDict_SetItemString(m, ai, aDZ+96764, bi)
	a = m.M
	if !(0 <= aD0) {
		ab = ax
		ac = 767
		ad = ai
		ae = aE
		af = bi
		goto f
	}
p2:
	O5 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < O5 {
		goto hr
	}
	O6 = O5 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = O6
	if O6 != 0 {
		goto hr
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
hr:
	vO = 0
	r3 = 827
	aD1 = m.G1
	aD2 = *(*int32)(unsafe.Add(a, uint32(aD1)+uint32(_consts[73])))
	ip = Fn9144(m, aD2)
	a = m.M
	if ip == vO {
		ab = ax
		ac = r3
		ad = ai
		ae = aE
		af = vO
		goto f
	}
	oW = m.G1
	aRU = *(*int64)(unsafe.Add(a, uint32(oW)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aRU
	aD3 = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD3
	aRV = *(*int64)(unsafe.Add(a, uint32(oW)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aRV
	aRW = *(*int64)(unsafe.Add(a, uint32(oW)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = aRW
	aRX = *(*int64)(unsafe.Add(a, uint32(oW)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = aRX
	lp = Fn9145(m, b+48, 9)
	a = m.M
	if lp == 0 {
		by = ax
		bz = 829
		bA = ai
		bB = aE
		bC = vO
		bD = ip
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lp
	aD4 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD4
	vP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vP
	aD5 = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(aD5)+uint32(_consts[299])))
	if iq == 0 {
		L = ax
		N = r3
		O = ai
		P = aE
		Q = lp
		R = vP
		S = 0
		T = ip
		goto d
	}
	O7 = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < O7 {
		goto p3
	}
	*(*int32)(unsafe.Add(a, uint32(iq))) = O7 + 1
p3:
	ir = m.Env.PyObject_Vectorcall(m, ip, b+52, int32(-2147483648), iq)
	a = m.M
	O8 = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < O8 {
		goto hs
	}
	O9 = O8 + -1
	*(*int32)(unsafe.Add(a, uint32(lp))) = O9
	if O9 != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, lp)
	a = m.M
hs:
	Pa = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < Pa {
		goto ht
	}
	Pb = Pa + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = Pb
	if Pb != 0 {
		goto ht
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
ht:
	Pc = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < Pc {
		goto hu
	}
	Pd = Pc + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = Pd
	if Pd != 0 {
		goto hu
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
hu:
	if ir == 0 {
		vQ = 0
		L = ax
		N = r3
		O = ai
		P = aE
		Q = vQ
		R = vP
		S = vQ
		T = vQ
		goto d
	}
	aD6 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aD7 = m.G16
	aD8 = m.G1
	Pe = *(*int32)(unsafe.Add(a, uint32(aD8)+uint32(_consts[128])))
	if aD6 != aD7 {
		goto p4
	}
	aD9 = m.Env.PyDict_SetItem(m, ai, Pe, ir)
	a = m.M
	Pf = aD9
p5:
	if 0 <= Pf {
		goto p6
	}
	r4 = 0
	y = ax
	z = r3
	A = ai
	B = aE
	C = ir
	D = r4
	E = r4
	F = r4
	G = r4
	goto c
p4:
	aEa = m.Env.PyObject_SetItem(m, ai, Pe, ir)
	a = m.M
	Pf = aEa
	goto p5
p6:
	Pg = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < Pg {
		goto hv
	}
	Ph = Pg + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = Ph
	if Ph != 0 {
		goto hv
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
hv:
	r5 = 842
	f5 = m.Env.PyDict_New(m)
	a = m.M
	if f5 == 0 {
		jJ = ax
		jK = r5
		jL = ai
		jM = aE
		jN = 0
		goto O
	}
	Pi = m.G1
	aEb = *(*int32)(unsafe.Add(a, uint32(Pi)+uint32(_consts[109])))
	aEc = *(*int32)(unsafe.Add(a, uint32(Pi)+uint32(_consts[137])))
	aEd = m.Env.PyDict_SetItem(m, f5, aEb, aEc)
	a = m.M
	if aEd < 0 {
		goto eZ
	}
	oX = m.G1
	vR = 0
	aEe = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[300])))
	aEf = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[95])))
	aEg = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[1])))
	aEh = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[301])))
	is = Fn9147(m, oX+904576, vR, aEe, vR, aEf, aEg, aEh)
	a = m.M
	if is == vR {
		goto eZ
	}
	aEi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, is)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(is)+76)) = f5
	oY = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < oY {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(f5))) = oY + 1
	if oY == 1073741823 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(f5))) = oY
	if oY != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aEj = m.G1
	aEk = *(*int32)(unsafe.Add(a, uint32(aEj)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = is
	it = Fn9148(m, aEk, b+52, -2147483647)
	a = m.M
	Pj = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < Pj {
		goto hw
	}
	Pk = Pj + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = Pk
	if Pk != 0 {
		goto hw
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
hw:
	if it == 0 {
		lW = ax
		lX = r5
		lY = ai
		lZ = aE
		goto Q
	}
	aEl = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aEm = m.G16
	aEn = m.G1
	Pl = *(*int32)(unsafe.Add(a, uint32(aEn)+uint32(_consts[149])))
	if aEl != aEm {
		goto p7
	}
	aEo = m.Env.PyDict_SetItem(m, ai, Pl, it)
	a = m.M
	Pm = aEo
p8:
	if 0 <= Pm {
		goto p9
	}
	r6 = 0
	y = ax
	z = r5
	A = ai
	B = aE
	C = it
	D = r6
	E = r6
	F = r6
	G = r6
	goto c
p7:
	aEp = m.Env.PyObject_SetItem(m, ai, Pl, it)
	a = m.M
	Pm = aEp
	goto p8
p9:
	Pn = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < Pn {
		goto hx
	}
	Po = Pn + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = Po
	if Po != 0 {
		goto hx
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
hx:
	aEq = m.G1
	aEr = *(*int32)(unsafe.Add(a, uint32(aEq)+uint32(_consts[80])))
	iu = Fn9149(m, aE, aEr, ax, ai)
	a = m.M
	if iu == 0 {
		jJ = ax
		jK = 767
		jL = ai
		jM = aE
		jN = 0
		goto O
	}
	aEs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iu)
	a = m.M
	Pp = m.G1
	aEt = *(*int32)(unsafe.Add(a, uint32(Pp)+uint32(_consts[1])))
	aEu = *(*int32)(unsafe.Add(a, uint32(Pp)+uint32(_consts[80])))
	aEv = m.Env.PyDict_SetItem(m, aEt, aEu, iu)
	a = m.M
	if !(0 <= aEv) {
		r7 = 0
		y = ax
		z = 767
		A = ai
		B = aE
		C = iu
		D = r7
		E = r7
		F = r7
		G = r7
		goto c
	}
	Pq = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < Pq {
		goto hy
	}
	Pr = Pq + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = Pr
	if Pr != 0 {
		goto hy
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
hy:
	Ps = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < Ps {
		goto hz
	}
	Pt = Ps + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = Pt
	if Pt != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
hz:
	Pu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < Pu {
		goto hA
	}
	Pv = Pu + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = Pv
	if Pv != 0 {
		goto hA
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
hA:
	Pw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < Pw {
		goto hB
	}
	Px = Pw + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = Px
	if Px != 0 {
		goto hB
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
hB:
	aEw = m.G1
	aEx = *(*int32)(unsafe.Add(a, uint32(aEw)+uint32(_consts[279])))
	lq = Fn9144(m, aEx)
	a = m.M
	if lq == 0 {
		f = b
		g = 1
		h = 848
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lq
	Py = 848
	bj = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bj == 0 {
		qf = lq
		qg = Py
		goto T
	}
	Pz = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < Pz {
		goto hC
	}
	PA = Pz + -1
	*(*int32)(unsafe.Add(a, uint32(lq))) = PA
	if PA != 0 {
		goto hC
	}
	m.Env.X_Py_Dealloc(m, lq)
	a = m.M
hC:
	PB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < PB {
		goto qa
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = PB + 1
qa:
	ay = Fn9151(m, bj)
	a = m.M
	if ay == 0 {
		s6 = Py
		p3 = bj
		goto an
	}
	PC = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < PC {
		goto hD
	}
	PD = PC + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = PD
	if PD != 0 {
		goto hD
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
hD:
	aF = Fn9152(m, ay)
	a = m.M
	if aF == 0 {
		eF = 848
		eG = ay
		eH = bj
		goto C
	}
	vS = m.G1
	PE = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[81])))
	aEy = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[95])))
	aEz = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[302])))
	aj = Fn9146(m, aF, ay, PE, PE, aEy, aEz)
	a = m.M
	if aj == 0 {
		jJ = aF
		jK = 848
		jL = ay
		jM = bj
		jN = 0
		goto O
	}
	if ay == bj {
		goto qb
	}
	aEA = m.G1
	aEB = m.Env.PyDict_SetItemString(m, aj, aEA+96764, bj)
	a = m.M
	if !(0 <= aEB) {
		ab = aF
		ac = 848
		ad = ay
		ae = bj
		af = aj
		goto f
	}
qb:
	PF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < PF {
		goto hE
	}
	PG = PF + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = PG
	if PG != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
hE:
	vT = 0
	r8 = 856
	aEC = m.G1
	aED = *(*int32)(unsafe.Add(a, uint32(aEC)+uint32(_consts[73])))
	iv = Fn9144(m, aED)
	a = m.M
	if iv == vT {
		abZ = aF
		ab0 = r8
		ab1 = vT
		ab2 = ay
		ab3 = aj
		goto e1
	}
	PH = m.G1
	aEE = *(*int32)(unsafe.Add(a, uint32(PH)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aEE
	aRY = *(*int64)(unsafe.Add(a, uint32(PH)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = base.I64_rotl(aRY, int64(32))
	lr = Fn9145(m, b+48, 3)
	a = m.M
	if lr == 0 {
		r9 = 0
		fb = aF
		fc = 858
		fd = vT
		fe = ay
		ff = r9
		fg = aj
		fh = r9
		fi = r9
		fj = r9
		fk = iv
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lr
	aEF = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aEF
	sa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sa
	aEG = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(aEG)+uint32(_consts[299])))
	if iw == sa {
		w9 = aF
		xa = r8
		xb = lr
		xc = ay
		xd = sa
		xe = aj
		xf = iv
		goto bp
	}
	PI = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < PI {
		goto qc
	}
	*(*int32)(unsafe.Add(a, uint32(iw))) = PI + 1
qc:
	ix = m.Env.PyObject_Vectorcall(m, iv, b+52, int32(-2147483648), iw)
	a = m.M
	PJ = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < PJ {
		goto hF
	}
	PK = PJ + -1
	*(*int32)(unsafe.Add(a, uint32(lr))) = PK
	if PK != 0 {
		goto hF
	}
	m.Env.X_Py_Dealloc(m, lr)
	a = m.M
hF:
	PL = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < PL {
		goto hG
	}
	PM = PL + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = PM
	if PM != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
hG:
	PN = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < PN {
		goto hH
	}
	PO = PN + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = PO
	if PO != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
hH:
	if ix == 0 {
		abT = aF
		abU = r8
		abV = ay
		abW = sa
		abX = aj
		goto e2
	}
	aEH = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	aEI = m.G16
	aEJ = m.G1
	PP = *(*int32)(unsafe.Add(a, uint32(aEJ)+uint32(_consts[128])))
	if aEH != aEI {
		goto qd
	}
	aEK = m.Env.PyDict_SetItem(m, aj, PP, ix)
	a = m.M
	PQ = aEK
qe:
	if 0 <= PQ {
		goto qf
	}
	ab = aF
	ac = r8
	ad = ay
	ae = ix
	af = aj
	goto f
qd:
	aEL = m.Env.PyObject_SetItem(m, aj, PP, ix)
	a = m.M
	PQ = aEL
	goto qe
qf:
	PR = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < PR {
		goto hI
	}
	PS = PR + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = PS
	if PS != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
hI:
	sb = 865
	f6 = m.Env.PyDict_New(m)
	a = m.M
	if f6 == 0 {
		PT = 0
		by = aF
		bz = sb
		bA = ay
		bB = PT
		bC = aj
		bD = PT
		goto l
	}
	PU = m.G1
	aEM = *(*int32)(unsafe.Add(a, uint32(PU)+uint32(_consts[109])))
	aEN = *(*int32)(unsafe.Add(a, uint32(PU)+uint32(_consts[137])))
	aEO = m.Env.PyDict_SetItem(m, f6, aEM, aEN)
	a = m.M
	if aEO < 0 {
		goto e3
	}
	oZ = m.G1
	vU = 0
	aEP = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[305])))
	aEQ = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[95])))
	aER = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[1])))
	aES = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[306])))
	iy = Fn9147(m, oZ+904592, vU, aEP, vU, aEQ, aER, aES)
	a = m.M
	if iy == vU {
		goto e3
	}
	aET = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iy)+76)) = f6
	o0 = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < o0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = o0 + 1
	if o0 == 1073741823 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = o0
	if o0 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aEU = m.G1
	aEV = *(*int32)(unsafe.Add(a, uint32(aEU)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iy
	iz = Fn9148(m, aEV, b+52, -2147483647)
	a = m.M
	PV = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < PV {
		goto hJ
	}
	PW = PV + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = PW
	if PW != 0 {
		goto hJ
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
hJ:
	if iz == 0 {
		l1 = aF
		l2 = sb
		l3 = ay
		l4 = aj
		goto P
	}
	aEW = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	aEX = m.G16
	aEY = m.G1
	PX = *(*int32)(unsafe.Add(a, uint32(aEY)+uint32(_consts[149])))
	if aEW != aEX {
		goto qg
	}
	aEZ = m.Env.PyDict_SetItem(m, aj, PX, iz)
	a = m.M
	PY = aEZ
qh:
	if 0 <= PY {
		goto qi
	}
	ab = aF
	ac = sb
	ad = ay
	ae = iz
	af = aj
	goto f
qg:
	aE0 = m.Env.PyObject_SetItem(m, aj, PX, iz)
	a = m.M
	PY = aE0
	goto qh
qi:
	PZ = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < PZ {
		goto hK
	}
	P0 = PZ + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = P0
	if P0 != 0 {
		goto hK
	}
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
hK:
	aE1 = m.G1
	aE2 = *(*int32)(unsafe.Add(a, uint32(aE1)+uint32(_consts[81])))
	iA = Fn9149(m, aF, aE2, ay, aj)
	a = m.M
	if iA == 0 {
		P1 = 0
		by = aF
		bz = 848
		bA = ay
		bB = P1
		bC = aj
		bD = P1
		goto l
	}
	aE3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iA)
	a = m.M
	P2 = m.G1
	aE4 = *(*int32)(unsafe.Add(a, uint32(P2)+uint32(_consts[1])))
	aE5 = *(*int32)(unsafe.Add(a, uint32(P2)+uint32(_consts[81])))
	aE6 = m.Env.PyDict_SetItem(m, aE4, aE5, iA)
	a = m.M
	if !(0 <= aE6) {
		ab = aF
		ac = 848
		ad = ay
		ae = iA
		af = aj
		goto f
	}
	P3 = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < P3 {
		goto hL
	}
	P4 = P3 + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = P4
	if P4 != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
hL:
	P5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < P5 {
		goto hM
	}
	P6 = P5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = P6
	if P6 != 0 {
		goto hM
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
hM:
	P7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < P7 {
		goto hN
	}
	P8 = P7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = P8
	if P8 != 0 {
		goto hN
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
hN:
	P9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < P9 {
		goto hO
	}
	Qa = P9 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = Qa
	if Qa != 0 {
		goto hO
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
hO:
	aE7 = m.G1
	aE8 = *(*int32)(unsafe.Add(a, uint32(aE7)+uint32(_consts[279])))
	ls = Fn9144(m, aE8)
	a = m.M
	if ls == 0 {
		f = b
		g = 1
		h = 871
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ls
	bk = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bk == 0 {
		aQ = 871
		aR = ls
		goto i
	}
	Qb = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < Qb {
		goto hP
	}
	Qc = Qb + -1
	*(*int32)(unsafe.Add(a, uint32(ls))) = Qc
	if Qc != 0 {
		goto hP
	}
	m.Env.X_Py_Dealloc(m, ls)
	a = m.M
hP:
	Qd = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < Qd {
		goto qj
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = Qd + 1
qj:
	sc = 871
	a2 = Fn9151(m, bk)
	a = m.M
	if a2 == 0 {
		p1 = bk
		s5 = sc
		goto ao
	}
	Qe = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < Qe {
		goto hQ
	}
	Qf = Qe + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = Qf
	if Qf != 0 {
		goto hQ
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
hQ:
	b0 = Fn9152(m, a2)
	a = m.M
	if b0 == 0 {
		w6 = bk
		w7 = sc
		w8 = a2
		goto bq
	}
	vV = m.G1
	Qg = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[82])))
	aE9 = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[95])))
	aFa = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[307])))
	bl = Fn9146(m, b0, a2, Qg, Qg, aE9, aFa)
	a = m.M
	if bl == 0 {
		l1 = bk
		l2 = sc
		l3 = b0
		l4 = a2
		goto P
	}
	if a2 == bk {
		goto qk
	}
	aFb = m.G1
	aFc = m.Env.PyDict_SetItemString(m, bl, aFb+96764, bk)
	a = m.M
	if aFc < 0 {
		p6 = bk
		p7 = sc
		p8 = b0
		p9 = a2
		qa = bl
		goto U
	}
qk:
	Qh = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < Qh {
		goto hR
	}
	Qi = Qh + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = Qi
	if Qi != 0 {
		goto hR
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
hR:
	Qj = 0
	aFd = m.G1
	aFe = *(*int32)(unsafe.Add(a, uint32(aFd)+uint32(_consts[73])))
	iB = Fn9144(m, aFe)
	a = m.M
	if iB == 0 {
		U = 879
		V = b0
		W = a2
		X = bl
		Y = 0
		Z = Qj
		goto e
	}
	aFf = m.G1
	aRZ = *(*int64)(unsafe.Add(a, uint32(aFf)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aRZ
	lt = Fn9145(m, b+48, 2)
	a = m.M
	if lt == 0 {
		xI = 879
		xJ = b0
		xK = a2
		xL = iB
		xM = bl
		xN = 0
		xO = Qj
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lt
	vW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vW
	aFg = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(aFg)+uint32(_consts[283])))
	if iC == vW {
		Qs = lt
		Qt = iB
		goto ql
	}
	Qk = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < Qk {
		goto qm
	}
	*(*int32)(unsafe.Add(a, uint32(iC))) = Qk + 1
qm:
	iD = m.Env.PyObject_Vectorcall(m, iB, b+52, int32(-2147483648), iC)
	a = m.M
	Ql = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < Ql {
		goto hS
	}
	Qm = Ql + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = Qm
	if Qm != 0 {
		goto hS
	}
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
hS:
	Qn = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < Qn {
		goto hT
	}
	Qo = Qn + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = Qo
	if Qo != 0 {
		goto hT
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
hT:
	Qp = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < Qp {
		goto hU
	}
	Qq = Qp + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = Qq
	if Qq != 0 {
		goto hU
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
hU:
	if iD != 0 {
		goto qn
	}
	Qr = 0
	Qs = Qr
	Qt = Qr
ql:
	sd = 0
	tE = b
	tF = e
	tG = 879
	tH = sd
	tI = Qs
	tJ = sd
	tK = b0
	tL = a2
	tM = Qt
	tN = sd
	tO = bl
	tP = sd
	tQ = vW
	goto cu
qn:
	aFh = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	aFi = m.G16
	aFj = m.G1
	Qu = *(*int32)(unsafe.Add(a, uint32(aFj)+uint32(_consts[128])))
	if aFh != aFi {
		goto qo
	}
	aFk = m.Env.PyDict_SetItem(m, bl, Qu, iD)
	a = m.M
	Qv = aFk
qp:
	Qw = 0
	if Qw <= Qv {
		goto qq
	}
	by = iD
	bz = 879
	bA = b0
	bB = bl
	bC = a2
	bD = Qw
	goto l
qo:
	aFl = m.Env.PyObject_SetItem(m, bl, Qu, iD)
	a = m.M
	Qv = aFl
	goto qp
qq:
	Qx = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < Qx {
		goto hV
	}
	Qy = Qx + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = Qy
	if Qy != 0 {
		goto hV
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
hV:
	aFm = m.G1
	aFn = *(*int32)(unsafe.Add(a, uint32(aFm)+uint32(_consts[82])))
	iE = Fn9149(m, b0, aFn, a2, bl)
	a = m.M
	if iE == 0 {
		Qz = 0
		U = 871
		V = b0
		W = a2
		X = bl
		Y = Qz
		Z = Qz
		goto e
	}
	aFo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iE)
	a = m.M
	QA = 0
	QB = m.G1
	aFp = *(*int32)(unsafe.Add(a, uint32(QB)+uint32(_consts[1])))
	aFq = *(*int32)(unsafe.Add(a, uint32(QB)+uint32(_consts[82])))
	aFr = m.Env.PyDict_SetItem(m, aFp, aFq, iE)
	a = m.M
	if !(QA <= aFr) {
		by = iE
		bz = 871
		bA = b0
		bB = bl
		bC = a2
		bD = QA
		goto l
	}
	QC = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < QC {
		goto hW
	}
	QD = QC + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = QD
	if QD != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
hW:
	QE = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < QE {
		goto hX
	}
	QF = QE + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = QF
	if QF != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
hX:
	QG = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < QG {
		goto hY
	}
	QH = QG + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = QH
	if QH != 0 {
		goto hY
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
hY:
	QI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < QI {
		goto hZ
	}
	QJ = QI + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = QJ
	if QJ != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
hZ:
	aFs = m.G1
	aFt = *(*int32)(unsafe.Add(a, uint32(aFs)+uint32(_consts[279])))
	lu = Fn9144(m, aFt)
	a = m.M
	if lu == 0 {
		f = b
		g = 1
		h = 882
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lu
	QK = 0
	bm = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bm == 0 {
		o1 = 0
		an = b
		ao = e
		ap = 882
		aq = o1
		ar = lu
		as = o1
		at = o1
		au = QK
		av = o1
		aw = o1
		goto h
	}
	QL = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < QL {
		goto h0
	}
	QM = QL + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = QM
	if QM != 0 {
		goto h0
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
h0:
	QN = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < QN {
		goto qr
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = QN + 1
qr:
	az = Fn9151(m, bm)
	a = m.M
	if az == 0 {
		te = 882
		p5 = bm
		tf = QK
		goto ak
	}
	QO = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < QO {
		goto h1
	}
	QP = QO + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = QP
	if QP != 0 {
		goto h1
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
h1:
	aG = Fn9152(m, az)
	a = m.M
	if aG == 0 {
		ta = 882
		tb = bm
		tc = az
		goto al
	}
	vX = m.G1
	QQ = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[83])))
	aFu = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[95])))
	aFv = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[309])))
	ak = Fn9146(m, aG, az, QQ, QQ, aFu, aFv)
	a = m.M
	if ak == 0 {
		QR = 0
		U = 882
		V = bm
		W = aG
		X = az
		Y = QR
		Z = QR
		goto e
	}
	if az == bm {
		goto qs
	}
	QS = 0
	aFw = m.G1
	aFx = m.Env.PyDict_SetItemString(m, ak, aFw+96764, bm)
	a = m.M
	if !(QS <= aFx) {
		by = ak
		bz = 882
		bA = bm
		bB = az
		bC = aG
		bD = QS
		goto l
	}
qs:
	QT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < QT {
		goto h2
	}
	QU = QT + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = QU
	if QU != 0 {
		goto h2
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
h2:
	vY = 0
	se = 890
	aFy = m.G1
	aFz = *(*int32)(unsafe.Add(a, uint32(aFy)+uint32(_consts[73])))
	iF = Fn9144(m, aFz)
	a = m.M
	if iF == vY {
		abO = ak
		abP = se
		abQ = az
		abR = aG
		abS = vY
		goto e4
	}
	aFA = m.G1
	aR0 = *(*int64)(unsafe.Add(a, uint32(aFA)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR0
	lv = Fn9145(m, b+48, 2)
	a = m.M
	if lv == 0 {
		xj = ak
		xk = 891
		xl = az
		xm = aG
		xn = iF
		xo = vY
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lv
	vZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vZ
	aFB = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aFB
	sf = m.G1
	aFC = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aFC
	aFD = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aFD
	aFE = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aFE
	iG = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[313])))
	if iG == 0 {
		xq = ak
		xr = se
		xs = lv
		xt = az
		xu = aG
		xv = iF
		xw = vZ
		goto bn
	}
	QV = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < QV {
		goto qt
	}
	*(*int32)(unsafe.Add(a, uint32(iG))) = QV + 1
qt:
	iH = m.Env.PyObject_Vectorcall(m, iF, b+48|4, int32(-2147483648), iG)
	a = m.M
	QW = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < QW {
		goto h3
	}
	QX = QW + -1
	*(*int32)(unsafe.Add(a, uint32(lv))) = QX
	if QX != 0 {
		goto h3
	}
	m.Env.X_Py_Dealloc(m, lv)
	a = m.M
h3:
	QY = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < QY {
		goto h4
	}
	QZ = QY + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = QZ
	if QZ != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
h4:
	Q0 = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < Q0 {
		goto h5
	}
	Q1 = Q0 + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = Q1
	if Q1 != 0 {
		goto h5
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
h5:
	if iH == 0 {
		aca = ak
		acb = se
		acc = az
		acd = aG
		ace = vZ
		goto eY
	}
	aFF = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aFG = m.G16
	aFH = m.G1
	Q2 = *(*int32)(unsafe.Add(a, uint32(aFH)+uint32(_consts[128])))
	if aFF != aFG {
		goto qu
	}
	aFI = m.Env.PyDict_SetItem(m, ak, Q2, iH)
	a = m.M
	Q3 = aFI
qv:
	if 0 <= Q3 {
		goto qw
	}
	sg = 0
	y = ak
	z = se
	A = iH
	B = az
	C = aG
	D = sg
	E = sg
	F = sg
	G = sg
	goto c
qu:
	aFJ = m.Env.PyObject_SetItem(m, ak, Q2, iH)
	a = m.M
	Q3 = aFJ
	goto qv
qw:
	Q4 = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < Q4 {
		goto h6
	}
	Q5 = Q4 + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = Q5
	if Q5 != 0 {
		goto h6
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
h6:
	sh = 898
	f7 = m.Env.PyDict_New(m)
	a = m.M
	if f7 == 0 {
		s1 = ak
		s2 = sh
		s3 = az
		s4 = aG
		goto ap
	}
	Q6 = m.G1
	aFK = *(*int32)(unsafe.Add(a, uint32(Q6)+uint32(_consts[109])))
	aFL = *(*int32)(unsafe.Add(a, uint32(Q6)+uint32(_consts[137])))
	aFM = m.Env.PyDict_SetItem(m, f7, aFK, aFL)
	a = m.M
	if aFM < 0 {
		goto e5
	}
	o2 = m.G1
	v0 = 0
	aFN = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[314])))
	aFO = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[95])))
	aFP = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[1])))
	aFQ = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[315])))
	iI = Fn9147(m, o2+904608, v0, aFN, v0, aFO, aFP, aFQ)
	a = m.M
	if iI == v0 {
		goto e5
	}
	aFR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iI)+76)) = f7
	o3 = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < o3 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = o3 + 1
	if o3 == 1073741823 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = o3
	if o3 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aFS = m.G1
	aFT = *(*int32)(unsafe.Add(a, uint32(aFS)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iI
	iJ = Fn9148(m, aFT, b+52, -2147483647)
	a = m.M
	Q7 = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < Q7 {
		goto h7
	}
	Q8 = Q7 + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = Q8
	if Q8 != 0 {
		goto h7
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
h7:
	if iJ == 0 {
		eB = ak
		eC = sh
		eD = az
		eE = aG
		goto D
	}
	aFU = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aFV = m.G16
	aFW = m.G1
	Q9 = *(*int32)(unsafe.Add(a, uint32(aFW)+uint32(_consts[149])))
	if aFU != aFV {
		goto qx
	}
	aFX = m.Env.PyDict_SetItem(m, ak, Q9, iJ)
	a = m.M
	Ra = aFX
qy:
	if 0 <= Ra {
		goto qz
	}
	si = 0
	y = ak
	z = sh
	A = iJ
	B = az
	C = aG
	D = si
	E = si
	F = si
	G = si
	goto c
qx:
	aFY = m.Env.PyObject_SetItem(m, ak, Q9, iJ)
	a = m.M
	Ra = aFY
	goto qy
qz:
	Rb = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < Rb {
		goto h8
	}
	Rc = Rb + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = Rc
	if Rc != 0 {
		goto h8
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
h8:
	Rd = 882
	aFZ = m.G1
	aF0 = *(*int32)(unsafe.Add(a, uint32(aFZ)+uint32(_consts[83])))
	iK = Fn9149(m, aG, aF0, az, ak)
	a = m.M
	if iK == 0 {
		s1 = ak
		s2 = Rd
		s3 = az
		s4 = aG
		goto ap
	}
	aF1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iK)
	a = m.M
	Re = m.G1
	aF2 = *(*int32)(unsafe.Add(a, uint32(Re)+uint32(_consts[1])))
	aF3 = *(*int32)(unsafe.Add(a, uint32(Re)+uint32(_consts[83])))
	aF4 = m.Env.PyDict_SetItem(m, aF2, aF3, iK)
	a = m.M
	if !(0 <= aF4) {
		sj = 0
		y = ak
		z = Rd
		A = iK
		B = az
		C = aG
		D = sj
		E = sj
		F = sj
		G = sj
		goto c
	}
	Rf = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < Rf {
		goto h9
	}
	Rg = Rf + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = Rg
	if Rg != 0 {
		goto h9
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
h9:
	Rh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < Rh {
		goto ia
	}
	Ri = Rh + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = Ri
	if Ri != 0 {
		goto ia
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ia:
	Rj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < Rj {
		goto ib
	}
	Rk = Rj + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = Rk
	if Rk != 0 {
		goto ib
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ib:
	Rl = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < Rl {
		goto ic
	}
	Rm = Rl + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = Rm
	if Rm != 0 {
		goto ic
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ic:
	aF5 = m.G1
	aF6 = *(*int32)(unsafe.Add(a, uint32(aF5)+uint32(_consts[229])))
	lw = Fn9144(m, aF6)
	a = m.M
	if lw == 0 {
		f = b
		g = 1
		h = 904
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lw
	bn = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bn == 0 {
		b8 = b
		b9 = e
		ca = 904
		cb = lw
		goto s
	}
	Rn = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < Rn {
		goto id
	}
	Ro = Rn + -1
	*(*int32)(unsafe.Add(a, uint32(lw))) = Ro
	if Ro != 0 {
		goto id
	}
	m.Env.X_Py_Dealloc(m, lw)
	a = m.M
id:
	Rp = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < Rp {
		goto qA
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = Rp + 1
qA:
	a3 = Fn9151(m, bn)
	a = m.M
	if a3 == 0 {
		s7 = 904
		p4 = bn
		s8 = 0
		goto am
	}
	Rq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < Rq {
		goto ie
	}
	Rr = Rq + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = Rr
	if Rr != 0 {
		goto ie
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ie:
	b1 = Fn9152(m, a3)
	a = m.M
	if b1 == 0 {
		eB = a3
		eC = 904
		eD = 0
		eE = bn
		goto D
	}
	v1 = m.G1
	Rs = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[84])))
	aF7 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[95])))
	aF8 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[316])))
	bo = Fn9146(m, b1, a3, Rs, Rs, aF7, aF8)
	a = m.M
	if bo == 0 {
		eB = a3
		eC = 904
		eD = b1
		eE = bn
		goto D
	}
	if a3 == bn {
		goto qB
	}
	aF9 = m.G1
	aGa = m.Env.PyDict_SetItemString(m, bo, aF9+96764, bn)
	a = m.M
	if !(0 <= aGa) {
		ab = a3
		ac = 904
		ad = bo
		ae = b1
		af = bn
		goto f
	}
qB:
	Rt = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < Rt {
		goto ig
	}
	Ru = Rt + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = Ru
	if Ru != 0 {
		goto ig
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ig:
	sk = 930
	aGb = m.G1
	aGc = *(*int32)(unsafe.Add(a, uint32(aGb)+uint32(_consts[73])))
	iL = Fn9144(m, aGc)
	a = m.M
	if iL == 0 {
		lW = a3
		lX = sk
		lY = bo
		lZ = b1
		goto Q
	}
	Rv = m.G1
	aGd = *(*int32)(unsafe.Add(a, uint32(Rv)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aGd
	aGe = *(*int32)(unsafe.Add(a, uint32(Rv)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aGe
	lx = Fn9145(m, b+48, 2)
	a = m.M
	if lx == 0 {
		ab4 = a3
		ab5 = sk
		ab6 = bo
		ab7 = b1
		ab8 = iL
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lx
	Rw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Rw
	Rx = m.G1
	aGf = *(*int32)(unsafe.Add(a, uint32(Rx)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aGf
	iM = *(*int32)(unsafe.Add(a, uint32(Rx)+uint32(_consts[319])))
	if iM != 0 {
		goto qC
	}
	RG = lx
	RH = iL
qD:
	v2 = 0
	gJ = a3
	gK = sk
	gL = RG
	gM = bo
	gN = b1
	gO = v2
	gP = RH
	gQ = Rw
	gR = v2
	gS = v2
	goto H
qE:
	aGg = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	aGh = m.G16
	aGi = m.G1
	RI = *(*int32)(unsafe.Add(a, uint32(aGi)+uint32(_consts[128])))
	if aGg != aGh {
		goto qF
	}
	aGj = m.Env.PyDict_SetItem(m, bo, RI, iN)
	a = m.M
	RJ = aGj
qG:
	if 0 <= RJ {
		goto qH
	}
	sl = 0
	y = a3
	z = sk
	A = bo
	B = b1
	C = iN
	D = sl
	E = sl
	F = sl
	G = sl
	goto c
qC:
	Ry = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < Ry {
		goto qI
	}
	*(*int32)(unsafe.Add(a, uint32(iM))) = Ry + 1
qI:
	iN = m.Env.PyObject_Vectorcall(m, iL, b+52, int32(-2147483648), iM)
	a = m.M
	Rz = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < Rz {
		goto ih
	}
	RA = Rz + -1
	*(*int32)(unsafe.Add(a, uint32(lx))) = RA
	if RA != 0 {
		goto ih
	}
	m.Env.X_Py_Dealloc(m, lx)
	a = m.M
ih:
	RB = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < RB {
		goto ii
	}
	RC = RB + -1
	*(*int32)(unsafe.Add(a, uint32(iM))) = RC
	if RC != 0 {
		goto ii
	}
	m.Env.X_Py_Dealloc(m, iM)
	a = m.M
ii:
	RD = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < RD {
		goto ij
	}
	RE = RD + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = RE
	if RE != 0 {
		goto ij
	}
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
ij:
	if iN != 0 {
		goto qE
	}
	RF = 0
	RG = RF
	RH = RF
	goto qD
qF:
	aGk = m.Env.PyObject_SetItem(m, bo, RI, iN)
	a = m.M
	RJ = aGk
	goto qG
qH:
	RK = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < RK {
		goto ik
	}
	RL = RK + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = RL
	if RL != 0 {
		goto ik
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
ik:
	aGl = m.G1
	aGm = *(*int32)(unsafe.Add(a, uint32(aGl)+uint32(_consts[84])))
	iO = Fn9149(m, b1, aGm, a3, bo)
	a = m.M
	if iO == 0 {
		jJ = a3
		jK = 904
		jL = bo
		jM = b1
		jN = 0
		goto O
	}
	aGn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iO)
	a = m.M
	RM = m.G1
	aGo = *(*int32)(unsafe.Add(a, uint32(RM)+uint32(_consts[1])))
	aGp = *(*int32)(unsafe.Add(a, uint32(RM)+uint32(_consts[84])))
	aGq = m.Env.PyDict_SetItem(m, aGo, aGp, iO)
	a = m.M
	if !(0 <= aGq) {
		sm = 0
		y = a3
		z = 904
		A = bo
		B = b1
		C = iO
		D = sm
		E = sm
		F = sm
		G = sm
		goto c
	}
	RN = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < RN {
		goto il
	}
	RO = RN + -1
	*(*int32)(unsafe.Add(a, uint32(iO))) = RO
	if RO != 0 {
		goto il
	}
	m.Env.X_Py_Dealloc(m, iO)
	a = m.M
il:
	RP = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < RP {
		goto im
	}
	RQ = RP + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = RQ
	if RQ != 0 {
		goto im
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
im:
	RR = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < RR {
		goto in
	}
	RS = RR + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = RS
	if RS != 0 {
		goto in
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
in:
	RT = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < RT {
		goto io
	}
	RU = RT + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = RU
	if RU != 0 {
		goto io
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
io:
	aGr = m.G1
	aGs = *(*int32)(unsafe.Add(a, uint32(aGr)+uint32(_consts[279])))
	ly = Fn9144(m, aGs)
	a = m.M
	if ly == 0 {
		f = b
		g = 1
		h = 933
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ly
	RV = 933
	bp = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bp == 0 {
		qf = ly
		qg = RV
		goto T
	}
	RW = *(*int32)(unsafe.Add(a, uint32(ly)))
	if 1073741823 < RW {
		goto ip
	}
	RX = RW + -1
	*(*int32)(unsafe.Add(a, uint32(ly))) = RX
	if RX != 0 {
		goto ip
	}
	m.Env.X_Py_Dealloc(m, ly)
	a = m.M
ip:
	RY = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < RY {
		goto qJ
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = RY + 1
qJ:
	aN = Fn9151(m, bp)
	a = m.M
	if aN == 0 {
		s6 = RV
		p3 = bp
		goto an
	}
	RZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < RZ {
		goto iq
	}
	R0 = RZ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = R0
	if R0 != 0 {
		goto iq
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
iq:
	bR = Fn9152(m, aN)
	a = m.M
	if bR == 0 {
		eF = 933
		eG = aN
		eH = bp
		goto C
	}
	v3 = m.G1
	R1 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[85])))
	aGt = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[95])))
	aGu = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[320])))
	a4 = Fn9146(m, bR, aN, R1, R1, aGt, aGu)
	a = m.M
	if a4 == 0 {
		jJ = bR
		jK = 933
		jL = aN
		jM = bp
		jN = 0
		goto O
	}
	if aN == bp {
		goto qK
	}
	aGv = m.G1
	aGw = m.Env.PyDict_SetItemString(m, a4, aGv+96764, bp)
	a = m.M
	if !(0 <= aGw) {
		ab = bR
		ac = 933
		ad = aN
		ae = bp
		af = a4
		goto f
	}
qK:
	R2 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < R2 {
		goto ir
	}
	R3 = R2 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = R3
	if R3 != 0 {
		goto ir
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ir:
	o4 = 941
	aGx = m.G1
	aGy = *(*int32)(unsafe.Add(a, uint32(aGx)+uint32(_consts[73])))
	iP = Fn9144(m, aGy)
	a = m.M
	if iP == 0 {
		l1 = bR
		l2 = o4
		l3 = aN
		l4 = a4
		goto P
	}
	aGz = m.G1
	aGA = *(*int32)(unsafe.Add(a, uint32(aGz)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aGA
	lz = Fn9145(m, b+48, 1)
	a = m.M
	if lz == 0 {
		sn = 0
		y = bR
		z = o4
		A = aN
		B = sn
		C = a4
		D = sn
		E = sn
		F = sn
		G = iP
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lz
	v4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v4
	v5 = m.G1
	aGB = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aGB
	aGC = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aGC
	iQ = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[322])))
	if iQ == 0 {
		w9 = bR
		xa = o4
		xb = lz
		xc = aN
		xd = v4
		xe = a4
		xf = iP
		goto bp
	}
	R4 = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < R4 {
		goto qL
	}
	*(*int32)(unsafe.Add(a, uint32(iQ))) = R4 + 1
qL:
	iR = m.Env.PyObject_Vectorcall(m, iP, b+48|4, int32(-2147483648), iQ)
	a = m.M
	R5 = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < R5 {
		goto is
	}
	R6 = R5 + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = R6
	if R6 != 0 {
		goto is
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
is:
	R7 = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < R7 {
		goto it
	}
	R8 = R7 + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = R8
	if R8 != 0 {
		goto it
	}
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
it:
	R9 = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < R9 {
		goto iu
	}
	Sa = R9 + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = Sa
	if Sa != 0 {
		goto iu
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
iu:
	if iR == 0 {
		abT = bR
		abU = o4
		abV = aN
		abW = v4
		abX = a4
		goto e2
	}
	aGD = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	aGE = m.G16
	aGF = m.G1
	Sb = *(*int32)(unsafe.Add(a, uint32(aGF)+uint32(_consts[128])))
	if aGD != aGE {
		goto qM
	}
	aGG = m.Env.PyDict_SetItem(m, a4, Sb, iR)
	a = m.M
	Sc = aGG
qN:
	if 0 <= Sc {
		goto qO
	}
	ab = bR
	ac = o4
	ad = aN
	ae = iR
	af = a4
	goto f
qM:
	aGH = m.Env.PyObject_SetItem(m, a4, Sb, iR)
	a = m.M
	Sc = aGH
	goto qN
qO:
	Sd = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < Sd {
		goto iv
	}
	Se = Sd + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = Se
	if Se != 0 {
		goto iv
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
iv:
	aGI = m.G1
	aGJ = *(*int32)(unsafe.Add(a, uint32(aGI)+uint32(_consts[85])))
	iS = Fn9149(m, bR, aGJ, aN, a4)
	a = m.M
	if iS == 0 {
		Sf = 0
		by = bR
		bz = 933
		bA = aN
		bB = Sf
		bC = a4
		bD = Sf
		goto l
	}
	aGK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iS)
	a = m.M
	Sg = m.G1
	aGL = *(*int32)(unsafe.Add(a, uint32(Sg)+uint32(_consts[1])))
	aGM = *(*int32)(unsafe.Add(a, uint32(Sg)+uint32(_consts[85])))
	aGN = m.Env.PyDict_SetItem(m, aGL, aGM, iS)
	a = m.M
	if !(0 <= aGN) {
		ab = bR
		ac = 933
		ad = aN
		ae = iS
		af = a4
		goto f
	}
	Sh = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < Sh {
		goto iw
	}
	Si = Sh + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = Si
	if Si != 0 {
		goto iw
	}
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
iw:
	Sj = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Sj {
		goto ix
	}
	Sk = Sj + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = Sk
	if Sk != 0 {
		goto ix
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ix:
	Sl = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Sl {
		goto iy
	}
	Sm = Sl + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = Sm
	if Sm != 0 {
		goto iy
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
iy:
	Sn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < Sn {
		goto iz
	}
	So = Sn + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = So
	if So != 0 {
		goto iz
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
iz:
	aGO = m.G1
	aGP = *(*int32)(unsafe.Add(a, uint32(aGO)+uint32(_consts[229])))
	lA = Fn9144(m, aGP)
	a = m.M
	if lA == 0 {
		f = b
		g = 1
		h = 944
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lA
	bq = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bq == 0 {
		aQ = 944
		aR = lA
		goto i
	}
	Sp = *(*int32)(unsafe.Add(a, uint32(lA)))
	if 1073741823 < Sp {
		goto iA
	}
	Sq = Sp + -1
	*(*int32)(unsafe.Add(a, uint32(lA))) = Sq
	if Sq != 0 {
		goto iA
	}
	m.Env.X_Py_Dealloc(m, lA)
	a = m.M
iA:
	Sr = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < Sr {
		goto qP
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = Sr + 1
qP:
	so = 944
	a5 = Fn9151(m, bq)
	a = m.M
	if a5 == 0 {
		p1 = bq
		s5 = so
		goto ao
	}
	Ss = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < Ss {
		goto iB
	}
	St = Ss + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = St
	if St != 0 {
		goto iB
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
iB:
	b2 = Fn9152(m, a5)
	a = m.M
	if b2 == 0 {
		w6 = bq
		w7 = so
		w8 = a5
		goto bq
	}
	v6 = m.G1
	Su = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[86])))
	aGQ = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[95])))
	aGR = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[323])))
	br = Fn9146(m, b2, a5, Su, Su, aGQ, aGR)
	a = m.M
	if br == 0 {
		l1 = bq
		l2 = so
		l3 = b2
		l4 = a5
		goto P
	}
	if a5 == bq {
		goto qQ
	}
	aGS = m.G1
	aGT = m.Env.PyDict_SetItemString(m, br, aGS+96764, bq)
	a = m.M
	if aGT < 0 {
		p6 = bq
		p7 = so
		p8 = b2
		p9 = a5
		qa = br
		goto U
	}
qQ:
	Sv = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < Sv {
		goto iC
	}
	Sw = Sv + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = Sw
	if Sw != 0 {
		goto iC
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
iC:
	aGU = m.G1
	aGV = *(*int32)(unsafe.Add(a, uint32(aGU)+uint32(_consts[73])))
	iT = Fn9144(m, aGV)
	a = m.M
	if iT == 0 {
		Sx = 0
		U = 953
		V = b2
		W = a5
		X = br
		Y = Sx
		Z = Sx
		goto e
	}
	v7 = m.G1
	aGW = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aGW
	aGX = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aGX
	aR1 = *(*int64)(unsafe.Add(a, uint32(v7)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR1
	lB = Fn9145(m, b+48, 4)
	a = m.M
	if lB == 0 {
		lC = 0
		qA = b
		qB = e
		qC = 954
		qD = lC
		qE = iT
		qF = lC
		qG = b2
		qH = a5
		qI = lC
		qJ = lC
		qK = br
		qL = lC
		qM = lC
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lB
	v8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v8
	v9 = m.G1
	aGY = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aGY
	aGZ = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aGZ
	iU = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[322])))
	if iU == v8 {
		SG = lB
		SH = iT
		goto qR
	}
	Sy = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < Sy {
		goto qS
	}
	*(*int32)(unsafe.Add(a, uint32(iU))) = Sy + 1
qS:
	iV = m.Env.PyObject_Vectorcall(m, iT, b+48|4, int32(-2147483648), iU)
	a = m.M
	Sz = *(*int32)(unsafe.Add(a, uint32(lB)))
	if 1073741823 < Sz {
		goto iD
	}
	SA = Sz + -1
	*(*int32)(unsafe.Add(a, uint32(lB))) = SA
	if SA != 0 {
		goto iD
	}
	m.Env.X_Py_Dealloc(m, lB)
	a = m.M
iD:
	SB = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < SB {
		goto iE
	}
	SC = SB + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = SC
	if SC != 0 {
		goto iE
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
iE:
	SD = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < SD {
		goto iF
	}
	SE = SD + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = SE
	if SE != 0 {
		goto iF
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
iF:
	if iV != 0 {
		goto qT
	}
	SF = 0
	SG = SF
	SH = SF
qR:
	sp = 0
	tE = b
	tF = e
	tG = 953
	tH = SG
	tI = SH
	tJ = sp
	tK = b2
	tL = a5
	tM = sp
	tN = sp
	tO = br
	tP = sp
	tQ = v8
	goto cu
qT:
	aG0 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	aG1 = m.G16
	aG2 = m.G1
	SI = *(*int32)(unsafe.Add(a, uint32(aG2)+uint32(_consts[128])))
	if aG0 != aG1 {
		goto qU
	}
	aG3 = m.Env.PyDict_SetItem(m, br, SI, iV)
	a = m.M
	SJ = aG3
qV:
	SK = 0
	if SK <= SJ {
		goto qW
	}
	by = iV
	bz = 953
	bA = b2
	bB = br
	bC = a5
	bD = SK
	goto l
qU:
	aG4 = m.Env.PyObject_SetItem(m, br, SI, iV)
	a = m.M
	SJ = aG4
	goto qV
qW:
	SL = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < SL {
		goto iG
	}
	SM = SL + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = SM
	if SM != 0 {
		goto iG
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
iG:
	aG5 = m.G1
	aG6 = *(*int32)(unsafe.Add(a, uint32(aG5)+uint32(_consts[86])))
	iW = Fn9149(m, b2, aG6, a5, br)
	a = m.M
	if iW == 0 {
		SN = 0
		U = 944
		V = b2
		W = a5
		X = br
		Y = SN
		Z = SN
		goto e
	}
	aG7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iW)
	a = m.M
	SO = 0
	SP = m.G1
	aG8 = *(*int32)(unsafe.Add(a, uint32(SP)+uint32(_consts[1])))
	aG9 = *(*int32)(unsafe.Add(a, uint32(SP)+uint32(_consts[86])))
	aHa = m.Env.PyDict_SetItem(m, aG8, aG9, iW)
	a = m.M
	if !(SO <= aHa) {
		by = iW
		bz = 944
		bA = b2
		bB = br
		bC = a5
		bD = SO
		goto l
	}
	SQ = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < SQ {
		goto iH
	}
	SR = SQ + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = SR
	if SR != 0 {
		goto iH
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
iH:
	SS = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < SS {
		goto iI
	}
	ST = SS + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ST
	if ST != 0 {
		goto iI
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
iI:
	SU = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < SU {
		goto iJ
	}
	SV = SU + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = SV
	if SV != 0 {
		goto iJ
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
iJ:
	SW = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < SW {
		goto iK
	}
	SX = SW + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = SX
	if SX != 0 {
		goto iK
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
iK:
	aHb = m.G1
	aHc = *(*int32)(unsafe.Add(a, uint32(aHb)+uint32(_consts[279])))
	lD = Fn9144(m, aHc)
	a = m.M
	if lD == 0 {
		f = b
		g = 1
		h = 958
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lD
	SY = 0
	bs = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bs == 0 {
		o5 = 0
		an = b
		ao = e
		ap = 958
		aq = o5
		ar = lD
		as = o5
		at = o5
		au = SY
		av = o5
		aw = o5
		goto h
	}
	SZ = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < SZ {
		goto iL
	}
	S0 = SZ + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = S0
	if S0 != 0 {
		goto iL
	}
	m.Env.X_Py_Dealloc(m, lD)
	a = m.M
iL:
	S1 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < S1 {
		goto qX
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = S1 + 1
qX:
	aO = Fn9151(m, bs)
	a = m.M
	if aO == 0 {
		te = 958
		p5 = bs
		tf = SY
		goto ak
	}
	S2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < S2 {
		goto iM
	}
	S3 = S2 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = S3
	if S3 != 0 {
		goto iM
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
iM:
	bS = Fn9152(m, aO)
	a = m.M
	if bS == 0 {
		ta = 958
		tb = bs
		tc = aO
		goto al
	}
	wa = m.G1
	S4 = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[88])))
	aHd = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[95])))
	aHe = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[326])))
	a6 = Fn9146(m, bS, aO, S4, S4, aHd, aHe)
	a = m.M
	if a6 == 0 {
		S5 = 0
		U = 958
		V = bs
		W = bS
		X = aO
		Y = S5
		Z = S5
		goto e
	}
	if aO == bs {
		goto qY
	}
	S6 = 0
	aHf = m.G1
	aHg = m.Env.PyDict_SetItemString(m, a6, aHf+96764, bs)
	a = m.M
	if !(S6 <= aHg) {
		by = a6
		bz = 958
		bA = bs
		bB = aO
		bC = bS
		bD = S6
		goto l
	}
qY:
	S7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < S7 {
		goto iN
	}
	S8 = S7 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = S8
	if S8 != 0 {
		goto iN
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
iN:
	wb = 0
	sq = 966
	aHh = m.G1
	aHi = *(*int32)(unsafe.Add(a, uint32(aHh)+uint32(_consts[73])))
	iX = Fn9144(m, aHi)
	a = m.M
	if iX == wb {
		abO = a6
		abP = sq
		abQ = aO
		abR = bS
		abS = wb
		goto e4
	}
	lE = m.G1
	aHj = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aHj
	aHk = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aHk
	aR2 = *(*int64)(unsafe.Add(a, uint32(lE)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR2
	aR3 = *(*int64)(unsafe.Add(a, uint32(lE)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR3
	aHl = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aHl
	aHm = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aHm
	lF = Fn9145(m, b+48, 8)
	a = m.M
	if lF == 0 {
		xj = a6
		xk = 967
		xl = aO
		xm = bS
		xn = iX
		xo = wb
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lF
	wc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wc
	aHn = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aHn
	S9 = m.G1
	aHo = *(*int32)(unsafe.Add(a, uint32(S9)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aHo
	iY = *(*int32)(unsafe.Add(a, uint32(S9)+uint32(_consts[333])))
	if iY == 0 {
		xA = a6
		xB = sq
		xC = lF
		xD = aO
		xE = bS
		xF = iX
		xG = wc
		goto bm
	}
	Ta = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < Ta {
		goto qZ
	}
	*(*int32)(unsafe.Add(a, uint32(iY))) = Ta + 1
qZ:
	iZ = m.Env.PyObject_Vectorcall(m, iX, b+48|4, int32(-2147483648), iY)
	a = m.M
	Tb = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < Tb {
		goto iO
	}
	Tc = Tb + -1
	*(*int32)(unsafe.Add(a, uint32(lF))) = Tc
	if Tc != 0 {
		goto iO
	}
	m.Env.X_Py_Dealloc(m, lF)
	a = m.M
iO:
	Td = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < Td {
		goto iP
	}
	Te = Td + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = Te
	if Te != 0 {
		goto iP
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
iP:
	Tf = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < Tf {
		goto iQ
	}
	Tg = Tf + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = Tg
	if Tg != 0 {
		goto iQ
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
iQ:
	if iZ == 0 {
		acv = a6
		acw = sq
		acx = aO
		acy = bS
		acz = wc
		goto eV
	}
	aHp = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	aHq = m.G16
	aHr = m.G1
	Th = *(*int32)(unsafe.Add(a, uint32(aHr)+uint32(_consts[128])))
	if aHp != aHq {
		goto q0
	}
	aHs = m.Env.PyDict_SetItem(m, a6, Th, iZ)
	a = m.M
	Ti = aHs
q1:
	if 0 <= Ti {
		goto q2
	}
	sr = 0
	y = a6
	z = sq
	A = iZ
	B = aO
	C = bS
	D = sr
	E = sr
	F = sr
	G = sr
	goto c
q0:
	aHt = m.Env.PyObject_SetItem(m, a6, Th, iZ)
	a = m.M
	Ti = aHt
	goto q1
q2:
	Tj = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < Tj {
		goto iR
	}
	Tk = Tj + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = Tk
	if Tk != 0 {
		goto iR
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
iR:
	Tl = 958
	aHu = m.G1
	aHv = *(*int32)(unsafe.Add(a, uint32(aHu)+uint32(_consts[88])))
	i0 = Fn9149(m, bS, aHv, aO, a6)
	a = m.M
	if i0 == 0 {
		s1 = a6
		s2 = Tl
		s3 = aO
		s4 = bS
		goto ap
	}
	aHw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i0)
	a = m.M
	Tm = m.G1
	aHx = *(*int32)(unsafe.Add(a, uint32(Tm)+uint32(_consts[1])))
	aHy = *(*int32)(unsafe.Add(a, uint32(Tm)+uint32(_consts[88])))
	aHz = m.Env.PyDict_SetItem(m, aHx, aHy, i0)
	a = m.M
	if !(0 <= aHz) {
		ss = 0
		y = a6
		z = Tl
		A = i0
		B = aO
		C = bS
		D = ss
		E = ss
		F = ss
		G = ss
		goto c
	}
	Tn = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < Tn {
		goto iS
	}
	To = Tn + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = To
	if To != 0 {
		goto iS
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
iS:
	Tp = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < Tp {
		goto iT
	}
	Tq = Tp + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = Tq
	if Tq != 0 {
		goto iT
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
iT:
	Tr = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < Tr {
		goto iU
	}
	Ts = Tr + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = Ts
	if Ts != 0 {
		goto iU
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
iU:
	Tt = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < Tt {
		goto iV
	}
	Tu = Tt + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = Tu
	if Tu != 0 {
		goto iV
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
iV:
	aHA = m.G1
	aHB = *(*int32)(unsafe.Add(a, uint32(aHA)+uint32(_consts[279])))
	lG = Fn9144(m, aHB)
	a = m.M
	if lG == 0 {
		f = b
		g = 1
		h = 982
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lG
	bt = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bt == 0 {
		b8 = b
		b9 = e
		ca = 982
		cb = lG
		goto s
	}
	Tv = *(*int32)(unsafe.Add(a, uint32(lG)))
	if 1073741823 < Tv {
		goto iW
	}
	Tw = Tv + -1
	*(*int32)(unsafe.Add(a, uint32(lG))) = Tw
	if Tw != 0 {
		goto iW
	}
	m.Env.X_Py_Dealloc(m, lG)
	a = m.M
iW:
	Tx = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < Tx {
		goto q3
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = Tx + 1
q3:
	a7 = Fn9151(m, bt)
	a = m.M
	if a7 == 0 {
		s7 = 982
		p4 = bt
		s8 = 0
		goto am
	}
	Ty = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < Ty {
		goto iX
	}
	Tz = Ty + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = Tz
	if Tz != 0 {
		goto iX
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
iX:
	b3 = Fn9152(m, a7)
	a = m.M
	if b3 == 0 {
		eB = a7
		eC = 982
		eD = 0
		eE = bt
		goto D
	}
	wd = m.G1
	TA = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[89])))
	aHC = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[95])))
	aHD = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[334])))
	bu = Fn9146(m, b3, a7, TA, TA, aHC, aHD)
	a = m.M
	if bu == 0 {
		eB = a7
		eC = 982
		eD = b3
		eE = bt
		goto D
	}
	if a7 == bt {
		goto q4
	}
	aHE = m.G1
	aHF = m.Env.PyDict_SetItemString(m, bu, aHE+96764, bt)
	a = m.M
	if !(0 <= aHF) {
		ab = a7
		ac = 982
		ad = bu
		ae = b3
		af = bt
		goto f
	}
q4:
	TB = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < TB {
		goto iY
	}
	TC = TB + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = TC
	if TC != 0 {
		goto iY
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
iY:
	we = 0
	wf = 990
	aHG = m.G1
	aHH = *(*int32)(unsafe.Add(a, uint32(aHG)+uint32(_consts[73])))
	i1 = Fn9144(m, aHH)
	a = m.M
	if i1 == we {
		ab = a7
		ac = wf
		ad = bu
		ae = b3
		af = we
		goto f
	}
	TD = m.G1
	aHI = *(*int32)(unsafe.Add(a, uint32(TD)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aHI
	aR4 = *(*int64)(unsafe.Add(a, uint32(TD)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aR4
	lH = Fn9145(m, b+48, 3)
	a = m.M
	if lH == 0 {
		by = a7
		bz = 991
		bA = bu
		bB = b3
		bC = we
		bD = i1
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lH
	wg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wg
	TE = m.G1
	aHJ = *(*int32)(unsafe.Add(a, uint32(TE)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aHJ
	i2 = *(*int32)(unsafe.Add(a, uint32(TE)+uint32(_consts[319])))
	if i2 == wg {
		TN = lH
		TO = i1
		goto q5
	}
	TF = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < TF {
		goto q6
	}
	*(*int32)(unsafe.Add(a, uint32(i2))) = TF + 1
q6:
	i3 = m.Env.PyObject_Vectorcall(m, i1, b+52, int32(-2147483648), i2)
	a = m.M
	TG = *(*int32)(unsafe.Add(a, uint32(lH)))
	if 1073741823 < TG {
		goto iZ
	}
	TH = TG + -1
	*(*int32)(unsafe.Add(a, uint32(lH))) = TH
	if TH != 0 {
		goto iZ
	}
	m.Env.X_Py_Dealloc(m, lH)
	a = m.M
iZ:
	TI = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < TI {
		goto i0
	}
	TJ = TI + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = TJ
	if TJ != 0 {
		goto i0
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
i0:
	TK = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < TK {
		goto i1
	}
	TL = TK + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = TL
	if TL != 0 {
		goto i1
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
i1:
	if i3 != 0 {
		goto q7
	}
	TM = 0
	TN = TM
	TO = TM
q5:
	wh = 0
	gJ = a7
	gK = wf
	gL = TN
	gM = bu
	gN = b3
	gO = wh
	gP = wg
	gQ = wh
	gR = wh
	gS = TO
	goto H
q7:
	aHK = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	aHL = m.G16
	aHM = m.G1
	TP = *(*int32)(unsafe.Add(a, uint32(aHM)+uint32(_consts[128])))
	if aHK != aHL {
		goto q8
	}
	aHN = m.Env.PyDict_SetItem(m, bu, TP, i3)
	a = m.M
	TQ = aHN
q9:
	if 0 <= TQ {
		goto ra
	}
	st = 0
	y = a7
	z = wf
	A = bu
	B = b3
	C = i3
	D = st
	E = st
	F = st
	G = st
	goto c
q8:
	aHO = m.Env.PyObject_SetItem(m, bu, TP, i3)
	a = m.M
	TQ = aHO
	goto q9
ra:
	TR = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < TR {
		goto i2
	}
	TS = TR + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = TS
	if TS != 0 {
		goto i2
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
i2:
	aHP = m.G1
	aHQ = *(*int32)(unsafe.Add(a, uint32(aHP)+uint32(_consts[89])))
	i4 = Fn9149(m, b3, aHQ, a7, bu)
	a = m.M
	if i4 == 0 {
		jJ = a7
		jK = 982
		jL = bu
		jM = b3
		jN = 0
		goto O
	}
	aHR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i4)
	a = m.M
	TT = m.G1
	aHS = *(*int32)(unsafe.Add(a, uint32(TT)+uint32(_consts[1])))
	aHT = *(*int32)(unsafe.Add(a, uint32(TT)+uint32(_consts[89])))
	aHU = m.Env.PyDict_SetItem(m, aHS, aHT, i4)
	a = m.M
	if !(0 <= aHU) {
		su = 0
		y = a7
		z = 982
		A = bu
		B = b3
		C = i4
		D = su
		E = su
		F = su
		G = su
		goto c
	}
	TU = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < TU {
		goto i3
	}
	TV = TU + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = TV
	if TV != 0 {
		goto i3
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
i3:
	TW = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < TW {
		goto i4
	}
	TX = TW + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = TX
	if TX != 0 {
		goto i4
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
i4:
	TY = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < TY {
		goto i5
	}
	TZ = TY + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = TZ
	if TZ != 0 {
		goto i5
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
i5:
	T1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < T1 {
		goto i6
	}
	T2 = T1 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = T2
	if T2 != 0 {
		goto i6
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
i6:
	aHV = m.G1
	aHW = *(*int32)(unsafe.Add(a, uint32(aHV)+uint32(_consts[279])))
	lI = Fn9144(m, aHW)
	a = m.M
	if lI == 0 {
		f = b
		g = 1
		h = 996
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lI
	T3 = 996
	bv = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bv == 0 {
		qf = lI
		qg = T3
		goto T
	}
	T4 = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < T4 {
		goto i7
	}
	T5 = T4 + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = T5
	if T5 != 0 {
		goto i7
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
i7:
	T6 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < T6 {
		goto rb
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = T6 + 1
rb:
	a8 = Fn9151(m, bv)
	a = m.M
	if a8 == 0 {
		s6 = T3
		p3 = bv
		goto an
	}
	T7 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < T7 {
		goto i8
	}
	T8 = T7 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = T8
	if T8 != 0 {
		goto i8
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
i8:
	b4 = Fn9152(m, a8)
	a = m.M
	if b4 == 0 {
		eF = 996
		eG = a8
		eH = bv
		goto C
	}
	wi = m.G1
	T9 = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[90])))
	aHX = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[95])))
	aHY = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[337])))
	bw = Fn9146(m, b4, a8, T9, T9, aHX, aHY)
	a = m.M
	if bw == 0 {
		jJ = b4
		jK = 996
		jL = a8
		jM = bv
		jN = 0
		goto O
	}
	if a8 == bv {
		goto rc
	}
	aHZ = m.G1
	aH0 = m.Env.PyDict_SetItemString(m, bw, aHZ+96764, bv)
	a = m.M
	if !(0 <= aH0) {
		ab = b4
		ac = 996
		ad = a8
		ae = bv
		af = bw
		goto f
	}
rc:
	Ua = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < Ua {
		goto i9
	}
	Ub = Ua + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = Ub
	if Ub != 0 {
		goto i9
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
i9:
	Uc = 0
	wj = 1004
	aH1 = m.G1
	aH2 = *(*int32)(unsafe.Add(a, uint32(aH1)+uint32(_consts[73])))
	i5 = Fn9144(m, aH2)
	a = m.M
	if i5 == 0 {
		sv = 0
		y = b4
		z = wj
		A = a8
		B = sv
		C = bw
		D = sv
		E = sv
		F = sv
		G = Uc
		goto c
	}
	sw = m.G1
	aH3 = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH3
	aR5 = *(*int64)(unsafe.Add(a, uint32(sw)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aR5
	aH4 = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH4
	aR6 = *(*int64)(unsafe.Add(a, uint32(sw)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_rotl(aR6, int64(32))
	lJ = Fn9145(m, b+48, 6)
	a = m.M
	if lJ == 0 {
		sx = 0
		jT = b4
		jU = 1005
		jV = i5
		jW = a8
		jX = sx
		jY = bw
		jZ = sx
		j0 = sx
		j1 = sx
		j2 = Uc
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lJ
	wk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wk
	wl = m.G1
	aH5 = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH5
	aH6 = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH6
	i6 = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[322])))
	if i6 == wk {
		Ul = lJ
		Um = i5
		goto rd
	}
	Ud = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < Ud {
		goto re
	}
	*(*int32)(unsafe.Add(a, uint32(i6))) = Ud + 1
re:
	i7 = m.Env.PyObject_Vectorcall(m, i5, b+48|4, int32(-2147483648), i6)
	a = m.M
	Ue = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < Ue {
		goto ja
	}
	Uf = Ue + -1
	*(*int32)(unsafe.Add(a, uint32(lJ))) = Uf
	if Uf != 0 {
		goto ja
	}
	m.Env.X_Py_Dealloc(m, lJ)
	a = m.M
ja:
	Ug = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < Ug {
		goto jb
	}
	Uh = Ug + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = Uh
	if Uh != 0 {
		goto jb
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
jb:
	Ui = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < Ui {
		goto jc
	}
	Uj = Ui + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = Uj
	if Uj != 0 {
		goto jc
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
jc:
	if i7 != 0 {
		goto rf
	}
	Uk = 0
	Ul = Uk
	Um = Uk
rd:
	o6 = 0
	i = b4
	j = b
	k = e
	l = wj
	n = Ul
	o = Um
	p = o6
	q = a8
	r = wk
	s = bw
	t = o6
	u = o6
	v = o6
	w = o6
	goto b
rf:
	aH7 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	aH8 = m.G16
	aH9 = m.G1
	Un = *(*int32)(unsafe.Add(a, uint32(aH9)+uint32(_consts[128])))
	if aH7 != aH8 {
		goto rg
	}
	aIa = m.Env.PyDict_SetItem(m, bw, Un, i7)
	a = m.M
	Uo = aIa
rh:
	if 0 <= Uo {
		goto ri
	}
	ab = b4
	ac = wj
	ad = a8
	ae = i7
	af = bw
	goto f
rg:
	aIb = m.Env.PyObject_SetItem(m, bw, Un, i7)
	a = m.M
	Uo = aIb
	goto rh
ri:
	Up = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < Up {
		goto jd
	}
	Uq = Up + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = Uq
	if Uq != 0 {
		goto jd
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
jd:
	aIc = m.G1
	aId = *(*int32)(unsafe.Add(a, uint32(aIc)+uint32(_consts[90])))
	i8 = Fn9149(m, b4, aId, a8, bw)
	a = m.M
	if i8 == 0 {
		Ur = 0
		by = b4
		bz = 996
		bA = a8
		bB = Ur
		bC = bw
		bD = Ur
		goto l
	}
	aIe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i8)
	a = m.M
	Us = m.G1
	aIf = *(*int32)(unsafe.Add(a, uint32(Us)+uint32(_consts[1])))
	aIg = *(*int32)(unsafe.Add(a, uint32(Us)+uint32(_consts[90])))
	aIh = m.Env.PyDict_SetItem(m, aIf, aIg, i8)
	a = m.M
	if !(0 <= aIh) {
		ab = b4
		ac = 996
		ad = a8
		ae = i8
		af = bw
		goto f
	}
	Ut = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < Ut {
		goto je
	}
	Uu = Ut + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = Uu
	if Uu != 0 {
		goto je
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
je:
	Uv = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < Uv {
		goto jf
	}
	Uw = Uv + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = Uw
	if Uw != 0 {
		goto jf
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
jf:
	Ux = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < Ux {
		goto jg
	}
	Uy = Ux + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = Uy
	if Uy != 0 {
		goto jg
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
jg:
	Uz = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Uz {
		goto jh
	}
	UA = Uz + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = UA
	if UA != 0 {
		goto jh
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
jh:
	aIi = m.G1
	aIj = *(*int32)(unsafe.Add(a, uint32(aIi)+uint32(_consts[279])))
	lK = Fn9144(m, aIj)
	a = m.M
	if lK == 0 {
		f = b
		g = 1
		h = 1018
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lK
	bx = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bx == 0 {
		aQ = 1018
		aR = lK
		goto i
	}
	UB = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < UB {
		goto ji
	}
	UC = UB + -1
	*(*int32)(unsafe.Add(a, uint32(lK))) = UC
	if UC != 0 {
		goto ji
	}
	m.Env.X_Py_Dealloc(m, lK)
	a = m.M
ji:
	UD = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < UD {
		goto rj
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = UD + 1
rj:
	sy = 1018
	aC = Fn9151(m, bx)
	a = m.M
	if aC == 0 {
		p1 = bx
		s5 = sy
		goto ao
	}
	UE = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < UE {
		goto jj
	}
	UF = UE + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = UF
	if UF != 0 {
		goto jj
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
jj:
	aP = Fn9152(m, aC)
	a = m.M
	if aP == 0 {
		w6 = bx
		w7 = sy
		w8 = aC
		goto bq
	}
	wm = m.G1
	UG = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[91])))
	aIk = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[95])))
	aIl = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[342])))
	am = Fn9146(m, aP, aC, UG, UG, aIk, aIl)
	a = m.M
	if am == 0 {
		l1 = bx
		l2 = sy
		l3 = aP
		l4 = aC
		goto P
	}
	if aC == bx {
		goto rk
	}
	aIm = m.G1
	aIn = m.Env.PyDict_SetItemString(m, am, aIm+96764, bx)
	a = m.M
	if aIn < 0 {
		p6 = bx
		p7 = sy
		p8 = aP
		p9 = aC
		qa = am
		goto U
	}
rk:
	UH = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < UH {
		goto jk
	}
	UI = UH + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = UI
	if UI != 0 {
		goto jk
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
jk:
	UJ = 0
	aIo = m.G1
	aIp = *(*int32)(unsafe.Add(a, uint32(aIo)+uint32(_consts[73])))
	i9 = Fn9144(m, aIp)
	a = m.M
	if i9 == 0 {
		U = 1026
		V = aP
		W = aC
		X = am
		Y = UJ
		Z = 0
		goto e
	}
	aIq = m.G1
	aIr = *(*int32)(unsafe.Add(a, uint32(aIq)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aIr
	lL = Fn9145(m, b+48, 1)
	a = m.M
	if lL == 0 {
		U = 1027
		V = aP
		W = aC
		X = am
		Y = UJ
		Z = i9
		goto e
	}
	aIs = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aIs
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lL
	wn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wn
	aIt = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(aIt)+uint32(_consts[344])))
	if ja == wn {
		US = lL
		UT = i9
		goto rl
	}
	UK = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < UK {
		goto rm
	}
	*(*int32)(unsafe.Add(a, uint32(ja))) = UK + 1
rm:
	jb = m.Env.PyObject_Vectorcall(m, i9, b+52, int32(-2147483648), ja)
	a = m.M
	UL = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < UL {
		goto jl
	}
	UM = UL + -1
	*(*int32)(unsafe.Add(a, uint32(lL))) = UM
	if UM != 0 {
		goto jl
	}
	m.Env.X_Py_Dealloc(m, lL)
	a = m.M
jl:
	UN = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < UN {
		goto jm
	}
	UO = UN + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = UO
	if UO != 0 {
		goto jm
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
jm:
	UP = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < UP {
		goto jn
	}
	UQ = UP + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = UQ
	if UQ != 0 {
		goto jn
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
jn:
	if jb != 0 {
		goto rn
	}
	UR = 0
	US = UR
	UT = UR
rl:
	acg = 1026
	ach = US
	aci = wn
	acj = aP
	ack = aC
	acl = am
	acm = UT
	goto eX
rn:
	aIu = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aIv = m.G16
	aIw = m.G1
	UU = *(*int32)(unsafe.Add(a, uint32(aIw)+uint32(_consts[128])))
	if aIu != aIv {
		goto ro
	}
	aIx = m.Env.PyDict_SetItem(m, am, UU, jb)
	a = m.M
	UV = aIx
rp:
	UW = 0
	if UW <= UV {
		goto rq
	}
	sT = jb
	sU = 1026
	sV = UW
	sW = aP
	sX = aC
	sY = am
bN:
	w0 = sT
	w1 = sU
	w2 = sV
	w3 = sW
	w4 = sY
	w5 = sX
jo:
	sZ = 0
	fb = w0
	fc = w1
	fd = w2
	fe = w3
	ff = w4
	fg = w5
	fh = sZ
	fi = sZ
	fj = sZ
	fk = sZ
	goto F
ro:
	aIy = m.Env.PyObject_SetItem(m, am, UU, jb)
	a = m.M
	UV = aIy
	goto rp
rq:
	UX = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < UX {
		goto jp
	}
	UY = UX + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = UY
	if UY != 0 {
		goto jp
	}
	m.Env.X_Py_Dealloc(m, jb)
	a = m.M
jp:
	wo = 1031
	f8 = m.Env.PyDict_New(m)
	a = m.M
	if f8 == 0 {
		UZ = 0
		U = wo
		V = aP
		W = aC
		X = am
		Y = UZ
		Z = UZ
		goto e
	}
	U0 = 0
	U1 = m.G1
	aIz = *(*int32)(unsafe.Add(a, uint32(U1)+uint32(_consts[109])))
	aIA = *(*int32)(unsafe.Add(a, uint32(U1)+uint32(_consts[137])))
	aIB = m.Env.PyDict_SetItem(m, f8, aIz, aIA)
	a = m.M
	if aIB < U0 {
		abL = U0
		goto jq
	}
	sz = 0
	o7 = m.G1
	aIC = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[345])))
	aID = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[95])))
	aIE = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[1])))
	aIF = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[346])))
	jc = Fn9147(m, o7+904624, sz, aIC, sz, aID, aIE, aIF)
	a = m.M
	if jc == sz {
		abL = sz
		goto jq
	}
	aIG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jc)+76)) = f8
	o8 = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < o8 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = o8 + 1
	if o8 == 1073741823 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = o8
	if o8 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
bO:
	U2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U2
	aIH = m.G1
	aII = *(*int32)(unsafe.Add(a, uint32(aIH)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jc
	jd = Fn9148(m, aII, b+52, -2147483647)
	a = m.M
	U3 = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < U3 {
		goto jr
	}
	U4 = U3 + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = U4
	if U4 != 0 {
		goto jr
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
jr:
	if jd != 0 {
		goto rr
	}
	U = wo
	V = aP
	W = aC
	X = am
	Y = 0
	Z = U2
	goto e
jq:
	abM = 0
	an = b
	ao = e
	ap = wo
	aq = aP
	ar = aC
	as = f8
	at = abM
	au = am
	av = abM
	aw = abL
	goto h
rr:
	aIJ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aIK = m.G16
	aIL = m.G1
	U5 = *(*int32)(unsafe.Add(a, uint32(aIL)+uint32(_consts[149])))
	if aIJ != aIK {
		goto rs
	}
	aIM = m.Env.PyDict_SetItem(m, am, U5, jd)
	a = m.M
	U6 = aIM
rt:
	U7 = 0
	if U7 <= U6 {
		goto ru
	}
	sT = jd
	sU = 1031
	sV = U7
	sW = aP
	sX = aC
	sY = am
	goto bN
rs:
	aIN = m.Env.PyObject_SetItem(m, am, U5, jd)
	a = m.M
	U6 = aIN
	goto rt
ru:
	U8 = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < U8 {
		goto js
	}
	U9 = U8 + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = U9
	if U9 != 0 {
		goto js
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
js:
	aIO = m.G1
	aIP = *(*int32)(unsafe.Add(a, uint32(aIO)+uint32(_consts[91])))
	je = Fn9149(m, aP, aIP, aC, am)
	a = m.M
	if je == 0 {
		Va = 0
		U = 1018
		V = aP
		W = aC
		X = am
		Y = Va
		Z = Va
		goto e
	}
	aIQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, je)
	a = m.M
	Vb = 0
	Vc = m.G1
	aIR = *(*int32)(unsafe.Add(a, uint32(Vc)+uint32(_consts[1])))
	aIS = *(*int32)(unsafe.Add(a, uint32(Vc)+uint32(_consts[91])))
	aIT = m.Env.PyDict_SetItem(m, aIR, aIS, je)
	a = m.M
	if !(Vb <= aIT) {
		sT = je
		sU = 1018
		sV = Vb
		sW = aP
		sX = aC
		sY = am
		goto bN
	}
	Vd = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < Vd {
		goto jt
	}
	Ve = Vd + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = Ve
	if Ve != 0 {
		goto jt
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
jt:
	Vf = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < Vf {
		goto ju
	}
	Vg = Vf + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = Vg
	if Vg != 0 {
		goto ju
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ju:
	Vh = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < Vh {
		goto jv
	}
	Vi = Vh + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = Vi
	if Vi != 0 {
		goto jv
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
jv:
	Vj = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < Vj {
		goto jw
	}
	Vk = Vj + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = Vk
	if Vk != 0 {
		goto jw
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
jw:
	f9 = m.Env.PyDict_New(m)
	a = m.M
	if f9 == 0 {
		f = b
		g = 1
		h = 1037
		goto a
	}
	Vl = 0
	Vm = m.G1
	aIU = *(*int32)(unsafe.Add(a, uint32(Vm)+uint32(_consts[109])))
	aIV = *(*int32)(unsafe.Add(a, uint32(Vm)+uint32(_consts[133])))
	aIW = m.Env.PyDict_SetItem(m, f9, aIU, aIV)
	a = m.M
	if Vl <= aIW {
		goto rv
	}
	Vn = 0
	abH = 1037
	abI = Vl
	abJ = Vn
	abK = Vn
rw:
	wZ = 0
	an = b
	ao = e
	ap = abH
	aq = wZ
	ar = f9
	as = wZ
	at = wZ
	au = abI
	av = abJ
	aw = abK
	goto h
rv:
	wp = 0
	o9 = m.G1
	aIX = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[347])))
	aIY = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[95])))
	aIZ = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[1])))
	aI0 = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[348])))
	ga = Fn9147(m, o9+904640, wp, aIX, wp, aIY, aIZ, aI0)
	a = m.M
	if ga == 0 {
		Vo = 0
		abH = 1037
		abI = Vo
		abJ = wp
		abK = Vo
		goto rw
	}
	aI1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ga)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ga)+76)) = f9
	pa = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < pa {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(f9))) = pa + 1
	if pa == 1073741823 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(f9))) = pa
	if pa != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
bP:
	wq = 0
	Vp = m.G1
	aI2 = *(*int32)(unsafe.Add(a, uint32(Vp)+uint32(_consts[1])))
	aI3 = *(*int32)(unsafe.Add(a, uint32(Vp)+uint32(_consts[347])))
	aI4 = m.Env.PyDict_SetItem(m, aI2, aI3, ga)
	a = m.M
	if !(wq <= aI4) {
		ch = 1037
		ci = ga
		cj = wq
		goto r
	}
	Vq = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < Vq {
		goto jx
	}
	Vr = Vq + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = Vr
	if Vr != 0 {
		goto jx
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
jx:
	aI5 = m.G1
	aI6 = *(*int32)(unsafe.Add(a, uint32(aI5)+uint32(_consts[32])))
	cH = Fn9144(m, aI6)
	a = m.M
	if cH == 0 {
		f = b
		g = 1
		h = 1047
		goto a
	}
	aI7 = m.G18
	if cH == aI7 {
		goto jy
	}
	aI8 = m.G17
	if cH == aI8 {
		goto jy
	}
	aI9 = m.G5
	if cH != aI9 {
		goto rx
	}
jy:
	aJa = m.G18
	Vu = base.B2i32(cH == aJa)
ry:
	Vv = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < Vv {
		goto jz
	}
	Vw = Vv + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = Vw
	if Vw != 0 {
		goto jz
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
jz:
	if Vu == 0 {
		goto rz
	}
	aJb = m.G1
	aJc = *(*int32)(unsafe.Add(a, uint32(aJb)+uint32(_consts[33])))
	jf = Fn9144(m, aJc)
	a = m.M
	if jf != 0 {
		goto rA
	}
	f = b
	g = 1
	h = 1048
	goto a
jA:
	sS = 0
	mv = b
	mw = e
	mx = abE
	my = abF
	mz = sS
	mA = sS
	mB = abG
	mC = sS
	mD = sS
	goto Z
rx:
	Vs = 0
	Vt = m.Env.PyObject_IsTrue(m, cH)
	a = m.M
	if Vs <= Vt {
		Vu = Vt
		goto ry
	}
	abE = 1047
	abF = cH
	abG = Vs
	goto jA
aq:
	sR = 0
	an = b
	ao = e
	ap = 1074
	aq = sR
	ar = cI
	as = sR
	at = sR
	au = ag
	av = sR
	aw = sQ
	goto h
jB:
	wY = 0
	an = b
	ao = e
	ap = abB
	aq = wY
	ar = cJ
	as = wY
	at = wY
	au = ag
	av = abC
	aw = abD
	goto h
bQ:
	abB = 1083
	abC = 0
	abD = wX
	goto jB
jC:
	wW = 0
	an = b
	ao = e
	ap = aby
	aq = wW
	ar = er
	as = wW
	at = wW
	au = ag
	av = abz
	aw = abA
	goto h
jD:
	aby = 1091
	abz = 0
	abA = abx
	goto jC
V:
	aKj = m.G1
	aKk = *(*int32)(unsafe.Add(a, uint32(aKj)+uint32(_consts[53])))
	ge = Fn9144(m, aKk)
	a = m.M
	if ge != 0 {
		goto rB
	}
	f = b
	g = 1
	h = 1096
	goto a
jE:
	m.Env.X_Py_Dealloc(m, Wp)
	a = m.M
	goto V
rz:
	sA = m.G1
	aJh = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[4])))
	VE = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[74])))
	aJi = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[95])))
	aJj = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[349])))
	ag = Fn9146(m, 0, aJh, VE, VE, aJi, aJj)
	a = m.M
	if ag != 0 {
		goto rC
	}
	f = b
	g = 1
	h = 1051
	goto a
rA:
	aJd = m.G1
	aR7 = *(*int64)(unsafe.Add(a, uint32(aJd)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR7
	lM = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if lM == 0 {
		ch = 1048
		ci = jf
		cj = wq
		goto r
	}
	lN = Fn9153(m, jf, lM)
	a = m.M
	if lN == 0 {
		wr = 0
		U = 1048
		V = jf
		W = lM
		X = wr
		Y = wr
		Z = wr
		goto e
	}
	Vx = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < Vx {
		goto jF
	}
	Vy = Vx + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = Vy
	if Vy != 0 {
		goto jF
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
jF:
	Vz = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < Vz {
		goto jG
	}
	VA = Vz + -1
	*(*int32)(unsafe.Add(a, uint32(lM))) = VA
	if VA != 0 {
		goto jG
	}
	m.Env.X_Py_Dealloc(m, lM)
	a = m.M
jG:
	VB = m.G1
	aJe = *(*int32)(unsafe.Add(a, uint32(VB)+uint32(_consts[1])))
	aJf = *(*int32)(unsafe.Add(a, uint32(VB)+uint32(_consts[74])))
	aJg = m.Env.PyDict_SetItem(m, aJe, aJf, lN)
	a = m.M
	if !(0 <= aJg) {
		b8 = b
		b9 = e
		ca = 1048
		cb = lN
		goto s
	}
	VC = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < VC {
		goto V
	}
	VD = VC + -1
	*(*int32)(unsafe.Add(a, uint32(lN))) = VD
	if VD == 0 {
		Wp = lN
		goto jE
	}
	goto V
rC:
	cI = m.Env.PyDict_New(m)
	a = m.M
	if cI == 0 {
		b8 = b
		b9 = e
		ca = 1074
		cb = ag
		goto s
	}
	VF = 0
	VG = m.G1
	aJk = *(*int32)(unsafe.Add(a, uint32(VG)+uint32(_consts[351])))
	aJl = *(*int32)(unsafe.Add(a, uint32(VG)+uint32(_consts[352])))
	aJm = m.Env.PyDict_SetItem(m, cI, aJk, aJl)
	a = m.M
	if aJm < VF {
		sQ = VF
		goto aq
	}
	VH = 0
	VI = m.G1
	aJn = *(*int32)(unsafe.Add(a, uint32(VI)+uint32(_consts[353])))
	aJo = *(*int32)(unsafe.Add(a, uint32(VI)+uint32(_consts[60])))
	aJp = m.Env.PyDict_SetItem(m, cI, aJn, aJo)
	a = m.M
	if aJp < VH {
		sQ = VH
		goto aq
	}
	VJ = 0
	VK = m.G1
	aJq = *(*int32)(unsafe.Add(a, uint32(VK)+uint32(_consts[109])))
	aJr = *(*int32)(unsafe.Add(a, uint32(VK)+uint32(_consts[122])))
	aJs = m.Env.PyDict_SetItem(m, cI, aJq, aJr)
	a = m.M
	if aJs < VJ {
		sQ = VJ
		goto aq
	}
	ws = 0
	pb = m.G1
	aJt = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[354])))
	aJu = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[95])))
	aJv = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[1])))
	aJw = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[355])))
	gb = Fn9147(m, pb+904664, 2, aJt, ws, aJu, aJv, aJw)
	a = m.M
	if gb == ws {
		sQ = ws
		goto aq
	}
	aJx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gb)+76)) = cI
	pc = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < pc {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = pc + 1
	if pc == 1073741823 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = pc
	if pc != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
bR:
	jg = Fn9150(m, gb)
	a = m.M
	if jg == 0 {
		eF = 1074
		eG = gb
		eH = ag
		goto C
	}
	VL = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < VL {
		goto jH
	}
	VM = VL + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = VM
	if VM != 0 {
		goto jH
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
jH:
	aJy = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aJz = m.G16
	aJA = m.G1
	VN = *(*int32)(unsafe.Add(a, uint32(aJA)+uint32(_consts[125])))
	if aJy != aJz {
		goto rD
	}
	aJB = m.Env.PyDict_SetItem(m, ag, VN, jg)
	a = m.M
	VO = aJB
rE:
	VP = 0
	if VP <= VO {
		goto rF
	}
	gz = 1074
	gA = jg
	gB = ag
	gC = VP
	goto K
rD:
	aJC = m.Env.PyObject_SetItem(m, ag, VN, jg)
	a = m.M
	VO = aJC
	goto rE
rF:
	VQ = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < VQ {
		goto jI
	}
	VR = VQ + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = VR
	if VR != 0 {
		goto jI
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
jI:
	cJ = m.Env.PyDict_New(m)
	a = m.M
	if cJ == 0 {
		b8 = b
		b9 = e
		ca = 1083
		cb = ag
		goto s
	}
	VS = 0
	VT = m.G1
	aJD = *(*int32)(unsafe.Add(a, uint32(VT)+uint32(_consts[41])))
	aJE = *(*int32)(unsafe.Add(a, uint32(VT)+uint32(_consts[122])))
	aJF = m.Env.PyDict_SetItem(m, cJ, aJD, aJE)
	a = m.M
	if aJF < VS {
		wX = VS
		goto bQ
	}
	VU = 0
	VV = m.G1
	aJG = *(*int32)(unsafe.Add(a, uint32(VV)+uint32(_consts[121])))
	aJH = *(*int32)(unsafe.Add(a, uint32(VV)+uint32(_consts[220])))
	aJI = m.Env.PyDict_SetItem(m, cJ, aJG, aJH)
	a = m.M
	if aJI < VU {
		wX = VU
		goto bQ
	}
	VW = 0
	VX = m.G1
	aJJ = *(*int32)(unsafe.Add(a, uint32(VX)+uint32(_consts[109])))
	aJK = *(*int32)(unsafe.Add(a, uint32(VX)+uint32(_consts[63])))
	aJL = m.Env.PyDict_SetItem(m, cJ, aJJ, aJK)
	a = m.M
	if aJL < VW {
		wX = VW
		goto bQ
	}
	VY = 0
	pd = m.G1
	aJM = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[356])))
	aJN = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[95])))
	aJO = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[1])))
	aJP = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[357])))
	gc = Fn9147(m, pd+904680, 2, aJM, VY, aJN, aJO, aJP)
	a = m.M
	if gc == 0 {
		abB = 1083
		abC = VY
		abD = 0
		goto jB
	}
	aJQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gc)+76)) = cJ
	pe = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < pe {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = pe + 1
	if pe == 1073741823 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = pe
	if pe != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bS:
	jh = Fn9150(m, gc)
	a = m.M
	if jh == 0 {
		eF = 1083
		eG = gc
		eH = ag
		goto C
	}
	VZ = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < VZ {
		goto jJ
	}
	V0 = VZ + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = V0
	if V0 != 0 {
		goto jJ
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
jJ:
	aJR = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aJS = m.G16
	aJT = m.G1
	V1 = *(*int32)(unsafe.Add(a, uint32(aJT)+uint32(_consts[223])))
	if aJR != aJS {
		goto rG
	}
	aJU = m.Env.PyDict_SetItem(m, ag, V1, jh)
	a = m.M
	V2 = aJU
rH:
	V3 = 0
	if V3 <= V2 {
		goto rI
	}
	gz = 1083
	gA = jh
	gB = ag
	gC = V3
	goto K
rG:
	aJV = m.Env.PyObject_SetItem(m, ag, V1, jh)
	a = m.M
	V2 = aJV
	goto rH
rI:
	V4 = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < V4 {
		goto jK
	}
	V5 = V4 + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = V5
	if V5 != 0 {
		goto jK
	}
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
jK:
	er = m.Env.PyDict_New(m)
	a = m.M
	if er == 0 {
		b8 = b
		b9 = e
		ca = 1091
		cb = ag
		goto s
	}
	V6 = 0
	V7 = m.G1
	aJW = *(*int32)(unsafe.Add(a, uint32(V7)+uint32(_consts[358])))
	aJX = *(*int32)(unsafe.Add(a, uint32(V7)+uint32(_consts[137])))
	aJY = m.Env.PyDict_SetItem(m, er, aJW, aJX)
	a = m.M
	if aJY < V6 {
		abx = V6
		goto jD
	}
	V8 = 0
	V9 = m.G1
	aJZ = *(*int32)(unsafe.Add(a, uint32(V9)+uint32(_consts[109])))
	aJ0 = *(*int32)(unsafe.Add(a, uint32(V9)+uint32(_consts[137])))
	aJ1 = m.Env.PyDict_SetItem(m, er, aJZ, aJ0)
	a = m.M
	if aJ1 < V8 {
		abx = V8
		goto jD
	}
	Wa = 0
	pf = m.G1
	aJ2 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[359])))
	aJ3 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[95])))
	aJ4 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[1])))
	aJ5 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[360])))
	gd = Fn9147(m, pf+904696, 2, aJ2, Wa, aJ3, aJ4, aJ5)
	a = m.M
	if gd == 0 {
		aby = 1091
		abz = Wa
		abA = 0
		goto jC
	}
	aJ6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gd)+76)) = er
	pg = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < pg {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = pg + 1
	if pg == 1073741823 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = pg
	if pg != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
bT:
	ji = Fn9150(m, gd)
	a = m.M
	if ji == 0 {
		eF = 1091
		eG = gd
		eH = ag
		goto C
	}
	Wb = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < Wb {
		goto jL
	}
	Wc = Wb + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = Wc
	if Wc != 0 {
		goto jL
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
jL:
	aJ7 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aJ8 = m.G16
	aJ9 = m.G1
	Wd = *(*int32)(unsafe.Add(a, uint32(aJ9)+uint32(_consts[361])))
	if aJ7 != aJ8 {
		goto rJ
	}
	aKa = m.Env.PyDict_SetItem(m, ag, Wd, ji)
	a = m.M
	We = aKa
rK:
	Wf = 0
	if Wf <= We {
		goto rL
	}
	gz = 1091
	gA = ji
	gB = ag
	gC = Wf
	goto K
rJ:
	aKb = m.Env.PyObject_SetItem(m, ag, Wd, ji)
	a = m.M
	We = aKb
	goto rK
rL:
	Wg = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < Wg {
		goto jM
	}
	Wh = Wg + -1
	*(*int32)(unsafe.Add(a, uint32(ji))) = Wh
	if Wh != 0 {
		goto jM
	}
	m.Env.X_Py_Dealloc(m, ji)
	a = m.M
jM:
	Wi = m.G1
	aKc = *(*int32)(unsafe.Add(a, uint32(Wi)+uint32(_consts[4])))
	aKd = *(*int32)(unsafe.Add(a, uint32(Wi)+uint32(_consts[74])))
	aKe = m.G8
	jj = Fn9149(m, aKe, aKd, aKc, ag)
	a = m.M
	if jj == 0 {
		b8 = b
		b9 = e
		ca = 1051
		cb = ag
		goto s
	}
	aKf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jj)
	a = m.M
	Wj = 0
	Wk = m.G1
	aKg = *(*int32)(unsafe.Add(a, uint32(Wk)+uint32(_consts[1])))
	aKh = *(*int32)(unsafe.Add(a, uint32(Wk)+uint32(_consts[74])))
	aKi = m.Env.PyDict_SetItem(m, aKg, aKh, jj)
	a = m.M
	if !(Wj <= aKi) {
		gz = 1051
		gA = jj
		gB = ag
		gC = Wj
		goto K
	}
	Wl = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < Wl {
		goto jN
	}
	Wm = Wl + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = Wm
	if Wm != 0 {
		goto jN
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
jN:
	Wn = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < Wn {
		goto V
	}
	Wo = Wn + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = Wo
	if Wo != 0 {
		goto V
	}
	Wp = ag
	goto jE
rB:
	aKl = m.G1
	Wq = *(*int32)(unsafe.Add(a, uint32(aKl)+uint32(_consts[362])))
	aKm = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	Wr = *(*int32)(unsafe.Add(a, uint32(aKm)+72))
	if Wr == 0 {
		goto rM
	}
	aKn = m.T0[Wr].(func(*base.Module, int32, int32) int32)(m, ge, Wq)
	a = m.M
	jk = aKn
rN:
	if jk != 0 {
		goto rO
	}
	b8 = b
	b9 = e
	ca = 1096
	cb = ge
	goto s
rM:
	aKo = m.Env.PyObject_GetAttr(m, ge, Wq)
	a = m.M
	jk = aKo
	goto rN
rO:
	Ws = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < Ws {
		goto jO
	}
	Wt = Ws + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = Wt
	if Wt != 0 {
		goto jO
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
jO:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jk
	Wu = 0
	a9 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a9 == 0 {
		ph = 0
		an = b
		ao = e
		ap = 1096
		aq = ph
		ar = jk
		as = ph
		at = ph
		au = ph
		av = ph
		aw = Wu
		goto h
	}
	Wv = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < Wv {
		goto jP
	}
	Ww = Wv + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = Ww
	if Ww != 0 {
		goto jP
	}
	m.Env.X_Py_Dealloc(m, jk)
	a = m.M
jP:
	Wx = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Wx {
		goto rP
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = Wx + 1
rP:
	aa = Fn9151(m, a9)
	a = m.M
	if aa == 0 {
		sB = 0
		an = b
		ao = e
		ap = 1096
		aq = sB
		ar = a9
		as = sB
		at = sB
		au = a9
		av = sB
		aw = Wu
		goto h
	}
	Wy = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Wy {
		goto jQ
	}
	Wz = Wy + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = Wz
	if Wz != 0 {
		goto jQ
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
jQ:
	ah = Fn9152(m, aa)
	a = m.M
	if ah == 0 {
		eF = 1096
		eG = aa
		eH = a9
		goto C
	}
	wt = m.G1
	WA = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[75])))
	aKp = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[95])))
	aKq = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[363])))
	H = Fn9146(m, ah, aa, WA, WA, aKp, aKq)
	a = m.M
	if H == 0 {
		WB = 0
		U = 1096
		V = aa
		W = ah
		X = a9
		Y = WB
		Z = WB
		goto e
	}
	if aa == a9 {
		goto rQ
	}
	WC = 0
	aKr = m.G1
	aKs = m.Env.PyDict_SetItemString(m, H, aKr+96764, a9)
	a = m.M
	if !(WC <= aKs) {
		sT = H
		sU = 1096
		sV = WC
		sW = aa
		sX = ah
		sY = a9
		goto bN
	}
rQ:
	WD = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < WD {
		goto jR
	}
	WE = WD + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = WE
	if WE != 0 {
		goto jR
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
jR:
	aKt = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aKu = m.G16
	WF = m.G1
	WG = *(*int32)(unsafe.Add(a, uint32(WF)+uint32(_consts[364])))
	WH = *(*int32)(unsafe.Add(a, uint32(WF)+uint32(_consts[365])))
	if aKt != aKu {
		goto rR
	}
	aKv = m.Env.PyDict_SetItem(m, H, WH, WG)
	a = m.M
	WI = aKv
rS:
	wu = 0
	if wu <= WI {
		goto rT
	}
	w0 = H
	w1 = 1132
	w2 = wu
	w3 = aa
	w4 = 0
	w5 = ah
	goto jo
rR:
	aKw = m.Env.PyObject_SetItem(m, H, WH, WG)
	a = m.M
	WI = aKw
	goto rS
rT:
	wv = 1134
	es = m.Env.PyDict_New(m)
	a = m.M
	if es == 0 {
		abZ = H
		ab0 = wv
		ab1 = wu
		ab2 = aa
		ab3 = ah
		goto e1
	}
	WJ = m.G1
	aKx = *(*int32)(unsafe.Add(a, uint32(WJ)+uint32(_consts[366])))
	aKy = *(*int32)(unsafe.Add(a, uint32(WJ)+uint32(_consts[137])))
	aKz = m.Env.PyDict_SetItem(m, es, aKx, aKy)
	a = m.M
	if aKz < 0 {
		goto bU
	}
	WK = m.G1
	aKA = *(*int32)(unsafe.Add(a, uint32(WK)+uint32(_consts[367])))
	aKB = *(*int32)(unsafe.Add(a, uint32(WK)+uint32(_consts[137])))
	aKC = m.Env.PyDict_SetItem(m, es, aKA, aKB)
	a = m.M
	if aKC < 0 {
		goto bU
	}
	pi = m.G1
	ww = 0
	aKD = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[368])))
	aKE = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[95])))
	aKF = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[1])))
	aKG = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[369])))
	et = Fn9147(m, pi+904712, ww, aKD, ww, aKE, aKF, aKG)
	a = m.M
	if et == ww {
		goto bU
	}
	aKH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(et)+76)) = es
	pj = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < pj {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = pj + 1
	if pj == 1073741823 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = pj
	if pj != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
bV:
	aKI = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aKJ = m.G16
	aKK = m.G1
	WL = *(*int32)(unsafe.Add(a, uint32(aKK)+uint32(_consts[136])))
	if aKI != aKJ {
		goto rU
	}
	aKL = m.Env.PyDict_SetItem(m, H, WL, et)
	a = m.M
	WM = aKL
rV:
	if 0 <= WM {
		goto rW
	}
	jl = 0
	i = H
	j = b
	k = e
	l = wv
	n = et
	o = jl
	p = jl
	q = aa
	r = jl
	s = ah
	t = jl
	u = jl
	v = jl
	w = jl
	goto b
bU:
	ab = H
	ac = wv
	ad = aa
	ae = es
	af = ah
	goto f
rU:
	aKM = m.Env.PyObject_SetItem(m, H, WL, et)
	a = m.M
	WM = aKM
	goto rV
rW:
	WN = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < WN {
		goto jS
	}
	WO = WN + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = WO
	if WO != 0 {
		goto jS
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
jS:
	wx = 1138
	eu = m.Env.PyDict_New(m)
	a = m.M
	if eu == 0 {
		abv = wx
		goto jT
	}
	WP = m.G1
	aKN = *(*int32)(unsafe.Add(a, uint32(WP)+uint32(_consts[186])))
	aKO = *(*int32)(unsafe.Add(a, uint32(WP)+uint32(_consts[120])))
	aKP = m.Env.PyDict_SetItem(m, eu, aKN, aKO)
	a = m.M
	if aKP < 0 {
		goto bW
	}
	WQ = m.G1
	aKQ = *(*int32)(unsafe.Add(a, uint32(WQ)+uint32(_consts[109])))
	aKR = *(*int32)(unsafe.Add(a, uint32(WQ)+uint32(_consts[187])))
	aKS = m.Env.PyDict_SetItem(m, eu, aKQ, aKR)
	a = m.M
	if aKS < 0 {
		goto bW
	}
	pk = m.G1
	wy = 0
	aKT = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[370])))
	aKU = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[95])))
	aKV = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[1])))
	aKW = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[371])))
	ev = Fn9147(m, pk+904728, wy, aKT, wy, aKU, aKV, aKW)
	a = m.M
	if ev == wy {
		goto bW
	}
	aKX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ev)+76)) = eu
	pl = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < pl {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = pl + 1
	if pl == 1073741823 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = pl
	if pl != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
bX:
	aKY = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aKZ = m.G16
	aK0 = m.G1
	WR = *(*int32)(unsafe.Add(a, uint32(aK0)+uint32(_consts[190])))
	if aKY != aKZ {
		goto rX
	}
	aK1 = m.Env.PyDict_SetItem(m, H, WR, ev)
	a = m.M
	WS = aK1
rY:
	if 0 <= WS {
		goto rZ
	}
	ab = H
	ac = wx
	ad = aa
	ae = ev
	af = ah
	goto f
jT:
	abw = 0
	w0 = H
	w1 = abv
	w2 = abw
	w3 = aa
	w4 = abw
	w5 = ah
	goto jo
bW:
	jF = 0
	i = H
	j = b
	k = e
	l = wx
	n = eu
	o = jF
	p = jF
	q = aa
	r = jF
	s = ah
	t = jF
	u = jF
	v = jF
	w = jF
	goto b
rX:
	aK2 = m.Env.PyObject_SetItem(m, H, WR, ev)
	a = m.M
	WS = aK2
	goto rY
rZ:
	WT = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < WT {
		goto jU
	}
	WU = WT + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = WU
	if WU != 0 {
		goto jU
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
jU:
	sC = 1141
	cK = m.Env.PyDict_New(m)
	a = m.M
	if cK == 0 {
		abv = sC
		goto jT
	}
	WV = m.G1
	aK3 = *(*int32)(unsafe.Add(a, uint32(WV)+uint32(_consts[41])))
	aK4 = *(*int32)(unsafe.Add(a, uint32(WV)+uint32(_consts[122])))
	aK5 = m.Env.PyDict_SetItem(m, cK, aK3, aK4)
	a = m.M
	if aK5 < 0 {
		goto ar
	}
	WW = m.G1
	aK6 = *(*int32)(unsafe.Add(a, uint32(WW)+uint32(_consts[121])))
	aK7 = *(*int32)(unsafe.Add(a, uint32(WW)+uint32(_consts[220])))
	aK8 = m.Env.PyDict_SetItem(m, cK, aK6, aK7)
	a = m.M
	if aK8 < 0 {
		goto ar
	}
	WX = m.G1
	aK9 = *(*int32)(unsafe.Add(a, uint32(WX)+uint32(_consts[109])))
	aLa = *(*int32)(unsafe.Add(a, uint32(WX)+uint32(_consts[63])))
	aLb = m.Env.PyDict_SetItem(m, cK, aK9, aLa)
	a = m.M
	if aLb < 0 {
		goto ar
	}
	pm = m.G1
	aLc = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[372])))
	WY = 0
	aLd = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[95])))
	aLe = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[1])))
	aLf = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[373])))
	gf = Fn9147(m, pm+904744, 2, aLc, WY, aLd, aLe, aLf)
	a = m.M
	if gf == WY {
		goto ar
	}
	aLg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gf)+76)) = cK
	pn = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < pn {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = pn + 1
	if pn == 1073741823 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = pn
	if pn != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
bY:
	jm = Fn9150(m, gf)
	a = m.M
	if jm == 0 {
		wU = sC
		wV = gf
		goto bZ
	}
	WZ = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < WZ {
		goto jV
	}
	W0 = WZ + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = W0
	if W0 != 0 {
		goto jV
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
jV:
	aLh = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aLi = m.G16
	aLj = m.G1
	W1 = *(*int32)(unsafe.Add(a, uint32(aLj)+uint32(_consts[223])))
	if aLh != aLi {
		goto r0
	}
	aLk = m.Env.PyDict_SetItem(m, H, W1, jm)
	a = m.M
	W2 = aLk
r1:
	if 0 <= W2 {
		goto r2
	}
	ab = H
	ac = sC
	ad = aa
	ae = jm
	af = ah
	goto f
ar:
	ab = H
	ac = sC
	ad = aa
	ae = cK
	af = ah
	goto f
bZ:
	jE = 0
	i = H
	j = b
	k = e
	l = wU
	n = wV
	o = jE
	p = jE
	q = aa
	r = jE
	s = ah
	t = jE
	u = jE
	v = jE
	w = jE
	goto b
r0:
	aLl = m.Env.PyObject_SetItem(m, H, W1, jm)
	a = m.M
	W2 = aLl
	goto r1
r2:
	W3 = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < W3 {
		goto jW
	}
	W4 = W3 + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = W4
	if W4 != 0 {
		goto jW
	}
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
jW:
	sD = 1149
	cL = m.Env.PyDict_New(m)
	a = m.M
	if cL == 0 {
		sP = sD
		goto as
	}
	W5 = m.G1
	aLm = *(*int32)(unsafe.Add(a, uint32(W5)+uint32(_consts[351])))
	aLn = *(*int32)(unsafe.Add(a, uint32(W5)+uint32(_consts[352])))
	aLo = m.Env.PyDict_SetItem(m, cL, aLm, aLn)
	a = m.M
	if aLo < 0 {
		goto at
	}
	W6 = m.G1
	aLp = *(*int32)(unsafe.Add(a, uint32(W6)+uint32(_consts[353])))
	aLq = *(*int32)(unsafe.Add(a, uint32(W6)+uint32(_consts[60])))
	aLr = m.Env.PyDict_SetItem(m, cL, aLp, aLq)
	a = m.M
	if aLr < 0 {
		goto at
	}
	W7 = m.G1
	aLs = *(*int32)(unsafe.Add(a, uint32(W7)+uint32(_consts[109])))
	aLt = *(*int32)(unsafe.Add(a, uint32(W7)+uint32(_consts[122])))
	aLu = m.Env.PyDict_SetItem(m, cL, aLs, aLt)
	a = m.M
	if aLu < 0 {
		goto at
	}
	po = m.G1
	aLv = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[374])))
	W8 = 0
	aLw = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[95])))
	aLx = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[1])))
	aLy = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[375])))
	gg = Fn9147(m, po+904760, 2, aLv, W8, aLw, aLx, aLy)
	a = m.M
	if gg == W8 {
		goto at
	}
	aLz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gg)+76)) = cL
	pp = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < pp {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = pp + 1
	if pp == 1073741823 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = pp
	if pp != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
b0:
	jn = Fn9150(m, gg)
	a = m.M
	if jn == 0 {
		wU = sD
		wV = gg
		goto bZ
	}
	W9 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < W9 {
		goto jX
	}
	Xa = W9 + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = Xa
	if Xa != 0 {
		goto jX
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
jX:
	aLA = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aLB = m.G16
	aLC = m.G1
	Xb = *(*int32)(unsafe.Add(a, uint32(aLC)+uint32(_consts[125])))
	if aLA != aLB {
		goto r3
	}
	aLD = m.Env.PyDict_SetItem(m, H, Xb, jn)
	a = m.M
	Xc = aLD
r4:
	if 0 <= Xc {
		goto r5
	}
	ab = H
	ac = sD
	ad = aa
	ae = jn
	af = ah
	goto f
as:
	lV = 0
	fb = H
	fc = sP
	fd = lV
	fe = aa
	ff = lV
	fg = ah
	fh = lV
	fi = lV
	fj = lV
	fk = lV
	goto F
at:
	ab = H
	ac = sD
	ad = aa
	ae = cL
	af = ah
	goto f
r3:
	aLE = m.Env.PyObject_SetItem(m, H, Xb, jn)
	a = m.M
	Xc = aLE
	goto r4
r5:
	Xd = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < Xd {
		goto jY
	}
	Xe = Xd + -1
	*(*int32)(unsafe.Add(a, uint32(jn))) = Xe
	if Xe != 0 {
		goto jY
	}
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
jY:
	sE = 1170
	ew = m.Env.PyDict_New(m)
	a = m.M
	if ew == 0 {
		sP = sE
		goto as
	}
	Xf = m.G1
	aLF = *(*int32)(unsafe.Add(a, uint32(Xf)+uint32(_consts[358])))
	aLG = *(*int32)(unsafe.Add(a, uint32(Xf)+uint32(_consts[376])))
	aLH = m.Env.PyDict_SetItem(m, ew, aLF, aLG)
	a = m.M
	if aLH < 0 {
		goto b1
	}
	Xg = m.G1
	aLI = *(*int32)(unsafe.Add(a, uint32(Xg)+uint32(_consts[109])))
	aLJ = *(*int32)(unsafe.Add(a, uint32(Xg)+uint32(_consts[49])))
	aLK = m.Env.PyDict_SetItem(m, ew, aLI, aLJ)
	a = m.M
	if aLK < 0 {
		goto b1
	}
	pq = m.G1
	aLL = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[377])))
	Xh = 0
	aLM = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[95])))
	aLN = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[1])))
	aLO = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[378])))
	gh = Fn9147(m, pq+904776, 2, aLL, Xh, aLM, aLN, aLO)
	a = m.M
	if gh == Xh {
		goto b1
	}
	aLP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gh)+76)) = ew
	pr = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < pr {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = pr + 1
	if pr == 1073741823 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = pr
	if pr != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
b2:
	jo = Fn9150(m, gh)
	a = m.M
	if jo == 0 {
		wU = sE
		wV = gh
		goto bZ
	}
	Xi = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < Xi {
		goto jZ
	}
	Xj = Xi + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = Xj
	if Xj != 0 {
		goto jZ
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
jZ:
	aLQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aLR = m.G16
	aLS = m.G1
	Xk = *(*int32)(unsafe.Add(a, uint32(aLS)+uint32(_consts[361])))
	if aLQ != aLR {
		goto r6
	}
	aLT = m.Env.PyDict_SetItem(m, H, Xk, jo)
	a = m.M
	Xl = aLT
r7:
	if 0 <= Xl {
		goto r8
	}
	ab = H
	ac = sE
	ad = aa
	ae = jo
	af = ah
	goto f
b1:
	ab = H
	ac = sE
	ad = aa
	ae = ew
	af = ah
	goto f
r6:
	aLU = m.Env.PyObject_SetItem(m, H, Xk, jo)
	a = m.M
	Xl = aLU
	goto r7
r8:
	Xm = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < Xm {
		goto j0
	}
	Xn = Xm + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = Xn
	if Xn != 0 {
		goto j0
	}
	m.Env.X_Py_Dealloc(m, jo)
	a = m.M
j0:
	wz = 1178
	gi = m.Env.PyDict_New(m)
	a = m.M
	if gi == 0 {
		sP = wz
		goto as
	}
	Xo = m.G1
	aLV = *(*int32)(unsafe.Add(a, uint32(Xo)+uint32(_consts[109])))
	aLW = *(*int32)(unsafe.Add(a, uint32(Xo)+uint32(_consts[137])))
	aLX = m.Env.PyDict_SetItem(m, gi, aLV, aLW)
	a = m.M
	if aLX < 0 {
		goto j1
	}
	ps = m.G1
	wA = 0
	aLY = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[379])))
	aLZ = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[95])))
	aL0 = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[1])))
	aL1 = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[380])))
	ex = Fn9147(m, ps+904792, wA, aLY, wA, aLZ, aL0, aL1)
	a = m.M
	if ex == wA {
		goto j1
	}
	aL2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ex)+76)) = gi
	pt = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < pt {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = pt + 1
	if pt == 1073741823 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = pt
	if pt != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
b3:
	aL3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aL4 = m.G16
	aL5 = m.G1
	Xp = *(*int32)(unsafe.Add(a, uint32(aL5)+uint32(_consts[177])))
	if aL3 != aL4 {
		goto r9
	}
	aL6 = m.Env.PyDict_SetItem(m, H, Xp, ex)
	a = m.M
	Xq = aL6
sa:
	if 0 <= Xq {
		goto sb
	}
	jp = 0
	i = H
	j = b
	k = e
	l = wz
	n = ex
	o = jp
	p = jp
	q = aa
	r = jp
	s = ah
	t = jp
	u = jp
	v = jp
	w = jp
	goto b
j1:
	ab = H
	ac = wz
	ad = aa
	ae = gi
	af = ah
	goto f
r9:
	aL7 = m.Env.PyObject_SetItem(m, H, Xp, ex)
	a = m.M
	Xq = aL7
	goto sa
sb:
	Xr = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < Xr {
		goto j2
	}
	Xs = Xr + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = Xs
	if Xs != 0 {
		goto j2
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
j2:
	Xt = 1096
	aL8 = m.G1
	aL9 = *(*int32)(unsafe.Add(a, uint32(aL8)+uint32(_consts[75])))
	jq = Fn9149(m, ah, aL9, aa, H)
	a = m.M
	if jq == 0 {
		sP = Xt
		goto as
	}
	aMa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jq)
	a = m.M
	Xu = m.G1
	aMb = *(*int32)(unsafe.Add(a, uint32(Xu)+uint32(_consts[1])))
	aMc = *(*int32)(unsafe.Add(a, uint32(Xu)+uint32(_consts[75])))
	aMd = m.Env.PyDict_SetItem(m, aMb, aMc, jq)
	a = m.M
	if !(0 <= aMd) {
		jr = 0
		i = H
		j = b
		k = e
		l = Xt
		n = jq
		o = jr
		p = jr
		q = aa
		r = jr
		s = ah
		t = jr
		u = jr
		v = jr
		w = jr
		goto b
	}
	Xv = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < Xv {
		goto j3
	}
	Xw = Xv + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = Xw
	if Xw != 0 {
		goto j3
	}
	m.Env.X_Py_Dealloc(m, jq)
	a = m.M
j3:
	Xx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Xx {
		goto j4
	}
	Xy = Xx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = Xy
	if Xy != 0 {
		goto j4
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j4:
	Xz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < Xz {
		goto j5
	}
	XA = Xz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = XA
	if XA != 0 {
		goto j5
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j5:
	XB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < XB {
		goto j6
	}
	XC = XB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = XC
	if XC != 0 {
		goto j6
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j6:
	wB = m.G1
	aMe = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[1])))
	aMf = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[381])))
	aMg = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[382])))
	aMh = m.Env.PyDict_SetItem(m, aMe, aMf, aMg)
	a = m.M
	if !(0 <= aMh) {
		f = b
		g = 1
		h = 1185
		goto a
	}
	wC = m.G1
	aMi = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[1])))
	aMj = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[383])))
	aMk = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[384])))
	aMl = m.Env.PyDict_SetItem(m, aMi, aMj, aMk)
	a = m.M
	if !(0 <= aMl) {
		f = b
		g = 1
		h = 1186
		goto a
	}
	wD = m.G1
	aMm = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[1])))
	aMn = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[385])))
	aMo = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[386])))
	aMp = m.Env.PyDict_SetItem(m, aMm, aMn, aMo)
	a = m.M
	if !(0 <= aMp) {
		f = b
		g = 1
		h = 1187
		goto a
	}
	aMq = m.G1
	aMr = *(*int32)(unsafe.Add(a, uint32(aMq)+uint32(_consts[32])))
	cM = Fn9144(m, aMr)
	a = m.M
	if cM == 0 {
		f = b
		g = 1
		h = 1189
		goto a
	}
	aMs = m.G18
	if cM == aMs {
		goto j7
	}
	aMt = m.G17
	if cM == aMt {
		goto j7
	}
	aMu = m.G5
	if cM != aMu {
		goto sc
	}
j7:
	aMv = m.G18
	XF = base.B2i32(cM == aMv)
sd:
	XG = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < XG {
		goto j8
	}
	XH = XG + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = XH
	if XH != 0 {
		goto j8
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
j8:
	if XF == 0 {
		goto se
	}
	aMw = m.G1
	aMx = *(*int32)(unsafe.Add(a, uint32(aMw)+uint32(_consts[381])))
	lO = Fn9144(m, aMx)
	a = m.M
	if lO != 0 {
		goto sf
	}
	f = b
	g = 1
	h = 1190
	goto a
sc:
	XD = 0
	XE = m.Env.PyObject_IsTrue(m, cM)
	a = m.M
	if XD <= XE {
		XF = XE
		goto sd
	}
	abE = 1189
	abF = cM
	abG = XD
	goto jA
b4:
	sO = 0
	an = b
	ao = e
	ap = 1227
	aq = I
	ar = ey
	as = sO
	at = sO
	au = wT
	av = sO
	aw = sO
	goto h
n:
	lW = b5
	lX = b6
	lY = b7
	lZ = 0
	goto Q
au:
	sN = 0
	an = b
	ao = e
	ap = 1278
	aq = J
	ar = cN
	as = sN
	at = sN
	au = sM
	av = sN
	aw = sN
	goto h
j9:
	abu = 0
	an = b
	ao = e
	ap = abq
	aq = J
	ar = cO
	as = abu
	at = abu
	au = abr
	av = abs
	aw = abt
	goto h
b5:
	abp = 0
	abq = 1286
	abr = wS
	abs = abp
	abt = abp
	goto j9
ka:
	abo = 0
	an = b
	ao = e
	ap = abk
	aq = J
	ar = ez
	as = abo
	at = abo
	au = abl
	av = abm
	aw = abn
	goto h
kb:
	abj = 0
	abk = 1296
	abl = abi
	abm = abj
	abn = abj
	goto ka
kc:
	abh = 0
	an = b
	ao = e
	ap = abd
	aq = K
	ar = eA
	as = abh
	at = abh
	au = abe
	av = abf
	aw = abg
	goto h
kd:
	abc = 0
	abd = 1305
	abe = abb
	abf = abc
	abg = abc
	goto kc
av:
	lW = cP
	lX = 1319
	lY = K
	lZ = 0
	goto Q
aw:
	lW = cQ
	lX = 1327
	lY = K
	lZ = 0
	goto Q
ke:
	lW = cR
	lX = 1337
	lY = K
	lZ = 0
	goto Q
W:
	gw = m.Env.PyDict_New(m)
	a = m.M
	if gw != 0 {
		goto sg
	}
	f = b
	g = 1
	h = 1342
	goto a
kf:
	m.Env.X_Py_Dealloc(m, aaE)
	a = m.M
	goto W
se:
	sF = m.G1
	aML = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[4])))
	XU = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[77])))
	aMM = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[95])))
	aMN = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[387])))
	I = Fn9146(m, 0, aML, XU, XU, aMM, aMN)
	a = m.M
	if I != 0 {
		goto sh
	}
	f = b
	g = 1
	h = 1195
	goto a
sf:
	XI = 0
	XJ = m.G1
	aMy = *(*int32)(unsafe.Add(a, uint32(XJ)+uint32(_consts[1])))
	aMz = *(*int32)(unsafe.Add(a, uint32(XJ)+uint32(_consts[77])))
	aMA = m.Env.PyDict_SetItem(m, aMy, aMz, lO)
	a = m.M
	if !(XI <= aMA) {
		ch = 1190
		ci = lO
		cj = XI
		goto r
	}
	XK = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < XK {
		goto kg
	}
	XL = XK + -1
	*(*int32)(unsafe.Add(a, uint32(lO))) = XL
	if XL != 0 {
		goto kg
	}
	m.Env.X_Py_Dealloc(m, lO)
	a = m.M
kg:
	aMB = m.G1
	aMC = *(*int32)(unsafe.Add(a, uint32(aMB)+uint32(_consts[383])))
	lP = Fn9144(m, aMC)
	a = m.M
	if lP == 0 {
		f = b
		g = 1
		h = 1191
		goto a
	}
	XM = 0
	XN = m.G1
	aMD = *(*int32)(unsafe.Add(a, uint32(XN)+uint32(_consts[1])))
	aME = *(*int32)(unsafe.Add(a, uint32(XN)+uint32(_consts[78])))
	aMF = m.Env.PyDict_SetItem(m, aMD, aME, lP)
	a = m.M
	if !(XM <= aMF) {
		ch = 1191
		ci = lP
		cj = XM
		goto r
	}
	XO = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < XO {
		goto kh
	}
	XP = XO + -1
	*(*int32)(unsafe.Add(a, uint32(lP))) = XP
	if XP != 0 {
		goto kh
	}
	m.Env.X_Py_Dealloc(m, lP)
	a = m.M
kh:
	aMG = m.G1
	aMH = *(*int32)(unsafe.Add(a, uint32(aMG)+uint32(_consts[385])))
	lQ = Fn9144(m, aMH)
	a = m.M
	if lQ == 0 {
		f = b
		g = 1
		h = 1192
		goto a
	}
	XQ = 0
	XR = m.G1
	aMI = *(*int32)(unsafe.Add(a, uint32(XR)+uint32(_consts[1])))
	aMJ = *(*int32)(unsafe.Add(a, uint32(XR)+uint32(_consts[79])))
	aMK = m.Env.PyDict_SetItem(m, aMI, aMJ, lQ)
	a = m.M
	if !(XQ <= aMK) {
		ch = 1192
		ci = lQ
		cj = XQ
		goto r
	}
	XS = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if 1073741823 < XS {
		goto W
	}
	XT = XS + -1
	*(*int32)(unsafe.Add(a, uint32(lQ))) = XT
	if XT == 0 {
		aaE = lQ
		goto kf
	}
	goto W
sh:
	aMO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aMP = m.G16
	XV = m.G1
	XW = *(*int32)(unsafe.Add(a, uint32(XV)+uint32(_consts[4])))
	XX = *(*int32)(unsafe.Add(a, uint32(XV)+uint32(_consts[365])))
	if aMO != aMP {
		goto si
	}
	aMQ = m.Env.PyDict_SetItem(m, I, XX, XW)
	a = m.M
	XY = aMQ
sj:
	wE = 0
	if wE <= XY {
		goto sk
	}
	ch = 1225
	ci = I
	cj = wE
	goto r
si:
	aMR = m.Env.PyObject_SetItem(m, I, XX, XW)
	a = m.M
	XY = aMR
	goto sj
sk:
	ey = m.Env.PyDict_New(m)
	a = m.M
	if ey == 0 {
		ch = 1227
		ci = I
		cj = wE
		goto r
	}
	XZ = 0
	X0 = m.G1
	aMS = *(*int32)(unsafe.Add(a, uint32(X0)+uint32(_consts[388])))
	aMT = *(*int32)(unsafe.Add(a, uint32(X0)+uint32(_consts[120])))
	aMU = m.Env.PyDict_SetItem(m, ey, aMS, aMT)
	a = m.M
	if aMU < XZ {
		wT = XZ
		goto b4
	}
	X1 = 0
	X2 = m.G1
	aMV = *(*int32)(unsafe.Add(a, uint32(X2)+uint32(_consts[109])))
	aMW = *(*int32)(unsafe.Add(a, uint32(X2)+uint32(_consts[381])))
	aMX = m.Env.PyDict_SetItem(m, ey, aMV, aMW)
	a = m.M
	if aMX < X1 {
		wT = X1
		goto b4
	}
	wF = 0
	pu = m.G1
	aMY = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[389])))
	aMZ = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[95])))
	aM0 = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[1])))
	aM1 = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[390])))
	gj = Fn9147(m, pu+904808, 1, aMY, wF, aMZ, aM0, aM1)
	a = m.M
	if gj == wF {
		wT = wF
		goto b4
	}
	aM2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gj)+76)) = ey
	pv = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < pv {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = pv + 1
	if pv == 1073741823 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = pv
	if pv != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
b6:
	X3 = 0
	aM3 = m.G1
	aM4 = *(*int32)(unsafe.Add(a, uint32(aM3)+uint32(_consts[391])))
	aM5 = Fn9154(m, I, aM4, gj)
	a = m.M
	if !(X3 <= aM5) {
		bE = gj
		bF = 1227
		bG = I
		bH = 0
		bI = X3
		goto k
	}
	X4 = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < X4 {
		goto ki
	}
	X5 = X4 + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = X5
	if X5 != 0 {
		goto ki
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
ki:
	cf = m.Env.PyDict_New(m)
	a = m.M
	if cf == 0 {
		aQ = 1239
		aR = I
		goto i
	}
	sG = 1239
	X6 = m.G1
	aM6 = *(*int32)(unsafe.Add(a, uint32(X6)+uint32(_consts[41])))
	aM7 = *(*int32)(unsafe.Add(a, uint32(X6)+uint32(_consts[122])))
	aM8 = m.Env.PyDict_SetItem(m, cf, aM6, aM7)
	a = m.M
	if aM8 < 0 {
		b5 = cf
		b6 = sG
		b7 = I
		goto n
	}
	X7 = m.G1
	aM9 = *(*int32)(unsafe.Add(a, uint32(X7)+uint32(_consts[121])))
	aNa = *(*int32)(unsafe.Add(a, uint32(X7)+uint32(_consts[220])))
	aNb = m.Env.PyDict_SetItem(m, cf, aM9, aNa)
	a = m.M
	if aNb < 0 {
		b5 = cf
		b6 = sG
		b7 = I
		goto n
	}
	X8 = m.G1
	aNc = *(*int32)(unsafe.Add(a, uint32(X8)+uint32(_consts[109])))
	aNd = *(*int32)(unsafe.Add(a, uint32(X8)+uint32(_consts[63])))
	aNe = m.Env.PyDict_SetItem(m, cf, aNc, aNd)
	a = m.M
	if aNe < 0 {
		b5 = cf
		b6 = sG
		b7 = I
		goto n
	}
	pw = m.G1
	aNf = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[392])))
	X9 = 0
	aNg = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[95])))
	aNh = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[1])))
	aNi = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[393])))
	gk = Fn9147(m, pw+904824, 2, aNf, X9, aNg, aNh, aNi)
	a = m.M
	if gk == X9 {
		b5 = cf
		b6 = sG
		b7 = I
		goto n
	}
	aNj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gk)+76)) = cf
	px = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < px {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = px + 1
	if px == 1073741823 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = px
	if px != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
b7:
	js = Fn9150(m, gk)
	a = m.M
	if js == 0 {
		wG = 0
		U = 1239
		V = I
		W = gk
		X = wG
		Y = wG
		Z = wG
		goto e
	}
	Ya = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < Ya {
		goto kj
	}
	Yb = Ya + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = Yb
	if Yb != 0 {
		goto kj
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
kj:
	aNk = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aNl = m.G16
	aNm = m.G1
	Yc = *(*int32)(unsafe.Add(a, uint32(aNm)+uint32(_consts[223])))
	if aNk != aNl {
		goto sl
	}
	aNn = m.Env.PyDict_SetItem(m, I, Yc, js)
	a = m.M
	Yd = aNn
sm:
	Ye = 0
	if Ye <= Yd {
		goto sn
	}
	bE = js
	bF = 1239
	bG = I
	bH = 0
	bI = Ye
	goto k
sl:
	aNo = m.Env.PyObject_SetItem(m, I, Yc, js)
	a = m.M
	Yd = aNo
	goto sm
sn:
	Yf = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < Yf {
		goto kk
	}
	Yg = Yf + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = Yg
	if Yg != 0 {
		goto kk
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
kk:
	cg = m.Env.PyDict_New(m)
	a = m.M
	if cg == 0 {
		aQ = 1247
		aR = I
		goto i
	}
	sH = 1247
	Yh = m.G1
	aNp = *(*int32)(unsafe.Add(a, uint32(Yh)+uint32(_consts[351])))
	aNq = *(*int32)(unsafe.Add(a, uint32(Yh)+uint32(_consts[352])))
	aNr = m.Env.PyDict_SetItem(m, cg, aNp, aNq)
	a = m.M
	if aNr < 0 {
		b5 = cg
		b6 = sH
		b7 = I
		goto n
	}
	Yi = m.G1
	aNs = *(*int32)(unsafe.Add(a, uint32(Yi)+uint32(_consts[353])))
	aNt = *(*int32)(unsafe.Add(a, uint32(Yi)+uint32(_consts[60])))
	aNu = m.Env.PyDict_SetItem(m, cg, aNs, aNt)
	a = m.M
	if aNu < 0 {
		b5 = cg
		b6 = sH
		b7 = I
		goto n
	}
	Yj = m.G1
	aNv = *(*int32)(unsafe.Add(a, uint32(Yj)+uint32(_consts[109])))
	aNw = *(*int32)(unsafe.Add(a, uint32(Yj)+uint32(_consts[122])))
	aNx = m.Env.PyDict_SetItem(m, cg, aNv, aNw)
	a = m.M
	if aNx < 0 {
		b5 = cg
		b6 = sH
		b7 = I
		goto n
	}
	py = m.G1
	aNy = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[394])))
	Yk = 0
	aNz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[95])))
	aNA = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[1])))
	aNB = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[395])))
	gl = Fn9147(m, py+904840, 2, aNy, Yk, aNz, aNA, aNB)
	a = m.M
	if gl == Yk {
		b5 = cg
		b6 = sH
		b7 = I
		goto n
	}
	aNC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gl)+76)) = cg
	pz = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < pz {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = pz + 1
	if pz == 1073741823 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = pz
	if pz != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
b8:
	jt = Fn9150(m, gl)
	a = m.M
	if jt == 0 {
		wH = 0
		U = 1247
		V = I
		W = gl
		X = wH
		Y = wH
		Z = wH
		goto e
	}
	Yl = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < Yl {
		goto kl
	}
	Ym = Yl + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = Ym
	if Ym != 0 {
		goto kl
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
kl:
	aND = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aNE = m.G16
	aNF = m.G1
	Yn = *(*int32)(unsafe.Add(a, uint32(aNF)+uint32(_consts[125])))
	if aND != aNE {
		goto so
	}
	aNG = m.Env.PyDict_SetItem(m, I, Yn, jt)
	a = m.M
	Yo = aNG
sp:
	Yp = 0
	if Yp <= Yo {
		goto sq
	}
	bE = jt
	bF = 1247
	bG = I
	bH = 0
	bI = Yp
	goto k
so:
	aNH = m.Env.PyObject_SetItem(m, I, Yn, jt)
	a = m.M
	Yo = aNH
	goto sp
sq:
	Yq = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < Yq {
		goto km
	}
	Yr = Yq + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = Yr
	if Yr != 0 {
		goto km
	}
	m.Env.X_Py_Dealloc(m, jt)
	a = m.M
km:
	co = m.Env.PyDict_New(m)
	a = m.M
	if co == 0 {
		aQ = 1257
		aR = I
		goto i
	}
	wI = 1257
	Ys = m.G1
	aNI = *(*int32)(unsafe.Add(a, uint32(Ys)+uint32(_consts[358])))
	aNJ = *(*int32)(unsafe.Add(a, uint32(Ys)+uint32(_consts[120])))
	aNK = m.Env.PyDict_SetItem(m, co, aNI, aNJ)
	a = m.M
	if aNK < 0 {
		b5 = co
		b6 = wI
		b7 = I
		goto n
	}
	Yt = m.G1
	aNL = *(*int32)(unsafe.Add(a, uint32(Yt)+uint32(_consts[109])))
	aNM = *(*int32)(unsafe.Add(a, uint32(Yt)+uint32(_consts[381])))
	aNN = m.Env.PyDict_SetItem(m, co, aNL, aNM)
	a = m.M
	if aNN < 0 {
		b5 = co
		b6 = wI
		b7 = I
		goto n
	}
	pA = m.G1
	aNO = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[396])))
	Yu = 0
	aNP = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[95])))
	aNQ = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[1])))
	aNR = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[397])))
	gm = Fn9147(m, pA+904856, 2, aNO, Yu, aNP, aNQ, aNR)
	a = m.M
	if gm == Yu {
		b5 = co
		b6 = wI
		b7 = I
		goto n
	}
	aNS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gm)+76)) = co
	pB = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < pB {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = pB + 1
	if pB == 1073741823 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = pB
	if pB != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
b9:
	ju = Fn9150(m, gm)
	a = m.M
	if ju == 0 {
		wJ = 0
		U = 1257
		V = I
		W = gm
		X = wJ
		Y = wJ
		Z = wJ
		goto e
	}
	Yv = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < Yv {
		goto kn
	}
	Yw = Yv + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = Yw
	if Yw != 0 {
		goto kn
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
kn:
	aNT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aNU = m.G16
	aNV = m.G1
	Yx = *(*int32)(unsafe.Add(a, uint32(aNV)+uint32(_consts[361])))
	if aNT != aNU {
		goto sr
	}
	aNW = m.Env.PyDict_SetItem(m, I, Yx, ju)
	a = m.M
	Yy = aNW
ss:
	Yz = 0
	if Yz <= Yy {
		goto st
	}
	bE = ju
	bF = 1257
	bG = I
	bH = 0
	bI = Yz
	goto k
sr:
	aNX = m.Env.PyObject_SetItem(m, I, Yx, ju)
	a = m.M
	Yy = aNX
	goto ss
st:
	YA = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < YA {
		goto ko
	}
	YB = YA + -1
	*(*int32)(unsafe.Add(a, uint32(ju))) = YB
	if YB != 0 {
		goto ko
	}
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
ko:
	YC = m.G1
	aNY = *(*int32)(unsafe.Add(a, uint32(YC)+uint32(_consts[4])))
	aNZ = *(*int32)(unsafe.Add(a, uint32(YC)+uint32(_consts[77])))
	aN0 = m.G8
	jv = Fn9149(m, aN0, aNZ, aNY, I)
	a = m.M
	if jv == 0 {
		aQ = 1195
		aR = I
		goto i
	}
	aN1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jv)
	a = m.M
	YD = 0
	YE = m.G1
	aN2 = *(*int32)(unsafe.Add(a, uint32(YE)+uint32(_consts[1])))
	aN3 = *(*int32)(unsafe.Add(a, uint32(YE)+uint32(_consts[77])))
	aN4 = m.Env.PyDict_SetItem(m, aN2, aN3, jv)
	a = m.M
	if !(YD <= aN4) {
		bE = jv
		bF = 1195
		bG = I
		bH = 0
		bI = YD
		goto k
	}
	YF = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < YF {
		goto kp
	}
	YG = YF + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = YG
	if YG != 0 {
		goto kp
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
kp:
	YH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < YH {
		goto kq
	}
	YI = YH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = YI
	if YI != 0 {
		goto kq
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
kq:
	sI = m.G1
	aN5 = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[4])))
	YJ = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[78])))
	aN6 = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[95])))
	aN7 = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[398])))
	J = Fn9146(m, 0, aN5, YJ, YJ, aN6, aN7)
	a = m.M
	if J == 0 {
		f = b
		g = 1
		h = 1261
		goto a
	}
	aN8 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aN9 = m.G16
	YK = m.G1
	YL = *(*int32)(unsafe.Add(a, uint32(YK)+uint32(_consts[4])))
	YM = *(*int32)(unsafe.Add(a, uint32(YK)+uint32(_consts[365])))
	if aN8 != aN9 {
		goto su
	}
	aOa = m.Env.PyDict_SetItem(m, J, YM, YL)
	a = m.M
	YN = aOa
sv:
	wK = 0
	if wK <= YN {
		goto sw
	}
	ch = 1264
	ci = J
	cj = wK
	goto r
su:
	aOb = m.Env.PyObject_SetItem(m, J, YM, YL)
	a = m.M
	YN = aOb
	goto sv
sw:
	cp = m.Env.PyDict_New(m)
	a = m.M
	if cp == 0 {
		ch = 1266
		ci = J
		cj = wK
		goto r
	}
	wL = 1266
	YO = m.G1
	aOc = *(*int32)(unsafe.Add(a, uint32(YO)+uint32(_consts[388])))
	aOd = *(*int32)(unsafe.Add(a, uint32(YO)+uint32(_consts[92])))
	aOe = m.Env.PyDict_SetItem(m, cp, aOc, aOd)
	a = m.M
	if aOe < 0 {
		b5 = cp
		b6 = wL
		b7 = J
		goto n
	}
	YP = m.G1
	aOf = *(*int32)(unsafe.Add(a, uint32(YP)+uint32(_consts[109])))
	aOg = *(*int32)(unsafe.Add(a, uint32(YP)+uint32(_consts[383])))
	aOh = m.Env.PyDict_SetItem(m, cp, aOf, aOg)
	a = m.M
	if aOh < 0 {
		b5 = cp
		b6 = wL
		b7 = J
		goto n
	}
	pC = m.G1
	aOi = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[399])))
	YQ = 0
	aOj = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[95])))
	aOk = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[1])))
	aOl = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[400])))
	gn = Fn9147(m, pC+904872, 1, aOi, YQ, aOj, aOk, aOl)
	a = m.M
	if gn == YQ {
		b5 = cp
		b6 = wL
		b7 = J
		goto n
	}
	aOm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gn)+76)) = cp
	pD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < pD {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = pD + 1
	if pD == 1073741823 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = pD
	if pD != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
ca:
	YR = 0
	aOn = m.G1
	aOo = *(*int32)(unsafe.Add(a, uint32(aOn)+uint32(_consts[391])))
	aOp = Fn9154(m, J, aOo, gn)
	a = m.M
	if !(YR <= aOp) {
		YS = 0
		U = 1266
		V = J
		W = gn
		X = YR
		Y = YS
		Z = YS
		goto e
	}
	YT = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < YT {
		goto kr
	}
	YU = YT + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = YU
	if YU != 0 {
		goto kr
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
kr:
	cN = m.Env.PyDict_New(m)
	a = m.M
	if cN == 0 {
		aQ = 1278
		aR = J
		goto i
	}
	YV = 0
	YW = m.G1
	aOq = *(*int32)(unsafe.Add(a, uint32(YW)+uint32(_consts[41])))
	aOr = *(*int32)(unsafe.Add(a, uint32(YW)+uint32(_consts[122])))
	aOs = m.Env.PyDict_SetItem(m, cN, aOq, aOr)
	a = m.M
	if aOs < YV {
		sM = YV
		goto au
	}
	YX = 0
	YY = m.G1
	aOt = *(*int32)(unsafe.Add(a, uint32(YY)+uint32(_consts[121])))
	aOu = *(*int32)(unsafe.Add(a, uint32(YY)+uint32(_consts[220])))
	aOv = m.Env.PyDict_SetItem(m, cN, aOt, aOu)
	a = m.M
	if aOv < YX {
		sM = YX
		goto au
	}
	YZ = 0
	Y0 = m.G1
	aOw = *(*int32)(unsafe.Add(a, uint32(Y0)+uint32(_consts[109])))
	aOx = *(*int32)(unsafe.Add(a, uint32(Y0)+uint32(_consts[63])))
	aOy = m.Env.PyDict_SetItem(m, cN, aOw, aOx)
	a = m.M
	if aOy < YZ {
		sM = YZ
		goto au
	}
	wM = 0
	pE = m.G1
	aOz = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[401])))
	aOA = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[95])))
	aOB = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[1])))
	aOC = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[402])))
	gp = Fn9147(m, pE+904888, 2, aOz, wM, aOA, aOB, aOC)
	a = m.M
	if gp == wM {
		sM = wM
		goto au
	}
	aOD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gp)+76)) = cN
	pF = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < pF {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = pF + 1
	if pF == 1073741823 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = pF
	if pF != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
cb:
	jw = Fn9150(m, gp)
	a = m.M
	if jw == 0 {
		Y1 = 0
		bE = gp
		bF = 1278
		bG = J
		bH = Y1
		bI = Y1
		goto k
	}
	Y2 = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < Y2 {
		goto ks
	}
	Y3 = Y2 + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = Y3
	if Y3 != 0 {
		goto ks
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
ks:
	aOE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aOF = m.G16
	aOG = m.G1
	Y4 = *(*int32)(unsafe.Add(a, uint32(aOG)+uint32(_consts[223])))
	if aOE != aOF {
		goto sx
	}
	aOH = m.Env.PyDict_SetItem(m, J, Y4, jw)
	a = m.M
	Y5 = aOH
sy:
	Y6 = 0
	if Y6 <= Y5 {
		goto sz
	}
	Y7 = 0
	U = 1278
	V = J
	W = jw
	X = Y6
	Y = Y7
	Z = Y7
	goto e
sx:
	aOI = m.Env.PyObject_SetItem(m, J, Y4, jw)
	a = m.M
	Y5 = aOI
	goto sy
sz:
	Y8 = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < Y8 {
		goto kt
	}
	Y9 = Y8 + -1
	*(*int32)(unsafe.Add(a, uint32(jw))) = Y9
	if Y9 != 0 {
		goto kt
	}
	m.Env.X_Py_Dealloc(m, jw)
	a = m.M
kt:
	cO = m.Env.PyDict_New(m)
	a = m.M
	if cO == 0 {
		aQ = 1286
		aR = J
		goto i
	}
	Za = 0
	Zb = m.G1
	aOJ = *(*int32)(unsafe.Add(a, uint32(Zb)+uint32(_consts[351])))
	aOK = *(*int32)(unsafe.Add(a, uint32(Zb)+uint32(_consts[352])))
	aOL = m.Env.PyDict_SetItem(m, cO, aOJ, aOK)
	a = m.M
	if aOL < Za {
		wS = Za
		goto b5
	}
	Zc = 0
	Zd = m.G1
	aOM = *(*int32)(unsafe.Add(a, uint32(Zd)+uint32(_consts[353])))
	aON = *(*int32)(unsafe.Add(a, uint32(Zd)+uint32(_consts[60])))
	aOO = m.Env.PyDict_SetItem(m, cO, aOM, aON)
	a = m.M
	if aOO < Zc {
		wS = Zc
		goto b5
	}
	Ze = 0
	Zf = m.G1
	aOP = *(*int32)(unsafe.Add(a, uint32(Zf)+uint32(_consts[109])))
	aOQ = *(*int32)(unsafe.Add(a, uint32(Zf)+uint32(_consts[122])))
	aOR = m.Env.PyDict_SetItem(m, cO, aOP, aOQ)
	a = m.M
	if aOR < Ze {
		wS = Ze
		goto b5
	}
	Zg = 0
	pG = m.G1
	aOS = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[403])))
	aOT = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[95])))
	aOU = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[1])))
	aOV = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[404])))
	gq = Fn9147(m, pG+904904, 2, aOS, Zg, aOT, aOU, aOV)
	a = m.M
	if gq == 0 {
		Zh = 0
		abq = 1286
		abr = Zh
		abs = Zg
		abt = Zh
		goto j9
	}
	aOW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gq)+76)) = cO
	pH = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < pH {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = pH + 1
	if pH == 1073741823 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = pH
	if pH != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
cc:
	jx = Fn9150(m, gq)
	a = m.M
	if jx == 0 {
		Zi = 0
		bE = gq
		bF = 1286
		bG = J
		bH = Zi
		bI = Zi
		goto k
	}
	Zj = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < Zj {
		goto ku
	}
	Zk = Zj + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = Zk
	if Zk != 0 {
		goto ku
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
ku:
	aOX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aOY = m.G16
	aOZ = m.G1
	Zl = *(*int32)(unsafe.Add(a, uint32(aOZ)+uint32(_consts[125])))
	if aOX != aOY {
		goto sA
	}
	aO0 = m.Env.PyDict_SetItem(m, J, Zl, jx)
	a = m.M
	Zm = aO0
sB:
	Zn = 0
	if Zn <= Zm {
		goto sC
	}
	Zo = 0
	U = 1286
	V = J
	W = jx
	X = Zn
	Y = Zo
	Z = Zo
	goto e
sA:
	aO1 = m.Env.PyObject_SetItem(m, J, Zl, jx)
	a = m.M
	Zm = aO1
	goto sB
sC:
	Zp = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < Zp {
		goto kv
	}
	Zq = Zp + -1
	*(*int32)(unsafe.Add(a, uint32(jx))) = Zq
	if Zq != 0 {
		goto kv
	}
	m.Env.X_Py_Dealloc(m, jx)
	a = m.M
kv:
	ez = m.Env.PyDict_New(m)
	a = m.M
	if ez == 0 {
		aQ = 1296
		aR = J
		goto i
	}
	Zr = 0
	Zs = m.G1
	aO2 = *(*int32)(unsafe.Add(a, uint32(Zs)+uint32(_consts[358])))
	aO3 = *(*int32)(unsafe.Add(a, uint32(Zs)+uint32(_consts[92])))
	aO4 = m.Env.PyDict_SetItem(m, ez, aO2, aO3)
	a = m.M
	if aO4 < Zr {
		abi = Zr
		goto kb
	}
	Zt = 0
	Zu = m.G1
	aO5 = *(*int32)(unsafe.Add(a, uint32(Zu)+uint32(_consts[109])))
	aO6 = *(*int32)(unsafe.Add(a, uint32(Zu)+uint32(_consts[383])))
	aO7 = m.Env.PyDict_SetItem(m, ez, aO5, aO6)
	a = m.M
	if aO7 < Zt {
		abi = Zt
		goto kb
	}
	Zv = 0
	pI = m.G1
	aO8 = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[405])))
	aO9 = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[95])))
	aPa = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[1])))
	aPb = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[406])))
	gr = Fn9147(m, pI+904920, 2, aO8, Zv, aO9, aPa, aPb)
	a = m.M
	if gr == 0 {
		Zw = 0
		abk = 1296
		abl = Zw
		abm = Zv
		abn = Zw
		goto ka
	}
	aPc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gr)+76)) = ez
	pJ = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < pJ {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = pJ + 1
	if pJ == 1073741823 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = pJ
	if pJ != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
cd:
	jy = Fn9150(m, gr)
	a = m.M
	if jy == 0 {
		Zx = 0
		bE = gr
		bF = 1296
		bG = J
		bH = Zx
		bI = Zx
		goto k
	}
	Zy = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < Zy {
		goto kw
	}
	Zz = Zy + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = Zz
	if Zz != 0 {
		goto kw
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
kw:
	aPd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aPe = m.G16
	aPf = m.G1
	ZA = *(*int32)(unsafe.Add(a, uint32(aPf)+uint32(_consts[361])))
	if aPd != aPe {
		goto sD
	}
	aPg = m.Env.PyDict_SetItem(m, J, ZA, jy)
	a = m.M
	ZB = aPg
sE:
	ZC = 0
	if ZC <= ZB {
		goto sF
	}
	ZD = 0
	U = 1296
	V = J
	W = jy
	X = ZC
	Y = ZD
	Z = ZD
	goto e
sD:
	aPh = m.Env.PyObject_SetItem(m, J, ZA, jy)
	a = m.M
	ZB = aPh
	goto sE
sF:
	ZE = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < ZE {
		goto kx
	}
	ZF = ZE + -1
	*(*int32)(unsafe.Add(a, uint32(jy))) = ZF
	if ZF != 0 {
		goto kx
	}
	m.Env.X_Py_Dealloc(m, jy)
	a = m.M
kx:
	ZG = m.G1
	aPi = *(*int32)(unsafe.Add(a, uint32(ZG)+uint32(_consts[4])))
	aPj = *(*int32)(unsafe.Add(a, uint32(ZG)+uint32(_consts[78])))
	aPk = m.G8
	jz = Fn9149(m, aPk, aPj, aPi, J)
	a = m.M
	if jz == 0 {
		aQ = 1261
		aR = J
		goto i
	}
	aPl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jz)
	a = m.M
	ZH = 0
	ZI = m.G1
	aPm = *(*int32)(unsafe.Add(a, uint32(ZI)+uint32(_consts[1])))
	aPn = *(*int32)(unsafe.Add(a, uint32(ZI)+uint32(_consts[78])))
	aPo = m.Env.PyDict_SetItem(m, aPm, aPn, jz)
	a = m.M
	if !(ZH <= aPo) {
		ZJ = 0
		U = 1261
		V = J
		W = jz
		X = ZH
		Y = ZJ
		Z = ZJ
		goto e
	}
	ZK = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < ZK {
		goto ky
	}
	ZL = ZK + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = ZL
	if ZL != 0 {
		goto ky
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
ky:
	ZM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ZM {
		goto kz
	}
	ZN = ZM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ZN
	if ZN != 0 {
		goto kz
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
kz:
	sJ = m.G1
	aPp = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[4])))
	ZO = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[79])))
	aPq = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[95])))
	aPr = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[407])))
	K = Fn9146(m, 0, aPp, ZO, ZO, aPq, aPr)
	a = m.M
	if K == 0 {
		f = b
		g = 1
		h = 1300
		goto a
	}
	aPs = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aPt = m.G16
	ZP = m.G1
	ZQ = *(*int32)(unsafe.Add(a, uint32(ZP)+uint32(_consts[4])))
	ZR = *(*int32)(unsafe.Add(a, uint32(ZP)+uint32(_consts[365])))
	if aPs != aPt {
		goto sG
	}
	aPu = m.Env.PyDict_SetItem(m, K, ZR, ZQ)
	a = m.M
	ZS = aPu
sH:
	wN = 0
	if wN <= ZS {
		goto sI
	}
	ch = 1303
	ci = K
	cj = wN
	goto r
sG:
	aPv = m.Env.PyObject_SetItem(m, K, ZR, ZQ)
	a = m.M
	ZS = aPv
	goto sH
sI:
	eA = m.Env.PyDict_New(m)
	a = m.M
	if eA == 0 {
		ch = 1305
		ci = K
		cj = wN
		goto r
	}
	ZT = 0
	ZU = m.G1
	aPw = *(*int32)(unsafe.Add(a, uint32(ZU)+uint32(_consts[388])))
	aPx = *(*int32)(unsafe.Add(a, uint32(ZU)+uint32(_consts[92])))
	aPy = m.Env.PyDict_SetItem(m, eA, aPw, aPx)
	a = m.M
	if aPy < ZT {
		abb = ZT
		goto kd
	}
	ZV = 0
	ZW = m.G1
	aPz = *(*int32)(unsafe.Add(a, uint32(ZW)+uint32(_consts[109])))
	aPA = *(*int32)(unsafe.Add(a, uint32(ZW)+uint32(_consts[385])))
	aPB = m.Env.PyDict_SetItem(m, eA, aPz, aPA)
	a = m.M
	if aPB < ZV {
		abb = ZV
		goto kd
	}
	ZX = 0
	pK = m.G1
	aPC = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[408])))
	aPD = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[95])))
	aPE = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[1])))
	aPF = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[409])))
	gs = Fn9147(m, pK+904936, 1, aPC, ZX, aPD, aPE, aPF)
	a = m.M
	if gs == 0 {
		ZY = 0
		abd = 1305
		abe = ZY
		abf = ZX
		abg = ZY
		goto kc
	}
	aPG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gs)+76)) = eA
	pL = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < pL {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = pL + 1
	if pL == 1073741823 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = pL
	if pL != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
ce:
	ZZ = 0
	aPH = m.G1
	aPI = *(*int32)(unsafe.Add(a, uint32(aPH)+uint32(_consts[391])))
	aPJ = Fn9154(m, K, aPI, gs)
	a = m.M
	if !(ZZ <= aPJ) {
		bE = gs
		bF = 1305
		bG = K
		bH = 0
		bI = ZZ
		goto k
	}
	Z0 = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < Z0 {
		goto kA
	}
	Z1 = Z0 + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = Z1
	if Z1 != 0 {
		goto kA
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
kA:
	cP = m.Env.PyDict_New(m)
	a = m.M
	if cP == 0 {
		aQ = 1319
		aR = K
		goto i
	}
	Z2 = m.G1
	aPK = *(*int32)(unsafe.Add(a, uint32(Z2)+uint32(_consts[41])))
	aPL = *(*int32)(unsafe.Add(a, uint32(Z2)+uint32(_consts[122])))
	aPM = m.Env.PyDict_SetItem(m, cP, aPK, aPL)
	a = m.M
	if aPM < 0 {
		goto av
	}
	Z3 = m.G1
	aPN = *(*int32)(unsafe.Add(a, uint32(Z3)+uint32(_consts[121])))
	aPO = *(*int32)(unsafe.Add(a, uint32(Z3)+uint32(_consts[220])))
	aPP = m.Env.PyDict_SetItem(m, cP, aPN, aPO)
	a = m.M
	if aPP < 0 {
		goto av
	}
	Z4 = m.G1
	aPQ = *(*int32)(unsafe.Add(a, uint32(Z4)+uint32(_consts[109])))
	aPR = *(*int32)(unsafe.Add(a, uint32(Z4)+uint32(_consts[63])))
	aPS = m.Env.PyDict_SetItem(m, cP, aPQ, aPR)
	a = m.M
	if aPS < 0 {
		goto av
	}
	pM = m.G1
	aPT = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[410])))
	Z5 = 0
	aPU = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[95])))
	aPV = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[1])))
	aPW = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[411])))
	gt = Fn9147(m, pM+904952, 2, aPT, Z5, aPU, aPV, aPW)
	a = m.M
	if gt == Z5 {
		goto av
	}
	aPX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gt)+76)) = cP
	pN = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < pN {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = pN + 1
	if pN == 1073741823 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = pN
	if pN != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
cf:
	jA = Fn9150(m, gt)
	a = m.M
	if jA == 0 {
		wO = 0
		U = 1319
		V = K
		W = gt
		X = wO
		Y = wO
		Z = wO
		goto e
	}
	Z6 = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < Z6 {
		goto kB
	}
	Z7 = Z6 + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = Z7
	if Z7 != 0 {
		goto kB
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
kB:
	aPY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aPZ = m.G16
	aP0 = m.G1
	Z8 = *(*int32)(unsafe.Add(a, uint32(aP0)+uint32(_consts[223])))
	if aPY != aPZ {
		goto sJ
	}
	aP1 = m.Env.PyDict_SetItem(m, K, Z8, jA)
	a = m.M
	Z9 = aP1
sK:
	aaa = 0
	if aaa <= Z9 {
		goto sL
	}
	bE = jA
	bF = 1319
	bG = K
	bH = 0
	bI = aaa
	goto k
sJ:
	aP2 = m.Env.PyObject_SetItem(m, K, Z8, jA)
	a = m.M
	Z9 = aP2
	goto sK
sL:
	aab = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < aab {
		goto kC
	}
	aac = aab + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = aac
	if aac != 0 {
		goto kC
	}
	m.Env.X_Py_Dealloc(m, jA)
	a = m.M
kC:
	cQ = m.Env.PyDict_New(m)
	a = m.M
	if cQ == 0 {
		aQ = 1327
		aR = K
		goto i
	}
	aad = m.G1
	aP3 = *(*int32)(unsafe.Add(a, uint32(aad)+uint32(_consts[351])))
	aP4 = *(*int32)(unsafe.Add(a, uint32(aad)+uint32(_consts[352])))
	aP5 = m.Env.PyDict_SetItem(m, cQ, aP3, aP4)
	a = m.M
	if aP5 < 0 {
		goto aw
	}
	aae = m.G1
	aP6 = *(*int32)(unsafe.Add(a, uint32(aae)+uint32(_consts[353])))
	aP7 = *(*int32)(unsafe.Add(a, uint32(aae)+uint32(_consts[60])))
	aP8 = m.Env.PyDict_SetItem(m, cQ, aP6, aP7)
	a = m.M
	if aP8 < 0 {
		goto aw
	}
	aaf = m.G1
	aP9 = *(*int32)(unsafe.Add(a, uint32(aaf)+uint32(_consts[109])))
	aQa = *(*int32)(unsafe.Add(a, uint32(aaf)+uint32(_consts[122])))
	aQb = m.Env.PyDict_SetItem(m, cQ, aP9, aQa)
	a = m.M
	if aQb < 0 {
		goto aw
	}
	pO = m.G1
	aQc = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[412])))
	aag = 0
	aQd = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[95])))
	aQe = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[1])))
	aQf = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[413])))
	gu = Fn9147(m, pO+904968, 2, aQc, aag, aQd, aQe, aQf)
	a = m.M
	if gu == aag {
		goto aw
	}
	aQg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gu)+76)) = cQ
	pP = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < pP {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = pP + 1
	if pP == 1073741823 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = pP
	if pP != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
cg:
	jB = Fn9150(m, gu)
	a = m.M
	if jB == 0 {
		wP = 0
		U = 1327
		V = K
		W = gu
		X = wP
		Y = wP
		Z = wP
		goto e
	}
	aah = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < aah {
		goto kD
	}
	aai = aah + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = aai
	if aai != 0 {
		goto kD
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
kD:
	aQh = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aQi = m.G16
	aQj = m.G1
	aaj = *(*int32)(unsafe.Add(a, uint32(aQj)+uint32(_consts[125])))
	if aQh != aQi {
		goto sM
	}
	aQk = m.Env.PyDict_SetItem(m, K, aaj, jB)
	a = m.M
	aak = aQk
sN:
	aal = 0
	if aal <= aak {
		goto sO
	}
	bE = jB
	bF = 1327
	bG = K
	bH = 0
	bI = aal
	goto k
sM:
	aQl = m.Env.PyObject_SetItem(m, K, aaj, jB)
	a = m.M
	aak = aQl
	goto sN
sO:
	aam = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < aam {
		goto kE
	}
	aan = aam + -1
	*(*int32)(unsafe.Add(a, uint32(jB))) = aan
	if aan != 0 {
		goto kE
	}
	m.Env.X_Py_Dealloc(m, jB)
	a = m.M
kE:
	cR = m.Env.PyDict_New(m)
	a = m.M
	if cR == 0 {
		aQ = 1337
		aR = K
		goto i
	}
	aao = m.G1
	aQm = *(*int32)(unsafe.Add(a, uint32(aao)+uint32(_consts[358])))
	aQn = *(*int32)(unsafe.Add(a, uint32(aao)+uint32(_consts[92])))
	aQo = m.Env.PyDict_SetItem(m, cR, aQm, aQn)
	a = m.M
	if aQo < 0 {
		goto ke
	}
	aap = m.G1
	aQp = *(*int32)(unsafe.Add(a, uint32(aap)+uint32(_consts[109])))
	aQq = *(*int32)(unsafe.Add(a, uint32(aap)+uint32(_consts[385])))
	aQr = m.Env.PyDict_SetItem(m, cR, aQp, aQq)
	a = m.M
	if aQr < 0 {
		goto ke
	}
	pQ = m.G1
	aQs = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[414])))
	aQt = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[95])))
	aQu = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[1])))
	aQv = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[415])))
	gv = Fn9147(m, pQ+904984, 2, aQs, 0, aQt, aQu, aQv)
	a = m.M
	if gv == 0 {
		pR = 0
		L = cR
		N = 1337
		O = K
		P = pR
		Q = pR
		R = pR
		S = pR
		T = pR
		goto d
	}
	aQw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gv)+76)) = cR
	pS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < pS {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = pS + 1
	if pS == 1073741823 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = pS
	if pS != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
ch:
	jC = Fn9150(m, gv)
	a = m.M
	if jC == 0 {
		wQ = 0
		U = 1337
		V = K
		W = gv
		X = wQ
		Y = wQ
		Z = wQ
		goto e
	}
	aaq = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < aaq {
		goto kF
	}
	aar = aaq + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = aar
	if aar != 0 {
		goto kF
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
kF:
	aQx = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aQy = m.G16
	aQz = m.G1
	aas = *(*int32)(unsafe.Add(a, uint32(aQz)+uint32(_consts[361])))
	if aQx != aQy {
		goto sP
	}
	aQA = m.Env.PyDict_SetItem(m, K, aas, jC)
	a = m.M
	aat = aQA
sQ:
	aau = 0
	if aau <= aat {
		goto sR
	}
	bE = jC
	bF = 1337
	bG = K
	bH = 0
	bI = aau
	goto k
sP:
	aQB = m.Env.PyObject_SetItem(m, K, aas, jC)
	a = m.M
	aat = aQB
	goto sQ
sR:
	aav = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < aav {
		goto kG
	}
	aaw = aav + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = aaw
	if aaw != 0 {
		goto kG
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
kG:
	aax = m.G1
	aQC = *(*int32)(unsafe.Add(a, uint32(aax)+uint32(_consts[4])))
	aQD = *(*int32)(unsafe.Add(a, uint32(aax)+uint32(_consts[79])))
	aQE = m.G8
	jD = Fn9149(m, aQE, aQD, aQC, K)
	a = m.M
	if jD == 0 {
		aQ = 1300
		aR = K
		goto i
	}
	aQF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jD)
	a = m.M
	aay = 0
	aaz = m.G1
	aQG = *(*int32)(unsafe.Add(a, uint32(aaz)+uint32(_consts[1])))
	aQH = *(*int32)(unsafe.Add(a, uint32(aaz)+uint32(_consts[79])))
	aQI = m.Env.PyDict_SetItem(m, aQG, aQH, jD)
	a = m.M
	if !(aay <= aQI) {
		bE = jD
		bF = 1300
		bG = K
		bH = 0
		bI = aay
		goto k
	}
	aaA = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < aaA {
		goto kH
	}
	aaB = aaA + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = aaB
	if aaB != 0 {
		goto kH
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
kH:
	aaC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aaC {
		goto W
	}
	aaD = aaC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aaD
	if aaD != 0 {
		goto W
	}
	aaE = K
	goto kf
sg:
	aaF = 0
	aaG = m.G1
	aQJ = *(*int32)(unsafe.Add(a, uint32(aaG)+uint32(_consts[109])))
	aQK = *(*int32)(unsafe.Add(a, uint32(aaG)+uint32(_consts[416])))
	aQL = m.Env.PyDict_SetItem(m, gw, aQJ, aQK)
	a = m.M
	if aQL < aaF {
		aba = aaF
		goto kI
	}
	sK = 0
	pT = m.G1
	aQM = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[417])))
	aQN = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[95])))
	aQO = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[1])))
	aQP = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[418])))
	gx = Fn9147(m, pT+905000, sK, aQM, sK, aQN, aQO, aQP)
	a = m.M
	if gx == sK {
		aba = sK
		goto kI
	}
	aQQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gx)+76)) = gw
	pU = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < pU {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = pU + 1
	if pU == 1073741823 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = pU
	if pU != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
ci:
	aaH = 0
	aaI = m.G1
	aQR = *(*int32)(unsafe.Add(a, uint32(aaI)+uint32(_consts[1])))
	aQS = *(*int32)(unsafe.Add(a, uint32(aaI)+uint32(_consts[417])))
	aQT = m.Env.PyDict_SetItem(m, aQR, aQS, gx)
	a = m.M
	if aaH <= aQT {
		goto sS
	}
	cs = gx
	ct = 1342
	cu = aaH
	goto t
kI:
	sL = 0
	j4 = b
	j5 = e
	j6 = 1342
	j7 = gw
	j8 = sL
	j9 = aba
	ka = sL
	kb = sL
	kc = sL
	goto aa
sS:
	aaJ = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < aaJ {
		goto kJ
	}
	aaK = aaJ + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = aaK
	if aaK != 0 {
		goto kJ
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
kJ:
	aQU = m.G1
	aQV = *(*int32)(unsafe.Add(a, uint32(aQU)+uint32(_consts[417])))
	pV = Fn9144(m, aQV)
	a = m.M
	if pV == 0 {
		goto kK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	lR = Fn9148(m, pV, b+52, -2147483648)
	a = m.M
	aaL = *(*int32)(unsafe.Add(a, uint32(pV)))
	if 1073741823 < aaL {
		goto kL
	}
	aaM = aaL + -1
	*(*int32)(unsafe.Add(a, uint32(pV))) = aaM
	if aaM != 0 {
		goto kL
	}
	m.Env.X_Py_Dealloc(m, pV)
	a = m.M
kL:
	if lR == 0 {
		goto kK
	}
	aaN = 0
	aaO = m.G1
	aQW = *(*int32)(unsafe.Add(a, uint32(aaO)+uint32(_consts[1])))
	aQX = *(*int32)(unsafe.Add(a, uint32(aaO)+uint32(_consts[419])))
	aQY = m.Env.PyDict_SetItem(m, aQW, aQX, lR)
	a = m.M
	if aaN <= aQY {
		goto sT
	}
	cs = lR
	ct = 1350
	cu = aaN
	goto t
kK:
	f = b
	g = 1
	h = 1350
	goto a
sT:
	aaP = *(*int32)(unsafe.Add(a, uint32(lR)))
	if 1073741823 < aaP {
		goto kM
	}
	aaQ = aaP + -1
	*(*int32)(unsafe.Add(a, uint32(lR))) = aaQ
	if aaQ != 0 {
		goto kM
	}
	m.Env.X_Py_Dealloc(m, lR)
	a = m.M
kM:
	wR = m.G1
	aQZ = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[1])))
	aQ0 = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[420])))
	aQ1 = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[7])))
	aQ2 = m.Env.PyDict_SetItem(m, aQZ, aQ0, aQ1)
	a = m.M
	if !(0 <= aQ2) {
		f = b
		g = 1
		h = 1352
		goto a
	}
	cS = m.Env.PyDict_New(m)
	a = m.M
	if cS == 0 {
		f = b
		g = 1
		h = 1358
		goto a
	}
	aaR = m.G1
	aQ3 = *(*int32)(unsafe.Add(a, uint32(aaR)+uint32(_consts[388])))
	aQ4 = *(*int32)(unsafe.Add(a, uint32(aaR)+uint32(_consts[137])))
	aQ5 = m.Env.PyDict_SetItem(m, cS, aQ3, aQ4)
	a = m.M
	if aQ5 < 0 {
		goto kN
	}
	aaS = m.G1
	aQ6 = *(*int32)(unsafe.Add(a, uint32(aaS)+uint32(_consts[109])))
	aQ7 = *(*int32)(unsafe.Add(a, uint32(aaS)+uint32(_consts[421])))
	aQ8 = m.Env.PyDict_SetItem(m, cS, aQ6, aQ7)
	a = m.M
	if aQ8 < 0 {
		goto kN
	}
	pW = m.G1
	aaT = 0
	aQ9 = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[87])))
	aRa = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[95])))
	aRb = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[1])))
	aRc = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[422])))
	gy = Fn9147(m, pW+905016, aaT, aQ9, aaT, aRa, aRb, aRc)
	a = m.M
	if gy != 0 {
		goto sU
	}
	bT = cS
	bU = 1358
	bV = 0
	goto m
kN:
	bT = cS
	bU = 1358
	bV = 0
	goto m
sU:
	aRd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gy)+76)) = cS
	pX = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < pX {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = pX + 1
	if pX == 1073741823 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = pX
	if pX != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
cj:
	aaU = 0
	aaV = m.G1
	aRe = *(*int32)(unsafe.Add(a, uint32(aaV)+uint32(_consts[1])))
	aRf = *(*int32)(unsafe.Add(a, uint32(aaV)+uint32(_consts[87])))
	aRg = m.Env.PyDict_SetItem(m, aRe, aRf, gy)
	a = m.M
	if !(aaU <= aRg) {
		gz = 1358
		gA = gy
		gB = aaU
		gC = 0
		goto K
	}
	aaW = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < aaW {
		goto kO
	}
	aaX = aaW + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = aaX
	if aaX != 0 {
		goto kO
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
kO:
	aRh = m.G1
	aRi = *(*int32)(unsafe.Add(a, uint32(aRh)+uint32(_consts[57])))
	lS = Fn9144(m, aRi)
	a = m.M
	if lS == 0 {
		goto kP
	}
	aRj = m.G1
	aRk = *(*int32)(unsafe.Add(a, uint32(aRj)+uint32(_consts[18])))
	pY = Fn9144(m, aRk)
	a = m.M
	if pY != 0 {
		goto sV
	}
	aQ = 1417
	aR = lS
	goto i
kP:
	f = b
	g = 1
	h = 1417
	goto a
sV:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pY
	lT = Fn9148(m, lS, b+52, -2147483647)
	a = m.M
	aaY = *(*int32)(unsafe.Add(a, uint32(pY)))
	if 1073741823 < aaY {
		goto kQ
	}
	aaZ = aaY + -1
	*(*int32)(unsafe.Add(a, uint32(pY))) = aaZ
	if aaZ != 0 {
		goto kQ
	}
	m.Env.X_Py_Dealloc(m, pY)
	a = m.M
kQ:
	aa0 = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < aa0 {
		goto kR
	}
	aa1 = aa0 + -1
	*(*int32)(unsafe.Add(a, uint32(lS))) = aa1
	if aa1 != 0 {
		goto kR
	}
	m.Env.X_Py_Dealloc(m, lS)
	a = m.M
kR:
	if lT == 0 {
		goto kP
	}
	aa2 = 0
	aa3 = m.G1
	aRl = *(*int32)(unsafe.Add(a, uint32(aa3)+uint32(_consts[1])))
	aRm = *(*int32)(unsafe.Add(a, uint32(aa3)+uint32(_consts[423])))
	aRn = m.Env.PyDict_SetItem(m, aRl, aRm, lT)
	a = m.M
	if !(aa2 <= aRn) {
		gz = 1417
		gA = lT
		gB = aa2
		gC = 0
		goto K
	}
	aa4 = *(*int32)(unsafe.Add(a, uint32(lT)))
	if 1073741823 < aa4 {
		goto kS
	}
	aa5 = aa4 + -1
	*(*int32)(unsafe.Add(a, uint32(lT))) = aa5
	if aa5 != 0 {
		goto kS
	}
	m.Env.X_Py_Dealloc(m, lT)
	a = m.M
kS:
	lU = m.Env.PyDict_New(m)
	a = m.M
	if lU == 0 {
		goto o
	}
	aa6 = 0
	aa7 = m.G1
	aRo = *(*int32)(unsafe.Add(a, uint32(aa7)+uint32(_consts[1])))
	aRp = *(*int32)(unsafe.Add(a, uint32(aa7)+uint32(_consts[424])))
	aRq = m.Env.PyDict_SetItem(m, aRo, aRp, lU)
	a = m.M
	if !(aa6 <= aRq) {
		gz = 1
		gA = lU
		gB = aa6
		gC = 0
		goto K
	}
	aa8 = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < aa8 {
		fl = b
		goto E
	}
	aa9 = aa8 + -1
	*(*int32)(unsafe.Add(a, uint32(lU))) = aa9
	if aa9 != 0 {
		fl = b
		goto E
	}
	m.Env.X_Py_Dealloc(m, lU)
	a = m.M
	fl = b
	goto E
kX:
	aRy = m.Env.PyErr_Occurred(m)
	a = m.M
	if aRy != 0 {
		fl = f
		goto E
	}
	aRz = m.G1
	aRA = m.G3
	aRB = *(*int32)(unsafe.Add(a, uint32(aRA)))
	m.Env.PyErr_SetString(m, aRB, aRz+21062)
	a = m.M
	fl = f
	goto E
kZ:
	aeS = 0
	goto k0
}
