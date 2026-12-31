//go:build !arm64 && !amd64

package p37

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p36"
	"unsafe"
)

func Fn1175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fc, n4, b, fd, n5, fe, n6, ff, n7, n8, O, n9, fg, oa, ob, fh int32
	var fi, fj, oc, ce, fk, bD, od, oe, fl, cf, of, c0, cg, ch, ci, fm int32
	var cj, f, bE, fn, n, j, fo, aC, fp, fq, fr, aD, aE, aF, P, aa int32
	var fs, ft, fu, fv, fw, aL, c1, aM, c2, r, u, v, w, aN, og, oh int32
	var fx, oi, c3, fy, c4, fz, c5, fA, ck, c6, fB, oj, ok, ol, om, fC int32
	var fD, fE, fF, fG, fH, o, cl, fI, on, oo, fJ, fK, c7, fL, op, fM int32
	var c8, fN, fO, bF, fP, oq, or, os, ot, c9, da, fQ, ou, ov, ow, db int32
	var fR, dc, fS, fT, fU, ox, oy, Q, fV, fW, dd, oz, de, bi, fX, fY int32
	var fZ, f0, oA, df, oB, oC, f1, oD, oE, f2, f3, f4, h, f5, f6, f7 int32
	var i, f8, f9, dg, oF, ga, ag, gb, gc, oG, oH, ab, gd, dh, ge, gf int32
	var gg, oI, gh, gi, oJ, oK, R, gj, di, gk, gl, gm, bG, gn, oL, gp int32
	var oM, oN, oO, oP, oQ, gq, gr, dj, gs, oR, oS, oT, gt, gu, gv, bj int32
	var oU, gw, oV, bk, gx, gy, dk, oW, oX, gz, gA, gB, gC, gD, oY, dl int32
	var gE, oZ, o0, ac, gF, gG, bH, bI, bJ, o1, dm, aX, o2, gH, dn, gI int32
	var do, gJ, o3, aY, x, y, gK, o4, o5, bl, gL, gM, o6, gN, gO, gP int32
	var gQ, gR, gS, gT, gU, gV, o7, aO, gW, gX, gY, o8, dp, o9, bK, gZ int32
	var dq, cm, g0, g1, dr, pa, g2, pb, g3, aZ, a0, a1, aP, pc, g4, pd int32
	var pe, pf, pg, ph, ds, pi, g5, dt, g6, pj, g7, du, g8, pk, pl, dv int32
	var dw, pm, dx, pn, bL, g9, ha, po, pp, pq, pr, ps, hb, hc, pt, pu int32
	var pv, pw, px, hd, he, aG, py, hf, pz, hg, pA, pB, aH, pC, dy, hh int32
	var hi, pD, pE, dz, dA, hj, hk, hl, hm, bm, hn, ho, bM, ah, hp, hq int32
	var hr, hs, pF, ht, pG, pH, pI, pJ, pK, hu, hv, hw, hx, hy, pL, dB int32
	var hz, pM, pN, cn, hA, hB, pO, dC, hC, pP, pQ, co, hD, hE, pR, dD int32
	var hF, pS, pT, cp, hG, hH, hI, hJ, hK, s, t, cq, hL, hM, hN, cr int32
	var hO, hP, hQ, cs, hR, hS, hT, ct, hU, hV, hW, hX, hY, hZ, h0, h1 int32
	var pU, dE, pV, bN, h2, h3, pW, pX, pY, h4, pZ, dF, p0, a2, p1, h5 int32
	var p2, h6, p3, p4, z, p5, h7, h8, h9, ia, ib, ic, p6, aQ, id, p7 int32
	var p8, aR, ie, ig, ih, ii, ij, ik, il, p9, im, in, qa, bn, io, qb int32
	var qc, aS, ip, iq, qd, ir, qe, qf, dG, qg, qh, qi, qj, is, it, iu int32
	var dH, bO, bP, cu, cv, cw, cx, iv, cy, iw, ix, iy, iz, iA, iB, iC int32
	var aI, qk, ql, cz, dI, iD, iE, iF, iG, bQ, iH, iI, iJ, qm, cA, iK int32
	var iL, iM, iN, qn, iO, bR, iP, qo, qp, a3, iQ, iR, iS, iT, iU, qq int32
	var iV, qr, qs, dJ, qt, qu, qv, qw, iW, iX, iY, iZ, i0, i1, i2, i3 int32
	var dK, dL, dM, dN, dO, dP, bo, bp, p, aT, S, T, bq, qx, dQ, qy int32
	var i4, i5, i6, aU, qz, i7, q, qA, qB, dR, i8, qC, bS, dS, i9, dT int32
	var ja, jb, jc, jd, bT, je, dU, dV, dW, qD, qE, dX, jf, qF, qG, qH int32
	var qI, dY, qJ, jg, qK, qL, qM, bU, jh, ji, aJ, a4, jj, jk, jl, br int32
	var qN, cB, jm, qO, bs, jn, jo, bt, qP, jp, jq, dZ, qQ, qR, jr, js int32
	var qS, d0, jt, d1, qT, qU, bV, ju, d2, jv, jw, jx, jy, qV, ai, d3 int32
	var qW, qX, jz, cC, jA, qY, qZ, jB, q0, jC, q1, jD, cD, jE, jF, jG int32
	var jH, q2, d4, jI, q3, q4, d5, jJ, jK, jL, q5, d6, d7, jM, jN, U int32
	var e, ad, aj, ae, ak, al, c, V, q6, q7, q8, q9, ra, jO, jP, jQ int32
	var rb, cE, jR, rc, rd, jS, d8, re, bW, rf, jT, jU, jV, cF, rg, jW int32
	var cG, rh, ri, rj, rk, jX, rl, jY, rm, g, jZ, j0, j1, rn, ro, bu int32
	var d9, j2, j3, j4, rp, rq, rr, rs, rt, ru, rv, rw, j5, j6, rx, a5 int32
	var ry, j7, rz, bX, j8, j9, ka, ea, kb, kc, kd, rA, eb, ke, rB, rC int32
	var kf, kg, kh, A, B, rD, ki, kj, rE, rF, kk, ec, rG, kl, km, rH int32
	var rI, rJ, rK, rL, rM, rN, rO, kn, ko, rP, W, rQ, kp, kq, kr, ks int32
	var kt, X, ku, kv, kw, ed, kx, ky, kz, ee, ef, rR, a6, d, kA, a7 int32
	var kB, bY, rS, k, kC, kD, rT, eg, kE, kF, kG, kH, rU, eh, rV, bZ int32
	var kI, kJ, rW, rX, rY, rZ, r0, kK, kL, aK, r1, kM, r2, kN, r3, r4 int32
	var C, r5, kO, kP, kQ, kR, kS, r6, a8, kT, r7, r8, l, kU, kV, kW int32
	var kX, kY, kZ, k0, r9, k1, k2, ei, sa, ej, k3, bv, sb, sc, aV, k4 int32
	var k5, k6, k7, sd, se, k8, ek, sf, k9, la, sg, sh, si, sj, sk, sl int32
	var sm, sn, so, bw, lb, sp, sq, Y, lc, ld, sr, el, le, ss, st, em int32
	var su, sv, sw, sx, sy, sz, lf, cH, lg, sA, sB, lh, sC, li, sD, lj int32
	var cI, lk, ll, lm, ln, sE, en, lo, sF, sG, aW, lp, lq, lr, sH, sI int32
	var bx, eo, ls, lt, lu, sJ, sK, sL, sM, sN, sO, sP, sQ, lv, lw, sR int32
	var a9, sS, ep, lx, ly, sT, ba, lz, lA, lB, lC, eq, sU, lD, b0, sV int32
	var Z, lE, lF, sW, lG, sX, sY, sZ, s0, s1, cJ, s2, lH, lI, lJ, lK int32
	var lL, lM, lN, s3, s4, s5, s6, s7, lO, lP, lQ, by, s8, lR, lS, s9 int32
	var bz, lT, lU, er, ta, tb, lV, lW, lX, lY, lZ, l4, l5, l6, l7, l8 int32
	var l9, ma, mb, mc, md, am, tc, me, mf, mg, es, et, td, cK, cL, cM int32
	var cN, te, tf, tg, th, ti, mh, mi, mj, eu, tj, mk, ml, mm, mn, mo int32
	var mp, mq, bA, bB, bC, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB int32
	var mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, ev, ew, ex, ey, ez int32
	var eA, cO, cP, cQ, cR, mN, mO, mP, mQ, mR, eB, eC, eD, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, mS, e2, e3, D, E, F, G, mT, mU, mV, cS int32
	var cT, cU, cV, cW, mW, mX, mY, mZ, bb, bc, bd, be, bf, m0, e4, e5 int32
	var e6, e7, e8, e9, fa, bg, bh, fb, m1, m2, m3, m4, m5, m6, m7, m8 int32
	var m9, na, nb, nc, nd, af, an, H, ao, ap, aq, I, ar, J, K, L int32
	var N, as, at, au, av, aw, ax, ay, az, aA, aB, cX, ne, nf, ng, nh int32
	var cY, ni, nj, cZ, nk, nl, nm, nn, no, np, nq, nr, ns, nt, tk, nu int32
	var b1, nv, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, nw, nx int32
	var ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN int32
	var nO, nP, nQ, nR, nS, nT, nU, nV int32
	var tl, tm, nW, nX, tn, to, nY, nZ, tp, tq, n0, n1, tr, ts, n2, n3 int64
	var tt, tu, tv, tw float64
	_, _, _, _, _, _, _, _ = os, ow, oT, qj, qw, sx, s1, ti
	fc = 0
	n4 = m.G0
	b = n4 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fd {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fd + 1
cc:
	n5 = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[0])))
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(n6)+72))
	if ff == 0 {
		goto cd
	}
	n7 = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, l0, fe)
	a = m.M
	O = n7
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = O
	n9 = m.G1
	if O != 0 {
		goto cf
	}
	fk = n9 + 2244
cg:
	bD = 0
	m7 = fk
	m8 = bD
	m9 = 3158
	na = bD
	nb = bD
	nc = bD
	nd = bD
ch:
	af = 0
	an = l2
	H = b
	ao = af
	ap = 0
	aq = m7
	I = m8
	ar = m9
	J = na
	K = nb
	L = nc
	N = nd
	as = af
	at = af
	au = af
	av = af
	aw = af
	ax = af
	ay = af
	az = af
	aA = af
	aB = af
b:
	cX = *(*int32)(unsafe.Add(a, uint32(H)+156))
	if cX == 0 {
		goto y
	}
	ne = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ne {
		goto y
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = nf
	if nf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
y:
	if I == 0 {
		goto z
	}
	ng = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ng {
		goto z
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = nh
	if nh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	cY = *(*int32)(unsafe.Add(a, uint32(H)+152))
	if cY == 0 {
		goto A
	}
	ni = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ni {
		goto A
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = nj
	if nj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
A:
	cZ = *(*int32)(unsafe.Add(a, uint32(H)+148))
	if cZ == 0 {
		goto B
	}
	nk = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < nk {
		goto B
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = nl
	if nl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
B:
	if N == 0 {
		goto C
	}
	nm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < nm {
		goto C
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = nn
	if nn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
C:
	if L == 0 {
		goto D
	}
	no = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < no {
		goto D
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = np
	if np != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	if K == 0 {
		goto E
	}
	nq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < nq {
		goto E
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = nr
	if nr != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	if J == 0 {
		goto F
	}
	ns = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ns {
		goto F
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = nt
	if nt != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	tk = m.G1
	Fn780(m, tk+19413, ar, aq)
	a = m.M
	nu = 0
	b1 = an
	nv = H
	b2 = ao
	b3 = ap
	b4 = as
	b5 = at
	b6 = au
	b7 = av
	b8 = aw
	b9 = ax
	ca = ay
	cb = az
	cc = aA
	cd = aB
ci:
	if cc == 0 {
		goto G
	}
	nw = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < nw {
		goto G
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = nx
	if nx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
G:
	if b2 == 0 {
		goto H
	}
	ny = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ny {
		goto H
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = nz
	if nz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
H:
	if cb == 0 {
		goto I
	}
	nA = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < nA {
		goto I
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = nB
	if nB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
I:
	if ca == 0 {
		goto J
	}
	nC = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < nC {
		goto J
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = nD
	if nD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
J:
	if b9 == 0 {
		goto K
	}
	nE = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < nE {
		goto K
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = nF
	if nF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
K:
	if cd == 0 {
		goto L
	}
	nG = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < nG {
		goto L
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = nH
	if nH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
L:
	if b8 == 0 {
		goto M
	}
	nI = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < nI {
		goto M
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = nJ
	if nJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
M:
	if b7 == 0 {
		goto N
	}
	nK = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < nK {
		goto N
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = nL
	if nL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
N:
	if b6 == 0 {
		goto O
	}
	nM = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < nM {
		goto O
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = nN
	if nN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
O:
	if b3 == 0 {
		goto P
	}
	nO = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < nO {
		goto P
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = nP
	if nP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
P:
	if b5 == 0 {
		goto Q
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < nQ {
		goto Q
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = nR
	if nR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
Q:
	if b4 == 0 {
		goto R
	}
	nS = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < nS {
		goto R
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = nT
	if nT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
R:
	if b1 == 0 {
		goto S
	}
	nU = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < nU {
		goto S
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = nV
	if nV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
S:
	m.G0 = nv + 160
	return nu
cd:
	n8 = m.Env.PyObject_GetAttr(m, l0, fe)
	a = m.M
	O = n8
	goto ce
l:
	fn = b + 132
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = n
	j = l2
	fo = n
	aC = n
	fp = n
	fq = cj
	fr = n
	aD = n
	aE = n
	aF = n
	P = n
	aa = n
	fs = n
	ft = n
	fu = n
	fv = n
	fw = n
cj:
	aL = fo
	c1 = fp
	aM = fq
	c2 = fr
	r = fs
	u = ft
	v = fu
	w = fv
	aN = fw
aD:
	if bE != 0 {
		goto ck
	}
	og = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oh = m.G11
	fx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if og != oh {
		goto cl
	}
	if fx <= aM {
		goto m
	}
	oi = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(oi+aM<<2)))
	fy = *(*int32)(unsafe.Add(a, uint32(c3)))
	if fy < 1073741824 {
		c5 = c3
		fA = fy
		goto aE
	}
	ck = c3
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ck
	o = ck
	cl = aM + 1
cm:
	fI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	on = m.G13
	if fI == on {
		goto cn
	}
	oo = m.G11
	if fI != oo {
		goto co
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fJ != 2 {
		bF = fJ
		goto aG
	}
	fK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < fL {
		fM = fK
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = fL + 1
	op = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fM = op
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fN {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fN + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c8
aH:
	fT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fT {
		goto aI
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fU
	if fU != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ox = *(*int32)(unsafe.Add(a, uint32(b)+152))
	h = ox
T:
	if aN == 0 {
		goto U
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f5 {
		goto U
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = f6
	if f6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
U:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f7
	i = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aL == f7 {
		goto V
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < f8 {
		goto V
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f9
	if f9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
V:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dg
	oF = m.G1
	ga = 3164
	ag = Fn948(m, l1, -1, 1)
	a = m.M
	if ag != 0 {
		goto cr
	}
	bb = oF + 2244
	bc = ga
	bd = dg
	be = v
	bf = w
d:
	m0 = 0
	e4 = bb
	e5 = bc
	e6 = bd
	e7 = m0
	e8 = m0
	e9 = be
	fa = bf
aJ:
	an = j
	H = b
	ao = i
	ap = aC
	aq = e4
	I = f
	ar = e5
	J = e6
	K = e7
	L = e8
	N = 0
	as = aD
	at = aE
	au = aF
	av = P
	aw = aa
	ax = u
	ay = e9
	az = fa
	aA = h
	aB = r
	goto b
aK:
	if 1073741823 < c0 {
		cj = cg
		f = ch
		bE = ci
		goto l
	}
	fm = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fm
	if fm != 0 {
		cj = cg
		f = ch
		bE = ci
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	cj = cg
	f = ch
	bE = ci
	goto l
cs:
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(oe)+112))
	if fl != 0 {
		goto ct
	}
	cf = 0
	m7 = od + 2244
	m8 = ce
	m9 = 3158
	na = cf
	nb = cf
	nc = cf
	nd = cf
	goto ch
cf:
	fg = *(*int32)(unsafe.Add(a, uint32(O)+4))
	oa = m.G11
	if fg == oa {
		goto cu
	}
	ob = m.G13
	if fg != ob {
		goto cv
	}
cu:
	fh = *(*int32)(unsafe.Add(a, uint32(O)))
	if fh <= 1073741823 {
		goto cw
	}
	cj = 0
	f = O
	bE = 0
	goto l
cv:
	oc = m.G1
	ce = m.Env.PyObject_GetIter(m, O)
	a = m.M
	if ce != 0 {
		goto cs
	}
	fk = oc + 2244
	goto cg
cw:
	fi = fh + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = fi
	fj = 0
	c0 = fi
	cg = fj
	ch = O
	ci = fj
	goto aK
ct:
	of = *(*int32)(unsafe.Add(a, uint32(O)))
	c0 = of
	cg = -1
	ch = ce
	ci = fl
	goto aK
aL:
	an = j
	H = b
	ao = aL
	ap = aC
	aq = m1
	I = f
	ar = m2
	J = m3
	K = m4
	L = m5
	N = m6
	as = aD
	at = aE
	au = aF
	av = P
	aw = aa
	ax = u
	ay = v
	az = w
	aA = aN
	aB = r
	goto b
c:
	fb = 0
	m1 = bg
	m2 = 3158
	m3 = bh
	m4 = fb
	m5 = fb
	m6 = fb
	goto aL
aM:
	mZ = 0
	e4 = mX
	e5 = mY
	e6 = mZ
	e7 = bG
	e8 = mZ
	e9 = v
	fa = w
	goto aJ
aN:
	mX = mW
	mY = 3165
	goto aM
n:
	an = j
	H = b
	ao = i
	ap = aC
	aq = cS
	I = f
	ar = cT
	J = cU
	K = cV
	L = cW
	N = 0
	as = aD
	at = aE
	au = aF
	av = P
	aw = aa
	ax = u
	ay = ac
	az = l3
	aA = h
	aB = r
	goto b
aO:
	mV = 0
	cS = mU
	cT = iO
	cU = iU
	cV = mV
	cW = mV
	goto n
a:
	mT = 0
	an = j
	H = b
	ao = i
	ap = aC
	aq = D
	I = f
	ar = E
	J = F
	K = G
	L = mT
	N = mT
	as = aD
	at = aE
	au = aF
	av = P
	aw = aa
	ax = aT
	ay = S
	az = T
	aA = h
	aB = p
	goto b
cx:
	D = e2
	E = dQ
	F = 0
	G = e3
	goto a
m:
	fC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fC {
		goto aP
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fD
	if fD != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aP:
	fE = m.G5
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < fF {
		fH = fE
		goto cy
	}
	fG = m.G5
	*(*int32)(unsafe.Add(a, uint32(fG))) = fF + 1
	fH = fG
cy:
	nu = fH
	b1 = j
	nv = b
	b2 = aL
	b3 = aC
	b4 = aD
	b5 = aE
	b6 = aF
	b7 = P
	b8 = aa
	b9 = u
	ca = v
	cb = w
	cc = aN
	cd = r
	goto ci
ck:
	c6 = m.T0[bE].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c6
	if c6 != 0 {
		o = c6
		cl = aM
		goto cm
	}
	fB = m.Env.PyErr_Occurred(m)
	a = m.M
	if fB == 0 {
		goto m
	}
	oj = m.G1
	ok = m.G15
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = Fn804(m, fB, ol)
	a = m.M
	if om != 0 {
		goto cz
	}
	bg = oj + 2244
	bh = 0
	goto c
aE:
	*(*int32)(unsafe.Add(a, uint32(c5))) = fA + 1
	ck = c5
	goto aF
cl:
	if fx <= aM {
		goto m
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(f+16+aM<<2)))
	fz = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < fz {
		ck = c4
		goto aF
	}
	c5 = c4
	fA = fz
	goto aE
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
aQ:
	gu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gu {
		goto aR
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gv
	if gv != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if gt != 0 {
		goto aS
	}
	bj = Fn948(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bj
	oU = m.G1
	if bj != 0 {
		goto cA
	}
	mW = oU + 2244
	goto aN
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fY
	dj = m.G1
	if bi != 0 {
		goto cC
	}
	gs = 29282
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dj + gs
	oR = m.G34
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	oT = m.Env.PyErr_Format(m, oS, dj+56032, b+112)
	a = m.M
	bg = dj + 2244
	bh = df
	goto c
co:
	oy = m.G1
	Q = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if Q != 0 {
		goto cE
	}
	bg = oy + 2244
	bh = 0
	goto c
cF:
	db = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = db
	fR = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < fR {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = fR + 1
cG:
	dc = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dc
	fS = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < fS {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = fS + 1
	goto aH
aG:
	if bF < 3 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	fP = m.G1
	oq = m.G34
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	os = m.Env.PyErr_Format(m, or, fP+107293, b+80)
	a = m.M
	bg = fP + 2244
	bh = 0
	goto c
cn:
	fO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fO == 2 {
		goto cF
	}
	bF = fO
	goto aG
cH:
	ot = m.G1
	c9 = 0
	if !(c9 <= bF) {
		bg = ot + 2244
		bh = c9
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bF
	da = m.G1
	if bF == 1 {
		goto cI
	}
	fQ = 29282
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = da + fQ
	ou = m.G34
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	ow = m.Env.PyErr_Format(m, ov, da+56032, b+96)
	a = m.M
	bg = da + 2244
	bh = c9
	goto c
cI:
	fQ = 107829
	goto cJ
cE:
	fV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fV {
		goto aT
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fW
	if fW != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aT:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dd
	oz = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	de = *(*int32)(unsafe.Add(a, uint32(oz)+112))
	bi = m.T0[de].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bi
	if bi == dd {
		fY = dd
		goto cK
	}
	fX = m.T0[de].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fX
	if fX != 0 {
		goto cL
	}
	fY = 1
cK:
	fZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fZ {
		goto aU
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f0
	if f0 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aU:
	oA = m.G1
	df = 0
	oB = Fn1035(m)
	a = m.M
	if oB == df {
		goto cB
	}
	bg = oA + 2244
	bh = df
	goto c
cL:
	oC = m.G1
	f1 = 0
	oD = m.T0[de].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	oE = Fn1038(m, oD, 2)
	a = m.M
	if !(f1 <= oE) {
		f2 = 0
		m1 = oC + 2244
		m2 = 3158
		m3 = f1
		m4 = f2
		m5 = f2
		m6 = Q
		goto aL
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f3 {
		h = bi
		goto T
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f4
	if f4 != 0 {
		h = bi
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	h = bi
	goto T
cr:
	gb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gb {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = gb + 1
cM:
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gc
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ag
	ab = m.Env.PyObject_VectorcallMethod(m, oH, b+128, int32(-2147483647), gc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ab
	gd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gd {
		goto W
	}
	dh = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dh
	if dh != 0 {
		gf = dh
		goto cN
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ge {
		goto W
	}
	gf = ge
cN:
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gg
	if gg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
W:
	oI = m.G1
	if ab == 0 {
		bb = oI + 2244
		bc = ga
		bd = dg
		be = v
		bf = w
		goto d
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gh {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = gh + 1
cO:
	gi = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = oJ
	oK = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab
	R = m.Env.PyObject_VectorcallMethod(m, oK, b+128, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = R
	gj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if gj < 1073741824 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
X:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	gn = 3164
	oL = m.G1
	gp = oL + 2244
	if R != 0 {
		goto cQ
	}
	mX = gp
	mY = gn
	goto aM
cP:
	di = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = di
	if di == 0 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	gl = di
cS:
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gm
	if gm != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto X
cR:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	gk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gk {
		goto X
	}
	gl = gk
	goto cS
cQ:
	oM = m.G26
	if R == oM {
		goto aV
	}
	oN = m.G14
	if R == oN {
		goto aV
	}
	oO = m.G5
	if R != oO {
		goto cT
	}
aV:
	oP = m.G26
	gt = base.B2i32(R == oP)
	goto aQ
cT:
	oQ = m.G1
	gq = 0
	gr = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if gq <= gr {
		gt = gr
		goto aQ
	}
	bb = oQ + 2244
	bc = gn
	bd = gq
	be = v
	bf = w
	goto d
cC:
	gs = 107829
	goto cD
aS:
	gB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < gB {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = gB + 1
cU:
	if w == 0 {
		goto Y
	}
	gC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gC {
		goto Y
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gD
	if gD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	oY = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[4])))
	gE = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < gE {
		ac = dl
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = gE + 1
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[4])))
	ac = o0
cV:
	if v == 0 {
		goto Z
	}
	gF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gF {
		goto Z
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gG
	if gG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	if R != 0 {
		goto cW
	}
	bH = 3164
cX:
	if R != 0 {
		goto cY
	}
	bI = gp
cZ:
	bJ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	o1 = *(*int32)(unsafe.Add(a, uint32(bJ)+92))
	dm = o1
c0:
	aX = *(*int32)(unsafe.Add(a, uint32(dm)))
	if aX == 0 {
		goto c1
	}
	o2 = m.G5
	if aX != o2 {
		goto c2
	}
c1:
	gH = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if gH != 0 {
		dm = gH
		goto c0
	}
	dn = 0
	aY = dn
	x = dn
	y = dn
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	gK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gK {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gK + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l3
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	bl = m.Env.PyObject_VectorcallMethod(m, o5, b+128, int32(-2147483646), int32(0))
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gL {
		goto aW
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gM
	if gM != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aW:
	o6 = m.G1
	if bl == 0 {
		goto c5
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gN {
		goto aX
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gO
	if gO != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aX:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gP
	if x == gP {
		goto aa
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gQ {
		goto aa
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gR
	if gR != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	if aY == 0 {
		goto ab
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gS {
		goto ab
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gT
	if gT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ab:
	if y == 0 {
		goto ac
	}
	gU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gU {
		goto ac
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gV
	if gV != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	o7 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[6])))
	gW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gW {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gW + 1
c6:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gX
	gY = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[7])))
	dp = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[8])))
	o9 = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, o8, dp, o9)
	a = m.M
	if bK == gX {
		goto c7
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gZ {
		aI = bK
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = gZ + 1
	aI = bK
aY:
	qk = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	ql = m.G32
	if qk == ql {
		goto c8
	}
	bQ = aI
	iH = 0
	iI = fn
	iJ = -2147483647
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iH
	qm = Fn772(m, bQ, iI, iJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = qm
	cA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cA == 0 {
		goto ad
	}
	iK = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < iK {
		goto ad
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = iL
	if iL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	iM = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iM {
		goto aZ
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = iN
	if iN != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aZ:
	qn = m.G1
	iO = 3183
	bR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bR != 0 {
		goto da
	}
	iP = 0
	cS = qn + 2244
	cT = iO
	cU = iP
	cV = iP
	cW = aO
	goto n
cA:
	gw = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[2])))
	bk = m.Env.PyNumber_InPlaceAdd(m, bj, oV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bk
	if bk == 0 {
		mW = gw + 2244
		goto aN
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gx {
		goto a0
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gy
	if gy != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
a0:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dk
	oW = Fn1016(m, l1, -1, bk, 1)
	a = m.M
	oX = m.G1
	if !(dk <= oW) {
		bb = oX + 2244
		bc = 3165
		bd = dk
		be = v
		bf = w
		goto d
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gz {
		goto a1
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gA
	if gA != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	goto aS
cW:
	bH = c2
	goto cX
cY:
	bI = c1
	goto cZ
c2:
	gI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gI {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = gI + 1
db:
	do = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < gJ {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = gJ + 1
dc:
	o3 = m.Env.PyException_GetTraceback(m, aX)
	a = m.M
	aY = aX
	x = do
	y = o3
	goto c3
o:
	bq = Fn948(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bq
	qx = m.G1
	dQ = 3184
	if bq != 0 {
		goto dd
	}
	e2 = qx + 2244
	e3 = bG
a2:
	goto cx
a3:
	bo = bI
	bp = bH
	p = a3
	aT = u
	S = ac
	T = l3
	goto o
ae:
	bo = dL
	bp = dM
	p = dN
	aT = dK
	S = dO
	T = dP
	goto o
a4:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	dK = iY
	dL = iZ
	dM = i0
	dN = i1
	dO = i2
	dP = i3
	goto ae
p:
	iv = *(*int32)(unsafe.Add(a, uint32(bJ)+92))
	cy = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = aY
	if cy == 0 {
		goto af
	}
	iw = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < iw {
		goto af
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ix
	if ix != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
af:
	if x == 0 {
		goto ag
	}
	iy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iy {
		goto ag
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iz
	if iz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ag:
	iA = 0
	if y == iA {
		goto ah
	}
	iB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iB {
		goto ah
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iC
	if iC != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	cS = cv
	cT = cw
	cU = iA
	cV = cu
	cW = cx
	goto n
g:
	cu = 0
	cv = bO
	cw = bP
	cx = dr
	goto p
a5:
	bO = a0
	bP = aZ
	goto g
ai:
	py = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[9])))
	pz = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(pz)+72))
	if hg == 0 {
		goto de
	}
	pA = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, aG, hf)
	a = m.M
	aH = pA
df:
	pC = m.G1
	dy = 3173
	if aH != 0 {
		goto dg
	}
	cu = aG
	cv = pC + 2244
	cw = dy
	cx = dr
	goto p
c7:
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc == 0 {
		goto a6
	}
	pt = m.G1
	pu = m.G20
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	pw = m.Env.PyErr_GivenExceptionMatches(m, hc, pv)
	a = m.M
	if pw != 0 {
		goto dh
	}
	he = pt + 2244
di:
	cS = he
	cT = 3183
	cU = 0
	cV = bG
	cW = aO
	goto n
c5:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dq
	cm = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cm == dq {
		goto aj
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < g0 {
		goto aj
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = g1
	if g1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aj:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dr
	pa = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(bJ)+88))
	pb = m.G51
	g3 = 3169
	if g2 == 0 {
		bO = pa + 2244
		bP = g3
		goto g
	}
	if bl != 0 {
		goto dj
	}
	aZ = 3169
dk:
	if bl != 0 {
		goto dl
	}
	a0 = o6 + 2244
dm:
	a1 = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(pb)))
	if a1 == aP {
		goto ak
	}
	pc = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(pc)+84))
	if g4&67108864 == 0 {
		goto dn
	}
	pd = Fn1041(m, a1, aP)
	a = m.M
	dv = pd
a7:
	if dv == 0 {
		goto a5
	}
ak:
	dw = m.G1
	Fn780(m, dw+19413, aZ, a0)
	a = m.M
	Fn941(m, bJ, b+152, b+156, b+148)
	a = m.M
	pm = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[7])))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[10])))
	pn = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	bL = m.Env.X_PyDict_GetItem_KnownHash(m, pm, dx, pn)
	a = m.M
	if bL == 0 {
		goto do
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < g9 {
		aG = bL
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = g9 + 1
	aG = bL
	goto ai
dj:
	aZ = bH
	goto dk
dl:
	a0 = bI
	goto dm
dn:
	pe = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+84))
	if -1 < pf {
		goto q
	}
	if -1 < g4 {
		goto q
	}
	pg = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if pg&1073741824 == 0 {
		goto q
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+87)))
	if ph&64 == 0 {
		goto q
	}
	ds = *(*int32)(unsafe.Add(a, uint32(a1)+172))
	if ds == 0 {
		goto dp
	}
	pi = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	if 1 <= g5 {
		goto dq
	}
	bO = pi + 2244
	bP = g3
	goto g
q:
	pl = m.Env.PyErr_GivenExceptionMatches(m, a1, aP)
	a = m.M
	dv = pl
	goto a7
dp:
	du = a1
dr:
	if du == 0 {
		goto ds
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(du)+128))
	if g8 != aP {
		du = g8
		goto dr
	}
	goto ak
dq:
	dt = ds + 16
	g6 = g5
dt:
	pj = *(*int32)(unsafe.Add(a, uint32(dt)))
	if pj == aP {
		goto ak
	}
	g7 = g6 + -1
	if g7 != 0 {
		dt = dt + 4
		g6 = g7
		goto dt
	}
	goto a5
ds:
	pk = m.G23
	dv = base.B2i32(aP == pk)
	goto a7
do:
	ha = m.Env.PyErr_Occurred(m)
	a = m.M
	if ha == 0 {
		goto a8
	}
	po = m.G1
	pp = m.G20
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	pr = m.Env.PyErr_GivenExceptionMatches(m, ha, pq)
	a = m.M
	if pr != 0 {
		goto du
	}
	bO = po + 2244
	bP = 3173
	goto g
a8:
	ps = m.G1
	hb = Fn783(m, dx)
	a = m.M
	if hb != 0 {
		aG = hb
		goto ai
	}
	bO = ps + 2244
	bP = 3173
	goto g
du:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
a6:
	px = m.G1
	hd = Fn783(m, dp)
	a = m.M
	if hd != 0 {
		aI = hd
		goto aY
	}
	he = px + 2244
	goto di
dh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a6
de:
	pB = m.Env.PyObject_GetAttr(m, aG, hf)
	a = m.M
	aH = pB
	goto df
dg:
	hh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hh {
		goto a9
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hi
	if hi != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a9:
	pD = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	pE = m.G32
	if pD == pE {
		goto dv
	}
	bm = 0
	hn = -2147483647
	ho = fn
	bM = aH
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	ah = Fn772(m, bM, ho, hn)
	a = m.M
	if bm == 0 {
		goto al
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hp {
		goto al
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hq
	if hq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
al:
	hr = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hr {
		goto ba
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hs
	if hs != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ba:
	pF = m.G1
	if ah != 0 {
		goto dx
	}
	ht = 0
	cu = ht
	cv = pF + 2244
	cw = dy
	cx = ht
	goto p
dv:
	dz = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	hj = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < hj {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = hj + 1
dy:
	hk = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < hk {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = hk + 1
dz:
	hl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hl {
		goto bb
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hm
	if hm != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bb:
	bm = dA
	hn = 2
	ho = b + 128
	bM = dz
	goto dw
dx:
	pG = m.G26
	if ah == pG {
		goto bc
	}
	pH = m.G14
	if ah == pH {
		goto bc
	}
	pI = m.G5
	if ah != pI {
		goto dA
	}
bc:
	pJ = m.G26
	hw = base.B2i32(ah == pJ)
dB:
	hx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hx {
		goto bd
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hy
	if hy != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bd:
	if hw == 0 {
		goto dC
	}
	pL = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[11])))
	hz = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < hz {
		cn = dB
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = hz + 1
	pM = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[11])))
	cn = pN
dD:
	hA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < hA {
		goto be
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = hB
	if hB != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
be:
	pO = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[12])))
	hC = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < hC {
		co = dC
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = hC + 1
	pP = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[12])))
	co = pQ
dE:
	hD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hD {
		s = co
		t = cn
		goto r
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hE
	if hE == 0 {
		hI = ac
		hJ = co
		hK = cn
		goto bf
	}
	s = co
	t = cn
r:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cq == 0 {
		goto am
	}
	hL = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hL {
		goto am
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = hM
	if hM != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
am:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hN
	cr = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cr == hN {
		goto an
	}
	hO = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hO {
		goto an
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = hP
	if hP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
an:
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hQ
	cs = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cs == hQ {
		goto ao
	}
	hR = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hR {
		goto ao
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = hS
	if hS != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
ao:
	hT = *(*int32)(unsafe.Add(a, uint32(bJ)+92))
	ct = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = aY
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hU
	if ct == hU {
		goto ap
	}
	hV = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < hV {
		goto ap
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = hW
	if hW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
ap:
	if x == 0 {
		goto aq
	}
	hX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hX {
		goto aq
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hY
	if hY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aq:
	if y == 0 {
		goto ar
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hZ {
		goto ar
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = h0
	if h0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ar:
	h1 = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[7])))
	dE = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[13])))
	pV = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, pU, dE, pV)
	a = m.M
	if bN == 0 {
		goto dF
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < h2 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = h2 + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bN
	a2 = bN
dH:
	p1 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[14])))
	p2 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(p2)+72))
	if h6 == 0 {
		goto dI
	}
	p3 = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, a2, h5)
	a = m.M
	z = p3
dJ:
	p5 = m.G1
	h7 = 0
	h8 = 3179
	if z != 0 {
		goto dK
	}
	bb = p5 + 2244
	bc = h8
	bd = h7
	be = s
	bf = t
	goto d
dA:
	pK = m.G1
	hu = 0
	hv = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	if hu <= hv {
		hw = hv
		goto dB
	}
	cu = hu
	cv = pK + 2244
	cw = dy
	cx = ah
	goto p
bf:
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
	s = hJ
	t = hK
	goto r
dC:
	pR = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[15])))
	hF = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < hF {
		cp = dD
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = hF + 1
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[15])))
	cp = pT
dL:
	hG = *(*int32)(unsafe.Add(a, uint32(l3)))
	if !(hG <= 1073741823) {
		s = ac
		t = cp
		goto r
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = hH
	if hH != 0 {
		s = ac
		t = cp
		goto r
	}
	hI = l3
	hJ = ac
	hK = cp
	goto bf
dF:
	h3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h3 == 0 {
		goto bg
	}
	pW = m.G20
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_GivenExceptionMatches(m, h3, pX)
	a = m.M
	if pY != 0 {
		goto dM
	}
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = h4
	pZ = m.G1
	bb = pZ + 2244
	bc = 3179
	bd = h4
	be = s
	bf = t
	goto d
bg:
	dF = Fn783(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dF
	p0 = m.G1
	if dF != 0 {
		a2 = dF
		goto dH
	}
	bb = p0 + 2244
	bc = 3179
	bd = 0
	be = s
	bf = t
	goto d
dM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bg
dI:
	p4 = m.Env.PyObject_GetAttr(m, a2, h5)
	a = m.M
	z = p4
	goto dJ
dK:
	h9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < h9 {
		goto bh
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ia
	if ia != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = z
	ib = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ib {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ib + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = s
	ic = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p6
	aQ = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aQ
	if aQ == 0 {
		il = z
		goto dO
	}
	id = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < id {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = id + 1
dP:
	p7 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[18])))
	aR = m.Env.PyObject_VectorcallMethod(m, p8, b+128, int32(-2147483646), aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aR
	ie = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ie {
		goto bi
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ig
	if ig != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ih = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ih {
		goto bj
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ii
	if ii != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ij = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ij {
		goto bk
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ik
	if ik != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bk:
	if aR != 0 {
		goto dQ
	}
	il = 0
dO:
	p9 = m.G1
	e4 = p9 + 2244
	e5 = h8
	e6 = h7
	e7 = 0
	e8 = il
	e9 = s
	fa = t
	goto aJ
dQ:
	if u == 0 {
		goto as
	}
	im = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < im {
		goto as
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = in
	if in != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	qa = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[19])))
	io = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < io {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = io + 1
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	aS = m.Env.PyObject_VectorcallMethod(m, qc, b+128, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aS
	ip = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ip {
		goto bl
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iq
	if iq != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bl:
	qd = m.G1
	if aS != 0 {
		goto dS
	}
	iu = qd + 2244
dT:
	dH = 0
	an = j
	H = b
	ao = i
	ap = aC
	aq = iu
	I = f
	ar = 3181
	J = 0
	K = dH
	L = dH
	N = dH
	as = aD
	at = aE
	au = aF
	av = P
	aw = aa
	ax = aR
	ay = s
	az = t
	aA = h
	aB = r
	goto b
dS:
	ir = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	qe = m.G33
	if ir == qe {
		goto dU
	}
	qf = m.G5
	if aS != qf {
		dG = m.G1
		qg = *(*int32)(unsafe.Add(a, uint32(ir)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = dG + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = qg
		qh = m.G16
		qi = *(*int32)(unsafe.Add(a, uint32(qh)))
		qj = m.Env.PyErr_Format(m, qi, dG+29047, b+48)
		a = m.M
		iu = dG + 2244
		goto dT
	}
dU:
	if r == 0 {
		dK = aR
		dL = a0
		dM = aZ
		dN = aS
		dO = s
		dP = t
		goto ae
	}
	is = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < is {
		dK = aR
		dL = a0
		dM = aZ
		dN = aS
		dO = s
		dP = t
		goto ae
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = it
	if it == 0 {
		iY = aR
		iZ = a0
		i0 = aZ
		i1 = aS
		i2 = s
		i3 = t
		goto a4
	}
	bo = a0
	bp = aZ
	p = aS
	aT = aR
	S = s
	T = t
	goto o
c8:
	cz = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cz
	dI = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < iD {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = iD + 1
dV:
	iE = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < iE {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = iE + 1
dW:
	iF = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iF {
		goto bm
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iG
	if iG != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bm:
	bQ = dI
	iH = cz
	iI = b + 128
	iJ = 2
	goto c9
da:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	qo = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	a3 = m.Env.PyObject_VectorcallMethod(m, qp, b+128, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a3
	iQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iQ {
		goto bn
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iR
	if iR != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bn:
	iS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iS {
		goto bo
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iT
	if iT != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bo:
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = iU
	qq = m.G1
	if a3 == 0 {
		mU = qq + 2244
		goto aO
	}
	iV = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	qr = m.G33
	if iV == qr {
		goto dX
	}
	qs = m.G5
	if a3 != qs {
		dJ = m.G1
		qt = *(*int32)(unsafe.Add(a, uint32(iV)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = dJ + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = qt
		qu = m.G16
		qv = *(*int32)(unsafe.Add(a, uint32(qu)))
		qw = m.Env.PyErr_Format(m, qv, dJ+29047, b+64)
		a = m.M
		mU = dJ + 2244
		goto aO
	}
dX:
	if r == 0 {
		goto a3
	}
	iW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iW {
		goto a3
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iX
	if iX != 0 {
		bo = bI
		bp = bH
		p = a3
		aT = u
		S = ac
		T = l3
		goto o
	}
	iY = u
	iZ = bI
	i0 = bH
	i1 = a3
	i2 = ac
	i3 = l3
	goto a4
dd:
	qy = m.G1
	i4 = m.Env.PyObject_Size(m, bq)
	a = m.M
	if i4 == -1 {
		e2 = qy + 2244
		e3 = bG
		goto a2
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < i5 {
		goto bp
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = i6
	if i6 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bp:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	qz = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if i7 == -1 {
		D = qz + 2244
		E = dQ
		F = aU
		G = 0
		goto a
	}
	q = m.Env.PyLong_FromSsize_t(m, i4+i7+1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = q
	qA = m.G1
	if q == 0 {
		D = qA + 2244
		E = dQ
		F = aU
		G = 0
		goto a
	}
	qB = m.G5
	if q == qB {
		goto bq
	}
	dR = 0
	if q == j {
		aJ = q
		a4 = dR
		goto e
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	qC = m.G27
	if i8 != qC {
		goto dY
	}
	bS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bS != dS {
		goto dZ
	}
	bT = int32(uint32(bS) >> 3)
d0:
	if bT == 0 {
		aJ = q
		a4 = dR
		goto e
	}
	if bT == 1 {
		goto d1
	}
	je = bT << 2
	dU = bT
	dV = j + 8 + je
	dW = q + je + 8
d2:
	qD = *(*int32)(unsafe.Add(a, uint32(dW)))
	qE = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = qD - qE
	if uint32(dU) < 2 {
		bU = dX
		goto br
	}
	jf = -4
	if dX == 0 {
		dU = dU + -1
		dV = dV + jf
		dW = dW + jf
		goto d2
	}
	bU = dX
br:
	if bU == 0 {
		aJ = q
		a4 = dR
		goto e
	}
	if bS&2 != 0 {
		goto d3
	}
	jh = bU
d4:
	ji = jh
d5:
	aJ = q
	a4 = int32(uint32(ji) >> 31)
e:
	jj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jj {
		goto bs
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jk
	if jk != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bs:
	jl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jl
	if a4 == jl {
		goto d6
	}
	br = Fn948(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = br
	qN = m.G1
	cB = 3185
	if br != 0 {
		goto d7
	}
	D = qN + 2244
	E = cB
	F = aU
	G = 0
	goto a
d1:
	qL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	qM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bU = qL - qM
	goto br
bt:
	qJ = m.G1
	jg = 0
	if jg <= dY {
		goto d8
	}
	e2 = qJ + 2244
	e3 = jg
	goto a2
bq:
	qH = m.Env.PyObject_RichCompare(m, q, j, int32(0))
	a = m.M
	qI = Fn963(m, qH)
	a = m.M
	dY = qI
	goto bt
dY:
	qF = m.G25
	if i8 != qF {
		goto bq
	}
	qG = Fn1176(m, q, j)
	a = m.M
	dY = qG
	goto bt
dZ:
	i9 = 3
	dT = bS & i9
	ja = dS & i9
	if !(uint32(dT) <= uint32(ja)) {
		aJ = q
		a4 = 1
		goto e
	}
	if !(uint32(ja) <= uint32(dT)) {
		aJ = q
		a4 = 0
		goto e
	}
	jb = 3
	jc = int32(uint32(bS) >> (uint(jb) % 32))
	jd = (jc - int32(uint32(dS)>>(uint(jb)%32))) * (1 - dT)
	if jd != 0 {
		ji = jd
		goto d5
	}
	bT = jc
	goto d0
d8:
	qK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aJ = qK
	a4 = dY
	goto e
d3:
	jh = 0 - bU
	goto d4
bu:
	m.Env.X_Py_Dealloc(m, mS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	aL = i
	c1 = bo
	aM = cl
	c2 = bp
	r = p
	u = aT
	v = S
	w = T
	aN = h
	goto aD
d9:
	q2 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[21])))
	jI = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < jI {
		d5 = d4
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = jI + 1
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[21])))
	d5 = q4
ea:
	if aa == 0 {
		goto at
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jJ {
		goto at
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jK
	if jK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
at:
	jL = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[22])))
	d6 = m.Env.PyNumber_Add(m, T, q5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d6
	if d6 != 0 {
		goto eb
	}
	d7 = 0
	eN = j
	eO = i
	eP = aC
	eQ = jL + 2244
	eR = 3193
	eS = bV
	eT = d7
	eU = d7
	eV = d7
	eW = aD
	eX = aE
	eY = aF
	eZ = P
	e0 = aT
	e1 = d5
bv:
	an = eN
	H = b
	ao = eO
	ap = eP
	aq = eQ
	I = f
	ar = eR
	J = eS
	K = eT
	L = eU
	N = eV
	as = eW
	at = eX
	au = eY
	av = eZ
	aw = e1
	ax = e0
	ay = S
	az = T
	aA = h
	aB = p
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	aL = i
	c1 = bo
	aM = cl
	c2 = bp
	r = p
	u = aT
	v = S
	w = T
	aN = h
	goto aD
d6:
	qS = m.G1
	d0 = 3187
	jt = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if jt != -1 {
		goto ec
	}
	D = qS + 2244
	E = d0
	F = aU
	G = 0
	goto a
d7:
	jm = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[23])))
	bs = m.Env.PyNumber_Add(m, br, qO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bs
	if bs == 0 {
		D = jm + 2244
		E = cB
		F = aU
		G = 0
		goto a
	}
	jn = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jn {
		goto bw
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jo
	if jo != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bw:
	bt = m.Env.PyNumber_Add(m, bs, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bt
	qP = m.G1
	if bt == 0 {
		D = qP + 2244
		E = cB
		F = aU
		G = 0
		goto a
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jp {
		goto bx
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jq
	if jq != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bx:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dZ
	qQ = Fn1016(m, l1, -1, bt, 1)
	a = m.M
	qR = m.G1
	if !(dZ <= qQ) {
		D = qR + 2244
		E = cB
		F = dZ
		G = 0
		goto a
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jr {
		goto s
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = js
	if js != 0 {
		goto s
	}
	mS = bt
	goto bu
ec:
	d1 = m.Env.PyLong_FromSsize_t(m, jt+2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d1
	qT = m.G1
	if d1 == 0 {
		D = qT + 2244
		E = d0
		F = aU
		G = 0
		goto a
	}
	qU = m.G1
	bV = 0
	ju = Fn1157(m, d1, j)
	a = m.M
	if !(bV <= ju) {
		D = qU + 2244
		E = d0
		F = bV
		G = 0
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jv = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < jv {
		goto by
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = jw
	if jw != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
by:
	jx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jx
	if ju == jx {
		goto d9
	}
	jy = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[23])))
	ai = m.Env.PyUnicode_Concat(m, qV, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ai
	d3 = 3188
	if ai == 0 {
		D = jy + 2244
		E = d3
		F = bV
		G = 0
		goto a
	}
	qW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qX = m.G11
	if qW != qX {
		goto ed
	}
	jz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if jz <= cC {
		goto bz
	}
	if cC <= jz>>1 {
		goto bz
	}
	jA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jA {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = jA + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cC + 1
	qY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(qY+cC<<2))) = ai
t:
	jG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jG {
		goto s
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jH
	if jH == 0 {
		mS = ai
		goto bu
	}
	goto s
ed:
	jC = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l1
	jD = 0
	cD = m.Env.PyObject_VectorcallMethod(m, q1, b+128, int32(-2147483646), jD)
	a = m.M
	if cD != 0 {
		goto ef
	}
	D = jC + 2244
	E = d3
	F = jD
	G = 0
	goto a
bz:
	qZ = m.G1
	jB = 0
	q0 = m.Env.PyList_Append(m, l1, ai)
	a = m.M
	if jB <= q0 {
		goto t
	}
	D = qZ + 2244
	E = d3
	F = jB
	G = 0
	goto a
ef:
	jE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < jE {
		goto t
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jF
	if jF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	goto t
eb:
	if P == 0 {
		goto au
	}
	jM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jM {
		goto au
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jN
	if jN != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	U = j
	e = i
	ad = aC
	aj = aD
	ae = aE
	ak = aF
	al = aT
	c = d5
	V = d6
u:
	q6 = m.G26
	if e == q6 {
		goto bA
	}
	q7 = m.G14
	if e == q7 {
		goto bA
	}
	q8 = m.G5
	if e != q8 {
		goto eg
	}
bA:
	q9 = m.G26
	jQ = base.B2i32(e == q9)
eh:
	if jQ != 0 {
		goto ei
	}
	j = U
	fo = e
	aC = ad
	fp = bo
	fq = cl
	fr = bp
	aD = aj
	aE = ae
	aF = ak
	P = V
	aa = c
	fs = p
	ft = al
	fu = S
	fv = T
	fw = h
	goto cj
av:
	eN = eB
	eO = e
	eP = eC
	eQ = eD
	eR = eE
	eS = eF
	eT = eG
	eU = eH
	eV = eI
	eW = eJ
	eX = eK
	eY = eL
	eZ = V
	e0 = eM
	e1 = c
	goto bv
bB:
	eB = U
	eC = ad
	eD = mN
	eE = mO
	eF = mP
	eG = mQ
	eH = mR
	eI = 0
	eJ = aj
	eK = ae
	eL = ak
	eM = al
	goto av
v:
	mN = cO
	mO = cP
	mP = cQ
	mQ = cR
	mR = 0
	goto bB
aw:
	cO = eA
	cP = cE
	cQ = bV
	cR = 0
	goto v
ax:
	ez = 0
	eB = ev
	eC = ad
	eD = ew
	eE = ex
	eF = ez
	eG = ey
	eH = ez
	eI = ez
	eJ = aj
	eK = ae
	eL = g
	eM = al
	goto av
bC:
	an = A
	H = b
	ao = e
	ap = d
	aq = mH
	I = f
	ar = mI
	J = mJ
	K = bX
	L = mK
	N = mL
	as = mM
	at = X
	au = g
	av = V
	aw = c
	ax = a7
	ay = S
	az = T
	aA = h
	aB = p
	goto b
bD:
	mH = mD
	mI = mE
	mJ = mF
	mK = mG
	mL = 0
	mM = k
	goto bC
bE:
	mD = mA
	mE = mB
	mF = mC
	mG = 0
	goto bD
bF:
	eB = A
	eC = ms
	eD = mt
	eE = mu
	eF = mv
	eG = mw
	eH = mx
	eI = 0
	eJ = my
	eK = X
	eL = g
	eM = mz
	goto av
f:
	mr = 0
	ms = d
	mt = bA
	mu = bB
	mv = mr
	mw = mr
	mx = bC
	my = k
	mz = l
	goto bF
bG:
	ms = mk
	mt = ml
	mu = mm
	mv = mn
	mw = mo
	mx = 0
	my = mp
	mz = mq
	goto bF
bH:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eu
	tj = m.G1
	mk = mh
	ml = tj + 2244
	mm = 3204
	mn = eu
	mo = eu
	mp = mi
	mq = mj
	goto bG
ej:
	te = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = te
	tf = m.G1
	tg = m.G16
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	ti = m.Env.PyErr_Format(m, th, tf+72129, b)
	a = m.M
	mh = cK
	mi = cL
	mj = cM
	goto bH
eg:
	ra = m.G1
	jO = 0
	jP = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if jO <= jP {
		jQ = jP
		goto eh
	}
	cO = ra + 2244
	cP = 3194
	cQ = 0
	cR = jO
	goto v
ei:
	rb = m.G1
	cE = 3195
	jR = m.Env.PyObject_Size(m, h)
	a = m.M
	if jR == -1 {
		eA = rb + 2244
		goto aw
	}
	rc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rd = m.G33
	if rc != rd {
		goto ek
	}
	jS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jS {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jS + 1
el:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	bW = c
em:
	rf = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if jT != -1 {
		goto en
	}
	eA = rf + 2244
	goto aw
ek:
	d8 = m.Env.PyObject_Str(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d8
	re = m.G1
	if d8 != 0 {
		bW = d8
		goto em
	}
	eA = re + 2244
	goto aw
en:
	jU = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < jU {
		goto bI
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = jV
	if jV != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bI:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cF
	rg = m.G1
	jW = m.Env.PyObject_Size(m, V)
	a = m.M
	if jW == -1 {
		cO = rg + 2244
		cP = cE
		cQ = 0
		cR = cF
		goto v
	}
	cG = m.Env.PyLong_FromSsize_t(m, jR+jT+jW+3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cG
	rh = m.G1
	if cG == 0 {
		cO = rh + 2244
		cP = cE
		cQ = 0
		cR = cF
		goto v
	}
	ri = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	rj = m.G27
	if ri == rj {
		g = cG
		goto bJ
	}
	rk = m.G1
	jX = 0
	rl = Fn1066(m, b+148)
	a = m.M
	if jX <= rl {
		goto eo
	}
	jY = 0
	mN = rk + 2244
	mO = cE
	mP = jY
	mQ = jY
	mR = jX
	goto bB
bJ:
	if ak == 0 {
		goto ay
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jZ {
		goto ay
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = j0
	if j0 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ay:
	j1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	rn = m.G27
	ro = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[25])))
	if j1 != rn {
		goto ep
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d9&1 == 0 {
		goto eq
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < j2 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = j2 + 1
er:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bu
	j7 = bu
es:
	rz = m.G1
	bX = 0
	j8 = Fn1172(m, U, j7)
	a = m.M
	if bX <= j8 {
		goto et
	}
	j9 = rz + 2244
	ka = bX
eu:
	ev = U
	ew = j9
	ex = 3196
	ey = ka
	goto ax
eo:
	rm = *(*int32)(unsafe.Add(a, uint32(b)+148))
	g = rm
	goto bJ
et:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+148))
	kb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < kb {
		goto bK
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = kc
	if kc != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
bK:
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kd
	if j8 == kd {
		A = U
		goto ev
	}
	rA = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[26])))
	ke = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < ke {
		kf = eb
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = ke + 1
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[26])))
	kf = rC
ew:
	kg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kg {
		goto bL
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kh
	if kh != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bL:
	A = kf
ev:
	B = Fn1156(m, A, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = B
	rD = m.G1
	ki = 3202
	if B != 0 {
		goto ex
	}
	ev = A
	ew = rD + 2244
	ex = ki
	ey = bX
	goto ax
h:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a5
	ry = m.G1
	if a5 != 0 {
		j7 = a5
		goto es
	}
	j9 = ry + 2244
	ka = cF
	goto eu
ey:
	j5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if j3 != 0 {
		goto ez
	}
	j6 = j5
eA:
	rx = m.Env.PyLong_FromLong(m, j6+3)
	a = m.M
	a5 = rx
	goto h
ep:
	ru = m.G25
	if j1 != ru {
		goto eB
	}
	tt = *(*float64)(unsafe.Add(a, uint32(g)+8))
	rv = m.Env.PyFloat_FromDouble(m, base.F64_add(tt, float64(3)))
	a = m.M
	a5 = rv
	goto h
eq:
	j3 = d9 & 2
	j4 = int32(uint32(d9) >> 3)
	if j4 == 1 {
		goto ey
	}
	if j4 != 2 {
		goto eC
	}
	tl = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	tm = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	nW = tl<<30 | tm
	if j3 != 0 {
		goto eD
	}
	nX = nW
eE:
	rp = m.Env.PyLong_FromLongLong(m, nX+3)
	a = m.M
	a5 = rp
	goto h
eC:
	rq = m.G27
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+48))
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	rt = m.T0[rs].(func(*base.Module, int32, int32) int32)(m, g, bu)
	a = m.M
	a5 = rt
	goto h
eD:
	nX = 0 - nW
	goto eE
eB:
	rw = m.Env.PyNumber_Add(m, g, bu)
	a = m.M
	a5 = rw
	goto h
ez:
	j6 = 0 - j5
	goto eA
ex:
	kj = *(*int32)(unsafe.Add(a, uint32(B)+4))
	rE = m.G27
	rF = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[27])))
	if kj != rE {
		goto eF
	}
	ec = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if ec&1 == 0 {
		goto eG
	}
	rG = m.Env.PyLong_FromLong(m, int32(-2))
	a = m.M
	W = rG
i:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = W
	rQ = m.G1
	if W != 0 {
		goto eH
	}
	ev = A
	ew = rQ + 2244
	ex = ki
	ey = bX
	goto ax
eI:
	kn = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if kl != 0 {
		goto eJ
	}
	ko = kn
eK:
	rP = m.Env.PyLong_FromLong(m, ko+-2)
	a = m.M
	W = rP
	goto i
eF:
	rM = m.G25
	if kj != rM {
		goto eL
	}
	tu = *(*float64)(unsafe.Add(a, uint32(B)+8))
	rN = m.Env.PyFloat_FromDouble(m, base.F64_add(tu, float64(-2)))
	a = m.M
	W = rN
	goto i
eG:
	kl = ec & 2
	km = int32(uint32(ec) >> 3)
	if km == 1 {
		goto eI
	}
	if km != 2 {
		goto eM
	}
	tn = int64(*(*uint32)(unsafe.Add(a, uint32(B)+16)))
	to = int64(*(*uint32)(unsafe.Add(a, uint32(B)+12)))
	nY = tn<<30 | to
	if kl != 0 {
		goto eN
	}
	nZ = nY
eO:
	rH = m.Env.PyLong_FromLongLong(m, nZ+-2)
	a = m.M
	W = rH
	goto i
eM:
	rI = m.G27
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+48))
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+4))
	rL = m.T0[rK].(func(*base.Module, int32, int32) int32)(m, B, kk)
	a = m.M
	W = rL
	goto i
eN:
	nZ = 0 - nY
	goto eO
eL:
	rO = m.Env.PyNumber_Subtract(m, B, kk)
	a = m.M
	W = rO
	goto i
eJ:
	ko = 0 - kn
	goto eK
eH:
	kp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kp {
		goto bM
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kq
	if kq != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	kr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kr {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = kr + 1
eP:
	if ad == 0 {
		goto az
	}
	ks = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ks {
		goto az
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kt
	if kt != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
az:
	X = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ku = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ku {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ku + 1
eQ:
	if ae == 0 {
		goto aA
	}
	kv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kv {
		goto aA
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kw
	if kw != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aA:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+152))
	kx = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < kx {
		goto bN
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = ky
	if ky != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
bN:
	kz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kz
	ee = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+56))
	if ef == kz {
		cK = W
		cL = aj
		cM = al
		cN = ee
		goto w
	}
	rR = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	if rR == 0 {
		cK = W
		cL = aj
		cM = al
		cN = ee
		goto w
	}
	a6 = aj
	d = W
	kA = ef + 4
	a7 = al
eR:
	kB = m.G5
	bY = m.Env.PySlice_New(m, kB, d, kB)
	a = m.M
	if bY != 0 {
		goto eS
	}
	mh = d
	mi = a6
	mj = a7
	goto bH
w:
	goto ej
bO:
	cK = am
	cL = k
	cM = l
	cN = es
	goto w
eS:
	rS = *(*int32)(unsafe.Add(a, uint32(kA)))
	k = m.T0[rS].(func(*base.Module, int32, int32) int32)(m, e, bY)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < kC {
		goto bP
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = kD
	if kD != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	rT = m.G1
	if k == 0 {
		eg = 0
		mH = rT + 2244
		mI = 3204
		mJ = eg
		mK = eg
		mL = eg
		mM = a6
		goto bC
	}
	if a6 == 0 {
		goto aB
	}
	kE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kE {
		goto aB
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kF
	if kF != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aB:
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kG
	kH = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[7])))
	eh = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[13])))
	rV = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	bZ = m.Env.X_PyDict_GetItem_KnownHash(m, rU, eh, rV)
	a = m.M
	if bZ == kG {
		goto eT
	}
	kI = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < kI {
		aK = bZ
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = kI + 1
	aK = bZ
bQ:
	r1 = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[14])))
	r2 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(r2)+72))
	if kN == 0 {
		goto eU
	}
	r3 = m.T0[kN].(func(*base.Module, int32, int32) int32)(m, aK, kM)
	a = m.M
	C = r3
eV:
	r5 = m.G1
	kO = 3205
	if C != 0 {
		goto eW
	}
	mD = r5 + 2244
	mE = kO
	mF = 0
	mG = aK
	goto bD
eT:
	kJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kJ == 0 {
		goto bR
	}
	rW = m.G1
	rX = m.G20
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	rZ = m.Env.PyErr_GivenExceptionMatches(m, kJ, rY)
	a = m.M
	if rZ != 0 {
		goto eX
	}
	kL = rW + 2244
eY:
	mA = kL
	mB = 3205
	mC = 0
	goto bE
bR:
	r0 = m.G1
	kK = Fn783(m, eh)
	a = m.M
	if kK != 0 {
		aK = kK
		goto bQ
	}
	kL = r0 + 2244
	goto eY
eX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bR
eU:
	r4 = m.Env.PyObject_GetAttr(m, aK, kM)
	a = m.M
	C = r4
	goto eV
eW:
	kP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kP {
		goto bS
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kQ
	if kQ != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = C
	kR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kR {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = kR + 1
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	kS = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r6
	a8 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[17])))
	if a8 != 0 {
		goto e0
	}
	k0 = C
e1:
	r9 = m.G1
	mA = r9 + 2244
	mB = kO
	mC = k0
	goto bE
e2:
	if a7 == 0 {
		goto aC
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < k1 {
		goto aC
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = k2
	if k2 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aC:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ei
	sa = m.G1
	ej = 3207
	k3 = m.Env.PyObject_Size(m, l)
	a = m.M
	if k3 != -1 {
		goto e3
	}
	bA = sa + 2244
	bB = ej
	bC = ei
	goto f
e0:
	kT = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kT {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = kT + 1
e4:
	r7 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[18])))
	l = m.Env.PyObject_VectorcallMethod(m, r8, b+128, int32(-2147483646), a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l
	kU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kU {
		goto bT
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kV
	if kV != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	kW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kW {
		goto bU
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kX
	if kX != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bU:
	kY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kY {
		goto bV
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kZ
	if kZ != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bV:
	if l != 0 {
		goto e2
	}
	k0 = 0
	goto e1
e3:
	bv = m.Env.PyLong_FromSsize_t(m, k3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bv
	sb = m.G1
	if bv == 0 {
		bA = sb + 2244
		bB = ej
		bC = ei
		goto f
	}
	sc = m.G1
	aV = 0
	k4 = Fn1157(m, bv, X)
	a = m.M
	if !(aV <= k4) {
		bA = sc + 2244
		bB = ej
		bC = aV
		goto f
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < k5 {
		goto bW
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = k6
	if k6 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if k4 != 0 {
		goto e5
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sd = m.G27
	se = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[28])))
	if k7 != sd {
		goto e6
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ek&1 == 0 {
		goto e7
	}
	sf = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	am = sf
j:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = am
	tc = m.G1
	if am != 0 {
		goto e8
	}
	bA = tc + 2244
	bB = 3209
	bC = aV
	goto f
bX:
	mk = d
	ml = mc
	mm = el
	mn = 0
	mo = md
	mp = k
	mq = l
	goto bG
bY:
	lz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lz {
		goto bZ
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lA
	if lA != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bZ:
	lB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(lC)+56))
	if eq == lB {
		goto b0
	}
	sU = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	if sU == 0 {
		goto b0
	}
	lD = m.G5
	b0 = m.Env.PySlice_New(m, d, lD, lD)
	a = m.M
	if b0 == 0 {
		goto b1
	}
	sV = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	Z = m.T0[sV].(func(*base.Module, int32, int32) int32)(m, e, b0)
	a = m.M
	lE = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < lE {
		goto b2
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = lF
	if lF != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Z
	sW = m.G1
	if Z != 0 {
		goto e9
	}
	lG = 0
	lH = sW + 2244
	lI = 3214
	lJ = lG
	lK = lG
	lL = aV
fa:
	an = A
	H = b
	ao = e
	ap = d
	aq = lH
	I = f
	ar = lI
	J = lJ
	K = lK
	L = lL
	N = 0
	as = k
	at = X
	au = g
	av = aW
	aw = ba
	ax = l
	ay = S
	az = T
	aA = h
	aB = p
	goto b
fb:
	lx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k9 != 0 {
		goto fc
	}
	ly = lx
fd:
	sT = m.Env.PyLong_FromLong(m, ly+-1)
	a = m.M
	am = sT
	goto j
e5:
	so = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[29])))
	lb = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < lb {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = lb + 1
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	sp = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bw
	Y = m.Env.PyObject_VectorcallMethod(m, sq, b+128, int32(-2147483643), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Y
	lc = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < lc {
		goto b3
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ld
	if ld != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
b3:
	sr = m.G1
	el = 3210
	if Y != 0 {
		goto ff
	}
	bA = sr + 2244
	bB = el
	bC = aV
	goto f
e6:
	sl = m.G25
	if k7 != sl {
		goto fg
	}
	tv = *(*float64)(unsafe.Add(a, uint32(d)+8))
	sm = m.Env.PyFloat_FromDouble(m, base.F64_add(tv, float64(-1)))
	a = m.M
	am = sm
	goto j
e7:
	k9 = ek & 2
	la = int32(uint32(ek) >> 3)
	if la == 1 {
		goto fb
	}
	if la != 2 {
		goto fh
	}
	tp = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	tq = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	n0 = tp<<30 | tq
	if k9 != 0 {
		goto fi
	}
	n1 = n0
fj:
	sg = m.Env.PyLong_FromLongLong(m, n1+-1)
	a = m.M
	am = sg
	goto j
fh:
	sh = m.G27
	si = *(*int32)(unsafe.Add(a, uint32(sh)+48))
	sj = *(*int32)(unsafe.Add(a, uint32(si)+4))
	sk = m.T0[sj].(func(*base.Module, int32, int32) int32)(m, d, k8)
	a = m.M
	am = sk
	goto j
fi:
	n1 = 0 - n0
	goto fj
fg:
	sn = m.Env.PyNumber_InPlaceSubtract(m, d, k8)
	a = m.M
	am = sn
	goto j
ff:
	le = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ss = m.G33
	if le == ss {
		goto fk
	}
	st = m.G5
	if Y != st {
		em = m.G1
		su = *(*int32)(unsafe.Add(a, uint32(le)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = em + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = su
		sv = m.G16
		sw = *(*int32)(unsafe.Add(a, uint32(sv)))
		sx = m.Env.PyErr_Format(m, sw, em+29047, b+32)
		a = m.M
		bA = em + 2244
		bB = el
		bC = aV
		goto f
	}
fk:
	sy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sz = m.G11
	if sy != sz {
		goto fl
	}
	lf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if lf <= cH {
		goto b4
	}
	if cH <= lf>>1 {
		goto b4
	}
	lg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lg {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = lg + 1
fm:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cH + 1
	sA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(sA+cH<<2))) = Y
x:
	lm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lm {
		goto b5
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ln
	if ln != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	sE = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[16])))
	lo = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < lo {
		aW = en
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = lo + 1
	sF = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[16])))
	aW = sG
fn:
	lp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lp {
		goto b6
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lq
	if lq != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
b6:
	lr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sH = m.G27
	sI = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[28])))
	if lr != sH {
		goto fo
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eo&1 == 0 {
		goto fp
	}
	ls = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ls {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ls + 1
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	ba = bx
	goto bY
fl:
	li = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l1
	lj = 0
	cI = m.Env.PyObject_VectorcallMethod(m, sD, b+128, int32(-2147483646), lj)
	a = m.M
	if cI != 0 {
		goto fr
	}
	mc = li + 2244
	md = lj
	goto bX
b4:
	sB = m.G1
	lh = 0
	sC = m.Env.PyList_Append(m, l1, Y)
	a = m.M
	if lh <= sC {
		goto x
	}
	mc = sB + 2244
	md = lh
	goto bX
fr:
	lk = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < lk {
		goto x
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = ll
	if ll != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	goto x
k:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a9
	sS = m.G1
	if a9 != 0 {
		ba = a9
		goto bY
	}
	ep = 0
	eN = A
	eO = e
	eP = d
	eQ = sS + 2244
	eR = 3213
	eS = ep
	eT = ep
	eU = aV
	eV = ep
	eW = k
	eX = X
	eY = g
	eZ = aW
	e0 = l
	e1 = c
	goto bv
fs:
	lv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if lt != 0 {
		goto ft
	}
	lw = lv
fu:
	sR = m.Env.PyLong_FromLong(m, lw+1)
	a = m.M
	a9 = sR
	goto k
fo:
	sO = m.G25
	if lr != sO {
		goto fv
	}
	tw = *(*float64)(unsafe.Add(a, uint32(c)+8))
	sP = m.Env.PyFloat_FromDouble(m, base.F64_add(tw, float64(1)))
	a = m.M
	a9 = sP
	goto k
fp:
	lt = eo & 2
	lu = int32(uint32(eo) >> 3)
	if lu == 1 {
		goto fs
	}
	if lu != 2 {
		goto fw
	}
	tr = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	ts = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	n2 = tr<<30 | ts
	if lt != 0 {
		goto fx
	}
	n3 = n2
fy:
	sJ = m.Env.PyLong_FromLongLong(m, n3+1)
	a = m.M
	a9 = sJ
	goto k
fw:
	sK = m.G27
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+48))
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	sN = m.T0[sM].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	a9 = sN
	goto k
fx:
	n3 = 0 - n2
	goto fy
fv:
	sQ = m.Env.PyNumber_InPlaceAdd(m, c, bx)
	a = m.M
	a9 = sQ
	goto k
ft:
	lw = 0 - lv
	goto fu
fc:
	ly = 0 - lx
	goto fd
e9:
	lM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lM {
		goto b7
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = lN
	if lN != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	s3 = m.G26
	if Z == s3 {
		goto b8
	}
	s4 = m.G14
	if Z == s4 {
		goto b8
	}
	s5 = m.G5
	if Z != s5 {
		goto fz
	}
b8:
	s6 = m.G26
	lQ = base.B2i32(Z == s6)
fA:
	if lQ == 0 {
		U = A
		e = Z
		ad = d
		aj = k
		ae = X
		ak = g
		al = l
		c = ba
		V = aW
		goto u
	}
	by = Fn948(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
	s8 = m.G1
	lR = 3216
	if by != 0 {
		goto fB
	}
	l5 = s8 + 2244
fC:
	l6 = 0
	l7 = l5
	l8 = lR
	l9 = l6
	ma = l6
	mb = aV
fD:
	an = A
	H = b
	ao = Z
	ap = d
	aq = l7
	I = f
	ar = l8
	J = l9
	K = ma
	L = mb
	N = 0
	as = k
	at = X
	au = g
	av = aW
	aw = ba
	ax = l
	ay = S
	az = T
	aA = h
	aB = p
	goto b
b1:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cJ
	s2 = m.G1
	lH = s2 + 2244
	lI = 3214
	lJ = cJ
	lK = cJ
	lL = cJ
	goto fa
b0:
	sX = *(*int32)(unsafe.Add(a, uint32(lC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = sX
	sY = m.G1
	sZ = m.G16
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	s1 = m.Env.PyErr_Format(m, s0, sY+72129, b+16)
	a = m.M
	goto b1
fE:
	lZ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < lZ {
		U = A
		e = Z
		ad = d
		aj = k
		ae = X
		ak = g
		al = l
		c = ba
		V = aW
		goto u
	}
	l4 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = l4
	if l4 != 0 {
		U = A
		e = Z
		ad = d
		aj = k
		ae = X
		ak = g
		al = l
		c = ba
		V = aW
		goto u
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	U = A
	e = Z
	ad = d
	aj = k
	ae = X
	ak = g
	al = l
	c = ba
	V = aW
	goto u
b9:
	l7 = lV
	l8 = lW
	l9 = lX
	ma = lY
	mb = 0
	goto fD
fz:
	s7 = m.G1
	lO = 0
	lP = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if lO <= lP {
		lQ = lP
		goto fA
	}
	lV = s7 + 2244
	lW = 3215
	lX = 0
	lY = lO
	goto b9
fB:
	lS = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[2])))
	bz = m.Env.PyNumber_InPlaceAdd(m, by, s9)
	a = m.M
	if bz == 0 {
		l5 = lS + 2244
		goto fC
	}
	lT = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < lT {
		goto ca
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = lU
	if lU != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ca:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = er
	ta = Fn1016(m, l1, -1, bz, 1)
	a = m.M
	tb = m.G1
	if er <= ta {
		goto fE
	}
	lV = tb + 2244
	lW = lR
	lX = bz
	lY = er
	goto b9
e8:
	me = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < me {
		goto cb
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = mf
	if mf != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cb:
	mg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mg
	es = *(*int32)(unsafe.Add(a, uint32(e)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es)+56))
	if et == mg {
		cK = am
		cL = k
		cM = l
		cN = es
		goto w
	}
	td = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if td != 0 {
		a6 = k
		d = am
		kA = et + 4
		a7 = l
		goto eR
	}
	goto bO
	goto bO
}
func Fn1269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, b, d, e, f, i, j, k, l, n, o, p, q, g int32
	var r float64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = m.G27
	if c != h {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b&1 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d {
		g = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
	return l0
a:
	return g
b:
	o = m.G25
	if c != o {
		goto d
	}
	r = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	p = m.Env.PyFloat_FromDouble(m, base.F64_mul(r, base.F64_convert_i32_u(l2)))
	a = m.M
	return p
c:
	if b&-8 != 8 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto f
	}
	f = e
g:
	i = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(f)*base.I64_extend_i32_u(l2))
	a = m.M
	return i
e:
	j = m.G27
	k = *(*int32)(unsafe.Add(a, uint32(j)+48))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return n
f:
	f = 0 - e
	goto g
d:
	q = m.Env.PyNumber_Multiply(m, l0, l1)
	a = m.M
	g = q
	goto a
}
func Fn6785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, j8, b, d, j9, ka, c5, kb, kc, kd, c6, c7, ke, bJ, kf, at int32
	var c8, c9, kg, kh, ki, bK, bL, kj, kk, kl, da, db, km, dc, kn, I int32
	var ko, kp, aP, aQ, dd, de, df, dg, af, au, dh, di, bM, ag, dj, dk int32
	var dl, dm, kq, kr, dn, do, ks, dp, kt, ku, dq, kv, aR, dr, kw, kx int32
	var ky, kz, ds, kA, dt, kB, kC, p, du, kD, kE, kF, kG, dv, dw, dx int32
	var dy, dz, dA, dB, kH, bN, kI, av, dC, dD, kJ, kK, kL, bO, dE, dF int32
	var kM, bP, kN, aw, dG, dH, kO, kP, kQ, bQ, aS, kR, kS, ah, bR, dI int32
	var dJ, bS, bT, bU, dK, dL, J, aT, aU, bV, kT, bW, dM, dN, bX, dO int32
	var dP, K, kU, aV, dQ, kV, kW, kX, kY, dR, kZ, dS, k0, k1, bY, dT int32
	var k2, k3, aW, aX, dU, dV, dW, dX, ai, ax, dY, dZ, k4, d0, d1, d2 int32
	var d3, bZ, d4, d5, d6, d7, d8, k5, d9, k6, aY, ea, k7, k8, k9, la int32
	var eb, lb, ec, lc, ld, i, le, lf, lg, lh, ed, ee, ef, eg, eh, li int32
	var ei, b0, lj, ej, lk, ll, aj, ay, lm, ek, ln, el, lo, lp, y, b1 int32
	var em, en, lq, eo, lr, ep, ls, lt, eq, er, lu, lv, lw, lx, es, et int32
	var eu, ev, V, ew, ex, ly, lz, z, ey, ez, b2, eA, eB, eC, b3, lA int32
	var eD, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, az, q, lN int32
	var aZ, eE, lO, lP, lQ, lR, eF, lS, eG, lT, lU, r, b4, b5, lV, eH int32
	var lW, lX, lY, lZ, l3, l4, l5, l6, l7, l8, l9, ma, ak, W, b6, eI int32
	var eJ, mb, mc, eK, eL, md, me, eM, eN, eO, eP, eQ, eR, eS, eT, eU int32
	var eV, mf, mg, eW, mh, mi, mj, b7, eX, eY, mk, eZ, b8, ml, e0, mm int32
	var mn, s, e1, e2, e3, mo, mp, e4, e5, b9, e6, e7, e8, mq, ca, e9 int32
	var mr, ms, mt, mu, cb, cc, mv, fa, cd, fb, fc, mw, mx, my, mz, fd int32
	var fe, mA, ce, mB, aA, ff, fg, mC, mD, mE, cf, L, mF, a0, fh, mG int32
	var mH, mI, mJ, fi, mK, fj, mL, mM, X, aB, mN, mO, a1, cg, fk, fl int32
	var fm, fn, aC, Y, fo, fp, fq, mP, N, fr, mQ, fs, ft, fu, fv, fw int32
	var fx, fy, fz, fA, fB, ch, fC, mR, mS, t, ci, mT, mU, mV, A, mW int32
	var mX, a2, cj, fD, fE, fF, fG, aD, ck, fH, fI, cl, aE, fJ, fK, fL int32
	var fM, fN, cm, fO, fP, fQ, mY, mZ, j, cn, m0, fR, m1, m2, m3, m4 int32
	var fS, m5, m6, m7, m8, fT, m9, na, nb, nc, nd, a3, a4, fU, fV, fW int32
	var fX, al, co, fY, fZ, cp, ne, nf, ng, nh, ni, O, nj, f0, nk, f1 int32
	var f2, f3, f4, cq, f5, f6, cr, f7, f8, f9, nl, nm, nn, no, am, h int32
	var np, nq, nr, ga, ns, gb, nt, nu, P, gc, nv, gd, cs, nw, ge, nx int32
	var ny, gf, ct, gg, gh, nz, gi, cu, nA, gj, nB, nC, Q, gk, nD, gl int32
	var cv, nE, gm, nF, nG, gn, gp, gq, gr, a5, gs, gt, gu, a6, gv, gw int32
	var gx, a7, gy, gz, gA, nH, gB, nI, gC, nJ, nK, nL, gD, nM, nN, nO int32
	var nP, an, gE, gF, gG, gH, gI, gJ, cw, k, l, n, gK, a8, gL, gM int32
	var gN, gO, gP, w, aF, a9, gQ, gR, gS, nQ, nR, nS, ba, nT, gT, nU int32
	var nV, nW, gU, nX, nY, nZ, n0, u, gV, gW, cx, gX, gY, gZ, n1, n2 int32
	var n3, n4, n5, cy, g0, g1, n6, n7, n8, n9, cz, bb, g2, g3, g4, bc int32
	var g5, g6, g7, bd, g8, g9, ha, be, oa, hb, bf, bg, hc, hd, he, hf int32
	var hg, hh, bh, hi, ob, oc, od, oe, hj, of, hk, og, oh, v, oi, oj int32
	var ok, ol, hl, hm, hn, ho, hp, hq, om, on, hr, cA, bi, hs, oo, op int32
	var oq, or, ht, os, hu, ot, ou, Z, ao, ov, ow, ap, cB, hv, hw, cC int32
	var cD, hx, hy, aG, bj, bk, ox, oy, aa, hz, oz, cE, hA, hB, hC, hD int32
	var cF, hE, hF, hG, oA, oB, R, oC, oD, cG, cH, hH, hI, hJ, hK, hL int32
	var aH, hM, hN, oE, hO, aI, hP, hQ, hR, hS, oF, cI, oG, oH, oI, bl int32
	var hT, oJ, oK, oL, oM, hU, oN, hV, oO, oP, aq, hW, hX, hY, oQ, oR int32
	var oS, oT, oU, hZ, h0, oV, cJ, oW, bm, h1, h2, oX, oY, oZ, h3, o0 int32
	var bn, h4, o1, o2, o3, o4, h5, o5, h6, o6, o7, ab, ar, cK, o8, o9 int32
	var cL, aJ, h7, h8, cM, cN, cO, h9, ia, B, bo, bp, ib, pa, S, ic int32
	var pb, C, id, ie, ig, ih, ii, ij, cP, ik, il, im, cQ, in, pc, io int32
	var ip, ac, pd, iq, ir, pe, pf, is, e, it, pg, iu, iv, ad, iw, ix int32
	var iy, bq, ph, ae, iz, pi, br, bs, iA, iB, iC, iD, aK, as, iE, iF int32
	var cR, pj, iG, iH, iI, iJ, iK, bt, iL, iM, iN, iO, pk, cS, T, pl int32
	var iP, aL, iQ, bu, iR, pm, iS, cT, cU, pn, bv, iT, po, pp, pq, pr int32
	var iU, ps, iV, pt, pu, f, bw, iW, pv, pw, px, py, iX, pz, iY, pA int32
	var pB, g, pC, pD, pE, pF, pG, pH, pI, iZ, i0, i1, cV, pJ, i2, i3 int32
	var i4, pK, i5, i6, pL, i7, pM, pN, cW, pO, pP, pQ, pR, cX, aM, i8 int32
	var i9, cY, ja, jb, jc, jd, je, jf, cZ, jg, jh, aN, U, ji, jj, jk int32
	var bx, jl, jm, jn, by, jo, jp, jq, pS, jr, pT, js, pU, bz, jt, ju int32
	var c0, D, o, jv, pV, pW, pX, jw, pY, pZ, p0, c1, E, jx, jy, c2 int32
	var jz, jA, jB, p1, p2, p3, p4, p5, c3, jC, jD, p6, p7, p8, p9, c4 int32
	var qa, qb, qc, qd, qe, jE, qf, qg, qh, qi, bA, jF, jG, qj, aO, jH int32
	var jI, qk, ql, jJ, jK, qm, qn, qo, qp, qq, qr, jL, jM, qs, jN, bB int32
	var qt, bC, bD, jO, jP, jQ, jR, bE, jS, jT, F, G, jU, jV, c, bF int32
	var jW, jX, H, bG, jY, jZ, bH, j0, j1, bI, j2, j3, qu, j4, qv, j5 int32
	var j6, j7 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ky, kX, k9, lQ, mI, m3, m7, nb, od, oq, oL, o3, pq, px
	x = 0
	j8 = m.G0
	b = j8 - 304
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = x
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch j9 {
	case 0:
		goto bv
	case 1:
		goto bw
	case 2:
		goto bx
	default:
		j5 = x
	}
by:
	m.G0 = b + 304
	return j5
m:
	qv = *(*int32)(unsafe.Add(a, uint32(b)+300))
	j5 = qv
	goto by
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto m
b:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bG == 0 {
		goto n
	}
	jY = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < jY {
		goto n
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = jZ
	if jZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
n:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if bH == 0 {
		goto o
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < j0 {
		goto o
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = j1
	if j1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
o:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if bI == 0 {
		goto p
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < j2 {
		goto p
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = j3
	if j3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
p:
	qu = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if qu == 0 {
		goto j
	}
	Fn6696(m, 0)
	a = m.M
	j4 = m.G1
	Fn6255(m, j4+46179, H, j4+2714)
	a = m.M
	goto j
a:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bF == 0 {
		H = c
		goto b
	}
	jW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jW {
		H = c
		goto b
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jX
	if jX != 0 {
		H = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	H = c
	goto b
e:
	jU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jU {
		c = G
		goto a
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jV
	if jV != 0 {
		c = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	c = G
	goto a
k:
	jN = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bB = *(*int32)(unsafe.Add(a, uint32(jN)))
	qt = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(jN))) = qt
	bC = *(*int32)(unsafe.Add(a, uint32(b)+260))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if bB == 0 {
		goto q
	}
	jO = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jO {
		goto q
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = jP
	if jP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
q:
	if bD == 0 {
		goto r
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jQ {
		goto r
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = jR
	if jR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
r:
	bE = 875
	if bC == 0 {
		c = bE
		goto a
	}
	jS = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jS {
		c = bE
		goto a
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = jT
	if jT != 0 {
		c = bE
		goto a
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	c = bE
	goto a
g:
	jL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < jM {
		goto j
	}
	qs = m.G5
	*(*int32)(unsafe.Add(a, uint32(qs))) = jM + 1
	goto j
bz:
	qm = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn6160(m, qm)
	a = m.M
	qn = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn6160(m, qn)
	a = m.M
	qo = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn6160(m, qo)
	a = m.M
	qp = *(*int32)(unsafe.Add(a, uint32(b)+260))
	qq = *(*int32)(unsafe.Add(a, uint32(b)+264))
	qr = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn6707(m, l1, qp, qq, qr)
	a = m.M
	goto g
s:
	jJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jJ {
		c = ar
		goto a
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jK
	if jK != 0 {
		c = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = ar
	goto a
bA:
	qk = m.G4
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	m.Env.PyErr_SetObject(m, ql, iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bA
	jF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jF {
		aO = bA
		goto bB
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jG
	if jG != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bC:
	qj = *(*int32)(unsafe.Add(a, uint32(b)+268))
	aO = qj
bB:
	if aO != 0 {
		goto bD
	}
	c = 894
	goto a
bE:
	qd = m.G1
	qe = m.Env.Py_EnterRecursiveCall(m, qd+14230)
	a = m.M
	if qe != 0 {
		goto Y
	}
	jE = m.T0[js].(func(*base.Module, int32, int32, int32) int32)(m, U, jr, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jE != 0 {
		bA = jE
		goto t
	}
	qf = m.Env.PyErr_Occurred(m)
	a = m.M
	if qf != 0 {
		goto Y
	}
	qg = m.G1
	qh = m.G24
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	m.Env.PyErr_SetString(m, qi, qg+53462)
	a = m.M
Y:
	bA = 0
	goto t
c:
	jv = 0
	Fn6160(m, jv)
	a = m.M
	Fn6160(m, D)
	a = m.M
	pV = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn6160(m, pV)
	a = m.M
	pW = *(*int32)(unsafe.Add(a, uint32(b)+288))
	Fn6160(m, pW)
	a = m.M
	pX = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn6160(m, pX)
	a = m.M
	jw = m.G1
	Fn6255(m, jw+45987, 895, jw+2714)
	a = m.M
	Fn6697(m, l1, b+292, b+284, b+296)
	a = m.M
	pY = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = pY
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = pZ
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = p0
	c1 = m.Env.PyTuple_FromArray(m, b+224, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c1
	if c1 == jv {
		goto u
	}
	E = Fn6295(m, o, c1, 0)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jx {
		goto Z
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jy
	if jy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	jz = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < jz {
		goto aa
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = jA
	if jA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
aa:
	jB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jB
	if E == jB {
		goto u
	}
	p1 = m.G26
	if E == p1 {
		goto ab
	}
	p2 = m.G14
	if E == p2 {
		goto ab
	}
	p3 = m.G5
	if E != p3 {
		goto bF
	}
ab:
	p4 = m.G26
	c3 = base.B2i32(E == p4)
bG:
	jC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jC {
		goto ac
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jD
	if jD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ac:
	if c3 < 0 {
		goto u
	}
	if c3 != 0 {
		goto bz
	}
	p6 = m.Env.PyThreadState_Get(m)
	a = m.M
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn6286(m, p6, p7, p8, p9)
	a = m.M
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c4
u:
	qa = *(*int32)(unsafe.Add(a, uint32(b)+260))
	qb = *(*int32)(unsafe.Add(a, uint32(b)+264))
	qc = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn6707(m, l1, qa, qb, qc)
	a = m.M
	c = 894
	goto a
v:
	D = 0
	o = c0
	goto c
bH:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cT
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = iS
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cU
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = e
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bz == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	jt = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jt {
		goto w
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ju
	if ju != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto m
ad:
	if aN == 0 {
		goto x
	}
	ji = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ji {
		goto x
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jj
	if jj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
x:
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = jk
	bx = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if bx == jk {
		goto y
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < jl {
		goto y
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jm
	if jm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
y:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = jn
	by = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if by == jn {
		goto z
	}
	jo = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < jo {
		goto z
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = jp
	if jp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
z:
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = jq
	if U == jq {
		goto g
	}
	pS = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[30])))
	pT = *(*int32)(unsafe.Add(a, uint32(U)+4))
	js = *(*int32)(unsafe.Add(a, uint32(pT)+64))
	if js != 0 {
		goto bE
	}
	pU = m.Env.PyObject_Call(m, U, jr, int32(0))
	a = m.M
	bA = pU
	goto t
f:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bh != 0 {
		goto bI
	}
	hi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hi + 11158
	ob = m.G43
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	od = m.Env.PyErr_Format(m, oc, hi+10711, b+48)
	a = m.M
	c = 886
	goto a
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if a9 == 0 {
		goto A
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gQ {
		goto A
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gR
	if gR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
A:
	gS = m.G1
	Fn6255(m, gS+45987, aF, gS+2714)
	a = m.M
	Fn6697(m, l1, b+284, b+288, b+296)
	a = m.M
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = nR
	nS = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = nS
	ba = m.Env.PyTuple_FromArray(m, b+224, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ba
	if ba == 0 {
		goto k
	}
	nT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(nT)+64))
	if gT != 0 {
		goto bJ
	}
	nU = m.Env.PyObject_Call(m, w, ba, int32(0))
	a = m.M
	u = nU
ae:
	gV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gV {
		goto af
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gW
	if gW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
af:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+292))
	gX = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < gX {
		goto ag
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = gY
	if gY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ag:
	gZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gZ
	if u == gZ {
		goto k
	}
	n1 = m.G26
	if u == n1 {
		goto ah
	}
	n2 = m.G14
	if u == n2 {
		goto ah
	}
	n3 = m.G5
	if u != n3 {
		goto bK
	}
ah:
	n4 = m.G26
	cy = base.B2i32(u == n4)
bL:
	g0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < g0 {
		goto ai
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = g1
	if g1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ai:
	if cy < 0 {
		goto k
	}
	if cy != 0 {
		goto bM
	}
	n6 = m.Env.PyThreadState_Get(m)
	a = m.M
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn6286(m, n6, n7, n8, n9)
	a = m.M
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cz
	goto k
d:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gK
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if a8 == gK {
		goto B
	}
	gL = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gL {
		goto B
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gM
	if gM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
B:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gN
	if l == gN {
		w = k
		aF = n
		goto h
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gO {
		w = k
		aF = n
		goto h
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gP
	if gP != 0 {
		w = k
		aF = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	w = k
	aF = n
	goto h
C:
	k = t
	l = cw
	n = 876
	goto d
aj:
	gI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gI {
		c = aB
		goto a
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gJ
	if gJ != 0 {
		c = aB
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	c = aB
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	np = *(*int32)(unsafe.Add(a, uint32(d)+28))
	nq = m.G5
	if np == nq {
		goto ak
	}
	nr = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[31])))
	ns = *(*int32)(unsafe.Add(a, uint32(am)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ns)+72))
	if gb == 0 {
		goto bN
	}
	nt = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, am, ga)
	a = m.M
	P = nt
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = P
	gc = 884
	if P != 0 {
		goto bP
	}
	k = h
	l = 0
	n = gc
	goto d
al:
	ko = *(*int32)(unsafe.Add(a, uint32(I)+4))
	kp = m.G32
	if ko == kp {
		goto bQ
	}
	af = 0
	au = I
	dh = b + 228
	di = -2147483648
bR:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = af
	ag = Fn6235(m, au, dh, di, bM)
	a = m.M
	if af == bM {
		goto E
	}
	dj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dj {
		goto E
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dk
	if dk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dl {
		goto am
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dm
	if dm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	if ag != 0 {
		goto bS
	}
	c = 859
	goto a
bx:
	db = *(*int32)(unsafe.Add(a, uint32(d)+40))
	km = *(*int32)(unsafe.Add(a, uint32(d)+44))
	j7 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = j7
	dc = *(*int32)(unsafe.Add(a, uint32(d)+52))
	kn = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = j7
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = km
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = kn
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dc
	if l2 != 0 {
		aN = dc
		U = db
		goto ad
	}
	c0 = db
	goto v
bw:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+40))
	kj = *(*int32)(unsafe.Add(a, uint32(d)+44))
	j6 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = j6
	kk = *(*int32)(unsafe.Add(a, uint32(d)+52))
	kl = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = j6
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = kj
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = kl
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = kk
	if l2 != 0 {
		goto bT
	}
	k = bL
	l = 0
	n = 876
	goto d
bv:
	ka = m.G5
	if l2 == ka {
		goto bU
	}
	c5 = 858
	if l2 == 0 {
		c = c5
		goto a
	}
	kb = m.G1
	kc = m.G16
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	m.Env.PyErr_SetString(m, kd, kb+68759)
	a = m.M
	c = c5
	goto a
bU:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c6
	c7 = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[32])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[33])))
	kf = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, ke, bJ, kf)
	a = m.M
	if at == c6 {
		goto bV
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c8 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = c8 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = at
	I = at
	goto al
bV:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto an
	}
	kg = m.G20
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_GivenExceptionMatches(m, c9, kh)
	a = m.M
	if ki != 0 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	c = 859
	goto a
an:
	bK = Fn6258(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bK
	if bK != 0 {
		I = bK
		goto al
	}
	c = 859
	goto a
bX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bT:
	da = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < da {
		am = l2
		h = bL
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = da + 1
	am = l2
	h = bL
	goto D
bQ:
	aP = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dd {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dd + 1
bY:
	de = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < de {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = de + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aQ
	df = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < df {
		goto ao
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dg
	if dg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	af = aP
	au = aQ
	dh = b + 224
	di = 1
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ag
	kq = m.G5
	if ag == kq {
		goto b0
	}
	kr = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[34])))
	do = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ks = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(ks)+76))
	if dp == 0 {
		goto b1
	}
	kt = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, ag, dn, do)
	a = m.M
	dq = kt
b2:
	if !(0 <= dq) {
		c = 861
		goto a
	}
b0:
	kv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(kv)+8))
	if aR != 0 {
		goto b3
	}
	dr = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dr + 11148
	kw = m.G17
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_Format(m, kx, dr+68169, b)
	a = m.M
	c = 864
	goto a
b1:
	ku = m.Env.PyObject_SetAttr(m, ag, dn, do)
	a = m.M
	dq = ku
	goto b2
b3:
	kz = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[35])))
	kA = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	if dt == 0 {
		goto b4
	}
	kB = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, aR, ds)
	a = m.M
	p = kB
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = p
	du = 864
	if p == 0 {
		c = du
		goto a
	}
	kD = m.G26
	if p == kD {
		goto ap
	}
	kE = m.G14
	if p == kE {
		goto ap
	}
	kF = m.G5
	if p != kF {
		goto b6
	}
ap:
	kG = m.G26
	dw = base.B2i32(p == kG)
b7:
	dx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dx {
		goto aq
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dy
	if dy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aq:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dz
	if dw == dz {
		goto b8
	}
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dA
	dB = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[32])))
	bN = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[36])))
	kI = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, kH, bN, kI)
	a = m.M
	if av == dA {
		goto b9
	}
	dC = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dC {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dC + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = av
	K = av
cb:
	kU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(kU)+8))
	if aV != 0 {
		goto cc
	}
	dQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dQ + 11148
	kV = m.G17
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.Env.PyErr_Format(m, kW, dQ+68169, b+208)
	a = m.M
	c = 863
	goto a
b4:
	kC = m.Env.PyObject_GetAttr(m, aR, ds)
	a = m.M
	p = kC
	goto b5
b6:
	dv = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if dv < 0 {
		c = du
		goto a
	}
	dw = dv
	goto b7
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	k6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(k6)+8))
	if aY != 0 {
		goto cd
	}
	ea = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ea + 11148
	k7 = m.G17
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, ea+68169, b+16)
	a = m.M
	c = 867
	goto a
b8:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dE
	dF = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[32])))
	bP = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[37])))
	kN = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, kM, bP, kN)
	a = m.M
	if aw == dE {
		goto ce
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dG {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dG + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aw
	aS = aw
cg:
	kR = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	kS = m.G32
	if kR == kS {
		goto ch
	}
	J = 0
	aT = b + 228
	aU = -2147483648
F:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = J
	kT = *(*int32)(unsafe.Add(a, uint32(b)+284))
	bW = Fn6235(m, kT, aT, aU, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bW
	if J == bV {
		goto G
	}
	dM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dM {
		goto G
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dN
	if dN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(b)+284))
	dO = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dO {
		goto as
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = dP
	if dP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	if bW != 0 {
		d9 = bW
		goto ar
	}
	c = 865
	goto a
b9:
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD == 0 {
		goto at
	}
	kJ = m.G20
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = m.Env.PyErr_GivenExceptionMatches(m, dD, kK)
	a = m.M
	if kL != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 0
	c = 863
	goto a
at:
	bO = Fn6258(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bO
	if bO != 0 {
		K = bO
		goto cb
	}
	c = 863
	goto a
ci:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
ce:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto au
	}
	kO = m.G20
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_GivenExceptionMatches(m, dH, kP)
	a = m.M
	if kQ != 0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	c = 865
	goto a
au:
	bQ = Fn6258(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bQ
	if bQ != 0 {
		aS = bQ
		goto cg
	}
	c = 865
	goto a
cj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
ch:
	ah = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ah
	bR = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dI {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dI + 1
ck:
	dJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dJ {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dJ + 1
cl:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bR
	bT = 1
	bU = b + 224
	dK = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dK {
		J = ah
		aT = bU
		aU = bT
		goto F
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = dL
	if dL != 0 {
		J = ah
		aT = bU
		aU = bT
		goto F
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	J = ah
	aT = bU
	aU = bT
	goto F
cc:
	kY = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[35])))
	kZ = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if dS == 0 {
		goto cm
	}
	k0 = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, aV, dR)
	a = m.M
	bY = k0
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bY
	dT = 863
	if bY == 0 {
		c = dT
		goto a
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k3 = m.G32
	if k2 == k3 {
		goto co
	}
	ai = 0
	ax = K
	dY = b + 228
	dZ = -2147483647
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ai
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = k4
	d0 = 0
	d1 = Fn6235(m, ax, dY, dZ, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d1
	if ai == d0 {
		goto H
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d2 {
		goto H
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d3
	if d3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	d4 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < d4 {
		goto av
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d5
	if d5 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d6 {
		goto aw
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d7
	if d7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aw:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d8
	if d1 == d8 {
		c = dT
		goto a
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	d9 = k5
	goto ar
cm:
	k1 = m.Env.PyObject_GetAttr(m, aV, dR)
	a = m.M
	bY = k1
	goto cn
co:
	aW = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dU {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dU + 1
cq:
	dV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dV {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dV + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aX
	dW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dW {
		goto ax
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dX
	if dX != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ax:
	ai = aW
	ax = aX
	dY = b + 224
	dZ = 2
	goto cp
cd:
	la = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[38])))
	lb = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(lb)+72))
	if ec == 0 {
		goto cs
	}
	lc = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, aY, eb)
	a = m.M
	i = lc
ct:
	if i != 0 {
		goto cu
	}
	c = 867
	goto a
cs:
	ld = m.Env.PyObject_GetAttr(m, aY, eb)
	a = m.M
	i = ld
	goto ct
cu:
	le = m.G26
	if i == le {
		goto ay
	}
	lf = m.G14
	if i == lf {
		goto ay
	}
	lg = m.G5
	if i != lg {
		goto cv
	}
ay:
	lh = m.G26
	ef = base.B2i32(i == lh)
cw:
	eg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eg {
		goto az
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eh
	if eh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
az:
	if ef == 0 {
		goto aA
	}
	li = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[39])))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	lj = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(lj)+72))
	if ej == 0 {
		goto cx
	}
	lk = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, b0, ei)
	a = m.M
	aj = lk
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aj
	ay = 869
	if aj == 0 {
		c = ay
		goto a
	}
	lm = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[40])))
	ln = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ln)+72))
	if el == 0 {
		goto cz
	}
	lo = m.T0[el].(func(*base.Module, int32, int32) int32)(m, aj, ek)
	a = m.M
	y = lo
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = y
	if y == 0 {
		c = ay
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	em = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < em {
		goto aB
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = en
	if en != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aB:
	lq = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[41])))
	lr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(lr)+64))
	if ep == 0 {
		goto cB
	}
	ls = m.G1
	lt = m.Env.Py_EnterRecursiveCall(m, ls+14230)
	a = m.M
	if lt != 0 {
		goto I
	}
	eq = 0
	er = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, y, eo, eq)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if er == eq {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = er
cD:
	eu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eu {
		goto aC
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ev
	if ev != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = V
	ew = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ew {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ew + 1
cE:
	ex = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ly
	lz = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = V
	z = m.Env.PyObject_VectorcallMethod(m, lz, b+224, int32(-2147483646), int32(0))
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ey {
		goto aD
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ez
	if ez != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	eA = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eA {
		goto aE
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aE:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eC
	if z == eC {
		c = ay
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lA = m.G33
	if b3 != lA {
		goto cF
	}
	eD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eD {
		q = z
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = eD + 1
	lB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = lB
J:
	if az != 0 {
		q = az
		goto aF
	}
	c = 870
	goto a
cv:
	ed = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= ed {
		ef = ed
		goto cw
	}
	ee = 867
	if i == 0 {
		c = ee
		goto a
	}
	F = i
	G = ee
	goto e
aA:
	mk = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[39])))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ml = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(ml)+72))
	if e0 == 0 {
		goto cG
	}
	mm = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, b8, eZ)
	a = m.M
	s = mm
cH:
	e1 = 871
	if s == 0 {
		c = e1
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e2 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = e2 + 1
cI:
	e3 = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = s
	e4 = m.Env.PyObject_VectorcallMethod(m, mp, b+224, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if e5 < 1073741824 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	ca = e4
cK:
	if ca == 0 {
		c = e1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ca
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e9
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[45])))
	if ms == e9 {
		goto aG
	}
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[46])))
	cb = Fn6228(m, mu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cb
	cc = 872
	if cb == 0 {
		c = cc
		goto a
	}
	mv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fa = m.Env.PyObject_IsInstance(m, mv, cb)
	a = m.M
	if fa == -1 {
		c = cc
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+284))
	fb = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fb {
		goto aH
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = fc
	if fc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	if fa != 0 {
		goto aG
	}
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[47])))
	my = m.G12
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	fd = 0
	Fn6291(m, mz, mx, fd, fd)
	a = m.M
	c = cc
	goto a
cx:
	ll = m.Env.PyObject_GetAttr(m, b0, ei)
	a = m.M
	aj = ll
	goto cy
cz:
	lp = m.Env.PyObject_GetAttr(m, aj, ek)
	a = m.M
	y = lp
	goto cA
cB:
	es = 0
	et = m.Env.PyObject_Call(m, y, eo, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = et
	if et == es {
		c = ay
		goto a
	}
	goto cD
I:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	c = ay
	goto a
cC:
	lu = m.Env.PyErr_Occurred(m)
	a = m.M
	if lu != 0 {
		goto I
	}
	lv = m.G1
	lw = m.G24
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	m.Env.PyErr_SetString(m, lx, lv+53462)
	a = m.M
	goto I
aF:
	lN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(lN)+8))
	if aZ != 0 {
		goto cL
	}
	eE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eE + 11148
	lO = m.G17
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	lQ = m.Env.PyErr_Format(m, lP, eE+68169, b+192)
	a = m.M
	F = q
	G = 870
	goto e
cF:
	lC = m.G27
	if b3 == lC {
		lD = m.G27
		lE = *(*int32)(unsafe.Add(a, uint32(lD)+44))
		lF = m.T0[lE].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		az = lF
		goto J
	}
	lG = m.G25
	if b3 == lG {
		lH = m.G25
		lI = *(*int32)(unsafe.Add(a, uint32(lH)+44))
		lJ = m.T0[lI].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		az = lJ
		goto J
	}
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[48])))
	lM = m.Env.PyObject_Format(m, z, lL)
	a = m.M
	az = lM
	goto J
cL:
	lR = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[38])))
	lS = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(lS)+72))
	if eG == 0 {
		goto cM
	}
	lT = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, aZ, eF)
	a = m.M
	r = lT
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = r
	b4 = 870
	if r == 0 {
		F = q
		G = b4
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	lV = m.G33
	if b5 != lV {
		goto cO
	}
	eH = *(*int32)(unsafe.Add(a, uint32(r)))
	if eH < 1073741824 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = r
	W = r
cQ:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	eI = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eI {
		goto aI
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = eJ
	if eJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aI:
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = mc
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = q
	eK = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = W
	eL = 3
	md = *(*int32)(unsafe.Add(a, uint32(q)+8))
	me = *(*int32)(unsafe.Add(a, uint32(W)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(W)+16))
	eN = 25
	eO = 31
	eP = 2
	eQ = 7
	eR = Fn6750(m, b+272, eL, md+me+eL, eM<<(uint(eN)%32)>>(uint(eO)%32)+int32(uint32(eM)>>(uint(eP)%32))&eQ|(eK<<(uint(eN)%32)>>(uint(eO)%32)+int32(uint32(eK)>>(uint(eP)%32))&eQ))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eR
	if eR == 0 {
		F = q
		G = b4
		goto e
	}
	eS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eS {
		goto aJ
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eT
	if eT != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aJ:
	eU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eU {
		goto aK
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eV
	if eV != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aK:
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[38])))
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eW
	mh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mi = *(*int32)(unsafe.Add(a, uint32(b)+284))
	mj = m.Env.PyObject_SetItem(m, mh, mg, mi)
	a = m.M
	if eW <= mj {
		goto cR
	}
	c = 870
	goto a
cM:
	lU = m.Env.PyObject_GetAttr(m, aZ, eF)
	a = m.M
	r = lU
	goto cN
l:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ak
	if ak == 0 {
		F = q
		G = b4
		goto e
	}
	W = ak
	goto cQ
cO:
	lX = m.G27
	if b5 != lX {
		goto cS
	}
	lY = m.G27
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+44))
	l3 = m.T0[lZ].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	ak = l3
	goto l
cP:
	*(*int32)(unsafe.Add(a, uint32(r))) = eH + 1
	lW = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ak = lW
	goto l
cS:
	l4 = m.G25
	if b5 == l4 {
		l5 = m.G25
		l6 = *(*int32)(unsafe.Add(a, uint32(l5)+44))
		l7 = m.T0[l6].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		ak = l7
		goto l
	}
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[48])))
	ma = m.Env.PyObject_Format(m, r, l9)
	a = m.M
	ak = ma
	goto l
cR:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	eX = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eX {
		goto aL
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = eY
	if eY != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	goto aA
cG:
	mn = m.Env.PyObject_GetAttr(m, b8, eZ)
	a = m.M
	s = mn
	goto cH
cJ:
	b9 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b9
	if b9 == 0 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	e7 = b9
cU:
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e8
	if e8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aM:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ca = mq
	goto cK
cT:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e6 {
		goto aM
	}
	e7 = e6
	goto cU
aG:
	fe = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[32])))
	ce = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[50])))
	mB = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, mA, ce, mB)
	a = m.M
	if aA == 0 {
		goto cV
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ff {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ff + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aA
	L = aA
cX:
	mF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(mF)+8))
	if a0 != 0 {
		goto cY
	}
	fh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fh + 11148
	mG = m.G17
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_Format(m, mH, fh+68169, b+32)
	a = m.M
	c = 875
	goto a
cV:
	fg = m.Env.PyErr_Occurred(m)
	a = m.M
	if fg == 0 {
		goto aN
	}
	mC = m.G20
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = m.Env.PyErr_GivenExceptionMatches(m, fg, mD)
	a = m.M
	if mE != 0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	c = 875
	goto a
aN:
	cf = Fn6258(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cf
	if cf != 0 {
		L = cf
		goto cX
	}
	c = 875
	goto a
cZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
cY:
	mJ = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[35])))
	mK = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(mK)+72))
	if fj == 0 {
		goto c0
	}
	mL = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, a0, fi)
	a = m.M
	X = mL
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = X
	aB = 875
	if X == 0 {
		c = aB
		goto a
	}
	mN = *(*int32)(unsafe.Add(a, uint32(L)+4))
	mO = m.G32
	if mN == mO {
		goto c2
	}
	aC = L
	Y = 0
	fo = b + 228
	fp = -2147483648
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = X
	fq = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = mP
	N = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = N
	if N == 0 {
		ch = Y
		goto c4
	}
	fr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fr {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = fr + 1
c5:
	mQ = m.Env.PyObject_Vectorcall(m, aC, fo, fp, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = mQ
	if Y == 0 {
		goto K
	}
	fs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fs {
		goto K
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ft
	if ft != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
K:
	fu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fu {
		goto aO
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fv
	if fv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 0
	fw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fw {
		goto aP
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fx
	if fx != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	fy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fy {
		goto aQ
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fz
	if fz != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aQ:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if fB != 0 {
		goto c6
	}
	ch = fA
c4:
	fC = 875
	if ch == 0 {
		c = fC
		goto a
	}
	F = ch
	G = fC
	goto e
c0:
	mM = m.Env.PyObject_GetAttr(m, a0, fi)
	a = m.M
	X = mM
	goto c1
c2:
	a1 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fk {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fk + 1
c7:
	fl = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fl {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fl + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = a1
	fm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fm {
		goto aR
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fn
	if fn != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aR:
	aC = a1
	Y = cg
	fo = b + 224
	fp = 1
	goto c3
c6:
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[53])))
	t = Fn6705(m, fB, mS)
	a = m.M
	if t == 0 {
		c = aB
		goto a
	}
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ci
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(b)+284))
	mV = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[54])))
	A = Fn6705(m, mU, mV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = A
	if A == ci {
		goto aj
	}
	mW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	mX = m.G32
	if mW == mX {
		goto c9
	}
	aD = A
	ck = ci
	fH = b + 228
	fI = -2147483648
da:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ck
	aE = Fn6235(m, aD, fH, fI, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aE
	Fn6160(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cl
	fJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fJ {
		goto aS
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fK
	if fK != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aS:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fL
	if aE == fL {
		goto aj
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fM {
		goto aT
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fN
	if fN != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aT:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+284))
	fO = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < fO {
		goto aU
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = fP
	if fP != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aU:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fQ
	Fn6706(m, l1, b+268, b+264, b+260)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fQ
	mY = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[55])))
	j = Fn6228(m, mZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = j
	if j != 0 {
		goto db
	}
	w = t
	aF = 876
	goto h
c9:
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fD {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = fD + 1
dc:
	fE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fE {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fE + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = a2
	fF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fF {
		goto aV
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fG
	if fG != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aV:
	aD = a2
	ck = cj
	fH = b + 224
	fI = 1
	goto da
db:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if m0 == 0 {
		fR = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = fR + 11148
		m1 = m.G17
		m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
		m3 = m.Env.PyErr_Format(m, m2, fR+68169, b+144)
		a = m.M
		k = t
		l = j
		n = 878
		goto d
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	if m4 == 0 {
		fS = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = fS + 43940
		m5 = m.G17
		m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
		m7 = m.Env.PyErr_Format(m, m6, fS+68169, b+160)
		a = m.M
		k = t
		l = j
		n = 879
		goto d
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	if m8 == 0 {
		fT = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+176)) = fT + 28047
		m9 = m.G17
		na = *(*int32)(unsafe.Add(a, uint32(m9)))
		nb = m.Env.PyErr_Format(m, na, fT+68169, b+176)
		a = m.M
		k = t
		l = j
		n = 881
		goto d
	}
	nc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	nd = m.G32
	if nc == nd {
		goto de
	}
	al = j
	co = 0
	fY = b + 224 | 4
	fZ = -2147483648
df:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ne = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	nf = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ng
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = co
	nh = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = nh
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ne
	ni = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = O
	nj = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nj
	if O == 0 {
		cw = al
		goto C
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f0 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = f0 + 1
dg:
	nk = m.Env.PyObject_Vectorcall(m, al, fY, fZ, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = nk
	Fn6160(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f1 {
		goto aW
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f2
	if f2 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f3 {
		goto aX
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = f4
	if f4 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aX:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cq
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if f5 == cq {
		cw = cq
		goto C
	}
	f6 = Fn6701(m, l0, f5, b+300)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(b)+284))
	f7 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < f7 {
		goto aY
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = f8
	if f8 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
aY:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = f9
	if f6 == 1 {
		goto dh
	}
	if f6 != 0 {
		cw = f9
		goto C
	}
	nl = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	am = nl
	h = t
	goto D
de:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fU {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = fU + 1
di:
	fV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fV {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = fV + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = a4
	fW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fW {
		goto aZ
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fX
	if fX != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aZ:
	al = a4
	co = a3
	fY = b + 224
	fZ = 1
	goto df
dh:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = t
	nm = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = nm
	nn = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = nn
	no = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = no
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
ak:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if a5 == 0 {
		goto L
	}
	gs = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gs {
		goto L
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gt
	if gt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
L:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gu
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if a6 == gu {
		goto M
	}
	gv = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gv {
		goto M
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gw
	if gw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
M:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gx
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if a7 == gx {
		goto N
	}
	gy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gy {
		goto N
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gz
	if gz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
N:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gA
	if h == gA {
		goto f
	}
	nH = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[30])))
	nI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(nI)+64))
	if gC != 0 {
		goto dk
	}
	nJ = m.Env.PyObject_Call(m, h, gB, int32(0))
	a = m.M
	an = nJ
a0:
	gE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gE {
		goto a1
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gF
	if gF != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a1:
	if an != 0 {
		goto dl
	}
	c = 875
	goto a
bN:
	nu = m.Env.PyObject_GetAttr(m, am, ga)
	a = m.M
	P = nu
	goto bO
bP:
	nv = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[31])))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+28))
	nw = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(nw)+76))
	if ge == 0 {
		goto dm
	}
	nx = m.T0[ge].(func(*base.Module, int32, int32, int32) int32)(m, cs, gd, P)
	a = m.M
	gf = nx
dn:
	ct = 0
	if gf < ct {
		k = h
		l = ct
		n = gc
		goto d
	}
	gg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gg {
		goto a2
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gh
	if gh != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a2:
	nz = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[57])))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	nA = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(nA)+72))
	if gj == 0 {
		goto do
	}
	nB = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, cu, gi)
	a = m.M
	Q = nB
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Q
	gk = 885
	if Q == 0 {
		k = h
		l = ct
		n = gk
		goto d
	}
	nD = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[57])))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	nE = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(nE)+76))
	if gm == 0 {
		goto dq
	}
	nF = m.T0[gm].(func(*base.Module, int32, int32, int32) int32)(m, cv, gl, Q)
	a = m.M
	gn = nF
dr:
	gp = 0
	if gn < gp {
		k = h
		l = gp
		n = gk
		goto d
	}
	gq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gq {
		goto a3
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gr
	if gr != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	goto ak
dm:
	ny = m.Env.PyObject_SetAttr(m, cs, gd, P)
	a = m.M
	gf = ny
	goto dn
do:
	nC = m.Env.PyObject_GetAttr(m, cu, gi)
	a = m.M
	Q = nC
	goto dp
dq:
	nG = m.Env.PyObject_SetAttr(m, cv, gl, Q)
	a = m.M
	gn = nG
	goto dr
dk:
	nK = m.G1
	nL = m.Env.Py_EnterRecursiveCall(m, nK+14230)
	a = m.M
	if nL != 0 {
		goto a4
	}
	gD = m.T0[gC].(func(*base.Module, int32, int32, int32) int32)(m, h, gB, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gD != 0 {
		an = gD
		goto a0
	}
	nM = m.Env.PyErr_Occurred(m)
	a = m.M
	if nM != 0 {
		goto a4
	}
	nN = m.G1
	nO = m.G24
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	m.Env.PyErr_SetString(m, nP, nN+53462)
	a = m.M
a4:
	an = 0
	goto a0
dl:
	gG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gG {
		goto a5
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gH
	if gH != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	goto f
bJ:
	nV = m.G1
	nW = m.Env.Py_EnterRecursiveCall(m, nV+14230)
	a = m.M
	if nW != 0 {
		goto a6
	}
	gU = m.T0[gT].(func(*base.Module, int32, int32, int32) int32)(m, w, ba, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gU != 0 {
		u = gU
		goto ae
	}
	nX = m.Env.PyErr_Occurred(m)
	a = m.M
	if nX != 0 {
		goto a6
	}
	nY = m.G1
	nZ = m.G24
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	m.Env.PyErr_SetString(m, n0, nY+53462)
	a = m.M
a6:
	u = 0
	goto ae
bK:
	n5 = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	cy = n5
	goto bL
bM:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if bb == 0 {
		goto O
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < g2 {
		goto O
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = g3
	if g3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
O:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = g4
	bc = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if bc == g4 {
		goto P
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < g5 {
		goto P
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = g6
	if g6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
P:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g7
	bd = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bd == g7 {
		goto Q
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < g8 {
		goto Q
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = g9
	if g9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
Q:
	ha = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	be = *(*int32)(unsafe.Add(a, uint32(ha)))
	oa = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(ha))) = oa
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hb
	bf = *(*int32)(unsafe.Add(a, uint32(b)+260))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if be == hb {
		goto R
	}
	hc = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hc {
		goto R
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hd
	if hd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
R:
	if bg == 0 {
		goto S
	}
	he = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < he {
		goto S
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hf
	if hf != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
S:
	if bf == 0 {
		goto f
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hg {
		goto f
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hh
	if hh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto f
bI:
	oe = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[57])))
	of = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(of)+72))
	if hk == 0 {
		goto ds
	}
	og = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, bh, hj)
	a = m.M
	v = og
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = v
	if v != 0 {
		goto du
	}
	H = 886
	goto b
ds:
	oh = m.Env.PyObject_GetAttr(m, bh, hj)
	a = m.M
	v = oh
	goto dt
du:
	oi = m.G26
	if v == oi {
		goto a7
	}
	oj = m.G14
	if v == oj {
		goto a7
	}
	ok = m.G5
	if v != ok {
		goto dv
	}
a7:
	ol = m.G26
	hm = base.B2i32(v == ol)
dw:
	hn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hn {
		goto a8
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ho
	if ho != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a8:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hp
	if hm == hp {
		goto dx
	}
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hq
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[58])))
	hr = Fn6228(m, on)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hr
	cA = 887
	if hr == hq {
		c = cA
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bi != 0 {
		goto dy
	}
	hs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hs + 11158
	oo = m.G43
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_Format(m, op, hs+10711, b+128)
	a = m.M
	c = 888
	goto a
dv:
	hl = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if 0 <= hl {
		hm = hl
		goto dw
	}
	c = 886
	goto a
dx:
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[45])))
	if oH == 0 {
		goto a9
	}
	oI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(oI)+8))
	if bl != 0 {
		goto dz
	}
	hT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hT + 11148
	oJ = m.G17
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = m.Env.PyErr_Format(m, oK, hT+68169, b+112)
	a = m.M
	c = 893
	goto a
dy:
	or = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[57])))
	os = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(os)+72))
	if hu == 0 {
		goto dA
	}
	ot = m.T0[hu].(func(*base.Module, int32, int32) int32)(m, bi, ht)
	a = m.M
	Z = ot
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = Z
	if Z != 0 {
		goto dC
	}
	c = 888
	goto a
dA:
	ou = m.Env.PyObject_GetAttr(m, bi, ht)
	a = m.M
	Z = ou
	goto dB
dC:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ov = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ow = m.G32
	if ov == ow {
		goto dD
	}
	aG = 0
	bj = b + 228
	bk = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aG
	ox = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ox
	oy = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[59])))
	if aa == 0 {
		c = cA
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hz {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = hz + 1
dE:
	oz = *(*int32)(unsafe.Add(a, uint32(b)+284))
	cE = m.Env.PyObject_Vectorcall(m, oz, bj, bk, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cE
	Fn6160(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 0
	hA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hA {
		goto ba
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hB
	if hB != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	hC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hC {
		goto bb
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hD
	if hD != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bb:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+284))
	hE = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < hE {
		goto bc
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = hF
	if hF != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
bc:
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hG
	if cE == hG {
		c = cA
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[60])))
	R = Fn6228(m, oB)
	a = m.M
	if R != 0 {
		goto dF
	}
	H = 891
	goto b
dD:
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ap
	cB = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hv {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = hv + 1
dG:
	hw = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < hw {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = hw + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cB
	cC = 2
	cD = b + 224
	hx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hx {
		aG = ap
		bj = cD
		bk = cC
		goto T
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hy
	if hy != 0 {
		aG = ap
		bj = cD
		bk = cC
		goto T
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	aG = ap
	bj = cD
	bk = cC
	goto T
dF:
	oC = *(*int32)(unsafe.Add(a, uint32(R)+4))
	oD = m.G32
	if oC == oD {
		goto dI
	}
	hL = b + 228
	aH = R
	hM = -2147483647
dJ:
	hN = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hN
	oE = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = oE
	hO = 0
	aI = Fn6235(m, aH, hL, hM, hO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aI
	Fn6160(m, hN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hP {
		goto bd
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hQ
	if hQ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bd:
	if aI != 0 {
		goto dK
	}
	c = 891
	goto a
dI:
	cG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(R)+8))
	hH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < hH {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = hH + 1
dL:
	hI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < hI {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = hI + 1
dM:
	hJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hJ {
		goto be
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hK
	if hK != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
be:
	hL = b + 224
	aH = cH
	hM = 2
	goto dJ
dK:
	hR = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hR {
		goto bf
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hS
	if hS != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bf:
	oF = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cI = 0
	Fn6291(m, oF, cI, cI, cI)
	a = m.M
	H = 892
	goto b
a9:
	h0 = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[32])))
	cJ = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[50])))
	oW = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, oV, cJ, oW)
	a = m.M
	if bm == 0 {
		goto dN
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < h1 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = h1 + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bm
dP:
	o0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(o0)+8))
	if bn != 0 {
		goto dQ
	}
	h4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h4 + 11148
	o1 = m.G17
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = m.Env.PyErr_Format(m, o2, h4+68169, b+64)
	a = m.M
	c = 894
	goto a
dz:
	oM = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[35])))
	oN = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(oN)+72))
	if hV == 0 {
		goto dR
	}
	oO = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, bl, hU)
	a = m.M
	aq = oO
dS:
	hW = 893
	if aq == 0 {
		H = hW
		goto b
	}
	hX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hX {
		goto bg
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hY
	if hY != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	oQ = m.G5
	if aq != oQ {
		goto a9
	}
	oR = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[61])))
	oT = m.G12
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	hZ = 0
	Fn6291(m, oU, oS, hZ, hZ)
	a = m.M
	H = hW
	goto b
dR:
	oP = m.Env.PyObject_GetAttr(m, bl, hU)
	a = m.M
	aq = oP
	goto dS
dN:
	h2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h2 == 0 {
		goto bh
	}
	oX = m.G20
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	oZ = m.Env.PyErr_GivenExceptionMatches(m, h2, oY)
	a = m.M
	if oZ != 0 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	c = 894
	goto a
bh:
	h3 = Fn6258(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = h3
	if h3 != 0 {
		goto dP
	}
	c = 894
	goto a
dT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bh
dQ:
	o4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[35])))
	o5 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(o5)+72))
	if h6 == 0 {
		goto dU
	}
	o6 = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, bn, h5)
	a = m.M
	ab = o6
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ab
	ar = 894
	if ab == 0 {
		c = ar
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+284))
	o8 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	o9 = m.G32
	if o8 == o9 {
		goto dW
	}
	B = 0
	bo = b + 228
	bp = -2147483648
U:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ab
	ib = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = pa
	S = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = S
	if S == 0 {
		cQ = B
		goto dX
	}
	ic = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ic {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ic + 1
dY:
	pb = *(*int32)(unsafe.Add(a, uint32(b)+284))
	C = m.Env.PyObject_Vectorcall(m, pb, bo, bp, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = C
	if B == 0 {
		goto V
	}
	id = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < id {
		goto V
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ie
	if ie != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	ig = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ig {
		goto bi
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ih
	if ih != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	ii = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ii {
		goto bj
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ij
	if ij != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ik = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ik {
		goto bk
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = il
	if il != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bk:
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = im
	if C != 0 {
		goto dZ
	}
	cQ = im
dX:
	in = 894
	if cQ == 0 {
		c = in
		goto a
	}
	F = cQ
	G = in
	goto e
dU:
	o7 = m.Env.PyObject_GetAttr(m, bn, h5)
	a = m.M
	ab = o7
	goto dV
dW:
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < h7 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h7 + 1
d0:
	h8 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < h8 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = h8 + 1
d1:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cL
	cN = 1
	cO = b + 224
	h9 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < h9 {
		B = aJ
		bo = cO
		bp = cN
		goto U
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = ia
	if ia != 0 {
		B = aJ
		bo = cO
		bp = cN
		goto U
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	B = aJ
	bo = cO
	bp = cN
	goto U
dZ:
	pc = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[53])))
	ac = m.Env.X_PyType_Lookup(m, io, ip)
	a = m.M
	if ac == 0 {
		goto d2
	}
	pd = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(pd)+136))
	if iq != 0 {
		goto d3
	}
	ir = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ir {
		e = ac
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ir + 1
	e = ac
bl:
	it = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = it
	pg = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(C)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[54])))
	ad = m.Env.X_PyType_Lookup(m, iu, iv)
	a = m.M
	if ad == it {
		goto bA
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+136))
	if ix != 0 {
		goto d4
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iy {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = iy + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ad
	ae = ad
	iz = iw
d6:
	pi = m.G32
	if iz == pi {
		goto d7
	}
	aK = ae
	as = 0
	iE = b + 228
	iF = -2147483648
d8:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = as
	pj = Fn6235(m, aK, iE, iF, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = pj
	if as == cR {
		goto W
	}
	iG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iG {
		goto W
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iH
	if iH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 0
	iI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iI {
		goto bm
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iJ
	if iJ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bm:
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iK
	bt = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if bt == iK {
		goto s
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iL {
		goto bn
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = iM
	if iM != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	iN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iN {
		goto bo
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iO
	if iO != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	pk = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cS = pk
d9:
	T = *(*int32)(unsafe.Add(a, uint32(cS)))
	if T == 0 {
		goto ea
	}
	pl = m.G5
	if T != pl {
		goto eb
	}
ea:
	iP = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if iP != 0 {
		cS = iP
		goto d9
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aL
	iS = aL
	cT = aL
	cU = aL
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cU
	pn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(pn)+8))
	if bv != 0 {
		goto ed
	}
	iT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iT + 11148
	po = m.G17
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = m.Env.PyErr_Format(m, pp, iT+68169, b+80)
	a = m.M
	c0 = e
	goto v
d3:
	is = m.T0[iq].(func(*base.Module, int32, int32, int32) int32)(m, ac, C, io)
	a = m.M
	if is == 0 {
		c = ar
		goto a
	}
	e = is
	goto bl
d2:
	pe = m.G4
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	m.Env.PyErr_SetObject(m, pf, ip)
	a = m.M
	c = ar
	goto a
d4:
	bq = m.T0[ix].(func(*base.Module, int32, int32, int32) int32)(m, ad, C, iu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bq
	if bq == 0 {
		goto s
	}
	ph = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	ae = bq
	iz = ph
	goto d6
d7:
	br = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	iA = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < iA {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = iA + 1
ee:
	iB = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < iB {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = iB + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bs
	iC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iC {
		goto bp
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iD
	if iD != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bp:
	aK = bs
	as = br
	iE = b + 224
	iF = 1
	goto d8
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = T
	iQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iQ {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = iQ + 1
eg:
	bu = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bu
	iR = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < iR {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = iR + 1
eh:
	pm = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	iS = T
	cT = bu
	cU = pm
	goto ec
ed:
	pr = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[35])))
	ps = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(ps)+72))
	if iV == 0 {
		goto ei
	}
	pt = m.T0[iV].(func(*base.Module, int32, int32) int32)(m, bv, iU)
	a = m.M
	f = pt
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = f
	if f == 0 {
		c0 = e
		goto v
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bw != 0 {
		goto ek
	}
	iW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iW + 11158
	pv = m.G43
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	px = m.Env.PyErr_Format(m, pw, iW+10711, b+96)
	a = m.M
	D = f
	o = e
	goto c
ei:
	pu = m.Env.PyObject_GetAttr(m, bv, iU)
	a = m.M
	f = pu
	goto ej
ek:
	py = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[31])))
	pz = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(pz)+72))
	if iY == 0 {
		goto el
	}
	pA = m.T0[iY].(func(*base.Module, int32, int32) int32)(m, bw, iX)
	a = m.M
	g = pA
em:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = g
	if g == 0 {
		D = f
		o = e
		goto c
	}
	pC = m.G5
	if g != pC {
		goto en
	}
	pD = m.G1
	pE = m.G16
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	m.Env.PyErr_SetString(m, pF, pD+67885)
	a = m.M
	D = f
	o = e
	goto c
el:
	pB = m.Env.PyObject_GetAttr(m, bw, iX)
	a = m.M
	g = pB
	goto em
en:
	pG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	pH = m.G9
	if pG != pH {
		goto eo
	}
	pI = *(*int32)(unsafe.Add(a, uint32(g)))
	if pI != 1 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = g
i:
	pK = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[63])))
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	pL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(pL)+64))
	if i7 == 0 {
		goto eq
	}
	pM = m.G1
	pN = m.Env.Py_EnterRecursiveCall(m, pM+14230)
	a = m.M
	if pN != 0 {
		goto X
	}
	cW = m.T0[i7].(func(*base.Module, int32, int32, int32) int32)(m, f, i5, i6)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cW == 0 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cW
	aM = cW
es:
	i8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i8 {
		goto bq
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = i9
	if i9 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	cY = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ja = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ja {
		goto br
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = jb
	if jb != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	jc = Fn6701(m, l0, aM, b+300)
	a = m.M
	jd = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jd {
		goto bs
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = je
	if je != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bs:
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jf
	if jc == 1 {
		goto bH
	}
	if jc != 0 {
		D = jf
		o = e
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	jg = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < jg {
		goto bt
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = jh
	if jh != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	aN = cT
	U = e
	goto ad
bu:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto i
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = g
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cV
	pJ = m.G9
	i2 = Fn6235(m, pJ, b+228, -2147483647, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = i2
	if i2 == cV {
		D = f
		o = e
		goto c
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i3 {
		goto i
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = i4
	if i4 != 0 {
		goto i
	}
	goto bu
ep:
	iZ = m.Env.PyDict_Copy(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = iZ
	if iZ == 0 {
		D = f
		o = e
		goto c
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i0 {
		goto i
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = i1
	if i1 == 0 {
		goto bu
	}
	goto i
eq:
	cX = m.Env.PyObject_Call(m, f, i5, i6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cX
	if cX == 0 {
		D = f
		o = e
		goto c
	}
	aM = cX
	goto es
X:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	D = f
	o = e
	goto c
er:
	pO = m.Env.PyErr_Occurred(m)
	a = m.M
	if pO != 0 {
		goto X
	}
	pP = m.G1
	pQ = m.G24
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	m.Env.PyErr_SetString(m, pR, pP+53462)
	a = m.M
	goto X
bF:
	p5 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	c3 = p5
	goto bG
bD:
	jH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jH {
		goto g
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jI
	if jI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto g
}
func Fn7807(m *base.Module, l0 int32) int32 {
	a := m.M
	var lq, b, lr, dO, ls, lt, lu, dP, dQ, cm, cR, dR, dS, dT, dU, dV int32
	var dW, cS, lv, lw, lx, ly, cT, dX, cU, dY, lz, dZ, cV, lA, d0, lB int32
	var d1, d2, d3, d4, d5, d6, d7, cW, O, bG, d8, d9, cX, lC, lD, a0 int32
	var cn, aM, lE, lF, ea, eb, lG, ec, ed, cY, bH, lH, lI, cZ, co, c0 int32
	var c1, cp, cq, c2, c3, cr, c4, lJ, lK, ee, ef, cs, lL, ct, eg, eh int32
	var lM, ei, ej, c5, cu, ek, lN, el, em, c6, c7, en, eo, ep, eq, er int32
	var c8, K, x, lO, lP, lQ, es, lR, et, lS, eu, lT, ev, lU, ew, lV int32
	var ex, lW, ey, lX, ez, lY, eA, lZ, eB, l1, eC, l2, eD, l3, eE, l4 int32
	var eF, l5, eG, l6, eH, bI, l7, eI, l8, eJ, l9, eK, ma, eL, mb, mc int32
	var eM, bJ, eN, eO, eP, eQ, md, me, c9, mf, mg, mh, eR, eS, eT, eU int32
	var eV, eW, eX, mi, mj, eY, mk, bK, bL, eZ, e0, e1, e2, e3, ml, e4 int32
	var mm, mn, mo, da, mp, e5, mq, mr, ms, db, mt, mu, mv, mw, dc, mx int32
	var my, e6, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM int32
	var mN, dd, a1, de, e7, mO, mP, mQ, e8, e9, fa, mR, bM, mS, aN, fb int32
	var mT, fc, a2, fd, mU, mV, mW, fe, ff, fg, fh, df, mX, mY, mZ, ag int32
	var fi, fj, cv, fk, a3, fl, m0, m1, m2, fm, fn, a4, fo, m3, m4, m5 int32
	var fp, fq, fr, fs, dg, m6, m7, m8, ah, ft, fu, cw, fv, a5, fw, m9 int32
	var na, nb, fx, fy, a6, fz, nc, nd, ne, fA, fB, fC, fD, cx, nf, ng int32
	var nh, ni, T, dh, fE, fF, a7, fG, a8, fH, nj, nk, nl, fI, fJ, a9 int32
	var fK, nm, nn, no, fL, fM, ba, fN, np, nq, nr, fO, fP, fQ, fR, fS int32
	var ns, di, nt, aO, fT, nu, fU, bb, fV, nv, nw, nx, fW, fX, fY, fZ int32
	var au, ny, nz, nA, nB, nC, nD, nE, nF, f0, nG, bc, aH, nH, nI, nJ int32
	var nK, nL, nM, nN, nO, dj, f1, bd, nP, nQ, nR, f2, f3, f4, f5, f6 int32
	var f7, nS, cy, nT, aP, f8, nU, nV, be, f9, ga, nW, nX, nY, gb, gc int32
	var gd, ge, cz, nZ, n0, n1, n2, U, dk, gf, gg, bf, gh, bg, gi, n3 int32
	var n4, n5, gj, gk, bh, gl, n6, n7, n8, gm, gn, bi, gp, n9, oa, ob int32
	var gq, gr, gs, gt, dl, oc, od, oe, ai, gu, gv, cA, gw, bj, gx, of int32
	var og, oh, gy, gz, bk, gA, oi, oj, ok, gB, gC, gD, gE, gF, ol, dm int32
	var om, aQ, gG, on, gH, bl, gI, oo, op, oq, gJ, gK, gL, gM, gN, or int32
	var aj, gO, gP, cB, gQ, bm, gR, os, ot, ou, gS, gT, bn, gU, ov, ow int32
	var ox, gV, gW, gX, gY, gZ, oy, Z, oz, aR, g0, oA, g1, bo, g2, oB int32
	var oC, oD, g3, g4, g5, g6, bN, oE, oF, oG, oH, z, bO, g7, g8, g9 int32
	var ha, ak, hb, bp, hc, oI, oJ, oK, hd, he, bq, hf, oL, oM, oN, hg int32
	var hh, br, hi, oO, oP, oQ, hj, hk, bs, hl, oR, oS, oT, hm, hn, bt int32
	var ho, oU, oV, oW, hp, hq, hr, hs, ht, oX, oY, al, oZ, o0, o1, o2 int32
	var hu, hv, hw, hx, hy, o3, o4, am, o5, o6, o7, o8, hz, hA, hB, hC int32
	var hD, cC, o9, pa, pb, pc, V, dn, hE, hF, bu, hG, bv, hH, pd, pe int32
	var pf, hI, hJ, bw, hK, pg, ph, pi, hL, hM, bx, hN, pj, pk, pl, hO int32
	var hP, hQ, hR, cD, pm, pn, po, pp, W, do, hS, hT, by, hU, bz, hV int32
	var pq, pr, ps, hW, hX, bA, hY, pt, pu, pv, hZ, h0, bB, h1, pw, px int32
	var py, h2, h3, h4, h5, h6, dp, pz, pA, pB, pC, dq, pD, pE, pF, pG int32
	var h7, v, bP, pH, pI, pJ, h8, pK, pL, pM, h9, pN, pO, pP, ia, pQ int32
	var pR, pS, dr, pT, pU, pV, pW, pX, ib, ic, id, pY, ds, cE, ie, aI int32
	var dt, ig, pZ, p0, p1, ih, ii, p2, p3, aS, p4, p5, bC, bD, ij, ik int32
	var il, im, E, in, io, ip, iq, cF, u, ir, is, it, w, iu, iv, p6 int32
	var s, p7, p8, iw, ix, X, cG, iy, p9, qa, qb, iz, qc, qd, qe, iA int32
	var qf, qg, qh, bQ, du, qi, qj, qk, ql, av, qm, bR, qn, qo, qp, iB int32
	var qq, qr, iC, iD, iE, cH, aa, iF, qs, qt, qu, iG, qv, qw, qx, bS int32
	var dv, qy, qz, qA, qB, aw, qC, bT, qD, qE, qF, iH, qG, qH, iI, iJ int32
	var iK, qI, qJ, aT, qK, iL, qL, qM, qN, iM, iN, iO, iP, iQ, iR, iS int32
	var iT, iU, aU, qO, qP, bU, bE, iV, iW, iX, iY, qQ, qR, qS, iZ, i0 int32
	var ab, i1, dw, i2, qT, qU, qV, i3, i4, qW, qX, qY, cI, bV, qZ, q0 int32
	var q1, q2, aJ, q3, bW, i5, i6, q4, q5, q6, i7, i8, Y, i9, cJ, ja int32
	var q7, q8, q9, jb, jc, ra, rb, rc, jd, je, rd, re, rf, cK, bX, rg int32
	var rh, ri, rj, aK, rk, bY, jf, jg, rl, rm, rn, jh, ji, ac, jj, dx int32
	var jk, ro, rp, rq, jl, jm, rr, rs, rt, cL, bZ, ru, rv, rw, rx, aL int32
	var ry, b0, jn, jo, rz, rA, rB, jp, jq, jr, cM, rC, js, rD, rE, t int32
	var ad, jt, dy, ju, rF, rG, rH, jv, jw, rI, rJ, rK, dz, b1, rL, rM int32
	var rN, rO, ax, rP, b2, rQ, rR, rS, jx, rT, rU, jy, jz, jA, jB, L int32
	var jC, b3, jD, rV, rW, rX, jE, jF, rY, rZ, r0, jG, jH, r1, r2, r3 int32
	var jI, jJ, r4, r5, r6, dA, b4, r7, r8, r9, sa, ay, sb, b5, sc, sd int32
	var se, jK, sf, sg, jL, jM, jN, jO, jP, sh, si, sj, aV, sk, jQ, jR int32
	var sl, sm, sn, jS, jT, jU, jV, dB, dC, so, jW, sp, f, ae, jX, dD int32
	var jY, sq, sr, ss, jZ, j0, st, su, sv, dE, b6, sw, sx, sy, sz, az int32
	var sA, b7, sB, sC, sD, j1, sE, sF, j2, j3, j4, j5, aA, j6, j7, j8 int32
	var sG, sH, sI, cN, b8, sJ, sK, sL, sM, aB, sN, b9, sO, sP, sQ, j9 int32
	var sR, sS, ka, kb, kc, kd, aC, ke, kf, kg, sT, sU, sV, dF, ca, sW int32
	var sX, sY, sZ, aD, s0, cb, s1, s2, s3, kh, s4, s5, ki, kj, kk, kl int32
	var af, km, dG, kn, s6, s7, s8, ko, kp, s9, ta, tb, cO, cc, tc, td int32
	var te, tf, aE, tg, cd, th, ti, tj, kq, tk, tl, kr, ks, kt, ku, F int32
	var dH, aF, tm, tn, to, tp, y, kv, kw, tq, tr, ts, kx, ky, tt, tu int32
	var tv, kz, kA, tw, tx, ty, kB, kC, tz, tA, tB, kD, kE, tC, tD, tE int32
	var kF, kG, tF, tG, tH, kH, ce, tI, tJ, tK, tL, an, tM, kI, kJ, kK int32
	var kL, kM, kN, tN, tO, tP, kO, tQ, tR, kP, kQ, kR, kS, kT, tS, tT int32
	var tU, aW, tV, kU, kV, tW, tX, tY, kW, kX, kY, kZ, bF, k0, k1, tZ int32
	var t0, t1, k2, k3, g, h, i, j, ao, ap, aq, k4, k5, k6, q, r int32
	var ar, as, at, k7, N, P, Q, R, S, k8, k9, dI, k, l, n, o int32
	var p, la, lb, cf, cg, ch, ci, G, H, I, J, lc, ld, cj, ck, cl int32
	var A, B, C, D, le, lf, aX, aY, aZ, cP, lg, lh, li, t2, t3, t4 int32
	var dJ, dK, lj, lk, c, d, e, t5, ll, t6, t7, dL, lm, cQ, t8, ln int32
	var lo, t9, ua, ub, uc, aG, ud, ue, lp, dM, dN int32
	var uf, ug int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lz, qm, qC, qK, q3, rk, ry, rP, sb, sk, sA, sN, s0, tg, tM, tV
	lq = m.G0
	b = lq - 256
	m.G0 = b
	lr = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[64])))
	if dO == 0 {
		goto bh
	}
	if dO != l0 {
		goto bi
	}
	dM = 0
	dN = b
C:
	m.G0 = dN + 256
	return dM
bh:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dP {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dP + 1
bj:
	dQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[64]))) = l0
	cm = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[65]))) = cm
	cR = 0
	if cm != 0 {
		goto bk
	}
	c = b
	d = cR
	e = 1
a:
	t5 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[64])))
	if ll == 0 {
		goto bl
	}
	t6 = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[65])))
	if d^1|base.B2i32(t7 == 0) != 0 {
		cQ = ll
		goto bm
	}
	dL = m.G1
	Fn7830(m, dL+56585, e, dL+2662)
	a = m.M
	lm = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[64])))
	if lm == 0 {
		aG = c
		goto k
	}
	cQ = lm
bm:
	t8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[64]))) = 0
	ln = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ln {
		aG = c
		goto k
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = lo
	if lo != 0 {
		aG = c
		goto k
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	aG = c
k:
	ud = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[64])))
	if ue != 0 {
		goto bn
	}
	lp = -1
bo:
	dM = lp
	dN = aG
	goto C
bi:
	ls = m.G1
	lt = m.G6
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	m.Env.PyErr_SetString(m, lu, ls+105296)
	a = m.M
	dM = -1
	dN = b
	goto C
bk:
	dR = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dR {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dR + 1
bp:
	dS = m.G1
	dT = m.Env.PyImport_AddModuleRef(m, dS+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[66]))) = dT
	if dT == 0 {
		c = b
		d = cR
		e = 1
		goto a
	}
	dU = m.G1
	dV = m.Env.PyImport_AddModuleRef(m, dU+69227)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[67]))) = dV
	if dV == 0 {
		c = b
		d = cR
		e = 1
		goto a
	}
	dW = 0
	cS = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[64])))
	lw = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[66])))
	lx = m.Env.PyObject_SetAttrString(m, lv, cS+88977, lw)
	a = m.M
	if !(dW <= lx) {
		c = b
		d = dW
		e = 1
		goto a
	}
	ly = m.G7
	cT = *(*int32)(unsafe.Add(a, uint32(ly)))
	if cT&-65536 == 51314688 {
		goto bq
	}
	dX = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cT) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cT)>>(uint(dX)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cU + 56590
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cU + 58431
	dY = b + 48
	lz = m.Env.PyOS_snprintf(m, dY, int32(200), cU+79963, b+dX)
	a = m.M
	dZ = 1
	cV = 0
	lA = m.Env.PyErr_WarnEx(m, cV, dY, dZ)
	a = m.M
	if lA < cV {
		c = b
		d = cV
		e = dZ
		goto a
	}
bq:
	d0 = 0
	lB = m.G1
	d1 = m.Env.PyTuple_New(m, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[68]))) = d1
	if d1 == 0 {
		c = b
		d = d0
		e = 1
		goto a
	}
	d2 = 0
	d3 = m.G1
	d4 = m.Env.PyBytes_FromStringAndSize(m, d3+107829, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[69]))) = d4
	if d4 == 0 {
		c = b
		d = d2
		e = 1
		goto a
	}
	d5 = 0
	d6 = m.G1
	d7 = m.Env.PyUnicode_FromStringAndSize(m, d6+107829, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[70]))) = d7
	if d7 == 0 {
		c = b
		d = d5
		e = 1
		goto a
	}
	cW = 0
	O = m.Env.PyBytes_FromStringAndSize(m, cW, int32(5345))
	a = m.M
	if O == cW {
		c = b
		d = cW
		e = 1
		goto a
	}
	bG = O + 16
	d8 = 0
	d9 = d8
	cX = d8
br:
	lC = m.G1
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(lC+443776+cX))))
	a0 = d9
	cn = lD | 65280
	aM = cX + 1
bs:
	if cn&1 == 0 {
		goto bt
	}
	lE = m.G1
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(lE+443776+aM))))
	*(*uint8)(unsafe.Add(a, uint32(bG+a0))) = uint8(lF)
	ea = 1
	cp = a0 + ea
	cq = aM + ea
bu:
	if 5345 <= uint32(cp) {
		goto bv
	}
	if cn&512 == 0 {
		d9 = cp
		cX = cq
		goto br
	}
	a0 = cp
	cn = int32(uint32(cn) >> 1)
	aM = cq
	goto bs
bv:
	if cq != 3621 {
		goto bw
	}
	c2 = 0
	c3 = c2
	cr = c2
	c4 = c2
bx:
	lJ = m.G1
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(lJ+442416+cr))))
	ee = lK & 127
	ef = 0
	cs = m.Env.PyUnicode_DecodeUTF8(m, bG+c3, ee, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cs
	if cs == ef {
		ct = cs
		goto D
	}
	if uint32(c4) < 55 {
		ct = cs
		goto D
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	lL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ct = lL
D:
	if ct != 0 {
		goto by
	}
	eg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eg {
		goto E
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eh
	if eh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
E:
	c = b
	d = 0
	e = 1
	goto a
bt:
	eb = aM + 2
	lG = m.G1
	ec = lG + 443776 + aM
	ed = int32(*(*int8)(unsafe.Add(a, uint32(ec))))
	cY = ed & 255
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ec+1))))
	if ed <= -1 {
		goto bz
	}
	cZ = eb
	co = bH
	c0 = cY
F:
	c1 = co + 3
	if c1 == 0 {
		goto bA
	}
	base.MemoryCopy(m, bG+a0, bG+(a0-(c0+co))+-3, c1)
bA:
	cp = c1 + a0
	cq = cZ
	goto bu
bz:
	if !(base.I32_extend8_s(bH) < 0) {
		cZ = eb
		co = bH & 31
		c0 = bH<<2&384 + cY
		goto F
	}
	lH = m.G1
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(lH+443776+aM+2))))
	cZ = aM + 3
	co = lI
	c0 = bH<<7&16256 + cY
	goto F
bw:
	t2 = m.G1
	t3 = m.G6
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	m.Env.PyErr_SetString(m, t4, t2+78467)
	a = m.M
	dJ = 1
	dK = 0
	lj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lj {
		c = b
		d = dK
		e = dJ
		goto a
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lk
	if lk != 0 {
		c = b
		d = dK
		e = dJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	c = b
	d = dK
	e = dJ
	goto a
bB:
	c5 = ei
	cu = -64
bC:
	ek = m.G1
	lN = int32(*(*uint16)(unsafe.Add(a, uint32(ek+443712+cu+64))))
	el = lN & 511
	em = m.Env.PyBytes_FromStringAndSize(m, bG+c5, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ek+978852+cu+1676))) = em
	if em != 0 {
		goto bD
	}
	c6 = 1
	c7 = 0
	en = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < en {
		c = b
		d = c7
		e = c6
		goto a
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eo
	if eo != 0 {
		c = b
		d = c7
		e = c6
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	c = b
	d = c7
	e = c6
	goto a
by:
	lM = m.G1
	*(*int32)(unsafe.Add(a, uint32(lM+978852+cr+328))) = ct
	ei = c3 + ee
	ej = c4 + 1
	if ej != 321 {
		c3 = ei
		cr = cr + 4
		c4 = ej
		goto bx
	}
	goto bB
bE:
	eq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eq {
		goto G
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = er
	if er != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
G:
	c8 = 328
bF:
	K = 1
	x = 0
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO+978852+c8)))
	lQ = m.Env.PyObject_Hash(m, lP)
	a = m.M
	if lQ == -1 {
		c = b
		d = x
		e = K
		goto a
	}
	es = c8 + 4
	if es != 1676 {
		c8 = es
		goto bF
	}
	lR = m.G1
	et = m.Env.PyFloat_FromDouble(m, float64(0.1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[71]))) = et
	if et == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lS = m.G1
	eu = m.Env.PyFloat_FromDouble(m, float64(0.5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[72]))) = eu
	if eu == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lT = m.G1
	ev = m.Env.PyFloat_FromDouble(m, float64(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[73]))) = ev
	if ev == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lU = m.G1
	ew = m.Env.PyFloat_FromDouble(m, float64(2.5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[74]))) = ew
	if ew == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lV = m.G1
	ex = m.Env.PyFloat_FromDouble(m, float64(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[75]))) = ex
	if ex == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lW = m.G1
	ey = m.Env.PyFloat_FromDouble(m, float64(7.5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[76]))) = ey
	if ey == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lX = m.G1
	ez = m.Env.PyFloat_FromDouble(m, float64(0.01))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[77]))) = ez
	if ez == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lY = m.G1
	eA = m.Env.PyFloat_FromDouble(m, float64(0.05))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[78]))) = eA
	if eA == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lZ = m.G1
	eB = m.Env.PyFloat_FromDouble(m, float64(0.25))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[79]))) = eB
	if eB == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	l1 = m.G1
	eC = m.Env.PyFloat_FromDouble(m, float64(0.75))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[80]))) = eC
	if eC == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	l2 = m.G1
	eD = m.Env.PyFloat_FromDouble(m, float64(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[81]))) = eD
	if eD == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	l3 = m.G1
	eE = m.Env.PyFloat_FromDouble(m, float64(0.005))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[82]))) = eE
	if eE == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	l4 = m.G1
	eF = m.Env.PyFloat_FromDouble(m, float64(0.025))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[83]))) = eF
	if eF == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	l5 = m.G1
	eG = m.Env.PyFloat_FromDouble(m, float64(0.075))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[84]))) = eG
	if eG == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	l6 = m.G1
	eH = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[85]))) = eH
	if eH == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	bI = 1
	l7 = m.G1
	eI = m.Env.PyLong_FromLong(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[86]))) = eI
	if eI == 0 {
		c = b
		d = x
		e = bI
		goto a
	}
	l8 = m.G1
	eJ = m.Env.PyLong_FromLong(m, int32(80))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[87]))) = eJ
	if eJ == 0 {
		c = b
		d = x
		e = bI
		goto a
	}
	l9 = m.G1
	eK = m.Env.PyLong_FromLong(m, int32(443))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[88]))) = eK
	if eK == 0 {
		c = b
		d = x
		e = bI
		goto a
	}
	ma = m.G1
	eL = m.Env.PyLong_FromLong(m, int32(500))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[89]))) = eL
	if eL == 0 {
		c = b
		d = x
		e = bI
		goto a
	}
	mb = m.Env.PyErr_Occurred(m)
	a = m.M
	if mb != 0 {
		goto e
	}
	mc = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = mc
	eM = 1
	bJ = m.Env.PyTuple_Pack(m, eM, b)
	a = m.M
	if bJ == 0 {
		goto bG
	}
	eN = m.G1
	eO = Fn7808(m, 0, eN+834656, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[90]))) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eP {
		c9 = eO
		goto bH
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eQ
	if eQ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bI:
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[90])))
	c9 = me
bH:
	if c9 != 0 {
		eR = c9
		goto H
	}
bG:
	mf = m.Env.PyErr_Occurred(m)
	a = m.M
	if mf == 0 {
		goto bJ
	}
	c = b
	d = eM
	e = 1
	goto a
bD:
	ep = cu + 4
	if ep != 0 {
		c5 = c5 + el
		cu = ep
		goto bC
	}
	goto bE
e:
	li = 1
	c = b
	d = li
	e = li
	goto a
H:
	eS = m.G1
	eT = 0
	eU = Fn7808(m, eR, eS+834744, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[91]))) = eU
	if eU == eT {
		goto bK
	}
	eV = m.G1
	eW = 0
	eX = Fn7808(m, eW, eV+834764, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[92]))) = eX
	if eX != 0 {
		goto bL
	}
bK:
	mi = m.Env.PyErr_Occurred(m)
	a = m.M
	if mi != 0 {
		goto e
	}
bL:
	mj = m.Env.PyErr_Occurred(m)
	a = m.M
	if mj != 0 {
		goto e
	}
	eY = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if eY == 0 {
		goto m
	}
	mk = m.G1
	bK = m.Env.PyUnicode_FromStringAndSize(m, mk+95778, int32(9))
	a = m.M
	if bK == 0 {
		goto m
	}
	bL = m.Env.PyObject_GetItem(m, eY, bK)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eZ {
		goto I
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = e0
	if e0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
I:
	if bL == 0 {
		goto m
	}
	e1 = m.Env.PyObject_IsTrue(m, bL)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < e2 {
		goto J
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = e3
	if e3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
J:
	if e1 == -1 {
		goto m
	}
	ml = m.G1
	*(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[93]))) = e1
bM:
	mo = m.Env.PyErr_Occurred(m)
	a = m.M
	if mo != 0 {
		goto e
	}
	da = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[90])))
	e5 = Fn7808(m, mp, da+835344, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[94]))) = e5
	if e5 != 0 {
		goto bN
	}
	mq = m.Env.PyErr_Occurred(m)
	a = m.M
	if mq != 0 {
		goto e
	}
bN:
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[95])))
	if ms == 0 {
		goto bO
	}
	db = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[64])))
	mu = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[96])))
	mv = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[97])))
	mw = m.Env.PyObject_SetAttr(m, mt, mu, mv)
	a = m.M
	if mw < 0 {
		goto e
	}
bO:
	dc = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dc == 0 {
		goto e
	}
	mx = m.G1
	my = m.Env.PyDict_GetItemString(m, dc, mx+56590)
	a = m.M
	if my != 0 {
		goto bP
	}
	e6 = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[64])))
	mA = m.Env.PyDict_SetItemString(m, dc, e6+56590, mz)
	a = m.M
	if mA < 0 {
		goto e
	}
bP:
	mB = Fn7809(m)
	a = m.M
	if mB < 0 {
		goto e
	}
	mC = Fn7810(m)
	a = m.M
	if mC < 0 {
		goto e
	}
	mD = Fn7811(m)
	a = m.M
	if mD < 0 {
		goto e
	}
	mE = Fn7812(m)
	a = m.M
	if mE < 0 {
		goto e
	}
	mF = Fn7813(m)
	a = m.M
	if mF < 0 {
		goto e
	}
	mG = Fn7814(m)
	a = m.M
	if mG < 0 {
		goto e
	}
	mH = Fn7815(m)
	a = m.M
	if mH < 0 {
		goto e
	}
	mI = Fn7816(m)
	a = m.M
	if mI < 0 {
		goto e
	}
	mJ = Fn7817(m)
	a = m.M
	if mJ < 0 {
		goto e
	}
	mK = Fn7818(m)
	a = m.M
	if mK < 0 {
		goto e
	}
	mL = Fn7819(m)
	a = m.M
	if mL < 0 {
		goto e
	}
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[98])))
	dd = 0
	a1 = Fn7820(m, mN, dd, dd)
	a = m.M
	if a1 == dd {
		goto e
	}
	de = 0
	e7 = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[65])))
	mP = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[98])))
	mQ = m.Env.PyDict_SetItem(m, mO, mP, a1)
	a = m.M
	if de <= mQ {
		goto bQ
	}
	ar = a1
	as = 1
	at = de
j:
	k7 = 0
	N = ar
	P = as
	Q = k7
	R = at
	S = k7
h:
	k8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < k8 {
		goto K
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = k9
	if k9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
K:
	dI = 0
	if Q == dI {
		cf = P
		cg = R
		ch = S
		ci = dI
		goto n
	}
	k = P
	l = Q
	n = R
	o = S
	p = dI
c:
	la = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < la {
		cf = k
		cg = n
		ch = o
		ci = p
		goto n
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = lb
	if lb != 0 {
		cf = k
		cg = n
		ch = o
		ci = p
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	cf = k
	cg = n
	ch = o
	ci = p
n:
	if ch == 0 {
		cj = cf
		ck = cg
		cl = ci
		goto o
	}
	G = cf
	H = cg
	I = ch
	J = ci
g:
	lc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < lc {
		cj = G
		ck = H
		cl = J
		goto o
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ld
	if ld != 0 {
		cj = G
		ck = H
		cl = J
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	cj = G
	ck = H
	cl = J
o:
	if ck == 0 {
		aX = b
		aY = cj
		aZ = cl
		goto p
	}
	A = b
	B = cj
	C = ck
	D = cl
f:
	le = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < le {
		aX = A
		aY = B
		aZ = D
		goto p
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lf
	if lf != 0 {
		aX = A
		aY = B
		aZ = D
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	aX = A
	aY = B
	aZ = D
p:
	cP = 1
	if aZ == 0 {
		c = aX
		d = cP
		e = aY
		goto a
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < lg {
		c = aX
		d = cP
		e = aY
		goto a
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = lh
	if lh != 0 {
		c = aX
		d = cP
		e = aY
		goto a
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	c = aX
	d = cP
	e = aY
	goto a
bJ:
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[90])))
	eR = mh
	goto H
m:
	e4 = 1
	mm = m.G1
	*(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[93]))) = e4
	mn = m.Env.PyErr_Occurred(m)
	a = m.M
	if mn == 0 {
		goto bM
	}
	c = b
	d = e4
	e = 1
	goto a
bQ:
	e8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e8 {
		goto L
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e9
	if e9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
L:
	fa = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mR
	bM = 1
	mS = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[100])))
	aN = Fn7820(m, mS, b+48, bM)
	a = m.M
	if aN == 0 {
		c = b
		d = bM
		e = 2
		goto a
	}
	fb = 2
	mT = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[99])))
	a2 = Fn7821(m, aN, fc)
	a = m.M
	if a2 == 0 {
		ar = aN
		as = fb
		at = de
		goto j
	}
	fd = 0
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[65])))
	mW = m.Env.PyDict_SetItem(m, mV, fc, a2)
	a = m.M
	if mW < fd {
		g = aN
		h = fb
		i = a2
		j = fd
		goto b
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fe {
		goto M
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ff
	if ff != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
M:
	fg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fg {
		goto N
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fh
	if fh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
N:
	df = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mX
	mY = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[103])))
	ag = Fn7820(m, mZ, b+48, 2)
	a = m.M
	if ag != 0 {
		goto bR
	}
	c = b
	d = bM
	e = 3
	goto a
d:
	ar = q
	as = r
	at = 0
	goto j
O:
	ar = k5
	as = 26
	at = k6
	goto j
i:
	k4 = 0
	k = ao
	l = ap
	n = k4
	o = aq
	p = k4
	goto c
b:
	N = g
	P = h
	Q = i
	R = j
	S = 0
	goto h
bR:
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[102])))
	cv = 3
	fk = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[101])))
	a3 = Fn7821(m, ag, fk)
	a = m.M
	if a3 == 0 {
		q = ag
		r = cv
		goto d
	}
	fl = 0
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[65])))
	m2 = m.Env.PyDict_SetItem(m, m1, fk, a3)
	a = m.M
	if m2 < fl {
		g = ag
		h = cv
		i = a3
		j = fl
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fm {
		goto P
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fn
	if fn != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
P:
	a4 = Fn7821(m, ag, fj)
	a = m.M
	if a4 == 0 {
		q = ag
		r = cv
		goto d
	}
	fo = 0
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[65])))
	m5 = m.Env.PyDict_SetItem(m, m4, fj, a4)
	a = m.M
	if m5 < fo {
		g = ag
		h = cv
		i = a4
		j = fo
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fp {
		goto Q
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fq
	if fq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Q:
	fr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fr {
		goto R
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fs
	if fs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
R:
	dg = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m7
	m8 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[106])))
	ah = Fn7820(m, m8, b+48, 2)
	a = m.M
	if ah == 0 {
		c = b
		d = bM
		e = 4
		goto a
	}
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[105])))
	cw = 4
	fv = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[104])))
	a5 = Fn7821(m, ah, fv)
	a = m.M
	if a5 == 0 {
		q = ah
		r = cw
		goto d
	}
	fw = 0
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[65])))
	nb = m.Env.PyDict_SetItem(m, na, fv, a5)
	a = m.M
	if nb < fw {
		g = ah
		h = cw
		i = a5
		j = fw
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fx {
		goto S
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fy
	if fy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
S:
	a6 = Fn7821(m, ah, fu)
	a = m.M
	if a6 == 0 {
		q = ah
		r = cw
		goto d
	}
	fz = 0
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[65])))
	ne = m.Env.PyDict_SetItem(m, nd, fu, a6)
	a = m.M
	if ne < fz {
		g = ah
		h = cw
		i = a6
		j = fz
		goto b
	}
	fA = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fA {
		goto T
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fB
	if fB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
T:
	fC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fC {
		goto U
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fD
	if fD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
U:
	cx = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nh
	ni = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[110])))
	T = Fn7820(m, ni, b+48, 3)
	a = m.M
	if T == 0 {
		c = b
		d = bM
		e = 5
		goto a
	}
	dh = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[109])))
	fF = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[108])))
	a7 = 5
	fG = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[107])))
	a8 = Fn7821(m, T, fG)
	a = m.M
	if a8 == 0 {
		q = T
		r = a7
		goto d
	}
	fH = 0
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[65])))
	nl = m.Env.PyDict_SetItem(m, nk, fG, a8)
	a = m.M
	if nl < fH {
		g = T
		h = a7
		i = a8
		j = fH
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fI {
		goto V
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fJ
	if fJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
V:
	a9 = Fn7821(m, T, fF)
	a = m.M
	if a9 == 0 {
		q = T
		r = a7
		goto d
	}
	fK = 0
	nm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[65])))
	no = m.Env.PyDict_SetItem(m, nn, fF, a9)
	a = m.M
	if no < fK {
		g = T
		h = a7
		i = a9
		j = fK
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fL {
		goto W
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fM
	if fM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
W:
	ba = Fn7821(m, T, fE)
	a = m.M
	if ba == 0 {
		q = T
		r = a7
		goto d
	}
	fN = 0
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[65])))
	nr = m.Env.PyDict_SetItem(m, nq, fE, ba)
	a = m.M
	if nr < fN {
		g = T
		h = a7
		i = ba
		j = fN
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fO {
		goto X
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fP
	if fP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
X:
	fQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fQ {
		goto Y
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fR
	if fR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Y:
	fS = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ns
	di = 1
	nt = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[112])))
	aO = Fn7820(m, nt, b+48, di)
	a = m.M
	if aO == 0 {
		c = b
		d = di
		e = 7
		goto a
	}
	fT = 7
	nu = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[111])))
	bb = Fn7821(m, aO, fU)
	a = m.M
	if bb == 0 {
		q = aO
		r = fT
		goto d
	}
	fV = 0
	nv = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[65])))
	nx = m.Env.PyDict_SetItem(m, nw, fU, bb)
	a = m.M
	if nx < fV {
		g = aO
		h = fT
		i = bb
		j = fV
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fW {
		goto Z
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fX
	if fX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
Z:
	fY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fY {
		goto aa
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fZ
	if fZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aa:
	au = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ny
	nz = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nz
	nA = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nA
	nB = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nB
	nC = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nC
	nD = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nD
	nE = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nE
	nF = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nF
	f0 = 8
	nG = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[121])))
	bc = Fn7820(m, nG, b+48, f0)
	a = m.M
	if bc == 0 {
		c = b
		d = di
		e = f0
		goto a
	}
	aH = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nH
	nI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nJ
	nK = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nK
	nL = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nL
	nM = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nM
	nN = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nN
	nO = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nO
	dj = 0
bS:
	f1 = *(*int32)(unsafe.Add(a, uint32(b+48+dj)))
	bd = Fn7821(m, bc, f1)
	a = m.M
	if bd == 0 {
		goto ab
	}
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[65])))
	nR = m.Env.PyDict_SetItem(m, nQ, f1, bd)
	a = m.M
	if nR < 0 {
		goto ab
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f2 {
		goto ac
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f3
	if f3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ac:
	f4 = dj + 4
	if f4 != 32 {
		dj = f4
		goto bS
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f5 {
		goto ad
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f6
	if f6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ad:
	f7 = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nS
	cy = 1
	nT = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[123])))
	aP = Fn7820(m, nT, b+48, cy)
	a = m.M
	if aP != 0 {
		goto bT
	}
	c = b
	d = cy
	e = 18
	goto a
ae:
	hx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hx {
		goto af
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hy
	if hy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
af:
	if hw != 0 {
		goto bU
	}
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[115])))
	am = Fn7822(m, o4)
	a = m.M
	if am == 0 {
		c = b
		d = Z
		e = ht
		goto a
	}
	o5 = m.G26
	if am == o5 {
		goto ag
	}
	o6 = m.G14
	if am == o6 {
		goto ag
	}
	o7 = m.G5
	if am != o7 {
		goto bV
	}
ag:
	o8 = m.G26
	hB = base.B2i32(am == o8)
bW:
	hC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hC {
		goto ah
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hD
	if hD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ah:
	if hB == 0 {
		goto bX
	}
bU:
	cC = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o9
	pa = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pa
	pb = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pb
	pc = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[127])))
	V = Fn7820(m, pc, b+48, 3)
	a = m.M
	if V != 0 {
		goto bY
	}
	c = b
	d = Z
	e = 27
	goto a
ab:
	g = bc
	h = 8
	i = bd
	j = 0
	goto b
bT:
	f8 = 18
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[122])))
	be = Fn7821(m, aP, nV)
	a = m.M
	if be == 0 {
		q = aP
		r = f8
		goto d
	}
	f9 = 0
	ga = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[65])))
	nX = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[128])))
	nY = m.Env.PyDict_SetItem(m, nW, nX, be)
	a = m.M
	if nY < f9 {
		g = aP
		h = f8
		i = be
		j = f9
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gb {
		goto ai
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gc
	if gc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ai:
	gd = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gd {
		goto aj
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ge
	if ge != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aj:
	cz = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nZ
	n0 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n0
	n1 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n1
	n2 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[123])))
	U = Fn7820(m, n2, b+48, 3)
	a = m.M
	if U == 0 {
		c = b
		d = cy
		e = 19
		goto a
	}
	dk = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[131])))
	gg = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[130])))
	bf = 19
	gh = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[129])))
	bg = Fn7821(m, U, gh)
	a = m.M
	if bg == 0 {
		q = U
		r = bf
		goto d
	}
	gi = 0
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[65])))
	n5 = m.Env.PyDict_SetItem(m, n4, gh, bg)
	a = m.M
	if n5 < gi {
		g = U
		h = bf
		i = bg
		j = gi
		goto b
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gj {
		goto ak
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gk
	if gk != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ak:
	bh = Fn7821(m, U, gg)
	a = m.M
	if bh == 0 {
		q = U
		r = bf
		goto d
	}
	gl = 0
	n6 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[65])))
	n8 = m.Env.PyDict_SetItem(m, n7, gg, bh)
	a = m.M
	if n8 < gl {
		g = U
		h = bf
		i = bh
		j = gl
		goto b
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gm {
		goto al
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gn
	if gn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
al:
	bi = Fn7821(m, U, gf)
	a = m.M
	if bi == 0 {
		q = U
		r = bf
		goto d
	}
	gp = 0
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[65])))
	ob = m.Env.PyDict_SetItem(m, oa, gf, bi)
	a = m.M
	if ob < gp {
		g = U
		h = bf
		i = bi
		j = gp
		goto b
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gq {
		goto am
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gr
	if gr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
am:
	gs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gs {
		goto an
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gt
	if gt != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
an:
	dl = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = od
	oe = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[134])))
	ai = Fn7820(m, oe, b+48, 2)
	a = m.M
	if ai == 0 {
		c = b
		d = cy
		e = 20
		goto a
	}
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[133])))
	cA = 20
	gw = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[132])))
	bj = Fn7821(m, ai, gw)
	a = m.M
	if bj == 0 {
		q = ai
		r = cA
		goto d
	}
	gx = 0
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[65])))
	oh = m.Env.PyDict_SetItem(m, og, gw, bj)
	a = m.M
	if oh < gx {
		g = ai
		h = cA
		i = bj
		j = gx
		goto b
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gy {
		goto ao
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gz
	if gz != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ao:
	bk = Fn7821(m, ai, gv)
	a = m.M
	if bk == 0 {
		q = ai
		r = cA
		goto d
	}
	gA = 0
	oi = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[65])))
	ok = m.Env.PyDict_SetItem(m, oj, gv, bk)
	a = m.M
	if ok < gA {
		g = ai
		h = cA
		i = bk
		j = gA
		goto b
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gB {
		goto ap
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gC
	if gC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ap:
	gD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gD {
		goto aq
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gE
	if gE != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aq:
	gF = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ol
	dm = 1
	om = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[136])))
	aQ = Fn7820(m, om, b+48, dm)
	a = m.M
	if aQ == 0 {
		c = b
		d = dm
		e = 21
		goto a
	}
	gG = 21
	on = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[135])))
	bl = Fn7821(m, aQ, gH)
	a = m.M
	if bl == 0 {
		q = aQ
		r = gG
		goto d
	}
	gI = 0
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[65])))
	oq = m.Env.PyDict_SetItem(m, op, gH, bl)
	a = m.M
	if oq < gI {
		g = aQ
		h = gG
		i = bl
		j = gI
		goto b
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gJ {
		goto ar
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gK
	if gK != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ar:
	gL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gL {
		goto as
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gM
	if gM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
as:
	gN = m.G1
	uf = *(*int64)(unsafe.Add(a, uint32(gN)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = uf
	or = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[138])))
	aj = Fn7820(m, or, b+48, 2)
	a = m.M
	if aj == 0 {
		c = b
		d = dm
		e = 22
		goto a
	}
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[139])))
	cB = 22
	gQ = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[137])))
	bm = Fn7821(m, aj, gQ)
	a = m.M
	if bm == 0 {
		q = aj
		r = cB
		goto d
	}
	gR = 0
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[65])))
	ou = m.Env.PyDict_SetItem(m, ot, gQ, bm)
	a = m.M
	if ou < gR {
		g = aj
		h = cB
		i = bm
		j = gR
		goto b
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gS {
		goto at
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gT
	if gT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
at:
	bn = Fn7821(m, aj, gP)
	a = m.M
	if bn == 0 {
		q = aj
		r = cB
		goto d
	}
	gU = 0
	ov = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[65])))
	ox = m.Env.PyDict_SetItem(m, ow, gP, bn)
	a = m.M
	if ox < gU {
		g = aj
		h = cB
		i = bn
		j = gU
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gV {
		goto au
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gW
	if gW != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
au:
	gX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gX {
		goto av
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gY
	if gY != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
av:
	gZ = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oy
	Z = 1
	oz = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[141])))
	aR = Fn7820(m, oz, b+48, Z)
	a = m.M
	if aR == 0 {
		c = b
		d = Z
		e = 23
		goto a
	}
	g0 = 23
	oA = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[140])))
	bo = Fn7821(m, aR, g1)
	a = m.M
	if bo == 0 {
		q = aR
		r = g0
		goto d
	}
	g2 = 0
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[65])))
	oD = m.Env.PyDict_SetItem(m, oC, g1, bo)
	a = m.M
	if oD < g2 {
		g = aR
		h = g0
		i = bo
		j = g2
		goto b
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < g3 {
		goto aw
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = g4
	if g4 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aw:
	g5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < g5 {
		goto ax
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = g6
	if g6 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ax:
	bN = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oE
	oF = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oF
	oG = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oG
	ug = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ug
	oH = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[146])))
	z = Fn7820(m, oH, b+48, 5)
	a = m.M
	if z == 0 {
		c = b
		d = Z
		e = 24
		goto a
	}
	bO = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[147])))
	g8 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[145])))
	g9 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[144])))
	ha = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[143])))
	ak = 24
	hb = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[142])))
	bp = Fn7821(m, z, hb)
	a = m.M
	if bp == 0 {
		q = z
		r = ak
		goto d
	}
	hc = 0
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[65])))
	oK = m.Env.PyDict_SetItem(m, oJ, hb, bp)
	a = m.M
	if oK < hc {
		g = z
		h = ak
		i = bp
		j = hc
		goto b
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hd {
		goto ay
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = he
	if he != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ay:
	bq = Fn7821(m, z, ha)
	a = m.M
	if bq == 0 {
		q = z
		r = ak
		goto d
	}
	hf = 0
	oL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[65])))
	oN = m.Env.PyDict_SetItem(m, oM, ha, bq)
	a = m.M
	if oN < hf {
		g = z
		h = ak
		i = bq
		j = hf
		goto b
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hg {
		goto az
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hh
	if hh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
az:
	br = Fn7821(m, z, g9)
	a = m.M
	if br == 0 {
		q = z
		r = ak
		goto d
	}
	hi = 0
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[65])))
	oQ = m.Env.PyDict_SetItem(m, oP, g9, br)
	a = m.M
	if oQ < hi {
		g = z
		h = ak
		i = br
		j = hi
		goto b
	}
	hj = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hj {
		goto aA
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hk
	if hk != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aA:
	bs = Fn7821(m, z, g8)
	a = m.M
	if bs == 0 {
		q = z
		r = ak
		goto d
	}
	hl = 0
	oR = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[65])))
	oT = m.Env.PyDict_SetItem(m, oS, g8, bs)
	a = m.M
	if oT < hl {
		g = z
		h = ak
		i = bs
		j = hl
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hm {
		goto aB
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hn
	if hn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aB:
	bt = Fn7821(m, z, g7)
	a = m.M
	if bt == 0 {
		q = z
		r = ak
		goto d
	}
	ho = 0
	oU = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[65])))
	oW = m.Env.PyDict_SetItem(m, oV, g7, bt)
	a = m.M
	if oW < ho {
		g = z
		h = ak
		i = bt
		j = ho
		goto b
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hp {
		goto aC
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hq
	if hq != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aC:
	hr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hr {
		goto aD
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hs
	if hs != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aD:
	ht = 26
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[104])))
	al = Fn7822(m, oY)
	a = m.M
	if al == 0 {
		c = b
		d = Z
		e = ht
		goto a
	}
	oZ = m.G26
	if al == oZ {
		goto aE
	}
	o0 = m.G14
	if al == o0 {
		goto aE
	}
	o1 = m.G5
	if al != o1 {
		goto bZ
	}
aE:
	o2 = m.G26
	hw = base.B2i32(al == o2)
	goto ae
bZ:
	hu = 0
	hv = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	if hu <= hv {
		hw = hv
		goto ae
	}
	k5 = al
	k6 = hu
	goto O
l:
	dp = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[65])))
	pA = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[148])))
	pB = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[149])))
	pC = m.Env.PyDict_SetItem(m, pz, pA, pB)
	a = m.M
	if 0 <= pC {
		goto b0
	}
	c = b
	d = Z
	e = 39
	goto a
aF:
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
	goto l
bX:
	cD = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pm
	pn = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pn
	po = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = po
	pp = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[150])))
	W = Fn7820(m, pp, b+48, 3)
	a = m.M
	if W != 0 {
		goto b1
	}
	c = b
	d = Z
	e = 33
	goto a
bV:
	hz = 0
	hA = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	if hA < hz {
		k5 = am
		k6 = hz
		goto O
	}
	hB = hA
	goto bW
bY:
	dn = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[126])))
	hF = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[125])))
	bu = 27
	hG = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[124])))
	bv = Fn7821(m, V, hG)
	a = m.M
	if bv == 0 {
		q = V
		r = bu
		goto d
	}
	hH = 0
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[65])))
	pf = m.Env.PyDict_SetItem(m, pe, hG, bv)
	a = m.M
	if pf < hH {
		g = V
		h = bu
		i = bv
		j = hH
		goto b
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hI {
		goto aG
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hJ
	if hJ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aG:
	bw = Fn7821(m, V, hF)
	a = m.M
	if bw == 0 {
		q = V
		r = bu
		goto d
	}
	hK = 0
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[65])))
	pi = m.Env.PyDict_SetItem(m, ph, hF, bw)
	a = m.M
	if pi < hK {
		g = V
		h = bu
		i = bw
		j = hK
		goto b
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hL {
		goto aH
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hM
	if hM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aH:
	bx = Fn7821(m, V, hE)
	a = m.M
	if bx == 0 {
		q = V
		r = bu
		goto d
	}
	hN = 0
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[65])))
	pl = m.Env.PyDict_SetItem(m, pk, hE, bx)
	a = m.M
	if pl < hN {
		g = V
		h = bu
		i = bx
		j = hN
		goto b
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hO {
		goto aI
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hP
	if hP != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aI:
	hQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hQ {
		goto l
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hR
	if hR == 0 {
		h6 = V
		goto aF
	}
	goto l
b1:
	do = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[126])))
	hT = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[125])))
	by = 33
	hU = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[124])))
	bz = Fn7821(m, W, hU)
	a = m.M
	if bz == 0 {
		q = W
		r = by
		goto d
	}
	hV = 0
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[65])))
	ps = m.Env.PyDict_SetItem(m, pr, hU, bz)
	a = m.M
	if ps < hV {
		g = W
		h = by
		i = bz
		j = hV
		goto b
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hW {
		goto aJ
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hX
	if hX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aJ:
	bA = Fn7821(m, W, hT)
	a = m.M
	if bA == 0 {
		q = W
		r = by
		goto d
	}
	hY = 0
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[65])))
	pv = m.Env.PyDict_SetItem(m, pu, hT, bA)
	a = m.M
	if pv < hY {
		g = W
		h = by
		i = bA
		j = hY
		goto b
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hZ {
		goto aK
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = h0
	if h0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aK:
	bB = Fn7821(m, W, hS)
	a = m.M
	if bB == 0 {
		q = W
		r = by
		goto d
	}
	h1 = 0
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[65])))
	py = m.Env.PyDict_SetItem(m, px, hS, bB)
	a = m.M
	if py < h1 {
		g = W
		h = by
		i = bB
		j = h1
		goto b
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < h2 {
		goto aL
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = h3
	if h3 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aL:
	h4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < h4 {
		goto l
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = h5
	if h5 != 0 {
		goto l
	}
	h6 = W
	goto aF
b0:
	dq = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[65])))
	pE = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[151])))
	pF = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[152])))
	pG = m.Env.PyDict_SetItem(m, pD, pE, pF)
	a = m.M
	if !(0 <= pG) {
		c = b
		d = Z
		e = 55
		goto a
	}
	h7 = 0
	v = m.Env.PySet_New(m, h7)
	a = m.M
	if v == 0 {
		c = b
		d = Z
		e = 59
		goto a
	}
	bP = 59
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[153])))
	pJ = m.Env.PySet_Add(m, v, pI)
	a = m.M
	if pJ < 0 {
		ar = v
		as = bP
		at = h7
		goto j
	}
	h8 = 0
	pK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[154])))
	pM = m.Env.PySet_Add(m, v, pL)
	a = m.M
	if pM < h8 {
		ar = v
		as = bP
		at = h8
		goto j
	}
	h9 = 0
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[155])))
	pP = m.Env.PySet_Add(m, v, pO)
	a = m.M
	if pP < h9 {
		ar = v
		as = bP
		at = h9
		goto j
	}
	ia = 0
	pQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[156])))
	pS = m.Env.PySet_Add(m, v, pR)
	a = m.M
	if pS < ia {
		ar = v
		as = bP
		at = ia
		goto j
	}
	dr = 0
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[157])))
	pV = m.Env.PySet_Add(m, v, pU)
	a = m.M
	if pV < dr {
		ar = v
		as = bP
		at = dr
		goto j
	}
	pW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	pX = m.G45
	if pW != pX {
		goto b2
	}
	ib = *(*int32)(unsafe.Add(a, uint32(v)))
	if ib <= 1073741823 {
		goto b3
	}
	aI = v
q:
	dt = 0
	ig = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[65])))
	p0 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[158])))
	p1 = m.Env.PyDict_SetItem(m, pZ, p0, aI)
	a = m.M
	if dt <= p1 {
		goto b4
	}
	ao = 57
	ap = aI
	aq = dt
	goto i
aM:
	if 1073741823 < ds {
		aI = cE
		goto q
	}
	ie = ds + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ie
	if ie != 0 {
		aI = cE
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	aI = cE
	goto q
b2:
	id = m.Env.PyFrozenSet_New(m, v)
	a = m.M
	if id != 0 {
		goto b5
	}
	ar = v
	as = 57
	at = dr
	goto j
b3:
	ic = ib + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ic
	ds = ic
	cE = v
	goto aM
b5:
	pY = *(*int32)(unsafe.Add(a, uint32(v)))
	ds = pY
	cE = id
	goto aM
b4:
	ih = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ih {
		goto aN
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ii
	if ii != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aN:
	p2 = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[135])))
	aS = Fn7822(m, p3)
	a = m.M
	if aS == 0 {
		c = b
		d = Z
		e = 68
		goto a
	}
	p4 = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[140])))
	bC = Fn7822(m, p5)
	a = m.M
	if bC == 0 {
		ao = 68
		ap = aS
		aq = dt
		goto i
	}
	bD = Fn7823(m, aS, bC)
	a = m.M
	if bD == 0 {
		g = bC
		h = 68
		i = aS
		j = 0
		goto b
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ij {
		goto aO
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ik
	if ik != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aO:
	il = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < il {
		goto aP
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = im
	if im != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bD
	E = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if E == 0 {
		in = 0
		G = 68
		H = in
		I = bD
		J = in
		goto g
	}
	io = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < io {
		goto aQ
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ip
	if ip != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aQ:
	iq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iq {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = iq + 1
b6:
	cF = 68
	u = Fn7824(m, E)
	a = m.M
	if u == 0 {
		ir = 0
		N = E
		P = cF
		Q = ir
		R = ir
		S = E
		goto h
	}
	is = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < is {
		goto aR
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = it
	if it != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aR:
	w = Fn7825(m, u)
	a = m.M
	if w == 0 {
		g = E
		h = cF
		i = u
		j = 0
		goto b
	}
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[159])))
	p6 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[160])))
	s = Fn7826(m, w, u, iv, iv, p6, 0)
	a = m.M
	if s == 0 {
		N = E
		P = cF
		Q = u
		R = 0
		S = w
		goto h
	}
	if u == E {
		goto b7
	}
	p7 = m.G1
	p8 = m.Env.PyDict_SetItemString(m, s, p7+89309, E)
	a = m.M
	if p8 < 0 {
		N = E
		P = cF
		Q = u
		R = s
		S = w
		goto h
	}
b7:
	iw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iw {
		goto aS
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ix
	if ix != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aS:
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		k = 69
		l = u
		n = s
		o = w
		p = 0
		goto c
	}
	cG = 69
	iy = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[161])))
	qa = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[140])))
	qb = m.Env.PyDict_SetItem(m, X, p9, qa)
	a = m.M
	if qb < 0 {
		N = X
		P = cG
		Q = u
		R = s
		S = w
		goto h
	}
	iz = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[162])))
	qd = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[163])))
	qe = m.Env.PyDict_SetItem(m, X, qc, qd)
	a = m.M
	if qe < 0 {
		N = X
		P = cG
		Q = u
		R = s
		S = w
		goto h
	}
	iA = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[164])))
	qg = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[165])))
	qh = m.Env.PyDict_SetItem(m, X, qf, qg)
	a = m.M
	if qh < 0 {
		N = X
		P = cG
		Q = u
		R = s
		S = w
		goto h
	}
	bQ = m.G1
	du = 0
	qi = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[166])))
	qj = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[160])))
	qk = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[65])))
	ql = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[167])))
	av = Fn7827(m, bQ+834464, du, qi, du, qj, qk, ql)
	a = m.M
	if av == du {
		N = X
		P = cG
		Q = u
		R = s
		S = w
		goto h
	}
	qm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+76)) = X
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bR + 1
	if bR == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bR
	if bR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
r:
	qn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	qo = m.G9
	qp = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[168])))
	if qn != qo {
		goto b8
	}
	qq = m.Env.PyDict_SetItem(m, s, iB, av)
	a = m.M
	iC = qq
b9:
	if 0 <= iC {
		goto ca
	}
	k = 69
	l = u
	n = s
	o = w
	p = av
	goto c
b8:
	qr = m.Env.PyObject_SetItem(m, s, iB, av)
	a = m.M
	iC = qr
	goto b9
ca:
	iD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iD {
		goto aT
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iE
	if iE != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aT:
	cH = 78
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		k = cH
		l = u
		n = s
		o = w
		p = 0
		goto c
	}
	iF = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[161])))
	qt = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[140])))
	qu = m.Env.PyDict_SetItem(m, aa, qs, qt)
	a = m.M
	if qu < 0 {
		k = cH
		l = u
		n = s
		o = w
		p = aa
		goto c
	}
	iG = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[164])))
	qw = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[169])))
	qx = m.Env.PyDict_SetItem(m, aa, qv, qw)
	a = m.M
	if qx < 0 {
		k = cH
		l = u
		n = s
		o = w
		p = aa
		goto c
	}
	bS = m.G1
	dv = 0
	qy = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[170])))
	qz = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[160])))
	qA = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[65])))
	qB = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[171])))
	aw = Fn7827(m, bS+834480, dv, qy, dv, qz, qA, qB)
	a = m.M
	if aw == dv {
		k = cH
		l = u
		n = s
		o = w
		p = aa
		goto c
	}
	qC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+76)) = aa
	bT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bT {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bT + 1
	if bT == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bT
	if bT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	qD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	qE = m.G9
	qF = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[172])))
	if qD != qE {
		goto cb
	}
	qG = m.Env.PyDict_SetItem(m, s, iH, aw)
	a = m.M
	iI = qG
cc:
	if 0 <= iI {
		goto cd
	}
	N = aw
	P = 78
	Q = u
	R = s
	S = w
	goto h
cb:
	qH = m.Env.PyObject_SetItem(m, s, iH, aw)
	a = m.M
	iI = qH
	goto cc
cd:
	iJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iJ {
		goto aU
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iK
	if iK != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aU:
	qI = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[159])))
	aT = Fn7828(m, w, qJ, u, s)
	a = m.M
	if aT == 0 {
		k = 68
		l = u
		n = s
		o = w
		p = 0
		goto c
	}
	qK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	iL = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[65])))
	qM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[159])))
	qN = m.Env.PyDict_SetItem(m, qL, qM, aT)
	a = m.M
	if !(0 <= qN) {
		N = aT
		P = 68
		Q = u
		R = s
		S = w
		goto h
	}
	iM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iM {
		goto aV
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iN
	if iN != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aV:
	iO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iO {
		goto aW
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iP
	if iP != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aW:
	iQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iQ {
		goto aX
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iR
	if iR != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aX:
	iS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iS {
		goto aY
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iT
	if iT != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aY:
	iU = 82
	aU = 1
	qO = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[159])))
	bU = Fn7822(m, qP)
	a = m.M
	if bU == 0 {
		c = b
		d = aU
		e = iU
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bE = Fn7829(m, bU, b+52, -2147483648)
	a = m.M
	iV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iV {
		goto aZ
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iW
	if iW != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aZ:
	if bE == 0 {
		c = b
		d = aU
		e = iU
		goto a
	}
	iX = 0
	iY = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[65])))
	qR = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[173])))
	qS = m.Env.PyDict_SetItem(m, qQ, qR, bE)
	a = m.M
	if !(iX <= qS) {
		ao = 82
		ap = bE
		aq = iX
		goto i
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iZ {
		goto a0
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = i0
	if i0 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
a0:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		c = b
		d = aU
		e = 85
		goto a
	}
	i1 = 0
	dw = 85
	i2 = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[174])))
	qU = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[105])))
	qV = m.Env.PyDict_SetItem(m, ab, qT, qU)
	a = m.M
	if qV < i1 {
		ao = dw
		ap = ab
		aq = i1
		goto i
	}
	i3 = 0
	i4 = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[164])))
	qX = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[175])))
	qY = m.Env.PyDict_SetItem(m, ab, qW, qX)
	a = m.M
	if qY < i3 {
		ao = dw
		ap = ab
		aq = i3
		goto i
	}
	cI = 0
	bV = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[176])))
	q0 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[160])))
	q1 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[65])))
	q2 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[177])))
	aJ = Fn7827(m, bV+834496, cI, qZ, cI, q0, q1, q2)
	a = m.M
	if aJ == cI {
		ao = dw
		ap = ab
		aq = cI
		goto i
	}
	q3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = ab
	bW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bW {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bW + 1
	if bW == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bW
	if bW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
t:
	i5 = 0
	i6 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[65])))
	q5 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[176])))
	q6 = m.Env.PyDict_SetItem(m, q4, q5, aJ)
	a = m.M
	if !(i5 <= q6) {
		A = b
		B = 85
		C = aJ
		D = i5
		goto f
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < i7 {
		goto a1
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i8
	if i8 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a1:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		c = b
		d = aU
		e = 100
		goto a
	}
	i9 = 0
	cJ = 100
	ja = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[178])))
	q8 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[145])))
	q9 = m.Env.PyDict_SetItem(m, Y, q7, q8)
	a = m.M
	if q9 < i9 {
		A = b
		B = cJ
		C = Y
		D = i9
		goto f
	}
	jb = 0
	jc = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[179])))
	rb = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[180])))
	rc = m.Env.PyDict_SetItem(m, Y, ra, rb)
	a = m.M
	if rc < jb {
		A = b
		B = cJ
		C = Y
		D = jb
		goto f
	}
	jd = 0
	je = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[164])))
	re = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[181])))
	rf = m.Env.PyDict_SetItem(m, Y, rd, re)
	a = m.M
	if rf < jd {
		A = b
		B = cJ
		C = Y
		D = jd
		goto f
	}
	cK = 0
	bX = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[182])))
	rh = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[160])))
	ri = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[65])))
	rj = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[183])))
	aK = Fn7827(m, bX+834512, cK, rg, cK, rh, ri, rj)
	a = m.M
	if aK == cK {
		A = b
		B = cJ
		C = Y
		D = cK
		goto f
	}
	rk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+76)) = Y
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bY {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bY + 1
	if bY == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bY
	if bY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	jf = 0
	jg = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[65])))
	rm = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[182])))
	rn = m.Env.PyDict_SetItem(m, rl, rm, aK)
	a = m.M
	if !(jf <= rn) {
		ao = 100
		ap = aK
		aq = jf
		goto i
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jh {
		goto a2
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ji
	if ji != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a2:
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		c = b
		d = aU
		e = 129
		goto a
	}
	jj = 0
	dx = 129
	jk = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[178])))
	rp = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[145])))
	rq = m.Env.PyDict_SetItem(m, ac, ro, rp)
	a = m.M
	if rq < jj {
		ao = dx
		ap = ac
		aq = jj
		goto i
	}
	jl = 0
	jm = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[164])))
	rs = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[184])))
	rt = m.Env.PyDict_SetItem(m, ac, rr, rs)
	a = m.M
	if rt < jl {
		ao = dx
		ap = ac
		aq = jl
		goto i
	}
	cL = 0
	bZ = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[185])))
	rv = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[160])))
	rw = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[65])))
	rx = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[186])))
	aL = Fn7827(m, bZ+834528, cL, ru, cL, rv, rw, rx)
	a = m.M
	if aL == cL {
		ao = dx
		ap = ac
		aq = cL
		goto i
	}
	ry = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+76)) = ac
	b0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = b0 + 1
	if b0 == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = b0
	if b0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
v:
	jn = 0
	jo = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[65])))
	rA = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[185])))
	rB = m.Env.PyDict_SetItem(m, rz, rA, aL)
	a = m.M
	if !(jn <= rB) {
		A = b
		B = 129
		C = aL
		D = jn
		goto f
	}
	jp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jp {
		goto a3
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jq
	if jq != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a3:
	jr = 0
	cM = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[68])))
	js = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[187])))
	rD = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[160])))
	rE = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[188])))
	t = Fn7826(m, jr, rC, js, js, rD, rE)
	a = m.M
	if t == 0 {
		c = b
		d = aU
		e = 156
		goto a
	}
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		A = b
		B = 159
		C = t
		D = jr
		goto f
	}
	jt = 0
	dy = 159
	ju = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[189])))
	rG = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[142])))
	rH = m.Env.PyDict_SetItem(m, ad, rF, rG)
	a = m.M
	if !(jt <= rH) {
		k = dy
		l = ad
		n = t
		o = jt
		p = 0
		goto c
	}
	jv = 0
	jw = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[164])))
	rJ = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[181])))
	rK = m.Env.PyDict_SetItem(m, ad, rI, rJ)
	a = m.M
	if !(jv <= rK) {
		k = dy
		l = ad
		n = t
		o = jv
		p = 0
		goto c
	}
	dz = 0
	b1 = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[190])))
	rM = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[160])))
	rN = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[65])))
	rO = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[191])))
	ax = Fn7827(m, b1+834544, dz, rL, dz, rM, rN, rO)
	a = m.M
	if ax == 0 {
		k = dy
		l = ad
		n = t
		o = 0
		p = dz
		goto c
	}
	rP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+76)) = ad
	b2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b2 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b2 + 1
	if b2 == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b2
	if b2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	rQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	rR = m.G9
	rS = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[192])))
	if rQ != rR {
		goto ce
	}
	rT = m.Env.PyDict_SetItem(m, t, jx, ax)
	a = m.M
	jy = rT
cf:
	jz = 0
	if jz <= jy {
		goto cg
	}
	G = 159
	H = t
	I = ax
	J = jz
	goto g
ce:
	rU = m.Env.PyObject_SetItem(m, t, jx, ax)
	a = m.M
	jy = rU
	goto cf
cg:
	jA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jA {
		goto a4
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jB
	if jB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a4:
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		A = b
		B = 162
		C = t
		D = 0
		goto f
	}
	jC = 0
	b3 = 162
	jD = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[178])))
	rW = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[145])))
	rX = m.Env.PyDict_SetItem(m, L, rV, rW)
	a = m.M
	if rX < jC {
		G = b3
		H = t
		I = L
		J = jC
		goto g
	}
	jE = 0
	jF = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[193])))
	rZ = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[144])))
	r0 = m.Env.PyDict_SetItem(m, L, rY, rZ)
	a = m.M
	if r0 < jE {
		G = b3
		H = t
		I = L
		J = jE
		goto g
	}
	jG = 0
	jH = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[194])))
	r2 = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[147])))
	r3 = m.Env.PyDict_SetItem(m, L, r1, r2)
	a = m.M
	if r3 < jG {
		G = b3
		H = t
		I = L
		J = jG
		goto g
	}
	jI = 0
	jJ = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[164])))
	r5 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[181])))
	r6 = m.Env.PyDict_SetItem(m, L, r4, r5)
	a = m.M
	if r6 < jI {
		G = b3
		H = t
		I = L
		J = jI
		goto g
	}
	dA = 0
	b4 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[195])))
	r8 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[160])))
	r9 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[65])))
	sa = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[196])))
	ay = Fn7827(m, b4+834560, 8, r7, dA, r8, r9, sa)
	a = m.M
	if ay == dA {
		G = b3
		H = t
		I = L
		J = dA
		goto g
	}
	sb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+76)) = L
	b5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b5 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b5 + 1
	if b5 == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b5
	if b5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	sc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	sd = m.G9
	se = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[197])))
	if sc != sd {
		goto ch
	}
	sf = m.Env.PyDict_SetItem(m, t, jK, ay)
	a = m.M
	jL = sf
ci:
	jM = 0
	if jM <= jL {
		goto cj
	}
	k = 162
	l = ay
	n = t
	o = jM
	p = 0
	goto c
ch:
	sg = m.Env.PyObject_SetItem(m, t, jK, ay)
	a = m.M
	jL = sg
	goto ci
cj:
	jN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jN {
		goto a5
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jO
	if jO != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a5:
	jP = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[68])))
	si = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[187])))
	sj = m.G8
	aV = Fn7828(m, sj, si, sh, t)
	a = m.M
	if aV == 0 {
		A = b
		B = 156
		C = t
		D = 0
		goto f
	}
	sk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	jQ = 0
	jR = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[65])))
	sm = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[187])))
	sn = m.Env.PyDict_SetItem(m, sl, sm, aV)
	a = m.M
	if !(jQ <= sn) {
		k = 156
		l = aV
		n = t
		o = jQ
		p = 0
		goto c
	}
	jS = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jS {
		goto a6
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jT
	if jT != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a6:
	jU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jU {
		goto a7
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jV
	if jV != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a7:
	dB = 0
	dC = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[68])))
	jW = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[198])))
	sp = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[160])))
	f = Fn7826(m, dB, so, jW, jW, sp, dB)
	a = m.M
	if f == 0 {
		c = b
		d = aU
		e = 170
		goto a
	}
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		A = b
		B = 171
		C = f
		D = dB
		goto f
	}
	jX = 0
	dD = 171
	jY = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[199])))
	sr = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[116])))
	ss = m.Env.PyDict_SetItem(m, ae, sq, sr)
	a = m.M
	if !(jX <= ss) {
		k = dD
		l = ae
		n = f
		o = jX
		p = 0
		goto c
	}
	jZ = 0
	j0 = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[164])))
	su = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[181])))
	sv = m.Env.PyDict_SetItem(m, ae, st, su)
	a = m.M
	if !(jZ <= sv) {
		k = dD
		l = ae
		n = f
		o = jZ
		p = 0
		goto c
	}
	dE = 0
	b6 = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[200])))
	sx = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[160])))
	sy = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[65])))
	sz = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[201])))
	az = Fn7827(m, b6+834576, dE, sw, dE, sx, sy, sz)
	a = m.M
	if az == 0 {
		k = dD
		l = ae
		n = f
		o = 0
		p = dE
		goto c
	}
	sA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = ae
	b7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b7 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b7 + 1
	if b7 == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b7
	if b7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	sB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	sC = m.G9
	sD = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[192])))
	if sB != sC {
		goto ck
	}
	sE = m.Env.PyDict_SetItem(m, f, j1, az)
	a = m.M
	j2 = sE
cl:
	j3 = 0
	if j3 <= j2 {
		goto cm
	}
	G = 171
	H = f
	I = az
	J = j3
	goto g
ck:
	sF = m.Env.PyObject_SetItem(m, f, j1, az)
	a = m.M
	j2 = sF
	goto cl
cm:
	j4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < j4 {
		goto a8
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = j5
	if j5 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a8:
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		A = b
		B = 187
		C = f
		D = 0
		goto f
	}
	j6 = 0
	j7 = 187
	j8 = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[164])))
	sH = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[175])))
	sI = m.Env.PyDict_SetItem(m, aA, sG, sH)
	a = m.M
	if sI < j6 {
		G = j7
		H = f
		I = aA
		J = j6
		goto g
	}
	cN = 0
	b8 = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[202])))
	sK = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[160])))
	sL = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[65])))
	sM = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[203])))
	aB = Fn7827(m, b8+834592, cN, sJ, cN, sK, sL, sM)
	a = m.M
	if aB == cN {
		G = j7
		H = f
		I = aA
		J = cN
		goto g
	}
	sN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = aA
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b9 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b9 + 1
	if b9 == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b9
	if b9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
z:
	sO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	sP = m.G9
	sQ = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[204])))
	if sO != sP {
		goto cn
	}
	sR = m.Env.PyDict_SetItem(m, f, j9, aB)
	a = m.M
	ka = sR
co:
	kb = 0
	if kb <= ka {
		goto cp
	}
	k = 187
	l = aB
	n = f
	o = kb
	p = 0
	goto c
cn:
	sS = m.Env.PyObject_SetItem(m, f, j9, aB)
	a = m.M
	ka = sS
	goto co
cp:
	kc = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kc {
		goto a9
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kd
	if kd != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a9:
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		A = b
		B = 213
		C = f
		D = 0
		goto f
	}
	ke = 0
	kf = 213
	kg = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[164])))
	sU = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[205])))
	sV = m.Env.PyDict_SetItem(m, aC, sT, sU)
	a = m.M
	if !(ke <= sV) {
		k = kf
		l = aC
		n = f
		o = ke
		p = 0
		goto c
	}
	dF = 0
	ca = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[206])))
	sX = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[160])))
	sY = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[65])))
	sZ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[207])))
	aD = Fn7827(m, ca+834608, dF, sW, dF, sX, sY, sZ)
	a = m.M
	if aD == 0 {
		k = kf
		l = aC
		n = f
		o = 0
		p = dF
		goto c
	}
	s0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+76)) = aC
	cb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cb {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cb + 1
	if cb == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cb
	if cb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
A:
	s1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s2 = m.G9
	s3 = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[208])))
	if s1 != s2 {
		goto cq
	}
	s4 = m.Env.PyDict_SetItem(m, f, kh, aD)
	a = m.M
	ki = s4
cr:
	kj = 0
	if kj <= ki {
		goto cs
	}
	G = 213
	H = f
	I = aD
	J = kj
	goto g
cq:
	s5 = m.Env.PyObject_SetItem(m, f, kh, aD)
	a = m.M
	ki = s5
	goto cr
cs:
	kk = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kk {
		goto ba
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kl
	if kl != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ba:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		A = b
		B = 232
		C = f
		D = 0
		goto f
	}
	km = 0
	dG = 232
	kn = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[209])))
	s7 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[210])))
	s8 = m.Env.PyDict_SetItem(m, af, s6, s7)
	a = m.M
	if s8 < km {
		G = dG
		H = f
		I = af
		J = km
		goto g
	}
	ko = 0
	kp = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[164])))
	ta = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[211])))
	tb = m.Env.PyDict_SetItem(m, af, s9, ta)
	a = m.M
	if tb < ko {
		G = dG
		H = f
		I = af
		J = ko
		goto g
	}
	cO = 0
	cc = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[212])))
	td = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[160])))
	te = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[65])))
	tf = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[213])))
	aE = Fn7827(m, cc+834624, cO, tc, cO, td, te, tf)
	a = m.M
	if aE == cO {
		G = dG
		H = f
		I = af
		J = cO
		goto g
	}
	tg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+76)) = af
	cd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cd {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cd + 1
	if cd == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cd
	if cd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
B:
	th = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ti = m.G9
	tj = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[214])))
	if th != ti {
		goto ct
	}
	tk = m.Env.PyDict_SetItem(m, f, kq, aE)
	a = m.M
	kr = tk
cu:
	ks = 0
	if ks <= kr {
		goto cv
	}
	k = 232
	l = aE
	n = f
	o = ks
	p = 0
	goto c
ct:
	tl = m.Env.PyObject_SetItem(m, f, kq, aE)
	a = m.M
	kr = tl
	goto cu
cv:
	kt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kt {
		goto bb
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ku
	if ku != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bb:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		A = b
		B = 241
		C = f
		D = 0
		goto f
	}
	dH = 0
	aF = 241
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[215])))
	to = m.G14
	tp = m.Env.PyDict_SetItem(m, F, tn, to)
	a = m.M
	if !(dH <= tp) {
		k = aF
		l = F
		n = f
		o = dH
		p = 0
		goto c
	}
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		k = aF
		l = F
		n = f
		o = dH
		p = 0
		goto c
	}
	kv = 0
	kw = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[189])))
	tr = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[142])))
	ts = m.Env.PyDict_SetItem(m, y, tq, tr)
	a = m.M
	if !(kv <= ts) {
		k = aF
		l = F
		n = f
		o = y
		p = kv
		goto c
	}
	kx = 0
	ky = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[178])))
	tu = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[145])))
	tv = m.Env.PyDict_SetItem(m, y, tt, tu)
	a = m.M
	if !(kx <= tv) {
		k = aF
		l = F
		n = f
		o = y
		p = kx
		goto c
	}
	kz = 0
	kA = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[193])))
	tx = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[144])))
	ty = m.Env.PyDict_SetItem(m, y, tw, tx)
	a = m.M
	if !(kz <= ty) {
		k = aF
		l = F
		n = f
		o = y
		p = kz
		goto c
	}
	kB = 0
	kC = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[194])))
	tA = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[147])))
	tB = m.Env.PyDict_SetItem(m, y, tz, tA)
	a = m.M
	if !(kB <= tB) {
		k = aF
		l = F
		n = f
		o = y
		p = kB
		goto c
	}
	kD = 0
	kE = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[215])))
	tD = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[175])))
	tE = m.Env.PyDict_SetItem(m, y, tC, tD)
	a = m.M
	if !(kD <= tE) {
		k = aF
		l = F
		n = f
		o = y
		p = kD
		goto c
	}
	kF = 0
	kG = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[164])))
	tG = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[181])))
	tH = m.Env.PyDict_SetItem(m, y, tF, tG)
	a = m.M
	if !(kF <= tH) {
		k = aF
		l = F
		n = f
		o = y
		p = kF
		goto c
	}
	kH = 0
	ce = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[216])))
	tJ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[160])))
	tK = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[65])))
	tL = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[217])))
	an = Fn7827(m, ce+834640, 8, tI, kH, tJ, tK, tL)
	a = m.M
	if an == 0 {
		k = aF
		l = F
		n = f
		o = y
		p = kH
		goto c
	}
	tM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+68)) = F
	kI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kI {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = kI + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = y
	kJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kJ {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = kJ + 1
cx:
	kK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kK {
		goto bc
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kL
	if kL != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bc:
	kM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kM {
		goto bd
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kN
	if kN != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bd:
	tN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	tO = m.G9
	tP = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[197])))
	if tN != tO {
		goto cy
	}
	tQ = m.Env.PyDict_SetItem(m, f, kO, an)
	a = m.M
	kP = tQ
cz:
	kQ = 0
	if kQ <= kP {
		goto cA
	}
	N = an
	P = 241
	Q = 0
	R = f
	S = kQ
	goto h
cy:
	tR = m.Env.PyObject_SetItem(m, f, kO, an)
	a = m.M
	kP = tR
	goto cz
cA:
	kR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < kR {
		goto be
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kS
	if kS != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
be:
	kT = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[68])))
	tT = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[198])))
	tU = m.G8
	aW = Fn7828(m, tU, tT, tS, f)
	a = m.M
	if aW == 0 {
		A = b
		B = 170
		C = f
		D = 0
		goto f
	}
	tV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	kU = 0
	kV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[65])))
	tX = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[198])))
	tY = m.Env.PyDict_SetItem(m, tW, tX, aW)
	a = m.M
	if !(kU <= tY) {
		N = aW
		P = 170
		Q = 0
		R = f
		S = kU
		goto h
	}
	kW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kW {
		goto bf
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kX
	if kX != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bf:
	kY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kY {
		goto bg
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = kZ
	if kZ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bg:
	bF = m.Env.PyDict_New(m)
	a = m.M
	if bF == 0 {
		goto e
	}
	k0 = 0
	k1 = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[65])))
	t0 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[218])))
	t1 = m.Env.PyDict_SetItem(m, tZ, t0, bF)
	a = m.M
	if !(k0 <= t1) {
		A = b
		B = 1
		C = bF
		D = k0
		goto f
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < k2 {
		aG = b
		goto k
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = k3
	if k3 != 0 {
		aG = b
		goto k
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	aG = b
	goto k
bl:
	t9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if t9 != 0 {
		aG = c
		goto k
	}
	ua = m.G1
	ub = m.G3
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	m.Env.PyErr_SetString(m, uc, ua+56585)
	a = m.M
	aG = c
	goto k
bn:
	lp = 0
	goto bo
}
func Fn9227(m *base.Module, l0 int32) int32 {
	a := m.M
	var kM, e, kN, dP, kO, kP, kQ, dQ, dR, b7, cA, dS, dT, dU, dV, dW int32
	var dX, cB, kR, kS, kT, kU, cC, dY, cD, dZ, kV, d0, cE, kW, d1, kX int32
	var d2, d3, d4, d5, d6, d7, d8, cF, z, bi, d9, ea, cG, kY, kZ, aI int32
	var b8, ah, k0, k1, eb, ec, k2, ed, ee, cH, bj, k3, k4, cI, b9, cJ int32
	var cK, ca, cb, cL, cM, cc, cN, k5, k6, ef, eg, cd, k7, ce, eh, ei int32
	var k8, ej, ek, cO, cf, el, k9, em, en, cP, cQ, eo, ep, eq, er, es int32
	var cR, et, la, lb, lc, eu, aJ, ld, ev, cg, le, ew, lf, ex, lg, ey int32
	var ez, lh, bk, bl, eA, eB, eC, eD, eE, li, eF, lj, lk, ll, eG, bm int32
	var eH, eI, eJ, eK, lm, ln, cS, lo, lp, lq, eL, eM, eN, lr, ls, lt int32
	var lu, lv, cT, lw, lx, ly, lz, cU, lA, lB, eO, lC, lD, lE, lF, lG int32
	var lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, f int32
	var lW, lX, aK, eP, eQ, lY, lZ, l1, eR, eS, l2, l3, aL, eT, eU, l4 int32
	var l5, l6, eV, eW, l7, l8, aM, eX, eY, l9, ma, mb, eZ, e0, mc, md int32
	var aN, e1, e2, me, mf, mg, e3, e4, mh, mi, aO, e5, e6, mj, mk, ml int32
	var e7, e8, mm, mn, aP, e9, fa, mo, mp, mq, fb, fc, mr, ms, aQ, fd int32
	var fe, mt, mu, mv, ff, fg, mw, mx, aR, fh, fi, my, mz, mA, fj, fk int32
	var mB, mC, aS, fl, fm, mD, mE, mF, fn, fo, ch, mG, mH, mI, mJ, aT int32
	var fp, fq, mK, mL, mM, fr, fs, x, ft, bn, mN, mO, mP, mQ, fu, mR int32
	var mS, mT, mU, fv, mV, mW, mX, mY, fw, mZ, m0, m1, m2, cV, ci, fx int32
	var m3, m4, O, m5, bo, fy, fz, m6, m7, m8, fA, fB, y, fC, bp, m9 int32
	var na, nb, nc, fD, nd, ne, nf, ng, fE, nh, ni, nj, nk, fF, nl, nm int32
	var nn, no, cj, bq, np, nq, nr, ns, P, nt, br, fG, fH, nu, nv, nw int32
	var fI, fJ, bs, fK, nx, ny, nz, nA, Q, nB, nC, cW, fL, fM, fN, nD int32
	var nE, nF, fO, fP, bt, fQ, nG, nH, nI, nJ, R, nK, nL, cX, fR, fS int32
	var fT, nM, nN, nO, fU, fV, bu, fW, nP, nQ, nR, nS, S, nT, nU, cY int32
	var fX, fY, fZ, nV, nW, nX, f0, f1, bv, f2, nY, nZ, n0, n1, T, n2 int32
	var n3, cZ, f3, f4, f5, n4, n5, n6, f6, f7, c0, bw, n7, n8, n9, oa int32
	var ai, ob, f8, oc, od, oe, f9, ga, c1, bx, of, og, oh, oi, aj, oj int32
	var gb, ok, ol, om, gc, gd, by, ge, on, oo, op, oq, U, or, os, c2 int32
	var gf, gg, gh, ot, ou, ov, gi, gj, c3, bz, ow, ox, oy, oz, ak, oA int32
	var gk, oB, oC, oD, gl, gm, c4, bA, oE, oF, oG, oH, al, oI, gn, oJ int32
	var oK, oL, gp, gq, c5, bB, oM, oN, oO, oP, am, oQ, gr, oR, oS, oT int32
	var gs, gt, oU, oV, V, oW, gu, oX, gv, oY, oZ, aU, gw, gx, o0, o1 int32
	var aV, gy, gz, gA, gB, o2, o3, o4, gC, gD, o5, o6, W, o7, gE, o8 int32
	var gF, o9, pa, aW, gG, gH, pb, pc, aX, gI, gJ, gK, gL, pd, pe, pf int32
	var gM, gN, c6, bC, pg, ph, pi, pj, an, pk, gO, pl, pm, pn, gP, gQ int32
	var c7, bD, po, pp, pq, pr, ao, ps, gR, pt, pu, pv, gS, gT, c8, bE int32
	var pw, px, py, pz, ap, pA, gU, pB, pC, pD, gV, gW, c9, bF, pE, pF int32
	var pG, pH, aq, pI, gX, pJ, pK, pL, gY, gZ, da, pM, pN, pO, pP, pQ int32
	var pR, X, pS, g0, pT, g1, pU, pV, H, g2, g3, pW, pX, aY, g4, pY int32
	var pZ, aZ, g5, g6, a0, g7, g8, g9, ha, hb, hc, hd, p0, p1, p2, he int32
	var hf, p3, p4, a1, hg, hh, p5, p6, p7, hi, hj, A, hk, ck, p8, p9 int32
	var qa, qb, hl, qc, qd, qe, qf, hm, qg, qh, qi, qj, cl, bG, qk, ql int32
	var qm, qn, Y, qo, bH, hn, ho, qp, qq, qr, hp, hq, cm, qs, qt, I int32
	var qu, hr, qv, hs, qw, qx, ar, cn, ht, db, hu, qy, as, hv, a2, hw int32
	var hx, hy, hz, hA, dc, bI, qz, qA, qB, qC, at, dd, de, df, hB, qD int32
	var qE, dg, hC, a3, hD, hE, hF, hG, hH, hI, qF, qG, qH, hJ, hK, hL int32
	var co, qI, hM, qJ, qK, b, bJ, hN, qL, qM, qN, qO, J, qP, qQ, dh int32
	var hO, qR, qS, qT, hP, qU, qV, hQ, hR, hS, hT, hU, hV, bK, qW, qX int32
	var qY, qZ, a4, q0, hW, q1, q2, au, hX, hY, q3, q4, q5, hZ, q6, q7 int32
	var h0, h1, h2, h3, h4, h5, bL, q8, q9, ra, rb, a5, rc, h6, rd, re int32
	var av, h7, h8, rf, rg, rh, h9, ri, rj, ia, ib, ic, id, ie, ig, bM int32
	var rk, rl, rm, rn, a6, ro, ih, rp, rq, aw, ii, ij, rr, rs, rt, ik int32
	var ru, rv, il, im, in, io, ip, iq, bN, rw, rx, ry, rz, a7, rA, ir int32
	var rB, rC, ax, is, it, rD, rE, rF, iu, rG, rH, iv, iw, ix, iy, di int32
	var bO, rI, rJ, rK, rL, K, rM, rN, dj, iz, rO, rP, rQ, iA, rR, rS int32
	var iB, iC, iD, iE, dk, bP, rT, rU, rV, rW, Z, rX, rY, rZ, r0, iF int32
	var r1, r2, iG, iH, iI, iJ, dl, bQ, r3, r4, r5, r6, aa, r7, r8, r9 int32
	var sa, iK, sb, sc, iL, iM, iN, iO, dm, bR, sd, se, sf, sg, ab, sh int32
	var si, sj, sk, iP, sl, sm, iQ, iR, iS, iT, dn, bS, sn, so, sp, sq int32
	var ac, sr, ss, st, su, iU, sv, sw, iV, iW, iX, iY, do, bT, sx, sy int32
	var sz, sA, ad, sB, sC, sD, sE, iZ, sF, sG, i0, i1, i2, i3, dp, bU int32
	var sH, sI, sJ, sK, L, sL, sM, dq, i4, sN, sO, sP, i5, sQ, sR, i6 int32
	var i7, i8, i9, ja, sS, sT, sU, ay, sV, jb, jc, sW, sX, sY, jd, je int32
	var jf, jg, sZ, s0, a8, w, jh, ji, jj, dr, k, jk, jl, jm, jn, v int32
	var ds, jo, s1, s2, j, jp, s3, s4, jq, jr, bV, dt, s5, s6, ae, s7 int32
	var js, s8, jt, s9, ta, N, ju, jv, tb, jw, tc, jx, td, te, a9, jy int32
	var jz, jA, tf, tg, az, jB, jC, th, ti, tj, jD, tk, tl, jE, jF, jG int32
	var jH, du, dv, tm, tn, af, to, jI, tp, jJ, tq, tr, ag, jK, jL, ts int32
	var tt, tu, jM, tv, tw, jN, jO, jP, jQ, dw, dx, bW, tx, ty, tz, tA int32
	var ba, tB, jR, tC, tD, aA, jS, jT, tE, tF, tG, jU, tH, tI, jV, jW int32
	var jX, jY, dy, dz, bX, tJ, tK, tL, tM, bb, tN, jZ, tO, tP, aB, j0 int32
	var j1, tQ, tR, tS, j2, tT, tU, j3, j4, j5, j6, j7, tV, tW, aC, j8 int32
	var tX, j9, ka, tY, tZ, t0, kb, kc, kd, ke, kf, kg, kh, ki, bc, kj int32
	var kk, t1, t2, t3, kl, km, kn, bd, be, ko, kp, kq, aD, aE, aF, dA int32
	var g, h, i, dB, dC, dD, dE, kr, B, C, D, E, F, G, dF, cp int32
	var dG, dH, dI, dJ, dK, ks, kt, cq, cr, cs, ct, cu, cv, ku, kv, bY int32
	var bZ, b0, b1, b2, q, r, s, t, u, kw, kx, b3, b4, b5, b6, l int32
	var n, o, p, ky, kz, bf, bg, bh, cw, cx, cy, kA, kB, aG, aH, kC int32
	var kD, kE, t4, t5, t6, dL, dM, kF, kG, c, d, t7, kH, t8, t9, dN int32
	var kI, cz, ua, kJ, kK, ub, uc, ud, ue, uf, ug, kL, dO int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kV, m5, nt, nB, nK, nT, n2, ob, oj, or, oA, oI, oQ, pk, ps, pA
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pI, qo, qD, qP, q0, rc, ro, rA, rM, rX, r7, sh, sr, sB, sL, sV
	_, _, _ = tB, tN, tX
	kM = m.G0
	e = kM - 256
	m.G0 = e
	kN = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[219])))
	if dP == 0 {
		goto a5
	}
	if dP != l0 {
		goto a6
	}
	dO = 0
r:
	m.G0 = e + 256
	return dO
a5:
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dQ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dQ + 1
a7:
	dR = m.G1
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[219]))) = l0
	b7 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[220]))) = b7
	cA = 0
	if b7 != 0 {
		goto a8
	}
	c = cA
	d = 1
a:
	t7 = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[219])))
	if kH == 0 {
		goto a9
	}
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[220])))
	if c^1|base.B2i32(t9 == 0) != 0 {
		cz = kH
		goto ba
	}
	dN = m.G1
	Fn9258(m, dN+80874, d, dN+3054)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[219])))
	if kI == 0 {
		goto g
	}
	cz = kI
ba:
	ua = m.G1
	*(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[219]))) = 0
	kJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < kJ {
		goto g
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kK
	if kK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
g:
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[219])))
	if ug != 0 {
		goto bb
	}
	kL = -1
bc:
	dO = kL
	goto r
a6:
	kO = m.G1
	kP = m.G6
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	m.Env.PyErr_SetString(m, kQ, kO+106569)
	a = m.M
	dO = -1
	goto r
a8:
	dS = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dS {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dS + 1
bd:
	dT = m.G1
	dU = m.Env.PyImport_AddModuleRef(m, dT+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[221]))) = dU
	if dU == 0 {
		c = cA
		d = 1
		goto a
	}
	dV = m.G1
	dW = m.Env.PyImport_AddModuleRef(m, dV+69227)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[222]))) = dW
	if dW == 0 {
		c = cA
		d = 1
		goto a
	}
	dX = 0
	cB = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[219])))
	kS = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[221])))
	kT = m.Env.PyObject_SetAttrString(m, kR, cB+88977, kS)
	a = m.M
	if !(dX <= kT) {
		c = dX
		d = 1
		goto a
	}
	kU = m.G7
	cC = *(*int32)(unsafe.Add(a, uint32(kU)))
	if cC&-65536 == 51314688 {
		goto be
	}
	dY = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(cC) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(cC)>>(uint(dY)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	cD = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cD + 80879
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cD + 58431
	dZ = e + 48
	kV = m.Env.PyOS_snprintf(m, dZ, int32(200), cD+79963, e+dY)
	a = m.M
	d0 = 1
	cE = 0
	kW = m.Env.PyErr_WarnEx(m, cE, dZ, d0)
	a = m.M
	if kW < cE {
		c = cE
		d = d0
		goto a
	}
be:
	d1 = 0
	kX = m.G1
	d2 = m.Env.PyTuple_New(m, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[223]))) = d2
	if d2 == 0 {
		c = d1
		d = 1
		goto a
	}
	d3 = 0
	d4 = m.G1
	d5 = m.Env.PyBytes_FromStringAndSize(m, d4+107829, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[224]))) = d5
	if d5 == 0 {
		c = d3
		d = 1
		goto a
	}
	d6 = 0
	d7 = m.G1
	d8 = m.Env.PyUnicode_FromStringAndSize(m, d7+107829, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[225]))) = d8
	if d8 == 0 {
		c = d6
		d = 1
		goto a
	}
	cF = 0
	z = m.Env.PyBytes_FromStringAndSize(m, cF, int32(4167))
	a = m.M
	if z == cF {
		c = cF
		d = 1
		goto a
	}
	bi = z + 16
	d9 = 0
	ea = d9
	cG = d9
bf:
	kY = m.G1
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(kY+498432+cG))))
	aI = ea
	b8 = kZ | 65280
	ah = cG + 1
bg:
	if b8&1 == 0 {
		goto bh
	}
	k0 = m.G1
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(k0+498432+ah))))
	*(*uint8)(unsafe.Add(a, uint32(bi+aI))) = uint8(k1)
	eb = 1
	ca = aI + eb
	cb = ah + eb
bi:
	if 4167 <= uint32(ca) {
		goto bj
	}
	if b8&512 == 0 {
		ea = ca
		cG = cb
		goto bf
	}
	aI = ca
	b8 = int32(uint32(b8) >> 1)
	ah = cb
	goto bg
bj:
	if cb != 2895 {
		goto bk
	}
	cL = 0
	cM = cL
	cc = cL
	cN = cL
bl:
	k5 = m.G1
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(k5+497360+cc))))
	ef = k6 & 127
	eg = 0
	cd = m.Env.PyUnicode_DecodeUTF8(m, bi+cM, ef, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cd
	if cd == eg {
		ce = cd
		goto s
	}
	if uint32(cN) < 32 {
		ce = cd
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	k7 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ce = k7
s:
	if ce != 0 {
		goto bm
	}
	eh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eh {
		goto t
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ei
	if ei != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	c = 0
	d = 1
	goto a
bh:
	ec = ah + 2
	k2 = m.G1
	ed = k2 + 498432 + ah
	ee = int32(*(*int8)(unsafe.Add(a, uint32(ed))))
	cH = ee & 255
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ed+1))))
	if ee <= -1 {
		goto bn
	}
	cI = ec
	b9 = bj
	cJ = cH
u:
	cK = b9 + 3
	if cK == 0 {
		goto bo
	}
	base.MemoryCopy(m, bi+aI, bi+(aI-(cJ+b9))+-3, cK)
bo:
	ca = cK + aI
	cb = cI
	goto bi
bn:
	if !(base.I32_extend8_s(bj) < 0) {
		cI = ec
		b9 = bj & 31
		cJ = bj<<2&384 + cH
		goto u
	}
	k3 = m.G1
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(k3+498432+ah+2))))
	cI = ah + 3
	b9 = k4
	cJ = bj<<7&16256 + cH
	goto u
bk:
	t4 = m.G1
	t5 = m.G6
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	m.Env.PyErr_SetString(m, t6, t4+78467)
	a = m.M
	dL = 1
	dM = 0
	kF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kF {
		c = dM
		d = dL
		goto a
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kG
	if kG != 0 {
		c = dM
		d = dL
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	c = dM
	d = dL
	goto a
bp:
	cO = ej
	cf = -156
bq:
	el = m.G1
	k9 = int32(*(*uint16)(unsafe.Add(a, uint32(el+498272+cf+156))))
	em = k9 & 511
	en = m.Env.PyBytes_FromStringAndSize(m, bi+cO, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(el+991300+cf+1492))) = en
	if en != 0 {
		goto br
	}
	cP = 1
	cQ = 0
	eo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eo {
		c = cQ
		d = cP
		goto a
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ep
	if ep != 0 {
		c = cQ
		d = cP
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	c = cQ
	d = cP
	goto a
bm:
	k8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(k8+991300+cc+436))) = ce
	ej = cM + ef
	ek = cN + 1
	if ek != 225 {
		cM = ej
		cc = cc + 4
		cN = ek
		goto bl
	}
	goto bp
bs:
	er = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < er {
		goto v
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = es
	if es != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	cR = 436
bt:
	et = 1
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la+991300+cR)))
	lc = m.Env.PyObject_Hash(m, lb)
	a = m.M
	if lc == -1 {
		goto bu
	}
	eu = cR + 4
	if eu == 1492 {
		goto bv
	}
	cR = eu
	goto bt
br:
	eq = cf + 4
	if eq != 0 {
		cO = cO + em
		cf = eq
		goto bq
	}
	goto bs
bv:
	aJ = 0
	ld = m.G1
	ev = m.Env.PyLong_FromLong(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[226]))) = ev
	if ev == aJ {
		c = aJ
		d = et
		goto a
	}
	cg = 1
	le = m.G1
	ew = m.Env.PyLong_FromLong(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[227]))) = ew
	if ew == 0 {
		c = aJ
		d = cg
		goto a
	}
	lf = m.G1
	ex = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[228]))) = ex
	if ex == 0 {
		c = aJ
		d = cg
		goto a
	}
	lg = m.G1
	ey = m.Env.PyLong_FromLong(m, int32(512))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[229]))) = ey
	if ey == 0 {
		c = aJ
		d = cg
		goto a
	}
	ez = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if ez == 0 {
		goto j
	}
	lh = m.G1
	bk = m.Env.PyUnicode_FromStringAndSize(m, lh+95778, int32(9))
	a = m.M
	if bk == 0 {
		goto j
	}
	bl = m.Env.PyObject_GetItem(m, ez, bk)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eA {
		goto w
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eB
	if eB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
w:
	if bl == 0 {
		goto j
	}
	eC = m.Env.PyObject_IsTrue(m, bl)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eD {
		goto x
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eE
	if eE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
x:
	if eC == -1 {
		goto j
	}
	li = m.G1
	*(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[230]))) = eC
bw:
	ll = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = ll
	eG = 1
	bm = m.Env.PyTuple_Pack(m, eG, e)
	a = m.M
	if bm == 0 {
		goto bx
	}
	eH = m.G1
	eI = Fn9228(m, 0, eH+858976, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[231]))) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eJ {
		cS = eI
		goto by
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eK
	if eK != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bz:
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[231])))
	cS = ln
by:
	if cS != 0 {
		eL = cS
		goto y
	}
bx:
	lo = m.Env.PyErr_Occurred(m)
	a = m.M
	if lo == 0 {
		goto bA
	}
	c = eG
	d = 1
	goto a
bu:
	c = 0
	d = et
	goto a
j:
	eF = 1
	lj = m.G1
	*(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[230]))) = eF
	lk = m.Env.PyErr_Occurred(m)
	a = m.M
	if lk == 0 {
		goto bw
	}
	c = eF
	d = 1
	goto a
y:
	eM = m.G1
	eN = Fn9228(m, eL, eM+859064, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[232]))) = eN
	if eN != 0 {
		goto bB
	}
	lr = m.Env.PyErr_Occurred(m)
	a = m.M
	if lr != 0 {
		goto c
	}
bB:
	ls = m.Env.PyErr_Occurred(m)
	a = m.M
	if ls != 0 {
		goto c
	}
	lt = m.Env.PyErr_Occurred(m)
	a = m.M
	if lt != 0 {
		goto c
	}
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[233])))
	if lv == 0 {
		goto bC
	}
	cT = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[219])))
	lx = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[234])))
	ly = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[235])))
	lz = m.Env.PyObject_SetAttr(m, lw, lx, ly)
	a = m.M
	if lz < 0 {
		goto c
	}
bC:
	cU = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cU == 0 {
		goto c
	}
	lA = m.G1
	lB = m.Env.PyDict_GetItemString(m, cU, lA+80879)
	a = m.M
	if lB != 0 {
		goto bD
	}
	eO = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[219])))
	lD = m.Env.PyDict_SetItemString(m, cU, eO+80879, lC)
	a = m.M
	if lD < 0 {
		goto c
	}
bD:
	lE = Fn9229(m)
	a = m.M
	if lE < 0 {
		goto c
	}
	lF = Fn9230(m)
	a = m.M
	if lF < 0 {
		goto c
	}
	lG = Fn9231(m)
	a = m.M
	if lG < 0 {
		goto c
	}
	lH = Fn9232(m)
	a = m.M
	if lH < 0 {
		goto c
	}
	lI = Fn9233(m)
	a = m.M
	if lI < 0 {
		goto c
	}
	lJ = Fn9234(m)
	a = m.M
	if lJ < 0 {
		goto c
	}
	lK = Fn9235(m)
	a = m.M
	if lK < 0 {
		goto c
	}
	lL = Fn9236(m)
	a = m.M
	if lL < 0 {
		goto c
	}
	lM = Fn9237(m)
	a = m.M
	if lM < 0 {
		goto c
	}
	lN = Fn9238(m)
	a = m.M
	if lN < 0 {
		goto c
	}
	lO = Fn9239(m)
	a = m.M
	if lO < 0 {
		goto c
	}
	lP = Fn9240(m)
	a = m.M
	if lP < 0 {
		goto c
	}
	lQ = Fn9241(m)
	a = m.M
	if lQ < 0 {
		goto c
	}
	lR = Fn9242(m)
	a = m.M
	if lR < 0 {
		goto c
	}
	lS = Fn9243(m)
	a = m.M
	if lS < 0 {
		goto c
	}
	lT = Fn9244(m)
	a = m.M
	if lT < 0 {
		goto c
	}
	lU = Fn9245(m)
	a = m.M
	if lU < 0 {
		goto c
	}
	lV = Fn9246(m)
	a = m.M
	if lV < 0 {
		goto c
	}
	f = 1
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[236])))
	aK = Fn9247(m, lX)
	a = m.M
	if aK != 0 {
		goto bE
	}
	c = f
	d = 3
	goto a
bA:
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[231])))
	eL = lq
	goto y
c:
	kE = 1
	c = kE
	d = kE
	goto a
bE:
	eP = 0
	eQ = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[220])))
	lZ = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[236])))
	l1 = m.Env.PyDict_SetItem(m, lY, lZ, aK)
	a = m.M
	if eP <= l1 {
		goto bF
	}
	g = 3
	h = aK
	i = eP
b:
	dB = g
	dC = h
	dD = i
	dE = 0
z:
	kr = 0
	B = dB
	C = dC
	D = dD
	E = dE
	F = kr
	G = kr
f:
	dF = B
	cp = C
	dG = D
	dH = 0
	dI = E
	dJ = F
	dK = G
bG:
	ks = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ks {
		goto A
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = kt
	if kt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
A:
	if dG == 0 {
		bY = dF
		bZ = dH
		b0 = dI
		b1 = dJ
		b2 = dK
		goto l
	}
	cq = dF
	cr = dG
	cs = dH
	ct = dI
	cu = dJ
	cv = dK
bH:
	ku = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ku {
		bY = cq
		bZ = cs
		b0 = ct
		b1 = cu
		b2 = cv
		goto l
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = kv
	if kv != 0 {
		bY = cq
		bZ = cs
		b0 = ct
		b1 = cu
		b2 = cv
		goto l
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	bY = cq
	bZ = cs
	b0 = ct
	b1 = cu
	b2 = cv
l:
	if b0 == 0 {
		b3 = bY
		b4 = bZ
		b5 = b1
		b6 = b2
		goto m
	}
	q = bY
	r = bZ
	s = b0
	t = b1
	u = b2
e:
	kw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kw {
		b3 = q
		b4 = r
		b5 = t
		b6 = u
		goto m
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kx
	if kx != 0 {
		b3 = q
		b4 = r
		b5 = t
		b6 = u
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b3 = q
	b4 = r
	b5 = t
	b6 = u
m:
	if b5 == 0 {
		bf = b3
		bg = b4
		bh = b6
		goto k
	}
	l = b3
	n = b4
	o = b5
	p = b6
d:
	ky = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ky {
		bf = l
		bg = n
		bh = p
		goto k
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kz
	if kz != 0 {
		bf = l
		bg = n
		bh = p
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bf = l
	bg = n
	bh = p
k:
	if bh == 0 {
		aG = bf
		aH = bg
		goto n
	}
	cw = bf
	cx = bg
	cy = bh
bI:
	kA = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < kA {
		aG = cw
		aH = cx
		goto n
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = kB
	if kB != 0 {
		aG = cw
		aH = cx
		goto n
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	aG = cw
	aH = cx
n:
	if aH == 0 {
		c = f
		d = aG
		goto a
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kC {
		c = f
		d = aG
		goto a
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kD
	if kD != 0 {
		c = f
		d = aG
		goto a
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	c = f
	d = aG
	goto a
bF:
	eR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eR {
		goto B
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eS
	if eS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
B:
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[237])))
	aL = Fn9247(m, l3)
	a = m.M
	if aL == 0 {
		c = f
		d = 4
		goto a
	}
	eT = 0
	eU = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[220])))
	l5 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[237])))
	l6 = m.Env.PyDict_SetItem(m, l4, l5, aL)
	a = m.M
	if !(eT <= l6) {
		g = 4
		h = aL
		i = eT
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eV {
		goto C
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eW
	if eW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
C:
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[238])))
	aM = Fn9247(m, l8)
	a = m.M
	if aM == 0 {
		c = f
		d = 5
		goto a
	}
	eX = 0
	eY = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[220])))
	ma = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[238])))
	mb = m.Env.PyDict_SetItem(m, l9, ma, aM)
	a = m.M
	if !(eX <= mb) {
		g = 5
		h = aM
		i = eX
		goto b
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eZ {
		goto D
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e0
	if e0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
D:
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[239])))
	aN = Fn9247(m, md)
	a = m.M
	if aN == 0 {
		c = f
		d = 6
		goto a
	}
	e1 = 0
	e2 = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[220])))
	mf = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[239])))
	mg = m.Env.PyDict_SetItem(m, me, mf, aN)
	a = m.M
	if !(e1 <= mg) {
		g = 6
		h = aN
		i = e1
		goto b
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e3 {
		goto E
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e4
	if e4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
E:
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[240])))
	aO = Fn9247(m, mi)
	a = m.M
	if aO == 0 {
		c = f
		d = 7
		goto a
	}
	e5 = 0
	e6 = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[220])))
	mk = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[240])))
	ml = m.Env.PyDict_SetItem(m, mj, mk, aO)
	a = m.M
	if !(e5 <= ml) {
		g = 7
		h = aO
		i = e5
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e7 {
		goto F
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e8
	if e8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
F:
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[241])))
	aP = Fn9247(m, mn)
	a = m.M
	if aP == 0 {
		c = f
		d = 8
		goto a
	}
	e9 = 0
	fa = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[220])))
	mp = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[241])))
	mq = m.Env.PyDict_SetItem(m, mo, mp, aP)
	a = m.M
	if !(e9 <= mq) {
		g = 8
		h = aP
		i = e9
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fb {
		goto G
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fc
	if fc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
G:
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[242])))
	aQ = Fn9247(m, ms)
	a = m.M
	if aQ == 0 {
		c = f
		d = 9
		goto a
	}
	fd = 0
	fe = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[220])))
	mu = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[242])))
	mv = m.Env.PyDict_SetItem(m, mt, mu, aQ)
	a = m.M
	if !(fd <= mv) {
		g = 9
		h = aQ
		i = fd
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ff {
		goto H
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fg
	if fg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
H:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[243])))
	aR = Fn9247(m, mx)
	a = m.M
	if aR == 0 {
		c = f
		d = 10
		goto a
	}
	fh = 0
	fi = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[220])))
	mz = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[243])))
	mA = m.Env.PyDict_SetItem(m, my, mz, aR)
	a = m.M
	if !(fh <= mA) {
		g = 10
		h = aR
		i = fh
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fj {
		goto I
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fk
	if fk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
I:
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[244])))
	aS = Fn9247(m, mC)
	a = m.M
	if aS == 0 {
		c = f
		d = 11
		goto a
	}
	fl = 0
	fm = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[220])))
	mE = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[244])))
	mF = m.Env.PyDict_SetItem(m, mD, mE, aS)
	a = m.M
	if !(fl <= mF) {
		g = 11
		h = aS
		i = fl
		goto b
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fn {
		goto J
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fo
	if fo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
J:
	ch = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = mH
	mI = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = mI
	mJ = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = mJ
	aT = Fn9248(m, e+48)
	a = m.M
	if aT == 0 {
		c = f
		d = 14
		goto a
	}
	fp = 0
	fq = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[220])))
	mL = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[249])))
	mM = m.Env.PyDict_SetItem(m, mK, mL, aT)
	a = m.M
	if !(fp <= mM) {
		g = 14
		h = aT
		i = fp
		goto b
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fr {
		goto K
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fs
	if fs != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
K:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		c = f
		d = 16
		goto a
	}
	ft = 0
	bn = 16
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[250])))
	mP = m.G5
	mQ = m.Env.PyDict_SetItem(m, x, mO, mP)
	a = m.M
	if mQ < ft {
		g = bn
		h = x
		i = ft
		goto b
	}
	fu = 0
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[251])))
	mT = m.G5
	mU = m.Env.PyDict_SetItem(m, x, mS, mT)
	a = m.M
	if mU < fu {
		g = bn
		h = x
		i = fu
		goto b
	}
	fv = 0
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[252])))
	mX = m.G14
	mY = m.Env.PyDict_SetItem(m, x, mW, mX)
	a = m.M
	if mY < fv {
		g = bn
		h = x
		i = fv
		goto b
	}
	fw = 0
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[253])))
	m1 = m.G14
	m2 = m.Env.PyDict_SetItem(m, x, m0, m1)
	a = m.M
	if m2 < fw {
		g = bn
		h = x
		i = fw
		goto b
	}
	cV = 0
	ci = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[245])))
	m3 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[220])))
	m4 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[254])))
	O = Fn9249(m, ci+858464, cV, fx, cV, fx, m3, m4)
	a = m.M
	if O == 0 {
		dB = bn
		dC = x
		dD = 0
		dE = cV
		goto z
	}
	m5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+68)) = x
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bo + 1
	if bo == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	fy = 0
	fz = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[220])))
	m7 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[245])))
	m8 = m.Env.PyDict_SetItem(m, m6, m7, O)
	a = m.M
	if fy <= m8 {
		goto bJ
	}
	aD = 16
	aE = O
	aF = fy
h:
	dA = 0
	cq = aD
	cr = aE
	cs = dA
	ct = aF
	cu = dA
	cv = dA
	goto bH
bJ:
	fA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fA {
		goto L
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fB
	if fB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
L:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		c = f
		d = 46
		goto a
	}
	fC = 0
	bp = 46
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[250])))
	nb = m.G5
	nc = m.Env.PyDict_SetItem(m, y, na, nb)
	a = m.M
	if nc < fC {
		aD = bp
		aE = y
		aF = fC
		goto h
	}
	fD = 0
	nd = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[251])))
	nf = m.G5
	ng = m.Env.PyDict_SetItem(m, y, ne, nf)
	a = m.M
	if ng < fD {
		aD = bp
		aE = y
		aF = fD
		goto h
	}
	fE = 0
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[252])))
	nj = m.G14
	nk = m.Env.PyDict_SetItem(m, y, ni, nj)
	a = m.M
	if nk < fE {
		aD = bp
		aE = y
		aF = fE
		goto h
	}
	fF = 0
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[253])))
	nn = m.G14
	no = m.Env.PyDict_SetItem(m, y, nm, nn)
	a = m.M
	if no < fF {
		aD = bp
		aE = y
		aF = fF
		goto h
	}
	cj = 0
	bq = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[246])))
	nq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[245])))
	nr = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[220])))
	ns = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[255])))
	P = Fn9249(m, bq+858480, cj, np, cj, nq, nr, ns)
	a = m.M
	if P == cj {
		aD = bp
		aE = y
		aF = cj
		goto h
	}
	nt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+68)) = y
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = br + 1
	if br == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = br
	if br != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	fG = 0
	fH = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[220])))
	nv = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[246])))
	nw = m.Env.PyDict_SetItem(m, nu, nv, P)
	a = m.M
	if !(fG <= nw) {
		g = 46
		h = P
		i = fG
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fI {
		goto M
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fJ
	if fJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
M:
	bs = m.G1
	fK = 0
	nx = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[256])))
	ny = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[245])))
	nz = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[220])))
	nA = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[257])))
	Q = Fn9249(m, bs+858496, fK, nx, fK, ny, nz, nA)
	a = m.M
	if Q == 0 {
		c = f
		d = 90
		goto a
	}
	nB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	nC = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = cW
	fL = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < fL {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = fL + 1
bK:
	fM = 0
	fN = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[220])))
	nE = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[256])))
	nF = m.Env.PyDict_SetItem(m, nD, nE, Q)
	a = m.M
	if !(fM <= nF) {
		g = 90
		h = Q
		i = fM
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fO {
		goto N
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fP
	if fP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	bt = m.G1
	fQ = 0
	nG = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[259])))
	nH = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[245])))
	nI = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[220])))
	nJ = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[260])))
	R = Fn9249(m, bt+858512, fQ, nG, fQ, nH, nI, nJ)
	a = m.M
	if R == 0 {
		c = f
		d = 135
		goto a
	}
	nK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	nL = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = cX
	fR = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fR {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fR + 1
bL:
	fS = 0
	fT = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[220])))
	nN = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[259])))
	nO = m.Env.PyDict_SetItem(m, nM, nN, R)
	a = m.M
	if !(fS <= nO) {
		g = 135
		h = R
		i = fS
		goto b
	}
	fU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fU {
		goto O
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fV
	if fV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
O:
	bu = m.G1
	fW = 0
	nP = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[261])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[245])))
	nR = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[220])))
	nS = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[262])))
	S = Fn9249(m, bu+858528, fW, nP, fW, nQ, nR, nS)
	a = m.M
	if S == 0 {
		c = f
		d = 141
		goto a
	}
	nT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	nU = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = cY
	fX = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fX {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fX + 1
bM:
	fY = 0
	fZ = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[220])))
	nW = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[261])))
	nX = m.Env.PyDict_SetItem(m, nV, nW, S)
	a = m.M
	if !(fY <= nX) {
		g = 141
		h = S
		i = fY
		goto b
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < f0 {
		goto P
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = f1
	if f1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	bv = m.G1
	f2 = 0
	nY = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[263])))
	nZ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[245])))
	n0 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[220])))
	n1 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[264])))
	T = Fn9249(m, bv+858544, f2, nY, f2, nZ, n0, n1)
	a = m.M
	if T == 0 {
		c = f
		d = 155
		goto a
	}
	n2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	n3 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = cZ
	f3 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < f3 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = f3 + 1
bN:
	f4 = 0
	f5 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[220])))
	n5 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[263])))
	n6 = m.Env.PyDict_SetItem(m, n4, n5, T)
	a = m.M
	if !(f4 <= n6) {
		g = 155
		h = T
		i = f4
		goto b
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f6 {
		goto Q
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f7
	if f7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	c0 = 0
	bw = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[265])))
	n8 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[245])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[220])))
	oa = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[266])))
	ai = Fn9249(m, bw+858560, c0, n7, c0, n8, n9, oa)
	a = m.M
	if ai == 0 {
		c = f
		d = 164
		goto a
	}
	ob = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	f8 = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[220])))
	od = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[265])))
	oe = m.Env.PyDict_SetItem(m, oc, od, ai)
	a = m.M
	if !(0 <= oe) {
		g = 164
		h = ai
		i = c0
		goto b
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f9 {
		goto R
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ga
	if ga != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
R:
	c1 = 0
	bx = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[267])))
	og = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[245])))
	oh = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[220])))
	oi = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[268])))
	aj = Fn9249(m, bx+858576, c1, of, c1, og, oh, oi)
	a = m.M
	if aj == 0 {
		c = f
		d = 198
		goto a
	}
	oj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	gb = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[220])))
	ol = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[267])))
	om = m.Env.PyDict_SetItem(m, ok, ol, aj)
	a = m.M
	if !(0 <= om) {
		g = 198
		h = aj
		i = c1
		goto b
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gc {
		goto S
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gd
	if gd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
S:
	by = m.G1
	ge = 0
	on = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[269])))
	oo = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[245])))
	op = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[220])))
	oq = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[270])))
	U = Fn9249(m, by+858592, ge, on, ge, oo, op, oq)
	a = m.M
	if U == 0 {
		c = f
		d = 203
		goto a
	}
	or = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	os = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(U)+64)) = c2
	gf = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < gf {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = gf + 1
bO:
	gg = 0
	gh = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[220])))
	ou = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[269])))
	ov = m.Env.PyDict_SetItem(m, ot, ou, U)
	a = m.M
	if !(gg <= ov) {
		g = 203
		h = U
		i = gg
		goto b
	}
	gi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gi {
		goto T
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gj
	if gj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
T:
	c3 = 0
	bz = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[271])))
	ox = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[245])))
	oy = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[220])))
	oz = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[272])))
	ak = Fn9249(m, bz+858608, c3, ow, c3, ox, oy, oz)
	a = m.M
	if ak == 0 {
		c = f
		d = 214
		goto a
	}
	oA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	gk = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[220])))
	oC = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[271])))
	oD = m.Env.PyDict_SetItem(m, oB, oC, ak)
	a = m.M
	if !(0 <= oD) {
		g = 214
		h = ak
		i = c3
		goto b
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gl {
		goto U
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gm
	if gm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
U:
	c4 = 0
	bA = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[273])))
	oF = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[245])))
	oG = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[220])))
	oH = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[274])))
	al = Fn9249(m, bA+858624, c4, oE, c4, oF, oG, oH)
	a = m.M
	if al == 0 {
		c = f
		d = 225
		goto a
	}
	oI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	gn = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[220])))
	oK = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[273])))
	oL = m.Env.PyDict_SetItem(m, oJ, oK, al)
	a = m.M
	if !(0 <= oL) {
		g = 225
		h = al
		i = c4
		goto b
	}
	gp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gp {
		goto V
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gq
	if gq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
V:
	c5 = 0
	bB = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[275])))
	oN = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[245])))
	oO = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[220])))
	oP = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[276])))
	am = Fn9249(m, bB+858640, c5, oM, c5, oN, oO, oP)
	a = m.M
	if am == 0 {
		c = f
		d = 236
		goto a
	}
	oQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	gr = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[220])))
	oS = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[275])))
	oT = m.Env.PyDict_SetItem(m, oR, oS, am)
	a = m.M
	if !(0 <= oT) {
		g = 236
		h = am
		i = c5
		goto b
	}
	gs = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gs {
		goto W
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gt
	if gt != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
W:
	oU = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[238])))
	V = Fn9250(m, oV)
	a = m.M
	if V == 0 {
		c = f
		d = 242
		goto a
	}
	oW = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[277])))
	oX = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(oX)+72))
	if gv == 0 {
		goto bP
	}
	oY = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, V, gu)
	a = m.M
	aU = oY
bQ:
	if aU != 0 {
		goto bR
	}
	dd = 242
	de = 0
	df = V
X:
	hB = 0
	q = dd
	r = de
	s = df
	t = hB
	u = hB
	goto e
bP:
	oZ = m.Env.PyObject_GetAttr(m, V, gu)
	a = m.M
	aU = oZ
	goto bQ
Y:
	kq = 0
	l = ko
	n = kq
	o = kp
	p = kq
	goto d
i:
	B = bd
	C = j
	D = be
	E = 0
	F = v
	G = k
	goto f
bS:
	if 1073741823 < cn {
		c = f
		d = cm
		goto a
	}
	kn = cn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kn
	if kn != 0 {
		c = f
		d = cm
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = f
	d = cm
	goto a
bT:
	qD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	qE = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(at)+64)) = dg
	hC = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hC {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = hC + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = at
	a3 = Fn9251(m, a2, e+52, -2147483647)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hD {
		goto Z
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hE
	if hE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Z:
	hF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hF {
		goto aa
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hG
	if hG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aa:
	if a3 != 0 {
		goto bV
	}
	c = f
	d = 334
	goto a
bR:
	gw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gw {
		goto ab
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gx
	if gx != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = o1
	aV = Fn9251(m, aU, e+52, -2147483647)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gy {
		goto ac
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gz
	if gz != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ac:
	if aV == 0 {
		c = f
		d = 242
		goto a
	}
	gA = 0
	gB = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[220])))
	o3 = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[280])))
	o4 = m.Env.PyDict_SetItem(m, o2, o3, aV)
	a = m.M
	if !(gA <= o4) {
		g = 242
		h = aV
		i = gA
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gC {
		goto ad
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gD
	if gD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ad:
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[238])))
	W = Fn9250(m, o6)
	a = m.M
	if W == 0 {
		c = f
		d = 243
		goto a
	}
	o7 = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[277])))
	o8 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(o8)+72))
	if gF == 0 {
		goto bW
	}
	o9 = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, W, gE)
	a = m.M
	aW = o9
bX:
	if aW != 0 {
		goto bY
	}
	aD = 243
	aE = W
	aF = 0
	goto h
bW:
	pa = m.Env.PyObject_GetAttr(m, W, gE)
	a = m.M
	aW = pa
	goto bX
bY:
	gG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gG {
		goto ae
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gH
	if gH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = pc
	aX = Fn9251(m, aW, e+52, -2147483647)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gI {
		goto af
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gJ
	if gJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
af:
	if aX == 0 {
		c = f
		d = 243
		goto a
	}
	gK = 0
	gL = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[220])))
	pe = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[282])))
	pf = m.Env.PyDict_SetItem(m, pd, pe, aX)
	a = m.M
	if !(gK <= pf) {
		g = 243
		h = aX
		i = gK
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gM {
		goto ag
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gN
	if gN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ag:
	c6 = 0
	bC = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[283])))
	ph = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[245])))
	pi = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[220])))
	pj = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[284])))
	an = Fn9249(m, bC+858656, c6, pg, c6, ph, pi, pj)
	a = m.M
	if an == 0 {
		c = f
		d = 245
		goto a
	}
	pk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	gO = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[220])))
	pm = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[283])))
	pn = m.Env.PyDict_SetItem(m, pl, pm, an)
	a = m.M
	if !(0 <= pn) {
		g = 245
		h = an
		i = c6
		goto b
	}
	gP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gP {
		goto ah
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gQ
	if gQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ah:
	c7 = 0
	bD = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[285])))
	pp = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[245])))
	pq = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[220])))
	pr = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[286])))
	ao = Fn9249(m, bD+858672, c7, po, c7, pp, pq, pr)
	a = m.M
	if ao == 0 {
		c = f
		d = 252
		goto a
	}
	ps = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	gR = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[220])))
	pu = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[285])))
	pv = m.Env.PyDict_SetItem(m, pt, pu, ao)
	a = m.M
	if !(0 <= pv) {
		g = 252
		h = ao
		i = c7
		goto b
	}
	gS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gS {
		goto ai
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gT
	if gT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ai:
	c8 = 0
	bE = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[287])))
	px = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[245])))
	py = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[220])))
	pz = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[288])))
	ap = Fn9249(m, bE+858688, c8, pw, c8, px, py, pz)
	a = m.M
	if ap == 0 {
		c = f
		d = 255
		goto a
	}
	pA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	gU = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[220])))
	pC = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[287])))
	pD = m.Env.PyDict_SetItem(m, pB, pC, ap)
	a = m.M
	if !(0 <= pD) {
		g = 255
		h = ap
		i = c8
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gV {
		goto aj
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gW
	if gW != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aj:
	c9 = 0
	bF = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[247])))
	pF = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[245])))
	pG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[220])))
	pH = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[289])))
	aq = Fn9249(m, bF+858704, c9, pE, c9, pF, pG, pH)
	a = m.M
	if aq == 0 {
		c = f
		d = 261
		goto a
	}
	pI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	gX = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[220])))
	pK = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[247])))
	pL = m.Env.PyDict_SetItem(m, pJ, pK, aq)
	a = m.M
	if !(0 <= pL) {
		g = 261
		h = aq
		i = c9
		goto b
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gY {
		goto ak
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gZ
	if gZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ak:
	da = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[220])))
	pN = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[290])))
	pO = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[291])))
	pP = m.Env.PyDict_SetItem(m, pM, pN, pO)
	a = m.M
	if !(0 <= pP) {
		c = f
		d = 274
		goto a
	}
	pQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[237])))
	X = Fn9250(m, pR)
	a = m.M
	if X == 0 {
		c = f
		d = 275
		goto a
	}
	pS = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[292])))
	pT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(pT)+72))
	if g1 == 0 {
		goto bZ
	}
	pU = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, X, g0)
	a = m.M
	H = pU
b0:
	if H != 0 {
		goto b1
	}
	g = 275
	h = X
	i = 0
	goto b
bZ:
	pV = m.Env.PyObject_GetAttr(m, X, g0)
	a = m.M
	H = pV
	goto b0
b1:
	g2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g2 {
		goto al
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g3
	if g3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
al:
	pW = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[237])))
	aY = Fn9250(m, pX)
	a = m.M
	if aY == 0 {
		dd = 275
		de = 0
		df = H
		goto X
	}
	g4 = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[293])))
	pZ = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[226])))
	aZ = Fn9252(m, aY, pY, pZ)
	a = m.M
	if aZ == 0 {
		dB = 275
		dC = aY
		dD = 0
		dE = H
		goto z
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < g5 {
		goto am
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = g6
	if g6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
am:
	a0 = Fn9253(m, H, aZ)
	a = m.M
	if a0 == 0 {
		g7 = 0
		q = 275
		r = g7
		s = H
		t = aZ
		u = g7
		goto e
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < g8 {
		goto an
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g9
	if g9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
an:
	ha = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ha {
		goto ao
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hb
	if hb != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ao:
	hc = 0
	hd = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[220])))
	p1 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[294])))
	p2 = m.Env.PyDict_SetItem(m, p0, p1, a0)
	a = m.M
	if !(hc <= p2) {
		g = 275
		h = a0
		i = hc
		goto b
	}
	he = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < he {
		goto ap
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hf
	if hf != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ap:
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[295])))
	a1 = Fn9251(m, p4, e+52, -2147483648)
	a = m.M
	if a1 == 0 {
		c = f
		d = 276
		goto a
	}
	hg = 0
	hh = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[220])))
	p6 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[296])))
	p7 = m.Env.PyDict_SetItem(m, p5, p6, a1)
	a = m.M
	if !(hg <= p7) {
		g = 276
		h = a1
		i = hg
		goto b
	}
	hi = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hi {
		goto aq
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hj
	if hj != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aq:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		c = f
		d = 279
		goto a
	}
	hk = 0
	ck = 279
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[252])))
	qa = m.G14
	qb = m.Env.PyDict_SetItem(m, A, p9, qa)
	a = m.M
	if qb < hk {
		g = ck
		h = A
		i = hk
		goto b
	}
	hl = 0
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[253])))
	qe = m.G14
	qf = m.Env.PyDict_SetItem(m, A, qd, qe)
	a = m.M
	if qf < hl {
		g = ck
		h = A
		i = hl
		goto b
	}
	hm = 0
	qg = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[297])))
	qi = m.G5
	qj = m.Env.PyDict_SetItem(m, A, qh, qi)
	a = m.M
	if qj < hm {
		g = ck
		h = A
		i = hm
		goto b
	}
	cl = 0
	bG = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[248])))
	ql = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[245])))
	qm = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[220])))
	qn = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[298])))
	Y = Fn9249(m, bG+858720, cl, qk, cl, ql, qm, qn)
	a = m.M
	if Y == cl {
		g = ck
		h = A
		i = cl
		goto b
	}
	qo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+68)) = A
	bH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bH {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bH + 1
	if bH == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bH
	if bH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	hn = 0
	ho = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[220])))
	qq = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[248])))
	qr = m.Env.PyDict_SetItem(m, qp, qq, Y)
	a = m.M
	if !(hn <= qr) {
		l = 279
		n = 0
		o = Y
		p = hn
		goto d
	}
	hp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hp {
		goto ar
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hq
	if hq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ar:
	cm = 334
	qs = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[240])))
	I = Fn9250(m, qt)
	a = m.M
	if I == 0 {
		c = f
		d = cm
		goto a
	}
	qu = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[299])))
	qv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(qv)+72))
	if hs == 0 {
		goto b2
	}
	qw = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, I, hr)
	a = m.M
	ar = qw
b3:
	cn = *(*int32)(unsafe.Add(a, uint32(I)))
	if ar == 0 {
		goto bS
	}
	if 1073741823 < cn {
		goto as
	}
	ht = cn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ht
	if ht != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
as:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = db
	hu = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = qy
	as = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[300])))
	if as == db {
		hA = ar
		goto b4
	}
	hv = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hv {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = hv + 1
b5:
	a2 = m.Env.PyObject_Vectorcall(m, ar, e+52, int32(-2147483648), as)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hw {
		goto at
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hx
	if hx != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
at:
	hy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hy {
		goto au
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hz
	if hz != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
au:
	if a2 != 0 {
		goto b6
	}
	hA = 0
b4:
	bf = 334
	bg = db
	bh = hA
	goto k
b2:
	qx = m.Env.PyObject_GetAttr(m, I, hr)
	a = m.M
	ar = qx
	goto b3
b6:
	dc = 0
	bI = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[301])))
	qA = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[245])))
	qB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[220])))
	qC = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[302])))
	at = Fn9249(m, bI+858736, dc, qz, dc, qA, qB, qC)
	a = m.M
	if at != 0 {
		goto bT
	}
	dd = 334
	de = dc
	df = a2
	goto X
bV:
	hH = 0
	hI = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[220])))
	qG = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[301])))
	qH = m.Env.PyDict_SetItem(m, qF, qG, a3)
	a = m.M
	if !(hH <= qH) {
		l = 334
		n = 0
		o = a3
		p = hH
		goto d
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hJ {
		goto av
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hK
	if hK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
av:
	hL = 0
	co = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[223])))
	hM = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[303])))
	qJ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[245])))
	qK = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[304])))
	b = Fn9254(m, hL, qI, hM, hM, qJ, qK)
	a = m.M
	if b == 0 {
		c = f
		d = 343
		goto a
	}
	bJ = m.G1
	hN = 0
	qL = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[305])))
	qM = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[245])))
	qN = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[220])))
	qO = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[306])))
	J = Fn9249(m, bJ+858752, hN, qL, hN, qM, qN, qO)
	a = m.M
	if J == 0 {
		l = 347
		n = 0
		o = b
		p = hL
		goto d
	}
	qP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	qQ = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = dh
	hO = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < hO {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = hO + 1
b7:
	qR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qS = m.G9
	qT = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[308])))
	if qR != qS {
		goto b8
	}
	qU = m.Env.PyDict_SetItem(m, b, hP, J)
	a = m.M
	hQ = qU
b9:
	hR = 0
	if hR <= hQ {
		goto ca
	}
	q = 347
	r = hR
	s = J
	t = b
	u = 0
	goto e
b8:
	qV = m.Env.PyObject_SetItem(m, b, hP, J)
	a = m.M
	hQ = qV
	goto b9
ca:
	hS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hS {
		goto aw
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hT
	if hT != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aw:
	hU = 355
	hV = 0
	bK = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[309])))
	qX = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[245])))
	qY = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[220])))
	qZ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[310])))
	a4 = Fn9249(m, bK+858768, 1, qW, hV, qX, qY, qZ)
	a = m.M
	if a4 == 0 {
		l = hU
		n = 0
		o = b
		p = hV
		goto d
	}
	q0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = a4
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = hW
	q1 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[311])))
	au = Fn9251(m, q2, e+52, -2147483647)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hX {
		goto ax
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hY
	if hY != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ax:
	if au == 0 {
		l = hU
		n = 0
		o = b
		p = hW
		goto d
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q4 = m.G9
	q5 = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[312])))
	if q3 != q4 {
		goto cb
	}
	q6 = m.Env.PyDict_SetItem(m, b, hZ, au)
	a = m.M
	h0 = q6
cc:
	h1 = 0
	if h1 <= h0 {
		goto cd
	}
	q = 355
	r = h1
	s = au
	t = b
	u = 0
	goto e
cb:
	q7 = m.Env.PyObject_SetItem(m, b, hZ, au)
	a = m.M
	h0 = q7
	goto cc
cd:
	h2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < h2 {
		goto ay
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = h3
	if h3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ay:
	h4 = 361
	h5 = 0
	bL = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[313])))
	q9 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[245])))
	ra = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[220])))
	rb = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[314])))
	a5 = Fn9249(m, bL+858784, 1, q8, h5, q9, ra, rb)
	a = m.M
	if a5 == 0 {
		l = h4
		n = 0
		o = b
		p = h5
		goto d
	}
	rc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = a5
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = h6
	rd = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[311])))
	av = Fn9251(m, re, e+52, -2147483647)
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < h7 {
		goto az
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = h8
	if h8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
az:
	if av == 0 {
		l = h4
		n = 0
		o = b
		p = h6
		goto d
	}
	rf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rg = m.G9
	rh = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[315])))
	if rf != rg {
		goto ce
	}
	ri = m.Env.PyDict_SetItem(m, b, h9, av)
	a = m.M
	ia = ri
cf:
	ib = 0
	if ib <= ia {
		goto cg
	}
	q = 361
	r = ib
	s = av
	t = b
	u = 0
	goto e
ce:
	rj = m.Env.PyObject_SetItem(m, b, h9, av)
	a = m.M
	ia = rj
	goto cf
cg:
	ic = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ic {
		goto aA
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = id
	if id != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aA:
	ie = 367
	ig = 0
	bM = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[316])))
	rl = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[245])))
	rm = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[220])))
	rn = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[317])))
	a6 = Fn9249(m, bM+858800, 1, rk, ig, rl, rm, rn)
	a = m.M
	if a6 == 0 {
		l = ie
		n = 0
		o = b
		p = ig
		goto d
	}
	ro = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = a6
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ih
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[311])))
	aw = Fn9251(m, rq, e+52, -2147483647)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ii {
		goto aB
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ij
	if ij != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aB:
	if aw == 0 {
		l = ie
		n = 0
		o = b
		p = ih
		goto d
	}
	rr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rs = m.G9
	rt = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[318])))
	if rr != rs {
		goto ch
	}
	ru = m.Env.PyDict_SetItem(m, b, ik, aw)
	a = m.M
	il = ru
ci:
	im = 0
	if im <= il {
		goto cj
	}
	q = 367
	r = im
	s = aw
	t = b
	u = 0
	goto e
ch:
	rv = m.Env.PyObject_SetItem(m, b, ik, aw)
	a = m.M
	il = rv
	goto ci
cj:
	in = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < in {
		goto aC
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = io
	if io != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aC:
	ip = 373
	iq = 0
	bN = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[319])))
	rx = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[245])))
	ry = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[220])))
	rz = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[320])))
	a7 = Fn9249(m, bN+858816, 1, rw, iq, rx, ry, rz)
	a = m.M
	if a7 == 0 {
		l = ip
		n = 0
		o = b
		p = iq
		goto d
	}
	rA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = a7
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ir
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[311])))
	ax = Fn9251(m, rC, e+52, -2147483647)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < is {
		goto aD
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = it
	if it != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aD:
	if ax == 0 {
		l = ip
		n = 0
		o = b
		p = ir
		goto d
	}
	rD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rE = m.G9
	rF = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[321])))
	if rD != rE {
		goto ck
	}
	rG = m.Env.PyDict_SetItem(m, b, iu, ax)
	a = m.M
	iv = rG
cl:
	iw = 0
	if iw <= iv {
		goto cm
	}
	q = 373
	r = iw
	s = ax
	t = b
	u = 0
	goto e
ck:
	rH = m.Env.PyObject_SetItem(m, b, iu, ax)
	a = m.M
	iv = rH
	goto cl
cm:
	ix = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ix {
		goto aE
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iy
	if iy != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aE:
	di = 0
	bO = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[322])))
	rJ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[245])))
	rK = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[220])))
	rL = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[323])))
	K = Fn9249(m, bO+858832, di, rI, di, rJ, rK, rL)
	a = m.M
	if K == 0 {
		l = 381
		n = 0
		o = b
		p = di
		goto d
	}
	rM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	rN = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = dj
	iz = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < iz {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = iz + 1
cn:
	rO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rP = m.G9
	rQ = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[277])))
	if rO != rP {
		goto co
	}
	rR = m.Env.PyDict_SetItem(m, b, iA, K)
	a = m.M
	iB = rR
cp:
	iC = 0
	if iC <= iB {
		goto cq
	}
	q = 381
	r = iC
	s = K
	t = b
	u = 0
	goto e
co:
	rS = m.Env.PyObject_SetItem(m, b, iA, K)
	a = m.M
	iB = rS
	goto cp
cq:
	iD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iD {
		goto aF
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iE
	if iE != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aF:
	dk = 0
	bP = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[325])))
	rU = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[245])))
	rV = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[220])))
	rW = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[326])))
	Z = Fn9249(m, bP+858848, dk, rT, dk, rU, rV, rW)
	a = m.M
	if Z == 0 {
		l = 385
		n = 0
		o = b
		p = dk
		goto d
	}
	rX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	rY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rZ = m.G9
	r0 = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[327])))
	if rY != rZ {
		goto cr
	}
	r1 = m.Env.PyDict_SetItem(m, b, iF, Z)
	a = m.M
	iG = r1
cs:
	iH = 0
	if iH <= iG {
		goto ct
	}
	q = 385
	r = iH
	s = Z
	t = b
	u = 0
	goto e
cr:
	r2 = m.Env.PyObject_SetItem(m, b, iF, Z)
	a = m.M
	iG = r2
	goto cs
ct:
	iI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iI {
		goto aG
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iJ
	if iJ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aG:
	dl = 0
	bQ = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[328])))
	r4 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[245])))
	r5 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[220])))
	r6 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[329])))
	aa = Fn9249(m, bQ+858864, dl, r3, dl, r4, r5, r6)
	a = m.M
	if aa == 0 {
		l = 402
		n = 0
		o = b
		p = dl
		goto d
	}
	r7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r9 = m.G9
	sa = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[330])))
	if r8 != r9 {
		goto cu
	}
	sb = m.Env.PyDict_SetItem(m, b, iK, aa)
	a = m.M
	iL = sb
cv:
	iM = 0
	if iM <= iL {
		goto cw
	}
	q = 402
	r = iM
	s = aa
	t = b
	u = 0
	goto e
cu:
	sc = m.Env.PyObject_SetItem(m, b, iK, aa)
	a = m.M
	iL = sc
	goto cv
cw:
	iN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iN {
		goto aH
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iO
	if iO != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aH:
	dm = 0
	bR = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[331])))
	se = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[245])))
	sf = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[220])))
	sg = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[332])))
	ab = Fn9249(m, bR+858880, dm, sd, dm, se, sf, sg)
	a = m.M
	if ab == 0 {
		l = 414
		n = 0
		o = b
		p = dm
		goto d
	}
	sh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	si = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sj = m.G9
	sk = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[333])))
	if si != sj {
		goto cx
	}
	sl = m.Env.PyDict_SetItem(m, b, iP, ab)
	a = m.M
	iQ = sl
cy:
	iR = 0
	if iR <= iQ {
		goto cz
	}
	q = 414
	r = iR
	s = ab
	t = b
	u = 0
	goto e
cx:
	sm = m.Env.PyObject_SetItem(m, b, iP, ab)
	a = m.M
	iQ = sm
	goto cy
cz:
	iS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iS {
		goto aI
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iT
	if iT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aI:
	dn = 0
	bS = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[334])))
	so = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[245])))
	sp = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[220])))
	sq = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[335])))
	ac = Fn9249(m, bS+858896, dn, sn, dn, so, sp, sq)
	a = m.M
	if ac == 0 {
		l = 433
		n = 0
		o = b
		p = dn
		goto d
	}
	sr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	ss = *(*int32)(unsafe.Add(a, uint32(b)+4))
	st = m.G9
	su = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[336])))
	if ss != st {
		goto cA
	}
	sv = m.Env.PyDict_SetItem(m, b, iU, ac)
	a = m.M
	iV = sv
cB:
	iW = 0
	if iW <= iV {
		goto cC
	}
	q = 433
	r = iW
	s = ac
	t = b
	u = 0
	goto e
cA:
	sw = m.Env.PyObject_SetItem(m, b, iU, ac)
	a = m.M
	iV = sw
	goto cB
cC:
	iX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iX {
		goto aJ
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iY
	if iY != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aJ:
	do = 0
	bT = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[337])))
	sy = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[245])))
	sz = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[220])))
	sA = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[338])))
	ad = Fn9249(m, bT+858912, do, sx, do, sy, sz, sA)
	a = m.M
	if ad == 0 {
		l = 463
		n = 0
		o = b
		p = do
		goto d
	}
	sB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	sC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sD = m.G9
	sE = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[339])))
	if sC != sD {
		goto cD
	}
	sF = m.Env.PyDict_SetItem(m, b, iZ, ad)
	a = m.M
	i0 = sF
cE:
	i1 = 0
	if i1 <= i0 {
		goto cF
	}
	q = 463
	r = i1
	s = ad
	t = b
	u = 0
	goto e
cD:
	sG = m.Env.PyObject_SetItem(m, b, iZ, ad)
	a = m.M
	i0 = sG
	goto cE
cF:
	i2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < i2 {
		goto aK
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = i3
	if i3 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aK:
	dp = 0
	bU = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[340])))
	sI = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[245])))
	sJ = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[220])))
	sK = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[341])))
	L = Fn9249(m, bU+858928, dp, sH, dp, sI, sJ, sK)
	a = m.M
	if L == 0 {
		l = 526
		n = 0
		o = b
		p = dp
		goto d
	}
	sL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	sM = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = dq
	i4 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < i4 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = i4 + 1
cG:
	sN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sO = m.G9
	sP = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[342])))
	if sN != sO {
		goto cH
	}
	sQ = m.Env.PyDict_SetItem(m, b, i5, L)
	a = m.M
	i6 = sQ
cI:
	i7 = 0
	if i7 <= i6 {
		goto cJ
	}
	q = 526
	r = i7
	s = L
	t = b
	u = 0
	goto e
cH:
	sR = m.Env.PyObject_SetItem(m, b, i5, L)
	a = m.M
	i6 = sR
	goto cI
cJ:
	i8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < i8 {
		goto aL
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = i9
	if i9 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aL:
	ja = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[223])))
	sT = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[303])))
	sU = m.G8
	ay = Fn9255(m, sU, sT, sS, b)
	a = m.M
	if ay == 0 {
		ko = 343
		kp = b
		goto Y
	}
	sV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	jb = 0
	jc = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[220])))
	sX = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[303])))
	sY = m.Env.PyDict_SetItem(m, sW, sX, ay)
	a = m.M
	if !(jb <= sY) {
		q = 343
		r = jb
		s = ay
		t = b
		u = 0
		goto e
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jd {
		goto aM
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = je
	if je != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aM:
	jf = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < jf {
		goto aN
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = jg
	if jg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aN:
	sZ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[303])))
	a8 = Fn9250(m, s0)
	a = m.M
	if a8 == 0 {
		c = 1
		d = 537
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = a8
	w = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if w == 0 {
		ko = 537
		kp = a8
		goto Y
	}
	jh = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < jh {
		goto aO
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ji
	if ji != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aO:
	jj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jj {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = jj + 1
cK:
	dr = 537
	k = Fn9256(m, w)
	a = m.M
	if k == 0 {
		jk = 0
		q = dr
		r = jk
		s = w
		t = w
		u = jk
		goto e
	}
	jl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jl {
		goto aP
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jm
	if jm != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aP:
	jn = 0
	v = Fn9257(m, k)
	a = m.M
	if v == 0 {
		q = dr
		r = jn
		s = w
		t = 0
		u = k
		goto e
	}
	ds = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[343])))
	s1 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[245])))
	s2 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[344])))
	j = Fn9254(m, v, k, jo, jo, s1, s2)
	a = m.M
	if j == 0 {
		q = dr
		r = jn
		s = w
		t = v
		u = k
		goto e
	}
	if k == w {
		goto cL
	}
	jp = 0
	s3 = m.G1
	s4 = m.Env.PyDict_SetItemString(m, j, s3+89309, w)
	a = m.M
	if !(jp <= s4) {
		B = 537
		C = j
		D = jp
		E = w
		F = v
		G = k
		goto f
	}
cL:
	jq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jq {
		goto aQ
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jr
	if jr != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aQ:
	bV = 540
	dt = 0
	s5 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[237])))
	ae = Fn9250(m, s6)
	a = m.M
	if ae == 0 {
		B = bV
		C = j
		D = 0
		E = dt
		F = v
		G = k
		goto f
	}
	s7 = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[345])))
	s8 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(s8)+72))
	if jt == 0 {
		goto cM
	}
	s9 = m.T0[jt].(func(*base.Module, int32, int32) int32)(m, ae, js)
	a = m.M
	N = s9
cN:
	if N == 0 {
		B = bV
		C = j
		D = ae
		E = dt
		F = v
		G = k
		goto f
	}
	ju = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ju {
		goto aR
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jv
	if jv != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aR:
	tb = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[312])))
	tc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(tc)+72))
	if jx == 0 {
		goto cO
	}
	td = m.T0[jx].(func(*base.Module, int32, int32) int32)(m, N, jw)
	a = m.M
	a9 = td
cP:
	if a9 != 0 {
		goto cQ
	}
	dF = bV
	cp = j
	dG = 0
	dH = N
	dI = dt
	dJ = v
	dK = k
	goto bG
cM:
	ta = m.Env.PyObject_GetAttr(m, ae, js)
	a = m.M
	N = ta
	goto cN
cO:
	te = m.Env.PyObject_GetAttr(m, N, jw)
	a = m.M
	a9 = te
	goto cP
cQ:
	jy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jy {
		goto aS
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jz
	if jz != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aS:
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = jA
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = a9
	az = Fn9251(m, tg, e+52, -2147483647)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jB {
		goto aT
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jC
	if jC != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aT:
	if az == 0 {
		bd = bV
		be = jA
		goto i
	}
	th = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ti = m.G9
	tj = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[312])))
	if th != ti {
		goto cR
	}
	tk = m.Env.PyDict_SetItem(m, j, jD, az)
	a = m.M
	jE = tk
cS:
	jF = 0
	if jE < jF {
		B = bV
		C = j
		D = jF
		E = az
		F = v
		G = k
		goto f
	}
	jG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jG {
		goto aU
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jH
	if jH != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aU:
	du = 541
	dv = 0
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[242])))
	af = Fn9250(m, tn)
	a = m.M
	if af == dv {
		bd = du
		be = dv
		goto i
	}
	to = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[346])))
	tp = *(*int32)(unsafe.Add(a, uint32(af)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(tp)+72))
	if jJ == 0 {
		goto cT
	}
	tq = m.T0[jJ].(func(*base.Module, int32, int32) int32)(m, af, jI)
	a = m.M
	ag = tq
cU:
	if ag == 0 {
		B = du
		C = j
		D = dv
		E = af
		F = v
		G = k
		goto f
	}
	jK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jK {
		goto aV
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jL
	if jL != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aV:
	ts = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tt = m.G9
	tu = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[318])))
	if ts != tt {
		goto cV
	}
	tv = m.Env.PyDict_SetItem(m, j, jM, ag)
	a = m.M
	jN = tv
cW:
	jO = 0
	if jO <= jN {
		goto cX
	}
	B = du
	C = j
	D = ag
	E = jO
	F = v
	G = k
	goto f
cR:
	tl = m.Env.PyObject_SetItem(m, j, jD, az)
	a = m.M
	jE = tl
	goto cS
cT:
	tr = m.Env.PyObject_GetAttr(m, af, jI)
	a = m.M
	ag = tr
	goto cU
cV:
	tw = m.Env.PyObject_SetItem(m, j, jM, ag)
	a = m.M
	jN = tw
	goto cW
cX:
	jP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jP {
		goto aW
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jQ
	if jQ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aW:
	dw = 543
	dx = 0
	bW = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[347])))
	ty = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[245])))
	tz = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[220])))
	tA = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[348])))
	ba = Fn9249(m, bW+858944, 1, tx, dx, ty, tz, tA)
	a = m.M
	if ba == dx {
		bd = dw
		be = dx
		goto i
	}
	tB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ba
	jR = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = jR
	tC = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[311])))
	aA = Fn9251(m, tD, e+52, -2147483647)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jS {
		goto aX
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jT
	if jT != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aX:
	if aA == 0 {
		bd = dw
		be = jR
		goto i
	}
	tE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tF = m.G9
	tG = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[315])))
	if tE != tF {
		goto cY
	}
	tH = m.Env.PyDict_SetItem(m, j, jU, aA)
	a = m.M
	jV = tH
cZ:
	jW = 0
	if jW <= jV {
		goto c0
	}
	B = dw
	C = j
	D = aA
	E = jW
	F = v
	G = k
	goto f
cY:
	tI = m.Env.PyObject_SetItem(m, j, jU, aA)
	a = m.M
	jV = tI
	goto cZ
c0:
	jX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jX {
		goto aY
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jY
	if jY != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aY:
	dy = 551
	dz = 0
	bX = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[349])))
	tK = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[245])))
	tL = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[220])))
	tM = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[350])))
	bb = Fn9249(m, bX+858960, 1, tJ, dz, tK, tL, tM)
	a = m.M
	if bb == dz {
		bd = dy
		be = dz
		goto i
	}
	tN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = bb
	jZ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = jZ
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[311])))
	aB = Fn9251(m, tP, e+52, -2147483647)
	a = m.M
	j0 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < j0 {
		goto aZ
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = j1
	if j1 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aZ:
	if aB == 0 {
		bd = dy
		be = jZ
		goto i
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tR = m.G9
	tS = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[321])))
	if tQ != tR {
		goto c1
	}
	tT = m.Env.PyDict_SetItem(m, j, j2, aB)
	a = m.M
	j3 = tT
c2:
	j4 = 0
	if j4 <= j3 {
		goto c3
	}
	B = dy
	C = j
	D = aB
	E = j4
	F = v
	G = k
	goto f
c1:
	tU = m.Env.PyObject_SetItem(m, j, j2, aB)
	a = m.M
	j3 = tU
	goto c2
c3:
	j5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < j5 {
		goto a0
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = j6
	if j6 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a0:
	j7 = 537
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[343])))
	aC = Fn9255(m, v, tW, k, j)
	a = m.M
	if aC == 0 {
		j8 = 0
		B = j7
		C = j
		D = j8
		E = j8
		F = v
		G = k
		goto f
	}
	tX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	j9 = 0
	ka = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[220])))
	tZ = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[343])))
	t0 = m.Env.PyDict_SetItem(m, tY, tZ, aC)
	a = m.M
	if t0 < j9 {
		B = j7
		C = j
		D = aC
		E = j9
		F = v
		G = k
		goto f
	}
	kb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kb {
		goto a1
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kc
	if kc != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a1:
	kd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kd {
		goto a2
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ke
	if ke != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a2:
	kf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kf {
		goto a3
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kg
	if kg != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a3:
	kh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kh {
		goto a4
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ki
	if ki != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a4:
	bc = m.Env.PyDict_New(m)
	a = m.M
	if bc == 0 {
		goto c
	}
	kj = 0
	kk = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[220])))
	t2 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[351])))
	t3 = m.Env.PyDict_SetItem(m, t1, t2, bc)
	a = m.M
	if !(kj <= t3) {
		cw = 1
		cx = kj
		cy = bc
		goto bI
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < kl {
		goto g
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = km
	if km != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto g
a9:
	ub = m.Env.PyErr_Occurred(m)
	a = m.M
	if ub != 0 {
		goto g
	}
	uc = m.G1
	ud = m.G3
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	m.Env.PyErr_SetString(m, ue, uc+80874)
	a = m.M
	goto g
bb:
	kL = 0
	goto bc
}
