//go:build !arm64 && !amd64

package p12

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p11"
	"unsafe"
)

func Fn1165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, l, b, aA, aB, L, aC, aD, aE, h, n, aF, aG, N, O, o int32
	var aH, P, p, Q, R, S, aI, d, B, c, aJ, T, aK, C, U, D int32
	var V, W, E, F, X, i, G, Y, Z, aL, aM, aN, j, aa, ab, ac int32
	var ad, ae, af, q, ag, ah, r, ai, aj, k, ak, aO, aP, aQ, H, al int32
	var am, an, s, I, ao, aR, ap, t, aq, ar, as, at, u, v, w, x int32
	var y, z, au, av, e, f, aw, ax, g, J, aS, ay, A, K int32
	az = m.G0
	l = az - 16
	m.G0 = l
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aA {
	case 0:
		goto r
	case 1:
		goto s
	default:
		K = 0
	}
i:
	m.G0 = l + 16
	return K
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn969(m, l0)
	a = m.M
	K = A
	goto i
a:
	J = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aS == J {
		A = J
		goto b
	}
	ay = m.G1
	Fn1140(m)
	a = m.M
	Fn956(m, ay+13808, g, ay+1451)
	a = m.M
	A = J
	goto b
c:
	if f == 0 {
		g = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		g = e
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		g = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = e
	goto a
j:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < au {
		e = x
		f = z
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = av
	if av != 0 {
		e = x
		f = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	e = x
	f = z
	goto c
e:
	if v == 0 {
		e = u
		f = w
		goto c
	}
	x = u
	y = v
	z = w
	goto j
k:
	u = as
	v = at
	w = 0
	goto e
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	if r == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ak + 1
t:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aO
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	H = m.Env.PyObject_VectorcallMethod(m, aQ, l+8, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto m
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	an = 460
	if H == 0 {
		as = an
		at = q
		goto k
	}
	s = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if s == 0 {
		u = an
		v = q
		w = H
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ao {
		ap = I
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ao + 1
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ap = aR
u:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = s
	goto i
d:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		A = ac
		goto b
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	A = ae
	goto b
o:
	Y = m.T0[G].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Y != 0 {
		af = X
		q = i
		ag = Y
		ah = G
		goto l
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		j = i
		goto d
	}
	aL = m.G37
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = Fn981(m, Z, aM)
	a = m.M
	if aN != 0 {
		goto v
	}
	as = 459
	at = i
	goto k
h:
	aJ = m.G20
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B != aJ {
		goto w
	}
	if T <= d {
		j = c
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(aK+d<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if U < 1073741824 {
		W = U
		E = C
		goto p
	}
	F = C
q:
	af = d + 1
	q = c
	ag = F
	ah = 0
	goto l
s:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	if l2 != 0 {
		goto x
	}
	u = 460
	v = p
	w = Q
	goto e
r:
	aB = m.G5
	if l2 == aB {
		goto y
	}
	L = 458
	if l2 == 0 {
		g = L
		goto a
	}
	aC = m.G1
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+22475)
	a = m.M
	g = L
	goto a
y:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = m.G20
	if n == aF {
		goto z
	}
	aG = m.G21
	if n != aG {
		goto A
	}
z:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		d = N
		B = n
		c = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
	d = N
	B = n
	c = h
	goto h
A:
	o = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if o == 0 {
		g = 459
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	if P != 0 {
		X = -1
		i = o
		G = P
		goto o
	}
	x = 459
	y = o
	z = 0
	goto j
x:
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if S != 0 {
		X = R
		i = p
		G = S
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = R
	B = aI
	c = p
	goto h
p:
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
	F = E
	goto q
w:
	if T <= d {
		j = c
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+d<<2+16)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		F = D
		goto q
	}
	W = V
	E = D
	goto p
v:
	m.Env.PyErr_Clear(m)
	a = m.M
	j = i
	goto d
}
func Fn3460(m *base.Module, l0 int32) int32 {
	a := m.M
	var bg, Ea, b, Eb, kU, Ec, Ed, Ee, kV, kW, ez, cd, kX, kY, kZ, k0 int32
	var k1, k2, fU, Ef, Eg, Eh, Ei, fV, k3, fW, k4, Ej, fX, Ek, fY, El int32
	var k5, fZ, k6, k7, f0, k8, k9, f1, Q, cG, la, lb, f2, Em, En, ce int32
	var eA, bh, Eo, Ep, lc, ld, Eq, le, lf, f3, cH, Er, Es, f4, eB, f5 int32
	var f6, eC, eD, f7, f8, eE, f9, Et, Eu, lg, lh, eF, Ev, eG, li, lj int32
	var Ew, lk, ll, ga, eH, lm, Ex, ln, lo, gb, lp, lq, lr, ls, lt, gc int32
	var Ey, Ez, EA, lu, cI, eI, EB, EC, ED, lv, lw, EE, lx, cJ, ly, lz int32
	var lA, lB, EF, EG, lC, EH, gd, EI, EJ, lD, EK, cK, cL, lE, lF, lG int32
	var lH, lI, EL, lJ, EM, EN, ge, lK, EO, lL, EP, EQ, ER, lM, gf, ES int32
	var ET, EU, EV, gg, EW, EX, lN, lO, EY, EZ, lP, E0, lQ, E1, lR, E2 int32
	var lS, E3, lT, E4, lU, E5, lV, E6, lW, E7, lX, E8, lY, E9, lZ, Fa int32
	var l1, F, Fb, eJ, Fc, Fd, eK, l2, l3, Fe, Ff, Fg, gh, l4, l5, cM int32
	var Fh, Fi, eL, l6, l7, Fj, Fk, Fl, gi, l8, l9, cN, Fm, Fn, eM, ma int32
	var mb, Fo, Fp, Fq, gj, mc, md, cO, Fr, Fs, eN, me, mf, Ft, Fu, Fv int32
	var gk, mg, mh, eO, Fw, Fx, eP, mi, mj, Fy, Fz, FA, gl, mk, ml, eQ int32
	var FB, FC, eR, mm, mn, FD, FE, FF, gm, mo, mp, eS, cP, mq, FG, FH int32
	var gn, mr, FI, FJ, FK, gp, ms, mt, mu, mv, mw, gq, FL, mx, FM, FN int32
	var my, mz, FO, FP, FQ, FR, cQ, FS, mA, FT, FU, FV, eT, FW, FX, FY int32
	var FZ, mB, F0, F1, F2, F3, gr, F4, F5, F6, mC, F7, F8, F9, Ga, Gb int32
	var cR, mD, Gc, Gd, mE, cf, mF, Ge, Gf, Gg, mG, mH, mI, mJ, mK, gs int32
	var Gh, mL, Gi, Gj, mM, mN, mO, mP, Gk, Gl, Gm, Gn, eU, cS, Go, eV int32
	var Gp, Gq, Gr, Gs, eW, Gt, Gu, Gv, Gw, mQ, Gx, Gy, Gz, GA, gt, GB int32
	var GC, GD, gu, GE, GF, GG, GH, GI, cT, mR, GJ, GK, gv, gw, mS, GL int32
	var GM, GN, gx, mT, mU, mV, mW, mX, gy, GO, mY, GP, GQ, mZ, m0, GR int32
	var GS, GT, GU, cU, GV, cV, GW, GX, GY, GZ, eX, G4, G9, Ha, Hb, m1 int32
	var Hc, Hd, He, Hf, gz, Hg, Hh, Hi, gA, Hj, Hk, Hl, Hm, Hn, cW, m2 int32
	var Ho, gB, Hp, bi, Hq, m3, gC, Hr, Hs, Ht, gD, m4, m5, m6, m7, m8 int32
	var m9, na, gE, Hu, nb, Hv, Hw, nc, nd, ne, nf, Hx, Hy, Hz, HA, cX int32
	var cg, HB, eY, HC, HD, HE, HF, eZ, HG, HH, HI, HJ, ng, HK, HL, HM int32
	var HN, gF, HO, HP, HQ, gG, HR, HS, HT, HU, HV, HW, HX, cY, HY, nh int32
	var HZ, ni, H0, H1, gH, gI, nj, nk, nl, H2, H3, H4, nm, gJ, nn, no int32
	var gK, gL, np, H5, H6, H7, H8, gM, nq, nr, ns, nt, nu, H9, Ia, Ib int32
	var Ic, e0, nv, Id, Ie, If, Ig, Ih, Ii, cZ, Ij, nw, Ik, nx, Il, Im int32
	var gN, am, ny, gO, nz, nA, nB, In, Io, Ip, nC, gP, nD, nE, c0, Iq int32
	var Ir, gQ, e1, nF, nG, Is, It, Iu, gR, nH, nI, Iv, Iw, aK, nJ, Ix int32
	var Iy, Iz, IA, nK, IB, e2, nL, nM, nN, IC, ID, gS, e3, nO, nP, IE int32
	var IF, IG, gT, nQ, nR, nS, IH, II, c1, IJ, nT, IK, nU, IL, IM, gU int32
	var gV, nV, nW, gW, IN, R, IO, IP, nX, gX, nY, nZ, e4, IQ, IR, gY int32
	var e5, n0, n1, IS, IT, IU, gZ, n2, n3, n4, n5, IV, IW, IX, IY, IZ int32
	var I0, aL, g0, I1, I2, I3, I4, n6, I5, e6, n7, n8, n9, oa, ob, oc int32
	var od, oe, of, og, oh, oi, oj, ok, g1, ol, om, I6, I7, I8, g2, on int32
	var oo, e7, I9, Ja, g3, g4, Jb, Jc, op, g5, oq, or, g6, Jd, os, Je int32
	var Jf, Jg, Jh, aM, ot, Ji, ou, Jj, ov, Jk, Jl, an, ow, ox, oy, oz int32
	var Jm, Jn, oA, Jo, oB, oC, e8, oD, Jp, c2, oE, oF, c3, oG, Jq, Jr int32
	var Js, Jt, g7, oH, oI, oJ, Ju, Jv, g8, aN, oK, Jw, Jx, oL, g9, oM int32
	var oN, Jy, Jz, c4, oO, oP, JA, JB, JC, ha, oQ, oR, oS, JD, JE, bj int32
	var c5, JF, JG, JH, JI, oT, oU, c6, e9, oV, fa, JJ, JK, hb, JL, JM int32
	var oW, hc, oX, oY, JN, JO, fb, oZ, JP, c7, o0, o1, o2, o3, JQ, JR int32
	var JS, JT, hd, o4, o5, he, hf, JU, JV, JW, JX, x, JY, JZ, J0, J1 int32
	var J2, J3, J4, J5, J6, J7, J8, J9, Ka, Kb, Kc, Kd, Ke, Kf, Kg, Kh int32
	var Ki, Kj, hg, o6, o7, Kk, Kl, Km, hh, o8, o9, pa, Kn, Ko, pb, ch int32
	var pc, Kp, pd, fc, fd, S, hi, pe, pf, pg, hj, ph, pi, Kq, pj, bk int32
	var hk, Kr, Ks, Kt, fe, pk, pl, pm, Ku, Kv, Kw, hl, Kx, pn, po, pp int32
	var Ky, Kz, KA, KB, hm, pq, pr, ps, pt, hn, pu, pv, c8, pw, px, ff int32
	var KC, KD, ci, fg, py, pz, pA, bl, pB, ao, pC, pD, ho, ap, hp, pE int32
	var KE, KF, hq, hr, pF, KG, KH, KI, fh, pG, pH, pI, KJ, KK, KL, hs int32
	var KM, pJ, KN, KO, KP, KQ, ht, pK, pL, hu, pM, pN, pO, pP, pQ, pR int32
	var KR, KS, pS, K, pT, pU, pV, pW, fi, fj, fk, KT, aq, hv, KU, pX int32
	var KV, KW, hw, KX, KY, KZ, pY, pZ, K0, K1, K2, K3, bm, K4, p0, K5 int32
	var K6, K7, p1, p2, hx, p3, p4, p5, p6, hy, p7, p8, p9, K8, K9, qa int32
	var ar, qb, qc, fl, fm, qd, qe, hz, La, ad, hA, Lb, qf, Lc, Ld, bn int32
	var Le, hB, Lf, Lg, Lh, fn, qg, qh, qi, Li, Lj, Lk, hC, Ll, qj, qk int32
	var Lm, Ln, Lo, Lp, hD, ql, qm, qn, qo, qp, qq, hE, qr, qs, c9, Lq int32
	var Lr, fo, as, hF, qt, at, qu, qv, hG, au, hH, qw, Ls, Lt, hI, hJ int32
	var qx, Lu, Lv, Lw, fp, qy, qz, qA, Lx, Ly, Lz, hK, LA, qB, LB, LC int32
	var LD, LE, hL, qC, qD, hM, qE, qF, qG, qH, qI, qJ, LF, LG, qK, L int32
	var qL, qM, qN, qO, hN, hO, hP, LH, aO, hQ, LI, qP, LJ, LK, hR, LL int32
	var LM, LN, qQ, qR, LO, LP, LQ, LR, bo, LS, qS, LT, LU, LV, qT, qU int32
	var hS, qV, qW, qX, qY, hT, qZ, q0, hU, da, LW, LX, LY, LZ, hV, L0 int32
	var q1, q2, L3, L4, L6, Ma, hW, q3, q4, hX, db, Mb, Mc, Md, Me, hY int32
	var Mf, q5, q6, Mg, Mh, Mi, Mj, hZ, q7, q8, h0, dc, Mk, Ml, Mm, Mn int32
	var h1, Mo, q9, ra, Mp, Mq, Mr, Ms, h2, rb, rc, h3, dd, Mt, Mu, Mv int32
	var Mw, h4, Mx, rd, re, My, Mz, MA, MB, h5, rf, rg, h6, de, MC, MD int32
	var ME, MF, h7, MG, MH, fq, MI, MJ, rh, h8, h9, MK, ML, ri, ia, MM int32
	var MN, fr, rj, MO, MP, MQ, ib, rk, rl, ic, df, MR, MS, MT, MU, id int32
	var MV, MW, rm, ie, rn, MX, ro, rp, rq, MY, MZ, M0, ig, rr, rs, ih int32
	var dg, M1, M2, M3, M4, ii, M5, rt, ru, M6, M7, M8, M9, ij, rv, rw int32
	var ik, dh, Na, Nb, Nc, Nd, il, Ne, rx, ry, Nf, Ng, Nh, Ni, im, rz int32
	var rA, in, di, Nj, Nk, Nl, Nm, io, Nn, rB, rC, No, Np, Nq, Nr, ip int32
	var rD, rE, rF, iq, dj, ir, Ns, Nt, Nu, Nv, dk, Nw, rG, Nx, Ny, Nz int32
	var aP, NA, is, rH, it, rI, rJ, rK, rL, NB, NC, ND, rM, rN, rO, rP int32
	var av, NE, NF, NG, NH, rQ, dl, NI, NJ, NK, NL, iu, NM, NN, dm, rR int32
	var rS, NO, NP, NQ, NR, iv, rT, rU, rV, NS, NT, iw, dn, NU, NV, rW int32
	var ix, rX, rY, iy, iz, iA, NW, NX, NY, NZ, do, N0, rZ, N1, N2, N3 int32
	var aQ, N4, iB, r0, iC, r1, r2, r3, r4, N5, N6, N7, r5, r6, r7, dp int32
	var N8, r8, N9, Oa, Ob, bp, Oc, r9, Od, Oe, Of, sa, sb, sc, sd, se int32
	var aw, Og, Oh, Oi, Oj, sf, dq, Ok, Ol, Om, On, iD, Oo, Op, dr, sg int32
	var sh, Oq, Or, Os, Ot, iE, si, sj, sk, iF, ds, iG, Ou, Ov, Ow, Ox int32
	var dt, Oy, sl, Oz, OA, OB, aR, OC, iH, sm, iI, sn, so, sp, sq, OD int32
	var OE, OF, sr, ss, st, su, ax, OG, OH, OI, OJ, sv, du, OK, OL, OM int32
	var ON, iJ, OO, OP, dv, sw, sx, OQ, OR, OS, OT, iK, sy, sz, iL, dw int32
	var OU, OV, OW, OX, iM, OY, sA, sB, OZ, O0, O1, O2, iN, sC, sD, iO int32
	var dx, O3, O4, O5, O6, iP, O7, O8, sE, iQ, sF, O9, sG, sH, sI, Pa int32
	var Pb, Pc, iR, sJ, sK, iS, dy, Pd, Pe, Pf, Pg, iT, Ph, Pi, fs, Pj int32
	var Pk, sL, iU, iV, Pl, Pm, sM, iW, Pn, Po, ft, sN, Pp, Pq, Pr, iX int32
	var sO, sP, sQ, Ps, Pt, dz, Pu, sR, Pv, sS, Pw, Px, bq, Z, sT, iY int32
	var sU, sV, Py, Pz, sW, sX, sY, sZ, iZ, s0, s1, s2, s3, s4, s5, PA int32
	var br, PB, s6, PC, PD, PE, s7, s8, s9, ta, tb, PF, bs, PG, tc, PH int32
	var PI, PJ, td, te, tf, tg, dA, PK, th, PL, PM, PN, bt, PO, ti, PP int32
	var PQ, PR, tj, tk, tl, tm, dB, PS, tn, PT, PU, PV, bu, PW, to, PX int32
	var PY, PZ, tp, tq, tr, ts, dC, P0, tt, P1, P2, P3, bv, P4, tu, P5 int32
	var P6, P7, tv, tw, tx, P8, P9, dD, Qa, ty, Qb, tz, Qc, Qd, i0, i1 int32
	var tA, tB, i2, Qe, Qf, dE, Qg, tC, Qh, tD, Qi, Qj, bw, i3, tE, tF int32
	var i4, Qk, Ql, dF, Qm, tG, Qn, tH, Qo, Qp, T, i5, tI, tJ, tK, Qq int32
	var Qr, dG, Qs, tL, Qt, tM, Qu, Qv, aS, i6, tN, tO, i7, i8, i9, Qw int32
	var Qx, ja, tP, tQ, tR, Qy, Qz, tS, tT, tU, QA, QB, tV, tW, tX, QC int32
	var QD, tY, tZ, t0, jb, QE, QF, aT, QG, t1, QH, t2, QI, QJ, bx, t3 int32
	var t4, t5, QK, E, t6, jc, t7, t8, t9, ua, QL, QM, QN, QO, ub, uc int32
	var ud, by, ue, jd, QP, QQ, aU, QR, uf, QS, ug, QT, QU, ay, uh, ui int32
	var QV, QW, aV, QX, uj, QY, uk, QZ, Q0, je, ul, um, un, Q1, uo, up int32
	var uq, jf, ur, us, ut, uu, Q2, uv, Q3, Q4, Q5, Q6, dH, Q7, uw, Q8 int32
	var ux, Q9, Ra, az, jg, uy, uz, uA, Rb, Rc, dI, Rd, uB, Re, uC, Rf int32
	var Rg, bz, uD, uE, jh, uF, uG, uH, uI, uJ, uK, uL, uM, Rh, Ri, dJ int32
	var uN, aa, uO, Rj, Rk, Rl, uP, uQ, dK, fu, Rm, Rn, ae, Ro, Rp, Rq int32
	var Rr, uR, uS, uT, uU, Rs, Rt, uV, Ru, Rv, uW, cj, uX, Rw, Rx, Ry int32
	var uY, uZ, ji, af, Rz, RA, RB, RC, RD, RE, RF, RG, RH, RI, RJ, RK int32
	var dL, RL, u0, RM, RN, RO, aA, RP, RQ, jj, u1, dM, u2, u3, RR, RS int32
	var RT, u4, u5, jk, jl, RU, RV, aW, RW, RX, aX, RY, u6, RZ, u7, R0 int32
	var R1, u8, u9, va, vb, vc, vd, ve, dN, R2, vf, R3, R4, R5, bA, R6 int32
	var vg, R7, R8, R9, vh, vi, jm, dO, Sa, vj, Sb, Sc, Sd, ab, Se, jn int32
	var Sf, Sg, vk, Sh, Si, vl, Sj, Sk, vm, Sl, Sm, Sn, vn, vo, vp, dP int32
	var So, vq, Sp, Sq, Sr, bB, Ss, vr, St, Su, Sv, vs, vt, vu, dQ, Sw int32
	var vv, Sx, Sy, Sz, bC, SA, vw, SB, SC, SD, vx, vy, vz, dR, SE, vA int32
	var SF, SG, SH, bD, SI, vB, SJ, SK, SL, vC, vD, vE, dS, SM, vF, SN int32
	var SO, SP, bE, SQ, vG, SR, SS, ST, vH, vI, vJ, dT, SU, vK, SV, SW int32
	var SX, aY, SY, SZ, jo, vL, vM, S0, S1, S2, vN, vO, vP, dU, S3, vQ int32
	var S4, S5, S6, aZ, S7, S8, jp, vR, vS, S9, Ta, Tb, vT, vU, vV, Tc int32
	var Td, a0, Te, vW, Tf, vX, Tg, Th, Ti, Tj, vY, vZ, v0, v1, Tk, Tl int32
	var a1, Tm, v2, Tn, v3, To, Tp, Tq, Tr, v4, v5, v6, jq, ac, Ts, Tt int32
	var bF, Tu, Tv, v7, ck, Tw, Tx, v8, v9, wa, wb, wc, wd, j, Ty, Tz int32
	var TA, TB, jr, we, wf, js, wg, TC, TD, TE, wh, wi, wj, aB, TF, TG int32
	var ag, TH, TI, TJ, TK, wk, wl, wm, wn, wo, TL, TM, bG, TN, TO, wp int32
	var jt, TP, TQ, bH, wq, wr, ws, ju, wt, wu, wv, TR, TS, jv, TT, TU int32
	var TV, ww, jw, wx, wy, wz, wA, TW, TX, bI, wB, jx, TY, TZ, bJ, wC int32
	var wD, jy, wE, wF, wG, T1, T2, jz, wH, T3, T4, T5, jA, wI, wJ, wK int32
	var wL, wM, T6, T7, ah, T8, T9, Ua, Ub, wN, wO, wP, wQ, wR, Uc, Ud int32
	var bK, Ue, Uf, wS, jB, Ug, Uh, bL, wT, wU, wV, jC, wW, wX, wY, Ui int32
	var Uj, jD, Uk, Ul, Um, jE, wZ, w0, w1, w2, w3, Un, Uo, ai, Up, Uq int32
	var Ur, Us, w4, w5, w6, w7, w8, Ut, Uu, bM, Uv, Uw, w9, jF, Ux, Uy int32
	var bN, xa, xb, jG, xc, xd, xe, Uz, UA, jH, xf, UB, UC, UD, jI, xg int32
	var xh, xi, xj, xk, UE, UF, aj, UG, UH, UI, UJ, xl, xm, xn, xo, xp int32
	var UK, UL, bO, UM, UN, xq, jJ, UO, UP, bP, xr, xs, xt, jK, xu, xv int32
	var xw, UQ, UR, jL, xx, US, UT, UU, jM, xy, xz, xA, xB, xC, dV, UV int32
	var xD, UW, UX, UY, bQ, UZ, xE, U0, U1, U2, xF, xG, xH, xI, dW, U3 int32
	var xJ, U4, U5, U6, a2, U7, U8, jN, xK, xL, U9, Va, Vb, xM, xN, xO int32
	var xP, dX, Vc, xQ, Vd, Ve, Vf, bR, Vg, xR, Vh, Vi, Vj, xS, xT, xU int32
	var xV, dY, Vk, xW, Vl, Vm, Vn, a3, Vo, Vp, jO, xX, xY, Vq, Vr, Vs int32
	var xZ, x0, x1, x2, dZ, Vt, x3, Vu, Vv, Vw, bS, Vx, x4, Vy, Vz, VA int32
	var x5, x6, x7, x8, d0, VB, x9, VC, VD, VE, bT, VF, ya, VG, VH, VI int32
	var yb, yc, yd, ye, d1, VJ, yf, VK, VL, VM, a4, VN, VO, jP, yg, yh int32
	var VP, VQ, VR, yi, yj, yk, yl, d2, VS, ym, VT, VU, VV, bU, VW, yn int32
	var VX, VY, VZ, yo, yp, yq, yr, d3, V0, ys, V1, V2, V3, bV, V4, yt int32
	var V5, V6, V7, yu, yv, yw, yx, d4, V8, yy, V9, Wa, Wb, bW, Wc, yz int32
	var Wd, We, Wf, yA, yB, yC, yD, aC, Wg, Wh, Wi, Wj, yE, d5, Wk, Wl int32
	var Wm, Wn, jQ, Wo, Wp, d6, yF, yG, Wq, Wr, Ws, Wt, jR, yH, yI, yJ int32
	var yK, Wu, Wv, d7, d8, yL, bX, Ww, Wx, cl, yM, cm, Wy, Wz, cn, yN int32
	var yO, yP, yQ, yR, yS, WA, jS, WB, WC, WD, yT, yU, WE, WF, d9, co int32
	var WG, WH, bY, jT, cp, WI, WJ, cq, yV, yW, yX, yY, yZ, y0, WK, WL int32
	var WM, WN, y1, y2, y3, y4, y5, WO, WP, WQ, WR, jU, y6, y7, y8, WS int32
	var WT, a5, y9, WU, WV, WW, WX, za, zb, WY, fv, zc, zd, ze, zf, zg int32
	var WZ, W0, zh, ea, eb, W1, W2, bZ, zi, cr, W3, W4, W5, b0, jV, zj int32
	var zk, zl, zm, zn, zo, W6, W7, cs, zp, zq, W8, W9, Xa, zr, zs, zt int32
	var zu, ec, zv, fw, Xb, Xc, ak, Xd, Xe, Xf, Xg, zw, zx, zy, zz, zA int32
	var Xh, Xi, jW, a6, Xj, Xk, b1, zB, ct, Xl, Xm, zC, zD, zE, zF, zG int32
	var zH, zI, zJ, zK, Xn, Xo, cu, Xp, Xq, Xr, Xs, zL, zM, zN, jX, zO int32
	var zP, Xt, Xu, a7, zQ, Xv, Xw, Xx, Xy, zR, zS, Xz, fx, zT, zU, zV int32
	var zW, zX, XA, XB, zY, ed, ee, XC, XD, b2, zZ, cv, XE, XF, XG, b3 int32
	var jY, z0, z1, z2, z3, z4, z5, XH, XI, cw, z6, z7, XJ, XK, XL, z8 int32
	var z9, Aa, Ab, ef, Ac, fy, XM, XN, al, XO, XP, XQ, XR, Ad, Ae, Af int32
	var Ag, Ah, XS, XT, jZ, a8, XU, XV, b4, Ai, cx, XW, XX, Aj, Ak, Al int32
	var Am, An, Ao, Ap, Aq, Ar, XY, XZ, cy, X0, X1, X2, X3, As, At, Au int32
	var j0, Av, Aw, Ax, eg, X4, X5, X6, X7, j1, X8, Ay, Az, X9, Ya, Yb int32
	var Yc, j2, AA, AB, AC, j3, a9, j4, Yd, Ye, Yf, Yg, eh, Yh, AD, Yi int32
	var Yj, Yk, aD, Yl, Ym, j5, AE, j6, AF, j7, AG, AH, AI, AJ, Yn, Yo int32
	var Yp, AK, AL, AM, AN, cz, Yq, Yr, cA, Ys, Yt, AO, AP, AQ, AR, Yu int32
	var Yv, cB, Yw, Yx, Yy, AS, AT, Yz, YA, ba, YB, AU, YC, AV, YD, YE int32
	var j8, AW, AX, YF, j9, AY, YG, YH, AZ, cC, ka, A0, A1, A2, A3, YI int32
	var YJ, YK, A4, A5, A6, YL, YM, bb, YN, A7, YO, A8, YP, YQ, kb, A9 int32
	var Ba, Bb, Bc, Bd, kc, YR, Be, YS, YT, Bf, Bg, kd, Bh, Bi, Bj, YU int32
	var YV, ei, YW, Bk, YX, Bl, YY, YZ, aE, ke, Bm, kf, Bn, Bo, Bp, Bq int32
	var Br, Bs, Y0, Bt, Y1, Y2, Bu, Bv, Bw, Bx, Y3, Y4, bc, Y5, By, Y6 int32
	var Bz, Y7, Y8, kg, BA, BB, BC, BD, BE, kh, Y9, BF, Za, Zb, BG, BH int32
	var ki, BI, BJ, kj, ej, Zc, Zd, Ze, Zf, kk, Zg, BK, BL, Zh, Zi, Zj int32
	var Zk, kl, BM, BN, Zl, Zm, bd, BO, Zn, Zo, Zp, Zq, BP, BQ, Zr, fz int32
	var BR, BS, BT, BU, Zs, Zt, km, Zu, Zv, Zw, kn, BV, BW, BX, Zx, Zy int32
	var ek, Zz, BY, ZA, BZ, ZB, ZC, b5, ko, B0, B1, kp, ZD, ZE, B2, B3 int32
	var B4, B5, B6, ZF, ZG, ZH, ZI, kq, B7, B8, kr, el, ZJ, ZK, ZL, ZM int32
	var ks, ZN, B9, Ca, ZO, ZP, ZQ, ZR, kt, Cb, Cc, Cd, ku, U, fA, ZS int32
	var ZT, ZU, ZV, ZW, ZX, ZY, ZZ, Z0, em, Z1, Ce, Z2, Z3, Z4, aF, Z5 int32
	var Z6, kv, Cf, kw, Cg, kx, Ch, Ci, Cj, Ck, Z7, Z8, Z9, Cl, Cm, Cn int32
	var Co, en, aaa, Cp, aab, aac, aad, be, aae, aaf, ky, Cq, Cr, aag, aah, aai int32
	var Cs, Ct, Cu, Cv, eo, aaj, Cw, aak, aal, aam, b6, aan, Cx, aao, aap, aaq int32
	var Cy, Cz, CA, CB, ep, aar, CC, aas, aat, aau, b7, aav, CD, aaw, aax, aay int32
	var CE, CF, CG, CH, eq, aaz, CI, aaA, aaB, aaC, N, aaD, aaE, aaF, CJ, CK int32
	var aaG, aaH, er, aaI, CL, aaJ, CM, aaK, aaL, bf, kz, CN, CO, kA, aaM, aaN int32
	var es, aaO, CP, aaP, CQ, aaQ, aaR, b8, kB, CR, CS, kC, CT, CU, CV, CW int32
	var CX, aaS, aaT, aaU, kD, kE, CY, aaV, aaW, aaX, CZ, C0, C1, C2, C3, et int32
	var aaY, C4, aaZ, aa0, aa1, b9, aa2, C5, aa3, aa4, aa5, C6, C7, C8, ca, C9 int32
	var Da, aa6, aa7, aa8, Db, Dc, aa9, aba, abb, Dd, De, Df, Dg, Dh, fB, fC int32
	var Di, Dj, Dk, Dl, Dm, Dn, Do, Dp, Dq, Dr, cD, cE, kF, kG, kH, kI int32
	var kJ, kK, kL, fD, Ds, fE, fF, fG, fH, fI, fJ, fK, fL, Dt, kM, kN int32
	var kO, Du, fM, Dv, Dw, Dx, Dy, V, Dz, DA, DB, u, v, w, DC, DD int32
	var fN, fO, fP, DE, DF, DG, DH, G, H, I, DI, DJ, DK, cb, cc, k int32
	var l, n, DL, cF, s, t, o, p, q, r, O, P, B, C, D, DM int32
	var J, eu, ev, y, z, A, h, i, ew, ex, ey, DN, abc, abd, abe, DO int32
	var DP, DQ, DR, DS, kP, aG, aH, kQ, c, d, e, f, g, fQ, DT, DU int32
	var W, X, Y, aI, aJ, fR, DV, DW, fS, DX, DY, DZ, D0, D1, D2, D3 int32
	var D4, abf, D5, abg, abh, kR, D6, fT, abi, D7, D8, abj, abk, abl, abm, abn int32
	var abo, D9, kS int32
	var abp, abq, kT, abr int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ej, Kx, KM, K4, Ll, LA, LS, L0, Mf, Mo, Mx, MG, MV, M5, Ne, Nn
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = NA, NM, N4, Oc, Oo, OC, OO, OY, O7, Ph, PB, PG, PO, PW, P4, RP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = R6, Se, Ss, SA, SI, SQ, SY, S7, UZ, U7, Vg, Vo, Vx, VF, VN, VW
	_, _, _, _, _, _, _, _, _, _, _, _, _ = V4, Wc, Wo, X8, Yl, Zg, ZN, Z5, aae, aan, aav, aaD, aa2
	bg = 0
	Ea = m.G0
	b = Ea - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bg
	Eb = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[1])))
	if kU == bg {
		goto eS
	}
	if kU == l0 {
		kS = bg
		goto aq
	}
	Ec = m.G1
	Ed = m.G6
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed)))
	m.Env.PyErr_SetString(m, Ee, Ec+86954)
	a = m.M
	kS = -1
aq:
	m.G0 = b + 272
	return kS
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	kV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kV {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kV + 1
eT:
	kW = m.G1
	*(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[1]))) = l0
	ez = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[2]))) = ez
	cd = 1
	if ez == 0 {
		goto Q
	}
	kX = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < kX {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = kX + 1
eU:
	kY = m.G1
	kZ = m.Env.PyImport_AddModuleRef(m, kY+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[3]))) = kZ
	if kZ == 0 {
		goto Q
	}
	k0 = m.G1
	k1 = m.Env.PyImport_AddModuleRef(m, k0+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[4]))) = k1
	if k1 == 0 {
		goto Q
	}
	k2 = 0
	fU = m.G1
	Ef = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[1])))
	Eg = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[3])))
	Eh = m.Env.PyObject_SetAttrString(m, Ef, fU+71284, Eg)
	a = m.M
	if Eh < k2 {
		aG = k2
		aH = cd
		goto m
	}
	Ei = m.G7
	fV = *(*int32)(unsafe.Add(a, uint32(Ei)))
	if fV&-65536 == 51314688 {
		goto ar
	}
	k3 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(fV) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(fV)>>(uint(k3)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	fW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fW + 36565
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fW + 38923
	k4 = b + 64
	Ej = m.Env.PyOS_snprintf(m, k4, int32(200), fW+58098, b+k3)
	a = m.M
	fX = 0
	Ek = m.Env.PyErr_WarnEx(m, fX, k4, int32(1))
	a = m.M
	if fX <= Ek {
		goto ar
	}
	aG = fX
	aH = 1
m:
	kQ = 0
	c = aG
	d = kQ
	e = kQ
	f = aH
	g = kQ
a:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fQ == 0 {
		goto R
	}
	DT = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < DT {
		goto R
	}
	DU = DT + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = DU
	if DU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
R:
	W = c
	X = d
	Y = e
	aI = f
	aJ = g
n:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if fR == 0 {
		goto S
	}
	DV = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < DV {
		goto S
	}
	DW = DV + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = DW
	if DW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
S:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if fS == 0 {
		goto T
	}
	DX = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < DX {
		goto T
	}
	DY = DX + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = DY
	if DY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
T:
	if X == 0 {
		goto U
	}
	DZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < DZ {
		goto U
	}
	D0 = DZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = D0
	if D0 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
U:
	if Y == 0 {
		goto V
	}
	D1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < D1 {
		goto V
	}
	D2 = D1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = D2
	if D2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	if W == 0 {
		goto W
	}
	D3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < D3 {
		goto W
	}
	D4 = D3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = D4
	if D4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
W:
	abf = m.G1
	D5 = *(*int32)(unsafe.Add(a, uint32(abf)+uint32(_consts[1])))
	if D5 == 0 {
		goto eV
	}
	abg = m.G1
	abh = *(*int32)(unsafe.Add(a, uint32(abg)+uint32(_consts[2])))
	if aJ^1|base.B2i32(abh == 0) != 0 {
		fT = D5
		goto eW
	}
	kR = m.G1
	Fn3477(m, kR+36560, aI, kR+1979)
	a = m.M
	D6 = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[1])))
	if D6 == 0 {
		goto o
	}
	fT = D6
eW:
	abi = m.G1
	*(*int32)(unsafe.Add(a, uint32(abi)+uint32(_consts[1]))) = 0
	D7 = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < D7 {
		goto o
	}
	D8 = D7 + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = D8
	if D8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
o:
	abn = m.G1
	abo = *(*int32)(unsafe.Add(a, uint32(abn)+uint32(_consts[1])))
	if abo != 0 {
		goto eX
	}
	D9 = -1
eY:
	kS = D9
	goto aq
Q:
	aG = 0
	aH = cd
	goto m
ar:
	fY = 0
	El = m.G1
	k5 = m.Env.PyTuple_New(m, fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[5]))) = k5
	if k5 == fY {
		aG = fY
		aH = cd
		goto m
	}
	fZ = 0
	k6 = m.G1
	k7 = m.Env.PyBytes_FromStringAndSize(m, k6+89434, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[6]))) = k7
	if k7 == fZ {
		aG = fZ
		aH = cd
		goto m
	}
	f0 = 0
	k8 = m.G1
	k9 = m.Env.PyUnicode_FromStringAndSize(m, k8+89434, f0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[7]))) = k9
	if k9 == f0 {
		aG = f0
		aH = cd
		goto m
	}
	f1 = 0
	Q = m.Env.PyBytes_FromStringAndSize(m, f1, int32(14225))
	a = m.M
	if Q == f1 {
		aG = f1
		aH = cd
		goto m
	}
	cG = Q + 16
	la = 0
	lb = la
	f2 = la
eZ:
	Em = m.G1
	En = int32(*(*uint8)(unsafe.Add(a, uint32(Em+311616+f2))))
	ce = lb
	eA = En | 65280
	bh = f2 + 1
e0:
	if eA&1 == 0 {
		goto e1
	}
	Eo = m.G1
	Ep = int32(*(*uint8)(unsafe.Add(a, uint32(Eo+311616+bh))))
	*(*uint8)(unsafe.Add(a, uint32(cG+ce))) = uint8(Ep)
	lc = 1
	eC = ce + lc
	eD = bh + lc
e2:
	if 14225 <= uint32(eC) {
		goto e3
	}
	if eA&512 == 0 {
		lb = eC
		f2 = eD
		goto eZ
	}
	ce = eC
	eA = int32(uint32(eA) >> 1)
	bh = eD
	goto e0
e3:
	if eD != 10300 {
		goto e4
	}
	f7 = 0
	f8 = f7
	eE = f7
	f9 = f7
e5:
	Et = m.G1
	Eu = int32(*(*uint16)(unsafe.Add(a, uint32(Et+309200+eE))))
	lg = Eu & 511
	lh = 0
	eF = m.Env.PyUnicode_DecodeUTF8(m, cG+f8, lg, lh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eF
	if eF == lh {
		eG = eF
		goto as
	}
	if uint32(f9) < 82 {
		eG = eF
		goto as
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	Ev = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eG = Ev
as:
	if eG != 0 {
		goto e6
	}
	li = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < li {
		goto w
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lj
	if lj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	aG = 0
	aH = 1
	goto m
e1:
	ld = bh + 2
	Eq = m.G1
	le = Eq + 311616 + bh
	lf = int32(*(*int8)(unsafe.Add(a, uint32(le))))
	f3 = lf & 255
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(le+1))))
	if lf <= -1 {
		goto e7
	}
	f4 = ld
	eB = cH
	f5 = f3
at:
	f6 = eB + 3
	if f6 == 0 {
		goto e8
	}
	base.MemoryCopy(m, cG+ce, cG+(ce-(f5+eB))+-3, f6)
e8:
	eC = f6 + ce
	eD = f4
	goto e2
e7:
	if !(base.I32_extend8_s(cH) < 0) {
		f4 = ld
		eB = cH & 31
		f5 = cH<<2&384 + f3
		goto at
	}
	Er = m.G1
	Es = int32(*(*uint8)(unsafe.Add(a, uint32(Er+311616+bh+2))))
	f4 = bh + 3
	eB = Es
	f5 = cH<<7&16256 + f3
	goto at
au:
	kP = 0
	c = kP
	d = DS
	e = kP
	f = DO
	g = kP
	goto a
av:
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aG = 0
	aH = DR
	goto m
e4:
	abc = m.G1
	abd = m.G6
	abe = *(*int32)(unsafe.Add(a, uint32(abd)))
	m.Env.PyErr_SetString(m, abe, abc+57320)
	a = m.M
	DO = 1
	DP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < DP {
		DS = 0
		goto au
	}
	DQ = DP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = DQ
	if DQ != 0 {
		DS = 0
		goto au
	}
	DR = DO
	goto av
e9:
	ga = lk
	eH = -264
fa:
	lm = m.G1
	Ex = int32(*(*uint16)(unsafe.Add(a, uint32(lm+311344+eH+264))))
	ln = Ex & 511
	lo = m.Env.PyBytes_FromStringAndSize(m, cG+ga, ln)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lm+784916+eH+2984))) = lo
	if lo != 0 {
		goto fb
	}
	gb = 1
	lp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lp {
		h = gb
		i = 0
		goto b
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lq
	if lq != 0 {
		h = gb
		i = 0
		goto b
	}
	DR = gb
	goto av
e6:
	Ew = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ew+784916+eE+588))) = eG
	lk = f8 + lg
	ll = f9 + 1
	if ll != 533 {
		f8 = lk
		eE = eE + 4
		f9 = ll
		goto e5
	}
	goto e9
t:
	DN = 0
	c = ew
	d = DN
	e = DN
	f = ex
	g = ey
	goto a
b:
	ew = 0
	ex = h
	ey = i
	goto t
fc:
	ls = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ls {
		goto aw
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lt
	if lt != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aw:
	gc = 588
fd:
	Ey = m.G1
	Ez = *(*int32)(unsafe.Add(a, uint32(Ey+784916+gc)))
	EA = m.Env.PyObject_Hash(m, Ez)
	a = m.M
	if EA == -1 {
		goto w
	}
	lu = gc + 4
	if lu != 2984 {
		gc = lu
		goto fd
	}
	cI = -44
	eI = 0
fe:
	if 6 < uint32(eI) {
		goto ff
	}
	EB = m.G1
	abp = int64(*(*int8)(unsafe.Add(a, uint32(EB+321917+eI))))
	kT = abp
ax:
	ED = m.G1
	lv = m.Env.PyLong_FromLongLong(m, kT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ED+784916+cI+3028))) = lv
	if lv == 0 {
		goto w
	}
	lw = cI + 4
	if lw != 0 {
		cI = lw
		eI = eI + 1
		goto fe
	}
	EE = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = EE
	lx = 1
	cJ = m.Env.PyTuple_Pack(m, lx, b)
	a = m.M
	if cJ == 0 {
		goto fg
	}
	ly = m.G1
	lz = Fn3461(m, 0, ly+645296, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[8]))) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < lA {
		lC = lz
		goto fh
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = lB
	if lB != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
fi:
	EF = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[8])))
	lC = EG
fh:
	if lC != 0 {
		goto ay
	}
fg:
	EH = m.Env.PyErr_Occurred(m)
	a = m.M
	if EH == 0 {
		goto ay
	}
	eu = 0
	ev = lx
x:
	y = eu
	z = 0
	A = ev
g:
	c = y
	d = 0
	e = z
	f = A
	g = 1
	goto a
fb:
	lr = eH + 4
	if lr != 0 {
		ga = ga + ln
		eH = lr
		goto fa
	}
	goto fc
ff:
	if cI == -4 {
		kT = 4294967296
		goto ax
	}
	EC = m.G1
	abq = int64(*(*int32)(unsafe.Add(a, uint32(EC+321924+cI+16))))
	kT = abq
	goto ax
ay:
	gd = 0
	EI = m.Env.PyErr_Occurred(m)
	a = m.M
	if EI != 0 {
		J = gd
		goto i
	}
	EJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if EJ != 0 {
		J = gd
		goto i
	}
	lD = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if lD == 0 {
		goto y
	}
	EK = m.G1
	cK = m.Env.PyUnicode_FromStringAndSize(m, EK+80167, int32(9))
	a = m.M
	if cK == 0 {
		goto y
	}
	cL = m.Env.PyObject_GetItem(m, lD, cK)
	a = m.M
	lE = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < lE {
		goto az
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lF
	if lF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
az:
	if cL == 0 {
		goto y
	}
	lG = m.Env.PyObject_IsTrue(m, cL)
	a = m.M
	lH = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < lH {
		goto aA
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = lI
	if lI != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aA:
	if lG == -1 {
		goto y
	}
	EL = m.G1
	*(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[9]))) = lG
fj:
	ge = m.G1
	lK = 0
	EO = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[8])))
	lL = Fn3461(m, EO, ge+645384, lK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[10]))) = lL
	if lL != 0 {
		goto fk
	}
	EP = m.Env.PyErr_Occurred(m)
	a = m.M
	if EP != 0 {
		J = lK
		goto i
	}
fk:
	EQ = m.G1
	ER = *(*int32)(unsafe.Add(a, uint32(EQ)+uint32(_consts[11])))
	if ER == 0 {
		goto fl
	}
	lM = 0
	gf = m.G1
	ES = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[1])))
	ET = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[12])))
	EU = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[13])))
	EV = m.Env.PyObject_SetAttr(m, ES, ET, EU)
	a = m.M
	if EV < lM {
		J = lM
		goto i
	}
fl:
	gg = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if gg != 0 {
		goto fm
	}
	eu = 0
	ev = 1
	goto x
i:
	eu = J
	ev = 1
	goto x
y:
	lJ = 1
	EM = m.G1
	*(*int32)(unsafe.Add(a, uint32(EM)+uint32(_consts[9]))) = lJ
	EN = m.Env.PyErr_Occurred(m)
	a = m.M
	if EN != 0 {
		eu = gd
		ev = lJ
		goto x
	}
	goto fj
fm:
	EW = m.G1
	EX = m.Env.PyDict_GetItemString(m, gg, EW+36565)
	a = m.M
	if EX != 0 {
		goto fn
	}
	lN = 0
	lO = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[1])))
	EZ = m.Env.PyDict_SetItemString(m, gg, lO+36565, EY)
	a = m.M
	if EZ < lN {
		J = lN
		goto i
	}
fn:
	lP = 0
	E0 = Fn3462(m)
	a = m.M
	if E0 < lP {
		J = lP
		goto i
	}
	lQ = 0
	E1 = Fn3463(m)
	a = m.M
	if E1 < lQ {
		J = lQ
		goto i
	}
	lR = 0
	E2 = Fn3464(m)
	a = m.M
	if E2 < lR {
		J = lR
		goto i
	}
	lS = 0
	E3 = Fn3465(m)
	a = m.M
	if E3 < lS {
		J = lS
		goto i
	}
	lT = 0
	E4 = Fn3466(m)
	a = m.M
	if E4 < lT {
		J = lT
		goto i
	}
	lU = 0
	E5 = Fn3467(m)
	a = m.M
	if E5 < lU {
		J = lU
		goto i
	}
	lV = 0
	E6 = Fn3468(m)
	a = m.M
	if E6 < lV {
		J = lV
		goto i
	}
	lW = 0
	E7 = Fn3469(m)
	a = m.M
	if E7 < lW {
		J = lW
		goto i
	}
	lX = 0
	E8 = Fn3470(m)
	a = m.M
	if E8 < lX {
		J = lX
		goto i
	}
	lY = 0
	E9 = Fn3471(m)
	a = m.M
	if E9 < lY {
		J = lY
		goto i
	}
	lZ = 0
	Fa = Fn3472(m)
	a = m.M
	if Fa < lZ {
		J = lZ
		goto i
	}
	l1 = 0
	F = 1
	Fb = Fn3473(m)
	a = m.M
	if l1 <= Fb {
		goto fo
	}
	k = l1
	l = 1
	n = F
c:
	DL = 0
	c = k
	d = DL
	e = DL
	f = l
	g = n
	goto a
h:
	DM = 0
	c = DM
	d = B
	e = DM
	f = C
	g = D
	goto a
k:
	ew = 0
	ex = O
	ey = P
	goto t
d:
	W = 0
	X = o
	Y = p
	aI = q
	aJ = r
	goto n
e:
	o = s
	p = 0
	q = t
	r = 1
	goto d
r:
	s = 0
	t = cF
	goto e
fo:
	eJ = 0
	Fc = m.G1
	Fd = *(*int32)(unsafe.Add(a, uint32(Fc)+uint32(_consts[14])))
	eK = Fn3474(m, Fd, eJ, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eK
	l2 = 7
	if eK == eJ {
		B = eJ
		C = l2
		D = F
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eK
	l3 = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[2])))
	Ff = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[14])))
	Fg = m.Env.PyDict_SetItem(m, Fe, Ff, eK)
	a = m.M
	if Fg < 0 {
		O = l2
		P = F
		goto k
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l4 = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < l4 {
		goto aB
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = l5
	if l5 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
aB:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cM
	Fh = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[15])))
	eL = Fn3474(m, Fi, cM, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eL
	l6 = 8
	if eL == cM {
		B = cM
		C = l6
		D = F
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eL
	l7 = m.G1
	Fj = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[2])))
	Fk = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[15])))
	Fl = m.Env.PyDict_SetItem(m, Fj, Fk, eL)
	a = m.M
	if Fl < 0 {
		O = l6
		P = F
		goto k
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l8 = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < l8 {
		goto aC
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = l9
	if l9 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
aC:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cN
	Fm = m.G1
	Fn = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[16])))
	eM = Fn3474(m, Fn, cN, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eM
	ma = 9
	if eM == cN {
		B = cN
		C = ma
		D = F
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eM
	mb = m.G1
	Fo = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[2])))
	Fp = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[16])))
	Fq = m.Env.PyDict_SetItem(m, Fo, Fp, eM)
	a = m.M
	if Fq < 0 {
		O = ma
		P = F
		goto k
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mc = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < mc {
		goto aD
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = md
	if md != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
aD:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cO
	Fr = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[17])))
	eN = Fn3474(m, Fs, cO, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eN
	me = 10
	if eN == cO {
		B = cO
		C = me
		D = F
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eN
	mf = m.G1
	Ft = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[2])))
	Fu = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[17])))
	Fv = m.Env.PyDict_SetItem(m, Ft, Fu, eN)
	a = m.M
	if Fv < 0 {
		O = me
		P = F
		goto k
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mg = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < mg {
		goto aE
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = mh
	if mh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
aE:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eO
	Fw = m.G1
	Fx = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[18])))
	eP = Fn3474(m, Fx, eO, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eP
	mi = 11
	if eP == eO {
		h = mi
		i = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eP
	mj = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[2])))
	Fz = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[18])))
	FA = m.Env.PyDict_SetItem(m, Fy, Fz, eP)
	a = m.M
	if FA < 0 {
		O = mi
		P = F
		goto k
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mk = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < mk {
		goto aF
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = ml
	if ml != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
aF:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eQ
	FB = m.G1
	FC = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[19])))
	eR = Fn3474(m, FC, eQ, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eR
	mm = 12
	if eR == eQ {
		h = mm
		i = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eR
	mn = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[2])))
	FE = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[19])))
	FF = m.Env.PyDict_SetItem(m, FD, FE, eR)
	a = m.M
	if FF < 0 {
		O = mm
		P = F
		goto k
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mo = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < mo {
		goto aG
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = mp
	if mp != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
aG:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eS
	cP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3475(m, cP, b+60, b+52, b+48)
	a = m.M
	mq = 15
	FG = m.G1
	FH = *(*int32)(unsafe.Add(a, uint32(FG)+uint32(_consts[20])))
	gn = Fn3474(m, FH, eS, eS)
	a = m.M
	if gn == eS {
		cQ = mq
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gn
	mr = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[2])))
	FJ = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[20])))
	FK = m.Env.PyDict_SetItem(m, FI, FJ, gn)
	a = m.M
	if FK < 0 {
		cQ = mq
		goto X
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ms = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < ms {
		goto aH
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = mt
	if mt != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
aH:
	mu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mu
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[20])))
	gq = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[1])))
	FL = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	mx = *(*int32)(unsafe.Add(a, uint32(FL)+76))
	if mx == mu {
		goto fp
	}
	FM = m.T0[mx].(func(*base.Module, int32, int32, int32) int32)(m, gq, mw, 0)
	a = m.M
	my = FM
fq:
	if 0 <= my {
		goto fr
	}
	cQ = 16
X:
	FS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3459(m, FS)
	a = m.M
	mA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mA
	FT = m.G3
	FU = *(*int32)(unsafe.Add(a, uint32(FT)))
	FV = Fn3476(m, cP, FU)
	a = m.M
	if FV == mA {
		mB = cQ
		goto fs
	}
	eT = m.G1
	Fn3477(m, eT+36565, cQ, eT+1979)
	a = m.M
	Fn3478(m, cP, b+56, b+44, b+40)
	a = m.M
	FW = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[2])))
	FX = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[21])))
	FY = m.G12
	FZ = m.Env.PyDict_SetItem(m, FW, FX, FY)
	a = m.M
	if 0 <= FZ {
		goto ft
	}
	mB = 19
fs:
	F0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	F1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	F2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3479(m, cP, F0, F1, F2)
	a = m.M
	k = 0
	l = mB
	n = F
	goto c
aI:
	cR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3475(m, cR, b+48, b+52, b+60)
	a = m.M
	mD = 22
	Gc = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(Gc)+uint32(_consts[22])))
	mE = 0
	cf = Fn3474(m, Gd, mE, mE)
	a = m.M
	if cf != 0 {
		goto fu
	}
	eU = 0
	cS = mD
Y:
	Go = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3459(m, Go)
	a = m.M
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eV
	Gp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3459(m, Gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eV
	Fn3459(m, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eV
	Gq = m.G3
	Gr = *(*int32)(unsafe.Add(a, uint32(Gq)))
	Gs = Fn3476(m, cR, Gr)
	a = m.M
	if Gs == eV {
		mQ = cS
		goto fv
	}
	eW = m.G1
	Fn3477(m, eW+36565, cS, eW+1979)
	a = m.M
	Fn3478(m, cR, b+40, b+44, b+56)
	a = m.M
	Gt = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[2])))
	Gu = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[23])))
	Gv = m.G12
	Gw = m.Env.PyDict_SetItem(m, Gt, Gu, Gv)
	a = m.M
	if 0 <= Gw {
		goto fw
	}
	mQ = 26
fv:
	Gx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Gy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Gz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3479(m, cR, Gx, Gy, Gz)
	a = m.M
	k = 0
	l = mQ
	n = F
	goto c
ft:
	F6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3459(m, F6)
	a = m.M
	mC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mC
	F7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3459(m, F7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mC
	F8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3459(m, F8)
	a = m.M
	F9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Ga = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Gb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3479(m, cP, F9, Ga, Gb)
	a = m.M
	goto aI
fx:
	F3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3459(m, F3)
	a = m.M
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gr
	F4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3459(m, F4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gr
	F5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3459(m, F5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gr
	goto aI
fp:
	FN = m.Env.PyObject_SetAttr(m, gq, mw, int32(0))
	a = m.M
	my = FN
	goto fq
fr:
	mz = m.G1
	FO = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[2])))
	FP = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[21])))
	FQ = m.G11
	FR = m.Env.PyDict_SetItem(m, FO, FP, FQ)
	a = m.M
	if 0 <= FR {
		goto fx
	}
	cQ = 17
	goto X
aJ:
	cT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3475(m, cT, b+60, b+52, b+48)
	a = m.M
	mR = 29
	GJ = m.G1
	GK = *(*int32)(unsafe.Add(a, uint32(GJ)+uint32(_consts[24])))
	gv = 0
	gw = Fn3474(m, GK, gv, gv)
	a = m.M
	if gw == gv {
		cU = mR
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gw
	mS = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[2])))
	GM = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[24])))
	GN = m.Env.PyDict_SetItem(m, GL, GM, gw)
	a = m.M
	if GN < 0 {
		cU = mR
		goto Z
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mT = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < mT {
		goto aK
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = mU
	if mU != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
aK:
	mV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mV
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[24])))
	gy = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[1])))
	GO = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	mY = *(*int32)(unsafe.Add(a, uint32(GO)+76))
	if mY == mV {
		goto fy
	}
	GP = m.T0[mY].(func(*base.Module, int32, int32, int32) int32)(m, gy, mX, 0)
	a = m.M
	mZ = GP
fz:
	if 0 <= mZ {
		goto fA
	}
	cU = 30
Z:
	GV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3459(m, GV)
	a = m.M
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cV
	GW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3459(m, GW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cV
	Fn3459(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cV
	GX = m.G3
	GY = *(*int32)(unsafe.Add(a, uint32(GX)))
	GZ = Fn3476(m, cT, GY)
	a = m.M
	if GZ == cV {
		m1 = cU
		goto fB
	}
	eX = m.G1
	Fn3477(m, eX+36565, cU, eX+1979)
	a = m.M
	Fn3478(m, cT, b+56, b+44, b+40)
	a = m.M
	G4 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[2])))
	G9 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[25])))
	Ha = m.G12
	Hb = m.Env.PyDict_SetItem(m, G4, G9, Ha)
	a = m.M
	if 0 <= Hb {
		goto fC
	}
	m1 = 33
fB:
	Hc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Hd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	He = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3479(m, cT, Hc, Hd, He)
	a = m.M
	k = 0
	l = m1
	n = F
	goto c
fw:
	GD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3459(m, GD)
	a = m.M
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gu
	GE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3459(m, GE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gu
	GF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3459(m, GF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gu
	GG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	GH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	GI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3479(m, cR, GG, GH, GI)
	a = m.M
	goto aJ
fD:
	GA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3459(m, GA)
	a = m.M
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gt
	GB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3459(m, GB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gt
	GC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3459(m, GC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gt
	goto aJ
fu:
	mF = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[2])))
	Gf = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[22])))
	Gg = m.Env.PyDict_SetItem(m, Ge, Gf, cf)
	a = m.M
	if Gg < 0 {
		eU = cf
		cS = mD
		goto Y
	}
	mG = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < mG {
		goto aL
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = mH
	if mH != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aL:
	mI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mI
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[22])))
	gs = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[1])))
	Gh = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(Gh)+76))
	if mL == mI {
		goto fE
	}
	Gi = m.T0[mL].(func(*base.Module, int32, int32, int32) int32)(m, gs, mK, 0)
	a = m.M
	mM = Gi
fF:
	mN = 0
	if mN <= mM {
		goto fG
	}
	eU = mN
	cS = 23
	goto Y
fE:
	Gj = m.Env.PyObject_SetAttr(m, gs, mK, int32(0))
	a = m.M
	mM = Gj
	goto fF
fG:
	mO = 0
	mP = m.G1
	Gk = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[2])))
	Gl = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[23])))
	Gm = m.G11
	Gn = m.Env.PyDict_SetItem(m, Gk, Gl, Gm)
	a = m.M
	if mO <= Gn {
		goto fD
	}
	eU = mO
	cS = 24
	goto Y
aM:
	cW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3475(m, cW, b+48, b+52, b+60)
	a = m.M
	m2 = m.G1
	Ho = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ho
	gB = 36
	Hp = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[27])))
	bi = Fn3474(m, Hp, b+64, 1)
	a = m.M
	if bi != 0 {
		goto fH
	}
	cX = 0
	cg = gB
z:
	HB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3459(m, HB)
	a = m.M
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eY
	HC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3459(m, HC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eY
	Fn3459(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eY
	HD = m.G3
	HE = *(*int32)(unsafe.Add(a, uint32(HD)))
	HF = Fn3476(m, cW, HE)
	a = m.M
	if HF == eY {
		ng = cg
		goto fI
	}
	eZ = m.G1
	Fn3477(m, eZ+36565, cg, eZ+1979)
	a = m.M
	Fn3478(m, cW, b+40, b+44, b+56)
	a = m.M
	HG = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[2])))
	HH = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[28])))
	HI = m.G12
	HJ = m.Env.PyDict_SetItem(m, HG, HH, HI)
	a = m.M
	if 0 <= HJ {
		goto fJ
	}
	ng = 40
fI:
	HK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	HL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	HM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3479(m, cW, HK, HL, HM)
	a = m.M
	k = 0
	l = ng
	n = 1
	goto c
fC:
	Hi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3459(m, Hi)
	a = m.M
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gA
	Hj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3459(m, Hj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gA
	Hk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3459(m, Hk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gA
	Hl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Hm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Hn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3479(m, cT, Hl, Hm, Hn)
	a = m.M
	goto aM
fK:
	Hf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3459(m, Hf)
	a = m.M
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gz
	Hg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3459(m, Hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gz
	Hh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3459(m, Hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gz
	goto aM
fy:
	GQ = m.Env.PyObject_SetAttr(m, gy, mX, int32(0))
	a = m.M
	mZ = GQ
	goto fz
fA:
	m0 = m.G1
	GR = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[2])))
	GS = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[25])))
	GT = m.G11
	GU = m.Env.PyDict_SetItem(m, GR, GS, GT)
	a = m.M
	if 0 <= GU {
		goto fK
	}
	cU = 31
	goto Z
aN:
	HW = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[14])))
	cY = Fn3481(m, HX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cY
	if cY != 0 {
		goto fL
	}
	cF = 42
	goto r
fJ:
	HQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3459(m, HQ)
	a = m.M
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gG
	HR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3459(m, HR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gG
	HS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3459(m, HS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gG
	HT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	HU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	HV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3479(m, cW, HT, HU, HV)
	a = m.M
	goto aN
fM:
	HN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3459(m, HN)
	a = m.M
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gF
	HO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3459(m, HO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gF
	HP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3459(m, HP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gF
	goto aN
fH:
	Hq = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(Hq)+uint32(_consts[26])))
	gC = Fn3480(m, bi, m3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gC
	if gC == 0 {
		cX = bi
		cg = gB
		goto z
	}
	Hr = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[2])))
	Ht = m.Env.PyDict_SetItem(m, Hs, m3, gC)
	a = m.M
	if Ht < 0 {
		cX = bi
		cg = gB
		goto z
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m4 = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < m4 {
		goto aO
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = m5
	if m5 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	m6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < m6 {
		goto aP
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = m7
	if m7 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aP:
	m8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = m8
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[26])))
	gE = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[1])))
	Hu = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(Hu)+76))
	if nb == m8 {
		goto fN
	}
	Hv = m.T0[nb].(func(*base.Module, int32, int32, int32) int32)(m, gE, na, 0)
	a = m.M
	nc = Hv
fO:
	nd = 0
	if nd <= nc {
		goto fP
	}
	cX = nd
	cg = 37
	goto z
fN:
	Hw = m.Env.PyObject_SetAttr(m, gE, na, int32(0))
	a = m.M
	nc = Hw
	goto fO
fP:
	ne = 0
	nf = m.G1
	Hx = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[2])))
	Hy = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[28])))
	Hz = m.G11
	HA = m.Env.PyDict_SetItem(m, Hx, Hy, Hz)
	a = m.M
	if ne <= HA {
		goto fM
	}
	cX = ne
	cg = 38
	goto z
fL:
	HY = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[29])))
	HZ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	ni = *(*int32)(unsafe.Add(a, uint32(HZ)+72))
	if ni == 0 {
		goto fQ
	}
	H0 = m.T0[ni].(func(*base.Module, int32, int32) int32)(m, cY, nh)
	a = m.M
	gH = H0
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gH
	if gH != 0 {
		goto fS
	}
	k = 0
	l = 42
	n = 1
	goto c
fQ:
	H1 = m.Env.PyObject_GetAttr(m, cY, nh)
	a = m.M
	gH = H1
	goto fR
fS:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nj = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < nj {
		goto aQ
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = nk
	if nk != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
aQ:
	nl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nl
	H2 = m.G1
	H3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	H4 = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[30])))
	nm = Fn3482(m, H3, H4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nm
	if nm == 0 {
		s = nl
		t = 42
		goto e
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nn = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < nn {
		goto aR
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = no
	if no != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
aR:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gK
	gL = 1
	np = m.G1
	H5 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[2])))
	H6 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[31])))
	H7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H8 = m.Env.PyDict_SetItem(m, H5, H6, H7)
	a = m.M
	if !(gK <= H8) {
		k = gK
		l = 42
		n = gL
		goto c
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nq = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < nq {
		goto aS
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = nr
	if nr != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
aS:
	ns = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ns
	nt = 43
	nu = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[2])))
	Ia = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[32])))
	Ib = m.G5
	Ic = m.Env.PyDict_SetItem(m, H9, Ia, Ib)
	a = m.M
	if Ic < ns {
		h = nt
		i = gL
		goto b
	}
	e0 = 0
	nv = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[2])))
	Ie = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[30])))
	If = m.G5
	Ig = m.Env.PyDict_SetItem(m, Id, Ie, If)
	a = m.M
	if Ig < e0 {
		c = e0
		d = e0
		e = e0
		f = nt
		g = gL
		goto a
	}
	Ih = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[14])))
	cZ = Fn3481(m, Ii)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cZ
	if cZ == 0 {
		cF = 44
		goto r
	}
	Ij = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[29])))
	Ik = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(Ik)+72))
	if nx == 0 {
		goto fT
	}
	Il = m.T0[nx].(func(*base.Module, int32, int32) int32)(m, cZ, nw)
	a = m.M
	gN = Il
fU:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gN
	am = 1
	ny = 44
	if gN == 0 {
		cb = ny
		cc = am
		goto p
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nz = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < nz {
		goto aT
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = nA
	if nA != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
aT:
	nB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nB
	In = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Ip = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[32])))
	nC = Fn3483(m, Io, Ip)
	a = m.M
	if nC < nB {
		O = ny
		P = am
		goto k
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nD = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < nD {
		goto aU
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = nE
	if nE != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
aU:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c0
	if nC == c0 {
		goto fV
	}
	Iq = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[32])))
	gQ = 0
	e1 = Fn3474(m, Ir, gQ, gQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e1
	nF = 45
	if e1 == gQ {
		k = c0
		l = nF
		n = am
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e1
	nG = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[2])))
	It = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[32])))
	Iu = m.Env.PyDict_SetItem(m, Is, It, e1)
	a = m.M
	if Iu < 0 {
		O = nF
		P = am
		goto k
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nH = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < nH {
		goto A
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = nI
	if nI == 0 {
		nS = gR
		goto aV
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
fW:
	IH = m.G1
	II = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[15])))
	c1 = Fn3481(m, II)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c1
	if c1 == 0 {
		DJ = c0
		DK = am
		goto aW
	}
	IJ = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[33])))
	IK = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	nU = *(*int32)(unsafe.Add(a, uint32(IK)+72))
	if nU == 0 {
		goto fX
	}
	IL = m.T0[nU].(func(*base.Module, int32, int32) int32)(m, c1, nT)
	a = m.M
	gU = IL
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gU
	if gU != 0 {
		goto fZ
	}
	cF = 49
	goto r
fT:
	Im = m.Env.PyObject_GetAttr(m, cZ, nw)
	a = m.M
	gN = Im
	goto fU
p:
	k = 0
	l = cb
	n = cc
	goto c
aV:
	m.Env.X_Py_Dealloc(m, nS)
	a = m.M
	goto A
fV:
	Iv = m.G1
	Iw = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[31])))
	aK = Fn3481(m, Iw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK
	nJ = 46
	if aK == 0 {
		k = c0
		l = nJ
		n = am
		goto c
	}
	Ix = m.G11
	if aK == Ix {
		goto aX
	}
	Iy = m.G12
	if aK == Iy {
		goto aX
	}
	Iz = m.G5
	if aK != Iz {
		goto f0
	}
aX:
	IA = m.G11
	e2 = aK
	nL = base.B2i32(aK != IA)
f1:
	nM = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < nM {
		goto aY
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = nN
	if nN != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if nL != 0 {
		goto fW
	}
	IC = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[30])))
	gS = 0
	e3 = Fn3474(m, ID, gS, gS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e3
	nO = 47
	if e3 == gS {
		h = nO
		i = am
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e3
	nP = m.G1
	IE = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[2])))
	IF = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[30])))
	IG = m.Env.PyDict_SetItem(m, IE, IF, e3)
	a = m.M
	if IG < 0 {
		O = nO
		P = am
		goto k
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nQ = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < nQ {
		goto A
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = nR
	if nR != 0 {
		goto A
	}
	nS = gT
	goto aV
f0:
	nK = m.Env.PyObject_IsTrue(m, aK)
	a = m.M
	if nK < 0 {
		O = nJ
		P = am
		goto k
	}
	IB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e2 = IB
	nL = base.B2i32(nK == 0)
	goto f1
aW:
	k = DJ
	l = 49
	n = DK
	goto c
fX:
	IM = m.Env.PyObject_GetAttr(m, c1, nT)
	a = m.M
	gU = IM
	goto fY
fZ:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nV = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < nV {
		goto aZ
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = nW
	if nW != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
aZ:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gW
	IN = m.G1
	R = 1
	IO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	IP = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[34])))
	nX = Fn3483(m, IO, IP)
	a = m.M
	if nX < gW {
		DJ = gW
		DK = R
		goto aW
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nY = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < nY {
		goto a0
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = nZ
	if nZ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
a0:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e4
	if nX == e4 {
		goto f2
	}
	IQ = m.G1
	IR = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[35])))
	gY = 0
	e5 = Fn3474(m, IR, gY, gY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e5
	n0 = 50
	if e5 == gY {
		u = e4
		v = n0
		w = R
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e5
	n1 = m.G1
	IS = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[2])))
	IT = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[35])))
	IU = m.Env.PyDict_SetItem(m, IS, IT, e5)
	a = m.M
	if IU < 0 {
		O = n0
		P = R
		goto k
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n2 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < n2 {
		goto a1
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = n3
	if n3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
f3:
	IZ = m.G1
	I0 = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[31])))
	aL = Fn3481(m, I0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL
	g0 = 54
	if aL == 0 {
		G = e4
		H = g0
		I = R
		goto j
	}
	I1 = m.G11
	if aL == I1 {
		goto a2
	}
	I2 = m.G12
	if aL == I2 {
		goto a2
	}
	I3 = m.G5
	if aL != I3 {
		goto f4
	}
a2:
	I4 = m.G11
	e6 = aL
	n7 = base.B2i32(aL != I4)
f5:
	n8 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < n8 {
		goto a3
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = n9
	if n9 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if n7 != 0 {
		goto f6
	}
	oa = m.G1
	ob = oa + 787932
	oc = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[36])))
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	if od < 1073741824 {
		oi = ob
		oj = oc
		ok = od
		goto a4
	}
	g1 = ob
a5:
	ol = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ol
	om = m.G1
	I6 = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[2])))
	I7 = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[37])))
	I8 = m.Env.PyDict_SetItem(m, I6, I7, ol)
	a = m.M
	if I8 < 0 {
		O = g0
		P = R
		goto k
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	on = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < on {
		goto a6
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = oo
	if oo != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
a6:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e7
	I9 = m.G1
	Ja = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[14])))
	g3 = Fn3481(m, Ja)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g3
	g4 = 57
	if g3 == e7 {
		u = e7
		v = g4
		w = R
		goto f
	}
	Jb = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[38])))
	op = m.Env.PyObject_HasAttrWithError(m, g3, Jc)
	a = m.M
	if op == -1 {
		G = e7
		H = g4
		I = R
		goto j
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	oq = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < oq {
		goto a7
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = or
	if or != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
a7:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g6
	if op != 0 {
		goto f7
	}
	Jd = m.G12
	os = *(*int32)(unsafe.Add(a, uint32(Jd)))
	if 1073741823 < os {
		goto f8
	}
	Je = m.G12
	*(*int32)(unsafe.Add(a, uint32(Je))) = os + 1
f8:
	Jf = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Jf
aa:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c3
	oG = m.G1
	Jq = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[2])))
	Jr = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[39])))
	Js = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Jt = m.Env.PyDict_SetItem(m, Jq, Jr, Js)
	a = m.M
	if Jt < c3 {
		c = c3
		d = c3
		e = c3
		f = g4
		g = R
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oH = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < oH {
		goto a8
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = oI
	if oI != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
a8:
	oJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oJ
	Ju = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[14])))
	g8 = Fn3481(m, Jv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g8
	if g8 != 0 {
		goto f9
	}
	s = oJ
	t = 59
	goto e
j:
	DI = 0
	c = DI
	d = DI
	e = G
	f = H
	g = I
	goto a
a9:
	DH = 0
	c = DH
	d = DH
	e = ap
	f = 78
	g = 1
	goto a
ba:
	o = 0
	p = DF
	q = DG
	r = 1
	goto d
B:
	DE = 0
	c = DE
	d = fN
	e = DE
	f = fO
	g = fP
	goto a
bb:
	DD = 0
	c = DD
	d = DD
	e = aq
	f = fj
	g = fi
	goto a
f:
	DC = 0
	c = DC
	d = DC
	e = u
	f = v
	g = w
	goto a
f2:
	n4 = 0
	n5 = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[2])))
	IW = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[35])))
	IX = m.G5
	IY = m.Env.PyDict_SetItem(m, IV, IW, IX)
	a = m.M
	if n4 <= IY {
		goto f3
	}
	k = n4
	l = 52
	n = R
	goto c
f4:
	n6 = m.Env.PyObject_IsTrue(m, aL)
	a = m.M
	if n6 < 0 {
		h = g0
		i = R
		goto b
	}
	I5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e6 = I5
	n7 = base.B2i32(n6 == 0)
	goto f5
a4:
	*(*int32)(unsafe.Add(a, uint32(oj))) = ok + 1
	g1 = oi
	goto a5
f6:
	oe = m.G1
	of = oe + 787928
	og = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[40])))
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	if 1073741823 < oh {
		g1 = of
		goto a5
	}
	oi = of
	oj = og
	ok = oh
	goto a4
f7:
	Jg = m.G1
	Jh = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[15])))
	aM = Fn3481(m, Jh)
	a = m.M
	if aM == 0 {
		ot = 0
		c = ot
		d = ot
		e = g6
		f = 58
		g = R
		goto a
	}
	Ji = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[33])))
	Jj = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(Jj)+72))
	if ov == 0 {
		goto ga
	}
	Jk = m.T0[ov].(func(*base.Module, int32, int32) int32)(m, aM, ou)
	a = m.M
	an = Jk
gb:
	if an != 0 {
		goto gc
	}
	c = 0
	d = aM
	e = g6
	f = 58
	g = R
	goto a
ga:
	Jl = m.Env.PyObject_GetAttr(m, aM, ou)
	a = m.M
	an = Jl
	goto gb
gc:
	ow = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ow {
		goto bc
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ox
	if ox != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bc:
	oy = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < oy {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = oy + 1
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	oz = m.G1
	Jm = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Jm
	Jn = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[42])))
	oA = 0
	Jo = m.Env.PyObject_VectorcallMethod(m, Jn, b+64, int32(-2147483646), oA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Jo
	Fn3459(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oA
	oB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < oB {
		goto bd
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = oC
	if oC != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bd:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if e8 == 0 {
		ew = 0
		ex = 58
		ey = R
		goto t
	}
	oD = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < oD {
		c2 = e8
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(e8))) = oD + 1
	Jp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c2 = Jp
ge:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c2
	oE = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < oE {
		goto aa
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = oF
	if oF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
	goto aa
f9:
	aN = 1
	oK = 59
	Jw = m.G1
	Jx = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[43])))
	oL = m.Env.PyObject_HasAttrWithError(m, g8, Jx)
	a = m.M
	if oL == -1 {
		cb = oK
		cc = aN
		goto p
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oM = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < oM {
		goto be
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = oN
	if oN != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
be:
	Jy = m.G12
	Jz = m.G11
	if oL != 0 {
		goto gf
	}
	c4 = Jy
gg:
	oO = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < oO {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = oO + 1
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c4
	oP = m.G1
	JA = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[2])))
	JB = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[44])))
	JC = m.Env.PyDict_SetItem(m, JA, JB, c4)
	a = m.M
	if JC < 0 {
		O = oK
		P = aN
		goto k
	}
	ha = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oQ = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < oQ {
		goto bf
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = oR
	if oR != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
bf:
	oS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oS
	JD = m.G1
	JE = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[32])))
	bj = Fn3481(m, JE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bj
	c5 = 60
	if bj == oS {
		h = c5
		i = aN
		goto b
	}
	JF = m.G11
	if bj == JF {
		goto bg
	}
	JG = m.G12
	if bj == JG {
		goto bg
	}
	JH = m.G5
	if bj != JH {
		goto gi
	}
bg:
	JI = m.G11
	oU = base.B2i32(bj == JI)
gj:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e9 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if oU == 0 {
		goto gk
	}
	if 1073741823 < e9 {
		goto bh
	}
	oV = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = oV
	if oV != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bh:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fa
	JJ = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(JJ)+uint32(_consts[32])))
	hb = Fn3481(m, JK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hb
	if hb == fa {
		u = fa
		v = c5
		w = aN
		goto f
	}
	JL = m.G1
	JM = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[45])))
	oW = m.Env.PyObject_HasAttrWithError(m, hb, JM)
	a = m.M
	if oW == -1 {
		G = fa
		H = c5
		I = aN
		goto j
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	oX = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < oX {
		goto bi
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = oY
	if oY != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
bi:
	JN = m.G12
	JO = m.G11
	if oW != 0 {
		goto gl
	}
	fb = JN
gm:
	oZ = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < oZ {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = oZ + 1
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fb
ab:
	o2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o2
	o3 = m.G1
	JQ = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[2])))
	JR = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[46])))
	JS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	JT = m.Env.PyDict_SetItem(m, JQ, JR, JS)
	a = m.M
	if JT < o2 {
		O = c5
		P = aN
		goto k
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o4 = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < o4 {
		goto bj
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = o5
	if o5 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
bj:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = he
	hf = m.G1
	JU = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[2])))
	JV = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[47])))
	JW = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[48])))
	JX = m.Env.PyDict_SetItem(m, JU, JV, JW)
	a = m.M
	if he <= JX {
		goto gp
	}
	k = he
	l = 63
	n = aN
	goto c
gf:
	c4 = Jz
	goto gg
gi:
	oT = m.Env.PyObject_IsTrue(m, bj)
	a = m.M
	if oT < 0 {
		h = c5
		i = aN
		goto b
	}
	oU = oT
	goto gj
gk:
	if 1073741823 < e9 {
		c7 = c6
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = e9 + 1
	JP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c7 = JP
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c7
	o0 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < o0 {
		goto ab
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = o1
	if o1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	goto ab
gl:
	fb = JO
	goto gm
gp:
	x = m.G1
	JY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = JY
	JZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = JZ
	J0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J0
	J1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J1
	abr = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = abr
	J2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J2
	J3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J3
	J4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J4
	J5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J5
	J6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J6
	J7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J7
	J8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J8
	J9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J9
	Ka = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Ka
	Kb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Kb
	Kc = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Kc
	Kd = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Kd
	Ke = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Ke
	Kf = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Kf
	Kg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Kg
	Kh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Kh
	Ki = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Ki
	Kj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Kj
	hg = Fn3484(m, b+64, 24)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hg
	if hg == 0 {
		cF = 65
		goto r
	}
	o6 = 0
	o7 = m.G1
	Kk = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[2])))
	Kl = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[72])))
	Km = m.Env.PyDict_SetItem(m, Kk, Kl, hg)
	a = m.M
	if !(o6 <= Km) {
		k = o6
		l = 65
		n = 1
		goto c
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o8 = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < o8 {
		goto bk
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = o9
	if o9 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
bk:
	pa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pa
	Kn = m.G54
	Ko = *(*int32)(unsafe.Add(a, uint32(Kn)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ko
	pb = 1
	ch = m.Env.PyTuple_FromArray(m, b+64, pb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ch
	if ch == 0 {
		o = pa
		p = 0
		q = 75
		r = pb
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ch
	pc = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < pc {
		pd = ch
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = pc + 1
	Kp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pd = Kp
gr:
	fc = 1
	fd = 75
	S = Fn3485(m, pd)
	a = m.M
	if S == 0 {
		cb = fd
		cc = fc
		goto p
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pe = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < pe {
		goto bl
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = pf
	if pf != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
bl:
	pg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pg
	hj = Fn3486(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hj
	if hj == pg {
		G = S
		H = fd
		I = fc
		goto j
	}
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[57])))
	Kq = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[73])))
	pj = 0
	bk = Fn3487(m, hj, S, pi, pi, Kq, pj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bk
	if bk == pj {
		G = S
		H = fd
		I = fc
		goto j
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if S == hk {
		fe = hk
		goto gs
	}
	Kr = m.G1
	Ks = m.Env.PyDict_SetItemString(m, bk, Kr+71720, hk)
	a = m.M
	if Ks < 0 {
		G = S
		H = fd
		I = fc
		goto j
	}
	Kt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fe = Kt
gs:
	pk = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < pk {
		goto bm
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = pl
	if pl != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
bm:
	pm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pm
	Ku = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Kw = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[57])))
	hl = Fn3488(m, Kv, Kw, S, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hl
	if hl == 0 {
		o = pm
		p = S
		q = 75
		r = 1
		goto d
	}
	Kx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hl)
	a = m.M
	pn = 0
	po = 1
	pp = m.G1
	Ky = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[2])))
	Kz = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[57])))
	KA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	KB = m.Env.PyDict_SetItem(m, Ky, Kz, KA)
	a = m.M
	if !(pn <= KB) {
		c = pn
		d = 0
		e = S
		f = 75
		g = po
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pq = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < pq {
		goto bn
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = pr
	if pr != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ps = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ps {
		goto bo
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = pt
	if pt != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	hn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pu = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < pu {
		goto bp
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = pv
	if pv != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
bp:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c8
	pw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < pw {
		goto bq
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = px
	if px != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bq:
	ff = 78
	KC = m.G1
	KD = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[57])))
	ci = Fn3481(m, KD)
	a = m.M
	if ci == 0 {
		k = c8
		l = ff
		n = po
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ci
	fg = 1
	py = m.Env.PyTuple_FromArray(m, b+64, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = py
	if py == 0 {
		c = c8
		d = 0
		e = ci
		f = ff
		g = fg
		goto a
	}
	pz = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < pz {
		goto br
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = pA
	if pA != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
br:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pB = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < pB {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = pB + 1
gt:
	ao = Fn3485(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	if ao == 0 {
		c = c8
		d = 0
		e = bl
		f = ff
		g = fg
		goto a
	}
	pC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < pC {
		goto bs
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = pD
	if pD != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bs:
	ho = 0
	ap = Fn3486(m, ao)
	a = m.M
	if ap == ho {
		c = c8
		d = ho
		e = ho
		f = ff
		g = fg
		goto a
	}
	hp = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[71])))
	KE = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[73])))
	KF = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[74])))
	hq = Fn3487(m, ap, ao, pE, pE, KE, KF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hq
	if hq == 0 {
		o = 0
		p = ap
		q = 78
		r = 1
		goto d
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ao == hr {
		fh = hr
		goto bt
	}
	pF = 0
	KG = m.G1
	KH = m.Env.PyDict_SetItemString(m, hq, KG+71720, hr)
	a = m.M
	if pF <= KH {
		goto gu
	}
	c = pF
	d = 0
	e = ap
	f = 78
	g = 1
	goto a
bt:
	pG = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < pG {
		goto bu
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = pH
	if pH != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
bu:
	pI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pI
	KJ = m.G1
	KK = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[71])))
	KL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hs = Fn3488(m, ap, KK, ao, KL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hs
	if hs == pI {
		goto a9
	}
	KM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hs)
	a = m.M
	pJ = m.G1
	KN = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[2])))
	KO = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[71])))
	KP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	KQ = m.Env.PyDict_SetItem(m, KN, KO, KP)
	a = m.M
	if KQ < 0 {
		goto a9
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pK = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < pK {
		goto bv
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = pL
	if pL != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pM = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < pM {
		goto bw
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = pN
	if pN != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	pO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < pO {
		goto bx
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = pP
	if pP != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bx:
	pQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < pQ {
		goto by
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = pR
	if pR != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
by:
	KR = m.G54
	KS = *(*int32)(unsafe.Add(a, uint32(KR)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = KS
	pS = 1
	K = m.Env.PyTuple_FromArray(m, b+64, pS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	if K != 0 {
		goto gv
	}
	k = 0
	l = 81
	n = pS
	goto c
gu:
	KI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fh = KI
	goto bt
gv:
	pT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < pT {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = pT + 1
gw:
	pU = Fn3485(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pU
	if pU == 0 {
		DF = K
		DG = 81
		goto ba
	}
	pV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < pV {
		goto bz
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = pW
	if pW != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bz:
	fi = 1
	fj = 81
	fk = 0
	KT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aq = Fn3486(m, KT)
	a = m.M
	if aq == fk {
		fN = fk
		fO = fj
		fP = fi
		goto B
	}
	hv = m.G1
	KU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pX = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[58])))
	KV = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[73])))
	KW = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[75])))
	hw = Fn3487(m, aq, KU, pX, pX, KV, KW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hw
	if hw == 0 {
		c = 0
		d = fk
		e = aq
		f = fj
		g = fi
		goto a
	}
	KX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if KX == K {
		goto gx
	}
	KY = m.G1
	KZ = m.Env.PyDict_SetItemString(m, hw, KY+71720, K)
	a = m.M
	if KZ < 0 {
		goto bb
	}
gx:
	pY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < pY {
		goto bA
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = pZ
	if pZ != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bA:
	K0 = m.G1
	K1 = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[58])))
	K2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bm = Fn3488(m, aq, K1, K2, K3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bm
	if bm == 0 {
		c = 0
		d = fk
		e = aq
		f = fj
		g = fi
		goto a
	}
	K4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	p0 = m.G1
	K5 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[2])))
	K6 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[58])))
	K7 = m.Env.PyDict_SetItem(m, K5, K6, bm)
	a = m.M
	if K7 < 0 {
		goto bb
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < p1 {
		goto bB
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = p2
	if p2 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	hx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	p3 = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < p3 {
		goto bC
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = p4
	if p4 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	p5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < p5 {
		goto bD
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = p6
	if p6 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bD:
	hy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p7 = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < p7 {
		goto bE
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = p8
	if p8 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
bE:
	p9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p9
	K8 = m.G54
	K9 = *(*int32)(unsafe.Add(a, uint32(K8)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K9
	qa = 1
	ar = m.Env.PyTuple_FromArray(m, b+64, qa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	if ar == 0 {
		o = p9
		p = 0
		q = 86
		r = qa
		goto d
	}
	qb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < qb {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = qb + 1
gy:
	qc = Fn3485(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qc
	fl = 1
	fm = 86
	if qc == 0 {
		u = ar
		v = fm
		w = fl
		goto f
	}
	qd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < qd {
		goto bF
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = qe
	if qe != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bF:
	hz = 0
	La = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ad = Fn3486(m, La)
	a = m.M
	if ad == hz {
		fN = hz
		fO = fm
		fP = fl
		goto B
	}
	hA = m.G1
	Lb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qf = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[76])))
	Lc = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[73])))
	Ld = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[77])))
	bn = Fn3487(m, ad, Lb, qf, qf, Lc, Ld)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bn
	if bn == 0 {
		c = 0
		d = hz
		e = ad
		f = fm
		g = fl
		goto a
	}
	Le = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Le == hB {
		fn = hB
		goto gz
	}
	Lf = m.G1
	Lg = m.Env.PyDict_SetItemString(m, bn, Lf+71720, hB)
	a = m.M
	if Lg < 0 {
		G = ad
		H = fm
		I = fl
		goto j
	}
	Lh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fn = Lh
gz:
	qg = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < qg {
		goto bG
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = qh
	if qh != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
bG:
	qi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qi
	Li = m.G1
	Lj = *(*int32)(unsafe.Add(a, uint32(Li)+uint32(_consts[76])))
	Lk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hC = Fn3488(m, ad, Lj, Lk, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hC
	if hC == 0 {
		o = qi
		p = ad
		q = 86
		r = 1
		goto d
	}
	Ll = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hC)
	a = m.M
	qj = 0
	qk = m.G1
	Lm = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[2])))
	Ln = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[76])))
	Lo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Lp = m.Env.PyDict_SetItem(m, Lm, Ln, Lo)
	a = m.M
	if !(qj <= Lp) {
		c = qj
		d = 0
		e = ad
		f = 86
		g = 1
		goto a
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ql = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < ql {
		goto bH
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = qm
	if qm != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	qn = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < qn {
		goto bI
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = qo
	if qo != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	qp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < qp {
		goto bJ
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = qq
	if qq != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bJ:
	hE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qr = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < qr {
		goto bK
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = qs
	if qs != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
bK:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c9
	Lq = m.G15
	Lr = *(*int32)(unsafe.Add(a, uint32(Lq)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Lr
	fo = 1
	as = m.Env.PyTuple_FromArray(m, b+64, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as
	hF = 89
	if as == c9 {
		k = c9
		l = hF
		n = fo
		goto c
	}
	qt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < qt {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = qt + 1
gA:
	at = Fn3485(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	if at == 0 {
		c = c9
		d = 0
		e = as
		f = hF
		g = fo
		goto a
	}
	qu = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < qu {
		goto bL
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = qv
	if qv != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bL:
	hG = 0
	au = Fn3486(m, at)
	a = m.M
	if au == hG {
		c = c9
		d = hG
		e = hG
		f = hF
		g = fo
		goto a
	}
	hH = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[78])))
	Ls = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[73])))
	Lt = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[79])))
	hI = Fn3487(m, au, at, qw, qw, Ls, Lt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hI
	if hI == 0 {
		o = 0
		p = au
		q = 89
		r = 1
		goto d
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if at == hJ {
		fp = hJ
		goto bM
	}
	qx = 0
	Lu = m.G1
	Lv = m.Env.PyDict_SetItemString(m, hI, Lu+71720, hJ)
	a = m.M
	if qx <= Lv {
		goto gB
	}
	c = qx
	d = 0
	e = au
	f = 89
	g = 1
	goto a
bM:
	qy = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < qy {
		goto bN
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = qz
	if qz != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
bN:
	qA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qA
	Lx = m.G1
	Ly = *(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[78])))
	Lz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hK = Fn3488(m, au, Ly, at, Lz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hK
	if hK == qA {
		goto bO
	}
	LA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hK)
	a = m.M
	qB = m.G1
	LB = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[2])))
	LC = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[78])))
	LD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	LE = m.Env.PyDict_SetItem(m, LB, LC, LD)
	a = m.M
	if LE < 0 {
		goto bO
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qC = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < qC {
		goto bP
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = qD
	if qD != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qE = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < qE {
		goto bQ
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = qF
	if qF != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	qG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < qG {
		goto bR
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = qH
	if qH != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bR:
	qI = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < qI {
		goto bS
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = qJ
	if qJ != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bS:
	LF = m.G15
	LG = *(*int32)(unsafe.Add(a, uint32(LF)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = LG
	qK = 1
	L = m.Env.PyTuple_FromArray(m, b+64, qK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	if L != 0 {
		goto gC
	}
	k = 0
	l = 93
	n = qK
	goto c
gB:
	Lw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fp = Lw
	goto bM
bO:
	DB = 0
	c = DB
	d = DB
	e = au
	f = 89
	g = 1
	goto a
gC:
	qL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < qL {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = qL + 1
gD:
	qM = Fn3485(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qM
	if qM == 0 {
		DF = L
		DG = 93
		goto ba
	}
	qN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < qN {
		goto bT
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = qO
	if qO != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bT:
	hN = 1
	hO = 93
	hP = 0
	LH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aO = Fn3486(m, LH)
	a = m.M
	if aO == hP {
		B = hP
		C = hO
		D = hN
		goto h
	}
	hQ = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qP = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[80])))
	LJ = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[73])))
	LK = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[81])))
	hR = Fn3487(m, aO, LI, qP, qP, LJ, LK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hR
	if hR == 0 {
		goto bU
	}
	LL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if LL == L {
		goto gE
	}
	LM = m.G1
	LN = m.Env.PyDict_SetItemString(m, hR, LM+71720, L)
	a = m.M
	if LN < 0 {
		goto bV
	}
gE:
	qQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < qQ {
		goto bW
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = qR
	if qR != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bW:
	LO = m.G1
	LP = *(*int32)(unsafe.Add(a, uint32(LO)+uint32(_consts[80])))
	LQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	LR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bo = Fn3488(m, aO, LP, LQ, LR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bo
	if bo == 0 {
		goto bU
	}
	LS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	qS = m.G1
	LT = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[2])))
	LU = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[80])))
	LV = m.Env.PyDict_SetItem(m, LT, LU, bo)
	a = m.M
	if LV < 0 {
		goto bV
	}
	qT = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < qT {
		goto bX
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = qU
	if qU != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qV = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < qV {
		goto bY
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = qW
	if qW != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	qX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < qX {
		goto bZ
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = qY
	if qY != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bZ:
	hT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qZ = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < qZ {
		goto b0
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = q0
	if q0 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
b0:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hU
	da = m.G1
	LW = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[82])))
	LX = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[73])))
	LY = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[2])))
	LZ = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[83])))
	hV = Fn3489(m, da+644432, LW, hU, LX, LY, LZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hV
	if hV != 0 {
		goto gF
	}
	s = hU
	t = 98
	goto e
bU:
	c = 0
	d = hP
	e = aO
	f = hO
	g = hN
	goto a
bV:
	DA = 0
	c = DA
	d = DA
	e = aO
	f = hO
	g = hN
	goto a
gF:
	L0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hV)
	a = m.M
	q1 = 0
	q2 = m.G1
	L3 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[2])))
	L4 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[82])))
	L6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ma = m.Env.PyDict_SetItem(m, L3, L4, L6)
	a = m.M
	if !(q1 <= Ma) {
		k = q1
		l = 98
		n = 1
		goto c
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q3 = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < q3 {
		goto b1
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = q4
	if q4 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
b1:
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hX
	db = m.G1
	Mb = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[84])))
	Mc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[73])))
	Md = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[2])))
	Me = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[85])))
	hY = Fn3489(m, db+644448, Mb, hX, Mc, Md, Me)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hY
	if hY == 0 {
		s = hX
		t = 118
		goto e
	}
	Mf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hY)
	a = m.M
	q5 = 0
	q6 = m.G1
	Mg = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[2])))
	Mh = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[84])))
	Mi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Mj = m.Env.PyDict_SetItem(m, Mg, Mh, Mi)
	a = m.M
	if !(q5 <= Mj) {
		k = q5
		l = 118
		n = 1
		goto c
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q7 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < q7 {
		goto b2
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = q8
	if q8 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
b2:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h0
	dc = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[86])))
	Ml = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[73])))
	Mm = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[2])))
	Mn = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[87])))
	h1 = Fn3489(m, dc+644464, Mk, h0, Ml, Mm, Mn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h1
	if h1 == 0 {
		s = h0
		t = 137
		goto e
	}
	Mo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h1)
	a = m.M
	q9 = 0
	ra = m.G1
	Mp = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[2])))
	Mq = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[86])))
	Mr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ms = m.Env.PyDict_SetItem(m, Mp, Mq, Mr)
	a = m.M
	if !(q9 <= Ms) {
		k = q9
		l = 137
		n = 1
		goto c
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rb = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < rb {
		goto b3
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = rc
	if rc != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
b3:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h3
	dd = m.G1
	Mt = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[88])))
	Mu = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[73])))
	Mv = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[2])))
	Mw = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[89])))
	h4 = Fn3489(m, dd+644480, Mt, h3, Mu, Mv, Mw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h4
	if h4 == 0 {
		s = h3
		t = 178
		goto e
	}
	Mx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h4)
	a = m.M
	rd = 0
	re = m.G1
	My = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[2])))
	Mz = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[88])))
	MA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	MB = m.Env.PyDict_SetItem(m, My, Mz, MA)
	a = m.M
	if !(rd <= MB) {
		k = rd
		l = 178
		n = 1
		goto c
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rf = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < rf {
		goto b4
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = rg
	if rg != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
b4:
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h6
	de = m.G1
	MC = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[90])))
	MD = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[73])))
	ME = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[2])))
	MF = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[91])))
	h7 = Fn3489(m, de+644496, MC, h6, MD, ME, MF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h7
	if h7 == 0 {
		s = h6
		t = 229
		goto e
	}
	MG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h7)
	a = m.M
	MH = m.G1
	fq = 0
	MI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	MJ = *(*int32)(unsafe.Add(a, uint32(MH)+uint32(_consts[92])))
	rh = m.Env.PyObject_CallObject(m, MJ, fq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MI)+56)) = rh
	h8 = 1
	h9 = 229
	if rh == fq {
		B = fq
		C = h9
		D = h8
		goto h
	}
	MK = m.G1
	ML = *(*int32)(unsafe.Add(a, uint32(MK)+uint32(_consts[37])))
	ri = Fn3481(m, ML)
	a = m.M
	if ri == 0 {
		B = fq
		C = h9
		D = h8
		goto h
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b)+56))
	MM = *(*int32)(unsafe.Add(a, uint32(ia)+56))
	*(*int32)(unsafe.Add(a, uint32(MM)+8)) = ri
	MN = m.G2
	*(*int32)(unsafe.Add(a, uint32(ia)+72)) = MN + 1797
	fr = 0
	rj = m.G1
	MO = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[2])))
	MP = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[90])))
	MQ = m.Env.PyDict_SetItem(m, MO, MP, ia)
	a = m.M
	if MQ < fr {
		c = fr
		d = fr
		e = fr
		f = h9
		g = h8
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rk = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < rk {
		goto b5
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = rl
	if rl != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
b5:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ic
	df = m.G1
	MR = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[49])))
	MS = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[73])))
	MT = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[2])))
	MU = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[93])))
	id = Fn3489(m, df+644512, MR, ic, MS, MT, MU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = id
	if id == 0 {
		s = ic
		t = 249
		goto e
	}
	MV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, id)
	a = m.M
	MW = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ie = *(*int32)(unsafe.Add(a, uint32(MW)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(rm)+64)) = ie
	rn = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < rn {
		ro = rm
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(ie))) = rn + 1
	MX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ro = MX
gG:
	rp = 0
	rq = m.G1
	MY = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[2])))
	MZ = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[49])))
	M0 = m.Env.PyDict_SetItem(m, MY, MZ, ro)
	a = m.M
	if !(rp <= M0) {
		k = rp
		l = 249
		n = 1
		goto c
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rr = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < rr {
		goto b6
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = rs
	if rs != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
b6:
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ih
	dg = m.G1
	M1 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[95])))
	M2 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[73])))
	M3 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[2])))
	M4 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[96])))
	ii = Fn3489(m, dg+644528, M1, ih, M2, M3, M4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ii
	if ii == 0 {
		s = ih
		t = 259
		goto e
	}
	M5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ii)
	a = m.M
	rt = 0
	ru = m.G1
	M6 = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[2])))
	M7 = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[95])))
	M8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	M9 = m.Env.PyDict_SetItem(m, M6, M7, M8)
	a = m.M
	if !(rt <= M9) {
		k = rt
		l = 259
		n = 1
		goto c
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rv = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < rv {
		goto b7
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = rw
	if rw != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
b7:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ik
	dh = m.G1
	Na = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[97])))
	Nb = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[73])))
	Nc = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[2])))
	Nd = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[98])))
	il = Fn3489(m, dh+644544, Na, ik, Nb, Nc, Nd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = il
	if il == 0 {
		s = ik
		t = 277
		goto e
	}
	Ne = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, il)
	a = m.M
	rx = 0
	ry = m.G1
	Nf = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[2])))
	Ng = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[97])))
	Nh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ni = m.Env.PyDict_SetItem(m, Nf, Ng, Nh)
	a = m.M
	if !(rx <= Ni) {
		k = rx
		l = 277
		n = 1
		goto c
	}
	im = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rz = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < rz {
		goto b8
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = rA
	if rA != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
b8:
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = in
	di = m.G1
	Nj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[99])))
	Nk = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[73])))
	Nl = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[2])))
	Nm = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[100])))
	io = Fn3489(m, di+644560, Nj, in, Nk, Nl, Nm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = io
	if io == 0 {
		s = in
		t = 280
		goto e
	}
	Nn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, io)
	a = m.M
	rB = 0
	rC = m.G1
	No = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[2])))
	Np = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[99])))
	Nq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Nr = m.Env.PyDict_SetItem(m, No, Np, Nq)
	a = m.M
	if !(rB <= Nr) {
		k = rB
		l = 280
		n = 1
		goto c
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rD = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < rD {
		goto b9
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = rE
	if rE != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
b9:
	rF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rF
	iq = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iq
	if iq == 0 {
		s = rF
		t = 283
		goto e
	}
	dj = 1
	ir = 283
	Ns = m.G1
	Nt = *(*int32)(unsafe.Add(a, uint32(Ns)+uint32(_consts[101])))
	Nu = m.G11
	Nv = m.Env.PyDict_SetItem(m, iq, Nt, Nu)
	a = m.M
	if Nv < 0 {
		h = ir
		i = dj
		goto b
	}
	dk = m.G1
	Nw = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[50])))
	rG = 0
	Nx = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[73])))
	Ny = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[2])))
	Nz = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[102])))
	aP = Fn3489(m, dk+644576, Nw, rG, Nx, Ny, Nz)
	a = m.M
	if aP == rG {
		h = ir
		i = dj
		goto b
	}
	NA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aP)+68)) = is
	rH = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < rH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(is))) = rH + 1
	it = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rI = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < rI {
		goto ac
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = rJ
	if rJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
ac:
	rK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rK
	rL = m.G1
	NB = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[2])))
	NC = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[50])))
	ND = m.Env.PyDict_SetItem(m, NB, NC, aP)
	a = m.M
	if !(rK <= ND) {
		rM = 0
		c = rM
		d = rM
		e = aP
		f = ir
		g = dj
		goto a
	}
	rN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < rN {
		goto ca
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = rO
	if rO != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ca:
	rP = 355
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		cb = rP
		cc = dj
		goto p
	}
	NE = m.G1
	NF = *(*int32)(unsafe.Add(a, uint32(NE)+uint32(_consts[101])))
	NG = m.G11
	NH = m.Env.PyDict_SetItem(m, av, NF, NG)
	a = m.M
	if NH < 0 {
		G = av
		H = rP
		I = dj
		goto j
	}
	rQ = 0
	dl = m.G1
	NI = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[51])))
	NJ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[73])))
	NK = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[2])))
	NL = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[103])))
	iu = Fn3489(m, dl+644592, NI, rQ, NJ, NK, NL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iu
	if iu == 0 {
		o = rQ
		p = av
		q = 355
		r = 1
		goto d
	}
	NM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iu)
	a = m.M
	NN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(NN)+68)) = av
	dm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dm {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dm + 1
	if dm == 1073741823 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dm
	if dm != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ad:
	rR = 0
	rS = m.G1
	NO = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[2])))
	NP = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[51])))
	NQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	NR = m.Env.PyDict_SetItem(m, NO, NP, NQ)
	a = m.M
	if !(rR <= NR) {
		k = rR
		l = 355
		n = 1
		goto c
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rT = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < rT {
		goto cb
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = rU
	if rU != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
cb:
	rV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rV
	NS = m.G1
	NT = *(*int32)(unsafe.Add(a, uint32(NS)+uint32(_consts[14])))
	iw = Fn3481(m, NT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iw
	if iw == 0 {
		s = rV
		t = 381
		goto e
	}
	dn = 1
	NU = m.G1
	NV = *(*int32)(unsafe.Add(a, uint32(NU)+uint32(_consts[104])))
	rW = m.Env.PyObject_HasAttrWithError(m, iw, NV)
	a = m.M
	if rW == -1 {
		k = 0
		l = 381
		n = dn
		goto c
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rX = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < rX {
		goto cc
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = rY
	if rY != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
cc:
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iy
	if rW == iy {
		goto gH
	}
	iz = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iz
	if iz != 0 {
		goto gI
	}
	s = iy
	t = 382
	goto e
l:
	Dz = 0
	y = Dz
	z = Dz
	A = V
	goto g
u:
	se = 409
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		cb = se
		cc = dn
		goto p
	}
	Og = m.G1
	Oh = *(*int32)(unsafe.Add(a, uint32(Og)+uint32(_consts[101])))
	Oi = m.G11
	Oj = m.Env.PyDict_SetItem(m, aw, Oh, Oi)
	a = m.M
	if Oj < 0 {
		G = aw
		H = se
		I = dn
		goto j
	}
	sf = 0
	dq = m.G1
	Ok = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[52])))
	Ol = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[73])))
	Om = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[2])))
	On = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[105])))
	iD = Fn3489(m, dq+644640, Ok, sf, Ol, Om, On)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iD
	if iD != 0 {
		goto gJ
	}
	o = sf
	p = aw
	q = 409
	r = 1
	goto d
cd:
	m.Env.X_Py_Dealloc(m, sd)
	a = m.M
	goto u
gH:
	r7 = 406
	dp = m.G1
	N8 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[106])))
	r8 = 0
	N9 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[73])))
	Oa = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[2])))
	Ob = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[107])))
	bp = Fn3489(m, dp+644624, N8, r8, N9, Oa, Ob)
	a = m.M
	if bp == r8 {
		h = r7
		i = dn
		goto b
	}
	Oc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	r9 = m.G1
	Od = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[2])))
	Oe = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[106])))
	Of = m.Env.PyDict_SetItem(m, Od, Oe, bp)
	a = m.M
	if 0 <= Of {
		goto gK
	}
	sa = 0
	c = sa
	d = sa
	e = bp
	f = r7
	g = dn
	goto a
gI:
	iA = 382
	NW = m.G1
	NX = *(*int32)(unsafe.Add(a, uint32(NW)+uint32(_consts[101])))
	NY = m.G11
	NZ = m.Env.PyDict_SetItem(m, iz, NX, NY)
	a = m.M
	if NZ < 0 {
		V = iA
		goto l
	}
	do = m.G1
	N0 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[106])))
	rZ = 0
	N1 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[73])))
	N2 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[2])))
	N3 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[108])))
	aQ = Fn3489(m, do+644608, N0, rZ, N1, N2, N3)
	a = m.M
	if aQ == rZ {
		V = iA
		goto l
	}
	N4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aQ)+68)) = iB
	r0 = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < r0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(iB))) = r0 + 1
	iC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r1 = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < r1 {
		goto ae
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = r2
	if r2 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
ae:
	r3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r3
	r4 = m.G1
	N5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[2])))
	N6 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[106])))
	N7 = m.Env.PyDict_SetItem(m, N5, N6, aQ)
	a = m.M
	if !(r3 <= N7) {
		y = 0
		z = aQ
		A = iA
		goto g
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < r5 {
		goto u
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = r6
	if r6 == 0 {
		sd = aQ
		goto cd
	}
	goto u
gK:
	sb = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < sb {
		goto u
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = sc
	if sc != 0 {
		goto u
	}
	sd = bp
	goto cd
gJ:
	Oo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iD)
	a = m.M
	Op = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(Op)+68)) = aw
	dr = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dr {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dr + 1
	if dr == 1073741823 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dr
	if dr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
af:
	sg = 0
	sh = m.G1
	Oq = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[2])))
	Or = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[52])))
	Os = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ot = m.Env.PyDict_SetItem(m, Oq, Or, Os)
	a = m.M
	if !(sg <= Ot) {
		k = sg
		l = 409
		n = 1
		goto c
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	si = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < si {
		goto ce
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = sj
	if sj != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
ce:
	sk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sk
	iF = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iF
	if iF == 0 {
		s = sk
		t = 475
		goto e
	}
	ds = 1
	iG = 475
	Ou = m.G1
	Ov = *(*int32)(unsafe.Add(a, uint32(Ou)+uint32(_consts[101])))
	Ow = m.G11
	Ox = m.Env.PyDict_SetItem(m, iF, Ov, Ow)
	a = m.M
	if Ox < 0 {
		h = iG
		i = ds
		goto b
	}
	dt = m.G1
	Oy = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[53])))
	sl = 0
	Oz = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[73])))
	OA = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[2])))
	OB = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[109])))
	aR = Fn3489(m, dt+644656, Oy, sl, Oz, OA, OB)
	a = m.M
	if aR == sl {
		h = iG
		i = ds
		goto b
	}
	OC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aR)+68)) = iH
	sm = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < sm {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(iH))) = sm + 1
	iI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sn = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < sn {
		goto ag
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = so
	if so != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
ag:
	sp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sp
	sq = m.G1
	OD = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[2])))
	OE = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[53])))
	OF = m.Env.PyDict_SetItem(m, OD, OE, aR)
	a = m.M
	if !(sp <= OF) {
		sr = 0
		c = sr
		d = sr
		e = aR
		f = iG
		g = ds
		goto a
	}
	ss = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ss {
		goto cf
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = st
	if st != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cf:
	su = 493
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		cb = su
		cc = ds
		goto p
	}
	OG = m.G1
	OH = *(*int32)(unsafe.Add(a, uint32(OG)+uint32(_consts[101])))
	OI = m.G11
	OJ = m.Env.PyDict_SetItem(m, ax, OH, OI)
	a = m.M
	if OJ < 0 {
		G = ax
		H = su
		I = ds
		goto j
	}
	sv = 0
	du = m.G1
	OK = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[110])))
	OL = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[73])))
	OM = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[2])))
	ON = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[111])))
	iJ = Fn3489(m, du+644672, OK, sv, OL, OM, ON)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iJ
	if iJ == 0 {
		o = sv
		p = ax
		q = 493
		r = 1
		goto d
	}
	OO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iJ)
	a = m.M
	OP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(OP)+68)) = ax
	dv = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dv {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dv + 1
	if dv == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dv
	if dv != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ah:
	sw = 0
	sx = m.G1
	OQ = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[2])))
	OR = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[110])))
	OS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	OT = m.Env.PyDict_SetItem(m, OQ, OR, OS)
	a = m.M
	if !(sw <= OT) {
		k = sw
		l = 493
		n = 1
		goto c
	}
	iK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sy = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < sy {
		goto cg
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = sz
	if sz != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
cg:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iL
	dw = m.G1
	OU = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[67])))
	OV = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[73])))
	OW = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[2])))
	OX = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[112])))
	iM = Fn3489(m, dw+644688, OU, iL, OV, OW, OX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iM
	if iM == 0 {
		s = iL
		t = 533
		goto e
	}
	OY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iM)
	a = m.M
	sA = 0
	sB = m.G1
	OZ = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[2])))
	O0 = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[67])))
	O1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	O2 = m.Env.PyDict_SetItem(m, OZ, O0, O1)
	a = m.M
	if !(sA <= O2) {
		k = sA
		l = 533
		n = 1
		goto c
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sC = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < sC {
		goto ch
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = sD
	if sD != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
ch:
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iO
	dx = m.G1
	O3 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[113])))
	O4 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[73])))
	O5 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[2])))
	O6 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[114])))
	iP = Fn3489(m, dx+644704, O3, iO, O4, O5, O6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iP
	if iP == 0 {
		s = iO
		t = 545
		goto e
	}
	O7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iP)
	a = m.M
	O8 = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iQ = *(*int32)(unsafe.Add(a, uint32(O8)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(sE)+64)) = iQ
	sF = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < sF {
		sG = sE
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(iQ))) = sF + 1
	O9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sG = O9
gL:
	sH = 0
	sI = m.G1
	Pa = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[2])))
	Pb = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[113])))
	Pc = m.Env.PyDict_SetItem(m, Pa, Pb, sG)
	a = m.M
	if !(sH <= Pc) {
		k = sH
		l = 545
		n = 1
		goto c
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sJ = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < sJ {
		goto ci
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = sK
	if sK != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
ci:
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iS
	dy = m.G1
	Pd = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[54])))
	Pe = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[73])))
	Pf = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[2])))
	Pg = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[116])))
	iT = Fn3489(m, dy+644720, Pd, iS, Pe, Pf, Pg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iT
	if iT == 0 {
		s = iS
		t = 611
		goto e
	}
	Ph = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iT)
	a = m.M
	Pi = m.G1
	fs = 0
	Pj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Pk = *(*int32)(unsafe.Add(a, uint32(Pi)+uint32(_consts[92])))
	sL = m.Env.PyObject_CallObject(m, Pk, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Pj)+56)) = sL
	iU = 1
	iV = 611
	if sL == fs {
		B = fs
		C = iV
		D = iU
		goto h
	}
	Pl = m.G1
	Pm = *(*int32)(unsafe.Add(a, uint32(Pl)+uint32(_consts[110])))
	sM = Fn3481(m, Pm)
	a = m.M
	if sM == 0 {
		B = fs
		C = iV
		D = iU
		goto h
	}
	iW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Pn = *(*int32)(unsafe.Add(a, uint32(iW)+56))
	*(*int32)(unsafe.Add(a, uint32(Pn)+8)) = sM
	Po = m.G2
	*(*int32)(unsafe.Add(a, uint32(iW)+72)) = Po + 1798
	ft = 0
	sN = m.G1
	Pp = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[2])))
	Pq = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[54])))
	Pr = m.Env.PyDict_SetItem(m, Pp, Pq, iW)
	a = m.M
	if Pr < ft {
		c = ft
		d = ft
		e = ft
		f = iV
		g = iU
		goto a
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sO = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < sO {
		goto cj
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = sP
	if sP != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
cj:
	sQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sQ
	Ps = m.G1
	Pt = *(*int32)(unsafe.Add(a, uint32(Ps)+uint32(_consts[14])))
	dz = Fn3481(m, Pt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dz
	if dz == 0 {
		s = sQ
		t = 659
		goto e
	}
	Pu = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(Pu)+uint32(_consts[117])))
	Pv = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	sS = *(*int32)(unsafe.Add(a, uint32(Pv)+72))
	if sS == 0 {
		goto gM
	}
	Pw = m.T0[sS].(func(*base.Module, int32, int32) int32)(m, dz, sR)
	a = m.M
	bq = Pw
gN:
	Z = 1
	sT = 659
	if bq == 0 {
		cb = sT
		cc = Z
		goto p
	}
	iY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sU = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < sU {
		goto ck
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = sV
	if sV != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Py = m.G1
	Pz = *(*int32)(unsafe.Add(a, uint32(Py)+uint32(_consts[118])))
	sW = m.Env.PyObject_HasAttrWithError(m, bq, Pz)
	a = m.M
	if sW != -1 {
		goto gO
	}
	sX = 0
	c = sX
	d = sX
	e = bq
	f = sT
	g = Z
	goto a
gM:
	Px = m.Env.PyObject_GetAttr(m, dz, sR)
	a = m.M
	bq = Px
	goto gN
gO:
	sY = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < sY {
		goto cl
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = sZ
	if sZ != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cl:
	iZ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[2])))
	s1 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[73])))
	s2 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[119])))
	if sW == 0 {
		goto gP
	}
	s3 = 660
	s4 = m.G1
	s5 = 0
	PA = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[120])))
	br = Fn3489(m, s4+644736, s2, s5, s1, s0, PA)
	a = m.M
	if br == s5 {
		h = s3
		i = Z
		goto b
	}
	PB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	s6 = m.G1
	PC = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[2])))
	PD = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[119])))
	PE = m.Env.PyDict_SetItem(m, PC, PD, br)
	a = m.M
	if PE < 0 {
		Dw = br
		Dx = s3
		goto cm
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < s7 {
		goto C
	}
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = s8
	if s8 == 0 {
		tf = br
		goto cn
	}
C:
	tg = 669
	dA = m.G1
	PK = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[121])))
	th = 0
	PL = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[73])))
	PM = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[2])))
	PN = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[122])))
	bt = Fn3489(m, dA+644768, PK, th, PL, PM, PN)
	a = m.M
	if bt == th {
		h = tg
		i = Z
		goto b
	}
	PO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	ti = m.G1
	PP = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[2])))
	PQ = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[121])))
	PR = m.Env.PyDict_SetItem(m, PP, PQ, bt)
	a = m.M
	if 0 <= PR {
		goto gQ
	}
	tj = 0
	c = tj
	d = tj
	e = bt
	f = tg
	g = Z
	goto a
cm:
	Dy = 0
	c = Dy
	d = Dy
	e = Dw
	f = Dx
	g = Z
	goto a
cn:
	m.Env.X_Py_Dealloc(m, tf)
	a = m.M
	goto C
gP:
	s9 = 665
	ta = m.G1
	tb = 0
	PF = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[123])))
	bs = Fn3489(m, ta+644752, s2, tb, s1, s0, PF)
	a = m.M
	if bs == tb {
		h = s9
		i = Z
		goto b
	}
	PG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	tc = m.G1
	PH = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[2])))
	PI = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[119])))
	PJ = m.Env.PyDict_SetItem(m, PH, PI, bs)
	a = m.M
	if PJ < 0 {
		Dw = bs
		Dx = s9
		goto cm
	}
	td = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < td {
		goto C
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = te
	if te != 0 {
		goto C
	}
	tf = bs
	goto cn
gQ:
	tk = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < tk {
		goto co
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = tl
	if tl != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
co:
	tm = 714
	dB = m.G1
	PS = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[124])))
	tn = 0
	PT = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[73])))
	PU = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[2])))
	PV = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[125])))
	bu = Fn3489(m, dB+644784, PS, tn, PT, PU, PV)
	a = m.M
	if bu == tn {
		h = tm
		i = Z
		goto b
	}
	PW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	to = m.G1
	PX = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[2])))
	PY = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[124])))
	PZ = m.Env.PyDict_SetItem(m, PX, PY, bu)
	a = m.M
	if !(0 <= PZ) {
		tp = 0
		c = tp
		d = tp
		e = bu
		f = tm
		g = Z
		goto a
	}
	tq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < tq {
		goto cp
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = tr
	if tr != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cp:
	ts = 733
	dC = m.G1
	P0 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[126])))
	tt = 0
	P1 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[73])))
	P2 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[2])))
	P3 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[127])))
	bv = Fn3489(m, dC+644800, P0, tt, P1, P2, P3)
	a = m.M
	if bv == tt {
		h = ts
		i = Z
		goto b
	}
	P4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	tu = m.G1
	P5 = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[2])))
	P6 = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[126])))
	P7 = m.Env.PyDict_SetItem(m, P5, P6, bv)
	a = m.M
	if !(0 <= P7) {
		tv = 0
		c = tv
		d = tv
		e = bv
		f = ts
		g = Z
		goto a
	}
	tw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < tw {
		goto cq
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = tx
	if tx != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cq:
	P8 = m.G1
	P9 = *(*int32)(unsafe.Add(a, uint32(P8)+uint32(_consts[14])))
	dD = Fn3481(m, P9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dD
	if dD == 0 {
		cF = 805
		goto r
	}
	Qa = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(Qa)+uint32(_consts[128])))
	Qb = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	tz = *(*int32)(unsafe.Add(a, uint32(Qb)+72))
	if tz == 0 {
		goto gR
	}
	Qc = m.T0[tz].(func(*base.Module, int32, int32) int32)(m, dD, ty)
	a = m.M
	i0 = Qc
gS:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i0
	if i0 == 0 {
		goto ai
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tA = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < tA {
		goto cr
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = tB
	if tB != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
cr:
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i2
	Qe = m.G1
	Qf = *(*int32)(unsafe.Add(a, uint32(Qe)+uint32(_consts[14])))
	dE = Fn3481(m, Qf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dE
	if dE == i2 {
		Dv = i2
		goto cs
	}
	Qg = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(Qg)+uint32(_consts[16])))
	Qh = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	tD = *(*int32)(unsafe.Add(a, uint32(Qh)+72))
	if tD == 0 {
		goto gT
	}
	Qi = m.T0[tD].(func(*base.Module, int32, int32) int32)(m, dE, tC)
	a = m.M
	bw = Qi
gU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bw
	if bw == 0 {
		goto ai
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tE = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < tE {
		goto ct
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = tF
	if tF != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
ct:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i4
	Qk = m.G1
	Ql = *(*int32)(unsafe.Add(a, uint32(Qk)+uint32(_consts[14])))
	dF = Fn3481(m, Ql)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dF
	if dF == i4 {
		Dv = i4
		goto cs
	}
	Qm = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(Qm)+uint32(_consts[129])))
	Qn = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	tH = *(*int32)(unsafe.Add(a, uint32(Qn)+72))
	if tH == 0 {
		goto gV
	}
	Qo = m.T0[tH].(func(*base.Module, int32, int32) int32)(m, dF, tG)
	a = m.M
	T = Qo
gW:
	if T == 0 {
		goto ai
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tI = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < tI {
		goto cu
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = tJ
	if tJ != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
cu:
	tK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tK
	Qq = m.G1
	Qr = *(*int32)(unsafe.Add(a, uint32(Qq)+uint32(_consts[14])))
	dG = Fn3481(m, Qr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dG
	if dG != 0 {
		goto gX
	}
	o = T
	p = tK
	q = 805
	r = 1
	goto d
gR:
	Qd = m.Env.PyObject_GetAttr(m, dD, ty)
	a = m.M
	i0 = Qd
	goto gS
ai:
	k = 0
	l = 805
	n = 1
	goto c
cs:
	s = Dv
	t = 805
	goto e
gT:
	Qj = m.Env.PyObject_GetAttr(m, dE, tC)
	a = m.M
	bw = Qj
	goto gU
gV:
	Qp = m.Env.PyObject_GetAttr(m, dF, tG)
	a = m.M
	T = Qp
	goto gW
gX:
	Qs = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(Qs)+uint32(_consts[130])))
	Qt = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	tM = *(*int32)(unsafe.Add(a, uint32(Qt)+72))
	if tM == 0 {
		goto gY
	}
	Qu = m.T0[tM].(func(*base.Module, int32, int32) int32)(m, dG, tL)
	a = m.M
	aS = Qu
gZ:
	if aS != 0 {
		goto g0
	}
	fN = T
	fO = 805
	fP = 1
	goto B
gY:
	Qv = m.Env.PyObject_GetAttr(m, dG, tL)
	a = m.M
	aS = Qv
	goto gZ
g0:
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tN = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < tN {
		goto cv
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = tO
	if tO != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
cv:
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i7
	i8 = m.Env.PySet_New(m, i7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i8
	if i8 == 0 {
		W = aS
		X = T
		Y = i7
		aI = 805
		aJ = 1
		goto n
	}
	i9 = 1
	Qw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Qx = m.Env.PySet_Add(m, i8, Qw)
	a = m.M
	if Qx < 0 {
		fM = T
		goto D
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b)+44))
	tP = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < tP {
		goto cw
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = tQ
	if tQ != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
cw:
	tR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = tR
	Qy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Qz = m.Env.PySet_Add(m, Qy, bw)
	a = m.M
	if Qz < tR {
		fM = T
		goto D
	}
	tS = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < tS {
		goto cx
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = tT
	if tT != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cx:
	tU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = tU
	QA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	QB = m.Env.PySet_Add(m, QA, T)
	a = m.M
	if QB < tU {
		fM = T
		goto D
	}
	tV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < tV {
		goto cy
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = tW
	if tW != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
cy:
	tX = 0
	QC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	QD = m.Env.PySet_Add(m, QC, aS)
	a = m.M
	if QD < tX {
		fM = tX
		goto D
	}
	tY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < tY {
		goto cz
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = tZ
	if tZ != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cz:
	t0 = 806
	jb = 0
	QE = m.G1
	QF = *(*int32)(unsafe.Add(a, uint32(QE)+uint32(_consts[14])))
	aT = Fn3481(m, QF)
	a = m.M
	if aT == jb {
		B = jb
		C = t0
		D = i9
		goto h
	}
	QG = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(QG)+uint32(_consts[131])))
	QH = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	t2 = *(*int32)(unsafe.Add(a, uint32(QH)+72))
	if t2 == 0 {
		goto g1
	}
	QI = m.T0[t2].(func(*base.Module, int32, int32) int32)(m, aT, t1)
	a = m.M
	bx = QI
g2:
	if bx != 0 {
		goto g3
	}
	c = aT
	d = jb
	e = 0
	f = t0
	g = i9
	goto a
D:
	c = aS
	d = fM
	e = 0
	f = 805
	g = i9
	goto a
g1:
	QJ = m.Env.PyObject_GetAttr(m, aT, t1)
	a = m.M
	bx = QJ
	goto g2
g3:
	t3 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < t3 {
		goto cA
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = t4
	if t4 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cA:
	t5 = 1
	QK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	E = m.Env.PyObject_RichCompare(m, QK, bx, t5)
	a = m.M
	if E == 0 {
		t6 = 0
		c = t6
		d = bx
		e = t6
		f = 805
		g = 1
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t7 = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < t7 {
		goto cB
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = t8
	if t8 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	t9 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < t9 {
		goto cC
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ua
	if ua != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cC:
	QL = m.G11
	if E == QL {
		goto cD
	}
	QM = m.G12
	if E == QM {
		goto cD
	}
	QN = m.G5
	if E != QN {
		goto g4
	}
cD:
	QO = m.G11
	ud = base.B2i32(E == QO)
g5:
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if ud == 0 {
		goto g6
	}
	if 1073741823 < by {
		goto cE
	}
	ue = by + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ue
	if ue != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cE:
	jd = 807
	QP = m.G1
	QQ = *(*int32)(unsafe.Add(a, uint32(QP)+uint32(_consts[14])))
	aU = Fn3481(m, QQ)
	a = m.M
	if aU == 0 {
		V = jd
		goto l
	}
	QR = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(QR)+uint32(_consts[132])))
	QS = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ug = *(*int32)(unsafe.Add(a, uint32(QS)+72))
	if ug == 0 {
		goto g7
	}
	QT = m.T0[ug].(func(*base.Module, int32, int32) int32)(m, aU, uf)
	a = m.M
	ay = QT
g8:
	if ay != 0 {
		goto g9
	}
	y = aU
	z = 0
	A = jd
	goto g
aj:
	Du = 0
	c = Du
	d = kM
	e = Du
	f = kN
	g = kO
	goto a
E:
	Dt = 0
	c = Dt
	d = fJ
	e = Dt
	f = fK
	g = fL
	goto a
F:
	c = fG
	d = fH
	e = 0
	f = fI
	g = 1
	goto a
g4:
	ub = 0
	uc = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if ub <= uc {
		ud = uc
		goto g5
	}
	fG = E
	fH = ub
	fI = 805
	goto F
q:
	uO = m.G1
	Rj = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[2])))
	Rk = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[133])))
	Rl = m.Env.PyDict_SetItem(m, Rj, Rk, aa)
	a = m.M
	if 0 <= Rl {
		goto ha
	}
	y = 0
	z = aa
	A = 805
	goto g
g7:
	QU = m.Env.PyObject_GetAttr(m, aU, uf)
	a = m.M
	ay = QU
	goto g8
g6:
	if 1073741823 < by {
		aa = E
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = by + 1
	if by == 1073741823 {
		aa = E
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	if by != 0 {
		aa = E
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aa = E
	goto q
g9:
	uh = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < uh {
		goto cF
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ui
	if ui != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cF:
	QV = m.G1
	QW = *(*int32)(unsafe.Add(a, uint32(QV)+uint32(_consts[14])))
	aV = Fn3481(m, QW)
	a = m.M
	if aV == 0 {
		kM = ay
		kN = jd
		kO = t5
		goto aj
	}
	QX = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(QX)+uint32(_consts[134])))
	QY = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	uk = *(*int32)(unsafe.Add(a, uint32(QY)+72))
	if uk == 0 {
		goto hb
	}
	QZ = m.T0[uk].(func(*base.Module, int32, int32) int32)(m, aV, uj)
	a = m.M
	je = QZ
hc:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = je
	if je != 0 {
		goto hd
	}
	W = aV
	X = ay
	Y = 0
	aI = 807
	aJ = 1
	goto n
hb:
	Q0 = m.Env.PyObject_GetAttr(m, aV, uj)
	a = m.M
	je = Q0
	goto hc
hd:
	ul = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ul {
		goto cG
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = um
	if um != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cG:
	un = 0
	Q1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uo = m.Env.PySequence_Contains(m, Q1, ay)
	a = m.M
	if !(un <= uo) {
		c = 0
		d = ay
		e = un
		f = 807
		g = 1
		goto a
	}
	up = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < up {
		goto cH
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = uq
	if uq != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cH:
	jf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ur = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < ur {
		goto cI
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = us
	if us != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
cI:
	ut = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ut
	uu = 1
	if uo == uu {
		goto he
	}
	Q2 = m.G12
	uv = *(*int32)(unsafe.Add(a, uint32(Q2)))
	if 1073741823 < uv {
		goto hf
	}
	Q3 = m.G12
	*(*int32)(unsafe.Add(a, uint32(Q3))) = uv + 1
hf:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Q4 = m.G12
	aa = Q4
	goto q
he:
	Q5 = m.G1
	Q6 = *(*int32)(unsafe.Add(a, uint32(Q5)+uint32(_consts[14])))
	dH = Fn3481(m, Q6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dH
	if dH == 0 {
		o = ut
		p = 0
		q = 808
		r = uu
		goto d
	}
	Q7 = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(Q7)+uint32(_consts[16])))
	Q8 = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	ux = *(*int32)(unsafe.Add(a, uint32(Q8)+72))
	if ux == 0 {
		goto hg
	}
	Q9 = m.T0[ux].(func(*base.Module, int32, int32) int32)(m, dH, uw)
	a = m.M
	az = Q9
hh:
	if az != 0 {
		goto hi
	}
	u = 0
	v = 808
	w = 1
	goto f
hg:
	Ra = m.Env.PyObject_GetAttr(m, dH, uw)
	a = m.M
	az = Ra
	goto hh
hi:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uy = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < uy {
		goto cJ
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = uz
	if uz != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
cJ:
	uA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uA
	Rb = m.G1
	Rc = *(*int32)(unsafe.Add(a, uint32(Rb)+uint32(_consts[14])))
	dI = Fn3481(m, Rc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dI
	if dI == 0 {
		o = az
		p = uA
		q = 808
		r = 1
		goto d
	}
	Rd = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(Rd)+uint32(_consts[135])))
	Re = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	uC = *(*int32)(unsafe.Add(a, uint32(Re)+72))
	if uC == 0 {
		goto hj
	}
	Rf = m.T0[uC].(func(*base.Module, int32, int32) int32)(m, dI, uB)
	a = m.M
	bz = Rf
hk:
	uD = 1
	uE = 808
	if bz == 0 {
		fJ = az
		fK = uE
		fL = uD
		goto E
	}
	jh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uF = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < uF {
		goto cK
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = uG
	if uG != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
cK:
	uH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uH
	uI = m.Env.PySequence_Contains(m, bz, az)
	a = m.M
	if uH <= uI {
		goto hl
	}
	c = bz
	d = az
	e = 0
	f = uE
	g = uD
	goto a
hj:
	Rg = m.Env.PyObject_GetAttr(m, dI, uB)
	a = m.M
	bz = Rg
	goto hk
hl:
	uJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < uJ {
		goto cL
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = uK
	if uK != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cL:
	uL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < uL {
		goto cM
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = uM
	if uM != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cM:
	Rh = m.G12
	Ri = m.G11
	if uI == 1 {
		goto hm
	}
	dJ = Rh
hn:
	uN = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < uN {
		aa = dJ
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = uN + 1
	aa = dJ
	goto q
hm:
	dJ = Ri
	goto hn
ha:
	uP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < uP {
		goto cN
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = uQ
	if uQ != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cN:
	dK = 809
	fu = 0
	Rm = m.G1
	Rn = *(*int32)(unsafe.Add(a, uint32(Rm)+uint32(_consts[133])))
	ae = Fn3481(m, Rn)
	a = m.M
	if ae == fu {
		fE = fu
		fF = dK
		goto G
	}
	Ro = m.G11
	if ae == Ro {
		goto cO
	}
	Rp = m.G12
	if ae == Rp {
		goto cO
	}
	Rq = m.G5
	if ae != Rq {
		goto ho
	}
cO:
	Rr = m.G11
	uS = base.B2i32(ae == Rr)
hp:
	uT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < uT {
		goto cP
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = uU
	if uU != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cP:
	if uS == 0 {
		goto hq
	}
	Rs = m.G1
	Rt = *(*int32)(unsafe.Add(a, uint32(Rs)+uint32(_consts[124])))
	uV = Fn3481(m, Rt)
	a = m.M
	if uV == 0 {
		fE = fu
		fF = dK
		goto G
	}
	cj = uV
hr:
	uX = m.G1
	Rw = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[2])))
	Rx = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[136])))
	Ry = m.Env.PyDict_SetItem(m, Rw, Rx, cj)
	a = m.M
	if 0 <= Ry {
		goto hs
	}
	y = 0
	z = cj
	A = dK
	goto g
G:
	fG = 0
	fH = fE
	fI = fF
	goto F
ho:
	uR = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if 0 <= uR {
		uS = uR
		goto hp
	}
	y = ae
	z = 0
	A = dK
	goto g
hq:
	Ru = m.G1
	Rv = *(*int32)(unsafe.Add(a, uint32(Ru)+uint32(_consts[121])))
	uW = Fn3481(m, Rv)
	a = m.M
	if uW == 0 {
		fE = fu
		fF = dK
		goto G
	}
	cj = uW
	goto hr
hs:
	uY = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < uY {
		goto cQ
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = uZ
	if uZ != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
cQ:
	ji = 811
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		fD = ji
		goto H
	}
	Rz = m.G1
	RA = *(*int32)(unsafe.Add(a, uint32(Rz)+uint32(_consts[137])))
	RB = m.G5
	RC = m.Env.PyDict_SetItem(m, af, RA, RB)
	a = m.M
	if RC < 0 {
		goto I
	}
	RD = m.G1
	RE = *(*int32)(unsafe.Add(a, uint32(RD)+uint32(_consts[138])))
	RF = m.G5
	RG = m.Env.PyDict_SetItem(m, af, RE, RF)
	a = m.M
	if RG < 0 {
		goto I
	}
	RH = m.G1
	RI = *(*int32)(unsafe.Add(a, uint32(RH)+uint32(_consts[139])))
	RJ = m.G12
	RK = m.Env.PyDict_SetItem(m, af, RI, RJ)
	a = m.M
	if RK < 0 {
		goto I
	}
	dL = m.G1
	RL = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[56])))
	u0 = 0
	RM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[73])))
	RN = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[2])))
	RO = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[140])))
	aA = Fn3489(m, dL+644816, RL, u0, RM, RN, RO)
	a = m.M
	if aA == u0 {
		goto I
	}
	RP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	RQ = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(RQ)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = jj
	u1 = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < u1 {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(jj))) = u1 + 1
ht:
	*(*int32)(unsafe.Add(a, uint32(aA)+68)) = af
	dM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dM + 1
	if dM == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dM
	if dM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ak:
	u2 = 0
	u3 = m.G1
	RR = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[2])))
	RS = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[56])))
	RT = m.Env.PyDict_SetItem(m, RR, RS, aA)
	a = m.M
	if u2 <= RT {
		goto hu
	}
	fG = aA
	fH = u2
	fI = ji
	goto F
H:
	Ds = 0
	y = Ds
	z = Ds
	A = fD
	goto g
I:
	y = 0
	z = af
	A = ji
	goto g
hu:
	u4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < u4 {
		goto cR
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = u5
	if u5 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cR:
	jk = 863
	jl = 0
	RU = m.G1
	RV = *(*int32)(unsafe.Add(a, uint32(RU)+uint32(_consts[133])))
	aW = Fn3481(m, RV)
	a = m.M
	if aW == jl {
		fE = jl
		fF = jk
		goto G
	}
	RW = m.G1
	RX = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[56])))
	aX = Fn3481(m, RX)
	a = m.M
	if aX == 0 {
		fG = aW
		fH = jl
		fI = jk
		goto F
	}
	RY = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(RY)+uint32(_consts[142])))
	RZ = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	u7 = *(*int32)(unsafe.Add(a, uint32(RZ)+76))
	if u7 == 0 {
		goto hv
	}
	R0 = m.T0[u7].(func(*base.Module, int32, int32, int32) int32)(m, aX, u6, aW)
	a = m.M
	u8 = R0
hw:
	u9 = 0
	if u9 <= u8 {
		goto hx
	}
	c = aW
	d = u9
	e = aX
	f = jk
	g = 1
	goto a
hv:
	R1 = m.Env.PyObject_SetAttr(m, aX, u6, aW)
	a = m.M
	u8 = R1
	goto hw
hx:
	va = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < va {
		goto cS
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = vb
	if vb != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cS:
	vc = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < vc {
		goto cT
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = vd
	if vd != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
cT:
	ve = 865
	dN = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[143])))
	vf = 0
	R3 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[73])))
	R4 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[2])))
	R5 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[144])))
	bA = Fn3489(m, dN+644832, R2, vf, R3, R4, R5)
	a = m.M
	if bA == vf {
		V = ve
		goto l
	}
	R6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	vg = m.G1
	R7 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[2])))
	R8 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[143])))
	R9 = m.Env.PyDict_SetItem(m, R7, R8, bA)
	a = m.M
	if !(0 <= R9) {
		y = 0
		z = bA
		A = ve
		goto g
	}
	vh = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < vh {
		goto cU
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = vi
	if vi != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cU:
	jm = 883
	dO = m.G1
	Sa = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[55])))
	vj = 0
	Sb = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[73])))
	Sc = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[2])))
	Sd = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[145])))
	ab = Fn3489(m, dO+644848, Sa, vj, Sb, Sc, Sd)
	a = m.M
	if ab == vj {
		V = jm
		goto l
	}
	Se = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	jn = 0
	Sf = m.G1
	Sg = *(*int32)(unsafe.Add(a, uint32(Sf)+uint32(_consts[92])))
	vk = m.Env.PyObject_CallObject(m, Sg, jn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = vk
	if vk == jn {
		goto cV
	}
	Sh = m.G1
	Si = *(*int32)(unsafe.Add(a, uint32(Sh)+uint32(_consts[110])))
	vl = Fn3481(m, Si)
	a = m.M
	if vl == 0 {
		goto cV
	}
	Sj = *(*int32)(unsafe.Add(a, uint32(ab)+56))
	*(*int32)(unsafe.Add(a, uint32(Sj)+8)) = vl
	Sk = m.G2
	*(*int32)(unsafe.Add(a, uint32(ab)+72)) = Sk + 1799
	vm = m.G1
	Sl = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[2])))
	Sm = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[55])))
	Sn = m.Env.PyDict_SetItem(m, Sl, Sm, ab)
	a = m.M
	if 0 <= Sn {
		goto hy
	}
	y = 0
	z = ab
	A = jm
	goto g
cV:
	c = 0
	d = jn
	e = ab
	f = jm
	g = 1
	goto a
hy:
	vn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < vn {
		goto cW
	}
	vo = vn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = vo
	if vo != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cW:
	vp = 953
	dP = m.G1
	So = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[146])))
	vq = 0
	Sp = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[73])))
	Sq = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[2])))
	Sr = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[147])))
	bB = Fn3489(m, dP+644864, So, vq, Sp, Sq, Sr)
	a = m.M
	if bB == vq {
		V = vp
		goto l
	}
	Ss = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	vr = m.G1
	St = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[2])))
	Su = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[146])))
	Sv = m.Env.PyDict_SetItem(m, St, Su, bB)
	a = m.M
	if !(0 <= Sv) {
		y = 0
		z = bB
		A = vp
		goto g
	}
	vs = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < vs {
		goto cX
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = vt
	if vt != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cX:
	vu = 962
	dQ = m.G1
	Sw = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[148])))
	vv = 0
	Sx = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[73])))
	Sy = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[2])))
	Sz = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[149])))
	bC = Fn3489(m, dQ+644880, Sw, vv, Sx, Sy, Sz)
	a = m.M
	if bC == vv {
		V = vu
		goto l
	}
	SA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	vw = m.G1
	SB = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[2])))
	SC = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[148])))
	SD = m.Env.PyDict_SetItem(m, SB, SC, bC)
	a = m.M
	if !(0 <= SD) {
		y = 0
		z = bC
		A = vu
		goto g
	}
	vx = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < vx {
		goto cY
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = vy
	if vy != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
cY:
	vz = 967
	dR = m.G1
	SE = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[150])))
	vA = 0
	SF = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[73])))
	SG = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[2])))
	SH = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[151])))
	bD = Fn3489(m, dR+644896, SE, vA, SF, SG, SH)
	a = m.M
	if bD == vA {
		V = vz
		goto l
	}
	SI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	vB = m.G1
	SJ = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[2])))
	SK = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[150])))
	SL = m.Env.PyDict_SetItem(m, SJ, SK, bD)
	a = m.M
	if !(0 <= SL) {
		y = 0
		z = bD
		A = vz
		goto g
	}
	vC = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < vC {
		goto cZ
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = vD
	if vD != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cZ:
	vE = 985
	dS = m.G1
	SM = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[152])))
	vF = 0
	SN = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[73])))
	SO = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[2])))
	SP = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[153])))
	bE = Fn3489(m, dS+644912, SM, vF, SN, SO, SP)
	a = m.M
	if bE == vF {
		V = vE
		goto l
	}
	SQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	vG = m.G1
	SR = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[2])))
	SS = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[152])))
	ST = m.Env.PyDict_SetItem(m, SR, SS, bE)
	a = m.M
	if !(0 <= ST) {
		y = 0
		z = bE
		A = vE
		goto g
	}
	vH = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < vH {
		goto c0
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = vI
	if vI != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
c0:
	vJ = 1003
	dT = m.G1
	SU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[154])))
	vK = 0
	SV = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[73])))
	SW = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[2])))
	SX = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[155])))
	aY = Fn3489(m, dT+644928, SU, vK, SV, SW, SX)
	a = m.M
	if aY == vK {
		V = vJ
		goto l
	}
	SY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	SZ = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(SZ)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(aY)+64)) = jo
	vL = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < vL {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(jo))) = vL + 1
hz:
	vM = m.G1
	S0 = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[2])))
	S1 = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[154])))
	S2 = m.Env.PyDict_SetItem(m, S0, S1, aY)
	a = m.M
	if !(0 <= S2) {
		y = 0
		z = aY
		A = vJ
		goto g
	}
	vN = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < vN {
		goto c1
	}
	vO = vN + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = vO
	if vO != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
c1:
	vP = 1075
	dU = m.G1
	S3 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[157])))
	vQ = 0
	S4 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[73])))
	S5 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[2])))
	S6 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[158])))
	aZ = Fn3489(m, dU+644944, S3, vQ, S4, S5, S6)
	a = m.M
	if aZ == vQ {
		V = vP
		goto l
	}
	S7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	S8 = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(S8)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(aZ)+64)) = jp
	vR = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < vR {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(jp))) = vR + 1
hA:
	vS = m.G1
	S9 = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[2])))
	Ta = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[157])))
	Tb = m.Env.PyDict_SetItem(m, S9, Ta, aZ)
	a = m.M
	if !(0 <= Tb) {
		y = 0
		z = aZ
		A = vP
		goto g
	}
	vT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < vT {
		goto c2
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = vU
	if vU != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
c2:
	vV = 1132
	Tc = m.G1
	Td = *(*int32)(unsafe.Add(a, uint32(Tc)+uint32(_consts[154])))
	a0 = Fn3481(m, Td)
	a = m.M
	if a0 == 0 {
		fD = vV
		goto H
	}
	Te = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(Te)+uint32(_consts[160])))
	Tf = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	vX = *(*int32)(unsafe.Add(a, uint32(Tf)+76))
	if vX == 0 {
		goto hB
	}
	Tg = m.G11
	Th = m.T0[vX].(func(*base.Module, int32, int32, int32) int32)(m, a0, vW, Tg)
	a = m.M
	vY = Th
hC:
	if 0 <= vY {
		goto hD
	}
	y = 0
	z = a0
	A = vV
	goto g
hB:
	Ti = m.G11
	Tj = m.Env.PyObject_SetAttr(m, a0, vW, Ti)
	a = m.M
	vY = Tj
	goto hC
hD:
	vZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < vZ {
		goto c3
	}
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = v0
	if v0 != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
c3:
	v1 = 1133
	Tk = m.G1
	Tl = *(*int32)(unsafe.Add(a, uint32(Tk)+uint32(_consts[157])))
	a1 = Fn3481(m, Tl)
	a = m.M
	if a1 == 0 {
		fD = v1
		goto H
	}
	Tm = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(Tm)+uint32(_consts[160])))
	Tn = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	v3 = *(*int32)(unsafe.Add(a, uint32(Tn)+76))
	if v3 == 0 {
		goto hE
	}
	To = m.G11
	Tp = m.T0[v3].(func(*base.Module, int32, int32, int32) int32)(m, a1, v2, To)
	a = m.M
	v4 = Tp
hF:
	if 0 <= v4 {
		goto hG
	}
	y = 0
	z = a1
	A = v1
	goto g
hE:
	Tq = m.G11
	Tr = m.Env.PyObject_SetAttr(m, a1, v2, Tq)
	a = m.M
	v4 = Tr
	goto hF
hG:
	v5 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < v5 {
		goto c4
	}
	v6 = v5 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = v6
	if v6 != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
c4:
	jq = 1140
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		V = jq
		goto l
	}
	Ts = m.G1
	Tt = *(*int32)(unsafe.Add(a, uint32(Ts)+uint32(_consts[154])))
	bF = Fn3481(m, Tt)
	a = m.M
	if bF == 0 {
		y = 0
		z = ac
		A = jq
		goto g
	}
	Tu = m.G1
	Tv = *(*int32)(unsafe.Add(a, uint32(Tu)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Tv
	v7 = 1
	ck = Fn3484(m, b+64, v7)
	a = m.M
	if ck == 0 {
		kI = bF
		kJ = ac
		kK = jq
		kL = v7
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	Tw = m.G1
	Tx = *(*int32)(unsafe.Add(a, uint32(Tw)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Tx
	v8 = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v8
	if v8 != 0 {
		goto hH
	}
	W = bF
	X = ck
	Y = ac
	aI = 1140
	aJ = 1
	goto n
al:
	c = kI
	d = 0
	e = kJ
	f = kK
	g = kL
	goto a
hH:
	v9 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < v9 {
		goto c5
	}
	wa = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = wa
	if wa != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
c5:
	wb = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < wb {
		goto c6
	}
	wc = wb + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = wc
	if wc != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
c6:
	wd = 0
	j = 1
	Ty = m.G1
	Tz = *(*int32)(unsafe.Add(a, uint32(Ty)+uint32(_consts[163])))
	TA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	TB = m.Env.PyDict_SetItem(m, ac, Tz, TA)
	a = m.M
	if !(wd <= TB) {
		c = 0
		d = wd
		e = ac
		f = 1140
		g = j
		goto a
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	we = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < we {
		goto c7
	}
	wf = we + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = wf
	if wf != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
c7:
	js = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = js
	wg = m.G1
	TC = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[2])))
	TD = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[164])))
	TE = m.Env.PyDict_SetItem(m, TC, TD, ac)
	a = m.M
	if !(js <= TE) {
		c = 0
		d = js
		e = ac
		f = 1139
		g = j
		goto a
	}
	wh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < wh {
		goto c8
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = wi
	if wi != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
c8:
	wj = 1144
	aB = 0
	TF = m.G1
	TG = *(*int32)(unsafe.Add(a, uint32(TF)+uint32(_consts[21])))
	ag = Fn3481(m, TG)
	a = m.M
	if ag == aB {
		G = aB
		H = wj
		I = j
		goto j
	}
	TH = m.G11
	if ag == TH {
		goto c9
	}
	TI = m.G12
	if ag == TI {
		goto c9
	}
	TJ = m.G5
	if ag != TJ {
		goto hI
	}
c9:
	TK = m.G11
	wm = base.B2i32(ag == TK)
hJ:
	wn = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < wn {
		goto da
	}
	wo = wn + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = wo
	if wo != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
da:
	if wm == 0 {
		goto J
	}
	TL = m.G1
	TM = *(*int32)(unsafe.Add(a, uint32(TL)+uint32(_consts[154])))
	bG = Fn3481(m, TM)
	a = m.M
	if bG != 0 {
		goto hK
	}
	u = aB
	v = 1145
	w = j
	goto f
hI:
	wk = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	if 0 <= wk {
		wm = wk
		goto hJ
	}
	wl = 0
	c = wl
	d = wl
	e = ag
	f = wj
	g = j
	goto a
am:
	W = kF
	X = kG
	Y = 0
	aI = kH
	aJ = 1
	goto n
J:
	wM = 1149
	T6 = m.G1
	T7 = *(*int32)(unsafe.Add(a, uint32(T6)+uint32(_consts[23])))
	ah = Fn3481(m, T7)
	a = m.M
	if ah == 0 {
		G = aB
		H = wM
		I = j
		goto j
	}
	T8 = m.G11
	if ah == T8 {
		goto db
	}
	T9 = m.G12
	if ah == T9 {
		goto db
	}
	Ua = m.G5
	if ah != Ua {
		goto hL
	}
db:
	Ub = m.G11
	wP = base.B2i32(ah == Ub)
hM:
	wQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < wQ {
		goto dc
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = wR
	if wR != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
dc:
	if wP == 0 {
		goto K
	}
	Uc = m.G1
	Ud = *(*int32)(unsafe.Add(a, uint32(Uc)+uint32(_consts[154])))
	bK = Fn3481(m, Ud)
	a = m.M
	if bK != 0 {
		goto hN
	}
	u = aB
	v = 1150
	w = j
	goto f
hK:
	TN = m.G1
	TO = *(*int32)(unsafe.Add(a, uint32(TN)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = TO
	wp = 1
	jt = Fn3484(m, b+64, wp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jt
	if jt == 0 {
		o = 0
		p = bG
		q = 1145
		r = wp
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jt
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	TP = m.G1
	TQ = *(*int32)(unsafe.Add(a, uint32(TP)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = TQ
	bH = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if bH == 0 {
		wq = 0
		c = wq
		d = wq
		e = bG
		f = 1145
		g = 1
		goto a
	}
	wr = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < wr {
		goto dd
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ws
	if ws != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
dd:
	ju = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wt = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < wt {
		goto de
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(ju))) = wu
	if wu != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
de:
	wv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wv
	TR = m.G1
	TS = *(*int32)(unsafe.Add(a, uint32(TR)+uint32(_consts[164])))
	jv = Fn3481(m, TS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jv
	if jv == 0 {
		kF = wv
		kG = bH
		kH = 1145
		goto am
	}
	TT = m.G1
	TU = *(*int32)(unsafe.Add(a, uint32(TT)+uint32(_consts[167])))
	TV = m.Env.PyObject_SetItem(m, jv, TU, bH)
	a = m.M
	if !(0 <= TV) {
		ww = 0
		c = ww
		d = bH
		e = ww
		f = 1145
		g = 1
		goto a
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wx = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < wx {
		goto df
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(jw))) = wy
	if wy != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, jw)
	a = m.M
df:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	wz = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < wz {
		goto dg
	}
	wA = wz + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = wA
	if wA != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
dg:
	TW = m.G1
	TX = *(*int32)(unsafe.Add(a, uint32(TW)+uint32(_consts[157])))
	bI = Fn3481(m, TX)
	a = m.M
	if bI == 0 {
		eu = 0
		ev = 1147
		goto x
	}
	wB = 0
	jx = m.Env.PyList_New(m, wB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jx
	if jx == 0 {
		kF = wB
		kG = bI
		kH = 1147
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jx
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	TY = m.G1
	TZ = *(*int32)(unsafe.Add(a, uint32(TY)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = TZ
	bJ = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if bJ == 0 {
		fJ = bI
		fK = 1147
		fL = 1
		goto E
	}
	wC = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < wC {
		goto dh
	}
	wD = wC + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = wD
	if wD != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
dh:
	jy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wE = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < wE {
		goto di
	}
	wF = wE + -1
	*(*int32)(unsafe.Add(a, uint32(jy))) = wF
	if wF != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, jy)
	a = m.M
di:
	wG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wG
	T1 = m.G1
	T2 = *(*int32)(unsafe.Add(a, uint32(T1)+uint32(_consts[164])))
	jz = Fn3481(m, T2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jz
	if jz == 0 {
		o = wG
		p = bJ
		q = 1147
		r = 1
		goto d
	}
	wH = 0
	T3 = m.G1
	T4 = *(*int32)(unsafe.Add(a, uint32(T3)+uint32(_consts[169])))
	T5 = m.Env.PyObject_SetItem(m, jz, T4, bJ)
	a = m.M
	if !(wH <= T5) {
		c = 0
		d = wH
		e = bJ
		f = 1147
		g = 1
		goto a
	}
	jA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wI = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < wI {
		goto dj
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = wJ
	if wJ != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, jA)
	a = m.M
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	wK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < wK {
		goto J
	}
	wL = wK + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = wL
	if wL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	goto J
hL:
	wN = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	if 0 <= wN {
		wP = wN
		goto hM
	}
	wO = 0
	c = wO
	d = wO
	e = ah
	f = wM
	g = j
	goto a
K:
	w3 = 1153
	Un = m.G1
	Uo = *(*int32)(unsafe.Add(a, uint32(Un)+uint32(_consts[25])))
	ai = Fn3481(m, Uo)
	a = m.M
	if ai == 0 {
		G = aB
		H = w3
		I = j
		goto j
	}
	Up = m.G11
	if ai == Up {
		goto dk
	}
	Uq = m.G12
	if ai == Uq {
		goto dk
	}
	Ur = m.G5
	if ai != Ur {
		goto hO
	}
dk:
	Us = m.G11
	w6 = base.B2i32(ai == Us)
hP:
	w7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < w7 {
		goto dl
	}
	w8 = w7 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = w8
	if w8 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
dl:
	if w6 == 0 {
		goto L
	}
	Ut = m.G1
	Uu = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[154])))
	bM = Fn3481(m, Uu)
	a = m.M
	if bM != 0 {
		goto hQ
	}
	u = aB
	v = 1154
	w = j
	goto f
hN:
	Ue = m.G1
	Uf = *(*int32)(unsafe.Add(a, uint32(Ue)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Uf
	wS = 1
	jB = Fn3484(m, b+64, wS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jB
	if jB == 0 {
		o = 0
		p = bK
		q = 1150
		r = wS
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bK
	Ug = m.G1
	Uh = *(*int32)(unsafe.Add(a, uint32(Ug)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Uh
	bL = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if bL == 0 {
		wT = 0
		c = wT
		d = wT
		e = bK
		f = 1150
		g = 1
		goto a
	}
	wU = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < wU {
		goto dm
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = wV
	if wV != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
dm:
	jC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wW = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < wW {
		goto dn
	}
	wX = wW + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = wX
	if wX != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
dn:
	wY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wY
	Ui = m.G1
	Uj = *(*int32)(unsafe.Add(a, uint32(Ui)+uint32(_consts[164])))
	jD = Fn3481(m, Uj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jD
	if jD == 0 {
		kF = wY
		kG = bL
		kH = 1150
		goto am
	}
	Uk = m.G1
	Ul = *(*int32)(unsafe.Add(a, uint32(Uk)+uint32(_consts[172])))
	Um = m.Env.PyObject_SetItem(m, jD, Ul, bL)
	a = m.M
	if !(0 <= Um) {
		fN = bL
		fO = 1150
		fP = 1
		goto B
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wZ = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < wZ {
		goto do
	}
	w0 = wZ + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = w0
	if w0 != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
do:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	w1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < w1 {
		goto K
	}
	w2 = w1 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = w2
	if w2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	goto K
hO:
	w4 = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	if 0 <= w4 {
		w6 = w4
		goto hP
	}
	w5 = 0
	c = w5
	d = ai
	e = w5
	f = w3
	g = j
	goto a
L:
	xk = 1157
	UE = m.G1
	UF = *(*int32)(unsafe.Add(a, uint32(UE)+uint32(_consts[28])))
	aj = Fn3481(m, UF)
	a = m.M
	if aj == 0 {
		G = aB
		H = xk
		I = j
		goto j
	}
	UG = m.G11
	if aj == UG {
		goto dp
	}
	UH = m.G12
	if aj == UH {
		goto dp
	}
	UI = m.G5
	if aj != UI {
		goto hR
	}
dp:
	UJ = m.G11
	xn = base.B2i32(aj == UJ)
hS:
	xo = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < xo {
		goto dq
	}
	xp = xo + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = xp
	if xp != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
dq:
	if xn == 0 {
		goto M
	}
	UK = m.G1
	UL = *(*int32)(unsafe.Add(a, uint32(UK)+uint32(_consts[154])))
	bO = Fn3481(m, UL)
	a = m.M
	if bO != 0 {
		goto hT
	}
	u = aB
	v = 1158
	w = j
	goto f
hQ:
	Uv = m.G1
	Uw = *(*int32)(unsafe.Add(a, uint32(Uv)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Uw
	w9 = 1
	jF = Fn3484(m, b+64, w9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jF
	if jF == 0 {
		o = bM
		p = 0
		q = 1154
		r = w9
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jF
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	Ux = m.G1
	Uy = *(*int32)(unsafe.Add(a, uint32(Ux)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Uy
	bN = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if bN == 0 {
		fJ = bM
		fK = 1154
		fL = 1
		goto E
	}
	xa = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < xa {
		goto dr
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = xb
	if xb != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
dr:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xc = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < xc {
		goto ds
	}
	xd = xc + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = xd
	if xd != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, jG)
	a = m.M
ds:
	xe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xe
	Uz = m.G1
	UA = *(*int32)(unsafe.Add(a, uint32(Uz)+uint32(_consts[164])))
	jH = Fn3481(m, UA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jH
	if jH == 0 {
		o = xe
		p = bN
		q = 1154
		r = 1
		goto d
	}
	xf = 0
	UB = m.G1
	UC = *(*int32)(unsafe.Add(a, uint32(UB)+uint32(_consts[175])))
	UD = m.Env.PyObject_SetItem(m, jH, UC, bN)
	a = m.M
	if !(xf <= UD) {
		c = 0
		d = xf
		e = bN
		f = 1154
		g = 1
		goto a
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xg = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < xg {
		goto dt
	}
	xh = xg + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = xh
	if xh != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	xi = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < xi {
		goto L
	}
	xj = xi + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = xj
	if xj != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	goto L
hR:
	xl = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	if 0 <= xl {
		xn = xl
		goto hS
	}
	xm = 0
	c = xm
	d = xm
	e = aj
	f = xk
	g = j
	goto a
M:
	xC = 1161
	dV = m.G1
	UV = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[60])))
	xD = 0
	UW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[73])))
	UX = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[2])))
	UY = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[176])))
	bQ = Fn3489(m, dV+644960, UV, xD, UW, UX, UY)
	a = m.M
	if bQ == xD {
		h = xC
		i = j
		goto b
	}
	UZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	xE = m.G1
	U0 = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[2])))
	U1 = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[60])))
	U2 = m.Env.PyDict_SetItem(m, U0, U1, bQ)
	a = m.M
	if 0 <= U2 {
		goto hU
	}
	xF = 0
	c = xF
	d = bQ
	e = xF
	f = xC
	g = j
	goto a
hT:
	UM = m.G1
	UN = *(*int32)(unsafe.Add(a, uint32(UM)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = UN
	xq = 1
	jJ = Fn3484(m, b+64, xq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jJ
	if jJ == 0 {
		o = 0
		p = bO
		q = 1158
		r = xq
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	UO = m.G1
	UP = *(*int32)(unsafe.Add(a, uint32(UO)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = UP
	bP = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if bP == 0 {
		xr = 0
		c = xr
		d = xr
		e = bO
		f = 1158
		g = 1
		goto a
	}
	xs = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < xs {
		goto du
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = xt
	if xt != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
du:
	jK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xu = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < xu {
		goto dv
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = xv
	if xv != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
dv:
	xw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xw
	UQ = m.G1
	UR = *(*int32)(unsafe.Add(a, uint32(UQ)+uint32(_consts[164])))
	jL = Fn3481(m, UR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jL
	if jL == 0 {
		o = bP
		p = xw
		q = 1158
		r = 1
		goto d
	}
	xx = 0
	US = m.G1
	UT = *(*int32)(unsafe.Add(a, uint32(US)+uint32(_consts[179])))
	UU = m.Env.PyObject_SetItem(m, jL, UT, bP)
	a = m.M
	if !(xx <= UU) {
		c = 0
		d = bP
		e = xx
		f = 1158
		g = 1
		goto a
	}
	jM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xy = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < xy {
		goto dw
	}
	xz = xy + -1
	*(*int32)(unsafe.Add(a, uint32(jM))) = xz
	if xz != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, jM)
	a = m.M
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	xA = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < xA {
		goto M
	}
	xB = xA + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = xB
	if xB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto M
hU:
	xG = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < xG {
		goto dx
	}
	xH = xG + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = xH
	if xH != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
dx:
	xI = 1171
	dW = m.G1
	U3 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[61])))
	xJ = 0
	U4 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[73])))
	U5 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[2])))
	U6 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[180])))
	a2 = Fn3489(m, dW+644976, U3, xJ, U4, U5, U6)
	a = m.M
	if a2 == xJ {
		h = xI
		i = j
		goto b
	}
	U7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	U8 = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(U8)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(a2)+64)) = jN
	xK = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < xK {
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(jN))) = xK + 1
hV:
	xL = m.G1
	U9 = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[2])))
	Va = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[61])))
	Vb = m.Env.PyDict_SetItem(m, U9, Va, a2)
	a = m.M
	if !(0 <= Vb) {
		xM = 0
		c = xM
		d = a2
		e = xM
		f = xI
		g = j
		goto a
	}
	xN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < xN {
		goto dy
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = xO
	if xO != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
dy:
	xP = 1192
	dX = m.G1
	Vc = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[62])))
	xQ = 0
	Vd = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[73])))
	Ve = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[2])))
	Vf = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[182])))
	bR = Fn3489(m, dX+644992, Vc, xQ, Vd, Ve, Vf)
	a = m.M
	if bR == xQ {
		h = xP
		i = j
		goto b
	}
	Vg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	xR = m.G1
	Vh = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[2])))
	Vi = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[62])))
	Vj = m.Env.PyDict_SetItem(m, Vh, Vi, bR)
	a = m.M
	if !(0 <= Vj) {
		xS = 0
		c = xS
		d = bR
		e = xS
		f = xP
		g = j
		goto a
	}
	xT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < xT {
		goto dz
	}
	xU = xT + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = xU
	if xU != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
dz:
	xV = 1195
	dY = m.G1
	Vk = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[59])))
	xW = 0
	Vl = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[73])))
	Vm = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[2])))
	Vn = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[183])))
	a3 = Fn3489(m, dY+645008, Vk, xW, Vl, Vm, Vn)
	a = m.M
	if a3 == xW {
		h = xV
		i = j
		goto b
	}
	Vo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	Vp = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(Vp)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(a3)+64)) = jO
	xX = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < xX {
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(jO))) = xX + 1
hW:
	xY = m.G1
	Vq = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[2])))
	Vr = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[59])))
	Vs = m.Env.PyDict_SetItem(m, Vq, Vr, a3)
	a = m.M
	if !(0 <= Vs) {
		xZ = 0
		c = xZ
		d = a3
		e = xZ
		f = xV
		g = j
		goto a
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < x0 {
		goto dA
	}
	x1 = x0 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = x1
	if x1 != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
dA:
	x2 = 1262
	dZ = m.G1
	Vt = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[63])))
	x3 = 0
	Vu = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[73])))
	Vv = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[2])))
	Vw = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[185])))
	bS = Fn3489(m, dZ+645024, Vt, x3, Vu, Vv, Vw)
	a = m.M
	if bS == x3 {
		h = x2
		i = j
		goto b
	}
	Vx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bS)
	a = m.M
	x4 = m.G1
	Vy = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[2])))
	Vz = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[63])))
	VA = m.Env.PyDict_SetItem(m, Vy, Vz, bS)
	a = m.M
	if !(0 <= VA) {
		x5 = 0
		c = x5
		d = bS
		e = x5
		f = x2
		g = j
		goto a
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < x6 {
		goto dB
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = x7
	if x7 != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
dB:
	x8 = 1273
	d0 = m.G1
	VB = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[186])))
	x9 = 0
	VC = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[73])))
	VD = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[2])))
	VE = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[187])))
	bT = Fn3489(m, d0+645040, VB, x9, VC, VD, VE)
	a = m.M
	if bT == x9 {
		h = x8
		i = j
		goto b
	}
	VF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	ya = m.G1
	VG = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[2])))
	VH = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[186])))
	VI = m.Env.PyDict_SetItem(m, VG, VH, bT)
	a = m.M
	if !(0 <= VI) {
		yb = 0
		c = yb
		d = bT
		e = yb
		f = x8
		g = j
		goto a
	}
	yc = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < yc {
		goto dC
	}
	yd = yc + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = yd
	if yd != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
dC:
	ye = 1291
	d1 = m.G1
	VJ = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[64])))
	yf = 0
	VK = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[73])))
	VL = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[2])))
	VM = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[188])))
	a4 = Fn3489(m, d1+645056, VJ, yf, VK, VL, VM)
	a = m.M
	if a4 == yf {
		h = ye
		i = j
		goto b
	}
	VN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	VO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(VO)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(a4)+64)) = jP
	yg = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < yg {
		goto hX
	}
	*(*int32)(unsafe.Add(a, uint32(jP))) = yg + 1
hX:
	yh = m.G1
	VP = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[2])))
	VQ = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[64])))
	VR = m.Env.PyDict_SetItem(m, VP, VQ, a4)
	a = m.M
	if !(0 <= VR) {
		yi = 0
		c = yi
		d = a4
		e = yi
		f = ye
		g = j
		goto a
	}
	yj = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < yj {
		goto dD
	}
	yk = yj + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = yk
	if yk != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
dD:
	yl = 1313
	d2 = m.G1
	VS = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[65])))
	ym = 0
	VT = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[73])))
	VU = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[2])))
	VV = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[189])))
	bU = Fn3489(m, d2+645072, VS, ym, VT, VU, VV)
	a = m.M
	if bU == ym {
		h = yl
		i = j
		goto b
	}
	VW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	yn = m.G1
	VX = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[2])))
	VY = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[65])))
	VZ = m.Env.PyDict_SetItem(m, VX, VY, bU)
	a = m.M
	if !(0 <= VZ) {
		yo = 0
		c = yo
		d = bU
		e = yo
		f = yl
		g = j
		goto a
	}
	yp = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < yp {
		goto dE
	}
	yq = yp + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = yq
	if yq != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
dE:
	yr = 1317
	d3 = m.G1
	V0 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[190])))
	ys = 0
	V1 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[73])))
	V2 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[2])))
	V3 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[191])))
	bV = Fn3489(m, d3+645088, V0, ys, V1, V2, V3)
	a = m.M
	if bV == ys {
		h = yr
		i = j
		goto b
	}
	V4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	yt = m.G1
	V5 = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[2])))
	V6 = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[190])))
	V7 = m.Env.PyDict_SetItem(m, V5, V6, bV)
	a = m.M
	if !(0 <= V7) {
		yu = 0
		c = yu
		d = bV
		e = yu
		f = yr
		g = j
		goto a
	}
	yv = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < yv {
		goto dF
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = yw
	if yw != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
dF:
	yx = 1323
	d4 = m.G1
	V8 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[192])))
	yy = 0
	V9 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[73])))
	Wa = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[2])))
	Wb = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[193])))
	bW = Fn3489(m, d4+645104, V8, yy, V9, Wa, Wb)
	a = m.M
	if bW == yy {
		h = yx
		i = j
		goto b
	}
	Wc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	yz = m.G1
	Wd = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[2])))
	We = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[192])))
	Wf = m.Env.PyDict_SetItem(m, Wd, We, bW)
	a = m.M
	if !(0 <= Wf) {
		yA = 0
		c = yA
		d = bW
		e = yA
		f = yx
		g = j
		goto a
	}
	yB = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < yB {
		goto dG
	}
	yC = yB + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = yC
	if yC != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
dG:
	yD = 1335
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		cD = yD
		cE = j
		goto s
	}
	Wg = m.G1
	Wh = *(*int32)(unsafe.Add(a, uint32(Wg)+uint32(_consts[194])))
	Wi = m.G5
	Wj = m.Env.PyDict_SetItem(m, aC, Wh, Wi)
	a = m.M
	if Wj < 0 {
		kM = aC
		kN = yD
		kO = j
		goto aj
	}
	yE = 0
	d5 = m.G1
	Wk = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[195])))
	Wl = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[73])))
	Wm = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[2])))
	Wn = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[196])))
	jQ = Fn3489(m, d5+645120, Wk, yE, Wl, Wm, Wn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jQ
	if jQ != 0 {
		goto hY
	}
	o = aC
	p = yE
	q = 1335
	r = 1
	goto d
s:
	u = 0
	v = cD
	w = cE
	goto f
hY:
	Wo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jQ)
	a = m.M
	Wp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(Wp)+68)) = aC
	d6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d6 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = d6 + 1
	if d6 == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = d6
	if d6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
an:
	yF = 0
	yG = m.G1
	Wq = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[2])))
	Wr = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[195])))
	Ws = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Wt = m.Env.PyDict_SetItem(m, Wq, Wr, Ws)
	a = m.M
	if !(yF <= Wt) {
		u = yF
		v = 1335
		w = 1
		goto f
	}
	jR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	yH = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < yH {
		goto dH
	}
	yI = yH + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = yI
	if yI != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
dH:
	yJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yJ
	yK = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yK
	if yK == 0 {
		s = yJ
		t = 1355
		goto e
	}
	Wu = m.G1
	Wv = *(*int32)(unsafe.Add(a, uint32(Wu)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Wv
	d7 = 1
	d8 = 1355
	yL = 0
	bX = Fn3484(m, b+64, d7)
	a = m.M
	if bX == yL {
		B = yL
		C = d8
		D = d7
		goto h
	}
	Ww = m.G1
	Wx = *(*int32)(unsafe.Add(a, uint32(Ww)+uint32(_consts[195])))
	cl = Fn3481(m, Wx)
	a = m.M
	if cl == 0 {
		yM = 0
		c = yM
		d = bX
		e = yM
		f = d8
		g = d7
		goto a
	}
	cm = m.Env.PyList_New(m, int32(0))
	a = m.M
	if cm != 0 {
		goto hZ
	}
	Dr = 0
h0:
	c = Dr
	d = bX
	e = cl
	f = d8
	g = d7
	goto a
hZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	Wy = m.G1
	Wz = *(*int32)(unsafe.Add(a, uint32(Wy)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Wz
	cn = m.Env.PyTuple_FromArray(m, b+64, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cn
	if cn == 0 {
		Dr = cm
		goto h0
	}
	yN = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < yN {
		goto dI
	}
	yO = yN + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = yO
	if yO != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
dI:
	yP = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < yP {
		goto dJ
	}
	yQ = yP + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = yQ
	if yQ != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
dJ:
	yR = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < yR {
		goto dK
	}
	yS = yR + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = yS
	if yS != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
dK:
	WA = m.G1
	jS = 0
	WB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	WC = *(*int32)(unsafe.Add(a, uint32(WA)+uint32(_consts[163])))
	WD = m.Env.PyDict_SetItem(m, WB, WC, cn)
	a = m.M
	if WD < jS {
		B = jS
		C = d8
		D = d7
		goto h
	}
	yT = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < yT {
		goto dL
	}
	yU = yT + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = yU
	if yU != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
dL:
	WE = m.G1
	WF = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = WF
	d9 = 1
	co = Fn3484(m, b+64, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = co
	if co == 0 {
		goto dM
	}
	WG = m.G1
	WH = *(*int32)(unsafe.Add(a, uint32(WG)+uint32(_consts[192])))
	bY = Fn3481(m, WH)
	a = m.M
	if bY == 0 {
		goto dM
	}
	jT = 0
	cp = m.Env.PyList_New(m, jT)
	a = m.M
	if cp != 0 {
		goto h1
	}
	Dp = bY
	Dq = jT
h2:
	c = Dp
	d = Dq
	e = 0
	f = 1356
	g = d9
	goto a
dM:
	Dp = 0
	Dq = jS
	goto h2
h1:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = co
	WI = m.G1
	WJ = *(*int32)(unsafe.Add(a, uint32(WI)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = WJ
	cq = m.Env.PyTuple_FromArray(m, b+64, int32(4))
	a = m.M
	if cq == 0 {
		c = bY
		d = jT
		e = cp
		f = 1356
		g = d9
		goto a
	}
	yV = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < yV {
		goto dN
	}
	yW = yV + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = yW
	if yW != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	yX = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < yX {
		goto dO
	}
	yY = yX + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = yY
	if yY != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
dO:
	yZ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < yZ {
		goto dP
	}
	y0 = yZ + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = y0
	if y0 != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
dP:
	WK = m.G1
	WL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	WM = *(*int32)(unsafe.Add(a, uint32(WK)+uint32(_consts[169])))
	WN = m.Env.PyDict_SetItem(m, WL, WM, cq)
	a = m.M
	if !(0 <= WN) {
		y1 = 0
		c = y1
		d = cq
		e = y1
		f = d8
		g = d9
		goto a
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < y2 {
		goto dQ
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = y3
	if y3 != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
dQ:
	y4 = 0
	y5 = m.G1
	WO = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[2])))
	WP = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[199])))
	WQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	WR = m.Env.PyDict_SetItem(m, WO, WP, WQ)
	a = m.M
	if !(y4 <= WR) {
		u = y4
		v = 1354
		w = d9
		goto f
	}
	jU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	y6 = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < y6 {
		goto dR
	}
	y7 = y6 + -1
	*(*int32)(unsafe.Add(a, uint32(jU))) = y7
	if y7 != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, jU)
	a = m.M
dR:
	y8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y8
	WS = m.G1
	WT = *(*int32)(unsafe.Add(a, uint32(WS)+uint32(_consts[21])))
	a5 = Fn3481(m, WT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	y9 = 1
	if a5 == 0 {
		o = y8
		p = 0
		q = 1359
		r = y9
		goto d
	}
	WU = m.G11
	if a5 == WU {
		goto dS
	}
	WV = m.G12
	if a5 == WV {
		goto dS
	}
	WW = m.G5
	if a5 != WW {
		goto h3
	}
dS:
	WX = m.G11
	fv = a5
	zc = base.B2i32(a5 != WX)
h4:
	zd = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < zd {
		goto dT
	}
	ze = zd + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = ze
	if ze != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
dT:
	zf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zf
	if zc != 0 {
		goto N
	}
	zg = m.G1
	WZ = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = WZ
	W0 = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W0
	zh = Fn3484(m, b+64, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zh
	if zh != 0 {
		goto h5
	}
	o = zf
	p = 0
	q = 1360
	r = y9
	goto d
h3:
	za = 0
	zb = m.Env.PyObject_IsTrue(m, a5)
	a = m.M
	if !(za <= zb) {
		u = za
		v = 1359
		w = 1
		goto f
	}
	WY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fv = WY
	zc = base.B2i32(zb == 0)
	goto h4
N:
	ec = 1
	zv = 1363
	fw = 0
	Xb = m.G1
	Xc = *(*int32)(unsafe.Add(a, uint32(Xb)+uint32(_consts[23])))
	ak = Fn3481(m, Xc)
	a = m.M
	if ak == fw {
		B = fw
		C = zv
		D = ec
		goto h
	}
	Xd = m.G11
	if ak == Xd {
		goto dU
	}
	Xe = m.G12
	if ak == Xe {
		goto dU
	}
	Xf = m.G5
	if ak != Xf {
		goto h6
	}
dU:
	Xg = m.G11
	zx = base.B2i32(ak == Xg)
h7:
	zy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < zy {
		goto dV
	}
	zz = zy + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = zz
	if zz != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
dV:
	if zx == 0 {
		goto dW
	}
	zA = m.G1
	Xh = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Xh
	Xi = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Xi
	jW = 1364
	a6 = Fn3484(m, b+64, 2)
	a = m.M
	if a6 == 0 {
		B = fw
		C = jW
		D = ec
		goto h
	}
	Xj = m.G1
	Xk = *(*int32)(unsafe.Add(a, uint32(Xj)+uint32(_consts[195])))
	b1 = Fn3481(m, Xk)
	a = m.M
	if b1 == 0 {
		Dl = a6
		Dm = fw
		Dn = jW
		Do = ec
		goto dX
	}
	zB = 0
	ct = m.Env.PyList_New(m, zB)
	a = m.M
	if ct == zB {
		kI = a6
		kJ = b1
		kK = jW
		kL = ec
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	Xl = m.G1
	Xm = *(*int32)(unsafe.Add(a, uint32(Xl)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Xm
	zC = m.Env.PyTuple_FromArray(m, b+64, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zC
	if zC != 0 {
		goto h8
	}
	W = a6
	X = ct
	Y = b1
	aI = 1364
	aJ = 1
	goto n
h5:
	ea = 1
	eb = 1360
	W1 = m.G1
	W2 = *(*int32)(unsafe.Add(a, uint32(W1)+uint32(_consts[195])))
	bZ = Fn3481(m, W2)
	a = m.M
	if bZ == 0 {
		cD = eb
		cE = ea
		goto s
	}
	zi = 0
	cr = m.Env.PyList_New(m, zi)
	a = m.M
	if cr == zi {
		B = bZ
		C = eb
		D = ea
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bZ
	W3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W3
	W4 = m.G1
	W5 = *(*int32)(unsafe.Add(a, uint32(W4)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W5
	b0 = m.Env.PyTuple_FromArray(m, b+64, int32(4))
	a = m.M
	if b0 == 0 {
		c = 0
		d = bZ
		e = cr
		f = eb
		g = ea
		goto a
	}
	jV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zj = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < zj {
		goto dY
	}
	zk = zj + -1
	*(*int32)(unsafe.Add(a, uint32(jV))) = zk
	if zk != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, jV)
	a = m.M
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	zl = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < zl {
		goto dZ
	}
	zm = zl + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = zm
	if zm != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
dZ:
	zn = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < zn {
		goto d0
	}
	zo = zn + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = zo
	if zo != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
d0:
	W6 = m.G1
	W7 = *(*int32)(unsafe.Add(a, uint32(W6)+uint32(_consts[199])))
	cs = Fn3481(m, W7)
	a = m.M
	if cs == 0 {
		zp = 0
		c = b0
		d = zp
		e = zp
		f = eb
		g = ea
		goto a
	}
	zq = 0
	W8 = m.G1
	W9 = *(*int32)(unsafe.Add(a, uint32(W8)+uint32(_consts[167])))
	Xa = m.Env.PyObject_SetItem(m, cs, W9, b0)
	a = m.M
	if !(zq <= Xa) {
		c = b0
		d = zq
		e = cs
		f = eb
		g = ea
		goto a
	}
	zr = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < zr {
		goto d1
	}
	zs = zr + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = zs
	if zs != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
d1:
	zt = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < zt {
		goto N
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = zu
	if zu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	goto N
h6:
	zw = m.Env.PyObject_IsTrue(m, ak)
	a = m.M
	if 0 <= zw {
		zx = zw
		goto h7
	}
	ew = ak
	ex = zv
	ey = ec
	goto t
dX:
	c = Dl
	d = Dm
	e = 0
	f = Dn
	g = Do
	goto a
dW:
	Xt = m.G1
	Xu = *(*int32)(unsafe.Add(a, uint32(Xt)+uint32(_consts[25])))
	a7 = Fn3481(m, Xu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	zQ = 1
	if a7 != 0 {
		goto h9
	}
	Di = 1367
	Dj = zQ
ia:
	Dk = 0
	o = Dk
	p = Dk
	q = Di
	r = Dj
	goto d
h8:
	zD = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < zD {
		goto d2
	}
	zE = zD + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = zE
	if zE != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
d2:
	zF = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < zF {
		goto d3
	}
	zG = zF + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = zG
	if zG != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
d3:
	zH = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < zH {
		goto d4
	}
	zI = zH + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = zI
	if zI != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
d4:
	zJ = 1
	zK = 1364
	Xn = m.G1
	Xo = *(*int32)(unsafe.Add(a, uint32(Xn)+uint32(_consts[199])))
	cu = Fn3481(m, Xo)
	a = m.M
	if cu == 0 {
		cD = zK
		cE = zJ
		goto s
	}
	Xp = m.G1
	Xq = *(*int32)(unsafe.Add(a, uint32(Xp)+uint32(_consts[172])))
	Xr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Xs = m.Env.PyObject_SetItem(m, cu, Xq, Xr)
	a = m.M
	if !(0 <= Xs) {
		zL = 0
		c = zL
		d = cu
		e = zL
		f = zK
		g = zJ
		goto a
	}
	zM = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < zM {
		goto d5
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = zN
	if zN != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
d5:
	jX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zO = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < zO {
		goto d6
	}
	zP = zO + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = zP
	if zP != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto dW
h9:
	Xv = m.G11
	if a7 == Xv {
		goto d7
	}
	Xw = m.G12
	if a7 == Xw {
		goto d7
	}
	Xx = m.G5
	if a7 != Xx {
		goto ib
	}
d7:
	Xy = m.G11
	fx = a7
	zT = base.B2i32(a7 != Xy)
ic:
	zU = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < zU {
		goto d8
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = zV
	if zV != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
d8:
	zW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zW
	if zT != 0 {
		goto O
	}
	zX = m.G1
	XA = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = XA
	XB = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = XB
	zY = Fn3484(m, b+64, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zY
	if zY != 0 {
		goto id
	}
	o = zW
	p = 0
	q = 1368
	r = zQ
	goto d
ib:
	zR = 0
	zS = m.Env.PyObject_IsTrue(m, a7)
	a = m.M
	if !(zR <= zS) {
		u = zR
		v = 1367
		w = 1
		goto f
	}
	Xz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fx = Xz
	zT = base.B2i32(zS == 0)
	goto ic
O:
	ef = 1
	Ac = 1371
	fy = 0
	XM = m.G1
	XN = *(*int32)(unsafe.Add(a, uint32(XM)+uint32(_consts[28])))
	al = Fn3481(m, XN)
	a = m.M
	if al == fy {
		B = fy
		C = Ac
		D = ef
		goto h
	}
	XO = m.G11
	if al == XO {
		goto d9
	}
	XP = m.G12
	if al == XP {
		goto d9
	}
	XQ = m.G5
	if al != XQ {
		goto ie
	}
d9:
	XR = m.G11
	Ae = base.B2i32(al == XR)
ig:
	Af = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < Af {
		goto ea
	}
	Ag = Af + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = Ag
	if Ag != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ea:
	if Ae == 0 {
		goto eb
	}
	Ah = m.G1
	XS = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = XS
	XT = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = XT
	jZ = 1372
	a8 = Fn3484(m, b+64, 2)
	a = m.M
	if a8 == 0 {
		B = fy
		C = jZ
		D = ef
		goto h
	}
	XU = m.G1
	XV = *(*int32)(unsafe.Add(a, uint32(XU)+uint32(_consts[195])))
	b4 = Fn3481(m, XV)
	a = m.M
	if b4 == 0 {
		Dl = a8
		Dm = fy
		Dn = jZ
		Do = ef
		goto dX
	}
	Ai = 0
	cx = m.Env.PyList_New(m, Ai)
	a = m.M
	if cx == Ai {
		kI = a8
		kJ = b4
		kK = jZ
		kL = ef
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	XW = m.G1
	XX = *(*int32)(unsafe.Add(a, uint32(XW)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = XX
	Aj = m.Env.PyTuple_FromArray(m, b+64, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Aj
	if Aj != 0 {
		goto ih
	}
	W = a8
	X = cx
	Y = b4
	aI = 1372
	aJ = 1
	goto n
id:
	ed = 1
	ee = 1368
	XC = m.G1
	XD = *(*int32)(unsafe.Add(a, uint32(XC)+uint32(_consts[195])))
	b2 = Fn3481(m, XD)
	a = m.M
	if b2 == 0 {
		cD = ee
		cE = ed
		goto s
	}
	zZ = 0
	cv = m.Env.PyList_New(m, zZ)
	a = m.M
	if cv == zZ {
		B = b2
		C = ee
		D = ed
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	XE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = XE
	XF = m.G1
	XG = *(*int32)(unsafe.Add(a, uint32(XF)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = XG
	b3 = m.Env.PyTuple_FromArray(m, b+64, int32(4))
	a = m.M
	if b3 == 0 {
		c = 0
		d = b2
		e = cv
		f = ee
		g = ed
		goto a
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	z0 = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < z0 {
		goto ec
	}
	z1 = z0 + -1
	*(*int32)(unsafe.Add(a, uint32(jY))) = z1
	if z1 != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, jY)
	a = m.M
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	z2 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < z2 {
		goto ed
	}
	z3 = z2 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = z3
	if z3 != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ed:
	z4 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < z4 {
		goto ee
	}
	z5 = z4 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = z5
	if z5 != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
ee:
	XH = m.G1
	XI = *(*int32)(unsafe.Add(a, uint32(XH)+uint32(_consts[199])))
	cw = Fn3481(m, XI)
	a = m.M
	if cw == 0 {
		z6 = 0
		c = b3
		d = z6
		e = z6
		f = ee
		g = ed
		goto a
	}
	z7 = 0
	XJ = m.G1
	XK = *(*int32)(unsafe.Add(a, uint32(XJ)+uint32(_consts[175])))
	XL = m.Env.PyObject_SetItem(m, cw, XK, b3)
	a = m.M
	if !(z7 <= XL) {
		c = b3
		d = z7
		e = cw
		f = ee
		g = ed
		goto a
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < z8 {
		goto ef
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = z9
	if z9 != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ef:
	Aa = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < Aa {
		goto O
	}
	Ab = Aa + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = Ab
	if Ab != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	goto O
ie:
	Ad = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	if 0 <= Ad {
		Ae = Ad
		goto ig
	}
	ew = al
	ex = Ac
	ey = ef
	goto t
eb:
	Ax = 0
	eg = m.G1
	X4 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[208])))
	X5 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[73])))
	X6 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[2])))
	X7 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[209])))
	j1 = Fn3489(m, eg+645136, X4, Ax, X5, X6, X7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j1
	if j1 != 0 {
		goto ii
	}
	s = Ax
	t = 1375
	goto e
ih:
	Ak = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Ak {
		goto eg
	}
	Al = Ak + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = Al
	if Al != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
eg:
	Am = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < Am {
		goto eh
	}
	An = Am + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = An
	if An != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
eh:
	Ao = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < Ao {
		goto ei
	}
	Ap = Ao + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = Ap
	if Ap != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ei:
	Aq = 1
	Ar = 1372
	XY = m.G1
	XZ = *(*int32)(unsafe.Add(a, uint32(XY)+uint32(_consts[199])))
	cy = Fn3481(m, XZ)
	a = m.M
	if cy == 0 {
		cD = Ar
		cE = Aq
		goto s
	}
	X0 = m.G1
	X1 = *(*int32)(unsafe.Add(a, uint32(X0)+uint32(_consts[179])))
	X2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X3 = m.Env.PyObject_SetItem(m, cy, X1, X2)
	a = m.M
	if !(0 <= X3) {
		As = 0
		c = As
		d = cy
		e = As
		f = Ar
		g = Aq
		goto a
	}
	At = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < At {
		goto ej
	}
	Au = At + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = Au
	if Au != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ej:
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Av = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < Av {
		goto ek
	}
	Aw = Av + -1
	*(*int32)(unsafe.Add(a, uint32(j0))) = Aw
	if Aw != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, j0)
	a = m.M
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto eb
ii:
	X8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j1)
	a = m.M
	Ay = 0
	Az = m.G1
	X9 = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[2])))
	Ya = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[208])))
	Yb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Yc = m.Env.PyDict_SetItem(m, X9, Ya, Yb)
	a = m.M
	if !(Ay <= Yc) {
		u = Ay
		v = 1375
		w = 1
		goto f
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	AA = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < AA {
		goto el
	}
	AB = AA + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = AB
	if AB != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
el:
	AC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = AC
	j3 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j3
	if j3 == 0 {
		s = AC
		t = 1382
		goto e
	}
	a9 = 1
	j4 = 1382
	Yd = m.G1
	Ye = *(*int32)(unsafe.Add(a, uint32(Yd)+uint32(_consts[194])))
	Yf = m.G5
	Yg = m.Env.PyDict_SetItem(m, j3, Ye, Yf)
	a = m.M
	if Yg < 0 {
		h = j4
		i = a9
		goto b
	}
	eh = m.G1
	Yh = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[66])))
	AD = 0
	Yi = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[73])))
	Yj = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[2])))
	Yk = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[210])))
	aD = Fn3489(m, eh+645152, Yh, AD, Yi, Yj, Yk)
	a = m.M
	if aD == AD {
		h = j4
		i = a9
		goto b
	}
	Yl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	Ym = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(Ym)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(aD)+64)) = j5
	AE = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < AE {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(j5))) = AE + 1
ij:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aD)+68)) = j6
	AF = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < AF {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(j6))) = AF + 1
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	AG = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < AG {
		goto ao
	}
	AH = AG + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = AH
	if AH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
ao:
	AI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = AI
	AJ = m.G1
	Yn = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[2])))
	Yo = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[66])))
	Yp = m.Env.PyDict_SetItem(m, Yn, Yo, aD)
	a = m.M
	if !(AI <= Yp) {
		AK = 0
		c = AK
		d = aD
		e = AK
		f = j4
		g = a9
		goto a
	}
	AL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < AL {
		goto em
	}
	AM = AL + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = AM
	if AM != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
em:
	AN = 1431
	cz = 0
	Yq = m.G1
	Yr = *(*int32)(unsafe.Add(a, uint32(Yq)+uint32(_consts[14])))
	cA = Fn3481(m, Yr)
	a = m.M
	if cA == cz {
		G = cz
		H = AN
		I = a9
		goto j
	}
	Ys = m.G1
	Yt = *(*int32)(unsafe.Add(a, uint32(Ys)+uint32(_consts[212])))
	AO = m.Env.PyObject_HasAttrWithError(m, cA, Yt)
	a = m.M
	if AO == -1 {
		c = 0
		d = cA
		e = cz
		f = AN
		g = a9
		goto a
	}
	AP = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < AP {
		goto en
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = AQ
	if AQ != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
en:
	if AO == 0 {
		goto ik
	}
	AR = 1433
	Yu = m.G1
	Yv = *(*int32)(unsafe.Add(a, uint32(Yu)+uint32(_consts[72])))
	cB = Fn3481(m, Yv)
	a = m.M
	if cB == 0 {
		G = cz
		H = AR
		I = a9
		goto j
	}
	Yw = m.G1
	Yx = *(*int32)(unsafe.Add(a, uint32(Yw)+uint32(_consts[213])))
	Yy = Fn3493(m, cB, Yx)
	a = m.M
	if Yy != -1 {
		goto il
	}
	c = 0
	d = cB
	e = cz
	f = AR
	g = a9
	goto a
P:
	o = fB
	p = 0
	q = fC
	r = 1
	goto d
eo:
	ku = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ku
	if ku != 0 {
		goto im
	}
	cF = 1467
	goto r
v:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto eo
ep:
	m.Env.X_Py_Dealloc(m, Cd)
	a = m.M
	goto v
ik:
	Zl = m.G1
	Zm = *(*int32)(unsafe.Add(a, uint32(Zl)+uint32(_consts[31])))
	bd = Fn3481(m, Zm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	BO = 1
	if bd != 0 {
		goto in
	}
	Di = 1451
	Dj = BO
	goto ia
il:
	AS = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < AS {
		goto eq
	}
	AT = AS + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = AT
	if AT != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
eq:
	Yz = m.G1
	YA = *(*int32)(unsafe.Add(a, uint32(Yz)+uint32(_consts[18])))
	ba = Fn3481(m, YA)
	a = m.M
	if ba == 0 {
		u = cz
		v = 1434
		w = a9
		goto f
	}
	YB = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(YB)+uint32(_consts[214])))
	YC = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	AV = *(*int32)(unsafe.Add(a, uint32(YC)+72))
	if AV == 0 {
		goto io
	}
	YD = m.T0[AV].(func(*base.Module, int32, int32) int32)(m, ba, AU)
	a = m.M
	j8 = YD
ip:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j8
	if j8 != 0 {
		goto iq
	}
	fB = ba
	fC = 1434
	goto P
io:
	YE = m.Env.PyObject_GetAttr(m, ba, AU)
	a = m.M
	j8 = YE
	goto ip
iq:
	AW = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < AW {
		goto er
	}
	AX = AW + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = AX
	if AX != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
er:
	YF = m.G1
	j9 = 1
	AY = 1434
	YG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	YH = *(*int32)(unsafe.Add(a, uint32(YF)+uint32(_consts[215])))
	AZ = 0
	cC = Fn3494(m, YG, YH, AZ)
	a = m.M
	if cC == AZ {
		h = AY
		i = j9
		goto b
	}
	ka = *(*int32)(unsafe.Add(a, uint32(b)+56))
	A0 = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < A0 {
		goto es
	}
	A1 = A0 + -1
	*(*int32)(unsafe.Add(a, uint32(ka))) = A1
	if A1 != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, ka)
	a = m.M
es:
	A2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A2
	A3 = m.G1
	YI = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[2])))
	YJ = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[216])))
	YK = m.Env.PyDict_SetItem(m, YI, YJ, cC)
	a = m.M
	if !(A2 <= YK) {
		A4 = 0
		c = A4
		d = cC
		e = A4
		f = AY
		g = j9
		goto a
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < A5 {
		goto et
	}
	A6 = A5 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = A6
	if A6 != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
et:
	YL = m.G1
	YM = *(*int32)(unsafe.Add(a, uint32(YL)+uint32(_consts[216])))
	bb = Fn3481(m, YM)
	a = m.M
	if bb == 0 {
		u = 0
		v = 1435
		w = j9
		goto f
	}
	YN = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(YN)+uint32(_consts[217])))
	YO = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	A8 = *(*int32)(unsafe.Add(a, uint32(YO)+72))
	if A8 == 0 {
		goto ir
	}
	YP = m.T0[A8].(func(*base.Module, int32, int32) int32)(m, bb, A7)
	a = m.M
	kb = YP
is:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kb
	if kb != 0 {
		goto it
	}
	fB = bb
	fC = 1435
	goto P
ir:
	YQ = m.Env.PyObject_GetAttr(m, bb, A7)
	a = m.M
	kb = YQ
	goto is
it:
	A9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < A9 {
		goto eu
	}
	Ba = A9 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = Ba
	if Ba != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
eu:
	Bb = m.G1
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[218])))
	Bd = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[219])))
	kc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	YR = *(*int32)(unsafe.Add(a, uint32(kc)+4))
	Be = *(*int32)(unsafe.Add(a, uint32(YR)+76))
	if Be == 0 {
		goto iu
	}
	YS = m.T0[Be].(func(*base.Module, int32, int32, int32) int32)(m, kc, Bd, Bc)
	a = m.M
	Bf = YS
iv:
	Bg = 0
	if Bg <= Bf {
		goto iw
	}
	u = Bg
	v = 1435
	w = 1
	goto f
iu:
	YT = m.Env.PyObject_SetAttr(m, kc, Bd, Bc)
	a = m.M
	Bf = YT
	goto iv
iw:
	kd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Bh = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < Bh {
		goto ev
	}
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(kd))) = Bi
	if Bi != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, kd)
	a = m.M
ev:
	Bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Bj
	YU = m.G1
	YV = *(*int32)(unsafe.Add(a, uint32(YU)+uint32(_consts[216])))
	ei = Fn3481(m, YV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ei
	if ei == 0 {
		s = Bj
		t = 1436
		goto e
	}
	YW = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(YW)+uint32(_consts[220])))
	YX = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	Bl = *(*int32)(unsafe.Add(a, uint32(YX)+72))
	if Bl == 0 {
		goto ix
	}
	YY = m.T0[Bl].(func(*base.Module, int32, int32) int32)(m, ei, Bk)
	a = m.M
	aE = YY
iy:
	ke = 1
	Bm = 1436
	if aE == 0 {
		cD = Bm
		cE = ke
		goto s
	}
	kf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Bn = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < Bn {
		goto ew
	}
	Bo = Bn + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = Bo
	if Bo != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, kf)
	a = m.M
ew:
	Bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Bp
	Bq = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[221])))
	Bs = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[219])))
	Y0 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	Bt = *(*int32)(unsafe.Add(a, uint32(Y0)+76))
	if Bt == Bp {
		goto iz
	}
	Y1 = m.T0[Bt].(func(*base.Module, int32, int32, int32) int32)(m, aE, Bs, Br)
	a = m.M
	Bu = Y1
iA:
	if 0 <= Bu {
		goto iB
	}
	Bv = 0
	c = Bv
	d = aE
	e = Bv
	f = Bm
	g = ke
	goto a
ix:
	YZ = m.Env.PyObject_GetAttr(m, ei, Bk)
	a = m.M
	aE = YZ
	goto iy
iz:
	Y2 = m.Env.PyObject_SetAttr(m, aE, Bs, Br)
	a = m.M
	Bu = Y2
	goto iA
iB:
	Bw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < Bw {
		goto ex
	}
	Bx = Bw + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = Bx
	if Bx != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ex:
	Y3 = m.G1
	Y4 = *(*int32)(unsafe.Add(a, uint32(Y3)+uint32(_consts[216])))
	bc = Fn3481(m, Y4)
	a = m.M
	if bc == 0 {
		u = 0
		v = 1437
		w = ke
		goto f
	}
	Y5 = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(Y5)+uint32(_consts[222])))
	Y6 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	Bz = *(*int32)(unsafe.Add(a, uint32(Y6)+72))
	if Bz == 0 {
		goto iC
	}
	Y7 = m.T0[Bz].(func(*base.Module, int32, int32) int32)(m, bc, By)
	a = m.M
	kg = Y7
iD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kg
	if kg != 0 {
		goto iE
	}
	fB = bc
	fC = 1437
	goto P
iC:
	Y8 = m.Env.PyObject_GetAttr(m, bc, By)
	a = m.M
	kg = Y8
	goto iD
iE:
	BA = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < BA {
		goto ey
	}
	BB = BA + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = BB
	if BB != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ey:
	BC = m.G1
	BD = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[223])))
	BE = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[219])))
	kh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Y9 = *(*int32)(unsafe.Add(a, uint32(kh)+4))
	BF = *(*int32)(unsafe.Add(a, uint32(Y9)+76))
	if BF == 0 {
		goto iF
	}
	Za = m.T0[BF].(func(*base.Module, int32, int32, int32) int32)(m, kh, BE, BD)
	a = m.M
	BG = Za
iG:
	BH = 0
	if BH <= BG {
		goto iH
	}
	u = BH
	v = 1437
	w = 1
	goto f
iF:
	Zb = m.Env.PyObject_SetAttr(m, kh, BE, BD)
	a = m.M
	BG = Zb
	goto iG
iH:
	ki = *(*int32)(unsafe.Add(a, uint32(b)+56))
	BI = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < BI {
		goto ez
	}
	BJ = BI + -1
	*(*int32)(unsafe.Add(a, uint32(ki))) = BJ
	if BJ != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, ki)
	a = m.M
ez:
	kj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kj
	ej = m.G1
	Zc = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[213])))
	Zd = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[73])))
	Ze = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[2])))
	Zf = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[224])))
	kk = Fn3489(m, ej+645168, Zc, kj, Zd, Ze, Zf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kk
	if kk == 0 {
		s = kj
		t = 1439
		goto e
	}
	Zg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kk)
	a = m.M
	BK = 0
	BL = m.G1
	Zh = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[2])))
	Zi = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[213])))
	Zj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Zk = m.Env.PyDict_SetItem(m, Zh, Zi, Zj)
	a = m.M
	if !(BK <= Zk) {
		u = BK
		v = 1439
		w = 1
		goto f
	}
	kl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	BM = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < BM {
		goto v
	}
	BN = BM + -1
	*(*int32)(unsafe.Add(a, uint32(kl))) = BN
	if BN == 0 {
		Cd = kl
		goto ep
	}
	goto v
in:
	Zn = m.G11
	if bd == Zn {
		goto eA
	}
	Zo = m.G12
	if bd == Zo {
		goto eA
	}
	Zp = m.G5
	if bd != Zp {
		goto iI
	}
eA:
	Zq = m.G11
	fz = bd
	BR = base.B2i32(bd != Zq)
iJ:
	BS = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < BS {
		goto eB
	}
	BT = BS + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = BT
	if BT != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
eB:
	BU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = BU
	if BR != 0 {
		goto eo
	}
	Zs = m.G1
	Zt = *(*int32)(unsafe.Add(a, uint32(Zs)+uint32(_consts[72])))
	km = Fn3481(m, Zt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = km
	if km != 0 {
		goto iK
	}
	o = BU
	p = 0
	q = 1453
	r = BO
	goto d
iI:
	BP = 0
	BQ = m.Env.PyObject_IsTrue(m, bd)
	a = m.M
	if !(BP <= BQ) {
		u = BP
		v = 1451
		w = 1
		goto f
	}
	Zr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fz = Zr
	BR = base.B2i32(BQ == 0)
	goto iJ
iK:
	Zu = m.G1
	Zv = *(*int32)(unsafe.Add(a, uint32(Zu)+uint32(_consts[213])))
	Zw = Fn3493(m, km, Zv)
	a = m.M
	if Zw == -1 {
		u = 0
		v = 1453
		w = 1
		goto f
	}
	kn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	BV = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < BV {
		goto eC
	}
	BW = BV + -1
	*(*int32)(unsafe.Add(a, uint32(kn))) = BW
	if BW != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, kn)
	a = m.M
eC:
	BX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = BX
	Zx = m.G1
	Zy = *(*int32)(unsafe.Add(a, uint32(Zx)+uint32(_consts[18])))
	ek = Fn3481(m, Zy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ek
	if ek == 0 {
		s = BX
		t = 1454
		goto e
	}
	Zz = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(Zz)+uint32(_consts[214])))
	ZA = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	BZ = *(*int32)(unsafe.Add(a, uint32(ZA)+72))
	if BZ == 0 {
		goto iL
	}
	ZB = m.T0[BZ].(func(*base.Module, int32, int32) int32)(m, ek, BY)
	a = m.M
	b5 = ZB
iM:
	if b5 != 0 {
		goto iN
	}
	u = 0
	v = 1454
	w = 1
	goto f
iL:
	ZC = m.Env.PyObject_GetAttr(m, ek, BY)
	a = m.M
	b5 = ZC
	goto iM
iN:
	ko = *(*int32)(unsafe.Add(a, uint32(b)+56))
	B0 = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < B0 {
		goto eD
	}
	B1 = B0 + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = B1
	if B1 != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, ko)
	a = m.M
eD:
	kp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kp
	ZD = m.G1
	ZE = *(*int32)(unsafe.Add(a, uint32(ZD)+uint32(_consts[215])))
	B2 = Fn3494(m, b5, ZE, kp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B2
	if B2 == 0 {
		o = b5
		p = kp
		q = 1454
		r = 1
		goto d
	}
	B3 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < B3 {
		goto eE
	}
	B4 = B3 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = B4
	if B4 != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
eE:
	B5 = 0
	B6 = m.G1
	ZF = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[2])))
	ZG = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[216])))
	ZH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ZI = m.Env.PyDict_SetItem(m, ZF, ZG, ZH)
	a = m.M
	if !(B5 <= ZI) {
		u = B5
		v = 1454
		w = 1
		goto f
	}
	kq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	B7 = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < B7 {
		goto eF
	}
	B8 = B7 + -1
	*(*int32)(unsafe.Add(a, uint32(kq))) = B8
	if B8 != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, kq)
	a = m.M
eF:
	kr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kr
	el = m.G1
	ZJ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[213])))
	ZK = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[73])))
	ZL = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[2])))
	ZM = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[225])))
	ks = Fn3489(m, el+645184, ZJ, kr, ZK, ZL, ZM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ks
	if ks == 0 {
		s = kr
		t = 1456
		goto e
	}
	ZN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ks)
	a = m.M
	B9 = 0
	Ca = m.G1
	ZO = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[2])))
	ZP = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[213])))
	ZQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ZR = m.Env.PyDict_SetItem(m, ZO, ZP, ZQ)
	a = m.M
	if !(B9 <= ZR) {
		u = B9
		v = 1456
		w = 1
		goto f
	}
	kt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Cb = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < Cb {
		goto v
	}
	Cc = Cb + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = Cc
	if Cc != 0 {
		goto v
	}
	Cd = kt
	goto ep
im:
	U = 1
	fA = 1467
	ZS = m.G1
	ZT = *(*int32)(unsafe.Add(a, uint32(ZS)+uint32(_consts[138])))
	ZU = m.G5
	ZV = m.Env.PyDict_SetItem(m, ku, ZT, ZU)
	a = m.M
	if ZV < 0 {
		h = fA
		i = U
		goto b
	}
	ZW = m.G1
	ZX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ZY = *(*int32)(unsafe.Add(a, uint32(ZW)+uint32(_consts[101])))
	ZZ = m.G11
	Z0 = m.Env.PyDict_SetItem(m, ZX, ZY, ZZ)
	a = m.M
	if Z0 < 0 {
		h = fA
		i = U
		goto b
	}
	em = m.G1
	Z1 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[68])))
	Ce = 0
	Z2 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[73])))
	Z3 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[2])))
	Z4 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[226])))
	aF = Fn3489(m, em+645200, Z1, Ce, Z2, Z3, Z4)
	a = m.M
	if aF == Ce {
		h = fA
		i = U
		goto b
	}
	Z5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	Z6 = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(Z6)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(aF)+64)) = kv
	Cf = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < Cf {
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(kv))) = Cf + 1
iO:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aF)+68)) = kw
	Cg = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < Cg {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(kw))) = Cg + 1
	kx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ch = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < Ch {
		goto ap
	}
	Ci = Ch + -1
	*(*int32)(unsafe.Add(a, uint32(kx))) = Ci
	if Ci != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, kx)
	a = m.M
ap:
	Cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Cj
	Ck = m.G1
	Z7 = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[2])))
	Z8 = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[68])))
	Z9 = m.Env.PyDict_SetItem(m, Z7, Z8, aF)
	a = m.M
	if !(Cj <= Z9) {
		Cl = 0
		c = Cl
		d = aF
		e = Cl
		f = fA
		g = U
		goto a
	}
	Cm = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < Cm {
		goto eG
	}
	Cn = Cm + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = Cn
	if Cn != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
eG:
	Co = 1507
	en = m.G1
	aaa = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[70])))
	Cp = 0
	aab = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[73])))
	aac = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[2])))
	aad = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[227])))
	be = Fn3489(m, en+645216, aaa, Cp, aab, aac, aad)
	a = m.M
	if be == Cp {
		h = Co
		i = U
		goto b
	}
	aae = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	aaf = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(aaf)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(be)+64)) = ky
	Cq = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < Cq {
		goto iP
	}
	*(*int32)(unsafe.Add(a, uint32(ky))) = Cq + 1
iP:
	Cr = m.G1
	aag = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[2])))
	aah = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[70])))
	aai = m.Env.PyDict_SetItem(m, aag, aah, be)
	a = m.M
	if !(0 <= aai) {
		Cs = 0
		c = Cs
		d = be
		e = Cs
		f = Co
		g = U
		goto a
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Ct {
		goto eH
	}
	Cu = Ct + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = Cu
	if Cu != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
eH:
	Cv = 1556
	eo = m.G1
	aaj = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[229])))
	Cw = 0
	aak = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[73])))
	aal = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[2])))
	aam = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[230])))
	b6 = Fn3489(m, eo+645232, aaj, Cw, aak, aal, aam)
	a = m.M
	if b6 == Cw {
		h = Cv
		i = U
		goto b
	}
	aan = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	Cx = m.G1
	aao = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[2])))
	aap = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[229])))
	aaq = m.Env.PyDict_SetItem(m, aao, aap, b6)
	a = m.M
	if !(0 <= aaq) {
		Cy = 0
		c = Cy
		d = b6
		e = Cy
		f = Cv
		g = U
		goto a
	}
	Cz = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Cz {
		goto eI
	}
	CA = Cz + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = CA
	if CA != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
eI:
	CB = 1561
	ep = m.G1
	aar = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[231])))
	CC = 0
	aas = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[73])))
	aat = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[2])))
	aau = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[232])))
	b7 = Fn3489(m, ep+645248, aar, CC, aas, aat, aau)
	a = m.M
	if b7 == CC {
		h = CB
		i = U
		goto b
	}
	aav = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	CD = m.G1
	aaw = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[2])))
	aax = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[231])))
	aay = m.Env.PyDict_SetItem(m, aaw, aax, b7)
	a = m.M
	if !(0 <= aay) {
		CE = 0
		c = CE
		d = b7
		e = CE
		f = CB
		g = U
		goto a
	}
	CF = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < CF {
		goto eJ
	}
	CG = CF + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = CG
	if CG != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
eJ:
	CH = 1571
	eq = m.G1
	aaz = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[69])))
	CI = 0
	aaA = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[73])))
	aaB = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[2])))
	aaC = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[233])))
	N = Fn3489(m, eq+645264, aaz, CI, aaA, aaB, aaC)
	a = m.M
	if N == CI {
		h = CH
		i = U
		goto b
	}
	aaD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	aaE = m.G1
	aaF = *(*int32)(unsafe.Add(a, uint32(aaE)+uint32(_consts[92])))
	CJ = 0
	CK = m.Env.PyObject_CallObject(m, aaF, CJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+56)) = CK
	if CK == CJ {
		kM = N
		kN = CH
		kO = U
		goto aj
	}
	aaG = m.G1
	aaH = *(*int32)(unsafe.Add(a, uint32(aaG)+uint32(_consts[14])))
	er = Fn3481(m, aaH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = er
	if er == 0 {
		fB = N
		fC = 1571
		goto P
	}
	aaI = m.G1
	CL = *(*int32)(unsafe.Add(a, uint32(aaI)+uint32(_consts[234])))
	aaJ = *(*int32)(unsafe.Add(a, uint32(er)+4))
	CM = *(*int32)(unsafe.Add(a, uint32(aaJ)+72))
	if CM == 0 {
		goto iQ
	}
	aaK = m.T0[CM].(func(*base.Module, int32, int32) int32)(m, er, CL)
	a = m.M
	bf = aaK
iR:
	if bf != 0 {
		goto iS
	}
	fJ = N
	fK = 1571
	fL = 1
	goto E
iQ:
	aaL = m.Env.PyObject_GetAttr(m, er, CL)
	a = m.M
	bf = aaL
	goto iR
iS:
	kz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	CN = *(*int32)(unsafe.Add(a, uint32(kz)))
	if 1073741823 < CN {
		goto eK
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(kz))) = CO
	if CO != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, kz)
	a = m.M
eK:
	kA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kA
	aaM = m.G1
	aaN = *(*int32)(unsafe.Add(a, uint32(aaM)+uint32(_consts[14])))
	es = Fn3481(m, aaN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = es
	if es == kA {
		Dh = kA
		goto eL
	}
	aaO = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(aaO)+uint32(_consts[235])))
	aaP = *(*int32)(unsafe.Add(a, uint32(es)+4))
	CQ = *(*int32)(unsafe.Add(a, uint32(aaP)+72))
	if CQ == 0 {
		goto iT
	}
	aaQ = m.T0[CQ].(func(*base.Module, int32, int32) int32)(m, es, CP)
	a = m.M
	b8 = aaQ
iU:
	if b8 != 0 {
		goto iV
	}
	CZ = bf
	C0 = 1
iW:
	c = 0
	d = N
	e = CZ
	f = 1571
	g = C0
	goto a
eL:
	W = Dh
	X = N
	Y = bf
	aI = 1571
	aJ = 1
	goto n
iT:
	aaR = m.Env.PyObject_GetAttr(m, es, CP)
	a = m.M
	b8 = aaR
	goto iU
iX:
	C1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < C1 {
		goto eM
	}
	C2 = C1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = C2
	if C2 != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
eM:
	C3 = 1653
	et = m.G1
	aaY = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[236])))
	C4 = 0
	aaZ = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[73])))
	aa0 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[2])))
	aa1 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[237])))
	b9 = Fn3489(m, et+645280, aaY, C4, aaZ, aa0, aa1)
	a = m.M
	if b9 == C4 {
		h = C3
		i = kE
		goto b
	}
	aa2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	C5 = m.G1
	aa3 = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[2])))
	aa4 = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[236])))
	aa5 = m.Env.PyDict_SetItem(m, aa3, aa4, b9)
	a = m.M
	if 0 <= aa5 {
		goto iY
	}
	C6 = 0
	c = C6
	d = b9
	e = C6
	f = C3
	g = kE
	goto a
iV:
	kB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	CR = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < CR {
		goto eN
	}
	CS = CR + -1
	*(*int32)(unsafe.Add(a, uint32(kB))) = CS
	if CS != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, kB)
	a = m.M
eN:
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kC
	CT = Fn3495(m, bf, b8, kC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = CT
	if CT == kC {
		Dh = b8
		goto eL
	}
	CU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < CU {
		goto eO
	}
	CV = CU + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = CV
	if CV != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
eO:
	CW = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < CW {
		goto eP
	}
	CX = CW + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = CX
	if CX != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
eP:
	aaS = *(*int32)(unsafe.Add(a, uint32(N)+56))
	aaT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aaS)+8)) = aaT
	aaU = m.G2
	*(*int32)(unsafe.Add(a, uint32(N)+72)) = aaU + 1800
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kD
	kE = 1
	CY = m.G1
	aaV = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[2])))
	aaW = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[69])))
	aaX = m.Env.PyDict_SetItem(m, aaV, aaW, N)
	a = m.M
	if kD <= aaX {
		goto iX
	}
	CZ = kD
	C0 = kE
	goto iW
iY:
	C7 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < C7 {
		goto eQ
	}
	C8 = C7 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = C8
	if C8 != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
eQ:
	ca = m.Env.PyDict_New(m)
	a = m.M
	if ca == 0 {
		fD = 1
		goto H
	}
	C9 = 0
	Da = m.G1
	aa6 = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[238])))
	aa7 = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[239])))
	aa8 = m.Env.PyDict_SetItem(m, ca, aa6, aa7)
	a = m.M
	if aa8 < C9 {
		Df = C9
		goto eR
	}
	Db = 0
	Dc = m.G1
	aa9 = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[2])))
	aba = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[240])))
	abb = m.Env.PyDict_SetItem(m, aa9, aba, ca)
	a = m.M
	if abb < Db {
		Df = Db
		goto eR
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < Dd {
		goto o
	}
	De = Dd + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = De
	if De != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	goto o
eR:
	Dg = 1
	c = 0
	d = ca
	e = Df
	f = Dg
	g = Dg
	goto a
eV:
	abj = m.Env.PyErr_Occurred(m)
	a = m.M
	if abj != 0 {
		goto o
	}
	abk = m.G1
	abl = m.G3
	abm = *(*int32)(unsafe.Add(a, uint32(abl)))
	m.Env.PyErr_SetString(m, abm, abk+36560)
	a = m.M
	goto o
eX:
	D9 = 0
	goto eY
}
func Fn7460(m *base.Module) int32 {
	a := m.M
	var aC, sv, b, aD, gY, gZ, C, g0, sw, sx, sy, g1, g2, g3, g4, sz int32
	var dt, sA, aY, g5, g6, sB, sC, sD, g7, du, g8, ai, sE, g9, sF, ha int32
	var sG, sH, t, cj, hb, hc, hd, he, sI, dv, sJ, aZ, hf, hg, sK, sL int32
	var sM, hh, dw, aj, sN, hi, sO, hj, sP, sQ, aE, hk, hl, hm, sR, sS int32
	var sT, hn, ho, hp, hq, hr, hs, B, ak, ht, hu, sU, dx, sV, a0, hv int32
	var hw, sW, sX, sY, hx, J, sZ, hy, s0, hz, s1, s2, u, hA, ck, hB int32
	var hC, hD, hE, s3, dy, s4, a1, hF, hG, s5, s6, s7, hH, K, s8, hI int32
	var s9, hJ, ta, tb, dz, hK, hL, tc, td, te, tf, hM, hN, dA, hO, hP int32
	var hQ, hR, hS, al, cl, hT, hU, tg, dB, th, a2, hV, hW, ti, tj, tk int32
	var hX, dC, hY, am, L, hZ, h0, tl, dD, tm, a3, h1, h2, tn, to, tp int32
	var h3, dE, h4, aF, D, E, aG, tq, dF, T, tr, h5, a4, h6, cm, h7 int32
	var ts, an, ao, U, h8, tt, dG, tu, a5, h9, ia, tv, tw, tx, ib, dH int32
	var ic, cn, ty, id, tz, ie, tA, tB, dI, co, ig, ih, ii, ij, ik, il int32
	var im, in, io, ip, iq, dJ, ap, tC, tD, tE, tF, cp, ir, is, it, tG int32
	var dK, iu, tH, tI, iv, F, iw, tJ, dL, tK, a6, ix, iy, tL, tM, tN int32
	var iz, N, tO, iA, tP, iB, tQ, tR, cq, dM, iC, iD, tS, aq, tT, a7 int32
	var tU, tV, dN, tW, tX, tY, O, tZ, t0, t1, t2, t3, dO, iE, iF, iG int32
	var t4, a8, dP, iH, iI, iJ, iK, t5, dQ, t6, cr, iL, iM, t7, t8, t9 int32
	var iN, iO, a9, iP, ua, dR, ub, ba, iQ, iR, uc, ud, ue, iS, dS, bb int32
	var dT, uf, ug, dU, bc, iT, iU, dV, dW, dX, iV, iW, V, cs, ct, uh int32
	var ui, iX, iY, iZ, i0, i1, dY, i2, i3, i4, cu, i5, i6, i7, i8, uj int32
	var dZ, uk, bd, i9, ja, ul, um, un, jb, d0, jc, cv, uo, jd, up, je int32
	var uq, ur, d1, jf, d2, jg, jh, d3, us, ut, uu, ji, d4, jj, jk, jl int32
	var uv, d5, uw, be, jm, jn, ux, uy, uz, jo, d6, cw, jp, uA, uB, jq int32
	var uC, uD, uE, d7, d8, jr, js, bf, jt, ju, jv, jw, uF, d9, uG, bg int32
	var jx, jy, uH, uI, uJ, jz, ea, cx, jA, uK, uL, jB, uM, uN, uO, eb int32
	var ec, jC, jD, cy, jE, jF, jG, jH, uP, ed, uQ, bh, jI, jJ, uR, uS int32
	var uT, jK, ee, cz, jL, uU, uV, jM, uW, uX, uY, ef, eg, jN, jO, eh int32
	var jP, jQ, jR, jS, uZ, ei, u0, bi, jT, jU, u1, u2, u3, ej, ek, cA int32
	var jV, u4, u5, jW, u6, u7, u8, el, em, jX, jY, jZ, j0, j1, j2, j3 int32
	var u9, en, va, bj, j4, j5, vb, vc, vd, j6, eo, cB, j7, ve, vf, j8 int32
	var vg, vh, vi, ep, eq, j9, ka, vj, kb, kc, kd, cC, ke, kf, kg, kh int32
	var er, ki, cD, kj, cE, kk, cF, x, y, z, v, w, kl, vk, es, vl int32
	var bk, km, kn, vm, vn, vo, ko, et, kp, kq, vp, vq, vr, eu, kr, ks int32
	var kt, ku, vs, ev, vt, bl, kv, ew, kw, vu, vv, vw, kx, ex, ky, kz int32
	var vx, vy, vz, ey, kA, kB, kC, kD, vA, ez, vB, cG, kE, kF, kG, vC int32
	var vD, vE, kH, kI, kJ, vF, eA, vG, bm, kK, kL, vH, vI, vJ, kM, eB int32
	var kN, kO, vK, vL, vM, vN, eC, kP, kQ, eD, kR, kS, kT, kU, vO, eE int32
	var vP, cH, kV, kW, vQ, vR, vS, kX, kY, kZ, vT, eF, vU, bn, k0, k1 int32
	var vV, vW, vX, k2, eG, k3, k4, vY, vZ, v0, v1, eH, k5, k6, eI, k7 int32
	var k8, k9, la, v2, eJ, v3, cI, lb, lc, v4, v5, v6, ld, le, lf, v7 int32
	var eK, v8, bo, lg, lh, v9, wa, wb, li, eL, lj, lk, wc, wd, we, wf int32
	var eM, ll, lm, eN, ln, lo, lp, lq, wg, eO, wh, bp, lr, ls, wi, wj int32
	var wk, lt, eP, lu, lv, wl, wm, wn, eQ, lw, lx, ly, lz, wo, eR, wp int32
	var bq, lA, lB, lC, wq, wr, ws, lD, eS, lE, lF, wt, wu, wv, eT, lG int32
	var lH, lI, lJ, ww, eU, wx, br, lK, lL, lM, wy, wz, wA, lN, eV, lO int32
	var lP, wB, wC, wD, eW, lQ, lR, lS, lT, wE, eX, wF, bs, lU, lV, lW int32
	var wG, wH, wI, lX, eY, lY, lZ, wJ, wK, wL, eZ, l0, l1, l2, l3, wM int32
	var e0, wN, cJ, l4, l5, l6, wO, wP, wQ, l7, l8, l9, wR, e1, wS, bt int32
	var ma, mb, wT, wU, wV, mc, e2, md, me, wW, wX, wY, wZ, e3, mf, mg int32
	var e4, mh, mi, mj, mk, w0, e5, w1, bu, ml, mm, w2, w3, w4, mn, e6 int32
	var cK, w5, mo, w6, mp, w7, w8, e7, cL, e8, mq, mr, ms, mt, w9, e9 int32
	var xa, bv, mu, mv, xb, xc, xd, mw, fa, mx, my, xe, xf, xg, xh, fb int32
	var mz, mA, fc, mB, mC, fd, mD, xi, fe, xj, bw, mE, mF, xk, xl, xm int32
	var mG, ff, W, xn, xo, fg, aH, mH, mI, fh, fi, mJ, mK, ar, cM, cN int32
	var mL, xp, xq, cO, mM, mN, mO, mP, cP, cQ, xr, mQ, xs, fj, xt, bx int32
	var mR, mS, xu, xv, xw, mT, fk, by, mU, xx, xy, xz, xA, mV, mW, fl int32
	var mX, mY, mZ, m0, xB, fm, xC, bz, m1, m2, xD, xE, xF, m3, P, xG int32
	var xH, bA, bB, m4, m5, fn, fo, m6, m7, X, cR, as, cS, m8, xI, m9 int32
	var na, nb, nc, cT, Y, nd, ne, xJ, xK, xL, nf, ng, fp, nh, ni, cU int32
	var xM, xN, xO, fq, nj, xP, xQ, xR, xS, fr, nk, nl, nm, fs, nn, no int32
	var np, xT, xU, ft, nq, nr, xV, xW, xX, fu, ns, nt, nu, bC, xY, xZ int32
	var bD, x0, nv, x1, nw, x2, x3, fv, fw, nx, ny, nz, x4, nA, fx, x5 int32
	var nB, x6, x7, fy, fz, nC, nD, fA, x8, x9, ya, nE, fB, nF, nG, nH int32
	var yb, yc, fC, yd, ye, yf, yg, fD, nI, nJ, fE, nK, nL, cV, yh, yi int32
	var yj, yk, fF, yl, ym, yn, yo, yp, fG, nM, yq, aI, nN, yr, ys, yt int32
	var nO, nP, yu, nQ, yv, yw, yx, yy, yz, yA, yB, Z, fH, fI, yC, nR int32
	var yD, nS, yE, yF, fJ, nT, nU, fK, yG, yH, yI, nV, fL, nW, nX, bE int32
	var nY, yJ, yK, nZ, fM, yL, yM, bF, fN, yN, yO, aJ, fO, n0, n1, fP int32
	var fQ, fR, n2, n3, cW, bG, cX, yP, yQ, n4, n5, fS, n6, n7, fT, cY int32
	var n8, n9, cZ, yR, yS, bH, oa, yT, ob, yU, oc, yV, yW, fU, fV, od int32
	var oe, fW, yX, yY, fX, of, yZ, y0, y1, y2, fY, og, oh, fZ, oi, oj int32
	var y3, y4, aa, ok, y5, y6, y7, y8, ol, om, y9, c0, on, oo, op, oq int32
	var or, c1, za, zb, ab, zc, zd, f0, bI, os, ot, f1, f2, ou, ov, c2 int32
	var at, c3, c4, ze, zf, zg, ow, ox, zh, zi, zj, aK, oy, zk, zl, zm int32
	var zn, oz, oA, f3, oB, oC, c5, zo, zp, ac, aL, zq, oD, zr, oE, zs int32
	var zt, Q, oF, oG, zu, zv, f4, bJ, oH, oI, f5, f6, oJ, oK, au, c6 int32
	var c7, zw, zx, zy, G, zz, oL, oM, f7, zA, zB, zC, zD, oN, oO, oP int32
	var oQ, oR, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, f8, zE, zF int32
	var zG, aM, o3, zH, zI, zJ, zK, o4, o5, f9, o6, o7, bK, c8, zL, zM int32
	var ad, zN, o8, zO, o9, zP, zQ, ga, pa, pb, zR, zS, bL, gb, zT, zU int32
	var gc, bM, pc, pd, gd, ge, gf, pe, pf, bN, c9, da, zV, zW, zX, zY int32
	var pg, ph, gg, pi, pj, gh, A, db, zZ, z0, bO, gi, z1, pk, z2, pl int32
	var z3, z4, gj, gk, pm, pn, gl, z5, z6, z7, po, gm, pp, pq, z8, z9 int32
	var ae, pr, Aa, Ab, Ac, Ad, ps, pt, Ae, pu, dc, pv, pw, aN, Af, Ag int32
	var s, bP, Ah, px, Ai, py, Aj, Ak, H, pz, pA, pB, pC, pD, Al, Am int32
	var af, An, Ao, bQ, bR, pE, pF, gn, gp, pG, pH, dd, bS, av, de, pI int32
	var bT, pJ, pK, Ap, Aq, Ar, pL, As, At, pM, pN, pO, pP, aw, df, pQ int32
	var Au, Av, ag, Aw, pR, Ax, pS, Ay, Az, gq, pT, pU, dg, pV, pW, AA int32
	var AB, AC, gr, pX, pY, pZ, dh, p0, p1, di, AD, p2, AE, p3, AF, AG int32
	var R, p4, p5, p6, AH, AI, S, AJ, AK, aO, bU, p7, p8, gs, gt, p9 int32
	var qa, ax, dj, bV, dk, bW, qb, qc, gu, AL, AM, AN, qd, AO, AP, qe int32
	var qf, qg, qh, dl, qi, qj, qk, ql, qm, bX, bY, aP, bZ, dm, AQ, AR int32
	var ah, gv, AS, AT, gw, gx, qn, qo, qp, qq, gy, b0, qr, qs, AU, qt int32
	var qu, gz, AV, AW, AX, aQ, qv, AY, AZ, A0, A1, qw, qx, gA, qy, qz int32
	var dn, A2, A3, b1, gB, A4, qA, A5, qB, A6, A7, ay, gC, qC, qD, gD int32
	var A8, A9, qE, qF, qG, qH, gE, Ba, Bb, I, qI, qJ, Bc, Bd, b2, Be int32
	var Bf, Bg, qK, do, Bh, qL, qM, qN, qO, b3, qP, Bi, Bj, Bk, Bl, qQ int32
	var qR, qS, qT, gF, gG, qU, b4, b5, gH, gI, gJ, qV, qW, qX, qY, gK int32
	var qZ, q0, b6, b7, b8, b9, ca, q1, gL, q2, q3, gM, gN, gO, gP, q4 int32
	var q5, q6, Bm, Bn, Bo, g, h, q7, az, aA, q8, gQ, c, d, q9, ra int32
	var rb, aR, aS, aT, aU, rc, rd, re, rf, rg, rh, ri, aV, aW, aX, rj int32
	var rk, rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz int32
	var rA, rB, rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP int32
	var gR, gS, gT, gU, rQ, rR, rS, rT, rU, rV, rW, dp, rX, rY, gV, gW int32
	var gX, rZ, r0, r1, r2, aB, i, j, e, f, k, l, n, o, p, q int32
	var r, dq, r3, r4, r5, r6, dr, r7, r8, ds, r9, sa, sb, sc, sd, cb int32
	var se, cc, cd, ce, cf, cg, ch, ci, sf, sg, sh, si, sj, sk, sl, sm int32
	var sn, so, sp, sq, sr, ss, st, su int32
	aC = 0
	sv = m.G0
	b = sv - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD
	gY = 510
	if aD != 0 {
		goto c9
	}
	gZ = 0
	rZ = aC
	r0 = gY
	r1 = gZ
	r2 = gZ
da:
	aB = 0
	i = rZ
	j = r0
	e = r1
	f = r2
	k = aB
	l = aB
	n = aB
	o = aB
	p = aB
	q = aB
	r = aB
c:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dq == 0 {
		goto p
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < r3 {
		goto p
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = r4
	if r4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r5 {
		goto q
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r6
	if r6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dr == 0 {
		goto r
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < r7 {
		goto r
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = r8
	if r8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
r:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ds == 0 {
		goto s
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < r9 {
		goto s
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = sa
	if sa != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
s:
	if e == 0 {
		goto t
	}
	sb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < sb {
		goto t
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = sc
	if sc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	sd = m.G1
	Fn7350(m, sd+12647, j, sd+2462)
	a = m.M
	cb = i
	se = 0
	cc = k
	cd = l
	ce = n
	cf = o
	cg = p
	ch = q
	ci = r
db:
	if ci == 0 {
		goto u
	}
	sf = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < sf {
		goto u
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = sg
	if sg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
u:
	if ch == 0 {
		goto v
	}
	sh = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < sh {
		goto v
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = si
	if si != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
v:
	if cg == 0 {
		goto w
	}
	sj = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < sj {
		goto w
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = sk
	if sk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
w:
	if cf == 0 {
		goto x
	}
	sl = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < sl {
		goto x
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = sm
	if sm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
x:
	if ce == 0 {
		goto y
	}
	sn = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < sn {
		goto y
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = so
	if so != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
y:
	if cd == 0 {
		goto z
	}
	sp = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < sp {
		goto z
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = sq
	if sq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
z:
	if cc == 0 {
		goto A
	}
	sr = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < sr {
		goto A
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ss
	if ss != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
A:
	if cb == 0 {
		goto B
	}
	st = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < st {
		goto B
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = su
	if su != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
B:
	m.G0 = b + 48
	return se
c9:
	C = 0
	g0 = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[241])))
	sx = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[242])))
	sy = m.Env.PyDict_SetItem(m, sw, sx, aD)
	a = m.M
	if sy < C {
		i = C
		j = gY
		e = C
		f = C
		k = C
		l = C
		n = C
		o = C
		p = C
		q = C
		r = C
		goto c
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g1 {
		goto Z
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = g2
	if g2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Z:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g3
	g4 = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[241])))
	dt = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[243])))
	sA = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, sz, dt, sA)
	a = m.M
	if aY == g3 {
		goto dc
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < g5 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = g5 + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY
	ai = aY
de:
	sE = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[244])))
	sF = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(sF)+72))
	if ha == 0 {
		goto df
	}
	sG = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, ai, g9)
	a = m.M
	t = sG
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	cj = 512
	if t != 0 {
		goto dh
	}
	rX = cj
	rY = 0
di:
	gV = rX
	gW = rY
	gX = 0
aa:
	rZ = 0
	r0 = gV
	r1 = gW
	r2 = gX
	goto da
dc:
	g6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g6 == 0 {
		goto ab
	}
	sB = m.G15
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	sD = m.Env.PyErr_GivenExceptionMatches(m, g6, sC)
	a = m.M
	if sD != 0 {
		goto dj
	}
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g7
	g8 = g7
dk:
	rX = 512
	rY = g8
	goto di
ab:
	du = Fn7352(m, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = du
	if du != 0 {
		ai = du
		goto de
	}
	g8 = 0
	goto dk
dj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
df:
	sH = m.Env.PyObject_GetAttr(m, ai, g9)
	a = m.M
	t = sH
	goto dg
dh:
	hb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hb {
		goto ac
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hc
	if hc != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	hd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hd {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = hd + 1
dl:
	he = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[241])))
	dv = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[245])))
	sJ = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, sI, dv, sJ)
	a = m.M
	if aZ == 0 {
		goto dm
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hf {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hf + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aZ
	aj = aZ
do:
	sN = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[246])))
	sO = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(sO)+72))
	if hj == 0 {
		goto dp
	}
	sP = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, aj, hi)
	a = m.M
	aE = sP
dq:
	if aE == 0 {
		goto ad
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hk {
		goto ae
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hl
	if hl != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ae:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	sR = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	sT = m.Env.PyObject_VectorcallMethod(m, sS, b+12, int32(-2147483646), hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = sT
	hn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hn {
		goto af
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ho
	if ho != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	hp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hp {
		goto ag
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hq
	if hq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ag:
	hr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hr {
		goto ah
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hs
	if hs != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ah:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ak == B {
		i = B
		j = cj
		e = B
		f = B
		k = B
		l = B
		n = B
		o = B
		p = B
		q = B
		r = B
		goto c
	}
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ht
	hu = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[241])))
	dx = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[243])))
	sV = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, sU, dx, sV)
	a = m.M
	if a0 == ht {
		goto dr
	}
	hv = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hv {
		J = a0
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = hv + 1
	J = a0
ai:
	sZ = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[244])))
	s0 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(s0)+72))
	if hz == 0 {
		goto ds
	}
	s1 = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, J, hy)
	a = m.M
	u = s1
dt:
	hA = 0
	ck = 513
	if u != 0 {
		goto du
	}
	gR = hA
	gS = ck
	gT = J
	gU = 0
aj:
	rQ = 0
	rR = gR
	rS = gS
	rT = gT
	rU = gU
	rV = rQ
	rW = rQ
dv:
	dp = 0
	i = rR
	j = rS
	e = rT
	f = rU
	k = rV
	l = rW
	n = dp
	o = dp
	p = dp
	q = dp
	r = ak
	goto c
ad:
	gV = cj
	gW = 0
	gX = t
	goto aa
dm:
	hg = m.Env.PyErr_Occurred(m)
	a = m.M
	if hg == 0 {
		goto ak
	}
	sK = m.G15
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	sM = m.Env.PyErr_GivenExceptionMatches(m, hg, sL)
	a = m.M
	if sM != 0 {
		goto dw
	}
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hh
	gV = cj
	gW = hh
	gX = t
	goto aa
ak:
	dw = Fn7352(m, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dw
	if dw == 0 {
		goto ad
	}
	aj = dw
	goto do
dw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
dp:
	sQ = m.Env.PyObject_GetAttr(m, aj, hi)
	a = m.M
	aE = sQ
	goto dq
al:
	gR = 0
	gS = rN
	gT = rO
	gU = rP
	goto aj
am:
	rM = 0
	rN = 513
	rO = rM
	rP = rM
	goto al
dr:
	hw = m.Env.PyErr_Occurred(m)
	a = m.M
	if hw == 0 {
		goto dx
	}
	sW = m.G15
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	sY = m.Env.PyErr_GivenExceptionMatches(m, hw, sX)
	a = m.M
	if sY == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dx:
	hx = Fn7352(m, dx)
	a = m.M
	if hx == 0 {
		goto am
	}
	J = hx
	goto ai
ds:
	s2 = m.Env.PyObject_GetAttr(m, J, hy)
	a = m.M
	u = s2
	goto dt
du:
	hB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hB {
		goto an
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hC
	if hC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	hD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hD {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = hD + 1
dy:
	hE = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[241])))
	dy = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[245])))
	s4 = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, s3, dy, s4)
	a = m.M
	if a1 == 0 {
		goto dz
	}
	hF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hF {
		K = a1
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = hF + 1
	K = a1
ao:
	s8 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[248])))
	s9 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(s9)+72))
	if hJ == 0 {
		goto dA
	}
	ta = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, K, hI)
	a = m.M
	dz = ta
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dz
	if dz != 0 {
		goto dC
	}
	gR = hA
	gS = ck
	gT = K
	gU = u
	goto aj
ap:
	rN = ck
	rO = 0
	rP = u
	goto al
dz:
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG == 0 {
		goto dD
	}
	s5 = m.G15
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	s7 = m.Env.PyErr_GivenExceptionMatches(m, hG, s6)
	a = m.M
	if s7 == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dD:
	hH = Fn7352(m, dy)
	a = m.M
	if hH == 0 {
		goto ap
	}
	K = hH
	goto ao
dA:
	tb = m.Env.PyObject_GetAttr(m, K, hI)
	a = m.M
	dz = tb
	goto dB
dC:
	hK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hK {
		goto aq
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hL
	if hL != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aq:
	tc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = tc
	td = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	tf = m.Env.PyObject_VectorcallMethod(m, te, b+12, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = tf
	hM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hM {
		goto ar
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hN
	if hN != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	dA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	hO = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < hO {
		goto as
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = hP
	if hP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
as:
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hR {
		goto at
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hS
	if hS != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
at:
	al = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if al == 0 {
		cl = 0
		rR = cl
		rS = ck
		rT = cl
		rU = cl
		rV = cl
		rW = hQ
		goto dv
	}
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hT
	hU = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[241])))
	dB = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[249])))
	th = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, tg, dB, th)
	a = m.M
	if a2 == hT {
		goto dE
	}
	hV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hV {
		L = a2
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = hV + 1
	L = a2
au:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hZ
	h0 = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[241])))
	dD = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[250])))
	tm = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, tl, dD, tm)
	a = m.M
	if a3 == hZ {
		goto dF
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < h1 {
		D = a3
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = h1 + 1
	D = a3
av:
	E = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	tq = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	dF = tq
dG:
	T = *(*int32)(unsafe.Add(a, uint32(dF)))
	if T == 0 {
		goto dH
	}
	tr = m.G5
	if T != tr {
		goto dI
	}
dH:
	h5 = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if h5 != 0 {
		dF = h5
		goto dG
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a4
	an = a4
	ao = a4
	U = a4
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	h8 = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[241])))
	dG = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[245])))
	tu = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, tt, dG, tu)
	a = m.M
	if a5 == 0 {
		goto dK
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < h9 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = h9 + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5
	cn = a5
dM:
	ty = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[251])))
	tz = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(tz)+72))
	if ie == 0 {
		goto dN
	}
	tA = m.T0[ie].(func(*base.Module, int32, int32) int32)(m, cn, id)
	a = m.M
	dI = tA
dO:
	co = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dI == 0 {
		dJ = co
		goto C
	}
	ig = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ig {
		goto aw
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ih
	if ih != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aw:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ii
	if ao == ii {
		goto D
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ij {
		goto D
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ik
	if ik != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
D:
	il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = il
	if an == il {
		goto E
	}
	im = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < im {
		goto E
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = in
	if in != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
E:
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = io
	if U == io {
		goto F
	}
	ip = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ip {
		goto F
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iq
	if iq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	F = dI
dP:
	iw = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[241])))
	dL = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[243])))
	tK = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, tJ, dL, tK)
	a = m.M
	if a6 == 0 {
		goto dQ
	}
	ix = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ix {
		N = a6
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ix + 1
	N = a6
ax:
	tO = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[252])))
	tP = *(*int32)(unsafe.Add(a, uint32(N)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(tP)+72))
	if iB == 0 {
		goto dR
	}
	tQ = m.T0[iB].(func(*base.Module, int32, int32) int32)(m, N, iA)
	a = m.M
	cq = tQ
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cq
	dM = 522
	if cq != 0 {
		goto dT
	}
	aV = dM
	aW = 0
	aX = N
f:
	rj = 0
	rk = aV
	rl = aW
	rm = aX
dU:
	rn = 0
	ro = rj
	rp = rk
	rq = rl
	rr = rm
	rs = rn
	rt = rn
	ru = F
dV:
	rv = ro
	rw = rp
	rx = rq
	ry = rr
	rz = rs
	rA = rt
	rB = ru
	rC = D
dW:
	rD = rv
	rE = rw
	rF = rx
	rG = ry
	rH = rz
	rI = rA
	rJ = rB
	rK = rC
	rL = L
dX:
	i = rD
	j = rE
	e = rF
	f = rG
	k = rH
	l = rI
	n = rJ
	o = rK
	p = rL
	q = al
	r = ak
	goto c
dE:
	hW = m.Env.PyErr_Occurred(m)
	a = m.M
	if hW == 0 {
		goto ay
	}
	ti = m.G15
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	tk = m.Env.PyErr_GivenExceptionMatches(m, hW, tj)
	a = m.M
	if tk != 0 {
		goto dY
	}
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hX
	hY = hX
dZ:
	am = 0
	rD = am
	rE = 514
	rF = hY
	rG = am
	rH = am
	rI = am
	rJ = am
	rK = am
	rL = am
	goto dX
ay:
	dC = Fn7352(m, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dC
	if dC != 0 {
		L = dC
		goto au
	}
	hY = 0
	goto dZ
dY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
dF:
	h2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h2 == 0 {
		goto az
	}
	tn = m.G15
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	tp = m.Env.PyErr_GivenExceptionMatches(m, h2, to)
	a = m.M
	if tp != 0 {
		goto d0
	}
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h3
	h4 = h3
d1:
	aF = 0
	rv = aF
	rw = 515
	rx = h4
	ry = aF
	rz = aF
	rA = aF
	rB = aF
	rC = aF
	goto dW
az:
	dE = Fn7352(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dE
	if dE != 0 {
		D = dE
		goto av
	}
	h4 = 0
	goto d1
d0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	h6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h6 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = h6 + 1
d2:
	cm = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cm
	h7 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < h7 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = h7 + 1
d3:
	ts = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	an = T
	ao = cm
	U = ts
	goto dJ
aA:
	ri = 0
	aV = 522
	aW = ri
	aX = ri
	goto f
aB:
	rh = 0
	aV = rg
	aW = rh
	aX = rh
	goto f
aC:
	rf = 0
	rj = rd
	rk = re
	rl = rf
	rm = rf
	goto dU
aD:
	kl = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[241])))
	es = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[242])))
	vl = *(*int32)(unsafe.Add(a, uint32(es)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, vk, es, vl)
	a = m.M
	if bk == 0 {
		goto d4
	}
	km = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < km {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = km + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bk
	kp = bk
d6:
	kq = 0
	vp = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[246])))
	vr = m.Env.PyObject_SetItem(m, kp, vq, w)
	a = m.M
	if vr < kq {
		ew = kq
		goto G
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kr = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < kr {
		goto aE
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = ks
	if ks != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
aE:
	kt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kt
	ku = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[241])))
	ev = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[242])))
	vt = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, vs, ev, vt)
	a = m.M
	if bl == kt {
		goto d7
	}
	kv = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kv {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = kv + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bl
	ky = bl
d9:
	kz = 0
	vx = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[248])))
	vz = m.Env.PyObject_SetItem(m, ky, vy, v)
	a = m.M
	if vz < kz {
		kF = kz
		goto aF
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kA = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < kA {
		goto aG
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = kB
	if kB != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
aG:
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kC
	kD = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[241])))
	ez = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[253])))
	vB = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	cG = m.Env.X_PyDict_GetItem_KnownHash(m, vA, ez, vB)
	a = m.M
	if cG == kC {
		goto ea
	}
	kE = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < kE {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = kE + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cG
ec:
	kJ = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[241])))
	eA = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[242])))
	vG = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, vF, eA, vG)
	a = m.M
	if bm == 0 {
		goto ed
	}
	kK = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < kK {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = kK + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bm
	kN = bm
ef:
	kO = 0
	vK = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[254])))
	vM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	vN = m.Env.PyObject_SetItem(m, kN, vL, vM)
	a = m.M
	if kO <= vN {
		goto eg
	}
	c = 537
	d = kO
a:
	q9 = c
	ra = 0
	rb = d
eh:
	aR = 0
	aS = q9
	aT = ra
	aU = rb
g:
	rc = 0
	i = aR
	j = aS
	e = aT
	f = aU
	k = rc
	l = rc
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
aH:
	x = F
	y = D
	z = L
	v = al
	w = ak
	goto aD
l:
	aV = 523
	aW = cF
	aX = 0
	goto f
aI:
	cF = 0
	goto l
aJ:
	iP = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[241])))
	dR = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[242])))
	ub = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, ua, dR, ub)
	a = m.M
	if ba == 0 {
		goto ei
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iQ {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = iQ + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba
	bb = ba
ek:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	uf = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	ug = m.G28
	if uf == ug {
		goto el
	}
	V = 0
	cs = E
	ct = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	uh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ui = Fn7342(m, uh, cs, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ui
	if V == 0 {
		goto I
	}
	iX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iX {
		goto I
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iY
	if iY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
I:
	iZ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < iZ {
		goto aK
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = i0
	if i0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aK:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i1
	dY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	i2 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < i2 {
		goto aL
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = i3
	if i3 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
aL:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i4
	cu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cu == i4 {
		cF = i1
		goto l
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < i5 {
		goto aM
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = i6
	if i6 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
aM:
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i7
	i8 = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[241])))
	dZ = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[243])))
	uk = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, uj, dZ, uk)
	a = m.M
	if bd == i7 {
		goto em
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < i9 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = i9 + 1
en:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd
	cv = bd
eo:
	uo = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[255])))
	up = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	je = *(*int32)(unsafe.Add(a, uint32(up)+72))
	if je == 0 {
		goto ep
	}
	uq = m.T0[je].(func(*base.Module, int32, int32) int32)(m, cv, jd)
	a = m.M
	d1 = uq
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d1
	jf = 525
	if d1 == 0 {
		rg = jf
		goto aB
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jg = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < jg {
		goto aN
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = jh
	if jh != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
aN:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d3
	us = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(b)+40))
	uu = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[256])))
	ji = m.Env.PySequence_Contains(m, ut, uu)
	a = m.M
	if ji < d3 {
		rd = d3
		re = jf
		goto aC
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jj = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < jj {
		goto aO
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = jk
	if jk != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if ji != 1 {
		goto aH
	}
	jl = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[241])))
	d5 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[242])))
	uw = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, uv, d5, uw)
	a = m.M
	if be == 0 {
		goto er
	}
	jm = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jm {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = jm + 1
es:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	cw = be
et:
	jp = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	uA = m.G9
	uB = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[257])))
	if jp == uA {
		goto eu
	}
	uC = m.G22
	if jp != uC {
		goto ev
	}
eu:
	uD = Fn7340(m, cw, jq)
	a = m.M
	d7 = uD
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d7
	if d7 == 0 {
		goto aP
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jr = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < jr {
		goto aQ
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = js
	if js != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jt = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jt {
		goto aR
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ju
	if ju != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aR:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jv
	jw = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[241])))
	d9 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[242])))
	uG = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, uF, d9, uG)
	a = m.M
	if bg == jv {
		goto ex
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jx {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = jx + 1
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg
	cx = bg
ez:
	jA = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	uK = m.G9
	uL = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[258])))
	if jA == uK {
		goto eA
	}
	uM = m.G22
	if jA != uM {
		goto eB
	}
eA:
	uN = Fn7340(m, cx, jB)
	a = m.M
	eb = uN
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eb
	if eb == 0 {
		goto aS
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jC = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < jC {
		goto aT
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = jD
	if jD != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jE {
		goto aU
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jF
	if jF != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aU:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jG
	jH = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[241])))
	ed = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[242])))
	uQ = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, uP, ed, uQ)
	a = m.M
	if bh == jG {
		goto eD
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jI {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = jI + 1
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bh
	cz = bh
eF:
	jL = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	uU = m.G9
	uV = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[257])))
	if jL == uU {
		goto eG
	}
	uW = m.G22
	if jL != uW {
		goto eH
	}
eG:
	uX = Fn7340(m, cz, jM)
	a = m.M
	ef = uX
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ef
	if ef == 0 {
		goto aV
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jN = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < jN {
		goto aW
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = jO
	if jO != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jP {
		goto aX
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jQ
	if jQ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aX:
	jR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jR
	jS = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[241])))
	ei = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[242])))
	u0 = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, uZ, ei, u0)
	a = m.M
	if bi == jR {
		goto eJ
	}
	jT = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jT {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = jT + 1
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi
	cA = bi
eL:
	jV = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	u4 = m.G9
	u5 = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[258])))
	if jV == u4 {
		goto eM
	}
	u6 = m.G22
	if jV != u6 {
		goto eN
	}
eM:
	u7 = Fn7340(m, cA, jW)
	a = m.M
	el = u7
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = el
	if el == 0 {
		goto aY
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jX = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < jX {
		goto aZ
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = jY
	if jY != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < j0 {
		goto a0
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = j1
	if j1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a0:
	j2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j2
	j3 = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[241])))
	en = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[242])))
	va = *(*int32)(unsafe.Add(a, uint32(en)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, u9, en, va)
	a = m.M
	if bj == j2 {
		goto eP
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < j4 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = j4 + 1
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bj
	cB = bj
eR:
	j7 = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	ve = m.G9
	vf = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[259])))
	if j7 == ve {
		goto eS
	}
	vg = m.G22
	if j7 != vg {
		goto eT
	}
eS:
	vh = Fn7340(m, cB, j8)
	a = m.M
	ep = vh
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ep
	if ep == 0 {
		goto a1
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j9 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < j9 {
		goto a2
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = ka
	if ka != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	vj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kb {
		goto a3
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kc
	if kc != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	x = vj
	y = jZ
	z = eh
	v = cy
	w = bf
	goto aD
eV:
	Fn7416(m, aG, ao, an, U)
	a = m.M
	a9 = 0
	ro = a9
	rp = 518
	rq = ap
	rr = a9
	rs = a9
	rt = a9
	ru = a9
	goto dV
C:
	Fn7327(m, dJ)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	Fn7327(m, ap)
	a = m.M
	tC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn7327(m, tC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	Fn7327(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	tD = m.G4
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	tF = Fn7413(m, aG, tE)
	a = m.M
	if tF == ap {
		goto eV
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+88)) = ir
	if cp == ir {
		goto J
	}
	is = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < is {
		goto J
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = it
	if it != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
J:
	tG = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[260])))
	iu = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < iu {
		iv = dK
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = iu + 1
	tH = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[260])))
	iv = tI
eW:
	Fn7416(m, aG, ao, an, U)
	a = m.M
	F = iv
	goto dP
dK:
	ia = m.Env.PyErr_Occurred(m)
	a = m.M
	if ia == 0 {
		goto a4
	}
	tv = m.G15
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	tx = m.Env.PyErr_GivenExceptionMatches(m, ia, tw)
	a = m.M
	if tx != 0 {
		goto eX
	}
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ib
	dJ = ib
	goto C
a4:
	dH = Fn7352(m, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dH
	ic = 0
	if dH == ic {
		dJ = ic
		goto C
	}
	cn = dH
	goto dM
eX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
dN:
	tB = m.Env.PyObject_GetAttr(m, cn, id)
	a = m.M
	dI = tB
	goto dO
dQ:
	iy = m.Env.PyErr_Occurred(m)
	a = m.M
	if iy == 0 {
		goto eY
	}
	tL = m.G15
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	tN = m.Env.PyErr_GivenExceptionMatches(m, iy, tM)
	a = m.M
	if tN == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eY:
	iz = Fn7352(m, dL)
	a = m.M
	if iz == 0 {
		goto aA
	}
	N = iz
	goto ax
dR:
	tR = m.Env.PyObject_GetAttr(m, N, iA)
	a = m.M
	cq = tR
	goto dS
dT:
	iC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iC {
		aq = cq
		goto eZ
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iD
	if iD != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
e0:
	tS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aq = tS
eZ:
	tT = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[261])))
	tU = m.G5
	if a7 != tU {
		goto e1
	}
	tV = m.G5
	if aq != tV {
		goto m
	}
	a8 = 1
n:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	iH = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < iH {
		goto a5
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = iI
	if iI != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
a5:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iJ
	if a8 == iJ {
		goto aH
	}
	iK = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[241])))
	dQ = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[262])))
	t6 = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	cr = m.Env.X_PyDict_GetItem_KnownHash(m, t5, dQ, t6)
	a = m.M
	if cr == 0 {
		goto e2
	}
	iL = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < iL {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = iL + 1
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cr
	goto aJ
e4:
	t4 = m.Env.PyUnicode_Equal(m, aq, a7)
	a = m.M
	a8 = base.B2i32(t4 != 0)
	goto n
m:
	O = m.Env.PyObject_RichCompare(m, aq, a7, int32(2))
	a = m.M
	if O == 0 {
		rg = dM
		goto aB
	}
	tZ = m.G11
	if O == tZ {
		goto a6
	}
	t0 = m.G12
	if O == t0 {
		goto a6
	}
	t1 = m.G5
	if O != t1 {
		goto e5
	}
a6:
	t2 = m.G11
	dO = base.B2i32(O == t2)
e6:
	iE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iE {
		goto a7
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iF
	if iF != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a7:
	iG = 0
	if iG <= dO {
		a8 = dO
		goto n
	}
	rd = iG
	re = dM
	goto aC
e1:
	dN = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	tW = m.G27
	if dN == tW {
		goto m
	}
	tX = m.G26
	if dN != tX {
		goto e7
	}
	if aq != a7 {
		goto m
	}
	a8 = 1
	goto n
e7:
	tY = m.G10
	if dN != tY {
		goto m
	}
	if aq != a7 {
		goto e4
	}
	a8 = 1
	goto n
e5:
	t3 = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	dO = t3
	goto e6
e2:
	iM = m.Env.PyErr_Occurred(m)
	a = m.M
	if iM == 0 {
		goto a8
	}
	t7 = m.G15
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	t9 = m.Env.PyErr_GivenExceptionMatches(m, iM, t8)
	a = m.M
	if t9 != 0 {
		goto e8
	}
	iN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iN
	cF = iN
	goto l
a8:
	iO = Fn7352(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iO
	if iO != 0 {
		goto aJ
	}
	goto aI
e8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
ei:
	iR = m.Env.PyErr_Occurred(m)
	a = m.M
	if iR == 0 {
		goto a9
	}
	uc = m.G15
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	ue = m.Env.PyErr_GivenExceptionMatches(m, iR, ud)
	a = m.M
	if ue != 0 {
		goto e9
	}
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iS
	cF = iS
	goto l
a9:
	dS = Fn7352(m, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dS
	if dS == 0 {
		goto aI
	}
	bb = dS
	goto ek
e9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a9
el:
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	iT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iT {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = iT + 1
fa:
	iU = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < iU {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = iU + 1
fb:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dU
	dW = 2
	dX = b + 12
	iV = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < iV {
		V = bc
		cs = dX
		ct = dW
		goto H
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = iW
	if iW != 0 {
		V = bc
		cs = dX
		ct = dW
		goto H
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
	V = bc
	cs = dX
	ct = dW
	goto H
em:
	ja = m.Env.PyErr_Occurred(m)
	a = m.M
	if ja == 0 {
		goto ba
	}
	ul = m.G15
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	un = m.Env.PyErr_GivenExceptionMatches(m, ja, um)
	a = m.M
	if un != 0 {
		goto fc
	}
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jb
	jc = jb
fd:
	aV = 525
	aW = jc
	aX = 0
	goto f
ba:
	d0 = Fn7352(m, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d0
	if d0 != 0 {
		cv = d0
		goto eo
	}
	jc = 0
	goto fd
fc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ba
ep:
	ur = m.Env.PyObject_GetAttr(m, cv, jd)
	a = m.M
	d1 = ur
	goto eq
bb:
	aV = 526
	aW = kk
	aX = 0
	goto f
aP:
	kk = 0
	goto bb
er:
	jn = m.Env.PyErr_Occurred(m)
	a = m.M
	if jn == 0 {
		goto bc
	}
	ux = m.G15
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	uz = m.Env.PyErr_GivenExceptionMatches(m, jn, uy)
	a = m.M
	if uz != 0 {
		goto fe
	}
	jo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jo
	kk = jo
	goto bb
bc:
	d6 = Fn7352(m, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d6
	if d6 == 0 {
		goto aP
	}
	cw = d6
	goto et
fe:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bc
ev:
	uE = m.Env.PyObject_GetItem(m, cw, jq)
	a = m.M
	d7 = uE
	goto ew
bd:
	cE = 0
	i = cE
	j = 527
	e = kj
	f = cE
	k = cE
	l = cE
	n = F
	o = D
	p = L
	q = al
	r = bf
	goto c
aS:
	kj = 0
	goto bd
ex:
	jy = m.Env.PyErr_Occurred(m)
	a = m.M
	if jy == 0 {
		goto be
	}
	uH = m.G15
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	uJ = m.Env.PyErr_GivenExceptionMatches(m, jy, uI)
	a = m.M
	if uJ != 0 {
		goto ff
	}
	jz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jz
	kj = jz
	goto bd
be:
	ea = Fn7352(m, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ea
	if ea == 0 {
		goto aS
	}
	cx = ea
	goto ez
ff:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto be
eB:
	uO = m.Env.PyObject_GetItem(m, cx, jB)
	a = m.M
	eb = uO
	goto eC
bf:
	cD = 0
	i = cD
	j = 528
	e = ki
	f = cD
	k = cD
	l = cD
	n = F
	o = D
	p = L
	q = cy
	r = bf
	goto c
aV:
	ki = 0
	goto bf
eD:
	jJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jJ == 0 {
		goto bg
	}
	uR = m.G15
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	uT = m.Env.PyErr_GivenExceptionMatches(m, jJ, uS)
	a = m.M
	if uT != 0 {
		goto fg
	}
	jK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jK
	ki = jK
	goto bf
bg:
	ee = Fn7352(m, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ee
	if ee == 0 {
		goto aV
	}
	cz = ee
	goto eF
fg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bg
eH:
	uY = m.Env.PyObject_GetItem(m, cz, jM)
	a = m.M
	ef = uY
	goto eI
bh:
	er = 0
	i = er
	j = kf
	e = kg
	f = kh
	k = er
	l = er
	n = F
	o = D
	p = eh
	q = cy
	r = bf
	goto c
aY:
	ke = 0
	kf = 529
	kg = ke
	kh = ke
	goto bh
eJ:
	jU = m.Env.PyErr_Occurred(m)
	a = m.M
	if jU == 0 {
		goto bi
	}
	u1 = m.G15
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	u3 = m.Env.PyErr_GivenExceptionMatches(m, jU, u2)
	a = m.M
	if u3 != 0 {
		goto fh
	}
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ej
	kf = 529
	kg = ej
	kh = ej
	goto bh
bi:
	ek = Fn7352(m, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ek
	if ek == 0 {
		goto aY
	}
	cA = ek
	goto eL
fh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bi
eN:
	u8 = m.Env.PyObject_GetItem(m, cA, jW)
	a = m.M
	el = u8
	goto eO
bj:
	cC = 0
	i = cC
	j = 530
	e = cC
	f = kd
	k = cC
	l = cC
	n = F
	o = jZ
	p = eh
	q = cy
	r = bf
	goto c
a1:
	kd = 0
	goto bj
eP:
	j5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j5 == 0 {
		goto bk
	}
	vb = m.G15
	vc = *(*int32)(unsafe.Add(a, uint32(vb)))
	vd = m.Env.PyErr_GivenExceptionMatches(m, j5, vc)
	a = m.M
	if vd != 0 {
		goto fi
	}
	j6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j6
	kd = j6
	goto bj
bk:
	eo = Fn7352(m, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eo
	if eo == 0 {
		goto a1
	}
	cB = eo
	goto eR
fi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bk
eT:
	vi = m.Env.PyObject_GetItem(m, cB, j8)
	a = m.M
	ep = vi
	goto eU
bl:
	c = 537
	d = 0
	goto a
ea:
	kG = m.Env.PyErr_Occurred(m)
	a = m.M
	if kG == 0 {
		goto bm
	}
	vC = m.G15
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	vE = m.Env.PyErr_GivenExceptionMatches(m, kG, vD)
	a = m.M
	if vE != 0 {
		goto fj
	}
	kH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kH
	c = 537
	d = kH
	goto a
aF:
	c = 536
	d = kF
	goto a
d7:
	kw = m.Env.PyErr_Occurred(m)
	a = m.M
	if kw == 0 {
		goto bn
	}
	vu = m.G15
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	vw = m.Env.PyErr_GivenExceptionMatches(m, kw, vv)
	a = m.M
	if vw != 0 {
		goto fk
	}
	kx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kx
	c = 536
	d = kx
	goto a
G:
	c = 535
	d = ew
	goto a
d4:
	kn = m.Env.PyErr_Occurred(m)
	a = m.M
	if kn == 0 {
		goto bo
	}
	vm = m.G15
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	vo = m.Env.PyErr_GivenExceptionMatches(m, kn, vn)
	a = m.M
	if vo != 0 {
		goto fl
	}
	ko = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ko
	ew = ko
	goto G
bo:
	et = Fn7352(m, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = et
	if et != 0 {
		kp = et
		goto d6
	}
	ew = 0
	goto G
fl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
bn:
	ex = Fn7352(m, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ex
	if ex != 0 {
		ky = ex
		goto d9
	}
	kF = 0
	goto aF
fk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bn
bm:
	kI = Fn7352(m, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kI
	if kI == 0 {
		goto bl
	}
	goto ec
fj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
ed:
	kL = m.Env.PyErr_Occurred(m)
	a = m.M
	if kL == 0 {
		goto bp
	}
	vH = m.G15
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	vJ = m.Env.PyErr_GivenExceptionMatches(m, kL, vI)
	a = m.M
	if vJ != 0 {
		goto fm
	}
	kM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kM
	c = 537
	d = kM
	goto a
bp:
	eB = Fn7352(m, eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eB
	if eB == 0 {
		goto bl
	}
	kN = eB
	goto ef
fm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bp
eg:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kP = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < kP {
		goto bq
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = kQ
	if kQ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kR = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < kR {
		goto br
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = kS
	if kS != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
br:
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kT
	kU = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[241])))
	eE = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[263])))
	vP = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	cH = m.Env.X_PyDict_GetItem_KnownHash(m, vO, eE, vP)
	a = m.M
	if cH == kT {
		goto fn
	}
	kV = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < kV {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = kV + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cH
fp:
	kZ = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[241])))
	eF = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[242])))
	vU = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, vT, eF, vU)
	a = m.M
	if bn == 0 {
		goto fq
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < k0 {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = k0 + 1
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bn
	k3 = bn
fs:
	k4 = 0
	vY = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[264])))
	v0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v1 = m.Env.PyObject_SetItem(m, k3, vZ, v0)
	a = m.M
	if k4 <= v1 {
		goto ft
	}
	c = 538
	d = k4
	goto a
bs:
	c = 538
	d = 0
	goto a
fn:
	kW = m.Env.PyErr_Occurred(m)
	a = m.M
	if kW == 0 {
		goto bt
	}
	vQ = m.G15
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)))
	vS = m.Env.PyErr_GivenExceptionMatches(m, kW, vR)
	a = m.M
	if vS != 0 {
		goto fu
	}
	kX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kX
	c = 538
	d = kX
	goto a
bt:
	kY = Fn7352(m, eE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kY
	if kY == 0 {
		goto bs
	}
	goto fp
fu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
fq:
	k1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k1 == 0 {
		goto bu
	}
	vV = m.G15
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	vX = m.Env.PyErr_GivenExceptionMatches(m, k1, vW)
	a = m.M
	if vX != 0 {
		goto fv
	}
	k2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k2
	c = 538
	d = k2
	goto a
bu:
	eG = Fn7352(m, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eG
	if eG == 0 {
		goto bs
	}
	k3 = eG
	goto fs
fv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
ft:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	k5 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < k5 {
		goto bv
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = k6
	if k6 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	k7 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < k7 {
		goto bw
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = k8
	if k8 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
bw:
	k9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k9
	la = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[241])))
	eJ = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[265])))
	v3 = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	cI = m.Env.X_PyDict_GetItem_KnownHash(m, v2, eJ, v3)
	a = m.M
	if cI == k9 {
		goto fw
	}
	lb = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < lb {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = lb + 1
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cI
fy:
	lf = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[241])))
	eK = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[242])))
	v8 = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, v7, eK, v8)
	a = m.M
	if bo == 0 {
		goto fz
	}
	lg = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < lg {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = lg + 1
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bo
	lj = bo
fB:
	lk = 0
	wc = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[266])))
	we = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wf = m.Env.PyObject_SetItem(m, lj, wd, we)
	a = m.M
	if lk <= wf {
		goto fC
	}
	c = 539
	d = lk
	goto a
bx:
	c = 539
	d = 0
	goto a
fw:
	lc = m.Env.PyErr_Occurred(m)
	a = m.M
	if lc == 0 {
		goto by
	}
	v4 = m.G15
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	v6 = m.Env.PyErr_GivenExceptionMatches(m, lc, v5)
	a = m.M
	if v6 != 0 {
		goto fD
	}
	ld = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ld
	c = 539
	d = ld
	goto a
by:
	le = Fn7352(m, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = le
	if le == 0 {
		goto bx
	}
	goto fy
fD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto by
fz:
	lh = m.Env.PyErr_Occurred(m)
	a = m.M
	if lh == 0 {
		goto bz
	}
	v9 = m.G15
	wa = *(*int32)(unsafe.Add(a, uint32(v9)))
	wb = m.Env.PyErr_GivenExceptionMatches(m, lh, wa)
	a = m.M
	if wb != 0 {
		goto fE
	}
	li = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = li
	c = 539
	d = li
	goto a
bz:
	eL = Fn7352(m, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eL
	if eL == 0 {
		goto bx
	}
	lj = eL
	goto fB
fE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bz
fC:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ll = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < ll {
		goto bA
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = lm
	if lm != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ln = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < ln {
		goto bB
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = lo
	if lo != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
bB:
	lp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lp
	lq = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[241])))
	eO = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[242])))
	wh = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, wg, eO, wh)
	a = m.M
	if bp == lp {
		goto fF
	}
	lr = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < lr {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = lr + 1
fG:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bp
	lu = bp
fH:
	lv = 0
	wl = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[267])))
	wn = m.Env.PyObject_SetItem(m, lu, wm, z)
	a = m.M
	if wn < lv {
		lB = lv
		goto bC
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	lw = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < lw {
		goto bD
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = lx
	if lx != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
bD:
	ly = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ly
	lz = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[241])))
	eR = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[242])))
	wp = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, wo, eR, wp)
	a = m.M
	if bq == ly {
		goto fI
	}
	lA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < lA {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = lA + 1
fJ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	lE = bq
fK:
	lF = 0
	wt = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[268])))
	wv = m.Env.PyObject_SetItem(m, lE, wu, w)
	a = m.M
	if wv < lF {
		lL = lF
		goto bE
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	lG = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < lG {
		goto bF
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = lH
	if lH != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
bF:
	lI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lI
	lJ = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[241])))
	eU = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[242])))
	wx = *(*int32)(unsafe.Add(a, uint32(eU)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, ww, eU, wx)
	a = m.M
	if br == lI {
		goto fL
	}
	lK = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < lK {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = lK + 1
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = br
	lO = br
fN:
	lP = 0
	wB = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[269])))
	wD = m.Env.PyObject_SetItem(m, lO, wC, y)
	a = m.M
	if wD < lP {
		lV = lP
		goto bG
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	lQ = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < lQ {
		goto bH
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = lR
	if lR != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
bH:
	lS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lS
	lT = m.G1
	wE = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[241])))
	eX = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[242])))
	wF = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, wE, eX, wF)
	a = m.M
	if bs == lS {
		goto fO
	}
	lU = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < lU {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = lU + 1
fP:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bs
	lY = bs
fQ:
	lZ = 0
	wJ = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[270])))
	wL = m.Env.PyObject_SetItem(m, lY, wK, v)
	a = m.M
	if wL < lZ {
		l5 = lZ
		goto bI
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < l0 {
		goto bJ
	}
	l1 = l0 + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = l1
	if l1 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
bJ:
	l2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	l3 = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[241])))
	e0 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[271])))
	wN = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	cJ = m.Env.X_PyDict_GetItem_KnownHash(m, wM, e0, wN)
	a = m.M
	if cJ == l2 {
		goto fR
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < l4 {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = l4 + 1
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cJ
fT:
	l9 = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[241])))
	e1 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[242])))
	wS = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, wR, e1, wS)
	a = m.M
	if bt == 0 {
		goto fU
	}
	ma = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ma {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ma + 1
fV:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bt
	md = bt
fW:
	me = 0
	wW = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[272])))
	wY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wZ = m.Env.PyObject_SetItem(m, md, wX, wY)
	a = m.M
	if me <= wZ {
		goto fX
	}
	c = 544
	d = me
	goto a
bK:
	c = 544
	d = 0
	goto a
fR:
	l6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l6 == 0 {
		goto bL
	}
	wO = m.G15
	wP = *(*int32)(unsafe.Add(a, uint32(wO)))
	wQ = m.Env.PyErr_GivenExceptionMatches(m, l6, wP)
	a = m.M
	if wQ != 0 {
		goto fY
	}
	l7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l7
	c = 544
	d = l7
	goto a
bI:
	c = 543
	d = l5
	goto a
fO:
	lW = m.Env.PyErr_Occurred(m)
	a = m.M
	if lW == 0 {
		goto bM
	}
	wG = m.G15
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	wI = m.Env.PyErr_GivenExceptionMatches(m, lW, wH)
	a = m.M
	if wI != 0 {
		goto fZ
	}
	lX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lX
	c = 543
	d = lX
	goto a
bG:
	c = 542
	d = lV
	goto a
fL:
	lM = m.Env.PyErr_Occurred(m)
	a = m.M
	if lM == 0 {
		goto bN
	}
	wy = m.G15
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	wA = m.Env.PyErr_GivenExceptionMatches(m, lM, wz)
	a = m.M
	if wA != 0 {
		goto f0
	}
	lN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lN
	c = 542
	d = lN
	goto a
bE:
	c = 541
	d = lL
	goto a
fI:
	lC = m.Env.PyErr_Occurred(m)
	a = m.M
	if lC == 0 {
		goto bO
	}
	wq = m.G15
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	ws = m.Env.PyErr_GivenExceptionMatches(m, lC, wr)
	a = m.M
	if ws != 0 {
		goto f1
	}
	lD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lD
	c = 541
	d = lD
	goto a
bC:
	c = 540
	d = lB
	goto a
fF:
	ls = m.Env.PyErr_Occurred(m)
	a = m.M
	if ls == 0 {
		goto bP
	}
	wi = m.G15
	wj = *(*int32)(unsafe.Add(a, uint32(wi)))
	wk = m.Env.PyErr_GivenExceptionMatches(m, ls, wj)
	a = m.M
	if wk != 0 {
		goto f2
	}
	lt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lt
	c = 540
	d = lt
	goto a
bP:
	eP = Fn7352(m, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eP
	if eP != 0 {
		lu = eP
		goto fH
	}
	lB = 0
	goto bC
f2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bP
bO:
	eS = Fn7352(m, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eS
	if eS != 0 {
		lE = eS
		goto fK
	}
	lL = 0
	goto bE
f1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bO
bN:
	eV = Fn7352(m, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eV
	if eV != 0 {
		lO = eV
		goto fN
	}
	lV = 0
	goto bG
f0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bN
bM:
	eY = Fn7352(m, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eY
	if eY != 0 {
		lY = eY
		goto fQ
	}
	l5 = 0
	goto bI
fZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bM
bL:
	l8 = Fn7352(m, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l8
	if l8 == 0 {
		goto bK
	}
	goto fT
fY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bL
fU:
	mb = m.Env.PyErr_Occurred(m)
	a = m.M
	if mb == 0 {
		goto bQ
	}
	wT = m.G15
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	wV = m.Env.PyErr_GivenExceptionMatches(m, mb, wU)
	a = m.M
	if wV != 0 {
		goto f3
	}
	mc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mc
	c = 544
	d = mc
	goto a
bQ:
	e2 = Fn7352(m, e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e2
	if e2 == 0 {
		goto bK
	}
	md = e2
	goto fW
f3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bQ
fX:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mf = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < mf {
		goto bR
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = mg
	if mg != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mh = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < mh {
		goto bS
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = mi
	if mi != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
bS:
	mj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mj
	mk = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[241])))
	e5 = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[245])))
	w1 = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, w0, e5, w1)
	a = m.M
	if bu == mj {
		goto f4
	}
	ml = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ml {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ml + 1
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bu
	cK = bu
f6:
	w5 = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[273])))
	w6 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(w6)+72))
	if mp == 0 {
		goto f7
	}
	w7 = m.T0[mp].(func(*base.Module, int32, int32) int32)(m, cK, mo)
	a = m.M
	e7 = w7
f8:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e7
	cL = 545
	if e7 == 0 {
		gQ = cL
		goto K
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mq = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < mq {
		goto bT
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = mr
	if mr != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
bT:
	ms = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ms
	mt = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[241])))
	e9 = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[242])))
	xa = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, w9, e9, xa)
	a = m.M
	if bv == ms {
		goto f9
	}
	mu = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mu {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = mu + 1
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv
	mx = bv
gb:
	my = 0
	xe = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[273])))
	xg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	xh = m.Env.PyObject_SetItem(m, mx, xf, xg)
	a = m.M
	if xh < my {
		az = my
		aA = cL
		goto d
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mz = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < mz {
		goto bU
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = mA
	if mA != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	fc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mB = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < mB {
		goto bV
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = mC
	if mC != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
bV:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fd
	mD = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[241])))
	fe = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[274])))
	xj = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, xi, fe, xj)
	a = m.M
	if bw == fd {
		goto gc
	}
	mE = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < mE {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = mE + 1
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bw
	W = bw
ge:
	xn = *(*int32)(unsafe.Add(a, uint32(W)+4))
	xo = m.G28
	if xn == xo {
		goto gf
	}
	ar = W
	cM = E
	cN = -2147483648
L:
	mL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = mL
	xp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = xp
	xq = Fn7342(m, ar, cM, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = xq
	cO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cO == mL {
		goto M
	}
	mM = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < mM {
		goto M
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = mN
	if mN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	mO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mO {
		goto bW
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mP
	if mP != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bW:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cP
	cQ = 546
	xr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if xr == cP {
		g = cP
		h = cQ
		goto b
	}
	mQ = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[241])))
	fj = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[242])))
	xt = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, xs, fj, xt)
	a = m.M
	if bx == 0 {
		goto gg
	}
	mR = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < mR {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = mR + 1
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bx
	by = bx
gi:
	mU = 0
	xx = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[275])))
	xz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	xA = m.Env.PyObject_SetItem(m, by, xy, xz)
	a = m.M
	if xA < mU {
		az = mU
		aA = cQ
		goto d
	}
	mV = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < mV {
		goto bX
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = mW
	if mW != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mX = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < mX {
		goto bY
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = mY
	if mY != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
bY:
	mZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mZ
	m0 = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[241])))
	fm = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[274])))
	xC = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, xB, fm, xC)
	a = m.M
	if bz == mZ {
		goto gj
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < m1 {
		P = bz
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = m1 + 1
	P = bz
bZ:
	xG = *(*int32)(unsafe.Add(a, uint32(P)+4))
	xH = m.G28
	if xG == xH {
		goto gk
	}
	X = 0
	cR = -2147483648
	as = P
	cS = E
N:
	m8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = m8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	xI = Fn7342(m, as, cS, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = xI
	if X == m8 {
		goto O
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < m9 {
		goto O
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = na
	if na != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
O:
	nb = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < nb {
		goto b0
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = nc
	if nc != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
b0:
	cT = 547
	Y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Y == 0 {
		gQ = cT
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	nd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < nd {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = nd + 1
gl:
	ne = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ne
	xJ = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	xL = m.Env.PyObject_VectorcallMethod(m, xK, b+12, int32(-2147483647), ne)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = xL
	nf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < nf {
		goto b1
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ng
	if ng != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nh = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < nh {
		goto b2
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = ni
	if ni != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
b2:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cU
	xM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if xM == cU {
		g = cU
		h = cT
		goto b
	}
	xN = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[242])))
	fq = Fn7338(m, xO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fq
	if fq == 0 {
		g = cU
		h = cT
		goto b
	}
	nj = 0
	xP = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[277])))
	xR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	xS = m.Env.PyObject_SetItem(m, fq, xQ, xR)
	a = m.M
	if xS < nj {
		az = nj
		aA = cT
		goto d
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nk = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < nk {
		goto b3
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = nl
	if nl != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
b3:
	nm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nm
	fs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nn = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < nn {
		goto b4
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = no
	if no != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
b4:
	np = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = np
	xT = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[242])))
	ft = Fn7338(m, xU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ft
	nq = 548
	if ft == np {
		g = nm
		h = nq
		goto b
	}
	nr = 0
	xV = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[251])))
	xX = m.Env.PyObject_SetItem(m, ft, xW, x)
	a = m.M
	if xX < nr {
		az = nr
		aA = nq
		goto d
	}
	fu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ns = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < ns {
		goto b5
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = nt
	if nt != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
b5:
	nu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nu
	bC = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn7412(m, bC, b+24, b+28, b+32)
	a = m.M
	xY = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[245])))
	bD = Fn7338(m, xZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bD
	if bD == nu {
		goto e
	}
	x0 = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[278])))
	x1 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	nw = *(*int32)(unsafe.Add(a, uint32(x1)+72))
	if nw == 0 {
		goto gm
	}
	x2 = m.T0[nw].(func(*base.Module, int32, int32) int32)(m, bD, nv)
	a = m.M
	fv = x2
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fv
	if fv == 0 {
		goto e
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nx = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < nx {
		goto b6
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = ny
	if ny != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
b6:
	nz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nz
	x4 = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[279])))
	fx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x5 = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	nB = *(*int32)(unsafe.Add(a, uint32(x5)+72))
	if nB == nz {
		goto gp
	}
	x6 = m.T0[nB].(func(*base.Module, int32, int32) int32)(m, fx, nA)
	a = m.M
	fy = x6
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fy
	if fy == 0 {
		goto e
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nC = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < nC {
		goto b7
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = nD
	if nD != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
b7:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fA
	x8 = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ya = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[280])))
	nE = Fn7402(m, x9, ya, fA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nE
	if nE == fA {
		goto e
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nF = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < nF {
		goto b8
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = nG
	if nG != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
b8:
	nH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nH
	yb = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[242])))
	fC = Fn7338(m, yc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fC
	if fC == nH {
		goto e
	}
	yd = m.G1
	ye = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[281])))
	yf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yg = m.Env.PyObject_SetItem(m, fC, ye, yf)
	a = m.M
	if yg < 0 {
		goto e
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nI = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < nI {
		goto b9
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = nJ
	if nJ != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nK = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < nK {
		goto ca
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = nL
	if nL != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
ca:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cV
	yh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn7327(m, yh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cV
	yi = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn7327(m, yi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cV
	yj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn7327(m, yj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cV
gr:
	yA = m.G1
	yB = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[243])))
	Z = Fn7338(m, yB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	fH = 0
	fI = 554
	if Z == fH {
		g = fH
		h = fI
		goto b
	}
	yC = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[252])))
	yD = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	nS = *(*int32)(unsafe.Add(a, uint32(yD)+72))
	if nS == 0 {
		goto gs
	}
	yE = m.T0[nS].(func(*base.Module, int32, int32) int32)(m, Z, nR)
	a = m.M
	fJ = yE
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fJ
	if fJ == 0 {
		g = fH
		h = fI
		goto b
	}
	nT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < nT {
		goto cb
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = nU
	if nU != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cb:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fK
	yG = m.G1
	yH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	yI = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[282])))
	nV = Fn7339(m, yH, yI)
	a = m.M
	if nV < fK {
		az = fK
		aA = fI
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nW = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < nW {
		goto cc
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = nX
	if nX != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
cc:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE
	if nV == bE {
		goto gu
	}
	nY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nY
	yJ = m.G1
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[283])))
	nZ = Fn7338(m, yK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nZ
	fM = 555
	if nZ == nY {
		g = bE
		h = fM
		goto b
	}
	yL = m.G1
	yM = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[242])))
	bF = Fn7338(m, yM)
	a = m.M
	if bF == 0 {
		g = bE
		h = fM
		goto b
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yN = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	yO = m.G28
	if yN != yO {
		cW = -2147483647
		bG = 0
		cX = E
		goto P
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+8))
	n0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < n0 {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = n0 + 1
gv:
	n1 = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < n1 {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = n1 + 1
gw:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fO
	fQ = 2
	fR = b + 12
	n2 = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < n2 {
		cW = fQ
		bG = aJ
		cX = fR
		goto P
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = n3
	if n3 != 0 {
		cW = fQ
		bG = aJ
		cX = fR
		goto P
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
	cW = fQ
	bG = aJ
	cX = fR
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bF
	yP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yQ = Fn7342(m, yP, cX, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = yQ
	Fn7327(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	n4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < n4 {
		goto cd
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = n5
	if n5 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cd:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	n6 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < n6 {
		goto ce
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = n7
	if n7 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
ce:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fT
	cY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cY == fT {
		q2 = fM
		q3 = fT
		goto cf
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < n8 {
		goto cg
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = n9
	if n9 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
cg:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cZ
	yR = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[245])))
	bH = Fn7338(m, yS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bH
	oa = 556
	if bH == cZ {
		gL = cZ
		goto Q
	}
	yT = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[284])))
	yU = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	oc = *(*int32)(unsafe.Add(a, uint32(yU)+72))
	if oc == 0 {
		goto gx
	}
	yV = m.T0[oc].(func(*base.Module, int32, int32) int32)(m, bH, ob)
	a = m.M
	fU = yV
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fU
	if fU == 0 {
		gL = cZ
		goto Q
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	od = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < od {
		goto ch
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = oe
	if oe != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
ch:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fW
	yX = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[242])))
	fX = Fn7338(m, yY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fX
	if fX == fW {
		gL = fW
		goto Q
	}
	of = 0
	yZ = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[285])))
	y1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y2 = m.Env.PyObject_SetItem(m, fX, y0, y1)
	a = m.M
	if y2 < of {
		q2 = oa
		q3 = of
		goto cf
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	og = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < og {
		goto ci
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = oh
	if oh != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	oi = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < oi {
		goto cj
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = oj
	if oj != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
gu:
	y3 = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[286])))
	aa = Fn7338(m, y4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa
	ok = 557
	if aa == 0 {
		g = bE
		h = ok
		goto b
	}
	y5 = m.G11
	if aa == y5 {
		goto ck
	}
	y6 = m.G12
	if aa == y6 {
		goto ck
	}
	y7 = m.G5
	if aa != y7 {
		goto gz
	}
ck:
	y8 = m.G11
	c0 = aa
	on = base.B2i32(aa != y8)
gA:
	oo = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < oo {
		goto cl
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = op
	if op != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
cl:
	oq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = oq
	if on != 0 {
		goto cm
	}
	or = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = or
	c1 = 561
	za = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[287])))
	ab = Fn7338(m, zb)
	a = m.M
	if ab == or {
		g = oq
		h = c1
		goto b
	}
	zc = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	zd = m.G28
	if zc == zd {
		goto gB
	}
	c2 = -2147483648
	at = ab
	c3 = E
R:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c4
	ze = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ze
	zf = Fn7342(m, at, c3, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zf
	zg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn7327(m, zg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c4
	ow = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ow {
		goto cn
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ox
	if ox != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
cn:
	zh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if zh == 0 {
		g = c4
		h = c1
		goto b
	}
	zi = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[242])))
	aK = Fn7338(m, zj)
	a = m.M
	if aK == 0 {
		g = c4
		h = c1
		goto b
	}
	oy = 0
	zk = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[288])))
	zm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	zn = m.Env.PyObject_SetItem(m, aK, zl, zm)
	a = m.M
	if oy <= zn {
		goto gC
	}
	aR = oy
	aS = c1
	aT = aK
	aU = 0
	goto g
f4:
	mm = m.Env.PyErr_Occurred(m)
	a = m.M
	if mm == 0 {
		goto co
	}
	w2 = m.G15
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	w4 = m.Env.PyErr_GivenExceptionMatches(m, mm, w3)
	a = m.M
	if w4 != 0 {
		goto gD
	}
	mn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mn
	c = 545
	d = mn
	goto a
co:
	e6 = Fn7352(m, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e6
	if e6 != 0 {
		cK = e6
		goto f6
	}
	c = 545
	d = 0
	goto a
gD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto co
f7:
	w8 = m.Env.PyObject_GetAttr(m, cK, mo)
	a = m.M
	e7 = w8
	goto f8
K:
	c = gQ
	d = 0
	goto a
f9:
	mv = m.Env.PyErr_Occurred(m)
	a = m.M
	if mv == 0 {
		goto cp
	}
	xb = m.G15
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	xd = m.Env.PyErr_GivenExceptionMatches(m, mv, xc)
	a = m.M
	if xd != 0 {
		goto gE
	}
	mw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mw
	c = cL
	d = mw
	goto a
cp:
	fa = Fn7352(m, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fa
	if fa == 0 {
		gQ = cL
		goto K
	}
	mx = fa
	goto gb
gE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cp
d:
	q8 = 0
	aR = az
	aS = aA
	aT = q8
	aU = q8
	goto g
gc:
	mF = m.Env.PyErr_Occurred(m)
	a = m.M
	if mF == 0 {
		goto cq
	}
	xk = m.G15
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	xm = m.Env.PyErr_GivenExceptionMatches(m, mF, xl)
	a = m.M
	if xm != 0 {
		goto gF
	}
	mG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mG
	c = 546
	d = mG
	goto a
cq:
	ff = Fn7352(m, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ff
	if ff != 0 {
		W = ff
		goto ge
	}
	c = 546
	d = 0
	goto a
gF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cq
gf:
	fg = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fg
	aH = *(*int32)(unsafe.Add(a, uint32(W)+8))
	mH = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < mH {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = mH + 1
gG:
	mI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < mI {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = mI + 1
gH:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	fh = 1
	fi = b + 12
	mJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < mJ {
		ar = aH
		cM = fi
		cN = fh
		goto L
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = mK
	if mK != 0 {
		ar = aH
		cM = fi
		cN = fh
		goto L
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	ar = aH
	cM = fi
	cN = fh
	goto L
b:
	q7 = 0
	aR = g
	aS = h
	aT = q7
	aU = q7
	goto g
gg:
	mS = m.Env.PyErr_Occurred(m)
	a = m.M
	if mS == 0 {
		goto cr
	}
	xu = m.G15
	xv = *(*int32)(unsafe.Add(a, uint32(xu)))
	xw = m.Env.PyErr_GivenExceptionMatches(m, mS, xv)
	a = m.M
	if xw != 0 {
		goto gI
	}
	mT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mT
	c = cQ
	d = mT
	goto a
cr:
	fk = Fn7352(m, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fk
	if fk == 0 {
		g = cP
		h = cQ
		goto b
	}
	by = fk
	goto gi
gI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cr
cs:
	c = 547
	d = 0
	goto a
gj:
	m2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m2 == 0 {
		goto gJ
	}
	xD = m.G15
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	xF = m.Env.PyErr_GivenExceptionMatches(m, m2, xE)
	a = m.M
	if xF == 0 {
		goto cs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gJ:
	m3 = Fn7352(m, fm)
	a = m.M
	if m3 == 0 {
		goto cs
	}
	P = m3
	goto bZ
gk:
	bA = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(P)+12))
	m4 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < m4 {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = m4 + 1
gK:
	m5 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < m5 {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = m5 + 1
gL:
	fn = 1
	fo = b + 12
	m6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < m6 {
		X = bB
		cR = fn
		as = bA
		cS = fo
		goto N
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = m7
	if m7 != 0 {
		X = bB
		cR = fn
		as = bA
		cS = fo
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	X = bB
	cR = fn
	as = bA
	cS = fo
	goto N
ct:
	Bm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Bn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Bo = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn7416(m, bC, Bm, Bn, Bo)
	a = m.M
	q9 = q5
	ra = q6
	rb = 0
	goto eh
cu:
	q5 = q4
	q6 = 0
	goto ct
e:
	yk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn7327(m, yk)
	a = m.M
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fF
	yl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn7327(m, yl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fF
	ym = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn7327(m, ym)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fF
	yn = m.G4
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	yp = Fn7413(m, bC, yo)
	a = m.M
	if yp != 0 {
		goto gM
	}
	q4 = 550
	goto cu
gm:
	x3 = m.Env.PyObject_GetAttr(m, bD, nv)
	a = m.M
	fv = x3
	goto gn
gp:
	x7 = m.Env.PyObject_GetAttr(m, fx, nA)
	a = m.M
	fy = x7
	goto gq
gM:
	fG = m.G1
	Fn7350(m, fG+12647, 550, fG+2462)
	a = m.M
	Fn7422(m, bC, b+44, b+40, b+36)
	a = m.M
	nM = 552
	yq = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[242])))
	aI = Fn7338(m, yq)
	a = m.M
	if aI == 0 {
		q4 = nM
		goto cu
	}
	nN = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[281])))
	ys = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[260])))
	yt = m.Env.PyObject_SetItem(m, aI, yr, ys)
	a = m.M
	if !(0 <= yt) {
		q5 = nM
		q6 = aI
		goto ct
	}
	nO = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < nO {
		goto cv
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = nP
	if nP != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cv:
	yu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn7327(m, yu)
	a = m.M
	nQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nQ
	yv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn7327(m, yv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nQ
	yw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn7327(m, yw)
	a = m.M
	yx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	yy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	yz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn7416(m, bC, yx, yy, yz)
	a = m.M
	goto gr
gs:
	yF = m.Env.PyObject_GetAttr(m, Z, nR)
	a = m.M
	fJ = yF
	goto gt
S:
	gP = 0
	i = gP
	j = gM
	e = gN
	f = gP
	k = gO
	l = gP
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
cf:
	gM = q2
	gN = 0
	gO = q3
	goto S
Q:
	gM = oa
	gN = 0
	gO = gL
	goto S
gx:
	yW = m.Env.PyObject_GetAttr(m, bH, ob)
	a = m.M
	fU = yW
	goto gy
gz:
	ol = 0
	om = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	if om < ol {
		az = ol
		aA = ok
		goto d
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c0 = y9
	on = base.B2i32(om == 0)
	goto gA
cm:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c5
	zo = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[242])))
	ac = Fn7338(m, zp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	aL = 564
	if ac == c5 {
		g = c5
		h = aL
		goto b
	}
	zq = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[289])))
	zr = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	oE = *(*int32)(unsafe.Add(a, uint32(zr)+72))
	if oE == 0 {
		goto gN
	}
	zs = m.T0[oE].(func(*base.Module, int32, int32) int32)(m, ac, oD)
	a = m.M
	Q = zs
gO:
	if Q == 0 {
		g = c5
		h = aL
		goto b
	}
	oF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < oF {
		goto cw
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = oG
	if oG != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	zu = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	zv = m.G28
	if zu == zv {
		goto gP
	}
	au = Q
	c6 = -2147483647
	c7 = E
T:
	zw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = zw
	zx = m.G1
	zy = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = zy
	G = Fn7342(m, au, c7, c6)
	a = m.M
	zz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn7327(m, zz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	oL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < oL {
		goto cx
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = oM
	if oM != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cx:
	f7 = 0
	if G == f7 {
		g = f7
		h = aL
		goto b
	}
	zA = m.G11
	if G == zA {
		goto cy
	}
	zB = m.G12
	if G == zB {
		goto cy
	}
	zC = m.G5
	if G != zC {
		goto gQ
	}
cy:
	zD = m.G11
	oP = base.B2i32(G == zD)
gR:
	oQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < oQ {
		goto cz
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = oR
	if oR != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
cz:
	if oP == 0 {
		goto gS
	}
	oS = m.G1
	oT = oS + 817060
	oU = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[291])))
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	if oV < 1073741824 {
		o0 = oV
		o1 = oT
		o2 = oU
		goto cA
	}
	f8 = oT
cB:
	zE = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zE
	zF = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[242])))
	aM = Fn7338(m, zG)
	a = m.M
	if aM == 0 {
		g = f7
		h = aL
		goto b
	}
	o3 = 0
	zH = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[292])))
	zJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	zK = m.Env.PyObject_SetItem(m, aM, zI, zJ)
	a = m.M
	if o3 <= zK {
		goto gT
	}
	aR = o3
	aS = aL
	aT = aM
	aU = 0
	goto g
gB:
	f0 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f0
	bI = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	os = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < os {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = os + 1
gU:
	ot = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ot {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = ot + 1
gV:
	f1 = 1
	f2 = b + 12
	ou = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ou {
		c2 = f1
		at = bI
		c3 = f2
		goto R
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ov
	if ov != 0 {
		c2 = f1
		at = bI
		c3 = f2
		goto R
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	c2 = f1
	at = bI
	c3 = f2
	goto R
gC:
	oz = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < oz {
		goto cC
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = oA
	if oA != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cC:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	oB = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < oB {
		goto cD
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = oC
	if oC != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto cm
gN:
	zt = m.Env.PyObject_GetAttr(m, ac, oD)
	a = m.M
	Q = zt
	goto gO
gP:
	f4 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f4
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	oH = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < oH {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = oH + 1
gW:
	oI = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < oI {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = oI + 1
gX:
	f5 = 2
	f6 = b + 12
	oJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < oJ {
		au = bJ
		c6 = f5
		c7 = f6
		goto T
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = oK
	if oK != 0 {
		au = bJ
		c6 = f5
		c7 = f6
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	au = bJ
	c6 = f5
	c7 = f6
	goto T
gQ:
	oN = 0
	oO = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if oN <= oO {
		oP = oO
		goto gR
	}
	gM = aL
	gN = G
	gO = oN
	goto S
cA:
	*(*int32)(unsafe.Add(a, uint32(o2))) = o0 + 1
	f8 = o1
	goto cB
gS:
	oW = m.G1
	oX = oW + 815764
	oY = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[260])))
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	if 1073741823 < oZ {
		f8 = oX
		goto cB
	}
	o0 = oZ
	o1 = oX
	o2 = oY
	goto cA
gT:
	o4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < o4 {
		goto cE
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = o5
	if o5 != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cE:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	o6 = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < o6 {
		goto cF
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = o7
	if o7 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
cF:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bK
	c8 = 567
	zL = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[242])))
	ad = Fn7338(m, zM)
	a = m.M
	if ad == bK {
		g = bK
		h = c8
		goto b
	}
	zN = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[289])))
	zO = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	o9 = *(*int32)(unsafe.Add(a, uint32(zO)+72))
	if o9 == 0 {
		goto gY
	}
	zP = m.T0[o9].(func(*base.Module, int32, int32) int32)(m, ad, o8)
	a = m.M
	ga = zP
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ga
	if ga != 0 {
		goto g0
	}
	aR = bK
	aS = c8
	aT = 0
	aU = ad
	goto g
gY:
	zQ = m.Env.PyObject_GetAttr(m, ad, o8)
	a = m.M
	ga = zQ
	goto gZ
g0:
	pa = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < pa {
		goto cG
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = pb
	if pb != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cG:
	zR = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[271])))
	bL = Fn7338(m, zS)
	a = m.M
	if bL == 0 {
		g = bK
		h = c8
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	zT = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	zU = m.G28
	if zT == zU {
		goto g1
	}
	bN = 0
	c9 = -2147483646
	da = E
U:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bN
	zV = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = zW
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bL
	zX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	zY = Fn7342(m, zX, da, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zY
	Fn7327(m, bN)
	a = m.M
	pg = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < pg {
		goto cH
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ph
	if ph != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
cH:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pi = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < pi {
		goto cI
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = pj
	if pj != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
cI:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gh
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if A == gh {
		az = gh
		aA = c8
		goto d
	}
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = db
	zZ = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[243])))
	bO = Fn7338(m, z0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bO
	gi = 568
	if bO == db {
		b6 = db
		b7 = gi
		goto h
	}
	z1 = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[252])))
	z2 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	pl = *(*int32)(unsafe.Add(a, uint32(z2)+72))
	if pl == 0 {
		goto g2
	}
	z3 = m.T0[pl].(func(*base.Module, int32, int32) int32)(m, bO, pk)
	a = m.M
	gj = z3
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gj
	if gj == 0 {
		b6 = db
		b7 = gi
		goto h
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pm = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < pm {
		goto cJ
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = pn
	if pn != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
cJ:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gl
	z5 = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z7 = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[261])))
	po = Fn7339(m, z6, z7)
	a = m.M
	if po < gl {
		qZ = gl
		q0 = gi
		goto cK
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pp = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < pp {
		goto cL
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = pq
	if pq != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if po != 0 {
		goto g4
	}
	aP = A
	bZ = 0
g5:
	dm = 581
	AQ = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[294])))
	ah = Fn7338(m, AR)
	a = m.M
	if ah != 0 {
		goto g6
	}
	gv = 0
	i = gv
	j = dm
	e = gv
	f = gv
	k = bZ
	l = aP
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
g1:
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(gb)+12))
	pc = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < pc {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = pc + 1
g7:
	pd = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < pd {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = pd + 1
g8:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gc
	ge = 3
	gf = b + 12
	pe = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < pe {
		bN = bM
		c9 = ge
		da = gf
		goto U
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = pf
	if pf != 0 {
		bN = bM
		c9 = ge
		da = gf
		goto U
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
	bN = bM
	c9 = ge
	da = gf
	goto U
i:
	q1 = 0
	i = b8
	j = b9
	e = ca
	f = q1
	k = q1
	l = A
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
h:
	b8 = b6
	b9 = b7
	ca = 0
	goto i
g2:
	z4 = m.Env.PyObject_GetAttr(m, bO, pk)
	a = m.M
	gj = z4
	goto g3
cK:
	b8 = qZ
	b9 = q0
	ca = 0
	goto i
V:
	b6 = 0
	b7 = gK
	goto h
cM:
	qY = 0
	i = qX
	j = pQ
	e = qY
	f = qY
	k = aw
	l = A
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
cN:
	qW = 0
	i = qV
	j = di
	e = qW
	f = R
	k = qW
	l = A
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
g4:
	z8 = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[295])))
	ae = Fn7338(m, z9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	pr = 569
	if ae == 0 {
		gK = pr
		goto V
	}
	Aa = m.G11
	if ae == Aa {
		goto cO
	}
	Ab = m.G12
	if ae == Ab {
		goto cO
	}
	Ac = m.G5
	if ae != Ac {
		goto g9
	}
cO:
	Ad = m.G11
	pu = base.B2i32(ae != Ad)
	dc = ae
ha:
	pv = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < pv {
		goto cP
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = pw
	if pw != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
cP:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aN
	Af = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[243])))
	s = Fn7338(m, Ag)
	a = m.M
	if pu != 0 {
		goto hb
	}
	bP = 573
	if s == 0 {
		b6 = aN
		b7 = bP
		goto h
	}
	Ah = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[244])))
	Ai = *(*int32)(unsafe.Add(a, uint32(s)+4))
	py = *(*int32)(unsafe.Add(a, uint32(Ai)+72))
	if py == 0 {
		goto hc
	}
	Aj = m.T0[py].(func(*base.Module, int32, int32) int32)(m, s, px)
	a = m.M
	H = Aj
hd:
	if H != 0 {
		goto he
	}
	pz = 0
	i = aN
	j = bP
	e = pz
	f = s
	k = pz
	l = A
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
g9:
	ps = 0
	pt = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if pt < ps {
		qZ = ps
		q0 = pr
		goto cK
	}
	Ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pu = base.B2i32(pt == 0)
	dc = Ae
	goto ha
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	aP = bX
	bZ = bY
	goto g5
cQ:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	bX = ql
	bY = qm
	goto j
hb:
	di = 580
	if s == 0 {
		b6 = aN
		b7 = di
		goto h
	}
	AD = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[244])))
	AE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	p3 = *(*int32)(unsafe.Add(a, uint32(AE)+72))
	if p3 == 0 {
		goto hf
	}
	AF = m.T0[p3].(func(*base.Module, int32, int32) int32)(m, s, p2)
	a = m.M
	R = AF
hg:
	if R != 0 {
		goto hh
	}
	b8 = aN
	b9 = di
	ca = s
	goto i
hc:
	Ak = m.Env.PyObject_GetAttr(m, s, px)
	a = m.M
	H = Ak
	goto hd
he:
	pA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < pA {
		goto cR
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = pB
	if pB != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	pC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < pC {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = pC + 1
hi:
	pD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pD
	Al = m.G1
	Am = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[296])))
	af = Fn7338(m, Am)
	a = m.M
	if af == 0 {
		b8 = pD
		b9 = bP
		ca = H
		goto i
	}
	An = *(*int32)(unsafe.Add(a, uint32(af)+4))
	Ao = m.G28
	if An == Ao {
		goto hj
	}
	dd = -2147483648
	bS = 0
	av = af
	de = E
W:
	pI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pI
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bS
	bT = Fn7342(m, av, de, dd)
	a = m.M
	Fn7327(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pI
	pJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < pJ {
		goto cS
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = pK
	if pK != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cS:
	if bT != 0 {
		goto hk
	}
	b8 = 0
	b9 = bP
	ca = H
	goto i
hj:
	bQ = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(af)+12))
	pE = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < pE {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = pE + 1
hl:
	pF = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < pF {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = pF + 1
hm:
	gn = 1
	gp = b + 12
	pG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < pG {
		dd = gn
		bS = bR
		av = bQ
		de = gp
		goto W
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = pH
	if pH != 0 {
		dd = gn
		bS = bR
		av = bQ
		de = gp
		goto W
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	dd = gn
	bS = bR
	av = bQ
	de = gp
	goto W
hk:
	Ap = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Ap
	Aq = m.G1
	Ar = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT
	pL = 0
	As = m.Env.PyObject_VectorcallMethod(m, Ar, b+12, int32(-2147483646), pL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = As
	At = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn7327(m, At)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pL
	pM = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < pM {
		goto cT
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = pN
	if pN != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
cT:
	pO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < pO {
		goto cU
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = pP
	if pP != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cU:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aw == 0 {
		gK = bP
		goto V
	}
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = df
	pQ = 574
	Au = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[243])))
	ag = Fn7338(m, Av)
	a = m.M
	if ag == df {
		qX = df
		goto cM
	}
	Aw = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[244])))
	Ax = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	pS = *(*int32)(unsafe.Add(a, uint32(Ax)+72))
	if pS == 0 {
		goto hn
	}
	Ay = m.T0[pS].(func(*base.Module, int32, int32) int32)(m, ag, pR)
	a = m.M
	gq = Ay
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gq
	if gq != 0 {
		goto hp
	}
	i = df
	j = pQ
	e = 0
	f = ag
	k = aw
	l = A
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
hn:
	Az = m.Env.PyObject_GetAttr(m, ag, pR)
	a = m.M
	gq = Az
	goto ho
hp:
	pT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < pT {
		goto cV
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = pU
	if pU != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
cV:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pV = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < pV {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = pV + 1
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dg
	pW = 0
	AA = m.G1
	AB = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[298])))
	AC = m.Env.PyObject_VectorcallMethod(m, AB, b+12, int32(-2147483645), pW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = AC
	Fn7327(m, dg)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pX = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < pX {
		goto cW
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = pY
	if pY != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
cW:
	pZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pZ
	dh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dh == pZ {
		qX = pW
		goto cM
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < p0 {
		bX = dh
		bY = aw
		goto j
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = p1
	if p1 == 0 {
		ql = dh
		qm = aw
		goto cQ
	}
	bX = dh
	bY = aw
	goto j
hf:
	AG = m.Env.PyObject_GetAttr(m, s, p2)
	a = m.M
	R = AG
	goto hg
hh:
	p4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < p4 {
		goto cX
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = p5
	if p5 != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	p6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < p6 {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = p6 + 1
hr:
	AH = m.G1
	AI = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[296])))
	S = Fn7338(m, AI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	if S == 0 {
		qV = aN
		goto cN
	}
	AJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	AK = m.G28
	if AJ == AK {
		goto hs
	}
	ax = S
	dj = -2147483648
	bV = 0
	dk = E
X:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bV
	bW = Fn7342(m, ax, dk, dj)
	a = m.M
	Fn7327(m, bV)
	a = m.M
	qb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < qb {
		goto cY
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = qc
	if qc != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
cY:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gu
	if bW == gu {
		qV = gu
		goto cN
	}
	AL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = AL
	AM = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bW
	qd = 0
	AO = m.Env.PyObject_VectorcallMethod(m, AN, b+12, int32(-2147483646), qd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = AO
	AP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn7327(m, AP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qd
	qe = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < qe {
		goto cZ
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = qf
	if qf != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cZ:
	qg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < qg {
		goto c0
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = qh
	if qh != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
c0:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dl == 0 {
		gK = di
		goto V
	}
	qi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < qi {
		bX = dl
		bY = 0
		goto j
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = qj
	qk = 0
	if qj != 0 {
		bX = dl
		bY = qk
		goto j
	}
	ql = dl
	qm = qk
	goto cQ
hs:
	aO = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+12))
	p7 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < p7 {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = p7 + 1
ht:
	p8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < p8 {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = p8 + 1
hu:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO
	gs = 1
	gt = b + 12
	p9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < p9 {
		ax = aO
		dj = gs
		bV = bU
		dk = gt
		goto X
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = qa
	if qa != 0 {
		ax = aO
		dj = gs
		bV = bU
		dk = gt
		goto X
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	ax = aO
	dj = gs
	bV = bU
	dk = gt
	goto X
g6:
	AS = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	AT = m.G28
	if AS == AT {
		goto hv
	}
	gy = 0
	b0 = ah
	qr = -2147483647
	qs = E
hw:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gy
	AU = Fn7342(m, b0, qs, qr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = AU
	Fn7327(m, gy)
	a = m.M
	qt = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < qt {
		goto c1
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = qu
	if qu != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
c1:
	gz = 0
	AV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if AV == gz {
		b4 = gz
		b5 = dm
		goto k
	}
	AW = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[242])))
	aQ = Fn7338(m, AX)
	a = m.M
	if aQ == 0 {
		b4 = gz
		b5 = dm
		goto k
	}
	qv = 0
	AY = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[293])))
	A0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	A1 = m.Env.PyObject_SetItem(m, aQ, AZ, A0)
	a = m.M
	if qv <= A1 {
		goto hx
	}
	gH = qv
	gI = dm
	gJ = aQ
c2:
	i = gH
	j = gI
	e = gJ
	f = 0
	k = bZ
	l = aP
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
hv:
	gw = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	qn = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < qn {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = qn + 1
hy:
	qo = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < qo {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = qo + 1
hz:
	qp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < qp {
		goto c3
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = qq
	if qq != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
c3:
	gy = gx
	b0 = gw
	qr = 2
	qs = b + 12
	goto hw
k:
	gH = b4
	gI = b5
	gJ = 0
	goto c2
hx:
	qw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < qw {
		goto c4
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = qx
	if qx != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
c4:
	gA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	qy = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < qy {
		goto c5
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = qz
	if qz != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
c5:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dn
	A2 = m.G1
	A3 = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[245])))
	b1 = Fn7338(m, A3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b1
	gB = 585
	if b1 == dn {
		b4 = dn
		b5 = gB
		goto k
	}
	A4 = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[299])))
	A5 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	qB = *(*int32)(unsafe.Add(a, uint32(A5)+72))
	if qB == 0 {
		goto hA
	}
	A6 = m.T0[qB].(func(*base.Module, int32, int32) int32)(m, b1, qA)
	a = m.M
	ay = A6
hB:
	if ay == 0 {
		b4 = dn
		b5 = gB
		goto k
	}
	gC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	qC = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < qC {
		goto c6
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = qD
	if qD != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
c6:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gD
	A8 = m.G1
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[300])))
	qE = Fn7339(m, ay, A9)
	a = m.M
	if gD <= qE {
		goto hC
	}
	gH = gD
	gI = gB
	gJ = ay
	goto c2
hA:
	A7 = m.Env.PyObject_GetAttr(m, b1, qA)
	a = m.M
	ay = A7
	goto hB
hC:
	qF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < qF {
		goto c7
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = qG
	if qG != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
c7:
	qH = 0
	if qE == qH {
		b3 = qH
		goto o
	}
	gE = 0
	Ba = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[301])))
	I = Fn7335(m, Bb, gE, gE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	if I != 0 {
		goto hD
	}
	b4 = gE
	b5 = 586
	goto k
Y:
	qU = 0
	i = gG
	j = gF
	e = qU
	f = qU
	k = bZ
	l = aP
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
o:
	qP = m.G1
	Bi = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[241])))
	Bj = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[302])))
	Bk = m.G11
	Bl = m.Env.PyDict_SetItem(m, Bi, Bj, Bk)
	a = m.M
	if 0 <= Bl {
		goto hE
	}
	gF = 590
	gG = b3
	goto Y
hD:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	qI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < qI {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = qI + 1
hF:
	qJ = 587
	Bc = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[242])))
	b2 = Fn7338(m, Bd)
	a = m.M
	if b2 == 0 {
		gF = qJ
		gG = I
		goto Y
	}
	Be = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Be
	Bf = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b2
	qK = 0
	do = m.Env.PyObject_VectorcallMethod(m, Bg, b+12, int32(-2147483646), qK)
	a = m.M
	Bh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn7327(m, Bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = qK
	qL = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < qL {
		goto c8
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = qM
	if qM != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
c8:
	if do == 0 {
		gF = qJ
		gG = I
		goto Y
	}
	qN = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < qN {
		b3 = I
		goto o
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = qO
	if qO != 0 {
		b3 = I
		goto o
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	b3 = I
	goto o
hE:
	qQ = m.G5
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	if 1073741823 < qR {
		qT = qQ
		goto hG
	}
	qS = m.G5
	*(*int32)(unsafe.Add(a, uint32(qS))) = qR + 1
	qT = qS
hG:
	cb = b3
	se = qT
	cc = bZ
	cd = aP
	ce = x
	cf = y
	cg = z
	ch = v
	ci = w
	goto db
}
