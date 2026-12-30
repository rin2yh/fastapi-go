//go:build !arm64 && !amd64

package p16

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p15"
	"unsafe"
)

func Fn1198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ar, b, as, v, w, D, at, au, g, p, av, aw, ax, q, E int32
	var x, ay, az, e, r, aA, aB, aC, F, G, H, aD, y, aE, l, I int32
	var J, aF, aG, aH, K, d, aI, aJ, z, A, L, N, O, P, k, Q int32
	var n, R, S, c, T, U, V, W, X, aK, aL, Y, Z, aa, aM, s int32
	var B, ab, f, t, ac, ad, ae, af, ag, h, i, ah, ai, aj, ak, al int32
	var am, an, ao, j, u, ap, aq, o int32
	var aN int64
	_, _ = ax, aC
	C = 0
	ar = m.G0
	b = ar - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	as = m.G1
	aN = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	if l3 == C {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 4887
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 125320
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, r+124861, b)
	a = m.M
a:
	an = m.G1
	Fn1153(m, an+4865, 47, an+3864)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		o = j
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		o = j
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		o = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = j
	goto c
b:
	ao = m.G1
	Fn1153(m, ao+4865, 56, ao+3864)
	a = m.M
	j = 0
	goto d
u:
	H = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[2])))
	y = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[3])))
	aE = *(*int32)(unsafe.Add(a, uint32(y)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aD, y, aE)
	a = m.M
	if l == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		d = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = I + 1
	d = l
l:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = m.G12
	if aI == aJ {
		goto w
	}
	k = 0
	Q = b + 60
	n = d
	R = -2147483648
x:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	c = Fn1150(m, n, Q, R)
	a = m.M
	if k == S {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	X = 0
	if c != 0 {
		goto y
	}
	h = X
	i = 0
f:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if h == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if i == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
z:
	if g == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
h:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[1])))
	e = m.Env.PyNumber_Add(m, x, az)
	a = m.M
	if e != 0 {
		goto u
	}
	goto b
j:
	if l2 != 1 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	x = q
	goto h
k:
	at = m.G1
	au = Fn1199(m, l3, l1+l2<<2, b+56, b+52, l2, v, at+4887)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au < 0 {
		goto z
	}
	if l2 != 0 {
		x = g
		goto h
	}
	if g != 0 {
		x = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 4887
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 125320
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, p+124861, b+32)
	a = m.M
	goto a
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto k
o:
	ag = 0
	h = ag
	i = ag
	goto f
v:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto C
	}
	aF = m.G22
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_GivenExceptionMatches(m, J, aG)
	a = m.M
	if aH == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	K = Fn1155(m, y)
	a = m.M
	if K == 0 {
		goto o
	}
	d = K
	goto l
w:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
D:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
E:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto p
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	k = A
	Q = b + 56
	n = z
	R = 1
	goto x
y:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = m.G27
	if aK != aL {
		goto F
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y <= 1073741823 {
		goto G
	}
	f = c
i:
	t = m.Env.PyNumber_Add(m, e, f)
	a = m.M
	if t == 0 {
		h = X
		i = f
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		j = t
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		j = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = t
	goto d
r:
	if 1073741823 < B {
		f = s
		goto i
	}
	ab = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		f = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = s
	goto i
F:
	aa = m.Env.PyObject_Str(m, c)
	a = m.M
	if aa != 0 {
		goto H
	}
	h = c
	i = 0
	goto f
G:
	Z = Y + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	s = c
	B = Z
	goto r
H:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	s = aa
	B = aM
	goto r
}
func Fn2429(m *base.Module, l0 int32) int32 {
	a := m.M
	var CU, b, CV, l7, CW, CX, CY, l8, l9, hy, iE, ma, mb, mc, md, me int32
	var mf, iF, CZ, C0, C1, C2, iG, mg, iH, mh, C3, mi, iI, C4, mj, C5 int32
	var mk, ml, mm, mn, mo, mp, mq, iJ, ar, eL, mr, ms, iK, C6, C7, d5 int32
	var hz, c6, C8, C9, mt, mu, Da, mv, mw, iL, eM, Db, Dc, iM, hA, iN int32
	var iO, hB, hC, iP, iQ, hD, iR, Dd, De, mx, my, hE, Df, hF, mz, mA int32
	var Dg, mB, mC, iS, hG, mD, mE, mF, iT, iU, mG, mH, mI, mJ, mK, iV int32
	var mL, Dh, Di, Dj, mM, bu, Dk, mN, d6, Dl, mO, Dm, mP, Dn, mQ, Do int32
	var mR, mS, mT, Dp, mU, Dq, mV, Dr, Ds, mW, eN, mX, mY, mZ, m0, Dt int32
	var Du, m1, Dv, Dw, iW, Dx, m2, Dy, Dz, DA, iX, DB, DC, DD, DE, iY int32
	var DF, DG, m3, DH, DI, DJ, DK, DL, DM, DN, as, DO, iZ, DP, DQ, d7 int32
	var m4, DR, DS, DT, m5, m6, i0, DU, DV, d8, m7, DW, DX, DY, m8, m9 int32
	var i1, DZ, D0, d9, na, D1, D2, D3, nb, nc, i2, D4, D5, ea, nd, D6 int32
	var D7, D8, ne, nf, i3, D9, Ea, eb, ng, Eb, Ec, Ed, nh, ni, hH, Ee int32
	var Ef, ec, nj, Eg, Eh, Ei, nk, nl, i4, Ej, Ek, at, i5, nm, nn, ed int32
	var no, ee, np, El, Em, En, nq, nr, ef, ns, Eo, Ep, Eq, nt, nu, eg int32
	var nv, Er, Es, Et, eO, nw, nx, ny, nz, nA, Eu, a0, nB, nC, hI, nD int32
	var eh, nE, Ev, Ew, Ex, nF, nG, ei, nH, Ey, Ez, EA, eP, nI, nJ, nK int32
	var nL, nM, EB, EC, c7, nN, ED, nO, ej, nP, EE, EF, EG, eQ, nQ, nR int32
	var nS, nT, i6, EH, EI, EJ, EK, EL, EM, cg, EN, nU, EO, nV, EP, EQ int32
	var c8, nW, nX, ER, ES, eR, ek, nY, nZ, n0, n1, n2, n3, ET, EU, EV int32
	var n4, n5, i7, EW, EX, EY, EZ, E0, E1, ch, E2, n6, E3, n7, E4, E5 int32
	var c9, n8, n9, E6, E7, eS, el, oa, ob, oc, od, oe, of, E8, E9, Fa int32
	var og, oh, i8, Fb, Fc, Fd, Fe, i9, Ff, Fg, Fh, Fi, Fj, Fk, ci, Fl int32
	var oi, Fm, oj, Fn, Fo, a1, ok, ol, om, on, Fp, Fq, au, ja, Fr, oo int32
	var op, Fs, Ft, Fu, Fv, Fw, Fx, Fy, Fz, FA, FB, FC, hJ, FD, jb, hK int32
	var oq, aG, FE, FF, av, or, os, jc, FG, ot, ou, FH, FI, FJ, FK, FL int32
	var FM, FN, FO, FP, FQ, FR, hL, jd, FS, hM, je, ov, a2, jf, FT, FU int32
	var FV, ow, ox, FW, FX, oy, oz, oA, oB, oC, eT, oD, oE, oF, oG, em int32
	var oH, oI, oJ, oK, oL, oM, FY, FZ, F0, oN, oO, F1, F2, cj, F3, oP int32
	var F4, oQ, F5, F6, da, oR, oS, F7, F8, eU, en, oT, oU, oV, oW, oX int32
	var oY, F9, Ga, Gb, oZ, o0, aw, o1, hN, o2, Gc, Gd, Ge, o3, o4, Gf int32
	var Gg, Gh, o5, o6, Gi, Gj, Gk, o7, eV, Gl, Gm, Gn, Go, ck, o8, Gp int32
	var eW, jg, o9, Gq, Gr, Gs, pa, pb, Gt, Gu, cl, Gv, pc, Gw, pd, Gx int32
	var Gy, db, pe, pf, jh, pg, O, ph, pi, pj, f, eX, pk, pl, i, hO int32
	var ji, pm, Gz, GA, d, eY, pn, GB, GC, po, pp, jj, GD, GE, cm, GF int32
	var pq, GG, pr, GH, GI, cn, ps, pt, bv, pu, pv, GJ, GK, GL, pw, px int32
	var GM, GN, GO, jk, eZ, GP, GQ, GR, GS, co, GT, GU, jl, py, e0, dc int32
	var pz, pA, pB, pC, GV, GW, GX, pD, GY, GZ, pE, pF, jm, pG, pH, jn int32
	var G4, G5, cp, G9, pI, Ha, pJ, Hb, Hc, cq, pK, pL, cr, pM, pN, Hd int32
	var He, Hf, jo, e1, Hg, Hh, Hi, Hj, dd, Hk, e2, de, pO, pP, pQ, pR int32
	var Hl, Hm, Hn, pS, Ho, Hp, pT, pU, jp, pV, pW, jq, Hq, Hr, cs, Hs int32
	var pX, Ht, pY, Hu, Hv, ct, pZ, p0, bw, p1, p2, Hw, Hx, Hy, p3, p4 int32
	var Hz, HA, HB, jr, e3, HC, HD, HE, HF, df, HG, e4, dg, p5, p6, p7 int32
	var p8, HH, HI, HJ, p9, HK, HL, qa, qb, js, qc, qd, jt, HM, HN, cu int32
	var HO, qe, HP, qf, HQ, HR, cv, qg, qh, a3, qi, qj, HS, HT, HU, qk int32
	var ql, HV, HW, HX, qm, qn, HY, HZ, H0, ju, e5, H1, H2, H3, H4, dh int32
	var H5, e6, di, qo, qp, qq, qr, H6, H7, H8, qs, H9, Ia, qt, qu, jv int32
	var qv, qw, jw, Ib, Ic, cw, Id, qx, Ie, qy, If, Ig, cx, qz, qA, aL int32
	var qB, qC, Ih, Ii, Ij, qD, qE, Ik, Il, Im, qF, qG, In, Io, Ip, qH int32
	var qI, Iq, Ir, Is, jx, e7, It, Iu, Iv, Iw, cy, Ix, Iy, jy, qJ, e8 int32
	var dj, qK, qL, qM, qN, Iz, IA, IB, qO, IC, ID, qP, qQ, jz, qR, qS int32
	var a4, qT, qU, IE, IF, IG, qV, qW, IH, II, IJ, qX, qY, IK, IL, IM int32
	var jA, e9, IN, IO, IP, IQ, a5, IR, IS, jB, qZ, fa, IT, IU, IV, q0 int32
	var IW, IX, q1, q2, q3, jC, IY, IZ, cz, I0, q4, I1, q5, I2, I3, cA int32
	var q6, q7, bx, q8, q9, I4, I5, I6, ra, rb, I7, I8, I9, jD, fb, Ja int32
	var Jb, Jc, Jd, dk, Je, fc, dl, rc, rd, re, rf, Jf, Jg, Jh, rg, Ji int32
	var Jj, rh, ri, rj, jE, Jk, Jl, cB, Jm, rk, Jn, rl, Jo, Jp, cC, rm int32
	var rn, cD, ro, rp, Jq, Jr, Js, jF, fd, Jt, Ju, Jv, Jw, dm, Jx, fe int32
	var dn, rq, rr, rs, rt, Jy, Jz, JA, ru, JB, JC, rv, rw, rx, jG, JD int32
	var JE, cE, JF, ry, JG, rz, JH, JI, cF, rA, rB, a6, rC, rD, JJ, JK int32
	var JL, rE, rF, JM, JN, JO, rG, rH, JP, JQ, JR, jH, ff, JS, JT, JU int32
	var JV, cG, JW, JX, jI, rI, fg, do, rJ, rK, rL, rM, JY, JZ, J0, rN int32
	var J1, J2, rO, rP, rQ, jJ, J3, J4, cH, J5, rR, J6, rS, J7, J8, by int32
	var rT, rU, ax, rV, rW, J9, Ka, Kb, rX, rY, Kc, Kd, Ke, rZ, r0, Kf int32
	var Kg, Kh, r1, r2, Ki, Kj, Kk, r3, r4, Kl, Km, Kn, jK, fh, Ko, Kp int32
	var Kq, Kr, cI, Ks, Kt, jL, r5, fi, dp, r6, r7, r8, r9, Ku, Kv, Kw int32
	var sa, Kx, Ky, sb, sc, sd, cJ, se, sf, Kz, KA, KB, jM, fj, KC, KD int32
	var KE, KF, bz, KG, fk, KH, KI, KJ, sg, KK, KL, sh, si, jN, sj, sk int32
	var aM, sl, sm, KM, KN, KO, sn, so, KP, KQ, KR, sp, sq, KS, KT, KU int32
	var sr, ss, KV, KW, KX, jO, fl, KY, KZ, K0, K1, bA, K2, fm, K3, K4 int32
	var K5, st, K6, K7, su, sv, sw, K8, K9, dq, La, sx, Lb, Lc, Ld, sy int32
	var sz, sA, sB, sC, sD, sE, sF, Le, P, sG, H, jP, sH, sI, I, hP int32
	var jQ, sJ, Lf, Lg, C, sK, Lh, Li, sL, sM, Lj, Lk, sN, sO, sP, Ll int32
	var Lm, sQ, sR, Ln, Lo, sS, sT, sU, Lp, Lq, sV, sW, Lr, Ls, sX, sY int32
	var sZ, Lt, Lu, s0, jR, cK, s1, s2, Lv, Lw, Lx, fn, Ly, Lz, LA, LB int32
	var cL, LC, fo, dr, hQ, s3, s4, LD, LE, LF, s5, LG, LH, s6, s7, s8 int32
	var cM, s9, ta, LI, LJ, LK, jS, fp, LL, LM, LN, LO, ds, LP, fq, tb int32
	var LQ, LR, dt, tc, td, LS, LT, LU, te, LV, LW, tf, tg, th, cN, ti int32
	var tj, LX, LY, LZ, jT, fr, L0, L3, L5, L7, du, Ma, fs, tk, Mb, Mc int32
	var dv, tl, tm, Md, Me, Mf, tn, Mg, Mh, to, tp, tq, Mi, Mj, dw, Mk int32
	var tr, Ml, Mm, Mn, ts, tt, tu, tv, tw, tx, ty, tz, Mo, Mp, cO, Mq int32
	var tA, Mr, tB, Ms, Mt, eo, tC, tD, ep, tE, tF, jU, tG, Mu, Mv, Mw int32
	var tH, tI, Mx, My, dx, Mz, eq, er, tJ, tK, tL, tM, tN, tO, Q, hR int32
	var tP, tQ, tR, j, tS, tT, tU, l, hS, jV, tV, MA, MB, c, tW, MC int32
	var MD, tX, tY, bB, tZ, t0, ME, MF, MG, t1, t2, MH, MI, MJ, jW, ft int32
	var MK, ML, MM, MN, a7, MO, MP, jX, t3, fu, MQ, MR, MS, t4, MT, MU int32
	var t5, t6, t7, t8, bC, t9, ua, MV, MW, MX, ub, uc, MY, MZ, M0, jY int32
	var fv, M1, M2, M3, M4, bD, M5, fw, M6, M7, M8, ud, M9, Na, ue, uf int32
	var ug, bE, uh, ui, Nb, Nc, Nd, uj, uk, Ne, Nf, Ng, jZ, fx, Nh, Ni int32
	var Nj, Nk, bF, Nl, fy, Nm, Nn, No, ul, Np, Nq, um, un, uo, up, cP int32
	var uq, ur, Nr, Ns, Nt, j0, fz, Nu, Nv, Nw, Nx, bG, Ny, fA, Nz, NA int32
	var NB, us, NC, ND, ut, uu, uv, cQ, uw, ux, NE, NF, NG, j1, fB, NH int32
	var NI, NJ, NK, bH, NL, fC, NM, NN, NO, uy, NP, NQ, uz, uA, uB, uC int32
	var cR, uD, uE, NR, NS, NT, j2, fD, NU, NV, NW, NX, bI, NY, fE, NZ int32
	var N0, N1, uF, N2, N3, uG, uH, uI, a8, uJ, uK, uL, N4, N5, N6, uM int32
	var uN, N7, N8, N9, uO, uP, Oa, Ob, Oc, j3, fF, Od, Oe, Of, Og, bJ int32
	var Oh, fG, Oi, Oj, Ok, uQ, Ol, Om, uR, uS, uT, uU, a9, uV, uW, uX int32
	var On, Oo, Op, uY, uZ, Oq, Or, Os, u0, u1, Ot, Ou, Ov, j4, fH, Ow int32
	var Ox, Oy, Oz, bK, OA, fI, OB, OC, OD, u2, OE, OF, u3, u4, u5, bL int32
	var u6, u7, u8, OG, OH, OI, u9, va, OJ, OK, OL, j5, fJ, OM, ON, OO int32
	var OP, bM, OQ, fK, OR, OS, OT, vb, OU, OV, vc, vd, ve, vf, cS, vg int32
	var vh, vi, OW, OX, OY, j6, fL, OZ, O0, O1, O2, bN, O3, fM, O4, O5 int32
	var O6, vj, O7, O8, vk, vl, vm, bO, vn, vo, vp, O9, Pa, Pb, j7, vq int32
	var Pc, Pd, Pe, fN, Pf, Pg, Ph, Pi, cT, Pj, fO, dy, vr, vs, Pk, Pl int32
	var Pm, vt, Pn, Po, vu, vv, vw, cU, vx, vy, vz, Pp, Pq, Pr, fP, Ps int32
	var Pt, Pu, Pv, cV, Pw, fQ, dz, vA, vB, Px, Py, Pz, vC, PA, PB, vD int32
	var vE, vF, cW, vG, vH, vI, PC, PD, PE, j8, fR, PF, PG, PH, PI, bP int32
	var PJ, fS, PK, PL, PM, vJ, PN, PO, vK, vL, vM, vN, cX, vO, vP, vQ int32
	var PP, PQ, PR, j9, fT, PS, PT, PU, PV, bQ, PW, fU, PX, PY, PZ, vR int32
	var P0, P1, vS, hT, vT, vU, cY, vV, vW, vX, P2, P3, P4, ka, fV, P5 int32
	var P6, P7, P8, bR, P9, fW, Qa, Qb, Qc, vY, Qd, Qe, vZ, v0, v1, v2 int32
	var Qf, Qg, dA, v3, Qh, v4, v5, Qi, Qj, Qk, v6, v7, v8, v9, wa, wb int32
	var wc, wd, Ql, Qm, cZ, Qn, we, Qo, wf, Qp, Qq, es, wg, wh, et, wi int32
	var wj, wk, wl, Qr, Qs, Qt, wm, wn, kb, Qu, Qv, Qw, Qx, kc, Qy, Qz int32
	var QA, QB, wo, wp, wq, QC, QD, eu, wr, QE, ev, ws, wt, R, wu, wv int32
	var ww, F, wx, wy, wz, wA, G, kd, wB, QF, QG, k, wC, QH, QI, wD int32
	var wE, ba, J, wF, wG, QJ, QK, QL, wH, wI, QM, QN, QO, wJ, wK, QP int32
	var QQ, QR, wL, wM, QS, QT, QU, wN, wO, QV, QW, QX, ke, wP, QY, QZ int32
	var Q0, fX, Q1, Q2, Q3, Q4, af, Q5, hU, Q6, Q7, wQ, Q8, Q9, wR, Ra int32
	var Rb, Rc, wS, Rd, Re, fY, wT, Rf, Rg, Rh, wU, wV, hV, bS, wW, wX int32
	var Ri, Rj, Rk, kf, fZ, Rl, Rm, Rn, Ro, bT, Rp, f0, Rq, Rr, Rs, wY int32
	var Rt, Ru, wZ, w0, kg, w1, w2, hW, c0, w3, w4, Rv, Rw, Rx, kh, f1 int32
	var Ry, Rz, RA, RB, dB, RC, f2, w5, RD, RE, dC, w6, w7, RF, RG, RH int32
	var w8, RI, RJ, w9, xa, ki, xb, xc, f3, bU, xd, xe, RK, RL, RM, kj int32
	var f4, RN, RO, RP, RQ, dD, RR, f5, xf, RS, RT, dE, xg, xh, RU, RV int32
	var RW, xi, RX, RY, xj, xk, kk, xl, xm, f6, bV, xn, xo, RZ, R0, R1 int32
	var kl, f7, R2, R3, R4, R5, dF, R6, f8, xp, R7, R8, dG, xq, xr, R9 int32
	var Sa, Sb, xs, Sc, Sd, xt, xu, km, xv, xw, hX, c1, xx, xy, Se, Sf int32
	var Sg, kn, f9, Sh, Si, Sj, Sk, dH, Sl, ga, xz, Sm, Sn, dI, xA, xB int32
	var So, Sp, Sq, xC, Sr, Ss, xD, xE, ko, xF, xG, gb, bW, xH, xI, St int32
	var Su, Sv, kp, gc, Sw, Sx, Sy, Sz, dJ, SA, gd, xJ, SB, SC, dK, xK int32
	var xL, SD, SE, SF, xM, SG, SH, xN, xO, kq, xP, xQ, ge, bX, xR, xS int32
	var SI, SJ, SK, kr, gf, SL, SM, SN, SO, dL, SP, gg, xT, SQ, SR, dM int32
	var xU, xV, SS, ST, SU, xW, SV, SW, xX, xY, ks, xZ, x0, gh, aN, x1 int32
	var x2, SX, SY, SZ, x3, x4, S0, S1, S2, kt, gi, S3, S4, S5, S6, bY int32
	var S7, gj, S8, S9, Ta, x5, Tb, Tc, x6, x7, ku, x8, x9, gk, aO, ya int32
	var yb, Td, Te, Tf, yc, yd, Tg, Th, Ti, kv, gl, Tj, Tk, Tl, Tm, bZ int32
	var Tn, gm, To, Tp, Tq, ye, Tr, Ts, yf, yg, kw, yh, yi, hY, b0, yj int32
	var yk, Tt, Tu, Tv, kx, gn, Tw, Tx, Ty, Tz, b1, TA, gp, TB, TC, TD int32
	var yl, TE, TF, ym, yn, ky, yo, yp, TG, TH, dN, TI, yq, yr, TJ, TK int32
	var TL, ys, yt, yu, yv, yw, yx, yy, yz, TM, TN, ew, hZ, yA, S, yB int32
	var yC, yD, yE, D, yF, yG, E, kz, yH, TO, TP, e, yI, TQ, TR, kA int32
	var yJ, yK, kB, b2, yL, yM, TS, TT, TU, yN, yO, TV, TW, TX, kC, gq int32
	var TY, TZ, T1, T2, b3, T3, gr, T4, T5, T6, yP, T7, T8, yQ, h0, yR int32
	var yS, h1, b4, yT, yU, T9, Ua, Ub, kD, gs, Uc, Ud, Ue, Uf, b5, Ug int32
	var gt, Uh, Ui, Uj, yV, Uk, Ul, yW, yX, yY, yZ, kE, c2, y0, y1, Um int32
	var Un, Uo, kF, gu, Up, Uq, Ur, Us, b6, Ut, gv, Uu, Uv, Uw, y2, Ux int32
	var Uy, y3, h2, y4, y5, gw, aP, y6, y7, Uz, UA, UB, y8, y9, UC, UD int32
	var UE, kG, gx, UF, UG, UH, UI, bb, UJ, UK, kH, za, gy, UL, UM, UN int32
	var zb, UO, UP, zc, zd, ze, zf, kI, b7, zg, zh, UQ, UR, US, zi, zj int32
	var UT, UU, UV, kJ, gz, UW, UX, UY, UZ, b8, U0, gA, U1, U2, U3, zk int32
	var U4, U5, zl, h3, zm, zn, ex, ay, zo, zp, U6, U7, U8, zq, zr, U9 int32
	var Va, Vb, zs, Vc, Vd, Ve, gB, zt, Vf, Vg, Vh, Vi, b9, Vj, gC, Vk int32
	var Vl, Vm, zu, Vn, Vo, zv, zw, zx, zy, kK, aQ, zz, zA, Vp, Vq, Vr int32
	var zB, zC, Vs, Vt, Vu, zD, zE, Vv, Vw, Vx, zF, zG, Vy, Vz, VA, kL int32
	var gD, VB, VC, VD, VE, bc, VF, VG, kM, zH, gE, VH, VI, VJ, zI, VK int32
	var VL, zJ, h4, zK, zL, ey, az, zM, VM, VN, VO, zN, VP, VQ, VR, zO int32
	var VS, VT, VU, gF, zP, VV, VW, VX, VY, bd, VZ, V0, kN, zQ, gG, V1 int32
	var V2, V3, zR, V4, V5, zS, zT, zU, zV, kO, ca, zW, zX, V6, V7, V8 int32
	var zY, zZ, V9, Wa, Wb, kP, gH, Wc, Wd, We, Wf, cb, Wg, gI, Wh, Wi int32
	var Wj, z0, Wk, Wl, z1, h5, z2, z3, ez, aA, z4, Wm, Wn, Wo, z5, Wp int32
	var Wq, Wr, z6, Ws, Wt, Wu, gJ, z7, Wv, Ww, Wx, Wy, be, Wz, WA, kQ int32
	var z8, gK, WB, WC, WD, z9, WE, WF, Aa, Ab, Ac, Ad, kR, aH, Ae, Af int32
	var WG, WH, WI, Ag, Ah, WJ, WK, WL, Ai, Aj, WM, WN, WO, Ak, Al, WP int32
	var WQ, WR, Am, An, WS, WT, WU, kS, gL, WV, WW, WX, WY, bf, WZ, W0 int32
	var kT, Ao, gM, W1, W2, W3, Ap, W4, W5, Aq, h6, Ar, As, h7, cc, At int32
	var W6, W7, W8, gN, Au, W9, Xa, Xb, Xc, cd, Xd, gO, Xe, Xf, Xg, Av int32
	var Xh, Xi, Aw, Ax, Ay, Az, Xj, Xk, dO, Xl, AA, AB, Xm, Xn, Xo, AC int32
	var AD, AE, AF, AG, AH, AI, AJ, kU, Xp, Xq, Xr, Xs, kV, Xt, Xu, Xv int32
	var Xw, Xx, Xy, bg, h8, Xz, XA, ce, XB, XC, c3, XD, XE, dP, XF, XG int32
	var eA, XH, kW, XI, dQ, AK, eB, AL, AM, AN, AO, AP, AQ, AR, AS, AT int32
	var AU, AV, AW, gP, AX, AY, AZ, A0, A1, A2, A3, XJ, XK, XL, A4, A5 int32
	var XM, XN, eC, XO, XP, gQ, eD, A6, A7, A8, A9, Ba, Bb, XQ, XR, XS int32
	var Bc, Bd, aR, Be, kX, Bf, XT, XU, XV, Bg, Bh, XW, XX, XY, kY, gR int32
	var XZ, X0, X1, X2, c4, X3, gS, Bi, Bj, X4, X5, X6, Bk, Bl, Bm, Bn int32
	var Bo, Bp, cf, Bq, Br, X7, X8, X9, Bs, Bt, Ya, Yb, Yc, kZ, gT, Yd int32
	var Ye, Yf, Yg, c5, Yh, gU, Bu, Bv, Yi, Yj, Yk, Bw, Bx, eE, By, Bz int32
	var Yl, Ym, Yn, BA, BB, k0, BC, eF, k1, gV, k2, BD, aS, BE, BF, k3 int32
	var k4, k5, k6, k7, k8, k9, la, aB, aC, BG, eG, eH, BH, eI, eJ, eK int32
	var lb, K, L, N, aT, BI, BJ, BK, BL, BM, lc, BN, ld, h9, ia, BO int32
	var BP, BQ, le, lf, lg, BR, BS, gW, gX, gY, lh, BT, li, BU, BV, BW int32
	var BX, T, U, V, W, X, ag, ah, ai, aj, ak, al, BY, BZ, B0, B1 int32
	var B2, lj, lk, ll, lm, am, an, ao, ap, aq, n, o, p, q, r, s int32
	var gZ, aU, aV, aW, aX, aY, aZ, ln, B3, bh, bi, bj, bk, bl, bm, lo int32
	var g0, B4, ib, B5, B6, B7, B8, lp, lq, ic, g1, lr, ls, lt, lu, B9 int32
	var id, lv, Ca, lw, Cb, Cc, Cd, Ce, Cf, lx, ly, lz, lA, lB, lC, Cg int32
	var Y, Z, aa, ab, ac, ad, ae, Ch, ie, ig, ih, lD, Ci, Cj, ii, ij int32
	var ik, Ck, lE, lF, lG, lH, Cl, Cm, Cn, Co, Cp, Cq, Cr, Cs, lI, lJ int32
	var lK, g2, il, im, in, lL, lM, lN, lO, lP, g3, g4, lQ, lR, lS, lT int32
	var g5, aI, aJ, aK, Ct, io, ip, iq, ir, is, Cu, bn, bo, bp, bq, br int32
	var bs, bt, Cv, u, t, v, w, x, y, z, A, B, Cw, Cx, lU, lV int32
	var lW, lX, lY, lZ, l1, l2, it, iu, iv, iw, ix, iy, iz, iA, Cy, Cz int32
	var g6, g7, g8, g9, ha, hb, hc, dR, dS, dT, dU, dV, dW, dX, CA, CB int32
	var hd, he, hf, hg, hh, hi, dY, dZ, d0, d1, d2, d3, CC, CD, hj, hk int32
	var hl, hm, hn, ho, hp, hq, hr, hs, CE, CF, ht, hu, d4, hv, CG, CH int32
	var aD, aE, aF, CI, CJ, hw, hx, iB, iC, CK, CL, CM, Yo, Yp, Yq, l3 int32
	var l4, CN, CO, g, h, Yr, CP, Ys, Yt, l5, CQ, iD, Yu, CR, CS, Yv int32
	var Yw, Yx, Yy, Yz, YA, CT, l6 int32
	var YB, YC, YD int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = C3, Gp, GT, Hk, HG, H5, Ix, IR, Je, Jx, JW, Ks, KG, K2, La, LC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = LP, Ma, Mk, MO, M5, Nl, Ny, NL, NY, Oh, OA, OQ, O3, Pj, Pw, PJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = PW, P9, Qh, Q5, Rp, RC, RR, R6, Sl, SA, SP, S7, Tn, TA, TI, T3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ug, Ut, UJ, U0, Vj, VF, VZ, Wg, Wz, WZ, Xd, Xl, X3, Yh
	CU = m.G0
	b = CU - 288
	m.G0 = b
	CV = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(CV)+uint32(_consts[4])))
	if l7 == 0 {
		goto eY
	}
	if l7 != l0 {
		goto eZ
	}
	l6 = 0
bh:
	m.G0 = b + 288
	return l6
eY:
	l8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l8 {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l8 + 1
e0:
	l9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[4]))) = l0
	hy = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[5]))) = hy
	iE = 0
	if hy != 0 {
		goto e1
	}
	g = iE
	h = 1
a:
	Yr = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(Yr)+uint32(_consts[4])))
	if CP == 0 {
		goto e2
	}
	Ys = m.G1
	Yt = *(*int32)(unsafe.Add(a, uint32(Ys)+uint32(_consts[5])))
	if g^1|base.B2i32(Yt == 0) != 0 {
		iD = CP
		goto e3
	}
	l5 = m.G1
	Fn2451(m, l5+50491, h, l5+3214)
	a = m.M
	CQ = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[4])))
	if CQ == 0 {
		goto r
	}
	iD = CQ
e3:
	Yu = m.G1
	*(*int32)(unsafe.Add(a, uint32(Yu)+uint32(_consts[4]))) = 0
	CR = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < CR {
		goto r
	}
	CS = CR + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = CS
	if CS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
r:
	Yz = m.G1
	YA = *(*int32)(unsafe.Add(a, uint32(Yz)+uint32(_consts[4])))
	if YA != 0 {
		goto e4
	}
	CT = -1
e5:
	l6 = CT
	goto bh
eZ:
	CW = m.G1
	CX = m.G6
	CY = *(*int32)(unsafe.Add(a, uint32(CX)))
	m.Env.PyErr_SetString(m, CY, CW+122826)
	a = m.M
	l6 = -1
	goto bh
e1:
	ma = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < ma {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(hy))) = ma + 1
e6:
	mb = m.G1
	mc = m.Env.PyImport_AddModuleRef(m, mb+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[6]))) = mc
	if mc == 0 {
		g = iE
		h = 1
		goto a
	}
	md = m.G1
	me = m.Env.PyImport_AddModuleRef(m, md+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[7]))) = me
	if me == 0 {
		g = iE
		h = 1
		goto a
	}
	mf = 0
	iF = m.G1
	CZ = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[4])))
	C0 = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[6])))
	C1 = m.Env.PyObject_SetAttrString(m, CZ, iF+95811, C0)
	a = m.M
	if !(mf <= C1) {
		g = mf
		h = 1
		goto a
	}
	C2 = m.G7
	iG = *(*int32)(unsafe.Add(a, uint32(C2)))
	if iG&-65536 == 51314688 {
		goto e7
	}
	mg = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(iG) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(iG)>>(uint(mg)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	iH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iH + 50496
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = iH + 54375
	mh = b + 80
	C3 = m.Env.PyOS_snprintf(m, mh, int32(200), iH+72655, b+mg)
	a = m.M
	mi = 1
	iI = 0
	C4 = m.Env.PyErr_WarnEx(m, iI, mh, mi)
	a = m.M
	if C4 < iI {
		g = iI
		h = mi
		goto a
	}
e7:
	mj = 0
	C5 = m.G1
	mk = m.Env.PyTuple_New(m, mj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[8]))) = mk
	if mk == 0 {
		g = mj
		h = 1
		goto a
	}
	ml = 0
	mm = m.G1
	mn = m.Env.PyBytes_FromStringAndSize(m, mm+125320, ml)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[9]))) = mn
	if mn == 0 {
		g = ml
		h = 1
		goto a
	}
	mo = 0
	mp = m.G1
	mq = m.Env.PyUnicode_FromStringAndSize(m, mp+125320, mo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[10]))) = mq
	if mq == 0 {
		g = mo
		h = 1
		goto a
	}
	iJ = 0
	ar = m.Env.PyBytes_FromStringAndSize(m, iJ, int32(7024))
	a = m.M
	if ar == iJ {
		g = iJ
		h = 1
		goto a
	}
	eL = ar + 16
	mr = 0
	ms = mr
	iK = mr
e8:
	C6 = m.G1
	C7 = int32(*(*uint8)(unsafe.Add(a, uint32(C6+251520+iK))))
	d5 = ms
	hz = C7 | 65280
	c6 = iK + 1
e9:
	if hz&1 == 0 {
		goto fa
	}
	C8 = m.G1
	C9 = int32(*(*uint8)(unsafe.Add(a, uint32(C8+251520+c6))))
	*(*uint8)(unsafe.Add(a, uint32(eL+d5))) = uint8(C9)
	mt = 1
	hB = d5 + mt
	hC = c6 + mt
fb:
	if 7024 <= uint32(hB) {
		goto fc
	}
	if hz&512 == 0 {
		ms = hB
		iK = hC
		goto e8
	}
	d5 = hB
	hz = int32(uint32(hz) >> 1)
	c6 = hC
	goto e9
fc:
	if hC != 4304 {
		goto fd
	}
	iP = 0
	iQ = iP
	hD = iP
	iR = iP
fe:
	Dd = m.G1
	De = int32(*(*uint16)(unsafe.Add(a, uint32(Dd+250224+hD))))
	mx = De & 511
	my = 0
	hE = m.Env.PyUnicode_DecodeUTF8(m, eL+iQ, mx, my)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hE
	if hE == my {
		hF = hE
		goto bi
	}
	if uint32(iR) < 60 {
		hF = hE
		goto bi
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	Df = *(*int32)(unsafe.Add(a, uint32(b)+80))
	hF = Df
bi:
	if hF != 0 {
		goto ff
	}
	mz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mz {
		goto bj
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mA
	if mA != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bj:
	g = 0
	h = 1
	goto a
fa:
	mu = c6 + 2
	Da = m.G1
	mv = Da + 251520 + c6
	mw = int32(*(*int8)(unsafe.Add(a, uint32(mv))))
	iL = mw & 255
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(mv+1))))
	if mw <= -1 {
		goto fg
	}
	iM = mu
	hA = eM
	iN = iL
bk:
	iO = hA + 3
	if iO == 0 {
		goto fh
	}
	base.MemoryCopy(m, eL+d5, eL+(d5-(iN+hA))+-3, iO)
fh:
	hB = iO + d5
	hC = iM
	goto fb
fg:
	if !(base.I32_extend8_s(eM) < 0) {
		iM = mu
		hA = eM & 31
		iN = eM<<2&384 + iL
		goto bk
	}
	Db = m.G1
	Dc = int32(*(*uint8)(unsafe.Add(a, uint32(Db+251520+c6+2))))
	iM = c6 + 3
	hA = Dc
	iN = eM<<7&16256 + iL
	goto bk
fd:
	Yo = m.G1
	Yp = m.G6
	Yq = *(*int32)(unsafe.Add(a, uint32(Yp)))
	m.Env.PyErr_SetString(m, Yq, Yo+71636)
	a = m.M
	l3 = 0
	l4 = 1
	CN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < CN {
		g = l3
		h = l4
		goto a
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = CO
	if CO != 0 {
		g = l3
		h = l4
		goto a
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	g = l3
	h = l4
	goto a
fi:
	iS = mB
	hG = -220
fj:
	mD = m.G1
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(mD+251296+hG+220))))
	mF = m.Env.PyBytes_FromStringAndSize(m, eL+iS, mE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mD+970804+hG+1640))) = mF
	if mF != 0 {
		goto fk
	}
	iT = 0
	iU = 1
	mG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mG {
		g = iT
		h = iU
		goto a
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mH
	if mH != 0 {
		g = iT
		h = iU
		goto a
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	g = iT
	h = iU
	goto a
ff:
	Dg = m.G1
	*(*int32)(unsafe.Add(a, uint32(Dg+970804+hD+348))) = hF
	mB = iQ + mx
	mC = iR + 1
	if mC != 268 {
		iQ = mB
		hD = hD + 4
		iR = mC
		goto fe
	}
	goto fi
fl:
	mJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mJ {
		goto bl
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mK
	if mK != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bl:
	iV = 348
fm:
	mL = 1
	Dh = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(Dh+970804+iV)))
	Dj = m.Env.PyObject_Hash(m, Di)
	a = m.M
	if Dj == -1 {
		goto fn
	}
	mM = iV + 4
	if mM == 1640 {
		goto fo
	}
	iV = mM
	goto fm
fk:
	mI = hG + 4
	if mI != 0 {
		iS = iS + mE
		hG = mI
		goto fj
	}
	goto fl
fo:
	bu = 0
	Dk = m.G1
	mN = m.Env.PyLong_FromLong(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Dk)+uint32(_consts[11]))) = mN
	if mN == bu {
		g = bu
		h = mL
		goto a
	}
	d6 = 1
	Dl = m.G1
	mO = m.Env.PyLong_FromLong(m, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[12]))) = mO
	if mO == 0 {
		g = bu
		h = d6
		goto a
	}
	Dm = m.G1
	mP = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[13]))) = mP
	if mP == 0 {
		g = bu
		h = d6
		goto a
	}
	Dn = m.G1
	mQ = m.Env.PyLong_FromLong(m, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[14]))) = mQ
	if mQ == 0 {
		g = bu
		h = d6
		goto a
	}
	Do = m.G1
	mR = m.Env.PyLong_FromLong(m, int32(8192))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[15]))) = mR
	if mR == 0 {
		g = bu
		h = d6
		goto a
	}
	mS = m.G1
	mT = m.Env.PyLong_FromString(m, mS+255825, b+80, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[16]))) = mT
	if mT == 0 {
		g = bu
		h = d6
		goto a
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	mU = 1
	Dq = m.G1
	mV = m.Env.PyLong_FromString(m, Dp+mU, b+80, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Dq)+uint32(_consts[17]))) = mV
	if mV == 0 {
		g = bu
		h = mU
		goto a
	}
	Dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dr != 0 {
		goto j
	}
	Ds = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = Ds
	mW = 1
	eN = m.Env.PyTuple_Pack(m, mW, b)
	a = m.M
	if eN == 0 {
		goto fp
	}
	mX = m.G1
	mY = Fn2430(m, 0, mX+804776, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[18]))) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < mZ {
		m1 = mY
		goto fq
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = m0
	if m0 != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
fr:
	Dt = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[18])))
	m1 = Du
fq:
	if m1 != 0 {
		goto bm
	}
fp:
	Dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dv == 0 {
		goto bm
	}
	g = 1
	h = mW
	goto a
fn:
	g = 0
	h = mL
	goto a
j:
	CM = 1
	g = CM
	h = CM
	goto a
bm:
	Dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dw != 0 {
		goto j
	}
	iW = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[18])))
	m2 = Fn2430(m, Dx, iW+804856, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[19]))) = m2
	if m2 != 0 {
		goto fs
	}
	Dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dy != 0 {
		goto j
	}
fs:
	Dz = m.G1
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)+uint32(_consts[20])))
	if DA == 0 {
		goto ft
	}
	iX = m.G1
	DB = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[4])))
	DC = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[21])))
	DD = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[22])))
	DE = m.Env.PyObject_SetAttr(m, DB, DC, DD)
	a = m.M
	if DE < 0 {
		goto j
	}
ft:
	iY = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if iY == 0 {
		goto j
	}
	DF = m.G1
	DG = m.Env.PyDict_GetItemString(m, iY, DF+50496)
	a = m.M
	if DG != 0 {
		goto fu
	}
	m3 = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[4])))
	DI = m.Env.PyDict_SetItemString(m, iY, m3+50496, DH)
	a = m.M
	if DI < 0 {
		goto j
	}
fu:
	DJ = Fn2431(m)
	a = m.M
	if DJ < 0 {
		goto j
	}
	DK = Fn2432(m)
	a = m.M
	if DK < 0 {
		goto j
	}
	DL = Fn2433(m)
	a = m.M
	if DL < 0 {
		goto j
	}
	DM = Fn2434(m)
	a = m.M
	if DM < 0 {
		goto j
	}
	DN = Fn2435(m)
	a = m.M
	if DN < 0 {
		goto j
	}
	as = 1
	DO = Fn2436(m)
	a = m.M
	if !(0 <= DO) {
		g = as
		h = 1
		goto a
	}
	iZ = 0
	DP = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[23])))
	d7 = Fn2437(m, DQ, iZ, iZ)
	a = m.M
	if d7 == 0 {
		g = as
		h = 6
		goto a
	}
	m4 = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[5])))
	DS = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[23])))
	DT = m.Env.PyDict_SetItem(m, DR, DS, d7)
	a = m.M
	if 0 <= DT {
		goto fv
	}
	aI = 6
	aJ = d7
	aK = iZ
k:
	Ct = 0
	io = aI
	ip = aJ
	iq = aK
	ir = Ct
	is = Ct
K:
	Cu = 0
	bn = io
	bo = ip
	bp = Cu
	bq = iq
	br = Cu
	bs = ir
	bt = is
q:
	Cv = 0
	u = bn
	t = bo
	v = bp
	w = bq
	x = br
	y = Cv
	z = bs
	A = Cv
	B = bt
c:
	Cw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Cw {
		goto bn
	}
	Cx = Cw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Cx
	if Cx != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bn:
	lU = u
	lV = v
	lW = x
	lX = y
	lY = z
	lZ = A
	l1 = B
	l2 = w
fw:
	if lX == 0 {
		g6 = lU
		g7 = lV
		g8 = lW
		g9 = lY
		ha = lZ
		hb = l1
		hc = l2
		goto L
	}
	it = lU
	iu = lV
	iv = lW
	iw = lX
	ix = lY
	iy = lZ
	iz = l1
	iA = l2
fx:
	Cy = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < Cy {
		g6 = it
		g7 = iu
		g8 = iv
		g9 = ix
		ha = iy
		hb = iz
		hc = iA
		goto L
	}
	Cz = Cy + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = Cz
	if Cz != 0 {
		g6 = it
		g7 = iu
		g8 = iv
		g9 = ix
		ha = iy
		hb = iz
		hc = iA
		goto L
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
	g6 = it
	g7 = iu
	g8 = iv
	g9 = ix
	ha = iy
	hb = iz
	hc = iA
L:
	if ha == 0 {
		hd = g6
		he = g7
		hf = g8
		hg = g9
		hh = hb
		hi = hc
		goto M
	}
	dR = g6
	dS = g7
	dT = g8
	dU = g9
	dV = ha
	dW = hb
	dX = hc
A:
	CA = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < CA {
		hd = dR
		he = dS
		hf = dT
		hg = dU
		hh = dW
		hi = dX
		goto M
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = CB
	if CB != 0 {
		hd = dR
		he = dS
		hf = dT
		hg = dU
		hh = dW
		hi = dX
		goto M
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
	hd = dR
	he = dS
	hf = dT
	hg = dU
	hh = dW
	hi = dX
M:
	if hf == 0 {
		hj = hd
		hk = he
		hl = hg
		hm = hh
		hn = hi
		goto N
	}
	dY = hd
	dZ = he
	d0 = hf
	d1 = hg
	d2 = hh
	d3 = hi
B:
	CC = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < CC {
		hj = dY
		hk = dZ
		hl = d1
		hm = d2
		hn = d3
		goto N
	}
	CD = CC + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = CD
	if CD != 0 {
		hj = dY
		hk = dZ
		hl = d1
		hm = d2
		hn = d3
		goto N
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
	hj = dY
	hk = dZ
	hl = d1
	hm = d2
	hn = d3
N:
	if hk == 0 {
		ht = hj
		hu = hl
		d4 = hm
		hv = hn
		goto O
	}
	ho = hj
	hp = hk
	hq = hl
	hr = hm
	hs = hn
bo:
	CE = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < CE {
		ht = ho
		hu = hq
		d4 = hr
		hv = hs
		goto O
	}
	CF = CE + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = CF
	if CF != 0 {
		ht = ho
		hu = hq
		d4 = hr
		hv = hs
		goto O
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
	ht = ho
	hu = hq
	d4 = hr
	hv = hs
O:
	if d4 == 0 {
		goto P
	}
	CG = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < CG {
		goto P
	}
	CH = CG + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = CH
	if CH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
P:
	if hu == 0 {
		hw = ht
		hx = hv
		goto Q
	}
	aD = ht
	aE = hu
	aF = hv
o:
	CI = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < CI {
		hw = aD
		hx = aF
		goto Q
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = CJ
	if CJ != 0 {
		hw = aD
		hx = aF
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	hw = aD
	hx = aF
Q:
	if hx == 0 {
		g = as
		h = hw
		goto a
	}
	iB = hw
	iC = hx
fy:
	CK = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < CK {
		g = as
		h = iB
		goto a
	}
	CL = CK + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = CL
	if CL != 0 {
		g = as
		h = iB
		goto a
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
	g = as
	h = iB
	goto a
fv:
	m5 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < m5 {
		goto bp
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = m6
	if m6 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
bp:
	i0 = 0
	DU = m.G1
	DV = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[24])))
	d8 = Fn2437(m, DV, i0, i0)
	a = m.M
	if d8 == 0 {
		g = as
		h = 7
		goto a
	}
	m7 = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[5])))
	DX = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[24])))
	DY = m.Env.PyDict_SetItem(m, DW, DX, d8)
	a = m.M
	if !(0 <= DY) {
		aI = 7
		aJ = d8
		aK = i0
		goto k
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < m8 {
		goto bq
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = m9
	if m9 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
bq:
	i1 = 0
	DZ = m.G1
	D0 = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[25])))
	d9 = Fn2437(m, D0, i1, i1)
	a = m.M
	if d9 == 0 {
		g = as
		h = 8
		goto a
	}
	na = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[5])))
	D2 = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[25])))
	D3 = m.Env.PyDict_SetItem(m, D1, D2, d9)
	a = m.M
	if !(0 <= D3) {
		aI = 8
		aJ = d9
		aK = i1
		goto k
	}
	nb = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < nb {
		goto br
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = nc
	if nc != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
br:
	i2 = 0
	D4 = m.G1
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)+uint32(_consts[26])))
	ea = Fn2437(m, D5, i2, i2)
	a = m.M
	if ea == 0 {
		g = as
		h = 9
		goto a
	}
	nd = m.G1
	D6 = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[5])))
	D7 = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[27])))
	D8 = m.Env.PyDict_SetItem(m, D6, D7, ea)
	a = m.M
	if !(0 <= D8) {
		aI = 9
		aJ = ea
		aK = i2
		goto k
	}
	ne = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < ne {
		goto bs
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = nf
	if nf != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
bs:
	i3 = 0
	D9 = m.G1
	Ea = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[28])))
	eb = Fn2437(m, Ea, i3, i3)
	a = m.M
	if eb == 0 {
		g = as
		h = 10
		goto a
	}
	ng = m.G1
	Eb = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[5])))
	Ec = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[28])))
	Ed = m.Env.PyDict_SetItem(m, Eb, Ec, eb)
	a = m.M
	if !(0 <= Ed) {
		aI = 10
		aJ = eb
		aK = i3
		goto k
	}
	nh = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < nh {
		goto bt
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = ni
	if ni != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
bt:
	hH = 0
	Ee = m.G1
	Ef = *(*int32)(unsafe.Add(a, uint32(Ee)+uint32(_consts[29])))
	ec = Fn2437(m, Ef, hH, hH)
	a = m.M
	if ec == 0 {
		g = as
		h = 11
		goto a
	}
	nj = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[5])))
	Eh = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[29])))
	Ei = m.Env.PyDict_SetItem(m, Eg, Eh, ec)
	a = m.M
	if !(0 <= Ei) {
		aI = 11
		aJ = ec
		aK = hH
		goto k
	}
	nk = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < nk {
		goto bu
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = nl
	if nl != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
bu:
	i4 = m.G1
	YB = *(*int64)(unsafe.Add(a, uint32(i4)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = YB
	Ej = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Ej
	Ek = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[32])))
	at = Fn2437(m, Ek, b+80, 3)
	a = m.M
	if at == 0 {
		g = as
		h = 12
		goto a
	}
	i5 = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[31])))
	nn = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[33])))
	ed = 12
	no = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[30])))
	ee = Fn2438(m, at, no)
	a = m.M
	if ee == 0 {
		aI = ed
		aJ = at
		aK = hH
		goto k
	}
	np = 0
	El = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[5])))
	En = m.Env.PyDict_SetItem(m, Em, no, ee)
	a = m.M
	if En < np {
		lQ = ed
		lR = at
		lS = ee
		lT = np
		goto R
	}
	nq = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < nq {
		goto bv
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = nr
	if nr != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
bv:
	ef = Fn2438(m, at, nn)
	a = m.M
	if ef == 0 {
		g3 = ed
		g4 = at
		goto v
	}
	ns = 0
	Eo = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(Eo)+uint32(_consts[5])))
	Eq = m.Env.PyDict_SetItem(m, Ep, nn, ef)
	a = m.M
	if Eq < ns {
		lQ = ed
		lR = at
		lS = ef
		lT = ns
		goto R
	}
	nt = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < nt {
		goto bw
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = nu
	if nu != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
bw:
	eg = Fn2438(m, at, nm)
	a = m.M
	if eg == 0 {
		g3 = ed
		g4 = at
		goto v
	}
	nv = 0
	Er = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[5])))
	Et = m.Env.PyDict_SetItem(m, Es, nm, eg)
	a = m.M
	if nv <= Et {
		goto fz
	}
	eO = 0
	u = ed
	t = at
	v = eO
	w = eO
	x = eO
	y = eg
	z = nv
	A = eO
	B = eO
	goto c
R:
	g5 = 0
	u = lQ
	t = lR
	v = g5
	w = g5
	x = g5
	y = lS
	z = lT
	A = g5
	B = g5
	goto c
v:
	aI = g3
	aJ = g4
	aK = 0
	goto k
fz:
	nw = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < nw {
		goto bx
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = nx
	if nx != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
bx:
	ny = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ny {
		goto by
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = nz
	if nz != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
by:
	nA = m.G1
	YC = *(*int64)(unsafe.Add(a, uint32(nA)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = YC
	Eu = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[35])))
	a0 = Fn2437(m, Eu, b+80, 2)
	a = m.M
	if a0 == 0 {
		g = as
		h = 14
		goto a
	}
	nB = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[36])))
	hI = 14
	nD = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[34])))
	eh = Fn2438(m, a0, nD)
	a = m.M
	if eh == 0 {
		g3 = hI
		g4 = a0
		goto v
	}
	nE = 0
	Ev = m.G1
	Ew = *(*int32)(unsafe.Add(a, uint32(Ev)+uint32(_consts[5])))
	Ex = m.Env.PyDict_SetItem(m, Ew, nD, eh)
	a = m.M
	if Ex < nE {
		lQ = hI
		lR = a0
		lS = eh
		lT = nE
		goto R
	}
	nF = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < nF {
		goto bz
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = nG
	if nG != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
bz:
	ei = Fn2438(m, a0, nC)
	a = m.M
	if ei == 0 {
		g3 = hI
		g4 = a0
		goto v
	}
	nH = 0
	Ey = m.G1
	Ez = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[5])))
	EA = m.Env.PyDict_SetItem(m, Ez, nC, ei)
	a = m.M
	if !(nH <= EA) {
		eP = 0
		u = hI
		t = a0
		v = eP
		w = eP
		x = eP
		y = ei
		z = nH
		A = eP
		B = eP
		goto c
	}
	nI = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < nI {
		goto bA
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = nJ
	if nJ != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
bA:
	nK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < nK {
		goto bB
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = nL
	if nL != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bB:
	nM = m.G1
	EB = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = EB
	EC = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[37])))
	c7 = Fn2437(m, EC, b+80, 1)
	a = m.M
	if c7 == 0 {
		g = 1
		h = 15
		goto a
	}
	nN = 15
	ED = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[26])))
	ej = Fn2438(m, c7, nO)
	a = m.M
	if ej == 0 {
		g3 = nN
		g4 = c7
		goto v
	}
	nP = 0
	EE = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[5])))
	EG = m.Env.PyDict_SetItem(m, EF, nO, ej)
	a = m.M
	if !(nP <= EG) {
		eQ = 0
		u = nN
		t = c7
		v = eQ
		w = eQ
		x = eQ
		y = ej
		z = nP
		A = eQ
		B = eQ
		goto c
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < nQ {
		goto bC
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = nR
	if nR != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
bC:
	nS = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < nS {
		goto bD
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = nT
	if nT != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
bD:
	i6 = m.G1
	EH = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[5])))
	EI = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[38])))
	EJ = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[39])))
	EK = m.Env.PyDict_SetItem(m, EH, EI, EJ)
	a = m.M
	if !(0 <= EK) {
		g = 1
		h = 28
		goto a
	}
	EL = m.G1
	EM = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[25])))
	cg = Fn2439(m, EM)
	a = m.M
	if cg == 0 {
		goto bE
	}
	EN = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[40])))
	EO = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	nV = *(*int32)(unsafe.Add(a, uint32(EO)+72))
	if nV == 0 {
		goto fA
	}
	EP = m.T0[nV].(func(*base.Module, int32, int32) int32)(m, cg, nU)
	a = m.M
	c8 = EP
fB:
	if c8 != 0 {
		goto fC
	}
	il = 32
	im = cg
	in = 0
S:
	lL = il
	lM = 0
	lN = im
	lO = in
bF:
	lP = 0
	dR = lL
	dS = lP
	dT = lP
	dU = lM
	dV = lN
	dW = lP
	dX = lO
	goto A
bE:
	g = 1
	h = 32
	goto a
fA:
	EQ = m.Env.PyObject_GetAttr(m, cg, nU)
	a = m.M
	c8 = EQ
	goto fB
fC:
	nW = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < nW {
		goto bG
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = nX
	if nX != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bG:
	ER = m.G1
	ES = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[38])))
	eR = Fn2439(m, ES)
	a = m.M
	if eR != 0 {
		goto fD
	}
	gW = 32
	gX = 0
	gY = c8
C:
	lh = 0
	dY = gW
	dZ = gX
	d0 = gY
	d1 = lh
	d2 = lh
	d3 = lh
	goto B
bH:
	g = 1
	h = 42
	goto a
T:
	g2 = 0
	it = lI
	iu = g2
	iv = g2
	iw = lJ
	ix = g2
	iy = lK
	iz = g2
	iA = g2
	goto fx
bI:
	lI = Cr
	lJ = Cs
	lK = 0
	goto T
bJ:
	g = 1
	h = 47
	goto a
bK:
	Cq = 0
	dR = Cl
	dS = Cq
	dT = Cm
	dU = Cn
	dV = Co
	dW = Cq
	dX = Cp
	goto A
U:
	Cl = lE
	Cm = lF
	Cn = 0
	Co = lG
	Cp = lH
	goto bK
bL:
	g = 1
	h = 48
	goto a
D:
	Ck = 0
	io = ii
	ip = ij
	iq = Ck
	ir = ik
	is = Ck
	goto K
bM:
	lI = 60
	lJ = Ci
	lK = Cj
	goto T
E:
	lD = 0
	u = ie
	t = i
	v = lD
	w = lD
	x = d
	y = ig
	z = ih
	A = f
	B = lD
	goto c
f:
	Ch = 0
	u = Y
	t = Z
	v = Ch
	w = aa
	x = ab
	y = Ch
	z = ac
	A = ad
	B = ae
	goto c
V:
	Cg = 0
	Y = lB
	Z = i
	aa = Cg
	ab = d
	ac = Cg
	ad = f
	ae = lC
	goto f
W:
	lA = 0
	u = lx
	t = i
	v = ly
	w = lA
	x = d
	y = lA
	z = lA
	A = f
	B = lz
	goto c
bN:
	Cf = 0
	u = Cb
	t = i
	v = Cc
	w = Cf
	x = d
	y = Cf
	z = Cd
	A = f
	B = Ce
	goto c
X:
	Cb = 63
	Cc = bv
	Cd = cn
	Ce = lw
	goto bN
bO:
	Y = 73
	Z = i
	aa = cr
	ab = d
	ac = Ca
	ad = f
	ae = cq
	goto f
Y:
	Cb = 84
	Cc = bw
	Cd = ct
	Ce = lv
	goto bN
F:
	Y = 96
	Z = i
	aa = a3
	ab = d
	ac = id
	ad = f
	ae = cv
	goto f
Z:
	B9 = 0
	u = lr
	t = i
	v = ls
	w = B9
	x = d
	y = lt
	z = lu
	A = f
	B = B9
	goto c
w:
	lr = 108
	ls = aL
	lt = g1
	lu = cx
	goto Z
G:
	ie = 122
	ig = a4
	ih = ic
	goto E
aa:
	Y = 143
	Z = i
	aa = bx
	ab = d
	ac = lq
	ad = f
	ae = cA
	goto f
bP:
	lp = 0
	u = B6
	t = i
	v = B7
	w = lp
	x = d
	y = lp
	z = B8
	A = f
	B = lp
	goto c
bQ:
	lr = 153
	ls = cD
	lt = cC
	lu = B5
	goto Z
H:
	Y = 161
	Z = i
	aa = a6
	ab = d
	ac = ib
	ad = f
	ae = cF
	goto f
x:
	B4 = 0
	u = 171
	t = i
	v = ax
	w = B4
	x = d
	y = by
	z = g0
	A = f
	B = B4
	goto c
p:
	lo = 0
	u = bh
	t = bi
	v = bj
	w = lo
	x = bk
	y = lo
	z = bl
	A = bm
	B = lo
	goto c
bR:
	bh = 181
	bi = i
	bj = B3
	bk = d
	bl = cJ
	bm = f
	goto p
l:
	ln = 0
	u = aU
	t = aV
	v = ln
	w = ln
	x = aW
	y = aX
	z = aY
	A = aZ
	B = ln
	goto c
y:
	aU = 188
	aV = i
	aW = d
	aX = aM
	aY = gZ
	aZ = f
	goto l
b:
	Y = n
	Z = o
	aa = p
	ab = q
	ac = r
	ad = s
	ae = 0
	goto f
g:
	n = am
	o = an
	p = ao
	q = ap
	r = 0
	s = aq
	goto b
ab:
	am = lj
	an = lk
	ao = 0
	ap = ll
	aq = lm
	goto g
bS:
	n = BY
	o = BZ
	p = 0
	q = B0
	r = B1
	s = B2
	goto b
h:
	bn = ag
	bo = ah
	bp = 0
	bq = ai
	br = aj
	bs = ak
	bt = al
	goto q
e:
	ag = T
	ah = U
	ai = V
	aj = W
	ak = X
	al = 0
	goto h
bT:
	bh = 218
	bi = I
	bj = s1
	bk = H
	bl = C
	bm = cK
	goto p
bU:
	bn = 222
	bo = I
	bp = BX
	bq = cM
	br = H
	bs = C
	bt = 0
	goto q
bV:
	BW = 0
	bn = BU
	bo = I
	bp = BV
	bq = BW
	br = H
	bs = C
	bt = BW
	goto q
bW:
	li = 0
	u = 226
	t = I
	v = BT
	w = li
	x = H
	y = cN
	z = C
	A = li
	B = li
	goto c
bX:
	g = 1
	h = 231
	goto a
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eR
	ek = Fn2440(m, c8, b+84, -2147483647)
	a = m.M
	nY = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < nY {
		goto bY
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = nZ
	if nZ != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
bY:
	n0 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < n0 {
		goto bZ
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = n1
	if n1 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
bZ:
	if ek == 0 {
		goto bE
	}
	n2 = 0
	n3 = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[5])))
	EU = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[41])))
	EV = m.Env.PyDict_SetItem(m, ET, EU, ek)
	a = m.M
	if !(n2 <= EV) {
		aI = 32
		aJ = ek
		aK = n2
		goto k
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < n4 {
		goto b0
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = n5
	if n5 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
b0:
	i7 = m.G1
	EW = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[5])))
	EX = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[42])))
	EY = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[43])))
	EZ = m.Env.PyDict_SetItem(m, EW, EX, EY)
	a = m.M
	if !(0 <= EZ) {
		g = 1
		h = 41
		goto a
	}
	E0 = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(E0)+uint32(_consts[25])))
	ch = Fn2439(m, E1)
	a = m.M
	if ch == 0 {
		goto bH
	}
	E2 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(E2)+uint32(_consts[40])))
	E3 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	n7 = *(*int32)(unsafe.Add(a, uint32(E3)+72))
	if n7 == 0 {
		goto fE
	}
	E4 = m.T0[n7].(func(*base.Module, int32, int32) int32)(m, ch, n6)
	a = m.M
	c9 = E4
fF:
	if c9 != 0 {
		goto fG
	}
	il = 42
	im = ch
	in = 0
	goto S
fE:
	E5 = m.Env.PyObject_GetAttr(m, ch, n6)
	a = m.M
	c9 = E5
	goto fF
fG:
	n8 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < n8 {
		goto b1
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = n9
	if n9 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
b1:
	E6 = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[42])))
	eS = Fn2439(m, E7)
	a = m.M
	if eS == 0 {
		Cr = 42
		Cs = c9
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eS
	el = Fn2440(m, c9, b+84, -2147483647)
	a = m.M
	oa = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < oa {
		goto b2
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = ob
	if ob != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
b2:
	oc = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < oc {
		goto b3
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = od
	if od != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
b3:
	if el == 0 {
		goto bH
	}
	oe = 0
	of = m.G1
	E8 = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[5])))
	E9 = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[44])))
	Fa = m.Env.PyDict_SetItem(m, E8, E9, el)
	a = m.M
	if !(oe <= Fa) {
		aI = 42
		aJ = el
		aK = oe
		goto k
	}
	og = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < og {
		goto b4
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = oh
	if oh != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
b4:
	i8 = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[5])))
	Fc = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[45])))
	Fd = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[14])))
	Fe = m.Env.PyDict_SetItem(m, Fb, Fc, Fd)
	a = m.M
	if !(0 <= Fe) {
		g = 1
		h = 45
		goto a
	}
	i9 = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[5])))
	Fg = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[46])))
	Fh = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[15])))
	Fi = m.Env.PyDict_SetItem(m, Ff, Fg, Fh)
	a = m.M
	if !(0 <= Fi) {
		g = 1
		h = 46
		goto a
	}
	Fj = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[25])))
	ci = Fn2439(m, Fk)
	a = m.M
	if ci == 0 {
		goto bJ
	}
	Fl = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[40])))
	Fm = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(Fm)+72))
	if oj == 0 {
		goto fH
	}
	Fn = m.T0[oj].(func(*base.Module, int32, int32) int32)(m, ci, oi)
	a = m.M
	a1 = Fn
fI:
	if a1 != 0 {
		goto fJ
	}
	il = 47
	im = ci
	in = 0
	goto S
fH:
	Fo = m.Env.PyObject_GetAttr(m, ci, oi)
	a = m.M
	a1 = Fo
	goto fI
fJ:
	ok = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ok {
		goto b5
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ol
	if ol != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
b5:
	om = 47
	on = 0
	Fp = m.G1
	Fq = *(*int32)(unsafe.Add(a, uint32(Fp)+uint32(_consts[38])))
	au = Fn2439(m, Fq)
	a = m.M
	if au != 0 {
		goto fK
	}
	or = 0
fL:
	os = 0
	dY = om
	dZ = or
	d0 = a1
	d1 = on
	d2 = os
	d3 = os
	goto B
fM:
	jc = *(*int32)(unsafe.Add(a, uint32(av)+4))
	FG = m.G27
	if jc != FG {
		goto fN
	}
	ot = *(*int32)(unsafe.Add(a, uint32(av)))
	if ot <= 1073741823 {
		goto fO
	}
	a2 = av
ac:
	jf = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = FT
	FU = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = FU
	FV = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = FV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	ow = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	ox = 5
	FW = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	FX = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	oy = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	oz = 25
	oA = 31
	oB = 2
	oC = 7
	eT = Fn2441(m, b+48, ox, FW+FX+ox, oy<<(uint(oz)%32)>>(uint(oA)%32)+int32(uint32(oy)>>(uint(oB)%32))&oC|(ow<<(uint(oz)%32)>>(uint(oA)%32)+int32(uint32(ow)>>(uint(oB)%32))&oC))
	a = m.M
	if eT != 0 {
		goto fP
	}
	dY = om
	dZ = aG
	d0 = a1
	d1 = on
	d2 = a2
	d3 = 0
	goto B
fK:
	ja = *(*int32)(unsafe.Add(a, uint32(au)+4))
	Fr = m.G27
	if ja != Fr {
		goto fQ
	}
	oo = *(*int32)(unsafe.Add(a, uint32(au)))
	if oo <= 1073741823 {
		goto fR
	}
	aG = au
ad:
	FE = m.G1
	FF = *(*int32)(unsafe.Add(a, uint32(FE)+uint32(_consts[42])))
	av = Fn2439(m, FF)
	a = m.M
	if av != 0 {
		goto fM
	}
	or = aG
	goto fL
b6:
	if 1073741823 < jb {
		aG = hK
		goto ad
	}
	oq = jb + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = oq
	if oq != 0 {
		aG = hK
		goto ad
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	aG = hK
	goto ad
fQ:
	Fs = m.G26
	if ja != Fs {
		goto fS
	}
	Ft = m.G26
	Fu = *(*int32)(unsafe.Add(a, uint32(Ft)+44))
	Fv = m.T0[Fu].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	hJ = Fv
b7:
	if hJ != 0 {
		goto fT
	}
	lE = 47
	lF = a1
	lG = au
	lH = 0
	goto U
fR:
	op = oo + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = op
	jb = op
	hK = au
	goto b6
fS:
	Fw = m.G10
	if ja == Fw {
		Fx = m.G10
		Fy = *(*int32)(unsafe.Add(a, uint32(Fx)+44))
		Fz = m.T0[Fy].(func(*base.Module, int32) int32)(m, au)
		a = m.M
		hJ = Fz
		goto b7
	}
	FA = m.G1
	FB = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[10])))
	FC = m.Env.PyObject_Format(m, au, FB)
	a = m.M
	hJ = FC
	goto b7
fT:
	FD = *(*int32)(unsafe.Add(a, uint32(au)))
	jb = FD
	hK = hJ
	goto b6
b8:
	if 1073741823 < je {
		a2 = hM
		goto ac
	}
	ov = je + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ov
	if ov != 0 {
		a2 = hM
		goto ac
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	a2 = hM
	goto ac
fN:
	FH = m.G26
	if jc != FH {
		goto fU
	}
	FI = m.G26
	FJ = *(*int32)(unsafe.Add(a, uint32(FI)+44))
	FK = m.T0[FJ].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	hL = FK
b9:
	if hL != 0 {
		goto fV
	}
	jd = 0
	dR = 47
	dS = aG
	dT = a1
	dU = jd
	dV = av
	dW = jd
	dX = jd
	goto A
fO:
	ou = ot + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = ou
	hM = av
	je = ou
	goto b8
fU:
	FL = m.G10
	if jc == FL {
		FM = m.G10
		FN = *(*int32)(unsafe.Add(a, uint32(FM)+44))
		FO = m.T0[FN].(func(*base.Module, int32) int32)(m, av)
		a = m.M
		hL = FO
		goto b9
	}
	FP = m.G1
	FQ = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[10])))
	FR = m.Env.PyObject_Format(m, av, FQ)
	a = m.M
	hL = FR
	goto b9
fV:
	FS = *(*int32)(unsafe.Add(a, uint32(av)))
	hM = hL
	je = FS
	goto b8
fP:
	oD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < oD {
		goto ca
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = oE
	if oE != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ca:
	oF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < oF {
		goto cb
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = oG
	if oG != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eT
	em = Fn2440(m, a1, b+84, -2147483647)
	a = m.M
	oH = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < oH {
		goto cc
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = oI
	if oI != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
cc:
	oJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < oJ {
		goto cd
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = oK
	if oK != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cd:
	if em == 0 {
		goto bJ
	}
	oL = 0
	oM = m.G1
	FY = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[5])))
	FZ = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[50])))
	F0 = m.Env.PyDict_SetItem(m, FY, FZ, em)
	a = m.M
	if !(oL <= F0) {
		aI = 47
		aJ = em
		aK = oL
		goto k
	}
	oN = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < oN {
		goto ce
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = oO
	if oO != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
ce:
	F1 = m.G1
	F2 = *(*int32)(unsafe.Add(a, uint32(F1)+uint32(_consts[24])))
	cj = Fn2439(m, F2)
	a = m.M
	if cj == 0 {
		goto bL
	}
	F3 = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[51])))
	F4 = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	oQ = *(*int32)(unsafe.Add(a, uint32(F4)+72))
	if oQ == 0 {
		goto fW
	}
	F5 = m.T0[oQ].(func(*base.Module, int32, int32) int32)(m, cj, oP)
	a = m.M
	da = F5
fX:
	if da != 0 {
		goto fY
	}
	il = 48
	im = cj
	in = 0
	goto S
fW:
	F6 = m.Env.PyObject_GetAttr(m, cj, oP)
	a = m.M
	da = F6
	goto fX
fY:
	oR = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < oR {
		goto cf
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = oS
	if oS != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
cf:
	F7 = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(F7)+uint32(_consts[21])))
	eU = Fn2439(m, F8)
	a = m.M
	if eU == 0 {
		Cr = 48
		Cs = da
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eU
	en = Fn2440(m, da, b+84, -2147483647)
	a = m.M
	oT = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < oT {
		goto cg
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = oU
	if oU != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
cg:
	oV = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < oV {
		goto ch
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = oW
	if oW != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
ch:
	if en == 0 {
		goto bL
	}
	oX = 0
	oY = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[5])))
	Ga = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[52])))
	Gb = m.Env.PyDict_SetItem(m, F9, Ga, en)
	a = m.M
	if !(oX <= Gb) {
		aI = 48
		aJ = en
		aK = oX
		goto k
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < oZ {
		goto ci
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = o0
	if o0 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
ci:
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		g = 1
		h = 51
		goto a
	}
	o1 = 0
	hN = 51
	o2 = m.G1
	Gc = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[53])))
	Gd = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[54])))
	Ge = m.Env.PyDict_SetItem(m, aw, Gc, Gd)
	a = m.M
	if Ge < o1 {
		ii = hN
		ij = aw
		ik = o1
		goto D
	}
	o3 = 0
	o4 = m.G1
	Gf = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[55])))
	Gg = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[54])))
	Gh = m.Env.PyDict_SetItem(m, aw, Gf, Gg)
	a = m.M
	if Gh < o3 {
		ii = hN
		ij = aw
		ik = o3
		goto D
	}
	o5 = 0
	o6 = m.G1
	Gi = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[56])))
	Gj = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[57])))
	Gk = m.Env.PyDict_SetItem(m, aw, Gi, Gj)
	a = m.M
	if Gk < o5 {
		ii = hN
		ij = aw
		ik = o5
		goto D
	}
	o7 = 0
	eV = m.G1
	Gl = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[58])))
	Gm = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[59])))
	Gn = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[5])))
	Go = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[60])))
	ck = Fn2442(m, eV+803872, o7, Gl, Gm, Gn, Go)
	a = m.M
	if ck == 0 {
		o8 = 0
		io = hN
		ip = aw
		iq = o8
		ir = o7
		is = o8
		goto K
	}
	Gp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ck)+76)) = aw
	eW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eW {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eW + 1
	if eW == 1073741823 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eW
	if eW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ae:
	jg = 0
	o9 = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[5])))
	Gr = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[58])))
	Gs = m.Env.PyDict_SetItem(m, Gq, Gr, ck)
	a = m.M
	if !(jg <= Gs) {
		lI = 51
		lJ = ck
		lK = jg
		goto T
	}
	pa = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < pa {
		goto cj
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = pb
	if pb != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
cj:
	Gt = m.G1
	Gu = *(*int32)(unsafe.Add(a, uint32(Gt)+uint32(_consts[23])))
	cl = Fn2439(m, Gu)
	a = m.M
	if cl == 0 {
		g = 1
		h = 60
		goto a
	}
	Gv = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[61])))
	Gw = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	pd = *(*int32)(unsafe.Add(a, uint32(Gw)+72))
	if pd == 0 {
		goto fZ
	}
	Gx = m.T0[pd].(func(*base.Module, int32, int32) int32)(m, cl, pc)
	a = m.M
	db = Gx
f0:
	if db == 0 {
		Ci = cl
		Cj = jg
		goto bM
	}
	pe = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < pe {
		goto ck
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = pf
	if pf != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = db
	jh = 0
	pg = 60
	O = m.Env.PyTuple_FromArray(m, b+80, int32(1))
	a = m.M
	if O == jh {
		ii = pg
		ij = db
		ik = jh
		goto D
	}
	ph = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < ph {
		goto cl
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = pi
	if pi != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
cl:
	pj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < pj {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = pj + 1
f1:
	f = Fn2443(m, O)
	a = m.M
	if f != 0 {
		goto f2
	}
	eX = 0
	u = pg
	t = O
	v = eX
	w = eX
	x = eX
	y = O
	z = jh
	A = eX
	B = eX
	goto c
fZ:
	Gy = m.Env.PyObject_GetAttr(m, cl, pc)
	a = m.M
	db = Gy
	goto f0
f2:
	pk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < pk {
		goto cm
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = pl
	if pl != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cm:
	i = Fn2444(m, f)
	a = m.M
	if i == 0 {
		Ci = O
		Cj = f
		goto bM
	}
	hO = 60
	ji = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[62])))
	Gz = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[59])))
	GA = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[63])))
	d = Fn2445(m, i, f, pm, pm, Gz, GA)
	a = m.M
	if d == 0 {
		eY = 0
		u = hO
		t = i
		v = eY
		w = eY
		x = eY
		y = O
		z = eY
		A = f
		B = eY
		goto c
	}
	if f == O {
		goto f3
	}
	pn = 0
	GB = m.G1
	GC = m.Env.PyDict_SetItemString(m, d, GB+96764, O)
	a = m.M
	if GC < pn {
		ie = hO
		ig = O
		ih = pn
		goto E
	}
f3:
	po = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < po {
		goto cn
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = pp
	if pp != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cn:
	jj = 0
	GD = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[23])))
	cm = Fn2439(m, GE)
	a = m.M
	if cm == 0 {
		lB = 63
		lC = jj
		goto V
	}
	GF = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(GF)+uint32(_consts[64])))
	GG = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	pr = *(*int32)(unsafe.Add(a, uint32(GG)+72))
	if pr == 0 {
		goto f4
	}
	GH = m.T0[pr].(func(*base.Module, int32, int32) int32)(m, cm, pq)
	a = m.M
	cn = GH
f5:
	if cn != 0 {
		goto f6
	}
	lx = 63
	ly = cm
	lz = jj
	goto W
f4:
	GI = m.Env.PyObject_GetAttr(m, cm, pq)
	a = m.M
	cn = GI
	goto f5
f6:
	ps = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ps {
		goto co
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = pt
	if pt != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
co:
	bv = m.Env.PyDict_New(m)
	a = m.M
	if bv == 0 {
		Y = 63
		Z = i
		aa = 0
		ab = d
		ac = cn
		ad = f
		ae = jj
		goto f
	}
	pu = 0
	pv = m.G1
	GJ = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[65])))
	GK = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[66])))
	GL = m.Env.PyDict_SetItem(m, bv, GJ, GK)
	a = m.M
	if GL < pu {
		lw = pu
		goto X
	}
	pw = 0
	px = m.G1
	GM = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[56])))
	GN = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[67])))
	GO = m.Env.PyDict_SetItem(m, bv, GM, GN)
	a = m.M
	if GO < pw {
		lw = pw
		goto X
	}
	jk = 0
	eZ = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[68])))
	GQ = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[59])))
	GR = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[5])))
	GS = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[69])))
	co = Fn2442(m, eZ+803888, jk, GP, GQ, GR, GS)
	a = m.M
	if co == jk {
		lw = jk
		goto X
	}
	GT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, co)
	a = m.M
	GU = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(GU)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(co)+64)) = jl
	py = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < py {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(jl))) = py + 1
f7:
	*(*int32)(unsafe.Add(a, uint32(co)+76)) = bv
	e0 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < e0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = e0 + 1
	if e0 == 1073741823 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = e0
	if e0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = co
	dc = Fn2440(m, cn, b+84, -2147483647)
	a = m.M
	pz = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < pz {
		goto cp
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = pA
	if pA != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
cp:
	pB = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < pB {
		goto cq
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = pC
	if pC != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
cq:
	if dc == 0 {
		am = 63
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	GV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	GW = m.G16
	GX = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[71])))
	if GV != GW {
		goto f8
	}
	GY = m.Env.PyDict_SetItem(m, d, pD, dc)
	a = m.M
	pE = GY
f9:
	pF = 0
	if pF <= pE {
		goto ga
	}
	jm = 0
	u = 63
	t = i
	v = jm
	w = jm
	x = d
	y = dc
	z = pF
	A = f
	B = jm
	goto c
f8:
	GZ = m.Env.PyObject_SetItem(m, d, pD, dc)
	a = m.M
	pE = GZ
	goto f9
ga:
	pG = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < pG {
		goto cr
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = pH
	if pH != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
cr:
	jn = 0
	G4 = m.G1
	G5 = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[23])))
	cp = Fn2439(m, G5)
	a = m.M
	if cp == 0 {
		n = 73
		o = i
		p = 0
		q = d
		r = jn
		s = f
		goto b
	}
	G9 = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(G9)+uint32(_consts[64])))
	Ha = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	pJ = *(*int32)(unsafe.Add(a, uint32(Ha)+72))
	if pJ == 0 {
		goto gb
	}
	Hb = m.T0[pJ].(func(*base.Module, int32, int32) int32)(m, cp, pI)
	a = m.M
	cq = Hb
gc:
	if cq != 0 {
		goto gd
	}
	n = 73
	o = i
	p = cp
	q = d
	r = jn
	s = f
	goto b
gb:
	Hc = m.Env.PyObject_GetAttr(m, cp, pI)
	a = m.M
	cq = Hc
	goto gc
gd:
	pK = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < pK {
		goto cs
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = pL
	if pL != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
cs:
	cr = m.Env.PyDict_New(m)
	a = m.M
	if cr == 0 {
		Y = 73
		Z = i
		aa = 0
		ab = d
		ac = jn
		ad = f
		ae = cq
		goto f
	}
	pM = 0
	pN = m.G1
	Hd = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[56])))
	He = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[72])))
	Hf = m.Env.PyDict_SetItem(m, cr, Hd, He)
	a = m.M
	if Hf < pM {
		Ca = pM
		goto bO
	}
	jo = 0
	e1 = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[73])))
	Hh = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[59])))
	Hi = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[5])))
	Hj = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[74])))
	dd = Fn2442(m, e1+803904, jo, Hg, Hh, Hi, Hj)
	a = m.M
	if dd == jo {
		Ca = jo
		goto bO
	}
	Hk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dd)+76)) = cr
	e2 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < e2 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = e2 + 1
	if e2 == 1073741823 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = e2
	if e2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dd
	de = Fn2440(m, cq, b+84, -2147483647)
	a = m.M
	pO = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < pO {
		goto ct
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = pP
	if pP != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
ct:
	pQ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < pQ {
		goto cu
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = pR
	if pR != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cu:
	if de == 0 {
		am = 73
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	Hl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Hm = m.G16
	Hn = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(Hn)+uint32(_consts[75])))
	if Hl != Hm {
		goto ge
	}
	Ho = m.Env.PyDict_SetItem(m, d, pS, de)
	a = m.M
	pT = Ho
gf:
	pU = 0
	if pU <= pT {
		goto gg
	}
	jp = 0
	u = 73
	t = i
	v = jp
	w = jp
	x = d
	y = de
	z = pU
	A = f
	B = jp
	goto c
ge:
	Hp = m.Env.PyObject_SetItem(m, d, pS, de)
	a = m.M
	pT = Hp
	goto gf
gg:
	pV = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < pV {
		goto cv
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = pW
	if pW != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
cv:
	jq = 0
	Hq = m.G1
	Hr = *(*int32)(unsafe.Add(a, uint32(Hq)+uint32(_consts[23])))
	cs = Fn2439(m, Hr)
	a = m.M
	if cs == 0 {
		lB = 84
		lC = jq
		goto V
	}
	Hs = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[64])))
	Ht = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	pY = *(*int32)(unsafe.Add(a, uint32(Ht)+72))
	if pY == 0 {
		goto gh
	}
	Hu = m.T0[pY].(func(*base.Module, int32, int32) int32)(m, cs, pX)
	a = m.M
	ct = Hu
gi:
	if ct != 0 {
		goto gj
	}
	lx = 84
	ly = cs
	lz = jq
	goto W
gh:
	Hv = m.Env.PyObject_GetAttr(m, cs, pX)
	a = m.M
	ct = Hv
	goto gi
gj:
	pZ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < pZ {
		goto cw
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = p0
	if p0 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
cw:
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		Y = 84
		Z = i
		aa = 0
		ab = d
		ac = ct
		ad = f
		ae = jq
		goto f
	}
	p1 = 0
	p2 = m.G1
	Hw = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[76])))
	Hx = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[77])))
	Hy = m.Env.PyDict_SetItem(m, bw, Hw, Hx)
	a = m.M
	if Hy < p1 {
		lv = p1
		goto Y
	}
	p3 = 0
	p4 = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[56])))
	HA = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[67])))
	HB = m.Env.PyDict_SetItem(m, bw, Hz, HA)
	a = m.M
	if HB < p3 {
		lv = p3
		goto Y
	}
	jr = 0
	e3 = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[78])))
	HD = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[59])))
	HE = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[5])))
	HF = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[79])))
	df = Fn2442(m, e3+803920, jr, HC, HD, HE, HF)
	a = m.M
	if df == jr {
		lv = jr
		goto Y
	}
	HG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(df)+76)) = bw
	e4 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < e4 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = e4 + 1
	if e4 == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = e4
	if e4 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = df
	dg = Fn2440(m, ct, b+84, -2147483647)
	a = m.M
	p5 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < p5 {
		goto cx
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = p6
	if p6 != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
cx:
	p7 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < p7 {
		goto cy
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = p8
	if p8 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
cy:
	if dg == 0 {
		am = 84
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	HH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	HI = m.G16
	HJ = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(HJ)+uint32(_consts[80])))
	if HH != HI {
		goto gk
	}
	HK = m.Env.PyDict_SetItem(m, d, p9, dg)
	a = m.M
	qa = HK
gl:
	qb = 0
	if qb <= qa {
		goto gm
	}
	js = 0
	u = 84
	t = i
	v = js
	w = js
	x = d
	y = dg
	z = qb
	A = f
	B = js
	goto c
gk:
	HL = m.Env.PyObject_SetItem(m, d, p9, dg)
	a = m.M
	qa = HL
	goto gl
gm:
	qc = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < qc {
		goto cz
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = qd
	if qd != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
cz:
	jt = 0
	HM = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[23])))
	cu = Fn2439(m, HN)
	a = m.M
	if cu == 0 {
		n = 96
		o = i
		p = 0
		q = d
		r = jt
		s = f
		goto b
	}
	HO = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(HO)+uint32(_consts[64])))
	HP = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	qf = *(*int32)(unsafe.Add(a, uint32(HP)+72))
	if qf == 0 {
		goto gn
	}
	HQ = m.T0[qf].(func(*base.Module, int32, int32) int32)(m, cu, qe)
	a = m.M
	cv = HQ
gp:
	if cv != 0 {
		goto gq
	}
	n = 96
	o = i
	p = cu
	q = d
	r = jt
	s = f
	goto b
gn:
	HR = m.Env.PyObject_GetAttr(m, cu, qe)
	a = m.M
	cv = HR
	goto gp
gq:
	qg = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < qg {
		goto cA
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = qh
	if qh != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
cA:
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		Y = 96
		Z = i
		aa = 0
		ab = d
		ac = jt
		ad = f
		ae = cv
		goto f
	}
	qi = 0
	qj = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[53])))
	HT = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[54])))
	HU = m.Env.PyDict_SetItem(m, a3, HS, HT)
	a = m.M
	if HU < qi {
		id = qi
		goto F
	}
	qk = 0
	ql = m.G1
	HV = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[55])))
	HW = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[81])))
	HX = m.Env.PyDict_SetItem(m, a3, HV, HW)
	a = m.M
	if HX < qk {
		id = qk
		goto F
	}
	qm = 0
	qn = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[56])))
	HZ = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[67])))
	H0 = m.Env.PyDict_SetItem(m, a3, HY, HZ)
	a = m.M
	if H0 < qm {
		id = qm
		goto F
	}
	ju = 0
	e5 = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[82])))
	H2 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[59])))
	H3 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[5])))
	H4 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[83])))
	dh = Fn2442(m, e5+803936, ju, H1, H2, H3, H4)
	a = m.M
	if dh == ju {
		id = ju
		goto F
	}
	H5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+76)) = a3
	e6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < e6 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = e6 + 1
	if e6 == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = e6
	if e6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dh
	di = Fn2440(m, cv, b+84, -2147483647)
	a = m.M
	qo = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < qo {
		goto cB
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = qp
	if qp != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
cB:
	qq = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < qq {
		goto cC
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = qr
	if qr != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
cC:
	if di == 0 {
		am = 96
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	H6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H7 = m.G16
	H8 = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[84])))
	if H6 != H7 {
		goto gr
	}
	H9 = m.Env.PyDict_SetItem(m, d, qs, di)
	a = m.M
	qt = H9
gs:
	qu = 0
	if qu <= qt {
		goto gt
	}
	jv = 0
	u = 96
	t = i
	v = jv
	w = jv
	x = d
	y = di
	z = qu
	A = f
	B = jv
	goto c
gr:
	Ia = m.Env.PyObject_SetItem(m, d, qs, di)
	a = m.M
	qt = Ia
	goto gs
gt:
	qv = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < qv {
		goto cD
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = qw
	if qw != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
cD:
	jw = 0
	Ib = m.G1
	Ic = *(*int32)(unsafe.Add(a, uint32(Ib)+uint32(_consts[23])))
	cw = Fn2439(m, Ic)
	a = m.M
	if cw == 0 {
		lB = 108
		lC = jw
		goto V
	}
	Id = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(Id)+uint32(_consts[64])))
	Ie = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	qy = *(*int32)(unsafe.Add(a, uint32(Ie)+72))
	if qy == 0 {
		goto gu
	}
	If = m.T0[qy].(func(*base.Module, int32, int32) int32)(m, cw, qx)
	a = m.M
	cx = If
gv:
	if cx != 0 {
		goto gw
	}
	lx = 108
	ly = cw
	lz = jw
	goto W
gu:
	Ig = m.Env.PyObject_GetAttr(m, cw, qx)
	a = m.M
	cx = Ig
	goto gv
gw:
	qz = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < qz {
		goto cE
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = qA
	if qA != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
cE:
	aL = m.Env.PyDict_New(m)
	a = m.M
	if aL == 0 {
		Y = 108
		Z = i
		aa = 0
		ab = d
		ac = cx
		ad = f
		ae = jw
		goto f
	}
	qB = 0
	qC = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[85])))
	Ii = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[54])))
	Ij = m.Env.PyDict_SetItem(m, aL, Ih, Ii)
	a = m.M
	if Ij < qB {
		g1 = qB
		goto w
	}
	qD = 0
	qE = m.G1
	Ik = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[76])))
	Il = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[86])))
	Im = m.Env.PyDict_SetItem(m, aL, Ik, Il)
	a = m.M
	if Im < qD {
		g1 = qD
		goto w
	}
	qF = 0
	qG = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[87])))
	Io = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[66])))
	Ip = m.Env.PyDict_SetItem(m, aL, In, Io)
	a = m.M
	if Ip < qF {
		g1 = qF
		goto w
	}
	qH = 0
	qI = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[56])))
	Ir = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[67])))
	Is = m.Env.PyDict_SetItem(m, aL, Iq, Ir)
	a = m.M
	if Is < qH {
		g1 = qH
		goto w
	}
	jx = 0
	e7 = m.G1
	It = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[88])))
	Iu = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[59])))
	Iv = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[5])))
	Iw = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[89])))
	cy = Fn2442(m, e7+803952, jx, It, Iu, Iv, Iw)
	a = m.M
	if cy == jx {
		g1 = jx
		goto w
	}
	Ix = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	Iy = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(cy)+64)) = jy
	qJ = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < qJ {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(jy))) = qJ + 1
gx:
	*(*int32)(unsafe.Add(a, uint32(cy)+76)) = aL
	e8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e8 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = e8 + 1
	if e8 == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = e8
	if e8 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cy
	dj = Fn2440(m, cx, b+84, -2147483647)
	a = m.M
	qK = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < qK {
		goto cF
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = qL
	if qL != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cF:
	qM = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < qM {
		goto cG
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = qN
	if qN != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
cG:
	if dj == 0 {
		am = 108
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	Iz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	IA = m.G16
	IB = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(IB)+uint32(_consts[91])))
	if Iz != IA {
		goto gy
	}
	IC = m.Env.PyDict_SetItem(m, d, qO, dj)
	a = m.M
	qP = IC
gz:
	qQ = 0
	if qQ <= qP {
		goto gA
	}
	jz = 0
	u = 108
	t = i
	v = jz
	w = jz
	x = d
	y = dj
	z = qQ
	A = f
	B = jz
	goto c
gy:
	ID = m.Env.PyObject_SetItem(m, d, qO, dj)
	a = m.M
	qP = ID
	goto gz
gA:
	qR = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < qR {
		goto cH
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = qS
	if qS != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
cH:
	a4 = m.Env.PyDict_New(m)
	a = m.M
	if a4 == 0 {
		am = 122
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	qT = 0
	qU = m.G1
	IE = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[92])))
	IF = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[72])))
	IG = m.Env.PyDict_SetItem(m, a4, IE, IF)
	a = m.M
	if IG < qT {
		ic = qT
		goto G
	}
	qV = 0
	qW = m.G1
	IH = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[76])))
	II = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[86])))
	IJ = m.Env.PyDict_SetItem(m, a4, IH, II)
	a = m.M
	if IJ < qV {
		ic = qV
		goto G
	}
	qX = 0
	qY = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[56])))
	IL = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[67])))
	IM = m.Env.PyDict_SetItem(m, a4, IK, IL)
	a = m.M
	if IM < qX {
		ic = qX
		goto G
	}
	jA = 0
	e9 = m.G1
	IN = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[93])))
	IO = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[59])))
	IP = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[5])))
	IQ = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[94])))
	a5 = Fn2442(m, e9+803968, jA, IN, IO, IP, IQ)
	a = m.M
	if a5 == jA {
		ic = jA
		goto G
	}
	IR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	IS = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(a5)+64)) = jB
	qZ = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < qZ {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(jB))) = qZ + 1
gB:
	*(*int32)(unsafe.Add(a, uint32(a5)+76)) = a4
	fa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fa {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = fa + 1
	if fa == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = fa
	if fa != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ak:
	IT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	IU = m.G16
	IV = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(IV)+uint32(_consts[95])))
	if IT != IU {
		goto gC
	}
	IW = m.Env.PyDict_SetItem(m, d, q0, a5)
	a = m.M
	q1 = IW
gD:
	if 0 <= q1 {
		goto gE
	}
	n = 122
	o = i
	p = 0
	q = d
	r = a5
	s = f
	goto b
gC:
	IX = m.Env.PyObject_SetItem(m, d, q0, a5)
	a = m.M
	q1 = IX
	goto gD
gE:
	q2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < q2 {
		goto cI
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = q3
	if q3 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cI:
	jC = 0
	IY = m.G1
	IZ = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[23])))
	cz = Fn2439(m, IZ)
	a = m.M
	if cz == 0 {
		n = 143
		o = i
		p = 0
		q = d
		r = jC
		s = f
		goto b
	}
	I0 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[64])))
	I1 = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	q5 = *(*int32)(unsafe.Add(a, uint32(I1)+72))
	if q5 == 0 {
		goto gF
	}
	I2 = m.T0[q5].(func(*base.Module, int32, int32) int32)(m, cz, q4)
	a = m.M
	cA = I2
gG:
	if cA != 0 {
		goto gH
	}
	n = 143
	o = i
	p = cz
	q = d
	r = jC
	s = f
	goto b
gF:
	I3 = m.Env.PyObject_GetAttr(m, cz, q4)
	a = m.M
	cA = I3
	goto gG
gH:
	q6 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < q6 {
		goto cJ
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = q7
	if q7 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cJ:
	bx = m.Env.PyDict_New(m)
	a = m.M
	if bx == 0 {
		Y = 143
		Z = i
		aa = 0
		ab = d
		ac = jC
		ad = f
		ae = cA
		goto f
	}
	q8 = 0
	q9 = m.G1
	I4 = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[85])))
	I5 = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[54])))
	I6 = m.Env.PyDict_SetItem(m, bx, I4, I5)
	a = m.M
	if I6 < q8 {
		lq = q8
		goto aa
	}
	ra = 0
	rb = m.G1
	I7 = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[56])))
	I8 = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[67])))
	I9 = m.Env.PyDict_SetItem(m, bx, I7, I8)
	a = m.M
	if I9 < ra {
		lq = ra
		goto aa
	}
	jD = 0
	fb = m.G1
	Ja = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[96])))
	Jb = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[59])))
	Jc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[5])))
	Jd = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[97])))
	dk = Fn2442(m, fb+803984, jD, Ja, Jb, Jc, Jd)
	a = m.M
	if dk == jD {
		lq = jD
		goto aa
	}
	Je = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+76)) = bx
	fc = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fc {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = fc + 1
	if fc == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = fc
	if fc != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dk
	dl = Fn2440(m, cA, b+84, -2147483647)
	a = m.M
	rc = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < rc {
		goto cK
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = rd
	if rd != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
cK:
	re = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < re {
		goto cL
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = rf
	if rf != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cL:
	if dl == 0 {
		am = 143
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	Jf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Jg = m.G16
	Jh = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[98])))
	if Jf != Jg {
		goto gI
	}
	Ji = m.Env.PyDict_SetItem(m, d, rg, dl)
	a = m.M
	rh = Ji
gJ:
	if 0 <= rh {
		goto gK
	}
	n = 143
	o = i
	p = 0
	q = d
	r = dl
	s = f
	goto b
gI:
	Jj = m.Env.PyObject_SetItem(m, d, rg, dl)
	a = m.M
	rh = Jj
	goto gJ
gK:
	ri = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < ri {
		goto cM
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = rj
	if rj != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
cM:
	jE = 0
	Jk = m.G1
	Jl = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[23])))
	cB = Fn2439(m, Jl)
	a = m.M
	if cB == 0 {
		n = 153
		o = i
		p = 0
		q = d
		r = jE
		s = f
		goto b
	}
	Jm = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[64])))
	Jn = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	rl = *(*int32)(unsafe.Add(a, uint32(Jn)+72))
	if rl == 0 {
		goto gL
	}
	Jo = m.T0[rl].(func(*base.Module, int32, int32) int32)(m, cB, rk)
	a = m.M
	cC = Jo
gM:
	if cC != 0 {
		goto gN
	}
	B6 = 153
	B7 = cB
	B8 = jE
	goto bP
gL:
	Jp = m.Env.PyObject_GetAttr(m, cB, rk)
	a = m.M
	cC = Jp
	goto gM
gN:
	rm = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < rm {
		goto cN
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = rn
	if rn != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cN:
	cD = m.Env.PyDict_New(m)
	a = m.M
	if cD == 0 {
		ie = 153
		ig = cC
		ih = jE
		goto E
	}
	ro = 0
	rp = m.G1
	Jq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[56])))
	Jr = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[57])))
	Js = m.Env.PyDict_SetItem(m, cD, Jq, Jr)
	a = m.M
	if Js < ro {
		B5 = ro
		goto bQ
	}
	jF = 0
	fd = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[99])))
	Ju = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[59])))
	Jv = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[5])))
	Jw = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[100])))
	dm = Fn2442(m, fd+804000, jF, Jt, Ju, Jv, Jw)
	a = m.M
	if dm == jF {
		B5 = jF
		goto bQ
	}
	Jx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm)+76)) = cD
	fe = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fe {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = fe + 1
	if fe == 1073741823 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = fe
	if fe != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dm
	dn = Fn2440(m, cC, b+84, -2147483647)
	a = m.M
	rq = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < rq {
		goto cO
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = rr
	if rr != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
cO:
	rs = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < rs {
		goto cP
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = rt
	if rt != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
cP:
	if dn == 0 {
		am = 153
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	Jy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Jz = m.G16
	JA = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(JA)+uint32(_consts[101])))
	if Jy != Jz {
		goto gO
	}
	JB = m.Env.PyDict_SetItem(m, d, ru, dn)
	a = m.M
	rv = JB
gP:
	if 0 <= rv {
		goto gQ
	}
	n = 153
	o = i
	p = 0
	q = d
	r = dn
	s = f
	goto b
gO:
	JC = m.Env.PyObject_SetItem(m, d, ru, dn)
	a = m.M
	rv = JC
	goto gP
gQ:
	rw = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < rw {
		goto cQ
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = rx
	if rx != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
cQ:
	jG = 0
	JD = m.G1
	JE = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[23])))
	cE = Fn2439(m, JE)
	a = m.M
	if cE == 0 {
		n = 161
		o = i
		p = 0
		q = d
		r = jG
		s = f
		goto b
	}
	JF = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[64])))
	JG = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(JG)+72))
	if rz == 0 {
		goto gR
	}
	JH = m.T0[rz].(func(*base.Module, int32, int32) int32)(m, cE, ry)
	a = m.M
	cF = JH
gS:
	if cF != 0 {
		goto gT
	}
	n = 161
	o = i
	p = cE
	q = d
	r = jG
	s = f
	goto b
gR:
	JI = m.Env.PyObject_GetAttr(m, cE, ry)
	a = m.M
	cF = JI
	goto gS
gT:
	rA = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < rA {
		goto cR
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = rB
	if rB != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cR:
	a6 = m.Env.PyDict_New(m)
	a = m.M
	if a6 == 0 {
		Y = 161
		Z = i
		aa = 0
		ab = d
		ac = jG
		ad = f
		ae = cF
		goto f
	}
	rC = 0
	rD = m.G1
	JJ = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[102])))
	JK = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[103])))
	JL = m.Env.PyDict_SetItem(m, a6, JJ, JK)
	a = m.M
	if JL < rC {
		ib = rC
		goto H
	}
	rE = 0
	rF = m.G1
	JM = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[104])))
	JN = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[105])))
	JO = m.Env.PyDict_SetItem(m, a6, JM, JN)
	a = m.M
	if JO < rE {
		ib = rE
		goto H
	}
	rG = 0
	rH = m.G1
	JP = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[56])))
	JQ = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[67])))
	JR = m.Env.PyDict_SetItem(m, a6, JP, JQ)
	a = m.M
	if JR < rG {
		ib = rG
		goto H
	}
	jH = 0
	ff = m.G1
	JS = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[106])))
	JT = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[59])))
	JU = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[5])))
	JV = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[107])))
	cG = Fn2442(m, ff+804016, jH, JS, JT, JU, JV)
	a = m.M
	if cG == jH {
		ib = jH
		goto H
	}
	JW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cG)
	a = m.M
	JX = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(JX)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(cG)+64)) = jI
	rI = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < rI {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(jI))) = rI + 1
gU:
	*(*int32)(unsafe.Add(a, uint32(cG)+76)) = a6
	fg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fg {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = fg + 1
	if fg == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = fg
	if fg != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cG
	do = Fn2440(m, cF, b+84, -2147483647)
	a = m.M
	rJ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < rJ {
		goto cS
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = rK
	if rK != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cS:
	rL = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < rL {
		goto cT
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = rM
	if rM != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cT:
	if do == 0 {
		am = 161
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	JY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	JZ = m.G16
	J0 = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(J0)+uint32(_consts[108])))
	if JY != JZ {
		goto gV
	}
	J1 = m.Env.PyDict_SetItem(m, d, rN, do)
	a = m.M
	rO = J1
gW:
	if 0 <= rO {
		goto gX
	}
	n = 161
	o = i
	p = 0
	q = d
	r = do
	s = f
	goto b
gV:
	J2 = m.Env.PyObject_SetItem(m, d, rN, do)
	a = m.M
	rO = J2
	goto gW
gX:
	rP = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < rP {
		goto cU
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = rQ
	if rQ != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
cU:
	jJ = 0
	J3 = m.G1
	J4 = *(*int32)(unsafe.Add(a, uint32(J3)+uint32(_consts[23])))
	cH = Fn2439(m, J4)
	a = m.M
	if cH == 0 {
		n = 171
		o = i
		p = 0
		q = d
		r = jJ
		s = f
		goto b
	}
	J5 = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(J5)+uint32(_consts[64])))
	J6 = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	rS = *(*int32)(unsafe.Add(a, uint32(J6)+72))
	if rS == 0 {
		goto gY
	}
	J7 = m.T0[rS].(func(*base.Module, int32, int32) int32)(m, cH, rR)
	a = m.M
	by = J7
gZ:
	if by != 0 {
		goto g0
	}
	B6 = 171
	B7 = cH
	B8 = jJ
	goto bP
gY:
	J8 = m.Env.PyObject_GetAttr(m, cH, rR)
	a = m.M
	by = J8
	goto gZ
g0:
	rT = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < rT {
		goto cV
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = rU
	if rU != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
cV:
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		ie = 171
		ig = by
		ih = jJ
		goto E
	}
	rV = 0
	rW = m.G1
	J9 = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[109])))
	Ka = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[110])))
	Kb = m.Env.PyDict_SetItem(m, ax, J9, Ka)
	a = m.M
	if !(rV <= Kb) {
		lr = 171
		ls = ax
		lt = by
		lu = rV
		goto Z
	}
	rX = 0
	rY = m.G1
	Kc = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[76])))
	Kd = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[86])))
	Ke = m.Env.PyDict_SetItem(m, ax, Kc, Kd)
	a = m.M
	if Ke < rX {
		g0 = rX
		goto x
	}
	rZ = 0
	r0 = m.G1
	Kf = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[87])))
	Kg = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[66])))
	Kh = m.Env.PyDict_SetItem(m, ax, Kf, Kg)
	a = m.M
	if Kh < rZ {
		g0 = rZ
		goto x
	}
	r1 = 0
	r2 = m.G1
	Ki = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[111])))
	Kj = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[57])))
	Kk = m.Env.PyDict_SetItem(m, ax, Ki, Kj)
	a = m.M
	if Kk < r1 {
		g0 = r1
		goto x
	}
	r3 = 0
	r4 = m.G1
	Kl = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[56])))
	Km = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[67])))
	Kn = m.Env.PyDict_SetItem(m, ax, Kl, Km)
	a = m.M
	if Kn < r3 {
		g0 = r3
		goto x
	}
	jK = 0
	fh = m.G1
	Ko = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[112])))
	Kp = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[59])))
	Kq = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[5])))
	Kr = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[113])))
	cI = Fn2442(m, fh+804032, jK, Ko, Kp, Kq, Kr)
	a = m.M
	if cI == jK {
		g0 = jK
		goto x
	}
	Ks = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cI)
	a = m.M
	Kt = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(Kt)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(cI)+64)) = jL
	r5 = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < r5 {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(jL))) = r5 + 1
g1:
	*(*int32)(unsafe.Add(a, uint32(cI)+76)) = ax
	fi = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fi {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fi + 1
	if fi == 1073741823 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fi
	if fi != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cI
	dp = Fn2440(m, by, b+84, -2147483647)
	a = m.M
	r6 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < r6 {
		goto cW
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = r7
	if r7 != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
cW:
	r8 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < r8 {
		goto cX
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = r9
	if r9 != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cX:
	if dp == 0 {
		am = 171
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	Ku = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Kv = m.G16
	Kw = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[115])))
	if Ku != Kv {
		goto g2
	}
	Kx = m.Env.PyDict_SetItem(m, d, sa, dp)
	a = m.M
	sb = Kx
g3:
	if 0 <= sb {
		goto g4
	}
	n = 171
	o = i
	p = 0
	q = d
	r = dp
	s = f
	goto b
g2:
	Ky = m.Env.PyObject_SetItem(m, d, sa, dp)
	a = m.M
	sb = Ky
	goto g3
g4:
	sc = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < sc {
		goto cY
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = sd
	if sd != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
cY:
	cJ = m.Env.PyDict_New(m)
	a = m.M
	if cJ == 0 {
		am = 181
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	se = 0
	sf = m.G1
	Kz = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[56])))
	KA = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[62])))
	KB = m.Env.PyDict_SetItem(m, cJ, Kz, KA)
	a = m.M
	if KB < se {
		B3 = se
		goto bR
	}
	jM = 0
	fj = m.G1
	KC = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[116])))
	KD = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[59])))
	KE = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[5])))
	KF = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[117])))
	bz = Fn2442(m, fj+804048, jM, KC, KD, KE, KF)
	a = m.M
	if bz == jM {
		B3 = jM
		goto bR
	}
	KG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+76)) = cJ
	fk = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < fk {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fk + 1
	if fk == 1073741823 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fk
	if fk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
ap:
	KH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	KI = m.G16
	KJ = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[118])))
	if KH != KI {
		goto g5
	}
	KK = m.Env.PyDict_SetItem(m, d, sg, bz)
	a = m.M
	sh = KK
g6:
	si = 0
	if si <= sh {
		goto g7
	}
	jN = 0
	u = 181
	t = i
	v = jN
	w = jN
	x = d
	y = bz
	z = si
	A = f
	B = jN
	goto c
g5:
	KL = m.Env.PyObject_SetItem(m, d, sg, bz)
	a = m.M
	sh = KL
	goto g6
g7:
	sj = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < sj {
		goto cZ
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = sk
	if sk != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cZ:
	aM = m.Env.PyDict_New(m)
	a = m.M
	if aM == 0 {
		am = 188
		an = i
		ao = 0
		ap = d
		aq = f
		goto g
	}
	sl = 0
	sm = m.G1
	KM = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[119])))
	KN = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[120])))
	KO = m.Env.PyDict_SetItem(m, aM, KM, KN)
	a = m.M
	if KO < sl {
		gZ = sl
		goto y
	}
	sn = 0
	so = m.G1
	KP = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[121])))
	KQ = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[122])))
	KR = m.Env.PyDict_SetItem(m, aM, KP, KQ)
	a = m.M
	if KR < sn {
		gZ = sn
		goto y
	}
	sp = 0
	sq = m.G1
	KS = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[123])))
	KT = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[124])))
	KU = m.Env.PyDict_SetItem(m, aM, KS, KT)
	a = m.M
	if KU < sp {
		gZ = sp
		goto y
	}
	sr = 0
	ss = m.G1
	KV = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[56])))
	KW = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[67])))
	KX = m.Env.PyDict_SetItem(m, aM, KV, KW)
	a = m.M
	if KX < sr {
		gZ = sr
		goto y
	}
	jO = 0
	fl = m.G1
	KY = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[125])))
	KZ = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[59])))
	K0 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[5])))
	K1 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[126])))
	bA = Fn2442(m, fl+804064, jO, KY, KZ, K0, K1)
	a = m.M
	if bA == jO {
		gZ = jO
		goto y
	}
	K2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+76)) = aM
	fm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fm {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = fm + 1
	if fm == 1073741823 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = fm
	if fm != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aq:
	K3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K4 = m.G16
	K5 = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(K5)+uint32(_consts[127])))
	if K3 != K4 {
		goto g8
	}
	K6 = m.Env.PyDict_SetItem(m, d, st, bA)
	a = m.M
	su = K6
g9:
	if 0 <= su {
		goto ha
	}
	n = 188
	o = i
	p = 0
	q = d
	r = bA
	s = f
	goto b
g8:
	K7 = m.Env.PyObject_SetItem(m, d, st, bA)
	a = m.M
	su = K7
	goto g9
ha:
	sv = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < sv {
		goto c0
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = sw
	if sw != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
c0:
	K8 = m.G1
	K9 = *(*int32)(unsafe.Add(a, uint32(K8)+uint32(_consts[62])))
	dq = Fn2446(m, i, K9, f, d)
	a = m.M
	if dq == 0 {
		lj = hO
		lk = i
		ll = d
		lm = f
		goto ab
	}
	La = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dq)
	a = m.M
	sx = m.G1
	Lb = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[5])))
	Lc = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[62])))
	Ld = m.Env.PyDict_SetItem(m, Lb, Lc, dq)
	a = m.M
	if Ld < 0 {
		BY = hO
		BZ = i
		B0 = d
		B1 = dq
		B2 = f
		goto bS
	}
	sy = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < sy {
		goto c1
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = sz
	if sz != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
c1:
	sA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < sA {
		goto c2
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = sB
	if sB != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c2:
	sC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < sC {
		goto c3
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = sD
	if sD != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
c3:
	sE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < sE {
		goto c4
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = sF
	if sF != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c4:
	Le = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Le
	P = m.Env.PyTuple_FromArray(m, b+80, int32(1))
	a = m.M
	if P == 0 {
		g = 1
		h = 199
		goto a
	}
	sG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < sG {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = sG + 1
hb:
	H = Fn2443(m, P)
	a = m.M
	if H != 0 {
		goto hc
	}
	jP = 0
	k3 = 199
	k4 = P
	k5 = jP
	k6 = jP
	k7 = P
	k8 = jP
c5:
	k9 = 0
	u = k3
	t = k4
	v = k9
	w = k5
	x = k9
	y = k9
	z = k6
	A = k7
	B = k8
	goto c
c6:
	lE = 234
	lF = BR
	lG = BS
	lH = 0
	goto U
ar:
	bh = 245
	bi = l
	bj = lg
	bk = j
	bl = c
	bm = bB
	goto p
as:
	bn = 268
	bo = l
	bp = lf
	bq = bC
	br = j
	bs = c
	bt = 0
	goto q
at:
	bh = 271
	bi = l
	bj = le
	bk = j
	bl = c
	bm = bE
	goto p
c7:
	bn = 274
	bo = l
	bp = BQ
	bq = cP
	br = j
	bs = c
	bt = 0
	goto q
c8:
	bh = 277
	bi = l
	bj = BP
	bk = j
	bl = c
	bm = cQ
	goto p
c9:
	bn = 280
	bo = l
	bp = BO
	bq = cR
	br = j
	bs = c
	bt = 0
	goto q
I:
	bh = 284
	bi = l
	bj = ia
	bk = j
	bl = c
	bm = a8
	goto p
J:
	bn = 313
	bo = l
	bp = h9
	bq = a9
	br = j
	bs = c
	bt = 0
	goto q
au:
	bh = 351
	bi = l
	bj = ld
	bk = j
	bl = c
	bm = bL
	goto p
da:
	bn = 372
	bo = l
	bp = BN
	bq = cS
	br = j
	bs = c
	bt = 0
	goto q
av:
	bh = 381
	bi = l
	bj = lc
	bk = j
	bl = c
	bm = bO
	goto p
db:
	aU = 420
	aV = l
	aW = j
	aX = vy
	aY = c
	aZ = cU
	goto l
dc:
	aU = 424
	aV = l
	aW = j
	aX = BM
	aY = c
	aZ = cW
	goto l
dd:
	n = 427
	o = l
	p = cX
	q = j
	r = c
	s = BL
	goto b
de:
	aU = 430
	aV = l
	aW = j
	aX = BK
	aY = c
	aZ = cY
	goto l
df:
	g = 1
	h = 434
	goto a
dg:
	io = BI
	ip = F
	iq = G
	ir = k
	is = BJ
	goto K
m:
	BI = aT
	BJ = 0
	goto dg
d:
	n = K
	o = F
	p = G
	q = L
	r = k
	s = N
	goto b
s:
	lb = 0
	u = eI
	t = F
	v = lb
	w = G
	x = eJ
	y = eK
	z = k
	A = lb
	B = lb
	goto c
dh:
	ag = hW
	ah = F
	ai = G
	aj = BH
	ak = k
	al = c0
	goto h
t:
	T = eG
	U = F
	V = G
	W = eH
	X = k
	goto e
di:
	ag = hX
	ah = F
	ai = G
	aj = BG
	ak = k
	al = c1
	goto h
i:
	n = aB
	o = E
	p = 0
	q = aC
	r = D
	s = e
	goto b
aw:
	n = kB
	o = E
	p = b2
	q = la
	r = D
	s = e
	goto b
hc:
	sH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < sH {
		goto dj
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = sI
	if sI != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
dj:
	I = Fn2444(m, H)
	a = m.M
	if I == 0 {
		lE = 199
		lF = H
		lG = P
		lH = 0
		goto U
	}
	hP = 199
	jQ = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[128])))
	Lf = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[59])))
	Lg = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[129])))
	C = Fn2445(m, I, H, sJ, sJ, Lf, Lg)
	a = m.M
	if C == 0 {
		lj = hP
		lk = I
		ll = H
		lm = P
		goto ab
	}
	if H == P {
		goto hd
	}
	sK = 0
	Lh = m.G1
	Li = m.Env.PyDict_SetItemString(m, C, Lh+96764, P)
	a = m.M
	if Li < sK {
		bh = hP
		bi = I
		bj = sK
		bk = H
		bl = C
		bm = P
		goto p
	}
hd:
	sL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < sL {
		goto dk
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = sM
	if sM != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
dk:
	Lj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Lk = m.G16
	sN = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[11])))
	sP = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[130])))
	if Lj != Lk {
		goto he
	}
	Ll = m.Env.PyDict_SetItem(m, C, sP, sO)
	a = m.M
	sQ = Ll
hf:
	sR = 0
	if sR <= sQ {
		goto hg
	}
	T = 214
	U = I
	V = sR
	W = H
	X = C
	goto e
he:
	Lm = m.Env.PyObject_SetItem(m, C, sP, sO)
	a = m.M
	sQ = Lm
	goto hf
hg:
	Ln = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Lo = m.G16
	sS = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[12])))
	sU = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[131])))
	if Ln != Lo {
		goto hh
	}
	Lp = m.Env.PyDict_SetItem(m, C, sU, sT)
	a = m.M
	sV = Lp
hi:
	sW = 0
	if sW <= sV {
		goto hj
	}
	T = 215
	U = I
	V = sW
	W = H
	X = C
	goto e
hh:
	Lq = m.Env.PyObject_SetItem(m, C, sU, sT)
	a = m.M
	sV = Lq
	goto hi
hj:
	Lr = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Ls = m.G16
	sX = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[13])))
	sZ = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[132])))
	if Lr != Ls {
		goto hk
	}
	Lt = m.Env.PyDict_SetItem(m, C, sZ, sY)
	a = m.M
	s0 = Lt
hl:
	jR = 0
	if jR <= s0 {
		goto hm
	}
	T = 216
	U = I
	V = jR
	W = H
	X = C
	goto e
hk:
	Lu = m.Env.PyObject_SetItem(m, C, sZ, sY)
	a = m.M
	s0 = Lu
	goto hl
hm:
	cK = m.Env.PyDict_New(m)
	a = m.M
	if cK == 0 {
		T = 218
		U = I
		V = jR
		W = H
		X = C
		goto e
	}
	s1 = 0
	s2 = m.G1
	Lv = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[56])))
	Lw = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[128])))
	Lx = m.Env.PyDict_SetItem(m, cK, Lv, Lw)
	a = m.M
	if Lx < s1 {
		goto bT
	}
	fn = m.G1
	Ly = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[133])))
	Lz = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[59])))
	LA = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[5])))
	LB = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[134])))
	cL = Fn2442(m, fn+804080, 2, Ly, Lz, LA, LB)
	a = m.M
	if cL == 0 {
		goto bT
	}
	LC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cL)+76)) = cK
	fo = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < fo {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = fo + 1
	if fo == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = fo
	if fo != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ax:
	dr = Fn2447(m, cL)
	a = m.M
	if dr == 0 {
		hQ = 0
		u = 218
		t = I
		v = hQ
		w = hQ
		x = H
		y = cL
		z = C
		A = hQ
		B = hQ
		goto c
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < s3 {
		goto dl
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = s4
	if s4 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
dl:
	LD = *(*int32)(unsafe.Add(a, uint32(C)+4))
	LE = m.G16
	LF = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(LF)+uint32(_consts[135])))
	if LD != LE {
		goto hn
	}
	LG = m.Env.PyDict_SetItem(m, C, s5, dr)
	a = m.M
	s6 = LG
ho:
	if 0 <= s6 {
		goto hp
	}
	n = 218
	o = I
	p = 0
	q = H
	r = C
	s = dr
	goto b
hn:
	LH = m.Env.PyObject_SetItem(m, C, s5, dr)
	a = m.M
	s6 = LH
	goto ho
hp:
	s7 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < s7 {
		goto dm
	}
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = s8
	if s8 != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
dm:
	cM = m.Env.PyDict_New(m)
	a = m.M
	if cM == 0 {
		T = 222
		U = I
		V = 0
		W = H
		X = C
		goto e
	}
	s9 = 0
	ta = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[56])))
	LJ = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[57])))
	LK = m.Env.PyDict_SetItem(m, cM, LI, LJ)
	a = m.M
	if LK < s9 {
		BX = s9
		goto bU
	}
	jS = 0
	fp = m.G1
	LL = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[136])))
	LM = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[59])))
	LN = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[5])))
	LO = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[137])))
	ds = Fn2442(m, fp+804096, jS, LL, LM, LN, LO)
	a = m.M
	if ds == jS {
		BX = jS
		goto bU
	}
	LP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+76)) = cM
	fq = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fq {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fq + 1
	if fq == 1073741823 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fq
	if fq != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
ay:
	tb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = tb
	LQ = m.G1
	LR = *(*int32)(unsafe.Add(a, uint32(LQ)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ds
	dt = Fn2440(m, LR, b+84, -2147483647)
	a = m.M
	tc = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < tc {
		goto dn
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = td
	if td != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
dn:
	if dt == 0 {
		BU = 222
		BV = tb
		goto bV
	}
	LS = *(*int32)(unsafe.Add(a, uint32(C)+4))
	LT = m.G16
	LU = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(LU)+uint32(_consts[139])))
	if LS != LT {
		goto hq
	}
	LV = m.Env.PyDict_SetItem(m, C, te, dt)
	a = m.M
	tf = LV
hr:
	if 0 <= tf {
		goto hs
	}
	n = 222
	o = I
	p = 0
	q = H
	r = C
	s = dt
	goto b
hq:
	LW = m.Env.PyObject_SetItem(m, C, te, dt)
	a = m.M
	tf = LW
	goto hr
hs:
	tg = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < tg {
		goto do
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = th
	if th != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
do:
	cN = m.Env.PyDict_New(m)
	a = m.M
	if cN == 0 {
		T = 226
		U = I
		V = 0
		W = H
		X = C
		goto e
	}
	ti = 0
	tj = m.G1
	LX = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[56])))
	LY = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[57])))
	LZ = m.Env.PyDict_SetItem(m, cN, LX, LY)
	a = m.M
	if LZ < ti {
		BT = ti
		goto bW
	}
	jT = 0
	fr = m.G1
	L0 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[140])))
	L3 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[59])))
	L5 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[5])))
	L7 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[141])))
	du = Fn2442(m, fr+804112, jT, L0, L3, L5, L7)
	a = m.M
	if du == jT {
		BT = jT
		goto bW
	}
	Ma = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(du)+76)) = cN
	fs = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fs {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = fs + 1
	if fs == 1073741823 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = fs
	if fs != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
az:
	tk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = tk
	Mb = m.G1
	Mc = *(*int32)(unsafe.Add(a, uint32(Mb)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = du
	dv = Fn2440(m, Mc, b+84, -2147483647)
	a = m.M
	tl = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < tl {
		goto dp
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = tm
	if tm != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
dp:
	if dv == 0 {
		BU = 226
		BV = tk
		goto bV
	}
	Md = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Me = m.G16
	Mf = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(Mf)+uint32(_consts[142])))
	if Md != Me {
		goto ht
	}
	Mg = m.Env.PyDict_SetItem(m, C, tn, dv)
	a = m.M
	to = Mg
hu:
	if 0 <= to {
		goto hv
	}
	n = 226
	o = I
	p = 0
	q = H
	r = C
	s = dv
	goto b
ht:
	Mh = m.Env.PyObject_SetItem(m, C, tn, dv)
	a = m.M
	to = Mh
	goto hu
hv:
	tp = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < tp {
		goto dq
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = tq
	if tq != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
dq:
	Mi = m.G1
	Mj = *(*int32)(unsafe.Add(a, uint32(Mi)+uint32(_consts[128])))
	dw = Fn2446(m, I, Mj, H, C)
	a = m.M
	if dw == 0 {
		T = hP
		U = I
		V = 0
		W = H
		X = C
		goto e
	}
	Mk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dw)
	a = m.M
	tr = m.G1
	Ml = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[5])))
	Mm = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[128])))
	Mn = m.Env.PyDict_SetItem(m, Ml, Mm, dw)
	a = m.M
	if Mn < 0 {
		BY = hP
		BZ = I
		B0 = H
		B1 = C
		B2 = dw
		goto bS
	}
	ts = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < ts {
		goto dr
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = tt
	if tt != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
dr:
	tu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < tu {
		goto ds
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = tv
	if tv != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ds:
	tw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < tw {
		goto dt
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = tx
	if tx != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
dt:
	ty = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ty {
		goto du
	}
	tz = ty + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = tz
	if tz != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
du:
	Mo = m.G1
	Mp = *(*int32)(unsafe.Add(a, uint32(Mo)+uint32(_consts[128])))
	cO = Fn2439(m, Mp)
	a = m.M
	if cO == 0 {
		goto bX
	}
	Mq = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(Mq)+uint32(_consts[135])))
	Mr = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	tB = *(*int32)(unsafe.Add(a, uint32(Mr)+72))
	if tB == 0 {
		goto hw
	}
	Ms = m.T0[tB].(func(*base.Module, int32, int32) int32)(m, cO, tA)
	a = m.M
	eo = Ms
hx:
	if eo != 0 {
		goto hy
	}
	aD = 231
	aE = cO
	aF = 0
	goto o
hw:
	Mt = m.Env.PyObject_GetAttr(m, cO, tA)
	a = m.M
	eo = Mt
	goto hx
hy:
	tC = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < tC {
		goto dv
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = tD
	if tD != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
dv:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ep = Fn2440(m, eo, b+84, -2147483648)
	a = m.M
	tE = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < tE {
		goto dw
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = tF
	if tF != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
dw:
	if ep == 0 {
		goto bX
	}
	jU = 0
	tG = m.G1
	Mu = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[5])))
	Mv = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[143])))
	Mw = m.Env.PyDict_SetItem(m, Mu, Mv, ep)
	a = m.M
	if !(jU <= Mw) {
		gW = 231
		gX = jU
		gY = ep
		goto C
	}
	tH = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < tH {
		goto dx
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = tI
	if tI != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
dx:
	Mx = m.G1
	My = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[33])))
	dx = Fn2439(m, My)
	a = m.M
	if dx == 0 {
		g = 1
		h = 234
		goto a
	}
	Mz = m.G1
	YD = *(*int64)(unsafe.Add(a, uint32(Mz)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = YD
	eq = m.Env.PyTuple_FromArray(m, b+80, int32(2))
	a = m.M
	if eq == 0 {
		gW = 234
		gX = jU
		gY = dx
		goto C
	}
	er = Fn2448(m, dx, eq)
	a = m.M
	if er == 0 {
		BR = dx
		BS = eq
		goto c6
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < tJ {
		goto dy
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = tK
	if tK != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
dy:
	tL = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < tL {
		goto dz
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = tM
	if tM != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = er
	tN = 0
	tO = 234
	Q = m.Env.PyTuple_FromArray(m, b+80, int32(1))
	a = m.M
	if Q == 0 {
		hR = 0
		bn = tO
		bo = er
		bp = hR
		bq = hR
		br = hR
		bs = tN
		bt = hR
		goto q
	}
	tP = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < tP {
		goto dA
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = tQ
	if tQ != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
dA:
	tR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < tR {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = tR + 1
hz:
	j = Fn2443(m, Q)
	a = m.M
	if j == 0 {
		tS = 0
		k3 = tO
		k4 = Q
		k5 = tS
		k6 = tN
		k7 = Q
		k8 = tS
		goto c5
	}
	tT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < tT {
		goto dB
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = tU
	if tU != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
dB:
	l = Fn2444(m, j)
	a = m.M
	if l == 0 {
		BR = j
		BS = Q
		goto c6
	}
	hS = 234
	jV = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[145])))
	MA = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[59])))
	MB = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[146])))
	c = Fn2445(m, l, j, tV, tV, MA, MB)
	a = m.M
	if c == 0 {
		lj = hS
		lk = l
		ll = j
		lm = Q
		goto ab
	}
	if j == Q {
		goto hA
	}
	tW = 0
	MC = m.G1
	MD = m.Env.PyDict_SetItemString(m, c, MC+96764, Q)
	a = m.M
	if MD < tW {
		bh = hS
		bi = l
		bj = tW
		bk = j
		bl = c
		bm = Q
		goto p
	}
hA:
	tX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < tX {
		goto dC
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = tY
	if tY != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
dC:
	bB = m.Env.PyDict_New(m)
	a = m.M
	if bB == 0 {
		T = 245
		U = l
		V = 0
		W = j
		X = c
		goto e
	}
	tZ = 0
	t0 = m.G1
	ME = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[147])))
	MF = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[148])))
	MG = m.Env.PyDict_SetItem(m, bB, ME, MF)
	a = m.M
	if MG < tZ {
		lg = tZ
		goto ar
	}
	t1 = 0
	t2 = m.G1
	MH = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[56])))
	MI = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[67])))
	MJ = m.Env.PyDict_SetItem(m, bB, MH, MI)
	a = m.M
	if MJ < t1 {
		lg = t1
		goto ar
	}
	jW = 0
	ft = m.G1
	MK = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[149])))
	ML = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[59])))
	MM = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[5])))
	MN = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[150])))
	a7 = Fn2442(m, ft+804136, jW, MK, ML, MM, MN)
	a = m.M
	if a7 == jW {
		lg = jW
		goto ar
	}
	MO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	MP = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(MP)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(a7)+64)) = jX
	t3 = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < t3 {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(jX))) = t3 + 1
hB:
	*(*int32)(unsafe.Add(a, uint32(a7)+76)) = bB
	fu = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fu {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fu + 1
	if fu == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fu
	if fu != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aA:
	MQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	MR = m.G16
	MS = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(MS)+uint32(_consts[151])))
	if MQ != MR {
		goto hC
	}
	MT = m.Env.PyDict_SetItem(m, c, t4, a7)
	a = m.M
	t5 = MT
hD:
	t6 = 0
	if t6 <= t5 {
		goto hE
	}
	n = 245
	o = l
	p = a7
	q = j
	r = c
	s = t6
	goto b
hC:
	MU = m.Env.PyObject_SetItem(m, c, t4, a7)
	a = m.M
	t5 = MU
	goto hD
hE:
	t7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < t7 {
		goto dD
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = t8
	if t8 != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
dD:
	bC = m.Env.PyDict_New(m)
	a = m.M
	if bC == 0 {
		T = 268
		U = l
		V = 0
		W = j
		X = c
		goto e
	}
	t9 = 0
	ua = m.G1
	MV = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[152])))
	MW = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[153])))
	MX = m.Env.PyDict_SetItem(m, bC, MV, MW)
	a = m.M
	if MX < t9 {
		lf = t9
		goto as
	}
	ub = 0
	uc = m.G1
	MY = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[56])))
	MZ = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[57])))
	M0 = m.Env.PyDict_SetItem(m, bC, MY, MZ)
	a = m.M
	if M0 < ub {
		lf = ub
		goto as
	}
	jY = 0
	fv = m.G1
	M1 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[154])))
	M2 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[59])))
	M3 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[5])))
	M4 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[155])))
	bD = Fn2442(m, fv+804152, jY, M1, M2, M3, M4)
	a = m.M
	if bD == jY {
		lf = jY
		goto as
	}
	M5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+76)) = bC
	fw = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fw {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fw + 1
	if fw == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fw
	if fw != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aB:
	M6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	M7 = m.G16
	M8 = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(M8)+uint32(_consts[156])))
	if M6 != M7 {
		goto hF
	}
	M9 = m.Env.PyDict_SetItem(m, c, ud, bD)
	a = m.M
	ue = M9
hG:
	if 0 <= ue {
		goto hH
	}
	n = 268
	o = l
	p = 0
	q = j
	r = c
	s = bD
	goto b
hF:
	Na = m.Env.PyObject_SetItem(m, c, ud, bD)
	a = m.M
	ue = Na
	goto hG
hH:
	uf = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < uf {
		goto dE
	}
	ug = uf + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ug
	if ug != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
dE:
	bE = m.Env.PyDict_New(m)
	a = m.M
	if bE == 0 {
		T = 271
		U = l
		V = 0
		W = j
		X = c
		goto e
	}
	uh = 0
	ui = m.G1
	Nb = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[53])))
	Nc = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[54])))
	Nd = m.Env.PyDict_SetItem(m, bE, Nb, Nc)
	a = m.M
	if Nd < uh {
		le = uh
		goto at
	}
	uj = 0
	uk = m.G1
	Ne = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[56])))
	Nf = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[54])))
	Ng = m.Env.PyDict_SetItem(m, bE, Ne, Nf)
	a = m.M
	if Ng < uj {
		le = uj
		goto at
	}
	jZ = 0
	fx = m.G1
	Nh = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[157])))
	Ni = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[59])))
	Nj = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[5])))
	Nk = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[158])))
	bF = Fn2442(m, fx+804168, jZ, Nh, Ni, Nj, Nk)
	a = m.M
	if bF == jZ {
		le = jZ
		goto at
	}
	Nl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+76)) = bE
	fy = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fy {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = fy + 1
	if fy == 1073741823 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = fy
	if fy != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aC:
	Nm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Nn = m.G16
	No = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(No)+uint32(_consts[159])))
	if Nm != Nn {
		goto hI
	}
	Np = m.Env.PyDict_SetItem(m, c, ul, bF)
	a = m.M
	um = Np
hJ:
	un = 0
	if un <= um {
		goto hK
	}
	n = 271
	o = l
	p = bF
	q = j
	r = c
	s = un
	goto b
hI:
	Nq = m.Env.PyObject_SetItem(m, c, ul, bF)
	a = m.M
	um = Nq
	goto hJ
hK:
	uo = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < uo {
		goto dF
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = up
	if up != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
dF:
	cP = m.Env.PyDict_New(m)
	a = m.M
	if cP == 0 {
		T = 274
		U = l
		V = 0
		W = j
		X = c
		goto e
	}
	uq = 0
	ur = m.G1
	Nr = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[56])))
	Ns = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[160])))
	Nt = m.Env.PyDict_SetItem(m, cP, Nr, Ns)
	a = m.M
	if Nt < uq {
		BQ = uq
		goto c7
	}
	j0 = 0
	fz = m.G1
	Nu = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[161])))
	Nv = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[59])))
	Nw = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[5])))
	Nx = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[162])))
	bG = Fn2442(m, fz+804184, j0, Nu, Nv, Nw, Nx)
	a = m.M
	if bG == j0 {
		BQ = j0
		goto c7
	}
	Ny = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+76)) = cP
	fA = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fA {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fA + 1
	if fA == 1073741823 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fA
	if fA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aD:
	Nz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	NA = m.G16
	NB = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(NB)+uint32(_consts[163])))
	if Nz != NA {
		goto hL
	}
	NC = m.Env.PyDict_SetItem(m, c, us, bG)
	a = m.M
	ut = NC
hM:
	if 0 <= ut {
		goto hN
	}
	n = 274
	o = l
	p = 0
	q = j
	r = c
	s = bG
	goto b
hL:
	ND = m.Env.PyObject_SetItem(m, c, us, bG)
	a = m.M
	ut = ND
	goto hM
hN:
	uu = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < uu {
		goto dG
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = uv
	if uv != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
dG:
	cQ = m.Env.PyDict_New(m)
	a = m.M
	if cQ == 0 {
		T = 277
		U = l
		V = 0
		W = j
		X = c
		goto e
	}
	uw = 0
	ux = m.G1
	NE = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[56])))
	NF = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[164])))
	NG = m.Env.PyDict_SetItem(m, cQ, NE, NF)
	a = m.M
	if NG < uw {
		BP = uw
		goto c8
	}
	j1 = 0
	fB = m.G1
	NH = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[165])))
	NI = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[59])))
	NJ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[5])))
	NK = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[166])))
	bH = Fn2442(m, fB+804200, j1, NH, NI, NJ, NK)
	a = m.M
	if bH == j1 {
		BP = j1
		goto c8
	}
	NL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+76)) = cQ
	fC = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fC {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fC + 1
	if fC == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fC
	if fC != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
aE:
	NM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	NN = m.G16
	NO = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(NO)+uint32(_consts[167])))
	if NM != NN {
		goto hO
	}
	NP = m.Env.PyDict_SetItem(m, c, uy, bH)
	a = m.M
	uz = NP
hP:
	uA = 0
	if uA <= uz {
		goto hQ
	}
	n = 277
	o = l
	p = bH
	q = j
	r = c
	s = uA
	goto b
hO:
	NQ = m.Env.PyObject_SetItem(m, c, uy, bH)
	a = m.M
	uz = NQ
	goto hP
hQ:
	uB = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < uB {
		goto dH
	}
	uC = uB + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = uC
	if uC != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
dH:
	cR = m.Env.PyDict_New(m)
	a = m.M
	if cR == 0 {
		T = 280
		U = l
		V = 0
		W = j
		X = c
		goto e
	}
	uD = 0
	uE = m.G1
	NR = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[56])))
	NS = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[54])))
	NT = m.Env.PyDict_SetItem(m, cR, NR, NS)
	a = m.M
	if NT < uD {
		BO = uD
		goto c9
	}
	j2 = 0
	fD = m.G1
	NU = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[168])))
	NV = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[59])))
	NW = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[5])))
	NX = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[169])))
	bI = Fn2442(m, fD+804216, j2, NU, NV, NW, NX)
	a = m.M
	if bI == j2 {
		BO = j2
		goto c9
	}
	NY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+76)) = cR
	fE = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < fE {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = fE + 1
	if fE == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = fE
	if fE != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
aF:
	NZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N0 = m.G16
	N1 = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(N1)+uint32(_consts[170])))
	if NZ != N0 {
		goto hR
	}
	N2 = m.Env.PyDict_SetItem(m, c, uF, bI)
	a = m.M
	uG = N2
hS:
	if 0 <= uG {
		goto hT
	}
	n = 280
	o = l
	p = 0
	q = j
	r = c
	s = bI
	goto b
hR:
	N3 = m.Env.PyObject_SetItem(m, c, uF, bI)
	a = m.M
	uG = N3
	goto hS
hT:
	uH = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < uH {
		goto dI
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = uI
	if uI != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
dI:
	a8 = m.Env.PyDict_New(m)
	a = m.M
	if a8 == 0 {
		uJ = 0
		ag = 284
		ah = l
		ai = uJ
		aj = j
		ak = c
		al = uJ
		goto h
	}
	uK = 0
	uL = m.G1
	N4 = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[53])))
	N5 = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[54])))
	N6 = m.Env.PyDict_SetItem(m, a8, N4, N5)
	a = m.M
	if N6 < uK {
		ia = uK
		goto I
	}
	uM = 0
	uN = m.G1
	N7 = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[55])))
	N8 = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[54])))
	N9 = m.Env.PyDict_SetItem(m, a8, N7, N8)
	a = m.M
	if N9 < uM {
		ia = uM
		goto I
	}
	uO = 0
	uP = m.G1
	Oa = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[56])))
	Ob = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[145])))
	Oc = m.Env.PyDict_SetItem(m, a8, Oa, Ob)
	a = m.M
	if Oc < uO {
		ia = uO
		goto I
	}
	j3 = 0
	fF = m.G1
	Od = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[171])))
	Oe = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[59])))
	Of = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[5])))
	Og = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[172])))
	bJ = Fn2442(m, fF+804232, j3, Od, Oe, Of, Og)
	a = m.M
	if bJ == j3 {
		ia = j3
		goto I
	}
	Oh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+76)) = a8
	fG = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fG {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fG + 1
	if fG == 1073741823 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fG
	if fG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aG:
	Oi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Oj = m.G16
	Ok = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(Ok)+uint32(_consts[173])))
	if Oi != Oj {
		goto hU
	}
	Ol = m.Env.PyDict_SetItem(m, c, uQ, bJ)
	a = m.M
	uR = Ol
hV:
	uS = 0
	if uS <= uR {
		goto hW
	}
	n = 284
	o = l
	p = bJ
	q = j
	r = c
	s = uS
	goto b
hU:
	Om = m.Env.PyObject_SetItem(m, c, uQ, bJ)
	a = m.M
	uR = Om
	goto hV
hW:
	uT = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < uT {
		goto dJ
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = uU
	if uU != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
dJ:
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		uV = 0
		ag = 313
		ah = l
		ai = uV
		aj = j
		ak = c
		al = uV
		goto h
	}
	uW = 0
	uX = m.G1
	On = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[53])))
	Oo = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[54])))
	Op = m.Env.PyDict_SetItem(m, a9, On, Oo)
	a = m.M
	if Op < uW {
		h9 = uW
		goto J
	}
	uY = 0
	uZ = m.G1
	Oq = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[55])))
	Or = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[54])))
	Os = m.Env.PyDict_SetItem(m, a9, Oq, Or)
	a = m.M
	if Os < uY {
		h9 = uY
		goto J
	}
	u0 = 0
	u1 = m.G1
	Ot = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[56])))
	Ou = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[145])))
	Ov = m.Env.PyDict_SetItem(m, a9, Ot, Ou)
	a = m.M
	if Ov < u0 {
		h9 = u0
		goto J
	}
	j4 = 0
	fH = m.G1
	Ow = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[174])))
	Ox = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[59])))
	Oy = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[5])))
	Oz = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[175])))
	bK = Fn2442(m, fH+804248, j4, Ow, Ox, Oy, Oz)
	a = m.M
	if bK == j4 {
		h9 = j4
		goto J
	}
	OA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+76)) = a9
	fI = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fI {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fI + 1
	if fI == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fI
	if fI != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aH:
	OB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	OC = m.G16
	OD = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(OD)+uint32(_consts[176])))
	if OB != OC {
		goto hX
	}
	OE = m.Env.PyDict_SetItem(m, c, u2, bK)
	a = m.M
	u3 = OE
hY:
	if 0 <= u3 {
		goto hZ
	}
	n = 313
	o = l
	p = 0
	q = j
	r = c
	s = bK
	goto b
hX:
	OF = m.Env.PyObject_SetItem(m, c, u2, bK)
	a = m.M
	u3 = OF
	goto hY
hZ:
	u4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < u4 {
		goto dK
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = u5
	if u5 != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
dK:
	bL = m.Env.PyDict_New(m)
	a = m.M
	if bL == 0 {
		u6 = 0
		ag = 351
		ah = l
		ai = u6
		aj = j
		ak = c
		al = u6
		goto h
	}
	u7 = 0
	u8 = m.G1
	OG = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[53])))
	OH = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[54])))
	OI = m.Env.PyDict_SetItem(m, bL, OG, OH)
	a = m.M
	if OI < u7 {
		ld = u7
		goto au
	}
	u9 = 0
	va = m.G1
	OJ = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[56])))
	OK = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[145])))
	OL = m.Env.PyDict_SetItem(m, bL, OJ, OK)
	a = m.M
	if OL < u9 {
		ld = u9
		goto au
	}
	j5 = 0
	fJ = m.G1
	OM = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[177])))
	ON = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[59])))
	OO = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[5])))
	OP = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[178])))
	bM = Fn2442(m, fJ+804264, j5, OM, ON, OO, OP)
	a = m.M
	if bM == j5 {
		ld = j5
		goto au
	}
	OQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+76)) = bL
	fK = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fK {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fK + 1
	if fK == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fK
	if fK != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aI:
	OR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	OS = m.G16
	OT = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(OT)+uint32(_consts[179])))
	if OR != OS {
		goto h0
	}
	OU = m.Env.PyDict_SetItem(m, c, vb, bM)
	a = m.M
	vc = OU
h1:
	vd = 0
	if vd <= vc {
		goto h2
	}
	n = 351
	o = l
	p = bM
	q = j
	r = c
	s = vd
	goto b
h0:
	OV = m.Env.PyObject_SetItem(m, c, vb, bM)
	a = m.M
	vc = OV
	goto h1
h2:
	ve = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ve {
		goto dL
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = vf
	if vf != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
dL:
	cS = m.Env.PyDict_New(m)
	a = m.M
	if cS == 0 {
		vg = 0
		ag = 372
		ah = l
		ai = vg
		aj = j
		ak = c
		al = vg
		goto h
	}
	vh = 0
	vi = m.G1
	OW = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[56])))
	OX = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[54])))
	OY = m.Env.PyDict_SetItem(m, cS, OW, OX)
	a = m.M
	if OY < vh {
		BN = vh
		goto da
	}
	j6 = 0
	fL = m.G1
	OZ = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[180])))
	O0 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[59])))
	O1 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[5])))
	O2 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[181])))
	bN = Fn2442(m, fL+804280, j6, OZ, O0, O1, O2)
	a = m.M
	if bN == j6 {
		BN = j6
		goto da
	}
	O3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+76)) = cS
	fM = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < fM {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = fM + 1
	if fM == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = fM
	if fM != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
aJ:
	O4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O5 = m.G16
	O6 = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(O6)+uint32(_consts[182])))
	if O4 != O5 {
		goto h3
	}
	O7 = m.Env.PyDict_SetItem(m, c, vj, bN)
	a = m.M
	vk = O7
h4:
	if 0 <= vk {
		goto h5
	}
	n = 372
	o = l
	p = 0
	q = j
	r = c
	s = bN
	goto b
h3:
	O8 = m.Env.PyObject_SetItem(m, c, vj, bN)
	a = m.M
	vk = O8
	goto h4
h5:
	vl = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < vl {
		goto dM
	}
	vm = vl + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = vm
	if vm != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
dM:
	bO = m.Env.PyDict_New(m)
	a = m.M
	if bO == 0 {
		vn = 0
		ag = 381
		ah = l
		ai = vn
		aj = j
		ak = c
		al = vn
		goto h
	}
	vo = 0
	vp = m.G1
	O9 = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[183])))
	Pa = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[184])))
	Pb = m.Env.PyDict_SetItem(m, bO, O9, Pa)
	a = m.M
	if Pb < vo {
		lc = vo
		goto av
	}
	j7 = 0
	vq = m.G1
	Pc = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[56])))
	Pd = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[145])))
	Pe = m.Env.PyDict_SetItem(m, bO, Pc, Pd)
	a = m.M
	if Pe < j7 {
		lc = j7
		goto av
	}
	fN = m.G1
	Pf = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[185])))
	Pg = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[59])))
	Ph = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[5])))
	Pi = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[186])))
	cT = Fn2442(m, fN+804296, 2, Pf, Pg, Ph, Pi)
	a = m.M
	if cT == 0 {
		lc = j7
		goto av
	}
	Pj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+76)) = bO
	fO = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fO {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fO + 1
	if fO == 1073741823 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fO
	if fO != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aK:
	dy = Fn2447(m, cT)
	a = m.M
	if dy == 0 {
		ag = 381
		ah = l
		ai = cT
		aj = j
		ak = c
		al = 0
		goto h
	}
	vr = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < vr {
		goto dN
	}
	vs = vr + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = vs
	if vs != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
dN:
	Pk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Pl = m.G16
	Pm = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(Pm)+uint32(_consts[187])))
	if Pk != Pl {
		goto h6
	}
	Pn = m.Env.PyDict_SetItem(m, c, vt, dy)
	a = m.M
	vu = Pn
h7:
	if 0 <= vu {
		goto h8
	}
	n = 381
	o = l
	p = 0
	q = j
	r = c
	s = dy
	goto b
h6:
	Po = m.Env.PyObject_SetItem(m, c, vt, dy)
	a = m.M
	vu = Po
	goto h7
h8:
	vv = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < vv {
		goto dO
	}
	vw = vv + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = vw
	if vw != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
dO:
	cU = m.Env.PyDict_New(m)
	a = m.M
	if cU == 0 {
		vx = 0
		ag = 420
		ah = l
		ai = vx
		aj = j
		ak = c
		al = vx
		goto h
	}
	vy = 0
	vz = m.G1
	Pp = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[56])))
	Pq = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[145])))
	Pr = m.Env.PyDict_SetItem(m, cU, Pp, Pq)
	a = m.M
	if Pr < vy {
		goto db
	}
	fP = m.G1
	Ps = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[188])))
	Pt = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[59])))
	Pu = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[5])))
	Pv = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[189])))
	cV = Fn2442(m, fP+804312, 2, Ps, Pt, Pu, Pv)
	a = m.M
	if cV == 0 {
		goto db
	}
	Pw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+76)) = cU
	fQ = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < fQ {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = fQ + 1
	if fQ == 1073741823 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = fQ
	if fQ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
aL:
	dz = Fn2447(m, cV)
	a = m.M
	if dz == 0 {
		ag = 420
		ah = l
		ai = cV
		aj = j
		ak = c
		al = 0
		goto h
	}
	vA = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < vA {
		goto dP
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = vB
	if vB != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
dP:
	Px = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Py = m.G16
	Pz = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(Pz)+uint32(_consts[135])))
	if Px != Py {
		goto h9
	}
	PA = m.Env.PyDict_SetItem(m, c, vC, dz)
	a = m.M
	vD = PA
ia:
	if 0 <= vD {
		goto ib
	}
	n = 420
	o = l
	p = 0
	q = j
	r = c
	s = dz
	goto b
h9:
	PB = m.Env.PyObject_SetItem(m, c, vC, dz)
	a = m.M
	vD = PB
	goto ia
ib:
	vE = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < vE {
		goto dQ
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = vF
	if vF != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
dQ:
	cW = m.Env.PyDict_New(m)
	a = m.M
	if cW == 0 {
		vG = 0
		ag = 424
		ah = l
		ai = vG
		aj = j
		ak = c
		al = vG
		goto h
	}
	vH = 0
	vI = m.G1
	PC = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[56])))
	PD = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[190])))
	PE = m.Env.PyDict_SetItem(m, cW, PC, PD)
	a = m.M
	if PE < vH {
		BM = vH
		goto dc
	}
	j8 = 0
	fR = m.G1
	PF = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[191])))
	PG = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[59])))
	PH = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[5])))
	PI = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[192])))
	bP = Fn2442(m, fR+804328, j8, PF, PG, PH, PI)
	a = m.M
	if bP == j8 {
		BM = j8
		goto dc
	}
	PJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+76)) = cW
	fS = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < fS {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = fS + 1
	if fS == 1073741823 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = fS
	if fS != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
aM:
	PK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	PL = m.G16
	PM = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(PM)+uint32(_consts[193])))
	if PK != PL {
		goto ic
	}
	PN = m.Env.PyDict_SetItem(m, c, vJ, bP)
	a = m.M
	vK = PN
id:
	vL = 0
	if vL <= vK {
		goto ie
	}
	n = 424
	o = l
	p = bP
	q = j
	r = c
	s = vL
	goto b
ic:
	PO = m.Env.PyObject_SetItem(m, c, vJ, bP)
	a = m.M
	vK = PO
	goto id
ie:
	vM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < vM {
		goto dR
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = vN
	if vN != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
dR:
	cX = m.Env.PyDict_New(m)
	a = m.M
	if cX == 0 {
		vO = 0
		ag = 427
		ah = l
		ai = vO
		aj = j
		ak = c
		al = vO
		goto h
	}
	vP = 0
	vQ = m.G1
	PP = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[56])))
	PQ = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[194])))
	PR = m.Env.PyDict_SetItem(m, cX, PP, PQ)
	a = m.M
	if PR < vP {
		BL = vP
		goto dd
	}
	j9 = 0
	fT = m.G1
	PS = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[195])))
	PT = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[59])))
	PU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[5])))
	PV = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[196])))
	bQ = Fn2442(m, fT+804344, j9, PS, PT, PU, PV)
	a = m.M
	if bQ == j9 {
		BL = j9
		goto dd
	}
	PW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+76)) = cX
	fU = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fU {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fU + 1
	if fU == 1073741823 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fU
	if fU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aN:
	PX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	PY = m.G16
	PZ = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(PZ)+uint32(_consts[197])))
	if PX != PY {
		goto ig
	}
	P0 = m.Env.PyDict_SetItem(m, c, vR, bQ)
	a = m.M
	vS = P0
ih:
	if 0 <= vS {
		goto ii
	}
	hT = 0
	u = 427
	t = l
	v = hT
	w = hT
	x = j
	y = hT
	z = c
	A = bQ
	B = hT
	goto c
ig:
	P1 = m.Env.PyObject_SetItem(m, c, vR, bQ)
	a = m.M
	vS = P1
	goto ih
ii:
	vT = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < vT {
		goto dS
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = vU
	if vU != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
dS:
	cY = m.Env.PyDict_New(m)
	a = m.M
	if cY == 0 {
		vV = 0
		ag = 430
		ah = l
		ai = vV
		aj = j
		ak = c
		al = vV
		goto h
	}
	vW = 0
	vX = m.G1
	P2 = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[56])))
	P3 = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[198])))
	P4 = m.Env.PyDict_SetItem(m, cY, P2, P3)
	a = m.M
	if P4 < vW {
		BK = vW
		goto de
	}
	ka = 0
	fV = m.G1
	P5 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[199])))
	P6 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[59])))
	P7 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[5])))
	P8 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[200])))
	bR = Fn2442(m, fV+804360, ka, P5, P6, P7, P8)
	a = m.M
	if bR == ka {
		BK = ka
		goto de
	}
	P9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+76)) = cY
	fW = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fW {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fW + 1
	if fW == 1073741823 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fW
	if fW != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
aO:
	Qa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Qb = m.G16
	Qc = m.G1
	vY = *(*int32)(unsafe.Add(a, uint32(Qc)+uint32(_consts[201])))
	if Qa != Qb {
		goto ij
	}
	Qd = m.Env.PyDict_SetItem(m, c, vY, bR)
	a = m.M
	vZ = Qd
ik:
	v0 = 0
	if v0 <= vZ {
		goto il
	}
	n = 430
	o = l
	p = bR
	q = j
	r = c
	s = v0
	goto b
ij:
	Qe = m.Env.PyObject_SetItem(m, c, vY, bR)
	a = m.M
	vZ = Qe
	goto ik
il:
	v1 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < v1 {
		goto dT
	}
	v2 = v1 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = v2
	if v2 != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
dT:
	Qf = m.G1
	Qg = *(*int32)(unsafe.Add(a, uint32(Qf)+uint32(_consts[145])))
	dA = Fn2446(m, l, Qg, j, c)
	a = m.M
	if dA == 0 {
		v3 = 0
		ag = hS
		ah = l
		ai = v3
		aj = j
		ak = c
		al = v3
		goto h
	}
	Qh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dA)
	a = m.M
	v4 = 0
	v5 = m.G1
	Qi = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[5])))
	Qj = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[145])))
	Qk = m.Env.PyDict_SetItem(m, Qi, Qj, dA)
	a = m.M
	if !(v4 <= Qk) {
		n = hS
		o = l
		p = dA
		q = j
		r = c
		s = v4
		goto b
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < v6 {
		goto dU
	}
	v7 = v6 + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = v7
	if v7 != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
dU:
	v8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v8 {
		goto dV
	}
	v9 = v8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v9
	if v9 != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
dV:
	wa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < wa {
		goto dW
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = wb
	if wb != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
dW:
	wc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < wc {
		goto dX
	}
	wd = wc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = wd
	if wd != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
dX:
	Ql = m.G1
	Qm = *(*int32)(unsafe.Add(a, uint32(Ql)+uint32(_consts[145])))
	cZ = Fn2439(m, Qm)
	a = m.M
	if cZ == 0 {
		goto df
	}
	Qn = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(Qn)+uint32(_consts[135])))
	Qo = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	wf = *(*int32)(unsafe.Add(a, uint32(Qo)+72))
	if wf == 0 {
		goto im
	}
	Qp = m.T0[wf].(func(*base.Module, int32, int32) int32)(m, cZ, we)
	a = m.M
	es = Qp
in:
	if es != 0 {
		goto io
	}
	aD = 434
	aE = cZ
	aF = 0
	goto o
im:
	Qq = m.Env.PyObject_GetAttr(m, cZ, we)
	a = m.M
	es = Qq
	goto in
io:
	wg = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < wg {
		goto dY
	}
	wh = wg + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = wh
	if wh != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
dY:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	et = Fn2440(m, es, b+84, -2147483648)
	a = m.M
	wi = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < wi {
		goto dZ
	}
	wj = wi + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = wj
	if wj != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
dZ:
	if et == 0 {
		goto df
	}
	wk = 0
	wl = m.G1
	Qr = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[5])))
	Qs = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[202])))
	Qt = m.Env.PyDict_SetItem(m, Qr, Qs, et)
	a = m.M
	if !(wk <= Qt) {
		gW = 434
		gX = wk
		gY = et
		goto C
	}
	wm = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < wm {
		goto d0
	}
	wn = wm + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = wn
	if wn != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
d0:
	kb = m.G1
	Qu = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[5])))
	Qv = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[203])))
	Qw = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[17])))
	Qx = m.Env.PyDict_SetItem(m, Qu, Qv, Qw)
	a = m.M
	if !(0 <= Qx) {
		g = 1
		h = 435
		goto a
	}
	kc = m.G1
	Qy = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[5])))
	Qz = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[204])))
	QA = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[16])))
	QB = m.Env.PyDict_SetItem(m, Qy, Qz, QA)
	a = m.M
	if !(0 <= QB) {
		g = 1
		h = 436
		goto a
	}
	wo = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = wo
	wp = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = wp
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = wp
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = wo
	wq = m.G1
	QC = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = QC
	QD = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = QD
	eu = m.Env.PyTuple_FromArray(m, b+80, int32(6))
	a = m.M
	if eu == 0 {
		g = 1
		h = 439
		goto a
	}
	wr = 0
	QE = m.G13
	ev = Fn2448(m, QE, eu)
	a = m.M
	if ev == 0 {
		gW = 439
		gX = wr
		gY = eu
		goto C
	}
	ws = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < ws {
		goto d1
	}
	wt = ws + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = wt
	if wt != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ev
	R = m.Env.PyTuple_FromArray(m, b+80, int32(1))
	a = m.M
	if R == 0 {
		iB = 439
		iC = ev
		goto fy
	}
	wu = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < wu {
		goto d2
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = wv
	if wv != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
d2:
	ww = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ww {
		goto ip
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ww + 1
ip:
	F = Fn2443(m, R)
	a = m.M
	if F == 0 {
		wx = 0
		dY = 439
		dZ = wr
		d0 = R
		d1 = wx
		d2 = wx
		d3 = R
		goto B
	}
	wy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < wy {
		goto d3
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = wz
	if wz != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
d3:
	wA = 0
	G = Fn2444(m, F)
	a = m.M
	if G == 0 {
		am = 439
		an = F
		ao = 0
		ap = R
		aq = wA
		goto g
	}
	kd = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[72])))
	QF = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[59])))
	QG = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[205])))
	k = Fn2445(m, G, F, wB, wB, QF, QG)
	a = m.M
	if k == 0 {
		am = 439
		an = F
		ao = G
		ap = R
		aq = wA
		goto g
	}
	if F == R {
		goto iq
	}
	wC = 0
	QH = m.G1
	QI = m.Env.PyDict_SetItemString(m, k, QH+96764, R)
	a = m.M
	if !(wC <= QI) {
		n = 439
		o = F
		p = G
		q = R
		r = k
		s = wC
		goto b
	}
iq:
	wD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < wD {
		goto d4
	}
	wE = wD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = wE
	if wE != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
d4:
	ba = 453
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		aT = ba
		goto m
	}
	wF = 0
	wG = m.G1
	QJ = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[206])))
	QK = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[164])))
	QL = m.Env.PyDict_SetItem(m, J, QJ, QK)
	a = m.M
	if QL < wF {
		K = ba
		L = J
		N = wF
		goto d
	}
	wH = 0
	wI = m.G1
	QM = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[207])))
	QN = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[164])))
	QO = m.Env.PyDict_SetItem(m, J, QM, QN)
	a = m.M
	if QO < wH {
		K = ba
		L = J
		N = wH
		goto d
	}
	wJ = 0
	wK = m.G1
	QP = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[208])))
	QQ = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[57])))
	QR = m.Env.PyDict_SetItem(m, J, QP, QQ)
	a = m.M
	if QR < wJ {
		K = ba
		L = J
		N = wJ
		goto d
	}
	wL = 0
	wM = m.G1
	QS = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[209])))
	QT = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[210])))
	QU = m.Env.PyDict_SetItem(m, J, QS, QT)
	a = m.M
	if QU < wL {
		K = ba
		L = J
		N = wL
		goto d
	}
	wN = 0
	wO = m.G1
	QV = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[211])))
	QW = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[212])))
	QX = m.Env.PyDict_SetItem(m, J, QV, QW)
	a = m.M
	if QX < wN {
		K = ba
		L = J
		N = wN
		goto d
	}
	ke = 0
	wP = m.G1
	QY = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[56])))
	QZ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[72])))
	Q0 = m.Env.PyDict_SetItem(m, J, QY, QZ)
	a = m.M
	if Q0 < ke {
		eI = ba
		eJ = J
		eK = ke
		goto s
	}
	fX = m.G1
	Q1 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[213])))
	Q2 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[59])))
	Q3 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[5])))
	Q4 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[214])))
	af = Fn2442(m, fX+804376, 1, Q1, Q2, Q3, Q4)
	a = m.M
	if af == 0 {
		eI = ba
		eJ = J
		eK = ke
		goto s
	}
	Q5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	hU = 0
	Q6 = m.G1
	Q7 = *(*int32)(unsafe.Add(a, uint32(Q6)+uint32(_consts[215])))
	wQ = m.Env.PyObject_CallObject(m, Q7, hU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+56)) = wQ
	if wQ == 0 {
		Y = ba
		Z = F
		aa = G
		ab = J
		ac = k
		ad = af
		ae = hU
		goto f
	}
	Q8 = m.G1
	Q9 = *(*int32)(unsafe.Add(a, uint32(Q8)+uint32(_consts[143])))
	wR = Fn2439(m, Q9)
	a = m.M
	if wR == 0 {
		Y = 458
		Z = F
		aa = G
		ab = J
		ac = k
		ad = af
		ae = hU
		goto f
	}
	Ra = *(*int32)(unsafe.Add(a, uint32(af)+56))
	*(*int32)(unsafe.Add(a, uint32(Ra)+8)) = wR
	Rb = m.G1
	Rc = *(*int32)(unsafe.Add(a, uint32(Rb)+uint32(_consts[202])))
	wS = Fn2439(m, Rc)
	a = m.M
	if wS == 0 {
		Y = 459
		Z = F
		aa = G
		ab = J
		ac = k
		ad = af
		ae = hU
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = J
	Rd = *(*int32)(unsafe.Add(a, uint32(af)+56))
	*(*int32)(unsafe.Add(a, uint32(Rd)+12)) = wS
	Re = m.G2
	*(*int32)(unsafe.Add(a, uint32(af)+72)) = Re + 1223
	fY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fY {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = fY + 1
	if fY == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = fY
	if fY != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aP:
	wT = 0
	Rf = m.G1
	Rg = *(*int32)(unsafe.Add(a, uint32(Rf)+uint32(_consts[216])))
	Rh = Fn2450(m, k, Rg, af)
	a = m.M
	if !(wT <= Rh) {
		n = ba
		o = F
		p = G
		q = wT
		r = k
		s = af
		goto b
	}
	wU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < wU {
		goto d5
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = wV
	if wV != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
d5:
	hV = 475
	bS = m.Env.PyDict_New(m)
	a = m.M
	if bS == 0 {
		aT = hV
		goto m
	}
	wW = 0
	wX = m.G1
	Ri = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[56])))
	Rj = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[217])))
	Rk = m.Env.PyDict_SetItem(m, bS, Ri, Rj)
	a = m.M
	if Rk < wW {
		K = hV
		L = wW
		N = bS
		goto d
	}
	kf = 0
	fZ = m.G1
	Rl = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[218])))
	Rm = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[59])))
	Rn = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[5])))
	Ro = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[219])))
	bT = Fn2442(m, fZ+804392, kf, Rl, Rm, Rn, Ro)
	a = m.M
	if bT == kf {
		K = hV
		L = kf
		N = bS
		goto d
	}
	Rp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+76)) = bS
	f0 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < f0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = f0 + 1
	if f0 == 1073741823 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = f0
	if f0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aQ:
	Rq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Rr = m.G16
	Rs = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(Rs)+uint32(_consts[220])))
	if Rq != Rr {
		goto ir
	}
	Rt = m.Env.PyDict_SetItem(m, k, wY, bT)
	a = m.M
	wZ = Rt
is:
	w0 = 0
	if w0 <= wZ {
		goto it
	}
	kg = 0
	u = hV
	t = F
	v = kg
	w = G
	x = bT
	y = kg
	z = k
	A = w0
	B = kg
	goto c
ir:
	Ru = m.Env.PyObject_SetItem(m, k, wY, bT)
	a = m.M
	wZ = Ru
	goto is
it:
	w1 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < w1 {
		goto d6
	}
	w2 = w1 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = w2
	if w2 != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
d6:
	hW = 486
	c0 = m.Env.PyDict_New(m)
	a = m.M
	if c0 == 0 {
		aT = hW
		goto m
	}
	w3 = 0
	w4 = m.G1
	Rv = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[56])))
	Rw = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[164])))
	Rx = m.Env.PyDict_SetItem(m, c0, Rv, Rw)
	a = m.M
	if Rx < w3 {
		BH = w3
		goto dh
	}
	kh = 0
	f1 = m.G1
	Ry = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[221])))
	Rz = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[59])))
	RA = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[5])))
	RB = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[222])))
	dB = Fn2442(m, f1+804408, kh, Ry, Rz, RA, RB)
	a = m.M
	if dB == kh {
		BH = kh
		goto dh
	}
	RC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+76)) = c0
	f2 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < f2 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = f2 + 1
	if f2 == 1073741823 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = f2
	if f2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
aR:
	w5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w5
	RD = m.G1
	RE = *(*int32)(unsafe.Add(a, uint32(RD)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dB
	dC = Fn2440(m, RE, b+84, -2147483647)
	a = m.M
	w6 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < w6 {
		goto d7
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = w7
	if w7 != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
d7:
	if dC == 0 {
		eG = hW
		eH = w5
		goto t
	}
	RF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	RG = m.G16
	RH = m.G1
	w8 = *(*int32)(unsafe.Add(a, uint32(RH)+uint32(_consts[206])))
	if RF != RG {
		goto iu
	}
	RI = m.Env.PyDict_SetItem(m, k, w8, dC)
	a = m.M
	w9 = RI
iv:
	xa = 0
	if xa <= w9 {
		goto iw
	}
	ki = 0
	u = hW
	t = F
	v = ki
	w = G
	x = dC
	y = ki
	z = k
	A = xa
	B = ki
	goto c
iu:
	RJ = m.Env.PyObject_SetItem(m, k, w8, dC)
	a = m.M
	w9 = RJ
	goto iv
iw:
	xb = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < xb {
		goto d8
	}
	xc = xb + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = xc
	if xc != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
d8:
	f3 = 490
	bU = m.Env.PyDict_New(m)
	a = m.M
	if bU == 0 {
		aT = f3
		goto m
	}
	xd = 0
	xe = m.G1
	RK = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[56])))
	RL = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[164])))
	RM = m.Env.PyDict_SetItem(m, bU, RK, RL)
	a = m.M
	if RM < xd {
		K = f3
		L = xd
		N = bU
		goto d
	}
	kj = 0
	f4 = m.G1
	RN = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[223])))
	RO = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[59])))
	RP = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[5])))
	RQ = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[224])))
	dD = Fn2442(m, f4+804424, kj, RN, RO, RP, RQ)
	a = m.M
	if dD == kj {
		K = f3
		L = kj
		N = bU
		goto d
	}
	RR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD)+76)) = bU
	f5 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < f5 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = f5 + 1
	if f5 == 1073741823 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = f5
	if f5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aS:
	xf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = xf
	RS = m.G1
	RT = *(*int32)(unsafe.Add(a, uint32(RS)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dD
	dE = Fn2440(m, RT, b+84, -2147483647)
	a = m.M
	xg = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < xg {
		goto d9
	}
	xh = xg + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = xh
	if xh != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
d9:
	if dE == 0 {
		eG = f3
		eH = xf
		goto t
	}
	RU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	RV = m.G16
	RW = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[207])))
	if RU != RV {
		goto ix
	}
	RX = m.Env.PyDict_SetItem(m, k, xi, dE)
	a = m.M
	xj = RX
iy:
	xk = 0
	if xk <= xj {
		goto iz
	}
	kk = 0
	u = f3
	t = F
	v = kk
	w = G
	x = dE
	y = kk
	z = k
	A = xk
	B = kk
	goto c
ix:
	RY = m.Env.PyObject_SetItem(m, k, xi, dE)
	a = m.M
	xj = RY
	goto iy
iz:
	xl = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < xl {
		goto ea
	}
	xm = xl + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = xm
	if xm != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
ea:
	f6 = 494
	bV = m.Env.PyDict_New(m)
	a = m.M
	if bV == 0 {
		aT = f6
		goto m
	}
	xn = 0
	xo = m.G1
	RZ = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[56])))
	R0 = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[57])))
	R1 = m.Env.PyDict_SetItem(m, bV, RZ, R0)
	a = m.M
	if R1 < xn {
		eI = f6
		eJ = xn
		eK = bV
		goto s
	}
	kl = 0
	f7 = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[225])))
	R3 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[59])))
	R4 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[5])))
	R5 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[226])))
	dF = Fn2442(m, f7+804440, kl, R2, R3, R4, R5)
	a = m.M
	if dF == kl {
		eI = f6
		eJ = kl
		eK = bV
		goto s
	}
	R6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dF)+76)) = bV
	f8 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < f8 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = f8 + 1
	if f8 == 1073741823 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = f8
	if f8 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aT:
	xp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = xp
	R7 = m.G1
	R8 = *(*int32)(unsafe.Add(a, uint32(R7)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dF
	dG = Fn2440(m, R8, b+84, -2147483647)
	a = m.M
	xq = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < xq {
		goto eb
	}
	xr = xq + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = xr
	if xr != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
eb:
	if dG == 0 {
		eG = f6
		eH = xp
		goto t
	}
	R9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Sa = m.G16
	Sb = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(Sb)+uint32(_consts[208])))
	if R9 != Sa {
		goto iA
	}
	Sc = m.Env.PyDict_SetItem(m, k, xs, dG)
	a = m.M
	xt = Sc
iB:
	xu = 0
	if xu <= xt {
		goto iC
	}
	km = 0
	u = f6
	t = F
	v = km
	w = G
	x = dG
	y = km
	z = k
	A = xu
	B = km
	goto c
iA:
	Sd = m.Env.PyObject_SetItem(m, k, xs, dG)
	a = m.M
	xt = Sd
	goto iB
iC:
	xv = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < xv {
		goto ec
	}
	xw = xv + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = xw
	if xw != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
ec:
	hX = 498
	c1 = m.Env.PyDict_New(m)
	a = m.M
	if c1 == 0 {
		aT = hX
		goto m
	}
	xx = 0
	xy = m.G1
	Se = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[56])))
	Sf = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[128])))
	Sg = m.Env.PyDict_SetItem(m, c1, Se, Sf)
	a = m.M
	if Sg < xx {
		BG = xx
		goto di
	}
	kn = 0
	f9 = m.G1
	Sh = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[227])))
	Si = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[59])))
	Sj = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[5])))
	Sk = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[228])))
	dH = Fn2442(m, f9+804456, kn, Sh, Si, Sj, Sk)
	a = m.M
	if dH == kn {
		BG = kn
		goto di
	}
	Sl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dH)+76)) = c1
	ga = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < ga {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = ga + 1
	if ga == 1073741823 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = ga
	if ga != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
aU:
	xz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = xz
	Sm = m.G1
	Sn = *(*int32)(unsafe.Add(a, uint32(Sm)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dH
	dI = Fn2440(m, Sn, b+84, -2147483647)
	a = m.M
	xA = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < xA {
		goto ed
	}
	xB = xA + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = xB
	if xB != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
ed:
	if dI == 0 {
		eG = hX
		eH = xz
		goto t
	}
	So = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Sp = m.G16
	Sq = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(Sq)+uint32(_consts[209])))
	if So != Sp {
		goto iD
	}
	Sr = m.Env.PyDict_SetItem(m, k, xC, dI)
	a = m.M
	xD = Sr
iE:
	xE = 0
	if xE <= xD {
		goto iF
	}
	ko = 0
	u = hX
	t = F
	v = ko
	w = G
	x = dI
	y = ko
	z = k
	A = xE
	B = ko
	goto c
iD:
	Ss = m.Env.PyObject_SetItem(m, k, xC, dI)
	a = m.M
	xD = Ss
	goto iE
iF:
	xF = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < xF {
		goto ee
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = xG
	if xG != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
ee:
	gb = 502
	bW = m.Env.PyDict_New(m)
	a = m.M
	if bW == 0 {
		aT = gb
		goto m
	}
	xH = 0
	xI = m.G1
	St = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[56])))
	Su = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[145])))
	Sv = m.Env.PyDict_SetItem(m, bW, St, Su)
	a = m.M
	if Sv < xH {
		K = gb
		L = xH
		N = bW
		goto d
	}
	kp = 0
	gc = m.G1
	Sw = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[229])))
	Sx = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[59])))
	Sy = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[5])))
	Sz = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[230])))
	dJ = Fn2442(m, gc+804472, kp, Sw, Sx, Sy, Sz)
	a = m.M
	if dJ == kp {
		K = gb
		L = kp
		N = bW
		goto d
	}
	SA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ)+76)) = bW
	gd = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gd {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = gd + 1
	if gd == 1073741823 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = gd
	if gd != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aV:
	xJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = xJ
	SB = m.G1
	SC = *(*int32)(unsafe.Add(a, uint32(SB)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dJ
	dK = Fn2440(m, SC, b+84, -2147483647)
	a = m.M
	xK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < xK {
		goto ef
	}
	xL = xK + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = xL
	if xL != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
ef:
	if dK == 0 {
		eG = gb
		eH = xJ
		goto t
	}
	SD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	SE = m.G16
	SF = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(SF)+uint32(_consts[211])))
	if SD != SE {
		goto iG
	}
	SG = m.Env.PyDict_SetItem(m, k, xM, dK)
	a = m.M
	xN = SG
iH:
	xO = 0
	if xO <= xN {
		goto iI
	}
	kq = 0
	u = gb
	t = F
	v = kq
	w = G
	x = dK
	y = kq
	z = k
	A = xO
	B = kq
	goto c
iG:
	SH = m.Env.PyObject_SetItem(m, k, xM, dK)
	a = m.M
	xN = SH
	goto iH
iI:
	xP = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < xP {
		goto eg
	}
	xQ = xP + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = xQ
	if xQ != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
eg:
	ge = 506
	bX = m.Env.PyDict_New(m)
	a = m.M
	if bX == 0 {
		aT = ge
		goto m
	}
	xR = 0
	xS = m.G1
	SI = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[56])))
	SJ = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[57])))
	SK = m.Env.PyDict_SetItem(m, bX, SI, SJ)
	a = m.M
	if SK < xR {
		eI = ge
		eJ = xR
		eK = bX
		goto s
	}
	kr = 0
	gf = m.G1
	SL = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[231])))
	SM = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[59])))
	SN = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[5])))
	SO = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[232])))
	dL = Fn2442(m, gf+804488, kr, SL, SM, SN, SO)
	a = m.M
	if dL == kr {
		eI = ge
		eJ = kr
		eK = bX
		goto s
	}
	SP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+76)) = bX
	gg = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gg {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = gg + 1
	if gg == 1073741823 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = gg
	if gg != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aW:
	xT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = xT
	SQ = m.G1
	SR = *(*int32)(unsafe.Add(a, uint32(SQ)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dL
	dM = Fn2440(m, SR, b+84, -2147483647)
	a = m.M
	xU = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < xU {
		goto eh
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = xV
	if xV != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
eh:
	if dM == 0 {
		eG = ge
		eH = xT
		goto t
	}
	SS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ST = m.G16
	SU = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(SU)+uint32(_consts[233])))
	if SS != ST {
		goto iJ
	}
	SV = m.Env.PyDict_SetItem(m, k, xW, dM)
	a = m.M
	xX = SV
iK:
	xY = 0
	if xY <= xX {
		goto iL
	}
	ks = 0
	u = ge
	t = F
	v = ks
	w = G
	x = dM
	y = ks
	z = k
	A = xY
	B = ks
	goto c
iJ:
	SW = m.Env.PyObject_SetItem(m, k, xW, dM)
	a = m.M
	xX = SW
	goto iK
iL:
	xZ = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < xZ {
		goto ei
	}
	x0 = xZ + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = x0
	if x0 != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
ei:
	gh = 510
	aN = m.Env.PyDict_New(m)
	a = m.M
	if aN == 0 {
		aT = gh
		goto m
	}
	x1 = 0
	x2 = m.G1
	SX = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[234])))
	SY = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[54])))
	SZ = m.Env.PyDict_SetItem(m, aN, SX, SY)
	a = m.M
	if SZ < x1 {
		K = gh
		L = aN
		N = x1
		goto d
	}
	x3 = 0
	x4 = m.G1
	S0 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[56])))
	S1 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[67])))
	S2 = m.Env.PyDict_SetItem(m, aN, S0, S1)
	a = m.M
	if S2 < x3 {
		K = gh
		L = aN
		N = x3
		goto d
	}
	kt = 0
	gi = m.G1
	S3 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[235])))
	S4 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[59])))
	S5 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[5])))
	S6 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[236])))
	bY = Fn2442(m, gi+804504, kt, S3, S4, S5, S6)
	a = m.M
	if bY == kt {
		K = gh
		L = aN
		N = kt
		goto d
	}
	S7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+76)) = aN
	gj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gj {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = gj + 1
	if gj == 1073741823 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = gj
	if gj != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aX:
	S8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	S9 = m.G16
	Ta = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(Ta)+uint32(_consts[237])))
	if S8 != S9 {
		goto iM
	}
	Tb = m.Env.PyDict_SetItem(m, k, x5, bY)
	a = m.M
	x6 = Tb
iN:
	x7 = 0
	if x7 <= x6 {
		goto iO
	}
	ku = 0
	u = gh
	t = F
	v = ku
	w = G
	x = x7
	y = ku
	z = k
	A = bY
	B = ku
	goto c
iM:
	Tc = m.Env.PyObject_SetItem(m, k, x5, bY)
	a = m.M
	x6 = Tc
	goto iN
iO:
	x8 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < x8 {
		goto ej
	}
	x9 = x8 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = x9
	if x9 != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ej:
	gk = 513
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO == 0 {
		aT = gk
		goto m
	}
	ya = 0
	yb = m.G1
	Td = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[234])))
	Te = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[54])))
	Tf = m.Env.PyDict_SetItem(m, aO, Td, Te)
	a = m.M
	if Tf < ya {
		K = gk
		L = ya
		N = aO
		goto d
	}
	yc = 0
	yd = m.G1
	Tg = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[56])))
	Th = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[67])))
	Ti = m.Env.PyDict_SetItem(m, aO, Tg, Th)
	a = m.M
	if Ti < yc {
		K = gk
		L = yc
		N = aO
		goto d
	}
	kv = 0
	gl = m.G1
	Tj = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[238])))
	Tk = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[59])))
	Tl = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[5])))
	Tm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[239])))
	bZ = Fn2442(m, gl+804520, kv, Tj, Tk, Tl, Tm)
	a = m.M
	if bZ == kv {
		K = gk
		L = kv
		N = aO
		goto d
	}
	Tn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+76)) = aO
	gm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gm {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gm + 1
	if gm == 1073741823 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gm
	if gm != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aY:
	To = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Tp = m.G16
	Tq = m.G1
	ye = *(*int32)(unsafe.Add(a, uint32(Tq)+uint32(_consts[240])))
	if To != Tp {
		goto iP
	}
	Tr = m.Env.PyDict_SetItem(m, k, ye, bZ)
	a = m.M
	yf = Tr
iQ:
	yg = 0
	if yg <= yf {
		goto iR
	}
	kw = 0
	u = gk
	t = F
	v = kw
	w = G
	x = bZ
	y = kw
	z = k
	A = yg
	B = kw
	goto c
iP:
	Ts = m.Env.PyObject_SetItem(m, k, ye, bZ)
	a = m.M
	yf = Ts
	goto iQ
iR:
	yh = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < yh {
		goto ek
	}
	yi = yh + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = yi
	if yi != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ek:
	hY = 519
	b0 = m.Env.PyDict_New(m)
	a = m.M
	if b0 == 0 {
		aT = hY
		goto m
	}
	yj = 0
	yk = m.G1
	Tt = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[56])))
	Tu = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[54])))
	Tv = m.Env.PyDict_SetItem(m, b0, Tt, Tu)
	a = m.M
	if Tv < yj {
		K = hY
		L = b0
		N = yj
		goto d
	}
	kx = 0
	gn = m.G1
	Tw = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[241])))
	Tx = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[59])))
	Ty = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[5])))
	Tz = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[242])))
	b1 = Fn2442(m, gn+804536, kx, Tw, Tx, Ty, Tz)
	a = m.M
	if b1 == kx {
		K = hY
		L = b0
		N = kx
		goto d
	}
	TA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+76)) = b0
	gp = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gp {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = gp + 1
	if gp == 1073741823 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = gp
	if gp != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aZ:
	TB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	TC = m.G16
	TD = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(TD)+uint32(_consts[170])))
	if TB != TC {
		goto iS
	}
	TE = m.Env.PyDict_SetItem(m, k, yl, b1)
	a = m.M
	ym = TE
iT:
	yn = 0
	if yn <= ym {
		goto iU
	}
	ky = 0
	u = hY
	t = F
	v = ky
	w = G
	x = yn
	y = ky
	z = k
	A = b1
	B = ky
	goto c
iS:
	TF = m.Env.PyObject_SetItem(m, k, yl, b1)
	a = m.M
	ym = TF
	goto iT
iU:
	yo = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < yo {
		goto el
	}
	yp = yo + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = yp
	if yp != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
el:
	TG = m.G1
	TH = *(*int32)(unsafe.Add(a, uint32(TG)+uint32(_consts[72])))
	dN = Fn2446(m, G, TH, F, k)
	a = m.M
	if dN == 0 {
		BI = 439
		BJ = 0
		goto dg
	}
	TI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dN)
	a = m.M
	yq = 0
	yr = m.G1
	TJ = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[5])))
	TK = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[72])))
	TL = m.Env.PyDict_SetItem(m, TJ, TK, dN)
	a = m.M
	if !(yq <= TL) {
		n = 439
		o = F
		p = G
		q = yq
		r = k
		s = dN
		goto b
	}
	ys = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < ys {
		goto em
	}
	yt = ys + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = yt
	if yt != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
em:
	yu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < yu {
		goto en
	}
	yv = yu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = yv
	if yv != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
en:
	yw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < yw {
		goto eo
	}
	yx = yw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = yx
	if yx != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
eo:
	yy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < yy {
		goto ep
	}
	yz = yy + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = yz
	if yz != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ep:
	TM = m.G1
	TN = *(*int32)(unsafe.Add(a, uint32(TM)+uint32(_consts[62])))
	ew = Fn2439(m, TN)
	a = m.M
	if ew == 0 {
		g = 1
		h = 523
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ew
	hZ = 0
	yA = 523
	S = m.Env.PyTuple_FromArray(m, b+80, int32(1))
	a = m.M
	if S == 0 {
		yB = 0
		T = yA
		U = ew
		V = yB
		W = hZ
		X = yB
		goto e
	}
	yC = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < yC {
		goto eq
	}
	yD = yC + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = yD
	if yD != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
eq:
	yE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < yE {
		goto iV
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = yE + 1
iV:
	D = Fn2443(m, S)
	a = m.M
	if D == 0 {
		T = yA
		U = S
		V = S
		W = hZ
		X = 0
		goto e
	}
	yF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < yF {
		goto er
	}
	yG = yF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = yG
	if yG != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
er:
	E = Fn2444(m, D)
	a = m.M
	if E == 0 {
		aD = 523
		aE = D
		aF = S
		goto o
	}
	kz = m.G1
	yH = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[243])))
	TO = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[59])))
	TP = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[244])))
	e = Fn2445(m, E, D, yH, yH, TO, TP)
	a = m.M
	if e == 0 {
		T = 523
		U = E
		V = S
		W = hZ
		X = D
		goto e
	}
	if D == S {
		goto iW
	}
	yI = 0
	TQ = m.G1
	TR = m.Env.PyDict_SetItemString(m, e, TQ+96764, S)
	a = m.M
	if !(yI <= TR) {
		kA = 0
		u = 523
		t = E
		v = kA
		w = S
		x = kA
		y = yI
		z = D
		A = e
		B = kA
		goto c
	}
iW:
	yJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < yJ {
		goto es
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = yK
	if yK != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
es:
	kB = 529
	b2 = m.Env.PyDict_New(m)
	a = m.M
	if b2 == 0 {
		aB = kB
		aC = hZ
		goto i
	}
	yL = 0
	yM = m.G1
	TS = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[92])))
	TT = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[72])))
	TU = m.Env.PyDict_SetItem(m, b2, TS, TT)
	a = m.M
	if TU < yL {
		la = yL
		goto aw
	}
	yN = 0
	yO = m.G1
	TV = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[56])))
	TW = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[67])))
	TX = m.Env.PyDict_SetItem(m, b2, TV, TW)
	a = m.M
	if TX < yN {
		la = yN
		goto aw
	}
	kC = 0
	gq = m.G1
	TY = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[245])))
	TZ = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[59])))
	T1 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[5])))
	T2 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[246])))
	b3 = Fn2442(m, gq+804552, kC, TY, TZ, T1, T2)
	a = m.M
	if b3 == kC {
		la = kC
		goto aw
	}
	T3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+76)) = b2
	gr = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gr {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gr + 1
	if gr == 1073741823 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gr
	if gr != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
a0:
	T4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T5 = m.G16
	T6 = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(T6)+uint32(_consts[151])))
	if T4 != T5 {
		goto iX
	}
	T7 = m.Env.PyDict_SetItem(m, e, yP, b3)
	a = m.M
	yQ = T7
iY:
	if 0 <= yQ {
		goto iZ
	}
	h0 = 0
	u = kB
	t = E
	v = h0
	w = h0
	x = b3
	y = h0
	z = D
	A = e
	B = h0
	goto c
iX:
	T8 = m.Env.PyObject_SetItem(m, e, yP, b3)
	a = m.M
	yQ = T8
	goto iY
iZ:
	yR = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < yR {
		goto et
	}
	yS = yR + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = yS
	if yS != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
et:
	h1 = 532
	b4 = m.Env.PyDict_New(m)
	a = m.M
	if b4 == 0 {
		aS = h1
		goto n
	}
	yT = 0
	yU = m.G1
	T9 = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[56])))
	Ua = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[72])))
	Ub = m.Env.PyDict_SetItem(m, b4, T9, Ua)
	a = m.M
	if Ub < yT {
		aU = h1
		aV = E
		aW = b4
		aX = yT
		aY = D
		aZ = e
		goto l
	}
	kD = 0
	gs = m.G1
	Uc = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[247])))
	Ud = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[59])))
	Ue = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[5])))
	Uf = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[248])))
	b5 = Fn2442(m, gs+804568, kD, Uc, Ud, Ue, Uf)
	a = m.M
	if b5 == kD {
		aU = h1
		aV = E
		aW = b4
		aX = kD
		aY = D
		aZ = e
		goto l
	}
	Ug = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+76)) = b4
	gt = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gt {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = gt + 1
	if gt == 1073741823 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = gt
	if gt != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
a1:
	Uh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Ui = m.G16
	Uj = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(Uj)+uint32(_consts[75])))
	if Uh != Ui {
		goto i0
	}
	Uk = m.Env.PyDict_SetItem(m, e, yV, b5)
	a = m.M
	yW = Uk
i1:
	yX = 0
	if yX <= yW {
		goto i2
	}
	n = h1
	o = E
	p = b5
	q = yX
	r = D
	s = e
	goto b
eu:
	k3 = BE
	k4 = E
	k5 = 0
	k6 = D
	k7 = e
	k8 = BF
	goto c5
n:
	BE = aS
	BF = 0
	goto eu
i0:
	Ul = m.Env.PyObject_SetItem(m, e, yV, b5)
	a = m.M
	yW = Ul
	goto i1
i2:
	yY = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < yY {
		goto ev
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = yZ
	if yZ != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
ev:
	kE = 535
	c2 = m.Env.PyDict_New(m)
	a = m.M
	if c2 == 0 {
		aS = kE
		goto n
	}
	y0 = 0
	y1 = m.G1
	Um = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[56])))
	Un = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[57])))
	Uo = m.Env.PyDict_SetItem(m, c2, Um, Un)
	a = m.M
	if Uo < y0 {
		BD = y0
		goto ew
	}
	kF = 0
	gu = m.G1
	Up = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[249])))
	Uq = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[59])))
	Ur = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[5])))
	Us = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[250])))
	b6 = Fn2442(m, gu+804584, kF, Up, Uq, Ur, Us)
	a = m.M
	if b6 == kF {
		BD = kF
		goto ew
	}
	Ut = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+76)) = c2
	gv = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < gv {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = gv + 1
	if gv == 1073741823 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = gv
	if gv != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
a2:
	Uu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Uv = m.G16
	Uw = m.G1
	y2 = *(*int32)(unsafe.Add(a, uint32(Uw)+uint32(_consts[101])))
	if Uu != Uv {
		goto i3
	}
	Ux = m.Env.PyDict_SetItem(m, e, y2, b6)
	a = m.M
	y3 = Ux
i4:
	if 0 <= y3 {
		goto i5
	}
	h2 = 0
	u = kE
	t = E
	v = h2
	w = h2
	x = b6
	y = h2
	z = D
	A = e
	B = h2
	goto c
ew:
	n = kE
	o = E
	p = c2
	q = BD
	r = D
	s = e
	goto b
i3:
	Uy = m.Env.PyObject_SetItem(m, e, y2, b6)
	a = m.M
	y3 = Uy
	goto i4
i5:
	y4 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < y4 {
		goto ex
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = y5
	if y5 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ex:
	gw = 538
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP == 0 {
		aS = gw
		goto n
	}
	y6 = 0
	y7 = m.G1
	Uz = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[65])))
	UA = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[66])))
	UB = m.Env.PyDict_SetItem(m, aP, Uz, UA)
	a = m.M
	if UB < y6 {
		aU = gw
		aV = E
		aW = aP
		aX = y6
		aY = D
		aZ = e
		goto l
	}
	y8 = 0
	y9 = m.G1
	UC = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[56])))
	UD = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[67])))
	UE = m.Env.PyDict_SetItem(m, aP, UC, UD)
	a = m.M
	if UE < y8 {
		aU = gw
		aV = E
		aW = aP
		aX = y8
		aY = D
		aZ = e
		goto l
	}
	kG = 0
	gx = m.G1
	UF = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[251])))
	UG = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[59])))
	UH = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[5])))
	UI = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[252])))
	bb = Fn2442(m, gx+804600, kG, UF, UG, UH, UI)
	a = m.M
	if bb == kG {
		aU = gw
		aV = E
		aW = aP
		aX = kG
		aY = D
		aZ = e
		goto l
	}
	UJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	UK = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(UK)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(bb)+64)) = kH
	za = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < za {
		goto i6
	}
	*(*int32)(unsafe.Add(a, uint32(kH))) = za + 1
i6:
	*(*int32)(unsafe.Add(a, uint32(bb)+76)) = aP
	gy = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gy {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = gy + 1
	if gy == 1073741823 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = gy
	if gy != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a3:
	UL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	UM = m.G16
	UN = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(UN)+uint32(_consts[71])))
	if UL != UM {
		goto i7
	}
	UO = m.Env.PyDict_SetItem(m, e, zb, bb)
	a = m.M
	zc = UO
i8:
	zd = 0
	if zd <= zc {
		goto i9
	}
	n = gw
	o = E
	p = bb
	q = zd
	r = D
	s = e
	goto b
i7:
	UP = m.Env.PyObject_SetItem(m, e, zb, bb)
	a = m.M
	zc = UP
	goto i8
i9:
	ze = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ze {
		goto ey
	}
	zf = ze + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = zf
	if zf != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ey:
	kI = 541
	b7 = m.Env.PyDict_New(m)
	a = m.M
	if b7 == 0 {
		aS = kI
		goto n
	}
	zg = 0
	zh = m.G1
	UQ = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[76])))
	UR = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[77])))
	US = m.Env.PyDict_SetItem(m, b7, UQ, UR)
	a = m.M
	if US < zg {
		k2 = zg
		goto a4
	}
	zi = 0
	zj = m.G1
	UT = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[56])))
	UU = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[67])))
	UV = m.Env.PyDict_SetItem(m, b7, UT, UU)
	a = m.M
	if UV < zi {
		k2 = zi
		goto a4
	}
	kJ = 0
	gz = m.G1
	UW = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[253])))
	UX = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[59])))
	UY = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[5])))
	UZ = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[254])))
	b8 = Fn2442(m, gz+804616, kJ, UW, UX, UY, UZ)
	a = m.M
	if b8 == kJ {
		k2 = kJ
		goto a4
	}
	U0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+76)) = b7
	gA = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gA {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = gA + 1
	if gA == 1073741823 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = gA
	if gA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
a5:
	U1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U2 = m.G16
	U3 = m.G1
	zk = *(*int32)(unsafe.Add(a, uint32(U3)+uint32(_consts[80])))
	if U1 != U2 {
		goto ja
	}
	U4 = m.Env.PyDict_SetItem(m, e, zk, b8)
	a = m.M
	zl = U4
jb:
	if 0 <= zl {
		goto jc
	}
	h3 = 0
	u = kI
	t = E
	v = h3
	w = h3
	x = b8
	y = h3
	z = D
	A = e
	B = h3
	goto c
a4:
	n = kI
	o = E
	p = b7
	q = k2
	r = D
	s = e
	goto b
ja:
	U5 = m.Env.PyObject_SetItem(m, e, zk, b8)
	a = m.M
	zl = U5
	goto jb
jc:
	zm = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < zm {
		goto ez
	}
	zn = zm + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = zn
	if zn != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ez:
	ex = 544
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		aS = ex
		goto n
	}
	zo = 0
	zp = m.G1
	U6 = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[53])))
	U7 = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[54])))
	U8 = m.Env.PyDict_SetItem(m, ay, U6, U7)
	a = m.M
	if U8 < zo {
		aU = ex
		aV = E
		aW = ay
		aX = zo
		aY = D
		aZ = e
		goto l
	}
	zq = 0
	zr = m.G1
	U9 = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[55])))
	Va = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[81])))
	Vb = m.Env.PyDict_SetItem(m, ay, U9, Va)
	a = m.M
	if Vb < zq {
		aU = ex
		aV = E
		aW = ay
		aX = zq
		aY = D
		aZ = e
		goto l
	}
	zs = m.G1
	Vc = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[56])))
	Vd = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[67])))
	Ve = m.Env.PyDict_SetItem(m, ay, Vc, Vd)
	a = m.M
	if Ve < 0 {
		aB = ex
		aC = ay
		goto i
	}
	gB = m.G1
	zt = 0
	Vf = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[255])))
	Vg = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[59])))
	Vh = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[5])))
	Vi = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[256])))
	b9 = Fn2442(m, gB+804632, zt, Vf, Vg, Vh, Vi)
	a = m.M
	if b9 == zt {
		aB = ex
		aC = ay
		goto i
	}
	Vj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+76)) = ay
	gC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gC {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gC + 1
	if gC == 1073741823 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gC
	if gC != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a6:
	Vk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Vl = m.G16
	Vm = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(Vm)+uint32(_consts[84])))
	if Vk != Vl {
		goto jd
	}
	Vn = m.Env.PyDict_SetItem(m, e, zu, b9)
	a = m.M
	zv = Vn
je:
	zw = 0
	if zw <= zv {
		goto jf
	}
	n = ex
	o = E
	p = b9
	q = zw
	r = D
	s = e
	goto b
jd:
	Vo = m.Env.PyObject_SetItem(m, e, zu, b9)
	a = m.M
	zv = Vo
	goto je
jf:
	zx = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < zx {
		goto eA
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = zy
	if zy != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
eA:
	kK = 547
	aQ = m.Env.PyDict_New(m)
	a = m.M
	if aQ == 0 {
		aS = kK
		goto n
	}
	zz = 0
	zA = m.G1
	Vp = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[85])))
	Vq = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[54])))
	Vr = m.Env.PyDict_SetItem(m, aQ, Vp, Vq)
	a = m.M
	if Vr < zz {
		gV = zz
		goto z
	}
	zB = 0
	zC = m.G1
	Vs = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[76])))
	Vt = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[86])))
	Vu = m.Env.PyDict_SetItem(m, aQ, Vs, Vt)
	a = m.M
	if Vu < zB {
		gV = zB
		goto z
	}
	zD = 0
	zE = m.G1
	Vv = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[87])))
	Vw = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[66])))
	Vx = m.Env.PyDict_SetItem(m, aQ, Vv, Vw)
	a = m.M
	if Vx < zD {
		gV = zD
		goto z
	}
	zF = 0
	zG = m.G1
	Vy = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[56])))
	Vz = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[67])))
	VA = m.Env.PyDict_SetItem(m, aQ, Vy, Vz)
	a = m.M
	if VA < zF {
		gV = zF
		goto z
	}
	kL = 0
	gD = m.G1
	VB = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[257])))
	VC = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[59])))
	VD = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[5])))
	VE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[258])))
	bc = Fn2442(m, gD+804648, kL, VB, VC, VD, VE)
	a = m.M
	if bc == kL {
		gV = kL
		goto z
	}
	VF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	VG = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(VG)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(bc)+64)) = kM
	zH = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < zH {
		goto jg
	}
	*(*int32)(unsafe.Add(a, uint32(kM))) = zH + 1
jg:
	*(*int32)(unsafe.Add(a, uint32(bc)+76)) = aQ
	gE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gE {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gE + 1
	if gE == 1073741823 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gE
	if gE != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a7:
	VH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	VI = m.G16
	VJ = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(VJ)+uint32(_consts[91])))
	if VH != VI {
		goto jh
	}
	VK = m.Env.PyDict_SetItem(m, e, zI, bc)
	a = m.M
	zJ = VK
ji:
	if 0 <= zJ {
		goto jj
	}
	h4 = 0
	u = kK
	t = E
	v = h4
	w = h4
	x = bc
	y = h4
	z = D
	A = e
	B = h4
	goto c
z:
	n = kK
	o = E
	p = aQ
	q = gV
	r = D
	s = e
	goto b
jh:
	VL = m.Env.PyObject_SetItem(m, e, zI, bc)
	a = m.M
	zJ = VL
	goto ji
jj:
	zK = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < zK {
		goto eB
	}
	zL = zK + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = zL
	if zL != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
eB:
	ey = 555
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		aS = ey
		goto n
	}
	zM = m.G1
	VM = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[92])))
	VN = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[72])))
	VO = m.Env.PyDict_SetItem(m, az, VM, VN)
	a = m.M
	if VO < 0 {
		aB = ey
		aC = az
		goto i
	}
	zN = m.G1
	VP = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[76])))
	VQ = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[86])))
	VR = m.Env.PyDict_SetItem(m, az, VP, VQ)
	a = m.M
	if VR < 0 {
		aB = ey
		aC = az
		goto i
	}
	zO = m.G1
	VS = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[56])))
	VT = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[67])))
	VU = m.Env.PyDict_SetItem(m, az, VS, VT)
	a = m.M
	if VU < 0 {
		aB = ey
		aC = az
		goto i
	}
	gF = m.G1
	zP = 0
	VV = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[259])))
	VW = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[59])))
	VX = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[5])))
	VY = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[260])))
	bd = Fn2442(m, gF+804664, zP, VV, VW, VX, VY)
	a = m.M
	if bd == zP {
		aB = ey
		aC = az
		goto i
	}
	VZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	V0 = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(V0)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(bd)+64)) = kN
	zQ = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < zQ {
		goto jk
	}
	*(*int32)(unsafe.Add(a, uint32(kN))) = zQ + 1
jk:
	*(*int32)(unsafe.Add(a, uint32(bd)+76)) = az
	gG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gG {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gG + 1
	if gG == 1073741823 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gG
	if gG != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a8:
	V1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V2 = m.G16
	V3 = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(V3)+uint32(_consts[95])))
	if V1 != V2 {
		goto jl
	}
	V4 = m.Env.PyDict_SetItem(m, e, zR, bd)
	a = m.M
	zS = V4
jm:
	zT = 0
	if zT <= zS {
		goto jn
	}
	n = ey
	o = E
	p = bd
	q = zT
	r = D
	s = e
	goto b
jl:
	V5 = m.Env.PyObject_SetItem(m, e, zR, bd)
	a = m.M
	zS = V5
	goto jm
jn:
	zU = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < zU {
		goto eC
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = zV
	if zV != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
eC:
	kO = 562
	ca = m.Env.PyDict_New(m)
	a = m.M
	if ca == 0 {
		aS = kO
		goto n
	}
	zW = 0
	zX = m.G1
	V6 = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[85])))
	V7 = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[54])))
	V8 = m.Env.PyDict_SetItem(m, ca, V6, V7)
	a = m.M
	if V8 < zW {
		k1 = zW
		goto a9
	}
	zY = 0
	zZ = m.G1
	V9 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[56])))
	Wa = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[67])))
	Wb = m.Env.PyDict_SetItem(m, ca, V9, Wa)
	a = m.M
	if Wb < zY {
		k1 = zY
		goto a9
	}
	kP = 0
	gH = m.G1
	Wc = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[261])))
	Wd = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[59])))
	We = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[5])))
	Wf = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[262])))
	cb = Fn2442(m, gH+804680, kP, Wc, Wd, We, Wf)
	a = m.M
	if cb == kP {
		k1 = kP
		goto a9
	}
	Wg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+76)) = ca
	gI = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gI {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = gI + 1
	if gI == 1073741823 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = gI
	if gI != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ba:
	Wh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Wi = m.G16
	Wj = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(Wj)+uint32(_consts[98])))
	if Wh != Wi {
		goto jo
	}
	Wk = m.Env.PyDict_SetItem(m, e, z0, cb)
	a = m.M
	z1 = Wk
jp:
	if 0 <= z1 {
		goto jq
	}
	h5 = 0
	u = kO
	t = E
	v = h5
	w = h5
	x = cb
	y = h5
	z = D
	A = e
	B = h5
	goto c
a9:
	n = kO
	o = E
	p = ca
	q = k1
	r = D
	s = e
	goto b
jo:
	Wl = m.Env.PyObject_SetItem(m, e, z0, cb)
	a = m.M
	z1 = Wl
	goto jp
jq:
	z2 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < z2 {
		goto eD
	}
	z3 = z2 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = z3
	if z3 != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
eD:
	ez = 565
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		aS = ez
		goto n
	}
	z4 = m.G1
	Wm = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[102])))
	Wn = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[103])))
	Wo = m.Env.PyDict_SetItem(m, aA, Wm, Wn)
	a = m.M
	if Wo < 0 {
		aB = ez
		aC = aA
		goto i
	}
	z5 = m.G1
	Wp = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[104])))
	Wq = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[105])))
	Wr = m.Env.PyDict_SetItem(m, aA, Wp, Wq)
	a = m.M
	if Wr < 0 {
		aB = ez
		aC = aA
		goto i
	}
	z6 = m.G1
	Ws = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[56])))
	Wt = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[67])))
	Wu = m.Env.PyDict_SetItem(m, aA, Ws, Wt)
	a = m.M
	if Wu < 0 {
		aB = ez
		aC = aA
		goto i
	}
	gJ = m.G1
	z7 = 0
	Wv = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[263])))
	Ww = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[59])))
	Wx = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[5])))
	Wy = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[264])))
	be = Fn2442(m, gJ+804696, z7, Wv, Ww, Wx, Wy)
	a = m.M
	if be == z7 {
		aB = ez
		aC = aA
		goto i
	}
	Wz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	WA = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(WA)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(be)+64)) = kQ
	z8 = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < z8 {
		goto jr
	}
	*(*int32)(unsafe.Add(a, uint32(kQ))) = z8 + 1
jr:
	*(*int32)(unsafe.Add(a, uint32(be)+76)) = aA
	gK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gK {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = gK + 1
	if gK == 1073741823 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = gK
	if gK != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bb:
	WB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	WC = m.G16
	WD = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(WD)+uint32(_consts[108])))
	if WB != WC {
		goto js
	}
	WE = m.Env.PyDict_SetItem(m, e, z9, be)
	a = m.M
	Aa = WE
jt:
	Ab = 0
	if Ab <= Aa {
		goto ju
	}
	n = ez
	o = E
	p = be
	q = Ab
	r = D
	s = e
	goto b
js:
	WF = m.Env.PyObject_SetItem(m, e, z9, be)
	a = m.M
	Aa = WF
	goto jt
ju:
	Ac = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Ac {
		goto eE
	}
	Ad = Ac + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = Ad
	if Ad != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
eE:
	kR = 572
	aH = m.Env.PyDict_New(m)
	a = m.M
	if aH == 0 {
		aS = kR
		goto n
	}
	Ae = 0
	Af = m.G1
	WG = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[109])))
	WH = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[110])))
	WI = m.Env.PyDict_SetItem(m, aH, WG, WH)
	a = m.M
	if WI < Ae {
		eF = Ae
		goto u
	}
	Ag = 0
	Ah = m.G1
	WJ = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[76])))
	WK = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[86])))
	WL = m.Env.PyDict_SetItem(m, aH, WJ, WK)
	a = m.M
	if WL < Ag {
		eF = Ag
		goto u
	}
	Ai = 0
	Aj = m.G1
	WM = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[87])))
	WN = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[66])))
	WO = m.Env.PyDict_SetItem(m, aH, WM, WN)
	a = m.M
	if WO < Ai {
		eF = Ai
		goto u
	}
	Ak = 0
	Al = m.G1
	WP = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[111])))
	WQ = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[57])))
	WR = m.Env.PyDict_SetItem(m, aH, WP, WQ)
	a = m.M
	if WR < Ak {
		eF = Ak
		goto u
	}
	Am = 0
	An = m.G1
	WS = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[56])))
	WT = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[67])))
	WU = m.Env.PyDict_SetItem(m, aH, WS, WT)
	a = m.M
	if WU < Am {
		eF = Am
		goto u
	}
	kS = 0
	gL = m.G1
	WV = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[265])))
	WW = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[59])))
	WX = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[5])))
	WY = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[266])))
	bf = Fn2442(m, gL+804712, kS, WV, WW, WX, WY)
	a = m.M
	if bf == kS {
		eF = kS
		goto u
	}
	WZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	W0 = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(W0)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(bf)+64)) = kT
	Ao = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < Ao {
		goto jv
	}
	*(*int32)(unsafe.Add(a, uint32(kT))) = Ao + 1
jv:
	*(*int32)(unsafe.Add(a, uint32(bf)+76)) = aH
	gM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gM {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = gM + 1
	if gM == 1073741823 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = gM
	if gM != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bc:
	W1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W2 = m.G16
	W3 = m.G1
	Ap = *(*int32)(unsafe.Add(a, uint32(W3)+uint32(_consts[115])))
	if W1 != W2 {
		goto jw
	}
	W4 = m.Env.PyDict_SetItem(m, e, Ap, bf)
	a = m.M
	Aq = W4
jx:
	if 0 <= Aq {
		goto jy
	}
	h6 = 0
	u = kR
	t = E
	v = h6
	w = h6
	x = bf
	y = h6
	z = D
	A = e
	B = h6
	goto c
u:
	n = kR
	o = E
	p = aH
	q = eF
	r = D
	s = e
	goto b
jw:
	W5 = m.Env.PyObject_SetItem(m, e, Ap, bf)
	a = m.M
	Aq = W5
	goto jx
jy:
	Ar = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < Ar {
		goto eF
	}
	As = Ar + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = As
	if As != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
eF:
	h7 = 581
	cc = m.Env.PyDict_New(m)
	a = m.M
	if cc == 0 {
		aS = h7
		goto n
	}
	At = m.G1
	W6 = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[56])))
	W7 = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[54])))
	W8 = m.Env.PyDict_SetItem(m, cc, W6, W7)
	a = m.M
	if W8 < 0 {
		aB = h7
		aC = cc
		goto i
	}
	gN = m.G1
	Au = 0
	W9 = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[267])))
	Xa = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[59])))
	Xb = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[5])))
	Xc = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[268])))
	cd = Fn2442(m, gN+804728, Au, W9, Xa, Xb, Xc)
	a = m.M
	if cd == Au {
		aB = h7
		aC = cc
		goto i
	}
	Xd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+76)) = cc
	gO = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gO {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = gO + 1
	if gO == 1073741823 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = gO
	if gO != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bd:
	Xe = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Xf = m.G16
	Xg = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(Xg)+uint32(_consts[170])))
	if Xe != Xf {
		goto jz
	}
	Xh = m.Env.PyDict_SetItem(m, e, Av, cd)
	a = m.M
	Aw = Xh
jA:
	Ax = 0
	if Ax <= Aw {
		goto jB
	}
	n = h7
	o = E
	p = cd
	q = Ax
	r = D
	s = e
	goto b
jz:
	Xi = m.Env.PyObject_SetItem(m, e, Av, cd)
	a = m.M
	Aw = Xi
	goto jA
jB:
	Ay = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < Ay {
		goto eG
	}
	Az = Ay + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = Az
	if Az != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
eG:
	Xj = m.G1
	Xk = *(*int32)(unsafe.Add(a, uint32(Xj)+uint32(_consts[243])))
	dO = Fn2446(m, E, Xk, D, e)
	a = m.M
	if dO == 0 {
		BE = 523
		BF = 0
		goto eu
	}
	Xl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dO)
	a = m.M
	AA = 0
	AB = m.G1
	Xm = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[5])))
	Xn = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[243])))
	Xo = m.Env.PyDict_SetItem(m, Xm, Xn, dO)
	a = m.M
	if !(AA <= Xo) {
		n = 523
		o = E
		p = dO
		q = AA
		r = D
		s = e
		goto b
	}
	AC = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < AC {
		goto eH
	}
	AD = AC + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = AD
	if AD != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
eH:
	AE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < AE {
		goto eI
	}
	AF = AE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = AF
	if AF != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
eI:
	AG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < AG {
		goto eJ
	}
	AH = AG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = AH
	if AH != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
eJ:
	AI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < AI {
		goto eK
	}
	AJ = AI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = AJ
	if AJ != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
eK:
	kU = m.G1
	Xp = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[5])))
	Xq = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[269])))
	Xr = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[11])))
	Xs = m.Env.PyDict_SetItem(m, Xp, Xq, Xr)
	a = m.M
	if !(0 <= Xs) {
		g = 1
		h = 585
		goto a
	}
	kV = m.G1
	Xt = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[5])))
	Xu = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[270])))
	Xv = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[11])))
	Xw = m.Env.PyDict_SetItem(m, Xt, Xu, Xv)
	a = m.M
	if !(0 <= Xw) {
		g = 1
		h = 586
		goto a
	}
	Xx = m.G1
	Xy = *(*int32)(unsafe.Add(a, uint32(Xx)+uint32(_consts[72])))
	bg = Fn2439(m, Xy)
	a = m.M
	if bg == 0 {
		g = 1
		h = 587
		goto a
	}
	h8 = 0
	Xz = m.G1
	XA = *(*int32)(unsafe.Add(a, uint32(Xz)+uint32(_consts[270])))
	ce = Fn2439(m, XA)
	a = m.M
	if ce == 0 {
		lL = 588
		lM = h8
		lN = bg
		lO = 0
		goto bF
	}
	XB = m.G1
	XC = *(*int32)(unsafe.Add(a, uint32(XB)+uint32(_consts[269])))
	c3 = Fn2439(m, XC)
	a = m.M
	if c3 == 0 {
		lL = 589
		lM = h8
		lN = bg
		lO = ce
		goto bF
	}
	XD = m.G1
	XE = *(*int32)(unsafe.Add(a, uint32(XD)+uint32(_consts[143])))
	dP = Fn2439(m, XE)
	a = m.M
	if dP == 0 {
		Cl = 591
		Cm = c3
		Cn = h8
		Co = bg
		Cp = ce
		goto bK
	}
	XF = m.G1
	XG = *(*int32)(unsafe.Add(a, uint32(XF)+uint32(_consts[202])))
	eA = Fn2439(m, XG)
	a = m.M
	if eA == 0 {
		dR = 592
		dS = 0
		dT = c3
		dU = h8
		dV = bg
		dW = dP
		dX = ce
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dP
	XH = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = XH
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ce
	kW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kW
	XI = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(XI)+uint32(_consts[271])))
	if dQ == kW {
		AX = c3
		AY = eA
		AZ = bg
		A0 = dP
		A1 = ce
		goto jC
	}
	AK = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < AK {
		goto jD
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = AK + 1
jD:
	eB = m.Env.PyObject_Vectorcall(m, bg, b+80|4, int32(-2147483648), dQ)
	a = m.M
	AL = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < AL {
		goto eL
	}
	AM = AL + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = AM
	if AM != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
eL:
	AN = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < AN {
		goto eM
	}
	AO = AN + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = AO
	if AO != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
eM:
	AP = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < AP {
		goto eN
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = AQ
	if AQ != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
eN:
	AR = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < AR {
		goto eO
	}
	AS = AR + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = AS
	if AS != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
eO:
	AT = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < AT {
		goto eP
	}
	AU = AT + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = AU
	if AU != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
eP:
	AV = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < AV {
		goto eQ
	}
	AW = AV + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = AW
	if AW != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
eQ:
	if eB != 0 {
		goto jE
	}
	gP = 0
	AX = gP
	AY = gP
	AZ = gP
	A0 = gP
	A1 = gP
jC:
	lU = 587
	lV = 0
	lW = AX
	lX = AY
	lY = kW
	lZ = AZ
	l1 = A0
	l2 = A1
	goto fw
jE:
	A2 = 0
	A3 = m.G1
	XJ = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[5])))
	XK = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[272])))
	XL = m.Env.PyDict_SetItem(m, XJ, XK, eB)
	a = m.M
	if !(A2 <= XL) {
		aD = 587
		aE = eB
		aF = A2
		goto o
	}
	A4 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < A4 {
		goto eR
	}
	A5 = A4 + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = A5
	if A5 != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
eR:
	XM = m.G1
	XN = *(*int32)(unsafe.Add(a, uint32(XM)+uint32(_consts[243])))
	eC = Fn2439(m, XN)
	a = m.M
	if eC == 0 {
		goto eS
	}
	XO = m.G1
	XP = *(*int32)(unsafe.Add(a, uint32(XO)+uint32(_consts[272])))
	gQ = Fn2439(m, XP)
	a = m.M
	if gQ != 0 {
		goto jF
	}
	Bk = 594
	Bl = eC
	Bm = 0
jG:
	Bn = 0
	ho = Bk
	hp = Bl
	hq = Bn
	hr = Bn
	hs = Bm
	goto bo
eS:
	g = 1
	h = 594
	goto a
jH:
	Bo = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < Bo {
		goto eT
	}
	Bp = Bo + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = Bp
	if Bp != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
eT:
	cf = m.Env.PyDict_New(m)
	a = m.M
	if cf != 0 {
		goto jI
	}
	g = 1
	h = 608
	goto a
jF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gQ
	eD = Fn2440(m, eC, b+84, -2147483647)
	a = m.M
	A6 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < A6 {
		goto eU
	}
	A7 = A6 + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = A7
	if A7 != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
eU:
	A8 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < A8 {
		goto eV
	}
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = A9
	if A9 != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
eV:
	if eD == 0 {
		goto eS
	}
	Ba = 0
	Bb = m.G1
	XQ = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[5])))
	XR = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[273])))
	XS = m.Env.PyDict_SetItem(m, XQ, XR, eD)
	a = m.M
	if !(Ba <= XS) {
		aD = 594
		aE = eD
		aF = Ba
		goto o
	}
	Bc = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < Bc {
		goto eW
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = Bd
	if Bd != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
eW:
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == 0 {
		g = 1
		h = 597
		goto a
	}
	Be = 0
	kX = 597
	Bf = m.G1
	XT = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[206])))
	XU = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[164])))
	XV = m.Env.PyDict_SetItem(m, aR, XT, XU)
	a = m.M
	if XV < Be {
		aD = kX
		aE = aR
		aF = Be
		goto o
	}
	Bg = 0
	Bh = m.G1
	XW = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[56])))
	XX = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[54])))
	XY = m.Env.PyDict_SetItem(m, aR, XW, XX)
	a = m.M
	if XY < Bg {
		aD = kX
		aE = aR
		aF = Bg
		goto o
	}
	kY = 0
	gR = m.G1
	XZ = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[274])))
	X0 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[59])))
	X1 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[5])))
	X2 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[275])))
	c4 = Fn2442(m, gR+804744, kY, XZ, X0, X1, X2)
	a = m.M
	if c4 == kY {
		aD = kX
		aE = aR
		aF = kY
		goto o
	}
	X3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+76)) = aR
	gS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gS {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = gS + 1
	if gS == 1073741823 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = gS
	if gS != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
be:
	Bi = 0
	Bj = m.G1
	X4 = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[5])))
	X5 = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[274])))
	X6 = m.Env.PyDict_SetItem(m, X4, X5, c4)
	a = m.M
	if Bi <= X6 {
		goto jH
	}
	Bk = 597
	Bl = c4
	Bm = Bi
	goto jG
jI:
	Bq = 0
	Br = m.G1
	X7 = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[207])))
	X8 = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[164])))
	X9 = m.Env.PyDict_SetItem(m, cf, X7, X8)
	a = m.M
	if X9 < Bq {
		k0 = Bq
		goto bf
	}
	Bs = 0
	Bt = m.G1
	Ya = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[56])))
	Yb = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[54])))
	Yc = m.Env.PyDict_SetItem(m, cf, Ya, Yb)
	a = m.M
	if Yc < Bs {
		k0 = Bs
		goto bf
	}
	kZ = 0
	gT = m.G1
	Yd = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[276])))
	Ye = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[59])))
	Yf = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[5])))
	Yg = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[277])))
	c5 = Fn2442(m, gT+804760, kZ, Yd, Ye, Yf, Yg)
	a = m.M
	if c5 == kZ {
		k0 = kZ
		goto bf
	}
	Yh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+76)) = cf
	gU = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gU {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = gU + 1
	if gU == 1073741823 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = gU
	if gU != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bg:
	Bu = 0
	Bv = m.G1
	Yi = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[5])))
	Yj = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[276])))
	Yk = m.Env.PyDict_SetItem(m, Yi, Yj, c5)
	a = m.M
	if Bu <= Yk {
		goto jJ
	}
	aD = 608
	aE = c5
	aF = Bu
	goto o
bf:
	BC = 0
	ho = 608
	hp = cf
	hq = BC
	hr = BC
	hs = k0
	goto bo
jJ:
	Bw = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < Bw {
		goto eX
	}
	Bx = Bw + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = Bx
	if Bx != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
eX:
	eE = m.Env.PyDict_New(m)
	a = m.M
	if eE == 0 {
		goto j
	}
	By = 0
	Bz = m.G1
	Yl = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[5])))
	Ym = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[278])))
	Yn = m.Env.PyDict_SetItem(m, Yl, Ym, eE)
	a = m.M
	if !(By <= Yn) {
		aD = 1
		aE = eE
		aF = By
		goto o
	}
	BA = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < BA {
		goto r
	}
	BB = BA + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = BB
	if BB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
	goto r
e2:
	Yv = m.Env.PyErr_Occurred(m)
	a = m.M
	if Yv != 0 {
		goto r
	}
	Yw = m.G1
	Yx = m.G3
	Yy = *(*int32)(unsafe.Add(a, uint32(Yx)))
	m.Env.PyErr_SetString(m, Yy, Yw+50491)
	a = m.M
	goto r
e4:
	CT = 0
	goto e5
}
func Fn3175(m *base.Module, l0 int32) int32 {
	a := m.M
	var cI, ng, h, nh, dH, ni, nj, nk, dI, dJ, cJ, cY, dK, dL, dM, dN int32
	var dO, dP, cZ, nl, nm, nn, no, c0, dQ, c1, dR, np, dS, c2, nq, dT int32
	var nr, dU, dV, dW, dX, dY, dZ, d0, c3, n, bC, d1, d2, c4, ns, nt int32
	var aK, cK, C, nu, nv, d3, d4, nw, d5, d6, c5, bD, nx, ny, c6, cL int32
	var c7, c8, cM, cN, c9, da, cO, db, nz, nA, d7, d8, cP, nB, cQ, d9 int32
	var ea, nC, eb, ec, dc, cR, ed, ee, ef, dd, de, eg, eh, ei, ej, ek int32
	var df, el, nD, nE, nF, em, cS, nG, en, eo, nH, ep, nI, nJ, eq, bE int32
	var er, es, et, eu, nK, nL, ev, nM, nN, dg, nO, ew, nP, nQ, nR, dh int32
	var nS, nT, nU, nV, di, nW, nX, ex, nY, nZ, n0, n1, n2, n3, n4, n5 int32
	var n6, n7, n8, n9, g, oa, i, ob, oc, od, oe, of, og, oh, oi, oj int32
	var ok, ol, om, on, oo, op, oq, or, os, ot, ou, ov, ow, ox, oy, oz int32
	var oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, aL, dj, ey, oK, oL, oM int32
	var ez, eA, eB, oN, oO, o, eC, oP, oQ, aM, eD, oR, oS, oT, eE, eF int32
	var eG, eH, eI, bF, oU, oV, oW, oX, D, oY, eJ, oZ, o0, o1, eK, eL int32
	var eM, bG, o2, o3, o4, o5, E, o6, eN, o7, o8, o9, eO, eP, eQ, bH int32
	var pa, pb, pc, pd, F, pe, eR, pf, pg, ph, eS, eT, eU, bI, pi, pj int32
	var pk, pl, G, pm, eV, pn, po, pp, eW, eX, eY, bJ, pq, pr, ps, pt int32
	var H, pu, eZ, pv, pw, px, e0, e1, e2, bK, py, pz, pA, pB, I, pC int32
	var e3, pD, pE, pF, e4, e5, e6, bL, pG, pH, pI, pJ, J, pK, e7, pL int32
	var pM, pN, e8, e9, fa, bM, pO, pP, pQ, pR, K, pS, fb, pT, pU, pV int32
	var fc, fd, fe, bN, pW, pX, pY, pZ, L, p0, ff, p1, p2, p3, fg, fh int32
	var fi, bO, p4, p5, p6, p7, N, p8, fj, p9, qa, qb, fk, fl, fm, bP int32
	var qc, qd, qe, qf, O, qg, fn, qh, qi, qj, fo, fp, fq, bQ, qk, ql int32
	var qm, qn, P, qo, fr, qp, qq, qr, fs, ft, fu, bR, qs, qt, qu, qv int32
	var Q, qw, fv, qx, qy, qz, fw, fx, fy, bS, qA, qB, qC, qD, R, qE int32
	var fz, qF, qG, qH, fA, fB, fC, bT, qI, qJ, qK, qL, S, qM, fD, qN int32
	var qO, qP, fE, fF, fG, bU, qQ, qR, qS, qT, T, qU, fH, qV, qW, qX int32
	var fI, fJ, fK, bV, qY, qZ, q0, q1, U, q2, fL, q3, q4, q5, fM, fN int32
	var fO, bW, q6, q7, q8, q9, V, ra, fP, rb, rc, rd, fQ, fR, re, rf int32
	var aN, fS, fT, rg, rh, ri, fU, fV, fW, bX, rj, rk, rl, rm, W, rn int32
	var fX, ro, rp, rq, fY, fZ, f0, bY, rr, rs, rt, ru, X, rv, f1, rw int32
	var rx, ry, f2, f3, f4, bZ, rz, rA, rB, rC, Y, rD, f5, rE, rF, rG int32
	var f6, f7, f8, b0, rH, rI, rJ, rK, Z, rL, f9, rM, rN, rO, ga, gb int32
	var gc, b1, rP, rQ, rR, rS, aa, rT, gd, rU, rV, rW, ge, gf, gg, b2 int32
	var rX, rY, rZ, r0, ab, r1, gh, r2, r3, r4, gi, gj, gk, b3, r5, r6 int32
	var r7, r8, ac, r9, gl, sa, sb, sc, gm, gn, gp, b4, sd, se, sf, sg int32
	var ad, sh, gq, si, sj, sk, gr, gs, gt, b5, sl, sm, sn, so, ae, sp int32
	var gu, sq, sr, ss, gv, gw, gx, b6, st, su, sv, sw, af, sx, gy, sy int32
	var sz, sA, gz, gA, gB, b7, sB, sC, sD, sE, ag, sF, gC, sG, sH, sI int32
	var gD, gE, gF, b8, sJ, sK, sL, sM, ah, sN, gG, sO, sP, sQ, gH, gI int32
	var gJ, b9, sR, sS, sT, sU, ai, sV, gK, sW, sX, sY, gL, gM, gN, ca int32
	var sZ, s0, s1, s2, aj, s3, gO, s4, s5, s6, gP, gQ, gR, cb, s7, s8 int32
	var s9, ta, ak, tb, gS, tc, td, te, gT, gU, gV, cc, tf, tg, th, ti int32
	var al, tj, gW, tk, tl, tm, gX, gY, gZ, cd, tn, to, tp, tq, am, tr int32
	var g0, ts, tt, tu, g1, g2, g3, ce, tv, tw, tx, ty, an, tz, g4, tA int32
	var tB, tC, g5, g6, g7, cf, tD, tE, tF, tG, ao, tH, g8, tI, tJ, tK int32
	var g9, ha, cg, tL, tM, tN, tO, p, tP, tQ, dk, hb, hc, hd, tR, tS int32
	var tT, he, hf, hg, ch, tU, tV, tW, tX, ap, tY, hh, tZ, t0, t1, hi int32
	var hj, dl, t2, t3, t4, j, t5, t6, hk, hl, hm, t7, t8, hn, ho, dm int32
	var hp, ci, t9, ua, ub, uc, q, ud, ue, uf, ug, hq, uh, ui, hr, hs int32
	var ht, dn, hu, cj, uj, uk, ul, um, r, un, uo, up, uq, hv, ur, us int32
	var hw, hx, hy, do, hz, ck, ut, uu, uv, uw, s, ux, uy, uz, uA, hA int32
	var uB, uC, hB, hC, hD, dp, hE, cl, uD, uE, uF, uG, t, uH, uI, uJ int32
	var uK, hF, uL, uM, hG, hH, hI, hJ, hK, uN, uO, aq, uP, hL, uQ, uR int32
	var uS, hM, hN, hO, hP, dq, uT, uU, uV, k, uW, uX, hQ, hR, hS, uY int32
	var uZ, hT, hU, dr, hV, cm, u0, u1, u2, u3, u, u4, u5, u6, u7, hW int32
	var u8, u9, hX, hY, hZ, ds, h0, cn, va, vb, vc, vd, v, ve, vf, vg int32
	var vh, h1, vi, vj, h2, h3, h4, dt, h5, co, vk, vl, vm, vn, w, vo int32
	var vp, vq, vr, h6, vs, vt, h7, h8, h9, du, ia, cp, vu, vv, vw, vx int32
	var x, vy, vz, vA, vB, ib, vC, vD, ic, id, ie, ig, ih, vE, vF, ar int32
	var vG, ii, vH, vI, vJ, ij, ik, il, im, dv, vK, vL, vM, l, vN, vO int32
	var in, io, ip, vP, vQ, iq, ir, dw, is, cq, vR, vS, vT, vU, y, vV int32
	var vW, vX, vY, it, vZ, v0, iu, iv, iw, dx, ix, cr, v1, v2, v3, v4 int32
	var z, v5, v6, v7, v8, iy, v9, wa, iz, iA, iB, dy, iC, cs, wb, wc int32
	var wd, we, A, wf, wg, wh, wi, iD, wj, wk, iE, iF, iG, dz, iH, ct int32
	var wl, wm, wn, wo, B, wp, wq, wr, ws, iI, wt, wu, iJ, iK, iL, iM int32
	var iN, wv, ww, as, wx, iO, wy, wz, wA, iP, iQ, iR, iS, iT, cu, wB int32
	var wC, wD, wE, at, wF, iU, wG, wH, wI, iV, iW, iX, cv, wJ, wK, wL int32
	var wM, au, wN, iY, wO, wP, wQ, iZ, i0, i1, cw, wR, wS, wT, wU, av int32
	var wV, i2, wW, wX, wY, i3, i4, i5, cx, wZ, w0, w1, w2, aw, w3, i6 int32
	var w4, w5, w6, i7, i8, i9, cy, w7, w8, w9, xa, ax, xb, ja, xc, xd int32
	var xe, jb, jc, jd, cz, xf, xg, xh, xi, ay, xj, je, xk, xl, xm, jf int32
	var jg, jh, cA, xn, xo, xp, xq, az, xr, ji, xs, xt, xu, jj, jk, jl int32
	var cB, xv, xw, xx, xy, aA, xz, jm, xA, xB, xC, jn, jo, jp, cC, xD int32
	var xE, xF, xG, aB, xH, jq, xI, xJ, xK, jr, js, jt, cD, xL, xM, xN int32
	var xO, aC, xP, ju, xQ, xR, xS, jv, jw, jx, cE, xT, xU, xV, xW, aD int32
	var xX, jy, xY, xZ, x0, jz, jA, jB, cF, x1, x2, x3, x4, aE, x5, jC int32
	var x6, x7, x8, jD, jE, jF, cG, x9, ya, yb, yc, aF, yd, jG, ye, yf int32
	var yg, jH, jI, jJ, cH, yh, yi, yj, yk, aG, yl, jK, ym, yn, yo, jL int32
	var jM, aO, jN, yp, yq, aP, yr, jO, jP, jQ, ys, dA, dB, yt, aH, yu int32
	var jR, aQ, yv, yw, yx, jS, jT, jU, jV, yy, dC, yz, yA, yB, yC, yD int32
	var jW, jX, cT, cU, cV, yE, yF, yG, cW, jY, jZ, j0, yH, yI, yJ, yK int32
	var yL, aR, j1, j2, yM, yN, yO, j3, j4, yP, yQ, aS, j5, j6, yR, yS int32
	var yT, j7, j8, yU, yV, aT, j9, ka, yW, yX, yY, kb, kc, yZ, y0, aU int32
	var kd, ke, y1, y2, y3, kf, kg, y4, y5, aV, kh, ki, y6, y7, y8, kj int32
	var kk, y9, za, aW, kl, km, zb, zc, zd, kn, ko, ze, zf, aX, kp, kq int32
	var zg, zh, zi, kr, ks, zj, zk, aY, kt, ku, zl, zm, zn, kv, kw, zo int32
	var zp, aZ, kx, ky, zq, zr, zs, kz, kA, zt, zu, a0, kB, kC, zv, zw int32
	var zx, kD, kE, zy, zz, a1, kF, kG, zA, zB, zC, kH, kI, zD, zE, a2 int32
	var kJ, kK, zF, zG, zH, kL, kM, zI, zJ, a3, kN, kO, zK, zL, zM, kP int32
	var kQ, zN, zO, a4, kR, kS, zP, zQ, zR, kT, kU, zS, zT, a5, kV, kW int32
	var zU, zV, zW, kX, kY, zX, zY, a6, kZ, k0, zZ, z0, z1, k1, k2, z2 int32
	var z3, a7, k3, k4, z4, z5, z6, k5, k6, z7, z8, a8, k7, k8, z9, Aa int32
	var Ab, k9, la, Ac, Ad, a9, lb, lc, Ae, Af, Ag, ld, le, Ah, Ai, ba int32
	var lf, lg, Aj, Ak, Al, lh, li, Am, An, bb, lj, lk, Ao, Ap, Aq, ll int32
	var lm, Ar, As, bc, ln, lo, At, Au, Av, lp, lq, Aw, Ax, bd, lr, ls int32
	var Ay, Az, AA, lt, lu, AB, AC, be, lv, lw, AD, AE, AF, lx, ly, AG int32
	var AH, bf, lz, lA, AI, AJ, AK, lB, lC, AL, AM, bg, lD, lE, AN, AO int32
	var AP, lF, lG, AQ, AR, bh, lH, lI, AS, AT, AU, lJ, lK, AV, AW, bi int32
	var lL, lM, AX, AY, AZ, lN, lO, A0, A1, bj, lP, lQ, A2, A3, A4, lR int32
	var lS, A5, A6, bk, lT, lU, A7, A8, A9, lV, lW, Ba, Bb, bl, lX, lY int32
	var Bc, Bd, Be, lZ, l1, Bf, Bg, bm, l2, l3, Bh, Bi, Bj, l4, l5, Bk int32
	var Bl, bn, l6, l7, Bm, Bn, Bo, l8, l9, Bp, Bq, bo, ma, mb, Br, Bs int32
	var Bt, mc, md, Bu, Bv, bp, me, mf, Bw, Bx, By, mg, mh, Bz, BA, bq int32
	var mi, mj, BB, BC, BD, mk, ml, BE, BF, br, mm, mn, BG, BH, BI, mo int32
	var mp, BJ, BK, bs, mq, mr, BL, BM, BN, ms, mt, BO, BP, bt, mu, mv int32
	var BQ, BR, BS, mw, mx, BT, BU, bu, my, mz, BV, BW, BX, mA, mB, BY int32
	var BZ, bv, mC, mD, B0, B1, B2, mE, mF, B3, B4, bw, mG, mH, B5, B6 int32
	var B7, mI, mJ, B8, B9, bx, mK, mL, Ca, Cb, Cc, mM, mN, Cd, Ce, by int32
	var mO, mP, Cf, Cg, Ch, mQ, mR, Ci, Cj, bz, mS, mT, Ck, Cl, Cm, mU int32
	var mV, Cn, Co, bA, mW, mX, Cp, Cq, Cr, mY, mZ, bB, m0, m1, Cs, Ct int32
	var Cu, m2, m3, b, c, d, m4, m5, aI, aJ, m6, m7, m8, Cv, Cw, Cx int32
	var dD, dE, m9, na, e, f, Cy, nb, Cz, CA, dF, nc, cX, CB, nd, ne int32
	var CC, CD, CE, CF, CG, CH, nf, dG int32
	var CI, CJ, CK, CL, CM, CN, CO, CP, CQ, CR, CS int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = np, oY, o6, pe, pm, pu, pC, pK, pS, p0, p8, qg, qo, qw, qE, qM
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qU, q2, ra, rn, rv, rD, rL, rT, r1, r9, sh, sp, sx, sF, sN, sV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = s3, tb, tj, tr, tz, tH, tP, tY, ud, un, ux, uH, uP, u4, ve, vo
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vy, vG, vV, v5, wf, wp, wx, wF, wN, wV, w3, xb, xj, xr, xz, xH
	_, _, _, _, _ = xP, xX, x5, yd, yl
	cI = 0
	ng = m.G0
	h = ng - 288
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+280)) = cI
	*(*int32)(unsafe.Add(a, uint32(h)+276)) = cI
	nh = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[279])))
	if dH == cI {
		goto bA
	}
	if dH == l0 {
		dG = cI
		goto g
	}
	ni = m.G1
	nj = m.G6
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	m.Env.PyErr_SetString(m, nk, ni+121563)
	a = m.M
	dG = -1
g:
	m.G0 = h + 288
	return dG
bA:
	*(*int32)(unsafe.Add(a, uint32(h)+284)) = l0
	dI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dI {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dI + 1
bB:
	dJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[279]))) = l0
	cJ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[280]))) = cJ
	cY = 0
	if cJ != 0 {
		goto bC
	}
	e = cY
	f = 1
b:
	Cy = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(Cy)+uint32(_consts[279])))
	if nb == 0 {
		goto bD
	}
	Cz = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[280])))
	if e^1|base.B2i32(CA == 0) != 0 {
		cX = nb
		goto bE
	}
	dF = m.G1
	Fn3199(m, dF+36419, f, dF+2677)
	a = m.M
	nc = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[279])))
	if nc == 0 {
		goto d
	}
	cX = nc
bE:
	CB = m.G1
	*(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[279]))) = 0
	nd = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < nd {
		goto d
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ne
	if ne != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
d:
	CG = m.G1
	CH = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[279])))
	if CH != 0 {
		goto bF
	}
	nf = -1
bG:
	dG = nf
	goto g
bC:
	dK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < dK {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = dK + 1
bH:
	dL = m.G1
	dM = m.Env.PyImport_AddModuleRef(m, dL+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[281]))) = dM
	if dM == 0 {
		e = cY
		f = 1
		goto b
	}
	dN = m.G1
	dO = m.Env.PyImport_AddModuleRef(m, dN+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[282]))) = dO
	if dO == 0 {
		e = cY
		f = 1
		goto b
	}
	dP = 0
	cZ = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[279])))
	nm = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[281])))
	nn = m.Env.PyObject_SetAttrString(m, nl, cZ+95811, nm)
	a = m.M
	if !(dP <= nn) {
		e = dP
		f = 1
		goto b
	}
	no = m.G7
	c0 = *(*int32)(unsafe.Add(a, uint32(no)))
	if c0&-65536 == 51314688 {
		goto bI
	}
	dQ = 16
	*(*int32)(unsafe.Add(a, uint32(h+32))) = int32(uint32(c0) >> 24)
	*(*int32)(unsafe.Add(a, uint32(h+36))) = int32(uint32(c0)>>(uint(dQ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 64424509443
	c1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = c1 + 36424
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = c1 + 54375
	dR = h + 48
	np = m.Env.PyOS_snprintf(m, dR, int32(200), c1+72655, h+dQ)
	a = m.M
	dS = 1
	c2 = 0
	nq = m.Env.PyErr_WarnEx(m, c2, dR, dS)
	a = m.M
	if nq < c2 {
		e = c2
		f = dS
		goto b
	}
bI:
	dT = 0
	nr = m.G1
	dU = m.Env.PyTuple_New(m, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[283]))) = dU
	if dU == 0 {
		e = dT
		f = 1
		goto b
	}
	dV = 0
	dW = m.G1
	dX = m.Env.PyBytes_FromStringAndSize(m, dW+125320, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[284]))) = dX
	if dX == 0 {
		e = dV
		f = 1
		goto b
	}
	dY = 0
	dZ = m.G1
	d0 = m.Env.PyUnicode_FromStringAndSize(m, dZ+125320, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[285]))) = d0
	if d0 == 0 {
		e = dY
		f = 1
		goto b
	}
	c3 = 0
	n = m.Env.PyBytes_FromStringAndSize(m, c3, int32(3746))
	a = m.M
	if n == c3 {
		e = c3
		f = 1
		goto b
	}
	bC = n + 16
	d1 = 0
	d2 = d1
	c4 = d1
bJ:
	ns = m.G1
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(ns+272800+c4))))
	aK = d2
	cK = nt | 65280
	C = c4 + 1
bK:
	if cK&1 == 0 {
		goto bL
	}
	nu = m.G1
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(nu+272800+C))))
	*(*uint8)(unsafe.Add(a, uint32(bC+aK))) = uint8(nv)
	d3 = 1
	cM = aK + d3
	cN = C + d3
bM:
	if 3746 <= uint32(cM) {
		goto bN
	}
	if cK&512 == 0 {
		d2 = cM
		c4 = cN
		goto bJ
	}
	aK = cM
	cK = int32(uint32(cK) >> 1)
	C = cN
	goto bK
bN:
	if cN != 2120 {
		goto bO
	}
	c9 = 0
	da = c9
	cO = c9
	db = c9
bP:
	nz = m.G1
	nA = int32(*(*uint16)(unsafe.Add(a, uint32(nz+271792+cO))))
	d7 = nA & 511
	d8 = 0
	cP = m.Env.PyUnicode_DecodeUTF8(m, bC+da, d7, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = cP
	if cP == d8 {
		cQ = cP
		goto h
	}
	if uint32(db) < 21 {
		cQ = cP
		goto h
	}
	m.Env.PyUnicode_InternInPlace(m, h+48)
	a = m.M
	nB = *(*int32)(unsafe.Add(a, uint32(h)+48))
	cQ = nB
h:
	if cQ != 0 {
		goto bQ
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d9 {
		goto i
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ea
	if ea != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	e = 0
	f = 1
	goto b
bL:
	d4 = C + 2
	nw = m.G1
	d5 = nw + 272800 + C
	d6 = int32(*(*int8)(unsafe.Add(a, uint32(d5))))
	c5 = d6 & 255
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d5+1))))
	if d6 <= -1 {
		goto bR
	}
	c6 = d4
	cL = bD
	c7 = c5
j:
	c8 = cL + 3
	if c8 == 0 {
		goto bS
	}
	base.MemoryCopy(m, bC+aK, bC+(aK-(c7+cL))+-3, c8)
bS:
	cM = c8 + aK
	cN = c6
	goto bM
bR:
	if !(base.I32_extend8_s(bD) < 0) {
		c6 = d4
		cL = bD & 31
		c7 = bD<<2&384 + c5
		goto j
	}
	nx = m.G1
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(nx+272800+C+2))))
	c6 = C + 3
	cL = ny
	c7 = bD<<7&16256 + c5
	goto j
bO:
	Cv = m.G1
	Cw = m.G6
	Cx = *(*int32)(unsafe.Add(a, uint32(Cw)))
	m.Env.PyErr_SetString(m, Cx, Cv+71636)
	a = m.M
	dD = 0
	dE = 1
	m9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < m9 {
		e = dD
		f = dE
		goto b
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = na
	if na != 0 {
		e = dD
		f = dE
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = dD
	f = dE
	goto b
bT:
	dc = eb
	cR = -140
bU:
	ed = m.G1
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed+272656+cR+140))))
	ef = m.Env.PyBytes_FromStringAndSize(m, bC+dc, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ed+975540+cR+1444))) = ef
	if ef != 0 {
		goto bV
	}
	dd = 0
	de = 1
	eg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eg {
		e = dd
		f = de
		goto b
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eh
	if eh != 0 {
		e = dd
		f = de
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = dd
	f = de
	goto b
bQ:
	nC = m.G1
	*(*int32)(unsafe.Add(a, uint32(nC+975540+cO+444))) = cQ
	eb = da + d7
	ec = db + 1
	if ec != 215 {
		da = eb
		cO = cO + 4
		db = ec
		goto bP
	}
	goto bT
bW:
	ej = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ej {
		goto k
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ek
	if ek != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	df = 444
bX:
	el = 1
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD+975540+df)))
	nF = m.Env.PyObject_Hash(m, nE)
	a = m.M
	if nF == -1 {
		goto bY
	}
	em = df + 4
	if em != 1444 {
		df = em
		goto bX
	}
	cS = 0
	nG = m.G1
	en = m.Env.PyLong_FromLong(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[286]))) = en
	if en == cS {
		e = cS
		f = el
		goto b
	}
	eo = 1
	nH = m.G1
	ep = m.Env.PyLong_FromLong(m, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[287]))) = ep
	if ep == 0 {
		e = cS
		f = eo
		goto b
	}
	nI = m.Env.PyErr_Occurred(m)
	a = m.M
	if nI != 0 {
		goto c
	}
	nJ = m.G8
	*(*int32)(unsafe.Add(a, uint32(h))) = nJ
	eq = 1
	bE = m.Env.PyTuple_Pack(m, eq, h)
	a = m.M
	if bE == 0 {
		goto bZ
	}
	er = m.G1
	es = Fn3176(m, 0, er+815584, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[288]))) = es
	et = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < et {
		ev = es
		goto b0
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = eu
	if eu != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
b1:
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[288])))
	ev = nL
b0:
	if ev != 0 {
		goto l
	}
bZ:
	nM = m.Env.PyErr_Occurred(m)
	a = m.M
	if nM == 0 {
		goto l
	}
	e = 1
	f = eq
	goto b
bV:
	ei = cR + 4
	if ei != 0 {
		dc = dc + ee
		cR = ei
		goto bU
	}
	goto bW
c:
	m8 = 1
	e = m8
	f = m8
	goto b
e:
	if aJ == 0 {
		e = g
		f = aI
		goto b
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < m6 {
		e = g
		f = aI
		goto b
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = m7
	if m7 != 0 {
		e = g
		f = aI
		goto b
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	e = g
	f = aI
	goto b
a:
	m4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < m4 {
		aI = b
		aJ = d
		goto e
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = m5
	if m5 != 0 {
		aI = b
		aJ = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aI = b
	aJ = d
	goto e
bY:
	e = 0
	f = el
	goto b
l:
	nN = m.Env.PyErr_Occurred(m)
	a = m.M
	if nN != 0 {
		goto c
	}
	dg = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[288])))
	ew = Fn3176(m, nO, dg+815672, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[289]))) = ew
	if ew != 0 {
		goto b2
	}
	nP = m.Env.PyErr_Occurred(m)
	a = m.M
	if nP != 0 {
		goto c
	}
b2:
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[290])))
	if nR == 0 {
		goto b3
	}
	dh = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[279])))
	nT = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[291])))
	nU = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[292])))
	nV = m.Env.PyObject_SetAttr(m, nS, nT, nU)
	a = m.M
	if nV < 0 {
		goto c
	}
b3:
	di = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if di == 0 {
		goto c
	}
	nW = m.G1
	nX = m.Env.PyDict_GetItemString(m, di, nW+36424)
	a = m.M
	if nX != 0 {
		goto b4
	}
	ex = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[279])))
	nZ = m.Env.PyDict_SetItemString(m, di, ex+36424, nY)
	a = m.M
	if nZ < 0 {
		goto c
	}
b4:
	n0 = Fn3177(m)
	a = m.M
	if n0 < 0 {
		goto c
	}
	n1 = Fn3178(m)
	a = m.M
	if n1 < 0 {
		goto c
	}
	n2 = Fn3179(m)
	a = m.M
	if n2 < 0 {
		goto c
	}
	n3 = Fn3180(m)
	a = m.M
	if n3 < 0 {
		goto c
	}
	n4 = Fn3181(m)
	a = m.M
	if n4 < 0 {
		goto c
	}
	n5 = Fn3182(m)
	a = m.M
	if n5 < 0 {
		goto c
	}
	n6 = Fn3183(m)
	a = m.M
	if n6 < 0 {
		goto c
	}
	n7 = Fn3184(m)
	a = m.M
	if n7 < 0 {
		goto c
	}
	n8 = Fn3185(m)
	a = m.M
	if n8 < 0 {
		goto c
	}
	n9 = Fn3186(m)
	a = m.M
	if n9 < 0 {
		goto c
	}
	g = 1
	oa = Fn3187(m)
	a = m.M
	if !(0 <= oa) {
		e = g
		f = 1
		goto b
	}
	i = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = ob
	CI = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(h)+52)) = CI
	oc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = od
	CJ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(h)+68)) = CJ
	oe = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = oe
	of = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = of
	og = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = og
	oh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = oh
	oi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(h)+92)) = oi
	oj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = oj
	ok = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(h)+100)) = ok
	CK = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(h)+104)) = CK
	CL = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(h)+112)) = CL
	CM = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(h)+120)) = CM
	CN = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(h)+128)) = CN
	CO = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(h)+136)) = CO
	ol = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(h)+144)) = ol
	om = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(h)+148)) = om
	CP = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = CP
	CQ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(h)+160)) = CQ
	CR = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(h)+168)) = CR
	CS = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(h)+176)) = CS
	on = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = on
	oo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = oo
	op = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = op
	oq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = oq
	or = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(h)+200)) = or
	os = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(h)+204)) = os
	ot = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(h)+208)) = ot
	ou = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(h)+212)) = ou
	ov = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(h)+216)) = ov
	ow = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(h)+220)) = ow
	ox = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(h)+224)) = ox
	oy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(h)+228)) = oy
	oz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(h)+232)) = oz
	oA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(h)+236)) = oA
	oB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(h)+240)) = oB
	oC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(h)+244)) = oC
	oD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(h)+248)) = oD
	oE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(h)+252)) = oE
	oF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(h)+256)) = oF
	oG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(h)+260)) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(h)+264)) = oH
	oI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = oI
	oJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(h)+272)) = oJ
	aL = Fn3188(m, h+48, 57)
	a = m.M
	if aL == 0 {
		e = g
		f = 13
		goto b
	}
	dj = 0
	ey = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[280])))
	oL = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[339])))
	oM = m.Env.PyDict_SetItem(m, oK, oL, aL)
	a = m.M
	if !(dj <= oM) {
		b = 13
		c = aL
		d = dj
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ez {
		goto m
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eA
	if eA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
m:
	eB = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = oN
	oO = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[340])))
	o = Fn3189(m, oO, h+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+284)) = o
	if o == 0 {
		e = g
		f = 22
		goto b
	}
	eC = 22
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[293])))
	aM = Fn3190(m, o, oQ)
	a = m.M
	if aM == 0 {
		b = eC
		c = o
		d = dj
		goto a
	}
	eD = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[280])))
	oS = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[341])))
	oT = m.Env.PyDict_SetItem(m, oR, oS, aM)
	a = m.M
	if !(0 <= oT) {
		b = eC
		c = o
		d = aM
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eE {
		goto n
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eF
	if eF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
n:
	eG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eG {
		goto o
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eH
	if eH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	eI = 0
	bF = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[322])))
	oV = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[342])))
	oW = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[280])))
	oX = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[343])))
	D = Fn3191(m, bF+814544, oU, eI, oV, oW, oX)
	a = m.M
	if D == 0 {
		e = g
		f = 27
		goto b
	}
	oY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	eJ = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[280])))
	o0 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[322])))
	o1 = m.Env.PyDict_SetItem(m, oZ, o0, D)
	a = m.M
	if !(0 <= o1) {
		b = 27
		c = D
		d = eI
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eK {
		goto p
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eL
	if eL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	eM = 0
	bG = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[319])))
	o3 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[342])))
	o4 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[280])))
	o5 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[344])))
	E = Fn3191(m, bG+814560, o2, eM, o3, o4, o5)
	a = m.M
	if E == 0 {
		e = g
		f = 31
		goto b
	}
	o6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	eN = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[280])))
	o8 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[319])))
	o9 = m.Env.PyDict_SetItem(m, o7, o8, E)
	a = m.M
	if !(0 <= o9) {
		b = 31
		c = E
		d = eM
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eO {
		goto q
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eP
	if eP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	eQ = 0
	bH = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[300])))
	pb = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[342])))
	pc = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[280])))
	pd = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[345])))
	F = Fn3191(m, bH+814576, pa, eQ, pb, pc, pd)
	a = m.M
	if F == 0 {
		e = g
		f = 35
		goto b
	}
	pe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	eR = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[280])))
	pg = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[300])))
	ph = m.Env.PyDict_SetItem(m, pf, pg, F)
	a = m.M
	if !(0 <= ph) {
		b = 35
		c = F
		d = eQ
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eS {
		goto r
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eT
	if eT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	eU = 0
	bI = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[327])))
	pj = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[342])))
	pk = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[280])))
	pl = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[346])))
	G = Fn3191(m, bI+814592, pi, eU, pj, pk, pl)
	a = m.M
	if G == 0 {
		e = g
		f = 39
		goto b
	}
	pm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	eV = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[280])))
	po = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[327])))
	pp = m.Env.PyDict_SetItem(m, pn, po, G)
	a = m.M
	if !(0 <= pp) {
		b = 39
		c = G
		d = eU
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eW {
		goto s
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eX
	if eX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	eY = 0
	bJ = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[302])))
	pr = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[342])))
	ps = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[280])))
	pt = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[347])))
	H = Fn3191(m, bJ+814608, pq, eY, pr, ps, pt)
	a = m.M
	if H == 0 {
		e = g
		f = 43
		goto b
	}
	pu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	eZ = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[280])))
	pw = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[302])))
	px = m.Env.PyDict_SetItem(m, pv, pw, H)
	a = m.M
	if !(0 <= px) {
		b = 43
		c = H
		d = eY
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e0 {
		goto t
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e1
	if e1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	e2 = 0
	bK = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[304])))
	pz = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[342])))
	pA = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[280])))
	pB = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[348])))
	I = Fn3191(m, bK+814624, py, e2, pz, pA, pB)
	a = m.M
	if I == 0 {
		e = g
		f = 47
		goto b
	}
	pC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	e3 = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[280])))
	pE = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[304])))
	pF = m.Env.PyDict_SetItem(m, pD, pE, I)
	a = m.M
	if !(0 <= pF) {
		b = 47
		c = I
		d = e2
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e4 {
		goto u
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e5
	if e5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	e6 = 0
	bL = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[329])))
	pH = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[342])))
	pI = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[280])))
	pJ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[349])))
	J = Fn3191(m, bL+814640, pG, e6, pH, pI, pJ)
	a = m.M
	if J == 0 {
		e = g
		f = 53
		goto b
	}
	pK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	e7 = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[280])))
	pM = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[329])))
	pN = m.Env.PyDict_SetItem(m, pL, pM, J)
	a = m.M
	if !(0 <= pN) {
		b = 53
		c = J
		d = e6
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e8 {
		goto v
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e9
	if e9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	fa = 0
	bM = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[337])))
	pP = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[342])))
	pQ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[280])))
	pR = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[350])))
	K = Fn3191(m, bM+814656, pO, fa, pP, pQ, pR)
	a = m.M
	if K == 0 {
		e = g
		f = 57
		goto b
	}
	pS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	fb = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[280])))
	pU = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[337])))
	pV = m.Env.PyDict_SetItem(m, pT, pU, K)
	a = m.M
	if !(0 <= pV) {
		b = 57
		c = K
		d = fa
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fc {
		goto w
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fd
	if fd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	fe = 0
	bN = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[351])))
	pX = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[342])))
	pY = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[280])))
	pZ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[352])))
	L = Fn3191(m, bN+814672, pW, fe, pX, pY, pZ)
	a = m.M
	if L == 0 {
		e = g
		f = 61
		goto b
	}
	p0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	ff = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[280])))
	p2 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[351])))
	p3 = m.Env.PyDict_SetItem(m, p1, p2, L)
	a = m.M
	if !(0 <= p3) {
		b = 61
		c = L
		d = fe
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fg {
		goto x
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fh
	if fh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	fi = 0
	bO = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[353])))
	p5 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[342])))
	p6 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[280])))
	p7 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[354])))
	N = Fn3191(m, bO+814688, p4, fi, p5, p6, p7)
	a = m.M
	if N == 0 {
		e = g
		f = 65
		goto b
	}
	p8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	fj = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[280])))
	qa = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[353])))
	qb = m.Env.PyDict_SetItem(m, p9, qa, N)
	a = m.M
	if !(0 <= qb) {
		b = 65
		c = N
		d = fi
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fk {
		goto y
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fl
	if fl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	fm = 0
	bP = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[314])))
	qd = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[342])))
	qe = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[280])))
	qf = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[355])))
	O = Fn3191(m, bP+814704, qc, fm, qd, qe, qf)
	a = m.M
	if O == 0 {
		e = g
		f = 69
		goto b
	}
	qg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	fn = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[280])))
	qi = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[314])))
	qj = m.Env.PyDict_SetItem(m, qh, qi, O)
	a = m.M
	if !(0 <= qj) {
		b = 69
		c = O
		d = fm
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fo {
		goto z
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fp
	if fp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	fq = 0
	bQ = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[315])))
	ql = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[342])))
	qm = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[280])))
	qn = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[356])))
	P = Fn3191(m, bQ+814720, qk, fq, ql, qm, qn)
	a = m.M
	if P == 0 {
		e = g
		f = 73
		goto b
	}
	qo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	fr = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[280])))
	qq = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[315])))
	qr = m.Env.PyDict_SetItem(m, qp, qq, P)
	a = m.M
	if !(0 <= qr) {
		b = 73
		c = P
		d = fq
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fs {
		goto A
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ft
	if ft != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
A:
	fu = 0
	bR = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[293])))
	qt = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[342])))
	qu = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[280])))
	qv = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[357])))
	Q = Fn3191(m, bR+814736, qs, fu, qt, qu, qv)
	a = m.M
	if Q == 0 {
		e = g
		f = 79
		goto b
	}
	qw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	fv = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[280])))
	qy = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[293])))
	qz = m.Env.PyDict_SetItem(m, qx, qy, Q)
	a = m.M
	if !(0 <= qz) {
		b = 79
		c = Q
		d = fu
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fw {
		goto B
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fx
	if fx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
B:
	fy = 0
	bS = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[294])))
	qB = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[342])))
	qC = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[280])))
	qD = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[358])))
	R = Fn3191(m, bS+814752, qA, fy, qB, qC, qD)
	a = m.M
	if R == 0 {
		e = g
		f = 83
		goto b
	}
	qE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	fz = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[280])))
	qG = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[294])))
	qH = m.Env.PyDict_SetItem(m, qF, qG, R)
	a = m.M
	if !(0 <= qH) {
		b = 83
		c = R
		d = fy
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fA {
		goto C
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fB
	if fB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
C:
	fC = 0
	bT = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[359])))
	qJ = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[342])))
	qK = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[280])))
	qL = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[360])))
	S = Fn3191(m, bT+814768, qI, fC, qJ, qK, qL)
	a = m.M
	if S == 0 {
		e = g
		f = 87
		goto b
	}
	qM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	fD = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[280])))
	qO = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[359])))
	qP = m.Env.PyDict_SetItem(m, qN, qO, S)
	a = m.M
	if !(0 <= qP) {
		b = 87
		c = S
		d = fC
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fE {
		goto D
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fF
	if fF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
D:
	fG = 0
	bU = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[301])))
	qR = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[342])))
	qS = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[280])))
	qT = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[361])))
	T = Fn3191(m, bU+814784, qQ, fG, qR, qS, qT)
	a = m.M
	if T == 0 {
		e = g
		f = 91
		goto b
	}
	qU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	fH = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[280])))
	qW = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[301])))
	qX = m.Env.PyDict_SetItem(m, qV, qW, T)
	a = m.M
	if !(0 <= qX) {
		b = 91
		c = T
		d = fG
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fI {
		goto E
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fJ
	if fJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	fK = 0
	bV = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[309])))
	qZ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[342])))
	q0 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[280])))
	q1 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[362])))
	U = Fn3191(m, bV+814800, qY, fK, qZ, q0, q1)
	a = m.M
	if U == 0 {
		e = g
		f = 95
		goto b
	}
	q2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	fL = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[280])))
	q4 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[309])))
	q5 = m.Env.PyDict_SetItem(m, q3, q4, U)
	a = m.M
	if !(0 <= q5) {
		b = 95
		c = U
		d = fK
		goto a
	}
	fM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fM {
		goto F
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fN
	if fN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	fO = 0
	bW = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[310])))
	q7 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[342])))
	q8 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[280])))
	q9 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[363])))
	V = Fn3191(m, bW+814816, q6, fO, q7, q8, q9)
	a = m.M
	if V == 0 {
		e = g
		f = 99
		goto b
	}
	ra = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	fP = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[280])))
	rc = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[310])))
	rd = m.Env.PyDict_SetItem(m, rb, rc, V)
	a = m.M
	if !(0 <= rd) {
		b = 99
		c = V
		d = fO
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fQ {
		goto G
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fR
	if fR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	re = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[310])))
	aN = Fn3192(m, rf)
	a = m.M
	if aN == 0 {
		e = g
		f = 102
		goto b
	}
	fS = 0
	fT = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[280])))
	rh = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[311])))
	ri = m.Env.PyDict_SetItem(m, rg, rh, aN)
	a = m.M
	if !(fS <= ri) {
		b = 102
		c = aN
		d = fS
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fU {
		goto H
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fV
	if fV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	fW = 0
	bX = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[321])))
	rk = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[342])))
	rl = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[280])))
	rm = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[364])))
	W = Fn3191(m, bX+814832, rj, fW, rk, rl, rm)
	a = m.M
	if W == 0 {
		e = g
		f = 104
		goto b
	}
	rn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	fX = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[280])))
	rp = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[321])))
	rq = m.Env.PyDict_SetItem(m, ro, rp, W)
	a = m.M
	if !(0 <= rq) {
		b = 104
		c = W
		d = fW
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fY {
		goto I
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fZ
	if fZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	f0 = 0
	bY = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[325])))
	rs = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[342])))
	rt = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[280])))
	ru = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[365])))
	X = Fn3191(m, bY+814848, rr, f0, rs, rt, ru)
	a = m.M
	if X == 0 {
		e = g
		f = 108
		goto b
	}
	rv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	f1 = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[280])))
	rx = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[325])))
	ry = m.Env.PyDict_SetItem(m, rw, rx, X)
	a = m.M
	if !(0 <= ry) {
		b = 108
		c = X
		d = f0
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f2 {
		goto J
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f3
	if f3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
J:
	f4 = 0
	bZ = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[326])))
	rA = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[342])))
	rB = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[280])))
	rC = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[366])))
	Y = Fn3191(m, bZ+814864, rz, f4, rA, rB, rC)
	a = m.M
	if Y == 0 {
		e = g
		f = 112
		goto b
	}
	rD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	f5 = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[280])))
	rF = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[326])))
	rG = m.Env.PyDict_SetItem(m, rE, rF, Y)
	a = m.M
	if !(0 <= rG) {
		b = 112
		c = Y
		d = f4
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f6 {
		goto K
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f7
	if f7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
K:
	f8 = 0
	b0 = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[323])))
	rI = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[342])))
	rJ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[280])))
	rK = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[367])))
	Z = Fn3191(m, b0+814880, rH, f8, rI, rJ, rK)
	a = m.M
	if Z == 0 {
		e = g
		f = 116
		goto b
	}
	rL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	f9 = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[280])))
	rN = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[323])))
	rO = m.Env.PyDict_SetItem(m, rM, rN, Z)
	a = m.M
	if !(0 <= rO) {
		b = 116
		c = Z
		d = f8
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ga {
		goto L
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gb
	if gb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
L:
	gc = 0
	b1 = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[328])))
	rQ = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[342])))
	rR = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[280])))
	rS = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[368])))
	aa = Fn3191(m, b1+814896, rP, gc, rQ, rR, rS)
	a = m.M
	if aa == 0 {
		e = g
		f = 120
		goto b
	}
	rT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	gd = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[280])))
	rV = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[328])))
	rW = m.Env.PyDict_SetItem(m, rU, rV, aa)
	a = m.M
	if !(0 <= rW) {
		b = 120
		c = aa
		d = gc
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ge {
		goto M
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gf
	if gf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
M:
	gg = 0
	b2 = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[330])))
	rY = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[342])))
	rZ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[280])))
	r0 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[369])))
	ab = Fn3191(m, b2+814912, rX, gg, rY, rZ, r0)
	a = m.M
	if ab == 0 {
		e = g
		f = 124
		goto b
	}
	r1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	gh = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[280])))
	r3 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[330])))
	r4 = m.Env.PyDict_SetItem(m, r2, r3, ab)
	a = m.M
	if !(0 <= r4) {
		b = 124
		c = ab
		d = gg
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gi {
		goto N
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gj
	if gj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
N:
	gk = 0
	b3 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[331])))
	r6 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[342])))
	r7 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[280])))
	r8 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[370])))
	ac = Fn3191(m, b3+814928, r5, gk, r6, r7, r8)
	a = m.M
	if ac == 0 {
		e = g
		f = 128
		goto b
	}
	r9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	gl = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[280])))
	sb = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[331])))
	sc = m.Env.PyDict_SetItem(m, sa, sb, ac)
	a = m.M
	if !(0 <= sc) {
		b = 128
		c = ac
		d = gk
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gm {
		goto O
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gn
	if gn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
O:
	gp = 0
	b4 = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[332])))
	se = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[342])))
	sf = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[280])))
	sg = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[371])))
	ad = Fn3191(m, b4+814944, sd, gp, se, sf, sg)
	a = m.M
	if ad == 0 {
		e = g
		f = 132
		goto b
	}
	sh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	gq = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[280])))
	sj = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[332])))
	sk = m.Env.PyDict_SetItem(m, si, sj, ad)
	a = m.M
	if !(0 <= sk) {
		b = 132
		c = ad
		d = gp
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gr {
		goto P
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gs
	if gs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
P:
	gt = 0
	b5 = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[333])))
	sm = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[342])))
	sn = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[280])))
	so = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[372])))
	ae = Fn3191(m, b5+814960, sl, gt, sm, sn, so)
	a = m.M
	if ae == 0 {
		e = g
		f = 136
		goto b
	}
	sp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	gu = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[280])))
	sr = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[333])))
	ss = m.Env.PyDict_SetItem(m, sq, sr, ae)
	a = m.M
	if !(0 <= ss) {
		b = 136
		c = ae
		d = gt
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gv {
		goto Q
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gw
	if gw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Q:
	gx = 0
	b6 = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[335])))
	su = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[342])))
	sv = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[280])))
	sw = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[373])))
	af = Fn3191(m, b6+814976, st, gx, su, sv, sw)
	a = m.M
	if af == 0 {
		e = g
		f = 140
		goto b
	}
	sx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	gy = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[280])))
	sz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[335])))
	sA = m.Env.PyDict_SetItem(m, sy, sz, af)
	a = m.M
	if !(0 <= sA) {
		b = 140
		c = af
		d = gx
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gz {
		goto R
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gA
	if gA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
R:
	gB = 0
	b7 = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[336])))
	sC = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[342])))
	sD = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[280])))
	sE = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[374])))
	ag = Fn3191(m, b7+814992, sB, gB, sC, sD, sE)
	a = m.M
	if ag == 0 {
		e = g
		f = 144
		goto b
	}
	sF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	gC = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[280])))
	sH = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[336])))
	sI = m.Env.PyDict_SetItem(m, sG, sH, ag)
	a = m.M
	if !(0 <= sI) {
		b = 144
		c = ag
		d = gB
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gD {
		goto S
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gE
	if gE != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
S:
	gF = 0
	b8 = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[338])))
	sK = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[342])))
	sL = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[280])))
	sM = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[375])))
	ah = Fn3191(m, b8+815008, sJ, gF, sK, sL, sM)
	a = m.M
	if ah == 0 {
		e = g
		f = 148
		goto b
	}
	sN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	gG = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[280])))
	sP = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[338])))
	sQ = m.Env.PyDict_SetItem(m, sO, sP, ah)
	a = m.M
	if !(0 <= sQ) {
		b = 148
		c = ah
		d = gF
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gH {
		goto T
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gI
	if gI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
T:
	gJ = 0
	b9 = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[297])))
	sS = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[342])))
	sT = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[280])))
	sU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[376])))
	ai = Fn3191(m, b9+815024, sR, gJ, sS, sT, sU)
	a = m.M
	if ai == 0 {
		e = g
		f = 154
		goto b
	}
	sV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	gK = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[280])))
	sX = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[297])))
	sY = m.Env.PyDict_SetItem(m, sW, sX, ai)
	a = m.M
	if !(0 <= sY) {
		b = 154
		c = ai
		d = gJ
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gL {
		goto U
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gM
	if gM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
U:
	gN = 0
	ca = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[377])))
	s0 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[342])))
	s1 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[280])))
	s2 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[378])))
	aj = Fn3191(m, ca+815040, sZ, gN, s0, s1, s2)
	a = m.M
	if aj == 0 {
		e = g
		f = 161
		goto b
	}
	s3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	gO = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[280])))
	s5 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[377])))
	s6 = m.Env.PyDict_SetItem(m, s4, s5, aj)
	a = m.M
	if !(0 <= s6) {
		b = 161
		c = aj
		d = gN
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gP {
		goto V
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gQ
	if gQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
V:
	gR = 0
	cb = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[298])))
	s8 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[342])))
	s9 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[280])))
	ta = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[379])))
	ak = Fn3191(m, cb+815056, s7, gR, s8, s9, ta)
	a = m.M
	if ak == 0 {
		e = g
		f = 165
		goto b
	}
	tb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	gS = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[280])))
	td = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[298])))
	te = m.Env.PyDict_SetItem(m, tc, td, ak)
	a = m.M
	if !(0 <= te) {
		b = 165
		c = ak
		d = gR
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gT {
		goto W
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gU
	if gU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
W:
	gV = 0
	cc = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[299])))
	tg = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[342])))
	th = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[280])))
	ti = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[380])))
	al = Fn3191(m, cc+815072, tf, gV, tg, th, ti)
	a = m.M
	if al == 0 {
		e = g
		f = 173
		goto b
	}
	tj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	gW = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[280])))
	tl = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[299])))
	tm = m.Env.PyDict_SetItem(m, tk, tl, al)
	a = m.M
	if !(0 <= tm) {
		b = 173
		c = al
		d = gV
		goto a
	}
	gX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gX {
		goto X
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gY
	if gY != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
X:
	gZ = 0
	cd = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[303])))
	to = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[342])))
	tp = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[280])))
	tq = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[381])))
	am = Fn3191(m, cd+815088, tn, gZ, to, tp, tq)
	a = m.M
	if am == 0 {
		e = g
		f = 177
		goto b
	}
	tr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	g0 = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[280])))
	tt = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[303])))
	tu = m.Env.PyDict_SetItem(m, ts, tt, am)
	a = m.M
	if !(0 <= tu) {
		b = 177
		c = am
		d = gZ
		goto a
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g1 {
		goto Y
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g2
	if g2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Y:
	g3 = 0
	ce = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[382])))
	tw = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[342])))
	tx = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[280])))
	ty = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[383])))
	an = Fn3191(m, ce+815104, tv, g3, tw, tx, ty)
	a = m.M
	if an == 0 {
		e = g
		f = 181
		goto b
	}
	tz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	g4 = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[280])))
	tB = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[382])))
	tC = m.Env.PyDict_SetItem(m, tA, tB, an)
	a = m.M
	if !(0 <= tC) {
		b = 181
		c = an
		d = g3
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < g5 {
		goto Z
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = g6
	if g6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Z:
	g7 = 0
	cf = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[334])))
	tE = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[342])))
	tF = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[280])))
	tG = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[384])))
	ao = Fn3191(m, cf+815120, tD, g7, tE, tF, tG)
	a = m.M
	if ao == 0 {
		e = g
		f = 189
		goto b
	}
	tH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	g8 = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[280])))
	tJ = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[334])))
	tK = m.Env.PyDict_SetItem(m, tI, tJ, ao)
	a = m.M
	if !(0 <= tK) {
		b = 189
		c = ao
		d = g7
		goto a
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g9 {
		goto aa
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ha
	if ha != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aa:
	cg = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[320])))
	tM = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[342])))
	tN = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[280])))
	tO = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[385])))
	p = Fn3191(m, cg+815136, tL, 0, tM, tN, tO)
	a = m.M
	if p == 0 {
		e = g
		f = 193
		goto b
	}
	tP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	tQ = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = dk
	hb = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < hb {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = hb + 1
b5:
	hc = 0
	hd = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[280])))
	tS = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[320])))
	tT = m.Env.PyDict_SetItem(m, tR, tS, p)
	a = m.M
	if !(hc <= tT) {
		b = 193
		c = p
		d = hc
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < he {
		goto ab
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hf
	if hf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	hg = 0
	ch = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[296])))
	tV = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[342])))
	tW = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[280])))
	tX = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[387])))
	ap = Fn3191(m, ch+815152, tU, hg, tV, tW, tX)
	a = m.M
	if ap == 0 {
		e = g
		f = 234
		goto b
	}
	tY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	hh = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[280])))
	t0 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[296])))
	t1 = m.Env.PyDict_SetItem(m, tZ, t0, ap)
	a = m.M
	if !(0 <= t1) {
		b = 234
		c = ap
		d = hg
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hi {
		goto ac
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hj
	if hj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ac:
	dl = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[295])))
	t3 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[342])))
	t4 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[388])))
	j = Fn3193(m, t2, t3, t4)
	a = m.M
	if j == 0 {
		e = g
		f = 240
		goto b
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t6 = m.G16
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[389])))
	hm = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[390])))
	if t5 != t6 {
		goto b6
	}
	t7 = m.Env.PyDict_SetItem(m, j, hm, hl)
	a = m.M
	hn = t7
b7:
	ho = 0
	if ho <= hn {
		goto b8
	}
	b = 248
	c = j
	d = ho
	goto a
b6:
	t8 = m.Env.PyObject_SetItem(m, j, hm, hl)
	a = m.M
	hn = t8
	goto b7
b8:
	dm = 0
	hp = 250
	ci = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[391])))
	ua = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[342])))
	ub = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[280])))
	uc = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[392])))
	q = Fn3191(m, ci+815168, t9, dm, ua, ub, uc)
	a = m.M
	if q == dm {
		b = hp
		c = j
		d = dm
		goto a
	}
	ud = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	ue = *(*int32)(unsafe.Add(a, uint32(j)+4))
	uf = m.G16
	ug = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[393])))
	if ue != uf {
		goto b9
	}
	uh = m.Env.PyDict_SetItem(m, j, hq, q)
	a = m.M
	hr = uh
ca:
	if 0 <= hr {
		goto cb
	}
	b = hp
	c = j
	d = q
	goto a
b9:
	ui = m.Env.PyObject_SetItem(m, j, hq, q)
	a = m.M
	hr = ui
	goto ca
cb:
	hs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hs {
		goto ad
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ht
	if ht != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	dn = 0
	hu = 268
	cj = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[394])))
	uk = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[342])))
	ul = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[280])))
	um = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[395])))
	r = Fn3191(m, cj+815184, uj, dn, uk, ul, um)
	a = m.M
	if r == dn {
		b = hu
		c = j
		d = dn
		goto a
	}
	un = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	uo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	up = m.G16
	uq = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[396])))
	if uo != up {
		goto cc
	}
	ur = m.Env.PyDict_SetItem(m, j, hv, r)
	a = m.M
	hw = ur
cd:
	if 0 <= hw {
		goto ce
	}
	b = hu
	c = j
	d = r
	goto a
cc:
	us = m.Env.PyObject_SetItem(m, j, hv, r)
	a = m.M
	hw = us
	goto cd
ce:
	hx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hx {
		goto ae
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hy
	if hy != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	do = 0
	hz = 271
	ck = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[397])))
	uu = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[342])))
	uv = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[280])))
	uw = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[398])))
	s = Fn3191(m, ck+815200, ut, do, uu, uv, uw)
	a = m.M
	if s == do {
		b = hz
		c = j
		d = do
		goto a
	}
	ux = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	uy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	uz = m.G16
	uA = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[399])))
	if uy != uz {
		goto cf
	}
	uB = m.Env.PyDict_SetItem(m, j, hA, s)
	a = m.M
	hB = uB
cg:
	if 0 <= hB {
		goto ch
	}
	b = hz
	c = j
	d = s
	goto a
cf:
	uC = m.Env.PyObject_SetItem(m, j, hA, s)
	a = m.M
	hB = uC
	goto cg
ch:
	hC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hC {
		goto af
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hD
	if hD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
af:
	dp = 0
	hE = 276
	cl = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[400])))
	uE = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[342])))
	uF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[280])))
	uG = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[401])))
	t = Fn3191(m, cl+815216, uD, dp, uE, uF, uG)
	a = m.M
	if t == dp {
		b = hE
		c = j
		d = dp
		goto a
	}
	uH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	uI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	uJ = m.G16
	uK = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[402])))
	if uI != uJ {
		goto ci
	}
	uL = m.Env.PyDict_SetItem(m, j, hF, t)
	a = m.M
	hG = uL
cj:
	if 0 <= hG {
		goto ck
	}
	b = hE
	c = j
	d = t
	goto a
ci:
	uM = m.Env.PyObject_SetItem(m, j, hF, t)
	a = m.M
	hG = uM
	goto cj
ck:
	hH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hH {
		goto ag
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hI
	if hI != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ag:
	hJ = 240
	hK = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[295])))
	uO = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[283])))
	aq = Fn3194(m, uN, uO, j)
	a = m.M
	if aq == 0 {
		b = hJ
		c = j
		d = 0
		goto a
	}
	uP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	hL = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[280])))
	uR = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[295])))
	uS = m.Env.PyDict_SetItem(m, uQ, uR, aq)
	a = m.M
	if uS < 0 {
		b = hJ
		c = j
		d = aq
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hM {
		goto ah
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hN
	if hN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ah:
	hO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hO {
		goto ai
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hP
	if hP != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	dq = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[316])))
	uU = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[342])))
	uV = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[403])))
	k = Fn3193(m, uT, uU, uV)
	a = m.M
	if k == 0 {
		e = g
		f = 279
		goto b
	}
	uW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	uX = m.G16
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[404])))
	hS = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[390])))
	if uW != uX {
		goto cl
	}
	uY = m.Env.PyDict_SetItem(m, k, hS, hR)
	a = m.M
	hT = uY
cm:
	hU = 0
	if hU <= hT {
		goto cn
	}
	b = 285
	c = k
	d = hU
	goto a
cl:
	uZ = m.Env.PyObject_SetItem(m, k, hS, hR)
	a = m.M
	hT = uZ
	goto cm
cn:
	dr = 0
	hV = 287
	cm = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[405])))
	u1 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[342])))
	u2 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[280])))
	u3 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[406])))
	u = Fn3191(m, cm+815232, u0, dr, u1, u2, u3)
	a = m.M
	if u == dr {
		b = hV
		c = k
		d = dr
		goto a
	}
	u4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	u5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	u6 = m.G16
	u7 = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[393])))
	if u5 != u6 {
		goto co
	}
	u8 = m.Env.PyDict_SetItem(m, k, hW, u)
	a = m.M
	hX = u8
cp:
	if 0 <= hX {
		goto cq
	}
	b = hV
	c = k
	d = u
	goto a
co:
	u9 = m.Env.PyObject_SetItem(m, k, hW, u)
	a = m.M
	hX = u9
	goto cp
cq:
	hY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hY {
		goto aj
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hZ
	if hZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aj:
	ds = 0
	h0 = 299
	cn = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[407])))
	vb = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[342])))
	vc = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[280])))
	vd = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[408])))
	v = Fn3191(m, cn+815248, va, ds, vb, vc, vd)
	a = m.M
	if v == ds {
		b = h0
		c = k
		d = ds
		goto a
	}
	ve = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	vf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vg = m.G16
	vh = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[396])))
	if vf != vg {
		goto cr
	}
	vi = m.Env.PyDict_SetItem(m, k, h1, v)
	a = m.M
	h2 = vi
cs:
	if 0 <= h2 {
		goto ct
	}
	b = h0
	c = k
	d = v
	goto a
cr:
	vj = m.Env.PyObject_SetItem(m, k, h1, v)
	a = m.M
	h2 = vj
	goto cs
ct:
	h3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < h3 {
		goto ak
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = h4
	if h4 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ak:
	dt = 0
	h5 = 302
	co = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[409])))
	vl = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[342])))
	vm = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[280])))
	vn = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[410])))
	w = Fn3191(m, co+815264, vk, dt, vl, vm, vn)
	a = m.M
	if w == dt {
		b = h5
		c = k
		d = dt
		goto a
	}
	vo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	vp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vq = m.G16
	vr = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[399])))
	if vp != vq {
		goto cu
	}
	vs = m.Env.PyDict_SetItem(m, k, h6, w)
	a = m.M
	h7 = vs
cv:
	if 0 <= h7 {
		goto cw
	}
	b = h5
	c = k
	d = w
	goto a
cu:
	vt = m.Env.PyObject_SetItem(m, k, h6, w)
	a = m.M
	h7 = vt
	goto cv
cw:
	h8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < h8 {
		goto al
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = h9
	if h9 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	du = 0
	ia = 307
	cp = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[411])))
	vv = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[342])))
	vw = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[280])))
	vx = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[412])))
	x = Fn3191(m, cp+815280, vu, du, vv, vw, vx)
	a = m.M
	if x == du {
		b = ia
		c = k
		d = du
		goto a
	}
	vy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	vz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vA = m.G16
	vB = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[402])))
	if vz != vA {
		goto cx
	}
	vC = m.Env.PyDict_SetItem(m, k, ib, x)
	a = m.M
	ic = vC
cy:
	if 0 <= ic {
		goto cz
	}
	b = ia
	c = k
	d = x
	goto a
cx:
	vD = m.Env.PyObject_SetItem(m, k, ib, x)
	a = m.M
	ic = vD
	goto cy
cz:
	id = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < id {
		goto am
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ie
	if ie != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	ig = 279
	ih = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[316])))
	vF = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[283])))
	ar = Fn3194(m, vE, vF, k)
	a = m.M
	if ar == 0 {
		b = ig
		c = k
		d = 0
		goto a
	}
	vG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	ii = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[280])))
	vI = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[316])))
	vJ = m.Env.PyDict_SetItem(m, vH, vI, ar)
	a = m.M
	if vJ < 0 {
		b = ig
		c = k
		d = ar
		goto a
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ij {
		goto an
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ik
	if ik != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
an:
	il = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < il {
		goto ao
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = im
	if im != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ao:
	dv = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[324])))
	vL = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[342])))
	vM = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[413])))
	l = Fn3193(m, vK, vL, vM)
	a = m.M
	if l == 0 {
		e = g
		f = 310
		goto b
	}
	vN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vO = m.G16
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[414])))
	ip = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[390])))
	if vN != vO {
		goto cA
	}
	vP = m.Env.PyDict_SetItem(m, l, ip, io)
	a = m.M
	iq = vP
cB:
	ir = 0
	if ir <= iq {
		goto cC
	}
	b = 317
	c = l
	d = ir
	goto a
cA:
	vQ = m.Env.PyObject_SetItem(m, l, ip, io)
	a = m.M
	iq = vQ
	goto cB
cC:
	dw = 0
	is = 319
	cq = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[415])))
	vS = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[342])))
	vT = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[280])))
	vU = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[416])))
	y = Fn3191(m, cq+815296, vR, dw, vS, vT, vU)
	a = m.M
	if y == dw {
		b = is
		c = l
		d = dw
		goto a
	}
	vV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	vW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vX = m.G16
	vY = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[393])))
	if vW != vX {
		goto cD
	}
	vZ = m.Env.PyDict_SetItem(m, l, it, y)
	a = m.M
	iu = vZ
cE:
	if 0 <= iu {
		goto cF
	}
	b = is
	c = l
	d = y
	goto a
cD:
	v0 = m.Env.PyObject_SetItem(m, l, it, y)
	a = m.M
	iu = v0
	goto cE
cF:
	iv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iv {
		goto ap
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iw
	if iw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	dx = 0
	ix = 326
	cr = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[417])))
	v2 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[342])))
	v3 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[280])))
	v4 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[418])))
	z = Fn3191(m, cr+815312, v1, dx, v2, v3, v4)
	a = m.M
	if z == dx {
		b = ix
		c = l
		d = dx
		goto a
	}
	v5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	v6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	v7 = m.G16
	v8 = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[396])))
	if v6 != v7 {
		goto cG
	}
	v9 = m.Env.PyDict_SetItem(m, l, iy, z)
	a = m.M
	iz = v9
cH:
	if 0 <= iz {
		goto cI
	}
	b = ix
	c = l
	d = z
	goto a
cG:
	wa = m.Env.PyObject_SetItem(m, l, iy, z)
	a = m.M
	iz = wa
	goto cH
cI:
	iA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iA {
		goto aq
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iB
	if iB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aq:
	dy = 0
	iC = 329
	cs = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[419])))
	wc = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[342])))
	wd = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[280])))
	we = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[420])))
	A = Fn3191(m, cs+815328, wb, dy, wc, wd, we)
	a = m.M
	if A == dy {
		b = iC
		c = l
		d = dy
		goto a
	}
	wf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	wg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	wh = m.G16
	wi = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[399])))
	if wg != wh {
		goto cJ
	}
	wj = m.Env.PyDict_SetItem(m, l, iD, A)
	a = m.M
	iE = wj
cK:
	if 0 <= iE {
		goto cL
	}
	b = iC
	c = l
	d = A
	goto a
cJ:
	wk = m.Env.PyObject_SetItem(m, l, iD, A)
	a = m.M
	iE = wk
	goto cK
cL:
	iF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iF {
		goto ar
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iG
	if iG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	dz = 0
	iH = 337
	ct = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[421])))
	wm = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[342])))
	wn = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[280])))
	wo = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[422])))
	B = Fn3191(m, ct+815344, wl, dz, wm, wn, wo)
	a = m.M
	if B == dz {
		b = iH
		c = l
		d = dz
		goto a
	}
	wp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	wq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	wr = m.G16
	ws = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[402])))
	if wq != wr {
		goto cM
	}
	wt = m.Env.PyDict_SetItem(m, l, iI, B)
	a = m.M
	iJ = wt
cN:
	if 0 <= iJ {
		goto cO
	}
	b = iH
	c = l
	d = B
	goto a
cM:
	wu = m.Env.PyObject_SetItem(m, l, iI, B)
	a = m.M
	iJ = wu
	goto cN
cO:
	iK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iK {
		goto as
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iL
	if iL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
as:
	iM = 310
	iN = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[324])))
	ww = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[283])))
	as = Fn3194(m, wv, ww, l)
	a = m.M
	if as == 0 {
		b = iM
		c = l
		d = 0
		goto a
	}
	wx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	iO = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[280])))
	wz = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[324])))
	wA = m.Env.PyDict_SetItem(m, wy, wz, as)
	a = m.M
	if wA < 0 {
		b = iM
		c = l
		d = as
		goto a
	}
	iP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iP {
		goto at
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iQ
	if iQ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
at:
	iR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iR {
		goto au
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iS
	if iS != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
au:
	iT = 0
	cu = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[305])))
	wC = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[342])))
	wD = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[280])))
	wE = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[423])))
	at = Fn3191(m, cu+815360, wB, iT, wC, wD, wE)
	a = m.M
	if at == 0 {
		e = g
		f = 347
		goto b
	}
	wF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	iU = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[280])))
	wH = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[305])))
	wI = m.Env.PyDict_SetItem(m, wG, wH, at)
	a = m.M
	if !(0 <= wI) {
		b = 347
		c = at
		d = iT
		goto a
	}
	iV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iV {
		goto av
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iW
	if iW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
av:
	iX = 0
	cv = m.G1
	wJ = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[424])))
	wK = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[342])))
	wL = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[280])))
	wM = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[425])))
	au = Fn3191(m, cv+815376, wJ, iX, wK, wL, wM)
	a = m.M
	if au == 0 {
		e = g
		f = 352
		goto b
	}
	wN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	iY = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[280])))
	wP = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[424])))
	wQ = m.Env.PyDict_SetItem(m, wO, wP, au)
	a = m.M
	if !(0 <= wQ) {
		b = 352
		c = au
		d = iX
		goto a
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iZ {
		goto aw
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = i0
	if i0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aw:
	i1 = 0
	cw = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[306])))
	wS = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[342])))
	wT = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[280])))
	wU = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[426])))
	av = Fn3191(m, cw+815392, wR, i1, wS, wT, wU)
	a = m.M
	if av == 0 {
		e = g
		f = 357
		goto b
	}
	wV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	i2 = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[280])))
	wX = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[306])))
	wY = m.Env.PyDict_SetItem(m, wW, wX, av)
	a = m.M
	if !(0 <= wY) {
		b = 357
		c = av
		d = i1
		goto a
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < i3 {
		goto ax
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = i4
	if i4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ax:
	i5 = 0
	cx = m.G1
	wZ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[427])))
	w0 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[342])))
	w1 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[280])))
	w2 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[428])))
	aw = Fn3191(m, cx+815408, wZ, i5, w0, w1, w2)
	a = m.M
	if aw == 0 {
		e = g
		f = 365
		goto b
	}
	w3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	i6 = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[280])))
	w5 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[427])))
	w6 = m.Env.PyDict_SetItem(m, w4, w5, aw)
	a = m.M
	if !(0 <= w6) {
		b = 365
		c = aw
		d = i5
		goto a
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < i7 {
		goto ay
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = i8
	if i8 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ay:
	i9 = 0
	cy = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[307])))
	w8 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[342])))
	w9 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[280])))
	xa = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[429])))
	ax = Fn3191(m, cy+815424, w7, i9, w8, w9, xa)
	a = m.M
	if ax == 0 {
		e = g
		f = 370
		goto b
	}
	xb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	ja = m.G1
	xc = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[280])))
	xd = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[307])))
	xe = m.Env.PyDict_SetItem(m, xc, xd, ax)
	a = m.M
	if !(0 <= xe) {
		b = 370
		c = ax
		d = i9
		goto a
	}
	jb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jb {
		goto az
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jc
	if jc != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
az:
	jd = 0
	cz = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[308])))
	xg = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[342])))
	xh = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[280])))
	xi = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[430])))
	ay = Fn3191(m, cz+815440, xf, jd, xg, xh, xi)
	a = m.M
	if ay == 0 {
		e = g
		f = 375
		goto b
	}
	xj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	je = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[280])))
	xl = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[308])))
	xm = m.Env.PyDict_SetItem(m, xk, xl, ay)
	a = m.M
	if !(0 <= xm) {
		b = 375
		c = ay
		d = jd
		goto a
	}
	jf = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jf {
		goto aA
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jg
	if jg != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aA:
	jh = 0
	cA = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[431])))
	xo = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[342])))
	xp = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[280])))
	xq = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[432])))
	az = Fn3191(m, cA+815456, xn, jh, xo, xp, xq)
	a = m.M
	if az == 0 {
		e = g
		f = 380
		goto b
	}
	xr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	ji = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[280])))
	xt = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[431])))
	xu = m.Env.PyDict_SetItem(m, xs, xt, az)
	a = m.M
	if !(0 <= xu) {
		b = 380
		c = az
		d = jh
		goto a
	}
	jj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jj {
		goto aB
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jk
	if jk != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aB:
	jl = 0
	cB = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[433])))
	xw = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[342])))
	xx = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[280])))
	xy = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[434])))
	aA = Fn3191(m, cB+815472, xv, jl, xw, xx, xy)
	a = m.M
	if aA == 0 {
		e = g
		f = 385
		goto b
	}
	xz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	jm = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[280])))
	xB = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[433])))
	xC = m.Env.PyDict_SetItem(m, xA, xB, aA)
	a = m.M
	if !(0 <= xC) {
		b = 385
		c = aA
		d = jl
		goto a
	}
	jn = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jn {
		goto aC
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jo
	if jo != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aC:
	jp = 0
	cC = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[312])))
	xE = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[342])))
	xF = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[280])))
	xG = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[435])))
	aB = Fn3191(m, cC+815488, xD, jp, xE, xF, xG)
	a = m.M
	if aB == 0 {
		e = g
		f = 390
		goto b
	}
	xH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	jq = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[280])))
	xJ = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[312])))
	xK = m.Env.PyDict_SetItem(m, xI, xJ, aB)
	a = m.M
	if !(0 <= xK) {
		b = 390
		c = aB
		d = jp
		goto a
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jr {
		goto aD
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = js
	if js != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aD:
	jt = 0
	cD = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[436])))
	xM = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[342])))
	xN = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[280])))
	xO = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[437])))
	aC = Fn3191(m, cD+815504, xL, jt, xM, xN, xO)
	a = m.M
	if aC == 0 {
		e = g
		f = 395
		goto b
	}
	xP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	ju = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[280])))
	xR = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[436])))
	xS = m.Env.PyDict_SetItem(m, xQ, xR, aC)
	a = m.M
	if !(0 <= xS) {
		b = 395
		c = aC
		d = jt
		goto a
	}
	jv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jv {
		goto aE
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jw
	if jw != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aE:
	jx = 0
	cE = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[313])))
	xU = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[342])))
	xV = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[280])))
	xW = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[438])))
	aD = Fn3191(m, cE+815520, xT, jx, xU, xV, xW)
	a = m.M
	if aD == 0 {
		e = g
		f = 400
		goto b
	}
	xX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	jy = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[280])))
	xZ = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[313])))
	x0 = m.Env.PyDict_SetItem(m, xY, xZ, aD)
	a = m.M
	if !(0 <= x0) {
		b = 400
		c = aD
		d = jx
		goto a
	}
	jz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jz {
		goto aF
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jA
	if jA != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aF:
	jB = 0
	cF = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[439])))
	x2 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[342])))
	x3 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[280])))
	x4 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[440])))
	aE = Fn3191(m, cF+815536, x1, jB, x2, x3, x4)
	a = m.M
	if aE == 0 {
		e = g
		f = 405
		goto b
	}
	x5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	jC = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[280])))
	x7 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[439])))
	x8 = m.Env.PyDict_SetItem(m, x6, x7, aE)
	a = m.M
	if !(0 <= x8) {
		b = 405
		c = aE
		d = jB
		goto a
	}
	jD = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jD {
		goto aG
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jE
	if jE != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aG:
	jF = 0
	cG = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[317])))
	ya = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[342])))
	yb = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[280])))
	yc = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[441])))
	aF = Fn3191(m, cG+815552, x9, jF, ya, yb, yc)
	a = m.M
	if aF == 0 {
		e = g
		f = 410
		goto b
	}
	yd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	jG = m.G1
	ye = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[280])))
	yf = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[317])))
	yg = m.Env.PyDict_SetItem(m, ye, yf, aF)
	a = m.M
	if !(0 <= yg) {
		b = 410
		c = aF
		d = jF
		goto a
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jH {
		goto aH
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jI
	if jI != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aH:
	jJ = 0
	cH = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[318])))
	yi = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[342])))
	yj = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[280])))
	yk = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[442])))
	aG = Fn3191(m, cH+815568, yh, jJ, yi, yj, yk)
	a = m.M
	if aG == 0 {
		e = g
		f = 415
		goto b
	}
	yl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	jK = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[280])))
	yn = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[318])))
	yo = m.Env.PyDict_SetItem(m, ym, yn, aG)
	a = m.M
	if !(0 <= yo) {
		b = 415
		c = aG
		d = jJ
		goto a
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jL {
		goto aI
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jM
	if jM != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aI:
	aO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3195(m, aO, h+284, h+280, h+276)
	a = m.M
	jN = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = yp
	yq = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[444])))
	aP = Fn3189(m, yq, h+48)
	a = m.M
	if aP == 0 {
		goto aJ
	}
	yr = Fn3196(m, aP)
	a = m.M
	if yr < 0 {
		goto aJ
	}
	jO = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jO {
		goto aK
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jP
	if jP != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aK:
	jQ = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = ys
	dA = 426
	dB = 0
	yt = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[444])))
	aH = Fn3189(m, yt, h+48)
	a = m.M
	if aH == dB {
		jW = dA
		jX = dB
		goto aL
	}
	yu = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[445])))
	aQ = Fn3190(m, aH, jR)
	a = m.M
	if aQ == 0 {
		cT = dA
		cU = aH
		cV = dB
		goto aM
	}
	yv = m.G1
	yw = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[280])))
	yx = m.Env.PyDict_SetItem(m, yw, jR, aQ)
	a = m.M
	if 0 <= yx {
		goto cP
	}
	cT = dA
	cU = aH
	cV = aQ
aM:
	yE = *(*int32)(unsafe.Add(a, uint32(h)+284))
	yF = *(*int32)(unsafe.Add(a, uint32(h)+280))
	yG = *(*int32)(unsafe.Add(a, uint32(h)+276))
	Fn3198(m, aO, yE, yF, yG)
	a = m.M
	if cU == 0 {
		aI = cT
		aJ = cV
		goto e
	}
	b = cT
	c = cU
	d = cV
	goto a
aN:
	yK = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[322])))
	aR = Fn3192(m, yL)
	a = m.M
	if aR != 0 {
		goto cQ
	}
	e = g
	f = 430
	goto b
cR:
	cW = *(*int32)(unsafe.Add(a, uint32(aO)+88))
	jY = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+88)) = jY
	if cW == jY {
		goto f
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < jZ {
		goto f
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = j0
	if j0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
f:
	yH = *(*int32)(unsafe.Add(a, uint32(h)+284))
	yI = *(*int32)(unsafe.Add(a, uint32(h)+280))
	yJ = *(*int32)(unsafe.Add(a, uint32(h)+276))
	Fn3198(m, aO, yH, yI, yJ)
	a = m.M
	goto aN
aL:
	cT = jW
	cU = 0
	cV = jX
	goto aM
aJ:
	Fn3174(m, aP)
	a = m.M
	yB = m.G3
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	yD = Fn3197(m, aO, yC)
	a = m.M
	if yD != 0 {
		goto cR
	}
	jW = 422
	jX = 0
	goto aL
cP:
	jS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jS {
		goto aO
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jT
	if jT != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aO:
	jU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jU {
		goto aP
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jV
	if jV != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aP:
	yy = *(*int32)(unsafe.Add(a, uint32(h)+284))
	Fn3174(m, yy)
	a = m.M
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(h)+284)) = dC
	yz = *(*int32)(unsafe.Add(a, uint32(h)+280))
	Fn3174(m, yz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+280)) = dC
	yA = *(*int32)(unsafe.Add(a, uint32(h)+276))
	Fn3174(m, yA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+276)) = dC
	goto aN
cQ:
	j1 = 0
	j2 = m.G1
	yM = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[280])))
	yN = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[446])))
	yO = m.Env.PyDict_SetItem(m, yM, yN, aR)
	a = m.M
	if !(j1 <= yO) {
		b = 430
		c = aR
		d = j1
		goto a
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < j3 {
		goto aQ
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = j4
	if j4 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aQ:
	yP = m.G1
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[319])))
	aS = Fn3192(m, yQ)
	a = m.M
	if aS == 0 {
		e = g
		f = 431
		goto b
	}
	j5 = 0
	j6 = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[280])))
	yS = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[447])))
	yT = m.Env.PyDict_SetItem(m, yR, yS, aS)
	a = m.M
	if !(j5 <= yT) {
		b = 431
		c = aS
		d = j5
		goto a
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < j7 {
		goto aR
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = j8
	if j8 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aR:
	yU = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[300])))
	aT = Fn3192(m, yV)
	a = m.M
	if aT == 0 {
		e = g
		f = 432
		goto b
	}
	j9 = 0
	ka = m.G1
	yW = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[280])))
	yX = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[448])))
	yY = m.Env.PyDict_SetItem(m, yW, yX, aT)
	a = m.M
	if !(j9 <= yY) {
		b = 432
		c = aT
		d = j9
		goto a
	}
	kb = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kb {
		goto aS
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kc
	if kc != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aS:
	yZ = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[327])))
	aU = Fn3192(m, y0)
	a = m.M
	if aU == 0 {
		e = g
		f = 433
		goto b
	}
	kd = 0
	ke = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[280])))
	y2 = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[449])))
	y3 = m.Env.PyDict_SetItem(m, y1, y2, aU)
	a = m.M
	if !(kd <= y3) {
		b = 433
		c = aU
		d = kd
		goto a
	}
	kf = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kf {
		goto aT
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kg
	if kg != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aT:
	y4 = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[302])))
	aV = Fn3192(m, y5)
	a = m.M
	if aV == 0 {
		e = g
		f = 434
		goto b
	}
	kh = 0
	ki = m.G1
	y6 = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[280])))
	y7 = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[450])))
	y8 = m.Env.PyDict_SetItem(m, y6, y7, aV)
	a = m.M
	if !(kh <= y8) {
		b = 434
		c = aV
		d = kh
		goto a
	}
	kj = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kj {
		goto aU
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kk
	if kk != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aU:
	y9 = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[304])))
	aW = Fn3192(m, za)
	a = m.M
	if aW == 0 {
		e = g
		f = 435
		goto b
	}
	kl = 0
	km = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[280])))
	zc = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[451])))
	zd = m.Env.PyDict_SetItem(m, zb, zc, aW)
	a = m.M
	if !(kl <= zd) {
		b = 435
		c = aW
		d = kl
		goto a
	}
	kn = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kn {
		goto aV
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ko
	if ko != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aV:
	ze = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[329])))
	aX = Fn3192(m, zf)
	a = m.M
	if aX == 0 {
		e = g
		f = 436
		goto b
	}
	kp = 0
	kq = m.G1
	zg = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[280])))
	zh = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[452])))
	zi = m.Env.PyDict_SetItem(m, zg, zh, aX)
	a = m.M
	if !(kp <= zi) {
		b = 436
		c = aX
		d = kp
		goto a
	}
	kr = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kr {
		goto aW
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ks
	if ks != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aW:
	zj = m.G1
	zk = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[293])))
	aY = Fn3192(m, zk)
	a = m.M
	if aY == 0 {
		e = g
		f = 437
		goto b
	}
	kt = 0
	ku = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[280])))
	zm = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[453])))
	zn = m.Env.PyDict_SetItem(m, zl, zm, aY)
	a = m.M
	if !(kt <= zn) {
		b = 437
		c = aY
		d = kt
		goto a
	}
	kv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < kv {
		goto aX
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = kw
	if kw != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aX:
	zo = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[294])))
	aZ = Fn3192(m, zp)
	a = m.M
	if aZ == 0 {
		e = g
		f = 438
		goto b
	}
	kx = 0
	ky = m.G1
	zq = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[280])))
	zr = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[454])))
	zs = m.Env.PyDict_SetItem(m, zq, zr, aZ)
	a = m.M
	if !(kx <= zs) {
		b = 438
		c = aZ
		d = kx
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kz {
		goto aY
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kA
	if kA != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aY:
	zt = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[359])))
	a0 = Fn3192(m, zu)
	a = m.M
	if a0 == 0 {
		e = g
		f = 439
		goto b
	}
	kB = 0
	kC = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[280])))
	zw = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[455])))
	zx = m.Env.PyDict_SetItem(m, zv, zw, a0)
	a = m.M
	if !(kB <= zx) {
		b = 439
		c = a0
		d = kB
		goto a
	}
	kD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kD {
		goto aZ
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kE
	if kE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aZ:
	zy = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[296])))
	a1 = Fn3192(m, zz)
	a = m.M
	if a1 == 0 {
		e = g
		f = 440
		goto b
	}
	kF = 0
	kG = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[280])))
	zB = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[396])))
	zC = m.Env.PyDict_SetItem(m, zA, zB, a1)
	a = m.M
	if !(kF <= zC) {
		b = 440
		c = a1
		d = kF
		goto a
	}
	kH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kH {
		goto a0
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kI
	if kI != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a0:
	zD = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[301])))
	a2 = Fn3192(m, zE)
	a = m.M
	if a2 == 0 {
		e = g
		f = 441
		goto b
	}
	kJ = 0
	kK = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[280])))
	zG = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[456])))
	zH = m.Env.PyDict_SetItem(m, zF, zG, a2)
	a = m.M
	if !(kJ <= zH) {
		b = 441
		c = a2
		d = kJ
		goto a
	}
	kL = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kL {
		goto a1
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kM
	if kM != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a1:
	zI = m.G1
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[309])))
	a3 = Fn3192(m, zJ)
	a = m.M
	if a3 == 0 {
		e = g
		f = 442
		goto b
	}
	kN = 0
	kO = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[280])))
	zL = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[457])))
	zM = m.Env.PyDict_SetItem(m, zK, zL, a3)
	a = m.M
	if !(kN <= zM) {
		b = 442
		c = a3
		d = kN
		goto a
	}
	kP = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kP {
		goto a2
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kQ
	if kQ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a2:
	zN = m.G1
	zO = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[310])))
	a4 = Fn3192(m, zO)
	a = m.M
	if a4 == 0 {
		e = g
		f = 443
		goto b
	}
	kR = 0
	kS = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[280])))
	zQ = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[458])))
	zR = m.Env.PyDict_SetItem(m, zP, zQ, a4)
	a = m.M
	if !(kR <= zR) {
		b = 443
		c = a4
		d = kR
		goto a
	}
	kT = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kT {
		goto a3
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kU
	if kU != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a3:
	zS = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[311])))
	a5 = Fn3192(m, zT)
	a = m.M
	if a5 == 0 {
		e = g
		f = 444
		goto b
	}
	kV = 0
	kW = m.G1
	zU = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[280])))
	zV = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[459])))
	zW = m.Env.PyDict_SetItem(m, zU, zV, a5)
	a = m.M
	if !(kV <= zW) {
		b = 444
		c = a5
		d = kV
		goto a
	}
	kX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kX {
		goto a4
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = kY
	if kY != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a4:
	zX = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[321])))
	a6 = Fn3192(m, zY)
	a = m.M
	if a6 == 0 {
		e = g
		f = 445
		goto b
	}
	kZ = 0
	k0 = m.G1
	zZ = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[280])))
	z0 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[460])))
	z1 = m.Env.PyDict_SetItem(m, zZ, z0, a6)
	a = m.M
	if !(kZ <= z1) {
		b = 445
		c = a6
		d = kZ
		goto a
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < k1 {
		goto a5
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = k2
	if k2 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a5:
	z2 = m.G1
	z3 = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[325])))
	a7 = Fn3192(m, z3)
	a = m.M
	if a7 == 0 {
		e = g
		f = 446
		goto b
	}
	k3 = 0
	k4 = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[280])))
	z5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[461])))
	z6 = m.Env.PyDict_SetItem(m, z4, z5, a7)
	a = m.M
	if !(k3 <= z6) {
		b = 446
		c = a7
		d = k3
		goto a
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < k5 {
		goto a6
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = k6
	if k6 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a6:
	z7 = m.G1
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[326])))
	a8 = Fn3192(m, z8)
	a = m.M
	if a8 == 0 {
		e = g
		f = 447
		goto b
	}
	k7 = 0
	k8 = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[280])))
	Aa = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[462])))
	Ab = m.Env.PyDict_SetItem(m, z9, Aa, a8)
	a = m.M
	if !(k7 <= Ab) {
		b = 447
		c = a8
		d = k7
		goto a
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < k9 {
		goto a7
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = la
	if la != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a7:
	Ac = m.G1
	Ad = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[323])))
	a9 = Fn3192(m, Ad)
	a = m.M
	if a9 == 0 {
		e = g
		f = 448
		goto b
	}
	lb = 0
	lc = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[280])))
	Af = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[463])))
	Ag = m.Env.PyDict_SetItem(m, Ae, Af, a9)
	a = m.M
	if !(lb <= Ag) {
		b = 448
		c = a9
		d = lb
		goto a
	}
	ld = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ld {
		goto a8
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = le
	if le != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a8:
	Ah = m.G1
	Ai = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[328])))
	ba = Fn3192(m, Ai)
	a = m.M
	if ba == 0 {
		e = g
		f = 449
		goto b
	}
	lf = 0
	lg = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[280])))
	Ak = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[464])))
	Al = m.Env.PyDict_SetItem(m, Aj, Ak, ba)
	a = m.M
	if !(lf <= Al) {
		b = 449
		c = ba
		d = lf
		goto a
	}
	lh = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < lh {
		goto a9
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = li
	if li != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
a9:
	Am = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[330])))
	bb = Fn3192(m, An)
	a = m.M
	if bb == 0 {
		e = g
		f = 450
		goto b
	}
	lj = 0
	lk = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[280])))
	Ap = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[465])))
	Aq = m.Env.PyDict_SetItem(m, Ao, Ap, bb)
	a = m.M
	if !(lj <= Aq) {
		b = 450
		c = bb
		d = lj
		goto a
	}
	ll = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ll {
		goto ba
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = lm
	if lm != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ba:
	Ar = m.G1
	As = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[331])))
	bc = Fn3192(m, As)
	a = m.M
	if bc == 0 {
		e = g
		f = 451
		goto b
	}
	ln = 0
	lo = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[280])))
	Au = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[466])))
	Av = m.Env.PyDict_SetItem(m, At, Au, bc)
	a = m.M
	if !(ln <= Av) {
		b = 451
		c = bc
		d = ln
		goto a
	}
	lp = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lp {
		goto bb
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lq
	if lq != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bb:
	Aw = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[332])))
	bd = Fn3192(m, Ax)
	a = m.M
	if bd == 0 {
		e = g
		f = 452
		goto b
	}
	lr = 0
	ls = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[280])))
	Az = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[467])))
	AA = m.Env.PyDict_SetItem(m, Ay, Az, bd)
	a = m.M
	if !(lr <= AA) {
		b = 452
		c = bd
		d = lr
		goto a
	}
	lt = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lt {
		goto bc
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = lu
	if lu != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bc:
	AB = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[333])))
	be = Fn3192(m, AC)
	a = m.M
	if be == 0 {
		e = g
		f = 453
		goto b
	}
	lv = 0
	lw = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[280])))
	AE = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[468])))
	AF = m.Env.PyDict_SetItem(m, AD, AE, be)
	a = m.M
	if !(lv <= AF) {
		b = 453
		c = be
		d = lv
		goto a
	}
	lx = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lx {
		goto bd
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ly
	if ly != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bd:
	AG = m.G1
	AH = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[335])))
	bf = Fn3192(m, AH)
	a = m.M
	if bf == 0 {
		e = g
		f = 454
		goto b
	}
	lz = 0
	lA = m.G1
	AI = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[280])))
	AJ = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[469])))
	AK = m.Env.PyDict_SetItem(m, AI, AJ, bf)
	a = m.M
	if !(lz <= AK) {
		b = 454
		c = bf
		d = lz
		goto a
	}
	lB = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < lB {
		goto be
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = lC
	if lC != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
be:
	AL = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[336])))
	bg = Fn3192(m, AM)
	a = m.M
	if bg == 0 {
		e = g
		f = 455
		goto b
	}
	lD = 0
	lE = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[280])))
	AO = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[470])))
	AP = m.Env.PyDict_SetItem(m, AN, AO, bg)
	a = m.M
	if !(lD <= AP) {
		b = 455
		c = bg
		d = lD
		goto a
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < lF {
		goto bf
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = lG
	if lG != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bf:
	AQ = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[338])))
	bh = Fn3192(m, AR)
	a = m.M
	if bh == 0 {
		e = g
		f = 456
		goto b
	}
	lH = 0
	lI = m.G1
	AS = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[280])))
	AT = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[471])))
	AU = m.Env.PyDict_SetItem(m, AS, AT, bh)
	a = m.M
	if !(lH <= AU) {
		b = 456
		c = bh
		d = lH
		goto a
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < lJ {
		goto bg
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = lK
	if lK != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bg:
	AV = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[297])))
	bi = Fn3192(m, AW)
	a = m.M
	if bi == 0 {
		e = g
		f = 457
		goto b
	}
	lL = 0
	lM = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[280])))
	AY = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[472])))
	AZ = m.Env.PyDict_SetItem(m, AX, AY, bi)
	a = m.M
	if !(lL <= AZ) {
		b = 457
		c = bi
		d = lL
		goto a
	}
	lN = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < lN {
		goto bh
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = lO
	if lO != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bh:
	A0 = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[377])))
	bj = Fn3192(m, A1)
	a = m.M
	if bj == 0 {
		e = g
		f = 458
		goto b
	}
	lP = 0
	lQ = m.G1
	A2 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[280])))
	A3 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[473])))
	A4 = m.Env.PyDict_SetItem(m, A2, A3, bj)
	a = m.M
	if !(lP <= A4) {
		b = 458
		c = bj
		d = lP
		goto a
	}
	lR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < lR {
		goto bi
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = lS
	if lS != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bi:
	A5 = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[299])))
	bk = Fn3192(m, A6)
	a = m.M
	if bk == 0 {
		e = g
		f = 459
		goto b
	}
	lT = 0
	lU = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[280])))
	A8 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[474])))
	A9 = m.Env.PyDict_SetItem(m, A7, A8, bk)
	a = m.M
	if !(lT <= A9) {
		b = 459
		c = bk
		d = lT
		goto a
	}
	lV = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < lV {
		goto bj
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = lW
	if lW != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bj:
	Ba = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[303])))
	bl = Fn3192(m, Bb)
	a = m.M
	if bl == 0 {
		e = g
		f = 460
		goto b
	}
	lX = 0
	lY = m.G1
	Bc = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[280])))
	Bd = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[475])))
	Be = m.Env.PyDict_SetItem(m, Bc, Bd, bl)
	a = m.M
	if !(lX <= Be) {
		b = 460
		c = bl
		d = lX
		goto a
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < lZ {
		goto bk
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = l1
	if l1 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bk:
	Bf = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[334])))
	bm = Fn3192(m, Bg)
	a = m.M
	if bm == 0 {
		e = g
		f = 461
		goto b
	}
	l2 = 0
	l3 = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[280])))
	Bi = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[476])))
	Bj = m.Env.PyDict_SetItem(m, Bh, Bi, bm)
	a = m.M
	if !(l2 <= Bj) {
		b = 461
		c = bm
		d = l2
		goto a
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < l4 {
		goto bl
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = l5
	if l5 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bl:
	Bk = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[305])))
	bn = Fn3192(m, Bl)
	a = m.M
	if bn == 0 {
		e = g
		f = 462
		goto b
	}
	l6 = 0
	l7 = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[280])))
	Bn = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[477])))
	Bo = m.Env.PyDict_SetItem(m, Bm, Bn, bn)
	a = m.M
	if !(l6 <= Bo) {
		b = 462
		c = bn
		d = l6
		goto a
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < l8 {
		goto bm
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = l9
	if l9 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bm:
	Bp = m.G1
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[424])))
	bo = Fn3192(m, Bq)
	a = m.M
	if bo == 0 {
		e = g
		f = 463
		goto b
	}
	ma = 0
	mb = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[280])))
	Bs = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[478])))
	Bt = m.Env.PyDict_SetItem(m, Br, Bs, bo)
	a = m.M
	if !(ma <= Bt) {
		b = 463
		c = bo
		d = ma
		goto a
	}
	mc = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < mc {
		goto bn
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = md
	if md != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bn:
	Bu = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[306])))
	bp = Fn3192(m, Bv)
	a = m.M
	if bp == 0 {
		e = g
		f = 464
		goto b
	}
	me = 0
	mf = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[280])))
	Bx = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[479])))
	By = m.Env.PyDict_SetItem(m, Bw, Bx, bp)
	a = m.M
	if !(me <= By) {
		b = 464
		c = bp
		d = me
		goto a
	}
	mg = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < mg {
		goto bo
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = mh
	if mh != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bo:
	Bz = m.G1
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[427])))
	bq = Fn3192(m, BA)
	a = m.M
	if bq == 0 {
		e = g
		f = 465
		goto b
	}
	mi = 0
	mj = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[280])))
	BC = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[480])))
	BD = m.Env.PyDict_SetItem(m, BB, BC, bq)
	a = m.M
	if !(mi <= BD) {
		b = 465
		c = bq
		d = mi
		goto a
	}
	mk = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < mk {
		goto bp
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ml
	if ml != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bp:
	BE = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[307])))
	br = Fn3192(m, BF)
	a = m.M
	if br == 0 {
		e = g
		f = 466
		goto b
	}
	mm = 0
	mn = m.G1
	BG = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[280])))
	BH = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[481])))
	BI = m.Env.PyDict_SetItem(m, BG, BH, br)
	a = m.M
	if !(mm <= BI) {
		b = 466
		c = br
		d = mm
		goto a
	}
	mo = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < mo {
		goto bq
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = mp
	if mp != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bq:
	BJ = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[308])))
	bs = Fn3192(m, BK)
	a = m.M
	if bs == 0 {
		e = g
		f = 467
		goto b
	}
	mq = 0
	mr = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[280])))
	BM = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[482])))
	BN = m.Env.PyDict_SetItem(m, BL, BM, bs)
	a = m.M
	if !(mq <= BN) {
		b = 467
		c = bs
		d = mq
		goto a
	}
	ms = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ms {
		goto br
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = mt
	if mt != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
br:
	BO = m.G1
	BP = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[431])))
	bt = Fn3192(m, BP)
	a = m.M
	if bt == 0 {
		e = g
		f = 468
		goto b
	}
	mu = 0
	mv = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[280])))
	BR = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[483])))
	BS = m.Env.PyDict_SetItem(m, BQ, BR, bt)
	a = m.M
	if !(mu <= BS) {
		b = 468
		c = bt
		d = mu
		goto a
	}
	mw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mw {
		goto bs
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mx
	if mx != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bs:
	BT = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[433])))
	bu = Fn3192(m, BU)
	a = m.M
	if bu == 0 {
		e = g
		f = 469
		goto b
	}
	my = 0
	mz = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[280])))
	BW = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[484])))
	BX = m.Env.PyDict_SetItem(m, BV, BW, bu)
	a = m.M
	if !(my <= BX) {
		b = 469
		c = bu
		d = my
		goto a
	}
	mA = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < mA {
		goto bt
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = mB
	if mB != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bt:
	BY = m.G1
	BZ = *(*int32)(unsafe.Add(a, uint32(BY)+uint32(_consts[312])))
	bv = Fn3192(m, BZ)
	a = m.M
	if bv == 0 {
		e = g
		f = 470
		goto b
	}
	mC = 0
	mD = m.G1
	B0 = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[280])))
	B1 = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[485])))
	B2 = m.Env.PyDict_SetItem(m, B0, B1, bv)
	a = m.M
	if !(mC <= B2) {
		b = 470
		c = bv
		d = mC
		goto a
	}
	mE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mE {
		goto bu
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = mF
	if mF != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bu:
	B3 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[436])))
	bw = Fn3192(m, B4)
	a = m.M
	if bw == 0 {
		e = g
		f = 471
		goto b
	}
	mG = 0
	mH = m.G1
	B5 = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[280])))
	B6 = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[486])))
	B7 = m.Env.PyDict_SetItem(m, B5, B6, bw)
	a = m.M
	if !(mG <= B7) {
		b = 471
		c = bw
		d = mG
		goto a
	}
	mI = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < mI {
		goto bv
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = mJ
	if mJ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bv:
	B8 = m.G1
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[313])))
	bx = Fn3192(m, B9)
	a = m.M
	if bx == 0 {
		e = g
		f = 472
		goto b
	}
	mK = 0
	mL = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[280])))
	Cb = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[487])))
	Cc = m.Env.PyDict_SetItem(m, Ca, Cb, bx)
	a = m.M
	if !(mK <= Cc) {
		b = 472
		c = bx
		d = mK
		goto a
	}
	mM = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < mM {
		goto bw
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = mN
	if mN != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bw:
	Cd = m.G1
	Ce = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[439])))
	by = Fn3192(m, Ce)
	a = m.M
	if by == 0 {
		e = g
		f = 473
		goto b
	}
	mO = 0
	mP = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[280])))
	Cg = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[488])))
	Ch = m.Env.PyDict_SetItem(m, Cf, Cg, by)
	a = m.M
	if !(mO <= Ch) {
		b = 473
		c = by
		d = mO
		goto a
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < mQ {
		goto bx
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = mR
	if mR != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bx:
	Ci = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[317])))
	bz = Fn3192(m, Cj)
	a = m.M
	if bz == 0 {
		e = g
		f = 474
		goto b
	}
	mS = 0
	mT = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[280])))
	Cl = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[489])))
	Cm = m.Env.PyDict_SetItem(m, Ck, Cl, bz)
	a = m.M
	if !(mS <= Cm) {
		b = 474
		c = bz
		d = mS
		goto a
	}
	mU = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < mU {
		goto by
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = mV
	if mV != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
by:
	Cn = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[318])))
	bA = Fn3192(m, Co)
	a = m.M
	if bA == 0 {
		e = g
		f = 475
		goto b
	}
	mW = 0
	mX = m.G1
	Cp = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[280])))
	Cq = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[490])))
	Cr = m.Env.PyDict_SetItem(m, Cp, Cq, bA)
	a = m.M
	if !(mW <= Cr) {
		b = 475
		c = bA
		d = mW
		goto a
	}
	mY = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < mY {
		goto bz
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = mZ
	if mZ != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bz:
	bB = m.Env.PyDict_New(m)
	a = m.M
	if bB == 0 {
		goto c
	}
	m0 = 0
	m1 = m.G1
	Cs = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[280])))
	Ct = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[491])))
	Cu = m.Env.PyDict_SetItem(m, Cs, Ct, bB)
	a = m.M
	if !(m0 <= Cu) {
		b = 1
		c = bB
		d = m0
		goto a
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < m2 {
		goto d
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = m3
	if m3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	goto d
bD:
	CC = m.Env.PyErr_Occurred(m)
	a = m.M
	if CC != 0 {
		goto d
	}
	CD = m.G1
	CE = m.G3
	CF = *(*int32)(unsafe.Add(a, uint32(CE)))
	m.Env.PyErr_SetString(m, CF, CD+36419)
	a = m.M
	goto d
bF:
	nf = 0
	goto bG
}
