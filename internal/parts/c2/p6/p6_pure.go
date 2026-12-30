//go:build !arm64 && !amd64

package p6

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p5"
	"unsafe"
)

func Fn8368(m *base.Module, l0 int32) int32 {
	a := m.M
	var aeU, b, aeV, yc, aeW, aeX, aeY, yd, ye, q1, t4, yf, yg, yh, yi, yj int32
	var yk, t5, aeZ, ae0, ae1, ae2, t6, yl, t7, ym, ae3, yn, t8, ae4, yo, ae5 int32
	var yp, yq, yr, ys, yt, yu, yv, t9, cc, mE, yw, yx, ua, ae6, ae7, kh int32
	var q2, gU, ae8, ae9, yy, yz, afa, yA, yB, ub, mF, afb, afc, uc, q3, ud int32
	var ue, q4, q5, uf, ug, q6, uh, afd, afe, yC, yD, q7, aff, q8, yE, yF int32
	var afg, yG, yH, ui, q9, yI, yJ, yK, uj, uk, yL, yM, yN, yO, yP, ul int32
	var cV, cW, afh, afi, afj, yQ, afk, yR, afl, yS, afm, yT, afn, yU, afo, yV int32
	var afp, yW, afq, yX, afr, yY, afs, aft, yZ, mG, y0, y1, y2, y3, afu, afv int32
	var y4, afw, afx, y5, afy, mH, mI, y6, y7, y8, y9, za, afz, zb, afA, afB int32
	var afC, afD, um, afE, afF, afG, afH, un, afI, afJ, zc, afK, afL, afM, afN, afO int32
	var afP, afQ, afR, e, mJ, afS, afT, ki, zd, afU, afV, afW, ze, zf, mK, afX int32
	var afY, kj, zg, afZ, af0, af1, zh, zi, zj, af2, uo, af3, gV, zk, af4, zl int32
	var kk, af5, af6, af7, cX, zm, zn, zo, zp, zq, af8, up, af9, gW, zr, aga int32
	var zs, kl, agb, agc, agd, cY, zt, zu, zv, zw, zx, age, uq, agf, gX, zy int32
	var agg, zz, km, agh, agi, agj, cZ, zA, zB, zC, zD, ra, agk, zE, kn, ur int32
	var us, zF, ko, agl, agm, agn, zG, zH, zI, zJ, zK, kp, ago, agp, agq, agr int32
	var ags, zL, kq, mL, agt, agu, agv, agw, ut, zM, kr, agx, agy, agz, zN, zO int32
	var zP, zQ, zR, mM, agA, agB, agC, uu, agD, aD, mN, zS, zT, zU, zV, cv int32
	var zW, ks, zX, agE, agF, agG, zY, zZ, kt, z0, agH, agI, agJ, z1, z2, ku int32
	var z3, agK, agL, agM, z4, z5, kv, z6, agN, agO, agP, z7, z8, kw, agQ, agR int32
	var agS, c0, z9, Aa, Ab, Ac, Ad, agT, uv, agU, gY, Ae, agV, agW, kx, Af int32
	var agX, agY, agZ, c1, Ag, Ah, Ai, Aj, Ak, ag0, uw, ag1, gZ, Al, ag2, ag3 int32
	var ky, Am, ag4, ag5, ag6, c2, An, Ao, Ap, Aq, Ar, ag7, ux, ag8, g0, As int32
	var ag9, At, kz, aha, ahb, ahc, c3, Au, Av, Aw, Ax, Ay, ahd, uy, ahe, g1 int32
	var Az, ahf, AA, kA, ahg, ahh, ahi, c4, AB, AC, AD, AE, uz, ahj, ahk, cw int32
	var AF, AG, rb, AH, kB, AI, ahl, ahm, ahn, AJ, AK, kC, aho, ahp, ahq, c5 int32
	var AL, AM, AN, AO, uA, ahr, ahs, AP, aht, g2, AQ, ahu, AR, kD, ahv, ahw int32
	var ahx, c6, AS, AT, AU, AV, uB, ahy, ahz, AW, ahA, g3, AX, ahB, AY, kE int32
	var ahC, ahD, ahE, c7, AZ, A0, A1, A2, uC, ahF, ahG, A3, ahH, g4, A4, ahI int32
	var A5, kF, ahJ, ahK, ahL, c8, A6, A7, A8, A9, uD, ahM, ahN, Ba, ahO, g5 int32
	var Bb, ahP, Bc, kG, ahQ, ahR, ahS, c9, Bd, Be, Bf, Bg, ahT, ahU, cx, ahV int32
	var ahW, ahX, ahY, Bh, Bi, Bj, Bk, Bl, mO, ahZ, ah0, kH, Bm, ah1, ah2, ah3 int32
	var Bn, Bo, uE, ah4, ah5, ah6, ah7, Bp, ah8, ah9, aia, aib, al, aic, aid, aie int32
	var aif, aig, aih, aii, aij, aik, ail, aim, ain, aio, aip, aiq, air, ais, ait, aiu int32
	var aiv, aiw, kI, Bq, Br, aix, aiy, aiz, Bs, Bt, Bu, rc, aiA, Bv, aiB, aiC int32
	var x, bW, Bw, Bx, aiD, aiE, aiF, By, Bz, aiG, aiH, aiI, BA, BB, aiJ, aiK int32
	var aiL, BC, BD, aiM, aiN, aiO, BE, BF, aiP, aiQ, aiR, BG, BH, aiS, aiT, aiU int32
	var BI, BJ, aiV, aiW, aiX, aiY, aiZ, ai0, BK, ai1, ai2, BL, BM, BN, BO, ai3 int32
	var ai4, ai5, BP, ai6, ai7, ai8, ai9, BQ, BR, aja, ajb, ajc, BS, ajd, aje, ajf int32
	var ajg, BT, BU, ajh, aji, ajj, BV, ajk, ajl, ajm, ajn, BW, BX, ajo, ajp, ajq int32
	var BY, ajr, ajs, ajt, aju, BZ, B0, ajv, ajw, ajx, B1, ajy, ajz, ajA, ajB, B2 int32
	var B3, ajC, ajD, ajE, B4, ajF, ajG, ajH, ajI, B5, B6, ajJ, ajK, ajL, B7, ajM int32
	var ajN, ajO, ajP, B8, uF, rd, da, mP, B9, Ca, ajQ, ajR, ajS, uG, mQ, ajT int32
	var ajU, ajV, ajW, db, kJ, ajX, mR, ajY, ajZ, aj0, Cb, aj1, aj2, Cc, dc, Cd int32
	var Ce, re, fm, Cf, Cg, aj3, aj4, aj5, rf, mS, aj6, aj7, aj8, aj9, g6, aka int32
	var mT, Ch, akb, akc, g7, Ci, Cj, akd, ake, akf, Ck, akg, akh, Cl, dd, Cm int32
	var Cn, kK, cd, Co, Cp, aki, akj, akk, Cq, Cr, akl, akm, akn, Cs, Ct, ako int32
	var akp, akq, rg, mU, akr, aks, akt, aku, de, akv, mV, akw, akx, aky, Cu, akz int32
	var akA, Cv, kL, Cw, Cx, Cy, akB, akC, uH, akD, cy, g8, akE, uI, akF, akG int32
	var fn, akH, Cz, akI, CA, akJ, akK, kM, g9, CB, CC, kN, CD, CE, kO, CF int32
	var akL, akM, akN, fo, CG, CH, CI, CJ, CK, CL, uJ, uK, akO, CM, akP, c int32
	var df, CN, CO, akQ, akR, akS, CP, CQ, akT, akU, akV, akW, akX, akY, CR, akZ int32
	var ak0, CS, CT, CU, CV, CW, CX, ak1, ak2, mW, ha, CY, CZ, ak3, ak4, ak5 int32
	var C0, ak6, ak7, C1, kP, C2, C3, rh, cz, C4, C5, ak8, ak9, ala, C6, C7 int32
	var alb, alc, ald, uL, mX, ale, alf, alg, alh, dg, kQ, ali, mY, alj, alk, all int32
	var C8, alm, aln, C9, mZ, Da, Db, ri, fp, Dc, Dd, alo, alp, alq, rj, m0 int32
	var alr, als, alt, alu, hb, alv, m1, De, alw, alx, hc, Df, Dg, aly, alz, alA int32
	var Dh, alB, alC, Di, m2, Dj, Dk, rk, fq, Dl, Dm, alD, alE, alF, rl, m3 int32
	var alG, alH, alI, alJ, hd, alK, m4, Dn, alL, alM, he, Do, Dp, alN, alO, alP int32
	var Dq, alQ, alR, Dr, m5, Ds, Dt, m6, dh, Du, alS, alT, alU, m7, uM, alV int32
	var alW, alX, alY, hf, alZ, m8, Dv, al0, al1, hg, Dw, Dx, al2, al3, al4, Dy int32
	var al5, al6, Dz, m9, DA, DB, rm, fr, DC, DD, al7, al8, al9, rn, na, ama int32
	var amb, amc, amd, hh, ame, nb, DE, amf, amg, hi, DF, DG, amh, ami, amj, DH int32
	var amk, aml, DI, nc, DJ, DK, uN, fs, DL, DM, amm, amn, amo, ro, nd, amp int32
	var amq, amr, ams, di, amt, ne, amu, amv, amw, DN, amx, amy, DO, dj, DP, DQ int32
	var rp, ft, DR, DS, amz, amA, amB, rq, nf, amC, amD, amE, amF, hj, amG, ng int32
	var DT, amH, amI, hk, DU, DV, amJ, amK, amL, DW, amM, amN, DX, dk, DY, DZ int32
	var rr, fu, D0, D1, amO, amP, amQ, rs, nh, amR, amS, amT, amU, hl, amV, ni int32
	var D2, amW, amX, hm, D3, D4, amY, amZ, am0, D5, am1, am2, D6, dl, D7, D8 int32
	var rt, fv, D9, Ea, am3, am4, am5, ru, nj, am6, am7, am8, am9, hn, ana, nk int32
	var Eb, anb, anc, ho, Ec, Ed, and, ane, anf, Ee, ang, anh, Ef, dm, Eg, Eh int32
	var rv, dn, Ei, ani, anj, ank, nl, uO, anl, anm, ann, ano, do, anp, nm, anq int32
	var anr, ans, Ej, ant, anu, Ek, nn, El, Em, rw, fw, En, Eo, anv, anw, anx int32
	var rx, no, anz, anA, anB, anC, hp, anD, np, Ep, anE, anF, hq, Eq, Er, anG int32
	var anH, anI, Es, anJ, anK, Et, nq, Eu, Ev, uP, fx, Ew, Ex, anL, anM, anN int32
	var ry, nr, anO, anP, anQ, anR, dp, anS, ns, anT, anU, anV, Ey, anW, anX, Ez int32
	var dq, EA, EB, uQ, fy, EC, ED, anY, anZ, an0, rz, nt, an1, an2, an3, an4 int32
	var dr, an5, nu, an6, an7, an8, EE, an9, aoa, EF, nv, EG, EH, uR, fz, EI int32
	var EJ, aob, aoc, aod, rA, nw, aoe, aof, aog, aoh, ds, aoi, nx, aoj, aok, aol int32
	var EK, aom, aon, EL, dt, EM, EN, uS, fA, EO, EP, aoo, aop, aoq, rB, ny int32
	var aor, aos, aot, aou, du, aov, nz, aow, aox, aoy, EQ, aoz, aoA, ER, nA, ES int32
	var ET, uT, dv, EU, EV, aoB, aoC, aoD, EW, EX, aoE, aoF, aoG, rC, nB, aoH int32
	var aoI, aoJ, aoK, dw, aoL, nC, aoM, aoN, aoO, EY, aoP, aoQ, EZ, dx, E0, E1 int32
	var rD, cA, E2, E3, aoR, aoS, aoT, fB, E4, aoU, aoV, aoW, nD, uU, aoX, aoY int32
	var aoZ, ao0, dy, ao1, nE, ao2, ao3, ao4, E5, ao5, ao6, E6, nF, E7, E8, uV int32
	var dz, E9, ao7, ao8, ao9, Fa, apa, apb, apc, nG, uW, apd, ape, apf, apg, dA int32
	var aph, nH, api, apj, apk, Fb, apl, apm, Fc, dB, Fd, Fe, uX, dC, Ff, apn int32
	var apo, app, Fg, apq, apr, aps, nI, uY, apt, apu, apv, apw, dD, apx, nJ, apy int32
	var apz, apA, Fh, apB, apC, Fi, nK, Fj, Fk, uZ, dE, Fl, apD, apE, apF, Fm int32
	var apG, apH, apI, nL, u0, apJ, apK, apL, apM, dF, apN, nM, apO, apP, apQ, Fn int32
	var apR, apS, Fo, dG, Fp, Fq, u1, dH, Fr, apT, apU, apV, Fs, apW, apX, apY int32
	var nN, u2, apZ, ap0, ap1, ap2, dI, ap3, nO, ap4, ap5, ap6, Ft, ap7, ap8, Fu int32
	var nP, Fv, Fw, u3, fC, Fx, ap9, aqa, aqb, nQ, u4, aqc, aqd, aqe, aqf, dJ int32
	var aqg, nR, aqh, aqi, aqj, Fy, aqk, aql, Fz, dK, FA, FB, u5, fD, FC, aqm int32
	var aqn, aqo, nS, u6, aqp, aqq, aqr, aqs, dL, aqt, nT, aqu, aqv, aqw, FD, aqx int32
	var aqy, FE, nU, FF, FG, nV, bL, aqz, aqA, aqB, aqC, aqD, aqE, aqF, aqG, aqH int32
	var aqI, aqJ, aqK, aqL, aqM, aqN, aqO, aqP, aqQ, aqR, aqS, aqT, aqU, aqV, aqW, aS int32
	var FH, aqX, aqY, aqZ, FI, aq0, aq1, aq2, FJ, aq3, aq4, aq5, FK, aq6, aq7, aq8 int32
	var FL, aq9, ara, arb, FM, arc, ard, are, FN, arf, arg, arh, FO, ari, arj, ark int32
	var FP, arl, arm, arn, nW, aro, FQ, arp, arq, arr, dM, ars, FR, FS, FT, FU int32
	var FV, FW, hr, FX, FY, art, aru, arv, FZ, arw, arx, F0, dN, F1, F2, rE int32
	var cB, F3, ary, arz, arA, F4, arB, arC, arD, F5, arE, arF, arG, nX, arH, F6 int32
	var arI, arJ, arK, fE, arL, nY, hs, F7, F8, arM, arN, arO, F9, arP, arQ, Ga int32
	var dO, Gb, Gc, rF, cC, Gd, arR, arS, arT, Ge, arU, arV, arW, Gf, arX, arY int32
	var arZ, nZ, ar0, Gg, ar1, ar2, ar3, fF, ar4, n0, ht, Gh, Gi, ar5, ar6, ar7 int32
	var Gj, ar8, ar9, Gk, dP, Gl, Gm, n1, cn, Gn, asa, asb, asc, dQ, Go, asd int32
	var ase, asf, Gp, asg, ash, asi, n2, asj, Gq, ask, asl, asm, fG, asn, n3, hu int32
	var Gr, Gs, aso, asp, asq, Gt, asr, ass, Gu, dR, Gv, Gw, hv, ast, asu, dS int32
	var asv, asw, fH, asx, Gx, asy, Gy, asz, asA, fI, rG, Gz, GA, asB, asC, fJ int32
	var asD, GB, asE, GC, asF, asG, kR, GD, GE, kS, GF, GG, GH, asH, hw, GI int32
	var n4, GJ, GK, GL, GM, GN, GO, GP, GQ, GR, GS, hx, GT, GU, GV, GW int32
	var asI, asJ, asK, GX, asL, asM, GY, dT, GZ, G2, G4, asN, asO, asP, hy, asQ int32
	var Ha, asR, asS, asT, dU, Hb, Hc, Hd, He, Hf, u7, asU, Hg, asV, d, dV int32
	var Hh, asW, asX, asY, Hi, asZ, as0, as1, as2, as3, as4, Hj, as5, as6, Hk, Hl int32
	var Hm, u8, as7, as8, n5, hz, Hn, Ho, as9, ata, atb, Hp, atc, atd, Hq, dW int32
	var Hr, Hs, u9, dX, Ht, ate, atf, atg, Hu, ath, ati, atj, n6, va, atk, atl int32
	var atm, atn, dY, ato, n7, atp, atq, atr, Hv, ats, att, Hw, kT, Hx, Hy, rH int32
	var fK, Hz, atu, atv, atw, n8, vb, atx, aty, atz, atA, hA, atB, n9, atC, atD int32
	var hB, HA, HB, atE, atF, atG, HC, atH, atI, HD, kU, HE, HF, rI, fL, HG int32
	var atJ, atK, atL, oa, vc, atM, atN, atO, atP, hC, atQ, ob, atR, atS, hD, HH int32
	var HI, atT, atU, atV, HJ, atW, atX, HK, kV, HL, HM, rJ, fM, HN, atY, atZ int32
	var at0, oc, vd, at1, at2, at3, at4, hE, at5, od, at6, at7, hF, HO, HP, at8 int32
	var at9, aua, HQ, aub, auc, HR, kW, HS, HT, ve, fN, HU, aud, aue, auf, oe int32
	var vf, aug, auh, aui, auj, dZ, auk, of, aul, aum, aun, HV, auo, aup, HW, d0 int32
	var HX, HY, rK, fO, HZ, auq, aur, aus, og, vg, aut, auu, auv, auw, hG, aux int32
	var oh, auy, auz, hH, H0, H1, auA, auB, auC, H2, auD, auE, H3, d1, H4, H5 int32
	var vh, fP, H6, auF, auG, auH, oi, vi, auI, auJ, auK, auL, d2, auM, oj, auN int32
	var auO, auP, H7, auQ, auR, H8, d3, H9, Ia, vj, fQ, Ib, auS, auT, auU, ok int32
	var vk, auV, auW, auX, auY, d4, auZ, ol, au0, au1, au2, Ic, au3, au4, Id, d5 int32
	var Ie, If, vl, fR, Ig, au5, au6, au7, om, vm, au8, au9, ava, avb, d6, avc int32
	var on, avd, ave, avf, Ih, avg, avh, Ii, d7, Ij, Ik, vn, fS, Il, avi, avj int32
	var avk, oo, vo, avl, avm, avn, avo, d8, avp, op, avq, avr, avs, Im, avt, avu int32
	var In, d9, Io, Ip, vp, fT, Iq, avv, avw, avx, oq, vq, avy, avz, avA, avB int32
	var ea, avC, or, avD, avE, avF, Ir, avG, avH, Is, eb, It, Iu, vr, ec, Iv int32
	var avI, avJ, avK, Iw, avL, avM, avN, os, vs, avO, avP, avQ, avR, ed, avS, ot int32
	var avT, avU, avV, Ix, avW, avX, Iy, ee, Iz, IA, vt, ef, IB, avY, avZ, av0 int32
	var IC, av1, av2, av3, ou, vu, av4, av5, av6, av7, eg, av8, ov, av9, awa, awb int32
	var ID, awc, awd, IE, eh, IF, IG, vv, fU, IH, awe, awf, awg, ow, vw, awh int32
	var awi, awj, awk, ei, awl, ox, awm, awn, awo, II, awp, awq, IJ, ej, IK, IL int32
	var vx, fV, IM, awr, aws, awt, oy, vy, awu, awv, aww, awx, ek, awy, oz, awz int32
	var awA, awB, IN, awC, awD, IO, el, IP, IQ, IR, awE, awF, hI, bM, kX, awG int32
	var awH, awI, awJ, awK, awL, awM, awN, awO, awP, awQ, awR, awS, awT, awU, awV, awW int32
	var awX, awY, awZ, aw0, aw1, aw2, aw3, aw4, aw5, aw6, aw7, aH, IS, aw8, aw9, axa int32
	var IT, axb, axc, axd, IU, axe, axf, axg, IV, axh, axi, axj, IW, axk, axl, axm int32
	var IX, axn, axo, axp, IY, axq, axr, axs, IZ, axt, axu, axv, I0, axw, axx, axy int32
	var I1, axz, axA, axB, oA, axC, I2, axD, axE, axF, fW, axG, I3, I4, I5, I6 int32
	var I7, I8, kY, I9, Ja, Jb, Jc, hJ, em, Jd, Je, axH, axI, axJ, Jf, axK int32
	var axL, Jg, kZ, Jh, Ji, Jj, axM, axN, hK, bN, axO, axP, axQ, axR, axS, axT int32
	var axU, axV, axW, axX, axY, axZ, ax0, ax1, ax2, ax3, ax4, ax5, ax6, ax7, ax8, ax9 int32
	var aya, ayb, ayc, ayd, aye, ayf, aI, Jk, ayg, ayh, ayi, Jl, ayj, ayk, ayl, Jm int32
	var aym, ayn, ayo, Jn, ayp, ayq, ayr, Jo, ays, ayt, ayu, Jp, ayv, ayw, ayx, Jq int32
	var ayy, ayz, ayA, Jr, ayB, ayC, ayD, Js, ayE, ayF, ayG, Jt, ayH, ayI, ayJ, oB int32
	var ayK, Ju, ayL, ayM, ayN, fX, ayO, Jv, Jw, Jx, Jy, Jz, JA, k0, JB, JC int32
	var JD, JE, hL, k1, JF, JG, ayP, ayQ, ayR, JH, ayS, ayT, JI, JJ, JK, oC int32
	var aT, ayU, ayV, ayW, ayX, ayY, ayZ, ay0, ay1, ay2, ay3, ay4, ay5, ay6, ay7, ay8 int32
	var ay9, aza, azb, azc, azd, aze, azf, azg, azh, azi, azj, azk, azl, azm, azn, azo int32
	var azp, aJ, JL, azq, azr, azs, JM, azt, azu, azv, JN, azw, azx, azy, JO, azz int32
	var azA, azB, JP, azC, azD, azE, JQ, azF, azG, azH, JR, azI, azJ, azK, JS, azL int32
	var azM, azN, JT, azO, azP, azQ, JU, azR, azS, azT, oD, azU, JV, azV, azW, azX int32
	var en, azY, JW, JX, JY, JZ, J0, J1, hM, J2, J3, azZ, az0, az1, J4, az2 int32
	var az3, J5, k2, J6, J7, rL, cD, J8, az4, az5, az6, J9, az7, az8, az9, Ka int32
	var aAa, aAb, aAc, oE, aAd, Kb, aAe, aAf, aAg, fY, aAh, oF, hN, Kc, Kd, aAi int32
	var aAj, aAk, Ke, aAl, aAm, Kf, k3, Kg, Kh, rM, cE, Ki, aAn, aAo, aAp, Kj int32
	var aAq, aAr, aAs, Kk, aAt, aAu, aAv, oG, aAw, Kl, aAx, aAy, aAz, fZ, aAA, oH int32
	var hO, Km, Kn, aAB, aAC, aAD, Ko, aAE, aAF, Kp, k4, Kq, Kr, rN, cF, Ks int32
	var aAG, aAH, aAI, Kt, aAJ, aAK, aAL, Ku, aAM, aAN, aAO, oI, aAP, Kv, aAQ, aAR int32
	var aAS, f0, aAT, oJ, hP, Kw, Kx, aAU, aAV, aAW, Ky, aAX, aAY, Kz, k5, KA int32
	var KB, hQ, aAZ, aA0, eo, aA1, aA2, f1, aA3, KC, aA4, KD, aA5, aA6, f2, f3 int32
	var KE, KF, aA7, aA8, f4, aA9, KG, aBa, KH, aBb, aBc, k6, KI, KJ, k7, KK int32
	var KL, KM, aBd, hR, KN, oK, KO, KP, KQ, KR, KS, KT, KU, KV, KW, rO int32
	var hS, KX, KY, KZ, K0, aBe, aBf, aBg, K1, aBh, aBi, K2, k8, K3, K4, K5 int32
	var aBj, aBk, aBl, hT, aBm, K6, aBn, aBo, aBp, k9, K7, K8, K9, La, aBq, aBr int32
	var hU, ep, Lb, Lc, aBs, aBt, aBu, Ld, Le, aBv, aBw, aBx, vz, oL, aBy, aBz int32
	var aBA, aBB, hV, oM, aBC, oN, la, Lf, Lg, Lh, Li, rP, Lj, aBD, aBE, aBF int32
	var Lk, Ll, aBG, aBH, lb, Lm, aU, vA, Ln, Lo, Lp, ce, Lq, Lr, Ls, cG int32
	var rQ, vB, Lt, aBI, aBJ, eq, aBK, aBL, Lu, Lv, aBM, aBN, hW, aBO, Lw, aBP int32
	var aBQ, aBR, Lx, Ly, Lz, LA, LB, LC, LD, LE, aBS, aBT, lc, aV, LF, LG int32
	var LH, rR, aW, oO, LI, LJ, bX, vC, LK, aBU, aBV, ba, aBW, aBX, LL, LM int32
	var LN, vD, aBY, aBZ, hX, aB0, ld, rS, aB1, hY, LO, hZ, LP, LQ, LR, LS int32
	var LT, LU, LV, LW, aB2, aB3, aB4, LX, aB5, aB6, LY, LZ, L0, L3, aB7, aB8 int32
	var h0, L5, aB9, L7, Ma, aCa, aCb, aCc, Mb, Mc, Md, Me, Mf, Mg, Mh, Mi int32
	var aCd, aCe, le, Mj, bb, oP, Mk, Ml, Mm, aK, Mn, Mo, bO, vE, Mp, aCf int32
	var aCg, aX, Mq, Mr, aCh, aCi, Ms, Mt, oQ, aCj, aCk, h1, aCl, lf, h2, vF int32
	var Mu, aCm, h3, Mv, h4, Mw, Mx, My, Mz, MA, MB, aCn, aCo, aCp, MC, aCq int32
	var aCr, MD, rT, ME, MF, MG, aCs, aCt, h5, oR, aCu, MH, aCv, aCw, aCx, rU int32
	var MI, MJ, MK, ML, MM, MN, MO, MP, aCy, aCz, lg, bc, MQ, MR, MS, aY int32
	var MT, MU, bY, vG, MV, aCA, aCB, bd, aCC, aCD, MW, MX, rV, aCE, aCF, h6 int32
	var MY, MZ, M0, M1, rW, aCG, lh, h7, M2, aCH, h8, M3, h9, M4, M5, M6 int32
	var M7, M8, M9, Na, Nb, Nc, Nd, aCI, aCJ, aCK, Ne, aCL, aCM, Nf, rX, Ng int32
	var Nh, aCN, aCO, ia, aCP, Ni, aCQ, aCR, aCS, rY, Nj, Nk, Nl, Nm, Nn, No int32
	var Np, Nq, aCT, aCU, li, Nr, be, Ns, Nt, Nu, aL, Nv, Nw, bP, vH, Nx int32
	var aCV, aCW, aZ, aCX, aCY, Ny, Nz, oS, aCZ, aC0, ib, aC1, lj, rZ, vI, NA int32
	var aC2, ic, NB, id, NC, ND, NE, NF, NG, NH, aC3, aC4, aC5, NI, aC6, aC7 int32
	var NJ, NK, NL, aC8, aC9, ie, aDa, NM, aDb, aDc, aDd, NN, NO, NP, NQ, NR int32
	var NS, NT, NU, aDe, aDf, lk, bf, NV, NW, NX, r0, a0, NY, NZ, bZ, vJ int32
	var N0, aDg, aDh, bg, aDi, aDj, N1, N2, aDk, aDl, ig, N3, aDm, aDn, ll, oT int32
	var vK, aDo, ih, N4, ii, N5, N6, N7, N8, N9, Oa, Ob, Oc, Od, aDp, aDq int32
	var aDr, Oe, aDs, aDt, Of, Og, Oh, Oi, aDu, aDv, ij, Oj, aDw, Ok, Ol, aDx int32
	var aDy, aDz, Om, On, Oo, Op, Oq, Or, Os, Ot, aDA, aDB, lm, Ou, bh, oU int32
	var Ov, Ow, Ox, aM, Oy, Oz, bQ, vL, OA, aDC, aDD, a1, OB, OC, aDE, aDF int32
	var OD, OE, oV, aDG, aDH, ik, aDI, aDJ, ln, il, vM, aDK, im, OF, in, OG int32
	var OH, OI, OJ, OK, OL, aDL, aDM, aDN, OM, aDO, aDP, ON, r1, OO, OP, OQ int32
	var aDQ, aDR, io, aDS, OR, aDT, aDU, aDV, r2, OS, OT, OU, OV, OW, OX, OY int32
	var OZ, aDW, aDX, lo, bi, O0, O1, O2, ax, O3, O4, aE, vN, O5, aDY, aDZ int32
	var ai, aD0, aD1, O6, O7, vO, r3, aD2, aD3, ip, oW, aD4, lp, aD5, vP, aD6 int32
	var iq, O8, ir, O9, Pa, Pb, Pc, Pd, Pe, vQ, aD7, aD8, aD9, Pf, aEa, aEb int32
	var Pg, r4, Ph, Pi, r5, f5, Pj, aEc, aEd, aEe, oX, vR, aEf, aEg, aEh, aEi int32
	var is, aEj, oY, aEk, aEl, it, Pk, Pl, aEm, aEn, aEo, Pm, aEp, aEq, Pn, r6 int32
	var Po, Pp, aEr, aEs, iu, aEt, Pq, aEu, aEv, aEw, r7, Pr, Ps, Pt, Pu, Pv int32
	var Pw, Px, Py, aEx, aEy, lq, Pz, bj, PA, PB, PC, ay, PD, PE, aF, vS int32
	var PF, aEz, aEA, aj, aEB, aEC, PG, PH, vT, r8, aED, aEE, iv, PI, aEF, lr int32
	var r9, aEG, sa, aEH, iw, PJ, ix, PK, PL, PM, PN, PO, PP, aEI, aEJ, aEK int32
	var PQ, aEL, aEM, PR, PS, PT, sb, f6, PU, PV, aEN, aEO, aEP, oZ, vU, aEQ int32
	var aER, aES, aET, iy, aEU, o0, aEV, aEW, iz, PW, PX, aEX, aEY, aEZ, PY, aE0 int32
	var aE1, PZ, P0, P1, aE2, aE3, iA, P2, aE4, P3, aE5, aE6, aE7, P4, P5, P6 int32
	var P7, P8, P9, Qa, Qb, aE8, aE9, ls, bk, Qc, Qd, Qe, sc, a2, Qf, Qg int32
	var b0, vV, Qh, aFa, aFb, bl, aFc, aFd, Qi, Qj, Qk, aFe, aFf, iB, aFg, lt int32
	var vW, aFh, iC, Ql, iD, Qm, Qn, Qo, Qp, Qq, Qr, Qs, Qt, Qu, sd, aFi int32
	var aFj, aFk, Qv, aFl, aFm, Qw, Qx, Qy, Qz, aFn, aFo, iE, QA, aFp, QB, QC int32
	var aFq, aFr, aFs, QD, QE, QF, QG, QH, QI, QJ, QK, aFt, aFu, lu, QL, bm int32
	var o1, QM, QN, QO, az, QP, QQ, aG, vX, QR, aFv, aFw, ak, QS, QT, aFx int32
	var aFy, QU, QV, vY, se, aFz, aFA, iF, aFB, lv, vZ, aFC, sf, aFD, aFE, aFF int32
	var iG, QW, iH, QX, QY, QZ, Q0, Q1, Q2, aFG, aFH, aFI, Q3, aFJ, aFK, Q4 int32
	var sg, Q5, Q6, sh, f7, Q7, aFL, aFM, aFN, o2, v0, aFO, aFP, aFQ, aFR, iI int32
	var aFS, o3, aFT, aFU, iJ, Q8, Q9, aFV, aFW, aFX, Ra, aFY, aFZ, Rb, si, Rc int32
	var Rd, Re, aF0, aF1, iK, aF2, Rf, aF3, aF4, aF5, sj, Rg, Rh, Ri, Rj, Rk int32
	var Rl, Rm, Rn, aF6, aF7, lw, bn, Ro, Rp, Rq, a3, Rr, Rs, b1, v1, Rt int32
	var aF8, aF9, bo, aGa, aGb, Ru, Rv, sk, aGc, aGd, iL, Rw, aGe, aGf, lx, Rx int32
	var Ry, aGg, iM, Rz, iN, RA, RB, RC, RD, RE, RF, RG, RH, RI, v2, aGh int32
	var aGi, aGj, RJ, aGk, aGl, RK, sl, RL, RM, aGm, aGn, iO, aGo, RN, aGp, aGq int32
	var aGr, sm, RO, RP, RQ, RR, RS, RT, RU, RV, aGs, aGt, ly, RW, bp, RX int32
	var RY, RZ, aN, R0, R1, bR, v3, R2, aGu, aGv, a4, aGw, aGx, R3, R4, o4 int32
	var aGy, aGz, iP, aGA, aGB, lz, sn, v4, v5, aGC, aGD, iQ, R5, iR, R6, R7 int32
	var R8, R9, Sa, Sb, aGE, aGF, aGG, Sc, aGH, aGI, Sd, Se, Sf, aGJ, aGK, iS int32
	var Sg, aGL, Sh, aGM, aGN, aGO, Si, Sj, Sk, Sl, Sm, Sn, So, Sp, aGP, aGQ int32
	var lA, bq, Sq, Sr, Ss, so, a5, St, Su, b2, v6, Sv, aGR, aGS, br, aGT int32
	var aGU, Sw, Sx, aGV, aGW, iT, Sy, v7, aGX, aGY, lB, lC, v8, v9, aGZ, aG0 int32
	var iU, Sz, iV, SA, SB, SC, SD, SE, SF, SG, SH, SI, sp, aG1, aG2, aG3 int32
	var SJ, aG4, aG5, SK, SL, SM, SN, aG6, aG7, iW, SO, aG8, SP, SQ, aG9, aHa int32
	var aHb, SR, SS, ST, SU, SV, SW, SX, SY, aHc, aHd, lD, SZ, bs, o5, S0 int32
	var S1, S2, aO, S3, S4, bS, wa, S5, aHe, aHf, a6, S6, S7, aHg, aHh, S8 int32
	var S9, wb, sq, aHi, aHj, iX, lE, aHk, aHl, aHm, aHn, lF, wc, aHo, Ta, aHp int32
	var iY, Tb, iZ, Tc, Td, Te, Tf, Tg, Th, aHq, aHr, aHs, Ti, aHt, aHu, Tj int32
	var sr, Tk, Tl, Tm, aHv, aHw, i0, aHx, Tn, aHy, aHz, aHA, ss, To, Tp, Tq int32
	var Tr, Ts, Tt, Tu, Tv, aHB, aHC, lG, bt, Tw, Tx, Ty, a7, Tz, TA, b3 int32
	var wd, TB, aHD, aHE, bu, aHF, aHG, TC, TD, we, wf, aHH, aHI, i1, TE, aHJ int32
	var lH, wg, TF, aHK, i2, TG, i3, TH, TI, TJ, TK, TL, TM, TN, TO, TP int32
	var wh, aHL, aHM, aHN, TQ, aHO, aHP, TR, st, TS, TT, aHQ, aHR, i4, aHS, TU int32
	var aHT, aHU, aHV, su, TV, TW, TX, TY, TZ, T1, T2, T3, aHW, aHX, lI, T4 int32
	var bv, T5, T6, T7, a8, T8, T9, b4, wi, Ua, aHY, aHZ, bw, aH0, aH1, Ub int32
	var Uc, Ud, wj, aH2, aH3, i5, sv, sw, aH4, aH5, lJ, sx, wk, wl, aH6, aH7 int32
	var i6, Ue, i7, Uf, Ug, Uh, Ui, Uj, Uk, Ul, Um, Un, o6, aH8, aH9, aIa int32
	var Uo, aIb, aIc, Up, Uq, Ur, aId, aIe, i8, Us, aIf, Ut, aIg, aIh, aIi, Uu int32
	var Uv, Uw, Ux, Uy, Uz, UA, UB, aIj, aIk, lK, bx, UC, UD, UE, sy, aC int32
	var UF, UG, aP, wm, UH, aIl, aIm, am, aIn, aIo, UI, UJ, UK, aIp, aIq, i9 int32
	var aIr, aIs, lL, aIt, wn, aIu, ja, UL, jb, UM, UN, UO, UP, UQ, UR, US int32
	var UT, UU, aIv, aIw, aIx, UV, aIy, aIz, UW, UX, UY, UZ, wo, f8, U0, U1 int32
	var U2, aIA, aIB, aIC, sz, o7, aID, aIE, aIF, aIG, jc, aIH, o8, U3, aII, aIJ int32
	var jd, U4, U5, aIK, aIL, aIM, U6, aIN, aIO, U7, U8, U9, Va, aIP, aIQ, je int32
	var Vb, aIR, Vc, Vd, aIS, aIT, aIU, Ve, Vf, Vg, Vh, Vi, Vj, Vk, Vl, f9 int32
	var Vm, Vn, aIV, aIW, aIX, Vo, wp, o9, aIY, aIZ, aI0, aI1, ga, Vp, aI2, pa int32
	var wq, Vq, aI3, aI4, aI5, Vr, Vs, aI6, aI7, cH, aI8, aI9, aJa, aJb, Vt, Vu int32
	var Vv, Vw, Vx, aJc, aJd, jf, aJe, lM, lN, wr, Vy, Vz, VA, VB, VC, aJf int32
	var aJg, aJh, VD, VE, sA, aJi, VF, aJj, aJk, ag, cI, VG, VH, aJl, aJm, aJn int32
	var VI, VJ, aJo, aJp, aJq, VK, VL, aJr, aJs, aJt, ws, pb, aJu, aJv, aJw, aJx int32
	var gb, aJy, pc, jg, VM, VN, aJz, aJA, aJB, VO, aJC, aJD, VP, VQ, VR, VS int32
	var cJ, VT, VU, aJE, aJF, aJG, VV, VW, aJH, aJI, aJJ, VX, VY, aJK, aJL, aJM int32
	var VZ, pd, aJN, aJO, aJP, aJQ, gc, aJR, pe, jh, V0, V1, aJS, aJT, aJU, V2 int32
	var aJV, aJW, V3, V4, V5, V6, er, V7, V8, aJX, aJY, aJZ, V9, Wa, aJ0, aJ1 int32
	var aJ2, Wb, pf, aJ3, aJ4, aJ5, aJ6, gd, aJ7, pg, ji, Wc, Wd, aJ8, aJ9, aKa int32
	var We, aKb, aKc, Wf, Wg, Wh, Wi, Wj, aKd, aKe, aKf, jj, aKg, Wk, Wl, aKh int32
	var aKi, aKj, Wm, Wn, Wo, Wp, Wq, aKk, aKl, ge, aKm, Wr, aKn, Ws, aKo, aKp int32
	var jk, Wt, Wu, Wv, a9, ph, Ww, Wx, Wy, aa, sB, Wz, WA, ah, wt, WB int32
	var aKq, aKr, H, WC, WD, aKs, aKt, WE, WF, aKu, aKv, WG, WH, WI, aKw, aKx int32
	var WJ, wu, wv, es, WK, aKy, aKz, aKA, WL, aKB, aKC, aKD, pi, ww, aKE, aKF int32
	var aKG, aKH, et, aKI, pj, aKJ, aKK, aKL, WM, aKM, aKN, WN, jl, WO, WP, wx int32
	var eu, WQ, aKO, aKP, aKQ, WR, aKR, aKS, aKT, pk, wy, aKU, aKV, aKW, aKX, ev int32
	var aKY, pl, aKZ, aK0, aK1, WS, aK2, aK3, WT, WU, WV, sC, cK, WW, aK4, aK5 int32
	var aK6, WX, aK7, aK8, aK9, WY, aLa, aLb, aLc, pm, aLd, WZ, aLe, aLf, aLg, gf int32
	var aLh, pn, jm, W0, W1, aLi, aLj, aLk, W2, aLl, aLm, W3, W4, W5, sD, cL int32
	var W6, aLn, aLo, aLp, W7, aLq, aLr, aLs, W8, aLt, aLu, aLv, po, aLw, W9, aLx int32
	var aLy, aLz, gg, aLA, pp, jn, Xa, Xb, aLB, aLC, aLD, Xc, aLE, aLF, Xd, Xe int32
	var Xf, sE, ew, Xg, aLG, aLH, aLI, Xh, aLJ, aLK, aLL, pq, aLM, Xi, aLN, aLO int32
	var aLP, gh, aLQ, pr, jo, Xj, Xk, aLR, aLS, aLT, Xl, aLU, aLV, Xm, Xn, Xo int32
	var wz, gi, Xp, aLW, aLX, aLY, ps, wA, aLZ, aL0, aL1, aL2, ex, aL3, pt, aL4 int32
	var aL5, aL6, Xq, aL7, aL8, Xr, jp, Xs, Xt, Xu, aL9, aMa, jq, aMb, Xv, aMc int32
	var aMd, aMe, jr, Xw, Xx, Xy, Xz, XA, XB, XC, XD, wB, aMf, aMg, aMh, aMi int32
	var wC, aMj, aMk, aMl, aMm, wD, aMn, aMo, aMp, aMq, aMr, aMs, cM, aMt, aMu, aMv int32
	var aMw, XE, XF, XG, XH, XI, aMx, aMy, lO, XJ, XK, aMz, aMA, aMB, XL, XM int32
	var aMC, aMD, lP, XN, XO, aME, aMF, aMG, XP, XQ, aMH, aMI, lQ, XR, XS, aMJ int32
	var aMK, aML, XT, XU, sF, aMM, XV, aMN, aMO, I, aMP, aMQ, XW, XX, XY, aMR int32
	var aMS, XZ, wE, ey, X0, X1, aMT, aMU, aMV, X2, X3, aMW, aMX, aMY, wF, pu int32
	var aMZ, aM0, aM1, aM2, gj, aM3, pv, X4, aM4, aM5, aM6, X5, X6, cf, sG, X7 int32
	var aM7, aM8, aM9, X8, aNa, aNb, aNc, X9, aNd, aNe, aNf, pw, aNg, Ya, aNh, aNi int32
	var aNj, gk, aNk, px, js, wG, Yb, Yc, aNl, aNm, aNn, Yd, aNo, aNp, Ye, Yf int32
	var Yg, Yh, cg, sH, Yi, aNq, aNr, aNs, Yj, aNt, aNu, aNv, Yk, aNw, aNx, aNy int32
	var py, aNz, Yl, aNA, aNB, aNC, gl, aND, pz, jt, wH, Ym, Yn, aNE, aNF, aNG int32
	var Yo, aNH, aNI, Yp, Yq, Yr, Ys, co, wI, Yt, aNJ, aNK, aNL, Yu, aNM, aNN int32
	var aNO, pA, aNP, Yv, aNQ, aNR, aNS, gm, aNT, pB, ju, wJ, Yw, Yx, aNU, aNV int32
	var aNW, Yy, aNX, aNY, Yz, YA, YB, YC, YD, aNZ, aN0, aN1, jv, aN2, YE, YF int32
	var aN3, aN4, aN5, YG, YH, YI, YJ, sI, aN6, YK, aN7, aN8, J, aN9, aOa, YL int32
	var YM, YN, aOb, aOc, YO, wK, cp, wL, YP, aOd, aOe, aOf, YQ, aOg, aOh, aOi int32
	var pC, aOj, YR, aOk, aOl, aOm, gn, aOn, pD, YS, aOo, aOp, aOq, YT, YU, YV int32
	var cN, YW, YX, aOr, aOs, aOt, YY, YZ, aOu, aOv, aOw, Y0, Y1, aOx, aOy, aOz int32
	var wM, pE, aOA, aOB, aOC, aOD, gp, aOE, pF, jw, Y2, Y3, Y4, aOF, aOG, aOH int32
	var Y5, aOI, aOJ, Y6, Y7, Y8, Y9, Za, cO, Zb, Zc, aOK, aOL, aOM, Zd, Ze int32
	var aON, aOO, aOP, Zf, Zg, aOQ, aOR, aOS, Zh, pG, aOT, aOU, aOV, aOW, gq, Zi int32
	var aOX, pH, jx, Zj, Zk, Zl, aOY, aOZ, aO0, Zm, aO1, aO2, Zn, Zo, Zp, Zq int32
	var Zr, ez, Zs, Zt, aO3, aO4, aO5, Zu, Zv, aO6, aO7, aO8, Zw, pI, aO9, aPa int32
	var aPb, aPc, gr, Zx, aPd, pJ, jy, Zy, Zz, ZA, aPe, aPf, aPg, ZB, aPh, aPi int32
	var ZC, ZD, ZE, ZF, ZG, ZH, aPj, aPk, aPl, jz, aPm, ZI, ZJ, aPn, aPo, aPp int32
	var ZK, ZL, ZM, ZN, ZO, sJ, aPq, ZP, aPr, aPs, K, aPt, aPu, ZQ, ZR, ZS int32
	var aPv, aPw, ZT, wN, eA, ZU, ZV, aPx, aPy, aPz, ZW, ZX, aPA, aPB, aPC, ZY int32
	var pK, aPD, aPE, aPF, aPG, gs, ZZ, aPH, pL, Z0, aPI, aPJ, aPK, Z1, Z2, cP int32
	var Z3, aPL, aPM, aPN, Z4, aPO, aPP, aPQ, Z5, aPR, aPS, aPT, pM, aPU, Z6, aPV int32
	var aPW, aPX, gt, aPY, pN, jA, wO, Z7, Z8, aPZ, aP0, aP1, Z9, aP2, aP3, aaa int32
	var aab, aac, aad, cQ, aae, aP4, aP5, aP6, aaf, aP7, aP8, aP9, aag, aQa, aQb, aQc int32
	var pO, aQd, aah, aQe, aQf, aQg, gu, aQh, pP, jB, wP, aai, aaj, aQi, aQj, aQk int32
	var aak, aQl, aQm, aal, aam, aan, aao, cR, aap, aQn, aQo, aQp, aaq, aQq, aQr, aQs int32
	var pQ, aQt, aQu, aQv, aQw, gv, pR, aQx, pS, jC, wQ, aar, aas, aQy, aQz, aQA int32
	var aat, aQB, aQC, aau, aav, aaw, aax, aay, aQD, aQE, aQF, jD, aQG, aaz, aaA, aQH int32
	var aQI, aQJ, aaB, aaC, aaD, aaE, aaF, gw, aaG, aaH, aQK, aQL, aQM, sK, pT, aQN int32
	var aQO, aQP, aQQ, gx, aQR, pU, aaI, aaJ, aQS, aQT, aQU, aaK, aaL, aQV, aQW, pV int32
	var lR, aaM, aaN, aaO, aaP, aQX, aQY, aQZ, aaQ, aaR, wR, aQ0, aQ1, aQ2, aQ3, cS int32
	var aaS, aQ4, aQ5, aQ6, aaT, aQ7, aQ8, aQ9, pW, aaU, aRa, aRb, aRc, aRd, gy, aRe int32
	var pX, aaV, aaW, aRf, aRg, aRh, aaX, aaY, aRi, aRj, lS, aRk, aRl, pY, lT, aaZ int32
	var aa0, aa1, aa2, aa3, aa4, aRm, aRn, aRo, aa5, aa6, lU, aa7, aa8, aRp, aRq, aRr int32
	var aa9, aba, abb, sL, abc, abd, abe, abf, abg, abh, abi, abj, abk, abl, abm, abn int32
	var abo, abp, wS, abq, abr, abs, abt, abu, abv, sM, sN, b5, b6, b7, wT, sO int32
	var sP, lV, wU, wV, jE, jF, abw, abx, aby, abz, abA, abB, wW, wX, abC, abD int32
	var abE, wY, sQ, sR, abF, abG, abH, sS, abI, abJ, abK, abL, wZ, abM, abN, sT int32
	var sU, sV, sW, sX, sY, w0, w1, w2, w3, w4, w5, sZ, U, V, W, X int32
	var Y, Z, abO, jG, abP, abQ, abR, abS, abT, s0, w6, w7, w8, jH, abU, abV int32
	var abW, abX, abY, abZ, w9, xa, xb, xc, xd, xe, xf, xg, ab0, ab1, ab2, ab3 int32
	var ab4, pZ, lW, lX, lY, lZ, ab5, ab6, ab7, ab8, ab9, xh, jI, jJ, jK, jL int32
	var jM, jN, xi, s1, s2, s3, s4, aca, xj, xk, xl, xm, xn, xo, xp, acb int32
	var acc, acd, ace, acf, acg, xq, xr, xs, xt, xu, xv, xw, xx, eB, eC, eD int32
	var eE, p0, ach, aci, acj, ack, acl, acm, acn, xy, l1, l2, l3, l4, p1, s5 int32
	var p2, by, bz, bA, bB, bC, bD, aco, acp, acq, acr, acs, act, acu, acv, s6 int32
	var p3, xz, s7, p4, s8, gz, gA, gB, gC, s9, acw, acx, acy, acz, acA, acB int32
	var xA, xB, xC, xD, xE, xF, xG, xH, ta, tb, tc, td, te, p5, tf, tg int32
	var xI, xJ, xK, xL, xM, xN, xO, p6, p7, p8, p9, qa, ab, ac, ad, ae int32
	var af, th, acC, acD, acE, acF, acG, acH, acI, ti, tj, tk, tl, qb, aQ, aR int32
	var ch, ci, cj, tm, acJ, acK, acL, acM, acN, tn, to, tp, tq, tr, ts, xP int32
	var acO, acP, acQ, acR, acS, bE, bF, bG, bH, bI, tt, acT, acU, acV, acW, acX int32
	var eF, eG, eH, tu, acY, acZ, ac0, ac1, ac2, ac3, l5, ac4, qc, ac5, ac6, ac7 int32
	var ac8, ac9, ada, adb, adc, add, ade, adf, l6, l7, l8, tv, tw, adg, xQ, xR int32
	var xS, xT, xU, xV, qd, adh, xW, adi, adj, adk, adl, qe, qf, qg, xX, tx int32
	var adm, adn, ado, adp, adq, eI, eJ, eK, eL, eM, eN, eO, ck, xY, xZ, x0 int32
	var x1, eP, eQ, qh, l9, eR, eS, qi, eT, eU, adr, ads, adt, adu, cq, cr int32
	var qj, qk, ql, x2, adv, adw, adx, ady, adz, adA, adB, eV, eW, eX, ty, tz int32
	var x3, gD, qm, eY, qn, eZ, bJ, bK, adC, adD, adE, adF, qo, e0, qp, e1 int32
	var x4, qq, adG, gE, adH, qr, adI, gF, adJ, qs, adK, ma, adL, gG, adM, qt int32
	var adN, mb, adO, qu, adP, gH, adQ, mc, cl, cm, md, adR, gI, adS, me, jO int32
	var x5, mf, qv, qw, qx, mg, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS int32
	var adT, adU, adV, adW, mh, adX, mi, aA, aB, adY, gT, cT, cU, jP, jQ, jR int32
	var jS, qy, adZ, ad0, ad1, ad2, ad3, ad4, ad5, ad6, ad7, ad8, ad9, x6, e2, e3 int32
	var e4, e5, e6, e7, e8, e9, fa, jT, jU, jV, jW, jX, jY, jZ, j0, j1 int32
	var j2, aea, cs, ct, cu, qz, bT, bU, bV, tA, tB, tC, tD, aeb, aec, aed int32
	var aee, aef, aeg, aeh, aei, aej, aek, ael, aem, L, N, O, P, Q, R, S int32
	var T, y, z, A, B, C, D, E, F, G, fb, fc, fd, fe, ff, fg int32
	var fh, fi, fj, fk, aen, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, aeo, aep, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO int32
	var tP, tQ, qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, aeq int32
	var aer, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, tR, tS, tT int32
	var tU, tV, tW, tX, tY, tZ, t0, t1, t2, aes, aet, qN, qO, qP, j3, qQ int32
	var qR, qS, qT, qU, qV, qW, aeu, aev, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, aew, aex, mv, mw, mx, my, mz, mA, mB, mC, mD, j4, j5, j6 int32
	var j7, j8, j9, ka, kb, kc, aey, aez, qX, qY, qZ, kd, ke, q0, kf, kg int32
	var aeA, aeB, aeC, aeD, aeE, aeF, aeG, aeH, b8, b9, ca, cb, aeI, aeJ, aeK, aRs int32
	var aRt, aRu, x7, x8, aeL, aeM, aeN, aeO, f, g, h, aRv, aeP, aRw, aRx, x9 int32
	var aeQ, t3, aRy, aeR, aeS, aRz, aRA, aRB, aRC, fl, aRD, aRE, aeT, ya, yb int32
	var aRF, aRG, aRH, aRI, aRJ, aRK, aRL, aRM, aRN, aRO, aRP, aRQ, aRR, aRS, aRT, aRU int64
	var aRV, aRW, aRX, aRY, aRZ, aR0, aR1, aR2, aR3, aR4, aR5, aR6, aR7, aR8 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ae3, ajX, aka, akv, akE, ali, alv, alK, alZ, ame, amt, amG, amV, ana, anp, anD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = anS, an5, aoi, aov, aoL, ao1, aph, apx, apN, ap3, aqg, aqt, ars, arL, ar4, asn
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = asQ, ato, atB, atQ, at5, auk, aux, auM, auZ, avc, avp, avC, avS, av8, awl, awy
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = axG, ayO, azY, aAh, aAA, aAT, aBm, aBC, aBO, aB9, aCu, aCP, aDa, aDw, aDS, aEj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aEt, aEU, aE4, aFp, aFS, aF2, aGo, aGL, aG8, aHx, aHS, aIf, aIH, aIR, aI2, aJy
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aJR, aJ7, aKg, aKI, aKY, aLh, aLA, aLQ, aL3, aMb, aM3, aNk, aND, aNT, aN2, aOn
	_, _, _, _, _, _, _, _, _, _, _ = aOE, aOX, aPd, aPm, aPH, aPY, aQh, aQx, aQG, aQR, aRe
	aeU = m.G0
	b = aeU - 256
	m.G0 = b
	aeV = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(aeV)+uint32(_consts[0])))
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
	aRv = m.G1
	aeP = *(*int32)(unsafe.Add(a, uint32(aRv)+uint32(_consts[0])))
	if aeP == 0 {
		goto kX
	}
	aRw = m.G1
	aRx = *(*int32)(unsafe.Add(a, uint32(aRw)+uint32(_consts[1])))
	if g^1|base.B2i32(aRx == 0) != 0 {
		t3 = aeP
		goto kY
	}
	x9 = m.G1
	Fn8389(m, x9+20703, h, x9+1881)
	a = m.M
	aeQ = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[0])))
	if aeQ == 0 {
		fl = f
		goto E
	}
	t3 = aeQ
kY:
	aRy = m.G1
	*(*int32)(unsafe.Add(a, uint32(aRy)+uint32(_consts[0]))) = 0
	aeR = *(*int32)(unsafe.Add(a, uint32(t3)))
	if 1073741823 < aeR {
		fl = f
		goto E
	}
	aeS = aeR + -1
	*(*int32)(unsafe.Add(a, uint32(t3))) = aeS
	if aeS != 0 {
		fl = f
		goto E
	}
	m.Env.X_Py_Dealloc(m, t3)
	a = m.M
	fl = f
E:
	aRD = m.G1
	aRE = *(*int32)(unsafe.Add(a, uint32(aRD)+uint32(_consts[0])))
	if aRE != 0 {
		goto kZ
	}
	aeT = -1
k0:
	ya = aeT
	yb = fl
	goto ck
kU:
	aeW = m.G1
	aeX = m.G6
	aeY = *(*int32)(unsafe.Add(a, uint32(aeX)))
	m.Env.PyErr_SetString(m, aeY, aeW+117711)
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
	yh = m.Env.PyImport_AddModuleRef(m, yg+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[2]))) = yh
	if yh == 0 {
		f = b
		g = t4
		h = 1
		goto a
	}
	yi = m.G1
	yj = m.Env.PyImport_AddModuleRef(m, yi+62459)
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
	aeZ = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[0])))
	ae0 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[2])))
	ae1 = m.Env.PyObject_SetAttrString(m, aeZ, t5+93996, ae0)
	a = m.M
	if !(yk <= ae1) {
		f = b
		g = yk
		h = 1
		goto a
	}
	ae2 = m.G7
	t6 = *(*int32)(unsafe.Add(a, uint32(ae2)))
	if t6&-65536 == 51314688 {
		goto k2
	}
	yl = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(t6) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(t6)>>(uint(yl)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	t7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t7 + 20708
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t7 + 53884
	ym = b + 48
	ae3 = m.Env.PyOS_snprintf(m, ym, int32(200), t7+71310, b+yl)
	a = m.M
	yn = 1
	t8 = 0
	ae4 = m.Env.PyErr_WarnEx(m, t8, ym, yn)
	a = m.M
	if ae4 < t8 {
		f = b
		g = t8
		h = yn
		goto a
	}
k2:
	yo = 0
	ae5 = m.G1
	yp = m.Env.PyTuple_New(m, yo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae5)+uint32(_consts[4]))) = yp
	if yp == 0 {
		f = b
		g = yo
		h = 1
		goto a
	}
	yq = 0
	yr = m.G1
	ys = m.Env.PyBytes_FromStringAndSize(m, yr+122704, yq)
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
	yv = m.Env.PyUnicode_FromStringAndSize(m, yu+122704, yt)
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
	ae6 = m.G1
	ae7 = int32(*(*uint8)(unsafe.Add(a, uint32(ae6+584032+ua))))
	kh = yx
	q2 = ae7 | 65280
	gU = ua + 1
k4:
	if q2&1 == 0 {
		goto k5
	}
	ae8 = m.G1
	ae9 = int32(*(*uint8)(unsafe.Add(a, uint32(ae8+584032+gU))))
	*(*uint8)(unsafe.Add(a, uint32(mE+kh))) = uint8(ae9)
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
	afd = m.G1
	afe = int32(*(*uint16)(unsafe.Add(a, uint32(afd+581920+q6))))
	yC = afe & 4095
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
	aff = *(*int32)(unsafe.Add(a, uint32(b)+48))
	q8 = aff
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
	afa = m.G1
	yA = afa + 584032 + gU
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
	afb = m.G1
	afc = int32(*(*uint8)(unsafe.Add(a, uint32(afb+584032+gU+2))))
	uc = gU + 3
	q3 = afc
	ud = mF<<7&16256 + ub
	goto cn
co:
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	f = b
	g = aeN
	h = aeO
	goto a
k8:
	aRs = m.G1
	aRt = m.G6
	aRu = *(*int32)(unsafe.Add(a, uint32(aRt)))
	m.Env.PyErr_SetString(m, aRu, aRs+70322)
	a = m.M
	x7 = 1
	x8 = 0
	aeL = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aeL {
		f = b
		g = x8
		h = x7
		goto a
	}
	aeM = aeL + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = aeM
	if aeM != 0 {
		f = b
		g = x8
		h = x7
		goto a
	}
	aeN = x8
	aeO = x7
	goto co
ld:
	ui = yG
	q9 = -212
le:
	yI = m.G1
	yJ = int32(*(*uint8)(unsafe.Add(a, uint32(yI+583808+q9+212))))
	yK = m.Env.PyBytes_FromStringAndSize(m, mE+ui, yJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yI+979364+q9+2604))) = yK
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
		aeN = uk
		aeO = uj
		goto co
	}
	f = b
	g = uk
	h = uj
	goto a
la:
	afg = m.G1
	*(*int32)(unsafe.Add(a, uint32(afg+979364+q6+516))) = q8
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
	afh = m.G1
	afi = *(*int32)(unsafe.Add(a, uint32(afh+979364+ul)))
	afj = m.Env.PyObject_Hash(m, afi)
	a = m.M
	if afj == -1 {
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
	afk = m.G1
	yR = m.Env.PyLong_FromLong(m, int32(2048))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(afk)+uint32(_consts[7]))) = yR
	if yR == 0 {
		f = b
		g = cW
		h = cV
		goto a
	}
	afl = m.G1
	yS = m.Env.PyLong_FromLong(m, int32(2083))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(afl)+uint32(_consts[8]))) = yS
	if yS == 0 {
		f = b
		g = cW
		h = cV
		goto a
	}
	afm = m.G1
	yT = m.Env.PyLong_FromLong(m, int32(3306))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(afm)+uint32(_consts[9]))) = yT
	if yT == 0 {
		f = b
		g = cW
		h = cV
		goto a
	}
	afn = m.G1
	yU = m.Env.PyLong_FromLong(m, int32(4222))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(afn)+uint32(_consts[10]))) = yU
	if yU == 0 {
		f = b
		g = cW
		h = cV
		goto a
	}
	afo = m.G1
	yV = m.Env.PyLong_FromLong(m, int32(6379))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(afo)+uint32(_consts[11]))) = yV
	if yV == 0 {
		f = b
		g = cW
		h = cV
		goto a
	}
	afp = m.G1
	yW = m.Env.PyLong_FromLong(m, int32(9000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(afp)+uint32(_consts[12]))) = yW
	if yW == 0 {
		f = b
		g = cW
		h = cV
		goto a
	}
	afq = m.G1
	yX = m.Env.PyLong_FromLong(m, int32(9092))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(afq)+uint32(_consts[13]))) = yX
	if yX == 0 {
		f = b
		g = cW
		h = cV
		goto a
	}
	afr = m.G1
	yY = m.Env.PyLong_FromLong(m, int32(27017))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(afr)+uint32(_consts[14]))) = yY
	if yY == 0 {
		f = b
		g = cW
		h = cV
		goto a
	}
	afs = m.Env.PyErr_Occurred(m)
	a = m.M
	if afs != 0 {
		goto o
	}
	aft = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = aft
	yZ = 1
	mG = m.Env.PyTuple_Pack(m, yZ, b)
	a = m.M
	if mG == 0 {
		goto li
	}
	y0 = m.G1
	y1 = Fn8369(m, 0, y0+855400, mG)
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
	afu = m.G1
	afv = *(*int32)(unsafe.Add(a, uint32(afu)+uint32(_consts[15])))
	y4 = afv
lj:
	if y4 != 0 {
		goto cq
	}
li:
	afw = m.Env.PyErr_Occurred(m)
	a = m.M
	if afw == 0 {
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
	aeK = 1
	f = b
	g = aeK
	h = aeK
	goto a
cq:
	afx = m.Env.PyErr_Occurred(m)
	a = m.M
	if afx != 0 {
		goto o
	}
	y5 = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if y5 == 0 {
		goto X
	}
	afy = m.G1
	mH = m.Env.PyUnicode_FromStringAndSize(m, afy+102922, int32(9))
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
	afz = m.G1
	*(*int32)(unsafe.Add(a, uint32(afz)+uint32(_consts[16]))) = y8
ll:
	afC = m.G1
	afD = *(*int32)(unsafe.Add(a, uint32(afC)+uint32(_consts[17])))
	if afD == 0 {
		goto lm
	}
	um = m.G1
	afE = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[0])))
	afF = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[18])))
	afG = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[19])))
	afH = m.Env.PyObject_SetAttr(m, afE, afF, afG)
	a = m.M
	if afH < 0 {
		goto o
	}
lm:
	un = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if un == 0 {
		goto o
	}
	afI = m.G1
	afJ = m.Env.PyDict_GetItemString(m, un, afI+20708)
	a = m.M
	if afJ != 0 {
		goto ln
	}
	zc = m.G1
	afK = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[0])))
	afL = m.Env.PyDict_SetItemString(m, un, zc+20708, afK)
	a = m.M
	if afL < 0 {
		goto o
	}
ln:
	afM = Fn8370(m)
	a = m.M
	if afM < 0 {
		goto o
	}
	afN = Fn8371(m)
	a = m.M
	if afN < 0 {
		goto o
	}
	afO = Fn8372(m)
	a = m.M
	if afO < 0 {
		goto o
	}
	afP = Fn8373(m)
	a = m.M
	if afP < 0 {
		goto o
	}
	afQ = Fn8374(m)
	a = m.M
	if afQ < 0 {
		goto o
	}
	afR = Fn8375(m)
	a = m.M
	if afR < 0 {
		goto o
	}
	e = 1
	mJ = 0
	afS = m.G1
	afT = *(*int32)(unsafe.Add(a, uint32(afS)+uint32(_consts[20])))
	ki = Fn8376(m, afT, mJ, mJ, mJ, mJ)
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
	afA = m.G1
	*(*int32)(unsafe.Add(a, uint32(afA)+uint32(_consts[16]))) = zb
	afB = m.Env.PyErr_Occurred(m)
	a = m.M
	if afB == 0 {
		goto ll
	}
	f = b
	g = zb
	h = 1
	goto a
lo:
	zd = m.G1
	afU = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[1])))
	afV = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[21])))
	afW = m.Env.PyDict_SetItem(m, afU, afV, ki)
	a = m.M
	if 0 <= afW {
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
	aeb = tA
	aec = tB
	aed = tC
	aee = tD
	aef = 0
lq:
	aeg = aeb
	aeh = aec
	aei = aed
	aej = aee
	aek = aef
	ael = 0
lr:
	aem = 0
	L = aeg
	N = aeh
	O = aem
	P = aei
	Q = aej
	R = aek
	S = ael
	T = aem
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
	aen = 0
	i = fb
	j = b
	k = e
	l = fc
	n = aen
	o = aen
	p = fd
	q = fe
	r = ff
	s = fg
	t = fh
	u = fi
	v = fj
	w = fk
b:
	aeo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aeo {
		goto ct
	}
	aep = aeo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aep
	if aep != 0 {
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
	aeq = *(*int32)(unsafe.Add(a, uint32(qE)))
	if 1073741823 < aeq {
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
	aer = aeq + -1
	*(*int32)(unsafe.Add(a, uint32(qE))) = aer
	if aer != 0 {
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
	aes = *(*int32)(unsafe.Add(a, uint32(tU)))
	if 1073741823 < aes {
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
	aet = aes + -1
	*(*int32)(unsafe.Add(a, uint32(tU))) = aet
	if aet != 0 {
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
	aeu = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < aeu {
		goto az
	}
	aev = aeu + -1
	*(*int32)(unsafe.Add(a, uint32(j3))) = aev
	if aev != 0 {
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
	aew = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aew {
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
	aex = aew + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = aex
	if aex != 0 {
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
	aey = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < aey {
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
	aez = aey + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = aez
	if aez != 0 {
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
	aeA = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < aeA {
		goto aB
	}
	aeB = aeA + -1
	*(*int32)(unsafe.Add(a, uint32(kd))) = aeB
	if aeB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, kd)
	a = m.M
aB:
	if ke == 0 {
		goto aC
	}
	aeC = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < aeC {
		goto aC
	}
	aeD = aeC + -1
	*(*int32)(unsafe.Add(a, uint32(ke))) = aeD
	if aeD != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ke)
	a = m.M
aC:
	if kf == 0 {
		goto aD
	}
	aeE = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < aeE {
		goto aD
	}
	aeF = aeE + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = aeF
	if aeF != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, kf)
	a = m.M
aD:
	if kg == 0 {
		goto aE
	}
	aeG = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < aeG {
		goto aE
	}
	aeH = aeG + -1
	*(*int32)(unsafe.Add(a, uint32(kg))) = aeH
	if aeH != 0 {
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
	aeI = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < aeI {
		f = b8
		g = b9
		h = ca
		goto a
	}
	aeJ = aeI + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = aeJ
	if aeJ != 0 {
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
	afX = m.G1
	afY = *(*int32)(unsafe.Add(a, uint32(afX)+uint32(_consts[22])))
	kj = Fn8376(m, afY, mK, mK, mK, mK)
	a = m.M
	if kj == 0 {
		f = b
		g = e
		h = 38
		goto a
	}
	zg = m.G1
	afZ = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[1])))
	af0 = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[22])))
	af1 = m.Env.PyDict_SetItem(m, afZ, af0, kj)
	a = m.M
	if !(0 <= af1) {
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
	af2 = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af2
	uo = 0
	af3 = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[20])))
	gV = Fn8376(m, af3, b+48, 1, uo, uo)
	a = m.M
	if gV == 0 {
		f = b
		g = 1
		h = 39
		goto a
	}
	zk = 39
	af4 = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(af4)+uint32(_consts[23])))
	kk = Fn8377(m, gV, zl)
	a = m.M
	if kk == 0 {
		cs = gV
		ct = zk
		cu = uo
		goto t
	}
	af5 = m.G1
	af6 = *(*int32)(unsafe.Add(a, uint32(af5)+uint32(_consts[1])))
	af7 = m.Env.PyDict_SetItem(m, af6, zl, kk)
	a = m.M
	if 0 <= af7 {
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
	af8 = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af8
	up = 0
	af9 = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[25])))
	gW = Fn8376(m, af9, b+48, 1, up, up)
	a = m.M
	if gW == 0 {
		f = b
		g = 1
		h = 40
		goto a
	}
	zr = 40
	aga = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(aga)+uint32(_consts[24])))
	kl = Fn8377(m, gW, zs)
	a = m.M
	if kl == 0 {
		cs = gW
		ct = zr
		cu = up
		goto t
	}
	agb = m.G1
	agc = *(*int32)(unsafe.Add(a, uint32(agb)+uint32(_consts[1])))
	agd = m.Env.PyDict_SetItem(m, agc, zs, kl)
	a = m.M
	if !(0 <= agd) {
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
	age = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = age
	uq = 0
	agf = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[27])))
	gX = Fn8376(m, agf, b+48, 1, uq, uq)
	a = m.M
	if gX == 0 {
		f = b
		g = 1
		h = 41
		goto a
	}
	zy = 41
	agg = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(agg)+uint32(_consts[26])))
	km = Fn8377(m, gX, zz)
	a = m.M
	if km == 0 {
		cs = gX
		ct = zy
		cu = uq
		goto t
	}
	agh = m.G1
	agi = *(*int32)(unsafe.Add(a, uint32(agh)+uint32(_consts[1])))
	agj = m.Env.PyDict_SetItem(m, agi, zz, km)
	a = m.M
	if !(0 <= agj) {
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
	aRF = *(*int64)(unsafe.Add(a, uint32(ra)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aRF
	aRG = *(*int64)(unsafe.Add(a, uint32(ra)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aRG
	aRH = *(*int64)(unsafe.Add(a, uint32(ra)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aRH
	agk = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[31])))
	zE = 0
	kn = Fn8376(m, agk, b+48, 6, zE, zE)
	a = m.M
	if kn == 0 {
		f = b
		g = 1
		h = 42
		goto a
	}
	ur = m.G1
	aRI = *(*int64)(unsafe.Add(a, uint32(ur)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aRI
	aRJ = *(*int64)(unsafe.Add(a, uint32(ur)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aRJ
	aRK = *(*int64)(unsafe.Add(a, uint32(ur)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aRK
	us = 0
lu:
	zF = *(*int32)(unsafe.Add(a, uint32(b+48+us)))
	ko = Fn8377(m, kn, zF)
	a = m.M
	if ko == 0 {
		goto cE
	}
	agl = m.G1
	agm = *(*int32)(unsafe.Add(a, uint32(agl)+uint32(_consts[1])))
	agn = m.Env.PyDict_SetItem(m, agm, zF, ko)
	a = m.M
	if agn < 0 {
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
	ago = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ago
	aRL = *(*int64)(unsafe.Add(a, uint32(kp)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aRL
	agp = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = agp
	agq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = agq
	agr = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = agr
	ags = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[37])))
	zL = 0
	kq = Fn8376(m, ags, b+48, 6, zL, zL)
	a = m.M
	if kq != 0 {
		goto lv
	}
	f = b
	g = 1
	h = 43
	goto a
L:
	aea = 0
	i = jT
	j = b
	k = e
	l = jU
	n = aea
	o = jV
	p = aea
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
	e2 = ad4
	e3 = ad5
	e4 = ad6
	e5 = x6
	e6 = ad7
	e7 = ad8
	e8 = ad9
	e9 = x6
	fa = x6
	goto A
cI:
	ad3 = 0
	ad4 = adZ
	ad5 = ad0
	ad6 = ad1
	ad7 = ad2
	ad8 = ad3
	ad9 = ad3
	goto cH
lv:
	mL = m.G1
	agt = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = agt
	aRM = *(*int64)(unsafe.Add(a, uint32(mL)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aRM
	agu = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = agu
	agv = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = agv
	agw = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = agw
	ut = 0
lw:
	zM = *(*int32)(unsafe.Add(a, uint32(b+48+ut)))
	kr = Fn8377(m, kq, zM)
	a = m.M
	if kr == 0 {
		goto cJ
	}
	agx = m.G1
	agy = *(*int32)(unsafe.Add(a, uint32(agx)+uint32(_consts[1])))
	agz = m.Env.PyDict_SetItem(m, agy, zM, kr)
	a = m.M
	if agz < 0 {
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
	agA = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = agA
	aRN = *(*int64)(unsafe.Add(a, uint32(mM)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aRN
	agB = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = agB
	agC = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = agC
	uu = 0
	agD = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[42])))
	aD = Fn8376(m, agD, b+48, 5, uu, uu)
	a = m.M
	if aD != 0 {
		goto lx
	}
	f = b
	g = 1
	h = 45
	goto a
cE:
	adZ = kn
	ad0 = 42
	ad1 = ko
	ad2 = 0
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
	ahZ = m.G1
	ah0 = *(*int32)(unsafe.Add(a, uint32(ahZ)+uint32(_consts[43])))
	kH = Fn8376(m, ah0, mO, mO, mO, mO)
	a = m.M
	if kH != 0 {
		goto lz
	}
	f = b
	g = 1
	h = 65
	goto a
cJ:
	adZ = kq
	ad0 = 43
	ad1 = kr
	ad2 = 0
	goto cI
lx:
	mN = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[41])))
	zT = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[40])))
	zU = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[44])))
	zV = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[39])))
	cv = 45
	zW = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[38])))
	ks = Fn8377(m, aD, zW)
	a = m.M
	if ks == 0 {
		cs = aD
		ct = cv
		cu = uu
		goto t
	}
	zX = 0
	agE = m.G1
	agF = *(*int32)(unsafe.Add(a, uint32(agE)+uint32(_consts[1])))
	agG = m.Env.PyDict_SetItem(m, agF, zW, ks)
	a = m.M
	if agG < zX {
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
	kt = Fn8377(m, aD, zV)
	a = m.M
	if kt == 0 {
		cT = aD
		cU = cv
		goto y
	}
	z0 = 0
	agH = m.G1
	agI = *(*int32)(unsafe.Add(a, uint32(agH)+uint32(_consts[1])))
	agJ = m.Env.PyDict_SetItem(m, agI, zV, kt)
	a = m.M
	if agJ < z0 {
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
	ku = Fn8377(m, aD, zU)
	a = m.M
	if ku == 0 {
		cT = aD
		cU = cv
		goto y
	}
	z3 = 0
	agK = m.G1
	agL = *(*int32)(unsafe.Add(a, uint32(agK)+uint32(_consts[1])))
	agM = m.Env.PyDict_SetItem(m, agL, zU, ku)
	a = m.M
	if agM < z3 {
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
	kv = Fn8377(m, aD, zT)
	a = m.M
	if kv == 0 {
		cT = aD
		cU = cv
		goto y
	}
	z6 = 0
	agN = m.G1
	agO = *(*int32)(unsafe.Add(a, uint32(agN)+uint32(_consts[1])))
	agP = m.Env.PyDict_SetItem(m, agO, zT, kv)
	a = m.M
	if agP < z6 {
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
	kw = Fn8377(m, aD, zS)
	a = m.M
	if kw == 0 {
		cT = aD
		cU = cv
		goto y
	}
	agQ = m.G1
	agR = *(*int32)(unsafe.Add(a, uint32(agQ)+uint32(_consts[1])))
	agS = m.Env.PyDict_SetItem(m, agR, zS, kw)
	a = m.M
	if !(0 <= agS) {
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
	agT = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = agT
	uv = 0
	agU = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[42])))
	gY = Fn8376(m, agU, b+48, 1, uv, uv)
	a = m.M
	if gY == 0 {
		f = b
		g = 1
		h = 52
		goto a
	}
	Ae = 52
	agV = m.G1
	agW = *(*int32)(unsafe.Add(a, uint32(agV)+uint32(_consts[45])))
	kx = Fn8377(m, gY, agW)
	a = m.M
	if kx == 0 {
		cs = gY
		ct = Ae
		cu = uv
		goto t
	}
	Af = m.G1
	agX = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[1])))
	agY = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[46])))
	agZ = m.Env.PyDict_SetItem(m, agX, agY, kx)
	a = m.M
	if !(0 <= agZ) {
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
	ag0 = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag0
	uw = 0
	ag1 = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[42])))
	gZ = Fn8376(m, ag1, b+48, 1, uw, uw)
	a = m.M
	if gZ == 0 {
		f = b
		g = 1
		h = 53
		goto a
	}
	Al = 53
	ag2 = m.G1
	ag3 = *(*int32)(unsafe.Add(a, uint32(ag2)+uint32(_consts[47])))
	ky = Fn8377(m, gZ, ag3)
	a = m.M
	if ky == 0 {
		cs = gZ
		ct = Al
		cu = uw
		goto t
	}
	Am = m.G1
	ag4 = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[1])))
	ag5 = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[48])))
	ag6 = m.Env.PyDict_SetItem(m, ag4, ag5, ky)
	a = m.M
	if !(0 <= ag6) {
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
	ag7 = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag7
	ux = 0
	ag8 = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[50])))
	g0 = Fn8376(m, ag8, b+48, 1, ux, ux)
	a = m.M
	if g0 == 0 {
		f = b
		g = 1
		h = 54
		goto a
	}
	As = 54
	ag9 = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(ag9)+uint32(_consts[49])))
	kz = Fn8377(m, g0, At)
	a = m.M
	if kz == 0 {
		cs = g0
		ct = As
		cu = ux
		goto t
	}
	aha = m.G1
	ahb = *(*int32)(unsafe.Add(a, uint32(aha)+uint32(_consts[1])))
	ahc = m.Env.PyDict_SetItem(m, ahb, At, kz)
	a = m.M
	if !(0 <= ahc) {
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
	ahd = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ahd
	uy = 0
	ahe = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[52])))
	g1 = Fn8376(m, ahe, b+48, 1, uy, uy)
	a = m.M
	if g1 == 0 {
		f = b
		g = 1
		h = 56
		goto a
	}
	Az = 56
	ahf = m.G1
	AA = *(*int32)(unsafe.Add(a, uint32(ahf)+uint32(_consts[51])))
	kA = Fn8377(m, g1, AA)
	a = m.M
	if kA == 0 {
		cs = g1
		ct = Az
		cu = uy
		goto t
	}
	ahg = m.G1
	ahh = *(*int32)(unsafe.Add(a, uint32(ahg)+uint32(_consts[1])))
	ahi = m.Env.PyDict_SetItem(m, ahh, AA, kA)
	a = m.M
	if !(0 <= ahi) {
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
	aRO = *(*int64)(unsafe.Add(a, uint32(uz)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aRO
	ahj = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[54])))
	ahk = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[55])))
	cw = Fn8376(m, ahj, b+48, 2, ahk, 1)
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
	kB = Fn8377(m, cw, AH)
	a = m.M
	if kB == 0 {
		cT = cw
		cU = rb
		goto y
	}
	AI = 0
	ahl = m.G1
	ahm = *(*int32)(unsafe.Add(a, uint32(ahl)+uint32(_consts[1])))
	ahn = m.Env.PyDict_SetItem(m, ahm, AH, kB)
	a = m.M
	if ahn < AI {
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
	kC = Fn8377(m, cw, AG)
	a = m.M
	if kC == 0 {
		cT = cw
		cU = rb
		goto y
	}
	aho = m.G1
	ahp = *(*int32)(unsafe.Add(a, uint32(aho)+uint32(_consts[1])))
	ahq = m.Env.PyDict_SetItem(m, ahp, AG, kC)
	a = m.M
	if !(0 <= ahq) {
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
	ahr = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ahr
	ahs = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[58])))
	AP = 1
	aht = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[59])))
	g2 = Fn8376(m, ahs, b+48, AP, aht, AP)
	a = m.M
	if g2 == 0 {
		f = b
		g = 1
		h = 59
		goto a
	}
	AQ = 59
	ahu = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(ahu)+uint32(_consts[57])))
	kD = Fn8377(m, g2, AR)
	a = m.M
	if kD == 0 {
		cT = g2
		cU = AQ
		goto y
	}
	ahv = m.G1
	ahw = *(*int32)(unsafe.Add(a, uint32(ahv)+uint32(_consts[1])))
	ahx = m.Env.PyDict_SetItem(m, ahw, AR, kD)
	a = m.M
	if !(0 <= ahx) {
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
	ahy = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ahy
	ahz = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[61])))
	AW = 1
	ahA = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[62])))
	g3 = Fn8376(m, ahz, b+48, AW, ahA, AW)
	a = m.M
	if g3 == 0 {
		f = b
		g = 1
		h = 60
		goto a
	}
	AX = 60
	ahB = m.G1
	AY = *(*int32)(unsafe.Add(a, uint32(ahB)+uint32(_consts[60])))
	kE = Fn8377(m, g3, AY)
	a = m.M
	if kE == 0 {
		cT = g3
		cU = AX
		goto y
	}
	ahC = m.G1
	ahD = *(*int32)(unsafe.Add(a, uint32(ahC)+uint32(_consts[1])))
	ahE = m.Env.PyDict_SetItem(m, ahD, AY, kE)
	a = m.M
	if !(0 <= ahE) {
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
	ahF = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ahF
	ahG = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[64])))
	A3 = 1
	ahH = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[65])))
	g4 = Fn8376(m, ahG, b+48, A3, ahH, A3)
	a = m.M
	if g4 == 0 {
		f = b
		g = 1
		h = 61
		goto a
	}
	A4 = 61
	ahI = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(ahI)+uint32(_consts[63])))
	kF = Fn8377(m, g4, A5)
	a = m.M
	if kF == 0 {
		cT = g4
		cU = A4
		goto y
	}
	ahJ = m.G1
	ahK = *(*int32)(unsafe.Add(a, uint32(ahJ)+uint32(_consts[1])))
	ahL = m.Env.PyDict_SetItem(m, ahK, A5, kF)
	a = m.M
	if !(0 <= ahL) {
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
	ahM = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ahM
	ahN = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[67])))
	Ba = 1
	ahO = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[68])))
	g5 = Fn8376(m, ahN, b+48, Ba, ahO, Ba)
	a = m.M
	if g5 == 0 {
		f = b
		g = 1
		h = 62
		goto a
	}
	Bb = 62
	ahP = m.G1
	Bc = *(*int32)(unsafe.Add(a, uint32(ahP)+uint32(_consts[66])))
	kG = Fn8377(m, g5, Bc)
	a = m.M
	if kG == 0 {
		cT = g5
		cU = Bb
		goto y
	}
	ahQ = m.G1
	ahR = *(*int32)(unsafe.Add(a, uint32(ahQ)+uint32(_consts[1])))
	ahS = m.Env.PyDict_SetItem(m, ahR, Bc, kG)
	a = m.M
	if !(0 <= ahS) {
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
	ahT = m.G1
	ahU = *(*int32)(unsafe.Add(a, uint32(ahT)+uint32(_consts[32])))
	cx = Fn8378(m, ahU)
	a = m.M
	if cx == 0 {
		f = b
		g = 1
		h = 64
		goto a
	}
	ahV = m.G22
	if cx == ahV {
		goto dd
	}
	ahW = m.G21
	if cx == ahW {
		goto dd
	}
	ahX = m.G5
	if cx != ahX {
		goto lA
	}
dd:
	ahY = m.G22
	Bj = base.B2i32(cx == ahY)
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
	aRP = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aRP
	aic = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aic
	aid = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aid
	aie = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aie
	aif = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aif
	aig = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aig
	aih = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aih
	aRQ = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_rotl(aRQ, int64(32))
	aii = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aii
	aij = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aij
	aik = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aik
	ail = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ail
	aim = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aim
	ain = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ain
	aio = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aio
	aip = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aip
	aiq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aiq
	air = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = air
	ais = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ais
	ait = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ait
	aiu = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aiu
	aiv = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aiv
	aiw = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aiw
	kI = Fn8379(m, b+48, 25)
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
	ah8 = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[1])))
	ah9 = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[43])))
	aia = m.G5
	aib = m.Env.PyDict_SetItem(m, ah8, ah9, aia)
	a = m.M
	if 0 <= aib {
		goto de
	}
	f = b
	g = 1
	h = 70
	goto a
lz:
	Bm = m.G1
	ah1 = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[1])))
	ah2 = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[43])))
	ah3 = m.Env.PyDict_SetItem(m, ah1, ah2, kH)
	a = m.M
	if !(0 <= ah3) {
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
	ah4 = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[1])))
	ah5 = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[92])))
	ah6 = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[93])))
	ah7 = m.Env.PyDict_SetItem(m, ah4, ah5, ah6)
	a = m.M
	if 0 <= ah7 {
		goto de
	}
	f = b
	g = 1
	h = 67
	goto a
lB:
	Bq = 0
	Br = m.G1
	aix = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[1])))
	aiy = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[94])))
	aiz = m.Env.PyDict_SetItem(m, aix, aiy, kI)
	a = m.M
	if !(Bq <= aiz) {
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
	aiA = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[4])))
	Bv = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[73])))
	aiB = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[95])))
	aiC = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[96])))
	x = Fn8380(m, Bu, aiA, Bv, Bv, aiB, aiC)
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
	aiD = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[97])))
	aiE = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[98])))
	aiF = m.Env.PyDict_SetItem(m, bW, aiD, aiE)
	a = m.M
	if aiF < Bw {
		gT = Bw
		goto G
	}
	By = 0
	Bz = m.G1
	aiG = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[99])))
	aiH = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[100])))
	aiI = m.Env.PyDict_SetItem(m, bW, aiG, aiH)
	a = m.M
	if aiI < By {
		gT = By
		goto G
	}
	BA = 0
	BB = m.G1
	aiJ = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[101])))
	aiK = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[102])))
	aiL = m.Env.PyDict_SetItem(m, bW, aiJ, aiK)
	a = m.M
	if aiL < BA {
		gT = BA
		goto G
	}
	BC = 0
	BD = m.G1
	aiM = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[103])))
	aiN = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[104])))
	aiO = m.Env.PyDict_SetItem(m, bW, aiM, aiN)
	a = m.M
	if aiO < BC {
		gT = BC
		goto G
	}
	BE = 0
	BF = m.G1
	aiP = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[105])))
	aiQ = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[98])))
	aiR = m.Env.PyDict_SetItem(m, bW, aiP, aiQ)
	a = m.M
	if aiR < BE {
		gT = BE
		goto G
	}
	BG = 0
	BH = m.G1
	aiS = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[106])))
	aiT = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[104])))
	aiU = m.Env.PyDict_SetItem(m, bW, aiS, aiT)
	a = m.M
	if aiU < BG {
		gT = BG
		goto G
	}
	BI = 0
	BJ = m.G1
	aiV = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[107])))
	aiW = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[102])))
	aiX = m.Env.PyDict_SetItem(m, bW, aiV, aiW)
	a = m.M
	if aiX < BI {
		gT = BI
		goto G
	}
	aiY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aiZ = m.G9
	ai0 = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(ai0)+uint32(_consts[108])))
	if aiY != aiZ {
		goto lC
	}
	ai1 = m.Env.PyDict_SetItem(m, x, BK, bW)
	a = m.M
	BL = ai1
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
	ai3 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ai4 = m.G9
	ai5 = m.G1
	BP = *(*int32)(unsafe.Add(a, uint32(ai5)+uint32(_consts[97])))
	if ai3 != ai4 {
		goto lE
	}
	ai6 = m.G5
	ai7 = m.Env.PyDict_SetItem(m, x, BP, ai6)
	a = m.M
	BQ = ai7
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
	ai2 = m.Env.PyObject_SetItem(m, x, BK, bW)
	a = m.M
	BL = ai2
	goto lD
lE:
	ai8 = m.G5
	ai9 = m.Env.PyObject_SetItem(m, x, BP, ai8)
	a = m.M
	BQ = ai9
	goto lF
lG:
	aja = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ajb = m.G9
	ajc = m.G1
	BS = *(*int32)(unsafe.Add(a, uint32(ajc)+uint32(_consts[99])))
	if aja != ajb {
		goto lH
	}
	ajd = m.G5
	aje = m.Env.PyDict_SetItem(m, x, BS, ajd)
	a = m.M
	BT = aje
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
	ajf = m.G5
	ajg = m.Env.PyObject_SetItem(m, x, BS, ajf)
	a = m.M
	BT = ajg
	goto lI
lJ:
	ajh = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aji = m.G9
	ajj = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(ajj)+uint32(_consts[101])))
	if ajh != aji {
		goto lK
	}
	ajk = m.G5
	ajl = m.Env.PyDict_SetItem(m, x, BV, ajk)
	a = m.M
	BW = ajl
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
	ajm = m.G5
	ajn = m.Env.PyObject_SetItem(m, x, BV, ajm)
	a = m.M
	BW = ajn
	goto lL
lM:
	ajo = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ajp = m.G9
	ajq = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(ajq)+uint32(_consts[103])))
	if ajo != ajp {
		goto lN
	}
	ajr = m.G5
	ajs = m.Env.PyDict_SetItem(m, x, BY, ajr)
	a = m.M
	BZ = ajs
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
	ajt = m.G5
	aju = m.Env.PyObject_SetItem(m, x, BY, ajt)
	a = m.M
	BZ = aju
	goto lO
lP:
	ajv = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ajw = m.G9
	ajx = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(ajx)+uint32(_consts[105])))
	if ajv != ajw {
		goto lQ
	}
	ajy = m.G5
	ajz = m.Env.PyDict_SetItem(m, x, B1, ajy)
	a = m.M
	B2 = ajz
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
	ajA = m.G5
	ajB = m.Env.PyObject_SetItem(m, x, B1, ajA)
	a = m.M
	B2 = ajB
	goto lR
lS:
	ajC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ajD = m.G9
	ajE = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(ajE)+uint32(_consts[106])))
	if ajC != ajD {
		goto lT
	}
	ajF = m.G5
	ajG = m.Env.PyDict_SetItem(m, x, B4, ajF)
	a = m.M
	B5 = ajG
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
	ajH = m.G5
	ajI = m.Env.PyObject_SetItem(m, x, B4, ajH)
	a = m.M
	B5 = ajI
	goto lU
lV:
	ajJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ajK = m.G9
	ajL = m.G1
	B7 = *(*int32)(unsafe.Add(a, uint32(ajL)+uint32(_consts[107])))
	if ajJ != ajK {
		goto lW
	}
	ajM = m.G5
	ajN = m.Env.PyDict_SetItem(m, x, B7, ajM)
	a = m.M
	B8 = ajN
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
	ajO = m.G5
	ajP = m.Env.PyObject_SetItem(m, x, B7, ajO)
	a = m.M
	B8 = ajP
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
	ajQ = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[109])))
	ajR = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[110])))
	ajS = m.Env.PyDict_SetItem(m, da, ajQ, ajR)
	a = m.M
	if ajS < B9 {
		jP = x
		jQ = rd
		jR = da
		jS = B9
		goto M
	}
	uG = 0
	mQ = m.G1
	ajT = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[111])))
	ajU = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[95])))
	ajV = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[1])))
	ajW = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[112])))
	db = Fn8381(m, mQ+854112, uG, ajT, uG, ajU, ajV, ajW)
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
	ajX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, db)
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
	ajY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ajZ = m.G9
	aj0 = m.G1
	Cb = *(*int32)(unsafe.Add(a, uint32(aj0)+uint32(_consts[113])))
	if ajY != ajZ {
		goto lZ
	}
	aj1 = m.Env.PyDict_SetItem(m, x, Cb, db)
	a = m.M
	Cc = aj1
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
	aj2 = m.Env.PyObject_SetItem(m, x, Cb, db)
	a = m.M
	Cc = aj2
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
	aj3 = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[109])))
	aj4 = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[114])))
	aj5 = m.Env.PyDict_SetItem(m, fm, aj3, aj4)
	a = m.M
	if aj5 < Cf {
		adX = Cf
		goto dj
	}
	rf = 0
	mS = m.G1
	aj6 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[115])))
	aj7 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[95])))
	aj8 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[1])))
	aj9 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[116])))
	g6 = Fn8381(m, mS+854128, rf, aj6, rf, aj7, aj8, aj9)
	a = m.M
	if g6 == rf {
		adX = rf
		goto dj
	}
	aka = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g6)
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
	akb = m.G1
	akc = *(*int32)(unsafe.Add(a, uint32(akb)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g6
	g7 = Fn8382(m, akc, b+52, -2147483647)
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
		adU = x
		adV = re
		adW = Ch
		goto dl
	}
	akd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ake = m.G9
	akf = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(akf)+uint32(_consts[118])))
	if akd != ake {
		goto l2
	}
	akg = m.Env.PyDict_SetItem(m, x, Ck, g7)
	a = m.M
	Cl = akg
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
	adY = 0
	tA = aA
	tB = aB
	tC = adY
	tD = adY
	goto ax
dj:
	mi = 0
	fb = x
	fc = re
	fd = fm
	fe = mi
	ff = mi
	fg = adX
	fh = mi
	fi = mi
	fj = mi
	fk = mi
	goto F
dl:
	mh = 0
	y = adU
	z = adV
	A = mh
	B = mh
	C = adW
	D = mh
	E = mh
	F = mh
	G = mh
	goto c
l2:
	akh = m.Env.PyObject_SetItem(m, x, Ck, g7)
	a = m.M
	Cl = akh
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
	aki = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[119])))
	akj = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[120])))
	akk = m.Env.PyDict_SetItem(m, cd, aki, akj)
	a = m.M
	if akk < Co {
		qv = kK
		qw = cd
		qx = Co
		goto R
	}
	Cq = 0
	Cr = m.G1
	akl = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[121])))
	akm = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[60])))
	akn = m.Env.PyDict_SetItem(m, cd, akl, akm)
	a = m.M
	if akn < Cq {
		qv = kK
		qw = cd
		qx = Cq
		goto R
	}
	Cs = 0
	Ct = m.G1
	ako = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[109])))
	akp = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[122])))
	akq = m.Env.PyDict_SetItem(m, cd, ako, akp)
	a = m.M
	if akq < Cs {
		qv = kK
		qw = cd
		qx = Cs
		goto R
	}
	rg = 0
	mU = m.G1
	akr = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[123])))
	aks = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[95])))
	akt = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[1])))
	aku = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[124])))
	de = Fn8381(m, mU+854144, rg, akr, rg, aks, akt, aku)
	a = m.M
	if de == rg {
		qv = kK
		qw = cd
		qx = rg
		goto R
	}
	akv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, de)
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
	akw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	akx = m.G9
	aky = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(aky)+uint32(_consts[125])))
	if akw != akx {
		goto l5
	}
	akz = m.Env.PyDict_SetItem(m, x, Cu, de)
	a = m.M
	Cv = akz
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
	adT = 0
	i = gJ
	j = b
	k = e
	l = gK
	n = gL
	o = adT
	p = adT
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
	akA = m.Env.PyObject_SetItem(m, x, Cu, de)
	a = m.M
	Cv = akA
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
	akB = *(*int32)(unsafe.Add(a, uint32(Cy)+uint32(_consts[4])))
	akC = *(*int32)(unsafe.Add(a, uint32(Cy)+uint32(_consts[73])))
	uH = 0
	akD = m.G8
	cy = Fn8383(m, akD, akC, akB, x)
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
	akE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	uI = 102
	akF = m.G1
	akG = *(*int32)(unsafe.Add(a, uint32(akF)+uint32(_consts[21])))
	fn = Fn8378(m, akG)
	a = m.M
	if fn == 0 {
		qv = uI
		qw = uH
		qx = cy
		goto R
	}
	akH = m.G1
	Cz = *(*int32)(unsafe.Add(a, uint32(akH)+uint32(_consts[126])))
	akI = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	CA = *(*int32)(unsafe.Add(a, uint32(akI)+72))
	if CA == 0 {
		goto l8
	}
	akJ = m.T0[CA].(func(*base.Module, int32, int32) int32)(m, fn, Cz)
	a = m.M
	kM = akJ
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
	akK = m.Env.PyObject_GetAttr(m, fn, Cz)
	a = m.M
	kM = akK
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
	kN = Fn8382(m, kM, b+52, -2147483647)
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
	akL = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[1])))
	akM = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[73])))
	akN = m.Env.PyDict_SetItem(m, akL, akM, kN)
	a = m.M
	if !(0 <= akN) {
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
	akO = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[4])))
	CM = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[127])))
	akP = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[95])))
	c = Fn8380(m, uJ, akO, CM, CM, akP, uJ)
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
		adU = c
		adV = 158
		adW = uJ
		goto dl
	}
	CN = 0
	CO = m.G1
	akQ = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[128])))
	akR = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[129])))
	akS = m.Env.PyDict_SetItem(m, df, akQ, akR)
	a = m.M
	if akS < CN {
		x5 = CN
		goto aI
	}
	CP = 0
	CQ = m.G1
	akT = *(*int32)(unsafe.Add(a, uint32(CQ)+uint32(_consts[130])))
	akU = *(*int32)(unsafe.Add(a, uint32(CQ)+uint32(_consts[48])))
	akV = m.Env.PyDict_SetItem(m, df, akT, akU)
	a = m.M
	if akV < CP {
		x5 = CP
		goto aI
	}
	akW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	akX = m.G9
	akY = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(akY)+uint32(_consts[108])))
	if akW != akX {
		goto mb
	}
	akZ = m.Env.PyDict_SetItem(m, c, CR, df)
	a = m.M
	CS = akZ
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
	ak1 = m.G1
	ak2 = *(*int32)(unsafe.Add(a, uint32(ak1)+uint32(_consts[73])))
	mW = Fn8378(m, ak2)
	a = m.M
	if mW == CW {
		goto du
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	ha = Fn8382(m, mW, b+52, -2147483648)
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
	ak3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak4 = m.G9
	ak5 = m.G1
	C0 = *(*int32)(unsafe.Add(a, uint32(ak5)+uint32(_consts[128])))
	if ak3 != ak4 {
		goto md
	}
	ak6 = m.Env.PyDict_SetItem(m, c, C0, ha)
	a = m.M
	C1 = ak6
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
	ak0 = m.Env.PyObject_SetItem(m, c, CR, df)
	a = m.M
	CS = ak0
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
	ak7 = m.Env.PyObject_SetItem(m, c, C0, ha)
	a = m.M
	C1 = ak7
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
	ak8 = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[131])))
	ak9 = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[132])))
	ala = m.Env.PyDict_SetItem(m, cz, ak8, ak9)
	a = m.M
	if ala < C4 {
		adS = C4
		goto dx
	}
	C6 = 0
	C7 = m.G1
	alb = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[109])))
	alc = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[133])))
	ald = m.Env.PyDict_SetItem(m, cz, alb, alc)
	a = m.M
	if ald < C6 {
		adS = C6
		goto dx
	}
	uL = 0
	mX = m.G1
	ale = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[134])))
	alf = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[95])))
	alg = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[1])))
	alh = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[135])))
	dg = Fn8381(m, mX+854160, uL, ale, uL, alf, alg, alh)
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
	fd = adS
	fe = me
	ff = me
	fg = cz
	fh = me
	fi = me
	fj = me
	fk = me
	goto F
mg:
	ali = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dg)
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
	alj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	alk = m.G9
	all = m.G1
	C8 = *(*int32)(unsafe.Add(a, uint32(all)+uint32(_consts[136])))
	if alj != alk {
		goto mh
	}
	alm = m.Env.PyDict_SetItem(m, c, C8, dg)
	a = m.M
	C9 = alm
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
	aln = m.Env.PyObject_SetItem(m, c, C8, dg)
	a = m.M
	C9 = aln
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
	alo = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[109])))
	alp = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[137])))
	alq = m.Env.PyDict_SetItem(m, fp, alo, alp)
	a = m.M
	if alq < Dc {
		adR = Dc
		goto dz
	}
	rj = 0
	m0 = m.G1
	alr = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[138])))
	als = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[95])))
	alt = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[1])))
	alu = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[139])))
	hb = Fn8381(m, m0+854176, rj, alr, rj, als, alt, alu)
	a = m.M
	if hb == rj {
		adR = rj
		goto dz
	}
	alv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hb)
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
	alw = m.G1
	alx = *(*int32)(unsafe.Add(a, uint32(alw)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hb
	hc = Fn8382(m, alx, b+52, -2147483647)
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
	aly = *(*int32)(unsafe.Add(a, uint32(c)+4))
	alz = m.G9
	alA = m.G1
	Dh = *(*int32)(unsafe.Add(a, uint32(alA)+uint32(_consts[140])))
	if aly != alz {
		goto mk
	}
	alB = m.Env.PyDict_SetItem(m, c, Dh, hc)
	a = m.M
	Di = alB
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
	o = adR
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
	alC = m.Env.PyObject_SetItem(m, c, Dh, hc)
	a = m.M
	Di = alC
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
	alD = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[109])))
	alE = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[104])))
	alF = m.Env.PyDict_SetItem(m, fq, alD, alE)
	a = m.M
	if alF < Dl {
		adQ = Dl
		goto dC
	}
	rl = 0
	m3 = m.G1
	alG = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[141])))
	alH = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[95])))
	alI = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[1])))
	alJ = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[142])))
	hd = Fn8381(m, m3+854192, rl, alG, rl, alH, alI, alJ)
	a = m.M
	if hd == rl {
		adQ = rl
		goto dC
	}
	alK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hd)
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
	alL = m.G1
	alM = *(*int32)(unsafe.Add(a, uint32(alL)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hd
	he = Fn8382(m, alM, b+52, -2147483647)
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
	alN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	alO = m.G9
	alP = m.G1
	Dq = *(*int32)(unsafe.Add(a, uint32(alP)+uint32(_consts[143])))
	if alN != alO {
		goto mn
	}
	alQ = m.Env.PyDict_SetItem(m, c, Dq, he)
	a = m.M
	Dr = alQ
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
	jV = adQ
	jW = mc
	jX = mc
	jY = fq
	jZ = mc
	j0 = mc
	j1 = mc
	j2 = mc
	goto L
mn:
	alR = m.Env.PyObject_SetItem(m, c, Dq, he)
	a = m.M
	Dr = alR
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
	alS = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[109])))
	alT = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[104])))
	alU = m.Env.PyDict_SetItem(m, dh, alS, alT)
	a = m.M
	if alU < 0 {
		cl = m6
		cm = dh
		goto p
	}
	m7 = m.G1
	uM = 0
	alV = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[144])))
	alW = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[95])))
	alX = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[1])))
	alY = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[145])))
	hf = Fn8381(m, m7+854208, uM, alV, uM, alW, alX, alY)
	a = m.M
	if hf == uM {
		cl = m6
		cm = dh
		goto p
	}
	alZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hf)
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
	al0 = m.G1
	al1 = *(*int32)(unsafe.Add(a, uint32(al0)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hf
	hg = Fn8382(m, al1, b+52, -2147483647)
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
	al2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al3 = m.G9
	al4 = m.G1
	Dy = *(*int32)(unsafe.Add(a, uint32(al4)+uint32(_consts[146])))
	if al2 != al3 {
		goto mq
	}
	al5 = m.Env.PyDict_SetItem(m, c, Dy, hg)
	a = m.M
	Dz = al5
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
	al6 = m.Env.PyObject_SetItem(m, c, Dy, hg)
	a = m.M
	Dz = al6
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
	al7 = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[109])))
	al8 = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[104])))
	al9 = m.Env.PyDict_SetItem(m, fr, al7, al8)
	a = m.M
	if al9 < DC {
		adP = DC
		goto dH
	}
	rn = 0
	na = m.G1
	ama = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[147])))
	amb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[95])))
	amc = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[1])))
	amd = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[148])))
	hh = Fn8381(m, na+854224, rn, ama, rn, amb, amc, amd)
	a = m.M
	if hh == rn {
		adP = rn
		goto dH
	}
	ame = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hh)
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
	amf = m.G1
	amg = *(*int32)(unsafe.Add(a, uint32(amf)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hh
	hi = Fn8382(m, amg, b+52, -2147483647)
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
	amh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ami = m.G9
	amj = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(amj)+uint32(_consts[149])))
	if amh != ami {
		goto mt
	}
	amk = m.Env.PyDict_SetItem(m, c, DH, hi)
	a = m.M
	DI = amk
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
	o = adP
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
	aml = m.Env.PyObject_SetItem(m, c, DH, hi)
	a = m.M
	DI = aml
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
	amm = *(*int32)(unsafe.Add(a, uint32(DM)+uint32(_consts[109])))
	amn = *(*int32)(unsafe.Add(a, uint32(DM)+uint32(_consts[104])))
	amo = m.Env.PyDict_SetItem(m, fs, amm, amn)
	a = m.M
	if amo < DL {
		adO = DL
		goto dK
	}
	ro = 0
	nd = m.G1
	amp = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[150])))
	amq = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[95])))
	amr = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[1])))
	ams = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[151])))
	di = Fn8381(m, nd+854240, ro, amp, ro, amq, amr, ams)
	a = m.M
	if di == ro {
		adO = ro
		goto dK
	}
	amt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, di)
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
	amu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	amv = m.G9
	amw = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(amw)+uint32(_consts[152])))
	if amu != amv {
		goto mw
	}
	amx = m.Env.PyDict_SetItem(m, c, DN, di)
	a = m.M
	DO = amx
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
	e4 = adO
	e5 = fs
	e6 = qu
	e7 = qu
	e8 = qu
	e9 = qu
	fa = qu
	goto A
mw:
	amy = m.Env.PyObject_SetItem(m, c, DN, di)
	a = m.M
	DO = amy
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
	amz = *(*int32)(unsafe.Add(a, uint32(DS)+uint32(_consts[109])))
	amA = *(*int32)(unsafe.Add(a, uint32(DS)+uint32(_consts[98])))
	amB = m.Env.PyDict_SetItem(m, ft, amz, amA)
	a = m.M
	if amB < DR {
		adN = DR
		goto dM
	}
	rq = 0
	nf = m.G1
	amC = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[153])))
	amD = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[95])))
	amE = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[1])))
	amF = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[154])))
	hj = Fn8381(m, nf+854256, rq, amC, rq, amD, amE, amF)
	a = m.M
	if hj == rq {
		adN = rq
		goto dM
	}
	amG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hj)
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
	amH = m.G1
	amI = *(*int32)(unsafe.Add(a, uint32(amH)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hj
	hk = Fn8382(m, amI, b+52, -2147483647)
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
	amJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	amK = m.G9
	amL = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(amL)+uint32(_consts[155])))
	if amJ != amK {
		goto mz
	}
	amM = m.Env.PyDict_SetItem(m, c, DW, hk)
	a = m.M
	DX = amM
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
	jV = adN
	jW = mb
	jX = mb
	jY = ft
	jZ = mb
	j0 = mb
	j1 = mb
	j2 = mb
	goto L
mz:
	amN = m.Env.PyObject_SetItem(m, c, DW, hk)
	a = m.M
	DX = amN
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
	amO = *(*int32)(unsafe.Add(a, uint32(D1)+uint32(_consts[109])))
	amP = *(*int32)(unsafe.Add(a, uint32(D1)+uint32(_consts[104])))
	amQ = m.Env.PyDict_SetItem(m, fu, amO, amP)
	a = m.M
	if amQ < D0 {
		adM = D0
		goto dP
	}
	rs = 0
	nh = m.G1
	amR = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[156])))
	amS = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[95])))
	amT = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[1])))
	amU = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[157])))
	hl = Fn8381(m, nh+854272, rs, amR, rs, amS, amT, amU)
	a = m.M
	if hl == rs {
		adM = rs
		goto dP
	}
	amV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hl)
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
	amW = m.G1
	amX = *(*int32)(unsafe.Add(a, uint32(amW)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hl
	hm = Fn8382(m, amX, b+52, -2147483647)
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
	amY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	amZ = m.G9
	am0 = m.G1
	D5 = *(*int32)(unsafe.Add(a, uint32(am0)+uint32(_consts[158])))
	if amY != amZ {
		goto mC
	}
	am1 = m.Env.PyDict_SetItem(m, c, D5, hm)
	a = m.M
	D6 = am1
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
	e4 = adM
	e5 = fu
	e6 = qt
	e7 = qt
	e8 = qt
	e9 = qt
	fa = qt
	goto A
mC:
	am2 = m.Env.PyObject_SetItem(m, c, D5, hm)
	a = m.M
	D6 = am2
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
	am3 = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[109])))
	am4 = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[104])))
	am5 = m.Env.PyDict_SetItem(m, fv, am3, am4)
	a = m.M
	if am5 < D9 {
		adL = D9
		goto dS
	}
	ru = 0
	nj = m.G1
	am6 = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[159])))
	am7 = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[95])))
	am8 = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[1])))
	am9 = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[160])))
	hn = Fn8381(m, nj+854288, ru, am6, ru, am7, am8, am9)
	a = m.M
	if hn == ru {
		adL = ru
		goto dS
	}
	ana = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hn)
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
	anb = m.G1
	anc = *(*int32)(unsafe.Add(a, uint32(anb)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hn
	ho = Fn8382(m, anc, b+52, -2147483647)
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
	and = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ane = m.G9
	anf = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(anf)+uint32(_consts[161])))
	if and != ane {
		goto mF
	}
	ang = m.Env.PyDict_SetItem(m, c, Ee, ho)
	a = m.M
	Ef = ang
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
	o = adL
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
	anh = m.Env.PyObject_SetItem(m, c, Ee, ho)
	a = m.M
	Ef = anh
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
	ani = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[109])))
	anj = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[162])))
	ank = m.Env.PyDict_SetItem(m, dn, ani, anj)
	a = m.M
	if ank < 0 {
		cl = rv
		cm = dn
		goto p
	}
	nl = m.G1
	uO = 0
	anl = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[163])))
	anm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[95])))
	ann = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[1])))
	ano = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[164])))
	do = Fn8381(m, nl+854304, uO, anl, uO, anm, ann, ano)
	a = m.M
	if do == uO {
		cl = rv
		cm = dn
		goto p
	}
	anp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, do)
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
	anq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	anr = m.G9
	ans = m.G1
	Ej = *(*int32)(unsafe.Add(a, uint32(ans)+uint32(_consts[165])))
	if anq != anr {
		goto mI
	}
	ant = m.Env.PyDict_SetItem(m, c, Ej, do)
	a = m.M
	Ek = ant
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
	anu = m.Env.PyObject_SetItem(m, c, Ej, do)
	a = m.M
	Ek = anu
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
	anv = *(*int32)(unsafe.Add(a, uint32(Eo)+uint32(_consts[109])))
	anw = *(*int32)(unsafe.Add(a, uint32(Eo)+uint32(_consts[104])))
	anx = m.Env.PyDict_SetItem(m, fw, anv, anw)
	a = m.M
	if anx < En {
		adK = En
		goto dW
	}
	rx = 0
	no = m.G1
	anz = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[166])))
	anA = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[95])))
	anB = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[1])))
	anC = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[167])))
	hp = Fn8381(m, no+854320, rx, anz, rx, anA, anB, anC)
	a = m.M
	if hp == rx {
		adK = rx
		goto dW
	}
	anD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hp)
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
	anE = m.G1
	anF = *(*int32)(unsafe.Add(a, uint32(anE)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hp
	hq = Fn8382(m, anF, b+52, -2147483647)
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
	anG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	anH = m.G9
	anI = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(anI)+uint32(_consts[168])))
	if anG != anH {
		goto mL
	}
	anJ = m.Env.PyDict_SetItem(m, c, Es, hq)
	a = m.M
	Et = anJ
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
	jV = adK
	jW = ma
	jX = ma
	jY = fw
	jZ = ma
	j0 = ma
	j1 = ma
	j2 = ma
	goto L
mL:
	anK = m.Env.PyObject_SetItem(m, c, Es, hq)
	a = m.M
	Et = anK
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
	anL = *(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[109])))
	anM = *(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[137])))
	anN = m.Env.PyDict_SetItem(m, fx, anL, anM)
	a = m.M
	if anN < Ew {
		adJ = Ew
		goto dZ
	}
	ry = 0
	nr = m.G1
	anO = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[169])))
	anP = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[95])))
	anQ = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[1])))
	anR = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[170])))
	dp = Fn8381(m, nr+854336, ry, anO, ry, anP, anQ, anR)
	a = m.M
	if dp == ry {
		adJ = ry
		goto dZ
	}
	anS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dp)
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
	anT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	anU = m.G9
	anV = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(anV)+uint32(_consts[171])))
	if anT != anU {
		goto mO
	}
	anW = m.Env.PyDict_SetItem(m, c, Ey, dp)
	a = m.M
	Ez = anW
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
	e4 = adJ
	e5 = fx
	e6 = qs
	e7 = qs
	e8 = qs
	e9 = qs
	fa = qs
	goto A
mO:
	anX = m.Env.PyObject_SetItem(m, c, Ey, dp)
	a = m.M
	Ez = anX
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
	anY = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[109])))
	anZ = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[137])))
	an0 = m.Env.PyDict_SetItem(m, fy, anY, anZ)
	a = m.M
	if an0 < EC {
		adI = EC
		goto d1
	}
	rz = 0
	nt = m.G1
	an1 = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[172])))
	an2 = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[95])))
	an3 = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[1])))
	an4 = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[173])))
	dr = Fn8381(m, nt+854352, rz, an1, rz, an2, an3, an4)
	a = m.M
	if dr == rz {
		adI = rz
		goto d1
	}
	an5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dr)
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
	an6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an7 = m.G9
	an8 = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(an8)+uint32(_consts[174])))
	if an6 != an7 {
		goto mR
	}
	an9 = m.Env.PyDict_SetItem(m, c, EE, dr)
	a = m.M
	EF = an9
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
	o = adI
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
	aoa = m.Env.PyObject_SetItem(m, c, EE, dr)
	a = m.M
	EF = aoa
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
	aob = *(*int32)(unsafe.Add(a, uint32(EJ)+uint32(_consts[109])))
	aoc = *(*int32)(unsafe.Add(a, uint32(EJ)+uint32(_consts[137])))
	aod = m.Env.PyDict_SetItem(m, fz, aob, aoc)
	a = m.M
	if aod < EI {
		adH = EI
		goto d3
	}
	rA = 0
	nw = m.G1
	aoe = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[175])))
	aof = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[95])))
	aog = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[1])))
	aoh = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[176])))
	ds = Fn8381(m, nw+854368, rA, aoe, rA, aof, aog, aoh)
	a = m.M
	if ds == rA {
		adH = rA
		goto d3
	}
	aoi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ds)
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
	aoj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aok = m.G9
	aol = m.G1
	EK = *(*int32)(unsafe.Add(a, uint32(aol)+uint32(_consts[177])))
	if aoj != aok {
		goto mU
	}
	aom = m.Env.PyDict_SetItem(m, c, EK, ds)
	a = m.M
	EL = aom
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
	e4 = adH
	e5 = fz
	e6 = qr
	e7 = qr
	e8 = qr
	e9 = qr
	fa = qr
	goto A
mU:
	aon = m.Env.PyObject_SetItem(m, c, EK, ds)
	a = m.M
	EL = aon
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
	aoo = *(*int32)(unsafe.Add(a, uint32(EP)+uint32(_consts[109])))
	aop = *(*int32)(unsafe.Add(a, uint32(EP)+uint32(_consts[137])))
	aoq = m.Env.PyDict_SetItem(m, fA, aoo, aop)
	a = m.M
	if aoq < EO {
		adG = EO
		goto d5
	}
	rB = 0
	ny = m.G1
	aor = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[178])))
	aos = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[95])))
	aot = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[1])))
	aou = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[179])))
	du = Fn8381(m, ny+854384, rB, aor, rB, aos, aot, aou)
	a = m.M
	if du == rB {
		adG = rB
		goto d5
	}
	aov = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, du)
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
	aow = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aox = m.G9
	aoy = m.G1
	EQ = *(*int32)(unsafe.Add(a, uint32(aoy)+uint32(_consts[180])))
	if aow != aox {
		goto mX
	}
	aoz = m.Env.PyDict_SetItem(m, c, EQ, du)
	a = m.M
	ER = aoz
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
	o = adG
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
	aoA = m.Env.PyObject_SetItem(m, c, EQ, du)
	a = m.M
	ER = aoA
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
	aoB = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[181])))
	aoC = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[182])))
	aoD = m.Env.PyDict_SetItem(m, dv, aoB, aoC)
	a = m.M
	if aoD < EU {
		x4 = EU
		goto aY
	}
	EW = 0
	EX = m.G1
	aoE = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[109])))
	aoF = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[49])))
	aoG = m.Env.PyDict_SetItem(m, dv, aoE, aoF)
	a = m.M
	if aoG < EW {
		x4 = EW
		goto aY
	}
	rC = 0
	nB = m.G1
	aoH = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[183])))
	aoI = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[95])))
	aoJ = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[1])))
	aoK = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[184])))
	dw = Fn8381(m, nB+854400, rC, aoH, rC, aoI, aoJ, aoK)
	a = m.M
	if dw == rC {
		x4 = rC
		goto aY
	}
	aoL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dw)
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
	aoM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aoN = m.G9
	aoO = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(aoO)+uint32(_consts[185])))
	if aoM != aoN {
		goto m0
	}
	aoP = m.Env.PyDict_SetItem(m, c, EY, dw)
	a = m.M
	EZ = aoP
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
	aoQ = m.Env.PyObject_SetItem(m, c, EY, dw)
	a = m.M
	EZ = aoQ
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
	aoR = *(*int32)(unsafe.Add(a, uint32(E3)+uint32(_consts[186])))
	aoS = *(*int32)(unsafe.Add(a, uint32(E3)+uint32(_consts[120])))
	aoT = m.Env.PyDict_SetItem(m, cA, aoR, aoS)
	a = m.M
	if !(E2 <= aoT) {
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
	aoU = *(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[109])))
	aoV = *(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[187])))
	aoW = m.Env.PyDict_SetItem(m, cA, aoU, aoV)
	a = m.M
	if aoW < 0 {
		goto d8
	}
	nD = m.G1
	uU = 0
	aoX = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[188])))
	aoY = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[95])))
	aoZ = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[1])))
	ao0 = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[189])))
	dy = Fn8381(m, nD+854416, uU, aoX, uU, aoY, aoZ, ao0)
	a = m.M
	if dy == uU {
		goto d8
	}
	ao1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dy)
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
	ao2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao3 = m.G9
	ao4 = m.G1
	E5 = *(*int32)(unsafe.Add(a, uint32(ao4)+uint32(_consts[190])))
	if ao2 != ao3 {
		goto m3
	}
	ao5 = m.Env.PyDict_SetItem(m, c, E5, dy)
	a = m.M
	E6 = ao5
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
	ao6 = m.Env.PyObject_SetItem(m, c, E5, dy)
	a = m.M
	E6 = ao6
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
	ao7 = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[186])))
	ao8 = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[120])))
	ao9 = m.Env.PyDict_SetItem(m, dz, ao7, ao8)
	a = m.M
	if ao9 < 0 {
		goto a1
	}
	Fa = m.G1
	apa = *(*int32)(unsafe.Add(a, uint32(Fa)+uint32(_consts[109])))
	apb = *(*int32)(unsafe.Add(a, uint32(Fa)+uint32(_consts[187])))
	apc = m.Env.PyDict_SetItem(m, dz, apa, apb)
	a = m.M
	if apc < 0 {
		goto a1
	}
	nG = m.G1
	uW = 0
	apd = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[191])))
	ape = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[95])))
	apf = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[1])))
	apg = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[192])))
	dA = Fn8381(m, nG+854432, uW, apd, uW, ape, apf, apg)
	a = m.M
	if dA == uW {
		goto a1
	}
	aph = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dA)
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
	api = *(*int32)(unsafe.Add(a, uint32(c)+4))
	apj = m.G9
	apk = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(apk)+uint32(_consts[193])))
	if api != apj {
		goto m6
	}
	apl = m.Env.PyDict_SetItem(m, c, Fb, dA)
	a = m.M
	Fc = apl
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
	apm = m.Env.PyObject_SetItem(m, c, Fb, dA)
	a = m.M
	Fc = apm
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
	apn = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[186])))
	apo = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[120])))
	app = m.Env.PyDict_SetItem(m, dC, apn, apo)
	a = m.M
	if app < 0 {
		goto a3
	}
	Fg = m.G1
	apq = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[109])))
	apr = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[187])))
	aps = m.Env.PyDict_SetItem(m, dC, apq, apr)
	a = m.M
	if aps < 0 {
		goto a3
	}
	nI = m.G1
	uY = 0
	apt = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[194])))
	apu = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[95])))
	apv = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[1])))
	apw = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[195])))
	dD = Fn8381(m, nI+854448, uY, apt, uY, apu, apv, apw)
	a = m.M
	if dD == uY {
		goto a3
	}
	apx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dD)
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
	apy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	apz = m.G9
	apA = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(apA)+uint32(_consts[196])))
	if apy != apz {
		goto m9
	}
	apB = m.Env.PyDict_SetItem(m, c, Fh, dD)
	a = m.M
	Fi = apB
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
	apC = m.Env.PyObject_SetItem(m, c, Fh, dD)
	a = m.M
	Fi = apC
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
	apD = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[186])))
	apE = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[120])))
	apF = m.Env.PyDict_SetItem(m, dE, apD, apE)
	a = m.M
	if apF < 0 {
		goto a5
	}
	Fm = m.G1
	apG = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[109])))
	apH = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[187])))
	apI = m.Env.PyDict_SetItem(m, dE, apG, apH)
	a = m.M
	if apI < 0 {
		goto a5
	}
	nL = m.G1
	u0 = 0
	apJ = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[197])))
	apK = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[95])))
	apL = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[1])))
	apM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[198])))
	dF = Fn8381(m, nL+854464, u0, apJ, u0, apK, apL, apM)
	a = m.M
	if dF == u0 {
		goto a5
	}
	apN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dF)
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
	apO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	apP = m.G9
	apQ = m.G1
	Fn = *(*int32)(unsafe.Add(a, uint32(apQ)+uint32(_consts[199])))
	if apO != apP {
		goto nc
	}
	apR = m.Env.PyDict_SetItem(m, c, Fn, dF)
	a = m.M
	Fo = apR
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
	apS = m.Env.PyObject_SetItem(m, c, Fn, dF)
	a = m.M
	Fo = apS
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
	apT = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[186])))
	apU = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[120])))
	apV = m.Env.PyDict_SetItem(m, dH, apT, apU)
	a = m.M
	if apV < 0 {
		goto a7
	}
	Fs = m.G1
	apW = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[109])))
	apX = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[187])))
	apY = m.Env.PyDict_SetItem(m, dH, apW, apX)
	a = m.M
	if apY < 0 {
		goto a7
	}
	nN = m.G1
	u2 = 0
	apZ = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[200])))
	ap0 = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[95])))
	ap1 = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[1])))
	ap2 = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[201])))
	dI = Fn8381(m, nN+854480, u2, apZ, u2, ap0, ap1, ap2)
	a = m.M
	if dI == u2 {
		goto a7
	}
	ap3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dI)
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
	ap4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap5 = m.G9
	ap6 = m.G1
	Ft = *(*int32)(unsafe.Add(a, uint32(ap6)+uint32(_consts[202])))
	if ap4 != ap5 {
		goto nf
	}
	ap7 = m.Env.PyDict_SetItem(m, c, Ft, dI)
	a = m.M
	Fu = ap7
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
	adF = 0
	aeb = adC
	aec = adD
	aed = adF
	aee = adF
	aef = adE
	goto lq
j:
	adC = bJ
	adD = bK
	adE = 0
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
	ap8 = m.Env.PyObject_SetItem(m, c, Ft, dI)
	a = m.M
	Fu = ap8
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
	ap9 = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[109])))
	aqa = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[110])))
	aqb = m.Env.PyDict_SetItem(m, fC, ap9, aqa)
	a = m.M
	if aqb < 0 {
		goto ef
	}
	nQ = m.G1
	u4 = 0
	aqc = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[203])))
	aqd = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[95])))
	aqe = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[1])))
	aqf = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[204])))
	dJ = Fn8381(m, nQ+854496, u4, aqc, u4, aqd, aqe, aqf)
	a = m.M
	if dJ == u4 {
		goto ef
	}
	aqg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dJ)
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
	aqh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aqi = m.G9
	aqj = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(aqj)+uint32(_consts[113])))
	if aqh != aqi {
		goto ni
	}
	aqk = m.Env.PyDict_SetItem(m, c, Fy, dJ)
	a = m.M
	Fz = aqk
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
	aql = m.Env.PyObject_SetItem(m, c, Fy, dJ)
	a = m.M
	Fz = aql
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
	aqm = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[109])))
	aqn = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[110])))
	aqo = m.Env.PyDict_SetItem(m, fD, aqm, aqn)
	a = m.M
	if aqo < 0 {
		goto eh
	}
	nS = m.G1
	u6 = 0
	aqp = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[205])))
	aqq = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[95])))
	aqr = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[1])))
	aqs = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[206])))
	dL = Fn8381(m, nS+854512, u6, aqp, u6, aqq, aqr, aqs)
	a = m.M
	if dL == u6 {
		goto eh
	}
	aqt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dL)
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
	aqu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aqv = m.G9
	aqw = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(aqw)+uint32(_consts[207])))
	if aqu != aqv {
		goto nl
	}
	aqx = m.Env.PyDict_SetItem(m, c, FD, dL)
	a = m.M
	FE = aqx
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
	aqy = m.Env.PyObject_SetItem(m, c, FD, dL)
	a = m.M
	FE = aqy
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
	aqz = m.G1
	aqA = *(*int32)(unsafe.Add(a, uint32(aqz)+uint32(_consts[143])))
	aqB = m.G5
	aqC = m.Env.PyDict_SetItem(m, bL, aqA, aqB)
	a = m.M
	if aqC < 0 {
		goto N
	}
	aqD = m.G1
	aqE = *(*int32)(unsafe.Add(a, uint32(aqD)+uint32(_consts[146])))
	aqF = m.G5
	aqG = m.Env.PyDict_SetItem(m, bL, aqE, aqF)
	a = m.M
	if aqG < 0 {
		goto N
	}
	aqH = m.G1
	aqI = *(*int32)(unsafe.Add(a, uint32(aqH)+uint32(_consts[155])))
	aqJ = m.G5
	aqK = m.Env.PyDict_SetItem(m, bL, aqI, aqJ)
	a = m.M
	if aqK < 0 {
		goto N
	}
	aqL = m.G1
	aqM = *(*int32)(unsafe.Add(a, uint32(aqL)+uint32(_consts[158])))
	aqN = m.G5
	aqO = m.Env.PyDict_SetItem(m, bL, aqM, aqN)
	a = m.M
	if aqO < 0 {
		goto N
	}
	aqP = m.G1
	aqQ = *(*int32)(unsafe.Add(a, uint32(aqP)+uint32(_consts[161])))
	aqR = m.G5
	aqS = m.Env.PyDict_SetItem(m, bL, aqQ, aqR)
	a = m.M
	if aqS < 0 {
		goto N
	}
	aqT = m.G1
	aqU = *(*int32)(unsafe.Add(a, uint32(aqT)+uint32(_consts[168])))
	aqV = m.G5
	aqW = m.Env.PyDict_SetItem(m, bL, aqU, aqV)
	a = m.M
	if aqW < 0 {
		goto N
	}
	aS = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if aS == 0 {
		goto N
	}
	FH = m.G1
	aqX = *(*int32)(unsafe.Add(a, uint32(FH)+uint32(_consts[140])))
	aqY = *(*int32)(unsafe.Add(a, uint32(FH)+uint32(_consts[137])))
	aqZ = m.Env.PyDict_SetItem(m, aS, aqX, aqY)
	a = m.M
	if aqZ < 0 {
		goto z
	}
	FI = m.G1
	aq0 = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[143])))
	aq1 = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[104])))
	aq2 = m.Env.PyDict_SetItem(m, aS, aq0, aq1)
	a = m.M
	if aq2 < 0 {
		goto z
	}
	FJ = m.G1
	aq3 = *(*int32)(unsafe.Add(a, uint32(FJ)+uint32(_consts[146])))
	aq4 = *(*int32)(unsafe.Add(a, uint32(FJ)+uint32(_consts[104])))
	aq5 = m.Env.PyDict_SetItem(m, aS, aq3, aq4)
	a = m.M
	if aq5 < 0 {
		goto z
	}
	FK = m.G1
	aq6 = *(*int32)(unsafe.Add(a, uint32(FK)+uint32(_consts[149])))
	aq7 = *(*int32)(unsafe.Add(a, uint32(FK)+uint32(_consts[137])))
	aq8 = m.Env.PyDict_SetItem(m, aS, aq6, aq7)
	a = m.M
	if aq8 < 0 {
		goto z
	}
	FL = m.G1
	aq9 = *(*int32)(unsafe.Add(a, uint32(FL)+uint32(_consts[155])))
	ara = *(*int32)(unsafe.Add(a, uint32(FL)+uint32(_consts[98])))
	arb = m.Env.PyDict_SetItem(m, aS, aq9, ara)
	a = m.M
	if arb < 0 {
		goto z
	}
	FM = m.G1
	arc = *(*int32)(unsafe.Add(a, uint32(FM)+uint32(_consts[158])))
	ard = *(*int32)(unsafe.Add(a, uint32(FM)+uint32(_consts[104])))
	are = m.Env.PyDict_SetItem(m, aS, arc, ard)
	a = m.M
	if are < 0 {
		goto z
	}
	FN = m.G1
	arf = *(*int32)(unsafe.Add(a, uint32(FN)+uint32(_consts[161])))
	arg = *(*int32)(unsafe.Add(a, uint32(FN)+uint32(_consts[104])))
	arh = m.Env.PyDict_SetItem(m, aS, arf, arg)
	a = m.M
	if arh < 0 {
		goto z
	}
	FO = m.G1
	ari = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[168])))
	arj = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[104])))
	ark = m.Env.PyDict_SetItem(m, aS, ari, arj)
	a = m.M
	if ark < 0 {
		goto z
	}
	FP = m.G1
	arl = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[109])))
	arm = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[49])))
	arn = m.Env.PyDict_SetItem(m, aS, arl, arm)
	a = m.M
	if arn < 0 {
		goto z
	}
	nW = m.G1
	aro = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[208])))
	FQ = 0
	arp = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[95])))
	arq = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[1])))
	arr = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[209])))
	dM = Fn8381(m, nW+854528, 2, aro, FQ, arp, arq, arr)
	a = m.M
	if dM == FQ {
		goto z
	}
	ars = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dM)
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
	hr = Fn8384(m, dM)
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
	art = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aru = m.G9
	arv = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(arv)+uint32(_consts[210])))
	if art != aru {
		goto nq
	}
	arw = m.Env.PyDict_SetItem(m, c, FZ, hr)
	a = m.M
	F0 = arw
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
	ad4 = c
	ad5 = ty
	ad6 = tz
	ad7 = x3
	ad8 = x3
	ad9 = x3
	goto cH
nq:
	arx = m.Env.PyObject_SetItem(m, c, FZ, hr)
	a = m.M
	F0 = arx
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
	ary = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[131])))
	arz = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[120])))
	arA = m.Env.PyDict_SetItem(m, cB, ary, arz)
	a = m.M
	if arA < 0 {
		goto ac
	}
	F4 = m.G1
	arB = *(*int32)(unsafe.Add(a, uint32(F4)+uint32(_consts[211])))
	arC = *(*int32)(unsafe.Add(a, uint32(F4)+uint32(_consts[212])))
	arD = m.Env.PyDict_SetItem(m, cB, arB, arC)
	a = m.M
	if arD < 0 {
		goto ac
	}
	F5 = m.G1
	arE = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[109])))
	arF = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[213])))
	arG = m.Env.PyDict_SetItem(m, cB, arE, arF)
	a = m.M
	if arG < 0 {
		goto ac
	}
	nX = m.G1
	arH = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[214])))
	F6 = 0
	arI = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[95])))
	arJ = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[1])))
	arK = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[215])))
	fE = Fn8381(m, nX+854544, 2, arH, F6, arI, arJ, arK)
	a = m.M
	if fE == F6 {
		goto ac
	}
	arL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fE)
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
	hs = Fn8384(m, fE)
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
	arM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	arN = m.G9
	arO = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(arO)+uint32(_consts[216])))
	if arM != arN {
		goto nt
	}
	arP = m.Env.PyDict_SetItem(m, c, F9, hs)
	a = m.M
	Ga = arP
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
	arQ = m.Env.PyObject_SetItem(m, c, F9, hs)
	a = m.M
	Ga = arQ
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
	arR = *(*int32)(unsafe.Add(a, uint32(Gd)+uint32(_consts[119])))
	arS = *(*int32)(unsafe.Add(a, uint32(Gd)+uint32(_consts[217])))
	arT = m.Env.PyDict_SetItem(m, cC, arR, arS)
	a = m.M
	if arT < 0 {
		goto ad
	}
	Ge = m.G1
	arU = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[121])))
	arV = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[60])))
	arW = m.Env.PyDict_SetItem(m, cC, arU, arV)
	a = m.M
	if arW < 0 {
		goto ad
	}
	Gf = m.G1
	arX = *(*int32)(unsafe.Add(a, uint32(Gf)+uint32(_consts[109])))
	arY = *(*int32)(unsafe.Add(a, uint32(Gf)+uint32(_consts[122])))
	arZ = m.Env.PyDict_SetItem(m, cC, arX, arY)
	a = m.M
	if arZ < 0 {
		goto ad
	}
	nZ = m.G1
	ar0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[218])))
	Gg = 0
	ar1 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[95])))
	ar2 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[1])))
	ar3 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[219])))
	fF = Fn8381(m, nZ+854560, 2, ar0, Gg, ar1, ar2, ar3)
	a = m.M
	if fF == Gg {
		goto ad
	}
	ar4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fF)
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
	ht = Fn8384(m, fF)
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
	ar5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar6 = m.G9
	ar7 = m.G1
	Gj = *(*int32)(unsafe.Add(a, uint32(ar7)+uint32(_consts[125])))
	if ar5 != ar6 {
		goto nw
	}
	ar8 = m.Env.PyDict_SetItem(m, c, Gj, ht)
	a = m.M
	Gk = ar8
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
	ar9 = m.Env.PyObject_SetItem(m, c, Gj, ht)
	a = m.M
	Gk = ar9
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
	asa = *(*int32)(unsafe.Add(a, uint32(Gn)+uint32(_consts[41])))
	asb = *(*int32)(unsafe.Add(a, uint32(Gn)+uint32(_consts[122])))
	asc = m.Env.PyDict_SetItem(m, cn, asa, asb)
	a = m.M
	if !(0 <= asc) {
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
	asd = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[121])))
	ase = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[220])))
	asf = m.Env.PyDict_SetItem(m, cn, asd, ase)
	a = m.M
	if asf < 0 {
		goto bd
	}
	Gp = m.G1
	asg = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[109])))
	ash = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[63])))
	asi = m.Env.PyDict_SetItem(m, cn, asg, ash)
	a = m.M
	if asi < 0 {
		goto bd
	}
	n2 = m.G1
	asj = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[221])))
	Gq = 0
	ask = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[95])))
	asl = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[1])))
	asm = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[222])))
	fG = Fn8381(m, n2+854576, 2, asj, Gq, ask, asl, asm)
	a = m.M
	if fG == Gq {
		goto bd
	}
	asn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fG)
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
	hu = Fn8384(m, fG)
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
	aso = *(*int32)(unsafe.Add(a, uint32(c)+4))
	asp = m.G9
	asq = m.G1
	Gt = *(*int32)(unsafe.Add(a, uint32(asq)+uint32(_consts[223])))
	if aso != asp {
		goto nz
	}
	asr = m.Env.PyDict_SetItem(m, c, Gt, hu)
	a = m.M
	Gu = asr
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
	ass = m.Env.PyObject_SetItem(m, c, Gt, hu)
	a = m.M
	Gu = ass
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
	ast = m.G1
	asu = *(*int32)(unsafe.Add(a, uint32(ast)+uint32(_consts[40])))
	dS = Fn8378(m, asu)
	a = m.M
	if dS == 0 {
		cq = c
		cr = hv
		goto u
	}
	asv = m.G1
	asw = *(*int32)(unsafe.Add(a, uint32(asv)+uint32(_consts[41])))
	fH = Fn8378(m, asw)
	a = m.M
	if fH != 0 {
		goto nC
	}
	MY = c
	MZ = hv
	M0 = dS
	M1 = 0
nD:
	rW = 0
	L = MY
	N = MZ
	O = M0
	P = M1
	Q = rW
	R = rW
	S = rW
	T = rW
	goto d
et:
	adB = 0
	L = adv
	N = adw
	O = adB
	P = adx
	Q = ady
	R = adz
	S = adA
	T = adB
	goto d
S:
	x2 = 0
	adv = qj
	adw = qk
	adx = ql
	ady = x2
	adz = x2
	adA = x2
	goto et
u:
	qj = cq
	qk = cr
	ql = 0
	goto S
eu:
	adu = 0
	L = c
	N = hv
	O = dS
	P = ads
	Q = adt
	R = adu
	S = fI
	T = adu
	goto d
ev:
	adr = 0
	ads = adr
	adt = adr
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
	aeg = xY
	aeh = xZ
	aei = x1
	aej = x1
	aek = x1
	ael = x0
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
	z = adm
	A = bM
	B = adn
	C = hI
	D = ado
	E = adp
	F = adq
	G = 0
	goto c
I:
	tx = 0
	adm = 485
	adn = tx
	ado = tx
	adp = tx
	adq = tx
	goto eI
v:
	xX = 0
	adm = 485
	adn = xX
	ado = xX
	adp = xX
	adq = aH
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
	l = adi
	n = bN
	o = qe
	p = qe
	q = qe
	r = hK
	s = qe
	t = adj
	u = adk
	v = adl
	w = qe
	goto b
J:
	xW = 0
	adi = 500
	adj = xW
	adk = xW
	adl = xW
	goto eJ
w:
	adh = 0
	adi = 500
	adj = adh
	adk = adh
	adl = aI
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
	adg = 0
	xQ = d
	xR = tv
	xS = tw
	xT = adg
	xU = adg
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
	adf = 0
	L = d
	N = hQ
	O = adf
	P = eo
	Q = add
	R = ade
	S = adf
	T = f2
	goto d
eL:
	adc = 0
	add = adc
	ade = adc
	goto eK
eM:
	f = b
	g = 1
	h = 606
	goto a
eN:
	adb = 0
	qA = b
	qB = e
	qC = 606
	qD = ac5
	qE = ep
	qF = ac6
	qG = ac7
	qH = ac8
	qI = ac9
	qJ = ada
	qK = hU
	qL = adb
	qM = adb
	goto cv
eO:
	qc = 0
	ac5 = qc
	ac6 = qc
	ac7 = qc
	ac8 = qc
	ac9 = ac4
	ada = qc
	goto eN
eP:
	l5 = 0
	i = ac3
	j = b
	k = e
	l = acY
	n = l5
	o = l5
	p = l5
	q = l5
	r = acZ
	s = l5
	t = ac0
	u = ac1
	v = ac2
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
	xQ = acT
	xR = acU
	xS = acV
	xT = acX
	xU = acW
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
	bE = acO
	bF = acP
	bG = acQ
	bH = acS
	bI = acR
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
	tn = acJ
	to = acK
	tp = acL
	tq = 0
	tr = acM
	ts = acN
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
	ti = acG
	tj = acH
	tk = 0
	tl = acI
	goto aj
eU:
	bE = acC
	bF = acD
	bG = acE
	bH = 0
	bI = acF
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
	acB = 0
	xA = acw
	xB = acx
	xC = acB
	xD = acy
	xE = acz
	xF = acB
	xG = acA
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
	acY = s6
	acZ = p3
	ac0 = xz
	ac1 = xz
	ac2 = xz
	ac3 = p3
	goto eP
eW:
	acv = 0
	y = aco
	z = acp
	A = acq
	B = acr
	C = acs
	D = act
	E = acv
	F = acv
	G = acu
	goto c
l:
	aco = by
	acp = bz
	acq = bA
	acr = bB
	acs = bC
	act = 0
	acu = bD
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
	ml = ach
	mm = aci
	mn = acj
	mo = ack
	mp = acl
	mq = xy
	mr = xy
	ms = acm
	mt = xy
	mu = acn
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
	acg = 0
	xq = acb
	xr = acc
	xs = acg
	xt = acd
	xu = ace
	xv = acg
	xw = acf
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
	aca = 0
	xj = s1
	xk = s2
	xl = s3
	xm = s4
	xn = aca
	xo = aca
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
	L = ab5
	N = ab6
	O = ab7
	P = ab8
	Q = ab9
	R = xh
	S = xh
	T = xh
	goto d
Q:
	ab5 = lW
	ab6 = lX
	ab7 = lY
	ab8 = lZ
	ab9 = 0
	goto e0
e1:
	pZ = 0
	fb = ab0
	fc = ab1
	fd = ab2
	fe = ab3
	ff = pZ
	fg = ab4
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
	abZ = 0
	w9 = abU
	xa = abV
	xb = abZ
	xc = abW
	xd = abX
	xe = abY
	xf = abZ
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
	y = abP
	z = abQ
	A = s0
	B = abR
	C = abS
	D = s0
	E = s0
	F = s0
	G = abT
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
	abO = 0
	an = b
	ao = e
	ap = U
	aq = V
	ar = W
	as = abO
	at = abO
	au = X
	av = Y
	aw = Z
	goto h
nE:
	aCG = m.G1
	aRT = *(*int64)(unsafe.Add(a, uint32(aCG)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aRT
	lh = Fn8379(m, b+48, 2)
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
	asx = m.G1
	Gx = *(*int32)(unsafe.Add(a, uint32(asx)+uint32(_consts[225])))
	asy = *(*int32)(unsafe.Add(a, uint32(fH)+4))
	Gy = *(*int32)(unsafe.Add(a, uint32(asy)+72))
	if Gy == 0 {
		goto nG
	}
	asz = m.T0[Gy].(func(*base.Module, int32, int32) int32)(m, fH, Gx)
	a = m.M
	fI = asz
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
	asA = m.Env.PyObject_GetAttr(m, fH, Gx)
	a = m.M
	fI = asA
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
	asB = m.G1
	asC = *(*int32)(unsafe.Add(a, uint32(asB)+uint32(_consts[41])))
	fJ = Fn8378(m, asC)
	a = m.M
	if fJ == 0 {
		goto ev
	}
	asD = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(asD)+uint32(_consts[226])))
	asE = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	GC = *(*int32)(unsafe.Add(a, uint32(asE)+72))
	if GC == 0 {
		goto nJ
	}
	asF = m.T0[GC].(func(*base.Module, int32, int32) int32)(m, fJ, GB)
	a = m.M
	kR = asF
nK:
	if kR != 0 {
		goto nL
	}
	ads = 0
	adt = fJ
	goto eu
nJ:
	asG = m.Env.PyObject_GetAttr(m, fJ, GB)
	a = m.M
	kR = asG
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
	kS = Fn8382(m, kR, b+52, -2147483648)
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
	asH = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(asH)+uint32(_consts[227])))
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
	hx = Fn8382(m, dS, b+52, -2147483647)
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
	asI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	asJ = m.G9
	asK = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(asK)+uint32(_consts[228])))
	if asI != asJ {
		goto nP
	}
	asL = m.Env.PyDict_SetItem(m, c, GX, hx)
	a = m.M
	GY = asL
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
	asM = m.Env.PyObject_SetItem(m, c, GX, hx)
	a = m.M
	GY = asM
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
	asN = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[4])))
	asO = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[127])))
	asP = m.G8
	hy = Fn8383(m, asP, asO, asN, c)
	a = m.M
	if hy == 0 {
		adC = c
		adD = 158
		adE = 0
		goto ed
	}
	asQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hy)
	a = m.M
	Ha = m.G1
	asR = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[1])))
	asS = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[127])))
	asT = m.Env.PyDict_SetItem(m, asR, asS, hy)
	a = m.M
	if !(0 <= asT) {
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
	Hb = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < Hb {
		goto ff
	}
	Hc = Hb + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = Hc
	if Hc != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
ff:
	Hd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Hd {
		goto fg
	}
	He = Hd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = He
	if He != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
fg:
	Hf = 0
	u7 = m.G1
	asU = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[4])))
	Hg = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[229])))
	asV = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[95])))
	d = Fn8380(m, Hf, asU, Hg, Hg, asV, Hf)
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
	Hh = m.G1
	asW = *(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[128])))
	asX = *(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[129])))
	asY = m.Env.PyDict_SetItem(m, dV, asW, asX)
	a = m.M
	if asY < 0 {
		goto bf
	}
	Hi = m.G1
	asZ = *(*int32)(unsafe.Add(a, uint32(Hi)+uint32(_consts[130])))
	as0 = *(*int32)(unsafe.Add(a, uint32(Hi)+uint32(_consts[46])))
	as1 = m.Env.PyDict_SetItem(m, dV, asZ, as0)
	a = m.M
	if as1 < 0 {
		goto bf
	}
	as2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as3 = m.G9
	as4 = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(as4)+uint32(_consts[108])))
	if as2 != as3 {
		goto nT
	}
	as5 = m.Env.PyDict_SetItem(m, d, Hj, dV)
	a = m.M
	Hk = as5
nU:
	if Hk < 0 {
		goto bf
	}
	Hl = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < Hl {
		goto fh
	}
	Hm = Hl + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = Hm
	if Hm != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
fh:
	u8 = 389
	as7 = m.G1
	as8 = *(*int32)(unsafe.Add(a, uint32(as7)+uint32(_consts[73])))
	n5 = Fn8378(m, as8)
	a = m.M
	if n5 == 0 {
		cq = d
		cr = u8
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	hz = Fn8382(m, n5, b+52, -2147483648)
	a = m.M
	Hn = *(*int32)(unsafe.Add(a, uint32(n5)))
	if 1073741823 < Hn {
		goto fi
	}
	Ho = Hn + -1
	*(*int32)(unsafe.Add(a, uint32(n5))) = Ho
	if Ho != 0 {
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
	as9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ata = m.G9
	atb = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(atb)+uint32(_consts[128])))
	if as9 != ata {
		goto nV
	}
	atc = m.Env.PyDict_SetItem(m, d, Hp, hz)
	a = m.M
	Hq = atc
nW:
	if 0 <= Hq {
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
	as6 = m.Env.PyObject_SetItem(m, d, Hj, dV)
	a = m.M
	Hk = as6
	goto nU
nV:
	atd = m.Env.PyObject_SetItem(m, d, Hp, hz)
	a = m.M
	Hq = atd
	goto nW
nX:
	Hr = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < Hr {
		goto fj
	}
	Hs = Hr + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = Hs
	if Hs != 0 {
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
	Ht = m.G1
	ate = *(*int32)(unsafe.Add(a, uint32(Ht)+uint32(_consts[131])))
	atf = *(*int32)(unsafe.Add(a, uint32(Ht)+uint32(_consts[230])))
	atg = m.Env.PyDict_SetItem(m, dX, ate, atf)
	a = m.M
	if atg < 0 {
		goto bg
	}
	Hu = m.G1
	ath = *(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[109])))
	ati = *(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[133])))
	atj = m.Env.PyDict_SetItem(m, dX, ath, ati)
	a = m.M
	if atj < 0 {
		goto bg
	}
	n6 = m.G1
	va = 0
	atk = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[231])))
	atl = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[95])))
	atm = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[1])))
	atn = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[232])))
	dY = Fn8381(m, n6+854592, va, atk, va, atl, atm, atn)
	a = m.M
	if dY == va {
		goto bg
	}
	ato = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dY)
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
	atp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	atq = m.G9
	atr = m.G1
	Hv = *(*int32)(unsafe.Add(a, uint32(atr)+uint32(_consts[136])))
	if atp != atq {
		goto nY
	}
	ats = m.Env.PyDict_SetItem(m, d, Hv, dY)
	a = m.M
	Hw = ats
nZ:
	if 0 <= Hw {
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
	att = m.Env.PyObject_SetItem(m, d, Hv, dY)
	a = m.M
	Hw = att
	goto nZ
n0:
	Hx = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < Hx {
		goto fk
	}
	Hy = Hx + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = Hy
	if Hy != 0 {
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
	Hz = m.G1
	atu = *(*int32)(unsafe.Add(a, uint32(Hz)+uint32(_consts[109])))
	atv = *(*int32)(unsafe.Add(a, uint32(Hz)+uint32(_consts[137])))
	atw = m.Env.PyDict_SetItem(m, fK, atu, atv)
	a = m.M
	if atw < 0 {
		goto ew
	}
	n8 = m.G1
	vb = 0
	atx = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[233])))
	aty = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[95])))
	atz = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[1])))
	atA = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[234])))
	hA = Fn8381(m, n8+854608, vb, atx, vb, aty, atz, atA)
	a = m.M
	if hA == vb {
		goto ew
	}
	atB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hA)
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
	atC = m.G1
	atD = *(*int32)(unsafe.Add(a, uint32(atC)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hA
	hB = Fn8382(m, atD, b+52, -2147483647)
	a = m.M
	HA = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < HA {
		goto fl
	}
	HB = HA + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = HB
	if HB != 0 {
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
	atE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	atF = m.G9
	atG = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(atG)+uint32(_consts[140])))
	if atE != atF {
		goto n1
	}
	atH = m.Env.PyDict_SetItem(m, d, HC, hB)
	a = m.M
	HD = atH
n2:
	if 0 <= HD {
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
	atI = m.Env.PyObject_SetItem(m, d, HC, hB)
	a = m.M
	HD = atI
	goto n2
n3:
	HE = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < HE {
		goto fm
	}
	HF = HE + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = HF
	if HF != 0 {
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
	HG = m.G1
	atJ = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[109])))
	atK = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[104])))
	atL = m.Env.PyDict_SetItem(m, fL, atJ, atK)
	a = m.M
	if atL < 0 {
		goto ex
	}
	oa = m.G1
	vc = 0
	atM = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[235])))
	atN = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[95])))
	atO = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[1])))
	atP = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[236])))
	hC = Fn8381(m, oa+854624, vc, atM, vc, atN, atO, atP)
	a = m.M
	if hC == vc {
		goto ex
	}
	atQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hC)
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
	atR = m.G1
	atS = *(*int32)(unsafe.Add(a, uint32(atR)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hC
	hD = Fn8382(m, atS, b+52, -2147483647)
	a = m.M
	HH = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < HH {
		goto fn
	}
	HI = HH + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = HI
	if HI != 0 {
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
	atT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	atU = m.G9
	atV = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(atV)+uint32(_consts[158])))
	if atT != atU {
		goto n4
	}
	atW = m.Env.PyDict_SetItem(m, d, HJ, hD)
	a = m.M
	HK = atW
n5:
	if 0 <= HK {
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
	atX = m.Env.PyObject_SetItem(m, d, HJ, hD)
	a = m.M
	HK = atX
	goto n5
n6:
	HL = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < HL {
		goto fo
	}
	HM = HL + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = HM
	if HM != 0 {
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
	HN = m.G1
	atY = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[109])))
	atZ = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[104])))
	at0 = m.Env.PyDict_SetItem(m, fM, atY, atZ)
	a = m.M
	if at0 < 0 {
		goto ey
	}
	oc = m.G1
	vd = 0
	at1 = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[237])))
	at2 = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[95])))
	at3 = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[1])))
	at4 = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[238])))
	hE = Fn8381(m, oc+854640, vd, at1, vd, at2, at3, at4)
	a = m.M
	if hE == vd {
		goto ey
	}
	at5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hE)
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
	at6 = m.G1
	at7 = *(*int32)(unsafe.Add(a, uint32(at6)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hE
	hF = Fn8382(m, at7, b+52, -2147483647)
	a = m.M
	HO = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < HO {
		goto fp
	}
	HP = HO + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = HP
	if HP != 0 {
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
	at8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at9 = m.G9
	aua = m.G1
	HQ = *(*int32)(unsafe.Add(a, uint32(aua)+uint32(_consts[161])))
	if at8 != at9 {
		goto n7
	}
	aub = m.Env.PyDict_SetItem(m, d, HQ, hF)
	a = m.M
	HR = aub
n8:
	if 0 <= HR {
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
	auc = m.Env.PyObject_SetItem(m, d, HQ, hF)
	a = m.M
	HR = auc
	goto n8
n9:
	HS = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < HS {
		goto fq
	}
	HT = HS + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = HT
	if HT != 0 {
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
	HU = m.G1
	aud = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[109])))
	aue = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[162])))
	auf = m.Env.PyDict_SetItem(m, fN, aud, aue)
	a = m.M
	if auf < 0 {
		goto ez
	}
	oe = m.G1
	vf = 0
	aug = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[239])))
	auh = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[95])))
	aui = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[1])))
	auj = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[240])))
	dZ = Fn8381(m, oe+854656, vf, aug, vf, auh, aui, auj)
	a = m.M
	if dZ == vf {
		goto ez
	}
	auk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dZ)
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
	aul = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aum = m.G9
	aun = m.G1
	HV = *(*int32)(unsafe.Add(a, uint32(aun)+uint32(_consts[165])))
	if aul != aum {
		goto oa
	}
	auo = m.Env.PyDict_SetItem(m, d, HV, dZ)
	a = m.M
	HW = auo
ob:
	if 0 <= HW {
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
	aup = m.Env.PyObject_SetItem(m, d, HV, dZ)
	a = m.M
	HW = aup
	goto ob
oc:
	HX = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < HX {
		goto fr
	}
	HY = HX + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = HY
	if HY != 0 {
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
	HZ = m.G1
	auq = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[109])))
	aur = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[104])))
	aus = m.Env.PyDict_SetItem(m, fO, auq, aur)
	a = m.M
	if aus < 0 {
		goto eA
	}
	og = m.G1
	vg = 0
	aut = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[241])))
	auu = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[95])))
	auv = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[1])))
	auw = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[242])))
	hG = Fn8381(m, og+854672, vg, aut, vg, auu, auv, auw)
	a = m.M
	if hG == vg {
		goto eA
	}
	aux = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hG)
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
	auy = m.G1
	auz = *(*int32)(unsafe.Add(a, uint32(auy)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hG
	hH = Fn8382(m, auz, b+52, -2147483647)
	a = m.M
	H0 = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < H0 {
		goto fs
	}
	H1 = H0 + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = H1
	if H1 != 0 {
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
	auA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	auB = m.G9
	auC = m.G1
	H2 = *(*int32)(unsafe.Add(a, uint32(auC)+uint32(_consts[168])))
	if auA != auB {
		goto od
	}
	auD = m.Env.PyDict_SetItem(m, d, H2, hH)
	a = m.M
	H3 = auD
oe:
	if 0 <= H3 {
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
	auE = m.Env.PyObject_SetItem(m, d, H2, hH)
	a = m.M
	H3 = auE
	goto oe
of:
	H4 = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < H4 {
		goto ft
	}
	H5 = H4 + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = H5
	if H5 != 0 {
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
	H6 = m.G1
	auF = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[109])))
	auG = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[243])))
	auH = m.Env.PyDict_SetItem(m, fP, auF, auG)
	a = m.M
	if auH < 0 {
		goto eB
	}
	oi = m.G1
	vi = 0
	auI = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[244])))
	auJ = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[95])))
	auK = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[1])))
	auL = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[245])))
	d2 = Fn8381(m, oi+854688, vi, auI, vi, auJ, auK, auL)
	a = m.M
	if d2 == vi {
		goto eB
	}
	auM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d2)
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
	auN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	auO = m.G9
	auP = m.G1
	H7 = *(*int32)(unsafe.Add(a, uint32(auP)+uint32(_consts[246])))
	if auN != auO {
		goto og
	}
	auQ = m.Env.PyDict_SetItem(m, d, H7, d2)
	a = m.M
	H8 = auQ
oh:
	if 0 <= H8 {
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
	auR = m.Env.PyObject_SetItem(m, d, H7, d2)
	a = m.M
	H8 = auR
	goto oh
oi:
	H9 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < H9 {
		goto fu
	}
	Ia = H9 + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = Ia
	if Ia != 0 {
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
	Ib = m.G1
	auS = *(*int32)(unsafe.Add(a, uint32(Ib)+uint32(_consts[109])))
	auT = *(*int32)(unsafe.Add(a, uint32(Ib)+uint32(_consts[137])))
	auU = m.Env.PyDict_SetItem(m, fQ, auS, auT)
	a = m.M
	if auU < 0 {
		goto eC
	}
	ok = m.G1
	vk = 0
	auV = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[247])))
	auW = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[95])))
	auX = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[1])))
	auY = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[248])))
	d4 = Fn8381(m, ok+854704, vk, auV, vk, auW, auX, auY)
	a = m.M
	if d4 == vk {
		goto eC
	}
	auZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d4)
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
	au0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au1 = m.G9
	au2 = m.G1
	Ic = *(*int32)(unsafe.Add(a, uint32(au2)+uint32(_consts[174])))
	if au0 != au1 {
		goto oj
	}
	au3 = m.Env.PyDict_SetItem(m, d, Ic, d4)
	a = m.M
	Id = au3
ok:
	if 0 <= Id {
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
	au4 = m.Env.PyObject_SetItem(m, d, Ic, d4)
	a = m.M
	Id = au4
	goto ok
ol:
	Ie = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < Ie {
		goto fv
	}
	If = Ie + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = If
	if If != 0 {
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
	Ig = m.G1
	au5 = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[109])))
	au6 = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[137])))
	au7 = m.Env.PyDict_SetItem(m, fR, au5, au6)
	a = m.M
	if au7 < 0 {
		goto eD
	}
	om = m.G1
	vm = 0
	au8 = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[249])))
	au9 = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[95])))
	ava = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[1])))
	avb = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[250])))
	d6 = Fn8381(m, om+854720, vm, au8, vm, au9, ava, avb)
	a = m.M
	if d6 == vm {
		goto eD
	}
	avc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d6)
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
	avd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ave = m.G9
	avf = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(avf)+uint32(_consts[171])))
	if avd != ave {
		goto om
	}
	avg = m.Env.PyDict_SetItem(m, d, Ih, d6)
	a = m.M
	Ii = avg
on:
	if 0 <= Ii {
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
	avh = m.Env.PyObject_SetItem(m, d, Ih, d6)
	a = m.M
	Ii = avh
	goto on
oo:
	Ij = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < Ij {
		goto fw
	}
	Ik = Ij + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = Ik
	if Ik != 0 {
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
	Il = m.G1
	avi = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[109])))
	avj = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[137])))
	avk = m.Env.PyDict_SetItem(m, fS, avi, avj)
	a = m.M
	if avk < 0 {
		goto eE
	}
	oo = m.G1
	vo = 0
	avl = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[251])))
	avm = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[95])))
	avn = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[1])))
	avo = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[252])))
	d8 = Fn8381(m, oo+854736, vo, avl, vo, avm, avn, avo)
	a = m.M
	if d8 == vo {
		goto eE
	}
	avp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d8)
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
	avq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	avr = m.G9
	avs = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(avs)+uint32(_consts[177])))
	if avq != avr {
		goto op
	}
	avt = m.Env.PyDict_SetItem(m, d, Im, d8)
	a = m.M
	In = avt
oq:
	if 0 <= In {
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
	avu = m.Env.PyObject_SetItem(m, d, Im, d8)
	a = m.M
	In = avu
	goto oq
or:
	Io = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < Io {
		goto fx
	}
	Ip = Io + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = Ip
	if Ip != 0 {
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
	Iq = m.G1
	avv = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[109])))
	avw = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[137])))
	avx = m.Env.PyDict_SetItem(m, fT, avv, avw)
	a = m.M
	if avx < 0 {
		goto eF
	}
	oq = m.G1
	vq = 0
	avy = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[253])))
	avz = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[95])))
	avA = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[1])))
	avB = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[254])))
	ea = Fn8381(m, oq+854752, vq, avy, vq, avz, avA, avB)
	a = m.M
	if ea == vq {
		goto eF
	}
	avC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ea)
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
	avD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	avE = m.G9
	avF = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(avF)+uint32(_consts[180])))
	if avD != avE {
		goto os
	}
	avG = m.Env.PyDict_SetItem(m, d, Ir, ea)
	a = m.M
	Is = avG
ot:
	if 0 <= Is {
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
	avH = m.Env.PyObject_SetItem(m, d, Ir, ea)
	a = m.M
	Is = avH
	goto ot
ou:
	It = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < It {
		goto fy
	}
	Iu = It + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = Iu
	if Iu != 0 {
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
	Iv = m.G1
	avI = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[181])))
	avJ = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[182])))
	avK = m.Env.PyDict_SetItem(m, ec, avI, avJ)
	a = m.M
	if avK < 0 {
		goto bi
	}
	Iw = m.G1
	avL = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[109])))
	avM = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[49])))
	avN = m.Env.PyDict_SetItem(m, ec, avL, avM)
	a = m.M
	if avN < 0 {
		goto bi
	}
	os = m.G1
	vs = 0
	avO = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[255])))
	avP = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[95])))
	avQ = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[1])))
	avR = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[256])))
	ed = Fn8381(m, os+854768, vs, avO, vs, avP, avQ, avR)
	a = m.M
	if ed == vs {
		goto bi
	}
	avS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ed)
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
	avT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	avU = m.G9
	avV = m.G1
	Ix = *(*int32)(unsafe.Add(a, uint32(avV)+uint32(_consts[185])))
	if avT != avU {
		goto ov
	}
	avW = m.Env.PyDict_SetItem(m, d, Ix, ed)
	a = m.M
	Iy = avW
ow:
	if 0 <= Iy {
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
	avX = m.Env.PyObject_SetItem(m, d, Ix, ed)
	a = m.M
	Iy = avX
	goto ow
ox:
	Iz = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < Iz {
		goto fz
	}
	IA = Iz + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = IA
	if IA != 0 {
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
	IB = m.G1
	avY = *(*int32)(unsafe.Add(a, uint32(IB)+uint32(_consts[186])))
	avZ = *(*int32)(unsafe.Add(a, uint32(IB)+uint32(_consts[120])))
	av0 = m.Env.PyDict_SetItem(m, ef, avY, avZ)
	a = m.M
	if av0 < 0 {
		goto bj
	}
	IC = m.G1
	av1 = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[109])))
	av2 = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[187])))
	av3 = m.Env.PyDict_SetItem(m, ef, av1, av2)
	a = m.M
	if av3 < 0 {
		goto bj
	}
	ou = m.G1
	vu = 0
	av4 = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[257])))
	av5 = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[95])))
	av6 = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[1])))
	av7 = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[258])))
	eg = Fn8381(m, ou+854784, vu, av4, vu, av5, av6, av7)
	a = m.M
	if eg == vu {
		goto bj
	}
	av8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eg)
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
	av9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	awa = m.G9
	awb = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(awb)+uint32(_consts[190])))
	if av9 != awa {
		goto oy
	}
	awc = m.Env.PyDict_SetItem(m, d, ID, eg)
	a = m.M
	IE = awc
oz:
	if 0 <= IE {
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
	awd = m.Env.PyObject_SetItem(m, d, ID, eg)
	a = m.M
	IE = awd
	goto oz
oA:
	IF = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < IF {
		goto fA
	}
	IG = IF + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = IG
	if IG != 0 {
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
	IH = m.G1
	awe = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[109])))
	awf = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[110])))
	awg = m.Env.PyDict_SetItem(m, fU, awe, awf)
	a = m.M
	if awg < 0 {
		goto eG
	}
	ow = m.G1
	vw = 0
	awh = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[259])))
	awi = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[95])))
	awj = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[1])))
	awk = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[260])))
	ei = Fn8381(m, ow+854800, vw, awh, vw, awi, awj, awk)
	a = m.M
	if ei == vw {
		goto eG
	}
	awl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ei)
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
	awm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	awn = m.G9
	awo = m.G1
	II = *(*int32)(unsafe.Add(a, uint32(awo)+uint32(_consts[113])))
	if awm != awn {
		goto oB
	}
	awp = m.Env.PyDict_SetItem(m, d, II, ei)
	a = m.M
	IJ = awp
oC:
	if 0 <= IJ {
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
	awq = m.Env.PyObject_SetItem(m, d, II, ei)
	a = m.M
	IJ = awq
	goto oC
oD:
	IK = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < IK {
		goto fB
	}
	IL = IK + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = IL
	if IL != 0 {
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
	IM = m.G1
	awr = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[109])))
	aws = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[110])))
	awt = m.Env.PyDict_SetItem(m, fV, awr, aws)
	a = m.M
	if awt < 0 {
		goto eH
	}
	oy = m.G1
	vy = 0
	awu = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[261])))
	awv = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[95])))
	aww = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[1])))
	awx = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[262])))
	ek = Fn8381(m, oy+854816, vy, awu, vy, awv, aww, awx)
	a = m.M
	if ek == vy {
		goto eH
	}
	awy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ek)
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
	awz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	awA = m.G9
	awB = m.G1
	IN = *(*int32)(unsafe.Add(a, uint32(awB)+uint32(_consts[207])))
	if awz != awA {
		goto oE
	}
	awC = m.Env.PyDict_SetItem(m, d, IN, ek)
	a = m.M
	IO = awC
oF:
	if 0 <= IO {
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
	awD = m.Env.PyObject_SetItem(m, d, IN, ek)
	a = m.M
	IO = awD
	goto oF
oG:
	IP = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < IP {
		goto fC
	}
	IQ = IP + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = IQ
	if IQ != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
fC:
	IR = 486
	awE = m.G1
	awF = *(*int32)(unsafe.Add(a, uint32(awE)+uint32(_consts[36])))
	hI = Fn8378(m, awF)
	a = m.M
	if hI == 0 {
		cq = d
		cr = IR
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
	awG = m.G1
	awH = *(*int32)(unsafe.Add(a, uint32(awG)+uint32(_consts[143])))
	awI = m.G5
	awJ = m.Env.PyDict_SetItem(m, bM, awH, awI)
	a = m.M
	if awJ < 0 {
		goto I
	}
	awK = m.G1
	awL = *(*int32)(unsafe.Add(a, uint32(awK)+uint32(_consts[146])))
	awM = m.G5
	awN = m.Env.PyDict_SetItem(m, bM, awL, awM)
	a = m.M
	if awN < 0 {
		goto I
	}
	awO = m.G1
	awP = *(*int32)(unsafe.Add(a, uint32(awO)+uint32(_consts[149])))
	awQ = m.G5
	awR = m.Env.PyDict_SetItem(m, bM, awP, awQ)
	a = m.M
	if awR < 0 {
		goto I
	}
	awS = m.G1
	awT = *(*int32)(unsafe.Add(a, uint32(awS)+uint32(_consts[155])))
	awU = m.G5
	awV = m.Env.PyDict_SetItem(m, bM, awT, awU)
	a = m.M
	if awV < 0 {
		goto I
	}
	awW = m.G1
	awX = *(*int32)(unsafe.Add(a, uint32(awW)+uint32(_consts[158])))
	awY = m.G5
	awZ = m.Env.PyDict_SetItem(m, bM, awX, awY)
	a = m.M
	if awZ < 0 {
		goto I
	}
	aw0 = m.G1
	aw1 = *(*int32)(unsafe.Add(a, uint32(aw0)+uint32(_consts[161])))
	aw2 = m.G5
	aw3 = m.Env.PyDict_SetItem(m, bM, aw1, aw2)
	a = m.M
	if aw3 < 0 {
		goto I
	}
	aw4 = m.G1
	aw5 = *(*int32)(unsafe.Add(a, uint32(aw4)+uint32(_consts[168])))
	aw6 = m.G5
	aw7 = m.Env.PyDict_SetItem(m, bM, aw5, aw6)
	a = m.M
	if aw7 < 0 {
		goto I
	}
	aH = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if aH == 0 {
		goto I
	}
	IS = m.G1
	aw8 = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[140])))
	aw9 = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[137])))
	axa = m.Env.PyDict_SetItem(m, aH, aw8, aw9)
	a = m.M
	if axa < 0 {
		goto v
	}
	IT = m.G1
	axb = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[246])))
	axc = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[243])))
	axd = m.Env.PyDict_SetItem(m, aH, axb, axc)
	a = m.M
	if axd < 0 {
		goto v
	}
	IU = m.G1
	axe = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[143])))
	axf = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[133])))
	axg = m.Env.PyDict_SetItem(m, aH, axe, axf)
	a = m.M
	if axg < 0 {
		goto v
	}
	IV = m.G1
	axh = *(*int32)(unsafe.Add(a, uint32(IV)+uint32(_consts[146])))
	axi = *(*int32)(unsafe.Add(a, uint32(IV)+uint32(_consts[133])))
	axj = m.Env.PyDict_SetItem(m, aH, axh, axi)
	a = m.M
	if axj < 0 {
		goto v
	}
	IW = m.G1
	axk = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[149])))
	axl = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[133])))
	axm = m.Env.PyDict_SetItem(m, aH, axk, axl)
	a = m.M
	if axm < 0 {
		goto v
	}
	IX = m.G1
	axn = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[155])))
	axo = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[133])))
	axp = m.Env.PyDict_SetItem(m, aH, axn, axo)
	a = m.M
	if axp < 0 {
		goto v
	}
	IY = m.G1
	axq = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[158])))
	axr = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[104])))
	axs = m.Env.PyDict_SetItem(m, aH, axq, axr)
	a = m.M
	if axs < 0 {
		goto v
	}
	IZ = m.G1
	axt = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[161])))
	axu = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[104])))
	axv = m.Env.PyDict_SetItem(m, aH, axt, axu)
	a = m.M
	if axv < 0 {
		goto v
	}
	I0 = m.G1
	axw = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[168])))
	axx = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[104])))
	axy = m.Env.PyDict_SetItem(m, aH, axw, axx)
	a = m.M
	if axy < 0 {
		goto v
	}
	I1 = m.G1
	axz = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[109])))
	axA = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[49])))
	axB = m.Env.PyDict_SetItem(m, aH, axz, axA)
	a = m.M
	if axB < 0 {
		goto v
	}
	oA = m.G1
	axC = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[263])))
	I2 = 0
	axD = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[95])))
	axE = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[1])))
	axF = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[264])))
	fW = Fn8381(m, oA+854832, 2, axC, I2, axD, axE, axF)
	a = m.M
	if fW == I2 {
		goto v
	}
	axG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fW)+68)) = bM
	I3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < I3 {
		goto oH
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = I3 + 1
oH:
	*(*int32)(unsafe.Add(a, uint32(fW)+76)) = aH
	I4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < I4 {
		goto oI
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = I4 + 1
oI:
	I5 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < I5 {
		goto fD
	}
	I6 = I5 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = I6
	if I6 != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
fD:
	I7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < I7 {
		goto fE
	}
	I8 = I7 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = I8
	if I8 != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fW
	kY = Fn8382(m, hI, b+52, -2147483647)
	a = m.M
	I9 = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < I9 {
		goto fF
	}
	Ja = I9 + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = Ja
	if Ja != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
fF:
	Jb = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < Jb {
		goto fG
	}
	Jc = Jb + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = Jc
	if Jc != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
fG:
	if kY == 0 {
		qf = d
		qg = IR
		goto T
	}
	hJ = Fn8384(m, kY)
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
	Jd = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < Jd {
		goto fH
	}
	Je = Jd + -1
	*(*int32)(unsafe.Add(a, uint32(kY))) = Je
	if Je != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, kY)
	a = m.M
fH:
	axH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	axI = m.G9
	axJ = m.G1
	Jf = *(*int32)(unsafe.Add(a, uint32(axJ)+uint32(_consts[210])))
	if axH != axI {
		goto oJ
	}
	axK = m.Env.PyDict_SetItem(m, d, Jf, hJ)
	a = m.M
	Jg = axK
oK:
	if 0 <= Jg {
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
	axL = m.Env.PyObject_SetItem(m, d, Jf, hJ)
	a = m.M
	Jg = axL
	goto oK
oL:
	Jh = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < Jh {
		goto fI
	}
	Ji = Jh + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = Ji
	if Ji != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
fI:
	Jj = 501
	axM = m.G1
	axN = *(*int32)(unsafe.Add(a, uint32(axM)+uint32(_consts[36])))
	hK = Fn8378(m, axN)
	a = m.M
	if hK == 0 {
		cq = d
		cr = Jj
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
	axO = m.G1
	axP = *(*int32)(unsafe.Add(a, uint32(axO)+uint32(_consts[246])))
	axQ = m.G5
	axR = m.Env.PyDict_SetItem(m, bN, axP, axQ)
	a = m.M
	if axR < 0 {
		goto J
	}
	axS = m.G1
	axT = *(*int32)(unsafe.Add(a, uint32(axS)+uint32(_consts[143])))
	axU = m.G5
	axV = m.Env.PyDict_SetItem(m, bN, axT, axU)
	a = m.M
	if axV < 0 {
		goto J
	}
	axW = m.G1
	axX = *(*int32)(unsafe.Add(a, uint32(axW)+uint32(_consts[146])))
	axY = m.G5
	axZ = m.Env.PyDict_SetItem(m, bN, axX, axY)
	a = m.M
	if axZ < 0 {
		goto J
	}
	ax0 = m.G1
	ax1 = *(*int32)(unsafe.Add(a, uint32(ax0)+uint32(_consts[155])))
	ax2 = m.G5
	ax3 = m.Env.PyDict_SetItem(m, bN, ax1, ax2)
	a = m.M
	if ax3 < 0 {
		goto J
	}
	ax4 = m.G1
	ax5 = *(*int32)(unsafe.Add(a, uint32(ax4)+uint32(_consts[158])))
	ax6 = m.G5
	ax7 = m.Env.PyDict_SetItem(m, bN, ax5, ax6)
	a = m.M
	if ax7 < 0 {
		goto J
	}
	ax8 = m.G1
	ax9 = *(*int32)(unsafe.Add(a, uint32(ax8)+uint32(_consts[161])))
	aya = m.G5
	ayb = m.Env.PyDict_SetItem(m, bN, ax9, aya)
	a = m.M
	if ayb < 0 {
		goto J
	}
	ayc = m.G1
	ayd = *(*int32)(unsafe.Add(a, uint32(ayc)+uint32(_consts[168])))
	aye = m.G5
	ayf = m.Env.PyDict_SetItem(m, bN, ayd, aye)
	a = m.M
	if ayf < 0 {
		goto J
	}
	aI = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if aI == 0 {
		goto J
	}
	Jk = m.G1
	ayg = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[140])))
	ayh = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[137])))
	ayi = m.Env.PyDict_SetItem(m, aI, ayg, ayh)
	a = m.M
	if ayi < 0 {
		goto w
	}
	Jl = m.G1
	ayj = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[246])))
	ayk = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[133])))
	ayl = m.Env.PyDict_SetItem(m, aI, ayj, ayk)
	a = m.M
	if ayl < 0 {
		goto w
	}
	Jm = m.G1
	aym = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[149])))
	ayn = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[137])))
	ayo = m.Env.PyDict_SetItem(m, aI, aym, ayn)
	a = m.M
	if ayo < 0 {
		goto w
	}
	Jn = m.G1
	ayp = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[143])))
	ayq = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[104])))
	ayr = m.Env.PyDict_SetItem(m, aI, ayp, ayq)
	a = m.M
	if ayr < 0 {
		goto w
	}
	Jo = m.G1
	ays = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[146])))
	ayt = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[104])))
	ayu = m.Env.PyDict_SetItem(m, aI, ays, ayt)
	a = m.M
	if ayu < 0 {
		goto w
	}
	Jp = m.G1
	ayv = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[155])))
	ayw = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[98])))
	ayx = m.Env.PyDict_SetItem(m, aI, ayv, ayw)
	a = m.M
	if ayx < 0 {
		goto w
	}
	Jq = m.G1
	ayy = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[158])))
	ayz = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[104])))
	ayA = m.Env.PyDict_SetItem(m, aI, ayy, ayz)
	a = m.M
	if ayA < 0 {
		goto w
	}
	Jr = m.G1
	ayB = *(*int32)(unsafe.Add(a, uint32(Jr)+uint32(_consts[161])))
	ayC = *(*int32)(unsafe.Add(a, uint32(Jr)+uint32(_consts[104])))
	ayD = m.Env.PyDict_SetItem(m, aI, ayB, ayC)
	a = m.M
	if ayD < 0 {
		goto w
	}
	Js = m.G1
	ayE = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[168])))
	ayF = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[104])))
	ayG = m.Env.PyDict_SetItem(m, aI, ayE, ayF)
	a = m.M
	if ayG < 0 {
		goto w
	}
	Jt = m.G1
	ayH = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[109])))
	ayI = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[49])))
	ayJ = m.Env.PyDict_SetItem(m, aI, ayH, ayI)
	a = m.M
	if ayJ < 0 {
		goto w
	}
	oB = m.G1
	ayK = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[263])))
	Ju = 0
	ayL = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[95])))
	ayM = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[1])))
	ayN = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[265])))
	fX = Fn8381(m, oB+854848, 2, ayK, Ju, ayL, ayM, ayN)
	a = m.M
	if fX == Ju {
		goto w
	}
	ayO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fX)+68)) = bN
	Jv = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < Jv {
		goto oM
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = Jv + 1
oM:
	*(*int32)(unsafe.Add(a, uint32(fX)+76)) = aI
	Jw = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < Jw {
		goto oN
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = Jw + 1
oN:
	Jx = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < Jx {
		goto fJ
	}
	Jy = Jx + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = Jy
	if Jy != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
fJ:
	Jz = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < Jz {
		goto fK
	}
	JA = Jz + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = JA
	if JA != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fX
	k0 = Fn8382(m, hK, b+52, -2147483647)
	a = m.M
	JB = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < JB {
		goto fL
	}
	JC = JB + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = JC
	if JC != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
fL:
	JD = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < JD {
		goto fM
	}
	JE = JD + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = JE
	if JE != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
fM:
	if k0 == 0 {
		qf = d
		qg = Jj
		goto T
	}
	hL = Fn8384(m, k0)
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
	JF = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < JF {
		goto fN
	}
	JG = JF + -1
	*(*int32)(unsafe.Add(a, uint32(k0))) = JG
	if JG != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, k0)
	a = m.M
fN:
	ayP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ayQ = m.G9
	ayR = m.G1
	JH = *(*int32)(unsafe.Add(a, uint32(ayR)+uint32(_consts[210])))
	if ayP != ayQ {
		goto oO
	}
	ayS = m.Env.PyDict_SetItem(m, d, JH, hL)
	a = m.M
	JI = ayS
oP:
	if 0 <= JI {
		goto oQ
	}
	bT = d
	bU = 500
	bV = hL
	goto m
oO:
	ayT = m.Env.PyObject_SetItem(m, d, JH, hL)
	a = m.M
	JI = ayT
	goto oP
oQ:
	JJ = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < JJ {
		goto fO
	}
	JK = JJ + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = JK
	if JK != 0 {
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
	ayU = m.G1
	ayV = *(*int32)(unsafe.Add(a, uint32(ayU)+uint32(_consts[246])))
	ayW = m.G5
	ayX = m.Env.PyDict_SetItem(m, aT, ayV, ayW)
	a = m.M
	if ayX < 0 {
		goto B
	}
	ayY = m.G1
	ayZ = *(*int32)(unsafe.Add(a, uint32(ayY)+uint32(_consts[143])))
	ay0 = m.G5
	ay1 = m.Env.PyDict_SetItem(m, aT, ayZ, ay0)
	a = m.M
	if ay1 < 0 {
		goto B
	}
	ay2 = m.G1
	ay3 = *(*int32)(unsafe.Add(a, uint32(ay2)+uint32(_consts[146])))
	ay4 = m.G5
	ay5 = m.Env.PyDict_SetItem(m, aT, ay3, ay4)
	a = m.M
	if ay5 < 0 {
		goto B
	}
	ay6 = m.G1
	ay7 = *(*int32)(unsafe.Add(a, uint32(ay6)+uint32(_consts[149])))
	ay8 = m.G5
	ay9 = m.Env.PyDict_SetItem(m, aT, ay7, ay8)
	a = m.M
	if ay9 < 0 {
		goto B
	}
	aza = m.G1
	azb = *(*int32)(unsafe.Add(a, uint32(aza)+uint32(_consts[155])))
	azc = m.G5
	azd = m.Env.PyDict_SetItem(m, aT, azb, azc)
	a = m.M
	if azd < 0 {
		goto B
	}
	aze = m.G1
	azf = *(*int32)(unsafe.Add(a, uint32(aze)+uint32(_consts[158])))
	azg = m.G5
	azh = m.Env.PyDict_SetItem(m, aT, azf, azg)
	a = m.M
	if azh < 0 {
		goto B
	}
	azi = m.G1
	azj = *(*int32)(unsafe.Add(a, uint32(azi)+uint32(_consts[161])))
	azk = m.G5
	azl = m.Env.PyDict_SetItem(m, aT, azj, azk)
	a = m.M
	if azl < 0 {
		goto B
	}
	azm = m.G1
	azn = *(*int32)(unsafe.Add(a, uint32(azm)+uint32(_consts[168])))
	azo = m.G5
	azp = m.Env.PyDict_SetItem(m, aT, azn, azo)
	a = m.M
	if azp < 0 {
		goto B
	}
	aJ = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if aJ == 0 {
		goto B
	}
	JL = m.G1
	azq = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[140])))
	azr = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[137])))
	azs = m.Env.PyDict_SetItem(m, aJ, azq, azr)
	a = m.M
	if azs < 0 {
		goto x
	}
	JM = m.G1
	azt = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[246])))
	azu = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[266])))
	azv = m.Env.PyDict_SetItem(m, aJ, azt, azu)
	a = m.M
	if azv < 0 {
		goto x
	}
	JN = m.G1
	azw = *(*int32)(unsafe.Add(a, uint32(JN)+uint32(_consts[143])))
	azx = *(*int32)(unsafe.Add(a, uint32(JN)+uint32(_consts[104])))
	azy = m.Env.PyDict_SetItem(m, aJ, azw, azx)
	a = m.M
	if azy < 0 {
		goto x
	}
	JO = m.G1
	azz = *(*int32)(unsafe.Add(a, uint32(JO)+uint32(_consts[146])))
	azA = *(*int32)(unsafe.Add(a, uint32(JO)+uint32(_consts[104])))
	azB = m.Env.PyDict_SetItem(m, aJ, azz, azA)
	a = m.M
	if azB < 0 {
		goto x
	}
	JP = m.G1
	azC = *(*int32)(unsafe.Add(a, uint32(JP)+uint32(_consts[149])))
	azD = *(*int32)(unsafe.Add(a, uint32(JP)+uint32(_consts[104])))
	azE = m.Env.PyDict_SetItem(m, aJ, azC, azD)
	a = m.M
	if azE < 0 {
		goto x
	}
	JQ = m.G1
	azF = *(*int32)(unsafe.Add(a, uint32(JQ)+uint32(_consts[155])))
	azG = *(*int32)(unsafe.Add(a, uint32(JQ)+uint32(_consts[98])))
	azH = m.Env.PyDict_SetItem(m, aJ, azF, azG)
	a = m.M
	if azH < 0 {
		goto x
	}
	JR = m.G1
	azI = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[158])))
	azJ = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[104])))
	azK = m.Env.PyDict_SetItem(m, aJ, azI, azJ)
	a = m.M
	if azK < 0 {
		goto x
	}
	JS = m.G1
	azL = *(*int32)(unsafe.Add(a, uint32(JS)+uint32(_consts[161])))
	azM = *(*int32)(unsafe.Add(a, uint32(JS)+uint32(_consts[104])))
	azN = m.Env.PyDict_SetItem(m, aJ, azL, azM)
	a = m.M
	if azN < 0 {
		goto x
	}
	JT = m.G1
	azO = *(*int32)(unsafe.Add(a, uint32(JT)+uint32(_consts[168])))
	azP = *(*int32)(unsafe.Add(a, uint32(JT)+uint32(_consts[104])))
	azQ = m.Env.PyDict_SetItem(m, aJ, azO, azP)
	a = m.M
	if azQ < 0 {
		goto x
	}
	JU = m.G1
	azR = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[109])))
	azS = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[49])))
	azT = m.Env.PyDict_SetItem(m, aJ, azR, azS)
	a = m.M
	if azT < 0 {
		goto x
	}
	oD = m.G1
	azU = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[263])))
	JV = 0
	azV = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[95])))
	azW = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[1])))
	azX = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[267])))
	en = Fn8381(m, oD+854864, 2, azU, JV, azV, azW, azX)
	a = m.M
	if en == JV {
		goto x
	}
	azY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(en)+68)) = aT
	JW = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < JW {
		goto oR
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = JW + 1
oR:
	*(*int32)(unsafe.Add(a, uint32(en)+76)) = aJ
	JX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < JX {
		goto oS
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = JX + 1
oS:
	JY = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < JY {
		goto fP
	}
	JZ = JY + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = JZ
	if JZ != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
fP:
	J0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < J0 {
		goto fQ
	}
	J1 = J0 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = J1
	if J1 != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
fQ:
	hM = Fn8384(m, en)
	a = m.M
	if hM == 0 {
		tv = oC
		tw = en
		goto ae
	}
	J2 = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < J2 {
		goto fR
	}
	J3 = J2 + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = J3
	if J3 != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
fR:
	azZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az0 = m.G9
	az1 = m.G1
	J4 = *(*int32)(unsafe.Add(a, uint32(az1)+uint32(_consts[210])))
	if azZ != az0 {
		goto oT
	}
	az2 = m.Env.PyDict_SetItem(m, d, J4, hM)
	a = m.M
	J5 = az2
oU:
	if 0 <= J5 {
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
	az3 = m.Env.PyObject_SetItem(m, d, J4, hM)
	a = m.M
	J5 = az3
	goto oU
oV:
	J6 = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < J6 {
		goto fS
	}
	J7 = J6 + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = J7
	if J7 != 0 {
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
	J8 = m.G1
	az4 = *(*int32)(unsafe.Add(a, uint32(J8)+uint32(_consts[131])))
	az5 = *(*int32)(unsafe.Add(a, uint32(J8)+uint32(_consts[120])))
	az6 = m.Env.PyDict_SetItem(m, cD, az4, az5)
	a = m.M
	if az6 < 0 {
		goto af
	}
	J9 = m.G1
	az7 = *(*int32)(unsafe.Add(a, uint32(J9)+uint32(_consts[211])))
	az8 = *(*int32)(unsafe.Add(a, uint32(J9)+uint32(_consts[212])))
	az9 = m.Env.PyDict_SetItem(m, cD, az7, az8)
	a = m.M
	if az9 < 0 {
		goto af
	}
	Ka = m.G1
	aAa = *(*int32)(unsafe.Add(a, uint32(Ka)+uint32(_consts[109])))
	aAb = *(*int32)(unsafe.Add(a, uint32(Ka)+uint32(_consts[213])))
	aAc = m.Env.PyDict_SetItem(m, cD, aAa, aAb)
	a = m.M
	if aAc < 0 {
		goto af
	}
	oE = m.G1
	aAd = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[268])))
	Kb = 0
	aAe = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[95])))
	aAf = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[1])))
	aAg = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[269])))
	fY = Fn8381(m, oE+854880, 2, aAd, Kb, aAe, aAf, aAg)
	a = m.M
	if fY == Kb {
		goto af
	}
	aAh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fY)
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
	hN = Fn8384(m, fY)
	a = m.M
	if hN == 0 {
		tv = rL
		tw = fY
		goto ae
	}
	Kc = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < Kc {
		goto fT
	}
	Kd = Kc + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = Kd
	if Kd != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
fT:
	aAi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aAj = m.G9
	aAk = m.G1
	Ke = *(*int32)(unsafe.Add(a, uint32(aAk)+uint32(_consts[216])))
	if aAi != aAj {
		goto oW
	}
	aAl = m.Env.PyDict_SetItem(m, d, Ke, hN)
	a = m.M
	Kf = aAl
oX:
	if 0 <= Kf {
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
	aAm = m.Env.PyObject_SetItem(m, d, Ke, hN)
	a = m.M
	Kf = aAm
	goto oX
oY:
	Kg = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < Kg {
		goto fU
	}
	Kh = Kg + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = Kh
	if Kh != 0 {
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
	Ki = m.G1
	aAn = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[119])))
	aAo = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[270])))
	aAp = m.Env.PyDict_SetItem(m, cE, aAn, aAo)
	a = m.M
	if aAp < 0 {
		goto ag
	}
	Kj = m.G1
	aAq = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[121])))
	aAr = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[60])))
	aAs = m.Env.PyDict_SetItem(m, cE, aAq, aAr)
	a = m.M
	if aAs < 0 {
		goto ag
	}
	Kk = m.G1
	aAt = *(*int32)(unsafe.Add(a, uint32(Kk)+uint32(_consts[109])))
	aAu = *(*int32)(unsafe.Add(a, uint32(Kk)+uint32(_consts[122])))
	aAv = m.Env.PyDict_SetItem(m, cE, aAt, aAu)
	a = m.M
	if aAv < 0 {
		goto ag
	}
	oG = m.G1
	aAw = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[271])))
	Kl = 0
	aAx = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[95])))
	aAy = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[1])))
	aAz = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[272])))
	fZ = Fn8381(m, oG+854896, 2, aAw, Kl, aAx, aAy, aAz)
	a = m.M
	if fZ == Kl {
		goto ag
	}
	aAA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fZ)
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
	hO = Fn8384(m, fZ)
	a = m.M
	if hO == 0 {
		tv = rM
		tw = fZ
		goto ae
	}
	Km = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < Km {
		goto fV
	}
	Kn = Km + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = Kn
	if Kn != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
fV:
	aAB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aAC = m.G9
	aAD = m.G1
	Ko = *(*int32)(unsafe.Add(a, uint32(aAD)+uint32(_consts[125])))
	if aAB != aAC {
		goto oZ
	}
	aAE = m.Env.PyDict_SetItem(m, d, Ko, hO)
	a = m.M
	Kp = aAE
o0:
	if 0 <= Kp {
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
	aAF = m.Env.PyObject_SetItem(m, d, Ko, hO)
	a = m.M
	Kp = aAF
	goto o0
o1:
	Kq = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < Kq {
		goto fW
	}
	Kr = Kq + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = Kr
	if Kr != 0 {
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
	Ks = m.G1
	aAG = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[41])))
	aAH = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[122])))
	aAI = m.Env.PyDict_SetItem(m, cF, aAG, aAH)
	a = m.M
	if aAI < 0 {
		goto ah
	}
	Kt = m.G1
	aAJ = *(*int32)(unsafe.Add(a, uint32(Kt)+uint32(_consts[121])))
	aAK = *(*int32)(unsafe.Add(a, uint32(Kt)+uint32(_consts[220])))
	aAL = m.Env.PyDict_SetItem(m, cF, aAJ, aAK)
	a = m.M
	if aAL < 0 {
		goto ah
	}
	Ku = m.G1
	aAM = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[109])))
	aAN = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[63])))
	aAO = m.Env.PyDict_SetItem(m, cF, aAM, aAN)
	a = m.M
	if aAO < 0 {
		goto ah
	}
	oI = m.G1
	aAP = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[273])))
	Kv = 0
	aAQ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[95])))
	aAR = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[1])))
	aAS = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[274])))
	f0 = Fn8381(m, oI+854912, 2, aAP, Kv, aAQ, aAR, aAS)
	a = m.M
	if f0 == Kv {
		goto ah
	}
	aAT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f0)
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
	hP = Fn8384(m, f0)
	a = m.M
	if hP == 0 {
		tv = rN
		tw = f0
		goto ae
	}
	Kw = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < Kw {
		goto fX
	}
	Kx = Kw + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = Kx
	if Kx != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
fX:
	aAU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aAV = m.G9
	aAW = m.G1
	Ky = *(*int32)(unsafe.Add(a, uint32(aAW)+uint32(_consts[223])))
	if aAU != aAV {
		goto o2
	}
	aAX = m.Env.PyDict_SetItem(m, d, Ky, hP)
	a = m.M
	Kz = aAX
o3:
	if 0 <= Kz {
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
	aAY = m.Env.PyObject_SetItem(m, d, Ky, hP)
	a = m.M
	Kz = aAY
	goto o3
o4:
	KA = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < KA {
		goto fY
	}
	KB = KA + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = KB
	if KB != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
fY:
	hQ = 603
	aAZ = m.G1
	aA0 = *(*int32)(unsafe.Add(a, uint32(aAZ)+uint32(_consts[40])))
	eo = Fn8378(m, aA0)
	a = m.M
	if eo == 0 {
		cq = d
		cr = hQ
		goto u
	}
	aA1 = m.G1
	aA2 = *(*int32)(unsafe.Add(a, uint32(aA1)+uint32(_consts[41])))
	f1 = Fn8378(m, aA2)
	a = m.M
	if f1 == 0 {
		qj = d
		qk = hQ
		ql = eo
		goto S
	}
	aA3 = m.G1
	KC = *(*int32)(unsafe.Add(a, uint32(aA3)+uint32(_consts[225])))
	aA4 = *(*int32)(unsafe.Add(a, uint32(f1)+4))
	KD = *(*int32)(unsafe.Add(a, uint32(aA4)+72))
	if KD == 0 {
		goto o5
	}
	aA5 = m.T0[KD].(func(*base.Module, int32, int32) int32)(m, f1, KC)
	a = m.M
	f2 = aA5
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
	aA6 = m.Env.PyObject_GetAttr(m, f1, KC)
	a = m.M
	f2 = aA6
	goto o6
o7:
	KE = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < KE {
		goto fZ
	}
	KF = KE + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = KF
	if KF != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
fZ:
	aA7 = m.G1
	aA8 = *(*int32)(unsafe.Add(a, uint32(aA7)+uint32(_consts[41])))
	f4 = Fn8378(m, aA8)
	a = m.M
	if f4 == 0 {
		goto eL
	}
	aA9 = m.G1
	KG = *(*int32)(unsafe.Add(a, uint32(aA9)+uint32(_consts[226])))
	aBa = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	KH = *(*int32)(unsafe.Add(a, uint32(aBa)+72))
	if KH == 0 {
		goto o8
	}
	aBb = m.T0[KH].(func(*base.Module, int32, int32) int32)(m, f4, KG)
	a = m.M
	k6 = aBb
o9:
	if k6 != 0 {
		goto pa
	}
	add = 0
	ade = f4
	goto eK
o8:
	aBc = m.Env.PyObject_GetAttr(m, f4, KG)
	a = m.M
	k6 = aBc
	goto o9
pa:
	KI = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < KI {
		goto f0
	}
	KJ = KI + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = KJ
	if KJ != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
f0:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	k7 = Fn8382(m, k6, b+52, -2147483648)
	a = m.M
	KK = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < KK {
		goto f1
	}
	KL = KK + -1
	*(*int32)(unsafe.Add(a, uint32(k6))) = KL
	if KL != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, k6)
	a = m.M
f1:
	if k7 == 0 {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k7
	KM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = KM
	aBd = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(aBd)+uint32(_consts[227])))
	if hR != 0 {
		goto pb
	}
	KV = k7
	KW = f2
pc:
	rO = 0
	gJ = d
	gK = hQ
	gL = KV
	gM = rO
	gN = eo
	gO = rO
	gP = KM
	gQ = rO
	gR = rO
	gS = KW
	goto H
pd:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oK
	hS = Fn8382(m, eo, b+52, -2147483647)
	a = m.M
	KX = *(*int32)(unsafe.Add(a, uint32(oK)))
	if 1073741823 < KX {
		goto f2
	}
	KY = KX + -1
	*(*int32)(unsafe.Add(a, uint32(oK))) = KY
	if KY != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, oK)
	a = m.M
f2:
	KZ = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < KZ {
		goto f3
	}
	K0 = KZ + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = K0
	if K0 != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
f3:
	if hS == 0 {
		ck = hQ
		goto q
	}
	aBe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aBf = m.G9
	aBg = m.G1
	K1 = *(*int32)(unsafe.Add(a, uint32(aBg)+uint32(_consts[228])))
	if aBe != aBf {
		goto pe
	}
	aBh = m.Env.PyDict_SetItem(m, d, K1, hS)
	a = m.M
	K2 = aBh
pf:
	if 0 <= K2 {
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
	KN = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < KN {
		goto ph
	}
	*(*int32)(unsafe.Add(a, uint32(hR))) = KN + 1
ph:
	oK = m.Env.PyObject_Vectorcall(m, f2, b+52, int32(-2147483648), hR)
	a = m.M
	KO = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < KO {
		goto f4
	}
	KP = KO + -1
	*(*int32)(unsafe.Add(a, uint32(k7))) = KP
	if KP != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, k7)
	a = m.M
f4:
	KQ = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < KQ {
		goto f5
	}
	KR = KQ + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = KR
	if KR != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
f5:
	KS = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < KS {
		goto f6
	}
	KT = KS + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = KT
	if KT != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
f6:
	if oK != 0 {
		goto pd
	}
	KU = 0
	KV = KU
	KW = KU
	goto pc
pe:
	aBi = m.Env.PyObject_SetItem(m, d, K1, hS)
	a = m.M
	K2 = aBi
	goto pf
pg:
	K3 = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < K3 {
		goto f7
	}
	K4 = K3 + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = K4
	if K4 != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
f7:
	K5 = m.G1
	aBj = *(*int32)(unsafe.Add(a, uint32(K5)+uint32(_consts[4])))
	aBk = *(*int32)(unsafe.Add(a, uint32(K5)+uint32(_consts[229])))
	aBl = m.G8
	hT = Fn8383(m, aBl, aBk, aBj, d)
	a = m.M
	if hT == 0 {
		xY = d
		xZ = 388
		x0 = 0
		goto bh
	}
	aBm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hT)
	a = m.M
	K6 = m.G1
	aBn = *(*int32)(unsafe.Add(a, uint32(K6)+uint32(_consts[1])))
	aBo = *(*int32)(unsafe.Add(a, uint32(K6)+uint32(_consts[229])))
	aBp = m.Env.PyDict_SetItem(m, aBn, aBo, hT)
	a = m.M
	if !(0 <= aBp) {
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
	K7 = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < K7 {
		goto f8
	}
	K8 = K7 + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = K8
	if K8 != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
f8:
	K9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K9 {
		goto f9
	}
	La = K9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = La
	if La != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f9:
	aBq = m.G1
	aBr = *(*int32)(unsafe.Add(a, uint32(aBq)+uint32(_consts[24])))
	hU = Fn8378(m, aBr)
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
	Lb = 0
	Lc = m.G1
	aBs = *(*int32)(unsafe.Add(a, uint32(Lc)+uint32(_consts[275])))
	aBt = *(*int32)(unsafe.Add(a, uint32(Lc)+uint32(_consts[276])))
	aBu = m.Env.PyDict_SetItem(m, ep, aBs, aBt)
	a = m.M
	if aBu < Lb {
		ac4 = Lb
		goto eO
	}
	Ld = 0
	Le = m.G1
	aBv = *(*int32)(unsafe.Add(a, uint32(Le)+uint32(_consts[109])))
	aBw = *(*int32)(unsafe.Add(a, uint32(Le)+uint32(_consts[66])))
	aBx = m.Env.PyDict_SetItem(m, ep, aBv, aBw)
	a = m.M
	if aBx < Ld {
		ac4 = Ld
		goto eO
	}
	vz = 0
	oL = m.G1
	aBy = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[277])))
	aBz = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[95])))
	aBA = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[1])))
	aBB = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[278])))
	hV = Fn8381(m, oL+854928, vz, aBy, vz, aBz, aBA, aBB)
	a = m.M
	if hV == 0 {
		oM = 0
		ac5 = oM
		ac6 = oM
		ac7 = oM
		ac8 = oM
		ac9 = oM
		ada = vz
		goto eN
	}
	aBC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hV)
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
	la = Fn8382(m, hU, b+52, -2147483647)
	a = m.M
	Lf = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < Lf {
		goto ga
	}
	Lg = Lf + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = Lg
	if Lg != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
ga:
	Lh = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < Lh {
		goto gb
	}
	Li = Lh + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = Li
	if Li != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
gb:
	if la == 0 {
		goto eM
	}
	rP = 0
	Lj = m.G1
	aBD = *(*int32)(unsafe.Add(a, uint32(Lj)+uint32(_consts[1])))
	aBE = *(*int32)(unsafe.Add(a, uint32(Lj)+uint32(_consts[277])))
	aBF = m.Env.PyDict_SetItem(m, aBD, aBE, la)
	a = m.M
	if !(rP <= aBF) {
		xY = la
		xZ = 606
		x0 = rP
		goto bh
	}
	Lk = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < Lk {
		goto gc
	}
	Ll = Lk + -1
	*(*int32)(unsafe.Add(a, uint32(la))) = Ll
	if Ll != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, la)
	a = m.M
gc:
	aBG = m.G1
	aBH = *(*int32)(unsafe.Add(a, uint32(aBG)+uint32(_consts[127])))
	lb = Fn8378(m, aBH)
	a = m.M
	if lb == 0 {
		f = b
		g = 1
		h = 611
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lb
	Lm = 611
	aU = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aU == 0 {
		vA = 0
		adv = lb
		adw = Lm
		adx = vA
		ady = vA
		adz = vA
		adA = rP
		goto et
	}
	Ln = *(*int32)(unsafe.Add(a, uint32(lb)))
	if 1073741823 < Ln {
		goto gd
	}
	Lo = Ln + -1
	*(*int32)(unsafe.Add(a, uint32(lb))) = Lo
	if Lo != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, lb)
	a = m.M
gd:
	Lp = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < Lp {
		goto pi
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = Lp + 1
pi:
	ce = Fn8385(m, aU)
	a = m.M
	if ce == 0 {
		Lq = 0
		acY = Lm
		acZ = aU
		ac0 = Lq
		ac1 = Lq
		ac2 = rP
		ac3 = aU
		goto eP
	}
	Lr = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < Lr {
		goto ge
	}
	Ls = Lr + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = Ls
	if Ls != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ge:
	cG = Fn8386(m, ce)
	a = m.M
	if cG == 0 {
		eF = 611
		eG = ce
		eH = aU
		goto C
	}
	rQ = 611
	vB = m.G1
	Lt = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[279])))
	aBI = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[95])))
	aBJ = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[280])))
	eq = Fn8380(m, cG, ce, Lt, Lt, aBI, aBJ)
	a = m.M
	if eq == 0 {
		acT = cG
		acU = rQ
		acV = ce
		acW = 0
		acX = aU
		goto eQ
	}
	if ce == aU {
		goto pj
	}
	aBK = m.G1
	aBL = m.Env.PyDict_SetItemString(m, eq, aBK+95045, aU)
	a = m.M
	if aBL < 0 {
		acO = cG
		acP = rQ
		acQ = ce
		acR = eq
		acS = aU
		goto eR
	}
pj:
	Lu = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < Lu {
		goto gf
	}
	Lv = Lu + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = Lv
	if Lv != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
gf:
	aBM = m.G1
	aBN = *(*int32)(unsafe.Add(a, uint32(aBM)+uint32(_consts[279])))
	hW = Fn8383(m, cG, aBN, ce, eq)
	a = m.M
	if hW == 0 {
		acJ = cG
		acK = rQ
		acL = ce
		acM = eq
		acN = 0
		goto eS
	}
	aBO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hW)
	a = m.M
	Lw = m.G1
	aBP = *(*int32)(unsafe.Add(a, uint32(Lw)+uint32(_consts[1])))
	aBQ = *(*int32)(unsafe.Add(a, uint32(Lw)+uint32(_consts[279])))
	aBR = m.Env.PyDict_SetItem(m, aBP, aBQ, hW)
	a = m.M
	if !(0 <= aBR) {
		ab = cG
		ac = rQ
		ad = ce
		ae = hW
		af = eq
		goto f
	}
	Lx = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < Lx {
		goto gg
	}
	Ly = Lx + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = Ly
	if Ly != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
gg:
	Lz = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < Lz {
		goto gh
	}
	LA = Lz + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = LA
	if LA != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
gh:
	LB = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < LB {
		goto gi
	}
	LC = LB + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = LC
	if LC != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
gi:
	LD = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < LD {
		goto gj
	}
	LE = LD + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = LE
	if LE != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
gj:
	aBS = m.G1
	aBT = *(*int32)(unsafe.Add(a, uint32(aBS)+uint32(_consts[279])))
	lc = Fn8378(m, aBT)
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
	LF = *(*int32)(unsafe.Add(a, uint32(lc)))
	if 1073741823 < LF {
		goto gk
	}
	LG = LF + -1
	*(*int32)(unsafe.Add(a, uint32(lc))) = LG
	if LG != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, lc)
	a = m.M
gk:
	LH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < LH {
		goto pk
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = LH + 1
pk:
	rR = 636
	aW = Fn8385(m, aV)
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
	LI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < LI {
		goto gl
	}
	LJ = LI + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = LJ
	if LJ != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
gl:
	bX = Fn8386(m, aW)
	a = m.M
	if bX == 0 {
		acG = aV
		acH = rR
		acI = aW
		goto eT
	}
	vC = m.G1
	LK = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[76])))
	aBU = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[95])))
	aBV = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[281])))
	ba = Fn8380(m, bX, aW, LK, LK, aBU, aBV)
	a = m.M
	if ba == 0 {
		acC = aV
		acD = rR
		acE = bX
		acF = aW
		goto eU
	}
	if aW == aV {
		goto pl
	}
	aBW = m.G1
	aBX = m.Env.PyDict_SetItemString(m, ba, aBW+95045, aV)
	a = m.M
	if aBX < 0 {
		p6 = aV
		p7 = rR
		p8 = bX
		p9 = aW
		qa = ba
		goto U
	}
pl:
	LL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < LL {
		goto gm
	}
	LM = LL + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = LM
	if LM != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
gm:
	LN = 0
	vD = 643
	aBY = m.G1
	aBZ = *(*int32)(unsafe.Add(a, uint32(aBY)+uint32(_consts[73])))
	hX = Fn8378(m, aBZ)
	a = m.M
	if hX == 0 {
		U = vD
		V = bX
		W = aW
		X = ba
		Y = LN
		Z = 0
		goto e
	}
	aB0 = m.G1
	aRR = *(*int64)(unsafe.Add(a, uint32(aB0)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aRR
	ld = Fn8379(m, b+48, 2)
	a = m.M
	if ld == 0 {
		LV = hX
		LW = LN
		goto pm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ld
	rS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rS
	aB1 = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(aB1)+uint32(_consts[283])))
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
	LO = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < LO {
		goto pn
	}
	*(*int32)(unsafe.Add(a, uint32(hY))) = LO + 1
pn:
	hZ = m.Env.PyObject_Vectorcall(m, hX, b+52, int32(-2147483648), hY)
	a = m.M
	LP = *(*int32)(unsafe.Add(a, uint32(ld)))
	if 1073741823 < LP {
		goto gn
	}
	LQ = LP + -1
	*(*int32)(unsafe.Add(a, uint32(ld))) = LQ
	if LQ != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, ld)
	a = m.M
gn:
	LR = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < LR {
		goto gp
	}
	LS = LR + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = LS
	if LS != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
gp:
	LT = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < LT {
		goto gq
	}
	LU = LT + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = LU
	if LU != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
gq:
	if hZ != 0 {
		goto po
	}
	LV = 0
	LW = rS
pm:
	xI = vD
	xJ = bX
	xK = aW
	xL = LV
	xM = ba
	xN = LW
	xO = 0
	goto bl
po:
	aB2 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	aB3 = m.G9
	aB4 = m.G1
	LX = *(*int32)(unsafe.Add(a, uint32(aB4)+uint32(_consts[128])))
	if aB2 != aB3 {
		goto pp
	}
	aB5 = m.Env.PyDict_SetItem(m, ba, LX, hZ)
	a = m.M
	LY = aB5
pq:
	LZ = 0
	if LZ <= LY {
		goto pr
	}
	tn = hZ
	to = 643
	tp = bX
	tq = ba
	tr = aW
	ts = LZ
	goto ai
pp:
	aB6 = m.Env.PyObject_SetItem(m, ba, LX, hZ)
	a = m.M
	LY = aB6
	goto pq
pr:
	L0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < L0 {
		goto gr
	}
	L3 = L0 + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = L3
	if L3 != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
gr:
	aB7 = m.G1
	aB8 = *(*int32)(unsafe.Add(a, uint32(aB7)+uint32(_consts[76])))
	h0 = Fn8383(m, bX, aB8, aW, ba)
	a = m.M
	if h0 == 0 {
		L5 = 0
		U = 636
		V = bX
		W = aW
		X = ba
		Y = L5
		Z = L5
		goto e
	}
	aB9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h0)
	a = m.M
	L7 = 0
	Ma = m.G1
	aCa = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[1])))
	aCb = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[76])))
	aCc = m.Env.PyDict_SetItem(m, aCa, aCb, h0)
	a = m.M
	if !(L7 <= aCc) {
		tn = h0
		to = 636
		tp = bX
		tq = ba
		tr = aW
		ts = L7
		goto ai
	}
	Mb = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < Mb {
		goto gs
	}
	Mc = Mb + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = Mc
	if Mc != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
gs:
	Md = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Md {
		goto gt
	}
	Me = Md + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = Me
	if Me != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
gt:
	Mf = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < Mf {
		goto gu
	}
	Mg = Mf + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = Mg
	if Mg != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
gu:
	Mh = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Mh {
		goto gv
	}
	Mi = Mh + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = Mi
	if Mi != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
gv:
	aCd = m.G1
	aCe = *(*int32)(unsafe.Add(a, uint32(aCd)+uint32(_consts[279])))
	le = Fn8378(m, aCe)
	a = m.M
	if le == 0 {
		f = b
		g = 1
		h = 646
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = le
	Mj = 0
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
		au = Mj
		av = oP
		aw = oP
		goto h
	}
	Mk = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < Mk {
		goto gw
	}
	Ml = Mk + -1
	*(*int32)(unsafe.Add(a, uint32(le))) = Ml
	if Ml != 0 {
		goto gw
	}
	m.Env.X_Py_Dealloc(m, le)
	a = m.M
gw:
	Mm = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < Mm {
		goto ps
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = Mm + 1
ps:
	aK = Fn8385(m, bb)
	a = m.M
	if aK == 0 {
		te = 646
		p5 = bb
		tf = Mj
		goto ak
	}
	Mn = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < Mn {
		goto gx
	}
	Mo = Mn + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = Mo
	if Mo != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
gx:
	bO = Fn8386(m, aK)
	a = m.M
	if bO == 0 {
		ta = 646
		tb = bb
		tc = aK
		goto al
	}
	vE = m.G1
	Mp = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[70])))
	aCf = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[95])))
	aCg = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[284])))
	aX = Fn8380(m, bO, aK, Mp, Mp, aCf, aCg)
	a = m.M
	if aX == 0 {
		Mq = 0
		U = 646
		V = bb
		W = bO
		X = aK
		Y = Mq
		Z = Mq
		goto e
	}
	if aK == bb {
		goto pt
	}
	Mr = 0
	aCh = m.G1
	aCi = m.Env.PyDict_SetItemString(m, aX, aCh+95045, bb)
	a = m.M
	if !(Mr <= aCi) {
		tn = aX
		to = 646
		tp = bb
		tq = aK
		tr = bO
		ts = Mr
		goto ai
	}
pt:
	Ms = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < Ms {
		goto gy
	}
	Mt = Ms + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = Mt
	if Mt != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
gy:
	oQ = 724
	aCj = m.G1
	aCk = *(*int32)(unsafe.Add(a, uint32(aCj)+uint32(_consts[73])))
	h1 = Fn8378(m, aCk)
	a = m.M
	if h1 == 0 {
		ti = aX
		tj = oQ
		tk = aK
		tl = bO
		goto aj
	}
	aCl = m.G1
	aRS = *(*int64)(unsafe.Add(a, uint32(aCl)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aRS
	lf = Fn8379(m, b+48, 2)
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
	Mu = m.G1
	aCm = *(*int32)(unsafe.Add(a, uint32(Mu)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aCm
	h3 = *(*int32)(unsafe.Add(a, uint32(Mu)+uint32(_consts[285])))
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
	Mv = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < Mv {
		goto pu
	}
	*(*int32)(unsafe.Add(a, uint32(h3))) = Mv + 1
pu:
	h4 = m.Env.PyObject_Vectorcall(m, h1, b+52, int32(-2147483648), h3)
	a = m.M
	Mw = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < Mw {
		goto gz
	}
	Mx = Mw + -1
	*(*int32)(unsafe.Add(a, uint32(lf))) = Mx
	if Mx != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, lf)
	a = m.M
gz:
	My = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < My {
		goto gA
	}
	Mz = My + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = Mz
	if Mz != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
gA:
	MA = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < MA {
		goto gB
	}
	MB = MA + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = MB
	if MB != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
gB:
	if h4 == 0 {
		acw = aX
		acx = oQ
		acy = aK
		acz = bO
		acA = vF
		goto eV
	}
	aCn = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	aCo = m.G9
	aCp = m.G1
	MC = *(*int32)(unsafe.Add(a, uint32(aCp)+uint32(_consts[128])))
	if aCn != aCo {
		goto pv
	}
	aCq = m.Env.PyDict_SetItem(m, aX, MC, h4)
	a = m.M
	MD = aCq
pw:
	if 0 <= MD {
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
	aCr = m.Env.PyObject_SetItem(m, aX, MC, h4)
	a = m.M
	MD = aCr
	goto pw
px:
	ME = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < ME {
		goto gC
	}
	MF = ME + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = MF
	if MF != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
gC:
	MG = 646
	aCs = m.G1
	aCt = *(*int32)(unsafe.Add(a, uint32(aCs)+uint32(_consts[70])))
	h5 = Fn8383(m, bO, aCt, aK, aX)
	a = m.M
	if h5 == 0 {
		oR = 0
		y = aX
		z = MG
		A = oR
		B = aK
		C = bO
		D = oR
		E = oR
		F = oR
		G = oR
		goto c
	}
	aCu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h5)
	a = m.M
	MH = m.G1
	aCv = *(*int32)(unsafe.Add(a, uint32(MH)+uint32(_consts[1])))
	aCw = *(*int32)(unsafe.Add(a, uint32(MH)+uint32(_consts[70])))
	aCx = m.Env.PyDict_SetItem(m, aCv, aCw, h5)
	a = m.M
	if !(0 <= aCx) {
		rU = 0
		y = aX
		z = MG
		A = h5
		B = aK
		C = bO
		D = rU
		E = rU
		F = rU
		G = rU
		goto c
	}
	MI = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < MI {
		goto gD
	}
	MJ = MI + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = MJ
	if MJ != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
gD:
	MK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < MK {
		goto gE
	}
	ML = MK + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ML
	if ML != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
gE:
	MM = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < MM {
		goto gF
	}
	MN = MM + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = MN
	if MN != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
gF:
	MO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < MO {
		goto gG
	}
	MP = MO + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = MP
	if MP != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
gG:
	aCy = m.G1
	aCz = *(*int32)(unsafe.Add(a, uint32(aCy)+uint32(_consts[279])))
	lg = Fn8378(m, aCz)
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
	MQ = *(*int32)(unsafe.Add(a, uint32(lg)))
	if 1073741823 < MQ {
		goto gH
	}
	MR = MQ + -1
	*(*int32)(unsafe.Add(a, uint32(lg))) = MR
	if MR != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, lg)
	a = m.M
gH:
	MS = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < MS {
		goto py
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = MS + 1
py:
	aY = Fn8385(m, bc)
	a = m.M
	if aY == 0 {
		s7 = 727
		p4 = bc
		s8 = 0
		goto am
	}
	MT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < MT {
		goto gI
	}
	MU = MT + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = MU
	if MU != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
gI:
	bY = Fn8386(m, aY)
	a = m.M
	if bY == 0 {
		ti = aY
		tj = 727
		tk = 0
		tl = bc
		goto aj
	}
	vG = m.G1
	MV = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[72])))
	aCA = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[95])))
	aCB = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[286])))
	bd = Fn8380(m, bY, aY, MV, MV, aCA, aCB)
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
	aCC = m.G1
	aCD = m.Env.PyDict_SetItemString(m, bd, aCC+95045, bc)
	a = m.M
	if !(0 <= aCD) {
		bE = aY
		bF = 727
		bG = bd
		bH = bY
		bI = bc
		goto k
	}
pz:
	MW = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < MW {
		goto gJ
	}
	MX = MW + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = MX
	if MX != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
gJ:
	rV = 734
	aCE = m.G1
	aCF = *(*int32)(unsafe.Add(a, uint32(aCE)+uint32(_consts[73])))
	h6 = Fn8378(m, aCF)
	a = m.M
	if h6 != 0 {
		goto nE
	}
	MY = aY
	MZ = rV
	M0 = bd
	M1 = bY
	goto nD
nF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lh
	M2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = M2
	aCH = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(aCH)+uint32(_consts[283])))
	if h8 != 0 {
		goto pA
	}
	Nb = h6
	Nc = lh
pB:
	Nd = 0
	e2 = aY
	e3 = rV
	e4 = Nb
	e5 = bd
	e6 = bY
	e7 = Nc
	e8 = M2
	e9 = Nd
	fa = Nd
	goto A
pC:
	aCI = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	aCJ = m.G9
	aCK = m.G1
	Ne = *(*int32)(unsafe.Add(a, uint32(aCK)+uint32(_consts[128])))
	if aCI != aCJ {
		goto pD
	}
	aCL = m.Env.PyDict_SetItem(m, bd, Ne, h9)
	a = m.M
	Nf = aCL
pE:
	if 0 <= Nf {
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
	M3 = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < M3 {
		goto pG
	}
	*(*int32)(unsafe.Add(a, uint32(h8))) = M3 + 1
pG:
	h9 = m.Env.PyObject_Vectorcall(m, h6, b+52, int32(-2147483648), h8)
	a = m.M
	M4 = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < M4 {
		goto gK
	}
	M5 = M4 + -1
	*(*int32)(unsafe.Add(a, uint32(lh))) = M5
	if M5 != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, lh)
	a = m.M
gK:
	M6 = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < M6 {
		goto gL
	}
	M7 = M6 + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = M7
	if M7 != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
gL:
	M8 = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < M8 {
		goto gM
	}
	M9 = M8 + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = M9
	if M9 != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
gM:
	if h9 != 0 {
		goto pC
	}
	Na = 0
	Nb = Na
	Nc = Na
	goto pB
pD:
	aCM = m.Env.PyObject_SetItem(m, bd, Ne, h9)
	a = m.M
	Nf = aCM
	goto pE
pF:
	Ng = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < Ng {
		goto gN
	}
	Nh = Ng + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = Nh
	if Nh != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
gN:
	aCN = m.G1
	aCO = *(*int32)(unsafe.Add(a, uint32(aCN)+uint32(_consts[72])))
	ia = Fn8383(m, bY, aCO, aY, bd)
	a = m.M
	if ia == 0 {
		xQ = aY
		xR = 727
		xS = bd
		xT = bY
		xU = 0
		goto bk
	}
	aCP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ia)
	a = m.M
	Ni = m.G1
	aCQ = *(*int32)(unsafe.Add(a, uint32(Ni)+uint32(_consts[1])))
	aCR = *(*int32)(unsafe.Add(a, uint32(Ni)+uint32(_consts[72])))
	aCS = m.Env.PyDict_SetItem(m, aCQ, aCR, ia)
	a = m.M
	if !(0 <= aCS) {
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
	Nj = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < Nj {
		goto gO
	}
	Nk = Nj + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = Nk
	if Nk != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
gO:
	Nl = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < Nl {
		goto gP
	}
	Nm = Nl + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = Nm
	if Nm != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
gP:
	Nn = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < Nn {
		goto gQ
	}
	No = Nn + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = No
	if No != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
gQ:
	Np = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Np {
		goto gR
	}
	Nq = Np + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = Nq
	if Nq != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
gR:
	aCT = m.G1
	aCU = *(*int32)(unsafe.Add(a, uint32(aCT)+uint32(_consts[279])))
	li = Fn8378(m, aCU)
	a = m.M
	if li == 0 {
		f = b
		g = 1
		h = 737
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = li
	Nr = 737
	be = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if be == 0 {
		cq = li
		cr = Nr
		goto u
	}
	Ns = *(*int32)(unsafe.Add(a, uint32(li)))
	if 1073741823 < Ns {
		goto gS
	}
	Nt = Ns + -1
	*(*int32)(unsafe.Add(a, uint32(li))) = Nt
	if Nt != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, li)
	a = m.M
gS:
	Nu = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Nu {
		goto pH
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = Nu + 1
pH:
	aL = Fn8385(m, be)
	a = m.M
	if aL == 0 {
		s6 = Nr
		p3 = be
		goto an
	}
	Nv = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Nv {
		goto gT
	}
	Nw = Nv + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = Nw
	if Nw != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
gT:
	bP = Fn8386(m, aL)
	a = m.M
	if bP == 0 {
		eF = 737
		eG = aL
		eH = be
		goto C
	}
	vH = m.G1
	Nx = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[71])))
	aCV = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[95])))
	aCW = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[287])))
	aZ = Fn8380(m, bP, aL, Nx, Nx, aCV, aCW)
	a = m.M
	if aZ == 0 {
		acT = bP
		acU = 737
		acV = aL
		acW = 0
		acX = be
		goto eQ
	}
	if aL == be {
		goto pI
	}
	aCX = m.G1
	aCY = m.Env.PyDict_SetItemString(m, aZ, aCX+95045, be)
	a = m.M
	if !(0 <= aCY) {
		acO = bP
		acP = 737
		acQ = aL
		acR = aZ
		acS = be
		goto eR
	}
pI:
	Ny = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Ny {
		goto gU
	}
	Nz = Ny + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = Nz
	if Nz != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
gU:
	oS = 745
	aCZ = m.G1
	aC0 = *(*int32)(unsafe.Add(a, uint32(aCZ)+uint32(_consts[73])))
	ib = Fn8378(m, aC0)
	a = m.M
	if ib == 0 {
		acC = bP
		acD = oS
		acE = aL
		acF = aZ
		goto eU
	}
	aC1 = m.G1
	aRU = *(*int64)(unsafe.Add(a, uint32(aC1)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aRU
	lj = Fn8379(m, b+48, 2)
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
	NA = m.G1
	aC2 = *(*int32)(unsafe.Add(a, uint32(NA)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC2
	ic = *(*int32)(unsafe.Add(a, uint32(NA)+uint32(_consts[285])))
	if ic == 0 {
		aco = bP
		acp = oS
		acq = aL
		acr = vI
		acs = aZ
		act = lj
		acu = ib
		goto eW
	}
	NB = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < NB {
		goto pJ
	}
	*(*int32)(unsafe.Add(a, uint32(ic))) = NB + 1
pJ:
	id = m.Env.PyObject_Vectorcall(m, ib, b+52, int32(-2147483648), ic)
	a = m.M
	NC = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < NC {
		goto gV
	}
	ND = NC + -1
	*(*int32)(unsafe.Add(a, uint32(lj))) = ND
	if ND != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, lj)
	a = m.M
gV:
	NE = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < NE {
		goto gW
	}
	NF = NE + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = NF
	if NF != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
gW:
	NG = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < NG {
		goto gX
	}
	NH = NG + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = NH
	if NH != 0 {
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
	aC3 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	aC4 = m.G9
	aC5 = m.G1
	NI = *(*int32)(unsafe.Add(a, uint32(aC5)+uint32(_consts[128])))
	if aC3 != aC4 {
		goto pK
	}
	aC6 = m.Env.PyDict_SetItem(m, aZ, NI, id)
	a = m.M
	NJ = aC6
pL:
	if 0 <= NJ {
		goto pM
	}
	ab = bP
	ac = oS
	ad = aL
	ae = id
	af = aZ
	goto f
pK:
	aC7 = m.Env.PyObject_SetItem(m, aZ, NI, id)
	a = m.M
	NJ = aC7
	goto pL
pM:
	NK = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < NK {
		goto gY
	}
	NL = NK + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = NL
	if NL != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
gY:
	aC8 = m.G1
	aC9 = *(*int32)(unsafe.Add(a, uint32(aC8)+uint32(_consts[71])))
	ie = Fn8383(m, bP, aC9, aL, aZ)
	a = m.M
	if ie == 0 {
		acJ = bP
		acK = 737
		acL = aL
		acM = aZ
		acN = 0
		goto eS
	}
	aDa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ie)
	a = m.M
	NM = m.G1
	aDb = *(*int32)(unsafe.Add(a, uint32(NM)+uint32(_consts[1])))
	aDc = *(*int32)(unsafe.Add(a, uint32(NM)+uint32(_consts[71])))
	aDd = m.Env.PyDict_SetItem(m, aDb, aDc, ie)
	a = m.M
	if !(0 <= aDd) {
		ab = bP
		ac = 737
		ad = aL
		ae = ie
		af = aZ
		goto f
	}
	NN = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < NN {
		goto gZ
	}
	NO = NN + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = NO
	if NO != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
gZ:
	NP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < NP {
		goto g0
	}
	NQ = NP + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = NQ
	if NQ != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
g0:
	NR = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < NR {
		goto g1
	}
	NS = NR + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = NS
	if NS != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
g1:
	NT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < NT {
		goto g2
	}
	NU = NT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = NU
	if NU != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
g2:
	aDe = m.G1
	aDf = *(*int32)(unsafe.Add(a, uint32(aDe)+uint32(_consts[279])))
	lk = Fn8378(m, aDf)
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
	NV = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < NV {
		goto g3
	}
	NW = NV + -1
	*(*int32)(unsafe.Add(a, uint32(lk))) = NW
	if NW != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, lk)
	a = m.M
g3:
	NX = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < NX {
		goto pN
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = NX + 1
pN:
	r0 = 748
	a0 = Fn8385(m, bf)
	a = m.M
	if a0 == 0 {
		p1 = bf
		s5 = r0
		goto ao
	}
	NY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < NY {
		goto g4
	}
	NZ = NY + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = NZ
	if NZ != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
g4:
	bZ = Fn8386(m, a0)
	a = m.M
	if bZ == 0 {
		acG = bf
		acH = r0
		acI = a0
		goto eT
	}
	vJ = m.G1
	N0 = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[69])))
	aDg = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[95])))
	aDh = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[288])))
	bg = Fn8380(m, bZ, a0, N0, N0, aDg, aDh)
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
	aDi = m.G1
	aDj = m.Env.PyDict_SetItemString(m, bg, aDi+95045, bf)
	a = m.M
	if aDj < 0 {
		p6 = bf
		p7 = r0
		p8 = bZ
		p9 = a0
		qa = bg
		goto U
	}
pO:
	N1 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < N1 {
		goto g5
	}
	N2 = N1 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = N2
	if N2 != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
g5:
	aDk = m.G1
	aDl = *(*int32)(unsafe.Add(a, uint32(aDk)+uint32(_consts[73])))
	ig = Fn8378(m, aDl)
	a = m.M
	if ig == 0 {
		N3 = 0
		U = 754
		V = bZ
		W = a0
		X = bg
		Y = N3
		Z = N3
		goto e
	}
	aDm = m.G1
	aDn = *(*int32)(unsafe.Add(a, uint32(aDm)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aDn
	ll = Fn8379(m, b+48, 1)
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
	aDo = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(aDo)+uint32(_consts[283])))
	if ih == vK {
		Oc = ig
		Od = ll
		goto pP
	}
	N4 = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < N4 {
		goto pQ
	}
	*(*int32)(unsafe.Add(a, uint32(ih))) = N4 + 1
pQ:
	ii = m.Env.PyObject_Vectorcall(m, ig, b+52, int32(-2147483648), ih)
	a = m.M
	N5 = *(*int32)(unsafe.Add(a, uint32(ll)))
	if 1073741823 < N5 {
		goto g6
	}
	N6 = N5 + -1
	*(*int32)(unsafe.Add(a, uint32(ll))) = N6
	if N6 != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, ll)
	a = m.M
g6:
	N7 = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < N7 {
		goto g7
	}
	N8 = N7 + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = N8
	if N8 != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
g7:
	N9 = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < N9 {
		goto g8
	}
	Oa = N9 + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = Oa
	if Oa != 0 {
		goto g8
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
g8:
	if ii != 0 {
		goto pR
	}
	Ob = 0
	Oc = Ob
	Od = Ob
pP:
	ach = 754
	aci = Oc
	acj = vK
	ack = bZ
	acl = a0
	acm = bg
	acn = Od
	goto eX
pR:
	aDp = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	aDq = m.G9
	aDr = m.G1
	Oe = *(*int32)(unsafe.Add(a, uint32(aDr)+uint32(_consts[128])))
	if aDp != aDq {
		goto pS
	}
	aDs = m.Env.PyDict_SetItem(m, bg, Oe, ii)
	a = m.M
	Of = aDs
pT:
	Og = 0
	if Og <= Of {
		goto pU
	}
	by = ii
	bz = 754
	bA = bZ
	bB = bg
	bC = a0
	bD = Og
	goto l
pS:
	aDt = m.Env.PyObject_SetItem(m, bg, Oe, ii)
	a = m.M
	Of = aDt
	goto pT
pU:
	Oh = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < Oh {
		goto g9
	}
	Oi = Oh + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = Oi
	if Oi != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
g9:
	aDu = m.G1
	aDv = *(*int32)(unsafe.Add(a, uint32(aDu)+uint32(_consts[69])))
	ij = Fn8383(m, bZ, aDv, a0, bg)
	a = m.M
	if ij == 0 {
		Oj = 0
		U = 748
		V = bZ
		W = a0
		X = bg
		Y = Oj
		Z = Oj
		goto e
	}
	aDw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ij)
	a = m.M
	Ok = 0
	Ol = m.G1
	aDx = *(*int32)(unsafe.Add(a, uint32(Ol)+uint32(_consts[1])))
	aDy = *(*int32)(unsafe.Add(a, uint32(Ol)+uint32(_consts[69])))
	aDz = m.Env.PyDict_SetItem(m, aDx, aDy, ij)
	a = m.M
	if !(Ok <= aDz) {
		by = ij
		bz = 748
		bA = bZ
		bB = bg
		bC = a0
		bD = Ok
		goto l
	}
	Om = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < Om {
		goto ha
	}
	On = Om + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = On
	if On != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
ha:
	Oo = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < Oo {
		goto hb
	}
	Op = Oo + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = Op
	if Op != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
hb:
	Oq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < Oq {
		goto hc
	}
	Or = Oq + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = Or
	if Or != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
hc:
	Os = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Os {
		goto hd
	}
	Ot = Os + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = Ot
	if Ot != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
hd:
	aDA = m.G1
	aDB = *(*int32)(unsafe.Add(a, uint32(aDA)+uint32(_consts[279])))
	lm = Fn8378(m, aDB)
	a = m.M
	if lm == 0 {
		f = b
		g = 1
		h = 757
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lm
	Ou = 0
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
		au = Ou
		av = oU
		aw = oU
		goto h
	}
	Ov = *(*int32)(unsafe.Add(a, uint32(lm)))
	if 1073741823 < Ov {
		goto he
	}
	Ow = Ov + -1
	*(*int32)(unsafe.Add(a, uint32(lm))) = Ow
	if Ow != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, lm)
	a = m.M
he:
	Ox = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Ox {
		goto pV
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = Ox + 1
pV:
	aM = Fn8385(m, bh)
	a = m.M
	if aM == 0 {
		te = 757
		p5 = bh
		tf = Ou
		goto ak
	}
	Oy = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Oy {
		goto hf
	}
	Oz = Oy + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = Oz
	if Oz != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
hf:
	bQ = Fn8386(m, aM)
	a = m.M
	if bQ == 0 {
		ta = 757
		tb = bh
		tc = aM
		goto al
	}
	vL = m.G1
	OA = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[290])))
	aDC = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[95])))
	aDD = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[291])))
	a1 = Fn8380(m, bQ, aM, OA, OA, aDC, aDD)
	a = m.M
	if a1 == 0 {
		OB = 0
		U = 757
		V = bh
		W = bQ
		X = aM
		Y = OB
		Z = OB
		goto e
	}
	if aM == bh {
		goto pW
	}
	OC = 0
	aDE = m.G1
	aDF = m.Env.PyDict_SetItemString(m, a1, aDE+95045, bh)
	a = m.M
	if !(OC <= aDF) {
		by = a1
		bz = 757
		bA = bh
		bB = aM
		bC = bQ
		bD = OC
		goto l
	}
pW:
	OD = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < OD {
		goto hg
	}
	OE = OD + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = OE
	if OE != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
hg:
	oV = 764
	aDG = m.G1
	aDH = *(*int32)(unsafe.Add(a, uint32(aDG)+uint32(_consts[73])))
	ik = Fn8378(m, aDH)
	a = m.M
	if ik == 0 {
		eB = a1
		eC = oV
		eD = aM
		eE = bQ
		goto D
	}
	aDI = m.G1
	aDJ = *(*int32)(unsafe.Add(a, uint32(aDI)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aDJ
	ln = Fn8379(m, b+48, 1)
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
	aDK = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(aDK)+uint32(_consts[283])))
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
	OF = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < OF {
		goto pX
	}
	*(*int32)(unsafe.Add(a, uint32(im))) = OF + 1
pX:
	in = m.Env.PyObject_Vectorcall(m, ik, b+52, int32(-2147483648), im)
	a = m.M
	OG = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < OG {
		goto hh
	}
	OH = OG + -1
	*(*int32)(unsafe.Add(a, uint32(ln))) = OH
	if OH != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, ln)
	a = m.M
hh:
	OI = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < OI {
		goto hi
	}
	OJ = OI + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = OJ
	if OJ != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
hi:
	OK = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < OK {
		goto hj
	}
	OL = OK + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = OL
	if OL != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
hj:
	if in == 0 {
		acb = a1
		acc = oV
		acd = aM
		ace = bQ
		acf = vM
		goto eY
	}
	aDL = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	aDM = m.G9
	aDN = m.G1
	OM = *(*int32)(unsafe.Add(a, uint32(aDN)+uint32(_consts[128])))
	if aDL != aDM {
		goto pY
	}
	aDO = m.Env.PyDict_SetItem(m, a1, OM, in)
	a = m.M
	ON = aDO
pZ:
	if 0 <= ON {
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
	aDP = m.Env.PyObject_SetItem(m, a1, OM, in)
	a = m.M
	ON = aDP
	goto pZ
p0:
	OO = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < OO {
		goto hk
	}
	OP = OO + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = OP
	if OP != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
hk:
	OQ = 757
	aDQ = m.G1
	aDR = *(*int32)(unsafe.Add(a, uint32(aDQ)+uint32(_consts[290])))
	io = Fn8383(m, bQ, aDR, aM, a1)
	a = m.M
	if io == 0 {
		s1 = a1
		s2 = OQ
		s3 = aM
		s4 = bQ
		goto ap
	}
	aDS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, io)
	a = m.M
	OR = m.G1
	aDT = *(*int32)(unsafe.Add(a, uint32(OR)+uint32(_consts[1])))
	aDU = *(*int32)(unsafe.Add(a, uint32(OR)+uint32(_consts[290])))
	aDV = m.Env.PyDict_SetItem(m, aDT, aDU, io)
	a = m.M
	if !(0 <= aDV) {
		r2 = 0
		y = a1
		z = OQ
		A = io
		B = aM
		C = bQ
		D = r2
		E = r2
		F = r2
		G = r2
		goto c
	}
	OS = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < OS {
		goto hl
	}
	OT = OS + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = OT
	if OT != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
hl:
	OU = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < OU {
		goto hm
	}
	OV = OU + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = OV
	if OV != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
hm:
	OW = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < OW {
		goto hn
	}
	OX = OW + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = OX
	if OX != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
hn:
	OY = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < OY {
		goto ho
	}
	OZ = OY + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = OZ
	if OZ != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ho:
	aDW = m.G1
	aDX = *(*int32)(unsafe.Add(a, uint32(aDW)+uint32(_consts[229])))
	lo = Fn8378(m, aDX)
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
	O0 = *(*int32)(unsafe.Add(a, uint32(lo)))
	if 1073741823 < O0 {
		goto hp
	}
	O1 = O0 + -1
	*(*int32)(unsafe.Add(a, uint32(lo))) = O1
	if O1 != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, lo)
	a = m.M
hp:
	O2 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < O2 {
		goto p1
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = O2 + 1
p1:
	ax = Fn8385(m, bi)
	a = m.M
	if ax == 0 {
		s7 = 767
		p4 = bi
		s8 = 0
		goto am
	}
	O3 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < O3 {
		goto hq
	}
	O4 = O3 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = O4
	if O4 != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
hq:
	aE = Fn8386(m, ax)
	a = m.M
	if aE == 0 {
		eB = ax
		eC = 767
		eD = 0
		eE = bi
		goto D
	}
	vN = m.G1
	O5 = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[80])))
	aDY = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[95])))
	aDZ = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[293])))
	ai = Fn8380(m, aE, ax, O5, O5, aDY, aDZ)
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
	aD0 = m.G1
	aD1 = m.Env.PyDict_SetItemString(m, ai, aD0+95045, bi)
	a = m.M
	if !(0 <= aD1) {
		ab = ax
		ac = 767
		ad = ai
		ae = aE
		af = bi
		goto f
	}
p2:
	O6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < O6 {
		goto hr
	}
	O7 = O6 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = O7
	if O7 != 0 {
		goto hr
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
hr:
	vO = 0
	r3 = 827
	aD2 = m.G1
	aD3 = *(*int32)(unsafe.Add(a, uint32(aD2)+uint32(_consts[73])))
	ip = Fn8378(m, aD3)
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
	aRV = *(*int64)(unsafe.Add(a, uint32(oW)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aRV
	aD4 = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD4
	aRW = *(*int64)(unsafe.Add(a, uint32(oW)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aRW
	aRX = *(*int64)(unsafe.Add(a, uint32(oW)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = aRX
	aRY = *(*int64)(unsafe.Add(a, uint32(oW)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = aRY
	lp = Fn8379(m, b+48, 9)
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
	aD5 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD5
	vP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vP
	aD6 = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(aD6)+uint32(_consts[299])))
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
	O8 = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < O8 {
		goto p3
	}
	*(*int32)(unsafe.Add(a, uint32(iq))) = O8 + 1
p3:
	ir = m.Env.PyObject_Vectorcall(m, ip, b+52, int32(-2147483648), iq)
	a = m.M
	O9 = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < O9 {
		goto hs
	}
	Pa = O9 + -1
	*(*int32)(unsafe.Add(a, uint32(lp))) = Pa
	if Pa != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, lp)
	a = m.M
hs:
	Pb = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < Pb {
		goto ht
	}
	Pc = Pb + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = Pc
	if Pc != 0 {
		goto ht
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
ht:
	Pd = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < Pd {
		goto hu
	}
	Pe = Pd + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = Pe
	if Pe != 0 {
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
	aD7 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aD8 = m.G9
	aD9 = m.G1
	Pf = *(*int32)(unsafe.Add(a, uint32(aD9)+uint32(_consts[128])))
	if aD7 != aD8 {
		goto p4
	}
	aEa = m.Env.PyDict_SetItem(m, ai, Pf, ir)
	a = m.M
	Pg = aEa
p5:
	if 0 <= Pg {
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
	aEb = m.Env.PyObject_SetItem(m, ai, Pf, ir)
	a = m.M
	Pg = aEb
	goto p5
p6:
	Ph = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < Ph {
		goto hv
	}
	Pi = Ph + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = Pi
	if Pi != 0 {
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
	Pj = m.G1
	aEc = *(*int32)(unsafe.Add(a, uint32(Pj)+uint32(_consts[109])))
	aEd = *(*int32)(unsafe.Add(a, uint32(Pj)+uint32(_consts[137])))
	aEe = m.Env.PyDict_SetItem(m, f5, aEc, aEd)
	a = m.M
	if aEe < 0 {
		goto eZ
	}
	oX = m.G1
	vR = 0
	aEf = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[300])))
	aEg = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[95])))
	aEh = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[1])))
	aEi = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[301])))
	is = Fn8381(m, oX+854944, vR, aEf, vR, aEg, aEh, aEi)
	a = m.M
	if is == vR {
		goto eZ
	}
	aEj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, is)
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
	aEk = m.G1
	aEl = *(*int32)(unsafe.Add(a, uint32(aEk)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = is
	it = Fn8382(m, aEl, b+52, -2147483647)
	a = m.M
	Pk = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < Pk {
		goto hw
	}
	Pl = Pk + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = Pl
	if Pl != 0 {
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
	aEm = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aEn = m.G9
	aEo = m.G1
	Pm = *(*int32)(unsafe.Add(a, uint32(aEo)+uint32(_consts[149])))
	if aEm != aEn {
		goto p7
	}
	aEp = m.Env.PyDict_SetItem(m, ai, Pm, it)
	a = m.M
	Pn = aEp
p8:
	if 0 <= Pn {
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
	aEq = m.Env.PyObject_SetItem(m, ai, Pm, it)
	a = m.M
	Pn = aEq
	goto p8
p9:
	Po = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < Po {
		goto hx
	}
	Pp = Po + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = Pp
	if Pp != 0 {
		goto hx
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
hx:
	aEr = m.G1
	aEs = *(*int32)(unsafe.Add(a, uint32(aEr)+uint32(_consts[80])))
	iu = Fn8383(m, aE, aEs, ax, ai)
	a = m.M
	if iu == 0 {
		jJ = ax
		jK = 767
		jL = ai
		jM = aE
		jN = 0
		goto O
	}
	aEt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iu)
	a = m.M
	Pq = m.G1
	aEu = *(*int32)(unsafe.Add(a, uint32(Pq)+uint32(_consts[1])))
	aEv = *(*int32)(unsafe.Add(a, uint32(Pq)+uint32(_consts[80])))
	aEw = m.Env.PyDict_SetItem(m, aEu, aEv, iu)
	a = m.M
	if !(0 <= aEw) {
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
	Pr = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < Pr {
		goto hy
	}
	Ps = Pr + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = Ps
	if Ps != 0 {
		goto hy
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
hy:
	Pt = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < Pt {
		goto hz
	}
	Pu = Pt + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = Pu
	if Pu != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
hz:
	Pv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < Pv {
		goto hA
	}
	Pw = Pv + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = Pw
	if Pw != 0 {
		goto hA
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
hA:
	Px = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < Px {
		goto hB
	}
	Py = Px + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = Py
	if Py != 0 {
		goto hB
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
hB:
	aEx = m.G1
	aEy = *(*int32)(unsafe.Add(a, uint32(aEx)+uint32(_consts[279])))
	lq = Fn8378(m, aEy)
	a = m.M
	if lq == 0 {
		f = b
		g = 1
		h = 848
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lq
	Pz = 848
	bj = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bj == 0 {
		qf = lq
		qg = Pz
		goto T
	}
	PA = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < PA {
		goto hC
	}
	PB = PA + -1
	*(*int32)(unsafe.Add(a, uint32(lq))) = PB
	if PB != 0 {
		goto hC
	}
	m.Env.X_Py_Dealloc(m, lq)
	a = m.M
hC:
	PC = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < PC {
		goto qa
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = PC + 1
qa:
	ay = Fn8385(m, bj)
	a = m.M
	if ay == 0 {
		s6 = Pz
		p3 = bj
		goto an
	}
	PD = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < PD {
		goto hD
	}
	PE = PD + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = PE
	if PE != 0 {
		goto hD
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
hD:
	aF = Fn8386(m, ay)
	a = m.M
	if aF == 0 {
		eF = 848
		eG = ay
		eH = bj
		goto C
	}
	vS = m.G1
	PF = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[81])))
	aEz = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[95])))
	aEA = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[302])))
	aj = Fn8380(m, aF, ay, PF, PF, aEz, aEA)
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
	aEB = m.G1
	aEC = m.Env.PyDict_SetItemString(m, aj, aEB+95045, bj)
	a = m.M
	if !(0 <= aEC) {
		ab = aF
		ac = 848
		ad = ay
		ae = bj
		af = aj
		goto f
	}
qb:
	PG = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < PG {
		goto hE
	}
	PH = PG + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = PH
	if PH != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
hE:
	vT = 0
	r8 = 856
	aED = m.G1
	aEE = *(*int32)(unsafe.Add(a, uint32(aED)+uint32(_consts[73])))
	iv = Fn8378(m, aEE)
	a = m.M
	if iv == vT {
		ab0 = aF
		ab1 = r8
		ab2 = vT
		ab3 = ay
		ab4 = aj
		goto e1
	}
	PI = m.G1
	aEF = *(*int32)(unsafe.Add(a, uint32(PI)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aEF
	aRZ = *(*int64)(unsafe.Add(a, uint32(PI)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = base.I64_rotl(aRZ, int64(32))
	lr = Fn8379(m, b+48, 3)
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
	aEG = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aEG
	sa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sa
	aEH = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(aEH)+uint32(_consts[299])))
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
	PJ = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < PJ {
		goto qc
	}
	*(*int32)(unsafe.Add(a, uint32(iw))) = PJ + 1
qc:
	ix = m.Env.PyObject_Vectorcall(m, iv, b+52, int32(-2147483648), iw)
	a = m.M
	PK = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < PK {
		goto hF
	}
	PL = PK + -1
	*(*int32)(unsafe.Add(a, uint32(lr))) = PL
	if PL != 0 {
		goto hF
	}
	m.Env.X_Py_Dealloc(m, lr)
	a = m.M
hF:
	PM = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < PM {
		goto hG
	}
	PN = PM + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = PN
	if PN != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
hG:
	PO = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < PO {
		goto hH
	}
	PP = PO + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = PP
	if PP != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
hH:
	if ix == 0 {
		abU = aF
		abV = r8
		abW = ay
		abX = sa
		abY = aj
		goto e2
	}
	aEI = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	aEJ = m.G9
	aEK = m.G1
	PQ = *(*int32)(unsafe.Add(a, uint32(aEK)+uint32(_consts[128])))
	if aEI != aEJ {
		goto qd
	}
	aEL = m.Env.PyDict_SetItem(m, aj, PQ, ix)
	a = m.M
	PR = aEL
qe:
	if 0 <= PR {
		goto qf
	}
	ab = aF
	ac = r8
	ad = ay
	ae = ix
	af = aj
	goto f
qd:
	aEM = m.Env.PyObject_SetItem(m, aj, PQ, ix)
	a = m.M
	PR = aEM
	goto qe
qf:
	PS = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < PS {
		goto hI
	}
	PT = PS + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = PT
	if PT != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
hI:
	sb = 865
	f6 = m.Env.PyDict_New(m)
	a = m.M
	if f6 == 0 {
		PU = 0
		by = aF
		bz = sb
		bA = ay
		bB = PU
		bC = aj
		bD = PU
		goto l
	}
	PV = m.G1
	aEN = *(*int32)(unsafe.Add(a, uint32(PV)+uint32(_consts[109])))
	aEO = *(*int32)(unsafe.Add(a, uint32(PV)+uint32(_consts[137])))
	aEP = m.Env.PyDict_SetItem(m, f6, aEN, aEO)
	a = m.M
	if aEP < 0 {
		goto e3
	}
	oZ = m.G1
	vU = 0
	aEQ = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[305])))
	aER = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[95])))
	aES = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[1])))
	aET = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[306])))
	iy = Fn8381(m, oZ+854960, vU, aEQ, vU, aER, aES, aET)
	a = m.M
	if iy == vU {
		goto e3
	}
	aEU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iy)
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
	aEV = m.G1
	aEW = *(*int32)(unsafe.Add(a, uint32(aEV)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iy
	iz = Fn8382(m, aEW, b+52, -2147483647)
	a = m.M
	PW = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < PW {
		goto hJ
	}
	PX = PW + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = PX
	if PX != 0 {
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
	aEX = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	aEY = m.G9
	aEZ = m.G1
	PY = *(*int32)(unsafe.Add(a, uint32(aEZ)+uint32(_consts[149])))
	if aEX != aEY {
		goto qg
	}
	aE0 = m.Env.PyDict_SetItem(m, aj, PY, iz)
	a = m.M
	PZ = aE0
qh:
	if 0 <= PZ {
		goto qi
	}
	ab = aF
	ac = sb
	ad = ay
	ae = iz
	af = aj
	goto f
qg:
	aE1 = m.Env.PyObject_SetItem(m, aj, PY, iz)
	a = m.M
	PZ = aE1
	goto qh
qi:
	P0 = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < P0 {
		goto hK
	}
	P1 = P0 + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = P1
	if P1 != 0 {
		goto hK
	}
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
hK:
	aE2 = m.G1
	aE3 = *(*int32)(unsafe.Add(a, uint32(aE2)+uint32(_consts[81])))
	iA = Fn8383(m, aF, aE3, ay, aj)
	a = m.M
	if iA == 0 {
		P2 = 0
		by = aF
		bz = 848
		bA = ay
		bB = P2
		bC = aj
		bD = P2
		goto l
	}
	aE4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iA)
	a = m.M
	P3 = m.G1
	aE5 = *(*int32)(unsafe.Add(a, uint32(P3)+uint32(_consts[1])))
	aE6 = *(*int32)(unsafe.Add(a, uint32(P3)+uint32(_consts[81])))
	aE7 = m.Env.PyDict_SetItem(m, aE5, aE6, iA)
	a = m.M
	if !(0 <= aE7) {
		ab = aF
		ac = 848
		ad = ay
		ae = iA
		af = aj
		goto f
	}
	P4 = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < P4 {
		goto hL
	}
	P5 = P4 + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = P5
	if P5 != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
hL:
	P6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < P6 {
		goto hM
	}
	P7 = P6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = P7
	if P7 != 0 {
		goto hM
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
hM:
	P8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < P8 {
		goto hN
	}
	P9 = P8 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = P9
	if P9 != 0 {
		goto hN
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
hN:
	Qa = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < Qa {
		goto hO
	}
	Qb = Qa + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = Qb
	if Qb != 0 {
		goto hO
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
hO:
	aE8 = m.G1
	aE9 = *(*int32)(unsafe.Add(a, uint32(aE8)+uint32(_consts[279])))
	ls = Fn8378(m, aE9)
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
	Qc = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < Qc {
		goto hP
	}
	Qd = Qc + -1
	*(*int32)(unsafe.Add(a, uint32(ls))) = Qd
	if Qd != 0 {
		goto hP
	}
	m.Env.X_Py_Dealloc(m, ls)
	a = m.M
hP:
	Qe = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < Qe {
		goto qj
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = Qe + 1
qj:
	sc = 871
	a2 = Fn8385(m, bk)
	a = m.M
	if a2 == 0 {
		p1 = bk
		s5 = sc
		goto ao
	}
	Qf = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < Qf {
		goto hQ
	}
	Qg = Qf + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = Qg
	if Qg != 0 {
		goto hQ
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
hQ:
	b0 = Fn8386(m, a2)
	a = m.M
	if b0 == 0 {
		w6 = bk
		w7 = sc
		w8 = a2
		goto bq
	}
	vV = m.G1
	Qh = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[82])))
	aFa = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[95])))
	aFb = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[307])))
	bl = Fn8380(m, b0, a2, Qh, Qh, aFa, aFb)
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
	aFc = m.G1
	aFd = m.Env.PyDict_SetItemString(m, bl, aFc+95045, bk)
	a = m.M
	if aFd < 0 {
		p6 = bk
		p7 = sc
		p8 = b0
		p9 = a2
		qa = bl
		goto U
	}
qk:
	Qi = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < Qi {
		goto hR
	}
	Qj = Qi + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = Qj
	if Qj != 0 {
		goto hR
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
hR:
	Qk = 0
	aFe = m.G1
	aFf = *(*int32)(unsafe.Add(a, uint32(aFe)+uint32(_consts[73])))
	iB = Fn8378(m, aFf)
	a = m.M
	if iB == 0 {
		U = 879
		V = b0
		W = a2
		X = bl
		Y = 0
		Z = Qk
		goto e
	}
	aFg = m.G1
	aR0 = *(*int64)(unsafe.Add(a, uint32(aFg)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR0
	lt = Fn8379(m, b+48, 2)
	a = m.M
	if lt == 0 {
		xI = 879
		xJ = b0
		xK = a2
		xL = iB
		xM = bl
		xN = 0
		xO = Qk
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lt
	vW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vW
	aFh = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(aFh)+uint32(_consts[283])))
	if iC == vW {
		Qt = lt
		Qu = iB
		goto ql
	}
	Ql = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < Ql {
		goto qm
	}
	*(*int32)(unsafe.Add(a, uint32(iC))) = Ql + 1
qm:
	iD = m.Env.PyObject_Vectorcall(m, iB, b+52, int32(-2147483648), iC)
	a = m.M
	Qm = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < Qm {
		goto hS
	}
	Qn = Qm + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = Qn
	if Qn != 0 {
		goto hS
	}
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
hS:
	Qo = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < Qo {
		goto hT
	}
	Qp = Qo + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = Qp
	if Qp != 0 {
		goto hT
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
hT:
	Qq = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < Qq {
		goto hU
	}
	Qr = Qq + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = Qr
	if Qr != 0 {
		goto hU
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
hU:
	if iD != 0 {
		goto qn
	}
	Qs = 0
	Qt = Qs
	Qu = Qs
ql:
	sd = 0
	tE = b
	tF = e
	tG = 879
	tH = sd
	tI = Qt
	tJ = sd
	tK = b0
	tL = a2
	tM = Qu
	tN = sd
	tO = bl
	tP = sd
	tQ = vW
	goto cu
qn:
	aFi = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	aFj = m.G9
	aFk = m.G1
	Qv = *(*int32)(unsafe.Add(a, uint32(aFk)+uint32(_consts[128])))
	if aFi != aFj {
		goto qo
	}
	aFl = m.Env.PyDict_SetItem(m, bl, Qv, iD)
	a = m.M
	Qw = aFl
qp:
	Qx = 0
	if Qx <= Qw {
		goto qq
	}
	by = iD
	bz = 879
	bA = b0
	bB = bl
	bC = a2
	bD = Qx
	goto l
qo:
	aFm = m.Env.PyObject_SetItem(m, bl, Qv, iD)
	a = m.M
	Qw = aFm
	goto qp
qq:
	Qy = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < Qy {
		goto hV
	}
	Qz = Qy + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = Qz
	if Qz != 0 {
		goto hV
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
hV:
	aFn = m.G1
	aFo = *(*int32)(unsafe.Add(a, uint32(aFn)+uint32(_consts[82])))
	iE = Fn8383(m, b0, aFo, a2, bl)
	a = m.M
	if iE == 0 {
		QA = 0
		U = 871
		V = b0
		W = a2
		X = bl
		Y = QA
		Z = QA
		goto e
	}
	aFp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iE)
	a = m.M
	QB = 0
	QC = m.G1
	aFq = *(*int32)(unsafe.Add(a, uint32(QC)+uint32(_consts[1])))
	aFr = *(*int32)(unsafe.Add(a, uint32(QC)+uint32(_consts[82])))
	aFs = m.Env.PyDict_SetItem(m, aFq, aFr, iE)
	a = m.M
	if !(QB <= aFs) {
		by = iE
		bz = 871
		bA = b0
		bB = bl
		bC = a2
		bD = QB
		goto l
	}
	QD = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < QD {
		goto hW
	}
	QE = QD + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = QE
	if QE != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
hW:
	QF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < QF {
		goto hX
	}
	QG = QF + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = QG
	if QG != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
hX:
	QH = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < QH {
		goto hY
	}
	QI = QH + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = QI
	if QI != 0 {
		goto hY
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
hY:
	QJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < QJ {
		goto hZ
	}
	QK = QJ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = QK
	if QK != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
hZ:
	aFt = m.G1
	aFu = *(*int32)(unsafe.Add(a, uint32(aFt)+uint32(_consts[279])))
	lu = Fn8378(m, aFu)
	a = m.M
	if lu == 0 {
		f = b
		g = 1
		h = 882
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lu
	QL = 0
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
		au = QL
		av = o1
		aw = o1
		goto h
	}
	QM = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < QM {
		goto h0
	}
	QN = QM + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = QN
	if QN != 0 {
		goto h0
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
h0:
	QO = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < QO {
		goto qr
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = QO + 1
qr:
	az = Fn8385(m, bm)
	a = m.M
	if az == 0 {
		te = 882
		p5 = bm
		tf = QL
		goto ak
	}
	QP = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < QP {
		goto h1
	}
	QQ = QP + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = QQ
	if QQ != 0 {
		goto h1
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
h1:
	aG = Fn8386(m, az)
	a = m.M
	if aG == 0 {
		ta = 882
		tb = bm
		tc = az
		goto al
	}
	vX = m.G1
	QR = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[83])))
	aFv = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[95])))
	aFw = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[309])))
	ak = Fn8380(m, aG, az, QR, QR, aFv, aFw)
	a = m.M
	if ak == 0 {
		QS = 0
		U = 882
		V = bm
		W = aG
		X = az
		Y = QS
		Z = QS
		goto e
	}
	if az == bm {
		goto qs
	}
	QT = 0
	aFx = m.G1
	aFy = m.Env.PyDict_SetItemString(m, ak, aFx+95045, bm)
	a = m.M
	if !(QT <= aFy) {
		by = ak
		bz = 882
		bA = bm
		bB = az
		bC = aG
		bD = QT
		goto l
	}
qs:
	QU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < QU {
		goto h2
	}
	QV = QU + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = QV
	if QV != 0 {
		goto h2
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
h2:
	vY = 0
	se = 890
	aFz = m.G1
	aFA = *(*int32)(unsafe.Add(a, uint32(aFz)+uint32(_consts[73])))
	iF = Fn8378(m, aFA)
	a = m.M
	if iF == vY {
		abP = ak
		abQ = se
		abR = az
		abS = aG
		abT = vY
		goto e4
	}
	aFB = m.G1
	aR1 = *(*int64)(unsafe.Add(a, uint32(aFB)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR1
	lv = Fn8379(m, b+48, 2)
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
	aFC = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aFC
	sf = m.G1
	aFD = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aFD
	aFE = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aFE
	aFF = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aFF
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
	QW = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < QW {
		goto qt
	}
	*(*int32)(unsafe.Add(a, uint32(iG))) = QW + 1
qt:
	iH = m.Env.PyObject_Vectorcall(m, iF, b+48|4, int32(-2147483648), iG)
	a = m.M
	QX = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < QX {
		goto h3
	}
	QY = QX + -1
	*(*int32)(unsafe.Add(a, uint32(lv))) = QY
	if QY != 0 {
		goto h3
	}
	m.Env.X_Py_Dealloc(m, lv)
	a = m.M
h3:
	QZ = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < QZ {
		goto h4
	}
	Q0 = QZ + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = Q0
	if Q0 != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
h4:
	Q1 = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < Q1 {
		goto h5
	}
	Q2 = Q1 + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = Q2
	if Q2 != 0 {
		goto h5
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
h5:
	if iH == 0 {
		acb = ak
		acc = se
		acd = az
		ace = aG
		acf = vZ
		goto eY
	}
	aFG = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aFH = m.G9
	aFI = m.G1
	Q3 = *(*int32)(unsafe.Add(a, uint32(aFI)+uint32(_consts[128])))
	if aFG != aFH {
		goto qu
	}
	aFJ = m.Env.PyDict_SetItem(m, ak, Q3, iH)
	a = m.M
	Q4 = aFJ
qv:
	if 0 <= Q4 {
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
	aFK = m.Env.PyObject_SetItem(m, ak, Q3, iH)
	a = m.M
	Q4 = aFK
	goto qv
qw:
	Q5 = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < Q5 {
		goto h6
	}
	Q6 = Q5 + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = Q6
	if Q6 != 0 {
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
	Q7 = m.G1
	aFL = *(*int32)(unsafe.Add(a, uint32(Q7)+uint32(_consts[109])))
	aFM = *(*int32)(unsafe.Add(a, uint32(Q7)+uint32(_consts[137])))
	aFN = m.Env.PyDict_SetItem(m, f7, aFL, aFM)
	a = m.M
	if aFN < 0 {
		goto e5
	}
	o2 = m.G1
	v0 = 0
	aFO = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[314])))
	aFP = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[95])))
	aFQ = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[1])))
	aFR = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[315])))
	iI = Fn8381(m, o2+854976, v0, aFO, v0, aFP, aFQ, aFR)
	a = m.M
	if iI == v0 {
		goto e5
	}
	aFS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iI)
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
	aFT = m.G1
	aFU = *(*int32)(unsafe.Add(a, uint32(aFT)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iI
	iJ = Fn8382(m, aFU, b+52, -2147483647)
	a = m.M
	Q8 = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < Q8 {
		goto h7
	}
	Q9 = Q8 + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = Q9
	if Q9 != 0 {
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
	aFV = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aFW = m.G9
	aFX = m.G1
	Ra = *(*int32)(unsafe.Add(a, uint32(aFX)+uint32(_consts[149])))
	if aFV != aFW {
		goto qx
	}
	aFY = m.Env.PyDict_SetItem(m, ak, Ra, iJ)
	a = m.M
	Rb = aFY
qy:
	if 0 <= Rb {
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
	aFZ = m.Env.PyObject_SetItem(m, ak, Ra, iJ)
	a = m.M
	Rb = aFZ
	goto qy
qz:
	Rc = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < Rc {
		goto h8
	}
	Rd = Rc + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = Rd
	if Rd != 0 {
		goto h8
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
h8:
	Re = 882
	aF0 = m.G1
	aF1 = *(*int32)(unsafe.Add(a, uint32(aF0)+uint32(_consts[83])))
	iK = Fn8383(m, aG, aF1, az, ak)
	a = m.M
	if iK == 0 {
		s1 = ak
		s2 = Re
		s3 = az
		s4 = aG
		goto ap
	}
	aF2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iK)
	a = m.M
	Rf = m.G1
	aF3 = *(*int32)(unsafe.Add(a, uint32(Rf)+uint32(_consts[1])))
	aF4 = *(*int32)(unsafe.Add(a, uint32(Rf)+uint32(_consts[83])))
	aF5 = m.Env.PyDict_SetItem(m, aF3, aF4, iK)
	a = m.M
	if !(0 <= aF5) {
		sj = 0
		y = ak
		z = Re
		A = iK
		B = az
		C = aG
		D = sj
		E = sj
		F = sj
		G = sj
		goto c
	}
	Rg = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < Rg {
		goto h9
	}
	Rh = Rg + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = Rh
	if Rh != 0 {
		goto h9
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
h9:
	Ri = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < Ri {
		goto ia
	}
	Rj = Ri + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = Rj
	if Rj != 0 {
		goto ia
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ia:
	Rk = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < Rk {
		goto ib
	}
	Rl = Rk + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = Rl
	if Rl != 0 {
		goto ib
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ib:
	Rm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < Rm {
		goto ic
	}
	Rn = Rm + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = Rn
	if Rn != 0 {
		goto ic
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ic:
	aF6 = m.G1
	aF7 = *(*int32)(unsafe.Add(a, uint32(aF6)+uint32(_consts[229])))
	lw = Fn8378(m, aF7)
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
	Ro = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < Ro {
		goto id
	}
	Rp = Ro + -1
	*(*int32)(unsafe.Add(a, uint32(lw))) = Rp
	if Rp != 0 {
		goto id
	}
	m.Env.X_Py_Dealloc(m, lw)
	a = m.M
id:
	Rq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < Rq {
		goto qA
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = Rq + 1
qA:
	a3 = Fn8385(m, bn)
	a = m.M
	if a3 == 0 {
		s7 = 904
		p4 = bn
		s8 = 0
		goto am
	}
	Rr = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < Rr {
		goto ie
	}
	Rs = Rr + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = Rs
	if Rs != 0 {
		goto ie
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ie:
	b1 = Fn8386(m, a3)
	a = m.M
	if b1 == 0 {
		eB = a3
		eC = 904
		eD = 0
		eE = bn
		goto D
	}
	v1 = m.G1
	Rt = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[84])))
	aF8 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[95])))
	aF9 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[316])))
	bo = Fn8380(m, b1, a3, Rt, Rt, aF8, aF9)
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
	aGa = m.G1
	aGb = m.Env.PyDict_SetItemString(m, bo, aGa+95045, bn)
	a = m.M
	if !(0 <= aGb) {
		ab = a3
		ac = 904
		ad = bo
		ae = b1
		af = bn
		goto f
	}
qB:
	Ru = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < Ru {
		goto ig
	}
	Rv = Ru + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = Rv
	if Rv != 0 {
		goto ig
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ig:
	sk = 930
	aGc = m.G1
	aGd = *(*int32)(unsafe.Add(a, uint32(aGc)+uint32(_consts[73])))
	iL = Fn8378(m, aGd)
	a = m.M
	if iL == 0 {
		lW = a3
		lX = sk
		lY = bo
		lZ = b1
		goto Q
	}
	Rw = m.G1
	aGe = *(*int32)(unsafe.Add(a, uint32(Rw)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aGe
	aGf = *(*int32)(unsafe.Add(a, uint32(Rw)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aGf
	lx = Fn8379(m, b+48, 2)
	a = m.M
	if lx == 0 {
		ab5 = a3
		ab6 = sk
		ab7 = bo
		ab8 = b1
		ab9 = iL
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lx
	Rx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Rx
	Ry = m.G1
	aGg = *(*int32)(unsafe.Add(a, uint32(Ry)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aGg
	iM = *(*int32)(unsafe.Add(a, uint32(Ry)+uint32(_consts[319])))
	if iM != 0 {
		goto qC
	}
	RH = lx
	RI = iL
qD:
	v2 = 0
	gJ = a3
	gK = sk
	gL = RH
	gM = bo
	gN = b1
	gO = v2
	gP = RI
	gQ = Rx
	gR = v2
	gS = v2
	goto H
qE:
	aGh = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	aGi = m.G9
	aGj = m.G1
	RJ = *(*int32)(unsafe.Add(a, uint32(aGj)+uint32(_consts[128])))
	if aGh != aGi {
		goto qF
	}
	aGk = m.Env.PyDict_SetItem(m, bo, RJ, iN)
	a = m.M
	RK = aGk
qG:
	if 0 <= RK {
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
	Rz = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < Rz {
		goto qI
	}
	*(*int32)(unsafe.Add(a, uint32(iM))) = Rz + 1
qI:
	iN = m.Env.PyObject_Vectorcall(m, iL, b+52, int32(-2147483648), iM)
	a = m.M
	RA = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < RA {
		goto ih
	}
	RB = RA + -1
	*(*int32)(unsafe.Add(a, uint32(lx))) = RB
	if RB != 0 {
		goto ih
	}
	m.Env.X_Py_Dealloc(m, lx)
	a = m.M
ih:
	RC = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < RC {
		goto ii
	}
	RD = RC + -1
	*(*int32)(unsafe.Add(a, uint32(iM))) = RD
	if RD != 0 {
		goto ii
	}
	m.Env.X_Py_Dealloc(m, iM)
	a = m.M
ii:
	RE = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < RE {
		goto ij
	}
	RF = RE + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = RF
	if RF != 0 {
		goto ij
	}
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
ij:
	if iN != 0 {
		goto qE
	}
	RG = 0
	RH = RG
	RI = RG
	goto qD
qF:
	aGl = m.Env.PyObject_SetItem(m, bo, RJ, iN)
	a = m.M
	RK = aGl
	goto qG
qH:
	RL = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < RL {
		goto ik
	}
	RM = RL + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = RM
	if RM != 0 {
		goto ik
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
ik:
	aGm = m.G1
	aGn = *(*int32)(unsafe.Add(a, uint32(aGm)+uint32(_consts[84])))
	iO = Fn8383(m, b1, aGn, a3, bo)
	a = m.M
	if iO == 0 {
		jJ = a3
		jK = 904
		jL = bo
		jM = b1
		jN = 0
		goto O
	}
	aGo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iO)
	a = m.M
	RN = m.G1
	aGp = *(*int32)(unsafe.Add(a, uint32(RN)+uint32(_consts[1])))
	aGq = *(*int32)(unsafe.Add(a, uint32(RN)+uint32(_consts[84])))
	aGr = m.Env.PyDict_SetItem(m, aGp, aGq, iO)
	a = m.M
	if !(0 <= aGr) {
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
	RO = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < RO {
		goto il
	}
	RP = RO + -1
	*(*int32)(unsafe.Add(a, uint32(iO))) = RP
	if RP != 0 {
		goto il
	}
	m.Env.X_Py_Dealloc(m, iO)
	a = m.M
il:
	RQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < RQ {
		goto im
	}
	RR = RQ + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = RR
	if RR != 0 {
		goto im
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
im:
	RS = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < RS {
		goto in
	}
	RT = RS + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = RT
	if RT != 0 {
		goto in
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
in:
	RU = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < RU {
		goto io
	}
	RV = RU + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = RV
	if RV != 0 {
		goto io
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
io:
	aGs = m.G1
	aGt = *(*int32)(unsafe.Add(a, uint32(aGs)+uint32(_consts[279])))
	ly = Fn8378(m, aGt)
	a = m.M
	if ly == 0 {
		f = b
		g = 1
		h = 933
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ly
	RW = 933
	bp = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bp == 0 {
		qf = ly
		qg = RW
		goto T
	}
	RX = *(*int32)(unsafe.Add(a, uint32(ly)))
	if 1073741823 < RX {
		goto ip
	}
	RY = RX + -1
	*(*int32)(unsafe.Add(a, uint32(ly))) = RY
	if RY != 0 {
		goto ip
	}
	m.Env.X_Py_Dealloc(m, ly)
	a = m.M
ip:
	RZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < RZ {
		goto qJ
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = RZ + 1
qJ:
	aN = Fn8385(m, bp)
	a = m.M
	if aN == 0 {
		s6 = RW
		p3 = bp
		goto an
	}
	R0 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < R0 {
		goto iq
	}
	R1 = R0 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = R1
	if R1 != 0 {
		goto iq
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
iq:
	bR = Fn8386(m, aN)
	a = m.M
	if bR == 0 {
		eF = 933
		eG = aN
		eH = bp
		goto C
	}
	v3 = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[85])))
	aGu = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[95])))
	aGv = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[320])))
	a4 = Fn8380(m, bR, aN, R2, R2, aGu, aGv)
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
	aGw = m.G1
	aGx = m.Env.PyDict_SetItemString(m, a4, aGw+95045, bp)
	a = m.M
	if !(0 <= aGx) {
		ab = bR
		ac = 933
		ad = aN
		ae = bp
		af = a4
		goto f
	}
qK:
	R3 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < R3 {
		goto ir
	}
	R4 = R3 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = R4
	if R4 != 0 {
		goto ir
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ir:
	o4 = 941
	aGy = m.G1
	aGz = *(*int32)(unsafe.Add(a, uint32(aGy)+uint32(_consts[73])))
	iP = Fn8378(m, aGz)
	a = m.M
	if iP == 0 {
		l1 = bR
		l2 = o4
		l3 = aN
		l4 = a4
		goto P
	}
	aGA = m.G1
	aGB = *(*int32)(unsafe.Add(a, uint32(aGA)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aGB
	lz = Fn8379(m, b+48, 1)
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
	aGC = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aGC
	aGD = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aGD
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
	R5 = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < R5 {
		goto qL
	}
	*(*int32)(unsafe.Add(a, uint32(iQ))) = R5 + 1
qL:
	iR = m.Env.PyObject_Vectorcall(m, iP, b+48|4, int32(-2147483648), iQ)
	a = m.M
	R6 = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < R6 {
		goto is
	}
	R7 = R6 + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = R7
	if R7 != 0 {
		goto is
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
is:
	R8 = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < R8 {
		goto it
	}
	R9 = R8 + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = R9
	if R9 != 0 {
		goto it
	}
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
it:
	Sa = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < Sa {
		goto iu
	}
	Sb = Sa + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = Sb
	if Sb != 0 {
		goto iu
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
iu:
	if iR == 0 {
		abU = bR
		abV = o4
		abW = aN
		abX = v4
		abY = a4
		goto e2
	}
	aGE = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	aGF = m.G9
	aGG = m.G1
	Sc = *(*int32)(unsafe.Add(a, uint32(aGG)+uint32(_consts[128])))
	if aGE != aGF {
		goto qM
	}
	aGH = m.Env.PyDict_SetItem(m, a4, Sc, iR)
	a = m.M
	Sd = aGH
qN:
	if 0 <= Sd {
		goto qO
	}
	ab = bR
	ac = o4
	ad = aN
	ae = iR
	af = a4
	goto f
qM:
	aGI = m.Env.PyObject_SetItem(m, a4, Sc, iR)
	a = m.M
	Sd = aGI
	goto qN
qO:
	Se = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < Se {
		goto iv
	}
	Sf = Se + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = Sf
	if Sf != 0 {
		goto iv
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
iv:
	aGJ = m.G1
	aGK = *(*int32)(unsafe.Add(a, uint32(aGJ)+uint32(_consts[85])))
	iS = Fn8383(m, bR, aGK, aN, a4)
	a = m.M
	if iS == 0 {
		Sg = 0
		by = bR
		bz = 933
		bA = aN
		bB = Sg
		bC = a4
		bD = Sg
		goto l
	}
	aGL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iS)
	a = m.M
	Sh = m.G1
	aGM = *(*int32)(unsafe.Add(a, uint32(Sh)+uint32(_consts[1])))
	aGN = *(*int32)(unsafe.Add(a, uint32(Sh)+uint32(_consts[85])))
	aGO = m.Env.PyDict_SetItem(m, aGM, aGN, iS)
	a = m.M
	if !(0 <= aGO) {
		ab = bR
		ac = 933
		ad = aN
		ae = iS
		af = a4
		goto f
	}
	Si = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < Si {
		goto iw
	}
	Sj = Si + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = Sj
	if Sj != 0 {
		goto iw
	}
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
iw:
	Sk = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Sk {
		goto ix
	}
	Sl = Sk + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = Sl
	if Sl != 0 {
		goto ix
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ix:
	Sm = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Sm {
		goto iy
	}
	Sn = Sm + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = Sn
	if Sn != 0 {
		goto iy
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
iy:
	So = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < So {
		goto iz
	}
	Sp = So + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = Sp
	if Sp != 0 {
		goto iz
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
iz:
	aGP = m.G1
	aGQ = *(*int32)(unsafe.Add(a, uint32(aGP)+uint32(_consts[229])))
	lA = Fn8378(m, aGQ)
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
	Sq = *(*int32)(unsafe.Add(a, uint32(lA)))
	if 1073741823 < Sq {
		goto iA
	}
	Sr = Sq + -1
	*(*int32)(unsafe.Add(a, uint32(lA))) = Sr
	if Sr != 0 {
		goto iA
	}
	m.Env.X_Py_Dealloc(m, lA)
	a = m.M
iA:
	Ss = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < Ss {
		goto qP
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = Ss + 1
qP:
	so = 944
	a5 = Fn8385(m, bq)
	a = m.M
	if a5 == 0 {
		p1 = bq
		s5 = so
		goto ao
	}
	St = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < St {
		goto iB
	}
	Su = St + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = Su
	if Su != 0 {
		goto iB
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
iB:
	b2 = Fn8386(m, a5)
	a = m.M
	if b2 == 0 {
		w6 = bq
		w7 = so
		w8 = a5
		goto bq
	}
	v6 = m.G1
	Sv = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[86])))
	aGR = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[95])))
	aGS = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[323])))
	br = Fn8380(m, b2, a5, Sv, Sv, aGR, aGS)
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
	aGT = m.G1
	aGU = m.Env.PyDict_SetItemString(m, br, aGT+95045, bq)
	a = m.M
	if aGU < 0 {
		p6 = bq
		p7 = so
		p8 = b2
		p9 = a5
		qa = br
		goto U
	}
qQ:
	Sw = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < Sw {
		goto iC
	}
	Sx = Sw + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = Sx
	if Sx != 0 {
		goto iC
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
iC:
	aGV = m.G1
	aGW = *(*int32)(unsafe.Add(a, uint32(aGV)+uint32(_consts[73])))
	iT = Fn8378(m, aGW)
	a = m.M
	if iT == 0 {
		Sy = 0
		U = 953
		V = b2
		W = a5
		X = br
		Y = Sy
		Z = Sy
		goto e
	}
	v7 = m.G1
	aGX = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aGX
	aGY = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aGY
	aR2 = *(*int64)(unsafe.Add(a, uint32(v7)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR2
	lB = Fn8379(m, b+48, 4)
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
	aGZ = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aGZ
	aG0 = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG0
	iU = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[322])))
	if iU == v8 {
		SH = lB
		SI = iT
		goto qR
	}
	Sz = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < Sz {
		goto qS
	}
	*(*int32)(unsafe.Add(a, uint32(iU))) = Sz + 1
qS:
	iV = m.Env.PyObject_Vectorcall(m, iT, b+48|4, int32(-2147483648), iU)
	a = m.M
	SA = *(*int32)(unsafe.Add(a, uint32(lB)))
	if 1073741823 < SA {
		goto iD
	}
	SB = SA + -1
	*(*int32)(unsafe.Add(a, uint32(lB))) = SB
	if SB != 0 {
		goto iD
	}
	m.Env.X_Py_Dealloc(m, lB)
	a = m.M
iD:
	SC = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < SC {
		goto iE
	}
	SD = SC + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = SD
	if SD != 0 {
		goto iE
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
iE:
	SE = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < SE {
		goto iF
	}
	SF = SE + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = SF
	if SF != 0 {
		goto iF
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
iF:
	if iV != 0 {
		goto qT
	}
	SG = 0
	SH = SG
	SI = SG
qR:
	sp = 0
	tE = b
	tF = e
	tG = 953
	tH = SH
	tI = SI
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
	aG1 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	aG2 = m.G9
	aG3 = m.G1
	SJ = *(*int32)(unsafe.Add(a, uint32(aG3)+uint32(_consts[128])))
	if aG1 != aG2 {
		goto qU
	}
	aG4 = m.Env.PyDict_SetItem(m, br, SJ, iV)
	a = m.M
	SK = aG4
qV:
	SL = 0
	if SL <= SK {
		goto qW
	}
	by = iV
	bz = 953
	bA = b2
	bB = br
	bC = a5
	bD = SL
	goto l
qU:
	aG5 = m.Env.PyObject_SetItem(m, br, SJ, iV)
	a = m.M
	SK = aG5
	goto qV
qW:
	SM = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < SM {
		goto iG
	}
	SN = SM + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = SN
	if SN != 0 {
		goto iG
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
iG:
	aG6 = m.G1
	aG7 = *(*int32)(unsafe.Add(a, uint32(aG6)+uint32(_consts[86])))
	iW = Fn8383(m, b2, aG7, a5, br)
	a = m.M
	if iW == 0 {
		SO = 0
		U = 944
		V = b2
		W = a5
		X = br
		Y = SO
		Z = SO
		goto e
	}
	aG8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iW)
	a = m.M
	SP = 0
	SQ = m.G1
	aG9 = *(*int32)(unsafe.Add(a, uint32(SQ)+uint32(_consts[1])))
	aHa = *(*int32)(unsafe.Add(a, uint32(SQ)+uint32(_consts[86])))
	aHb = m.Env.PyDict_SetItem(m, aG9, aHa, iW)
	a = m.M
	if !(SP <= aHb) {
		by = iW
		bz = 944
		bA = b2
		bB = br
		bC = a5
		bD = SP
		goto l
	}
	SR = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < SR {
		goto iH
	}
	SS = SR + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = SS
	if SS != 0 {
		goto iH
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
iH:
	ST = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ST {
		goto iI
	}
	SU = ST + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = SU
	if SU != 0 {
		goto iI
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
iI:
	SV = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < SV {
		goto iJ
	}
	SW = SV + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = SW
	if SW != 0 {
		goto iJ
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
iJ:
	SX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < SX {
		goto iK
	}
	SY = SX + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = SY
	if SY != 0 {
		goto iK
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
iK:
	aHc = m.G1
	aHd = *(*int32)(unsafe.Add(a, uint32(aHc)+uint32(_consts[279])))
	lD = Fn8378(m, aHd)
	a = m.M
	if lD == 0 {
		f = b
		g = 1
		h = 958
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lD
	SZ = 0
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
		au = SZ
		av = o5
		aw = o5
		goto h
	}
	S0 = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < S0 {
		goto iL
	}
	S1 = S0 + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = S1
	if S1 != 0 {
		goto iL
	}
	m.Env.X_Py_Dealloc(m, lD)
	a = m.M
iL:
	S2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < S2 {
		goto qX
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = S2 + 1
qX:
	aO = Fn8385(m, bs)
	a = m.M
	if aO == 0 {
		te = 958
		p5 = bs
		tf = SZ
		goto ak
	}
	S3 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < S3 {
		goto iM
	}
	S4 = S3 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = S4
	if S4 != 0 {
		goto iM
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
iM:
	bS = Fn8386(m, aO)
	a = m.M
	if bS == 0 {
		ta = 958
		tb = bs
		tc = aO
		goto al
	}
	wa = m.G1
	S5 = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[88])))
	aHe = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[95])))
	aHf = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[326])))
	a6 = Fn8380(m, bS, aO, S5, S5, aHe, aHf)
	a = m.M
	if a6 == 0 {
		S6 = 0
		U = 958
		V = bs
		W = bS
		X = aO
		Y = S6
		Z = S6
		goto e
	}
	if aO == bs {
		goto qY
	}
	S7 = 0
	aHg = m.G1
	aHh = m.Env.PyDict_SetItemString(m, a6, aHg+95045, bs)
	a = m.M
	if !(S7 <= aHh) {
		by = a6
		bz = 958
		bA = bs
		bB = aO
		bC = bS
		bD = S7
		goto l
	}
qY:
	S8 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < S8 {
		goto iN
	}
	S9 = S8 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = S9
	if S9 != 0 {
		goto iN
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
iN:
	wb = 0
	sq = 966
	aHi = m.G1
	aHj = *(*int32)(unsafe.Add(a, uint32(aHi)+uint32(_consts[73])))
	iX = Fn8378(m, aHj)
	a = m.M
	if iX == wb {
		abP = a6
		abQ = sq
		abR = aO
		abS = bS
		abT = wb
		goto e4
	}
	lE = m.G1
	aHk = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aHk
	aHl = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aHl
	aR3 = *(*int64)(unsafe.Add(a, uint32(lE)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR3
	aR4 = *(*int64)(unsafe.Add(a, uint32(lE)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR4
	aHm = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aHm
	aHn = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aHn
	lF = Fn8379(m, b+48, 8)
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
	aHo = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aHo
	Ta = m.G1
	aHp = *(*int32)(unsafe.Add(a, uint32(Ta)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aHp
	iY = *(*int32)(unsafe.Add(a, uint32(Ta)+uint32(_consts[333])))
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
	Tb = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < Tb {
		goto qZ
	}
	*(*int32)(unsafe.Add(a, uint32(iY))) = Tb + 1
qZ:
	iZ = m.Env.PyObject_Vectorcall(m, iX, b+48|4, int32(-2147483648), iY)
	a = m.M
	Tc = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < Tc {
		goto iO
	}
	Td = Tc + -1
	*(*int32)(unsafe.Add(a, uint32(lF))) = Td
	if Td != 0 {
		goto iO
	}
	m.Env.X_Py_Dealloc(m, lF)
	a = m.M
iO:
	Te = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < Te {
		goto iP
	}
	Tf = Te + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = Tf
	if Tf != 0 {
		goto iP
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
iP:
	Tg = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < Tg {
		goto iQ
	}
	Th = Tg + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = Th
	if Th != 0 {
		goto iQ
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
iQ:
	if iZ == 0 {
		acw = a6
		acx = sq
		acy = aO
		acz = bS
		acA = wc
		goto eV
	}
	aHq = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	aHr = m.G9
	aHs = m.G1
	Ti = *(*int32)(unsafe.Add(a, uint32(aHs)+uint32(_consts[128])))
	if aHq != aHr {
		goto q0
	}
	aHt = m.Env.PyDict_SetItem(m, a6, Ti, iZ)
	a = m.M
	Tj = aHt
q1:
	if 0 <= Tj {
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
	aHu = m.Env.PyObject_SetItem(m, a6, Ti, iZ)
	a = m.M
	Tj = aHu
	goto q1
q2:
	Tk = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < Tk {
		goto iR
	}
	Tl = Tk + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = Tl
	if Tl != 0 {
		goto iR
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
iR:
	Tm = 958
	aHv = m.G1
	aHw = *(*int32)(unsafe.Add(a, uint32(aHv)+uint32(_consts[88])))
	i0 = Fn8383(m, bS, aHw, aO, a6)
	a = m.M
	if i0 == 0 {
		s1 = a6
		s2 = Tm
		s3 = aO
		s4 = bS
		goto ap
	}
	aHx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i0)
	a = m.M
	Tn = m.G1
	aHy = *(*int32)(unsafe.Add(a, uint32(Tn)+uint32(_consts[1])))
	aHz = *(*int32)(unsafe.Add(a, uint32(Tn)+uint32(_consts[88])))
	aHA = m.Env.PyDict_SetItem(m, aHy, aHz, i0)
	a = m.M
	if !(0 <= aHA) {
		ss = 0
		y = a6
		z = Tm
		A = i0
		B = aO
		C = bS
		D = ss
		E = ss
		F = ss
		G = ss
		goto c
	}
	To = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < To {
		goto iS
	}
	Tp = To + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = Tp
	if Tp != 0 {
		goto iS
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
iS:
	Tq = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < Tq {
		goto iT
	}
	Tr = Tq + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = Tr
	if Tr != 0 {
		goto iT
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
iT:
	Ts = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < Ts {
		goto iU
	}
	Tt = Ts + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = Tt
	if Tt != 0 {
		goto iU
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
iU:
	Tu = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < Tu {
		goto iV
	}
	Tv = Tu + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = Tv
	if Tv != 0 {
		goto iV
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
iV:
	aHB = m.G1
	aHC = *(*int32)(unsafe.Add(a, uint32(aHB)+uint32(_consts[279])))
	lG = Fn8378(m, aHC)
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
	Tw = *(*int32)(unsafe.Add(a, uint32(lG)))
	if 1073741823 < Tw {
		goto iW
	}
	Tx = Tw + -1
	*(*int32)(unsafe.Add(a, uint32(lG))) = Tx
	if Tx != 0 {
		goto iW
	}
	m.Env.X_Py_Dealloc(m, lG)
	a = m.M
iW:
	Ty = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < Ty {
		goto q3
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = Ty + 1
q3:
	a7 = Fn8385(m, bt)
	a = m.M
	if a7 == 0 {
		s7 = 982
		p4 = bt
		s8 = 0
		goto am
	}
	Tz = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < Tz {
		goto iX
	}
	TA = Tz + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = TA
	if TA != 0 {
		goto iX
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
iX:
	b3 = Fn8386(m, a7)
	a = m.M
	if b3 == 0 {
		eB = a7
		eC = 982
		eD = 0
		eE = bt
		goto D
	}
	wd = m.G1
	TB = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[89])))
	aHD = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[95])))
	aHE = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[334])))
	bu = Fn8380(m, b3, a7, TB, TB, aHD, aHE)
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
	aHF = m.G1
	aHG = m.Env.PyDict_SetItemString(m, bu, aHF+95045, bt)
	a = m.M
	if !(0 <= aHG) {
		ab = a7
		ac = 982
		ad = bu
		ae = b3
		af = bt
		goto f
	}
q4:
	TC = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < TC {
		goto iY
	}
	TD = TC + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = TD
	if TD != 0 {
		goto iY
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
iY:
	we = 0
	wf = 990
	aHH = m.G1
	aHI = *(*int32)(unsafe.Add(a, uint32(aHH)+uint32(_consts[73])))
	i1 = Fn8378(m, aHI)
	a = m.M
	if i1 == we {
		ab = a7
		ac = wf
		ad = bu
		ae = b3
		af = we
		goto f
	}
	TE = m.G1
	aHJ = *(*int32)(unsafe.Add(a, uint32(TE)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aHJ
	aR5 = *(*int64)(unsafe.Add(a, uint32(TE)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aR5
	lH = Fn8379(m, b+48, 3)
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
	TF = m.G1
	aHK = *(*int32)(unsafe.Add(a, uint32(TF)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aHK
	i2 = *(*int32)(unsafe.Add(a, uint32(TF)+uint32(_consts[319])))
	if i2 == wg {
		TO = lH
		TP = i1
		goto q5
	}
	TG = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < TG {
		goto q6
	}
	*(*int32)(unsafe.Add(a, uint32(i2))) = TG + 1
q6:
	i3 = m.Env.PyObject_Vectorcall(m, i1, b+52, int32(-2147483648), i2)
	a = m.M
	TH = *(*int32)(unsafe.Add(a, uint32(lH)))
	if 1073741823 < TH {
		goto iZ
	}
	TI = TH + -1
	*(*int32)(unsafe.Add(a, uint32(lH))) = TI
	if TI != 0 {
		goto iZ
	}
	m.Env.X_Py_Dealloc(m, lH)
	a = m.M
iZ:
	TJ = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < TJ {
		goto i0
	}
	TK = TJ + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = TK
	if TK != 0 {
		goto i0
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
i0:
	TL = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < TL {
		goto i1
	}
	TM = TL + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = TM
	if TM != 0 {
		goto i1
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
i1:
	if i3 != 0 {
		goto q7
	}
	TN = 0
	TO = TN
	TP = TN
q5:
	wh = 0
	gJ = a7
	gK = wf
	gL = TO
	gM = bu
	gN = b3
	gO = wh
	gP = wg
	gQ = wh
	gR = wh
	gS = TP
	goto H
q7:
	aHL = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	aHM = m.G9
	aHN = m.G1
	TQ = *(*int32)(unsafe.Add(a, uint32(aHN)+uint32(_consts[128])))
	if aHL != aHM {
		goto q8
	}
	aHO = m.Env.PyDict_SetItem(m, bu, TQ, i3)
	a = m.M
	TR = aHO
q9:
	if 0 <= TR {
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
	aHP = m.Env.PyObject_SetItem(m, bu, TQ, i3)
	a = m.M
	TR = aHP
	goto q9
ra:
	TS = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < TS {
		goto i2
	}
	TT = TS + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = TT
	if TT != 0 {
		goto i2
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
i2:
	aHQ = m.G1
	aHR = *(*int32)(unsafe.Add(a, uint32(aHQ)+uint32(_consts[89])))
	i4 = Fn8383(m, b3, aHR, a7, bu)
	a = m.M
	if i4 == 0 {
		jJ = a7
		jK = 982
		jL = bu
		jM = b3
		jN = 0
		goto O
	}
	aHS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i4)
	a = m.M
	TU = m.G1
	aHT = *(*int32)(unsafe.Add(a, uint32(TU)+uint32(_consts[1])))
	aHU = *(*int32)(unsafe.Add(a, uint32(TU)+uint32(_consts[89])))
	aHV = m.Env.PyDict_SetItem(m, aHT, aHU, i4)
	a = m.M
	if !(0 <= aHV) {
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
	TV = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < TV {
		goto i3
	}
	TW = TV + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = TW
	if TW != 0 {
		goto i3
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
i3:
	TX = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < TX {
		goto i4
	}
	TY = TX + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = TY
	if TY != 0 {
		goto i4
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
i4:
	TZ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < TZ {
		goto i5
	}
	T1 = TZ + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = T1
	if T1 != 0 {
		goto i5
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
i5:
	T2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < T2 {
		goto i6
	}
	T3 = T2 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = T3
	if T3 != 0 {
		goto i6
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
i6:
	aHW = m.G1
	aHX = *(*int32)(unsafe.Add(a, uint32(aHW)+uint32(_consts[279])))
	lI = Fn8378(m, aHX)
	a = m.M
	if lI == 0 {
		f = b
		g = 1
		h = 996
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lI
	T4 = 996
	bv = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bv == 0 {
		qf = lI
		qg = T4
		goto T
	}
	T5 = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < T5 {
		goto i7
	}
	T6 = T5 + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = T6
	if T6 != 0 {
		goto i7
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
i7:
	T7 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < T7 {
		goto rb
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = T7 + 1
rb:
	a8 = Fn8385(m, bv)
	a = m.M
	if a8 == 0 {
		s6 = T4
		p3 = bv
		goto an
	}
	T8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < T8 {
		goto i8
	}
	T9 = T8 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = T9
	if T9 != 0 {
		goto i8
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
i8:
	b4 = Fn8386(m, a8)
	a = m.M
	if b4 == 0 {
		eF = 996
		eG = a8
		eH = bv
		goto C
	}
	wi = m.G1
	Ua = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[90])))
	aHY = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[95])))
	aHZ = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[337])))
	bw = Fn8380(m, b4, a8, Ua, Ua, aHY, aHZ)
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
	aH0 = m.G1
	aH1 = m.Env.PyDict_SetItemString(m, bw, aH0+95045, bv)
	a = m.M
	if !(0 <= aH1) {
		ab = b4
		ac = 996
		ad = a8
		ae = bv
		af = bw
		goto f
	}
rc:
	Ub = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < Ub {
		goto i9
	}
	Uc = Ub + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = Uc
	if Uc != 0 {
		goto i9
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
i9:
	Ud = 0
	wj = 1004
	aH2 = m.G1
	aH3 = *(*int32)(unsafe.Add(a, uint32(aH2)+uint32(_consts[73])))
	i5 = Fn8378(m, aH3)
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
		G = Ud
		goto c
	}
	sw = m.G1
	aH4 = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH4
	aR6 = *(*int64)(unsafe.Add(a, uint32(sw)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aR6
	aH5 = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH5
	aR7 = *(*int64)(unsafe.Add(a, uint32(sw)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_rotl(aR7, int64(32))
	lJ = Fn8379(m, b+48, 6)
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
		j2 = Ud
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lJ
	wk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wk
	wl = m.G1
	aH6 = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH6
	aH7 = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH7
	i6 = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[322])))
	if i6 == wk {
		Um = lJ
		Un = i5
		goto rd
	}
	Ue = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < Ue {
		goto re
	}
	*(*int32)(unsafe.Add(a, uint32(i6))) = Ue + 1
re:
	i7 = m.Env.PyObject_Vectorcall(m, i5, b+48|4, int32(-2147483648), i6)
	a = m.M
	Uf = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < Uf {
		goto ja
	}
	Ug = Uf + -1
	*(*int32)(unsafe.Add(a, uint32(lJ))) = Ug
	if Ug != 0 {
		goto ja
	}
	m.Env.X_Py_Dealloc(m, lJ)
	a = m.M
ja:
	Uh = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < Uh {
		goto jb
	}
	Ui = Uh + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = Ui
	if Ui != 0 {
		goto jb
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
jb:
	Uj = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < Uj {
		goto jc
	}
	Uk = Uj + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = Uk
	if Uk != 0 {
		goto jc
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
jc:
	if i7 != 0 {
		goto rf
	}
	Ul = 0
	Um = Ul
	Un = Ul
rd:
	o6 = 0
	i = b4
	j = b
	k = e
	l = wj
	n = Um
	o = Un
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
	aH8 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	aH9 = m.G9
	aIa = m.G1
	Uo = *(*int32)(unsafe.Add(a, uint32(aIa)+uint32(_consts[128])))
	if aH8 != aH9 {
		goto rg
	}
	aIb = m.Env.PyDict_SetItem(m, bw, Uo, i7)
	a = m.M
	Up = aIb
rh:
	if 0 <= Up {
		goto ri
	}
	ab = b4
	ac = wj
	ad = a8
	ae = i7
	af = bw
	goto f
rg:
	aIc = m.Env.PyObject_SetItem(m, bw, Uo, i7)
	a = m.M
	Up = aIc
	goto rh
ri:
	Uq = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < Uq {
		goto jd
	}
	Ur = Uq + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = Ur
	if Ur != 0 {
		goto jd
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
jd:
	aId = m.G1
	aIe = *(*int32)(unsafe.Add(a, uint32(aId)+uint32(_consts[90])))
	i8 = Fn8383(m, b4, aIe, a8, bw)
	a = m.M
	if i8 == 0 {
		Us = 0
		by = b4
		bz = 996
		bA = a8
		bB = Us
		bC = bw
		bD = Us
		goto l
	}
	aIf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i8)
	a = m.M
	Ut = m.G1
	aIg = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[1])))
	aIh = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[90])))
	aIi = m.Env.PyDict_SetItem(m, aIg, aIh, i8)
	a = m.M
	if !(0 <= aIi) {
		ab = b4
		ac = 996
		ad = a8
		ae = i8
		af = bw
		goto f
	}
	Uu = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < Uu {
		goto je
	}
	Uv = Uu + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = Uv
	if Uv != 0 {
		goto je
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
je:
	Uw = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < Uw {
		goto jf
	}
	Ux = Uw + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = Ux
	if Ux != 0 {
		goto jf
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
jf:
	Uy = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < Uy {
		goto jg
	}
	Uz = Uy + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = Uz
	if Uz != 0 {
		goto jg
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
jg:
	UA = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < UA {
		goto jh
	}
	UB = UA + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = UB
	if UB != 0 {
		goto jh
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
jh:
	aIj = m.G1
	aIk = *(*int32)(unsafe.Add(a, uint32(aIj)+uint32(_consts[279])))
	lK = Fn8378(m, aIk)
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
	UC = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < UC {
		goto ji
	}
	UD = UC + -1
	*(*int32)(unsafe.Add(a, uint32(lK))) = UD
	if UD != 0 {
		goto ji
	}
	m.Env.X_Py_Dealloc(m, lK)
	a = m.M
ji:
	UE = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < UE {
		goto rj
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = UE + 1
rj:
	sy = 1018
	aC = Fn8385(m, bx)
	a = m.M
	if aC == 0 {
		p1 = bx
		s5 = sy
		goto ao
	}
	UF = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < UF {
		goto jj
	}
	UG = UF + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = UG
	if UG != 0 {
		goto jj
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
jj:
	aP = Fn8386(m, aC)
	a = m.M
	if aP == 0 {
		w6 = bx
		w7 = sy
		w8 = aC
		goto bq
	}
	wm = m.G1
	UH = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[91])))
	aIl = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[95])))
	aIm = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[342])))
	am = Fn8380(m, aP, aC, UH, UH, aIl, aIm)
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
	aIn = m.G1
	aIo = m.Env.PyDict_SetItemString(m, am, aIn+95045, bx)
	a = m.M
	if aIo < 0 {
		p6 = bx
		p7 = sy
		p8 = aP
		p9 = aC
		qa = am
		goto U
	}
rk:
	UI = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < UI {
		goto jk
	}
	UJ = UI + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = UJ
	if UJ != 0 {
		goto jk
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
jk:
	UK = 0
	aIp = m.G1
	aIq = *(*int32)(unsafe.Add(a, uint32(aIp)+uint32(_consts[73])))
	i9 = Fn8378(m, aIq)
	a = m.M
	if i9 == 0 {
		U = 1026
		V = aP
		W = aC
		X = am
		Y = UK
		Z = 0
		goto e
	}
	aIr = m.G1
	aIs = *(*int32)(unsafe.Add(a, uint32(aIr)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aIs
	lL = Fn8379(m, b+48, 1)
	a = m.M
	if lL == 0 {
		U = 1027
		V = aP
		W = aC
		X = am
		Y = UK
		Z = i9
		goto e
	}
	aIt = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aIt
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lL
	wn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wn
	aIu = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(aIu)+uint32(_consts[344])))
	if ja == wn {
		UT = lL
		UU = i9
		goto rl
	}
	UL = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < UL {
		goto rm
	}
	*(*int32)(unsafe.Add(a, uint32(ja))) = UL + 1
rm:
	jb = m.Env.PyObject_Vectorcall(m, i9, b+52, int32(-2147483648), ja)
	a = m.M
	UM = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < UM {
		goto jl
	}
	UN = UM + -1
	*(*int32)(unsafe.Add(a, uint32(lL))) = UN
	if UN != 0 {
		goto jl
	}
	m.Env.X_Py_Dealloc(m, lL)
	a = m.M
jl:
	UO = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < UO {
		goto jm
	}
	UP = UO + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = UP
	if UP != 0 {
		goto jm
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
jm:
	UQ = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < UQ {
		goto jn
	}
	UR = UQ + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = UR
	if UR != 0 {
		goto jn
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
jn:
	if jb != 0 {
		goto rn
	}
	US = 0
	UT = US
	UU = US
rl:
	ach = 1026
	aci = UT
	acj = wn
	ack = aP
	acl = aC
	acm = am
	acn = UU
	goto eX
rn:
	aIv = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aIw = m.G9
	aIx = m.G1
	UV = *(*int32)(unsafe.Add(a, uint32(aIx)+uint32(_consts[128])))
	if aIv != aIw {
		goto ro
	}
	aIy = m.Env.PyDict_SetItem(m, am, UV, jb)
	a = m.M
	UW = aIy
rp:
	UX = 0
	if UX <= UW {
		goto rq
	}
	sT = jb
	sU = 1026
	sV = UX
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
	aIz = m.Env.PyObject_SetItem(m, am, UV, jb)
	a = m.M
	UW = aIz
	goto rp
rq:
	UY = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < UY {
		goto jp
	}
	UZ = UY + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = UZ
	if UZ != 0 {
		goto jp
	}
	m.Env.X_Py_Dealloc(m, jb)
	a = m.M
jp:
	wo = 1031
	f8 = m.Env.PyDict_New(m)
	a = m.M
	if f8 == 0 {
		U0 = 0
		U = wo
		V = aP
		W = aC
		X = am
		Y = U0
		Z = U0
		goto e
	}
	U1 = 0
	U2 = m.G1
	aIA = *(*int32)(unsafe.Add(a, uint32(U2)+uint32(_consts[109])))
	aIB = *(*int32)(unsafe.Add(a, uint32(U2)+uint32(_consts[137])))
	aIC = m.Env.PyDict_SetItem(m, f8, aIA, aIB)
	a = m.M
	if aIC < U1 {
		abM = U1
		goto jq
	}
	sz = 0
	o7 = m.G1
	aID = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[345])))
	aIE = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[95])))
	aIF = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[1])))
	aIG = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[346])))
	jc = Fn8381(m, o7+854992, sz, aID, sz, aIE, aIF, aIG)
	a = m.M
	if jc == sz {
		abM = sz
		goto jq
	}
	aIH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jc)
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
	U3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U3
	aII = m.G1
	aIJ = *(*int32)(unsafe.Add(a, uint32(aII)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jc
	jd = Fn8382(m, aIJ, b+52, -2147483647)
	a = m.M
	U4 = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < U4 {
		goto jr
	}
	U5 = U4 + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = U5
	if U5 != 0 {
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
	Z = U3
	goto e
jq:
	abN = 0
	an = b
	ao = e
	ap = wo
	aq = aP
	ar = aC
	as = f8
	at = abN
	au = am
	av = abN
	aw = abM
	goto h
rr:
	aIK = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aIL = m.G9
	aIM = m.G1
	U6 = *(*int32)(unsafe.Add(a, uint32(aIM)+uint32(_consts[149])))
	if aIK != aIL {
		goto rs
	}
	aIN = m.Env.PyDict_SetItem(m, am, U6, jd)
	a = m.M
	U7 = aIN
rt:
	U8 = 0
	if U8 <= U7 {
		goto ru
	}
	sT = jd
	sU = 1031
	sV = U8
	sW = aP
	sX = aC
	sY = am
	goto bN
rs:
	aIO = m.Env.PyObject_SetItem(m, am, U6, jd)
	a = m.M
	U7 = aIO
	goto rt
ru:
	U9 = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < U9 {
		goto js
	}
	Va = U9 + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = Va
	if Va != 0 {
		goto js
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
js:
	aIP = m.G1
	aIQ = *(*int32)(unsafe.Add(a, uint32(aIP)+uint32(_consts[91])))
	je = Fn8383(m, aP, aIQ, aC, am)
	a = m.M
	if je == 0 {
		Vb = 0
		U = 1018
		V = aP
		W = aC
		X = am
		Y = Vb
		Z = Vb
		goto e
	}
	aIR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, je)
	a = m.M
	Vc = 0
	Vd = m.G1
	aIS = *(*int32)(unsafe.Add(a, uint32(Vd)+uint32(_consts[1])))
	aIT = *(*int32)(unsafe.Add(a, uint32(Vd)+uint32(_consts[91])))
	aIU = m.Env.PyDict_SetItem(m, aIS, aIT, je)
	a = m.M
	if !(Vc <= aIU) {
		sT = je
		sU = 1018
		sV = Vc
		sW = aP
		sX = aC
		sY = am
		goto bN
	}
	Ve = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < Ve {
		goto jt
	}
	Vf = Ve + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = Vf
	if Vf != 0 {
		goto jt
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
jt:
	Vg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < Vg {
		goto ju
	}
	Vh = Vg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = Vh
	if Vh != 0 {
		goto ju
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ju:
	Vi = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < Vi {
		goto jv
	}
	Vj = Vi + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = Vj
	if Vj != 0 {
		goto jv
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
jv:
	Vk = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < Vk {
		goto jw
	}
	Vl = Vk + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = Vl
	if Vl != 0 {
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
	Vm = 0
	Vn = m.G1
	aIV = *(*int32)(unsafe.Add(a, uint32(Vn)+uint32(_consts[109])))
	aIW = *(*int32)(unsafe.Add(a, uint32(Vn)+uint32(_consts[133])))
	aIX = m.Env.PyDict_SetItem(m, f9, aIV, aIW)
	a = m.M
	if Vm <= aIX {
		goto rv
	}
	Vo = 0
	abI = 1037
	abJ = Vm
	abK = Vo
	abL = Vo
rw:
	wZ = 0
	an = b
	ao = e
	ap = abI
	aq = wZ
	ar = f9
	as = wZ
	at = wZ
	au = abJ
	av = abK
	aw = abL
	goto h
rv:
	wp = 0
	o9 = m.G1
	aIY = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[347])))
	aIZ = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[95])))
	aI0 = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[1])))
	aI1 = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[348])))
	ga = Fn8381(m, o9+855008, wp, aIY, wp, aIZ, aI0, aI1)
	a = m.M
	if ga == 0 {
		Vp = 0
		abI = 1037
		abJ = Vp
		abK = wp
		abL = Vp
		goto rw
	}
	aI2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ga)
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
	Vq = m.G1
	aI3 = *(*int32)(unsafe.Add(a, uint32(Vq)+uint32(_consts[1])))
	aI4 = *(*int32)(unsafe.Add(a, uint32(Vq)+uint32(_consts[347])))
	aI5 = m.Env.PyDict_SetItem(m, aI3, aI4, ga)
	a = m.M
	if !(wq <= aI5) {
		ch = 1037
		ci = ga
		cj = wq
		goto r
	}
	Vr = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < Vr {
		goto jx
	}
	Vs = Vr + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = Vs
	if Vs != 0 {
		goto jx
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
jx:
	aI6 = m.G1
	aI7 = *(*int32)(unsafe.Add(a, uint32(aI6)+uint32(_consts[32])))
	cH = Fn8378(m, aI7)
	a = m.M
	if cH == 0 {
		f = b
		g = 1
		h = 1047
		goto a
	}
	aI8 = m.G22
	if cH == aI8 {
		goto jy
	}
	aI9 = m.G21
	if cH == aI9 {
		goto jy
	}
	aJa = m.G5
	if cH != aJa {
		goto rx
	}
jy:
	aJb = m.G22
	Vv = base.B2i32(cH == aJb)
ry:
	Vw = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < Vw {
		goto jz
	}
	Vx = Vw + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = Vx
	if Vx != 0 {
		goto jz
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
jz:
	if Vv == 0 {
		goto rz
	}
	aJc = m.G1
	aJd = *(*int32)(unsafe.Add(a, uint32(aJc)+uint32(_consts[33])))
	jf = Fn8378(m, aJd)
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
	mx = abF
	my = abG
	mz = sS
	mA = sS
	mB = abH
	mC = sS
	mD = sS
	goto Z
rx:
	Vt = 0
	Vu = m.Env.PyObject_IsTrue(m, cH)
	a = m.M
	if Vt <= Vu {
		Vv = Vu
		goto ry
	}
	abF = 1047
	abG = cH
	abH = Vt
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
	ap = abC
	aq = wY
	ar = cJ
	as = wY
	at = wY
	au = ag
	av = abD
	aw = abE
	goto h
bQ:
	abC = 1083
	abD = 0
	abE = wX
	goto jB
jC:
	wW = 0
	an = b
	ao = e
	ap = abz
	aq = wW
	ar = er
	as = wW
	at = wW
	au = ag
	av = abA
	aw = abB
	goto h
jD:
	abz = 1091
	abA = 0
	abB = aby
	goto jC
V:
	aKk = m.G1
	aKl = *(*int32)(unsafe.Add(a, uint32(aKk)+uint32(_consts[53])))
	ge = Fn8378(m, aKl)
	a = m.M
	if ge != 0 {
		goto rB
	}
	f = b
	g = 1
	h = 1096
	goto a
jE:
	m.Env.X_Py_Dealloc(m, Wq)
	a = m.M
	goto V
rz:
	sA = m.G1
	aJi = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[4])))
	VF = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[74])))
	aJj = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[95])))
	aJk = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[349])))
	ag = Fn8380(m, 0, aJi, VF, VF, aJj, aJk)
	a = m.M
	if ag != 0 {
		goto rC
	}
	f = b
	g = 1
	h = 1051
	goto a
rA:
	aJe = m.G1
	aR8 = *(*int64)(unsafe.Add(a, uint32(aJe)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR8
	lM = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if lM == 0 {
		ch = 1048
		ci = jf
		cj = wq
		goto r
	}
	lN = Fn8387(m, jf, lM)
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
	Vy = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < Vy {
		goto jF
	}
	Vz = Vy + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = Vz
	if Vz != 0 {
		goto jF
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
jF:
	VA = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < VA {
		goto jG
	}
	VB = VA + -1
	*(*int32)(unsafe.Add(a, uint32(lM))) = VB
	if VB != 0 {
		goto jG
	}
	m.Env.X_Py_Dealloc(m, lM)
	a = m.M
jG:
	VC = m.G1
	aJf = *(*int32)(unsafe.Add(a, uint32(VC)+uint32(_consts[1])))
	aJg = *(*int32)(unsafe.Add(a, uint32(VC)+uint32(_consts[74])))
	aJh = m.Env.PyDict_SetItem(m, aJf, aJg, lN)
	a = m.M
	if !(0 <= aJh) {
		b8 = b
		b9 = e
		ca = 1048
		cb = lN
		goto s
	}
	VD = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < VD {
		goto V
	}
	VE = VD + -1
	*(*int32)(unsafe.Add(a, uint32(lN))) = VE
	if VE == 0 {
		Wq = lN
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
	VG = 0
	VH = m.G1
	aJl = *(*int32)(unsafe.Add(a, uint32(VH)+uint32(_consts[351])))
	aJm = *(*int32)(unsafe.Add(a, uint32(VH)+uint32(_consts[352])))
	aJn = m.Env.PyDict_SetItem(m, cI, aJl, aJm)
	a = m.M
	if aJn < VG {
		sQ = VG
		goto aq
	}
	VI = 0
	VJ = m.G1
	aJo = *(*int32)(unsafe.Add(a, uint32(VJ)+uint32(_consts[353])))
	aJp = *(*int32)(unsafe.Add(a, uint32(VJ)+uint32(_consts[60])))
	aJq = m.Env.PyDict_SetItem(m, cI, aJo, aJp)
	a = m.M
	if aJq < VI {
		sQ = VI
		goto aq
	}
	VK = 0
	VL = m.G1
	aJr = *(*int32)(unsafe.Add(a, uint32(VL)+uint32(_consts[109])))
	aJs = *(*int32)(unsafe.Add(a, uint32(VL)+uint32(_consts[122])))
	aJt = m.Env.PyDict_SetItem(m, cI, aJr, aJs)
	a = m.M
	if aJt < VK {
		sQ = VK
		goto aq
	}
	ws = 0
	pb = m.G1
	aJu = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[354])))
	aJv = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[95])))
	aJw = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[1])))
	aJx = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[355])))
	gb = Fn8381(m, pb+855032, 2, aJu, ws, aJv, aJw, aJx)
	a = m.M
	if gb == ws {
		sQ = ws
		goto aq
	}
	aJy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gb)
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
	jg = Fn8384(m, gb)
	a = m.M
	if jg == 0 {
		eF = 1074
		eG = gb
		eH = ag
		goto C
	}
	VM = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < VM {
		goto jH
	}
	VN = VM + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = VN
	if VN != 0 {
		goto jH
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
jH:
	aJz = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aJA = m.G9
	aJB = m.G1
	VO = *(*int32)(unsafe.Add(a, uint32(aJB)+uint32(_consts[125])))
	if aJz != aJA {
		goto rD
	}
	aJC = m.Env.PyDict_SetItem(m, ag, VO, jg)
	a = m.M
	VP = aJC
rE:
	VQ = 0
	if VQ <= VP {
		goto rF
	}
	gz = 1074
	gA = jg
	gB = ag
	gC = VQ
	goto K
rD:
	aJD = m.Env.PyObject_SetItem(m, ag, VO, jg)
	a = m.M
	VP = aJD
	goto rE
rF:
	VR = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < VR {
		goto jI
	}
	VS = VR + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = VS
	if VS != 0 {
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
	VT = 0
	VU = m.G1
	aJE = *(*int32)(unsafe.Add(a, uint32(VU)+uint32(_consts[41])))
	aJF = *(*int32)(unsafe.Add(a, uint32(VU)+uint32(_consts[122])))
	aJG = m.Env.PyDict_SetItem(m, cJ, aJE, aJF)
	a = m.M
	if aJG < VT {
		wX = VT
		goto bQ
	}
	VV = 0
	VW = m.G1
	aJH = *(*int32)(unsafe.Add(a, uint32(VW)+uint32(_consts[121])))
	aJI = *(*int32)(unsafe.Add(a, uint32(VW)+uint32(_consts[220])))
	aJJ = m.Env.PyDict_SetItem(m, cJ, aJH, aJI)
	a = m.M
	if aJJ < VV {
		wX = VV
		goto bQ
	}
	VX = 0
	VY = m.G1
	aJK = *(*int32)(unsafe.Add(a, uint32(VY)+uint32(_consts[109])))
	aJL = *(*int32)(unsafe.Add(a, uint32(VY)+uint32(_consts[63])))
	aJM = m.Env.PyDict_SetItem(m, cJ, aJK, aJL)
	a = m.M
	if aJM < VX {
		wX = VX
		goto bQ
	}
	VZ = 0
	pd = m.G1
	aJN = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[356])))
	aJO = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[95])))
	aJP = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[1])))
	aJQ = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[357])))
	gc = Fn8381(m, pd+855048, 2, aJN, VZ, aJO, aJP, aJQ)
	a = m.M
	if gc == 0 {
		abC = 1083
		abD = VZ
		abE = 0
		goto jB
	}
	aJR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gc)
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
	jh = Fn8384(m, gc)
	a = m.M
	if jh == 0 {
		eF = 1083
		eG = gc
		eH = ag
		goto C
	}
	V0 = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < V0 {
		goto jJ
	}
	V1 = V0 + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = V1
	if V1 != 0 {
		goto jJ
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
jJ:
	aJS = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aJT = m.G9
	aJU = m.G1
	V2 = *(*int32)(unsafe.Add(a, uint32(aJU)+uint32(_consts[223])))
	if aJS != aJT {
		goto rG
	}
	aJV = m.Env.PyDict_SetItem(m, ag, V2, jh)
	a = m.M
	V3 = aJV
rH:
	V4 = 0
	if V4 <= V3 {
		goto rI
	}
	gz = 1083
	gA = jh
	gB = ag
	gC = V4
	goto K
rG:
	aJW = m.Env.PyObject_SetItem(m, ag, V2, jh)
	a = m.M
	V3 = aJW
	goto rH
rI:
	V5 = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < V5 {
		goto jK
	}
	V6 = V5 + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = V6
	if V6 != 0 {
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
	V7 = 0
	V8 = m.G1
	aJX = *(*int32)(unsafe.Add(a, uint32(V8)+uint32(_consts[358])))
	aJY = *(*int32)(unsafe.Add(a, uint32(V8)+uint32(_consts[137])))
	aJZ = m.Env.PyDict_SetItem(m, er, aJX, aJY)
	a = m.M
	if aJZ < V7 {
		aby = V7
		goto jD
	}
	V9 = 0
	Wa = m.G1
	aJ0 = *(*int32)(unsafe.Add(a, uint32(Wa)+uint32(_consts[109])))
	aJ1 = *(*int32)(unsafe.Add(a, uint32(Wa)+uint32(_consts[137])))
	aJ2 = m.Env.PyDict_SetItem(m, er, aJ0, aJ1)
	a = m.M
	if aJ2 < V9 {
		aby = V9
		goto jD
	}
	Wb = 0
	pf = m.G1
	aJ3 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[359])))
	aJ4 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[95])))
	aJ5 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[1])))
	aJ6 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[360])))
	gd = Fn8381(m, pf+855064, 2, aJ3, Wb, aJ4, aJ5, aJ6)
	a = m.M
	if gd == 0 {
		abz = 1091
		abA = Wb
		abB = 0
		goto jC
	}
	aJ7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gd)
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
	ji = Fn8384(m, gd)
	a = m.M
	if ji == 0 {
		eF = 1091
		eG = gd
		eH = ag
		goto C
	}
	Wc = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < Wc {
		goto jL
	}
	Wd = Wc + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = Wd
	if Wd != 0 {
		goto jL
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
jL:
	aJ8 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aJ9 = m.G9
	aKa = m.G1
	We = *(*int32)(unsafe.Add(a, uint32(aKa)+uint32(_consts[361])))
	if aJ8 != aJ9 {
		goto rJ
	}
	aKb = m.Env.PyDict_SetItem(m, ag, We, ji)
	a = m.M
	Wf = aKb
rK:
	Wg = 0
	if Wg <= Wf {
		goto rL
	}
	gz = 1091
	gA = ji
	gB = ag
	gC = Wg
	goto K
rJ:
	aKc = m.Env.PyObject_SetItem(m, ag, We, ji)
	a = m.M
	Wf = aKc
	goto rK
rL:
	Wh = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < Wh {
		goto jM
	}
	Wi = Wh + -1
	*(*int32)(unsafe.Add(a, uint32(ji))) = Wi
	if Wi != 0 {
		goto jM
	}
	m.Env.X_Py_Dealloc(m, ji)
	a = m.M
jM:
	Wj = m.G1
	aKd = *(*int32)(unsafe.Add(a, uint32(Wj)+uint32(_consts[4])))
	aKe = *(*int32)(unsafe.Add(a, uint32(Wj)+uint32(_consts[74])))
	aKf = m.G8
	jj = Fn8383(m, aKf, aKe, aKd, ag)
	a = m.M
	if jj == 0 {
		b8 = b
		b9 = e
		ca = 1051
		cb = ag
		goto s
	}
	aKg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jj)
	a = m.M
	Wk = 0
	Wl = m.G1
	aKh = *(*int32)(unsafe.Add(a, uint32(Wl)+uint32(_consts[1])))
	aKi = *(*int32)(unsafe.Add(a, uint32(Wl)+uint32(_consts[74])))
	aKj = m.Env.PyDict_SetItem(m, aKh, aKi, jj)
	a = m.M
	if !(Wk <= aKj) {
		gz = 1051
		gA = jj
		gB = ag
		gC = Wk
		goto K
	}
	Wm = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < Wm {
		goto jN
	}
	Wn = Wm + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = Wn
	if Wn != 0 {
		goto jN
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
jN:
	Wo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < Wo {
		goto V
	}
	Wp = Wo + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = Wp
	if Wp != 0 {
		goto V
	}
	Wq = ag
	goto jE
rB:
	aKm = m.G1
	Wr = *(*int32)(unsafe.Add(a, uint32(aKm)+uint32(_consts[362])))
	aKn = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	Ws = *(*int32)(unsafe.Add(a, uint32(aKn)+72))
	if Ws == 0 {
		goto rM
	}
	aKo = m.T0[Ws].(func(*base.Module, int32, int32) int32)(m, ge, Wr)
	a = m.M
	jk = aKo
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
	aKp = m.Env.PyObject_GetAttr(m, ge, Wr)
	a = m.M
	jk = aKp
	goto rN
rO:
	Wt = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < Wt {
		goto jO
	}
	Wu = Wt + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = Wu
	if Wu != 0 {
		goto jO
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
jO:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jk
	Wv = 0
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
		aw = Wv
		goto h
	}
	Ww = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < Ww {
		goto jP
	}
	Wx = Ww + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = Wx
	if Wx != 0 {
		goto jP
	}
	m.Env.X_Py_Dealloc(m, jk)
	a = m.M
jP:
	Wy = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Wy {
		goto rP
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = Wy + 1
rP:
	aa = Fn8385(m, a9)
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
		aw = Wv
		goto h
	}
	Wz = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Wz {
		goto jQ
	}
	WA = Wz + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = WA
	if WA != 0 {
		goto jQ
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
jQ:
	ah = Fn8386(m, aa)
	a = m.M
	if ah == 0 {
		eF = 1096
		eG = aa
		eH = a9
		goto C
	}
	wt = m.G1
	WB = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[75])))
	aKq = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[95])))
	aKr = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[363])))
	H = Fn8380(m, ah, aa, WB, WB, aKq, aKr)
	a = m.M
	if H == 0 {
		WC = 0
		U = 1096
		V = aa
		W = ah
		X = a9
		Y = WC
		Z = WC
		goto e
	}
	if aa == a9 {
		goto rQ
	}
	WD = 0
	aKs = m.G1
	aKt = m.Env.PyDict_SetItemString(m, H, aKs+95045, a9)
	a = m.M
	if !(WD <= aKt) {
		sT = H
		sU = 1096
		sV = WD
		sW = aa
		sX = ah
		sY = a9
		goto bN
	}
rQ:
	WE = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < WE {
		goto jR
	}
	WF = WE + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = WF
	if WF != 0 {
		goto jR
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
jR:
	aKu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aKv = m.G9
	WG = m.G1
	WH = *(*int32)(unsafe.Add(a, uint32(WG)+uint32(_consts[364])))
	WI = *(*int32)(unsafe.Add(a, uint32(WG)+uint32(_consts[365])))
	if aKu != aKv {
		goto rR
	}
	aKw = m.Env.PyDict_SetItem(m, H, WI, WH)
	a = m.M
	WJ = aKw
rS:
	wu = 0
	if wu <= WJ {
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
	aKx = m.Env.PyObject_SetItem(m, H, WI, WH)
	a = m.M
	WJ = aKx
	goto rS
rT:
	wv = 1134
	es = m.Env.PyDict_New(m)
	a = m.M
	if es == 0 {
		ab0 = H
		ab1 = wv
		ab2 = wu
		ab3 = aa
		ab4 = ah
		goto e1
	}
	WK = m.G1
	aKy = *(*int32)(unsafe.Add(a, uint32(WK)+uint32(_consts[366])))
	aKz = *(*int32)(unsafe.Add(a, uint32(WK)+uint32(_consts[137])))
	aKA = m.Env.PyDict_SetItem(m, es, aKy, aKz)
	a = m.M
	if aKA < 0 {
		goto bU
	}
	WL = m.G1
	aKB = *(*int32)(unsafe.Add(a, uint32(WL)+uint32(_consts[367])))
	aKC = *(*int32)(unsafe.Add(a, uint32(WL)+uint32(_consts[137])))
	aKD = m.Env.PyDict_SetItem(m, es, aKB, aKC)
	a = m.M
	if aKD < 0 {
		goto bU
	}
	pi = m.G1
	ww = 0
	aKE = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[368])))
	aKF = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[95])))
	aKG = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[1])))
	aKH = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[369])))
	et = Fn8381(m, pi+855080, ww, aKE, ww, aKF, aKG, aKH)
	a = m.M
	if et == ww {
		goto bU
	}
	aKI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, et)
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
	aKJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aKK = m.G9
	aKL = m.G1
	WM = *(*int32)(unsafe.Add(a, uint32(aKL)+uint32(_consts[136])))
	if aKJ != aKK {
		goto rU
	}
	aKM = m.Env.PyDict_SetItem(m, H, WM, et)
	a = m.M
	WN = aKM
rV:
	if 0 <= WN {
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
	aKN = m.Env.PyObject_SetItem(m, H, WM, et)
	a = m.M
	WN = aKN
	goto rV
rW:
	WO = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < WO {
		goto jS
	}
	WP = WO + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = WP
	if WP != 0 {
		goto jS
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
jS:
	wx = 1138
	eu = m.Env.PyDict_New(m)
	a = m.M
	if eu == 0 {
		abw = wx
		goto jT
	}
	WQ = m.G1
	aKO = *(*int32)(unsafe.Add(a, uint32(WQ)+uint32(_consts[186])))
	aKP = *(*int32)(unsafe.Add(a, uint32(WQ)+uint32(_consts[120])))
	aKQ = m.Env.PyDict_SetItem(m, eu, aKO, aKP)
	a = m.M
	if aKQ < 0 {
		goto bW
	}
	WR = m.G1
	aKR = *(*int32)(unsafe.Add(a, uint32(WR)+uint32(_consts[109])))
	aKS = *(*int32)(unsafe.Add(a, uint32(WR)+uint32(_consts[187])))
	aKT = m.Env.PyDict_SetItem(m, eu, aKR, aKS)
	a = m.M
	if aKT < 0 {
		goto bW
	}
	pk = m.G1
	wy = 0
	aKU = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[370])))
	aKV = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[95])))
	aKW = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[1])))
	aKX = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[371])))
	ev = Fn8381(m, pk+855096, wy, aKU, wy, aKV, aKW, aKX)
	a = m.M
	if ev == wy {
		goto bW
	}
	aKY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ev)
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
	aKZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aK0 = m.G9
	aK1 = m.G1
	WS = *(*int32)(unsafe.Add(a, uint32(aK1)+uint32(_consts[190])))
	if aKZ != aK0 {
		goto rX
	}
	aK2 = m.Env.PyDict_SetItem(m, H, WS, ev)
	a = m.M
	WT = aK2
rY:
	if 0 <= WT {
		goto rZ
	}
	ab = H
	ac = wx
	ad = aa
	ae = ev
	af = ah
	goto f
jT:
	abx = 0
	w0 = H
	w1 = abw
	w2 = abx
	w3 = aa
	w4 = abx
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
	aK3 = m.Env.PyObject_SetItem(m, H, WS, ev)
	a = m.M
	WT = aK3
	goto rY
rZ:
	WU = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < WU {
		goto jU
	}
	WV = WU + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = WV
	if WV != 0 {
		goto jU
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
jU:
	sC = 1141
	cK = m.Env.PyDict_New(m)
	a = m.M
	if cK == 0 {
		abw = sC
		goto jT
	}
	WW = m.G1
	aK4 = *(*int32)(unsafe.Add(a, uint32(WW)+uint32(_consts[41])))
	aK5 = *(*int32)(unsafe.Add(a, uint32(WW)+uint32(_consts[122])))
	aK6 = m.Env.PyDict_SetItem(m, cK, aK4, aK5)
	a = m.M
	if aK6 < 0 {
		goto ar
	}
	WX = m.G1
	aK7 = *(*int32)(unsafe.Add(a, uint32(WX)+uint32(_consts[121])))
	aK8 = *(*int32)(unsafe.Add(a, uint32(WX)+uint32(_consts[220])))
	aK9 = m.Env.PyDict_SetItem(m, cK, aK7, aK8)
	a = m.M
	if aK9 < 0 {
		goto ar
	}
	WY = m.G1
	aLa = *(*int32)(unsafe.Add(a, uint32(WY)+uint32(_consts[109])))
	aLb = *(*int32)(unsafe.Add(a, uint32(WY)+uint32(_consts[63])))
	aLc = m.Env.PyDict_SetItem(m, cK, aLa, aLb)
	a = m.M
	if aLc < 0 {
		goto ar
	}
	pm = m.G1
	aLd = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[372])))
	WZ = 0
	aLe = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[95])))
	aLf = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[1])))
	aLg = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[373])))
	gf = Fn8381(m, pm+855112, 2, aLd, WZ, aLe, aLf, aLg)
	a = m.M
	if gf == WZ {
		goto ar
	}
	aLh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gf)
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
	jm = Fn8384(m, gf)
	a = m.M
	if jm == 0 {
		wU = sC
		wV = gf
		goto bZ
	}
	W0 = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < W0 {
		goto jV
	}
	W1 = W0 + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = W1
	if W1 != 0 {
		goto jV
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
jV:
	aLi = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aLj = m.G9
	aLk = m.G1
	W2 = *(*int32)(unsafe.Add(a, uint32(aLk)+uint32(_consts[223])))
	if aLi != aLj {
		goto r0
	}
	aLl = m.Env.PyDict_SetItem(m, H, W2, jm)
	a = m.M
	W3 = aLl
r1:
	if 0 <= W3 {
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
	aLm = m.Env.PyObject_SetItem(m, H, W2, jm)
	a = m.M
	W3 = aLm
	goto r1
r2:
	W4 = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < W4 {
		goto jW
	}
	W5 = W4 + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = W5
	if W5 != 0 {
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
	W6 = m.G1
	aLn = *(*int32)(unsafe.Add(a, uint32(W6)+uint32(_consts[351])))
	aLo = *(*int32)(unsafe.Add(a, uint32(W6)+uint32(_consts[352])))
	aLp = m.Env.PyDict_SetItem(m, cL, aLn, aLo)
	a = m.M
	if aLp < 0 {
		goto at
	}
	W7 = m.G1
	aLq = *(*int32)(unsafe.Add(a, uint32(W7)+uint32(_consts[353])))
	aLr = *(*int32)(unsafe.Add(a, uint32(W7)+uint32(_consts[60])))
	aLs = m.Env.PyDict_SetItem(m, cL, aLq, aLr)
	a = m.M
	if aLs < 0 {
		goto at
	}
	W8 = m.G1
	aLt = *(*int32)(unsafe.Add(a, uint32(W8)+uint32(_consts[109])))
	aLu = *(*int32)(unsafe.Add(a, uint32(W8)+uint32(_consts[122])))
	aLv = m.Env.PyDict_SetItem(m, cL, aLt, aLu)
	a = m.M
	if aLv < 0 {
		goto at
	}
	po = m.G1
	aLw = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[374])))
	W9 = 0
	aLx = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[95])))
	aLy = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[1])))
	aLz = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[375])))
	gg = Fn8381(m, po+855128, 2, aLw, W9, aLx, aLy, aLz)
	a = m.M
	if gg == W9 {
		goto at
	}
	aLA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gg)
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
	jn = Fn8384(m, gg)
	a = m.M
	if jn == 0 {
		wU = sD
		wV = gg
		goto bZ
	}
	Xa = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < Xa {
		goto jX
	}
	Xb = Xa + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = Xb
	if Xb != 0 {
		goto jX
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
jX:
	aLB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aLC = m.G9
	aLD = m.G1
	Xc = *(*int32)(unsafe.Add(a, uint32(aLD)+uint32(_consts[125])))
	if aLB != aLC {
		goto r3
	}
	aLE = m.Env.PyDict_SetItem(m, H, Xc, jn)
	a = m.M
	Xd = aLE
r4:
	if 0 <= Xd {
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
	aLF = m.Env.PyObject_SetItem(m, H, Xc, jn)
	a = m.M
	Xd = aLF
	goto r4
r5:
	Xe = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < Xe {
		goto jY
	}
	Xf = Xe + -1
	*(*int32)(unsafe.Add(a, uint32(jn))) = Xf
	if Xf != 0 {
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
	Xg = m.G1
	aLG = *(*int32)(unsafe.Add(a, uint32(Xg)+uint32(_consts[358])))
	aLH = *(*int32)(unsafe.Add(a, uint32(Xg)+uint32(_consts[376])))
	aLI = m.Env.PyDict_SetItem(m, ew, aLG, aLH)
	a = m.M
	if aLI < 0 {
		goto b1
	}
	Xh = m.G1
	aLJ = *(*int32)(unsafe.Add(a, uint32(Xh)+uint32(_consts[109])))
	aLK = *(*int32)(unsafe.Add(a, uint32(Xh)+uint32(_consts[49])))
	aLL = m.Env.PyDict_SetItem(m, ew, aLJ, aLK)
	a = m.M
	if aLL < 0 {
		goto b1
	}
	pq = m.G1
	aLM = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[377])))
	Xi = 0
	aLN = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[95])))
	aLO = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[1])))
	aLP = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[378])))
	gh = Fn8381(m, pq+855144, 2, aLM, Xi, aLN, aLO, aLP)
	a = m.M
	if gh == Xi {
		goto b1
	}
	aLQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gh)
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
	jo = Fn8384(m, gh)
	a = m.M
	if jo == 0 {
		wU = sE
		wV = gh
		goto bZ
	}
	Xj = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < Xj {
		goto jZ
	}
	Xk = Xj + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = Xk
	if Xk != 0 {
		goto jZ
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
jZ:
	aLR = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aLS = m.G9
	aLT = m.G1
	Xl = *(*int32)(unsafe.Add(a, uint32(aLT)+uint32(_consts[361])))
	if aLR != aLS {
		goto r6
	}
	aLU = m.Env.PyDict_SetItem(m, H, Xl, jo)
	a = m.M
	Xm = aLU
r7:
	if 0 <= Xm {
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
	aLV = m.Env.PyObject_SetItem(m, H, Xl, jo)
	a = m.M
	Xm = aLV
	goto r7
r8:
	Xn = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < Xn {
		goto j0
	}
	Xo = Xn + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = Xo
	if Xo != 0 {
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
	Xp = m.G1
	aLW = *(*int32)(unsafe.Add(a, uint32(Xp)+uint32(_consts[109])))
	aLX = *(*int32)(unsafe.Add(a, uint32(Xp)+uint32(_consts[137])))
	aLY = m.Env.PyDict_SetItem(m, gi, aLW, aLX)
	a = m.M
	if aLY < 0 {
		goto j1
	}
	ps = m.G1
	wA = 0
	aLZ = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[379])))
	aL0 = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[95])))
	aL1 = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[1])))
	aL2 = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[380])))
	ex = Fn8381(m, ps+855160, wA, aLZ, wA, aL0, aL1, aL2)
	a = m.M
	if ex == wA {
		goto j1
	}
	aL3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ex)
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
	aL4 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aL5 = m.G9
	aL6 = m.G1
	Xq = *(*int32)(unsafe.Add(a, uint32(aL6)+uint32(_consts[177])))
	if aL4 != aL5 {
		goto r9
	}
	aL7 = m.Env.PyDict_SetItem(m, H, Xq, ex)
	a = m.M
	Xr = aL7
sa:
	if 0 <= Xr {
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
	aL8 = m.Env.PyObject_SetItem(m, H, Xq, ex)
	a = m.M
	Xr = aL8
	goto sa
sb:
	Xs = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < Xs {
		goto j2
	}
	Xt = Xs + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = Xt
	if Xt != 0 {
		goto j2
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
j2:
	Xu = 1096
	aL9 = m.G1
	aMa = *(*int32)(unsafe.Add(a, uint32(aL9)+uint32(_consts[75])))
	jq = Fn8383(m, ah, aMa, aa, H)
	a = m.M
	if jq == 0 {
		sP = Xu
		goto as
	}
	aMb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jq)
	a = m.M
	Xv = m.G1
	aMc = *(*int32)(unsafe.Add(a, uint32(Xv)+uint32(_consts[1])))
	aMd = *(*int32)(unsafe.Add(a, uint32(Xv)+uint32(_consts[75])))
	aMe = m.Env.PyDict_SetItem(m, aMc, aMd, jq)
	a = m.M
	if !(0 <= aMe) {
		jr = 0
		i = H
		j = b
		k = e
		l = Xu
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
	Xw = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < Xw {
		goto j3
	}
	Xx = Xw + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = Xx
	if Xx != 0 {
		goto j3
	}
	m.Env.X_Py_Dealloc(m, jq)
	a = m.M
j3:
	Xy = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Xy {
		goto j4
	}
	Xz = Xy + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = Xz
	if Xz != 0 {
		goto j4
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j4:
	XA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < XA {
		goto j5
	}
	XB = XA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = XB
	if XB != 0 {
		goto j5
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j5:
	XC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < XC {
		goto j6
	}
	XD = XC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = XD
	if XD != 0 {
		goto j6
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j6:
	wB = m.G1
	aMf = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[1])))
	aMg = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[381])))
	aMh = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[382])))
	aMi = m.Env.PyDict_SetItem(m, aMf, aMg, aMh)
	a = m.M
	if !(0 <= aMi) {
		f = b
		g = 1
		h = 1185
		goto a
	}
	wC = m.G1
	aMj = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[1])))
	aMk = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[383])))
	aMl = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[384])))
	aMm = m.Env.PyDict_SetItem(m, aMj, aMk, aMl)
	a = m.M
	if !(0 <= aMm) {
		f = b
		g = 1
		h = 1186
		goto a
	}
	wD = m.G1
	aMn = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[1])))
	aMo = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[385])))
	aMp = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[386])))
	aMq = m.Env.PyDict_SetItem(m, aMn, aMo, aMp)
	a = m.M
	if !(0 <= aMq) {
		f = b
		g = 1
		h = 1187
		goto a
	}
	aMr = m.G1
	aMs = *(*int32)(unsafe.Add(a, uint32(aMr)+uint32(_consts[32])))
	cM = Fn8378(m, aMs)
	a = m.M
	if cM == 0 {
		f = b
		g = 1
		h = 1189
		goto a
	}
	aMt = m.G22
	if cM == aMt {
		goto j7
	}
	aMu = m.G21
	if cM == aMu {
		goto j7
	}
	aMv = m.G5
	if cM != aMv {
		goto sc
	}
j7:
	aMw = m.G22
	XG = base.B2i32(cM == aMw)
sd:
	XH = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < XH {
		goto j8
	}
	XI = XH + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = XI
	if XI != 0 {
		goto j8
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
j8:
	if XG == 0 {
		goto se
	}
	aMx = m.G1
	aMy = *(*int32)(unsafe.Add(a, uint32(aMx)+uint32(_consts[381])))
	lO = Fn8378(m, aMy)
	a = m.M
	if lO != 0 {
		goto sf
	}
	f = b
	g = 1
	h = 1190
	goto a
sc:
	XE = 0
	XF = m.Env.PyObject_IsTrue(m, cM)
	a = m.M
	if XE <= XF {
		XG = XF
		goto sd
	}
	abF = 1189
	abG = cM
	abH = XE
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
	abv = 0
	an = b
	ao = e
	ap = abr
	aq = J
	ar = cO
	as = abv
	at = abv
	au = abs
	av = abt
	aw = abu
	goto h
b5:
	abq = 0
	abr = 1286
	abs = wS
	abt = abq
	abu = abq
	goto j9
ka:
	abp = 0
	an = b
	ao = e
	ap = abl
	aq = J
	ar = ez
	as = abp
	at = abp
	au = abm
	av = abn
	aw = abo
	goto h
kb:
	abk = 0
	abl = 1296
	abm = abj
	abn = abk
	abo = abk
	goto ka
kc:
	abi = 0
	an = b
	ao = e
	ap = abe
	aq = K
	ar = eA
	as = abi
	at = abi
	au = abf
	av = abg
	aw = abh
	goto h
kd:
	abd = 0
	abe = 1305
	abf = abc
	abg = abd
	abh = abd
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
	m.Env.X_Py_Dealloc(m, aaF)
	a = m.M
	goto W
se:
	sF = m.G1
	aMM = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[4])))
	XV = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[77])))
	aMN = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[95])))
	aMO = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[387])))
	I = Fn8380(m, 0, aMM, XV, XV, aMN, aMO)
	a = m.M
	if I != 0 {
		goto sh
	}
	f = b
	g = 1
	h = 1195
	goto a
sf:
	XJ = 0
	XK = m.G1
	aMz = *(*int32)(unsafe.Add(a, uint32(XK)+uint32(_consts[1])))
	aMA = *(*int32)(unsafe.Add(a, uint32(XK)+uint32(_consts[77])))
	aMB = m.Env.PyDict_SetItem(m, aMz, aMA, lO)
	a = m.M
	if !(XJ <= aMB) {
		ch = 1190
		ci = lO
		cj = XJ
		goto r
	}
	XL = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < XL {
		goto kg
	}
	XM = XL + -1
	*(*int32)(unsafe.Add(a, uint32(lO))) = XM
	if XM != 0 {
		goto kg
	}
	m.Env.X_Py_Dealloc(m, lO)
	a = m.M
kg:
	aMC = m.G1
	aMD = *(*int32)(unsafe.Add(a, uint32(aMC)+uint32(_consts[383])))
	lP = Fn8378(m, aMD)
	a = m.M
	if lP == 0 {
		f = b
		g = 1
		h = 1191
		goto a
	}
	XN = 0
	XO = m.G1
	aME = *(*int32)(unsafe.Add(a, uint32(XO)+uint32(_consts[1])))
	aMF = *(*int32)(unsafe.Add(a, uint32(XO)+uint32(_consts[78])))
	aMG = m.Env.PyDict_SetItem(m, aME, aMF, lP)
	a = m.M
	if !(XN <= aMG) {
		ch = 1191
		ci = lP
		cj = XN
		goto r
	}
	XP = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < XP {
		goto kh
	}
	XQ = XP + -1
	*(*int32)(unsafe.Add(a, uint32(lP))) = XQ
	if XQ != 0 {
		goto kh
	}
	m.Env.X_Py_Dealloc(m, lP)
	a = m.M
kh:
	aMH = m.G1
	aMI = *(*int32)(unsafe.Add(a, uint32(aMH)+uint32(_consts[385])))
	lQ = Fn8378(m, aMI)
	a = m.M
	if lQ == 0 {
		f = b
		g = 1
		h = 1192
		goto a
	}
	XR = 0
	XS = m.G1
	aMJ = *(*int32)(unsafe.Add(a, uint32(XS)+uint32(_consts[1])))
	aMK = *(*int32)(unsafe.Add(a, uint32(XS)+uint32(_consts[79])))
	aML = m.Env.PyDict_SetItem(m, aMJ, aMK, lQ)
	a = m.M
	if !(XR <= aML) {
		ch = 1192
		ci = lQ
		cj = XR
		goto r
	}
	XT = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if 1073741823 < XT {
		goto W
	}
	XU = XT + -1
	*(*int32)(unsafe.Add(a, uint32(lQ))) = XU
	if XU == 0 {
		aaF = lQ
		goto kf
	}
	goto W
sh:
	aMP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aMQ = m.G9
	XW = m.G1
	XX = *(*int32)(unsafe.Add(a, uint32(XW)+uint32(_consts[4])))
	XY = *(*int32)(unsafe.Add(a, uint32(XW)+uint32(_consts[365])))
	if aMP != aMQ {
		goto si
	}
	aMR = m.Env.PyDict_SetItem(m, I, XY, XX)
	a = m.M
	XZ = aMR
sj:
	wE = 0
	if wE <= XZ {
		goto sk
	}
	ch = 1225
	ci = I
	cj = wE
	goto r
si:
	aMS = m.Env.PyObject_SetItem(m, I, XY, XX)
	a = m.M
	XZ = aMS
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
	X0 = 0
	X1 = m.G1
	aMT = *(*int32)(unsafe.Add(a, uint32(X1)+uint32(_consts[388])))
	aMU = *(*int32)(unsafe.Add(a, uint32(X1)+uint32(_consts[120])))
	aMV = m.Env.PyDict_SetItem(m, ey, aMT, aMU)
	a = m.M
	if aMV < X0 {
		wT = X0
		goto b4
	}
	X2 = 0
	X3 = m.G1
	aMW = *(*int32)(unsafe.Add(a, uint32(X3)+uint32(_consts[109])))
	aMX = *(*int32)(unsafe.Add(a, uint32(X3)+uint32(_consts[381])))
	aMY = m.Env.PyDict_SetItem(m, ey, aMW, aMX)
	a = m.M
	if aMY < X2 {
		wT = X2
		goto b4
	}
	wF = 0
	pu = m.G1
	aMZ = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[389])))
	aM0 = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[95])))
	aM1 = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[1])))
	aM2 = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[390])))
	gj = Fn8381(m, pu+855176, 1, aMZ, wF, aM0, aM1, aM2)
	a = m.M
	if gj == wF {
		wT = wF
		goto b4
	}
	aM3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gj)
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
	X4 = 0
	aM4 = m.G1
	aM5 = *(*int32)(unsafe.Add(a, uint32(aM4)+uint32(_consts[391])))
	aM6 = Fn8388(m, I, aM5, gj)
	a = m.M
	if !(X4 <= aM6) {
		bE = gj
		bF = 1227
		bG = I
		bH = 0
		bI = X4
		goto k
	}
	X5 = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < X5 {
		goto ki
	}
	X6 = X5 + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = X6
	if X6 != 0 {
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
	X7 = m.G1
	aM7 = *(*int32)(unsafe.Add(a, uint32(X7)+uint32(_consts[41])))
	aM8 = *(*int32)(unsafe.Add(a, uint32(X7)+uint32(_consts[122])))
	aM9 = m.Env.PyDict_SetItem(m, cf, aM7, aM8)
	a = m.M
	if aM9 < 0 {
		b5 = cf
		b6 = sG
		b7 = I
		goto n
	}
	X8 = m.G1
	aNa = *(*int32)(unsafe.Add(a, uint32(X8)+uint32(_consts[121])))
	aNb = *(*int32)(unsafe.Add(a, uint32(X8)+uint32(_consts[220])))
	aNc = m.Env.PyDict_SetItem(m, cf, aNa, aNb)
	a = m.M
	if aNc < 0 {
		b5 = cf
		b6 = sG
		b7 = I
		goto n
	}
	X9 = m.G1
	aNd = *(*int32)(unsafe.Add(a, uint32(X9)+uint32(_consts[109])))
	aNe = *(*int32)(unsafe.Add(a, uint32(X9)+uint32(_consts[63])))
	aNf = m.Env.PyDict_SetItem(m, cf, aNd, aNe)
	a = m.M
	if aNf < 0 {
		b5 = cf
		b6 = sG
		b7 = I
		goto n
	}
	pw = m.G1
	aNg = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[392])))
	Ya = 0
	aNh = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[95])))
	aNi = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[1])))
	aNj = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[393])))
	gk = Fn8381(m, pw+855192, 2, aNg, Ya, aNh, aNi, aNj)
	a = m.M
	if gk == Ya {
		b5 = cf
		b6 = sG
		b7 = I
		goto n
	}
	aNk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gk)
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
	js = Fn8384(m, gk)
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
	Yb = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < Yb {
		goto kj
	}
	Yc = Yb + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = Yc
	if Yc != 0 {
		goto kj
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
kj:
	aNl = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aNm = m.G9
	aNn = m.G1
	Yd = *(*int32)(unsafe.Add(a, uint32(aNn)+uint32(_consts[223])))
	if aNl != aNm {
		goto sl
	}
	aNo = m.Env.PyDict_SetItem(m, I, Yd, js)
	a = m.M
	Ye = aNo
sm:
	Yf = 0
	if Yf <= Ye {
		goto sn
	}
	bE = js
	bF = 1239
	bG = I
	bH = 0
	bI = Yf
	goto k
sl:
	aNp = m.Env.PyObject_SetItem(m, I, Yd, js)
	a = m.M
	Ye = aNp
	goto sm
sn:
	Yg = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < Yg {
		goto kk
	}
	Yh = Yg + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = Yh
	if Yh != 0 {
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
	Yi = m.G1
	aNq = *(*int32)(unsafe.Add(a, uint32(Yi)+uint32(_consts[351])))
	aNr = *(*int32)(unsafe.Add(a, uint32(Yi)+uint32(_consts[352])))
	aNs = m.Env.PyDict_SetItem(m, cg, aNq, aNr)
	a = m.M
	if aNs < 0 {
		b5 = cg
		b6 = sH
		b7 = I
		goto n
	}
	Yj = m.G1
	aNt = *(*int32)(unsafe.Add(a, uint32(Yj)+uint32(_consts[353])))
	aNu = *(*int32)(unsafe.Add(a, uint32(Yj)+uint32(_consts[60])))
	aNv = m.Env.PyDict_SetItem(m, cg, aNt, aNu)
	a = m.M
	if aNv < 0 {
		b5 = cg
		b6 = sH
		b7 = I
		goto n
	}
	Yk = m.G1
	aNw = *(*int32)(unsafe.Add(a, uint32(Yk)+uint32(_consts[109])))
	aNx = *(*int32)(unsafe.Add(a, uint32(Yk)+uint32(_consts[122])))
	aNy = m.Env.PyDict_SetItem(m, cg, aNw, aNx)
	a = m.M
	if aNy < 0 {
		b5 = cg
		b6 = sH
		b7 = I
		goto n
	}
	py = m.G1
	aNz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[394])))
	Yl = 0
	aNA = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[95])))
	aNB = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[1])))
	aNC = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[395])))
	gl = Fn8381(m, py+855208, 2, aNz, Yl, aNA, aNB, aNC)
	a = m.M
	if gl == Yl {
		b5 = cg
		b6 = sH
		b7 = I
		goto n
	}
	aND = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gl)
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
	jt = Fn8384(m, gl)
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
	Ym = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < Ym {
		goto kl
	}
	Yn = Ym + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = Yn
	if Yn != 0 {
		goto kl
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
kl:
	aNE = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aNF = m.G9
	aNG = m.G1
	Yo = *(*int32)(unsafe.Add(a, uint32(aNG)+uint32(_consts[125])))
	if aNE != aNF {
		goto so
	}
	aNH = m.Env.PyDict_SetItem(m, I, Yo, jt)
	a = m.M
	Yp = aNH
sp:
	Yq = 0
	if Yq <= Yp {
		goto sq
	}
	bE = jt
	bF = 1247
	bG = I
	bH = 0
	bI = Yq
	goto k
so:
	aNI = m.Env.PyObject_SetItem(m, I, Yo, jt)
	a = m.M
	Yp = aNI
	goto sp
sq:
	Yr = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < Yr {
		goto km
	}
	Ys = Yr + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = Ys
	if Ys != 0 {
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
	Yt = m.G1
	aNJ = *(*int32)(unsafe.Add(a, uint32(Yt)+uint32(_consts[358])))
	aNK = *(*int32)(unsafe.Add(a, uint32(Yt)+uint32(_consts[120])))
	aNL = m.Env.PyDict_SetItem(m, co, aNJ, aNK)
	a = m.M
	if aNL < 0 {
		b5 = co
		b6 = wI
		b7 = I
		goto n
	}
	Yu = m.G1
	aNM = *(*int32)(unsafe.Add(a, uint32(Yu)+uint32(_consts[109])))
	aNN = *(*int32)(unsafe.Add(a, uint32(Yu)+uint32(_consts[381])))
	aNO = m.Env.PyDict_SetItem(m, co, aNM, aNN)
	a = m.M
	if aNO < 0 {
		b5 = co
		b6 = wI
		b7 = I
		goto n
	}
	pA = m.G1
	aNP = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[396])))
	Yv = 0
	aNQ = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[95])))
	aNR = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[1])))
	aNS = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[397])))
	gm = Fn8381(m, pA+855224, 2, aNP, Yv, aNQ, aNR, aNS)
	a = m.M
	if gm == Yv {
		b5 = co
		b6 = wI
		b7 = I
		goto n
	}
	aNT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gm)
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
	ju = Fn8384(m, gm)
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
	Yw = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < Yw {
		goto kn
	}
	Yx = Yw + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = Yx
	if Yx != 0 {
		goto kn
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
kn:
	aNU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aNV = m.G9
	aNW = m.G1
	Yy = *(*int32)(unsafe.Add(a, uint32(aNW)+uint32(_consts[361])))
	if aNU != aNV {
		goto sr
	}
	aNX = m.Env.PyDict_SetItem(m, I, Yy, ju)
	a = m.M
	Yz = aNX
ss:
	YA = 0
	if YA <= Yz {
		goto st
	}
	bE = ju
	bF = 1257
	bG = I
	bH = 0
	bI = YA
	goto k
sr:
	aNY = m.Env.PyObject_SetItem(m, I, Yy, ju)
	a = m.M
	Yz = aNY
	goto ss
st:
	YB = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < YB {
		goto ko
	}
	YC = YB + -1
	*(*int32)(unsafe.Add(a, uint32(ju))) = YC
	if YC != 0 {
		goto ko
	}
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
ko:
	YD = m.G1
	aNZ = *(*int32)(unsafe.Add(a, uint32(YD)+uint32(_consts[4])))
	aN0 = *(*int32)(unsafe.Add(a, uint32(YD)+uint32(_consts[77])))
	aN1 = m.G8
	jv = Fn8383(m, aN1, aN0, aNZ, I)
	a = m.M
	if jv == 0 {
		aQ = 1195
		aR = I
		goto i
	}
	aN2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jv)
	a = m.M
	YE = 0
	YF = m.G1
	aN3 = *(*int32)(unsafe.Add(a, uint32(YF)+uint32(_consts[1])))
	aN4 = *(*int32)(unsafe.Add(a, uint32(YF)+uint32(_consts[77])))
	aN5 = m.Env.PyDict_SetItem(m, aN3, aN4, jv)
	a = m.M
	if !(YE <= aN5) {
		bE = jv
		bF = 1195
		bG = I
		bH = 0
		bI = YE
		goto k
	}
	YG = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < YG {
		goto kp
	}
	YH = YG + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = YH
	if YH != 0 {
		goto kp
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
kp:
	YI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < YI {
		goto kq
	}
	YJ = YI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = YJ
	if YJ != 0 {
		goto kq
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
kq:
	sI = m.G1
	aN6 = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[4])))
	YK = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[78])))
	aN7 = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[95])))
	aN8 = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[398])))
	J = Fn8380(m, 0, aN6, YK, YK, aN7, aN8)
	a = m.M
	if J == 0 {
		f = b
		g = 1
		h = 1261
		goto a
	}
	aN9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aOa = m.G9
	YL = m.G1
	YM = *(*int32)(unsafe.Add(a, uint32(YL)+uint32(_consts[4])))
	YN = *(*int32)(unsafe.Add(a, uint32(YL)+uint32(_consts[365])))
	if aN9 != aOa {
		goto su
	}
	aOb = m.Env.PyDict_SetItem(m, J, YN, YM)
	a = m.M
	YO = aOb
sv:
	wK = 0
	if wK <= YO {
		goto sw
	}
	ch = 1264
	ci = J
	cj = wK
	goto r
su:
	aOc = m.Env.PyObject_SetItem(m, J, YN, YM)
	a = m.M
	YO = aOc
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
	YP = m.G1
	aOd = *(*int32)(unsafe.Add(a, uint32(YP)+uint32(_consts[388])))
	aOe = *(*int32)(unsafe.Add(a, uint32(YP)+uint32(_consts[92])))
	aOf = m.Env.PyDict_SetItem(m, cp, aOd, aOe)
	a = m.M
	if aOf < 0 {
		b5 = cp
		b6 = wL
		b7 = J
		goto n
	}
	YQ = m.G1
	aOg = *(*int32)(unsafe.Add(a, uint32(YQ)+uint32(_consts[109])))
	aOh = *(*int32)(unsafe.Add(a, uint32(YQ)+uint32(_consts[383])))
	aOi = m.Env.PyDict_SetItem(m, cp, aOg, aOh)
	a = m.M
	if aOi < 0 {
		b5 = cp
		b6 = wL
		b7 = J
		goto n
	}
	pC = m.G1
	aOj = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[399])))
	YR = 0
	aOk = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[95])))
	aOl = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[1])))
	aOm = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[400])))
	gn = Fn8381(m, pC+855240, 1, aOj, YR, aOk, aOl, aOm)
	a = m.M
	if gn == YR {
		b5 = cp
		b6 = wL
		b7 = J
		goto n
	}
	aOn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gn)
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
	YS = 0
	aOo = m.G1
	aOp = *(*int32)(unsafe.Add(a, uint32(aOo)+uint32(_consts[391])))
	aOq = Fn8388(m, J, aOp, gn)
	a = m.M
	if !(YS <= aOq) {
		YT = 0
		U = 1266
		V = J
		W = gn
		X = YS
		Y = YT
		Z = YT
		goto e
	}
	YU = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < YU {
		goto kr
	}
	YV = YU + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = YV
	if YV != 0 {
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
	YW = 0
	YX = m.G1
	aOr = *(*int32)(unsafe.Add(a, uint32(YX)+uint32(_consts[41])))
	aOs = *(*int32)(unsafe.Add(a, uint32(YX)+uint32(_consts[122])))
	aOt = m.Env.PyDict_SetItem(m, cN, aOr, aOs)
	a = m.M
	if aOt < YW {
		sM = YW
		goto au
	}
	YY = 0
	YZ = m.G1
	aOu = *(*int32)(unsafe.Add(a, uint32(YZ)+uint32(_consts[121])))
	aOv = *(*int32)(unsafe.Add(a, uint32(YZ)+uint32(_consts[220])))
	aOw = m.Env.PyDict_SetItem(m, cN, aOu, aOv)
	a = m.M
	if aOw < YY {
		sM = YY
		goto au
	}
	Y0 = 0
	Y1 = m.G1
	aOx = *(*int32)(unsafe.Add(a, uint32(Y1)+uint32(_consts[109])))
	aOy = *(*int32)(unsafe.Add(a, uint32(Y1)+uint32(_consts[63])))
	aOz = m.Env.PyDict_SetItem(m, cN, aOx, aOy)
	a = m.M
	if aOz < Y0 {
		sM = Y0
		goto au
	}
	wM = 0
	pE = m.G1
	aOA = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[401])))
	aOB = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[95])))
	aOC = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[1])))
	aOD = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[402])))
	gp = Fn8381(m, pE+855256, 2, aOA, wM, aOB, aOC, aOD)
	a = m.M
	if gp == wM {
		sM = wM
		goto au
	}
	aOE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gp)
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
	jw = Fn8384(m, gp)
	a = m.M
	if jw == 0 {
		Y2 = 0
		bE = gp
		bF = 1278
		bG = J
		bH = Y2
		bI = Y2
		goto k
	}
	Y3 = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < Y3 {
		goto ks
	}
	Y4 = Y3 + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = Y4
	if Y4 != 0 {
		goto ks
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
ks:
	aOF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aOG = m.G9
	aOH = m.G1
	Y5 = *(*int32)(unsafe.Add(a, uint32(aOH)+uint32(_consts[223])))
	if aOF != aOG {
		goto sx
	}
	aOI = m.Env.PyDict_SetItem(m, J, Y5, jw)
	a = m.M
	Y6 = aOI
sy:
	Y7 = 0
	if Y7 <= Y6 {
		goto sz
	}
	Y8 = 0
	U = 1278
	V = J
	W = jw
	X = Y7
	Y = Y8
	Z = Y8
	goto e
sx:
	aOJ = m.Env.PyObject_SetItem(m, J, Y5, jw)
	a = m.M
	Y6 = aOJ
	goto sy
sz:
	Y9 = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < Y9 {
		goto kt
	}
	Za = Y9 + -1
	*(*int32)(unsafe.Add(a, uint32(jw))) = Za
	if Za != 0 {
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
	Zb = 0
	Zc = m.G1
	aOK = *(*int32)(unsafe.Add(a, uint32(Zc)+uint32(_consts[351])))
	aOL = *(*int32)(unsafe.Add(a, uint32(Zc)+uint32(_consts[352])))
	aOM = m.Env.PyDict_SetItem(m, cO, aOK, aOL)
	a = m.M
	if aOM < Zb {
		wS = Zb
		goto b5
	}
	Zd = 0
	Ze = m.G1
	aON = *(*int32)(unsafe.Add(a, uint32(Ze)+uint32(_consts[353])))
	aOO = *(*int32)(unsafe.Add(a, uint32(Ze)+uint32(_consts[60])))
	aOP = m.Env.PyDict_SetItem(m, cO, aON, aOO)
	a = m.M
	if aOP < Zd {
		wS = Zd
		goto b5
	}
	Zf = 0
	Zg = m.G1
	aOQ = *(*int32)(unsafe.Add(a, uint32(Zg)+uint32(_consts[109])))
	aOR = *(*int32)(unsafe.Add(a, uint32(Zg)+uint32(_consts[122])))
	aOS = m.Env.PyDict_SetItem(m, cO, aOQ, aOR)
	a = m.M
	if aOS < Zf {
		wS = Zf
		goto b5
	}
	Zh = 0
	pG = m.G1
	aOT = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[403])))
	aOU = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[95])))
	aOV = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[1])))
	aOW = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[404])))
	gq = Fn8381(m, pG+855272, 2, aOT, Zh, aOU, aOV, aOW)
	a = m.M
	if gq == 0 {
		Zi = 0
		abr = 1286
		abs = Zi
		abt = Zh
		abu = Zi
		goto j9
	}
	aOX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gq)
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
	jx = Fn8384(m, gq)
	a = m.M
	if jx == 0 {
		Zj = 0
		bE = gq
		bF = 1286
		bG = J
		bH = Zj
		bI = Zj
		goto k
	}
	Zk = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < Zk {
		goto ku
	}
	Zl = Zk + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = Zl
	if Zl != 0 {
		goto ku
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
ku:
	aOY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aOZ = m.G9
	aO0 = m.G1
	Zm = *(*int32)(unsafe.Add(a, uint32(aO0)+uint32(_consts[125])))
	if aOY != aOZ {
		goto sA
	}
	aO1 = m.Env.PyDict_SetItem(m, J, Zm, jx)
	a = m.M
	Zn = aO1
sB:
	Zo = 0
	if Zo <= Zn {
		goto sC
	}
	Zp = 0
	U = 1286
	V = J
	W = jx
	X = Zo
	Y = Zp
	Z = Zp
	goto e
sA:
	aO2 = m.Env.PyObject_SetItem(m, J, Zm, jx)
	a = m.M
	Zn = aO2
	goto sB
sC:
	Zq = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < Zq {
		goto kv
	}
	Zr = Zq + -1
	*(*int32)(unsafe.Add(a, uint32(jx))) = Zr
	if Zr != 0 {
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
	Zs = 0
	Zt = m.G1
	aO3 = *(*int32)(unsafe.Add(a, uint32(Zt)+uint32(_consts[358])))
	aO4 = *(*int32)(unsafe.Add(a, uint32(Zt)+uint32(_consts[92])))
	aO5 = m.Env.PyDict_SetItem(m, ez, aO3, aO4)
	a = m.M
	if aO5 < Zs {
		abj = Zs
		goto kb
	}
	Zu = 0
	Zv = m.G1
	aO6 = *(*int32)(unsafe.Add(a, uint32(Zv)+uint32(_consts[109])))
	aO7 = *(*int32)(unsafe.Add(a, uint32(Zv)+uint32(_consts[383])))
	aO8 = m.Env.PyDict_SetItem(m, ez, aO6, aO7)
	a = m.M
	if aO8 < Zu {
		abj = Zu
		goto kb
	}
	Zw = 0
	pI = m.G1
	aO9 = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[405])))
	aPa = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[95])))
	aPb = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[1])))
	aPc = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[406])))
	gr = Fn8381(m, pI+855288, 2, aO9, Zw, aPa, aPb, aPc)
	a = m.M
	if gr == 0 {
		Zx = 0
		abl = 1296
		abm = Zx
		abn = Zw
		abo = Zx
		goto ka
	}
	aPd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gr)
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
	jy = Fn8384(m, gr)
	a = m.M
	if jy == 0 {
		Zy = 0
		bE = gr
		bF = 1296
		bG = J
		bH = Zy
		bI = Zy
		goto k
	}
	Zz = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < Zz {
		goto kw
	}
	ZA = Zz + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = ZA
	if ZA != 0 {
		goto kw
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
kw:
	aPe = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aPf = m.G9
	aPg = m.G1
	ZB = *(*int32)(unsafe.Add(a, uint32(aPg)+uint32(_consts[361])))
	if aPe != aPf {
		goto sD
	}
	aPh = m.Env.PyDict_SetItem(m, J, ZB, jy)
	a = m.M
	ZC = aPh
sE:
	ZD = 0
	if ZD <= ZC {
		goto sF
	}
	ZE = 0
	U = 1296
	V = J
	W = jy
	X = ZD
	Y = ZE
	Z = ZE
	goto e
sD:
	aPi = m.Env.PyObject_SetItem(m, J, ZB, jy)
	a = m.M
	ZC = aPi
	goto sE
sF:
	ZF = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < ZF {
		goto kx
	}
	ZG = ZF + -1
	*(*int32)(unsafe.Add(a, uint32(jy))) = ZG
	if ZG != 0 {
		goto kx
	}
	m.Env.X_Py_Dealloc(m, jy)
	a = m.M
kx:
	ZH = m.G1
	aPj = *(*int32)(unsafe.Add(a, uint32(ZH)+uint32(_consts[4])))
	aPk = *(*int32)(unsafe.Add(a, uint32(ZH)+uint32(_consts[78])))
	aPl = m.G8
	jz = Fn8383(m, aPl, aPk, aPj, J)
	a = m.M
	if jz == 0 {
		aQ = 1261
		aR = J
		goto i
	}
	aPm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jz)
	a = m.M
	ZI = 0
	ZJ = m.G1
	aPn = *(*int32)(unsafe.Add(a, uint32(ZJ)+uint32(_consts[1])))
	aPo = *(*int32)(unsafe.Add(a, uint32(ZJ)+uint32(_consts[78])))
	aPp = m.Env.PyDict_SetItem(m, aPn, aPo, jz)
	a = m.M
	if !(ZI <= aPp) {
		ZK = 0
		U = 1261
		V = J
		W = jz
		X = ZI
		Y = ZK
		Z = ZK
		goto e
	}
	ZL = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < ZL {
		goto ky
	}
	ZM = ZL + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = ZM
	if ZM != 0 {
		goto ky
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
ky:
	ZN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ZN {
		goto kz
	}
	ZO = ZN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ZO
	if ZO != 0 {
		goto kz
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
kz:
	sJ = m.G1
	aPq = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[4])))
	ZP = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[79])))
	aPr = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[95])))
	aPs = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[407])))
	K = Fn8380(m, 0, aPq, ZP, ZP, aPr, aPs)
	a = m.M
	if K == 0 {
		f = b
		g = 1
		h = 1300
		goto a
	}
	aPt = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aPu = m.G9
	ZQ = m.G1
	ZR = *(*int32)(unsafe.Add(a, uint32(ZQ)+uint32(_consts[4])))
	ZS = *(*int32)(unsafe.Add(a, uint32(ZQ)+uint32(_consts[365])))
	if aPt != aPu {
		goto sG
	}
	aPv = m.Env.PyDict_SetItem(m, K, ZS, ZR)
	a = m.M
	ZT = aPv
sH:
	wN = 0
	if wN <= ZT {
		goto sI
	}
	ch = 1303
	ci = K
	cj = wN
	goto r
sG:
	aPw = m.Env.PyObject_SetItem(m, K, ZS, ZR)
	a = m.M
	ZT = aPw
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
	ZU = 0
	ZV = m.G1
	aPx = *(*int32)(unsafe.Add(a, uint32(ZV)+uint32(_consts[388])))
	aPy = *(*int32)(unsafe.Add(a, uint32(ZV)+uint32(_consts[92])))
	aPz = m.Env.PyDict_SetItem(m, eA, aPx, aPy)
	a = m.M
	if aPz < ZU {
		abc = ZU
		goto kd
	}
	ZW = 0
	ZX = m.G1
	aPA = *(*int32)(unsafe.Add(a, uint32(ZX)+uint32(_consts[109])))
	aPB = *(*int32)(unsafe.Add(a, uint32(ZX)+uint32(_consts[385])))
	aPC = m.Env.PyDict_SetItem(m, eA, aPA, aPB)
	a = m.M
	if aPC < ZW {
		abc = ZW
		goto kd
	}
	ZY = 0
	pK = m.G1
	aPD = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[408])))
	aPE = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[95])))
	aPF = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[1])))
	aPG = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[409])))
	gs = Fn8381(m, pK+855304, 1, aPD, ZY, aPE, aPF, aPG)
	a = m.M
	if gs == 0 {
		ZZ = 0
		abe = 1305
		abf = ZZ
		abg = ZY
		abh = ZZ
		goto kc
	}
	aPH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gs)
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
	Z0 = 0
	aPI = m.G1
	aPJ = *(*int32)(unsafe.Add(a, uint32(aPI)+uint32(_consts[391])))
	aPK = Fn8388(m, K, aPJ, gs)
	a = m.M
	if !(Z0 <= aPK) {
		bE = gs
		bF = 1305
		bG = K
		bH = 0
		bI = Z0
		goto k
	}
	Z1 = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < Z1 {
		goto kA
	}
	Z2 = Z1 + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = Z2
	if Z2 != 0 {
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
	Z3 = m.G1
	aPL = *(*int32)(unsafe.Add(a, uint32(Z3)+uint32(_consts[41])))
	aPM = *(*int32)(unsafe.Add(a, uint32(Z3)+uint32(_consts[122])))
	aPN = m.Env.PyDict_SetItem(m, cP, aPL, aPM)
	a = m.M
	if aPN < 0 {
		goto av
	}
	Z4 = m.G1
	aPO = *(*int32)(unsafe.Add(a, uint32(Z4)+uint32(_consts[121])))
	aPP = *(*int32)(unsafe.Add(a, uint32(Z4)+uint32(_consts[220])))
	aPQ = m.Env.PyDict_SetItem(m, cP, aPO, aPP)
	a = m.M
	if aPQ < 0 {
		goto av
	}
	Z5 = m.G1
	aPR = *(*int32)(unsafe.Add(a, uint32(Z5)+uint32(_consts[109])))
	aPS = *(*int32)(unsafe.Add(a, uint32(Z5)+uint32(_consts[63])))
	aPT = m.Env.PyDict_SetItem(m, cP, aPR, aPS)
	a = m.M
	if aPT < 0 {
		goto av
	}
	pM = m.G1
	aPU = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[410])))
	Z6 = 0
	aPV = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[95])))
	aPW = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[1])))
	aPX = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[411])))
	gt = Fn8381(m, pM+855320, 2, aPU, Z6, aPV, aPW, aPX)
	a = m.M
	if gt == Z6 {
		goto av
	}
	aPY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gt)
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
	jA = Fn8384(m, gt)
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
	Z7 = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < Z7 {
		goto kB
	}
	Z8 = Z7 + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = Z8
	if Z8 != 0 {
		goto kB
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
kB:
	aPZ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aP0 = m.G9
	aP1 = m.G1
	Z9 = *(*int32)(unsafe.Add(a, uint32(aP1)+uint32(_consts[223])))
	if aPZ != aP0 {
		goto sJ
	}
	aP2 = m.Env.PyDict_SetItem(m, K, Z9, jA)
	a = m.M
	aaa = aP2
sK:
	aab = 0
	if aab <= aaa {
		goto sL
	}
	bE = jA
	bF = 1319
	bG = K
	bH = 0
	bI = aab
	goto k
sJ:
	aP3 = m.Env.PyObject_SetItem(m, K, Z9, jA)
	a = m.M
	aaa = aP3
	goto sK
sL:
	aac = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < aac {
		goto kC
	}
	aad = aac + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = aad
	if aad != 0 {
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
	aae = m.G1
	aP4 = *(*int32)(unsafe.Add(a, uint32(aae)+uint32(_consts[351])))
	aP5 = *(*int32)(unsafe.Add(a, uint32(aae)+uint32(_consts[352])))
	aP6 = m.Env.PyDict_SetItem(m, cQ, aP4, aP5)
	a = m.M
	if aP6 < 0 {
		goto aw
	}
	aaf = m.G1
	aP7 = *(*int32)(unsafe.Add(a, uint32(aaf)+uint32(_consts[353])))
	aP8 = *(*int32)(unsafe.Add(a, uint32(aaf)+uint32(_consts[60])))
	aP9 = m.Env.PyDict_SetItem(m, cQ, aP7, aP8)
	a = m.M
	if aP9 < 0 {
		goto aw
	}
	aag = m.G1
	aQa = *(*int32)(unsafe.Add(a, uint32(aag)+uint32(_consts[109])))
	aQb = *(*int32)(unsafe.Add(a, uint32(aag)+uint32(_consts[122])))
	aQc = m.Env.PyDict_SetItem(m, cQ, aQa, aQb)
	a = m.M
	if aQc < 0 {
		goto aw
	}
	pO = m.G1
	aQd = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[412])))
	aah = 0
	aQe = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[95])))
	aQf = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[1])))
	aQg = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[413])))
	gu = Fn8381(m, pO+855336, 2, aQd, aah, aQe, aQf, aQg)
	a = m.M
	if gu == aah {
		goto aw
	}
	aQh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gu)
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
	jB = Fn8384(m, gu)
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
	aai = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < aai {
		goto kD
	}
	aaj = aai + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = aaj
	if aaj != 0 {
		goto kD
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
kD:
	aQi = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aQj = m.G9
	aQk = m.G1
	aak = *(*int32)(unsafe.Add(a, uint32(aQk)+uint32(_consts[125])))
	if aQi != aQj {
		goto sM
	}
	aQl = m.Env.PyDict_SetItem(m, K, aak, jB)
	a = m.M
	aal = aQl
sN:
	aam = 0
	if aam <= aal {
		goto sO
	}
	bE = jB
	bF = 1327
	bG = K
	bH = 0
	bI = aam
	goto k
sM:
	aQm = m.Env.PyObject_SetItem(m, K, aak, jB)
	a = m.M
	aal = aQm
	goto sN
sO:
	aan = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < aan {
		goto kE
	}
	aao = aan + -1
	*(*int32)(unsafe.Add(a, uint32(jB))) = aao
	if aao != 0 {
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
	aap = m.G1
	aQn = *(*int32)(unsafe.Add(a, uint32(aap)+uint32(_consts[358])))
	aQo = *(*int32)(unsafe.Add(a, uint32(aap)+uint32(_consts[92])))
	aQp = m.Env.PyDict_SetItem(m, cR, aQn, aQo)
	a = m.M
	if aQp < 0 {
		goto ke
	}
	aaq = m.G1
	aQq = *(*int32)(unsafe.Add(a, uint32(aaq)+uint32(_consts[109])))
	aQr = *(*int32)(unsafe.Add(a, uint32(aaq)+uint32(_consts[385])))
	aQs = m.Env.PyDict_SetItem(m, cR, aQq, aQr)
	a = m.M
	if aQs < 0 {
		goto ke
	}
	pQ = m.G1
	aQt = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[414])))
	aQu = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[95])))
	aQv = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[1])))
	aQw = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[415])))
	gv = Fn8381(m, pQ+855352, 2, aQt, 0, aQu, aQv, aQw)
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
	aQx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gv)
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
	jC = Fn8384(m, gv)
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
	aar = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < aar {
		goto kF
	}
	aas = aar + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = aas
	if aas != 0 {
		goto kF
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
kF:
	aQy = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aQz = m.G9
	aQA = m.G1
	aat = *(*int32)(unsafe.Add(a, uint32(aQA)+uint32(_consts[361])))
	if aQy != aQz {
		goto sP
	}
	aQB = m.Env.PyDict_SetItem(m, K, aat, jC)
	a = m.M
	aau = aQB
sQ:
	aav = 0
	if aav <= aau {
		goto sR
	}
	bE = jC
	bF = 1337
	bG = K
	bH = 0
	bI = aav
	goto k
sP:
	aQC = m.Env.PyObject_SetItem(m, K, aat, jC)
	a = m.M
	aau = aQC
	goto sQ
sR:
	aaw = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < aaw {
		goto kG
	}
	aax = aaw + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = aax
	if aax != 0 {
		goto kG
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
kG:
	aay = m.G1
	aQD = *(*int32)(unsafe.Add(a, uint32(aay)+uint32(_consts[4])))
	aQE = *(*int32)(unsafe.Add(a, uint32(aay)+uint32(_consts[79])))
	aQF = m.G8
	jD = Fn8383(m, aQF, aQE, aQD, K)
	a = m.M
	if jD == 0 {
		aQ = 1300
		aR = K
		goto i
	}
	aQG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jD)
	a = m.M
	aaz = 0
	aaA = m.G1
	aQH = *(*int32)(unsafe.Add(a, uint32(aaA)+uint32(_consts[1])))
	aQI = *(*int32)(unsafe.Add(a, uint32(aaA)+uint32(_consts[79])))
	aQJ = m.Env.PyDict_SetItem(m, aQH, aQI, jD)
	a = m.M
	if !(aaz <= aQJ) {
		bE = jD
		bF = 1300
		bG = K
		bH = 0
		bI = aaz
		goto k
	}
	aaB = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < aaB {
		goto kH
	}
	aaC = aaB + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = aaC
	if aaC != 0 {
		goto kH
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
kH:
	aaD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aaD {
		goto W
	}
	aaE = aaD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aaE
	if aaE != 0 {
		goto W
	}
	aaF = K
	goto kf
sg:
	aaG = 0
	aaH = m.G1
	aQK = *(*int32)(unsafe.Add(a, uint32(aaH)+uint32(_consts[109])))
	aQL = *(*int32)(unsafe.Add(a, uint32(aaH)+uint32(_consts[416])))
	aQM = m.Env.PyDict_SetItem(m, gw, aQK, aQL)
	a = m.M
	if aQM < aaG {
		abb = aaG
		goto kI
	}
	sK = 0
	pT = m.G1
	aQN = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[417])))
	aQO = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[95])))
	aQP = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[1])))
	aQQ = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[418])))
	gx = Fn8381(m, pT+855368, sK, aQN, sK, aQO, aQP, aQQ)
	a = m.M
	if gx == sK {
		abb = sK
		goto kI
	}
	aQR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gx)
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
	aaI = 0
	aaJ = m.G1
	aQS = *(*int32)(unsafe.Add(a, uint32(aaJ)+uint32(_consts[1])))
	aQT = *(*int32)(unsafe.Add(a, uint32(aaJ)+uint32(_consts[417])))
	aQU = m.Env.PyDict_SetItem(m, aQS, aQT, gx)
	a = m.M
	if aaI <= aQU {
		goto sS
	}
	cs = gx
	ct = 1342
	cu = aaI
	goto t
kI:
	sL = 0
	j4 = b
	j5 = e
	j6 = 1342
	j7 = gw
	j8 = sL
	j9 = abb
	ka = sL
	kb = sL
	kc = sL
	goto aa
sS:
	aaK = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < aaK {
		goto kJ
	}
	aaL = aaK + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = aaL
	if aaL != 0 {
		goto kJ
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
kJ:
	aQV = m.G1
	aQW = *(*int32)(unsafe.Add(a, uint32(aQV)+uint32(_consts[417])))
	pV = Fn8378(m, aQW)
	a = m.M
	if pV == 0 {
		goto kK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	lR = Fn8382(m, pV, b+52, -2147483648)
	a = m.M
	aaM = *(*int32)(unsafe.Add(a, uint32(pV)))
	if 1073741823 < aaM {
		goto kL
	}
	aaN = aaM + -1
	*(*int32)(unsafe.Add(a, uint32(pV))) = aaN
	if aaN != 0 {
		goto kL
	}
	m.Env.X_Py_Dealloc(m, pV)
	a = m.M
kL:
	if lR == 0 {
		goto kK
	}
	aaO = 0
	aaP = m.G1
	aQX = *(*int32)(unsafe.Add(a, uint32(aaP)+uint32(_consts[1])))
	aQY = *(*int32)(unsafe.Add(a, uint32(aaP)+uint32(_consts[419])))
	aQZ = m.Env.PyDict_SetItem(m, aQX, aQY, lR)
	a = m.M
	if aaO <= aQZ {
		goto sT
	}
	cs = lR
	ct = 1350
	cu = aaO
	goto t
kK:
	f = b
	g = 1
	h = 1350
	goto a
sT:
	aaQ = *(*int32)(unsafe.Add(a, uint32(lR)))
	if 1073741823 < aaQ {
		goto kM
	}
	aaR = aaQ + -1
	*(*int32)(unsafe.Add(a, uint32(lR))) = aaR
	if aaR != 0 {
		goto kM
	}
	m.Env.X_Py_Dealloc(m, lR)
	a = m.M
kM:
	wR = m.G1
	aQ0 = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[1])))
	aQ1 = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[420])))
	aQ2 = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[7])))
	aQ3 = m.Env.PyDict_SetItem(m, aQ0, aQ1, aQ2)
	a = m.M
	if !(0 <= aQ3) {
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
	aaS = m.G1
	aQ4 = *(*int32)(unsafe.Add(a, uint32(aaS)+uint32(_consts[388])))
	aQ5 = *(*int32)(unsafe.Add(a, uint32(aaS)+uint32(_consts[137])))
	aQ6 = m.Env.PyDict_SetItem(m, cS, aQ4, aQ5)
	a = m.M
	if aQ6 < 0 {
		goto kN
	}
	aaT = m.G1
	aQ7 = *(*int32)(unsafe.Add(a, uint32(aaT)+uint32(_consts[109])))
	aQ8 = *(*int32)(unsafe.Add(a, uint32(aaT)+uint32(_consts[421])))
	aQ9 = m.Env.PyDict_SetItem(m, cS, aQ7, aQ8)
	a = m.M
	if aQ9 < 0 {
		goto kN
	}
	pW = m.G1
	aaU = 0
	aRa = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[87])))
	aRb = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[95])))
	aRc = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[1])))
	aRd = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[422])))
	gy = Fn8381(m, pW+855384, aaU, aRa, aaU, aRb, aRc, aRd)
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
	aRe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gy)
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
	aaV = 0
	aaW = m.G1
	aRf = *(*int32)(unsafe.Add(a, uint32(aaW)+uint32(_consts[1])))
	aRg = *(*int32)(unsafe.Add(a, uint32(aaW)+uint32(_consts[87])))
	aRh = m.Env.PyDict_SetItem(m, aRf, aRg, gy)
	a = m.M
	if !(aaV <= aRh) {
		gz = 1358
		gA = gy
		gB = aaV
		gC = 0
		goto K
	}
	aaX = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < aaX {
		goto kO
	}
	aaY = aaX + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = aaY
	if aaY != 0 {
		goto kO
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
kO:
	aRi = m.G1
	aRj = *(*int32)(unsafe.Add(a, uint32(aRi)+uint32(_consts[57])))
	lS = Fn8378(m, aRj)
	a = m.M
	if lS == 0 {
		goto kP
	}
	aRk = m.G1
	aRl = *(*int32)(unsafe.Add(a, uint32(aRk)+uint32(_consts[18])))
	pY = Fn8378(m, aRl)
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
	lT = Fn8382(m, lS, b+52, -2147483647)
	a = m.M
	aaZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	if 1073741823 < aaZ {
		goto kQ
	}
	aa0 = aaZ + -1
	*(*int32)(unsafe.Add(a, uint32(pY))) = aa0
	if aa0 != 0 {
		goto kQ
	}
	m.Env.X_Py_Dealloc(m, pY)
	a = m.M
kQ:
	aa1 = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < aa1 {
		goto kR
	}
	aa2 = aa1 + -1
	*(*int32)(unsafe.Add(a, uint32(lS))) = aa2
	if aa2 != 0 {
		goto kR
	}
	m.Env.X_Py_Dealloc(m, lS)
	a = m.M
kR:
	if lT == 0 {
		goto kP
	}
	aa3 = 0
	aa4 = m.G1
	aRm = *(*int32)(unsafe.Add(a, uint32(aa4)+uint32(_consts[1])))
	aRn = *(*int32)(unsafe.Add(a, uint32(aa4)+uint32(_consts[423])))
	aRo = m.Env.PyDict_SetItem(m, aRm, aRn, lT)
	a = m.M
	if !(aa3 <= aRo) {
		gz = 1417
		gA = lT
		gB = aa3
		gC = 0
		goto K
	}
	aa5 = *(*int32)(unsafe.Add(a, uint32(lT)))
	if 1073741823 < aa5 {
		goto kS
	}
	aa6 = aa5 + -1
	*(*int32)(unsafe.Add(a, uint32(lT))) = aa6
	if aa6 != 0 {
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
	aa7 = 0
	aa8 = m.G1
	aRp = *(*int32)(unsafe.Add(a, uint32(aa8)+uint32(_consts[1])))
	aRq = *(*int32)(unsafe.Add(a, uint32(aa8)+uint32(_consts[424])))
	aRr = m.Env.PyDict_SetItem(m, aRp, aRq, lU)
	a = m.M
	if !(aa7 <= aRr) {
		gz = 1
		gA = lU
		gB = aa7
		gC = 0
		goto K
	}
	aa9 = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < aa9 {
		fl = b
		goto E
	}
	aba = aa9 + -1
	*(*int32)(unsafe.Add(a, uint32(lU))) = aba
	if aba != 0 {
		fl = b
		goto E
	}
	m.Env.X_Py_Dealloc(m, lU)
	a = m.M
	fl = b
	goto E
kX:
	aRz = m.Env.PyErr_Occurred(m)
	a = m.M
	if aRz != 0 {
		fl = f
		goto E
	}
	aRA = m.G1
	aRB = m.G3
	aRC = *(*int32)(unsafe.Add(a, uint32(aRB)))
	m.Env.PyErr_SetString(m, aRC, aRA+20703)
	a = m.M
	fl = f
	goto E
kZ:
	aeT = 0
	goto k0
}
