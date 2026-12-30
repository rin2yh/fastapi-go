//go:build !arm64 && !amd64

package p10

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p9"
	"math"
	"unsafe"
)

func Fn1048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aG, b, i, aH, n, B, C, o, J, j, p, k, q, K, D, r int32
	var L, N, O, P, E, aI, d, e, g, h, Q, R, s, t, S, F int32
	var T, U, V, u, W, G, X, Y, Z, v, aa, ab, ac, ad, w, ae int32
	var af, ag, ah, x, ai, aj, ak, y, al, am, an, ao, ap, aJ, aq, aK int32
	var H, f, aL, ar, z, l, as, at, au, av, aw, aM, I, ax, ay, aN int32
	var az, aO, aP, aA, aQ, aB, aR, aC, aS, aD, A, aE, aF, c int32
	aG = m.G0
	b = aG - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	B = l1 + 16
	C = aH + i
j:
	o = 0
	J = Fn4244(m, B, i, l2, o, 20161536, o, 4, o, o, b)
	a = m.M
	if J != 0 {
		j = J
		p = C
		goto k
	}
	c = -1
a:
	m.G0 = b + 32
	return c
k:
	k = 0
	if p == k {
		d = k
		e = k
		g = k
		h = k
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if q == 0 {
		D = p
		goto l
	}
	K = p + -1
	if K != 0 {
		D = K
		goto l
	}
	N = 0
u:
	O = 0
	d = O
	e = q
	g = N
	h = O
c:
	Q = 20198636
	R = l0 + 8
	s = *(*int32)(unsafe.Add(a, uint32(R)))
	if e == Q {
		goto v
	}
	t = e
w:
	if t == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
m:
	if g == Q {
		goto x
	}
	F = g
y:
	*(*int32)(unsafe.Add(a, uint32(R))) = t
	if s == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = U
	if U != 0 {
		goto d
	}
	Fn2144(m, s)
	a = m.M
d:
	V = l0 + 12
	u = *(*int32)(unsafe.Add(a, uint32(V)))
	if F == 0 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
n:
	if h == 20198636 {
		goto z
	}
	G = h
A:
	*(*int32)(unsafe.Add(a, uint32(V))) = F
	if u == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = Y
	if Y != 0 {
		goto e
	}
	Fn2144(m, u)
	a = m.M
e:
	Z = l0 + 16
	v = *(*int32)(unsafe.Add(a, uint32(Z)))
	if G == 0 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
o:
	*(*int32)(unsafe.Add(a, uint32(Z))) = G
	if v == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ac
	if ac != 0 {
		goto f
	}
	Fn2144(m, v)
	a = m.M
f:
	ad = l0 + 20
	w = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if w == ae {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ag
	if ag != 0 {
		goto g
	}
	Fn2144(m, w)
	a = m.M
g:
	ah = l0 + 24
	x = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if x == ai {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	if ak != 0 {
		goto h
	}
	Fn2144(m, x)
	a = m.M
h:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	if d == y {
		goto p
	}
	if d == 20198636 {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	f = d
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aL != 20161212 {
		goto C
	}
	ar = l0 + 20
	z = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = f
	l = 0
	if z == l {
		c = l
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < as {
		c = l
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = at
	if at != 0 {
		c = l
		goto a
	}
	Fn2144(m, z)
	a = m.M
	c = l
	goto a
t:
	n = l1 + 16
	if n == 0 {
		B = n
		C = i
		goto j
	}
	if 5 <= uint32(i) {
		B = n
		C = i
		goto j
	}
	j = n
	p = i
	goto k
q:
	E = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if 1 < uint32(P) {
		goto r
	}
	if E == 0 {
		goto r
	}
	d = 0
	e = q
	g = r
	h = E
	goto c
l:
	r = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if r == 0 {
		P = D
		goto q
	}
	L = D + -1
	if L != 0 {
		P = L
		goto q
	}
	N = r
	goto u
r:
	aI = *(*int32)(unsafe.Add(a, uint32(j+12)))
	d = aI
	e = q
	g = r
	h = E
	goto c
v:
	t = 0
	goto w
x:
	F = 0
	goto y
z:
	G = 0
	goto A
p:
	if t == 0 {
		f = y
		goto b
	}
	am = Fn2158(m, e, 20278032, b+28)
	a = m.M
	if am < 0 {
		c = am
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if an != 20198636 {
		H = an
		goto D
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	if 1073741823 < ap {
		f = ao
		goto b
	}
	aJ = 0
	aq = ap + -1
	*(*int32)(unsafe.Add(a, _consts[0])) = aq
	if aq != 0 {
		f = aJ
		goto b
	}
	Fn2144(m, 20198636)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	H = aK
D:
	if H == 0 {
		f = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = 1
	f = H
	goto b
C:
	if f != 0 {
		aw = f
		goto E
	}
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	if 1073741823 < au {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = au + 1
F:
	av = 20198636
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = av
	aw = av
E:
	aM = Fn2171(m, l0, 20278032, aw)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ay
	if ay != 0 {
		goto s
	}
	Fn2144(m, I)
	a = m.M
s:
	if -1 < aM {
		c = 0
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if aN != 0 {
		c = -1
		goto a
	}
	az = 0
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = *(*int32)(unsafe.Add(a, uint32(aP+88)))
	if aA == az {
		aB = az
		goto G
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	aB = aQ
G:
	aR = Fn4118(m, aB, aO)
	a = m.M
	if aR == 0 {
		c = -1
		goto a
	}
	aC = 0
	aS = *(*int32)(unsafe.Add(a, _consts[2]))
	aD = aS + 88
	A = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC
	if A == aC {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto i
	}
	Fn2144(m, A)
	a = m.M
i:
	c = 0
	goto a
}
func Fn8997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var HP, b, nt, c, HQ, HR, HS, HT, HU, HV, HW, HX, eQ, dU, b0, nu int32
	var HY, nv, HZ, eR, nw, H0, b1, nx, H1, ny, H2, nz, nA, nB, H3, H4 int32
	var H5, H6, H7, H8, H9, iK, dV, b2, nC, Ia, nD, Ib, eS, nE, Ic, b3 int32
	var nF, Id, nG, Ie, nH, nI, nJ, If, Ig, Ih, Ii, Ij, nK, nL, b4, nM int32
	var nN, Ik, b5, a2, iL, nO, dW, nP, nQ, eT, Il, Im, In, iM, nR, eU int32
	var eV, nS, Io, Ip, Iq, dX, iN, Ir, b6, Is, nT, It, Iu, Iv, Iw, nU int32
	var nV, iO, iP, Ix, a3, Iy, Iz, nW, IA, IB, IC, eW, nX, ID, b7, nY int32
	var IE, nZ, IF, n0, n1, n2, IG, IH, II, eX, IJ, n3, IK, b8, n4, IL int32
	var n5, IM, n6, n7, n8, IN, iQ, n9, IO, iR, IP, iS, iT, IQ, a4, IR int32
	var IS, oa, IT, IU, eY, ob, IV, b9, oc, IW, od, IX, oe, of, og, IY int32
	var IZ, iU, I0, h, I1, I2, I3, oh, I4, iV, oi, ca, I5, eZ, oj, I6 int32
	var e0, I7, iW, ok, I8, I9, iX, Ja, iY, Jb, a5, Jc, Jd, ol, Je, Jf int32
	var Jg, Jh, iZ, om, Ji, i0, Jj, on, Jk, Jl, Jm, Jn, i1, oo, Jo, i2 int32
	var Jp, op, Jq, e1, oq, Jr, cb, or, Js, os, Jt, ot, ou, ov, a6, dY int32
	var Ju, e2, Jv, dZ, e3, Jw, Jx, Jy, d0, i3, Jz, a7, JA, JB, ow, JC int32
	var JD, ox, JE, i4, oy, JF, i5, JG, JH, e4, oz, JI, cc, oA, JJ, oB int32
	var JK, oC, oD, oE, oF, i6, cd, oG, JL, JM, oH, oI, oJ, i7, JN, a8 int32
	var JO, JP, oK, JQ, JR, JS, e5, oL, JT, ce, oM, JU, oN, JV, oO, oP int32
	var oQ, oR, i8, cf, oS, JW, JX, oT, oU, oV, i9, JY, a9, JZ, J0, oW int32
	var J1, J2, J3, e6, oX, J4, cg, oY, J5, oZ, J6, o0, o1, o2, e7, J7 int32
	var J8, o3, ja, J9, ba, Ka, Kb, o4, Kc, Kd, e8, o5, Ke, ch, o6, Kf int32
	var o7, Kg, o8, o9, pa, pb, pc, e9, Kh, j, pd, Ki, Kj, Kk, Kl, Km int32
	var Kn, Ko, Kp, pe, pf, d1, Kq, Kr, pg, jb, Ks, bb, Kt, Ku, ph, Kv int32
	var Kw, fa, pi, Kx, ci, pj, Ky, pk, Kz, pl, pm, pn, po, pp, KA, pq int32
	var pr, jc, KB, KC, z, KD, KE, ay, ps, jd, KF, bc, KG, KH, pt, KI int32
	var KJ, fb, pu, KK, cj, pv, KL, pw, KM, px, py, pz, pA, pB, KN, pC int32
	var pD, je, KO, jf, KP, bd, KQ, KR, pE, KS, KT, fc, pF, KU, ck, pG int32
	var KV, pH, KW, pI, pJ, pK, KX, jg, KY, o, pL, KZ, K0, K1, fd, d2 int32
	var K2, pM, K3, jh, pN, K4, be, K5, K6, pO, K7, K8, K9, La, Lb, fe int32
	var pP, Lc, cl, pQ, Ld, pR, Le, pS, pT, pU, ji, Lf, Lg, A, Lh, Li int32
	var az, pV, jj, Lj, bf, Lk, Ll, pW, Lm, Ln, ff, pX, Lo, cm, pY, Lp int32
	var pZ, Lq, p0, p1, p2, p3, p4, Lr, p5, p6, u, Ls, Lt, p7, jk, Lu int32
	var Lv, Lw, bg, Lx, Ly, p8, Lz, LA, fg, p9, LB, cn, qa, LC, qb, LD int32
	var qc, qd, qe, qf, qg, LE, qh, LF, fh, LG, fi, qi, LH, qj, qk, LI int32
	var LJ, LK, ql, qm, jl, LL, LM, qn, LN, bh, LO, LP, qo, LQ, LR, LS int32
	var fj, qp, LT, co, qq, LU, qr, LV, qs, qt, qu, LW, fk, fl, qv, ad int32
	var jm, qw, jn, jo, qx, qy, qz, jp, qA, LX, qB, jq, jr, qC, js, LY int32
	var LZ, L0, bi, L7, Ma, qD, Mb, Mc, fm, qE, Md, cp, qF, Me, qG, Mf int32
	var qH, qI, qJ, qK, qL, Mg, qM, Mh, qN, Mi, Q, aA, fn, Mj, Mk, Ml int32
	var fo, qO, qP, an, qQ, Mm, p, qR, fp, Mn, Mo, Mp, Mq, fq, Mr, Ms int32
	var Mt, ae, Mu, Mv, Mw, Mx, My, Mz, fr, MA, MB, MC, MD, qS, ME, MF int32
	var jt, qT, qU, qV, qW, qX, qY, ju, qZ, q0, MG, q1, q2, af, jv, q3 int32
	var jw, jx, q4, q5, q6, jy, q7, MH, q8, jz, jA, q9, jB, MI, MJ, MK int32
	var bj, ML, MM, ra, MN, MO, fs, rb, MP, cq, rc, MQ, rd, MR, re, rf int32
	var rg, rh, ri, MS, rj, MT, MU, R, rk, aB, ft, MV, MW, MX, fu, rl int32
	var rm, ao, rn, MY, q, ro, fv, MZ, M0, M1, M2, fw, M3, M4, M5, ag int32
	var M6, M7, M8, M9, Na, Nb, fx, Nc, Nd, Ne, Nf, rp, Ng, Nh, jC, rq int32
	var rr, rs, rt, ru, rv, jD, rw, rx, Ni, ry, rz, S, Nj, rA, Nk, ap int32
	var Nl, rB, Nm, Nn, F, rC, rD, No, rE, Np, rF, Nq, rG, Nr, rH, Ns int32
	var Nt, rI, aC, rJ, jE, rK, Nu, bk, Nv, Nw, rL, Nx, Ny, fy, rM, Nz int32
	var cr, rN, NA, rO, NB, rP, rQ, rR, rS, rT, cs, NC, ct, rU, fz, ND int32
	var NE, NF, fA, rV, rW, rX, NG, rY, NH, fB, fC, rZ, NI, r0, r1, ah int32
	var NJ, NK, r2, jF, NL, NM, NN, bl, NO, NP, r3, NQ, NR, fD, r4, NS int32
	var cu, r5, NT, r6, NU, r7, r8, r9, sa, sb, NV, sc, NW, NX, sd, jG int32
	var NY, se, fE, sf, NZ, jH, N0, N1, aq, sg, jI, sh, N2, N3, N4, N5 int32
	var jJ, si, sj, N6, N7, N8, sk, d3, N9, fF, Oa, sl, Ob, cv, sm, Oc int32
	var sn, Od, so, sp, sq, Oe, sr, Of, Og, Oh, Oi, Oj, Ok, fG, Ol, Om int32
	var On, Oo, ss, fH, jK, st, bm, Op, Oq, Or, Os, aD, Ot, jL, su, Ou int32
	var jM, Ov, Ow, Ox, sv, Oy, Oz, OA, OB, OC, OD, OE, OF, OG, OH, jN int32
	var sw, sx, sy, sz, jO, sA, sB, OI, OJ, jP, sC, sD, sE, sF, OK, sG int32
	var OL, OM, aE, ON, OO, sH, sI, fI, jQ, sJ, jR, jS, sK, sL, sM, jT int32
	var sN, OP, sO, jU, jV, d4, jW, OQ, OR, OS, bn, OT, OU, sP, OV, OW int32
	var OX, fJ, sQ, OY, cw, sR, OZ, sS, O0, sT, sU, sV, cx, O1, cy, sW int32
	var fK, O2, O3, O4, fL, sX, O5, k, O6, sY, sZ, s0, O7, O8, jX, s1 int32
	var s2, jY, s3, aF, s4, jZ, s5, O9, w, s6, T, Pa, Pb, s7, s8, fM int32
	var s9, ta, tb, j0, tc, j1, td, Pc, Pd, Pe, bo, Pf, Pg, Ph, Pi, Pj int32
	var Pk, Pl, te, d5, Pm, fN, Pn, tf, Po, cz, tg, Pp, th, Pq, ti, tj int32
	var tk, Pr, tl, Ps, Pt, Pu, Pv, Pw, Px, fO, Py, Pz, PA, PB, tm, fP int32
	var j2, tn, bp, PC, PD, PE, PF, aG, PG, j3, to, PH, j4, PI, PJ, PK int32
	var tp, PL, PM, PN, PO, PP, PQ, PR, PS, PT, PU, j5, tq, tr, ts, tt int32
	var PV, PW, j6, tu, tv, tw, tx, ty, tz, tA, tB, tC, PX, PY, B, cA int32
	var PZ, cB, tD, fQ, P0, P1, P2, fR, tE, P3, P4, tF, tG, j7, P5, P6 int32
	var tH, P7, bq, P8, P9, tI, Qa, Qb, Qc, fS, tJ, Qd, cC, tK, Qe, tL int32
	var Qf, tM, tN, tO, l, Qg, tP, tQ, tR, tS, tT, Qh, Qi, j8, tU, tV int32
	var j9, tW, aH, tX, ka, tY, Qj, x, tZ, U, Qk, Ql, t0, t1, fT, t2 int32
	var t3, t4, kb, t5, kc, t6, Qm, Qn, Qo, br, Qp, Qq, Qr, Qs, Qt, Qu int32
	var Qv, t7, d6, Qw, fU, Qx, t8, Qy, cD, t9, Qz, ua, QA, ub, uc, ud int32
	var QB, ue, QC, QD, QE, QF, QG, QH, fV, QI, QJ, QK, QL, uf, fW, kd int32
	var ug, bs, QM, QN, QO, QP, aI, QQ, ke, uh, QR, kf, QS, QT, QU, ui int32
	var QV, QW, QX, QY, QZ, Q0, Q1, Q2, Q3, Q4, kg, uj, uk, ul, um, Q5 int32
	var Q6, kh, un, uo, up, uq, ur, us, ut, uu, uv, Q7, Q8, fX, Q9, Ra int32
	var uw, ki, Rb, Rc, ux, Rd, bt, Re, Rf, uy, Rg, Rh, Ri, fY, uz, Rj int32
	var cE, uA, Rk, uB, Rl, uC, uD, uE, Rm, Rn, kj, uF, Ro, d7, kk, Rp int32
	var uG, fZ, uH, Rq, kl, Rr, Rs, ar, uI, km, uJ, Rt, Ru, Rv, Rw, kn int32
	var uK, uL, Rx, Ry, Rz, uM, d8, RA, f0, RB, uN, RC, cF, uO, RD, uP int32
	var RE, uQ, uR, uS, RF, uT, RG, RH, RI, RJ, RK, RL, f1, RM, RN, RO int32
	var RP, uU, f2, ko, uV, bu, RQ, RR, RS, RT, aJ, RU, kp, uW, RV, kq int32
	var RW, RX, RY, uX, RZ, R0, R1, R2, R3, R4, R5, R6, R7, R8, kr, uY int32
	var uZ, u0, u1, ks, u2, u3, R9, Sa, kt, u4, u5, u6, u7, Sb, u8, Sc int32
	var Sd, aK, Se, Sf, u9, Sg, ku, Sh, V, kv, bv, va, Si, cG, vb, f3 int32
	var Sj, Sk, Sl, f4, Sm, Sn, cH, d9, So, Sp, Sq, Sr, cI, Ss, kw, St int32
	var bw, Su, f5, vc, kx, f6, ky, vd, kz, Sv, Sw, cJ, Sx, Sy, Sz, SA int32
	var SB, ve, SC, SD, bx, vf, vg, SE, SF, SG, SH, f7, f8, SI, ea, SJ int32
	var kA, f9, SK, SL, SM, cK, ga, vh, SN, vi, SO, SP, vj, SQ, SR, SS int32
	var ST, gb, SU, SV, SW, SX, SY, SZ, vk, S0, S1, by, vl, vm, S2, S3 int32
	var S4, S5, vn, bz, S6, vo, S7, kB, gc, S8, S9, Ta, Tb, Tc, Td, vp int32
	var cL, vq, Te, vr, Tf, vs, vt, vu, Tg, Th, Ti, Tj, Tk, vv, Tl, Tm int32
	var bA, vw, vx, Tn, To, Tp, Tq, vy, vz, Tr, vA, Ts, kC, gd, Tt, Tu int32
	var Tv, cM, ge, vB, cN, gf, vC, aL, L, vD, Tw, Tx, Ty, Tz, vE, TA int32
	var as, vF, kD, TB, vG, kE, kF, TC, gg, TD, vH, TE, eb, vI, vJ, ec int32
	var gh, vK, vL, vM, kG, vN, TF, TG, vO, vP, TH, ed, TI, TJ, TK, TL int32
	var TM, aM, gi, vQ, vR, vS, vT, ee, vU, TN, TO, TP, gj, vV, TQ, TR int32
	var TS, TT, gk, vW, vX, vY, vZ, cO, kH, TU, TV, cP, TW, kI, TX, bB int32
	var TY, gl, v0, kJ, gm, kK, v1, kL, TZ, T1, cQ, T2, T3, T4, W, T5 int32
	var T6, T7, T8, cR, T9, kM, Ua, bC, Ub, gn, v2, kN, gp, kO, v3, kP int32
	var Uc, Ud, cS, Ue, Uf, v4, v5, y, Ug, Uh, v6, Ui, Uj, Uk, kQ, gq int32
	var Ul, bD, kR, v7, v8, Um, v9, wa, kS, kT, Un, Uo, Up, Uq, Ur, kU int32
	var Us, Ut, Uu, at, Uv, wb, Uw, Ux, G, wc, wd, Uy, we, Uz, wf, UA int32
	var wg, UB, wh, UC, UD, gr, UE, UF, wi, UG, UH, UI, UJ, gs, UK, UL int32
	var UM, kV, wj, aN, cT, wk, wl, kW, au, wm, bE, g, wn, UN, kX, gt int32
	var UO, UP, UQ, wo, UR, US, UT, ef, gu, wp, UU, wq, UV, UW, cU, gv int32
	var wr, ws, UX, UY, UZ, wt, wu, gw, wv, ww, ai, U0, X, wx, U1, U2 int32
	var wy, wz, U3, U4, aj, kY, kZ, wA, gx, wB, U5, H, cV, wC, wD, wE int32
	var U6, U7, U8, U9, Va, Vb, Vc, Vd, Ve, Vf, r, Vg, k0, wF, Vh, Vi int32
	var wG, Vj, wH, Vk, wI, wJ, wK, Vl, Vm, gy, wL, wM, bF, bG, wN, Vn int32
	var Vo, wO, wP, Vp, wQ, Vq, Vr, wR, wS, wT, wU, wV, Vs, Vt, wW, wX int32
	var wY, bH, Vu, aO, Vv, k1, wZ, Vw, k2, Vx, Vy, Vz, w0, VA, VB, VC int32
	var VD, VE, VF, w1, w2, VG, VH, w3, w4, k3, w5, w6, w7, w8, gz, gA int32
	var w9, xa, xb, xc, gB, xd, xe, VI, aP, N, Y, Z, VJ, VK, xf, xg int32
	var k4, xh, xi, xj, xk, xl, xm, eg, cW, xn, VL, aQ, VM, VN, aR, VO int32
	var VP, ak, VQ, VR, VS, VT, VU, VV, k5, xo, VW, k6, VX, VY, cX, bI int32
	var VZ, aS, V0, V1, cY, xp, gC, V2, V3, V4, gD, xq, V5, V6, V7, eh int32
	var V8, xr, xs, cZ, k7, V9, Wa, aT, Wb, xt, Wc, Wd, k8, We, Wf, Wg int32
	var bJ, Wh, Wi, xu, Wj, Wk, Wl, gE, xv, Wm, c0, xw, Wn, xx, Wo, xy int32
	var xz, xA, xB, xC, xD, k9, xE, xF, la, xG, Wp, Wq, Wr, gF, xH, xI int32
	var ei, lb, xJ, lc, ld, xK, xL, xM, le, xN, Ws, xO, lf, lg, xP, lh int32
	var Wt, bK, Wu, Wv, xQ, Ww, Wx, gG, xR, Wy, c1, xS, Wz, xT, WA, xU int32
	var xV, xW, xX, xY, xZ, WB, d, WC, WD, WE, WF, x0, li, c2, gH, x1 int32
	var WG, WH, WI, x2, x3, gI, WJ, WK, x4, lj, WL, WM, WN, bL, WO, WP int32
	var x5, WQ, WR, gJ, x6, WS, c3, x7, WT, x8, WU, x9, ya, yb, yc, yd int32
	var WV, ye, WW, WX, yf, WY, yg, yh, lk, C, WZ, c4, gK, yi, W0, yj int32
	var yk, yl, ym, W1, W2, yn, yo, ll, lm, ln, lo, yp, yq, W3, W4, yr int32
	var W5, ys, yt, yu, yv, yw, yx, W6, gL, ej, ek, lp, W7, bM, W8, W9 int32
	var yy, Xa, Xb, Xc, gM, yz, Xd, c5, yA, Xe, yB, Xf, yC, yD, yE, c6 int32
	var Xg, Xh, c7, Xi, Xj, yF, Xk, Xl, c8, yG, gN, Xm, Xn, Xo, gO, yH int32
	var Xp, gP, yI, el, Xq, gQ, Xr, yJ, Xs, c9, yK, Xt, yL, Xu, yM, yN int32
	var yO, gR, Xv, gS, yP, Xw, da, yQ, Xx, yR, Xy, yS, yT, yU, yV, yW int32
	var Xz, bN, XA, yX, XB, XC, XD, XE, av, XF, yY, XG, XH, I, yZ, y0 int32
	var XI, y1, XJ, y2, XK, y3, XL, y4, XM, XN, y5, y6, XO, XP, lq, em int32
	var lr, ls, XQ, gT, XR, XS, XT, XU, gU, XV, y7, XW, db, y8, XX, y9 int32
	var XY, za, zb, zc, XZ, lt, X0, X1, X2, X3, aU, lu, zd, ze, zf, zg int32
	var zh, zi, zj, X4, X5, zk, lv, zl, zm, zn, zo, zp, X6, lw, gV, zq int32
	var X7, zr, X8, lx, zs, X9, gW, en, Ya, gX, zt, Yb, gY, Yc, ly, gZ int32
	var Yd, zu, Ye, zv, zw, Yf, g0, zx, Yg, dc, zy, Yh, zz, Yi, zA, zB int32
	var zC, lz, Yj, Yk, Yl, bO, Ym, Yn, zD, Yo, Yp, Yq, g1, zE, Yr, dd int32
	var zF, Ys, zG, Yt, zH, zI, zJ, Yu, bP, aa, Yv, Yw, Yx, zK, zL, zM int32
	var lA, zN, Yy, zO, zP, zQ, Yz, eo, zR, zS, YA, zT, zU, zV, YB, J int32
	var lB, zW, YC, lC, YD, YE, ep, YF, YG, g2, lD, zX, zY, lE, zZ, YH int32
	var aV, lF, z0, YI, YJ, z1, de, z2, YK, z3, YL, z4, z5, z6, YM, g3 int32
	var z7, YN, z8, YO, g4, YP, YQ, YR, z9, lG, Aa, g5, YS, Ab, YT, g6 int32
	var YU, Ac, YV, Ad, YW, YX, lH, lI, YY, YZ, Ae, Y0, Af, Y1, lJ, Ag int32
	var Y2, Y3, Ah, df, Ai, Y4, Aj, Y5, Ak, Al, Am, Y6, Y7, An, Y8, g7 int32
	var Y9, Ao, Za, Ap, Zb, g8, Aq, Zc, dg, Ar, Zd, As, Ze, At, Au, Av int32
	var Zf, Aw, Ax, Zg, aW, Ay, dh, Az, Zh, AA, Zi, AB, AC, AD, Zj, Zk int32
	var Zl, lK, lL, Zm, Zn, lM, Zo, Zp, Zq, Zr, AE, Zs, g9, Zt, di, AF int32
	var Zu, AG, Zv, AH, AI, AJ, Zw, Zx, Zy, AK, AL, AM, Zz, O, ZA, ZB int32
	var lN, ZC, ha, ZD, ZE, ZF, hb, ZG, ZH, ZI, ZJ, lO, ZK, ZL, ZM, AN int32
	var dj, ZN, ZO, AO, lP, hc, lQ, lR, AP, AQ, AR, lS, AS, ZP, AT, lT int32
	var lU, ZQ, ZR, AU, dk, ZS, ZT, AV, hd, eq, ZU, AW, AX, AY, ZV, al int32
	var AZ, ZW, ZX, A0, A1, lV, A2, he, ZY, ZZ, A3, A4, A5, Z0, A6, er int32
	var Z1, Z2, A7, A8, Z3, Z4, es, Z5, Z6, A9, Ba, lW, Z7, hf, Z8, bQ int32
	var lX, Bb, Z9, Bc, lY, aaa, aab, aac, aad, aae, et, aaf, dl, dm, Bd, bR int32
	var aag, lZ, aah, aai, eu, aaj, l5, Be, Bf, aak, dn, aal, do, aam, am, bS int32
	var aan, dp, l6, Bg, aao, aap, aaq, Bh, Bi, aar, hg, Bj, aas, dq, Bk, aat int32
	var Bl, aau, Bm, Bn, Bo, l7, hh, aav, hi, Bp, aaw, dr, Bq, aax, Br, aay int32
	var Bs, Bt, Bu, aaz, hj, aaA, Bv, Bw, ev, Bx, By, l8, l9, ma, mb, aX int32
	var mc, Bz, BA, aaB, aaC, hk, aaD, BB, aaE, ds, BC, aaF, BD, aaG, BE, BF int32
	var BG, aaH, aaI, hl, BH, aaJ, md, aaK, hm, aaL, aaM, BI, me, BJ, hn, aaN int32
	var BK, mf, mg, aaO, aaP, BL, aaQ, mh, BM, BN, aaR, aaS, ho, aaT, BO, aaU int32
	var dt, BP, aaV, BQ, aaW, BR, BS, BT, aaX, aaY, BU, aaZ, hp, aa0, BV, aa1 int32
	var BW, aa2, hq, BX, aa3, du, BY, aa4, BZ, aa5, B0, B1, B2, aa6, hr, aa7 int32
	var B3, aa8, B4, mi, B5, aa9, P, aba, abb, mj, abc, hs, abd, abe, abf, B6 int32
	var B7, ht, abg, hu, B8, abh, dv, B9, abi, Ca, abj, Cb, Cc, Cd, abk, hv int32
	var abl, Ce, Cf, Cg, abm, dw, Ch, abn, Ci, abo, Cj, Ck, Cl, abp, abq, abr int32
	var hw, abs, Cm, abt, dx, Cn, abu, Co, abv, Cp, Cq, Cr, abw, mk, abx, aby int32
	var Cs, ew, D, K, Ct, ml, E, hx, hy, hz, Cu, abz, abA, mm, abB, mn int32
	var Cv, Cw, abC, hA, mo, Cx, abD, mp, abE, mq, abF, mr, ex, hB, abG, Cy int32
	var ey, abH, Cz, hC, abI, v, abJ, abK, abL, abM, abN, ms, abO, hD, abP, abQ int32
	var abR, abS, abT, CA, abU, dy, CB, abV, CC, abW, CD, CE, CF, abX, abY, ez int32
	var abZ, ab0, i, eA, CG, CH, ab1, ab2, ab3, ab4, ab5, CI, CJ, ab6, ab7, ab8 int32
	var mt, CK, CL, ab9, bT, mu, CM, CN, aca, CO, CP, mv, mw, acb, acc, acd int32
	var ace, acf, mx, acg, ach, aci, acj, ack, acl, acm, acn, aco, acp, acq, acr, my int32
	var CQ, CR, acs, bU, mz, CS, CT, act, CU, CV, mA, mB, acu, acv, acw, acx int32
	var acy, mC, acz, ab, acA, acB, CW, CX, acC, e, acD, acE, acF, acG, CY, CZ int32
	var acH, acI, acJ, C0, C1, mD, mE, acK, eB, C2, acL, C3, acM, acN, acO, acP int32
	var acQ, acR, acS, acT, acU, acV, acW, C4, C5, C6, acX, dz, C7, acY, C8, acZ int32
	var C9, Da, Db, Dc, mF, dA, Dd, ac0, ac1, De, Df, Dg, ac2, ac3, ac4, Dh int32
	var ac5, mG, ac6, bV, ac7, ac8, Di, ac9, ada, adb, hE, Dj, adc, dB, Dk, add int32
	var Dl, ade, Dm, Dn, Do, hF, adf, adg, Dp, dC, adh, adi, Dq, mH, hG, mI int32
	var mJ, Dr, Ds, Dt, mK, Du, adj, Dv, mL, mM, adk, adl, Dw, dD, adm, adn int32
	var Dx, aY, Dy, mN, ado, bW, adp, adq, Dz, adr, ads, hH, DA, adt, dE, DB int32
	var adu, DC, adv, DD, DE, DF, DG, DH, adw, DI, adx, ady, DJ, DK, adz, dF int32
	var adA, dG, eC, adB, adC, DL, dH, adD, adE, DM, mO, hI, mP, mQ, DN, DO int32
	var DP, mR, DQ, adF, DR, mS, mT, adG, adH, DS, dI, adI, adJ, DT, aZ, DU int32
	var mU, adK, bX, adL, adM, DV, adN, adO, hJ, DW, adP, dJ, DX, adQ, DY, adR int32
	var DZ, D0, D1, D2, D3, adS, D4, D5, adT, dK, adU, dL, dM, adV, eD, mV int32
	var mW, adW, adX, adY, adZ, D6, D7, ad0, ad1, eE, eF, ad2, ad3, ad4, ad5, ad6 int32
	var ad7, ad8, hK, ad9, aea, D8, D9, hL, Ea, Eb, aeb, hM, aec, Ec, Ed, mX int32
	var Ee, Ef, Eg, Eh, mY, aed, Ei, hN, hO, aee, f, aef, Ej, bY, hP, mZ int32
	var Ek, aeg, El, Em, aeh, En, aei, aej, aek, ael, aem, hQ, Eo, Ep, Eq, dN int32
	var Er, aen, Es, aeo, Et, Eu, Ev, aep, aeq, aer, aes, Ew, dO, Ex, aet, Ey int32
	var aeu, Ez, EA, EB, aev, aew, EC, aex, aey, aez, ED, EE, m0, m1, EF, aeA int32
	var EG, aeB, EH, aeC, aeD, aeE, aeF, hR, EI, EJ, hS, EK, EL, EM, EN, EO int32
	var dP, EP, aeG, EQ, aeH, ER, ES, ET, aeI, aeJ, aeK, aeL, aeM, m2, EU, EV int32
	var EW, EX, EY, EZ, E0, E1, m3, aeN, m4, E2, E3, E4, aeO, m5, E5, E6 int32
	var E7, E8, E9, Fa, m6, aeP, m7, Fb, aeQ, Fc, Fd, Fe, a0, m8, aw, Ff int32
	var aeR, s, Fg, hT, aeS, aeT, aeU, aeV, hU, aeW, Fh, aeX, aeY, Fi, Fj, eG int32
	var hV, Fk, Fl, hW, Fm, Fn, aeZ, hX, hY, Fo, Fp, Fq, Fr, ae0, ae1, ae2 int32
	var ae3, ae4, ae5, ae6, ae7, ae8, ae9, hZ, afa, afb, afc, afd, Fs, afe, aff, m9 int32
	var Ft, Fu, Fv, Fw, eH, h0, Fx, Fy, h1, Fz, FA, afg, h2, h3, FB, FC int32
	var FD, FE, h4, h5, FF, FG, FH, FI, na, FJ, FK, FL, FM, dQ, afh, afi int32
	var dR, FN, h6, afj, afk, afl, h7, FO, afm, afn, eI, h8, FP, FQ, h9, FR int32
	var FS, afo, ia, ib, FT, FU, FV, FW, bZ, a1, nb, ax, FX, afp, t, FY int32
	var ic, afq, afr, afs, aft, id, afu, FZ, afv, afw, F0, F1, eJ, ie, F2, F3 int32
	var ig, F4, F5, afx, ih, ii, F6, F7, F8, F9, afy, afz, afA, afB, afC, afD int32
	var afE, afF, afG, afH, ij, afI, afJ, afK, afL, Ga, afM, afN, nc, Gb, Gc, Gd int32
	var Ge, eK, ik, Gf, Gg, il, Gh, Gi, afO, im, in, Gj, Gk, Gl, Gm, nd int32
	var Gn, Go, Gp, ne, Gq, Gr, nf, io, Gs, ng, nh, afP, ni, Gt, afQ, afR int32
	var afS, afT, afU, afV, afW, afX, afY, afZ, ip, af0, af1, af2, af3, Gu, af4, af5 int32
	var nj, Gv, Gw, Gx, Gy, eL, iq, Gz, GA, ir, GB, GC, af6, is, it, GD int32
	var GE, GF, GG, nk, GH, GI, GJ, GK, GL, af7, nl, GM, eM, iu, GN, GO int32
	var iv, GP, GQ, af8, iw, ix, GR, GS, GT, GU, af9, aga, agb, agc, agd, nm int32
	var age, GV, iy, iz, iA, eN, agf, iB, agg, GW, agh, dS, GX, agi, GY, agj int32
	var GZ, G1, G2, agk, iC, agl, G3, G4, G5, iD, iE, iF, eO, agm, iG, agn int32
	var G6, ago, dT, G7, agp, G8, agq, G9, Ha, Hb, agr, iH, ags, Hc, Hd int32
	var agt, agu, agv, agw, agx, agy, agz, agA, agB, agC, agD, agE, agF, agG, agH, agI int64
	var agJ, agK, agL, agM, agN, agO, agP, agQ, agR, agS, agT, agU, agV, agW, agX, agY int64
	var agZ, ag0, ag1, ag2, ag3, ag4, ag5, ag6, ag7, ag8, He, ag9, aha, ahb, ahc, ahd int64
	var ahe, ahf, ahg, ahh, ahi, ahj, ahk, ahl, ahm, ahn, aho, ahp, ahq, ahr, ahs, aht int64
	var ahu, ahv, ahw, ahx, ahy, ahz, Hf, ahA, ahB, ahC, ahD, ahE, ahF, Hg, ahG, Hh int64
	var ahH, ahI, ahJ, ahK, ahL, ahM, ahN, ahO, ahP, ahQ, ahR, ahS, ahT, ahU, ahV, ahW int64
	var Hi, ahX, ahY, ahZ, Hj, ah0, ah1, ah2, ah3, ah4, ah5, ah6, ah7, ah8, ah9, aia int64
	var aib, aic, aid, aie, aif, Hk, aig, aih, aii, aij, aik, ail, aim, ain, aio, aip int64
	var aiq, air, ais, Hl, ait, Hm, aiu, aiv, aiw, aix, aiy, aiz, aiA, aiB, aiC, aiD int64
	var aiE, Hn, aiF, aiG, aiH, aiI, aiJ, aiK, aiL, aiM, Ho, aiN, aiO, aiP, aiQ, aiR int64
	var aiS, aiT, aiU, aiV, aiW, aiX, aiY, aiZ, ai0, ai1, Hp, ai2, ai3, ai4, ai5, ai6 int64
	var ai7, ai8, ai9, aja, ajb, ajc, ajd, aje, ajf, ajg, ajh, aji, Hq, ajj, ajk, ajl int64
	var ajm, ajn, ajo, ajp, ajq, ajr, ajs, ajt, aju, ajv, ajw, ajx, Hr, ajy, ajz, ajA int64
	var ajB, ajC, ajD, ajE, Hs, ajF, ajG, ajH, ajI, ajJ, ajK, ajL, ajM, ajN, ajO, ajP int64
	var ajQ, Ht, ajR, ajS, ajT, ajU, ajV, ajW, ajX, ajY, ajZ, aj0, aj1, aj2, aj3, aj4 int64
	var aj5, aj6, aj7, Hu, aj8, aj9, aka, akb, akc, akd, ake, Hv, akf, akg, akh, aki int64
	var akj, akk, akl, akm, akn, Hw, ako, akp, akq, akr, aks, akt, aku, akv, akw, akx int64
	var aky, akz, akA, akB, akC, akD, akE, akF, akG, akH, akI, akJ, akK, akL, akM, akN int64
	var akO, akP, akQ, akR, Hx, akS, akT, akU, akV, akW, akX, akY, akZ, Hy, Hz, HA int64
	var ak0, ak1, ak2, ak3, ak4, ak5, ak6, ak7, ak8, ak9, ala, alb, alc, ald, ale, alf int64
	var HB, alg, alh, ali, alj, HC, alk, all, alm, aln, alo, alp, alq, alr, als, HD int64
	var alt, alu, alv, alw, alx, aly, alz, alA, nn, alB, HE, HF, alC, alD, alE, alF int64
	var HG, alG, alH, alI, alJ, alK, alL, alM, alN, no, alO, alP, alQ, alR, alS, alT int64
	var alU, alV, alW, alX, alY, alZ, al0, al1, al2, al3, al4, al5, al6, al7, al8, al9 int64
	var ama, amb, amc, amd, ame, amf, amg, amh, ami, amj, amk, aml, amm, amn, np, HH int64
	var nq, iI, HI, nr, iJ, amo, amp, amq, amr, ams, amt, amu, amv, amw, amx, amy int64
	var amz, amA, amB, amC, amD, amE, HJ, amF, amG, amH, amI, amJ, amK, amL, amM, amN int64
	var amO, amP, amQ, amR, amS, amT, amU, amV, amW, amX, amY, amZ, am0, am1, HK, am2 int64
	var am3, am4, am5, am6, am7, am8, am9, ana, anb, anc, and, ane, anf, ang, anh, ani int64
	var ac, n, anj, HL, ank, anl, anm, ann, ano, anp, anq, anr, ans, ant, anu, anv int64
	var anw, anx, anz, anA, anB, anC, anD, anE, anF, anG, anH, anI, anJ, anK, anL, anM int64
	var anN, anO, anP, anQ, anR, HM, anS, anT, anU, anV, anW, anX, anY, anZ, an0, an1 int64
	var an2, an3, an4, an5, an6, an7, an8, an9, aoa, aob, aoc, aod, aoe, aof, aog, aoh int64
	var aoi, aoj, aok, aol, aom, aon, aoo, aop, aoq, aor, aos, aot, aou, aov, aow, aox int64
	var aoy, aoz, aoA, aoB, aoC, aoD, aoE, aoF, aoG, aoH, aoI, aoJ, aoK, aoL, aoM, aoN int64
	var aoO, aoP, aoQ, aoR, aoS, aoT, aoU, aoV, aoW, aoX, aoY, aoZ, ao0, ao1, ao2, ao3 int64
	var ao4, ao5, ao6, ao7, ao8, ao9, apa, apb, apc, apd, ape, apf, apg, aph, api int64
	var HN, apj, eP, HO, apk, ns float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Jk, MB, Nd, Om, Pz, QJ, RN, Sz, SV, SX, Ti, UL, Xg, YU, Y9, aa0
	_, _, _, _, _ = aa7, ad1, afb, afJ, af1
	HP = m.G0
	b = HP - 480
	m.G0 = b
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	c = l1
fh:
	HQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch HQ {
	default:
	case 1:
		goto fi
	case 2:
		goto fj
	case 3:
		goto fk
	case 4:
		goto fl
	case 5:
		goto fm
	case 6:
		goto fn
	case 7:
		goto fo
	case 8:
		goto fp
	case 9:
		goto fq
	case 10:
		goto fr
	case 11:
		goto fs
	case 12:
		goto ft
	case 13:
		goto fu
	case 14:
		goto fv
	case 15:
		goto fw
	case 16:
		goto fx
	case 17:
		goto fy
	case 18:
		goto fz
	case 19:
		goto fA
	case 20:
		goto fB
	case 21:
		goto fC
	case 22:
		goto fD
	case 23:
		goto fE
	case 24:
		goto fF
	case 25:
		goto fG
	case 26:
		goto fH
	case 27:
		goto fI
	case 28:
		goto fJ
	case 29:
		goto fK
	case 30:
		goto fL
	case 31:
		goto fM
	case 32:
		goto fN
	case 33:
		goto fO
	case 34:
		goto fP
	case 35:
		goto fQ
	case 36:
		goto fR
	case 37:
		goto fS
	case 38:
		goto fT
	case 39:
		goto fU
	case 40:
		goto fV
	case 41:
		goto fW
	case 42:
		goto fX
	case 43:
		goto fY
	case 44:
		goto fZ
	case 45:
		goto f0
	case 46:
		goto f1
	case 47:
		goto f2
	case 48:
		goto f3
	}
	Fn8905(m, b+432, c+4, l2, l4)
	a = m.M
	HR = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if HR != 1 {
		goto f4
	}
	agt = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = agt
	agu = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = agu
	agv = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = agv
	agw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = agw
	HS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	HT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn8906(m, b+248, b+64, HS, HT, l4)
	a = m.M
	HU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if HU == 0 {
		goto f5
	}
	agx = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = agx
	agy = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = agy
	agz = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = agz
	agA = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = agA
	Fn8999(m, b+232, b+392)
	a = m.M
	HV = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = HV
	agB = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = agB
a:
	m.G0 = b + 480
	return
o:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = HW
	api = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = iD
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = iE
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = api
	eO = b + 392
	agm = m.G0
	iG = agm - 16
	m.G0 = iG
	agn = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if agn != 0 {
		goto f6
	}
	Fn8997(m, l0, iF+8, eO, l3, l4)
	a = m.M
f7:
	m.G0 = iG + 16
	Fn8743(m, b+248)
	a = m.M
	agr = 0
	iH = *(*int32)(unsafe.Add(a, uint32(b+392)))
	ags = *(*int32)(unsafe.Add(a, _consts[3]))
	if agr < ags {
		goto f8
	}
	Fn8601(m, iH)
	a = m.M
f9:
	goto a
O:
	if dU != 0 {
		goto ga
	}
	iD = 0
	iE = b0
	iF = eQ
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = H8
	aph = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = iy
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = iz
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aph
	eN = b + 392
	agf = m.G0
	iB = agf - 16
	m.G0 = iB
	agg = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if agg != 0 {
		goto gb
	}
	Fn8997(m, l0, iA+8, eN, l3, l4)
	a = m.M
gc:
	m.G0 = iB + 16
	Fn8743(m, b+248)
	a = m.M
	agk = 0
	iC = *(*int32)(unsafe.Add(a, uint32(b+392)))
	agl = *(*int32)(unsafe.Add(a, _consts[3]))
	if agk < agl {
		goto gd
	}
	Fn8601(m, iC)
	a = m.M
ge:
	goto a
P:
	if dV != 0 {
		goto gf
	}
	iy = 0
	iz = b2
	iA = iK
	goto p
Q:
	age = *(*int32)(unsafe.Add(a, uint32(nm)))
	c = age + 8
	goto fh
h:
	agc = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if agc == -1 {
		goto gg
	}
	agd = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = agd
	apg = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0))) = apg
	goto a
q:
	af9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn8997(m, b+248, af9+8, l2, l3, l4)
	a = m.M
	aga = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if aga == -1 {
		goto gh
	}
	agb = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = agb
	apf = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = apf
	goto h
a5:
	Fn8711(m, b+248)
	a = m.M
	goto a
a6:
	Fn9009(m, b+248)
	a = m.M
	goto a
a7:
	Fn9013(m, b+248)
	a = m.M
	goto a
R:
	if fh == 0 {
		goto a8
	}
	Gp = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < Gp {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = Gp + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = fh
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = LG
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 1
	ne = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ne {
		Gr = ne
		goto gi
	}
	Gq = ne + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = Gq
	Gr = Gq
gi:
	nf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if nf == 0 {
		nl = Gr
		goto a9
	}
	io = b + 256
	Gs = 0
	ng = Gs
	nh = Gs
gj:
	afP = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ni = *(*int32)(unsafe.Add(a, uint32(afP+ng)))
	Gt = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < Gt {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(ni))) = Gt + 1
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ni
	Fn8896(m, b+248, b+392, nh)
	a = m.M
	afQ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if afQ == 0 {
		goto gl
	}
	ao7 = *(*int64)(unsafe.Add(a, uint32(io)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ao7
	ao8 = *(*int64)(unsafe.Add(a, uint32(io)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ao8
	ao9 = *(*int64)(unsafe.Add(a, uint32(io)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ao9
	apa = *(*int64)(unsafe.Add(a, uint32(io)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = apa
	Fn8999(m, b+64, b+432)
	a = m.M
	apb = *(*int64)(unsafe.Add(a, uint32(b)+64))
	afR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = afR
	*(*int64)(unsafe.Add(a, uint32(l0))) = apb
gm:
	nj = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Gv = *(*int32)(unsafe.Add(a, uint32(nj)))
	if 1073741823 < Gv {
		goto ba
	}
	Gw = Gv + -1
	*(*int32)(unsafe.Add(a, uint32(nj))) = Gw
	if Gw != 0 {
		goto ba
	}
	Fn2144(m, nj)
	a = m.M
ba:
	Gx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Gx {
		goto bb
	}
	Gy = Gx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = Gy
	if Gy != 0 {
		goto bb
	}
	Fn2144(m, u)
	a = m.M
bb:
	eL = b + 392
	iq = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	if iq == 0 {
		goto S
	}
	Gz = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < Gz {
		goto S
	}
	GA = Gz + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = GA
	if GA != 0 {
		goto S
	}
	Fn2144(m, iq)
	a = m.M
S:
	ir = *(*int32)(unsafe.Add(a, uint32(eL)+16))
	if ir == 0 {
		goto T
	}
	GB = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < GB {
		goto T
	}
	GC = GB + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = GC
	if GC != 0 {
		goto T
	}
	Fn2144(m, ir)
	a = m.M
T:
	af6 = *(*int32)(unsafe.Add(a, uint32(eL)+20))
	if af6 == 0 {
		goto r
	}
	is = *(*int32)(unsafe.Add(a, uint32(eL)+28))
	it = *(*int32)(unsafe.Add(a, uint32(eL)+24))
	if it == 0 {
		goto U
	}
	GD = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < GD {
		goto U
	}
	GE = GD + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = GE
	if GE != 0 {
		goto U
	}
	Fn2144(m, it)
	a = m.M
U:
	if is == 0 {
		goto r
	}
	GF = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < GF {
		goto r
	}
	GG = GF + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = GG
	if GG != 0 {
		goto r
	}
	Fn2144(m, is)
	a = m.M
r:
	goto a
V:
	if fk == 0 {
		goto bc
	}
	FL = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < FL {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = FL + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c + 20
	FM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = FM
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ql
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	dQ = b + 248
	afh = *(*int32)(unsafe.Add(a, uint32(l2)))
	afi = m.G0
	dR = afi - 48
	m.G0 = dR
	FN = Fn571(m, afh)
	a = m.M
	if FN == FM {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = FN
	FO = 0
gp:
	*(*int32)(unsafe.Add(a, uint32(dQ))) = FO
	m.G0 = dR + 48
	afm = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if afm != 1 {
		goto gq
	}
	aoD = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aoD
	aoE = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aoE
	aoF = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aoF
	aoG = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aoG
	Fn8999(m, b+392, b+432)
	a = m.M
	aoH = *(*int64)(unsafe.Add(a, uint32(b)+392))
	afn = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = afn
	*(*int64)(unsafe.Add(a, uint32(l0))) = aoH
	eI = b + 64
	h8 = *(*int32)(unsafe.Add(a, uint32(eI)+12))
	if h8 == 0 {
		goto W
	}
	FP = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < FP {
		goto W
	}
	FQ = FP + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = FQ
	if FQ != 0 {
		goto W
	}
	Fn2144(m, h8)
	a = m.M
W:
	h9 = *(*int32)(unsafe.Add(a, uint32(eI)+16))
	if h9 == 0 {
		goto X
	}
	FR = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < FR {
		goto X
	}
	FS = FR + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = FS
	if FS != 0 {
		goto X
	}
	Fn2144(m, h9)
	a = m.M
X:
	afo = *(*int32)(unsafe.Add(a, uint32(eI)+20))
	if afo == 0 {
		goto s
	}
	ia = *(*int32)(unsafe.Add(a, uint32(eI)+28))
	ib = *(*int32)(unsafe.Add(a, uint32(eI)+24))
	if ib == 0 {
		goto Y
	}
	FT = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < FT {
		goto Y
	}
	FU = FT + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = FU
	if FU != 0 {
		goto Y
	}
	Fn2144(m, ib)
	a = m.M
Y:
	if ia == 0 {
		goto s
	}
	FV = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < FV {
		goto s
	}
	FW = FV + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = FW
	if FW != 0 {
		goto s
	}
	Fn2144(m, ia)
	a = m.M
s:
	goto a
Z:
	if fB == 0 {
		goto bd
	}
	Fc = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < Fc {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = Fc + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fB
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fC
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c + 8
	Fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Fd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Fd
	Fe = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < Fe {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = Fe + 1
gr:
	a0 = b + 256
	m8 = 0
gs:
	aw = b + 248
	Ff = 0
	aeR = m.G0
	s = aeR - 96
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = Ff
	Fg = Fn597(m, S, s+8)
	a = m.M
	if Fg < Ff {
		goto gt
	}
	if Fg != 0 {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = 2
be:
	m.G0 = s + 96
	Fh = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Fh == 2 {
		goto gv
	}
	aeX = *(*int32)(unsafe.Add(a, uint32(b)+252))
	aoh = *(*int64)(unsafe.Add(a, uint32(a0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aoh
	aoi = *(*int64)(unsafe.Add(a, uint32(a0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aoi
	aoj = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aoj
	aok = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aok
	if Fh&1 == 0 {
		goto gw
	}
	aol = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aol
	aom = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aom
	aon = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aon
	aoo = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aoo
	Fn8999(m, b+432, b+248)
	a = m.M
	aop = *(*int64)(unsafe.Add(a, uint32(b)+432))
	aeY = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aeY
	*(*int64)(unsafe.Add(a, uint32(l0))) = aop
aa:
	Fv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < Fv {
		goto bf
	}
	Fw = Fv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = Fw
	if Fw != 0 {
		goto bf
	}
	Fn2144(m, S)
	a = m.M
bf:
	eH = b + 64
	h0 = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	if h0 == 0 {
		goto ab
	}
	Fx = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < Fx {
		goto ab
	}
	Fy = Fx + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = Fy
	if Fy != 0 {
		goto ab
	}
	Fn2144(m, h0)
	a = m.M
ab:
	h1 = *(*int32)(unsafe.Add(a, uint32(eH)+16))
	if h1 == 0 {
		goto ac
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < Fz {
		goto ac
	}
	FA = Fz + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = FA
	if FA != 0 {
		goto ac
	}
	Fn2144(m, h1)
	a = m.M
ac:
	afg = *(*int32)(unsafe.Add(a, uint32(eH)+20))
	if afg == 0 {
		goto t
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(eH)+28))
	h3 = *(*int32)(unsafe.Add(a, uint32(eH)+24))
	if h3 == 0 {
		goto ad
	}
	FB = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < FB {
		goto ad
	}
	FC = FB + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = FC
	if FC != 0 {
		goto ad
	}
	Fn2144(m, h3)
	a = m.M
ad:
	if h2 == 0 {
		goto t
	}
	FD = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < FD {
		goto t
	}
	FE = FD + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = FE
	if FE != 0 {
		goto t
	}
	Fn2144(m, h2)
	a = m.M
t:
	goto a
gx:
	an4 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = an4
	an5 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = an5
	an6 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = an6
	an7 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = an7
	Fn8999(m, b+392, b+432)
	a = m.M
	an8 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	aeQ = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aeQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = an8
	goto a
u:
	E8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E8 {
		goto bg
	}
	E9 = E8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = E9
	if E9 != 0 {
		goto bg
	}
	Fn2144(m, w)
	a = m.M
bg:
	Fa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= Fa {
		goto a
	}
	m6 = Fa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = m6
	if m6 != 0 {
		m7 = m6
		goto gy
	}
	Fn2144(m, k)
	a = m.M
	aeP = *(*int32)(unsafe.Add(a, uint32(k)))
	m7 = aeP
gy:
	if 1073741823 < m7 {
		goto a
	}
	Fb = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Fb
	if Fb != 0 {
		goto a
	}
	Fn2144(m, k)
	a = m.M
	goto a
bh:
	if 1073741823 < m5 {
		goto bi
	}
	E5 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = E5
	if E5 != 0 {
		goto bi
	}
	Fn2144(m, k)
	a = m.M
bi:
	an3 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an3
	Fn9081(m, l0, b+248)
	a = m.M
	E6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E6 {
		goto a
	}
	E7 = E6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = E7
	if E7 != 0 {
		goto a
	}
	Fn2144(m, k)
	a = m.M
	goto a
gz:
	aeO = *(*int32)(unsafe.Add(a, uint32(k)))
	m5 = aeO
	goto bh
v:
	EZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < EZ {
		goto bj
	}
	E0 = EZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = E0
	if E0 != 0 {
		goto bj
	}
	Fn2144(m, x)
	a = m.M
bj:
	E1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= E1 {
		goto ae
	}
	m3 = E1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = m3
	if m3 != 0 {
		m4 = m3
		goto gA
	}
	Fn2144(m, l)
	a = m.M
	aeN = *(*int32)(unsafe.Add(a, uint32(l)))
	m4 = aeN
gA:
	if 1073741823 < m4 {
		goto ae
	}
	E2 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E2
	if E2 != 0 {
		goto ae
	}
	Fn2144(m, l)
	a = m.M
ae:
	E3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < E3 {
		goto a
	}
	E4 = E3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = E4
	if E4 != 0 {
		goto a
	}
	Fn2144(m, B)
	a = m.M
	goto a
bk:
	if 1073741823 < m2 {
		goto bl
	}
	EU = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = EU
	if EU != 0 {
		goto bl
	}
	Fn2144(m, l)
	a = m.M
bl:
	an2 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an2
	Fn9081(m, l0, b+248)
	a = m.M
	EV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < EV {
		goto bm
	}
	EW = EV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = EW
	if EW != 0 {
		goto bm
	}
	Fn2144(m, l)
	a = m.M
bm:
	EX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < EX {
		goto a
	}
	EY = EX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = EY
	if EY != 0 {
		goto a
	}
	Fn2144(m, B)
	a = m.M
	goto a
gB:
	aeM = *(*int32)(unsafe.Add(a, uint32(l)))
	m2 = aeM
	goto bk
b:
	aeK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aeK == -1 {
		goto gC
	}
	aeL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aeL
	an1 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an1
	goto a
af:
	EO = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	dP = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	EP = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < EP {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = EP + 1
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = dP
	aeG = Fn8694(m, EO, l2, b+392)
	a = m.M
	EQ = aeG & 255
	if EQ != 39 {
		ER = EQ
		goto gE
	}
	aeH = Fn8695(m, EO, l2)
	a = m.M
	ER = aeH & 255
gE:
	ES = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < ES {
		goto bn
	}
	ET = ES + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = ET
	if ET != 0 {
		goto bn
	}
	Fn2144(m, dP)
	a = m.M
bn:
	Fn9074(m, b+248, ER, l2, l3, l4)
	a = m.M
	aeI = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if aeI == -1 {
		goto gF
	}
	aeJ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aeJ
	an0 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an0
	goto b
ag:
	m1 = *(*int32)(unsafe.Add(a, uint32(f7)))
	EF = *(*int32)(unsafe.Add(a, uint32(m1)))
	if 1073741823 < EF {
		EG = m1
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(m1))) = EF + 1
	aeA = *(*int32)(unsafe.Add(a, uint32(f7)))
	EG = aeA
gG:
	aeB = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = EG
	EH = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < EH {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = EH + 1
gH:
	aeC = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = f8
	aeD = *(*int32)(unsafe.Add(a, uint32(m0)))
	Fn8997(m, b+248, aeD+8, b+232, l3, l4)
	a = m.M
	aeE = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if aeE == -1 {
		goto gI
	}
	aeF = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aeF
	anZ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = anZ
gJ:
	hR = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = aeC
	if hR == 0 {
		goto ah
	}
	EI = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < EI {
		goto ah
	}
	EJ = EI + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = EJ
	if EJ != 0 {
		goto ah
	}
	Fn2144(m, hR)
	a = m.M
ah:
	hS = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = aeB
	if hS == 0 {
		goto ai
	}
	EK = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < EK {
		goto ai
	}
	EL = EK + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = EL
	if EL != 0 {
		goto ai
	}
	Fn2144(m, hS)
	a = m.M
ai:
	EM = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < EM {
		goto b
	}
	EN = EM + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = EN
	if EN != 0 {
		goto b
	}
	Fn2144(m, ea)
	a = m.M
	goto b
bo:
	m0 = c + 20
	goto ag
aj:
	if TU == 0 {
		goto b
	}
	if kH == 0 {
		goto gK
	}
	EC = *(*int32)(unsafe.Add(a, uint32(cO)))
	if EC == 0 {
		goto gL
	}
	m.T0[EC].(func(*base.Module, int32))(m, kH)
	a = m.M
gL:
	aex = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if aex == 0 {
		goto b
	}
	Fn12726(m, kH)
	a = m.M
	goto b
ak:
	Ew = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	dO = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	Ex = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < Ex {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = Ex + 1
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dO
	aet = Fn8694(m, Ew, l2, b+248)
	a = m.M
	Ey = aet & 255
	if Ey != 39 {
		Ez = Ey
		goto gN
	}
	aeu = Fn8695(m, Ew, l2)
	a = m.M
	Ez = aeu & 255
gN:
	EA = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < EA {
		goto bp
	}
	EB = EA + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = EB
	if EB != 0 {
		goto bp
	}
	Fn2144(m, dO)
	a = m.M
bp:
	Fn9074(m, b+248, Ez, l2, l3, l4)
	a = m.M
	aev = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if aev == -1 {
		goto gO
	}
	aew = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aew
	anY = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = anY
	goto aj
d:
	aer = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aer == -1 {
		goto gP
	}
	aes = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aes
	anX = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = anX
	goto a
al:
	Eq = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	dN = *(*int32)(unsafe.Add(a, uint32(W)+4))
	Er = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < Er {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = Er + 1
gQ:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = dN
	aen = Fn8694(m, Eq, l2, b+392)
	a = m.M
	Es = aen & 255
	if Es != 39 {
		Et = Es
		goto gR
	}
	aeo = Fn8695(m, Eq, l2)
	a = m.M
	Et = aeo & 255
gR:
	Eu = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < Eu {
		goto bq
	}
	Ev = Eu + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = Ev
	if Ev != 0 {
		goto bq
	}
	Fn2144(m, dN)
	a = m.M
bq:
	Fn9074(m, b+248, Et, l2, l3, l4)
	a = m.M
	aep = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if aep == -1 {
		goto gS
	}
	aeq = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aeq
	anW = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = anW
	goto d
e:
	hQ = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = v5
	if hQ == 0 {
		goto d
	}
	Eo = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < Eo {
		goto d
	}
	Ep = Eo + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = Ep
	if Ep != 0 {
		goto d
	}
	Fn2144(m, hQ)
	a = m.M
	goto d
br:
	aed = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if aed == 0 {
		goto bs
	}
	Ei = *(*int32)(unsafe.Add(a, uint32(y)+92))
	if uint32(Ei) <= uint32(mY) {
		goto bs
	}
	hN = *(*int32)(unsafe.Add(a, uint32(l2)))
	hO = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	aee = m.G0
	f = aee - 64
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = mY
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Ei
	HM = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = HM | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = HM | base.I64_extend_i32_u(f+8)
	Fn8591(m, f+52, 16777605, f+16)
	a = m.M
	aef = *(*int32)(unsafe.Add(a, uint32(f)+52))
	Ej = *(*int32)(unsafe.Add(a, uint32(f)+56))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if bY != 0 {
		goto gT
	}
	mZ = 1
bt:
	if hO == 0 {
		goto bu
	}
	Ek = *(*int32)(unsafe.Add(a, uint32(hO)))
	if Ek < 1073741824 {
		goto gU
	}
bu:
	aeg = *(*int32)(unsafe.Add(a, uint32(hN+4)))
	Fn9151(m, f+52, aeg)
	a = m.M
	El = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741824 <= El {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(hN))) = El + 1
gV:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = hO
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bY
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = mZ
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bY
	Em = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Em
	anS = *(*int64)(unsafe.Add(a, uint32(f)+52))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = anS
	aeh = *(*int32)(unsafe.Add(a, uint32(f)+60))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aeh
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = hN
	En = f + 16
	Fn8924(m, b+248, En)
	a = m.M
	Fn8798(m, En)
	a = m.M
	if aef == Em {
		goto gW
	}
	Fn12725(m, Ej)
	a = m.M
gW:
	m.G0 = f + 64
	Fn9002(m, b+48, b+248)
	a = m.M
	goto e
bv:
	mX = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Ee = *(*int32)(unsafe.Add(a, uint32(mX)))
	if 1073741823 < Ee {
		goto bw
	}
	Ef = Ee + -1
	*(*int32)(unsafe.Add(a, uint32(mX))) = Ef
	if Ef != 0 {
		goto bw
	}
	Fn2144(m, mX)
	a = m.M
bw:
	Eg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Eg {
		goto e
	}
	Eh = Eg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Eh
	if Eh != 0 {
		goto e
	}
	Fn2144(m, g)
	a = m.M
	goto e
w:
	aeb = 0
	hM = *(*int32)(unsafe.Add(a, uint32(b+200)))
	aec = *(*int32)(unsafe.Add(a, _consts[3]))
	if aeb < aec {
		goto gX
	}
	Fn8601(m, hM)
	a = m.M
gY:
	goto bv
gZ:
	anO = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = anO
	anP = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = anP
	anQ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = anQ
	anR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = anR
	Fn9002(m, b+48, b+392)
	a = m.M
	goto e
g0:
	ad6 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ad7 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Fn8956(m, b+248, ad6, ad7, W)
	a = m.M
	ad8 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ad8 != 0 {
		goto g1
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hK
	Fn8997(m, b+248, y+8, b+64, l3, l4)
	a = m.M
	ad9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ad9 == -1 {
		goto g2
	}
	aea = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aea
	anJ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = anJ
g3:
	D8 = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < D8 {
		goto e
	}
	D9 = D8 + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = D9
	if D9 != 0 {
		goto e
	}
	Fn2144(m, hK)
	a = m.M
	goto e
fK:
	eC = *(*int32)(unsafe.Add(a, uint32(l2)))
	adB = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if adB == 3 {
		DM = 20514352
		goto g4
	}
	adC = m.G0
	DL = 16
	dH = adC - DL
	m.G0 = dH
	*(*int32)(unsafe.Add(a, uint32(dH)+8)) = 19605080
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(dH)+12)) = 0
	Fn8573(m, b+248, 20514312, 4602, 19579843, 3, dH+4)
	a = m.M
	m.G0 = dH + DL
	adD = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if adD != 0 {
		goto g5
	}
	adE = *(*int32)(unsafe.Add(a, uint32(b)+252))
	DM = adE
g4:
	mO = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(DM)))
	if mO == hI {
		goto bx
	}
	mP = *(*int32)(unsafe.Add(a, uint32(mO+172)))
	if mP != 0 {
		goto g6
	}
	mQ = mO
g7:
	if mQ != hI {
		goto g8
	}
	mT = 1
by:
	if mT != 0 {
		goto bx
	}
	adG = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if adG == 3 {
		DT = 20514352
		goto g9
	}
	adH = m.G0
	DS = 16
	dI = adH - DS
	m.G0 = dI
	*(*int32)(unsafe.Add(a, uint32(dI)+8)) = 19605080
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(dI)+12)) = 0
	Fn8573(m, b+248, 20514312, 4602, 19579843, 3, dI+4)
	a = m.M
	m.G0 = dI + DS
	adI = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if adI != 0 {
		goto ha
	}
	adJ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	DT = adJ
g9:
	aZ = *(*int32)(unsafe.Add(a, uint32(DT)))
	DU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < DU {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = DU + 1
hb:
	mU = b + 248
	adK = m.G0
	bX = adK - 16
	m.G0 = bX
	if eC == 20198636 {
		goto hc
	}
	adL = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if adL&255 != 0 {
		goto hd
	}
	adM = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if adM != 0 {
		goto he
	}
	DV = 0
hf:
	Fn8970(m, l4+144, DV, 19580710, 3, eC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mU))) = -1
bz:
	m.G0 = bX + 16
	adN = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if adN != -1 {
		goto hg
	}
	adO = m.G0
	hJ = adO - 16
	m.G0 = hJ
	DW = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	adP = *(*int32)(unsafe.Add(a, uint32(l2)))
	dJ = *(*int32)(unsafe.Add(a, uint32(adP)+4))
	DX = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < DX {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = DX + 1
hh:
	*(*int32)(unsafe.Add(a, uint32(hJ)+12)) = dJ
	adQ = Fn8694(m, DW, l2, hJ+12)
	a = m.M
	DY = adQ & 255
	if DY != 39 {
		DZ = DY
		goto hi
	}
	adR = Fn8695(m, DW, l2)
	a = m.M
	DZ = adR & 255
hi:
	D0 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < D0 {
		goto bA
	}
	D1 = D0 + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = D1
	if D1 != 0 {
		goto bA
	}
	Fn2144(m, dJ)
	a = m.M
bA:
	Fn9074(m, l0, DZ, l2, l3, l4)
	a = m.M
	m.G0 = hJ + 16
	D2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < D2 {
		goto a
	}
	D3 = D2 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = D3
	if D3 != 0 {
		goto a
	}
	Fn2144(m, aZ)
	a = m.M
	goto a
fL:
	hF = *(*int32)(unsafe.Add(a, uint32(l2)))
	adf = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if adf == 3 {
		Dq = 20514768
		goto hj
	}
	adg = m.G0
	Dp = 16
	dC = adg - Dp
	m.G0 = dC
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = 19606232
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(dC)+12)) = 0
	Fn8573(m, b+248, 20514728, 4600, 19579831, 12, dC+4)
	a = m.M
	m.G0 = dC + Dp
	adh = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if adh != 0 {
		goto hk
	}
	adi = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Dq = adi
hj:
	mH = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(Dq)))
	if mH == hG {
		goto bB
	}
	mI = *(*int32)(unsafe.Add(a, uint32(mH+172)))
	if mI != 0 {
		goto hl
	}
	mJ = mH
hm:
	if mJ != hG {
		goto hn
	}
	mM = 1
bC:
	if mM != 0 {
		goto bB
	}
	adk = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if adk == 3 {
		Dx = 20514768
		goto ho
	}
	adl = m.G0
	Dw = 16
	dD = adl - Dw
	m.G0 = dD
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = 19606232
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(dD)+12)) = 0
	Fn8573(m, b+248, 20514728, 4600, 19579831, 12, dD+4)
	a = m.M
	m.G0 = dD + Dw
	adm = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if adm != 0 {
		goto hp
	}
	adn = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Dx = adn
ho:
	aY = *(*int32)(unsafe.Add(a, uint32(Dx)))
	Dy = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Dy {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = Dy + 1
hq:
	mN = b + 248
	ado = m.G0
	bW = ado - 16
	m.G0 = bW
	if hF == 20198636 {
		goto hr
	}
	adp = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if adp&255 != 0 {
		goto hs
	}
	adq = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if adq != 0 {
		goto ht
	}
	Dz = 0
hu:
	Fn8970(m, l4+144, Dz, 19582004, 14, hF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mN))) = -1
bD:
	m.G0 = bW + 16
	adr = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if adr != -1 {
		goto hv
	}
	ads = m.G0
	hH = ads - 16
	m.G0 = hH
	DA = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	adt = *(*int32)(unsafe.Add(a, uint32(l2)))
	dE = *(*int32)(unsafe.Add(a, uint32(adt)+4))
	DB = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < DB {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = DB + 1
hw:
	*(*int32)(unsafe.Add(a, uint32(hH)+12)) = dE
	adu = Fn8694(m, DA, l2, hH+12)
	a = m.M
	DC = adu & 255
	if DC != 39 {
		DD = DC
		goto hx
	}
	adv = Fn8695(m, DA, l2)
	a = m.M
	DD = adv & 255
hx:
	DE = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < DE {
		goto bE
	}
	DF = DE + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = DF
	if DF != 0 {
		goto bE
	}
	Fn2144(m, dE)
	a = m.M
bE:
	Fn9074(m, l0, DD, l2, l3, l4)
	a = m.M
	m.G0 = hH + 16
	DG = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < DG {
		goto a
	}
	DH = DG + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = DH
	if DH != 0 {
		goto a
	}
	Fn2144(m, aY)
	a = m.M
	goto a
fM:
	Dc = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	mF = *(*int32)(unsafe.Add(a, uint32(l2)))
	dA = *(*int32)(unsafe.Add(a, uint32(mF)+4))
	Dd = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < Dd {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = Dd + 1
hy:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dA
	ac0 = Fn8911(m, Dc, l2, b+248, 33)
	a = m.M
	if ac0&255 != 2 {
		De = 0
		goto hz
	}
	ac1 = Fn8695(m, Dc, l2)
	a = m.M
	De = base.B2i32(ac1&255 != 33)
hz:
	Df = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < Df {
		goto bF
	}
	Dg = Df + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = Dg
	if Dg != 0 {
		goto bF
	}
	Fn2144(m, dA)
	a = m.M
bF:
	if De != 0 {
		goto hA
	}
	Fn8768(m, b+248, l2)
	a = m.M
	ac2 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ac2 == 0 {
		goto hB
	}
	anB = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = anB
	anC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = anC
	anD = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = anD
	anE = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = anE
	Fn8999(m, b+392, b+432)
	a = m.M
	anF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	ac3 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac3
	*(*int64)(unsafe.Add(a, uint32(l0))) = anF
	goto a
fN:
	C6 = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	acX = *(*int32)(unsafe.Add(a, uint32(l2)))
	dz = *(*int32)(unsafe.Add(a, uint32(acX)+4))
	C7 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < C7 {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = C7 + 1
hC:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dz
	acY = Fn8694(m, C6, l2, b+248)
	a = m.M
	C8 = acY & 255
	if C8 != 39 {
		C9 = C8
		goto hD
	}
	acZ = Fn8695(m, C6, l2)
	a = m.M
	C9 = acZ & 255
hD:
	Da = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < Da {
		goto bG
	}
	Db = Da + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = Db
	if Db != 0 {
		goto bG
	}
	Fn2144(m, dz)
	a = m.M
bG:
	Fn9074(m, l0, C9, l2, l3, l4)
	a = m.M
	goto a
fO:
	ach = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	switch ach {
	case 0, 2:
		goto hE
	default:
	}
	aci = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aci == 20198636 {
		goto hF
	}
hE:
	acj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ack = *(*int32)(unsafe.Add(a, uint32(c+8)))
	acl = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn8943(m, b+64, acj, ack, acl)
	a = m.M
	acm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if acm == -1 {
		goto hG
	}
	acn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = acn
	anr = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = anr
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+432)
	Fn8591(m, b+248, 16780778, b+392)
	a = m.M
	aco = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if aco != 0 {
		acp = *(*int32)(unsafe.Add(a, uint32(b)+436))
		Fn12726(m, acp)
		a = m.M
	}
	acq = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = acq
	ans = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ans
	goto a
fP:
	abX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch abX {
	case 0, 2:
		goto hH
	default:
	}
	abY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if abY == 20198636 {
		goto hI
	}
hH:
	ez = b + 248
	abZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab0 = m.G0
	i = ab0 - 112
	m.G0 = i
	eA = Fn2152(m, abZ)
	a = m.M
	if eA != 0 {
		goto hJ
	}
	CG = i + 80
	Fn8616(m, CG)
	a = m.M
	Fn9002(m, ez, CG)
	a = m.M
am:
	m.G0 = i + 112
	ab6 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ab6 == -1 {
		goto hK
	}
	ab7 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab7
	anq = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = anq
	goto a
fQ:
	if nt&1 != 0 {
		goto hL
	}
	nm = c + 12
	goto Q
fR:
	abp = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+196)))
	if abp != 0 {
		goto hM
	}
	abq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	abr = m.G0
	hw = abr - 16
	m.G0 = hw
	abs = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if abs != 0 {
		goto hN
	}
	Fn8997(m, l0, abq+8, l2, l3, l4)
	a = m.M
hO:
	m.G0 = hw + 16
	goto a
fS:
	if nt&1 != 0 {
		goto hP
	}
	nm = c + 16
	goto Q
fT:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Bx = 1
	if uint32(Bx) < uint32(ev) {
		goto hQ
	}
	By = Bx
hR:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(By)
	l8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = l8
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ma = l9 << 2
	mb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l9 == l8 {
		goto bH
	}
	aX = b + 152
	mc = mb
	Bz = ma
hS:
	BA = b + 144
	aaB = *(*int32)(unsafe.Add(a, uint32(mc)))
	aaC = m.G0
	hk = aaC - 16
	m.G0 = hk
	aaD = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if aaD != 0 {
		goto hT
	}
	Fn8828(m, BA, aaB+8, l2, l4)
	a = m.M
hU:
	m.G0 = hk + 16
	aaH = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aaH != 0 {
		goto hV
	}
	aaI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	B6 = aaI
	B7 = ev
hW:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(B7)
	Fn8936(m, b+248)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = B6
	and = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = and
	ht = b + 432
	abg = m.G0
	hu = abg - 16
	m.G0 = hu
	B8 = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	abh = *(*int32)(unsafe.Add(a, uint32(ht)))
	dv = *(*int32)(unsafe.Add(a, uint32(abh)+4))
	B9 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < B9 {
		goto hX
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = B9 + 1
hX:
	*(*int32)(unsafe.Add(a, uint32(hu)+12)) = dv
	abi = Fn8694(m, B8, ht, hu+12)
	a = m.M
	Ca = abi & 255
	if Ca != 39 {
		Cb = Ca
		goto hY
	}
	abj = Fn8695(m, B8, ht)
	a = m.M
	Cb = abj & 255
hY:
	Cc = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < Cc {
		goto bI
	}
	Cd = Cc + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = Cd
	if Cd != 0 {
		goto bI
	}
	Fn2144(m, dv)
	a = m.M
bI:
	Fn9074(m, l0, Cb, ht, l3, l4)
	a = m.M
	m.G0 = hu + 16
	Fn8743(m, b+248)
	a = m.M
	abk = 0
	hv = *(*int32)(unsafe.Add(a, uint32(b+432)))
	abl = *(*int32)(unsafe.Add(a, _consts[3]))
	if abk < abl {
		goto hZ
	}
	Fn8601(m, hv)
	a = m.M
h0:
	goto a
fU:
	Yu = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bP = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = Fn8930(m, Yu, bP)
	a = m.M
	if aa == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = aa
	Yv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Yw = *(*int32)(unsafe.Add(a, uint32(c+24)))
	Fn8931(m, b+248, Yv, Yw, b+432)
	a = m.M
	Yx = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Yx == 0 {
		goto h1
	}
	amp = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = amp
	amq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = amq
	amr = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = amr
	ams = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ams
	zK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < zK {
		goto y
	}
	zL = zK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = zL
	if zL != 0 {
		goto y
	}
	Fn2144(m, aa)
	a = m.M
y:
	amN = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = amN
	amO = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = amO
	amP = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = amP
	amQ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = amQ
	AL = b + 432
	AM = 0
	Zz = m.G0
	O = Zz - 32
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = AM
	*(*int64)(unsafe.Add(a, uint32(O))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(O)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = O
	ZA = Fn8814(m, b+248, O+12)
	a = m.M
	if ZA == AM {
		goto h2
	}
	Fn8600(m, 20089860, 55, O+31, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fV:
	lt = *(*int32)(unsafe.Add(a, uint32(l2)))
	X0 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Fn8929(m, b+248, c+4, lt, X0)
	a = m.M
	ami = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if ami != 1 {
		goto h3
	}
	amj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = amj
	amk = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = amk
	aml = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aml
	amm = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = amm
	Fn8999(m, b+392, b+432)
	a = m.M
	X1 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	amn = *(*int64)(unsafe.Add(a, uint32(b)+396))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = amn
	*(*int32)(unsafe.Add(a, uint32(l0))) = X1
	goto a
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 19599473
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 19599460
	XE = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b + 392
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b + 479
	if XE != 2 {
		goto h4
	}
	y5 = 20539400
h5:
	y6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y6 == 0 {
		goto h6
	}
	XO = *(*int32)(unsafe.Add(a, uint32(l2)))
	XP = *(*int32)(unsafe.Add(a, uint32(y5)))
	if XO != XP {
		goto h7
	}
h6:
	lq = b + 248
	em = 37
	lr = Fn12722(m, em)
	a = m.M
	if lr == 0 {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(lq)+4)) = lr
	*(*int32)(unsafe.Add(a, uint32(lq))) = em
	base.MemoryCopy(m, lr, int32(19581216), em)
	*(*int32)(unsafe.Add(a, uint32(lq)+8)) = em
	ls = b + 248
	XQ = m.G0
	gT = XQ - 16
	m.G0 = gT
	*(*int64)(unsafe.Add(a, uint32(gT)+8)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(ls)
	Fn8591(m, b+432, 16780778, gT+8)
	a = m.M
	XR = *(*int32)(unsafe.Add(a, uint32(ls)))
	if XR == 0 {
		goto h9
	}
	XS = *(*int32)(unsafe.Add(a, uint32(ls)+4))
	Fn12725(m, XS)
	a = m.M
h9:
	m.G0 = gT + 16
	XT = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = XT
	amc = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = amc
	goto a
fX:
	bN = Fn12723(m, 38)
	a = m.M
	if bN == 0 {
		goto ia
	}
	XA = 0
	al0 = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(bN)+30)) = al0
	al1 = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(bN)+24)) = al1
	al2 = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(bN)+16)) = al2
	al3 = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = al3
	al4 = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(bN))) = al4
	yX = 38
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = yX
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = yX
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+248)
	Fn8591(m, b+432, 16780778, b+392)
	a = m.M
	XB = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if XB != XA {
		XC = *(*int32)(unsafe.Add(a, uint32(b)+252))
		Fn12726(m, XC)
		a = m.M
	}
	XD = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = XD
	al5 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al5
	goto a
fY:
	W6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(l2)))
	ej = *(*int32)(unsafe.Add(a, uint32(gL)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < ek {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = ek + 1
	if ek == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = ek
	if ek != 0 {
		goto an
	}
	Fn2144(m, ej)
	a = m.M
an:
	if ej == W6 {
		goto ib
	}
	lp = b + 248
	W7 = m.G0
	bM = W7 - 16
	m.G0 = bM
	if gL == 20198636 {
		goto ic
	}
	W8 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if W8&255 != 0 {
		goto id
	}
	W9 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if W9 != 0 {
		goto ie
	}
	yy = 0
ig:
	Fn8970(m, l4+144, yy, 19582856, 4, gL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lp))) = -1
bJ:
	m.G0 = bM + 16
	Xa = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Xa == -1 {
		goto ih
	}
	Xb = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Xb
	alP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = alP
	goto a
fZ:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C == -1 {
		goto ao
	}
	WZ = *(*int32)(unsafe.Add(a, uint32(C)))
	c4 = WZ
ii:
	if c4 == 0 {
		goto ao
	}
	if c4 <= -1 {
		goto ij
	}
	gK = *(*int32)(unsafe.Add(a, uint32(C)))
	if gK == c4 {
		goto ik
	}
	yi = gK
il:
	*(*int32)(unsafe.Add(a, uint32(C))) = yi
	if gK != c4 {
		c4 = gK
		goto ii
	}
	W0 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+12)))
	if W0 != 3 {
		goto ao
	}
	yj = *(*int32)(unsafe.Add(a, uint32(l2)))
	yk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if yk == -1 {
		goto im
	}
	yl = 8
in:
	ym = yk + yl
	W1 = Fn8720(m, l4, yj, ym)
	a = m.M
	if W1 == 0 {
		goto io
	}
	W2 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	yn = W2 + 1
	yo = 255
	if uint32(yn) < uint32(yo) {
		goto ip
	}
	ll = yo
iq:
	*(*uint8)(unsafe.Add(a, uint32(l4)+136)) = uint8(ll)
	if uint32(ll) < 50 {
		goto ir
	}
	lm = Fn12723(m, 8)
	a = m.M
	if lm == 0 {
		goto is
	}
	*(*int32)(unsafe.Add(a, uint32(lm))) = 19598721
	lo = lm
	yp = 36
it:
	*(*int32)(unsafe.Add(a, uint32(lo)+4)) = yp
	yq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+276)) = uint8(yq)
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = lo
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = yq
	Fn8999(m, b+432, b+248)
	a = m.M
	alO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	W3 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W3
	*(*int64)(unsafe.Add(a, uint32(l0))) = alO
iu:
	ys = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ys + -1
	if ys != 1 {
		goto a
	}
	yt = int32(*(*uint8)(unsafe.Add(a, uint32(C)+12)))
	if uint32(yt) < 2 {
		goto ap
	}
	switch yt + -2 {
	default:
	case 1:
		goto iv
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f0:
	gI = *(*int32)(unsafe.Add(a, uint32(l2)))
	WJ = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	WK = int32(*(*uint8)(unsafe.Add(a, uint32(WJ)+87)))
	if WK&4 != 0 {
		goto iw
	}
	x4 = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < x4 {
		goto ix
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = x4 + 1
ix:
	lj = b + 248
	WL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	WM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	WN = m.G0
	bL = WN - 16
	m.G0 = bL
	if gI == 20198636 {
		goto iy
	}
	WO = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if WO&255 != 0 {
		goto iz
	}
	WP = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if WP != 0 {
		goto iA
	}
	x5 = 0
iB:
	Fn8970(m, l4+144, x5, WL, WM, gI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lj))) = -1
bK:
	m.G0 = bL + 16
	WQ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if WQ != -1 {
		goto iC
	}
	WR = m.G0
	gJ = WR - 16
	m.G0 = gJ
	x6 = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	WS = *(*int32)(unsafe.Add(a, uint32(l2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(WS)+4))
	x7 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < x7 {
		goto iD
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = x7 + 1
iD:
	*(*int32)(unsafe.Add(a, uint32(gJ)+12)) = c3
	WT = Fn8694(m, x6, l2, gJ+12)
	a = m.M
	x8 = WT & 255
	if x8 != 39 {
		x9 = x8
		goto iE
	}
	WU = Fn8695(m, x6, l2)
	a = m.M
	x9 = WU & 255
iE:
	ya = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < ya {
		goto bL
	}
	yb = ya + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = yb
	if yb != 0 {
		goto bL
	}
	Fn2144(m, c3)
	a = m.M
bL:
	Fn9074(m, l0, x9, l2, l3, l4)
	a = m.M
	m.G0 = gJ + 16
	yc = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < yc {
		goto a
	}
	yd = yc + -1
	*(*int32)(unsafe.Add(a, _consts[12])) = yd
	if yd != 0 {
		goto a
	}
	Fn2144(m, 20216096)
	a = m.M
	goto a
f1:
	ei = *(*int32)(unsafe.Add(a, uint32(l2)))
	lb = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	if lb == 20158236 {
		goto bM
	}
	xJ = 20158236
	lc = *(*int32)(unsafe.Add(a, uint32(lb+172)))
	if lc != 0 {
		goto iF
	}
	ld = lb
iG:
	if ld != xJ {
		goto iH
	}
	lg = 1
bN:
	if lg != 0 {
		goto bM
	}
	xP = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < xP {
		goto iI
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = xP + 1
iI:
	lh = b + 248
	Wt = m.G0
	bK = Wt - 16
	m.G0 = bK
	if ei == 20198636 {
		goto iJ
	}
	Wu = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Wu&255 != 0 {
		goto iK
	}
	Wv = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if Wv != 0 {
		goto iL
	}
	xQ = 0
iM:
	Fn8970(m, l4+144, xQ, 19593727, 7, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lh))) = -1
bO:
	m.G0 = bK + 16
	Ww = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Ww != -1 {
		goto iN
	}
	Wx = m.G0
	gG = Wx - 16
	m.G0 = gG
	xR = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Wy = *(*int32)(unsafe.Add(a, uint32(l2)))
	c1 = *(*int32)(unsafe.Add(a, uint32(Wy)+4))
	xS = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < xS {
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = xS + 1
iO:
	*(*int32)(unsafe.Add(a, uint32(gG)+12)) = c1
	Wz = Fn8694(m, xR, l2, gG+12)
	a = m.M
	xT = Wz & 255
	if xT != 39 {
		xU = xT
		goto iP
	}
	WA = Fn8695(m, xR, l2)
	a = m.M
	xU = WA & 255
iP:
	xV = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < xV {
		goto bP
	}
	xW = xV + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = xW
	if xW != 0 {
		goto bP
	}
	Fn2144(m, c1)
	a = m.M
bP:
	Fn9074(m, l0, xU, l2, l3, l4)
	a = m.M
	m.G0 = gG + 16
	xX = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < xX {
		goto a
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, _consts[13])) = xY
	if xY != 0 {
		goto a
	}
	Fn2144(m, 20158236)
	a = m.M
	goto a
f2:
	la = *(*int32)(unsafe.Add(a, uint32(l2)))
	xG = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < xG {
		goto iQ
	}
	*(*int32)(unsafe.Add(a, uint32(la))) = xG + 1
iQ:
	Wp = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = la
	Fn9067(m, b+248, c+8, l2, l4, l3)
	a = m.M
	Wq = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Wq == -1 {
		goto iR
	}
	Wr = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Wr
	alB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = alB
iS:
	gF = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = Wp
	if gF == 0 {
		goto a
	}
	xH = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < xH {
		goto a
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = xI
	if xI != 0 {
		goto a
	}
	Fn2144(m, gF)
	a = m.M
	goto a
f3:
	bI = b + 248
	VZ = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	V0 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	V1 = m.G0
	cY = V1 - 48
	m.G0 = cY
	if V0&255 != 1 {
		goto bQ
	}
	xp = Fn585(m, aS, VZ)
	a = m.M
	if -1 < xp {
		goto iT
	}
	gC = Fn4125(m)
	a = m.M
	if gC == 0 {
		goto iU
	}
	V2 = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	V3 = *(*int32)(unsafe.Add(a, _consts[14]))
	if V3 == 2 {
		goto iV
	}
	Fn8564(m, cY+47)
	a = m.M
iV:
	V4 = *(*int32)(unsafe.Add(a, _consts[15]))
	if V2 == V4 {
		goto iW
	}
	Fn8565(m, cY+8, gC)
	a = m.M
iX:
	gD = cY + 8
	alk = *(*int64)(unsafe.Add(a, uint32(gD)+24))
	*(*int64)(unsafe.Add(a, uint32(bI)+32)) = alk
	all = *(*int64)(unsafe.Add(a, uint32(gD)+16))
	*(*int64)(unsafe.Add(a, uint32(bI)+24)) = all
	alm = *(*int64)(unsafe.Add(a, uint32(gD)+8))
	*(*int64)(unsafe.Add(a, uint32(bI)+16)) = alm
	aln = *(*int64)(unsafe.Add(a, uint32(gD)))
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = aln
	k7 = 1
bR:
	*(*int32)(unsafe.Add(a, uint32(bI))) = k7
	m.G0 = cY + 48
	V9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if V9 != 1 {
		goto iY
	}
	alo = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = alo
	alp = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = alp
	alq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = alq
	alr = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = alr
	Fn8999(m, b+392, b+432)
	a = m.M
	als = *(*int64)(unsafe.Add(a, uint32(b)+392))
	Wa = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Wa
	*(*int64)(unsafe.Add(a, uint32(l0))) = als
	goto a
iZ:
	VY = m.G0
	cX = VY - 16
	m.G0 = cX
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(cX))) = 19590911
	*(*int64)(unsafe.Add(a, uint32(cX)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(cX)
	Fn8594(m, 16780778, cX+8, 19590948)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i0:
	VV = *(*int32)(unsafe.Add(a, uint32(l3)))
	k5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(VV-k5) {
		k6 = k5
		goto i1
	}
	xo = 1
	Fn8631(m, l3, k5, 4, xo, xo)
	a = m.M
	VW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	k6 = VW
i1:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = k6 + 4
	VX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(VX+k6))) = 1819047278
	goto a
i2:
	VT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	VU = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	Fn9089(m, l0, VT, d1+16, VU, l3)
	a = m.M
	goto a
i3:
	VS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Fn9088(m, l0, VS, l2, l3)
	a = m.M
	goto a
i4:
	VR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Fn9087(m, l0, VR, b+8|4, l3)
	a = m.M
	goto a
i5:
	VQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Fn9086(m, l0, VQ, l2, l3)
	a = m.M
	goto a
i6:
	*(*int32)(unsafe.Add(a, uint32(fi))) = qi + 1
	goto R
i7:
	*(*int32)(unsafe.Add(a, uint32(fl))) = qv + 1
	goto V
i8:
	alg = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = alg
	alh = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = alh
	ali = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ali
	alj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = alj
	VP = m.G0
	ak = VP - 32
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(ak))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = b + 432
	HC = 32
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(HC)%64) | base.I64_extend_i32_u(ak+8)
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(HC)%64) | base.I64_extend_i32_u(ak)
	Fn8594(m, 16780435, ak+16, 19582296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i9:
	*(*int32)(unsafe.Add(a, uint32(fC))) = rZ + 1
	goto Z
ja:
	VN = m.G0
	aR = VN - 32
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = 19590479
	VO = 1
	*(*uint16)(unsafe.Add(a, uint32(aR)+28)) = uint16(VO)
	*(*int32)(unsafe.Add(a, uint32(aR)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(aR)+20)) = aR + 12
	Fn11145(m, aR+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jb:
	VL = m.G0
	aQ = VL - 32
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = 19590479
	VM = 1
	*(*uint16)(unsafe.Add(a, uint32(aQ)+28)) = uint16(VM)
	*(*int32)(unsafe.Add(a, uint32(aQ)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(aQ)+20)) = aQ + 12
	Fn11145(m, aQ+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fJ:
	T4 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	T5 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Fn8947(m, b+432, T4, W, T5)
	a = m.M
	T6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+432)))
	if T6 != 1 {
		goto jc
	}
	akH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = akH
	akI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = akI
	akJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = akJ
	akK = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = akK
	Fn9002(m, b+48, b+248)
	a = m.M
	goto d
fI:
	Sf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if Sf != 0 {
		goto jd
	}
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if u9 == 0 {
		goto je
	}
	Sg = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ku = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn8959(m, b+432, Sg, ku, u9)
	a = m.M
	Sh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+432)))
	if Sh == 0 {
		goto jf
	}
	ajT = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ajT
	ajU = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ajU
	ajV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ajV
	ajW = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ajW
	Fn9002(m, b+64, b+248)
	a = m.M
	goto b
fH:
	Fn8963(m, b+248, l2)
	a = m.M
	Q7 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Q7 != 1 {
		goto jg
	}
	ajA = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ajA
	ajB = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ajB
	ajC = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ajC
	ajD = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ajD
	Fn8999(m, b+392, b+432)
	a = m.M
	ajE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	Q8 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q8
	*(*int64)(unsafe.Add(a, uint32(l0))) = ajE
	goto a
fG:
	Fn8964(m, b+248, l2)
	a = m.M
	PX = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if PX != 1 {
		goto jh
	}
	ai4 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ai4
	ai5 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ai5
	ai6 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ai6
	ai7 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ai7
	Fn8999(m, b+392, b+432)
	a = m.M
	ai8 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	PY = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = PY
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai8
	goto a
fF:
	fI = *(*int32)(unsafe.Add(a, uint32(l2)))
	jQ = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	if jQ == 20193232 {
		goto bS
	}
	sJ = 20193232
	jR = *(*int32)(unsafe.Add(a, uint32(jQ+172)))
	if jR != 0 {
		goto ji
	}
	jS = jQ
jj:
	if jS != sJ {
		goto jk
	}
	jV = 1
bT:
	if jV != 0 {
		goto bS
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < d4 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = d4 + 1
	if d4 == 1073741823 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = d4
	if d4 != 0 {
		goto aq
	}
	Fn2144(m, 20193232)
	a = m.M
aq:
	jW = b + 248
	OQ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	OR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	OS = m.G0
	bn = OS - 16
	m.G0 = bn
	if fI == 20198636 {
		goto jl
	}
	OT = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if OT&255 != 0 {
		goto jm
	}
	OU = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if OU != 0 {
		goto jn
	}
	sP = 0
jo:
	Fn8970(m, l4+144, sP, OQ, OR, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jW))) = -1
bU:
	m.G0 = bn + 16
	OV = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if OV == -1 {
		goto jp
	}
	OW = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = OW
	aiI = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aiI
	goto a
fE:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	NJ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	NK = int32(*(*uint8)(unsafe.Add(a, uint32(NJ)+87)))
	if NK&32 != 0 {
		goto jq
	}
	r2 = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < r2 {
		goto jr
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = r2 + 1
jr:
	jF = b + 248
	NL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	NM = *(*int32)(unsafe.Add(a, uint32(c+12)))
	NN = m.G0
	bl = NN - 16
	m.G0 = bl
	if ah == 20198636 {
		goto js
	}
	NO = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if NO&255 != 0 {
		goto jt
	}
	NP = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if NP != 0 {
		goto ju
	}
	r3 = 0
jv:
	Fn8970(m, l4+144, r3, NL, NM, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jF))) = -1
bV:
	m.G0 = bl + 16
	NQ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if NQ != -1 {
		goto jw
	}
	NR = m.G0
	fD = NR - 16
	m.G0 = fD
	r4 = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	NS = *(*int32)(unsafe.Add(a, uint32(l2)))
	cu = *(*int32)(unsafe.Add(a, uint32(NS)+4))
	r5 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < r5 {
		goto jx
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = r5 + 1
jx:
	*(*int32)(unsafe.Add(a, uint32(fD)+12)) = cu
	NT = Fn8694(m, r4, l2, fD+12)
	a = m.M
	r6 = NT & 255
	if r6 != 39 {
		r7 = r6
		goto jy
	}
	NU = Fn8695(m, r4, l2)
	a = m.M
	r7 = NU & 255
jy:
	r8 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < r8 {
		goto bW
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = r9
	if r9 != 0 {
		goto bW
	}
	Fn2144(m, cu)
	a = m.M
bW:
	Fn9074(m, l0, r7, l2, l3, l4)
	a = m.M
	m.G0 = fD + 16
	sa = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < sa {
		goto a
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, _consts[17])) = sb
	if sb != 0 {
		goto a
	}
	Fn2144(m, 20190240)
	a = m.M
	goto a
fD:
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	Nj = *(*int32)(unsafe.Add(a, uint32(S+4)))
	rA = *(*int32)(unsafe.Add(a, uint32(Nj+112)))
	if 0 < base.B2i32(rA != 0)&base.B2i32(rA != 50) {
		goto jz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 19582288
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 19759534
	Nk = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b + 392
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b + 479
	if Nk != 2 {
		goto jA
	}
	rI = 20539684
jB:
	aC = *(*int32)(unsafe.Add(a, uint32(rI)))
	rJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < rJ {
		goto jC
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = rJ + 1
jC:
	jE = b + 248
	rK = *(*int32)(unsafe.Add(a, uint32(l2)))
	Nu = m.G0
	bk = Nu - 16
	m.G0 = bk
	if rK == 20198636 {
		goto jD
	}
	Nv = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Nv&255 != 0 {
		goto jE
	}
	Nw = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if Nw != 0 {
		goto jF
	}
	rL = 0
jG:
	Fn8970(m, l4+144, rL, 19593609, 9, rK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jE))) = -1
bX:
	m.G0 = bk + 16
	Nx = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Nx != -1 {
		goto jH
	}
	Ny = m.G0
	fy = Ny - 16
	m.G0 = fy
	rM = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Nz = *(*int32)(unsafe.Add(a, uint32(l2)))
	cr = *(*int32)(unsafe.Add(a, uint32(Nz)+4))
	rN = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < rN {
		goto jI
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = rN + 1
jI:
	*(*int32)(unsafe.Add(a, uint32(fy)+12)) = cr
	NA = Fn8694(m, rM, l2, fy+12)
	a = m.M
	rO = NA & 255
	if rO != 39 {
		rP = rO
		goto jJ
	}
	NB = Fn8695(m, rM, l2)
	a = m.M
	rP = NB & 255
jJ:
	rQ = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < rQ {
		goto bY
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = rR
	if rR != 0 {
		goto bY
	}
	Fn2144(m, cr)
	a = m.M
bY:
	Fn9074(m, l0, rP, l2, l3, l4)
	a = m.M
	m.G0 = fy + 16
	rS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < rS {
		goto a
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = rT
	if rT != 0 {
		goto a
	}
	Fn2144(m, aC)
	a = m.M
	goto a
fC:
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	jv = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if jv == 20214160 {
		goto bZ
	}
	q3 = 20214160
	jw = *(*int32)(unsafe.Add(a, uint32(jv+172)))
	if jw != 0 {
		goto jK
	}
	jx = jv
jL:
	if jx != q3 {
		goto jM
	}
	jA = 1
b0:
	if jA != 0 {
		goto bZ
	}
	q9 = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < q9 {
		goto jN
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = q9 + 1
jN:
	jB = b + 248
	MI = *(*int32)(unsafe.Add(a, uint32(c+8)))
	MJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	MK = m.G0
	bj = MK - 16
	m.G0 = bj
	if af == 20198636 {
		goto jO
	}
	ML = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if ML&255 != 0 {
		goto jP
	}
	MM = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if MM != 0 {
		goto jQ
	}
	ra = 0
jR:
	Fn8970(m, l4+144, ra, MI, MJ, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jB))) = -1
b1:
	m.G0 = bj + 16
	MN = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if MN != -1 {
		goto jS
	}
	MO = m.G0
	fs = MO - 16
	m.G0 = fs
	rb = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	MP = *(*int32)(unsafe.Add(a, uint32(l2)))
	cq = *(*int32)(unsafe.Add(a, uint32(MP)+4))
	rc = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < rc {
		goto jT
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = rc + 1
jT:
	*(*int32)(unsafe.Add(a, uint32(fs)+12)) = cq
	MQ = Fn8694(m, rb, l2, fs+12)
	a = m.M
	rd = MQ & 255
	if rd != 39 {
		re = rd
		goto jU
	}
	MR = Fn8695(m, rb, l2)
	a = m.M
	re = MR & 255
jU:
	rf = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < rf {
		goto b2
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = rg
	if rg != 0 {
		goto b2
	}
	Fn2144(m, cq)
	a = m.M
b2:
	Fn9074(m, l0, re, l2, l3, l4)
	a = m.M
	m.G0 = fs + 16
	rh = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < rh {
		goto a
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = ri
	if ri != 0 {
		goto a
	}
	Fn2144(m, 20214160)
	a = m.M
	goto a
fB:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	jm = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if jm == 20213584 {
		goto b3
	}
	qw = 20213584
	jn = *(*int32)(unsafe.Add(a, uint32(jm+172)))
	if jn != 0 {
		goto jV
	}
	jo = jm
jW:
	if jo != qw {
		goto jX
	}
	jr = 1
b4:
	if jr != 0 {
		goto b3
	}
	qC = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < qC {
		goto jY
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = qC + 1
jY:
	js = b + 248
	LY = *(*int32)(unsafe.Add(a, uint32(c+8)))
	LZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	L0 = m.G0
	bi = L0 - 16
	m.G0 = bi
	if ad == 20198636 {
		goto jZ
	}
	L7 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if L7&255 != 0 {
		goto j0
	}
	Ma = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if Ma != 0 {
		goto j1
	}
	qD = 0
j2:
	Fn8970(m, l4+144, qD, LY, LZ, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(js))) = -1
b5:
	m.G0 = bi + 16
	Mb = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Mb != -1 {
		goto j3
	}
	Mc = m.G0
	fm = Mc - 16
	m.G0 = fm
	qE = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Md = *(*int32)(unsafe.Add(a, uint32(l2)))
	cp = *(*int32)(unsafe.Add(a, uint32(Md)+4))
	qF = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < qF {
		goto j4
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = qF + 1
j4:
	*(*int32)(unsafe.Add(a, uint32(fm)+12)) = cp
	Me = Fn8694(m, qE, l2, fm+12)
	a = m.M
	qG = Me & 255
	if qG != 39 {
		qH = qG
		goto j5
	}
	Mf = Fn8695(m, qE, l2)
	a = m.M
	qH = Mf & 255
j5:
	qI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < qI {
		goto b6
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = qJ
	if qJ != 0 {
		goto b6
	}
	Fn2144(m, cp)
	a = m.M
b6:
	Fn9074(m, l0, qH, l2, l3, l4)
	a = m.M
	m.G0 = fm + 16
	qK = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < qK {
		goto a
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, _consts[20])) = qL
	if qL != 0 {
		goto a
	}
	Fn2144(m, 20213584)
	a = m.M
	goto a
fA:
	Fn8916(m, b+248, l2)
	a = m.M
	LI = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if LI != 1 {
		goto j6
	}
	ahB = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ahB
	ahC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ahC
	ahD = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ahD
	ahE = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ahE
	Fn8999(m, b+392, b+432)
	a = m.M
	ahF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	LJ = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = LJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = ahF
	goto a
fz:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	Ls = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Lt = int32(*(*uint8)(unsafe.Add(a, uint32(Ls)+87)))
	if Lt&2 != 0 {
		goto j7
	}
	p7 = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < p7 {
		goto j8
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = p7 + 1
j8:
	jk = b + 248
	Lu = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Lv = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Lw = m.G0
	bg = Lw - 16
	m.G0 = bg
	if u == 20198636 {
		goto j9
	}
	Lx = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Lx&255 != 0 {
		goto ka
	}
	Ly = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if Ly != 0 {
		goto kb
	}
	p8 = 0
kc:
	Fn8970(m, l4+144, p8, Lu, Lv, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jk))) = -1
b7:
	m.G0 = bg + 16
	Lz = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Lz != -1 {
		goto kd
	}
	LA = m.G0
	fg = LA - 16
	m.G0 = fg
	p9 = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	LB = *(*int32)(unsafe.Add(a, uint32(l2)))
	cn = *(*int32)(unsafe.Add(a, uint32(LB)+4))
	qa = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < qa {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = qa + 1
ke:
	*(*int32)(unsafe.Add(a, uint32(fg)+12)) = cn
	LC = Fn8694(m, p9, l2, fg+12)
	a = m.M
	qb = LC & 255
	if qb != 39 {
		qc = qb
		goto kf
	}
	LD = Fn8695(m, p9, l2)
	a = m.M
	qc = LD & 255
kf:
	qd = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < qd {
		goto b8
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = qe
	if qe != 0 {
		goto b8
	}
	Fn2144(m, cn)
	a = m.M
b8:
	Fn9074(m, l0, qc, l2, l3, l4)
	a = m.M
	m.G0 = fg + 16
	qf = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < qf {
		goto a
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, _consts[21])) = qg
	if qg != 0 {
		goto a
	}
	Fn2144(m, 20187664)
	a = m.M
	goto a
fy:
	ji = *(*int32)(unsafe.Add(a, uint32(l2)))
	Lf = Fn8716(m, ji)
	a = m.M
	if Lf != 0 {
		goto i5
	}
	Lg = m.G0
	A = Lg - 80
	m.G0 = A
	Fn8826(m, A+8)
	a = m.M
	Lh = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if Lh != 1 {
		goto kg
	}
	ahv = *(*int64)(unsafe.Add(a, uint32(A)+40))
	*(*int64)(unsafe.Add(a, uint32(A)+72)) = ahv
	ahw = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+64)) = ahw
	ahx = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+56)) = ahx
	ahy = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+48)) = ahy
	Fn8600(m, 19765580, 33, A+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fx:
	jg = b + 248
	KY = m.G0
	o = KY - 80
	m.G0 = o
	pL = *(*int32)(unsafe.Add(a, uint32(l2)))
	KZ = Fn8715(m, pL)
	a = m.M
	if KZ != 0 {
		goto kh
	}
	Fn8826(m, o+8)
	a = m.M
	K0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if K0 == 1 {
		goto ki
	}
	K1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(K1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < d2 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(fd))) = d2 + 1
	if d2 == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(fd))) = d2
	if d2 != 0 {
		goto z
	}
	Fn2144(m, fd)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(o)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = -1
	pM = o + 8
	Fn8924(m, b+256, pM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jg))) = 1
	Fn8798(m, pM)
	a = m.M
kj:
	m.G0 = o + 80
	K3 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if K3 != 1 {
		goto kk
	}
	jh = b + 432
	pN = *(*int32)(unsafe.Add(a, uint32(l2)))
	K4 = m.G0
	be = K4 - 16
	m.G0 = be
	if pN == 20198636 {
		goto kl
	}
	K5 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if K5&255 != 0 {
		goto km
	}
	K6 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if K6 != 0 {
		goto kn
	}
	pO = 0
ko:
	Fn8970(m, l4+144, pO, 19593592, 4, pN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jh))) = -1
b9:
	m.G0 = be + 16
	K7 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if K7 == -1 {
		goto kp
	}
	K8 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K8
	ahu = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ahu
	Fn9013(m, b+248)
	a = m.M
	goto a
fw:
	je = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn8761(m, b+8, je)
	a = m.M
	KO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if KO != 1 {
		goto i4
	}
	jf = b + 248
	KP = m.G0
	bd = KP - 16
	m.G0 = bd
	if je == 20198636 {
		goto kq
	}
	KQ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if KQ&255 != 0 {
		goto kr
	}
	KR = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if KR != 0 {
		goto ks
	}
	pE = 0
kt:
	Fn8970(m, l4+144, pE, 19593583, 9, je)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jf))) = -1
ca:
	m.G0 = bd + 16
	KS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if KS != -1 {
		goto ku
	}
	KT = m.G0
	fc = KT - 16
	m.G0 = fc
	pF = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	KU = *(*int32)(unsafe.Add(a, uint32(l2)))
	ck = *(*int32)(unsafe.Add(a, uint32(KU)+4))
	pG = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < pG {
		goto kv
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = pG + 1
kv:
	*(*int32)(unsafe.Add(a, uint32(fc)+12)) = ck
	KV = Fn8694(m, pF, l2, fc+12)
	a = m.M
	pH = KV & 255
	if pH != 39 {
		pI = pH
		goto kw
	}
	KW = Fn8695(m, pF, l2)
	a = m.M
	pI = KW & 255
kw:
	pJ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < pJ {
		goto cb
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = pK
	if pK != 0 {
		goto cb
	}
	Fn2144(m, ck)
	a = m.M
cb:
	Fn9074(m, l0, pI, l2, l3, l4)
	a = m.M
	m.G0 = fc + 16
	Fn8914(m, b+8)
	a = m.M
	goto a
fv:
	jc = *(*int32)(unsafe.Add(a, uint32(l2)))
	KB = Fn8714(m, jc)
	a = m.M
	if KB != 0 {
		goto i3
	}
	KC = m.G0
	z = KC - 80
	m.G0 = z
	Fn8826(m, z+8)
	a = m.M
	KD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if KD != 1 {
		goto kx
	}
	ahk = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(z)+72)) = ahk
	ahl = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+64)) = ahl
	ahm = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+56)) = ahm
	ahn = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+48)) = ahn
	Fn8600(m, 19765580, 33, z+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fu:
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Kq = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	Kr = int32(*(*uint8)(unsafe.Add(a, uint32(Kq)+87)))
	if Kr&8 != 0 {
		goto i2
	}
	pg = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < pg {
		goto ky
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = pg + 1
ky:
	jb = b + 248
	Ks = m.G0
	bb = Ks - 16
	m.G0 = bb
	if d1 == 20198636 {
		goto kz
	}
	Kt = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Kt&255 != 0 {
		goto kA
	}
	Ku = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if Ku != 0 {
		goto kB
	}
	ph = 0
kC:
	Fn8970(m, l4+144, ph, 20088957, 5, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jb))) = -1
cc:
	m.G0 = bb + 16
	Kv = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Kv != -1 {
		goto kD
	}
	Kw = m.G0
	fa = Kw - 16
	m.G0 = fa
	pi = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Kx = *(*int32)(unsafe.Add(a, uint32(l2)))
	ci = *(*int32)(unsafe.Add(a, uint32(Kx)+4))
	pj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < pj {
		goto kE
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = pj + 1
kE:
	*(*int32)(unsafe.Add(a, uint32(fa)+12)) = ci
	Ky = Fn8694(m, pi, l2, fa+12)
	a = m.M
	pk = Ky & 255
	if pk != 39 {
		pl = pk
		goto kF
	}
	Kz = Fn8695(m, pi, l2)
	a = m.M
	pl = Kz & 255
kF:
	pm = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < pm {
		goto cd
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = pn
	if pn != 0 {
		goto cd
	}
	Fn2144(m, ci)
	a = m.M
cd:
	Fn9074(m, l0, pl, l2, l3, l4)
	a = m.M
	m.G0 = fa + 16
	po = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < po {
		goto a
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, _consts[22])) = pp
	if pp != 0 {
		goto a
	}
	Fn2144(m, 20154224)
	a = m.M
	goto a
ft:
	e7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	J7 = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	J8 = int32(*(*uint8)(unsafe.Add(a, uint32(J7)+87)))
	if J8&16 != 0 {
		goto kG
	}
	o3 = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < o3 {
		goto kH
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = o3 + 1
kH:
	ja = b + 248
	J9 = m.G0
	ba = J9 - 16
	m.G0 = ba
	if e7 == 20198636 {
		goto kI
	}
	Ka = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Ka&255 != 0 {
		goto kJ
	}
	Kb = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if Kb != 0 {
		goto kK
	}
	o4 = 0
kL:
	Fn8970(m, l4+144, o4, 19593572, 3, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ja))) = -1
ce:
	m.G0 = ba + 16
	Kc = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Kc != -1 {
		goto kM
	}
	Kd = m.G0
	e8 = Kd - 16
	m.G0 = e8
	o5 = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Ke = *(*int32)(unsafe.Add(a, uint32(l2)))
	ch = *(*int32)(unsafe.Add(a, uint32(Ke)+4))
	o6 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < o6 {
		goto kN
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = o6 + 1
kN:
	*(*int32)(unsafe.Add(a, uint32(e8)+12)) = ch
	Kf = Fn8694(m, o5, l2, e8+12)
	a = m.M
	o7 = Kf & 255
	if o7 != 39 {
		o8 = o7
		goto kO
	}
	Kg = Fn8695(m, o5, l2)
	a = m.M
	o8 = Kg & 255
kO:
	o9 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < o9 {
		goto cf
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = pa
	if pa != 0 {
		goto cf
	}
	Fn2144(m, ch)
	a = m.M
cf:
	Fn9074(m, l0, o8, l2, l3, l4)
	a = m.M
	m.G0 = e8 + 16
	pb = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < pb {
		goto a
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = pc
	if pc != 0 {
		goto a
	}
	Fn2144(m, 20225472)
	a = m.M
	goto a
fs:
	oR = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	i8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	cf = *(*int32)(unsafe.Add(a, uint32(i8)+4))
	oS = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < oS {
		goto kP
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = oS + 1
kP:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cf
	JW = Fn8911(m, oR, l2, b+248, 7)
	a = m.M
	if JW&255 != 2 {
		oT = 0
		goto kQ
	}
	JX = Fn8695(m, oR, l2)
	a = m.M
	oT = base.B2i32(JX&255 != 7)
kQ:
	oU = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < oU {
		goto cg
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = oV
	if oV != 0 {
		goto cg
	}
	Fn2144(m, cf)
	a = m.M
cg:
	if oT != 0 {
		goto kR
	}
	Fn9074(m, l0, 7, l2, l3, l4)
	a = m.M
	goto a
fr:
	oF = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	i6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	cd = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	oG = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < oG {
		goto kS
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = oG + 1
kS:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cd
	JL = Fn8911(m, oF, l2, b+248, 6)
	a = m.M
	if JL&255 != 2 {
		oH = 0
		goto kT
	}
	JM = Fn8695(m, oF, l2)
	a = m.M
	oH = base.B2i32(JM&255 != 6)
kT:
	oI = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < oI {
		goto ch
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = oJ
	if oJ != 0 {
		goto ch
	}
	Fn2144(m, cd)
	a = m.M
ch:
	if oH != 0 {
		goto kU
	}
	Fn9074(m, l0, 6, l2, l3, l4)
	a = m.M
	goto a
fq:
	a6 = b + 248
	dY = *(*int32)(unsafe.Add(a, uint32(l2)))
	Ju = m.G0
	e2 = Ju - 48
	m.G0 = e2
	Jv = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if Jv == 20182860 {
		goto kV
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[24]))
	if 1073741823 < dZ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = dZ + 1
	if dZ == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = dZ
	if dZ != 0 {
		goto ar
	}
	Fn2144(m, 20182860)
	a = m.M
ar:
	HN = Fn1341(m, dY)
	a = m.M
	if base.F64_eq(HN, float64(-1)) != 0 {
		goto kW
	}
kX:
	*(*float64)(unsafe.Add(a, uint32(a6)+8)) = HN
kY:
	He = 0
kZ:
	*(*int64)(unsafe.Add(a, uint32(a6))) = He
	m.G0 = e2 + 48
	ag9 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if ag9 != 1 {
		goto k0
	}
	i3 = b + 432
	Jz = m.G0
	a7 = Jz - 16
	m.G0 = a7
	if dY == 20198636 {
		goto k1
	}
	JA = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if JA&255 != 0 {
		goto k2
	}
	JB = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if JB != 0 {
		goto k3
	}
	ow = 0
k4:
	Fn8970(m, l4+144, ow, 19760852, 5, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i3))) = -1
ci:
	m.G0 = a7 + 16
	JC = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if JC == -1 {
		goto k5
	}
	JD = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = JD
	aha = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aha
	Fn9009(m, b+248)
	a = m.M
	goto a
fp:
	iX = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn8690(m, b+248, iX)
	a = m.M
	Ja = int32(*(*uint8)(unsafe.Add(a, uint32(b)+248)))
	if Ja != 1 {
		goto k6
	}
	iY = b + 432
	Jb = m.G0
	a5 = Jb - 16
	m.G0 = a5
	if iX == 20198636 {
		goto k7
	}
	Jc = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Jc&255 != 0 {
		goto k8
	}
	Jd = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if Jd != 0 {
		goto k9
	}
	ol = 0
la:
	Fn8970(m, l4+144, ol, 19764077, 4, iX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iY))) = -1
cj:
	m.G0 = a5 + 16
	Je = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if Je == -1 {
		goto lb
	}
	Jf = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Jf
	ag4 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag4
	Fn8711(m, b+248)
	a = m.M
	goto a
fo:
	iS = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn8722(m, b+248, iS)
	a = m.M
	ag0 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if ag0 != 1 {
		goto lc
	}
	iT = b + 432
	IQ = m.G0
	a4 = IQ - 16
	m.G0 = a4
	if iS == 20198636 {
		goto ld
	}
	IR = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if IR&255 != 0 {
		goto le
	}
	IS = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if IS != 0 {
		goto lf
	}
	oa = 0
lg:
	Fn8970(m, l4+144, oa, 19761052, 3, iS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iT))) = -1
ck:
	m.G0 = a4 + 16
	IT = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if IT != -1 {
		goto lh
	}
	IU = m.G0
	eY = IU - 16
	m.G0 = eY
	ob = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	IV = *(*int32)(unsafe.Add(a, uint32(l2)))
	b9 = *(*int32)(unsafe.Add(a, uint32(IV)+4))
	oc = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < oc {
		goto li
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = oc + 1
li:
	*(*int32)(unsafe.Add(a, uint32(eY)+12)) = b9
	IW = Fn8694(m, ob, l2, eY+12)
	a = m.M
	od = IW & 255
	if od != 39 {
		oe = od
		goto lj
	}
	IX = Fn8695(m, ob, l2)
	a = m.M
	oe = IX & 255
lj:
	of = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < of {
		goto cl
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = og
	if og != 0 {
		goto cl
	}
	Fn2144(m, b9)
	a = m.M
cl:
	Fn9074(m, l0, oe, l2, l3, l4)
	a = m.M
	m.G0 = eY + 16
	Fn8724(m, b+248)
	a = m.M
	goto a
fn:
	IG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if IG == 20198636 {
		goto lk
	}
	IH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	II = m.G0
	eX = II - 16
	m.G0 = eX
	IJ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if IJ != 0 {
		goto ll
	}
	Fn8997(m, l0, IH+8, l2, l3, l4)
	a = m.M
lm:
	m.G0 = eX + 16
	goto a
fm:
	iO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if iO == 20198636 {
		goto i0
	}
	iP = b + 248
	Ix = m.G0
	a3 = Ix - 16
	m.G0 = a3
	if iO == 20198636 {
		goto ln
	}
	Iy = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Iy&255 != 0 {
		goto lo
	}
	Iz = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if Iz != 0 {
		goto lp
	}
	nW = 0
lq:
	Fn8970(m, l4+144, nW, 19760756, 4, iO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iP))) = -1
cm:
	m.G0 = a3 + 16
	IA = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if IA == -1 {
		goto lr
	}
	IB = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = IB
	agZ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = agZ
	goto a
fl:
	Ii = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Ii == 1 {
		goto q
	}
	Ij = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+200)))
	if nK == 2 {
		goto ls
	}
	nL = nK
lt:
	if nL&1 == 0 {
		goto q
	}
	b4 = b + 104
	nM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nN = *(*int32)(unsafe.Add(a, uint32(l2)))
	Ik = m.G0
	b5 = Ik - 48
	m.G0 = b5
	a2 = *(*int32)(unsafe.Add(a, uint32(nN)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iL {
		dW = iL
		goto lu
	}
	nO = iL + 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = nO
	dW = nO
lu:
	if a2 == nM {
		goto lv
	}
	if 1073741823 < dW {
		goto cn
	}
	nP = dW + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = nP
	if nP != 0 {
		goto cn
	}
	Fn2144(m, a2)
	a = m.M
cn:
	nQ = Fn585(m, nN, nM)
	a = m.M
	if -1 < nQ {
		goto lw
	}
	eT = Fn4125(m)
	a = m.M
	if eT == 0 {
		goto lx
	}
	Il = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	Im = *(*int32)(unsafe.Add(a, _consts[14]))
	if Im == 2 {
		goto ly
	}
	Fn8564(m, b5+47)
	a = m.M
ly:
	In = *(*int32)(unsafe.Add(a, _consts[15]))
	if Il == In {
		goto lz
	}
	Fn8565(m, b5+8, eT)
	a = m.M
lA:
	eU = b5 + 8
	agM = *(*int64)(unsafe.Add(a, uint32(eU)+24))
	*(*int64)(unsafe.Add(a, uint32(b4)+32)) = agM
	agN = *(*int64)(unsafe.Add(a, uint32(eU)+16))
	*(*int64)(unsafe.Add(a, uint32(b4)+24)) = agN
	agO = *(*int64)(unsafe.Add(a, uint32(eU)+8))
	*(*int64)(unsafe.Add(a, uint32(b4)+16)) = agO
	agP = *(*int64)(unsafe.Add(a, uint32(eU)))
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = agP
	nS = 1
lB:
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(nS)
	m.G0 = b5 + 48
	Io = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if Io != 1 {
		goto lC
	}
	agQ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = agQ
	agR = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = agR
	agS = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = agS
	agT = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = agT
	Fn9002(m, b+392, b+248)
	a = m.M
	goto h
fk:
	Ih = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nm = Ih + 64
	goto Q
fj:
	Fn9067(m, b+248, c+8, l2, l4, l3)
	a = m.M
	If = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if If == -1 {
		goto lD
	}
	Ig = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Ig
	agL = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = agL
	goto a
fi:
	Fn8907(m, b+432, c+4, l2, l4)
	a = m.M
	H3 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if H3 != 1 {
		goto lE
	}
	agC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = agC
	agD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = agD
	agE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = agE
	agF = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = agF
	H4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	H5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn8906(m, b+248, b+64, H4, H5, l4)
	a = m.M
	H6 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if H6 == 0 {
		goto lF
	}
	agG = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = agG
	agH = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = agH
	agI = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = agI
	agJ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = agJ
	Fn8999(m, b+232, b+392)
	a = m.M
	H7 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H7
	agK = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = agK
	goto a
f5:
	HZ = m.G0
	eR = HZ - 16
	m.G0 = eR
	nw = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	H0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b1 = *(*int32)(unsafe.Add(a, uint32(H0)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < nx {
		goto lG
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = nx + 1
lG:
	*(*int32)(unsafe.Add(a, uint32(eR)+12)) = b1
	H1 = Fn8694(m, nw, l2, eR+12)
	a = m.M
	ny = H1 & 255
	if ny != 39 {
		nz = ny
		goto lH
	}
	H2 = Fn8695(m, nw, l2)
	a = m.M
	nz = H2 & 255
lH:
	nA = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < nA {
		goto co
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = nB
	if nB != 0 {
		goto co
	}
	Fn2144(m, b1)
	a = m.M
co:
	Fn9074(m, l0, nz, l2, l3, l4)
	a = m.M
	m.G0 = eR + 16
	goto a
f4:
	HW = *(*int32)(unsafe.Add(a, uint32(b)+440))
	HX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+436)))
	if HX != 0 {
		goto lI
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if eQ == 0 {
		goto iZ
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	b0 = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if b0 == 0 {
		goto O
	}
	nu = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741824 <= nu {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = nu + 1
	goto O
lI:
	HY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	nv = 0
	iD = nv
	iE = nv
	iF = HY
	goto o
lF:
	Ib = m.G0
	eS = Ib - 16
	m.G0 = eS
	nE = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Ic = *(*int32)(unsafe.Add(a, uint32(l2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(Ic)+4))
	nF = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < nF {
		goto lJ
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = nF + 1
lJ:
	*(*int32)(unsafe.Add(a, uint32(eS)+12)) = b3
	Id = Fn8694(m, nE, l2, eS+12)
	a = m.M
	nG = Id & 255
	if nG != 39 {
		nH = nG
		goto lK
	}
	Ie = Fn8695(m, nE, l2)
	a = m.M
	nH = Ie & 255
lK:
	nI = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < nI {
		goto cp
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = nJ
	if nJ != 0 {
		goto cp
	}
	Fn2144(m, b3)
	a = m.M
cp:
	Fn9074(m, l0, nH, l2, l3, l4)
	a = m.M
	m.G0 = eS + 16
	goto a
lE:
	H8 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	H9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+436)))
	if H9 != 0 {
		goto lL
	}
	iK = *(*int32)(unsafe.Add(a, uint32(c+28)))
	dV = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	b2 = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if b2 == 0 {
		goto P
	}
	nC = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741824 <= nC {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = nC + 1
	goto P
lL:
	Ia = *(*int32)(unsafe.Add(a, uint32(c)+36))
	nD = 0
	iy = nD
	iz = nD
	iA = Ia
	goto p
lD:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
ls:
	nL = Ij
	goto lt
lz:
	Fn8570(m, eT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*uint8)(unsafe.Add(a, uint32(b4)+1)) = uint8(eV)
	nS = 0
	goto lB
lw:
	eV = base.B2i32(nQ == 1)
	goto A
lx:
	Fn8566(m, b5+8)
	a = m.M
	goto lA
lv:
	iM = 0
	if 1073741823 < dW {
		eV = iM
		goto A
	}
	nR = dW + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = nR
	if nR != 0 {
		eV = iM
		goto A
	}
	Fn2144(m, a2)
	a = m.M
	eV = iM
	goto A
lC:
	Ip = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	if Ip != 1 {
		goto q
	}
	Fn8827(m, b+248, l2)
	a = m.M
	Iq = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Iq == 1 {
		agU = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = agU
		agV = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = agV
		agW = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = agW
		agX = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = agX
		Fn9002(m, b+392, b+432)
		a = m.M
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dX == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dX
	iN = b + 392
	Ir = m.G0
	b6 = Ir - 16
	m.G0 = b6
	Is = *(*int32)(unsafe.Add(a, uint32(l4)+204))
	nT = *(*int32)(unsafe.Add(a, uint32(b+248)))
	It = *(*int32)(unsafe.Add(a, uint32(nT)+72))
	*(*int32)(unsafe.Add(a, uint32(l4)+204)) = It
	Iu = *(*int32)(unsafe.Add(a, uint32(nT)+64))
	Fn8997(m, b6+4, Iu+8, l2, l3, l4)
	a = m.M
	Iv = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if Iv == -1 {
		goto lM
	}
	Iw = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	*(*int32)(unsafe.Add(a, uint32(iN)+8)) = Iw
	agY = *(*int64)(unsafe.Add(a, uint32(b6)+4))
	*(*int64)(unsafe.Add(a, uint32(iN))) = agY
lN:
	*(*int32)(unsafe.Add(a, uint32(l4)+204)) = Is
	m.G0 = b6 + 16
	nU = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < nU {
		goto h
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = nV
	if nV != 0 {
		goto h
	}
	Fn2144(m, dX)
	a = m.M
	goto h
lM:
	*(*int32)(unsafe.Add(a, uint32(iN))) = -1
	goto lN
ln:
	*(*int32)(unsafe.Add(a, uint32(iP))) = -1
	goto cm
lo:
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(a3))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(a3)
	Fn8591(m, iP, 16780778, a3+8)
	a = m.M
	goto cm
lp:
	nW = l4 + 212
	goto lq
lr:
	IC = m.G0
	eW = IC - 16
	m.G0 = eW
	nX = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	ID = *(*int32)(unsafe.Add(a, uint32(l2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(ID)+4))
	nY = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < nY {
		goto lO
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = nY + 1
lO:
	*(*int32)(unsafe.Add(a, uint32(eW)+12)) = b7
	IE = Fn8694(m, nX, l2, eW+12)
	a = m.M
	nZ = IE & 255
	if nZ != 39 {
		n0 = nZ
		goto lP
	}
	IF = Fn8695(m, nX, l2)
	a = m.M
	n0 = IF & 255
lP:
	n1 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < n1 {
		goto cq
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = n2
	if n2 != 0 {
		goto cq
	}
	Fn2144(m, b7)
	a = m.M
cq:
	Fn9074(m, l0, n0, l2, l3, l4)
	a = m.M
	m.G0 = eW + 16
	goto a
lk:
	IN = *(*int32)(unsafe.Add(a, uint32(l3)))
	iQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(IN-iQ) {
		iR = iQ
		goto lQ
	}
	n9 = 1
	Fn8631(m, l3, iQ, 4, n9, n9)
	a = m.M
	IO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	iR = IO
lQ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = iR + 4
	IP = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(IP+iR))) = 1819047278
	goto a
ll:
	n3 = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	IK = *(*int32)(unsafe.Add(a, uint32(l2)))
	b8 = *(*int32)(unsafe.Add(a, uint32(IK)+4))
	n4 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < n4 {
		goto lR
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = n4 + 1
lR:
	*(*int32)(unsafe.Add(a, uint32(eX)+12)) = b8
	IL = Fn8694(m, n3, l2, eX+12)
	a = m.M
	n5 = IL & 255
	if n5 != 39 {
		n6 = n5
		goto lS
	}
	IM = Fn8695(m, n3, l2)
	a = m.M
	n6 = IM & 255
lS:
	n7 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < n7 {
		goto cr
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = n8
	if n8 != 0 {
		goto cr
	}
	Fn2144(m, b8)
	a = m.M
cr:
	Fn9074(m, l0, n6, l2, l3, l4)
	a = m.M
	goto lm
lh:
	I9 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I9
	ag3 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag3
	Fn8724(m, b+248)
	a = m.M
	goto a
lc:
	IY = *(*int32)(unsafe.Add(a, uint32(b)+260))
	IZ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	iU = b + 256
	I0 = m.G0
	h = I0 - 48
	m.G0 = h
	I1 = *(*int32)(unsafe.Add(a, uint32(iU)))
	if I1 == -1 {
		goto lT
	}
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = h + 16
	I2 = Fn9135(m, iU, h+28)
	a = m.M
	if I2 != 0 {
		goto lU
	}
	I3 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	oh = *(*int32)(unsafe.Add(a, uint32(h)+20))
	I4 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	Fn9136(m, h+4, oh, I4)
	a = m.M
	iV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	oi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if oi == -1 {
		goto lV
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	eZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(ca) <= uint32(I5-eZ) {
		goto lW
	}
	oj = 1
	Fn8631(m, l3, eZ, ca, oj, oj)
	a = m.M
	I6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	e0 = I6
lX:
	if ca == 0 {
		iW = e0
		goto cs
	}
	I7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, I7+e0, iV, ca)
	iW = e0
cs:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = iW + ca
	if oi == 0 {
		goto lY
	}
	Fn12725(m, iV)
	a = m.M
lY:
	if I3 == 0 {
		goto ct
	}
	Fn12725(m, oh)
	a = m.M
ct:
	m.G0 = h + 48
	if IZ < 1 {
		goto a
	}
	Fn12726(m, IY)
	a = m.M
	goto a
ld:
	*(*int32)(unsafe.Add(a, uint32(iT))) = -1
	goto ck
le:
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(a4))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(a4)
	Fn8591(m, iT, 16780778, a4+8)
	a = m.M
	goto ck
lf:
	oa = l4 + 212
	goto lg
lV:
	ok = h + 28
	Fn9137(m, ok, iV)
	a = m.M
	ag2 = *(*int64)(unsafe.Add(a, uint32(h)+28))
	I8 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = I8
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = ag2
	Fn8600(m, 19579088, 14, ok, 19579072, 19579104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lU:
	Fn8600(m, 20089860, 55, h+47, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lT:
	ag1 = *(*int64)(unsafe.Add(a, uint32(iU)+8))
	Fn9093(m, l0, l3, ag1)
	a = m.M
	goto ct
lW:
	if ca == 0 {
		iW = eZ
		goto cs
	}
	e0 = eZ
	goto lX
lb:
	Jq = m.G0
	e1 = Jq - 16
	m.G0 = e1
	oq = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Jr = *(*int32)(unsafe.Add(a, uint32(l2)))
	cb = *(*int32)(unsafe.Add(a, uint32(Jr)+4))
	or = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < or {
		goto lZ
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = or + 1
lZ:
	*(*int32)(unsafe.Add(a, uint32(e1)+12)) = cb
	Js = Fn8694(m, oq, l2, e1+12)
	a = m.M
	os = Js & 255
	if os != 39 {
		ot = os
		goto l0
	}
	Jt = Fn8695(m, oq, l2)
	a = m.M
	ot = Jt & 255
l0:
	ou = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ou {
		goto cu
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = ov
	if ov != 0 {
		goto cu
	}
	Fn2144(m, cb)
	a = m.M
cu:
	Fn9074(m, l0, ot, l2, l3, l4)
	a = m.M
	m.G0 = e1 + 16
	goto a5
k6:
	Jg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+249)))
	if Jg != 0 {
		goto l1
	}
	Jh = *(*int32)(unsafe.Add(a, uint32(l3)))
	iZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 4 < uint32(Jh-iZ) {
		i0 = iZ
		goto l2
	}
	om = 1
	Fn8631(m, l3, iZ, 5, om, om)
	a = m.M
	Ji = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	i0 = Ji
l2:
	Jj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	on = Jj + i0
	Jk = 0
	Jl = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(on))) = Jl
	Jm = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(on)+4)) = uint8(Jm)
	op = i0 + 5
l3:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = op
	goto a5
k7:
	*(*int32)(unsafe.Add(a, uint32(iY))) = -1
	goto cj
k8:
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(a5))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(a5)
	Fn8591(m, iY, 16780778, a5+8)
	a = m.M
	goto cj
k9:
	ol = l4 + 212
	goto la
l1:
	Jn = *(*int32)(unsafe.Add(a, uint32(l3)))
	i1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(Jn-i1) {
		i2 = i1
		goto l4
	}
	oo = 1
	Fn8631(m, l3, i1, 4, oo, oo)
	a = m.M
	Jo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	i2 = Jo
l4:
	Jp = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(Jp+i2))) = 1702195828
	op = i2 + 4
	goto l3
kW:
	e3 = Fn4125(m)
	a = m.M
	if e3 == 0 {
		goto kX
	}
	Jw = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	Jx = *(*int32)(unsafe.Add(a, _consts[14]))
	if Jx == 2 {
		goto l5
	}
	Fn8564(m, e2+47)
	a = m.M
l5:
	Jy = *(*int32)(unsafe.Add(a, _consts[15]))
	if Jw != Jy {
		goto l6
	}
	Fn8570(m, e3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kV:
	apj = *(*float64)(unsafe.Add(a, uint32(dY)+8))
	*(*float64)(unsafe.Add(a, uint32(a6)+8)) = apj
	goto kY
l6:
	d0 = e2 + 8
	Fn8565(m, d0, e3)
	a = m.M
	ag5 = *(*int64)(unsafe.Add(a, uint32(d0)+24))
	*(*int64)(unsafe.Add(a, uint32(a6)+32)) = ag5
	ag6 = *(*int64)(unsafe.Add(a, uint32(d0)+16))
	*(*int64)(unsafe.Add(a, uint32(a6)+24)) = ag6
	ag7 = *(*int64)(unsafe.Add(a, uint32(d0)+8))
	*(*int64)(unsafe.Add(a, uint32(a6)+16)) = ag7
	ag8 = *(*int64)(unsafe.Add(a, uint32(d0)))
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = ag8
	He = 1
	goto kZ
k5:
	JH = m.G0
	e4 = JH - 16
	m.G0 = e4
	oz = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	JI = *(*int32)(unsafe.Add(a, uint32(l2)))
	cc = *(*int32)(unsafe.Add(a, uint32(JI)+4))
	oA = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < oA {
		goto l7
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = oA + 1
l7:
	*(*int32)(unsafe.Add(a, uint32(e4)+12)) = cc
	JJ = Fn8694(m, oz, l2, e4+12)
	a = m.M
	oB = JJ & 255
	if oB != 39 {
		oC = oB
		goto l8
	}
	JK = Fn8695(m, oz, l2)
	a = m.M
	oC = JK & 255
l8:
	oD = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < oD {
		goto cv
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = oE
	if oE != 0 {
		goto cv
	}
	Fn2144(m, cc)
	a = m.M
cv:
	Fn9074(m, l0, oC, l2, l3, l4)
	a = m.M
	m.G0 = e4 + 16
	goto a6
k0:
	eP = *(*float64)(unsafe.Add(a, uint32(b)+256))
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if base.F64_ne(eP, eP) != 0 {
		goto l9
	}
	if base.F64_eq(base.F64_abs(eP), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ma
	}
cw:
	Fn9138(m, l0, l3, eP)
	a = m.M
B:
	goto a6
k1:
	*(*int32)(unsafe.Add(a, uint32(i3))) = -1
	goto ci
k2:
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(a7))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(a7)
	Fn8591(m, i3, 16780778, a7+8)
	a = m.M
	goto ci
k3:
	ow = l4 + 212
	goto k4
cx:
	JE = *(*int32)(unsafe.Add(a, uint32(l3)))
	i4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(JE-i4) {
		i5 = i4
		goto mb
	}
	oy = 1
	Fn8631(m, l3, i4, 4, oy, oy)
	a = m.M
	JF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	i5 = JF
mb:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = i5 + 4
	JG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(JG+i5))) = 1819047278
	goto B
mc:
	if -1 < base.I64_reinterpret_f64(eP) {
		goto md
	}
	Fn9094(m, l0, l3, 19580168, 9)
	a = m.M
	goto B
me:
	Fn9094(m, l0, l3, 19630217, 3)
	a = m.M
	goto B
ma:
	switch ox & 255 {
	default:
		goto cx
	case 1:
		goto cw
	case 2:
		goto mc
	}
l9:
	switch ox & 255 {
	default:
		goto cx
	case 1:
		goto cw
	case 2:
		goto me
	}
md:
	Fn9094(m, l0, l3, 19580177, 8)
	a = m.M
	goto B
kU:
	i7 = b + 248
	JN = m.G0
	a8 = JN - 16
	m.G0 = a8
	if i6 == 20198636 {
		goto mf
	}
	JO = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if JO&255 != 0 {
		goto mg
	}
	JP = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if JP != 0 {
		goto mh
	}
	oK = 0
mi:
	Fn8970(m, l4+144, oK, 19760452, 7, i6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i7))) = -1
cy:
	m.G0 = a8 + 16
	JQ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if JQ == -1 {
		goto mj
	}
	JR = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = JR
	ahb = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ahb
	goto a
mf:
	*(*int32)(unsafe.Add(a, uint32(i7))) = -1
	goto cy
mg:
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(a8))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(a8)
	Fn8591(m, i7, 16780778, a8+8)
	a = m.M
	goto cy
mh:
	oK = l4 + 212
	goto mi
mj:
	JS = m.G0
	e5 = JS - 16
	m.G0 = e5
	oL = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	JT = *(*int32)(unsafe.Add(a, uint32(l2)))
	ce = *(*int32)(unsafe.Add(a, uint32(JT)+4))
	oM = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < oM {
		goto mk
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = oM + 1
mk:
	*(*int32)(unsafe.Add(a, uint32(e5)+12)) = ce
	JU = Fn8694(m, oL, l2, e5+12)
	a = m.M
	oN = JU & 255
	if oN != 39 {
		oO = oN
		goto ml
	}
	JV = Fn8695(m, oL, l2)
	a = m.M
	oO = JV & 255
ml:
	oP = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < oP {
		goto cz
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = oQ
	if oQ != 0 {
		goto cz
	}
	Fn2144(m, ce)
	a = m.M
cz:
	Fn9074(m, l0, oO, l2, l3, l4)
	a = m.M
	m.G0 = e5 + 16
	goto a
kR:
	i9 = b + 248
	JY = m.G0
	a9 = JY - 16
	m.G0 = a9
	if i8 == 20198636 {
		goto mm
	}
	JZ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if JZ&255 != 0 {
		goto mn
	}
	J0 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if J0 != 0 {
		goto mo
	}
	oW = 0
mp:
	Fn8970(m, l4+144, oW, 19593564, 8, i8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i9))) = -1
cA:
	m.G0 = a9 + 16
	J1 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if J1 == -1 {
		goto mq
	}
	J2 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J2
	ahc = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ahc
	goto a
mm:
	*(*int32)(unsafe.Add(a, uint32(i9))) = -1
	goto cA
mn:
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(a9))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(a9)
	Fn8591(m, i9, 16780778, a9+8)
	a = m.M
	goto cA
mo:
	oW = l4 + 212
	goto mp
mq:
	J3 = m.G0
	e6 = J3 - 16
	m.G0 = e6
	oX = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	J4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	cg = *(*int32)(unsafe.Add(a, uint32(J4)+4))
	oY = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < oY {
		goto mr
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = oY + 1
mr:
	*(*int32)(unsafe.Add(a, uint32(e6)+12)) = cg
	J5 = Fn8694(m, oX, l2, e6+12)
	a = m.M
	oZ = J5 & 255
	if oZ != 39 {
		o0 = oZ
		goto ms
	}
	J6 = Fn8695(m, oX, l2)
	a = m.M
	o0 = J6 & 255
ms:
	o1 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < o1 {
		goto cB
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = o2
	if o2 != 0 {
		goto cB
	}
	Fn2144(m, cg)
	a = m.M
cB:
	Fn9074(m, l0, o0, l2, l3, l4)
	a = m.M
	m.G0 = e6 + 16
	goto a
kM:
	Kp = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Kp
	ahi = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ahi
	pe = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < pe {
		goto a
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = pf
	if pf != 0 {
		goto a
	}
	Fn2144(m, 20225472)
	a = m.M
	goto a
kG:
	e9 = b + 248
	Kh = m.G0
	j = Kh - 80
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = 0
	pd = Fn3114(m, e7, j+48)
	a = m.M
	if pd != 0 {
		goto mt
	}
	Fn8616(m, j+16)
	a = m.M
	Ki = *(*int32)(unsafe.Add(a, uint32(j)+16))
	Kj = *(*int32)(unsafe.Add(a, uint32(j)+44))
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = Kj
	ahd = *(*int64)(unsafe.Add(a, uint32(j)+36))
	*(*int64)(unsafe.Add(a, uint32(j)+68)) = ahd
	ahe = *(*int64)(unsafe.Add(a, uint32(j)+28))
	*(*int64)(unsafe.Add(a, uint32(j)+60)) = ahe
	ahf = *(*int64)(unsafe.Add(a, uint32(j)+20))
	*(*int64)(unsafe.Add(a, uint32(j)+52)) = ahf
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = Ki
	Fn9002(m, e9, j+48)
	a = m.M
cC:
	m.G0 = j + 80
	Kn = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Kn == -1 {
		goto mu
	}
	Ko = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Ko
	ahh = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ahh
	goto a
kI:
	*(*int32)(unsafe.Add(a, uint32(ja))) = -1
	goto ce
kJ:
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(ba))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(ba)
	Fn8591(m, ja, 16780778, ba+8)
	a = m.M
	goto ce
kK:
	o4 = l4 + 212
	goto kL
mt:
	Kk = *(*int32)(unsafe.Add(a, uint32(j)+48))
	Fn9094(m, j+8, l3, pd, Kk)
	a = m.M
	Kl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if Kl != -1 {
		Km = *(*int32)(unsafe.Add(a, uint32(j)+16))
		*(*int32)(unsafe.Add(a, uint32(e9)+8)) = Km
		ahg = *(*int64)(unsafe.Add(a, uint32(j)+8))
		*(*int64)(unsafe.Add(a, uint32(e9))) = ahg
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = -1
	goto cC
mu:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
kz:
	*(*int32)(unsafe.Add(a, uint32(jb))) = -1
	goto cc
kA:
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(bb))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bb)
	Fn8591(m, jb, 16780778, bb+8)
	a = m.M
	goto cc
kB:
	ph = l4 + 212
	goto kC
kD:
	KA = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = KA
	ahj = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ahj
	pq = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < pq {
		goto a
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, _consts[22])) = pr
	if pr != 0 {
		goto a
	}
	Fn2144(m, 20154224)
	a = m.M
	goto a
cD:
	jd = b + 248
	KF = m.G0
	bc = KF - 16
	m.G0 = bc
	if jc == 20198636 {
		goto mv
	}
	KG = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if KG&255 != 0 {
		goto mw
	}
	KH = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if KH != 0 {
		goto mx
	}
	pt = 0
my:
	Fn8970(m, l4+144, pt, 19593575, 8, jc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jd))) = -1
cE:
	m.G0 = bc + 16
	KI = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if KI != -1 {
		goto mz
	}
	KJ = m.G0
	fb = KJ - 16
	m.G0 = fb
	pu = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	KK = *(*int32)(unsafe.Add(a, uint32(l2)))
	cj = *(*int32)(unsafe.Add(a, uint32(KK)+4))
	pv = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < pv {
		goto mA
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = pv + 1
mA:
	*(*int32)(unsafe.Add(a, uint32(fb)+12)) = cj
	KL = Fn8694(m, pu, l2, fb+12)
	a = m.M
	pw = KL & 255
	if pw != 39 {
		px = pw
		goto mB
	}
	KM = Fn8695(m, pu, l2)
	a = m.M
	px = KM & 255
mB:
	py = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < py {
		goto cF
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = pz
	if pz != 0 {
		goto cF
	}
	Fn2144(m, cj)
	a = m.M
cF:
	Fn9074(m, l0, px, l2, l3, l4)
	a = m.M
	m.G0 = fb + 16
	pA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < pA {
		goto a
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = pB
	if pB != 0 {
		goto a
	}
	Fn2144(m, ay)
	a = m.M
	goto a
mC:
	ay = *(*int32)(unsafe.Add(a, uint32(KE)+4))
	ps = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ps {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ps + 1
	goto cD
kx:
	KE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.G0 = z + 80
	goto mC
mv:
	*(*int32)(unsafe.Add(a, uint32(jd))) = -1
	goto cE
mw:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(bc))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bc)
	Fn8591(m, jd, 16780778, bc+8)
	a = m.M
	goto cE
mx:
	pt = l4 + 212
	goto my
mz:
	KN = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = KN
	aho = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aho
	pC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < pC {
		goto a
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = pD
	if pD != 0 {
		goto a
	}
	Fn2144(m, ay)
	a = m.M
	goto a
kq:
	*(*int32)(unsafe.Add(a, uint32(jf))) = -1
	goto ca
kr:
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(bd))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bd)
	Fn8591(m, jf, 16780778, bd+8)
	a = m.M
	goto ca
ks:
	pE = l4 + 212
	goto kt
ku:
	KX = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = KX
	ahp = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ahp
	Fn8914(m, b+8)
	a = m.M
	goto a
ki:
	ahq = *(*int64)(unsafe.Add(a, uint32(o)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+72)) = ahq
	ahr = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+64)) = ahr
	ahs = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+56)) = ahs
	aht = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = aht
	Fn8600(m, 19765580, 33, o+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kh:
	K2 = Fn8714(m, pL)
	a = m.M
	if K2 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(jg))) = 0
	*(*int32)(unsafe.Add(a, uint32(jg)+4)) = l2
	goto kj
kp:
	Lb = m.G0
	fe = Lb - 16
	m.G0 = fe
	pP = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Lc = *(*int32)(unsafe.Add(a, uint32(l2)))
	cl = *(*int32)(unsafe.Add(a, uint32(Lc)+4))
	pQ = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < pQ {
		goto mD
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = pQ + 1
mD:
	*(*int32)(unsafe.Add(a, uint32(fe)+12)) = cl
	Ld = Fn8694(m, pP, l2, fe+12)
	a = m.M
	pR = Ld & 255
	if pR != 39 {
		pS = pR
		goto mE
	}
	Le = Fn8695(m, pP, l2)
	a = m.M
	pS = Le & 255
mE:
	pT = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < pT {
		goto cG
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = pU
	if pU != 0 {
		goto cG
	}
	Fn2144(m, cl)
	a = m.M
cG:
	Fn9074(m, l0, pS, l2, l3, l4)
	a = m.M
	m.G0 = fe + 16
	goto a7
kk:
	K9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	La = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9076(m, l0, K9, La, l3)
	a = m.M
	goto a7
kl:
	*(*int32)(unsafe.Add(a, uint32(jh))) = -1
	goto b9
km:
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(be))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(be)
	Fn8591(m, jh, 16780778, be+8)
	a = m.M
	goto b9
kn:
	pO = l4 + 212
	goto ko
cH:
	jj = b + 248
	Lj = m.G0
	bf = Lj - 16
	m.G0 = bf
	if ji == 20198636 {
		goto mF
	}
	Lk = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Lk&255 != 0 {
		goto mG
	}
	Ll = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if Ll != 0 {
		goto mH
	}
	pW = 0
mI:
	Fn8970(m, l4+144, pW, 19590884, 4, ji)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jj))) = -1
cI:
	m.G0 = bf + 16
	Lm = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Lm != -1 {
		goto mJ
	}
	Ln = m.G0
	ff = Ln - 16
	m.G0 = ff
	pX = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Lo = *(*int32)(unsafe.Add(a, uint32(l2)))
	cm = *(*int32)(unsafe.Add(a, uint32(Lo)+4))
	pY = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < pY {
		goto mK
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = pY + 1
mK:
	*(*int32)(unsafe.Add(a, uint32(ff)+12)) = cm
	Lp = Fn8694(m, pX, l2, ff+12)
	a = m.M
	pZ = Lp & 255
	if pZ != 39 {
		p0 = pZ
		goto mL
	}
	Lq = Fn8695(m, pX, l2)
	a = m.M
	p0 = Lq & 255
mL:
	p1 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < p1 {
		goto cJ
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = p2
	if p2 != 0 {
		goto cJ
	}
	Fn2144(m, cm)
	a = m.M
cJ:
	Fn9074(m, l0, p0, l2, l3, l4)
	a = m.M
	m.G0 = ff + 16
	p3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < p3 {
		goto a
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = p4
	if p4 != 0 {
		goto a
	}
	Fn2144(m, az)
	a = m.M
	goto a
mM:
	az = *(*int32)(unsafe.Add(a, uint32(Li)+8))
	pV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < pV {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = pV + 1
	goto cH
kg:
	Li = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.G0 = A + 80
	goto mM
mF:
	*(*int32)(unsafe.Add(a, uint32(jj))) = -1
	goto cI
mG:
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(bf))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bf)
	Fn8591(m, jj, 16780778, bf+8)
	a = m.M
	goto cI
mH:
	pW = l4 + 212
	goto mI
mJ:
	Lr = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Lr
	ahz = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ahz
	p5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < p5 {
		goto a
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = p6
	if p6 != 0 {
		goto a
	}
	Fn2144(m, az)
	a = m.M
	goto a
kd:
	LH = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = LH
	ahA = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ahA
	qj = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < qj {
		goto a
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, _consts[21])) = qk
	if qk != 0 {
		goto a
	}
	Fn2144(m, 20187664)
	a = m.M
	goto a
j7:
	LE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	Fn9077(m, b+248, l3, 1, LE)
	a = m.M
	Hf = *(*int64)(unsafe.Add(a, uint32(b)+252))
	qh = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if qh == -1 {
		goto mN
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Hf
	*(*int32)(unsafe.Add(a, uint32(l0))) = qh
	goto a
j9:
	*(*int32)(unsafe.Add(a, uint32(jk))) = -1
	goto b7
ka:
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(bg))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bg)
	Fn8591(m, jk, 16780778, bg+8)
	a = m.M
	goto b7
kb:
	p8 = l4 + 212
	goto kc
mN:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Hf
	LF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fh = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	LG = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if fi == 0 {
		goto R
	}
	qi = *(*int32)(unsafe.Add(a, uint32(fi)))
	if qi < 1073741824 {
		goto i6
	}
	goto R
j6:
	LK = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if LK == 2 {
		goto mO
	}
	ql = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9077(m, b+248, l3, 1, ql)
	a = m.M
	Hg = *(*int64)(unsafe.Add(a, uint32(b)+252))
	qm = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if qm != -1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Hg
		*(*int32)(unsafe.Add(a, uint32(l0))) = qm
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Hg
	LW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	fl = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if fl == 0 {
		goto V
	}
	qv = *(*int32)(unsafe.Add(a, uint32(fl)))
	if qv < 1073741824 {
		goto i7
	}
	goto V
mO:
	jl = b + 248
	LL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	LM = *(*int32)(unsafe.Add(a, uint32(c+12)))
	qn = *(*int32)(unsafe.Add(a, uint32(l2)))
	LN = m.G0
	bh = LN - 16
	m.G0 = bh
	if qn == 20198636 {
		goto mP
	}
	LO = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if LO&255 != 0 {
		goto mQ
	}
	LP = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if LP != 0 {
		goto mR
	}
	qo = 0
mS:
	Fn8970(m, l4+144, qo, LL, LM, qn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jl))) = -1
cK:
	m.G0 = bh + 16
	LQ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if LQ == -1 {
		goto mT
	}
	LR = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = LR
	ahG = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ahG
	goto a
mP:
	*(*int32)(unsafe.Add(a, uint32(jl))) = -1
	goto cK
mQ:
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(bh))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bh)
	Fn8591(m, jl, 16780778, bh+8)
	a = m.M
	goto cK
mR:
	qo = l4 + 212
	goto mS
mT:
	LS = m.G0
	fj = LS - 16
	m.G0 = fj
	qp = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	LT = *(*int32)(unsafe.Add(a, uint32(l2)))
	co = *(*int32)(unsafe.Add(a, uint32(LT)+4))
	qq = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < qq {
		goto mU
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = qq + 1
mU:
	*(*int32)(unsafe.Add(a, uint32(fj)+12)) = co
	LU = Fn8694(m, qp, l2, fj+12)
	a = m.M
	qr = LU & 255
	if qr != 39 {
		qs = qr
		goto mV
	}
	LV = Fn8695(m, qp, l2)
	a = m.M
	qs = LV & 255
mV:
	qt = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < qt {
		goto cL
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = qu
	if qu != 0 {
		goto cL
	}
	Fn2144(m, co)
	a = m.M
cL:
	Fn9074(m, l0, qs, l2, l3, l4)
	a = m.M
	m.G0 = fj + 16
	goto a
j3:
	MG = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = MG
	ahZ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ahZ
	q1 = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < q1 {
		goto a
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, _consts[20])) = q2
	if q2 != 0 {
		goto a
	}
	Fn2144(m, 20213584)
	a = m.M
	goto a
b3:
	Mg = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	Fn9077(m, b+248, l3, 1, Mg)
	a = m.M
	Hh = *(*int64)(unsafe.Add(a, uint32(b)+252))
	qM = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if qM == -1 {
		goto mW
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Hh
	*(*int32)(unsafe.Add(a, uint32(l0))) = qM
	goto a
as:
	jr = jq
	goto b4
jV:
	qy = 0
	qz = *(*int32)(unsafe.Add(a, uint32(jn+8)))
	if qz < 1 {
		jq = qy
		goto as
	}
	jp = jn + 16
	qA = qz
mX:
	LX = *(*int32)(unsafe.Add(a, uint32(jp)))
	if LX == qw {
		goto mY
	}
	qB = qA + -1
	if qB == 0 {
		jq = qy
		goto as
	}
	jp = jp + 4
	qA = qB
	goto mX
mZ:
	jq = 0
	goto as
jX:
	qx = *(*int32)(unsafe.Add(a, uint32(jo+128)))
	if qx != 0 {
		jo = qx
		goto jW
	}
	goto mZ
mY:
	jr = 1
	goto b4
jZ:
	*(*int32)(unsafe.Add(a, uint32(js))) = -1
	goto b5
j0:
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(bi))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bi)
	Fn8591(m, js, 16780778, bi+8)
	a = m.M
	goto b5
j1:
	qD = l4 + 212
	goto j2
mW:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Hh
	Mh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	qN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < qN {
		goto m0
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = qN + 1
m0:
	Mi = m.G0
	Q = Mi - 80
	m.G0 = Q
	aA = Fn571(m, ad)
	a = m.M
	if aA != 0 {
		goto m1
	}
	fn = Fn4125(m)
	a = m.M
	if fn == 0 {
		goto m2
	}
	Mj = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	Mk = *(*int32)(unsafe.Add(a, _consts[14]))
	if Mk == 2 {
		goto m3
	}
	Fn8564(m, Q+79)
	a = m.M
m3:
	Ml = *(*int32)(unsafe.Add(a, _consts[15]))
	if Mj == Ml {
		goto m4
	}
	Fn8565(m, Q+40, fn)
	a = m.M
m5:
	fo = Q + 40
	ahH = *(*int64)(unsafe.Add(a, uint32(fo)+24))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = ahH
	ahI = *(*int64)(unsafe.Add(a, uint32(fo)+16))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = ahI
	ahJ = *(*int64)(unsafe.Add(a, uint32(fo)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = ahJ
	ahK = *(*int64)(unsafe.Add(a, uint32(fo)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = ahK
	Fn8600(m, 19764688, 29, Q, 19763416, 19764720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	an = b + 248
	qQ = 0
	Mm = m.G0
	p = Mm - 96
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = qQ
	qR = Fn597(m, aA, p+8)
	a = m.M
	if qR < qQ {
		goto m6
	}
	if qR != 0 {
		goto m7
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = 2
cM:
	m.G0 = p + 96
	Ms = *(*int32)(unsafe.Add(a, uint32(b)+248))
	switch Ms {
	case 0:
		goto m8
	default:
	case 2:
		goto m9
	}
	ahT = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ahT
	ahU = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ahU
	ahV = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ahV
	ahW = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ahW
	Mt = m.G0
	ae = Mt - 32
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(ae))) = 19765996
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = b + 432
	Hi = 32
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(Hi)%64) | base.I64_extend_i32_u(ae+8)
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(Hi)%64) | base.I64_extend_i32_u(ae)
	Fn8594(m, 16780435, ae+16, 19766032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m4:
	Fn8570(m, fn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m1:
	qO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < qO {
		goto cN
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = qP
	if qP != 0 {
		goto cN
	}
	Fn2144(m, ad)
	a = m.M
cN:
	m.G0 = Q + 80
	goto C
m2:
	Fn8566(m, Q+40)
	a = m.M
	goto m5
cO:
	*(*int32)(unsafe.Add(a, uint32(an))) = 1
	fq = p + 56
	ahL = *(*int64)(unsafe.Add(a, uint32(fq)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = ahL
	ahM = *(*int64)(unsafe.Add(a, uint32(p)+12))
	*(*int64)(unsafe.Add(a, uint32(an)+4)) = ahM
	ahN = *(*int64)(unsafe.Add(a, uint32(fq)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = ahN
	ahO = *(*int64)(unsafe.Add(a, uint32(p)+20))
	*(*int64)(unsafe.Add(a, uint32(an)+12)) = ahO
	ahP = *(*int64)(unsafe.Add(a, uint32(fq)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = ahP
	ahQ = *(*int64)(unsafe.Add(a, uint32(p)+28))
	*(*int64)(unsafe.Add(a, uint32(an)+20)) = ahQ
	ahR = *(*int64)(unsafe.Add(a, uint32(fq)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = ahR
	ahS = *(*int64)(unsafe.Add(a, uint32(p)+36))
	*(*int64)(unsafe.Add(a, uint32(an)+28)) = ahS
	Mr = *(*int32)(unsafe.Add(a, uint32(p)+44))
	*(*int32)(unsafe.Add(a, uint32(an)+36)) = Mr
	goto cM
na:
	Fn8566(m, p+56)
	a = m.M
	goto cO
nb:
	Fn8565(m, p+56, fp)
	a = m.M
	goto cO
m7:
	Mq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = Mq
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	goto cM
m6:
	fp = Fn4125(m)
	a = m.M
	if fp == 0 {
		goto na
	}
	Mn = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	Mo = *(*int32)(unsafe.Add(a, _consts[14]))
	if Mo == 2 {
		goto nc
	}
	Fn8564(m, p+95)
	a = m.M
nc:
	Mp = *(*int32)(unsafe.Add(a, _consts[15]))
	if Mn != Mp {
		goto nb
	}
	Fn8570(m, fp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nd:
	ju = *(*int32)(unsafe.Add(a, uint32(b)+64))
	qZ = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < qZ {
		goto C
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(ju))) = q0
	if q0 != 0 {
		goto C
	}
	Fn2144(m, ju)
	a = m.M
	goto C
m9:
	qX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < qX {
		goto cP
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = qY
	if qY != 0 {
		goto cP
	}
	Fn2144(m, aA)
	a = m.M
cP:
	ahY = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ahY
	Fn9079(m, l0, b+248)
	a = m.M
	goto a
m8:
	Mu = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Mu
	Mv = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Mv != 1 {
		qS = Mh
		goto ne
	}
	Mw = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if Mw == 3 {
		goto cQ
	}
	Mx = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	switch Mx {
	default:
	case 2:
		goto nf
	case 3:
		goto cQ
	}
	My = 0
	Mz = 2
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(Mz)
	fr = Fn12722(m, 112)
	a = m.M
	if fr == My {
		goto ng
	}
	MA = 32
	*(*uint8)(unsafe.Add(a, uint32(fr)+8)) = uint8(MA)
	*(*int64)(unsafe.Add(a, uint32(fr))) = 4294967297
	MB = 0
	MC = 3
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(MC)
	*(*int32)(unsafe.Add(a, _consts[28])) = fr
cQ:
	MD = *(*int32)(unsafe.Add(a, _consts[28]))
	qS = MD
ne:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = qS + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 64
	Fn9078(m, b+432, b+392, b+248)
	a = m.M
	ME = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if ME == -1 {
		goto nd
	}
	MF = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = MF
	ahX = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ahX
	jt = *(*int32)(unsafe.Add(a, uint32(b)+64))
	qT = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < qT {
		goto cR
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = qU
	if qU != 0 {
		goto cR
	}
	Fn2144(m, jt)
	a = m.M
cR:
	qV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < qV {
		goto a
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = qW
	if qW != 0 {
		goto a
	}
	Fn2144(m, aA)
	a = m.M
	goto a
nf:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ng:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jS:
	Ni = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Ni
	aii = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aii
	ry = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < ry {
		goto a
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = rz
	if rz != 0 {
		goto a
	}
	Fn2144(m, 20214160)
	a = m.M
	goto a
bZ:
	MS = *(*int32)(unsafe.Add(a, uint32(af)+12))
	Fn9077(m, b+248, l3, 1, MS)
	a = m.M
	Hj = *(*int64)(unsafe.Add(a, uint32(b)+252))
	rj = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if rj == -1 {
		goto nh
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Hj
	*(*int32)(unsafe.Add(a, uint32(l0))) = rj
	goto a
at:
	jA = jz
	goto b0
jK:
	q5 = 0
	q6 = *(*int32)(unsafe.Add(a, uint32(jw+8)))
	if q6 < 1 {
		jz = q5
		goto at
	}
	jy = jw + 16
	q7 = q6
ni:
	MH = *(*int32)(unsafe.Add(a, uint32(jy)))
	if MH == q3 {
		goto nj
	}
	q8 = q7 + -1
	if q8 == 0 {
		jz = q5
		goto at
	}
	jy = jy + 4
	q7 = q8
	goto ni
nk:
	jz = 0
	goto at
jM:
	q4 = *(*int32)(unsafe.Add(a, uint32(jx+128)))
	if q4 != 0 {
		jx = q4
		goto jL
	}
	goto nk
nj:
	jA = 1
	goto b0
jO:
	*(*int32)(unsafe.Add(a, uint32(jB))) = -1
	goto b1
jP:
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(bj))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bj)
	Fn8591(m, jB, 16780778, bj+8)
	a = m.M
	goto b1
jQ:
	ra = l4 + 212
	goto jR
nh:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Hj
	MT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	MU = m.G0
	R = MU - 80
	m.G0 = R
	rk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < rk {
		goto nl
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = rk + 1
nl:
	aB = Fn571(m, af)
	a = m.M
	if aB != 0 {
		goto nm
	}
	ft = Fn4125(m)
	a = m.M
	if ft == 0 {
		goto nn
	}
	MV = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	MW = *(*int32)(unsafe.Add(a, _consts[14]))
	if MW == 2 {
		goto no
	}
	Fn8564(m, R+79)
	a = m.M
no:
	MX = *(*int32)(unsafe.Add(a, _consts[15]))
	if MV == MX {
		goto np
	}
	Fn8565(m, R+40, ft)
	a = m.M
nq:
	fu = R + 40
	ah0 = *(*int64)(unsafe.Add(a, uint32(fu)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = ah0
	ah1 = *(*int64)(unsafe.Add(a, uint32(fu)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = ah1
	ah2 = *(*int64)(unsafe.Add(a, uint32(fu)+8))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = ah2
	ah3 = *(*int64)(unsafe.Add(a, uint32(fu)))
	*(*int64)(unsafe.Add(a, uint32(R))) = ah3
	Fn8600(m, 19764736, 35, R, 19763416, 19764772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ao = b + 248
	rn = 0
	MY = m.G0
	q = MY - 96
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = rn
	ro = Fn597(m, aB, q+8)
	a = m.M
	if ro < rn {
		goto nr
	}
	if ro != 0 {
		goto ns
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 2
cS:
	m.G0 = q + 96
	M4 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	switch M4 {
	case 0:
		goto nt
	default:
	case 2:
		goto nu
	}
	aic = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aic
	aid = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aid
	aie = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aie
	aif = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aif
	M5 = m.G0
	ag = M5 - 32
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(ag))) = 19766048
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = b + 432
	Hk = 32
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(Hk)%64) | base.I64_extend_i32_u(ag+8)
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(Hk)%64) | base.I64_extend_i32_u(ag)
	Fn8594(m, 16780435, ag+16, 19766088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
np:
	Fn8570(m, ft)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nm:
	rl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < rl {
		goto cT
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = rm
	if rm != 0 {
		goto cT
	}
	Fn2144(m, af)
	a = m.M
cT:
	m.G0 = R + 80
	goto D
nn:
	Fn8566(m, R+40)
	a = m.M
	goto nq
cU:
	*(*int32)(unsafe.Add(a, uint32(ao))) = 1
	fw = q + 56
	ah4 = *(*int64)(unsafe.Add(a, uint32(fw)))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = ah4
	ah5 = *(*int64)(unsafe.Add(a, uint32(q)+12))
	*(*int64)(unsafe.Add(a, uint32(ao)+4)) = ah5
	ah6 = *(*int64)(unsafe.Add(a, uint32(fw)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = ah6
	ah7 = *(*int64)(unsafe.Add(a, uint32(q)+20))
	*(*int64)(unsafe.Add(a, uint32(ao)+12)) = ah7
	ah8 = *(*int64)(unsafe.Add(a, uint32(fw)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = ah8
	ah9 = *(*int64)(unsafe.Add(a, uint32(q)+28))
	*(*int64)(unsafe.Add(a, uint32(ao)+20)) = ah9
	aia = *(*int64)(unsafe.Add(a, uint32(fw)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = aia
	aib = *(*int64)(unsafe.Add(a, uint32(q)+36))
	*(*int64)(unsafe.Add(a, uint32(ao)+28)) = aib
	M3 = *(*int32)(unsafe.Add(a, uint32(q)+44))
	*(*int32)(unsafe.Add(a, uint32(ao)+36)) = M3
	goto cS
nv:
	Fn8566(m, q+56)
	a = m.M
	goto cU
nw:
	Fn8565(m, q+56, fv)
	a = m.M
	goto cU
ns:
	M2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = M2
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	goto cS
nr:
	fv = Fn4125(m)
	a = m.M
	if fv == 0 {
		goto nv
	}
	MZ = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	M0 = *(*int32)(unsafe.Add(a, _consts[14]))
	if M0 == 2 {
		goto nx
	}
	Fn8564(m, q+95)
	a = m.M
nx:
	M1 = *(*int32)(unsafe.Add(a, _consts[15]))
	if MZ != M1 {
		goto nw
	}
	Fn8570(m, fv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ny:
	jD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	rw = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < rw {
		goto D
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = rx
	if rx != 0 {
		goto D
	}
	Fn2144(m, jD)
	a = m.M
	goto D
nu:
	ru = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ru {
		goto cV
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = rv
	if rv != 0 {
		goto cV
	}
	Fn2144(m, aB)
	a = m.M
cV:
	aih = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aih
	Fn9079(m, l0, b+248)
	a = m.M
	goto a
nt:
	M6 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = M6
	M7 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if M7 != 1 {
		rp = MT
		goto nz
	}
	M8 = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if M8 == 3 {
		goto cW
	}
	M9 = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	switch M9 {
	default:
	case 2:
		goto nA
	case 3:
		goto cW
	}
	Na = 0
	Nb = 2
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(Nb)
	fx = Fn12722(m, 112)
	a = m.M
	if fx == Na {
		goto nB
	}
	Nc = 32
	*(*uint8)(unsafe.Add(a, uint32(fx)+8)) = uint8(Nc)
	*(*int64)(unsafe.Add(a, uint32(fx))) = 4294967297
	Nd = 0
	Ne = 3
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(Ne)
	*(*int32)(unsafe.Add(a, _consts[28])) = fx
cW:
	Nf = *(*int32)(unsafe.Add(a, _consts[28]))
	rp = Nf
nz:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = rp + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 64
	Fn9078(m, b+432, b+392, b+248)
	a = m.M
	Ng = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if Ng == -1 {
		goto ny
	}
	Nh = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Nh
	aig = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aig
	jC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	rq = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < rq {
		goto cX
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = rr
	if rr != 0 {
		goto cX
	}
	Fn2144(m, jC)
	a = m.M
cX:
	rs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < rs {
		goto a
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = rt
	if rt != 0 {
		goto a
	}
	Fn2144(m, aB)
	a = m.M
	goto a
nA:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nB:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jH:
	NI = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = NI
	ait = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ait
	r0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < r0 {
		goto a
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = r1
	if r1 != 0 {
		goto a
	}
	Fn2144(m, aC)
	a = m.M
	goto a
jz:
	cs = b + 248
	NC = m.G0
	ct = NC - 48
	m.G0 = ct
	rU = Fn501(m, S)
	a = m.M
	if -1 < rU {
		goto nC
	}
	fz = Fn4125(m)
	a = m.M
	if fz == 0 {
		goto nD
	}
	ND = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	NE = *(*int32)(unsafe.Add(a, _consts[14]))
	if NE == 2 {
		goto nE
	}
	Fn8564(m, ct+47)
	a = m.M
nE:
	NF = *(*int32)(unsafe.Add(a, _consts[15]))
	if ND == NF {
		goto nF
	}
	Fn8565(m, ct+8, fz)
	a = m.M
nG:
	fA = ct + 8
	aip = *(*int64)(unsafe.Add(a, uint32(fA)+24))
	*(*int64)(unsafe.Add(a, uint32(cs)+32)) = aip
	aiq = *(*int64)(unsafe.Add(a, uint32(fA)+16))
	*(*int64)(unsafe.Add(a, uint32(cs)+24)) = aiq
	air = *(*int64)(unsafe.Add(a, uint32(fA)+8))
	*(*int64)(unsafe.Add(a, uint32(cs)+16)) = air
	ais = *(*int64)(unsafe.Add(a, uint32(fA)))
	*(*int64)(unsafe.Add(a, uint32(cs)+8)) = ais
	rV = 1
nH:
	*(*int32)(unsafe.Add(a, uint32(cs))) = rV
	m.G0 = ct + 48
	rW = *(*int32)(unsafe.Add(a, uint32(b)+248))
	rX = 1
	NG = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if rW != rX {
		goto nI
	}
	Fn9013(m, b+248)
	a = m.M
nI:
	Fn9077(m, b+248, l3, rW^rX, NG)
	a = m.M
	Hl = *(*int64)(unsafe.Add(a, uint32(b)+252))
	rY = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if rY == -1 {
		goto nJ
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Hl
	*(*int32)(unsafe.Add(a, uint32(l0))) = rY
	goto a
jA:
	ap = b + 248
	Nl = 20539680
	rB = b + 432
	Nm = 0
	Nn = m.G0
	F = Nn - 64
	m.G0 = F
	rC = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = Nm
	rD = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = rD
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = rC
	aij = *(*int64)(unsafe.Add(a, uint32(rB)))
	*(*int64)(unsafe.Add(a, uint32(F))) = aij
	No = *(*int32)(unsafe.Add(a, uint32(rB)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = No
	rE = 20539684
	Np = *(*int32)(unsafe.Add(a, _consts[18]))
	if Np != 2 {
		goto nK
	}
	rF = 0
	*(*int32)(unsafe.Add(a, uint32(ap))) = rF
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = rE
	Fn4273(m, rD)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[3])) = rC
	Nq = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if Nq == rF {
		goto au
	}
	Fn8563(m)
	a = m.M
au:
	m.G0 = F + 64
	Ns = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Ns != 0 {
		goto i8
	}
	Nt = *(*int32)(unsafe.Add(a, uint32(b)+252))
	rI = Nt
	goto jB
nK:
	Fn9145(m, F+24, Nl, F)
	a = m.M
	aik = *(*int64)(unsafe.Add(a, uint32(F)+24))
	if aik == 1 {
		ail = *(*int64)(unsafe.Add(a, uint32(F)+56))
		*(*int64)(unsafe.Add(a, uint32(ap)+32)) = ail
		aim = *(*int64)(unsafe.Add(a, uint32(F)+48))
		*(*int64)(unsafe.Add(a, uint32(ap)+24)) = aim
		ain = *(*int64)(unsafe.Add(a, uint32(F)+40))
		*(*int64)(unsafe.Add(a, uint32(ap)+16)) = ain
		aio = *(*int64)(unsafe.Add(a, uint32(F)+32))
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = aio
		*(*int32)(unsafe.Add(a, uint32(ap))) = 1
		goto au
	}
	rG = 0
	*(*int32)(unsafe.Add(a, uint32(ap))) = rG
	Nr = *(*int32)(unsafe.Add(a, _consts[30]))
	if Nr != 0 {
		goto nL
	}
	rH = rG
nM:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = rH
	goto au
nL:
	rH = rE
	goto nM
jD:
	*(*int32)(unsafe.Add(a, uint32(jE))) = -1
	goto bX
jE:
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(bk))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bk)
	Fn8591(m, jE, 16780778, bk+8)
	a = m.M
	goto bX
jF:
	rL = l4 + 212
	goto jG
nF:
	Fn8570(m, fz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nC:
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = rU
	rV = 0
	goto nH
nD:
	Fn8566(m, ct+8)
	a = m.M
	goto nG
nJ:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Hl
	NH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	fC = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if fC == 0 {
		goto Z
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(fC)))
	if rZ < 1073741824 {
		goto i9
	}
	goto Z
jw:
	OO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = OO
	aiH = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aiH
	sH = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < sH {
		goto a
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, _consts[17])) = sI
	if sI != 0 {
		goto a
	}
	Fn2144(m, 20190240)
	a = m.M
	goto a
jq:
	NV = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	Fn9080(m, b+248, l3, NV)
	a = m.M
	Hm = *(*int64)(unsafe.Add(a, uint32(b)+252))
	sc = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if sc == -1 {
		goto nN
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Hm
	*(*int32)(unsafe.Add(a, uint32(l0))) = sc
	goto a
js:
	*(*int32)(unsafe.Add(a, uint32(jF))) = -1
	goto bV
jt:
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(bl))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bl)
	Fn8591(m, jF, 16780778, bl+8)
	a = m.M
	goto bV
ju:
	r3 = l4 + 212
	goto jv
nN:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Hm
	NW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	NX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	sd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < sd {
		goto nO
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = sd + 1
nO:
	jG = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jG
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jG
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	NY = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if jG != NY {
		goto cY
	}
	se = b + 248 | 4
	fE = b + 256
	sf = ah
nP:
	NZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if NZ == -1 {
		goto ja
	}
	jH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = jH
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = jH
	N0 = Fn1785(m, sf, b+68, b+432, b+248, jH)
	a = m.M
	if N0 == 0 {
		goto nQ
	}
	N1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N1 + -1
	aq = *(*int32)(unsafe.Add(a, uint32(b)+432))
	sg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < sg {
		goto nR
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = sg + 1
nR:
	jI = *(*int32)(unsafe.Add(a, uint32(b)+248))
	sh = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < sh {
		goto nS
	}
	*(*int32)(unsafe.Add(a, uint32(jI))) = sh + 1
nS:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = jI
	N2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	N3 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Fn8921(m, b+248, N2, N3, b+196, l4)
	a = m.M
	N4 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if N4 == 0 {
		goto nT
	}
	aiu = *(*int64)(unsafe.Add(a, uint32(fE)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aiu
	aiv = *(*int64)(unsafe.Add(a, uint32(fE)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aiv
	aiw = *(*int64)(unsafe.Add(a, uint32(fE)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aiw
	aix = *(*int64)(unsafe.Add(a, uint32(fE)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aix
	Fn8999(m, b+392, b+432)
	a = m.M
	aiy = *(*int64)(unsafe.Add(a, uint32(b)+392))
	N5 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N5
	*(*int64)(unsafe.Add(a, uint32(l0))) = aiy
nU:
	jN = *(*int32)(unsafe.Add(a, uint32(b)+184))
	sw = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < sw {
		goto cZ
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = sx
	if sx != 0 {
		goto cZ
	}
	Fn2144(m, jN)
	a = m.M
cZ:
	sy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < sy {
		goto c0
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = sz
	if sz != 0 {
		goto c0
	}
	Fn2144(m, aq)
	a = m.M
c0:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	sA = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < sA {
		goto a
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(jO))) = sB
	if sB != 0 {
		goto a
	}
	Fn2144(m, jO)
	a = m.M
	goto a
cY:
	OM = m.G0
	aE = OM - 32
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = 19590536
	ON = 1
	*(*uint16)(unsafe.Add(a, uint32(aE)+28)) = uint16(ON)
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = aE + 12
	Fn11145(m, aE+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nV:
	goto cY
c1:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+184))
	sC = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < sC {
		goto c2
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(jP))) = sD
	if sD != 0 {
		goto c2
	}
	Fn2144(m, jP)
	a = m.M
c2:
	sE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < sE {
		goto c3
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = sF
	if sF != 0 {
		goto c3
	}
	Fn2144(m, aq)
	a = m.M
c3:
	OK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	sG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	OL = *(*int32)(unsafe.Add(a, uint32(sG)+8))
	if OK == OL {
		sf = sG
		goto nP
	}
	goto nV
nW:
	OI = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if !(OI < 1) {
		OJ = *(*int32)(unsafe.Add(a, uint32(b)+204))
		Fn12726(m, OJ)
		a = m.M
	}
	Fn8743(m, b+392)
	a = m.M
	goto c1
nT:
	N6 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if N6 != 1 {
		goto c1
	}
	N7 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	aiA = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	N8 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = N8
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = N7
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aiA
	sk = b + 248
	d3 = b + 196
	N9 = m.G0
	fF = N9 - 16
	m.G0 = fF
	Oa = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Oa != 0 {
		goto nX
	}
	Fn9148(m, sk, NW+8, d3, l4)
	a = m.M
nY:
	m.G0 = fF + 16
	Oe = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Oe != 1 {
		goto nZ
	}
	aiB = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aiB
	aiC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aiC
	aiD = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aiD
	aiE = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aiE
	Fn8999(m, b+232, b+432)
	a = m.M
	sr = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = sr
	Hn = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Hn
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = sr
	*(*int64)(unsafe.Add(a, uint32(l0))) = Hn
c4:
	Fn8743(m, b+392)
	a = m.M
	goto nU
nQ:
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	si = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < si {
		goto c5
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(jJ))) = sj
	if sj != 0 {
		goto c5
	}
	Fn2144(m, jJ)
	a = m.M
c5:
	aiz = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aiz
	Fn9081(m, l0, b+248)
	a = m.M
	goto a
nX:
	sl = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Ob = *(*int32)(unsafe.Add(a, uint32(d3)))
	cv = *(*int32)(unsafe.Add(a, uint32(Ob)+4))
	sm = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < sm {
		goto n0
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = sm + 1
n0:
	*(*int32)(unsafe.Add(a, uint32(fF)+12)) = cv
	Oc = Fn8694(m, sl, d3, fF+12)
	a = m.M
	sn = Oc & 255
	if sn != 39 {
		so = sn
		goto n1
	}
	Od = Fn8695(m, sl, d3)
	a = m.M
	so = Od & 255
n1:
	sp = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < sp {
		goto c6
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = sq
	if sq != 0 {
		goto c6
	}
	Fn2144(m, cv)
	a = m.M
c6:
	Fn9149(m, sk, so, d3, l4)
	a = m.M
	goto nY
nZ:
	aiF = *(*int64)(unsafe.Add(a, uint32(se)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aiF
	Of = *(*int32)(unsafe.Add(a, uint32(se)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = Of
	Og = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Og != 1 {
		ss = NX
		goto n2
	}
	Oh = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if Oh == 3 {
		goto c7
	}
	Oi = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	switch Oi {
	default:
	case 2:
		goto n3
	case 3:
		goto c7
	}
	Oj = 0
	Ok = 2
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(Ok)
	fG = Fn12722(m, 112)
	a = m.M
	if fG == Oj {
		goto n4
	}
	Ol = 32
	*(*uint8)(unsafe.Add(a, uint32(fG)+8)) = uint8(Ol)
	*(*int64)(unsafe.Add(a, uint32(fG))) = 4294967297
	Om = 0
	On = 3
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(On)
	*(*int32)(unsafe.Add(a, _consts[28])) = fG
c7:
	Oo = *(*int32)(unsafe.Add(a, _consts[28]))
	ss = Oo
n2:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ss + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 184
	fH = b + 432
	jK = b + 48
	st = b + 200
	bm = b + 248
	Op = *(*int32)(unsafe.Add(a, uint32(st)+4))
	Oq = *(*int32)(unsafe.Add(a, uint32(st)+8))
	Fn9597(m, fH, jK, Op, Oq)
	a = m.M
	Or = *(*int32)(unsafe.Add(a, uint32(fH)))
	if Or != -1 {
		goto c8
	}
	Os = int32(*(*uint8)(unsafe.Add(a, uint32(jK))))
	if Os == 1 {
		goto n5
	}
	aD = *(*int32)(unsafe.Add(a, uint32(jK)+4))
	Ot = *(*int32)(unsafe.Add(a, uint32(aD)))
	jL = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if 1 < uint32(Ot-jL) {
		jM = jL
		goto n6
	}
	su = 1
	Fn8631(m, aD, jL, 2, su, su)
	a = m.M
	Ou = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	jM = Ou
n6:
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = jM + 2
	Ov = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	Ow = 8250
	*(*uint16)(unsafe.Add(a, uint32(Ov+jM))) = uint16(Ow)
	Ox = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if Ox != 0 {
		goto n7
	}
	sv = -1
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = sv
	Oy = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	Oz = *(*int32)(unsafe.Add(a, uint32(bm)))
	OA = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	Fn8997(m, fH, Oy, Oz, aD, OA)
	a = m.M
	OB = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = OB + 1
	OC = *(*int32)(unsafe.Add(a, uint32(fH)))
	if OC != sv {
		goto c8
	}
	OD = 1
	*(*uint8)(unsafe.Add(a, uint32(aD)+24)) = uint8(OD)
c8:
	OE = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if OE == -1 {
		goto nW
	}
	OF = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = OF
	aiG = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aiG
	OG = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if OG < 1 {
		goto c4
	}
	OH = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn12726(m, OH)
	a = m.M
	goto c4
n3:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n4:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n7:
	Fn9144(m, 19580588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n5:
	Fn8672(m, 19779544, 40, 19580748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	cx = b + 248
	O1 = m.G0
	cy = O1 - 48
	m.G0 = cy
	sW = Fn584(m, fI)
	a = m.M
	if sW == 0 {
		goto n8
	}
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = sW
	sX = 0
n9:
	*(*int32)(unsafe.Add(a, uint32(cx))) = sX
	m.G0 = cy + 48
	O5 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if O5 != 0 {
		goto gx
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+252))
	O6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Fn9080(m, b+248, l3, O6)
	a = m.M
	Ho = *(*int64)(unsafe.Add(a, uint32(b)+252))
	sY = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if sY == -1 {
		goto oa
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Ho
	*(*int32)(unsafe.Add(a, uint32(l0))) = sY
	sZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < sZ {
		goto a
	}
	s0 = sZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = s0
	if s0 != 0 {
		goto a
	}
	Fn2144(m, k)
	a = m.M
	goto a
av:
	jV = jU
	goto bT
ji:
	sL = 0
	sM = *(*int32)(unsafe.Add(a, uint32(jR+8)))
	if sM < 1 {
		jU = sL
		goto av
	}
	jT = jR + 16
	sN = sM
ob:
	OP = *(*int32)(unsafe.Add(a, uint32(jT)))
	if OP == sJ {
		goto oc
	}
	sO = sN + -1
	if sO == 0 {
		jU = sL
		goto av
	}
	jT = jT + 4
	sN = sO
	goto ob
od:
	jU = 0
	goto av
jk:
	sK = *(*int32)(unsafe.Add(a, uint32(jS+128)))
	if sK != 0 {
		jS = sK
		goto jj
	}
	goto od
oc:
	jV = 1
	goto bT
jl:
	*(*int32)(unsafe.Add(a, uint32(jW))) = -1
	goto bU
jm:
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(bn))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bn)
	Fn8591(m, jW, 16780778, bn+8)
	a = m.M
	goto bU
jn:
	sP = l4 + 212
	goto jo
jp:
	OX = m.G0
	fJ = OX - 16
	m.G0 = fJ
	sQ = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	OY = *(*int32)(unsafe.Add(a, uint32(l2)))
	cw = *(*int32)(unsafe.Add(a, uint32(OY)+4))
	sR = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < sR {
		goto oe
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = sR + 1
oe:
	*(*int32)(unsafe.Add(a, uint32(fJ)+12)) = cw
	OZ = Fn8694(m, sQ, l2, fJ+12)
	a = m.M
	sS = OZ & 255
	if sS != 39 {
		sT = sS
		goto of
	}
	O0 = Fn8695(m, sQ, l2)
	a = m.M
	sT = O0 & 255
of:
	sU = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < sU {
		goto c9
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = sV
	if sV != 0 {
		goto c9
	}
	Fn2144(m, cw)
	a = m.M
c9:
	Fn9074(m, l0, sT, l2, l3, l4)
	a = m.M
	m.G0 = fJ + 16
	goto a
n8:
	fK = Fn4125(m)
	a = m.M
	if fK == 0 {
		goto og
	}
	O2 = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	O3 = *(*int32)(unsafe.Add(a, _consts[14]))
	if O3 == 2 {
		goto oh
	}
	Fn8564(m, cy+47)
	a = m.M
oh:
	O4 = *(*int32)(unsafe.Add(a, _consts[15]))
	if O2 == O4 {
		goto oi
	}
	Fn8565(m, cy+8, fK)
	a = m.M
oj:
	fL = cy + 8
	aiJ = *(*int64)(unsafe.Add(a, uint32(fL)+24))
	*(*int64)(unsafe.Add(a, uint32(cx)+32)) = aiJ
	aiK = *(*int64)(unsafe.Add(a, uint32(fL)+16))
	*(*int64)(unsafe.Add(a, uint32(cx)+24)) = aiK
	aiL = *(*int64)(unsafe.Add(a, uint32(fL)+8))
	*(*int64)(unsafe.Add(a, uint32(cx)+16)) = aiL
	aiM = *(*int64)(unsafe.Add(a, uint32(fL)))
	*(*int64)(unsafe.Add(a, uint32(cx)+8)) = aiM
	sX = 1
	goto n9
oi:
	Fn8570(m, fK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
og:
	Fn8566(m, cy+8)
	a = m.M
	goto oj
oa:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Ho
	O7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jX {
		s2 = jX
		goto ok
	}
	s1 = jX + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = s1
	s2 = s1
ok:
	jY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if jY == 0 {
		m5 = s2
		goto bh
	}
	s3 = b + 248 | 4
	aF = b + 256
	s4 = 0
	jZ = s4
	s5 = s4
ol:
	O9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	w = *(*int32)(unsafe.Add(a, uint32(O9+jZ)))
	s6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < s6 {
		goto om
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = s6 + 1
om:
	T = b + 248
	Pa = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Pb = int32(*(*uint8)(unsafe.Add(a, uint32(Pa)+87)))
	if Pb&4 != 0 {
		goto on
	}
	s7 = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < s7 {
		goto oo
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = s7 + 1
oo:
	s8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < s8 {
		goto op
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = s8 + 1
op:
	fM = Fn12722(m, 8)
	a = m.M
	if fM == 0 {
		goto oq
	}
	*(*int32)(unsafe.Add(a, uint32(fM)+4)) = 20216096
	*(*int32)(unsafe.Add(a, uint32(fM))) = w
	s9 = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+36)) = uint8(s9)
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = fM
	ta = 1
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = ta
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+8)) = uint8(s9)
	*(*int32)(unsafe.Add(a, uint32(T))) = ta
da:
	Pc = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Pc != 1 {
		goto or
	}
	aiN = *(*int64)(unsafe.Add(a, uint32(aF)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aiN
	aiO = *(*int64)(unsafe.Add(a, uint32(aF)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aiO
	aiP = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aiP
	aiQ = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aiQ
	Fn8999(m, b+392, b+432)
	a = m.M
	aiR = *(*int64)(unsafe.Add(a, uint32(b)+392))
	Pd = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Pd
	*(*int64)(unsafe.Add(a, uint32(l0))) = aiR
	goto u
os:
	Fn8965(m, b+256, tb, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T))) = 1
	goto da
oq:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
on:
	tb = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if tb != 2 {
		goto os
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	tc = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < tc {
		goto ot
	}
	*(*int32)(unsafe.Add(a, uint32(j0))) = tc + 1
ot:
	j1 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	td = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < td {
		goto ou
	}
	*(*int32)(unsafe.Add(a, uint32(j1))) = td + 1
ou:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = j1
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = j0
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	goto da
or:
	Pe = *(*int32)(unsafe.Add(a, uint32(b)+256))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Pe
	Pf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Pg = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Fn8921(m, b+248, Pf, Pg, b+184, l4)
	a = m.M
	Ph = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Ph != 1 {
		goto ov
	}
	aiS = *(*int64)(unsafe.Add(a, uint32(aF)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aiS
	aiT = *(*int64)(unsafe.Add(a, uint32(aF)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aiT
	aiU = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aiU
	aiV = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aiV
	Fn8999(m, b+392, b+432)
	a = m.M
	aiW = *(*int64)(unsafe.Add(a, uint32(b)+392))
	Pi = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Pi
	*(*int64)(unsafe.Add(a, uint32(l0))) = aiW
ow:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	tq = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < tq {
		goto db
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(j5))) = tr
	if tr != 0 {
		goto db
	}
	Fn2144(m, j5)
	a = m.M
db:
	ts = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ts {
		goto u
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = tt
	if tt != 0 {
		goto u
	}
	Fn2144(m, bo)
	a = m.M
	goto u
dc:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	tu = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < tu {
		goto dd
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(j6))) = tv
	if tv != 0 {
		goto dd
	}
	Fn2144(m, j6)
	a = m.M
dd:
	tw = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < tw {
		goto de
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = tx
	if tx != 0 {
		goto de
	}
	Fn2144(m, bo)
	a = m.M
de:
	ty = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ty {
		goto df
	}
	tz = ty + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = tz
	if tz != 0 {
		goto df
	}
	Fn2144(m, w)
	a = m.M
df:
	tA = s5 + 1
	tB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(jY) < uint32(tB) {
		goto ox
	}
	tC = tB
oy:
	if uint32(tC) <= uint32(tA) {
		goto gz
	}
	jZ = jZ + 4
	s5 = tA
	goto ol
oz:
	PV = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if !(PV < 1) {
		PW = *(*int32)(unsafe.Add(a, uint32(b)+220))
		Fn12726(m, PW)
		a = m.M
	}
	Fn8743(m, b+392)
	a = m.M
	goto dc
ov:
	Pj = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if Pj != 1 {
		goto dc
	}
	Pk = *(*int32)(unsafe.Add(a, uint32(b)+256))
	aiX = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	Pl = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = Pl
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = Pk
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aiX
	te = b + 248
	d5 = b + 184
	Pm = m.G0
	fN = Pm - 16
	m.G0 = fN
	Pn = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Pn != 0 {
		goto oA
	}
	Fn9148(m, te, O7+8, d5, l4)
	a = m.M
oB:
	m.G0 = fN + 16
	Pr = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Pr != 1 {
		goto oC
	}
	aiY = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aiY
	aiZ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aiZ
	ai0 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ai0
	ai1 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ai1
	Fn8999(m, b+64, b+432)
	a = m.M
	tl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = tl
	Hp = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Hp
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = tl
	*(*int64)(unsafe.Add(a, uint32(l0))) = Hp
dg:
	Fn8743(m, b+392)
	a = m.M
	goto ow
oA:
	tf = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Po = *(*int32)(unsafe.Add(a, uint32(d5)))
	cz = *(*int32)(unsafe.Add(a, uint32(Po)+4))
	tg = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < tg {
		goto oD
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = tg + 1
oD:
	*(*int32)(unsafe.Add(a, uint32(fN)+12)) = cz
	Pp = Fn8694(m, tf, d5, fN+12)
	a = m.M
	th = Pp & 255
	if th != 39 {
		ti = th
		goto oE
	}
	Pq = Fn8695(m, tf, d5)
	a = m.M
	ti = Pq & 255
oE:
	tj = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < tj {
		goto dh
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = tk
	if tk != 0 {
		goto dh
	}
	Fn2144(m, cz)
	a = m.M
dh:
	Fn9149(m, te, ti, d5, l4)
	a = m.M
	goto oB
oC:
	ai2 = *(*int64)(unsafe.Add(a, uint32(s3)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai2
	Ps = *(*int32)(unsafe.Add(a, uint32(s3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Ps
	Pt = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Pt != 1 {
		tm = O8
		goto oF
	}
	Pu = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if Pu == 3 {
		goto di
	}
	Pv = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	switch Pv {
	default:
	case 2:
		goto oG
	case 3:
		goto di
	}
	Pw = 0
	Px = 2
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(Px)
	fO = Fn12722(m, 112)
	a = m.M
	if fO == Pw {
		goto oH
	}
	Py = 32
	*(*uint8)(unsafe.Add(a, uint32(fO)+8)) = uint8(Py)
	*(*int64)(unsafe.Add(a, uint32(fO))) = 4294967297
	Pz = 0
	PA = 3
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(PA)
	*(*int32)(unsafe.Add(a, _consts[28])) = fO
di:
	PB = *(*int32)(unsafe.Add(a, _consts[28]))
	tm = PB
oF:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = tm + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 48
	fP = b + 432
	j2 = b + 200
	tn = b + 216
	bp = b + 248
	PC = *(*int32)(unsafe.Add(a, uint32(tn)+4))
	PD = *(*int32)(unsafe.Add(a, uint32(tn)+8))
	Fn9597(m, fP, j2, PC, PD)
	a = m.M
	PE = *(*int32)(unsafe.Add(a, uint32(fP)))
	if PE != -1 {
		goto dj
	}
	PF = int32(*(*uint8)(unsafe.Add(a, uint32(j2))))
	if PF == 1 {
		goto oI
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j2)+4))
	PG = *(*int32)(unsafe.Add(a, uint32(aG)))
	j3 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if 1 < uint32(PG-j3) {
		j4 = j3
		goto oJ
	}
	to = 1
	Fn8631(m, aG, j3, 2, to, to)
	a = m.M
	PH = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	j4 = PH
oJ:
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = j4 + 2
	PI = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	PJ = 8250
	*(*uint16)(unsafe.Add(a, uint32(PI+j4))) = uint16(PJ)
	PK = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if PK != 0 {
		goto oK
	}
	tp = -1
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = tp
	PL = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	PM = *(*int32)(unsafe.Add(a, uint32(bp)))
	PN = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	Fn8997(m, fP, PL, PM, aG, PN)
	a = m.M
	PO = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = PO + 1
	PP = *(*int32)(unsafe.Add(a, uint32(fP)))
	if PP != tp {
		goto dj
	}
	PQ = 1
	*(*uint8)(unsafe.Add(a, uint32(aG)+24)) = uint8(PQ)
dj:
	PR = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if PR == -1 {
		goto oz
	}
	PS = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = PS
	ai3 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai3
	PT = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if PT < 1 {
		goto dg
	}
	PU = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn12726(m, PU)
	a = m.M
	goto dg
oG:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
oH:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
oK:
	Fn9144(m, 19580588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
oI:
	Fn8672(m, 19779544, 40, 19580748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ox:
	tC = jY
	goto oy
jh:
	B = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if B == 0 {
		goto oL
	}
	cA = b + 248
	PZ = m.G0
	cB = PZ - 48
	m.G0 = cB
	tD = Fn584(m, B)
	a = m.M
	if tD == 0 {
		goto oM
	}
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = tD
	tE = 0
oN:
	*(*int32)(unsafe.Add(a, uint32(cA))) = tE
	m.G0 = cB + 48
	P3 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if P3 == 0 {
		goto oO
	}
	ajd = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ajd
	aje = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aje
	ajf = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ajf
	ajg = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ajg
	Fn8999(m, b+392, b+432)
	a = m.M
	ajh = *(*int64)(unsafe.Add(a, uint32(b)+392))
	P4 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P4
	*(*int64)(unsafe.Add(a, uint32(l0))) = ajh
	tF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < tF {
		goto a
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = tG
	if tG != 0 {
		goto a
	}
	Fn2144(m, B)
	a = m.M
	goto a
oO:
	l = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Qg = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Fn9080(m, b+248, l3, Qg)
	a = m.M
	Hq = *(*int64)(unsafe.Add(a, uint32(b)+252))
	tP = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if tP == -1 {
		goto oP
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Hq
	*(*int32)(unsafe.Add(a, uint32(l0))) = tP
	tQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < tQ {
		goto dk
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = tR
	if tR != 0 {
		goto dk
	}
	Fn2144(m, l)
	a = m.M
dk:
	tS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < tS {
		goto a
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = tT
	if tT != 0 {
		goto a
	}
	Fn2144(m, B)
	a = m.M
	goto a
oL:
	j7 = b + 248
	P5 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	P6 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	tH = *(*int32)(unsafe.Add(a, uint32(l2)))
	P7 = m.G0
	bq = P7 - 16
	m.G0 = bq
	if tH == 20198636 {
		goto oQ
	}
	P8 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if P8&255 != 0 {
		goto oR
	}
	P9 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if P9 != 0 {
		goto oS
	}
	tI = 0
oT:
	Fn8970(m, l4+144, tI, P5, P6, tH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j7))) = -1
dl:
	m.G0 = bq + 16
	Qa = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Qa == -1 {
		goto oU
	}
	Qb = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Qb
	aji = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aji
	goto a
oM:
	fQ = Fn4125(m)
	a = m.M
	if fQ == 0 {
		goto oV
	}
	P0 = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	P1 = *(*int32)(unsafe.Add(a, _consts[14]))
	if P1 == 2 {
		goto oW
	}
	Fn8564(m, cB+47)
	a = m.M
oW:
	P2 = *(*int32)(unsafe.Add(a, _consts[15]))
	if P0 == P2 {
		goto oX
	}
	Fn8565(m, cB+8, fQ)
	a = m.M
oY:
	fR = cB + 8
	ai9 = *(*int64)(unsafe.Add(a, uint32(fR)+24))
	*(*int64)(unsafe.Add(a, uint32(cA)+32)) = ai9
	aja = *(*int64)(unsafe.Add(a, uint32(fR)+16))
	*(*int64)(unsafe.Add(a, uint32(cA)+24)) = aja
	ajb = *(*int64)(unsafe.Add(a, uint32(fR)+8))
	*(*int64)(unsafe.Add(a, uint32(cA)+16)) = ajb
	ajc = *(*int64)(unsafe.Add(a, uint32(fR)))
	*(*int64)(unsafe.Add(a, uint32(cA)+8)) = ajc
	tE = 1
	goto oN
oX:
	Fn8570(m, fQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
oV:
	Fn8566(m, cB+8)
	a = m.M
	goto oY
oQ:
	*(*int32)(unsafe.Add(a, uint32(j7))) = -1
	goto dl
oR:
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(bq))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bq)
	Fn8591(m, j7, 16780778, bq+8)
	a = m.M
	goto dl
oS:
	tI = l4 + 212
	goto oT
oU:
	Qc = m.G0
	fS = Qc - 16
	m.G0 = fS
	tJ = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Qd = *(*int32)(unsafe.Add(a, uint32(l2)))
	cC = *(*int32)(unsafe.Add(a, uint32(Qd)+4))
	tK = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < tK {
		goto oZ
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = tK + 1
oZ:
	*(*int32)(unsafe.Add(a, uint32(fS)+12)) = cC
	Qe = Fn8694(m, tJ, l2, fS+12)
	a = m.M
	tL = Qe & 255
	if tL != 39 {
		tM = tL
		goto o0
	}
	Qf = Fn8695(m, tJ, l2)
	a = m.M
	tM = Qf & 255
o0:
	tN = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < tN {
		goto dm
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = tO
	if tO != 0 {
		goto dm
	}
	Fn2144(m, cC)
	a = m.M
dm:
	Fn9074(m, l0, tM, l2, l3, l4)
	a = m.M
	m.G0 = fS + 16
	goto a
oP:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Hq
	Qh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Qi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < j8 {
		tV = j8
		goto o1
	}
	tU = j8 + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = tU
	tV = tU
o1:
	j9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if j9 == 0 {
		m2 = tV
		goto bk
	}
	tW = b + 248 | 4
	aH = b + 256
	tX = 0
	ka = tX
	tY = tX
o2:
	Qj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	x = *(*int32)(unsafe.Add(a, uint32(Qj+ka)))
	tZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < tZ {
		goto o3
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = tZ + 1
o3:
	U = b + 248
	Qk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Ql = int32(*(*uint8)(unsafe.Add(a, uint32(Qk)+87)))
	if Ql&4 != 0 {
		goto o4
	}
	t0 = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < t0 {
		goto o5
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = t0 + 1
o5:
	t1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < t1 {
		goto o6
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = t1 + 1
o6:
	fT = Fn12722(m, 8)
	a = m.M
	if fT == 0 {
		goto o7
	}
	*(*int32)(unsafe.Add(a, uint32(fT)+4)) = 20216096
	*(*int32)(unsafe.Add(a, uint32(fT))) = x
	t2 = 0
	*(*uint8)(unsafe.Add(a, uint32(U)+36)) = uint8(t2)
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = fT
	t3 = 1
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = t3
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(U)+8)) = uint8(t2)
	*(*int32)(unsafe.Add(a, uint32(U))) = t3
dn:
	Qm = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Qm != 1 {
		goto o8
	}
	ajj = *(*int64)(unsafe.Add(a, uint32(aH)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ajj
	ajk = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ajk
	ajl = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ajl
	ajm = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ajm
	Fn8999(m, b+392, b+432)
	a = m.M
	ajn = *(*int64)(unsafe.Add(a, uint32(b)+392))
	Qn = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Qn
	*(*int64)(unsafe.Add(a, uint32(l0))) = ajn
	goto v
o9:
	Fn8965(m, b+256, t4, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U))) = 1
	goto dn
o7:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o4:
	t4 = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if t4 != 2 {
		goto o9
	}
	kb = *(*int32)(unsafe.Add(a, uint32(x)+16))
	t5 = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < t5 {
		goto pa
	}
	*(*int32)(unsafe.Add(a, uint32(kb))) = t5 + 1
pa:
	kc = *(*int32)(unsafe.Add(a, uint32(x)+20))
	t6 = *(*int32)(unsafe.Add(a, uint32(kc)))
	if 1073741823 < t6 {
		goto pb
	}
	*(*int32)(unsafe.Add(a, uint32(kc))) = t6 + 1
pb:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = kc
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = kb
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	goto dn
o8:
	Qo = *(*int32)(unsafe.Add(a, uint32(b)+256))
	br = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Qo
	Qp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Qq = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Fn8921(m, b+248, Qp, Qq, b+184, l4)
	a = m.M
	Qr = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Qr != 1 {
		goto pc
	}
	ajo = *(*int64)(unsafe.Add(a, uint32(aH)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ajo
	ajp = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ajp
	ajq = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ajq
	ajr = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ajr
	Fn8999(m, b+392, b+432)
	a = m.M
	ajs = *(*int64)(unsafe.Add(a, uint32(b)+392))
	Qs = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Qs
	*(*int64)(unsafe.Add(a, uint32(l0))) = ajs
pd:
	kg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	uj = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < uj {
		goto do
	}
	uk = uj + -1
	*(*int32)(unsafe.Add(a, uint32(kg))) = uk
	if uk != 0 {
		goto do
	}
	Fn2144(m, kg)
	a = m.M
do:
	ul = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ul {
		goto v
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = um
	if um != 0 {
		goto v
	}
	Fn2144(m, br)
	a = m.M
	goto v
dp:
	kh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	un = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < un {
		goto dq
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(kh))) = uo
	if uo != 0 {
		goto dq
	}
	Fn2144(m, kh)
	a = m.M
dq:
	up = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < up {
		goto dr
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = uq
	if uq != 0 {
		goto dr
	}
	Fn2144(m, br)
	a = m.M
dr:
	ur = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ur {
		goto ds
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = us
	if us != 0 {
		goto ds
	}
	Fn2144(m, x)
	a = m.M
ds:
	ut = tY + 1
	uu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(j9) < uint32(uu) {
		goto pe
	}
	uv = uu
pf:
	if uint32(uv) <= uint32(ut) {
		goto gB
	}
	ka = ka + 4
	tY = ut
	goto o2
pg:
	Q5 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if !(Q5 < 1) {
		Q6 = *(*int32)(unsafe.Add(a, uint32(b)+220))
		Fn12726(m, Q6)
		a = m.M
	}
	Fn8743(m, b+392)
	a = m.M
	goto dp
pc:
	Qt = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if Qt != 1 {
		goto dp
	}
	Qu = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ajt = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	Qv = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = Qv
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = Qu
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ajt
	t7 = b + 248
	d6 = b + 184
	Qw = m.G0
	fU = Qw - 16
	m.G0 = fU
	Qx = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Qx != 0 {
		goto ph
	}
	Fn9148(m, t7, Qh+8, d6, l4)
	a = m.M
pi:
	m.G0 = fU + 16
	QB = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if QB != 1 {
		goto pj
	}
	aju = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aju
	ajv = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ajv
	ajw = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ajw
	ajx = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ajx
	Fn8999(m, b+64, b+432)
	a = m.M
	ue = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ue
	Hr = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Hr
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ue
	*(*int64)(unsafe.Add(a, uint32(l0))) = Hr
dt:
	Fn8743(m, b+392)
	a = m.M
	goto pd
ph:
	t8 = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Qy = *(*int32)(unsafe.Add(a, uint32(d6)))
	cD = *(*int32)(unsafe.Add(a, uint32(Qy)+4))
	t9 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < t9 {
		goto pk
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = t9 + 1
pk:
	*(*int32)(unsafe.Add(a, uint32(fU)+12)) = cD
	Qz = Fn8694(m, t8, d6, fU+12)
	a = m.M
	ua = Qz & 255
	if ua != 39 {
		ub = ua
		goto pl
	}
	QA = Fn8695(m, t8, d6)
	a = m.M
	ub = QA & 255
pl:
	uc = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < uc {
		goto du
	}
	ud = uc + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = ud
	if ud != 0 {
		goto du
	}
	Fn2144(m, cD)
	a = m.M
du:
	Fn9149(m, t7, ub, d6, l4)
	a = m.M
	goto pi
pj:
	ajy = *(*int64)(unsafe.Add(a, uint32(tW)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ajy
	QC = *(*int32)(unsafe.Add(a, uint32(tW)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = QC
	QD = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if QD != 1 {
		uf = Qi
		goto pm
	}
	QE = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if QE == 3 {
		goto dv
	}
	QF = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	switch QF {
	default:
	case 2:
		goto pn
	case 3:
		goto dv
	}
	QG = 0
	QH = 2
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(QH)
	fV = Fn12722(m, 112)
	a = m.M
	if fV == QG {
		goto po
	}
	QI = 32
	*(*uint8)(unsafe.Add(a, uint32(fV)+8)) = uint8(QI)
	*(*int64)(unsafe.Add(a, uint32(fV))) = 4294967297
	QJ = 0
	QK = 3
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(QK)
	*(*int32)(unsafe.Add(a, _consts[28])) = fV
dv:
	QL = *(*int32)(unsafe.Add(a, _consts[28]))
	uf = QL
pm:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = uf + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 48
	fW = b + 432
	kd = b + 200
	ug = b + 216
	bs = b + 248
	QM = *(*int32)(unsafe.Add(a, uint32(ug)+4))
	QN = *(*int32)(unsafe.Add(a, uint32(ug)+8))
	Fn9597(m, fW, kd, QM, QN)
	a = m.M
	QO = *(*int32)(unsafe.Add(a, uint32(fW)))
	if QO != -1 {
		goto dw
	}
	QP = int32(*(*uint8)(unsafe.Add(a, uint32(kd))))
	if QP == 1 {
		goto pp
	}
	aI = *(*int32)(unsafe.Add(a, uint32(kd)+4))
	QQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	ke = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if 1 < uint32(QQ-ke) {
		kf = ke
		goto pq
	}
	uh = 1
	Fn8631(m, aI, ke, 2, uh, uh)
	a = m.M
	QR = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	kf = QR
pq:
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = kf + 2
	QS = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	QT = 8250
	*(*uint16)(unsafe.Add(a, uint32(QS+kf))) = uint16(QT)
	QU = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if QU != 0 {
		goto pr
	}
	ui = -1
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = ui
	QV = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	QW = *(*int32)(unsafe.Add(a, uint32(bs)))
	QX = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	Fn8997(m, fW, QV, QW, aI, QX)
	a = m.M
	QY = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = QY + 1
	QZ = *(*int32)(unsafe.Add(a, uint32(fW)))
	if QZ != ui {
		goto dw
	}
	Q0 = 1
	*(*uint8)(unsafe.Add(a, uint32(aI)+24)) = uint8(Q0)
dw:
	Q1 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if Q1 == -1 {
		goto pg
	}
	Q2 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q2
	ajz = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ajz
	Q3 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if Q3 < 1 {
		goto dt
	}
	Q4 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn12726(m, Q4)
	a = m.M
	goto dt
pn:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
po:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pr:
	Fn9144(m, 19580588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pp:
	Fn8672(m, 19779544, 40, 19580748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pe:
	uv = j9
	goto pf
jg:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if fX == 0 {
		goto ps
	}
	Q9 = *(*int32)(unsafe.Add(a, uint32(fX)))
	Ra = *(*int32)(unsafe.Add(a, uint32(Q9)+8))
	Fn9080(m, b+248, l3, Ra)
	a = m.M
	Hs = *(*int64)(unsafe.Add(a, uint32(b)+252))
	uw = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if uw != -1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Hs
		*(*int32)(unsafe.Add(a, uint32(l0))) = uw
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Hs
	Rm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Rn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kj = *(*int32)(unsafe.Add(a, uint32(fX)))
	uF = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741823 < uF {
		d7 = kj
		goto pt
	}
	*(*int32)(unsafe.Add(a, uint32(kj))) = uF + 1
	Ro = *(*int32)(unsafe.Add(a, uint32(fX)))
	d7 = Ro
pt:
	kk = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kk
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d7
	Rp = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	if kk != Rp {
		goto dx
	}
	uG = b + 248 | 4
	fZ = b + 256
	uH = d7
pu:
	Rq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Rq == -1 {
		goto jb
	}
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = kl
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = kl
	Rr = Fn1785(m, uH, b+68, b+432, b+248, kl)
	a = m.M
	if Rr == 0 {
		goto pv
	}
	Rs = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Rs + -1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+432))
	uI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < uI {
		goto pw
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = uI + 1
pw:
	km = *(*int32)(unsafe.Add(a, uint32(b)+248))
	uJ = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < uJ {
		goto px
	}
	*(*int32)(unsafe.Add(a, uint32(km))) = uJ + 1
px:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = km
	Rt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Ru = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Fn8921(m, b+248, Rt, Ru, b+196, l4)
	a = m.M
	Rv = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Rv == 0 {
		goto py
	}
	ajG = *(*int64)(unsafe.Add(a, uint32(fZ)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ajG
	ajH = *(*int64)(unsafe.Add(a, uint32(fZ)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ajH
	ajI = *(*int64)(unsafe.Add(a, uint32(fZ)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ajI
	ajJ = *(*int64)(unsafe.Add(a, uint32(fZ)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ajJ
	Fn8999(m, b+392, b+432)
	a = m.M
	ajK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	Rw = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Rw
	*(*int64)(unsafe.Add(a, uint32(l0))) = ajK
pz:
	kr = *(*int32)(unsafe.Add(a, uint32(b)+184))
	uY = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < uY {
		goto dy
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(kr))) = uZ
	if uZ != 0 {
		goto dy
	}
	Fn2144(m, kr)
	a = m.M
dy:
	u0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < u0 {
		goto dz
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = u1
	if u1 != 0 {
		goto dz
	}
	Fn2144(m, ar)
	a = m.M
dz:
	ks = *(*int32)(unsafe.Add(a, uint32(b)+64))
	u2 = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < u2 {
		goto a
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(ks))) = u3
	if u3 != 0 {
		goto a
	}
	Fn2144(m, ks)
	a = m.M
	goto a
ps:
	ki = b + 248
	Rb = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Rc = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ux = *(*int32)(unsafe.Add(a, uint32(l2)))
	Rd = m.G0
	bt = Rd - 16
	m.G0 = bt
	if ux == 20198636 {
		goto pA
	}
	Re = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Re&255 != 0 {
		goto pB
	}
	Rf = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if Rf != 0 {
		goto pC
	}
	uy = 0
pD:
	Fn8970(m, l4+144, uy, Rb, Rc, ux)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ki))) = -1
dA:
	m.G0 = bt + 16
	Rg = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Rg == -1 {
		goto pE
	}
	Rh = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Rh
	ajF = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ajF
	goto a
pA:
	*(*int32)(unsafe.Add(a, uint32(ki))) = -1
	goto dA
pB:
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(bt))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bt)
	Fn8591(m, ki, 16780778, bt+8)
	a = m.M
	goto dA
pC:
	uy = l4 + 212
	goto pD
pE:
	Ri = m.G0
	fY = Ri - 16
	m.G0 = fY
	uz = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Rj = *(*int32)(unsafe.Add(a, uint32(l2)))
	cE = *(*int32)(unsafe.Add(a, uint32(Rj)+4))
	uA = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < uA {
		goto pF
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = uA + 1
pF:
	*(*int32)(unsafe.Add(a, uint32(fY)+12)) = cE
	Rk = Fn8694(m, uz, l2, fY+12)
	a = m.M
	uB = Rk & 255
	if uB != 39 {
		uC = uB
		goto pG
	}
	Rl = Fn8695(m, uz, l2)
	a = m.M
	uC = Rl & 255
pG:
	uD = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < uD {
		goto dB
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = uE
	if uE != 0 {
		goto dB
	}
	Fn2144(m, cE)
	a = m.M
dB:
	Fn9074(m, l0, uC, l2, l3, l4)
	a = m.M
	m.G0 = fY + 16
	goto a
dx:
	Sd = m.G0
	aK = Sd - 32
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = 19590536
	Se = 1
	*(*uint16)(unsafe.Add(a, uint32(aK)+28)) = uint16(Se)
	*(*int32)(unsafe.Add(a, uint32(aK)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(aK)+20)) = aK + 12
	Fn11145(m, aK+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pH:
	goto dx
dC:
	kt = *(*int32)(unsafe.Add(a, uint32(b)+184))
	u4 = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < u4 {
		goto dD
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = u5
	if u5 != 0 {
		goto dD
	}
	Fn2144(m, kt)
	a = m.M
dD:
	u6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < u6 {
		goto dE
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = u7
	if u7 != 0 {
		goto dE
	}
	Fn2144(m, ar)
	a = m.M
dE:
	Sb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Sc = *(*int32)(unsafe.Add(a, uint32(u8)+8))
	if Sb == Sc {
		uH = u8
		goto pu
	}
	goto pH
pI:
	R9 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if !(R9 < 1) {
		Sa = *(*int32)(unsafe.Add(a, uint32(b)+204))
		Fn12726(m, Sa)
		a = m.M
	}
	Fn8743(m, b+392)
	a = m.M
	goto dC
py:
	Rx = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if Rx != 1 {
		goto dC
	}
	Ry = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ajM = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	Rz = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = Rz
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = Ry
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ajM
	uM = b + 248
	d8 = b + 196
	RA = m.G0
	f0 = RA - 16
	m.G0 = f0
	RB = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if RB != 0 {
		goto pJ
	}
	Fn9148(m, uM, Rm+8, d8, l4)
	a = m.M
pK:
	m.G0 = f0 + 16
	RF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if RF != 1 {
		goto pL
	}
	ajN = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ajN
	ajO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ajO
	ajP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ajP
	ajQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ajQ
	Fn8999(m, b+232, b+432)
	a = m.M
	uT = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = uT
	Ht = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Ht
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uT
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ht
dF:
	Fn8743(m, b+392)
	a = m.M
	goto pz
pv:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	uK = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < uK {
		goto dG
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(kn))) = uL
	if uL != 0 {
		goto dG
	}
	Fn2144(m, kn)
	a = m.M
dG:
	ajL = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ajL
	Fn9081(m, l0, b+248)
	a = m.M
	goto a
pJ:
	uN = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	RC = *(*int32)(unsafe.Add(a, uint32(d8)))
	cF = *(*int32)(unsafe.Add(a, uint32(RC)+4))
	uO = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < uO {
		goto pM
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = uO + 1
pM:
	*(*int32)(unsafe.Add(a, uint32(f0)+12)) = cF
	RD = Fn8694(m, uN, d8, f0+12)
	a = m.M
	uP = RD & 255
	if uP != 39 {
		uQ = uP
		goto pN
	}
	RE = Fn8695(m, uN, d8)
	a = m.M
	uQ = RE & 255
pN:
	uR = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < uR {
		goto dH
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = uS
	if uS != 0 {
		goto dH
	}
	Fn2144(m, cF)
	a = m.M
dH:
	Fn9149(m, uM, uQ, d8, l4)
	a = m.M
	goto pK
pL:
	ajR = *(*int64)(unsafe.Add(a, uint32(uG)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ajR
	RG = *(*int32)(unsafe.Add(a, uint32(uG)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = RG
	RH = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if RH != 1 {
		uU = Rn
		goto pO
	}
	RI = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if RI == 3 {
		goto dI
	}
	RJ = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	switch RJ {
	default:
	case 2:
		goto pP
	case 3:
		goto dI
	}
	RK = 0
	RL = 2
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(RL)
	f1 = Fn12722(m, 112)
	a = m.M
	if f1 == RK {
		goto pQ
	}
	RM = 32
	*(*uint8)(unsafe.Add(a, uint32(f1)+8)) = uint8(RM)
	*(*int64)(unsafe.Add(a, uint32(f1))) = 4294967297
	RN = 0
	RO = 3
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(RO)
	*(*int32)(unsafe.Add(a, _consts[28])) = f1
dI:
	RP = *(*int32)(unsafe.Add(a, _consts[28]))
	uU = RP
pO:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = uU + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 184
	f2 = b + 432
	ko = b + 48
	uV = b + 200
	bu = b + 248
	RQ = *(*int32)(unsafe.Add(a, uint32(uV)+4))
	RR = *(*int32)(unsafe.Add(a, uint32(uV)+8))
	Fn9597(m, f2, ko, RQ, RR)
	a = m.M
	RS = *(*int32)(unsafe.Add(a, uint32(f2)))
	if RS != -1 {
		goto dJ
	}
	RT = int32(*(*uint8)(unsafe.Add(a, uint32(ko))))
	if RT == 1 {
		goto pR
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ko)+4))
	RU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	kp = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if 1 < uint32(RU-kp) {
		kq = kp
		goto pS
	}
	uW = 1
	Fn8631(m, aJ, kp, 2, uW, uW)
	a = m.M
	RV = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	kq = RV
pS:
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = kq + 2
	RW = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	RX = 8250
	*(*uint16)(unsafe.Add(a, uint32(RW+kq))) = uint16(RX)
	RY = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if RY != 0 {
		goto pT
	}
	uX = -1
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = uX
	RZ = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	R0 = *(*int32)(unsafe.Add(a, uint32(bu)))
	R1 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	Fn8997(m, f2, RZ, R0, aJ, R1)
	a = m.M
	R2 = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = R2 + 1
	R3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if R3 != uX {
		goto dJ
	}
	R4 = 1
	*(*uint8)(unsafe.Add(a, uint32(aJ)+24)) = uint8(R4)
dJ:
	R5 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if R5 == -1 {
		goto pI
	}
	R6 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R6
	ajS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ajS
	R7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if R7 < 1 {
		goto dF
	}
	R8 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn12726(m, R8)
	a = m.M
	goto dF
pP:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pQ:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pT:
	Fn9144(m, 19580588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pR:
	Fn8672(m, 19779544, 40, 19580748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pU:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+464))
	kH = *(*int32)(unsafe.Add(a, uint32(b)+460))
	TU = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if bz == 20198636 {
		goto ak
	}
	TV = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if TV != 0 {
		goto pV
	}
	cP = l4 + 144
	TW = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if TW != 0 {
		goto pW
	}
	kI = 0
pX:
	TX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	TY = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+12)))
	if TY == 0 {
		goto pY
	}
	if kI != 0 {
		goto pZ
	}
	kJ = 0
dK:
	if bB != 0 {
		goto p0
	}
	kK = 1
dL:
	v1 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741824 <= v1 {
		goto p1
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = v1 + 1
p1:
	kL = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	TZ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if kL != TZ {
		goto p2
	}
	Fn8926(m, cP)
	a = m.M
p2:
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = kL + 1
	T1 = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	cQ = T1 + kL*36
	*(*int32)(unsafe.Add(a, uint32(cQ)+32)) = bz
	*(*int32)(unsafe.Add(a, uint32(cQ)+28)) = kJ
	*(*int32)(unsafe.Add(a, uint32(cQ)+24)) = bB
	*(*int32)(unsafe.Add(a, uint32(cQ)+20)) = kK
	*(*int32)(unsafe.Add(a, uint32(cQ)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 2
pY:
	goto ak
dM:
	TN = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	TO = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+192)))
	Fn8962(m, b+248, TN, ee, vU, TO)
	a = m.M
	TP = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if TP == 0 {
		goto p3
	}
	akB = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = akB
	akC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = akC
	akD = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = akD
	akE = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = akE
	Fn9002(m, b+64, b+392)
	a = m.M
	goto b
dN:
	akt = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = akt
	aku = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aku
	akv = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = akv
	akw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = akw
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 1
	aL = b + 440
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	vD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < vD {
		goto p4
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = vD + 1
p4:
	Tw = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+28)))
	if Tw == 3 {
		goto p5
	}
	Tx = Fn8991(m, aL)
	a = m.M
	vE = Tx
p6:
	TA = *(*int32)(unsafe.Add(a, uint32(vE)))
	as = *(*int32)(unsafe.Add(a, uint32(TA)+4))
	vF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < vF {
		goto p7
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = vF + 1
p7:
	kD = 0
	if as == kD {
		aM = kD
		goto g
	}
	if L == 0 {
		aM = kD
		goto g
	}
	TB = *(*int32)(unsafe.Add(a, uint32(L+4)))
	vG = *(*int32)(unsafe.Add(a, uint32(TB+84)))
	if vG&67108864 == 0 {
		goto p8
	}
	kE = 0
	kF = *(*int32)(unsafe.Add(a, _consts[2]))
	TC = Fn3721(m, kF, 2)
	a = m.M
	if TC == kE {
		goto p9
	}
	gg = kF + 88
	TD = *(*int32)(unsafe.Add(a, uint32(gg)))
	vH = 0
	*(*int32)(unsafe.Add(a, uint32(gg))) = vH
	TE = *(*int32)(unsafe.Add(a, _consts[31]))
	eb = Fn3052(m, 16924155)
	a = m.M
	if eb == vH {
		goto aw
	}
	Fn4107(m, kF, TE, eb)
	a = m.M
	vI = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < vI {
		goto aw
	}
	vJ = vI + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = vJ
	if vJ != 0 {
		goto aw
	}
	Fn2144(m, eb)
	a = m.M
aw:
	ec = 0
	Fn4119(m, 16924106, ec)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = TD
	if gh == ec {
		aM = ec
		goto g
	}
	vK = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < vK {
		aM = ec
		goto g
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = vL
	if vL != 0 {
		aM = ec
		goto g
	}
	Fn2144(m, gh)
	a = m.M
	gi = 0
ax:
	vQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < vQ {
		goto dO
	}
	vR = vQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = vR
	if vR != 0 {
		goto dO
	}
	Fn2144(m, as)
	a = m.M
dO:
	vS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < vS {
		goto dP
	}
	vT = vS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = vT
	if vT != 0 {
		goto dP
	}
	Fn2144(m, L)
	a = m.M
dP:
	if gi != 0 {
		goto pU
	}
	akx = *(*int64)(unsafe.Add(a, uint32(aL)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = akx
	aky = *(*int64)(unsafe.Add(a, uint32(aL)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aky
	akz = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = akz
	akA = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = akA
	Fn9002(m, b+64, b+248)
	a = m.M
	goto b
qa:
	cN = b + 392
	gf = Fn12722(m, 8)
	a = m.M
	if gf != 0 {
		goto qb
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jf:
	Tb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+433)))
	if Tb != 0 {
		goto qc
	}
	if ku == 20198636 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 19598984
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+232)
	Fn8591(m, b+248, 16780778, b+392)
	a = m.M
	Tc = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Tc == -1 {
		goto dQ
	}
	Td = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Td
	akk = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = akk
	goto b
je:
	SX = 0
	akd = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = akd
	SY = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 479
	if SY == 2 {
		vn = 20505332
		goto qd
	}
	SZ = 20505328
	vk = b + 248
	S0 = 0
	S1 = m.G0
	by = S1 - 32
	m.G0 = by
	vl = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = S0
	vm = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+24)) = vm
	*(*int32)(unsafe.Add(a, uint32(by)+20)) = vl
	S2 = *(*int32)(unsafe.Add(a, uint32(vk)+8))
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = S2
	ake = *(*int64)(unsafe.Add(a, uint32(vk)))
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = ake
	S3 = *(*int32)(unsafe.Add(a, _consts[33]))
	if S3 != 2 {
		goto qe
	}
	Fn4273(m, vm)
	a = m.M
	S4 = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = vl
	S5 = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if S5 == S4 {
		goto dR
	}
	Fn8563(m)
	a = m.M
dR:
	m.G0 = by + 32
	vn = 20505332
qd:
	bz = *(*int32)(unsafe.Add(a, uint32(l2)))
	S6 = *(*int32)(unsafe.Add(a, uint32(vn)))
	vo = Fn2167(m, bz, S6)
	a = m.M
	if vo != 0 {
		ee = bz
		vU = vo
		goto dM
	}
	S7 = m.G0
	kB = S7 - 16
	m.G0 = kB
	gc = Fn4125(m)
	a = m.M
	if gc == 0 {
		Hv = 0
		goto qf
	}
	S8 = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	S9 = *(*int32)(unsafe.Add(a, _consts[14]))
	if S9 == 2 {
		goto qg
	}
	Fn8564(m, kB+15)
	a = m.M
qg:
	Ta = *(*int32)(unsafe.Add(a, _consts[15]))
	if S8 == Ta {
		goto qh
	}
	Fn8565(m, b+256, gc)
	a = m.M
	Hv = 1
qf:
	*(*int64)(unsafe.Add(a, uint32(b+248))) = Hv
	m.G0 = kB + 16
	akf = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if akf != 1 {
		goto qa
	}
	akg = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = akg
	akh = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = akh
	aki = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aki
	akj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = akj
	goto dN
jd:
	V = b + 432
	kv = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	va = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Si = m.G0
	cG = Si - 48
	m.G0 = cG
	if va&255 == 1 {
		goto qi
	}
	vb = Fn585(m, bv, kv)
	a = m.M
	if -1 < vb {
		goto qj
	}
	f3 = Fn4125(m)
	a = m.M
	if f3 == 0 {
		goto qk
	}
	Sj = *(*int32)(unsafe.Add(a, uint32(f3)+4))
	Sk = *(*int32)(unsafe.Add(a, _consts[14]))
	if Sk == 2 {
		goto ql
	}
	Fn8564(m, cG+47)
	a = m.M
ql:
	Sl = *(*int32)(unsafe.Add(a, _consts[15]))
	if Sj == Sl {
		goto qm
	}
	Fn8565(m, cG+8, f3)
	a = m.M
qn:
	f4 = cG + 8
	ajX = *(*int64)(unsafe.Add(a, uint32(f4)+24))
	*(*int64)(unsafe.Add(a, uint32(V)+32)) = ajX
	ajY = *(*int64)(unsafe.Add(a, uint32(f4)+16))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = ajY
	ajZ = *(*int64)(unsafe.Add(a, uint32(f4)+8))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = ajZ
	aj0 = *(*int64)(unsafe.Add(a, uint32(f4)))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = aj0
	Sm = 1
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(Sm)
j:
	m.G0 = cG + 48
	Sq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+432)))
	if Sq != 1 {
		goto qo
	}
	aj1 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aj1
	aj2 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj2
	aj3 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj3
	aj4 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aj4
	Fn9002(m, b+64, b+248)
	a = m.M
	goto b
qm:
	Fn8570(m, f3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qi:
	cH = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if d9 < 1073741824 {
		goto qp
	}
	So = 0
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(So)
	*(*uint8)(unsafe.Add(a, uint32(V)+1)) = uint8(base.B2i32(cH == kv))
	goto j
qj:
	*(*uint8)(unsafe.Add(a, uint32(V)+1)) = uint8(base.B2i32(vb == 1))
	Sn = 0
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(Sn)
	goto j
qk:
	Fn8566(m, cG+8)
	a = m.M
	goto qn
qp:
	Sp = 0
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(Sp)
	*(*uint8)(unsafe.Add(a, uint32(V)+1)) = uint8(base.B2i32(cH == kv))
	*(*int32)(unsafe.Add(a, uint32(cH))) = d9 + 1
	if d9 == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = d9
	if d9 != 0 {
		goto j
	}
	Fn2144(m, cH)
	a = m.M
	goto j
qo:
	Sr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+433)))
	if Sr != 0 {
		goto qq
	}
	if bv == 20198636 {
		goto af
	}
	if va&255 != 0 {
		goto qr
	}
	cI = l4 + 144
	Ss = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if Ss != 0 {
		goto qs
	}
	kw = 0
qt:
	St = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Su = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+12)))
	if Su == 0 {
		goto qu
	}
	if kw != 0 {
		goto qv
	}
	kx = 0
dS:
	if bw != 0 {
		goto qw
	}
	ky = 1
dT:
	vd = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741824 <= vd {
		goto qx
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = vd + 1
qx:
	kz = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	Sv = *(*int32)(unsafe.Add(a, uint32(cI)))
	if kz != Sv {
		goto qy
	}
	Fn8926(m, cI)
	a = m.M
qy:
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = kz + 1
	Sw = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	cJ = Sw + kz*36
	*(*int32)(unsafe.Add(a, uint32(cJ)+32)) = bv
	*(*int32)(unsafe.Add(a, uint32(cJ)+28)) = kx
	*(*int32)(unsafe.Add(a, uint32(cJ)+24)) = bw
	*(*int32)(unsafe.Add(a, uint32(cJ)+20)) = ky
	*(*int32)(unsafe.Add(a, uint32(cJ)+16)) = bw
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 2
qu:
	goto af
qq:
	Sz = 0
	aj6 = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = aj6
	SA = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 479
	if SA == 2 {
		f7 = 20506980
		goto qz
	}
	SB = 20506976
	ve = b + 248
	SC = 0
	SD = m.G0
	bx = SD - 32
	m.G0 = bx
	vf = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = SC
	vg = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+24)) = vg
	*(*int32)(unsafe.Add(a, uint32(bx)+20)) = vf
	SE = *(*int32)(unsafe.Add(a, uint32(ve)+8))
	*(*int32)(unsafe.Add(a, uint32(bx)+16)) = SE
	aj7 = *(*int64)(unsafe.Add(a, uint32(ve)))
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = aj7
	SF = *(*int32)(unsafe.Add(a, _consts[35]))
	if SF != 2 {
		goto qA
	}
	Fn4273(m, vg)
	a = m.M
	SG = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = vf
	SH = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if SH == SG {
		goto dU
	}
	Fn8563(m)
	a = m.M
dU:
	m.G0 = bx + 32
	f7 = 20506980
qz:
	f8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	SI = *(*int32)(unsafe.Add(a, uint32(f7)))
	ea = Fn2167(m, f8, SI)
	a = m.M
	if ea != 0 {
		goto qB
	}
	SJ = m.G0
	kA = SJ - 16
	m.G0 = kA
	f9 = Fn4125(m)
	a = m.M
	if f9 == 0 {
		Hu = 0
		goto qC
	}
	SK = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	SL = *(*int32)(unsafe.Add(a, _consts[14]))
	if SL == 2 {
		goto qD
	}
	Fn8564(m, kA+15)
	a = m.M
qD:
	SM = *(*int32)(unsafe.Add(a, _consts[15]))
	if SK == SM {
		goto qE
	}
	Fn8565(m, b+256, f9)
	a = m.M
	Hu = 1
qC:
	*(*int64)(unsafe.Add(a, uint32(b+248))) = Hu
	m.G0 = kA + 16
	aj8 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if aj8 != 1 {
		goto qF
	}
	aj9 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aj9
	aka = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aka
	akb = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = akb
	akc = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = akc
qG:
	Fn9002(m, b+64, b+392)
	a = m.M
	goto b
qr:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 19598984
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+232)
	Fn8591(m, b+248, 16780778, b+392)
	a = m.M
	Sx = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Sx == -1 {
		goto af
	}
	Sy = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Sy
	aj5 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj5
	goto b
qs:
	kw = l4 + 212
	goto qt
qH:
	Fn8633(m, 1, bw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qv:
	f5 = *(*int32)(unsafe.Add(a, uint32(kw)))
	vc = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741824 <= vc {
		kx = f5
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(f5))) = vc + 1
	kx = f5
	goto dS
qw:
	f6 = Fn12722(m, bw)
	a = m.M
	if f6 == 0 {
		goto qH
	}
	if bw == 0 {
		ky = f6
		goto dT
	}
	base.MemoryCopy(m, f6, St, bw)
	ky = f6
	goto dT
qA:
	Fn8670(m, SB, bx+8)
	a = m.M
	goto dU
qB:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ea
	SN = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if SN == 0 {
		goto bo
	}
	vi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	SO = int32(*(*uint8)(unsafe.Add(a, uint32(vi)+8)))
	if 1 < uint32(SO) {
		goto qI
	}
	SP = int32(*(*uint8)(unsafe.Add(a, uint32(vi)+48)))
	if SP != 0 {
		goto bo
	}
qI:
	vj = 20539504
	SQ = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if SQ == 3 {
		m0 = vj
		goto ag
	}
	SR = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	switch SR {
	default:
	case 2:
		goto qJ
	case 3:
		goto qK
	}
	SS = 0
	ST = 2
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(ST)
	gb = Fn12722(m, 112)
	a = m.M
	if gb == SS {
		goto qL
	}
	SU = 32
	*(*uint8)(unsafe.Add(a, uint32(gb)+8)) = uint8(SU)
	*(*int64)(unsafe.Add(a, uint32(gb))) = 4294967297
	SV = 0
	SW = 3
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(SW)
	*(*int32)(unsafe.Add(a, _consts[28])) = gb
qK:
	m0 = vj
	goto ag
qE:
	Fn8570(m, f9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qF:
	cK = b + 392
	ga = Fn12722(m, 8)
	a = m.M
	if ga != 0 {
		goto qM
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qN:
	goto qG
qM:
	*(*int32)(unsafe.Add(a, uint32(ga)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ga))) = 19765396
	vh = 0
	*(*uint8)(unsafe.Add(a, uint32(cK)+28)) = uint8(vh)
	*(*int32)(unsafe.Add(a, uint32(cK)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(cK)+20)) = ga
	*(*int32)(unsafe.Add(a, uint32(cK)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(cK)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cK))) = uint8(vh)
	goto qN
qJ:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qL:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qe:
	Fn8670(m, SZ, by+8)
	a = m.M
	goto dR
qh:
	Fn8570(m, gc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qc:
	Ti = 0
	akm = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = akm
	Tj = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 479
	if Tj == 2 {
		vy = 20505348
		goto qO
	}
	Tk = 20505344
	vv = b + 248
	Tl = 0
	Tm = m.G0
	bA = Tm - 32
	m.G0 = bA
	vw = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = Tl
	vx = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+24)) = vx
	*(*int32)(unsafe.Add(a, uint32(bA)+20)) = vw
	Tn = *(*int32)(unsafe.Add(a, uint32(vv)+8))
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = Tn
	akn = *(*int64)(unsafe.Add(a, uint32(vv)))
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = akn
	To = *(*int32)(unsafe.Add(a, _consts[37]))
	if To != 2 {
		goto qP
	}
	Fn4273(m, vx)
	a = m.M
	Tp = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = vw
	Tq = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if Tq == Tp {
		goto dV
	}
	Fn8563(m)
	a = m.M
dV:
	m.G0 = bA + 32
	vy = 20505348
qO:
	vz = *(*int32)(unsafe.Add(a, uint32(l2)))
	Tr = *(*int32)(unsafe.Add(a, uint32(vy)))
	vA = Fn2167(m, vz, Tr)
	a = m.M
	if vA != 0 {
		ee = vz
		vU = vA
		goto dM
	}
	Ts = m.G0
	kC = Ts - 16
	m.G0 = kC
	gd = Fn4125(m)
	a = m.M
	if gd == 0 {
		Hw = 0
		goto qQ
	}
	Tt = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	Tu = *(*int32)(unsafe.Add(a, _consts[14]))
	if Tu == 2 {
		goto qR
	}
	Fn8564(m, kC+15)
	a = m.M
qR:
	Tv = *(*int32)(unsafe.Add(a, _consts[15]))
	if Tt == Tv {
		goto qS
	}
	Fn8565(m, b+256, gd)
	a = m.M
	Hw = 1
qQ:
	*(*int64)(unsafe.Add(a, uint32(b+248))) = Hw
	m.G0 = kC + 16
	ako = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if ako != 1 {
		goto qT
	}
	akp = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = akp
	akq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = akq
	akr = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = akr
	aks = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aks
qU:
	Fn9002(m, b+64, b+392)
	a = m.M
	goto b
dQ:
	vp = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	cL = *(*int32)(unsafe.Add(a, uint32(ku)+4))
	vq = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < vq {
		goto qV
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = vq + 1
qV:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = cL
	Te = Fn8694(m, vp, l2, b+392)
	a = m.M
	vr = Te & 255
	if vr != 39 {
		vs = vr
		goto qW
	}
	Tf = Fn8695(m, vp, l2)
	a = m.M
	vs = Tf & 255
qW:
	vt = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < vt {
		goto dW
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = vu
	if vu != 0 {
		goto dW
	}
	Fn2144(m, cL)
	a = m.M
dW:
	Fn9074(m, b+248, vs, l2, l3, l4)
	a = m.M
	Tg = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Tg != -1 {
		Th = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(b)+72)) = Th
		akl = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = akl
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto b
qP:
	Fn8670(m, Tk, bA+8)
	a = m.M
	goto dV
qS:
	Fn8570(m, gd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qT:
	cM = b + 392
	ge = Fn12722(m, 8)
	a = m.M
	if ge != 0 {
		goto qX
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qY:
	goto qU
qX:
	*(*int32)(unsafe.Add(a, uint32(ge)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ge))) = 19765396
	vB = 0
	*(*uint8)(unsafe.Add(a, uint32(cM)+28)) = uint8(vB)
	*(*int32)(unsafe.Add(a, uint32(cM)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(cM)+20)) = ge
	*(*int32)(unsafe.Add(a, uint32(cM)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(cM)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(vB)
	goto qY
qb:
	*(*int32)(unsafe.Add(a, uint32(gf)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(gf))) = 19765396
	vC = 0
	*(*uint8)(unsafe.Add(a, uint32(cN)+28)) = uint8(vC)
	*(*int32)(unsafe.Add(a, uint32(cN)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(cN)+20)) = gf
	*(*int32)(unsafe.Add(a, uint32(cN)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(cN)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(vC)
	goto dN
dX:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p5:
	Ty = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	if Ty != 1 {
		goto dX
	}
	Tz = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	if Tz != 0 {
		goto dX
	}
	vE = b + 464
	goto p6
g:
	gi = aM
	goto ax
p8:
	vP = *(*int32)(unsafe.Add(a, uint32(as+4)))
	TH = int32(*(*uint8)(unsafe.Add(a, uint32(vP+87))))
	if TH&64 != 0 {
		goto qZ
	}
	ed = as
q0:
	TI = *(*int32)(unsafe.Add(a, uint32(ed+4)))
	TJ = *(*int32)(unsafe.Add(a, uint32(TI+84)))
	if -1 < TJ {
		goto E
	}
	if -1 < vG {
		goto E
	}
	TK = *(*int32)(unsafe.Add(a, uint32(ed+84)))
	if TK&1073741824 == 0 {
		goto E
	}
	TL = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if TL&64 == 0 {
		goto E
	}
	TM = Fn2627(m, ed, L)
	a = m.M
	gi = TM
	goto ax
p9:
	vM = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if vM < 1 {
		aM = kE
		goto g
	}
	kG = L + 16
	vN = vM
q1:
	TF = *(*int32)(unsafe.Add(a, uint32(kG)))
	TG = Fn4118(m, as, TF)
	a = m.M
	if TG != 0 {
		goto q2
	}
	vO = vN + -1
	if vO == 0 {
		aM = kE
		goto g
	}
	kG = kG + 4
	vN = vO
	goto q1
q2:
	gi = 1
	goto ax
E:
	aM = base.B2i32(ed == L)
	goto g
qZ:
	ed = vP
	goto q0
p3:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gj
	vV = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < vV {
		goto q3
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = vV + 1
q3:
	TQ = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = ee
	TR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn8997(m, b+248, TR+8, b+232, l3, l4)
	a = m.M
	TS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if TS == -1 {
		goto q4
	}
	TT = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = TT
	akF = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = akF
q5:
	gk = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = TQ
	if gk == 0 {
		goto ay
	}
	vW = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < vW {
		goto ay
	}
	vX = vW + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = vX
	if vX != 0 {
		goto ay
	}
	Fn2144(m, gk)
	a = m.M
ay:
	vY = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < vY {
		goto b
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = vZ
	if vZ != 0 {
		goto b
	}
	Fn2144(m, gj)
	a = m.M
	goto b
q4:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto q5
pV:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 19598984
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+232)
	Fn8591(m, b+248, 16780778, b+392)
	a = m.M
	T2 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if T2 == -1 {
		goto ak
	}
	T3 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T3
	akG = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = akG
	goto aj
pW:
	kI = l4 + 212
	goto pX
q6:
	Fn8633(m, 1, bB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pZ:
	gl = *(*int32)(unsafe.Add(a, uint32(kI)))
	v0 = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741824 <= v0 {
		kJ = gl
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(gl))) = v0 + 1
	kJ = gl
	goto dK
p0:
	gm = Fn12722(m, bB)
	a = m.M
	if gm == 0 {
		goto q6
	}
	if bB == 0 {
		kK = gm
		goto dL
	}
	base.MemoryCopy(m, gm, TX, bB)
	kK = gm
	goto dL
jc:
	T7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+433)))
	if T7 != 0 {
		goto q7
	}
	if W == 20198636 {
		goto al
	}
	T8 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if T8 != 0 {
		goto q8
	}
	cR = l4 + 144
	T9 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if T9 != 0 {
		goto q9
	}
	kM = 0
ra:
	Ua = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Ub = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+12)))
	if Ub == 0 {
		goto rb
	}
	if kM != 0 {
		goto rc
	}
	kN = 0
dY:
	if bC != 0 {
		goto rd
	}
	kO = 1
dZ:
	v3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741824 <= v3 {
		goto re
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = v3 + 1
re:
	kP = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	Uc = *(*int32)(unsafe.Add(a, uint32(cR)))
	if kP != Uc {
		goto rf
	}
	Fn8926(m, cR)
	a = m.M
rf:
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = kP + 1
	Ud = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	cS = Ud + kP*36
	*(*int32)(unsafe.Add(a, uint32(cS)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(cS)+28)) = kN
	*(*int32)(unsafe.Add(a, uint32(cS)+24)) = bC
	*(*int32)(unsafe.Add(a, uint32(cS)+20)) = kO
	*(*int32)(unsafe.Add(a, uint32(cS)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(cS))) = 2
rb:
	goto al
q7:
	v4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < v4 {
		goto rg
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = v4 + 1
rg:
	v5 = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = W
	y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Ug = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if Ug != 2 {
		goto g0
	}
	Uh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Ui = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(Ui)
	Uj = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = Uj + 1
	Uk = *(*int32)(unsafe.Add(a, uint32(l3)))
	kQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Uk != kQ {
		kU = kQ
		goto d0
	}
	gq = 1
	Ul = m.G0
	bD = Ul - 16
	m.G0 = bD
	kR = gq + kQ
	if uint32(gq) <= uint32(kR) {
		goto rh
	}
	v7 = 0
	Fn8633(m, v7, v7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 19598984
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+64)
	Fn8591(m, b+248, 16780778, b+392)
	a = m.M
	Ue = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Ue == -1 {
		goto al
	}
	Uf = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Uf
	akL = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = akL
	goto d
q9:
	kM = l4 + 212
	goto ra
ri:
	Fn8633(m, 1, bC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
rc:
	gn = *(*int32)(unsafe.Add(a, uint32(kM)))
	v2 = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741824 <= v2 {
		kN = gn
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(gn))) = v2 + 1
	kN = gn
	goto dY
rd:
	gp = Fn12722(m, bC)
	a = m.M
	if gp == 0 {
		goto ri
	}
	if bC == 0 {
		kO = gp
		goto dZ
	}
	base.MemoryCopy(m, gp, Ua, bC)
	kO = gp
	goto dZ
d0:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = kU + 1
	Us = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Ut = 123
	*(*uint8)(unsafe.Add(a, uint32(Us+kU))) = uint8(Ut)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(l3)<<32 | 256
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 19599473
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 19599460
	Uu = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = b + 232
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = b + 479
	if Uu != 2 {
		goto rj
	}
	gr = 20539400
rk:
	UE = *(*int32)(unsafe.Add(a, uint32(y)+88))
	if UE == 0 {
		goto d1
	}
	UF = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if UF&1 != 0 {
		goto d1
	}
	kV = y + 88
d2:
	wj = y + 16
	if v6 != 0 {
		goto rl
	}
	mY = 0
	goto br
rm:
	Ur = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	kU = Ur
	goto d0
rh:
	v8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	Um = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	v9 = 8
	wa = v8 << 1
	if uint32(kR) < uint32(wa) {
		goto rn
	}
	kS = kR
ro:
	if uint32(kS) < uint32(v9) {
		goto rp
	}
	kT = kS
rq:
	Fn8635(m, bD+4, v8, Um, kT, gq, gq)
	a = m.M
	Un = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if Un != 1 {
		goto rr
	}
	Uo = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	Up = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	Fn8633(m, Uo, Up)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
rn:
	kS = wa
	goto ro
rp:
	kT = v9
	goto rq
rr:
	Uq = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = kT
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = Uq
	m.G0 = bD + 16
	goto rm
rj:
	at = b + 248
	Uv = 20539396
	wb = b + 392
	Uw = 0
	Ux = m.G0
	G = Ux - 64
	m.G0 = G
	wc = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = Uw
	wd = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = wd
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = wc
	akM = *(*int64)(unsafe.Add(a, uint32(wb)))
	*(*int64)(unsafe.Add(a, uint32(G))) = akM
	Uy = *(*int32)(unsafe.Add(a, uint32(wb)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = Uy
	we = 20539400
	Uz = *(*int32)(unsafe.Add(a, _consts[6]))
	if Uz != 2 {
		goto rs
	}
	wf = 0
	*(*int32)(unsafe.Add(a, uint32(at))) = wf
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = we
	Fn4273(m, wd)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[3])) = wc
	UA = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if UA == wf {
		goto az
	}
	Fn8563(m)
	a = m.M
az:
	m.G0 = G + 64
	UC = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if UC != 0 {
		goto gZ
	}
	UD = *(*int32)(unsafe.Add(a, uint32(b)+252))
	gr = UD
	goto rk
rs:
	Fn8982(m, G+24, Uv, G)
	a = m.M
	akN = *(*int64)(unsafe.Add(a, uint32(G)+24))
	if akN == 1 {
		akO = *(*int64)(unsafe.Add(a, uint32(G)+56))
		*(*int64)(unsafe.Add(a, uint32(at)+32)) = akO
		akP = *(*int64)(unsafe.Add(a, uint32(G)+48))
		*(*int64)(unsafe.Add(a, uint32(at)+24)) = akP
		akQ = *(*int64)(unsafe.Add(a, uint32(G)+40))
		*(*int64)(unsafe.Add(a, uint32(at)+16)) = akQ
		akR = *(*int64)(unsafe.Add(a, uint32(G)+32))
		*(*int64)(unsafe.Add(a, uint32(at)+8)) = akR
		*(*int32)(unsafe.Add(a, uint32(at))) = 1
		goto az
	}
	wg = 0
	*(*int32)(unsafe.Add(a, uint32(at))) = wg
	UB = *(*int32)(unsafe.Add(a, _consts[38]))
	if UB != 0 {
		goto rt
	}
	wh = wg
ru:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = wh
	goto az
rt:
	wh = we
	goto ru
d1:
	wi = 20539504
	UG = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if UG == 3 {
		kV = wi
		goto d2
	}
	UH = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	switch UH {
	default:
	case 2:
		goto rv
	case 3:
		goto rw
	}
	UI = 0
	UJ = 2
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(UJ)
	gs = Fn12722(m, 112)
	a = m.M
	if gs == UI {
		goto rx
	}
	UK = 32
	*(*uint8)(unsafe.Add(a, uint32(gs)+8)) = uint8(UK)
	*(*int64)(unsafe.Add(a, uint32(gs))) = 4294967297
	UL = 0
	UM = 3
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(UM)
	*(*int32)(unsafe.Add(a, _consts[28])) = gs
rw:
	kV = wi
	goto d2
rv:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
rx:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
rl:
	aN = b + 392 | 4
	cT = b + 256
	wk = y + 76
	wl = 0
	kW = Uh
	au = wl
	wm = v6 << 2
	bE = wl
ry:
	g = *(*int32)(unsafe.Add(a, uint32(kW)))
	wn = Fn2167(m, W, g)
	a = m.M
	if wn != 0 {
		goto rz
	}
	UN = m.G0
	kX = UN - 16
	m.G0 = kX
	gt = Fn4125(m)
	a = m.M
	if gt == 0 {
		Hx = 0
		goto rA
	}
	UO = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	UP = *(*int32)(unsafe.Add(a, _consts[14]))
	if UP == 2 {
		goto rB
	}
	Fn8564(m, kX+15)
	a = m.M
rB:
	UQ = *(*int32)(unsafe.Add(a, _consts[15]))
	if UO == UQ {
		goto rC
	}
	Fn8565(m, b+256, gt)
	a = m.M
	Hx = 1
rA:
	*(*int64)(unsafe.Add(a, uint32(b+248))) = Hx
	m.G0 = kX + 16
	akS = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if akS != 1 {
		goto rD
	}
	akT = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = akT
	akU = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = akU
	akV = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = akV
	akW = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = akW
rE:
	Hy = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Hy
	Hz = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Hz
	HA = *(*int64)(unsafe.Add(a, uint32(aN)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = HA
	ws = *(*int32)(unsafe.Add(a, uint32(aN)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ws
	UX = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ws
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = HA
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = Hz
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = Hy
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = UX
	Fn9002(m, b+48, b+248)
	a = m.M
	goto e
k:
	xn = wm + -4
	if xn == 0 {
		mY = cW
		goto br
	}
	kW = kW + 4
	au = eg
	wm = xn
	bE = cW
	goto ry
d3:
	Fn2144(m, g)
	a = m.M
	eg = xl
	cW = xm
	goto k
f:
	VJ = 0
	VK = *(*int32)(unsafe.Add(a, _consts[3]))
	if VJ < VK {
		goto rF
	}
	Fn8601(m, N)
	a = m.M
aA:
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	xh = *(*int32)(unsafe.Add(a, uint32(k4)))
	if 1073741823 < xh {
		goto d4
	}
	xi = xh + -1
	*(*int32)(unsafe.Add(a, uint32(k4))) = xi
	if xi != 0 {
		goto d4
	}
	Fn2144(m, k4)
	a = m.M
d4:
	xj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < xj {
		eg = Y
		cW = Z
		goto k
	}
	xk = xj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = xk
	if xk != 0 {
		eg = Y
		cW = Z
		goto k
	}
	xl = Y
	xm = Z
	goto d3
rG:
	VI = m.G0
	aP = VI - 32
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = wB
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = gx
	HB = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aP)+24)) = HB | base.I64_extend_i32_u(aP+8)
	*(*int64)(unsafe.Add(a, uint32(aP)+16)) = HB | base.I64_extend_i32_u(aP+12)
	Fn8594(m, 16778292, aP+16, 19581408)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
rH:
	bF = wC + 1
	bG = bE + U6
	wN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if wN == 0 {
		goto rI
	}
	Vn = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Vo = *(*int32)(unsafe.Add(a, uint32(b)+256))
	wO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741824 <= wO {
		goto rJ
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = wO + 1
rJ:
	wP = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 4652
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = wP
	ald = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = Vn
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = Vo
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ald
	Vp = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+32)))
	wQ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+199)))
	Vq = *(*int32)(unsafe.Add(a, uint32(cV)))
	Vr = *(*int32)(unsafe.Add(a, uint32(wN)))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Vr + 8
	wR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = wR
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 196
	if Vq != 0 {
		goto rK
	}
	wS = 20
rL:
	if wQ == 2 {
		goto rM
	}
	wT = wQ
rN:
	if wT&1 != 0 {
		goto rO
	}
	wU = 20
rP:
	wV = cV + wU
	Vs = *(*int32)(unsafe.Add(a, uint32(wV)+4))
	Vt = *(*int32)(unsafe.Add(a, uint32(wV)+8))
	Fn9084(m, b+232, b+184, Vs, Vt)
	a = m.M
	wW = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if wW != -1 {
		w2 = wW
		goto rQ
	}
	wX = b + 232
	wY = b + 184
	bH = b + 248
	Vu = int32(*(*uint8)(unsafe.Add(a, uint32(wY))))
	if Vu == 1 {
		goto rR
	}
	aO = *(*int32)(unsafe.Add(a, uint32(wY)+4))
	Vv = *(*int32)(unsafe.Add(a, uint32(aO)))
	k1 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if 1 < uint32(Vv-k1) {
		k2 = k1
		goto rS
	}
	wZ = 1
	Fn8631(m, aO, k1, 2, wZ, wZ)
	a = m.M
	Vw = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	k2 = Vw
rS:
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = k2 + 2
	Vx = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	Vy = 8250
	*(*uint16)(unsafe.Add(a, uint32(Vx+k2))) = uint16(Vy)
	Vz = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if Vz != 0 {
		goto rT
	}
	w0 = -1
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = w0
	VA = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	VB = *(*int32)(unsafe.Add(a, uint32(bH)))
	VC = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	Fn8997(m, wX, VA, VB, aO, VC)
	a = m.M
	VD = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = VD + 1
	VE = *(*int32)(unsafe.Add(a, uint32(wX)))
	if VE != w0 {
		goto rU
	}
	VF = 1
	*(*uint8)(unsafe.Add(a, uint32(aO)+24)) = uint8(VF)
rU:
	w1 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if w1 == -1 {
		goto rV
	}
	w2 = w1
rQ:
	ale = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ale
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w2
	Fn8743(m, b+392)
	a = m.M
	Fn8954(m, b+216)
	a = m.M
	goto w
rW:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = kZ
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kY
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aj
	Vc = int32(*(*uint8)(unsafe.Add(a, uint32(y)+108)))
	if Vc == 2 {
		goto rX
	}
	Vd = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Vd != 1 {
		N = aj
		Y = au
		Z = bE
		goto f
	}
	Ve = *(*int32)(unsafe.Add(a, uint32(l2)))
	Vf = m.G0
	r = Vf - 64
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b + 200
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = base.I64_extend_i32_u(int32(4644))<<32 | base.I64_extend_i32_u(r+12)
	Fn8591(m, r+52, 16963301, r+16)
	a = m.M
	Vg = *(*int32)(unsafe.Add(a, uint32(r)+12))
	k0 = *(*int32)(unsafe.Add(a, uint32(Vg)))
	wF = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < wF {
		wG = k0
		goto rY
	}
	*(*int32)(unsafe.Add(a, uint32(k0))) = wF + 1
	Vh = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Vi = *(*int32)(unsafe.Add(a, uint32(Vh)))
	wG = Vi
rY:
	Vj = *(*int32)(unsafe.Add(a, uint32(Ve+4)))
	Fn9151(m, r+32, Vj)
	a = m.M
	wH = 0
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = wH
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = wH
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = wG
	alb = *(*int64)(unsafe.Add(a, uint32(r)+52))
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = alb
	Vk = *(*int32)(unsafe.Add(a, uint32(r)+60))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = Vk
	wI = r + 16
	Fn8924(m, b+248, wI)
	a = m.M
	Fn8798(m, wI)
	a = m.M
	m.G0 = r + 64
	Fn9002(m, b+48, b+248)
	a = m.M
	goto w
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = wE
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = wD
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = H
	U6 = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+33)))
	U7 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	U8 = *(*int32)(unsafe.Add(a, uint32(y+20)))
	U9 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Va = *(*int32)(unsafe.Add(a, uint32(gr)))
	Fn8950(m, b+248, U7, U8, b+192, U9, cV, l4, Va)
	a = m.M
	Vb = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Vb == 0 {
		goto rH
	}
	ak7 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	ak8 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak8
	ak9 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ak9
	ala = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ala
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ak7
	Fn9002(m, b+48, b+392)
	a = m.M
	goto w
d6:
	UY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	UZ = int32(*(*uint8)(unsafe.Add(a, uint32(UY)+87)))
	if UZ&16 != 0 {
		goto rZ
	}
	wt = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < wt {
		goto r0
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = wt + 1
r0:
	wu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < wu {
		goto r1
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = wu + 1
r1:
	gw = Fn12722(m, 8)
	a = m.M
	if gw != 0 {
		goto r2
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
rD:
	cU = b + 392
	gv = Fn12722(m, 8)
	a = m.M
	if gv != 0 {
		goto r3
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
rz:
	wo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < wo {
		goto r4
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = wo + 1
r4:
	UR = *(*int32)(unsafe.Add(a, uint32(aN)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = UR
	akX = *(*int64)(unsafe.Add(a, uint32(aN)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = akX
	akY = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = akY
	akZ = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = akZ
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = wn
	US = *(*int32)(unsafe.Add(a, uint32(y)+80))
	if uint32(US) <= uint32(au) {
		goto d6
	}
	UT = *(*int32)(unsafe.Add(a, uint32(wk)))
	ef = UT + au*36
	gu = *(*int32)(unsafe.Add(a, uint32(ef)+20))
	if gu != g {
		goto d6
	}
	wp = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741824 <= wp {
		wq = gu
		goto r5
	}
	*(*int32)(unsafe.Add(a, uint32(gu))) = wp + 1
	UU = *(*int32)(unsafe.Add(a, uint32(ef)+20))
	wq = UU
r5:
	UV = *(*int32)(unsafe.Add(a, uint32(ef)+28))
	UW = *(*int32)(unsafe.Add(a, uint32(ef)+24))
	H = wq
	cV = ef
	wC = au
	wD = UW
	wE = UV
	goto d5
rC:
	Fn8570(m, gt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r6:
	goto rE
r3:
	*(*int32)(unsafe.Add(a, uint32(gv)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(gv))) = 19765396
	wr = 0
	*(*uint8)(unsafe.Add(a, uint32(cU)+28)) = uint8(wr)
	*(*int32)(unsafe.Add(a, uint32(cU)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(cU)+20)) = gv
	*(*int32)(unsafe.Add(a, uint32(cU)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(cU)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(wr)
	goto r6
r7:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+252))
	kY = *(*int32)(unsafe.Add(a, uint32(b)+256))
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+260))
	wA = Fn8949(m, y+24, kY, kZ)
	a = m.M
	if wA == 0 {
		goto rW
	}
	gx = *(*int32)(unsafe.Add(a, uint32(wA)))
	wB = *(*int32)(unsafe.Add(a, uint32(y)+80))
	if uint32(wB) <= uint32(gx) {
		goto rG
	}
	U5 = *(*int32)(unsafe.Add(a, uint32(wk)))
	H = aj
	cV = U5 + gx*36
	wC = gx
	wD = kY
	wE = kZ
	goto d5
d7:
	ak3 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	ak4 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak4
	ak5 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ak5
	ak6 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ak6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ak3
	Fn9002(m, b+48, b+392)
	a = m.M
	goto bv
rZ:
	ww = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ww {
		goto r8
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ww + 1
r8:
	ai = b + 248
	U0 = m.G0
	X = U0 - 48
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+44)) = 0
	wx = Fn3114(m, g, X+44)
	a = m.M
	if wx != 0 {
		goto r9
	}
	Fn8616(m, X+8)
	a = m.M
	U1 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = U1
	ak0 = *(*int64)(unsafe.Add(a, uint32(X)+12))
	*(*int64)(unsafe.Add(a, uint32(ai)+12)) = ak0
	ak1 = *(*int64)(unsafe.Add(a, uint32(X)+20))
	*(*int64)(unsafe.Add(a, uint32(ai)+20)) = ak1
	ak2 = *(*int64)(unsafe.Add(a, uint32(X)+28))
	*(*int64)(unsafe.Add(a, uint32(ai)+28)) = ak2
	U2 = *(*int32)(unsafe.Add(a, uint32(X)+36))
	*(*int32)(unsafe.Add(a, uint32(ai)+36)) = U2
	*(*int32)(unsafe.Add(a, uint32(ai))) = 1
	wy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < wy {
		goto aB
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = wz
	if wz != 0 {
		goto aB
	}
	Fn2144(m, g)
	a = m.M
aB:
	m.G0 = X + 48
	U4 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if U4 == 0 {
		goto r7
	}
	goto d7
r2:
	*(*int32)(unsafe.Add(a, uint32(gw)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(gw))) = g
	wv = 0
	*(*uint8)(unsafe.Add(a, uint32(cT)+28)) = uint8(wv)
	*(*int32)(unsafe.Add(a, uint32(cT)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(cT)+20)) = gw
	*(*int32)(unsafe.Add(a, uint32(cT)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(cT)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(wv)
	goto d7
r9:
	U3 = *(*int32)(unsafe.Add(a, uint32(X)+44))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = U3
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = wx
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	goto aB
rX:
	wJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741824 <= wJ {
		goto sa
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = wJ + 1
sa:
	wK = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 4652
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = wK
	Fn9083(m, b+248, wj, b+200, b+196, l4, gr, kV, b+184)
	a = m.M
	Vl = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Vl != -1 {
		Vm = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = Vm
		alc = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = alc
		Fn8954(m, b+392)
		a = m.M
		goto w
	}
	gy = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = wK
	if gy == 0 {
		N = aj
		Y = au
		Z = bE
		goto f
	}
	wL = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < wL {
		N = aj
		Y = au
		Z = bE
		goto f
	}
	wM = wL + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = wM
	if wM != 0 {
		N = aj
		Y = au
		Z = bE
		goto f
	}
	Fn2144(m, gy)
	a = m.M
	N = aj
	Y = au
	Z = bE
	goto f
rV:
	gz = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	gA = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	alf = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = alf
	if gA == 0 {
		goto aC
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < w9 {
		goto aC
	}
	xa = w9 + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = xa
	if xa != 0 {
		goto aC
	}
	Fn2144(m, gA)
	a = m.M
aC:
	if gz == 0 {
		goto aD
	}
	xb = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < xb {
		goto aD
	}
	xc = xb + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = xc
	if xc != 0 {
		goto aD
	}
	Fn2144(m, gz)
	a = m.M
aD:
	gB = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = wP
	if gB == 0 {
		N = H
		Y = bF
		Z = bG
		goto f
	}
	xd = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < xd {
		N = H
		Y = bF
		Z = bG
		goto f
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = xe
	if xe != 0 {
		N = H
		Y = bF
		Z = bG
		goto f
	}
	Fn2144(m, gB)
	a = m.M
	N = H
	Y = bF
	Z = bG
	goto f
rI:
	VG = 0
	VH = *(*int32)(unsafe.Add(a, _consts[3]))
	if VG < VH {
		goto sb
	}
	Fn8601(m, H)
	a = m.M
aE:
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	w5 = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < w5 {
		goto d8
	}
	w6 = w5 + -1
	*(*int32)(unsafe.Add(a, uint32(k3))) = w6
	if w6 != 0 {
		goto d8
	}
	Fn2144(m, k3)
	a = m.M
d8:
	w7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w7 {
		eg = bF
		cW = bG
		goto k
	}
	w8 = w7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w8
	if w8 == 0 {
		xl = bF
		xm = bG
		goto d3
	}
	eg = bF
	cW = bG
	goto k
rK:
	wS = wR
	goto rL
rM:
	wT = Vp
	goto rN
rO:
	wU = wS
	goto rP
rT:
	Fn9144(m, 19580588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
rR:
	Fn8672(m, 19779544, 40, 19580748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
sb:
	w3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < w3 {
		goto aE
	}
	w4 = w3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = w4
	if w4 != 0 {
		goto aE
	}
	Fn2144(m, H)
	a = m.M
	goto aE
rF:
	xf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < xf {
		goto aA
	}
	xg = xf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = xg
	if xg != 0 {
		goto aA
	}
	Fn2144(m, N)
	a = m.M
	goto aA
bQ:
	V5 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	V6 = int32(*(*uint8)(unsafe.Add(a, uint32(V5)+87)))
	if V6&4 != 0 {
		goto sc
	}
	V7 = 0
	eh = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741824 <= eh {
		cZ = V7
		goto l
	}
	V8 = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = eh + 1
	if eh == 1073741823 {
		cZ = V8
		goto l
	}
	xr = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = eh
	if eh != 0 {
		cZ = xr
		goto l
	}
	Fn2144(m, 20216096)
	a = m.M
	cZ = xr
l:
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = cZ
	k7 = 0
	goto bR
iW:
	Fn8570(m, gC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iT:
	if xp == 1 {
		goto bQ
	}
	xq = 0
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = xq
	k7 = xq
	goto bR
iU:
	Fn8566(m, cY+8)
	a = m.M
	goto iX
sc:
	xs = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < xs {
		cZ = aS
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = xs + 1
	cZ = aS
	goto l
iY:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if aT == 0 {
		goto sd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aT
	Wb = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	Fn9077(m, b+248, l3, 1, Wb)
	a = m.M
	HD = *(*int64)(unsafe.Add(a, uint32(b)+252))
	xt = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if xt != -1 {
		k9 = xt
		nn = HD
		goto d9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = HD
	Fn9090(m, b+248, c+4, b+232, l4, b+64)
	a = m.M
	Wc = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Wc != 1 {
		goto se
	}
	alt = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = alt
	alu = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = alu
	alv = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = alv
	alw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = alw
	Fn8999(m, b+392, b+432)
	a = m.M
	alx = *(*int64)(unsafe.Add(a, uint32(b)+396))
	Wd = *(*int32)(unsafe.Add(a, uint32(b)+392))
	k9 = Wd
	nn = alx
d9:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nn
	*(*int32)(unsafe.Add(a, uint32(l0))) = k9
	xE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < xE {
		goto a
	}
	xF = xE + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = xF
	if xF != 0 {
		goto a
	}
sf:
	Fn2144(m, aT)
	a = m.M
	goto a
se:
	xB = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if xB == -1 {
		goto sg
	}
	alz = *(*int64)(unsafe.Add(a, uint32(b)+256))
	k9 = xB
	nn = alz
	goto d9
sd:
	k8 = b + 248
	We = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Wf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Wg = m.G0
	bJ = Wg - 16
	m.G0 = bJ
	if aS == 20198636 {
		goto sh
	}
	Wh = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Wh&255 != 0 {
		goto si
	}
	Wi = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if Wi != 0 {
		goto sj
	}
	xu = 0
sk:
	Fn8970(m, l4+144, xu, We, Wf, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k8))) = -1
ea:
	m.G0 = bJ + 16
	Wj = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Wj == -1 {
		goto sl
	}
	Wk = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Wk
	aly = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aly
	goto a
sh:
	*(*int32)(unsafe.Add(a, uint32(k8))) = -1
	goto ea
si:
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bJ)
	Fn8591(m, k8, 16780778, bJ+8)
	a = m.M
	goto ea
sj:
	xu = l4 + 212
	goto sk
sl:
	Wl = m.G0
	gE = Wl - 16
	m.G0 = gE
	xv = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Wm = *(*int32)(unsafe.Add(a, uint32(l2)))
	c0 = *(*int32)(unsafe.Add(a, uint32(Wm)+4))
	xw = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < xw {
		goto sm
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = xw + 1
sm:
	*(*int32)(unsafe.Add(a, uint32(gE)+12)) = c0
	Wn = Fn8694(m, xv, l2, gE+12)
	a = m.M
	xx = Wn & 255
	if xx != 39 {
		xy = xx
		goto sn
	}
	Wo = Fn8695(m, xv, l2)
	a = m.M
	xy = Wo & 255
sn:
	xz = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < xz {
		goto eb
	}
	xA = xz + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = xA
	if xA != 0 {
		goto eb
	}
	Fn2144(m, c0)
	a = m.M
eb:
	Fn9074(m, l0, xy, l2, l3, l4)
	a = m.M
	m.G0 = gE + 16
	goto a
sg:
	alA = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = alA
	Fn9079(m, l0, b+248)
	a = m.M
	xC = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < xC {
		goto a
	}
	xD = xC + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = xD
	if xD != 0 {
		goto a
	}
	goto sf
iR:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto iS
iN:
	WI = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = WI
	alF = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = alF
	x2 = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < x2 {
		goto a
	}
	x3 = x2 + -1
	*(*int32)(unsafe.Add(a, _consts[13])) = x3
	if x3 != 0 {
		goto a
	}
	Fn2144(m, 20158236)
	a = m.M
	goto a
bM:
	xZ = b + 432
	WB = m.G0
	d = WB - 80
	m.G0 = d
	HO = Fn973(m, ei)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = HO
	apk = Fn975(m, ei)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = apk
	HE = base.I64_extend_i32_u(int32(4649)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = HE | base.I64_extend_i32_u(d+16)
	Fn8591(m, d+24, 16897629, d+56)
	a = m.M
	if base.F64_eq(HO, float64(0)) != 0 {
		goto so
	}
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 1
	ns = *(*float64)(unsafe.Add(a, uint32(d)+16))
	if base.F64_ne(ns, ns) != 0 {
		goto sp
	}
	if base.I64_reinterpret_f64(ns) < 0 {
		goto sq
	}
sp:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 19630216
sq:
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = HE | base.I64_extend_i32_u(d+8)
	HF = 32
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = base.I64_extend_i32_u(int32(4631))<<(uint(HF)%64) | base.I64_extend_i32_u(d+24)
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = base.I64_extend_i32_u(int32(4606))<<(uint(HF)%64) | base.I64_extend_i32_u(d+36)
	Fn8591(m, d+44, 16777216, d+56)
	a = m.M
	WC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if WC == 0 {
		goto sr
	}
	WD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Fn12725(m, WD)
	a = m.M
sr:
	WE = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = WE
	alC = *(*int64)(unsafe.Add(a, uint32(d)+44))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = alC
so:
	WF = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(xZ)+8)) = WF
	alD = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(xZ))) = alD
	m.G0 = d + 80
	x0 = b + 248
	li = *(*int32)(unsafe.Add(a, uint32(b)+436))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if c2 != 0 {
		goto ss
	}
	Fn9094(m, x0, l3, 1, 0)
	a = m.M
st:
	x1 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if x1 == -1 {
		goto su
	}
	alE = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = alE
	*(*int32)(unsafe.Add(a, uint32(l0))) = x1
	WG = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if WG == 0 {
		goto a
	}
	Fn12726(m, li)
	a = m.M
	goto a
aF:
	lg = lf
	goto bN
iF:
	xL = 0
	xM = *(*int32)(unsafe.Add(a, uint32(lc+8)))
	if xM < 1 {
		lf = xL
		goto aF
	}
	le = lc + 16
	xN = xM
sv:
	Ws = *(*int32)(unsafe.Add(a, uint32(le)))
	if Ws == xJ {
		goto sw
	}
	xO = xN + -1
	if xO == 0 {
		lf = xL
		goto aF
	}
	le = le + 4
	xN = xO
	goto sv
sx:
	lf = 0
	goto aF
iH:
	xK = *(*int32)(unsafe.Add(a, uint32(ld+128)))
	if xK != 0 {
		ld = xK
		goto iG
	}
	goto sx
sw:
	lg = 1
	goto bN
iJ:
	*(*int32)(unsafe.Add(a, uint32(lh))) = -1
	goto bO
iK:
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(bK))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(bK)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bK)
	Fn8591(m, lh, 16780778, bK+8)
	a = m.M
	goto bO
iL:
	xQ = l4 + 212
	goto iM
ss:
	gH = Fn12722(m, c2)
	a = m.M
	if gH == 0 {
		goto sy
	}
	if c2 == 0 {
		goto sz
	}
	base.MemoryCopy(m, gH, li, c2)
sz:
	Fn9094(m, x0, l3, gH, c2)
	a = m.M
	Fn12725(m, gH)
	a = m.M
	goto st
sy:
	Fn8633(m, 1, c2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
su:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	WH = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if WH == 0 {
		goto a
	}
	Fn12726(m, li)
	a = m.M
	goto a
aG:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = no
	*(*int32)(unsafe.Add(a, uint32(l0))) = lk
	goto a
iC:
	WY = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = WY
	alN = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = alN
	yg = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < yg {
		goto a
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, _consts[12])) = yh
	if yh != 0 {
		goto a
	}
	Fn2144(m, 20216096)
	a = m.M
	goto a
iw:
	WV = *(*int32)(unsafe.Add(a, uint32(gI)+8))
	Fn9077(m, b+248, l3, 1, WV)
	a = m.M
	HG = *(*int64)(unsafe.Add(a, uint32(b)+252))
	ye = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ye != -1 {
		lk = ye
		no = HG
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = HG
	Fn9092(m, b+248, c+4, l2, l4, b+64)
	a = m.M
	WW = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if WW != 1 {
		goto sA
	}
	alG = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = alG
	alH = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = alH
	alI = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = alI
	alJ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = alJ
	Fn8999(m, b+392, b+432)
	a = m.M
	alK = *(*int64)(unsafe.Add(a, uint32(b)+396))
	WX = *(*int32)(unsafe.Add(a, uint32(b)+392))
	lk = WX
	no = alK
	goto aG
iy:
	*(*int32)(unsafe.Add(a, uint32(lj))) = -1
	goto bK
iz:
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(bL))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(bL)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bL)
	Fn8591(m, lj, 16780778, bL+8)
	a = m.M
	goto bK
iA:
	x5 = l4 + 212
	goto iB
sA:
	yf = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if yf != -1 {
		alL = *(*int64)(unsafe.Add(a, uint32(b)+256))
		lk = yf
		no = alL
		goto aG
	}
	alM = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = alM
	Fn9079(m, l0, b+248)
	a = m.M
	goto a
ao:
	Fn8672(m, 19631636, 43, 19581640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
sB:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
is:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ij:
	Fn8594(m, 19623988, 41, 19600292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ik:
	yi = c4 + 1
	goto il
ir:
	W4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	Fn8997(m, l0, W4+8, l2, l3, l4)
	a = m.M
	yr = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	W5 = yr - base.B2i32(yr != 0)
	*(*uint8)(unsafe.Add(a, uint32(l4)+136)) = uint8(W5)
	Fn8793(m, l4, yj, ym)
	a = m.M
	goto iu
io:
	ln = Fn12723(m, 8)
	a = m.M
	if ln == 0 {
		goto sB
	}
	*(*int32)(unsafe.Add(a, uint32(ln))) = 19581864
	lo = ln
	yp = 41
	goto it
im:
	yl = 0
	goto in
ip:
	ll = yn
	goto iq
ap:
	if C == -1 {
		goto ec
	}
	yx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = yx + -1
	if yx != 1 {
		goto ec
	}
	Fn12725(m, C)
	a = m.M
ec:
	goto a
iv:
	yu = C + 8
	yv = *(*int32)(unsafe.Add(a, uint32(yu)))
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	*(*int32)(unsafe.Add(a, uint32(yv))) = yw + -1
	if yw != 1 {
		goto ap
	}
	Fn8865(m, yu)
	a = m.M
	goto ap
ib:
	c6 = b + 248
	Xg = 20514008
	Xh = m.G0
	c7 = Xh - 16
	m.G0 = c7
	alQ = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(c7)+4)) = alQ
	Xi = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c7 + 15
	if Xi != 2 {
		goto sC
	}
	yF = 20514020
sD:
	m.G0 = c7 + 16
	Xk = *(*int32)(unsafe.Add(a, uint32(yF)))
	Xl = m.G0
	c8 = Xl - 48
	m.G0 = c8
	yG = Fn2167(m, gL, Xk)
	a = m.M
	if yG == 0 {
		goto sE
	}
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = yG
	yH = 0
sF:
	*(*int32)(unsafe.Add(a, uint32(c6))) = yH
	m.G0 = c8 + 48
	Xp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Xp != 0 {
		goto sG
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gP
	yI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if yI == 0 {
		goto sH
	}
	el = b + 64
	Xq = m.G0
	gQ = Xq - 16
	m.G0 = gQ
	Xr = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Xr != 0 {
		goto sI
	}
	Fn8997(m, l0, yI+8, el, l3, l4)
	a = m.M
sJ:
	m.G0 = gQ + 16
sK:
	yV = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < yV {
		goto a
	}
	yW = yV + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = yW
	if yW != 0 {
		goto a
	}
	Fn2144(m, gP)
	a = m.M
	goto a
ic:
	*(*int32)(unsafe.Add(a, uint32(lp))) = -1
	goto bJ
id:
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(bM))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(bM)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bM)
	Fn8591(m, lp, 16780778, bM+8)
	a = m.M
	goto bJ
ie:
	yy = l4 + 212
	goto ig
ih:
	Xc = m.G0
	gM = Xc - 16
	m.G0 = gM
	yz = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Xd = *(*int32)(unsafe.Add(a, uint32(l2)))
	c5 = *(*int32)(unsafe.Add(a, uint32(Xd)+4))
	yA = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < yA {
		goto sL
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = yA + 1
sL:
	*(*int32)(unsafe.Add(a, uint32(gM)+12)) = c5
	Xe = Fn8694(m, yz, l2, gM+12)
	a = m.M
	yB = Xe & 255
	if yB != 39 {
		yC = yB
		goto sM
	}
	Xf = Fn8695(m, yz, l2)
	a = m.M
	yC = Xf & 255
sM:
	yD = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < yD {
		goto ed
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = yE
	if yE != 0 {
		goto ed
	}
	Fn2144(m, c5)
	a = m.M
ed:
	Fn9074(m, l0, yC, l2, l3, l4)
	a = m.M
	m.G0 = gM + 16
	goto a
sC:
	Xj = Fn8648(m, 20514016, c7)
	a = m.M
	yF = Xj
	goto sD
sE:
	gN = Fn4125(m)
	a = m.M
	if gN == 0 {
		goto sN
	}
	Xm = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	Xn = *(*int32)(unsafe.Add(a, _consts[14]))
	if Xn == 2 {
		goto sO
	}
	Fn8564(m, c8+47)
	a = m.M
sO:
	Xo = *(*int32)(unsafe.Add(a, _consts[15]))
	if Xm == Xo {
		goto sP
	}
	Fn8565(m, c8+8, gN)
	a = m.M
sQ:
	gO = c8 + 8
	alR = *(*int64)(unsafe.Add(a, uint32(gO)+24))
	*(*int64)(unsafe.Add(a, uint32(c6)+32)) = alR
	alS = *(*int64)(unsafe.Add(a, uint32(gO)+16))
	*(*int64)(unsafe.Add(a, uint32(c6)+24)) = alS
	alT = *(*int64)(unsafe.Add(a, uint32(gO)+8))
	*(*int64)(unsafe.Add(a, uint32(c6)+16)) = alT
	alU = *(*int64)(unsafe.Add(a, uint32(gO)))
	*(*int64)(unsafe.Add(a, uint32(c6)+8)) = alU
	yH = 1
	goto sF
sP:
	Fn8570(m, gN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
sN:
	Fn8566(m, c8+8)
	a = m.M
	goto sQ
sG:
	alV = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = alV
	alW = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = alW
	alX = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = alX
	alY = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = alY
	Fn8999(m, b+392, b+432)
	a = m.M
	alZ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	Xz = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Xz
	*(*int64)(unsafe.Add(a, uint32(l0))) = alZ
	goto a
sH:
	gR = b + 64
	Xv = m.G0
	gS = Xv - 16
	m.G0 = gS
	yP = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Xw = *(*int32)(unsafe.Add(a, uint32(gR)))
	da = *(*int32)(unsafe.Add(a, uint32(Xw)+4))
	yQ = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < yQ {
		goto sR
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = yQ + 1
sR:
	*(*int32)(unsafe.Add(a, uint32(gS)+12)) = da
	Xx = Fn8694(m, yP, gR, gS+12)
	a = m.M
	yR = Xx & 255
	if yR != 39 {
		yS = yR
		goto sS
	}
	Xy = Fn8695(m, yP, gR)
	a = m.M
	yS = Xy & 255
sS:
	yT = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < yT {
		goto ee
	}
	yU = yT + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = yU
	if yU != 0 {
		goto ee
	}
	Fn2144(m, da)
	a = m.M
ee:
	Fn9074(m, l0, yS, gR, l3, l4)
	a = m.M
	m.G0 = gS + 16
	goto sK
sI:
	yJ = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Xs = *(*int32)(unsafe.Add(a, uint32(el)))
	c9 = *(*int32)(unsafe.Add(a, uint32(Xs)+4))
	yK = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < yK {
		goto sT
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = yK + 1
sT:
	*(*int32)(unsafe.Add(a, uint32(gQ)+12)) = c9
	Xt = Fn8694(m, yJ, el, gQ+12)
	a = m.M
	yL = Xt & 255
	if yL != 39 {
		yM = yL
		goto sU
	}
	Xu = Fn8695(m, yJ, el)
	a = m.M
	yM = Xu & 255
sU:
	yN = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < yN {
		goto ef
	}
	yO = yN + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = yO
	if yO != 0 {
		goto ef
	}
	Fn2144(m, c9)
	a = m.M
ef:
	Fn9074(m, l0, yM, el, l3, l4)
	a = m.M
	goto sJ
ia:
	Fn8571(m, 1, 38)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
sV:
	amd = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = amd
	ame = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ame
	amf = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = amf
	amg = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = amg
	Fn8999(m, b+248, b+432)
	a = m.M
	amh = *(*int64)(unsafe.Add(a, uint32(b)+248))
	XZ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = XZ
	*(*int64)(unsafe.Add(a, uint32(l0))) = amh
	goto a
h4:
	av = b + 248
	XF = 20539396
	yY = b + 432
	XG = 0
	XH = m.G0
	I = XH - 64
	m.G0 = I
	yZ = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = XG
	y0 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = y0
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = yZ
	al6 = *(*int64)(unsafe.Add(a, uint32(yY)))
	*(*int64)(unsafe.Add(a, uint32(I))) = al6
	XI = *(*int32)(unsafe.Add(a, uint32(yY)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = XI
	y1 = 20539400
	XJ = *(*int32)(unsafe.Add(a, _consts[6]))
	if XJ != 2 {
		goto sW
	}
	y2 = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = y2
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = y1
	Fn4273(m, y0)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[3])) = yZ
	XK = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if XK == y2 {
		goto aH
	}
	Fn8563(m)
	a = m.M
aH:
	m.G0 = I + 64
	XM = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if XM != 0 {
		goto sV
	}
	XN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	y5 = XN
	goto h5
sW:
	Fn8982(m, I+24, XF, I)
	a = m.M
	al7 = *(*int64)(unsafe.Add(a, uint32(I)+24))
	if al7 == 1 {
		al8 = *(*int64)(unsafe.Add(a, uint32(I)+56))
		*(*int64)(unsafe.Add(a, uint32(av)+32)) = al8
		al9 = *(*int64)(unsafe.Add(a, uint32(I)+48))
		*(*int64)(unsafe.Add(a, uint32(av)+24)) = al9
		ama = *(*int64)(unsafe.Add(a, uint32(I)+40))
		*(*int64)(unsafe.Add(a, uint32(av)+16)) = ama
		amb = *(*int64)(unsafe.Add(a, uint32(I)+32))
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = amb
		*(*int32)(unsafe.Add(a, uint32(av))) = 1
		goto aH
	}
	y3 = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = y3
	XL = *(*int32)(unsafe.Add(a, _consts[38]))
	if XL != 0 {
		goto sX
	}
	y4 = y3
sY:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = y4
	goto aH
sX:
	y4 = y1
	goto sY
h7:
	XU = m.G0
	gU = XU - 16
	m.G0 = gU
	XV = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if XV != 0 {
		goto sZ
	}
	Fn8997(m, l0, y6+8, l2, l3, l4)
	a = m.M
s0:
	m.G0 = gU + 16
	goto a
h8:
	Fn8633(m, 1, em)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
sZ:
	y7 = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	XW = *(*int32)(unsafe.Add(a, uint32(l2)))
	db = *(*int32)(unsafe.Add(a, uint32(XW)+4))
	y8 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < y8 {
		goto s1
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = y8 + 1
s1:
	*(*int32)(unsafe.Add(a, uint32(gU)+12)) = db
	XX = Fn8694(m, y7, l2, gU+12)
	a = m.M
	y9 = XX & 255
	if y9 != 39 {
		za = y9
		goto s2
	}
	XY = Fn8695(m, y7, l2)
	a = m.M
	za = XY & 255
s2:
	zb = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < zb {
		goto eg
	}
	zc = zb + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = zc
	if zc != 0 {
		goto eg
	}
	Fn2144(m, db)
	a = m.M
eg:
	Fn9074(m, l0, za, l2, l3, l4)
	a = m.M
	goto s0
h3:
	X2 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	switch X2 {
	default:
	case 1:
		goto s3
	case 2:
		goto s4
	case 3:
		goto s5
	}
	np = *(*int64)(unsafe.Add(a, uint32(b)+264))
	X3 = m.G0
	aU = X3 - 48
	m.G0 = aU
	HH = np >> 63
	nq = np ^ HH - HH
	if uint64(nq) < 10000 {
		lv = 20
		iJ = nq
		goto s6
	}
	lu = 20
	iI = nq
s7:
	zd = aU + 8 + lu
	ze = -4
	HI = 10000
	nr = base.I64_div_u_s(iI, HI)
	zf = base.I32_wrap_i64(iI - nr*HI)
	zg = 65535
	zh = 100
	zi = base.I32_div_u_s(zf&zg, zh)
	zj = 1
	X4 = int32(*(*uint16)(unsafe.Add(a, uint32(zi<<(uint(zj)%32))+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(zd+ze))) = uint16(X4)
	X5 = int32(*(*uint16)(unsafe.Add(a, uint32((zf-zi*zh)&zg<<(uint(zj)%32))+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(zd+-2))) = uint16(X5)
	zk = lu + ze
	if 99999999 < uint64(iI) {
		lu = zk
		iI = nr
		goto s7
	}
	lv = zk
	iJ = nr
s6:
	if 99 < uint64(iJ) {
		goto s8
	}
	lw = lv
	gV = base.I32_wrap_i64(iJ)
s9:
	if uint32(gV) < 10 {
		goto ta
	}
	zq = lw + -2
	X7 = int32(*(*uint16)(unsafe.Add(a, uint32(gV<<1)+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(aU+8+zq))) = uint16(X7)
	lx = zq
tb:
	if -1 < np {
		gW = lx
		goto tc
	}
	zs = lx + -1
	X9 = 45
	*(*uint8)(unsafe.Add(a, uint32(aU+8+zs))) = uint8(X9)
	gW = zs
tc:
	en = 20 - gW
	Ya = *(*int32)(unsafe.Add(a, uint32(l3)))
	gX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(en) <= uint32(Ya-gX) {
		goto td
	}
	zt = 1
	Fn8631(m, l3, gX, en, zt, zt)
	a = m.M
	Yb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gY = Yb
te:
	if en == 0 {
		ly = gY
		goto eh
	}
	Yc = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, Yc+gY, aU+8+gW, en)
	ly = gY
eh:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ly + en
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = aU + 48
	goto a
s5:
	lz = b + 248
	Yj = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Yk = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Yl = m.G0
	bO = Yl - 16
	m.G0 = bO
	if lt == 20198636 {
		goto tf
	}
	Ym = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Ym&255 != 0 {
		goto tg
	}
	Yn = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if Yn != 0 {
		goto th
	}
	zD = 0
ti:
	Fn8970(m, l4+144, zD, Yj, Yk, lt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lz))) = -1
ei:
	m.G0 = bO + 16
	Yo = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Yo == -1 {
		goto tj
	}
	Yp = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Yp
	amo = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = amo
	goto a
s4:
	Yf = m.G0
	g0 = Yf - 16
	m.G0 = g0
	zx = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Yg = *(*int32)(unsafe.Add(a, uint32(l2)))
	dc = *(*int32)(unsafe.Add(a, uint32(Yg)+4))
	zy = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < zy {
		goto tk
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = zy + 1
tk:
	*(*int32)(unsafe.Add(a, uint32(g0)+12)) = dc
	Yh = Fn8694(m, zx, l2, g0+12)
	a = m.M
	zz = Yh & 255
	if zz != 39 {
		zA = zz
		goto tl
	}
	Yi = Fn8695(m, zx, l2)
	a = m.M
	zA = Yi & 255
tl:
	zB = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < zB {
		goto ej
	}
	zC = zB + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = zC
	if zC != 0 {
		goto ej
	}
	Fn2144(m, dc)
	a = m.M
ej:
	Fn9074(m, l0, zA, l2, l3, l4)
	a = m.M
	m.G0 = g0 + 16
	goto a
s3:
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fn8802(m, b+248, gZ)
	a = m.M
	Yd = *(*int32)(unsafe.Add(a, uint32(b)+248))
	zu = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Ye = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Fn9094(m, l0, l3, zu, Ye)
	a = m.M
	if !(Yd < 1) {
		Fn12726(m, zu)
		a = m.M
	}
	zv = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < zv {
		goto a
	}
	zw = zv + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = zw
	if zw != 0 {
		goto a
	}
	Fn2144(m, gZ)
	a = m.M
	goto a
s8:
	zl = lv + -2
	zm = base.I32_wrap_i64(iJ)
	zn = 65535
	zo = 100
	zp = base.I32_div_u_s(zm&zn, zo)
	X6 = int32(*(*uint16)(unsafe.Add(a, uint32((zm-zp*zo)&zn<<1)+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(aU+8+zl))) = uint16(X6)
	lw = zl
	gV = zp
	goto s9
ta:
	zr = lw + -1
	X8 = gV | 48
	*(*uint8)(unsafe.Add(a, uint32(aU+8+zr))) = uint8(X8)
	lx = zr
	goto tb
td:
	if gW == 20 {
		ly = gX
		goto eh
	}
	gY = gX
	goto te
tf:
	*(*int32)(unsafe.Add(a, uint32(lz))) = -1
	goto ei
tg:
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(bO))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(bO)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bO)
	Fn8591(m, lz, 16780778, bO+8)
	a = m.M
	goto ei
th:
	zD = l4 + 212
	goto ti
tj:
	Yq = m.G0
	g1 = Yq - 16
	m.G0 = g1
	zE = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Yr = *(*int32)(unsafe.Add(a, uint32(l2)))
	dd = *(*int32)(unsafe.Add(a, uint32(Yr)+4))
	zF = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < zF {
		goto tm
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = zF + 1
tm:
	*(*int32)(unsafe.Add(a, uint32(g1)+12)) = dd
	Ys = Fn8694(m, zE, l2, g1+12)
	a = m.M
	zG = Ys & 255
	if zG != 39 {
		zH = zG
		goto tn
	}
	Yt = Fn8695(m, zE, l2)
	a = m.M
	zH = Yt & 255
tn:
	zI = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < zI {
		goto ek
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = zJ
	if zJ != 0 {
		goto ek
	}
	Fn2144(m, dd)
	a = m.M
ek:
	Fn9074(m, l0, zH, l2, l3, l4)
	a = m.M
	m.G0 = g1 + 16
	goto a
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = l7
	am2 = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am2
	hh = b + 432
	aav = m.G0
	hi = aav - 16
	m.G0 = hi
	Bp = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	aaw = *(*int32)(unsafe.Add(a, uint32(hh)))
	dr = *(*int32)(unsafe.Add(a, uint32(aaw)+4))
	Bq = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < Bq {
		goto to
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = Bq + 1
to:
	*(*int32)(unsafe.Add(a, uint32(hi)+12)) = dr
	aax = Fn8694(m, Bp, hh, hi+12)
	a = m.M
	Br = aax & 255
	if Br != 39 {
		Bs = Br
		goto tp
	}
	aay = Fn8695(m, Bp, hh)
	a = m.M
	Bs = aay & 255
tp:
	Bt = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < Bt {
		goto el
	}
	Bu = Bt + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = Bu
	if Bu != 0 {
		goto el
	}
	Fn2144(m, dr)
	a = m.M
el:
	Fn9074(m, l0, Bs, hh, l3, l4)
	a = m.M
	m.G0 = hi + 16
	Fn8743(m, b+248)
	a = m.M
	aaz = 0
	hj = *(*int32)(unsafe.Add(a, uint32(b+432)))
	aaA = *(*int32)(unsafe.Add(a, _consts[3]))
	if aaz < aaA {
		goto tq
	}
	Fn8601(m, hj)
	a = m.M
tr:
	goto a
i:
	aan = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if aan == 0 {
		goto m
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+456))
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if l6 == 0 {
		goto ts
	}
	Bg = *(*int32)(unsafe.Add(a, uint32(dp)))
	if Bg == 0 {
		goto tt
	}
	m.T0[Bg].(func(*base.Module, int32))(m, l6)
	a = m.M
tt:
	aao = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if aao != 0 {
		Fn12726(m, l6)
		a = m.M
	}
m:
	if bS != 0 {
		l7 = bS
		goto aI
	}
	aar = m.G0
	hg = aar - 16
	m.G0 = hg
	Bj = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	aas = *(*int32)(unsafe.Add(a, uint32(l2)))
	dq = *(*int32)(unsafe.Add(a, uint32(aas)+4))
	Bk = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < Bk {
		goto tu
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = Bk + 1
tu:
	*(*int32)(unsafe.Add(a, uint32(hg)+12)) = dq
	aat = Fn8694(m, Bj, l2, hg+12)
	a = m.M
	Bl = aat & 255
	if Bl != 39 {
		Bm = Bl
		goto tv
	}
	aau = Fn8695(m, Bj, l2)
	a = m.M
	Bm = aau & 255
tv:
	Bn = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < Bn {
		goto em
	}
	Bo = Bn + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = Bo
	if Bo != 0 {
		goto em
	}
	Fn2144(m, dq)
	a = m.M
em:
	Fn9074(m, l0, Bm, l2, l3, l4)
	a = m.M
	m.G0 = hg + 16
	goto a
tw:
	hb = b + 432
	ZG = int32(*(*uint8)(unsafe.Add(a, uint32(hb)+28)))
	if ZG == 3 {
		goto tx
	}
	ZH = Fn8991(m, hb)
	a = m.M
	lO = ZH
ty:
	ZK = *(*int32)(unsafe.Add(a, uint32(lO)))
	ZL = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if ZL == 3 {
		AO = 20514912
		goto tz
	}
	ZM = m.G0
	AN = 16
	dj = ZM - AN
	m.G0 = dj
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = 19606848
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(dj)+12)) = 0
	Fn8573(m, b+248, 20514872, 4618, 19579947, 36, dj+4)
	a = m.M
	m.G0 = dj + AN
	ZN = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ZN != 0 {
		goto tA
	}
	ZO = *(*int32)(unsafe.Add(a, uint32(b)+252))
	AO = ZO
tz:
	lP = *(*int32)(unsafe.Add(a, uint32(ZK)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(AO)))
	if lP == hc {
		goto en
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(lP+172)))
	if lQ != 0 {
		goto tB
	}
	lR = lP
tC:
	if lR != hc {
		goto tD
	}
	lU = 1
eo:
	if lU != 0 {
		goto en
	}
	ZQ = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if ZQ == 3 {
		AV = 20514912
		goto tE
	}
	ZR = m.G0
	AU = 16
	dk = ZR - AU
	m.G0 = dk
	*(*int32)(unsafe.Add(a, uint32(dk)+8)) = 19606848
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(dk)+12)) = 0
	Fn8573(m, b+248, 20514872, 4618, 19579947, 36, dk+4)
	a = m.M
	m.G0 = dk + AU
	ZS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ZS != 0 {
		goto tF
	}
	ZT = *(*int32)(unsafe.Add(a, uint32(b)+252))
	AV = ZT
tE:
	hd = *(*int32)(unsafe.Add(a, uint32(AV)))
	eq = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < eq {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(hd))) = eq + 1
	if eq == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(hd))) = eq
	if eq != 0 {
		goto aJ
	}
	Fn2144(m, hd)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b + 216
	ZU = Fn8814(m, b+432, b+232)
	a = m.M
	if ZU != 0 {
		goto tG
	}
	amT = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = amT
	AW = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = AW
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = 0
	AX = -1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = AX
	if AW == AX {
		goto tH
	}
	AY = 0
tI:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = AY
	ZV = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+156)))
	if ZV != 0 {
		goto tJ
	}
	al = b + 248
	AZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if AZ == 2 {
		goto aK
	}
	if AZ != 0 {
		goto tK
	}
	ZW = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if ZW == 0 {
		goto aK
	}
	ZX = *(*int32)(unsafe.Add(a, uint32(al)+8))
	A6 = ZX
tL:
	Fn12725(m, A6)
	a = m.M
aK:
	er = *(*int32)(unsafe.Add(a, uint32(al)+28))
	if er == 0 {
		goto F
	}
	Z1 = 0
	Z2 = *(*int32)(unsafe.Add(a, _consts[3]))
	if Z1 < Z2 {
		goto tM
	}
	Fn8601(m, er)
	a = m.M
F:
	Z3 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if Z3 < 1 {
		goto tN
	}
	Z4 = *(*int32)(unsafe.Add(a, uint32(al)+20))
	Fn12725(m, Z4)
	a = m.M
tN:
	es = *(*int32)(unsafe.Add(a, uint32(al)+32))
	if es == 0 {
		goto G
	}
	Z5 = 0
	Z6 = *(*int32)(unsafe.Add(a, _consts[3]))
	if Z5 < Z6 {
		goto tO
	}
	Fn8601(m, es)
	a = m.M
tP:
	bS = 0
	goto i
ep:
	Zj = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Zj == 0 {
		goto tQ
	}
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(eo)
	amF = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = amF
	amG = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = amG
	amH = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = amH
	amI = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = amI
	if eo != 0 {
		goto eq
	}
	Zk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Zl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lK = Zl
	lL = Zk << 2
tR:
	if lL == 0 {
		goto tS
	}
	Zm = *(*int32)(unsafe.Add(a, uint32(lK)))
	Zn = Fn8932(m, Zm+8)
	a = m.M
	if Zn == 0 {
		lK = lK + 4
		lL = lL + -4
		goto tR
	}
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Zo = *(*int32)(unsafe.Add(a, uint32(zO)))
	Zp = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(Zp)
	Zq = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Zq != 0 {
		goto tT
	}
	Fn8828(m, b+248, Zo+8, l2, l4)
	a = m.M
tU:
	Zw = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Zw != 0 {
		goto tV
	}
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(lM)
	Zx = *(*int32)(unsafe.Add(a, uint32(b)+252))
	bS = Zx
	goto i
tW:
	Ay = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	dh = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	Az = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < Az {
		goto tX
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = Az + 1
tX:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dh
	Zh = Fn8694(m, Ay, l2, b+232)
	a = m.M
	AA = Zh & 255
	if AA != 39 {
		AB = AA
		goto tY
	}
	Zi = Fn8695(m, Ay, l2)
	a = m.M
	AB = Zi & 255
tY:
	AC = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < AC {
		goto er
	}
	AD = AC + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = AD
	if AD != 0 {
		goto er
	}
	Fn2144(m, dh)
	a = m.M
er:
	Fn8696(m, b+248, AB, l2, l4)
	a = m.M
	goto ep
tZ:
	Zg = m.G0
	aW = Zg - 32
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = zN
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = lA
	HJ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aW)+24)) = HJ | base.I64_extend_i32_u(aW+8)
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = HJ | base.I64_extend_i32_u(aW+12)
	Fn8594(m, 16778292, aW+16, 19577296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	zV = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if zV != 0 {
		g2 = zV
		goto t0
	}
	YB = m.G0
	J = YB - 48
	m.G0 = J
	lB = Fn12722(m, 114)
	a = m.M
	if lB == 0 {
		goto t1
	}
	base.MemoryCopy(m, lB, int32(19599656), int32(114))
	zW = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < zW {
		goto t2
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = zW + 1
t2:
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = lB
	*(*int64)(unsafe.Add(a, uint32(J)+12)) = 489626271744
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = bP
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = -4294967182
	YC = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+156)))
	if YC != 0 {
		goto t3
	}
	Fn8798(m, J+12)
	a = m.M
t4:
	m.G0 = J + 48
	YG = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	g2 = YG
t0:
	lD = g2 & 255
	zX = 1
	if uint32(zX) < uint32(lD) {
		goto t5
	}
	zY = zX
t6:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(zY)
	lE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = lE
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = lE
	zZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if zZ == lE {
		goto t7
	}
	YH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aV = b + 400
	lF = YH
	z0 = zZ << 2
t8:
	YI = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if YI != 0 {
		goto t9
	}
	YJ = *(*int32)(unsafe.Add(a, uint32(lF)))
	Fn8828(m, b+392, YJ+8, l2, l4)
	a = m.M
ua:
	YM = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if YM == 0 {
		goto ub
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if uint32(g3) < 5 {
		goto uc
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if z7 != g3 {
		z8 = z7
		goto ud
	}
	Fn8934(m, b+248)
	a = m.M
	YN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	z8 = YN
ud:
	YO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	g4 = YO + z8<<5
	amx = *(*int64)(unsafe.Add(a, uint32(aV)+24))
	*(*int64)(unsafe.Add(a, uint32(g4)+24)) = amx
	amy = *(*int64)(unsafe.Add(a, uint32(aV)+16))
	*(*int64)(unsafe.Add(a, uint32(g4)+16)) = amy
	amz = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	*(*int64)(unsafe.Add(a, uint32(g4)+8)) = amz
	amA = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(g4))) = amA
	YP = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = YP + 1
ue:
	Ab = z0 + -4
	if Ab != 0 {
		lF = lF + 4
		z0 = Ab
		goto t8
	}
t7:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(g2)
	if lD == 0 {
		goto uf
	}
	YT = *(*int32)(unsafe.Add(a, uint32(b)+256))
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	YU = base.B2i32(4 < uint32(g6))
	if 4 < uint32(g6) {
		goto ug
	}
	Ac = b + 256
uh:
	YV = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if 4 < uint32(g6) {
		goto ui
	}
	Ad = g6
uj:
	Fn8935(m, b+72, Ac, Ad)
	a = m.M
	Fn8936(m, b+248)
	a = m.M
	goto y
h1:
	zM = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if zM == 0 {
		goto uk
	}
	lA = *(*int32)(unsafe.Add(a, uint32(zM)))
	zN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(zN) <= uint32(lA) {
		goto tZ
	}
	Yy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	zO = Yy + lA<<2
	zP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < zP {
		goto es
	}
	zQ = zP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = zQ
	if zQ != 0 {
		goto es
	}
	Fn2144(m, aa)
	a = m.M
es:
	Yz = *(*int32)(unsafe.Add(a, uint32(zO)))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	zR = 1
	if uint32(zR) < uint32(eo) {
		goto ul
	}
	zS = zR
um:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(zS)
	YA = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if YA != 0 {
		goto tW
	}
	Fn8828(m, b+248, Yz+8, l2, l4)
	a = m.M
	goto ep
uk:
	zT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < zT {
		goto x
	}
	zU = zT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = zU
	if zU != 0 {
		goto x
	}
	Fn2144(m, aa)
	a = m.M
	goto x
ul:
	zS = eo
	goto um
t1:
	Fn8633(m, 1, 114)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t3:
	lC = *(*int32)(unsafe.Add(a, uint32(l4)+152))
	YD = *(*int32)(unsafe.Add(a, uint32(l4)+144))
	if lC != YD {
		goto un
	}
	Fn8926(m, l4+144)
	a = m.M
un:
	*(*int32)(unsafe.Add(a, uint32(l4)+152)) = lC + 1
	YE = *(*int32)(unsafe.Add(a, uint32(l4)+148))
	ep = YE + lC*36
	amt = *(*int64)(unsafe.Add(a, uint32(J)+12))
	*(*int64)(unsafe.Add(a, uint32(ep))) = amt
	amu = *(*int64)(unsafe.Add(a, uint32(J)+20))
	*(*int64)(unsafe.Add(a, uint32(ep)+8)) = amu
	amv = *(*int64)(unsafe.Add(a, uint32(J)+28))
	*(*int64)(unsafe.Add(a, uint32(ep)+16)) = amv
	amw = *(*int64)(unsafe.Add(a, uint32(J)+36))
	*(*int64)(unsafe.Add(a, uint32(ep)+24)) = amw
	YF = *(*int32)(unsafe.Add(a, uint32(J)+44))
	*(*int32)(unsafe.Add(a, uint32(ep)+32)) = YF
	goto t4
t5:
	zY = lD
	goto t6
et:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(Ax)
	Fn8936(m, b+248)
	a = m.M
	l7 = Aw
	goto aI
ub:
	Zf = *(*int32)(unsafe.Add(a, uint32(b)+396))
	Aw = Zf
	Ax = g2
	goto et
t9:
	z1 = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	de = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	z2 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < z2 {
		goto uo
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = z2 + 1
uo:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = de
	YK = Fn8694(m, z1, l2, b+432)
	a = m.M
	z3 = YK & 255
	if z3 != 39 {
		z4 = z3
		goto up
	}
	YL = Fn8695(m, z1, l2)
	a = m.M
	z4 = YL & 255
up:
	z5 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < z5 {
		goto eu
	}
	z6 = z5 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = z6
	if z6 != 0 {
		goto eu
	}
	Fn2144(m, de)
	a = m.M
eu:
	Fn8696(m, b+392, z4, l2, l4)
	a = m.M
	goto ua
uc:
	if g3 != 4 {
		z9 = g3
		lG = b + 384
		Aa = b + 256
		goto uq
	}
	Fn8934(m, b+248)
	a = m.M
	YQ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	YR = *(*int32)(unsafe.Add(a, uint32(b)+256))
	z9 = YQ
	lG = b + 248 | 4
	Aa = YR
uq:
	g5 = Aa + z9<<5
	amB = *(*int64)(unsafe.Add(a, uint32(aV)+24))
	*(*int64)(unsafe.Add(a, uint32(g5)+24)) = amB
	amC = *(*int64)(unsafe.Add(a, uint32(aV)+16))
	*(*int64)(unsafe.Add(a, uint32(g5)+16)) = amC
	amD = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	*(*int64)(unsafe.Add(a, uint32(g5)+8)) = amD
	amE = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(g5))) = amE
	YS = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = YS + 1
	goto ue
uf:
	YW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	YX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lH = YW << 2
	lI = YX
ur:
	if lH == 0 {
		goto ev
	}
	YY = *(*int32)(unsafe.Add(a, uint32(lI)))
	YZ = Fn8932(m, YY+8)
	a = m.M
	if YZ == 0 {
		lH = lH + -4
		lI = lI + 4
		goto ur
	}
	Ae = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Y0 = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(Y0)
	Af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Af == 0 {
		goto ew
	}
	Y1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lJ = Y1
	Ag = Af << 2
us:
	Y2 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Y2 != 0 {
		goto ut
	}
	Y3 = *(*int32)(unsafe.Add(a, uint32(lJ)))
	Fn8828(m, b+432, Y3+8, l2, l4)
	a = m.M
uu:
	Y6 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if Y6 != 0 {
		goto uv
	}
	Y7 = *(*int32)(unsafe.Add(a, uint32(b)+436))
	Aw = Y7
	Ax = Ae
	goto et
ug:
	Ac = YT
	goto uh
ui:
	Ad = YV
	goto uj
ev:
	Y8 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Y9 = base.B2i32(4 < uint32(g7))
	if 4 < uint32(g7) {
		goto uw
	}
	Ao = b + 256
ux:
	Za = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if 4 < uint32(g7) {
		goto uy
	}
	Ap = g7
uz:
	Fn8938(m, l4, Ao, Ap)
	a = m.M
	Fn8936(m, b+248)
	a = m.M
	Zb = m.G0
	g8 = Zb - 16
	m.G0 = g8
	Aq = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Zc = *(*int32)(unsafe.Add(a, uint32(l2)))
	dg = *(*int32)(unsafe.Add(a, uint32(Zc)+4))
	Ar = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < Ar {
		goto uA
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = Ar + 1
uA:
	*(*int32)(unsafe.Add(a, uint32(g8)+12)) = dg
	Zd = Fn8694(m, Aq, l2, g8+12)
	a = m.M
	As = Zd & 255
	if As != 39 {
		At = As
		goto uB
	}
	Ze = Fn8695(m, Aq, l2)
	a = m.M
	At = Ze & 255
uB:
	Au = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < Au {
		goto ex
	}
	Av = Au + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = Av
	if Av != 0 {
		goto ex
	}
	Fn2144(m, dg)
	a = m.M
ex:
	Fn9074(m, l0, At, l2, l3, l4)
	a = m.M
	m.G0 = g8 + 16
	goto a
ew:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(Ae)
	goto ev
ut:
	Ah = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	df = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	Ai = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < Ai {
		goto uC
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = Ai + 1
uC:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = df
	Y4 = Fn8694(m, Ah, l2, b+232)
	a = m.M
	Aj = Y4 & 255
	if Aj != 39 {
		Ak = Aj
		goto uD
	}
	Y5 = Fn8695(m, Ah, l2)
	a = m.M
	Ak = Y5 & 255
uD:
	Al = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < Al {
		goto ey
	}
	Am = Al + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = Am
	if Am != 0 {
		goto ey
	}
	Fn2144(m, df)
	a = m.M
ey:
	Fn8696(m, b+432, Ak, l2, l4)
	a = m.M
	goto uu
uv:
	Fn8937(m, b+432)
	a = m.M
	An = Ag + -4
	if An != 0 {
		lJ = lJ + 4
		Ag = An
		goto us
	}
	goto ew
uw:
	Ao = Y8
	goto ux
uy:
	Ap = Za
	goto uz
eq:
	amJ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = amJ
	amK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = amK
	amL = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = amL
	amM = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = amM
	goto y
ez:
	if AK&255 == 0 {
		goto tw
	}
	goto eq
tQ:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(eo)
	Zy = *(*int32)(unsafe.Add(a, uint32(b)+252))
	l7 = Zy
	goto aI
tT:
	AE = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Zs = m.G0
	g9 = Zs - 16
	m.G0 = g9
	Zt = *(*int32)(unsafe.Add(a, uint32(l2)))
	di = *(*int32)(unsafe.Add(a, uint32(Zt)+4))
	AF = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < AF {
		goto uE
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = AF + 1
uE:
	*(*int32)(unsafe.Add(a, uint32(g9)+12)) = di
	Zu = Fn8694(m, AE, l2, g9+12)
	a = m.M
	AG = Zu & 255
	if AG != 39 {
		AH = AG
		goto uF
	}
	Zv = Fn8695(m, AE, l2)
	a = m.M
	AH = Zv & 255
uF:
	AI = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < AI {
		goto eA
	}
	AJ = AI + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = AJ
	if AJ != 0 {
		goto eA
	}
	Fn2144(m, di)
	a = m.M
eA:
	m.G0 = g9 + 16
	Fn8696(m, b+248, AH&255, l2, l4)
	a = m.M
	goto tU
tS:
	Zr = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	AK = Zr
	goto ez
tV:
	Fn8937(m, b+248)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(lM)
	AK = lM
	goto ez
uG:
	lN = b + 432
	ZC = m.G0
	ha = ZC - 16
	m.G0 = ha
	*(*int64)(unsafe.Add(a, uint32(ha)+8)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(lN)
	Fn8591(m, b+392, 16780778, ha+8)
	a = m.M
	ZD = *(*int32)(unsafe.Add(a, uint32(lN)))
	if ZD == 0 {
		goto uH
	}
	ZE = *(*int32)(unsafe.Add(a, uint32(lN)+4))
	Fn12725(m, ZE)
	a = m.M
uH:
	m.G0 = ha + 16
	ZF = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ZF
	amS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0))) = amS
	Fn9035(m, b+248)
	a = m.M
	goto a
h2:
	ZB = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(AL)+8)) = ZB
	amR = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(AL))) = amR
	m.G0 = O + 32
	goto uG
tx:
	ZI = *(*int32)(unsafe.Add(a, uint32(hb)+16))
	if ZI != 1 {
		goto uI
	}
	ZJ = *(*int32)(unsafe.Add(a, uint32(hb)+20))
	if ZJ == 0 {
		lO = b + 456
		goto ty
	}
uI:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
tG:
	aam = m.G0
	am = aam - 32
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(am))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = b + 479
	HK = 32
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(HK)%64) | base.I64_extend_i32_u(am+8)
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(HK)%64) | base.I64_extend_i32_u(am)
	Fn8594(m, 16780435, am+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
tF:
	aal = m.G0
	do = aal - 16
	m.G0 = do
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = 36
	*(*int32)(unsafe.Add(a, uint32(do))) = 19579947
	Fn11408(m, b+256)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(do)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(do)
	Fn8594(m, 16963262, do+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
tA:
	aak = m.G0
	dn = aak - 16
	m.G0 = dn
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = 36
	*(*int32)(unsafe.Add(a, uint32(dn))) = 19579947
	Fn11408(m, b+256)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(dn)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(dn)
	Fn8594(m, 16963262, dn+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
en:
	dl = l4 + 144
	dm = *(*int32)(unsafe.Add(a, uint32(lO)))
	Bd = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < Bd {
		goto uJ
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = Bd + 1
uJ:
	bR = b + 248
	Fn8902(m, bR, dm+36)
	a = m.M
	aag = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+12)))
	if aag != 0 {
		goto uK
	}
	Fn8798(m, bR)
	a = m.M
uL:
	l5 = 0
	Be = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < Be {
		bS = l5
		goto i
	}
	Bf = Be + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = Bf
	if Bf != 0 {
		bS = l5
		goto i
	}
	Fn2144(m, dm)
	a = m.M
	bS = l5
	goto i
aL:
	lU = lT
	goto eo
tB:
	AQ = 0
	AR = *(*int32)(unsafe.Add(a, uint32(lQ+8)))
	if AR < 1 {
		lT = AQ
		goto aL
	}
	lS = lQ + 16
	AS = AR
uM:
	ZP = *(*int32)(unsafe.Add(a, uint32(lS)))
	if ZP == hc {
		goto uN
	}
	AT = AS + -1
	if AT == 0 {
		lT = AQ
		goto aL
	}
	lS = lS + 4
	AS = AT
	goto uM
uO:
	lT = base.B2i32(hc == 20217688)
	goto aL
tD:
	AP = *(*int32)(unsafe.Add(a, uint32(lR+128)))
	if AP != 0 {
		lR = AP
		goto tC
	}
	goto uO
uN:
	lU = 1
	goto eo
tH:
	AY = 2
	goto tI
tJ:
	lW = *(*int32)(unsafe.Add(a, uint32(l4)+152))
	Z7 = *(*int32)(unsafe.Add(a, uint32(l4)+144))
	if lW != Z7 {
		goto eB
	}
	hf = l4 + 144
	Z8 = m.G0
	bQ = Z8 - 16
	m.G0 = bQ
	lX = 4
	Bb = *(*int32)(unsafe.Add(a, uint32(hf)))
	Z9 = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	Bc = Bb << 1
	if uint32(lX) < uint32(Bc) {
		goto uP
	}
	lY = lX
uQ:
	Fn8635(m, bQ+lX, Bb, Z9, lY, 4, 36)
	a = m.M
	aaa = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if aaa != 1 {
		goto uR
	}
	aab = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	aac = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	Fn8633(m, aab, aac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
tK:
	A0 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	A1 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if A1 == 0 {
		goto uS
	}
	lV = A0
	A2 = A1
uT:
	he = *(*int32)(unsafe.Add(a, uint32(lV)))
	ZY = 0
	ZZ = *(*int32)(unsafe.Add(a, _consts[3]))
	if ZY < ZZ {
		goto uU
	}
	Fn8601(m, he)
	a = m.M
aM:
	A5 = A2 + -1
	if A5 != 0 {
		lV = lV + 4
		A2 = A5
		goto uT
	}
uS:
	Z0 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if Z0 == 0 {
		goto aK
	}
	A6 = A0
	goto tL
uU:
	A3 = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < A3 {
		goto aM
	}
	A4 = A3 + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = A4
	if A4 != 0 {
		goto aM
	}
	Fn2144(m, he)
	a = m.M
	goto aM
tM:
	A7 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < A7 {
		goto F
	}
	A8 = A7 + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = A8
	if A8 != 0 {
		goto F
	}
	Fn2144(m, er)
	a = m.M
	goto F
G:
	goto tP
tO:
	A9 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < A9 {
		goto G
	}
	Ba = A9 + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = Ba
	if Ba != 0 {
		goto G
	}
	Fn2144(m, es)
	a = m.M
	goto G
eB:
	*(*int32)(unsafe.Add(a, uint32(l4)+152)) = lW + 1
	aae = *(*int32)(unsafe.Add(a, uint32(l4)+148))
	et = aae + lW*36
	amU = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(et))) = amU
	amV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(et)+8)) = amV
	amW = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(et)+16)) = amW
	amX = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(et)+24)) = amX
	aaf = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(et)+32)) = aaf
	bS = 0
	goto i
uP:
	lY = Bc
	goto uQ
uR:
	aad = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	*(*int32)(unsafe.Add(a, uint32(hf))) = lY
	*(*int32)(unsafe.Add(a, uint32(hf)+4)) = aad
	m.G0 = bQ + 16
	goto eB
uK:
	lZ = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	aah = *(*int32)(unsafe.Add(a, uint32(dl)))
	if lZ != aah {
		goto uV
	}
	Fn8926(m, dl)
	a = m.M
uV:
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = lZ + 1
	aai = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	eu = aai + lZ*36
	amY = *(*int64)(unsafe.Add(a, uint32(bR)))
	*(*int64)(unsafe.Add(a, uint32(eu))) = amY
	amZ = *(*int64)(unsafe.Add(a, uint32(bR)+8))
	*(*int64)(unsafe.Add(a, uint32(eu)+8)) = amZ
	am0 = *(*int64)(unsafe.Add(a, uint32(bR)+16))
	*(*int64)(unsafe.Add(a, uint32(eu)+16)) = am0
	am1 = *(*int64)(unsafe.Add(a, uint32(bR)+24))
	*(*int64)(unsafe.Add(a, uint32(eu)+24)) = am1
	aaj = *(*int32)(unsafe.Add(a, uint32(bR)+32))
	*(*int32)(unsafe.Add(a, uint32(eu)+32)) = aaj
	goto uL
ts:
	aap = 0
	aaq = *(*int32)(unsafe.Add(a, _consts[3]))
	if !(aap < aaq) {
		Fn8601(m, dp)
		a = m.M
		goto m
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < Bh {
		goto m
	}
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = Bi
	if Bi != 0 {
		goto m
	}
	Fn2144(m, dp)
	a = m.M
	goto m
tq:
	Bv = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < Bv {
		goto eC
	}
	Bw = Bv + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = Bw
	if Bw != 0 {
		goto eC
	}
	Fn2144(m, hj)
	a = m.M
eC:
	goto tr
hQ:
	By = ev
	goto hR
bH:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(ev)
	if ev != 0 {
		goto uW
	}
	mf = ma
	mg = mb
uX:
	if mf == 0 {
		goto eD
	}
	aaO = *(*int32)(unsafe.Add(a, uint32(mg)))
	aaP = Fn8932(m, aaO+8)
	a = m.M
	if aaP == 0 {
		mf = mf + -4
		mg = mg + 4
		goto uX
	}
	BL = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	aaQ = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(aaQ)
	if l9 == 0 {
		goto eE
	}
	mh = mb
	BM = ma
uY:
	BN = b + 432
	aaR = *(*int32)(unsafe.Add(a, uint32(mh)))
	aaS = m.G0
	ho = aaS - 16
	m.G0 = ho
	aaT = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if aaT != 0 {
		goto uZ
	}
	Fn8828(m, BN, aaR+8, l2, l4)
	a = m.M
u0:
	m.G0 = ho + 16
	aaX = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if aaX != 0 {
		goto u1
	}
	aaY = *(*int32)(unsafe.Add(a, uint32(b)+436))
	B6 = aaY
	B7 = BL
	goto hW
hT:
	BB = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	aaE = *(*int32)(unsafe.Add(a, uint32(l2)))
	ds = *(*int32)(unsafe.Add(a, uint32(aaE)+4))
	BC = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < BC {
		goto u2
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = BC + 1
u2:
	*(*int32)(unsafe.Add(a, uint32(hk)+12)) = ds
	aaF = Fn8694(m, BB, l2, hk+12)
	a = m.M
	BD = aaF & 255
	if BD != 39 {
		BE = BD
		goto u3
	}
	aaG = Fn8695(m, BB, l2)
	a = m.M
	BE = aaG & 255
u3:
	BF = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < BF {
		goto eF
	}
	BG = BF + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = BG
	if BG != 0 {
		goto eF
	}
	Fn2144(m, ds)
	a = m.M
eF:
	Fn8696(m, BA, BE, l2, l4)
	a = m.M
	goto hU
hV:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if uint32(hl) < 5 {
		goto u4
	}
	BH = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if BH != hl {
		md = BH
		goto u5
	}
	Fn8934(m, b+248)
	a = m.M
	aaJ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	md = aaJ
u5:
	aaK = *(*int32)(unsafe.Add(a, uint32(b)+256))
	hm = aaK + md<<5
	am3 = *(*int64)(unsafe.Add(a, uint32(aX)+24))
	*(*int64)(unsafe.Add(a, uint32(hm)+24)) = am3
	am4 = *(*int64)(unsafe.Add(a, uint32(aX)+16))
	*(*int64)(unsafe.Add(a, uint32(hm)+16)) = am4
	am5 = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	*(*int64)(unsafe.Add(a, uint32(hm)+8)) = am5
	am6 = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(hm))) = am6
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = md + 1
u6:
	BK = Bz + -4
	if BK != 0 {
		mc = mc + 4
		Bz = BK
		goto hS
	}
	goto bH
u4:
	if hl != 4 {
		BI = hl
		me = b + 384
		BJ = b + 256
		goto u7
	}
	Fn8934(m, b+248)
	a = m.M
	aaL = *(*int32)(unsafe.Add(a, uint32(b)+252))
	aaM = *(*int32)(unsafe.Add(a, uint32(b)+256))
	BI = aaL
	me = b + 248 | 4
	BJ = aaM
u7:
	hn = BJ + BI<<5
	am7 = *(*int64)(unsafe.Add(a, uint32(aX)+24))
	*(*int64)(unsafe.Add(a, uint32(hn)+24)) = am7
	am8 = *(*int64)(unsafe.Add(a, uint32(aX)+16))
	*(*int64)(unsafe.Add(a, uint32(hn)+16)) = am8
	am9 = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	*(*int64)(unsafe.Add(a, uint32(hn)+8)) = am9
	ana = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(hn))) = ana
	aaN = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(me))) = aaN + 1
	goto u6
uW:
	aa6 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+384))
	aa7 = base.B2i32(4 < uint32(hr))
	if 4 < uint32(hr) {
		goto u8
	}
	B3 = b + 256
u9:
	aa8 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if 4 < uint32(hr) {
		goto va
	}
	B4 = hr
vb:
	Fn8935(m, b+432, B3, B4)
	a = m.M
	mi = b + 248
	Fn8936(m, mi)
	a = m.M
	B5 = 0
	aa9 = m.G0
	P = aa9 - 32
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = B5
	*(*int64)(unsafe.Add(a, uint32(P))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(P)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = P
	aba = Fn8814(m, b+432, P+12)
	a = m.M
	if aba == B5 {
		goto vc
	}
	Fn8600(m, 20089860, 55, P+31, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eD:
	aaZ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+384))
	aa0 = base.B2i32(4 < uint32(hp))
	if 4 < uint32(hp) {
		goto vd
	}
	BV = b + 256
ve:
	aa1 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if 4 < uint32(hp) {
		goto vf
	}
	BW = hp
vg:
	Fn8938(m, l4, BV, BW)
	a = m.M
	Fn8936(m, b+248)
	a = m.M
	aa2 = m.G0
	hq = aa2 - 16
	m.G0 = hq
	BX = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	aa3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	du = *(*int32)(unsafe.Add(a, uint32(aa3)+4))
	BY = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < BY {
		goto vh
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = BY + 1
vh:
	*(*int32)(unsafe.Add(a, uint32(hq)+12)) = du
	aa4 = Fn8694(m, BX, l2, hq+12)
	a = m.M
	BZ = aa4 & 255
	if BZ != 39 {
		B0 = BZ
		goto vi
	}
	aa5 = Fn8695(m, BX, l2)
	a = m.M
	B0 = aa5 & 255
vi:
	B1 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < B1 {
		goto eG
	}
	B2 = B1 + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = B2
	if B2 != 0 {
		goto eG
	}
	Fn2144(m, du)
	a = m.M
eG:
	Fn9074(m, l0, B0, l2, l3, l4)
	a = m.M
	m.G0 = hq + 16
	goto a
eE:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(BL)
	goto eD
uZ:
	BO = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	aaU = *(*int32)(unsafe.Add(a, uint32(l2)))
	dt = *(*int32)(unsafe.Add(a, uint32(aaU)+4))
	BP = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < BP {
		goto vj
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = BP + 1
vj:
	*(*int32)(unsafe.Add(a, uint32(ho)+12)) = dt
	aaV = Fn8694(m, BO, l2, ho+12)
	a = m.M
	BQ = aaV & 255
	if BQ != 39 {
		BR = BQ
		goto vk
	}
	aaW = Fn8695(m, BO, l2)
	a = m.M
	BR = aaW & 255
vk:
	BS = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < BS {
		goto eH
	}
	BT = BS + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = BT
	if BT != 0 {
		goto eH
	}
	Fn2144(m, dt)
	a = m.M
eH:
	Fn8696(m, BN, BR, l2, l4)
	a = m.M
	goto u0
u1:
	Fn8937(m, b+432)
	a = m.M
	BU = BM + -4
	if BU != 0 {
		mh = mh + 4
		BM = BU
		goto uY
	}
	goto eE
vd:
	BV = aaZ
	goto ve
vf:
	BW = aa1
	goto vg
u8:
	B3 = aa6
	goto u9
va:
	B4 = aa8
	goto vb
vl:
	mj = b + 248
	abc = m.G0
	hs = abc - 16
	m.G0 = hs
	*(*int64)(unsafe.Add(a, uint32(hs)+8)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(mj)
	Fn8591(m, b+392, 16780778, hs+8)
	a = m.M
	abd = *(*int32)(unsafe.Add(a, uint32(mj)))
	if abd == 0 {
		goto vm
	}
	abe = *(*int32)(unsafe.Add(a, uint32(mj)+4))
	Fn12725(m, abe)
	a = m.M
vm:
	m.G0 = hs + 16
	abf = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = abf
	anc = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0))) = anc
	Fn9035(m, b+432)
	a = m.M
	goto a
vc:
	abb = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(mi)+8)) = abb
	anb = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(mi))) = anb
	m.G0 = P + 32
	goto vl
hZ:
	Ce = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < Ce {
		goto eI
	}
	Cf = Ce + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = Cf
	if Cf != 0 {
		goto eI
	}
	Fn2144(m, hv)
	a = m.M
eI:
	goto h0
hP:
	Cg = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	abm = *(*int32)(unsafe.Add(a, uint32(l2)))
	dw = *(*int32)(unsafe.Add(a, uint32(abm)+4))
	Ch = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < Ch {
		goto vn
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = Ch + 1
vn:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dw
	abn = Fn8694(m, Cg, l2, b+248)
	a = m.M
	Ci = abn & 255
	if Ci != 39 {
		Cj = Ci
		goto vo
	}
	abo = Fn8695(m, Cg, l2)
	a = m.M
	Cj = abo & 255
vo:
	Ck = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < Ck {
		goto eJ
	}
	Cl = Ck + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = Cl
	if Cl != 0 {
		goto eJ
	}
	Fn2144(m, dw)
	a = m.M
eJ:
	Fn9074(m, l0, Cj, l2, l3, l4)
	a = m.M
	goto a
hM:
	abw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mk = 0
	Fn8942(m, b+248, l2, abw+8, l4, mk, b, mk, mk)
	a = m.M
	abx = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if abx != 1 {
		goto vp
	}
	ane = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ane
	anf = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = anf
	ang = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ang
	anh = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = anh
	Fn8999(m, b+392, b+432)
	a = m.M
	ani = *(*int64)(unsafe.Add(a, uint32(b)+392))
	aby = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aby
	*(*int64)(unsafe.Add(a, uint32(l0))) = ani
	goto a
hN:
	Cm = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	abt = *(*int32)(unsafe.Add(a, uint32(l2)))
	dx = *(*int32)(unsafe.Add(a, uint32(abt)+4))
	Cn = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < Cn {
		goto vq
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = Cn + 1
vq:
	*(*int32)(unsafe.Add(a, uint32(hw)+12)) = dx
	abu = Fn8694(m, Cm, l2, hw+12)
	a = m.M
	Co = abu & 255
	if Co != 39 {
		Cp = Co
		goto vr
	}
	abv = Fn8695(m, Cm, l2)
	a = m.M
	Cp = abv & 255
vr:
	Cq = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < Cq {
		goto eK
	}
	Cr = Cq + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = Cr
	if Cr != 0 {
		goto eK
	}
	Fn2144(m, dx)
	a = m.M
eK:
	Fn9074(m, l0, Cp, l2, l3, l4)
	a = m.M
	goto hO
vp:
	Cs = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ew = b + 392
	D = *(*int32)(unsafe.Add(a, uint32(b)+256))
	K = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if K == 0 {
		goto eL
	}
	Ct = K + -7
	if uint32(K) < uint32(Ct) {
		goto vs
	}
	ml = Ct
vt:
	E = 0
vu:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(D+E))))
	hy = base.I32_extend8_s(hx)
	if hy < 0 {
		goto vv
	}
	if ((D+3)&-4-D-E)&3 != 0 {
		goto vw
	}
	if uint32(ml) <= uint32(E) {
		ex = E
		goto eM
	}
	hz = E
vx:
	Cu = D + hz
	abz = *(*int32)(unsafe.Add(a, uint32(Cu+4)))
	abA = *(*int32)(unsafe.Add(a, uint32(Cu)))
	if (abz|abA)&-2139062144 != 0 {
		ex = hz
		goto eM
	}
	mm = hz + 8
	if uint32(mm) < uint32(ml) {
		hz = mm
		goto vx
	}
	ex = mm
eM:
	if uint32(K) <= uint32(ex) {
		ey = ex
		goto H
	}
	hB = ex
vy:
	abG = int32(*(*int8)(unsafe.Add(a, uint32(D+hB))))
	if abG < 0 {
		ey = hB
		goto H
	}
	Cy = hB + 1
	if K != Cy {
		hB = Cy
		goto vy
	}
eL:
	*(*int32)(unsafe.Add(a, uint32(ew)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
vz:
	abH = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if abH != 1 {
		goto vA
	}
	anj = *(*int64)(unsafe.Add(a, uint32(b)+396))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = anj
	Cz = b + 248
	hC = b + 64
	abI = m.G0
	v = abI - 48
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4294967296
	abJ = int32(*(*uint8)(unsafe.Add(a, uint32(hC)+4)))
	if abJ != 1 {
		goto vB
	}
	abK = int32(*(*uint8)(unsafe.Add(a, uint32(hC)+5)))
	*(*uint8)(unsafe.Add(a, uint32(v)+23)) = uint8(abK)
	HL = 32
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = base.I64_extend_i32_u(int32(4630))<<(uint(HL)%64) | base.I64_extend_i32_u(hC)
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = base.I64_extend_i32_u(int32(4662))<<(uint(HL)%64) | base.I64_extend_i32_u(v+23)
	abL = Fn8682(m, v+8, 19618064, 16777511, v+24)
	a = m.M
	if abL != 0 {
		goto eN
	}
vC:
	abN = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(Cz)+8)) = abN
	ank = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(Cz))) = ank
	m.G0 = v + 48
	ms = b + 248
	abO = m.G0
	hD = abO - 16
	m.G0 = hD
	*(*int64)(unsafe.Add(a, uint32(hD)+8)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(ms)
	Fn8591(m, b+432, 16780778, hD+8)
	a = m.M
	abP = *(*int32)(unsafe.Add(a, uint32(ms)))
	if abP == 0 {
		goto vD
	}
	abQ = *(*int32)(unsafe.Add(a, uint32(ms)+4))
	Fn12725(m, abQ)
	a = m.M
vD:
	m.G0 = hD + 16
	abR = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = abR
	anl = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = anl
	if Cs == 0 {
		goto a
	}
	Fn12726(m, D)
	a = m.M
	goto a
vs:
	ml = 0
	goto vt
H:
	if uint32(ey) < uint32(K) {
		E = ey
		goto vu
	}
	goto eL
vw:
	ey = E + 1
	goto H
vv:
	ac = 1103806595072
	abB = int32(*(*uint8)(unsafe.Add(a, uint32(hx)+uint32(_consts[43]))))
	switch abB + -2 {
	case 0:
		goto vE
	case 1:
		goto vF
	case 2:
		goto vG
	default:
		n = ac
	}
c:
	*(*int64)(unsafe.Add(a, uint32(ew)+4)) = n | base.I64_extend_i32_u(E)
	*(*int32)(unsafe.Add(a, uint32(ew))) = 1
	goto vz
aN:
	ey = mr + 1
	goto H
I:
	mq = E + 2
	if uint32(K) <= uint32(mq) {
		n = 0
		goto c
	}
	abF = int32(*(*int8)(unsafe.Add(a, uint32(D+mq))))
	if abF <= -65 {
		mr = mq
		goto aN
	}
	n = 2203318222848
	goto c
vH:
	mo = int32(*(*int8)(unsafe.Add(a, uint32(D+Cw))))
	switch hx + -240 {
	case 0:
		goto vI
	default:
	case 4:
		goto vJ
	}
	if 2 < uint32((hy+15)&255) {
		n = ac
		goto c
	}
	if mo < -64 {
		goto aO
	}
	n = ac
	goto c
vK:
	hA = int32(*(*int8)(unsafe.Add(a, uint32(D+Cv))))
	switch hx + -224 {
	case 0:
		goto vL
	default:
	case 13:
		goto vM
	}
	if uint32((hy+31)&255) < 12 {
		goto vN
	}
	if hy&-2 != -18 {
		n = ac
		goto c
	}
	if hA < -64 {
		goto I
	}
	n = ac
	goto c
vO:
	abC = int32(*(*int8)(unsafe.Add(a, uint32(D+mn))))
	if -65 < abC {
		n = ac
		goto c
	}
	mr = mn
	goto aN
vG:
	Cw = E + 1
	if uint32(Cw) < uint32(K) {
		goto vH
	}
	n = 0
	goto c
vF:
	Cv = E + 1
	if uint32(Cv) < uint32(K) {
		goto vK
	}
	n = 0
	goto c
vE:
	mn = E + 1
	if uint32(mn) < uint32(K) {
		goto vO
	}
	n = 0
	goto c
vM:
	if -97 < hA {
		n = ac
		goto c
	}
	goto I
vL:
	if hA&-32 == -96 {
		goto I
	}
	n = ac
	goto c
vN:
	if hA < -64 {
		goto I
	}
	n = ac
	goto c
aO:
	Cx = E + 2
	if uint32(Cx) < uint32(K) {
		goto vP
	}
	n = 0
	goto c
vJ:
	if -113 < mo {
		n = ac
		goto c
	}
	goto aO
vI:
	if uint32((mo+112)&255) < 48 {
		goto aO
	}
	n = ac
	goto c
vP:
	abD = int32(*(*int8)(unsafe.Add(a, uint32(D+Cx))))
	if !(abD <= -65) {
		n = 2203318222848
		goto c
	}
	mp = E + 3
	if uint32(K) <= uint32(mp) {
		n = 0
		goto c
	}
	abE = int32(*(*int8)(unsafe.Add(a, uint32(D+mp))))
	if abE < -64 {
		mr = mp
		goto aN
	}
	n = 3302829850624
	goto c
vA:
	abS = *(*int32)(unsafe.Add(a, uint32(b)+396))
	abT = *(*int32)(unsafe.Add(a, uint32(b)+400))
	Fn9094(m, l0, l3, abS, abT)
	a = m.M
	if Cs == 0 {
		goto a
	}
	Fn12726(m, D)
	a = m.M
	goto a
eN:
	Fn8600(m, 20089860, 55, v+47, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
vB:
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(hC)
	abM = Fn8682(m, v+8, 19618064, 16777560, v+24)
	a = m.M
	if abM == 0 {
		goto vC
	}
	goto eN
hL:
	CA = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	abU = *(*int32)(unsafe.Add(a, uint32(l2)))
	dy = *(*int32)(unsafe.Add(a, uint32(abU)+4))
	CB = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < CB {
		goto vQ
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = CB + 1
vQ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dy
	abV = Fn8694(m, CA, l2, b+248)
	a = m.M
	CC = abV & 255
	if CC != 39 {
		CD = CC
		goto vR
	}
	abW = Fn8695(m, CA, l2)
	a = m.M
	CD = abW & 255
vR:
	CE = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < CE {
		goto eO
	}
	CF = CE + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = CF
	if CF != 0 {
		goto eO
	}
	Fn2144(m, dy)
	a = m.M
eO:
	Fn9074(m, l0, CD, l2, l3, l4)
	a = m.M
	goto a
hK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
hI:
	ab8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	mt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(ab8-mt) {
		mx = mt
		goto eP
	}
	CK = 4
	CL = 1
	ab9 = m.G0
	bT = ab9 - 16
	m.G0 = bT
	mu = CK + mt
	if uint32(CK) <= uint32(mu) {
		goto vS
	}
	CM = 0
	Fn8633(m, CM, CM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hJ:
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 0
	CH = Fn3114(m, eA, i+40)
	a = m.M
	if CH != 0 {
		goto vT
	}
	Fn8616(m, i+8)
	a = m.M
	ab1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ab2 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = ab2
	anm = *(*int64)(unsafe.Add(a, uint32(i)+28))
	*(*int64)(unsafe.Add(a, uint32(i)+60)) = anm
	ann = *(*int64)(unsafe.Add(a, uint32(i)+20))
	*(*int64)(unsafe.Add(a, uint32(i)+52)) = ann
	ano = *(*int64)(unsafe.Add(a, uint32(i)+12))
	*(*int64)(unsafe.Add(a, uint32(i)+44)) = ano
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = ab1
	Fn9002(m, ez, i+40)
	a = m.M
eQ:
	CI = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < CI {
		goto am
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = CJ
	if CJ != 0 {
		goto am
	}
	Fn2144(m, eA)
	a = m.M
	goto am
vT:
	ab3 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	Fn9094(m, i, l3, CH, ab3)
	a = m.M
	ab4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if ab4 != -1 {
		ab5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
		*(*int32)(unsafe.Add(a, uint32(ez)+8)) = ab5
		anp = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*int64)(unsafe.Add(a, uint32(ez))) = anp
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = -1
	goto eQ
eP:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = mx + 4
	acg = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(acg+mx))) = 1819047278
	goto a
vU:
	acf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	mx = acf
	goto eP
vS:
	CN = *(*int32)(unsafe.Add(a, uint32(l3)))
	aca = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	CO = 8
	CP = CN << 1
	if uint32(mu) < uint32(CP) {
		goto vV
	}
	mv = mu
vW:
	if uint32(mv) < uint32(CO) {
		goto vX
	}
	mw = mv
vY:
	Fn8635(m, bT+4, CN, aca, mw, CL, CL)
	a = m.M
	acb = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if acb != 1 {
		goto vZ
	}
	acc = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	acd = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	Fn8633(m, acc, acd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
vV:
	mv = CP
	goto vW
vX:
	mw = CO
	goto vY
vZ:
	ace = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = mw
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ace
	m.G0 = bT + 16
	goto vU
hG:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	acA = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	acB = int32(*(*uint8)(unsafe.Add(a, uint32(acA)+87)))
	if acB&16 != 0 {
		goto v0
	}
	CW = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < CW {
		goto v1
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = CW + 1
v1:
	CX = 20225472
	acC = m.G0
	e = acC - 64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = CX
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = e + 28
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = e + 8
	acD = Fn9156(m, e+16, e+40)
	a = m.M
	if acD != 0 {
		goto v2
	}
	acE = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = acE
	ant = *(*int64)(unsafe.Add(a, uint32(e)+28))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ant
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(e+16)
	Fn8591(m, b+248, 16780778, e+40)
	a = m.M
	acF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if acF == 0 {
		goto v3
	}
	acG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn12725(m, acG)
	a = m.M
v3:
	CY = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < CY {
		goto eR
	}
	CZ = CY + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = CZ
	if CZ != 0 {
		goto eR
	}
	Fn2144(m, CX)
	a = m.M
eR:
	m.G0 = e + 64
	anu = *(*int64)(unsafe.Add(a, uint32(b)+248))
	acH = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = acH
	*(*int64)(unsafe.Add(a, uint32(l0))) = anu
	acI = 0
	acJ = *(*int32)(unsafe.Add(a, _consts[3]))
	if acI < acJ {
		goto v4
	}
	Fn8601(m, ab)
	a = m.M
	goto a
hF:
	acr = *(*int32)(unsafe.Add(a, uint32(l3)))
	my = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(acr-my) {
		mC = my
		goto eS
	}
	CQ = 4
	CR = 1
	acs = m.G0
	bU = acs - 16
	m.G0 = bU
	mz = CQ + my
	if uint32(CQ) <= uint32(mz) {
		goto v5
	}
	CS = 0
	Fn8633(m, CS, CS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eS:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = mC + 4
	acz = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(acz+mC))) = 1819047278
	goto a
v6:
	acy = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	mC = acy
	goto eS
v5:
	CT = *(*int32)(unsafe.Add(a, uint32(l3)))
	act = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	CU = 8
	CV = CT << 1
	if uint32(mz) < uint32(CV) {
		goto v7
	}
	mA = mz
v8:
	if uint32(mA) < uint32(CU) {
		goto v9
	}
	mB = mA
wa:
	Fn8635(m, bU+4, CT, act, mB, CR, CR)
	a = m.M
	acu = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if acu != 1 {
		goto wb
	}
	acv = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	acw = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	Fn8633(m, acv, acw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v7:
	mA = CV
	goto v8
v9:
	mB = CU
	goto wa
wb:
	acx = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = mB
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = acx
	m.G0 = bU + 16
	goto v6
v0:
	mD = b + 248
	mE = 0
	acK = m.G0
	eB = acK - 16
	m.G0 = eB
	*(*int32)(unsafe.Add(a, uint32(eB)+12)) = mE
	C2 = Fn3114(m, ab, eB+12)
	a = m.M
	if C2 == mE {
		goto wc
	}
	acL = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	*(*int32)(unsafe.Add(a, uint32(mD)+8)) = acL
	*(*int32)(unsafe.Add(a, uint32(mD)+4)) = C2
	C3 = mE
wd:
	*(*int32)(unsafe.Add(a, uint32(mD))) = C3
	m.G0 = eB + 16
	acM = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if acM != 1 {
		goto we
	}
	acN = *(*int32)(unsafe.Add(a, uint32(b)+256))
	acO = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = acO
	anv = *(*int64)(unsafe.Add(a, uint32(b)+276))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = anv
	anw = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = anw
	anx = *(*int64)(unsafe.Add(a, uint32(b)+260))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = anx
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = acN
	Fn9002(m, b+392, b+432)
	a = m.M
eT:
	acT = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if acT == -1 {
		goto wf
	}
	acU = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = acU
	anA = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0))) = anA
wg:
	acV = 0
	acW = *(*int32)(unsafe.Add(a, _consts[3]))
	if acV < acW {
		goto wh
	}
	Fn8601(m, ab)
	a = m.M
	goto a
v2:
	Fn8600(m, 20089860, 55, e+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v4:
	C0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < C0 {
		goto a
	}
	C1 = C0 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = C1
	if C1 != 0 {
		goto a
	}
	Fn2144(m, ab)
	a = m.M
	goto a
wc:
	Fn8616(m, b+256)
	a = m.M
	C3 = 1
	goto wd
we:
	acP = *(*int32)(unsafe.Add(a, uint32(b)+252))
	acQ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Fn9094(m, b+248, l3, acP, acQ)
	a = m.M
	acR = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if acR != -1 {
		acS = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(b)+400)) = acS
		anz = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = anz
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = -1
	goto eT
wf:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto wg
wh:
	C4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < C4 {
		goto a
	}
	C5 = C4 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = C5
	if C5 != 0 {
		goto a
	}
	Fn2144(m, ab)
	a = m.M
	goto a
hA:
	mG = b + 248
	ac6 = m.G0
	bV = ac6 - 16
	m.G0 = bV
	if mF == 20198636 {
		goto wi
	}
	ac7 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if ac7&255 != 0 {
		goto wj
	}
	ac8 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	if ac8 != 0 {
		goto wk
	}
	Di = 0
wl:
	Fn8970(m, l4+144, Di, 19581915, 4, mF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mG))) = -1
eU:
	m.G0 = bV + 16
	ac9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ac9 == -1 {
		goto wm
	}
	ada = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ada
	anG = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = anG
	goto a
hB:
	ac4 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Dh = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ac5 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fn9094(m, l0, l3, Dh, ac5)
	a = m.M
	if ac4 == 0 {
		goto a
	}
	Fn12726(m, Dh)
	a = m.M
	goto a
wi:
	*(*int32)(unsafe.Add(a, uint32(mG))) = -1
	goto eU
wj:
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(bV))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(bV)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bV)
	Fn8591(m, mG, 16780778, bV+8)
	a = m.M
	goto eU
wk:
	Di = l4 + 212
	goto wl
wm:
	adb = m.G0
	hE = adb - 16
	m.G0 = hE
	Dj = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	adc = *(*int32)(unsafe.Add(a, uint32(l2)))
	dB = *(*int32)(unsafe.Add(a, uint32(adc)+4))
	Dk = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < Dk {
		goto wn
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = Dk + 1
wn:
	*(*int32)(unsafe.Add(a, uint32(hE)+12)) = dB
	add = Fn8694(m, Dj, l2, hE+12)
	a = m.M
	Dl = add & 255
	if Dl != 39 {
		Dm = Dl
		goto wo
	}
	ade = Fn8695(m, Dj, l2)
	a = m.M
	Dm = ade & 255
wo:
	Dn = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < Dn {
		goto eV
	}
	Do = Dn + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = Do
	if Do != 0 {
		goto eV
	}
	Fn2144(m, dB)
	a = m.M
eV:
	Fn9074(m, l0, Dm, l2, l3, l4)
	a = m.M
	m.G0 = hE + 16
	goto a
hp:
	adA = m.G0
	dG = adA - 16
	m.G0 = dG
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(dG))) = 19579831
	Fn11408(m, b+256)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(dG)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(dG)
	Fn8594(m, 16963262, dG+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hk:
	adz = m.G0
	dF = adz - 16
	m.G0 = dF
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(dF))) = 19579831
	Fn11408(m, b+256)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(dF)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(dF)
	Fn8594(m, 16963262, dF+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hv:
	ady = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ady
	anH = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = anH
	DJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < DJ {
		goto a
	}
	DK = DJ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = DK
	if DK != 0 {
		goto a
	}
	Fn2144(m, aY)
	a = m.M
	goto a
bB:
	Fn8944(m, b+248, hF+8)
	a = m.M
	adw = *(*int32)(unsafe.Add(a, uint32(b)+248))
	DI = *(*int32)(unsafe.Add(a, uint32(b)+252))
	adx = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Fn9094(m, l0, l3, DI, adx)
	a = m.M
	if adw < 1 {
		goto a
	}
	Fn12726(m, DI)
	a = m.M
	goto a
aP:
	mM = mL
	goto bC
hl:
	Ds = 0
	Dt = *(*int32)(unsafe.Add(a, uint32(mI+8)))
	if Dt < 1 {
		mL = Ds
		goto aP
	}
	mK = mI + 16
	Du = Dt
wp:
	adj = *(*int32)(unsafe.Add(a, uint32(mK)))
	if adj == hG {
		goto wq
	}
	Dv = Du + -1
	if Dv == 0 {
		mL = Ds
		goto aP
	}
	mK = mK + 4
	Du = Dv
	goto wp
wr:
	mL = base.B2i32(hG == 20217688)
	goto aP
hn:
	Dr = *(*int32)(unsafe.Add(a, uint32(mJ+128)))
	if Dr != 0 {
		mJ = Dr
		goto hm
	}
	goto wr
wq:
	mM = 1
	goto bC
hr:
	*(*int32)(unsafe.Add(a, uint32(mN))) = -1
	goto bD
hs:
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(bW))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(bW)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bW)
	Fn8591(m, mN, 16780778, bW+8)
	a = m.M
	goto bD
ht:
	Dz = l4 + 212
	goto hu
bx:
	dM = eC + 8
	adV = m.G0
	eD = adV - 16
	m.G0 = eD
	mV = 24
	mW = 20
	adW = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+88)))
	if adW != 1 {
		eE = mV
		eF = mW
		goto J
	}
	Fn8945(m, eD+8, dM)
	a = m.M
	adX = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	if adX != 1 {
		eE = mV
		eF = mW
		goto J
	}
	adY = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	adZ = int32(*(*uint8)(unsafe.Add(a, uint32(adY))))
	if adZ != 47 {
		eE = mV
		eF = mW
		goto J
	}
	D6 = 80
	D7 = 76
	ad0 = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+84)))
	if ad0 == 3 {
		eE = D6
		eF = D7
		goto J
	}
	ad1 = Fn8946(m, eC+80, dM)
	a = m.M
	eE = D6
	eF = D7
J:
	ad2 = *(*int32)(unsafe.Add(a, uint32(dM+eE)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad2
	ad3 = *(*int32)(unsafe.Add(a, uint32(dM+eF)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad3
	m.G0 = eD + 16
	ad4 = *(*int32)(unsafe.Add(a, uint32(b)))
	ad5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9094(m, l0, l3, ad4, ad5)
	a = m.M
	goto a
ha:
	adU = m.G0
	dL = adU - 16
	m.G0 = dL
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(dL))) = 19579843
	Fn11408(m, b+256)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(dL)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(dL)
	Fn8594(m, 16963262, dL+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g5:
	adT = m.G0
	dK = adT - 16
	m.G0 = dK
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(dK))) = 19579843
	Fn11408(m, b+256)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(dK)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(dK)
	Fn8594(m, 16963262, dK+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	mT = mS
	goto by
g6:
	DO = 0
	DP = *(*int32)(unsafe.Add(a, uint32(mP+8)))
	if DP < 1 {
		mS = DO
		goto aQ
	}
	mR = mP + 16
	DQ = DP
ws:
	adF = *(*int32)(unsafe.Add(a, uint32(mR)))
	if adF == hI {
		goto wt
	}
	DR = DQ + -1
	if DR == 0 {
		mS = DO
		goto aQ
	}
	mR = mR + 4
	DQ = DR
	goto ws
wu:
	mS = base.B2i32(hI == 20217688)
	goto aQ
g8:
	DN = *(*int32)(unsafe.Add(a, uint32(mQ+128)))
	if DN != 0 {
		mQ = DN
		goto g7
	}
	goto wu
wt:
	mT = 1
	goto by
hc:
	*(*int32)(unsafe.Add(a, uint32(mU))) = -1
	goto bz
hd:
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(bX))) = 19598984
	*(*int64)(unsafe.Add(a, uint32(bX)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bX)
	Fn8591(m, mU, 16780778, bX+8)
	a = m.M
	goto bz
he:
	DV = l4 + 212
	goto hf
hg:
	adS = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = adS
	anI = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = anI
	D4 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < D4 {
		goto a
	}
	D5 = D4 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = D5
	if D5 != 0 {
		goto a
	}
	Fn2144(m, aZ)
	a = m.M
	goto a
g1:
	anK = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = anK
	anL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = anL
	anM = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = anM
	anN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = anN
	Fn9002(m, b+48, b+392)
	a = m.M
	hL = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = v5
	if hL == 0 {
		goto d
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < Ea {
		goto d
	}
	Eb = Ea + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = Eb
	if Eb != 0 {
		goto d
	}
	Fn2144(m, hL)
	a = m.M
	goto d
g2:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	goto g3
gX:
	Ec = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < Ec {
		goto eW
	}
	Ed = Ec + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = Ed
	if Ed != 0 {
		goto eW
	}
	Fn2144(m, hM)
	a = m.M
eW:
	goto gY
bs:
	aei = *(*int32)(unsafe.Add(a, uint32(y)+96))
	if aei == -1 {
		goto eX
	}
	Fn9096(m, b+248, y+96, l2, b+184, wj, l4, gr)
	a = m.M
	aej = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if aej == -1 {
		goto eX
	}
	aek = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aek
	anT = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = anT
	goto e
gU:
	*(*int32)(unsafe.Add(a, uint32(hO))) = Ek + 1
	goto bu
wv:
	Fn8633(m, 1, bY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gT:
	hP = Fn12722(m, bY)
	a = m.M
	if hP == 0 {
		goto wv
	}
	if bY == 0 {
		mZ = hP
		goto bt
	}
	base.MemoryCopy(m, hP, Ej, bY)
	mZ = hP
	goto bt
eX:
	anU = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = anU
	Fn9081(m, b+248, b+392)
	a = m.M
	ael = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ael != -1 {
		aem = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = aem
		anV = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = anV
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	goto e
gS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	goto d
gP:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
gO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto aj
gK:
	aey = 0
	aez = *(*int32)(unsafe.Add(a, _consts[3]))
	if !(aey < aez) {
		Fn8601(m, cO)
		a = m.M
		goto b
	}
	ED = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ED {
		goto b
	}
	EE = ED + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = EE
	if EE != 0 {
		goto b
	}
	Fn2144(m, cO)
	a = m.M
	goto b
gI:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto gJ
gF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto b
gC:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
eY:
	*(*int32)(unsafe.Add(a, uint32(aw))) = 1
	hU = s + 56
	an9 = *(*int64)(unsafe.Add(a, uint32(hU)))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = an9
	aoa = *(*int64)(unsafe.Add(a, uint32(s)+12))
	*(*int64)(unsafe.Add(a, uint32(aw)+4)) = aoa
	aob = *(*int64)(unsafe.Add(a, uint32(hU)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = aob
	aoc = *(*int64)(unsafe.Add(a, uint32(s)+20))
	*(*int64)(unsafe.Add(a, uint32(aw)+12)) = aoc
	aod = *(*int64)(unsafe.Add(a, uint32(hU)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = aod
	aoe = *(*int64)(unsafe.Add(a, uint32(s)+28))
	*(*int64)(unsafe.Add(a, uint32(aw)+20)) = aoe
	aof = *(*int64)(unsafe.Add(a, uint32(hU)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = aof
	aog = *(*int64)(unsafe.Add(a, uint32(s)+36))
	*(*int64)(unsafe.Add(a, uint32(aw)+28)) = aog
	aeW = *(*int32)(unsafe.Add(a, uint32(s)+44))
	*(*int32)(unsafe.Add(a, uint32(aw)+36)) = aeW
	goto be
ww:
	Fn8566(m, s+56)
	a = m.M
	goto eY
wx:
	Fn8565(m, s+56, hT)
	a = m.M
	goto eY
gu:
	aeV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = aeV
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	goto be
gt:
	hT = Fn4125(m)
	a = m.M
	if hT == 0 {
		goto ww
	}
	aeS = *(*int32)(unsafe.Add(a, uint32(hT)+4))
	aeT = *(*int32)(unsafe.Add(a, _consts[14]))
	if aeT == 2 {
		goto wy
	}
	Fn8564(m, s+95)
	a = m.M
wy:
	aeU = *(*int32)(unsafe.Add(a, _consts[15]))
	if aeS != aeU {
		goto wx
	}
	Fn8570(m, hT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	na = *(*int32)(unsafe.Add(a, uint32(b)+200))
	FJ = *(*int32)(unsafe.Add(a, uint32(na)))
	if 1073741823 < FJ {
		goto eZ
	}
	FK = FJ + -1
	*(*int32)(unsafe.Add(a, uint32(na))) = FK
	if FK != 0 {
		goto eZ
	}
	Fn2144(m, na)
	a = m.M
eZ:
	m8 = m8 + 1
	goto gs
wz:
	h4 = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	h5 = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	aoy = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = aoy
	if h5 == 0 {
		goto aR
	}
	FF = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < FF {
		goto aR
	}
	FG = FF + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = FG
	if FG != 0 {
		goto aR
	}
	Fn2144(m, h5)
	a = m.M
aR:
	if h4 == 0 {
		goto n
	}
	FH = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < FH {
		goto n
	}
	FI = FH + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = FI
	if FI != 0 {
		goto n
	}
	Fn2144(m, h4)
	a = m.M
	goto n
gw:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aeX
	Fn8896(m, b+248, b+64, m8)
	a = m.M
	ae0 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ae0 != 1 {
		goto wA
	}
	aor = *(*int64)(unsafe.Add(a, uint32(a0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aor
	aos = *(*int64)(unsafe.Add(a, uint32(a0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aos
	aot = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aot
	aou = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aou
	Fn8999(m, b+232, b+432)
	a = m.M
	aov = *(*int64)(unsafe.Add(a, uint32(b)+232))
	ae1 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae1
	*(*int64)(unsafe.Add(a, uint32(l0))) = aov
wB:
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Ft = *(*int32)(unsafe.Add(a, uint32(m9)))
	if 1073741823 < Ft {
		goto aa
	}
	Fu = Ft + -1
	*(*int32)(unsafe.Add(a, uint32(m9))) = Fu
	if Fu != 0 {
		goto aa
	}
	Fn2144(m, m9)
	a = m.M
	goto aa
gv:
	Fi = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < Fi {
		goto e0
	}
	Fj = Fi + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = Fj
	if Fj != 0 {
		goto e0
	}
	Fn2144(m, S)
	a = m.M
e0:
	aoq = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aoq
	Fn9079(m, l0, b+248)
	a = m.M
	eG = b + 64
	hV = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	if hV == 0 {
		goto aS
	}
	Fk = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < Fk {
		goto aS
	}
	Fl = Fk + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = Fl
	if Fl != 0 {
		goto aS
	}
	Fn2144(m, hV)
	a = m.M
aS:
	hW = *(*int32)(unsafe.Add(a, uint32(eG)+16))
	if hW == 0 {
		goto aT
	}
	Fm = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < Fm {
		goto aT
	}
	Fn = Fm + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = Fn
	if Fn != 0 {
		goto aT
	}
	Fn2144(m, hW)
	a = m.M
aT:
	aeZ = *(*int32)(unsafe.Add(a, uint32(eG)+20))
	if aeZ == 0 {
		goto K
	}
	hX = *(*int32)(unsafe.Add(a, uint32(eG)+28))
	hY = *(*int32)(unsafe.Add(a, uint32(eG)+24))
	if hY == 0 {
		goto aU
	}
	Fo = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < Fo {
		goto aU
	}
	Fp = Fo + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = Fp
	if Fp != 0 {
		goto aU
	}
	Fn2144(m, hY)
	a = m.M
aU:
	if hX == 0 {
		goto K
	}
	Fq = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < Fq {
		goto K
	}
	Fr = Fq + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = Fr
	if Fr != 0 {
		goto K
	}
	Fn2144(m, hX)
	a = m.M
K:
	goto a
wA:
	ae2 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ae2 != 1 {
		goto n
	}
	ae3 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	aow = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	ae4 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = ae4
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = ae3
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aow
	ae5 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if ae5 != 1 {
		Fs = NH
		goto wC
	}
	ae6 = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if ae6 == 3 {
		goto e1
	}
	ae7 = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	switch ae7 {
	default:
	case 2:
		goto wD
	case 3:
		goto e1
	}
	ae8 = 0
	ae9 = 2
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(ae9)
	hZ = Fn12722(m, 112)
	a = m.M
	if hZ == ae8 {
		goto wE
	}
	afa = 32
	*(*uint8)(unsafe.Add(a, uint32(hZ)+8)) = uint8(afa)
	*(*int64)(unsafe.Add(a, uint32(hZ))) = 4294967297
	afb = 0
	afc = 3
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(afc)
	*(*int32)(unsafe.Add(a, _consts[28])) = hZ
e1:
	afd = *(*int32)(unsafe.Add(a, _consts[28]))
	Fs = afd
wC:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Fs + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 200
	Fn9078(m, b+232, b+216, b+248)
	a = m.M
	afe = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if afe == -1 {
		goto wz
	}
	aff = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aff
	aox = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aox
	Fn8743(m, b+432)
	a = m.M
	goto wB
wD:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
wE:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
wF:
	Fn8570(m, h6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gn:
	h6 = Fn4125(m)
	a = m.M
	if h6 == 0 {
		goto wG
	}
	afj = *(*int32)(unsafe.Add(a, uint32(h6)+4))
	afk = *(*int32)(unsafe.Add(a, _consts[14]))
	if afk == 2 {
		goto wH
	}
	Fn8564(m, dR+47)
	a = m.M
wH:
	afl = *(*int32)(unsafe.Add(a, _consts[15]))
	if afj == afl {
		goto wF
	}
	Fn8565(m, dR+8, h6)
	a = m.M
wI:
	h7 = dR + 8
	aoz = *(*int64)(unsafe.Add(a, uint32(h7)+24))
	*(*int64)(unsafe.Add(a, uint32(dQ)+32)) = aoz
	aoA = *(*int64)(unsafe.Add(a, uint32(h7)+16))
	*(*int64)(unsafe.Add(a, uint32(dQ)+24)) = aoA
	aoB = *(*int64)(unsafe.Add(a, uint32(h7)+8))
	*(*int64)(unsafe.Add(a, uint32(dQ)+16)) = aoB
	aoC = *(*int64)(unsafe.Add(a, uint32(h7)))
	*(*int64)(unsafe.Add(a, uint32(dQ)+8)) = aoC
	FO = 1
	goto gp
wG:
	Fn8566(m, dR+8)
	a = m.M
	goto wI
gq:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	a1 = b + 256
	nb = 0
wJ:
	ax = b + 248
	FX = 0
	afp = m.G0
	t = afp - 96
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = FX
	FY = Fn597(m, bZ, t+8)
	a = m.M
	if FY < FX {
		goto wK
	}
	if FY != 0 {
		goto wL
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = 2
e2:
	m.G0 = t + 96
	FZ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if FZ == 2 {
		goto wM
	}
	afv = *(*int32)(unsafe.Add(a, uint32(b)+252))
	aoQ = *(*int64)(unsafe.Add(a, uint32(a1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aoQ
	aoR = *(*int64)(unsafe.Add(a, uint32(a1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aoR
	aoS = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aoS
	aoT = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aoT
	if FZ&1 == 0 {
		goto wN
	}
	aoU = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aoU
	aoV = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aoV
	aoW = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aoW
	aoX = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aoX
	Fn8999(m, b+432, b+248)
	a = m.M
	aoY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	afw = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = afw
	*(*int64)(unsafe.Add(a, uint32(l0))) = aoY
aV:
	Gd = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < Gd {
		goto e3
	}
	Ge = Gd + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = Ge
	if Ge != 0 {
		goto e3
	}
	Fn2144(m, bZ)
	a = m.M
e3:
	eK = b + 64
	ik = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	if ik == 0 {
		goto aW
	}
	Gf = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < Gf {
		goto aW
	}
	Gg = Gf + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = Gg
	if Gg != 0 {
		goto aW
	}
	Fn2144(m, ik)
	a = m.M
aW:
	il = *(*int32)(unsafe.Add(a, uint32(eK)+16))
	if il == 0 {
		goto aX
	}
	Gh = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < Gh {
		goto aX
	}
	Gi = Gh + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = Gi
	if Gi != 0 {
		goto aX
	}
	Fn2144(m, il)
	a = m.M
aX:
	afO = *(*int32)(unsafe.Add(a, uint32(eK)+20))
	if afO == 0 {
		goto L
	}
	im = *(*int32)(unsafe.Add(a, uint32(eK)+28))
	in = *(*int32)(unsafe.Add(a, uint32(eK)+24))
	if in == 0 {
		goto aY
	}
	Gj = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < Gj {
		goto aY
	}
	Gk = Gj + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = Gk
	if Gk != 0 {
		goto aY
	}
	Fn2144(m, in)
	a = m.M
aY:
	if im == 0 {
		goto L
	}
	Gl = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < Gl {
		goto L
	}
	Gm = Gl + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = Gm
	if Gm != 0 {
		goto L
	}
	Fn2144(m, im)
	a = m.M
L:
	goto a
e4:
	*(*int32)(unsafe.Add(a, uint32(ax))) = 1
	id = t + 56
	aoI = *(*int64)(unsafe.Add(a, uint32(id)))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aoI
	aoJ = *(*int64)(unsafe.Add(a, uint32(t)+12))
	*(*int64)(unsafe.Add(a, uint32(ax)+4)) = aoJ
	aoK = *(*int64)(unsafe.Add(a, uint32(id)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aoK
	aoL = *(*int64)(unsafe.Add(a, uint32(t)+20))
	*(*int64)(unsafe.Add(a, uint32(ax)+12)) = aoL
	aoM = *(*int64)(unsafe.Add(a, uint32(id)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = aoM
	aoN = *(*int64)(unsafe.Add(a, uint32(t)+28))
	*(*int64)(unsafe.Add(a, uint32(ax)+20)) = aoN
	aoO = *(*int64)(unsafe.Add(a, uint32(id)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = aoO
	aoP = *(*int64)(unsafe.Add(a, uint32(t)+36))
	*(*int64)(unsafe.Add(a, uint32(ax)+28)) = aoP
	afu = *(*int32)(unsafe.Add(a, uint32(t)+44))
	*(*int32)(unsafe.Add(a, uint32(ax)+36)) = afu
	goto e2
wO:
	Fn8566(m, t+56)
	a = m.M
	goto e4
wP:
	Fn8565(m, t+56, ic)
	a = m.M
	goto e4
wL:
	aft = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = aft
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	goto e2
wK:
	ic = Fn4125(m)
	a = m.M
	if ic == 0 {
		goto wO
	}
	afq = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	afr = *(*int32)(unsafe.Add(a, _consts[14]))
	if afr == 2 {
		goto wQ
	}
	Fn8564(m, t+95)
	a = m.M
wQ:
	afs = *(*int32)(unsafe.Add(a, _consts[15]))
	if afq != afs {
		goto wP
	}
	Fn8570(m, ic)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e5:
	nd = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Gn = *(*int32)(unsafe.Add(a, uint32(nd)))
	if 1073741823 < Gn {
		goto e6
	}
	Go = Gn + -1
	*(*int32)(unsafe.Add(a, uint32(nd))) = Go
	if Go != 0 {
		goto e6
	}
	Fn2144(m, nd)
	a = m.M
e6:
	nb = nb + 1
	goto wJ
wR:
	Fn8743(m, b+432)
	a = m.M
	goto e5
wN:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = afv
	Fn8896(m, b+248, b+64, nb)
	a = m.M
	afy = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if afy != 1 {
		goto wS
	}
	ao0 = *(*int64)(unsafe.Add(a, uint32(a1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ao0
	ao1 = *(*int64)(unsafe.Add(a, uint32(a1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ao1
	ao2 = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ao2
	ao3 = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ao3
	Fn8999(m, b+232, b+432)
	a = m.M
	ao4 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	afz = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = afz
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao4
wT:
	nc = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Gb = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < Gb {
		goto aV
	}
	Gc = Gb + -1
	*(*int32)(unsafe.Add(a, uint32(nc))) = Gc
	if Gc != 0 {
		goto aV
	}
	Fn2144(m, nc)
	a = m.M
	goto aV
wM:
	F0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < F0 {
		goto e7
	}
	F1 = F0 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = F1
	if F1 != 0 {
		goto e7
	}
	Fn2144(m, bZ)
	a = m.M
e7:
	aoZ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aoZ
	Fn9079(m, l0, b+248)
	a = m.M
	eJ = b + 64
	ie = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	if ie == 0 {
		goto aZ
	}
	F2 = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < F2 {
		goto aZ
	}
	F3 = F2 + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = F3
	if F3 != 0 {
		goto aZ
	}
	Fn2144(m, ie)
	a = m.M
aZ:
	ig = *(*int32)(unsafe.Add(a, uint32(eJ)+16))
	if ig == 0 {
		goto a0
	}
	F4 = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < F4 {
		goto a0
	}
	F5 = F4 + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = F5
	if F5 != 0 {
		goto a0
	}
	Fn2144(m, ig)
	a = m.M
a0:
	afx = *(*int32)(unsafe.Add(a, uint32(eJ)+20))
	if afx == 0 {
		goto M
	}
	ih = *(*int32)(unsafe.Add(a, uint32(eJ)+28))
	ii = *(*int32)(unsafe.Add(a, uint32(eJ)+24))
	if ii == 0 {
		goto a1
	}
	F6 = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < F6 {
		goto a1
	}
	F7 = F6 + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = F7
	if F7 != 0 {
		goto a1
	}
	Fn2144(m, ii)
	a = m.M
a1:
	if ih == 0 {
		goto M
	}
	F8 = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < F8 {
		goto M
	}
	F9 = F8 + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = F9
	if F9 != 0 {
		goto M
	}
	Fn2144(m, ih)
	a = m.M
M:
	goto a
wS:
	afA = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if afA != 1 {
		goto e5
	}
	afB = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ao5 = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	afC = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = afC
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = afB
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ao5
	afD = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if afD != 1 {
		Ga = LW
		goto wU
	}
	afE = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if afE == 3 {
		goto e8
	}
	afF = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	switch afF {
	default:
	case 2:
		goto wV
	case 3:
		goto e8
	}
	afG = 0
	afH = 2
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(afH)
	ij = Fn12722(m, 112)
	a = m.M
	if ij == afG {
		goto wW
	}
	afI = 32
	*(*uint8)(unsafe.Add(a, uint32(ij)+8)) = uint8(afI)
	*(*int64)(unsafe.Add(a, uint32(ij))) = 4294967297
	afJ = 0
	afK = 3
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(afK)
	*(*int32)(unsafe.Add(a, _consts[28])) = ij
e8:
	afL = *(*int32)(unsafe.Add(a, _consts[28]))
	Ga = afL
wU:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Ga + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 200
	Fn9078(m, b+232, b+216, b+248)
	a = m.M
	afM = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if afM == -1 {
		goto wR
	}
	afN = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = afN
	ao6 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao6
	Fn8743(m, b+432)
	a = m.M
	goto wT
wV:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
wW:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	if 1073741823 < nl {
		goto e9
	}
	GM = nl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = GM
	if GM != 0 {
		goto e9
	}
	Fn2144(m, u)
	a = m.M
e9:
	ape = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ape
	Fn9079(m, l0, b+248)
	a = m.M
	eM = b + 392
	iu = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	if iu == 0 {
		goto a2
	}
	GN = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < GN {
		goto a2
	}
	GO = GN + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = GO
	if GO != 0 {
		goto a2
	}
	Fn2144(m, iu)
	a = m.M
a2:
	iv = *(*int32)(unsafe.Add(a, uint32(eM)+16))
	if iv == 0 {
		goto a3
	}
	GP = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < GP {
		goto a3
	}
	GQ = GP + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = GQ
	if GQ != 0 {
		goto a3
	}
	Fn2144(m, iv)
	a = m.M
a3:
	af8 = *(*int32)(unsafe.Add(a, uint32(eM)+20))
	if af8 == 0 {
		goto N
	}
	iw = *(*int32)(unsafe.Add(a, uint32(eM)+28))
	ix = *(*int32)(unsafe.Add(a, uint32(eM)+24))
	if ix == 0 {
		goto a4
	}
	GR = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < GR {
		goto a4
	}
	GS = GR + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = GS
	if GS != 0 {
		goto a4
	}
	Fn2144(m, ix)
	a = m.M
a4:
	if iw == 0 {
		goto N
	}
	GT = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < GT {
		goto N
	}
	GU = GT + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = GU
	if GU != 0 {
		goto N
	}
	Fn2144(m, iw)
	a = m.M
N:
	goto a
wX:
	af7 = *(*int32)(unsafe.Add(a, uint32(u)))
	nl = af7
	goto a9
fa:
	nk = *(*int32)(unsafe.Add(a, uint32(b)+216))
	GH = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741823 < GH {
		goto fb
	}
	GI = GH + -1
	*(*int32)(unsafe.Add(a, uint32(nk))) = GI
	if GI != 0 {
		goto fb
	}
	Fn2144(m, nk)
	a = m.M
fb:
	GJ = nh + 1
	GK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(nf) < uint32(GK) {
		goto wY
	}
	GL = GK
wZ:
	if uint32(GJ) < uint32(GL) {
		ng = ng + 4
		nh = GJ
		goto gj
	}
	goto wX
w0:
	Fn8743(m, b+432)
	a = m.M
	goto fa
gl:
	afS = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if afS != 1 {
		goto fa
	}
	afT = *(*int32)(unsafe.Add(a, uint32(b)+256))
	apc = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	afU = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = afU
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = afT
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = apc
	afV = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if afV != 1 {
		Gu = LF
		goto w1
	}
	afW = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if afW == 3 {
		goto fc
	}
	afX = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	switch afX {
	default:
	case 2:
		goto w2
	case 3:
		goto fc
	}
	afY = 0
	afZ = 2
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(afZ)
	ip = Fn12722(m, 112)
	a = m.M
	if ip == afY {
		goto w3
	}
	af0 = 32
	*(*uint8)(unsafe.Add(a, uint32(ip)+8)) = uint8(af0)
	*(*int64)(unsafe.Add(a, uint32(ip))) = 4294967297
	af1 = 0
	af2 = 3
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(af2)
	*(*int32)(unsafe.Add(a, _consts[28])) = ip
fc:
	af3 = *(*int32)(unsafe.Add(a, _consts[28]))
	Gu = af3
w1:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Gu + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 216
	Fn9078(m, b+64, b+232, b+248)
	a = m.M
	af4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if af4 == -1 {
		goto w0
	}
	af5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af5
	apd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = apd
	Fn8743(m, b+432)
	a = m.M
	goto gm
w2:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w3:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
wY:
	GL = nf
	goto wZ
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = -1
	goto h
gg:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
gf:
	GV = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < GV {
		iy = dV
		iz = b2
		iA = iK
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = GV + 1
	iy = dV
	iz = b2
	iA = iK
	goto p
gb:
	GW = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	agh = *(*int32)(unsafe.Add(a, uint32(eN)))
	dS = *(*int32)(unsafe.Add(a, uint32(agh)+4))
	GX = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < GX {
		goto w4
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = GX + 1
w4:
	*(*int32)(unsafe.Add(a, uint32(iB)+12)) = dS
	agi = Fn8694(m, GW, eN, iB+12)
	a = m.M
	GY = agi & 255
	if GY != 39 {
		GZ = GY
		goto w5
	}
	agj = Fn8695(m, GW, eN)
	a = m.M
	GZ = agj & 255
w5:
	G1 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < G1 {
		goto fd
	}
	G2 = G1 + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = G2
	if G2 != 0 {
		goto fd
	}
	Fn2144(m, dS)
	a = m.M
fd:
	Fn9074(m, l0, GZ, eN, l3, l4)
	a = m.M
	goto gc
gd:
	G3 = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < G3 {
		goto fe
	}
	G4 = G3 + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = G4
	if G4 != 0 {
		goto fe
	}
	Fn2144(m, iC)
	a = m.M
fe:
	goto ge
ga:
	G5 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < G5 {
		iD = dU
		iE = b0
		iF = eQ
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = G5 + 1
	iD = dU
	iE = b0
	iF = eQ
	goto o
f6:
	G6 = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	ago = *(*int32)(unsafe.Add(a, uint32(eO)))
	dT = *(*int32)(unsafe.Add(a, uint32(ago)+4))
	G7 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < G7 {
		goto w6
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = G7 + 1
w6:
	*(*int32)(unsafe.Add(a, uint32(iG)+12)) = dT
	agp = Fn8694(m, G6, eO, iG+12)
	a = m.M
	G8 = agp & 255
	if G8 != 39 {
		G9 = G8
		goto w7
	}
	agq = Fn8695(m, G6, eO)
	a = m.M
	G9 = agq & 255
w7:
	Ha = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < Ha {
		goto ff
	}
	Hb = Ha + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = Hb
	if Hb != 0 {
		goto ff
	}
	Fn2144(m, dT)
	a = m.M
ff:
	Fn9074(m, l0, G9, eO, l3, l4)
	a = m.M
	goto f7
f8:
	Hc = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < Hc {
		goto fg
	}
	Hd = Hc + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = Hd
	if Hd != 0 {
		goto fg
	}
	Fn2144(m, iH)
	a = m.M
fg:
	goto f9
}
func Fn11672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dh, b, bC, di, dj, N, B, bD, dk, bE, C, dl, O, dm, t, aE int32
	var bF, dn, bG, aF, do, dp, dq, dr, bH, P, ds, bI, dt, Q, aG, du int32
	var aH, dv, R, D, dw, S, dx, u, aI, bJ, dy, bK, aJ, dz, dA, dB int32
	var dC, bL, aK, dD, bM, dE, aL, bN, dF, aM, bO, dG, bP, E, dH, T int32
	var dI, v, aN, bQ, dJ, bR, aO, dK, dL, dM, dN, bS, U, dO, bT, dP int32
	var V, aP, dQ, aQ, dR, W, F, dS, X, dT, w, aR, bU, dU, bV, aS int32
	var dV, dW, dX, dY, bW, aT, dZ, bX, d0, aU, bY, d1, aV, bZ, d2, Y int32
	var G, b0, d3, b1, H, d4, Z, d5, x, aW, b2, d6, b3, aX, d7, d8 int32
	var d9, ea, b4, aa, eb, b5, ec, ab, aY, ed, aZ, ee, ac, I, ef, ad int32
	var eg, y, a0, b6, eh, b7, a1, ei, ej, ek, el, b8, a2, em, b9, en int32
	var a3, ca, eo, a4, cb, ep, ae, cc, cd, eq, af, J, ce, er, cf, K int32
	var es, ag, et, z, a5, cg, eu, ch, a6, ev, ew, ex, ey, ci, ah, ez int32
	var cj, eA, ai, a7, eB, a8, eC, aj, L, eD, ak, eE, A, a9, ck, eF int32
	var cl, ba, eG, eH, eI, eJ, cm, bb, eK, cn, eL, bc, co, eM, bd, cp int32
	var eN, eO, al, eP, am, eQ, an, eR, ao, s, eS, cq, c, be, eT, cr int32
	var eU, d, eV, bf, eW, eX, bg, eY, eZ, cs, e0, ct, cu, e1, cv, e2 int32
	var bh, e3, cw, e4, e, e5, bi, e6, e7, bj, e8, e9, cx, fa, cy, cz int32
	var fb, fc, fd, fe, ff, fg, ap, fh, aq, q, fi, cA, f, bk, fj, cB int32
	var fk, g, fl, bl, fm, fn, bm, fo, fp, cC, fq, cD, cE, fr, cF, fs int32
	var bn, ft, cG, fu, h, fv, bo, fw, fx, bp, fy, fz, cH, fA, cI, cJ int32
	var fB, fC, fD, ar, fE, as, p, fF, at, au, cK, fG, fH, i, bq, fI int32
	var cL, fJ, j, fK, br, fL, fM, bs, fN, fO, cM, fP, cN, cO, fQ, cP int32
	var fR, bt, fS, cQ, fT, k, fU, bu, fV, fW, bv, fX, fY, cR, fZ, cS int32
	var cT, f0, f1, f2, av, f3, aw, r, f4, cU, l, bw, f5, cV, f6, n int32
	var f7, bx, f8, f9, by, ga, gb, cW, gc, cX, cY, gd, cZ, ge, bz, gf int32
	var c0, gg, o, gh, bA, gi, gj, bB, gk, gl, c1, gm, c2, c3, gn, gp int32
	var gq, ax, gr, c4, c5, gs, c6, gt, gu, c7, gv, gw, ay, gx, c8, c9 int32
	var gy, da, gz, gA, db, gB, az, dc, gC, aA, gD, dd, de, gE, gF, gG int32
	var df, gH, aB, dg, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, aC, gS int32
	var aD int32
	var gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8 int64
	var g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho int64
	var hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE int64
	var hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU int64
	var hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia int64
	var ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir int64
	var is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH int64
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX int64
	var iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9 int64
	_, _, _, _ = du, dQ, ed, eB
	dh = m.G0
	b = dh - 80
	m.G0 = b
	switch l4 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	Fn11899(m, b, l1, b+64)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(b)))
	if cd == -2 {
		goto J
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = eq
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ha
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(l0))) = cd
a:
	m.G0 = b + 80
	return
K:
	gS = m.G0
	aD = gS - 16
	m.G0 = aD
	*(*int64)(unsafe.Add(a, uint32(aD))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(aD+15)
	Fn8594(m, 16780778, aD, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	gR = m.G0
	aC = gR - 16
	m.G0 = aC
	*(*int64)(unsafe.Add(a, uint32(aC))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(aC+15)
	Fn8594(m, 16780778, aC, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cU = f4 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = cU
	if cU != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	l = l1 + 36
	bw = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(bw) <= uint32(N) {
		goto M
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l)+52))
	cV = 4
	f6 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	n = f6 + N<<(uint(cV)%32)
	f7 = *(*int32)(unsafe.Add(a, uint32(n)))
	switch f7 {
	default:
		cY = cV
	case 2:
		goto N
	case 4, 5:
		goto O
	case 6:
		goto P
	case 7:
		goto Q
	case 8, 9:
		goto f
	}
R:
	*(*int32)(unsafe.Add(a, uint32(n+cY))) = r
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
S:
	gd = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cZ = gd + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = cZ
	ge = *(*int32)(unsafe.Add(a, uint32(b)))
	if ge == -2 {
		goto T
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ip
	goto a
c:
	fF = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = fF + 1
	Fn11898(m, b, l1, l2)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(b)))
	if cK == -2 {
		goto U
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = fG
	hV = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = h0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(l0))) = cK
	goto a
d:
	fi = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cA = fi + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = cA
	if cA != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	f = l1 + 36
	bk = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(bk) <= uint32(Y) {
		goto W
	}
	fj = *(*int32)(unsafe.Add(a, uint32(f)+52))
	cB = 4
	fk = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g = fk + Y<<(uint(cB)%32)
	fl = *(*int32)(unsafe.Add(a, uint32(g)))
	switch fl {
	default:
		cE = cB
	case 2:
		goto X
	case 4, 5:
		goto Y
	case 6:
		goto Z
	case 7:
		goto aa
	case 8, 9:
		goto g
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(g+cE))) = q
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
ac:
	fr = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cF = fr + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = cF
	fs = *(*int32)(unsafe.Add(a, uint32(b)))
	if fs == -2 {
		goto ad
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hM
	goto a
e:
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cq = eS + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = cq
	if cq != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	c = l1 + 36
	be = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(be) <= uint32(ae) {
		goto af
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cr = 4
	eU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = eU + ae<<(uint(cr)%32)
	eV = *(*int32)(unsafe.Add(a, uint32(d)))
	switch eV {
	default:
		cu = cr
	case 2:
		goto ag
	case 4, 5:
		goto ah
	case 6:
		goto ai
	case 7:
		goto aj
	case 8, 9:
		goto h
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(d+cu))) = J
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
al:
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cv = e1 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = cv
	e2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if e2 == -2 {
		goto am
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ho
	goto a
an:
	eR = m.G0
	ao = eR - 16
	m.G0 = ao
	*(*int64)(unsafe.Add(a, uint32(ao))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(ao+15)
	Fn8594(m, 16780778, ao, 19770544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	eQ = m.G0
	an = eQ - 16
	m.G0 = an
	*(*int64)(unsafe.Add(a, uint32(an))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(an+15)
	Fn8594(m, 16780778, an, 19770544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	eP = m.G0
	am = eP - 16
	m.G0 = am
	*(*int64)(unsafe.Add(a, uint32(am))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(am+15)
	Fn8594(m, 16780778, am, 19770544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	eO = m.G0
	al = eO - 16
	m.G0 = al
	*(*int64)(unsafe.Add(a, uint32(al))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(al+15)
	Fn8594(m, 16780778, al, 19770544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn11898(m, b, l1, l2)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b0 == -2 {
		goto ar
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = d3
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = g4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = b0
	goto a
H:
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	di = *(*int32)(unsafe.Add(a, uint32(bC)))
	if di != 1 {
		goto as
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if dj != 0 {
		goto at
	}
as:
	Fn11898(m, b, l1, l2)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	if bD == -2 {
		goto au
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = dk
	gT = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gY
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = bD
	goto a
at:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if l3 != 0 {
		goto av
	}
	if bP != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if E != dH {
		goto n
	}
	T = l1 + 52
	dI = m.G0
	v = dI - 16
	m.G0 = v
	aN = 4
	bQ = *(*int32)(unsafe.Add(a, uint32(T)))
	dJ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bR = bQ << 1
	if uint32(aN) < uint32(bR) {
		goto ax
	}
	aO = aN
ay:
	Fn11529(m, v+aN, bQ, dJ, aO, 4, 16)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if dK != 1 {
		goto az
	}
	dL = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn8633(m, dL, dM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if l3 != 0 {
		goto aA
	}
	if bE != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if C != dl {
		goto o
	}
	O = l1 + 52
	dm = m.G0
	t = dm - 16
	m.G0 = t
	aE = 4
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	dn = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bG = bF << 1
	if uint32(aE) < uint32(bG) {
		goto aC
	}
	aF = aE
aD:
	Fn11529(m, t+aE, bF, dn, aF, 4, 16)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if do != 1 {
		goto aE
	}
	dp = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn8633(m, dp, dq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = dG + 1
	goto a
aA:
	if bE != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if D != dw {
		goto q
	}
	S = l1 + 52
	dx = m.G0
	u = dx - 16
	m.G0 = u
	aI = 4
	bJ = *(*int32)(unsafe.Add(a, uint32(S)))
	dy = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bK = bJ << 1
	if uint32(aI) < uint32(bK) {
		goto aF
	}
	aJ = aI
aG:
	Fn11529(m, u+aI, bJ, dy, aJ, 4, 16)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if dz != 1 {
		goto aH
	}
	dA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn8633(m, dA, dB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	dv = m.G0
	R = dv - 16
	m.G0 = R
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(R+15)
	Fn8594(m, 16780778, R, 19770384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bH = 1
	P = C + bH
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = P
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bI = ds + C<<4
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(bI))) = 7
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if dt != bH {
		r = C
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	du = base.B2i32(uint32(Q) < uint32(aG+P<<4))
	if uint32(Q) < uint32(aG+P<<4) {
		goto aI
	}
	aH = C
aJ:
	if uint32(Q) < uint32(aG+P<<4) {
		bO = aH
		goto p
	}
	r = aH
	goto b
aC:
	aF = bG
	goto aD
aE:
	dr = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(O))) = aF
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = dr
	m.G0 = t + 16
	goto o
aI:
	aH = Q
	goto aJ
q:
	bL = 1
	aK = D + bL
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = aK
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bM = dD + D<<4
	*(*int64)(unsafe.Add(a, uint32(bM)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(bM))) = 6
	dE = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if dE != bL {
		r = D
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	dF = base.B2i32(uint32(aL) < uint32(bN+aK<<4))
	if uint32(aL) < uint32(bN+aK<<4) {
		goto aK
	}
	aM = D
aL:
	if dF == 0 {
		r = aM
		goto b
	}
	bO = aM
	goto p
aF:
	aJ = bK
	goto aG
aH:
	dC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(S))) = aJ
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = dC
	m.G0 = u + 16
	goto q
aK:
	aM = aL
	goto aL
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = d2 + 1
	goto a
av:
	if bP != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if F != dS {
		goto s
	}
	X = l1 + 52
	dT = m.G0
	w = dT - 16
	m.G0 = w
	aR = 4
	bU = *(*int32)(unsafe.Add(a, uint32(X)))
	dU = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bV = bU << 1
	if uint32(aR) < uint32(bV) {
		goto aM
	}
	aS = aR
aN:
	Fn11529(m, w+aR, bU, dU, aS, 4, 16)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if dV != 1 {
		goto aO
	}
	dW = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn8633(m, dW, dX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	dR = m.G0
	W = dR - 16
	m.G0 = W
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(W+15)
	Fn8594(m, 16780778, W, 19770384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bS = 1
	U = E + bS
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = U
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bT = dO + E<<4
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(bT))) = 7
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if dP != bS {
		p = E
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	dQ = base.B2i32(uint32(V) < uint32(aP+U<<4))
	if uint32(V) < uint32(aP+U<<4) {
		goto aP
	}
	aQ = E
aQ:
	if uint32(V) < uint32(aP+U<<4) {
		bZ = aQ
		goto r
	}
	p = aQ
	goto c
ax:
	aO = bR
	goto ay
az:
	dN = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = aO
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = dN
	m.G0 = v + 16
	goto n
aP:
	aQ = V
	goto aQ
s:
	bW = 1
	aT = F + bW
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = aT
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bX = dZ + F<<4
	*(*int64)(unsafe.Add(a, uint32(bX)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(bX))) = 6
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if d0 != bW {
		p = F
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	d1 = base.B2i32(uint32(aU) < uint32(bY+aT<<4))
	if uint32(aU) < uint32(bY+aT<<4) {
		goto aR
	}
	aV = F
aS:
	if d1 == 0 {
		p = aV
		goto c
	}
	bZ = aV
	goto r
aM:
	aS = bV
	goto aN
aO:
	dY = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(X))) = aS
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = dY
	m.G0 = w + 16
	goto s
aR:
	aV = aU
	goto aS
ar:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if l3 != 0 {
		goto aT
	}
	if b1 != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if H != d4 {
		goto t
	}
	Z = l1 + 52
	d5 = m.G0
	x = d5 - 16
	m.G0 = x
	aW = 4
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	d6 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	b3 = b2 << 1
	if uint32(aW) < uint32(b3) {
		goto aV
	}
	aX = aW
aW:
	Fn11529(m, x+aW, b2, d6, aX, 4, 16)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if d7 != 1 {
		goto aX
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn8633(m, d8, d9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	ep = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = ep + 1
	goto a
aT:
	if b1 != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if I != ef {
		goto v
	}
	ad = l1 + 52
	eg = m.G0
	y = eg - 16
	m.G0 = y
	a0 = 4
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	eh = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	b7 = b6 << 1
	if uint32(a0) < uint32(b7) {
		goto aY
	}
	a1 = a0
aZ:
	Fn11529(m, y+a0, b6, eh, a1, 4, 16)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ei != 1 {
		goto a0
	}
	ej = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn8633(m, ej, ek)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	ee = m.G0
	ac = ee - 16
	m.G0 = ac
	*(*int64)(unsafe.Add(a, uint32(ac))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(ac+15)
	Fn8594(m, 16780778, ac, 19770384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	b4 = 1
	aa = H + b4
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = aa
	eb = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	b5 = eb + H<<4
	*(*int64)(unsafe.Add(a, uint32(b5)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(b5))) = 7
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ec != b4 {
		q = H
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ed = base.B2i32(uint32(ab) < uint32(aY+aa<<4))
	if uint32(ab) < uint32(aY+aa<<4) {
		goto a1
	}
	aZ = H
a2:
	if uint32(ab) < uint32(aY+aa<<4) {
		cb = aZ
		goto u
	}
	q = aZ
	goto d
aV:
	aX = b3
	goto aW
aX:
	ea = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aX
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = ea
	m.G0 = x + 16
	goto t
a1:
	aZ = ab
	goto a2
v:
	b8 = 1
	a2 = I + b8
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = a2
	em = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	b9 = em + I<<4
	*(*int64)(unsafe.Add(a, uint32(b9)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(b9))) = 6
	en = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if en != b8 {
		q = I
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	eo = base.B2i32(uint32(a3) < uint32(ca+a2<<4))
	if uint32(a3) < uint32(ca+a2<<4) {
		goto a3
	}
	a4 = I
a4:
	if eo == 0 {
		q = a4
		goto d
	}
	cb = a4
	goto u
aY:
	a1 = b7
	goto aZ
a0:
	el = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(ad))) = a1
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = el
	m.G0 = y + 16
	goto v
a3:
	a4 = a3
	goto a4
J:
	Fn11898(m, b, l1, l2)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(b)))
	if ce != -2 {
		er = *(*int32)(unsafe.Add(a, uint32(b)+60))
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = er
		hb = *(*int64)(unsafe.Add(a, uint32(b)+52))
		*(*int64)(unsafe.Add(a, uint32(l0)+52)) = hb
		hc = *(*int64)(unsafe.Add(a, uint32(b)+44))
		*(*int64)(unsafe.Add(a, uint32(l0)+44)) = hc
		hd = *(*int64)(unsafe.Add(a, uint32(b)+36))
		*(*int64)(unsafe.Add(a, uint32(l0)+36)) = hd
		he = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = he
		hf = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hf
		hg = *(*int64)(unsafe.Add(a, uint32(b)+12))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hg
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
		*(*int32)(unsafe.Add(a, uint32(l0))) = ce
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if l3 != 0 {
		goto a5
	}
	if cf != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	es = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if K != es {
		goto w
	}
	ag = l1 + 52
	et = m.G0
	z = et - 16
	m.G0 = z
	a5 = 4
	cg = *(*int32)(unsafe.Add(a, uint32(ag)))
	eu = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ch = cg << 1
	if uint32(a5) < uint32(ch) {
		goto a7
	}
	a6 = a5
a8:
	Fn11529(m, z+a5, cg, eu, a6, 4, 16)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ev != 1 {
		goto a9
	}
	ew = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn8633(m, ew, ex)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = eN + 1
	goto a
a5:
	if cf != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	eD = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if L != eD {
		goto y
	}
	ak = l1 + 52
	eE = m.G0
	A = eE - 16
	m.G0 = A
	a9 = 4
	ck = *(*int32)(unsafe.Add(a, uint32(ak)))
	eF = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cl = ck << 1
	if uint32(a9) < uint32(cl) {
		goto ba
	}
	ba = a9
bb:
	Fn11529(m, A+a9, ck, eF, ba, 4, 16)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if eG != 1 {
		goto bc
	}
	eH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Fn8633(m, eH, eI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	eC = m.G0
	aj = eC - 16
	m.G0 = aj
	*(*int64)(unsafe.Add(a, uint32(aj))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(aj+15)
	Fn8594(m, 16780778, aj, 19770384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ci = 1
	ah = K + ci
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = ah
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	cj = ez + K<<4
	*(*int64)(unsafe.Add(a, uint32(cj)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(cj))) = 7
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if eA != ci {
		s = K
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	eB = base.B2i32(uint32(ai) < uint32(a7+ah<<4))
	if uint32(ai) < uint32(a7+ah<<4) {
		goto bd
	}
	a8 = K
be:
	if uint32(ai) < uint32(a7+ah<<4) {
		cp = a8
		goto x
	}
	s = a8
	goto e
a7:
	a6 = ch
	goto a8
a9:
	ey = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a6
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ey
	m.G0 = z + 16
	goto w
bd:
	a8 = ai
	goto be
y:
	cm = 1
	bb = L + cm
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = bb
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	cn = eK + L<<4
	*(*int64)(unsafe.Add(a, uint32(cn)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(cn))) = 6
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if eL != cm {
		s = L
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	co = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	eM = base.B2i32(uint32(bc) < uint32(co+bb<<4))
	if uint32(bc) < uint32(co+bb<<4) {
		goto bf
	}
	bd = L
bg:
	if eM == 0 {
		s = bd
		goto e
	}
	cp = bd
	goto x
ba:
	ba = cl
	goto bb
bc:
	eJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ba
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = eJ
	m.G0 = A + 16
	goto y
bf:
	bd = bc
	goto bg
bh:
	fh = m.G0
	aq = fh - 16
	m.G0 = aq
	*(*int64)(unsafe.Add(a, uint32(aq))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(aq+15)
	Fn8594(m, 16780778, aq, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	fg = m.G0
	ap = fg - 16
	m.G0 = ap
	*(*int64)(unsafe.Add(a, uint32(ap))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(ap+15)
	Fn8594(m, 16780778, ap, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cu = 12
	goto ak
z:
	cs = eT + 4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cs
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e0 == 0 {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(cs+be<<4) <= uint32(ct) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto al
aj:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bg != eY {
		goto bi
	}
	Fn11551(m, d+4)
	a = m.M
bi:
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(eZ+bg<<2))) = J
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bg + 1
	goto z
ai:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bf != eW {
		goto bj
	}
	Fn11551(m, d+4)
	a = m.M
bj:
	eX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(eX+bf<<2))) = J
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bf + 1
	goto z
ag:
	Fn8594(m, 19773752, 73, 19773788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn8611(m, ae, be, 19773736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	if cv != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	bh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(bh) <= uint32(af) {
		goto bk
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cw = 4
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = e4 + af<<(uint(cw)%32)
	e5 = *(*int32)(unsafe.Add(a, uint32(e)))
	switch e5 {
	default:
		cz = cw
	case 2:
		goto bl
	case 4, 5:
		goto bm
	case 6:
		goto bn
	case 7:
		goto bo
	case 8, 9:
		goto i
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(e+cz))) = s
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
bq:
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = fb + 1
	fc = *(*int32)(unsafe.Add(a, uint32(b)))
	if fc == -2 {
		goto br
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hw
	goto a
bm:
	cz = 12
	goto bp
A:
	cx = e3 + 4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cx
	fa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fa == 0 {
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(cx+bh<<4) <= uint32(cy) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto bq
bo:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bj != e8 {
		goto bs
	}
	Fn11551(m, e+4)
	a = m.M
bs:
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e9+bj<<2))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bj + 1
	goto A
bn:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bi != e6 {
		goto bt
	}
	Fn11551(m, e+4)
	a = m.M
bt:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e7+bi<<2))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bi + 1
	goto A
bl:
	Fn8594(m, 19773752, 73, 19773788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn8611(m, af, bh, 19773736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	fd = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if fd != 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Fn11675(m, b, l1+36, s, J)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = fe + 1
	ff = *(*int32)(unsafe.Add(a, uint32(b)))
	if ff == -2 {
		goto bv
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hE
	goto a
bu:
	Fn9144(m, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto a
bw:
	fE = m.G0
	as = fE - 16
	m.G0 = as
	*(*int64)(unsafe.Add(a, uint32(as))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(as+15)
	Fn8594(m, 16780778, as, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	fD = m.G0
	ar = fD - 16
	m.G0 = ar
	*(*int64)(unsafe.Add(a, uint32(ar))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(ar+15)
	Fn8594(m, 16780778, ar, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cE = 12
	goto ab
B:
	cC = fj + 4
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = cC
	fq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fq == 0 {
		goto g
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(cC+bk<<4) <= uint32(cD) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto ac
aa:
	bm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bm != fo {
		goto bx
	}
	Fn11551(m, g+4)
	a = m.M
bx:
	fp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(fp+bm<<2))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bm + 1
	goto B
Z:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bl != fm {
		goto by
	}
	Fn11551(m, g+4)
	a = m.M
by:
	fn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(fn+bl<<2))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bl + 1
	goto B
X:
	Fn8594(m, 19773752, 73, 19773788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn8611(m, Y, bk, 19773736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if cF != 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	bn = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(bn) <= uint32(q) {
		goto bz
	}
	ft = *(*int32)(unsafe.Add(a, uint32(f)+52))
	cG = 4
	fu = *(*int32)(unsafe.Add(a, uint32(f)+20))
	h = fu + q<<(uint(cG)%32)
	fv = *(*int32)(unsafe.Add(a, uint32(h)))
	switch fv {
	default:
		cJ = cG
	case 2:
		goto bA
	case 4, 5:
		goto bB
	case 6:
		goto bC
	case 7:
		goto bD
	case 8, 9:
		goto j
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(h+cJ))) = G
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
bF:
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = fB + 1
	fC = *(*int32)(unsafe.Add(a, uint32(b)))
	if fC == -2 {
		goto bG
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hU
	goto a
bB:
	cJ = 12
	goto bE
C:
	cH = ft + 4
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = cH
	fA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fA == 0 {
		goto j
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(cH+bn<<4) <= uint32(cI) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto bF
bD:
	bp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bp != fy {
		goto bH
	}
	Fn11551(m, h+4)
	a = m.M
bH:
	fz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(fz+bp<<2))) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bp + 1
	goto C
bC:
	bo = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bo != fw {
		goto bI
	}
	Fn11551(m, h+4)
	a = m.M
bI:
	fx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(fx+bo<<2))) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bo + 1
	goto C
bA:
	Fn8594(m, 19773752, 73, 19773788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	Fn8611(m, q, bn, 19773736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto a
U:
	fH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if fH != 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	i = l1 + 36
	bq = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(bq) <= uint32(p) {
		goto bK
	}
	fI = *(*int32)(unsafe.Add(a, uint32(i)+52))
	cL = 4
	fJ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	j = fJ + p<<(uint(cL)%32)
	fK = *(*int32)(unsafe.Add(a, uint32(j)))
	switch fK {
	default:
		cO = cL
	case 2:
		goto bL
	case 4, 5:
		goto bM
	case 6:
		goto bN
	case 7:
		goto bO
	case 8, 9:
		goto k
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(j+cO))) = au
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
bQ:
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cP = fQ + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = cP
	fR = *(*int32)(unsafe.Add(a, uint32(b)))
	if fR == -2 {
		goto bR
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h8
	goto a
bS:
	f3 = m.G0
	aw = f3 - 16
	m.G0 = aw
	*(*int64)(unsafe.Add(a, uint32(aw))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(aw+15)
	Fn8594(m, 16780778, aw, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	f2 = m.G0
	av = f2 - 16
	m.G0 = av
	*(*int64)(unsafe.Add(a, uint32(av))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(av+15)
	Fn8594(m, 16780778, av, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	cO = 12
	goto bP
D:
	cM = fI + 4
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = cM
	fP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fP == 0 {
		goto k
	}
	cN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(cM+bq<<4) <= uint32(cN) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto bQ
bO:
	bs = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bs != fN {
		goto bT
	}
	Fn11551(m, j+4)
	a = m.M
bT:
	fO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(fO+bs<<2))) = au
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bs + 1
	goto D
bN:
	br = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if br != fL {
		goto bU
	}
	Fn11551(m, j+4)
	a = m.M
bU:
	fM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(fM+br<<2))) = au
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = br + 1
	goto D
bL:
	Fn8594(m, 19773752, 73, 19773788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	Fn8611(m, p, bq, 19773736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	if cP != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	bt = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(bt) <= uint32(at) {
		goto bV
	}
	fS = *(*int32)(unsafe.Add(a, uint32(i)+52))
	cQ = 4
	fT = *(*int32)(unsafe.Add(a, uint32(i)+20))
	k = fT + at<<(uint(cQ)%32)
	fU = *(*int32)(unsafe.Add(a, uint32(k)))
	switch fU {
	default:
		cT = cQ
	case 2:
		goto bW
	case 4, 5:
		goto bX
	case 6:
		goto bY
	case 7:
		goto bZ
	case 8, 9:
		goto l
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(k+cT))) = p
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
b1:
	f0 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f0 + 1
	f1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if f1 == -2 {
		goto b2
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ih
	goto a
bX:
	cT = 12
	goto b0
E:
	cR = fS + 4
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = cR
	fZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fZ == 0 {
		goto l
	}
	cS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(cR+bt<<4) <= uint32(cS) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto b1
bZ:
	bv = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bv != fX {
		goto b3
	}
	Fn11551(m, k+4)
	a = m.M
b3:
	fY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(fY+bv<<2))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bv + 1
	goto E
bY:
	bu = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bu != fV {
		goto b4
	}
	Fn11551(m, k+4)
	a = m.M
b4:
	fW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(fW+bu<<2))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bu + 1
	goto E
bW:
	Fn8594(m, 19773752, 73, 19773788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	Fn8611(m, at, bt, 19773736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto a
O:
	cY = 12
	goto R
F:
	cW = f5 + 4
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = cW
	gc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gc == 0 {
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(cW+bw<<4) <= uint32(cX) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto S
Q:
	by = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if by != ga {
		goto b5
	}
	Fn11551(m, n+4)
	a = m.M
b5:
	gb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(gb+by<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = by + 1
	goto F
P:
	bx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bx != f8 {
		goto b6
	}
	Fn11551(m, n+4)
	a = m.M
b6:
	f9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(f9+bx<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bx + 1
	goto F
N:
	Fn8594(m, 19773752, 73, 19773788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn8611(m, N, bw, 19773736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if cZ != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	bz = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(bz) <= uint32(r) {
		goto b7
	}
	gf = *(*int32)(unsafe.Add(a, uint32(l)+52))
	c0 = 4
	gg = *(*int32)(unsafe.Add(a, uint32(l)+20))
	o = gg + r<<(uint(c0)%32)
	gh = *(*int32)(unsafe.Add(a, uint32(o)))
	switch gh {
	default:
		c3 = c0
	case 2:
		goto b8
	case 4, 5:
		goto b9
	case 6:
		goto ca
	case 7:
		goto cb
	case 8, 9:
		goto m
	}
cc:
	*(*int32)(unsafe.Add(a, uint32(o+c3))) = B
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
cd:
	gn = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = gn + 1
	gp = *(*int32)(unsafe.Add(a, uint32(b)))
	if gp == -2 {
		goto ce
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ix
	goto a
b9:
	c3 = 12
	goto cc
G:
	c1 = gf + 4
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = c1
	gm = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gm == 0 {
		goto m
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(c1+bz<<4) <= uint32(c2) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto cd
cb:
	bB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bB != gk {
		goto cf
	}
	Fn11551(m, o+4)
	a = m.M
cf:
	gl = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(gl+bB<<2))) = B
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bB + 1
	goto G
ca:
	bA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	gi = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bA != gi {
		goto cg
	}
	Fn11551(m, o+4)
	a = m.M
cg:
	gj = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(gj+bA<<2))) = B
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bA + 1
	goto G
b8:
	Fn8594(m, 19773752, 73, 19773788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	Fn8611(m, r, bz, 19773736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	if l3 != 0 {
		goto ch
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if gq != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	gr = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if ax != gr {
		goto cj
	}
	Fn11669(m, l1+52)
	a = m.M
cj:
	c4 = 1
	c5 = ax + c4
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = c5
	gs = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	c6 = gs + ax<<4
	*(*int64)(unsafe.Add(a, uint32(c6)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(c6))) = 7
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if gt != c4 {
		goto ck
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(c7) < uint32(gu+c5<<4) {
		goto cl
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
cm:
	gv = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = gv + 1
cn:
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(b)))
	if dc == -2 {
		goto co
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iE
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l0))) = dc
	goto a
ch:
	gw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if gw != 0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	gx = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if ay != gx {
		goto cq
	}
	Fn11669(m, l1+52)
	a = m.M
cq:
	c8 = 1
	c9 = ay + c8
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = c9
	gy = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	da = gy + ay<<4
	*(*int64)(unsafe.Add(a, uint32(da)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(da))) = 6
	gz = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if gz != c8 {
		goto cr
	}
	gA = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	db = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(db) < uint32(gA+c9<<4) {
		goto cs
	}
cr:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
ct:
	gB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = gB + 1
	goto cn
ci:
	Fn9144(m, 19770384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto cm
cp:
	Fn9144(m, 19770544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto ct
co:
	gC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if gC != 0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	gD = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if aA != gD {
		goto cv
	}
	Fn11669(m, l1+52)
	a = m.M
cv:
	dd = 1
	de = aA + dd
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = de
	gE = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(gE+aA<<4))) = 0
	gF = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if gF != dd {
		goto cw
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	df = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(df) < uint32(gG+de<<4) {
		goto cx
	}
cw:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
cy:
	gH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = gH + 1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(b)))
	if dg == -2 {
		goto cz
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iL
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0))) = dg
	goto a
cu:
	Fn9144(m, 19770496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto cy
cz:
	gI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if gI != 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Fn11675(m, b, l1+36, az, B)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = gJ + 1
	gK = *(*int32)(unsafe.Add(a, uint32(b)))
	if gK == -2 {
		goto cB
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iT
	goto a
cA:
	Fn9144(m, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	gL = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if gL != 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Fn11675(m, b, l1+36, az, aB)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = gM + 1
	gN = *(*int32)(unsafe.Add(a, uint32(b)))
	if gN == -2 {
		goto cD
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i1
	goto a
cC:
	Fn9144(m, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	gO = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if gO != 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Fn11675(m, b, l1+36, r, aB)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = gP + 1
	gQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if gQ == -2 {
		goto cF
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i9
	goto a
cE:
	Fn9144(m, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto a
}
func Fn11898(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var wn, b, wo, wp, ds, wq, el, wr, by, gQ, ms, ws, mt, gR, wt, wu int32
	var wv, ww, mu, mv, wx, wy, wz, mw, wA, em, gS, mx, wB, wC, dt, wD int32
	var en, wE, bz, gT, my, wF, mz, gU, wG, wH, wI, wJ, gV, mA, wK, mB int32
	var wL, wM, mC, mD, mE, mF, wN, wO, mG, mH, du, wP, eo, wQ, bA, gW int32
	var mI, wR, mJ, gX, wS, wT, wU, wV, gY, mK, wW, mL, wX, wY, mM, mN int32
	var mO, wZ, gZ, mP, mQ, g0, g1, g2, cR, aD, w0, dv, w1, ep, w2, bB int32
	var g3, mR, w3, mS, g4, w4, w5, w6, w7, mT, mU, w8, w9, xa, mV, xb int32
	var xc, bC, cS, dw, g5, xd, cT, xe, xf, bD, g6, mW, xg, mX, g7, xh int32
	var xi, xj, xk, eq, mY, mZ, xl, m0, xm, xn, m1, xo, er, m2, g8, cU int32
	var xp, xq, bE, g9, m3, xr, m4, ha, xs, xt, xu, xv, hb, m5, xw, m6 int32
	var xx, xy, m7, bF, es, et, xz, m8, hc, hd, xA, m9, xB, Q, xC, he int32
	var xD, xE, hf, xF, xG, na, xH, nb, nc, xI, nd, xJ, xK, eu, xL, ne int32
	var xM, nf, hg, dx, ng, xN, nh, xO, xP, dy, xQ, ev, xR, bG, hh, ni int32
	var xS, nj, hi, xT, xU, xV, xW, nk, nl, xX, nm, xY, xZ, nn, x0, ew int32
	var dz, x1, ex, x2, bH, hj, no, x3, np, hk, x4, x5, x6, x7, nq, nr int32
	var x8, ns, x9, ya, nt, nu, yb, yc, yd, ye, yf, yg, yh, G, ey, hl int32
	var nv, yi, yj, yk, yl, nw, ym, yn, yo, yp, hm, nx, hn, ny, ho, yq int32
	var dA, yr, ez, ys, bI, hp, nz, yt, nA, hq, yu, yv, yw, yx, nB, nC int32
	var yy, yz, yA, nD, yB, yC, yD, cV, H, cW, dB, dC, yE, yF, nE, yG int32
	var nF, nG, nH, eA, hr, yH, yI, hs, ht, yJ, nI, yK, R, yL, hu, yM int32
	var yN, hv, yO, yP, nJ, yQ, nK, nL, yR, yS, aE, bJ, nM, nN, nO, cX int32
	var nP, nQ, yT, eB, yU, yV, yW, hw, hx, nR, nS, hy, nT, nU, yX, nV int32
	var nW, hz, nX, hA, hB, nY, yY, dD, yZ, eC, y0, bK, hC, nZ, y1, n0 int32
	var hD, y2, y3, y4, y5, n1, n2, y6, y7, y8, n3, y9, za, zb, n4, n5 int32
	var n6, bL, zc, zd, aF, ze, eD, zf, bM, hE, n7, zg, n8, hF, zh, zi int32
	var zj, zk, n9, aG, zl, oa, ob, zm, oc, zn, zo, od, zp, eE, zq, bN int32
	var hG, oe, zr, of, hH, zs, zt, zu, zv, zw, og, oh, zx, zy, oi, zz int32
	var zA, oj, zB, zC, zD, zE, zF, zG, zH, zI, zJ, zK, zL, bO, hI, ok int32
	var hJ, ol, om, zM, zN, zO, zP, zQ, zR, zS, on, oo, bP, zT, op, hK int32
	var dE, oq, or, os, zU, ot, ou, zV, aH, dF, cY, dG, bQ, dH, I, hL int32
	var S, hM, hN, hO, bR, eF, ov, zW, zX, zY, aI, ow, ox, eG, oy, zZ int32
	var eH, z0, bS, hP, oz, z1, oA, hQ, z2, z3, z4, z5, z6, oB, z7, cZ int32
	var z8, eI, z9, bT, hR, oC, Aa, oD, hS, Ab, Ac, Ad, Ae, oE, oF, Af int32
	var Ag, Ah, oG, c0, oH, oI, oJ, y, eJ, bU, hT, oK, aJ, bV, dI, hU int32
	var hV, hW, hX, oL, eK, T, aK, dJ, oM, ae, aL, hY, eL, oN, c1, dK int32
	var Ai, Aj, bW, hZ, oO, Ak, oP, h0, Al, Am, An, Ao, Ap, h1, Aq, eM int32
	var Ar, bX, h2, oQ, As, oR, h3, At, Au, Av, Aw, Ax, h4, bY, oS, c2 int32
	var oT, oU, oV, z, eN, oW, bZ, h5, oX, aM, b0, h6, eO, h7, h8, h9 int32
	var Ay, b1, ia, oY, Az, oZ, ib, AA, AB, AC, AD, AE, ic, id, AF, aN int32
	var eP, AG, j, eQ, AH, k, AI, dL, AJ, AK, b2, ie, o0, AL, o1, ig int32
	var AM, AN, AO, AP, ih, o2, AQ, o3, AR, AS, o4, AT, dM, AU, AV, b3 int32
	var ii, o5, AW, o6, ij, AX, AY, AZ, A0, o7, o8, A1, ik, A2, A3, o9 int32
	var pa, A4, A5, eR, il, A6, eS, A7, b4, im, pb, A8, pc, in, pd, A9 int32
	var Ba, Bb, Bc, Bd, eT, Be, c3, aO, b5, Bf, Bg, eU, Bh, l, pe, pf int32
	var io, Bi, Bj, dN, Bk, Bl, b6, ip, pg, Bm, ph, iq, Bn, Bo, Bp, Bq int32
	var pi, pj, Br, ir, Bs, Bt, pk, is, aP, pl, it, Bu, Bv, dO, Bw, Bx int32
	var c4, pm, By, Bz, BA, BB, pn, BC, eV, iu, po, BD, eW, BE, b7, iv int32
	var pp, BF, pq, iw, pr, BG, BH, BI, BJ, BK, eX, eY, BL, BM, eZ, BN int32
	var n, e0, BO, o, BP, e1, c5, ps, BQ, BR, BS, BT, pt, BU, BV, pu int32
	var ix, iy, e2, pv, dP, pw, BW, BX, c6, U, iz, px, BY, e3, py, pz int32
	var pA, iA, iB, pB, pC, BZ, e4, pD, pE, pF, pG, pH, B0, aQ, pI, B1 int32
	var e5, B2, b8, iC, pJ, B3, pK, iD, B4, B5, B6, B7, B8, e6, iE, pL int32
	var aj, pM, B9, Ca, pN, c7, dQ, Cb, Cc, b9, iF, pO, Cd, pP, iG, Ce int32
	var Cf, Cg, Ch, Ci, e7, pQ, Cj, e8, Ck, p, pR, Cl, Cm, aR, Cn, e9 int32
	var Co, fa, Cp, fb, Cq, fc, Cr, fd, Cs, fe, Ct, Cu, ff, Cv, fg, Cw int32
	var fh, Cx, fi, Cy, fj, af, aS, Cz, iH, fk, CA, CB, dR, CC, fl, CD int32
	var ca, iI, pS, CE, pT, iJ, CF, CG, CH, CI, pU, pV, CJ, CK, CL, pW int32
	var CM, CN, fm, CO, CP, CQ, pX, cb, pY, CR, fn, iK, CS, CT, fo, pZ int32
	var p0, CU, CV, CW, CX, CY, CZ, C0, C1, r, C2, fp, p1, iL, C3, C4 int32
	var C5, p2, p3, C6, p4, C7, p5, C8, C9, Da, Db, Dc, iM, az, c8, aA int32
	var c9, Dd, dS, De, Df, p6, Dg, iN, da, iO, p7, p8, p9, J, qa, aT int32
	var iP, qb, qc, dT, qd, qe, qf, qg, Dh, dU, Di, Dj, qh, Dk, iQ, db int32
	var iR, qi, qj, qk, K, ql, aU, iS, qm, qn, dV, qo, qp, qq, qr, Dl int32
	var fq, Dm, s, Dn, dW, Do, fr, Dp, fs, qs, Dq, iT, iU, Dr, qt, qu int32
	var Ds, Dt, qv, ft, qw, Du, Dv, iV, qx, Dw, Dx, Dy, iW, qy, qz, qA int32
	var iX, qB, fu, qC, qD, qE, qF, qG, iY, Dz, DA, fv, qH, fw, cc, w int32
	var iZ, fx, fy, i0, i1, i2, fz, DB, DC, A, DD, DE, DF, DG, DH, DI int32
	var DJ, DK, DL, DM, DN, DO, i3, i4, DP, i5, qI, qJ, qK, DQ, DR, fA int32
	var DS, cd, i6, qL, DT, qM, i7, DU, DV, DW, DX, DY, fB, qN, i8, d int32
	var c, dc, h, i9, ja, dd, jb, dX, jc, jd, DZ, ce, aV, u, N, qO int32
	var dY, fC, ag, qP, dZ, D0, je, jf, d0, jg, D1, fD, jh, ji, V, aW int32
	var qQ, jj, C, B, ak, jk, qR, qS, L, D2, qT, jl, v, ah, qU, O int32
	var W, de, qV, df, qW, qX, fE, D3, aX, aB, qY, D4, D5, cf, jm, qZ int32
	var D6, q0, jn, D7, D8, D9, Ea, q1, q2, Eb, Ec, Ed, cg, jo, q3, Ee int32
	var q4, jp, Ef, Eg, Eh, Ei, q5, q6, q7, jq, Ej, fF, Ek, ch, jr, q8 int32
	var El, q9, js, Em, En, Eo, Ep, Eq, jt, Er, d1, ra, aY, dg, Es, Et int32
	var ci, ju, rb, Eu, rc, jv, Ev, Ew, Ex, Ey, Ez, jw, rd, EA, aZ, EB int32
	var a0, EC, ED, EE, re, d2, d3, jx, jy, rf, rg, rh, ri, rj, rk, rl int32
	var rm, fG, rn, ro, rp, rq, rr, rs, rt, ru, rv, al, am, an, ao, ap int32
	var aq, ar, as, at, au, X, fH, EF, fI, EG, cj, jz, rw, EH, rx, jA int32
	var EI, EJ, EK, EL, EM, jB, jC, dh, E, a1, q, P, fJ, ry, d4, rz int32
	var di, dj, EN, rA, rB, EO, EP, ck, jD, rC, EQ, rD, jE, ER, ES, ET int32
	var EU, rE, rF, EV, EW, EX, cl, jF, rG, EY, rH, jG, EZ, E0, E1, E2 int32
	var rI, jH, rJ, rK, fK, E3, cm, jI, rL, E4, rM, jJ, E5, E6, E7, E8 int32
	var E9, fL, d5, fM, rN, fN, jK, rO, d6, rP, rQ, dk, F, d7, jL, fO int32
	var rR, rS, rT, Fa, jM, rU, rV, rW, rX, Fb, Fc, cn, jN, rY, Fd, rZ int32
	var jO, Fe, Ff, Fg, Fh, r0, r1, Fi, Fj, Fk, co, jP, r2, Fl, r3, jQ int32
	var Fm, Fn, Fo, Fp, Fq, jR, r4, jS, r5, a2, jT, Fr, Fs, cp, jU, r6 int32
	var Ft, r7, jV, Fu, Fv, Fw, Fx, Fy, jW, jX, Fz, fP, FA, cq, jY, r8 int32
	var FB, r9, jZ, FC, FD, FE, FF, sa, sb, a3, j0, FG, FH, cr, j1, sc int32
	var FI, sd, j2, FJ, FK, FL, FM, FN, j3, j4, j5, j6, se, FO, a4, FP int32
	var a5, FQ, a6, FR, a7, FS, a8, FT, j7, sf, j8, sg, FU, FV, FW, a9 int32
	var j9, sh, ba, dl, FX, FY, cs, ka, si, FZ, sj, kb, F0, F1, F2, F3 int32
	var F4, kc, sk, sl, sm, sn, F5, kd, so, F6, bb, F7, bc, F8, bd, F9 int32
	var be, ke, Ga, fQ, Gb, ct, kf, sp, Gc, sq, kg, Gd, Ge, Gf, Gg, Gh int32
	var kh, bf, dm, Gi, Gj, cu, ki, sr, Gk, ss, kj, Gl, Gm, Gn, Go, Gp int32
	var kk, st, su, sv, Gq, kl, Gr, bg, Gs, bh, Gt, bi, Gu, bj, sw, Gv int32
	var Gw, sx, Gx, Gy, sy, Gz, bk, sz, GA, GB, cv, km, sA, GC, sB, kn int32
	var GD, GE, GF, GG, sC, sD, GH, GI, GJ, cw, ko, sE, GK, sF, kp, GL int32
	var GM, GN, GO, GP, kq, sG, kr, sH, ks, GQ, fR, GR, cx, kt, sI, GS int32
	var sJ, ku, GT, GU, GV, GW, GX, kv, kw, kx, aC, sK, bl, dn, GY, GZ int32
	var cy, ky, sL, G1, sM, kz, G2, G3, G4, G5, G6, kA, sN, sO, sP, sQ int32
	var G7, kB, G8, bm, G9, bn, Ha, bo, Hb, bp, d8, d9, ea, eb, sR, Hc int32
	var kC, sS, sT, sU, sV, sW, fS, Hd, bq, sX, kD, kE, He, x, sY, Hf int32
	var Hg, cz, kF, sZ, Hh, s0, kG, Hi, Hj, Hk, Hl, Hm, kH, s1, Hn, Ho int32
	var Hp, cA, kI, s2, Hq, s3, kJ, Hr, Hs, Ht, Hu, Hv, kK, s4, s5, s6 int32
	var s7, Hw, s8, kL, kM, Hx, br, kN, Hy, Hz, cB, kO, s9, HA, ta, kP int32
	var HB, HC, HD, HE, HF, kQ, HG, bs, HH, bt, HI, bu, kR, fT, ec, kS int32
	var kT, kU, kV, do, kW, kX, HJ, HK, HL, HM, fU, HN, fV, HO, fW, HP int32
	var cC, HQ, ed, HR, HS, tb, HT, kY, tc, kZ, td, te, fX, k0, tf, k1 int32
	var tg, th, HU, fY, HV, cD, k2, ti, HW, tj, k3, HX, HY, HZ, H0, H1 int32
	var k4, k5, k6, tk, k7, H2, H3, fZ, H4, f0, H5, cE, k8, tl, H6, tm int32
	var k9, H7, H8, H9, Ia, tn, to, Ib, la, Ic, Id, tp, Ie, If, f1, Ig int32
	var Ih, av, Ii, Ij, aw, Ik, i, e, g, Il, Im, In, tq, Io, Ip, f2 int32
	var Iq, f3, Ir, Is, It, Iu, f4, Iv, cF, lb, tr, Iw, ts, lc, Ix, Iy int32
	var Iz, IA, IB, IC, f5, f6, tt, f7, tu, ID, tv, f8, tw, IE, tx, IF int32
	var f9, ty, ld, IG, ga, IH, II, le, IJ, IK, cG, lf, tz, IL, tA, lg int32
	var tB, IM, IN, IO, IP, IQ, tC, tD, tE, IR, lh, IS, IT, cH, li, tF int32
	var IU, tG, lj, IV, IW, IX, IY, IZ, tH, tI, I0, I1, tJ, I2, tK, lk int32
	var ee, ll, I3, tL, I4, tM, tN, I5, bv, tO, tP, tQ, lm, I6, tR, I7 int32
	var I8, gb, I9, t, Ja, gc, tS, ln, Jb, Jc, Jd, tT, tU, Je, tV, Jf int32
	var lo, Jg, Jh, Ji, gd, Jj, ge, Jk, lp, Jl, Jm, ef, tW, Jn, eg, tX int32
	var Jo, tY, tZ, t0, Jp, lq, lr, ls, Jq, bw, Jr, gf, Js, cI, lt, t1 int32
	var Jt, t2, lu, Ju, Jv, Jw, Jx, t3, dp, Jy, t4, t5, Jz, t6, JA, JB int32
	var gg, JC, t7, JD, gh, JE, cJ, lv, t8, JF, t9, lw, JG, JH, JI, JJ int32
	var JK, ua, ub, JL, JM, uc, JN, JO, Y, ud, gi, ue, gj, lx, JP, JQ int32
	var gk, uf, ug, ly, JR, JS, uh, ui, uj, lz, JT, JU, cK, dq, uk, ul int32
	var lA, um, eh, JV, JW, JX, JY, un, JZ, ai, J0, J1, cL, lB, uo, J2 int32
	var up, lC, J3, J4, J5, J6, lD, uq, J7, ur, J8, J9, us, Ka, Kb, ut int32
	var lE, lF, Kc, uu, Kd, Z, Ke, lG, Kf, Kg, lH, Kh, Ki, uv, Kj, uw int32
	var ux, Kk, Kl, uy, Km, lI, Kn, Ko, bx, Kp, gl, Kq, gm, Kr, Ks, uz int32
	var gn, Kt, lJ, lK, Ku, uA, Kv, aa, Kw, lL, Kx, Ky, lM, Kz, KA, uB int32
	var KB, uC, uD, KC, KD, KE, KF, KG, gp, KH, gq, KI, KJ, uE, KK, KL int32
	var ei, KM, gr, KN, cM, lN, uF, KO, uG, lO, KP, KQ, KR, KS, uH, uI int32
	var KT, KU, KV, uJ, KW, KX, dr, KY, ej, KZ, K0, uK, K1, lP, lQ, lR int32
	var uL, lS, lT, lU, uM, gs, K2, K3, gt, K4, cN, lV, uN, K5, uO, lW int32
	var K6, K7, K8, K9, La, Lb, uP, lX, lY, lZ, uQ, l3, Lc, Ld, gu, Le int32
	var gv, Lf, cO, l4, uR, Lg, uS, l5, Lh, Li, Lj, Lk, uT, uU, Ll, l6 int32
	var Lm, Ln, uV, Lo, Lp, gw, Lq, Lr, gx, Ls, ax, Lt, gy, gz, uW, Lu int32
	var Lv, ay, Lw, gA, Lx, cP, l7, uX, Ly, uY, l8, Lz, LA, LB, LC, uZ int32
	var u0, LD, LE, LF, u1, LG, LH, u2, l9, D, ma, LI, u3, LJ, ab, LK int32
	var mb, LL, LM, mc, LN, LO, u4, LP, u5, u6, LQ, u7, LR, md, me, LS int32
	var u8, LT, ac, LU, mf, LV, LW, mg, LX, LY, u9, LZ, va, vb, L0, vc int32
	var Ma, mh, mi, Mb, vd, Mc, ad, Md, mj, Me, Mf, mk, Mg, Mh, ve, Mi int32
	var vf, vg, Mj, Mk, Ml, gB, Mm, gC, Mn, gD, Mo, gE, vh, Mp, ek, Mq int32
	var gF, Mr, cQ, ml, vi, Ms, vj, mm, Mt, Mu, Mv, Mw, vk, vl, Mx, vm int32
	var My, Mz, vn, MA, MB, MC, gG, vo, vp, MD, f int32
	var ME, MF, MG, MH, MI, MJ, MK, ML, MM, MN, MO, MP, MQ, MR, MS, MT int64
	var MU, MV, MW, MX, MY, MZ, M0, M1, M2, M3, M4, M5, M6, M7, M8, M9 int64
	var Na, Nb, Nc, Nd, Ne, Nf, Ng, Nh, Ni, Nj, Nk, Nl, Nm, Nn, No, Np int64
	var Nq, Nr, Ns, Nt, Nu, Nv, Nw, Nx, Ny, Nz, NA, NB, NC, ND, NE, NF int64
	var NG, NH, NI, NJ, NK, NL, NM, NN, NO, NP, NQ, NR, NS, NT, NU, NV int64
	var NW, NX, NY, NZ, N0, N1, N2, N3, N4, N5, N6, N7, N8, N9, Oa, Ob int64
	var Oc, Od, Oe, Of, Og, Oh, Oi, Oj, Ok, Ol, Om, On, Oo, Op, Oq, Or int64
	var Os, Ot, Ou, Ov, vq, Ow, Ox, Oy, Oz, OA, OB, OC, vr, gH, vs, vt int64
	var gI, vu, vv, OD, OE, gJ, vw, vx, OF, vy, vz, OG, OH, OI, OJ, OK int64
	var OL, OM, ON, OO, OP, gK, vA, vB, gL, vC, vD, vE, gM, vF, vG, vH int64
	var OQ, OR, OS, OT, OU, OV, OW, vI, OX, OY, OZ, O0, O1, O2, O3, O4 int64
	var O5, O6, O7, O8, O9, Pa, Pb, Pc, Pd, Pe, Pf, Pg, Ph, Pi, Pj, Pk int64
	var gN, gO, Pl, Pm, Pn, mn, Po, Pp, Pq, vJ, Pr, Ps, vK, vL, vM, vN int64
	var Pt, vO, mo, mp, mq, Pu, Pv, vP, vQ, vR, vS, vT, Pw, vU, vV, vW int64
	var vX, Px, vY, vZ, v0, v1, v2, Py, Pz, v3, v4, v5, v6, v7, gP, v8 int64
	var PA, PB, v9, wa, wb, PC, PD, wc, wd, PE, PF, PG, PH, PI, PJ, PK int64
	var PL, PM, PN, PO, PP, PQ, PR, PS, PT, we, PU, PV, PW, PX, PY, PZ int64
	var P0, P1, P2, P3, P4, P5, P6, P7, P8, P9, Qa, Qb, Qc, Qd, Qe, Qf int64
	var Qg, wf, wg, wh, mr, wi, wj, wk, Qh, wl, Qi, Qj, Qk, Ql, Qm, Qn int64
	var Qo, Qp, wm, Qq, Qr, Qs, Qt, Qu, Qv, Qw, Qx, Qy, Qz, QA, QB, QC int64
	var QD, QE, QF, QG, QH, QI, QJ, QK, QL, QM, QN, QO, QP, QQ, QR, QS int64
	var QT, QU, QV, QW, QX, QY, QZ, Q0, Q1, Q2 int64
	_, _, _, _ = D1, EC, ED, EE
	wn = m.G0
	b = wn - 480
	m.G0 = b
	wo = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch wo {
	default:
	case 1:
		goto b7
	case 2:
		goto b8
	case 3:
		goto b9
	case 4:
		goto ca
	case 5:
		goto cb
	case 6:
		goto cc
	case 7:
		goto cd
	}
	wp = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if wp != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	wq = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if ds != wq {
		goto D
	}
	el = l1 + 52
	wr = m.G0
	by = wr - 16
	m.G0 = by
	gQ = 4
	ms = *(*int32)(unsafe.Add(a, uint32(el)))
	ws = *(*int32)(unsafe.Add(a, uint32(el)+4))
	mt = ms << 1
	if uint32(gQ) < uint32(mt) {
		goto cf
	}
	gR = gQ
cg:
	Fn11529(m, by+gQ, ms, ws, gR, 4, 16)
	a = m.M
	wt = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if wt != 1 {
		goto ch
	}
	wu = *(*int32)(unsafe.Add(a, uint32(by)+8))
	wv = *(*int32)(unsafe.Add(a, uint32(by)+12))
	Fn8633(m, wu, wv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = f + 480
	return
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = vo
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = vp
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	MD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = MD + 1
	f = b
	goto a
F:
	Mp = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if Mp != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	Mq = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if ek != Mq {
		goto G
	}
	gF = l1 + 52
	Mr = m.G0
	cQ = Mr - 16
	m.G0 = cQ
	ml = 4
	vi = *(*int32)(unsafe.Add(a, uint32(gF)))
	Ms = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	vj = vi << 1
	if uint32(ml) < uint32(vj) {
		goto cj
	}
	mm = ml
ck:
	Fn11529(m, cQ+ml, vi, Ms, mm, 4, 16)
	a = m.M
	Mt = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	if Mt != 1 {
		goto cl
	}
	Mu = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	Mv = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	Fn8633(m, Mu, Mv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Lt = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Lt + 1
	Fn11898(m, b+416, l1, xO)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(b)+424))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+420))
	uW = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if uW == -2 {
		goto cm
	}
	Lu = *(*int32)(unsafe.Add(a, uint32(b)+476))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = Lu
	Qz = *(*int64)(unsafe.Add(a, uint32(b)+468))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = Qz
	QA = *(*int64)(unsafe.Add(a, uint32(b)+460))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = QA
	QB = *(*int64)(unsafe.Add(a, uint32(b)+452))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = QB
	QC = *(*int64)(unsafe.Add(a, uint32(b)+444))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = QC
	QD = *(*int64)(unsafe.Add(a, uint32(b)+436))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = QD
	QE = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = QE
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gy
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gz
	*(*int32)(unsafe.Add(a, uint32(l0))) = uW
	f = b
	goto a
cn:
	Fn8594(m, 19779544, 81, 19770176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	Ls = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Ls + 1
	f = b
	goto a
b8:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Cz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Cz != 0 {
		goto co
	}
	if af == 0 {
		goto cp
	}
	iH = af << 3
	fk = aS + iH
	CA = *(*int32)(unsafe.Add(a, uint32(fk+-4)))
	if 127 < uint32(CA) {
		goto cq
	}
cp:
	CB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if CB != 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	CC = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dR != CC {
		goto I
	}
	fl = l1 + 52
	CD = m.G0
	ca = CD - 16
	m.G0 = ca
	iI = 4
	pS = *(*int32)(unsafe.Add(a, uint32(fl)))
	CE = *(*int32)(unsafe.Add(a, uint32(fl)+4))
	pT = pS << 1
	if uint32(iI) < uint32(pT) {
		goto cs
	}
	iJ = iI
ct:
	Fn11529(m, ca+iI, pS, CE, iJ, 4, 16)
	a = m.M
	CF = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	if CF != 1 {
		goto cu
	}
	CG = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	CH = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	Fn8633(m, CG, CH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	Cy = m.G0
	fj = Cy - 16
	m.G0 = fj
	*(*int64)(unsafe.Add(a, uint32(fj))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(fj+15)
	Fn8594(m, 16780778, fj, 19770496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	Cx = m.G0
	fi = Cx - 16
	m.G0 = fi
	*(*int64)(unsafe.Add(a, uint32(fi))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(fi+15)
	Fn8594(m, 16780778, fi, 19770528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	Cw = m.G0
	fh = Cw - 16
	m.G0 = fh
	*(*int64)(unsafe.Add(a, uint32(fh))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(fh+15)
	Fn8594(m, 16780778, fh, 19770528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	Cv = m.G0
	fg = Cv - 16
	m.G0 = fg
	*(*int64)(unsafe.Add(a, uint32(fg))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(fg+15)
	Fn8594(m, 16780778, fg, 19770496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	Cu = m.G0
	ff = Cu - 16
	m.G0 = ff
	*(*int64)(unsafe.Add(a, uint32(ff))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(ff+15)
	Fn8594(m, 16780778, ff, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	Ct = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(ne)<<2)+uint32(_consts[44])))
	vh = Ct
	goto F
cA:
	Cs = m.G0
	fe = Cs - 16
	m.G0 = fe
	*(*int64)(unsafe.Add(a, uint32(fe))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(fe+15)
	Fn8594(m, 16780778, fe, 19770544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	Cr = m.G0
	fd = Cr - 16
	m.G0 = fd
	*(*int64)(unsafe.Add(a, uint32(fd))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(fd+15)
	Fn8594(m, 16780778, fd, 19770496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	Cq = m.G0
	fc = Cq - 16
	m.G0 = fc
	*(*int64)(unsafe.Add(a, uint32(fc))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(fc+15)
	Fn8594(m, 16780778, fc, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aE == 0 {
		goto J
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	nM = aE & 3
	nN = 0
	if uint32(aE) < 4 {
		nR = nN
		nS = nN
		goto cD
	}
	nO = 0
	cX = bJ
	nP = nO
	nQ = nO
cE:
	yT = *(*int32)(unsafe.Add(a, uint32(cX)))
	eB = 1
	yU = *(*int32)(unsafe.Add(a, uint32(cX+28)))
	yV = *(*int32)(unsafe.Add(a, uint32(cX+56)))
	yW = *(*int32)(unsafe.Add(a, uint32(cX+84)))
	hw = nP + base.B2i32(yT == eB) + base.B2i32(yU == eB) + base.B2i32(yV == eB) + base.B2i32(yW == eB)
	hx = nQ + 4
	if aE&-4 != hx {
		cX = cX + 112
		nP = hw
		nQ = hx
		goto cE
	}
	if nM == 0 {
		hz = hw
		goto cF
	}
	nR = hw
	nS = hx
cD:
	hy = bJ + nS*28
	nT = nR
	nU = nM
cG:
	yX = *(*int32)(unsafe.Add(a, uint32(hy)))
	nV = nT + base.B2i32(yX == 1)
	nW = nU + -1
	if nW != 0 {
		hy = hy + 28
		nT = nV
		nU = nW
		goto cG
	}
	hz = nV
cF:
	nX = aE * 28
	if uint32(hz) < 2 {
		goto cH
	}
	if uint32(aE) <= uint32(hz) {
		goto cI
	}
cH:
	Fn11898(m, b+352, l1, bJ)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(b)+360))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+356))
	nY = *(*int32)(unsafe.Add(a, uint32(b)+352))
	switch nY + 3 {
	case 0:
		goto J
	case 1:
		goto cJ
	default:
	}
	zb = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = zb
	Ns = *(*int64)(unsafe.Add(a, uint32(b)+404))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = Ns
	Nt = *(*int64)(unsafe.Add(a, uint32(b)+396))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = Nt
	Nu = *(*int64)(unsafe.Add(a, uint32(b)+388))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = Nu
	Nv = *(*int64)(unsafe.Add(a, uint32(b)+380))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = Nv
	Nw = *(*int64)(unsafe.Add(a, uint32(b)+372))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = Nw
	Nx = *(*int64)(unsafe.Add(a, uint32(b)+364))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Nx
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hA
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hB
	*(*int32)(unsafe.Add(a, uint32(l0))) = nY
	f = b
	goto a
cc:
	G = b + 156
	ey = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	nv = ey + hl*28
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if yi == 1 {
		goto cK
	}
	if hl == 0 {
		goto l
	}
	Fn11898(m, b+144, l1, ey)
	a = m.M
	yj = *(*int32)(unsafe.Add(a, uint32(b)+152))
	yk = *(*int32)(unsafe.Add(a, uint32(b)+148))
	yl = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hm = yl
	nx = ey + 28
	hn = yj
	ny = nv
	ho = yk
cL:
	switch hm + 3 {
	case 0:
		goto l
	case 1:
		goto cM
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hn
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ho
	*(*int32)(unsafe.Add(a, uint32(l0))) = hm
	yD = *(*int32)(unsafe.Add(a, uint32(G)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = yD
	MW = *(*int64)(unsafe.Add(a, uint32(G)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = MW
	MX = *(*int64)(unsafe.Add(a, uint32(G)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = MX
	MY = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = MY
	MZ = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = MZ
	M0 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = M0
	M1 = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = M1
	f = b
	goto a
cb:
	ye = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	yf = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	yg = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	yh = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn11903(m, l0, l1, ye, yf, yg, yh)
	a = m.M
	f = b
	goto a
ca:
	nf = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if dx != 0 {
		goto K
	}
	if nf == 0 {
		goto K
	}
	if hg == 1 {
		goto cN
	}
K:
	if nf == 0 {
		goto cO
	}
	ng = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if dx == hg {
		goto cP
	}
	xN = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	Fn11907(m, l0, l1, ng, xN, dx, hg)
	a = m.M
	f = b
	goto a
b9:
	xL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ne = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(xL)<<2)+uint32(_consts[45])))
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if xM == 1 {
		goto cz
	}
	vh = ne
	goto F
b7:
	em = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	mx = em + gS
	wB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if wB == 1 {
		goto cQ
	}
	if gS == 0 {
		goto L
	}
	wC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if wC != 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	ME = int64(*(*uint8)(unsafe.Add(a, uint32(em))))
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	wD = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dt != wD {
		goto M
	}
	en = l1 + 52
	wE = m.G0
	bz = wE - 16
	m.G0 = bz
	gT = 4
	my = *(*int32)(unsafe.Add(a, uint32(en)))
	wF = *(*int32)(unsafe.Add(a, uint32(en)+4))
	mz = my << 1
	if uint32(gT) < uint32(mz) {
		goto cR
	}
	gU = gT
cS:
	Fn11529(m, bz+gT, my, wF, gU, 4, 16)
	a = m.M
	wG = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if wG != 1 {
		goto cT
	}
	wH = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	wI = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	Fn8633(m, wH, wI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	mu = 1
	mv = ds + mu
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = mv
	wx = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(wx+ds<<4))) = 0
	wy = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if wy != mu {
		goto H
	}
	wz = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	mw = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(wz+mv<<4) <= uint32(mw) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = mw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	wA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = wA + 1
	f = b
	goto a
cf:
	gR = mt
	goto cg
ch:
	ww = *(*int32)(unsafe.Add(a, uint32(by)+8))
	*(*int32)(unsafe.Add(a, uint32(el))) = gR
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = ww
	m.G0 = by + 16
	goto D
cU:
	bC = mP
	cS = mQ
	dw = g0
	g5 = g1
cV:
	xd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if xd == 1 {
		goto cW
	}
	if bC == cS {
		goto N
	}
	if g5 != 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	MG = int64(*(*uint8)(unsafe.Add(a, uint32(bC))))
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	xe = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if cT != xe {
		goto O
	}
	xf = m.G0
	bD = xf - 16
	m.G0 = bD
	g6 = 4
	mW = *(*int32)(unsafe.Add(a, uint32(aD)))
	xg = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	mX = mW << 1
	if uint32(g6) < uint32(mX) {
		goto cY
	}
	g7 = g6
cZ:
	Fn11529(m, bD+g6, mW, xg, g7, 4, 16)
	a = m.M
	xh = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if xh != 1 {
		goto c0
	}
	xi = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	xj = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	Fn8633(m, xi, xj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g2
	*(*int32)(unsafe.Add(a, uint32(l0))) = gZ
	f = b
	goto a
L:
	w0 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if w0 != 0 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	w1 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dv != w1 {
		goto P
	}
	ep = l1 + 52
	w2 = m.G0
	bB = w2 - 16
	m.G0 = bB
	g3 = 4
	mR = *(*int32)(unsafe.Add(a, uint32(ep)))
	w3 = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	mS = mR << 1
	if uint32(g3) < uint32(mS) {
		goto c2
	}
	g4 = g3
c3:
	Fn11529(m, bB+g3, mR, w3, g4, 4, 16)
	a = m.M
	w4 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if w4 != 1 {
		goto c4
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	w6 = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	Fn8633(m, w5, w6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = g1
	if gZ != -2 {
		goto c1
	}
	cR = l1 + 36
	aD = l1 + 52
	goto cU
cQ:
	if gS == 0 {
		goto L
	}
	wO = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if wO != 0 {
		goto cw
	}
	mG = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = mG
	mH = mx + mG
	MF = int64(*(*uint8)(unsafe.Add(a, uint32(mH))))
	du = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	wP = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if du != wP {
		goto R
	}
	eo = l1 + 52
	wQ = m.G0
	bA = wQ - 16
	m.G0 = bA
	gW = 4
	mI = *(*int32)(unsafe.Add(a, uint32(eo)))
	wR = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	mJ = mI << 1
	if uint32(gW) < uint32(mJ) {
		goto c5
	}
	gX = gW
c6:
	Fn11529(m, bA+gW, mI, wR, gX, 4, 16)
	a = m.M
	wS = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if wS != 1 {
		goto c7
	}
	wT = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	wU = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	Fn8633(m, wT, wU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	gV = 1
	mA = dt + gV
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = mA
	wK = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	mB = wK + dt<<4
	*(*int64)(unsafe.Add(a, uint32(mB)+4)) = ME * 1103806595072
	*(*int32)(unsafe.Add(a, uint32(mB))) = gV
	wL = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if wL != gV {
		goto c8
	}
	wM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	mC = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(mC) < uint32(wM+mA<<4) {
		mD = 38
		mE = mC
		goto c9
	}
c8:
	mD = -2
	mE = dt
c9:
	mF = 1
	wN = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	gZ = mD
	mP = em + mF
	mQ = mx
	g0 = dt
	g1 = wN + mF
	g2 = mE
	goto Q
cR:
	gU = mz
	goto cS
cT:
	wJ = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	*(*int32)(unsafe.Add(a, uint32(en))) = gU
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = wJ
	m.G0 = bz + 16
	goto M
R:
	gY = 1
	mK = du + gY
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = mK
	wW = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	mL = wW + du<<4
	*(*int64)(unsafe.Add(a, uint32(mL)+4)) = MF * 1103806595072
	*(*int32)(unsafe.Add(a, uint32(mL))) = gY
	wX = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if wX != gY {
		goto da
	}
	wY = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	mM = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(mM) < uint32(wY+mK<<4) {
		mN = 38
		mO = mM
		goto db
	}
da:
	mN = -2
	mO = du
db:
	wZ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	gZ = mN
	mP = em
	mQ = mH
	g0 = du
	g1 = wZ + 1
	g2 = mO
	goto Q
c5:
	gX = mJ
	goto c6
c7:
	wV = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	*(*int32)(unsafe.Add(a, uint32(eo))) = gX
	*(*int32)(unsafe.Add(a, uint32(eo)+4)) = wV
	m.G0 = bA + 16
	goto R
P:
	mT = 1
	mU = dv + mT
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = mU
	w8 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(w8+dv<<4))) = 0
	w9 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if w9 != mT {
		goto S
	}
	xa = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	mV = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(xa+mU<<4) <= uint32(mV) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = mV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	xb = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = xb + 1
	f = b
	goto a
c2:
	g4 = mS
	goto c3
c4:
	w7 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	*(*int32)(unsafe.Add(a, uint32(ep))) = g4
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = w7
	m.G0 = bB + 16
	goto P
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dv
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	xc = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = xc + 1
	f = b
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	f = b
	goto a
dc:
	xK = m.G0
	eu = xK - 16
	m.G0 = eu
	*(*int64)(unsafe.Add(a, uint32(eu))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(eu+15)
	Fn8594(m, 16780778, eu, 19770528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	MI = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = MI
	MJ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = MJ
	MK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = MK
	ML = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ML
	MM = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = MM
	MN = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = MN
	MO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = MO
	MP = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = MP
	f = b
	goto a
g:
	xz = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m8 = xz + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = m8
	if m8 != 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	hc = b + 416
	hd = *(*int32)(unsafe.Add(a, uint32(cR)+24))
	if uint32(hd) <= uint32(dw) {
		goto de
	}
	xA = *(*int32)(unsafe.Add(a, uint32(cR)+52))
	m9 = 4
	xB = *(*int32)(unsafe.Add(a, uint32(cR)+20))
	Q = xB + dw<<(uint(m9)%32)
	xC = *(*int32)(unsafe.Add(a, uint32(Q)))
	switch xC {
	default:
		nc = m9
	case 2:
		goto df
	case 4, 5:
		goto dg
	case 6:
		goto dh
	case 7:
		goto di
	case 8, 9:
		goto m
	}
dj:
	*(*int32)(unsafe.Add(a, uint32(Q+nc))) = bF
m:
	*(*int32)(unsafe.Add(a, uint32(hc))) = -2
dk:
	xI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	nd = xI + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = nd
	xJ = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if xJ != -2 {
		goto dl
	}
	bC = es
	cS = et
	dw = bF
	g5 = nd
	goto cV
cW:
	if bC == cS {
		goto N
	}
	if g5 != 0 {
		goto dc
	}
	m2 = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = m2
	g8 = cS + m2
	MH = int64(*(*uint8)(unsafe.Add(a, uint32(g8))))
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	xp = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if cU != xp {
		goto T
	}
	xq = m.G0
	bE = xq - 16
	m.G0 = bE
	g9 = 4
	m3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	xr = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	m4 = m3 << 1
	if uint32(g9) < uint32(m4) {
		goto dm
	}
	ha = g9
dn:
	Fn11529(m, bE+g9, m3, xr, ha, 4, 16)
	a = m.M
	xs = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if xs != 1 {
		goto do
	}
	xt = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	xu = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	Fn8633(m, xt, xu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	xo = m.G0
	er = xo - 16
	m.G0 = er
	*(*int64)(unsafe.Add(a, uint32(er))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(er+15)
	Fn8594(m, 16780778, er, 19770528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	eq = 1
	mY = bC + eq
	mZ = cT + eq
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = mZ
	xl = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	m0 = xl + cT<<4
	*(*int64)(unsafe.Add(a, uint32(m0)+4)) = MG * 1103806595072
	*(*int32)(unsafe.Add(a, uint32(m0))) = eq
	xm = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if xm != eq {
		bF = cT
		es = mY
		et = cS
		goto g
	}
	xn = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m1 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(xn+mZ<<4) <= uint32(m1) {
		bF = cT
		es = mY
		et = cS
		goto g
	}
	vo = cT
	vp = m1
	goto E
cY:
	g7 = mX
	goto cZ
c0:
	xk = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	*(*int32)(unsafe.Add(a, uint32(aD))) = g7
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = xk
	m.G0 = bD + 16
	goto O
T:
	hb = 1
	m5 = cU + hb
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = m5
	xw = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	m6 = xw + cU<<4
	*(*int64)(unsafe.Add(a, uint32(m6)+4)) = MH * 1103806595072
	*(*int32)(unsafe.Add(a, uint32(m6))) = hb
	xx = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if xx != hb {
		bF = cU
		es = bC
		et = g8
		goto g
	}
	xy = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m7 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(m7) < uint32(xy+m5<<4) {
		vo = cU
		vp = m7
		goto E
	}
	bF = cU
	es = bC
	et = g8
	goto g
dm:
	ha = m4
	goto dn
do:
	xv = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	*(*int32)(unsafe.Add(a, uint32(aD))) = ha
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = xv
	m.G0 = bE + 16
	goto T
dg:
	nc = 12
	goto dj
U:
	na = xA + 4
	*(*int32)(unsafe.Add(a, uint32(cR)+52)) = na
	xH = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	if xH == 0 {
		goto m
	}
	nb = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	if uint32(na+hd<<4) <= uint32(nb) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(hc)+4)) = nb
	*(*int32)(unsafe.Add(a, uint32(hc))) = 38
	goto dk
di:
	hf = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	xF = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if hf != xF {
		goto dp
	}
	Fn11551(m, Q+4)
	a = m.M
dp:
	xG = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(xG+hf<<2))) = bF
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = hf + 1
	goto U
dh:
	he = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	xD = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if he != xD {
		goto dq
	}
	Fn11551(m, Q+4)
	a = m.M
dq:
	xE = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(xE+he<<2))) = bF
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = he + 1
	goto U
df:
	Fn8594(m, 19773752, 73, 19773788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
de:
	Fn8611(m, dw, hd, 19773736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	goto dd
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ng
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = l1
	Fn11899(m, l0, l1, b+416)
	a = m.M
	f = b
	goto a
cO:
	yc = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	yd = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	Fn11672(m, l0, l1, yc, yd, dx)
	a = m.M
	f = b
	goto a
cN:
	nh = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	xO = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	xP = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	if xP != 0 {
		goto dr
	}
	if nh != 0 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	xQ = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dy != xQ {
		goto V
	}
	ev = l1 + 52
	xR = m.G0
	bG = xR - 16
	m.G0 = bG
	hh = 4
	ni = *(*int32)(unsafe.Add(a, uint32(ev)))
	xS = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	nj = ni << 1
	if uint32(hh) < uint32(nj) {
		goto dt
	}
	hi = hh
du:
	Fn11529(m, bG+hh, ni, xS, hi, 4, 16)
	a = m.M
	xT = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if xT != 1 {
		goto dv
	}
	xU = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	xV = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	Fn8633(m, xU, xV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = nu
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	yb = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = yb + 1
	f = b
	goto a
dr:
	if nh != 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	x1 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dz != x1 {
		goto X
	}
	ex = l1 + 52
	x2 = m.G0
	bH = x2 - 16
	m.G0 = bH
	hj = 4
	no = *(*int32)(unsafe.Add(a, uint32(ex)))
	x3 = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	np = no << 1
	if uint32(hj) < uint32(np) {
		goto dw
	}
	hk = hj
dx:
	Fn11529(m, bH+hj, no, x3, hk, 4, 16)
	a = m.M
	x4 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if x4 != 1 {
		goto dy
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	x6 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	Fn8633(m, x5, x6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ds:
	x0 = m.G0
	ew = x0 - 16
	m.G0 = ew
	*(*int64)(unsafe.Add(a, uint32(ew))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(ew+15)
	Fn8594(m, 16780778, ew, 19770384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	nk = 1
	nl = dy + nk
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = nl
	xX = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	nm = xX + dy<<4
	*(*int64)(unsafe.Add(a, uint32(nm)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(nm))) = 7
	xY = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if xY != nk {
		ax = dy
		goto f
	}
	xZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	nn = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(nn) < uint32(xZ+nl<<4) {
		nu = nn
		goto W
	}
	ax = dy
	goto f
dt:
	hi = nj
	goto du
dv:
	xW = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	*(*int32)(unsafe.Add(a, uint32(ev))) = hi
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = xW
	m.G0 = bG + 16
	goto V
X:
	nq = 1
	nr = dz + nq
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = nr
	x8 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ns = x8 + dz<<4
	*(*int64)(unsafe.Add(a, uint32(ns)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(ns))) = 6
	x9 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if x9 != nq {
		ax = dz
		goto f
	}
	ya = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	nt = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(ya+nr<<4) <= uint32(nt) {
		ax = dz
		goto f
	}
	nu = nt
	goto W
dw:
	hk = np
	goto dx
dy:
	x7 = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	*(*int32)(unsafe.Add(a, uint32(ex))) = hk
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = x7
	m.G0 = bH + 16
	goto X
cM:
	cV = l1 + 36
	H = b + 428
	cW = nx
	dB = hn
	dC = ny
dz:
	yE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if yE == 1 {
		goto dA
	}
	if cW == dC {
		goto Y
	}
	Fn11898(m, b+416, l1, cW)
	a = m.M
	M2 = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b))) = M2
	M3 = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = M3
	M4 = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = M4
	M5 = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = M5
	M6 = *(*int64)(unsafe.Add(a, uint32(H)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = M6
	M7 = *(*int64)(unsafe.Add(a, uint32(H)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = M7
	yF = *(*int32)(unsafe.Add(a, uint32(H)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yF
	nF = cW + 28
	nG = dC
dB:
	nH = *(*int32)(unsafe.Add(a, uint32(b)+424))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+420))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if hr == -2 {
		goto dC
	}
	if hr != -3 {
		goto dD
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ho
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	f = b
	goto a
l:
	yq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if yq != 0 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	yr = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dA != yr {
		goto Z
	}
	ez = l1 + 52
	ys = m.G0
	bI = ys - 16
	m.G0 = bI
	hp = 4
	nz = *(*int32)(unsafe.Add(a, uint32(ez)))
	yt = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	nA = nz << 1
	if uint32(hp) < uint32(nA) {
		goto dE
	}
	hq = hp
dF:
	Fn11529(m, bI+hp, nz, yt, hq, 4, 16)
	a = m.M
	yu = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if yu != 1 {
		goto dG
	}
	yv = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	yw = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	Fn8633(m, yv, yw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	if hl == 0 {
		goto l
	}
	nw = nv + -28
	Fn11898(m, b+416, l1, nw)
	a = m.M
	MQ = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(G))) = MQ
	MR = *(*int64)(unsafe.Add(a, uint32(b)+436))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = MR
	MS = *(*int64)(unsafe.Add(a, uint32(b)+444))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = MS
	MT = *(*int64)(unsafe.Add(a, uint32(b)+452))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = MT
	MU = *(*int64)(unsafe.Add(a, uint32(b)+460))
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = MU
	MV = *(*int64)(unsafe.Add(a, uint32(b)+468))
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = MV
	ym = *(*int32)(unsafe.Add(a, uint32(b)+476))
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = ym
	yn = *(*int32)(unsafe.Add(a, uint32(b)+424))
	yo = *(*int32)(unsafe.Add(a, uint32(b)+420))
	yp = *(*int32)(unsafe.Add(a, uint32(b)+416))
	hm = yp
	nx = ey
	hn = yn
	ny = nw
	ho = yo
	goto cL
Z:
	nB = 1
	nC = dA + nB
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = nC
	yy = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(yy+dA<<4))) = 0
	yz = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if yz != nB {
		goto aa
	}
	yA = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	nD = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(yA+nC<<4) <= uint32(nD) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = nD
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	yB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = yB + 1
	f = b
	goto a
dE:
	hq = nA
	goto dF
dG:
	yx = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	*(*int32)(unsafe.Add(a, uint32(ez))) = hq
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = yx
	m.G0 = bI + 16
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	yC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = yC + 1
	f = b
	goto a
dC:
	yI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if yI != 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	hs = b + 416
	ht = *(*int32)(unsafe.Add(a, uint32(cV)+24))
	if uint32(ht) <= uint32(dB) {
		goto dH
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(cV)+52))
	nI = 4
	yK = *(*int32)(unsafe.Add(a, uint32(cV)+20))
	R = yK + dB<<(uint(nI)%32)
	yL = *(*int32)(unsafe.Add(a, uint32(R)))
	switch yL {
	default:
		nL = nI
	case 2:
		goto dI
	case 4, 5:
		goto dJ
	case 6:
		goto dK
	case 7:
		goto dL
	case 8, 9:
		goto n
	}
dM:
	*(*int32)(unsafe.Add(a, uint32(R+nL))) = eA
n:
	*(*int32)(unsafe.Add(a, uint32(hs))) = -2
dN:
	yR = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = yR + 1
	yS = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if yS == -2 {
		goto dO
	}
	Nk = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = Nk
	Nl = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = Nl
	Nm = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = Nm
	Nn = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Nn
	No = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = No
	Np = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Np
	Nq = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Nq
	Nr = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Nr
	f = b
	goto a
dD:
	yH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = yH
	Ne = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = Ne
	Nf = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = Nf
	Ng = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = Ng
	Nh = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = Nh
	Ni = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = Ni
	Nj = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Nj
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = nH
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eA
	*(*int32)(unsafe.Add(a, uint32(l0))) = hr
	f = b
	goto a
dA:
	if cW == dC {
		goto Y
	}
	nE = dC + -28
	Fn11898(m, b+416, l1, nE)
	a = m.M
	M8 = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b))) = M8
	M9 = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = M9
	Na = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Na
	Nb = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Nb
	Nc = *(*int64)(unsafe.Add(a, uint32(H)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Nc
	Nd = *(*int64)(unsafe.Add(a, uint32(H)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Nd
	yG = *(*int32)(unsafe.Add(a, uint32(H)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yG
	nF = cW
	nG = nE
	goto dB
dJ:
	nL = 12
	goto dM
ab:
	nJ = yJ + 4
	*(*int32)(unsafe.Add(a, uint32(cV)+52)) = nJ
	yQ = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	if yQ == 0 {
		goto n
	}
	nK = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	if uint32(nJ+ht<<4) <= uint32(nK) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(hs)+4)) = nK
	*(*int32)(unsafe.Add(a, uint32(hs))) = 38
	goto dN
dL:
	hv = *(*int32)(unsafe.Add(a, uint32(R)+12))
	yO = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if hv != yO {
		goto dP
	}
	Fn11551(m, R+4)
	a = m.M
dP:
	yP = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(yP+hv<<2))) = eA
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = hv + 1
	goto ab
dK:
	hu = *(*int32)(unsafe.Add(a, uint32(R)+12))
	yM = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if hu != yM {
		goto dQ
	}
	Fn11551(m, R+4)
	a = m.M
dQ:
	yN = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(yN+hu<<2))) = eA
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = hu + 1
	goto ab
dI:
	Fn8594(m, 19773752, 73, 19773788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	Fn8611(m, dB, ht, 19773736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	cW = nF
	dB = nH
	dC = nG
	goto dz
dR:
	Cp = m.G0
	fb = Cp - 16
	m.G0 = fb
	*(*int64)(unsafe.Add(a, uint32(fb))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(fb+15)
	Fn8594(m, 16780778, fb, 19770464)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	Co = m.G0
	fa = Co - 16
	m.G0 = fa
	*(*int64)(unsafe.Add(a, uint32(fa))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(fa+15)
	Fn8594(m, 16780778, fa, 19770544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	Cn = m.G0
	e9 = Cn - 16
	m.G0 = e9
	*(*int64)(unsafe.Add(a, uint32(e9))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(e9+15)
	Fn8594(m, 16780778, e9, 19770496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	bP = Fn12723(m, 24)
	a = m.M
	zT = base.B2i32(oo == 1)
	if oo == 1 {
		goto dU
	}
	if bP != 0 {
		op = 0
		goto ac
	}
	Fn11121(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	if aE == 1 {
		goto ad
	}
	Fn11898(m, b+416, l1, bJ+28)
	a = m.M
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	switch n6 + 3 {
	case 0:
		goto ad
	case 1:
		goto dV
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n5
	*(*int32)(unsafe.Add(a, uint32(l0))) = n6
	bL = b + 428
	zc = *(*int32)(unsafe.Add(a, uint32(bL)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = zc
	Ny = *(*int64)(unsafe.Add(a, uint32(bL)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = Ny
	Nz = *(*int64)(unsafe.Add(a, uint32(bL)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = Nz
	NA = *(*int64)(unsafe.Add(a, uint32(bL)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = NA
	NB = *(*int64)(unsafe.Add(a, uint32(bL)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = NB
	NC = *(*int64)(unsafe.Add(a, uint32(bL)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = NC
	ND = *(*int64)(unsafe.Add(a, uint32(bL)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ND
	f = b
	goto a
J:
	yY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if yY != 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	yZ = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dD != yZ {
		goto ae
	}
	eC = l1 + 52
	y0 = m.G0
	bK = y0 - 16
	m.G0 = bK
	hC = 4
	nZ = *(*int32)(unsafe.Add(a, uint32(eC)))
	y1 = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	n0 = nZ << 1
	if uint32(hC) < uint32(n0) {
		goto dW
	}
	hD = hC
dX:
	Fn11529(m, bK+hC, nZ, y1, hD, 4, 16)
	a = m.M
	y2 = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if y2 != 1 {
		goto dY
	}
	y3 = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	y4 = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	Fn8633(m, y3, y4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	n1 = 1
	n2 = dD + n1
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = n2
	y6 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(y6+dD<<4))) = 8
	y7 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if y7 != n1 {
		goto af
	}
	y8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	n3 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(y8+n2<<4) <= uint32(n3) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	y9 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = y9 + 1
	f = b
	goto a
dW:
	hD = n0
	goto dX
dY:
	y5 = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	*(*int32)(unsafe.Add(a, uint32(eC))) = hD
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = y5
	m.G0 = bK + 16
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dD
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	za = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = za + 1
	f = b
	goto a
dV:
	zd = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if zd != 0 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	ze = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if aF != ze {
		goto ag
	}
	eD = l1 + 52
	zf = m.G0
	bM = zf - 16
	m.G0 = bM
	hE = 4
	n7 = *(*int32)(unsafe.Add(a, uint32(eD)))
	zg = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	n8 = n7 << 1
	if uint32(hE) < uint32(n8) {
		goto dZ
	}
	hF = hE
d0:
	Fn11529(m, bM+hE, n7, zg, hF, 4, 16)
	a = m.M
	zh = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if zh != 1 {
		goto d1
	}
	zi = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	zj = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	Fn8633(m, zi, zj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hA
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hB
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	f = b
	goto a
ag:
	n9 = 1
	aG = aF + n9
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = aG
	zl = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	oa = zl + aF<<4
	*(*int64)(unsafe.Add(a, uint32(oa)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(oa))) = 6
	ob = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ob != n9 {
		goto ah
	}
	zm = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	oc = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(zm+aG<<4) <= uint32(oc) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = oc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	zn = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = zn + 1
	f = b
	goto a
dZ:
	hF = n8
	goto d0
d1:
	zk = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	*(*int32)(unsafe.Add(a, uint32(eD))) = hF
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = zk
	m.G0 = bM + 16
	goto ag
ah:
	zo = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	od = zo + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = od
	if od != 0 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	zp = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if aG != zp {
		og = ob
		goto ai
	}
	eE = l1 + 52
	zq = m.G0
	bN = zq - 16
	m.G0 = bN
	hG = 4
	oe = *(*int32)(unsafe.Add(a, uint32(eE)))
	zr = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	of = oe << 1
	if uint32(hG) < uint32(of) {
		goto d2
	}
	hH = hG
d3:
	Fn11529(m, bN+hG, oe, zr, hH, 4, 16)
	a = m.M
	zs = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if zs != 1 {
		goto d4
	}
	zt = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	zu = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	Fn8633(m, zt, zu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	oh = aF + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = oh
	zx = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(zx+aG<<4))) = 0
	if og == 0 {
		goto aj
	}
	zy = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	oi = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(zy+oh<<4) <= uint32(oi) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = oi
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	zz = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = zz + 1
	f = b
	goto a
d5:
	zw = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	og = zw
	goto ai
d2:
	hH = of
	goto d3
d4:
	zv = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	*(*int32)(unsafe.Add(a, uint32(eE))) = hH
	*(*int32)(unsafe.Add(a, uint32(eE)+4)) = zv
	m.G0 = bN + 16
	goto d5
aj:
	zA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	oj = zA + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = oj
	if oj != 0 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Fn11675(m, b+288, l1+36, aF, hB)
	a = m.M
	zB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = zB + 1
	zC = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if zC == -2 {
		goto d7
	}
	NE = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = NE
	NF = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = NF
	NG = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = NG
	NH = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = NH
	NI = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = NI
	NJ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = NJ
	NK = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = NK
	NL = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = NL
	f = b
	goto a
d6:
	Fn9144(m, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	zD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if zD != 0 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Fn11675(m, b+288, l1+36, hA, aG)
	a = m.M
	zE = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = zE + 1
	zF = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if zF == -2 {
		goto d9
	}
	NM = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = NM
	NN = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = NN
	NO = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = NO
	NP = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = NP
	NQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = NQ
	NR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = NR
	NS = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = NS
	NT = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = NT
	f = b
	goto a
d8:
	Fn9144(m, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	zG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if zG != 0 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Fn11675(m, b+288, l1+36, aF, n5)
	a = m.M
	zH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = zH + 1
	zI = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if zI == -2 {
		goto eb
	}
	NU = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = NU
	NV = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = NV
	NW = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = NW
	NX = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = NX
	NY = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = NY
	NZ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = NZ
	N0 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N0
	N1 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N1
	f = b
	goto a
ea:
	Fn9144(m, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	zJ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if zJ != 0 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Fn11675(m, b+288, l1+36, n4, aG)
	a = m.M
	zK = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = zK + 1
	zL = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if zL == -2 {
		goto ed
	}
	N2 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = N2
	N3 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = N3
	N4 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = N4
	N5 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = N5
	N6 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = N6
	N7 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N7
	N8 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N8
	N9 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N9
	f = b
	goto a
ec:
	Fn9144(m, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	if aE == 2 {
		goto o
	}
	bO = b + 236
	hI = bJ + 56
	ok = nX + -56
ee:
	Fn11898(m, b+224, l1, hI)
	a = m.M
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if hJ == -3 {
		goto o
	}
	ol = *(*int32)(unsafe.Add(a, uint32(b)+232))
	om = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if hJ == -2 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ol
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = om
	*(*int32)(unsafe.Add(a, uint32(l0))) = hJ
	zM = *(*int32)(unsafe.Add(a, uint32(bO)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = zM
	Oa = *(*int64)(unsafe.Add(a, uint32(bO)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = Oa
	Ob = *(*int64)(unsafe.Add(a, uint32(bO)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = Ob
	Oc = *(*int64)(unsafe.Add(a, uint32(bO)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = Oc
	Od = *(*int64)(unsafe.Add(a, uint32(bO)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = Od
	Oe = *(*int64)(unsafe.Add(a, uint32(bO)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = Oe
	Of = *(*int64)(unsafe.Add(a, uint32(bO)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Of
	f = b
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	f = b
	goto a
ef:
	zN = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if zN != 0 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Fn11675(m, b+288, l1+36, aF, om)
	a = m.M
	zO = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = zO + 1
	zP = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if zP == -2 {
		goto eh
	}
	Og = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = Og
	Oh = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = Oh
	Oi = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = Oi
	Oj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Oj
	Ok = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Ok
	Ol = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Ol
	Om = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Om
	On = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = On
	f = b
	goto a
eg:
	Fn9144(m, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	zQ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if zQ != 0 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Fn11675(m, b+288, l1+36, ol, aG)
	a = m.M
	zR = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = zR + 1
	zS = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if zS == -2 {
		goto ej
	}
	Oo = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = Oo
	Op = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = Op
	Oq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = Oq
	Or = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Or
	Os = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Os
	Ot = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Ot
	Ou = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Ou
	Ov = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ov
	f = b
	goto a
ei:
	Fn9144(m, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ej:
	on = ok + -28
	if on != 0 {
		hI = hI + 28
		ok = on
		goto ee
	}
	goto o
ek:
	Fn11121(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int64)(unsafe.Add(a, uint32(bP)+16)) = 4
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bP))) = 17179869184
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(op)
	hK = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hK
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hK
	dE = bJ
	oq = hK
	or = bP
	os = zT
el:
	zU = *(*int32)(unsafe.Add(a, uint32(dE)))
	if zU != 1 {
		goto cn
	}
	ot = dE + 28
	ou = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	zV = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	dF = 0
	dG = ou + zV
	dH = ou
	hL = oq
	hM = or
	hO = os
	aH = dF
	cY = dG
	bQ = dH
	I = hL
	S = hM
	hN = hO
ak:
	if hN&1 != 0 {
		goto em
	}
	if bQ == cY {
		goto al
	}
	pu = bQ
	ix = cY
	iy = bQ + 1
en:
	if uint32(I) <= uint32(aH) {
		goto eo
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(pu))))
	pv = aH * 24
	dP = S + pv
	pw = *(*int32)(unsafe.Add(a, uint32(dP)+20))
	if pw != 0 {
		goto ep
	}
	BW = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	iz = 0
	px = BW
eq:
	BY = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	e3 = BY + iz<<3
	py = px - iz
	switch py {
	case 0:
		goto er
	case 1:
		goto es
	default:
	}
	pA = e2 & 255
	iA = py
	iB = 0
et:
	pB = int32(uint32(iA) >> 1)
	pC = pB + iB
	BZ = int32(*(*uint8)(unsafe.Add(a, uint32(e3+pC<<3+4))))
	if uint32(pA) < uint32(BZ) {
		goto eu
	}
	e4 = pC
ev:
	pD = iA - pB
	if 1 < uint32(pD) {
		iA = pD
		iB = e4
		goto et
	}
	pE = e3 + e4<<3
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(pE+4))))
	if pF == pA {
		pR = pE
		goto am
	}
	pG = pF
	pH = e4
ew:
	pI = pH + base.B2i32(uint32(pG) < uint32(e2&255))
ex:
	B1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I != B1 {
		e6 = S
		goto an
	}
	e5 = b + 52
	B2 = m.G0
	b8 = B2 - 16
	m.G0 = b8
	iC = 4
	pJ = *(*int32)(unsafe.Add(a, uint32(e5)))
	B3 = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	pK = pJ << 1
	if uint32(iC) < uint32(pK) {
		goto ey
	}
	iD = iC
ez:
	Fn11529(m, b8+iC, pJ, B3, iD, 4, 24)
	a = m.M
	B4 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if B4 != 1 {
		goto eA
	}
	B5 = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	B6 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	Fn8633(m, B5, B6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	if bP == 0 {
		goto ek
	}
	op = 1
	goto ac
eB:
	Cm = m.G0
	aR = Cm - 32
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = dQ
	vH = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aR)+24)) = vH | base.I64_extend_i32_u(aR+12)
	*(*int64)(unsafe.Add(a, uint32(aR)+16)) = vH | base.I64_extend_i32_u(aR+8)
	Fn8594(m, 17041686, aR+16, 19768356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eC:
	goto eB
ao:
	if ot != bJ+nX {
		dE = ot
		oq = I
		or = S
		os = hN
		goto el
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if z7 != 0 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	z8 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if cZ != z8 {
		goto ap
	}
	eI = l1 + 52
	z9 = m.G0
	bT = z9 - 16
	m.G0 = bT
	hR = 4
	oC = *(*int32)(unsafe.Add(a, uint32(eI)))
	Aa = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	oD = oC << 1
	if uint32(hR) < uint32(oD) {
		goto eE
	}
	hS = hR
eF:
	Fn11529(m, bT+hR, oC, Aa, hS, 4, 16)
	a = m.M
	Ab = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if Ab != 1 {
		goto eG
	}
	Ac = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	Ad = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	Fn8633(m, Ac, Ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	zZ = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	if eG != zZ {
		goto ar
	}
	eH = bR + 12
	z0 = m.G0
	bS = z0 - 16
	m.G0 = bS
	hP = 4
	oz = *(*int32)(unsafe.Add(a, uint32(eH)))
	z1 = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	oA = oz << 1
	if uint32(hP) < uint32(oA) {
		goto eH
	}
	hQ = hP
eI:
	Fn11529(m, bS+hP, oz, z1, hQ, 4, 8)
	a = m.M
	z2 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if z2 != 1 {
		goto eJ
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	z4 = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	Fn8633(m, z3, z4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	ox = 0
	eG = ox
	oy = ox
	goto aq
eK:
	ow = cY + -1
	pu = ow
	ix = ow
	iy = bQ
	goto en
al:
	if uint32(I) <= uint32(aH) {
		goto eL
	}
	bR = S + aH*24
	eF = *(*int32)(unsafe.Add(a, uint32(bR)+20))
	ov = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if ov == 0 {
		goto eM
	}
	if eF != 0 {
		goto eN
	}
	goto as
em:
	if bQ != cY {
		goto eK
	}
	goto al
eL:
	zY = m.G0
	aI = zY - 32
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aH
	vq = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aI)+24)) = vq | base.I64_extend_i32_u(aI+8)
	*(*int64)(unsafe.Add(a, uint32(aI)+16)) = vq | base.I64_extend_i32_u(aI+12)
	Fn8594(m, 16778292, aI+16, 19768372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eN:
	zW = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	zX = *(*int32)(unsafe.Add(a, uint32(zW+eF<<3+-4)))
	eG = eF
	oy = zX
	goto aq
eM:
	if eF == 0 {
		goto as
	}
	goto ao
ar:
	*(*int32)(unsafe.Add(a, uint32(bR)+20)) = eG + 1
	z6 = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	oB = z6 + eG<<3
	*(*int32)(unsafe.Add(a, uint32(oB)+4)) = ov
	*(*int32)(unsafe.Add(a, uint32(oB))) = oy
	goto ao
eH:
	hQ = oA
	goto eI
eJ:
	z5 = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	*(*int32)(unsafe.Add(a, uint32(eH))) = hQ
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = z5
	m.G0 = bS + 16
	goto ar
p:
	c5 = S
	ps = I
eO:
	BQ = *(*int32)(unsafe.Add(a, uint32(c5)))
	if BQ != 0 {
		BR = *(*int32)(unsafe.Add(a, uint32(c5+4)))
		Fn12726(m, BR)
		a = m.M
	}
	BS = *(*int32)(unsafe.Add(a, uint32(c5+12)))
	if BS != 0 {
		BT = *(*int32)(unsafe.Add(a, uint32(c5+16)))
		Fn12726(m, BT)
		a = m.M
	}
	pt = ps + -1
	if pt != 0 {
		c5 = c5 + 24
		ps = pt
		goto eO
	}
	BU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if BU != 0 {
		Fn12726(m, S)
		a = m.M
	}
	BV = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = BV + 1
	f = b
	goto a
eD:
	BP = m.G0
	e1 = BP - 16
	m.G0 = e1
	*(*int64)(unsafe.Add(a, uint32(e1))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(e1+15)
	Fn8594(m, 16780778, e1, 19770192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	oE = 1
	oF = cZ + oE
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = oF
	Af = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(Af+cZ<<4))) = 0
	Ag = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if Ag != oE {
		goto at
	}
	Ah = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	oG = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(Ah+oF<<4) <= uint32(oG) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = oG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	goto p
eE:
	hS = oD
	goto eF
eG:
	Ae = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	*(*int32)(unsafe.Add(a, uint32(eI))) = hS
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = Ae
	m.G0 = bT + 16
	goto ap
at:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 17179869184
	c0 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	oH = *(*int32)(unsafe.Add(a, uint32(S)+20))
	oI = oH << 3
	oJ = c0 + oI
	y = *(*int32)(unsafe.Add(a, uint32(S)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if oH != 0 {
		goto eP
	}
	dI = eJ
	hU = c0
	hV = 0
	hW = y
	hX = y
au:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = hW
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = hV
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = oJ
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = hU
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dI
	oL = dI + hX<<3
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = oL
	eK = b + 440
	T = l1 + 52
	aK = b + 428
	dJ = dI
	oM = oL
	ae = 0
	aL = 4
eQ:
	if dJ == oM {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dJ + 8
	hY = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if uint32(I) <= uint32(hY) {
		goto eS
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+4)))
	oN = *(*int32)(unsafe.Add(a, uint32(b)+428))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+436))
	dK = S + hY*24
	Ai = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	if Ai == 0 {
		goto eT
	}
	if c1 != oN {
		goto av
	}
	Aj = m.G0
	bW = Aj - 16
	m.G0 = bW
	hZ = 4
	oO = *(*int32)(unsafe.Add(a, uint32(aK)))
	Ak = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	oP = oO << 1
	if uint32(hZ) < uint32(oP) {
		goto eU
	}
	h0 = hZ
eV:
	Fn11529(m, bW+hZ, oO, Ak, h0, 4, 8)
	a = m.M
	Al = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if Al != 1 {
		goto eW
	}
	Am = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	An = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	Fn8633(m, Am, An)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eX:
	e0 = 19769268
	BO = m.G0
	o = BO - 32
	m.G0 = o
	if uint32(y) < uint32(bU) {
		goto eY
	}
	if uint32(y) < uint32(y) {
		goto eZ
	}
	gL = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bU) <= uint32(y) {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = gL | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = gL | base.I64_extend_i32_u(o+8)
	Fn8594(m, 16778123, o+16, e0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	eZ = 19776052
	BN = m.G0
	n = BN - 32
	m.G0 = n
	if uint32(y) < uint32(bV) {
		goto e1
	}
	if uint32(y) < uint32(aJ) {
		goto e2
	}
	gK = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bV) <= uint32(aJ) {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aJ
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = gK | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = gK | base.I64_extend_i32_u(n+8)
	Fn8594(m, 16778123, n+16, eZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eP:
	bU = *(*int32)(unsafe.Add(a, uint32(oJ+-4)))
	if uint32(y) < uint32(bU) {
		goto eX
	}
	hT = y - bU
	oK = eJ + bU<<3
	if oI == 0 {
		dI = oK
		hU = c0
		hV = 0
		hW = hT
		hX = hT
		goto au
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(c0)))
	if uint32(aJ) < uint32(bV) {
		goto aw
	}
	if uint32(y) < uint32(aJ) {
		goto aw
	}
	dI = eJ + bV<<3
	hU = c0 + 8
	hV = oK
	hW = hT
	hX = aJ - bV
	goto au
h:
	BL = *(*int32)(unsafe.Add(a, uint32(b)+468))
	BM = *(*int32)(unsafe.Add(a, uint32(b)+464))
	dJ = BM
	oM = BL
	ae = eX
	aL = eY
	goto eQ
ax:
	BD = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if eV != BD {
		goto ay
	}
	eW = b + 416
	BE = m.G0
	b7 = BE - 16
	m.G0 = b7
	iv = 4
	pp = *(*int32)(unsafe.Add(a, uint32(eW)))
	BF = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	pq = pp << 1
	if uint32(iv) < uint32(pq) {
		goto e4
	}
	iw = iv
e5:
	pr = 4
	Fn11529(m, b7+iv, pp, BF, iw, pr, pr)
	a = m.M
	BG = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if BG != 1 {
		goto e6
	}
	BH = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	BI = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	Fn8633(m, BH, BI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Bw = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if Bw != 0 {
		Bx = *(*int32)(unsafe.Add(a, uint32(b)+432))
		Fn12726(m, Bx)
		a = m.M
	}
	if dO == 0 {
		goto e7
	}
	c4 = aL
	pm = dO
e8:
	By = *(*int32)(unsafe.Add(a, uint32(c4)))
	if By != 0 {
		Bz = *(*int32)(unsafe.Add(a, uint32(c4+4)))
		Fn12726(m, Bz)
		a = m.M
	}
	BA = *(*int32)(unsafe.Add(a, uint32(c4+12)))
	if BA != 0 {
		BB = *(*int32)(unsafe.Add(a, uint32(c4+16)))
		Fn12726(m, BB)
		a = m.M
	}
	pn = pm + -1
	if pn != 0 {
		c4 = c4 + 56
		pm = pn
		goto e8
	}
e7:
	BC = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if BC == 0 {
		goto p
	}
	Fn12726(m, aL)
	a = m.M
	goto p
az:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+448))
	Be = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if eT == Be {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eT + 8
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+444))
	aO = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eT)))
	if uint32(aO) < uint32(b5) {
		goto aA
	}
	if uint32(c3) < uint32(aO) {
		goto aA
	}
	Bf = *(*int32)(unsafe.Add(a, uint32(b)+440))
	Bg = *(*int32)(unsafe.Add(a, uint32(b)+424))
	eV = Bg
	iu = Bf + b5<<3
	po = aO - b5
	goto ax
j:
	il = *(*int32)(unsafe.Add(a, uint32(b)+424))
	A6 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if il != A6 {
		goto aB
	}
	eS = b + 416
	A7 = m.G0
	b4 = A7 - 16
	m.G0 = b4
	im = 4
	pb = *(*int32)(unsafe.Add(a, uint32(eS)))
	A8 = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	pc = pb << 1
	if uint32(im) < uint32(pc) {
		goto fa
	}
	in = im
fb:
	pd = 4
	Fn11529(m, b4+im, pb, A8, in, pd, pd)
	a = m.M
	A9 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if A9 != 1 {
		goto fc
	}
	Ba = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	Bb = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	Fn8633(m, Ba, Bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = pa
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	A4 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if A4 == 0 {
		dO = ae
		goto i
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	Fn12726(m, A5)
	a = m.M
	dO = ae
	goto i
fd:
	AT = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = AT + id<<3
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 0
	OE = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = 17179869184
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	AU = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dM != AU {
		goto aD
	}
	AV = m.G0
	b3 = AV - 16
	m.G0 = b3
	ii = 4
	o5 = *(*int32)(unsafe.Add(a, uint32(T)))
	AW = *(*int32)(unsafe.Add(a, uint32(T)+4))
	o6 = o5 << 1
	if uint32(ii) < uint32(o6) {
		goto fe
	}
	ij = ii
ff:
	Fn11529(m, b3+ii, o5, AW, ij, 4, 16)
	a = m.M
	AX = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if AX != 1 {
		goto fg
	}
	AY = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	AZ = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	Fn8633(m, AY, AZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 0
	AI = *(*int32)(unsafe.Add(a, uint32(b)+432))
	OD = *(*int64)(unsafe.Add(a, uint32(AI)))
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	AJ = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dL != AJ {
		goto aE
	}
	AK = m.G0
	b2 = AK - 16
	m.G0 = b2
	ie = 4
	o0 = *(*int32)(unsafe.Add(a, uint32(T)))
	AL = *(*int32)(unsafe.Add(a, uint32(T)+4))
	o1 = o0 << 1
	if uint32(ie) < uint32(o1) {
		goto fi
	}
	ig = ie
fj:
	Fn11529(m, b2+ie, o0, AL, ig, 4, 16)
	a = m.M
	AM = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if AM != 1 {
		goto fk
	}
	AN = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	AO = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	Fn8633(m, AN, AO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	eQ = 19776052
	AH = m.G0
	k = AH - 32
	m.G0 = k
	if uint32(z) < uint32(b0) {
		goto fl
	}
	if uint32(z) < uint32(aM) {
		goto fm
	}
	gI = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(b0) <= uint32(aM) {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aM
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = gI | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = gI | base.I64_extend_i32_u(k+8)
	Fn8594(m, 16778123, k+16, eQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fo:
	eP = 19769268
	AG = m.G0
	j = AG - 32
	m.G0 = j
	if uint32(z) < uint32(bZ) {
		goto fp
	}
	if uint32(z) < uint32(z) {
		goto fq
	}
	gH = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bZ) <= uint32(z) {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = gH | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = gH | base.I64_extend_i32_u(j+8)
	Fn8594(m, 16778123, j+16, eP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eS:
	AF = m.G0
	aN = AF - 32
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = hY
	vr = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aN)+24)) = vr | base.I64_extend_i32_u(aN+8)
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = vr | base.I64_extend_i32_u(aN+12)
	Fn8594(m, 16778292, aN+16, 19768388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eR:
	id = *(*int32)(unsafe.Add(a, uint32(b)+436))
	switch id {
	case 0:
		goto az
	case 1:
		goto fh
	default:
		goto fd
	}
eT:
	if c1 != oN {
		goto aG
	}
	Ay = m.G0
	b1 = Ay - 16
	m.G0 = b1
	ia = 4
	oY = *(*int32)(unsafe.Add(a, uint32(aK)))
	Az = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	oZ = oY << 1
	if uint32(ia) < uint32(oZ) {
		goto fs
	}
	ib = ia
ft:
	Fn11529(m, b1+ia, oY, Az, ib, 4, 8)
	a = m.M
	AA = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if AA != 1 {
		goto fu
	}
	AB = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	AC = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	Fn8633(m, AB, AC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Ap = *(*int32)(unsafe.Add(a, uint32(b)+432))
	h1 = Ap + c1<<3
	*(*uint8)(unsafe.Add(a, uint32(h1)+5)) = uint8(eL)
	*(*uint8)(unsafe.Add(a, uint32(h1)+4)) = uint8(eL)
	*(*int32)(unsafe.Add(a, uint32(h1))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = c1 + 1
	Aq = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if ae != Aq {
		h4 = aL
		goto aH
	}
	eM = b + 208
	Ar = m.G0
	bX = Ar - 16
	m.G0 = bX
	h2 = 4
	oQ = *(*int32)(unsafe.Add(a, uint32(eM)))
	As = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	oR = oQ << 1
	if uint32(h2) < uint32(oR) {
		goto fv
	}
	h3 = h2
fw:
	Fn11529(m, bX+h2, oQ, As, h3, 4, 56)
	a = m.M
	At = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if At != 1 {
		goto fx
	}
	Au = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	Av = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	Fn8633(m, Au, Av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fy:
	goto av
eU:
	h0 = oP
	goto eV
eW:
	Ao = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	*(*int32)(unsafe.Add(a, uint32(aK))) = h0
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = Ao
	m.G0 = bW + 16
	goto fy
aH:
	Ow = *(*int64)(unsafe.Add(a, uint32(b)+424))
	Ox = *(*int64)(unsafe.Add(a, uint32(b)+432))
	Oy = *(*int64)(unsafe.Add(a, uint32(b)+440))
	Oz = *(*int64)(unsafe.Add(a, uint32(b)+448))
	OA = *(*int64)(unsafe.Add(a, uint32(b)+456))
	OB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	bY = h4 + ae*56
	OC = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(bY))) = OC
	*(*int64)(unsafe.Add(a, uint32(bY)+48)) = OB
	*(*int64)(unsafe.Add(a, uint32(bY)+40)) = OA
	*(*int64)(unsafe.Add(a, uint32(bY)+32)) = Oz
	*(*int64)(unsafe.Add(a, uint32(bY)+24)) = Oy
	*(*int64)(unsafe.Add(a, uint32(bY)+16)) = Ox
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = Ow
	oS = ae + 1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = oS
	c2 = *(*int32)(unsafe.Add(a, uint32(dK)+16))
	oT = *(*int32)(unsafe.Add(a, uint32(dK)+20))
	oU = oT << 3
	oV = c2 + oU
	z = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	oW = 0
	if oT != 0 {
		goto fz
	}
	h6 = c2
	eO = eN
	h7 = z
	h8 = z
	h9 = oW
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = h7
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = h9
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = oV
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = h6
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = eO + h8<<3
	eX = oS
	eY = h4
	goto h
fA:
	Ax = *(*int32)(unsafe.Add(a, uint32(b)+212))
	h4 = Ax
	goto aH
fv:
	h3 = oR
	goto fw
fx:
	Aw = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	*(*int32)(unsafe.Add(a, uint32(eM))) = h3
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = Aw
	m.G0 = bX + 16
	goto fA
fz:
	bZ = *(*int32)(unsafe.Add(a, uint32(oV+-4)))
	if uint32(z) < uint32(bZ) {
		goto fo
	}
	h5 = z - bZ
	oX = eN + bZ<<3
	if oU == 0 {
		h6 = c2
		eO = oX
		h7 = h5
		h8 = h5
		h9 = oW
		goto aI
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if uint32(aM) < uint32(b0) {
		goto aF
	}
	if uint32(z) < uint32(aM) {
		goto aF
	}
	h6 = c2 + 8
	eO = eN + b0<<3
	h7 = h5
	h8 = aM - b0
	h9 = oX
	goto aI
aG:
	AE = *(*int32)(unsafe.Add(a, uint32(b)+432))
	ic = AE + c1<<3
	*(*uint8)(unsafe.Add(a, uint32(ic)+5)) = uint8(eL)
	*(*uint8)(unsafe.Add(a, uint32(ic)+4)) = uint8(eL)
	*(*int32)(unsafe.Add(a, uint32(ic))) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = c1 + 1
	eX = ae
	eY = aL
	goto h
fs:
	ib = oZ
	goto ft
fu:
	AD = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ib
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = AD
	m.G0 = b1 + 16
	goto aG
fr:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = gH | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = gH | base.I64_extend_i32_u(j+8)
	Fn8594(m, 16778798, j+16, eP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fq:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	vt = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = vt | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = vt | base.I64_extend_i32_u(j+8)
	Fn8594(m, 16778798, j+16, eP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fp:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	vs = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = vs | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = vs | base.I64_extend_i32_u(j+8)
	Fn8594(m, 16778741, j+16, eP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fn:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = gI | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = gI | base.I64_extend_i32_u(k+8)
	Fn8594(m, 16778798, k+16, eQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fm:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = z
	vv = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = vv | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = vv | base.I64_extend_i32_u(k+8)
	Fn8594(m, 16778798, k+16, eQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fl:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = z
	vu = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = vu | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = vu | base.I64_extend_i32_u(k+8)
	Fn8594(m, 16778741, k+16, eQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	ih = 1
	o2 = dL + ih
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = o2
	AQ = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	o3 = AQ + dL<<4
	*(*int64)(unsafe.Add(a, uint32(o3)+4)) = OD
	*(*int32)(unsafe.Add(a, uint32(o3))) = ih
	AR = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if AR != ih {
		eR = dL
		goto j
	}
	AS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	o4 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(o4) < uint32(AS+o2<<4) {
		pa = o4
		goto aC
	}
	eR = dL
	goto j
fi:
	ig = o1
	goto fj
fk:
	AP = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = ig
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = AP
	m.G0 = b2 + 16
	goto aE
aD:
	o7 = 1
	o8 = dM + o7
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = o8
	A1 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ik = A1 + dM<<4
	*(*int32)(unsafe.Add(a, uint32(ik)+12)) = id
	*(*int64)(unsafe.Add(a, uint32(ik)+4)) = OE
	*(*int32)(unsafe.Add(a, uint32(ik))) = 2
	A2 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if A2 != o7 {
		eR = dM
		goto j
	}
	A3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	o9 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(A3+o8<<4) <= uint32(o9) {
		eR = dM
		goto j
	}
	pa = o9
	goto aC
fe:
	ij = o6
	goto ff
fg:
	A0 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = ij
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = A0
	m.G0 = b3 + 16
	goto aD
aB:
	Bd = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(Bd+il<<2))) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = il + 1
	goto az
fa:
	in = pc
	goto fb
fc:
	Bc = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	*(*int32)(unsafe.Add(a, uint32(eS))) = in
	*(*int32)(unsafe.Add(a, uint32(eS)+4)) = Bc
	m.G0 = b4 + 16
	goto aB
e9:
	pe = *(*int32)(unsafe.Add(a, uint32(b)+456))
	pf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = pf
	io = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if pe == pf {
		goto fB
	}
	Bi = *(*int32)(unsafe.Add(a, uint32(b)+460))
	eV = io
	iu = pe
	po = Bi
	goto ax
aA:
	eU = 19776052
	Bh = m.G0
	l = Bh - 32
	m.G0 = l
	if uint32(c3) < uint32(b5) {
		goto fC
	}
	if uint32(c3) < uint32(aO) {
		goto fD
	}
	gJ = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(b5) <= uint32(aO) {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aO
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = gJ | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = gJ | base.I64_extend_i32_u(l+8)
	Fn8594(m, 16778123, l+16, eU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fE:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c3
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = gJ | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = gJ | base.I64_extend_i32_u(l+8)
	Fn8594(m, 16778798, l+16, eU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fD:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c3
	vx = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = vx | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = vx | base.I64_extend_i32_u(l+8)
	Fn8594(m, 16778798, l+16, eU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fC:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c3
	vw = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = vw | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = vw | base.I64_extend_i32_u(l+8)
	Fn8594(m, 16778741, l+16, eU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fB:
	Bj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = Bj + io<<2
	OF = *(*int64)(unsafe.Add(a, uint32(b)+416))
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	Bk = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dN != Bk {
		goto aJ
	}
	Bl = m.G0
	b6 = Bl - 16
	m.G0 = b6
	ip = 4
	pg = *(*int32)(unsafe.Add(a, uint32(T)))
	Bm = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ph = pg << 1
	if uint32(ip) < uint32(ph) {
		goto fF
	}
	iq = ip
fG:
	Fn11529(m, b6+ip, pg, Bm, iq, 4, 16)
	a = m.M
	Bn = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if Bn != 1 {
		goto fH
	}
	Bo = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	Bp = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	Fn8633(m, Bo, Bp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	pi = 1
	pj = dN + pi
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = pj
	Br = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ir = Br + dN<<4
	*(*int32)(unsafe.Add(a, uint32(ir)+12)) = io
	*(*int64)(unsafe.Add(a, uint32(ir)+4)) = OF
	*(*int32)(unsafe.Add(a, uint32(ir))) = 6
	Bs = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if Bs != pi {
		goto aK
	}
	Bt = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	pk = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(Bt+pj<<4) <= uint32(pk) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = pk
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	dO = ae
	goto i
fF:
	iq = ph
	goto fG
fH:
	Bq = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = iq
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = Bq
	m.G0 = b6 + 16
	goto aJ
aK:
	if ae == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cZ
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dN
		*(*int32)(unsafe.Add(a, uint32(l0))) = -2
		dO = 0
		goto i
	}
	is = ae + -1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = is
	aP = aL + is*56
	vy = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = vy
	vz = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = vz
	pl = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	it = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = vy
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = vz
	OG = *(*int64)(unsafe.Add(a, uint32(aP)+32))
	OH = *(*int64)(unsafe.Add(a, uint32(aP)+40))
	OI = *(*int64)(unsafe.Add(a, uint32(aP)+48))
	OJ = *(*int64)(unsafe.Add(a, uint32(aP)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = OJ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = OI
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = OH
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = OG
	if it != 0 {
		*(*int32)(unsafe.Add(a, uint32(pl+it<<3+-8))) = dN
		Bu = *(*int32)(unsafe.Add(a, uint32(b)+428))
		if Bu != 0 {
			Bv = *(*int32)(unsafe.Add(a, uint32(b)+432))
			Fn12726(m, Bv)
			a = m.M
		}
		OK = *(*int64)(unsafe.Add(a, uint32(b)+352))
		*(*int64)(unsafe.Add(a, uint32(eK))) = OK
		OL = *(*int64)(unsafe.Add(a, uint32(b)+360))
		*(*int64)(unsafe.Add(a, uint32(eK)+8)) = OL
		OM = *(*int64)(unsafe.Add(a, uint32(b)+368))
		*(*int64)(unsafe.Add(a, uint32(eK)+16)) = OM
		ON = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(eK)+24)) = ON
		OO = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = OO
		OP = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(b)+416)) = OP
		*(*int32)(unsafe.Add(a, uint32(b)+436)) = it
		*(*int32)(unsafe.Add(a, uint32(b)+432)) = pl
		eX = is
		eY = aL
		goto h
	}
	Fn8672(m, 19631636, 43, 19768404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	BK = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(BK+eV<<2))) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = eV + 1
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = iu
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = iu + po<<3
	eX = ae
	eY = aL
	goto h
e4:
	iw = pq
	goto e5
e6:
	BJ = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	*(*int32)(unsafe.Add(a, uint32(eW))) = iw
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = BJ
	m.G0 = b7 + 16
	goto ay
e3:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = gK | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = gK | base.I64_extend_i32_u(n+8)
	Fn8594(m, 16778798, n+16, eZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e2:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y
	vB = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = vB | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = vB | base.I64_extend_i32_u(n+8)
	Fn8594(m, 16778798, n+16, eZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e1:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y
	vA = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = vA | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = vA | base.I64_extend_i32_u(n+8)
	Fn8594(m, 16778741, n+16, eZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e0:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = gL | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = gL | base.I64_extend_i32_u(o+8)
	Fn8594(m, 16778798, o+16, e0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eZ:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	vD = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = vD | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = vD | base.I64_extend_i32_u(o+8)
	Fn8594(m, 16778798, o+16, e0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eY:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	vC = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = vC | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = vC | base.I64_extend_i32_u(o+8)
	Fn8594(m, 16778741, o+16, e0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fI:
	goto eC
am:
	Cl = *(*int32)(unsafe.Add(a, uint32(pR)))
	dF = Cl
	dG = ix
	dH = iy
	aH = dF
	cY = dG
	bQ = dH
	goto ak
fJ:
	e8 = 19769268
	Ck = m.G0
	p = Ck - 32
	m.G0 = p
	if uint32(U) < uint32(c6) {
		goto fK
	}
	if uint32(U) < uint32(U) {
		goto fL
	}
	gM = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(c6) <= uint32(U) {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c6
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = U
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = gM | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = gM | base.I64_extend_i32_u(p+8)
	Fn8594(m, 16778123, p+16, e8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
er:
	pI = 0
	goto ex
eo:
	B0 = m.G0
	aQ = B0 - 32
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aH
	vE = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aQ)+24)) = vE | base.I64_extend_i32_u(aQ+8)
	*(*int64)(unsafe.Add(a, uint32(aQ)+16)) = vE | base.I64_extend_i32_u(aQ+12)
	Fn8594(m, 16778292, aQ+16, 19768340)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ep:
	BX = *(*int32)(unsafe.Add(a, uint32(dP)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(BX+pw<<3+-4)))
	U = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	if uint32(U) < uint32(c6) {
		goto fJ
	}
	iz = c6
	px = U
	goto eq
es:
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(e3+4))))
	if pz == e2&255 {
		pR = e3
		goto am
	}
	pG = pz
	pH = 0
	goto ew
eu:
	e4 = iB
	goto ev
an:
	iE = e6 + I*24
	*(*int64)(unsafe.Add(a, uint32(iE)+16)) = 4
	*(*int64)(unsafe.Add(a, uint32(iE)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(iE))) = 17179869184
	pL = I + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pL
	aj = e6 + pv
	pM = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if pM != 0 {
		goto fN
	}
	pN = 0
fO:
	c7 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	dQ = pN + pI
	if uint32(c7) < uint32(dQ) {
		goto fI
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if c7 != Cb {
		goto aL
	}
	Cc = m.G0
	b9 = Cc - 16
	m.G0 = b9
	iF = 4
	pO = *(*int32)(unsafe.Add(a, uint32(aj)))
	Cd = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	pP = pO << 1
	if uint32(iF) < uint32(pP) {
		goto fP
	}
	iG = iF
fQ:
	Fn11529(m, b9+iF, pO, Cd, iG, 4, 8)
	a = m.M
	Ce = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if Ce != 1 {
		goto fR
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	Cg = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	Fn8633(m, Cf, Cg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fS:
	B8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e6 = B8
	goto an
ey:
	iD = pK
	goto ez
eA:
	B7 = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	*(*int32)(unsafe.Add(a, uint32(e5))) = iD
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = B7
	m.G0 = b8 + 16
	goto fS
fN:
	B9 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	Ca = *(*int32)(unsafe.Add(a, uint32(B9+pM<<3+-4)))
	pN = Ca
	goto fO
aL:
	Ci = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	e7 = Ci + dQ<<3
	if uint32(c7) <= uint32(dQ) {
		goto aM
	}
	pQ = (c7 - dQ) << 3
	if pQ == 0 {
		goto aM
	}
	base.MemoryCopy(m, e7+8, e7, pQ)
aM:
	*(*uint8)(unsafe.Add(a, uint32(e7)+4)) = uint8(e2)
	*(*int32)(unsafe.Add(a, uint32(e7))) = I
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = c7 + 1
	Cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	dF = I
	dG = ix
	dH = iy
	hL = pL
	hM = e6
	hO = Cj
	aH = dF
	cY = dG
	bQ = dH
	I = hL
	S = hM
	hN = hO
	goto ak
fP:
	iG = pP
	goto fQ
fR:
	Ch = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	*(*int32)(unsafe.Add(a, uint32(aj))) = iG
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = Ch
	m.G0 = b9 + 16
	goto aL
fM:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = U
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = gM | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = gM | base.I64_extend_i32_u(p+8)
	Fn8594(m, 16778798, p+16, e8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fL:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = U
	vG = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = vG | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = vG | base.I64_extend_i32_u(p+8)
	Fn8594(m, 16778798, p+16, e8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fK:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c6
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = U
	vF = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = vF | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = vF | base.I64_extend_i32_u(p+8)
	Fn8594(m, 16778741, p+16, e8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fT:
	Fn8571(m, 4, dr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
co:
	KL = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if KL != 0 {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	KM = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if ei != KM {
		goto aN
	}
	gr = l1 + 52
	KN = m.G0
	cM = KN - 16
	m.G0 = cM
	lN = 4
	uF = *(*int32)(unsafe.Add(a, uint32(gr)))
	KO = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	uG = uF << 1
	if uint32(lN) < uint32(uG) {
		goto fV
	}
	lO = lN
fW:
	Fn11529(m, cM+lN, uF, KO, lO, 4, 16)
	a = m.M
	KP = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	if KP != 1 {
		goto fX
	}
	KQ = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	KR = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	Fn8633(m, KQ, KR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	KJ = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	uE = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = KJ + uE
	KK = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = KK + uE
	f = b
	goto a
aO:
	Jq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if Jq != 0 {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	Jr = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if bw != Jr {
		goto aP
	}
	gf = l1 + 52
	Js = m.G0
	cI = Js - 16
	m.G0 = cI
	lt = 4
	t1 = *(*int32)(unsafe.Add(a, uint32(gf)))
	Jt = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	t2 = t1 << 1
	if uint32(lt) < uint32(t2) {
		goto fZ
	}
	lu = lt
f0:
	Fn11529(m, cI+lt, t1, Jt, lu, 4, 16)
	a = m.M
	Ju = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	if Ju != 1 {
		goto f1
	}
	Jv = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	Jw = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	Fn8633(m, Jv, Jw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+228)) = lq
	*(*int32)(unsafe.Add(a, uint32(l1)+224)) = lr
	*(*int32)(unsafe.Add(a, uint32(l1)+220)) = ls
	goto aO
aQ:
	Jp = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	Fn12726(m, Jp)
	a = m.M
	lq = tY
	lr = tZ
	ls = t0
	goto r
aR:
	Jo = *(*int32)(unsafe.Add(a, uint32(l1)+220))
	if Jo == 0 {
		lq = aA
		lr = da
		ls = iO
		goto r
	}
	tY = aA
	tZ = da
	t0 = iO
	goto aQ
s:
	tX = 0
	*(*uint16)(unsafe.Add(a, uint32(eg)+12)) = uint16(tX)
	*(*int32)(unsafe.Add(a, uint32(eg)+8)) = tX
	*(*int64)(unsafe.Add(a, uint32(eg))) = 0
	goto aR
aS:
	Jn = *(*int32)(unsafe.Add(a, uint32(l1)+220))
	if Jn == 0 {
		lq = az
		lr = db
		ls = iR
		goto r
	}
	tY = az
	tZ = db
	t0 = iR
	goto aQ
t:
	tW = 0
	*(*uint16)(unsafe.Add(a, uint32(ef)+12)) = uint16(tW)
	*(*int32)(unsafe.Add(a, uint32(ef)+8)) = tW
	*(*int64)(unsafe.Add(a, uint32(ef))) = 0
	goto aS
aT:
	Il = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if Il != 0 {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = -1
	Im = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if Im != 0 {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = -1
	Fn11910(m, g+416, e+36, e+100)
	a = m.M
	PE = *(*int64)(unsafe.Add(a, uint32(g)+420))
	*(*int64)(unsafe.Add(a, uint32(g)+352)) = PE
	In = *(*int32)(unsafe.Add(a, uint32(g)+428))
	*(*int32)(unsafe.Add(a, uint32(g)+360)) = In
	tq = *(*int32)(unsafe.Add(a, uint32(g)+416))
	if tq == -2 {
		goto f4
	}
	PF = *(*int64)(unsafe.Add(a, uint32(g)+472))
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = PF
	PG = *(*int64)(unsafe.Add(a, uint32(g)+464))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = PG
	PH = *(*int64)(unsafe.Add(a, uint32(g)+456))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = PH
	PI = *(*int64)(unsafe.Add(a, uint32(g)+448))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = PI
	PJ = *(*int64)(unsafe.Add(a, uint32(g)+440))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = PJ
	PK = *(*int64)(unsafe.Add(a, uint32(g)+432))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = PK
	Io = *(*int32)(unsafe.Add(a, uint32(g)+360))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Io
	PL = *(*int64)(unsafe.Add(a, uint32(g)+352))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = PL
	*(*int32)(unsafe.Add(a, uint32(i))) = tq
f5:
	Jk = *(*int32)(unsafe.Add(a, uint32(e)+96))
	lp = 1
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = Jk + lp
	Jl = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Jl + lp
	Jm = *(*int32)(unsafe.Add(a, uint32(e)+132))
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = Jm + lp
	f = g
	goto a
aU:
	HP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = HP + 1
	if 536870911 < uint32(af) {
		goto c
	}
	cC = af << 3
	if 2147483645 <= uint32(cC) {
		goto c
	}
	if cC != 0 {
		goto f6
	}
	tc = 0
	kZ = 4
f7:
	td = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = td
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = kZ
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = tc
	if af == td {
		k7 = 0
		goto aV
	}
	te = 0
	fX = te
	k0 = te
	tf = kZ
f8:
	k1 = aS + fX
	tg = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 255 < uint32(tg) {
		goto f9
	}
	th = *(*int32)(unsafe.Add(a, uint32(k1+4)))
	if 255 < uint32(th) {
		goto ga
	}
	HU = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if k0 != HU {
		k4 = tf
		goto aW
	}
	fY = b + 416
	HV = m.G0
	cD = HV - 16
	m.G0 = cD
	k2 = 4
	ti = *(*int32)(unsafe.Add(a, uint32(fY)))
	HW = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	tj = ti << 1
	if uint32(k2) < uint32(tj) {
		goto gb
	}
	k3 = k2
gc:
	Fn11529(m, cD+k2, ti, HW, k3, 4, 8)
	a = m.M
	HX = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if HX != 1 {
		goto gd
	}
	HY = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	HZ = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	Fn8633(m, HY, HZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	CO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if CO == 1 {
		goto ge
	}
	CP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if CP != 0 {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	CQ = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if CQ != 0 {
		goto gg
	}
	pX = b + 80
	cb = pX | 4
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = -1
	Fn11910(m, pX, l1+36, l1+100)
	a = m.M
	pY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if pY == -2 {
		goto gh
	}
	OQ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = OQ
	OR = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = OR
	OS = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = OS
	OT = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = OT
	OU = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = OU
	OV = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = OV
	*(*int32)(unsafe.Add(a, uint32(l0))) = pY
	OW = *(*int64)(unsafe.Add(a, uint32(cb)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = OW
	CR = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = CR
	goto q
cr:
	CN = m.G0
	fm = CN - 16
	m.G0 = fm
	*(*int64)(unsafe.Add(a, uint32(fm))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(fm+15)
	Fn8594(m, 16780778, fm, 19770496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	pU = 1
	pV = dR + pU
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = pV
	CJ = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(CJ+dR<<4))) = 0
	CK = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if CK != pU {
		goto aU
	}
	CL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	pW = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(CL+pV<<4) <= uint32(pW) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = pW
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	CM = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = CM + 1
	f = b
	goto a
cs:
	iJ = pT
	goto ct
cu:
	CI = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	*(*int32)(unsafe.Add(a, uint32(fl))) = iJ
	*(*int32)(unsafe.Add(a, uint32(fl)+4)) = CI
	m.G0 = ca + 16
	goto I
gf:
	HO = m.G0
	fW = HO - 16
	m.G0 = fW
	*(*int64)(unsafe.Add(a, uint32(fW))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(fW+15)
	Fn8594(m, 16780778, fW, 19770272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gg:
	HN = m.G0
	fV = HN - 16
	m.G0 = fV
	*(*int64)(unsafe.Add(a, uint32(fV))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(fV+15)
	Fn8594(m, 16780778, fV, 19770256)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ge:
	C9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if C9 == 1 {
		goto gi
	}
	Da = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	if Da != 0 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+216)) = -1
	Db = *(*int32)(unsafe.Add(a, uint32(l1)+228))
	if Db == 0 {
		goto gk
	}
	Dc = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+236)))
	iM = Dc + 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+236)) = uint16(iM)
	if iM&65535 == iM {
		goto aO
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	if 268435455 < uint32(az) {
		goto c
	}
	c8 = az << 4
	if 2147483645 <= uint32(c8) {
		goto c
	}
	if c8 != 0 {
		goto gl
	}
	db = 4
	iR = 0
gm:
	if uint32(az) < 2 {
		goto gn
	}
	qi = az + -1
	qj = 3
	qk = qi & qj
	if uint32(az+-2) < uint32(qj) {
		qn = db
		goto gp
	}
	K = db
	ql = qi & -4
gq:
	gO = 0
	*(*int64)(unsafe.Add(a, uint32(K))) = gO
	aU = 0
	*(*uint16)(unsafe.Add(a, uint32(K+60))) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(K+56))) = aU
	*(*int64)(unsafe.Add(a, uint32(K+48))) = gO
	*(*uint16)(unsafe.Add(a, uint32(K+44))) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(K+40))) = aU
	*(*int64)(unsafe.Add(a, uint32(K+32))) = gO
	*(*uint16)(unsafe.Add(a, uint32(K+28))) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(K+24))) = aU
	*(*int64)(unsafe.Add(a, uint32(K+16))) = gO
	*(*uint16)(unsafe.Add(a, uint32(K+12))) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(K+8))) = aU
	iS = K + 64
	qm = ql + -4
	if qm != 0 {
		K = iS
		ql = qm
		goto gq
	}
	if qk == 0 {
		ef = iS
		goto t
	}
	qn = iS
gp:
	dV = qn
	qo = qk
gr:
	*(*int64)(unsafe.Add(a, uint32(dV))) = 0
	qp = 0
	*(*uint16)(unsafe.Add(a, uint32(dV+12))) = uint16(qp)
	*(*int32)(unsafe.Add(a, uint32(dV+8))) = qp
	qq = dV + 16
	qr = qo + -1
	if qr != 0 {
		dV = qq
		qo = qr
		goto gr
	}
	ef = qq
	goto t
gh:
	if iH == 0 {
		goto aX
	}
	fn = aS
gs:
	iK = b + 352
	CS = *(*int32)(unsafe.Add(a, uint32(fn)))
	CT = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	fo = Fn12722(m, 8)
	a = m.M
	if fo != 0 {
		goto gt
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	C1 = m.G0
	r = C1 - 80
	m.G0 = r
	Fn11918(m, r+16, cb, 0)
	a = m.M
	C2 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if C2 == -2 {
		goto gu
	}
	O5 = *(*int64)(unsafe.Add(a, uint32(r)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = O5
	O6 = *(*int64)(unsafe.Add(a, uint32(r)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = O6
	O7 = *(*int64)(unsafe.Add(a, uint32(r)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = O7
	O8 = *(*int64)(unsafe.Add(a, uint32(r)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = O8
	O9 = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = O9
	Pa = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Pa
	Pb = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Pb
	Pc = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Pc
aY:
	m.G0 = r + 80
	C7 = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	p5 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = C7 + p5
	C8 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = C8 + p5
	f = b
	goto a
gv:
	p0 = fn + 8
gw:
	Fn11912(m, b+224, b+352)
	a = m.M
	CU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if CU == 255 {
		goto gx
	}
	CV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	*(*uint8)(unsafe.Add(a, uint32(b)+296)) = uint8(CV)
	vI = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = vI
	Fn11913(m, b+416, cb, b+289, (base.I32_wrap_i64(vI)+1)&255)
	a = m.M
	CW = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if CW == -2 {
		goto gw
	}
	OX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = OX
	OY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = OY
	OZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = OZ
	O0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = O0
	O1 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = O1
	O2 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = O2
	O3 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O3
	O4 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O4
	CX = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if CX == 0 {
		goto q
	}
	CY = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Fn12726(m, CY)
	a = m.M
	goto q
gt:
	*(*int32)(unsafe.Add(a, uint32(fo)+4)) = CT
	*(*int32)(unsafe.Add(a, uint32(fo))) = CS
	pZ = 1
	*(*int32)(unsafe.Add(a, uint32(iK)+8)) = pZ
	*(*int32)(unsafe.Add(a, uint32(iK)+4)) = fo
	*(*int32)(unsafe.Add(a, uint32(iK))) = pZ
	goto gv
gx:
	CZ = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if CZ != 0 {
		C0 = *(*int32)(unsafe.Add(a, uint32(b)+356))
		Fn12726(m, C0)
		a = m.M
	}
	if p0 != fk {
		fn = p0
		goto gs
	}
	goto aX
gy:
	Fn8672(m, 19771780, 57, 19771840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gz:
	p4 = 0
	Fn10743(m, p4, r+16, 20089660, p4, r, 19771856)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gu:
	fp = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	p1 = *(*int32)(unsafe.Add(a, uint32(fp)+28))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = p1
	if p1 != 1 {
		goto gz
	}
	iL = *(*int32)(unsafe.Add(a, uint32(fp)+24))
	C3 = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+12)))
	if C3 == 1 {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(fp)+28)) = 0
	Pd = *(*int64)(unsafe.Add(a, uint32(iL)))
	*(*int64)(unsafe.Add(a, uint32(r))) = Pd
	C4 = *(*int32)(unsafe.Add(a, uint32(iL)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = C4
	C5 = *(*int32)(unsafe.Add(a, uint32(cb)))
	Fn11919(m, r+16, C5, fp, r)
	a = m.M
	p2 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	p3 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if p3 != -2 {
		Pe = *(*int64)(unsafe.Add(a, uint32(r)+72))
		*(*int64)(unsafe.Add(a, uint32(l0)+56)) = Pe
		Pf = *(*int64)(unsafe.Add(a, uint32(r)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = Pf
		Pg = *(*int64)(unsafe.Add(a, uint32(r)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = Pg
		Ph = *(*int64)(unsafe.Add(a, uint32(r)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Ph
		Pi = *(*int64)(unsafe.Add(a, uint32(r)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Pi
		Pj = *(*int64)(unsafe.Add(a, uint32(r)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Pj
		Pk = *(*int64)(unsafe.Add(a, uint32(r)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Pk
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p2
		*(*int32)(unsafe.Add(a, uint32(l0))) = p3
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	C6 = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C6
	goto aY
gA:
	Fn8571(m, 4, c9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gB:
	Fn8571(m, 4, c8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gi:
	Dm = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if Dm != 0 {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = -1
	s = l1 + 136
	Dn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	Do = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if uint32(dW) <= uint32(Do-fr) {
		goto gD
	}
	Fn11525(m, l1+148, fr, dW, 4, 12)
	a = m.M
	Dp = *(*int32)(unsafe.Add(a, uint32(s)+20))
	fs = Dp
gE:
	qs = dW * 12
	if qs == 0 {
		iT = fs
		goto aZ
	}
	Dq = *(*int32)(unsafe.Add(a, uint32(s)+16))
	base.MemoryCopy(m, Dq+fs*12, Dn, qs)
	iT = fs
aZ:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	iU = iT + dW
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = iU
	if iU != 0 {
		goto gF
	}
	Dr = *(*int32)(unsafe.Add(a, uint32(s)))
	if Dr != 0 {
		goto gG
	}
	Fn11518(m, s)
	a = m.M
gG:
	qt = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int64)(unsafe.Add(a, uint32(qt))) = 17179869184
	ft = qt
gH:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(ft)+8)) = 0
	qw = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if qw != 0 {
		goto gI
	}
	Du = *(*int32)(unsafe.Add(a, uint32(s)))
	if Du != 1 {
		iV = ft
		goto gJ
	}
	Fn11518(m, s)
	a = m.M
	Dv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iV = Dv
gJ:
	*(*int64)(unsafe.Add(a, uint32(iV)+12)) = 17179869184
	qy = iV
gK:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(qy)+20)) = 0
	if iH == 0 {
		i = l0
		e = l1
		g = b
		goto aT
	}
	qz = l0
	qA = l1
	iX = b
	qB = s
	fu = aS
	qC = fk
	qD = l1 + 160
	qE = l1 + 172
	qF = b + 420
	qG = b + 209
gL:
	iY = iX + 52
	Dz = *(*int32)(unsafe.Add(a, uint32(fu)))
	DA = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	fv = Fn12722(m, 8)
	a = m.M
	if fv != 0 {
		goto gM
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gj:
	Dl = m.G0
	fq = Dl - 16
	m.G0 = fq
	*(*int64)(unsafe.Add(a, uint32(fq))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(fq+15)
	Fn8594(m, 16780778, fq, 19770432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gl:
	Dh = m.G0
	dU = Dh - 16
	m.G0 = dU
	if 4 <= uint32(c8) {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(dU)+12)) = 0
	Di = Fn12730(m, dU+12, 4, c8)
	a = m.M
	Dj = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	if Di != 0 {
		goto gO
	}
	qh = Dj
gP:
	iQ = qh
gQ:
	m.G0 = dU + 16
	if iQ == 0 {
		goto gB
	}
	db = iQ
	iR = az
	goto gm
gk:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	if 268435455 < uint32(aA) {
		goto c
	}
	c9 = aA << 4
	if 2147483645 <= uint32(c9) {
		goto c
	}
	if c9 != 0 {
		goto gR
	}
	da = 4
	iO = 0
gS:
	if uint32(aA) < 2 {
		goto gT
	}
	p7 = aA + -1
	p8 = 3
	p9 = p7 & p8
	if uint32(aA+-2) < uint32(p8) {
		qc = da
		goto gU
	}
	J = da
	qa = p7 & -4
gV:
	gN = 0
	*(*int64)(unsafe.Add(a, uint32(J))) = gN
	aT = 0
	*(*uint16)(unsafe.Add(a, uint32(J+60))) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(J+56))) = aT
	*(*int64)(unsafe.Add(a, uint32(J+48))) = gN
	*(*uint16)(unsafe.Add(a, uint32(J+44))) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(J+40))) = aT
	*(*int64)(unsafe.Add(a, uint32(J+32))) = gN
	*(*uint16)(unsafe.Add(a, uint32(J+28))) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(J+24))) = aT
	*(*int64)(unsafe.Add(a, uint32(J+16))) = gN
	*(*uint16)(unsafe.Add(a, uint32(J+12))) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(J+8))) = aT
	iP = J + 64
	qb = qa + -4
	if qb != 0 {
		J = iP
		qa = qb
		goto gV
	}
	if p9 == 0 {
		eg = iP
		goto s
	}
	qc = iP
gU:
	dT = qc
	qd = p9
gW:
	*(*int64)(unsafe.Add(a, uint32(dT))) = 0
	qe = 0
	*(*uint16)(unsafe.Add(a, uint32(dT+12))) = uint16(qe)
	*(*int32)(unsafe.Add(a, uint32(dT+8))) = qe
	qf = dT + 16
	qg = qd + -1
	if qg != 0 {
		dT = qf
		qd = qg
		goto gW
	}
	eg = qf
	goto s
gR:
	Dd = m.G0
	dS = Dd - 16
	m.G0 = dS
	if 4 <= uint32(c9) {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(dS)+12)) = 0
	De = Fn12730(m, dS+12, 4, c9)
	a = m.M
	Df = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	if De != 0 {
		goto gY
	}
	p6 = Df
gZ:
	iN = p6
g0:
	m.G0 = dS + 16
	if iN == 0 {
		goto gA
	}
	da = iN
	iO = aA
	goto gS
gX:
	Dg = Fn12722(m, c9)
	a = m.M
	iN = Dg
	goto g0
gY:
	p6 = 0
	goto gZ
gT:
	if aA != 0 {
		eg = da
		goto s
	}
	goto aR
gN:
	Dk = Fn12722(m, c8)
	a = m.M
	iQ = Dk
	goto gQ
gO:
	qh = 0
	goto gP
gn:
	if az != 0 {
		ef = db
		goto t
	}
	goto aS
gC:
	HM = m.G0
	fU = HM - 16
	m.G0 = fU
	*(*int64)(unsafe.Add(a, uint32(fU))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(fU+15)
	Fn8594(m, 16780778, fU, 19770320)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gD:
	if dW == 0 {
		iT = fr
		goto aZ
	}
	fs = fr
	goto gE
gF:
	qu = iU + -1
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = qu
	Ds = *(*int32)(unsafe.Add(a, uint32(s)+16))
	Pl = *(*int64)(unsafe.Add(a, uint32(Ds+qu*12)))
	Dt = *(*int32)(unsafe.Add(a, uint32(s)))
	if Dt != 0 {
		goto g1
	}
	Fn11518(m, s)
	a = m.M
g1:
	qv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int64)(unsafe.Add(a, uint32(qv))) = Pl
	ft = qv
	goto gH
gI:
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = qx
	Dw = *(*int32)(unsafe.Add(a, uint32(s)+16))
	Pm = *(*int64)(unsafe.Add(a, uint32(Dw+qx*12)))
	Dx = *(*int32)(unsafe.Add(a, uint32(s)))
	if Dx != 1 {
		iW = ft
		goto g2
	}
	Fn11518(m, s)
	a = m.M
	Dy = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iW = Dy
g2:
	*(*int64)(unsafe.Add(a, uint32(iW)+12)) = Pm
	qy = iW
	goto gK
g3:
	fw = qz
	cc = qA
	w = iX
	iZ = qB
	fx = fu + 8
	fy = qC
	i0 = qD
	i1 = qE
	i2 = qF
	fz = qG
g4:
	Fn11912(m, w+71, w+52)
	a = m.M
	DB = int32(*(*uint8)(unsafe.Add(a, uint32(w)+71)))
	if DB == 255 {
		goto g5
	}
	DC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+79)))
	*(*uint8)(unsafe.Add(a, uint32(w)+216)) = uint8(DC)
	Pn = *(*int64)(unsafe.Add(a, uint32(w)+71))
	*(*int64)(unsafe.Add(a, uint32(w)+208)) = Pn
	A = w + 208
	DD = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	switch DD {
	default:
	case 1:
		goto g6
	case 2:
		goto g7
	case 3:
		goto g8
	}
g9:
	DP = int32(*(*uint8)(unsafe.Add(a, uint32(w)+208)))
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(cc)+180)) = i5
	mn = *(*int64)(unsafe.Add(a, uint32(cc)+172))
	*(*int64)(unsafe.Add(a, uint32(cc)+172)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(w)+232)) = i5
	*(*int64)(unsafe.Add(a, uint32(w)+224)) = mn
	*(*int64)(unsafe.Add(a, uint32(w)+416)) = 0
	qI = 1
	qJ = DP + qI
	qK = qJ << (uint(qI) % 32) & 254
	if qK == i5 {
		goto ha
	}
	base.MemoryCopy(m, w+416, fz, qK)
ha:
	Po = *(*int64)(unsafe.Add(a, uint32(w)+416))
	if base.I32_wrap_i64(mn) == 0 {
		goto hb
	}
	fB = base.I32_wrap_i64(int64(uint64(mn) >> 32))
hc:
	*(*uint8)(unsafe.Add(a, uint32(fB)+12)) = uint8(qJ)
	qN = 1
	*(*int32)(unsafe.Add(a, uint32(fB)+8)) = qN
	*(*int64)(unsafe.Add(a, uint32(fB))) = Po
	i8 = fw
	d = cc
	c = w
	dc = qN
	h = iZ
	i9 = fx
	ja = fy
	dd = i0
	jb = i1
	dX = i2
	jc = fz
u:
	jd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = jd
	DZ = *(*int32)(unsafe.Add(a, uint32(c)+228))
	ce = DZ + jd<<4
	Pp = *(*int64)(unsafe.Add(a, uint32(ce)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+358)) = Pp
	Pq = *(*int64)(unsafe.Add(a, uint32(ce)+2))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = Pq
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+362)))
	if 5 <= uint32(aV) {
		goto hd
	}
	if aV == 0 {
		goto he
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+358))
	N = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if uint32(N) <= uint32(u) {
		goto hf
	}
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+1)))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	fC = *(*int32)(unsafe.Add(a, uint32(d)+140))
	ag = u * 12
	qP = fC + ag
	dZ = *(*int32)(unsafe.Add(a, uint32(qP+8)))
	if dZ != 0 {
		goto hg
	}
	ji = 0
hh:
	V = aV + -1
	if ji == dZ {
		goto hi
	}
	aW = V << 1
	qQ = N
	jj = fC
	C = qO
	B = dY
	ak = ji
	jk = N
hj:
	qR = jj + ag
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+8))
	if uint32(qS) <= uint32(ak) {
		goto hk
	}
	L = C & 255
	D2 = *(*int32)(unsafe.Add(a, uint32(qR)+4))
	qT = ak << 3
	jl = D2 + qT
	v = int32(*(*uint8)(unsafe.Add(a, uint32(jl)+4)))
	if uint32(L) < uint32(v) {
		goto a0
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(jl)+5)))
	qU = 255
	O = ah & qU
	W = B & qU
	if uint32(O) < uint32(W) {
		goto a0
	}
	de = *(*int32)(unsafe.Add(a, uint32(jl)))
	if v != W {
		goto a1
	}
	if O != L {
		goto hl
	}
	qV = 1
	df = 0
	al = df
	am = 2
	an = qV
	ao = df
	ap = df
	aq = df
	ar = C
	as = B
	at = df
	au = df
	X = qV
b:
	*(*uint8)(unsafe.Add(a, uint32(c)+428)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(c)+427)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(c)+426)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(c)+425)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(c)+424)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(c)+423)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(c)+422)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(c)+421)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(c)+420)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = X
	if an == 0 {
		goto hm
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if V == 0 {
		kC = fH
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 0
	if aW == 0 {
		goto hn
	}
	base.MemoryCopy(m, c+288, c+352, aW)
hn:
	Pt = *(*int64)(unsafe.Add(a, uint32(c)+288))
	EF = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if fH != EF {
		goto a3
	}
	fI = c + 224
	EG = m.G0
	cj = EG - 16
	m.G0 = cj
	jz = 4
	rw = *(*int32)(unsafe.Add(a, uint32(fI)))
	EH = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	rx = rw << 1
	if uint32(jz) < uint32(rx) {
		goto ho
	}
	jA = jz
hp:
	Fn11529(m, cj+jz, rw, EH, jA, 4, 16)
	a = m.M
	EI = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if EI != 1 {
		goto hq
	}
	EJ = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	EK = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	Fn8633(m, EJ, EK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gM:
	*(*int32)(unsafe.Add(a, uint32(fv)+4)) = DA
	*(*int32)(unsafe.Add(a, uint32(fv))) = Dz
	qH = 1
	*(*int32)(unsafe.Add(a, uint32(iY)+8)) = qH
	*(*int32)(unsafe.Add(a, uint32(iY)+4)) = fv
	*(*int32)(unsafe.Add(a, uint32(iY))) = qH
	goto g3
hb:
	fA = w + 224
	DS = m.G0
	cd = DS - 16
	m.G0 = cd
	i6 = 4
	qL = *(*int32)(unsafe.Add(a, uint32(fA)))
	DT = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	qM = qL << 1
	if uint32(i6) < uint32(qM) {
		goto hr
	}
	i7 = i6
hs:
	Fn11529(m, cd+i6, qL, DT, i7, 4, 16)
	a = m.M
	DU = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if DU != 1 {
		goto ht
	}
	DV = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	DW = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	Fn8633(m, DV, DW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g5:
	DQ = *(*int32)(unsafe.Add(a, uint32(w)+52))
	if DQ != 0 {
		DR = *(*int32)(unsafe.Add(a, uint32(w)+56))
		Fn12726(m, DR)
		a = m.M
	}
	if fx != fy {
		qz = fw
		qA = cc
		iX = w
		qB = iZ
		fu = fx
		qC = fy
		qD = i0
		qE = i1
		qF = i2
		qG = fz
		goto gL
	}
	i = fw
	e = cc
	g = w
	goto aT
v:
	*(*uint8)(unsafe.Add(a, uint32(A+i3))) = uint8(i4)
	goto g9
g8:
	DK = int32(*(*uint16)(unsafe.Add(a, uint32(A)+7)))
	DL = int32(*(*uint16)(unsafe.Add(a, uint32(A)+1)))
	*(*uint16)(unsafe.Add(a, uint32(A)+7)) = uint16(DL)
	*(*uint16)(unsafe.Add(a, uint32(A)+1)) = uint16(DK)
	DM = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	DN = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	DO = int32(*(*uint16)(unsafe.Add(a, uint32(A)+5)))
	*(*uint16)(unsafe.Add(a, uint32(A)+3)) = uint16(DO)
	*(*uint8)(unsafe.Add(a, uint32(A)+5)) = uint8(DN)
	i3 = 6
	i4 = DM
	goto v
g7:
	DH = int32(*(*uint16)(unsafe.Add(a, uint32(A)+5)))
	DI = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	*(*uint8)(unsafe.Add(a, uint32(A)+5)) = uint8(DI)
	DJ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	*(*uint16)(unsafe.Add(a, uint32(A)+1)) = uint16(DH)
	i3 = 6
	i4 = DJ
	goto v
g6:
	DE = int32(*(*uint16)(unsafe.Add(a, uint32(A)+3)))
	DF = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	*(*uint8)(unsafe.Add(a, uint32(A)+3)) = uint8(DF)
	DG = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	*(*uint16)(unsafe.Add(a, uint32(A)+1)) = uint16(DE)
	i3 = 4
	i4 = DG
	goto v
hu:
	DY = *(*int32)(unsafe.Add(a, uint32(w)+228))
	fB = DY
	goto hc
hr:
	i7 = qM
	goto hs
ht:
	DX = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	*(*int32)(unsafe.Add(a, uint32(fA))) = i7
	*(*int32)(unsafe.Add(a, uint32(fA)+4)) = DX
	m.G0 = cd + 16
	goto hu
w:
	HJ = *(*int32)(unsafe.Add(a, uint32(do)))
	if HJ != 0 {
		HK = *(*int32)(unsafe.Add(a, uint32(fT)+176))
		Fn12726(m, HK)
		a = m.M
	}
	HL = *(*int32)(unsafe.Add(a, uint32(ec)+232))
	*(*int32)(unsafe.Add(a, uint32(do)+8)) = HL
	PC = *(*int64)(unsafe.Add(a, uint32(ec)+224))
	*(*int64)(unsafe.Add(a, uint32(do))) = PC
	fw = kR
	cc = fT
	w = ec
	iZ = kS
	fx = kT
	fy = kU
	i0 = kV
	i1 = do
	i2 = kW
	fz = kX
	goto g4
hv:
	HI = m.G0
	bu = HI - 32
	m.G0 = bu
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = dZ
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = d0
	wb = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(bu)+24)) = wb | base.I64_extend_i32_u(bu+8)
	*(*int64)(unsafe.Add(a, uint32(bu)+16)) = wb | base.I64_extend_i32_u(bu+12)
	Fn8594(m, 16778292, bu+16, 19767420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hf:
	HH = m.G0
	bt = HH - 32
	m.G0 = bt
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = u
	wa = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(bt)+24)) = wa | base.I64_extend_i32_u(bt+8)
	*(*int64)(unsafe.Add(a, uint32(bt)+16)) = wa | base.I64_extend_i32_u(bt+12)
	Fn8594(m, 16778292, bt+16, 19766488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hw:
	HG = m.G0
	bs = HG - 32
	m.G0 = bs
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = kL
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = u
	v9 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(bs)+24)) = v9 | base.I64_extend_i32_u(bs+8)
	*(*int64)(unsafe.Add(a, uint32(bs)+16)) = v9 | base.I64_extend_i32_u(bs+12)
	Fn8594(m, 16778292, bs+16, 19768208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hi:
	if V != 0 {
		goto hx
	}
	s8 = 0
	kL = N
	kM = jd
hy:
	if uint32(kL) <= uint32(u) {
		goto hw
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(d)+140))
	br = Hx + ag
	kN = *(*int32)(unsafe.Add(a, uint32(br)+8))
	Hy = *(*int32)(unsafe.Add(a, uint32(br)))
	if kN != Hy {
		goto a4
	}
	Hz = m.G0
	cB = Hz - 16
	m.G0 = cB
	kO = 4
	s9 = *(*int32)(unsafe.Add(a, uint32(br)))
	HA = *(*int32)(unsafe.Add(a, uint32(br)+4))
	ta = s9 << 1
	if uint32(kO) < uint32(ta) {
		goto hz
	}
	kP = kO
hA:
	Fn11529(m, cB+kO, s9, HA, kP, 4, 8)
	a = m.M
	HB = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	if HB != 1 {
		goto hB
	}
	HC = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	HD = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	Fn8633(m, HC, HD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hd:
	sX = 0
	kD = 4
	kE = 19769120
	He = m.G0
	x = He - 32
	m.G0 = x
	if uint32(kD) < uint32(aV) {
		goto hC
	}
	gP = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(sX) <= uint32(aV) {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = sX
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aV
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = gP | base.I64_extend_i32_u(x+12)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = gP | base.I64_extend_i32_u(x+8)
	Fn8594(m, 16778123, x+16, kE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
he:
	Fn8594(m, 19768256, 73, 19768292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hg:
	D0 = *(*int32)(unsafe.Add(a, uint32(qP+4)))
	je = dZ
	jf = 0
hE:
	d0 = int32(uint32(je+jf) >> 1)
	if uint32(dZ) <= uint32(d0) {
		goto hv
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(D0+d0<<3+5))))
	D1 = base.B2i32(uint32(jg) < uint32(dY&255))
	if uint32(jg) < uint32(dY&255) {
		goto hF
	}
	fD = jf
hG:
	if uint32(jg) < uint32(dY&255) {
		goto hH
	}
	jh = d0
hI:
	if uint32(fD) < uint32(jh) {
		je = jh
		jf = fD
		goto hE
	}
	ji = fD
	goto hh
hF:
	fD = d0 + 1
	goto hG
hH:
	jh = je
	goto hI
hJ:
	Hd = m.G0
	bq = Hd - 32
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = fS
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = u
	v7 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(bq)+24)) = v7 | base.I64_extend_i32_u(bq+8)
	*(*int64)(unsafe.Add(a, uint32(bq)+16)) = v7 | base.I64_extend_i32_u(bq+12)
	Fn8594(m, 16778292, bq+16, 19766488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	if uint32(u) < uint32(fS) {
		qQ = sS
		jj = sT
		C = sU
		B = sV
		ak = sW
		jk = fS
		goto hj
	}
	goto hJ
a1:
	EC = base.B2i32(uint32(v) <= uint32(W))
	if uint32(v) <= uint32(W) {
		goto hK
	}
	if O == L {
		goto hL
	}
hK:
	if v != W {
		goto hM
	}
	if uint32(L) < uint32(O) {
		goto hN
	}
hM:
	ED = base.B2i32(uint32(W) <= uint32(v))
	if uint32(W) <= uint32(v) {
		goto hO
	}
	if O == L {
		goto hP
	}
hO:
	if uint32(v) <= uint32(W) {
		goto hQ
	}
	if uint32(O) < uint32(L) {
		goto hR
	}
hQ:
	if uint32(W) <= uint32(v) {
		goto hS
	}
	if uint32(L) < uint32(O) {
		goto hT
	}
hS:
	EE = base.B2i32(uint32(L) <= uint32(v))
	if uint32(L) <= uint32(v) {
		goto hU
	}
	if O == W {
		goto hV
	}
hU:
	if L != v {
		goto hW
	}
	if uint32(W) < uint32(O) {
		goto hX
	}
hW:
	if uint32(O) <= uint32(W) {
		goto hY
	}
	if uint32(O) < uint32(L) {
		goto hZ
	}
hY:
	if uint32(L) <= uint32(v) {
		goto h0
	}
	if uint32(L) < uint32(O) {
		goto h1
	}
h0:
	Fn8594(m, 19779544, 81, 19769252)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if V != 0 {
		goto h2
	}
	d1 = aB
	vK = 0
h3:
	if uint32(d1) <= uint32(u) {
		goto h4
	}
	ra = *(*int32)(unsafe.Add(a, uint32(d)+140))
	aY = ra + ag
	dg = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if uint32(dg) < uint32(ak) {
		goto h5
	}
	Es = *(*int32)(unsafe.Add(a, uint32(aY)))
	if dg != Es {
		goto a6
	}
	Et = m.G0
	ci = Et - 16
	m.G0 = ci
	ju = 4
	rb = *(*int32)(unsafe.Add(a, uint32(aY)))
	Eu = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	rc = rb << 1
	if uint32(ju) < uint32(rc) {
		goto h6
	}
	jv = ju
h7:
	Fn11529(m, ci+ju, rb, Eu, jv, 4, 8)
	a = m.M
	Ev = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if Ev != 1 {
		goto h8
	}
	Ew = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	Ex = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	Fn8633(m, Ew, Ex)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hk:
	D3 = m.G0
	aX = D3 - 32
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = qS
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = ak
	vJ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aX)+24)) = vJ | base.I64_extend_i32_u(aX+8)
	*(*int64)(unsafe.Add(a, uint32(aX)+16)) = vJ | base.I64_extend_i32_u(aX+12)
	Fn8594(m, 16778292, aX+16, 19768308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hl:
	if uint32(L) <= uint32(O) {
		goto a1
	}
	qW = 1
	qX = 2
	fE = 0
	al = ah + qW
	am = qX
	an = fE
	ao = fE
	ap = fE
	aq = fE
	ar = ah
	as = B
	at = qW
	au = C
	X = qX
	goto b
h2:
	qY = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if qY != 0 {
		goto h9
	}
	D4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if aB != D4 {
		goto a7
	}
	D5 = m.G0
	cf = D5 - 16
	m.G0 = cf
	jm = 4
	qZ = *(*int32)(unsafe.Add(a, uint32(h)))
	D6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	q0 = qZ << 1
	if uint32(jm) < uint32(q0) {
		goto ia
	}
	jn = jm
ib:
	Fn11529(m, cf+jm, qZ, D6, jn, 4, 12)
	a = m.M
	D7 = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if D7 != 1 {
		goto ic
	}
	D8 = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	D9 = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	Fn8633(m, D8, D9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = aB + 1
	q7 = 0
	*(*int32)(unsafe.Add(a, uint32(q6+aB*12)+8)) = q7
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 0
	if aW == q7 {
		goto id
	}
	base.MemoryCopy(m, c+288, c+352, aW)
id:
	Ps = *(*int64)(unsafe.Add(a, uint32(c)+288))
	jq = *(*int32)(unsafe.Add(a, uint32(c)+232))
	Ej = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if jq != Ej {
		goto a9
	}
	fF = c + 224
	Ek = m.G0
	ch = Ek - 16
	m.G0 = ch
	jr = 4
	q8 = *(*int32)(unsafe.Add(a, uint32(fF)))
	El = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	q9 = q8 << 1
	if uint32(jr) < uint32(q9) {
		goto ie
	}
	js = jr
ig:
	Fn11529(m, ch+jr, q8, El, js, 4, 16)
	a = m.M
	Em = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if Em != 1 {
		goto ih
	}
	En = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	Eo = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	Fn8633(m, En, Eo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h9:
	q2 = qY + -1
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = q2
	Eb = *(*int32)(unsafe.Add(a, uint32(d)+152))
	Pr = *(*int64)(unsafe.Add(a, uint32(Eb+q2*12)))
	Ec = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if aB != Ec {
		goto ba
	}
	Ed = m.G0
	cg = Ed - 16
	m.G0 = cg
	jo = 4
	q3 = *(*int32)(unsafe.Add(a, uint32(h)))
	Ee = *(*int32)(unsafe.Add(a, uint32(h)+4))
	q4 = q3 << 1
	if uint32(jo) < uint32(q4) {
		goto ii
	}
	jp = jo
ij:
	Fn11529(m, cg+jo, q3, Ee, jp, 4, 12)
	a = m.M
	Ef = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if Ef != 1 {
		goto ik
	}
	Eg = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	Eh = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	Fn8633(m, Eg, Eh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	q1 = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int64)(unsafe.Add(a, uint32(q1+aB*12))) = 17179869184
	q6 = q1
	goto a8
ia:
	jn = q0
	goto ib
ic:
	Ea = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = jn
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Ea
	m.G0 = cf + 16
	goto a7
ba:
	q5 = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int64)(unsafe.Add(a, uint32(q5+aB*12))) = Pr
	q6 = q5
	goto a8
ii:
	jp = q4
	goto ij
ik:
	Ei = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = jp
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Ei
	m.G0 = cg + 16
	goto ba
a9:
	Eq = *(*int32)(unsafe.Add(a, uint32(c)+228))
	jt = Eq + jq<<4
	*(*uint8)(unsafe.Add(a, uint32(jt)+12)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(jt)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(jt))) = Ps
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = jq + 1
	Er = *(*int32)(unsafe.Add(a, uint32(d)+144))
	d1 = Er
	vK = base.I64_extend_i32_u(aB)
	goto h3
ie:
	js = q9
	goto ig
ih:
	Ep = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	*(*int32)(unsafe.Add(a, uint32(fF))) = js
	*(*int32)(unsafe.Add(a, uint32(fF)+4)) = Ep
	m.G0 = ch + 16
	goto a9
h4:
	EB = m.G0
	a0 = EB - 32
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = d1
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = u
	vN = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(a0)+24)) = vN | base.I64_extend_i32_u(a0+8)
	*(*int64)(unsafe.Add(a, uint32(a0)+16)) = vN | base.I64_extend_i32_u(a0+12)
	Fn8594(m, 16778292, a0+16, 19768208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h5:
	EA = m.G0
	aZ = EA - 32
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = dg
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = ak
	vM = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aZ)+24)) = vM | base.I64_extend_i32_u(aZ+12)
	*(*int64)(unsafe.Add(a, uint32(aZ)+16)) = vM | base.I64_extend_i32_u(aZ+8)
	Fn8594(m, 17041686, aZ+16, 19768224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	Ez = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	jw = Ez + qT
	if uint32(dg) <= uint32(ak) {
		goto bb
	}
	rd = (dg - ak) << 3
	if rd == 0 {
		goto bb
	}
	base.MemoryCopy(m, jw+8, jw, rd)
bb:
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = dg + 1
	vL = 255
	*(*int64)(unsafe.Add(a, uint32(jw))) = vK | (base.I64_extend_i32_u(C)&vL<<40 | base.I64_extend_i32_u(B)&vL<<32)
	sS = d1
	sT = ra
	sU = C
	sV = B
	sW = ak
	fS = d1
	goto a5
h6:
	jv = rc
	goto h7
h8:
	Ey = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	*(*int32)(unsafe.Add(a, uint32(aY))) = jv
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = Ey
	m.G0 = ci + 16
	goto a6
bc:
	al = rn
	am = ro
	an = rp
	ao = rq
	ap = rr
	aq = rs
	ar = rt
	as = ru
	at = 2
	au = C
	X = rv
	goto b
hL:
	fG = 0
	rn = v
	ro = 1
	rp = fG
	rq = fG
	rr = fG
	rs = fG
	rt = v + -1
	ru = B
	rv = 2
	goto bc
h1:
	rl = 1
	rm = 0
	al = v
	am = rl
	an = rm
	ao = ah
	ap = rm
	aq = C + rl
	ar = v + -1
	as = B
	at = 2
	au = C
	X = 3
	goto b
hZ:
	rj = 1
	rk = 0
	al = B
	am = rk
	an = rk
	ao = C
	ap = rj
	aq = ah + rj
	ar = B + -1
	as = v
	at = 2
	au = ah
	X = 3
	goto b
hX:
	rh = 1
	ri = 0
	al = C
	am = rh
	an = ri
	ao = ah
	ap = ri
	aq = C + rh
	ar = C + -1
	as = B
	at = 2
	au = C
	X = 3
	goto b
hV:
	rf = 1
	rg = 0
	al = B
	am = rg
	an = rg
	ao = C
	ap = rf
	aq = B + rf
	ar = B + -1
	as = v
	at = 2
	au = B
	X = 3
	goto b
hT:
	jy = 0
	al = B
	am = jy
	an = jy
	ao = ah
	ap = jy
	aq = C + 1
	ar = B + -1
	as = v
	at = 2
	au = C
	X = 3
	goto b
hR:
	jx = 1
	al = v
	am = jx
	an = 0
	ao = C
	ap = jx
	aq = ah + jx
	ar = v + -1
	as = B
	at = 2
	au = ah
	X = 3
	goto b
hP:
	d3 = 0
	rn = B
	ro = d3
	rp = d3
	rq = d3
	rr = d3
	rs = d3
	rt = B + -1
	ru = v
	rv = 2
	goto bc
hN:
	re = 2
	d2 = 0
	al = C + 1
	am = re
	an = d2
	ao = d2
	ap = d2
	aq = d2
	ar = C
	as = B
	at = d2
	au = ah
	X = re
	goto b
a2:
	if kC != 0 {
		dc = kC
		goto u
	}
	kR = i8
	fT = d
	ec = c
	kS = h
	kT = i9
	kU = ja
	kV = dd
	do = jb
	kW = dX
	kX = jc
	goto w
hm:
	dh = qQ
	E = jk
	a1 = jj
	q = ak
	P = jk
	fJ = 1
	ry = 0
	d4 = dX
il:
	rz = ry + 1
	di = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+2)))
	vO = 255
	mo = base.I64_extend_i32_u(di) & vO
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+1)))
	mp = base.I64_extend_i32_u(dj) & vO
	EN = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	switch EN {
	default:
	case 1:
		goto im
	case 2:
		goto in
	}
	if de != 0 {
		goto io
	}
	a9 = dh
	j9 = 0
ip:
	if fJ&1 != 0 {
		goto iq
	}
	if uint32(a9) <= uint32(u) {
		goto ir
	}
	sh = *(*int32)(unsafe.Add(a, uint32(d)+140))
	ba = sh + ag
	dl = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if uint32(dl) < uint32(q) {
		goto is
	}
	FX = *(*int32)(unsafe.Add(a, uint32(ba)))
	if dl != FX {
		goto bd
	}
	FY = m.G0
	cs = FY - 16
	m.G0 = cs
	ka = 4
	si = *(*int32)(unsafe.Add(a, uint32(ba)))
	FZ = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	sj = si << 1
	if uint32(ka) < uint32(sj) {
		goto it
	}
	kb = ka
iu:
	Fn11529(m, cs+ka, si, FZ, kb, 4, 8)
	a = m.M
	F0 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	if F0 != 1 {
		goto iv
	}
	F1 = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	F2 = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	Fn8633(m, F1, F2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	EM = *(*int32)(unsafe.Add(a, uint32(c)+228))
	jB = EM + fH<<4
	*(*uint8)(unsafe.Add(a, uint32(jB)+12)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(jB)+8)) = de
	*(*int64)(unsafe.Add(a, uint32(jB))) = Pt
	jC = fH + 1
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = jC
	if jC != 0 {
		dc = jC
		goto u
	}
	kR = i8
	fT = d
	ec = c
	kS = h
	kT = i9
	kU = ja
	kV = dd
	do = jb
	kW = dX
	kX = jc
	goto w
ho:
	jA = rx
	goto hp
hq:
	EL = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	*(*int32)(unsafe.Add(a, uint32(fI))) = jA
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = EL
	m.G0 = cj + 16
	goto a3
iw:
	Hc = *(*int32)(unsafe.Add(a, uint32(c)+232))
	kC = Hc
	goto a2
d:
	sR = d4 + 3
	if sR != dX+X*3 {
		dh = d8
		E = d9
		a1 = ea
		q = q + 1
		P = eb
		fJ = 0
		ry = rz
		d4 = sR
		goto il
	}
	goto iw
im:
	if uint32(E) <= uint32(u) {
		goto ix
	}
	if rz != X {
		goto x
	}
	sw = a1 + ag
	Gv = *(*int32)(unsafe.Add(a, uint32(sw)+8))
	if uint32(Gv) <= uint32(q) {
		goto x
	}
	Gw = *(*int32)(unsafe.Add(a, uint32(sw)+4))
	sx = Gw + q<<3
	Gx = int32(*(*uint8)(unsafe.Add(a, uint32(sx)+4)))
	if uint32(di&255) < uint32(Gx) {
		goto x
	}
	Gy = int32(*(*uint8)(unsafe.Add(a, uint32(sx)+5)))
	sy = 255
	if uint32(dj&sy) <= uint32(Gy&sy) {
		sS = dh
		sT = a1
		sU = di
		sV = dj
		sW = q
		fS = P
		goto a5
	}
x:
	if V != 0 {
		goto iy
	}
	kw = dh
	kx = 0
	aC = P
iz:
	if fJ&1 != 0 {
		goto iA
	}
	if uint32(aC) <= uint32(u) {
		goto iB
	}
	sK = *(*int32)(unsafe.Add(a, uint32(d)+140))
	bl = sK + ag
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if uint32(dn) < uint32(q) {
		goto iC
	}
	GY = *(*int32)(unsafe.Add(a, uint32(bl)))
	if dn != GY {
		goto be
	}
	GZ = m.G0
	cy = GZ - 16
	m.G0 = cy
	ky = 4
	sL = *(*int32)(unsafe.Add(a, uint32(bl)))
	G1 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	sM = sL << 1
	if uint32(ky) < uint32(sM) {
		goto iD
	}
	kz = ky
iE:
	Fn11529(m, cy+ky, sL, G1, kz, 4, 8)
	a = m.M
	G2 = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if G2 != 1 {
		goto iF
	}
	G3 = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	G4 = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	Fn8633(m, G3, G4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
in:
	if V == 0 {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 0
	if aW == 0 {
		goto iG
	}
	base.MemoryCopy(m, c+288, c+352, aW)
iG:
	Px = *(*int64)(unsafe.Add(a, uint32(c)+288))
	ke = *(*int32)(unsafe.Add(a, uint32(c)+232))
	Ga = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if ke != Ga {
		goto bg
	}
	fQ = c + 224
	Gb = m.G0
	ct = Gb - 16
	m.G0 = ct
	kf = 4
	sp = *(*int32)(unsafe.Add(a, uint32(fQ)))
	Gc = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	sq = sp << 1
	if uint32(kf) < uint32(sq) {
		goto iH
	}
	kg = kf
iI:
	Fn11529(m, ct+kf, sp, Gc, kg, 4, 16)
	a = m.M
	Gd = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if Gd != 1 {
		goto iJ
	}
	Ge = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	Gf = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	Fn8633(m, Ge, Gf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
io:
	rA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = rA
	mq = *(*int64)(unsafe.Add(a, uint32(d)+160))
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = rA
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = mq
	rB = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if rB != 0 {
		goto iK
	}
	EO = *(*int32)(unsafe.Add(a, uint32(h)))
	if P != EO {
		goto bh
	}
	EP = m.G0
	ck = EP - 16
	m.G0 = ck
	jD = 4
	rC = *(*int32)(unsafe.Add(a, uint32(h)))
	EQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	rD = rC << 1
	if uint32(jD) < uint32(rD) {
		goto iL
	}
	jE = jD
iM:
	Fn11529(m, ck+jD, rC, EQ, jE, 4, 12)
	a = m.M
	ER = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if ER != 1 {
		goto iN
	}
	ES = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	ET = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	Fn8633(m, ES, ET)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	rJ = P + 1
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = rJ
	rK = 0
	*(*int32)(unsafe.Add(a, uint32(jH+P*12)+8)) = rK
	if base.I32_wrap_i64(mq) == rK {
		goto iO
	}
	fL = base.I32_wrap_i64(int64(uint64(mq) >> 32))
iP:
	*(*int32)(unsafe.Add(a, uint32(fL)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(fL))) = de
	d5 = rJ
	fM = jH
	rN = 1
	fN = fL
iQ:
	jK = rN + -1
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = jK
	rO = fN + jK<<3
	d6 = *(*int32)(unsafe.Add(a, uint32(rO)))
	if uint32(d5) <= uint32(d6) {
		goto iR
	}
	rP = d6 * 12
	rQ = *(*int32)(unsafe.Add(a, uint32(fM+rP)+8))
	if rQ == 0 {
		j7 = d5
		sf = fM
		j8 = jK
		sg = fN
		goto bj
	}
	dk = *(*int32)(unsafe.Add(a, uint32(rO)+4))
	F = d5
	d7 = fM
	jL = 5
	fO = 0
	rR = fN
iS:
	if uint32(F) <= uint32(d6) {
		goto iT
	}
	rS = d7 + rP
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+8))
	if uint32(rT) <= uint32(fO) {
		goto iU
	}
	Fa = *(*int32)(unsafe.Add(a, uint32(rS)+4))
	jM = Fa + jL
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(jM))))
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(jM+-1))))
	rW = *(*int32)(unsafe.Add(a, uint32(jM+-5)))
	if rW == 0 {
		goto iV
	}
	rX = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if rX != 0 {
		goto iW
	}
	Fb = *(*int32)(unsafe.Add(a, uint32(h)))
	if F != Fb {
		goto bk
	}
	Fc = m.G0
	cn = Fc - 16
	m.G0 = cn
	jN = 4
	rY = *(*int32)(unsafe.Add(a, uint32(h)))
	Fd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	rZ = rY << 1
	if uint32(jN) < uint32(rZ) {
		goto iX
	}
	jO = jN
iY:
	Fn11529(m, cn+jN, rY, Fd, jO, 4, 12)
	a = m.M
	Fe = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if Fe != 1 {
		goto iZ
	}
	Ff = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	Fg = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	Fn8633(m, Ff, Fg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iK:
	rF = rB + -1
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = rF
	EV = *(*int32)(unsafe.Add(a, uint32(d)+152))
	Pu = *(*int64)(unsafe.Add(a, uint32(EV+rF*12)))
	EW = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if P != EW {
		goto bl
	}
	EX = m.G0
	cl = EX - 16
	m.G0 = cl
	jF = 4
	rG = *(*int32)(unsafe.Add(a, uint32(h)))
	EY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	rH = rG << 1
	if uint32(jF) < uint32(rH) {
		goto i0
	}
	jG = jF
i1:
	Fn11529(m, cl+jF, rG, EY, jG, 4, 12)
	a = m.M
	EZ = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if EZ != 1 {
		goto i2
	}
	E0 = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	E1 = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	Fn8633(m, E0, E1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	rE = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int64)(unsafe.Add(a, uint32(rE+P*12))) = 17179869184
	jH = rE
	goto bi
iL:
	jE = rD
	goto iM
iN:
	EU = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = jE
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = EU
	m.G0 = ck + 16
	goto bh
bl:
	rI = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int64)(unsafe.Add(a, uint32(rI+P*12))) = Pu
	jH = rI
	goto bi
i0:
	jG = rH
	goto i1
i2:
	E2 = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = jG
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = E2
	m.G0 = cl + 16
	goto bl
iO:
	fK = c + 288
	E3 = m.G0
	cm = E3 - 16
	m.G0 = cm
	jI = 4
	rL = *(*int32)(unsafe.Add(a, uint32(fK)))
	E4 = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	rM = rL << 1
	if uint32(jI) < uint32(rM) {
		goto i3
	}
	jJ = jI
i4:
	Fn11529(m, cm+jI, rL, E4, jJ, 4, 8)
	a = m.M
	E5 = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if E5 != 1 {
		goto i5
	}
	E6 = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	E7 = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	Fn8633(m, E6, E7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i6:
	E9 = *(*int32)(unsafe.Add(a, uint32(c)+292))
	fL = E9
	goto iP
i3:
	jJ = rM
	goto i4
i5:
	E8 = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	*(*int32)(unsafe.Add(a, uint32(fK))) = jJ
	*(*int32)(unsafe.Add(a, uint32(fK)+4)) = E8
	m.G0 = cm + 16
	goto i6
i7:
	FU = *(*int32)(unsafe.Add(a, uint32(dd)))
	if FU != 0 {
		FV = *(*int32)(unsafe.Add(a, uint32(d)+164))
		Fn12726(m, FV)
		a = m.M
	}
	FW = *(*int32)(unsafe.Add(a, uint32(c)+296))
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = FW
	Pw = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(dd))) = Pw
	a9 = j7
	j9 = P
	goto ip
bj:
	if j8 != 0 {
		d5 = j7
		fM = sf
		rN = j8
		fN = sg
		goto iQ
	}
	goto i7
i8:
	FT = *(*int32)(unsafe.Add(a, uint32(c)+296))
	j7 = j4
	sf = j5
	j8 = FT
	sg = j6
	goto bj
i9:
	FS = m.G0
	a8 = FS - 32
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = dk
	vT = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(a8)+24)) = vT | base.I64_extend_i32_u(a8+8)
	*(*int64)(unsafe.Add(a, uint32(a8)+16)) = vT | base.I64_extend_i32_u(a8+12)
	Fn8594(m, 16778292, a8+16, 19768208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ja:
	FR = m.G0
	a7 = FR - 32
	m.G0 = a7
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = jS
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = dk
	vS = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(a7)+24)) = vS | base.I64_extend_i32_u(a7+8)
	*(*int64)(unsafe.Add(a, uint32(a7)+16)) = vS | base.I64_extend_i32_u(a7+12)
	Fn8594(m, 16778292, a7+16, 19768208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iU:
	FQ = m.G0
	a6 = FQ - 32
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = rT
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = fO
	vR = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(a6)+24)) = vR | base.I64_extend_i32_u(a6+8)
	*(*int64)(unsafe.Add(a, uint32(a6)+16)) = vR | base.I64_extend_i32_u(a6+12)
	Fn8594(m, 16778292, a6+16, 19768324)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iT:
	FP = m.G0
	a5 = FP - 32
	m.G0 = a5
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = d6
	vQ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(a5)+24)) = vQ | base.I64_extend_i32_u(a5+8)
	*(*int64)(unsafe.Add(a, uint32(a5)+16)) = vQ | base.I64_extend_i32_u(a5+12)
	Fn8594(m, 16778292, a5+16, 19766488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iR:
	FO = m.G0
	a4 = FO - 32
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = d5
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = d6
	vP = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(a4)+24)) = vP | base.I64_extend_i32_u(a4+8)
	*(*int64)(unsafe.Add(a, uint32(a4)+16)) = vP | base.I64_extend_i32_u(a4+12)
	Fn8594(m, 16778292, a4+16, 19766488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	se = fO + 1
	if rQ == se {
		goto i8
	}
	F = j4
	d7 = j5
	jL = jL + 8
	fO = se
	rR = j6
	goto iS
iV:
	if uint32(F) <= uint32(dk) {
		goto i9
	}
	a3 = d7 + dk*12
	j0 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	FG = *(*int32)(unsafe.Add(a, uint32(a3)))
	if j0 != FG {
		goto bn
	}
	FH = m.G0
	cr = FH - 16
	m.G0 = cr
	j1 = 4
	sc = *(*int32)(unsafe.Add(a, uint32(a3)))
	FI = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	sd = sc << 1
	if uint32(j1) < uint32(sd) {
		goto jb
	}
	j2 = j1
jc:
	Fn11529(m, cr+j1, sc, FI, j2, 4, 8)
	a = m.M
	FJ = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if FJ != 1 {
		goto jd
	}
	FK = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	FL = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	Fn8633(m, FK, FL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	jS = F + 1
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = jS
	*(*int32)(unsafe.Add(a, uint32(r4+F*12)+8)) = 0
	if uint32(F) < uint32(dk) {
		goto ja
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(d)+140))
	a2 = r5 + dk*12
	jT = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	Fr = *(*int32)(unsafe.Add(a, uint32(a2)))
	if jT != Fr {
		goto bp
	}
	Fs = m.G0
	cp = Fs - 16
	m.G0 = cp
	jU = 4
	r6 = *(*int32)(unsafe.Add(a, uint32(a2)))
	Ft = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	r7 = r6 << 1
	if uint32(jU) < uint32(r7) {
		goto je
	}
	jV = jU
jf:
	Fn11529(m, cp+jU, r6, Ft, jV, 4, 8)
	a = m.M
	Fu = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	if Fu != 1 {
		goto jg
	}
	Fv = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	Fw = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	Fn8633(m, Fv, Fw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iW:
	r1 = rX + -1
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = r1
	Fi = *(*int32)(unsafe.Add(a, uint32(d)+152))
	Pv = *(*int64)(unsafe.Add(a, uint32(Fi+r1*12)))
	Fj = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if F != Fj {
		jR = d7
		goto bq
	}
	Fk = m.G0
	co = Fk - 16
	m.G0 = co
	jP = 4
	r2 = *(*int32)(unsafe.Add(a, uint32(h)))
	Fl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r3 = r2 << 1
	if uint32(jP) < uint32(r3) {
		goto jh
	}
	jQ = jP
ji:
	Fn11529(m, co+jP, r2, Fl, jQ, 4, 12)
	a = m.M
	Fm = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if Fm != 1 {
		goto jj
	}
	Fn = *(*int32)(unsafe.Add(a, uint32(co)+8))
	Fo = *(*int32)(unsafe.Add(a, uint32(co)+12))
	Fn8633(m, Fn, Fo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	r0 = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int64)(unsafe.Add(a, uint32(r0+F*12))) = 17179869184
	r4 = r0
	goto bo
iX:
	jO = rZ
	goto iY
iZ:
	Fh = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = jO
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Fh
	m.G0 = cn + 16
	goto bk
bq:
	*(*int64)(unsafe.Add(a, uint32(jR+F*12))) = Pv
	r4 = jR
	goto bo
jk:
	Fq = *(*int32)(unsafe.Add(a, uint32(d)+140))
	jR = Fq
	goto bq
jh:
	jQ = r3
	goto ji
jj:
	Fp = *(*int32)(unsafe.Add(a, uint32(co)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = jQ
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Fp
	m.G0 = co + 16
	goto jk
bp:
	Fy = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	jW = Fy + jT<<3
	*(*uint8)(unsafe.Add(a, uint32(jW)+5)) = uint8(rU)
	*(*uint8)(unsafe.Add(a, uint32(jW)+4)) = uint8(rV)
	*(*int32)(unsafe.Add(a, uint32(jW))) = F
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = jT + 1
	jX = *(*int32)(unsafe.Add(a, uint32(c)+296))
	Fz = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if jX != Fz {
		goto br
	}
	fP = c + 288
	FA = m.G0
	cq = FA - 16
	m.G0 = cq
	jY = 4
	r8 = *(*int32)(unsafe.Add(a, uint32(fP)))
	FB = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	r9 = r8 << 1
	if uint32(jY) < uint32(r9) {
		goto jl
	}
	jZ = jY
jm:
	Fn11529(m, cq+jY, r8, FB, jZ, 4, 8)
	a = m.M
	FC = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if FC != 1 {
		goto jn
	}
	FD = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	FE = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	Fn8633(m, FD, FE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jo:
	goto bp
je:
	jV = r7
	goto jf
jg:
	Fx = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	*(*int32)(unsafe.Add(a, uint32(a2))) = jV
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = Fx
	m.G0 = cp + 16
	goto jo
br:
	sa = *(*int32)(unsafe.Add(a, uint32(c)+292))
	sb = sa + jX<<3
	*(*int32)(unsafe.Add(a, uint32(sb)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(sb))) = rW
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = jX + 1
	j4 = jS
	j5 = r5
	j6 = sa
	goto bm
jl:
	jZ = r9
	goto jm
jn:
	FF = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	*(*int32)(unsafe.Add(a, uint32(fP))) = jZ
	*(*int32)(unsafe.Add(a, uint32(fP)+4)) = FF
	m.G0 = cq + 16
	goto br
bn:
	FN = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	j3 = FN + j0<<3
	*(*uint8)(unsafe.Add(a, uint32(j3)+5)) = uint8(rU)
	*(*uint8)(unsafe.Add(a, uint32(j3)+4)) = uint8(rV)
	*(*int32)(unsafe.Add(a, uint32(j3))) = 0
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = j0 + 1
	j4 = F
	j5 = d7
	j6 = rR
	goto bm
jb:
	j2 = sd
	goto jc
jd:
	FM = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	*(*int32)(unsafe.Add(a, uint32(a3))) = j2
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = FM
	m.G0 = cr + 16
	goto bn
jp:
	F9 = m.G0
	be = F9 - 32
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = sn
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = q
	vX = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(be)+24)) = vX | base.I64_extend_i32_u(be+8)
	*(*int64)(unsafe.Add(a, uint32(be)+16)) = vX | base.I64_extend_i32_u(be+12)
	Fn8594(m, 16778292, be+16, 19768240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jq:
	F8 = m.G0
	bd = F8 - 32
	m.G0 = bd
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = u
	vW = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(bd)+24)) = vW | base.I64_extend_i32_u(bd+8)
	*(*int64)(unsafe.Add(a, uint32(bd)+16)) = vW | base.I64_extend_i32_u(bd+12)
	Fn8594(m, 16778292, bd+16, 19768208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ir:
	F7 = m.G0
	bc = F7 - 32
	m.G0 = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = u
	vV = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(bc)+24)) = vV | base.I64_extend_i32_u(bc+8)
	*(*int64)(unsafe.Add(a, uint32(bc)+16)) = vV | base.I64_extend_i32_u(bc+12)
	Fn8594(m, 16778292, bc+16, 19768208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
is:
	F6 = m.G0
	bb = F6 - 32
	m.G0 = bb
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = dl
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = q
	vU = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(bb)+24)) = vU | base.I64_extend_i32_u(bb+12)
	*(*int64)(unsafe.Add(a, uint32(bb)+16)) = vU | base.I64_extend_i32_u(bb+8)
	Fn8594(m, 17041686, bb+16, 19768224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	d8 = a9
	d9 = a9
	ea = so
	eb = a9
	goto d
iq:
	if uint32(a9) <= uint32(u) {
		goto jq
	}
	sl = *(*int32)(unsafe.Add(a, uint32(d)+140))
	sm = sl + ag
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+8))
	if uint32(sn) <= uint32(q) {
		goto jp
	}
	F5 = *(*int32)(unsafe.Add(a, uint32(sm)+4))
	kd = F5 + q<<3
	*(*uint8)(unsafe.Add(a, uint32(kd)+5)) = uint8(di)
	*(*uint8)(unsafe.Add(a, uint32(kd)+4)) = uint8(dj)
	*(*int32)(unsafe.Add(a, uint32(kd))) = j9
	so = sl
	goto bs
bd:
	F4 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	kc = F4 + q<<3
	if uint32(dl) <= uint32(q) {
		goto bt
	}
	sk = (dl - q) << 3
	if sk == 0 {
		goto bt
	}
	base.MemoryCopy(m, kc+8, kc, sk)
bt:
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = dl + 1
	*(*int64)(unsafe.Add(a, uint32(kc))) = mo<<40 | mp<<32 | base.I64_extend_i32_u(j9)
	so = sh
	goto bs
it:
	kb = sj
	goto iu
iv:
	F3 = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	*(*int32)(unsafe.Add(a, uint32(ba))) = kb
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = F3
	m.G0 = cs + 16
	goto bd
bf:
	if fJ&1 != 0 {
		goto jr
	}
	if uint32(E) <= uint32(u) {
		goto js
	}
	bf = a1 + ag
	dm = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if uint32(dm) < uint32(q) {
		goto jt
	}
	Gi = *(*int32)(unsafe.Add(a, uint32(bf)))
	if dm != Gi {
		goto bu
	}
	Gj = m.G0
	cu = Gj - 16
	m.G0 = cu
	ki = 4
	sr = *(*int32)(unsafe.Add(a, uint32(bf)))
	Gk = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	ss = sr << 1
	if uint32(ki) < uint32(ss) {
		goto ju
	}
	kj = ki
jv:
	Fn11529(m, cu+ki, sr, Gk, kj, 4, 8)
	a = m.M
	Gl = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if Gl != 1 {
		goto jw
	}
	Gm = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	Gn = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	Fn8633(m, Gm, Gn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	Gh = *(*int32)(unsafe.Add(a, uint32(c)+228))
	kh = Gh + ke<<4
	*(*uint8)(unsafe.Add(a, uint32(kh)+12)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(kh)+8)) = de
	*(*int64)(unsafe.Add(a, uint32(kh))) = Px
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = ke + 1
	goto bf
iH:
	kg = sq
	goto iI
iJ:
	Gg = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = kg
	*(*int32)(unsafe.Add(a, uint32(fQ)+4)) = Gg
	m.G0 = ct + 16
	goto bg
jx:
	Gu = m.G0
	bj = Gu - 32
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = sv
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = q
	v1 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(bj)+24)) = v1 | base.I64_extend_i32_u(bj+8)
	*(*int64)(unsafe.Add(a, uint32(bj)+16)) = v1 | base.I64_extend_i32_u(bj+12)
	Fn8594(m, 16778292, bj+16, 19768240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jy:
	Gt = m.G0
	bi = Gt - 32
	m.G0 = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = u
	v0 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(bi)+24)) = v0 | base.I64_extend_i32_u(bi+8)
	*(*int64)(unsafe.Add(a, uint32(bi)+16)) = v0 | base.I64_extend_i32_u(bi+12)
	Fn8594(m, 16778292, bi+16, 19768208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
js:
	Gs = m.G0
	bh = Gs - 32
	m.G0 = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = u
	vZ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(bh)+24)) = vZ | base.I64_extend_i32_u(bh+8)
	*(*int64)(unsafe.Add(a, uint32(bh)+16)) = vZ | base.I64_extend_i32_u(bh+12)
	Fn8594(m, 16778292, bh+16, 19768208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jt:
	Gr = m.G0
	bg = Gr - 32
	m.G0 = bg
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = dm
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = q
	vY = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(bg)+24)) = vY | base.I64_extend_i32_u(bg+12)
	*(*int64)(unsafe.Add(a, uint32(bg)+16)) = vY | base.I64_extend_i32_u(bg+8)
	Fn8594(m, 17041686, bg+16, 19768224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jr:
	if uint32(E) <= uint32(u) {
		goto jy
	}
	su = a1 + ag
	sv = *(*int32)(unsafe.Add(a, uint32(su)+8))
	if uint32(sv) <= uint32(q) {
		goto jx
	}
	Gq = *(*int32)(unsafe.Add(a, uint32(su)+4))
	kl = Gq + q<<3
	*(*uint8)(unsafe.Add(a, uint32(kl)+5)) = uint8(di)
	*(*uint8)(unsafe.Add(a, uint32(kl)+4)) = uint8(dj)
	*(*int32)(unsafe.Add(a, uint32(kl))) = de
	d8 = dh
	d9 = E
	ea = a1
	eb = P
	goto d
bu:
	Gp = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	kk = Gp + q<<3
	if uint32(dm) <= uint32(q) {
		goto bv
	}
	st = (dm - q) << 3
	if st == 0 {
		goto bv
	}
	base.MemoryCopy(m, kk+8, kk, st)
bv:
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = dm + 1
	*(*int64)(unsafe.Add(a, uint32(kk))) = mp<<32 | base.I64_extend_i32_u(de) | mo<<40
	d8 = dh
	d9 = E
	ea = a1
	eb = P
	goto d
ju:
	kj = ss
	goto jv
jw:
	Go = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	*(*int32)(unsafe.Add(a, uint32(bf))) = kj
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = Go
	m.G0 = cu + 16
	goto bu
ix:
	Gz = m.G0
	bk = Gz - 32
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = u
	v2 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(bk)+24)) = v2 | base.I64_extend_i32_u(bk+8)
	*(*int64)(unsafe.Add(a, uint32(bk)+16)) = v2 | base.I64_extend_i32_u(bk+12)
	Fn8594(m, 16778292, bk+16, 19766488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iy:
	sz = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if sz != 0 {
		goto jz
	}
	GA = *(*int32)(unsafe.Add(a, uint32(h)))
	if E != GA {
		goto bw
	}
	GB = m.G0
	cv = GB - 16
	m.G0 = cv
	km = 4
	sA = *(*int32)(unsafe.Add(a, uint32(h)))
	GC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	sB = sA << 1
	if uint32(km) < uint32(sB) {
		goto jA
	}
	kn = km
jB:
	Fn11529(m, cv+km, sA, GC, kn, 4, 12)
	a = m.M
	GD = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	if GD != 1 {
		goto jC
	}
	GE = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	GF = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	Fn8633(m, GE, GF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	kr = E + 1
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = kr
	sH = 0
	*(*int32)(unsafe.Add(a, uint32(sG+E*12)+8)) = sH
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 0
	if aW == sH {
		goto jD
	}
	base.MemoryCopy(m, c+288, c+352, aW)
jD:
	Pz = *(*int64)(unsafe.Add(a, uint32(c)+288))
	ks = *(*int32)(unsafe.Add(a, uint32(c)+232))
	GQ = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if ks != GQ {
		goto by
	}
	fR = c + 224
	GR = m.G0
	cx = GR - 16
	m.G0 = cx
	kt = 4
	sI = *(*int32)(unsafe.Add(a, uint32(fR)))
	GS = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	sJ = sI << 1
	if uint32(kt) < uint32(sJ) {
		goto jE
	}
	ku = kt
jF:
	Fn11529(m, cx+kt, sI, GS, ku, 4, 16)
	a = m.M
	GT = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if GT != 1 {
		goto jG
	}
	GU = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	GV = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	Fn8633(m, GU, GV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jz:
	sD = sz + -1
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = sD
	GH = *(*int32)(unsafe.Add(a, uint32(d)+152))
	Py = *(*int64)(unsafe.Add(a, uint32(GH+sD*12)))
	GI = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if E != GI {
		kq = a1
		goto bz
	}
	GJ = m.G0
	cw = GJ - 16
	m.G0 = cw
	ko = 4
	sE = *(*int32)(unsafe.Add(a, uint32(h)))
	GK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	sF = sE << 1
	if uint32(ko) < uint32(sF) {
		goto jH
	}
	kp = ko
jI:
	Fn11529(m, cw+ko, sE, GK, kp, 4, 12)
	a = m.M
	GL = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if GL != 1 {
		goto jJ
	}
	GM = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	GN = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	Fn8633(m, GM, GN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	sC = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int64)(unsafe.Add(a, uint32(sC+E*12))) = 17179869184
	sG = sC
	goto bx
jA:
	kn = sB
	goto jB
jC:
	GG = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = kn
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = GG
	m.G0 = cv + 16
	goto bw
bz:
	*(*int64)(unsafe.Add(a, uint32(kq+E*12))) = Py
	sG = kq
	goto bx
jK:
	GP = *(*int32)(unsafe.Add(a, uint32(d)+140))
	kq = GP
	goto bz
jH:
	kp = sF
	goto jI
jJ:
	GO = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = kp
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = GO
	m.G0 = cw + 16
	goto jK
by:
	GX = *(*int32)(unsafe.Add(a, uint32(c)+228))
	kv = GX + ks<<4
	*(*uint8)(unsafe.Add(a, uint32(kv)+12)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(kv)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(kv))) = Pz
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = ks + 1
	kw = kr
	kx = E
	aC = kr
	goto iz
jE:
	ku = sJ
	goto jF
jG:
	GW = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	*(*int32)(unsafe.Add(a, uint32(fR))) = ku
	*(*int32)(unsafe.Add(a, uint32(fR)+4)) = GW
	m.G0 = cx + 16
	goto by
jL:
	Hb = m.G0
	bp = Hb - 32
	m.G0 = bp
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = sQ
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = q
	v6 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(bp)+24)) = v6 | base.I64_extend_i32_u(bp+8)
	*(*int64)(unsafe.Add(a, uint32(bp)+16)) = v6 | base.I64_extend_i32_u(bp+12)
	Fn8594(m, 16778292, bp+16, 19768240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jM:
	Ha = m.G0
	bo = Ha - 32
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = u
	v5 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(bo)+24)) = v5 | base.I64_extend_i32_u(bo+8)
	*(*int64)(unsafe.Add(a, uint32(bo)+16)) = v5 | base.I64_extend_i32_u(bo+12)
	Fn8594(m, 16778292, bo+16, 19768208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iB:
	G9 = m.G0
	bn = G9 - 32
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = u
	v4 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(bn)+24)) = v4 | base.I64_extend_i32_u(bn+8)
	*(*int64)(unsafe.Add(a, uint32(bn)+16)) = v4 | base.I64_extend_i32_u(bn+12)
	Fn8594(m, 16778292, bn+16, 19768208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iC:
	G8 = m.G0
	bm = G8 - 32
	m.G0 = bm
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = dn
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = q
	v3 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(bm)+24)) = v3 | base.I64_extend_i32_u(bm+12)
	*(*int64)(unsafe.Add(a, uint32(bm)+16)) = v3 | base.I64_extend_i32_u(bm+8)
	Fn8594(m, 17041686, bm+16, 19768224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iA:
	if uint32(aC) <= uint32(u) {
		goto jM
	}
	sO = *(*int32)(unsafe.Add(a, uint32(d)+140))
	sP = sO + ag
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)+8))
	if uint32(sQ) <= uint32(q) {
		goto jL
	}
	G7 = *(*int32)(unsafe.Add(a, uint32(sP)+4))
	kB = G7 + q<<3
	*(*uint8)(unsafe.Add(a, uint32(kB)+5)) = uint8(di)
	*(*uint8)(unsafe.Add(a, uint32(kB)+4)) = uint8(dj)
	*(*int32)(unsafe.Add(a, uint32(kB))) = kx
	d8 = kw
	d9 = aC
	ea = sO
	eb = aC
	goto d
be:
	G6 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	kA = G6 + q<<3
	if uint32(dn) <= uint32(q) {
		goto bA
	}
	sN = (dn - q) << 3
	if sN == 0 {
		goto bA
	}
	base.MemoryCopy(m, kA+8, kA, sN)
bA:
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = dn + 1
	*(*int64)(unsafe.Add(a, uint32(kA))) = mo<<40 | mp<<32 | base.I64_extend_i32_u(kx)
	d8 = kw
	d9 = aC
	ea = sK
	eb = aC
	goto d
iD:
	kz = sM
	goto iE
iF:
	G5 = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	*(*int32)(unsafe.Add(a, uint32(bl))) = kz
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = G5
	m.G0 = cy + 16
	goto be
hD:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = kD
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = gP | base.I64_extend_i32_u(x+12)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = gP | base.I64_extend_i32_u(x+8)
	Fn8594(m, 16778798, x+16, kE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hC:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = kD
	v8 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = v8 | base.I64_extend_i32_u(x+12)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = v8 | base.I64_extend_i32_u(x+8)
	Fn8594(m, 16778798, x+16, kE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hx:
	sY = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if sY != 0 {
		goto jN
	}
	Hf = *(*int32)(unsafe.Add(a, uint32(h)))
	if N != Hf {
		kH = fC
		goto bB
	}
	Hg = m.G0
	cz = Hg - 16
	m.G0 = cz
	kF = 4
	sZ = *(*int32)(unsafe.Add(a, uint32(h)))
	Hh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s0 = sZ << 1
	if uint32(kF) < uint32(s0) {
		goto jO
	}
	kG = kF
jP:
	Fn11529(m, cz+kF, sZ, Hh, kG, 4, 12)
	a = m.M
	Hi = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if Hi != 1 {
		goto jQ
	}
	Hj = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	Hk = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	Fn8633(m, Hj, Hk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	s5 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = N + s5
	s6 = 0
	*(*int32)(unsafe.Add(a, uint32(s4+N*12)+8)) = s6
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = 0
	s7 = V << (uint(s5) % 32)
	if s7 == s6 {
		goto jR
	}
	base.MemoryCopy(m, c+416, c+352, s7)
jR:
	PB = *(*int64)(unsafe.Add(a, uint32(c)+416))
	*(*uint8)(unsafe.Add(a, uint32(ce)+12)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(ce))) = PB
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = dc
	Hw = *(*int32)(unsafe.Add(a, uint32(d)+144))
	s8 = N
	kL = Hw
	kM = dc
	goto hy
jN:
	s1 = sY + -1
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = s1
	Hn = *(*int32)(unsafe.Add(a, uint32(d)+152))
	PA = *(*int64)(unsafe.Add(a, uint32(Hn+s1*12)))
	Ho = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if N != Ho {
		kK = fC
		goto bD
	}
	Hp = m.G0
	cA = Hp - 16
	m.G0 = cA
	kI = 4
	s2 = *(*int32)(unsafe.Add(a, uint32(h)))
	Hq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s3 = s2 << 1
	if uint32(kI) < uint32(s3) {
		goto jS
	}
	kJ = kI
jT:
	Fn11529(m, cA+kI, s2, Hq, kJ, 4, 12)
	a = m.M
	Hr = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if Hr != 1 {
		goto jU
	}
	Hs = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	Ht = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	Fn8633(m, Hs, Ht)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	*(*int64)(unsafe.Add(a, uint32(kH+N*12))) = 17179869184
	s4 = kH
	goto bC
jV:
	Hm = *(*int32)(unsafe.Add(a, uint32(d)+140))
	kH = Hm
	goto bB
jO:
	kG = s0
	goto jP
jQ:
	Hl = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = kG
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Hl
	m.G0 = cz + 16
	goto jV
bD:
	*(*int64)(unsafe.Add(a, uint32(kK+N*12))) = PA
	s4 = kK
	goto bC
jW:
	Hv = *(*int32)(unsafe.Add(a, uint32(d)+140))
	kK = Hv
	goto bD
jS:
	kJ = s3
	goto jT
jU:
	Hu = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = kJ
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Hu
	m.G0 = cA + 16
	goto jW
a4:
	HF = *(*int32)(unsafe.Add(a, uint32(br)+4))
	kQ = HF + kN<<3
	*(*uint8)(unsafe.Add(a, uint32(kQ)+5)) = uint8(qO)
	*(*uint8)(unsafe.Add(a, uint32(kQ)+4)) = uint8(dY)
	*(*int32)(unsafe.Add(a, uint32(kQ))) = s8
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = kN + 1
	if kM != 0 {
		dc = kM
		goto u
	}
	kR = i8
	fT = d
	ec = c
	kS = h
	kT = i9
	kU = ja
	kV = dd
	do = jb
	kW = dX
	kX = jc
	goto w
hz:
	kP = ta
	goto hA
hB:
	HE = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	*(*int32)(unsafe.Add(a, uint32(br))) = kP
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = HE
	m.G0 = cB + 16
	goto a4
jX:
	Fn8571(m, 4, cC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f6:
	HQ = m.G0
	ed = HQ - 16
	m.G0 = ed
	if 4 <= uint32(cC) {
		goto jY
	}
	*(*int32)(unsafe.Add(a, uint32(ed)+12)) = 0
	HR = Fn12730(m, ed+12, 4, cC)
	a = m.M
	HS = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	if HR != 0 {
		goto jZ
	}
	tb = HS
j0:
	kY = tb
j1:
	m.G0 = ed + 16
	if kY == 0 {
		goto jX
	}
	tc = af
	kZ = kY
	goto f7
jY:
	HT = Fn12722(m, cC)
	a = m.M
	kY = HT
	goto j1
jZ:
	tb = 0
	goto j0
bE:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	Ik = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Ik + 1
	f = b
	goto a
ga:
	Ii = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+352)) = uint8(Ii)
	Ij = m.G0
	aw = Ij - 32
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(aw))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = 19767240
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = b + 352
	wd = 32
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(wd)%64) | base.I64_extend_i32_u(aw+8)
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(wd)%64) | base.I64_extend_i32_u(aw)
	Fn8594(m, 16780435, aw+16, 19770336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f9:
	Ig = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+352)) = uint8(Ig)
	Ih = m.G0
	av = Ih - 32
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(av))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = 19767240
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = b + 352
	wc = 32
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(wc)%64) | base.I64_extend_i32_u(av+8)
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(wc)%64) | base.I64_extend_i32_u(av)
	Fn8594(m, 16780435, av+16, 19770352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	H2 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if H2 != 0 {
		goto j2
	}
	PD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	H3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = H3 + k7<<3
	fZ = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	H4 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if fZ != H4 {
		goto bF
	}
	f0 = l1 + 52
	H5 = m.G0
	cE = H5 - 16
	m.G0 = cE
	k8 = 4
	tl = *(*int32)(unsafe.Add(a, uint32(f0)))
	H6 = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	tm = tl << 1
	if uint32(k8) < uint32(tm) {
		goto j3
	}
	k9 = k8
j4:
	Fn11529(m, cE+k8, tl, H6, k9, 4, 16)
	a = m.M
	H7 = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if H7 != 1 {
		goto j5
	}
	H8 = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	H9 = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	Fn8633(m, H8, H9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j6:
	k7 = k6
	goto aV
aW:
	k5 = k4 + fX
	*(*int32)(unsafe.Add(a, uint32(k5))) = dR
	*(*uint8)(unsafe.Add(a, uint32(k5+5))) = uint8(th)
	*(*uint8)(unsafe.Add(a, uint32(k5+4))) = uint8(tg)
	k6 = k0 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = k6
	tk = 8
	if k1+tk != aS+cC {
		fX = fX + tk
		k0 = k6
		tf = k4
		goto f8
	}
	goto j6
j7:
	H1 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	k4 = H1
	goto aW
gb:
	k3 = tj
	goto gc
gd:
	H0 = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	*(*int32)(unsafe.Add(a, uint32(fY))) = k3
	*(*int32)(unsafe.Add(a, uint32(fY)+4)) = H0
	m.G0 = cD + 16
	goto j7
j2:
	If = m.G0
	f1 = If - 16
	m.G0 = f1
	*(*int64)(unsafe.Add(a, uint32(f1))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(f1+15)
	Fn8594(m, 16780778, f1, 19770160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	tn = 1
	to = fZ + tn
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = to
	Ib = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	la = Ib + fZ<<4
	*(*int32)(unsafe.Add(a, uint32(la)+12)) = k7
	*(*int64)(unsafe.Add(a, uint32(la)+4)) = PD
	*(*int32)(unsafe.Add(a, uint32(la))) = 2
	Ic = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if Ic != tn {
		goto bE
	}
	Id = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	tp = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(Id+to<<4) <= uint32(tp) {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = tp
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	Ie = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Ie + 1
	f = b
	goto a
j3:
	k9 = tm
	goto j4
j5:
	Ia = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	*(*int32)(unsafe.Add(a, uint32(f0))) = k9
	*(*int32)(unsafe.Add(a, uint32(f0)+4)) = Ia
	m.G0 = cE + 16
	goto bF
f4:
	PM = *(*int64)(unsafe.Add(a, uint32(g)+352))
	*(*int64)(unsafe.Add(a, uint32(g)+288)) = PM
	Ir = *(*int32)(unsafe.Add(a, uint32(g)+360))
	*(*int32)(unsafe.Add(a, uint32(g)+296)) = Ir
	Is = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if Is != 0 {
		goto j8
	}
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = -1
	It = *(*int32)(unsafe.Add(a, uint32(e)+200))
	if It != 0 {
		goto j9
	}
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = -1
	Iu = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if Iu != 0 {
		goto bG
	}
	f4 = e + 188
	Iv = m.G0
	cF = Iv - 16
	m.G0 = cF
	lb = 4
	tr = *(*int32)(unsafe.Add(a, uint32(f4)))
	Iw = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	ts = tr << 1
	if uint32(lb) < uint32(ts) {
		goto ka
	}
	lc = lb
kb:
	Fn11529(m, cF+lb, tr, Iw, lc, 4, 8)
	a = m.M
	Ix = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if Ix != 1 {
		goto kc
	}
	Iy = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	Iz = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	Fn8633(m, Iy, Iz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f3:
	Iq = m.G0
	f3 = Iq - 16
	m.G0 = f3
	*(*int64)(unsafe.Add(a, uint32(f3))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(f3+15)
	Fn8594(m, 16780778, f3, 19770288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f2:
	Ip = m.G0
	f2 = Ip - 16
	m.G0 = f2
	*(*int64)(unsafe.Add(a, uint32(f2))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(f2+15)
	Fn8594(m, 16780778, f2, 19770304)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j8:
	Jj = m.G0
	ge = Jj - 16
	m.G0 = ge
	*(*int64)(unsafe.Add(a, uint32(ge))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(ge+15)
	Fn8594(m, 16780778, ge, 19766520)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j9:
	Ji = m.G0
	gd = Ji - 16
	m.G0 = gd
	*(*int64)(unsafe.Add(a, uint32(gd))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(gd+15)
	Fn8594(m, 16780778, gd, 19766504)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	IB = *(*int32)(unsafe.Add(a, uint32(e)+192))
	*(*int64)(unsafe.Add(a, uint32(IB))) = 1
	IC = *(*int32)(unsafe.Add(a, uint32(e)+144))
	f5 = e + 204
	f6 = e + 188
	tt = 1
	f7 = IC
kd:
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = tu
	ID = *(*int32)(unsafe.Add(a, uint32(e)+192))
	tv = ID + tu<<3
	f8 = *(*int32)(unsafe.Add(a, uint32(tv)))
	if uint32(f7) <= uint32(f8) {
		tM = f7
		tN = f8
		goto bH
	}
	tw = *(*int32)(unsafe.Add(a, uint32(tv)+4))
	IE = *(*int32)(unsafe.Add(a, uint32(e)+140))
	tx = IE + f8*12
	IF = *(*int32)(unsafe.Add(a, uint32(tx)+8))
	if uint32(IF) <= uint32(tw) {
		tO = f7
		goto bI
	}
	f9 = tw
	ty = tx
	ld = f8
ke:
	IG = *(*int32)(unsafe.Add(a, uint32(ty)+4))
	ga = IG + f9<<3
	IH = int32(*(*uint8)(unsafe.Add(a, uint32(ga)+5)))
	II = int32(*(*uint8)(unsafe.Add(a, uint32(ga)+4)))
	le = *(*int32)(unsafe.Add(a, uint32(e)+212))
	IJ = *(*int32)(unsafe.Add(a, uint32(e)+204))
	if le != IJ {
		goto bJ
	}
	IK = m.G0
	cG = IK - 16
	m.G0 = cG
	lf = 4
	tz = *(*int32)(unsafe.Add(a, uint32(f5)))
	IL = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	tA = tz << 1
	if uint32(lf) < uint32(tA) {
		goto kf
	}
	lg = lf
kg:
	tB = 1
	Fn11529(m, cG+lf, tz, IL, lg, tB, 2)
	a = m.M
	IM = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if IM != tB {
		goto kh
	}
	IN = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	IO = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	Fn8633(m, IN, IO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ki:
	goto bG
ka:
	lc = ts
	goto kb
kc:
	IA = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	*(*int32)(unsafe.Add(a, uint32(f4))) = lc
	*(*int32)(unsafe.Add(a, uint32(f4)+4)) = IA
	m.G0 = cF + 16
	goto ki
bK:
	I6 = *(*int32)(unsafe.Add(a, uint32(e)+200))
	tR = 1
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = I6 + tR
	I7 = *(*int32)(unsafe.Add(a, uint32(e)+184))
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = I7 + tR
	if lm == -2 {
		goto kj
	}
	I8 = *(*int32)(unsafe.Add(a, uint32(g)+408))
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = I8
	PU = *(*int64)(unsafe.Add(a, uint32(g)+400))
	*(*int64)(unsafe.Add(a, uint32(i)+52)) = PU
	PV = *(*int64)(unsafe.Add(a, uint32(g)+392))
	*(*int64)(unsafe.Add(a, uint32(i)+44)) = PV
	PW = *(*int64)(unsafe.Add(a, uint32(g)+384))
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = PW
	PX = *(*int64)(unsafe.Add(a, uint32(g)+376))
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = PX
	PY = *(*int64)(unsafe.Add(a, uint32(g)+368))
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = PY
	PZ = *(*int64)(unsafe.Add(a, uint32(g)+360))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = PZ
	P0 = *(*int64)(unsafe.Add(a, uint32(g)+352))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = P0
	*(*int32)(unsafe.Add(a, uint32(i))) = lm
	goto f5
kk:
	lm = -2
	goto bK
bI:
	tP = *(*int32)(unsafe.Add(a, uint32(e)+212))
	if tP == 0 {
		goto kl
	}
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = tP + -1
kl:
	tQ = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if tQ != 0 {
		tt = tQ
		f7 = tO
		goto kd
	}
	goto kk
bH:
	I5 = m.G0
	bv = I5 - 32
	m.G0 = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = tM
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = tN
	we = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(bv)+24)) = we | base.I64_extend_i32_u(bv+8)
	*(*int64)(unsafe.Add(a, uint32(bv)+16)) = we | base.I64_extend_i32_u(bv+12)
	Fn8594(m, 16778292, bv+16, 19766488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	IQ = *(*int32)(unsafe.Add(a, uint32(e)+208))
	tC = 1
	tD = IQ + le<<(uint(tC)%32)
	*(*uint8)(unsafe.Add(a, uint32(tD)+1)) = uint8(IH)
	*(*uint8)(unsafe.Add(a, uint32(tD))) = uint8(II)
	tE = le + tC
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = tE
	IR = *(*int32)(unsafe.Add(a, uint32(ga)))
	if IR == 0 {
		goto km
	}
	lh = *(*int32)(unsafe.Add(a, uint32(e)+196))
	IS = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if lh != IS {
		goto bL
	}
	IT = m.G0
	cH = IT - 16
	m.G0 = cH
	li = 4
	tF = *(*int32)(unsafe.Add(a, uint32(f6)))
	IU = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	tG = tF << 1
	if uint32(li) < uint32(tG) {
		goto kn
	}
	lj = li
ko:
	Fn11529(m, cH+li, tF, IU, lj, 4, 8)
	a = m.M
	IV = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	if IV != 1 {
		goto kp
	}
	IW = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	IX = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	Fn8633(m, IW, IX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kq:
	goto bJ
kf:
	lg = tA
	goto kg
kh:
	IP = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	*(*int32)(unsafe.Add(a, uint32(f5))) = lg
	*(*int32)(unsafe.Add(a, uint32(f5)+4)) = IP
	m.G0 = cG + 16
	goto kq
bM:
	ll = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if uint32(ll) <= uint32(ee) {
		tM = ll
		tN = ee
		goto bH
	}
	I3 = *(*int32)(unsafe.Add(a, uint32(e)+140))
	tL = I3 + ee*12
	I4 = *(*int32)(unsafe.Add(a, uint32(tL)+8))
	if uint32(I4) <= uint32(lk) {
		tO = ll
		goto bI
	}
	f9 = lk
	ty = tL
	ld = ee
	goto ke
km:
	I1 = *(*int32)(unsafe.Add(a, uint32(e)+208))
	Fn11913(m, g+416, g+288, I1, tE)
	a = m.M
	tJ = *(*int32)(unsafe.Add(a, uint32(g)+416))
	if tJ == -2 {
		goto kr
	}
	I2 = *(*int32)(unsafe.Add(a, uint32(g)+476))
	*(*int32)(unsafe.Add(a, uint32(g)+408)) = I2
	PN = *(*int64)(unsafe.Add(a, uint32(g)+468))
	*(*int64)(unsafe.Add(a, uint32(g)+400)) = PN
	PO = *(*int64)(unsafe.Add(a, uint32(g)+460))
	*(*int64)(unsafe.Add(a, uint32(g)+392)) = PO
	PP = *(*int64)(unsafe.Add(a, uint32(g)+452))
	*(*int64)(unsafe.Add(a, uint32(g)+384)) = PP
	PQ = *(*int64)(unsafe.Add(a, uint32(g)+444))
	*(*int64)(unsafe.Add(a, uint32(g)+376)) = PQ
	PR = *(*int64)(unsafe.Add(a, uint32(g)+436))
	*(*int64)(unsafe.Add(a, uint32(g)+368)) = PR
	PS = *(*int64)(unsafe.Add(a, uint32(g)+428))
	*(*int64)(unsafe.Add(a, uint32(g)+360)) = PS
	PT = *(*int64)(unsafe.Add(a, uint32(g)+420))
	*(*int64)(unsafe.Add(a, uint32(g)+352)) = PT
	lm = tJ
	goto bK
bL:
	IZ = *(*int32)(unsafe.Add(a, uint32(e)+192))
	tH = IZ + lh<<3
	tI = 1
	*(*int32)(unsafe.Add(a, uint32(tH)+4)) = f9 + tI
	*(*int32)(unsafe.Add(a, uint32(tH))) = ld
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = lh + tI
	I0 = *(*int32)(unsafe.Add(a, uint32(ga)))
	lk = 0
	ee = I0
	goto bM
kn:
	lj = tG
	goto ko
kp:
	IY = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	*(*int32)(unsafe.Add(a, uint32(f6))) = lj
	*(*int32)(unsafe.Add(a, uint32(f6)+4)) = IY
	m.G0 = cH + 16
	goto bL
kr:
	tK = *(*int32)(unsafe.Add(a, uint32(e)+212))
	if tK == 0 {
		goto ks
	}
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = tK + -1
ks:
	lk = f9 + 1
	ee = ld
	goto bM
kj:
	gb = g + 288
	I9 = m.G0
	t = I9 - 80
	m.G0 = t
	Fn11918(m, t+16, gb, 0)
	a = m.M
	Ja = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if Ja == -2 {
		goto kt
	}
	P1 = *(*int64)(unsafe.Add(a, uint32(t)+72))
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = P1
	P2 = *(*int64)(unsafe.Add(a, uint32(t)+64))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = P2
	P3 = *(*int64)(unsafe.Add(a, uint32(t)+56))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = P3
	P4 = *(*int64)(unsafe.Add(a, uint32(t)+48))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = P4
	P5 = *(*int64)(unsafe.Add(a, uint32(t)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = P5
	P6 = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = P6
	P7 = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = P7
	P8 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = P8
bN:
	m.G0 = t + 80
	Jf = *(*int32)(unsafe.Add(a, uint32(e)+96))
	lo = 1
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = Jf + lo
	Jg = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Jg + lo
	Jh = *(*int32)(unsafe.Add(a, uint32(e)+132))
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = Jh + lo
	f = g
	goto a
ku:
	Fn8672(m, 19771780, 57, 19771840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kv:
	tV = 0
	Fn10743(m, tV, t+16, 20089660, tV, t, 19771856)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kt:
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	tS = *(*int32)(unsafe.Add(a, uint32(gc)+28))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = tS
	if tS != 1 {
		goto kv
	}
	ln = *(*int32)(unsafe.Add(a, uint32(gc)+24))
	Jb = int32(*(*uint8)(unsafe.Add(a, uint32(ln)+12)))
	if Jb == 1 {
		goto ku
	}
	*(*int32)(unsafe.Add(a, uint32(gc)+28)) = 0
	P9 = *(*int64)(unsafe.Add(a, uint32(ln)))
	*(*int64)(unsafe.Add(a, uint32(t))) = P9
	Jc = *(*int32)(unsafe.Add(a, uint32(ln)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = Jc
	Jd = *(*int32)(unsafe.Add(a, uint32(gb)))
	Fn11919(m, t+16, Jd, gc, t)
	a = m.M
	tT = *(*int32)(unsafe.Add(a, uint32(t)+20))
	tU = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if tU != -2 {
		Qa = *(*int64)(unsafe.Add(a, uint32(t)+72))
		*(*int64)(unsafe.Add(a, uint32(i)+56)) = Qa
		Qb = *(*int64)(unsafe.Add(a, uint32(t)+64))
		*(*int64)(unsafe.Add(a, uint32(i)+48)) = Qb
		Qc = *(*int64)(unsafe.Add(a, uint32(t)+56))
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = Qc
		Qd = *(*int64)(unsafe.Add(a, uint32(t)+48))
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = Qd
		Qe = *(*int64)(unsafe.Add(a, uint32(t)+40))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = Qe
		Qf = *(*int64)(unsafe.Add(a, uint32(t)+32))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = Qf
		Qg = *(*int64)(unsafe.Add(a, uint32(t)+24))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = Qg
		*(*int32)(unsafe.Add(a, uint32(i)+4)) = tT
		*(*int32)(unsafe.Add(a, uint32(i))) = tU
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = tT
	*(*int32)(unsafe.Add(a, uint32(i))) = -2
	Je = *(*int32)(unsafe.Add(a, uint32(gb)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Je
	goto bN
e:
	KI = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	*(*int32)(unsafe.Add(a, uint32(l1)+216)) = KI + 1
	f = b
	goto a
bO:
	JC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t7 = JC + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = t7
	if t7 != 0 {
		goto kw
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	JD = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dp != JD {
		ua = t5
		goto bP
	}
	gh = l1 + 52
	JE = m.G0
	cJ = JE - 16
	m.G0 = cJ
	lv = 4
	t8 = *(*int32)(unsafe.Add(a, uint32(gh)))
	JF = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	t9 = t8 << 1
	if uint32(lv) < uint32(t9) {
		goto kx
	}
	lw = lv
ky:
	Fn11529(m, cJ+lv, t8, JF, lw, 4, 16)
	a = m.M
	JG = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if JG != 1 {
		goto kz
	}
	JH = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	JI = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	Fn8633(m, JH, JI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fY:
	JB = m.G0
	gg = JB - 16
	m.G0 = gg
	*(*int64)(unsafe.Add(a, uint32(gg))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(gg+15)
	Fn8594(m, 16780778, gg, 19770544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	t3 = 1
	dp = bw + t3
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = dp
	Jy = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	t4 = Jy + bw<<4
	*(*int64)(unsafe.Add(a, uint32(t4)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(t4))) = 6
	t5 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if t5 != t3 {
		goto bO
	}
	Jz = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	t6 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(Jz+dp<<4) <= uint32(t6) {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	JA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = JA + 1
	goto e
fZ:
	lu = t2
	goto f0
f1:
	Jx = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	*(*int32)(unsafe.Add(a, uint32(gf))) = lu
	*(*int32)(unsafe.Add(a, uint32(gf)+4)) = Jx
	m.G0 = cI + 16
	goto aP
kw:
	KH = m.G0
	gq = KH - 16
	m.G0 = gq
	*(*int64)(unsafe.Add(a, uint32(gq))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(gq+15)
	Fn8594(m, 16780778, gq, 19770496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	ub = bw + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = ub
	JL = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(JL+dp<<4))) = 0
	if ua == 0 {
		goto bQ
	}
	JM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	uc = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(JM+ub<<4) <= uint32(uc) {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = uc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	JN = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = JN + 1
	goto e
kA:
	JK = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	ua = JK
	goto bP
kx:
	lw = t9
	goto ky
kz:
	JJ = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	*(*int32)(unsafe.Add(a, uint32(gh))) = lw
	*(*int32)(unsafe.Add(a, uint32(gh)+4)) = JJ
	m.G0 = cJ + 16
	goto kA
bQ:
	JO = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = JO + 1
	Y = l1 + 36
	ud = b + 289
	gi = l1 + 52
	ue = 0
	gj = aS
kB:
	lx = b + 352
	JP = *(*int32)(unsafe.Add(a, uint32(gj)))
	JQ = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	gk = Fn12722(m, 8)
	a = m.M
	if gk != 0 {
		goto kC
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kD:
	KG = m.G0
	gp = KG - 16
	m.G0 = gp
	*(*int64)(unsafe.Add(a, uint32(gp))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(gp+15)
	Fn8594(m, 16780778, gp, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kE:
	ug = gj + 8
	ly = ue
kF:
	Fn11912(m, b+224, b+352)
	a = m.M
	JR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if JR == 255 {
		goto kG
	}
	JS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	*(*uint8)(unsafe.Add(a, uint32(b)+296)) = uint8(JS)
	wf = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = wf
	uh = ud + base.I32_wrap_i64(wf)<<1&254
	ui = dp
	uj = ud
	lz = ly
kH:
	wg = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+228)))
	if wg == 0 {
		goto kI
	}
	JT = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	JU = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+236)))
	cK = uj
	dq = ui
kJ:
	wh = base.I64_extend_i32_u(dq)
	mr = 1099511628211
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	wi = 255
	wj = base.I64_extend_i32_u(uk) & wi
	ul = int32(*(*uint8)(unsafe.Add(a, uint32(cK+1))))
	wk = base.I64_extend_i32_u(ul) & wi
	Qh = base.I64_rem_u_s((((wh^-3750763034362895579)*mr^wj)*mr^wk)*mr, wg)
	lA = base.I32_wrap_i64(Qh)
	um = lA << 4
	eh = JT + um
	JV = int32(*(*uint16)(unsafe.Add(a, uint32(eh)+12)))
	if JV != JU&65535 {
		goto k
	}
	JW = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+4)))
	if uk&255 != JW {
		goto k
	}
	JX = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+5)))
	if ul&255 != JX {
		goto k
	}
	JY = *(*int32)(unsafe.Add(a, uint32(eh)))
	if dq != JY {
		goto k
	}
	un = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	if cK+0 != uh {
		cK = cK + 2
		dq = un
		goto kJ
	}
	uz = lz
	gn = un
kK:
	Kt = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if Kt != 0 {
		goto kD
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	lJ = b + 416
	lK = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	if uint32(lK) <= uint32(bw) {
		goto kL
	}
	Ku = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	uA = 4
	Kv = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	aa = Kv + bw<<(uint(uA)%32)
	Kw = *(*int32)(unsafe.Add(a, uint32(aa)))
	switch Kw {
	default:
		uD = uA
	case 2:
		goto kM
	case 4, 5:
		goto kN
	case 6:
		goto kO
	case 7:
		goto kP
	case 8, 9:
		goto y
	}
kQ:
	*(*int32)(unsafe.Add(a, uint32(aa+uD))) = gn
y:
	*(*int32)(unsafe.Add(a, uint32(lJ))) = -2
kR:
	KC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = KC + 1
	KD = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if KD == -2 {
		goto kS
	}
	Qq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = Qq
	Qr = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = Qr
	Qs = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = Qs
	Qt = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Qt
	Qu = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Qu
	Qv = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Qv
	Qw = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Qw
	Qx = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Qx
bR:
	KE = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if KE == 0 {
		goto e
	}
	KF = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Fn12726(m, KF)
	a = m.M
	goto e
kC:
	*(*int32)(unsafe.Add(a, uint32(gk)+4)) = JQ
	*(*int32)(unsafe.Add(a, uint32(gk))) = JP
	uf = 1
	*(*int32)(unsafe.Add(a, uint32(lx)+8)) = uf
	*(*int32)(unsafe.Add(a, uint32(lx)+4)) = gk
	*(*int32)(unsafe.Add(a, uint32(lx))) = uf
	goto kE
kS:
	ly = uz
	goto kF
kG:
	Kr = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if Kr != 0 {
		Ks = *(*int32)(unsafe.Add(a, uint32(b)+356))
		Fn12726(m, Ks)
		a = m.M
	}
	if ug != fk {
		ue = ly
		gj = ug
		goto kB
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto e
kT:
	Kq = m.G0
	gm = Kq - 16
	m.G0 = gm
	*(*int64)(unsafe.Add(a, uint32(gm))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(gm+15)
	Fn8594(m, 16780778, gm, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kU:
	Kp = m.G0
	gl = Kp - 16
	m.G0 = gl
	*(*int64)(unsafe.Add(a, uint32(gl))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(gl+15)
	Fn8594(m, 16780778, gl, 19770528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kV:
	Ko = m.G0
	bx = Ko - 32
	m.G0 = bx
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = uy
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = lA
	wm = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(bx)+24)) = wm | base.I64_extend_i32_u(bx+8)
	*(*int64)(unsafe.Add(a, uint32(bx)+16)) = wm | base.I64_extend_i32_u(bx+12)
	Fn8594(m, 16778292, bx+16, 19770416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	JZ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if JZ != 0 {
		goto kU
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	wl = wk<<40 | wj<<32
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	J0 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if ai != J0 {
		goto bS
	}
	J1 = m.G0
	cL = J1 - 16
	m.G0 = cL
	lB = 4
	uo = *(*int32)(unsafe.Add(a, uint32(gi)))
	J2 = *(*int32)(unsafe.Add(a, uint32(gi)+4))
	up = uo << 1
	if uint32(lB) < uint32(up) {
		goto kW
	}
	lC = lB
kX:
	Fn11529(m, cL+lB, uo, J2, lC, 4, 16)
	a = m.M
	J3 = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if J3 != 1 {
		goto kY
	}
	J4 = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	J5 = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	Fn8633(m, J4, J5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kI:
	Fn8594(m, 19631972, 115, 19770400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	lD = 1
	uq = ai + lD
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = uq
	J7 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ur = J7 + ai<<4
	*(*int64)(unsafe.Add(a, uint32(ur)+4)) = wl
	*(*int32)(unsafe.Add(a, uint32(ur))) = lD
	J8 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if J8 != lD {
		goto bT
	}
	J9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	us = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(J9+uq<<4) <= uint32(us) {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = lz
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = us
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	Ka = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Ka + 1
	goto bR
kW:
	lC = up
	goto kX
kY:
	J6 = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	*(*int32)(unsafe.Add(a, uint32(gi))) = lC
	*(*int32)(unsafe.Add(a, uint32(gi)+4)) = J6
	m.G0 = cL + 16
	goto bS
bT:
	Kb = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ut = Kb + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = ut
	if ut != 0 {
		goto kT
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	lE = b + 416
	lF = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	if uint32(lF) <= uint32(ai) {
		goto kZ
	}
	Kc = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	uu = 4
	Kd = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	Z = Kd + ai<<(uint(uu)%32)
	Ke = *(*int32)(unsafe.Add(a, uint32(Z)))
	switch Ke {
	default:
		ux = uu
	case 2:
		goto k0
	case 4, 5:
		goto k1
	case 6:
		goto k2
	case 7:
		goto k3
	case 8, 9:
		goto z
	}
k4:
	*(*int32)(unsafe.Add(a, uint32(Z+ux))) = dq
z:
	*(*int32)(unsafe.Add(a, uint32(lE))) = -2
k5:
	Kk = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Kk + 1
	Kl = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if Kl == -2 {
		goto k6
	}
	Qi = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = Qi
	Qj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = Qj
	Qk = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = Qk
	Ql = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Ql
	Qm = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Qm
	Qn = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Qn
	Qo = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Qo
	Qp = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Qp
	goto bR
k1:
	ux = 12
	goto k4
bU:
	uv = Kc + 4
	*(*int32)(unsafe.Add(a, uint32(Y)+52)) = uv
	Kj = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if Kj == 0 {
		goto z
	}
	uw = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if uint32(uv+lF<<4) <= uint32(uw) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(lE)+4)) = uw
	*(*int32)(unsafe.Add(a, uint32(lE))) = 38
	goto k5
k3:
	lH = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	Kh = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if lH != Kh {
		goto k7
	}
	Fn11551(m, Z+4)
	a = m.M
k7:
	Ki = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(Ki+lH<<2))) = dq
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = lH + 1
	goto bU
k2:
	lG = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	Kf = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if lG != Kf {
		goto k8
	}
	Fn11551(m, Z+4)
	a = m.M
k8:
	Kg = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(Kg+lG<<2))) = dq
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = lG + 1
	goto bU
k0:
	Fn8594(m, 19773752, 73, 19773788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kZ:
	Fn8611(m, ai, lF, 19773736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k6:
	uy = *(*int32)(unsafe.Add(a, uint32(l1)+228))
	if uint32(uy) <= uint32(lA) {
		goto kV
	}
	Km = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	lI = Km + um
	Kn = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+236)))
	*(*uint16)(unsafe.Add(a, uint32(lI)+12)) = uint16(Kn)
	*(*int32)(unsafe.Add(a, uint32(lI)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(lI))) = wl | wh
	if cK != uh {
		ui = ai
		uj = cK + 2
		lz = ai
		goto kH
	}
	uz = ai
	gn = ai
	goto kK
kN:
	uD = 12
	goto kQ
bV:
	uB = Ku + 4
	*(*int32)(unsafe.Add(a, uint32(Y)+52)) = uB
	KB = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if KB == 0 {
		goto y
	}
	uC = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if uint32(uB+lK<<4) <= uint32(uC) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(lJ)+4)) = uC
	*(*int32)(unsafe.Add(a, uint32(lJ))) = 38
	goto kR
kP:
	lM = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	Kz = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if lM != Kz {
		goto k9
	}
	Fn11551(m, aa+4)
	a = m.M
k9:
	KA = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(KA+lM<<2))) = gn
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = lM + 1
	goto bV
kO:
	lL = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	Kx = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if lL != Kx {
		goto la
	}
	Fn11551(m, aa+4)
	a = m.M
la:
	Ky = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(Ky+lL<<2))) = gn
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = lL + 1
	goto bV
kM:
	Fn8594(m, 19773752, 73, 19773788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kL:
	Fn8611(m, bw, lK, 19773736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fU:
	Lr = m.G0
	gx = Lr - 16
	m.G0 = gx
	*(*int64)(unsafe.Add(a, uint32(gx))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(gx+15)
	Fn8594(m, 16780778, gx, 19770496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	uH = 1
	uI = ei + uH
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = uI
	KT = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(KT+ei<<4))) = 0
	KU = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if KU != uH {
		goto bW
	}
	KV = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	uJ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(KV+uI<<4) <= uint32(uJ) {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = uJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	KW = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = KW + 1
	f = b
	goto a
fV:
	lO = uG
	goto fW
fX:
	KS = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	*(*int32)(unsafe.Add(a, uint32(gr))) = lO
	*(*int32)(unsafe.Add(a, uint32(gr)+4)) = KS
	m.G0 = cM + 16
	goto aN
bW:
	KX = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = KX + 1
	if 536870911 < uint32(af) {
		goto c
	}
	dr = af << 3
	if 2147483645 <= uint32(dr) {
		goto c
	}
	if dr != 0 {
		goto lb
	}
	lQ = 0
	lR = 4
lc:
	uL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = uL
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = lR
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = lQ
	if af == uL {
		l3 = 0
		goto bX
	}
	lS = 0
	lT = 5
	lU = lQ
	uM = lR
	gs = aS
ld:
	K2 = int32(*(*uint8)(unsafe.Add(a, uint32(gs+1))))
	K3 = int32(*(*uint8)(unsafe.Add(a, uint32(gs))))
	if lS != lU {
		uP = lU
		lX = uM
		goto bY
	}
	gt = b + 416
	K4 = m.G0
	cN = K4 - 16
	m.G0 = cN
	lV = 4
	uN = *(*int32)(unsafe.Add(a, uint32(gt)))
	K5 = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	uO = uN << 1
	if uint32(lV) < uint32(uO) {
		goto le
	}
	lW = lV
lf:
	Fn11529(m, cN+lV, uN, K5, lW, 4, 8)
	a = m.M
	K6 = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if K6 != 1 {
		goto lg
	}
	K7 = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	K8 = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	Fn8633(m, K7, K8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lb:
	KY = m.G0
	ej = KY - 16
	m.G0 = ej
	if 4 <= uint32(dr) {
		goto lh
	}
	*(*int32)(unsafe.Add(a, uint32(ej)+12)) = 0
	KZ = Fn12730(m, ej+12, 4, dr)
	a = m.M
	K0 = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	if KZ != 0 {
		goto li
	}
	uK = K0
lj:
	lP = uK
lk:
	m.G0 = ej + 16
	if lP == 0 {
		goto fT
	}
	lQ = af
	lR = lP
	goto lc
lh:
	K1 = Fn12722(m, dr)
	a = m.M
	lP = K1
	goto lk
li:
	uK = 0
	goto lj
bX:
	Lc = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if Lc != 0 {
		goto ll
	}
	Qy = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	Ld = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = Ld + l3<<3
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	Le = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if gu != Le {
		goto bZ
	}
	gv = l1 + 52
	Lf = m.G0
	cO = Lf - 16
	m.G0 = cO
	l4 = 4
	uR = *(*int32)(unsafe.Add(a, uint32(gv)))
	Lg = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	uS = uR << 1
	if uint32(l4) < uint32(uS) {
		goto lm
	}
	l5 = l4
ln:
	Fn11529(m, cO+l4, uR, Lg, l5, 4, 16)
	a = m.M
	Lh = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if Lh != 1 {
		goto lo
	}
	Li = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	Lj = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	Fn8633(m, Li, Lj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lp:
	l3 = lZ
	goto bX
bY:
	lY = lX + lT
	*(*uint8)(unsafe.Add(a, uint32(lY))) = uint8(K2)
	*(*uint8)(unsafe.Add(a, uint32(lY+-1))) = uint8(K3)
	*(*int32)(unsafe.Add(a, uint32(lY+-5))) = ei
	lZ = lS + 1
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = lZ
	uQ = gs + 2
	if uQ != aS+af<<1 {
		lS = lZ
		lT = lT + 8
		lU = uP
		uM = lX
		gs = uQ
		goto ld
	}
	goto lp
lq:
	La = *(*int32)(unsafe.Add(a, uint32(b)+420))
	Lb = *(*int32)(unsafe.Add(a, uint32(b)+416))
	uP = Lb
	lX = La
	goto bY
le:
	lW = uO
	goto lf
lg:
	K9 = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	*(*int32)(unsafe.Add(a, uint32(gt))) = lW
	*(*int32)(unsafe.Add(a, uint32(gt)+4)) = K9
	m.G0 = cN + 16
	goto lq
b0:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ei
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gu
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	Lq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Lq + 1
	f = b
	goto a
ll:
	Lp = m.G0
	gw = Lp - 16
	m.G0 = gw
	*(*int64)(unsafe.Add(a, uint32(gw))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(gw+15)
	Fn8594(m, 16780778, gw, 19770160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	uT = 1
	uU = gu + uT
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = uU
	Ll = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	l6 = Ll + gu<<4
	*(*int32)(unsafe.Add(a, uint32(l6)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(l6)+4)) = Qy
	*(*int32)(unsafe.Add(a, uint32(l6))) = 2
	Lm = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if Lm != uT {
		goto b0
	}
	Ln = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	uV = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(Ln+uU<<4) <= uint32(uV) {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = uV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	Lo = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Lo + 1
	f = b
	goto a
lm:
	l5 = uS
	goto ln
lo:
	Lk = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	*(*int32)(unsafe.Add(a, uint32(gv))) = l5
	*(*int32)(unsafe.Add(a, uint32(gv)+4)) = Lk
	m.G0 = cO + 16
	goto bZ
cm:
	Lv = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if Lv != 0 {
		goto lr
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	Lw = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if ay != Lw {
		goto b1
	}
	gA = l1 + 52
	Lx = m.G0
	cP = Lx - 16
	m.G0 = cP
	l7 = 4
	uX = *(*int32)(unsafe.Add(a, uint32(gA)))
	Ly = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	uY = uX << 1
	if uint32(l7) < uint32(uY) {
		goto ls
	}
	l8 = l7
lt:
	Fn11529(m, cP+l7, uX, Ly, l8, 4, 16)
	a = m.M
	Lz = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	if Lz != 1 {
		goto lu
	}
	LA = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	LB = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	Fn8633(m, LA, LB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lv:
	Mo = m.G0
	gE = Mo - 16
	m.G0 = gE
	*(*int64)(unsafe.Add(a, uint32(gE))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(gE+15)
	Fn8594(m, 16780778, gE, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lw:
	Mn = m.G0
	gD = Mn - 16
	m.G0 = gD
	*(*int64)(unsafe.Add(a, uint32(gD))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(gD+15)
	Fn8594(m, 16780778, gD, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lx:
	Mm = m.G0
	gC = Mm - 16
	m.G0 = gC
	*(*int64)(unsafe.Add(a, uint32(gC))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(gC+15)
	Fn8594(m, 16780778, gC, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lr:
	Ml = m.G0
	gB = Ml - 16
	m.G0 = gB
	*(*int64)(unsafe.Add(a, uint32(gB))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(gB+15)
	Fn8594(m, 16780778, gB, 19770496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	uZ = 1
	u0 = ay + uZ
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = u0
	LD = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(LD+ay<<4))) = 0
	LE = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if LE != uZ {
		goto b2
	}
	LF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	u1 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(LF+u0<<4) <= uint32(u1) {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	LG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = LG + 1
	f = b
	goto a
ls:
	l8 = uY
	goto lt
lu:
	LC = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	*(*int32)(unsafe.Add(a, uint32(gA))) = l8
	*(*int32)(unsafe.Add(a, uint32(gA)+4)) = LC
	m.G0 = cP + 16
	goto b1
b2:
	LH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u2 = LH + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = u2
	if u2 != 0 {
		goto lx
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	l9 = b + 416
	D = l1 + 36
	ma = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if uint32(ma) <= uint32(ax) {
		goto ly
	}
	LI = *(*int32)(unsafe.Add(a, uint32(D)+52))
	u3 = 4
	LJ = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ab = LJ + ax<<(uint(u3)%32)
	LK = *(*int32)(unsafe.Add(a, uint32(ab)))
	switch LK {
	default:
		u6 = u3
	case 2:
		goto lz
	case 4, 5:
		goto lA
	case 6:
		goto lB
	case 7:
		goto lC
	case 8, 9:
		goto A
	}
lD:
	*(*int32)(unsafe.Add(a, uint32(ab+u6))) = gz
A:
	*(*int32)(unsafe.Add(a, uint32(l9))) = -2
lE:
	LQ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u7 = LQ + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = u7
	LR = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if LR == -2 {
		goto lF
	}
	QF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = QF
	QG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = QG
	QH = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = QH
	QI = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = QI
	QJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = QJ
	QK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = QK
	QL = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = QL
	QM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = QM
	f = b
	goto a
lA:
	u6 = 12
	goto lD
b3:
	u4 = LI + 4
	*(*int32)(unsafe.Add(a, uint32(D)+52)) = u4
	LP = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if LP == 0 {
		goto A
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if uint32(u4+ma<<4) <= uint32(u5) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l9)+4)) = u5
	*(*int32)(unsafe.Add(a, uint32(l9))) = 38
	goto lE
lC:
	mc = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	LN = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if mc != LN {
		goto lG
	}
	Fn11551(m, ab+4)
	a = m.M
lG:
	LO = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(LO+mc<<2))) = gz
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = mc + 1
	goto b3
lB:
	mb = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	LL = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if mb != LL {
		goto lH
	}
	Fn11551(m, ab+4)
	a = m.M
lH:
	LM = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(LM+mb<<2))) = gz
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = mb + 1
	goto b3
lz:
	Fn8594(m, 19773752, 73, 19773788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ly:
	Fn8611(m, ax, ma, 19773736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lF:
	if u7 != 0 {
		goto lw
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	md = b + 416
	me = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if uint32(me) <= uint32(ax) {
		goto lI
	}
	LS = *(*int32)(unsafe.Add(a, uint32(D)+52))
	u8 = 4
	LT = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ac = LT + ax<<(uint(u8)%32)
	LU = *(*int32)(unsafe.Add(a, uint32(ac)))
	switch LU {
	default:
		vb = u8
	case 2:
		goto lJ
	case 4, 5:
		goto lK
	case 6:
		goto lL
	case 7:
		goto lM
	case 8, 9:
		goto B
	}
lN:
	*(*int32)(unsafe.Add(a, uint32(ac+vb))) = ay
B:
	*(*int32)(unsafe.Add(a, uint32(md))) = -2
lO:
	L0 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	vc = L0 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = vc
	Ma = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if Ma == -2 {
		goto lP
	}
	QN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = QN
	QO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = QO
	QP = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = QP
	QQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = QQ
	QR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = QR
	QS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = QS
	QT = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = QT
	QU = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = QU
	f = b
	goto a
lK:
	vb = 12
	goto lN
b4:
	u9 = LS + 4
	*(*int32)(unsafe.Add(a, uint32(D)+52)) = u9
	LZ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if LZ == 0 {
		goto B
	}
	va = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if uint32(u9+me<<4) <= uint32(va) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(md)+4)) = va
	*(*int32)(unsafe.Add(a, uint32(md))) = 38
	goto lO
lM:
	mg = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	LX = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if mg != LX {
		goto lQ
	}
	Fn11551(m, ac+4)
	a = m.M
lQ:
	LY = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(LY+mg<<2))) = ay
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = mg + 1
	goto b4
lL:
	mf = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	LV = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if mf != LV {
		goto lR
	}
	Fn11551(m, ac+4)
	a = m.M
lR:
	LW = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(LW+mf<<2))) = ay
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = mf + 1
	goto b4
lJ:
	Fn8594(m, 19773752, 73, 19773788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lI:
	Fn8611(m, ax, me, 19773736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lP:
	if vc != 0 {
		goto lv
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	mh = b + 416
	mi = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if uint32(mi) <= uint32(gy) {
		goto lS
	}
	Mb = *(*int32)(unsafe.Add(a, uint32(D)+52))
	vd = 4
	Mc = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ad = Mc + gy<<(uint(vd)%32)
	Md = *(*int32)(unsafe.Add(a, uint32(ad)))
	switch Md {
	default:
		vg = vd
	case 2:
		goto lT
	case 4, 5:
		goto lU
	case 6:
		goto lV
	case 7:
		goto lW
	case 8, 9:
		goto C
	}
lX:
	*(*int32)(unsafe.Add(a, uint32(ad+vg))) = ay
C:
	*(*int32)(unsafe.Add(a, uint32(mh))) = -2
lY:
	Mj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Mj + 1
	Mk = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if Mk == -2 {
		goto lZ
	}
	QV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = QV
	QW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = QW
	QX = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = QX
	QY = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = QY
	QZ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = QZ
	Q0 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Q0
	Q1 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q1
	Q2 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q2
	f = b
	goto a
lU:
	vg = 12
	goto lX
b5:
	ve = Mb + 4
	*(*int32)(unsafe.Add(a, uint32(D)+52)) = ve
	Mi = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if Mi == 0 {
		goto C
	}
	vf = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if uint32(ve+mi<<4) <= uint32(vf) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(mh)+4)) = vf
	*(*int32)(unsafe.Add(a, uint32(mh))) = 38
	goto lY
lW:
	mk = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	Mg = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if mk != Mg {
		goto l0
	}
	Fn11551(m, ad+4)
	a = m.M
l0:
	Mh = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(Mh+mk<<2))) = ay
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = mk + 1
	goto b5
lV:
	mj = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	Me = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if mj != Me {
		goto l1
	}
	Fn11551(m, ad+4)
	a = m.M
l1:
	Mf = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(Mf+mj<<2))) = ay
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = mj + 1
	goto b5
lT:
	Fn8594(m, 19773752, 73, 19773788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lS:
	Fn8611(m, gy, mi, 19773736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	f = b
	goto a
ci:
	MC = m.G0
	gG = MC - 16
	m.G0 = gG
	*(*int64)(unsafe.Add(a, uint32(gG))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(gG+15)
	Fn8594(m, 16780778, gG, 19770480)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	vk = 1
	vl = ek + vk
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = vl
	Mx = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	vm = Mx + ek<<4
	*(*int32)(unsafe.Add(a, uint32(vm)+8)) = vh
	*(*int64)(unsafe.Add(a, uint32(vm))) = 3
	My = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if My != vk {
		goto b6
	}
	Mz = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	vn = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(Mz+vl<<4) <= uint32(vn) {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = vn
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	MA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = MA + 1
	f = b
	goto a
cj:
	mm = vj
	goto ck
cl:
	Mw = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	*(*int32)(unsafe.Add(a, uint32(gF))) = mm
	*(*int32)(unsafe.Add(a, uint32(gF)+4)) = Mw
	m.G0 = cQ + 16
	goto G
b6:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ek
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ek
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	MB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = MB + 1
	f = b
	goto a
}
func Fn11899(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, b, c, aa, C, D, E, F, ab, ac, ad, G, H, I, J, ae int32
	var af, ag, ah, q, K, L, r, s, t, u, ai, h, aj, l, ak, f int32
	var v, N, al, O, w, am, an, ao, ap, P, Q, aq, ar, as, R, at int32
	var au, av, g, d, i, j, k, aw, ax, ay, S, T, U, n, x, az int32
	var aA, y, z, aB, V, aC, e, aD, A, aE, aF, B, aG, aH, W, aI int32
	var X, Y, aJ, aK, aL, o, aM, p int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo int64
	Z = m.G0
	b = Z - 192
	m.G0 = b
	c = b + 76
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if aa == 1 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(D) <= uint32(C) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn11898(m, b+64, E, F)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	q = ad
	K = C + 1
	L = D
	r = E
	s = F
	t = ab
	u = ac
i:
	switch q + 3 {
	case 0:
		goto b
	case 1:
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	av = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = av
	aT = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aY
a:
	m.G0 = b + 192
	return
k:
	aM = m.G0
	p = aM - 16
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(p+15)
	Fn8594(m, 16780778, p, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aL = m.G0
	o = aL - 16
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(o+15)
	Fn8594(m, 16780778, o, 19770496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	g = l1 + 36
	d = b + 140
	i = K
	j = L
	k = t
m:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if aw == 1 {
		goto n
	}
	if uint32(j) <= uint32(i) {
		goto d
	}
	Fn11898(m, b+128, r, s)
	a = m.M
	aZ = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	ax = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	S = i + 1
	T = j
o:
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	n = *(*int32)(unsafe.Add(a, uint32(b)+132))
	x = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if x == -2 {
		goto p
	}
	if x != -3 {
		goto q
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto a
b:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if ai != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if h != aj {
		goto e
	}
	l = l1 + 52
	ak = m.G0
	f = ak - 16
	m.G0 = f
	v = 4
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	al = *(*int32)(unsafe.Add(a, uint32(l)+4))
	O = N << 1
	if uint32(v) < uint32(O) {
		goto r
	}
	w = v
s:
	Fn11529(m, f+v, N, al, w, 4, 16)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if am != 1 {
		goto t
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, an, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(H) <= uint32(G) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn11898(m, b+128, I, J)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(c))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aS
	ae = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+128))
	q = ah
	K = G
	L = H + -1
	r = I
	s = J
	t = af
	u = ag
	goto i
e:
	P = 1
	Q = h + P
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = Q
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(aq+h<<4))) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ar != P {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(as+Q<<4) <= uint32(R) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = at + 1
	goto a
r:
	w = O
	goto s
t:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ap
	m.G0 = f + 16
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = au + 1
	goto a
p:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aA != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	y = b + 128
	z = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(z) <= uint32(k) {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+52))
	V = 4
	aC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	e = aC + k<<(uint(V)%32)
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	switch aD {
	default:
		Y = V
	case 2:
		goto v
	case 4, 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	case 8, 9:
		goto c
	}
z:
	*(*int32)(unsafe.Add(a, uint32(e+Y))) = n
c:
	*(*int32)(unsafe.Add(a, uint32(y))) = -2
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aJ + 1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aK == -2 {
		goto B
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
	goto a
q:
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = az
	bb = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	goto a
n:
	if uint32(j) <= uint32(i) {
		goto d
	}
	Fn11898(m, b+128, r, s)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	ay = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	S = i
	T = j + -1
	goto o
w:
	Y = 12
	goto z
g:
	W = aB + 4
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = W
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aI == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(W+z<<4) <= uint32(X) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(y))) = 38
	goto A
y:
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if B != aG {
		goto C
	}
	Fn11551(m, e+4)
	a = m.M
C:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(aH+B<<2))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B + 1
	goto g
x:
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A != aE {
		goto D
	}
	Fn11551(m, e+4)
	a = m.M
D:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(aF+A<<2))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A + 1
	goto g
v:
	Fn8594(m, 19773752, 73, 19773788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8611(m, k, z, 19773736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	i = S
	j = T
	k = U
	goto m
}
func Fn11903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bg, b, bh, aw, u, d, bi, bj, j, x, y, X, Y, bk, bl, k int32
	var Z, ax, bm, ay, aa, bn, bo, bp, bq, z, br, az, ab, bs, c, A int32
	var v, bt, B, bu, l, ac, aA, bv, aB, ad, bw, bx, by, bz, aC, C int32
	var bA, aD, D, bB, ae, E, bC, aE, aF, F, G, aG, aH, bD, bE, h int32
	var af, ag, bF, bG, n, ah, aI, bH, aJ, ai, bI, bJ, bK, bL, bM, aj int32
	var bN, bO, o, ak, aK, bP, aL, al, bQ, bR, bS, bT, bU, aM, H, bV int32
	var I, bW, p, am, aN, bX, aO, an, bY, bZ, b0, b1, aP, aQ, b2, aR int32
	var J, b3, b4, aS, b5, b6, b7, i, b8, b9, K, ca, s, aT, aU, aV int32
	var L, N, cb, O, P, w, Q, R, aW, cc, cd, ce, cf, q, cg, S int32
	var ch, r, ao, aX, ci, aY, ap, cj, ck, cl, cm, aZ, a0, cn, T, co int32
	var cp, a1, cq, a2, a3, a4, cr, a5, e, aq, cs, a6, ct, f, cu, ar int32
	var cv, cw, as, cx, cy, a7, cz, a8, a9, cA, ba, cB, at, cC, bb, cD int32
	var g, cE, au, cF, cG, av, cH, cI, bc, cJ, bd, be, cK, cL, cM, t int32
	var cN, U, cO, V, cP, W int32
	var bf, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int64
	var c5, c6, c7, c8, c9, da, db int64
	_ = bC
	bg = m.G0
	b = bg - 64
	m.G0 = b
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	switch bh {
	default:
	case 1:
		goto v
	case 2:
		goto g
	}
w:
	if l3 != 0 {
		goto x
	}
	d = 0
h:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if bi != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bj == 0 {
		goto z
	}
	if 2147483646 < uint32(l2) {
		goto A
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if uint32(j) < uint32(x) {
		ab = x
		goto i
	}
	y = l1 + 76
	X = x
	Y = x * 12
B:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if X != bk {
		goto j
	}
	bl = m.G0
	k = bl - 16
	m.G0 = k
	Z = 4
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	bm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ay = ax << 1
	if uint32(Z) < uint32(ay) {
		goto C
	}
	aa = Z
D:
	Fn11529(m, k+Z, ax, bm, aa, 4, 12)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bn != 1 {
		goto E
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn8633(m, bo, bp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 64
	return
k:
	Fn11898(m, b, l1, l5)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	if aW == -2 {
		goto F
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = cc
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cV
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l0))) = aW
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	goto a
c:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = cb + 1
	if N == -2 {
		w = L
		goto k
	}
	O = L
	P = N
	goto b
l:
	if d == -1 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aV + -1
	if aV != 1 {
		goto d
	}
	if uint32(l4+11) < 4 {
		goto d
	}
	Fn12725(m, d)
	a = m.M
d:
	L = aT
	N = aU
	goto c
z:
	ca = m.G0
	s = ca - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(s))) = 19773180
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(s)
	Fn8594(m, 16780778, s+8, 19773212)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	b9 = m.G0
	K = b9 - 16
	m.G0 = K
	*(*int64)(unsafe.Add(a, uint32(K))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(K+15)
	Fn8594(m, 16780778, K, 19770368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn11121(m, aw, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	b7 = m.G0
	i = b7 - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 35
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19759052
	b8 = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(b8)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19624008
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn11145(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11898(m, l0, l1, l5)
	a = m.M
	goto a
v:
	if l2 != 0 {
		goto g
	}
	goto w
x:
	if 2147483637 <= uint32(l4) {
		goto H
	}
	aw = (l4 + 11) & 2147483644
	u = Fn12723(m, aw)
	a = m.M
	if u == 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(u))) = 4294967297
	if l4 == 0 {
		d = u
		goto h
	}
	base.MemoryCopy(m, u+8, l3, l4)
	d = u
	goto h
I:
	if l2 == A {
		goto m
	}
	af = A
	ag = A << 3
J:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if af != bF {
		goto n
	}
	bG = m.G0
	n = bG - 16
	m.G0 = n
	ah = 4
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = aI << 1
	if uint32(ah) < uint32(aJ) {
		goto K
	}
	ai = ah
L:
	Fn11529(m, n+ah, aI, bH, ai, 4, 8)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bI != 1 {
		goto M
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn8633(m, bJ, bK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bE = m.G0
	h = bE - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	bf = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bf | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bf | base.I64_extend_i32_u(h+12)
	Fn8594(m, 16778292, h+16, 19773164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if d != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	O = l2
	P = 39
	goto b
i:
	if uint32(ab) <= uint32(j) {
		goto N
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	c = bs + j*12
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(A) <= uint32(l2) {
		goto I
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if v != bt {
		goto o
	}
	B = l1 + 52
	bu = m.G0
	l = bu - 16
	m.G0 = l
	ac = 4
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	bv = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aB = aA << 1
	if uint32(ac) < uint32(aB) {
		goto P
	}
	ad = ac
Q:
	Fn11529(m, l+ac, aA, bv, ad, 4, 16)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bw != 1 {
		goto R
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)+8))
	by = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn8633(m, bx, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ab = z
	goto i
j:
	z = X + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = z
	br = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	az = br + Y
	*(*int64)(unsafe.Add(a, uint32(az))) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(az+8))) = 0
	if j+1 != z {
		X = z
		Y = Y + 12
		goto B
	}
	goto S
C:
	aa = ay
	goto D
E:
	bq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = aa
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bq
	m.G0 = k + 16
	goto j
o:
	aC = 1
	C = v + aC
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = C
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aD = 4
	D = bA + v<<(uint(aD)%32)
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(D))) = aD
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if bB != aC {
		F = v
		G = -2
		goto T
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bC = base.B2i32(uint32(E) < uint32(ae+C<<4))
	if uint32(E) < uint32(ae+C<<4) {
		goto U
	}
	aE = -2
V:
	if uint32(E) < uint32(ae+C<<4) {
		goto W
	}
	aF = v
X:
	F = aF
	G = aE
T:
	if d == 0 {
		L = F
		N = G
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + -1
	if aG != 1 {
		L = F
		N = G
		goto c
	}
	aT = F
	aU = G
	goto l
P:
	ad = aB
	goto Q
R:
	bz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = ad
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bz
	m.G0 = l + 16
	goto o
U:
	aE = 38
	goto V
W:
	aF = E
	goto X
O:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aH + -1
	if aH == 1 {
		aT = l2
		aU = 39
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = bD + 1
	O = l2
	P = 39
	goto b
m:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if l2 != bN {
		goto p
	}
	bO = m.G0
	o = bO - 16
	m.G0 = o
	ak = 4
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = aK << 1
	if uint32(ak) < uint32(aL) {
		goto Y
	}
	al = ak
Z:
	Fn11529(m, o+ak, aK, bP, al, 4, 8)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bQ != 1 {
		goto aa
	}
	bR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn8633(m, bR, bS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	goto m
n:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(bM+ag))) = 0
	aj = af + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	if l2 != aj {
		af = aj
		ag = ag + 8
		goto J
	}
	goto ab
K:
	ai = aJ
	goto L
M:
	bL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bL
	m.G0 = n + 16
	goto n
p:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = bU + l2<<3
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(aM))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + 1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if H != bV {
		goto q
	}
	I = l1 + 52
	bW = m.G0
	p = bW - 16
	m.G0 = p
	am = 4
	aN = *(*int32)(unsafe.Add(a, uint32(I)))
	bX = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aO = aN << 1
	if uint32(am) < uint32(aO) {
		goto ac
	}
	an = am
ad:
	Fn11529(m, p+am, aN, bX, an, 4, 16)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bY != 1 {
		goto ae
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, bZ, b0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	goto p
Y:
	al = aL
	goto Z
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bT
	m.G0 = o + 16
	goto af
q:
	aP = 1
	aQ = H + aP
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = aQ
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aR = 4
	J = b2 + H<<(uint(aR)%32)
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(J))) = aR
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if b3 != aP {
		goto ag
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(aS) < uint32(b4+aQ<<4) {
		goto ah
	}
ag:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = b5 + 1
	w = H
	goto k
ac:
	an = aO
	goto ad
ae:
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(I))) = an
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = b1
	m.G0 = p + 16
	goto q
ah:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = b6 + 1
	O = aS
	P = 38
	goto b
F:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if cd != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ce == 0 {
		goto aj
	}
	if uint32(l2) <= 2147483646 {
		goto ak
	}
	a2 = l2
	a3 = 39
	a4 = 0
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(l0))) = a3
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = a4
	goto a
am:
	cP = m.G0
	W = cP - 16
	m.G0 = W
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(W+15)
	Fn8594(m, 16780778, W, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	cO = m.G0
	V = cO - 16
	m.G0 = V
	*(*int64)(unsafe.Add(a, uint32(V))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(V+15)
	Fn8594(m, 16780778, V, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	cN = m.G0
	U = cN - 16
	m.G0 = U
	*(*int64)(unsafe.Add(a, uint32(U))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(U+15)
	Fn8594(m, 16780778, U, 19770240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cM = m.G0
	t = cM - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(t))) = 19773180
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(t)
	Fn8594(m, 16780778, t+8, 19773212)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	a5 = cr + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = a5
	if a5 != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	e = l1 + 36
	aq = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(aq) <= uint32(w) {
		goto ao
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+52))
	a6 = 4
	ct = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f = ct + w<<(uint(a6)%32)
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	switch cu {
	default:
		a9 = a6
	case 2:
		goto ap
	case 4, 5:
		goto aq
	case 6:
		goto ar
	case 7:
		goto as
	case 8, 9:
		goto e
	}
at:
	*(*int32)(unsafe.Add(a, uint32(f+a9))) = R
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
au:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ba = cA + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = ba
	cB = *(*int32)(unsafe.Add(a, uint32(b)))
	if cB == -2 {
		goto av
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c3
	goto a
ak:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if q != cg {
		goto s
	}
	S = l1 + 52
	ch = m.G0
	r = ch - 16
	m.G0 = r
	ao = 4
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	ci = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aY = aX << 1
	if uint32(ao) < uint32(aY) {
		goto aw
	}
	ap = ao
ax:
	Fn11529(m, r+ao, aX, ci, ap, 4, 16)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cj != 1 {
		goto ay
	}
	ck = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn8633(m, ck, cl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aZ = 1
	a0 = q + aZ
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = a0
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	T = cn + q<<4
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(T))) = 5
	co = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if co != aZ {
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(cp+a0<<4) <= uint32(a1) {
		goto r
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	a2 = a1
	a3 = 38
	a4 = cq + 1
	goto al
aw:
	ap = aY
	goto ax
ay:
	cm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(S))) = ap
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = cm
	m.G0 = r + 16
	goto s
aq:
	a9 = 12
	goto at
t:
	a7 = cs + 4
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = a7
	cz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cz == 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(a7+aq<<4) <= uint32(a8) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto au
as:
	as = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if as != cx {
		goto az
	}
	Fn11551(m, f+4)
	a = m.M
az:
	cy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(cy+as<<2))) = R
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = as + 1
	goto t
ar:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ar != cv {
		goto aA
	}
	Fn11551(m, f+4)
	a = m.M
aA:
	cw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(cw+ar<<2))) = R
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ar + 1
	goto t
ap:
	Fn8594(m, 19773752, 73, 19773788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn8611(m, w, aq, 19773736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	if ba != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	at = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(at) <= uint32(Q) {
		goto aB
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+52))
	bb = 4
	cD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	g = cD + Q<<(uint(bb)%32)
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	switch cE {
	default:
		be = bb
	case 2:
		goto aC
	case 4, 5:
		goto aD
	case 6:
		goto aE
	case 7:
		goto aF
	case 8, 9:
		goto f
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(g+be))) = q
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
aH:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = cK + 1
	cL = *(*int32)(unsafe.Add(a, uint32(b)))
	if cL == -2 {
		goto aI
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = db
	goto a
aD:
	be = 12
	goto aG
u:
	bc = cC + 4
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = bc
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cJ == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(bc+at<<4) <= uint32(bd) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto aH
aF:
	av = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if av != cH {
		goto aJ
	}
	Fn11551(m, g+4)
	a = m.M
aJ:
	cI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(cI+av<<2))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = av + 1
	goto u
aE:
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if au != cF {
		goto aK
	}
	Fn11551(m, g+4)
	a = m.M
aK:
	cG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(cG+au<<2))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = au + 1
	goto u
aC:
	Fn8594(m, 19773752, 73, 19773788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn8611(m, Q, at, 19773736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto a
}
func Fn11907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aQ, b, r, D, ab, aR, aS, i, aT, s, aU, k, E, ac, aV, ad int32
	var F, aW, aX, aY, aZ, ae, af, a0, a1, a2, ag, a3, a4, t, a5, G int32
	var c, j, u, H, ah, p, a6, a7, l, I, ai, a8, aj, J, a9, ba int32
	var bb, bc, ak, al, bd, am, be, bf, an, bg, v, q, bh, bi, n, K int32
	var ao, bj, ap, L, bk, bl, bm, bn, aq, ar, bo, as, bp, bq, at, au int32
	var br, bs, w, d, bt, N, x, av, bu, bv, O, bw, aw, bx, e, by int32
	var P, bz, bA, Q, bB, bC, ax, bD, ay, az, bE, aA, bF, R, bG, aB int32
	var bH, f, bI, S, bJ, bK, T, bL, bM, aC, bN, aD, aE, bO, aF, bP int32
	var U, bQ, aG, bR, g, bS, V, bT, bU, W, bV, bW, aH, bX, aI, aJ int32
	var bY, X, bZ, aK, b0, y, b1, z, b2, A, aL, B, o, Y, b3, aM int32
	var b4, h, b5, Z, b6, b7, aa, b8, b9, aN, ca, aO, aP, cb, cc, cd int32
	var C int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int64
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	Fn11899(m, b, l1, b+64)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if ab == -2 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aR
	ce = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cj
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
a:
	m.G0 = b + 80
	return
q:
	cd = m.G0
	C = cd - 16
	m.G0 = C
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(C+15)
	Fn8594(m, 16780778, C, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if l5 == l4 {
		goto r
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aS != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if i != aT {
		goto g
	}
	s = l1 + 52
	aU = m.G0
	k = aU - 16
	m.G0 = k
	E = 4
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ad = ac << 1
	if uint32(E) < uint32(ad) {
		goto t
	}
	F = E
u:
	Fn11529(m, k+E, ac, aV, F, 4, 16)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aW != 1 {
		goto v
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn8633(m, aX, aY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	G = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = G
	if uint32(l4) < uint32(l5) {
		goto w
	}
	aL = G
	B = r
x:
	if aL != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	o = l1 + 36
	Y = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if uint32(Y) <= uint32(B) {
		goto y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+52))
	aM = 4
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	h = b4 + B<<(uint(aM)%32)
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	switch b5 {
	default:
		aP = aM
	case 2:
		goto z
	case 4, 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	case 8, 9:
		goto c
	}
D:
	*(*int32)(unsafe.Add(a, uint32(h+aP))) = i
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
E:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = cb + 1
	cc = *(*int32)(unsafe.Add(a, uint32(b)))
	if cc == -2 {
		goto F
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cV
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto a
s:
	a4 = m.G0
	t = a4 - 16
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(t+15)
	Fn8594(m, 16780778, t, 19770496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ae = 1
	af = i + ae
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = af
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(a0+i<<4))) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if a1 != ae {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(a2+af<<4) <= uint32(ag) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = a3 + 1
	goto a
t:
	F = ad
	goto u
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = F
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aZ
	m.G0 = k + 16
	goto g
w:
	c = l1 + 36
	j = l1 + 52
	u = r
	H = G
	ah = l5 - l4
G:
	if l3 != 0 {
		goto H
	}
	if H != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if p != a6 {
		goto i
	}
	a7 = m.G0
	l = a7 - 16
	m.G0 = l
	I = 4
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aj = ai << 1
	if uint32(I) < uint32(aj) {
		goto J
	}
	J = I
K:
	Fn11529(m, l+I, ai, a8, J, 4, 16)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if a9 != 1 {
		goto L
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn8633(m, ba, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	b2 = m.G0
	A = b2 - 16
	m.G0 = A
	*(*int64)(unsafe.Add(a, uint32(A))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(A+15)
	Fn8594(m, 16780778, A, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	b1 = m.G0
	z = b1 - 16
	m.G0 = z
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(z+15)
	Fn8594(m, 16780778, z, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	b0 = m.G0
	y = b0 - 16
	m.G0 = y
	*(*int64)(unsafe.Add(a, uint32(y))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(y+15)
	Fn8594(m, 16780778, y, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = bt + 1
	Fn11898(m, b, l1, l2)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if av == -2 {
		goto P
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bu
	ck = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	goto a
Q:
	bs = m.G0
	w = bs - 16
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(w+15)
	Fn8594(m, 16780778, w, 19770544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	br = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = br + 1
	goto a
H:
	if H != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if q != bh {
		goto k
	}
	bi = m.G0
	n = bi - 16
	m.G0 = n
	K = 4
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ap = ao << 1
	if uint32(K) < uint32(ap) {
		goto R
	}
	L = K
S:
	Fn11529(m, n+K, ao, bj, L, 4, 16)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bk != 1 {
		goto T
	}
	bl = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn8633(m, bl, bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bg = m.G0
	v = bg - 16
	m.G0 = v
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(v+15)
	Fn8594(m, 16780778, v, 19770384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ak = 1
	al = p + ak
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = al
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	am = bd + p<<4
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(am))) = 7
	be = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if be != ak {
		d = p
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(an) < uint32(bf+al<<4) {
		au = an
		goto j
	}
	d = p
	goto b
J:
	J = aj
	goto K
L:
	bc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bc
	m.G0 = l + 16
	goto i
k:
	aq = 1
	ar = q + aq
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = ar
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	as = bo + q<<4
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(as))) = 6
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if bp != aq {
		d = q
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(bq+ar<<4) <= uint32(at) {
		d = q
		goto b
	}
	au = at
	goto j
R:
	L = ap
	goto S
T:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bn
	m.G0 = n + 16
	goto k
P:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if bv != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(O) <= uint32(u) {
		goto U
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aw = 4
	bx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = bx + u<<(uint(aw)%32)
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	switch by {
	default:
		az = aw
	case 2:
		goto V
	case 4, 5:
		goto W
	case 6:
		goto X
	case 7:
		goto Y
	case 8, 9:
		goto d
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(e+az))) = d
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
aa:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aA = bE + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aA
	bF = *(*int32)(unsafe.Add(a, uint32(b)))
	if bF == -2 {
		goto ab
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cx
	goto a
W:
	az = 12
	goto Z
l:
	ax = bw + 4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ax
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bD == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(ax+O<<4) <= uint32(ay) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto aa
Y:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Q != bB {
		goto ac
	}
	Fn11551(m, e+4)
	a = m.M
ac:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(bC+Q<<2))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q + 1
	goto l
X:
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if P != bz {
		goto ad
	}
	Fn11551(m, e+4)
	a = m.M
ad:
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(bA+P<<2))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P + 1
	goto l
V:
	Fn8594(m, 19773752, 73, 19773788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn8611(m, u, O, 19773736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if aA != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(R) <= uint32(d) {
		goto ae
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aB = 4
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = bH + d<<(uint(aB)%32)
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	switch bI {
	default:
		aE = aB
	case 2:
		goto af
	case 4, 5:
		goto ag
	case 6:
		goto ah
	case 7:
		goto ai
	case 8, 9:
		goto e
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(f+aE))) = x
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
ak:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aF = bO + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aF
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	if bP == -2 {
		goto al
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cF
	goto a
ag:
	aE = 12
	goto aj
m:
	aC = bG + 4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aC
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bN == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(aC+R<<4) <= uint32(aD) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto ak
ai:
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if T != bL {
		goto am
	}
	Fn11551(m, f+4)
	a = m.M
am:
	bM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(bM+T<<2))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T + 1
	goto m
ah:
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if S != bJ {
		goto an
	}
	Fn11551(m, f+4)
	a = m.M
an:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(bK+S<<2))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S + 1
	goto m
af:
	Fn8594(m, 19773752, 73, 19773788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn8611(m, d, R, 19773736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	if aF != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(U) <= uint32(d) {
		goto ao
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aG = 4
	bR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = bR + d<<(uint(aG)%32)
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	switch bS {
	default:
		aJ = aG
	case 2:
		goto ap
	case 4, 5:
		goto aq
	case 6:
		goto ar
	case 7:
		goto as
	case 8, 9:
		goto f
	}
at:
	*(*int32)(unsafe.Add(a, uint32(g+aJ))) = i
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
au:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	X = bY + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = X
	bZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if bZ == -2 {
		goto av
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cN
	goto a
aq:
	aJ = 12
	goto at
n:
	aH = bQ + 4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aH
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bX == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(aH+U<<4) <= uint32(aI) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto au
as:
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if W != bV {
		goto aw
	}
	Fn11551(m, g+4)
	a = m.M
aw:
	bW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bW+W<<2))) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W + 1
	goto n
ar:
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if V != bT {
		goto ax
	}
	Fn11551(m, g+4)
	a = m.M
ax:
	bU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bU+V<<2))) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = V + 1
	goto n
ap:
	Fn8594(m, 19773752, 73, 19773788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn8611(m, d, U, 19773736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	aK = ah + -1
	if aK == 0 {
		aL = X
		B = N
		goto x
	}
	u = N
	H = X
	ah = aK
	goto G
A:
	aP = 12
	goto D
o:
	aN = b3 + 4
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = aN
	ca = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ca == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(aN+Y<<4) <= uint32(aO) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	goto E
C:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aa != b8 {
		goto ay
	}
	Fn11551(m, h+4)
	a = m.M
ay:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b9+aa<<2))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa + 1
	goto o
B:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if Z != b6 {
		goto az
	}
	Fn11551(m, h+4)
	a = m.M
az:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b7+Z<<2))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Z + 1
	goto o
z:
	Fn8594(m, 19773752, 73, 19773788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8611(m, B, Y, 19773736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto a
}
