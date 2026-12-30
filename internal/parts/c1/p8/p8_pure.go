//go:build !arm64 && !amd64

package p8

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p7"
	"unsafe"
)

func Fn4189(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o int32
	if l2 != 0 {
		goto b
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+67758)
		a = m.M
		return
	}
b:
	if l1 == 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	if i != j {
		goto c
	}
	k = m.G63
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetNone(m, l)
	a = m.M
	return
a:
	return
c:
	n = m.G15
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	m.Env.PyErr_SetNone(m, o)
	a = m.M
	goto a
}
func Fn5824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y1, acC, b, y2, ob, y3, acD, y4, y5, lF, acE, acF, y6, y7, y8, y9 int32
	var za, W, zb, zc, f, cS, q, C, zd, ze, zf, D, acG, acH, acI, zg int32
	var acJ, zh, acK, acL, iP, zi, zj, zk, acM, acN, acO, rC, acP, acQ, acR, zl int32
	var acS, zm, acT, acU, hs, zn, acV, rD, acW, lG, zo, zp, acX, acY, acZ, zq int32
	var rE, zr, zs, zt, zu, rF, zv, zw, zx, ac0, oc, ac1, od, ac2, zy, zz int32
	var oe, ac3, eu, zA, ac4, zB, ac5, zC, ac6, ac7, rG, zD, zE, ac8, ac9, rH int32
	var zF, zG, zH, zI, zJ, zK, d, ada, adb, adc, add, ade, adf, zL, zM, zN int32
	var adg, adh, zO, adi, adj, adk, zP, adl, zQ, adm, adn, e, ado, zR, adp, zS int32
	var adq, adr, dg, zT, zU, aV, ads, adt, adu, adv, zV, zW, Z, zX, zY, zZ int32
	var aW, z0, z1, adw, rI, adx, lH, z2, z3, ady, adz, adA, z4, rJ, of, adB int32
	var z5, adC, z6, adD, adE, iQ, z7, adF, adG, rK, rL, z8, z9, rM, rN, rO int32
	var Aa, Ab, og, oh, adH, adI, c, oi, Ac, Ad, Ae, Af, rP, Ag, Ah, Ai int32
	var Aj, g, adJ, Ak, adK, Al, adL, adM, rQ, Am, oj, adN, An, adO, Ao, adP int32
	var adQ, lI, adR, Ap, adS, Aq, adT, adU, rR, adV, Ar, adW, As, adX, adY, ok int32
	var bO, a4, adZ, ad0, At, lJ, cT, fx, rS, lK, rT, ol, dz, Au, Av, Aw int32
	var Ax, Ay, ad1, rU, ad2, lL, Az, AA, ad3, ad4, ad5, AB, ev, ad6, ad7, rV int32
	var lM, AC, AD, rW, rX, AE, AF, ht, om, on, ad8, dh, oo, AG, AH, AI int32
	var AJ, AK, ad9, aea, AL, AM, op, aeb, AN, di, rY, AO, AP, AQ, cU, aec int32
	var aed, AR, oq, aee, rZ, AS, r0, AT, r1, AU, r2, aef, AV, AW, aeg, aeh int32
	var aei, AX, AY, AZ, A0, A1, A2, A3, A4, aej, A5, aek, A6, ael, aem, cO int32
	var aY, A7, aen, aeo, A8, A9, Ba, Bb, Bc, or, aep, Bd, a5, aeq, r3, os int32
	var ot, ou, Be, h, ov, lN, aer, aes, aet, r4, Bf, a6, ew, cV, bG, bH int32
	var bq, bk, bh, bb, aZ, a0, a1, a2, a3, V, Y, X, J, L, K, n int32
	var k, o, r, s, t, u, v, w, x, y, z, A, B, p, ex, aeu int32
	var aev, Bg, aew, r5, Bh, r6, Bi, Bj, r7, r8, Bk, Bl, aex, aey, aez, Bm int32
	var Bn, l, ow, Bo, Bp, Bq, aeA, r9, aeB, lO, Br, Bs, aeC, aeD, aeE, Bt int32
	var ey, aeF, aeG, sa, sb, Bu, Bv, Bw, Bx, iR, By, Bz, hu, aeH, lP, BA int32
	var aeI, BB, BC, BD, BE, sc, BF, BG, BH, BI, BJ, BK, BL, ox, BM, BN int32
	var oy, i, BO, BP, BQ, aeJ, sd, aeK, oz, BR, BS, aeL, aeM, aeN, BT, BU int32
	var aeO, BV, aeP, BW, aeQ, aeR, hv, se, aeS, aeT, sf, lQ, BX, BY, sg, sh int32
	var si, BZ, B0, oA, oB, ez, aeU, lR, B1, aeV, B2, aeW, bI, B3, B4, B5 int32
	var B6, sj, B7, B8, sk, B9, Ca, sl, Cb, Cc, Cd, aeX, aeY, Ce, Cf, sm int32
	var Cg, aeZ, Ch, sn, Ci, Cj, lS, ae0, ae1, ae2, ae3, so, Ck, Cl, Cm, ae4 int32
	var ae5, ae6, sp, Cn, sq, Co, Cp, Cq, cW, Cr, Cs, ae7, sr, ss, Ct, Cu int32
	var ae8, ae9, Cv, Cw, Cx, H, Cy, Cz, CA, I, CB, CC, afa, afb, afc, afd int32
	var CD, CE, CF, hw, CG, st, CH, lT, CI, afe, aff, afg, CJ, CK, CL, CM int32
	var lU, CN, afh, CO, afi, afj, CP, oC, oD, CQ, CR, su, CS, CT, CU, CV int32
	var CW, afk, afl, afm, afn, CX, CY, CZ, oE, C0, C1, C2, C3, afo, sv, afp int32
	var lV, C4, C5, afq, afr, afs, C6, sw, oF, aft, afu, sx, sy, C7, C8, sz int32
	var sA, sB, C9, Da, oG, oH, afv, afw, hx, Db, afx, j, oI, Dc, Dd, De int32
	var Df, sC, Dg, Dh, Di, Dj, Dk, Dl, afy, afz, bz, sD, Dm, afA, oJ, Dn int32
	var afB, Do, lW, sE, Dp, afC, bN, Dq, afD, Dr, Ds, Dt, Du, afE, afF, Dv int32
	var afG, afH, afI, lX, sF, oK, Dw, afJ, afK, Dx, afL, afM, afN, sG, fy, afO int32
	var Dy, afP, Dz, DA, DB, sH, afQ, lY, oL, DC, DD, DE, DF, DG, DH, DI int32
	var fz, DJ, DK, afR, oM, DL, afS, DM, lZ, sI, DN, afT, bu, DO, afU, DP int32
	var DQ, DR, DS, afV, DT, DU, afW, afX, DV, dA, oN, DW, DX, sJ, DY, afY int32
	var afZ, af0, af1, DZ, D0, D1, D2, D3, af2, af3, D4, af4, af5, af6, l5, oO int32
	var D5, af7, af8, D6, af9, aga, agb, sK, fA, agc, sL, agd, D7, D8, D9, sM int32
	var age, l6, oP, Ea, Eb, Ec, Ed, Ee, Ef, Eg, Eh, oQ, Ei, Ej, agf, iS int32
	var agg, sN, agh, Ek, agi, sO, agj, agk, agl, agm, agn, ago, agp, sP, agq, l7 int32
	var El, Em, agr, ags, En, agt, Eo, sQ, agu, l8, Ep, Eq, agv, agw, Er, agx int32
	var Es, cX, Et, Eu, Ev, agy, Ew, agz, agA, agB, agC, sR, Ex, Ey, F, G int32
	var Ez, agD, sS, agE, l9, EA, EB, agF, agG, agH, EC, sT, ED, bP, EE, sU int32
	var EF, EG, EH, agI, sV, agJ, ma, EI, EJ, EK, agK, agL, agM, EL, dB, agN int32
	var EM, agO, EN, agP, agQ, sW, agR, agS, sX, sY, EO, EP, EQ, ER, hy, ES int32
	var iT, ET, agT, agU, hz, EU, agV, EV, EW, sZ, EX, EY, EZ, E0, E1, E2 int32
	var eA, E3, E4, E5, oR, E6, E7, agW, agX, agY, agZ, E8, E9, Fa, ag0, Fb int32
	var ag1, ag2, ag3, E, ag4, Fc, ag5, Fd, ag6, ag7, eB, Fe, ag8, ag9, aha, ahb int32
	var Ff, Fg, ahc, oS, Fh, Fi, Fj, bv, Fk, Fl, Fm, ahd, Fn, ahe, Fo, ahf int32
	var ahg, fB, Fp, ahh, ahi, Fq, Fr, oT, ahj, Fs, s0, bm, s1, Ft, Fu, dj int32
	var bA, bB, bC, ahk, ahl, Fv, oU, ahm, s2, Fw, s3, Fx, Fy, s4, oV, ahn int32
	var s5, Fz, aho, ahp, ahq, FA, FB, ahr, FC, ahs, aht, ahu, bi, FD, FE, FF int32
	var FG, ahv, s6, ahw, mb, FH, FI, ahx, ahy, ahz, FJ, s7, oW, ahA, FK, ahB int32
	var FL, ahC, ahD, hA, FM, s8, FN, FO, FP, FQ, FR, FS, FT, FU, ahE, s9 int32
	var ahF, oX, FV, FW, ahG, ahH, ahI, FX, FY, FZ, ahJ, ta, ahK, mc, F0, F1 int32
	var ahL, ahM, ahN, F2, dk, F3, ahO, tb, ahP, md, F4, F5, ahQ, ahR, ahS, F6 int32
	var eC, ahT, F7, ahU, F8, ahV, ahW, iU, F9, Ga, Gb, ahX, ahY, tc, td, Gc int32
	var Gd, Ge, Gf, Gg, Gh, me, iV, iW, Gi, Gj, Gk, Gl, Gm, Gn, te, ahZ int32
	var ah0, tf, tg, Go, Gp, th, ti, tj, Gq, Gr, oY, oZ, ah1, ah2, hB, Gs int32
	var ah3, bw, o0, Gt, Gu, Gv, Gw, Gx, Gy, tk, Gz, GA, GB, GC, o1, GD int32
	var ah4, ah5, GE, GF, tl, GG, ah6, tm, o2, GH, ah7, GI, tn, GJ, GK, mf int32
	var ah8, ah9, aia, aib, to, GL, GM, GN, aic, aid, aie, tp, GO, o3, GP, tq int32
	var GQ, tr, GR, GS, mg, mh, GT, GU, GV, ts, GW, GX, GY, aif, o4, GZ int32
	var aig, G2, aih, aii, o5, aij, aik, tt, G3, ail, aim, ain, tu, G6, G7, dC int32
	var dD, fC, G8, Ha, Hb, Hc, Hd, He, Hf, Hg, Hh, eD, aio, Hi, aip, Hj int32
	var aiq, air, hC, Hk, ais, Hl, Hm, ait, Hn, aiu, Ho, aiv, aiw, hD, Hp, aix int32
	var Hq, Hr, Hs, Ht, N, O, P, Q, R, aiy, Hu, aiz, Hv, aiA, aiB, iX int32
	var Hw, Hx, aiC, aiD, Hy, aiE, Hz, aiF, aiG, cY, HA, aiH, aiI, HB, HC, HD int32
	var aiJ, tv, o6, HE, o7, HF, HG, aiK, aiL, fD, aiM, HH, aiN, HI, aiO, aiP int32
	var dE, HJ, HK, aiQ, HL, aiR, HM, aiS, aiT, iY, HN, aiU, aiV, tw, tx, HO int32
	var HP, HQ, HR, ty, HS, mi, HT, dF, HU, HV, HW, HX, mj, aiW, HY, aiX int32
	var HZ, aiY, aiZ, dl, H0, H1, ai0, ai1, cZ, H2, tz, H3, H4, H5, H6, ai2 int32
	var H7, ai3, H8, ai4, ai5, iZ, ai6, ai7, H9, Ia, ai8, Ib, ai9, Ic, aja, ajb int32
	var c0, Id, Ie, ajc, ajd, If, Ig, Ih, aje, tA, o8, Ii, o9, T, U, S int32
	var ajf, Ij, ajg, Ik, ajh, aji, c1, tB, Il, tC, i0, ajj, Im, ajk, ajl, In int32
	var bQ, pa, Io, Ip, tD, Iq, Ir, mk, Is, It, ajm, ajn, ajo, Iu, tE, ajp int32
	var ajq, i1, Iv, Iw, tF, Ix, Iy, Iz, IA, IB, ajr, ajs, ajt, IC, ID, IE int32
	var IF, IG, aju, tG, ajv, ml, IH, II, ajw, ajx, ajy, IJ, dG, ajz, IK, ajA int32
	var IL, ajB, ajC, tH, IM, IN, ajD, ajE, tI, tJ, IO, IP, IQ, IR, IS, i2 int32
	var mm, IT, ajF, dH, IU, IV, tK, IW, IX, IY, IZ, bR, ajG, ajH, ajI, ajJ int32
	var I0, I1, I2, I3, I4, ajK, I5, ajL, I6, ajM, ajN, dm, ajO, ajP, ajQ, ajR int32
	var I7, I8, I9, Ja, Jb, br, ajS, Jc, ajT, Jd, ajU, ajV, dn, ajW, ajX, ajY int32
	var ajZ, Je, Jf, pb, aj0, Jg, aj1, Jh, aj2, aj3, do, aj4, aj5, aj6, aj7, Ji int32
	var Jj, Jk, Jl, Jm, bl, tL, aj8, aj9, fE, aka, Jn, akb, Jo, akc, akd, tM int32
	var Jp, Jq, ake, akf, mn, tN, akg, akh, tO, mo, Jr, Js, tP, tQ, tR, Jt int32
	var Ju, mp, pc, pd, aki, bj, Jv, Jw, tS, Jx, Jy, tT, akj, Jz, akk, JA int32
	var akl, akm, dp, akn, ako, akp, akq, JB, JC, pe, JD, JE, JF, bJ, JG, JH int32
	var akr, aks, akt, aku, akv, JI, JJ, JK, akw, akx, mq, tU, aky, akz, tV, mr int32
	var JL, JM, tW, tX, tY, JN, JO, pf, ms, pg, akA, dI, JP, JQ, tZ, JR int32
	var JS, hE, akB, akC, akD, akE, JT, JU, JV, JW, JX, akF, JY, akG, JZ, akH int32
	var akI, dq, akJ, akK, akL, akM, J0, J1, J2, J3, J4, ph, J5, akN, akO, eE int32
	var akP, J6, akQ, J7, akR, akS, hF, akT, akU, t0, mt, J8, J9, t1, t2, Ka int32
	var Kb, pi, pj, fF, akV, akW, mu, Kc, akX, Kd, pk, akY, Ke, Kf, t3, Kg int32
	var Kh, Ki, Kj, Kk, Kl, Km, Kn, Ko, pl, Kp, Kq, Kr, bK, mv, Ks, Kt int32
	var mw, Ku, akZ, ak0, dJ, Kv, Kw, Kx, mx, ak1, ak2, ak3, Ky, Kz, KA, KB int32
	var i3, KC, KD, my, KE, ak4, ak5, ak6, KF, KG, t4, KH, KI, pm, i4, KJ int32
	var t5, ak7, ak8, i5, t6, KK, KL, t7, KM, KN, t8, KO, ak9, ala, alb, KP int32
	var KQ, KR, KS, KT, KU, KV, pn, KW, KX, KY, po, KZ, alc, ald, eF, ale int32
	var K0, alf, K1, alg, alh, hG, ali, alj, t9, mz, K2, K3, ua, ub, K4, K5 int32
	var fG, pp, pq, alk, all, hH, K6, i6, alm, K7, K8, K9, La, Lb, Lc, Ld int32
	var Le, Lf, hI, aln, uc, Lg, alo, alp, Lh, alq, Li, alr, als, alt, Lj, Lk int32
	var cP, Ll, ud, Lm, alu, alv, alw, Ln, Lo, alx, aly, alz, ue, alA, alB, alC int32
	var Lp, alD, alE, Lq, alF, alG, alH, hJ, Lr, Ls, alI, alJ, alK, Lt, Lu, Lv int32
	var Lw, dr, uf, alL, alM, alN, mA, Lx, ug, uh, Ly, alO, alP, alQ, ui, Lz int32
	var LA, uj, i7, LB, uk, LC, alR, alS, dK, ul, LD, LE, um, LF, LG, un int32
	var LH, uo, LI, pr, LJ, alT, alU, i8, up, LK, LL, LM, LN, LO, alV, alW int32
	var alX, LP, LQ, LR, uq, ur, us, ut, uu, uv, LS, ps, pt, pu, pv, pw int32
	var px, py, pz, uw, mB, mC, mD, LT, LU, LV, LW, LX, LY, LZ, L0, Ma int32
	var Mb, Mc, Md, alY, alZ, Me, Mf, al0, Mg, al1, Mh, al2, al3, hK, ux, al4 int32
	var al5, uy, mE, Mi, Mj, uz, uA, uB, Mk, Ml, pA, i9, pB, al6, hL, Mm int32
	var al7, pC, Mn, Mo, Mp, Mq, uC, Mr, Ms, uD, Mt, Mu, Mv, al8, al9, ama int32
	var ja, Mw, amb, amc, amd, Mx, My, ds, uE, Mz, uF, mF, ame, MA, amf, amg int32
	var MB, dL, amh, MC, MD, ME, mG, ami, amj, fH, MF, MG, MH, MI, MJ, MK int32
	var mH, ML, amk, MM, aml, amm, MN, jb, amn, MO, MP, MQ, MR, MS, amo, amp int32
	var amq, MT, MU, uG, uH, uI, uJ, uK, uL, pD, uM, uN, uO, pE, MV, MW int32
	var MX, MY, MZ, M0, M1, M2, uP, bc, bd, be, bf, bg, amr, M3, ams, M4 int32
	var amt, amu, dt, amv, amw, amx, amy, M5, M6, pF, M7, M8, M9, uQ, Na, uR int32
	var Nb, amz, Nc, amA, amB, Nd, eG, pG, Ne, Nf, uS, Ng, Nh, pH, Ni, Nj int32
	var Nk, amC, Nl, amD, Nm, amE, amF, c2, Nn, amG, No, amH, amI, amJ, Np, amK int32
	var amL, Nq, amM, Nr, Ns, Nt, hM, Nu, Nv, Nw, amN, amO, Nx, uT, uU, Ny int32
	var Nz, amP, pI, pJ, pK, uV, uW, NA, NB, uX, NC, ND, NE, jc, hN, hO int32
	var eH, bD, du, cQ, cR, bx, bo, bs, bp, c3, amQ, bn, NF, NG, NH, uY int32
	var NI, NJ, uZ, NK, amR, u0, amS, mI, NL, NM, amT, amU, amV, NN, eI, amW int32
	var NO, amX, NP, amY, amZ, eJ, NQ, u1, NR, NS, am0, am1, u2, mJ, NT, NU int32
	var u3, u4, NV, NW, hP, pL, pM, am2, am3, pN, NX, NY, NZ, N0, bt, N1 int32
	var N2, N3, am4, N4, am5, N5, am6, am7, jd, mK, am8, N6, am9, N7, ana, anb int32
	var N8, anc, and, ane, anf, N9, Oa, pO, u5, Ob, Oc, Od, Oe, ang, anh, Of int32
	var u6, Og, Oh, mL, Oi, ani, Oj, u7, anj, ank, dv, pP, Ok, Ol, u8, Om int32
	var On, mM, Oo, Op, anl, anm, Oq, ann, ano, anp, anq, u9, Or, Os, anr, ans int32
	var pQ, Ot, ant, anu, anv, va, Ou, anw, anx, pR, Ov, Ow, eK, Ox, vb, anz int32
	var anA, anB, Oy, eL, pS, Oz, OA, vc, OB, OC, vd, OD, OE, anC, anD, anE int32
	var anF, anG, anH, OF, anI, anJ, anK, OG, anL, OH, anM, anN, hQ, OI, OJ, OK int32
	var pT, OL, anO, OM, anP, anQ, ON, eM, pU, OO, OP, ve, OQ, OR, hR, pV int32
	var OS, OT, anR, OU, anS, OV, OW, anT, anU, anV, anW, OX, OY, anX, OZ, anY int32
	var O0, O1, anZ, vf, an0, mN, O2, O3, an1, an2, an3, O4, an4, vg, an5, pW int32
	var an6, an7, vh, vi, O5, O6, vj, vk, vl, O7, O8, pX, pY, an8, an9, hS int32
	var O9, aoa, hT, pZ, Pa, Pb, Pc, Pd, vm, Pe, Pf, aob, Pg, aoc, Ph, aod int32
	var Pi, aoe, Pj, Pk, Pl, Pm, aof, vn, Pn, aog, aoh, fI, Po, Pp, Pq, Pr int32
	var mO, Ps, aoi, aoj, fJ, Pt, Pu, Pv, Pw, Px, Py, mP, aok, aol, aom, Pz int32
	var fK, p0, PA, PB, PC, PD, PE, PF, PG, PH, mQ, vo, aon, PI, aoo, aop int32
	var PJ, p1, p2, PK, PL, PM, PN, PO, PP, PQ, PR, PS, aoq, vp, aor, mR int32
	var PT, PU, aos, aot, aou, PV, eN, aov, aow, vq, vr, PW, PX, PY, PZ, je int32
	var P0, mS, P1, p3, P2, P3, P4, P5, mT, P6, P7, c4, c5, c6, P8, aox int32
	var vs, aoy, mU, P9, Qa, aoz, aoA, aoB, Qb, vt, p4, aoC, Qc, aoD, Qd, aoE int32
	var aoF, dM, vu, Qe, Qf, aoG, aoH, Qg, Qh, eO, Qi, aoI, Qj, vv, aoJ, aoK int32
	var aoL, p5, Qk, Ql, Qm, Qn, Qo, vw, Qp, aoM, aoN, Qq, aoO, aoP, aoQ, aoR int32
	var vx, vy, aoS, aoT, vz, vA, Qr, Qs, Qt, Qu, jf, Qv, Qw, mV, aoU, bL int32
	var Qx, Qy, vB, Qz, QA, QB, QC, mW, aoV, aoW, aoX, aoY, QD, QE, QF, hU int32
	var QG, aoZ, ao0, mX, vC, ao1, QH, ao2, QI, ao3, ao4, eP, vD, QJ, QK, QL int32
	var ao5, QM, ao6, QN, ao7, ao8, vE, QO, QP, QQ, mY, QR, ao9, apa, QS, QT int32
	var jg, apb, apc, fL, QU, QV, vF, QW, QX, vG, mZ, vH, by, QY, QZ, Q0 int32
	var apd, Q1, Q2, ape, apf, Q3, bE, p6, Q4, Q5, vI, Q6, apg, aph, api, apj int32
	var Q7, Q8, Q9, hV, Ra, Rb, apk, Rc, Rd, apl, vJ, apm, bF, apn, Re, Rf int32
	var apo, app, apq, apr, Rg, Rh, Ri, hW, Rj, aps, apt, apu, apv, Rk, Rl, Rm int32
	var Rn, apw, vK, Ro, apx, apy, bS, Rp, Rq, Rr, apz, vL, apA, m0, Rs, Rt int32
	var apB, apC, apD, Ru, vM, p7, apE, apF, vN, m1, Rv, Rw, vO, vP, vQ, Rx int32
	var Ry, fM, p8, p9, apG, qa, Rz, RA, vR, RB, RC, RD, RE, RF, RG, RH int32
	var apH, apI, apJ, RI, RJ, RK, RL, RM, vS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, apK, vT, RN, apL, apM, bM, apN, apO, RO, apP, RP int32
	var apQ, apR, dw, apS, apT, apU, apV, RQ, RR, RS, RT, RU, jh, dN, RV, RW int32
	var apW, apX, apY, apZ, RX, RY, RZ, R0, R1, R2, b5, vU, R3, ap0, ap1, ap2 int32
	var dx, R4, vV, m2, hX, ap3, ap4, ji, ap5, ap6, jj, R5, R6, R7, ap7, ap8 int32
	var ap9, R8, R9, aqa, Sa, aqb, aqc, aqd, Sb, Sc, Sd, aqe, aqf, aqg, aqh, vW int32
	var Se, Sf, vX, aqi, aqj, aqk, Sg, Sh, vY, Si, aql, aqm, Sj, aqn, aqo, aqp int32
	var hY, Sk, aqq, Sl, Sm, Sn, So, qb, aqr, aqs, Sp, Sq, c7, aqt, aqu, jk int32
	var Sr, Ss, aqv, aqw, aqx, St, Su, aqy, aqz, jl, Sv, aqA, aqB, aqC, Sw, Sx int32
	var qc, Sy, Sz, SA, SB, aqD, SC, aqE, SD, aqF, aqG, dy, aqH, aqI, aqJ, aqK int32
	var SE, SF, SG, SH, SI, aqL, aqM, SJ, vZ, aqN, SK, aqO, SL, aqP, aqQ, jm int32
	var v0, aqR, aqS, v1, m3, SM, SN, v2, v3, v4, SO, SP, qd, qe, m4, aqT int32
	var aqU, qf, SQ, SR, v5, SS, ST, v6, SU, SV, SW, aqV, SX, qg, aqW, aqX int32
	var jn, aqY, SY, aqZ, aq0, SZ, S0, S1, S2, S3, v7, v8, v9, S4, S5, wa int32
	var wb, wc, qh, qi, qj, qk, jo, jp, jq, S6, S7, S8, S9, Ta, ql, hZ int32
	var h0, Tb, Tc, Td, Te, Tf, Tg, wd, we, wf, wg, Th, wh, qm, Ti, Tj int32
	var Tk, Tl, Tm, Tn, wi, To, Tp, Tq, Tr, Ts, Tt, Tu, Tv, Tw, Tx, qn int32
	var qo, qp, qq, qr, qs, wj, wk, wl, wm, wn, wo, wp, wq, wr, ws, wt int32
	var wu, wv, Ty, Tz, TA, TB, TC, TD, TE, TF, fN, fO, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, ww, wx, wy, wz, wA, wB, wC, wD, wE, wF, wG int32
	var wH, fY, fZ, f0, TG, TH, TI, TJ, wI, wJ, wK, wL, wM, wN, wO, wP int32
	var wQ, wR, wS, wT, wU, wV, wW, TK, qt, wX, wY, wZ, w0, w1, w2, w3 int32
	var w4, w5, w6, w7, w8, w9, xa, xb, m5, m6, m7, m8, m9, na, jr, qu int32
	var qv, qw, qx, TL, TM, TN, TO, TP, TQ, TR, TS, TT, TU, TV, xc, qy int32
	var xd, xe, TW, TX, xf, aq1, aq2, aq3, aq4, aq5, qz, qA, TY, TZ, T1, T2 int32
	var T3, T4, T5, T6, T7, T8, T9, Ua, Ub, Uc, Ud, Ue, xg, xh, xi, h1 int32
	var h2, xj, xk, xl, xm, xn, qB, Uf, Ug, f1, f2, f3, f4, f5, f6, f7 int32
	var f8, Uh, Ui, Uj, Uk, Ul, Um, Un, Uo, Up, Uq, Ur, xo, xp, xq, xr int32
	var xs, xt, xu, xv, xw, xx, Us, Ut, nb, nc, nd, Uu, Uv, Uw, ne, nf int32
	var ng, nh, Ux, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl int32
	var gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC int32
	var gD, gE, gF, Uy, Uz, UA, UB, UC, UD, UE, UF, UG, UH, UI, UJ, UK int32
	var UL, UM, UN, UO, UP, UQ, UR, US, UT, UU, UV, UW, UX, UY, UZ, U0 int32
	var U1, U2, U3, U4, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD int32
	var jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT int32
	var jU, jV, jW, jX, jY, jZ, xy, j0, j1, U5, U6, U7, U8, U9, aq6, Va int32
	var Vb, aq7, aq8, aq9, ni, nj, xz, xA, Vc, Vd, Ve, Vf, Vg, Vh, Vi, Vj int32
	var Vk, Vl, Vm, Vn, Vo, Vp, Vq, Vr, Vs, Vt, Vu, Vv, Vw, Vx, Vy, Vz int32
	var VA, VB, VC, VD, VE, VF, VG, VH, VI, VJ, VK, VL, VM, VN, VO, VP int32
	var VQ, VR, VS, VT, VU, VV, VW, VX, VY, VZ, V0, V1, V2, V3, V4, V5 int32
	var V6, V7, V8, V9, Wa, Wb, Wc, Wd, We, Wf, Wg, Wh, Wi, Wj, Wk, Wl int32
	var Wm, Wn, Wo, Wp, Wq, Wr, Ws, Wt, Wu, Wv, Ww, Wx, Wy, Wz, WA, WB int32
	var nk, gG, WC, WD, ara, xB, WE, arb, arc, xC, xD, xE, xF, xG, xH, xI int32
	var xJ, xK, xL, xM, xN, xO, xP, xQ, xR, xS, xT, xU, xV, xW, xX, xY int32
	var xZ, x0, x1, x2, x3, x4, x5, x6, x7, x8, x9, ya, yb, nl, WF, WG int32
	var WH, WI, WJ, WK, WL, WM, WN, WO, WP, WQ, WR, WS, WT, WU, WV, WW int32
	var WX, WY, WZ, W0, W1, W2, W3, W4, W5, W6, W7, W8, W9, Xa, Xb, Xc int32
	var Xd, Xe, Xf, Xg, Xh, Xi, Xj, Xk, Xl, Xm, Xn, Xo, Xp, Xq, Xr, Xs int32
	var Xt, Xu, a9, Xv, qC, qD, qE, Xw, qF, qG, qH, qI, Xx, Xy, qJ, qK int32
	var qL, Xz, XA, aX, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var XB, a7, XC, a8, XD, XE, XF, XG, XH, XI, XJ, XK, XL, XM, XN, XO int32
	var XP, XQ, XR, XS, XT, XU, XV, XW, XX, XY, XZ, X0, X1, X2, X3, X4 int32
	var X5, X6, X7, X8, X9, Ya, Yb, Yc, Yd, Ye, Yf, Yg, Yh, Yi, Yj, Yk int32
	var Yl, Ym, Yn, Yo, Yp, Yq, Yr, Ys, Yt, Yu, Yv, Yw, Yx, Yy, Yz, YA int32
	var YB, YC, YD, YE, YF, YG, YH, YI, YJ, YK, YL, YM, YN, YO, YP, YQ int32
	var YR, YS, YT, YU, YV, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int32
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg int32
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, yc int32
	var yd, ye, yf, yg, yh, yi, yj, yk, yl, ym, yn, yo, yp, yq, yr, ys int32
	var yt, yu, yv, yw, yx, yy, yz, yA, yB, yC, yD, yE, yF, yG, yH, yI int32
	var yJ, yK, yL, yM, yN, yO, yP, yQ, yR, yS, yT, yU, yV, yW, yX, yY int32
	var j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh int32
	var ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx int32
	var ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN int32
	var kO, kP, YW, nm, kQ, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx int32
	var ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN int32
	var nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3 int32
	var n4, n5, n6, n7, n8, n9, oa, YX, YY, YZ, Y0, Y1, Y2, Y3, Y4, Y5 int32
	var Y6, Y7, Y8, Y9, Za, Zb, Zc, Zd, Ze, Zf, Zg, Zh, Zi, Zj, Zk, Zl int32
	var Zm, Zn, Zo, Zp, Zq, Zr, Zs, Zt, Zu, Zv, Zw, Zx, Zy, Zz, ZA, ZB int32
	var ZC, ZD, ZE, ZF, ZG, ZH, ZI, ZJ, ZK, ZL, ZM, ZN, h3, h4, h5, h6 int32
	var h7, h8, h9, ZO, ZP, ZQ, ZR, ZS, ZT, ZU, ZV, ZW, ZX, ZY, ZZ, Z0 int32
	var Z1, Z2, Z3, Z4, Z5, Z6, Z7, Z8, Z9, aaa, aab, aac, aad, aae, ba, aaf int32
	var aag, aah, aai, aaj, aak, aal, aam, aan, aao, aap, aaq, aar, aas, aat, aau, aav int32
	var aaw, aax, aay, aaz, aaA, aaB, aaC, aaD, aaE, aaF, aaG, aaH, aaI, aaJ, aaK, aaL int32
	var aaM, aaN, aaO, aaP, aaQ, aaR, aaS, aaT, aaU, aaV, yZ, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, qM, qN, qO, qP, aa, gH, gI int32
	var gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int32
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, kR, kS, kT int32
	var kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9 int32
	var la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp int32
	var lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, aaW, c8 int32
	var dO, c9, dP, fw, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int32
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, da, db, dc, dd int32
	var de, df, qQ, aaX, aaY, qR, aaZ, aa0, aa1, aa2, aa3, aa4, aa5, aa6, aa7, aa8 int32
	var aa9, aba, abb, abc, abd, abe, abf, y0, qS, qT, qU, qV, qW, qX, qY, qZ int32
	var q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, rb, rc, rd, re, rf int32
	var rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv int32
	var rw, rx, ry, rz, abg, abh, rA, ia, rB, lE, ib, ic, id, ie, ig, ih int32
	var ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix int32
	var iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN int32
	var iO, abi, abj, abk, abl, abm, abn, abo, abp, abq, abr, abs, abt, abu, abv, abw int32
	var abx, aby, abz, abA, abB, abC, abD, abE, abF, abG, abH, abI, abJ, abK, abL, abM int32
	var abN, abO, abP, abQ, abR, abS, abT, abU, abV, abW, abX, abY, abZ, ab0, ab1, ab2 int32
	var ab3, ab4, ab5, ab6, ab7, ab8, ab9, aca, acb, acc, acd, ace, acf, acg, ach, aci int32
	var acj, ack, acl, acm, acn, aco, acp, acq, acr, acs, act, acu, acv, acw, acx, acy int32
	var acz, acA, acB int32
	_, _, _, _, _, _, _, _, _, _, _ = acE, ae3, ae6, aib, aie, ajo, amJ, anq, aoR, aq5, aq9
	y1 = 0
	acC = m.G0
	b = acC - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = y1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = y1
	y2 = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(y2)+uint32(_consts[2])))
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)+uint32(_consts[3])))
	if y3 < 1 {
		goto cD
	}
	acD = *(*int32)(unsafe.Add(a, uint32(ob)+16))
	if acD != 12 {
		goto cD
	}
	y4 = m.G1
	y5 = y3 + -1
	*(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[3]))) = y5
	lF = *(*int32)(unsafe.Add(a, uint32(y4+951652+y5<<2)+1940))
	*(*int32)(unsafe.Add(a, uint32(lF)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(lF))) = 0
	acE = m.Env.PyObject_Init(m, lF, ob)
	a = m.M
	m.Env.PyObject_GC_Track(m, lF)
	a = m.M
	f = lF
hS:
	cS = 0
	q = m.Env.PyDict_New(m)
	a = m.M
	if q != 0 {
		goto hT
	}
	zd = 313
	ze = 0
hU:
	zf = 0
	qM = zd
	qN = ze
	qO = zf
	qP = zf
V:
	aa = 0
	gH = aa
	gI = f
	gJ = qM
	gK = qN
	gL = qO
	gM = qP
	gN = aa
	gO = aa
	gP = aa
	gQ = aa
	gR = aa
	gS = aa
	gT = aa
	gU = aa
	gV = aa
	gW = aa
	gX = aa
	gY = aa
	gZ = aa
	g0 = aa
	g1 = aa
	g2 = aa
	g3 = aa
	g4 = aa
	g5 = aa
	g6 = aa
	g7 = aa
	g8 = aa
	g9 = aa
	ha = aa
	hb = aa
	hc = aa
	hd = aa
	he = aa
	hf = aa
	hg = aa
	hh = aa
	hi = aa
	hj = aa
	hk = aa
	hl = aa
	hm = aa
	hn = aa
	ho = aa
	hp = aa
	hq = aa
	hr = cS
j:
	kR = b
	kS = gH
	kT = gI
	kU = gJ
	kV = gK
	kW = gL
	kX = gM
	kY = gN
	kZ = gO
	k0 = gP
	k1 = gQ
	k2 = gR
	k3 = gS
	k4 = gT
	k5 = gU
	k6 = gV
	k7 = gW
	k8 = gX
	k9 = gY
	la = gZ
	lb = g0
	lc = g1
	ld = g2
	le = g3
	lf = g4
	lg = g5
	lh = g6
	li = g7
	lj = g8
	lk = g9
	ll = ha
	lm = hb
	ln = hc
	lo = hd
	lp = he
	lq = hf
	lr = hg
	ls = hh
	lt = hi
	lu = hj
	lv = hk
	lw = hl
	lx = hm
	ly = hn
	lz = ho
	lA = hp
	lB = hq
	lC = hr
	lD = 0
w:
	aaW = 0
	c8 = kR
	dO = kS
	c9 = aaW
	dP = kT
	fw = kU
	dQ = kV
	dR = kW
	dS = kX
	dT = kY
	dU = kZ
	dV = k0
	dW = k1
	dX = k2
	dY = k3
	dZ = k4
	d0 = k5
	d1 = k6
	d2 = k7
	d3 = k8
	d4 = k9
	d5 = la
	d6 = lb
	d7 = lc
	d8 = ld
	d9 = le
	ea = lf
	eb = lg
	ec = lh
	ed = li
	ee = lj
	ef = lk
	eg = ll
	eh = lm
	ei = ln
	ej = lo
	ek = lp
	el = lq
	em = lr
	en = ls
	eo = lt
	ep = lu
	eq = lv
	er = lw
	es = lx
	et = ly
	da = lz
	db = lA
	dc = lB
	dd = lC
	de = lD
	df = aaW
e:
	qQ = *(*int32)(unsafe.Add(a, uint32(c8)+204))
	if qQ == 0 {
		goto W
	}
	aaX = *(*int32)(unsafe.Add(a, uint32(qQ)))
	if 1073741823 < aaX {
		goto W
	}
	aaY = aaX + -1
	*(*int32)(unsafe.Add(a, uint32(qQ))) = aaY
	if aaY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, qQ)
	a = m.M
W:
	qR = *(*int32)(unsafe.Add(a, uint32(c8)+200))
	if qR == 0 {
		goto X
	}
	aaZ = *(*int32)(unsafe.Add(a, uint32(qR)))
	if 1073741823 < aaZ {
		goto X
	}
	aa0 = aaZ + -1
	*(*int32)(unsafe.Add(a, uint32(qR))) = aa0
	if aa0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, qR)
	a = m.M
X:
	if da == 0 {
		goto Y
	}
	aa1 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aa1 {
		goto Y
	}
	aa2 = aa1 + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = aa2
	if aa2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
Y:
	if db == 0 {
		goto Z
	}
	aa3 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aa3 {
		goto Z
	}
	aa4 = aa3 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = aa4
	if aa4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
Z:
	if dc == 0 {
		goto aa
	}
	aa5 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < aa5 {
		goto aa
	}
	aa6 = aa5 + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = aa6
	if aa6 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
aa:
	if dd == 0 {
		goto ab
	}
	aa7 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < aa7 {
		goto ab
	}
	aa8 = aa7 + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = aa8
	if aa8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
ab:
	if de == 0 {
		goto ac
	}
	aa9 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < aa9 {
		goto ac
	}
	aba = aa9 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = aba
	if aba != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
ac:
	if df == 0 {
		goto ad
	}
	abb = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < abb {
		goto ad
	}
	abc = abb + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = abc
	if abc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
ad:
	if c9 == 0 {
		goto ae
	}
	abd = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < abd {
		goto ae
	}
	abe = abd + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = abe
	if abe != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
ae:
	abf = m.G1
	Fn5697(m, abf+56353, fw, abf+1906)
	a = m.M
	y0 = 0
	if dQ == y0 {
		rA = c8
		ia = dO
		rB = y0
		lE = dP
		ib = dR
		ic = dS
		id = dT
		ie = dU
		ig = dV
		ih = dW
		ii = dX
		ij = dY
		ik = dZ
		il = d0
		im = d1
		in = d2
		io = d3
		ip = d4
		iq = d5
		ir = d6
		is = d7
		it = d8
		iu = d9
		iv = ea
		iw = eb
		ix = ec
		iy = ed
		iz = ee
		iA = ef
		iB = eg
		iC = eh
		iD = ei
		iE = ej
		iF = ek
		iG = el
		iH = em
		iI = en
		iJ = eo
		iK = ep
		iL = eq
		iM = er
		iN = es
		iO = et
		goto af
	}
	qS = c8
	qT = dO
	qU = y0
	qV = dP
	qW = dQ
	qX = dR
	qY = dS
	qZ = dT
	q0 = dU
	q1 = dV
	q2 = dW
	q3 = dX
	q4 = dY
	q5 = dZ
	q6 = d0
	q7 = d1
	q8 = d2
	q9 = d3
	ra = d4
	rb = d5
	rc = d6
	rd = d7
	re = d8
	rf = d9
	rg = ea
	rh = eb
	ri = ec
	rj = ed
	rk = ee
	rl = ef
	rm = eg
	rn = eh
	ro = ei
	rp = ej
	rq = ek
	rr = el
	rs = em
	rt = en
	ru = eo
	rv = ep
	rw = eq
	rx = er
	ry = es
	rz = et
hV:
	abg = *(*int32)(unsafe.Add(a, uint32(qW)))
	if 1073741823 < abg {
		rA = qS
		ia = qT
		rB = qU
		lE = qV
		ib = qX
		ic = qY
		id = qZ
		ie = q0
		ig = q1
		ih = q2
		ii = q3
		ij = q4
		ik = q5
		il = q6
		im = q7
		in = q8
		io = q9
		ip = ra
		iq = rb
		ir = rc
		is = rd
		it = re
		iu = rf
		iv = rg
		iw = rh
		ix = ri
		iy = rj
		iz = rk
		iA = rl
		iB = rm
		iC = rn
		iD = ro
		iE = rp
		iF = rq
		iG = rr
		iH = rs
		iI = rt
		iJ = ru
		iK = rv
		iL = rw
		iM = rx
		iN = ry
		iO = rz
		goto af
	}
	abh = abg + -1
	*(*int32)(unsafe.Add(a, uint32(qW))) = abh
	if abh != 0 {
		rA = qS
		ia = qT
		rB = qU
		lE = qV
		ib = qX
		ic = qY
		id = qZ
		ie = q0
		ig = q1
		ih = q2
		ii = q3
		ij = q4
		ik = q5
		il = q6
		im = q7
		in = q8
		io = q9
		ip = ra
		iq = rb
		ir = rc
		is = rd
		it = re
		iu = rf
		iv = rg
		iw = rh
		ix = ri
		iy = rj
		iz = rk
		iA = rl
		iB = rm
		iC = rn
		iD = ro
		iE = rp
		iF = rq
		iG = rr
		iH = rs
		iI = rt
		iJ = ru
		iK = rv
		iL = rw
		iM = rx
		iN = ry
		iO = rz
		goto af
	}
	m.Env.X_Py_Dealloc(m, qW)
	a = m.M
	rA = qS
	ia = qT
	rB = qU
	lE = qV
	ib = qX
	ic = qY
	id = qZ
	ie = q0
	ig = q1
	ih = q2
	ii = q3
	ij = q4
	ik = q5
	il = q6
	im = q7
	in = q8
	io = q9
	ip = ra
	iq = rb
	ir = rc
	is = rd
	it = re
	iu = rf
	iv = rg
	iw = rh
	ix = ri
	iy = rj
	iz = rk
	iA = rl
	iB = rm
	iC = rn
	iD = ro
	iE = rp
	iF = rq
	iG = rr
	iH = rs
	iI = rt
	iJ = ru
	iK = rv
	iL = rw
	iM = rx
	iN = ry
	iO = rz
af:
	if ib == 0 {
		goto ag
	}
	abi = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < abi {
		goto ag
	}
	abj = abi + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = abj
	if abj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
ag:
	if ic == 0 {
		goto ah
	}
	abk = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < abk {
		goto ah
	}
	abl = abk + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = abl
	if abl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
ah:
	if id == 0 {
		goto ai
	}
	abm = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < abm {
		goto ai
	}
	abn = abm + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = abn
	if abn != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
ai:
	if ie == 0 {
		goto aj
	}
	abo = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < abo {
		goto aj
	}
	abp = abo + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = abp
	if abp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
aj:
	if ig == 0 {
		goto ak
	}
	abq = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < abq {
		goto ak
	}
	abr = abq + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = abr
	if abr != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
ak:
	if ia == 0 {
		goto al
	}
	abs = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < abs {
		goto al
	}
	abt = abs + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = abt
	if abt != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
al:
	if ih == 0 {
		goto am
	}
	abu = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < abu {
		goto am
	}
	abv = abu + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = abv
	if abv != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
am:
	if ii == 0 {
		goto an
	}
	abw = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < abw {
		goto an
	}
	abx = abw + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = abx
	if abx != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
an:
	if ij == 0 {
		goto ao
	}
	aby = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < aby {
		goto ao
	}
	abz = aby + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = abz
	if abz != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
ao:
	if ik == 0 {
		goto ap
	}
	abA = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < abA {
		goto ap
	}
	abB = abA + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = abB
	if abB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
ap:
	if il == 0 {
		goto aq
	}
	abC = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < abC {
		goto aq
	}
	abD = abC + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = abD
	if abD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
aq:
	if im == 0 {
		goto ar
	}
	abE = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < abE {
		goto ar
	}
	abF = abE + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = abF
	if abF != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
ar:
	if in == 0 {
		goto as
	}
	abG = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < abG {
		goto as
	}
	abH = abG + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = abH
	if abH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
as:
	if io == 0 {
		goto at
	}
	abI = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < abI {
		goto at
	}
	abJ = abI + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = abJ
	if abJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
at:
	if ip == 0 {
		goto au
	}
	abK = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < abK {
		goto au
	}
	abL = abK + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = abL
	if abL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
au:
	if iq == 0 {
		goto av
	}
	abM = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < abM {
		goto av
	}
	abN = abM + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = abN
	if abN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
av:
	if ir == 0 {
		goto aw
	}
	abO = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < abO {
		goto aw
	}
	abP = abO + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = abP
	if abP != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
aw:
	if is == 0 {
		goto ax
	}
	abQ = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < abQ {
		goto ax
	}
	abR = abQ + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = abR
	if abR != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
ax:
	if it == 0 {
		goto ay
	}
	abS = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < abS {
		goto ay
	}
	abT = abS + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = abT
	if abT != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
ay:
	if iu == 0 {
		goto az
	}
	abU = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < abU {
		goto az
	}
	abV = abU + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = abV
	if abV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
az:
	if iv == 0 {
		goto aA
	}
	abW = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < abW {
		goto aA
	}
	abX = abW + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = abX
	if abX != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
aA:
	if iw == 0 {
		goto aB
	}
	abY = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < abY {
		goto aB
	}
	abZ = abY + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = abZ
	if abZ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
aB:
	if ix == 0 {
		goto aC
	}
	ab0 = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < ab0 {
		goto aC
	}
	ab1 = ab0 + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = ab1
	if ab1 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
aC:
	if iy == 0 {
		goto aD
	}
	ab2 = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < ab2 {
		goto aD
	}
	ab3 = ab2 + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = ab3
	if ab3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
aD:
	if iz == 0 {
		goto aE
	}
	ab4 = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < ab4 {
		goto aE
	}
	ab5 = ab4 + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = ab5
	if ab5 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
aE:
	if iA == 0 {
		goto aF
	}
	ab6 = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < ab6 {
		goto aF
	}
	ab7 = ab6 + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = ab7
	if ab7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
aF:
	if iB == 0 {
		goto aG
	}
	ab8 = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < ab8 {
		goto aG
	}
	ab9 = ab8 + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = ab9
	if ab9 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
aG:
	if iC == 0 {
		goto aH
	}
	aca = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < aca {
		goto aH
	}
	acb = aca + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = acb
	if acb != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
aH:
	if iD == 0 {
		goto aI
	}
	acc = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < acc {
		goto aI
	}
	acd = acc + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = acd
	if acd != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
aI:
	if iE == 0 {
		goto aJ
	}
	ace = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < ace {
		goto aJ
	}
	acf = ace + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = acf
	if acf != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
aJ:
	if iF == 0 {
		goto aK
	}
	acg = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < acg {
		goto aK
	}
	ach = acg + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = ach
	if ach != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
aK:
	if iG == 0 {
		goto aL
	}
	aci = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < aci {
		goto aL
	}
	acj = aci + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = acj
	if acj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
aL:
	if iH == 0 {
		goto aM
	}
	ack = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < ack {
		goto aM
	}
	acl = ack + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = acl
	if acl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
aM:
	if iI == 0 {
		goto aN
	}
	acm = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < acm {
		goto aN
	}
	acn = acm + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = acn
	if acn != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
aN:
	if iJ == 0 {
		goto aO
	}
	aco = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < aco {
		goto aO
	}
	acp = aco + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = acp
	if acp != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
aO:
	if iK == 0 {
		goto aP
	}
	acq = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < acq {
		goto aP
	}
	acr = acq + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = acr
	if acr != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
aP:
	if iL == 0 {
		goto aQ
	}
	acs = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < acs {
		goto aQ
	}
	act = acs + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = act
	if act != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
aQ:
	if iM == 0 {
		goto aR
	}
	acu = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < acu {
		goto aR
	}
	acv = acu + -1
	*(*int32)(unsafe.Add(a, uint32(iM))) = acv
	if acv != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, iM)
	a = m.M
aR:
	if iN == 0 {
		goto aS
	}
	acw = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < acw {
		goto aS
	}
	acx = acw + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = acx
	if acx != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
aS:
	if iO == 0 {
		goto aT
	}
	acy = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < acy {
		goto aT
	}
	acz = acy + -1
	*(*int32)(unsafe.Add(a, uint32(iO))) = acz
	if acz != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, iO)
	a = m.M
aT:
	acA = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < acA {
		goto cE
	}
	acB = acA + -1
	*(*int32)(unsafe.Add(a, uint32(lE))) = acB
	if acB != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, lE)
	a = m.M
cE:
	m.G0 = rA + 208
	return rB
a:
	gH = ab
	gI = ac
	gJ = ad
	gK = ae
	gL = af
	gM = ag
	gN = ah
	gO = ai
	gP = aj
	gQ = ak
	gR = al
	gS = am
	gT = an
	gU = ao
	gV = ap
	gW = aq
	gX = ar
	gY = as
	gZ = at
	g0 = au
	g1 = av
	g2 = aw
	g3 = ax
	g4 = ay
	g5 = az
	g6 = aA
	g7 = aB
	g8 = aC
	g9 = aD
	ha = aE
	hb = aF
	hc = aG
	hd = aH
	he = aI
	hf = aJ
	hg = aK
	hh = aL
	hi = aM
	hj = aN
	hk = aO
	hl = aP
	hm = aQ
	hn = aR
	ho = aS
	hp = aT
	hq = aU
	hr = 0
	goto j
cF:
	yZ = 0
	ab = aaf
	ac = aag
	ad = aah
	ae = aai
	af = aaj
	ag = aak
	ah = aal
	ai = aam
	aj = aan
	ak = aao
	al = aap
	am = aaq
	an = aar
	ao = aas
	ap = aat
	aq = aau
	ar = aav
	as = aaw
	at = aax
	au = aay
	av = aaz
	aw = aaA
	ax = aaB
	ay = aaC
	az = aaD
	aA = aaE
	aB = aaF
	aC = aaG
	aD = aaH
	aE = aaI
	aF = aaJ
	aG = aaK
	aH = aaL
	aI = aaM
	aJ = aaN
	aK = aaO
	aL = aaP
	aM = aaQ
	aN = aaR
	aO = aaS
	aP = aaT
	aQ = aaU
	aR = aaV
	aS = yZ
	aT = yZ
	aU = yZ
	goto a
cG:
	ba = 0
	aaf = Z5
	aag = Z6
	aah = Z7
	aai = Z8
	aaj = Z9
	aak = aaa
	aal = aab
	aam = aac
	aan = aad
	aao = aae
	aap = ba
	aaq = ba
	aar = ba
	aas = ba
	aat = ba
	aau = ba
	aav = ba
	aaw = ba
	aax = ba
	aay = ba
	aaz = ba
	aaA = ba
	aaB = ba
	aaC = ba
	aaD = ba
	aaE = ba
	aaF = ba
	aaG = ba
	aaH = ba
	aaI = ba
	aaJ = ba
	aaK = ba
	aaL = ba
	aaM = ba
	aaN = ba
	aaO = ba
	aaP = ba
	aaQ = ba
	aaR = ba
	aaS = ba
	aaT = ba
	aaU = ba
	aaV = ba
	goto cF
cH:
	Z5 = ZW
	Z6 = ZX
	Z7 = ZY
	Z8 = ZZ
	Z9 = Z0
	aaa = Z1
	aab = Z2
	aac = Z3
	aad = Z4
	aae = 0
	goto cG
cI:
	ZW = 0
	ZX = ZO
	ZY = ZP
	ZZ = ZQ
	Z0 = ZR
	Z1 = ZS
	Z2 = ZT
	Z3 = ZU
	Z4 = ZV
	goto cH
k:
	ZO = h3
	ZP = h4
	ZQ = h5
	ZR = h6
	ZS = h7
	ZT = h8
	ZU = h9
	ZV = 0
	goto cI
cJ:
	h3 = f
	h4 = 318
	h5 = q
	h6 = C
	h7 = D
	h8 = 0
	h9 = zA
	goto k
cK:
	c8 = YZ
	dO = Y0
	c9 = ZM
	dP = Y1
	fw = Y2
	dQ = Y3
	dR = Y4
	dS = Y5
	dT = Y6
	dU = Y7
	dV = Y8
	dW = Y9
	dX = Za
	dY = Zb
	dZ = Zc
	d0 = Zd
	d1 = Ze
	d2 = Zf
	d3 = Zg
	d4 = Zh
	d5 = Zi
	d6 = Zj
	d7 = Zk
	d8 = Zl
	d9 = Zm
	ea = Zn
	eb = Zo
	ec = Zp
	ed = Zq
	ee = Zr
	ef = Zs
	eg = Zt
	eh = Zu
	ei = Zv
	ej = Zw
	ek = Zx
	el = Zy
	em = Zz
	en = ZA
	eo = ZB
	ep = ZC
	eq = ZD
	er = ZE
	es = ZF
	et = ZG
	da = ZH
	db = ZI
	dc = ZJ
	dd = ZK
	de = ZL
	df = ZN
	goto e
D:
	YX = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < YX {
		goto cL
	}
	YY = YX + -1
	*(*int32)(unsafe.Add(a, uint32(kQ))) = YY
	if YY != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, kQ)
	a = m.M
	c8 = nm
	dO = nx
	c9 = nY
	dP = no
	fw = np
	dQ = nq
	dR = nr
	dS = ns
	dT = nt
	dU = nu
	dV = nv
	dW = nw
	dX = oa
	dY = n9
	dZ = n8
	d0 = n7
	d1 = n6
	d2 = n5
	d3 = ny
	d4 = nz
	d5 = nA
	d6 = nB
	d7 = nC
	d8 = nD
	d9 = n4
	ea = n3
	eb = n2
	ec = n1
	ed = n0
	ee = nE
	ef = nF
	eg = nG
	eh = nT
	ei = nH
	ej = nI
	ek = nJ
	el = nK
	em = nL
	en = nM
	eo = nN
	ep = nO
	eq = nP
	er = nQ
	es = nR
	et = nS
	da = nn
	db = nU
	dc = nV
	dd = nW
	de = nX
	df = nZ
	goto e
p:
	YW = 0
	nm = j2
	kQ = j3
	nn = j4
	no = j5
	np = j6
	nq = j7
	nr = j8
	ns = j9
	nt = ka
	nu = kb
	nv = kc
	nw = kd
	nx = ke
	ny = kf
	nz = kg
	nA = kh
	nB = ki
	nC = kj
	nD = kk
	nE = kl
	nF = km
	nG = kn
	nH = ko
	nI = kp
	nJ = kq
	nK = kr
	nL = ks
	nM = kt
	nN = ku
	nO = kv
	nP = kw
	nQ = kx
	nR = ky
	nS = kz
	nT = kA
	nU = kB
	nV = kC
	nW = kD
	nX = kE
	nY = YW
	nZ = YW
	n0 = kF
	n1 = kG
	n2 = kH
	n3 = kI
	n4 = kJ
	n5 = kK
	n6 = kL
	n7 = kM
	n8 = kN
	n9 = kO
	oa = kP
	goto D
aU:
	j2 = yc
	j3 = yd
	j4 = ye
	j5 = yf
	j6 = yg
	j7 = yh
	j8 = yi
	j9 = yj
	ka = yk
	kb = yl
	kc = ym
	kd = yn
	ke = yo
	kf = yp
	kg = yq
	kh = yr
	ki = ys
	kj = yt
	kk = yu
	kl = yv
	km = yw
	kn = yx
	ko = yy
	kp = yz
	kq = yA
	kr = yB
	ks = yC
	kt = yD
	ku = yE
	kv = yF
	kw = yG
	kx = yH
	ky = yI
	kz = yJ
	kA = yK
	kB = yL
	kC = yM
	kD = yN
	kE = 0
	kF = yO
	kG = yP
	kH = yQ
	kI = yR
	kJ = yS
	kK = yT
	kL = yU
	kM = yV
	kN = yW
	kO = yX
	kP = yY
	goto p
d:
	yc = b
	yd = eQ
	ye = eR
	yf = f
	yg = eS
	yh = q
	yi = C
	yj = D
	yk = eT
	yl = eU
	ym = eV
	yn = eW
	yo = eX
	yp = eY
	yq = eZ
	yr = e0
	ys = e1
	yt = e2
	yu = e3
	yv = e4
	yw = e5
	yx = e6
	yy = e7
	yz = e8
	yA = e9
	yB = fa
	yC = fb
	yD = fc
	yE = fd
	yF = fe
	yG = ff
	yH = fg
	yI = fh
	yJ = fi
	yK = fj
	yL = fk
	yM = 0
	yN = cS
	yO = fl
	yP = fm
	yQ = fn
	yR = fo
	yS = fp
	yT = fq
	yU = fr
	yV = fs
	yW = ft
	yX = fu
	yY = fv
	goto aU
cM:
	eQ = Yh
	eR = Yi
	eS = Yj
	eT = Yk
	eU = Yl
	eV = Ym
	eW = Yn
	eX = Yo
	eY = Yp
	eZ = Yq
	e0 = Yr
	e1 = Ys
	e2 = Yt
	e3 = Yu
	e4 = Yv
	e5 = Yw
	e6 = Yx
	e7 = Yy
	e8 = Yz
	e9 = YA
	fa = YB
	fb = YC
	fc = YD
	fd = YE
	fe = YF
	ff = YG
	fg = YH
	fh = YI
	fi = YJ
	fj = YK
	fk = 0
	fl = YL
	fm = YM
	fn = YN
	fo = YO
	fp = YP
	fq = YQ
	fr = YR
	fs = YS
	ft = YT
	fu = YU
	fv = YV
	goto d
cN:
	Yh = XD
	Yi = 0
	Yj = XE
	Yk = XF
	Yl = XG
	Ym = XH
	Yn = XI
	Yo = XJ
	Yp = XK
	Yq = XL
	Yr = XM
	Ys = XN
	Yt = XO
	Yu = XP
	Yv = XQ
	Yw = XR
	Yx = XS
	Yy = XT
	Yz = XU
	YA = XV
	YB = XW
	YC = XX
	YD = XY
	YE = XZ
	YF = X0
	YG = X1
	YH = X2
	YI = X3
	YJ = X4
	YK = X5
	YL = X6
	YM = X7
	YN = X8
	YO = X9
	YP = Ya
	YQ = Yb
	YR = Yc
	YS = Yd
	YT = Ye
	YU = Yf
	YV = Yg
	goto cM
cO:
	a8 = 0
	XD = g
	XE = XC
	XF = d
	XG = e
	XH = c
	XI = a8
	XJ = oj
	XK = a8
	XL = a8
	XM = a8
	XN = a8
	XO = a8
	XP = a8
	XQ = a8
	XR = a8
	XS = a8
	XT = a8
	XU = a8
	XV = a8
	XW = a8
	XX = a8
	XY = a8
	XZ = a8
	X0 = a8
	X1 = a8
	X2 = a8
	X3 = a8
	X4 = a8
	X5 = a8
	X6 = a8
	X7 = a8
	X8 = a8
	X9 = a8
	Ya = a8
	Yb = a8
	Yc = a8
	Yd = a8
	Ye = a8
	Yf = a8
	Yg = a8
	goto cN
cP:
	a7 = 0
	Yh = g
	Yi = lI
	Yj = XB
	Yk = d
	Yl = e
	Ym = c
	Yn = a7
	Yo = oj
	Yp = a7
	Yq = a7
	Yr = a7
	Ys = a7
	Yt = a7
	Yu = a7
	Yv = a7
	Yw = a7
	Yx = a7
	Yy = a7
	Yz = a7
	YA = a7
	YB = a7
	YC = a7
	YD = a7
	YE = a7
	YF = a7
	YG = a7
	YH = a7
	YI = a7
	YJ = a7
	YK = a7
	YL = a7
	YM = a7
	YN = a7
	YO = a7
	YP = a7
	YQ = a7
	YR = a7
	YS = a7
	YT = a7
	YU = a7
	YV = a7
	goto cM
b:
	if b7 != 0 {
		nm = b
		kQ = b7
		nn = b8
		no = f
		np = b9
		nq = q
		nr = C
		ns = D
		nt = d
		nu = e
		nv = ca
		nw = cb
		nx = b6
		ny = cc
		nz = cd
		nA = ce
		nB = cf
		nC = cg
		nD = ch
		nE = ci
		nF = cj
		nG = ck
		nH = cl
		nI = cm
		nJ = cn
		nK = co
		nL = cp
		nM = cq
		nN = cr
		nO = cs
		nP = ct
		nQ = cu
		nR = cv
		nS = cw
		nT = cx
		nU = cy
		nV = cz
		nW = cS
		nX = cA
		nY = cB
		nZ = cC
		n0 = cD
		n1 = cE
		n2 = cF
		n3 = cG
		n4 = cH
		n5 = cI
		n6 = cJ
		n7 = cK
		n8 = cL
		n9 = cM
		oa = cN
		goto D
	}
	YZ = b
	Y0 = b6
	Y1 = f
	Y2 = b9
	Y3 = q
	Y4 = C
	Y5 = D
	Y6 = d
	Y7 = e
	Y8 = ca
	Y9 = cb
	Za = cN
	Zb = cM
	Zc = cL
	Zd = cK
	Ze = cJ
	Zf = cI
	Zg = cc
	Zh = cd
	Zi = ce
	Zj = cf
	Zk = cg
	Zl = ch
	Zm = cH
	Zn = cG
	Zo = cF
	Zp = cE
	Zq = cD
	Zr = ci
	Zs = cj
	Zt = ck
	Zu = cx
	Zv = cl
	Zw = cm
	Zx = cn
	Zy = co
	Zz = cp
	ZA = cq
	ZB = cr
	ZC = cs
	ZD = ct
	ZE = cu
	ZF = cv
	ZG = cw
	ZH = b8
	ZI = cy
	ZJ = cz
	ZK = 0
	ZL = cA
	ZM = cB
	ZN = cC
	goto cK
E:
	Xz = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < Xz {
		goto cQ
	}
	XA = Xz + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = XA
	if XA != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
cQ:
	aX = 0
	b6 = aX
	b7 = g
	b8 = qJ
	b9 = qK
	ca = c
	cb = aX
	cc = aX
	cd = aX
	ce = aX
	cf = aX
	cg = aX
	ch = aX
	ci = aX
	cj = aX
	ck = aX
	cl = aX
	cm = aX
	cn = aX
	co = aX
	cp = aX
	cq = aX
	cr = aX
	cs = aX
	ct = aX
	cu = aX
	cv = aX
	cw = aX
	cx = aX
	cy = bO
	cz = qL
	cA = aX
	cB = 0
	cC = aX
	cD = aX
	cE = aX
	cF = aX
	cG = aX
	cH = aX
	cI = aX
	cJ = aX
	cK = aX
	cL = aX
	cM = aX
	cN = aX
	goto b
cR:
	Xx = *(*int32)(unsafe.Add(a, uint32(qI)))
	if 1073741823 < Xx {
		qJ = qF
		qK = qG
		qL = qH
		goto E
	}
	Xy = Xx + -1
	*(*int32)(unsafe.Add(a, uint32(qI))) = Xy
	if Xy != 0 {
		qJ = qF
		qK = qG
		qL = qH
		goto E
	}
	m.Env.X_Py_Dealloc(m, qI)
	a = m.M
	qJ = qF
	qK = qG
	qL = qH
	goto E
aV:
	Xw = 333
	if qE == 0 {
		qJ = qC
		qK = Xw
		qL = qD
		goto E
	}
	qF = qC
	qG = Xw
	qH = qD
	qI = qE
	goto cR
cS:
	qC = 0
	qD = Xv
	qE = ol
	goto aV
aW:
	Xv = 0
	goto cS
cT:
	a9 = 0
	XD = Xo
	XE = Xp
	XF = Xq
	XG = Xr
	XH = Xs
	XI = Xt
	XJ = Xu
	XK = a9
	XL = a9
	XM = a9
	XN = a9
	XO = a9
	XP = a9
	XQ = a9
	XR = a9
	XS = a9
	XT = a9
	XU = a9
	XV = a9
	XW = a9
	XX = a9
	XY = a9
	XZ = a9
	X0 = a9
	X1 = a9
	X2 = a9
	X3 = a9
	X4 = a9
	X5 = a9
	X6 = a9
	X7 = a9
	X8 = a9
	X9 = a9
	Ya = a9
	Yb = a9
	Yc = a9
	Yd = a9
	Ye = a9
	Yf = a9
	Yg = a9
	goto cN
cU:
	ada = m.G1
	adb = *(*int32)(unsafe.Add(a, uint32(ada)+uint32(_consts[4])))
	if adb == 0 {
		goto cV
	}
	adc = m.G26
	if d == adc {
		goto cW
	}
	add = m.G14
	if d == add {
		goto cW
	}
	ade = m.G5
	if d != ade {
		goto hW
	}
cW:
	adf = m.G26
	zN = base.B2i32(d == adf)
hX:
	if zN != 0 {
		goto cV
	}
	adg = m.G1
	adh = *(*int32)(unsafe.Add(a, uint32(adg)+uint32(_consts[5])))
	zO = 0
	adi = m.G12
	adj = *(*int32)(unsafe.Add(a, uint32(adi)))
	Fn5730(m, adj, adh, zO)
	a = m.M
	h3 = f
	h4 = 321
	h5 = q
	h6 = C
	h7 = D
	h8 = d
	h9 = zO
	goto k
cX:
	zK = 0
	h3 = zF
	h4 = zG
	h5 = zH
	h6 = zI
	h7 = zJ
	h8 = zK
	h9 = zK
	goto k
cD:
	acF = *(*int32)(unsafe.Add(a, uint32(ob)+152))
	y6 = m.T0[acF].(func(*base.Module, int32, int32) int32)(m, ob, 0)
	a = m.M
	if y6 != 0 {
		f = y6
		goto hS
	}
	y7 = 303
	y8 = 0
	y9 = m.G5
	za = *(*int32)(unsafe.Add(a, uint32(y9)))
	if !(za <= 1073741823) {
		W = 0
		ab = W
		ac = y9
		ad = y7
		ae = y8
		af = W
		ag = W
		ah = W
		ai = W
		aj = W
		ak = W
		al = W
		am = W
		an = W
		ao = W
		ap = W
		aq = W
		ar = W
		as = W
		at = W
		au = W
		av = W
		aw = W
		ax = W
		ay = W
		az = W
		aA = W
		aB = W
		aC = W
		aD = W
		aE = W
		aF = W
		aG = W
		aH = W
		aI = W
		aJ = W
		aK = W
		aL = W
		aM = W
		aN = W
		aO = W
		aP = W
		aQ = W
		aR = W
		aS = W
		aT = W
		aU = W
		goto a
	}
	zb = m.G5
	*(*int32)(unsafe.Add(a, uint32(zb))) = za + 1
	zc = 0
	zF = zb
	zG = y7
	zH = y8
	zI = zc
	zJ = zc
	goto cX
hY:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D != 0 {
		goto hZ
	}
	qM = 315
	qN = q
	qO = C
	qP = 0
	goto V
hT:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C != 0 {
		goto hY
	}
	zd = 314
	ze = q
	goto hU
hZ:
	acG = m.G1
	acH = *(*int32)(unsafe.Add(a, uint32(acG)+uint32(_consts[4])))
	if acH == 0 {
		goto h0
	}
	acI = m.G1
	zg = *(*int32)(unsafe.Add(a, uint32(acI)+uint32(_consts[6])))
	acJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	zh = *(*int32)(unsafe.Add(a, uint32(acJ)+72))
	if zh == 0 {
		goto h1
	}
	acK = m.T0[zh].(func(*base.Module, int32, int32) int32)(m, l0, zg)
	a = m.M
	iP = acK
h2:
	zi = 316
	if iP == 0 {
		qM = zi
		qN = q
		qO = C
		qP = D
		goto V
	}
	zj = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < zj {
		goto cY
	}
	zk = zj + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = zk
	if zk != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
cY:
	acM = m.G5
	if iP == acM {
		acN = m.G1
		acO = *(*int32)(unsafe.Add(a, uint32(acN)+uint32(_consts[7])))
		rC = 0
		acP = m.G12
		acQ = *(*int32)(unsafe.Add(a, uint32(acP)))
		Fn5730(m, acQ, acO, rC)
		a = m.M
		h3 = f
		h4 = zi
		h5 = q
		h6 = C
		h7 = D
		h8 = rC
		h9 = rC
		goto k
	}
h0:
	acR = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(acR)+uint32(_consts[8])))
	acS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	zm = *(*int32)(unsafe.Add(a, uint32(acS)+72))
	if zm == 0 {
		goto h3
	}
	acT = m.T0[zm].(func(*base.Module, int32, int32) int32)(m, l0, zl)
	a = m.M
	hs = acT
h4:
	if hs != 0 {
		goto h5
	}
	qM = 317
	qN = q
	qO = C
	qP = D
	goto V
h1:
	acL = m.Env.PyObject_GetAttr(m, l0, zg)
	a = m.M
	iP = acL
	goto h2
h3:
	acU = m.Env.PyObject_GetAttr(m, l0, zl)
	a = m.M
	hs = acU
	goto h4
h5:
	zn = m.G1
	acV = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[9])))
	rD = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[10])))
	acW = *(*int32)(unsafe.Add(a, uint32(rD)+12))
	lG = m.Env.X_PyDict_GetItem_KnownHash(m, acV, rD, acW)
	a = m.M
	if lG == 0 {
		goto h6
	}
	zo = *(*int32)(unsafe.Add(a, uint32(lG)))
	if 1073741823 < zo {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(lG))) = zo + 1
h7:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = lG
	zr = lG
h8:
	zs = m.Env.PyObject_IsInstance(m, hs, zr)
	a = m.M
	if zs == -1 {
		goto cZ
	}
	zt = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < zt {
		goto c0
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = zu
	if zu != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
c0:
	rF = *(*int32)(unsafe.Add(a, uint32(b)+204))
	zv = *(*int32)(unsafe.Add(a, uint32(rF)))
	if 1073741823 < zv {
		goto c1
	}
	zw = zv + -1
	*(*int32)(unsafe.Add(a, uint32(rF))) = zw
	if zw != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, rF)
	a = m.M
c1:
	zx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = zx
	ac0 = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(ac0)+uint32(_consts[8])))
	ac1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	od = *(*int32)(unsafe.Add(a, uint32(ac1)+72))
	if zs == zx {
		goto h9
	}
	if od == 0 {
		goto ia
	}
	ac2 = m.T0[od].(func(*base.Module, int32, int32) int32)(m, l0, oc)
	a = m.M
	eu = ac2
ib:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eu
	zA = 0
	if eu == zA {
		goto cJ
	}
	ac4 = m.G1
	zB = *(*int32)(unsafe.Add(a, uint32(ac4)+uint32(_consts[11])))
	ac5 = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	zC = *(*int32)(unsafe.Add(a, uint32(ac5)+72))
	if zC == 0 {
		goto ic
	}
	ac6 = m.T0[zC].(func(*base.Module, int32, int32) int32)(m, eu, zB)
	a = m.M
	rG = ac6
id:
	if rG == 0 {
		goto cJ
	}
	zD = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < zD {
		goto c2
	}
	zE = zD + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = zE
	if zE != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	d = rG
	goto cU
h9:
	if od == 0 {
		goto ie
	}
	ac8 = m.T0[od].(func(*base.Module, int32, int32) int32)(m, l0, oc)
	a = m.M
	rH = ac8
ig:
	if rH != 0 {
		d = rH
		goto cU
	}
	zF = f
	zG = 320
	zH = q
	zI = C
	zJ = D
	goto cX
ia:
	ac3 = m.Env.PyObject_GetAttr(m, l0, oc)
	a = m.M
	eu = ac3
	goto ib
c3:
	oe = 0
	Xo = hs
	Xp = zy
	Xq = zz
	Xr = oe
	Xs = oe
	Xt = oe
	Xu = oe
	goto cT
cZ:
	zy = 317
	zz = 0
	goto c3
h6:
	zp = m.Env.PyErr_Occurred(m)
	a = m.M
	if zp == 0 {
		goto c4
	}
	acX = m.G20
	acY = *(*int32)(unsafe.Add(a, uint32(acX)))
	acZ = m.Env.PyErr_GivenExceptionMatches(m, zp, acY)
	a = m.M
	if acZ != 0 {
		goto ih
	}
	zq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = zq
	zy = 317
	zz = zq
	goto c3
c4:
	rE = Fn5700(m, rD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = rE
	if rE == 0 {
		goto cZ
	}
	zr = rE
	goto h8
ih:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c4
ic:
	ac7 = m.Env.PyObject_GetAttr(m, eu, zB)
	a = m.M
	rG = ac7
	goto id
ie:
	ac9 = m.Env.PyObject_GetAttr(m, l0, oc)
	a = m.M
	rH = ac9
	goto ig
cV:
	adk = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(adk)+uint32(_consts[12])))
	adl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	zQ = *(*int32)(unsafe.Add(a, uint32(adl)+72))
	if zQ == 0 {
		goto ii
	}
	adm = m.T0[zQ].(func(*base.Module, int32, int32) int32)(m, d, zP)
	a = m.M
	e = adm
ij:
	if e != 0 {
		goto ik
	}
	zT = 322
	zU = 0
il:
	aV = 0
	WI = aV
	WJ = zT
	WK = zU
	WL = aV
	WM = aV
	WN = aV
	WO = aV
	WP = aV
	WQ = aV
	WR = aV
	WS = aV
	WT = aV
	WU = aV
	WV = aV
	WW = aV
	WX = aV
	WY = aV
	WZ = aV
	W0 = aV
	W1 = aV
	W2 = aV
	W3 = aV
	W4 = aV
	W5 = aV
	W6 = aV
	W7 = aV
	W8 = aV
	W9 = aV
	Xa = aV
	Xb = aV
	Xc = aV
	Xd = aV
	Xe = aV
	Xf = aV
	Xg = aV
	Xh = aV
	Xi = aV
	Xj = aV
	Xk = aV
	Xl = aV
	Xm = 0
im:
	Xn = 0
	kR = b
	kS = WI
	kT = f
	kU = WJ
	kV = q
	kW = C
	kX = D
	kY = d
	kZ = WK
	k0 = WL
	k1 = WM
	k2 = WN
	k3 = WO
	k4 = WP
	k5 = WQ
	k6 = WR
	k7 = WS
	k8 = WT
	k9 = WU
	la = WV
	lb = WW
	lc = WX
	ld = WY
	le = WZ
	lf = W0
	lg = W1
	lh = W2
	li = W3
	lj = W4
	lk = W5
	ll = W6
	lm = W7
	ln = W8
	lo = W9
	lp = Xa
	lq = Xb
	lr = Xc
	ls = Xd
	lt = Xe
	lu = Xf
	lv = Xg
	lw = Xh
	lx = Xi
	ly = Xj
	lz = Xk
	lA = Xl
	lB = Xn
	lC = Xn
	lD = Xm
	goto w
hW:
	zL = 0
	zM = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if zL <= zM {
		zN = zM
		goto hX
	}
	h3 = f
	h4 = 321
	h5 = q
	h6 = C
	h7 = D
	h8 = d
	h9 = zL
	goto k
ii:
	adn = m.Env.PyObject_GetAttr(m, d, zP)
	a = m.M
	e = adn
	goto ij
in:
	ads = m.G26
	if dg == ads {
		goto c5
	}
	adt = m.G14
	if dg == adt {
		goto c5
	}
	adu = m.G5
	if dg != adu {
		goto io
	}
c5:
	adv = m.G26
	zX = base.B2i32(dg == adv)
ip:
	zY = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < zY {
		goto c6
	}
	zZ = zY + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = zZ
	if zZ != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
c6:
	aW = 0
	if zX == aW {
		xC = aW
		xD = aW
		xE = aW
		xF = aW
		xG = aW
		xH = aW
		xI = aW
		xJ = aW
		xK = aW
		xL = aW
		xM = aW
		xN = aW
		xO = aW
		xP = aW
		xQ = aW
		xR = aW
		xS = aW
		xT = aW
		xU = aW
		xV = aW
		xW = aW
		xX = aW
		xY = aW
		xZ = aW
		x0 = aW
		x1 = aW
		x2 = aW
		x3 = aW
		x4 = aW
		x5 = aW
		x6 = aW
		x7 = aW
		x8 = aW
		x9 = aW
		ya = aW
		yb = aW
		goto c7
	}
	z0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = z0
	z1 = m.G1
	adw = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[9])))
	rI = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[13])))
	adx = *(*int32)(unsafe.Add(a, uint32(rI)+12))
	lH = m.Env.X_PyDict_GetItem_KnownHash(m, adw, rI, adx)
	a = m.M
	if lH == z0 {
		goto iq
	}
	z2 = *(*int32)(unsafe.Add(a, uint32(lH)))
	if 1073741823 < z2 {
		goto ir
	}
	*(*int32)(unsafe.Add(a, uint32(lH))) = z2 + 1
ir:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = lH
	of = lH
is:
	adB = m.G1
	z5 = *(*int32)(unsafe.Add(a, uint32(adB)+uint32(_consts[14])))
	adC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z6 = *(*int32)(unsafe.Add(a, uint32(adC)+72))
	if z6 == 0 {
		goto it
	}
	adD = m.T0[z6].(func(*base.Module, int32, int32) int32)(m, l0, z5)
	a = m.M
	iQ = adD
iu:
	z7 = 324
	if iQ == 0 {
		h3 = f
		h4 = z7
		h5 = q
		h6 = C
		h7 = D
		h8 = d
		h9 = e
		goto k
	}
	adF = *(*int32)(unsafe.Add(a, uint32(of)+4))
	adG = m.G32
	if adF == adG {
		goto iv
	}
	og = b + 164
	oh = -2147483647
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iQ
	adH = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = adH
	adI = *(*int32)(unsafe.Add(a, uint32(b)+200))
	c = Fn5695(m, adI, og, oh)
	a = m.M
	oi = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if oi == 0 {
		goto aY
	}
	Ac = *(*int32)(unsafe.Add(a, uint32(oi)))
	if 1073741823 < Ac {
		goto aY
	}
	Ad = Ac + -1
	*(*int32)(unsafe.Add(a, uint32(oi))) = Ad
	if Ad != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, oi)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	Ae = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < Ae {
		goto c8
	}
	Af = Ae + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = Af
	if Af != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
c8:
	rP = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Ag = *(*int32)(unsafe.Add(a, uint32(rP)))
	if 1073741823 < Ag {
		goto c9
	}
	Ah = Ag + -1
	*(*int32)(unsafe.Add(a, uint32(rP))) = Ah
	if Ah != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, rP)
	a = m.M
c9:
	Ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Ai
	if c != 0 {
		goto iw
	}
	ZW = Ai
	ZX = f
	ZY = z7
	ZZ = q
	Z0 = C
	Z1 = D
	Z2 = d
	Z3 = e
	Z4 = 0
	goto cH
ik:
	ado = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(ado)+uint32(_consts[15])))
	adp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	zS = *(*int32)(unsafe.Add(a, uint32(adp)+72))
	if zS == 0 {
		goto ix
	}
	adq = m.T0[zS].(func(*base.Module, int32, int32) int32)(m, l0, zR)
	a = m.M
	dg = adq
iy:
	if dg != 0 {
		goto in
	}
	zT = 323
	zU = e
	goto il
ix:
	adr = m.Env.PyObject_GetAttr(m, l0, zR)
	a = m.M
	dg = adr
	goto iy
io:
	zV = 0
	zW = m.Env.PyObject_IsTrue(m, dg)
	a = m.M
	if zV <= zW {
		zX = zW
		goto ip
	}
	Z = 0
	b6 = Z
	b7 = dg
	b8 = Z
	b9 = 323
	ca = Z
	cb = Z
	cc = Z
	cd = Z
	ce = Z
	cf = Z
	cg = Z
	ch = Z
	ci = Z
	cj = Z
	ck = Z
	cl = Z
	cm = Z
	cn = Z
	co = Z
	cp = Z
	cq = Z
	cr = Z
	cs = Z
	ct = Z
	cu = Z
	cv = Z
	cw = Z
	cx = Z
	cy = Z
	cz = Z
	cA = Z
	cB = zV
	cC = Z
	cD = Z
	cE = Z
	cF = Z
	cG = Z
	cH = Z
	cI = Z
	cJ = Z
	cK = Z
	cL = Z
	cM = Z
	cN = Z
	goto b
c7:
	nl = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if nl != 0 {
		goto iz
	}
	aaf = xC
	aag = f
	aah = 532
	aai = q
	aaj = C
	aak = D
	aal = d
	aam = e
	aan = xD
	aao = xE
	aap = xF
	aaq = xG
	aar = xH
	aas = xI
	aat = xJ
	aau = xK
	aav = xL
	aaw = xM
	aax = xN
	aay = xO
	aaz = xP
	aaA = xQ
	aaB = xR
	aaC = xS
	aaD = xT
	aaE = xU
	aaF = xV
	aaG = xW
	aaH = xX
	aaI = xY
	aaJ = xZ
	aaK = x0
	aaL = x1
	aaM = x2
	aaN = x3
	aaO = x4
	aaP = x5
	aaQ = x6
	aaR = x7
	aaS = x8
	aaT = x9
	aaU = ya
	aaV = yb
	goto cF
iq:
	z3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if z3 == 0 {
		goto da
	}
	ady = m.G20
	adz = *(*int32)(unsafe.Add(a, uint32(ady)))
	adA = m.Env.PyErr_GivenExceptionMatches(m, z3, adz)
	a = m.M
	if adA != 0 {
		goto iA
	}
	z4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = z4
	ZO = f
	ZP = 324
	ZQ = q
	ZR = C
	ZS = D
	ZT = d
	ZU = e
	ZV = z4
	goto cI
da:
	rJ = Fn5700(m, rI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = rJ
	if rJ != 0 {
		of = rJ
		goto is
	}
	h3 = f
	h4 = 324
	h5 = q
	h6 = C
	h7 = D
	h8 = d
	h9 = e
	goto k
iA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto da
it:
	adE = m.Env.PyObject_GetAttr(m, l0, z5)
	a = m.M
	iQ = adE
	goto iu
iv:
	rK = *(*int32)(unsafe.Add(a, uint32(of)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = rK
	rL = *(*int32)(unsafe.Add(a, uint32(of)+8))
	z8 = *(*int32)(unsafe.Add(a, uint32(rK)))
	if 1073741823 < z8 {
		goto iB
	}
	*(*int32)(unsafe.Add(a, uint32(rK))) = z8 + 1
iB:
	z9 = *(*int32)(unsafe.Add(a, uint32(rL)))
	if 1073741823 < z9 {
		goto iC
	}
	*(*int32)(unsafe.Add(a, uint32(rL))) = z9 + 1
iC:
	rM = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = rL
	rN = 2
	rO = b + 160
	Aa = *(*int32)(unsafe.Add(a, uint32(rM)))
	if 1073741823 < Aa {
		og = rO
		oh = rN
		goto aX
	}
	Ab = Aa + -1
	*(*int32)(unsafe.Add(a, uint32(rM))) = Ab
	if Ab != 0 {
		og = rO
		oh = rN
		goto aX
	}
	m.Env.X_Py_Dealloc(m, rM)
	a = m.M
	og = rO
	oh = rN
	goto aX
iw:
	Aj = 0
	g = m.Env.PyList_New(m, Aj)
	a = m.M
	if g == 0 {
		Z5 = 0
		Z6 = f
		Z7 = 325
		Z8 = q
		Z9 = C
		aaa = D
		aab = d
		aac = e
		aad = c
		aae = Aj
		goto cG
	}
	adJ = m.G1
	Ak = *(*int32)(unsafe.Add(a, uint32(adJ)+uint32(_consts[16])))
	adK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Al = *(*int32)(unsafe.Add(a, uint32(adK)+72))
	if Al == 0 {
		goto iD
	}
	adL = m.T0[Al].(func(*base.Module, int32, int32) int32)(m, c, Ak)
	a = m.M
	rQ = adL
iE:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = rQ
	Am = 328
	oj = 0
	if rQ == oj {
		XC = Am
		goto cO
	}
	adN = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(adN)+uint32(_consts[17])))
	adO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ao = *(*int32)(unsafe.Add(a, uint32(adO)+72))
	if Ao == 0 {
		goto iF
	}
	adP = m.T0[Ao].(func(*base.Module, int32, int32) int32)(m, c, An)
	a = m.M
	lI = adP
iG:
	if lI != 0 {
		goto iH
	}
	XC = 329
	goto cO
iD:
	adM = m.Env.PyObject_GetAttr(m, c, Ak)
	a = m.M
	rQ = adM
	goto iE
iF:
	adQ = m.Env.PyObject_GetAttr(m, c, An)
	a = m.M
	lI = adQ
	goto iG
iH:
	adR = m.G1
	Ap = *(*int32)(unsafe.Add(a, uint32(adR)+uint32(_consts[18])))
	adS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Aq = *(*int32)(unsafe.Add(a, uint32(adS)+72))
	if Aq == 0 {
		goto iI
	}
	adT = m.T0[Aq].(func(*base.Module, int32, int32) int32)(m, c, Ap)
	a = m.M
	rR = adT
iJ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = rR
	if rR != 0 {
		goto iK
	}
	XB = 330
	goto cP
iI:
	adU = m.Env.PyObject_GetAttr(m, c, Ap)
	a = m.M
	rR = adU
	goto iJ
iK:
	adV = m.G1
	Ar = *(*int32)(unsafe.Add(a, uint32(adV)+uint32(_consts[19])))
	adW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	As = *(*int32)(unsafe.Add(a, uint32(adW)+72))
	if As == 0 {
		goto iL
	}
	adX = m.T0[As].(func(*base.Module, int32, int32) int32)(m, c, Ar)
	a = m.M
	ok = adX
iM:
	if ok != 0 {
		goto iN
	}
	XB = 331
	goto cP
iL:
	adY = m.Env.PyObject_GetAttr(m, c, Ar)
	a = m.M
	ok = adY
	goto iM
iN:
	bO = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if bO == 0 {
		a4 = 0
		eQ = g
		eR = lI
		eS = Am
		eT = d
		eU = e
		eV = c
		eW = a4
		eX = oj
		eY = a4
		eZ = a4
		e0 = a4
		e1 = a4
		e2 = a4
		e3 = a4
		e4 = a4
		e5 = a4
		e6 = a4
		e7 = a4
		e8 = a4
		e9 = a4
		fa = a4
		fb = a4
		fc = a4
		fd = a4
		fe = a4
		ff = a4
		fg = a4
		fh = a4
		fi = a4
		fj = a4
		fk = ok
		fl = a4
		fm = a4
		fn = a4
		fo = a4
		fp = a4
		fq = a4
		fr = a4
		fs = a4
		ft = a4
		fu = a4
		fv = a4
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bO)+20)) = lI
	adZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(bO)+16)) = adZ
	*(*int32)(unsafe.Add(a, uint32(bO)+28)) = ok
	ad0 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(bO)+24)) = ad0
	At = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = At
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = At
	lJ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < lJ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = lJ + 1
	if lJ == 1073741823 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = lJ
	if lJ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aZ:
	cT = b + 164
	fx = b + 160 | 4
	rS = 0
	lK = rS
	rT = rS
	ol = rS
iO:
	dz = *(*int32)(unsafe.Add(a, uint32(bO+16+rT<<2)))
	Au = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < Au {
		goto iP
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = Au + 1
iP:
	if lK == 0 {
		goto a0
	}
	Av = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < Av {
		goto a0
	}
	Aw = Av + -1
	*(*int32)(unsafe.Add(a, uint32(lK))) = Aw
	if Aw != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, lK)
	a = m.M
a0:
	Ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Ax
	Ay = m.G1
	ad1 = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[9])))
	rU = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[20])))
	ad2 = *(*int32)(unsafe.Add(a, uint32(rU)+12))
	lL = m.Env.X_PyDict_GetItem_KnownHash(m, ad1, rU, ad2)
	a = m.M
	if lL == Ax {
		goto iQ
	}
	Az = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < Az {
		ev = lL
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(lL))) = Az + 1
	ev = lL
db:
	ad6 = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	ad7 = m.G32
	if ad6 == ad7 {
		goto iR
	}
	ht = ev
	om = -2147483647
	on = cT
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dz
	ad8 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ad8
	dh = Fn5695(m, ht, on, om)
	a = m.M
	oo = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if oo == 0 {
		goto a2
	}
	AG = *(*int32)(unsafe.Add(a, uint32(oo)))
	if 1073741823 < AG {
		goto a2
	}
	AH = AG + -1
	*(*int32)(unsafe.Add(a, uint32(oo))) = AH
	if AH != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, oo)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	AI = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < AI {
		goto dc
	}
	AJ = AI + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = AJ
	if AJ != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
dc:
	if dh == 0 {
		goto aW
	}
	AK = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	ad9 = m.G11
	if AK == ad9 {
		goto iS
	}
	aea = m.G13
	if AK != aea {
		goto iT
	}
iS:
	AL = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < AL {
		goto iU
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = AL + 1
iU:
	AM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = AM
	di = dh
	rY = AM
iV:
	AO = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < AO {
		goto dd
	}
	AP = AO + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = AP
	if AP != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
dd:
	AQ = rT + 1
	cU = ol
de:
	if rY != 0 {
		goto iW
	}
	aec = *(*int32)(unsafe.Add(a, uint32(di)+4))
	aed = m.G11
	AR = *(*int32)(unsafe.Add(a, uint32(di)+8))
	oq = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if aec != aed {
		goto iX
	}
	if AR <= oq {
		goto F
	}
	aee = *(*int32)(unsafe.Add(a, uint32(di)+12))
	rZ = *(*int32)(unsafe.Add(a, uint32(aee+oq<<2)))
	AS = *(*int32)(unsafe.Add(a, uint32(rZ)))
	if AS < 1073741824 {
		r1 = rZ
		AU = AS
		goto df
	}
	r2 = rZ
dg:
	aef = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aef + 1
	gG = r2
iY:
	if cU == 0 {
		goto a3
	}
	WC = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < WC {
		goto a3
	}
	WD = WC + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = WD
	if WD != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
a3:
	ara = *(*int32)(unsafe.Add(a, uint32(g)+16))
	xB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ara <= xB {
		goto iZ
	}
	WE = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < WE {
		goto i0
	}
	*(*int32)(unsafe.Add(a, uint32(gG))) = WE + 1
i0:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = xB + 1
	arb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(arb+xB<<2))) = gG
	cU = gG
	goto de
i1:
	qF = di
	qG = 325
	qH = 0
	qI = gG
	goto cR
iQ:
	AA = m.Env.PyErr_Occurred(m)
	a = m.M
	if AA == 0 {
		goto i2
	}
	ad3 = m.G20
	ad4 = *(*int32)(unsafe.Add(a, uint32(ad3)))
	ad5 = m.Env.PyErr_GivenExceptionMatches(m, AA, ad4)
	a = m.M
	if ad5 == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
i2:
	AB = Fn5700(m, rU)
	a = m.M
	if AB == 0 {
		goto aW
	}
	ev = AB
	goto db
iR:
	rV = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = rV
	lM = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	AC = *(*int32)(unsafe.Add(a, uint32(rV)))
	if 1073741823 < AC {
		goto i3
	}
	*(*int32)(unsafe.Add(a, uint32(rV))) = AC + 1
i3:
	AD = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < AD {
		goto i4
	}
	*(*int32)(unsafe.Add(a, uint32(lM))) = AD + 1
i4:
	rW = 2
	rX = b + 160
	AE = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < AE {
		ht = lM
		om = rW
		on = rX
		goto a1
	}
	AF = AE + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = AF
	if AF != 0 {
		ht = lM
		om = rW
		on = rX
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
	ht = lM
	om = rW
	on = rX
	goto a1
iT:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = -1
	op = m.Env.PyObject_GetIter(m, dh)
	a = m.M
	if op == 0 {
		Xv = dh
		goto cS
	}
	aeb = *(*int32)(unsafe.Add(a, uint32(op)+4))
	AN = *(*int32)(unsafe.Add(a, uint32(aeb)+112))
	if AN != 0 {
		di = op
		rY = AN
		goto iV
	}
	qC = op
	qD = dh
	qE = ol
	goto aV
F:
	AX = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < AX {
		goto dh
	}
	AY = AX + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = AY
	if AY != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
dh:
	if AQ != 4 {
		lK = dz
		rT = AQ
		ol = cU
		goto iO
	}
	AZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < AZ {
		goto di
	}
	A0 = AZ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = A0
	if A0 != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
di:
	if cU == 0 {
		goto a4
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < A1 {
		goto a4
	}
	A2 = A1 + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = A2
	if A2 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
a4:
	A3 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < A3 {
		goto dj
	}
	A4 = A3 + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = A4
	if A4 != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
dj:
	aej = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(aej)+uint32(_consts[6])))
	aek = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A6 = *(*int32)(unsafe.Add(a, uint32(aek)+72))
	if A6 == 0 {
		goto i5
	}
	ael = m.T0[A6].(func(*base.Module, int32, int32) int32)(m, l0, A5)
	a = m.M
	cO = ael
i6:
	if cO != 0 {
		goto i7
	}
	aY = 0
	V2 = aY
	V3 = aY
	V4 = aY
	V5 = aY
	V6 = aY
	V7 = aY
	V8 = aY
	V9 = aY
	Wa = aY
	Wb = aY
	Wc = aY
	Wd = aY
	We = aY
	Wf = aY
	Wg = aY
	Wh = aY
	Wi = aY
	Wj = aY
	Wk = aY
	Wl = aY
	Wm = aY
	Wn = aY
	Wo = aY
	Wp = aY
	Wq = aY
	Wr = aY
	Ws = aY
	Wt = aY
	Wu = aY
	Wv = aY
	Ww = aY
	Wx = aY
	Wy = aY
	Wz = aY
	WA = aY
	WB = aY
i8:
	nk = 0
	c8 = b
	dO = g
	c9 = nk
	dP = f
	fw = 335
	dQ = q
	dR = C
	dS = D
	dT = d
	dU = e
	dV = c
	dW = V2
	dX = V3
	dY = V4
	dZ = V5
	d0 = V6
	d1 = V7
	d2 = V8
	d3 = V9
	d4 = Wa
	d5 = Wb
	d6 = Wc
	d7 = Wd
	d8 = We
	d9 = Wf
	ea = Wg
	eb = Wh
	ec = Wi
	ed = Wj
	ee = Wk
	ef = Wl
	eg = Wm
	eh = Wn
	ei = Wo
	ej = Wp
	ek = Wq
	el = Wr
	em = Ws
	en = Wt
	eo = Wu
	ep = Wv
	eq = Ww
	er = Wx
	es = Wy
	et = Wz
	da = WA
	db = WB
	dc = nk
	dd = nk
	de = nk
	df = nk
	goto e
iW:
	AV = m.T0[rY].(func(*base.Module, int32) int32)(m, di)
	a = m.M
	if AV != 0 {
		gG = AV
		goto iY
	}
	AW = m.Env.PyErr_Occurred(m)
	a = m.M
	if AW == 0 {
		goto F
	}
	aeg = m.G15
	aeh = *(*int32)(unsafe.Add(a, uint32(aeg)))
	aei = Fn5719(m, AW, aeh)
	a = m.M
	if aei != 0 {
		goto i9
	}
	qC = di
	qD = 0
	qE = cU
	goto aV
df:
	*(*int32)(unsafe.Add(a, uint32(r1))) = AU + 1
	r2 = r1
	goto dg
iX:
	if AR <= oq {
		goto F
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(di+16+oq<<2)))
	AT = *(*int32)(unsafe.Add(a, uint32(r0)))
	if 1073741823 < AT {
		r2 = r0
		goto dg
	}
	r1 = r0
	AU = AT
	goto df
i9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
i5:
	aem = m.Env.PyObject_GetAttr(m, l0, A5)
	a = m.M
	cO = aem
	goto i6
i7:
	A7 = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	aen = m.G11
	if A7 == aen {
		goto ja
	}
	aeo = m.G13
	if A7 != aeo {
		goto jb
	}
ja:
	A8 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if A8 <= 1073741823 {
		goto jc
	}
	h = cO
	ov = 0
	lN = 0
a5:
	aer = m.G5
	aes = m.G14
	aet = m.G26
	r4 = base.B2i32(e == aet)
	Bf = r4 | (base.B2i32(e == aes) | base.B2i32(e == aer))
	a6 = 0
	ew = a6
	cV = a6
	bG = a6
	bH = a6
	bq = a6
	bk = a6
	bh = a6
	bb = a6
	aZ = a6
	a0 = a6
	a1 = a6
	a2 = a6
	a3 = a6
	V = a6
	Y = a6
	X = a6
	J = a6
	L = a6
	K = a6
	n = a6
	k = a6
	o = a6
	r = a6
	s = a6
	t = a6
	u = a6
	v = a6
	w = a6
	x = a6
	y = a6
	z = a6
	A = a6
	B = a6
	p = a6
	ex = ov
a6:
	if lN != 0 {
		goto jd
	}
	aeu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aev = m.G11
	Bg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aeu != aev {
		goto je
	}
	if Bg <= ex {
		goto G
	}
	aew = *(*int32)(unsafe.Add(a, uint32(h)+12))
	r5 = *(*int32)(unsafe.Add(a, uint32(aew+ex<<2)))
	Bh = *(*int32)(unsafe.Add(a, uint32(r5)))
	if Bh < 1073741824 {
		Bj = Bh
		r7 = r5
		goto dk
	}
	r8 = r5
dl:
	l = r8
	ow = ex + 1
jf:
	if ew == 0 {
		goto a7
	}
	Bo = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < Bo {
		goto a7
	}
	Bp = Bo + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = Bp
	if Bp != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
a7:
	Bq = m.G1
	aeA = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[9])))
	r9 = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[21])))
	aeB = *(*int32)(unsafe.Add(a, uint32(r9)+12))
	lO = m.Env.X_PyDict_GetItem_KnownHash(m, aeA, r9, aeB)
	a = m.M
	if lO == 0 {
		goto jg
	}
	Br = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < Br {
		ey = lO
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(lO))) = Br + 1
	ey = lO
dm:
	aeF = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	aeG = m.G32
	if aeF == aeG {
		goto jh
	}
	iR = ey
	By = fx
	Bz = -2147483648
	hu = 0
ji:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hu
	aeH = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(aeH)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = lP
	if lP != 0 {
		goto jj
	}
	BK = hu
	BL = iR
jk:
	ab = g
	ac = f
	ad = 336
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = cV
	am = bG
	an = bH
	ao = bq
	ap = bk
	aq = bh
	ar = bb
	as = aZ
	at = a0
	au = a1
	av = a2
	aw = a3
	ax = V
	ay = Y
	az = X
	aA = J
	aB = L
	aC = K
	aD = n
	aE = k
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = BK
	aT = h
	aU = BL
	goto a
dn:
	if 1073741823 < r3 {
		h = os
		ov = ot
		lN = ou
		goto a5
	}
	Be = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = Be
	if Be != 0 {
		h = os
		ov = ot
		lN = ou
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	h = os
	ov = ot
	lN = ou
	goto a5
jb:
	Bb = 335
	Bc = 0
	or = m.Env.PyObject_GetIter(m, cO)
	a = m.M
	if or != 0 {
		goto jl
	}
	Xo = cO
	Xp = Bb
	Xq = d
	Xr = e
	Xs = c
	Xt = Bc
	Xu = g
	goto cT
jc:
	A9 = A8 + 1
	*(*int32)(unsafe.Add(a, uint32(cO))) = A9
	Ba = 0
	r3 = A9
	os = cO
	ot = Ba
	ou = Ba
	goto dn
jl:
	aep = *(*int32)(unsafe.Add(a, uint32(or)+4))
	Bd = *(*int32)(unsafe.Add(a, uint32(aep)+112))
	if Bd == 0 {
		a5 = 0
		eQ = cO
		eR = a5
		eS = Bb
		eT = d
		eU = e
		eV = c
		eW = Bc
		eX = g
		eY = a5
		eZ = a5
		e0 = a5
		e1 = a5
		e2 = a5
		e3 = a5
		e4 = a5
		e5 = a5
		e6 = a5
		e7 = a5
		e8 = a5
		e9 = a5
		fa = a5
		fb = a5
		fc = a5
		fd = a5
		fe = a5
		ff = a5
		fg = a5
		fh = a5
		fi = a5
		fj = a5
		fk = or
		fl = a5
		fm = a5
		fn = a5
		fo = a5
		fp = a5
		fq = a5
		fr = a5
		fs = a5
		ft = a5
		fu = a5
		fv = a5
		goto d
	}
	aeq = *(*int32)(unsafe.Add(a, uint32(cO)))
	r3 = aeq
	os = or
	ot = -1
	ou = Bd
	goto dn
do:
	V1 = 0
	ab = g
	ac = f
	ad = 336
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = cV
	am = bG
	an = bH
	ao = bq
	ap = bk
	aq = bh
	ar = bb
	as = aZ
	at = a0
	au = a1
	av = a2
	aw = a3
	ax = V
	ay = Y
	az = X
	aA = J
	aB = L
	aC = K
	aD = n
	aE = k
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = V1
	aT = h
	aU = V1
	goto a
dp:
	eQ = VI
	eR = VJ
	eS = VK
	eT = d
	eU = e
	eV = c
	eW = l
	eX = g
	eY = VL
	eZ = VM
	e0 = VN
	e1 = VO
	e2 = VP
	e3 = VQ
	e4 = K
	e5 = n
	e6 = VR
	e7 = r
	e8 = s
	e9 = t
	fa = u
	fb = v
	fc = w
	fd = x
	fe = y
	ff = z
	fg = A
	fh = B
	fi = p
	fj = o
	fk = h
	fl = L
	fm = VS
	fn = VT
	fo = VU
	fp = VV
	fq = VW
	fr = VX
	fs = VY
	ft = VZ
	fu = V0
	fv = i
	goto d
dq:
	VI = Vq
	VJ = Vr
	VK = Vs
	VL = Vt
	VM = Vu
	VN = Vv
	VO = Vw
	VP = Vx
	VQ = Vy
	VR = Vz
	VS = J
	VT = VA
	VU = VB
	VV = VC
	VW = VD
	VX = VE
	VY = VF
	VZ = VG
	V0 = VH
	goto dp
dr:
	Vq = Vc
	Vr = Vd
	Vs = Ve
	Vt = Vf
	Vu = Vg
	Vv = Vh
	Vw = Vi
	Vx = Vj
	Vy = Vk
	Vz = k
	VA = X
	VB = Y
	VC = V
	VD = Vl
	VE = Vm
	VF = Vn
	VG = Vo
	VH = Vp
	goto dq
a8:
	Vc = bI
	Vd = xz
	Ve = xA
	Vf = bb
	Vg = aZ
	Vh = a0
	Vi = a1
	Vj = a2
	Vk = a3
	Vl = bh
	Vm = bk
	Vn = bq
	Vo = bH
	Vp = bG
	goto dr
x:
	ab = g
	ac = f
	ad = ni
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = bG
	an = bH
	ao = bq
	ap = bk
	aq = bh
	ar = bb
	as = aZ
	at = a0
	au = a1
	av = a2
	aw = a3
	ax = V
	ay = Y
	az = X
	aA = J
	aB = L
	aC = K
	aD = n
	aE = k
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = nj
	aT = h
	aU = 0
	goto a
ds:
	U6 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < U6 {
		goto dt
	}
	U7 = U6 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = U7
	if U7 != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
dt:
	U8 = 340
	U9 = 0
	aq6 = Fn5798(m)
	a = m.M
	if aq6 != 0 {
		ni = U8
		nj = U9
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U5
	Va = m.G1
	if ss != 0 {
		goto jm
	}
	Vb = 29034
jn:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Va + Vb
	aq7 = m.G34
	aq8 = *(*int32)(unsafe.Add(a, uint32(aq7)))
	aq9 = m.Env.PyErr_Format(m, aq8, Va+55203, b+144)
	a = m.M
	ni = U8
	nj = U9
	goto x
q:
	ab = g
	ac = f
	ad = j0
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = bq
	ap = bk
	aq = bh
	ar = bb
	as = aZ
	at = a0
	au = a1
	av = a2
	aw = a3
	ax = V
	ay = Y
	az = X
	aA = J
	aB = L
	aC = K
	aD = n
	aE = k
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = j1
	aT = h
	aU = 0
	goto a
r:
	xy = 0
	c8 = b
	dO = g
	c9 = xy
	dP = f
	fw = js
	dQ = q
	dR = C
	dS = D
	dT = d
	dU = e
	dV = c
	dW = l
	dX = i
	dY = H
	dZ = I
	d0 = jt
	d1 = ju
	d2 = jv
	d3 = jw
	d4 = jx
	d5 = jy
	d6 = jz
	d7 = jA
	d8 = jB
	d9 = jC
	ea = jD
	eb = jE
	ec = jF
	ed = jG
	ee = jH
	ef = jI
	eg = jJ
	eh = jK
	ei = jL
	ej = jM
	ek = jN
	el = jO
	em = jP
	en = jQ
	eo = jR
	ep = jS
	eq = jT
	er = jU
	es = jV
	et = jW
	da = jX
	db = h
	dc = jY
	dd = xy
	de = xy
	df = jZ
	goto e
du:
	js = Uy
	jt = Uz
	ju = UA
	jv = UB
	jw = UC
	jx = UD
	jy = UE
	jz = UF
	jA = UG
	jB = UH
	jC = UI
	jD = UJ
	jE = UK
	jF = UL
	jG = UM
	jH = UN
	jI = UO
	jJ = UP
	jK = UQ
	jL = UR
	jM = US
	jN = UT
	jO = UU
	jP = UV
	jQ = UW
	jR = UX
	jS = UY
	jT = UZ
	jU = U0
	jV = U1
	jW = U2
	jX = U3
	jY = 0
	jZ = U4
	goto r
f:
	Uy = f9
	Uz = ga
	UA = gb
	UB = gc
	UC = gd
	UD = ge
	UE = gf
	UF = gg
	UG = gh
	UH = gi
	UI = gj
	UJ = gk
	UK = gl
	UL = gm
	UM = gn
	UN = gp
	UO = gq
	UP = gr
	UQ = gs
	UR = gt
	US = gu
	UT = gv
	UU = gw
	UV = gx
	UW = gy
	UX = gz
	UY = gA
	UZ = gB
	U0 = gC
	U1 = gD
	U2 = gE
	U3 = 0
	U4 = gF
	goto du
y:
	Fn5678(m, ne)
	a = m.M
	Ux = 0
	b6 = g
	b7 = bz
	b8 = nf
	b9 = ng
	ca = c
	cb = l
	cc = bb
	cd = aZ
	ce = a0
	cf = a1
	cg = a2
	ch = a3
	ci = K
	cj = n
	ck = k
	cl = r
	cm = s
	cn = t
	co = u
	cp = v
	cq = w
	cr = x
	cs = y
	ct = z
	cu = A
	cv = B
	cw = p
	cx = o
	cy = h
	cz = nh
	cA = Ux
	cB = 0
	cC = Ux
	cD = L
	cE = J
	cF = X
	cG = Y
	cH = V
	cI = bh
	cJ = bk
	cK = j
	cL = I
	cM = H
	cN = i
	goto b
z:
	Uu = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < Uu {
		goto dv
	}
	Uv = Uu + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = Uv
	if Uv != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
dv:
	Uw = 0
	b6 = g
	b7 = fz
	b8 = nb
	b9 = nc
	ca = c
	cb = l
	cc = bb
	cd = aZ
	ce = a0
	cf = a1
	cg = a2
	ch = a3
	ci = K
	cj = n
	ck = k
	cl = r
	cm = s
	cn = t
	co = u
	cp = v
	cq = w
	cr = x
	cs = y
	ct = z
	cu = A
	cv = B
	cw = p
	cx = o
	cy = h
	cz = nd
	cA = Uw
	cB = sJ
	cC = Uw
	cD = L
	cE = J
	cF = X
	cG = Y
	cH = V
	cI = bh
	cJ = bz
	cK = j
	cL = I
	cM = H
	cN = i
	goto b
dw:
	Ut = 0
	nb = Ut
	nc = Us
	nd = Ut
	goto z
a9:
	ab = g
	ac = f
	ad = xo
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = xx
	aq = xw
	ar = xp
	as = xq
	at = xr
	au = xs
	av = xt
	aw = xu
	ax = V
	ay = Y
	az = X
	aA = J
	aB = L
	aC = K
	aD = n
	aE = k
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = 0
	aT = h
	aU = xv
	goto a
dx:
	xo = 368
	xp = bb
	xq = aZ
	xr = a0
	xs = a1
	xt = a2
	xu = a3
	xv = Ur
	xw = fz
	xx = bz
	goto a9
dy:
	Vc = Uh
	Vd = 0
	Ve = Ui
	Vf = Uj
	Vg = Uk
	Vh = Ul
	Vi = Um
	Vj = Un
	Vk = Uo
	Vl = Up
	Vm = Uq
	Vn = j
	Vo = I
	Vp = H
	goto dr
g:
	ab = g
	ac = f
	ad = f1
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = G
	aq = F
	ar = f2
	as = f3
	at = f4
	au = f5
	av = f6
	aw = f7
	ax = V
	ay = Y
	az = X
	aA = J
	aB = L
	aC = K
	aD = n
	aE = k
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = f8
	aT = h
	aU = 0
	goto a
dz:
	f1 = 370
	f2 = bb
	f3 = aZ
	f4 = a0
	f5 = a1
	f6 = a2
	f7 = a3
	f8 = bP
	goto g
dA:
	ab = g
	ac = f
	ad = Uf
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = G
	aq = F
	ar = eA
	as = aZ
	at = a0
	au = a1
	av = a2
	aw = a3
	ax = V
	ay = Y
	az = X
	aA = J
	aB = L
	aC = K
	aD = n
	aE = k
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = 0
	aT = h
	aU = Ug
	goto a
ba:
	qB = 0
	c8 = b
	dO = g
	c9 = qB
	dP = f
	fw = 380
	dQ = q
	dR = C
	dS = D
	dT = d
	dU = e
	dV = c
	dW = l
	dX = i
	dY = H
	dZ = I
	d0 = j
	d1 = G
	d2 = F
	d3 = E
	d4 = bv
	d5 = xj
	d6 = xk
	d7 = xl
	d8 = xm
	d9 = V
	ea = Y
	eb = X
	ec = J
	ed = L
	ee = K
	ef = n
	eg = k
	eh = o
	ei = r
	ej = s
	ek = t
	el = u
	em = v
	en = w
	eo = x
	ep = y
	eq = z
	er = A
	es = B
	et = p
	da = bP
	db = h
	dc = xn
	dd = qB
	de = qB
	df = qB
	goto e
dB:
	xj = a0
	xk = a1
	xl = a2
	xm = a3
	xn = 0
	goto ba
l:
	ab = g
	ac = f
	ad = h1
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = G
	aq = F
	ar = E
	as = bv
	at = bi
	au = bA
	av = bB
	aw = bC
	ax = V
	ay = Y
	az = X
	aA = J
	aB = L
	aC = K
	aD = n
	aE = k
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = h2
	aT = h
	aU = bm
	goto a
dC:
	h1 = 387
	h2 = 0
	goto l
bb:
	kR = b
	kS = g
	kT = f
	kU = xg
	kV = q
	kW = C
	kX = D
	kY = d
	kZ = e
	k0 = c
	k1 = l
	k2 = i
	k3 = H
	k4 = I
	k5 = j
	k6 = G
	k7 = F
	k8 = E
	k9 = bv
	la = bi
	lb = bA
	lc = bB
	ld = bC
	le = V
	lf = Y
	lg = X
	lh = J
	li = L
	lj = K
	lk = n
	ll = k
	lm = o
	ln = r
	lo = s
	lp = t
	lq = u
	lr = v
	ls = w
	lt = x
	lu = y
	lv = z
	lw = A
	lx = B
	ly = p
	lz = xh
	lA = h
	lB = bm
	lC = 0
	lD = xi
	goto w
dD:
	xg = 387
	xh = 0
	xi = dk
	goto bb
dE:
	Ue = 0
	c8 = b
	dO = g
	c9 = Ue
	dP = f
	fw = TY
	dQ = q
	dR = C
	dS = D
	dT = d
	dU = e
	dV = c
	dW = l
	dX = i
	dY = H
	dZ = I
	d0 = j
	d1 = G
	d2 = F
	d3 = E
	d4 = TZ
	d5 = T1
	d6 = T2
	d7 = T3
	d8 = T4
	d9 = T5
	ea = T6
	eb = T7
	ec = T8
	ed = T9
	ee = K
	ef = n
	eg = k
	eh = o
	ei = r
	ej = s
	ek = t
	el = u
	em = v
	en = w
	eo = x
	ep = y
	eq = z
	er = A
	es = B
	et = p
	da = Ua
	db = h
	dc = Ub
	dd = Ue
	de = Uc
	df = Ud
	goto e
H:
	gH = g
	gI = f
	gJ = qz
	gK = q
	gL = C
	gM = D
	gN = d
	gO = e
	gP = c
	gQ = l
	gR = i
	gS = H
	gT = I
	gU = j
	gV = G
	gW = F
	gX = E
	gY = bv
	gZ = bi
	g0 = bA
	g1 = bB
	g2 = bC
	g3 = V
	g4 = Y
	g5 = X
	g6 = J
	g7 = L
	g8 = K
	g9 = n
	ha = k
	hb = o
	hc = r
	hd = s
	he = t
	hf = u
	hg = v
	hh = w
	hi = x
	hj = y
	hk = z
	hl = A
	hm = B
	hn = p
	ho = bw
	hp = h
	hq = bm
	hr = qA
	goto j
bc:
	xe = *(*int32)(unsafe.Add(a, uint32(b)+200))
	TW = *(*int32)(unsafe.Add(a, uint32(xe)))
	if 1073741823 < TW {
		goto dF
	}
	TX = TW + -1
	*(*int32)(unsafe.Add(a, uint32(xe))) = TX
	if TX != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, xe)
	a = m.M
dF:
	xf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = xf
	aq1 = Fn5798(m)
	a = m.M
	if aq1 != 0 {
		xg = ts
		xh = xf
		xi = qy
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = xc
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = xd
	aq2 = m.G1
	aq3 = m.G34
	aq4 = *(*int32)(unsafe.Add(a, uint32(aq3)))
	aq5 = m.Env.PyErr_Format(m, aq4, aq2+55203, b+96)
	a = m.M
	xg = ts
	xh = xf
	xi = qy
	goto bb
dG:
	TV = 0
	nm = b
	kQ = TS
	nn = eD
	no = f
	np = TT
	nq = q
	nr = C
	ns = D
	nt = d
	nu = e
	nv = c
	nw = l
	nx = g
	ny = E
	nz = bv
	nA = bi
	nB = fC
	nC = dD
	nD = dC
	nE = K
	nF = n
	nG = k
	nH = r
	nI = s
	nJ = t
	nK = u
	nL = v
	nM = w
	nN = x
	nO = y
	nP = z
	nQ = A
	nR = B
	nS = p
	nT = o
	nU = h
	nV = bm
	nW = cS
	nX = TV
	nY = TV
	nZ = TU
	n0 = L
	n1 = J
	n2 = X
	n3 = Y
	n4 = V
	n5 = F
	n6 = G
	n7 = j
	n8 = I
	n9 = H
	oa = i
	goto D
dH:
	ab = g
	ac = f
	ad = TN
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = G
	aq = F
	ar = E
	as = N
	at = O
	au = P
	av = Q
	aw = R
	ax = TO
	ay = TR
	az = TQ
	aA = J
	aB = L
	aC = K
	aD = n
	aE = k
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = 0
	aT = h
	aU = TP
	goto a
dI:
	ab = g
	ac = f
	ad = TL
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = G
	aq = F
	ar = E
	as = N
	at = O
	au = P
	av = Q
	aw = R
	ax = S
	ay = U
	az = T
	aA = J
	aB = L
	aC = K
	aD = n
	aE = k
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = TM
	aT = h
	aU = 0
	goto a
I:
	Vq = qu
	Vr = qv
	Vs = qw
	Vt = E
	Vu = N
	Vv = O
	Vw = P
	Vx = Q
	Vy = R
	Vz = qx
	VA = T
	VB = U
	VC = S
	VD = F
	VE = G
	VF = j
	VG = I
	VH = H
	goto dq
dJ:
	TL = 411
	TM = 0
	goto dI
s:
	f9 = jr
	ga = j
	gb = G
	gc = F
	gd = E
	ge = N
	gf = O
	gg = P
	gh = Q
	gi = R
	gj = S
	gk = U
	gl = T
	gm = J
	gn = L
	gp = K
	gq = n
	gr = k
	gs = o
	gt = r
	gu = s
	gv = t
	gw = u
	gx = v
	gy = w
	gz = x
	gA = y
	gB = z
	gC = A
	gD = B
	gE = p
	gF = bR
	goto f
A:
	f9 = m5
	ga = j
	gb = G
	gc = F
	gd = E
	ge = N
	gf = O
	gg = P
	gh = Q
	gi = R
	gj = S
	gk = U
	gl = T
	gm = na
	gn = m9
	gp = m6
	gq = m7
	gr = m8
	gs = o
	gt = r
	gu = s
	gv = t
	gw = u
	gx = v
	gy = w
	gz = x
	gA = y
	gB = z
	gC = A
	gD = B
	gE = p
	gF = bR
	goto f
dK:
	ab = g
	ac = f
	ad = Nn
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = G
	aq = F
	ar = E
	as = N
	at = O
	au = P
	av = Q
	aw = R
	ax = S
	ay = U
	az = T
	aA = bg
	aB = bf
	aC = bc
	aD = bd
	aE = be
	aF = eG
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = 0
	aT = h
	aU = pH
	goto a
bd:
	b6 = g
	b7 = jc
	b8 = wX
	b9 = wY
	ca = c
	cb = l
	cc = E
	cd = N
	ce = O
	cf = P
	cg = Q
	ch = R
	ci = bc
	cj = bd
	ck = be
	cl = bn
	cm = uY
	cn = wZ
	co = w0
	cp = w1
	cq = w2
	cr = w3
	cs = w4
	ct = w5
	cu = w6
	cv = w7
	cw = p
	cx = eG
	cy = h
	cz = w8
	cA = w9
	cB = xa
	cC = xb
	cD = bf
	cE = bg
	cF = T
	cG = U
	cH = S
	cI = F
	cJ = G
	cK = j
	cL = I
	cM = H
	cN = i
	goto b
dL:
	qt = 0
	wX = qt
	wY = TK
	wZ = eH
	w0 = bD
	w1 = du
	w2 = cQ
	w3 = cR
	w4 = bx
	w5 = bo
	w6 = bs
	w7 = bp
	w8 = qt
	w9 = qt
	xa = c3
	xb = qt
	goto bd
dM:
	TK = 471
	goto dL
be:
	wX = wJ
	wY = wK
	wZ = bt
	w0 = wL
	w1 = wM
	w2 = wN
	w3 = wO
	w4 = wP
	w5 = wQ
	w6 = wR
	w7 = wS
	w8 = wT
	w9 = wU
	xa = wV
	xb = wW
	goto bd
dN:
	wI = 0
	wJ = wI
	wK = TG
	wL = TH
	wM = du
	wN = cQ
	wO = cR
	wP = bx
	wQ = bo
	wR = bs
	wS = bp
	wT = wI
	wU = wI
	wV = TI
	wW = TJ
	goto be
h:
	TG = fY
	TH = fZ
	TI = f0
	TJ = 0
	goto dN
bf:
	wJ = ww
	wK = wx
	wL = eK
	wM = eL
	wN = wy
	wO = wz
	wP = wA
	wQ = wB
	wR = wC
	wS = wD
	wT = wE
	wU = wF
	wV = wG
	wW = wH
	goto be
i:
	ww = fN
	wx = fO
	wy = eM
	wz = fP
	wA = fQ
	wB = fR
	wC = fS
	wD = fT
	wE = fU
	wF = fV
	wG = fW
	wH = fX
	goto bf
dO:
	fN = 0
	fO = Ty
	fP = Tz
	fQ = TA
	fR = TB
	fS = bs
	fT = bp
	fU = TC
	fV = TD
	fW = TE
	fX = TF
	goto i
bg:
	Ty = wp
	Tz = wq
	TA = wr
	TB = ws
	TC = 0
	TD = wt
	TE = wu
	TF = wv
	goto dO
bh:
	wp = wj
	wq = wk
	wr = wl
	ws = wm
	wt = 0
	wu = wn
	wv = wo
	goto bg
J:
	wj = qo
	wk = qp
	wl = qq
	wm = qr
	wn = qs
	wo = 0
	goto bh
dP:
	qn = 0
	fN = hR
	fO = Tu
	fP = Tv
	fQ = Tw
	fR = Tx
	fS = bs
	fT = bp
	fU = qn
	fV = qn
	fW = qn
	fX = qn
	goto i
dQ:
	Tt = 0
	fN = hR
	fO = Tq
	fP = hT
	fQ = fI
	fR = bo
	fS = bs
	fT = bp
	fU = Tt
	fV = Tt
	fW = Tr
	fX = Ts
	goto i
dR:
	Tq = To
	Tr = Tp
	Ts = 0
	goto dQ
bi:
	To = wi
	Tp = 0
	goto dR
dS:
	fN = Ti
	fO = Tj
	fP = hT
	fQ = fI
	fR = p1
	fS = bs
	fT = bp
	fU = Tk
	fV = Tl
	fW = Tm
	fX = Tn
	goto i
dT:
	qm = 0
	Ti = hR
	Tj = 497
	Tk = qm
	Tl = qm
	Tm = qm
	Tn = qm
	goto dS
dU:
	Tu = 498
	Tv = c4
	Tw = c5
	Tx = c6
	goto dP
bj:
	wj = vC
	wk = c4
	wl = c5
	wm = c6
	wn = 0
	wo = wh
	goto bh
bk:
	Th = 0
	fN = Th
	fO = wd
	fP = c4
	fQ = c5
	fR = c6
	fS = by
	fT = bp
	fU = Th
	fV = we
	fW = wf
	fX = wg
	goto i
dV:
	wd = Te
	we = 0
	wf = Tf
	wg = Tg
	goto bk
dW:
	wd = Tb
	we = Td
	wf = Tc
	wg = 0
	goto bk
m:
	f9 = hZ
	ga = j
	gb = G
	gc = F
	gd = E
	ge = N
	gf = O
	gg = P
	gh = Q
	gi = R
	gj = S
	gk = U
	gl = T
	gm = bg
	gn = bf
	gp = bc
	gq = bd
	gr = be
	gs = bT
	gt = bU
	gu = bV
	gv = bW
	gw = bX
	gx = bY
	gy = bZ
	gz = b0
	gA = b1
	gB = b2
	gC = b3
	gD = b4
	gE = bM
	gF = h0
	goto f
dX:
	ql = 0
	b6 = g
	b7 = S8
	b8 = ql
	b9 = S9
	ca = c
	cb = l
	cc = E
	cd = N
	ce = O
	cf = P
	cg = Q
	ch = R
	ci = bc
	cj = bd
	ck = be
	cl = bU
	cm = bV
	cn = bW
	co = bX
	cp = bY
	cq = bZ
	cr = b0
	cs = b1
	ct = b2
	cu = b3
	cv = b4
	cw = bM
	cx = bT
	cy = h
	cz = ql
	cA = ql
	cB = Ta
	cC = ql
	cD = bf
	cE = bg
	cF = T
	cG = U
	cH = S
	cI = F
	cJ = G
	cK = j
	cL = I
	cM = H
	cN = i
	goto b
dY:
	ab = g
	ac = f
	ad = S6
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = G
	aq = F
	ar = E
	as = N
	at = O
	au = P
	av = Q
	aw = R
	ax = S
	ay = U
	az = T
	aA = bg
	aB = bf
	aC = bc
	aD = bd
	aE = be
	aF = bT
	aG = bU
	aH = bV
	aI = bW
	aJ = bX
	aK = bY
	aL = bZ
	aM = b0
	aN = b1
	aO = b2
	aP = b3
	aQ = b4
	aR = bM
	aS = 0
	aT = h
	aU = S7
	goto a
t:
	ab = g
	ac = f
	ad = jp
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = G
	aq = F
	ar = E
	as = N
	at = O
	au = P
	av = Q
	aw = R
	ax = S
	ay = U
	az = T
	aA = bg
	aB = bf
	aC = bc
	aD = bd
	aE = be
	aF = bT
	aG = bU
	aH = bV
	aI = bW
	aJ = bX
	aK = bY
	aL = bZ
	aM = b0
	aN = b1
	aO = b2
	aP = b3
	aQ = b4
	aR = bM
	aS = jo
	aT = h
	aU = jq
	goto a
K:
	j2 = b
	j3 = qh
	j4 = qi
	j5 = f
	j6 = qj
	j7 = q
	j8 = C
	j9 = D
	ka = d
	kb = e
	kc = c
	kd = l
	ke = g
	kf = E
	kg = N
	kh = O
	ki = P
	kj = Q
	kk = R
	kl = bc
	km = bd
	kn = be
	ko = bU
	kp = bV
	kq = bW
	kr = bX
	ks = bY
	kt = bZ
	ku = b0
	kv = b1
	kw = b2
	kx = b3
	ky = b4
	kz = bM
	kA = bT
	kB = h
	kC = 0
	kD = cS
	kE = qk
	kF = bf
	kG = bg
	kH = T
	kI = U
	kJ = S
	kK = F
	kL = G
	kM = j
	kN = I
	kO = H
	kP = i
	goto p
bl:
	nm = b
	kQ = dx
	nn = b5
	no = f
	np = vV
	nq = q
	nr = C
	ns = D
	nt = d
	nu = e
	nv = c
	nw = l
	nx = g
	ny = E
	nz = N
	nA = O
	nB = P
	nC = Q
	nD = R
	nE = bc
	nF = bd
	nG = be
	nH = bU
	nI = bV
	nJ = bW
	nK = bX
	nL = bY
	nM = bZ
	nN = b0
	nO = b1
	nP = b2
	nQ = b3
	nR = b4
	nS = bM
	nT = bT
	nU = h
	nV = wa
	nW = cS
	nX = wb
	nY = hX
	nZ = wc
	n0 = bf
	n1 = bg
	n2 = T
	n3 = U
	n4 = S
	n5 = F
	n6 = G
	n7 = j
	n8 = I
	n9 = H
	oa = i
	goto D
dZ:
	S5 = 0
	wa = S5
	wb = S4
	wc = S5
	goto bl
jo:
	yc = b
	yd = v7
	ye = b5
	yf = f
	yg = v8
	yh = q
	yi = C
	yj = D
	yk = d
	yl = e
	ym = c
	yn = l
	yo = g
	yp = E
	yq = N
	yr = O
	ys = P
	yt = Q
	yu = R
	yv = bc
	yw = bd
	yx = be
	yy = bU
	yz = bV
	yA = bW
	yB = bX
	yC = bY
	yD = bZ
	yE = b0
	yF = b1
	yG = b2
	yH = b3
	yI = b4
	yJ = bM
	yK = bT
	yL = h
	yM = v9
	yN = cS
	yO = bf
	yP = bg
	yQ = T
	yR = U
	yS = S
	yT = F
	yU = G
	yV = j
	yW = I
	yX = H
	yY = i
	goto aU
G:
	Bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Bm {
		goto d0
	}
	Bn = Bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Bn
	if Bn != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d0:
	xC = g
	xD = c
	xE = ew
	xF = cV
	xG = bG
	xH = bH
	xI = bq
	xJ = bk
	xK = bh
	xL = bb
	xM = aZ
	xN = a0
	xO = a1
	xP = a2
	xQ = a3
	xR = V
	xS = Y
	xT = X
	xU = J
	xV = L
	xW = K
	xX = n
	xY = k
	xZ = o
	x0 = r
	x1 = s
	x2 = t
	x3 = u
	x4 = v
	x5 = w
	x6 = x
	x7 = y
	x8 = z
	x9 = A
	ya = B
	yb = p
	goto c7
jd:
	Bk = m.T0[lN].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if Bk != 0 {
		l = Bk
		ow = ex
		goto jf
	}
	Bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if Bl == 0 {
		goto G
	}
	aex = m.G15
	aey = *(*int32)(unsafe.Add(a, uint32(aex)))
	aez = Fn5719(m, Bl, aey)
	a = m.M
	if aez != 0 {
		goto jp
	}
	V2 = ew
	V3 = cV
	V4 = bG
	V5 = bH
	V6 = bq
	V7 = bk
	V8 = bh
	V9 = bb
	Wa = aZ
	Wb = a0
	Wc = a1
	Wd = a2
	We = a3
	Wf = V
	Wg = Y
	Wh = X
	Wi = J
	Wj = L
	Wk = K
	Wl = n
	Wm = k
	Wn = o
	Wo = r
	Wp = s
	Wq = t
	Wr = u
	Ws = v
	Wt = w
	Wu = x
	Wv = y
	Ww = z
	Wx = A
	Wy = B
	Wz = p
	WA = 0
	WB = h
	goto i8
dk:
	*(*int32)(unsafe.Add(a, uint32(r7))) = Bj + 1
	r8 = r7
	goto dl
je:
	if Bg <= ex {
		goto G
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(h+16+ex<<2)))
	Bi = *(*int32)(unsafe.Add(a, uint32(r6)))
	if 1073741823 < Bi {
		r8 = r6
		goto dl
	}
	Bj = Bi
	r7 = r6
	goto dk
jp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
jg:
	Bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if Bs == 0 {
		goto jq
	}
	aeC = m.G20
	aeD = *(*int32)(unsafe.Add(a, uint32(aeC)))
	aeE = m.Env.PyErr_GivenExceptionMatches(m, Bs, aeD)
	a = m.M
	if aeE == 0 {
		goto do
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jq:
	Bt = Fn5700(m, r9)
	a = m.M
	if Bt == 0 {
		goto do
	}
	ey = Bt
	goto dm
jh:
	sa = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	sb = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	Bu = *(*int32)(unsafe.Add(a, uint32(sb)))
	if 1073741823 < Bu {
		goto jr
	}
	*(*int32)(unsafe.Add(a, uint32(sb))) = Bu + 1
jr:
	Bv = *(*int32)(unsafe.Add(a, uint32(sa)))
	if 1073741823 < Bv {
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(sa))) = Bv + 1
js:
	Bw = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < Bw {
		goto d1
	}
	Bx = Bw + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = Bx
	if Bx != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
d1:
	iR = sa
	By = b + 160
	Bz = 1
	hu = sb
	goto ji
jt:
	ox = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = BC
	if ox == 0 {
		goto bm
	}
	BM = *(*int32)(unsafe.Add(a, uint32(ox)))
	if 1073741823 < BM {
		goto bm
	}
	BN = BM + -1
	*(*int32)(unsafe.Add(a, uint32(ox))) = BN
	if BN != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ox)
	a = m.M
bm:
	oy = 0
	i = m.Env.PyList_New(m, oy)
	a = m.M
	if i != 0 {
		goto ju
	}
	ab = g
	ac = f
	ad = 339
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = cV
	am = bG
	an = bH
	ao = bq
	ap = bk
	aq = bh
	ar = bb
	as = aZ
	at = a0
	au = a1
	av = a2
	aw = a3
	ax = V
	ay = Y
	az = X
	aA = J
	aB = L
	aC = K
	aD = n
	aE = k
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = oy
	aT = h
	aU = 0
	goto a
jj:
	BA = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < BA {
		BB = lP
		goto jv
	}
	*(*int32)(unsafe.Add(a, uint32(lP))) = BA + 1
	aeI = *(*int32)(unsafe.Add(a, uint32(b)+204))
	BB = aeI
jv:
	BC = m.Env.PyObject_Vectorcall(m, iR, By, Bz, BB)
	a = m.M
	if hu == 0 {
		goto bn
	}
	BD = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < BD {
		goto bn
	}
	BE = BD + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = BE
	if BE != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
bn:
	sc = *(*int32)(unsafe.Add(a, uint32(b)+204))
	BF = *(*int32)(unsafe.Add(a, uint32(sc)))
	if 1073741823 < BF {
		goto d2
	}
	BG = BF + -1
	*(*int32)(unsafe.Add(a, uint32(sc))) = BG
	if BG != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, sc)
	a = m.M
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	BH = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < BH {
		goto d3
	}
	BI = BH + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = BI
	if BI != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
d3:
	if BC != 0 {
		goto jt
	}
	BJ = 0
	BK = BJ
	BL = BJ
	goto jk
ju:
	if cV == 0 {
		goto bo
	}
	BO = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < BO {
		goto bo
	}
	BP = BO + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = BP
	if BP != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bo:
	BQ = m.G1
	aeJ = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[9])))
	sd = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[23])))
	aeK = *(*int32)(unsafe.Add(a, uint32(sd)+12))
	oz = m.Env.X_PyDict_GetItem_KnownHash(m, aeJ, sd, aeK)
	a = m.M
	if oz == 0 {
		goto jw
	}
	BR = *(*int32)(unsafe.Add(a, uint32(oz)))
	if 1073741823 < BR {
		goto jx
	}
	*(*int32)(unsafe.Add(a, uint32(oz))) = BR + 1
jx:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oz
jy:
	aeO = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(aeO)+uint32(_consts[24])))
	aeP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BW = *(*int32)(unsafe.Add(a, uint32(aeP)+72))
	if BW == 0 {
		goto jz
	}
	aeQ = m.T0[BW].(func(*base.Module, int32, int32) int32)(m, c, BV)
	a = m.M
	hv = aeQ
jA:
	if hv != 0 {
		goto jB
	}
	ni = 342
	nj = oy
	goto x
jw:
	BS = m.Env.PyErr_Occurred(m)
	a = m.M
	if BS == 0 {
		goto d4
	}
	aeL = m.G20
	aeM = *(*int32)(unsafe.Add(a, uint32(aeL)))
	aeN = m.Env.PyErr_GivenExceptionMatches(m, BS, aeM)
	a = m.M
	if aeN != 0 {
		goto jC
	}
	BT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = BT
	ni = 341
	nj = BT
	goto x
d4:
	BU = Fn5700(m, sd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = BU
	if BU != 0 {
		goto jy
	}
	ni = 341
	nj = oy
	goto x
jC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d4
jz:
	aeR = m.Env.PyObject_GetAttr(m, c, BV)
	a = m.M
	hv = aeR
	goto jA
jB:
	se = *(*int32)(unsafe.Add(a, uint32(b)+204))
	aeS = *(*int32)(unsafe.Add(a, uint32(se)+4))
	aeT = m.G32
	if aeS == aeT {
		goto jD
	}
	oA = cT
	oB = -2147483648
	ez = 0
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hv
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ez
	aeU = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(aeU)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = lR
	if lR != 0 {
		goto jE
	}
	Cb = hv
	Cc = ez
jF:
	gH = g
	gI = f
	gJ = 341
	gK = q
	gL = C
	gM = D
	gN = d
	gO = e
	gP = c
	gQ = l
	gR = i
	gS = bG
	gT = bH
	gU = bq
	gV = bk
	gW = bh
	gX = bb
	gY = aZ
	gZ = a0
	g0 = a1
	g1 = a2
	g2 = a3
	g3 = V
	g4 = Y
	g5 = X
	g6 = J
	g7 = L
	g8 = K
	g9 = n
	ha = k
	hb = o
	hc = r
	hd = s
	he = t
	hf = u
	hg = v
	hh = w
	hi = x
	hj = y
	hk = z
	hl = A
	hm = B
	hn = p
	ho = Cb
	hp = h
	hq = Cc
	hr = 0
	goto j
jD:
	sf = *(*int32)(unsafe.Add(a, uint32(se)+8))
	lQ = *(*int32)(unsafe.Add(a, uint32(se)+12))
	BX = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if 1073741823 < BX {
		goto jG
	}
	*(*int32)(unsafe.Add(a, uint32(lQ))) = BX + 1
jG:
	BY = *(*int32)(unsafe.Add(a, uint32(sf)))
	if 1073741823 < BY {
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(sf))) = BY + 1
jH:
	sg = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = sf
	sh = 1
	si = b + 160
	BZ = *(*int32)(unsafe.Add(a, uint32(sg)))
	if 1073741823 < BZ {
		oA = si
		oB = sh
		ez = lQ
		goto bp
	}
	B0 = BZ + -1
	*(*int32)(unsafe.Add(a, uint32(sg))) = B0
	if B0 != 0 {
		oA = si
		oB = sh
		ez = lQ
		goto bp
	}
	m.Env.X_Py_Dealloc(m, sg)
	a = m.M
	oA = si
	oB = sh
	ez = lQ
	goto bp
jI:
	Cd = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	aeX = m.G13
	if Cd == aeX {
		goto jJ
	}
	aeY = m.G11
	if Cd != aeY {
		goto jK
	}
	Ce = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if Ce != 2 {
		lS = Ce
		goto d5
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	sm = *(*int32)(unsafe.Add(a, uint32(Cf)))
	Cg = *(*int32)(unsafe.Add(a, uint32(sm)))
	if 1073741823 < Cg {
		Ch = Cf
		goto jL
	}
	*(*int32)(unsafe.Add(a, uint32(sm))) = Cg + 1
	aeZ = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	Ch = aeZ
jL:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = sm
	sn = *(*int32)(unsafe.Add(a, uint32(Ch)+4))
	Ci = *(*int32)(unsafe.Add(a, uint32(sn)))
	if 1073741823 < Ci {
		goto jM
	}
	*(*int32)(unsafe.Add(a, uint32(sn))) = Ci + 1
jM:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = sn
d6:
	Cp = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < Cp {
		goto L
	}
	Cq = Cp + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = Cq
	if Cq == 0 {
		Cx = bI
		goto d7
	}
L:
	H = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bG == 0 {
		goto bq
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < Cy {
		goto bq
	}
	Cz = Cy + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = Cz
	if Cz != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bq:
	CA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = CA
	I = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bH == CA {
		goto br
	}
	CB = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < CB {
		goto br
	}
	CC = CB + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = CC
	if CC != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	afa = m.G26
	if I == afa {
		goto d8
	}
	afb = m.G14
	if I == afb {
		goto d8
	}
	afc = m.G5
	if I != afc {
		goto jN
	}
d8:
	afd = m.G26
	CF = base.B2i32(I == afd)
jO:
	if CF == 0 {
		goto M
	}
	hw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	CG = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < CG {
		goto jP
	}
	*(*int32)(unsafe.Add(a, uint32(hw))) = CG + 1
jP:
	st = 346
	CH = 0
	lT = m.Env.PyList_New(m, CH)
	a = m.M
	if lT != 0 {
		goto jQ
	}
	Uy = st
	Uz = bq
	UA = bk
	UB = bh
	UC = bb
	UD = aZ
	UE = a0
	UF = a1
	UG = a2
	UH = a3
	UI = V
	UJ = Y
	UK = X
	UL = J
	UM = L
	UN = K
	UO = n
	UP = k
	UQ = o
	UR = r
	US = s
	UT = t
	UU = u
	UV = v
	UW = w
	UX = x
	UY = y
	UZ = z
	U0 = A
	U1 = B
	U2 = p
	U3 = hw
	U4 = CH
	goto du
jE:
	B1 = *(*int32)(unsafe.Add(a, uint32(lR)))
	if 1073741823 < B1 {
		B2 = lR
		goto jR
	}
	*(*int32)(unsafe.Add(a, uint32(lR))) = B1 + 1
	aeV = *(*int32)(unsafe.Add(a, uint32(b)+200))
	B2 = aeV
jR:
	aeW = *(*int32)(unsafe.Add(a, uint32(b)+204))
	bI = m.Env.PyObject_Vectorcall(m, aeW, oA, oB, B2)
	a = m.M
	if ez == 0 {
		goto bs
	}
	B3 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < B3 {
		goto bs
	}
	B4 = B3 + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = B4
	if B4 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
bs:
	B5 = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < B5 {
		goto d9
	}
	B6 = B5 + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = B6
	if B6 != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
d9:
	sj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	B7 = *(*int32)(unsafe.Add(a, uint32(sj)))
	if 1073741823 < B7 {
		goto ea
	}
	B8 = B7 + -1
	*(*int32)(unsafe.Add(a, uint32(sj))) = B8
	if B8 != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, sj)
	a = m.M
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	sk = *(*int32)(unsafe.Add(a, uint32(b)+204))
	B9 = *(*int32)(unsafe.Add(a, uint32(sk)))
	if 1073741823 < B9 {
		goto eb
	}
	Ca = B9 + -1
	*(*int32)(unsafe.Add(a, uint32(sk))) = Ca
	if Ca != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, sk)
	a = m.M
eb:
	sl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = sl
	if bI != 0 {
		goto jI
	}
	Cb = sl
	Cc = sl
	goto jF
d7:
	m.Env.X_Py_Dealloc(m, Cx)
	a = m.M
	goto L
jS:
	Cr = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < Cr {
		goto ec
	}
	Cs = Cr + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = Cs
	if Cs != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ec:
	ae7 = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	sr = *(*int32)(unsafe.Add(a, uint32(ae7)+112))
	ss = m.T0[sr].(func(*base.Module, int32) int32)(m, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ss
	if ss != 0 {
		goto jT
	}
	U5 = 0
	goto ds
ed:
	xz = 0
	xA = 340
	goto a8
jK:
	cW = m.Env.PyObject_GetIter(m, bI)
	a = m.M
	if cW != 0 {
		goto jS
	}
	goto ed
jU:
	sp = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = sp
	Cn = *(*int32)(unsafe.Add(a, uint32(sp)))
	if 1073741823 < Cn {
		goto jV
	}
	*(*int32)(unsafe.Add(a, uint32(sp))) = Cn + 1
jV:
	sq = *(*int32)(unsafe.Add(a, uint32(bI)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = sq
	Co = *(*int32)(unsafe.Add(a, uint32(sq)))
	if 1073741823 < Co {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(sq))) = Co + 1
	goto d6
d5:
	if lS < 3 {
		goto jW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	ae0 = m.G1
	ae1 = m.G34
	ae2 = *(*int32)(unsafe.Add(a, uint32(ae1)))
	ae3 = m.Env.PyErr_Format(m, ae2, ae0+106052, b+112)
	a = m.M
	goto ed
jJ:
	Cj = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if Cj == 2 {
		goto jU
	}
	lS = Cj
	goto d5
jW:
	so = 0
	Ck = 340
	if lS < so {
		xz = so
		xA = Ck
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = lS
	Cl = m.G1
	if lS == 1 {
		goto jX
	}
	Cm = 29034
jY:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Cl + Cm
	ae4 = m.G34
	ae5 = *(*int32)(unsafe.Add(a, uint32(ae4)))
	ae6 = m.Env.PyErr_Format(m, ae5, Cl+55203, b+128)
	a = m.M
	xz = so
	xA = Ck
	goto a8
jX:
	Cm = 106588
	goto jY
jT:
	Ct = m.T0[sr].(func(*base.Module, int32) int32)(m, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Ct
	if Ct == 0 {
		U5 = 1
		goto ds
	}
	Cu = 0
	ae8 = m.T0[sr].(func(*base.Module, int32) int32)(m, cW)
	a = m.M
	ae9 = Fn5795(m, ae8, 2)
	a = m.M
	if !(Cu <= ae9) {
		ab = g
		ac = f
		ad = 340
		ae = q
		af = C
		ag = D
		ah = d
		ai = e
		aj = c
		ak = l
		al = i
		am = bG
		an = bH
		ao = bq
		ap = bk
		aq = bh
		ar = bb
		as = aZ
		at = a0
		au = a1
		av = a2
		aw = a3
		ax = V
		ay = Y
		az = X
		aA = J
		aB = L
		aC = K
		aD = n
		aE = k
		aF = o
		aG = r
		aH = s
		aI = t
		aJ = u
		aK = v
		aL = w
		aM = x
		aN = y
		aO = z
		aP = A
		aQ = B
		aR = p
		aS = cW
		aT = h
		aU = Cu
		goto a
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < Cv {
		goto L
	}
	Cw = Cv + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = Cw
	if Cw != 0 {
		goto L
	}
	Cx = cW
	goto d7
jN:
	CD = 0
	CE = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if CD <= CE {
		CF = CE
		goto jO
	}
	j0 = 345
	j1 = CD
	goto q
M:
	afk = m.G26
	if H == afk {
		goto ee
	}
	afl = m.G14
	if H == afl {
		goto ee
	}
	afm = m.G5
	if H != afm {
		goto jZ
	}
ee:
	afn = m.G26
	CZ = base.B2i32(H == afn)
j0:
	if CZ == 0 {
		goto N
	}
	oE = Fn5825(m, C, H)
	a = m.M
	if oE != 0 {
		goto j1
	}
	j0 = 348
	j1 = 0
	goto q
jQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lT
	CI = m.G1
	afe = *(*int32)(unsafe.Add(a, uint32(CI)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = afe
	aff = *(*int32)(unsafe.Add(a, uint32(CI)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hw
	afg = m.Env.PyObject_VectorcallMethod(m, aff, b+160, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = afg
	CJ = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < CJ {
		goto ef
	}
	CK = CJ + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = CK
	if CK != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
ef:
	CL = *(*int32)(unsafe.Add(a, uint32(lT)))
	if 1073741823 < CL {
		goto eg
	}
	CM = CL + -1
	*(*int32)(unsafe.Add(a, uint32(lT))) = CM
	if CM != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, lT)
	a = m.M
eg:
	lU = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if lU == 0 {
		j0 = st
		j1 = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = lU
	CN = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < CN {
		CO = lU
		goto j2
	}
	*(*int32)(unsafe.Add(a, uint32(lU))) = CN + 1
	afh = *(*int32)(unsafe.Add(a, uint32(b)+200))
	CO = afh
j2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = CO
	afi = m.G1
	afj = *(*int32)(unsafe.Add(a, uint32(afi)+uint32(_consts[28])))
	CP = 0
	oC = m.Env.PyObject_VectorcallMethod(m, afj, b+160, int32(-2147483646), CP)
	a = m.M
	oD = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if oD == CP {
		goto bt
	}
	CQ = *(*int32)(unsafe.Add(a, uint32(oD)))
	if 1073741823 < CQ {
		goto bt
	}
	CR = CQ + -1
	*(*int32)(unsafe.Add(a, uint32(oD))) = CR
	if CR != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, oD)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	su = *(*int32)(unsafe.Add(a, uint32(b)+204))
	CS = *(*int32)(unsafe.Add(a, uint32(su)))
	if 1073741823 < CS {
		goto eh
	}
	CT = CS + -1
	*(*int32)(unsafe.Add(a, uint32(su))) = CT
	if CT != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, su)
	a = m.M
eh:
	CU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = CU
	if oC == 0 {
		f9 = st
		ga = bq
		gb = bk
		gc = bh
		gd = bb
		ge = aZ
		gf = a0
		gg = a1
		gh = a2
		gi = a3
		gj = V
		gk = Y
		gl = X
		gm = J
		gn = L
		gp = K
		gq = n
		gr = k
		gs = o
		gt = r
		gu = s
		gv = t
		gw = u
		gx = v
		gy = w
		gz = x
		gA = y
		gB = z
		gC = A
		gD = B
		gE = p
		gF = CU
		goto f
	}
	CV = *(*int32)(unsafe.Add(a, uint32(oC)))
	if 1073741823 < CV {
		goto M
	}
	CW = CV + -1
	*(*int32)(unsafe.Add(a, uint32(oC))) = CW
	if CW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, oC)
	a = m.M
	goto M
jZ:
	CX = 0
	CY = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if CX <= CY {
		CZ = CY
		goto j0
	}
	j0 = 347
	j1 = CX
	goto q
N:
	C2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = C2
	C3 = m.G1
	afo = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[9])))
	sv = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[29])))
	afp = *(*int32)(unsafe.Add(a, uint32(sv)+12))
	lV = m.Env.X_PyDict_GetItem_KnownHash(m, afo, sv, afp)
	a = m.M
	if lV == C2 {
		goto j3
	}
	C4 = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < C4 {
		goto j4
	}
	*(*int32)(unsafe.Add(a, uint32(lV))) = C4 + 1
j4:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = lV
	oF = lV
j5:
	aft = *(*int32)(unsafe.Add(a, uint32(oF)+4))
	afu = m.G32
	if aft != afu {
		oG = -2147483648
		oH = fx
		goto bu
	}
	sx = *(*int32)(unsafe.Add(a, uint32(oF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = sx
	sy = *(*int32)(unsafe.Add(a, uint32(oF)+8))
	C7 = *(*int32)(unsafe.Add(a, uint32(sx)))
	if 1073741823 < C7 {
		goto j6
	}
	*(*int32)(unsafe.Add(a, uint32(sx))) = C7 + 1
j6:
	C8 = *(*int32)(unsafe.Add(a, uint32(sy)))
	if 1073741823 < C8 {
		goto j7
	}
	*(*int32)(unsafe.Add(a, uint32(sy))) = C8 + 1
j7:
	sz = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = sy
	sA = 1
	sB = b + 160
	C9 = *(*int32)(unsafe.Add(a, uint32(sz)))
	if 1073741823 < C9 {
		oG = sA
		oH = sB
		goto bu
	}
	Da = C9 + -1
	*(*int32)(unsafe.Add(a, uint32(sz))) = Da
	if Da != 0 {
		oG = sA
		oH = sB
		goto bu
	}
	m.Env.X_Py_Dealloc(m, sz)
	a = m.M
	oG = sA
	oH = sB
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	afv = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = afv
	afw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(afw)+uint32(_consts[30])))
	if hx == 0 {
		goto bv
	}
	Db = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < Db {
		goto j8
	}
	*(*int32)(unsafe.Add(a, uint32(hx))) = Db + 1
j8:
	afx = *(*int32)(unsafe.Add(a, uint32(b)+200))
	j = m.Env.PyObject_Vectorcall(m, afx, oH, oG, hx)
	a = m.M
	oI = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if oI == 0 {
		goto bw
	}
	Dc = *(*int32)(unsafe.Add(a, uint32(oI)))
	if 1073741823 < Dc {
		goto bw
	}
	Dd = Dc + -1
	*(*int32)(unsafe.Add(a, uint32(oI))) = Dd
	if Dd != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, oI)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	De = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < De {
		goto ei
	}
	Df = De + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = Df
	if Df != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
ei:
	sC = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Dg = *(*int32)(unsafe.Add(a, uint32(sC)))
	if 1073741823 < Dg {
		goto ej
	}
	Dh = Dg + -1
	*(*int32)(unsafe.Add(a, uint32(sC))) = Dh
	if Dh != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, sC)
	a = m.M
ej:
	Di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Di
	if j == Di {
		goto bv
	}
	if bq == 0 {
		goto bx
	}
	Dj = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < Dj {
		goto bx
	}
	Dk = Dj + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = Dk
	if Dk != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bx:
	Dl = 0
	afy = m.Env.PyList_Extend(m, i, j)
	a = m.M
	if afy != -1 {
		goto j9
	}
	ab = g
	ac = f
	ad = 355
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = bk
	aq = bh
	ar = bb
	as = aZ
	at = a0
	au = a1
	av = a2
	aw = a3
	ax = V
	ay = Y
	az = X
	aA = J
	aB = L
	aC = K
	aD = n
	aE = k
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = Dl
	aT = h
	aU = 0
	goto a
j1:
	C0 = *(*int32)(unsafe.Add(a, uint32(oE)))
	if 1073741823 < C0 {
		goto N
	}
	C1 = C0 + -1
	*(*int32)(unsafe.Add(a, uint32(oE))) = C1
	if C1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, oE)
	a = m.M
	goto N
j9:
	afz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if afz != 0 {
		goto ka
	}
	F = bh
	G = bk
kb:
	Ez = m.G1
	agD = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[9])))
	sS = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[31])))
	agE = *(*int32)(unsafe.Add(a, uint32(sS)+12))
	l9 = m.Env.X_PyDict_GetItem_KnownHash(m, agD, sS, agE)
	a = m.M
	if l9 == 0 {
		goto kc
	}
	EA = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 1073741823 < EA {
		goto kd
	}
	*(*int32)(unsafe.Add(a, uint32(l9))) = EA + 1
kd:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l9
	ED = l9
ke:
	bP = 0
	EE = m.Env.PySequence_Contains(m, ED, l)
	a = m.M
	if EE < bP {
		EJ = bP
		goto ek
	}
	sU = *(*int32)(unsafe.Add(a, uint32(b)+200))
	EF = *(*int32)(unsafe.Add(a, uint32(sU)))
	if 1073741823 < EF {
		goto el
	}
	EG = EF + -1
	*(*int32)(unsafe.Add(a, uint32(sU))) = EG
	if EG != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, sU)
	a = m.M
el:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if EE != 1 {
		E = bb
		goto em
	}
	EH = m.G1
	agI = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[9])))
	sV = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[32])))
	agJ = *(*int32)(unsafe.Add(a, uint32(sV)+12))
	ma = m.Env.X_PyDict_GetItem_KnownHash(m, agI, sV, agJ)
	a = m.M
	if ma == 0 {
		goto kf
	}
	EI = *(*int32)(unsafe.Add(a, uint32(ma)))
	if 1073741823 < EI {
		dB = ma
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(ma))) = EI + 1
	dB = ma
en:
	agN = m.G1
	EM = *(*int32)(unsafe.Add(a, uint32(agN)+uint32(_consts[33])))
	agO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	EN = *(*int32)(unsafe.Add(a, uint32(agO)+72))
	if EN == 0 {
		goto kg
	}
	agP = m.T0[EN].(func(*base.Module, int32, int32) int32)(m, l0, EM)
	a = m.M
	sW = agP
kh:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = sW
	if sW != 0 {
		goto ki
	}
	ab = g
	ac = f
	ad = 371
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = G
	aq = F
	ar = bb
	as = aZ
	at = a0
	au = a1
	av = a2
	aw = a3
	ax = V
	ay = Y
	az = X
	aA = J
	aB = L
	aC = K
	aD = n
	aE = k
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = bP
	aT = h
	aU = dB
	goto a
bv:
	j0 = 349
	j1 = 0
	goto q
j3:
	C5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if C5 == 0 {
		goto eo
	}
	afq = m.G20
	afr = *(*int32)(unsafe.Add(a, uint32(afq)))
	afs = m.Env.PyErr_GivenExceptionMatches(m, C5, afr)
	a = m.M
	if afs != 0 {
		goto kj
	}
	C6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = C6
	j0 = 349
	j1 = C6
	goto q
eo:
	sw = Fn5700(m, sv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = sw
	if sw == 0 {
		goto bv
	}
	oF = sw
	goto j5
kj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto eo
ka:
	bz = m.Env.PyDict_New(m)
	a = m.M
	if bz == 0 {
		sD = 0
		ne = sD
		nf = sD
		ng = 357
		nh = sD
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = i
	Dm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Dm {
		oJ = i
		goto kk
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Dm + 1
	afA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	oJ = afA
kk:
	Dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Dn
	afB = *(*int32)(unsafe.Add(a, uint32(oJ)+8))
	if afB < 1 {
		lY = Dn
		oL = oJ
		goto ep
	}
	Do = 0
	lW = Do
	sE = Do
	Dp = oJ
kl:
	afC = *(*int32)(unsafe.Add(a, uint32(Dp)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(afC+sE<<2)))
	Dq = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < Dq {
		Dr = sE
		goto km
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = Dq + 1
	afD = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Dr = afD
km:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Dr + 1
	if lW == 0 {
		goto by
	}
	Ds = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < Ds {
		goto by
	}
	Dt = Ds + -1
	*(*int32)(unsafe.Add(a, uint32(lW))) = Dt
	if Dt != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, lW)
	a = m.M
by:
	Du = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	afE = m.G9
	afF = m.G1
	Dv = *(*int32)(unsafe.Add(a, uint32(afF)+uint32(_consts[34])))
	if Du == afE {
		goto kn
	}
	afG = m.G10
	if Du != afG {
		goto ko
	}
kn:
	afH = Fn5809(m, bN, Dv)
	a = m.M
	lX = afH
kp:
	sF = 0
	oK = 358
	if lX != 0 {
		goto kq
	}
	ne = bN
	nf = sF
	ng = oK
	nh = 0
	goto y
ep:
	DC = *(*int32)(unsafe.Add(a, uint32(oL)))
	if 1073741823 < DC {
		goto eq
	}
	DD = DC + -1
	*(*int32)(unsafe.Add(a, uint32(oL))) = DD
	if DD != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, oL)
	a = m.M
eq:
	DE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = DE
	if lY == DE {
		goto bz
	}
	DF = *(*int32)(unsafe.Add(a, uint32(lY)))
	if 1073741823 < DF {
		goto bz
	}
	DG = DF + -1
	*(*int32)(unsafe.Add(a, uint32(lY))) = DG
	if DG != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, lY)
	a = m.M
bz:
	if bk == 0 {
		goto bA
	}
	DH = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < DH {
		goto bA
	}
	DI = DH + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = DI
	if DI != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bA:
	fz = m.Env.PyDict_New(m)
	a = m.M
	if fz != 0 {
		goto kr
	}
	DJ = 0
	ab = g
	ac = f
	ad = 360
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = bz
	aq = bh
	ar = bb
	as = aZ
	at = a0
	au = a1
	av = a2
	aw = a3
	ax = V
	ay = Y
	az = X
	aA = J
	aB = L
	aC = K
	aD = n
	aE = k
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = DJ
	aT = h
	aU = DJ
	goto a
ks:
	lY = bN
	oL = sH
	goto ep
ko:
	afI = m.Env.PyObject_GetItem(m, bN, Dv)
	a = m.M
	lX = afI
	goto kp
kq:
	Dw = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	afJ = m.G9
	afK = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(afK)+uint32(_consts[35])))
	if Dw == afJ {
		goto kt
	}
	afL = m.G10
	if Dw != afL {
		goto ku
	}
kt:
	afM = Fn5809(m, bN, Dx)
	a = m.M
	sG = afM
kv:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = sG
	if sG != 0 {
		goto kw
	}
	ne = bN
	nf = sF
	ng = oK
	nh = lX
	goto y
ku:
	afN = m.Env.PyObject_GetItem(m, bN, Dx)
	a = m.M
	sG = afN
	goto kv
kw:
	fy = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if fy == 0 {
		ne = bN
		nf = sF
		ng = oK
		nh = lX
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(fy)+16)) = lX
	afO = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(fy)+20)) = afO
	Dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Dy
	afP = m.Env.PyDict_SetItem(m, bz, fy, bN)
	a = m.M
	if afP != Dy {
		ne = bN
		nf = fy
		ng = oK
		nh = 0
		goto y
	}
	Dz = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < Dz {
		goto er
	}
	DA = Dz + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = DA
	if DA != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
er:
	DB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	sH = *(*int32)(unsafe.Add(a, uint32(b)+200))
	afQ = *(*int32)(unsafe.Add(a, uint32(sH)+8))
	if DB < afQ {
		lW = bN
		sE = DB
		Dp = sH
		goto kl
	}
	goto ks
kr:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = i
	DK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < DK {
		oM = i
		goto kx
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = DK + 1
	afR = *(*int32)(unsafe.Add(a, uint32(b)+200))
	oM = afR
kx:
	DL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = DL
	afS = *(*int32)(unsafe.Add(a, uint32(oM)+8))
	if afS < 1 {
		l6 = DL
		oP = oM
		goto es
	}
	DM = 0
	lZ = DM
	sI = DM
	DN = oM
ky:
	afT = *(*int32)(unsafe.Add(a, uint32(DN)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(afT+sI<<2)))
	DO = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < DO {
		DP = sI
		goto kz
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = DO + 1
	afU = *(*int32)(unsafe.Add(a, uint32(b)+196))
	DP = afU
kz:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = DP + 1
	if lZ == 0 {
		goto bB
	}
	DQ = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if 1073741823 < DQ {
		goto bB
	}
	DR = DQ + -1
	*(*int32)(unsafe.Add(a, uint32(lZ))) = DR
	if DR != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, lZ)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bu
	DS = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < DS {
		DT = bu
		goto kA
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = DS + 1
	afV = *(*int32)(unsafe.Add(a, uint32(b)+204))
	DT = afV
kA:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = DT
	DU = m.G1
	afW = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = afW
	afX = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[37])))
	DV = 0
	dA = m.Env.PyObject_VectorcallMethod(m, afX, b+160, int32(-2147483646), DV)
	a = m.M
	oN = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if oN == DV {
		goto bC
	}
	DW = *(*int32)(unsafe.Add(a, uint32(oN)))
	if 1073741823 < DW {
		goto bC
	}
	DX = DW + -1
	*(*int32)(unsafe.Add(a, uint32(oN))) = DX
	if DX != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, oN)
	a = m.M
bC:
	sJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = sJ
	DY = 363
	if dA == sJ {
		Us = DY
		goto dw
	}
	afY = m.G26
	if dA == afY {
		goto et
	}
	afZ = m.G14
	if dA == afZ {
		goto et
	}
	af0 = m.G5
	if dA != af0 {
		goto kB
	}
et:
	af1 = m.G26
	D0 = base.B2i32(dA == af1)
kC:
	D1 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < D1 {
		goto eu
	}
	D2 = D1 + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = D2
	if D2 != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
eu:
	if D0 == 0 {
		goto O
	}
	D3 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	af2 = m.G9
	af3 = m.G1
	D4 = *(*int32)(unsafe.Add(a, uint32(af3)+uint32(_consts[34])))
	if D3 == af2 {
		goto kD
	}
	af4 = m.G10
	if D3 != af4 {
		goto kE
	}
kD:
	af5 = Fn5809(m, bu, D4)
	a = m.M
	l5 = af5
kF:
	oO = 361
	if l5 == 0 {
		Us = oO
		goto dw
	}
	D5 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	af7 = m.G9
	af8 = m.G1
	D6 = *(*int32)(unsafe.Add(a, uint32(af8)+uint32(_consts[35])))
	if D5 == af7 {
		goto kG
	}
	af9 = m.G10
	if D5 != af9 {
		goto kH
	}
kG:
	aga = Fn5809(m, bu, D6)
	a = m.M
	sK = aga
kI:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = sK
	if sK != 0 {
		goto kJ
	}
	nb = l5
	nc = oO
	nd = 0
	goto z
es:
	Ea = *(*int32)(unsafe.Add(a, uint32(oP)))
	if 1073741823 < Ea {
		goto ev
	}
	Eb = Ea + -1
	*(*int32)(unsafe.Add(a, uint32(oP))) = Eb
	if Eb != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, oP)
	a = m.M
ev:
	Ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Ec
	if l6 == Ec {
		goto bD
	}
	Ed = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < Ed {
		goto bD
	}
	Ee = Ed + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = Ee
	if Ee != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
bD:
	if bh == 0 {
		goto bE
	}
	Ef = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Ef {
		goto bE
	}
	Eg = Ef + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = Eg
	if Eg != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bE:
	Eh = 0
	oQ = Fn5825(m, bz, fz)
	a = m.M
	if oQ != 0 {
		goto kK
	}
	xo = 367
	xp = bb
	xq = aZ
	xr = a0
	xs = a1
	xt = a2
	xu = a3
	xv = Eh
	xw = fz
	xx = bz
	goto a9
kL:
	l6 = bu
	oP = sM
	goto es
kB:
	DZ = m.Env.PyObject_IsTrue(m, dA)
	a = m.M
	if 0 <= DZ {
		D0 = DZ
		goto kC
	}
	nb = dA
	nc = DY
	nd = 0
	goto z
O:
	D9 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	sM = *(*int32)(unsafe.Add(a, uint32(b)+200))
	age = *(*int32)(unsafe.Add(a, uint32(sM)+8))
	if D9 < age {
		lZ = bu
		sI = D9
		DN = sM
		goto ky
	}
	goto kL
kE:
	af6 = m.Env.PyObject_GetItem(m, bu, D4)
	a = m.M
	l5 = af6
	goto kF
kH:
	agb = m.Env.PyObject_GetItem(m, bu, D6)
	a = m.M
	sK = agb
	goto kI
kJ:
	fA = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if fA == 0 {
		nb = l5
		nc = oO
		nd = 0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(fA)+16)) = l5
	agc = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(fA)+20)) = agc
	sL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = sL
	agd = m.Env.PyDict_SetItem(m, fz, fA, bu)
	a = m.M
	if agd != sL {
		nb = sL
		nc = oO
		nd = fA
		goto z
	}
	D7 = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < D7 {
		goto O
	}
	D8 = D7 + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = D8
	if D8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
	goto O
kK:
	Ei = *(*int32)(unsafe.Add(a, uint32(oQ)))
	if 1073741823 < Ei {
		goto ew
	}
	Ej = Ei + -1
	*(*int32)(unsafe.Add(a, uint32(oQ))) = Ej
	if Ej != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, oQ)
	a = m.M
ew:
	agf = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(agf)+uint32(_consts[38])))
	if iS == 0 {
		goto kM
	}
	agg = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(agg)+uint32(_consts[39])))
	if sN == 4 {
		goto kN
	}
	switch sN + -128 {
	case 0:
		goto kO
	case 1:
		goto kP
	case 2:
		goto kQ
	default:
	}
	switch sN + -1 {
	case 0:
		goto kR
	default:
	case 2:
		goto kS
	}
kP:
	sP = m.G1
	agq = m.G0
	l7 = agq - 16
	m.G0 = l7
	El = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[40])))
	if El != 0 {
		En = El
		goto kT
	}
	Em = 0
	agr = Fn5804(m, sP+951748)
	a = m.M
	if agr < Em {
		Eo = Em
		goto kU
	}
	ags = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[40])))
	En = ags
kT:
	*(*int32)(unsafe.Add(a, uint32(l7)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(l7)+8)) = 0
	agt = Fn5695(m, En, l7+12, -2147483647)
	a = m.M
	Eo = agt
kU:
	m.G0 = l7 + 16
	cX = Eo
u:
	if cX == 0 {
		Ur = Eh
		goto dx
	}
	Et = m.Env.PySequence_List(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Et
	if Et != 0 {
		goto kV
	}
	Uh = cX
	Ui = 368
	Uj = bb
	Uk = aZ
	Ul = a0
	Um = a1
	Un = a2
	Uo = a3
	Up = fz
	Uq = bz
	goto dy
kM:
	sQ = m.G1
	agu = m.G0
	l8 = agu - 16
	m.G0 = l8
	Ep = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[40])))
	if Ep != 0 {
		Er = Ep
		goto kW
	}
	Eq = 0
	agv = Fn5804(m, sQ+951748)
	a = m.M
	if agv < Eq {
		Es = Eq
		goto kX
	}
	agw = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[40])))
	Er = agw
kW:
	*(*int32)(unsafe.Add(a, uint32(l8)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(l8)+8)) = 0
	agx = Fn5695(m, Er, l8+12, -2147483647)
	a = m.M
	Es = agx
kX:
	m.G0 = l8 + 16
	cX = Es
	goto u
kR:
	agn = m.G1
	ago = *(*int32)(unsafe.Add(a, uint32(agn)+uint32(_consts[41])))
	agp = m.T0[iS].(func(*base.Module, int32, int32) int32)(m, bz, ago)
	a = m.M
	cX = agp
	goto u
kS:
	agk = m.G1
	agl = *(*int32)(unsafe.Add(a, uint32(agk)+uint32(_consts[41])))
	agm = m.T0[iS].(func(*base.Module, int32, int32, int32) int32)(m, bz, agl, 0)
	a = m.M
	cX = agm
	goto u
kQ:
	sO = 0
	agj = m.T0[iS].(func(*base.Module, int32, int32, int32, int32) int32)(m, bz, sO, sO, sO)
	a = m.M
	cX = agj
	goto u
kO:
	Ek = 0
	agi = m.T0[iS].(func(*base.Module, int32, int32, int32) int32)(m, bz, Ek, Ek)
	a = m.M
	cX = agi
	goto u
kN:
	agh = m.T0[iS].(func(*base.Module, int32, int32) int32)(m, bz, 0)
	a = m.M
	cX = agh
	goto u
kV:
	Eu = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < Eu {
		goto ex
	}
	Ev = Eu + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = Ev
	if Ev != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ex:
	agy = m.G1
	Ew = 0
	agz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	agA = *(*int32)(unsafe.Add(a, uint32(agy)+uint32(_consts[42])))
	agB = *(*int32)(unsafe.Add(a, uint32(b)+200))
	agC = m.Env.PyObject_SetItem(m, agz, agA, agB)
	a = m.M
	if agC < Ew {
		Ur = Ew
		goto dx
	}
	sR = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Ex = *(*int32)(unsafe.Add(a, uint32(sR)))
	if 1073741823 < Ex {
		goto ey
	}
	Ey = Ex + -1
	*(*int32)(unsafe.Add(a, uint32(sR))) = Ey
	if Ey != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, sR)
	a = m.M
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	F = fz
	G = bz
	goto kb
ez:
	aiy = m.G1
	Hu = *(*int32)(unsafe.Add(a, uint32(aiy)+uint32(_consts[43])))
	aiz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Hv = *(*int32)(unsafe.Add(a, uint32(aiz)+72))
	if Hv == 0 {
		goto kY
	}
	aiA = m.T0[Hv].(func(*base.Module, int32, int32) int32)(m, l0, Hu)
	a = m.M
	iX = aiA
kZ:
	if iX != 0 {
		goto k0
	}
	f1 = 395
	f2 = E
	f3 = N
	f4 = O
	f5 = P
	f6 = Q
	f7 = R
	f8 = bP
	goto g
eA:
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Ft = *(*int32)(unsafe.Add(a, uint32(s1)))
	if 1073741823 < Ft {
		goto eB
	}
	Fu = Ft + -1
	*(*int32)(unsafe.Add(a, uint32(s1))) = Fu
	if Fu != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, s1)
	a = m.M
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	dj = a0
	bA = a1
	bB = a2
	bC = a3
P:
	if s0 != 0 {
		goto k1
	}
	ahk = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	ahl = m.G11
	Fv = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	oU = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ahk != ahl {
		goto k2
	}
	if Fv <= oU {
		goto Q
	}
	ahm = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	s2 = *(*int32)(unsafe.Add(a, uint32(ahm+oU<<2)))
	Fw = *(*int32)(unsafe.Add(a, uint32(s2)))
	if Fw < 1073741824 {
		Fy = Fw
		s4 = s2
		goto eC
	}
	oV = s2
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = oV
	ahn = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ahn + 1
	bi = oV
k3:
	if dj == 0 {
		goto bF
	}
	FD = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < FD {
		goto bF
	}
	FE = FD + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = FE
	if FE != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
bF:
	FF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = FF
	FG = m.G1
	ahv = *(*int32)(unsafe.Add(a, uint32(FG)+uint32(_consts[9])))
	s6 = *(*int32)(unsafe.Add(a, uint32(FG)+uint32(_consts[44])))
	ahw = *(*int32)(unsafe.Add(a, uint32(s6)+12))
	mb = m.Env.X_PyDict_GetItem_KnownHash(m, ahv, s6, ahw)
	a = m.M
	if mb == FF {
		goto k4
	}
	FH = *(*int32)(unsafe.Add(a, uint32(mb)))
	if 1073741823 < FH {
		goto k5
	}
	*(*int32)(unsafe.Add(a, uint32(mb))) = FH + 1
k5:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mb
	oW = mb
k6:
	ahA = m.G1
	FK = *(*int32)(unsafe.Add(a, uint32(ahA)+uint32(_consts[45])))
	ahB = *(*int32)(unsafe.Add(a, uint32(oW)+4))
	FL = *(*int32)(unsafe.Add(a, uint32(ahB)+72))
	if FL == 0 {
		goto k7
	}
	ahC = m.T0[FL].(func(*base.Module, int32, int32) int32)(m, oW, FK)
	a = m.M
	hA = ahC
k8:
	FM = 381
	if hA == 0 {
		h1 = FM
		h2 = bP
		goto l
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	FN = *(*int32)(unsafe.Add(a, uint32(s8)))
	if 1073741823 < FN {
		goto eE
	}
	FO = FN + -1
	*(*int32)(unsafe.Add(a, uint32(s8))) = FO
	if FO != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, s8)
	a = m.M
eE:
	FP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = FP
	FQ = m.Env.PyObject_IsInstance(m, bi, hA)
	a = m.M
	if FQ != -1 {
		goto k9
	}
	js = FM
	jt = j
	ju = G
	jv = F
	jw = E
	jx = bv
	jy = bi
	jz = bA
	jA = bB
	jB = bC
	jC = V
	jD = Y
	jE = X
	jF = J
	jG = L
	jH = K
	jI = n
	jJ = k
	jK = o
	jL = r
	jM = s
	jN = t
	jO = u
	jP = v
	jQ = w
	jR = x
	jS = y
	jT = z
	jU = A
	jV = B
	jW = p
	jX = hA
	jY = bm
	jZ = FP
	goto r
la:
	Uf = 377
	Ug = Fb
	goto dA
em:
	ag4 = m.G1
	Fc = *(*int32)(unsafe.Add(a, uint32(ag4)+uint32(_consts[46])))
	ag5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fd = *(*int32)(unsafe.Add(a, uint32(ag5)+72))
	if Fd == 0 {
		goto lb
	}
	ag6 = m.T0[Fd].(func(*base.Module, int32, int32) int32)(m, l0, Fc)
	a = m.M
	eB = ag6
lc:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eB
	Fe = 378
	if eB == 0 {
		f1 = Fe
		f2 = E
		f3 = aZ
		f4 = a0
		f5 = a1
		f6 = a2
		f7 = a3
		f8 = bP
		goto g
	}
	ag8 = m.G26
	if eB == ag8 {
		goto eF
	}
	ag9 = m.G14
	if eB == ag9 {
		goto eF
	}
	aha = m.G5
	if eB != aha {
		goto ld
	}
eF:
	ahb = m.G26
	oS = eB
	Fh = base.B2i32(eB != ahb)
le:
	Fi = *(*int32)(unsafe.Add(a, uint32(oS)))
	if 1073741823 < Fi {
		goto eG
	}
	Fj = Fi + -1
	*(*int32)(unsafe.Add(a, uint32(oS))) = Fj
	if Fj != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, oS)
	a = m.M
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if Fh != 0 {
		N = aZ
		O = a0
		P = a1
		Q = a2
		R = a3
		goto ez
	}
	bv = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bv
	if bv != 0 {
		goto lf
	}
	f1 = 379
	f2 = E
	f3 = aZ
	f4 = a0
	f5 = a1
	f6 = a2
	f7 = a3
	f8 = bP
	goto g
kf:
	EK = m.Env.PyErr_Occurred(m)
	a = m.M
	if EK == 0 {
		goto lg
	}
	agK = m.G20
	agL = *(*int32)(unsafe.Add(a, uint32(agK)))
	agM = m.Env.PyErr_GivenExceptionMatches(m, EK, agL)
	a = m.M
	if agM == 0 {
		goto dz
	}
	m.Env.PyErr_Clear(m)
	a = m.M
lg:
	EL = Fn5700(m, sV)
	a = m.M
	if EL == 0 {
		goto dz
	}
	dB = EL
	goto en
ek:
	f1 = 369
	f2 = bb
	f3 = aZ
	f4 = a0
	f5 = a1
	f6 = a2
	f7 = a3
	f8 = EJ
	goto g
kc:
	EB = m.Env.PyErr_Occurred(m)
	a = m.M
	if EB == 0 {
		goto eH
	}
	agF = m.G20
	agG = *(*int32)(unsafe.Add(a, uint32(agF)))
	agH = m.Env.PyErr_GivenExceptionMatches(m, EB, agG)
	a = m.M
	if agH != 0 {
		goto lh
	}
	EC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = EC
	f1 = 369
	f2 = bb
	f3 = aZ
	f4 = a0
	f5 = a1
	f6 = a2
	f7 = a3
	f8 = EC
	goto g
eH:
	sT = Fn5700(m, sS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = sT
	if sT == 0 {
		EJ = Dl
		goto ek
	}
	ED = sT
	goto ke
lh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto eH
kg:
	agQ = m.Env.PyObject_GetAttr(m, l0, EM)
	a = m.M
	sW = agQ
	goto kh
ki:
	agR = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	agS = m.G32
	if agR == agS {
		goto li
	}
	hy = 0
	ES = fx
	iT = dB
	ET = -2147483648
lj:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hy
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l2
	agT = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = agT
	agU = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(agU)+uint32(_consts[47])))
	if hz == 0 {
		E4 = hy
		E5 = iT
		goto lk
	}
	EU = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < EU {
		goto ll
	}
	*(*int32)(unsafe.Add(a, uint32(hz))) = EU + 1
ll:
	agV = m.Env.PyObject_Vectorcall(m, iT, ES, ET, hz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = agV
	if hy == 0 {
		goto bG
	}
	EV = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < EV {
		goto bG
	}
	EW = EV + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = EW
	if EW != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
bG:
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	EX = *(*int32)(unsafe.Add(a, uint32(sZ)))
	if 1073741823 < EX {
		goto eI
	}
	EY = EX + -1
	*(*int32)(unsafe.Add(a, uint32(sZ))) = EY
	if EY != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, sZ)
	a = m.M
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	EZ = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < EZ {
		goto eJ
	}
	E0 = EZ + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = E0
	if E0 != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
eJ:
	E1 = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < E1 {
		goto eK
	}
	E2 = E1 + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = E2
	if E2 != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
eK:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if eA != 0 {
		goto lm
	}
	E3 = 0
	E4 = E3
	E5 = E3
lk:
	oR = 0
	b6 = g
	b7 = E4
	b8 = oR
	b9 = 370
	ca = c
	cb = l
	cc = bb
	cd = aZ
	ce = a0
	cf = a1
	cg = a2
	ch = a3
	ci = K
	cj = n
	ck = k
	cl = r
	cm = s
	cn = t
	co = u
	cp = v
	cq = w
	cr = x
	cs = y
	ct = z
	cu = A
	cv = B
	cw = p
	cx = o
	cy = h
	cz = E5
	cA = oR
	cB = oR
	cC = oR
	cD = L
	cE = J
	cF = X
	cG = Y
	cH = V
	cI = F
	cJ = G
	cK = j
	cL = I
	cM = H
	cN = i
	goto b
li:
	sX = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	sY = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	EO = *(*int32)(unsafe.Add(a, uint32(sY)))
	if 1073741823 < EO {
		goto ln
	}
	*(*int32)(unsafe.Add(a, uint32(sY))) = EO + 1
ln:
	EP = *(*int32)(unsafe.Add(a, uint32(sX)))
	if 1073741823 < EP {
		goto lo
	}
	*(*int32)(unsafe.Add(a, uint32(sX))) = EP + 1
lo:
	EQ = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < EQ {
		goto eL
	}
	ER = EQ + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = ER
	if ER != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
eL:
	hy = sY
	ES = b + 160
	iT = sX
	ET = 1
	goto lj
lm:
	if bb == 0 {
		goto bH
	}
	E6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < E6 {
		goto bH
	}
	E7 = E6 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = E7
	if E7 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	agW = m.G26
	if eA == agW {
		goto eM
	}
	agX = m.G14
	if eA == agX {
		goto eM
	}
	agY = m.G5
	if eA != agY {
		goto lp
	}
eM:
	agZ = m.G26
	Fa = base.B2i32(eA == agZ)
lq:
	if Fa == 0 {
		goto lr
	}
	ag0 = m.G1
	Fb = 0
	ag1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag2 = *(*int32)(unsafe.Add(a, uint32(ag0)+uint32(_consts[48])))
	ag3 = m.Env.PyObject_SetItem(m, ag1, ag2, eA)
	a = m.M
	if ag3 < Fb {
		goto la
	}
lr:
	E = eA
	goto em
lp:
	E8 = 0
	E9 = m.Env.PyObject_IsTrue(m, eA)
	a = m.M
	if E8 <= E9 {
		Fa = E9
		goto lq
	}
	Uf = 376
	Ug = E8
	goto dA
lb:
	ag7 = m.Env.PyObject_GetAttr(m, l0, Fc)
	a = m.M
	eB = ag7
	goto lc
ld:
	Ff = 0
	Fg = m.Env.PyObject_IsTrue(m, eB)
	a = m.M
	if !(Ff <= Fg) {
		f9 = Fe
		ga = j
		gb = G
		gc = F
		gd = E
		ge = aZ
		gf = a0
		gg = a1
		gh = a2
		gi = a3
		gj = V
		gk = Y
		gl = X
		gm = J
		gn = L
		gp = K
		gq = n
		gr = k
		gs = o
		gt = r
		gu = s
		gv = t
		gw = u
		gx = v
		gy = w
		gz = x
		gA = y
		gB = z
		gC = A
		gD = B
		gE = p
		gF = Ff
		goto f
	}
	ahc = *(*int32)(unsafe.Add(a, uint32(b)+200))
	oS = ahc
	Fh = base.B2i32(Fg == 0)
	goto le
lf:
	if aZ == 0 {
		goto bI
	}
	Fk = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Fk {
		goto bI
	}
	Fl = Fk + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Fl
	if Fl != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bI:
	Fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Fm
	ahd = m.G1
	Fn = *(*int32)(unsafe.Add(a, uint32(ahd)+uint32(_consts[46])))
	ahe = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fo = *(*int32)(unsafe.Add(a, uint32(ahe)+72))
	if Fo == Fm {
		goto ls
	}
	ahf = m.T0[Fo].(func(*base.Module, int32, int32) int32)(m, l0, Fn)
	a = m.M
	fB = ahf
lt:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fB
	if fB == 0 {
		goto dB
	}
	Fp = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	ahh = m.G11
	if Fp == ahh {
		goto lu
	}
	ahi = m.G13
	if Fp != ahi {
		goto lv
	}
lu:
	Fq = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < Fq {
		goto lw
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = Fq + 1
lw:
	Fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Fr
	s0 = Fr
	bm = fB
	goto eA
ls:
	ahg = m.Env.PyObject_GetAttr(m, l0, Fn)
	a = m.M
	fB = ahg
	goto lt
lv:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = -1
	oT = m.Env.PyObject_GetIter(m, fB)
	a = m.M
	if oT == 0 {
		goto dB
	}
	ahj = *(*int32)(unsafe.Add(a, uint32(oT)+4))
	Fs = *(*int32)(unsafe.Add(a, uint32(ahj)+112))
	if Fs != 0 {
		s0 = Fs
		bm = oT
		goto eA
	}
	xj = a0
	xk = a1
	xl = a2
	xm = a3
	xn = oT
	goto ba
Q:
	FA = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < FA {
		goto eN
	}
	FB = FA + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = FB
	if FB != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
eN:
	ahr = m.G1
	FC = 0
	ahs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aht = *(*int32)(unsafe.Add(a, uint32(ahr)+uint32(_consts[46])))
	ahu = m.Env.PyObject_SetItem(m, ahs, aht, bv)
	a = m.M
	if ahu < FC {
		goto lx
	}
	N = bv
	O = dj
	P = bA
	Q = bB
	R = bC
	goto ez
k1:
	s5 = m.T0[s0].(func(*base.Module, int32) int32)(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = s5
	if s5 != 0 {
		bi = s5
		goto k3
	}
	Fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fz == 0 {
		goto Q
	}
	aho = m.G15
	ahp = *(*int32)(unsafe.Add(a, uint32(aho)))
	ahq = Fn5719(m, Fz, ahp)
	a = m.M
	if ahq != 0 {
		goto ly
	}
	xj = dj
	xk = bA
	xl = bB
	xm = bC
	xn = bm
	goto ba
eC:
	*(*int32)(unsafe.Add(a, uint32(s4))) = Fy + 1
	oV = s4
	goto eD
k2:
	if Fv <= oU {
		goto Q
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(bm+16+oU<<2)))
	Fx = *(*int32)(unsafe.Add(a, uint32(s3)))
	if 1073741823 < Fx {
		oV = s3
		goto eD
	}
	Fy = Fx
	s4 = s3
	goto eC
ly:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
lx:
	ab = g
	ac = f
	ad = 394
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = G
	aq = F
	ar = E
	as = bv
	at = dj
	au = bA
	av = bB
	aw = bC
	ax = V
	ay = Y
	az = X
	aA = J
	aB = L
	aC = K
	aD = n
	aE = k
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = 0
	aT = h
	aU = FC
	goto a
k4:
	FI = m.Env.PyErr_Occurred(m)
	a = m.M
	if FI == 0 {
		goto eO
	}
	ahx = m.G20
	ahy = *(*int32)(unsafe.Add(a, uint32(ahx)))
	ahz = m.Env.PyErr_GivenExceptionMatches(m, FI, ahy)
	a = m.M
	if ahz != 0 {
		goto lz
	}
	FJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = FJ
	h1 = 381
	h2 = FJ
	goto l
eO:
	s7 = Fn5700(m, s6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = s7
	if s7 != 0 {
		oW = s7
		goto k6
	}
	h1 = 381
	h2 = bP
	goto l
lz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto eO
k7:
	ahD = m.Env.PyObject_GetAttr(m, oW, FK)
	a = m.M
	hA = ahD
	goto k8
k9:
	FR = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < FR {
		goto eP
	}
	FS = FR + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = FS
	if FS != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
eP:
	if FQ == 0 {
		dj = bi
		goto P
	}
	FT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = FT
	FU = m.G1
	ahE = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[9])))
	s9 = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[49])))
	ahF = *(*int32)(unsafe.Add(a, uint32(s9)+12))
	oX = m.Env.X_PyDict_GetItem_KnownHash(m, ahE, s9, ahF)
	a = m.M
	if oX == FT {
		goto lA
	}
	FV = *(*int32)(unsafe.Add(a, uint32(oX)))
	if 1073741823 < FV {
		goto lB
	}
	*(*int32)(unsafe.Add(a, uint32(oX))) = FV + 1
lB:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oX
lC:
	FZ = m.G1
	ahJ = *(*int32)(unsafe.Add(a, uint32(FZ)+uint32(_consts[9])))
	ta = *(*int32)(unsafe.Add(a, uint32(FZ)+uint32(_consts[50])))
	ahK = *(*int32)(unsafe.Add(a, uint32(ta)+12))
	mc = m.Env.X_PyDict_GetItem_KnownHash(m, ahJ, ta, ahK)
	a = m.M
	if mc == 0 {
		goto lD
	}
	F0 = *(*int32)(unsafe.Add(a, uint32(mc)))
	if 1073741823 < F0 {
		dk = mc
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(mc))) = F0 + 1
	dk = mc
eQ:
	F3 = m.G1
	ahO = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[9])))
	tb = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[44])))
	ahP = *(*int32)(unsafe.Add(a, uint32(tb)+12))
	md = m.Env.X_PyDict_GetItem_KnownHash(m, ahO, tb, ahP)
	a = m.M
	if md == 0 {
		goto lE
	}
	F4 = *(*int32)(unsafe.Add(a, uint32(md)))
	if 1073741823 < F4 {
		eC = md
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(md))) = F4 + 1
	eC = md
eR:
	ahT = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(ahT)+uint32(_consts[51])))
	ahU = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	F8 = *(*int32)(unsafe.Add(a, uint32(ahU)+72))
	if F8 == 0 {
		goto lF
	}
	ahV = m.T0[F8].(func(*base.Module, int32, int32) int32)(m, eC, F7)
	a = m.M
	iU = ahV
lG:
	F9 = 387
	if iU != 0 {
		goto lH
	}
	TY = F9
	TZ = bv
	T1 = bi
	T2 = bA
	T3 = bB
	T4 = bC
	T5 = V
	T6 = Y
	T7 = X
	T8 = J
	T9 = L
	Ua = 0
	Ub = bm
	Uc = dk
	Ud = eC
	goto dE
lA:
	FW = m.Env.PyErr_Occurred(m)
	a = m.M
	if FW == 0 {
		goto eS
	}
	ahG = m.G20
	ahH = *(*int32)(unsafe.Add(a, uint32(ahG)))
	ahI = m.Env.PyErr_GivenExceptionMatches(m, FW, ahH)
	a = m.M
	if ahI != 0 {
		goto lI
	}
	FX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = FX
	h1 = 386
	h2 = FX
	goto l
eS:
	FY = Fn5700(m, s9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = FY
	if FY != 0 {
		goto lC
	}
	h1 = 386
	h2 = 0
	goto l
lI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto eS
lD:
	F1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if F1 == 0 {
		goto lJ
	}
	ahL = m.G20
	ahM = *(*int32)(unsafe.Add(a, uint32(ahL)))
	ahN = m.Env.PyErr_GivenExceptionMatches(m, F1, ahM)
	a = m.M
	if ahN == 0 {
		goto dC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
lJ:
	F2 = Fn5700(m, ta)
	a = m.M
	if F2 == 0 {
		goto dC
	}
	dk = F2
	goto eQ
lE:
	F5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if F5 == 0 {
		goto lK
	}
	ahQ = m.G20
	ahR = *(*int32)(unsafe.Add(a, uint32(ahQ)))
	ahS = m.Env.PyErr_GivenExceptionMatches(m, F5, ahR)
	a = m.M
	if ahS == 0 {
		goto dD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
lK:
	F6 = Fn5700(m, tb)
	a = m.M
	if F6 == 0 {
		goto dD
	}
	eC = F6
	goto eR
lF:
	ahW = m.Env.PyObject_GetAttr(m, eC, F7)
	a = m.M
	iU = ahW
	goto lG
lH:
	Ga = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < Ga {
		goto eT
	}
	Gb = Ga + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = Gb
	if Gb != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
eT:
	ahX = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	ahY = m.G32
	if ahX == ahY {
		goto lL
	}
	Gg = -2147483646
	Gh = cT
	me = dk
	iV = 0
lM:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iU
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = iV
	iW = Fn5695(m, me, Gh, Gg)
	a = m.M
	if iV == 0 {
		goto bJ
	}
	Gi = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < Gi {
		goto bJ
	}
	Gj = Gi + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = Gj
	if Gj != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
bJ:
	Gk = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < Gk {
		goto eU
	}
	Gl = Gk + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = Gl
	if Gl != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
eU:
	Gm = *(*int32)(unsafe.Add(a, uint32(me)))
	if 1073741823 < Gm {
		goto eV
	}
	Gn = Gm + -1
	*(*int32)(unsafe.Add(a, uint32(me))) = Gn
	if Gn != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, me)
	a = m.M
eV:
	if iW != 0 {
		goto lN
	}
	h1 = F9
	h2 = 0
	goto l
lL:
	tc = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	td = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	Gc = *(*int32)(unsafe.Add(a, uint32(td)))
	if 1073741823 < Gc {
		goto lO
	}
	*(*int32)(unsafe.Add(a, uint32(td))) = Gc + 1
lO:
	Gd = *(*int32)(unsafe.Add(a, uint32(tc)))
	if 1073741823 < Gd {
		goto lP
	}
	*(*int32)(unsafe.Add(a, uint32(tc))) = Gd + 1
lP:
	Ge = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < Ge {
		goto eW
	}
	Gf = Ge + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = Gf
	if Gf != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
eW:
	Gg = 3
	Gh = b + 160
	me = tc
	iV = td
	goto lM
lN:
	te = *(*int32)(unsafe.Add(a, uint32(b)+204))
	ahZ = *(*int32)(unsafe.Add(a, uint32(te)+4))
	ah0 = m.G32
	if ahZ != ah0 {
		oY = -2147483648
		oZ = fx
		goto bK
	}
	tf = *(*int32)(unsafe.Add(a, uint32(te)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = tf
	tg = *(*int32)(unsafe.Add(a, uint32(te)+8))
	Go = *(*int32)(unsafe.Add(a, uint32(tf)))
	if 1073741823 < Go {
		goto lQ
	}
	*(*int32)(unsafe.Add(a, uint32(tf))) = Go + 1
lQ:
	Gp = *(*int32)(unsafe.Add(a, uint32(tg)))
	if 1073741823 < Gp {
		goto lR
	}
	*(*int32)(unsafe.Add(a, uint32(tg))) = Gp + 1
lR:
	th = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = tg
	ti = 1
	tj = b + 160
	Gq = *(*int32)(unsafe.Add(a, uint32(th)))
	if 1073741823 < Gq {
		oY = ti
		oZ = tj
		goto bK
	}
	Gr = Gq + -1
	*(*int32)(unsafe.Add(a, uint32(th))) = Gr
	if Gr != 0 {
		oY = ti
		oZ = tj
		goto bK
	}
	m.Env.X_Py_Dealloc(m, th)
	a = m.M
	oY = ti
	oZ = tj
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iW
	ah1 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ah1
	ah2 = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(ah2)+uint32(_consts[52])))
	if hB == 0 {
		GC = iW
		goto lS
	}
	Gs = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < Gs {
		goto lT
	}
	*(*int32)(unsafe.Add(a, uint32(hB))) = Gs + 1
lT:
	ah3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	bw = m.Env.PyObject_Vectorcall(m, ah3, oZ, oY, hB)
	a = m.M
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if o0 == 0 {
		goto bL
	}
	Gt = *(*int32)(unsafe.Add(a, uint32(o0)))
	if 1073741823 < Gt {
		goto bL
	}
	Gu = Gt + -1
	*(*int32)(unsafe.Add(a, uint32(o0))) = Gu
	if Gu != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, o0)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	Gv = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < Gv {
		goto eX
	}
	Gw = Gv + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = Gw
	if Gw != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
eX:
	Gx = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < Gx {
		goto eY
	}
	Gy = Gx + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = Gy
	if Gy != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
eY:
	tk = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Gz = *(*int32)(unsafe.Add(a, uint32(tk)))
	if 1073741823 < Gz {
		goto eZ
	}
	GA = Gz + -1
	*(*int32)(unsafe.Add(a, uint32(tk))) = GA
	if GA != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, tk)
	a = m.M
eZ:
	GB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = GB
	if bw != 0 {
		goto lU
	}
	GC = GB
lS:
	o1 = 0
	b6 = g
	b7 = GC
	b8 = o1
	b9 = 386
	ca = c
	cb = l
	cc = E
	cd = bv
	ce = bi
	cf = bA
	cg = bB
	ch = bC
	ci = K
	cj = n
	ck = k
	cl = r
	cm = s
	cn = t
	co = u
	cp = v
	cq = w
	cr = x
	cs = y
	ct = z
	cu = A
	cv = B
	cw = p
	cx = o
	cy = h
	cz = bm
	cA = o1
	cB = o1
	cC = o1
	cD = L
	cE = J
	cF = X
	cG = Y
	cH = V
	cI = F
	cJ = G
	cK = j
	cL = I
	cM = H
	cN = i
	goto b
lU:
	GD = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ah4 = m.G13
	if GD == ah4 {
		goto lV
	}
	ah5 = m.G11
	if GD != ah5 {
		goto lW
	}
	GE = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if GE != 3 {
		mf = GE
		goto e0
	}
	GF = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	tl = *(*int32)(unsafe.Add(a, uint32(GF)))
	GG = *(*int32)(unsafe.Add(a, uint32(tl)))
	if 1073741823 < GG {
		tm = GF
		goto lX
	}
	*(*int32)(unsafe.Add(a, uint32(tl))) = GG + 1
	ah6 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	tm = ah6
lX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = tl
	o2 = *(*int32)(unsafe.Add(a, uint32(tm)+4))
	GH = *(*int32)(unsafe.Add(a, uint32(o2)))
	if 1073741823 < GH {
		GI = tm
		goto lY
	}
	*(*int32)(unsafe.Add(a, uint32(o2))) = GH + 1
	ah7 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	GI = ah7
lY:
	tn = *(*int32)(unsafe.Add(a, uint32(GI)+8))
	GJ = *(*int32)(unsafe.Add(a, uint32(tn)))
	if GJ <= 1073741823 {
		tr = tn
		GR = o2
		GS = GJ
		goto e1
	}
	mg = tn
	mh = o2
e2:
	GT = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < GT {
		dC = mg
		dD = mh
		goto bM
	}
	GU = GT + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = GU
	if GU != 0 {
		dC = mg
		dD = mh
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	dC = mg
	dD = mh
bM:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bA == 0 {
		goto bN
	}
	G8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < G8 {
		goto bN
	}
	Ha = G8 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = Ha
	if Ha != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bN:
	Hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Hb
	if bB == Hb {
		goto bO
	}
	Hc = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < Hc {
		goto bO
	}
	Hd = Hc + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = Hd
	if Hd != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bO:
	if bC == 0 {
		goto bP
	}
	He = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < He {
		goto bP
	}
	Hf = He + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = Hf
	if Hf != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bP:
	Hg = 393
	Hh = 0
	eD = m.Env.PyDict_New(m)
	a = m.M
	if eD != 0 {
		goto lZ
	}
	js = Hg
	jt = j
	ju = G
	jv = F
	jw = E
	jx = bv
	jy = bi
	jz = fC
	jA = dD
	jB = dC
	jC = V
	jD = Y
	jE = X
	jF = J
	jG = L
	jH = K
	jI = n
	jJ = k
	jK = o
	jL = r
	jM = s
	jN = t
	jO = u
	jP = v
	jQ = w
	jR = x
	jS = y
	jT = z
	jU = A
	jV = B
	jW = p
	jX = 0
	jY = bm
	jZ = Hh
	goto r
lW:
	GV = m.Env.PyObject_GetIter(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = GV
	ts = 383
	if GV != 0 {
		goto l0
	}
	qz = ts
	qA = 0
	goto H
e1:
	*(*int32)(unsafe.Add(a, uint32(tr))) = GS + 1
	mg = tr
	mh = GR
	goto e2
l1:
	tp = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = tp
	GO = *(*int32)(unsafe.Add(a, uint32(tp)))
	if 1073741823 < GO {
		goto l2
	}
	*(*int32)(unsafe.Add(a, uint32(tp))) = GO + 1
l2:
	o3 = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	GP = *(*int32)(unsafe.Add(a, uint32(o3)))
	if 1073741823 < GP {
		goto l3
	}
	*(*int32)(unsafe.Add(a, uint32(o3))) = GP + 1
l3:
	tq = *(*int32)(unsafe.Add(a, uint32(bw)+24))
	GQ = *(*int32)(unsafe.Add(a, uint32(tq)))
	if 1073741824 <= GQ {
		mg = tq
		mh = o3
		goto e2
	}
	tr = tq
	GR = o3
	GS = GQ
	goto e1
e0:
	if mf < 4 {
		goto l4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	ah8 = m.G1
	ah9 = m.G34
	aia = *(*int32)(unsafe.Add(a, uint32(ah9)))
	aib = m.Env.PyErr_Format(m, aia, ah8+106052, b+64)
	a = m.M
	qz = 383
	qA = 0
	goto H
lV:
	GK = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if GK == 3 {
		goto l1
	}
	mf = GK
	goto e0
l4:
	to = 0
	GL = 383
	if mf < to {
		qz = GL
		qA = to
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mf
	GM = m.G1
	if mf == 1 {
		goto l5
	}
	GN = 29034
l6:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = GM + GN
	aic = m.G34
	aid = *(*int32)(unsafe.Add(a, uint32(aic)))
	aie = m.Env.PyErr_Format(m, aid, GM+55203, b+80)
	a = m.M
	qz = GL
	qA = to
	goto H
l5:
	GN = 106588
	goto l6
l0:
	GW = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < GW {
		goto e3
	}
	GX = GW + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = GX
	if GX != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
e3:
	GY = *(*int32)(unsafe.Add(a, uint32(b)+200))
	aif = *(*int32)(unsafe.Add(a, uint32(GY)+4))
	o4 = *(*int32)(unsafe.Add(a, uint32(aif)+112))
	GZ = m.T0[o4].(func(*base.Module, int32) int32)(m, GY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = GZ
	aig = m.G1
	if GZ == 0 {
		G2 = 0
		xc = G2
		qy = G2
		xd = aig + 29034
		goto bc
	}
	aih = m.G1
	aii = *(*int32)(unsafe.Add(a, uint32(b)+200))
	o5 = m.T0[o4].(func(*base.Module, int32) int32)(m, aii)
	a = m.M
	if o5 == 0 {
		xc = 1
		qy = 0
		xd = aih + 106588
		goto bc
	}
	aij = m.G1
	aik = *(*int32)(unsafe.Add(a, uint32(b)+200))
	tt = m.T0[o4].(func(*base.Module, int32) int32)(m, aik)
	a = m.M
	if tt == 0 {
		xc = 2
		qy = o5
		xd = aij + 29034
		goto bc
	}
	G3 = 0
	ail = *(*int32)(unsafe.Add(a, uint32(b)+200))
	aim = m.T0[o4].(func(*base.Module, int32) int32)(m, ail)
	a = m.M
	ain = Fn5795(m, aim, 3)
	a = m.M
	if !(G3 <= ain) {
		j2 = b
		j3 = tt
		j4 = G3
		j5 = f
		j6 = 383
		j7 = q
		j8 = C
		j9 = D
		ka = d
		kb = e
		kc = c
		kd = l
		ke = g
		kf = E
		kg = bv
		kh = bi
		ki = bA
		kj = bB
		kk = bC
		kl = K
		km = n
		kn = k
		ko = r
		kp = s
		kq = t
		kr = u
		ks = v
		kt = w
		ku = x
		kv = y
		kw = z
		kx = A
		ky = B
		kz = p
		kA = o
		kB = h
		kC = bm
		kD = cS
		kE = o5
		kF = L
		kG = J
		kH = X
		kI = Y
		kJ = V
		kK = F
		kL = G
		kM = j
		kN = I
		kO = H
		kP = i
		goto p
	}
	tu = *(*int32)(unsafe.Add(a, uint32(b)+200))
	G6 = *(*int32)(unsafe.Add(a, uint32(tu)))
	if 1073741823 < G6 {
		goto e4
	}
	G7 = G6 + -1
	*(*int32)(unsafe.Add(a, uint32(tu))) = G7
	if G7 != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, tu)
	a = m.M
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	dC = tt
	dD = o5
	goto bM
lZ:
	aio = m.G1
	Hi = *(*int32)(unsafe.Add(a, uint32(aio)+uint32(_consts[53])))
	aip = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	Hj = *(*int32)(unsafe.Add(a, uint32(aip)+72))
	if Hj == 0 {
		goto l7
	}
	aiq = m.T0[Hj].(func(*base.Module, int32, int32) int32)(m, bi, Hi)
	a = m.M
	hC = aiq
l8:
	if hC != 0 {
		goto l9
	}
	js = Hg
	jt = j
	ju = G
	jv = F
	jw = E
	jx = bv
	jy = bi
	jz = fC
	jA = dD
	jB = dC
	jC = V
	jD = Y
	jE = X
	jF = J
	jG = L
	jH = K
	jI = n
	jJ = k
	jK = o
	jL = r
	jM = s
	jN = t
	jO = u
	jP = v
	jQ = w
	jR = x
	jS = y
	jT = z
	jU = A
	jV = B
	jW = p
	jX = eD
	jY = bm
	jZ = Hh
	goto r
l7:
	air = m.Env.PyObject_GetAttr(m, bi, Hi)
	a = m.M
	hC = air
	goto l8
l9:
	Hk = 0
	ais = m.Env.PyDict_SetItem(m, eD, hC, fC)
	a = m.M
	if !(Hk <= ais) {
		TS = hC
		TT = 393
		TU = Hk
		goto dG
	}
	Hl = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < Hl {
		goto e5
	}
	Hm = Hl + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = Hm
	if Hm != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
e5:
	ait = m.G1
	Hn = *(*int32)(unsafe.Add(a, uint32(ait)+uint32(_consts[35])))
	aiu = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	Ho = *(*int32)(unsafe.Add(a, uint32(aiu)+72))
	if Ho == 0 {
		goto ma
	}
	aiv = m.T0[Ho].(func(*base.Module, int32, int32) int32)(m, bi, Hn)
	a = m.M
	hD = aiv
mb:
	if hD != 0 {
		goto mc
	}
	gH = g
	gI = f
	gJ = 393
	gK = q
	gL = C
	gM = D
	gN = d
	gO = e
	gP = c
	gQ = l
	gR = i
	gS = H
	gT = I
	gU = j
	gV = G
	gW = F
	gX = E
	gY = bv
	gZ = bi
	g0 = fC
	g1 = dD
	g2 = dC
	g3 = V
	g4 = Y
	g5 = X
	g6 = J
	g7 = L
	g8 = K
	g9 = n
	ha = k
	hb = o
	hc = r
	hd = s
	he = t
	hf = u
	hg = v
	hh = w
	hi = x
	hj = y
	hk = z
	hl = A
	hm = B
	hn = p
	ho = eD
	hp = h
	hq = bm
	hr = 0
	goto j
ma:
	aiw = m.Env.PyObject_GetAttr(m, bi, Hn)
	a = m.M
	hD = aiw
	goto mb
mc:
	Hp = 0
	aix = m.Env.PyDict_SetItem(m, bv, hD, eD)
	a = m.M
	if !(Hp <= aix) {
		TS = hD
		TT = 393
		TU = Hp
		goto dG
	}
	Hq = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < Hq {
		goto e6
	}
	Hr = Hq + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = Hr
	if Hr != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
e6:
	Hs = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < Hs {
		dj = bi
		bA = fC
		bB = dD
		bC = dC
		goto P
	}
	Ht = Hs + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = Ht
	if Ht != 0 {
		dj = bi
		bA = fC
		bB = dD
		bC = dC
		goto P
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
	dj = bi
	bA = fC
	bB = dD
	bC = dC
	goto P
kY:
	aiB = m.Env.PyObject_GetAttr(m, l0, Hu)
	a = m.M
	iX = aiB
	goto kZ
k0:
	Hw = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < Hw {
		goto e7
	}
	Hx = Hw + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = Hx
	if Hx != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
e7:
	aiC = m.G5
	if iX == aiC {
		goto md
	}
	aiD = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(aiD)+uint32(_consts[43])))
	aiE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Hz = *(*int32)(unsafe.Add(a, uint32(aiE)+72))
	if Hz == 0 {
		goto me
	}
	aiF = m.T0[Hz].(func(*base.Module, int32, int32) int32)(m, l0, Hy)
	a = m.M
	cY = aiF
mf:
	HA = 396
	if cY == 0 {
		f1 = HA
		f2 = E
		f3 = N
		f4 = O
		f5 = P
		f6 = Q
		f7 = R
		f8 = bP
		goto g
	}
	aiH = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	aiI = m.G33
	if aiH != aiI {
		goto mg
	}
	HB = *(*int32)(unsafe.Add(a, uint32(cY)))
	if HB <= 1073741823 {
		goto mh
	}
	o7 = cY
bQ:
	if V == 0 {
		goto bR
	}
	HF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < HF {
		goto bR
	}
	HG = HF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = HG
	if HG != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bR:
	T = X
	U = Y
	S = o7
bS:
	ajf = m.G1
	Ij = *(*int32)(unsafe.Add(a, uint32(ajf)+uint32(_consts[54])))
	ajg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Ik = *(*int32)(unsafe.Add(a, uint32(ajg)+72))
	if Ik == 0 {
		goto mi
	}
	ajh = m.T0[Ik].(func(*base.Module, int32, int32) int32)(m, l0, Ij)
	a = m.M
	c1 = ajh
mj:
	if c1 != 0 {
		goto mk
	}
	TL = 410
	TM = bP
	goto dI
md:
	aiK = m.G1
	aiL = *(*int32)(unsafe.Add(a, uint32(aiK)+uint32(_consts[55])))
	fD = Fn5692(m, aiL)
	a = m.M
	if fD != 0 {
		goto ml
	}
	f1 = 403
	f2 = E
	f3 = N
	f4 = O
	f5 = P
	f6 = Q
	f7 = R
	f8 = bP
	goto g
me:
	aiG = m.Env.PyObject_GetAttr(m, l0, Hy)
	a = m.M
	cY = aiG
	goto mf
e8:
	if 1073741823 < tv {
		o7 = o6
		goto bQ
	}
	HE = tv + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = HE
	if HE != 0 {
		o7 = o6
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
	o7 = o6
	goto bQ
mg:
	HD = m.Env.PyObject_Str(m, cY)
	a = m.M
	if HD != 0 {
		goto mm
	}
	ab = g
	ac = f
	ad = HA
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = G
	aq = F
	ar = E
	as = N
	at = O
	au = P
	av = Q
	aw = R
	ax = V
	ay = Y
	az = X
	aA = J
	aB = L
	aC = K
	aD = n
	aE = k
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = bP
	aT = h
	aU = cY
	goto a
mh:
	HC = HB + 1
	*(*int32)(unsafe.Add(a, uint32(cY))) = HC
	tv = HC
	o6 = cY
	goto e8
mm:
	aiJ = *(*int32)(unsafe.Add(a, uint32(cY)))
	tv = aiJ
	o6 = HD
	goto e8
ml:
	aiM = m.G1
	HH = *(*int32)(unsafe.Add(a, uint32(aiM)+uint32(_consts[56])))
	aiN = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	HI = *(*int32)(unsafe.Add(a, uint32(aiN)+72))
	if HI == 0 {
		goto mn
	}
	aiO = m.T0[HI].(func(*base.Module, int32, int32) int32)(m, fD, HH)
	a = m.M
	dE = aiO
mo:
	if dE != 0 {
		goto mp
	}
	Uh = fD
	Ui = 403
	Uj = E
	Uk = N
	Ul = O
	Um = P
	Un = Q
	Uo = R
	Up = F
	Uq = G
	goto dy
mn:
	aiP = m.Env.PyObject_GetAttr(m, fD, HH)
	a = m.M
	dE = aiP
	goto mo
mp:
	HJ = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < HJ {
		goto e9
	}
	HK = HJ + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = HK
	if HK != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
e9:
	aiQ = m.G1
	HL = *(*int32)(unsafe.Add(a, uint32(aiQ)+uint32(_consts[57])))
	aiR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	HM = *(*int32)(unsafe.Add(a, uint32(aiR)+72))
	if HM == 0 {
		goto mq
	}
	aiS = m.T0[HM].(func(*base.Module, int32, int32) int32)(m, d, HL)
	a = m.M
	iY = aiS
mr:
	HN = 403
	if iY != 0 {
		goto ms
	}
	WI = g
	WJ = HN
	WK = e
	WL = c
	WM = l
	WN = i
	WO = H
	WP = I
	WQ = j
	WR = G
	WS = F
	WT = E
	WU = N
	WV = O
	WW = P
	WX = Q
	WY = R
	WZ = V
	W0 = Y
	W1 = X
	W2 = J
	W3 = L
	W4 = K
	W5 = n
	W6 = k
	W7 = o
	W8 = r
	W9 = s
	Xa = t
	Xb = u
	Xc = v
	Xd = w
	Xe = x
	Xf = y
	Xg = z
	Xh = A
	Xi = B
	Xj = p
	Xk = 0
	Xl = h
	Xm = dE
	goto im
mq:
	aiT = m.Env.PyObject_GetAttr(m, d, HL)
	a = m.M
	iY = aiT
	goto mr
ms:
	aiU = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	aiV = m.G32
	if aiU == aiV {
		goto mt
	}
	ty = 0
	HS = cT
	mi = dE
	HT = -2147483647
mu:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ty
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iY
	dF = Fn5695(m, mi, HS, HT)
	a = m.M
	Fn5678(m, ty)
	a = m.M
	HU = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < HU {
		goto fa
	}
	HV = HU + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = HV
	if HV != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
fa:
	HW = *(*int32)(unsafe.Add(a, uint32(mi)))
	if 1073741823 < HW {
		goto fb
	}
	HX = HW + -1
	*(*int32)(unsafe.Add(a, uint32(mi))) = HX
	if HX != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, mi)
	a = m.M
fb:
	mj = 0
	if dF == mj {
		xo = HN
		xp = E
		xq = N
		xr = O
		xs = P
		xt = Q
		xu = R
		xv = mj
		xw = F
		xx = G
		goto a9
	}
	Fn5678(m, Y)
	a = m.M
	aiW = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(aiW)+uint32(_consts[42])))
	aiX = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	HZ = *(*int32)(unsafe.Add(a, uint32(aiX)+72))
	if HZ == 0 {
		goto mv
	}
	aiY = m.T0[HZ].(func(*base.Module, int32, int32) int32)(m, dF, HY)
	a = m.M
	dl = aiY
mw:
	if dl == 0 {
		goto fc
	}
	H0 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < H0 {
		goto mx
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = H0 + 1
mx:
	H1 = m.G1
	ai0 = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ai0
	ai1 = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dl
	cZ = m.Env.PyObject_VectorcallMethod(m, ai1, b+160, int32(-2147483646), int32(0))
	a = m.M
	H2 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < H2 {
		goto bT
	}
	tz = H2 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = tz
	if tz != 0 {
		H4 = tz
		goto my
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	H3 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < H3 {
		goto bT
	}
	H4 = H3
my:
	H5 = H4 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = H5
	if H5 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
bT:
	if cZ == 0 {
		goto fc
	}
	Fn5678(m, X)
	a = m.M
	H6 = m.G5
	if cZ != H6 {
		goto mz
	}
	T = H6
	U = dF
	S = V
	goto bS
mt:
	tw = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	tx = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	HO = *(*int32)(unsafe.Add(a, uint32(tx)))
	if 1073741823 < HO {
		goto mA
	}
	*(*int32)(unsafe.Add(a, uint32(tx))) = HO + 1
mA:
	HP = *(*int32)(unsafe.Add(a, uint32(tw)))
	if 1073741823 < HP {
		goto mB
	}
	*(*int32)(unsafe.Add(a, uint32(tw))) = HP + 1
mB:
	HQ = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < HQ {
		goto fd
	}
	HR = HQ + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = HR
	if HR != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
fd:
	ty = tx
	HS = b + 160
	mi = tw
	HT = 2
	goto mu
mv:
	aiZ = m.Env.PyObject_GetAttr(m, dF, HY)
	a = m.M
	dl = aiZ
	goto mw
fc:
	ab = g
	ac = f
	ad = 404
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = G
	aq = F
	ar = E
	as = N
	at = O
	au = P
	av = Q
	aw = R
	ax = V
	ay = dF
	az = X
	aA = J
	aB = L
	aC = K
	aD = n
	aE = k
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = 0
	aT = h
	aU = mj
	goto a
mz:
	ai2 = m.G1
	H7 = *(*int32)(unsafe.Add(a, uint32(ai2)+uint32(_consts[58])))
	ai3 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	H8 = *(*int32)(unsafe.Add(a, uint32(ai3)+72))
	if H8 == 0 {
		goto mC
	}
	ai4 = m.T0[H8].(func(*base.Module, int32, int32) int32)(m, cZ, H7)
	a = m.M
	iZ = ai4
mD:
	if iZ != 0 {
		goto mE
	}
	Ie = 406
mF:
	TN = Ie
	TO = V
	TP = mj
	TQ = cZ
	TR = dF
	goto dH
mC:
	ai5 = m.Env.PyObject_GetAttr(m, cZ, H7)
	a = m.M
	iZ = ai5
	goto mD
mG:
	ajc = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	ajd = m.G33
	if ajc != ajd {
		goto mH
	}
	If = *(*int32)(unsafe.Add(a, uint32(c0)))
	if If <= 1073741823 {
		goto mI
	}
	o9 = c0
bU:
	Fn5678(m, V)
	a = m.M
	T = cZ
	U = dF
	S = o9
	goto bS
mE:
	ai6 = *(*int32)(unsafe.Add(a, uint32(iZ)+4))
	ai7 = *(*int32)(unsafe.Add(a, uint32(ai6)+84))
	H9 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < H9 {
		goto fe
	}
	Ia = H9 + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = Ia
	if Ia != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
fe:
	if ai7&16777216 == 0 {
		T = cZ
		U = dF
		S = V
		goto bS
	}
	ai8 = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(ai8)+uint32(_consts[58])))
	ai9 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	Ic = *(*int32)(unsafe.Add(a, uint32(ai9)+72))
	if Ic == 0 {
		goto mJ
	}
	aja = m.T0[Ic].(func(*base.Module, int32, int32) int32)(m, cZ, Ib)
	a = m.M
	c0 = aja
mK:
	Id = 407
	if c0 != 0 {
		goto mG
	}
	Ie = Id
	goto mF
mJ:
	ajb = m.Env.PyObject_GetAttr(m, cZ, Ib)
	a = m.M
	c0 = ajb
	goto mK
ff:
	if 1073741823 < tA {
		o9 = o8
		goto bU
	}
	Ii = tA + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = Ii
	if Ii != 0 {
		o9 = o8
		goto bU
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	o9 = o8
	goto bU
mH:
	Ih = m.Env.PyObject_Str(m, c0)
	a = m.M
	if Ih != 0 {
		goto mL
	}
	ab = g
	ac = f
	ad = Id
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = G
	aq = F
	ar = E
	as = N
	at = O
	au = P
	av = Q
	aw = R
	ax = V
	ay = dF
	az = cZ
	aA = J
	aB = L
	aC = K
	aD = n
	aE = k
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = c0
	aT = h
	aU = mj
	goto a
mI:
	Ig = If + 1
	*(*int32)(unsafe.Add(a, uint32(c0))) = Ig
	tA = Ig
	o8 = c0
	goto ff
mL:
	aje = *(*int32)(unsafe.Add(a, uint32(c0)))
	tA = aje
	o8 = Ih
	goto ff
mi:
	aji = m.Env.PyObject_GetAttr(m, l0, Ij)
	a = m.M
	c1 = aji
	goto mj
mk:
	tB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = tB
	Il = *(*int32)(unsafe.Add(a, uint32(tB)))
	if 1073741823 < Il {
		goto mM
	}
	*(*int32)(unsafe.Add(a, uint32(tB))) = Il + 1
mM:
	tC = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = tC
	i0 = 408
	if tC == 0 {
		qu = c1
		qv = 0
		qw = i0
		qx = k
		goto I
	}
	ajj = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ajj
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tC
	Im = m.G1
	ajk = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ajk
	ajl = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[27])))
	In = 0
	bQ = m.Env.PyObject_VectorcallMethod(m, ajl, b+160, int32(-2147483645), In)
	a = m.M
	pa = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if pa == In {
		goto bV
	}
	Io = *(*int32)(unsafe.Add(a, uint32(pa)))
	if 1073741823 < Io {
		goto bV
	}
	Ip = Io + -1
	*(*int32)(unsafe.Add(a, uint32(pa))) = Ip
	if Ip != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, pa)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	tD = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Iq = *(*int32)(unsafe.Add(a, uint32(tD)))
	if 1073741823 < Iq {
		goto fg
	}
	Ir = Iq + -1
	*(*int32)(unsafe.Add(a, uint32(tD))) = Ir
	if Ir != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, tD)
	a = m.M
fg:
	mk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mk
	if bQ == mk {
		qu = c1
		qv = mk
		qw = i0
		qx = k
		goto I
	}
	Is = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Is {
		goto mN
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = Is + 1
mN:
	if S == 0 {
		It = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = It + 73032
		ajm = m.G43
		ajn = *(*int32)(unsafe.Add(a, uint32(ajm)))
		ajo = m.Env.PyErr_Format(m, ajn, It+10539, b)
		a = m.M
		Iu = 0
		j2 = b
		j3 = c1
		j4 = Iu
		j5 = f
		j6 = i0
		j7 = q
		j8 = C
		j9 = D
		ka = d
		kb = e
		kc = c
		kd = l
		ke = g
		kf = E
		kg = N
		kh = O
		ki = P
		kj = Q
		kk = R
		kl = K
		km = n
		kn = k
		ko = r
		kp = s
		kq = t
		kr = u
		ks = v
		kt = w
		ku = x
		kv = y
		kw = z
		kx = A
		ky = B
		kz = p
		kA = o
		kB = h
		kC = bQ
		kD = cS
		kE = bQ
		kF = L
		kG = J
		kH = T
		kI = U
		kJ = Iu
		kK = F
		kL = G
		kM = j
		kN = I
		kO = H
		kP = i
		goto p
	}
	tE = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = tE
	if tE == 0 {
		j2 = b
		j3 = c1
		j4 = mk
		j5 = f
		j6 = i0
		j7 = q
		j8 = C
		j9 = D
		ka = d
		kb = e
		kc = c
		kd = l
		ke = g
		kf = E
		kg = N
		kh = O
		ki = P
		kj = Q
		kk = R
		kl = K
		km = n
		kn = k
		ko = r
		kp = s
		kq = t
		kr = u
		ks = v
		kt = w
		ku = x
		kv = y
		kw = z
		kx = A
		ky = B
		kz = p
		kA = o
		kB = h
		kC = bQ
		kD = cS
		kE = bQ
		kF = L
		kG = J
		kH = T
		kI = U
		kJ = S
		kK = F
		kL = G
		kM = j
		kN = I
		kO = H
		kP = i
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tE
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = S
	ajp = m.G1
	ajq = *(*int32)(unsafe.Add(a, uint32(ajp)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bQ
	i1 = m.Env.PyObject_VectorcallMethod(m, ajq, b+160, int32(-2147483645), int32(0))
	a = m.M
	Iv = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Iv {
		goto fh
	}
	Iw = Iv + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = Iw
	if Iw != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
fh:
	tF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Ix = *(*int32)(unsafe.Add(a, uint32(tF)))
	if 1073741823 < Ix {
		goto fi
	}
	Iy = Ix + -1
	*(*int32)(unsafe.Add(a, uint32(tF))) = Iy
	if Iy != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, tF)
	a = m.M
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	Iz = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Iz {
		goto fj
	}
	IA = Iz + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = IA
	if IA != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
fj:
	if i1 == 0 {
		qu = c1
		qv = mk
		qw = i0
		qx = k
		goto I
	}
	IB = 0
	ajr = m.G1
	ajs = *(*int32)(unsafe.Add(a, uint32(ajr)+uint32(_consts[60])))
	ajt = m.Env.PyObject_SetItem(m, i1, ajs, c1)
	a = m.M
	if !(IB <= ajt) {
		j2 = b
		j3 = c1
		j4 = i1
		j5 = f
		j6 = i0
		j7 = q
		j8 = C
		j9 = D
		ka = d
		kb = e
		kc = c
		kd = l
		ke = g
		kf = E
		kg = N
		kh = O
		ki = P
		kj = Q
		kk = R
		kl = K
		km = n
		kn = k
		ko = r
		kp = s
		kq = t
		kr = u
		ks = v
		kt = w
		ku = x
		kv = y
		kw = z
		kx = A
		ky = B
		kz = p
		kA = o
		kB = h
		kC = 0
		kD = cS
		kE = IB
		kF = L
		kG = J
		kH = T
		kI = U
		kJ = S
		kK = F
		kL = G
		kM = j
		kN = I
		kO = H
		kP = i
		goto p
	}
	IC = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < IC {
		goto fk
	}
	ID = IC + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = ID
	if ID != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
fk:
	IE = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < IE {
		goto fl
	}
	IF = IE + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = IF
	if IF != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
fl:
	IG = m.G1
	aju = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[9])))
	tG = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[61])))
	ajv = *(*int32)(unsafe.Add(a, uint32(tG)+12))
	ml = m.Env.X_PyDict_GetItem_KnownHash(m, aju, tG, ajv)
	a = m.M
	if ml == 0 {
		goto mO
	}
	IH = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 1073741823 < IH {
		dG = ml
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(ml))) = IH + 1
	dG = ml
fm:
	ajz = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(ajz)+uint32(_consts[43])))
	ajA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	IL = *(*int32)(unsafe.Add(a, uint32(ajA)+72))
	if IL == 0 {
		goto mP
	}
	ajB = m.T0[IL].(func(*base.Module, int32, int32) int32)(m, l0, IK)
	a = m.M
	tH = ajB
mQ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = tH
	IM = 411
	if tH != 0 {
		goto mR
	}
	IN = 0
	gH = g
	gI = f
	gJ = IM
	gK = q
	gL = C
	gM = D
	gN = d
	gO = e
	gP = c
	gQ = l
	gR = i
	gS = H
	gT = I
	gU = j
	gV = G
	gW = F
	gX = E
	gY = N
	gZ = O
	g0 = P
	g1 = Q
	g2 = R
	g3 = S
	g4 = U
	g5 = T
	g6 = J
	g7 = L
	g8 = K
	g9 = n
	ha = k
	hb = o
	hc = r
	hd = s
	he = t
	hf = u
	hg = v
	hh = w
	hi = x
	hj = y
	hk = z
	hl = A
	hm = B
	hn = p
	ho = IN
	hp = h
	hq = dG
	hr = IN
	goto j
mO:
	II = m.Env.PyErr_Occurred(m)
	a = m.M
	if II == 0 {
		goto mS
	}
	ajw = m.G20
	ajx = *(*int32)(unsafe.Add(a, uint32(ajw)))
	ajy = m.Env.PyErr_GivenExceptionMatches(m, II, ajx)
	a = m.M
	if ajy == 0 {
		goto dJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
mS:
	IJ = Fn5700(m, tG)
	a = m.M
	if IJ == 0 {
		goto dJ
	}
	dG = IJ
	goto fm
mP:
	ajC = m.Env.PyObject_GetAttr(m, l0, IK)
	a = m.M
	tH = ajC
	goto mQ
mR:
	ajD = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	ajE = m.G32
	if ajD == ajE {
		goto mT
	}
	IS = -2147483647
	i2 = 0
	mm = dG
	IT = cT
mU:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i2
	ajF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ajF
	dH = Fn5695(m, mm, IT, IS)
	a = m.M
	if i2 == 0 {
		goto bW
	}
	IU = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < IU {
		goto bW
	}
	IV = IU + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = IV
	if IV != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
bW:
	tK = *(*int32)(unsafe.Add(a, uint32(b)+200))
	IW = *(*int32)(unsafe.Add(a, uint32(tK)))
	if 1073741823 < IW {
		goto fn
	}
	IX = IW + -1
	*(*int32)(unsafe.Add(a, uint32(tK))) = IX
	if IX != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, tK)
	a = m.M
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	IY = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < IY {
		goto fo
	}
	IZ = IY + -1
	*(*int32)(unsafe.Add(a, uint32(mm))) = IZ
	if IZ != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, mm)
	a = m.M
fo:
	bR = 0
	if dH == bR {
		jr = IM
		goto s
	}
	ajG = m.G26
	if dH == ajG {
		goto fp
	}
	ajH = m.G14
	if dH == ajH {
		goto fp
	}
	ajI = m.G5
	if dH != ajI {
		goto mV
	}
fp:
	ajJ = m.G26
	I2 = base.B2i32(dH == ajJ)
mW:
	I3 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < I3 {
		goto fq
	}
	I4 = I3 + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = I4
	if I4 != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
fq:
	if I2 == 0 {
		uP = k
		goto bX
	}
	ajK = m.G1
	I5 = *(*int32)(unsafe.Add(a, uint32(ajK)+uint32(_consts[62])))
	ajL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I6 = *(*int32)(unsafe.Add(a, uint32(ajL)+72))
	if I6 == 0 {
		goto mX
	}
	ajM = m.T0[I6].(func(*base.Module, int32, int32) int32)(m, l0, I5)
	a = m.M
	dm = ajM
mY:
	if dm != 0 {
		goto mZ
	}
	jr = 413
	goto s
mT:
	tI = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	tJ = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	IO = *(*int32)(unsafe.Add(a, uint32(tJ)))
	if 1073741823 < IO {
		goto m0
	}
	*(*int32)(unsafe.Add(a, uint32(tJ))) = IO + 1
m0:
	IP = *(*int32)(unsafe.Add(a, uint32(tI)))
	if 1073741823 < IP {
		goto m1
	}
	*(*int32)(unsafe.Add(a, uint32(tI))) = IP + 1
m1:
	IQ = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < IQ {
		goto fr
	}
	IR = IQ + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = IR
	if IR != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
fr:
	IS = 2
	i2 = tJ
	mm = tI
	IT = b + 160
	goto mU
n:
	amr = m.G1
	M3 = *(*int32)(unsafe.Add(a, uint32(amr)+uint32(_consts[59])))
	ams = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	M4 = *(*int32)(unsafe.Add(a, uint32(ams)+72))
	if M4 == 0 {
		goto m2
	}
	amt = m.T0[M4].(func(*base.Module, int32, int32) int32)(m, l0, M3)
	a = m.M
	dt = amt
m3:
	if dt != 0 {
		goto m4
	}
	m5 = 465
	m6 = bc
	m7 = bd
	m8 = be
	m9 = bf
	na = bg
	goto A
bX:
	bc = K
	bd = n
	be = uP
	bf = L
	bg = J
	goto n
fs:
	b6 = g
	b7 = MV
	b8 = MW
	b9 = MX
	ca = c
	cb = l
	cc = E
	cd = N
	ce = O
	cf = P
	cg = Q
	ch = R
	ci = K
	cj = n
	ck = MY
	cl = r
	cm = s
	cn = t
	co = u
	cp = v
	cq = w
	cr = x
	cs = y
	ct = z
	cu = A
	cv = B
	cw = p
	cx = o
	cy = h
	cz = MZ
	cA = M0
	cB = M1
	cC = M2
	cD = L
	cE = J
	cF = T
	cG = U
	cH = S
	cI = F
	cJ = G
	cK = j
	cL = I
	cM = H
	cN = i
	goto b
bY:
	pE = 0
	MV = uM
	MW = pE
	MX = uN
	MY = k
	MZ = pE
	M0 = pE
	M1 = uO
	M2 = pE
	goto fs
mV:
	I0 = 0
	I1 = m.Env.PyObject_IsTrue(m, dH)
	a = m.M
	if I0 <= I1 {
		I2 = I1
		goto mW
	}
	uM = dH
	uN = 411
	uO = I0
	goto bY
mX:
	ajN = m.Env.PyObject_GetAttr(m, l0, I5)
	a = m.M
	dm = ajN
	goto mY
mZ:
	ajO = m.G26
	if dm == ajO {
		goto ft
	}
	ajP = m.G14
	if dm == ajP {
		goto ft
	}
	ajQ = m.G5
	if dm != ajQ {
		goto m5
	}
ft:
	ajR = m.G26
	I9 = base.B2i32(dm == ajR)
m6:
	Ja = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < Ja {
		goto fu
	}
	Jb = Ja + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = Jb
	if Jb != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
fu:
	if I9 == 0 {
		goto m7
	}
	br = m.Env.PyDict_New(m)
	a = m.M
	if br != 0 {
		goto m8
	}
	jr = 414
	goto s
m5:
	I7 = 0
	I8 = m.Env.PyObject_IsTrue(m, dm)
	a = m.M
	if I7 <= I8 {
		I9 = I8
		goto m6
	}
	uM = dm
	uN = 413
	uO = I7
	goto bY
R:
	f9 = pD
	ga = j
	gb = G
	gc = F
	gd = E
	ge = N
	gf = O
	gg = P
	gh = Q
	gi = R
	gj = S
	gk = U
	gl = T
	gm = br
	gn = L
	gp = K
	gq = n
	gr = k
	gs = o
	gt = r
	gu = s
	gv = t
	gw = u
	gx = v
	gy = w
	gz = x
	gA = y
	gB = z
	gC = A
	gD = B
	gE = p
	gF = bR
	goto f
bZ:
	m.Env.X_Py_Dealloc(m, uG)
	a = m.M
	bc = uH
	bd = uI
	be = uJ
	bf = uK
	bg = uL
	goto n
fv:
	Mc = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < Mc {
		goto fw
	}
	Md = Mc + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = Md
	if Md != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
fw:
	if Mb == 0 {
		goto m9
	}
	alY = m.G1
	alZ = *(*int32)(unsafe.Add(a, uint32(alY)+uint32(_consts[63])))
	Me = Fn5692(m, alZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Me
	Mf = 416
	if Me == 0 {
		pD = Mf
		goto R
	}
	al0 = m.G1
	Mg = *(*int32)(unsafe.Add(a, uint32(al0)+uint32(_consts[64])))
	al1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Mh = *(*int32)(unsafe.Add(a, uint32(al1)+72))
	if Mh == 0 {
		goto na
	}
	al2 = m.T0[Mh].(func(*base.Module, int32, int32) int32)(m, l0, Mg)
	a = m.M
	hK = al2
nb:
	if hK != 0 {
		goto nc
	}
	pD = 417
	goto R
m7:
	aj0 = m.G1
	Jg = *(*int32)(unsafe.Add(a, uint32(aj0)+uint32(_consts[65])))
	aj1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Jh = *(*int32)(unsafe.Add(a, uint32(aj1)+72))
	if Jh == 0 {
		goto nd
	}
	aj2 = m.T0[Jh].(func(*base.Module, int32, int32) int32)(m, l0, Jg)
	a = m.M
	do = aj2
ne:
	if do != 0 {
		goto nf
	}
	jr = 428
	goto s
m8:
	Fn5678(m, J)
	a = m.M
	ajS = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(ajS)+uint32(_consts[64])))
	ajT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Jd = *(*int32)(unsafe.Add(a, uint32(ajT)+72))
	if Jd == 0 {
		goto ng
	}
	ajU = m.T0[Jd].(func(*base.Module, int32, int32) int32)(m, l0, Jc)
	a = m.M
	dn = ajU
nh:
	if dn != 0 {
		goto ni
	}
	pD = 415
	goto R
ng:
	ajV = m.Env.PyObject_GetAttr(m, l0, Jc)
	a = m.M
	dn = ajV
	goto nh
ni:
	ajW = m.G26
	if dn == ajW {
		goto fx
	}
	ajX = m.G14
	if dn == ajX {
		goto fx
	}
	ajY = m.G5
	if dn != ajY {
		goto nj
	}
fx:
	ajZ = m.G26
	Mb = base.B2i32(dn == ajZ)
	goto fv
nj:
	Je = 0
	Jf = m.Env.PyObject_IsTrue(m, dn)
	a = m.M
	if Je <= Jf {
		Mb = Jf
		goto fv
	}
	pb = 0
	b6 = g
	b7 = dn
	b8 = pb
	b9 = 415
	ca = c
	cb = l
	cc = E
	cd = N
	ce = O
	cf = P
	cg = Q
	ch = R
	ci = K
	cj = n
	ck = k
	cl = r
	cm = s
	cn = t
	co = u
	cp = v
	cq = w
	cr = x
	cs = y
	ct = z
	cu = A
	cv = B
	cw = p
	cx = o
	cy = h
	cz = pb
	cA = pb
	cB = Je
	cC = pb
	cD = L
	cE = br
	cF = T
	cG = U
	cH = S
	cI = F
	cJ = G
	cK = j
	cL = I
	cM = H
	cN = i
	goto b
nd:
	aj3 = m.Env.PyObject_GetAttr(m, l0, Jg)
	a = m.M
	do = aj3
	goto ne
nf:
	aj4 = m.G26
	if do == aj4 {
		goto fy
	}
	aj5 = m.G14
	if do == aj5 {
		goto fy
	}
	aj6 = m.G5
	if do != aj6 {
		goto nk
	}
fy:
	aj7 = m.G26
	Jk = base.B2i32(do == aj7)
nl:
	Jl = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < Jl {
		goto fz
	}
	Jm = Jl + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = Jm
	if Jm != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
fz:
	if Jk == 0 {
		goto nm
	}
	bl = m.Env.PyDict_New(m)
	a = m.M
	if bl != 0 {
		goto nn
	}
	jr = 429
	goto s
nk:
	Ji = 0
	Jj = m.Env.PyObject_IsTrue(m, do)
	a = m.M
	if Ji <= Jj {
		Jk = Jj
		goto nl
	}
	uM = do
	uN = 428
	uO = Ji
	goto bY
fA:
	f9 = tL
	ga = j
	gb = G
	gc = F
	gd = E
	ge = N
	gf = O
	gg = P
	gh = Q
	gi = R
	gj = S
	gk = U
	gl = T
	gm = J
	gn = L
	gp = bl
	gq = n
	gr = k
	gs = o
	gt = r
	gu = s
	gv = t
	gw = u
	gx = v
	gy = w
	gz = x
	gA = y
	gB = z
	gC = A
	gD = B
	gE = p
	gF = bR
	goto f
fB:
	ab = g
	ac = f
	ad = LY
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = G
	aq = F
	ar = E
	as = N
	at = O
	au = P
	av = Q
	aw = R
	ax = S
	ay = U
	az = T
	aA = J
	aB = LZ
	aC = bl
	aD = L0
	aE = k
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = 0
	aT = h
	aU = Ma
	goto a
fC:
	LY = LV
	LZ = bj
	L0 = LW
	Ma = LX
	goto fB
fD:
	LU = 0
	ab = g
	ac = f
	ad = LT
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = G
	aq = F
	ar = E
	as = N
	at = O
	au = P
	av = Q
	aw = R
	ax = S
	ay = U
	az = T
	aA = J
	aB = bj
	aC = bl
	aD = i6
	aE = k
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = LU
	aT = h
	aU = LU
	goto a
B:
	eQ = mB
	eR = mC
	eS = mD
	eT = d
	eU = e
	eV = c
	eW = l
	eX = g
	eY = E
	eZ = N
	e0 = O
	e1 = P
	e2 = Q
	e3 = R
	e4 = bl
	e5 = i6
	e6 = k
	e7 = r
	e8 = s
	e9 = t
	fa = u
	fb = v
	fc = w
	fd = x
	fe = y
	ff = z
	fg = A
	fh = B
	fi = p
	fj = o
	fk = h
	fl = bj
	fm = J
	fn = T
	fo = U
	fp = S
	fq = F
	fr = G
	fs = j
	ft = I
	fu = H
	fv = i
	goto d
S:
	uw = 0
	c8 = b
	dO = g
	c9 = ps
	dP = f
	fw = pt
	dQ = q
	dR = C
	dS = D
	dT = d
	dU = e
	dV = c
	dW = l
	dX = i
	dY = H
	dZ = I
	d0 = j
	d1 = G
	d2 = F
	d3 = E
	d4 = N
	d5 = O
	d6 = P
	d7 = Q
	d8 = R
	d9 = S
	ea = U
	eb = T
	ec = J
	ed = pu
	ee = pv
	ef = pw
	eg = px
	eh = o
	ei = r
	ej = s
	ek = t
	el = u
	em = v
	en = w
	eo = x
	ep = y
	eq = z
	er = A
	es = B
	et = p
	da = py
	db = h
	dc = pz
	dd = uw
	de = uw
	df = uw
	goto e
b0:
	LS = 0
	ps = uq
	pt = ur
	pu = us
	pv = ut
	pw = uu
	px = uv
	py = LS
	pz = LS
	goto S
fE:
	KX = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < KX {
		goto fF
	}
	KY = KX + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = KY
	if KY != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
fF:
	if KW == 0 {
		dr = n
		goto fG
	}
	po = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = po
	KZ = 432
	alc = m.G1
	ald = *(*int32)(unsafe.Add(a, uint32(alc)+uint32(_consts[63])))
	eF = Fn5692(m, ald)
	a = m.M
	if eF != 0 {
		goto no
	}
	ab = g
	ac = f
	ad = KZ
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = G
	aq = F
	ar = E
	as = N
	at = O
	au = P
	av = Q
	aw = R
	ax = S
	ay = U
	az = T
	aA = J
	aB = bj
	aC = bl
	aD = n
	aE = k
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = po
	aT = h
	aU = 0
	goto a
nm:
	if Bf != 0 {
		JF = r4
		goto fH
	}
	JD = 0
	JE = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if JD <= JE {
		JF = JE
		goto fH
	}
	TN = 448
	TO = S
	TP = JD
	TQ = T
	TR = U
	goto dH
nn:
	Fn5678(m, K)
	a = m.M
	tL = 430
	aj8 = m.G1
	aj9 = *(*int32)(unsafe.Add(a, uint32(aj8)+uint32(_consts[66])))
	fE = Fn5692(m, aj9)
	a = m.M
	if fE == 0 {
		goto fA
	}
	aka = m.G1
	Jn = *(*int32)(unsafe.Add(a, uint32(aka)+uint32(_consts[67])))
	akb = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	Jo = *(*int32)(unsafe.Add(a, uint32(akb)+72))
	if Jo == 0 {
		goto np
	}
	akc = m.T0[Jo].(func(*base.Module, int32, int32) int32)(m, fE, Jn)
	a = m.M
	tM = akc
nq:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = tM
	if tM != 0 {
		goto nr
	}
	js = tL
	jt = j
	ju = G
	jv = F
	jw = E
	jx = N
	jy = O
	jz = P
	jA = Q
	jB = R
	jC = S
	jD = U
	jE = T
	jF = J
	jG = L
	jH = bl
	jI = n
	jJ = k
	jK = o
	jL = r
	jM = s
	jN = t
	jO = u
	jP = v
	jQ = w
	jR = x
	jS = y
	jT = z
	jU = A
	jV = B
	jW = p
	jX = 0
	jY = fE
	jZ = bR
	goto r
np:
	akd = m.Env.PyObject_GetAttr(m, fE, Jn)
	a = m.M
	tM = akd
	goto nq
nr:
	Jp = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < Jp {
		goto fI
	}
	Jq = Jp + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = Jq
	if Jq != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
fI:
	ake = m.G1
	akf = *(*int32)(unsafe.Add(a, uint32(ake)+uint32(_consts[68])))
	mn = Fn5692(m, akf)
	a = m.M
	if mn == 0 {
		goto fA
	}
	tN = *(*int32)(unsafe.Add(a, uint32(b)+200))
	akg = *(*int32)(unsafe.Add(a, uint32(tN)+4))
	akh = m.G32
	if akg == akh {
		goto ns
	}
	mp = 0
	pc = -2147483647
	pd = cT
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mp
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = mn
	aki = *(*int32)(unsafe.Add(a, uint32(b)+200))
	bj = Fn5695(m, aki, pd, pc)
	a = m.M
	Fn5678(m, mp)
	a = m.M
	Jv = *(*int32)(unsafe.Add(a, uint32(mn)))
	if 1073741823 < Jv {
		goto fJ
	}
	Jw = Jv + -1
	*(*int32)(unsafe.Add(a, uint32(mn))) = Jw
	if Jw != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, mn)
	a = m.M
fJ:
	tS = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Jx = *(*int32)(unsafe.Add(a, uint32(tS)))
	if 1073741823 < Jx {
		goto fK
	}
	Jy = Jx + -1
	*(*int32)(unsafe.Add(a, uint32(tS))) = Jy
	if Jy != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, tS)
	a = m.M
fK:
	tT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = tT
	if bj != 0 {
		goto nt
	}
	LY = tL
	LZ = L
	L0 = n
	Ma = tT
	goto fB
ns:
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+8))
	mo = *(*int32)(unsafe.Add(a, uint32(tN)+12))
	Jr = *(*int32)(unsafe.Add(a, uint32(mo)))
	if 1073741823 < Jr {
		goto nu
	}
	*(*int32)(unsafe.Add(a, uint32(mo))) = Jr + 1
nu:
	Js = *(*int32)(unsafe.Add(a, uint32(tO)))
	if 1073741823 < Js {
		goto nv
	}
	*(*int32)(unsafe.Add(a, uint32(tO))) = Js + 1
nv:
	tP = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = tO
	tQ = 2
	tR = b + 160
	Jt = *(*int32)(unsafe.Add(a, uint32(tP)))
	if 1073741823 < Jt {
		mp = mo
		pc = tQ
		pd = tR
		goto b1
	}
	Ju = Jt + -1
	*(*int32)(unsafe.Add(a, uint32(tP))) = Ju
	if Ju != 0 {
		mp = mo
		pc = tQ
		pd = tR
		goto b1
	}
	m.Env.X_Py_Dealloc(m, tP)
	a = m.M
	mp = mo
	pc = tQ
	pd = tR
	goto b1
nt:
	Fn5678(m, L)
	a = m.M
	akj = m.G1
	Jz = *(*int32)(unsafe.Add(a, uint32(akj)+uint32(_consts[64])))
	akk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	JA = *(*int32)(unsafe.Add(a, uint32(akk)+72))
	if JA == 0 {
		goto nw
	}
	akl = m.T0[JA].(func(*base.Module, int32, int32) int32)(m, l0, Jz)
	a = m.M
	dp = akl
nx:
	if dp != 0 {
		goto ny
	}
	LV = 431
	LW = n
	LX = tT
	goto fC
nw:
	akm = m.Env.PyObject_GetAttr(m, l0, Jz)
	a = m.M
	dp = akm
	goto nx
ny:
	akn = m.G26
	if dp == akn {
		goto fL
	}
	ako = m.G14
	if dp == ako {
		goto fL
	}
	akp = m.G5
	if dp != akp {
		goto nz
	}
fL:
	akq = m.G26
	KW = base.B2i32(dp == akq)
	goto fE
nz:
	JB = 0
	JC = m.Env.PyObject_IsTrue(m, dp)
	a = m.M
	if JB <= JC {
		KW = JC
		goto fE
	}
	pe = 0
	b6 = g
	b7 = dp
	b8 = pe
	b9 = 431
	ca = c
	cb = l
	cc = E
	cd = N
	ce = O
	cf = P
	cg = Q
	ch = R
	ci = bl
	cj = n
	ck = k
	cl = r
	cm = s
	cn = t
	co = u
	cp = v
	cq = w
	cr = x
	cs = y
	ct = z
	cu = A
	cv = B
	cw = p
	cx = o
	cy = h
	cz = pe
	cA = pe
	cB = JB
	cC = pe
	cD = bj
	cE = J
	cF = T
	cG = U
	cH = S
	cI = F
	cJ = G
	cK = j
	cL = I
	cM = H
	cN = i
	goto b
fH:
	if JF == 0 {
		uP = k
		goto bX
	}
	bJ = m.Env.PyDict_New(m)
	a = m.M
	if bJ == 0 {
		jr = 449
		goto s
	}
	JG = 0
	JH = m.G1
	akr = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[69])))
	aks = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[70])))
	akt = m.Env.PyDict_SetItem(m, bJ, akr, aks)
	a = m.M
	if !(JG <= akt) {
		eQ = bJ
		eR = JG
		eS = 449
		eT = d
		eU = e
		eV = c
		eW = l
		eX = g
		eY = E
		eZ = N
		e0 = O
		e1 = P
		e2 = Q
		e3 = R
		e4 = K
		e5 = n
		e6 = k
		e7 = r
		e8 = s
		e9 = t
		fa = u
		fb = v
		fc = w
		fd = x
		fe = y
		ff = z
		fg = A
		fh = B
		fi = p
		fj = o
		fk = h
		fl = L
		fm = J
		fn = T
		fo = U
		fp = S
		fq = F
		fr = G
		fs = j
		ft = I
		fu = H
		fv = i
		goto d
	}
	Fn5678(m, k)
	a = m.M
	aku = m.G1
	akv = *(*int32)(unsafe.Add(a, uint32(aku)+uint32(_consts[71])))
	JI = Fn5692(m, akv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = JI
	JJ = 450
	JK = 0
	if JI == JK {
		goto fM
	}
	akw = m.G1
	akx = *(*int32)(unsafe.Add(a, uint32(akw)+uint32(_consts[72])))
	mq = Fn5692(m, akx)
	a = m.M
	if mq == 0 {
		goto fM
	}
	tU = *(*int32)(unsafe.Add(a, uint32(b)+200))
	aky = *(*int32)(unsafe.Add(a, uint32(tU)+4))
	akz = m.G32
	if aky == akz {
		goto nA
	}
	pf = -2147483646
	ms = 0
	pg = cT
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ms
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = mq
	akA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	dI = Fn5695(m, akA, pg, pf)
	a = m.M
	Fn5678(m, ms)
	a = m.M
	JP = *(*int32)(unsafe.Add(a, uint32(mq)))
	if 1073741823 < JP {
		goto fN
	}
	JQ = JP + -1
	*(*int32)(unsafe.Add(a, uint32(mq))) = JQ
	if JQ != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, mq)
	a = m.M
fN:
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	JR = *(*int32)(unsafe.Add(a, uint32(tZ)))
	if 1073741823 < JR {
		goto fO
	}
	JS = JR + -1
	*(*int32)(unsafe.Add(a, uint32(tZ))) = JS
	if JS != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, tZ)
	a = m.M
fO:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = hE
	if dI != 0 {
		goto nB
	}
	ab = g
	ac = f
	ad = JJ
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = G
	aq = F
	ar = E
	as = N
	at = O
	au = P
	av = Q
	aw = R
	ax = S
	ay = U
	az = T
	aA = J
	aB = L
	aC = K
	aD = n
	aE = bJ
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = 0
	aT = h
	aU = hE
	goto a
fM:
	uq = JK
	ur = JJ
	us = L
	ut = K
	uu = n
	uv = bJ
	goto b0
nA:
	tV = *(*int32)(unsafe.Add(a, uint32(tU)+8))
	mr = *(*int32)(unsafe.Add(a, uint32(tU)+12))
	JL = *(*int32)(unsafe.Add(a, uint32(mr)))
	if 1073741823 < JL {
		goto nC
	}
	*(*int32)(unsafe.Add(a, uint32(mr))) = JL + 1
nC:
	JM = *(*int32)(unsafe.Add(a, uint32(tV)))
	if 1073741823 < JM {
		goto nD
	}
	*(*int32)(unsafe.Add(a, uint32(tV))) = JM + 1
nD:
	tW = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = tV
	tX = 3
	tY = b + 160
	JN = *(*int32)(unsafe.Add(a, uint32(tW)))
	if 1073741823 < JN {
		pf = tX
		ms = mr
		pg = tY
		goto b2
	}
	JO = JN + -1
	*(*int32)(unsafe.Add(a, uint32(tW))) = JO
	if JO != 0 {
		pf = tX
		ms = mr
		pg = tY
		goto b2
	}
	m.Env.X_Py_Dealloc(m, tW)
	a = m.M
	pf = tX
	ms = mr
	pg = tY
	goto b2
nB:
	akB = m.G26
	if dI == akB {
		goto fP
	}
	akC = m.G14
	if dI == akC {
		goto fP
	}
	akD = m.G5
	if dI != akD {
		goto nE
	}
fP:
	akE = m.G26
	JV = base.B2i32(dI == akE)
nF:
	JW = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < JW {
		goto fQ
	}
	JX = JW + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = JX
	if JX != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
fQ:
	if JV != 0 {
		goto nG
	}
	bK = bJ
C:
	mv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Ks = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 1073741823 < Ks {
		goto nH
	}
	*(*int32)(unsafe.Add(a, uint32(mv))) = Ks + 1
nH:
	Kt = 460
	mw = m.Env.PyDict_New(m)
	a = m.M
	if mw != 0 {
		goto nI
	}
	gH = g
	gI = f
	gJ = Kt
	gK = q
	gL = C
	gM = D
	gN = d
	gO = e
	gP = c
	gQ = l
	gR = i
	gS = H
	gT = I
	gU = j
	gV = G
	gW = F
	gX = E
	gY = N
	gZ = O
	g0 = P
	g1 = Q
	g2 = R
	g3 = S
	g4 = U
	g5 = T
	g6 = J
	g7 = L
	g8 = K
	g9 = n
	ha = bK
	hb = o
	hc = r
	hd = s
	he = t
	hf = u
	hg = v
	hh = w
	hi = x
	hj = y
	hk = z
	hl = A
	hm = B
	hn = p
	ho = 0
	hp = h
	hq = hE
	hr = mv
	goto j
fR:
	pn = 0
	MV = KT
	MW = pn
	MX = KU
	MY = bJ
	MZ = pn
	M0 = pn
	M1 = KV
	M2 = pn
	goto fs
nE:
	JT = 0
	JU = m.Env.PyObject_IsTrue(m, dI)
	a = m.M
	if JT <= JU {
		JV = JU
		goto nF
	}
	KT = dI
	KU = 450
	KV = JT
	goto fR
fS:
	ab = g
	ac = f
	ad = KS
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = G
	aq = F
	ar = E
	as = N
	at = O
	au = P
	av = Q
	aw = R
	ax = S
	ay = U
	az = T
	aA = J
	aB = L
	aC = K
	aD = n
	aE = bJ
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = 0
	aT = h
	aU = hE
	goto a
nG:
	akF = m.G1
	JY = *(*int32)(unsafe.Add(a, uint32(akF)+uint32(_consts[73])))
	akG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	JZ = *(*int32)(unsafe.Add(a, uint32(akG)+72))
	if JZ == 0 {
		goto nJ
	}
	akH = m.T0[JZ].(func(*base.Module, int32, int32) int32)(m, l0, JY)
	a = m.M
	dq = akH
nK:
	if dq != 0 {
		goto nL
	}
	KS = 451
	goto fS
nJ:
	akI = m.Env.PyObject_GetAttr(m, l0, JY)
	a = m.M
	dq = akI
	goto nK
nL:
	akJ = m.G26
	if dq == akJ {
		goto fT
	}
	akK = m.G14
	if dq == akK {
		goto fT
	}
	akL = m.G5
	if dq != akL {
		goto nM
	}
fT:
	akM = m.G26
	J2 = base.B2i32(dq == akM)
nN:
	J3 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < J3 {
		goto fU
	}
	J4 = J3 + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = J4
	if J4 != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
fU:
	if J2 == 0 {
		goto nO
	}
	ph = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ph
	J5 = 452
	akN = m.G1
	akO = *(*int32)(unsafe.Add(a, uint32(akN)+uint32(_consts[63])))
	eE = Fn5692(m, akO)
	a = m.M
	if eE != 0 {
		goto nP
	}
	ab = g
	ac = f
	ad = J5
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = G
	aq = F
	ar = E
	as = N
	at = O
	au = P
	av = Q
	aw = R
	ax = S
	ay = U
	az = T
	aA = J
	aB = L
	aC = K
	aD = n
	aE = bJ
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = ph
	aT = h
	aU = 0
	goto a
nM:
	J0 = 0
	J1 = m.Env.PyObject_IsTrue(m, dq)
	a = m.M
	if J0 <= J1 {
		J2 = J1
		goto nN
	}
	KT = dq
	KU = 451
	KV = J0
	goto fR
fV:
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	bK = Kr
	goto C
nO:
	pl = m.Env.PyDict_New(m)
	a = m.M
	if pl != 0 {
		goto nQ
	}
	KS = 459
	goto fS
nP:
	akP = m.G1
	J6 = *(*int32)(unsafe.Add(a, uint32(akP)+uint32(_consts[73])))
	akQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J7 = *(*int32)(unsafe.Add(a, uint32(akQ)+72))
	if J7 == 0 {
		goto nR
	}
	akR = m.T0[J7].(func(*base.Module, int32, int32) int32)(m, l0, J6)
	a = m.M
	hF = akR
nS:
	if hF != 0 {
		goto nT
	}
	ab = g
	ac = f
	ad = 453
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = G
	aq = F
	ar = E
	as = N
	at = O
	au = P
	av = Q
	aw = R
	ax = S
	ay = U
	az = T
	aA = J
	aB = L
	aC = K
	aD = n
	aE = bJ
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = ph
	aT = h
	aU = eE
	goto a
nR:
	akS = m.Env.PyObject_GetAttr(m, l0, J6)
	a = m.M
	hF = akS
	goto nS
nT:
	akT = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	akU = m.G32
	if akT == akU {
		goto nU
	}
	pi = -2147483648
	pj = fx
	fF = eE
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hF
	akV = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = akV
	akW = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(akW)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = mu
	if mu != 0 {
		goto nV
	}
	Kl = hF
	Km = fF
nW:
	ps = Kl
	pt = J5
	pu = L
	pv = K
	pw = n
	px = bJ
	py = ph
	pz = Km
	goto S
nU:
	t0 = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = t0
	mt = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	J8 = *(*int32)(unsafe.Add(a, uint32(t0)))
	if 1073741823 < J8 {
		goto nX
	}
	*(*int32)(unsafe.Add(a, uint32(t0))) = J8 + 1
nX:
	J9 = *(*int32)(unsafe.Add(a, uint32(mt)))
	if 1073741823 < J9 {
		goto nY
	}
	*(*int32)(unsafe.Add(a, uint32(mt))) = J9 + 1
nY:
	t1 = 1
	t2 = b + 160
	Ka = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < Ka {
		pi = t1
		pj = t2
		fF = mt
		goto b3
	}
	Kb = Ka + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = Kb
	if Kb != 0 {
		pi = t1
		pj = t2
		fF = mt
		goto b3
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
	pi = t1
	pj = t2
	fF = mt
	goto b3
nZ:
	Kn = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < Kn {
		bK = pk
		goto C
	}
	Ko = Kn + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Ko
	if Ko == 0 {
		Kr = pk
		goto fV
	}
	bK = pk
	goto C
nV:
	Kc = *(*int32)(unsafe.Add(a, uint32(mu)))
	if 1073741823 < Kc {
		Kd = mu
		goto n0
	}
	*(*int32)(unsafe.Add(a, uint32(mu))) = Kc + 1
	akX = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Kd = akX
n0:
	pk = m.Env.PyObject_Vectorcall(m, fF, pj, pi, Kd)
	a = m.M
	akY = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn5678(m, akY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	Ke = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < Ke {
		goto fW
	}
	Kf = Ke + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = Kf
	if Kf != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
fW:
	t3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Kg = *(*int32)(unsafe.Add(a, uint32(t3)))
	if 1073741823 < Kg {
		goto fX
	}
	Kh = Kg + -1
	*(*int32)(unsafe.Add(a, uint32(t3))) = Kh
	if Kh != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, t3)
	a = m.M
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	Ki = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < Ki {
		goto fY
	}
	Kj = Ki + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = Kj
	if Kj != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
fY:
	if pk != 0 {
		goto nZ
	}
	Kk = 0
	Kl = Kk
	Km = Kk
	goto nW
nQ:
	Kp = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < Kp {
		bK = pl
		goto C
	}
	Kq = Kp + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Kq
	if Kq != 0 {
		bK = pl
		goto C
	}
	Kr = pl
	goto fV
nI:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mv
	Ku = m.G1
	akZ = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = akZ
	ak0 = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = mw
	dJ = m.Env.PyObject_VectorcallMethod(m, ak0, b+160, int32(-2147483645), int32(0))
	a = m.M
	Fn5678(m, mv)
	a = m.M
	Kv = *(*int32)(unsafe.Add(a, uint32(mw)))
	if 1073741823 < Kv {
		goto fZ
	}
	Kw = Kv + -1
	*(*int32)(unsafe.Add(a, uint32(mw))) = Kw
	if Kw != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, mw)
	a = m.M
fZ:
	if dJ == 0 {
		goto f0
	}
	Kx = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < Kx {
		goto n1
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = Kx + 1
n1:
	mx = m.Env.PyDict_New(m)
	a = m.M
	if mx != 0 {
		goto n2
	}
	kR = b
	kS = g
	kT = f
	kU = 461
	kV = q
	kW = C
	kX = D
	kY = d
	kZ = e
	k0 = c
	k1 = l
	k2 = i
	k3 = H
	k4 = I
	k5 = j
	k6 = G
	k7 = F
	k8 = E
	k9 = N
	la = O
	lb = P
	lc = Q
	ld = R
	le = S
	lf = U
	lg = T
	lh = J
	li = L
	lj = K
	lk = n
	ll = bK
	lm = o
	ln = r
	lo = s
	lp = t
	lq = u
	lr = v
	ls = w
	lt = x
	lu = y
	lv = z
	lw = A
	lx = B
	ly = p
	lz = dJ
	lA = h
	lB = hE
	lC = 0
	lD = dJ
	goto w
f0:
	ab = g
	ac = f
	ad = Kt
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = G
	aq = F
	ar = E
	as = N
	at = O
	au = P
	av = Q
	aw = R
	ax = S
	ay = U
	az = T
	aA = J
	aB = L
	aC = K
	aD = n
	aE = bK
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = 0
	aT = h
	aU = hE
	goto a
n2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dJ
	ak1 = m.G1
	ak2 = *(*int32)(unsafe.Add(a, uint32(ak1)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = mx
	ak3 = m.Env.PyObject_VectorcallMethod(m, ak2, b+160, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ak3
	Fn5678(m, dJ)
	a = m.M
	Ky = *(*int32)(unsafe.Add(a, uint32(mx)))
	if 1073741823 < Ky {
		goto f1
	}
	Kz = Ky + -1
	*(*int32)(unsafe.Add(a, uint32(mx))) = Kz
	if Kz != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, mx)
	a = m.M
f1:
	KA = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < KA {
		goto f2
	}
	KB = KA + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = KB
	if KB != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
f2:
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if i3 == 0 {
		goto f0
	}
	KC = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < KC {
		goto n3
	}
	*(*int32)(unsafe.Add(a, uint32(i3))) = KC + 1
n3:
	KD = 462
	my = m.Env.PyDict_New(m)
	a = m.M
	if my == 0 {
		ps = i3
		pt = KD
		pu = L
		pv = K
		pw = n
		px = bK
		py = 0
		pz = hE
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i3
	KE = m.G1
	ak4 = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ak4
	ak5 = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = my
	ak6 = m.Env.PyObject_VectorcallMethod(m, ak5, b+160, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ak6
	Fn5678(m, i3)
	a = m.M
	KF = *(*int32)(unsafe.Add(a, uint32(my)))
	if 1073741823 < KF {
		goto f3
	}
	KG = KF + -1
	*(*int32)(unsafe.Add(a, uint32(my))) = KG
	if KG != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, my)
	a = m.M
f3:
	t4 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	KH = *(*int32)(unsafe.Add(a, uint32(t4)))
	if 1073741823 < KH {
		goto f4
	}
	KI = KH + -1
	*(*int32)(unsafe.Add(a, uint32(t4))) = KI
	if KI != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, t4)
	a = m.M
f4:
	pm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = pm
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if i4 == pm {
		KR = pm
		goto f5
	}
	KJ = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < KJ {
		goto n4
	}
	*(*int32)(unsafe.Add(a, uint32(i4))) = KJ + 1
n4:
	t5 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = t5
	if t5 != 0 {
		goto n5
	}
	ps = pm
	pt = 463
	pu = L
	pv = K
	pw = n
	px = bK
	py = 0
	pz = i4
	goto S
f5:
	uq = KR
	ur = KD
	us = L
	ut = K
	uu = n
	uv = bK
	goto b0
n5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = t5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i4
	ak7 = m.G1
	ak8 = *(*int32)(unsafe.Add(a, uint32(ak7)+uint32(_consts[27])))
	i5 = m.Env.PyObject_VectorcallMethod(m, ak8, b+160, int32(-2147483645), int32(0))
	a = m.M
	Fn5678(m, i4)
	a = m.M
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	KK = *(*int32)(unsafe.Add(a, uint32(t6)))
	if 1073741823 < KK {
		goto f6
	}
	KL = KK + -1
	*(*int32)(unsafe.Add(a, uint32(t6))) = KL
	if KL != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, t6)
	a = m.M
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	KM = *(*int32)(unsafe.Add(a, uint32(t7)))
	if 1073741823 < KM {
		goto f7
	}
	KN = KM + -1
	*(*int32)(unsafe.Add(a, uint32(t7))) = KN
	if KN != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, t7)
	a = m.M
f7:
	t8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = t8
	if i5 == t8 {
		KR = t8
		goto f5
	}
	KO = 0
	ak9 = m.G1
	ala = *(*int32)(unsafe.Add(a, uint32(ak9)+uint32(_consts[76])))
	alb = m.Env.PyObject_SetItem(m, i5, ala, bK)
	a = m.M
	if !(KO <= alb) {
		qu = i5
		qv = KO
		qw = 464
		qx = bK
		goto I
	}
	KP = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < KP {
		uP = bK
		goto bX
	}
	KQ = KP + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = KQ
	if KQ != 0 {
		bc = K
		bd = n
		be = bK
		bf = L
		bg = J
		goto n
	}
	uG = i5
	uH = K
	uI = n
	uJ = bK
	uK = L
	uL = J
	goto bZ
fG:
	uf = 0
	alL = m.G1
	alM = *(*int32)(unsafe.Add(a, uint32(alL)+uint32(_consts[77])))
	alN = m.Env.PyDict_SetItem(m, bl, alM, bj)
	a = m.M
	if uf <= alN {
		goto n6
	}
	LV = 444
	LW = dr
	LX = uf
	goto fC
no:
	ale = m.G1
	K0 = *(*int32)(unsafe.Add(a, uint32(ale)+uint32(_consts[64])))
	alf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K1 = *(*int32)(unsafe.Add(a, uint32(alf)+72))
	if K1 == 0 {
		goto n7
	}
	alg = m.T0[K1].(func(*base.Module, int32, int32) int32)(m, l0, K0)
	a = m.M
	hG = alg
n8:
	if hG != 0 {
		goto n9
	}
	ab = g
	ac = f
	ad = 433
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = G
	aq = F
	ar = E
	as = N
	at = O
	au = P
	av = Q
	aw = R
	ax = S
	ay = U
	az = T
	aA = J
	aB = bj
	aC = bl
	aD = n
	aE = k
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = po
	aT = h
	aU = eF
	goto a
n7:
	alh = m.Env.PyObject_GetAttr(m, l0, K0)
	a = m.M
	hG = alh
	goto n8
n9:
	ali = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	alj = m.G32
	if ali == alj {
		goto oa
	}
	fG = eF
	pp = -2147483648
	pq = fx
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hG
	alk = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = alk
	all = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(all)+uint32(_consts[74])))
	if hH != 0 {
		goto ob
	}
	Le = fG
	Lf = hG
oc:
	kR = b
	kS = g
	kT = f
	kU = KZ
	kV = q
	kW = C
	kX = D
	kY = d
	kZ = e
	k0 = c
	k1 = l
	k2 = i
	k3 = H
	k4 = I
	k5 = j
	k6 = G
	k7 = F
	k8 = E
	k9 = N
	la = O
	lb = P
	lc = Q
	ld = R
	le = S
	lf = U
	lg = T
	lh = J
	li = bj
	lj = bl
	lk = n
	ll = k
	lm = o
	ln = r
	lo = s
	lp = t
	lq = u
	lr = v
	ls = w
	lt = x
	lu = y
	lv = z
	lw = A
	lx = B
	ly = p
	lz = po
	lA = h
	lB = Le
	lC = 0
	lD = Lf
	goto w
oa:
	t9 = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = t9
	mz = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	K2 = *(*int32)(unsafe.Add(a, uint32(t9)))
	if 1073741823 < K2 {
		goto od
	}
	*(*int32)(unsafe.Add(a, uint32(t9))) = K2 + 1
od:
	K3 = *(*int32)(unsafe.Add(a, uint32(mz)))
	if 1073741823 < K3 {
		goto oe
	}
	*(*int32)(unsafe.Add(a, uint32(mz))) = K3 + 1
oe:
	ua = 1
	ub = b + 160
	K4 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < K4 {
		fG = mz
		pp = ua
		pq = ub
		goto b4
	}
	K5 = K4 + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = K5
	if K5 != 0 {
		fG = mz
		pp = ua
		pq = ub
		goto b4
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
	fG = mz
	pp = ua
	pq = ub
	goto b4
of:
	Fn5678(m, n)
	a = m.M
	hI = m.Env.PyList_New(m, int32(1))
	a = m.M
	if hI != 0 {
		goto og
	}
	LT = 438
	goto fD
ob:
	K6 = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < K6 {
		goto oh
	}
	*(*int32)(unsafe.Add(a, uint32(hH))) = K6 + 1
oh:
	i6 = m.Env.PyObject_Vectorcall(m, fG, pq, pp, hH)
	a = m.M
	alm = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn5678(m, alm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	K7 = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < K7 {
		goto f8
	}
	K8 = K7 + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = K8
	if K8 != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
f8:
	K9 = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < K9 {
		goto f9
	}
	La = K9 + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = La
	if La != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
f9:
	Lb = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < Lb {
		goto ga
	}
	Lc = Lb + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = Lc
	if Lc != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
ga:
	if i6 != 0 {
		goto of
	}
	Ld = 0
	Le = Ld
	Lf = Ld
	goto oc
og:
	aln = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(aln)+uint32(_consts[78])))
	Lg = *(*int32)(unsafe.Add(a, uint32(uc)))
	if 1073741823 < Lg {
		Lh = uc
		goto oi
	}
	*(*int32)(unsafe.Add(a, uint32(uc))) = Lg + 1
	alo = m.G1
	alp = *(*int32)(unsafe.Add(a, uint32(alo)+uint32(_consts[78])))
	Lh = alp
oi:
	alq = *(*int32)(unsafe.Add(a, uint32(hI)+12))
	*(*int32)(unsafe.Add(a, uint32(alq))) = Lh
	Li = 0
	alr = m.G1
	als = *(*int32)(unsafe.Add(a, uint32(alr)+uint32(_consts[36])))
	alt = m.Env.PyObject_SetItem(m, bj, als, hI)
	a = m.M
	if !(Li <= alt) {
		mB = hI
		mC = Li
		mD = 438
		goto B
	}
	Lj = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < Lj {
		goto gb
	}
	Lk = Lj + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = Lk
	if Lk != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
gb:
	cP = m.Env.PyDict_New(m)
	a = m.M
	if cP == 0 {
		LT = 440
		goto fD
	}
	Ll = 0
	ud = 440
	Lm = m.G1
	alu = *(*int32)(unsafe.Add(a, uint32(Lm)+uint32(_consts[69])))
	alv = *(*int32)(unsafe.Add(a, uint32(Lm)+uint32(_consts[70])))
	alw = m.Env.PyDict_SetItem(m, cP, alu, alv)
	a = m.M
	if alw < Ll {
		mB = cP
		mC = Ll
		mD = ud
		goto B
	}
	Ln = 0
	Lo = m.G1
	alx = *(*int32)(unsafe.Add(a, uint32(Lo)+uint32(_consts[79])))
	aly = *(*int32)(unsafe.Add(a, uint32(Lo)+uint32(_consts[80])))
	alz = m.Env.PyDict_SetItem(m, cP, alx, aly)
	a = m.M
	if alz < Ln {
		mB = cP
		mC = Ln
		mD = ud
		goto B
	}
	ue = 0
	alA = m.G1
	alB = *(*int32)(unsafe.Add(a, uint32(alA)+uint32(_consts[81])))
	alC = m.Env.PyDict_SetItem(m, cP, alB, i6)
	a = m.M
	if alC < ue {
		mB = cP
		mC = ue
		mD = ud
		goto B
	}
	Lp = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	alD = m.G9
	alE = m.G1
	Lq = *(*int32)(unsafe.Add(a, uint32(alE)+uint32(_consts[82])))
	if Lp == alD {
		goto oj
	}
	alF = m.G10
	if Lp != alF {
		goto ok
	}
oj:
	alG = Fn5809(m, bj, Lq)
	a = m.M
	hJ = alG
ol:
	Lr = 439
	if hJ == 0 {
		mB = cP
		mC = ue
		mD = Lr
		goto B
	}
	Ls = 0
	alI = m.G1
	alJ = *(*int32)(unsafe.Add(a, uint32(alI)+uint32(_consts[78])))
	alK = m.Env.PyObject_SetItem(m, hJ, alJ, cP)
	a = m.M
	if Ls <= alK {
		goto om
	}
	yc = b
	yd = cP
	ye = Ls
	yf = f
	yg = Lr
	yh = q
	yi = C
	yj = D
	yk = d
	yl = e
	ym = c
	yn = l
	yo = g
	yp = E
	yq = N
	yr = O
	ys = P
	yt = Q
	yu = R
	yv = bl
	yw = i6
	yx = k
	yy = r
	yz = s
	yA = t
	yB = u
	yC = v
	yD = w
	yE = x
	yF = y
	yG = z
	yH = A
	yI = B
	yJ = p
	yK = o
	yL = h
	yM = hJ
	yN = cS
	yO = bj
	yP = J
	yQ = T
	yR = U
	yS = S
	yT = F
	yU = G
	yV = j
	yW = I
	yX = H
	yY = i
	goto aU
ok:
	alH = m.Env.PyObject_GetItem(m, bj, Lq)
	a = m.M
	hJ = alH
	goto ol
om:
	Lt = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < Lt {
		goto gc
	}
	Lu = Lt + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = Lu
	if Lu != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
gc:
	Lv = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < Lv {
		goto gd
	}
	Lw = Lv + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = Lw
	if Lw != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
gd:
	dr = i6
	goto fG
n6:
	mA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Lx = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < Lx {
		goto on
	}
	*(*int32)(unsafe.Add(a, uint32(mA))) = Lx + 1
on:
	ug = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ug
	uh = 445
	if ug == 0 {
		ab = g
		ac = f
		ad = uh
		ae = q
		af = C
		ag = D
		ah = d
		ai = e
		aj = c
		ak = l
		al = i
		am = H
		an = I
		ao = j
		ap = G
		aq = F
		ar = E
		as = N
		at = O
		au = P
		av = Q
		aw = R
		ax = S
		ay = U
		az = T
		aA = J
		aB = bj
		aC = bl
		aD = dr
		aE = k
		aF = o
		aG = r
		aH = s
		aI = t
		aJ = u
		aK = v
		aL = w
		aM = x
		aN = y
		aO = z
		aP = A
		aQ = B
		aR = p
		aS = mA
		aT = h
		aU = uf
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mA
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ug
	Ly = m.G1
	alO = *(*int32)(unsafe.Add(a, uint32(Ly)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = alO
	alP = *(*int32)(unsafe.Add(a, uint32(Ly)+uint32(_consts[27])))
	alQ = m.Env.PyObject_VectorcallMethod(m, alP, b+160, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = alQ
	Fn5678(m, mA)
	a = m.M
	ui = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Lz = *(*int32)(unsafe.Add(a, uint32(ui)))
	if 1073741823 < Lz {
		goto ge
	}
	LA = Lz + -1
	*(*int32)(unsafe.Add(a, uint32(ui))) = LA
	if LA != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, ui)
	a = m.M
ge:
	uj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = uj
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if i7 == 0 {
		ab = g
		ac = f
		ad = uh
		ae = q
		af = C
		ag = D
		ah = d
		ai = e
		aj = c
		ak = l
		al = i
		am = H
		an = I
		ao = j
		ap = G
		aq = F
		ar = E
		as = N
		at = O
		au = P
		av = Q
		aw = R
		ax = S
		ay = U
		az = T
		aA = J
		aB = bj
		aC = bl
		aD = dr
		aE = k
		aF = o
		aG = r
		aH = s
		aI = t
		aJ = u
		aK = v
		aL = w
		aM = x
		aN = y
		aO = z
		aP = A
		aQ = B
		aR = p
		aS = 0
		aT = h
		aU = uj
		goto a
	}
	LB = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < LB {
		goto oo
	}
	*(*int32)(unsafe.Add(a, uint32(i7))) = LB + 1
oo:
	uk = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = uk
	if uk == 0 {
		LC = 0
		kR = b
		kS = g
		kT = f
		kU = 446
		kV = q
		kW = C
		kX = D
		kY = d
		kZ = e
		k0 = c
		k1 = l
		k2 = i
		k3 = H
		k4 = I
		k5 = j
		k6 = G
		k7 = F
		k8 = E
		k9 = N
		la = O
		lb = P
		lc = Q
		ld = R
		le = S
		lf = U
		lg = T
		lh = J
		li = bj
		lj = bl
		lk = dr
		ll = k
		lm = o
		ln = r
		lo = s
		lp = t
		lq = u
		lr = v
		ls = w
		lt = x
		lu = y
		lv = z
		lw = A
		lx = B
		ly = p
		lz = LC
		lA = h
		lB = uj
		lC = LC
		lD = i7
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = uk
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i7
	alR = m.G1
	alS = *(*int32)(unsafe.Add(a, uint32(alR)+uint32(_consts[27])))
	dK = m.Env.PyObject_VectorcallMethod(m, alS, b+160, int32(-2147483645), int32(0))
	a = m.M
	Fn5678(m, i7)
	a = m.M
	ul = *(*int32)(unsafe.Add(a, uint32(b)+204))
	LD = *(*int32)(unsafe.Add(a, uint32(ul)))
	if 1073741823 < LD {
		goto gf
	}
	LE = LD + -1
	*(*int32)(unsafe.Add(a, uint32(ul))) = LE
	if LE != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, ul)
	a = m.M
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	um = *(*int32)(unsafe.Add(a, uint32(b)+200))
	LF = *(*int32)(unsafe.Add(a, uint32(um)))
	if 1073741823 < LF {
		goto gg
	}
	LG = LF + -1
	*(*int32)(unsafe.Add(a, uint32(um))) = LG
	if LG != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, um)
	a = m.M
gg:
	un = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = un
	if dK == un {
		LR = uh
		goto gh
	}
	LH = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < LH {
		goto op
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = LH + 1
op:
	uo = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = uo
	LI = 447
	if uo != 0 {
		goto oq
	}
	pr = 0
	c8 = b
	dO = g
	c9 = dK
	dP = f
	fw = LI
	dQ = q
	dR = C
	dS = D
	dT = d
	dU = e
	dV = c
	dW = l
	dX = i
	dY = H
	dZ = I
	d0 = j
	d1 = G
	d2 = F
	d3 = E
	d4 = N
	d5 = O
	d6 = P
	d7 = Q
	d8 = R
	d9 = S
	ea = U
	eb = T
	ec = J
	ed = bj
	ee = bl
	ef = dr
	eg = k
	eh = o
	ei = r
	ej = s
	ek = t
	el = u
	em = v
	en = w
	eo = x
	ep = y
	eq = z
	er = A
	es = B
	et = p
	da = pr
	db = h
	dc = dK
	dd = pr
	de = pr
	df = pr
	goto e
gh:
	uq = un
	ur = LR
	us = bj
	ut = bl
	uu = dr
	uv = k
	goto b0
oq:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = uo
	LJ = m.G1
	alT = *(*int32)(unsafe.Add(a, uint32(LJ)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = alT
	alU = *(*int32)(unsafe.Add(a, uint32(LJ)+uint32(_consts[27])))
	i8 = m.Env.PyObject_VectorcallMethod(m, alU, b+160, int32(-2147483645), int32(0))
	a = m.M
	Fn5678(m, dK)
	a = m.M
	up = *(*int32)(unsafe.Add(a, uint32(b)+200))
	LK = *(*int32)(unsafe.Add(a, uint32(up)))
	if 1073741823 < LK {
		goto gi
	}
	LL = LK + -1
	*(*int32)(unsafe.Add(a, uint32(up))) = LL
	if LL != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, up)
	a = m.M
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	LM = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < LM {
		goto gj
	}
	LN = LM + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = LN
	if LN != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
gj:
	if i8 == 0 {
		LR = LI
		goto gh
	}
	LO = 0
	alV = m.G1
	alW = *(*int32)(unsafe.Add(a, uint32(alV)+uint32(_consts[83])))
	alX = m.Env.PyObject_SetItem(m, i8, alW, bl)
	a = m.M
	if !(LO <= alX) {
		eQ = i8
		eR = LO
		eS = 447
		eT = d
		eU = e
		eV = c
		eW = l
		eX = g
		eY = E
		eZ = N
		e0 = O
		e1 = P
		e2 = Q
		e3 = R
		e4 = bl
		e5 = dr
		e6 = k
		e7 = r
		e8 = s
		e9 = t
		fa = u
		fb = v
		fc = w
		fd = x
		fe = y
		ff = z
		fg = A
		fh = B
		fi = p
		fj = o
		fk = h
		fl = bj
		fm = J
		fn = T
		fo = U
		fp = S
		fq = F
		fr = G
		fs = j
		ft = I
		fu = H
		fv = i
		goto d
	}
	LP = *(*int32)(unsafe.Add(a, uint32(i8)))
	if !(LP <= 1073741823) {
		bc = bl
		bd = dr
		be = k
		bf = bj
		bg = J
		goto n
	}
	LQ = LP + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = LQ
	if LQ == 0 {
		uG = i8
		uH = bl
		uI = dr
		uJ = k
		uK = bj
		uL = J
		goto bZ
	}
	bc = bl
	bd = dr
	be = k
	bf = bj
	bg = J
	goto n
gk:
	uE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = uE
	Mz = *(*int32)(unsafe.Add(a, uint32(uE)))
	if 1073741823 < Mz {
		goto or
	}
	*(*int32)(unsafe.Add(a, uint32(uE))) = Mz + 1
or:
	uF = 425
	mF = m.Env.PyDict_New(m)
	a = m.M
	if mF == 0 {
		m5 = uF
		m6 = K
		m7 = n
		m8 = k
		m9 = ds
		na = br
		goto A
	}
	ame = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ame
	MA = m.G1
	amf = *(*int32)(unsafe.Add(a, uint32(MA)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = amf
	amg = *(*int32)(unsafe.Add(a, uint32(MA)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = mF
	MB = 0
	dL = m.Env.PyObject_VectorcallMethod(m, amg, b+160, int32(-2147483645), MB)
	a = m.M
	amh = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn5678(m, amh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = MB
	MC = *(*int32)(unsafe.Add(a, uint32(mF)))
	if 1073741823 < MC {
		goto gl
	}
	MD = MC + -1
	*(*int32)(unsafe.Add(a, uint32(mF))) = MD
	if MD != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, mF)
	a = m.M
gl:
	if dL == 0 {
		m5 = uF
		m6 = K
		m7 = n
		m8 = k
		m9 = ds
		na = br
		goto A
	}
	ME = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < ME {
		goto os
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = ME + 1
os:
	mG = m.Env.PyDict_New(m)
	a = m.M
	if mG != 0 {
		goto ot
	}
	js = 426
	jt = j
	ju = G
	jv = F
	jw = E
	jx = N
	jy = O
	jz = P
	jA = Q
	jB = R
	jC = S
	jD = U
	jE = T
	jF = br
	jG = ds
	jH = K
	jI = n
	jJ = k
	jK = o
	jL = r
	jM = s
	jN = t
	jO = u
	jP = v
	jQ = w
	jR = x
	jS = y
	jT = z
	jU = A
	jV = B
	jW = p
	jX = dL
	jY = dL
	jZ = bR
	goto r
m9:
	ja = m.Env.PyDict_New(m)
	a = m.M
	if ja != 0 {
		goto ou
	}
	pD = 424
	goto R
na:
	al3 = m.Env.PyObject_GetAttr(m, l0, Mg)
	a = m.M
	hK = al3
	goto nb
nc:
	ux = *(*int32)(unsafe.Add(a, uint32(b)+200))
	al4 = *(*int32)(unsafe.Add(a, uint32(ux)+4))
	al5 = m.G32
	if al4 == al5 {
		goto ov
	}
	pA = fx
	i9 = 0
	pB = -2147483648
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hK
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i9
	al6 = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(al6)+uint32(_consts[74])))
	if hL != 0 {
		goto ow
	}
	Mt = hK
	Mu = i9
ox:
	gH = g
	gI = f
	gJ = Mf
	gK = q
	gL = C
	gM = D
	gN = d
	gO = e
	gP = c
	gQ = l
	gR = i
	gS = H
	gT = I
	gU = j
	gV = G
	gW = F
	gX = E
	gY = N
	gZ = O
	g0 = P
	g1 = Q
	g2 = R
	g3 = S
	g4 = U
	g5 = T
	g6 = br
	g7 = L
	g8 = K
	g9 = n
	ha = k
	hb = o
	hc = r
	hd = s
	he = t
	hf = u
	hg = v
	hh = w
	hi = x
	hj = y
	hk = z
	hl = A
	hm = B
	hn = p
	ho = Mt
	hp = h
	hq = Mu
	hr = 0
	goto j
ov:
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+8))
	mE = *(*int32)(unsafe.Add(a, uint32(ux)+12))
	Mi = *(*int32)(unsafe.Add(a, uint32(mE)))
	if 1073741823 < Mi {
		goto oy
	}
	*(*int32)(unsafe.Add(a, uint32(mE))) = Mi + 1
oy:
	Mj = *(*int32)(unsafe.Add(a, uint32(uy)))
	if 1073741823 < Mj {
		goto oz
	}
	*(*int32)(unsafe.Add(a, uint32(uy))) = Mj + 1
oz:
	uz = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = uy
	uA = 1
	uB = b + 160
	Mk = *(*int32)(unsafe.Add(a, uint32(uz)))
	if 1073741823 < Mk {
		pA = uB
		i9 = mE
		pB = uA
		goto b5
	}
	Ml = Mk + -1
	*(*int32)(unsafe.Add(a, uint32(uz))) = Ml
	if Ml != 0 {
		pA = uB
		i9 = mE
		pB = uA
		goto b5
	}
	m.Env.X_Py_Dealloc(m, uz)
	a = m.M
	pA = uB
	i9 = mE
	pB = uA
	goto b5
oA:
	Fn5678(m, L)
	a = m.M
	Mv = 0
	al8 = m.G1
	al9 = *(*int32)(unsafe.Add(a, uint32(al8)+uint32(_consts[77])))
	ama = m.Env.PyDict_SetItem(m, br, al9, pC)
	a = m.M
	if Mv <= ama {
		ds = pC
		goto gk
	}
	ab = g
	ac = f
	ad = 422
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = G
	aq = F
	ar = E
	as = N
	at = O
	au = P
	av = Q
	aw = R
	ax = S
	ay = U
	az = T
	aA = br
	aB = pC
	aC = K
	aD = n
	aE = k
	aF = o
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = 0
	aT = h
	aU = Mv
	goto a
ow:
	Mm = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < Mm {
		goto oB
	}
	*(*int32)(unsafe.Add(a, uint32(hL))) = Mm + 1
oB:
	al7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	pC = m.Env.PyObject_Vectorcall(m, al7, pA, pB, hL)
	a = m.M
	Fn5678(m, i9)
	a = m.M
	Mn = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < Mn {
		goto gm
	}
	Mo = Mn + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = Mo
	if Mo != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
gm:
	Mp = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < Mp {
		goto gn
	}
	Mq = Mp + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = Mq
	if Mq != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
gn:
	uC = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Mr = *(*int32)(unsafe.Add(a, uint32(uC)))
	if 1073741823 < Mr {
		goto gp
	}
	Ms = Mr + -1
	*(*int32)(unsafe.Add(a, uint32(uC))) = Ms
	if Ms != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, uC)
	a = m.M
gp:
	uD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = uD
	if pC != 0 {
		goto oA
	}
	Mt = uD
	Mu = uD
	goto ox
ou:
	Mw = 0
	amb = m.G1
	amc = *(*int32)(unsafe.Add(a, uint32(amb)+uint32(_consts[77])))
	amd = m.Env.PyDict_SetItem(m, br, amc, ja)
	a = m.M
	if !(Mw <= amd) {
		VI = ja
		VJ = Mw
		VK = 424
		VL = E
		VM = N
		VN = O
		VO = P
		VP = Q
		VQ = R
		VR = k
		VS = br
		VT = T
		VU = U
		VV = S
		VW = F
		VX = G
		VY = j
		VZ = I
		V0 = H
		goto dp
	}
	Mx = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < Mx {
		goto gq
	}
	My = Mx + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = My
	if My != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
gq:
	ds = L
	goto gk
ot:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dL
	ami = m.G1
	amj = *(*int32)(unsafe.Add(a, uint32(ami)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = mG
	fH = m.Env.PyObject_VectorcallMethod(m, amj, b+160, int32(-2147483645), int32(0))
	a = m.M
	Fn5678(m, dL)
	a = m.M
	MF = *(*int32)(unsafe.Add(a, uint32(mG)))
	if 1073741823 < MF {
		goto gr
	}
	MG = MF + -1
	*(*int32)(unsafe.Add(a, uint32(mG))) = MG
	if MG != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, mG)
	a = m.M
gr:
	MH = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < MH {
		goto gs
	}
	MI = MH + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = MI
	if MI != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
gs:
	if fH == 0 {
		m5 = uF
		m6 = K
		m7 = n
		m8 = k
		m9 = ds
		na = br
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fH
	MJ = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < MJ {
		goto oC
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = MJ + 1
oC:
	MK = 427
	mH = m.Env.PyDict_New(m)
	a = m.M
	if mH == 0 {
		ML = 0
		TY = MK
		TZ = N
		T1 = O
		T2 = P
		T3 = Q
		T4 = R
		T5 = S
		T6 = U
		T7 = T
		T8 = br
		T9 = ds
		Ua = ML
		Ub = ML
		Uc = fH
		Ud = bR
		goto dE
	}
	amk = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = amk
	MM = m.G1
	aml = *(*int32)(unsafe.Add(a, uint32(MM)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aml
	amm = *(*int32)(unsafe.Add(a, uint32(MM)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = mH
	MN = 0
	jb = m.Env.PyObject_VectorcallMethod(m, amm, b+160, int32(-2147483645), MN)
	a = m.M
	amn = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn5678(m, amn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = MN
	MO = *(*int32)(unsafe.Add(a, uint32(mH)))
	if 1073741823 < MO {
		goto gt
	}
	MP = MO + -1
	*(*int32)(unsafe.Add(a, uint32(mH))) = MP
	if MP != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, mH)
	a = m.M
gt:
	MQ = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < MQ {
		goto gu
	}
	MR = MQ + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = MR
	if MR != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
gu:
	if jb == 0 {
		m5 = MK
		m6 = K
		m7 = n
		m8 = k
		m9 = ds
		na = br
		goto A
	}
	MS = 0
	amo = m.G1
	amp = *(*int32)(unsafe.Add(a, uint32(amo)+uint32(_consts[84])))
	amq = m.Env.PyObject_SetItem(m, jb, amp, br)
	a = m.M
	if !(MS <= amq) {
		eQ = jb
		eR = MS
		eS = 427
		eT = d
		eU = e
		eV = c
		eW = l
		eX = g
		eY = E
		eZ = N
		e0 = O
		e1 = P
		e2 = Q
		e3 = R
		e4 = K
		e5 = n
		e6 = k
		e7 = r
		e8 = s
		e9 = t
		fa = u
		fb = v
		fc = w
		fd = x
		fe = y
		ff = z
		fg = A
		fh = B
		fi = p
		fj = o
		fk = h
		fl = ds
		fm = br
		fn = T
		fo = U
		fp = S
		fq = F
		fr = G
		fs = j
		ft = I
		fu = H
		fv = i
		goto d
	}
	MT = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < MT {
		bc = K
		bd = n
		be = k
		bf = ds
		bg = br
		goto n
	}
	MU = MT + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = MU
	if MU != 0 {
		bc = K
		bd = n
		be = k
		bf = ds
		bg = br
		goto n
	}
	uG = jb
	uH = K
	uI = n
	uJ = k
	uK = ds
	uL = br
	goto bZ
m2:
	amu = m.Env.PyObject_GetAttr(m, l0, M3)
	a = m.M
	dt = amu
	goto m3
m4:
	amv = m.G26
	if dt == amv {
		goto gv
	}
	amw = m.G14
	if dt == amw {
		goto gv
	}
	amx = m.G5
	if dt != amx {
		goto oD
	}
gv:
	amy = m.G26
	M7 = base.B2i32(dt == amy)
oE:
	M8 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < M8 {
		goto gw
	}
	M9 = M8 + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = M9
	if M9 != 0 {
		goto gw
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
gw:
	if M7 == 0 {
		bT = o
		bU = r
		bV = s
		bW = t
		bX = u
		bY = v
		bZ = w
		b0 = x
		b1 = y
		b2 = z
		b3 = A
		b4 = B
		goto gx
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = uQ
	Na = *(*int32)(unsafe.Add(a, uint32(uQ)))
	if 1073741823 < Na {
		goto oF
	}
	*(*int32)(unsafe.Add(a, uint32(uQ))) = Na + 1
oF:
	uR = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = uR
	Nb = 466
	if uR != 0 {
		goto oG
	}
	f9 = Nb
	ga = j
	gb = G
	gc = F
	gd = E
	ge = N
	gf = O
	gg = P
	gh = Q
	gi = R
	gj = S
	gk = U
	gl = T
	gm = bg
	gn = bf
	gp = bc
	gq = bd
	gr = be
	gs = o
	gt = r
	gu = s
	gv = t
	gw = u
	gx = v
	gy = w
	gz = x
	gA = y
	gB = z
	gC = A
	gD = B
	gE = p
	gF = bR
	goto f
oD:
	M5 = 0
	M6 = m.Env.PyObject_IsTrue(m, dt)
	a = m.M
	if M5 <= M6 {
		M7 = M6
		goto oE
	}
	pF = 0
	b6 = g
	b7 = dt
	b8 = pF
	b9 = 465
	ca = c
	cb = l
	cc = E
	cd = N
	ce = O
	cf = P
	cg = Q
	ch = R
	ci = bc
	cj = bd
	ck = be
	cl = r
	cm = s
	cn = t
	co = u
	cp = v
	cq = w
	cr = x
	cs = y
	ct = z
	cu = A
	cv = B
	cw = p
	cx = o
	cy = h
	cz = pF
	cA = pF
	cB = M5
	cC = pF
	cD = bf
	cE = bg
	cF = T
	cG = U
	cH = S
	cI = F
	cJ = G
	cK = j
	cL = I
	cM = H
	cN = i
	goto b
gx:
	apK = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(apK)+uint32(_consts[85])))
	RN = *(*int32)(unsafe.Add(a, uint32(vT)))
	if 1073741823 < RN {
		bM = vT
		goto oH
	}
	*(*int32)(unsafe.Add(a, uint32(vT))) = RN + 1
	apL = m.G1
	apM = *(*int32)(unsafe.Add(a, uint32(apL)+uint32(_consts[85])))
	bM = apM
oH:
	Fn5678(m, p)
	a = m.M
	apN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if apN != 0 {
		goto gy
	}
	apO = m.G1
	RO = *(*int32)(unsafe.Add(a, uint32(apO)+uint32(_consts[33])))
	apP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	RP = *(*int32)(unsafe.Add(a, uint32(apP)+72))
	if RP == 0 {
		goto oI
	}
	apQ = m.T0[RP].(func(*base.Module, int32, int32) int32)(m, l0, RO)
	a = m.M
	dw = apQ
oJ:
	if dw != 0 {
		goto oK
	}
	hZ = 510
	h0 = bR
	goto m
oG:
	amz = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = amz
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = uR
	Nc = m.G1
	amA = *(*int32)(unsafe.Add(a, uint32(Nc)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = amA
	amB = *(*int32)(unsafe.Add(a, uint32(Nc)+uint32(_consts[27])))
	Nd = 0
	eG = m.Env.PyObject_VectorcallMethod(m, amB, b+160, int32(-2147483645), Nd)
	a = m.M
	pG = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if pG == Nd {
		goto b6
	}
	Ne = *(*int32)(unsafe.Add(a, uint32(pG)))
	if 1073741823 < Ne {
		goto b6
	}
	Nf = Ne + -1
	*(*int32)(unsafe.Add(a, uint32(pG))) = Nf
	if Nf != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, pG)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	uS = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Ng = *(*int32)(unsafe.Add(a, uint32(uS)))
	if 1073741823 < Ng {
		goto gz
	}
	Nh = Ng + -1
	*(*int32)(unsafe.Add(a, uint32(uS))) = Nh
	if Nh != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, uS)
	a = m.M
gz:
	pH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = pH
	if eG == 0 {
		ab = g
		ac = f
		ad = Nb
		ae = q
		af = C
		ag = D
		ah = d
		ai = e
		aj = c
		ak = l
		al = i
		am = H
		an = I
		ao = j
		ap = G
		aq = F
		ar = E
		as = N
		at = O
		au = P
		av = Q
		aw = R
		ax = S
		ay = U
		az = T
		aA = bg
		aB = bf
		aC = bc
		aD = bd
		aE = be
		aF = o
		aG = r
		aH = s
		aI = t
		aJ = u
		aK = v
		aL = w
		aM = x
		aN = y
		aO = z
		aP = A
		aQ = B
		aR = p
		aS = 0
		aT = h
		aU = pH
		goto a
	}
	if o == 0 {
		goto b7
	}
	Ni = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Ni {
		goto b7
	}
	Nj = Ni + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Nj
	if Nj != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
b7:
	Nk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Nk
	amC = m.G1
	Nl = *(*int32)(unsafe.Add(a, uint32(amC)+uint32(_consts[59])))
	amD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Nm = *(*int32)(unsafe.Add(a, uint32(amD)+72))
	if Nm == Nk {
		goto oL
	}
	amE = m.T0[Nm].(func(*base.Module, int32, int32) int32)(m, l0, Nl)
	a = m.M
	c2 = amE
oM:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c2
	Nn = 470
	if c2 == 0 {
		goto dK
	}
	amG = m.G5
	if c2 != amG {
		goto oN
	}
	No = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = No + 21148
	amH = m.G4
	amI = *(*int32)(unsafe.Add(a, uint32(amH)))
	amJ = m.Env.PyErr_Format(m, amI, No+106228, b+16)
	a = m.M
	Nv = pH
oO:
	ab = g
	ac = f
	ad = Nn
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = G
	aq = F
	ar = E
	as = N
	at = O
	au = P
	av = Q
	aw = R
	ax = S
	ay = U
	az = T
	aA = bg
	aB = bf
	aC = bc
	aD = bd
	aE = be
	aF = eG
	aG = r
	aH = s
	aI = t
	aJ = u
	aK = v
	aL = w
	aM = x
	aN = y
	aO = z
	aP = A
	aQ = B
	aR = p
	aS = 0
	aT = h
	aU = Nv
	goto a
oL:
	amF = m.Env.PyObject_GetAttr(m, l0, Nl)
	a = m.M
	c2 = amF
	goto oM
gA:
	uX = *(*int32)(unsafe.Add(a, uint32(b)+200))
	NC = *(*int32)(unsafe.Add(a, uint32(uX)))
	if 1073741823 < NC {
		goto gB
	}
	ND = NC + -1
	*(*int32)(unsafe.Add(a, uint32(uX))) = ND
	if ND != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, uX)
	a = m.M
gB:
	NE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = NE
	jc = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = NE
	hN = r
	hO = s
	eH = t
	bD = u
	du = v
	cQ = w
	cR = x
	bx = y
	bo = z
	bs = A
	bp = B
oP:
	c3 = 0
	amQ = Fn5810(m, jc, NB, b+196, b+204, b+200, NA)
	a = m.M
	switch amQ + 1 {
	case 0:
		b6 = g
		b7 = jc
		b8 = c3
		b9 = 470
		ca = c
		cb = l
		cc = E
		cd = N
		ce = O
		cf = P
		cg = Q
		ch = R
		ci = bc
		cj = bd
		ck = be
		cl = hN
		cm = hO
		cn = eH
		co = bD
		cp = du
		cq = cQ
		cr = cR
		cs = bx
		ct = bo
		cu = bs
		cv = bp
		cw = p
		cx = eG
		cy = h
		cz = c3
		cA = c3
		cB = c3
		cC = c3
		cD = bf
		cE = bg
		cF = T
		cG = U
		cH = S
		cI = F
		cJ = G
		cK = j
		cL = I
		cM = H
		cN = i
		goto b
	case 1:
		goto oQ
	default:
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if hN == 0 {
		goto b8
	}
	NF = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < NF {
		goto b8
	}
	NG = NF + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = NG
	if NG != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
b8:
	NH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = NH
	uY = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if hO == NH {
		goto b9
	}
	NI = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < NI {
		goto b9
	}
	NJ = NI + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = NJ
	if NJ != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
b9:
	uZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = uZ
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = uZ
	NK = m.G1
	amR = *(*int32)(unsafe.Add(a, uint32(NK)+uint32(_consts[9])))
	u0 = *(*int32)(unsafe.Add(a, uint32(NK)+uint32(_consts[66])))
	amS = *(*int32)(unsafe.Add(a, uint32(u0)+12))
	mI = m.Env.X_PyDict_GetItem_KnownHash(m, amR, u0, amS)
	a = m.M
	if mI == uZ {
		goto oR
	}
	NL = *(*int32)(unsafe.Add(a, uint32(mI)))
	if 1073741823 < NL {
		eI = mI
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(mI))) = NL + 1
	eI = mI
gC:
	amW = m.G1
	NO = *(*int32)(unsafe.Add(a, uint32(amW)+uint32(_consts[67])))
	amX = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	NP = *(*int32)(unsafe.Add(a, uint32(amX)+72))
	if NP == 0 {
		goto oS
	}
	amY = m.T0[NP].(func(*base.Module, int32, int32) int32)(m, eI, NO)
	a = m.M
	eJ = amY
oT:
	NQ = 471
	if eJ != 0 {
		goto oU
	}
	u1 = 0
	wX = u1
	wY = NQ
	wZ = eH
	w0 = bD
	w1 = du
	w2 = cQ
	w3 = cR
	w4 = bx
	w5 = bo
	w6 = bs
	w7 = bp
	w8 = eI
	w9 = u1
	xa = c3
	xb = u1
	goto bd
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = pK
	if pK == 0 {
		goto dK
	}
	NA = uV
	NB = uW
	goto gA
T:
	pK = pI
	uV = 0
	uW = pJ
	goto ca
oV:
	amP = m.Env.PyObject_GetIter(m, c2)
	a = m.M
	pI = amP
	pJ = 0
	goto T
oW:
	Nw = *(*int32)(unsafe.Add(a, uint32(hM)+4))
	amN = m.G13
	if Nw == amN {
		goto oX
	}
	amO = m.G11
	if Nw != amO {
		goto oY
	}
oX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = hM
	Nx = 0
	NA = Nx
	NB = Nx
	goto gA
oN:
	Np = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	amK = m.G9
	amL = m.G1
	if Np == amK {
		goto oZ
	}
	Nq = *(*int32)(unsafe.Add(a, uint32(amL)+uint32(_consts[86])))
	amM = m.G10
	if Np != amM {
		goto o0
	}
oZ:
	Nr = m.Env.PyDict_Size(m, c2)
	a = m.M
	Ns = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < Ns {
		pK = c2
		uV = 1
		uW = Nr
		goto ca
	}
	Nt = 1
	*(*int32)(unsafe.Add(a, uint32(c2))) = Ns + Nt
	pK = c2
	uV = Nt
	uW = Nr
	goto ca
o0:
	if Nq == 0 {
		goto oV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c2
	hM = m.Env.PyObject_VectorcallMethod(m, Nq, b+160, int32(-2147483647), int32(0))
	a = m.M
	if hM != 0 {
		goto oW
	}
	Nu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Nu
	Nv = Nu
	goto oO
oY:
	uT = m.Env.PyObject_GetIter(m, hM)
	a = m.M
	uU = 0
	Ny = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < Ny {
		pI = uT
		pJ = uU
		goto T
	}
	Nz = Ny + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = Nz
	if Nz != 0 {
		pI = uT
		pJ = uU
		goto T
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
	pI = uT
	pJ = uU
	goto T
gD:
	vS = 0
	fN = vS
	fO = RK
	fP = c4
	fQ = c5
	fR = c6
	fS = by
	fT = bS
	fU = vS
	fV = vS
	fW = RL
	fX = RM
	goto i
o1:
	RK = RI
	RL = 0
	RM = RJ
	goto gD
gE:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mL
	Oi = *(*int32)(unsafe.Add(a, uint32(mL)))
	if 1073741823 < Oi {
		Oj = mL
		goto o2
	}
	*(*int32)(unsafe.Add(a, uint32(mL))) = Oi + 1
	ani = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Oj = ani
o2:
	u7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = u7
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Oj
	anj = m.G1
	ank = *(*int32)(unsafe.Add(a, uint32(anj)+uint32(_consts[87])))
	dv = m.Env.PyObject_VectorcallMethod(m, ank, b+160, int32(-2147483647), u7)
	a = m.M
	pP = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if pP == u7 {
		goto cb
	}
	Ok = *(*int32)(unsafe.Add(a, uint32(pP)))
	if 1073741823 < Ok {
		goto cb
	}
	Ol = Ok + -1
	*(*int32)(unsafe.Add(a, uint32(pP))) = Ol
	if Ol != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, pP)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Om = *(*int32)(unsafe.Add(a, uint32(u8)))
	if 1073741823 < Om {
		goto gF
	}
	On = Om + -1
	*(*int32)(unsafe.Add(a, uint32(u8))) = On
	if On != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, u8)
	a = m.M
gF:
	mM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = mM
	Oo = 473
	if dv == mM {
		fY = Oo
		fZ = bD
		f0 = mM
		goto h
	}
	Op = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	anl = m.G33
	if Op == anl {
		goto gG
	}
	anm = m.G5
	if dv == anm {
		goto gG
	}
	Oq = m.G1
	ann = *(*int32)(unsafe.Add(a, uint32(Op)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Oq + 29308
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ann
	ano = m.G16
	anp = *(*int32)(unsafe.Add(a, uint32(ano)))
	anq = m.Env.PyErr_Format(m, anp, Oq+28805, b+48)
	a = m.M
	u9 = 0
	wJ = dv
	wK = Oo
	wL = bD
	wM = du
	wN = cQ
	wO = cR
	wP = bx
	wQ = bo
	wR = bs
	wS = bp
	wT = u9
	wU = u9
	wV = mM
	wW = u9
	goto be
oQ:
	Og = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < Og {
		goto gH
	}
	Oh = Og + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = Oh
	if Oh != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
gH:
	bT = eG
	bU = hN
	bV = hO
	bW = eH
	bX = bD
	bY = du
	bZ = cQ
	b0 = cR
	b1 = bx
	b2 = bo
	b3 = bs
	b4 = bp
	goto gx
oR:
	NM = m.Env.PyErr_Occurred(m)
	a = m.M
	if NM == 0 {
		goto o3
	}
	amT = m.G20
	amU = *(*int32)(unsafe.Add(a, uint32(amT)))
	amV = m.Env.PyErr_GivenExceptionMatches(m, NM, amU)
	a = m.M
	if amV == 0 {
		goto dM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
o3:
	NN = Fn5700(m, u0)
	a = m.M
	if NN == 0 {
		goto dM
	}
	eI = NN
	goto gC
oS:
	amZ = m.Env.PyObject_GetAttr(m, eI, NO)
	a = m.M
	eJ = amZ
	goto oT
oU:
	NR = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < NR {
		goto gI
	}
	NS = NR + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = NS
	if NS != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
gI:
	am0 = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	am1 = m.G32
	if am0 == am1 {
		goto o4
	}
	hP = eJ
	pL = cT
	pM = -2147483647
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = uY
	am2 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = am2
	am3 = Fn5695(m, hP, pL, pM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = am3
	pN = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if pN == 0 {
		goto cd
	}
	NX = *(*int32)(unsafe.Add(a, uint32(pN)))
	if 1073741823 < NX {
		goto cd
	}
	NY = NX + -1
	*(*int32)(unsafe.Add(a, uint32(pN))) = NY
	if NY != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, pN)
	a = m.M
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	NZ = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < NZ {
		goto gJ
	}
	N0 = NZ + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = N0
	if N0 != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
gJ:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bt == 0 {
		TK = NQ
		goto dL
	}
	if eH == 0 {
		goto ce
	}
	N1 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < N1 {
		goto ce
	}
	N2 = N1 + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = N2
	if N2 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
ce:
	N3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = N3
	am4 = m.G1
	N4 = *(*int32)(unsafe.Add(a, uint32(am4)+uint32(_consts[88])))
	am5 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	N5 = *(*int32)(unsafe.Add(a, uint32(am5)+72))
	if N5 == N3 {
		goto o5
	}
	am6 = m.T0[N5].(func(*base.Module, int32, int32) int32)(m, bt, N4)
	a = m.M
	jd = am6
o6:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = jd
	mK = 472
	if jd == 0 {
		fY = mK
		fZ = bD
		f0 = c3
		goto h
	}
	am8 = m.G1
	N6 = *(*int32)(unsafe.Add(a, uint32(am8)+uint32(_consts[89])))
	am9 = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	N7 = *(*int32)(unsafe.Add(a, uint32(am9)+64))
	if N7 == 0 {
		goto o7
	}
	ana = m.G1
	anb = m.Env.Py_EnterRecursiveCall(m, ana+14034)
	a = m.M
	if anb != 0 {
		fY = mK
		fZ = bD
		f0 = c3
		goto h
	}
	N8 = m.T0[N7].(func(*base.Module, int32, int32, int32) int32)(m, jd, N6, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N8 != 0 {
		pO = N8
		goto gK
	}
	anc = m.Env.PyErr_Occurred(m)
	a = m.M
	if anc != 0 {
		fY = mK
		fZ = bD
		f0 = c3
		goto h
	}
	and = m.G1
	ane = m.G24
	anf = *(*int32)(unsafe.Add(a, uint32(ane)))
	m.Env.PyErr_SetString(m, anf, and+52893)
	a = m.M
	fY = mK
	fZ = bD
	f0 = c3
	goto h
o4:
	u2 = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = u2
	mJ = *(*int32)(unsafe.Add(a, uint32(eJ)+8))
	NT = *(*int32)(unsafe.Add(a, uint32(u2)))
	if 1073741823 < NT {
		goto o8
	}
	*(*int32)(unsafe.Add(a, uint32(u2))) = NT + 1
o8:
	NU = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 1073741823 < NU {
		goto o9
	}
	*(*int32)(unsafe.Add(a, uint32(mJ))) = NU + 1
o9:
	u3 = 2
	u4 = b + 160
	NV = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < NV {
		hP = mJ
		pL = u4
		pM = u3
		goto cc
	}
	NW = NV + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = NW
	if NW != 0 {
		hP = mJ
		pL = u4
		pM = u3
		goto cc
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
	hP = mJ
	pL = u4
	pM = u3
	goto cc
o5:
	am7 = m.Env.PyObject_GetAttr(m, bt, N4)
	a = m.M
	jd = am7
	goto o6
gK:
	u5 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Ob = *(*int32)(unsafe.Add(a, uint32(u5)))
	if 1073741823 < Ob {
		goto gL
	}
	Oc = Ob + -1
	*(*int32)(unsafe.Add(a, uint32(u5))) = Oc
	if Oc != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, u5)
	a = m.M
gL:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	Od = *(*int32)(unsafe.Add(a, uint32(pO)))
	if 1073741823 < Od {
		goto gM
	}
	Oe = Od + -1
	*(*int32)(unsafe.Add(a, uint32(pO))) = Oe
	if Oe != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, pO)
	a = m.M
gM:
	ang = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	anh = m.G33
	if ang != anh {
		goto pa
	}
	Of = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < Of {
		goto pb
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = Of + 1
pb:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bn
	mL = bn
	goto gE
o7:
	N9 = 0
	Oa = m.Env.PyObject_Call(m, jd, N6, N9)
	a = m.M
	if Oa != 0 {
		pO = Oa
		goto gK
	}
	TG = mK
	TH = bD
	TI = 0
	TJ = N9
	goto dN
pa:
	u6 = m.Env.PyObject_Str(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = u6
	if u6 != 0 {
		mL = u6
		goto gE
	}
	fY = 473
	fZ = bD
	f0 = c3
	goto h
gG:
	if bD == 0 {
		goto cf
	}
	Or = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < Or {
		goto cf
	}
	Os = Or + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = Os
	if Os != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cf:
	anr = m.G5
	ans = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(ans)+uint32(_consts[90])))
	if dv != anr {
		goto pc
	}
	Ot = m.G5
	if pQ != Ot {
		eK = Ot
		goto U
	}
gN:
	anv = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(anv)+uint32(_consts[58])))
	Ou = *(*int32)(unsafe.Add(a, uint32(va)))
	if 1073741823 < Ou {
		pR = va
		goto pd
	}
	*(*int32)(unsafe.Add(a, uint32(va))) = Ou + 1
	anw = m.G1
	anx = *(*int32)(unsafe.Add(a, uint32(anw)+uint32(_consts[58])))
	pR = anx
pd:
	Ov = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < Ov {
		eK = pR
		goto U
	}
	Ow = Ov + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = Ow
	if Ow != 0 {
		eK = pR
		goto U
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	eK = pR
U:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eG
	Ox = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < Ox {
		goto pe
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = Ox + 1
pe:
	vb = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = vb
	if vb != 0 {
		goto pf
	}
	fY = 477
	fZ = eK
	f0 = mM
	goto h
pc:
	ant = m.G5
	if pQ == ant {
		goto pg
	}
	if dv == pQ {
		goto gN
	}
	anu = m.Env.PyUnicode_Equal(m, dv, pQ)
	a = m.M
	if anu != 0 {
		goto gN
	}
pg:
	eK = dv
	goto U
pf:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = vb
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eK
	anz = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = anz
	anA = m.G1
	anB = *(*int32)(unsafe.Add(a, uint32(anA)+uint32(_consts[27])))
	Oy = 0
	eL = m.Env.PyObject_VectorcallMethod(m, anB, b+160, int32(-2147483645), Oy)
	a = m.M
	pS = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if pS == Oy {
		goto cg
	}
	Oz = *(*int32)(unsafe.Add(a, uint32(pS)))
	if 1073741823 < Oz {
		goto cg
	}
	OA = Oz + -1
	*(*int32)(unsafe.Add(a, uint32(pS))) = OA
	if OA != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, pS)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	vc = *(*int32)(unsafe.Add(a, uint32(b)+200))
	OB = *(*int32)(unsafe.Add(a, uint32(vc)))
	if 1073741823 < OB {
		goto gO
	}
	OC = OB + -1
	*(*int32)(unsafe.Add(a, uint32(vc))) = OC
	if OC != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, vc)
	a = m.M
gO:
	vd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = vd
	if eL == 0 {
		fY = 476
		fZ = eK
		f0 = vd
		goto h
	}
	if du == 0 {
		goto ch
	}
	OD = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < OD {
		goto ch
	}
	OE = OD + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = OE
	if OE != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
ch:
	anC = m.G1
	anD = *(*int32)(unsafe.Add(a, uint32(anC)+uint32(_consts[4])))
	if anD == 0 {
		goto gP
	}
	anE = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	anF = int32(*(*uint8)(unsafe.Add(a, uint32(anE)+87)))
	if anF&32 != 0 {
		goto gP
	}
	anG = m.G1
	anH = *(*int32)(unsafe.Add(a, uint32(anG)+uint32(_consts[91])))
	OF = 0
	anI = m.G12
	anJ = *(*int32)(unsafe.Add(a, uint32(anI)))
	Fn5730(m, anJ, anH, OF)
	a = m.M
	OJ = 479
	OK = OF
ph:
	pT = 0
	ww = pT
	wx = OJ
	wy = cQ
	wz = cR
	wA = bx
	wB = bo
	wC = bs
	wD = bp
	wE = pT
	wF = pT
	wG = OK
	wH = pT
	goto bf
pi:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = hQ
	OL = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < OL {
		OM = hQ
		goto pj
	}
	*(*int32)(unsafe.Add(a, uint32(hQ))) = OL + 1
	anO = *(*int32)(unsafe.Add(a, uint32(b)+200))
	OM = anO
pj:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = OM
	anP = m.G1
	anQ = *(*int32)(unsafe.Add(a, uint32(anP)+uint32(_consts[37])))
	ON = 0
	eM = m.Env.PyObject_VectorcallMethod(m, anQ, b+160, int32(-2147483646), ON)
	a = m.M
	pU = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if pU == ON {
		goto ci
	}
	OO = *(*int32)(unsafe.Add(a, uint32(pU)))
	if 1073741823 < OO {
		goto ci
	}
	OP = OO + -1
	*(*int32)(unsafe.Add(a, uint32(pU))) = OP
	if OP != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, pU)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	ve = *(*int32)(unsafe.Add(a, uint32(b)+204))
	OQ = *(*int32)(unsafe.Add(a, uint32(ve)))
	if 1073741823 < OQ {
		goto gQ
	}
	OR = OQ + -1
	*(*int32)(unsafe.Add(a, uint32(ve))) = OR
	if OR != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, ve)
	a = m.M
gQ:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = hR
	if eM != 0 {
		goto pk
	}
	pV = 0
	ww = hR
	wx = OI
	wy = cQ
	wz = cR
	wA = bx
	wB = bo
	wC = bs
	wD = bp
	wE = pV
	wF = pV
	wG = pV
	wH = pV
	goto bf
gP:
	anK = m.G1
	OG = *(*int32)(unsafe.Add(a, uint32(anK)+uint32(_consts[92])))
	anL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	OH = *(*int32)(unsafe.Add(a, uint32(anL)+72))
	if OH == 0 {
		goto pl
	}
	anM = m.T0[OH].(func(*base.Module, int32, int32) int32)(m, l0, OG)
	a = m.M
	hQ = anM
pm:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = hQ
	OI = 482
	if hQ != 0 {
		goto pi
	}
	OJ = OI
	OK = vd
	goto ph
pl:
	anN = m.Env.PyObject_GetAttr(m, l0, OG)
	a = m.M
	hQ = anN
	goto pm
pk:
	if cQ == 0 {
		goto cj
	}
	OS = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < OS {
		goto cj
	}
	OT = OS + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = OT
	if OT != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
cj:
	anR = m.G5
	OU = *(*int32)(unsafe.Add(a, uint32(anR)))
	if 1073741823 < OU {
		goto pn
	}
	anS = m.G5
	*(*int32)(unsafe.Add(a, uint32(anS))) = OU + 1
pn:
	if cR == 0 {
		goto ck
	}
	OV = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < OV {
		goto ck
	}
	OW = OV + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = OW
	if OW != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
ck:
	anT = m.G26
	if eM == anT {
		goto gR
	}
	anU = m.G14
	if eM == anU {
		goto gR
	}
	anV = m.G5
	if eM != anV {
		goto po
	}
gR:
	anW = m.G26
	OZ = base.B2i32(eM == anW)
pp:
	anY = m.G5
	if OZ == 0 {
		c4 = anY
		c5 = bx
		c6 = bo
		goto gS
	}
	O0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = O0
	O1 = m.G1
	anZ = *(*int32)(unsafe.Add(a, uint32(O1)+uint32(_consts[9])))
	vf = *(*int32)(unsafe.Add(a, uint32(O1)+uint32(_consts[63])))
	an0 = *(*int32)(unsafe.Add(a, uint32(vf)+12))
	mN = m.Env.X_PyDict_GetItem_KnownHash(m, anZ, vf, an0)
	a = m.M
	if mN == O0 {
		goto pq
	}
	O2 = *(*int32)(unsafe.Add(a, uint32(mN)))
	if 1073741823 < O2 {
		goto pr
	}
	*(*int32)(unsafe.Add(a, uint32(mN))) = O2 + 1
pr:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mN
	pW = mN
ps:
	an6 = *(*int32)(unsafe.Add(a, uint32(pW)+4))
	an7 = m.G32
	if an6 != an7 {
		pX = -2147483648
		pY = fx
		goto cl
	}
	vh = *(*int32)(unsafe.Add(a, uint32(pW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = vh
	vi = *(*int32)(unsafe.Add(a, uint32(pW)+8))
	O5 = *(*int32)(unsafe.Add(a, uint32(vh)))
	if 1073741823 < O5 {
		goto pt
	}
	*(*int32)(unsafe.Add(a, uint32(vh))) = O5 + 1
pt:
	O6 = *(*int32)(unsafe.Add(a, uint32(vi)))
	if 1073741823 < O6 {
		goto pu
	}
	*(*int32)(unsafe.Add(a, uint32(vi))) = O6 + 1
pu:
	vj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = vi
	vk = 1
	vl = b + 160
	O7 = *(*int32)(unsafe.Add(a, uint32(vj)))
	if 1073741823 < O7 {
		pX = vk
		pY = vl
		goto cl
	}
	O8 = O7 + -1
	*(*int32)(unsafe.Add(a, uint32(vj))) = O8
	if O8 != 0 {
		pX = vk
		pY = vl
		goto cl
	}
	m.Env.X_Py_Dealloc(m, vj)
	a = m.M
	pX = vk
	pY = vl
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eM
	an8 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = an8
	an9 = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(an9)+uint32(_consts[74])))
	if hS == 0 {
		goto pv
	}
	O9 = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < O9 {
		goto pw
	}
	*(*int32)(unsafe.Add(a, uint32(hS))) = O9 + 1
pw:
	aoa = *(*int32)(unsafe.Add(a, uint32(b)+200))
	hT = m.Env.PyObject_Vectorcall(m, aoa, pY, pX, hS)
	a = m.M
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if pZ == 0 {
		goto cm
	}
	Pa = *(*int32)(unsafe.Add(a, uint32(pZ)))
	if 1073741823 < Pa {
		goto cm
	}
	Pb = Pa + -1
	*(*int32)(unsafe.Add(a, uint32(pZ))) = Pb
	if Pb != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, pZ)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	Pc = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < Pc {
		goto gT
	}
	Pd = Pc + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = Pd
	if Pd != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
gT:
	vm = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Pe = *(*int32)(unsafe.Add(a, uint32(vm)))
	if 1073741823 < Pe {
		goto gU
	}
	Pf = Pe + -1
	*(*int32)(unsafe.Add(a, uint32(vm))) = Pf
	if Pf != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, vm)
	a = m.M
gU:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if hT != 0 {
		goto px
	}
pv:
	aob = m.G5
	Pg = aob
py:
	Tu = 485
	Tv = Pg
	Tw = bx
	Tx = bo
	goto dP
po:
	OX = 0
	OY = m.Env.PyObject_IsTrue(m, eM)
	a = m.M
	anX = m.G5
	if OX <= OY {
		OZ = OY
		goto pp
	}
	qo = 484
	qp = anX
	qq = bx
	qr = bo
	qs = OX
	goto J
gS:
	P8 = m.G1
	aox = *(*int32)(unsafe.Add(a, uint32(P8)+uint32(_consts[9])))
	vs = *(*int32)(unsafe.Add(a, uint32(P8)+uint32(_consts[93])))
	aoy = *(*int32)(unsafe.Add(a, uint32(vs)+12))
	mU = m.Env.X_PyDict_GetItem_KnownHash(m, aox, vs, aoy)
	a = m.M
	if mU == 0 {
		goto pz
	}
	P9 = *(*int32)(unsafe.Add(a, uint32(mU)))
	if 1073741823 < P9 {
		goto pA
	}
	*(*int32)(unsafe.Add(a, uint32(mU))) = P9 + 1
pA:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mU
	p4 = mU
pB:
	aoC = m.G1
	Qc = *(*int32)(unsafe.Add(a, uint32(aoC)+uint32(_consts[37])))
	aoD = *(*int32)(unsafe.Add(a, uint32(p4)+4))
	Qd = *(*int32)(unsafe.Add(a, uint32(aoD)+72))
	if Qd == 0 {
		goto pC
	}
	aoE = m.T0[Qd].(func(*base.Module, int32, int32) int32)(m, p4, Qc)
	a = m.M
	dM = aoE
pD:
	if dM == 0 {
		goto dU
	}
	vu = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Qe = *(*int32)(unsafe.Add(a, uint32(vu)))
	if 1073741823 < Qe {
		goto gV
	}
	Qf = Qe + -1
	*(*int32)(unsafe.Add(a, uint32(vu))) = Qf
	if Qf != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, vu)
	a = m.M
gV:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	aoG = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	aoH = m.G33
	if aoG != aoH {
		goto pE
	}
	Qg = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < Qg {
		eO = bn
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = Qg + 1
	eO = bn
gW:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eO
	Qi = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < Qi {
		Qj = eO
		goto pF
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = Qi + 1
	aoI = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Qj = aoI
pF:
	vv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = vv
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Qj
	aoJ = m.G1
	aoK = *(*int32)(unsafe.Add(a, uint32(aoJ)+uint32(_consts[87])))
	aoL = m.Env.PyObject_VectorcallMethod(m, aoK, b+160, int32(-2147483647), vv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aoL
	p5 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if p5 == vv {
		goto cn
	}
	Qk = *(*int32)(unsafe.Add(a, uint32(p5)))
	if 1073741823 < Qk {
		goto cn
	}
	Ql = Qk + -1
	*(*int32)(unsafe.Add(a, uint32(p5))) = Ql
	if Ql != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, p5)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	Qm = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < Qm {
		goto gX
	}
	Qn = Qm + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = Qn
	if Qn != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
gX:
	Qo = 499
	vw = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if vw == 0 {
		vx = Qo
		goto gY
	}
	Qp = *(*int32)(unsafe.Add(a, uint32(vw)+4))
	aoM = m.G33
	if Qp == aoM {
		goto gZ
	}
	aoN = m.G5
	if vw == aoN {
		goto gZ
	}
	Qq = m.G1
	aoO = *(*int32)(unsafe.Add(a, uint32(Qp)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Qq + 29308
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aoO
	aoP = m.G16
	aoQ = *(*int32)(unsafe.Add(a, uint32(aoP)))
	aoR = m.Env.PyErr_Format(m, aoQ, Qq+28805, b+32)
	a = m.M
	vx = Qo
gY:
	vy = 0
	fN = hR
	fO = vx
	fP = c4
	fQ = c5
	fR = c6
	fS = bs
	fT = bp
	fU = vy
	fV = dM
	fW = vy
	fX = vy
	goto i
px:
	aoc = m.G5
	Ph = *(*int32)(unsafe.Add(a, uint32(aoc)))
	if 1073741823 < Ph {
		goto g0
	}
	aod = m.G5
	Pi = Ph + -1
	*(*int32)(unsafe.Add(a, uint32(aod))) = Pi
	if Pi != 0 {
		goto g0
	}
	aoe = m.G5
	m.Env.X_Py_Dealloc(m, aoe)
	a = m.M
g0:
	if Bf != 0 {
		Pl = r4
		goto g1
	}
	Pj = 0
	Pk = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if Pj <= Pk {
		Pl = Pk
		goto g1
	}
	qo = 491
	qp = hT
	qq = bx
	qr = bo
	qs = Pj
	goto J
pq:
	O3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if O3 == 0 {
		goto g2
	}
	an1 = m.G20
	an2 = *(*int32)(unsafe.Add(a, uint32(an1)))
	an3 = m.Env.PyErr_GivenExceptionMatches(m, O3, an2)
	a = m.M
	if an3 != 0 {
		goto pG
	}
	O4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = O4
	an4 = m.G5
	qo = 485
	qp = an4
	qq = bx
	qr = bo
	qs = O4
	goto J
g2:
	vg = Fn5700(m, vf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = vg
	an5 = m.G5
	if vg == 0 {
		Pg = an5
		goto py
	}
	pW = vg
	goto ps
pG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g2
g1:
	if Pl == 0 {
		goto pH
	}
	Pm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Pm {
		fI = e
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Pm + 1
	fI = e
co:
	if bx == 0 {
		goto cp
	}
	Po = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < Po {
		goto cp
	}
	Pp = Po + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = Pp
	if Pp != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cp:
	Pq = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < Pq {
		goto pI
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = Pq + 1
pI:
	Pr = 493
	mO = m.Env.PyDict_New(m)
	a = m.M
	if mO != 0 {
		goto pJ
	}
	Tq = Pr
	Tr = 0
	Ts = bt
	goto dQ
pH:
	aof = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(aof)+uint32(_consts[80])))
	Pn = *(*int32)(unsafe.Add(a, uint32(vn)))
	if 1073741823 < Pn {
		fI = vn
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(vn))) = Pn + 1
	aog = m.G1
	aoh = *(*int32)(unsafe.Add(a, uint32(aog)+uint32(_consts[80])))
	fI = aoh
	goto co
pJ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = mO
	Ps = m.G1
	aoi = *(*int32)(unsafe.Add(a, uint32(Ps)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aoi
	aoj = *(*int32)(unsafe.Add(a, uint32(Ps)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bt
	fJ = m.Env.PyObject_VectorcallMethod(m, aoj, b+160, int32(-2147483645), int32(0))
	a = m.M
	Pt = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < Pt {
		goto g3
	}
	Pu = Pt + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = Pu
	if Pu != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
g3:
	Pv = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < Pv {
		goto g4
	}
	Pw = Pv + -1
	*(*int32)(unsafe.Add(a, uint32(mO))) = Pw
	if Pw != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, mO)
	a = m.M
g4:
	if fJ == 0 {
		wi = Pr
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fJ
	Px = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < Px {
		goto pK
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = Px + 1
pK:
	Py = 494
	mP = m.Env.PyDict_New(m)
	a = m.M
	if mP == 0 {
		To = Py
		Tp = fJ
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = mP
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fI
	aok = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aok
	aol = m.G1
	aom = *(*int32)(unsafe.Add(a, uint32(aol)+uint32(_consts[27])))
	Pz = 0
	fK = m.Env.PyObject_VectorcallMethod(m, aom, b+160, int32(-2147483645), Pz)
	a = m.M
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if p0 == Pz {
		goto cq
	}
	PA = *(*int32)(unsafe.Add(a, uint32(p0)))
	if 1073741823 < PA {
		goto cq
	}
	PB = PA + -1
	*(*int32)(unsafe.Add(a, uint32(p0))) = PB
	if PB != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, p0)
	a = m.M
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	PC = *(*int32)(unsafe.Add(a, uint32(mP)))
	if 1073741823 < PC {
		goto g5
	}
	PD = PC + -1
	*(*int32)(unsafe.Add(a, uint32(mP))) = PD
	if PD != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, mP)
	a = m.M
g5:
	PE = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < PE {
		goto g6
	}
	PF = PE + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = PF
	if PF != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
g6:
	if fK == 0 {
		wi = Py
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fK
	PG = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < PG {
		goto pL
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = PG + 1
pL:
	PH = 495
	mQ = m.Env.PyDict_New(m)
	a = m.M
	if mQ == 0 {
		vo = 0
		fN = hR
		fO = PH
		fP = hT
		fQ = fI
		fR = bo
		fS = bs
		fT = bp
		fU = fK
		fV = vo
		fW = vo
		fX = vo
		goto i
	}
	aon = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aon
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = mQ
	PI = m.G1
	aoo = *(*int32)(unsafe.Add(a, uint32(PI)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aoo
	aop = *(*int32)(unsafe.Add(a, uint32(PI)+uint32(_consts[27])))
	PJ = 0
	p1 = m.Env.PyObject_VectorcallMethod(m, aop, b+160, int32(-2147483645), PJ)
	a = m.M
	p2 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if p2 == PJ {
		goto cr
	}
	PK = *(*int32)(unsafe.Add(a, uint32(p2)))
	if 1073741823 < PK {
		goto cr
	}
	PL = PK + -1
	*(*int32)(unsafe.Add(a, uint32(p2))) = PL
	if PL != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, p2)
	a = m.M
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	PM = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if 1073741823 < PM {
		goto g7
	}
	PN = PM + -1
	*(*int32)(unsafe.Add(a, uint32(mQ))) = PN
	if PN != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, mQ)
	a = m.M
g7:
	PO = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < PO {
		goto g8
	}
	PP = PO + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = PP
	if PP != 0 {
		goto g8
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
g8:
	if p1 == 0 {
		wi = PH
		goto bi
	}
	if bo == 0 {
		goto cs
	}
	PQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < PQ {
		goto cs
	}
	PR = PQ + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = PR
	if PR != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cs:
	PS = m.G1
	aoq = *(*int32)(unsafe.Add(a, uint32(PS)+uint32(_consts[9])))
	vp = *(*int32)(unsafe.Add(a, uint32(PS)+uint32(_consts[94])))
	aor = *(*int32)(unsafe.Add(a, uint32(vp)+12))
	mR = m.Env.X_PyDict_GetItem_KnownHash(m, aoq, vp, aor)
	a = m.M
	if mR == 0 {
		goto pM
	}
	PT = *(*int32)(unsafe.Add(a, uint32(mR)))
	if 1073741823 < PT {
		eN = mR
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(mR))) = PT + 1
	eN = mR
g9:
	aov = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	aow = m.G32
	if aov == aow {
		goto pN
	}
	je = 0
	P0 = cT
	mS = eN
	P1 = -2147483646
pO:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hT
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = p1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = je
	p3 = Fn5695(m, mS, P0, P1)
	a = m.M
	if je == 0 {
		goto ct
	}
	P2 = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < P2 {
		goto ct
	}
	P3 = P2 + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = P3
	if P3 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
ct:
	P4 = *(*int32)(unsafe.Add(a, uint32(mS)))
	if 1073741823 < P4 {
		goto ha
	}
	P5 = P4 + -1
	*(*int32)(unsafe.Add(a, uint32(mS))) = P5
	if P5 != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, mS)
	a = m.M
ha:
	if p3 != 0 {
		goto pP
	}
	mT = 0
	Ti = mT
	Tj = 497
	Tk = mT
	Tl = mT
	Tm = mT
	Tn = mT
	goto dS
pM:
	PU = m.Env.PyErr_Occurred(m)
	a = m.M
	if PU == 0 {
		goto pQ
	}
	aos = m.G20
	aot = *(*int32)(unsafe.Add(a, uint32(aos)))
	aou = m.Env.PyErr_GivenExceptionMatches(m, PU, aot)
	a = m.M
	if aou == 0 {
		goto dT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
pQ:
	PV = Fn5700(m, vp)
	a = m.M
	if PV == 0 {
		goto dT
	}
	eN = PV
	goto g9
pN:
	vq = *(*int32)(unsafe.Add(a, uint32(eN)+8))
	vr = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	PW = *(*int32)(unsafe.Add(a, uint32(vr)))
	if 1073741823 < PW {
		goto pR
	}
	*(*int32)(unsafe.Add(a, uint32(vr))) = PW + 1
pR:
	PX = *(*int32)(unsafe.Add(a, uint32(vq)))
	if 1073741823 < PX {
		goto pS
	}
	*(*int32)(unsafe.Add(a, uint32(vq))) = PX + 1
pS:
	PY = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < PY {
		goto hb
	}
	PZ = PY + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = PZ
	if PZ != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
hb:
	je = vr
	P0 = b + 160
	mS = vq
	P1 = 3
	goto pO
pP:
	P6 = *(*int32)(unsafe.Add(a, uint32(p3)))
	if 1073741823 < P6 {
		goto hc
	}
	P7 = P6 + -1
	*(*int32)(unsafe.Add(a, uint32(p3))) = P7
	if P7 != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, p3)
	a = m.M
hc:
	c4 = hT
	c5 = fI
	c6 = p1
	goto gS
pz:
	Qa = m.Env.PyErr_Occurred(m)
	a = m.M
	if Qa == 0 {
		goto hd
	}
	aoz = m.G20
	aoA = *(*int32)(unsafe.Add(a, uint32(aoz)))
	aoB = m.Env.PyErr_GivenExceptionMatches(m, Qa, aoA)
	a = m.M
	if aoB != 0 {
		goto pT
	}
	Qb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Qb
	qo = 498
	qp = c4
	qq = c5
	qr = c6
	qs = Qb
	goto J
hd:
	vt = Fn5700(m, vs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = vt
	if vt == 0 {
		goto dU
	}
	p4 = vt
	goto pB
pT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto hd
pC:
	aoF = m.Env.PyObject_GetAttr(m, p4, Qc)
	a = m.M
	dM = aoF
	goto pD
gZ:
	aoS = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	aoT = m.G32
	if aoS == aoT {
		goto pU
	}
	jf = 0
	Qv = cT
	Qw = -2147483647
	mV = dM
pV:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jf
	aoU = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aoU
	bL = Fn5695(m, mV, Qv, Qw)
	a = m.M
	if jf == 0 {
		goto cu
	}
	Qx = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < Qx {
		goto cu
	}
	Qy = Qx + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = Qy
	if Qy != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
cu:
	vB = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Qz = *(*int32)(unsafe.Add(a, uint32(vB)))
	if 1073741823 < Qz {
		goto he
	}
	QA = Qz + -1
	*(*int32)(unsafe.Add(a, uint32(vB))) = QA
	if QA != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, vB)
	a = m.M
he:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	QB = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 1073741823 < QB {
		goto hf
	}
	QC = QB + -1
	*(*int32)(unsafe.Add(a, uint32(mV))) = QC
	if QC != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, mV)
	a = m.M
hf:
	mW = 0
	if bL != 0 {
		goto pW
	}
	wj = 498
	wk = c4
	wl = c5
	wm = c6
	wn = 0
	wo = mW
	goto bh
pE:
	Qh = m.Env.PyObject_Str(m, bn)
	a = m.M
	if Qh != 0 {
		eO = Qh
		goto gW
	}
	vx = 499
	goto gY
pU:
	vz = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	vA = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	Qr = *(*int32)(unsafe.Add(a, uint32(vA)))
	if 1073741823 < Qr {
		goto pX
	}
	*(*int32)(unsafe.Add(a, uint32(vA))) = Qr + 1
pX:
	Qs = *(*int32)(unsafe.Add(a, uint32(vz)))
	if 1073741823 < Qs {
		goto pY
	}
	*(*int32)(unsafe.Add(a, uint32(vz))) = Qs + 1
pY:
	Qt = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < Qt {
		goto hg
	}
	Qu = Qt + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = Qu
	if Qu != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
hg:
	jf = vA
	Qv = b + 160
	Qw = 2
	mV = vz
	goto pV
pW:
	aoV = m.G26
	if bL == aoV {
		goto hh
	}
	aoW = m.G14
	if bL == aoW {
		goto hh
	}
	aoX = m.G5
	if bL != aoX {
		goto pZ
	}
hh:
	aoY = m.G26
	QF = base.B2i32(bL == aoY)
p0:
	hU = *(*int32)(unsafe.Add(a, uint32(bL)))
	if QF != 0 {
		goto p1
	}
	if 1073741823 < hU {
		goto hi
	}
	QG = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = QG
	if QG != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
hi:
	aoZ = m.G1
	ao0 = *(*int32)(unsafe.Add(a, uint32(aoZ)+uint32(_consts[95])))
	mX = Fn5692(m, ao0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mX
	vC = 500
	if mX != 0 {
		goto p2
	}
	wh = mW
	goto bj
pZ:
	QD = 0
	QE = m.Env.PyObject_IsTrue(m, bL)
	a = m.M
	if QD <= QE {
		QF = QE
		goto p0
	}
	wp = 498
	wq = c4
	wr = c5
	ws = c6
	wt = QD
	wu = bL
	wv = 0
	goto bg
o:
	if bs == 0 {
		goto cv
	}
	QY = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < QY {
		goto cv
	}
	QZ = QY + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = QZ
	if QZ != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bt
	Q0 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < Q0 {
		Q1 = bt
		goto p3
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = Q0 + 1
	apd = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Q1 = apd
p3:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Q1
	Q2 = m.G1
	ape = *(*int32)(unsafe.Add(a, uint32(Q2)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ape
	apf = *(*int32)(unsafe.Add(a, uint32(Q2)+uint32(_consts[37])))
	Q3 = 0
	bE = m.Env.PyObject_VectorcallMethod(m, apf, b+160, int32(-2147483646), Q3)
	a = m.M
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if p6 == Q3 {
		goto cw
	}
	Q4 = *(*int32)(unsafe.Add(a, uint32(p6)))
	if 1073741823 < Q4 {
		goto cw
	}
	Q5 = Q4 + -1
	*(*int32)(unsafe.Add(a, uint32(p6))) = Q5
	if Q5 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, p6)
	a = m.M
cw:
	vI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = vI
	Q6 = 502
	if bE != 0 {
		goto p4
	}
	Te = Q6
	Tf = 0
	Tg = vI
	goto dV
hj:
	m.Env.X_Py_Dealloc(m, vH)
	a = m.M
	by = vH
	goto o
p2:
	ao1 = m.G1
	QH = *(*int32)(unsafe.Add(a, uint32(ao1)+uint32(_consts[96])))
	ao2 = *(*int32)(unsafe.Add(a, uint32(mX)+4))
	QI = *(*int32)(unsafe.Add(a, uint32(ao2)+72))
	if QI == 0 {
		goto p5
	}
	ao3 = m.T0[QI].(func(*base.Module, int32, int32) int32)(m, mX, QH)
	a = m.M
	eP = ao3
p6:
	if eP == 0 {
		wh = mW
		goto bj
	}
	vD = *(*int32)(unsafe.Add(a, uint32(b)+200))
	QJ = *(*int32)(unsafe.Add(a, uint32(vD)))
	if 1073741823 < QJ {
		goto hk
	}
	QK = QJ + -1
	*(*int32)(unsafe.Add(a, uint32(vD))) = QK
	if QK != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, vD)
	a = m.M
hk:
	QL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = QL
	ao5 = m.G1
	QM = *(*int32)(unsafe.Add(a, uint32(ao5)+uint32(_consts[59])))
	ao6 = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	QN = *(*int32)(unsafe.Add(a, uint32(ao6)+72))
	if QN == QL {
		goto p7
	}
	ao7 = m.T0[QN].(func(*base.Module, int32, int32) int32)(m, eP, QM)
	a = m.M
	vE = ao7
p8:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = vE
	if vE != 0 {
		goto p9
	}
	QO = 0
	Ty = vC
	Tz = c4
	TA = c5
	TB = c6
	TC = eP
	TD = QO
	TE = QO
	TF = mW
	goto dO
p1:
	if 1073741823 < hU {
		by = bL
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = hU + 1
	if hU == 1073741823 {
		by = bL
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = hU
	if hU != 0 {
		by = bL
		goto o
	}
	vH = bL
	goto hj
p5:
	ao4 = m.Env.PyObject_GetAttr(m, mX, QH)
	a = m.M
	eP = ao4
	goto p6
p7:
	ao8 = m.Env.PyObject_GetAttr(m, eP, QM)
	a = m.M
	vE = ao8
	goto p8
p9:
	QP = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < QP {
		goto hl
	}
	QQ = QP + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = QQ
	if QQ != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
hl:
	mY = *(*int32)(unsafe.Add(a, uint32(b)+200))
	QR = *(*int32)(unsafe.Add(a, uint32(mY)))
	if 1073741823 < QR {
		goto qa
	}
	*(*int32)(unsafe.Add(a, uint32(mY))) = QR + 1
qa:
	ao9 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	apa = m.G27
	if ao9 != apa {
		goto qb
	}
	QS = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < QS {
		jg = bn
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = QS + 1
	jg = bn
hm:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mY
	apb = m.G1
	apc = *(*int32)(unsafe.Add(a, uint32(apb)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jg
	fL = m.Env.PyObject_VectorcallMethod(m, apc, b+160, int32(-2147483646), int32(0))
	a = m.M
	Fn5678(m, mY)
	a = m.M
	QU = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < QU {
		goto hn
	}
	QV = QU + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = QV
	if QV != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
hn:
	vF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	QW = *(*int32)(unsafe.Add(a, uint32(vF)))
	if 1073741823 < QW {
		goto ho
	}
	QX = QW + -1
	*(*int32)(unsafe.Add(a, uint32(vF))) = QX
	if QX != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, vF)
	a = m.M
ho:
	vG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = vG
	if fL == vG {
		wh = vG
		goto bj
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < mZ {
		by = fL
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = mZ + 1
	if mZ == 1073741823 {
		by = fL
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = mZ
	if mZ != 0 {
		by = fL
		goto o
	}
	vH = fL
	goto hj
qb:
	QT = m.Env.PyNumber_Long(m, bn)
	a = m.M
	if QT != 0 {
		jg = QT
		goto hm
	}
	wp = vC
	wq = c4
	wr = c5
	ws = c6
	wt = mY
	wu = 0
	wv = mW
	goto bg
p4:
	apg = m.G26
	if bE == apg {
		goto hp
	}
	aph = m.G14
	if bE == aph {
		goto hp
	}
	api = m.G5
	if bE != api {
		goto qc
	}
hp:
	apj = m.G26
	Q9 = base.B2i32(bE == apj)
qd:
	hV = *(*int32)(unsafe.Add(a, uint32(bE)))
	if Q9 != 0 {
		goto qe
	}
	if 1073741823 < hV {
		goto hq
	}
	Ra = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = Ra
	if Ra != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eL
	Rb = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < Rb {
		Rc = eL
		goto qf
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = Rb + 1
	apk = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Rc = apk
qf:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Rc
	Rd = m.G1
	apl = *(*int32)(unsafe.Add(a, uint32(Rd)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = apl
	vJ = 0
	apm = *(*int32)(unsafe.Add(a, uint32(Rd)+uint32(_consts[37])))
	bF = m.Env.PyObject_VectorcallMethod(m, apm, b+160, int32(-2147483646), vJ)
	a = m.M
	apn = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn5678(m, apn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = vJ
	Re = 503
	if bF != 0 {
		goto qg
	}
	Rf = 0
	wd = Re
	we = vJ
	wf = Rf
	wg = Rf
	goto bk
qc:
	Q7 = 0
	Q8 = m.Env.PyObject_IsTrue(m, bE)
	a = m.M
	if Q8 < Q7 {
		Tb = Q6
		Tc = bE
		Td = Q7
		goto dW
	}
	Q9 = Q8
	goto qd
c:
	if bp == 0 {
		goto cx
	}
	Rp = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < Rp {
		goto cx
	}
	Rq = Rp + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = Rq
	if Rq != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
cx:
	Rr = m.G1
	apz = *(*int32)(unsafe.Add(a, uint32(Rr)+uint32(_consts[9])))
	vL = *(*int32)(unsafe.Add(a, uint32(Rr)+uint32(_consts[94])))
	apA = *(*int32)(unsafe.Add(a, uint32(vL)+12))
	m0 = m.Env.X_PyDict_GetItem_KnownHash(m, apz, vL, apA)
	a = m.M
	if m0 == 0 {
		goto qh
	}
	Rs = *(*int32)(unsafe.Add(a, uint32(m0)))
	if 1073741823 < Rs {
		goto qi
	}
	*(*int32)(unsafe.Add(a, uint32(m0))) = Rs + 1
qi:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = m0
	p7 = m0
qj:
	apE = *(*int32)(unsafe.Add(a, uint32(p7)+4))
	apF = m.G32
	if apE == apF {
		goto qk
	}
	fM = 0
	p8 = cT
	p9 = -2147483646
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fM
	apG = *(*int32)(unsafe.Add(a, uint32(b)+200))
	qa = Fn5695(m, apG, p8, p9)
	a = m.M
	if fM == 0 {
		goto cz
	}
	Rz = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < Rz {
		goto cz
	}
	RA = Rz + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = RA
	if RA != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
cz:
	vR = *(*int32)(unsafe.Add(a, uint32(b)+200))
	RB = *(*int32)(unsafe.Add(a, uint32(vR)))
	if 1073741823 < RB {
		goto hr
	}
	RC = RB + -1
	*(*int32)(unsafe.Add(a, uint32(vR))) = RC
	if RC != 0 {
		goto hr
	}
	m.Env.X_Py_Dealloc(m, vR)
	a = m.M
hr:
	RD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = RD
	if qa != 0 {
		goto ql
	}
	RE = RD
qm:
	RK = 507
	RL = RE
	RM = 0
	goto gD
qg:
	apo = m.G26
	if bF == apo {
		goto hs
	}
	app = m.G14
	if bF == app {
		goto hs
	}
	apq = m.G5
	if bF != apq {
		goto qn
	}
hs:
	apr = m.G26
	Ri = base.B2i32(bF == apr)
qo:
	hW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if Ri != 0 {
		goto qp
	}
	if 1073741823 < hW {
		goto ht
	}
	Rj = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = Rj
	if Rj != 0 {
		goto ht
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ht:
	aps = m.G26
	if by == aps {
		goto hu
	}
	apt = m.G14
	if by == apt {
		goto hu
	}
	apu = m.G5
	if by != apu {
		goto qq
	}
hu:
	apv = m.G26
	Rm = base.B2i32(by == apv)
qr:
	if Rm == 0 {
		goto qs
	}
	Rn = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < Rn {
		bS = by
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = Rn + 1
	bS = by
	goto c
qe:
	if 1073741823 < hV {
		bS = bE
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = hV + 1
	if hV == 1073741823 {
		bS = bE
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = hV
	if hV != 0 {
		bS = bE
		goto c
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	bS = bE
	goto c
qn:
	Rg = 0
	Rh = m.Env.PyObject_IsTrue(m, bF)
	a = m.M
	if Rh < Rg {
		Tb = Re
		Tc = bF
		Td = Rg
		goto dW
	}
	Ri = Rh
	goto qo
qp:
	if 1073741823 < hW {
		bS = bF
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = hW + 1
	if hW == 1073741823 {
		bS = bF
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = hW
	if hW != 0 {
		bS = bF
		goto c
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	bS = bF
	goto c
qq:
	Rk = 0
	Rl = m.Env.PyObject_IsTrue(m, by)
	a = m.M
	if Rk <= Rl {
		Rm = Rl
		goto qr
	}
	Te = 504
	Tf = Rk
	Tg = 0
	goto dV
qs:
	apw = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(apw)+uint32(_consts[97])))
	Ro = *(*int32)(unsafe.Add(a, uint32(vK)))
	if 1073741823 < Ro {
		bS = vK
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(vK))) = Ro + 1
	apx = m.G1
	apy = *(*int32)(unsafe.Add(a, uint32(apx)+uint32(_consts[97])))
	bS = apy
	goto c
hv:
	goto o1
ql:
	RF = *(*int32)(unsafe.Add(a, uint32(qa)))
	if 1073741823 < RF {
		goto hw
	}
	RG = RF + -1
	*(*int32)(unsafe.Add(a, uint32(qa))) = RG
	if RG != 0 {
		goto hw
	}
	m.Env.X_Py_Dealloc(m, qa)
	a = m.M
hw:
	RH = 0
	apH = m.G1
	apI = *(*int32)(unsafe.Add(a, uint32(apH)+uint32(_consts[60])))
	apJ = m.Env.PyObject_SetItem(m, eL, apI, bS)
	a = m.M
	if RH <= apJ {
		hN = bn
		hO = uY
		eH = bt
		bD = eK
		du = eL
		cQ = eM
		cR = c4
		bx = c5
		bo = c6
		bs = by
		bp = bS
		goto oP
	}
	RI = 508
	RJ = RH
	goto hv
qh:
	Rt = m.Env.PyErr_Occurred(m)
	a = m.M
	if Rt == 0 {
		goto hx
	}
	apB = m.G20
	apC = *(*int32)(unsafe.Add(a, uint32(apB)))
	apD = m.Env.PyErr_GivenExceptionMatches(m, Rt, apC)
	a = m.M
	if apD != 0 {
		goto qt
	}
	Ru = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Ru
	RE = Ru
	goto qm
hx:
	vM = Fn5700(m, vL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = vM
	if vM != 0 {
		p7 = vM
		goto qj
	}
	RI = 507
	RJ = vI
	goto hv
qt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto hx
qk:
	vN = *(*int32)(unsafe.Add(a, uint32(p7)+8))
	m1 = *(*int32)(unsafe.Add(a, uint32(p7)+12))
	Rv = *(*int32)(unsafe.Add(a, uint32(m1)))
	if 1073741823 < Rv {
		goto qu
	}
	*(*int32)(unsafe.Add(a, uint32(m1))) = Rv + 1
qu:
	Rw = *(*int32)(unsafe.Add(a, uint32(vN)))
	if 1073741823 < Rw {
		goto qv
	}
	*(*int32)(unsafe.Add(a, uint32(vN))) = Rw + 1
qv:
	vO = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = vN
	vP = 3
	vQ = b + 160
	Rx = *(*int32)(unsafe.Add(a, uint32(vO)))
	if 1073741823 < Rx {
		fM = m1
		p8 = vQ
		p9 = vP
		goto cy
	}
	Ry = Rx + -1
	*(*int32)(unsafe.Add(a, uint32(vO))) = Ry
	if Ry != 0 {
		fM = m1
		p8 = vQ
		p9 = vP
		goto cy
	}
	m.Env.X_Py_Dealloc(m, vO)
	a = m.M
	fM = m1
	p8 = vQ
	p9 = vP
	goto cy
cA:
	goto jo
qw:
	S2 = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < S2 {
		ew = l
		cV = i
		bG = H
		bH = I
		bq = j
		bk = G
		bh = F
		bb = E
		aZ = N
		a0 = O
		a1 = P
		a2 = Q
		a3 = R
		V = S
		Y = U
		X = T
		J = bg
		L = bf
		K = bc
		n = bd
		k = be
		o = bT
		r = bU
		s = bV
		t = bW
		u = bX
		v = bY
		w = bZ
		x = b0
		y = b1
		z = b2
		A = b3
		B = b4
		p = bM
		ex = ow
		goto a6
	}
	S3 = S2 + -1
	*(*int32)(unsafe.Add(a, uint32(jn))) = S3
	if S3 != 0 {
		ew = l
		cV = i
		bG = H
		bH = I
		bq = j
		bk = G
		bh = F
		bb = E
		aZ = N
		a0 = O
		a1 = P
		a2 = Q
		a3 = R
		V = S
		Y = U
		X = T
		J = bg
		L = bf
		K = bc
		n = bd
		k = be
		o = bT
		r = bU
		s = bV
		t = bW
		u = bX
		v = bY
		w = bZ
		x = b0
		y = b1
		z = b2
		A = b3
		B = b4
		p = bM
		ex = ow
		goto a6
	}
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
	ew = l
	cV = i
	bG = H
	bH = I
	bq = j
	bk = G
	bh = F
	bb = E
	aZ = N
	a0 = O
	a1 = P
	a2 = Q
	a3 = R
	V = S
	Y = U
	X = T
	J = bg
	L = bf
	K = bc
	n = bd
	k = be
	o = bT
	r = bU
	s = bV
	t = bW
	u = bX
	v = bY
	w = bZ
	x = b0
	y = b1
	z = b2
	A = b3
	B = b4
	p = bM
	ex = ow
	goto a6
hy:
	eQ = SZ
	eR = S0
	eS = S1
	eT = d
	eU = e
	eV = c
	eW = l
	eX = g
	eY = E
	eZ = N
	e0 = O
	e1 = P
	e2 = Q
	e3 = R
	e4 = bc
	e5 = bd
	e6 = be
	e7 = bU
	e8 = bV
	e9 = bW
	fa = bX
	fb = bY
	fc = bZ
	fd = b0
	fe = b1
	ff = b2
	fg = b3
	fh = b4
	fi = bM
	fj = bT
	fk = h
	fl = bf
	fm = bg
	fn = T
	fo = U
	fp = S
	fq = F
	fr = G
	fs = j
	ft = I
	fu = H
	fv = i
	goto d
v:
	aqD = m.G1
	SC = *(*int32)(unsafe.Add(a, uint32(aqD)+uint32(_consts[98])))
	aqE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	SD = *(*int32)(unsafe.Add(a, uint32(aqE)+72))
	if SD == 0 {
		goto qx
	}
	aqF = m.T0[SD].(func(*base.Module, int32, int32) int32)(m, l0, SC)
	a = m.M
	dy = aqF
qy:
	if dy != 0 {
		goto qz
	}
	hZ = 529
	h0 = bR
	goto m
gy:
	jh = Fn5826(m, f, bM)
	a = m.M
	if jh != 0 {
		goto qA
	}
	hZ = 511
	h0 = bR
	goto m
oI:
	apR = m.Env.PyObject_GetAttr(m, l0, RO)
	a = m.M
	dw = apR
	goto oJ
oK:
	apS = m.G26
	if dw == apS {
		goto hz
	}
	apT = m.G14
	if dw == apT {
		goto hz
	}
	apU = m.G5
	if dw != apU {
		goto qB
	}
hz:
	apV = m.G26
	RS = base.B2i32(dw == apV)
qC:
	RT = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < RT {
		goto hA
	}
	RU = RT + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = RU
	if RU != 0 {
		goto hA
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
hA:
	if RS == 0 {
		goto v
	}
	goto gy
qB:
	RQ = 0
	RR = m.Env.PyObject_IsTrue(m, dw)
	a = m.M
	if RQ <= RR {
		RS = RR
		goto qC
	}
	S8 = dw
	S9 = 510
	Ta = RQ
	goto dX
qA:
	dN = Fn5827(m, jh)
	a = m.M
	if dN == 0 {
		SZ = jh
		S0 = 0
		S1 = 511
		goto hy
	}
	RV = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < RV {
		goto hB
	}
	RW = RV + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = RW
	if RW != 0 {
		goto hB
	}
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
hB:
	apW = m.G26
	if dN == apW {
		goto hC
	}
	apX = m.G14
	if dN == apX {
		goto hC
	}
	apY = m.G5
	if dN != apY {
		goto qD
	}
hC:
	apZ = m.G26
	RZ = base.B2i32(dN == apZ)
qE:
	R0 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < R0 {
		goto hD
	}
	R1 = R0 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = R1
	if R1 != 0 {
		goto hD
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
hD:
	if RZ != 0 {
		goto v
	}
	R2 = 515
	b5 = m.Env.PyDict_New(m)
	a = m.M
	if b5 != 0 {
		goto qF
	}
	S6 = R2
	S7 = 0
	goto dY
qD:
	RX = 0
	RY = m.Env.PyObject_IsTrue(m, dN)
	a = m.M
	if RX <= RY {
		RZ = RY
		goto qE
	}
	ab = g
	ac = f
	ad = 511
	ae = q
	af = C
	ag = D
	ah = d
	ai = e
	aj = c
	ak = l
	al = i
	am = H
	an = I
	ao = j
	ap = G
	aq = F
	ar = E
	as = N
	at = O
	au = P
	av = Q
	aw = R
	ax = S
	ay = U
	az = T
	aA = bg
	aB = bf
	aC = bc
	aD = bd
	aE = be
	aF = bT
	aG = bU
	aH = bV
	aI = bW
	aJ = bX
	aK = bY
	aL = bZ
	aM = b0
	aN = b1
	aO = b2
	aP = b3
	aQ = b4
	aR = bM
	aS = dN
	aT = h
	aU = RX
	goto a
qF:
	vU = 0
	R3 = m.G1
	ap0 = *(*int32)(unsafe.Add(a, uint32(R3)+uint32(_consts[60])))
	ap1 = *(*int32)(unsafe.Add(a, uint32(R3)+uint32(_consts[99])))
	ap2 = m.Env.PyDict_SetItem(m, b5, ap0, ap1)
	a = m.M
	if ap2 < vU {
		jo = b5
		jp = R2
		jq = vU
		goto t
	}
	dx = m.Env.PyDict_New(m)
	a = m.M
	if dx == 0 {
		jo = b5
		jp = 517
		jq = vU
		goto t
	}
	R4 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = R4
	vV = 518
	m2 = 0
	if R4 == m2 {
		qh = dx
		qi = b5
		qj = vV
		qk = m2
		goto K
	}
	hX = m.Env.PyDict_New(m)
	a = m.M
	if hX == 0 {
		qh = dx
		qi = b5
		qj = vV
		qk = m2
		goto K
	}
	ap3 = m.G1
	ap4 = *(*int32)(unsafe.Add(a, uint32(ap3)+uint32(_consts[100])))
	ji = Fn5692(m, ap4)
	a = m.M
	if ji == 0 {
		S4 = m2
		goto dZ
	}
	ap5 = m.G1
	ap6 = *(*int32)(unsafe.Add(a, uint32(ap5)+uint32(_consts[101])))
	jj = m.Env.PyNumber_Add(m, ji, ap6)
	a = m.M
	if jj == 0 {
		wa = ji
		wb = m2
		wc = 0
		goto bl
	}
	R5 = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < R5 {
		goto hE
	}
	R6 = R5 + -1
	*(*int32)(unsafe.Add(a, uint32(ji))) = R6
	if R6 != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, ji)
	a = m.M
hE:
	R7 = 0
	ap7 = m.G1
	ap8 = *(*int32)(unsafe.Add(a, uint32(ap7)+uint32(_consts[102])))
	ap9 = m.Env.PyDict_SetItem(m, hX, ap8, jj)
	a = m.M
	if !(R7 <= ap9) {
		wa = 0
		wb = jj
		wc = R7
		goto bl
	}
	R8 = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < R8 {
		goto hF
	}
	R9 = R8 + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = R9
	if R9 != 0 {
		goto hF
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
hF:
	aqa = m.G1
	Sa = 0
	aqb = *(*int32)(unsafe.Add(a, uint32(b)+200))
	aqc = *(*int32)(unsafe.Add(a, uint32(aqa)+uint32(_consts[76])))
	aqd = m.Env.PyDict_SetItem(m, aqb, aqc, hX)
	a = m.M
	if aqd < Sa {
		S4 = Sa
		goto dZ
	}
	Sb = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < Sb {
		goto hG
	}
	Sc = Sb + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = Sc
	if Sc != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
hG:
	Sd = 0
	aqe = m.G1
	aqf = *(*int32)(unsafe.Add(a, uint32(aqe)+uint32(_consts[80])))
	aqg = *(*int32)(unsafe.Add(a, uint32(b)+200))
	aqh = m.Env.PyDict_SetItem(m, dx, aqf, aqg)
	a = m.M
	if !(Sd <= aqh) {
		v7 = dx
		v8 = 517
		v9 = Sd
		goto cA
	}
	vW = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Se = *(*int32)(unsafe.Add(a, uint32(vW)))
	if 1073741823 < Se {
		goto hH
	}
	Sf = Se + -1
	*(*int32)(unsafe.Add(a, uint32(vW))) = Sf
	if Sf != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, vW)
	a = m.M
hH:
	vX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = vX
	aqi = m.G1
	aqj = *(*int32)(unsafe.Add(a, uint32(aqi)+uint32(_consts[75])))
	aqk = m.Env.PyDict_SetItem(m, b5, aqj, dx)
	a = m.M
	if !(vX <= aqk) {
		v7 = dx
		v8 = 515
		v9 = vX
		goto cA
	}
	Sg = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < Sg {
		goto hI
	}
	Sh = Sg + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = Sh
	if Sh != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
hI:
	vY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Si = *(*int32)(unsafe.Add(a, uint32(vY)+4))
	aql = m.G9
	aqm = m.G1
	Sj = *(*int32)(unsafe.Add(a, uint32(aqm)+uint32(_consts[59])))
	if Si == aql {
		goto qG
	}
	aqn = m.G10
	if Si != aqn {
		goto qH
	}
qG:
	aqo = Fn5809(m, vY, Sj)
	a = m.M
	hY = aqo
qI:
	if hY != 0 {
		goto qJ
	}
	jo = b5
	jp = 514
	jq = 0
	goto t
qH:
	aqp = m.Env.PyObject_GetItem(m, vY, Sj)
	a = m.M
	hY = aqp
	goto qI
qJ:
	Sk = 0
	aqq = m.Env.PyObject_SetItem(m, hY, bM, b5)
	a = m.M
	if !(Sk <= aqq) {
		v7 = hY
		v8 = 514
		v9 = Sk
		goto cA
	}
	Sl = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < Sl {
		goto hJ
	}
	Sm = Sl + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = Sm
	if Sm != 0 {
		goto hJ
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
hJ:
	Sn = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < Sn {
		goto hK
	}
	So = Sn + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = So
	if So != 0 {
		goto hK
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
hK:
	qb = 0
	aqr = m.G1
	aqs = *(*int32)(unsafe.Add(a, uint32(aqr)+uint32(_consts[103])))
	Sp = m.Env.PyDict_Contains(m, D, aqs)
	a = m.M
	if !(qb <= Sp) {
		S6 = 522
		S7 = qb
		goto dY
	}
	if Sp != 0 {
		goto v
	}
	Sq = 525
	c7 = m.Env.PyDict_New(m)
	a = m.M
	if c7 == 0 {
		ab = g
		ac = f
		ad = Sq
		ae = q
		af = C
		ag = D
		ah = d
		ai = e
		aj = c
		ak = l
		al = i
		am = H
		an = I
		ao = j
		ap = G
		aq = F
		ar = E
		as = N
		at = O
		au = P
		av = Q
		aw = R
		ax = S
		ay = U
		az = T
		aA = bg
		aB = bf
		aC = bc
		aD = bd
		aE = be
		aF = bT
		aG = bU
		aH = bV
		aI = bW
		aJ = bX
		aK = bY
		aL = bZ
		aM = b0
		aN = b1
		aO = b2
		aP = b3
		aQ = b4
		aR = bM
		aS = 0
		aT = h
		aU = qb
		goto a
	}
	aqt = m.G1
	aqu = *(*int32)(unsafe.Add(a, uint32(aqt)+uint32(_consts[104])))
	jk = Fn5692(m, aqu)
	a = m.M
	if jk == 0 {
		jo = c7
		jp = Sq
		jq = qb
		goto t
	}
	Sr = 0
	Ss = 525
	aqv = m.G1
	aqw = *(*int32)(unsafe.Add(a, uint32(aqv)+uint32(_consts[103])))
	aqx = m.Env.PyDict_SetItem(m, c7, aqw, jk)
	a = m.M
	if aqx < Sr {
		qh = jk
		qi = c7
		qj = Ss
		qk = Sr
		goto K
	}
	St = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < St {
		goto hL
	}
	Su = St + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = Su
	if Su != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, jk)
	a = m.M
hL:
	aqy = m.G1
	aqz = *(*int32)(unsafe.Add(a, uint32(aqy)+uint32(_consts[105])))
	jl = Fn5692(m, aqz)
	a = m.M
	if jl == 0 {
		jo = c7
		jp = 526
		jq = 0
		goto t
	}
	Sv = 0
	aqA = m.G1
	aqB = *(*int32)(unsafe.Add(a, uint32(aqA)+uint32(_consts[101])))
	aqC = m.Env.PyDict_SetItem(m, c7, aqB, jl)
	a = m.M
	if aqC < Sv {
		qh = jl
		qi = c7
		qj = Ss
		qk = Sv
		goto K
	}
	Sw = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < Sw {
		goto hM
	}
	Sx = Sw + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = Sx
	if Sx != 0 {
		goto hM
	}
	m.Env.X_Py_Dealloc(m, jl)
	a = m.M
hM:
	qc = Fn5825(m, D, c7)
	a = m.M
	if qc == 0 {
		jo = c7
		jp = 523
		jq = 0
		goto t
	}
	Sy = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < Sy {
		goto hN
	}
	Sz = Sy + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = Sz
	if Sz != 0 {
		goto hN
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
hN:
	SA = *(*int32)(unsafe.Add(a, uint32(qc)))
	if 1073741823 < SA {
		goto v
	}
	SB = SA + -1
	*(*int32)(unsafe.Add(a, uint32(qc))) = SB
	if SB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, qc)
	a = m.M
	goto v
qx:
	aqG = m.Env.PyObject_GetAttr(m, l0, SC)
	a = m.M
	dy = aqG
	goto qy
qz:
	aqH = m.G26
	if dy == aqH {
		goto hO
	}
	aqI = m.G14
	if dy == aqI {
		goto hO
	}
	aqJ = m.G5
	if dy != aqJ {
		goto qK
	}
hO:
	aqK = m.G26
	SG = base.B2i32(dy == aqK)
qL:
	SH = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < SH {
		goto hP
	}
	SI = SH + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = SI
	if SI != 0 {
		goto hP
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
hP:
	if SG == 0 {
		goto cB
	}
	aqL = m.G1
	aqM = *(*int32)(unsafe.Add(a, uint32(aqL)+uint32(_consts[94])))
	SJ = Fn5692(m, aqM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = SJ
	vZ = 530
	if SJ == 0 {
		hZ = vZ
		h0 = bR
		goto m
	}
	aqN = m.G1
	SK = *(*int32)(unsafe.Add(a, uint32(aqN)+uint32(_consts[98])))
	aqO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	SL = *(*int32)(unsafe.Add(a, uint32(aqO)+72))
	if SL == 0 {
		goto qM
	}
	aqP = m.T0[SL].(func(*base.Module, int32, int32) int32)(m, l0, SK)
	a = m.M
	jm = aqP
qN:
	if jm == 0 {
		hZ = vZ
		h0 = bR
		goto m
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	aqR = *(*int32)(unsafe.Add(a, uint32(v0)+4))
	aqS = m.G32
	if aqR == aqS {
		goto qO
	}
	qd = -2147483646
	qe = cT
	m4 = 0
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = m4
	aqT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aqT
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jm
	aqU = *(*int32)(unsafe.Add(a, uint32(b)+200))
	qf = Fn5695(m, aqU, qe, qd)
	a = m.M
	Fn5678(m, m4)
	a = m.M
	SQ = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < SQ {
		goto hQ
	}
	SR = SQ + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = SR
	if SR != 0 {
		goto hQ
	}
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
hQ:
	v5 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	SS = *(*int32)(unsafe.Add(a, uint32(v5)))
	if 1073741823 < SS {
		goto hR
	}
	ST = SS + -1
	*(*int32)(unsafe.Add(a, uint32(v5))) = ST
	if ST != 0 {
		goto hR
	}
	m.Env.X_Py_Dealloc(m, v5)
	a = m.M
hR:
	v6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v6
	if qf == v6 {
		hZ = vZ
		h0 = v6
		goto m
	}
	SU = *(*int32)(unsafe.Add(a, uint32(qf)))
	if 1073741823 < SU {
		goto cB
	}
	SV = SU + -1
	*(*int32)(unsafe.Add(a, uint32(qf))) = SV
	if SV != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, qf)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l
	SW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < SW {
		SX = l
		goto qP
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = SW + 1
	aqV = *(*int32)(unsafe.Add(a, uint32(b)+200))
	SX = aqV
qP:
	qg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = qg
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = SX
	aqW = m.G1
	aqX = *(*int32)(unsafe.Add(a, uint32(aqW)+uint32(_consts[106])))
	jn = m.Env.PyObject_VectorcallMethod(m, aqX, b+160, int32(-2147483647), qg)
	a = m.M
	aqY = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn5678(m, aqY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = qg
	if jn != 0 {
		goto qQ
	}
	hZ = 531
	h0 = qg
	goto m
qK:
	SE = 0
	SF = m.Env.PyObject_IsTrue(m, dy)
	a = m.M
	if SE <= SF {
		SG = SF
		goto qL
	}
	S8 = dy
	S9 = 529
	Ta = SE
	goto dX
qM:
	aqQ = m.Env.PyObject_GetAttr(m, l0, SK)
	a = m.M
	jm = aqQ
	goto qN
qO:
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)+8))
	m3 = *(*int32)(unsafe.Add(a, uint32(v0)+12))
	SM = *(*int32)(unsafe.Add(a, uint32(m3)))
	if 1073741823 < SM {
		goto qR
	}
	*(*int32)(unsafe.Add(a, uint32(m3))) = SM + 1
qR:
	SN = *(*int32)(unsafe.Add(a, uint32(v1)))
	if 1073741823 < SN {
		goto qS
	}
	*(*int32)(unsafe.Add(a, uint32(v1))) = SN + 1
qS:
	v2 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v1
	v3 = 3
	v4 = b + 160
	SO = *(*int32)(unsafe.Add(a, uint32(v2)))
	if 1073741823 < SO {
		qd = v3
		qe = v4
		m4 = m3
		goto cC
	}
	SP = SO + -1
	*(*int32)(unsafe.Add(a, uint32(v2))) = SP
	if SP != 0 {
		qd = v3
		qe = v4
		m4 = m3
		goto cC
	}
	m.Env.X_Py_Dealloc(m, v2)
	a = m.M
	qd = v3
	qe = v4
	m4 = m3
	goto cC
qQ:
	SY = 0
	aqZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq0 = m.Env.PyDict_SetItem(m, q, jn, aqZ)
	a = m.M
	if SY <= aq0 {
		goto qw
	}
	SZ = jn
	S0 = SY
	S1 = 531
	goto hy
jm:
	Vb = 106588
	goto jn
iZ:
	arc = m.Env.PyList_Append(m, g, gG)
	a = m.M
	if arc == 0 {
		cU = gG
		goto de
	}
	goto i1
iz:
	WF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < WF {
		goto qT
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = WF + 1
qT:
	*(*int32)(unsafe.Add(a, uint32(nl)+16)) = q
	WG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < WG {
		goto qU
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = WG + 1
qU:
	*(*int32)(unsafe.Add(a, uint32(nl)+20)) = C
	WH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < WH {
		goto qV
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = WH + 1
qV:
	*(*int32)(unsafe.Add(a, uint32(nl)+24)) = D
	qS = b
	qT = xC
	qU = nl
	qV = f
	qW = q
	qX = C
	qY = D
	qZ = d
	q0 = e
	q1 = xD
	q2 = xE
	q3 = xF
	q4 = xG
	q5 = xH
	q6 = xI
	q7 = xJ
	q8 = xK
	q9 = xL
	ra = xM
	rb = xN
	rc = xO
	rd = xP
	re = xQ
	rf = xR
	rg = xS
	rh = xT
	ri = xU
	rj = xV
	rk = xW
	rl = xX
	rm = xY
	rn = xZ
	ro = x0
	rp = x1
	rq = x2
	rr = x3
	rs = x4
	rt = x5
	ru = x6
	rv = x7
	rw = x8
	rx = x9
	ry = ya
	rz = yb
	goto hV
cL:
	YZ = nm
	Y0 = nx
	Y1 = no
	Y2 = np
	Y3 = nq
	Y4 = nr
	Y5 = ns
	Y6 = nt
	Y7 = nu
	Y8 = nv
	Y9 = nw
	Za = oa
	Zb = n9
	Zc = n8
	Zd = n7
	Ze = n6
	Zf = n5
	Zg = ny
	Zh = nz
	Zi = nA
	Zj = nB
	Zk = nC
	Zl = nD
	Zm = n4
	Zn = n3
	Zo = n2
	Zp = n1
	Zq = n0
	Zr = nE
	Zs = nF
	Zt = nG
	Zu = nT
	Zv = nH
	Zw = nI
	Zx = nJ
	Zy = nK
	Zz = nL
	ZA = nM
	ZB = nN
	ZC = nO
	ZD = nP
	ZE = nQ
	ZF = nR
	ZG = nS
	ZH = nn
	ZI = nU
	ZJ = nV
	ZK = nW
	ZL = nX
	ZM = nY
	ZN = nZ
	goto cK
}
func Fn6904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, mo, b, c, mp, mq, fh, mr, ms, mt, fi, mu, dy, mv, bm, fj int32
	var fk, mw, mx, my, fl, dz, fm, dA, fn, dB, mz, dC, mA, dD, mB, fo int32
	var dE, mC, mD, mE, dF, dG, dH, dI, fp, bn, mF, mG, mH, bo, bp, bq int32
	var br, fq, fr, fs, ft, fu, fv, mI, bs, mJ, mK, dJ, mL, mM, mN, fw int32
	var dK, dL, dM, fx, dN, mO, mP, mQ, fy, fz, dO, dP, mR, dQ, dR, dS int32
	var fA, fB, fC, mS, fD, fE, am, mT, mU, ch, dT, fF, fG, fH, fI, a1 int32
	var fJ, fK, fL, mV, mW, mX, fM, dU, fN, fO, dV, fP, fQ, fR, fS, an int32
	var fT, fU, mY, dW, mZ, bt, fV, fW, m0, m1, m2, fX, a2, fY, m3, m4 int32
	var dX, fZ, f0, f1, f2, ao, f3, f4, m5, dY, m6, bu, f5, f6, m7, m8 int32
	var m9, f7, dZ, bv, f8, na, nb, d0, f9, ga, gb, gc, gd, d1, ge, nc int32
	var d2, nd, bw, gf, gg, ne, nf, ng, gh, L, nh, ni, ci, d3, gi, gj int32
	var gk, gl, gm, bx, gn, gp, d4, nj, cj, gq, gr, gs, gt, gu, by, nk int32
	var nl, a3, d5, nm, nn, N, no, np, ck, d6, gv, gw, gx, gy, bz, d7 int32
	var gz, gA, d8, bA, gB, gC, gD, gE, gF, gG, nq, cl, bB, gH, gI, gJ int32
	var nr, d9, aD, ns, gK, ea, gL, eb, gM, nt, gN, x, nu, nv, gO, nw int32
	var nx, gP, gQ, ny, ec, nz, bC, gR, gS, nA, nB, nC, gT, a4, gU, gV int32
	var O, nD, nE, a5, bD, gW, gX, ed, gY, gZ, aE, cm, cn, co, ee, nF int32
	var cp, g0, g1, g2, g3, ef, a6, nG, g4, g5, aF, nH, g6, g7, g8, ap int32
	var g9, nI, ha, hb, aG, hc, hd, he, cq, nJ, hf, aH, nK, cr, cs, hg int32
	var hh, hi, hj, a7, bE, hk, hl, eg, bF, hm, hn, ho, hp, hq, hr, hs int32
	var ht, nL, nM, nN, nO, nP, ct, hu, hv, cu, bG, P, Q, hw, hx, nQ int32
	var eh, aI, nR, hy, ei, hz, ej, hA, nS, aq, ar, as, ek, nT, nU, nV int32
	var nW, hB, hC, nX, el, nY, bH, hD, hE, nZ, n0, n1, hF, R, n2, n3 int32
	var cv, em, hG, hH, hI, hJ, hK, a8, hL, hM, n4, n5, n6, n7, n8, bI int32
	var n9, hN, oa, cw, hO, hP, en, hQ, hR, hS, hT, bJ, hU, hV, hW, hX int32
	var hY, ob, oc, od, cx, hZ, h0, oe, a9, S, T, U, V, W, of, h1 int32
	var og, h2, oh, oi, D, h3, oj, ok, ol, om, h4, h5, h6, h7, h8, cy int32
	var on, oo, X, cz, op, h9, eo, oq, ia, or, os, aJ, ot, ou, cA, ep int32
	var ib, ic, id, ie, bK, eq, ig, ih, ba, ii, ij, ik, il, im, in, cB int32
	var io, ip, er, iq, ov, bL, ow, ox, oy, cC, ir, is, oz, it, iu, iv int32
	var iw, oA, oB, ix, es, iy, iz, oC, oD, aK, aL, et, iA, iB, oE, oF int32
	var cD, eu, ev, ew, ex, ey, n, o, p, q, h, v, E, cE, iC, iD int32
	var iE, iF, iG, cF, iH, iI, cG, iJ, iK, iL, oG, oH, oI, bb, oJ, iM int32
	var oK, oL, oM, iN, oN, oO, oP, oQ, aM, iO, iP, iQ, iR, iS, iT, iU int32
	var oR, iV, oS, oT, oU, oV, oW, iW, oX, J, at, bM, au, av, bc, oY int32
	var oZ, o0, o1, o2, ez, iX, iY, o3, o4, o5, o6, eA, Y, bd, Z, aa int32
	var iZ, cH, i0, i1, i2, i3, cI, i4, i5, cJ, i6, i7, i8, cK, i9, ja int32
	var jb, cL, jc, jd, je, cM, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo int32
	var F, y, o7, jp, o8, jq, o9, pa, pb, jr, pc, pd, pe, pf, aN, js int32
	var jt, ju, jv, jw, jx, jy, pg, ph, pi, pj, cN, jz, jA, eB, eC, cO int32
	var jB, i, f, cP, jC, jD, cQ, jE, jF, cR, jG, jH, jI, eD, eE, eF int32
	var be, bf, pk, jJ, pl, pm, pn, jK, po, pp, pq, pr, aO, jL, jM, jN int32
	var jO, jP, jQ, jR, ps, jS, pt, pu, aw, ab, K, j, ax, aP, aQ, ay int32
	var aR, pv, pw, px, py, pz, eG, jT, jU, pA, eH, bN, bO, aS, bP, bQ int32
	var pB, pC, bR, jV, bS, bT, bU, bV, jW, jX, cS, jY, jZ, j0, j1, j2 int32
	var j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, cT, pD, kd, cU, ke, kf int32
	var kg, kh, ki, kj, bW, bX, ac, bY, az, kk, kl, cV, km, kn, ko, cW int32
	var kp, kq, A, bg, k, ad, aT, pE, kr, pF, ks, pG, pH, pI, kt, pJ int32
	var pK, pL, pM, aA, ku, kv, kw, kx, ky, kz, eI, pN, cX, kA, kB, cY int32
	var cZ, eJ, c0, c1, eK, kC, c2, c3, bZ, c4, w, B, e, aU, kD, pO int32
	var eL, pP, b0, eM, kE, kF, pQ, pR, pS, eN, c5, pT, c6, b1, pU, kG int32
	var eO, c7, pV, kH, pW, kI, pX, pY, G, pZ, kJ, p0, kK, p1, p2, kL int32
	var eP, p3, p4, p5, p6, eQ, p7, p8, p9, qa, c8, kM, kN, kO, kP, kQ int32
	var qb, eR, qc, b2, eS, kR, kS, qd, qe, qf, eT, qg, b3, c9, qh, kT int32
	var kU, da, qi, kV, qj, kW, qk, ql, ae, qm, kX, qn, kY, qo, qp, kZ int32
	var qq, qr, qs, qt, k0, k1, eU, k2, db, k3, k4, k5, k6, qu, qv, qw int32
	var qx, k7, k8, qy, H, C, I, qz, eV, b4, d, aV, aB, dc, k9, la int32
	var lb, dd, lc, ld, le, de, lf, lg, lh, af, eW, qA, li, lj, lk, eX int32
	var ll, b5, lm, eY, ln, bh, eZ, bi, lo, qB, e0, qC, b6, e1, lp, lq int32
	var qD, qE, qF, df, qG, dg, b7, qH, lr, dh, qI, ls, qJ, lt, qK, qL int32
	var z, lu, qM, lv, qN, lw, qO, qP, lx, e2, ly, e3, di, lz, lA, lB int32
	var lC, qQ, qR, qS, qT, lD, lE, qU, lF, qV, e4, qW, b8, e5, lG, lH int32
	var qX, qY, qZ, dj, q0, b9, dk, q1, lI, e6, dl, q2, lJ, q3, lK, q4 int32
	var q5, ag, lL, q6, lM, q7, lN, q8, q9, e7, lO, lP, lQ, ra, e8, e9 int32
	var dm, lR, lS, lT, lU, rb, rc, rd, re, lV, lW, lX, rf, rg, rh, aW int32
	var aX, aY, ah, ai, ri, dn, rj, rk, lY, do, lZ, l3, l4, l5, l6, l7 int32
	var bj, dp, dq, rl, rm, dr, l8, l9, ma, mb, mc, md, ca, fa, fb, fc int32
	var fd, me, r, s, g, l, t, u, ds, mf, mg, mh, mi, cb, cc, cd int32
	var ce, cf, mj, mk, aC, aZ, aj, a0, dt, ml, mm, rn, mn, cg, du, ak int32
	var ro, bk, bl int32
	var fe, dv, dw, dx, ff, fg int64
	_ = rm
	al = 0
	mo = m.G0
	b = mo - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	mp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch mp {
	case 0:
		goto b8
	case 1:
		goto b9
	case 2:
		goto ca
	case 3:
		goto cb
	case 4:
		goto cc
	case 5:
		goto cd
	case 6:
		goto ce
	case 7:
		goto cf
	case 8:
		goto cg
	default:
		bk = b
		bl = al
	}
k:
	m.G0 = bk + 64
	return bl
e:
	ro = *(*int32)(unsafe.Add(a, uint32(ak)+60))
	bk = ak
	bl = ro
	goto k
p:
	*(*int32)(unsafe.Add(a, uint32(cg)+56)) = -1
	Fn6244(m, cg)
	a = m.M
	ak = du
	goto e
g:
	dt = *(*int32)(unsafe.Add(a, uint32(aj)+44))
	if dt == 0 {
		goto v
	}
	ml = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < ml {
		goto v
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = mm
	if mm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
v:
	rn = *(*int32)(unsafe.Add(a, uint32(aZ)+88))
	if rn == 0 {
		cg = aC
		du = aj
		goto p
	}
	Fn6671(m, 1)
	a = m.M
	mn = m.G1
	Fn6231(m, mn+26855, a0, mn+2714)
	a = m.M
	cg = aC
	du = aj
	goto p
w:
	mj = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < mj {
		aC = cb
		aZ = cc
		aj = cd
		a0 = cf
		goto g
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = mk
	if mk != 0 {
		aC = cb
		aZ = cc
		aj = cd
		a0 = cf
		goto g
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	aC = cb
	aZ = cc
	aj = cd
	a0 = cf
	goto g
b:
	ds = *(*int32)(unsafe.Add(a, uint32(l)+56))
	if ds == 0 {
		goto x
	}
	mf = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < mf {
		goto x
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = mg
	if mg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
x:
	if g == 0 {
		goto y
	}
	mh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < mh {
		goto y
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = mi
	if mi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if t == 0 {
		aC = r
		aZ = s
		aj = l
		a0 = u
		goto g
	}
	cb = r
	cc = s
	cd = l
	ce = t
	cf = u
	goto w
z:
	me = 0
	r = fa
	s = fb
	g = me
	l = fc
	t = me
	u = fd
	goto b
aD:
	r = l0
	s = l1
	g = 0
	l = b
	t = an
	u = 2607
	goto b
aE:
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dc
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dc
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = dc
	if b4 == dc {
		goto A
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < k9 {
		goto A
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = la
	if la != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
A:
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = lb
	dd = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if dd == lb {
		goto B
	}
	lc = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < lc {
		goto B
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = ld
	if ld != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
B:
	le = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = le
	de = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if de == le {
		goto C
	}
	lf = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < lf {
		goto C
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = lg
	if lg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
C:
	lh = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	af = *(*int32)(unsafe.Add(a, uint32(lh)))
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(lh))) = eW
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = eW
	if af == eW {
		goto ch
	}
	qA = m.G5
	if af != qA {
		goto ci
	}
ch:
	li = 0
	if af == li {
		goto D
	}
	lj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < lj {
		goto D
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = lk
	if lk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
D:
	ln = 0
	bh = ln
	eZ = li
	bi = ln
cj:
	Fn6672(m, aB, d+48, d+36, d+40)
	a = m.M
	lo = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[107])))
	e0 = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[108])))
	qC = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, qB, e0, qC)
	a = m.M
	if b6 == 0 {
		goto ck
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < e1 {
		dg = e1
		b7 = b6
		goto aF
	}
	lp = e1 + 1
	*(*int32)(unsafe.Add(a, uint32(b6))) = lp
	dg = lp
	b7 = b6
aF:
	qH = *(*int32)(unsafe.Add(a, uint32(aV)+28))
	if 1073741823 < dg {
		goto aG
	}
	lr = dg + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = lr
	if lr != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	if qH != b7 {
		goto cl
	}
	qI = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[109])))
	qJ = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(qJ)+72))
	if lt == 0 {
		goto cm
	}
	qK = m.T0[lt].(func(*base.Module, int32, int32) int32)(m, dh, ls)
	a = m.M
	z = qK
cn:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = z
	lu = 2626
	if z != 0 {
		goto co
	}
	ah = 0
	ai = lu
f:
	Fn6682(m, aB, bi, eZ, bh)
	a = m.M
	ri = *(*int32)(unsafe.Add(a, uint32(d)+48))
	Fn6136(m, ri)
	a = m.M
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dn
	rj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	Fn6136(m, rj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dn
	rk = *(*int32)(unsafe.Add(a, uint32(d)+40))
	Fn6136(m, rk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = dn
	r = eV
	s = aB
	g = dn
	l = d
	t = ah
	u = ai
	goto b
c:
	qz = *(*int32)(unsafe.Add(a, uint32(C)+56))
	eV = H
	b4 = qz
	d = C
	aV = I
	goto aE
aH:
	kD = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[107])))
	eL = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[108])))
	pP = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, pO, eL, pP)
	a = m.M
	if b0 == 0 {
		goto cp
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eM {
		c6 = eM
		b1 = b0
		goto aI
	}
	kE = eM + 1
	*(*int32)(unsafe.Add(a, uint32(b0))) = kE
	c6 = kE
	b1 = b0
aI:
	pU = *(*int32)(unsafe.Add(a, uint32(aU)+28))
	if 1073741823 < c6 {
		goto aJ
	}
	kG = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = kG
	if kG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aJ:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = eO
	c7 = *(*int32)(unsafe.Add(a, uint32(aU)+44))
	if pU != b1 {
		goto cq
	}
	pV = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[109])))
	pW = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(pW)+72))
	if kI == 0 {
		goto cr
	}
	pX = m.T0[kI].(func(*base.Module, int32, int32) int32)(m, c7, kH)
	a = m.M
	G = pX
cs:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = G
	if G != 0 {
		goto ct
	}
	r = w
	s = B
	g = eO
	l = e
	t = 0
	u = 2626
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(bZ)+36)) = 0
	w = c2
	B = c3
	e = bZ
	aU = c4
	goto aH
aK:
	if 1073741823 < eK {
		c2 = cY
		c3 = cZ
		bZ = c0
		c4 = c1
		goto q
	}
	kC = eK + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = kC
	if kC != 0 {
		c2 = cY
		c3 = cZ
		bZ = c0
		c4 = c1
		goto q
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
	c2 = cY
	c3 = cZ
	bZ = c0
	c4 = c1
	goto q
l:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if aT == 0 {
		w = A
		B = bg
		e = k
		aU = ad
		goto aH
	}
	pE = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[110])))
	pF = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(pF)+64))
	if ks != 0 {
		goto cu
	}
	pG = m.Env.PyObject_Call(m, aT, kr, int32(0))
	a = m.M
	aA = pG
aL:
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = aA
	ku = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ku {
		goto aM
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kv
	if kv != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aM:
	kw = 0
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = kw
	if aA == kw {
		H = A
		C = k
		I = ad
		goto c
	}
	kx = Fn6676(m, A, aA, k+60)
	a = m.M
	ky = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ky {
		goto aN
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kz
	if kz != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aN:
	if kx == 1 {
		goto cv
	}
	if kx != 0 {
		H = A
		C = k
		I = ad
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, uint32(k)+60))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = eI
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = 0
	pN = *(*int32)(unsafe.Add(a, uint32(eI)))
	cY = A
	cZ = bg
	eJ = eI
	c0 = k
	c1 = ad
	eK = pN
	goto aK
m:
	if az == 0 {
		goto E
	}
	kk = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kk {
		goto E
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kl
	if kl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
E:
	cV = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	if cV == 0 {
		goto F
	}
	km = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < km {
		goto F
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = kn
	if kn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
F:
	ko = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+40)) = ko
	cW = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	if cW == ko {
		goto G
	}
	kp = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < kp {
		goto G
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = kq
	if kq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(ac)+36)) = 0
	A = bW
	bg = bX
	k = ac
	ad = bY
	goto l
cw:
	if aP == 0 {
		goto H
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < j4 {
		goto H
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = j5
	if j5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
H:
	j6 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = j6
	if aQ == j6 {
		goto I
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < j7 {
		goto I
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = j8
	if j8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
I:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = j9
	if aR == j9 {
		goto J
	}
	ka = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ka {
		goto J
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kb
	if kb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
J:
	kc = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	cT = *(*int32)(unsafe.Add(a, uint32(kc)))
	pD = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(kc))) = pD
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = kd
	cU = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if cT == kd {
		goto K
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ke {
		goto K
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = kf
	if kf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
K:
	if ay == 0 {
		goto L
	}
	kg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kg {
		goto L
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kh
	if kh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
L:
	if cU == 0 {
		A = aw
		bg = ab
		k = j
		ad = ax
		goto l
	}
	ki = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ki {
		A = aw
		bg = ab
		k = j
		ad = ax
		goto l
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = kj
	if kj != 0 {
		A = aw
		bg = ab
		k = j
		ad = ax
		goto l
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	A = aw
	bg = ab
	k = j
	ad = ax
	goto l
aO:
	jX = *(*int32)(unsafe.Add(a, uint32(jV)+92))
	cS = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jW
	if cS == 0 {
		goto M
	}
	jY = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < jY {
		goto M
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = jZ
	if jZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
M:
	if bU == 0 {
		goto N
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < j0 {
		goto N
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = j1
	if j1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
N:
	if bV == 0 {
		H = bR
		C = bS
		I = bT
		goto c
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < j2 {
		H = bR
		C = bS
		I = bT
		goto c
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = j3
	if j3 != 0 {
		H = bR
		C = bS
		I = bT
		goto c
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	H = bR
	C = bS
	I = bT
	goto c
n:
	pB = *(*int32)(unsafe.Add(a, uint32(aS)+40))
	pC = *(*int32)(unsafe.Add(a, uint32(aS)+36))
	bR = bN
	jV = bO
	bS = aS
	bT = bP
	bU = bQ
	bV = pC
	jW = pB
	goto aO
O:
	pv = m.G26
	if K == pv {
		goto aP
	}
	pw = m.G14
	if K == pw {
		goto aP
	}
	px = m.G5
	if K != px {
		goto cx
	}
aP:
	py = m.G26
	eG = base.B2i32(K == py)
cy:
	jT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jT {
		goto aQ
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jU
	if jU != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aQ:
	if eG < 0 {
		bN = aw
		bO = ab
		aS = j
		bP = ax
		bQ = ay
		goto n
	}
	if eG != 0 {
		goto cw
	}
	pA = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6262(m, pA, aP, aQ, aR)
	a = m.M
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = eH
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = eH
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = eH
	bN = aw
	bO = ab
	aS = j
	bP = ax
	bQ = ay
	goto n
a:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cP == 0 {
		goto P
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jC {
		goto P
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = jD
	if jD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
P:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cQ == 0 {
		goto Q
	}
	jE = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < jE {
		goto Q
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = jF
	if jF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
Q:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cR == 0 {
		goto R
	}
	jG = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < jG {
		goto R
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = jH
	if jH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
R:
	jI = m.G1
	Fn6231(m, jI+26819, i, jI+2714)
	a = m.M
	Fn6672(m, l1, b+44, b+56, b+52)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eF
	be = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if be == 0 {
		bN = l0
		bO = l1
		aS = b
		bP = c
		bQ = f
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	pk = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(pk)+64))
	if jJ != 0 {
		goto cz
	}
	pl = m.Env.PyObject_Call(m, bf, be, int32(0))
	a = m.M
	aO = pl
aR:
	jL = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jL {
		goto aS
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = jM
	if jM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	jN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jN {
		goto aT
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = jO
	if jO != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aT:
	if aO == 0 {
		bN = l0
		bO = l1
		aS = b
		bP = c
		bQ = f
		goto n
	}
	jP = Fn6676(m, l0, aO, b+60)
	a = m.M
	jQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jQ {
		goto aU
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jR
	if jR != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aU:
	if jP == 1 {
		goto cA
	}
	if jP != 0 {
		bN = l0
		bO = l1
		aS = b
		bP = c
		bQ = f
		goto n
	}
	ps = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	aw = l0
	ab = l1
	K = ps
	j = b
	ax = c
	aP = eD
	aQ = eE
	ay = f
	aR = eF
	goto O
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if 1073741823 < eC {
		bW = l0
		bX = l1
		ac = b
		bY = c
		az = cO
		goto m
	}
	jB = eC + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = jB
	if jB != 0 {
		bW = l0
		bX = l1
		ac = b
		bY = c
		az = cO
		goto m
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
	bW = l0
	bX = l1
	ac = b
	bY = c
	az = cO
	goto m
h:
	if y == 0 {
		bW = l0
		bX = l1
		ac = b
		bY = c
		az = F
		goto m
	}
	o7 = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[110])))
	o8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(o8)+64))
	if jq != 0 {
		goto cB
	}
	o9 = m.Env.PyObject_Call(m, y, jp, int32(0))
	a = m.M
	aN = o9
aW:
	js = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < js {
		goto aX
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jt
	if jt != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aX:
	ju = 2612
	if aN == 0 {
		i = ju
		f = F
		goto a
	}
	jv = Fn6676(m, l0, aN, b+60)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jw {
		goto aY
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jx
	if jx != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aY:
	if jv == 1 {
		goto cC
	}
	if jv != 0 {
		i = ju
		f = F
		goto a
	}
	jy = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	pg = *(*int32)(unsafe.Add(a, uint32(jy)))
	eB = jy
	eC = pg
	cO = F
	goto aV
aZ:
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
	F = jm
	y = jo
	goto h
cD:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cJ == 0 {
		goto S
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < i6 {
		goto S
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = i7
	if i7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
S:
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i8
	cK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cK == i8 {
		goto T
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < i9 {
		goto T
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = ja
	if ja != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
T:
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jb
	cL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cL == jb {
		goto U
	}
	jc = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < jc {
		goto U
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = jd
	if jd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
U:
	je = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cM = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(je))) = bM
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jf
	if cM == jf {
		goto V
	}
	jg = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jg {
		goto V
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = jh
	if jh != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
V:
	if at == 0 {
		goto W
	}
	ji = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ji {
		goto W
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jj
	if jj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
W:
	if av == 0 {
		F = au
		y = bc
		goto h
	}
	jk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jk {
		F = au
		y = bc
		goto h
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jl
	if jl != 0 {
		F = au
		y = bc
		goto h
	}
	jm = au
	jn = av
	jo = bc
	goto aZ
j:
	iZ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cH = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = bd
	if cH == 0 {
		goto X
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < i0 {
		goto X
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = i1
	if i1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
X:
	if Y == 0 {
		goto Y
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < i2 {
		goto Y
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = i3
	if i3 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Y:
	cI = 2612
	if aa == 0 {
		i = cI
		f = Z
		goto a
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < i4 {
		i = cI
		f = Z
		goto a
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = i5
	if i5 != 0 {
		i = cI
		f = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	i = cI
	f = Z
	goto a
Z:
	oY = m.G26
	if J == oY {
		goto a0
	}
	oZ = m.G14
	if J == oZ {
		goto a0
	}
	o0 = m.G5
	if J != o0 {
		goto cE
	}
a0:
	o1 = m.G26
	ez = base.B2i32(J == o1)
cF:
	iX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iX {
		goto a1
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iY
	if iY != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a1:
	if ez < 0 {
		Y = at
		bd = bM
		Z = au
		aa = av
		goto j
	}
	if ez != 0 {
		goto cD
	}
	o3 = m.Env.PyThreadState_Get(m)
	a = m.M
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn6262(m, o3, o4, o5, o6)
	a = m.M
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eA
	Y = at
	bd = bM
	Z = au
	aa = av
	goto j
d:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cE == 0 {
		goto aa
	}
	iC = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < iC {
		goto aa
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = iD
	if iD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
aa:
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iE
	if v == iE {
		goto ab
	}
	iF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iF {
		goto ab
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iG
	if iG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ab:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cF == 0 {
		goto ac
	}
	iH = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < iH {
		goto ac
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = iI
	if iI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
ac:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cG == 0 {
		goto ad
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < iJ {
		goto ad
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = iK
	if iK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
ad:
	iL = m.G1
	Fn6231(m, iL+26819, E, iL+2714)
	a = m.M
	Fn6672(m, l1, b+52, b+56, b+44)
	a = m.M
	oG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b))) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = oH
	oI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = oI
	bb = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if bb == 0 {
		Y = n
		bd = o
		Z = p
		aa = q
		goto j
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(oJ)+64))
	if iM != 0 {
		goto cG
	}
	oK = m.Env.PyObject_Call(m, h, bb, int32(0))
	a = m.M
	aM = oK
a2:
	iO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iO {
		goto a3
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iP
	if iP != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a3:
	iQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < iQ {
		goto a4
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = iR
	if iR != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a4:
	if aM == 0 {
		Y = n
		bd = o
		Z = p
		aa = q
		goto j
	}
	iS = Fn6676(m, l0, aM, b+60)
	a = m.M
	iT = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iT {
		goto a5
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iU
	if iU != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a5:
	if iS == 1 {
		goto cH
	}
	if iS != 0 {
		Y = n
		bd = o
		Z = p
		aa = q
		goto j
	}
	oR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iV
	J = oR
	at = n
	bM = o
	au = p
	av = q
	bc = iV
	goto Z
ae:
	n = eu
	o = ev
	p = ew
	q = ex
	h = ey
	v = 0
	E = 2614
	goto d
a6:
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = bL
	m.Env.PyObject_GC_Track(m, cD)
	a = m.M
	bk = b
	bl = cD
	goto k
cI:
	oE = m.G4
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	m.Env.PyErr_SetObject(m, oF, g5)
	a = m.M
	i = ef
	f = x
	goto a
o:
	et = 2612
	iA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iA {
		i = et
		f = aK
		goto a
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iB
	if iB != 0 {
		i = et
		f = aK
		goto a
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	i = et
	f = aK
	goto a
cJ:
	oC = m.G4
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	m.Env.PyErr_SetObject(m, oD, hb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aK = x
	aL = ap
	goto o
af:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a9
	of = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[111])))
	og = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(og)+72))
	if h2 == 0 {
		goto cK
	}
	oh = m.T0[h2].(func(*base.Module, int32, int32) int32)(m, a9, h1)
	a = m.M
	D = oh
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	h3 = 2621
	if D != 0 {
		goto cM
	}
	n = S
	o = T
	p = U
	q = V
	h = W
	v = 0
	E = h3
	goto d
ag:
	hw = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hw {
		goto a7
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hx
	if hx != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	nQ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eh = nQ
cN:
	aI = *(*int32)(unsafe.Add(a, uint32(eh)))
	if aI == 0 {
		goto cO
	}
	nR = m.G5
	if aI != nR {
		goto cP
	}
cO:
	hy = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	if hy != 0 {
		eh = hy
		goto cN
	}
	ei = 0
	aq = ei
	ar = ei
	as = ei
cQ:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cu
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ek
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	nV = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[112])))
	nW = m.Env.PyObject_SetItem(m, nU, nV, cu)
	a = m.M
	if ek <= nW {
		goto cR
	}
	n = aq
	o = ar
	p = P
	q = as
	h = Q
	v = ek
	E = 2613
	goto d
ah:
	nD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	nE = m.G32
	if nD == nE {
		goto cS
	}
	aE = O
	cm = 0
	cn = -2147483648
	co = gJ
ai:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ee
	*(*int32)(unsafe.Add(a, uint32(b))) = cm
	nF = Fn6211(m, aE, co, cn, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nF
	cp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cp == ee {
		goto aj
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < g0 {
		goto aj
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = g1
	if g1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	g2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < g2 {
		goto a8
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = g3
	if g3 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a8:
	ef = 2612
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a6 == 0 {
		i = ef
		f = x
		goto a
	}
	nG = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[113])))
	aF = m.Env.X_PyType_Lookup(m, g4, g5)
	a = m.M
	if aF == 0 {
		goto cI
	}
	nH = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(nH)+136))
	if g6 != 0 {
		goto cT
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < g7 {
		ap = aF
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = g7 + 1
	ap = aF
a9:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g9
	nI = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[114])))
	aG = m.Env.X_PyType_Lookup(m, ha, hb)
	a = m.M
	if aG == g9 {
		goto cJ
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+136))
	if hd != 0 {
		goto cU
	}
	he = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < he {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = he + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	hf = hc
	aH = aG
cW:
	nK = m.G32
	if hf == nK {
		goto cX
	}
	a7 = 0
	bE = aH
	hk = gJ
	hl = -2147483648
cY:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eg
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	bF = Fn6211(m, bE, hk, hl, eg)
	a = m.M
	if a7 == eg {
		goto ak
	}
	hm = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hm {
		goto ak
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hn
	if hn != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ho = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ho {
		goto ba
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hp
	if hp != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ba:
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hq
	if bF == hq {
		aK = x
		aL = ap
		goto o
	}
	hr = Fn6676(m, l0, bF, b+60)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hs {
		goto bb
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ht
	if ht != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bb:
	if hr == 1 {
		goto cZ
	}
	if hr != 0 {
		aK = x
		aL = ap
		goto o
	}
	nL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	nM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cu = nL
	bG = nM
	P = x
	Q = ap
	goto ag
r:
	gU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gU {
		goto bc
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gV
	if gV != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	H = l0
	C = b
	I = c
	goto c
al:
	gH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gH {
		goto bd
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gI
	if gI != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bd:
	gJ = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	nr = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	d9 = nr
c0:
	aD = *(*int32)(unsafe.Add(a, uint32(d9)))
	if aD == 0 {
		goto c1
	}
	ns = m.G5
	if aD != ns {
		goto c2
	}
c1:
	gK = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	if gK != 0 {
		d9 = gK
		goto c0
	}
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ea
	gN = ea
	x = ea
c3:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gN
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[115])))
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gO
	nw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	nx = m.Env.PyObject_SetItem(m, nw, nv, cl)
	a = m.M
	if gO <= nx {
		goto c4
	}
	i = 2611
	f = x
	goto a
c5:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	fT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fT {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = fT + 1
c6:
	fU = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[107])))
	dW = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[108])))
	mZ = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, mY, dW, mZ)
	a = m.M
	if bt == 0 {
		goto c7
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fV {
		a2 = bt
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = fV + 1
	a2 = bt
be:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	fY = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	dX = m.Env.PyObject_VectorcallMethod(m, m4, b, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dX
	fZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fZ {
		goto bf
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = f0
	if f0 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f1 {
		goto bg
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f2
	if f2 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bg:
	if dX != 0 {
		goto c8
	}
	fa = l0
	fb = l1
	fc = b
	fd = 2607
	goto z
bh:
	r = l0
	s = l1
	g = 0
	l = b
	t = fS
	u = 2606
	goto b
bi:
	mT = *(*int32)(unsafe.Add(a, uint32(am)+4))
	mU = m.G32
	if mT == mU {
		goto c9
	}
	a1 = 0
	fJ = am
	fK = b | 4
	fL = -2147483645
da:
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	mV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = mX
	fM = 0
	dU = Fn6211(m, fJ, fK, fL, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dU
	if a1 == fM {
		goto am
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fN {
		goto am
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fO
	if fO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
am:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fP = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < fP {
		goto bj
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = fQ
	if fQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
bj:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fR
	if dU != 0 {
		goto c5
	}
	fS = fR
	goto bh
cg:
	mS = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mS
	if l2 == 0 {
		H = l0
		C = b
		I = c
		goto c
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if fD < 1073741824 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	c2 = l0
	c3 = l1
	bZ = b
	c4 = c
	goto q
cf:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dP
	mR = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fg
	dR = *(*int32)(unsafe.Add(a, uint32(c)+76))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = fg
	fA = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fB = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mR
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fB
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fA
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = dP
	if l2 == dP {
		bR = l0
		jV = l1
		bS = b
		bT = c
		bU = dR
		bV = fA
		jW = fB
		goto aO
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fC {
		aw = l0
		ab = l1
		K = l2
		j = b
		ax = c
		aP = dS
		aQ = dO
		ay = dR
		aR = dQ
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fC + 1
	aw = l0
	ab = l1
	K = l2
	j = b
	ax = c
	aP = dS
	aQ = dO
	ay = dR
	aR = dQ
	goto O
ce:
	ff = 0
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = ff
	dN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	mO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = ff
	mP = *(*int32)(unsafe.Add(a, uint32(c)+72))
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mO
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mQ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mP
	if l2 != 0 {
		goto dc
	}
	i = 2612
	f = dN
	goto a
cd:
	mI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bs
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	mK = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dx = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dx
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	mL = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = dx
	mM = *(*int32)(unsafe.Add(a, uint32(c)+84))
	mN = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mK
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mJ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mL
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mN
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mM
	fw = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bs
	dK = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bs
	dL = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bs
	dM = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = dx
	if l2 == bs {
		Y = dK
		bd = dL
		Z = dJ
		aa = dM
		goto j
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fx {
		J = l2
		at = dK
		bM = dL
		au = dJ
		av = dM
		bc = fw
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fx + 1
	J = l2
	at = dK
	bM = dL
	au = dJ
	av = dM
	bc = fw
	goto Z
cc:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+64))
	mF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = dw
	mG = *(*int32)(unsafe.Add(a, uint32(c)+72))
	mH = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = dw
	bo = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = dw
	bq = *(*int32)(unsafe.Add(a, uint32(c)+88))
	br = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mH
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mG
	if l2 != 0 {
		goto dd
	}
	n = bo
	o = br
	p = bn
	q = bq
	h = bp
	v = 0
	E = 2623
	goto d
cb:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	mC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dv = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = dv
	mD = *(*int32)(unsafe.Add(a, uint32(c)+72))
	mE = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = dv
	dF = *(*int32)(unsafe.Add(a, uint32(c)+80))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = dv
	dH = *(*int32)(unsafe.Add(a, uint32(c)+88))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mE
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mD
	if l2 == 0 {
		eu = dF
		ev = dI
		ew = dE
		ex = dH
		ey = dG
		goto ae
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fp {
		a9 = l2
		S = dF
		T = dI
		U = dE
		V = dH
		W = dG
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fp + 1
	a9 = l2
	S = dF
	T = dI
	U = dE
	V = dH
	W = dG
	goto af
ca:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	mz = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fe = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = fe
	dC = *(*int32)(unsafe.Add(a, uint32(c)+68))
	mA = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = fe
	dD = *(*int32)(unsafe.Add(a, uint32(c)+80))
	mB = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mz
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mA
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mB
	if l2 == 0 {
		aK = dC
		aL = dD
		goto o
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fo {
		cu = l2
		bG = dB
		P = dC
		Q = dD
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fo + 1
	cu = l2
	bG = dB
	P = dC
	Q = dD
	goto ag
b9:
	fm = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fm
	if l2 == 0 {
		a4 = fm
		goto r
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fn {
		cl = l2
		bB = dA
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fn + 1
	cl = l2
	bB = dA
	goto al
b8:
	mq = m.G5
	if l2 == mq {
		goto de
	}
	fh = 0
	if l2 == fh {
		goto df
	}
	mr = m.G1
	ms = m.G16
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	m.Env.PyErr_SetString(m, mt, mr+38783)
	a = m.M
df:
	r = l0
	s = l1
	g = 0
	l = b
	t = fh
	u = 2595
	goto b
de:
	fi = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[107])))
	dy = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[117])))
	mv = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, mu, dy, mv)
	a = m.M
	if bm == 0 {
		goto dg
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fj {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = fj + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bm
	am = bm
	goto bi
dg:
	fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if fk == 0 {
		goto bk
	}
	mw = m.G20
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = m.Env.PyErr_GivenExceptionMatches(m, fk, mx)
	a = m.M
	if my != 0 {
		goto di
	}
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fl
	fS = fl
	goto bh
bk:
	dz = Fn6234(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dz
	if dz != 0 {
		am = dz
		goto bi
	}
	fa = l0
	fb = l1
	fc = b
	fd = 2606
	goto z
di:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bk
dd:
	if bo == 0 {
		goto an
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fq {
		goto an
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fr
	if fr != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
an:
	if br == 0 {
		goto ao
	}
	fs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fs {
		goto ao
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ft
	if ft != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ao:
	if bq == 0 {
		F = bn
		y = bp
		goto h
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fu {
		F = bn
		y = bp
		goto h
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fv
	if fv == 0 {
		jm = bn
		jn = bq
		jo = bp
		goto aZ
	}
	F = bn
	y = bp
	goto h
dc:
	fy = *(*int32)(unsafe.Add(a, uint32(l2)))
	if !(fy < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
		bW = l0
		bX = l1
		ac = b
		bY = c
		az = dN
		goto m
	}
	fz = fy + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = fz
	eB = l2
	eC = fz
	cO = dN
	goto aV
db:
	fE = fD + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = fE
	cY = l0
	cZ = l1
	eJ = l2
	c0 = b
	c1 = c
	eK = fE
	goto aK
c9:
	ch = *(*int32)(unsafe.Add(a, uint32(am)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(am)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < fF {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = fF + 1
dj:
	fG = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fG {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fG + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ch
	fH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fH {
		goto bl
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fI
	if fI != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bl:
	a1 = dT
	fJ = ch
	fK = b
	fL = 4
	goto da
c7:
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW == 0 {
		goto dl
	}
	m0 = m.G20
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = m.Env.PyErr_GivenExceptionMatches(m, fW, m1)
	a = m.M
	if m2 == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dl:
	fX = Fn6234(m, dW)
	a = m.M
	if fX == 0 {
		goto aD
	}
	a2 = fX
	goto be
c8:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < f3 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = f3 + 1
dm:
	f4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[107])))
	dY = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[108])))
	m6 = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, m5, dY, m6)
	a = m.M
	if bu == 0 {
		goto dn
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f5 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = f5 + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bu
	bv = bu
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bv
	f8 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	d0 = m.Env.PyObject_VectorcallMethod(m, nb, b, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d0
	f9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < f9 {
		goto bm
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ga
	if ga != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bm:
	gb = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gb {
		goto bn
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gc
	if gc != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bn:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gd
	if d0 != 0 {
		goto dq
	}
	r = l0
	s = l1
	g = 0
	l = b
	t = gd
	u = 2608
	goto b
dn:
	f6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f6 == 0 {
		goto bo
	}
	m7 = m.G20
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = m.Env.PyErr_GivenExceptionMatches(m, f6, m8)
	a = m.M
	if m9 != 0 {
		goto dr
	}
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f7
	r = l0
	s = l1
	g = ao
	l = b
	t = f7
	u = 2608
	goto b
bo:
	dZ = Fn6234(m, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dZ
	if dZ != 0 {
		bv = dZ
		goto dp
	}
	r = l0
	s = l1
	g = ao
	l = b
	t = 0
	u = 2608
	goto b
dr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
dq:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d0
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d1
	ge = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[107])))
	d2 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[118])))
	nd = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, nc, d2, nd)
	a = m.M
	if bw == d1 {
		goto ds
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gf {
		L = bw
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = gf + 1
	L = bw
bp:
	nh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ni = m.G32
	if nh == ni {
		goto dt
	}
	gm = 0
	bx = L
	gn = b + 4
	gp = -2147483648
du:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(b))) = gm
	nj = Fn6211(m, bx, gn, gp, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nj
	cj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cj == d4 {
		goto ap
	}
	gq = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gq {
		goto ap
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = gr
	if gr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
ap:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gt {
		goto bq
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gu
	if gu != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bq:
	by = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if by == 0 {
		eV = l0
		b4 = gs
		d = b
		aV = c
		goto aE
	}
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[113])))
	a3 = Fn6680(m, by, nl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	if a3 == 0 {
		H = l0
		C = b
		I = c
		goto c
	}
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d5
	nm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[114])))
	N = Fn6680(m, by, nn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	if N == d5 {
		a4 = a3
		goto r
	}
	no = *(*int32)(unsafe.Add(a, uint32(N)+4))
	np = m.G32
	if no == np {
		goto dv
	}
	bz = N
	d7 = d5
	gz = b + 4
	gA = -2147483648
dw:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(b))) = d7
	bA = Fn6211(m, bz, gz, gA, d8)
	a = m.M
	Fn6136(m, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d8
	gB = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gB {
		goto br
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gC
	if gC != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
br:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gD
	if bA == gD {
		a4 = a3
		goto r
	}
	gE = Fn6676(m, l0, bA, b+60)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gF {
		goto bs
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gG
	if gG != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bs:
	if gE == 1 {
		goto dx
	}
	if gE != 0 {
		a4 = a3
		goto r
	}
	nq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	cl = nq
	bB = by
	goto al
ds:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg == 0 {
		goto dy
	}
	ne = m.G20
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = m.Env.PyErr_GivenExceptionMatches(m, gg, nf)
	a = m.M
	if ng == 0 {
		H = l0
		C = b
		I = c
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dy:
	gh = Fn6234(m, d2)
	a = m.M
	if gh == 0 {
		H = l0
		C = b
		I = c
		goto c
	}
	L = gh
	goto bp
dt:
	ci = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ci
	d3 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gi {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = gi + 1
dz:
	gj = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < gj {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = gj + 1
dA:
	gk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gk {
		goto bt
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gl
	if gl != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bt:
	gm = ci
	bx = d3
	gn = b
	gp = 1
	goto du
dv:
	ck = *(*int32)(unsafe.Add(a, uint32(N)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < gv {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = gv + 1
dB:
	gw = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gw {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = gw + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ck
	gx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gx {
		goto bu
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gy
	if gy != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bu:
	bz = ck
	d7 = d6
	gz = b
	gA = 1
	goto dw
dx:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = by
	Fn6255(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ak = b
	goto e
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aD
	gL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gL {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = gL + 1
dD:
	eb = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < gM {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = gM + 1
dE:
	nt = m.Env.PyException_GetTraceback(m, aD)
	a = m.M
	gN = nt
	x = eb
	goto c3
c4:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gP
	gQ = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[107])))
	ec = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[118])))
	nz = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, ny, ec, nz)
	a = m.M
	if bC == gP {
		goto dF
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gR {
		O = bC
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = gR + 1
	O = bC
	goto ah
dF:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto bv
	}
	nA = m.G20
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = m.Env.PyErr_GivenExceptionMatches(m, gS, nB)
	a = m.M
	if nC != 0 {
		goto dG
	}
	i = 2612
	f = x
	goto a
bv:
	gT = Fn6234(m, ec)
	a = m.M
	if gT != 0 {
		O = gT
		goto ah
	}
	i = 2612
	f = x
	goto a
dG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bv
cS:
	a5 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	bD = *(*int32)(unsafe.Add(a, uint32(O)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gW {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gW + 1
dH:
	gX = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gX {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = gX + 1
dI:
	ed = 1
	gY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gY {
		aE = bD
		cm = a5
		cn = ed
		co = b
		goto ai
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gZ
	if gZ != 0 {
		aE = bD
		cm = a5
		cn = ed
		co = b
		goto ai
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	aE = bD
	cm = a5
	cn = ed
	co = b
	goto ai
cT:
	g8 = m.T0[g6].(func(*base.Module, int32, int32, int32) int32)(m, aF, a6, g4)
	a = m.M
	if g8 == 0 {
		i = ef
		f = x
		goto a
	}
	ap = g8
	goto a9
cU:
	cq = m.T0[hd].(func(*base.Module, int32, int32, int32) int32)(m, aG, a6, ha)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cq
	if cq == 0 {
		aK = x
		aL = ap
		goto o
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	hf = nJ
	aH = cq
	goto cW
cX:
	cr = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hg {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = hg + 1
dJ:
	hh = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hh {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = hh + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cs
	hi = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hi {
		goto bw
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hj
	if hj != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bw:
	a7 = cr
	bE = cs
	hk = b
	hl = 1
	goto cY
cZ:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ap
	nN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = nN
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a6
	nO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = nO
	nP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = nP
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ct == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < hu {
		goto aq
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = hv
	if hv != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ak = b
	goto e
cP:
	hz = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hz {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = hz + 1
dL:
	ej = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < hA {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = hA + 1
dM:
	nS = m.Env.PyException_GetTraceback(m, aI)
	a = m.M
	aq = ej
	ar = aI
	as = nS
	goto cQ
cR:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hB
	hC = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[107])))
	el = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[119])))
	nY = *(*int32)(unsafe.Add(a, uint32(el)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, nX, el, nY)
	a = m.M
	if bH == hB {
		goto dN
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hD {
		R = bH
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = hD + 1
	R = bH
bx:
	n2 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	n3 = m.G32
	if n2 == n3 {
		goto dO
	}
	hK = 0
	a8 = R
	hL = b | 4
	hM = -2147483648
dP:
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n6
	*(*int32)(unsafe.Add(a, uint32(b))) = hK
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n4
	n8 = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bI
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n9
	if bI == 0 {
		hU = a8
		goto dQ
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hN {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = hN + 1
dR:
	oa = m.Env.PyObject_Vectorcall(m, a8, hL, hM, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oa
	cw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cw == 0 {
		goto ar
	}
	hO = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < hO {
		goto ar
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = hP
	if hP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	en = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hQ = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < hQ {
		goto by
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = hR
	if hR != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hS {
		goto bz
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hT
	if hT != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bz:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bJ != 0 {
		goto dS
	}
	hU = 0
dQ:
	n = aq
	o = ar
	p = P
	q = as
	h = Q
	v = hU
	E = 2614
	goto d
dN:
	hE = m.Env.PyErr_Occurred(m)
	a = m.M
	if hE == 0 {
		goto dT
	}
	nZ = m.G20
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	n1 = m.Env.PyErr_GivenExceptionMatches(m, hE, n0)
	a = m.M
	if n1 == 0 {
		eu = aq
		ev = ar
		ew = P
		ex = as
		ey = Q
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dT:
	hF = Fn6234(m, el)
	a = m.M
	if hF == 0 {
		eu = aq
		ev = ar
		ew = P
		ex = as
		ey = Q
		goto ae
	}
	R = hF
	goto bx
dO:
	cv = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cv
	em = *(*int32)(unsafe.Add(a, uint32(R)+8))
	hG = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < hG {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = hG + 1
dU:
	hH = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < hH {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = hH + 1
dV:
	hI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hI {
		goto bA
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hJ
	if hJ != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bA:
	hK = cv
	a8 = em
	hL = b
	hM = 1
	goto dP
dS:
	hV = Fn6676(m, l0, bJ, b+60)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hW {
		goto bB
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hX
	if hX != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bB:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hY
	if hV == 1 {
		goto dW
	}
	if hV != 0 {
		n = aq
		o = ar
		p = P
		q = as
		h = Q
		v = hY
		E = 2614
		goto d
	}
	oe = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	a9 = oe
	S = aq
	T = ar
	U = P
	V = as
	W = Q
	goto af
dW:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Q
	ob = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ob
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = P
	oc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = od
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cx == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hZ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hZ {
		goto as
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = h0
	if h0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ak = b
	goto e
cK:
	oi = m.Env.PyObject_GetAttr(m, a9, h1)
	a = m.M
	D = oi
	goto cL
cM:
	oj = m.G26
	if D == oj {
		goto bC
	}
	ok = m.G14
	if D == ok {
		goto bC
	}
	ol = m.G5
	if D != ol {
		goto dX
	}
bC:
	om = m.G26
	h6 = base.B2i32(D == om)
dY:
	h7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h7 {
		goto bD
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = h8
	if h8 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bD:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cy
	if h6 == cy {
		goto dZ
	}
	on = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[121])))
	X = Fn6204(m, oo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	cz = 2622
	if X == 0 {
		n = S
		o = T
		p = U
		q = V
		h = W
		v = cy
		E = cz
		goto d
	}
	op = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[111])))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+56))
	oq = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(oq)+72))
	if ia == 0 {
		goto d0
	}
	or = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, eo, h9)
	a = m.M
	aJ = or
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aJ
	if aJ == 0 {
		n = S
		o = T
		p = U
		q = V
		h = W
		v = cy
		E = cz
		goto d
	}
	ot = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ou = m.G32
	if ot == ou {
		goto d2
	}
	bK = X
	eq = 0
	ig = -2147483647
	ih = b + 4
d3:
	*(*int32)(unsafe.Add(a, uint32(b))) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	ba = Fn6211(m, bK, ih, ig, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ba
	Fn6136(m, eq)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ii {
		goto bE
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ij
	if ij != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bE:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < il {
		goto bF
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = im
	if im != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bF:
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = in
	if ba == in {
		n = S
		o = T
		p = U
		q = V
		h = W
		v = ik
		E = cz
		goto d
	}
	cB = 0
	Fn6267(m, ba, cB, cB, cB)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < io {
		goto bG
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ip
	if ip != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	n = S
	o = T
	p = U
	q = V
	h = W
	v = cB
	E = cz
	goto d
dX:
	h4 = 0
	h5 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if h5 < h4 {
		n = S
		o = T
		p = U
		q = V
		h = W
		v = h4
		E = h3
		goto d
	}
	h6 = h5
	goto dY
dZ:
	er = *(*int32)(unsafe.Add(a, uint32(c)+56))
	iq = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < iq {
		bL = er
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = iq + 1
	ov = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bL = ov
d4:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = W
	ow = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ow
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = U
	ox = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ox
	oy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = oy
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cC == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ir = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ir {
		goto at
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = is
	if is != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	oz = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[122])))
	if it == 0 {
		goto d5
	}
	iu = m.G1
	iv = it + -1
	*(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[122]))) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(iu+956260+iv<<2)+uint32(_consts[123])))
	m.Env.X_Py_NewReference(m, iw)
	a = m.M
	cD = iw
	goto a6
d0:
	os = m.Env.PyObject_GetAttr(m, eo, h9)
	a = m.M
	aJ = os
	goto d1
d2:
	cA = *(*int32)(unsafe.Add(a, uint32(X)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(X)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < ib {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = ib + 1
d6:
	ic = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ic {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ic + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cA
	id = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < id {
		goto bH
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ie
	if ie != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bH:
	bK = cA
	eq = ep
	ig = 2
	ih = b
	goto d3
d5:
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[124])))
	ix = m.Env.X_PyObject_GC_New(m, oB)
	a = m.M
	if ix != 0 {
		cD = ix
		goto a6
	}
	es = 0
	iy = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < iy {
		bk = b
		bl = es
		goto k
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = iz
	if iz != 0 {
		bk = b
		bl = es
		goto k
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	bk = b
	bl = es
	goto k
cG:
	oL = m.G1
	oM = m.Env.Py_EnterRecursiveCall(m, oL+14034)
	a = m.M
	if oM != 0 {
		goto bI
	}
	iN = m.T0[iM].(func(*base.Module, int32, int32, int32) int32)(m, h, bb, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iN != 0 {
		aM = iN
		goto a2
	}
	oN = m.Env.PyErr_Occurred(m)
	a = m.M
	if oN != 0 {
		goto bI
	}
	oO = m.G1
	oP = m.G24
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	m.Env.PyErr_SetString(m, oQ, oO+52893)
	a = m.M
bI:
	aM = 0
	goto a2
cH:
	oS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = oS
	oT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = oT
	oU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = oU
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = p
	oV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = oV
	oW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = oW
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = iW
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = iW
	oX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = oX
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	ak = b
	goto e
cE:
	o2 = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	ez = o2
	goto cF
cB:
	pa = m.G1
	pb = m.Env.Py_EnterRecursiveCall(m, pa+14034)
	a = m.M
	if pb != 0 {
		goto bJ
	}
	jr = m.T0[jq].(func(*base.Module, int32, int32, int32) int32)(m, y, jp, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jr != 0 {
		aN = jr
		goto aW
	}
	pc = m.Env.PyErr_Occurred(m)
	a = m.M
	if pc != 0 {
		goto bJ
	}
	pd = m.G1
	pe = m.G24
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	m.Env.PyErr_SetString(m, pf, pd+52893)
	a = m.M
bJ:
	aN = 0
	goto aW
cC:
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = 0
	ph = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ph
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = F
	pi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = pi
	pj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = pj
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cN == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	jz = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < jz {
		goto au
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = jA
	if jA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	ak = b
	goto e
cz:
	pm = m.G1
	pn = m.Env.Py_EnterRecursiveCall(m, pm+14034)
	a = m.M
	if pn != 0 {
		goto bK
	}
	jK = m.T0[jJ].(func(*base.Module, int32, int32, int32) int32)(m, bf, be, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jK != 0 {
		aO = jK
		goto aR
	}
	po = m.Env.PyErr_Occurred(m)
	a = m.M
	if po != 0 {
		goto bK
	}
	pp = m.G1
	pq = m.G24
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	m.Env.PyErr_SetString(m, pr, pp+52893)
	a = m.M
bK:
	aO = 0
	goto aR
cA:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eD
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = jS
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eF
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eE
	pt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = pt
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = jS
	pu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = pu
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	ak = b
	goto e
cx:
	pz = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	eG = pz
	goto cy
cu:
	pH = m.G1
	pI = m.Env.Py_EnterRecursiveCall(m, pH+14034)
	a = m.M
	if pI != 0 {
		goto bL
	}
	kt = m.T0[ks].(func(*base.Module, int32, int32, int32) int32)(m, aT, kr, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if kt != 0 {
		aA = kt
		goto aL
	}
	pJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if pJ != 0 {
		goto bL
	}
	pK = m.G1
	pL = m.G24
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	m.Env.PyErr_SetString(m, pM, pK+52893)
	a = m.M
bL:
	aA = 0
	goto aL
cv:
	*(*int64)(unsafe.Add(a, uint32(ad)+60)) = 0
	cX = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if cX == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	kA = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kA {
		goto av
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = kB
	if kB != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = 8
	ak = k
	goto e
cp:
	kF = m.Env.PyErr_Occurred(m)
	a = m.M
	if kF == 0 {
		goto bM
	}
	pQ = m.G20
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	pS = m.Env.PyErr_GivenExceptionMatches(m, kF, pR)
	a = m.M
	if pS != 0 {
		goto d8
	}
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = eN
	r = w
	s = B
	g = eN
	l = e
	t = eN
	u = 2625
	goto b
bM:
	c5 = Fn6234(m, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = c5
	if c5 != 0 {
		goto d9
	}
	fa = w
	fb = B
	fc = e
	fd = 2625
	goto z
d8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bM
d9:
	pT = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = pT
	b1 = c5
	goto aI
s:
	kQ = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[107])))
	eR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[108])))
	qc = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	b2 = m.Env.X_PyDict_GetItem_KnownHash(m, qb, eR, qc)
	a = m.M
	if b2 == 0 {
		goto ea
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eS {
		b3 = b2
		c9 = eS
		goto bN
	}
	kR = eS + 1
	*(*int32)(unsafe.Add(a, uint32(b2))) = kR
	b3 = b2
	c9 = kR
bN:
	qh = *(*int32)(unsafe.Add(a, uint32(aU)+24))
	if 1073741823 < c9 {
		goto bO
	}
	kT = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = kT
	if kT != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bO:
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = kU
	da = *(*int32)(unsafe.Add(a, uint32(aU)+44))
	if qh != b3 {
		goto eb
	}
	qi = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[109])))
	qj = *(*int32)(unsafe.Add(a, uint32(da)+4))
	kW = *(*int32)(unsafe.Add(a, uint32(qj)+72))
	if kW == 0 {
		goto ec
	}
	qk = m.T0[kW].(func(*base.Module, int32, int32) int32)(m, da, kV)
	a = m.M
	ae = qk
ed:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ae
	if ae != 0 {
		goto ee
	}
	aC = w
	aZ = B
	aj = e
	a0 = 2630
	goto g
bP:
	kM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kM {
		goto bQ
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = kN
	if kN != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 0
	kO = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < kO {
		goto s
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = kP
	if kP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	goto s
cq:
	p7 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[115])))
	p9 = *(*int32)(unsafe.Add(a, uint32(aU)+28))
	qa = m.Env.PyObject_SetItem(m, c7, p8, p9)
	a = m.M
	if 0 <= qa {
		goto s
	}
	r = w
	s = B
	g = eO
	l = e
	t = 0
	u = 2628
	goto b
cr:
	pY = m.Env.PyObject_GetAttr(m, c7, kH)
	a = m.M
	G = pY
	goto cs
ct:
	pZ = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[125])))
	p0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(p0)+64))
	if kK == 0 {
		goto ef
	}
	p1 = m.G1
	p2 = m.Env.Py_EnterRecursiveCall(m, p1+14034)
	a = m.M
	if p2 != 0 {
		goto aw
	}
	kL = 0
	eP = m.T0[kK].(func(*base.Module, int32, int32, int32) int32)(m, G, kJ, kL)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eP == kL {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = eP
	c8 = eP
	goto bP
ef:
	eQ = m.Env.PyObject_Call(m, G, kJ, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = eQ
	if eQ != 0 {
		c8 = eQ
		goto bP
	}
	cb = w
	cc = B
	cd = e
	ce = G
	cf = 2626
	goto w
aw:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 0
	cb = w
	cc = B
	cd = e
	ce = G
	cf = 2626
	goto w
eg:
	p3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if p3 != 0 {
		goto aw
	}
	p4 = m.G1
	p5 = m.G24
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	m.Env.PyErr_SetString(m, p6, p4+52893)
	a = m.M
	goto aw
ea:
	kS = m.Env.PyErr_Occurred(m)
	a = m.M
	if kS == 0 {
		goto bR
	}
	qd = m.G20
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	qf = m.Env.PyErr_GivenExceptionMatches(m, kS, qe)
	a = m.M
	if qf != 0 {
		goto eh
	}
	aC = w
	aZ = B
	aj = e
	a0 = 2629
	goto g
bR:
	eT = Fn6234(m, eR)
	a = m.M
	if eT != 0 {
		goto ei
	}
	aC = w
	aZ = B
	aj = e
	a0 = 2629
	goto g
eh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bR
ei:
	qg = *(*int32)(unsafe.Add(a, uint32(eT)))
	b3 = eT
	c9 = qg
	goto bN
t:
	k7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < k8 {
		cg = w
		du = e
		goto p
	}
	qy = m.G5
	*(*int32)(unsafe.Add(a, uint32(qy))) = k8 + 1
	cg = w
	du = e
	goto p
eb:
	qu = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[112])))
	qw = *(*int32)(unsafe.Add(a, uint32(aU)+24))
	qx = m.Env.PyObject_SetItem(m, da, qv, qw)
	a = m.M
	if 0 <= qx {
		goto t
	}
	r = w
	s = B
	g = 0
	l = e
	t = kU
	u = 2632
	goto b
ec:
	ql = m.Env.PyObject_GetAttr(m, da, kV)
	a = m.M
	ae = ql
	goto ed
ee:
	qm = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[126])))
	qn = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(qn)+64))
	if kY == 0 {
		goto ej
	}
	qo = m.G1
	qp = m.Env.Py_EnterRecursiveCall(m, qo+14034)
	a = m.M
	if qp != 0 {
		goto bS
	}
	kZ = m.T0[kY].(func(*base.Module, int32, int32, int32) int32)(m, ae, kX, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if kZ != 0 {
		db = kZ
		goto bT
	}
	qq = m.Env.PyErr_Occurred(m)
	a = m.M
	if qq != 0 {
		goto bS
	}
	qr = m.G1
	qs = m.G24
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	m.Env.PyErr_SetString(m, qt, qr+52893)
	a = m.M
bS:
	k0 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = k0
	k2 = k0
ek:
	r = w
	s = B
	g = 0
	l = e
	t = k2
	u = 2630
	goto b
bT:
	k3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < k3 {
		goto bU
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = k4
	if k4 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bU:
	k5 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < k5 {
		goto t
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = k6
	if k6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	goto t
ej:
	k1 = 0
	eU = m.Env.PyObject_Call(m, ae, kX, k1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = eU
	if eU != 0 {
		db = eU
		goto bT
	}
	k2 = k1
	goto ek
ci:
	eX = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < ll {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = ll + 1
el:
	b5 = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if b5 != 0 {
		goto em
	}
	eY = 0
bV:
	bh = eY
	eZ = af
	bi = eX
	goto cj
em:
	lm = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < lm {
		eY = b5
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = lm + 1
	eY = b5
	goto bV
bW:
	lY = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	do = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = eZ
	if do == 0 {
		goto ax
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < lZ {
		goto ax
	}
	l3 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = l3
	if l3 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
ax:
	if bi == 0 {
		goto ay
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < l4 {
		goto ay
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = l5
	if l5 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ay:
	if bh == 0 {
		goto az
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < l6 {
		goto az
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = l7
	if l7 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
az:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dp = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if dq == 0 {
		goto bX
	}
	rl = *(*int32)(unsafe.Add(a, uint32(dq)+20))
	if rl == bj {
		goto bX
	}
	rm = m.Env.PyException_SetTraceback(m, dq, bj)
	a = m.M
bX:
	dr = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	*(*int32)(unsafe.Add(a, uint32(aB)+88)) = dq
	if dr == 0 {
		goto aA
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < l8 {
		goto aA
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = l9
	if l9 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
aA:
	if dp == 0 {
		goto aB
	}
	ma = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < ma {
		goto aB
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = mb
	if mb != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
aB:
	if bj == 0 {
		goto aC
	}
	mc = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < mc {
		goto aC
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = md
	if md != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aC:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ca
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ca
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ca
	r = eV
	s = aB
	g = ca
	l = d
	t = ca
	u = 2610
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	ah = aX
	ai = aY
	goto f
ck:
	lq = m.Env.PyErr_Occurred(m)
	a = m.M
	if lq == 0 {
		goto bY
	}
	qD = m.G20
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	qF = m.Env.PyErr_GivenExceptionMatches(m, lq, qE)
	a = m.M
	if qF != 0 {
		goto en
	}
	aW = d + 52
	aX = 0
	aY = 2625
	goto i
bY:
	df = Fn6234(m, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = df
	if df != 0 {
		goto eo
	}
	ah = 0
	ai = 2625
	goto f
en:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bY
eo:
	qG = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = qG
	b7 = df
	goto aF
bZ:
	rf = m.G1
	rg = m.G24
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	m.Env.PyErr_SetString(m, rh, rf+52893)
	a = m.M
	aW = lV
	aX = lW
	aY = lX
	goto i
u:
	lF = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[107])))
	e4 = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[108])))
	qW = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	b8 = m.Env.X_PyDict_GetItem_KnownHash(m, qV, e4, qW)
	a = m.M
	if b8 == 0 {
		goto ep
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < e5 {
		b9 = b8
		dk = e5
		goto b0
	}
	lG = e5 + 1
	*(*int32)(unsafe.Add(a, uint32(b8))) = lG
	b9 = b8
	dk = lG
b0:
	q1 = *(*int32)(unsafe.Add(a, uint32(aV)+24))
	if 1073741823 < dk {
		goto b1
	}
	lI = dk + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = lI
	if lI != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
b1:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = e6
	dl = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	if q1 != b9 {
		goto eq
	}
	q2 = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[109])))
	q3 = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	lK = *(*int32)(unsafe.Add(a, uint32(q3)+72))
	if lK == 0 {
		goto er
	}
	q4 = m.T0[lK].(func(*base.Module, int32, int32) int32)(m, dl, lJ)
	a = m.M
	ag = q4
es:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ag
	lL = 2630
	if ag == 0 {
		ah = e6
		ai = lL
		goto f
	}
	q6 = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[126])))
	q7 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	lN = *(*int32)(unsafe.Add(a, uint32(q7)+64))
	if lN == 0 {
		goto et
	}
	q8 = m.G1
	q9 = m.Env.Py_EnterRecursiveCall(m, q8+14034)
	a = m.M
	if q9 == 0 {
		goto eu
	}
	aW = d + 52
	aX = 0
	aY = 2630
	goto i
ev:
	lD = d + 56
	lE = 2626
	qU = m.Env.PyErr_Occurred(m)
	a = m.M
	if qU != 0 {
		aW = lD
		aX = z
		aY = lE
		goto i
	}
	lV = lD
	lW = z
	lX = lE
	goto bZ
cl:
	qQ = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[115])))
	qS = *(*int32)(unsafe.Add(a, uint32(aV)+28))
	qT = m.Env.PyObject_SetItem(m, dh, qR, qS)
	a = m.M
	if 0 <= qT {
		goto u
	}
	ah = 0
	ai = 2628
	goto f
cm:
	qL = m.Env.PyObject_GetAttr(m, dh, ls)
	a = m.M
	z = qL
	goto cn
co:
	qM = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[125])))
	qN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lw = *(*int32)(unsafe.Add(a, uint32(qN)+64))
	if lw == 0 {
		goto ew
	}
	qO = m.G1
	qP = m.Env.Py_EnterRecursiveCall(m, qO+14034)
	a = m.M
	if qP == 0 {
		goto ex
	}
	aW = d + 56
	aX = z
	aY = 2626
	goto i
b2:
	lz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lz {
		goto b3
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lA
	if lA != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	lB = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < lB {
		goto u
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = lC
	if lC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	goto u
ew:
	ly = 0
	e3 = m.Env.PyObject_Call(m, z, lv, ly)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = e3
	if e3 == ly {
		ah = z
		ai = lu
		goto f
	}
	di = e3
	goto b2
ex:
	lx = 0
	e2 = m.T0[lw].(func(*base.Module, int32, int32, int32) int32)(m, z, lv, lx)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if e2 == lx {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = e2
	di = e2
	goto b2
ep:
	lH = m.Env.PyErr_Occurred(m)
	a = m.M
	if lH == 0 {
		goto b4
	}
	qX = m.G20
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = m.Env.PyErr_GivenExceptionMatches(m, lH, qY)
	a = m.M
	if qZ != 0 {
		goto ey
	}
	aW = d + 56
	aX = 0
	aY = 2629
	goto i
b4:
	dj = Fn6234(m, e4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = dj
	if dj != 0 {
		goto ez
	}
	ah = 0
	ai = 2629
	goto f
ey:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b4
ez:
	q0 = *(*int32)(unsafe.Add(a, uint32(dj)))
	b9 = dj
	dk = q0
	goto b0
eq:
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[112])))
	rd = *(*int32)(unsafe.Add(a, uint32(aV)+24))
	re = m.Env.PyObject_SetItem(m, dl, rc, rd)
	a = m.M
	if 0 <= re {
		goto bW
	}
	ah = e6
	ai = 2632
	goto f
er:
	q5 = m.Env.PyObject_GetAttr(m, dl, lJ)
	a = m.M
	ag = q5
	goto es
b5:
	lR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < lR {
		goto b6
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = lS
	if lS != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	lT = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < lT {
		goto b7
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = lU
	if lU != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	goto bW
et:
	e8 = 0
	e9 = m.Env.PyObject_Call(m, ag, lM, e8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = e9
	if e9 == e8 {
		ah = e8
		ai = lL
		goto f
	}
	dm = e9
	goto b5
eu:
	e7 = 0
	lO = m.T0[lN].(func(*base.Module, int32, int32, int32) int32)(m, ag, lM, e7)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if lO != 0 {
		dm = lO
		goto b5
	}
	lP = d + 52
	lQ = 2630
	ra = m.Env.PyErr_Occurred(m)
	a = m.M
	if ra == 0 {
		lV = lP
		lW = e7
		lX = lQ
		goto bZ
	}
	aW = lP
	aX = e7
	aY = lQ
	goto i
}
